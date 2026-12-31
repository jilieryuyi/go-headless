package goheadless

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/http/cookiejar"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

const defaultUserAgent = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36"

// DefaultViewportWidth and DefaultViewportHeight define the default 2K (QHD) viewport.
const (
	DefaultViewportWidth  = 2560
	DefaultViewportHeight = 1440
	DefaultJPEGQuality    = 90
)

// OutputFormat identifies the encoded image format used by page rendering.
type OutputFormat string

const (
	// FormatJPEG is the default output format.
	FormatJPEG OutputFormat = "jpeg"
	// FormatPNG selects lossless PNG output.
	FormatPNG OutputFormat = "png"
)

// RenderConfig contains deterministic viewport and image-output settings.
type RenderConfig struct {
	ViewportWidth  int
	ViewportHeight int
	OutputFormat   OutputFormat
	JPEGQuality    int
}

// Browser owns shared browser services and rendering defaults.
// Pages created by a Browser inherit an independent copy of this configuration.
type Browser struct {
	client                           *http.Client
	userAgent                        string
	renderConfig                     RenderConfig
	unhandledPromiseRejectionHandler func(reason any)
	headers                          http.Header
	mu                               sync.Mutex
	pages                            map[*Page]struct{}
	contexts                         map[*BrowserContext]struct{}
	defaultContext                   *BrowserContext
	closed                           bool
	closeDone                        chan struct{}
	activeLifecycleCallbacks         atomic.Int32
}

// Option configures a Browser.
type Option func(*browserConfig) error

type browserConfig struct {
	client                           *http.Client
	userAgent                        string
	renderConfig                     RenderConfig
	unhandledPromiseRejectionHandler func(reason any)
	headers                          http.Header
}

// WithUnhandledPromiseRejectionHandler registers a host callback for unhandled
// Promise rejections. The callback runs only when the page's unhandledrejection
// event was not canceled with preventDefault. The reason is the original
// JavaScript rejection value exported to Go. No callback is installed by default.
func WithUnhandledPromiseRejectionHandler(handler func(reason any)) Option {
	return func(cfg *browserConfig) error {
		if handler == nil {
			return errors.New("goheadless: unhandled Promise rejection handler must not be nil")
		}
		cfg.unhandledPromiseRejectionHandler = handler
		return nil
	}
}

// WithHTTPClient replaces the default HTTP client.
// The caller retains responsibility for the supplied client's transport and lifecycle.
func WithHTTPClient(client *http.Client) Option {
	return func(cfg *browserConfig) error {
		if client == nil {
			return errors.New("goheadless: HTTP client must not be nil")
		}
		cfg.client = client
		return nil
	}
}

// isValidHTTPHeaderName reports whether name is an RFC 9110 field-name token.
func isValidHTTPHeaderName(name string) bool {
	if name == "" {
		return false
	}
	for i := 0; i < len(name); i++ {
		c := name[i]
		if (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') {
			continue
		}
		switch c {
		case '!', '#', '
// Header names are case-insensitive. These values override built-in browser
// defaults and are themselves overridden by resource-specific request headers.
// The input map is copied; later caller mutations do not affect the Browser.
func WithHeaders(headers map[string]string) Option {
	return func(cfg *browserConfig) error {
		cloned := make(http.Header, len(headers))
		for name, value := range headers {
			canonicalName := http.CanonicalHeaderKey(name)
			if !isValidHTTPHeaderName(name) {
				return fmt.Errorf("goheadless: invalid HTTP header name %q", name)
			}
			if strings.ContainsAny(value, "\r\n\x00") {
				return fmt.Errorf("goheadless: invalid value for HTTP header %q", name)
			}
			cloned.Set(canonicalName, value)
		}
		cfg.headers = cloned
		return nil
	}
}

// WithUserAgent sets the User-Agent header sent during navigation.
func WithUserAgent(userAgent string) Option {
	return func(cfg *browserConfig) error {
		if userAgent == "" {
			return errors.New("goheadless: user agent must not be empty")
		}
		cfg.userAgent = userAgent
		return nil
	}
}

// WithViewport sets the CSS viewport dimensions in pixels.
// The default is 2560x1440 (2K/QHD). Invalid dimensions are rejected.
func WithViewport(width, height int) Option {
	return func(cfg *browserConfig) error {
		if width <= 0 || height <= 0 {
			return errors.New("goheadless: viewport dimensions must be positive")
		}
		const maxViewportPixels = 64 * 1024 * 1024
		if int64(width) > maxViewportPixels/int64(height) {
			return errors.New("goheadless: viewport exceeds the maximum pixel budget")
		}
		cfg.renderConfig.ViewportWidth = width
		cfg.renderConfig.ViewportHeight = height
		return nil
	}
}

// WithOutputFormat selects the default image encoding for page rendering.
// Supported formats are FormatJPEG and FormatPNG. JPEG is the default.
func WithOutputFormat(format OutputFormat) Option {
	return func(cfg *browserConfig) error {
		if format != FormatJPEG && format != FormatPNG {
			return errors.New("goheadless: unsupported output format")
		}
		cfg.renderConfig.OutputFormat = format
		return nil
	}
}

// WithJPEGQuality sets JPEG encoder quality from 1 (lowest) to 100 (highest).
// It has no effect when the output format is PNG.
func WithJPEGQuality(quality int) Option {
	return func(cfg *browserConfig) error {
		if quality < 1 || quality > 100 {
			return errors.New("goheadless: JPEG quality must be between 1 and 100")
		}
		cfg.renderConfig.JPEGQuality = quality
		return nil
	}
}

// New creates a Browser. The default client has a finite timeout and uses
// Go's standard HTTP transport, which is compatible with CGO_ENABLED=0.
func New(options ...Option) (*Browser, error) {
	cfg := browserConfig{
		userAgent: defaultUserAgent,
		renderConfig: RenderConfig{
			ViewportWidth: DefaultViewportWidth, ViewportHeight: DefaultViewportHeight,
			OutputFormat: FormatJPEG, JPEGQuality: DefaultJPEGQuality,
		},
		client: &http.Client{
			Timeout: 30 * time.Second,
			Transport: &http.Transport{
				Proxy: http.ProxyFromEnvironment,
				DialContext: (&net.Dialer{
					Timeout: 10 * time.Second, KeepAlive: 30 * time.Second,
				}).DialContext,
				ForceAttemptHTTP2: true, MaxIdleConns: 100,
				IdleConnTimeout: 90 * time.Second, TLSHandshakeTimeout: 10 * time.Second,
				ExpectContinueTimeout: time.Second,
			},
		},
	}

	for _, option := range options {
		if option == nil {
			return nil, errors.New("goheadless: option must not be nil")
		}
		if err := option(&cfg); err != nil {
			return nil, err
		}
	}

	b := &Browser{
		client: cfg.client, userAgent: cfg.userAgent, renderConfig: cfg.renderConfig,
		unhandledPromiseRejectionHandler: cfg.unhandledPromiseRejectionHandler,
		headers:                          cfg.headers.Clone(),
		pages:                            make(map[*Page]struct{}), contexts: make(map[*BrowserContext]struct{}),
		closeDone: make(chan struct{}),
	}
	defaultContext, err := newBrowserContext(b)
	if err != nil {
		return nil, err
	}
	b.defaultContext = defaultContext
	b.contexts[defaultContext] = struct{}{}
	return b, nil
}

// Done returns a stable channel that is closed when Browser.Close completes
// its own shutdown work. It is available before Close is called, so callers
// can safely wait even when a repeated or reentrant Close returns immediately.
// Browser.Close does not wait for a BrowserContext whose Close was already in
// progress independently; that context publishes its own completion via Done.
func (b *Browser) Done() <-chan struct{} {
	if b == nil {
		return nil
	}
	b.mu.Lock()
	done := b.closeDone
	b.mu.Unlock()
	return done
}

// NewPage creates a page in the browser's default context.
// Use NewContext when pages need an independently closable lifecycle group.
func (b *Browser) NewPage() (*Page, error) {
	if b == nil {
		return nil, errors.New("goheadless: browser is not initialized")
	}
	b.mu.Lock()
	ctx := b.defaultContext
	b.mu.Unlock()
	if ctx == nil {
		return nil, errors.New("goheadless: browser is not initialized")
	}
	return ctx.NewPage()
}

// publishAfterPageDone delays an owner's completion signal until every
// Page has published its terminal lifecycle event. Page.Close may return while
// an existing lifecycle dispatcher is still draining queued terminal events;
// waiting asynchronously keeps reentrant Close calls from blocking that
// dispatcher while preserving Done as the owner's completion barrier.
func publishAfterPageDone(pages []*Page, publish func()) {
	for _, page := range pages {
		if page == nil {
			continue
		}
		select {
		case <-page.Done():
		default:
			go func() {
				for _, pending := range pages {
					if pending != nil {
						<-pending.Done()
					}
				}
				publish()
			}()
			return
		}
	}
	publish()
}

// BrowserContext owns a group of pages with a shared lifecycle boundary.
// Context-local cookies, storage, permissions, and network policy are added
// by later browser-framework stages; this initial contract owns page creation
// and deterministic context shutdown.
type BrowserContext struct {
	browser      *Browser
	client       *http.Client
	cookieJar    http.CookieJar
	localStorage map[string]*Storage
	mu           sync.Mutex
	pages        map[*Page]struct{}
	closed       bool
	closeDone    chan struct{}
	activeLifecycleCallbacks atomic.Int32
}

// newBrowserContext creates an isolated HTTP cookie jar while reusing the
// browser's configured transport, timeout, redirect policy, and other client
// settings. The caller must hold no context lock.
func newBrowserContext(browser *Browser) (*BrowserContext, error) {
	if browser == nil || browser.client == nil {
		return nil, errors.New("goheadless: browser is not initialized")
	}
	jar, err := cookiejar.New(nil)
	if err != nil {
		return nil, fmt.Errorf("goheadless: create browser context cookie jar: %w", err)
	}
	client := *browser.client
	client.Jar = jar
	return &BrowserContext{
		browser:      browser,
		client:       &client,
		cookieJar:    jar,
		closeDone:    make(chan struct{}),
		localStorage: make(map[string]*Storage),
		pages:        make(map[*Page]struct{}),
	}, nil
}

// CookieJar returns the standard-library cookie jar owned by this context.
// Pages in the same context share it; other contexts receive independent jars.
// The returned jar remains a standalone object if the context is later closed.
func (c *BrowserContext) CookieJar() http.CookieJar {
	if c == nil {
		return nil
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.cookieJar
}

// Done returns a stable channel that is closed when the context has closed all
// of its Pages and completed removal from the owning Browser registry.
func (c *BrowserContext) Done() <-chan struct{} {
	if c == nil {
		return nil
	}
	c.mu.Lock()
	done := c.closeDone
	c.mu.Unlock()
	return done
}

// NewContext creates an independently closable browsing context.
func (b *Browser) NewContext() (*BrowserContext, error) {
	if b == nil || b.client == nil {
		return nil, errors.New("goheadless: browser is not initialized")
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.closed {
		return nil, errors.New("goheadless: browser is closed")
	}
	ctx, err := newBrowserContext(b)
	if err != nil {
		return nil, err
	}
	if b.contexts == nil {
		b.contexts = make(map[*BrowserContext]struct{})
	}
	b.contexts[ctx] = struct{}{}
	return ctx, nil
}

// NewPage creates a page owned by this context.
func (c *BrowserContext) NewPage() (*Page, error) {
	if c == nil || c.browser == nil {
		return nil, errors.New("goheadless: browser context is not initialized")
	}
	b := c.browser
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.closed {
		return nil, errors.New("goheadless: browser is closed")
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed {
		return nil, errors.New("goheadless: browser context is closed")
	}
	doc := newDocument()
	lifetimeCtx, cancelLifetime := context.WithCancel(context.Background())
	page := &Page{
		browser:                          b,
		browserContext:                   c,
		client:                           c.client,
		sessionStorage:                   NewStorage(),
		userAgent:                        b.userAgent,
		renderConfig:                     b.renderConfig,
		document:                         doc,
		unhandledPromiseRejectionHandler: b.unhandledPromiseRejectionHandler,
		pipeline:                         newPagePipeline(c.client, b.userAgent),
		closeDone:                        make(chan struct{}),
		lifetimeCtx:                      lifetimeCtx,
		cancelLifetime:                   cancelLifetime,
	}
	if loader, ok := page.pipeline.fetcher.(*HTTPResourceLoader); ok {
		loader.Headers = b.headers.Clone()
	}
	page.pipeline.fetcher = &pageNetworkHookFetcher{page: page, next: page.pipeline.fetcher}
	doc.onChange = func() { page.notifyChange(doc) }
	if b.pages == nil {
		b.pages = make(map[*Page]struct{})
	}
	b.pages[page] = struct{}{}
	if c.pages == nil {
		c.pages = make(map[*Page]struct{})
	}
	c.pages[page] = struct{}{}
	return page, nil
}

// hasActiveLifecycleCallbacks reports whether an observer owned by this
// context is currently executing. It is a reentrancy guard, not a completion
// signal; callers that need teardown completion must wait on Done.
func (c *BrowserContext) hasActiveLifecycleCallbacks() bool {
	return c != nil && c.activeLifecycleCallbacks.Load() > 0
}

// Close closes every page owned by the context. The first caller performs
// teardown; repeated or reentrant calls return immediately. Use Done to wait
// until the owning teardown has closed all pages and removed the context.
func (c *BrowserContext) Close() error {
	if c == nil {
		return nil
	}
	c.mu.Lock()
	if c.closed {
		done := c.closeDone
		c.mu.Unlock()
		if c.hasActiveLifecycleCallbacks() {
			return nil
		}
		if done != nil {
			<-done
		}
		return nil
	}
	c.closed = true
	closeDone := c.closeDone
	pages := make([]*Page, 0, len(c.pages))
	for p := range c.pages {
		pages = append(pages, p)
	}
	c.pages = nil
	c.client = nil
	c.cookieJar = nil
	c.localStorage = nil
	c.mu.Unlock()
	for _, p := range pages {
		_ = p.Close()
	}
	publishAfterPageDone(pages, func() {
		if c.browser != nil {
			c.browser.mu.Lock()
			delete(c.browser.contexts, c)
			c.browser.mu.Unlock()
		}
		close(closeDone)
	})
	return nil
}

// PageCount returns the number of pages currently owned by the context.
func (c *BrowserContext) PageCount() int {
	if c == nil {
		return 0
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.pages)
}

// hasActiveLifecycleCallbacks reports whether an observer owned by this
// browser is currently executing. It is a reentrancy guard, not a completion
// signal; callers that need teardown completion must wait on Done.
func (b *Browser) hasActiveLifecycleCallbacks() bool {
	return b != nil && b.activeLifecycleCallbacks.Load() > 0
}

// Close shuts down all pages and releases idle connections owned by the browser's HTTP transport.
// It is safe to call Close more than once.
func (b *Browser) Close() error {
	if b == nil || b.client == nil {
		return nil
	}
	b.mu.Lock()
	if b.closed {
		done := b.closeDone
		b.mu.Unlock()
		if b.hasActiveLifecycleCallbacks() {
			return nil
		}
		if done != nil {
			<-done
		}
		return nil
	}
	b.closed = true
	closeDone := b.closeDone
	pages := make([]*Page, 0, len(b.pages))
	for page := range b.pages {
		pages = append(pages, page)
	}
	b.pages = nil
	var contextCloseDoneToPublish []chan struct{}
	for ctx := range b.contexts {
		ctx.mu.Lock()
		if !ctx.closed {
			ctx.closed = true
			contextCloseDoneToPublish = append(contextCloseDoneToPublish, ctx.closeDone)
		}
		// A context that was already closing owns its own teardown. In
		// particular, it may be waiting for a Page lifecycle observer that
		// re-enters Browser.Close; joining that context here would deadlock the
		// observer against the outer context close. Only publish completion for
		// contexts whose shutdown this Browser.Close call claimed.
		ctx.pages = nil
		ctx.client = nil
		ctx.cookieJar = nil
		ctx.localStorage = nil
		ctx.mu.Unlock()
	}
	b.contexts = nil
	b.mu.Unlock()

	for _, page := range pages {
		_ = page.Close()
	}
	if transport, ok := b.client.Transport.(*http.Transport); ok {
		transport.CloseIdleConnections()
	}
	publishAfterPageDone(pages, func() {
		for _, contextDone := range contextCloseDoneToPublish {
			close(contextDone)
		}
		close(closeDone)
	})
	return nil
}
, '%', '&', '\'', '*', '+', '-', '.', '^', '_', '`', '|', '~':
			continue
		default:
			return false
		}
	}
	return true
}

// WithHeaders adds default HTTP headers to every document and subresource request.
// Header names are case-insensitive. These values override built-in browser
// defaults and are themselves overridden by resource-specific request headers.
// The input map is copied; later caller mutations do not affect the Browser.
func WithHeaders(headers map[string]string) Option {
	return func(cfg *browserConfig) error {
		cloned := make(http.Header, len(headers))
		for name, value := range headers {
			canonicalName := http.CanonicalHeaderKey(name)
			if !isValidHTTPHeaderName(name) {
				return fmt.Errorf("goheadless: invalid HTTP header name %q", name)
			}
			if strings.ContainsAny(value, "\r\n\x00") {
				return fmt.Errorf("goheadless: invalid value for HTTP header %q", name)
			}
			cloned.Set(canonicalName, value)
		}
		cfg.headers = cloned
		return nil
	}
}

// WithUserAgent sets the User-Agent header sent during navigation.
func WithUserAgent(userAgent string) Option {
	return func(cfg *browserConfig) error {
		if userAgent == "" {
			return errors.New("goheadless: user agent must not be empty")
		}
		cfg.userAgent = userAgent
		return nil
	}
}

// WithViewport sets the CSS viewport dimensions in pixels.
// The default is 2560x1440 (2K/QHD). Invalid dimensions are rejected.
func WithViewport(width, height int) Option {
	return func(cfg *browserConfig) error {
		if width <= 0 || height <= 0 {
			return errors.New("goheadless: viewport dimensions must be positive")
		}
		const maxViewportPixels = 64 * 1024 * 1024
		if int64(width) > maxViewportPixels/int64(height) {
			return errors.New("goheadless: viewport exceeds the maximum pixel budget")
		}
		cfg.renderConfig.ViewportWidth = width
		cfg.renderConfig.ViewportHeight = height
		return nil
	}
}

// WithOutputFormat selects the default image encoding for page rendering.
// Supported formats are FormatJPEG and FormatPNG. JPEG is the default.
func WithOutputFormat(format OutputFormat) Option {
	return func(cfg *browserConfig) error {
		if format != FormatJPEG && format != FormatPNG {
			return errors.New("goheadless: unsupported output format")
		}
		cfg.renderConfig.OutputFormat = format
		return nil
	}
}

// WithJPEGQuality sets JPEG encoder quality from 1 (lowest) to 100 (highest).
// It has no effect when the output format is PNG.
func WithJPEGQuality(quality int) Option {
	return func(cfg *browserConfig) error {
		if quality < 1 || quality > 100 {
			return errors.New("goheadless: JPEG quality must be between 1 and 100")
		}
		cfg.renderConfig.JPEGQuality = quality
		return nil
	}
}

// New creates a Browser. The default client has a finite timeout and uses
// Go's standard HTTP transport, which is compatible with CGO_ENABLED=0.
func New(options ...Option) (*Browser, error) {
	cfg := browserConfig{
		userAgent: defaultUserAgent,
		renderConfig: RenderConfig{
			ViewportWidth: DefaultViewportWidth, ViewportHeight: DefaultViewportHeight,
			OutputFormat: FormatJPEG, JPEGQuality: DefaultJPEGQuality,
		},
		client: &http.Client{
			Timeout: 30 * time.Second,
			Transport: &http.Transport{
				Proxy: http.ProxyFromEnvironment,
				DialContext: (&net.Dialer{
					Timeout: 10 * time.Second, KeepAlive: 30 * time.Second,
				}).DialContext,
				ForceAttemptHTTP2: true, MaxIdleConns: 100,
				IdleConnTimeout: 90 * time.Second, TLSHandshakeTimeout: 10 * time.Second,
				ExpectContinueTimeout: time.Second,
			},
		},
	}

	for _, option := range options {
		if option == nil {
			return nil, errors.New("goheadless: option must not be nil")
		}
		if err := option(&cfg); err != nil {
			return nil, err
		}
	}

	b := &Browser{
		client: cfg.client, userAgent: cfg.userAgent, renderConfig: cfg.renderConfig,
		unhandledPromiseRejectionHandler: cfg.unhandledPromiseRejectionHandler,
		headers:                          cfg.headers.Clone(),
		pages:                            make(map[*Page]struct{}), contexts: make(map[*BrowserContext]struct{}),
		closeDone: make(chan struct{}),
	}
	defaultContext, err := newBrowserContext(b)
	if err != nil {
		return nil, err
	}
	b.defaultContext = defaultContext
	b.contexts[defaultContext] = struct{}{}
	return b, nil
}

// Done returns a stable channel that is closed when Browser.Close completes
// its own shutdown work. It is available before Close is called, so callers
// can safely wait even when a repeated or reentrant Close returns immediately.
// Browser.Close does not wait for a BrowserContext whose Close was already in
// progress independently; that context publishes its own completion via Done.
func (b *Browser) Done() <-chan struct{} {
	if b == nil {
		return nil
	}
	b.mu.Lock()
	done := b.closeDone
	b.mu.Unlock()
	return done
}

// NewPage creates a page in the browser's default context.
// Use NewContext when pages need an independently closable lifecycle group.
func (b *Browser) NewPage() (*Page, error) {
	if b == nil {
		return nil, errors.New("goheadless: browser is not initialized")
	}
	b.mu.Lock()
	ctx := b.defaultContext
	b.mu.Unlock()
	if ctx == nil {
		return nil, errors.New("goheadless: browser is not initialized")
	}
	return ctx.NewPage()
}

// publishAfterPageDone delays an owner's completion signal until every
// Page has published its terminal lifecycle event. Page.Close may return while
// an existing lifecycle dispatcher is still draining queued terminal events;
// waiting asynchronously keeps reentrant Close calls from blocking that
// dispatcher while preserving Done as the owner's completion barrier.
func publishAfterPageDone(pages []*Page, publish func()) {
	for _, page := range pages {
		if page == nil {
			continue
		}
		select {
		case <-page.Done():
		default:
			go func() {
				for _, pending := range pages {
					if pending != nil {
						<-pending.Done()
					}
				}
				publish()
			}()
			return
		}
	}
	publish()
}

// BrowserContext owns a group of pages with a shared lifecycle boundary.
// Context-local cookies, storage, permissions, and network policy are added
// by later browser-framework stages; this initial contract owns page creation
// and deterministic context shutdown.
type BrowserContext struct {
	browser      *Browser
	client       *http.Client
	cookieJar    http.CookieJar
	localStorage map[string]*Storage
	mu           sync.Mutex
	pages        map[*Page]struct{}
	closed       bool
	closeDone    chan struct{}
	activeLifecycleCallbacks atomic.Int32
}

// newBrowserContext creates an isolated HTTP cookie jar while reusing the
// browser's configured transport, timeout, redirect policy, and other client
// settings. The caller must hold no context lock.
func newBrowserContext(browser *Browser) (*BrowserContext, error) {
	if browser == nil || browser.client == nil {
		return nil, errors.New("goheadless: browser is not initialized")
	}
	jar, err := cookiejar.New(nil)
	if err != nil {
		return nil, fmt.Errorf("goheadless: create browser context cookie jar: %w", err)
	}
	client := *browser.client
	client.Jar = jar
	return &BrowserContext{
		browser:      browser,
		client:       &client,
		cookieJar:    jar,
		closeDone:    make(chan struct{}),
		localStorage: make(map[string]*Storage),
		pages:        make(map[*Page]struct{}),
	}, nil
}

// CookieJar returns the standard-library cookie jar owned by this context.
// Pages in the same context share it; other contexts receive independent jars.
// The returned jar remains a standalone object if the context is later closed.
func (c *BrowserContext) CookieJar() http.CookieJar {
	if c == nil {
		return nil
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.cookieJar
}

// Done returns a stable channel that is closed when the context has closed all
// of its Pages and completed removal from the owning Browser registry.
func (c *BrowserContext) Done() <-chan struct{} {
	if c == nil {
		return nil
	}
	c.mu.Lock()
	done := c.closeDone
	c.mu.Unlock()
	return done
}

// NewContext creates an independently closable browsing context.
func (b *Browser) NewContext() (*BrowserContext, error) {
	if b == nil || b.client == nil {
		return nil, errors.New("goheadless: browser is not initialized")
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.closed {
		return nil, errors.New("goheadless: browser is closed")
	}
	ctx, err := newBrowserContext(b)
	if err != nil {
		return nil, err
	}
	if b.contexts == nil {
		b.contexts = make(map[*BrowserContext]struct{})
	}
	b.contexts[ctx] = struct{}{}
	return ctx, nil
}

// NewPage creates a page owned by this context.
func (c *BrowserContext) NewPage() (*Page, error) {
	if c == nil || c.browser == nil {
		return nil, errors.New("goheadless: browser context is not initialized")
	}
	b := c.browser
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.closed {
		return nil, errors.New("goheadless: browser is closed")
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed {
		return nil, errors.New("goheadless: browser context is closed")
	}
	doc := newDocument()
	lifetimeCtx, cancelLifetime := context.WithCancel(context.Background())
	page := &Page{
		browser:                          b,
		browserContext:                   c,
		client:                           c.client,
		sessionStorage:                   NewStorage(),
		userAgent:                        b.userAgent,
		renderConfig:                     b.renderConfig,
		document:                         doc,
		unhandledPromiseRejectionHandler: b.unhandledPromiseRejectionHandler,
		pipeline:                         newPagePipeline(c.client, b.userAgent),
		closeDone:                        make(chan struct{}),
		lifetimeCtx:                      lifetimeCtx,
		cancelLifetime:                   cancelLifetime,
	}
	if loader, ok := page.pipeline.fetcher.(*HTTPResourceLoader); ok {
		loader.Headers = b.headers.Clone()
	}
	page.pipeline.fetcher = &pageNetworkHookFetcher{page: page, next: page.pipeline.fetcher}
	doc.onChange = func() { page.notifyChange(doc) }
	if b.pages == nil {
		b.pages = make(map[*Page]struct{})
	}
	b.pages[page] = struct{}{}
	if c.pages == nil {
		c.pages = make(map[*Page]struct{})
	}
	c.pages[page] = struct{}{}
	return page, nil
}

// hasActiveLifecycleCallbacks reports whether an observer owned by this
// context is currently executing. It is a reentrancy guard, not a completion
// signal; callers that need teardown completion must wait on Done.
func (c *BrowserContext) hasActiveLifecycleCallbacks() bool {
	return c != nil && c.activeLifecycleCallbacks.Load() > 0
}

// Close closes every page owned by the context. The first caller performs
// teardown; repeated or reentrant calls return immediately. Use Done to wait
// until the owning teardown has closed all pages and removed the context.
func (c *BrowserContext) Close() error {
	if c == nil {
		return nil
	}
	c.mu.Lock()
	if c.closed {
		done := c.closeDone
		c.mu.Unlock()
		if c.hasActiveLifecycleCallbacks() {
			return nil
		}
		if done != nil {
			<-done
		}
		return nil
	}
	c.closed = true
	closeDone := c.closeDone
	pages := make([]*Page, 0, len(c.pages))
	for p := range c.pages {
		pages = append(pages, p)
	}
	c.pages = nil
	c.client = nil
	c.cookieJar = nil
	c.localStorage = nil
	c.mu.Unlock()
	for _, p := range pages {
		_ = p.Close()
	}
	publishAfterPageDone(pages, func() {
		if c.browser != nil {
			c.browser.mu.Lock()
			delete(c.browser.contexts, c)
			c.browser.mu.Unlock()
		}
		close(closeDone)
	})
	return nil
}

// PageCount returns the number of pages currently owned by the context.
func (c *BrowserContext) PageCount() int {
	if c == nil {
		return 0
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.pages)
}

// hasActiveLifecycleCallbacks reports whether an observer owned by this
// browser is currently executing. It is a reentrancy guard, not a completion
// signal; callers that need teardown completion must wait on Done.
func (b *Browser) hasActiveLifecycleCallbacks() bool {
	return b != nil && b.activeLifecycleCallbacks.Load() > 0
}

// Close shuts down all pages and releases idle connections owned by the browser's HTTP transport.
// It is safe to call Close more than once.
func (b *Browser) Close() error {
	if b == nil || b.client == nil {
		return nil
	}
	b.mu.Lock()
	if b.closed {
		done := b.closeDone
		b.mu.Unlock()
		if b.hasActiveLifecycleCallbacks() {
			return nil
		}
		if done != nil {
			<-done
		}
		return nil
	}
	b.closed = true
	closeDone := b.closeDone
	pages := make([]*Page, 0, len(b.pages))
	for page := range b.pages {
		pages = append(pages, page)
	}
	b.pages = nil
	var contextCloseDoneToPublish []chan struct{}
	for ctx := range b.contexts {
		ctx.mu.Lock()
		if !ctx.closed {
			ctx.closed = true
			contextCloseDoneToPublish = append(contextCloseDoneToPublish, ctx.closeDone)
		}
		// A context that was already closing owns its own teardown. In
		// particular, it may be waiting for a Page lifecycle observer that
		// re-enters Browser.Close; joining that context here would deadlock the
		// observer against the outer context close. Only publish completion for
		// contexts whose shutdown this Browser.Close call claimed.
		ctx.pages = nil
		ctx.client = nil
		ctx.cookieJar = nil
		ctx.localStorage = nil
		ctx.mu.Unlock()
	}
	b.contexts = nil
	b.mu.Unlock()

	for _, page := range pages {
		_ = page.Close()
	}
	if transport, ok := b.client.Transport.(*http.Transport); ok {
		transport.CloseIdleConnections()
	}
	publishAfterPageDone(pages, func() {
		for _, contextDone := range contextCloseDoneToPublish {
			close(contextDone)
		}
		close(closeDone)
	})
	return nil
}
