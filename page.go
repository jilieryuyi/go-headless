package goheadless

import (
	"bytes"
	"crypto/x509"
	"net"
	"context"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"strings"
	"sync"

	"github.com/jilieryuyi/go-headless/js"
)

// Page represents one top-level browsing context.
type Page struct {
	client       *http.Client
	userAgent    string
	renderConfig RenderConfig
	document     *Document
	jsRuntime    *goja.Runtime
	jsMu         sync.Mutex
	navMu        sync.Mutex
	navSeq       uint64
	navCancel    context.CancelFunc
	jsBridge     *jsDOMBridge
	current      *url.URL
	status       int
	headers      http.Header
	onLoad       []func(*Page)
	onChange     []func(*Document)
	onRequest      []func(*http.Request, *http.Response)
	onRequestError []func(*http.Request, error)
}

// RenderConfig returns this page's rendering configuration by value.
func (p *Page) RenderConfig() RenderConfig {
	if p == nil {
		return RenderConfig{}
	}
	return p.renderConfig
}

// Navigate requests a URL and replaces the page's document with the parsed HTML response.
// Non-2xx HTTP responses are still parsed and exposed; callers can inspect StatusCode.
// OnRequest runs after the response is received and before the candidate document
// commits. Script-generated DOM changes are notified after commit, then OnLoad runs
// after those OnChange notifications. The commit is the success boundary: once this
// navigation commits, Navigate returns nil even if an OnChange or OnLoad callback
// synchronously starts a newer navigation. Such a post-commit navigation does not
// retroactively fail the already committed call. Conversely, a replacement started
// from OnRequest supersedes the still-uncommitted candidate, so that older Navigate
// returns a supersession/cancellation error and does not commit its candidate. Failed
// candidates do not emit OnChange or OnLoad. Caller cancellation errors wrap ctx.Err(),
// so errors.Is can identify Canceled or DeadlineExceeded.
func (p *Page) Navigate(ctx context.Context, rawURL string) error {
	if p == nil || p.client == nil {
		return errors.New("goheadless: page is not initialized")
	}
	if ctx == nil {
		return errors.New("goheadless: context must not be nil")
	}

	parsed, err := url.ParseRequestURI(rawURL)
	if err != nil {
		return fmt.Errorf("goheadless: invalid navigation URL: %w", err)
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return fmt.Errorf("goheadless: unsupported URL scheme %q", parsed.Scheme)
	}
	if parsed.Host == "" {
		return errors.New("goheadless: navigation URL must include a host")
	}

	// A newer valid navigation intent actively cancels the previous candidate.
	// Keep navSeq as the final guard because cancellation may race with progress.
	navigationCtx, cancelNavigation := context.WithCancel(ctx)
	p.navMu.Lock()
	previousCancel := p.navCancel
	p.navSeq++
	navigationSeq := p.navSeq
	p.navCancel = cancelNavigation
	p.navMu.Unlock()
	// Cancellation can wake transports and JavaScript interrupt watchers. Do not
	// run those cancellation hooks while holding the navigation state mutex.
	if previousCancel != nil {
		previousCancel()
	}
	defer func() {
		p.navMu.Lock()
		if p.navSeq == navigationSeq {
			p.navCancel = nil
		}
		p.navMu.Unlock()
		cancelNavigation()
	}()

	req, err := http.NewRequestWithContext(navigationCtx, http.MethodGet, parsed.String(), nil)
	if err != nil {
		return fmt.Errorf("goheadless: create navigation request: %w", err)
	}
	req.Header.Set("User-Agent", p.userAgent)
	req.Header.Set("Accept", "text/html,application/xhtml+xml;q=0.9,*/*;q=0.8")

	resp, err := p.client.Do(req)
	if err != nil {
		if navigationCtx.Err() != nil { return p.navigationCancellationError(navigationSeq, parsed.Redacted(), navigationCtx.Err()) }
		return fmt.Errorf("goheadless: navigate to %s: %w", parsed.Redacted(), err)
	}
	defer resp.Body.Close()

	const maxDocumentBytes = 16 << 20
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxDocumentBytes+1))
	if err != nil {
		if navigationCtx.Err() != nil { return p.navigationCancellationError(navigationSeq, parsed.Redacted(), navigationCtx.Err()) }
		return fmt.Errorf("goheadless: read response body: %w", err)
	}
	if len(body) > maxDocumentBytes {
		return fmt.Errorf("goheadless: response body exceeds %d bytes", maxDocumentBytes)
	}

	p.notifyRequest(req, resp, body, navigationSeq)

	doc, err := parseDocument(strings.NewReader(string(body)))
	if err != nil {
		return fmt.Errorf("goheadless: parse HTML document: %w", err)
	}

	pendingChanges := 0
	doc.onChange = func() { pendingChanges++ }
	finalURL := parsed
	if resp.Request != nil && resp.Request.URL != nil {
		finalURL = resp.Request.URL
	}
	runtime, bridge, err := p.executeDocumentScripts(navigationCtx, doc, finalURL, navigationSeq)
	if err != nil {
		if navigationCtx.Err() != nil { return p.navigationCancellationError(navigationSeq, parsed.Redacted(), navigationCtx.Err()) }
		return err
	}
	p.navMu.Lock()
	if navigationSeq != p.navSeq {
		p.navMu.Unlock()
		return errors.New("goheadless: navigation superseded by a newer navigation")
	}
	if err := navigationCtx.Err(); err != nil {
		p.navMu.Unlock()
		return p.navigationCancellationError(navigationSeq, parsed.Redacted(), err)
	}
	p.jsMu.Lock()
	p.document = doc
	p.jsRuntime = runtime
	p.jsBridge = bridge
	p.current = finalURL
	p.status = resp.StatusCode
	p.headers = resp.Header.Clone()
	p.jsMu.Unlock()
	p.navMu.Unlock()
	doc.onChange = func() { p.notifyChange(doc) }
	for range pendingChanges {
		p.notifyChange(doc)
	}
	p.notifyLoad(doc)
	return nil
}

// navigationCancellationError distinguishes caller cancellation from a newer
// navigation superseding this candidate. The generation check remains authoritative
// even when the underlying context has also been canceled.
func (p *Page) navigationCancellationError(sequence uint64, displayURL string, cause error) error {
	p.navMu.Lock()
	superseded := sequence != p.navSeq
	p.navMu.Unlock()
	if superseded {
		return errors.New("goheadless: navigation superseded by a newer navigation")
	}
	return fmt.Errorf("goheadless: navigation to %s canceled: %w", displayURL, cause)
}

// Eval executes JavaScript in the active page's persistent JavaScript realm.
// The returned value is converted to a Go value. Eval runs trusted code only;
// it is not a security sandbox for untrusted JavaScript.
func (p *Page) Eval(ctx context.Context, source string) (any, error) {
	if p == nil || p.client == nil {
		return nil, errors.New("goheadless: page is not initialized")
	}
	if ctx == nil {
		return nil, errors.New("goheadless: context must not be nil")
	}
	if len(source) > maxScriptBytes {
		return nil, errors.New("goheadless: JavaScript source exceeds the configured size limit")
	}

	p.jsMu.Lock()
	if p.document == nil || p.jsRuntime == nil || p.jsBridge == nil {
		p.jsMu.Unlock()
		return nil, errors.New("goheadless: page has no active JavaScript context")
	}
	doc, runtime := p.document, p.jsRuntime
	pendingChanges := 0
	previousHook := doc.onChange
	doc.onChange = func() { pendingChanges++ }
	value, err := runPageJavaScriptValue(ctx, runtime, source)
	var result any
	if value != nil {
		// Goja values belong to this runtime. Export while jsMu still protects
		// the runtime from another Eval or a navigation commit.
		result = value.Export()
	}
	doc.onChange = previousHook
	p.jsMu.Unlock()

	for range pendingChanges {
		p.notifyChange(doc)
	}
	if err != nil {
		return nil, fmt.Errorf("goheadless: evaluate JavaScript: %w", err)
	}
	return result, nil
}

// Document returns the page's current document.
func (p *Page) Document() *Document {
	if p == nil { return nil }
	p.jsMu.Lock()
	defer p.jsMu.Unlock()
	return p.document
}

// Title returns the text content of the first title element.
func (p *Page) Title() (string, error) {
	if p == nil { return "", errors.New("goheadless: page has no document") }
	p.jsMu.Lock()
	defer p.jsMu.Unlock()
	if p.document == nil { return "", errors.New("goheadless: page has no document") }
	return p.document.Title(), nil
}

// URL returns the final URL after redirects, or an empty string before navigation.
func (p *Page) URL() string {
	if p == nil { return "" }
	p.jsMu.Lock()
	defer p.jsMu.Unlock()
	if p.current == nil { return "" }
	return p.current.String()
}

// StatusCode returns the last navigation's HTTP status code, or zero before navigation.
func (p *Page) StatusCode() int {
	if p == nil { return 0 }
	p.jsMu.Lock()
	defer p.jsMu.Unlock()
	return p.status
}

// ResponseHeaders returns a defensive copy of the last navigation's response headers.
func (p *Page) ResponseHeaders() http.Header {
	if p == nil { return make(http.Header) }
	p.jsMu.Lock()
	defer p.jsMu.Unlock()
	if p.headers == nil { return make(http.Header) }
	return p.headers.Clone()
}

// HTML serializes the current document as HTML.
func (p *Page) HTML() (string, error) {
	if p == nil { return "", errors.New("goheadless: page has no document") }
	p.jsMu.Lock()
	defer p.jsMu.Unlock()
	if p.document == nil { return "", errors.New("goheadless: page has no document") }
	return p.document.HTML()
}

// Layout calculates the page's initial block-flow geometry using its configured viewport.
func (p *Page) Layout() ([]*LayoutBox, error) {
	if p == nil { return nil, errors.New("goheadless: page has no document") }
	p.jsMu.Lock()
	defer p.jsMu.Unlock()
	if p.document == nil { return nil, errors.New("goheadless: page has no document") }
	return p.document.Layout(p.renderConfig.ViewportWidth, p.renderConfig.ViewportHeight)
}

// OnLoad registers a callback invoked after a successful navigation has parsed
// its HTML, executed supported classic scripts, and installed its Document.
// Module scripts and browser event-loop scheduling are not supported yet.
func (p *Page) OnLoad(callback func(*Page)) {
	if p == nil || callback == nil { return }
	p.jsMu.Lock()
	p.onLoad = append(p.onLoad, callback)
	p.jsMu.Unlock()
}

// OnChange registers a callback invoked after a mutation through the public DOM
// APIs changes this page's current document.
func (p *Page) OnChange(callback func(*Document)) {
	if p == nil || callback == nil { return }
	p.jsMu.Lock()
	p.onChange = append(p.onChange, callback)
	p.jsMu.Unlock()
}

// OnRequest registers a callback invoked after a navigation or external classic
// script response is received and buffered. Each callback receives a readable
// response-body snapshot; its reads or Close calls do not affect the consumer.
func (p *Page) OnRequest(callback func(*http.Request, *http.Response)) {
	if p == nil || callback == nil { return }
	p.jsMu.Lock()
	p.onRequest = append(p.onRequest, callback)
	p.jsMu.Unlock()
}

// OnRequestError registers a handler for panics raised by OnRequest callbacks.
// When at least one handler is registered, observer panics are reported and
// dispatch continues. Without an error handler, OnRequest panics retain their
// original behavior and propagate to the Navigate caller.
func (p *Page) OnRequestError(callback func(*http.Request, error)) {
	if p == nil || callback == nil { return }
	p.jsMu.Lock()
	p.onRequestError = append(p.onRequestError, callback)
	p.jsMu.Unlock()
}

func (p *Page) notifyChange(document *Document) {
	if p == nil || document == nil { return }
	p.jsMu.Lock()
	if p.document != document {
		p.jsMu.Unlock()
		return
	}
	callbacks := append([]func(*Document){}, p.onChange...)
	p.jsMu.Unlock()
	for _, callback := range callbacks {
		// An earlier callback may synchronously replace the active document.
		p.jsMu.Lock()
		active := p.document == document
		p.jsMu.Unlock()
		if !active { return }
		callback(document)
	}
}

func (p *Page) notifyLoad(document *Document) {
	if p == nil || document == nil { return }
	p.jsMu.Lock()
	if p.document != document {
		p.jsMu.Unlock()
		return
	}
	callbacks := append([]func(*Page){}, p.onLoad...)
	p.jsMu.Unlock()

	for _, callback := range callbacks {
		// A callback may synchronously navigate. Stop dispatching callbacks
		// for this document once it is no longer the active page.
		p.jsMu.Lock()
		active := p.document == document
		p.jsMu.Unlock()
		if !active { return }
		callback(p)
	}
}


func (p *Page) notifyRequest(request *http.Request, response *http.Response, body []byte, navigationSeq uint64) {
	if p == nil || request == nil || response == nil { return }
	// net/http follows redirects by default. Response.Request identifies the
	// request that produced this response, while request may still be the
	// original navigation request. Keep the callback pair internally consistent.
	if response.Request != nil {
		request = response.Request
	}
	p.navMu.Lock()
	current := navigationSeq == p.navSeq
	p.navMu.Unlock()
	if !current { return }

	p.jsMu.Lock()
	callbacks := append([]func(*http.Request, *http.Response){}, p.onRequest...)
	errorCallbacks := append([]func(*http.Request, error){}, p.onRequestError...)
	p.jsMu.Unlock()
	for _, callback := range callbacks {
		p.navMu.Lock()
		current = navigationSeq == p.navSeq
		p.navMu.Unlock()
		if !current { return }

		requestSnapshot := cloneRequestSnapshot(request)
		responseSnapshot := new(http.Response)
		*responseSnapshot = *response
		responseSnapshot.Request = requestSnapshot
		responseSnapshot.Header = cloneHTTPHeader(response.Header)
		responseSnapshot.Trailer = cloneHTTPHeader(response.Trailer)
		responseSnapshot.TransferEncoding = append([]string(nil), response.TransferEncoding...)
		if response.TLS != nil {
			tlsSnapshot := *response.TLS
			tlsSnapshot.PeerCertificates = append(response.TLS.PeerCertificates[:0:0], response.TLS.PeerCertificates...)
			for i, certificate := range tlsSnapshot.PeerCertificates {
				if certificate != nil { tlsSnapshot.PeerCertificates[i] = cloneCertificateSnapshot(certificate) }
			}
			tlsSnapshot.VerifiedChains = append(response.TLS.VerifiedChains[:0:0], response.TLS.VerifiedChains...)
			for i, chain := range tlsSnapshot.VerifiedChains {
				tlsSnapshot.VerifiedChains[i] = append(chain[:0:0], chain...)
				for j, certificate := range tlsSnapshot.VerifiedChains[i] {
					if certificate != nil { tlsSnapshot.VerifiedChains[i][j] = cloneCertificateSnapshot(certificate) }
				}
			}
			tlsSnapshot.SignedCertificateTimestamps = append(response.TLS.SignedCertificateTimestamps[:0:0], response.TLS.SignedCertificateTimestamps...)
			for i, timestamp := range tlsSnapshot.SignedCertificateTimestamps {
				tlsSnapshot.SignedCertificateTimestamps[i] = append(timestamp[:0:0], timestamp...)
			}
			tlsSnapshot.OCSPResponse = append(response.TLS.OCSPResponse[:0:0], response.TLS.OCSPResponse...)
			tlsSnapshot.TLSUnique = append(response.TLS.TLSUnique[:0:0], response.TLS.TLSUnique...)
			responseSnapshot.TLS = &tlsSnapshot
		}
		responseSnapshot.Body = io.NopCloser(bytes.NewReader(body))
		var panicValue any
		panicked := false
		func() {
			defer func() {
				if recovered := recover(); recovered != nil {
					panicValue = recovered
					panicked = true
				}
			}()
			callback(requestSnapshot, responseSnapshot)
		}()
		if panicked {
			if len(errorCallbacks) == 0 {
				panic(panicValue)
			}
			callbackErr := fmt.Errorf("goheadless: OnRequest callback panicked: %v", panicValue)
			for _, errorCallback := range errorCallbacks {
				p.navMu.Lock()
				current = navigationSeq == p.navSeq
				p.navMu.Unlock()
				if !current {
					return
				}
				errorCallback(cloneRequestSnapshot(requestSnapshot), callbackErr)
			}
		}
		// Each observer owns its reader; reset the retained snapshot after the
		// callback so reading or closing it never affects navigation or scripts.
		responseSnapshot.Body = io.NopCloser(bytes.NewReader(body))
	}
}

// cloneRequestSnapshot copies mutable request metadata for one observer.
func cloneRequestSnapshot(request *http.Request) *http.Request {
	if request == nil {
		return nil
	}
	snapshot := request.Clone(request.Context())
	snapshot.TransferEncoding = append([]string(nil), request.TransferEncoding...)
	snapshot.Form = cloneURLValues(request.Form)
	snapshot.PostForm = cloneURLValues(request.PostForm)
	snapshot.MultipartForm = cloneMultipartForm(request.MultipartForm)
	return snapshot
}

// cloneURLValues returns an independent copy of URL form values.
func cloneURLValues(values url.Values) url.Values {
	if values == nil {
		return nil
	}
	cloned := make(url.Values, len(values))
	for key, entries := range values {
		cloned[key] = append([]string(nil), entries...)
	}
	return cloned
}

// cloneMultipartForm isolates mutable multipart metadata for one observer.
// FileHeader's unexported backing-store fields are intentionally retained by
// the struct copy so FileHeader.Open continues to work. Consequently the
// underlying temporary file is shared: callbacks must not call RemoveAll on
// their snapshot, because that would remove storage still used by other copies.
func cloneMultipartForm(form *multipart.Form) *multipart.Form {
	if form == nil {
		return nil
	}
	cloned := &multipart.Form{
		Value: cloneURLValues(url.Values(form.Value)),
		File:  make(map[string][]*multipart.FileHeader, len(form.File)),
	}
	for key, files := range form.File {
		clonedFiles := make([]*multipart.FileHeader, len(files))
		for i, file := range files {
			if file == nil {
				continue
			}
			fileSnapshot := *file
			fileSnapshot.Header = cloneHTTPHeader(http.Header(file.Header))
			clonedFiles[i] = &fileSnapshot
		}
		cloned.File[key] = clonedFiles
	}
	return cloned
}

// cloneHTTPHeader returns an independent copy of mutable header values.
func cloneHTTPHeader(header http.Header) http.Header {
	if header == nil {
		return nil
	}
	cloned := make(http.Header, len(header))
	for key, values := range header {
		cloned[key] = append([]string(nil), values...)
	}
	return cloned
}

// cloneCertificateSnapshot copies the mutable slices exposed by a TLS
// certificate. Public-key implementations and immutable scalar metadata are
// retained by value; all byte/string/IP/URL collections are detached.
func cloneCertificateSnapshot(certificate *x509.Certificate) *x509.Certificate {
	if certificate == nil {
		return nil
	}
	cloned := *certificate
	cloned.Raw = append([]byte(nil), certificate.Raw...)
	cloned.RawTBSCertificate = append([]byte(nil), certificate.RawTBSCertificate...)
	cloned.RawSubjectPublicKeyInfo = append([]byte(nil), certificate.RawSubjectPublicKeyInfo...)
	cloned.RawSubject = append([]byte(nil), certificate.RawSubject...)
	cloned.RawIssuer = append([]byte(nil), certificate.RawIssuer...)
	cloned.DNSNames = append([]string(nil), certificate.DNSNames...)
	cloned.EmailAddresses = append([]string(nil), certificate.EmailAddresses...)
	cloned.PermittedDNSDomains = append([]string(nil), certificate.PermittedDNSDomains...)
	cloned.ExcludedDNSDomains = append([]string(nil), certificate.ExcludedDNSDomains...)
	cloned.PermittedEmailAddresses = append([]string(nil), certificate.PermittedEmailAddresses...)
	cloned.ExcludedEmailAddresses = append([]string(nil), certificate.ExcludedEmailAddresses...)
	cloned.PermittedURIDomains = append([]string(nil), certificate.PermittedURIDomains...)
	cloned.ExcludedURIDomains = append([]string(nil), certificate.ExcludedURIDomains...)
	cloned.CRLDistributionPoints = append([]string(nil), certificate.CRLDistributionPoints...)
	cloned.OCSPServer = append([]string(nil), certificate.OCSPServer...)
	cloned.IssuingCertificateURL = append([]string(nil), certificate.IssuingCertificateURL...)
	cloned.UnhandledCriticalExtensions = append(cloned.UnhandledCriticalExtensions[:0:0], certificate.UnhandledCriticalExtensions...)
	cloned.IPAddresses = make([]net.IP, len(certificate.IPAddresses))
	for i, ip := range certificate.IPAddresses {
		cloned.IPAddresses[i] = append(net.IP(nil), ip...)
	}
	cloned.URIs = make([]*url.URL, len(certificate.URIs))
	for i, uri := range certificate.URIs {
		if uri != nil {
			uriCopy := *uri
			cloned.URIs[i] = &uriCopy
		}
	}
	return &cloned
}
