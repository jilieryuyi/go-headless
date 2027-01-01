package goheadless

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/elliptic"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/asn1"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/big"
	"mime/multipart"
	"net"
	"net/http"
	"net/textproto"
	"net/url"
	"reflect"
	"strconv"
	"strings"
	"sync"
	"time"

	xhtml "github.com/jilieryuyi/go-headless/internal/html5"
	headlessjs "github.com/jilieryuyi/go-headless/js"
)

// Page represents one top-level browsing context.
type Page struct {
	browser                          *Browser
	browserContext                   *BrowserContext
	client                           *http.Client
	sessionStorage                   *Storage
	pipeline                         pagePipeline
	userAgent                        string
	renderConfig                     RenderConfig
	baseRenderConfig                 RenderConfig
	unhandledPromiseRejectionHandler func(reason any)
	document                         *Document
	jsOwner                          *pageRuntimeOwner
	jsGeneration                     uint64
	jsMu                             sync.Mutex
	changeMu                         sync.Mutex
	evalActive                       bool
	pendingChanges                   []*Document
	pendingChangeDispatch            bool
	changeDispatchRunning            bool
	ownerMu                          sync.Mutex
	frameMu                          sync.Mutex
	mainFrame                        *Frame
	navigation                       navigationController
	lifecycle                        pageLifecycleController
	closed                           bool
	closeDone                        chan struct{}
	closeTeardownDone                chan struct{}
	pageClosedEventEmitted           bool
	lifetimeCtx                      context.Context
	cancelLifetime                   context.CancelFunc
	resources                        []*ResourceResponse
	resourceErrors                   []error
	current                          *url.URL
	history                          []sessionHistoryEntry
	historyIndex                     int
	status                           int
	headers                          http.Header
	onLoad                           []func(*Page)
	onChange                         []func(*Document)
	onRequest                        []func(*http.Request, *http.Response)
	onRequestError                   []func(*http.Request, error)
	networkObserverMu                sync.RWMutex
	resourceTaskObserverMu           sync.RWMutex
	onNetworkEvent                   []*pageNetworkObserver
	onResourceTaskEvent              []*pageResourceTaskObserver
	resourceProcessors               map[ResourceKind][]*pageResourceProcessor
	resourceTasks                    *resourceTaskTracker
	resourceTaskNavigationID         uint64
}

// navigationController owns the sequencing and cancellation state for a
// Page's in-flight navigation transaction. Its mutex also guards Page.closed
// so close and navigation-intent linearization remain atomic.
const maxSessionHistoryEntries = 50

type sessionHistoryEntry struct {
	url  string
	kind sessionHistoryEntryKind
}

type sessionHistoryEntryKind uint8

const (
	sessionHistoryNavigation sessionHistoryEntryKind = iota
	sessionHistoryReload
	sessionHistoryTraversal
	sessionHistoryFragment
)

type navigationHistoryMode uint8

const (
	navigationHistoryAppend navigationHistoryMode = iota
	navigationHistoryReplace
	navigationHistoryTraverse
)

func (p *Page) commitFragmentHistoryEntry(rawURL string) {
	if p == nil || rawURL == "" {
		return
	}
	if p.historyIndex >= 0 && p.historyIndex+1 < len(p.history) {
		p.history = p.history[:p.historyIndex+1]
	}
	if len(p.history) == maxSessionHistoryEntries {
		copy(p.history, p.history[1:])
		p.history = p.history[:len(p.history)-1]
		if p.historyIndex > 0 {
			p.historyIndex--
		} else {
			p.historyIndex = 0
		}
	}
	p.history = append(p.history, sessionHistoryEntry{
		url:  rawURL,
		kind: sessionHistoryFragment,
	})
	p.historyIndex = len(p.history) - 1
}

func (p *Page) commitHistoryEntry(rawURL string, mode navigationHistoryMode) {
	if p == nil || rawURL == "" {
		return
	}
	entry := sessionHistoryEntry{url: rawURL, kind: sessionHistoryNavigation}
	switch mode {
	case navigationHistoryReplace:
		entry.kind = sessionHistoryReload
		if len(p.history) == 0 {
			p.history = append(p.history, entry)
			p.historyIndex = 0
			return
		}
		if p.historyIndex < 0 || p.historyIndex >= len(p.history) {
			p.historyIndex = len(p.history) - 1
		}
		p.history[p.historyIndex] = entry
	case navigationHistoryTraverse:
		entry.kind = sessionHistoryTraversal
		if len(p.history) == 0 {
			p.history = append(p.history, entry)
			p.historyIndex = 0
			return
		}
		if p.historyIndex >= 0 && p.historyIndex < len(p.history) {
			p.history[p.historyIndex] = entry
		}
	default:
		if p.historyIndex >= 0 && p.historyIndex+1 < len(p.history) {
			p.history = p.history[:p.historyIndex+1]
		}
		if len(p.history) == maxSessionHistoryEntries {
			copy(p.history, p.history[1:])
			p.history = p.history[:len(p.history)-1]
			if p.historyIndex > 0 {
				p.historyIndex--
			} else {
				p.historyIndex = 0
			}
		}
		p.history = append(p.history, entry)
		p.historyIndex = len(p.history) - 1
	}
}

type navigationController struct {
	mu       sync.Mutex
	sequence uint64
	cancel   context.CancelFunc
	active   map[uint64]chan struct{}
}

// Frame represents a browsing frame owned by a Page. Child frames support
// independent navigation, CSS imports, image loading, and resource snapshots;
// isolated parser-script Runtime realms execute parser-blocking and external classic defer scripts; async scheduling and media resources remain unsupported.
type Frame struct {
	page               *Page
	parent             *Frame
	children           []*Frame
	ownerElement       *Element
	document           *Document
	documentGeneration uint64
	url                string
	origin             *url.URL
	windowProxy        *WindowProxy
	detached           bool
	resources          []*ResourceResponse
	resourceErrors     []error
	parserSession      *parserScriptExecutionSession
	runtimeCancel      context.CancelFunc
	initialAboutBlank  bool
	navigation         navigationController
}

// WindowProxy is a stable host-side handle to a Frame. It deliberately
// contains no JavaScript Runtime or DOM wrapper values, so it can safely be
// retained across Runtime-owner boundaries.
// lockOpenFrameTree serializes WindowProxy authorization with Page.Close.
// The caller must invoke the returned unlock function exactly once.
func (p *Page) lockOpenFrameTree() (func(), bool) {
	if p == nil {
		return nil, false
	}
	p.navigation.mu.Lock()
	if p.closed {
		p.navigation.mu.Unlock()
		return nil, false
	}
	p.frameMu.Lock()
	return func() {
		p.frameMu.Unlock()
		p.navigation.mu.Unlock()
	}, true
}

type WindowProxy struct {
	frame *Frame
}

// WindowProxy returns the stable proxy handle for this Frame. Repeated calls
// for an attached Frame return the same handle.
func (f *Frame) WindowProxy() *WindowProxy {
	if f == nil || f.page == nil {
		return nil
	}
	page := f.page
	// Linearize proxy lookup against Page.Close. The main Frame remains a
	// stable handle after shutdown, but it must not mint or return an active
	// WindowProxy once Close has published the closed state.
	page.navigation.mu.Lock()
	if page.closed {
		page.navigation.mu.Unlock()
		return nil
	}
	page.frameMu.Lock()
	if f.detached || !page.containsFrameLocked(page.mainFrame, f) {
		page.frameMu.Unlock()
		page.navigation.mu.Unlock()
		return nil
	}
	if f.windowProxy == nil {
		f.windowProxy = &WindowProxy{frame: f}
	}
	proxy := f.windowProxy
	page.frameMu.Unlock()
	page.navigation.mu.Unlock()
	return proxy
}

// Closed reports whether the represented Frame is no longer attached or
// its Page has begun shutdown. The Page lock makes this check linearizable
// with Close, including while Close is waiting to detach child Frames.
func (w *WindowProxy) Closed() bool {
	if w == nil || w.frame == nil || w.frame.page == nil {
		return true
	}
	page := w.frame.page
	unlock, open := page.lockOpenFrameTree()
	if !open {
		return true
	}
	defer unlock()
	frame := w.frame
	if frame.detached || !page.containsFrameLocked(page.mainFrame, frame) {
		return true
	}
	if frame == page.mainFrame {
		return false
	}
	if frame.ownerElement != nil {
		return !page.frameOwnerChainActiveLocked(frame)
	}
	return frame.detached
}

// URL returns the represented Frame's committed URL, or an empty string once
// the Frame has been detached or its Page has begun shutdown.
func (w *WindowProxy) URL() string {
	if w.Closed() {
		return ""
	}
	value := w.frame.URL()
	// Close can publish shutdown between the initial liveness check and URL
	// lookup. Recheck so an overlapping close cannot leak a stale URL.
	if w.Closed() {
		return ""
	}
	return value
}

// SameOrigin reports whether this proxy and another proxy currently represent
// attached Frames with the same effective tuple origin.
func (w *WindowProxy) SameOrigin(other *WindowProxy) bool {
	if w == nil || other == nil {
		return false
	}
	return sameOriginFrame(w.frame, other.frame)
}

// Navigate delegates navigation to the represented Frame. Detached proxies
// cannot initiate new navigations.
// DocumentFor returns the target Frame's active Document only when the
// caller and target are attached to the same Page and have the same effective
// origin. It returns no Runtime-owned JavaScript values; callers that bridge
// this Document into another Runtime must still serialize access appropriately.
// DocumentFor returns the target Frame's active Document only when the caller
// and target are attached to the same Page and have the same effective origin.
func (w *WindowProxy) DocumentFor(caller *WindowProxy) (*Document, error) {
	doc, _, err := w.DocumentSnapshotFor(caller)
	return doc, err
}

// DocumentSnapshotFor atomically authorizes access and returns the active
// Document together with its generation. Child-frame generations advance on
// every committed navigation, allowing host-side facades to reject stale
// wrappers without transferring JavaScript Runtime values between owners.
func (w *WindowProxy) DocumentSnapshotFor(caller *WindowProxy) (*Document, uint64, error) {
	return w.documentSnapshotFor(caller, 0, false)
}

// documentSnapshotFor keeps authorization, active-Document lookup, and an
// optional generation check under one frame-tree lock.
func (w *WindowProxy) documentSnapshotFor(caller *WindowProxy, expected uint64, checkGeneration bool) (*Document, uint64, error) {
	if w == nil || caller == nil || w.frame == nil || caller.frame == nil {
		return nil, 0, errors.New("goheadless: WindowProxy document access requires caller and target")
	}
	target, source := w.frame, caller.frame
	page := target.page
	if page == nil || source.page != page {
		return nil, 0, errors.New("goheadless: WindowProxy document access denied for unrelated browsing contexts")
	}
	// Serialize authorization with Page.Close so a retained main-frame
	// proxy cannot continue exposing its last Document after shutdown.
	page.navigation.mu.Lock()
	defer page.navigation.mu.Unlock()
	if page.closed {
		return nil, 0, errors.New("goheadless: WindowProxy document access denied for closed Page")
	}
	page.frameMu.Lock()
	defer page.frameMu.Unlock()
	if target.detached || source.detached ||
		!page.containsFrameLocked(page.mainFrame, target) ||
		!page.containsFrameLocked(page.mainFrame, source) {
		return nil, 0, errors.New("goheadless: WindowProxy document access denied for detached frame")
	}
	if !sameOriginURL(source.origin, target.origin) {
		return nil, 0, errors.New("goheadless: cross-origin WindowProxy document access denied")
	}
	var doc *Document
	var generation uint64
	if target.parent == nil && target.ownerElement == nil {
		doc = target.document
		generation = target.documentGeneration
		if generation == 0 {
			generation = 1
			target.documentGeneration = generation
		}
	} else {
		doc = target.document
		if target.documentGeneration == 0 {
			target.documentGeneration = 1
		}
		generation = target.documentGeneration
	}
	if doc == nil {
		return nil, 0, errors.New("goheadless: target Frame has no active Document")
	}
	if checkGeneration && generation != expected {
		return nil, 0, errors.New("goheadless: WindowProxy document generation is stale")
	}
	return doc, generation, nil
}

// DocumentForGeneration returns the active Document only when its generation
// still matches. The check is atomic with authorization and Document lookup.
func (w *WindowProxy) DocumentForGeneration(caller *WindowProxy, generation uint64) (*Document, error) {
	if generation == 0 {
		return nil, errors.New("goheadless: WindowProxy document generation must be non-zero")
	}
	doc, _, err := w.documentSnapshotFor(caller, generation, true)
	return doc, err
}

// FrameElementSnapshot is a Runtime-independent description of an element
// returned by a same-origin child Document query.
type FrameElementSnapshot struct {
	TagName     string
	ID          string
	TextContent string
}

// QuerySelectorAllSnapshot runs a read-only selector query on the target
// Frame's Runtime owner and returns only Go-owned element data. The caller's
// authorization and the target Document generation are checked both before
// dispatch and again on the owner goroutine while holding frameMu.
func (w *WindowProxy) QuerySelectorAllSnapshot(ctx context.Context, caller *WindowProxy, generation uint64, selector string) ([]FrameElementSnapshot, error) {
	if ctx == nil {
		return nil, errors.New("goheadless: child Document query context must not be nil")
	}
	if strings.TrimSpace(selector) == "" {
		return nil, errors.New("goheadless: child Document query selector must not be empty")
	}
	if w == nil || caller == nil || w.frame == nil || caller.frame == nil {
		return nil, errors.New("goheadless: child Document query requires caller and target")
	}
	target, source := w.frame, caller.frame
	page := target.page
	if page == nil || source.page != page {
		return nil, errors.New("goheadless: child Document query denied for unrelated browsing contexts")
	}
	unlock, open := page.lockOpenFrameTree()
	if !open {
		return nil, errors.New("goheadless: child Document query denied for closed Page")
	}
	if target.detached || source.detached ||
		!page.containsFrameLocked(page.mainFrame, target) ||
		!page.containsFrameLocked(page.mainFrame, source) {
		unlock()
		return nil, errors.New("goheadless: child Document query denied for detached frame")
	}
	if !sameOriginURL(source.origin, target.origin) {
		unlock()
		return nil, errors.New("goheadless: cross-origin child Document query denied")
	}
	doc := target.document
	session := target.parserSession
	if doc == nil || generation == 0 || target.documentGeneration != generation {
		unlock()
		return nil, errors.New("goheadless: child Document query generation is stale")
	}
	if target.initialAboutBlank && (session == nil || session.owner == nil) {
		matches := doc.QuerySelectorAll(selector)
		snapshots := make([]FrameElementSnapshot, 0, len(matches))
		for _, element := range matches {
			if element == nil || element.node == nil {
				continue
			}
			id, _ := element.GetAttribute("id")
			snapshots = append(snapshots, FrameElementSnapshot{TagName: element.node.Data, ID: id, TextContent: element.TextContent()})
		}
		unlock()
		return snapshots, nil
	}
	if session == nil || session.owner == nil {
		unlock()
		return nil, errors.New("goheadless: child Document Runtime owner is unavailable")
	}
	owner := session.owner
	ownerGeneration := owner.generation
	unlock()

	result, err := owner.doForGeneration(ctx, ownerGeneration, func(*headlessjs.Runtime) (any, error) {
		unlock, open := page.lockOpenFrameTree()
		if !open {
			return nil, errors.New("goheadless: child Document query denied for closed Page")
		}
		defer unlock()
		if target.detached || source.detached ||
			!page.containsFrameLocked(page.mainFrame, target) ||
			!page.containsFrameLocked(page.mainFrame, source) ||
			!sameOriginURL(source.origin, target.origin) ||
			target.document != doc ||
			target.documentGeneration != generation ||
			target.parserSession != session ||
			session.owner != owner {
			return nil, errors.New("goheadless: child Document query generation is stale")
		}
		matches := doc.QuerySelectorAll(selector)
		snapshots := make([]FrameElementSnapshot, 0, len(matches))
		for _, element := range matches {
			if element == nil || element.node == nil {
				continue
			}
			id, _ := element.GetAttribute("id")
			snapshots = append(snapshots, FrameElementSnapshot{
				TagName:     element.node.Data,
				ID:          id,
				TextContent: element.TextContent(),
			})
		}
		return snapshots, nil
	})
	if err != nil {
		return nil, err
	}
	snapshots, ok := result.([]FrameElementSnapshot)
	if !ok {
		return nil, errors.New("goheadless: child Document query returned an invalid snapshot")
	}
	return snapshots, nil
}

// FrameDocumentSnapshot contains immutable, Runtime-independent Document data.
type FrameDocumentSnapshot struct {
	Title           string
	URL             string
	ReadyState      string
	DocumentElement *FrameElementSnapshot
	Body            *FrameElementSnapshot
}

// DocumentSnapshot resolves metadata and root/body elements on the child
// Runtime owner. It returns no Runtime values or host DOM pointers.
func (w *WindowProxy) DocumentSnapshot(ctx context.Context, caller *WindowProxy, generation uint64) (FrameDocumentSnapshot, error) {
	if ctx == nil {
		return FrameDocumentSnapshot{}, errors.New("goheadless: child Document snapshot context must not be nil")
	}
	if w == nil || caller == nil || w.frame == nil || caller.frame == nil {
		return FrameDocumentSnapshot{}, errors.New("goheadless: child Document snapshot requires caller and target")
	}
	target, source := w.frame, caller.frame
	page := target.page
	if page == nil || source.page != page {
		return FrameDocumentSnapshot{}, errors.New("goheadless: child Document snapshot denied for unrelated browsing contexts")
	}
	unlock, open := page.lockOpenFrameTree()
	if !open {
		return FrameDocumentSnapshot{}, errors.New("goheadless: child Document snapshot denied for closed Page")
	}
	if target.detached || source.detached || !page.containsFrameLocked(page.mainFrame, target) || !page.containsFrameLocked(page.mainFrame, source) {
		unlock()
		return FrameDocumentSnapshot{}, errors.New("goheadless: child Document snapshot denied for detached frame")
	}
	if !sameOriginURL(source.origin, target.origin) {
		unlock()
		return FrameDocumentSnapshot{}, errors.New("goheadless: cross-origin child Document snapshot denied")
	}
	doc, session := target.document, target.parserSession
	if doc == nil || generation == 0 || target.documentGeneration != generation {
		unlock()
		return FrameDocumentSnapshot{}, errors.New("goheadless: child Document snapshot generation is stale")
	}
	if target.initialAboutBlank && (session == nil || session.owner == nil) {
		snapshot := FrameDocumentSnapshot{Title: doc.Title(), URL: target.url, ReadyState: "complete"}
		makeElement := func(tag string) *FrameElementSnapshot {
			elements := doc.GetElementsByTagName(tag)
			if len(elements) == 0 || elements[0] == nil || elements[0].node == nil {
				return nil
			}
			e := elements[0]
			id, _ := e.GetAttribute("id")
			return &FrameElementSnapshot{TagName: e.node.Data, ID: id, TextContent: e.TextContent()}
		}
		snapshot.DocumentElement = makeElement("html")
		snapshot.Body = makeElement("body")
		unlock()
		return snapshot, nil
	}
	if session == nil || session.owner == nil || session.bridge == nil {
		unlock()
		return FrameDocumentSnapshot{}, errors.New("goheadless: child Document Runtime owner is unavailable")
	}
	owner, ownerGeneration := session.owner, session.owner.generation
	unlock()
	result, err := owner.doForGeneration(ctx, ownerGeneration, func(*headlessjs.Runtime) (any, error) {
		unlock, open := page.lockOpenFrameTree()
		if !open {
			return nil, errors.New("goheadless: child Document snapshot denied for closed Page")
		}
		defer unlock()
		if target.detached || source.detached || !page.containsFrameLocked(page.mainFrame, target) || !page.containsFrameLocked(page.mainFrame, source) ||
			!sameOriginURL(source.origin, target.origin) || target.document != doc || target.documentGeneration != generation || target.parserSession != session || session.owner != owner {
			return nil, errors.New("goheadless: child Document snapshot generation is stale")
		}
		snapshot := FrameDocumentSnapshot{Title: doc.Title(), URL: target.url, ReadyState: session.bridge.readyState}
		makeElement := func(tag string) *FrameElementSnapshot {
			elements := doc.GetElementsByTagName(tag)
			if len(elements) == 0 || elements[0] == nil || elements[0].node == nil {
				return nil
			}
			e := elements[0]
			id, _ := e.GetAttribute("id")
			return &FrameElementSnapshot{TagName: e.node.Data, ID: id, TextContent: e.TextContent()}
		}
		snapshot.DocumentElement = makeElement("html")
		snapshot.Body = makeElement("body")
		return snapshot, nil
	})
	if err != nil {
		return FrameDocumentSnapshot{}, err
	}
	snapshot, ok := result.(FrameDocumentSnapshot)
	if !ok {
		return FrameDocumentSnapshot{}, errors.New("goheadless: child Document snapshot returned an invalid result")
	}
	return snapshot, nil
}

// GetElementByIDSnapshot resolves one element on the target Frame's Runtime
// owner and returns only Go-owned data. Authorization, attachment, owner,
// parser-session, and Document-generation checks are repeated on that owner.
func (w *WindowProxy) GetElementByIDSnapshot(ctx context.Context, caller *WindowProxy, generation uint64, id string) (FrameElementSnapshot, bool, error) {
	if ctx == nil {
		return FrameElementSnapshot{}, false, errors.New("goheadless: child Document lookup context must not be nil")
	}
	if w == nil || caller == nil || w.frame == nil || caller.frame == nil {
		return FrameElementSnapshot{}, false, errors.New("goheadless: child Document lookup requires caller and target")
	}
	target, source := w.frame, caller.frame
	page := target.page
	if page == nil || source.page != page {
		return FrameElementSnapshot{}, false, errors.New("goheadless: child Document lookup denied for unrelated browsing contexts")
	}
	unlock, open := page.lockOpenFrameTree()
	if !open {
		return FrameElementSnapshot{}, false, errors.New("goheadless: child Document lookup denied for closed Page")
	}
	if target.detached || source.detached ||
		!page.containsFrameLocked(page.mainFrame, target) ||
		!page.containsFrameLocked(page.mainFrame, source) {
		unlock()
		return FrameElementSnapshot{}, false, errors.New("goheadless: child Document lookup denied for detached frame")
	}
	if !sameOriginURL(source.origin, target.origin) {
		unlock()
		return FrameElementSnapshot{}, false, errors.New("goheadless: cross-origin child Document lookup denied")
	}
	doc := target.document
	session := target.parserSession
	if doc == nil || generation == 0 || target.documentGeneration != generation {
		unlock()
		return FrameElementSnapshot{}, false, errors.New("goheadless: child Document lookup generation is stale")
	}
	if target.initialAboutBlank && (session == nil || session.owner == nil) {
		element := doc.GetElementByID(id)
		if element == nil || element.node == nil {
			unlock()
			return FrameElementSnapshot{}, false, nil
		}
		elementID, _ := element.GetAttribute("id")
		snapshot := FrameElementSnapshot{TagName: element.node.Data, ID: elementID, TextContent: element.TextContent()}
		unlock()
		return snapshot, true, nil
	}
	if session == nil || session.owner == nil {
		unlock()
		return FrameElementSnapshot{}, false, errors.New("goheadless: child Document Runtime owner is unavailable")
	}
	owner := session.owner
	ownerGeneration := owner.generation
	unlock()

	result, err := owner.doForGeneration(ctx, ownerGeneration, func(*headlessjs.Runtime) (any, error) {
		unlock, open := page.lockOpenFrameTree()
		if !open {
			return nil, errors.New("goheadless: child Document lookup denied for closed Page")
		}
		defer unlock()
		if target.detached || source.detached ||
			!page.containsFrameLocked(page.mainFrame, target) ||
			!page.containsFrameLocked(page.mainFrame, source) ||
			!sameOriginURL(source.origin, target.origin) ||
			target.document != doc ||
			target.documentGeneration != generation ||
			target.parserSession != session ||
			session.owner != owner {
			return nil, errors.New("goheadless: child Document lookup generation is stale")
		}
		element := doc.GetElementByID(id)
		if element == nil || element.node == nil {
			return nil, nil
		}
		elementID, _ := element.GetAttribute("id")
		return FrameElementSnapshot{
			TagName:     element.node.Data,
			ID:          elementID,
			TextContent: element.TextContent(),
		}, nil
	})
	if err != nil {
		return FrameElementSnapshot{}, false, err
	}
	if result == nil {
		return FrameElementSnapshot{}, false, nil
	}
	snapshot, ok := result.(FrameElementSnapshot)
	if !ok {
		return FrameElementSnapshot{}, false, errors.New("goheadless: child Document lookup returned an invalid snapshot")
	}
	return snapshot, true, nil
}

func (w *WindowProxy) Navigate(ctx context.Context, rawURL string) error {
	if w.Closed() {
		return errors.New("goheadless: WindowProxy target is detached")
	}
	return w.frame.Navigate(ctx, rawURL)
}

func (p *Page) frameForOwnerElement(element *Element, parent *Frame) *Frame {
	if p == nil || element == nil || element.node == nil || parent == nil || parent.page != p {
		return nil
	}
	// A detached iframe node must not resurrect its retired child Frame merely
	// because script retains the Element wrapper and reads contentWindow.
	connected := false
	if element.document != nil {
		for node := element.node; node != nil; node = node.Parent {
			if node == element.document.root {
				connected = true
				break
			}
		}
	}
	if !connected {
		return nil
	}
	p.frameMu.Lock()
	defer p.frameMu.Unlock()
	if parent.detached || !p.containsFrameLocked(p.mainFrame, parent) {
		return nil
	}
	for _, child := range parent.children {
		if child.ownerElement != nil && child.ownerElement.node == element.node && !child.detached {
			return child
		}
	}
	// Frame-tree reconciliation normally creates this child at document commit.
	// Materialize it on first contentWindow access as a safe fallback for DOM
	// wrappers whose iframe node became visible before reconciliation completed.
	child := &Frame{
		page: p, parent: parent, ownerElement: element,
		document: newDocument(), url: "about:blank", origin: cloneURL(parent.origin), initialAboutBlank: true,
	}
	parent.children = append(parent.children, child)
	return child
}

// sameOriginURL compares the tuple origins used by HTTP(S) documents.
// Opaque and non-network origins are deliberately not treated as same-origin;
// initial about:blank inheritance is handled by the owning Frame, not by URL
// comparison.
func sameOriginURL(left, right *url.URL) bool {
	if left == nil || right == nil {
		return false
	}
	scheme := strings.ToLower(left.Scheme)
	if scheme != strings.ToLower(right.Scheme) || (scheme != "http" && scheme != "https") {
		return false
	}
	leftHost, rightHost := left.Hostname(), right.Hostname()
	if leftHost == "" || rightHost == "" || !strings.EqualFold(leftHost, rightHost) {
		return false
	}
	port := func(u *url.URL) (int, bool) {
		explicit := u.Port()
		if explicit == "" {
			if scheme == "https" {
				return 443, true
			}
			return 80, true
		}
		value, err := strconv.Atoi(explicit)
		if err != nil || value < 0 || value > 65535 {
			return 0, false
		}
		return value, true
	}
	leftPort, leftOK := port(left)
	rightPort, rightOK := port(right)
	return leftOK && rightOK && leftPort == rightPort
}

// sameOriginFrame reports whether two attached Frames have the same effective
// tuple origin. Initial about:blank Frames inherit their creator's origin;
// a successful child navigation replaces that inherited origin at commit.
func sameOriginFrame(left, right *Frame) bool {
	if left == nil || right == nil || left.page == nil || left.page != right.page {
		return false
	}
	page := left.page
	// Match the Page.Close lock order used by Frame.WindowProxy: once Close
	// publishes shutdown, no WindowProxy operation may authorize live access.
	page.navigation.mu.Lock()
	defer page.navigation.mu.Unlock()
	if page.closed {
		return false
	}
	page.frameMu.Lock()
	defer page.frameMu.Unlock()
	if left.detached || right.detached || !page.containsFrameLocked(page.mainFrame, left) || !page.containsFrameLocked(page.mainFrame, right) {
		return false
	}
	return sameOriginURL(left.origin, right.origin)
}

// Page returns the Page that owns this frame.
func (f *Frame) Page() *Page {
	if f == nil {
		return nil
	}
	return f.page
}

// Parent returns this frame's parent, or nil for the main frame.
func (f *Frame) Parent() *Frame {
	if f == nil || f.page == nil {
		return nil
	}
	f.page.frameMu.Lock()
	defer f.page.frameMu.Unlock()
	return f.parent
}

// Children returns a snapshot of this frame's direct child frames.
func (f *Frame) Children() []*Frame {
	if f == nil || f.page == nil {
		return nil
	}
	f.page.frameMu.Lock()
	defer f.page.frameMu.Unlock()
	return append([]*Frame(nil), f.children...)
}

// Element returns the iframe element that owns this child frame.
// The main frame has no owner element.
func (f *Frame) Element() *Element {
	if f == nil || f.page == nil {
		return nil
	}
	f.page.frameMu.Lock()
	defer f.page.frameMu.Unlock()
	// The main frame has no ownerElement; child frames retain theirs even
	// after detachment so the original iframe node can be reinserted. Resolve
	// the canonical wrapper from the owning Document on every read: DOM query
	// APIs may have produced transient wrappers for the same iframe node.
	if f.ownerElement == nil {
		return nil
	}
	if f.ownerElement.document != nil && f.ownerElement.node != nil {
		return f.ownerElement.document.elementForNode(f.ownerElement.node)
	}
	return f.ownerElement
}

// IsMainFrame reports whether this is the Page's stable top-level frame.
func (f *Frame) IsMainFrame() bool {
	if f == nil || f.page == nil {
		return false
	}
	f.page.frameMu.Lock()
	defer f.page.frameMu.Unlock()
	return f.page.mainFrame == f
}

// URL returns this frame's committed URL. Child frames initially report
// about:blank and update independently when Frame.Navigate commits.
// runtimeURL reads a Frame URL from a JavaScript Runtime callback. Such
// callbacks execute while Page.Eval holds jsMu, so the main-frame URL must be
// read directly rather than calling Page.URL (which would recursively lock
// jsMu). Child-frame URLs remain protected by frameMu.
func (f *Frame) runtimeURL() string {
	if f == nil || f.page == nil {
		return ""
	}
	p := f.page
	p.frameMu.Lock()
	main := p.mainFrame == f
	if !main {
		if f.ownerElement == nil {
			p.frameMu.Unlock()
			return ""
		}
		value := f.url
		p.frameMu.Unlock()
		return value
	}
	p.frameMu.Unlock()
	if p.current == nil {
		return ""
	}
	return p.current.String()
}

func (f *Frame) URL() string {
	if f == nil || f.page == nil {
		return ""
	}
	if f.IsMainFrame() {
		return f.page.URL()
	}
	// Synthetic child Frames have no owning iframe element or independently
	// committed navigation yet, so their internal initial about:blank URL is
	// not exposed as a committed URL. Real iframe children retain their last
	// committed URL after detachment.
	f.page.frameMu.Lock()
	defer f.page.frameMu.Unlock()
	if f.ownerElement == nil {
		return ""
	}
	return f.url
}

// Document returns the Document currently associated with this Frame.
// Child frames own an isolated initial about:blank Document and replace it on
// successful Frame.Navigate. A detached child Frame retains its last committed
// Document, but the returned Document is still a live, mutable DOM handle, not
// an immutable snapshot. Callers must serialize direct DOM access across
// goroutines; see Document for the concurrency contract.
func (f *Frame) Document() *Document {
	if f == nil || f.page == nil {
		return nil
	}
	if f.IsMainFrame() {
		return f.page.Document()
	}
	// Detached child Frames remain useful as immutable handles to their last
	// committed snapshot. Callers can use IsDetached to distinguish liveness.
	f.page.frameMu.Lock()
	defer f.page.frameMu.Unlock()
	return f.document
}

// Resources returns a copy of the slice of resources successfully loaded by
// this frame's most recently committed navigation. A nil collection remains
// nil, and a non-nil empty collection remains non-nil empty. The
// ResourceResponse pointers are shared; callers must treat the responses and
// their referenced data as read-only.
func (f *Frame) Resources() []*ResourceResponse {
	if f == nil || f.page == nil {
		return nil
	}
	if f.IsMainFrame() {
		return f.page.Resources()
	}
	f.page.frameMu.Lock()
	defer f.page.frameMu.Unlock()
	return cloneResourceResponses(f.resources)
}

// ResourceErrors returns a caller-owned slice of non-fatal resource loading
// errors from this frame's most recently committed navigation. Only the slice
// storage is copied: error values, including any wrapped cause supplied by a
// custom ResourceFetcher, remain shared. Callers and error producers must treat
// those values as immutable after publication. A non-nil empty collection
// remains non-nil in the returned snapshot.
func (f *Frame) ResourceErrors() []error {
	if f == nil || f.page == nil {
		return nil
	}
	if f.IsMainFrame() {
		return f.page.ResourceErrors()
	}
	f.page.frameMu.Lock()
	defer f.page.frameMu.Unlock()
	return cloneResourceErrors(f.resourceErrors)
}

// IsDetached reports whether a child frame has been removed from its parent
// document or its owning Page has closed. The main frame is never detached.
func (f *Frame) IsDetached() bool {
	if f == nil || f.page == nil {
		return true
	}
	// Main-frame identity is stable for the Page lifetime. Page.Close shuts
	// down its browsing context but does not detach or replace this handle.
	if f.IsMainFrame() {
		return false
	}
	page := f.page
	unlock, open := page.lockOpenFrameTree()
	if !open {
		return true
	}
	defer unlock()
	if f.detached || !page.containsFrameLocked(page.mainFrame, f) {
		return true
	}
	// A descendant can still have a connected owner node in its own
	// Document after an ancestor iframe has already left the active tree.
	// Validate the complete owner chain rather than only this Frame's owner.
	if f.ownerElement != nil {
		return !page.frameOwnerChainActiveLocked(f)
	}
	// Synthetic child Frames without iframe owners retain the historical
	// tree-membership semantics.
	return f.detached
}

// Navigate commits an independently fetched and parsed document in this frame.
// Main-frame navigation remains delegated to Page.Navigate. Child frames use
// their own sequence and cancellation state. Document, stylesheet, import,
// inline image, and CSS background-image requests are reported through the
// Page's request observers using the child navigation's lifetime.
func (f *Frame) Navigate(ctx context.Context, rawURL string) error {
	if f == nil || f.page == nil {
		return errors.New("goheadless: frame is not initialized")
	}
	if f.IsMainFrame() {
		return f.page.Navigate(ctx, rawURL)
	}
	return f.navigateChild(ctx, rawURL)
}

func (f *Frame) navigateChild(ctx context.Context, rawURL string) error {
	if ctx == nil {
		return errors.New("goheadless: context must not be nil")
	}
	parsed, err := url.ParseRequestURI(rawURL)
	if err != nil {
		return errors.New("goheadless: invalid frame navigation URL")
	}
	if (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
		return errors.New("goheadless: frame navigation URL must be absolute HTTP(S)")
	}
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("goheadless: frame navigation context canceled: %w", err)
	}
	page := f.page
	if page.pipeline.fetcher == nil {
		return errors.New("goheadless: frame resource loader is not initialized")
	}
	navigationCtx, cancel := page.newTaskContext(ctx)
	// Use the same frame.navigation.mu -> page.navigation.mu order as the
	// commit path below. Taking these locks in the opposite order here would
	// deadlock if a replacement navigation starts while an earlier candidate
	// owns the Frame lock and is waiting to commit under the Page lock.
	f.navigation.mu.Lock()
	page.navigation.mu.Lock()
	if page.closed {
		page.navigation.mu.Unlock()
		f.navigation.mu.Unlock()
		cancel()
		return errors.New("goheadless: page is closed")
	}
	if err := ctx.Err(); err != nil {
		page.navigation.mu.Unlock()
		f.navigation.mu.Unlock()
		cancel()
		return fmt.Errorf("goheadless: frame navigation context canceled: %w", err)
	}
	page.frameMu.Lock()
	attached := !f.detached &&
		page.containsFrameLocked(page.mainFrame, f) &&
		page.frameOwnerChainActiveLocked(f)
	page.frameMu.Unlock()
	if !attached {
		page.navigation.mu.Unlock()
		f.navigation.mu.Unlock()
		cancel()
		return errors.New("goheadless: frame is detached")
	}
	previousCancel := f.navigation.cancel
	f.navigation.sequence++
	sequence := f.navigation.sequence
	f.navigation.cancel = cancel
	page.navigation.mu.Unlock()
	f.navigation.mu.Unlock()
	if previousCancel != nil {
		previousCancel()
	}
	frameNavigationCancellationError := func(cause error) error {
		f.navigation.mu.Lock()
		superseded := f.navigation.sequence != sequence
		f.navigation.mu.Unlock()
		if superseded {
			return errors.New("goheadless: frame navigation superseded by a newer navigation")
		}
		return fmt.Errorf("goheadless: frame navigation canceled: %w", cause)
	}
	checkFrameNavigation := func() error {
		f.navigation.mu.Lock()
		superseded := f.navigation.sequence != sequence
		f.navigation.mu.Unlock()
		if superseded {
			return frameNavigationCancellationError(context.Canceled)
		}
		if err := navigationCtx.Err(); err != nil {
			return frameNavigationCancellationError(err)
		}
		return nil
	}
	defer func() {
		f.navigation.mu.Lock()
		if f.navigation.sequence == sequence {
			f.navigation.cancel = nil
		}
		f.navigation.mu.Unlock()
		cancel()
	}()

	budgetLimit := page.pipeline.maxNavigationBytes
	if budgetLimit <= 0 {
		budgetLimit = defaultMaxNavigationBytes
	}
	budget := NewResourceBudget(budgetLimit)
	maxDocumentBytes := page.pipeline.maxDocumentBytes
	if maxDocumentBytes <= 0 {
		maxDocumentBytes = defaultMaxDocumentBytes
	}
	headers := make(http.Header)
	headers.Set("Accept", "text/html,application/xhtml+xml;q=0.9,*/*;q=0.8")
	resource, err := fetchResource(navigationCtx, page.pipeline.fetcher, ResourceRequest{
		URL: parsed, Kind: ResourceKindDocument, Initiator: "frame-navigation",
		Method: http.MethodGet, Header: headers,
	}, maxDocumentBytes, budget)
	if err := checkFrameNavigation(); err != nil {
		// The frame generation changed while the fetcher was running. This
		// response has not entered childResources yet, so release it here.
		closeResourceResponseBody(resource)
		return err
	}
	if err != nil {
		if navigationCtx.Err() != nil {
			return frameNavigationCancellationError(navigationCtx.Err())
		}
		return fmt.Errorf("goheadless: navigate frame to %s: %w", parsed.Redacted(), err)
	}
	if resource == nil {
		return fmt.Errorf("goheadless: navigate frame to %s: %w", parsed.Redacted(), errResourceFetcherEmptyResponse)
	}
	childResources := []*ResourceResponse{resource}
	childResourcesCommitted := false
	defer func() {
		if !childResourcesCommitted {
			closeResourceResponses(childResources)
		}
	}()
	// A fetcher may return a response after its navigation context was canceled.
	// Stop before notifying observers or processing stale document data.
	if err := navigationCtx.Err(); err != nil {
		return frameNavigationCancellationError(err)
	}
	finalURL := parsed
	if resource.FinalURL != nil {
		finalURL = resource.FinalURL
	}
	docHeaders := make(http.Header)
	docHeaders.Set("Accept", "text/html,application/xhtml+xml;q=0.9,*/*;q=0.8")
	page.notifyLoadedFrameResource(resource, parsed, docHeaders, f, sequence)
	if err := checkFrameNavigation(); err != nil {
		return err
	}
	if err := navigationCtx.Err(); err != nil {
		return frameNavigationCancellationError(err)
	}
	parser := page.pipeline.documentParser
	if parser == nil {
		parser = html5DocumentParser{}
	}
	doc, err := parser.Parse(navigationCtx, strings.NewReader(string(resource.Body)))
	if err := checkFrameNavigation(); err != nil {
		return err
	}
	if err != nil {
		if navigationCtx.Err() != nil {
			return frameNavigationCancellationError(navigationCtx.Err())
		}
		return fmt.Errorf("goheadless: parse frame document: %w", err)
	}
	if err := navigationCtx.Err(); err != nil {
		return frameNavigationCancellationError(err)
	}
	if doc == nil {
		return errors.New("goheadless: frame document parser returned an empty document")
	}

	// Prepare the child document's external stylesheets before commit. This
	// uses the same bounded fetcher and transaction budget as the document,
	// while keeping the parent Page's active stylesheet collection untouched.
	doc.ensureStylesheetResources()
	var childResourceErrors []error
	processor := page.pipeline.stylesheetProcessor
	if processor == nil {
		processor = cssStylesheetProcessor{}
	}
	discovered := doc.DiscoverResourcesForViewport(finalURL, page.renderConfig.ViewportWidth, page.renderConfig.ViewportHeight)
	stylesheetLimit := page.pipeline.maxResourceBytes
	if stylesheetLimit <= 0 {
		stylesheetLimit = defaultMaxResourceBytes
	}
	for _, stylesheet := range discovered.Resources {
		if stylesheet.Kind != ResourceKindStylesheet {
			continue
		}
		if err := navigationCtx.Err(); err != nil {
			return frameNavigationCancellationError(err)
		}
		request := ResourceRequest{
			URL: cloneURL(stylesheet.URL), Kind: ResourceKindStylesheet,
			Initiator: "child-frame-" + stylesheet.Initiator, Order: stylesheet.Order,
			Method: http.MethodGet, Header: http.Header{"Accept": []string{"text/css,*/*;q=0.1"}},
		}
		loaded, fetchErr := fetchResource(navigationCtx, page.pipeline.fetcher, request, stylesheetLimit, budget)
		if err := checkFrameNavigation(); err != nil {
			// A successful late response has not entered childResources yet.
			// Release it before returning the supersession result.
			closeResourceResponseBody(loaded)
			return err
		}
		if fetchErr != nil {
			if navigationCtx.Err() != nil {
				return frameNavigationCancellationError(navigationCtx.Err())
			}
			return fmt.Errorf("goheadless: load child frame stylesheet %s: %w", stylesheet.URL.Redacted(), fetchErr)
		}
		if loaded == nil {
			return fmt.Errorf("goheadless: load child frame stylesheet %s: %w", stylesheet.URL.Redacted(), errResourceFetcherEmptyResponse)
		}
		// Track ownership immediately: parsing, import expansion, or observer
		// callbacks below may fail before this stylesheet becomes usable.
		childResources = append(childResources, loaded)
		// A replacement publishes its Frame generation before the previous
		// navigation context is necessarily observed as canceled. Reject that
		// stale response before status handling or parser work as well.
		if err := checkFrameNavigation(); err != nil {
			return err
		}
		if loaded.StatusCode < http.StatusOK || loaded.StatusCode >= http.StatusMultipleChoices {
			return fmt.Errorf("goheadless: load child frame stylesheet %s: unexpected HTTP status %d", stylesheet.URL.Redacted(), loaded.StatusCode)
		}
		stylesheetURL := loaded.FinalURL
		if stylesheetURL == nil {
			stylesheetURL = stylesheet.URL
		}
		source := string(loaded.Body)
		model, parseErr := processor.ParseStylesheet(navigationCtx, source, stylesheetURL)
		// A custom processor may ignore cancellation and return an ordinary
		// parse error after a replacement navigation has already advanced the
		// Frame generation. Classify staleness before exposing that error.
		if err := checkFrameNavigation(); err != nil {
			return err
		}
		if parseErr != nil {
			return fmt.Errorf("goheadless: parse child frame stylesheet %s: %w", stylesheetURL.Redacted(), parseErr)
		}
		if model == nil {
			return fmt.Errorf("goheadless: parse child frame stylesheet %s: processor returned an empty model", stylesheetURL.Redacted())
		}
		if err := checkFrameNavigation(); err != nil {
			return err
		}
		page.notifyLoadedFrameResource(loaded, stylesheet.URL, request.Header, f, sequence)
		if err := checkFrameNavigation(); err != nil {
			return err
		}
		page.navigation.mu.Lock()
		pageNavigationSequence := page.navigation.sequence
		page.navigation.mu.Unlock()
		importCache := make(map[string]string)
		importSegments := make(map[string][]cssStylesheetSource)
		rootKey := stylesheetURLKey(stylesheetURL)
		importCandidate := &navigationCandidate{budget: budget, observerFrame: f, observerSequence: sequence}
		expandedSource, importErr := page.expandStylesheetImports(
			navigationCtx, source, stylesheetURL, pageNavigationSequence, budget, processor, model,
			importCandidate,
			map[string]struct{}{rootKey: {}}, importCache, importSegments, 0, new(int),
		)
		childResources = append(childResources, importCandidate.loadedResources...)
		if err := checkFrameNavigation(); err != nil {
			return err
		}
		if importErr != nil {
			return fmt.Errorf("goheadless: expand child frame stylesheet imports: %w", importErr)
		}
		if err := checkFrameNavigation(); err != nil {
			return err
		}
		if expandedSource != source {
			model, parseErr = processor.ParseStylesheet(navigationCtx, expandedSource, stylesheetURL)
			if err := checkFrameNavigation(); err != nil {
				return err
			}
			if parseErr != nil {
				return fmt.Errorf("goheadless: parse expanded child frame stylesheet %s: %w", stylesheetURL.Redacted(), parseErr)
			}
			if model == nil {
				return fmt.Errorf("goheadless: parse expanded child frame stylesheet %s: processor returned an empty model", stylesheetURL.Redacted())
			}
		}
		model.Href = cloneURL(stylesheetURL)
		model.Order = stylesheet.Order
		model.Source = expandedSource
		model.rules = cssRulesFromStylesheetSources(importSegments[rootKey])
		doc.setExternalStylesheet(stylesheet.node, model.Source, model.rules, stylesheetURL)
	}
	// Parse embedded style blocks after external stylesheets so child-frame CSS
	// follows the same preparation contract as the main document. Inline imports
	// share a navigation-local cache and remain owned by this candidate.
	styleOrder := 0
	for _, discoveredResource := range discovered.Resources {
		if discoveredResource.Kind == ResourceKindStylesheet {
			styleOrder++
		}
	}
	inlineImportCache := make(map[string]string)
	inlineImportSegmentsCache := make(map[string][]cssStylesheetSource)
	page.navigation.mu.Lock()
	pageNavigationSequence := page.navigation.sequence
	page.navigation.mu.Unlock()
	var embeddedStyleErr error
	walk(doc.root, func(node *xhtml.Node) {
		if embeddedStyleErr != nil || node.Type != xhtml.ElementNode || node.Data != "style" || isInsideHTMLTemplate(node) {
			return
		}
		if doc.hasParsedStylesheet(node) {
			return
		}
		var sourceBuilder strings.Builder
		for child := node.FirstChild; child != nil; child = child.NextSibling {
			if child.Type == xhtml.TextNode {
				sourceBuilder.WriteString(child.Data)
			}
		}
		source := sourceBuilder.String()
		media := strings.TrimSpace(attribute(node, "media"))
		if media != "" && !stylesheetMediaAppliesForViewport(media, page.renderConfig.ViewportWidth, page.renderConfig.ViewportHeight) {
			doc.setParsedStylesheet(node, nil, nil)
			return
		}
		if err := navigationCtx.Err(); err != nil {
			embeddedStyleErr = frameNavigationCancellationError(err)
			return
		}
		model, parseErr := processor.ParseStylesheet(navigationCtx, source, finalURL)
		// Custom stylesheet processors may ignore cancellation. Check the
		// Frame generation before exposing either their result or parse error.
		if err := checkFrameNavigation(); err != nil {
			embeddedStyleErr = err
			return
		}
		if parseErr != nil {
			embeddedStyleErr = fmt.Errorf("goheadless: parse child frame embedded stylesheet: %w", parseErr)
			return
		}
		if err := navigationCtx.Err(); err != nil {
			embeddedStyleErr = frameNavigationCancellationError(err)
			return
		}
		if model == nil {
			embeddedStyleErr = errors.New("goheadless: parse child frame embedded stylesheet: processor returned an empty model")
			return
		}
		rootKey := stylesheetURLKey(finalURL)
		importCandidate := &navigationCandidate{
			budget: budget, observerFrame: f, observerSequence: sequence,
		}
		expandedSource, importErr := page.expandStylesheetImports(
			navigationCtx, source, finalURL, pageNavigationSequence, budget, processor, model,
			importCandidate, map[string]struct{}{rootKey: {}}, inlineImportCache,
			inlineImportSegmentsCache, 0, new(int),
		)
		childResources = append(childResources, importCandidate.loadedResources...)
		if importErr != nil {
			// The replacement navigation publishes its new sequence before its
			// previous context cancellation is observed by this candidate. Check
			// the Frame generation as well as the context so a stale embedded
			// import cannot leak a parser/import error across that transition.
			f.navigation.mu.Lock()
			superseded := f.navigation.sequence != sequence
			f.navigation.mu.Unlock()
			if superseded || navigationCtx.Err() != nil {
				cause := importErr
				if contextErr := navigationCtx.Err(); contextErr != nil {
					cause = contextErr
				}
				embeddedStyleErr = frameNavigationCancellationError(cause)
			} else {
				embeddedStyleErr = importErr
			}
			return
		}
		if expandedSource != source {
			model, parseErr = processor.ParseStylesheet(navigationCtx, expandedSource, finalURL)
			if err := checkFrameNavigation(); err != nil {
				embeddedStyleErr = err
				return
			}
			if parseErr != nil {
				embeddedStyleErr = fmt.Errorf("goheadless: parse expanded child frame embedded stylesheet: %w", parseErr)
				return
			}
			if err := navigationCtx.Err(); err != nil {
				embeddedStyleErr = frameNavigationCancellationError(err)
				return
			}
			if model == nil {
				embeddedStyleErr = errors.New("goheadless: parse expanded child frame embedded stylesheet: processor returned an empty model")
				return
			}
		}
		model.Href = cloneURL(finalURL)
		model.Order = styleOrder
		model.Source = expandedSource
		model.Inline = true
		model.rules = cssRulesFromStylesheetSources(inlineImportSegmentsCache[rootKey])
		styleOrder++
		doc.setParsedStylesheet(node, model.rules, finalURL)
	})
	if embeddedStyleErr != nil {
		return embeddedStyleErr
	}
	// Images are discovered only after child stylesheets and their imports
	// have populated the child Document's CSS cascade.
	imageRequests := make([]ResourceRequest, 0)
	for _, discoveredResource := range discovered.Resources {
		if discoveredResource.Kind == ResourceKindImage {
			imageRequests = append(imageRequests, discoveredResource)
		}
	}
	imageRequests = append(imageRequests, doc.DiscoverBackgroundImageResources(finalURL)...)
	uniqueImageRequests := make([]ResourceRequest, 0, len(imageRequests))
	seenImages := make(map[string]int, len(imageRequests))
	for _, request := range imageRequests {
		if request.URL == nil {
			continue
		}
		key := stylesheetURLKey(request.URL) + "|" + request.Initiator
		if index, exists := seenImages[key]; exists {
			uniqueImageRequests[index].nodes = append(uniqueImageRequests[index].nodes, request.nodes...)
			if request.node != nil {
				uniqueImageRequests[index].nodes = append(uniqueImageRequests[index].nodes, request.node)
			}
			continue
		}
		seenImages[key] = len(uniqueImageRequests)
		if len(request.nodes) == 0 && request.node != nil {
			request.nodes = []*xhtml.Node{request.node}
		}
		uniqueImageRequests = append(uniqueImageRequests, request)
	}
	imageFetchRequests := make([]ResourceRequest, 0, len(uniqueImageRequests))
	for _, request := range uniqueImageRequests {
		imageFetchRequests = append(imageFetchRequests, ResourceRequest{
			URL: cloneURL(request.URL), Kind: ResourceKindImage,
			Initiator: "child-frame-" + request.Initiator, Order: request.Order,
			node: request.node, nodes: append([]*xhtml.Node(nil), request.nodes...),
			Method: http.MethodGet,
			Header: http.Header{"Accept": []string{"image/avif,image/webp,image/apng,image/svg+xml,image/*,*/*;q=0.8"}},
		})
	}
	if len(imageFetchRequests) > 0 {
		imageLimit := page.pipeline.maxResourceBytes
		if imageLimit <= 0 {
			imageLimit = defaultMaxResourceBytes
		}
		imageResults := fetchResourceBatch(navigationCtx, page.pipeline.fetcher, imageFetchRequests, imageLimit, budget)
		defer closeResourceFetchResults(imageResults)
		for index, result := range imageResults {
			if err := checkFrameNavigation(); err != nil {
				return err
			}
			if err := navigationCtx.Err(); err != nil {
				return frameNavigationCancellationError(err)
			}
			imageURL := imageFetchRequests[index].URL
			if result.err != nil {
				childResourceErrors = append(childResourceErrors, fmt.Errorf("goheadless: fetch image %s: %w", imageURL.Redacted(), result.err))
				continue
			}
			loaded := result.response
			if loaded == nil {
				childResourceErrors = append(childResourceErrors, fmt.Errorf("goheadless: fetch image %s: resource loader returned an empty response", imageURL.Redacted()))
				continue
			}
			childResources = append(childResources, loaded)
			imageResults[index].response = nil
			page.notifyLoadedFrameResource(loaded, imageURL, imageFetchRequests[index].Header, f, sequence)
			if err := checkFrameNavigation(); err != nil {
				return err
			}
			if err := navigationCtx.Err(); err != nil {
				return frameNavigationCancellationError(err)
			}
			if loaded.StatusCode < http.StatusOK || loaded.StatusCode >= http.StatusMultipleChoices {
				childResourceErrors = append(childResourceErrors, fmt.Errorf("goheadless: fetch image %s: unexpected HTTP status %d", imageURL.Redacted(), loaded.StatusCode))
				continue
			}
			decoded, decodeErr := DecodeRasterImage(loaded.Body)
			if decodeErr != nil {
				childResourceErrors = append(childResourceErrors, fmt.Errorf("goheadless: decode child frame image %s: %w", imageURL.Redacted(), decodeErr))
				continue
			}
			for _, imageNode := range imageFetchRequests[index].nodes {
				if imageFetchRequests[index].Initiator == "child-frame-css-background-image" {
					doc.setBackgroundImageResource(imageNode, decoded)
				} else {
					doc.setImageResource(imageNode, decoded)
				}
			}
		}
	}
	if err := navigationCtx.Err(); err != nil {
		return frameNavigationCancellationError(err)
	}

	// Build a candidate-owned Runtime independently of the navigation context:
	// the committed realm must survive the navigation transaction's deferred
	// cancellation, while failed candidates must be retired immediately.
	runtimeCtx, runtimeCancel := context.WithCancel(context.Background())
	parserSession, sessionErr := newParserScriptExecutionSessionWithHost(doc, finalURL, []uint64{sequence}, parserScriptExecutionHost{
		frame:        f,
		ownerContext: runtimeCtx,
		localStorage: func(originURL *url.URL) (*Storage, error) {
			if originURL == nil {
				return NewStorage(), nil
			}
			if page.browserContext == nil {
				return nil, errors.New("goheadless: frame browser context is not initialized")
			}
			return page.browserContext.LocalStorage(originURL.String())
		},
		sessionStorage: page.SessionStorage,
		notifyChange: func(document *Document, synchronous bool) {
			if synchronous {
				page.notifyChangeSync(document)
			} else {
				// Child Runtime callbacks must not synchronously wait for the
				// Page jsMu: frame-tree reconciliation can hold jsMu while
				// retiring this very child Runtime owner.
				go page.notifyChange(document)
			}
		},
		rejectionHandler: page.unhandledPromiseRejectionHandler,
		scriptExecutor:   page.pipeline.scriptExecutor,
	})
	if sessionErr != nil {
		runtimeCancel()
		return fmt.Errorf("goheadless: initialize child frame Runtime: %w", sessionErr)
	}

	// Commit after parser-blocking/defer execution but before DOMContentLoaded.
	// This makes the candidate Document observable to lifecycle handlers while
	// async scripts may still be settling.
	sessionCommitted := false
	var committedGeneration uint64
	defer func() {
		if !sessionCommitted {
			runtimeCancel()
			parserSession.owner.close()
		}
	}()
	commitCandidate := func(resources []*ResourceResponse) error {
		childResources = resources
		// Acquire the per-Frame lock before the Page lock. Close marks the Page
		// closed under page.navigation.mu, then retires child Frames; taking the
		// Page lock first here would prevent Close from publishing that state while
		// this navigation waits for a held Frame commit lock.
		f.navigation.mu.Lock()
		page.navigation.mu.Lock()
		// The caller may cancel while this navigation waits for the commit locks.
		// Recheck under the same locks that protect the commit boundary so a
		// canceled candidate cannot replace the active Document after lock wait.
		if cancellationErr := navigationCtx.Err(); cancellationErr != nil {
			page.navigation.mu.Unlock()
			f.navigation.mu.Unlock()
			return frameNavigationCancellationError(cancellationErr)
		}
		if f.navigation.sequence != sequence {
			page.navigation.mu.Unlock()
			f.navigation.mu.Unlock()
			return errors.New("goheadless: frame navigation superseded by a newer navigation")
		}
		var retiredFrames []*Frame
		var previousSession *parserScriptExecutionSession
		var previousRuntimeCancel context.CancelFunc
		page.frameMu.Lock()
		attached = !page.closed && page.containsFrameLocked(page.mainFrame, f) && page.frameOwnerChainActiveLocked(f)
		if attached {
			previousSession = f.parserSession
			previousRuntimeCancel = f.runtimeCancel
			f.parserSession = parserSession
			f.runtimeCancel = runtimeCancel
			f.initialAboutBlank = false
			// The generation belongs to the Frame identity, not the Document
			// pointer. Advance it at the same commit boundary as the replacement
			// so previously captured host facades become stale atomically.
			if f.documentGeneration == 0 {
				f.documentGeneration = 1
			} else {
				f.documentGeneration++
			}
			committedGeneration = f.documentGeneration
			previousDocument := f.document
			if previousDocument != nil && previousDocument != doc {
				previousDocument.setMutationObserver(nil)
			}
			f.document = doc
			// Child Documents need the same structural mutation hook as the
			// main Page Document. Keep it separate from Runtime notifications:
			// iframe insertion/removal must reconcile even while the child
			// Runtime owner is executing and its change delivery is deferred.
			doc.setMutationObserver(func() { page.reconcileFrameTreeForFrame(f, doc) })
			// net/http may normalize an authority-only request URL by adding
			// the implicit root path "/". Preserve the caller-visible URL spelling
			// when the effective response URL differs only by that default path;
			// explicit paths and redirect destinations continue to use finalURL.
			committedURL := finalURL
			if parsed.Path == "" && finalURL.Path == "/" &&
				parsed.RawQuery == finalURL.RawQuery && sameOriginURL(parsed, finalURL) {
				committedURL = parsed
			}
			f.url = committedURL.String()
			f.origin = cloneURL(committedURL)
			f.resources = cloneResourceResponses(childResources)
			f.resourceErrors = cloneResourceErrors(childResourceErrors)
			retiredFrames = page.syncChildFramesLocked(f, doc, previousDocument)
		}
		page.frameMu.Unlock()
		if attached {
			sessionCommitted = true
			childResourcesCommitted = true
		}
		page.navigation.mu.Unlock()
		f.navigation.mu.Unlock()
		// Runtime shutdown and mutation callbacks may re-enter Page APIs. Perform
		// both only after releasing the navigation and frame-tree locks.
		if attached {
			retireFrameParserSession(previousSession, previousRuntimeCancel)
			parserSession.commitChanges()
		}
		cancelDetachedFrameNavigations(retiredFrames)
		if !attached {
			return errors.New("goheadless: frame detached before navigation commit")
		}
		return nil
	}
	frameIsActive := func() bool {
		unlock, open := page.lockOpenFrameTree()
		if !open {
			return false
		}
		defer unlock()
		return page.containsFrameLocked(page.mainFrame, f) &&
			page.frameOwnerChainActiveLocked(f) &&
			f.document == doc && f.documentGeneration == committedGeneration &&
			f.parserSession == parserSession
	}

	childResources, err = executeChildFrameParserScripts(navigationCtx, page, f, doc, finalURL, sequence, budget, parserSession, childResources, commitCandidate)
	if err != nil {
		if sessionCommitted {
			// Once the candidate has committed, a newer navigation may cancel
			// its still-running lifecycle handler before the replacement commits.
			// That retirement is not a failure of the already committed navigation.
			f.navigation.mu.Lock()
			superseded := f.navigation.sequence != sequence
			f.navigation.mu.Unlock()
			if superseded || !frameIsActive() {
				return nil
			}
		}
		if navigationCtx.Err() != nil {
			return frameNavigationCancellationError(navigationCtx.Err())
		}
		return fmt.Errorf("goheadless: execute child frame scripts: %w", err)
	}
	if !sessionCommitted {
		return errors.New("goheadless: child frame script scheduler returned before committing its candidate")
	}
	// Async resources may have completed after the commit callback. Publish the
	// final resource snapshot only while this candidate still owns an attached
	// Frame; checking under the same locks as detachment prevents late work from
	// mutating a retained snapshot after its browsing context has been retired.
	page.publishFrameResourcesIfActive(f, doc, parserSession, childResources)

	lifecycleContext, cancelLifecycle := context.WithTimeout(context.Background(), scriptExecutionLimit)
	defer cancelLifecycle()
	// DOMContentLoaded was dispatched by the script scheduler after the
	// deferred queue and before it waited for outstanding async scripts.
	if !frameIsActive() {
		return nil
	}
	if err := parserSession.dispatchLifecycleEvent(lifecycleContext, "window", "load", "complete"); err != nil {
		if !frameIsActive() {
			return nil
		}
		return fmt.Errorf("goheadless: dispatch child frame window load: %w", err)
	}
	return nil
}

// publishFrameResourcesIfActive publishes post-commit resource completions only
// while the owning Frame is still attached and retains this navigation's
// committed Document and parser session. The Page/frame-tree locks make the
// ownership check and snapshot update one atomic lifecycle transition.
func (p *Page) publishFrameResourcesIfActive(frame *Frame, document *Document, session *parserScriptExecutionSession, resources []*ResourceResponse) bool {
	if p == nil || frame == nil || document == nil || session == nil {
		return false
	}
	unlock, open := p.lockOpenFrameTree()
	if !open {
		return false
	}
	defer unlock()
	if !p.containsFrameLocked(p.mainFrame, frame) ||
		!p.frameOwnerChainActiveLocked(frame) ||
		frame.document != document ||
		frame.parserSession != session {
		return false
	}
	frame.resources = cloneResourceResponses(resources)
	return true
}

// executeChildFrameParserScripts runs classic scripts against a candidate child
// document after its stylesheets and imports have been prepared. It owns
// parser-blocking and async/defer scheduling, invokes the commit callback before
// DOMContentLoaded, and applies the script fetch/error policy.
func executeChildFrameParserScripts(
	ctx context.Context,
	page *Page,
	frame *Frame,
	doc *Document,
	finalURL *url.URL,
	sequence uint64,
	budget *ResourceBudget,
	session *parserScriptExecutionSession,
	resources []*ResourceResponse,
	commitCandidate func([]*ResourceResponse) error,
) ([]*ResourceResponse, error) {
	if page == nil || frame == nil || doc == nil || finalURL == nil || session == nil {
		return resources, errors.New("goheadless: child frame script scheduler is not initialized")
	}
	candidate := &navigationCandidate{sequence: sequence, budget: budget, observerFrame: frame, observerSequence: sequence}
	discovered := doc.DiscoverResourcesForViewport(finalURL, page.renderConfig.ViewportWidth, page.renderConfig.ViewportHeight)
	execCtx, cancel := context.WithTimeout(ctx, scriptExecutionLimit)
	defer cancel()

	// Inline classic scripts execute as parser-discovered scripts regardless
	// of async/defer attributes. Only external scripts enter the network queues.
	var parserBlocking, asyncScripts, deferredScripts []pageScript
	for _, record := range discovered.Scripts {
		if record.Kind != ScriptKindClassic || record.node == nil || !isExecutableHTMLScriptNode(record.node) {
			continue
		}
		script := pageScript{node: record.node, order: record.Order, scheduling: record.Scheduling}
		if record.External {
			if record.SourceURL == nil {
				if err := session.reportRecoverableScriptFailure(execCtx, script, errors.New("invalid external child-frame script URL")); err != nil {
					return resources, err
				}
				continue
			}
			script.src = record.SourceURL.String()
			switch record.Scheduling {
			case ScriptSchedulingAsync:
				asyncScripts = append(asyncScripts, script)
			case ScriptSchedulingDefer:
				deferredScripts = append(deferredScripts, script)
			default:
				parserBlocking = append(parserBlocking, script)
			}
			continue
		}
		script.code = record.InlineSource
		// Inline async/defer attributes do not create network scheduling tasks.
		script.scheduling = ScriptSchedulingParserBlocking
		parserBlocking = append(parserBlocking, script)
	}

	remainingSourceBytes := int64(maxTotalScriptBytes - session.totalBytes)
	if remainingSourceBytes < 0 {
		return resources, fmt.Errorf("%w: total script source exceeds the configured size limit", errScriptSourceBudgetExceeded)
	}
	asyncBudget := NewResourceBudget(remainingSourceBytes)
	var asyncResults <-chan completedScriptFetch
	var asyncDone <-chan error
	asyncRemaining := 0
	asyncFinished := false
	if len(asyncScripts) > 0 {
		if fetcher, ok := page.pipeline.fetcher.(ConcurrentResourceFetcher); ok && fetcher.SupportsConcurrentFetch() {
			var err error
			asyncResults, asyncDone, err = page.startAsyncScriptResourceFetches(execCtx, session.owner, asyncScripts, finalURL, asyncBudget, remainingSourceBytes)
			if err != nil {
				return resources, err
			}
			asyncRemaining = len(asyncScripts)
		}
	}
	asyncCommittedBytes := 0
	// Fetch completions that are ready before commit publish their request
	// observer event before the candidate becomes visible. Keep them queued for
	// ordered Runtime execution after DOMContentLoaded.
	var pendingAsync []completedScriptFetch
	// On early return cancel and join all workers, then close every fetched
	// response still owned by the completion channel.
	defer func() {
		for _, completed := range pendingAsync {
			if completed.fetched != nil {
				closeResourceResponseBody(completed.fetched.resource)
			}
		}
		if asyncDone == nil || asyncFinished {
			return
		}
		cancel()
		<-asyncDone
		for {
			select {
			case completed, open := <-asyncResults:
				if !open {
					return
				}
				if completed.fetched != nil {
					closeResourceResponseBody(completed.fetched.resource)
				}
			default:
				return
			}
		}
	}()

	processAsync := func(completed completedScriptFetch) (completionErr error) {
		defer func() {
			asyncRemaining--
			if asyncRemaining == 0 && asyncDone != nil {
				select {
				case workerErr := <-asyncDone:
					if workerErr != nil && completionErr == nil {
						completionErr = fmt.Errorf("goheadless: child-frame async fetch workers: %w", workerErr)
					}
				case <-execCtx.Done():
					if completionErr == nil {
						completionErr = fmt.Errorf("goheadless: child-frame async scripts interrupted: %w", execCtx.Err())
					}
				case <-session.owner.done:
					cancel()
					if completionErr == nil {
						completionErr = session.owner.closedError()
					}
				}
				asyncFinished = true
			}
		}()
		if err := execCtx.Err(); err != nil {
			if completed.fetched != nil {
				closeResourceResponseBody(completed.fetched.resource)
			}
			return err
		}
		if completed.err != nil {
			if errors.Is(completed.err, context.Canceled) && execCtx.Err() == nil {
				// A sibling's fatal fetch may cancel this worker. Preserve the
				// original fatal completion rather than surfacing pool cancellation.
				if completed.fetched != nil {
					closeResourceResponseBody(completed.fetched.resource)
				}
				return nil
			}
			if errors.Is(completed.err, errResourceBudgetExceeded) || errors.Is(completed.err, errScriptSourceBudgetExceeded) {
				if completed.fetched != nil {
					closeResourceResponseBody(completed.fetched.resource)
				}
				return completed.err
			}
			if errors.Is(completed.err, errScriptHTTPStatus) && completed.fetched != nil {
				// Preserve the child-frame request observer boundary for failed
				// HTTP responses even though their bodies are not committed.
				_, _, commitErr := commitFetchedScriptResourceWithHost(execCtx, completed.fetched, candidate,
					func(request *http.Request, response *http.Response, body []byte) {
						if !completed.observed {
							page.notifyFrameRequest(request, response, body, frame, sequence)
						}
					},
					func(_ *url.URL, cause error) error {
						return fmt.Errorf("goheadless: frame navigation canceled: %w", cause)
					},
				)
				closeResourceResponseBody(completed.fetched.resource)
				if commitErr != nil && !errors.Is(commitErr, errScriptHTTPStatus) {
					return commitErr
				}
			} else if completed.fetched != nil {
				closeResourceResponseBody(completed.fetched.resource)
			}
			if err := session.reportRecoverableScriptFailure(execCtx, completed.script, completed.err); err != nil {
				return err
			}
			return nil
		}
		if completed.fetched == nil || completed.fetched.resource == nil {
			return fmt.Errorf("%w: child-frame async fetch returned an incomplete resource", errScriptCommitInfrastructure)
		}
		bodyBytes := len(completed.fetched.resource.Body)
		pending := asyncBudget.Used() - int64(asyncCommittedBytes)
		if pending < 0 {
			pending = 0
		}
		if int64(session.totalBytes)+pending > int64(maxTotalScriptBytes) {
			closeResourceResponseBody(completed.fetched.resource)
			return fmt.Errorf("%w: aggregate child-frame script source budget exceeded", errResourceBudgetExceeded)
		}
		if !candidate.budget.Reserve(int64(bodyBytes)) {
			closeResourceResponseBody(completed.fetched.resource)
			return fmt.Errorf("%w: child-frame navigation resource budget exhausted while committing async script", errResourceBudgetExceeded)
		}
		source, sourceURL, commitErr := commitFetchedScriptResourceWithHost(execCtx, completed.fetched, candidate,
			func(request *http.Request, response *http.Response, body []byte) {
				if !completed.observed {
					page.notifyFrameRequest(request, response, body, frame, sequence)
				}
			},
			func(_ *url.URL, cause error) error {
				return fmt.Errorf("goheadless: frame navigation canceled: %w", cause)
			},
		)
		if commitErr != nil {
			closeResourceResponseBody(completed.fetched.resource)
			if execCtx.Err() != nil {
				return execCtx.Err()
			}
			if err := session.reportRecoverableScriptFailure(execCtx, completed.script, commitErr); err != nil {
				return err
			}
			return nil
		}
		asyncCommittedBytes += bodyBytes
		resources = append(resources, completed.fetched.resource)
		parsedURL, _ := url.Parse(sourceURL)
		record := ScriptRecord{node: completed.script.node, SourceURL: parsedURL, Kind: ScriptKindClassic, Scheduling: ScriptSchedulingAsync, Order: completed.script.order, External: true}
		if err := session.Execute(execCtx, candidate, record, source); err != nil {
			if reportErr := session.reportRecoverableScriptFailure(execCtx, completed.script, err); reportErr != nil {
				return reportErr
			}
			// A fetched source consumes the aggregate budget even when its
			// JavaScript throws and is reported through the script element.
			session.totalBytes += len(source)
		}
		return nil
	}
	processReadyAsync := func(wait bool) (bool, error) {
		if asyncRemaining == 0 {
			return false, nil
		}
		var completed completedScriptFetch
		if len(pendingAsync) > 0 {
			completed = pendingAsync[0]
			pendingAsync = pendingAsync[1:]
			return true, processAsync(completed)
		}
		if asyncResults == nil {
			return false, errors.New("goheadless: child-frame async result stream closed early")
		}
		if wait {
			select {
			case result, open := <-asyncResults:
				if !open {
					return false, errors.New("goheadless: child-frame async result stream closed early")
				}
				completed = result
			case <-execCtx.Done():
				return false, execCtx.Err()
			case <-session.owner.done:
				return false, session.owner.closedError()
			}
		} else {
			select {
			case result, open := <-asyncResults:
				if !open {
					return false, errors.New("goheadless: child-frame async result stream closed early")
				}
				completed = result
			default:
				return false, nil
			}
		}
		return true, processAsync(completed)
	}

	for _, script := range parserBlocking {
		if err := execCtx.Err(); err != nil {
			return resources, err
		}
		record := ScriptRecord{node: script.node, InlineSource: script.code, Kind: ScriptKindClassic, Scheduling: ScriptSchedulingParserBlocking, Order: script.order, External: script.src != ""}
		source := script.code
		if script.src != "" {
			parsed, _ := url.Parse(script.src)
			remaining := int64(maxTotalScriptBytes-session.totalBytes) - (asyncBudget.Used() - int64(asyncCommittedBytes))
			if remaining <= 0 {
				return resources, fmt.Errorf("%w: total script source exceeds the configured size limit", errScriptSourceBudgetExceeded)
			}
			fetched, err := fetchScriptResourceWithRequest(execCtx, page.pipeline.fetcher, page.pipeline.maxResourceBytes, ResourceRequest{
				URL: parsed, Kind: ResourceKindClassicScript, Initiator: "child-frame-script", Order: script.order,
				Method: http.MethodGet, Header: make(http.Header), node: script.node,
			}, budget, remaining)
			if err != nil {
				if execCtx.Err() != nil {
					return resources, execCtx.Err()
				}
				// Parser-blocking transport failures invalidate the navigation
				// candidate. HTTP error responses remain element-level failures.
				if !errors.Is(err, errScriptHTTPStatus) {
					diagnosticURL := script.src
					if parsed != nil {
						diagnosticURL = parsed.Redacted()
					}
					return resources, fmt.Errorf("goheadless: load child-frame parser-blocking script %s: %w", diagnosticURL, err)
				}
				if err := session.reportRecoverableScriptFailure(execCtx, script, err); err != nil {
					return resources, err
				}
				continue
			}
			var sourceURL string
			source, sourceURL, err = commitFetchedScriptResourceWithHost(execCtx, fetched, candidate,
				func(request *http.Request, response *http.Response, body []byte) {
					page.notifyFrameRequest(request, response, body, frame, sequence)
				},
				func(_ *url.URL, cause error) error {
					return fmt.Errorf("goheadless: frame navigation canceled: %w", cause)
				},
			)
			if err != nil {
				closeResourceResponseBody(fetched.resource)
				if execCtx.Err() != nil {
					return resources, execCtx.Err()
				}
				if err := session.reportRecoverableScriptFailure(execCtx, script, err); err != nil {
					return resources, err
				}
				continue
			}
			if resolved, parseErr := url.Parse(sourceURL); parseErr == nil {
				record.SourceURL = resolved
			}
			resources = append(resources, fetched.resource)
		}
		if err := session.Execute(execCtx, candidate, record, source); err != nil {
			return resources, fmt.Errorf("goheadless: execute child-frame parser-blocking script %d: %w", script.order, err)
		}
	}

	// Deferred scripts retain document order. Without request observers, ready
	// async scripts may execute while a deferred resource is loading. With
	// observers, queue them until after DOMContentLoaded so a replacement can
	// retire the old Runtime before any fetched async source executes.
	page.jsMu.Lock()
	waitForAsyncObservers := len(page.onRequest) > 0
	page.jsMu.Unlock()

	if asyncResults == nil && !waitForAsyncObservers {
		// A fetcher without concurrent support cannot overlap network requests.
		// Preserve async-before-defer execution by settling async scripts first.
		for _, script := range asyncScripts {
			if err := execCtx.Err(); err != nil {
				return resources, err
			}
			target, parseErr := url.Parse(script.src)
			if parseErr != nil {
				if err := session.reportRecoverableScriptFailure(execCtx, script, parseErr); err != nil {
					return resources, err
				}
				continue
			}
			remaining := int64(maxTotalScriptBytes - session.totalBytes)
			fetched, fetchErr := fetchScriptResourceWithRequest(execCtx, page.pipeline.fetcher, page.pipeline.maxResourceBytes, ResourceRequest{
				URL: target, Kind: ResourceKindClassicScript, Initiator: "child-frame-async-script", Order: script.order,
				Method: http.MethodGet, Header: make(http.Header), node: script.node,
			}, budget, remaining)
			if fetchErr != nil {
				if execCtx.Err() != nil {
					return resources, execCtx.Err()
				}
				if err := session.reportRecoverableScriptFailure(execCtx, script, fetchErr); err != nil {
					return resources, err
				}
				continue
			}
			source, sourceURL, commitErr := commitFetchedScriptResourceWithHost(execCtx, fetched, candidate,
				func(request *http.Request, response *http.Response, body []byte) {
					page.notifyFrameRequest(request, response, body, frame, sequence)
				},
				func(_ *url.URL, cause error) error {
					return fmt.Errorf("goheadless: frame navigation canceled: %w", cause)
				},
			)
			if commitErr != nil {
				closeResourceResponseBody(fetched.resource)
				if execCtx.Err() != nil {
					return resources, execCtx.Err()
				}
				if err := session.reportRecoverableScriptFailure(execCtx, script, commitErr); err != nil {
					return resources, err
				}
				continue
			}
			resources = append(resources, fetched.resource)
			resolved, _ := url.Parse(sourceURL)
			record := ScriptRecord{node: script.node, SourceURL: resolved, Kind: ScriptKindClassic, Scheduling: ScriptSchedulingAsync, Order: script.order, External: true}
			if err := session.Execute(execCtx, candidate, record, source); err != nil {
				if reportErr := session.reportRecoverableScriptFailure(execCtx, script, err); reportErr != nil {
					return resources, reportErr
				}
			}
		}
	}

	for _, script := range deferredScripts {
		if err := execCtx.Err(); err != nil {
			return resources, err
		}
		parsed, _ := url.Parse(script.src)
		remaining := int64(maxTotalScriptBytes-session.totalBytes) - (asyncBudget.Used() - int64(asyncCommittedBytes))
		if remaining <= 0 {
			return resources, fmt.Errorf("%w: total script source exceeds the configured size limit", errScriptSourceBudgetExceeded)
		}
		type deferResult struct {
			fetched *fetchedScriptResource
			err     error
		}
		deferResultCh := make(chan deferResult, 1)
		deferFetchDone := make(chan struct{})
		deferFetchReceived := false
		go func(script pageScript, target *url.URL, maxSource int64) {
			defer close(deferFetchDone)
			fetched, err := fetchScriptResourceWithRequest(execCtx, page.pipeline.fetcher, page.pipeline.maxResourceBytes, ResourceRequest{
				URL: target, Kind: ResourceKindClassicScript, Initiator: "child-frame-defer-script", Order: script.order,
				Method: http.MethodGet, Header: make(http.Header), node: script.node,
			}, budget, maxSource)
			deferResultCh <- deferResult{fetched: fetched, err: err}
		}(script, parsed, remaining)
		defer func() {
			if !deferFetchReceived {
				cancel()
				<-deferFetchDone
			}
		}()
		var fetched *fetchedScriptResource
		for fetched == nil {
			select {
			case result := <-deferResultCh:
				deferFetchReceived = true
				if result.err != nil {
					if execCtx.Err() != nil {
						return resources, execCtx.Err()
					}
					if errors.Is(result.err, errResourceBudgetExceeded) || errors.Is(result.err, errScriptSourceBudgetExceeded) {
						return resources, result.err
					}
					if err := session.reportRecoverableScriptFailure(execCtx, script, result.err); err != nil {
						return resources, err
					}
					fetched = nil
					// A nil fetched response marks this failed deferred script as settled.
					goto deferSettled
				}
				fetched = result.fetched
			case <-execCtx.Done():
				return resources, execCtx.Err()
			case <-session.owner.done:
				return resources, session.owner.closedError()
			case completed, open := <-asyncResults:
				if !open {
					asyncResults = nil
					continue
				}
				if waitForAsyncObservers {
					pendingAsync = append(pendingAsync, completed)
				} else if err := processAsync(completed); err != nil {
					return resources, err
				}
			}
		}
		if !waitForAsyncObservers {
			for {
				processed, err := processReadyAsync(false)
				if err != nil {
					return resources, err
				}
				if !processed {
					break
				}
			}
		}
		{
			pending := asyncBudget.Used() - int64(asyncCommittedBytes)
			if pending < 0 {
				pending = 0
			}
			if int64(session.totalBytes)+pending+int64(len(fetched.resource.Body)) > int64(maxTotalScriptBytes) {
				closeResourceResponseBody(fetched.resource)
				return resources, fmt.Errorf("%w: aggregate child-frame script source budget exceeded before deferred script", errResourceBudgetExceeded)
			}
			source, sourceURL, commitErr := commitFetchedScriptResourceWithHost(execCtx, fetched, candidate,
				func(request *http.Request, response *http.Response, body []byte) {
					page.notifyFrameRequest(request, response, body, frame, sequence)
				},
				func(_ *url.URL, cause error) error {
					return fmt.Errorf("goheadless: frame navigation canceled: %w", cause)
				},
			)
			if commitErr != nil {
				closeResourceResponseBody(fetched.resource)
				if execCtx.Err() != nil {
					return resources, execCtx.Err()
				}
				if err := session.reportRecoverableScriptFailure(execCtx, script, commitErr); err != nil {
					return resources, err
				}
				goto deferSettled
			}
			resources = append(resources, fetched.resource)
			resolved, _ := url.Parse(sourceURL)
			record := ScriptRecord{node: script.node, SourceURL: resolved, Kind: ScriptKindClassic, Scheduling: ScriptSchedulingDefer, Order: script.order, External: true}
			if err := session.Execute(execCtx, candidate, record, source); err != nil {
				if reportErr := session.reportRecoverableScriptFailure(execCtx, script, err); reportErr != nil {
					return resources, reportErr
				}
				session.totalBytes += len(source)
			}
		}
	deferSettled:
	}

	// Deliver async request observers before publishing the candidate. When
	// observers are registered, wait for every outstanding async fetch response:
	// an observer may cancel synchronously and must still be able to preserve the
	// previously committed Document. This waits for fetches, never for async
	// script execution; execution remains deferred until after DOMContentLoaded.
	collectAsyncObserver := func(completed completedScriptFetch) error {
		if completed.fetched != nil {
			page.notifyFrameRequest(completed.fetched.request, completed.fetched.response, completed.fetched.resource.Body, frame, sequence)
			completed.observed = true
		}
		pendingAsync = append(pendingAsync, completed)
		return execCtx.Err()
	}
	if waitForAsyncObservers {
		for asyncResults != nil && len(pendingAsync) < asyncRemaining {
			select {
			case completed, open := <-asyncResults:
				if !open {
					return resources, errors.New("goheadless: child-frame async result stream closed early")
				}
				if err := collectAsyncObserver(completed); err != nil {
					return resources, err
				}
			case <-execCtx.Done():
				return resources, execCtx.Err()
			case <-session.owner.done:
				return resources, session.owner.closedError()
			}
		}
	} else {
		for asyncResults != nil {
			select {
			case completed, open := <-asyncResults:
				if !open {
					return resources, errors.New("goheadless: child-frame async result stream closed early")
				}
				if err := collectAsyncObserver(completed); err != nil {
					return resources, err
				}
			default:
				goto asyncObserversSettled
			}
		}
	}
asyncObserversSettled:

	// Publish the candidate before DOMContentLoaded so handlers and callers
	// observe the same active Document. Async scripts remain outstanding.
	if commitCandidate != nil {
		if err := commitCandidate(resources); err != nil {
			return resources, err
		}
	}
	if err := session.dispatchLifecycleEvent(execCtx, "document", "DOMContentLoaded", "interactive"); err != nil {
		return resources, fmt.Errorf("goheadless: dispatch child frame DOMContentLoaded: %w", err)
	}

	// Frame load is delayed until all async classic scripts have either executed
	// or reported their element error; the candidate is already committed.
	if asyncResults != nil {
		for asyncRemaining > 0 {
			if _, err := processReadyAsync(true); err != nil {
				return resources, err
			}
		}
		if asyncDone != nil && !asyncFinished {
			if err := <-asyncDone; err != nil {
				return resources, err
			}
			asyncFinished = true
		}
	}
	if asyncResults == nil && waitForAsyncObservers {
		// Preserve observer cancellation semantics for fetchers that cannot
		// perform concurrent requests: execute the async queue after commit.
		for _, script := range asyncScripts {
			if err := execCtx.Err(); err != nil {
				return resources, err
			}
			target, parseErr := url.Parse(script.src)
			if parseErr != nil {
				if err := session.reportRecoverableScriptFailure(execCtx, script, parseErr); err != nil {
					return resources, err
				}
				continue
			}
			remaining := int64(maxTotalScriptBytes - session.totalBytes)
			fetched, fetchErr := fetchScriptResourceWithRequest(execCtx, page.pipeline.fetcher, page.pipeline.maxResourceBytes, ResourceRequest{
				URL: target, Kind: ResourceKindClassicScript, Initiator: "child-frame-async-script", Order: script.order,
				Method: http.MethodGet, Header: make(http.Header), node: script.node,
			}, budget, remaining)
			if fetchErr != nil {
				if execCtx.Err() != nil {
					return resources, execCtx.Err()
				}
				if err := session.reportRecoverableScriptFailure(execCtx, script, fetchErr); err != nil {
					return resources, err
				}
				continue
			}
			source, sourceURL, commitErr := commitFetchedScriptResourceWithHost(execCtx, fetched, candidate,
				func(request *http.Request, response *http.Response, body []byte) {
					page.notifyFrameRequest(request, response, body, frame, sequence)
				},
				func(_ *url.URL, cause error) error {
					return fmt.Errorf("goheadless: frame navigation canceled: %w", cause)
				},
			)
			if commitErr != nil {
				closeResourceResponseBody(fetched.resource)
				if execCtx.Err() != nil {
					return resources, execCtx.Err()
				}
				if err := session.reportRecoverableScriptFailure(execCtx, script, commitErr); err != nil {
					return resources, err
				}
				continue
			}
			resources = append(resources, fetched.resource)
			resolved, _ := url.Parse(sourceURL)
			record := ScriptRecord{node: script.node, SourceURL: resolved, Kind: ScriptKindClassic, Scheduling: ScriptSchedulingAsync, Order: script.order, External: true}
			if err := session.Execute(execCtx, candidate, record, source); err != nil {
				if reportErr := session.reportRecoverableScriptFailure(execCtx, script, err); reportErr != nil {
					return resources, reportErr
				}
			}
		}
	}

	return resources, nil
}

// MainFrame returns the stable top-level Frame handle for this Page.
func (p *Page) MainFrame() *Frame {
	if p == nil {
		return nil
	}
	p.frameMu.Lock()
	defer p.frameMu.Unlock()
	if p.mainFrame == nil {
		p.mainFrame = &Frame{page: p}
	}
	return p.mainFrame
}

// reconcileFrameTreeLocked rebuilds the active Frame tree from each
// browsing context's own committed Document. The caller must hold frameMu.
// Retained Frames are never transiently marked detached: only nodes absent
// from the final tree are retired and returned to the caller.
func (p *Page) reconcileFrameTreeLocked(root *Frame, rootDocument *Document, replacedDocuments ...*Document) []*Frame {
	if p == nil || root == nil || rootDocument == nil {
		return nil
	}
	existing := make(map[*xhtml.Node]*Frame)
	var collect func(*Frame)
	collect = func(frame *Frame) {
		if frame == nil {
			return
		}
		if frame.ownerElement != nil && frame.ownerElement.node != nil {
			existing[frame.ownerElement.node] = frame
		}
		for _, child := range frame.children {
			collect(child)
		}
	}
	// The reconciliation root is the browsing context whose Document is
	// being scanned. Its ownerElement belongs to its parent Frame's Document,
	// not rootDocument, so it must never enter this Document's retirement set.
	// Collect only descendants: they are the Frames whose owner elements may
	// be retained or retired by reconciling rootDocument.
	for _, child := range root.children {
		collect(child)
	}

	retained := make(map[*Frame]struct{}, len(existing))
	childrenByParent := make(map[*Frame][]*Frame)
	visited := make(map[*Frame]struct{})

	// A child Frame can also own descendant iframe elements that live in an
	// ancestor browsing context's Document (for example, DOM descendants of
	// the iframe owner element). Reconciling the child's own Document must not
	// retire or replace those ancestor-Document-owned branches. Preserve those
	// branches as-is; their owning Document's reconciliation pass remains
	// responsible for their lifecycle.
	var preserveAncestorOwnedBranch func(*Frame)
	preserveAncestorOwnedBranch = func(frame *Frame) {
		if frame == nil {
			return
		}
		if _, ok := retained[frame]; ok {
			return
		}
		retained[frame] = struct{}{}
		childrenByParent[frame] = append(childrenByParent[frame], frame.children...)
		for _, child := range frame.children {
			preserveAncestorOwnedBranch(child)
		}
	}
	var replacedDocument *Document
	if len(replacedDocuments) > 0 {
		replacedDocument = replacedDocuments[0]
	}
	for _, child := range root.children {
		if child == nil || child.ownerElement == nil || child.ownerElement.document == nil {
			continue
		}
		ownerDocument := child.ownerElement.document
		// The Document being replaced by this commit is never eligible for
		// preservation, even if stale parent links happen to expose it in the
		// ancestor chain. Its iframe-owned descendants must be retired now so
		// their in-flight navigations are canceled before they can commit.
		if replacedDocument != nil && ownerDocument == replacedDocument {
			continue
		}
		// A different Document is not necessarily an ancestor Document.
		// Preserve a branch only when its owner element is backed by an actual
		// ancestor browsing context that remains active.
		ancestorOwned := false
		for ancestor := root.parent; ancestor != nil; ancestor = ancestor.parent {
			if ancestor.document == ownerDocument {
				ancestorOwned = true
				break
			}
		}
		if ancestorOwned {
			preserveAncestorOwnedBranch(child)
			childrenByParent[root] = append(childrenByParent[root], child)
		}
	}

	var reconcile func(*Frame, *Document)
	reconcile = func(frame *Frame, frameDocument *Document) {
		if frame == nil || frameDocument == nil {
			return
		}
		if _, ok := visited[frame]; ok {
			return
		}
		visited[frame] = struct{}{}

		elements := frameDocument.GetElementsByTagName("iframe")
		framesByNode := make(map[*xhtml.Node]*Frame, len(elements))
		framesInDocument := make([]*Frame, 0, len(elements))

		// First establish a Frame for every iframe in this Document. Parent
		// assignment is a separate pass so it never depends on traversal order.
		for _, element := range elements {
			child := existing[element.node]
			if child == nil {
				child = &Frame{page: p, document: newDocument(), url: "about:blank", initialAboutBlank: true}
			}
			child.page = p
			// Keep the original Element wrapper when the iframe node is retained.
			// Callers may hold that wrapper, and child-Document reconciliation must
			// not silently replace an ancestor-Document-owned iframe handle.
			if child.ownerElement == nil || child.ownerElement.node != element.node {
				child.ownerElement = element
			}
			child.detached = false
			retained[child] = struct{}{}
			framesByNode[element.node] = child
			framesInDocument = append(framesInDocument, child)
		}

		for _, element := range elements {
			child := framesByNode[element.node]
			parent := frame
			for ancestor := element.ParentElement(); ancestor != nil; ancestor = ancestor.ParentElement() {
				if ancestor.node == nil || ancestor.node.Data != "iframe" {
					continue
				}
				if candidate := framesByNode[ancestor.node]; candidate != nil {
					parent = candidate
				}
				break
			}
			child.parent = parent
			if child.url == "" || child.url == "about:blank" {
				child.origin = cloneURL(parent.origin)
			}
			childrenByParent[parent] = append(childrenByParent[parent], child)
		}
		for _, child := range framesInDocument {
			reconcile(child, child.document)
		}
	}
	reconcile(root, rootDocument)

	// Publish only after every browsing context has contributed its iframe
	// elements, so a child Document cannot erase DOM-owned descendants found
	// in an ancestor Document.
	var publish func(*Frame)
	published := make(map[*Frame]struct{})
	publish = func(frame *Frame) {
		if frame == nil {
			return
		}
		if _, ok := published[frame]; ok {
			return
		}
		published[frame] = struct{}{}
		frame.children = childrenByParent[frame]
		for _, child := range frame.children {
			publish(child)
		}
	}
	publish(root)

	var retired []*Frame
	for _, frame := range existing {
		if _, ok := retained[frame]; ok {
			continue
		}
		frame.parent = nil
		frame.children = nil
		frame.detached = true
		retired = append(retired, frame)
	}
	return retired
}

// syncFrameTreeLocked rebuilds child frame nodes from the active document.
// The caller must serialize document replacement (currently by holding p.jsMu)
// and this method acquires p.frameMu. Retired frame work runs after frameMu unlock.
func (p *Page) syncFrameTreeLocked(doc *Document) []*Frame {
	if p == nil || doc == nil {
		return nil
	}
	var detachedFrames []*Frame
	p.frameMu.Lock()
	defer p.frameMu.Unlock()
	if p.mainFrame == nil {
		p.mainFrame = &Frame{page: p}
	}
	if p.jsGeneration == 0 {
		p.mainFrame.documentGeneration = 1
	} else {
		p.mainFrame.documentGeneration = p.jsGeneration
	}
	p.mainFrame.document = doc
	// Reconcile every active browsing context without transiently detaching
	// retained Frames. A navigation commit supplies a different Document, so
	// iframe nodes in that new Document naturally receive fresh Frame handles.
	detachedFrames = p.reconcileFrameTreeLocked(p.mainFrame, doc)
	return detachedFrames
}

// syncChildFramesLocked replaces a child Frame's descendants after its
// Document commits. The caller must hold p.frameMu. It returns retired frames
// so their in-flight navigations can be canceled after releasing frameMu.
func (p *Page) syncChildFramesLocked(parent *Frame, doc, replacedDocument *Document) []*Frame {
	if p == nil || parent == nil || doc == nil {
		return nil
	}
	// A child navigation replaces only this browsing context's Document.
	// Reconcile that committed Document through the same ownership algorithm
	// used by the main-frame and direct-mutation paths, preserving descendants
	// only when their iframe owner nodes are still present in the new tree.
	return p.reconcileFrameTreeLocked(parent, doc, replacedDocument)
}

// retireFrameParserSession stops a frame-owned realm after its Frame has
// been detached or its committed Document has been replaced. The caller must
// first remove the session from the Frame under frameMu.
func retireFrameParserSession(session *parserScriptExecutionSession, cancel context.CancelFunc) {
	if cancel != nil {
		cancel()
	}
	if session != nil && session.owner != nil {
		session.owner.close()
	}
}

func (p *Page) retireDetachedFrameRuntime(frame *Frame) {
	if p == nil || frame == nil {
		return
	}
	p.frameMu.Lock()
	session, cancel := frame.parserSession, frame.runtimeCancel
	frame.parserSession, frame.runtimeCancel = nil, nil
	p.frameMu.Unlock()
	retireFrameParserSession(session, cancel)
}

func cancelDetachedFrameNavigations(frames []*Frame) {
	for _, frame := range frames {
		if frame == nil || frame.page == nil {
			continue
		}
		// Reconciliation returns only Frames absent from the final tree.
		// Recheck attachment while holding navigation.mu so a concurrent
		// reattachment cannot race with sequence invalidation and Runtime
		// retirement.
		// Match navigateChild's navigation.mu -> frameMu lock order so a
		// navigation cannot pass its commit check between the attachment test
		// and sequence invalidation.
		frame.navigation.mu.Lock()
		frame.page.frameMu.Lock()
		detached := frame.detached || !frame.page.containsFrameLocked(frame.page.mainFrame, frame)
		frame.page.frameMu.Unlock()
		if !detached {
			frame.navigation.mu.Unlock()
			continue
		}
		cancel := frame.navigation.cancel
		if cancel != nil {
			frame.navigation.sequence++
			frame.navigation.cancel = nil
		}
		// Keep the Frame navigation lock until its retained Document observer
		// has been disconnected. A replacement navigation must acquire this
		// same lock before committing and installing its observer; releasing it
		// first would let stale detach cleanup erase the replacement observer.
		frame.page.frameMu.Lock()
		document := frame.document
		frame.page.frameMu.Unlock()
		if document != nil {
			document.setMutationObserver(nil)
		}
		frame.navigation.mu.Unlock()
		if cancel != nil {
			cancel()
		}
		frame.page.retireDetachedFrameRuntime(frame)
	}
}

// newChildFrame attaches a frame node to an existing frame in this Page's
// frame tree. It is intentionally internal until iframe document/navigation
// lifecycle support is implemented.
func (p *Page) newChildFrame(parent *Frame) (*Frame, error) {
	if p == nil || parent == nil || parent.page != p {
		return nil, errors.New("goheadless: parent frame does not belong to this page")
	}
	p.navigation.mu.Lock()
	defer p.navigation.mu.Unlock()
	if p.closed {
		return nil, errors.New("goheadless: page is closed")
	}
	p.frameMu.Lock()
	defer p.frameMu.Unlock()
	if p.mainFrame == nil {
		p.mainFrame = &Frame{page: p}
	}
	if !p.containsFrameLocked(p.mainFrame, parent) {
		return nil, errors.New("goheadless: parent frame is not attached to this page")
	}
	child := &Frame{page: p, parent: parent, document: newDocument(), url: "", origin: cloneURL(parent.origin), initialAboutBlank: true}
	parent.children = append(parent.children, child)
	return child, nil
}

// frameOwnerChainActiveLocked verifies that every Frame in target's ancestry
// is still backed by an iframe owner element in an active ancestor Document.
// The caller must hold p.frameMu. This is stronger than tree membership alone:
// a stale descendant may remain reachable while its owner Document has already
// been replaced by navigation of an ancestor Frame.
func (p *Page) frameOwnerChainActiveLocked(target *Frame) bool {
	if p == nil || target == nil || p.mainFrame == nil {
		return false
	}
	var active func(*Frame) bool
	active = func(frame *Frame) bool {
		if frame == nil || frame.detached || frame.page != p {
			return false
		}
		if frame == p.mainFrame {
			return true
		}
		if frame.parent == nil || !active(frame.parent) {
			return false
		}
		owner := frame.ownerElement
		if owner == nil || owner.node == nil || owner.document == nil || owner.document.root == nil {
			return false
		}
		for ancestor := frame.parent; ancestor != nil; ancestor = ancestor.parent {
			if ancestor.document != owner.document {
				continue
			}
			for node := owner.node; node != nil; node = node.Parent {
				if node == owner.document.root {
					return true
				}
			}
			return false
		}
		return false
	}
	return active(target)
}

// containsFrameLocked reports whether target is in root's subtree.
// The caller must hold p.frameMu.
func (p *Page) containsFrameLocked(root, target *Frame) bool {
	if root == nil || target == nil {
		return false
	}
	if root == target {
		return true
	}
	for _, child := range root.children {
		if p.containsFrameLocked(child, target) {
			return true
		}
	}
	return false
}

// RenderConfig returns this page's rendering configuration by value.
func (p *Page) RenderConfig() RenderConfig {
	if p == nil {
		return RenderConfig{}
	}
	return p.renderConfig
}

// navigationOwnerIsActive reports whether a committed navigation still owns
// the live Page realm. A Page may be closed after commit while Navigate is
// waiting for the previous Runtime owner to finish shutting down.
func (p *Page) navigationOwnerIsActive(doc *Document, owner *pageRuntimeOwner, generation uint64) bool {
	if p == nil {
		return false
	}
	p.navigation.mu.Lock()
	closed := p.closed
	p.navigation.mu.Unlock()
	if closed {
		return false
	}
	p.jsMu.Lock()
	defer p.jsMu.Unlock()
	if p.document != doc || p.jsGeneration != generation {
		return false
	}
	p.ownerMu.Lock()
	active := p.jsOwner == owner
	p.ownerMu.Unlock()
	return active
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
// Stop cancels the currently active main-frame navigation, if any.
// It leaves the last committed Document and its runtime intact. The cancellation
// function is invoked after releasing the navigation mutex so transport and
// Runtime cancellation hooks cannot run while navigation state is locked.
// Stop returns true when an active navigation cancellation was requested.
func (p *Page) Stop() bool {
	if p == nil {
		return false
	}
	p.navigation.mu.Lock()
	cancel := p.navigation.cancel
	// Claim the active cancellation while holding the navigation mutex. This
	// makes Stop a one-shot request: concurrent or repeated callers cannot
	// report success for the same navigation or invoke its cancel hook twice.
	p.navigation.cancel = nil
	p.navigation.mu.Unlock()
	if cancel == nil {
		return false
	}
	cancel()
	return true
}

// Reload navigates to the currently committed final URL using a fresh navigation candidate.
// The existing committed page remains active unless the reload candidate commits successfully.
func (p *Page) Reload(ctx context.Context) error {
	if p == nil {
		return errors.New("goheadless: page is not initialized")
	}
	if ctx == nil {
		return errors.New("goheadless: context must not be nil")
	}
	p.jsMu.Lock()
	if p.current == nil {
		p.jsMu.Unlock()
		return errors.New("goheadless: page has no committed URL to reload")
	}
	rawURL := p.current.String()
	p.jsMu.Unlock()
	return p.navigateWithHistory(ctx, rawURL, navigationHistoryReplace)
}

// Back navigates to the previous committed session-history entry.
// The history cursor moves only after the target document commits successfully.
func (p *Page) Back(ctx context.Context) error {
	if p == nil {
		return errors.New("goheadless: page is not initialized")
	}
	p.jsMu.Lock()
	expectedIndex := p.historyIndex
	targetIndex := expectedIndex - 1
	if expectedIndex < 0 || targetIndex < 0 || targetIndex >= len(p.history) {
		p.jsMu.Unlock()
		return errors.New("goheadless: no previous session history entry")
	}
	targetURL := p.history[targetIndex].url
	p.jsMu.Unlock()
	return p.navigateHistoryTarget(ctx, targetURL, navigationHistoryTraverse, targetIndex, expectedIndex)
}

// Forward navigates to the next committed session-history entry.
// The history cursor moves only after the target document commits successfully.
func (p *Page) Forward(ctx context.Context) error {
	if p == nil {
		return errors.New("goheadless: page is not initialized")
	}
	p.jsMu.Lock()
	expectedIndex := p.historyIndex
	targetIndex := expectedIndex + 1
	if expectedIndex < 0 || targetIndex < 0 || targetIndex >= len(p.history) {
		p.jsMu.Unlock()
		return errors.New("goheadless: no next session history entry")
	}
	targetURL := p.history[targetIndex].url
	p.jsMu.Unlock()
	return p.navigateHistoryTarget(ctx, targetURL, navigationHistoryTraverse, targetIndex, expectedIndex)
}

func (p *Page) Navigate(ctx context.Context, rawURL string) error {
	return p.navigateWithHistory(ctx, rawURL, navigationHistoryAppend)
}

func (p *Page) navigateWithHistory(ctx context.Context, rawURL string, historyMode navigationHistoryMode) error {
	return p.navigateHistoryTarget(ctx, rawURL, historyMode, -1, -1)
}

// navigateSameDocumentFragment commits a fragment-only URL change without
// replacing the active Document or JavaScript Runtime. It shares the main
// navigation lock order so a fragment intent supersedes an in-flight document
// candidate atomically. A false handled result leaves navigation state untouched.
func (p *Page) navigateSameDocumentFragment(ctx context.Context, target *url.URL, rawURL string, historyMode navigationHistoryMode, targetIndex, expectedIndex int) (handled bool, err error) {
	if p == nil || target == nil {
		return false, nil
	}
	p.navigation.mu.Lock()
	if p.closed {
		p.navigation.mu.Unlock()
		return true, errors.New("goheadless: page is closed")
	}
	if err := ctx.Err(); err != nil {
		p.navigation.mu.Unlock()
		return true, fmt.Errorf("goheadless: navigation context canceled: %w", err)
	}
	p.jsMu.Lock()
	if historyMode == navigationHistoryTraverse {
		validTarget := p.historyIndex == expectedIndex &&
			targetIndex >= 0 && targetIndex < len(p.history) &&
			p.history[targetIndex].url == rawURL
		if !validTarget {
			p.jsMu.Unlock()
			p.navigation.mu.Unlock()
			return true, errors.New("goheadless: session history changed during traversal")
		}
	}
	if p.current == nil || p.document == nil {
		p.jsMu.Unlock()
		p.navigation.mu.Unlock()
		return false, nil
	}
	currentBase := *p.current
	targetBase := *target
	currentBase.Fragment, currentBase.RawFragment = "", ""
	targetBase.Fragment, targetBase.RawFragment = "", ""
	if currentBase.String() != targetBase.String() {
		p.jsMu.Unlock()
		p.navigation.mu.Unlock()
		return false, nil
	}
	if historyMode != navigationHistoryTraverse && p.current.String() == target.String() {
		p.jsMu.Unlock()
		p.navigation.mu.Unlock()
		return false, nil
	}
	if historyMode != navigationHistoryTraverse && historyMode != navigationHistoryAppend {
		p.jsMu.Unlock()
		p.navigation.mu.Unlock()
		return false, nil
	}
	if err := ctx.Err(); err != nil {
		p.jsMu.Unlock()
		p.navigation.mu.Unlock()
		return true, fmt.Errorf("goheadless: navigation context canceled: %w", err)
	}
	previousCancel := p.navigation.cancel
	p.navigation.sequence++
	navigationSeq := p.navigation.sequence
	p.navigation.cancel = nil
	p.current = cloneURL(target)
	if historyMode == navigationHistoryTraverse {
		p.historyIndex = targetIndex
	} else {
		p.commitFragmentHistoryEntry(target.String())
	}
	p.jsMu.Unlock()
	p.navigation.mu.Unlock()
	if previousCancel != nil {
		previousCancel()
	}
	// Fragment traversals retain the active Document but are still observable
	// navigation transactions. Emit after releasing both navigation locks so
	// callbacks can safely start another navigation or close the Page.
	p.emitPageLifecycleEvent(PageLifecycleEvent{Type: PageLifecycleNavigationStarted, NavigationID: navigationSeq, URL: target.String()})
	p.emitPageLifecycleEvent(PageLifecycleEvent{Type: PageLifecycleDOMContentLoaded, NavigationID: navigationSeq, URL: target.String()})
	p.emitPageLifecycleEvent(PageLifecycleEvent{Type: PageLifecycleLoadCompleted, NavigationID: navigationSeq, URL: target.String()})
	return true, nil
}

func (p *Page) navigateHistoryTarget(ctx context.Context, rawURL string, historyMode navigationHistoryMode, targetIndex, expectedIndex int) (resultErr error) {
	if p == nil || p.client == nil {
		return errors.New("goheadless: page is not initialized")
	}
	if ctx == nil {
		return errors.New("goheadless: context must not be nil")
	}

	parsed, err := url.Parse(rawURL)
	if err != nil {
		return errors.New("goheadless: invalid navigation URL")
	}
	// Page.Navigate accepts relative references, including fragment-only
	// references. Resolve them against the last committed URL before applying
	// the absolute HTTP(S) navigation policy and same-document fast path.
	if parsed.Scheme == "" {
		p.jsMu.Lock()
		base := cloneURL(p.current)
		p.jsMu.Unlock()
		if base == nil {
			return errors.New("goheadless: relative navigation URL requires a committed document")
		}
		parsed = base.ResolveReference(parsed)
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return fmt.Errorf("goheadless: unsupported URL scheme %q", parsed.Scheme)
	}
	if parsed.Host == "" {
		return errors.New("goheadless: navigation URL must include a host")
	}
	// A context that is already canceled is not a navigation intent: reject it
	// before advancing navigation sequence or canceling the currently active candidate.
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("goheadless: navigation context canceled: %w", err)
	}
	// The fragment fast path takes jsMu to inspect the committed document.
	// Do not serialize ordinary absolute navigations behind an in-flight Eval:
	// only fragment-bearing references and history traversals can use this path.
	if strings.Contains(rawURL, "#") || historyMode == navigationHistoryTraverse {
		if handled, fragmentErr := p.navigateSameDocumentFragment(ctx, parsed, rawURL, historyMode, targetIndex, expectedIndex); handled {
			return fragmentErr
		}
	}

	// A newer valid navigation intent actively cancels the previous candidate.
	// Keep navigation sequence as the final guard because cancellation may race with progress.
	navigationCtx, cancelNavigation := p.newTaskContext(ctx)
	p.navigation.mu.Lock()
	if p.closed {
		p.navigation.mu.Unlock()
		cancelNavigation()
		return errors.New("goheadless: page is closed")
	}
	// Recheck at the navigation-intent linearization point. The context may
	// have been canceled after the preflight check but before acquiring navigation mutex.
	if err := ctx.Err(); err != nil {
		p.navigation.mu.Unlock()
		cancelNavigation()
		return fmt.Errorf("goheadless: navigation context canceled: %w", err)
	}
	// A traversal whose history snapshot became stale is not a navigation
	// intent. Reject it before it can cancel a newer, otherwise valid candidate.
	// Keep the lock order (navigation.mu -> jsMu) consistent with commit.
	if historyMode == navigationHistoryTraverse {
		p.jsMu.Lock()
		validTarget := p.historyIndex == expectedIndex &&
			targetIndex >= 0 && targetIndex < len(p.history) &&
			p.history[targetIndex].url == rawURL
		p.jsMu.Unlock()
		if !validTarget {
			p.navigation.mu.Unlock()
			cancelNavigation()
			return errors.New("goheadless: session history changed during traversal")
		}
	}
	previousCancel := p.navigation.cancel
	p.navigation.sequence++
	navigationSeq := p.navigation.sequence
	p.navigation.cancel = cancelNavigation
	if p.navigation.active == nil {
		p.navigation.active = make(map[uint64]chan struct{})
	}
	navigationDone := make(chan struct{})
	p.navigation.active[navigationSeq] = navigationDone
	p.navigation.mu.Unlock()
	navigationBudget := p.pipeline.maxNavigationBytes
	if navigationBudget <= 0 {
		navigationBudget = defaultMaxNavigationBytes
	}
	resourceTasks := &resourceTaskTracker{page: p, navigationID: navigationSeq}
	navigationCtx = context.WithValue(navigationCtx, resourceTaskTrackerContextKey{}, resourceTasks)
	candidate := &navigationCandidate{
		sequence: navigationSeq, ctx: navigationCtx, cancel: cancelNavigation,
		budget: NewResourceBudget(navigationBudget), resourceTasks: resourceTasks,
	}
	p.publishResourceTaskTracker(navigationSeq, resourceTasks)
	// Cancellation can wake transports and JavaScript interrupt watchers. Do not
	// run those cancellation hooks while holding the navigation state mutex.
	if previousCancel != nil {
		previousCancel()
	}
	p.emitPageLifecycleEvent(PageLifecycleEvent{Type: PageLifecycleNavigationStarted, NavigationID: navigationSeq, URL: parsed.String()})
	defer func() {
		if candidate.progress.current() != NavigationPhaseCommitted {
			_ = candidate.progress.advance(NavigationPhaseFailed)
		}
		if candidate.progress.current() != NavigationPhaseCommitted {
			// Decide the terminal reason and release the active cancel slot in
			// one critical section. Otherwise a newer navigation can start
			// between those operations and make a completed failure appear
			// superseded (or vice versa) nondeterministically.
			p.navigation.mu.Lock()
			pageClosed := p.closed
			superseded := navigationSeq != p.navigation.sequence && !pageClosed
			if navigationSeq == p.navigation.sequence {
				p.navigation.cancel = nil
			}
			canceled := navigationCtx.Err() != nil || pageClosed
			p.navigation.mu.Unlock()

			terminalType := PageLifecycleNavigationFailed
			if pageClosed {
				terminalType = PageLifecycleNavigationCanceled
			} else if superseded {
				// A replacement navigation cancels the previous task Context,
				// but its semantic terminal reason is supersession, not caller
				// cancellation.
				terminalType = PageLifecycleNavigationSuperseded
			} else if canceled {
				terminalType = PageLifecycleNavigationCanceled
			}
			message := ""
			if resultErr != nil {
				message = resultErr.Error()
			}
			p.emitPageLifecycleEvent(PageLifecycleEvent{Type: terminalType, NavigationID: navigationSeq, URL: parsed.String(), Err: message})
		} else {
			p.navigation.mu.Lock()
			if p.navigation.sequence == navigationSeq {
				p.navigation.cancel = nil
			}
			p.navigation.mu.Unlock()
		}
		candidate.close()
		// Publish transaction completion only after its terminal lifecycle
		// event has been accepted and candidate-owned resources are released.
		p.navigation.mu.Lock()
		delete(p.navigation.active, navigationSeq)
		publishPageClosed := p.closed && len(p.navigation.active) == 0 && !p.pageClosedEventEmitted
		if publishPageClosed {
			p.pageClosedEventEmitted = true
		}
		p.navigation.mu.Unlock()
		if publishPageClosed {
			// The last active navigation owns the final shutdown milestone.
			// Dispatch before releasing its completion signal so Navigate
			// cannot return while the Page is observably still Closing.
			p.emitPageLifecycleEvent(PageLifecycleEvent{Type: PageLifecyclePageClosed})
		}
		close(navigationDone)
	}()
	if err := candidate.progress.advance(NavigationPhaseFetchingDocument); err != nil {
		return err
	}

	maxDocumentBytes := p.pipeline.maxDocumentBytes
	if maxDocumentBytes <= 0 {
		maxDocumentBytes = defaultMaxDocumentBytes
	}
	if p.pipeline.fetcher == nil {
		return errors.New("goheadless: page resource loader is not initialized")
	}
	requestHeaders := make(http.Header)
	requestHeaders.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,image/avif,image/webp,image/apng,*/*;q=0.8,application/signed-exchange;v=b3;q=0.7")
	resource, err := fetchResource(navigationCtx, p.pipeline.fetcher, ResourceRequest{
		URL: parsed, Kind: ResourceKindDocument, Initiator: "navigation", Order: 0,
		Method: http.MethodGet, Header: requestHeaders,
	}, maxDocumentBytes, candidate.budget)
	// A custom ResourceFetcher may ignore cancellation and return after a
	// replacement navigation has already committed. Prefer the owning
	// generation's supersession result over that stale fetch error.
	if supersededErr := p.navigationCandidateSupersededError(candidate); supersededErr != nil {
		// fetchResource transfers the retained response to this caller. The
		// superseded candidate will never append it to its owned resources.
		closeResourceResponseBody(resource)
		return supersededErr
	}
	if err != nil {
		if navigationCtx.Err() != nil {
			return p.navigationCancellationError(navigationSeq, parsed.Redacted(), navigationCtx.Err())
		}
		return fmt.Errorf("goheadless: navigate to %s: %w", parsed.Redacted(), err)
	}
	if resource == nil {
		return fmt.Errorf("goheadless: navigate to %s: %w", parsed.Redacted(), errResourceFetcherEmptyResponse)
	}
	body := resource.Body
	candidate.loadedResources = append(candidate.loadedResources, resource)
	candidate.finalURL = cloneURL(resource.FinalURL)
	if err := candidate.progress.advance(NavigationPhaseParsingDocument); err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(navigationCtx, http.MethodGet, parsed.String(), nil)
	if err != nil {
		return fmt.Errorf("goheadless: create navigation request snapshot: %w", err)
	}
	req.Header = requestHeaders.Clone()
	resp := resourceHTTPResponseSnapshot(resource)
	req = resourceObserverRequest(req, resp, resource.ResponseRequestMetadataComplete)
	resp.Request = req

	p.notifyRequest(req, resp, body, navigationSeq)
	// An OnRequest callback may synchronously complete a replacement navigation.
	// In that case the replacement is already authoritative and the superseded
	// candidate must stop without surfacing its canceled parser context.
	p.navigation.mu.Lock()
	requestSuperseded := navigationSeq != p.navigation.sequence
	p.navigation.mu.Unlock()
	if requestSuperseded {
		return errors.New("goheadless: navigation superseded by a newer navigation")
	}
	// An observer may cancel the caller's context without starting a newer
	// navigation. Stop before entering a parser that may perform substantial work.
	if err := navigationCtx.Err(); err != nil {
		return p.navigationCancellationError(navigationSeq, parsed.Redacted(), err)
	}

	documentParser := p.pipeline.documentParser
	if documentParser == nil {
		documentParser = html5DocumentParser{}
	}
	finalURL := parsed
	if resource.FinalURL != nil {
		finalURL = resource.FinalURL
	}
	candidate.finalURL = cloneURL(finalURL)

	var doc *Document
	var parserExecution *parserScriptExecutionSession
	cssImportCache := make(map[string]string)
	cssImportSegmentsCache := make(map[string][]cssStylesheetSource)
	if resumable, ok := documentParser.(ResumableHTMLDocumentParser); ok {
		parserSession, sessionErr := resumable.NewSession(navigationCtx, strings.NewReader(string(body)))
		if supersededErr := p.navigationCandidateSupersededError(candidate); supersededErr != nil {
			return supersededErr
		}
		if sessionErr != nil {
			return fmt.Errorf("goheadless: create resumable HTML parser session: %w", sessionErr)
		}
		doc = parserSession.Document()
		if doc == nil {
			return errors.New("goheadless: resumable HTML parser returned an empty document")
		}
		doc.ensureStylesheetResources()
		parserExecution, err = p.newParserScriptExecutionSession(doc, finalURL, navigationSeq)
		if parserExecution != nil {
			candidate.runtimeOwner = parserExecution.owner
		}
		if supersededErr := p.navigationCandidateSupersededError(candidate); supersededErr != nil {
			return supersededErr
		}
		if err != nil {
			return fmt.Errorf("goheadless: initialize parser JavaScript session: %w", err)
		}
		processor := p.pipeline.stylesheetProcessor
		if processor == nil {
			processor = cssStylesheetProcessor{}
		}
		err = runParserBlockingScriptSession(
			navigationCtx, parserSession, finalURL,
			p.renderConfig.ViewportWidth, p.renderConfig.ViewportHeight,
			func(checkpointCtx context.Context, _ *Element, checkpoint ScriptResourceCheckpoint) error {
				return p.handleParserBlockingCheckpoint(checkpointCtx, checkpoint, parserExecution, candidate, navigationSeq, processor, cssImportCache, cssImportSegmentsCache)
			},
		)
		if supersededErr := p.navigationCandidateSupersededError(candidate); supersededErr != nil {
			return supersededErr
		}
		if err != nil {
			if navigationCtx.Err() != nil {
				return p.navigationCancellationError(navigationSeq, parsed.Redacted(), navigationCtx.Err())
			}
			return fmt.Errorf("goheadless: parse and execute parser-blocking scripts: %w", err)
		}
	} else {
		doc, err = documentParser.Parse(navigationCtx, strings.NewReader(string(body)))
		if supersededErr := p.navigationCandidateSupersededError(candidate); supersededErr != nil {
			return supersededErr
		}
		if err != nil {
			return fmt.Errorf("goheadless: parse HTML document: %w", err)
		}
	}
	if doc == nil {
		return errors.New("goheadless: HTML parser returned an empty document")
	}
	if parserExecution == nil {
		parserExecution, err = p.newParserScriptExecutionSession(doc, finalURL, navigationSeq)
		if parserExecution != nil {
			candidate.runtimeOwner = parserExecution.owner
		}
		if supersededErr := p.navigationCandidateSupersededError(candidate); supersededErr != nil {
			return supersededErr
		}
		if err != nil {
			return fmt.Errorf("goheadless: initialize JavaScript session: %w", err)
		}
	}

	candidate.document = doc
	if err := candidate.progress.advance(NavigationPhaseDiscoveringResources); err != nil {
		return err
	}
	candidate.resources = doc.DiscoverResourcesForViewport(finalURL, p.renderConfig.ViewportWidth, p.renderConfig.ViewportHeight)

	// Load external stylesheets before script preparation. CSS fetches share
	// the navigation budget and remain owned by this candidate transaction.
	var stylesheetRequests []ResourceRequest
	hasImageRequests := false
	hasPassiveMediaRequests := false
	hasModuleScriptRequests := false
	for _, request := range candidate.resources.Resources {
		switch request.Kind {
		case ResourceKindStylesheet:
			stylesheetRequests = append(stylesheetRequests, request)
		case ResourceKindImage:
			hasImageRequests = true
		case ResourceKindMedia, ResourceKindTextTrack:
			hasPassiveMediaRequests = true
		case ResourceKindModuleScript:
			hasModuleScriptRequests = true
		}
	}
	if len(stylesheetRequests) > 0 || hasImageRequests || hasPassiveMediaRequests || hasModuleScriptRequests {
		if err := candidate.progress.advance(NavigationPhaseLoadingResources); err != nil {
			return err
		}
	}
	processor := p.pipeline.stylesheetProcessor
	if processor == nil {
		processor = cssStylesheetProcessor{}
	}
	doc.ensureStylesheetResources()
	// Share imported stylesheet expansions across every stylesheet in this
	// navigation. Repeated @imports still occupy each source position, while
	// their network payload is fetched only once per canonical URL.
	if len(stylesheetRequests) > 0 {
		// Top-level stylesheets are independent network requests. Fetch them
		// through the bounded batch path, then parse and notify in discovery
		// order so CSS cascade order and observer ordering remain deterministic.
		pendingStylesheets := make([]ResourceRequest, 0, len(stylesheetRequests))
		pendingStylesheetRefs := make([]ResourceRequest, 0, len(stylesheetRequests))
		for _, stylesheet := range stylesheetRequests {
			if stylesheet.node != nil {
				if doc.hasParsedStylesheet(stylesheet.node) {
					continue
				}
			}
			if err := navigationCtx.Err(); err != nil {
				return p.navigationCancellationError(navigationSeq, parsed.Redacted(), err)
			}
			headers := make(http.Header)
			headers.Set("Accept", "text/css,*/*;q=0.1")
			request := ResourceRequest{
				URL: cloneURL(stylesheet.URL), Kind: ResourceKindStylesheet,
				Initiator: stylesheet.Initiator, Order: stylesheet.Order,
				Method: http.MethodGet, Header: headers, node: stylesheet.node,
			}
			pendingStylesheets = append(pendingStylesheets, request)
			pendingStylesheetRefs = append(pendingStylesheetRefs, stylesheet)
		}
		limit := p.pipeline.maxResourceBytes
		if limit <= 0 {
			limit = defaultMaxResourceBytes
		}
		results := fetchResourceBatch(navigationCtx, p.pipeline.fetcher, pendingStylesheets, limit, candidate.budget)
		defer closeResourceFetchResults(results)
		for i, result := range results {
			stylesheet := pendingStylesheetRefs[i]
			if err := p.navigationCandidateSupersededError(candidate); err != nil {
				return err
			}
			if err := navigationCtx.Err(); err != nil {
				return p.navigationCancellationError(navigationSeq, parsed.Redacted(), err)
			}
			if result.err != nil {
				return fmt.Errorf("goheadless: load stylesheet %s: %w", stylesheet.URL.Redacted(), result.err)
			}
			loaded := result.response
			if loaded == nil {
				return fmt.Errorf("goheadless: load stylesheet %s: resource loader returned an empty response", stylesheet.URL.Redacted())
			}
			request := &http.Request{Method: http.MethodGet, URL: cloneURL(stylesheet.URL), Header: pendingStylesheets[i].Header.Clone()}
			response := resourceHTTPResponseSnapshot(loaded)
			request = resourceObserverRequest(request, response, loaded.ResponseRequestMetadataComplete)
			response.Request = request
			p.notifyRequest(request, response, loaded.Body, navigationSeq)
			p.navigation.mu.Lock()
			requestSuperseded := navigationSeq != p.navigation.sequence
			p.navigation.mu.Unlock()
			if requestSuperseded {
				return p.navigationCancellationError(navigationSeq, parsed.Redacted(), context.Canceled)
			}
			if err := navigationCtx.Err(); err != nil {
				return p.navigationCancellationError(navigationSeq, parsed.Redacted(), err)
			}
			if loaded.StatusCode < http.StatusOK || loaded.StatusCode >= http.StatusMultipleChoices {
				return fmt.Errorf("goheadless: load stylesheet %s: unexpected HTTP status %d", stylesheet.URL.Redacted(), loaded.StatusCode)
			}
			finalStylesheetURL := loaded.FinalURL
			if finalStylesheetURL == nil {
				finalStylesheetURL = stylesheet.URL
			}
			source := string(loaded.Body)
			model, parseErr := processor.ParseStylesheet(navigationCtx, source, finalStylesheetURL)
			p.navigation.mu.Lock()
			parseSuperseded := navigationSeq != p.navigation.sequence
			p.navigation.mu.Unlock()
			if parseSuperseded {
				return p.navigationCancellationError(navigationSeq, parsed.Redacted(), context.Canceled)
			}
			if err := navigationCtx.Err(); err != nil {
				return p.navigationCancellationError(navigationSeq, parsed.Redacted(), err)
			}
			if parseErr != nil {
				return fmt.Errorf("goheadless: parse stylesheet %s: %w", finalStylesheetURL.Redacted(), parseErr)
			}
			if model == nil {
				return fmt.Errorf("goheadless: parse stylesheet %s: processor returned an empty model", finalStylesheetURL.Redacted())
			}
			rootKey := stylesheetURLKey(finalStylesheetURL)
			expandedSource, importErr := p.expandStylesheetImports(navigationCtx, source, finalStylesheetURL, navigationSeq, candidate.budget, processor, model, candidate, map[string]struct{}{rootKey: {}}, cssImportCache, cssImportSegmentsCache, 0, new(int))
			if importErr != nil {
				return importErr
			}
			if expandedSource != source {
				model, parseErr = processor.ParseStylesheet(navigationCtx, expandedSource, finalStylesheetURL)
				p.navigation.mu.Lock()
				expandedParseSuperseded := navigationSeq != p.navigation.sequence
				p.navigation.mu.Unlock()
				if expandedParseSuperseded {
					return p.navigationCancellationError(navigationSeq, parsed.Redacted(), context.Canceled)
				}
				if err := navigationCtx.Err(); err != nil {
					return p.navigationCancellationError(navigationSeq, parsed.Redacted(), err)
				}
				if parseErr != nil {
					return fmt.Errorf("goheadless: parse expanded stylesheet %s: %w", finalStylesheetURL.Redacted(), parseErr)
				}
				if model == nil {
					return fmt.Errorf("goheadless: parse expanded stylesheet %s: processor returned an empty model", finalStylesheetURL.Redacted())
				}
			}
			model.Href = cloneURL(finalStylesheetURL)
			model.Order = stylesheet.Order
			model.Source = expandedSource
			model.rules = cssRulesFromStylesheetSources(cssImportSegmentsCache[rootKey])
			candidate.stylesheets = append(candidate.stylesheets, model)
			candidate.loadedResources = append(candidate.loadedResources, loaded)
			results[i].response = nil
			if stylesheet.node != nil {
				doc.setExternalStylesheet(stylesheet.node, model.Source, model.rules, finalStylesheetURL)
			}
		}
	}

	// Parse embedded style blocks during navigation as well, so every active
	// stylesheet has a prepared rule model before script execution and commit.
	styleOrder := len(candidate.stylesheets)
	var embeddedStyleErr error
	walk(doc.root, func(node *xhtml.Node) {
		if node.Type != xhtml.ElementNode || node.Data != "style" || isInsideHTMLTemplate(node) {
			return
		}
		if doc.hasParsedStylesheet(node) {
			return
		}
		var source strings.Builder
		for child := node.FirstChild; child != nil; child = child.NextSibling {
			if child.Type == xhtml.TextNode {
				source.WriteString(child.Data)
			}
		}
		inlineSource := source.String()
		if !stylesheetMediaAppliesForViewport(attribute(node, "media"), p.renderConfig.ViewportWidth, p.renderConfig.ViewportHeight) {
			doc.setParsedStylesheet(node, nil, nil)
			return
		}
		model, parseErr := processor.ParseStylesheet(navigationCtx, inlineSource, finalURL)
		if supersededErr := p.navigationCandidateSupersededError(candidate); supersededErr != nil {
			embeddedStyleErr = supersededErr
			return
		}
		if parseErr != nil {
			embeddedStyleErr = fmt.Errorf("goheadless: parse embedded stylesheet: %w", parseErr)
			return
		}
		if model == nil {
			embeddedStyleErr = errors.New("goheadless: parse embedded stylesheet: processor returned an empty model")
			return
		}
		rootKey := stylesheetURLKey(finalURL)
		expandedSource, importErr := p.expandStylesheetImports(navigationCtx, inlineSource, finalURL, navigationSeq, candidate.budget, processor, model, candidate, map[string]struct{}{rootKey: {}}, cssImportCache, cssImportSegmentsCache, 0, new(int))
		if importErr != nil {
			embeddedStyleErr = fmt.Errorf("goheadless: expand embedded stylesheet imports: %w", importErr)
			return
		}
		if expandedSource != inlineSource {
			model, parseErr = processor.ParseStylesheet(navigationCtx, expandedSource, finalURL)
			if supersededErr := p.navigationCandidateSupersededError(candidate); supersededErr != nil {
				embeddedStyleErr = supersededErr
				return
			}
			if parseErr != nil {
				embeddedStyleErr = fmt.Errorf("goheadless: parse expanded embedded stylesheet: %w", parseErr)
				return
			}
			if model == nil {
				embeddedStyleErr = errors.New("goheadless: parse expanded embedded stylesheet: processor returned an empty model")
				return
			}
		}
		model.Href = cloneURL(finalURL)
		model.Order = styleOrder
		model.Source = expandedSource
		model.Inline = true
		model.rules = cssRulesFromStylesheetSources(cssImportSegmentsCache[rootKey])
		styleOrder++
		candidate.stylesheets = append(candidate.stylesheets, model)
		doc.setParsedStylesheet(node, model.rules, finalURL)
	})
	if embeddedStyleErr != nil {
		return embeddedStyleErr
	}

	// CSS @font-face URLs join the same bounded navigation resource pipeline
	// after every active stylesheet (including inline styles and imports) has
	// been parsed. Font decoding is isolated per resource: a bad font is a
	// non-fatal resource error and cannot invalidate the document candidate.
	fontRequests := discoverFontFaceResources(candidate.stylesheets, p.renderConfig.ViewportWidth, p.renderConfig.ViewportHeight)
	baseFontSet, baseFontSetErr := sfntFontSetForRenderConfig(p.baseRenderConfig)
	if baseFontSetErr != nil {
		candidate.resourceErrors = append(candidate.resourceErrors, fmt.Errorf("goheadless: inspect configured local fonts: %w", baseFontSetErr))
	}
	registeredFontFaces := make(map[int]struct{})
	attemptedFontURLs := make(map[string]struct{})
	localRegistrations, newlyRegisteredFaces := fontFaceLocalRegistrations(
		candidate.stylesheets, baseFontSet, registeredFontFaces, attemptedFontURLs,
		p.renderConfig.ViewportWidth, p.renderConfig.ViewportHeight,
	)
	candidate.fonts = append(candidate.fonts, localRegistrations...)
	for faceOrder := range newlyRegisteredFaces {
		registeredFontFaces[faceOrder] = struct{}{}
	}
	if len(fontRequests) > 0 {
		candidate.resources.Resources = append(candidate.resources.Resources, fontRequests...)
		limit := p.pipeline.maxResourceBytes
		if limit <= 0 {
			limit = defaultMaxResourceBytes
		}
		decodedFonts := make(map[string]*FontContainer)
		for {
			localRegistrations, newlyRegisteredFaces = fontFaceLocalRegistrations(
				candidate.stylesheets, baseFontSet, registeredFontFaces, attemptedFontURLs,
				p.renderConfig.ViewportWidth, p.renderConfig.ViewportHeight,
			)
			candidate.fonts = appendFirstSuccessfulFontFaceRegistrations(candidate.fonts, registeredFontFaces, localRegistrations)
			var fontRequest *ResourceRequest
			var eligibleFaces map[int]struct{}
			for i := range fontRequests {
				request := &fontRequests[i]
				key := stylesheetURLKey(request.URL)
				eligible := fontFaceEligibleForResource(
					candidate.stylesheets, request.URL, attemptedFontURLs, registeredFontFaces,
					p.renderConfig.ViewportWidth, p.renderConfig.ViewportHeight,
				)
				if len(eligible) == 0 {
					continue
				}
				if _, attempted := attemptedFontURLs[key]; attempted && decodedFonts[key] == nil {
					continue
				}
				fontRequest = request
				eligibleFaces = eligible
				break
			}
			if fontRequest == nil {
				break
			}
			if err := p.navigationCandidateSupersededError(candidate); err != nil {
				return err
			}
			if err := navigationCtx.Err(); err != nil {
				return p.navigationCancellationError(navigationSeq, parsed.Redacted(), err)
			}
			fontURL := cloneURL(fontRequest.URL)
			fontKey := stylesheetURLKey(fontURL)
			font := decodedFonts[fontKey]
			if font == nil {
				loaded, fetchErr := fetchResource(navigationCtx, p.pipeline.fetcher, *fontRequest, limit, candidate.budget)
				attemptedFontURLs[fontKey] = struct{}{}
				if fetchErr != nil {
					candidate.resourceErrors = append(candidate.resourceErrors, fmt.Errorf("goheadless: fetch font %s: %w", fontURL.Redacted(), fetchErr))
					continue
				}
				if loaded == nil {
					candidate.resourceErrors = append(candidate.resourceErrors, fmt.Errorf("goheadless: fetch font %s: resource loader returned an empty response", fontURL.Redacted()))
					continue
				}
				candidate.loadedResources = append(candidate.loadedResources, loaded)
				request := &http.Request{Method: http.MethodGet, URL: cloneURL(fontURL), Header: fontRequest.Header.Clone()}
				response := resourceHTTPResponseSnapshot(loaded)
				request = resourceObserverRequest(request, response, loaded.ResponseRequestMetadataComplete)
				response.Request = request
				p.notifyRequest(request, response, loaded.Body, navigationSeq)
				p.navigation.mu.Lock()
				fontRequestSuperseded := navigationSeq != p.navigation.sequence
				p.navigation.mu.Unlock()
				if fontRequestSuperseded {
					return p.navigationCancellationError(navigationSeq, parsed.Redacted(), context.Canceled)
				}
				if err := navigationCtx.Err(); err != nil {
					return p.navigationCancellationError(navigationSeq, parsed.Redacted(), err)
				}
				if loaded.StatusCode < http.StatusOK || loaded.StatusCode >= http.StatusMultipleChoices {
					candidate.resourceErrors = append(candidate.resourceErrors, fmt.Errorf("goheadless: fetch font %s: unexpected HTTP status %d", fontURL.Redacted(), loaded.StatusCode))
					continue
				}
				var parseErr error
				font, parseErr = ParseFontContainer(loaded.Body)
				if parseErr != nil {
					candidate.resourceErrors = append(candidate.resourceErrors, fmt.Errorf("goheadless: parse font %s: %w", fontURL.Redacted(), parseErr))
					continue
				}
				decodedFonts[fontKey] = font
			}
			registrations := fontFaceRegistrationsForResource(
				candidate.stylesheets, fontURL, font, p.renderConfig.ViewportWidth, p.renderConfig.ViewportHeight,
			)
			eligibleRegistrations := registrations[:0]
			for _, registration := range registrations {
				if _, eligible := eligibleFaces[registration.FaceOrder]; eligible {
					eligibleRegistrations = append(eligibleRegistrations, registration)
				}
			}
			candidate.fonts = appendFirstSuccessfulFontFaceRegistrations(candidate.fonts, registeredFontFaces, eligibleRegistrations)
			// Equivalent descriptors may be collapsed to one registration; all
			// eligible aliases are nevertheless resolved by this successful source.
			for faceOrder := range eligibleFaces {
				registeredFontFaces[faceOrder] = struct{}{}
			}
		}
	}

	// Discover CSS background images only after external, imported, and embedded
	// stylesheets have been prepared, so computed styles reflect the final cascade.
	for _, request := range doc.DiscoverBackgroundImageResources(finalURL) {
		candidate.resources.Resources = append(candidate.resources.Resources, request)
	}

	// Image bodies are independent host resources. Fetch them with bounded
	// parallelism when the loader explicitly supports concurrent requests, then
	// consume results in discovery order for stable page resource/callback ordering.
	var imageRequests []ResourceRequest
	var imageURLs []*url.URL
	for _, imageRequest := range candidate.resources.Resources {
		if imageRequest.Kind != ResourceKindImage {
			continue
		}
		imageURLs = append(imageURLs, cloneURL(imageRequest.URL))
		imageRequests = append(imageRequests, ResourceRequest{
			URL: cloneURL(imageRequest.URL), Kind: ResourceKindImage,
			Initiator: imageRequest.Initiator, Order: imageRequest.Order, node: imageRequest.node, nodes: append([]*xhtml.Node(nil), imageRequest.nodes...),
			Method: http.MethodGet,
			Header: http.Header{"Accept": []string{"image/avif,image/webp,image/apng,image/svg+xml,image/*,*/*;q=0.8"}},
		})
	}
	if len(imageRequests) > 0 {
		limit := p.pipeline.maxResourceBytes
		if limit <= 0 {
			limit = defaultMaxResourceBytes
		}
		results := fetchResourceBatch(navigationCtx, p.pipeline.fetcher, imageRequests, limit, candidate.budget)
		defer closeResourceFetchResults(results)
		for i, result := range results {
			if err := p.navigationCandidateSupersededError(candidate); err != nil {
				return err
			}
			if err := navigationCtx.Err(); err != nil {
				return p.navigationCancellationError(navigationSeq, parsed.Redacted(), err)
			}
			imageURL := imageURLs[i]
			if result.err != nil {
				candidate.resourceErrors = append(candidate.resourceErrors, fmt.Errorf("goheadless: fetch image %s: %w", imageURL.Redacted(), result.err))
				continue
			}
			loaded := result.response
			if loaded == nil {
				candidate.resourceErrors = append(candidate.resourceErrors, fmt.Errorf("goheadless: fetch image %s: resource loader returned an empty response", imageURL.Redacted()))
				continue
			}
			candidate.loadedResources = append(candidate.loadedResources, loaded)
			results[i].response = nil
			request := &http.Request{Method: http.MethodGet, URL: cloneURL(imageURL), Header: imageRequests[i].Header.Clone()}
			response := resourceHTTPResponseSnapshot(loaded)
			request = resourceObserverRequest(request, response, loaded.ResponseRequestMetadataComplete)
			response.Request = request
			p.notifyRequest(request, response, loaded.Body, navigationSeq)
			p.navigation.mu.Lock()
			imageRequestSuperseded := navigationSeq != p.navigation.sequence
			p.navigation.mu.Unlock()
			if imageRequestSuperseded {
				return p.navigationCancellationError(navigationSeq, parsed.Redacted(), context.Canceled)
			}
			if err := navigationCtx.Err(); err != nil {
				return p.navigationCancellationError(navigationSeq, parsed.Redacted(), err)
			}
			if loaded.StatusCode < http.StatusOK || loaded.StatusCode >= http.StatusMultipleChoices {
				candidate.resourceErrors = append(candidate.resourceErrors, fmt.Errorf("goheadless: fetch image %s: unexpected HTTP status %d", imageURL.Redacted(), loaded.StatusCode))
			}
			if loaded.StatusCode >= http.StatusOK && loaded.StatusCode < http.StatusMultipleChoices {
				decoded, decodeErr := DecodeRasterImage(loaded.Body)
				if decodeErr != nil {
					candidate.resourceErrors = append(candidate.resourceErrors, fmt.Errorf("goheadless: decode image %s: %w", imageURL.Redacted(), decodeErr))
					continue
				}
				nodes := imageRequests[i].nodes
				if len(nodes) == 0 && imageRequests[i].node != nil {
					nodes = []*xhtml.Node{imageRequests[i].node}
				}
				for _, imageNode := range nodes {
					if imageRequests[i].Initiator == "css-background-image" {
						doc.setBackgroundImageResource(imageNode, decoded)
					} else {
						doc.setImageResource(imageNode, decoded)
					}
				}
			}
		}
	}

	// Audio/video, text-track, and top-level module-script resources are fetched
	// as opaque host resources. Module dependencies and execution are not yet
	// implemented. This stage deliberately does not decode media, parse WebVTT,
	// create playback state, or evaluate module source. All requests share the
	// navigation byte budget and cancellation context, retain responses in
	// discovery order, and report failures through the non-fatal resource channel.
	var passiveRequests []ResourceRequest
	var passiveURLs []*url.URL
	moduleEntryKeys := make(map[string]struct{})
	for _, discovered := range candidate.resources.Resources {
		if discovered.Kind != ResourceKindMedia && discovered.Kind != ResourceKindTextTrack && discovered.Kind != ResourceKindModuleScript {
			continue
		}
		if discovered.Kind == ResourceKindModuleScript {
			key := stylesheetURLKey(discovered.URL)
			if _, exists := moduleEntryKeys[key]; exists {
				continue
			}
			moduleEntryKeys[key] = struct{}{}
		}
		accept := "*/*"
		switch discovered.Kind {
		case ResourceKindMedia:
			accept = "audio/*,video/*,*/*;q=0.1"
		case ResourceKindTextTrack:
			accept = "text/vtt,*/*;q=0.1"
		case ResourceKindModuleScript:
			accept = "text/javascript,application/javascript,*/*;q=0.1"
		}
		passiveURLs = append(passiveURLs, cloneURL(discovered.URL))
		passiveRequests = append(passiveRequests, ResourceRequest{
			URL: cloneURL(discovered.URL), Kind: discovered.Kind,
			Initiator: discovered.Initiator, Order: discovered.Order,
			node: discovered.node, nodes: append([]*xhtml.Node(nil), discovered.nodes...),
			Method: http.MethodGet,
			Header: http.Header{"Accept": []string{accept}},
		})
	}
	if candidate.moduleResources == nil {
		candidate.moduleResources = make(map[string]struct{})
	}
	for _, request := range passiveRequests {
		if request.Kind == ResourceKindModuleScript {
			candidate.moduleResources[stylesheetURLKey(request.URL)] = struct{}{}
		}
	}
	if len(passiveRequests) > 0 {
		limit := p.pipeline.maxResourceBytes
		if limit <= 0 {
			limit = defaultMaxResourceBytes
		}
		results := fetchResourceBatch(navigationCtx, p.pipeline.fetcher, passiveRequests, limit, candidate.budget)
		defer closeResourceFetchResults(results)
		for i, result := range results {
			if err := p.navigationCandidateSupersededError(candidate); err != nil {
				return err
			}
			if err := navigationCtx.Err(); err != nil {
				return p.navigationCancellationError(navigationSeq, parsed.Redacted(), err)
			}
			resourceURL := passiveURLs[i]
			if result.err != nil {
				candidate.resourceErrors = append(candidate.resourceErrors, fmt.Errorf("goheadless: load %s resource %s: %w", passiveRequests[i].Kind, resourceURL.Redacted(), result.err))
				continue
			}
			loaded := result.response
			if loaded == nil {
				candidate.resourceErrors = append(candidate.resourceErrors, fmt.Errorf("goheadless: load %s resource %s: resource loader returned an empty response", passiveRequests[i].Kind, resourceURL.Redacted()))
				continue
			}
			candidate.loadedResources = append(candidate.loadedResources, loaded)
			results[i].response = nil
			request := &http.Request{Method: http.MethodGet, URL: cloneURL(resourceURL), Header: passiveRequests[i].Header.Clone()}
			response := resourceHTTPResponseSnapshot(loaded)
			request = resourceObserverRequest(request, response, loaded.ResponseRequestMetadataComplete)
			response.Request = request
			p.notifyRequest(request, response, loaded.Body, navigationSeq)
			p.navigation.mu.Lock()
			passiveRequestSuperseded := navigationSeq != p.navigation.sequence
			p.navigation.mu.Unlock()
			if passiveRequestSuperseded {
				return p.navigationCancellationError(navigationSeq, parsed.Redacted(), context.Canceled)
			}
			if err := navigationCtx.Err(); err != nil {
				return p.navigationCancellationError(navigationSeq, parsed.Redacted(), err)
			}
			if loaded.StatusCode < http.StatusOK || loaded.StatusCode >= http.StatusMultipleChoices {
				// Recover the URL declared by the owning element. The discovered
				// request URL can already reflect a normalized/effective URL in
				// some navigation paths, but diagnostics must retain source identity.
				originalURL := cloneURL(resourceURL)
				declaredSource := ""
				if node := passiveRequests[i].node; node != nil {
					declaredSource = strings.TrimSpace(attributeValue(node, "src"))
					if declaredSource != "" {
						if declaredURL := resolveResourceURL(finalURL, declaredSource); declaredURL != nil {
							originalURL = declaredURL
						}
					}
				}
				diagnosticURL := resourceURL
				// Prefer whichever response URL records an actual redirect away
				// from the call-site URL. ResourceFetcher implementations may
				// retain the original URL in either FinalURL or Response.Request,
				// so neither metadata field is unconditionally authoritative.
				if loaded.FinalURL != nil {
					diagnosticURL = loaded.FinalURL
				}
				if loaded.Response != nil && loaded.Response.Request != nil && loaded.Response.Request.URL != nil &&
					(loaded.FinalURL == nil || loaded.FinalURL.String() == resourceURL.String()) {
					diagnosticURL = loaded.Response.Request.URL
				}
				diagnostic := fmt.Sprintf("goheadless: load %s resource %s: unexpected HTTP status %d", passiveRequests[i].Kind, diagnosticURL.Redacted(), loaded.StatusCode)
				if diagnosticURL.String() != originalURL.String() {
					diagnostic = fmt.Sprintf("goheadless: load %s resource %s (final URL %s): unexpected HTTP status %d", passiveRequests[i].Kind, originalURL.Redacted(), diagnosticURL.Redacted(), loaded.StatusCode)
				}
				candidate.resourceErrors = append(candidate.resourceErrors, errors.New(diagnostic))
			} else if passiveRequests[i].Kind == ResourceKindModuleScript {
				moduleURL := loaded.FinalURL
				if moduleURL == nil {
					moduleURL = resourceURL
				}
				if dependencyErr := p.loadStaticModuleDependencies(
					navigationCtx, string(loaded.Body), moduleURL, navigationSeq, candidate,
				); dependencyErr != nil {
					if navigationCtx.Err() != nil {
						return p.navigationCancellationError(navigationSeq, parsed.Redacted(), dependencyErr)
					}
					candidate.resourceErrors = append(candidate.resourceErrors,
						fmt.Errorf("goheadless: load module dependencies for %s: %w", moduleURL.Redacted(), dependencyErr))
				}
			}
		}
	}

	if len(candidate.stylesheets) > 0 {
		if err := candidate.progress.advance(NavigationPhaseComputingStyles); err != nil {
			return err
		}
	}
	if err := candidate.progress.advance(NavigationPhasePreparingScripts); err != nil {
		return err
	}
	owner, err := p.executeDocumentScripts(navigationCtx, doc, finalURL, navigationSeq, candidate, parserExecution)
	if err != nil {
		if navigationCtx.Err() != nil {
			return p.navigationCancellationError(navigationSeq, parsed.Redacted(), navigationCtx.Err())
		}
		return err
	}
	if err := candidate.waitForResourceTasks(navigationCtx); err != nil {
		return p.navigationCancellationError(navigationSeq, parsed.Redacted(), err)
	}
	if err := candidate.progress.advance(NavigationPhaseReadyToCommit); err != nil {
		return err
	}
	nextRenderConfig := p.baseRenderConfig
	if len(candidate.fonts) > 0 {
		sortSFNTFontRegistrations(candidate.fonts)
		if err := applySFNTFontRegistrations(&nextRenderConfig, candidate.fonts); err != nil {
			candidate.resourceErrors = append(candidate.resourceErrors, fmt.Errorf("goheadless: register CSS web fonts: %w", err))
			nextRenderConfig = p.baseRenderConfig
		}
	}
	p.navigation.mu.Lock()
	if navigationSeq != p.navigation.sequence {
		p.navigation.mu.Unlock()
		return errors.New("goheadless: navigation superseded by a newer navigation")
	}
	if historyMode == navigationHistoryTraverse {
		p.jsMu.Lock()
		validTarget := p.historyIndex == expectedIndex && targetIndex >= 0 && targetIndex < len(p.history) && p.history[targetIndex].url == rawURL
		p.jsMu.Unlock()
		if !validTarget {
			p.navigation.mu.Unlock()
			return errors.New("goheadless: session history changed during traversal")
		}
	}
	if err := navigationCtx.Err(); err != nil {
		p.navigation.mu.Unlock()
		return p.navigationCancellationError(navigationSeq, parsed.Redacted(), err)
	}
	p.jsMu.Lock()
	p.renderConfig = nextRenderConfig
	p.ownerMu.Lock()
	previousOwner := p.jsOwner
	p.jsOwner = owner
	p.ownerMu.Unlock()
	previousDocument := p.document
	p.document = doc
	if previousDocument != nil && previousDocument != doc {
		previousDocument.setMutationObserver(nil)
	}
	if p.mainFrame == nil {
		p.mainFrame = &Frame{page: p}
	}
	p.mainFrame.origin = cloneURL(finalURL)
	p.current = finalURL
	if historyMode == navigationHistoryTraverse {
		p.historyIndex = targetIndex
		p.history[targetIndex].url = finalURL.String()
	} else {
		p.commitHistoryEntry(finalURL.String(), historyMode)
	}
	p.jsGeneration = navigationSeq
	// Keep frame reconciliation on a dedicated mutation hook. The parser
	// session's onChange hook may defer observer delivery while its Runtime
	// owner is executing, but iframe detachment must invalidate child work at
	// the DOM mutation boundary.
	doc.setMutationObserver(func() { p.reconcileFrameTreeAfterDOMMutation(doc) })
	retiredFrames := p.syncFrameTreeLocked(doc)
	p.status = resource.StatusCode
	p.headers = resource.Header.Clone()
	p.resources = cloneResourceResponses(candidate.loadedResources)
	p.resourceErrors = cloneResourceErrors(candidate.resourceErrors)
	p.jsMu.Unlock()
	p.navigation.mu.Unlock()
	// The new Document is now committed and visible. Retiring detached child
	// navigations may wait for their per-Frame navigation locks, so it must not
	// hold the Page navigation lock and delay this commit boundary.
	cancelDetachedFrameNavigations(retiredFrames)
	if previousOwner != nil && previousOwner != owner {
		previousOwner.close()
	}
	if err := candidate.progress.advance(NavigationPhaseCommitted); err != nil {
		return err
	}
	p.emitPageLifecycleEvent(PageLifecycleEvent{Type: PageLifecycleDOMContentLoaded, NavigationID: navigationSeq, URL: finalURL.String()})
	// Publish parser-time DOM mutations only after the candidate becomes active.
	// The parser session owns the Document.onChange hook; no second Page
	// observer is installed for this committed Document.
	parserExecution.commitChanges()
	// The parser session already wires Document.onChange to Page.notifyChange.
	// Installing a second mutation observer here would dispatch every active
	// document mutation twice.
	// OnChange callbacks, Page.Close, or a newer navigation may retire this
	// committed realm while the previous Runtime owner is shutting down. The
	// commit remains successful, but retired realms must not receive load work.
	if !p.navigationOwnerIsActive(doc, owner, navigationSeq) {
		return nil
	}
	loadContext, cancelLoad := context.WithTimeout(context.Background(), scriptExecutionLimit)
	loadErr := parserExecution.dispatchLifecycleEvent(loadContext, "window", "load", "complete")
	cancelLoad()
	if loadErr != nil {
		if !p.navigationOwnerIsActive(doc, owner, navigationSeq) {
			return nil
		}
		return fmt.Errorf("goheadless: dispatch window load: %w", loadErr)
	}
	if !p.navigationOwnerIsActive(doc, owner, navigationSeq) {
		return nil
	}
	p.emitPageLifecycleEvent(PageLifecycleEvent{Type: PageLifecycleLoadCompleted, NavigationID: navigationSeq, URL: finalURL.String()})
	p.notifyLoad(doc)
	return nil
}

const maxCSSImportDepth = 16
const maxCSSImportCount = 128

func stylesheetURLKey(value *url.URL) string {
	if value == nil {
		return ""
	}
	copy := cloneURL(value)
	copy.Fragment = ""
	return copy.String()
}

// handleParserBlockingCheckpoint prepares all dependencies for one yielded
// parser-blocking script, then executes it in the navigation's persistent realm.
// It is candidate-owned and intentionally runs on the navigation goroutine.
func (p *Page) handleParserBlockingCheckpoint(
	ctx context.Context,
	checkpoint ScriptResourceCheckpoint,
	session *parserScriptExecutionSession,
	candidate *navigationCandidate,
	navigationSeq uint64,
	processor StylesheetProcessor,
	cssImportCache map[string]string,
	cssImportSegmentsCaches ...map[string][]cssStylesheetSource,
) error {
	// Keep the source-segment cache optional for direct callers and older
	// internal tests; navigation paths pass the shared cache explicitly.
	var cssImportSegmentsCache map[string][]cssStylesheetSource
	if len(cssImportSegmentsCaches) > 0 {
		cssImportSegmentsCache = cssImportSegmentsCaches[0]
	}
	if cssImportSegmentsCache == nil {
		cssImportSegmentsCache = make(map[string][]cssStylesheetSource)
	}
	if p == nil || candidate == nil || session == nil || session.document == nil {
		return errors.New("goheadless: parser checkpoint handler is not initialized")
	}
	if ctx == nil {
		return errors.New("goheadless: parser checkpoint context must not be nil")
	}
	if p.pipeline.fetcher == nil {
		return errors.New("goheadless: parser checkpoint resource loader is not initialized")
	}
	if session.baseURL == nil {
		return errors.New("goheadless: parser checkpoint base URL must not be nil")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if processor == nil {
		processor = cssStylesheetProcessor{}
	}
	doc := session.document
	doc.ensureStylesheetResources()
	if cssImportCache == nil {
		cssImportCache = make(map[string]string)
	}

	// Inline style elements encountered before this parser pause participate in
	// the cascade even though the parser has not built the remainder of the DOM.
	for _, stylesheet := range checkpoint.Stylesheets {
		if err := ctx.Err(); err != nil {
			return err
		}
		if stylesheet.URL == nil {
			return errors.New("goheadless: blocking stylesheet URL must not be nil")
		}
		if stylesheet.node != nil {
			if doc.hasParsedStylesheet(stylesheet.node) {
				continue
			}
		}
		headers := make(http.Header)
		headers.Set("Accept", "text/css,*/*;q=0.1")
		limit := p.pipeline.maxResourceBytes
		if limit <= 0 {
			limit = defaultMaxResourceBytes
		}
		loaded, err := fetchResource(ctx, p.pipeline.fetcher, ResourceRequest{
			URL: cloneURL(stylesheet.URL), Kind: ResourceKindStylesheet,
			Initiator: stylesheet.Initiator, Order: stylesheet.Order,
			Method: http.MethodGet, Header: headers, node: stylesheet.node,
		}, limit, candidate.budget)
		if err != nil {
			if ctx.Err() != nil {
				return p.navigationCancellationError(navigationSeq, session.baseURL.Redacted(), ctx.Err())
			}
			return fmt.Errorf("goheadless: load blocking stylesheet %s: %w", stylesheet.URL.Redacted(), err)
		}
		if loaded == nil {
			return fmt.Errorf("goheadless: load blocking stylesheet %s: resource loader returned an empty response", stylesheet.URL.Redacted())
		}
		p.notifyLoadedResource(loaded, stylesheet.URL, headers, navigationSeq)
		if err := p.navigationCandidateSupersededError(candidate); err != nil {
			return err
		}
		if err := ctx.Err(); err != nil {
			return p.navigationCancellationError(navigationSeq, session.baseURL.Redacted(), err)
		}
		if loaded.StatusCode < http.StatusOK || loaded.StatusCode >= http.StatusMultipleChoices {
			return fmt.Errorf("goheadless: load blocking stylesheet %s: unexpected HTTP status %d", stylesheet.URL.Redacted(), loaded.StatusCode)
		}
		finalURL := loaded.FinalURL
		if finalURL == nil {
			finalURL = stylesheet.URL
		}
		source := string(loaded.Body)
		model, err := processor.ParseStylesheet(ctx, source, finalURL)
		if supersededErr := p.navigationCandidateSupersededError(candidate); supersededErr != nil {
			return supersededErr
		}
		if err != nil {
			return fmt.Errorf("goheadless: parse blocking stylesheet %s: %w", finalURL.Redacted(), err)
		}
		if model == nil {
			return fmt.Errorf("goheadless: parse blocking stylesheet %s: processor returned an empty model", finalURL.Redacted())
		}
		rootKey := stylesheetURLKey(finalURL)
		expanded, err := p.expandStylesheetImports(ctx, source, finalURL, navigationSeq, candidate.budget, processor, model, candidate, map[string]struct{}{rootKey: {}}, cssImportCache, cssImportSegmentsCache, 0, new(int))
		if err != nil {
			return err
		}
		if expanded != source {
			model, err = processor.ParseStylesheet(ctx, expanded, finalURL)
			if supersededErr := p.navigationCandidateSupersededError(candidate); supersededErr != nil {
				return supersededErr
			}
			if err != nil {
				return fmt.Errorf("goheadless: parse expanded blocking stylesheet %s: %w", finalURL.Redacted(), err)
			}
			if model == nil {
				return fmt.Errorf("goheadless: parse expanded blocking stylesheet %s: processor returned an empty model", finalURL.Redacted())
			}
		}
		model.Href, model.Order, model.Source = cloneURL(finalURL), stylesheet.Order, expanded
		model.rules = cssRulesFromStylesheetSources(cssImportSegmentsCache[rootKey])
		candidate.stylesheets = append(candidate.stylesheets, model)
		if stylesheet.node != nil {
			doc.setExternalStylesheet(stylesheet.node, expanded, model.rules, finalURL)
		}
		candidate.loadedResources = append(candidate.loadedResources, loaded)
	}

	// Process preceding inline style blocks after the external stylesheet
	// dependencies for this checkpoint, matching the legacy pipeline's cascade
	// ordering while retaining parser-boundary visibility.
	if err := p.prepareInlineStylesBeforeParserScript(ctx, checkpoint.Script.node, doc, session.baseURL, navigationSeq, candidate, processor, cssImportCache, cssImportSegmentsCache); err != nil {
		return err
	}

	record := checkpoint.Script
	script := pageScript{node: record.node}
	source := record.InlineSource
	if record.External {
		if checkpoint.ExternalScript == nil || checkpoint.ExternalScript.URL == nil {
			return fmt.Errorf("goheadless: external parser-blocking script %d has no resource request", record.Order)
		}
		remaining := int64(maxTotalScriptBytes - session.totalBytes)
		if remaining <= 0 {
			return fmt.Errorf("%w: total script source exceeds the configured size limit", errScriptSourceBudgetExceeded)
		}
		var sourceURL string
		var err error
		source, sourceURL, err = p.fetchScriptForCandidateWithLimit(ctx, checkpoint.ExternalScript.URL, navigationSeq, candidate.budget, candidate, remaining)
		if err != nil {
			// A parser-blocking external script is part of the candidate's
			// ordered parse transaction. An unsuccessful HTTP response aborts
			// that candidate; async scripts retain their element-level recovery.
			if errors.Is(err, errScriptHTTPStatus) {
				status := strings.TrimSpace(strings.TrimPrefix(err.Error(), errScriptHTTPStatus.Error()+":"))
				return fmt.Errorf("goheadless: load script %s (parser-blocking): unexpected HTTP status %s: %w", checkpoint.ExternalScript.URL.Redacted(), status, err)
			}
			if reportErr := session.reportRecoverableScriptFailure(ctx, script, err); reportErr != nil {
				return fmt.Errorf("goheadless: load parser-blocking script %s: %w", checkpoint.ExternalScript.URL.Redacted(), reportErr)
			}
			return nil
		}
		if parsed, parseErr := url.Parse(sourceURL); parseErr == nil {
			record.SourceURL = parsed
		}
	}
	if err := session.Execute(ctx, candidate, record, source); err != nil {
		// Script execution exceptions fail this navigation candidate. Only
		// resource-loading failures are isolated to an individual script element.
		return fmt.Errorf("goheadless: execute parser-blocking script %d: %w", record.Order, err)
	}
	return nil
}

func (p *Page) prepareInlineStylesBeforeParserScript(
	ctx context.Context, stop *xhtml.Node, doc *Document, baseURL *url.URL,
	navigationSeq uint64, candidate *navigationCandidate, processor StylesheetProcessor,
	cssImportCache map[string]string,
	cssImportSegmentsCache map[string][]cssStylesheetSource,
) error {
	if stop == nil || doc == nil {
		return nil
	}
	if cssImportCache == nil {
		cssImportCache = make(map[string]string)
	}
	if cssImportSegmentsCache == nil {
		cssImportSegmentsCache = make(map[string][]cssStylesheetSource)
	}
	var walkUntil func(*xhtml.Node) (bool, error)
	walkUntil = func(node *xhtml.Node) (bool, error) {
		if err := ctx.Err(); err != nil {
			return false, err
		}
		if node == nil {
			return false, nil
		}
		if node == stop {
			return true, nil
		}
		if node.Type == xhtml.ElementNode && node.Data == "style" && !isInsideHTMLTemplate(node) {
			if !doc.hasParsedStylesheet(node) {
				if !stylesheetMediaAppliesForViewport(attribute(node, "media"), p.renderConfig.ViewportWidth, p.renderConfig.ViewportHeight) {
					doc.setParsedStylesheet(node, nil, nil)
				} else {
					var source strings.Builder
					for child := node.FirstChild; child != nil; child = child.NextSibling {
						if child.Type == xhtml.TextNode {
							source.WriteString(child.Data)
						}
					}
					text := source.String()
					model, err := processor.ParseStylesheet(ctx, text, baseURL)
					if err != nil {
						return false, fmt.Errorf("goheadless: parse preceding inline stylesheet: %w", err)
					}
					if model == nil {
						return false, errors.New("goheadless: parse preceding inline stylesheet: processor returned an empty model")
					}
					rootKey := stylesheetURLKey(baseURL)
					expanded, err := p.expandStylesheetImports(ctx, text, baseURL, navigationSeq, candidate.budget, processor, model, candidate, map[string]struct{}{rootKey: {}}, cssImportCache, cssImportSegmentsCache, 0, new(int))
					if err != nil {
						return false, err
					}
					if expanded != text {
						model, err = processor.ParseStylesheet(ctx, expanded, baseURL)
						if err != nil {
							return false, fmt.Errorf("goheadless: parse expanded preceding inline stylesheet: %w", err)
						}
						if model == nil {
							return false, errors.New("goheadless: parse expanded preceding inline stylesheet: processor returned an empty model")
						}
					}
					model.Href, model.Order, model.Source, model.Inline = cloneURL(baseURL), len(candidate.stylesheets), expanded, true
					model.rules = cssRulesFromStylesheetSources(cssImportSegmentsCache[rootKey])
					candidate.stylesheets = append(candidate.stylesheets, model)
					doc.setParsedStylesheet(node, model.rules, baseURL)
				}
			}
		}
		for child := node.FirstChild; child != nil; child = child.NextSibling {
			if found, err := walkUntil(child); err != nil || found {
				return found, err
			}
		}
		return false, nil
	}
	_, err := walkUntil(doc.root)
	return err
}

// resourceHTTPResponseSnapshot makes the top-level ResourceResponse fields
// authoritative while preserving protocol metadata supplied by an optional
// net/http snapshot. This keeps observers consistent with the body and status
// used by the page pipeline.
func resourceHTTPResponseSnapshot(resource *ResourceResponse) *http.Response {
	if resource == nil {
		return nil
	}
	var response http.Response
	if resource.Response != nil {
		response = *resource.Response
		response.Header = cloneHTTPHeader(resource.Response.Header)
		response.Trailer = cloneHTTPHeader(resource.Response.Trailer)
		response.TransferEncoding = append([]string(nil), resource.Response.TransferEncoding...)
	}
	response.StatusCode = resource.StatusCode
	response.Status = fmt.Sprintf("%d", resource.StatusCode)
	if statusText := http.StatusText(resource.StatusCode); statusText != "" {
		response.Status += " " + statusText
	}
	response.Header = resource.Header.Clone()
	if response.Header == nil {
		response.Header = make(http.Header)
	}
	response.Body = io.NopCloser(bytes.NewReader(resource.Body))
	response.ContentLength = int64(len(resource.Body))
	finalURL := resource.FinalURL
	if finalURL == nil {
		finalURL = resource.Request.URL
	}
	method := resource.Request.Method
	if method == "" {
		method = http.MethodGet
	}
	var responseRequest http.Request
	if response.Request != nil {
		responseRequest = *response.Request
	}
	if !resource.ResponseRequestMetadataComplete {
		// The ResourceRequest is the canonical call-site method. A custom
		// fetcher's partial Response.Request may contain unrelated defaults.
		responseRequest.Method = method
		if len(responseRequest.Header) == 0 && resource.Request.Header != nil {
			responseRequest.Header = resource.Request.Header.Clone()
		}
	}
	responseRequest.URL = cloneURL(finalURL)
	response.Request = &responseRequest
	return &response
}

// resourceObserverRequest keeps the call-site URL when a custom fetcher
// supplies an incomplete response request. A complete response request wins
// because it identifies the request that actually produced the response.
// When responseRequestMetadataComplete is true, even an empty header map is
// authoritative and must not be filled from the original call-site request.
func resourceObserverRequest(fallback *http.Request, response *http.Response, responseRequestMetadataComplete bool) *http.Request {
	if response == nil || response.Request == nil || response.Request.URL == nil {
		return fallback
	}
	// Response.Request supplies the effective URL after redirects, but custom
	// fetchers may provide only that URL. Preserve known call-site metadata
	// instead of exposing an otherwise incomplete request to observers.
	request := cloneRequestSnapshot(response.Request)
	if fallback != nil {
		if request.Method == "" && !responseRequestMetadataComplete {
			request.Method = fallback.Method
		}
		if !responseRequestMetadataComplete && len(request.Header) == 0 && len(fallback.Header) > 0 {
			request.Header = fallback.Header.Clone()
		}
	}
	return request
}

// notifyLoadedResource normalizes response snapshots before invoking the
// existing request observer path, matching other navigation subresource loads.
func (p *Page) notifyLoadedResource(loaded *ResourceResponse, requestURL *url.URL, headers http.Header, navigationSeq uint64) {
	request := &http.Request{Method: http.MethodGet, URL: cloneURL(requestURL), Header: headers.Clone()}
	response := resourceHTTPResponseSnapshot(loaded)
	request = resourceObserverRequest(request, response, loaded.ResponseRequestMetadataComplete)
	response.Request = request
	p.notifyRequest(request, response, loaded.Body, navigationSeq)
}

// expandStylesheetImports resolves and fetches applicable @imports before the
// containing stylesheet, preserving CSS source order and sharing navigation limits.
type cssStylesheetSource struct {
	source string
	url    *url.URL
}

func cloneCSSStylesheetSources(sources []cssStylesheetSource) []cssStylesheetSource {
	result := make([]cssStylesheetSource, len(sources))
	for i, source := range sources {
		result[i] = cssStylesheetSource{source: source.source, url: cloneURL(source.url)}
	}
	return result
}

func cssRulesFromStylesheetSources(sources []cssStylesheetSource) []cssRule {
	var rules []cssRule
	for _, source := range sources {
		parsed := parseCSS(source.source, len(rules))
		for i := range parsed {
			parsed[i].sourceURL = cloneURL(source.url)
		}
		rules = append(rules, parsed...)
	}
	return rules
}

func (p *Page) expandStylesheetImports(ctx context.Context, source string, baseURL *url.URL, navigationSeq uint64, budget *ResourceBudget, processor StylesheetProcessor, parsed *StylesheetModel, candidate *navigationCandidate, ancestors map[string]struct{}, cache map[string]string, segmentsCache map[string][]cssStylesheetSource, depth int, count *int) (string, error) {
	if err := p.navigationCandidateSupersededError(candidate); err != nil {
		return "", err
	}
	if err := ctx.Err(); err != nil {
		return "", p.navigationCandidateCancellationError(candidate, navigationSeq, baseURL.Redacted(), err)
	}
	if depth > maxCSSImportDepth {
		return "", fmt.Errorf("goheadless: CSS @import nesting exceeds limit %d", maxCSSImportDepth)
	}

	if processor == nil || isNilStylesheetProcessor(processor) {
		return "", errors.New("goheadless: CSS import expansion requires a stylesheet processor")
	}
	// The configured processor owns stylesheet syntax interpretation,
	// including the @import list. Do not silently fall back to the built-in
	// prelude scanner here: doing so would make custom parser implementations
	// observable for parsing but ineffective for resource discovery.
	if parsed == nil {
		var parseErr error
		parsed, parseErr = processor.ParseStylesheet(ctx, source, baseURL)
		if parseErr != nil {
			if ctx.Err() != nil {
				return "", p.navigationCandidateCancellationError(candidate, navigationSeq, baseURL.Redacted(), ctx.Err())
			}
			return "", fmt.Errorf("goheadless: inspect CSS imports in %s: %w", baseURL.Redacted(), parseErr)
		}
	}
	if err := p.navigationCandidateSupersededError(candidate); err != nil {
		return "", err
	}
	if err := ctx.Err(); err != nil {
		return "", p.navigationCandidateCancellationError(candidate, navigationSeq, baseURL.Redacted(), err)
	}
	if parsed == nil {
		return "", fmt.Errorf("goheadless: inspect CSS imports in %s: stylesheet processor returned an empty model", baseURL.Redacted())
	}
	imports := append([]CSSImport(nil), parsed.Imports...)
	type importPlan struct {
		resolved     *url.URL
		key          string
		requestIndex int
		skip         bool
	}
	plans := make([]importPlan, len(imports))
	requests := make([]ResourceRequest, 0, len(imports))
	pendingByKey := make(map[string]int, len(imports))
	headers := make(http.Header)
	headers.Set("Accept", "text/css,*/*;q=0.1")
	limit := p.pipeline.maxResourceBytes
	if limit <= 0 {
		limit = defaultMaxResourceBytes
	}

	// Discover all independent imports at this level before fetching. Nested
	// imports are discovered only after their parent stylesheet is parsed.
	for i, imported := range imports {
		if !stylesheetMediaAppliesForViewport(imported.Media, p.renderConfig.ViewportWidth, p.renderConfig.ViewportHeight) {
			plans[i].skip = true
			continue
		}
		resolved := resolveResourceURL(baseURL, imported.URL)
		if resolved == nil || (resolved.Scheme != "http" && resolved.Scheme != "https") {
			plans[i].skip = true
			continue
		}
		key := stylesheetURLKey(resolved)
		if _, cyclic := ancestors[key]; cyclic {
			plans[i].skip = true
			continue
		}
		plans[i].resolved = resolved
		plans[i].key = key
		plans[i].requestIndex = -1
		// The nesting limit applies to every applicable @import edge, even
		// when its stylesheet expansion is already cached. Cache reuse must
		// not let a deeply nested import bypass the resource safety limit.
		if depth >= maxCSSImportDepth {
			return "", fmt.Errorf("goheadless: CSS @import nesting exceeds limit %d", maxCSSImportDepth)
		}
		if _, ok := cache[key]; ok {
			continue
		}
		if index, ok := pendingByKey[key]; ok {
			plans[i].requestIndex = index
			continue
		}
		(*count)++
		if *count > maxCSSImportCount {
			return "", fmt.Errorf("goheadless: CSS @import count exceeds limit %d", maxCSSImportCount)
		}
		requestIndex := len(requests)
		pendingByKey[key] = requestIndex
		plans[i].requestIndex = requestIndex
		requests = append(requests, ResourceRequest{
			URL: cloneURL(resolved), Kind: ResourceKindStylesheet, Initiator: "css-import",
			Method: http.MethodGet, Header: headers.Clone(),
		})
	}

	// Child-frame observers can synchronously supersede their navigation.
	// Fetch those imports one at a time so cancellation is observed before a
	// later sibling is issued. Main-frame navigation retains parallel sibling
	// fetching, since it does not have the child-frame observer sequence gate.
	results := fetchResourceBatch(ctx, p.pipeline.fetcher, requests[:0], limit, budget)
	serialChildImports := candidate != nil && candidate.observerFrame != nil
	if !serialChildImports {
		results = fetchResourceBatch(ctx, p.pipeline.fetcher, requests, limit, budget)
	}
	// Keep every fetched response in this local result slice until ownership
	// is explicitly transferred to the navigation candidate. The deferred
	// cleanup observes the final slice length, including serial child-frame
	// batches appended below.
	defer func() { closeResourceFetchResults(results) }()
	// Keep an indexed read view for expansion after transferring ownership.
	// Clearing result slots prevents local cleanup from closing candidate-owned
	// bodies, but the second pass still needs the retained response snapshots.
	loadedResponses := make([]*ResourceResponse, len(requests))
	for i := range requests {
		if err := p.navigationCandidateSupersededError(candidate); err != nil {
			return "", err
		}
		if serialChildImports {
			if err := ctx.Err(); err != nil {
				return "", p.navigationCandidateCancellationError(candidate, navigationSeq, baseURL.Redacted(), err)
			}
			batch := fetchResourceBatch(ctx, p.pipeline.fetcher, requests[i:i+1], limit, budget)
			if err := p.navigationCandidateSupersededError(candidate); err != nil {
				// The serial batch is still local: it has not been appended to
				// results, so the deferred result cleanup cannot see its response.
				closeResourceFetchResults(batch)
				return "", err
			}
			if err := ctx.Err(); err != nil {
				closeResourceFetchResults(batch)
				return "", p.navigationCandidateCancellationError(candidate, navigationSeq, baseURL.Redacted(), err)
			}
			if len(batch) == 0 {
				return "", fmt.Errorf("goheadless: CSS import %s: resource loader returned no fetch result", requests[i].URL.Redacted())
			}
			results = append(results, batch[0])
		}
		result := results[i]
		if result.err != nil || result.response == nil {
			continue
		}
		loaded := result.response
		loadedResponses[i] = loaded
		if candidate != nil {
			candidate.loadedResources = append(candidate.loadedResources, loaded)
			// The candidate now owns this response. Clearing the result slot
			// makes the deferred local cleanup safe on every recursive exit.
			results[i].response = nil
		}
		if err := p.navigationCandidateSupersededError(candidate); err != nil {
			return "", err
		}
		request := &http.Request{Method: http.MethodGet, URL: cloneURL(requests[i].URL), Header: requests[i].Header.Clone()}
		response := resourceHTTPResponseSnapshot(loaded)
		request = resourceObserverRequest(request, response, loaded.ResponseRequestMetadataComplete)
		response.Request = request
		if candidate != nil && candidate.observerFrame != nil {
			p.notifyFrameRequest(request, response, loaded.Body, candidate.observerFrame, candidate.observerSequence)
		} else {
			p.notifyRequest(request, response, loaded.Body, navigationSeq)
		}
		if err := p.navigationCandidateSupersededError(candidate); err != nil {
			return "", err
		}
		if err := ctx.Err(); err != nil {
			return "", p.navigationCandidateCancellationError(candidate, navigationSeq, baseURL.Redacted(), err)
		}
	}
	var expanded strings.Builder
	var expandedSegments []cssStylesheetSource
	for _, plan := range plans {
		if plan.skip {
			continue
		}
		if err := p.navigationCandidateSupersededError(candidate); err != nil {
			return "", err
		}
		if err := ctx.Err(); err != nil {
			return "", p.navigationCandidateCancellationError(candidate, navigationSeq, baseURL.Redacted(), err)
		}
		// A preceding duplicate import may already have populated the cache.
		if cached, ok := cache[plan.key]; ok {
			expanded.WriteString(cached)
			expandedSegments = append(expandedSegments, cloneCSSStylesheetSources(segmentsCache[plan.key])...)
			expanded.WriteString("\n")
			continue
		}
		if plan.requestIndex < 0 || plan.requestIndex >= len(results) {
			return "", fmt.Errorf("goheadless: CSS import %s has no fetched result", plan.resolved.Redacted())
		}
		result := results[plan.requestIndex]
		if result.err != nil {
			if ctx.Err() != nil {
				return "", p.navigationCandidateCancellationError(candidate, navigationSeq, baseURL.Redacted(), ctx.Err())
			}
			return "", fmt.Errorf("goheadless: load CSS import %s: %w", plan.resolved.Redacted(), result.err)
		}
		loaded := loadedResponses[plan.requestIndex]
		if loaded == nil {
			return "", fmt.Errorf("goheadless: load CSS import %s: resource loader returned an empty response", plan.resolved.Redacted())
		}
		// Successful responses were retained and reported in the ordered
		// observer pass above. Stop parsing if that pass canceled navigation.
		if err := ctx.Err(); err != nil {
			return "", p.navigationCandidateCancellationError(candidate, navigationSeq, baseURL.Redacted(), err)
		}
		if loaded.StatusCode < http.StatusOK || loaded.StatusCode >= http.StatusMultipleChoices {
			return "", fmt.Errorf("goheadless: load CSS import %s: unexpected HTTP status %d", plan.resolved.Redacted(), loaded.StatusCode)
		}
		finalURL := loaded.FinalURL
		if finalURL == nil {
			finalURL = plan.resolved
		}
		finalKey := stylesheetURLKey(finalURL)
		if _, cyclic := ancestors[finalKey]; cyclic {
			cache[plan.key] = ""
			continue
		}
		// Different request URLs may redirect to the same canonical stylesheet.
		// Reuse the canonical expansion rather than parsing it and traversing its
		// nested imports again; the alias itself still had to be fetched to learn
		// its redirect target.
		if cached, ok := cache[finalKey]; ok {
			cache[plan.key] = cached
			segmentsCache[plan.key] = cloneCSSStylesheetSources(segmentsCache[finalKey])
			expandedSegments = append(expandedSegments, cloneCSSStylesheetSources(segmentsCache[finalKey])...)
			expanded.WriteString(cached)
			expanded.WriteString("\n")
			continue
		}
		model, parseErr := processor.ParseStylesheet(ctx, string(loaded.Body), finalURL)
		if err := p.navigationCandidateSupersededError(candidate); err != nil {
			return "", err
		}
		if parseErr != nil {
			if ctx.Err() != nil {
				return "", p.navigationCandidateCancellationError(candidate, navigationSeq, baseURL.Redacted(), ctx.Err())
			}
			return "", fmt.Errorf("goheadless: parse CSS import %s: %w", finalURL.Redacted(), parseErr)
		}
		if err := ctx.Err(); err != nil {
			return "", p.navigationCandidateCancellationError(candidate, navigationSeq, baseURL.Redacted(), err)
		}
		if model == nil {
			return "", fmt.Errorf("goheadless: parse CSS import %s: processor returned an empty model", finalURL.Redacted())
		}
		nextAncestors := make(map[string]struct{}, len(ancestors)+2)
		for ancestor := range ancestors {
			nextAncestors[ancestor] = struct{}{}
		}
		nextAncestors[plan.key] = struct{}{}
		nextAncestors[finalKey] = struct{}{}
		nested, nestedErr := p.expandStylesheetImports(ctx, model.Source, finalURL, navigationSeq, budget, processor, model, candidate, nextAncestors, cache, segmentsCache, depth+1, count)
		if nestedErr != nil {
			return "", nestedErr
		}
		cache[plan.key] = nested
		cache[finalKey] = nested
		segmentsCache[plan.key] = cloneCSSStylesheetSources(segmentsCache[finalKey])
		expandedSegments = append(expandedSegments, cloneCSSStylesheetSources(segmentsCache[finalKey])...)
		expanded.WriteString(nested)
		expanded.WriteString("\n")
	}
	expanded.WriteString(source)
	expandedSegments = append(expandedSegments, cssStylesheetSource{source: source, url: cloneURL(baseURL)})
	segmentsCache[stylesheetURLKey(baseURL)] = cloneCSSStylesheetSources(expandedSegments)
	return expanded.String(), nil
}

func (p *Page) navigationCandidateSupersededError(candidate *navigationCandidate) error {
	if candidate == nil {
		return nil
	}
	if candidate.observerFrame != nil {
		candidate.observerFrame.navigation.mu.Lock()
		superseded := candidate.observerSequence != candidate.observerFrame.navigation.sequence
		candidate.observerFrame.navigation.mu.Unlock()
		if superseded {
			return errors.New("goheadless: frame navigation superseded by a newer navigation")
		}
		return nil
	}
	p.navigation.mu.Lock()
	superseded := candidate.sequence != p.navigation.sequence && !p.closed
	p.navigation.mu.Unlock()
	if superseded {
		return errors.New("goheadless: navigation superseded by a newer navigation")
	}
	return nil
}

func (p *Page) navigationCandidateCancellationError(candidate *navigationCandidate, sequence uint64, displayURL string, cause error) error {
	if candidate != nil && candidate.observerFrame != nil {
		if err := p.navigationCandidateSupersededError(candidate); err != nil {
			return err
		}
		return fmt.Errorf("goheadless: frame navigation to %s canceled: %w", displayURL, cause)
	}
	return p.navigationCancellationError(sequence, displayURL, cause)
}

// navigationCancellationError distinguishes caller cancellation from a newer
// navigation superseding this candidate. The generation check remains authoritative
// even when the underlying context has also been canceled.
func (p *Page) navigationCancellationError(sequence uint64, displayURL string, cause error) error {
	p.navigation.mu.Lock()
	pageClosed := p.closed
	superseded := sequence != p.navigation.sequence && !pageClosed
	p.navigation.mu.Unlock()
	if pageClosed {
		return fmt.Errorf("goheadless: navigation to %s canceled because the Page closed: %w", displayURL, context.Canceled)
	}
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
	// Closed is protected by navigation mutex. Do not hold navigation mutex while waiting for jsMu:
	// navigation commit takes those locks in that order.
	p.navigation.mu.Lock()
	closed := p.closed
	p.navigation.mu.Unlock()
	if closed {
		return nil, errors.New("goheadless: page is closed")
	}

	p.jsMu.Lock()
	if p.document == nil || p.jsOwner == nil || p.jsGeneration == 0 {
		p.jsMu.Unlock()
		return nil, errors.New("goheadless: page has no active JavaScript context")
	}
	owner, generation := p.jsOwner, p.jsGeneration
	// Apply the same per-script execution limit used by navigation scripts.
	// The Document's persistent observer handles both JS and Go DOM mutations.
	// The observer defers dispatch while the Runtime owner is executing, so it
	// never attempts to reacquire jsMu from inside this request.
	evalCtx, cancelEval := context.WithTimeout(ctx, scriptExecutionLimit)
	defer cancelEval()
	p.changeMu.Lock()
	p.evalActive = true
	p.changeMu.Unlock()
	value, err := owner.doForGenerationWithInterruptContext(evalCtx, ctx, generation, func(runtime *headlessjs.Runtime) (any, error) {
		value, err := runPageJavaScriptValue(evalCtx, runtime, source)
		if value == nil {
			return nil, err
		}
		// Export on the Runtime owner goroutine; no Goja value escapes.
		return value.Export(), err
	})
	// The caller's context is the public cancellation contract for Eval. Prefer
	// its terminal error over the per-script execution deadline when both have
	// elapsed by the time the Runtime owner publishes the interrupted result.
	if callerErr := ctx.Err(); callerErr != nil {
		value, err = nil, callerErr
	}
	p.changeMu.Lock()
	p.evalActive = false
	p.changeMu.Unlock()
	p.jsMu.Unlock()
	// Runtime mutations enqueue one notification apiece while the owner is
	// executing. Dispatch only after releasing jsMu: observers may re-enter
	// Eval or synchronously navigate, and their work must finish before this
	// Eval returns its already-exported result.
	p.flushPendingChanges()
	if err != nil {
		return nil, fmt.Errorf("goheadless: evaluate JavaScript: %w", err)
	}
	return value, nil
}

// Done returns a stable channel that closes after Page teardown and both terminal
// lifecycle notifications have been dispatched. Close waits for synchronous teardown,
// while Done also observes any in-flight navigation unwinding after shutdown begins.
func (p *Page) Done() <-chan struct{} {
	if p == nil {
		return nil
	}
	p.navigation.mu.Lock()
	if p.closeDone == nil {
		p.closeDone = make(chan struct{})
	}
	done := p.closeDone
	p.navigation.mu.Unlock()
	return done
}

// Close cancels an in-flight navigation and releases the page's JavaScript Runtime owner.
func (p *Page) Close() error {
	if p == nil {
		return nil
	}
	p.navigation.mu.Lock()
	if p.closeDone == nil {
		p.closeDone = make(chan struct{})
	}
	if p.closeTeardownDone == nil {
		p.closeTeardownDone = make(chan struct{})
	}
	if p.closed {
		teardownDone := p.closeTeardownDone
		p.navigation.mu.Unlock()
		if p.lifecycle.activeCallbacks.Load() > 0 {
			return nil
		}
		if teardownDone != nil {
			<-teardownDone
		}
		return nil
	}
	p.closed = true
	p.navigation.sequence++
	cancelNavigation := p.navigation.cancel
	p.navigation.cancel = nil
	activeNavigations := make([]chan struct{}, 0, len(p.navigation.active))
	for _, done := range p.navigation.active {
		activeNavigations = append(activeNavigations, done)
	}

	// Publish the Page closing state before touching child Runtime owners.
	// Their completion queues are fenced below, but owner shutdown itself must
	// remain ordered by the post-order Frame teardown so a later sibling stays
	// alive until its own navigation teardown lock is acquired.
	var childRuntimeOwners []*pageRuntimeOwner
	p.frameMu.Lock()
	var collectRuntimeOwners func(*Frame)
	collectRuntimeOwners = func(frame *Frame) {
		if frame == nil {
			return
		}
		if frame != p.mainFrame && frame.parserSession != nil && frame.parserSession.owner != nil {
			childRuntimeOwners = append(childRuntimeOwners, frame.parserSession.owner)
		}
		for _, child := range frame.children {
			collectRuntimeOwners(child)
		}
	}
	collectRuntimeOwners(p.mainFrame)
	p.frameMu.Unlock()
	// Establish a Page-wide completion barrier without stopping child owners.
	// The actual Runtime shutdown remains in post-order Frame teardown below,
	// preserving the guarantee that a later sibling stays alive until its own
	// navigation teardown lock is acquired.
	for _, childOwner := range childRuntimeOwners {
		childOwner.markClosing()
	}
	p.navigation.mu.Unlock()

	// Publish the lifecycle shutdown barrier immediately after releasing the
	// navigation lock. Late DOM/load milestones from the canceled candidate
	// are now rejected while teardown proceeds.
	p.beginPageLifecycleClosing()
	if p.cancelLifetime != nil {
		p.cancelLifetime()
	}
	if cancelNavigation != nil {
		cancelNavigation()
	}
	// Snapshot the owner through ownerMu, not jsMu: Eval deliberately holds
	// jsMu while waiting for its Runtime request, and must be interruptible by
	// Close before it can release that lock.
	p.ownerMu.Lock()
	owner := p.jsOwner
	p.ownerMu.Unlock()
	if owner != nil {
		owner.close()
	}
	p.jsMu.Lock()
	for _, processors := range p.resourceProcessors {
		for _, processor := range processors {
			if processor != nil {
				processor.active.Store(false)
			}
		}
	}
	p.resourceProcessors = nil
	p.ownerMu.Lock()
	if p.jsOwner == owner {
		p.jsOwner = nil
		p.jsGeneration = 0
	}
	p.ownerMu.Unlock()
	if p.document != nil {
		p.document.setMutationObserver(nil)
	}
	var closingFrames []*Frame
	p.frameMu.Lock()
	if p.mainFrame != nil {
		// Retire the root Document snapshot as part of Page shutdown. The
		// main Frame remains a stable handle, but it no longer authorizes
		// access to a Document after its Runtime owner has been closed.
		p.mainFrame.document = nil
		var detach func(*Frame)
		detach = func(frame *Frame) {
			if frame == nil {
				return
			}
			for _, child := range frame.children {
				detach(child)
			}
			frame.parent = nil
			frame.children = nil
			if frame != p.mainFrame {
				frame.detached = true
				closingFrames = append(closingFrames, frame)
			}
		}
		detach(p.mainFrame)
	}
	p.frameMu.Unlock()
	for _, frame := range closingFrames {
		// Page shutdown retires every child browsing context, not just the
		// main Document. Clear each retained child Document's structural
		// observer as well so stable Frame/Document handles cannot keep the
		// closed Page reachable through observer closures.
		if document := frame.document; document != nil {
			document.setMutationObserver(nil)
		}
		frame.navigation.mu.Lock()
		cancel := frame.navigation.cancel
		if cancel != nil {
			frame.navigation.sequence++
			frame.navigation.cancel = nil
		}
		frame.navigation.mu.Unlock()
		if cancel != nil {
			cancel()
		}
		p.retireDetachedFrameRuntime(frame)
	}
	p.jsMu.Unlock()
	p.navigation.mu.Lock()
	if p.sessionStorage != nil {
		p.sessionStorage.Clear()
		p.sessionStorage = nil
	}
	p.navigation.mu.Unlock()
	// Publish removal from both owner registries as one Browser->Context
	// critical section. Browser.Close uses the same lock order, so it cannot
	// miss a Page between the two registry removals. Done is published only
	// after the terminal lifecycle observers below have returned.
	if p.browser != nil {
		p.browser.mu.Lock()
	}
	if p.browserContext != nil {
		p.browserContext.mu.Lock()
	}
	if p.browser != nil {
		delete(p.browser.pages, p)
	}
	if p.browserContext != nil {
		delete(p.browserContext.pages, p)
	}
	if p.browserContext != nil {
		p.browserContext.mu.Unlock()
	}
	if p.browser != nil {
		p.browser.mu.Unlock()
	}
	p.emitPageLifecycleEvent(PageLifecycleEvent{Type: PageLifecyclePageClosing})
	if len(activeNavigations) == 0 {
		p.navigation.mu.Lock()
		publishPageClosed := !p.pageClosedEventEmitted
		p.pageClosedEventEmitted = true
		p.navigation.mu.Unlock()
		if publishPageClosed {
			p.emitPageLifecycleEvent(PageLifecycleEvent{Type: PageLifecyclePageClosed})
		}
	}
	// When navigations are active, the last transaction to unwind publishes
	// PageClosed itself before signaling its caller. Synchronous teardown has
	// nevertheless completed at this point, so concurrent Close callers may
	// return without waiting for an arbitrary in-flight fetcher to unwind.
	p.navigation.mu.Lock()
	if p.closeTeardownDone != nil {
		close(p.closeTeardownDone)
	}
	p.navigation.mu.Unlock()
	return nil
}

// Document returns the Page's currently committed Document. The returned
// pointer is a live DOM handle: after a later successful navigation it remains
// usable as a handle to the previous Document, but it is no longer the Page's
// active Document. Direct DOM access requires caller-provided synchronization;
// see Document for details.
func (p *Page) Document() *Document {
	if p == nil {
		return nil
	}
	p.jsMu.Lock()
	defer p.jsMu.Unlock()
	return p.document
}

// WaitForSelector waits until selector matches an element in the active document.
// It checks immediately, then polls at a short interval until the context is done.
// The returned Element belongs to the document that satisfied the selector.
func (p *Page) WaitForSelector(ctx context.Context, selector string) (*Element, error) {
	if p == nil {
		return nil, errors.New("goheadless: page is not initialized")
	}
	if ctx == nil {
		return nil, errors.New("goheadless: context must not be nil")
	}
	if strings.TrimSpace(selector) == "" {
		return nil, errors.New("goheadless: selector must not be empty")
	}
	const pollInterval = 10 * time.Millisecond
	for {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if p.isClosed() {
			return nil, errors.New("goheadless: page is closed")
		}
		p.jsMu.Lock()
		doc := p.document
		var element *Element
		if doc != nil {
			element = doc.QuerySelector(selector)
		}
		p.jsMu.Unlock()
		if element != nil {
			return element, nil
		}
		timer := time.NewTimer(pollInterval)
		select {
		case <-ctx.Done():
			timer.Stop()
			return nil, ctx.Err()
		case <-timer.C:
		}
	}
}

// Click dispatches a bubbling, cancelable synthetic click event on the first
// element matching selector. It does not synthesize pointer input or perform
// browser default actions such as navigation or form submission.
func (p *Page) Click(ctx context.Context, selector string) error {
	if p == nil {
		return errors.New("goheadless: page is not initialized")
	}
	if ctx == nil {
		return errors.New("goheadless: context must not be nil")
	}
	if strings.TrimSpace(selector) == "" {
		return errors.New("goheadless: selector must not be empty")
	}
	encoded, err := json.Marshal(selector)
	if err != nil {
		return fmt.Errorf("goheadless: encode click selector: %w", err)
	}
	source := fmt.Sprintf("(function(){const target=document.querySelector(%s);if(!target)throw new Error('goheadless: click target not found');target.dispatchEvent(new Event('click',{bubbles:true,cancelable:true}));return true;})()", encoded)
	if _, err := p.Eval(ctx, source); err != nil {
		return fmt.Errorf("goheadless: click %q: %w", selector, err)
	}
	return nil
}

// Fill sets the value of a supported text input or textarea, then dispatches
// bubbling synthetic input and change events. It does not emulate keyboard
// input, selection/caret behavior, validation, or native form submission.
func (p *Page) Fill(ctx context.Context, selector, value string) error {
	if p == nil {
		return errors.New("goheadless: page is not initialized")
	}
	if ctx == nil {
		return errors.New("goheadless: context must not be nil")
	}
	if strings.TrimSpace(selector) == "" {
		return errors.New("goheadless: selector must not be empty")
	}
	encodedSelector, err := json.Marshal(selector)
	if err != nil {
		return fmt.Errorf("goheadless: encode fill selector: %w", err)
	}
	encodedValue, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("goheadless: encode fill value: %w", err)
	}
	source := fmt.Sprintf("(function(){const target=document.querySelector(%s);if(!target)throw new Error('goheadless: fill target not found');target.value=%s;target.dispatchEvent(new Event('input',{bubbles:true}));target.dispatchEvent(new Event('change',{bubbles:true}));return true;})()", encodedSelector, encodedValue)
	if _, err := p.Eval(ctx, source); err != nil {
		return fmt.Errorf("goheadless: fill %q: %w", selector, err)
	}
	return nil
}

// Title returns the text content of the first title element.
func (p *Page) Title() (string, error) {
	if p == nil {
		return "", errors.New("goheadless: page has no document")
	}
	p.jsMu.Lock()
	defer p.jsMu.Unlock()
	if p.document == nil {
		return "", errors.New("goheadless: page has no document")
	}
	return p.document.Title(), nil
}

// URL returns the final URL after redirects, or an empty string before navigation.
func (p *Page) URL() string {
	if p == nil {
		return ""
	}
	p.jsMu.Lock()
	defer p.jsMu.Unlock()
	if p.current == nil {
		return ""
	}
	return p.current.String()
}

// StatusCode returns the last navigation's HTTP status code, or zero before navigation.
func (p *Page) StatusCode() int {
	if p == nil {
		return 0
	}
	p.jsMu.Lock()
	defer p.jsMu.Unlock()
	return p.status
}

// ResponseHeaders returns a defensive copy of the last navigation's response headers.
func (p *Page) ResponseHeaders() http.Header {
	if p == nil {
		return make(http.Header)
	}
	p.jsMu.Lock()
	defer p.jsMu.Unlock()
	if p.headers == nil {
		return make(http.Header)
	}
	return p.headers.Clone()
}

// Resources returns a copy of the slice of resources successfully loaded
// by the most recently committed main-frame navigation. A nil collection
// remains nil, and a non-nil empty collection remains non-nil empty. The
// ResourceResponse pointers are shared; callers must treat the responses and
// their referenced data as read-only.
func (p *Page) Resources() []*ResourceResponse {
	if p == nil {
		return nil
	}
	p.jsMu.Lock()
	defer p.jsMu.Unlock()
	return cloneResourceResponses(p.resources)
}

// ResourceErrors returns a caller-owned slice of non-fatal resource loading
// errors from the most recently committed main-frame navigation. Only the
// slice storage is copied: error values, including any wrapped cause supplied
// by a custom ResourceFetcher, remain shared. Callers and error producers must
// treat those values as immutable after publication. A non-nil empty collection
// remains non-nil in the returned snapshot.
func (p *Page) ResourceErrors() []error {
	if p == nil {
		return nil
	}
	p.jsMu.Lock()
	defer p.jsMu.Unlock()
	return cloneResourceErrors(p.resourceErrors)
}

func cloneResourceResponses(source []*ResourceResponse) []*ResourceResponse {
	if source == nil {
		return nil
	}
	snapshot := make([]*ResourceResponse, len(source))
	copy(snapshot, source)
	return snapshot
}

func cloneResourceErrors(source []error) []error {
	if source == nil {
		return nil
	}
	snapshot := make([]error, len(source))
	copy(snapshot, source)
	return snapshot
}

// HTML serializes the current document as HTML.
func (p *Page) HTML() (string, error) {
	if p == nil {
		return "", errors.New("goheadless: page has no document")
	}
	p.jsMu.Lock()
	defer p.jsMu.Unlock()
	if p.document == nil {
		return "", errors.New("goheadless: page has no document")
	}
	return p.document.HTML()
}

// Layout calculates the page's initial block-flow geometry using its configured viewport.
func (p *Page) Layout() ([]*LayoutBox, error) {
	if p == nil {
		return nil, errors.New("goheadless: page has no document")
	}
	p.jsMu.Lock()
	defer p.jsMu.Unlock()
	if p.document == nil {
		return nil, errors.New("goheadless: page has no document")
	}
	return p.document.Layout(p.renderConfig.ViewportWidth, p.renderConfig.ViewportHeight)
}

// OnLoad registers a callback invoked after a successful navigation has parsed
// its HTML, executed supported classic scripts, and installed its Document.
// Module scripts and browser event-loop scheduling are not supported yet.
func (p *Page) OnLoad(callback func(*Page)) {
	if p == nil || callback == nil {
		return
	}
	p.jsMu.Lock()
	p.onLoad = append(p.onLoad, callback)
	p.jsMu.Unlock()
}

// OnChange registers a callback invoked after a mutation through the public DOM
// APIs changes this page's current document.
func (p *Page) OnChange(callback func(*Document)) {
	if p == nil || callback == nil {
		return
	}
	p.jsMu.Lock()
	p.onChange = append(p.onChange, callback)
	p.jsMu.Unlock()
}

// OnRequest registers a callback invoked after a navigation or external classic
// script response is received and buffered. Each callback receives a readable
// response-body snapshot; its reads or Close calls do not affect the consumer.
// Request metadata is detached for each callback, and Request.Body is replayed
// when GetBody is available. MultipartForm file contents may share temporary
// backing storage across snapshots; callbacks must not call MultipartForm.RemoveAll
// because doing so can invalidate files still used by the navigation or other
// callbacks.
func (p *Page) OnRequest(callback func(*http.Request, *http.Response)) {
	if p == nil || callback == nil {
		return
	}
	p.jsMu.Lock()
	p.onRequest = append(p.onRequest, callback)
	p.jsMu.Unlock()
}

// OnNetworkEvent registers a callback for every resource fetch initiated by
// this Page, including the document, stylesheets and CSS imports, images,
// external scripts, media, text tracks, and child-frame resources. Events are
// delivered synchronously on the fetch goroutine and may therefore be concurrent
// when resource loading uses parallel fetches. Callbacks receive isolated
// snapshots and must be safe for concurrent use. A panic aborts that fetch and
// is returned as a network-hook error.
func (p *Page) OnNetworkEvent(callback func(NetworkEvent)) {
	if p == nil || callback == nil {
		return
	}
	observer := &pageNetworkObserver{callback: callback}
	observer.active.Store(true)
	p.networkObserverMu.Lock()
	p.onNetworkEvent = append(p.onNetworkEvent, observer)
	p.networkObserverMu.Unlock()
}

// OnNetworkEventContext registers a network observer until ctx is canceled.
// The returned unregister function is idempotent. Cancellation deactivates the
// observer before removing it, so a callback captured by an in-flight dispatch
// snapshot is skipped unless it has already passed its active check.
func (p *Page) OnNetworkEventContext(ctx context.Context, callback func(NetworkEvent)) func() {
	if p == nil || ctx == nil || callback == nil || ctx.Err() != nil {
		return func() {}
	}
	observer := &pageNetworkObserver{callback: callback}
	observer.active.Store(true)
	p.networkObserverMu.Lock()
	p.onNetworkEvent = append(p.onNetworkEvent, observer)
	p.networkObserverMu.Unlock()

	var once sync.Once
	remove := func() {
		once.Do(func() {
			observer.active.Store(false)
			p.networkObserverMu.Lock()
			for i, registered := range p.onNetworkEvent {
				if registered == observer {
					p.onNetworkEvent = append(p.onNetworkEvent[:i], p.onNetworkEvent[i+1:]...)
					break
				}
			}
			p.networkObserverMu.Unlock()
		})
	}
	stop := context.AfterFunc(ctx, remove)
	unregister := func() {
		stop()
		remove()
	}
	if ctx.Err() != nil {
		unregister()
	}
	return unregister
}

// OnRequestError registers a handler for panics raised by OnRequest callbacks.
// When at least one handler is registered, observer panics are reported and
// dispatch continues. Without an error handler, OnRequest panics retain their
// original behavior and propagate to the Navigate caller.
func (p *Page) OnRequestError(callback func(*http.Request, error)) {
	if p == nil || callback == nil {
		return
	}
	p.jsMu.Lock()
	p.onRequestError = append(p.onRequestError, callback)
	p.jsMu.Unlock()
}

func (p *Page) notifyChange(document *Document) {
	if p == nil || document == nil {
		return
	}
	// ownerMu is independent of jsMu, which Eval holds while the Runtime is
	// executing. Never block a Runtime mutation waiting for jsMu.
	p.ownerMu.Lock()
	owner := p.jsOwner
	p.ownerMu.Unlock()

	// Every notification enters the same queue, including the uncontended
	// synchronous path. This makes changeDispatchRunning the single ownership
	// barrier for callbacks regardless of which goroutine produced a mutation.
	p.changeMu.Lock()
	p.pendingChanges = append(p.pendingChanges, document)
	if p.evalActive || p.changeDispatchRunning || p.pendingChangeDispatch {
		p.changeMu.Unlock()
		return
	}
	if owner != nil && owner.executing.Load() && !owner.deadlineLookup.Load() {
		// Async Runtime-owner work has no Eval caller to drain the Page queue.
		// Dispatch from a host goroutine after the owner leaves its callback.
		p.pendingChangeDispatch = true
		p.changeMu.Unlock()
		// This detached host goroutine has no synchronous caller to receive
		// an observer panic. Contain it at the goroutine boundary; the drainer
		// itself releases ownership and preserves the remaining queued work.
		go func() {
			defer func() { _ = recover() }()
			p.flushPendingChangesAfterOwner(owner)
		}()
		return
	}
	p.changeMu.Unlock()

	// Preserve synchronous delivery when no Eval/owner work was observed.
	// If an owner request races this handoff, it can only append to the queue;
	// the drainer retains exclusive ownership until all queued callbacks finish.
	p.flushPendingChanges()
}

// flushPendingChangesAfterOwner waits until the Runtime owner has left its
// current callback, then drains notifications on a host goroutine. This keeps
// observer callbacks free to re-enter Page.Eval without deadlocking the owner.
func (p *Page) flushPendingChangesAfterOwner(owner *pageRuntimeOwner) {
	if p == nil {
		return
	}
	// The supplied owner is only the trigger for deferred dispatch. It may
	// already have been retired, so always gate delivery on the Page's
	// currently published owner rather than waiting on the trigger's done
	// channel or executing flag.
	_ = owner
	for {
		p.ownerMu.Lock()
		currentOwner := p.jsOwner
		ownerStopped := false
		if currentOwner != nil && currentOwner.done != nil {
			select {
			case <-currentOwner.done:
				ownerStopped = true
			default:
			}
		}
		if currentOwner != nil && currentOwner.executing.Load() && !currentOwner.deadlineLookup.Load() && !ownerStopped {
			p.ownerMu.Unlock()
			time.Sleep(time.Millisecond)
			continue
		}
		// Keep ownerMu until the scheduling marker is released. This makes
		// the idle-owner check and handoff decision atomic with publication
		// of a replacement owner.
		p.changeMu.Lock()
		p.pendingChangeDispatch = false
		p.changeMu.Unlock()
		p.ownerMu.Unlock()
		p.flushPendingChanges()
		return
	}
}
func (p *Page) flushPendingChanges() {
	if p == nil {
		return
	}
	p.changeMu.Lock()
	if p.changeDispatchRunning {
		p.changeMu.Unlock()
		return
	}
	p.changeDispatchRunning = true
	p.changeMu.Unlock()

	// A user observer may panic. Preserve the historical panic propagation,
	// but always release drainer ownership so a later flush can resume the
	// still-queued notifications.
	panicking := true
	defer func() {
		if !panicking {
			return
		}
		recovered := recover()
		p.changeMu.Lock()
		p.changeDispatchRunning = false
		p.pendingChangeDispatch = false
		p.changeMu.Unlock()
		// Re-panic even when the original value was nil (possible with
		// GODEBUG=panicnil=1); cleanup must not swallow observer panics.
		panic(recovered)
	}()

	for {
		p.changeMu.Lock()
		if len(p.pendingChanges) == 0 {
			p.changeDispatchRunning = false
			p.pendingChangeDispatch = false
			p.changeMu.Unlock()
			panicking = false
			return
		}
		// Pop one item at a time. If its callback panics, later notifications
		// remain in the queue instead of being lost with a detached batch.
		document := p.pendingChanges[0]
		p.pendingChanges[0] = nil
		p.pendingChanges = p.pendingChanges[1:]
		p.changeMu.Unlock()
		p.notifyChangeSync(document)
	}
}

// notifyChangeSync dispatches callbacks without consulting the Runtime owner.
// It is used after owner requests have completed and by the navigation commit.
func (p *Page) isClosed() bool {
	if p == nil {
		return true
	}
	p.navigation.mu.Lock()
	closed := p.closed
	p.navigation.mu.Unlock()
	return closed
}

// reconcileFrameTreeAfterDOMMutation keeps iframe ownership in sync with
// direct DOM API mutations even when the Runtime-owner notification path is
// deferred. It deliberately does not dispatch Page.OnChange callbacks; those
// remain owned by the normal notification queue.
// frameForDocumentLocked returns the attached browsing context that owns
// document. The caller must hold frameMu.
func (p *Page) frameForDocumentLocked(root *Frame, document *Document) *Frame {
	if p == nil || root == nil || document == nil {
		return nil
	}
	if root.document == document {
		return root
	}
	for _, child := range root.children {
		if owner := p.frameForDocumentLocked(child, document); owner != nil {
			return owner
		}
	}
	return nil
}

func (p *Page) reconcileFrameTreeForFrame(root *Frame, document *Document) {
	if p == nil || root == nil || document == nil {
		return
	}
	// Serialize the closed-state check with Page.Close's publication of
	// closed under navigation.mu. Acquire locks in the established order:
	// navigation.mu before frameMu. Holding navigation.mu through the tree
	// update makes reconciliation linearize before Close, or reject after
	// Close; it cannot publish a tree change after closed becomes visible.
	p.navigation.mu.Lock()
	if p.closed {
		p.navigation.mu.Unlock()
		return
	}
	p.frameMu.Lock()
	if root.detached || root.document != document ||
		!p.containsFrameLocked(p.mainFrame, root) {
		p.frameMu.Unlock()
		p.navigation.mu.Unlock()
		return
	}
	retiredFrames := p.reconcileFrameTreeLocked(root, document)
	p.frameMu.Unlock()
	p.navigation.mu.Unlock()
	cancelDetachedFrameNavigations(retiredFrames)
}

func (p *Page) reconcileFrameTreeForDocument(document *Document) {
	if p == nil || document == nil || p.isClosed() {
		return
	}
	p.frameMu.Lock()
	root := p.frameForDocumentLocked(p.mainFrame, document)
	p.frameMu.Unlock()
	p.reconcileFrameTreeForFrame(root, document)
}

func (p *Page) reconcileFrameTreeAfterDOMMutation(document *Document) {
	p.reconcileFrameTreeForDocument(document)
}

func (p *Page) notifyChangeSync(document *Document) {
	if p == nil || document == nil || p.isClosed() {
		return
	}
	// Do not hold navigation.mu while waiting for jsMu. Eval holds jsMu for
	// the duration of a Runtime request, and a concurrent Navigate must be
	// able to acquire navigation.mu and fetch its replacement response before
	// it waits to commit. Holding navigation.mu across that wait would block
	// the navigation intent behind this best-effort observer dispatch.
	p.jsMu.Lock()
	if p.document != document {
		p.jsMu.Unlock()
		// Child browsing contexts have independent Documents. Reconcile the
		// matching Frame subtree without dispatching Page-level OnChange
		// observers, which are scoped to the main Page Document.
		p.reconcileFrameTreeForDocument(document)
		return
	}
	callbacks := append([]func(*Document){}, p.onChange...)
	// Frame synchronization uses frameMu internally. Keep jsMu until it is
	// complete so a navigation commit cannot install a new Document and then
	// have this stale observer rebuild the frame tree from the old one.
	retiredFrames := p.syncFrameTreeLocked(document)
	p.jsMu.Unlock()
	// Reconciliation returns frames that were detached while rebuilding the
	// tree. Retire them only after jsMu/frameMu are released: cancellation can
	// unblock resource workers and Runtime-owner shutdown may wait for callbacks.
	cancelDetachedFrameNavigations(retiredFrames)
	for _, callback := range callbacks {
		// A callback may replace the active document or close the Page.
		p.jsMu.Lock()
		active := p.document == document
		p.jsMu.Unlock()
		if !active || p.isClosed() {
			return
		}
		callback(document)
	}
}

func (p *Page) notifyLoad(document *Document) {
	if p == nil || document == nil || p.isClosed() {
		return
	}
	p.jsMu.Lock()
	if p.document != document {
		p.jsMu.Unlock()
		return
	}
	callbacks := append([]func(*Page){}, p.onLoad...)
	p.jsMu.Unlock()

	for _, callback := range callbacks {
		// A callback may navigate or close the Page. Do not dispatch stale
		// lifecycle notifications after either transition.
		p.jsMu.Lock()
		active := p.document == document
		p.jsMu.Unlock()
		if !active || p.isClosed() {
			return
		}
		callback(p)
	}
}

func (p *Page) notifyRequest(request *http.Request, response *http.Response, body []byte, navigationSeq uint64) {
	p.notifyRequestWithCurrent(request, response, body, func() bool {
		if p == nil {
			return false
		}
		p.navigation.mu.Lock()
		current := navigationSeq == p.navigation.sequence
		p.navigation.mu.Unlock()
		return current
	})
}

// notifyFrameRequest uses the child frame's navigation sequence rather than
// the Page's main-frame sequence, and suppresses notifications after detach.
func (p *Page) notifyFrameRequest(request *http.Request, response *http.Response, body []byte, frame *Frame, frameSequence uint64) {
	if p == nil || frame == nil {
		return
	}
	p.notifyRequestWithCurrent(request, response, body, func() bool {
		frame.navigation.mu.Lock()
		current := frame.navigation.sequence == frameSequence
		frame.navigation.mu.Unlock()
		if !current {
			return false
		}
		p.navigation.mu.Lock()
		closed := p.closed
		p.navigation.mu.Unlock()
		if closed {
			return false
		}
		p.frameMu.Lock()
		attached := !frame.detached && p.containsFrameLocked(p.mainFrame, frame)
		p.frameMu.Unlock()
		return attached
	})
}

func (p *Page) notifyLoadedFrameResource(loaded *ResourceResponse, requestURL *url.URL, headers http.Header, frame *Frame, frameSequence uint64) {
	if p == nil || loaded == nil {
		return
	}
	fallback := &http.Request{Method: http.MethodGet, URL: cloneURL(requestURL), Header: headers.Clone()}
	response := resourceHTTPResponseSnapshot(loaded)
	request := resourceObserverRequest(fallback, response, loaded.ResponseRequestMetadataComplete)
	response.Request = request
	p.notifyFrameRequest(request, response, loaded.Body, frame, frameSequence)
}

func (p *Page) notifyRequestWithCurrent(request *http.Request, response *http.Response, body []byte, isCurrent func() bool) {
	if p == nil || response == nil {
		return
	}
	// The response passed here is an owned metadata snapshot. Close its body
	// even when an observer panics; callbacks receive a separate reader below.
	if response.Body != nil {
		defer response.Body.Close()
	}
	// net/http follows redirects by default. Response.Request identifies the
	// request that produced this response, while request may still be the
	// original navigation request. Keep the callback pair internally consistent.
	if response.Request != nil && response.Request.URL != nil {
		request = response.Request
	}
	// Never expose a request with an unknown URL to observers. The response
	// snapshot may recover an incomplete caller request, but if both are
	// incomplete there is no reliable resource identity to report.
	if request == nil || request.URL == nil {
		return
	}
	if !isCurrent() {
		return
	}

	p.jsMu.Lock()
	callbacks := append([]func(*http.Request, *http.Response){}, p.onRequest...)
	errorCallbacks := append([]func(*http.Request, error){}, p.onRequestError...)
	p.jsMu.Unlock()
	for _, callback := range callbacks {
		if !isCurrent() {
			return
		}

		requestSnapshot, requestSnapshotOwnsBody := cloneRequestSnapshotWithOwnership(request)
		// Keep a pristine copy for panic reporting. The callback may lazily
		// populate Form metadata, but its mutations to URL, headers, and other
		// request fields must not leak into error observers.
		errorRequestBase := cloneRequestMetadataSnapshot(requestSnapshot)
		// An empty URL path is serialized as "/" by HTTP transports. Expose
		// that same effective path to observers without mutating the request
		// owned by net/http or another callback.
		if requestSnapshot.URL != nil && requestSnapshot.URL.Path == "" {
			requestSnapshot.URL.Path = "/"
		}
		responseSnapshot := new(http.Response)
		*responseSnapshot = *response
		responseSnapshot.Request = requestSnapshot
		responseSnapshot.Header = cloneHTTPHeader(response.Header)
		responseSnapshot.Trailer = cloneHTTPHeader(response.Trailer)
		responseSnapshot.TransferEncoding = append([]string(nil), response.TransferEncoding...)
		responseSnapshot.TLS = cloneTLSConnectionState(response.TLS)
		responseSnapshot.Body = io.NopCloser(bytes.NewReader(body))
		var panicValue any
		panicked := false
		func() {
			defer func() {
				// The response body is always an observer-owned reader. A request
				// body is observer-owned only when GetBody supplied a fresh reader;
				// otherwise Clone intentionally retains net/http's shallow-copy
				// behavior and closing it could close the caller's stream.
				if responseSnapshot.Body != nil {
					_ = responseSnapshot.Body.Close()
				}
				if requestSnapshotOwnsBody && requestSnapshot.Body != nil {
					_ = requestSnapshot.Body.Close()
				}
				if recovered := recover(); recovered != nil {
					panicValue = recovered
					panicked = true
				}
			}()
			callback(requestSnapshot, responseSnapshot)
		}()
		// Preserve form metadata lazily parsed by the callback only when it was
		// absent in the pristine request. Existing Form values and all other
		// metadata remain isolated from callback mutations.
		if errorRequestBase != nil {
			if errorRequestBase.Form == nil && requestSnapshot.Form != nil {
				errorRequestBase.Form = cloneURLValues(requestSnapshot.Form)
			}
			if errorRequestBase.PostForm == nil && requestSnapshot.PostForm != nil {
				errorRequestBase.PostForm = cloneURLValues(requestSnapshot.PostForm)
			}
			if errorRequestBase.MultipartForm == nil && requestSnapshot.MultipartForm != nil {
				errorRequestBase.MultipartForm = cloneMultipartForm(requestSnapshot.MultipartForm)
			}
			// The callback-owned reader may have been closed above. Keep the
			// original request body as the fallback for error-handler snapshots.
			errorRequestBase.Body = request.Body
			if errorRequestBase.URL != nil && errorRequestBase.URL.Path == "" {
				errorRequestBase.URL.Path = "/"
			}
		}
		// The observer owns only the reader passed during its callback. Restore
		// a fresh reader on the retained response snapshot so keeping the
		// *http.Response does not leave it pointing at a closed body.
		responseSnapshot.Body = io.NopCloser(bytes.NewReader(body))
		dispatchSuperseded := false
		func() {
			if !panicked {
				return
			}
			if len(errorCallbacks) == 0 {
				panic(panicValue)
			}
			callbackErr := fmt.Errorf("goheadless: OnRequest callback panicked: %v", panicValue)
			for _, errorCallback := range errorCallbacks {
				if !isCurrent() {
					dispatchSuperseded = true
					return
				}
				errorRequestSnapshot, errorRequestSnapshotOwnsBody := cloneRequestSnapshotWithOwnership(errorRequestBase)
				func() {
					defer func() {
						if errorRequestSnapshotOwnsBody && errorRequestSnapshot.Body != nil {
							_ = errorRequestSnapshot.Body.Close()
						}
					}()
					errorCallback(errorRequestSnapshot, callbackErr)
				}()
			}
		}()
		if dispatchSuperseded {
			return
		}
	}
}

// cloneRequestSnapshot copies mutable request metadata for one observer.
func cloneRequestSnapshot(request *http.Request) *http.Request {
	snapshot, _ := cloneRequestSnapshotWithOwnership(request)
	return snapshot
}

// cloneRequestSnapshotWithOwnership reports whether Body is an independent
// reader created by GetBody. Ownership is explicit: comparing io.ReadCloser
// interface values can panic when a custom reader's dynamic type is not comparable.
func cloneRequestSnapshotWithOwnership(request *http.Request) (*http.Request, bool) {
	snapshot := cloneRequestMetadataSnapshot(request)
	if snapshot == nil {
		return nil, false
	}
	// GetBody is the only safe way to create an independent reader without
	// consuming the source stream. If it is unavailable (or fails), retain
	// net/http's documented shallow-copy behavior for Body.
	if body, owned := cloneRequestBodyWithOwnership(request); owned {
		snapshot.Body = body
		return snapshot, true
	}
	return snapshot, false
}

// cloneRequestBodyWithOwnership creates an independent request-body reader
// without consuming the source stream. It does not clone request metadata.
func cloneRequestBodyWithOwnership(request *http.Request) (io.ReadCloser, bool) {
	if request == nil || request.Body == nil || request.GetBody == nil {
		return nil, false
	}
	body, err := request.GetBody()
	if err != nil {
		// A custom GetBody implementation may return a reader together with
		// an error. The reader is not usable as a snapshot, so release it
		// before falling back to the source request's Body.
		if body != nil {
			_ = body.Close()
		}
		return nil, false
	}
	if body == nil {
		return nil, false
	}
	return body, true
}

// cloneRequestMetadataSnapshot deep-copies mutable request metadata without
// allocating another Body reader. It is used as the pristine source for error
// observers, which create their own replayable Body only if dispatch is needed.
func cloneRequestMetadataSnapshot(request *http.Request) *http.Request {
	return cloneRequestMetadataSnapshotGraph(request, make(map[*http.Request]*http.Request), make(map[*http.Response]*http.Response))
}

// cloneRequestMetadataSnapshotGraph preserves request/response identity while
// detaching redirect metadata. The maps also prevent recursion through the
// Response.Request back-reference.
func cloneRequestMetadataSnapshotGraph(request *http.Request, requests map[*http.Request]*http.Request, responses map[*http.Response]*http.Response) *http.Request {
	if request == nil {
		return nil
	}
	if snapshot := requests[request]; snapshot != nil {
		return snapshot
	}
	snapshot := request.Clone(request.Context())
	requests[request] = snapshot
	snapshot.Header = cloneHTTPHeader(request.Header)
	snapshot.Trailer = cloneHTTPHeader(request.Trailer)
	snapshot.TLS = cloneTLSConnectionState(request.TLS)
	if request.TransferEncoding != nil {
		snapshot.TransferEncoding = append(make([]string, 0, len(request.TransferEncoding)), request.TransferEncoding...)
	}
	snapshot.Form = cloneURLValues(request.Form)
	snapshot.PostForm = cloneURLValues(request.PostForm)
	snapshot.MultipartForm = cloneMultipartForm(request.MultipartForm)
	snapshot.Response = cloneHTTPResponseMetadataGraph(request.Response, requests, responses)
	return snapshot
}

// cloneHTTPResponseMetadataGraph copies mutable response metadata reachable
// from Request.Response. Body remains shared because it is a live stream whose
// ownership cannot be duplicated by a metadata snapshot.
func cloneHTTPResponseMetadataGraph(response *http.Response, requests map[*http.Request]*http.Request, responses map[*http.Response]*http.Response) *http.Response {
	if response == nil {
		return nil
	}
	if snapshot := responses[response]; snapshot != nil {
		return snapshot
	}
	snapshot := new(http.Response)
	*snapshot = *response
	responses[response] = snapshot
	snapshot.Header = cloneHTTPHeader(response.Header)
	snapshot.Trailer = cloneHTTPHeader(response.Trailer)
	if response.TransferEncoding != nil {
		snapshot.TransferEncoding = append(make([]string, 0, len(response.TransferEncoding)), response.TransferEncoding...)
	}
	snapshot.TLS = cloneTLSConnectionState(response.TLS)
	// A request can be referenced by several responses in one redirect graph.
	// Replay its Body only when this edge creates the request snapshot; later
	// edges must preserve the already-established snapshot pointer and reader.
	newRequestSnapshot := response.Request != nil && requests[response.Request] == nil
	snapshot.Request = cloneRequestMetadataSnapshotGraph(response.Request, requests, responses)
	if newRequestSnapshot && snapshot.Request != nil {
		if body, bodyOwned := cloneRequestBodyWithOwnership(response.Request); bodyOwned {
			snapshot.Request.Body = body
		}
	}
	return snapshot
}

// cloneURLValues returns an independent copy of URL form values.
func cloneURLValues(values url.Values) url.Values {
	if values == nil {
		return nil
	}
	cloned := make(url.Values, len(values))
	for key, entries := range values {
		if entries == nil {
			cloned[key] = nil
			continue
		}
		cloned[key] = append(make([]string, 0, len(entries)), entries...)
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
	}
	if form.File != nil {
		cloned.File = make(map[string][]*multipart.FileHeader, len(form.File))
	}
	for key, files := range form.File {
		if files == nil {
			cloned.File[key] = nil
			continue
		}
		clonedFiles := make([]*multipart.FileHeader, len(files))
		for i, file := range files {
			if file == nil {
				continue
			}
			fileSnapshot := *file
			fileSnapshot.Header = textproto.MIMEHeader(cloneHTTPHeader(http.Header(file.Header)))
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
		if values == nil {
			cloned[key] = nil
			continue
		}
		cloned[key] = append(make([]string, 0, len(values)), values...)
	}
	return cloned
}

// cloneCertificateSnapshot reparses the DER certificate to detach every
// mutable field without relying on x509.Certificate.Clone (not in Go 1.23).
// TLS peer certificates are parsed certificates and therefore carry Raw DER.
func cloneCertificateSnapshot(certificate *x509.Certificate) *x509.Certificate {
	if certificate == nil {
		return nil
	}
	if len(certificate.Raw) != 0 {
		// ParseCertificate retains slices into its input DER. Detach it first.
		if cloned, err := x509.ParseCertificate(append([]byte(nil), certificate.Raw...)); err == nil {
			return cloned
		}
	}
	// Preserve callback availability for synthetic certificates without DER.
	cloned := *certificate
	// PublicKey is an interface whose standard x509 key implementations
	// contain mutable big integers or byte slices. Clone the supported
	// representations directly so snapshotting does not depend on a PKIX
	// marshal/parse round trip (which can reject otherwise usable key values).
	// Unsupported custom implementations are omitted rather than aliased.
	switch publicKey := certificate.PublicKey.(type) {
	case *rsa.PublicKey:
		if publicKey != nil {
			keyCopy := *publicKey
			if publicKey.N != nil {
				keyCopy.N = new(big.Int).Set(publicKey.N)
			}
			cloned.PublicKey = &keyCopy
		}
	case *ecdsa.PublicKey:
		if publicKey != nil {
			if !isStandardCertificateCurve(publicKey.Curve) {
				// Curve is an interface and custom implementations may carry
				// mutable state. Do not retain an unknown implementation.
				cloned.PublicKey = nil
				break
			}
			keyCopy := *publicKey
			if publicKey.X != nil {
				keyCopy.X = new(big.Int).Set(publicKey.X)
			}
			if publicKey.Y != nil {
				keyCopy.Y = new(big.Int).Set(publicKey.Y)
			}
			cloned.PublicKey = &keyCopy
		}
	case ed25519.PublicKey:
		if publicKey != nil {
			cloned.PublicKey = ed25519.PublicKey(cloneCertificateBytes(publicKey))
		}
	default:
		cloned.PublicKey = nil
	}
	if certificate.SerialNumber != nil {
		cloned.SerialNumber = new(big.Int).Set(certificate.SerialNumber)
	}
	cloned.Raw = cloneCertificateBytes(certificate.Raw)
	cloned.RawTBSCertificate = cloneCertificateBytes(certificate.RawTBSCertificate)
	cloned.RawSubjectPublicKeyInfo = cloneCertificateBytes(certificate.RawSubjectPublicKeyInfo)
	cloned.RawSubject = cloneCertificateBytes(certificate.RawSubject)
	cloned.RawIssuer = cloneCertificateBytes(certificate.RawIssuer)
	cloned.Signature = cloneCertificateBytes(certificate.Signature)
	cloned.SubjectKeyId = cloneCertificateBytes(certificate.SubjectKeyId)
	cloned.AuthorityKeyId = cloneCertificateBytes(certificate.AuthorityKeyId)
	// Synthetic certificates may contain mutable extension values and OIDs.
	cloned.Extensions = cloneCertificateExtensions(certificate.Extensions)
	cloned.ExtraExtensions = cloneCertificateExtensions(certificate.ExtraExtensions)
	// Distinguished-name string slices are mutable on synthetic certificates.
	for _, name := range []*pkix.Name{&cloned.Subject, &cloned.Issuer} {
		name.Country = cloneCertificateStrings(name.Country)
		name.Organization = cloneCertificateStrings(name.Organization)
		name.OrganizationalUnit = cloneCertificateStrings(name.OrganizationalUnit)
		name.Locality = cloneCertificateStrings(name.Locality)
		name.Province = cloneCertificateStrings(name.Province)
		name.StreetAddress = cloneCertificateStrings(name.StreetAddress)
		name.PostalCode = cloneCertificateStrings(name.PostalCode)
		// Attribute values can also contain mutable OIDs or byte strings.
		name.Names = cloneNameAttributes(name.Names)
		name.ExtraNames = cloneNameAttributes(name.ExtraNames)
	}
	if certificate.ExtKeyUsage != nil {
		cloned.ExtKeyUsage = make([]x509.ExtKeyUsage, len(certificate.ExtKeyUsage))
		copy(cloned.ExtKeyUsage, certificate.ExtKeyUsage)
	}
	cloned.UnknownExtKeyUsage = cloneCertificateOIDs(certificate.UnknownExtKeyUsage)
	cloned.UnhandledCriticalExtensions = cloneCertificateOIDs(certificate.UnhandledCriticalExtensions)
	cloned.PolicyIdentifiers = cloneCertificateOIDs(certificate.PolicyIdentifiers)
	cloned.Policies = cloneCertificatePolicies(certificate.Policies)
	cloned.PermittedDNSDomains = cloneCertificateStrings(certificate.PermittedDNSDomains)
	cloned.ExcludedDNSDomains = cloneCertificateStrings(certificate.ExcludedDNSDomains)
	cloned.PermittedEmailAddresses = cloneCertificateStrings(certificate.PermittedEmailAddresses)
	cloned.ExcludedEmailAddresses = cloneCertificateStrings(certificate.ExcludedEmailAddresses)
	cloned.PermittedURIDomains = cloneCertificateStrings(certificate.PermittedURIDomains)
	cloned.ExcludedURIDomains = cloneCertificateStrings(certificate.ExcludedURIDomains)
	cloned.PermittedIPRanges = cloneCertificateIPRanges(certificate.PermittedIPRanges)
	cloned.ExcludedIPRanges = cloneCertificateIPRanges(certificate.ExcludedIPRanges)
	cloned.DNSNames = cloneCertificateStrings(certificate.DNSNames)
	cloned.EmailAddresses = cloneCertificateStrings(certificate.EmailAddresses)
	if certificate.IPAddresses != nil {
		cloned.IPAddresses = make([]net.IP, len(certificate.IPAddresses))
		for i, ip := range certificate.IPAddresses {
			cloned.IPAddresses[i] = net.IP(cloneCertificateBytes(ip))
		}
	}
	if certificate.URIs != nil {
		cloned.URIs = make([]*url.URL, len(certificate.URIs))
	}
	for i, uri := range certificate.URIs {
		if uri != nil {
			copyURI := *uri
			if uri.User != nil {
				username := uri.User.Username()
				if password, ok := uri.User.Password(); ok {
					copyURI.User = url.UserPassword(username, password)
				} else {
					copyURI.User = url.User(username)
				}
			}
			cloned.URIs[i] = &copyURI
		}
	}
	cloned.OCSPServer = cloneCertificateStrings(certificate.OCSPServer)
	cloned.IssuingCertificateURL = cloneCertificateStrings(certificate.IssuingCertificateURL)
	cloned.CRLDistributionPoints = cloneCertificateStrings(certificate.CRLDistributionPoints)
	return &cloned
}

func isStandardCertificateCurve(curve elliptic.Curve) bool {
	if curve == nil {
		return false
	}
	curveType := reflect.TypeOf(curve)
	return curveType == reflect.TypeOf(elliptic.P224()) ||
		curveType == reflect.TypeOf(elliptic.P256()) ||
		curveType == reflect.TypeOf(elliptic.P384()) ||
		curveType == reflect.TypeOf(elliptic.P521())
}

func cloneNameAttributes(attributes []pkix.AttributeTypeAndValue) []pkix.AttributeTypeAndValue {
	if attributes == nil {
		return nil
	}
	cloned := make([]pkix.AttributeTypeAndValue, len(attributes))
	for i, attribute := range attributes {
		cloned[i] = attribute
		cloned[i].Type = cloneCertificateOID(attribute.Type)
		switch value := attribute.Value.(type) {
		case nil, string, bool, int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64, float32, float64, time.Time:
			// Immutable scalar attribute values can be retained as-is.
		case []byte:
			cloned[i].Value = cloneCertificateBytes(value)
		case net.IP:
			cloned[i].Value = net.IP(cloneCertificateBytes(value))
		case asn1.ObjectIdentifier:
			cloned[i].Value = cloneCertificateOID(value)
		case asn1.BitString:
			cloned[i].Value = asn1.BitString{Bytes: cloneCertificateBytes(value.Bytes), BitLength: value.BitLength}
		case asn1.RawValue:
			cloned[i].Value = asn1.RawValue{
				Class: value.Class, Tag: value.Tag, IsCompound: value.IsCompound,
				Bytes:     cloneCertificateBytes(value.Bytes),
				FullBytes: cloneCertificateBytes(value.FullBytes),
			}
		case *asn1.RawValue:
			if value != nil {
				cloned[i].Value = &asn1.RawValue{
					Class: value.Class, Tag: value.Tag, IsCompound: value.IsCompound,
					Bytes:     cloneCertificateBytes(value.Bytes),
					FullBytes: cloneCertificateBytes(value.FullBytes),
				}
			}
		case *big.Int:
			if value != nil {
				cloned[i].Value = new(big.Int).Set(value)
			}
		case big.Int:
			cloned[i].Value = *new(big.Int).Set(&value)
		default:
			// Unknown interface values may hide mutable references. Drop them
			// rather than retaining an alias in an immutable resource snapshot.
			cloned[i].Value = nil
		}
	}
	return cloned
}

func cloneCertificateBytes(source []byte) []byte {
	if source == nil {
		return nil
	}
	cloned := make([]byte, len(source))
	copy(cloned, source)
	return cloned
}

func cloneCertificateExtensions(source []pkix.Extension) []pkix.Extension {
	if source == nil {
		return nil
	}
	cloned := make([]pkix.Extension, len(source))
	for i, extension := range source {
		cloned[i] = pkix.Extension{
			Id:    cloneCertificateOID(extension.Id),
			Value: cloneCertificateBytes(extension.Value),
		}
	}
	return cloned
}

func cloneCertificatePolicies(source []x509.OID) []x509.OID {
	if source == nil {
		return nil
	}
	cloned := make([]x509.OID, len(source))
	for i, policy := range source {
		if policy.String() == "" {
			continue
		}
		// OID stores its DER encoding in an unexported byte slice. Reparse
		// the canonical string to ensure the snapshot owns independent bytes.
		if detached, err := x509.ParseOID(policy.String()); err == nil {
			cloned[i] = detached
		}
	}
	return cloned
}

func cloneCertificateOIDs(source []asn1.ObjectIdentifier) []asn1.ObjectIdentifier {
	if source == nil {
		return nil
	}
	cloned := make([]asn1.ObjectIdentifier, len(source))
	for i, oid := range source {
		cloned[i] = cloneCertificateOID(oid)
	}
	return cloned
}

func cloneCertificateOID(source asn1.ObjectIdentifier) asn1.ObjectIdentifier {
	if source == nil {
		return nil
	}
	cloned := make(asn1.ObjectIdentifier, len(source))
	copy(cloned, source)
	return cloned
}

func cloneCertificateStrings(source []string) []string {
	if source == nil {
		return nil
	}
	cloned := make([]string, len(source))
	copy(cloned, source)
	return cloned
}

func cloneCertificateIPRanges(source []*net.IPNet) []*net.IPNet {
	if source == nil {
		return nil
	}
	cloned := make([]*net.IPNet, len(source))
	for i, network := range source {
		if network != nil {
			cloned[i] = &net.IPNet{
				IP:   net.IP(cloneCertificateBytes(network.IP)),
				Mask: net.IPMask(cloneCertificateBytes(network.Mask)),
			}
		}
	}
	return cloned
}
