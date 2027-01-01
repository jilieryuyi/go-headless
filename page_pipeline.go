package goheadless

import (
	"bytes"
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"io"
	"math"
	"math/big"
	"net/http"
	"net/url"
	"reflect"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"

	xhtml "github.com/jilieryuyi/go-headless/internal/html5"
)

const (
	defaultMaxDocumentBytes   int64 = 16 << 20
	defaultMaxResourceBytes   int64 = 8 << 20
	defaultMaxNavigationBytes int64 = 32 << 20
)

// pagePipeline groups the page-owned extension points and shared resource
// limits. Concrete CSS/JS adapters can be installed without changing Navigate.
// HTMLDocumentParser is the navigation-owned HTML parsing boundary. Implementations
// must preserve HTML document semantics and honor cancellation where possible.
// The default implementation delegates tree construction to the pinned internal/html5 fork.
type HTMLDocumentParser interface {
	Parse(context.Context, io.Reader) (*Document, error)
}

// HTMLDocumentParserFunc adapts a function to HTMLDocumentParser.
type HTMLDocumentParserFunc func(context.Context, io.Reader) (*Document, error)

func (f HTMLDocumentParserFunc) Parse(ctx context.Context, reader io.Reader) (*Document, error) {
	if f == nil {
		return nil, errors.New("goheadless: HTML document parser is not configured")
	}
	return f(ctx, reader)
}

type contextReader struct {
	ctx    context.Context
	reader io.Reader
}

func (r contextReader) Read(buffer []byte) (int, error) {
	if err := r.ctx.Err(); err != nil {
		return 0, err
	}
	return r.reader.Read(buffer)
}

type html5DocumentParser struct{}

func (html5DocumentParser) Parse(ctx context.Context, reader io.Reader) (*Document, error) {
	if ctx == nil {
		return nil, errors.New("goheadless: HTML parser context must not be nil")
	}
	if reader == nil {
		return nil, errors.New("goheadless: HTML parser reader must not be nil")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	document, err := parseDocument(contextReader{ctx: ctx, reader: reader})
	if err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return document, nil
}

// HTMLDocumentParserSession exposes a live document and advances its HTML5
// tree builder to the next completed script element.
type HTMLDocumentParserSession interface {
	Document() *Document
	NextScript() (*Element, error)
}

// ResumableHTMLDocumentParser is an optional extension to HTMLDocumentParser.
// Implementations retain their tree-builder state between NextScript calls.
type ResumableHTMLDocumentParser interface {
	NewSession(context.Context, io.Reader) (HTMLDocumentParserSession, error)
}

type html5DocumentParserSession struct {
	ctx      context.Context
	parser   *xhtml.ParserSession
	document *Document
}

// NewSession creates a parser session over the same internal HTML5 tree builder
// used by the default whole-document parser.
func (html5DocumentParser) NewSession(ctx context.Context, reader io.Reader) (HTMLDocumentParserSession, error) {
	if ctx == nil {
		return nil, errors.New("goheadless: HTML parser context must not be nil")
	}
	if reader == nil {
		return nil, errors.New("goheadless: HTML parser reader must not be nil")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	parser := xhtml.NewParserSession(contextReader{ctx: ctx, reader: reader})
	return &html5DocumentParserSession{
		ctx: ctx, parser: parser, document: newDocumentFromRoot(parser.Document()),
	}, nil
}

func (s *html5DocumentParserSession) Document() *Document {
	if s == nil {
		return nil
	}
	return s.document
}

func (s *html5DocumentParserSession) NextScript() (*Element, error) {
	if s == nil || s.parser == nil || s.document == nil {
		return nil, errors.New("goheadless: HTML parser session is not initialized")
	}
	if err := s.ctx.Err(); err != nil {
		return nil, err
	}
	node, err := s.parser.NextScript()
	if err != nil {
		return nil, err
	}
	if err := s.ctx.Err(); err != nil {
		return nil, err
	}
	if node == nil {
		return nil, nil
	}
	return &Element{node: node, document: s.document}, nil
}

type pagePipeline struct {
	fetcher             ResourceFetcher
	documentParser      HTMLDocumentParser
	stylesheetProcessor StylesheetProcessor
	scriptExecutor      ScriptExecutor
	maxDocumentBytes    int64
	maxResourceBytes    int64
	maxNavigationBytes  int64
}

func newPagePipeline(client *http.Client, userAgent string) pagePipeline {
	return pagePipeline{
		fetcher:             &HTTPResourceLoader{Client: client, UserAgent: userAgent},
		documentParser:      html5DocumentParser{},
		stylesheetProcessor: cssStylesheetProcessor{},
		scriptExecutor:      headlessJSScriptExecutor{},
		maxDocumentBytes:    defaultMaxDocumentBytes,
		maxResourceBytes:    defaultMaxResourceBytes,
		maxNavigationBytes:  defaultMaxNavigationBytes,
	}
}

// NavigationPhase identifies a stable boundary in one navigation attempt.
// Phases are monotonic; a failed or superseded candidate is never committed.
type NavigationPhase uint8

const (
	NavigationPhaseCreated NavigationPhase = iota
	NavigationPhaseFetchingDocument
	NavigationPhaseParsingDocument
	NavigationPhaseDiscoveringResources
	NavigationPhaseLoadingResources
	NavigationPhaseComputingStyles
	NavigationPhasePreparingScripts
	NavigationPhaseReadyToCommit
	NavigationPhaseCommitted
	NavigationPhaseFailed
)

func (p NavigationPhase) String() string {
	switch p {
	case NavigationPhaseCreated:
		return "created"
	case NavigationPhaseFetchingDocument:
		return "fetching-document"
	case NavigationPhaseParsingDocument:
		return "parsing-document"
	case NavigationPhaseDiscoveringResources:
		return "discovering-resources"
	case NavigationPhaseLoadingResources:
		return "loading-resources"
	case NavigationPhasePreparingScripts:
		return "preparing-scripts"
	case NavigationPhaseComputingStyles:
		return "computing-styles"
	case NavigationPhaseReadyToCommit:
		return "ready-to-commit"
	case NavigationPhaseCommitted:
		return "committed"
	case NavigationPhaseFailed:
		return "failed"
	default:
		return "unknown"
	}
}

type navigationProgress struct {
	mu    sync.Mutex
	phase NavigationPhase
}

func (p *navigationProgress) advance(next NavigationPhase) error {
	if p == nil {
		return errors.New("goheadless: nil navigation progress")
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.phase == NavigationPhaseFailed || p.phase == NavigationPhaseCommitted {
		return fmt.Errorf("goheadless: navigation is terminal at phase %s", p.phase)
	}
	if next == NavigationPhaseFailed {
		p.phase = next
		return nil
	}
	if next <= p.phase || next >= NavigationPhaseFailed {
		return fmt.Errorf("goheadless: invalid navigation phase transition %s -> %s", p.phase, next)
	}
	p.phase = next
	return nil
}

func (p *navigationProgress) current() NavigationPhase {
	if p == nil {
		return NavigationPhaseFailed
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.phase
}

// NetworkEventType identifies a lifecycle event emitted by the page resource
// network boundary. Completion is emitted after the response body is buffered.
type NetworkEventType uint8

const (
	NetworkEventRequestStarted NetworkEventType = iota
	NetworkEventRequestCompleted
	NetworkEventRequestFailed
)

func (t NetworkEventType) String() string {
	switch t {
	case NetworkEventRequestStarted:
		return "request-started"
	case NetworkEventRequestCompleted:
		return "request-completed"
	case NetworkEventRequestFailed:
		return "request-failed"
	default:
		return "unknown"
	}
}

// NetworkEvent is an isolated snapshot of one resource-fetch lifecycle event.
// Response is present for completed requests; Err is present for failed
// requests. Hooks may run concurrently when the fetcher supports parallel I/O.
type NetworkEvent struct {
	Type     NetworkEventType
	Request  ResourceRequest
	Response *ResourceResponse
	Err      error
}

type pageNetworkObserver struct {
	callback func(NetworkEvent)
	active   atomic.Bool
}

// ResourceTaskEventType identifies a transition in one navigation resource task.
type ResourceTaskEventType uint8

const (
	ResourceTaskEventStarted ResourceTaskEventType = iota
	ResourceTaskEventCompleted
	ResourceTaskEventFailed
	ResourceTaskEventCanceled
)

func (t ResourceTaskEventType) String() string {
	switch t {
	case ResourceTaskEventStarted:
		return "started"
	case ResourceTaskEventCompleted:
		return "completed"
	case ResourceTaskEventFailed:
		return "failed"
	case ResourceTaskEventCanceled:
		return "canceled"
	default:
		return "unknown"
	}
}

// ResourceTaskEvent carries an isolated snapshot of one resource-task transition.
// Callbacks may run concurrently when the Page fetches independent resources in parallel.
type ResourceTaskEvent struct {
	Type ResourceTaskEventType
	Task ResourceTaskSnapshot
}

type pageResourceTaskObserver struct {
	callback func(ResourceTaskEvent)
	active   atomic.Bool
}

func (p *Page) OnResourceTaskEvent(callback func(ResourceTaskEvent)) {
	if p == nil || callback == nil {
		return
	}
	observer := &pageResourceTaskObserver{callback: callback}
	observer.active.Store(true)
	p.resourceTaskObserverMu.Lock()
	p.onResourceTaskEvent = append(p.onResourceTaskEvent, observer)
	p.resourceTaskObserverMu.Unlock()
}

// OnResourceTaskEventContext registers an observer until ctx is canceled.
// Unregistration is idempotent; callbacks already running may finish.
func (p *Page) OnResourceTaskEventContext(ctx context.Context, callback func(ResourceTaskEvent)) func() {
	if p == nil || ctx == nil || callback == nil || ctx.Err() != nil {
		return func() {}
	}
	observer := &pageResourceTaskObserver{callback: callback}
	observer.active.Store(true)
	p.resourceTaskObserverMu.Lock()
	p.onResourceTaskEvent = append(p.onResourceTaskEvent, observer)
	p.resourceTaskObserverMu.Unlock()
	var once sync.Once
	remove := func() {
		once.Do(func() {
			observer.active.Store(false)
			p.resourceTaskObserverMu.Lock()
			for i, registered := range p.onResourceTaskEvent {
				if registered == observer {
					p.onResourceTaskEvent = append(p.onResourceTaskEvent[:i], p.onResourceTaskEvent[i+1:]...)
					break
				}
			}
			p.resourceTaskObserverMu.Unlock()
		})
	}
	stop := context.AfterFunc(ctx, remove)
	unregister := func() { stop(); remove() }
	if ctx.Err() != nil {
		unregister()
	}
	return unregister
}

func (p *Page) dispatchResourceTaskEvent(event ResourceTaskEvent) {
	if p == nil {
		return
	}
	p.resourceTaskObserverMu.RLock()
	observers := append([]*pageResourceTaskObserver(nil), p.onResourceTaskEvent...)
	p.resourceTaskObserverMu.RUnlock()
	for _, observer := range observers {
		if observer == nil || !observer.active.Load() || observer.callback == nil {
			continue
		}
		callbackEvent := event
		callbackEvent.Task = cloneResourceTaskSnapshot(event.Task)
		func() {
			defer func() { _ = recover() }()
			observer.callback(callbackEvent)
		}()
	}
}

func cloneResourceTaskSnapshot(snapshot ResourceTaskSnapshot) ResourceTaskSnapshot {
	snapshot.Request = cloneResourceTaskRequest(snapshot.Request)
	snapshot.FinalURL = redactResourceTaskURL(snapshot.FinalURL)
	return snapshot
}

type pageNetworkHookFetcher struct {
	page *Page
	next ResourceFetcher
}

func (f *pageNetworkHookFetcher) SupportsConcurrentFetch() bool {
	if f == nil || f.next == nil {
		return false
	}
	concurrent, ok := f.next.(ConcurrentResourceFetcher)
	return ok && concurrent.SupportsConcurrentFetch()
}

func (f *pageNetworkHookFetcher) Fetch(ctx context.Context, request ResourceRequest, maxBytes int64, budget *ResourceBudget) (*ResourceResponse, error) {
	if f == nil || f.page == nil || f.next == nil {
		return nil, errors.New("goheadless: page network fetcher is not initialized")
	}
	if err := f.page.dispatchNetworkEvent(NetworkEvent{Type: NetworkEventRequestStarted, Request: request}); err != nil {
		hookErr := f.page.dispatchNetworkEvent(NetworkEvent{
			Type: NetworkEventRequestFailed, Request: request, Err: err,
		})
		return nil, errors.Join(fmt.Errorf("goheadless: network request hook: %w", err), hookErr)
	}
	response, fetchErr := f.next.Fetch(ctx, request, maxBytes, budget)
	if fetchErr != nil {
		hookErr := f.page.dispatchNetworkEvent(NetworkEvent{
			Type: NetworkEventRequestFailed, Request: request, Err: redactResourceFetchError(fetchErr),
		})
		return response, errors.Join(fetchErr, hookErr)
	}
	if response == nil {
		fetchErr = errResourceFetcherEmptyResponse
		hookErr := f.page.dispatchNetworkEvent(NetworkEvent{
			Type: NetworkEventRequestFailed, Request: request, Err: fetchErr,
		})
		return nil, errors.Join(fetchErr, hookErr)
	}
	if hookErr := f.page.dispatchNetworkEvent(NetworkEvent{
		Type: NetworkEventRequestCompleted, Request: request, Response: response,
	}); hookErr != nil {
		closeResourceResponseBody(response)
		failureHookErr := f.page.dispatchNetworkEvent(NetworkEvent{
			Type: NetworkEventRequestFailed, Request: request, Err: hookErr,
		})
		return nil, errors.Join(fmt.Errorf("goheadless: network completion hook: %w", hookErr), failureHookErr)
	}
	return response, nil
}

func (p *Page) dispatchNetworkEvent(event NetworkEvent) error {
	if p == nil {
		return nil
	}
	p.networkObserverMu.RLock()
	callbacks := append([]*pageNetworkObserver(nil), p.onNetworkEvent...)
	p.networkObserverMu.RUnlock()
	var callbackErrors []error
	for _, observer := range callbacks {
		if observer == nil || !observer.active.Load() || observer.callback == nil {
			continue
		}
		callbackEvent := event
		callbackEvent.Request = cloneResourceRequest(event.Request)
		callbackEvent.Response = cloneResourceResponse(event.Response)
		func() {
			defer func() {
				closeResourceResponseBody(callbackEvent.Response)
				if recovered := recover(); recovered != nil {
					callbackErrors = append(callbackErrors, fmt.Errorf("network hook panicked: %v", recovered))
				}
			}()
			observer.callback(callbackEvent)
		}()
	}
	return errors.Join(callbackErrors...)
}

// ResourceKind classifies a fetchable subresource.
type ResourceKind uint8

const (
	ResourceKindDocument ResourceKind = iota
	ResourceKindStylesheet
	ResourceKindClassicScript
	ResourceKindModuleScript
	ResourceKindImage
	ResourceKindFont
	ResourceKindMedia
	// ResourceKindTextTrack identifies a fetched HTML text track resource.
	// It does not imply WebVTT parsing or cue support.
	ResourceKindTextTrack
)

// ResourceKindScript is retained as a compatibility alias for callers using
// the earlier generic name for classic script resources.
const ResourceKindScript ResourceKind = ResourceKindClassicScript

func (k ResourceKind) String() string {
	switch k {
	case ResourceKindDocument:
		return "document"
	case ResourceKindStylesheet:
		return "stylesheet"
	case ResourceKindClassicScript:
		return "classic-script"
	case ResourceKindModuleScript:
		return "module-script"
	case ResourceKindImage:
		return "image"
	case ResourceKindFont:
		return "font"
	case ResourceKindMedia:
		return "media"
	case ResourceKindTextTrack:
		return "text-track"
	default:
		return "unknown"
	}
}

// ResourceProcessor handles a downloaded response for one resource kind.
// It runs after the network fetch has completed and before the response is
// handed to the document pipeline. Implementations should honor ctx and must
// not retain or mutate response data after returning.
type ResourceProcessor interface {
	ProcessResource(ctx context.Context, response *ResourceResponse) error
}

// ResourceProcessorFunc adapts a function to ResourceProcessor.
type ResourceProcessorFunc func(context.Context, *ResourceResponse) error

func (f ResourceProcessorFunc) ProcessResource(ctx context.Context, response *ResourceResponse) error {
	if f == nil {
		return nil
	}
	return f(ctx, response)
}

type pageResourceProcessor struct {
	processor ResourceProcessor
	active    atomic.Bool
}

// RegisterResourceProcessor appends a processor for kind. Processors execute
// in registration order. The returned unregister function is safe to call
// repeatedly; an in-flight processor may finish, but later processors removed
// before dispatch are skipped.
func (p *Page) RegisterResourceProcessor(kind ResourceKind, processor ResourceProcessor) (func(), error) {
	if p == nil {
		return nil, errors.New("goheadless: cannot register a resource processor on a nil Page")
	}
	if kind > ResourceKindTextTrack {
		return nil, fmt.Errorf("goheadless: invalid resource kind %d", kind)
	}
	if processor == nil || isNilResourceProcessor(processor) {
		return nil, errors.New("goheadless: resource processor must not be nil")
	}
	// Serialize registration with Page.Close. The lifecycle lock spans the
	// closed-state check and registry publication; Close publishes closed
	// under navigation.mu before it advances the lifecycle state.
	p.lifecycle.mu.Lock()
	if p.lifecycle.state >= PageLifecycleClosing {
		p.lifecycle.mu.Unlock()
		return nil, errors.New("goheadless: cannot register a resource processor while the Page is closing or closed")
	}
	p.navigation.mu.Lock()
	closed := p.closed
	p.navigation.mu.Unlock()
	if closed {
		p.lifecycle.mu.Unlock()
		return nil, errors.New("goheadless: cannot register a resource processor on a closed Page")
	}
	entry := &pageResourceProcessor{processor: processor}
	entry.active.Store(true)
	p.jsMu.Lock()
	if p.resourceProcessors == nil {
		p.resourceProcessors = make(map[ResourceKind][]*pageResourceProcessor)
	}
	p.resourceProcessors[kind] = append(p.resourceProcessors[kind], entry)
	p.jsMu.Unlock()
	p.lifecycle.mu.Unlock()

	var once sync.Once
	unregister := func() {
		once.Do(func() {
			entry.active.Store(false)
			p.jsMu.Lock()
			registered := p.resourceProcessors[kind]
			for i, candidate := range registered {
				if candidate == entry {
					registered = append(registered[:i], registered[i+1:]...)
					break
				}
			}
			if len(registered) == 0 {
				delete(p.resourceProcessors, kind)
			} else {
				p.resourceProcessors[kind] = registered
			}
			p.jsMu.Unlock()
		})
	}
	return unregister, nil
}

func isNilResourceProcessor(processor ResourceProcessor) bool {
	value := reflect.ValueOf(processor)
	switch value.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Ptr, reflect.Slice:
		return value.IsNil()
	default:
		return false
	}
}

func (p *Page) processResourceResponse(ctx context.Context, response *ResourceResponse) (int, error) {
	if p == nil || response == nil {
		return 0, nil
	}
	if ctx == nil {
		return 0, errors.New("goheadless: resource processing context must not be nil")
	}
	tracker := resourceTaskTrackerFromContext(ctx)
	if err := resourceProcessorNavigationError(ctx, p, tracker); err != nil {
		return 0, err
	}
	p.jsMu.Lock()
	processors := append([]*pageResourceProcessor(nil), p.resourceProcessors[response.Request.Kind]...)
	p.jsMu.Unlock()
	processed := 0
	for _, entry := range processors {
		if err := resourceProcessorNavigationError(ctx, p, tracker); err != nil {
			return processed, err
		}
		if entry == nil || !entry.active.Load() || entry.processor == nil {
			continue
		}
		processorResponse := cloneResourceResponse(response)
		processed++
		processErr := func() (processErr error) {
			defer func() {
				closeResourceResponseBody(processorResponse)
				if recovered := recover(); recovered != nil {
					processErr = fmt.Errorf("resource processor panicked: %v", recovered)
				}
			}()
			return entry.processor.ProcessResource(ctx, processorResponse)
		}()
		if processErr != nil {
			return processed, fmt.Errorf("goheadless: process %s resource: %w", response.Request.Kind, processErr)
		}
		if err := resourceProcessorNavigationError(ctx, p, tracker); err != nil {
			return processed, err
		}
	}
	return processed, resourceProcessorNavigationError(ctx, p, tracker)
}

// resourceProcessorNavigationError fences processor execution and response
// publication against Page shutdown and navigation replacement. Context
// cancellation remains the primary signal for processors already running.
func resourceProcessorNavigationError(ctx context.Context, page *Page, tracker *resourceTaskTracker) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if page == nil {
		return nil
	}
	page.navigation.mu.Lock()
	closed := page.closed
	sequence := page.navigation.sequence
	page.navigation.mu.Unlock()
	if closed {
		return context.Canceled
	}
	if tracker != nil && tracker.navigationID != 0 && tracker.navigationID != sequence {
		return context.Canceled
	}
	return ctx.Err()
}

// ResourceRequest describes a discovered resource before any network I/O.
type ResourceRequest struct {
	URL       *url.URL
	Kind      ResourceKind
	Initiator string
	Order     int
	Method    string
	Header    http.Header
	node      *xhtml.Node
	nodes     []*xhtml.Node
}

// cloneResourceRequest isolates mutable request metadata before handing a
// request to an extensible ResourceFetcher. Internal DOM node references are
// intentionally preserved because they identify parser-owned resource nodes.
func cloneResourceRequest(request ResourceRequest) ResourceRequest {
	request.URL = cloneURL(request.URL)
	request.Header = cloneHTTPHeader(request.Header)
	if request.nodes != nil {
		request.nodes = append(make([]*xhtml.Node, 0, len(request.nodes)), request.nodes...)
	}
	return request
}

// ResourceResponse is an immutable-by-convention snapshot returned by a loader.
// The fetch boundary copies custom fetcher responses, including URL, header, body,
// and HTTP response metadata, before retaining them. Resource slice accessors copy
// only the slice, not the pointed-to responses or their fields. Consumers must
// treat this value and its referenced data as read-only.
type ResourceResponse struct {
	Request    ResourceRequest
	FinalURL   *url.URL
	StatusCode int
	Header     http.Header
	Body       []byte
	Response   *http.Response
	// ResponseRequestMetadataComplete declares that Response.Request carries
	// the complete request metadata for the response, including intentionally
	// empty fields such as Method or Header. When false, observer snapshots may
	// fill missing Method and Header values from the original ResourceRequest.
	ResponseRequestMetadataComplete bool
}

// OpenBody returns a new reader for the immutable body snapshot. Each call has
// an independent read position, so concurrent or repeated readers do not share
// the cursor in Response.Body. Closing the returned reader does not affect the
// snapshot or any other reader.
func (r *ResourceResponse) OpenBody() io.ReadCloser {
	if r == nil {
		return nil
	}
	return io.NopCloser(bytes.NewReader(r.Body))
}

// ResourceFetcher is the single network boundary for document and subresource
// loading. Implementations must honor cancellation and enforce both limits:
// maxBytes is a hard per-response body limit, and each retained body chunk must
// be preceded by a successful budget.Reserve for the same byte count. A shared
// budget may be used by concurrent Fetch calls; implementations must stop and
// return an error when reservation fails rather than retaining unaccounted data.
//
// When Response.Request contains the complete request that produced the response,
// implementations should set ResponseRequestMetadataComplete. Completeness applies
// to the request metadata as a whole, including intentionally empty Method or Header
// fields (for example, credentials stripped by redirect policy). Leave it false when
// request metadata is unavailable so observer snapshots can fill missing Method and
// Header values from ResourceResponse.Request. The zero value preserves the fallback
// behavior for existing custom fetcher implementations. Fetch receives an isolated
// copy of the request URL, headers, and internal node slice; mutating those fields
// does not mutate the caller's ResourceRequest. Returning a non-nil ResourceResponse
// transfers ownership of Response.Body to the pipeline: it is closed after the
// response metadata and canonical Body bytes have been snapshotted, including when
// Fetch also returns an error.
type ResourceFetcher interface {
	Fetch(context.Context, ResourceRequest, int64, *ResourceBudget) (*ResourceResponse, error)
}

// ConcurrentResourceFetcher is an explicit opt-in for bounded parallel fetches.
// Implementations must make concurrent Fetch calls safe; ordinary ResourceFetcher
// implementations remain sequential by default.
type ConcurrentResourceFetcher interface {
	ResourceFetcher
	SupportsConcurrentFetch() bool
}

const maxConcurrentSubresourceFetches = 4

type resourceFetchResult struct {
	response *ResourceResponse
	err      error
}

// cloneResourceResponse detaches the mutable response snapshot returned by a
// custom fetcher before the page pipeline or observers retain it. The response
// body reader is rebuilt from the canonical copied Body bytes.
func cloneResourceResponse(source *ResourceResponse) *ResourceResponse {
	if source == nil {
		return nil
	}
	cloned := *source
	cloned.Request = cloneResourceRequest(source.Request)
	cloned.FinalURL = cloneURL(source.FinalURL)
	cloned.Header = cloneHTTPHeader(source.Header)
	if source.Body != nil {
		cloned.Body = append(make([]byte, 0, len(source.Body)), source.Body...)
	}
	if source.Response != nil {
		response := cloneHTTPResponseMetadataGraph(source.Response, make(map[*http.Request]*http.Request), make(map[*http.Response]*http.Response))
		response.Body = io.NopCloser(bytes.NewReader(cloned.Body))
		cloned.Response = response
	}
	return &cloned
}

// cloneTLSConnectionState detaches mutable TLS state while preserving nil-versus-empty collection shapes.
func cloneTLSConnectionState(source *tls.ConnectionState) *tls.ConnectionState {
	if source == nil {
		return nil
	}
	state := *source
	if source.PeerCertificates != nil {
		state.PeerCertificates = make([]*x509.Certificate, len(source.PeerCertificates))
		for i, certificate := range source.PeerCertificates {
			if certificate != nil {
				state.PeerCertificates[i] = cloneCertificateSnapshot(certificate)
			}
		}
	}
	if source.VerifiedChains != nil {
		state.VerifiedChains = make([][]*x509.Certificate, len(source.VerifiedChains))
		for i, chain := range source.VerifiedChains {
			if chain == nil {
				continue
			}
			state.VerifiedChains[i] = make([]*x509.Certificate, len(chain))
			for j, certificate := range chain {
				if certificate != nil {
					state.VerifiedChains[i][j] = cloneCertificateSnapshot(certificate)
				}
			}
		}
	}
	if source.SignedCertificateTimestamps != nil {
		state.SignedCertificateTimestamps = make([][]byte, len(source.SignedCertificateTimestamps))
		for i, timestamp := range source.SignedCertificateTimestamps {
			if timestamp != nil {
				state.SignedCertificateTimestamps[i] = append([]byte{}, timestamp...)
			}
		}
	}
	if source.OCSPResponse != nil {
		state.OCSPResponse = append([]byte{}, source.OCSPResponse...)
	}
	if source.TLSUnique != nil {
		state.TLSUnique = append([]byte{}, source.TLSUnique...)
	}
	return &state
}

// closeResourceResponseBody releases the reader owned by a ResourceResponse.
func closeResourceResponseBody(response *ResourceResponse) {
	if response == nil || response.Response == nil || response.Response.Body == nil {
		return
	}
	// Detach before closing so repeated cleanup (including duplicate
	// references to the same response) cannot close the reader twice.
	body := response.Response.Body
	response.Response.Body = nil
	_ = body.Close()
}

// closeResourceResponses releases resources retained by an abandoned candidate.
func closeResourceResponses(resources []*ResourceResponse) {
	for _, response := range resources {
		closeResourceResponseBody(response)
	}
}

// closeResourceFetchResults releases successful batch responses not transferred
// to a navigation candidate or committed resource collection.
func closeResourceFetchResults(results []resourceFetchResult) {
	for i := range results {
		closeResourceResponseBody(results[i].response)
		results[i].response = nil
	}
}

// fetchResource gives custom fetchers an isolated request and response boundary.
func fetchResource(ctx context.Context, fetcher ResourceFetcher, request ResourceRequest, maxBytes int64, budget *ResourceBudget) (*ResourceResponse, error) {
	var taskErr error
	var taskResponse *ResourceResponse
	finishTask := resourceTaskTrackerFromContext(ctx).startWithResponse(request)
	var processorsRun int
	var processingErr error
	defer func() { finishTask(taskResponse, processorsRun, processingErr, taskErr) }()
	response, err := fetcher.Fetch(ctx, cloneResourceRequest(request), maxBytes, budget)
	if response != nil {
		// Fetch transfers ownership of its response body when it returns a
		// response. The retained snapshot gets a new reader backed by Body bytes.
		defer closeResourceResponseBody(response)
	}
	if err != nil {
		taskErr = redactResourceFetchError(err)
		return nil, taskErr
	}
	if response == nil {
		taskErr = errResourceFetcherEmptyResponse
		return nil, taskErr
	}
	retained := cloneResourceResponse(response)
	taskResponse = retained
	if tracker := resourceTaskTrackerFromContext(ctx); tracker != nil && tracker.page != nil {
		if count, processErr := tracker.page.processResourceResponse(ctx, retained); processErr != nil {
			processorsRun, processingErr = count, processErr
			taskErr = redactResourceFetchError(processErr)
			closeResourceResponseBody(retained)
			return nil, taskErr
		} else {
			processorsRun = count
		}
	}
	return retained, nil
}

// fetchResourceBatch fetches independent resources concurrently only when the
// configured fetcher explicitly advertises concurrency safety. Result slots
// preserve request order regardless of completion order.
func isNilResourceFetcher(fetcher ResourceFetcher) bool {
	value := reflect.ValueOf(fetcher)
	switch value.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Ptr, reflect.Slice:
		return value.IsNil()
	default:
		return false
	}
}

func fetchResourceBatch(ctx context.Context, fetcher ResourceFetcher, requests []ResourceRequest, maxBytes int64, budget *ResourceBudget) []resourceFetchResult {
	results := make([]resourceFetchResult, len(requests))
	if len(requests) == 0 {
		return results
	}
	if ctx == nil {
		err := errors.New("goheadless: resource batch context must not be nil")
		for i := range results {
			results[i].err = err
		}
		return results
	}
	if fetcher == nil || isNilResourceFetcher(fetcher) {
		err := errors.New("goheadless: resource batch fetcher must not be nil")
		for i := range results {
			results[i].err = err
		}
		return results
	}
	// Avoid invoking a custom capability callback when the caller has
	// already canceled the batch. The callback may block or have side effects.
	if err := ctx.Err(); err != nil {
		for i := range results {
			results[i].err = err
		}
		return results
	}
	concurrent, ok := fetcher.(ConcurrentResourceFetcher)
	if !ok || len(requests) == 1 || !concurrent.SupportsConcurrentFetch() {
		for i, request := range requests {
			if err := ctx.Err(); err != nil {
				results[i].err = err
				continue
			}
			results[i].response, results[i].err = fetchResource(ctx, fetcher, request, maxBytes, budget)
			if results[i].err == nil && results[i].response == nil {
				results[i].err = errResourceFetcherEmptyResponse
			}
		}
		// A fetcher may return a late response even after its context is canceled.
		// Do not expose any batch result once cancellation wins the completion race.
		if err := ctx.Err(); err != nil {
			for i := range results {
				closeResourceResponseBody(results[i].response)
				results[i].response = nil
				results[i].err = err
			}
		}
		return results
	}

	// Capability negotiation may block while the caller cancels the batch.
	// Avoid allocating a worker pool when no request can still be started.
	if err := ctx.Err(); err != nil {
		for i := range results {
			results[i].err = err
		}
		return results
	}

	workers := min(maxConcurrentSubresourceFetches, len(requests))
	jobs := make(chan int, len(requests))
	for i := range requests {
		jobs <- i
	}
	close(jobs)

	var wg sync.WaitGroup
	wg.Add(workers)
	for range workers {
		go func() {
			defer wg.Done()
			for i := range jobs {
				if err := ctx.Err(); err != nil {
					results[i].err = err
					continue
				}
				results[i].response, results[i].err = fetchResource(ctx, fetcher, requests[i], maxBytes, budget)
				if results[i].err == nil && results[i].response == nil {
					results[i].err = errResourceFetcherEmptyResponse
				}
			}
		}()
	}
	wg.Wait()

	if err := ctx.Err(); err != nil {
		for i := range results {
			closeResourceResponseBody(results[i].response)
			results[i].response = nil
			results[i].err = err
		}
	}
	return results
}

// HTTPResourceLoader uses net/http's concurrency-safe Client and opts into
// bounded parallel resource fetches.
func (l *HTTPResourceLoader) SupportsConcurrentFetch() bool {
	return l != nil && l.Client != nil
}

// errResourceBudgetExceeded distinguishes infrastructure limits from ordinary
// per-script network failures, which are reported through the script element.
var errResourceBudgetExceeded = errors.New("goheadless: resource budget exceeded")

// errResourceFetcherEmptyResponse reports a broken ResourceFetcher implementation.
var errResourceFetcherEmptyResponse = errors.New("goheadless: resource fetcher returned an empty response")

// ResourceBudget accounts for bytes within a navigation scope. Child budgets
// enforce narrower limits while atomically reserving the same bytes from their
// parent, so concurrent resource classes share the navigation-wide ceiling.
// ResourceBudget tracks bytes retained by a resource fetch and its ancestors.
// A positive maximum enforces a byte ceiling; a non-positive maximum is unlimited.
type ResourceBudget struct {
	mu     sync.Mutex
	max    int64
	used   int64
	parent *ResourceBudget
}

// NewResourceBudget creates a resource budget with the given byte ceiling.
// A non-positive maximum disables the local ceiling while retaining overflow checks.
func NewResourceBudget(maxBytes int64) *ResourceBudget {
	return &ResourceBudget{max: maxBytes}
}

// newChildResourceBudget adds a narrower accounting window while preserving
// aggregate navigation accounting in the parent budget.
func newChildResourceBudget(maxBytes int64, parent *ResourceBudget) *ResourceBudget {
	return &ResourceBudget{max: maxBytes, parent: parent}
}

func (b *ResourceBudget) Used() int64 {
	if b == nil {
		return 0
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.used
}

// Reserve atomically accounts for bytes consumed by a resource fetch. Custom
// ResourceFetcher implementations must call Reserve before retaining each chunk.
func (b *ResourceBudget) Reserve(n int64) bool {
	if b == nil {
		return true
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	if n < 0 || n > int64(^uint64(0)>>1)-b.used || (b.max > 0 && n > b.max-b.used) {
		return false
	}
	// A child reserves against its parent before publishing its own usage.
	// Parent budgets never call back into children, so this lock order is acyclic.
	if b.parent != nil && !b.parent.Reserve(n) {
		return false
	}
	b.used += n
	return true
}

// chromeDefaultAccept is the document navigation Accept value used by the
// default Chrome-like request profile. Subresource callers keep their
// resource-specific Accept values.
const chromeDefaultAccept = "text/html,application/xhtml+xml,application/xml;q=0.9,image/avif,image/webp,image/apng,*/*;q=0.8,application/signed-exchange;v=b3;q=0.7"

const chromeDefaultAcceptLanguage = "zh-CN,zh;q=0.9,en;q=0.8"

// applyDefaultBrowserHeaders fills browser-like request headers without
// overwriting values explicitly supplied by callers. Compression negotiation
// is deliberately left to net/http: this transport transparently supports gzip
// but does not implement every encoding advertised by desktop Chrome.
func applyDefaultBrowserHeaders(req *http.Request, resource ResourceRequest, userAgent string) {
	if req == nil {
		return
	}
	if userAgent == "" {
		userAgent = defaultUserAgent
	}
	if req.Header.Get("User-Agent") == "" {
		req.Header.Set("User-Agent", userAgent)
	}
	if req.Header.Get("Accept-Language") == "" {
		req.Header.Set("Accept-Language", chromeDefaultAcceptLanguage)
	}
	if req.Header.Get("Accept") == "" {
		req.Header.Set("Accept", chromeDefaultAccept)
	}

	switch resource.Kind {
	case ResourceKindDocument:
		setDefaultRequestHeader(req, "Sec-Fetch-Dest", "document")
		setDefaultRequestHeader(req, "Sec-Fetch-Mode", "navigate")
		setDefaultRequestHeader(req, "Sec-Fetch-Site", "none")
		setDefaultRequestHeader(req, "Sec-Fetch-User", "?1")
		setDefaultRequestHeader(req, "Upgrade-Insecure-Requests", "1")
	case ResourceKindStylesheet:
		setDefaultRequestHeader(req, "Sec-Fetch-Dest", "style")
		setDefaultRequestHeader(req, "Sec-Fetch-Mode", "no-cors")
	case ResourceKindImage:
		setDefaultRequestHeader(req, "Sec-Fetch-Dest", "image")
		setDefaultRequestHeader(req, "Sec-Fetch-Mode", "no-cors")
	case ResourceKindFont:
		setDefaultRequestHeader(req, "Sec-Fetch-Dest", "font")
		setDefaultRequestHeader(req, "Sec-Fetch-Mode", "cors")
	case ResourceKindClassicScript, ResourceKindModuleScript:
		setDefaultRequestHeader(req, "Sec-Fetch-Dest", "script")
		setDefaultRequestHeader(req, "Sec-Fetch-Mode", "no-cors")
	}
}

func setDefaultRequestHeader(req *http.Request, key, value string) {
	if req != nil && req.Header.Get(key) == "" {
		req.Header.Set(key, value)
	}
}

// HTTPResourceLoader is the shared bounded HTTP implementation used by page
// navigation and intended for all discovered subresource kinds.
type HTTPResourceLoader struct {
	Client    *http.Client
	UserAgent string
	Headers   http.Header
}

// downgradeAwareCookieJar preserves the configured jar for the initial request,
// but suppresses jar-managed cookies for HTTP requests after a TLS downgrade.
// net/http consults Client.Jar again when sending each redirect, after
// CheckRedirect has run, so deleting the redirect request's Cookie header alone
// is not sufficient.
type downgradeAwareCookieJar struct {
	jar       http.CookieJar
	mu        sync.RWMutex
	blockHTTP bool
}

func (j *downgradeAwareCookieJar) blockInsecureCookies() {
	j.mu.Lock()
	j.blockHTTP = true
	j.mu.Unlock()
}

func (j *downgradeAwareCookieJar) Cookies(u *url.URL) []*http.Cookie {
	j.mu.RLock()
	blocked := j.blockHTTP && u != nil && strings.EqualFold(u.Scheme, "http")
	j.mu.RUnlock()
	if blocked || j.jar == nil {
		return nil
	}
	return j.jar.Cookies(u)
}

func (j *downgradeAwareCookieJar) SetCookies(u *url.URL, cookies []*http.Cookie) {
	if j.jar != nil {
		j.jar.SetCookies(u, cookies)
	}
}

type redirectDowngradeState struct {
	mu         sync.RWMutex
	downgraded bool
}

func (s *redirectDowngradeState) mark() {
	s.mu.Lock()
	s.downgraded = true
	s.mu.Unlock()
}

func (s *redirectDowngradeState) active() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.downgraded
}

// downgradeAwareRoundTripper is the final enforcement boundary. CheckRedirect
// is intended to remove credentials, but the transport must also enforce the
// policy after net/http has finished constructing each redirected request.
type downgradeAwareRoundTripper struct {
	base  http.RoundTripper
	state *redirectDowngradeState
}

func (t *downgradeAwareRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	outgoing := req
	if req != nil && req.URL != nil && strings.EqualFold(req.URL.Scheme, "http") && t.state != nil && t.state.active() {
		outgoing = req.Clone(req.Context())
		outgoing.Header = req.Header.Clone()
		for _, header := range []string{"Authorization", "Proxy-Authorization", "Cookie", "Cookie2"} {
			outgoing.Header.Del(header)
		}
	}
	base := t.base
	if base == nil {
		base = http.DefaultTransport
	}
	return base.RoundTrip(outgoing)
}

// redactResourceFetchError masks URLs embedded in net/http's url.Error chain.
// A separately redacted resource label is not sufficient: formatting the wrapped
// url.Error with %w would otherwise print its original URL, including userinfo.
func redactResourceFetchError(err error) error {
	if err == nil {
		return nil
	}
	// errors.Join can carry several independent URL errors. Sanitize every
	// branch rather than allowing errors.As to select only the first one.
	if joined, ok := err.(interface{ Unwrap() []error }); ok {
		causes := joined.Unwrap()
		redacted := make([]error, len(causes))
		for i, cause := range causes {
			redacted[i] = redactResourceFetchError(cause)
		}
		return errors.Join(redacted...)
	}
	// Handle URL errors only at the node where they occur. Using errors.As
	// here would select the first URL error hidden inside an ordinary wrapper
	// and could discard sibling branches of a wrapped errors.Join.
	if urlErr, ok := err.(*url.Error); ok && urlErr != nil {
		diagnosticURL := "invalid URL"
		if parsed, parseErr := url.Parse(urlErr.URL); parseErr == nil {
			diagnosticURL = redactResourceTaskURL(parsed).String()
		}
		return &url.Error{
			Op:  urlErr.Op,
			URL: diagnosticURL,
			Err: redactResourceFetchError(urlErr.Err),
		}
	}
	// Preserve the cause chain while recursively sanitizing ordinary %w
	// wrappers. Their original Error string may contain an unsanitized cause,
	// so it must not be retained verbatim.
	if cause := errors.Unwrap(err); cause != nil {
		return fmt.Errorf("%w", redactResourceFetchError(cause))
	}
	return err
}

func (l *HTTPResourceLoader) Fetch(ctx context.Context, resource ResourceRequest, maxBytes int64, budget *ResourceBudget) (*ResourceResponse, error) {
	if l == nil || l.Client == nil {
		return nil, errors.New("goheadless: resource loader is not initialized")
	}
	if ctx == nil {
		return nil, errors.New("goheadless: resource context must not be nil")
	}
	if resource.URL == nil || (!asciiEqualFold(resource.URL.Scheme, "http") && !asciiEqualFold(resource.URL.Scheme, "https")) || resource.URL.Host == "" || resource.URL.Opaque != "" {
		return nil, errors.New("goheadless: resource URL must be absolute HTTP(S)")
	}
	// URL schemes are case-insensitive. Normalize only the per-request copy
	// because net/http transports recognize the canonical lowercase forms.
	requestURL := cloneURL(resource.URL)
	requestURL.Scheme = strings.ToLower(requestURL.Scheme)
	if maxBytes <= 0 {
		return nil, errors.New("goheadless: resource byte limit must be positive")
	}
	method := resource.Method
	if method == "" {
		method = http.MethodGet
	}
	req, err := http.NewRequestWithContext(ctx, method, requestURL.String(), nil)
	if err != nil {
		// net/url parse errors can embed the complete input URL, including
		// userinfo. Classify the failure without exposing the parser details.
		category := "invalid request method"
		var urlErr *url.Error
		if errors.As(err, &urlErr) {
			category = "invalid request URL"
		}
		return nil, fmt.Errorf("goheadless: create %s request: %s", resource.Kind, category)
	}
	// RoundTrippers observe the URL before net/http writes the request line;
	// normalize an empty HTTP path to the effective origin-form slash.
	if req.URL.Path == "" {
		req.URL.Path = "/"
	}
	for key, values := range l.Headers {
		for _, value := range values {
			req.Header.Add(key, value)
		}
	}
	for key, values := range resource.Header {
		req.Header.Del(key)
		for _, value := range values {
			req.Header.Add(key, value)
		}
	}
	applyDefaultBrowserHeaders(req, resource, l.UserAgent)
	// A custom RoundTripper may ignore an already-canceled request context.
	// Avoid invoking transport code when cancellation has already won.
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	// Work on a shallow client copy so per-fetch redirect hardening never
	// mutates a client shared by pages or concurrent resource fetches. Go's
	// default redirect policy can forward sensitive headers across a scheme
	// downgrade when the hostname is unchanged; strip credentials on every
	// TLS downgrade, even when the hostname is unchanged.
	client := *l.Client
	var redirectJar *downgradeAwareCookieJar
	if client.Jar != nil {
		redirectJar = &downgradeAwareCookieJar{jar: client.Jar}
		client.Jar = redirectJar
	}
	previousCheckRedirect := client.CheckRedirect
	// Enforce the downgrade policy at the transport boundary as well as in
	// CheckRedirect, so headers copied or reintroduced while net/http builds
	// a later redirect cannot reach the wire.
	downgradeState := &redirectDowngradeState{}
	client.Transport = &downgradeAwareRoundTripper{base: client.Transport, state: downgradeState}
	client.CheckRedirect = func(next *http.Request, via []*http.Request) error {
		var policyErr error
		if previousCheckRedirect != nil {
			policyErr = previousCheckRedirect(next, via)
		} else if len(via) >= 10 {
			policyErr = errors.New("stopped after 10 redirects")
		}
		if len(via) > 0 && via[len(via)-1].URL != nil &&
			strings.EqualFold(via[len(via)-1].URL.Scheme, "https") &&
			strings.EqualFold(next.URL.Scheme, "http") {
			downgradeState.mark()
		}
		if downgradeState.active() {
			for _, header := range []string{"Authorization", "Proxy-Authorization", "Cookie", "Cookie2"} {
				next.Header.Del(header)
				// net/http's redirect header copier can source values from the
				// initial request again on a later hop. Clear the internal
				// redirect-chain snapshots too; Fetch keeps its public request
				// snapshot separately from these per-call request objects.
				for _, previous := range via {
					if previous != nil && previous.Header != nil {
						previous.Header.Del(header)
					}
				}
			}
			// net/http adds CookieJar cookies after CheckRedirect when the next
			// request is sent. Keep the jar from reintroducing credentials on
			// this or subsequent insecure redirect hops.
			if redirectJar != nil {
				redirectJar.blockInsecureCookies()
			}
		}
		return policyErr
	}
	resp, err := client.Do(req)
	if err != nil {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return nil, ctxErr
		}
		return nil, fmt.Errorf("goheadless: fetch %s %s: %w", resource.Kind, resource.URL.Redacted(), redactResourceFetchError(err))
	}
	defer resp.Body.Close()
	if resp.Request != nil && resp.Request.URL != nil {
		req.URL = resp.Request.URL
	}

	body := make([]byte, 0, 32*1024)
	buffer := make([]byte, 32*1024)
	for {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		n, readErr := resp.Body.Read(buffer)
		if n > 0 {
			if int64(len(body))+int64(n) > maxBytes {
				return nil, fmt.Errorf("%w: %s exceeds %d byte resource limit", errResourceBudgetExceeded, resource.Kind, maxBytes)
			}
			if !budget.Reserve(int64(n)) {
				return nil, fmt.Errorf("%w: navigation resource byte budget exceeded", errResourceBudgetExceeded)
			}
			body = append(body, buffer[:n]...)
		}
		// A body reader may report its own error after the request context is
		// canceled. Preserve accounting for bytes already consumed, but let
		// cancellation determine the fetch result.
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if readErr == io.EOF {
			break
		}
		if readErr != nil {
			return nil, fmt.Errorf("goheadless: read %s response: %w", resource.Kind, redactResourceFetchError(readErr))
		}
		if n == 0 {
			return nil, io.ErrNoProgress
		}
	}
	// Cancellation can race with the final EOF read; check again before
	// publishing a completed response snapshot.
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	finalURL := req.URL
	if resp.Request != nil && resp.Request.URL != nil {
		finalURL = resp.Request.URL
	}
	responseSnapshot := new(http.Response)
	*responseSnapshot = *resp
	responseSnapshot.Header = resp.Header.Clone()
	responseSnapshot.Trailer = resp.Trailer.Clone()
	responseSnapshot.TransferEncoding = append([]string(nil), resp.TransferEncoding...)
	responseRequest := req
	if resp.Request != nil {
		responseRequest = resp.Request
	}
	responseSnapshot.Request = cloneRequestSnapshot(responseRequest)
	responseSnapshot.Request.URL = cloneURL(finalURL)
	responseSnapshot.Body = io.NopCloser(bytes.NewReader(body))
	requestSnapshot := resource
	requestSnapshot.URL = cloneURL(resource.URL)
	requestSnapshot.Header = resource.Header.Clone()
	return &ResourceResponse{
		Request: requestSnapshot, FinalURL: cloneURL(finalURL), StatusCode: resp.StatusCode,
		Header: resp.Header.Clone(), Body: body, Response: responseSnapshot,
		ResponseRequestMetadataComplete: resp.Request != nil,
	}, nil
}

// asciiEqualFold compares protocol tokens using ASCII-only case folding.
// URI schemes are ASCII tokens; Unicode case-fold equivalents are not valid
// substitutes for their ASCII letters.
func asciiEqualFold(a, b string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := 0; i < len(a); i++ {
		ac, bc := a[i], b[i]
		if ac >= 'A' && ac <= 'Z' {
			ac += 'a' - 'A'
		}
		if bc >= 'A' && bc <= 'Z' {
			bc += 'a' - 'A'
		}
		if ac != bc {
			return false
		}
	}
	return true
}

func cloneURL(source *url.URL) *url.URL {
	if source == nil {
		return nil
	}
	cloned := *source
	return &cloned
}

// ScriptKind and ScriptScheduling describe script intent independently of any
// JavaScript engine. Only classic scripts are initially executable.
type ScriptKind uint8

const (
	ScriptKindClassic ScriptKind = iota
	ScriptKindModule
	ScriptKindUnsupported
)

type ScriptScheduling uint8

const (
	ScriptSchedulingParserBlocking ScriptScheduling = iota
	ScriptSchedulingAsync
	ScriptSchedulingDefer
)

type ScriptRecord struct {
	node         *xhtml.Node
	SourceURL    *url.URL
	InlineSource string
	Kind         ScriptKind
	Scheduling   ScriptScheduling
	Order        int
	External     bool
	// BlockingStylesheetOrders identifies applicable stylesheet resources
	// encountered before this parser-blocking classic script.
	BlockingStylesheetOrders []int
}

type ScriptExecution struct {
	Record   ScriptRecord
	Source   string
	Document *Document
	BaseURL  *url.URL
	// Runtime is an opaque engine-owned realm handle. Pipeline code never
	// inspects or mutates it; the selected ScriptExecutor owns its type.
	Runtime any
}

// ScriptExecutor is the replaceable boundary between navigation and a JS
// engine. It is invoked only by the page/navigation owner, never by fetch workers.
type ScriptExecutor interface {
	Execute(context.Context, ScriptExecution) error
}

type ScriptExecutorFunc func(context.Context, ScriptExecution) error

func (f ScriptExecutorFunc) Execute(ctx context.Context, execution ScriptExecution) error {
	if f == nil {
		return errors.New("goheadless: script executor is not configured")
	}
	return f(ctx, execution)
}

// CSSImport describes a top-level CSS @import discovered by the local parser.
type CSSImport struct {
	URL   string
	Media string
}

// SetStylesheetProcessor configures the parser used for external, imported,
// and embedded stylesheets. Configure it before the first navigation so every
// stylesheet in a navigation observes one stable parser implementation.
func (p *Page) SetStylesheetProcessor(processor StylesheetProcessor) error {
	if p == nil {
		return errors.New("goheadless: cannot configure a stylesheet processor on a nil Page")
	}
	if processor == nil || isNilStylesheetProcessor(processor) {
		return errors.New("goheadless: stylesheet processor must not be nil")
	}
	p.navigation.mu.Lock()
	defer p.navigation.mu.Unlock()
	if p.closed {
		return errors.New("goheadless: cannot configure a stylesheet processor on a closed Page")
	}
	if p.navigation.sequence != 0 {
		return errors.New("goheadless: stylesheet processor must be configured before the first navigation")
	}
	p.pipeline.stylesheetProcessor = processor
	return nil
}

func isNilStylesheetProcessor(processor StylesheetProcessor) bool {
	value := reflect.ValueOf(processor)
	switch value.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Ptr, reflect.Slice:
		return value.IsNil()
	default:
		return false
	}
}

// StylesheetModel is the parsed CSS payload attached to a candidate document.
type StylesheetModel struct {
	Href      *url.URL
	Source    string
	Order     int
	Inline    bool
	Imports   []CSSImport
	FontFaces []CSSFontFace
	rules     []cssRule
}

// StylesheetProcessor must be a pure parsing boundary; implementations do no I/O.
type StylesheetProcessor interface {
	ParseStylesheet(context.Context, string, *url.URL) (*StylesheetModel, error)
}

type ResourceDiscovery struct {
	Resources []ResourceRequest
	Scripts   []ScriptRecord
}

// cssFontFaceConditionsApply keeps font discovery and registration aligned with
// the stylesheet conditions active for the current page viewport. Missing viewport
// dimensions fail closed for media-qualified faces.
func cssFontFaceConditionsApply(face CSSFontFace, viewport ...int) bool {
	width, height := 0, 0
	if len(viewport) >= 2 {
		width, height = viewport[0], viewport[1]
	}
	return cssConditionsApply(face.Media, face.Supports, width, height)
}

// cssFontFaceRegistrationIdentity collapses insignificant descriptor
// whitespace before deduplicating aliases of the same downloaded SFNT. The
// unicode-range remains part of the identity because separate ranges are
// distinct matching rules even when they share the same resource.
func cssFontFaceRegistrationIdentity(face CSSFontFace) string {
	normalize := func(value string) string {
		return strings.ToLower(strings.Join(strings.Fields(strings.TrimSpace(value)), " "))
	}
	return strings.Join([]string{
		normalize(face.Family),
		normalize(face.Style),
		normalize(face.Weight),
		normalize(face.Stretch),
		normalize(face.UnicodeRange),
	}, "\x00")
}

// fontFaceRegistrationsForResource binds a decoded SFNT resource only to
// matching @font-face rules whose media and supports conditions are active.
// cssFontFaceSourceSupportsSFNT keeps resource discovery and registration
// aligned: a shared URL must not make an unsupported source format eligible
// merely because another @font-face references the same URL as SFNT.
func cssFontFaceSourceSupportsSFNT(source CSSFontFaceSource) bool {
	format := strings.ToLower(strings.TrimSpace(source.Format))
	switch format {
	case "", "truetype", "opentype", "sfnt":
	default:
		return false
	}
	// This renderer currently implements variable-font technology hints only.
	// A src candidate requiring any other technology must be skipped rather
	// than loaded as though its advanced features were understood.
	for _, technology := range source.Tech {
		switch strings.ToLower(strings.TrimSpace(technology)) {
		case "variations":
			// Supported by the SFNT variation-axis implementation.
		default:
			return false
		}
	}
	return true
}

func fontFaceRegistrationsForResource(stylesheets []*StylesheetModel, fontURL *url.URL, font *FontContainer, viewport ...int) []sfntFontRegistration {
	if fontURL == nil || font == nil {
		return nil
	}
	key := stylesheetURLKey(fontURL)
	registrations := make([]sfntFontRegistration, 0)
	seen := make(map[string]struct{})
	faceOrder := 0
	for _, stylesheet := range stylesheets {
		if stylesheet == nil || stylesheet.Href == nil {
			continue
		}
		for _, face := range stylesheet.FontFaces {
			currentFaceOrder := faceOrder
			faceOrder++
			if !cssFontFaceConditionsApply(face, viewport...) {
				continue
			}
			for _, source := range face.Sources {
				if source.URL == "" || !cssFontFaceSourceSupportsSFNT(source) {
					continue
				}
				resolved := resolveResourceURL(stylesheet.Href, source.URL)
				if resolved == nil || (resolved.Scheme != "http" && resolved.Scheme != "https") || stylesheetURLKey(resolved) != key {
					continue
				}
				identity := cssFontFaceRegistrationIdentity(face)
				if _, exists := seen[identity]; exists {
					continue
				}
				seen[identity] = struct{}{}
				registrations = append(registrations, sfntFontRegistration{
					Font: font, Family: face.Family, Style: face.Style, Weight: face.Weight, Stretch: face.Stretch, UnicodeRange: face.UnicodeRange,
					FaceOrder: currentFaceOrder,
				})
			}
		}
	}
	return registrations
}

// appendFirstSuccessfulFontFaceRegistrations preserves the order of CSS src
// alternatives. Requests are consumed in source order, so the first candidate
// that fetched and decoded successfully wins for its originating @font-face.
// Rules with distinct descriptors remain independent; equivalent registrations
// that share one URL continue to use the existing descriptor deduplication.
func appendFirstSuccessfulFontFaceRegistrations(
	dst []sfntFontRegistration,
	seen map[int]struct{},
	registrations []sfntFontRegistration,
) []sfntFontRegistration {
	for _, registration := range registrations {
		if _, exists := seen[registration.FaceOrder]; exists {
			continue
		}
		seen[registration.FaceOrder] = struct{}{}
		dst = append(dst, registration)
	}
	return dst
}

// fontFaceResourceNeeded reports whether a URL can still satisfy at least one
// active @font-face rule that has not already registered a successful source.
// This lets navigation avoid fetching later src alternatives after a face wins.
func fontFaceResourceNeeded(stylesheets []*StylesheetModel, fontURL *url.URL, registered map[int]struct{}, viewport ...int) bool {
	if fontURL == nil {
		return false
	}
	key := stylesheetURLKey(fontURL)
	faceOrder := 0
	for _, stylesheet := range stylesheets {
		if stylesheet == nil || stylesheet.Href == nil {
			continue
		}
		for _, face := range stylesheet.FontFaces {
			currentFaceOrder := faceOrder
			faceOrder++
			if _, exists := registered[currentFaceOrder]; exists || !cssFontFaceConditionsApply(face, viewport...) {
				continue
			}
			for _, source := range face.Sources {
				if source.URL == "" || !cssFontFaceSourceSupportsSFNT(source) {
					continue
				}
				resolved := resolveResourceURL(stylesheet.Href, source.URL)
				if resolved != nil && (resolved.Scheme == "http" || resolved.Scheme == "https") && stylesheetURLKey(resolved) == key {
					return true
				}
			}
		}
	}
	return false
}

// fontFaceEligibleForResource identifies unresolved faces for which fontURL is
// the first supported remote src candidate not already attempted. A decoded URL
// may be reused by another face later, but must not bypass that face's earlier
// candidates merely because another rule discovered the shared URL first.
func fontFaceEligibleForResource(
	stylesheets []*StylesheetModel,
	fontURL *url.URL,
	attempted map[string]struct{},
	registered map[int]struct{},
	viewport ...int,
) map[int]struct{} {
	if fontURL == nil {
		return nil
	}
	targetKey := stylesheetURLKey(fontURL)
	eligible := make(map[int]struct{})
	faceOrder := 0
	for _, stylesheet := range stylesheets {
		if stylesheet == nil || stylesheet.Href == nil {
			continue
		}
		for _, face := range stylesheet.FontFaces {
			currentFaceOrder := faceOrder
			faceOrder++
			if _, exists := registered[currentFaceOrder]; exists || !cssFontFaceConditionsApply(face, viewport...) {
				continue
			}
			for _, source := range face.Sources {
				if source.URL == "" || !cssFontFaceSourceSupportsSFNT(source) {
					continue
				}
				resolved := resolveResourceURL(stylesheet.Href, source.URL)
				if resolved == nil || (resolved.Scheme != "http" && resolved.Scheme != "https") {
					continue
				}
				key := stylesheetURLKey(resolved)
				if key == targetKey {
					eligible[currentFaceOrder] = struct{}{}
					break
				}
				if _, wasAttempted := attempted[key]; !wasAttempted {
					break
				}
			}
		}
	}
	return eligible
}

// discoverFontFaceResources resolves active downloadable SFNT candidates in
// stylesheet order. Unsupported compressed web-font formats are skipped
// because FontContainer accepts SFNT only.
// fontFaceLocalRegistrations resolves local() candidates against fonts already
// configured through the built-in SFNT renderer. It deliberately does not
// inspect host-installed fonts or invoke platform APIs.
func fontFaceLocalRegistrations(
	stylesheets []*StylesheetModel,
	available *SFNTFontSet,
	registered map[int]struct{},
	attemptedURLs map[string]struct{},
	viewport ...int,
) ([]sfntFontRegistration, map[int]struct{}) {
	newlyRegistered := make(map[int]struct{})
	if available == nil || len(available.fonts) == 0 {
		return nil, newlyRegistered
	}
	if registered == nil {
		registered = make(map[int]struct{})
	}
	registrations := make([]sfntFontRegistration, 0)
	faceOrder := 0
	for _, stylesheet := range stylesheets {
		if stylesheet == nil || stylesheet.Href == nil {
			continue
		}
		for _, face := range stylesheet.FontFaces {
			currentFaceOrder := faceOrder
			faceOrder++
			if _, exists := registered[currentFaceOrder]; exists || !cssFontFaceConditionsApply(face, viewport...) {
				continue
			}
			for _, source := range face.Sources {
				if !cssFontFaceSourceSupportsSFNT(source) {
					continue
				}
				if source.URL != "" {
					resolved := resolveResourceURL(stylesheet.Href, source.URL)
					if resolved == nil || (resolved.Scheme != "http" && resolved.Scheme != "https") {
						continue
					}
					if _, attempted := attemptedURLs[stylesheetURLKey(resolved)]; !attempted {
						// A preceding remote source has not failed yet. Preserve src order.
						break
					}
					continue
				}
				localName := normalizeCSSFontFamilyName(source.Local)
				if localName == "" {
					continue
				}
				var matched *FontContainer
				for i, candidate := range available.fonts {
					if candidate == nil || i >= len(available.faces) {
						continue
					}
					info := available.faces[i]
					fullName := normalizeCSSFontFamilyName(info.family + " " + info.subfamily)
					names, _ := candidate.Names()
					postScriptName := normalizeCSSFontFamilyName(names.PostScriptName)
					if strings.EqualFold(localName, normalizeCSSFontFamilyName(info.family)) ||
						(fullName != "" && strings.EqualFold(localName, fullName)) ||
						(postScriptName != "" && strings.EqualFold(localName, postScriptName)) {
						matched = candidate
						break
					}
				}
				if matched == nil {
					continue
				}
				registrations = append(registrations, sfntFontRegistration{
					Font: matched, Family: face.Family, Style: face.Style, Weight: face.Weight,
					Stretch: face.Stretch, UnicodeRange: face.UnicodeRange, FaceOrder: currentFaceOrder,
				})
				newlyRegistered[currentFaceOrder] = struct{}{}
				break
			}
		}
	}
	return registrations, newlyRegistered
}

func discoverFontFaceResources(stylesheets []*StylesheetModel, viewport ...int) []ResourceRequest {
	requests := make([]ResourceRequest, 0)
	seen := make(map[string]struct{})
	for _, stylesheet := range stylesheets {
		if stylesheet == nil || stylesheet.Href == nil {
			continue
		}
		for _, face := range stylesheet.FontFaces {
			if !cssFontFaceConditionsApply(face, viewport...) {
				continue
			}
			for _, source := range face.Sources {
				if source.URL == "" {
					continue
				}
				if !cssFontFaceSourceSupportsSFNT(source) {
					continue
				}
				resolved := resolveResourceURL(stylesheet.Href, source.URL)
				if resolved == nil || (resolved.Scheme != "http" && resolved.Scheme != "https") {
					continue
				}
				key := stylesheetURLKey(resolved)
				if _, exists := seen[key]; exists {
					continue
				}
				seen[key] = struct{}{}
				requests = append(requests, ResourceRequest{
					URL: resolved, Kind: ResourceKindFont, Initiator: "css-font-face",
					Order: len(requests), Method: http.MethodGet,
					Header: http.Header{"Accept": []string{"font/otf,font/ttf,application/font-sfnt,*/*;q=0.1"}},
				})
			}
		}
	}
	return requests
}

// ScriptResourceCheckpoint describes the resources that must be ready before
// one parser-blocking classic script can execute. It is a plan only: navigation
// owns fetching, cancellation, and budget enforcement.
type ScriptResourceCheckpoint struct {
	Script         ScriptRecord
	Stylesheets    []ResourceRequest
	ExternalScript *ResourceRequest
}

// BuildScriptResourceCheckpoints resolves each parser-blocking classic script's
// stylesheet order snapshot against discovered requests. Later stylesheets and
// async/deferred/module scripts are deliberately excluded.
func BuildScriptResourceCheckpoints(discovery ResourceDiscovery) []ScriptResourceCheckpoint {
	stylesheets := make(map[int]ResourceRequest)
	scripts := make(map[int]ResourceRequest)
	for _, request := range discovery.Resources {
		switch request.Kind {
		case ResourceKindStylesheet:
			stylesheets[request.Order] = request
		case ResourceKindClassicScript:
			scripts[request.Order] = request
		}
	}
	checkpoints := make([]ScriptResourceCheckpoint, 0)
	for _, record := range discovery.Scripts {
		if record.Kind != ScriptKindClassic || record.Scheduling != ScriptSchedulingParserBlocking {
			continue
		}
		checkpoint := ScriptResourceCheckpoint{Script: record}
		checkpoint.Script.BlockingStylesheetOrders = append([]int(nil), record.BlockingStylesheetOrders...)
		for _, order := range record.BlockingStylesheetOrders {
			if request, ok := stylesheets[order]; ok {
				checkpoint.Stylesheets = append(checkpoint.Stylesheets, request)
			}
		}
		if record.External {
			if request, ok := scripts[record.Order]; ok {
				copy := request
				checkpoint.ExternalScript = &copy
			}
		}
		checkpoints = append(checkpoints, checkpoint)
	}
	return checkpoints
}

// runParserBlockingScriptSession advances one live parser session and invokes
// handle immediately after each parser-blocking classic script is completed.
// The callback runs before the parser is resumed, so it can prepare dependent
// stylesheets and execute the script against the same live document.
func runParserBlockingScriptSession(
	ctx context.Context,
	session HTMLDocumentParserSession,
	baseURL *url.URL,
	viewportWidth, viewportHeight int,
	handle func(context.Context, *Element, ScriptResourceCheckpoint) error,
) error {
	if ctx == nil {
		return errors.New("goheadless: parser script session context must not be nil")
	}
	if session == nil || session.Document() == nil {
		return errors.New("goheadless: parser script session is not initialized")
	}
	if baseURL == nil {
		return errors.New("goheadless: parser script session base URL must not be nil")
	}
	if handle == nil {
		return errors.New("goheadless: parser script session handler must not be nil")
	}
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		element, err := session.NextScript()
		if err != nil {
			return err
		}
		if element == nil {
			return nil
		}
		if element.node == nil {
			return errors.New("goheadless: parser yielded a script without a DOM node")
		}
		discovery := session.Document().DiscoverResourcesForViewport(baseURL, viewportWidth, viewportHeight)
		for _, checkpoint := range BuildScriptResourceCheckpoints(discovery) {
			if checkpoint.Script.node != element.node {
				continue
			}
			if err := ctx.Err(); err != nil {
				return err
			}
			if err := handle(ctx, element, checkpoint); err != nil {
				return err
			}
			break
		}
	}
}

// removeCSSMediaComments applies CSS comment removal before media-query
// token parsing. Comments are removed without inserting whitespace, so tokens
// on either side remain adjacent exactly as CSS tokenization requires.
func removeCSSMediaComments(raw string) (string, bool) {
	var out strings.Builder
	out.Grow(len(raw))
	var quote byte
	for i := 0; i < len(raw); {
		ch := raw[i]
		if ch == '\\' {
			next := consumeCSSEscape(raw, i)
			if next <= i+1 || next > len(raw) {
				return "", false
			}
			out.WriteString(raw[i:next])
			i = next
			continue
		}
		if quote != 0 {
			out.WriteByte(ch)
			if ch == quote {
				quote = 0
			} else if ch == '\n' || ch == '\r' || ch == '\f' {
				return "", false
			}
			i++
			continue
		}
		if ch == '"' || ch == 39 {
			quote = ch
			out.WriteByte(ch)
			i++
			continue
		}
		if next, comment := skipCSSComment(raw, i); comment {
			if next < 2 || raw[next-2:next] != "*/" {
				return "", false
			}
			i = next
			continue
		}
		out.WriteByte(ch)
		i++
	}
	return out.String(), quote == 0
}

// stylesheetMediaApplies retains media-type-only matching for callers without
// viewport dimensions. Navigation uses stylesheetMediaAppliesForViewport.
func stylesheetMediaApplies(raw string) bool {
	return stylesheetMediaAppliesForViewport(raw, 0, 0)
}

// stylesheetMediaAppliesForViewport evaluates media lists and a bounded,
// deterministic subset of CSS viewport features. Unknown features fail closed.
// cssMediaOperatorBoundariesValid checks conjunction/disjunction token
// boundaries on the original source, before comments are removed. Removing a
// comment first can join adjacent tokens and hide malformed operator syntax.
func isCSSMediaIdentifierContinuation(ch byte) bool {
	return ch == '-' || ch == '_' ||
		(ch >= 'a' && ch <= 'z') ||
		(ch >= 'A' && ch <= 'Z') ||
		(ch >= '0' && ch <= '9') || ch >= 0x80
}

// cssMediaIdentifierStartBeforeComment finds the start of the identifier
// immediately before a comment. Whitespace consumed as the terminator of a
// hexadecimal CSS escape is part of that identifier, not a token boundary.
func cssMediaIdentifierStartBeforeComment(raw string, end int) int {
	// Scan forward so escape-terminating whitespace is consumed as part of
	// the identifier by consumeCSSEscape rather than treated as a separator.
	tokenStart := 0
	var quote byte
	for i := 0; i < end; {
		ch := raw[i]
		if ch == '\\' {
			next := consumeCSSEscape(raw, i)
			if next <= i+1 || next > end {
				return tokenStart
			}
			i = next
			continue
		}
		if quote != 0 {
			if ch == quote {
				quote = 0
			}
			i++
			continue
		}
		if next, comment := skipCSSComment(raw, i); comment {
			if next > end {
				return tokenStart
			}
			i = next
			continue
		}
		if ch == '"' || ch == '\'' {
			quote = ch
			tokenStart = i + 1
			i++
			continue
		}
		if isCSSMediaWhitespace(ch) || !isCSSMediaIdentifierContinuation(ch) {
			tokenStart = i + 1
		}
		i++
	}
	return tokenStart
}

func cssMediaOperatorBoundariesValid(raw string) bool {
	var quote byte
	previousWhitespace := false
	var previousNonCommentByte byte

	for i := 0; i < len(raw); i++ {
		ch := raw[i]

		if ch == '\\' {
			next := consumeCSSEscape(raw, i)
			if next <= i+1 || next > len(raw) {
				return false
			}
			i = next - 1
			// A CSS escape (including its optional terminating whitespace)
			// remains part of the identifier and cannot create a boundary.
			previousWhitespace = false
			previousNonCommentByte = '\\'
			continue
		}

		if quote != 0 {
			if ch == quote {
				quote = 0
			} else if ch == '\n' || ch == '\r' || ch == '\f' {
				return false
			}
			previousNonCommentByte = ch
			previousWhitespace = false
			continue
		}

		if next, comment := skipCSSComment(raw, i); comment {
			if next < 2 || raw[next-2:next] != "*/" {
				return false
			}
			// A comment cannot create the missing boundary between a known
			// media type and a following logical operator. Keep this separate
			// from ordinary identifier joining: e.g. col/*...*/or is "color".
			identifierStart := cssMediaIdentifierStartBeforeComment(raw, i)
			joinedEscapedIdentifierOperator := false
			if identifierStart < i {
				mediaTypeToken := strings.ToLower(raw[identifierStart:i])
				// Do not decode a partial identifier ending at a comment to
				// recognize a media type. The comment is removed before CSS
				// tokenization, so an escaped prefix followed by "and"/"or"
				// continues the same identifier (for example,
				// s\\63 reen/**/and becomes screenand), not an operator.
				// Consume that keyword as part of the joined identifier here;
				// this also prevents a comment from exposing it to the operator
				// scanner as a fresh token.
				if !previousWhitespace && strings.Contains(mediaTypeToken, "\\") {
					operatorStart := next
					for operatorStart < len(raw) {
						commentEnd, anotherComment := skipCSSComment(raw, operatorStart)
						if !anotherComment {
							break
						}
						if commentEnd < 2 || raw[commentEnd-2:commentEnd] != "*/" {
							return false
						}
						operatorStart = commentEnd
					}
					for _, operator := range []string{"and", "or"} {
						end := operatorStart + len(operator)
						if end <= len(raw) && strings.EqualFold(raw[operatorStart:end], operator) &&
							(end == len(raw) || !isCSSMediaIdentifierContinuation(raw[end]) && raw[end] != '\\') {
							// A recognized escaped media type followed directly by
							// "and(" or "or(" is malformed: comments cannot supply
							// the whitespace required after a logical operator.
							if end < len(raw) && raw[end] == '(' {
								// With no real whitespace before the comment,
								// the escaped prefix and operator spelling form
								// one identifier after comment removal. The
								// following parenthesis cannot turn that joined
								// identifier into a valid media-type conjunction.
								return false
							}
							joinedEscapedIdentifierOperator = true
							i = end - 1
							break
						}
					}
				}
				// Keep the missing-whitespace guard for literal media-type
				// tokens such as screen/**/and.
				isMediaType := !strings.Contains(mediaTypeToken, "\\") &&
					isCSSMediaType(mediaTypeToken)
				if isMediaType {
					operatorStart := next
					for operatorStart < len(raw) {
						commentEnd, anotherComment := skipCSSComment(raw, operatorStart)
						if !anotherComment {
							break
						}
						if commentEnd < 2 || raw[commentEnd-2:commentEnd] != "*/" {
							return false
						}
						operatorStart = commentEnd
					}
					for _, operator := range []string{"and", "or"} {
						end := operatorStart + len(operator)
						if end <= len(raw) && strings.EqualFold(raw[operatorStart:end], operator) &&
							(end == len(raw) || !isCSSMediaIdentifierContinuation(raw[end]) && raw[end] != '\\') {
							return false
						}
					}
				}
			}
			// Comments disappear but do not create whitespace. Preserve the
			// preceding source token byte across the comment.
			if !joinedEscapedIdentifierOperator {
				i = next - 1
			}
			continue
		}

		if ch == '"' || ch == 39 {
			quote = ch
			previousWhitespace = false
			previousNonCommentByte = ch
			continue
		}

		for _, operator := range []string{"and", "or"} {
			if i+len(operator) > len(raw) ||
				!strings.EqualFold(raw[i:i+len(operator)], operator) {
				continue
			}

			// Do not recognize a keyword embedded in an identifier, including
			// identifiers continued through comments or CSS escapes.
			if isCSSMediaIdentifierContinuation(previousNonCommentByte) ||
				previousNonCommentByte == '\\' {
				continue
			}
			if i+len(operator) < len(raw) {
				next := raw[i+len(operator)]
				if isCSSMediaIdentifierContinuation(next) || next == '\\' {
					continue
				}
			}

			leftBoundary := i == 0 || previousWhitespace || previousNonCommentByte == ')'
			if !leftBoundary {
				return false
			}

			nextIndex := i + len(operator)
			for nextIndex < len(raw) {
				next, comment := skipCSSComment(raw, nextIndex)
				if !comment {
					break
				}
				if next < 2 || raw[next-2:next] != "*/" {
					return false
				}
				nextIndex = next
			}
			// A comment cannot stand in for the required whitespace after
			// a logical operator.
			if nextIndex >= len(raw) || !isCSSMediaWhitespace(raw[nextIndex]) {
				return false
			}
		}

		previousWhitespace = isCSSMediaWhitespace(ch)
		previousNonCommentByte = ch
	}

	return quote == 0
}

func stylesheetMediaAppliesForViewport(raw string, width, height int) bool {
	if !cssMediaOperatorBoundariesValid(raw) {
		return false
	}
	var validComments bool
	raw, validComments = removeCSSMediaComments(raw)
	if !validComments {
		return false
	}
	raw = strings.ToLower(strings.TrimSpace(raw))
	if raw == "" {
		return true
	}
	clauses, balanced := splitCSSMediaList(raw)
	if !balanced {
		return false
	}
	for _, clause := range clauses {
		clause = strings.TrimSpace(clause)
		// Media Queries Level 4 permits "or" between parenthesized
		// media conditions. Keep this first implementation deliberately
		// scoped to feature-only disjunctions; media-type queries and
		// mixed unparenthesized and/or expressions remain invalid here.
		orParts := splitCSSMediaOr(clause)
		if len(orParts) > 1 {
			valid, matches := true, false
			for _, part := range orParts {
				part = strings.TrimSpace(part)
				if !cssViewportMediaConditionCanEvaluate(part, width, height) {
					valid = false
					break
				}
				if cssViewportMediaConditionMatches(part, width, height) {
					matches = true
				}
			}
			if valid && matches {
				return true
			}
			continue
		}
		// Empty entries in a comma-separated media list are invalid
		// queries, not the equivalent of an omitted media condition.
		if clause == "" {
			continue
		}
		negated := false
		negateFirstFeature := false
		modifier, remainder, hasModifier := cssMediaLeadingIdentifier(clause)
		if hasModifier && modifier == "not" {
			clause = remainder
			fields := strings.Fields(clause)
			if len(fields) > 0 && strings.HasPrefix(clause, "(") {
				// A parenthesized media feature retains the legacy feature-level
				// behavior. A parenthesized media condition is a complete MQ4
				// operand and is negated as a unit.
				if !cssViewportFeatureCanEvaluate(clause, width, height) {
					if !cssViewportMediaConditionCanEvaluate(clause, width, height) {
						continue
					}
					// Query-level negation must validate runtime values before
					// inversion, just like unary not inside a nested condition.
					if !cssViewportMediaConditionValuesAvailable(clause, width, height) {
						continue
					}
					if !cssViewportMediaConditionMatches(clause, width, height) {
						return true
					}
					continue
				}
				// A simple parenthesized feature is a complete query
				// operand here. Route it through query-level negation so
				// unavailable viewport values are rejected before inversion.
				negated = true
			} else {
				negated = true
				// A query modifier cannot be repeated or nested before a media
				// type. Treat malformed modifier sequences as invalid, not as
				// a negated unknown media type (which would incorrectly match).
				if len(fields) == 0 {
					continue
				}
				nextModifier, _, nextOK := cssMediaLeadingIdentifier(clause)
				if nextOK && (nextModifier == "not" || nextModifier == "only") {
					continue
				}
			}
		} else if hasModifier && modifier == "only" {
			clause = remainder
			fields := strings.Fields(clause)
			// "only" qualifies a media type, not a feature-only query.
			if len(fields) == 0 || strings.HasPrefix(clause, "(") {
				continue
			}
		}
		if clause == "" {
			continue
		}
		parts := splitCSSMediaAnd(clause)
		// The Media Queries grammar permits a standalone feature-level
		// "not" condition; it cannot be combined with "and" at this level.
		if negateFirstFeature && len(parts) != 1 {
			continue
		}
		mediaType := "all"
		if len(parts) > 0 && !strings.HasPrefix(strings.TrimSpace(parts[0]), "(") {
			mediaTypeToken := strings.TrimSpace(parts[0])
			decoded, ok := decodeCSSIdentifier(mediaTypeToken)
			if !ok {
				continue
			}
			mediaType = strings.ToLower(decoded)
			parts = parts[1:]
		}
		// Media types are CSS identifiers, so valid escapes are decoded before
		// checking standardized names and deprecated aliases. Unknown types
		// remain invalid and cannot match through query-level "not".
		if !isCSSMediaType(mediaType) {
			continue
		}
		// Validate and evaluate each condition following the media type.
		// MQ4 permits a parenthesized media condition here, even though a
		// bare unparenthesized `or` expression is not valid at this level.
		matches := mediaType == "all" || mediaType == "screen"
		validConditions := true
		for i, rawCondition := range parts {
			condition := strings.TrimSpace(rawCondition)
			featureCondition := cssViewportFeatureCanEvaluate(condition, width, height)
			nestedCondition := !featureCondition &&
				cssViewportMediaConditionCanEvaluate(condition, width, height)
			if !featureCondition && !nestedCondition {
				// Invalid syntax is not a false condition that query-level
				// negation may invert into a successful media query.
				validConditions = false
				matches = false
				break
			}
			if negated {
				available := false
				if featureCondition {
					available = cssViewportFeatureValueAvailable(condition, width, height)
				} else {
					available = cssViewportMediaConditionValuesAvailable(condition, width, height)
				}
				if !available {
					matches = false
					negated = false
					break
				}
			}
			conditionMatches := false
			if matches {
				if featureCondition {
					conditionMatches = cssViewportFeatureMatches(condition, width, height)
				} else {
					conditionMatches = cssViewportMediaConditionMatches(condition, width, height)
				}
				if negateFirstFeature && i == 0 {
					conditionMatches = !conditionMatches
				}
				if !conditionMatches {
					matches = false
				}
			}
		}
		if negated && validConditions {
			matches = !matches
		}
		if matches {
			return true
		}
	}
	return false
}

// cssViewportFeatureValueAvailable reports whether the current viewport
// supplies the runtime value needed by a syntactically valid viewport feature.
// This is intentionally separate from cssViewportFeatureCanEvaluate: an
// unavailable value must not be turned into a match by a leading "not".
func cssViewportFeatureValueAvailable(raw string, width, height int) bool {
	if len(raw) < 3 || raw[0] != '(' || raw[len(raw)-1] != ')' {
		return false
	}
	body := strings.ToLower(strings.TrimSpace(raw[1 : len(raw)-1]))
	if decoded, ok := decodeCSSIdentifier(body); ok {
		body = strings.ToLower(decoded)
	}
	feature := ""
	if name, _, ok := strings.Cut(body, ":"); ok {
		feature = strings.TrimSpace(name)
	} else {
		fields := strings.Fields(body)
		switch len(fields) {
		case 1:
			feature = fields[0]
		case 3:
			if isCSSViewportComparisonOperator(fields[1]) {
				// Range expressions may put the feature on either side of
				// the comparison operator. Normalize legacy aliases before
				// deciding which operand names the feature.
				left := cssViewportDeviceFeatureAlias(fields[0])
				right := cssViewportDeviceFeatureAlias(fields[2])
				if cssViewportRangeFeatureName(left) {
					feature = left
				} else if cssViewportRangeFeatureName(right) {
					feature = right
				}
			}
		case 5:
			if isCSSViewportComparisonOperator(fields[1]) && isCSSViewportComparisonOperator(fields[3]) {
				feature = fields[2]
			}
		}
	}
	if decoded, ok := decodeCSSIdentifier(feature); ok {
		feature = strings.ToLower(decoded)
	}
	body = cssViewportDecodeRangeFeatureIdentifiers(body)
	fields := strings.Fields(body)
	if len(fields) == 3 && isCSSViewportComparisonOperator(fields[1]) {
		if cssViewportRangeFeatureName(fields[0]) {
			feature = fields[0]
		} else if cssViewportRangeFeatureName(fields[2]) {
			feature = fields[2]
		}
	} else if len(fields) == 5 && isCSSViewportComparisonOperator(fields[1]) && isCSSViewportComparisonOperator(fields[3]) {
		feature = fields[2]
	}
	feature = cssViewportDeviceFeatureAlias(feature)
	switch feature {
	case "width", "min-width", "max-width":
		return width > 0
	case "height", "min-height", "max-height":
		return height > 0
	case "aspect-ratio", "min-aspect-ratio", "max-aspect-ratio", "orientation":
		return width > 0 && height > 0
	default:
		return true
	}
}

// cssViewportRangeFeatureName identifies range features independently from
// their operand values so reversed comparisons resolve the feature correctly.

// cssViewportRangeFields splits a viewport range expression on CSS whitespace
// without splitting a hexadecimal escape from its optional whitespace
// terminator. strings.Fields is insufficient here: in a token such as
// "-1r\\65 m", the space terminates the escape and the following "m" remains
// part of the same CSS dimension token.
func cssViewportRangeFields(raw string) []string {
	fields := make([]string, 0, 5)
	start := -1
	for i := 0; i < len(raw); {
		if raw[i] == 0x5c {
			if start < 0 {
				start = i
			}
			i++
			hexStart := i
			for i < len(raw) && i-hexStart < 6 && isCSSHexDigit(raw[i]) {
				i++
			}
			if i > hexStart {
				// A single CSS whitespace character terminates a hex escape;
				// CRLF is one newline sequence and must be consumed together.
				if i < len(raw) && isCSSMediaWhitespace(raw[i]) {
					if raw[i] == 0x0d && i+1 < len(raw) && raw[i+1] == 0x0a {
						i += 2
					} else {
						i++
					}
				}
				continue
			}
			// A non-hex escape consumes the next code unit as one escaped
			// character, so escaped whitespace is not a field separator.
			if i < len(raw) {
				i++
			}
			continue
		}
		if isCSSMediaWhitespace(raw[i]) {
			if start >= 0 {
				fields = append(fields, raw[start:i])
				start = -1
			}
			i++
			continue
		}
		if start < 0 {
			start = i
		}
		i++
	}
	if start >= 0 {
		fields = append(fields, raw[start:])
	}
	return fields
}

func cssViewportRangeFeatureName(name string) bool {
	switch cssViewportDeviceFeatureAlias(name) {
	case "width", "min-width", "max-width",
		"height", "min-height", "max-height",
		"aspect-ratio", "min-aspect-ratio", "max-aspect-ratio",
		"resolution", "min-resolution", "max-resolution":
		return true
	default:
		_, _, ok := cssViewportDisplayFeatureName(name)
		return ok
	}
}

// cssMediaLeadingIdentifier decodes the first CSS identifier token and
// returns the remaining source. Media-query modifiers are identifiers too,
// so escaped spellings of "not" and "only" must be recognized.
func cssMediaLeadingIdentifier(raw string) (string, string, bool) {
	fields := strings.Fields(raw)
	if len(fields) == 0 {
		return "", raw, false
	}
	token := fields[0]
	decoded, ok := decodeCSSIdentifier(token)
	if !ok {
		return "", raw, false
	}
	return strings.ToLower(decoded), strings.TrimSpace(strings.TrimPrefix(raw, token)), true
}

func isCSSMediaType(mediaType string) bool {
	switch mediaType {
	case "all", "screen", "print", "speech",
		"aural", "braille", "embossed", "handheld",
		"projection", "tty", "tv":
		return true
	default:
		return false
	}
}

// splitCSSMediaList separates comma-delimited queries only at the top
// level. Commas inside a parenthesized feature are part of that feature,
// not media-list separators. Unbalanced parentheses invalidate the list.
// splitCSSMediaList separates comma-delimited queries only at the top
// level. Delimiters and parentheses inside CSS strings, escapes, and comments
// are lexical content, not media-list syntax. Unbalanced input is rejected.
func splitCSSMediaList(raw string) ([]string, bool) {
	return splitCSSMediaTopLevel(raw, ",")
}

// splitCSSMediaAnd splits top-level "and" operators while ignoring CSS
// strings, escapes, comments, and nested feature parentheses.

// splitCSSMediaOr splits a feature-only disjunction at the top level.
func splitCSSMediaOr(raw string) []string {
	parts, _ := splitCSSMediaTopLevel(raw, "or")
	return parts
}

// cssViewportMediaConditionCanEvaluate validates a parenthesized media
// condition recursively. At each grammar level, and/or cannot be mixed.
func cssViewportMediaConditionCanEvaluate(raw string, width, height int) bool {
	raw = strings.TrimSpace(raw)
	if cssViewportFeatureCanEvaluate(raw, width, height) {
		return true
	}
	if len(raw) < 4 || raw[0] != '(' || raw[len(raw)-1] != ')' {
		return false
	}
	inner := strings.TrimSpace(raw[1 : len(raw)-1])
	// In MQ4 a nested media-condition may begin with one unary "not".
	// It negates exactly one media-in-parens operand, not an arbitrary
	// unparenthesized sequence.
	modifier, operand, hasModifier := cssMediaLeadingIdentifier(inner)
	if hasModifier && modifier == "not" {
		return len(operand) >= 3 && operand[0] == '(' &&
			operand[len(operand)-1] == ')' &&
			cssViewportMediaConditionCanEvaluate(operand, width, height)
	}
	orParts, orBalanced := splitCSSMediaTopLevel(inner, "or")
	andParts, andBalanced := splitCSSMediaTopLevel(inner, "and")
	if !orBalanced || !andBalanced || (len(orParts) > 1 && len(andParts) > 1) {
		return false
	}
	parts := orParts
	if len(parts) == 1 {
		parts = andParts
	}
	if len(parts) <= 1 {
		return false
	}
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if len(part) < 3 || part[0] != '(' || part[len(part)-1] != ')' ||
			!cssViewportMediaConditionCanEvaluate(part, width, height) {
			return false
		}
	}
	return true
}

// cssViewportMediaConditionMatches evaluates a previously validated nested
// condition. Validation is deliberately separate so an invalid disjunct
// cannot be hidden by a sibling that happens to match.
// cssViewportMediaConditionValuesAvailable recursively checks that every
// feature participating in a negated media condition has a runtime value.
// Syntax validity is checked separately by cssViewportMediaConditionCanEvaluate.
func cssViewportMediaConditionValuesAvailable(raw string, width, height int) bool {
	raw = strings.TrimSpace(raw)
	if cssViewportFeatureCanEvaluate(raw, width, height) {
		return cssViewportFeatureValueAvailable(raw, width, height)
	}
	if len(raw) < 4 || raw[0] != '(' || raw[len(raw)-1] != ')' {
		return false
	}
	inner := strings.TrimSpace(raw[1 : len(raw)-1])
	modifier, operand, hasModifier := cssMediaLeadingIdentifier(inner)
	if hasModifier && modifier == "not" {
		return cssViewportMediaConditionValuesAvailable(operand, width, height)
	}
	orParts, orBalanced := splitCSSMediaTopLevel(inner, "or")
	andParts, andBalanced := splitCSSMediaTopLevel(inner, "and")
	if !orBalanced || !andBalanced || (len(orParts) > 1 && len(andParts) > 1) {
		return false
	}
	parts := orParts
	if len(parts) == 1 {
		parts = andParts
	}
	if len(parts) <= 1 {
		return false
	}
	for _, part := range parts {
		if !cssViewportMediaConditionValuesAvailable(part, width, height) {
			return false
		}
	}
	return true
}

func cssViewportMediaConditionMatches(raw string, width, height int) bool {
	raw = strings.TrimSpace(raw)
	if cssViewportFeatureCanEvaluate(raw, width, height) {
		return cssViewportFeatureMatches(raw, width, height)
	}
	if !cssViewportMediaConditionCanEvaluate(raw, width, height) ||
		len(raw) < 4 || raw[0] != '(' || raw[len(raw)-1] != ')' {
		return false
	}
	inner := strings.TrimSpace(raw[1 : len(raw)-1])
	modifier, operand, hasModifier := cssMediaLeadingIdentifier(inner)
	if hasModifier && modifier == "not" {
		// A syntactically valid condition with an unavailable viewport value
		// must not become a match merely because it is negated.
		if !cssViewportMediaConditionValuesAvailable(operand, width, height) {
			return false
		}
		return !cssViewportMediaConditionMatches(operand, width, height)
	}
	orParts, _ := splitCSSMediaTopLevel(inner, "or")
	if len(orParts) > 1 {
		for _, part := range orParts {
			if cssViewportMediaConditionMatches(part, width, height) {
				return true
			}
		}
		return false
	}
	andParts, _ := splitCSSMediaTopLevel(inner, "and")
	for _, part := range andParts {
		if !cssViewportMediaConditionMatches(part, width, height) {
			return false
		}
	}
	return len(andParts) > 1
}

func splitCSSMediaAnd(raw string) []string {
	// Reuse the shared CSS-aware scanner. It preserves separators found before
	// a malformed trailing group while reporting invalidity to strict callers.
	parts, _ := splitCSSMediaTopLevel(raw, "and")
	return parts
}

// splitCSSMediaTopLevel performs the shared lexical scan used by both media
// list commas and conjunction operators. CSS comments and escaped bytes are
// consumed before delimiter or parenthesis handling.
func splitCSSMediaTopLevel(raw, separator string) ([]string, bool) {
	// Validate logical-operator token boundaries throughout the original
	// input, including nested parenthesized groups. This scanner is also used
	// directly by lexical tests and cannot rely on the viewport evaluator's guard.
	if separator == "and" || separator == "or" {
		if !cssMediaOperatorBoundariesValid(raw) {
			return nil, false
		}
	}
	parts := make([]string, 0, 2)
	start, depth := 0, 0
	var quote byte
	previousWhitespace := false
	var previousNonCommentByte byte
	for i := 0; i < len(raw); i++ {
		ch := raw[i]
		if ch == '\\' {
			next := consumeCSSEscape(raw, i)
			if next <= i+1 || next > len(raw) {
				return nil, false
			}
			i = next - 1
			// Escapes are significant tokens, not whitespace or parenthesis
			// boundaries for a following media operator.
			previousWhitespace = false
			previousNonCommentByte = '\\'
			continue
		}
		if quote != 0 {
			if ch == quote {
				quote = 0
				previousWhitespace = false
			} else if ch == '\n' || ch == '\r' || ch == '\f' {
				return nil, false
			}
			previousNonCommentByte = ch
			continue
		}
		if next, comment := skipCSSComment(raw, i); comment {
			if next < 2 || raw[next-2:next] != "*/" {
				return nil, false
			}
			// CSS comments are removed before tokenization, so retain any
			// real whitespace immediately before the comment.
			i = next - 1
			continue
		}
		if ch == '"' || ch == '\'' {
			quote = ch
			previousWhitespace = false
			previousNonCommentByte = ch
			continue
		}
		switch ch {
		case '(':
			depth++
		case ')':
			if depth == 0 {
				return nil, false
			}
			depth--
		}
		if depth != 0 {
			previousWhitespace = isCSSMediaWhitespace(ch)
			continue
		}
		matched := false
		if separator == "," {
			matched = ch == ','
		} else if (separator == "and" || separator == "or") && i+len(separator) <= len(raw) && raw[i:i+len(separator)] == separator {
			rightBoundary, validBoundary := cssMediaWhitespaceBoundaryAfter(raw, i+len(separator))
			if !validBoundary {
				return nil, false
			}
			// A closing parenthesis may directly precede "and"/"or".
			// The operator's right side is stricter: the grammar requires
			// actual whitespace after the keyword, checked above.
			leftBoundary := i == 0 || previousWhitespace || previousNonCommentByte == ')'
			matched = leftBoundary && rightBoundary
		}
		if matched {
			parts = append(parts, strings.TrimSpace(raw[start:i]))
			start = i + len(separator)
			previousNonCommentByte = raw[i+len(separator)-1]
			i += len(separator) - 1
			previousWhitespace = false
			continue
		}
		previousWhitespace = isCSSMediaWhitespace(ch)
		previousNonCommentByte = ch
	}
	if depth != 0 {
		// Preserve already recognized top-level separators for callers that
		// need lexical splitting even when the final group is malformed.
		// The false validity flag ensures evaluators still fail closed.
		if quote == 0 && start > 0 {
			parts = append(parts, strings.TrimSpace(raw[start:]))
			return parts, false
		}
		return nil, false
	}
	if quote != 0 {
		return nil, false
	}
	parts = append(parts, strings.TrimSpace(raw[start:]))
	return parts, true
}

func isCSSMediaWhitespace(ch byte) bool {
	switch ch {
	case ' ', '\t', '\n', '\r', '\f':
		return true
	}
	return false
}

// cssMediaWhitespaceBoundaryAfter checks the logical character following a
// conjunction, ignoring comments because CSS removes them before tokenization.
// It also reports unterminated comments as invalid input.
func cssMediaWhitespaceBoundaryAfter(raw string, index int) (bool, bool) {
	for index < len(raw) {
		next, comment := skipCSSComment(raw, index)
		if !comment {
			// Media-query "and"/"or" operators require actual CSS
			// whitespace after the keyword. A following parenthesis alone
			// is not a substitute, and comments do not create whitespace.
			if raw[index] == '(' {
				// Do not leave a malformed operator attached to a media type
				// or feature expression: callers might otherwise accept the
				// whole token as an unrelated identifier/value.
				return false, false
			}
			return isCSSMediaWhitespace(raw[index]), true
		}
		if next < 2 || raw[next-2:next] != "*/" {
			return false, false
		}
		index = next
	}
	return true, true
}

// cssViewportFeatureCanEvaluate reports whether a feature is recognized,
// syntactically valid, and has the viewport dimensions needed for evaluation.
// It keeps query-level "not" from turning unsupported input into a match.

// cssViewportDeviceFeatureAlias maps deprecated device-* media feature names
// to the corresponding viewport feature. This renderer has no separate
// physical-device dimensions, so device metrics follow the CSS viewport.
func cssViewportDeviceFeatureAlias(name string) string {
	switch name {
	case "device-width":
		return "width"
	case "min-device-width":
		return "min-width"
	case "max-device-width":
		return "max-width"
	case "device-height":
		return "height"
	case "min-device-height":
		return "min-height"
	case "max-device-height":
		return "max-height"
	case "device-aspect-ratio":
		return "aspect-ratio"
	case "min-device-aspect-ratio":
		return "min-aspect-ratio"
	case "max-device-aspect-ratio":
		return "max-aspect-ratio"
	default:
		return name
	}
}

// cssViewportIntegerRangeCanEvaluate validates a chained range expression
// whose middle operand is one of the integer-valued display media features.
// Keep this syntax check independent from the feature's current value: a
// supported feature remains syntactically valid even when the range is false.
// cssViewportRangeChainOperatorsCanEvaluate enforces the directional
// operator pairs allowed by the Media Queries Level 4 range-context grammar.
// Ascending chains use only < / <=; descending chains use only > / >=.
func cssViewportRangeChainOperatorsCanEvaluate(left, right string) bool {
	ascending := (left == "<" || left == "<=") && (right == "<" || right == "<=")
	descending := (left == ">" || left == ">=") && (right == ">" || right == ">=")
	return ascending || descending
}

func cssViewportIntegerRangeCanEvaluate(fields []string) bool {
	if len(fields) != 5 {
		return false
	}
	if _, _, ok := cssViewportDisplayFeatureName(fields[2]); !ok {
		return false
	}
	if !cssViewportRangeChainOperatorsCanEvaluate(fields[1], fields[3]) {
		return false
	}
	_, lowerOK := cssViewportMediaInteger(fields[2], fields[0])
	_, upperOK := cssViewportMediaInteger(fields[2], fields[4])
	return lowerOK && upperOK
}

// cssViewportDecodeRangeFeatureIdentifiers decodes CSS escapes in the feature-name
// position of range expressions. Its tokenizer keeps the optional whitespace
// terminator of a hexadecimal escape attached to the identifier token.
func cssViewportDecodeRangeFeatureIdentifiers(raw string) string {
	// In a chained range, the feature identifier is the text between the
	// two comparison operators. Decode that span before whitespace tokenizing:
	// the optional whitespace after a hexadecimal escape (for example,
	// "\\72 esolution") terminates the escape but remains inside the identifier.
	// Decode escaped dimension units in the two outer operands before
	// whitespace tokenization. A hexadecimal escape's optional terminator
	// whitespace belongs to the unit identifier (for example, "dp\70 x"),
	// and must not split one range operand into multiple fields.
	firstOperator := strings.IndexAny(raw, "<>=")
	if firstOperator >= 0 {
		firstOperatorEnd := firstOperator + 1
		if firstOperatorEnd < len(raw) && raw[firstOperatorEnd] == '=' {
			firstOperatorEnd++
		}
		relativeSecondOperator := strings.IndexAny(raw[firstOperatorEnd:], "<>=")
		if relativeSecondOperator >= 0 {
			secondOperator := firstOperatorEnd + relativeSecondOperator
			leftStart, leftEnd := 0, firstOperator
			for leftStart < leftEnd && isCSSMediaWhitespace(raw[leftStart]) {
				leftStart++
			}
			for leftEnd > leftStart && isCSSMediaWhitespace(raw[leftEnd-1]) {
				leftEnd--
			}
			rightOperandStart := secondOperator + 1
			if rightOperandStart < len(raw) && raw[rightOperandStart] == '=' {
				rightOperandStart++
			}
			rightStart, rightEnd := rightOperandStart, len(raw)
			for rightStart < rightEnd && isCSSMediaWhitespace(raw[rightStart]) {
				rightStart++
			}
			for rightEnd > rightStart && isCSSMediaWhitespace(raw[rightEnd-1]) {
				rightEnd--
			}
			left, right := raw[leftStart:leftEnd], raw[rightStart:rightEnd]
			if strings.Contains(left, "\\") {
				left = cssViewportDecodeDimensionUnit(left)
			}
			if strings.Contains(right, "\\") {
				right = cssViewportDecodeDimensionUnit(right)
			}
			raw = raw[:leftStart] + left + raw[leftEnd:rightStart] + right + raw[rightEnd:]
		}
	}
	// Decoding the left dimension may change its byte length. Recompute
	// operator positions before extracting the middle feature identifier.
	firstOperator = strings.IndexAny(raw, "<>=")
	if firstOperator >= 0 {
		firstOperatorEnd := firstOperator + 1
		if firstOperatorEnd < len(raw) && raw[firstOperatorEnd] == '=' {
			firstOperatorEnd++
		}
		relativeSecondOperator := strings.IndexAny(raw[firstOperatorEnd:], "<>=")
		if relativeSecondOperator >= 0 {
			secondOperator := firstOperatorEnd + relativeSecondOperator
			featureStart := firstOperatorEnd
			for featureStart < secondOperator && isCSSMediaWhitespace(raw[featureStart]) {
				featureStart++
			}
			featureEnd := secondOperator
			for featureEnd > featureStart && isCSSMediaWhitespace(raw[featureEnd-1]) {
				featureEnd--
			}
			feature := raw[featureStart:featureEnd]
			if strings.Contains(feature, "\\") {
				if decoded, ok := decodeCSSIdentifier(feature); ok {
					raw = raw[:featureStart] + strings.ToLower(decoded) + raw[featureEnd:]
				}
			}
		}
	}
	tokens := make([]string, 0, 5)
	for i := 0; i < len(raw); {
		if isCSSMediaWhitespace(raw[i]) {
			i++
			continue
		}
		start := i
		for i < len(raw) && !isCSSMediaWhitespace(raw[i]) {
			if raw[i] == '\\' {
				next := consumeCSSEscape(raw, i)
				if next <= i+1 || next > len(raw) {
					return raw
				}
				// A hexadecimal escape may consume one whitespace terminator.
				// It ends the escape, but the identifier continues if another name
				// code point follows; a comparison operator starts a new token.
				terminatedByWhitespace := i+1 < len(raw) && isCSSHexDigit(raw[i+1]) && next > i+1 && isCSSMediaWhitespace(raw[next-1])
				i = next
				// The whitespace terminates the hexadecimal escape, not the
				// identifier. Continue the same token when another name code
				// point (or escape) follows; stop before a range operator or
				// dimension separator so it remains a distinct token.
				if terminatedByWhitespace && (i >= len(raw) ||
					(raw[i] != '\\' && !isCSSMediaIdentifierContinuation(raw[i]))) {
					break
				}
				continue
			}
			i++
		}
		tokens = append(tokens, raw[start:i])
	}
	var featureIndexes []int
	switch len(tokens) {
	case 3:
		featureIndexes = []int{0, 2}
	case 5:
		featureIndexes = []int{2}
	default:
		return raw
	}
	for _, index := range featureIndexes {
		if !strings.Contains(tokens[index], "\\") {
			continue
		}
		decoded, ok := decodeCSSIdentifier(tokens[index])
		if !ok {
			return raw
		}
		tokens[index] = strings.ToLower(decoded)
	}
	return strings.Join(tokens, " ")
}

// cssViewportDecodeFeatureNameAndValue applies CSS identifier escapes to both
// sides of a discrete media-feature colon. Feature names and keyword values
// are CSS identifiers; leaving the value undecoded would make escaped spellings
// pass tokenization but fail syntax validation or matching.
func cssViewportDecodeFeatureNameAndValue(body string) string {
	name, value, ok := strings.Cut(body, ":")
	if !ok {
		return body
	}
	name = strings.TrimSpace(name)
	value = strings.TrimSpace(value)
	if decoded, valid := decodeCSSIdentifier(name); valid {
		name = strings.ToLower(decoded)
	}
	if decoded, valid := decodeCSSIdentifier(value); valid {
		value = strings.ToLower(decoded)
	}
	return name + ": " + value
}

func cssViewportFeatureCanEvaluate(raw string, width, height int) bool {
	if len(raw) < 3 || raw[0] != '(' || raw[len(raw)-1] != ')' {
		return false
	}
	body := strings.ToLower(strings.TrimSpace(raw[1 : len(raw)-1]))
	// Decode a complete body as one identifier when the decoded result
	// contains no media-query grammar separators. This permits whitespace
	// consumed as a hexadecimal escape terminator (for example, \77 idth)
	// without joining range operands to their comparison operators.
	if decoded, ok := decodeCSSIdentifier(body); ok &&
		!strings.ContainsAny(decoded, " \t\r\n\f<>:=()") {
		body = strings.ToLower(decoded)
	}
	body = cssViewportDecodeFeatureNameAndValue(body)
	body = cssViewportDecodeRangeFeatureIdentifiers(body)
	body = cssViewportDeviceFeatureAlias(body)
	// Range-type media features also support boolean context. Their syntax
	// remains valid even when the current viewport has no usable dimensions;
	// the matching phase separately evaluates the computed value.
	if body == "width" || body == "height" || body == "aspect-ratio" {
		return true
	}
	if body == "resolution" {
		return true // One output pixel per CSS pixel (1dppx).
	}
	// The headless user agent exposes no browser-chrome navigation controls.
	// The discrete feature is valid in boolean context, but its value is none.
	if body == "nav-controls" {
		return true
	}
	// The renderer outputs a bitmap (grid: 0); bare boolean context is valid.
	if body == "grid" {
		return true
	}
	// The output surface is a conventional rectangular raster viewport.
	if body == "shape" {
		return true
	}
	if _, ok := cssViewportDisplayFeatureValue(body); ok {
		// Syntax validity is independent of the current value. In particular,
		// zero-valued monochrome/color-index features remain valid in boolean
		// context so query-level `not` can invert their false match.
		return true
	}
	if name, value, ok := strings.Cut(body, ":"); ok {
		name, value = strings.TrimSpace(name), strings.TrimSpace(value)
		if decoded, valid := decodeCSSIdentifier(name); valid {
			name = strings.ToLower(decoded)
		}
		name = cssViewportDeviceFeatureAlias(name)
		// Resolution colon forms have their own syntax rule: every finite,
		// non-zero resolution operand is valid, including negative values.
		// Matching is handled separately by cssViewportResolutionMatches.
		if name == "resolution" || name == "min-resolution" || name == "max-resolution" {
			_, valid := cssViewportResolution(value)
			return valid && !cssViewportResolutionIsZero(value)
		}
		switch name {
		case "min-width", "max-width", "width":
			_, valid := cssViewportLength(value)
			return valid
		case "min-height", "max-height", "height":
			_, valid := cssViewportLength(value)
			return valid
		case "orientation":
			return value == "landscape" || value == "portrait"
		case "prefers-color-scheme":
			return value == "light" || value == "dark"
		case "prefers-reduced-motion":
			return value == "reduce" || value == "no-preference"
		case "prefers-contrast":
			return value == "no-preference" || value == "more" || value == "less" || value == "custom"
		case "prefers-reduced-transparency":
			return value == "reduce" || value == "no-preference"
		case "prefers-reduced-data":
			return value == "reduce" || value == "no-preference"
		case "light-level":
			return value == "dim" || value == "normal" || value == "washed"
		case "color-gamut", "video-color-gamut":
			return value == "srgb" || value == "p3" || value == "rec2020"
		case "dynamic-range", "video-dynamic-range":
			return value == "standard" || value == "high"
		case "scripting":
			return value == "none" || value == "initial-only" || value == "enabled"
		case "update":
			return value == "none" || value == "slow" || value == "fast"
		case "overflow-block":
			return value == "none" || value == "scroll" || value == "optional-paged" || value == "paged"
		case "overflow-inline":
			return value == "none" || value == "scroll"
		case "display-mode":
			return value == "browser" || value == "minimal-ui" || value == "standalone" || value == "fullscreen" || value == "window-controls-overlay" || value == "picture-in-picture"
		case "environment-blending":
			return value == "opaque" || value == "additive" || value == "subtractive"
		case "device-posture":
			return value == "continuous" || value == "folded"
		case "forced-colors":
			return value == "none" || value == "active"
		case "inverted-colors":
			return value == "none" || value == "inverted"
		case "hover", "any-hover":
			return value == "none" || value == "hover"
		case "pointer", "any-pointer":
			return value == "none" || value == "coarse" || value == "fine"
		case "scan":
			return value == "progressive" || value == "interlace"
		case "grid":
			return value == "0" || value == "1"
		case "nav-controls":
			return value == "none" || value == "back"
		case "shape":
			return value == "rect" || value == "round"
		default:
			if _, _, isDisplayFeature := cssViewportDisplayFeatureName(name); isDisplayFeature {
				_, valid := cssViewportMediaInteger(name, value)
				return valid
			}
		case "min-aspect-ratio", "max-aspect-ratio", "aspect-ratio":
			_, valid := cssViewportRatio(value)
			return valid
		case "min-resolution", "max-resolution", "resolution":
			_, valid := cssViewportResolution(value)
			// Keep syntax validation separate from matching: negative values
			// are valid feature operands, although equality cannot match them.
			// Zero remains invalid for colon-form <resolution> values.
			return valid && !cssViewportResolutionIsZero(value)
		}
		return false
	}
	fields := strings.Fields(body)
	for i := range fields {
		fields[i] = cssViewportDeviceFeatureAlias(fields[i])
	}
	// Handle viewport length range features before the other feature
	// families. The min-/max- spellings (including legacy device aliases)
	// are range feature names here, not independent value keywords.
	if len(fields) == 3 && isCSSViewportComparisonOperator(fields[1]) {
		if cssViewportRangeLengthFeature(fields[0]) {
			_, valid := cssViewportRangeLength(fields[2])
			return valid
		}
		if cssViewportRangeLengthFeature(fields[2]) {
			_, valid := cssViewportRangeLength(fields[0])
			return valid
		}
	}
	// Discrete integer display features (such as viewport segment counts)
	// use colon equality, not range equality. Width/height and resolution are
	// range-type features and do support the "=" comparison operator.
	// Viewport-segment features are range types, so equality operators are valid.
	if len(fields) == 3 {
		if !isCSSViewportComparisonOperator(fields[1]) {
			return false
		}
		if fields[0] == "aspect-ratio" || fields[2] == "aspect-ratio" {
			bound := fields[2]
			if fields[2] == "aspect-ratio" {
				bound = fields[0]
			}
			_, valid := cssViewportRatio(bound)
			return valid
		}
		if _, ok := cssViewportDisplayFeatureValue(fields[0]); ok {
			_, valid := cssViewportMediaInteger(fields[0], fields[2])
			return valid
		}
		if _, ok := cssViewportDisplayFeatureValue(fields[2]); ok {
			_, valid := cssViewportMediaInteger(fields[2], fields[0])
			return valid
		}
		if fields[0] == "resolution" || fields[2] == "resolution" {
			bound := fields[2]
			if fields[2] == "resolution" {
				bound = fields[0]
			}
			_, valid := cssViewportResolution(bound)
			return valid
		}
		feature := fields[0]
		bound := fields[2]
		if !cssViewportRangeLengthFeature(feature) {
			feature, bound = fields[2], fields[0]
		}
		if !cssViewportRangeLengthFeature(feature) {
			return false
		}
		// Legacy min-/max-width and min-/max-height aliases are accepted
		// in range position as well; their runtime dimension is the matching
		// viewport width or height. A range bound to the left may be negative.
		_, valid := cssViewportRangeLength(bound)
		return valid
	}
	if len(fields) == 5 && fields[2] == "aspect-ratio" {
		if !cssViewportRangeChainOperatorsCanEvaluate(fields[1], fields[3]) {
			return false
		}
		_, lowerOK := cssViewportRatio(fields[0])
		_, upperOK := cssViewportRatio(fields[4])
		return lowerOK && upperOK
	}
	if len(fields) == 5 {
		if _, _, isIntegerDisplayFeature := cssViewportDisplayFeatureName(fields[2]); isIntegerDisplayFeature {
			return cssViewportIntegerRangeCanEvaluate(fields)
		}
	}
	if len(fields) == 5 && fields[2] == "resolution" {
		if !cssViewportRangeChainOperatorsCanEvaluate(fields[1], fields[3]) {
			return false
		}
		_, lowerOK := cssViewportResolution(fields[0])
		_, upperOK := cssViewportResolution(fields[4])
		return lowerOK && upperOK
	}
	if len(fields) == 5 && cssViewportRangeLengthFeature(fields[2]) {
		if !cssViewportRangeChainOperatorsCanEvaluate(fields[1], fields[3]) {
			return false
		}
		_, lowerOK := cssViewportRangeLength(fields[0])
		_, upperOK := cssViewportRangeLength(fields[4])
		return lowerOK && upperOK
	}
	return false
}

// cssViewportRangeLengthFeature recognizes the viewport length features
// accepted by the range parser, including the legacy min-/max- spellings.
func cssViewportRangeLengthFeatureValue(feature string, width, height int) (float64, bool) {
	switch feature {
	case "width", "min-width", "max-width":
		if width <= 0 {
			return 0, false
		}
		return float64(width), true
	case "height", "min-height", "max-height":
		if height <= 0 {
			return 0, false
		}
		return float64(height), true
	default:
		return 0, false
	}
}

func cssViewportRangeLengthFeature(name string) bool {
	switch name {
	case "width", "min-width", "max-width",
		"height", "min-height", "max-height":
		return true
	default:
		return false
	}
}

func isCSSViewportSegmentFeatureToken(token string) bool {
	base, _, ok := cssViewportDisplayFeatureName(token)
	return ok && (base == "horizontal-viewport-segments" || base == "vertical-viewport-segments")
}

func isCSSViewportComparisonOperator(operator string) bool {
	// Range-type media features support equality as well as ordering.
	switch operator {
	case "=", ">", ">=", "<", "<=":
		return true
	}
	return false
}

// cssViewportDisplayFeatureRangeMatches evaluates MQ4 comparison syntax
// for integer-valued display features. The bool reports whether this expression
// names a supported integer feature, independently of whether it matches.
func cssViewportDisplayFeatureRangeMatches(body string) (bool, bool) {
	fields := strings.Fields(body)
	if len(fields) == 3 {
		if !isCSSViewportComparisonOperator(fields[1]) {
			return false, false
		}
		if actual, ok := cssViewportDisplayFeatureValue(fields[0]); ok {
			bound, valid := cssViewportMediaInteger(fields[0], fields[2])
			return valid && cssViewportCompare(actual, fields[1], bound), true
		}
		if actual, ok := cssViewportDisplayFeatureValue(fields[2]); ok {
			bound, valid := cssViewportMediaInteger(fields[2], fields[0])
			return valid && cssViewportCompare(bound, fields[1], actual), true
		}
	}
	if len(fields) == 5 {
		if actual, ok := cssViewportDisplayFeatureValue(fields[2]); ok {
			if !cssViewportRangeChainOperatorsCanEvaluate(fields[1], fields[3]) {
				return false, true
			}
			lower, lowerOK := cssViewportMediaInteger(fields[2], fields[0])
			upper, upperOK := cssViewportMediaInteger(fields[2], fields[4])
			return lowerOK && upperOK &&
				cssViewportCompare(lower, fields[1], actual) &&
				cssViewportCompare(actual, fields[3], upper), true
		}
	}
	return false, false
}

func cssViewportFeatureMatches(raw string, width, height int) bool {
	if len(raw) < 3 || raw[0] != '(' || raw[len(raw)-1] != ')' {
		return false
	}
	// Media feature names and keyword values are ASCII case-insensitive.
	body := strings.ToLower(strings.TrimSpace(raw[1 : len(raw)-1]))
	// Decode a complete body as one identifier when the decoded result
	// contains no media-query grammar separators. This permits whitespace
	// consumed as a hexadecimal escape terminator (for example, \77 idth)
	// without joining range operands to their comparison operators.
	if decoded, ok := decodeCSSIdentifier(body); ok &&
		!strings.ContainsAny(decoded, " \t\r\n\f<>:=()") {
		body = strings.ToLower(decoded)
	}
	body = cssViewportDecodeFeatureNameAndValue(body)
	body = cssViewportDecodeRangeFeatureIdentifiers(body)
	body = cssViewportDeviceFeatureAlias(body)
	// Range comparisons accept signed length operands on either side. The
	// viewport dimension itself remains non-negative; the comparison decides
	// whether a negative bound matches.
	// Boolean context for range-type media features tests whether the
	// corresponding viewport dimension is non-zero.
	if body == "width" {
		return width > 0
	}
	if body == "height" {
		return height > 0
	}
	if body == "aspect-ratio" {
		return width > 0 && height > 0
	}
	if body == "resolution" {
		return true
	}
	if body == "grid" {
		// The output is a bitmap, so grid has its false boolean value (0).
		return false
	}
	if body == "shape" {
		// shape is discrete and has the initial value rect; boolean context
		// therefore matches only when the current value differs from rect.
		return false
	}
	if actual, ok := cssViewportDisplayFeatureValue(body); ok {
		return actual > 0
	}
	if name, value, ok := strings.Cut(body, ":"); ok {
		name, value = strings.TrimSpace(name), strings.TrimSpace(value)
		if decoded, valid := decodeCSSIdentifier(name); valid {
			name = strings.ToLower(decoded)
		}
		name = cssViewportDeviceFeatureAlias(name)
		if name == "orientation" {
			if width <= 0 || height <= 0 {
				return false
			}
			return (value == "landscape" && width > height) || (value == "portrait" && height >= width)
		}
		// This headless renderer has no host-OS preference bridge. Use
		// deterministic CSS initial preferences rather than guessing host state.
		if name == "prefers-color-scheme" {
			return value == "light"
		}
		if name == "prefers-reduced-motion" {
			return value == "no-preference"
		}
		// No platform accessibility/display preference bridge is wired into
		// the headless renderer. These CSS initial preferences are deterministic.
		if name == "prefers-contrast" || name == "prefers-reduced-transparency" {
			return value == "no-preference"
		}
		if name == "prefers-reduced-data" {
			return value == "no-preference"
		}
		// No ambient-light sensor is modeled. Use the conventional normal
		// environment as a deterministic baseline.
		if name == "light-level" {
			return value == "normal"
		}
		// The renderer raster output is limited to the sRGB gamut.
		// Wider P3 and Rec. 2020 output capabilities are not advertised.
		if name == "color-gamut" || name == "video-color-gamut" {
			return value == "srgb"
		}
		// The renderer currently produces standard-dynamic-range raster output.
		// It does not expose HDR display or HDR video presentation capabilities.
		if name == "dynamic-range" || name == "video-dynamic-range" {
			return value == "standard"
		}
		// Page scripts execute throughout navigation and subsequent browser
		// event-loop checkpoints, so scripting is available and enabled.
		if name == "scripting" {
			return value == "enabled"
		}
		// The renderer supports prompt, event-driven visual updates; it does
		// not model slow-refresh or non-updating output devices.
		if name == "update" {
			return value == "fast"
		}
		// The raster viewport can scroll in both axes, but it is not a
		// paged-media output device. The renderer does not expose a separate
		// non-scrollable viewport mode.
		if name == "overflow-block" || name == "overflow-inline" {
			return value == "scroll"
		}
		// This renderer exposes ordinary browser presentation; it does not
		// emulate installed-app, fullscreen, or browser-chrome display modes.
		if name == "display-mode" {
			return value == "browser"
		}
		// The renderer composites onto an ordinary opaque raster surface;
		// additive and subtractive environment blending are not available.
		if name == "environment-blending" {
			return value == "opaque"
		}
		// No foldable display or posture sensor is modeled. The default
		// continuous posture is used for this conventional viewport.
		if name == "device-posture" {
			return value == "continuous"
		}
		if name == "forced-colors" || name == "inverted-colors" {
			return value == "none"
		}
		// The headless renderer exposes no physical pointing or hover device.
		// Keep the primary and any-device capabilities consistently absent.
		if name == "hover" || name == "any-hover" {
			return value == "none"
		}
		if name == "pointer" || name == "any-pointer" {
			return value == "none"
		}
		// The output surface is a raster bitmap with progressive updates,
		// not a character-cell grid or an interlaced display.
		if name == "scan" {
			return value == "progressive"
		}
		if name == "grid" {
			return value == "0"
		}
		// This renderer has no visible browser chrome or discoverable back button.
		if name == "nav-controls" {
			return value == "none"
		}
		if name == "shape" {
			return value == "rect"
		}
		if _, _, isDisplayFeature := cssViewportDisplayFeatureName(name); isDisplayFeature {
			return cssViewportDisplayFeatureMatches(name, value)
		}
		if name == "min-width" || name == "max-width" || name == "width" {
			return cssViewportLengthMatches(value, width, name)
		}
		if name == "min-height" || name == "max-height" || name == "height" {
			return cssViewportLengthMatches(value, height, name)
		}
		if name == "min-aspect-ratio" || name == "max-aspect-ratio" || name == "aspect-ratio" {
			return cssViewportRatioMatches(value, width, height, name)
		}
		if name == "min-resolution" || name == "max-resolution" || name == "resolution" {
			return cssViewportResolutionMatches(value, name)
		}
		return false
	}
	// Discrete integer display features require colon equality. Other
	// range-type features (width, height, aspect-ratio, resolution) accept "=".
	rangeFields := cssViewportRangeFields(body)
	for i := range rangeFields {
		rangeFields[i] = cssViewportDeviceFeatureAlias(rangeFields[i])
	}
	// A reversed length range compares its signed bound against the
	// viewport dimension directly. Preserve the established behavior for
	// zero dimensions in this operand order; feature-first and other feature
	// forms still fail closed when their runtime dimension is unavailable.
	reversedLengthRange := len(rangeFields) == 3 &&
		cssViewportRangeLengthFeature(rangeFields[2])
	reversedNegativeLowerBoundChain := len(rangeFields) == 5 &&
		cssViewportRangeLengthFeature(rangeFields[2]) &&
		strings.HasPrefix(rangeFields[0], "-")
	descendingNegativeLowerBoundChain := len(rangeFields) == 5 &&
		cssViewportRangeLengthFeature(rangeFields[2]) &&
		(rangeFields[1] == ">" || rangeFields[1] == ">=") &&
		(rangeFields[3] == ">" || rangeFields[3] == ">=") &&
		strings.HasPrefix(rangeFields[4], "-")
	if !reversedLengthRange && !reversedNegativeLowerBoundChain &&
		!descendingNegativeLowerBoundChain &&
		!cssViewportFeatureValueAvailable(raw, width, height) {
		return false
	}
	// Keep ordinary whitespace-delimited length comparisons on a direct path.
	// In particular, a leading minus belongs to the numeric token and must
	// survive feature-name decoding and generic range-family dispatch.
	if fields := strings.Fields(body); len(fields) == 3 &&
		isCSSViewportComparisonOperator(fields[1]) {
		feature, bound, reversed := fields[0], fields[2], false
		if cssViewportRangeLengthFeature(fields[2]) {
			feature, bound, reversed = fields[2], fields[0], true
		}
		feature = cssViewportDeviceFeatureAlias(feature)
		if cssViewportRangeLengthFeature(feature) {
			var actual float64
			switch feature {
			case "width", "min-width", "max-width":
				actual = float64(width)
			case "height", "min-height", "max-height":
				actual = float64(height)
			}
			value, valid := cssViewportRangeLength(bound)
			if !valid || (!reversed && actual <= 0) {
				return false
			}
			// Feature-first width/height comparisons keep ordinary negative
			// lengths invalid. Inspect the original signed token and parse its
			// positive magnitude independently so escaped units (for example
			// -1r\\65 m) follow the same rule. Negative zero and representable
			// subnormal magnitudes remain accepted by the range grammar.
			if !reversed && strings.HasPrefix(strings.TrimSpace(bound), "-") {
				magnitude, magnitudeOK := cssViewportLength(strings.TrimPrefix(strings.TrimSpace(bound), "-"))
				if !magnitudeOK || magnitude >= math.Float64frombits(0x0010000000000000) {
					return false
				}
			}
			if reversed {
				return cssViewportCompare(value, fields[1], actual)
			}
			return cssViewportCompare(actual, fields[1], value)
		}
	}
	// Chained viewport ranges with a negative lower bound need their own
	// early path as well. Parse the magnitude separately so the signed
	// lower operand is retained, and treat a zero viewport dimension as a
	// valid numeric value for the range comparison.
	if len(rangeFields) == 5 &&
		cssViewportRangeLengthFeature(rangeFields[2]) &&
		strings.HasPrefix(rangeFields[0], "-") {
		if !cssViewportRangeChainOperatorsCanEvaluate(rangeFields[1], rangeFields[3]) {
			return false
		}
		// Parse both bounds through the signed range-length parser. Keeping
		// the lower operand signed avoids reconstructing it from a positive
		// magnitude and ensures inclusive zero upper bounds use the same
		// numeric comparison path as every other chained range.
		lower, lowerOK := cssViewportRangeLength(rangeFields[0])
		upper, upperOK := cssViewportRangeLength(rangeFields[4])
		if !lowerOK || !upperOK {
			return false
		}
		var actual float64
		switch rangeFields[2] {
		case "width", "min-width", "max-width":
			actual = float64(width)
		case "height", "min-height", "max-height":
			actual = float64(height)
		}
		return cssViewportCompare(lower, rangeFields[1], actual) &&
			cssViewportCompare(actual, rangeFields[3], upper)
	}
	// Resolve a reversed viewport-length range immediately. Keeping this
	// explicit path ahead of the generic feature-family dispatch ensures a
	// valid negative lower bound (for example, -1px < width) is compared
	// as a signed length instead of being mistaken for an invalid feature.
	if len(rangeFields) == 3 && isCSSViewportComparisonOperator(rangeFields[1]) &&
		cssViewportRangeLengthFeature(rangeFields[2]) && strings.HasPrefix(rangeFields[0], "-") {
		// A zero-sized viewport is still a valid numeric width/height value
		// for a range comparison. The general feature-value helper rejects
		// zero for boolean/min/max feature handling, so read the dimension
		// directly in this signed lower-bound path.
		var actual float64
		switch rangeFields[2] {
		case "width", "min-width", "max-width":
			actual = float64(width)
		case "height", "min-height", "max-height":
			actual = float64(height)
		}
		bound, valid := cssViewportRangeLength(rangeFields[0])
		return valid && cssViewportCompare(bound, rangeFields[1], actual)
	}
	// A negative length bound to the right of a width/height feature is
	// valid range syntax too. Evaluate it symmetrically with the reversed
	// form (-1px < width), retaining the sign through unit conversion.
	if len(rangeFields) == 3 && isCSSViewportComparisonOperator(rangeFields[1]) &&
		cssViewportRangeLengthFeature(rangeFields[0]) && strings.HasPrefix(rangeFields[2], "-") {
		var actual float64
		switch rangeFields[0] {
		case "width", "min-width", "max-width":
			actual = float64(width)
		case "height", "min-height", "max-height":
			actual = float64(height)
		}
		bound, valid := cssViewportRangeLength(rangeFields[2])
		return valid && cssViewportCompare(actual, rangeFields[1], bound)
	}
	// Viewport-segment counts are range features and accept equality comparisons.
	// Evaluate display-color ranges before the other range feature families.
	// This keeps integer feature aliases and comparison forms on one code path.
	if matched, handled := cssViewportDisplayFeatureRangeMatches(body); handled {
		return matched
	}
	// Media Queries Level 4 range syntax: width/height lengths and
	// aspect-ratio values, including reversed and chained comparisons.
	if len(rangeFields) == 3 {
		if !isCSSViewportComparisonOperator(rangeFields[1]) {
			return false
		}
		if rangeFields[0] == "aspect-ratio" {
			if rangeFields[1] == "=" {
				return cssViewportRangeRatioEqual(rangeFields[2], width, height)
			}
			comparison, valid := cssViewportRangeRatioCompare(rangeFields[2], width, height)
			return valid && cssViewportCompareOrdering(comparison, rangeFields[1])
		}
		if rangeFields[2] == "aspect-ratio" {
			if rangeFields[1] == "=" {
				return cssViewportRangeRatioEqual(rangeFields[0], width, height)
			}
			comparison, valid := cssViewportRangeRatioCompare(rangeFields[0], width, height)
			return valid && cssViewportCompareOrdering(-comparison, rangeFields[1])
		}
		if rangeFields[0] == "resolution" {
			if _, valid := cssViewportResolution(rangeFields[2]); !valid {
				return false
			}
			boundToOne, valid := cssViewportResolutionCompareOne(rangeFields[2])
			return valid && cssViewportCompareOrdering(-boundToOne, rangeFields[1])
		}
		if rangeFields[2] == "resolution" {
			if _, valid := cssViewportResolution(rangeFields[0]); !valid {
				return false
			}
			boundToOne, valid := cssViewportResolutionCompareOne(rangeFields[0])
			return valid && cssViewportCompareOrdering(boundToOne, rangeFields[1])
		}
		if actual, ok := cssViewportDisplayFeatureValue(rangeFields[0]); ok {
			bound, valid := cssViewportInteger(rangeFields[2])
			return valid && cssViewportCompare(actual, rangeFields[1], bound)
		}
		if actual, ok := cssViewportDisplayFeatureValue(rangeFields[2]); ok {
			bound, valid := cssViewportInteger(rangeFields[0])
			return valid && cssViewportCompare(bound, rangeFields[1], actual)
		}
		if actual, ok := cssViewportRangeLengthFeatureValue(rangeFields[0], width, height); ok {
			bound, valid := cssViewportRangeLength(rangeFields[2])
			// Negative viewport length feature values are invalid for
			// width/height range matching, regardless of operand position.
			if !valid || bound < 0 {
				return false
			}
			return cssViewportCompare(actual, rangeFields[1], bound)
		}
		if actual, ok := cssViewportRangeLengthFeatureValue(rangeFields[2], width, height); ok {
			bound, valid := cssViewportRangeLength(rangeFields[0])
			if !valid {
				return false
			}
			// Negative lower bounds are valid when the feature is on the
			// right-hand side; preserve the source
			// comparison direction: -1px < width means bound < actual.
			return cssViewportCompare(bound, rangeFields[1], actual)
		}
	}
	if len(rangeFields) == 5 && rangeFields[2] == "aspect-ratio" {
		if !cssViewportRangeChainOperatorsCanEvaluate(rangeFields[1], rangeFields[3]) {
			return false
		}
		lowerComparison, lowerOK := cssViewportRangeRatioCompare(rangeFields[0], width, height)
		upperComparison, upperOK := cssViewportRangeRatioCompare(rangeFields[4], width, height)
		return lowerOK && upperOK &&
			cssViewportCompareOrdering(-lowerComparison, rangeFields[1]) &&
			cssViewportCompareOrdering(upperComparison, rangeFields[3])
	}
	if len(rangeFields) == 5 && rangeFields[2] == "resolution" {
		if !cssViewportRangeChainOperatorsCanEvaluate(rangeFields[1], rangeFields[3]) {
			return false
		}
		if _, lowerOK := cssViewportResolution(rangeFields[0]); !lowerOK {
			return false
		}
		if _, upperOK := cssViewportResolution(rangeFields[4]); !upperOK {
			return false
		}
		lowerToOne, lowerOK := cssViewportResolutionCompareOne(rangeFields[0])
		upperToOne, upperOK := cssViewportResolutionCompareOne(rangeFields[4])
		return lowerOK && upperOK &&
			cssViewportCompareOrdering(lowerToOne, rangeFields[1]) &&
			cssViewportCompareOrdering(-upperToOne, rangeFields[3])
	}
	if len(rangeFields) == 5 {
		if !cssViewportRangeChainOperatorsCanEvaluate(rangeFields[1], rangeFields[3]) {
			return false
		}
		if actual, ok := cssViewportDisplayFeatureValue(rangeFields[2]); ok {
			lower, lowerOK := cssViewportInteger(rangeFields[0])
			upper, upperOK := cssViewportInteger(rangeFields[4])
			return lowerOK && upperOK &&
				cssViewportCompare(lower, rangeFields[1], actual) &&
				cssViewportCompare(actual, rangeFields[3], upper)
		}
		actual, ok := cssViewportFeatureValue(rangeFields[2], width, height)
		if cssViewportRangeLengthFeature(rangeFields[2]) {
			// Range comparisons use the numeric viewport dimension even when
			// it is zero. The general feature-value helper intentionally treats
			// zero as unavailable for boolean/min/max feature evaluation.
			switch rangeFields[2] {
			case "width", "min-width", "max-width":
				actual, ok = float64(width), true
			case "height", "min-height", "max-height":
				actual, ok = float64(height), true
			}
		}
		if !ok {
			return false
		}
		lower, okLower := cssViewportRangeLength(rangeFields[0])
		upper, okUpper := cssViewportRangeLength(rangeFields[4])
		return okLower && okUpper &&
			cssViewportCompare(lower, rangeFields[1], actual) &&
			cssViewportCompare(actual, rangeFields[3], upper)
	}
	return false
}

func cssViewportInteger(raw string) (float64, bool) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return 0, false
	}
	for i := 0; i < len(raw); i++ {
		if raw[i] < '0' || raw[i] > '9' {
			return 0, false
		}
	}
	value, err := strconv.ParseUint(raw, 10, 64)
	if err != nil {
		return 0, false
	}
	return float64(value), true
}

func cssViewportDisplayFeatureName(name string) (base, operator string, ok bool) {
	base, operator = name, "="
	if strings.HasPrefix(base, "min-") {
		base, operator = strings.TrimPrefix(base, "min-"), ">="
	} else if strings.HasPrefix(base, "max-") {
		base, operator = strings.TrimPrefix(base, "max-"), "<="
	}
	switch base {
	case "color", "monochrome", "color-index", "horizontal-viewport-segments", "vertical-viewport-segments":
		return base, operator, true
	default:
		return "", "", false
	}
}

func cssViewportDisplayFeatureValue(name string) (float64, bool) {
	base, _, ok := cssViewportDisplayFeatureName(name)
	if !ok {
		return 0, false
	}
	switch base {
	case "color":
		return 8, true // 8 bits per RGB color component in the raster output.
	case "monochrome", "color-index":
		return 0, true // True-color bitmap; no monochrome/color-index planes.
	case "horizontal-viewport-segments", "vertical-viewport-segments":
		return 1, true // Conventional non-foldable viewport has one segment per axis.
	default:
		return 0, false
	}
}

func cssViewportMediaInteger(feature, raw string) (float64, bool) {
	base, _, isDisplayFeature := cssViewportDisplayFeatureName(feature)
	if isDisplayFeature && isCSSViewportNegativeRangeIntegerFeature(base) {
		raw = strings.TrimSpace(raw)
		if raw == "" {
			return 0, false
		}
		value, err := strconv.ParseInt(raw, 10, 64)
		if err != nil {
			return 0, false
		}
		return float64(value), true
	}
	return cssViewportInteger(raw)
}

func isCSSViewportNegativeRangeIntegerFeature(feature string) bool {
	switch feature {
	case "color", "monochrome", "color-index",
		"horizontal-viewport-segments", "vertical-viewport-segments":
		return true
	default:
		return false
	}
}

func cssViewportDisplayFeatureMatches(name, raw string) bool {
	bound, valid := cssViewportMediaInteger(name, raw)
	if !valid {
		return false
	}
	actual, ok := cssViewportDisplayFeatureValue(name)
	if !ok {
		return false
	}
	_, operator, ok := cssViewportDisplayFeatureName(name)
	return ok && cssViewportCompare(actual, operator, bound)
}

func cssViewportFeatureValue(name string, width, height int) (float64, bool) {
	switch name {
	case "width":
		if width > 0 {
			return float64(width), true
		}
	case "height":
		if height > 0 {
			return float64(height), true
		}
	case "resolution":
		return 1, true
	}
	return 0, false
}

func isCSSViewportNumberToken(raw string) bool {
	i := 0
	if i < len(raw) && (raw[i] == '+' || raw[i] == '-') {
		i++
	}
	digits := 0
	for i < len(raw) && raw[i] >= '0' && raw[i] <= '9' {
		i++
		digits++
	}
	if i < len(raw) && raw[i] == '.' {
		i++
		for i < len(raw) && raw[i] >= '0' && raw[i] <= '9' {
			i++
			digits++
		}
	}
	if digits == 0 {
		return false
	}
	if i < len(raw) && (raw[i] == 'e' || raw[i] == 'E') {
		i++
		if i < len(raw) && (raw[i] == '+' || raw[i] == '-') {
			i++
		}
		exponentDigits := 0
		for i < len(raw) && raw[i] >= '0' && raw[i] <= '9' {
			i++
			exponentDigits++
		}
		if exponentDigits == 0 {
			return false
		}
	}
	return i == len(raw)
}

// cssViewportDimensionNumberEnd returns the end of the longest valid CSS
// number token at the start of raw. The remaining bytes, if any, are the
// dimension's unit identifier and may contain CSS escapes.
func cssViewportDimensionNumberEnd(raw string) int {
	end := 0
	for i := 1; i <= len(raw); i++ {
		if isCSSViewportNumberToken(raw[:i]) {
			end = i
		}
	}
	return end
}

func cssViewportLength(raw string) (float64, bool) {
	raw = strings.TrimSpace(strings.ToLower(raw))
	// Decode the unit as a CSS identifier before matching known dimensions.
	// The trailing space terminates a hexadecimal escape at end-of-token.
	raw = cssViewportDecodeDimensionUnit(raw)
	// CSS permits a unitless zero where a length is expected. Keep other
	// unitless numbers invalid so values such as "1" are not treated as px.
	if isCSSViewportNumberToken(raw) {
		value, err := strconv.ParseFloat(raw, 64)
		if err == nil && value == 0 && !math.IsNaN(value) && !math.IsInf(value, 0) {
			return 0, true
		}
		return 0, false
	}
	// Keep absolute-unit conversions as rational numerator/denominator pairs.
	// Computing the factor at runtime avoids accidental integer constant
	// division (for example, 96/72 becoming 1 instead of 4/3).
	units := []struct {
		suffix                 string
		numerator, denominator float64
	}{
		{"px", 1, 1}, {"rem", 16, 1}, {"em", 16, 1}, {"in", 96, 1},
		{"cm", 9600, 254}, {"mm", 960, 254}, {"q", 960, 1016},
		{"pt", 96, 72}, {"pc", 16, 1},
	}
	for _, unit := range units {
		if strings.HasSuffix(raw, unit.suffix) {
			number := strings.TrimSuffix(raw, unit.suffix)
			if !isCSSViewportNumberToken(number) {
				return 0, false
			}
			value, err := strconv.ParseFloat(number, 64)
			// Reject malformed, negative, and non-finite numeric values.
			if err != nil || value < 0 || math.IsNaN(value) || math.IsInf(value, 0) {
				return 0, false
			}
			// ParseFloat may return zero for a non-zero decimal significand when
			// its magnitude is below float64 range. Do not accept that as 0px.
			if value == 0 && cssViewportNumberTokenHasNonZeroDigit(number) {
				return 0, false
			}
			factor := unit.numerator / unit.denominator
			converted := value * factor
			if math.IsNaN(converted) || math.IsInf(converted, 0) {
				return 0, false
			}
			return converted, true
		}
	}
	return 0, false
}

// cssViewportRangeLength parses a length operand in a Media Queries Level 4
// range comparison. Unlike colon-form feature values, comparison bounds may
// be negative; callers use this only for range operands, never min/max values.
func cssViewportRangeLength(raw string) (float64, bool) {
	raw = strings.TrimSpace(strings.ToLower(raw))
	// Reject malformed repeated signs before stripping the one permitted
	// leading range sign. This keeps --0px and -+0px invalid even though
	// ParseFloat accepts a signed zero after token normalization.
	if strings.HasPrefix(raw, "--") || strings.HasPrefix(raw, "-+") {
		return 0, false
	}
	if strings.HasPrefix(raw, "-") {
		// Consume exactly one range sign. Passing a second sign through to
		// cssViewportLength would let malformed tokens such as "--0px"
		// become valid after the first sign is stripped.
		raw = strings.TrimPrefix(raw, "-")
		if strings.HasPrefix(raw, "+") || strings.HasPrefix(raw, "-") {
			return 0, false
		}
		value, ok := cssViewportLength(raw)
		if !ok {
			return 0, false
		}
		return -value, true
	}
	return cssViewportLength(raw)
}

// cssViewportNumberTokenHasNonZeroDigit reports whether a validated CSS
// number token has a non-zero significand. Exponent digits do not affect
// whether the represented decimal value is mathematically zero.
func cssViewportNumberTokenHasNonZeroDigit(raw string) bool {
	for i := 0; i < len(raw); i++ {
		if raw[i] == 'e' || raw[i] == 'E' {
			break
		}
		if raw[i] >= '1' && raw[i] <= '9' {
			return true
		}
	}
	return false
}

// cssViewportResolution converts CSS resolution units to dppx. This renderer
// maps one output pixel to one CSS pixel, so its effective screen resolution is
// exactly 1dppx (96dpi).
func cssViewportDecodeDimensionUnit(raw string) string {
	raw = strings.TrimSpace(strings.ToLower(raw))
	numberEnd := cssViewportDimensionNumberEnd(raw)
	// Accept both a complete dimension token (for example, "40p\\78") and
	// a standalone unit identifier (for example, "p\\78"). The latter is
	// useful to callers that validate or normalize a unit independently.
	unitStart := numberEnd
	if unitStart >= len(raw) {
		return raw
	}
	unit := raw[unitStart:]
	if strings.IndexByte(unit, 92) < 0 {
		return raw
	}
	// A terminal hexadecimal escape is valid at end-of-input; the shared
	// identifier decoder already accepts it without an explicit terminator.
	// Decode the original token first so the helper does not accidentally
	// reinterpret synthetic trailing whitespace as part of a caller's token.
	decoded, valid := decodeCSSIdentifier(unit)
	if !valid {
		return raw
	}
	return raw[:unitStart] + strings.ToLower(decoded)
}

func cssViewportResolution(raw string) (float64, bool) {
	value, valid := cssViewportResolutionRational(raw)
	if !valid {
		return 0, false
	}
	// The rational parser deliberately supports values outside float64's
	// magnitude range (for example 1e400dppx). Keep the float return only for
	// legacy callers; range comparisons and validity use the exact value.
	converted, _ := value.Float64()
	return converted, true
}

// cssViewportResolutionExponentWithinLimit bounds exponent expansion for
// exact rational parsing. It intentionally permits magnitudes through 400
// (including 1e400 and 1e-400) while rejecting unreasonable exponent tokens
// such as 1e999 before allocating large integers.
func cssViewportResolutionExponentWithinLimit(number string) bool {
	_, exponent, hasExponent := strings.Cut(strings.ToLower(number), "e")
	if !hasExponent {
		return true
	}
	exponent = strings.TrimSpace(exponent)
	value, err := strconv.Atoi(exponent)
	return err == nil && value >= -400 && value <= 400
}

// cssViewportDecimalRational parses a CSS decimal number into an exact
// rational without relying on big.Rat.SetString's exponent support, which
// differs across the minimum supported Go toolchains.
func cssViewportDecimalRational(number string) (*big.Rat, bool) {
	number = strings.TrimSpace(number)
	mantissa, exponentText, hasExponent := strings.Cut(strings.ToLower(number), "e")
	exponent := 0
	if hasExponent {
		parsed, err := strconv.Atoi(exponentText)
		if err != nil || parsed < -400 || parsed > 400 {
			return nil, false
		}
		exponent = parsed
	}
	sign := 1
	if strings.HasPrefix(mantissa, "+") || strings.HasPrefix(mantissa, "-") {
		if mantissa[0] == '-' {
			sign = -1
		}
		mantissa = mantissa[1:]
	}
	whole, fraction, hasDecimal := strings.Cut(mantissa, ".")
	if !hasDecimal {
		fraction = ""
	}
	digits := whole + fraction
	if digits == "" {
		return nil, false
	}
	numerator, ok := new(big.Int).SetString(digits, 10)
	if !ok {
		return nil, false
	}
	if sign < 0 {
		numerator.Neg(numerator)
	}
	scale := len(fraction) - exponent
	denominator := big.NewInt(1)
	if scale > 0 {
		denominator.Exp(big.NewInt(10), big.NewInt(int64(scale)), nil)
	} else if scale < 0 {
		factor := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(-scale)), nil)
		numerator.Mul(numerator, factor)
	}
	return new(big.Rat).SetFrac(numerator, denominator), true
}

// cssViewportResolutionRational parses a resolution dimension and converts it
// to dppx without passing through float64. This preserves valid decimal
// exponents that underflow to zero or overflow to infinity as float64.
func cssViewportResolutionRational(raw string) (*big.Rat, bool) {
	raw = cssViewportDecodeDimensionUnit(raw)
	units := []struct {
		suffix                 string
		numerator, denominator int64
	}{
		{"dppx", 1, 1}, {"dpi", 1, 96}, {"dpcm", 127, 4800}, {"x", 1, 1},
	}
	for _, unit := range units {
		if !strings.HasSuffix(raw, unit.suffix) {
			continue
		}
		number := strings.TrimSpace(strings.TrimSuffix(raw, unit.suffix))
		if !isCSSViewportNumberToken(number) || !cssViewportResolutionExponentWithinLimit(number) {
			return nil, false
		}
		value, ok := cssViewportDecimalRational(number)
		if !ok {
			return nil, false
		}
		factor := new(big.Rat).SetFrac(big.NewInt(unit.numerator), big.NewInt(unit.denominator))
		return value.Mul(value, factor), true
	}
	return nil, false
}

func cssViewportResolutionMatches(raw, feature string) bool {
	// Keep the existing parser's finite-value and unit validation, then compare
	// the decimal operand and unit conversion as an exact rational against the
	// renderer's 1dppx output resolution.
	if _, valid := cssViewportResolution(raw); !valid {
		return false
	}
	comparison, valid := cssViewportResolutionCompareOne(raw)
	if !valid {
		return false
	}
	switch feature {
	case "min-resolution":
		// The actual resolution (1dppx) is greater than every negative bound.
		return comparison <= 0
	case "max-resolution":
		return comparison >= 0 && !cssViewportResolutionIsNonPositive(raw)
	default:
		// Equality requires a positive resolution value.
		return comparison == 0 && !cssViewportResolutionIsNonPositive(raw)
	}
}

// cssViewportResolutionCompareOne compares a CSS resolution with 1dppx using
// exact decimal arithmetic. This avoids treating nearby but distinct decimal
// values as equal due to a broad floating-point tolerance.
func cssViewportResolutionCompareOne(raw string) (int, bool) {
	value, valid := cssViewportResolutionRational(raw)
	if !valid {
		return 0, false
	}
	unit := cssViewportDecodeDimensionUnit(raw)
	// Preserve compatibility for rounded decimal dpcm spellings of 1dppx,
	// but make the tolerance decision exclusively with exact rational math.
	if strings.HasSuffix(unit, "dpcm") {
		difference := new(big.Rat).Sub(new(big.Rat).Set(value), big.NewRat(1, 1))
		difference.Abs(difference)
		// The decimal compatibility boundary is specified at 1e-10 dppx.
		// Keep a tiny rational guard for the final decimal-place conversion
		// edge so equivalent lower-bound spellings are treated symmetrically;
		// the next tested decimal step remains outside this window.
		if difference.Cmp(big.NewRat(100005, 1000000000000000)) <= 0 {
			return 0, true
		}
	}
	return value.Cmp(big.NewRat(1, 1)), true
}

// cssViewportCompareOrdering applies a range operator to an exact ordering
// result: -1 means left < right, 0 means equal, and 1 means left > right.
func cssViewportCompareOrdering(comparison int, operator string) bool {
	switch operator {
	case "<":
		return comparison < 0
	case "<=":
		return comparison <= 0
	case ">":
		return comparison > 0
	case ">=":
		return comparison >= 0
	case "=":
		return comparison == 0
	}
	return false
}

func cssViewportResolutionIsNonPositive(raw string) bool {
	value, valid := cssViewportResolutionRational(raw)
	return !valid || value.Sign() <= 0
}

func cssViewportResolutionIsZero(raw string) bool {
	value, valid := cssViewportResolutionRational(raw)
	return !valid || value.Sign() == 0
}

func cssViewportAspectRatio(width, height int) (float64, bool) {
	if width <= 0 || height <= 0 {
		return 0, false
	}
	return float64(width) / float64(height), true
}

func cssViewportRatio(raw string) (float64, bool) {
	numerator, denominator, hasDenominator := strings.Cut(strings.TrimSpace(raw), "/")
	numerator = strings.TrimSpace(numerator)
	if hasDenominator {
		denominator = strings.TrimSpace(denominator)
	} else {
		// CSS <ratio> permits a single number, with an implicit denominator of 1.
		denominator = "1"
	}
	if !isCSSViewportNumberToken(numerator) || !isCSSViewportNumberToken(denominator) {
		return 0, false
	}
	n, errN := strconv.ParseFloat(numerator, 64)
	d, errD := strconv.ParseFloat(denominator, 64)
	if errN != nil || errD != nil || n < 0 || d <= 0 ||
		math.IsNaN(n) || math.IsNaN(d) || math.IsInf(n, 0) || math.IsInf(d, 0) {
		return 0, false
	}
	ratio := n / d
	return ratio, ratio >= 0 && !math.IsNaN(ratio) && !math.IsInf(ratio, 0)
}

const cssViewportEqualityRelativeTolerance = 1e-15

func cssViewportRatioMatches(raw string, width, height int, feature string) bool {
	if width <= 0 || height <= 0 {
		return false
	}
	// Integer ratio operands and viewport dimensions can be compared exactly,
	// including values outside float64's integer precision and exponent range.
	if comparison, handled := cssViewportIntegerRatioCompare(raw, width, height); handled {
		switch feature {
		case "min-aspect-ratio":
			return comparison >= 0
		case "max-aspect-ratio":
			return comparison <= 0
		default:
			return comparison == 0
		}
	}
	expected, valid := cssViewportRatio(raw)
	if !valid {
		return false
	}
	actual := float64(width) / float64(height)
	// The ratio parser rejects non-finite quotients, including overflow.
	if math.IsNaN(actual) || math.IsInf(actual, 0) {
		return false
	}
	switch feature {
	case "min-aspect-ratio":
		return actual >= expected
	case "max-aspect-ratio":
		return actual <= expected
	default:
		// Colon-form decimal values historically accept finite approximations
		// of repeating ratios (for example 1.3333333333 for 4/3).
		const ratioDecimalCompatibilityTolerance = 1e-10
		return math.Abs(actual-expected) <= ratioDecimalCompatibilityTolerance*math.Max(math.Abs(actual), math.Abs(expected))
	}
}

// cssViewportIntegerRatioCompare compares an integer <ratio> to integer
// viewport dimensions without floating-point rounding or multiplication
// overflow. The result compares viewport width/height with numerator/
// denominator. handled is false for decimal/exponent operands, which retain
// the existing floating-point compatibility path.
// cssViewportRangeRatioEqual preserves the established decimal-ratio
// equality compatibility for repeating viewport ratios (for example,
// 1.3333333333333333 for 800/600). The narrow relative tolerance is used only
// for equality; ordering operators continue to use exact rational comparison.
func cssViewportRangeRatioEqual(raw string, width, height int) bool {
	comparison, valid := cssViewportRangeRatioCompare(raw, width, height)
	if !valid {
		return false
	}
	if comparison == 0 {
		return true
	}
	numerator, denominator, hasDenominator := strings.Cut(strings.TrimSpace(raw), "/")
	if !hasDenominator {
		denominator = "1"
	}
	n, okN := new(big.Rat).SetString(strings.TrimSpace(numerator))
	d, okD := new(big.Rat).SetString(strings.TrimSpace(denominator))
	if !okN || !okD || d.Sign() <= 0 {
		return false
	}
	bound := new(big.Rat).Quo(n, d)
	actual := new(big.Rat).SetFrac(big.NewInt(int64(width)), big.NewInt(int64(height)))
	difference := new(big.Rat).Sub(new(big.Rat).Set(actual), bound)
	difference.Abs(difference)
	scale := new(big.Rat).Set(actual)
	if bound.Cmp(scale) > 0 {
		scale.Set(bound)
	}
	if scale.Sign() == 0 {
		return false
	}
	// Keep the repeating-decimal compatibility window below the distance
	// to the next adjacent decimal at 4/3: 1.3333333333333333 is accepted,
	// while both 1.3333333333333332 and 1.3333333333333334 are rejected.
	tolerance := new(big.Rat).Quo(scale, big.NewRat(40000000000000000, 1))
	return difference.Cmp(tolerance) <= 0
}

// cssViewportRangeRatioCompare compares a CSS <ratio> bound to the
// viewport's width/height using exact rational arithmetic. Unlike the legacy
// colon-form compatibility matcher, MQ4 range operators must not blur nearby
// decimal values into equality through a floating-point tolerance.
func cssViewportRangeRatioCompare(raw string, width, height int) (int, bool) {
	if width <= 0 || height <= 0 {
		return 0, false
	}
	numerator, denominator, hasDenominator := strings.Cut(strings.TrimSpace(raw), "/")
	if !hasDenominator {
		denominator = "1"
	}
	numerator = strings.TrimSpace(numerator)
	denominator = strings.TrimSpace(denominator)
	if !isCSSViewportNumberToken(numerator) || !isCSSViewportNumberToken(denominator) {
		return 0, false
	}
	n, okN := new(big.Rat).SetString(numerator)
	d, okD := new(big.Rat).SetString(denominator)
	if !okN || !okD || n.Sign() < 0 || d.Sign() <= 0 {
		return 0, false
	}
	ratio := new(big.Rat).Quo(n, d)
	actual := new(big.Rat).SetFrac(big.NewInt(int64(width)), big.NewInt(int64(height)))
	return actual.Cmp(ratio), true
}

func cssViewportIntegerRatioCompare(raw string, width, height int) (comparison int, handled bool) {
	numerator, denominator, hasDenominator := strings.Cut(strings.TrimSpace(raw), "/")
	if !hasDenominator {
		denominator = "1"
	}
	numerator = strings.TrimSpace(numerator)
	denominator = strings.TrimSpace(denominator)
	n, okN := new(big.Int).SetString(numerator, 10)
	d, okD := new(big.Int).SetString(denominator, 10)
	if !okN || !okD || n.Sign() < 0 || d.Sign() <= 0 {
		return 0, false
	}
	left := new(big.Int).Mul(big.NewInt(int64(width)), d)
	right := new(big.Int).Mul(big.NewInt(int64(height)), n)
	return left.Cmp(right), true
}

func cssViewportCompare(left float64, operator string, right float64) bool {
	switch operator {
	case ">":
		return left > right
	case ">=":
		return left >= right
	case "<":
		return left < right
	case "<=":
		return left <= right
	case "=":
		// Range comparisons operate on normalized floating-point CSS values.
		// Equivalent units (for example, dpcm and dppx) can differ by a few
		// representational bits after conversion, so use a scale-relative
		// tolerance for equality without making small values use a fixed epsilon.
		return math.Abs(left-right) <= cssViewportEqualityRelativeTolerance*math.Max(math.Abs(left), math.Abs(right))
	}
	return false
}

func cssViewportLengthMatches(raw string, actual int, feature string) bool {
	if actual <= 0 {
		return false
	}
	want, ok := cssViewportLength(raw)
	if !ok {
		return false
	}
	value := float64(actual)
	switch feature {
	case "min-width", "min-height":
		return value >= want
	case "max-width", "max-height":
		return value <= want
	default:
		return value == want
	}
}

// DiscoverResources performs a document-order walk using media-type-only
// matching for callers that do not supply viewport dimensions.
func (d *Document) DiscoverResources(baseURL *url.URL) ResourceDiscovery {
	return d.DiscoverResourcesForViewport(baseURL, 0, 0)
}

// DiscoverResourcesForViewport evaluates stylesheet media conditions against
// the page's configured CSS viewport while preserving document-order discovery.
func (d *Document) DiscoverResourcesForViewport(baseURL *url.URL, viewportWidth, viewportHeight int) ResourceDiscovery {
	result := ResourceDiscovery{}
	if d == nil || d.root == nil || baseURL == nil {
		return result
	}
	order := 0
	var precedingBlockingStylesheets []int
	var walk func(*xhtml.Node)
	walk = func(node *xhtml.Node) {
		if node == nil {
			return
		}
		if node.Type == xhtml.ElementNode {
			// Template contents are inert: do not discover nested scripts,
			// stylesheets, images, or other fetchable resources.
			if node.Namespace == "" && strings.EqualFold(node.Data, "template") {
				return
			}
			tag := strings.ToLower(node.Data)
			switch tag {
			case "link":
				if hasSpaceSeparatedToken(attributeValue(node, "rel"), "stylesheet") &&
					!hasSpaceSeparatedToken(attributeValue(node, "rel"), "alternate") &&
					!hasAttribute(node, "disabled") &&
					stylesheetMediaAppliesForViewport(attributeValue(node, "media"), viewportWidth, viewportHeight) {
					if raw := strings.TrimSpace(attributeValue(node, "href")); raw != "" {
						if resolved := resolveResourceURL(baseURL, raw); resolved != nil {
							result.Resources = append(result.Resources, ResourceRequest{URL: resolved, Kind: ResourceKindStylesheet, Initiator: "link", Order: order, node: node})
							precedingBlockingStylesheets = append(precedingBlockingStylesheets, order)
							order++
						}
					}
				}
			case "script":
				if !isHTMLScriptNode(node) {
					break
				}
				record := ScriptRecord{node: node, Kind: ScriptKindClassic, Scheduling: ScriptSchedulingParserBlocking, Order: order}
				scriptType := strings.ToLower(strings.TrimSpace(attributeValue(node, "type")))
				if semicolon := strings.IndexByte(scriptType, ';'); semicolon >= 0 {
					scriptType = strings.TrimSpace(scriptType[:semicolon])
				}
				if scriptType == "module" {
					record.Kind = ScriptKindModule
				} else if scriptType != "" && scriptType != "text/javascript" && scriptType != "application/javascript" && scriptType != "application/ecmascript" && scriptType != "text/ecmascript" {
					record.Kind = ScriptKindUnsupported
				}
				if hasAttribute(node, "async") {
					record.Scheduling = ScriptSchedulingAsync
				} else if hasAttribute(node, "defer") || record.Kind == ScriptKindModule {
					// Module scripts are deferred by default unless async is present.
					record.Scheduling = ScriptSchedulingDefer
				}
				if record.Kind == ScriptKindClassic && record.Scheduling == ScriptSchedulingParserBlocking {
					record.BlockingStylesheetOrders = append([]int(nil), precedingBlockingStylesheets...)
				}
				if raw := strings.TrimSpace(attributeValue(node, "src")); raw != "" {
					record.External = true
					record.SourceURL = resolveResourceURL(baseURL, raw)
					if record.SourceURL != nil {
						switch record.Kind {
						case ScriptKindClassic:
							result.Resources = append(result.Resources, ResourceRequest{URL: cloneURL(record.SourceURL), Kind: ResourceKindClassicScript, Initiator: "script", Order: order})
						case ScriptKindModule:
							result.Resources = append(result.Resources, ResourceRequest{URL: cloneURL(record.SourceURL), Kind: ResourceKindModuleScript, Initiator: "script", Order: order})
						}
					}
				} else {
					var source strings.Builder
					for child := node.FirstChild; child != nil; child = child.NextSibling {
						if child.Type == xhtml.TextNode {
							source.WriteString(child.Data)
						}
					}
					record.InlineSource = source.String()
				}
				result.Scripts = append(result.Scripts, record)
				order++
			case "audio", "video":
				// SVG has elements with media-like names, but only HTML media
				// elements participate in HTML resource discovery.
				if node.Namespace == "" {
					// A video poster is an image resource, independent of the
					// video's media source and its loading lifecycle.
					if tag == "video" {
						if raw := strings.TrimSpace(attributeValue(node, "poster")); raw != "" {
							if resolved := resolveResourceURL(baseURL, raw); resolved != nil {
								result.Resources = append(result.Resources, ResourceRequest{URL: resolved, Kind: ResourceKindImage, Initiator: "video-poster", Order: order, node: node})
								order++
							}
						}
					}
					if hasAttribute(node, "src") {
						// An explicit media src takes precedence over child source
						// candidates, even when its value cannot be fetched.
						if raw := strings.TrimSpace(attributeValue(node, "src")); raw != "" {
							if resolved := resolveResourceURL(baseURL, raw); resolved != nil {
								result.Resources = append(result.Resources, ResourceRequest{URL: resolved, Kind: ResourceKindMedia, Initiator: tag, Order: order, node: node})
								order++
							}
						}
					} else {
						// This engine has no media decoder capability table, so it
						// cannot negotiate MIME types or codecs. Select only the
						// first direct HTML source child with a valid HTTP(S) URL;
						// never fetch every alternative candidate.
						for child := node.FirstChild; child != nil; child = child.NextSibling {
							if child.Type != xhtml.ElementNode || child.Namespace != "" ||
								!strings.EqualFold(child.Data, "source") {
								continue
							}
							raw := strings.TrimSpace(attributeValue(child, "src"))
							if raw == "" {
								continue
							}
							resolved := resolveResourceURL(baseURL, raw)
							if resolved == nil {
								continue
							}
							result.Resources = append(result.Resources, ResourceRequest{URL: resolved, Kind: ResourceKindMedia, Initiator: "source", Order: order, node: child})
							order++
							break
						}
					}
				}
			case "track":
				parentIsHTMLMedia := node.Namespace == "" && node.Parent != nil &&
					node.Parent.Type == xhtml.ElementNode && node.Parent.Namespace == "" &&
					(strings.EqualFold(node.Parent.Data, "audio") || strings.EqualFold(node.Parent.Data, "video"))
				if parentIsHTMLMedia {
					if raw := strings.TrimSpace(attributeValue(node, "src")); raw != "" {
						if resolved := resolveResourceURL(baseURL, raw); resolved != nil {
							result.Resources = append(result.Resources, ResourceRequest{URL: resolved, Kind: ResourceKindTextTrack, Initiator: "track", Order: order, node: node})
							order++
						}
					}
				}
			case "img":
				if raw := strings.TrimSpace(attributeValue(node, "src")); raw != "" {
					if resolved := resolveResourceURL(baseURL, raw); resolved != nil {
						result.Resources = append(result.Resources, ResourceRequest{URL: resolved, Kind: ResourceKindImage, Initiator: "img", Order: order, node: node})
						order++
					}
				}
			}
		}
		for child := node.FirstChild; child != nil; child = child.NextSibling {
			walk(child)
		}
	}
	walk(d.root)
	return result
}

// DiscoverBackgroundImageResources resolves url() references from computed
// background-image values after stylesheet preparation. Repeated canonical
// URLs share one request while retaining all consuming elements.
func (d *Document) DiscoverBackgroundImageResources(baseURL *url.URL) []ResourceRequest {
	if d == nil || d.root == nil || baseURL == nil {
		return nil
	}
	rules := collectCSSRules(d)
	byURL := make(map[string]int)
	requests := make([]ResourceRequest, 0)
	order := 0
	walk(d.root, func(node *xhtml.Node) {
		if node == nil || node.Type != xhtml.ElementNode || isInsideHTMLTemplate(node) {
			return
		}
		style := computeNodeStyle(node, rules)
		imageBaseURL := computedCSSPropertyBaseURL(node, rules, "background-image")
		if imageBaseURL == nil {
			imageBaseURL = baseURL
		}
		for _, raw := range parseCSSImageURLs(style["background-image"]) {
			resolved := resolveResourceURL(imageBaseURL, raw)
			if resolved == nil {
				continue
			}
			key := stylesheetURLKey(resolved)
			if index, ok := byURL[key]; ok {
				requests[index].nodes = append(requests[index].nodes, node)
				continue
			}
			byURL[key] = len(requests)
			requests = append(requests, ResourceRequest{
				URL: resolved, Kind: ResourceKindImage, Initiator: "css-background-image",
				Order: order, node: node, nodes: []*xhtml.Node{node},
			})
			order++
		}
	})
	return requests
}

func attributeValue(node *xhtml.Node, name string) string {
	for _, attr := range node.Attr {
		if strings.EqualFold(attr.Key, name) {
			return attr.Val
		}
	}
	return ""
}

// isHTMLScriptNode excludes SVG/MathML script elements from HTML script
// execution and HTML parser-blocking classification.
func isHTMLScriptNode(node *xhtml.Node) bool {
	return node != nil && node.Type == xhtml.ElementNode &&
		strings.EqualFold(node.Data, "script") && node.Namespace == ""
}

// isInsideHTMLTemplate reports whether a node is in an inert HTML template
// contents subtree. Template descendants must not trigger resource fetches or
// execute as part of the containing document's parser lifecycle.
func isInsideHTMLTemplate(node *xhtml.Node) bool {
	for ancestor := node; ancestor != nil; ancestor = ancestor.Parent {
		if ancestor.Type == xhtml.ElementNode && ancestor.Namespace == "" &&
			strings.EqualFold(ancestor.Data, "template") {
			return true
		}
	}
	return false
}

func isExecutableHTMLScriptNode(node *xhtml.Node) bool {
	return isHTMLScriptNode(node) && !isInsideHTMLTemplate(node)
}

func hasAttribute(node *xhtml.Node, name string) bool {
	for _, attr := range node.Attr {
		if strings.EqualFold(attr.Key, name) {
			return true
		}
	}
	return false
}

func hasSpaceSeparatedToken(value, token string) bool {
	for _, part := range strings.Fields(strings.ToLower(value)) {
		if part == token {
			return true
		}
	}
	return false
}

// resolveModuleSpecifier resolves a browser URL-like module specifier against
// its importing module. Bare specifiers require import-map support and are
// deliberately rejected until that feature is implemented.
func resolveModuleSpecifier(referrer *url.URL, specifier string) (*url.URL, error) {
	if referrer == nil {
		return nil, errors.New("goheadless: module referrer URL must not be nil")
	}
	specifier = strings.TrimSpace(specifier)
	if specifier == "" {
		return nil, errors.New("goheadless: module specifier must not be empty")
	}
	isURLLike := strings.HasPrefix(specifier, "./") ||
		strings.HasPrefix(specifier, "../") ||
		strings.HasPrefix(specifier, "/") ||
		strings.HasPrefix(specifier, "?") ||
		strings.HasPrefix(specifier, "#")
	if !isURLLike {
		parsed, err := url.Parse(specifier)
		if err != nil {
			return nil, fmt.Errorf("goheadless: parse module specifier: %w", err)
		}
		isURLLike = parsed.IsAbs()
	}
	if !isURLLike {
		return nil, fmt.Errorf("goheadless: bare module specifier %q requires import-map support", specifier)
	}
	reference, err := url.Parse(specifier)
	if err != nil {
		return nil, fmt.Errorf("goheadless: parse module specifier: %w", err)
	}
	resolved := referrer.ResolveReference(reference)
	resolved.Scheme = strings.ToLower(resolved.Scheme)
	if (resolved.Scheme != "http" && resolved.Scheme != "https") || resolved.Host == "" {
		return nil, fmt.Errorf("goheadless: unsupported module URL %q", resolved.Redacted())
	}
	return resolved, nil
}

func resolveResourceURL(base *url.URL, raw string) *url.URL {
	reference, err := url.Parse(raw)
	if err != nil {
		return nil
	}
	resolved := base.ResolveReference(reference)
	if (resolved.Scheme != "http" && resolved.Scheme != "https") || resolved.Host == "" {
		return nil
	}
	return resolved
}

// navigationCandidate owns all state that is not yet visible through Page.
type resourceTaskState uint8

const (
	resourceTaskPending resourceTaskState = iota
	resourceTaskCompleted
	resourceTaskFailed
	resourceTaskCanceled
)

func (state resourceTaskState) String() string {
	switch state {
	case resourceTaskPending:
		return "pending"
	case resourceTaskCompleted:
		return "completed"
	case resourceTaskFailed:
		return "failed"
	case resourceTaskCanceled:
		return "canceled"
	default:
		return "unknown"
	}
}

type resourceTaskSnapshot struct {
	ID            uint64
	Request       ResourceRequest
	State         resourceTaskState
	Err           string
	FinalURL      *url.URL
	StatusCode    int
	ContentType   string
	BytesReceived int64
	// ProcessingState reports the terminal outcome of registered resource processors.
	ProcessingState string
	// ProcessingErr contains the sanitized processing failure, independently of Err.
	ProcessingErr string
	// ProcessorsRun counts processors invoked, including one that returned an error or panicked.
	ProcessorsRun int
}

// ResourceTaskSnapshot is an immutable view of one resource fetch in the most
// recently started Page navigation. Request URL and headers are copied; parser
// node references are intentionally omitted.
type ResourceTaskSnapshot struct {
	NavigationID  uint64
	ID            uint64
	Request       ResourceRequest
	State         string
	Err           string
	FinalURL      *url.URL
	StatusCode    int
	ContentType   string
	BytesReceived int64
	// ProcessingState is not_started until a response enters the processor pipeline.
	// It then reports completed, failed, or canceled independently of State.
	ProcessingState string
	ProcessingErr   string
	ProcessorsRun   int
}

// ResourceTasks returns an isolated snapshot of resource fetches registered by
// the most recently started navigation. The snapshot remains available after
// navigation completion or Page.Close and is replaced when a newer navigation
// starts. Before any navigation starts, it returns nil; a navigation with no fetches returns an empty slice.
// publishResourceTaskTracker makes a candidate visible only while it is
// still the newest navigation. The tracker remains retained after completion.
func (p *Page) publishResourceTaskTracker(navigationID uint64, tracker *resourceTaskTracker) bool {
	if p == nil || tracker == nil {
		return false
	}
	p.navigation.mu.Lock()
	defer p.navigation.mu.Unlock()
	if navigationID != p.navigation.sequence {
		return false
	}
	p.resourceTasks = tracker
	p.resourceTaskNavigationID = navigationID
	return true
}

func (p *Page) ResourceTasks() []ResourceTaskSnapshot {
	if p == nil {
		return nil
	}
	p.navigation.mu.Lock()
	tracker := p.resourceTasks
	navigationID := p.resourceTaskNavigationID
	p.navigation.mu.Unlock()
	if tracker == nil {
		return nil
	}
	internal := tracker.snapshot()
	result := make([]ResourceTaskSnapshot, len(internal))
	for i := range internal {
		result[i] = resourceTaskSnapshotForPublic(navigationID, internal[i])
	}
	return result
}

// WaitForResourceTasks waits for every resource task registered by the latest
// navigation at the time of the call to reach a terminal state. It returns an
// isolated snapshot even when ctx is canceled, allowing callers to inspect
// tasks that completed before cancellation. A later navigation does not change
// which tracker this call waits for. Before any navigation has published a
// tracker, it returns a nil snapshot and ctx.Err().
func (p *Page) WaitForResourceTasks(ctx context.Context) ([]ResourceTaskSnapshot, error) {
	if ctx == nil {
		return nil, errors.New("goheadless: resource task wait context must not be nil")
	}
	if p == nil {
		return nil, ctx.Err()
	}
	p.navigation.mu.Lock()
	tracker := p.resourceTasks
	navigationID := p.resourceTaskNavigationID
	p.navigation.mu.Unlock()
	if tracker == nil {
		return nil, ctx.Err()
	}
	waitErr := tracker.waitIdle(ctx)
	internal := tracker.snapshot()
	result := make([]ResourceTaskSnapshot, len(internal))
	for i := range internal {
		result[i] = resourceTaskSnapshotForPublic(navigationID, internal[i])
	}
	return result, waitErr
}

func resourceTaskSnapshotForPublic(navigationID uint64, internal resourceTaskSnapshot) ResourceTaskSnapshot {
	return ResourceTaskSnapshot{
		NavigationID: navigationID, ID: internal.ID,
		Request: cloneResourceTaskRequest(internal.Request),
		State:   internal.State.String(), Err: internal.Err,
		FinalURL: redactResourceTaskURL(internal.FinalURL), StatusCode: internal.StatusCode,
		ContentType: internal.ContentType, BytesReceived: internal.BytesReceived,
		ProcessingState: internal.ProcessingState, ProcessingErr: internal.ProcessingErr, ProcessorsRun: internal.ProcessorsRun,
	}
}

func cloneResourceTaskRequest(request ResourceRequest) ResourceRequest {
	request = cloneResourceRequest(request)
	request.node = nil
	request.nodes = nil
	request.URL = redactResourceTaskURL(request.URL)
	for name, values := range request.Header {
		if isSensitiveResourceTaskHeader(name) {
			redacted := make([]string, len(values))
			for i := range redacted {
				redacted[i] = "[REDACTED]"
			}
			request.Header[name] = redacted
		}
	}
	return request
}

func redactResourceTaskURL(value *url.URL) *url.URL {
	value = cloneURL(value)
	if value == nil {
		return nil
	}
	if value.User != nil {
		if _, hasPassword := value.User.Password(); hasPassword {
			value.User = url.UserPassword(value.User.Username(), "xxxxx")
		}
	}
	value.RawQuery = redactResourceTaskQuery(value.RawQuery)
	return value
}

// redactResourceTaskQuery removes values from query parameters commonly used
// to carry credentials while preserving unrelated parameters and their order.
func redactResourceTaskQuery(rawQuery string) string {
	if rawQuery == "" {
		return rawQuery
	}
	parts := strings.Split(rawQuery, "&")
	for i, part := range parts {
		key, _, hasValue := strings.Cut(part, "=")
		decodedKey, err := url.QueryUnescape(key)
		if err != nil || !isSensitiveResourceTaskQueryParameter(decodedKey) {
			continue
		}
		if hasValue {
			parts[i] = key + "=%5BREDACTED%5D"
		} else {
			parts[i] = key + "=%5BREDACTED%5D"
		}
	}
	return strings.Join(parts, "&")
}

func isSensitiveResourceTaskQueryParameter(name string) bool {
	name = strings.ToLower(strings.TrimSpace(name))
	name = strings.ReplaceAll(name, "-", "_")
	switch name {
	case "access_token", "refresh_token", "id_token", "token",
		"api_key", "apikey", "key", "password", "passwd",
		"secret", "client_secret", "credential", "authorization",
		"auth", "signature", "sig", "code":
		return true
	}
	for _, suffix := range []string{"_token", "_key", "_secret", "_password", "_credential", "_signature"} {
		if strings.HasSuffix(name, suffix) {
			return true
		}
	}
	return false
}

func isSensitiveResourceTaskHeader(name string) bool {
	name = strings.ToLower(strings.TrimSpace(name))
	name = strings.ReplaceAll(name, "_", "-")
	switch name {
	case "authorization", "proxy-authorization", "cookie", "cookie2":
		return true
	}
	return strings.Contains(name, "auth") ||
		strings.Contains(name, "token") ||
		strings.Contains(name, "secret") ||
		strings.Contains(name, "credential") ||
		strings.Contains(name, "signature") ||
		strings.Contains(name, "api-key") ||
		strings.Contains(name, "cookie")
}

type resourceTaskTracker struct {
	mu           sync.Mutex
	nextID       uint64
	pending      int
	changed      chan struct{}
	tasks        []resourceTaskSnapshot
	page         *Page
	navigationID uint64
}

type resourceTaskTrackerContextKey struct{}

func (t *resourceTaskTracker) start(request ResourceRequest) func(error) {
	finish := t.startWithResponse(request)
	return func(err error) { finish(nil, 0, nil, err) }
}

// startWithResponse records transport metadata alongside the terminal task state.
// The response is read-only here; only scalar metadata and a copied URL are retained.
func (t *resourceTaskTracker) startWithResponse(request ResourceRequest) func(*ResourceResponse, int, error, error) {
	if t == nil {
		return func(*ResourceResponse, int, error, error) {}
	}
	t.mu.Lock()
	if t.changed == nil {
		t.changed = make(chan struct{})
	}
	t.nextID++
	id := t.nextID
	t.pending++
	started := resourceTaskSnapshot{ID: id, Request: cloneResourceRequest(request), State: resourceTaskPending, ProcessingState: "not_started"}
	t.tasks = append(t.tasks, started)
	page, navigationID := t.page, t.navigationID
	t.mu.Unlock()
	if page != nil {
		page.dispatchResourceTaskEvent(ResourceTaskEvent{Type: ResourceTaskEventStarted, Task: resourceTaskSnapshotForPublic(navigationID, started)})
	}
	var once sync.Once
	return func(response *ResourceResponse, processorsRun int, processingErr error, err error) {
		once.Do(func() {
			t.mu.Lock()
			var terminal resourceTaskSnapshot
			for i := range t.tasks {
				if t.tasks[i].ID != id {
					continue
				}
				if response != nil {
					t.tasks[i].FinalURL = cloneURL(response.FinalURL)
					t.tasks[i].StatusCode = response.StatusCode
					t.tasks[i].ContentType = response.Header.Get("Content-Type")
					t.tasks[i].BytesReceived = int64(len(response.Body))
					t.tasks[i].ProcessorsRun = processorsRun
					if processingErr != nil {
						t.tasks[i].ProcessingErr = redactResourceFetchError(processingErr).Error()
					}
					switch {
					case processingErr == nil:
						t.tasks[i].ProcessingState = "completed"
					case errors.Is(processingErr, context.Canceled), errors.Is(processingErr, context.DeadlineExceeded):
						t.tasks[i].ProcessingState = "canceled"
					default:
						t.tasks[i].ProcessingState = "failed"
					}
				}
				switch {
				case err == nil:
					t.tasks[i].State = resourceTaskCompleted
				case errors.Is(err, context.Canceled), errors.Is(err, context.DeadlineExceeded):
					t.tasks[i].State = resourceTaskCanceled
					t.tasks[i].Err = redactResourceFetchError(err).Error()
				default:
					t.tasks[i].State = resourceTaskFailed
					t.tasks[i].Err = redactResourceFetchError(err).Error()
				}
				terminal = t.tasks[i]
				break
			}
			if t.pending > 0 {
				t.pending--
			}
			close(t.changed)
			t.changed = make(chan struct{})
			t.mu.Unlock()
			if page != nil {
				eventType := ResourceTaskEventCompleted
				if terminal.State == resourceTaskCanceled {
					eventType = ResourceTaskEventCanceled
				} else if terminal.State == resourceTaskFailed {
					eventType = ResourceTaskEventFailed
				}
				page.dispatchResourceTaskEvent(ResourceTaskEvent{Type: eventType, Task: resourceTaskSnapshotForPublic(navigationID, terminal)})
			}
		})
	}
}

func (t *resourceTaskTracker) waitIdle(ctx context.Context) error {
	if ctx == nil {
		return errors.New("goheadless: resource task wait context must not be nil")
	}
	if t == nil {
		return ctx.Err()
	}
	for {
		t.mu.Lock()
		if t.pending == 0 {
			t.mu.Unlock()
			return ctx.Err()
		}
		if t.changed == nil {
			t.changed = make(chan struct{})
		}
		changed := t.changed
		t.mu.Unlock()
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-changed:
		}
	}
}

func (t *resourceTaskTracker) snapshot() []resourceTaskSnapshot {
	if t == nil {
		return nil
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	result := make([]resourceTaskSnapshot, len(t.tasks))
	copy(result, t.tasks)
	for i := range result {
		result[i].Request = cloneResourceRequest(result[i].Request)
		result[i].FinalURL = cloneURL(result[i].FinalURL)
	}
	return result
}

func resourceTaskTrackerFromContext(ctx context.Context) *resourceTaskTracker {
	if ctx == nil {
		return nil
	}
	tracker, _ := ctx.Value(resourceTaskTrackerContextKey{}).(*resourceTaskTracker)
	return tracker
}

type navigationCandidate struct {
	resourceTasks    *resourceTaskTracker
	observerFrame    *Frame
	observerSequence uint64
	sequence         uint64
	ctx              context.Context
	cancel           context.CancelFunc
	progress         navigationProgress
	document         *Document
	finalURL         *url.URL
	resources        ResourceDiscovery
	budget           *ResourceBudget
	loadedResources  []*ResourceResponse
	resourceErrors   []error
	moduleResources  map[string]struct{}
	stylesheets      []*StylesheetModel
	fonts            []sfntFontRegistration
	scripts          []ScriptExecution
	runtimeOwner     *pageRuntimeOwner
}

func newNavigationCandidate(parent context.Context, sequence uint64) (*navigationCandidate, error) {
	if parent == nil {
		return nil, errors.New("goheadless: navigation context must not be nil")
	}
	tracker := &resourceTaskTracker{}
	ctx, cancel := context.WithCancel(context.WithValue(parent, resourceTaskTrackerContextKey{}, tracker))
	return &navigationCandidate{sequence: sequence, ctx: ctx, cancel: cancel, budget: NewResourceBudget(32 << 20), resourceTasks: tracker}, nil
}

func (c *navigationCandidate) waitForResourceTasks(ctx context.Context) error {
	if c == nil || c.resourceTasks == nil {
		if ctx == nil {
			return errors.New("goheadless: resource task wait context must not be nil")
		}
		return ctx.Err()
	}
	return c.resourceTasks.waitIdle(ctx)
}

func (c *navigationCandidate) close() {
	if c == nil {
		return
	}
	if c.cancel != nil {
		c.cancel()
	}
	if c.progress.current() != NavigationPhaseCommitted {
		closeResourceResponses(c.loadedResources)
		c.loadedResources = nil
		if c.runtimeOwner != nil {
			c.runtimeOwner.close()
			c.runtimeOwner = nil
		}
	}
}
