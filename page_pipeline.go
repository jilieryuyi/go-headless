package goheadless

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"

	xhtml "golang.org/x/net/html"
)


const (
	defaultMaxDocumentBytes int64 = 16 << 20
	defaultMaxResourceBytes int64 = 8 << 20
	defaultMaxNavigationBytes int64 = 32 << 20
)

// pagePipeline groups the page-owned extension points and shared resource
// limits. Concrete CSS/JS adapters can be installed without changing Navigate.
type pagePipeline struct {
	fetcher ResourceFetcher
	stylesheetProcessor StylesheetProcessor
	scriptExecutor ScriptExecutor
	maxDocumentBytes int64
	maxResourceBytes int64
	maxNavigationBytes int64
}

func newPagePipeline(client *http.Client, userAgent string) pagePipeline {
	return pagePipeline{
		fetcher: &HTTPResourceLoader{Client: client, UserAgent: userAgent},
		stylesheetProcessor: cssStylesheetProcessor{},
		scriptExecutor: gojaScriptExecutor{},
		maxDocumentBytes: defaultMaxDocumentBytes,
		maxResourceBytes: defaultMaxResourceBytes,
		maxNavigationBytes: defaultMaxNavigationBytes,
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
	NavigationPhasePreparingScripts
	NavigationPhaseComputingStyles
	NavigationPhaseReadyToCommit
	NavigationPhaseCommitted
	NavigationPhaseFailed
)

func (p NavigationPhase) String() string {
	switch p {
	case NavigationPhaseCreated: return "created"
	case NavigationPhaseFetchingDocument: return "fetching-document"
	case NavigationPhaseParsingDocument: return "parsing-document"
	case NavigationPhaseDiscoveringResources: return "discovering-resources"
	case NavigationPhaseLoadingResources: return "loading-resources"
	case NavigationPhasePreparingScripts: return "preparing-scripts"
	case NavigationPhaseComputingStyles: return "computing-styles"
	case NavigationPhaseReadyToCommit: return "ready-to-commit"
	case NavigationPhaseCommitted: return "committed"
	case NavigationPhaseFailed: return "failed"
	default: return "unknown"
	}
}

type navigationProgress struct {
	mu sync.Mutex
	phase NavigationPhase
}

func (p *navigationProgress) advance(next NavigationPhase) error {
	if p == nil { return errors.New("goheadless: nil navigation progress") }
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
	if p == nil { return NavigationPhaseFailed }
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.phase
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
)

func (k ResourceKind) String() string {
	switch k {
	case ResourceKindDocument: return "document"
	case ResourceKindStylesheet: return "stylesheet"
	case ResourceKindClassicScript: return "classic-script"
	case ResourceKindModuleScript: return "module-script"
	case ResourceKindImage: return "image"
	case ResourceKindFont: return "font"
	case ResourceKindMedia: return "media"
	default: return "unknown"
	}
}

// ResourceRequest describes a discovered resource before any network I/O.
type ResourceRequest struct {
	URL *url.URL
	Kind ResourceKind
	Initiator string
	Order int
	Method string
	Header http.Header
	node *xhtml.Node
}

// ResourceResponse is an immutable-by-convention snapshot returned by a loader.
// Body is owned by the response and must not be modified by consumers.
type ResourceResponse struct {
	Request ResourceRequest
	FinalURL *url.URL
	StatusCode int
	Header http.Header
	Body []byte
	Response *http.Response
}

// ResourceFetcher is the single network boundary for document and subresource
// loading. Implementations must honor cancellation and enforce both limits.
type ResourceFetcher interface {
	Fetch(context.Context, ResourceRequest, int64, *ResourceBudget) (*ResourceResponse, error)
}

// ResourceBudget accounts for aggregate bytes across one navigation. It is
// safe for concurrent fetches; a failed read does not refund consumed bytes.
type ResourceBudget struct {
	mu sync.Mutex
	max int64
	used int64
}

func NewResourceBudget(maxBytes int64) *ResourceBudget {
	return &ResourceBudget{max: maxBytes}
}

func (b *ResourceBudget) Used() int64 {
	if b == nil { return 0 }
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.used
}

// Reserve atomically accounts for bytes consumed by a resource fetch. Custom
// ResourceFetcher implementations must call Reserve before retaining each chunk.
func (b *ResourceBudget) Reserve(n int64) bool {
	if b == nil { return true }
	b.mu.Lock()
	defer b.mu.Unlock()
	if n < 0 || (b.max > 0 && n > b.max-b.used) { return false }
	b.used += n
	return true
}

// HTTPResourceLoader is the shared bounded HTTP implementation used by page
// navigation and intended for all discovered subresource kinds.
type HTTPResourceLoader struct {
	Client *http.Client
	UserAgent string
}

func (l *HTTPResourceLoader) Fetch(ctx context.Context, resource ResourceRequest, maxBytes int64, budget *ResourceBudget) (*ResourceResponse, error) {
	if l == nil || l.Client == nil { return nil, errors.New("goheadless: resource loader is not initialized") }
	if ctx == nil { return nil, errors.New("goheadless: resource context must not be nil") }
	if resource.URL == nil || (resource.URL.Scheme != "http" && resource.URL.Scheme != "https") || resource.URL.Host == "" {
		return nil, errors.New("goheadless: resource URL must be absolute HTTP(S)")
	}
	if maxBytes <= 0 { return nil, errors.New("goheadless: resource byte limit must be positive") }
	method := resource.Method
	if method == "" { method = http.MethodGet }
	req, err := http.NewRequestWithContext(ctx, method, resource.URL.String(), nil)
	if err != nil { return nil, fmt.Errorf("goheadless: create %s request: %w", resource.Kind, err) }
	for key, values := range resource.Header {
		for _, value := range values { req.Header.Add(key, value) }
	}
	if l.UserAgent != "" && req.Header.Get("User-Agent") == "" { req.Header.Set("User-Agent", l.UserAgent) }
	resp, err := l.Client.Do(req)
	if err != nil { return nil, fmt.Errorf("goheadless: fetch %s %s: %w", resource.Kind, resource.URL.Redacted(), err) }
	defer resp.Body.Close()
	if resp.Request != nil && resp.Request.URL != nil { req.URL = resp.Request.URL }

	body := make([]byte, 0, 32*1024)
	buffer := make([]byte, 32*1024)
	for {
		if err := ctx.Err(); err != nil { return nil, err }
		n, readErr := resp.Body.Read(buffer)
		if n > 0 {
			if int64(len(body))+int64(n) > maxBytes { return nil, fmt.Errorf("goheadless: %s exceeds %d byte resource limit", resource.Kind, maxBytes) }
			if !budget.Reserve(int64(n)) { return nil, errors.New("goheadless: navigation resource byte budget exceeded") }
			body = append(body, buffer[:n]...)
		}
		if readErr == io.EOF { break }
		if readErr != nil { return nil, fmt.Errorf("goheadless: read %s response: %w", resource.Kind, readErr) }
		if n == 0 { return nil, io.ErrNoProgress }
	}
	finalURL := req.URL
	if resp.Request != nil && resp.Request.URL != nil { finalURL = resp.Request.URL }
	responseSnapshot := new(http.Response)
	*responseSnapshot = *resp
	responseSnapshot.Header = resp.Header.Clone()
	responseSnapshot.Trailer = resp.Trailer.Clone()
	responseSnapshot.TransferEncoding = append([]string(nil), resp.TransferEncoding...)
	responseSnapshot.Request = &http.Request{Method: req.Method, URL: cloneURL(finalURL), Header: req.Header.Clone()}
	responseSnapshot.Body = io.NopCloser(strings.NewReader(string(body)))
	return &ResourceResponse{
		Request: resource, FinalURL: cloneURL(finalURL), StatusCode: resp.StatusCode,
		Header: resp.Header.Clone(), Body: body, Response: responseSnapshot,
	}, nil
}

func cloneURL(source *url.URL) *url.URL {
	if source == nil { return nil }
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
	SourceURL *url.URL
	InlineSource string
	Kind ScriptKind
	Scheduling ScriptScheduling
	Order int
	External bool
}

type ScriptExecution struct {
	Record ScriptRecord
	Source string
	Document *Document
	BaseURL *url.URL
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
	if f == nil { return errors.New("goheadless: script executor is not configured") }
	return f(ctx, execution)
}

// CSSImport describes a top-level CSS @import discovered by the local parser.
type CSSImport struct {
	URL string
	Media string
}

// StylesheetModel is the parsed CSS payload attached to a candidate document.
type StylesheetModel struct {
	Href *url.URL
	Source string
	Order int
	Inline bool
	Imports []CSSImport
}

// StylesheetProcessor must be a pure parsing boundary; implementations do no I/O.
type StylesheetProcessor interface {
	ParseStylesheet(context.Context, string, *url.URL) (*StylesheetModel, error)
}

type ResourceDiscovery struct {
	Resources []ResourceRequest
	Scripts []ScriptRecord
}

// stylesheetMediaApplies evaluates the media-type subset supported before
// viewport feature queries are implemented. It understands media lists and
// the "only"/"not" modifiers, but deliberately does not guess feature queries.
func stylesheetMediaApplies(raw string) bool {
	raw = strings.ToLower(strings.TrimSpace(raw))
	if raw == "" { return true }
	for _, clause := range strings.Split(raw, ",") {
		fields := strings.Fields(strings.TrimSpace(clause))
		if len(fields) == 0 { continue }
		negated := false
		if fields[0] == "only" {
			fields = fields[1:]
		} else if fields[0] == "not" {
			negated = true
			fields = fields[1:]
		}
		// Exactly one media-type token is supported. A trailing "and ..."
		// denotes a feature query and remains inactive until viewport support.
		if len(fields) != 1 { continue }
		mediaType := fields[0]
		matches := mediaType == "all" || mediaType == "screen"
		if negated { matches = !matches }
		if matches { return true }
	}
	return false
}

// DiscoverResources performs a document-order walk. It does not fetch, parse,
// execute, or mutate the DOM. Unsupported script types remain explicit records.
func (d *Document) DiscoverResources(baseURL *url.URL) ResourceDiscovery {
	result := ResourceDiscovery{}
	if d == nil || d.root == nil || baseURL == nil { return result }
	order := 0
	var walk func(*xhtml.Node)
	walk = func(node *xhtml.Node) {
		if node == nil { return }
		if node.Type == xhtml.ElementNode {
			tag := strings.ToLower(node.Data)
			switch tag {
			case "link":
				if hasSpaceSeparatedToken(attributeValue(node, "rel"), "stylesheet") &&
					!hasSpaceSeparatedToken(attributeValue(node, "rel"), "alternate") &&
					!hasAttribute(node, "disabled") &&
					stylesheetMediaApplies(attributeValue(node, "media")) {
					if raw := strings.TrimSpace(attributeValue(node, "href")); raw != "" {
						if resolved := resolveResourceURL(baseURL, raw); resolved != nil {
							result.Resources = append(result.Resources, ResourceRequest{URL: resolved, Kind: ResourceKindStylesheet, Initiator: "link", Order: order, node: node})
							order++
						}
					}
				}
			case "script":
				record := ScriptRecord{Kind: ScriptKindClassic, Scheduling: ScriptSchedulingParserBlocking, Order: order}
				scriptType := strings.ToLower(strings.TrimSpace(attributeValue(node, "type")))
				if semicolon := strings.IndexByte(scriptType, ';'); semicolon >= 0 { scriptType = strings.TrimSpace(scriptType[:semicolon]) }
				if scriptType == "module" { record.Kind = ScriptKindModule
				} else if scriptType != "" && scriptType != "text/javascript" && scriptType != "application/javascript" && scriptType != "application/ecmascript" && scriptType != "text/ecmascript" {
					record.Kind = ScriptKindUnsupported
				}
				if hasAttribute(node, "async") { record.Scheduling = ScriptSchedulingAsync
				} else if hasAttribute(node, "defer") { record.Scheduling = ScriptSchedulingDefer }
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
						if child.Type == xhtml.TextNode { source.WriteString(child.Data) }
					}
					record.InlineSource = source.String()
				}
				result.Scripts = append(result.Scripts, record)
				order++
			case "img":
				if raw := strings.TrimSpace(attributeValue(node, "src")); raw != "" {
					if resolved := resolveResourceURL(baseURL, raw); resolved != nil {
						result.Resources = append(result.Resources, ResourceRequest{URL: resolved, Kind: ResourceKindImage, Initiator: "img", Order: order})
						order++
					}
				}
			}
		}
		for child := node.FirstChild; child != nil; child = child.NextSibling { walk(child) }
	}
	walk(d.root)
	return result
}

func attributeValue(node *xhtml.Node, name string) string {
	for _, attr := range node.Attr {
		if strings.EqualFold(attr.Key, name) { return attr.Val }
	}
	return ""
}

func hasAttribute(node *xhtml.Node, name string) bool {
	for _, attr := range node.Attr {
		if strings.EqualFold(attr.Key, name) { return true }
	}
	return false
}

func hasSpaceSeparatedToken(value, token string) bool {
	for _, part := range strings.Fields(strings.ToLower(value)) {
		if part == token { return true }
	}
	return false
}

func resolveResourceURL(base *url.URL, raw string) *url.URL {
	reference, err := url.Parse(raw)
	if err != nil { return nil }
	resolved := base.ResolveReference(reference)
	if (resolved.Scheme != "http" && resolved.Scheme != "https") || resolved.Host == "" { return nil }
	return resolved
}

// navigationCandidate owns all state that is not yet visible through Page.
type navigationCandidate struct {
	sequence uint64
	ctx context.Context
	cancel context.CancelFunc
	progress navigationProgress
	document *Document
	finalURL *url.URL
	resources ResourceDiscovery
	budget *ResourceBudget
	loadedResources []*ResourceResponse
	resourceErrors []error
	stylesheets []*StylesheetModel
	scripts []ScriptExecution
}

func newNavigationCandidate(parent context.Context, sequence uint64) (*navigationCandidate, error) {
	if parent == nil { return nil, errors.New("goheadless: navigation context must not be nil") }
	ctx, cancel := context.WithCancel(parent)
	return &navigationCandidate{sequence: sequence, ctx: ctx, cancel: cancel, budget: NewResourceBudget(32 << 20)}, nil
}

func (c *navigationCandidate) close() {
	if c != nil && c.cancel != nil { c.cancel() }
}
