package goheadless

import (
	"math"
	"bytes"
	"context"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/asn1"
	"errors"
	"fmt"
	"image"
	"image/png"
	"io"
	"math/big"
	"mime/multipart"
	"net"
	"net/http"
	"net/http/httptest"
	"net/textproto"
	"net/url"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	headlessjs "github.com/jilieryuyi/go-headless/js"
)

type cancelOnSecondStylesheetParse struct {
	calls int
	onSecondParse func()
}

func (p *cancelOnSecondStylesheetParse) ParseStylesheet(ctx context.Context, source string, _ *url.URL) (*StylesheetModel, error) {
	p.calls++
	if p.calls == 2 {
		p.onSecondParse()
		return nil, ctx.Err()
	}
	return &StylesheetModel{Source: source}, nil
}

// observedErrContext exposes the first Navigate context preflight so a test
// can cancel while the caller is blocked on Page.navigation.mu.
type observedErrContext struct {
	context.Context
	firstErr chan struct{}
	once sync.Once
}

func (c *observedErrContext) Err() error {
	c.once.Do(func() { close(c.firstErr) })
	return c.Context.Err()
}



func TestBrowserContextCookieJarsAreSharedWithinAndIsolatedAcrossContexts(t *testing.T) {
	var seenCookies []string
	var seenCookiesMu sync.Mutex
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seenCookiesMu.Lock()
		seenCookies = append(seenCookies, r.Header.Get("Cookie"))
		seenCookiesMu.Unlock()
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte("<!doctype html><html><body>ok</body></html>"))
	}))
	defer server.Close()
	parsedURL, err := url.Parse(server.URL)
	if err != nil { t.Fatal(err) }

	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	first, err := browser.NewContext()
	if err != nil { t.Fatal(err) }
	second, err := browser.NewContext()
	if err != nil { t.Fatal(err) }
	firstPage, err := first.NewPage()
	if err != nil { t.Fatal(err) }
	secondPage, err := second.NewPage()
	if err != nil { t.Fatal(err) }

	firstJar := first.CookieJar()
	secondJar := second.CookieJar()
	if firstJar == nil || secondJar == nil { t.Fatal("context cookie jar is nil") }
	firstJar.SetCookies(parsedURL, []*http.Cookie{{Name:"session", Value:"first", Path:"/"}})
	if got := firstJar.Cookies(parsedURL); len(got) != 1 || got[0].Value != "first" {
		t.Fatalf("first context cookies = %#v, want session=first", got)
	}
	if got := secondJar.Cookies(parsedURL); len(got) != 0 {
		t.Fatalf("second context inherited first context cookies: %#v", got)
	}
	if err := firstPage.Navigate(context.Background(), server.URL); err != nil { t.Fatal(err) }
	if err := secondPage.Navigate(context.Background(), server.URL); err != nil { t.Fatal(err) }
	seenCookiesMu.Lock()
	gotRequests := append([]string(nil), seenCookies...)
	seenCookiesMu.Unlock()
	if len(gotRequests) != 2 || gotRequests[0] != "session=first" || gotRequests[1] != "" {
		t.Fatalf("navigation Cookie headers = %#v, want [session=first, empty]", gotRequests)
	}
	if got := firstPage.client.Jar.Cookies(parsedURL); len(got) != 1 || got[0].Value != "first" {
		t.Fatalf("first page client cookie jar = %#v, want session=first", got)
	}
	if got := secondPage.client.Jar.Cookies(parsedURL); len(got) != 0 {
		t.Fatalf("second page client received another context's cookies: %#v", got)
	}
	if err := first.Close(); err != nil { t.Fatal(err) }
	if first.CookieJar() != nil { t.Fatal("closed context still exposes its cookie jar") }
	if got := second.CookieJar().Cookies(parsedURL); len(got) != 0 {
		t.Fatalf("closing first context changed second context cookies: %#v", got)
	}
}

func TestBrowserContextPagesShareTheirContextCookieJar(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte("<!doctype html><html><body>ok</body></html>"))
	}))
	defer server.Close()
	parsedURL, err := url.Parse(server.URL)
	if err != nil { t.Fatal(err) }
	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	ctx, err := browser.NewContext()
	if err != nil { t.Fatal(err) }
	first, err := ctx.NewPage()
	if err != nil { t.Fatal(err) }
	second, err := ctx.NewPage()
	if err != nil { t.Fatal(err) }
	if first.client.Jar != second.client.Jar {
		t.Fatal("pages in one context do not share the context cookie jar")
	}
	first.client.Jar.SetCookies(parsedURL, []*http.Cookie{{Name:"shared", Value:"yes", Path:"/"}})
	if got := second.client.Jar.Cookies(parsedURL); len(got) != 1 || got[0].Value != "yes" {
		t.Fatalf("second page did not observe shared context cookie: %#v", got)
	}
}


func TestStorageOperationsPreserveInsertionOrder(t *testing.T) {
	storage := NewStorage()
	if storage.Length() != 0 { t.Fatal("new storage is not empty") }
	if _, ok := storage.GetItem("missing"); ok { t.Fatal("missing key unexpectedly exists") }
	storage.SetItem("first", "1")
	storage.SetItem("second", "2")
	storage.SetItem("first", "updated")
	if storage.Length() != 2 { t.Fatalf("storage length = %d, want 2", storage.Length()) }
	if got, ok := storage.GetItem("first"); !ok || got != "updated" { t.Fatalf("first value = %q, %v", got, ok) }
	if got, ok := storage.Key(0); !ok || got != "first" { t.Fatalf("key 0 = %q, %v", got, ok) }
	if got, ok := storage.Key(1); !ok || got != "second" { t.Fatalf("key 1 = %q, %v", got, ok) }
	if _, ok := storage.Key(-1); ok { t.Fatal("negative key index unexpectedly succeeded") }
	storage.RemoveItem("first")
	if got, ok := storage.Key(0); !ok || got != "second" { t.Fatalf("key after removal = %q, %v", got, ok) }
	storage.Clear()
	if storage.Length() != 0 { t.Fatal("Clear did not empty storage") }
}

func TestBrowserContextLocalStorageIsOriginScopedAndContextIsolated(t *testing.T) {
	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	first, err := browser.NewContext()
	if err != nil { t.Fatal(err) }
	second, err := browser.NewContext()
	if err != nil { t.Fatal(err) }
	a, err := first.LocalStorage("HTTPS://Example.COM:443/path?q=1")
	if err != nil { t.Fatal(err) }
	b, err := first.LocalStorage("https://example.com/another")
	if err != nil { t.Fatal(err) }
	if a != b { t.Fatal("equivalent origins did not share LocalStorage") }
	httpDefault, err := first.LocalStorage("HTTP://EXAMPLE.COM:080/any")
	if err != nil { t.Fatal(err) }
	httpCanonical, err := first.LocalStorage("http://example.com")
	if err != nil { t.Fatal(err) }
	if httpDefault != httpCanonical { t.Fatal("default HTTP port was not canonicalized") }
	a.SetItem("token", "first-context")
	if got, ok := b.GetItem("token"); !ok || got != "first-context" { t.Fatalf("same-origin value = %q, %v", got, ok) }
	otherOrigin, err := first.LocalStorage("https://sub.example.com")
	if err != nil { t.Fatal(err) }
	if _, ok := otherOrigin.GetItem("token"); ok { t.Fatal("different origin inherited LocalStorage") }
	otherContext, err := second.LocalStorage("https://example.com")
	if err != nil { t.Fatal(err) }
	if _, ok := otherContext.GetItem("token"); ok { t.Fatal("different context inherited LocalStorage") }
	if _, err := first.LocalStorage("file:///tmp/page.html"); err == nil { t.Fatal("file URL accepted as storage origin") }
	if _, err := first.LocalStorage("https://user:pass@example.com"); err == nil { t.Fatal("URL with user info accepted as storage origin") }
	if err := first.Close(); err != nil { t.Fatal(err) }
	if _, err := first.LocalStorage("https://example.com"); err == nil { t.Fatal("closed context returned LocalStorage") }
}

func TestPageSessionStorageIsIndependentAndReleasedOnClose(t *testing.T) {
	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	ctx, err := browser.NewContext()
	if err != nil { t.Fatal(err) }
	first, err := ctx.NewPage()
	if err != nil { t.Fatal(err) }
	second, err := ctx.NewPage()
	if err != nil { t.Fatal(err) }
	if first.SessionStorage() == nil || second.SessionStorage() == nil { t.Fatal("page SessionStorage is nil") }
	if first.SessionStorage() == second.SessionStorage() { t.Fatal("different pages share SessionStorage") }
	first.SessionStorage().SetItem("tab", "one")
	if _, ok := second.SessionStorage().GetItem("tab"); ok { t.Fatal("second page inherited first page SessionStorage") }
	if err := first.Close(); err != nil { t.Fatal(err) }
	if first.SessionStorage() != nil { t.Fatal("closed page still exposes SessionStorage") }
}

func TestSameOriginURL(t *testing.T) {
	tests := []struct {
		name string
		left string
		right string
		want bool
	}{
		{name: "same origin", left: "https://example.test/a", right: "https://example.test/b", want: true},
		{name: "host case and default port", left: "HTTPS://EXAMPLE.TEST:443/a", right: "https://example.test/b", want: true},
		{name: "explicit non-default port", left: "https://example.test:8443/a", right: "https://example.test:8443/b", want: true},
		{name: "explicit default port", left: "http://example.test:80/a", right: "http://example.test/b", want: true},
		{name: "zero-padded default port", left: "https://example.test:00443/a", right: "https://example.test/b", want: true},
		{name: "IPv6 host", left: "https://[2001:db8::1]:443/a", right: "https://[2001:db8::1]/b", want: true},
		{name: "invalid out-of-range port", left: "https://example.test:65536/a", right: "https://example.test:65536/b", want: false},
		{name: "different port", left: "https://example.test:8443/a", right: "https://example.test/b", want: false},
		{name: "different scheme", left: "http://example.test/a", right: "https://example.test/a", want: false},
		{name: "different host", left: "https://a.example.test/", right: "https://b.example.test/", want: false},
		{name: "opaque about blank", left: "about:blank", right: "https://example.test/", want: false},
		{name: "opaque data URL", left: "data:text/html,hello", right: "data:text/html,hello", want: false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			left, err := url.Parse(test.left)
			if err != nil { t.Fatal(err) }
			right, err := url.Parse(test.right)
			if err != nil { t.Fatal(err) }
			if got := sameOriginURL(left, right); got != test.want {
				t.Fatalf("sameOriginURL(%q, %q) = %v, want %v", test.left, test.right, got, test.want)
			}
		})
	}
}


func TestIframeContentDocumentExposesRuntimeSafeFacade(t *testing.T) {
	parentServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/child" {
			_, _ = w.Write([]byte(`<html><head><title>child title</title></head><body><p id="child-content">child document</p></body></html>`))
			return
		}
		if r.URL.Path == "/child-next" {
			_, _ = w.Write([]byte(`<html><body><p id="next">next document</p></body></html>`))
			return
		}
		_, _ = w.Write([]byte(`<html><body><iframe id="child"></iframe></body></html>`))
	}))
	defer parentServer.Close()
	crossOriginServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`<html><body><p id="cross">cross origin</p></body></html>`))
	}))
	defer crossOriginServer.Close()

	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }
	defer page.Close()
	if err := page.Navigate(context.Background(), parentServer.URL); err != nil { t.Fatal(err) }
	children := page.MainFrame().Children()
	if len(children) != 1 { t.Fatalf("child frame count = %d, want 1", len(children)) }
	child := children[0]
	if err := child.Navigate(context.Background(), parentServer.URL+"/child"); err != nil { t.Fatal(err) }

	value, err := page.Eval(context.Background(), `(() => {
		const frame = document.getElementById("child");
		const first = frame.contentDocument;
		globalThis.savedDocument = first;
		globalThis.savedFrame = frame;
		const matches = first.querySelectorAll("p");
		const selected = first.querySelector("#child-content");
		const byID = first.getElementById("child-content");
		const root = first.documentElement;
		const body = first.body;
		return JSON.stringify([
			first !== null,
			first === frame.contentDocument,
			matches.length,
			matches[0].tagName,
			matches[0].id,
			matches[0].textContent,
			selected.id,
			byID.tagName,
			byID.textContent,
			first.getElementById("missing") === null,
			first.title,
			first.URL,
			first.readyState,
			root.tagName,
			root.textContent,
			body.tagName,
			body.textContent
		]);
	})()`)
	if err != nil { t.Fatal(err) }
	want := `[true,true,1,"P","child-content","child document","child-content","P","child document",true,"child title","`+parentServer.URL+`/child","complete","HTML","child titlechild document","BODY","child document"]`
	if got := fmt.Sprint(value); got != want {
		t.Fatalf("same-origin contentDocument facade = %s", got)
	}

	if err := child.Navigate(context.Background(), parentServer.URL+"/child-next"); err != nil { t.Fatal(err) }
	value, err = page.Eval(context.Background(), `(() => {
		const frame = document.getElementById("child");
		const next = frame.contentDocument;
		return JSON.stringify([next !== null, next !== globalThis.savedDocument, next.querySelector("#next").textContent]);
	})()`)
	if err != nil { t.Fatal(err) }
	if got := fmt.Sprint(value); got != `[true,true,"next document"]` {
		t.Fatalf("contentDocument after child navigation = %s", got)
	}
	if _, err := page.Eval(context.Background(), `savedDocument.querySelectorAll("p")`); err == nil {
		t.Fatal("stale contentDocument facade remained usable after child navigation")
	}
	if _, err := page.Eval(context.Background(), `savedDocument.URL`); err == nil {
		t.Fatal("stale contentDocument metadata accessor remained usable after child navigation")
	}
	for _, expression := range []string{
		`savedDocument.title`,
		`savedDocument.readyState`,
		`savedDocument.documentElement`,
		`savedDocument.body`,
			`savedDocument.getElementById("child-content")`,
			`savedDocument.querySelector("#child-content")`,
			`savedDocument.querySelectorAll("p")`,
	} {
		if _, err := page.Eval(context.Background(), expression); err == nil {
			t.Errorf("stale contentDocument operation %q remained usable after child navigation", expression)
		}
	}

	if err := child.Navigate(context.Background(), crossOriginServer.URL); err != nil { t.Fatal(err) }
	if got := child.URL(); got != crossOriginServer.URL {
		t.Fatalf("cross-origin child URL = %q, want %q", got, crossOriginServer.URL)
	}
	if child.WindowProxy().SameOrigin(page.MainFrame().WindowProxy()) {
		t.Fatal("cross-origin child WindowProxy still reports same-origin after navigation")
	}
	value, err = page.Eval(context.Background(), `document.getElementById("child").contentDocument === null`)
	if err != nil { t.Fatal(err) }
	if got := fmt.Sprint(value); got != "true" { t.Fatalf("cross-origin contentDocument = %s, want true for null", got) }
	// Reading contentDocument reconciles the parent Frame tree. That sync must
	// not overwrite the child's already-committed cross-origin origin.
	if child.WindowProxy().SameOrigin(page.MainFrame().WindowProxy()) {
		t.Fatal("parent Frame-tree sync restored the child's inherited origin after cross-origin navigation")
	}
	// The full main-Document reconciliation path must preserve an existing
	// child browsing context's committed origin as well.
	mainDocument := page.Document()
	page.jsMu.Lock()
	page.syncFrameTreeLocked(mainDocument)
	page.jsMu.Unlock()
	if child.WindowProxy().SameOrigin(page.MainFrame().WindowProxy()) {
		t.Fatal("full Frame-tree sync restored the child's inherited origin after cross-origin navigation")
	}

	if _, err := page.Eval(context.Background(), `document.body.removeChild(document.getElementById("child"))`); err != nil { t.Fatal(err) }
	value, err = page.Eval(context.Background(), `savedFrame.contentDocument === null`)
	if err != nil { t.Fatal(err) }
	if got := fmt.Sprint(value); got != "true" { t.Fatalf("detached contentDocument = %s, want true for null", got) }
	for _, expression := range []string{
		`savedDocument.title`,
		`savedDocument.URL`,
		`savedDocument.readyState`,
		`savedDocument.documentElement`,
		`savedDocument.body`,
			`savedDocument.getElementById("child-content")`,
			`savedDocument.querySelector("#child-content")`,
			`savedDocument.querySelectorAll("p")`,
	} {
		if _, err := page.Eval(context.Background(), expression); err == nil {
			t.Errorf("detached contentDocument operation %q remained usable", expression)
		}
	}
}

func TestIframeContentWindowExposesRuntimeSafeProxy(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`<html><body><iframe id="child"></iframe></body></html>`))
	}))
	defer server.Close()
	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }
	if err := page.Navigate(context.Background(), server.URL); err != nil { t.Fatal(err) }
	value, err := page.Eval(context.Background(), `(() => {
		const frame = document.getElementById("child");
		const first = frame.contentWindow;
		return JSON.stringify([
			first === frame.contentWindow,
			first.closed === false,
			first.url === "about:blank",
			first.sameOrigin() === true
		]);
	})()`)
	if err != nil { t.Fatal(err) }
	if got := fmt.Sprint(value); got != `[true,true,true,true]` { t.Fatalf("contentWindow checks = %s, want [true,true,true,true]", got) }
}

func TestIframeContentWindowTracksCrossOriginNavigationAndDetach(t *testing.T) {
	parentServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`<html><body><iframe id="child"></iframe></body></html>`))
	}))
	defer parentServer.Close()
	childServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`<html><body>child</body></html>`))
	}))
	defer childServer.Close()
	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }
	if err := page.Navigate(context.Background(), parentServer.URL); err != nil { t.Fatal(err) }
	value, err := page.Eval(context.Background(), `(() => {
		globalThis.savedChildWindow = document.getElementById("child").contentWindow;
		return JSON.stringify([savedChildWindow.closed, savedChildWindow.sameOrigin()]);
	})()`)
	if err != nil { t.Fatal(err) }
	if got := fmt.Sprint(value); got != `[false,true]` { t.Fatalf("initial contentWindow state = %s, want [false,true]", got) }

	children := page.MainFrame().Children()
	if len(children) != 1 { t.Fatalf("child frame count = %d, want 1", len(children)) }
	child := children[0]
	if err := child.Navigate(context.Background(), childServer.URL+"/cross-origin"); err != nil { t.Fatalf("navigate child cross-origin: %v", err) }
	value, err = page.Eval(context.Background(), `JSON.stringify([savedChildWindow.closed, savedChildWindow.sameOrigin(), savedChildWindow.url])`)
	if err != nil { t.Fatal(err) }
	if got, want := fmt.Sprint(value), fmt.Sprintf(`[false,false,%q]`, childServer.URL+"/cross-origin"); got != want {
		t.Fatalf("contentWindow after cross-origin navigation = %s, want %s", got, want)
	}

	oldProxy := child.WindowProxy()
	if oldProxy == nil { t.Fatal("child Frame lost its WindowProxy before parent navigation") }
	emptyParent := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`<html><body>replacement</body></html>`))
	}))
	defer emptyParent.Close()
	if err := page.Navigate(context.Background(), emptyParent.URL); err != nil { t.Fatalf("replace parent document: %v", err) }
	if !oldProxy.Closed() { t.Fatal("child WindowProxy remained open after parent navigation detached its Frame") }
}

func TestIframeContentWindowTracksJavaScriptRemoveAndReinsert(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`<html><body><iframe id="child"></iframe></body></html>`))
	}))
	defer server.Close()
	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }
	if err := page.Navigate(context.Background(), server.URL); err != nil { t.Fatal(err) }

	value, err := page.Eval(context.Background(), `(() => {
		globalThis.savedFrameElement = document.getElementById("child");
		globalThis.savedFrameWindow = savedFrameElement.contentWindow;
		return JSON.stringify([savedFrameWindow.closed, savedFrameWindow.url]);
	})()`)
	if err != nil { t.Fatal(err) }
	if got := fmt.Sprint(value); got != `[false,"about:blank"]` {
		t.Fatalf("initial iframe proxy = %s, want [false,about:blank]", got)
	}

	value, err = page.Eval(context.Background(), `(() => {
		document.body.removeChild(savedFrameElement);
		return JSON.stringify([savedFrameWindow.closed, document.getElementById("child") === null]);
	})()`)
	if err != nil { t.Fatal(err) }
	if got := fmt.Sprint(value); got != `[true,true]` {
		t.Fatalf("removed iframe proxy state = %s, want [true,true]", got)
	}

	value, err = page.Eval(context.Background(), `(() => {
		const generations = [];
		let previous = savedFrameWindow;
		for (let i = 0; i < 3; i++) {
			document.body.appendChild(savedFrameElement);
			const next = savedFrameElement.contentWindow;
			generations.push(next !== previous, next.closed === false, next.url === "about:blank", previous.closed === true);
			document.body.removeChild(savedFrameElement);
			generations.push(next.closed === true);
			previous = next;
		}
		return JSON.stringify(generations);
	})()`)
	if err != nil { t.Fatal(err) }
	if got := fmt.Sprint(value); got != `[true,true,true,true,true,true,true,true,true,true,true,true,true,true,true]` {
		t.Fatalf("repeated iframe proxy generations = %s, want fifteen true values", got)
	}
	if children := page.MainFrame().Children(); len(children) != 0 {
		t.Fatalf("iframe child count after repeated detach = %d, want 0", len(children))
	}
}

func TestFrameInitialAboutBlankInheritsCreatorOrigin(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`<html><body><iframe id="child"></iframe></body></html>`))
	}))
	defer server.Close()
	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }
	if err := page.Navigate(context.Background(), server.URL); err != nil { t.Fatal(err) }
	children := page.MainFrame().Children()
	if len(children) != 1 { t.Fatalf("child frame count = %d, want 1", len(children)) }
	child := children[0]
	if child.URL() != "about:blank" { t.Fatalf("initial child URL = %q, want about:blank", child.URL()) }
	if !sameOriginFrame(page.MainFrame(), child) { t.Fatal("initial about:blank child did not inherit creator origin") }
	mainProxy := page.MainFrame().WindowProxy()
	childProxy := child.WindowProxy()
	if mainProxy == nil || childProxy == nil { t.Fatal("attached Frame did not produce a WindowProxy") }
	initialMainDocument, initialMainGeneration, mainSnapshotErr := mainProxy.DocumentSnapshotFor(mainProxy)
	if mainSnapshotErr != nil || initialMainDocument != page.Document() || initialMainGeneration == 0 {
		t.Fatalf("initial main Document snapshot = (%p, %d), %v; want active Document and non-zero generation", initialMainDocument, initialMainGeneration, mainSnapshotErr)
	}
	if child.WindowProxy() != childProxy { t.Fatal("Frame.WindowProxy did not preserve proxy identity") }
	if !mainProxy.SameOrigin(childProxy) { t.Fatal("initial about:blank WindowProxy did not expose inherited same-origin state") }
	childDocument, accessErr := childProxy.DocumentFor(mainProxy)
	if accessErr != nil || childDocument != child.Document() {
		t.Fatalf("same-origin child Document access = %p, %v; want %p", childDocument, accessErr, child.Document())
	}
	initialSnapshot, initialGeneration, snapshotErr := childProxy.DocumentSnapshotFor(mainProxy)
	if snapshotErr != nil || initialSnapshot != childDocument || initialGeneration == 0 {
		t.Fatalf("initial child Document snapshot = (%p, %d), %v; want active Document and non-zero generation", initialSnapshot, initialGeneration, snapshotErr)
	}
	if generationDocument, generationErr := childProxy.DocumentForGeneration(mainProxy, initialGeneration); generationErr != nil || generationDocument != initialSnapshot {
		t.Fatalf("initial generation-checked Document = (%p, %v), want %p", generationDocument, generationErr, initialSnapshot)
	}
	parentDocument, accessErr := mainProxy.DocumentFor(childProxy)
	if accessErr != nil || parentDocument != page.Document() {
		t.Fatalf("inherited-origin parent Document access = %p, %v; want %p", parentDocument, accessErr, page.Document())
	}
	if child.origin == nil || child.origin.Host != mustParseURL(t, server.URL).Host { t.Fatalf("inherited child origin = %v, want %s", child.origin, server.URL) }

	initialChildDocument := child.Document()
	if err := child.Navigate(context.Background(), server.URL+"/same-origin-child"); err != nil {
		t.Fatalf("navigate child to same origin: %v", err)
	}
	if !mainProxy.SameOrigin(childProxy) {
		t.Fatal("same-origin child navigation unexpectedly changed WindowProxy origin")
	}
	committedSameOriginDocument, accessErr := childProxy.DocumentFor(mainProxy)
	if accessErr != nil || committedSameOriginDocument != child.Document() {
		t.Fatalf("same-origin navigation Document access = %p, %v; want current child Document %p", committedSameOriginDocument, accessErr, child.Document())
	}
	if committedSameOriginDocument == initialChildDocument {
		t.Fatal("same-origin navigation retained the previous child Document")
	}
	committedSnapshot, committedGeneration, snapshotErr := childProxy.DocumentSnapshotFor(mainProxy)
	if snapshotErr != nil || committedSnapshot != committedSameOriginDocument || committedGeneration <= initialGeneration {
		t.Fatalf("post-navigation child Document snapshot = (%p, %d), %v; want new Document and greater generation", committedSnapshot, committedGeneration, snapshotErr)
	}
	if _, staleErr := childProxy.DocumentForGeneration(mainProxy, initialGeneration); staleErr == nil {
		t.Fatal("previous child Document generation remained valid after navigation")
	}
	if _, staleQueryErr := childProxy.QuerySelectorAllSnapshot(context.Background(), mainProxy, initialGeneration, "#child"); staleQueryErr == nil {
		t.Fatal("previous child Document generation remained queryable after navigation")
	}
	if currentDocument, currentErr := childProxy.DocumentForGeneration(mainProxy, committedGeneration); currentErr != nil || currentDocument != committedSnapshot {
		t.Fatalf("current generation-checked Document = (%p, %v), want %p", currentDocument, currentErr, committedSnapshot)
	}
	elementSnapshots, queryErr := childProxy.QuerySelectorAllSnapshot(context.Background(), mainProxy, committedGeneration, "#child")
	if queryErr != nil {
		t.Fatalf("same-origin child owner-thread selector snapshot: %v", queryErr)
	}
	if len(elementSnapshots) != 1 || elementSnapshots[0].TagName != "iframe" || elementSnapshots[0].ID != "child" {
		t.Fatalf("child owner-thread selector snapshots = %#v, want one iframe#child", elementSnapshots)
	}
	if _, accessErr := mainProxy.DocumentFor(childProxy); accessErr != nil {
		t.Fatalf("same-origin child navigation lost parent Document access: %v", accessErr)
	}

	childServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`<html><body><iframe id="nested"></iframe></body></html>`))
	}))
	defer childServer.Close()
	if err := child.Navigate(context.Background(), childServer.URL+"/child"); err != nil {
		t.Fatalf("navigate inherited child cross-origin: %v", err)
	}
	if sameOriginFrame(page.MainFrame(), child) { t.Fatal("child retained inherited origin after cross-origin navigation commit") }
	if mainProxy.SameOrigin(childProxy) { t.Fatal("WindowProxy retained same-origin state after child navigation") }
	if _, accessErr := childProxy.DocumentFor(mainProxy); accessErr == nil {
		t.Fatal("cross-origin parent unexpectedly accessed child Document")
	}
	if _, queryErr := childProxy.QuerySelectorAllSnapshot(context.Background(), mainProxy, committedGeneration, "#child"); queryErr == nil {
		t.Fatal("cross-origin parent unexpectedly queried child Document snapshot")
	}
	if _, accessErr := mainProxy.DocumentFor(childProxy); accessErr == nil {
		t.Fatal("cross-origin child unexpectedly accessed parent Document")
	}
	if childProxy.Closed() { t.Fatal("navigated child WindowProxy unexpectedly reports closed") }
	if child.origin == nil || child.origin.Host != mustParseURL(t, childServer.URL).Host {
		t.Fatalf("committed child origin = %v, want %s", child.origin, childServer.URL)
	}
	nested := child.Children()
	if len(nested) != 1 { t.Fatalf("nested frame count = %d, want 1", len(nested)) }
	if !sameOriginFrame(child, nested[0]) { t.Fatal("nested initial about:blank did not inherit the committed child origin") }

	otherPage, err := browser.NewPage()
	if err != nil { t.Fatal(err) }
	if err := otherPage.Navigate(context.Background(), server.URL); err != nil { t.Fatal(err) }
	if sameOriginFrame(page.MainFrame(), otherPage.MainFrame()) { t.Fatal("Frames from different Pages were considered same-origin peers") }
	if _, accessErr := mainProxy.DocumentFor(otherPage.MainFrame().WindowProxy()); accessErr == nil {
		t.Fatal("WindowProxy exposed a Document across unrelated Pages")
	}

	if err := page.Document().QuerySelector("body").RemoveChild(child.Element()); err != nil {
		t.Fatalf("detach child iframe: %v", err)
	}
	if sameOriginFrame(page.MainFrame(), child) { t.Fatal("detached child Frame remained eligible for same-origin access") }
	if _, accessErr := childProxy.DocumentFor(mainProxy); accessErr == nil {
		t.Fatal("detached child WindowProxy exposed its Document")
	}
	if _, queryErr := childProxy.QuerySelectorAllSnapshot(context.Background(), mainProxy, committedGeneration, "#child"); queryErr == nil {
		t.Fatal("detached child WindowProxy exposed a Document snapshot")
	}
	if !childProxy.Closed() { t.Fatal("detached child WindowProxy did not report closed") }
	if childProxy.URL() != "" { t.Fatalf("detached child WindowProxy URL = %q, want empty", childProxy.URL()) }
	if err := childProxy.Navigate(context.Background(), childServer.URL); err == nil {
		t.Fatal("detached child WindowProxy unexpectedly navigated")
	}
	if err := page.Navigate(context.Background(), server.URL+"/main-navigation"); err != nil {
		t.Fatalf("navigate parent Page: %v", err)
	}
	updatedMainDocument, updatedMainGeneration, mainSnapshotErr := mainProxy.DocumentSnapshotFor(mainProxy)
	if mainSnapshotErr != nil || updatedMainDocument != page.Document() || updatedMainGeneration <= initialMainGeneration {
		t.Fatalf("post-navigation main Document snapshot = (%p, %d), %v; want new Document and greater generation", updatedMainDocument, updatedMainGeneration, mainSnapshotErr)
	}
	if _, staleErr := mainProxy.DocumentForGeneration(mainProxy, initialMainGeneration); staleErr == nil {
		t.Fatal("previous main Document generation remained valid after Page navigation")
	}
	if err := page.Close(); err != nil {
		t.Fatalf("close parent Page: %v", err)
	}
	closedDocument, closedGeneration, closedErr := mainProxy.DocumentSnapshotFor(mainProxy)
	if closedErr == nil {
		t.Fatal("closed Page main Frame still exposed its Document")
	}
	if closedDocument != nil || closedGeneration != 0 {
		t.Fatalf("closed Page main Document snapshot = (%p, %d), want nil and zero", closedDocument, closedGeneration)
	}
	if err := otherPage.Close(); err != nil { t.Fatal(err) }
}

func mustParseURL(t *testing.T, raw string) *url.URL {
	t.Helper()
	parsed, err := url.Parse(raw)
	if err != nil { t.Fatal(err) }
	return parsed
}

func TestPageMainFrameNavigationDelegatesToPage(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/start" {
			http.Redirect(w, r, "/final", http.StatusFound)
			return
		}
		_, _ = w.Write([]byte("<html><head><title>Main frame ready</title></head><body>main frame ready</body></html>"))
	}))
	defer server.Close()

	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }

	frame := page.MainFrame()
	if frame == nil { t.Fatal("Page.MainFrame returned nil") }
	if frame != page.MainFrame() { t.Fatal("Page.MainFrame did not return a stable handle") }
	if !frame.IsMainFrame() { t.Fatal("Page.MainFrame handle is not marked as the main frame") }
	if frame.Page() != page { t.Fatal("main frame does not reference its owning Page") }
	if frame.URL() != "" || page.URL() != "" { t.Fatal("new main frame unexpectedly has a committed URL") }

	if err := frame.Navigate(context.Background(), server.URL+"/start"); err != nil {
		t.Fatalf("main-frame navigation: %v", err)
	}
	wantURL := server.URL + "/final"
	if frame.URL() != wantURL { t.Fatalf("main frame URL = %q, want %q", frame.URL(), wantURL) }
	if page.URL() != wantURL { t.Fatalf("Page URL = %q, want %q", page.URL(), wantURL) }
	if got, err := page.Title(); err != nil {
		t.Fatalf("read committed main-frame document: %v", err)
	} else if got != "Main frame ready" {
		t.Fatalf("committed main-frame title = %q, want Main frame ready", got)
	}

	if err := page.Close(); err != nil { t.Fatal(err) }
	if err := frame.Navigate(context.Background(), server.URL+"/final"); err == nil {
		t.Fatal("main-frame navigation succeeded after the owning Page was closed")
	}
}

func TestPageFrameTreeOwnershipAndSnapshots(t *testing.T) {
	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }

	main := page.MainFrame()
	if main == nil || !main.IsMainFrame() { t.Fatal("Page.MainFrame did not return a main frame") }
	if main.Parent() != nil { t.Fatal("main frame unexpectedly has a parent") }

	child, err := page.newChildFrame(main)
	if err != nil { t.Fatalf("create child frame: %v", err) }
	grandchild, err := page.newChildFrame(child)
	if err != nil { t.Fatalf("create grandchild frame: %v", err) }
	if child.Page() != page || grandchild.Page() != page { t.Fatal("descendant frame has incorrect Page owner") }
	if child.IsMainFrame() || grandchild.IsMainFrame() { t.Fatal("descendant frame reported itself as the main frame") }
	if child.Parent() != main || grandchild.Parent() != child { t.Fatal("frame parent relationship is incorrect") }
	if got := main.Children(); len(got) != 1 || got[0] != child { t.Fatalf("main frame children = %#v, want the child frame", got) }
	if got := child.Children(); len(got) != 1 || got[0] != grandchild { t.Fatalf("child frame children = %#v, want the grandchild frame", got) }

	// Children returns a defensive snapshot; callers cannot mutate the tree.
	snapshot := main.Children()
	snapshot[0] = nil
	if got := main.Children(); len(got) != 1 || got[0] != child { t.Fatal("mutating Children snapshot changed the frame tree") }
	if got := child.URL(); got != "" { t.Fatalf("un-navigated child frame URL = %q, want empty", got) }
	if child.Element() != nil { t.Fatal("synthetic child frame unexpectedly has an owning iframe element") }
	if err := child.Navigate(context.Background(), "http://example.test/"); err == nil {
		t.Fatal("child frame navigation unexpectedly succeeded before independent frame documents are supported")
	}
	if _, err := page.newChildFrame(&Frame{}); err == nil {
		t.Fatal("accepted a parent frame that is not attached to this Page")
	}
	if err := page.Close(); err != nil { t.Fatal(err) }
	if _, err := page.newChildFrame(main); err == nil {
		t.Fatal("created a child frame after the owning Page was closed")
	}
}

func TestPageFrameTreeTracksCommittedIframeElements(t *testing.T) {
	var requestCount atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if requestCount.Add(1) == 1 {
			_, _ = w.Write([]byte(`<html><body><iframe id="first" src="/child"></iframe><iframe id="second"></iframe></body></html>`))
			return
		}
		_, _ = w.Write([]byte(`<html><body><iframe id="replacement"></iframe></body></html>`))
	}))
	defer server.Close()

	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }
	if err := page.Navigate(context.Background(), server.URL+"/initial"); err != nil {
		t.Fatalf("navigate to iframe document: %v", err)
	}

	main := page.MainFrame()
	children := main.Children()
	if len(children) != 2 {
		t.Fatalf("main frame child count = %d, want 2", len(children))
	}
	for i, wantID := range []string{"first", "second"} {
		owner := children[i].Element()
		if owner == nil { t.Fatalf("child frame %d has no iframe owner element", i) }
		if got, ok := owner.GetAttribute("id"); !ok || got != wantID {
			t.Fatalf("child frame %d owner id = %q, %v; want %q", i, got, ok, wantID)
		}
		if children[i].Parent() != main || children[i].IsMainFrame() {
			t.Fatalf("child frame %d has incorrect tree identity", i)
		}
	}
	oldChild := children[0]
	if err := page.Navigate(context.Background(), server.URL+"/replacement"); err != nil {
		t.Fatalf("navigate to replacement iframe document: %v", err)
	}
	children = main.Children()
	if len(children) != 1 { t.Fatalf("replacement main frame child count = %d, want 1", len(children)) }
	if got, ok := children[0].Element().GetAttribute("id"); !ok || got != "replacement" {
		t.Fatalf("replacement iframe owner id = %q, %v; want replacement", got, ok)
	}
	if children[0] == oldChild {
		t.Fatal("new document reused a child frame from the previous document")
	}
}

func TestChildFrameScriptObserverCancellationKeepsPreviousDocument(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/parent":
			_, _ = io.WriteString(w, "<html><body><iframe id='child'></iframe></body></html>")
		case "/child":
			_, _ = io.WriteString(w, "<html><head><script src='/child.js'></script></head><body>candidate</body></html>")
		case "/child.js":
			_, _ = io.WriteString(w, "globalThis.childScriptRan = true")
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }
	if err := page.Navigate(context.Background(), server.URL+"/parent"); err != nil {
		t.Fatalf("navigate parent: %v", err)
	}
	children := page.MainFrame().Children()
	if len(children) != 1 { t.Fatalf("child frames = %d, want 1", len(children)) }
	child := children[0]
	previousDocument := child.Document()
	previousURL := child.URL()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var observerCalls atomic.Int32
	var executions atomic.Int32
	page.pipeline.scriptExecutor = ScriptExecutorFunc(func(context.Context, ScriptExecution) error {
		executions.Add(1)
		return nil
	})
	page.OnRequest(func(request *http.Request, _ *http.Response) {
		if request.URL.Path == "/child.js" {
			observerCalls.Add(1)
			cancel()
		}
	})

	err = child.Navigate(ctx, server.URL+"/child")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("child navigation error = %v, want context.Canceled", err)
	}
	if got := observerCalls.Load(); got != 1 {
		t.Fatalf("child script request observer calls = %d, want 1", got)
	}
	if got := executions.Load(); got != 0 {
		t.Fatalf("child script executions = %d, want 0 after observer cancellation", got)
	}
	if child.Document() != previousDocument {
		t.Fatal("observer-canceled child navigation replaced the previously committed Document")
	}
	if child.URL() != previousURL {
		t.Fatalf("observer-canceled child navigation changed URL to %q, want %q", child.URL(), previousURL)
	}
}
 
func TestNestedChildFrameScriptObserverCancellationPreservesFrameTree(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/parent":
			_, _ = io.WriteString(w, "<html><body><iframe id='ancestor'></iframe></body></html>")
		case "/ancestor":
			_, _ = io.WriteString(w, "<html><body><iframe id='target'></iframe></body></html>")
		case "/target-initial":
			_, _ = io.WriteString(w, "<html><body><iframe id='descendant'></iframe></body></html>")
		case "/descendant-initial":
			_, _ = io.WriteString(w, "<html><body>descendant stable</body></html>")
		case "/target-candidate":
			_, _ = io.WriteString(w, "<html><head><script src='/nested-canceled.js'></script></head><body>candidate</body></html>")
		case "/nested-canceled.js":
			_, _ = io.WriteString(w, "globalThis.nestedCanceledScriptRan = true")
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }
	if err := page.Navigate(context.Background(), server.URL+"/parent"); err != nil {
		t.Fatalf("navigate parent: %v", err)
	}
	ancestors := page.MainFrame().Children()
	if len(ancestors) != 1 { t.Fatalf("ancestor frame count = %d, want 1", len(ancestors)) }
	ancestor := ancestors[0]
	if err := ancestor.Navigate(context.Background(), server.URL+"/ancestor"); err != nil {
		t.Fatalf("navigate ancestor frame: %v", err)
	}
	targets := ancestor.Children()
	if len(targets) != 1 { t.Fatalf("target frame count = %d, want 1", len(targets)) }
	target := targets[0]
	if err := target.Navigate(context.Background(), server.URL+"/target-initial"); err != nil {
		t.Fatalf("navigate target frame initial document: %v", err)
	}
	descendants := target.Children()
	if len(descendants) != 1 { t.Fatalf("descendant frame count = %d, want 1", len(descendants)) }
	descendant := descendants[0]
	if err := descendant.Navigate(context.Background(), server.URL+"/descendant-initial"); err != nil {
		t.Fatalf("navigate descendant frame: %v", err)
	}

	ancestorDocument, ancestorURL := ancestor.Document(), ancestor.URL()
	targetDocument, targetURL := target.Document(), target.URL()
	descendantDocument, descendantURL := descendant.Document(), descendant.URL()
	descendantSession := descendant.parserSession
	if descendantSession == nil || descendantSession.owner == nil {
		t.Fatal("descendant frame has no committed parser Runtime")
	}
	descendantOwnerDone := descendantSession.owner.done

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var observerCalls atomic.Int32
	var executions atomic.Int32
	page.pipeline.scriptExecutor = ScriptExecutorFunc(func(context.Context, ScriptExecution) error {
		executions.Add(1)
		return nil
	})
	page.OnRequest(func(request *http.Request, _ *http.Response) {
		if request.URL.Path == "/nested-canceled.js" {
			observerCalls.Add(1)
			cancel()
		}
	})

	err = target.Navigate(ctx, server.URL+"/target-candidate")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("nested target navigation error = %v, want context.Canceled", err)
	}
	if got := observerCalls.Load(); got != 1 {
		t.Fatalf("nested script request observer calls = %d, want 1", got)
	}
	if got := executions.Load(); got != 0 {
		t.Fatalf("nested script executions = %d, want 0 after observer cancellation", got)
	}
	if ancestor.Document() != ancestorDocument || ancestor.URL() != ancestorURL {
		t.Fatal("canceled nested navigation changed its ancestor Frame Document or URL")
	}
	if target.Document() != targetDocument || target.URL() != targetURL {
		t.Fatal("canceled nested navigation replaced the target Frame Document or URL")
	}
	if descendant.Document() != descendantDocument || descendant.URL() != descendantURL {
		t.Fatal("canceled nested navigation changed the descendant Frame Document or URL")
	}
	if descendant.Parent() != target || descendant.IsDetached() {
		t.Fatal("canceled nested navigation detached or reparented the existing descendant Frame")
	}
	if descendant.parserSession != descendantSession {
		t.Fatal("canceled nested navigation replaced the descendant parser Runtime")
	}
	select {
	case <-descendantOwnerDone:
		t.Fatal("canceled nested navigation retired the descendant parser Runtime")
	default:
	}
}

func TestPageFrameTreeTracksActiveDocumentMutations(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`<html><body><iframe id="stable"></iframe></body></html>`))
	}))
	defer server.Close()

	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }
	if err := page.Navigate(context.Background(), server.URL); err != nil {
		t.Fatalf("navigate: %v", err)
	}

	main := page.MainFrame()
	children := main.Children()
	if len(children) != 1 { t.Fatalf("initial child count = %d, want 1", len(children)) }
	stable := children[0]
	if err := stable.Navigate(context.Background(), server.URL+"/child"); err != nil {
		t.Fatalf("navigate stable child frame: %v", err)
	}
	stableSession := stable.parserSession
	if stableSession == nil || stableSession.owner == nil {
		t.Fatal("stable child frame did not retain its committed parser Runtime")
	}
	stableOwnerDone := stableSession.owner.done
	doc := page.Document()
	body := doc.QuerySelector("body")
	if body == nil { t.Fatal("document body not found") }

	var changes atomic.Int32
	page.OnChange(func(got *Document) {
		if got == doc { changes.Add(1) }
	})
	inserted, err := doc.CreateElement("iframe")
	if err != nil { t.Fatal(err) }
	if err := inserted.SetAttribute("id", "inserted"); err != nil { t.Fatal(err) }
	if err := body.AppendChild(inserted); err != nil { t.Fatal(err) }

	children = main.Children()
	if len(children) != 2 { t.Fatalf("after insertion child count = %d, want 2", len(children)) }
	if children[0] != stable { t.Fatal("unmodified iframe lost its Frame identity after sibling insertion") }
	if stable.parserSession != stableSession {
		t.Fatal("unmodified iframe lost its committed parser Runtime after sibling insertion")
	}
	select {
	case <-stableOwnerDone:
		t.Fatal("unmodified iframe Runtime owner was retired after sibling insertion")
	default:
	}
	if children[1].Element() == nil {
		t.Fatal("inserted iframe has no owner element")
	}
	if got, ok := children[1].Element().GetAttribute("id"); !ok || got != "inserted" {
		t.Fatalf("inserted iframe id = %q, %v; want inserted", got, ok)
	}

	if err := body.RemoveChild(inserted); err != nil { t.Fatal(err) }
	children = main.Children()
	if len(children) != 1 || children[0] != stable {
		t.Fatalf("after removal children = %d, stable identity retained = %v", len(children), len(children) == 1 && children[0] == stable)
	}
	outer, err := doc.CreateElement("iframe")
	if err != nil { t.Fatal(err) }
	if err := outer.SetAttribute("id", "outer"); err != nil { t.Fatal(err) }
	inner, err := doc.CreateElement("iframe")
	if err != nil { t.Fatal(err) }
	if err := inner.SetAttribute("id", "inner"); err != nil { t.Fatal(err) }
	if err := outer.AppendChild(inner); err != nil { t.Fatal(err) }
	if err := body.AppendChild(outer); err != nil { t.Fatal(err) }
	children = main.Children()
	var outerFrame *Frame
	for _, child := range children {
		if owner := child.Element(); owner != nil {
			if id, _ := owner.GetAttribute("id"); id == "outer" { outerFrame = child }
		}
	}
	if outerFrame == nil { t.Fatal("outer iframe frame was not created") }
	nested := outerFrame.Children()
	if len(nested) != 1 || nested[0].Element() == nil {
		t.Fatalf("nested frame count = %d, want one owned nested iframe", len(nested))
	}
	innerFrame := nested[0]
	if err := innerFrame.Navigate(context.Background(), server.URL+"/nested"); err != nil {
		t.Fatalf("navigate nested child frame: %v", err)
	}
	nestedSession := innerFrame.parserSession
	if nestedSession == nil || nestedSession.owner == nil {
		t.Fatal("nested child frame did not retain its committed parser Runtime")
	}
	nestedOwnerDone := nestedSession.owner.done

	wrapper, err := doc.CreateElement("div")
	if err != nil { t.Fatal(err) }
	if err := body.AppendChild(wrapper); err != nil { t.Fatal(err) }
	if err := wrapper.AppendChild(outer); err != nil { t.Fatal(err) }
	children = main.Children()
	foundOuter := false
	for _, child := range children {
		if child == outerFrame { foundOuter = true }
	}
	if !foundOuter || len(outerFrame.Children()) != 1 || outerFrame.Children()[0] != innerFrame {
		t.Fatal("reparenting a connected iframe subtree did not preserve frame identities")
	}
	if innerFrame.parserSession != nestedSession {
		t.Fatal("reparenting a connected iframe subtree replaced the nested committed parser Runtime")
	}
	select {
	case <-nestedOwnerDone:
		t.Fatal("reparenting a connected iframe subtree retired the nested Runtime owner")
	default:
	}

	if err := wrapper.RemoveChild(outer); err != nil { t.Fatal(err) }
	if outerFrame.Parent() != nil || innerFrame.Parent() != nil {
		t.Fatal("removed iframe subtree retained frame parent links")
	}
	if !outerFrame.IsDetached() || !innerFrame.IsDetached() {
		t.Fatal("removing the iframe subtree did not detach every nested Frame")
	}
	select {
	case <-nestedOwnerDone:
	case <-time.After(2 * time.Second):
		t.Fatal("detaching the iframe subtree did not retire the nested Runtime owner")
	}
	if innerFrame.parserSession != nil || innerFrame.runtimeCancel != nil {
		t.Fatal("detached nested Frame retained its committed parser Runtime")
	}
	if err := wrapper.AppendChild(outer); err != nil { t.Fatal(err) }
	children = main.Children()
	reinsertedFrame := (*Frame)(nil)
	for _, child := range children {
		if owner := child.Element(); owner != nil {
			if id, _ := owner.GetAttribute("id"); id == "outer" { reinsertedFrame = child }
		}
	}
	if reinsertedFrame == nil || reinsertedFrame == outerFrame {
		t.Fatal("detached iframe reinsertion did not create a fresh frame handle")
	}
	reinsertedNested := reinsertedFrame.Children()
	if len(reinsertedNested) != 1 || reinsertedNested[0] == innerFrame {
		t.Fatal("reinserting the iframe subtree did not create a fresh nested Frame handle")
	}

	if changes.Load() < 5 {
		t.Fatalf("OnChange notifications = %d, want at least 5", changes.Load())
	}

	if err := page.Close(); err != nil { t.Fatalf("close page: %v", err) }
	if got := main.Children(); len(got) != 0 {
		t.Fatalf("closed page retained %d child frames", len(got))
	}
	if stable.Parent() != nil {
		t.Fatal("closed page retained a parent link on a detached child frame")
	}
}

func TestBrowserContextsOwnAndCloseTheirPages(t *testing.T) {
 browser,err:=New(); if err!=nil {t.Fatal(err)}; defer browser.Close()
 first,err:=browser.NewContext(); if err!=nil {t.Fatal(err)}
 second,err:=browser.NewContext(); if err!=nil {t.Fatal(err)}
 firstPage,err:=first.NewPage(); if err!=nil {t.Fatal(err)}
 secondPage,err:=second.NewPage(); if err!=nil {t.Fatal(err)}
 defaultPage,err:=browser.NewPage(); if err!=nil {t.Fatal(err)}
 if first.PageCount()!=1 || second.PageCount()!=1 {t.Fatalf("context page counts = %d/%d, want 1/1",first.PageCount(),second.PageCount())}
 if err:=first.Close(); err!=nil {t.Fatal(err)}
 if !firstPage.isClosed() {t.Fatal("closing context did not close its page")}
 if secondPage.isClosed() || defaultPage.isClosed() {t.Fatal("closing one context affected pages in another context")}
 if _,err:=first.NewPage(); err==nil {t.Fatal("closed context accepted a new page")}
 if second.PageCount()!=1 {t.Fatalf("second context page count = %d, want 1",second.PageCount())}
}
func TestBrowserContextCloseIsIdempotentAndBrowserCloseOwnsAllContexts(t *testing.T) {
 browser,err:=New(); if err!=nil {t.Fatal(err)}
 ctx,err:=browser.NewContext(); if err!=nil {t.Fatal(err)}
 page,err:=ctx.NewPage(); if err!=nil {t.Fatal(err)}
 if err:=ctx.Close(); err!=nil {t.Fatal(err)}
 if err:=ctx.Close(); err!=nil {t.Fatal(err)}
 if !page.isClosed() {t.Fatal("context close did not close page")}
 other,err:=browser.NewContext(); if err!=nil {t.Fatal(err)}
 otherPage,err:=other.NewPage(); if err!=nil {t.Fatal(err)}
 if err:=browser.Close(); err!=nil {t.Fatal(err)}
 if !otherPage.isClosed() {t.Fatal("browser close did not close context page")}
 if _,err:=other.NewPage(); err==nil {t.Fatal("browser-closed context accepted a page")}
}

func TestPageFetchesIndependentStylesheetsConcurrentlyInDiscoveryOrder(t *testing.T) {
	started := make(chan string, 3)
	release := make(chan struct{})
	var releaseOnce sync.Once
	releaseStylesheets := func() { releaseOnce.Do(func() { close(release) }) }
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write([]byte(`<!doctype html><html><head>
<link rel="stylesheet" href="/a.css">
<link rel="stylesheet" href="/b.css">
<link rel="stylesheet" href="/c.css">
</head><body><p>ready</p></body></html>`))
			return
		}
		started <- r.URL.Path
		select {
		case <-release:
		case <-r.Context().Done():
			return
		}
		w.Header().Set("Content-Type", "text/css; charset=utf-8")
		_, _ = w.Write([]byte("body { color: red; }"))
	}))
	defer server.Close()
	defer releaseStylesheets()

	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }
	page.pipeline.fetcher = &HTTPResourceLoader{Client: server.Client()}

	var observedStylesheets []string
	page.OnRequest(func(request *http.Request, _ *http.Response) {
		if request != nil && request.URL != nil && strings.HasSuffix(request.URL.Path, ".css") {
			observedStylesheets = append(observedStylesheets, request.URL.Path)
		}
	})
	navigationDone := make(chan error, 1)
	go func() { navigationDone <- page.Navigate(context.Background(), server.URL) }()

	for i := 0; i < 3; i++ {
		select {
		case <-started:
		case <-time.After(2 * time.Second):
			releaseStylesheets()
			select {
			case navErr := <-navigationDone:
				t.Fatalf("stylesheet requests did not overlap; navigation error = %v", navErr)
			case <-time.After(2 * time.Second):
				t.Fatal("navigation did not stop after stylesheet gate was released")
			}
		}
	}
	releaseStylesheets()
	select {
	case navErr := <-navigationDone:
		if navErr != nil { t.Fatalf("Navigate: %v", navErr) }
	case <-time.After(3 * time.Second):
		t.Fatal("navigation did not finish after stylesheet responses were released")
	}

	if got, want := strings.Join(observedStylesheets, ","), "/a.css,/b.css,/c.css"; got != want {
		t.Fatalf("stylesheet OnRequest order = %q, want %q", got, want)
	}
	if got := page.Document().QuerySelector("p"); got == nil || got.TextContent() != "ready" {
		t.Fatal("document did not commit after concurrent stylesheet loading")
	}
}

func TestNavigateReportsCompletedSiblingCSSImportsBeforeFailure(t *testing.T) {
	started := make(chan string, 2)
	release := make(chan struct{})
	var releaseOnce sync.Once
	releaseImports := func() { releaseOnce.Do(func() { close(release) }) }
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/":
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write([]byte(`<!doctype html><html><head><link rel="stylesheet" href="/root.css"></head><body>ready</body></html>`))
		case "/root.css":
			w.Header().Set("Content-Type", "text/css")
			_, _ = w.Write([]byte(`@import url("/first.css"); @import url("/second.css");`))
		case "/first.css", "/second.css":
			started <- r.URL.Path
			select {
			case <-release:
			case <-r.Context().Done():
				return
			}
			if r.URL.Path == "/first.css" {
				http.Error(w, "missing stylesheet", http.StatusNotFound)
				return
			}
			w.Header().Set("Content-Type", "text/css")
			_, _ = w.Write([]byte("p { color: red; }"))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	defer releaseImports()

	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }
	page.pipeline.fetcher = &HTTPResourceLoader{Client: server.Client()}

	var observed []string
	page.OnRequest(func(request *http.Request, _ *http.Response) {
		if request != nil && request.URL != nil && strings.HasSuffix(request.URL.Path, ".css") {
			observed = append(observed, request.URL.Path)
		}
	})
	navigationDone := make(chan error, 1)
	go func() { navigationDone <- page.Navigate(context.Background(), server.URL) }()
	for i := 0; i < 2; i++ {
		select {
		case <-started:
		case <-time.After(2 * time.Second):
			releaseImports()
			t.Fatal("sibling CSS imports did not both start")
		}
	}
	releaseImports()
	select {
	case navErr := <-navigationDone:
		if navErr == nil || !strings.Contains(navErr.Error(), "first.css") {
			t.Fatalf("Navigate error = %v, want first.css failure", navErr)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("navigation did not stop after sibling CSS imports completed")
	}
	if got, want := strings.Join(observed, ","), "/root.css,/first.css,/second.css"; got != want {
		t.Fatalf("CSS OnRequest order after sibling failure = %q, want %q", got, want)
	}
}

func TestNavigateFetchesSiblingCSSImportsConcurrentlyInSourceOrder(t *testing.T) {
	importsRelease := make(chan struct{})
	fetcher := &concurrentScriptTestFetcher{
		bodies: map[string][]byte{
			"/": []byte(`<!doctype html><html><head><link rel="stylesheet" href="/root.css"></head><body><p>ready</p></body></html>`),
			"/root.css": []byte(`@import url("/first.css"); @import url("/second.css"); body { color: black; }`),
			"/first.css": []byte("p { color: red; }"),
			"/second.css": []byte("p { background: white; }"),
		},
		fetchReleaseByPath: map[string]<-chan struct{}{
			"/first.css": importsRelease,
			"/second.css": importsRelease,
		},
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(`<!doctype html><html><head><link rel="stylesheet" href="/root.css"></head><body><p>ready</p></body></html>`))
	}))
	defer server.Close()
	defer func() {
		select {
		case <-importsRelease:
		default:
			close(importsRelease)
		}
	}()

	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }
	page.pipeline.fetcher = fetcher

	var observed []string
	page.OnRequest(func(request *http.Request, _ *http.Response) {
		if request != nil && request.URL != nil && strings.HasSuffix(request.URL.Path, ".css") {
			observed = append(observed, request.URL.Path)
		}
	})
	navigationDone := make(chan error, 1)
	go func() { navigationDone <- page.Navigate(context.Background(), server.URL + "/") }()

	deadline := time.After(2 * time.Second)
	for {
		fetcher.mu.Lock()
		started := append([]string(nil), fetcher.fetchStartedPaths...)
		active := fetcher.active
		fetcher.mu.Unlock()
		first, second := false, false
		for _, path := range started {
			if path == "/first.css" { first = true }
			if path == "/second.css" { second = true }
		}
		if first && second {
			if active < 2 {
				t.Fatalf("active CSS import fetches = %d, want both sibling imports in flight", active)
			}
			break
		}
		select {
		case navErr := <-navigationDone:
			t.Fatalf("Navigate returned before sibling CSS imports started: %v; started paths = %v", navErr, started)
		default:
		}
		select {
		case <-deadline:
			t.Fatalf("sibling CSS imports did not start together; started paths = %v", started)
		case <-time.After(time.Millisecond):
		}
	}
	close(importsRelease)
	select {
	case navErr := <-navigationDone:
		if navErr != nil { t.Fatalf("Navigate: %v", navErr) }
	case <-time.After(3 * time.Second):
		t.Fatal("navigation did not finish after CSS imports were released")
	}
	if got, want := strings.Join(observed, ","), "/root.css,/first.css,/second.css"; got != want {
		t.Fatalf("CSS OnRequest order = %q, want %q", got, want)
	}
	if got := page.Document().QuerySelector("p"); got == nil || got.TextContent() != "ready" {
		t.Fatal("document did not commit after sibling CSS imports")
	}
}

func TestNavigateAndInspectDocument(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("User-Agent"); got != defaultUserAgent {
			t.Errorf("User-Agent = %q, want %q", got, defaultUserAgent)
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(`<!doctype html><html><head><title>  Go Headless </title></head><body><main id="app"><p class="message primary">Hello <b>Go</b></p><p class="message">World</p></main></body></html>`))
	}))
	defer server.Close()

	browser, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer browser.Close()

	page, err := browser.NewPage()
	if err != nil {
		t.Fatal(err)
	}
	if err := page.Navigate(context.Background(), server.URL); err != nil {
		t.Fatal(err)
	}

	if got, err := page.Title(); err != nil {
		t.Fatal(err)
	} else if got != "Go Headless" {
		t.Fatalf("Title() = %q, want %q", got, "Go Headless")
	}
	if got := page.StatusCode(); got != http.StatusOK {
		t.Fatalf("StatusCode() = %d, want %d", got, http.StatusOK)
	}
	if got, want := page.URL(), server.URL+"/"; got != want {
		t.Fatalf("URL() = %q, want %q", got, want)
	}

	doc := page.Document()
	if got := doc.GetElementByID("app"); got == nil || got.TagName() != "main" {
		t.Fatal("GetElementByID did not find main#app")
	}
	if got := doc.QuerySelector(".primary"); got == nil || got.TextContent() != "Hello Go" {
		t.Fatalf("QuerySelector(.primary) returned unexpected element: %#v", got)
	}
	if got := doc.QuerySelectorAll("p"); len(got) != 2 {
		t.Fatalf("QuerySelectorAll(p) returned %d elements, want 2", len(got))
	}
	html, err := page.HTML()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(html, "<title>  Go Headless </title>") {
		t.Fatalf("serialized HTML does not contain title: %s", html)
	}
}

func TestNavigateRejectsUnsupportedScheme(t *testing.T) {
	browser, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil {
		t.Fatal(err)
	}
	if err := page.Navigate(context.Background(), "file:///etc/passwd"); err == nil {
		t.Fatal("Navigate(file:) succeeded, want error")
	}
}

func TestNavigateAcceptsNon2xxAndParsesBody(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte("<title>Missing</title>"))
	}))
	defer server.Close()

	browser, _ := New()
	defer browser.Close()
	page, _ := browser.NewPage()
	if err := page.Navigate(context.Background(), server.URL); err != nil {
		t.Fatal(err)
	}
	if page.StatusCode() != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", page.StatusCode())
	}
	if title, _ := page.Title(); title != "Missing" {
		t.Fatalf("title = %q, want Missing", title)
	}
}


func TestPageLifecycleAndRequestHooks(t *testing.T) {
	const markup = "<!doctype html><html><head><title>Loaded</title></head><body><div id='target'>ready</div></body></html>"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(markup))
	}))
	defer server.Close()

	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }

	loadCalls := 0
	requestCalls := 0
	var capturedResponse *http.Response
	page.OnLoad(func(loaded *Page) {
		loadCalls++
		if loaded != page || loaded.Document() == nil {
			t.Error("OnLoad ran before the parsed document was installed")
		}
		if title := loaded.Document().Title(); title != "Loaded" {
			t.Errorf("OnLoad document title = %q, want Loaded", title)
		}
	})
	page.OnLoad(func(loaded *Page) {
		loadCalls++
		if loaded.Document() == nil { t.Error("second OnLoad callback ran before document installation") }
	})
	page.OnRequest(func(request *http.Request, response *http.Response) {
		requestCalls++
		if request.Method != http.MethodGet || request.URL.String() != server.URL+"/" {
			t.Errorf("OnRequest request = %s %s", request.Method, request.URL)
		}
		if response.StatusCode != http.StatusOK {
			t.Errorf("OnRequest status = %d, want 200", response.StatusCode)
		}
		body, err := io.ReadAll(response.Body)
		if err != nil { t.Errorf("read hook response body: %v", err) }
		if string(body) != markup { t.Errorf("hook body = %q, want original markup", body) }
		_ = response.Body.Close()
		capturedResponse = response
	})
	page.OnRequest(func(request *http.Request, response *http.Response) {
		requestCalls++
		body, err := io.ReadAll(response.Body)
		if err != nil { t.Errorf("read second request hook body: %v", err) }
		if string(body) != markup { t.Errorf("second hook body = %q, want original markup", body) }
	})

	if err := page.Navigate(context.Background(), server.URL); err != nil {
		t.Fatal(err)
	}
	if loadCalls != 2 || requestCalls != 2 {
		t.Fatalf("OnLoad calls = %d, OnRequest calls = %d, want 2 each", loadCalls, requestCalls)
	}
	// The hook may consume and close its reader. The retained response snapshot
	// is reset after callback dispatch and remains independently readable.
	body, err := io.ReadAll(capturedResponse.Body)
	if err != nil { t.Fatal(err) }
	if string(body) != markup {
		t.Fatalf("response body after hook = %q, want original markup", body)
	}
}

func TestPageOnChangeObservesDOMMutations(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("<html><body><div id='target'>before</div></body></html>"))
	}))
	defer server.Close()
	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }

	changes := 0
	page.OnChange(func(document *Document) {
		changes++
		if document != page.Document() {
			t.Error("OnChange received a document other than the current page document")
		}
	})
	if err := page.Navigate(context.Background(), server.URL); err != nil { t.Fatal(err) }
	element := page.Document().GetElementByID("target")
	if err := element.SetAttribute("data-state", "ready"); err != nil { t.Fatal(err) }
	if err := element.SetTextContent("after"); err != nil { t.Fatal(err) }
	if changes != 2 {
		t.Fatalf("OnChange calls = %d, want 2", changes)
	}
}


func TestPageExecutesInlineScriptsBeforeOnLoad(t *testing.T) {
	markup := `<!doctype html><html><head><title>Scripted</title></head><body>
<div id="target">before</div>
<script>window.scriptValue = 6 * 7;</script>
<script>
  var target = document.getElementById("target");
  target.textContent = String(window.scriptValue);
  target.setAttribute("data-executed", "true");
</script>
</body></html>`
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(markup))
	}))
	defer server.Close()

	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }

	changeCalls := 0
	page.OnChange(func(document *Document) {
		changeCalls++
		if page.Document() != document {
			t.Error("script DOM changes were dispatched before the new document was committed")
		}
	})
	loadCalls := 0
	page.OnLoad(func(loaded *Page) {
		loadCalls++
		target := loaded.Document().GetElementByID("target")
		if got := target.TextContent(); got != "42" {
			t.Errorf("OnLoad observed textContent %q, want 42", got)
		}
		if got, ok := target.GetAttribute("data-executed"); !ok || got != "true" {
			t.Errorf("OnLoad observed data-executed = %q, %v; want true", got, ok)
		}
	})

	if err := page.Navigate(context.Background(), server.URL); err != nil { t.Fatal(err) }
	if loadCalls != 1 { t.Fatalf("OnLoad calls = %d, want 1", loadCalls) }
	if changeCalls != 2 { t.Fatalf("OnChange calls = %d, want 2 script mutations", changeCalls) }
}

func TestPageLoadsExternalScriptsThroughOnRequest(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(`<html><body><p id="target">before</p><script src="/app.js"></script></body></html>`))
	})
	mux.HandleFunc("/app.js", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/javascript")
		_, _ = w.Write([]byte(`document.getElementById("target").textContent = "external";`))
	})
	server := httptest.NewServer(mux)
	defer server.Close()

	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }

	var requestPaths []string
	page.OnRequest(func(request *http.Request, response *http.Response) {
		requestPaths = append(requestPaths, request.URL.Path)
		body, err := io.ReadAll(response.Body)
		if err != nil { t.Errorf("read request hook body: %v", err) }
		if len(body) == 0 { t.Errorf("OnRequest received an empty body for %s", request.URL.Path) }
	})
	loaded := false
	page.OnLoad(func(loadedPage *Page) {
		loaded = true
		if got := loadedPage.Document().GetElementByID("target").TextContent(); got != "external" {
			t.Errorf("OnLoad textContent = %q, want external", got)
		}
	})
	if err := page.Navigate(context.Background(), server.URL); err != nil { t.Fatal(err) }
	if !loaded { t.Fatal("OnLoad was not called") }
	if len(requestPaths) != 2 || requestPaths[0] != "/" || requestPaths[1] != "/app.js" {
		t.Fatalf("OnRequest paths = %v, want [/ /app.js]", requestPaths)
	}
}

func TestPageScriptErrorPreservesPreviousDocument(t *testing.T) {
	requestNumber := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestNumber++
		if requestNumber == 1 {
			_, _ = w.Write([]byte(`<html><head><title>previous</title></head><body></body></html>`))
			return
		}
		_, _ = w.Write([]byte(`<html><head><title>broken</title></head><body><script>function ( {</script></body></html>`))
	}))
	defer server.Close()

	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }
	loadCalls := 0
	page.OnLoad(func(*Page) { loadCalls++ })
	if err := page.Navigate(context.Background(), server.URL); err != nil { t.Fatal(err) }
	if err := page.Navigate(context.Background(), server.URL); err == nil {
		t.Fatal("Navigate succeeded for invalid JavaScript")
	}
	if got := page.Document().Title(); got != "previous" {
		t.Fatalf("document title after script error = %q, want previous", got)
	}
	if loadCalls != 1 { t.Fatalf("OnLoad calls = %d, want 1", loadCalls) }
}

func TestPageRejectsUnsupportedModuleScripts(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`<html><body><script type="module">export const value = 1;</script></body></html>`))
	}))
	defer server.Close()
	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }
	if err := page.Navigate(context.Background(), server.URL); err == nil || !strings.Contains(err.Error(), "module scripts are not supported") {
		t.Fatalf("Navigate error = %v, want unsupported module error", err)
	}
}


func TestPageJavaScriptExecutionHonorsContextCancellation(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`<html><body><script>while (true) {}</script></body></html>`))
	}))
	defer server.Close()
	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }

	initialDocument := page.Document()
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	started := time.Now()
	navigateDone := make(chan error, 1)
	go func() {
		navigateDone <- page.Navigate(ctx, server.URL)
	}()
	select {
	case err = <-navigateDone:
	case <-time.After(3 * time.Second):
		t.Fatalf("Navigate did not return after JavaScript context cancellation; elapsed=%s\n%s",
			time.Since(started), pageTestGoroutineDump())
	}
	if err == nil { t.Fatal("Navigate succeeded after JavaScript context cancellation") }
	if elapsed := time.Since(started); elapsed > 2*time.Second {
		t.Fatalf("JavaScript cancellation took %s, want under 2s", elapsed)
	}
	if page.Document() != initialDocument { t.Fatal("cancelled navigation replaced the initial empty document") }
}

func TestPageJavaScriptCreatesElementsBeforeOnLoad(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`<html><body><main id="root"></main><script>
			var item = document.createElement("article");
			item.id = "created";
			item.textContent = "created by JavaScript";
			document.getElementById("root").appendChild(item);
		</script></body></html>`))
	}))
	defer server.Close()
	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }
	changes := 0
	page.OnChange(func(doc *Document) {
		changes++
		if doc != page.Document() { t.Error("DOM construction notification preceded document commit") }
	})
	page.OnLoad(func(loaded *Page) {
		item := loaded.Document().GetElementByID("created")
		if item == nil { t.Error("OnLoad ran before JS-created element was attached"); return }
		if got := item.TextContent(); got != "created by JavaScript" {
			t.Errorf("created element text = %q, want created by JavaScript", got)
		}
	})
	if err := page.Navigate(context.Background(), server.URL); err != nil { t.Fatal(err) }
	if changes != 1 { t.Fatalf("OnChange calls = %d, want 1 connected-tree insertion", changes) }
}


func TestPageOnRequestUsesResponseProducingRequestAfterRedirect(t *testing.T) {
	finalServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("<html><head><title>redirected</title></head><body>ok</body></html>"))
	}))
	defer finalServer.Close()

	redirectServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, finalServer.URL+"/final", http.StatusFound)
	}))
	defer redirectServer.Close()

	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }

	calls := 0
	page.OnRequest(func(request *http.Request, response *http.Response) {
		calls++
		if request.URL.String() != finalServer.URL+"/final" {
			t.Errorf("hook request URL = %q, want final response URL %q", request.URL, finalServer.URL+"/final")
		}
		if response.Request == nil || response.Request.URL.String() != request.URL.String() {
			t.Errorf("response.Request does not match callback request: request=%v response.Request=%v", request.URL, response.Request)
		}
		body, err := io.ReadAll(response.Body)
		if err != nil { t.Errorf("read redirected response body: %v", err) }
		if !strings.Contains(string(body), "<title>redirected</title>") {
			t.Errorf("redirected response body = %q", body)
		}
	})
	if err := page.Navigate(context.Background(), redirectServer.URL); err != nil {
		t.Fatal(err)
	}
	if calls != 1 {
		t.Fatalf("OnRequest calls = %d, want one callback for the final response", calls)
	}
	if got, err := page.Title(); err != nil || got != "redirected" {
		t.Fatalf("navigation title = %q, err = %v; want redirected", got, err)
	}
}

func TestPageJavaScriptDOMCollectionLookups(t *testing.T) {
	markup := `<!doctype html><html><body>
		<section id="scope">
			<p class="item">first</p><div><p class="item">second</p></div>
			<span class="other">third</span>
		</section>
		<p class="item">outside</p>
		<script>
			const allByClass = document.getElementsByClassName("item");
			const allByTag = document.getElementsByTagName("p");
			const scope = document.getElementById("scope");
			const scopedByClass = scope.getElementsByClassName("item");
			const scopedByTag = scope.getElementsByTagName("p");
			document.body.setAttribute("data-results", [
				allByClass.length, allByClass[0].textContent, allByClass[2].textContent,
				allByTag.length, scopedByClass.length, scopedByClass[1].textContent,
				scopedByTag.length, scopedByTag[0] === scopedByClass[0],
				scope.getElementsByClassName("missing").length
			].join("|"));
		</script>
	</body></html>`
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(markup))
	}))
	defer server.Close()

	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }
	if err := page.Navigate(context.Background(), server.URL); err != nil { t.Fatal(err) }

	got, ok := page.Document().QuerySelector("body").GetAttribute("data-results")
	if !ok { t.Fatal("JavaScript collection lookup results were not written to the document") }
	want := "3|first|outside|3|2|second|2|true|0"
	if got != want { t.Fatalf("collection results = %q, want %q", got, want) }
}


func TestPageJavaScriptElementTreeNavigation(t *testing.T) {
	markup := `<!doctype html><html><body>
		<section id="parent">before<!-- gap --><p id="first">one</p>middle<span id="second">two</span>after</section>
		<script>
			const parent = document.getElementById("parent");
			const first = document.getElementById("first");
			const second = document.getElementById("second");
			const missing = document.createElement("aside");
			parent.setAttribute("data-results", [
				first.parentElement.id,
				parent.firstElementChild.id,
				parent.lastElementChild.id,
				first.nextElementSibling.id,
				second.previousElementSibling.id,
				parent.childElementCount,
				first.parentElement === parent,
				parent.firstElementChild === first,
				first.nextElementSibling === second,
				second.previousElementSibling === first,
				first.previousElementSibling === null,
				second.nextElementSibling === null,
				missing.parentElement === null,
				missing.firstElementChild === null,
				missing.childElementCount
			].join("|"));
		</script>
	</body></html>`
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(markup))
	}))
	defer server.Close()

	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }
	if err := page.Navigate(context.Background(), server.URL); err != nil { t.Fatal(err) }

	got, ok := page.Document().GetElementByID("parent").GetAttribute("data-results")
	if !ok { t.Fatal("JavaScript element navigation results were not written to the document") }
	want := "parent|first|second|second|first|2|true|true|true|true|true|true|true|true|0"
	if got != want { t.Fatalf("element navigation results = %q, want %q", got, want) }
}


func TestPageJavaScriptRuntimeLifecycle(t *testing.T) {
	request := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		request++
		switch request {
		case 1:
			_, _ = w.Write([]byte(`<html><body><script>globalThis.pageMarker = "first";</script></body></html>`))
		case 2:
			_, _ = w.Write([]byte(`<html><body><p id="target">second</p></body></html>`))
		default:
			_, _ = w.Write([]byte(`<html><body><script>function ( {</script></body></html>`))
		}
	}))
	defer server.Close()

	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }

	if err := page.Navigate(context.Background(), server.URL); err != nil { t.Fatal(err) }
	firstOwner := page.jsOwner
	if firstOwner == nil { t.Fatal("navigation did not retain a JavaScript runtime owner") }
	if err := page.Navigate(context.Background(), server.URL); err != nil { t.Fatal(err) }
	if page.jsOwner == nil || page.jsOwner == firstOwner { t.Fatal("successful navigation did not replace the runtime owner") }
	committedDocument, committedOwner := page.Document(), page.jsOwner
	if err := page.Navigate(context.Background(), server.URL); err == nil { t.Fatal("Navigate succeeded for invalid JavaScript") }
	if page.Document() != committedDocument || page.jsOwner != committedOwner {
		t.Fatal("failed navigation replaced part of the active document/runtime state")
	}
}


func TestPageEvalUsesPersistentNavigationRuntime(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/runtime.js" {
			_, _ = w.Write([]byte(`globalThis.fromExternalScript = 39;`))
			return
		}
		_, _ = w.Write([]byte(`<html><body><p id="target">initial</p><script>globalThis.fromPageScript = 40;</script><script src="/runtime.js"></script></body></html>`))
	}))
	defer server.Close()
	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }

	if _, err := page.Eval(context.Background(), "1 + 1"); err == nil || !strings.Contains(err.Error(), "no active JavaScript context") {
		t.Fatalf("Eval before navigation error = %v, want no active JavaScript context", err)
	}
	if err := page.Navigate(context.Background(), server.URL); err != nil { t.Fatal(err) }
	page.jsMu.Lock()
	owner, generation := page.jsOwner, page.jsGeneration
	page.jsMu.Unlock()
	if owner == nil || generation == 0 || owner.generation != generation {
		t.Fatalf("published Runtime owner/generation = %p/%d, want matching non-zero generation", owner, generation)
	}

	value, err := page.Eval(context.Background(), "fromPageScript + 2")
	if err != nil { t.Fatal(err) }
	if got := fmt.Sprint(value); got != "42" { t.Fatalf("Eval result = %v (%T), want 42", value, value) }

	value, err = page.Eval(context.Background(), "fromExternalScript")
	if err != nil { t.Fatal(err) }
	if got := fmt.Sprint(value); got != "39" { t.Fatalf("external script global = %v, want 39", value) }

	value, err = page.Eval(context.Background(), "globalThis.evalCounter = 7; evalCounter")
	if err != nil { t.Fatal(err) }
	if got := fmt.Sprint(value); got != "7" { t.Fatalf("Eval result = %v, want 7", value) }
	value, err = page.Eval(context.Background(), "++evalCounter")
	if err != nil { t.Fatal(err) }
	if got := fmt.Sprint(value); got != "8" { t.Fatalf("persistent global result = %v, want 8", value) }

	value, err = page.Eval(context.Background(), "({answer: 42, values: [true, 'ok']})")
	if err != nil { t.Fatal(err) }
	object, ok := value.(map[string]interface{})
	if !ok { t.Fatalf("object result type = %T, want map[string]interface{}", value) }
	if object["answer"] == nil || object["values"] == nil { t.Fatalf("object result = %#v, missing exported properties", object) }

	if value, err = page.Eval(context.Background(), "null"); err != nil || value != nil {
		t.Fatalf("Eval(null) = %#v, %v; want nil, nil", value, err)
	}
	if value, err = page.Eval(context.Background(), "void 0"); err != nil || value != nil {
		t.Fatalf("Eval(undefined) = %#v, %v; want nil, nil", value, err)
	}
}

func TestPageEvalDOMMutationAndRecovery(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`<html><body><p id="target">initial</p></body></html>`))
	}))
	defer server.Close()
	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }
	if err := page.Navigate(context.Background(), server.URL); err != nil { t.Fatal(err) }

	changes := 0
	page.OnChange(func(doc *Document) {
		changes++
		if doc != page.Document() { t.Error("Eval OnChange received a non-active document") }
		if _, err := page.Eval(context.Background(), "2 + 2"); err != nil {
			t.Errorf("reentrant Eval from OnChange callback: %v", err)
		}
	})
	if _, err := page.Eval(context.Background(), "document.title"); err != nil { t.Fatal(err) }
	if changes != 0 { t.Fatalf("read-only Eval triggered %d OnChange callbacks, want 0", changes) }
	if _, err := page.Eval(context.Background(), "document.getElementById('target').setAttribute('data-eval', 'yes')"); err != nil {
		t.Fatal(err)
	}
	if changes != 1 { t.Fatalf("OnChange calls after one Eval mutation = %d, want 1", changes) }
	if got, ok := page.Document().GetElementByID("target").GetAttribute("data-eval"); !ok || got != "yes" {
		t.Fatalf("Eval DOM attribute = %q, %v; want yes, true", got, ok)
	}
	if _, err := page.Eval(context.Background(), "throw new Error('expected failure')"); err == nil || !strings.Contains(err.Error(), "expected failure") {
		t.Fatalf("Eval runtime error = %v, want JavaScript exception", err)
	}
	value, err := page.Eval(context.Background(), "6 * 7")
	if err != nil { t.Fatalf("Eval after runtime exception: %v", err) }
	if got := fmt.Sprint(value); got != "42" { t.Fatalf("Eval after runtime exception = %v, want 42", value) }
}


func TestPageEvalContextCancellationAndRuntimeRecovery(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`<html><body></body></html>`))
	}))
	defer server.Close()
	browser, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		closed := make(chan struct{})
		go func() {
			_ = browser.Close()
			close(closed)
		}()
		select {
		case <-closed:
		case <-time.After(2 * time.Second):
			t.Error("browser cleanup did not finish after Eval cancellation recovery test")
		}
	}()
	page, err := browser.NewPage()
	if err != nil {
		t.Fatal(err)
	}
	if err := page.Navigate(context.Background(), server.URL); err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	started := time.Now()
	evalResult := make(chan error, 1)
	go func() {
		_, evalErr := page.Eval(ctx, "while (true) {}")
		evalResult <- evalErr
	}()
	var evalErr error
	select {
	case evalErr = <-evalResult:
	case <-time.After(2 * time.Second):
		t.Fatalf("Eval did not return after context cancellation; goroutines:\n%s", pageTestGoroutineDump())
	}
	if !errors.Is(evalErr, context.DeadlineExceeded) {
		t.Fatalf("Eval error after context deadline = %v, want context.DeadlineExceeded", evalErr)
	}
	if elapsed := time.Since(started); elapsed > 2*time.Second {
		t.Fatalf("Eval cancellation took %s, want under 2s", elapsed)
	}
	type recoveryResult struct {
		value any
		err   error
	}
	recovery := make(chan recoveryResult, 1)
	go func() {
		value, evalErr := page.Eval(context.Background(), "40 + 2")
		recovery <- recoveryResult{value: value, err: evalErr}
	}()
	var recovered recoveryResult
	select {
	case recovered = <-recovery:
	case <-time.After(2 * time.Second):
		t.Fatalf("Eval after cancellation did not recover within 2s; goroutines:\n%s", pageTestGoroutineDump())
	}
	if recovered.err != nil {
		t.Fatalf("Eval after cancellation: %v", recovered.err)
	}
	if got := fmt.Sprint(recovered.value); got != "42" {
		t.Fatalf("Eval after cancellation = %v, want 42", recovered.value)
	}
}


func TestPageEvalRealmResetsAfterSuccessfulNavigation(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/first" {
			_, _ = w.Write([]byte(`<html><body><script>globalThis.onlyOnFirstPage = "first";</script></body></html>`))
			return
		}
		_, _ = w.Write([]byte(`<html><body></body></html>`))
	}))
	defer server.Close()
	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }
	if err := page.Navigate(context.Background(), server.URL+"/first"); err != nil { t.Fatal(err) }
	page.jsMu.Lock()
	firstOwner := page.jsOwner
	page.jsMu.Unlock()
	if firstOwner == nil { t.Fatal("first navigation did not publish a Runtime owner") }
	value, err := page.Eval(context.Background(), "onlyOnFirstPage")
	if err != nil || fmt.Sprint(value) != "first" { t.Fatalf("first realm value = %v, err = %v", value, err) }
	if err := page.Navigate(context.Background(), server.URL+"/second"); err != nil { t.Fatal(err) }
	select {
	case <-firstOwner.done:
	case <-time.After(time.Second):
		t.Fatal("superseded Runtime owner was not closed after navigation commit")
	}
	value, err = page.Eval(context.Background(), "typeof onlyOnFirstPage")
	if err != nil || value != "undefined" { t.Fatalf("new realm typeof old global = %v, err = %v; want undefined", value, err) }
}


func TestPageEvalSerializesConcurrentCalls(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`<html><body><script>globalThis.concurrentCounter = 0;</script></body></html>`))
	}))
	defer server.Close()
	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }
	if err := page.Navigate(context.Background(), server.URL); err != nil { t.Fatal(err) }

	const calls = 64
	var group sync.WaitGroup
	errCh := make(chan error, calls)
	for i := 0; i < calls; i++ {
		group.Add(1)
		go func() {
			defer group.Done()
			if _, err := page.Eval(context.Background(), "concurrentCounter++"); err != nil {
				errCh <- err
			}
		}()
	}
	group.Wait()
	close(errCh)
	for err := range errCh { t.Errorf("concurrent Eval: %v", err) }
	value, err := page.Eval(context.Background(), "concurrentCounter")
	if err != nil { t.Fatal(err) }
	if got := fmt.Sprint(value); got != fmt.Sprint(calls) {
		t.Fatalf("concurrent counter = %v, want %d", value, calls)
	}
}


func TestPageEvalFailedNavigationKeepsCommittedRealm(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/good":
			_, _ = w.Write([]byte(`<html><body><script>globalThis.stablePageValue = 123;</script></body></html>`))
		case "/bad":
			_, _ = w.Write([]byte(`<html><body><script>throw new Error("navigation failed");</script></body></html>`))
		}
	}))
	defer server.Close()
	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }
	if err := page.Navigate(context.Background(), server.URL+"/good"); err != nil { t.Fatal(err) }
	previousURL := page.URL()
	previousDocument := page.Document()
	if err := page.Navigate(context.Background(), server.URL+"/bad"); err == nil {
		t.Fatal("navigation with a throwing script unexpectedly succeeded")
	}
	if page.URL() != previousURL || page.Document() != previousDocument {
		t.Fatal("failed navigation replaced the previously committed page state")
	}
	value, err := page.Eval(context.Background(), "stablePageValue")
	if err != nil { t.Fatal(err) }
	if got := fmt.Sprint(value); got != "123" {
		t.Fatalf("Eval after failed navigation = %v, want 123", value)
	}
}


func TestPageEvalExportsStructuredValuesBeforeRuntimeReuse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`<html><body></body></html>`))
	}))
	defer server.Close()

	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }
	if err := page.Navigate(context.Background(), server.URL); err != nil { t.Fatal(err) }

	value, err := page.Eval(context.Background(), `globalThis.snapshotTarget = { nested: { value: 1 }, items: [1, 2] }; snapshotTarget`)
	if err != nil { t.Fatal(err) }
	snapshot, ok := value.(map[string]interface{})
	if !ok { t.Fatalf("Eval result type = %T, want map[string]interface{}", value) }

	if _, err := page.Eval(context.Background(), `snapshotTarget.nested.value = 9; snapshotTarget.items.push(3)`); err != nil {
		t.Fatal(err)
	}
	nested, ok := snapshot["nested"].(map[string]interface{})
	if !ok { t.Fatalf("nested result type = %T, want map[string]interface{}", snapshot["nested"]) }
	if got := fmt.Sprint(nested["value"]); got != "1" {
		t.Fatalf("exported nested value changed after runtime reuse: got %s, want 1", got)
	}
	items, ok := snapshot["items"].([]interface{})
	if !ok { t.Fatalf("array result type = %T, want []interface{}", snapshot["items"]) }
	if len(items) != 2 { t.Fatalf("exported array length = %d, want 2", len(items)) }
}


func TestPageConcurrentNavigationOnlyLatestIntentCommits(t *testing.T) {
	slowStarted := make(chan struct{})
	releaseSlow := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/slow":
			close(slowStarted)
			select {
			case <-releaseSlow:
			case <-r.Context().Done():
				return
			}
			_, _ = w.Write([]byte(`<html><head><title>slow</title></head><body><script>document.body.setAttribute("data-candidate", "slow")</script></body></html>`))
		case "/fast":
			_, _ = w.Write([]byte(`<html><head><title>fast</title></head><body><script>document.body.setAttribute("data-candidate", "fast")</script></body></html>`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }

	loadCalls := 0
	changeCalls := 0
	page.OnLoad(func(*Page) { loadCalls++ })
	page.OnChange(func(*Document) { changeCalls++ })

	slowResult := make(chan error, 1)
	go func() { slowResult <- page.Navigate(context.Background(), server.URL+"/slow") }()
	<-slowStarted

	if err := page.Navigate(context.Background(), server.URL+"/fast"); err != nil {
		t.Fatalf("Navigate(fast): %v", err)
	}
	close(releaseSlow)
	if err := <-slowResult; err == nil || !strings.Contains(err.Error(), "superseded") {
		t.Fatalf("Navigate(slow) error = %v, want superseded navigation", err)
	}

	if got := page.URL(); got != server.URL+"/fast" {
		t.Fatalf("committed URL = %q, want fast URL", got)
	}
	if got, err := page.Title(); err != nil || got != "fast" {
		t.Fatalf("committed title = %q, err = %v; want fast", got, err)
	}
	if loadCalls != 1 {
		t.Fatalf("OnLoad calls = %d, want only the winning navigation", loadCalls)
	}
	if changeCalls != 1 {
		t.Fatalf("OnChange calls = %d, want only the winning navigation's DOM mutation", changeCalls)
	}
	if got, ok := page.Document().QuerySelector("body").GetAttribute("data-candidate"); !ok || got != "fast" {
		t.Fatalf("committed candidate attribute = %q, %v; want fast", got, ok)
	}
}


func TestPageSuppressesOnChangeFromReplacedDocument(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/first" {
			_, _ = w.Write([]byte(`<html><body><div id="target">first</div></body></html>`))
			return
		}
		_, _ = w.Write([]byte(`<html><body><div id="target">second</div></body></html>`))
	}))
	defer server.Close()
	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }
	changes := 0
	page.OnChange(func(*Document) { changes++ })
	if err := page.Navigate(context.Background(), server.URL+"/first"); err != nil { t.Fatal(err) }
	oldDocument := page.Document()
	if err := page.Navigate(context.Background(), server.URL+"/second"); err != nil { t.Fatal(err) }
	if err := oldDocument.GetElementByID("target").SetAttribute("data-stale", "yes"); err != nil { t.Fatal(err) }
	if changes != 0 { t.Fatalf("stale document OnChange calls = %d, want 0", changes) }
	if page.Document() == oldDocument { t.Fatal("expected replacement document") }
}

func TestPageAccessorsConcurrentWithNavigation(t *testing.T) {
	requestStarted := make(chan struct{})
	releaseRequest := make(chan struct{})
	var releaseOnce sync.Once
	release := func() { releaseOnce.Do(func() { close(releaseRequest) }) }
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/1" {
			close(requestStarted)
			select {
			case <-releaseRequest:
			case <-r.Context().Done():
				return
			}
		}
		w.Header().Set("X-Page-Path", r.URL.Path)
		_, _ = w.Write([]byte("<html><head><title>"+r.URL.Path+"</title></head><body><p>content</p></body></html>"))
	}))
	defer server.Close()
	defer release()
	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }
	if err := page.Navigate(context.Background(), server.URL+"/0"); err != nil { t.Fatal(err) }
	initialDocument := page.Document()
	if initialDocument == nil { t.Fatal("initial navigation did not install a document") }

	var group sync.WaitGroup
	errCh := make(chan error, 2)
	navigationDone := make(chan struct{})
	group.Add(2)
	go func() {
		defer group.Done()
		defer close(navigationDone)
		ctx, cancel := context.WithTimeout(context.Background(), 6*time.Second)
		defer cancel()
		for i := 1; i <= 8; i++ {
			if err := page.Navigate(ctx, server.URL+fmt.Sprintf("/%d", i)); err != nil {
				errCh <- err
				return
			}
		}
	}()
	go func() {
		defer group.Done()
		defer release()
		select {
		case <-requestStarted:
		case <-navigationDone:
			return
		case <-time.After(3 * time.Second):
			errCh <- errors.New("first replacement navigation did not reach the test server")
			return
		}
		// The replacement request is paused before commit, so all accessors
		// must continue to expose one coherent last-committed page snapshot.
		if got := page.Document(); got != initialDocument {
			errCh <- errors.New("Document changed before replacement navigation committed")
			release()
			return
		}
		if got, err := page.Title(); err != nil || got != "/0" {
			errCh <- fmt.Errorf("Title during pending navigation = %q, err = %v; want /0", got, err)
			release()
			return
		}
		if got := page.URL(); got != server.URL+"/0" {
			errCh <- fmt.Errorf("URL during pending navigation = %q; want %q", got, server.URL+"/0")
			release()
			return
		}
		if got := page.StatusCode(); got != http.StatusOK {
			errCh <- fmt.Errorf("StatusCode during pending navigation = %d; want %d", got, http.StatusOK)
			release()
			return
		}
		if got := page.ResponseHeaders().Get("X-Page-Path"); got != "/0" {
			errCh <- fmt.Errorf("response header during pending navigation = %q; want /0", got)
			release()
			return
		}
		if got, err := page.HTML(); err != nil || !strings.Contains(got, "<title>/0</title>") {
			errCh <- fmt.Errorf("HTML during pending navigation does not contain the committed /0 title (err = %v)", err)
			release()
			return
		}
		if boxes, err := page.Layout(); err != nil || len(boxes) == 0 {
			errCh <- fmt.Errorf("Layout during pending navigation returned %d boxes, err = %v", len(boxes), err)
			release()
			return
		}
		for i := 0; i < 40; i++ {
			_ = page.Document()
			_, _ = page.Title()
			_ = page.URL()
			_ = page.StatusCode()
			_ = page.ResponseHeaders()
			_, _ = page.HTML()
			if i%10 == 0 {
				_, _ = page.Layout()
			}
		}
		release()
	}()
	group.Wait()
	close(errCh)
	for err := range errCh { t.Fatal(err) }
	if page.Document() == nil || page.URL() == "" || page.StatusCode() != http.StatusOK {
		t.Fatal("page accessors returned incomplete final committed state")
	}
}

func TestPageOnChangeNavigationSuppressesStaleOnLoad(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/first" {
			_, _ = w.Write([]byte(`<html><body><script>document.body.setAttribute("data-ready", "yes")</script></body></html>`))
			return
		}
		_, _ = w.Write([]byte(`<html><head><title>replacement</title></head><body></body></html>`))
	}))
	defer server.Close()
	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }

	var once sync.Once
	page.OnChange(func(*Document) {
		once.Do(func() {
			if err := page.Navigate(context.Background(), server.URL+"/replacement"); err != nil {
				t.Errorf("reentrant replacement navigation: %v", err)
			}
		})
	})
	var loadedTitles []string
	page.OnLoad(func(loaded *Page) {
		title, err := loaded.Title()
		if err != nil { t.Errorf("OnLoad Title: %v", err); return }
		loadedTitles = append(loadedTitles, title)
	})
	if err := page.Navigate(context.Background(), server.URL+"/first"); err != nil { t.Fatal(err) }
	if len(loadedTitles) != 1 || loadedTitles[0] != "replacement" {
		t.Fatalf("OnLoad titles = %v, want only [replacement]", loadedTitles)
	}
}

func TestPageOnLoadNavigationStopsStaleCallbackBatch(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/first" {
			_, _ = w.Write([]byte(`<html><head><title>first</title></head><body></body></html>`))
			return
		}
		_, _ = w.Write([]byte(`<html><head><title>replacement</title></head><body></body></html>`))
	}))
	defer server.Close()
	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }

	replacementStarted := false
	page.OnLoad(func(*Page) {
		if replacementStarted {
			return
		}
		// Set the guard before navigating: OnLoad dispatch is synchronous and
		// will re-enter this callback for the replacement document.
		replacementStarted = true
		if err := page.Navigate(context.Background(), server.URL+"/replacement"); err != nil {
			t.Errorf("OnLoad reentrant navigation: %v", err)
		}
	})
	secondCallbackCalls := 0
	page.OnLoad(func(*Page) { secondCallbackCalls++ })

	if err := page.Navigate(context.Background(), server.URL+"/first"); err != nil { t.Fatal(err) }
	if secondCallbackCalls != 1 {
		t.Fatalf("second OnLoad callback calls = %d, want only replacement document callback", secondCallbackCalls)
	}
	if title, err := page.Title(); err != nil || title != "replacement" {
		t.Fatalf("final title = %q, err = %v; want replacement", title, err)
	}
}


func TestPageOnChangeNavigationStopsStaleCallbackBatch(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/first" {
			_, _ = w.Write([]byte(`<html><body><script>document.body.setAttribute("data-ready", "yes")</script></body></html>`))
			return
		}
		_, _ = w.Write([]byte(`<html><head><title>replacement</title></head><body></body></html>`))
	}))
	defer server.Close()
	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }

	var once sync.Once
	page.OnChange(func(*Document) {
		once.Do(func() {
			if err := page.Navigate(context.Background(), server.URL+"/replacement"); err != nil {
				t.Errorf("reentrant replacement navigation: %v", err)
			}
		})
	})
	secondCallbackCalls := 0
	page.OnChange(func(*Document) { secondCallbackCalls++ })

	if err := page.Navigate(context.Background(), server.URL+"/first"); err != nil { t.Fatal(err) }
	if secondCallbackCalls != 0 {
		t.Fatalf("second OnChange callback calls = %d, want 0 for stale document batch", secondCallbackCalls)
	}
	if title, err := page.Title(); err != nil || title != "replacement" {
		t.Fatalf("final title = %q, err = %v; want replacement", title, err)
	}
}


func TestPageOnRequestNavigationStopsStaleCallbackBatch(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`<html><head><title>`+strings.TrimPrefix(r.URL.Path, "/")+ `</title></head><body></body></html>`))
	}))
	defer server.Close()
	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }

	var once sync.Once
	page.OnRequest(func(req *http.Request, _ *http.Response) {
		if req.URL.Path == "/first" {
			once.Do(func() {
				if err := page.Navigate(context.Background(), server.URL+"/replacement"); err != nil {
					t.Errorf("reentrant replacement navigation: %v", err)
				}
			})
		}
	})
	var observed []string
	page.OnRequest(func(req *http.Request, _ *http.Response) {
		observed = append(observed, req.URL.Path)
	})

	if err := page.Navigate(context.Background(), server.URL+"/first"); err == nil || !strings.Contains(err.Error(), "superseded") {
		t.Fatalf("outer Navigate error = %v, want superseded-navigation error", err)
	}
	if len(observed) != 1 || observed[0] != "/replacement" {
		t.Fatalf("second OnRequest callback paths = %v, want only [/replacement]", observed)
	}
	if title, err := page.Title(); err != nil || title != "replacement" {
		t.Fatalf("final title = %q, err = %v; want replacement", title, err)
	}
}


func TestPageLifecycleEventOrder(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`<html><head><title>lifecycle</title></head><body><div id="target"></div><script>document.getElementById("target").setAttribute("data-ready", "yes")</script></body></html>`))
	}))
	defer server.Close()
	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }

	var events []string
	page.OnRequest(func(*http.Request, *http.Response) { events = append(events, "request") })
	page.OnChange(func(*Document) { events = append(events, "change") })
	page.OnLoad(func(*Page) { events = append(events, "load") })

	if err := page.Navigate(context.Background(), server.URL); err != nil { t.Fatal(err) }
	want := []string{"request", "change", "load"}
	if len(events) != len(want) {
		t.Fatalf("lifecycle events = %v, want %v", events, want)
	}
	for i := range want {
		if events[i] != want[i] { t.Fatalf("lifecycle events = %v, want %v", events, want) }
	}
}

func TestPageFailedScriptNavigationPreservesCommittedLifecycleState(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/bad" {
			w.Header().Set("X-Page-Version", "candidate")
			_, _ = w.Write([]byte(`<html><head><title>candidate</title></head><body><script>throw new Error("script failed")</script></body></html>`))
			return
		}
		w.Header().Set("X-Page-Version", "committed")
		_, _ = w.Write([]byte(`<html><head><title>committed</title></head><body></body></html>`))
	}))
	defer server.Close()
	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }
	if err := page.Navigate(context.Background(), server.URL+"/ok"); err != nil { t.Fatal(err) }

	changeCalls, loadCalls := 0, 0
	page.OnChange(func(*Document) { changeCalls++ })
	page.OnLoad(func(*Page) { loadCalls++ })
	beforeURL, beforeStatus, beforeHeaders := page.URL(), page.StatusCode(), page.ResponseHeaders()

	if err := page.Navigate(context.Background(), server.URL+"/bad"); err == nil {
		t.Fatal("Navigate(bad) succeeded, want script execution error")
	}
	if got, err := page.Title(); err != nil || got != "committed" {
		t.Fatalf("active title = %q, err = %v; want committed", got, err)
	}
	if page.URL() != beforeURL || page.StatusCode() != beforeStatus {
		t.Fatalf("committed metadata changed after failed navigation: url=%q status=%d", page.URL(), page.StatusCode())
	}
	if got := page.ResponseHeaders().Get("X-Page-Version"); got != beforeHeaders.Get("X-Page-Version") {
		t.Fatalf("committed response header = %q, want %q", got, beforeHeaders.Get("X-Page-Version"))
	}
	if changeCalls != 0 || loadCalls != 0 {
		t.Fatalf("failed candidate events: OnChange=%d OnLoad=%d, want both 0", changeCalls, loadCalls)
	}
}


func TestPageNewNavigationCancelsSupersededRequest(t *testing.T) {
	slowStarted := make(chan struct{})
	slowCanceled := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/slow":
			close(slowStarted)
			<-r.Context().Done()
			close(slowCanceled)
		case "/fast":
			_, _ = w.Write([]byte(`<html><head><title>fast</title></head><body></body></html>`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }

	slowResult := make(chan error, 1)
	go func() { slowResult <- page.Navigate(context.Background(), server.URL+"/slow") }()
	<-slowStarted
	if err := page.Navigate(context.Background(), server.URL+"/fast"); err != nil {
		t.Fatalf("Navigate(fast): %v", err)
	}
	select {
	case <-slowCanceled:
	case <-time.After(2 * time.Second):
		t.Fatal("superseded HTTP request was not canceled")
	}
	if err := <-slowResult; err == nil {
		t.Fatal("superseded slow navigation succeeded, want cancellation error")
	}
	if title, err := page.Title(); err != nil || title != "fast" {
		t.Fatalf("final title = %q, err = %v; want fast", title, err)
	}
}


func TestPageCallerCancellationPreservesCommittedPage(t *testing.T) {
	requestStarted := make(chan struct{})
	requestCanceled := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/slow" { close(requestStarted); <-r.Context().Done(); close(requestCanceled); return }
		_, _ = w.Write([]byte("<html><head><title>stable</title></head><body></body></html>"))
	}))
	defer server.Close()
	browser, err := New(); if err != nil { t.Fatal(err) }; defer browser.Close()
	page, err := browser.NewPage(); if err != nil { t.Fatal(err) }
	if err := page.Navigate(context.Background(), server.URL+"/stable"); err != nil { t.Fatal(err) }
	ctx, cancel := context.WithCancel(context.Background())
	result := make(chan error, 1)
	go func() { result <- page.Navigate(ctx, server.URL+"/slow") }()
	<-requestStarted
	cancel()
	select { case <-requestCanceled: case <-time.After(2*time.Second): t.Fatal("caller cancellation did not reach HTTP request") }
	if err := <-result; !errors.Is(err, context.Canceled) { t.Fatalf("Navigate error = %v, want context.Canceled", err) }
	if title, err := page.Title(); err != nil || title != "stable" { t.Fatalf("committed title = %q, err = %v; want stable", title, err) }
}


func TestPageExternalScriptRequestNotificationUsesNavigation(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/": _, _ = w.Write([]byte(`<html><head><title>before</title><script src="/app.js"></script></head><body></body></html>`))
		case "/app.js": w.Header().Set("Content-Type", "application/javascript"); _, _ = w.Write([]byte(`document.title = "external-script-loaded";`))
		default: http.NotFound(w, r)
		}
	}))
	defer server.Close()
	browser, err := New(); if err != nil { t.Fatal(err) }; defer browser.Close()
	page, err := browser.NewPage(); if err != nil { t.Fatal(err) }
	var scriptRequests int
	page.OnRequest(func(req *http.Request, _ *http.Response) { if req.URL.Path == "/app.js" { scriptRequests++ } })
	if err := page.Navigate(context.Background(), server.URL+"/"); err != nil { t.Fatal(err) }
	if title, err := page.Title(); err != nil || title != "external-script-loaded" { t.Fatalf("title = %q, err = %v", title, err) }
	if scriptRequests != 1 { t.Fatalf("external script OnRequest calls = %d, want 1", scriptRequests) }
}

func TestPageCallerCancellationInterruptsScriptExecution(t *testing.T) {
	requestSeen := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/cancel-script" {
			_, _ = w.Write([]byte(`<html><head><title>candidate</title></head><body><script>document.title = "mutated-candidate"; while (true) {}</script></body></html>`))
			return
		}
		_, _ = w.Write([]byte(`<html><head><title>stable</title></head><body></body></html>`))
	}))
	defer server.Close()
	browser, err := New(); if err != nil { t.Fatal(err) }; defer browser.Close()
	page, err := browser.NewPage(); if err != nil { t.Fatal(err) }
	if err := page.Navigate(context.Background(), server.URL+"/stable"); err != nil { t.Fatal(err) }
	changeCalls, loadCalls := 0, 0
	page.OnChange(func(*Document) { changeCalls++ })
	page.OnLoad(func(*Page) { loadCalls++ })
	page.OnRequest(func(req *http.Request, _ *http.Response) { if req.URL.Path == "/cancel-script" { close(requestSeen) } })
	ctx, cancel := context.WithCancel(context.Background())
	result := make(chan error, 1)
	go func() { result <- page.Navigate(ctx, server.URL+"/cancel-script") }()
	select { case <-requestSeen: case <-time.After(2*time.Second): cancel(); t.Fatal("navigation response was not observed") }
	// Allow the candidate's synchronous script to enter its non-terminating loop.
	time.Sleep(50 * time.Millisecond)
	cancel()
	select {
	case err := <-result:
		if !errors.Is(err, context.Canceled) { t.Fatalf("Navigate error = %v, want context.Canceled", err) }
	case <-time.After(2*time.Second): t.Fatal("context cancellation did not interrupt JavaScript execution")
	}
	if title, err := page.Title(); err != nil || title != "stable" { t.Fatalf("committed title = %q, err = %v; want stable", title, err) }
	if changeCalls != 0 || loadCalls != 0 { t.Fatalf("candidate lifecycle events: OnChange=%d OnLoad=%d", changeCalls, loadCalls) }
}


// TestPageSupersedingNavigationInterruptsScriptAndPreservesNewCancelHandle
// covers both runtime interruption and the older navigation's deferred cleanup.
func TestPageSupersedingNavigationInterruptsScriptAndPreservesNewCancelHandle(t *testing.T) {
	scriptRequested := make(chan struct{})
	secondRequestStarted := make(chan struct{})
	secondRequestCanceled := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/script":
			_, _ = w.Write([]byte(`<html><head><title>candidate</title></head><body><script>document.title = "mutated-candidate"; while (true) {}</script></body></html>`))
		case "/second":
			close(secondRequestStarted)
			<-r.Context().Done()
			close(secondRequestCanceled)
		default:
			_, _ = w.Write([]byte(`<html><head><title>stable</title></head><body></body></html>`))
		}
	}))
	defer server.Close()

	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }
	if err := page.Navigate(context.Background(), server.URL+"/stable"); err != nil { t.Fatal(err) }

	page.OnRequest(func(req *http.Request, _ *http.Response) {
		if req.URL.Path == "/script" { close(scriptRequested) }
	})
	oldResult := make(chan error, 1)
	go func() { oldResult <- page.Navigate(context.Background(), server.URL+"/script") }()
	select {
	case <-scriptRequested:
	case <-time.After(2 * time.Second): t.Fatal("script navigation request was not observed")
	}
	// The request callback precedes script execution; give the synchronous loop
	// time to enter Goja before starting the superseding navigation.
	time.Sleep(50 * time.Millisecond)

	secondCtx, cancelSecond := context.WithCancel(context.Background())
	secondResult := make(chan error, 1)
	go func() { secondResult <- page.Navigate(secondCtx, server.URL+"/second") }()
	select {
	case <-secondRequestStarted:
	case <-time.After(2 * time.Second): cancelSecond(); t.Fatal("newer navigation did not reach its handler")
	}
	select {
	case err := <-oldResult:
		if err == nil { t.Fatal("superseded script navigation succeeded") }
	case <-time.After(2 * time.Second): cancelSecond(); t.Fatal("newer navigation did not interrupt the old JavaScript execution")
	}

	// The old navigation has now returned and run its deferred cleanup. Its
	// cleanup must not clear the newer navigation's active cancellation handle.
	cancelSecond()
	select {
	case <-secondRequestCanceled:
	case <-time.After(2 * time.Second): t.Fatal("older cleanup cleared the newer navigation cancellation handle")
	}
	if err := <-secondResult; !errors.Is(err, context.Canceled) {
		t.Fatalf("newer navigation error = %v, want context.Canceled", err)
	}
	if title, err := page.Title(); err != nil || title != "stable" {
		t.Fatalf("committed title = %q, err = %v; want stable", title, err)
	}
}


// OnRequest runs before commit, so a callback-triggered replacement makes the old Navigate fail.(t *testing.T) {
func TestPageOnRequestCallbackNavigationStopsStaleDispatch(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("<html><head><title>"+strings.TrimPrefix(r.URL.Path, "/")+"</title></head><body></body></html>"))
	}))
	defer server.Close()
	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }

	reentered := false
	secondCallbackPaths := make([]string, 0, 2)
	var nestedErr error
	page.OnRequest(func(req *http.Request, _ *http.Response) {
		if req.URL.Path == "/old" && !reentered {
			reentered = true
			nestedErr = page.Navigate(context.Background(), server.URL+"/replacement")
		}
	})
	page.OnRequest(func(req *http.Request, _ *http.Response) {
		secondCallbackPaths = append(secondCallbackPaths, req.URL.Path)
	})
	oldResult := make(chan error, 1)
	go func() { oldResult <- page.Navigate(context.Background(), server.URL+"/old") }()
	if err := <-oldResult; err == nil {
		t.Fatal("replaced navigation unexpectedly succeeded")
	}
	if nestedErr != nil { t.Fatalf("callback replacement navigation failed: %v", nestedErr) }
	if len(secondCallbackPaths) != 1 || secondCallbackPaths[0] != "/replacement" {
		t.Fatalf("second OnRequest callback paths = %v, want only /replacement", secondCallbackPaths)
	}
	if title, err := page.Title(); err != nil || title != "replacement" {
		t.Fatalf("final title = %q, err = %v; want replacement", title, err)
	}
}

// OnChange runs after commit, so its navigation does not retroactively fail the outer Navigate.
func TestPageOnChangeCallbackNavigationSuppressesStaleOnLoad(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/old" {
			_, _ = w.Write([]byte("<html><head><title>old</title></head><body><script>document.title='changed'</script></body></html>"))
			return
		}
		_, _ = w.Write([]byte("<html><head><title>replacement</title></head><body></body></html>"))
	}))
	defer server.Close()
	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }

	reentered := false
	var nestedErr error
	loadCalls := 0
	page.OnChange(func(*Document) {
		if !reentered {
			reentered = true
			nestedErr = page.Navigate(context.Background(), server.URL+"/replacement")
		}
	})
	page.OnLoad(func(*Page) { loadCalls++ })
	if err := page.Navigate(context.Background(), server.URL+"/old"); err != nil {
		t.Fatalf("outer navigation failed: %v", err)
	}
	if nestedErr != nil { t.Fatalf("OnChange replacement navigation failed: %v", nestedErr) }
	if loadCalls != 1 { t.Fatalf("OnLoad calls = %d, want only replacement document", loadCalls) }
	if title, err := page.Title(); err != nil || title != "replacement" {
		t.Fatalf("final title = %q, err = %v; want replacement", title, err)
	}
}

// OnLoad also runs after commit; a nested navigation leaves the outer Navigate successful.
func TestPageOnLoadCallbackNavigationStopsStaleCallbackBatch(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("<html><head><title>"+strings.TrimPrefix(r.URL.Path, "/")+"</title></head><body></body></html>"))
	}))
	defer server.Close()
	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }

	reentered := false
	firstCalls, secondCalls := 0, 0
	var nestedErr error
	page.OnLoad(func(*Page) {
		firstCalls++
		if !reentered {
			reentered = true
			nestedErr = page.Navigate(context.Background(), server.URL+"/replacement")
		}
	})
	page.OnLoad(func(*Page) { secondCalls++ })
	if err := page.Navigate(context.Background(), server.URL+"/old"); err != nil {
		t.Fatalf("outer navigation failed: %v", err)
	}
	if nestedErr != nil { t.Fatalf("OnLoad replacement navigation failed: %v", nestedErr) }
	if firstCalls != 2 || secondCalls != 1 {
		t.Fatalf("OnLoad callback counts = first:%d second:%d, want first:2 second:1", firstCalls, secondCalls)
	}
	if title, err := page.Title(); err != nil || title != "replacement" {
		t.Fatalf("final title = %q, err = %v; want replacement", title, err)
	}
}


// Stage 790: Eval is not transactional; DOM effects preceding a runtime error
// remain committed and are still reported to OnChange.
func TestPageEvalMutationBeforeErrorPersistsAndNotifies(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`<html><head><title>before</title></head><body><div id="target"></div></body></html>`))
	}))
	defer server.Close()
	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }
	if err := page.Navigate(context.Background(), server.URL); err != nil { t.Fatal(err) }

	changes := 0
	page.OnChange(func(*Document) { changes++ })
	_, evalErr := page.Eval(context.Background(), `document.getElementById("target").setAttribute("data-before-error", "kept"); throw new Error("after mutation")`)
	if evalErr == nil || !strings.Contains(evalErr.Error(), "after mutation") {
		t.Fatalf("Eval error = %v, want JavaScript exception after mutation", evalErr)
	}
	if got, ok := page.Document().GetElementByID("target").GetAttribute("data-before-error"); !ok || got != "kept" {
		t.Fatalf("DOM mutation after failed Eval = %q, %v; want kept, true", got, ok)
	}
	if changes != 1 {
		t.Fatalf("OnChange calls after failed Eval = %d, want 1", changes)
	}
}

// Cancellation interrupts the runtime but does not roll back DOM mutations
// that the script completed before entering its non-terminating section.
func TestPageEvalMutationBeforeCancellationPersistsAndNotifies(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`<html><head><title>before</title></head><body><div id="target"></div></body></html>`))
	}))
	defer server.Close()
	browser, err := New()
	if err != nil { t.Fatal(err) }
	// Bound cleanup so a stuck Runtime cannot hide the primary failure.
	defer func() {
		closed := make(chan struct{})
		go func() { _ = browser.Close(); close(closed) }()
		select {
		case <-closed:
		case <-time.After(2 * time.Second): t.Error("browser cleanup did not finish after Eval cancellation test")
		}
	}()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }
	if err := page.Navigate(context.Background(), server.URL); err != nil { t.Fatal(err) }

	page.jsMu.Lock()
	owner := page.jsOwner
	generation := page.jsGeneration
	page.jsMu.Unlock()
	if owner == nil || generation == 0 { t.Fatal("navigation did not install a Runtime owner") }
	mutationReached := make(chan struct{})
	if _, err := owner.doForGeneration(context.Background(), generation, func(runtime *headlessjs.Runtime) (any, error) {
		var mutationReachedOnce sync.Once
		return nil, runtime.Set("signalMutationReached", func() { mutationReachedOnce.Do(func() { close(mutationReached) }) })
	}); err != nil { t.Fatalf("install mutation signal: %v", err) }

	changes := 0
	page.OnChange(func(*Document) { changes++ })
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	result := make(chan error, 1)
	go func() {
		_, evalErr := page.Eval(ctx, `document.getElementById("target").setAttribute("data-before-cancel", "kept"); while (true) { signalMutationReached(); }`)
		result <- evalErr
	}()
	// The signal is emitted from inside the non-terminating loop, after the
	// DOM mutation. Cancel only after that point; no scheduler-dependent sleep.
	select {
	case <-mutationReached:
	case <-time.After(2 * time.Second): t.Fatalf("Eval did not complete its DOM mutation before the deadline\n goroutines:\n%s", pageTestGoroutineDump())
	}
	cancel()
	select {
	case evalErr := <-result:
		if !errors.Is(evalErr, context.Canceled) { t.Fatalf("Eval error = %v, want context.Canceled", evalErr) }
	case <-time.After(2 * time.Second): t.Fatalf("context cancellation did not interrupt Eval\n goroutines:\n%s", pageTestGoroutineDump())
	}
	if got, ok := page.Document().GetElementByID("target").GetAttribute("data-before-cancel"); !ok || got != "kept" {
		t.Fatalf("DOM mutation after canceled Eval = %q, %v; want kept, true", got, ok)
	}
	if changes != 1 { t.Fatalf("OnChange calls after canceled Eval = %d, want 1", changes) }
}

// OnChange is post-execution notification: a callback may replace the page,
// but that must not retroactively change the already completed Eval result.
func TestPageEvalResultSurvivesReentrantOnChangeNavigation(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/replacement" {
			_, _ = w.Write([]byte(`<html><head><title>replacement</title></head><body></body></html>`))
			return
		}
		_, _ = w.Write([]byte(`<html><head><title>before</title></head><body><div id="target"></div></body></html>`))
	}))
	defer server.Close()
	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }
	if err := page.Navigate(context.Background(), server.URL+"/initial"); err != nil { t.Fatal(err) }

	replaced := false
	var replacementErr error
	page.OnChange(func(*Document) {
		if replaced { return }
		replaced = true
		replacementErr = page.Navigate(context.Background(), server.URL+"/replacement")
	})
	value, evalErr := page.Eval(context.Background(), `document.getElementById("target").setAttribute("data-eval", "done"); 42`)
	if evalErr != nil {
		t.Fatalf("Eval returned an error after its OnChange callback navigated: %v", evalErr)
	}
	if fmt.Sprint(value) != "42" {
		t.Fatalf("Eval result = %v, want 42", value)
	}
	if replacementErr != nil { t.Fatalf("reentrant replacement navigation: %v", replacementErr) }
	if title, err := page.Title(); err != nil || title != "replacement" {
		t.Fatalf("final title = %q, err = %v; want replacement", title, err)
	}
}


// Stage 791: once an Eval OnChange callback replaces the active document,
// suppress every remaining callback and queued notification for the old one.
func TestPageEvalSuppressesQueuedChangesAfterReentrantNavigation(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/replacement" {
			_, _ = w.Write([]byte(`<html><head><title>replacement</title></head><body></body></html>`))
			return
		}
		_, _ = w.Write([]byte(`<html><head><title>initial</title></head><body><div id="target"></div></body></html>`))
	}))
	defer server.Close()

	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }
	if err := page.Navigate(context.Background(), server.URL+"/initial"); err != nil { t.Fatal(err) }

	oldDocument := page.Document()
	firstObserverCalls, secondObserverCalls := 0, 0
	var replacementErr error
	page.OnChange(func(document *Document) {
		if document != oldDocument { return }
		firstObserverCalls++
		if firstObserverCalls == 1 {
			replacementErr = page.Navigate(context.Background(), server.URL+"/replacement")
		}
	})
	page.OnChange(func(document *Document) {
		if document == oldDocument { secondObserverCalls++ }
	})

	value, evalErr := page.Eval(context.Background(), `
		const target = document.getElementById("target");
		target.setAttribute("data-first", "done");
		target.setAttribute("data-second", "done");
		17;
	`)
	if evalErr != nil { t.Fatalf("Eval: %v", evalErr) }
	if fmt.Sprint(value) != "17" { t.Fatalf("Eval result = %v, want 17", value) }
	if replacementErr != nil { t.Fatalf("reentrant replacement navigation: %v", replacementErr) }
	if firstObserverCalls != 1 {
		t.Fatalf("first observer calls for old document = %d, want 1", firstObserverCalls)
	}
	if secondObserverCalls != 0 {
		t.Fatalf("second observer calls for old document = %d, want 0 after replacement", secondObserverCalls)
	}
	if page.Document() == oldDocument { t.Fatal("replacement document was not committed") }
	if title, err := page.Title(); err != nil || title != "replacement" {
		t.Fatalf("final title = %q, err = %v; want replacement", title, err)
	}
}


// Stage 792: a context canceled before Eval starts must not execute JavaScript.
func TestPageEvalPreCanceledContextDoesNotExecuteScript(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`<html><head><title>stable</title></head><body><div id="target"></div></body></html>`))
	}))
	defer server.Close()
	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }
	if err := page.Navigate(context.Background(), server.URL); err != nil { t.Fatal(err) }

	changes := 0
	page.OnChange(func(*Document) { changes++ })
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, evalErr := page.Eval(ctx, `document.getElementById("target").setAttribute("data-should-not-run", "yes")`)
	if !errors.Is(evalErr, context.Canceled) {
		t.Fatalf("Eval error = %v, want context.Canceled", evalErr)
	}
	if _, ok := page.Document().GetElementByID("target").GetAttribute("data-should-not-run"); ok {
		t.Fatal("JavaScript ran despite context already being canceled")
	}
	if changes != 0 {
		t.Fatalf("OnChange calls = %d, want 0 for pre-canceled Eval", changes)
	}

	value, err := page.Eval(context.Background(), `document.title`)
	if err != nil { t.Fatalf("Eval after pre-canceled call: %v", err) }
	if got := fmt.Sprint(value); got != "stable" {
		t.Fatalf("Eval after pre-canceled call = %q, want stable", got)
	}
}

// Stage 792: after an active Eval is interrupted, the persistent Goja Runtime
// must be reusable and must not inherit a stale interrupt.
func TestPageEvalRuntimeRecoversAfterContextCancellation(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`<html><head><title>before</title></head><body><div id="target"></div></body></html>`))
	}))
	defer server.Close()
	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer func() {
		closed := make(chan struct{})
		go func() {
			_ = browser.Close()
			close(closed)
		}()
		select {
		case <-closed:
		case <-time.After(2 * time.Second):
			t.Errorf("browser cleanup did not finish after Runtime recovery test; goroutines:\n%s", pageTestGoroutineDump())
		}
	}()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }
	if err := page.Navigate(context.Background(), server.URL); err != nil { t.Fatal(err) }

	page.jsMu.Lock()
	owner := page.jsOwner
	generation := page.jsGeneration
	page.jsMu.Unlock()
	if owner == nil || generation == 0 {
		t.Fatal("navigation did not install a Runtime owner")
	}
	mutationReached := make(chan struct{})
	if _, err := owner.doForGeneration(context.Background(), generation, func(runtime *headlessjs.Runtime) (any, error) {
		var once sync.Once
		return nil, runtime.Set("signalMutationReached", func() {
			once.Do(func() { close(mutationReached) })
		})
	}); err != nil {
		t.Fatalf("install mutation signal: %v", err)
	}

	changes := 0
	page.OnChange(func(*Document) { changes++ })
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	result := make(chan error, 1)
	go func() {
		_, evalErr := page.Eval(ctx, `document.getElementById("target").setAttribute("data-before-interrupt", "kept"); signalMutationReached(); while (true) {}`)
		result <- evalErr
	}()
	// Cancel only after the script confirms its mutation has completed.
	select {
	case <-mutationReached:
	case <-time.After(2 * time.Second):
		t.Fatalf("Eval did not complete its DOM mutation before the deadline\n goroutines:\n%s", pageTestGoroutineDump())
	}
	cancel()
	select {
	case evalErr := <-result:
		if !errors.Is(evalErr, context.Canceled) {
			t.Fatalf("interrupted Eval error = %v, want context.Canceled", evalErr)
		}
	case <-time.After(2 * time.Second):
		t.Fatalf("context cancellation did not interrupt Eval; goroutines:\n%s", pageTestGoroutineDump())
	}

	if got, ok := page.Document().GetElementByID("target").GetAttribute("data-before-interrupt"); !ok || got != "kept" {
		t.Fatalf("pre-interrupt DOM mutation = %q, %v; want kept, true", got, ok)
	}
	if changes != 1 {
		t.Fatalf("OnChange calls after interrupted Eval = %d, want 1", changes)
	}

	type evalResult struct {
		value any
		err error
	}
	recovery := make(chan evalResult, 1)
	go func() {
		value, evalErr := page.Eval(context.Background(), `
			document.title = "recovered";
			document.getElementById("target").setAttribute("data-after-recovery", "yes");
			23;
		`)
		recovery <- evalResult{value: value, err: evalErr}
	}()
	var recovered evalResult
	select {
	case recovered = <-recovery:
	case <-time.After(2 * time.Second):
		t.Fatalf("Runtime did not recover for the next Eval; goroutines:\n%s", pageTestGoroutineDump())
	}
	if recovered.err != nil { t.Fatalf("Eval after Runtime interruption: %v", recovered.err) }
	if got := fmt.Sprint(recovered.value); got != "23" { t.Fatalf("recovery Eval result = %q, want 23", got) }
	if title, err := page.Title(); err != nil || title != "recovered" {
		t.Fatalf("recovered title = %q, err = %v; want recovered", title, err)
	}
	if got, ok := page.Document().GetElementByID("target").GetAttribute("data-after-recovery"); !ok || got != "yes" {
		t.Fatalf("post-recovery DOM mutation = %q, %v; want yes, true", got, ok)
	}
	if changes != 3 {
		t.Fatalf("total OnChange calls = %d, want 3 (one before interrupt, two after recovery)", changes)
	}
}

func TestPageEvalCanReenterFromOnChangeCallback(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`<html><head><title>initial</title></head><body><div id="target"></div></body></html>`))
	}))
	defer server.Close()
	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }
	if err := page.Navigate(context.Background(), server.URL); err != nil { t.Fatal(err) }

	callbackCalls := 0
	nestedStarted := false
	var nestedValue any
	var nestedErr error
	page.OnChange(func(*Document) {
		callbackCalls++
		if nestedStarted { return }
		nestedStarted = true
		nestedValue, nestedErr = page.Eval(context.Background(), `
			document.getElementById("target").setAttribute("data-nested", "yes");
			41;
		`)
	})

	outerValue, outerErr := page.Eval(context.Background(), `
		document.getElementById("target").setAttribute("data-outer", "yes");
		31;
	`)
	if outerErr != nil { t.Fatalf("outer Eval: %v", outerErr) }
	if fmt.Sprint(outerValue) != "31" {
		t.Fatalf("outer Eval result = %v, want 31", outerValue)
	}
	if nestedErr != nil { t.Fatalf("nested Eval from OnChange: %v", nestedErr) }
	if fmt.Sprint(nestedValue) != "41" {
		t.Fatalf("nested Eval result = %v, want 41", nestedValue)
	}
	if callbackCalls != 2 {
		t.Fatalf("OnChange calls after nested Eval = %d, want 2", callbackCalls)
	}

	for name, want := range map[string]string{"data-outer": "yes", "data-nested": "yes"} {
		if got, ok := page.Document().GetElementByID("target").GetAttribute(name); !ok || got != want {
			t.Fatalf("%s = %q, %v; want %q, true", name, got, ok, want)
		}
	}

	// A later standalone Eval proves the temporary Document.onChange hook from
	// both nested and outer calls was restored rather than left detached.
	if _, err := page.Eval(context.Background(), `document.getElementById("target").setAttribute("data-later", "yes"); 53`); err != nil {
		t.Fatalf("independent Eval after nested callback: %v", err)
	}
	if callbackCalls != 3 {
		t.Fatalf("OnChange calls after independent Eval = %d, want 3", callbackCalls)
	}
	if got, ok := page.Document().GetElementByID("target").GetAttribute("data-later"); !ok || got != "yes" {
		t.Fatalf("later mutation = %q, %v; want yes, true", got, ok)
	}
}



// pageTestGoroutineDump captures all goroutine stacks to make bounded concurrency
// regressions diagnosable from a single focused test failure.
func pageTestGoroutineDump() string {
	// A full pprof goroutine profile formats every stack and can itself take
	// longer than the test deadline when the suite has accumulated thousands
	// of goroutines. Keep failure diagnostics bounded so they cannot turn a
	// useful assertion timeout into the package-wide test timeout.
	const maxDumpBytes = 256 << 10
	buffer := make([]byte, maxDumpBytes)
	n := runtime.Stack(buffer, true)
	if n == len(buffer) {
		const truncated = "\n[goroutine dump truncated at 256 KiB]"
		if len(truncated) < len(buffer) {
			copy(buffer[len(buffer)-len(truncated):], truncated)
		}
	}
	return string(buffer[:n])
}

// evalStartSignalContext exposes when Eval's cancellation watcher has subscribed
// to the context. The test uses this to coordinate navigation overlap without
// relying solely on a sleep to start the two operations.
type evalStartSignalContext struct {
	context.Context
	done chan struct{}
	started chan struct{}
	once sync.Once
}

func (c *evalStartSignalContext) Done() <-chan struct{} {
	c.once.Do(func() { close(c.started) })
	return c.done
}

func (c *evalStartSignalContext) Err() error {
	select {
	case <-c.done:
		return context.Canceled
	default:
		return nil
	}
}

func (c *evalStartSignalContext) cancel() {
	close(c.done)
}

// Stage 794: a navigation may fetch its replacement while Eval owns the
// persistent Runtime. Once Eval exits, navigation must commit a consistent
// Document/Runtime pair and later Eval calls must use that replacement.
func TestPageEvalOverlapsNavigationAndUsesCommittedDocument(t *testing.T) {
	var phaseMu sync.Mutex
	phase := "test setup"
	setPhase := func(value string) { phaseMu.Lock(); phase = value; phaseMu.Unlock() }
	getPhase := func() string { phaseMu.Lock(); defer phaseMu.Unlock(); return phase }
	watchdogDone := make(chan struct{})
	defer close(watchdogDone)
	go func() {
		timer := time.NewTimer(6 * time.Second)
		defer timer.Stop()
		select {
		case <-watchdogDone:
			return
		case <-timer.C:
			t.Errorf("Eval/navigation overlap regression stalled during %v\n goroutines:\n%s", getPhase(), pageTestGoroutineDump())
		}
	}()

	setPhase("HTTP server setup")
	requestStarted := make(chan struct{})
	allowResponse := make(chan struct{})
	responseWritten := make(chan struct{})
	var allowResponseOnce sync.Once
	releaseResponse := func() { allowResponseOnce.Do(func() { close(allowResponse) }) }
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/replacement" {
			close(requestStarted)
			<-allowResponse
			_, _ = w.Write([]byte(`<html><head><title>replacement</title></head><body><div id="replacement"></div></body></html>`))
			close(responseWritten)
			return
		}
		_, _ = w.Write([]byte(`<html><head><title>initial</title></head><body><div id="old"></div></body></html>`))
	}))
	defer server.Close()
	// The handler deliberately waits for the test to release the response.
	// Release it on every exit before httptest.Server.Close waits for handlers.
	defer releaseResponse()
	setPhase("browser creation")
	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }
	setPhase("initial navigation")
	if err := page.Navigate(context.Background(), server.URL+"/initial"); err != nil { t.Fatal(err) }
	oldDocument := page.Document()

	evalCtx := &evalStartSignalContext{
		Context: context.Background(),
		done: make(chan struct{}),
		started: make(chan struct{}),
	}
	evalResult := make(chan error, 1)
	setPhase("starting infinite Eval")
	go func() {
		_, evalErr := page.Eval(evalCtx, `
			document.getElementById("old").setAttribute("data-before-navigation", "kept");
			while (true) {}
		`)
		evalResult <- evalErr
	}()
	select {
	case <-evalCtx.started:
	case <-time.After(2 * time.Second):
		t.Fatalf("Eval did not install its cancellation watcher\n goroutines:\n%s", pageTestGoroutineDump())
	}
	// Let the now-subscribed execution enter RunString and complete the
	// synchronous mutation before the cancellation/navigation race is arranged.
	time.Sleep(25 * time.Millisecond)

	setPhase("Eval active; starting replacement navigation")
	navigateResult := make(chan error, 1)
	go func() {
		navigateResult <- page.Navigate(context.Background(), server.URL+"/replacement")
	}()
	select {
	case <-requestStarted:
	case <-time.After(2 * time.Second):
		setPhase("canceling Eval and waiting for Runtime interrupt")
		evalCtx.cancel()
		t.Fatalf("replacement navigation did not reach the HTTP handler\n goroutines:\n%s", pageTestGoroutineDump())
	}

	// Deliver the complete replacement response while Eval still owns jsMu.
	// Navigate can parse its candidate but must wait for Eval to release the Runtime
	// before it atomically commits the replacement Document/Runtime pair.
	setPhase("replacement response and candidate commit")
	releaseResponse()
	select {
	case <-responseWritten:
	case <-time.After(2 * time.Second):
		evalCtx.cancel()
		t.Fatalf("replacement response was not written while Eval was active\n goroutines:\n%s", pageTestGoroutineDump())
	}
	// Allow the navigation goroutine to consume the response and reach commit.
	time.Sleep(25 * time.Millisecond)
	evalCtx.cancel()
	select {
	case evalErr := <-evalResult:
		if !errors.Is(evalErr, context.Canceled) {
			t.Fatalf("overlapped Eval error = %v, want context.Canceled", evalErr)
		}
	case <-time.After(2 * time.Second):
		t.Fatalf("Eval did not release the Runtime after cancellation\n goroutines:\n%s", pageTestGoroutineDump())
	}
	if got, ok := oldDocument.GetElementByID("old").GetAttribute("data-before-navigation"); !ok || got != "kept" {
		t.Fatalf("old Document pre-navigation mutation = %q, %v; want kept, true", got, ok)
	}
	setPhase("waiting for replacement navigation commit")
	select {
	case navigateErr := <-navigateResult:
		if navigateErr != nil { t.Fatalf("replacement Navigate: %v", navigateErr) }
	case <-time.After(2 * time.Second):
		t.Fatalf("replacement navigation did not commit after Eval released the Runtime\n goroutines:\n%s", pageTestGoroutineDump())
	}

	newDocument := page.Document()
	if newDocument == nil || newDocument == oldDocument {
		t.Fatal("navigation did not replace the active Document")
	}
	if got := page.URL(); got != server.URL+"/replacement" {
		t.Fatalf("page URL = %q, want replacement URL", got)
	}
	if got, err := page.Title(); err != nil || got != "replacement" {
		t.Fatalf("page title = %q, err = %v; want replacement", got, err)
	}
	if newDocument.GetElementByID("replacement") == nil {
		t.Fatal("replacement Document is missing its expected element")
	}
	if newDocument.GetElementByID("old") != nil {
		t.Fatal("replacement Document unexpectedly contains the old page element")
	}

	setPhase("validating committed document with subsequent Eval")
	value, evalErr := page.Eval(context.Background(), `
		document.title = "evaluated replacement";
		document.getElementById("replacement").setAttribute("data-current-runtime", "yes");
		document.title;
	`)
	if evalErr != nil { t.Fatalf("Eval after concurrent navigation: %v", evalErr) }
	if got := fmt.Sprint(value); got != "evaluated replacement" {
		t.Fatalf("post-navigation Eval result = %q, want evaluated replacement", got)
	}
	if got, err := page.Title(); err != nil || got != "evaluated replacement" {
		t.Fatalf("post-navigation title = %q, err = %v", got, err)
	}
	if got, ok := newDocument.GetElementByID("replacement").GetAttribute("data-current-runtime"); !ok || got != "yes" {
		t.Fatalf("post-navigation mutation = %q, %v; want yes, true", got, ok)
	}
}


// Stage 795: a newer navigation intent supersedes an older candidate even
// when the newer candidate subsequently fails during script execution.
func TestPageFailedSupersedingNavigationPreservesCommittedPage(t *testing.T) {
	slowStarted := make(chan struct{})
	releaseSlow := make(chan struct{})
	slowResponseAttempted := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/stable":
			w.Header().Set("X-Page-State", "stable")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`<html><head><title>stable</title></head><body><div id="stable"></div></body></html>`))
		case "/older-candidate":
			close(slowStarted)
			// Deliberately ignore request cancellation: this fixture models a
			// server that sends a late response after the client has superseded it.
			<-releaseSlow
			// Signal before writing: after the client has canceled, net/http may
			// block while attempting to flush to the abandoned connection.
			close(slowResponseAttempted)
			_, _ = w.Write([]byte(`<html><head><title>older candidate</title></head><body><div id="older"></div></body></html>`))
		case "/newer-failure":
			_, _ = w.Write([]byte(`<html><head><title>failing candidate</title></head><body><script>throw new Error("candidate script failed")</script></body></html>`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	browser, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil {
		t.Fatal(err)
	}
	if err := page.Navigate(context.Background(), server.URL+"/stable"); err != nil {
		t.Fatalf("Navigate(stable): %v", err)
	}

	stableDocument := page.Document()
	stableURL := page.URL()
	stableTitle, err := page.Title()
	if err != nil {
		t.Fatal(err)
	}
	stableStatus := page.StatusCode()
	stableHeaders := page.ResponseHeaders()

	loadCalls, changeCalls := 0, 0
	page.OnLoad(func(*Page) { loadCalls++ })
	page.OnChange(func(*Document) { changeCalls++ })

	olderResult := make(chan error, 1)
	go func() {
		olderResult <- page.Navigate(context.Background(), server.URL+"/older-candidate")
	}()
	select {
	case <-slowStarted:
	case <-time.After(2 * time.Second):
		t.Fatal("older candidate request did not start")
	}

	newerErr := page.Navigate(context.Background(), server.URL+"/newer-failure")
	if newerErr == nil || !strings.Contains(newerErr.Error(), "candidate script failed") {
		t.Fatalf("newer failing navigation error = %v, want script execution failure", newerErr)
	}

	select {
	case olderErr := <-olderResult:
		if olderErr == nil || !strings.Contains(olderErr.Error(), "superseded") {
			t.Fatalf("older candidate error = %v, want superseded navigation", olderErr)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("older candidate did not terminate after being superseded")
	}

	// Even if the older server response arrives late, its generation is stale
	// and it must not replace the last committed page.
	close(releaseSlow)
	select {
	case <-slowResponseAttempted:
	case <-time.After(2 * time.Second):
		t.Fatal("older candidate handler did not release its late response")
	}

	if got := page.Document(); got != stableDocument {
		t.Fatal("failed/superseded candidates replaced the committed Document")
	}
	if got := page.URL(); got != stableURL {
		t.Fatalf("committed URL = %q, want stable URL %q", got, stableURL)
	}
	if got, err := page.Title(); err != nil || got != stableTitle {
		t.Fatalf("committed title = %q, err = %v; want %q", got, err, stableTitle)
	}
	if got := page.StatusCode(); got != stableStatus {
		t.Fatalf("committed status = %d, want %d", got, stableStatus)
	}
	if got := page.ResponseHeaders().Get("X-Page-State"); got != stableHeaders.Get("X-Page-State") {
		t.Fatalf("committed response header = %q, want %q", got, stableHeaders.Get("X-Page-State"))
	}
	if loadCalls != 0 || changeCalls != 0 {
		t.Fatalf("failed/superseded candidates emitted callbacks: OnLoad=%d OnChange=%d", loadCalls, changeCalls)
	}

	value, evalErr := page.Eval(context.Background(), `
		document.getElementById("stable").setAttribute("data-after-failure", "usable");
		document.title;
	`)
	if evalErr != nil {
		t.Fatalf("Eval on preserved committed page: %v", evalErr)
	}
	if got := fmt.Sprint(value); got != stableTitle {
		t.Fatalf("preserved page Eval title = %q, want %q", got, stableTitle)
	}
	if got, ok := stableDocument.GetElementByID("stable").GetAttribute("data-after-failure"); !ok || got != "usable" {
		t.Fatalf("preserved page mutation = %q, %v; want usable, true", got, ok)
	}
}


// Stage 796: cancel navigation while its response body is still streaming.
// The last committed Document and Runtime must remain a coherent, usable state.
func TestPageNavigationCancellationDuringBodyReadPreservesCommittedLifecycle(t *testing.T) {
	bodyStarted := make(chan struct{})
	handlerCanceled := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/stable":
			w.Header().Set("X-Page-Version", "stable")
			_, _ = w.Write([]byte(`<html><head><title>stable</title></head><body><div id="stable"></div><script>globalThis.stableRealm = "alive";</script></body></html>`))
		case "/streaming-candidate":
			w.Header().Set("X-Page-Version", "candidate")
			w.WriteHeader(http.StatusOK)
			_, _ = io.WriteString(w, `<html><head><title>incomplete candidate</title></head><body>`)
			if flusher, ok := w.(http.Flusher); ok {
				flusher.Flush()
			}
			close(bodyStarted)
			<-r.Context().Done()
			close(handlerCanceled)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	browser, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil {
		t.Fatal(err)
	}
	if err := page.Navigate(context.Background(), server.URL+"/stable"); err != nil {
		t.Fatalf("Navigate(stable): %v", err)
	}

	stableDocument := page.Document()
	stableURL := page.URL()
	stableTitle, err := page.Title()
	if err != nil {
		t.Fatal(err)
	}
	stableStatus := page.StatusCode()
	stableHeaders := page.ResponseHeaders()

	requestCalls, changeCalls, loadCalls := 0, 0, 0
	page.OnRequest(func(*http.Request, *http.Response) { requestCalls++ })
	page.OnChange(func(*Document) { changeCalls++ })
	page.OnLoad(func(*Page) { loadCalls++ })

	ctx, cancel := context.WithCancel(context.Background())
	navigationResult := make(chan error, 1)
	go func() {
		navigationResult <- page.Navigate(ctx, server.URL+"/streaming-candidate")
	}()
	select {
	case <-bodyStarted:
	case <-time.After(2 * time.Second):
		cancel()
		t.Fatal("streaming response body did not start")
	}

	cancel()
	select {
	case navigateErr := <-navigationResult:
		if !errors.Is(navigateErr, context.Canceled) {
			t.Fatalf("canceled Navigate error = %v, want context.Canceled", navigateErr)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Navigate did not return after caller canceled during body read")
	}
	select {
	case <-handlerCanceled:
	case <-time.After(2 * time.Second):
		t.Fatal("HTTP handler did not observe request cancellation")
	}

	if page.Document() != stableDocument {
		t.Fatal("canceled candidate replaced the committed Document")
	}
	if got := page.URL(); got != stableURL {
		t.Fatalf("committed URL = %q, want %q", got, stableURL)
	}
	if got, err := page.Title(); err != nil || got != stableTitle {
		t.Fatalf("committed title = %q, err = %v; want %q", got, err, stableTitle)
	}
	if got := page.StatusCode(); got != stableStatus {
		t.Fatalf("committed status = %d, want %d", got, stableStatus)
	}
	if got := page.ResponseHeaders().Get("X-Page-Version"); got != stableHeaders.Get("X-Page-Version") {
		t.Fatalf("committed response header = %q, want %q", got, stableHeaders.Get("X-Page-Version"))
	}
	if requestCalls != 0 || changeCalls != 0 || loadCalls != 0 {
		t.Fatalf("canceled candidate lifecycle callbacks: request=%d change=%d load=%d; want all zero", requestCalls, changeCalls, loadCalls)
	}

	value, evalErr := page.Eval(context.Background(), `
		document.getElementById("stable").setAttribute("data-after-cancel", "yes");
		stableRealm;
	`)
	if evalErr != nil {
		t.Fatalf("Eval on committed page after canceled navigation: %v", evalErr)
	}
	if got := fmt.Sprint(value); got != "alive" {
		t.Fatalf("committed Runtime value = %q, want alive", got)
	}
	if got, ok := stableDocument.GetElementByID("stable").GetAttribute("data-after-cancel"); !ok || got != "yes" {
		t.Fatalf("committed DOM mutation = %q, %v; want yes, true", got, ok)
	}
}



func TestPageCloseInterruptsInFlightEval(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`<html><body></body></html>`))
	}))
	defer server.Close()

	browser, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil {
		t.Fatal(err)
	}
	if err := page.Navigate(context.Background(), server.URL); err != nil {
		t.Fatalf("Navigate: %v", err)
	}

	page.jsMu.Lock()
	owner := page.jsOwner
	page.jsMu.Unlock()
	if owner == nil {
		t.Fatal("navigation did not install a Runtime owner")
	}

	evalStarted := make(chan struct{})
	if _, err := owner.doForGeneration(context.Background(), owner.generation, func(runtime *headlessjs.Runtime) (any, error) {
		return nil, runtime.Set("signalEvalStarted", func() { close(evalStarted) })
	}); err != nil {
		t.Fatalf("install Eval start signal: %v", err)
	}
	evalResult := make(chan error, 1)
	go func() {
		_, evalErr := page.Eval(context.Background(), "signalEvalStarted(); while (true) {}")
		evalResult <- evalErr
	}()

	select {
	case <-evalStarted:
	case <-time.After(2 * time.Second):
		t.Fatal("Eval did not enter JavaScript before the deadline")
	}

	closeStarted := time.Now()
	if err := page.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	if elapsed := time.Since(closeStarted); elapsed > 2*time.Second {
		t.Fatalf("Page.Close took %s while Eval was executing; want under 2s", elapsed)
	}
	select {
	case evalErr := <-evalResult:
		if evalErr == nil {
			t.Fatal("Eval succeeded after Page.Close interrupted its Runtime")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Eval did not return after Page.Close")
	}
	select {
	case <-owner.done:
	case <-time.After(2 * time.Second):
		t.Fatal("Runtime owner did not stop after Page.Close")
	}
	if _, err := page.Eval(context.Background(), "1 + 1"); err == nil {
		t.Fatal("Eval succeeded after Page.Close")
	}
}


// TestPageRuntimeOwnerQueuedRequestCancellationDoesNotPoisonOwner verifies a
// caller canceled while waiting for the serialized owner handoff is never
// executed and does not prevent later valid work.
func TestPageRuntimeOwnerQueuedRequestCancellationDoesNotPoisonOwner(t *testing.T) {
	owner, err := newPageRuntimeOwnerForGeneration(context.Background(), 9, nil)
	if err != nil {
		t.Fatalf("create Runtime owner: %v", err)
	}
	defer owner.close()

	activeStarted := make(chan struct{})
	releaseActive := make(chan struct{})
	activeResult := make(chan error, 1)
	go func() {
		_, err := owner.doForGeneration(context.Background(), 9, func(*headlessjs.Runtime) (any, error) {
			close(activeStarted)
			<-releaseActive
			return "active", nil
		})
		activeResult <- err
	}()
	select {
	case <-activeStarted:
	case <-time.After(time.Second):
		close(releaseActive)
		t.Fatal("active owner request did not start")
	}

	canceledCallbackCalled := make(chan struct{}, 1)
	queuedCtx, cancelQueued := context.WithCancel(context.Background())
	queuedCallStarted := make(chan struct{})
	queuedResult := make(chan error, 1)
	go func() {
		close(queuedCallStarted)
		_, err := owner.doForGeneration(queuedCtx, 9, func(*headlessjs.Runtime) (any, error) {
			canceledCallbackCalled <- struct{}{}
			return "unexpected", nil
		})
		queuedResult <- err
	}()
	select {
	case <-queuedCallStarted:
	case <-time.After(time.Second):
		close(releaseActive)
		t.Fatal("queued request goroutine did not start")
	}
	// Give the caller time to reach the unbuffered owner handoff while the
	// active callback keeps the owner unavailable.
	time.Sleep(25 * time.Millisecond)
	cancelQueued()

	select {
	case err := <-queuedResult:
		if !errors.Is(err, context.Canceled) {
			close(releaseActive)
			t.Fatalf("queued canceled request error = %v, want context.Canceled", err)
		}
	case <-time.After(time.Second):
		close(releaseActive)
		t.Fatal("queued request did not return after its context was canceled")
	}

	close(releaseActive)
	select {
	case err := <-activeResult:
		if err != nil {
			t.Fatalf("active request returned error: %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("active request did not finish after release")
	}
	select {
	case <-canceledCallbackCalled:
		t.Fatal("canceled queued request callback was executed")
	default:
	}

	value, err := owner.doForGeneration(context.Background(), 9, func(*headlessjs.Runtime) (any, error) {
		return "recovered", nil
	})
	if err != nil {
		t.Fatalf("valid request after queued cancellation: %v", err)
	}
	if value != "recovered" {
		t.Fatalf("valid request result = %v, want recovered", value)
	}
}


// TestPageRuntimeOwnerRejectsRequestsDuringClose verifies shutdown rejects
// newly submitted work while an active callback is still being cleaned up.
func TestPageRuntimeOwnerRejectsRequestsDuringClose(t *testing.T) {
	owner, err := newPageRuntimeOwnerForGeneration(context.Background(), 11, nil)
	if err != nil {
		t.Fatalf("create Runtime owner: %v", err)
	}

	activeStarted := make(chan struct{})
	releaseActive := make(chan struct{})
	activeResult := make(chan error, 1)
	go func() {
		_, err := owner.doForGeneration(context.Background(), 11, func(*headlessjs.Runtime) (any, error) {
			close(activeStarted)
			<-releaseActive
			return "active", nil
		})
		activeResult <- err
	}()
	select {
	case <-activeStarted:
	case <-time.After(time.Second):
		close(releaseActive)
		t.Fatal("active owner request did not start")
	}

	closeReturned := make(chan struct{})
	go func() {
		owner.close()
		close(closeReturned)
	}()
	select {
	case <-owner.stop:
	case <-time.After(time.Second):
		close(releaseActive)
		t.Fatal("owner close did not publish stop")
	}

	callbackCalled := false
	_, err = owner.doForGeneration(context.Background(), 11, func(*headlessjs.Runtime) (any, error) {
		callbackCalled = true
		return "unexpected", nil
	})
	if !errors.Is(err, errPageRuntimeOwnerClosed) {
		close(releaseActive)
		t.Fatalf("request during close error = %v, want %v", err, errPageRuntimeOwnerClosed)
	}
	if callbackCalled {
		close(releaseActive)
		t.Fatal("request submitted during close executed its callback")
	}

	close(releaseActive)
	select {
	case err := <-activeResult:
		if err != nil {
			t.Fatalf("active request returned error: %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("active request did not finish after release")
	}
	select {
	case <-closeReturned:
	case <-time.After(time.Second):
		t.Fatal("owner close did not return after active request finished")
	}
}


// TestPageRuntimeOwnerCompletionQueueFullAndShutdownDrain verifies bounded
// completion publication and that shutdown discards every accepted pending
// completion without applying it.
func TestPageRuntimeOwnerCompletionQueueFullAndShutdownDrain(t *testing.T) {
	owner, err := newPageRuntimeOwnerForGeneration(context.Background(), 13, nil)
	if err != nil {
		t.Fatalf("create Runtime owner: %v", err)
	}
	defer owner.close()

	activeStarted := make(chan struct{})
	releaseActive := make(chan struct{})
	var releaseOnce sync.Once
	release := func() { releaseOnce.Do(func() { close(releaseActive) }) }
	defer release()

	activeResult := make(chan error, 1)
	go func() {
		_, err := owner.doForGeneration(context.Background(), 13, func(*headlessjs.Runtime) (any, error) {
			close(activeStarted)
			<-releaseActive
			return nil, nil
		})
		activeResult <- err
	}()
	select {
	case <-activeStarted:
	case <-time.After(time.Second):
		t.Fatal("active owner request did not start")
	}

	const queueCapacity = 64
	discarded := make(chan error, queueCapacity)
	var applied atomic.Int32
	for id := uint64(1); id <= queueCapacity; id++ {
		err := owner.enqueueHostCompletion(pageRuntimeHostCompletion{
			generation: 13,
			id:         id,
			kind:       "test",
			apply: func(*headlessjs.Runtime, any, error) {
				applied.Add(1)
			},
			discard: func(err error) {
				discarded <- err
			},
		})
		if err != nil {
			t.Fatalf("enqueue completion %d/%d: %v", id, queueCapacity, err)
		}
	}

	err = owner.enqueueHostCompletion(pageRuntimeHostCompletion{
		generation: 13,
		id:         queueCapacity + 1,
		kind:       "overflow",
		apply:      func(*headlessjs.Runtime, any, error) {},
	})
	if !errors.Is(err, errPageRuntimeOwnerCompletionQueueFull) {
		t.Fatalf("overflow enqueue error = %v, want %v", err, errPageRuntimeOwnerCompletionQueueFull)
	}

	closeReturned := make(chan struct{})
	go func() {
		owner.close()
		close(closeReturned)
	}()
	select {
	case <-owner.stop:
	case <-time.After(time.Second):
		t.Fatal("owner close did not publish stop")
	}

	err = owner.enqueueHostCompletion(pageRuntimeHostCompletion{
		generation: 13,
		id:         queueCapacity + 2,
		kind:       "after-close",
		apply:      func(*headlessjs.Runtime, any, error) {},
	})
	if !errors.Is(err, errPageRuntimeOwnerClosed) {
		t.Fatalf("enqueue after close error = %v, want %v", err, errPageRuntimeOwnerClosed)
	}

	release()
	select {
	case err := <-activeResult:
		if err != nil {
			t.Fatalf("active request returned error: %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("active request did not finish after release")
	}
	select {
	case <-closeReturned:
	case <-time.After(time.Second):
		t.Fatal("owner close did not finish after active request")
	}

	for i := 0; i < queueCapacity; i++ {
		select {
		case err := <-discarded:
			if !errors.Is(err, errPageRuntimeOwnerClosed) {
				t.Fatalf("discard error = %v, want %v", err, errPageRuntimeOwnerClosed)
			}
		case <-time.After(time.Second):
			t.Fatalf("received %d/%d pending completion discard callbacks", i, queueCapacity)
		}
	}
	if got := applied.Load(); got != 0 {
		t.Fatalf("applied pending completions = %d, want 0", got)
	}
}


// TestPageRuntimeOwnerShutdownDiscardCallbackCanReenterOwner verifies shutdown
// invokes host discard callbacks outside completionMu, allowing safe re-entry.
func TestPageRuntimeOwnerShutdownDiscardCallbackCanReenterOwner(t *testing.T) {
	owner, err := newPageRuntimeOwnerForGeneration(context.Background(), 44, nil)
	if err != nil {
		t.Fatalf("create Runtime owner: %v", err)
	}

	activeStarted := make(chan struct{})
	releaseActive := make(chan struct{})
	var releaseOnce sync.Once
	release := func() { releaseOnce.Do(func() { close(releaseActive) }) }
	defer release()

	activeResult := make(chan error, 1)
	go func() {
		_, err := owner.doForGeneration(context.Background(), 44, func(*headlessjs.Runtime) (any, error) {
			close(activeStarted)
			<-releaseActive
			return nil, nil
		})
		activeResult <- err
	}()
	select {
	case <-activeStarted:
	case <-time.After(time.Second):
		t.Fatal("active owner request did not start")
	}

	reentered := make(chan error, 1)
	if err := owner.enqueueNextHostCompletion(pageRuntimeHostCompletion{
		generation: 44,
		kind:       "reentrant-shutdown-discard",
		apply:      func(*headlessjs.Runtime, any, error) {},
		discard: func(error) {
			// Re-enter the publication API while shutdown is draining. It must
			// promptly report closed instead of deadlocking on completionMu.
			reentered <- owner.enqueueNextHostCompletion(pageRuntimeHostCompletion{
				generation: 44,
				kind:       "nested-after-close",
				apply:      func(*headlessjs.Runtime, any, error) {},
			})
		},
	}); err != nil {
		t.Fatalf("enqueue pending completion: %v", err)
	}

	closeDone := make(chan struct{})
	go func() {
		owner.close()
		close(closeDone)
	}()
	select {
	case <-owner.stop:
	case <-time.After(time.Second):
		t.Fatal("owner close did not signal shutdown")
	}

	release()
	select {
	case err := <-activeResult:
		if err != nil {
			t.Fatalf("active request returned error: %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("active request did not finish during shutdown")
	}

	select {
	case err := <-reentered:
		if !errors.Is(err, errPageRuntimeOwnerClosed) {
			t.Fatalf("reentrant enqueue error = %v, want %v", err, errPageRuntimeOwnerClosed)
		}
	case <-time.After(time.Second):
		t.Fatal("shutdown discard callback did not complete its reentrant enqueue")
	}
	select {
	case <-closeDone:
	case <-time.After(time.Second):
		t.Fatal("owner close did not finish after reentrant discard callback")
	}
}

// TestPageRuntimeOwnerConcurrentPublishAndCloseDiscardsEveryAcceptedCompletion
// races multiple producers against shutdown and verifies that every accepted
// completion is discarded exactly once while rejected publications are inert.
func TestPageRuntimeOwnerConcurrentPublishAndCloseDiscardsEveryAcceptedCompletion(t *testing.T) {
	owner, err := newPageRuntimeOwnerForGeneration(context.Background(), 45, nil)
	if err != nil {
		t.Fatalf("create Runtime owner: %v", err)
	}

	activeStarted := make(chan struct{})
	releaseActive := make(chan struct{})
	var releaseOnce sync.Once
	release := func() { releaseOnce.Do(func() { close(releaseActive) }) }
	defer release()

	activeResult := make(chan error, 1)
	go func() {
		_, err := owner.doForGeneration(context.Background(), 45, func(*headlessjs.Runtime) (any, error) {
			close(activeStarted)
			<-releaseActive
			return nil, nil
		})
		activeResult <- err
	}()
	select {
	case <-activeStarted:
	case <-time.After(time.Second):
		t.Fatal("active owner request did not start")
	}

	discarded := make(chan uint64, 129)
	makeCompletion := func(id uint64) pageRuntimeHostCompletion {
		return pageRuntimeHostCompletion{
			generation: 45,
			id:         id,
			kind:       "publish-close-race",
			apply:      func(*headlessjs.Runtime, any, error) {},
			discard: func(error) {
				discarded <- id
			},
		}
	}
	// Reserve one accepted completion so the test always verifies a non-empty
	// shutdown drain, independent of which side wins the concurrent race.
	if err := owner.enqueueHostCompletion(makeCompletion(1)); err != nil {
		t.Fatalf("enqueue baseline completion: %v", err)
	}

	const producers = 128
	start := make(chan struct{})
	type publishResult struct {
		id  uint64
		err error
	}
	results := make(chan publishResult, producers)
	var producerWG sync.WaitGroup
	producerWG.Add(producers)
	for i := 0; i < producers; i++ {
		id := uint64(i + 2)
		go func() {
			defer producerWG.Done()
			<-start
			results <- publishResult{id: id, err: owner.enqueueHostCompletion(makeCompletion(id))}
		}()
	}

	closeDone := make(chan struct{})
	go func() {
		<-start
		owner.close()
		close(closeDone)
	}()
	close(start)

	accepted := map[uint64]bool{1: true}
	for i := 0; i < producers; i++ {
		result := <-results
		if result.err == nil {
			accepted[result.id] = true
			continue
		}
		if !errors.Is(result.err, errPageRuntimeOwnerClosed) &&
			!errors.Is(result.err, errPageRuntimeOwnerCompletionQueueFull) {
			t.Errorf("producer %d enqueue error = %v, want closed or queue-full", result.id, result.err)
		}
	}
	producerWG.Wait()

	select {
	case <-owner.stop:
	case <-time.After(time.Second):
		t.Fatal("owner close did not signal shutdown")
	}
	release()
	select {
	case err := <-activeResult:
		if err != nil {
			t.Fatalf("active request returned error: %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("active request did not finish during shutdown")
	}
	select {
	case <-closeDone:
	case <-time.After(time.Second):
		t.Fatal("owner close did not finish after concurrent publications")
	}

	seen := make(map[uint64]int, len(accepted))
	for range accepted {
		select {
		case id := <-discarded:
			seen[id]++
		case <-time.After(time.Second):
			t.Fatalf("received %d/%d discard callbacks", len(seen), len(accepted))
		}
	}
	for id := range accepted {
		if seen[id] != 1 {
			t.Errorf("accepted completion %d discard count = %d, want exactly 1", id, seen[id])
		}
	}
	if len(seen) != len(accepted) {
		t.Fatalf("discarded completion count = %d, accepted completion count = %d", len(seen), len(accepted))
	}
}


// TestPageRuntimeOwnerCloseDuringCompletionCallbackFinishesInFlightApply
// defines the shutdown boundary for a completion already dequeued by the owner:
// its apply callback finishes once, is not reclassified as pending/discarded,
// and does not trigger a post-shutdown jobs checkpoint.

// TestPageRuntimeOwnerParentCancellationWaitsForSuccessfulInFlightCompletion
// verifies a successful host apply is allowed to return before parent shutdown,
// while its post-apply wake is skipped and cleanup runs exactly once.
func TestPageRuntimeOwnerParentCancellationWaitsForSuccessfulInFlightCompletion(t *testing.T) {
	ownerCtx, cancelOwner := context.WithCancel(context.Background())
	var applyCalls atomic.Int32
	var discardCalls atomic.Int32
	var wakeCalls atomic.Int32
	var cleanupCalls atomic.Int32
	applyStarted := make(chan struct{})
	releaseApply := make(chan struct{})
	owner, err := newPageRuntimeOwnerForGeneration(
		ownerCtx,
		80,
		nil,
		func(*headlessjs.Runtime) { wakeCalls.Add(1) },
		func(*headlessjs.Runtime) { cleanupCalls.Add(1) },
	)
	if err != nil {
		cancelOwner()
		t.Fatalf("create Runtime owner: %v", err)
	}
	if err := owner.enqueueNextHostCompletion(pageRuntimeHostCompletion{
		generation: 80,
		kind:       "parent-cancel-during-successful-completion",
		apply: func(*headlessjs.Runtime, any, error) {
			applyCalls.Add(1)
			close(applyStarted)
			<-releaseApply
		},
		discard: func(error) { discardCalls.Add(1) },
	}); err != nil {
		close(releaseApply)
		owner.close()
		cancelOwner()
		t.Fatalf("enqueue host completion: %v", err)
	}
	select {
	case <-applyStarted:
	case <-time.After(time.Second):
		close(releaseApply)
		owner.close()
		cancelOwner()
		t.Fatal("completion apply did not start")
	}

	cancelOwner()
	select {
	case <-owner.done:
		close(releaseApply)
		t.Fatal("owner finished while successful completion apply was still running")
	default:
	}
	if got := cleanupCalls.Load(); got != 0 {
		t.Fatalf("cleanup calls before completion apply returned = %d, want 0", got)
	}

	close(releaseApply)
	select {
	case <-owner.done:
	case <-time.After(time.Second):
		t.Fatal("owner did not finish after successful completion apply returned")
	}
	if got := applyCalls.Load(); got != 1 {
		t.Fatalf("completion apply calls = %d, want exactly once", got)
	}
	if got := wakeCalls.Load(); got != 0 {
		t.Fatalf("post-cancellation wake calls = %d, want 0", got)
	}
	if got := discardCalls.Load(); got != 0 {
		t.Fatalf("discard calls = %d, want 0 for a successfully applied completion", got)
	}
	if got := cleanupCalls.Load(); got != 1 {
		t.Fatalf("cleanup calls = %d, want exactly once", got)
	}
	owner.close()
}


// TestPageRuntimeOwnerCloseDuringPanickingCompletionDiscardsOnce verifies an
// in-flight apply panic during shutdown is reported through its discard
// callback exactly once and never starts a post-shutdown checkpoint.

// TestPageRuntimeOwnerParentCancellationDuringPanickingCompletionDiscardsOnce
// verifies parent cancellation during an in-flight apply does not strand the
// owner and still routes a subsequent callback panic to discard exactly once.
func TestPageRuntimeOwnerParentCancellationDuringPanickingCompletionDiscardsOnce(t *testing.T) {
	parent, cancelParent := context.WithCancel(context.Background())
	defer cancelParent()

	var applied atomic.Int32
	var discarded atomic.Int32
	var wakeCalls atomic.Int32
	discardResult := make(chan error, 1)
	owner, err := newPageRuntimeOwnerForGeneration(parent, 48, nil, func(*headlessjs.Runtime) {
		wakeCalls.Add(1)
	})
	if err != nil {
		t.Fatalf("create Runtime owner: %v", err)
	}

	applyStarted := make(chan struct{})
	releaseApply := make(chan struct{})
	var releaseOnce sync.Once
	release := func() { releaseOnce.Do(func() { close(releaseApply) }) }
	defer release()

	if err := owner.enqueueNextHostCompletion(pageRuntimeHostCompletion{
		generation: 48,
		kind:       "parent-cancel-in-flight-panic",
		apply: func(*headlessjs.Runtime, any, error) {
			applied.Add(1)
			close(applyStarted)
			<-releaseApply
			panic("completion panic after parent cancellation")
		},
		discard: func(err error) {
			discarded.Add(1)
			discardResult <- err
		},
	}); err != nil {
		t.Fatalf("enqueue completion: %v", err)
	}

	select {
	case <-applyStarted:
	case <-time.After(time.Second):
		t.Fatal("completion apply callback did not start")
	}

	cancelParent()
	select {
	case <-parent.Done():
	case <-time.After(time.Second):
		t.Fatal("parent context cancellation was not observable")
	}

	release()
	select {
	case err := <-discardResult:
		if err == nil || !strings.Contains(err.Error(), "completion panic after parent cancellation") {
			t.Fatalf("discard error = %v, want contained callback panic", err)
		}
	case <-time.After(time.Second):
		t.Fatal("in-flight callback panic was not delivered to discard")
	}
	select {
	case <-owner.done:
	case <-time.After(time.Second):
		t.Fatal("owner did not exit after parent cancellation and callback panic")
	}

	if got := applied.Load(); got != 1 {
		t.Fatalf("in-flight apply count = %d, want 1", got)
	}
	if got := discarded.Load(); got != 1 {
		t.Fatalf("in-flight discard count = %d, want exactly 1", got)
	}
	if got := wakeCalls.Load(); got != 0 {
		t.Fatalf("post-cancellation wake checkpoint count = %d, want 0", got)
	}
}


// TestPageRuntimeOwnerParentCancellationDiscardsInFlightAndQueuedCompletions
// verifies cancellation gives the in-flight panicking completion and every
// still-queued completion exactly one, distinct terminal discard callback.

// TestPageRuntimeOwnerParentCancellationDrainContinuesAfterDiscardPanic
// verifies a panicking discard callback cannot prevent later queued
// completions from being discarded when the owner exits via parent cancel.
func TestPageRuntimeOwnerParentCancellationDrainContinuesAfterDiscardPanic(t *testing.T) {
	parent, cancelParent := context.WithCancel(context.Background())
	defer cancelParent()

	owner, err := newPageRuntimeOwnerForGeneration(parent, 50, nil)
	if err != nil {
		t.Fatalf("create Runtime owner: %v", err)
	}

	activeStarted := make(chan struct{})
	releaseActive := make(chan struct{})
	var releaseOnce sync.Once
	release := func() { releaseOnce.Do(func() { close(releaseActive) }) }
	defer release()

	activeResult := make(chan error, 1)
	go func() {
		_, err := owner.doForGeneration(context.Background(), 50, func(*headlessjs.Runtime) (any, error) {
			close(activeStarted)
			<-releaseActive
			return nil, nil
		})
		activeResult <- err
	}()
	select {
	case <-activeStarted:
	case <-time.After(time.Second):
		t.Fatal("active owner request did not start")
	}

	discarded := make(chan string, 3)
	makeCompletion := func(kind string, panicDiscard bool) pageRuntimeHostCompletion {
		return pageRuntimeHostCompletion{
			generation: 50,
			kind:       kind,
			apply:      func(*headlessjs.Runtime, any, error) {},
			discard: func(error) {
				discarded <- kind
				if panicDiscard {
					panic("discard callback panic during parent cancellation")
				}
			},
		}
	}
	for _, item := range []struct {
		kind        string
		panicOnCall bool
	}{
		{kind: "panic-first", panicOnCall: true},
		{kind: "after-panic"},
		{kind: "last"},
	} {
		if err := owner.enqueueNextHostCompletion(makeCompletion(item.kind, item.panicOnCall)); err != nil {
			t.Fatalf("enqueue %s completion: %v", item.kind, err)
		}
	}

	cancelParent()
	select {
	case <-parent.Done():
	case <-time.After(time.Second):
		t.Fatal("parent context cancellation was not observable")
	}
	release()

	select {
	case err := <-activeResult:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("active request error = %v, want context.Canceled", err)
		}
	case <-time.After(time.Second):
		t.Fatal("active request did not finish after parent cancellation")
	}
	select {
	case <-owner.done:
	case <-time.After(time.Second):
		t.Fatal("owner did not finish draining after discard callback panic")
	}

	for _, want := range []string{"panic-first", "after-panic", "last"} {
		select {
		case got := <-discarded:
			if got != want {
				t.Fatalf("discard callback order = %q, want %q", got, want)
			}
		case <-time.After(time.Second):
			t.Fatalf("discard callback %q was skipped after earlier panic", want)
		}
	}
	if got := len(discarded); got != 0 {
		t.Fatalf("unexpected extra discard callbacks: %d", got)
	}
}

func TestPageRuntimeOwnerParentCancellationDiscardsInFlightAndQueuedCompletions(t *testing.T) {
	parent, cancelParent := context.WithCancel(context.Background())
	defer cancelParent()

	var applyCalls atomic.Int32
	var discardCalls atomic.Int32
	var wakeCalls atomic.Int32
	type discardResult struct {
		kind string
		err  error
	}
	discarded := make(chan discardResult, 3)
	owner, err := newPageRuntimeOwnerForGeneration(parent, 49, nil, func(*headlessjs.Runtime) {
		wakeCalls.Add(1)
	})
	if err != nil {
		t.Fatalf("create Runtime owner: %v", err)
	}

	applyStarted := make(chan struct{})
	releaseApply := make(chan struct{})
	var releaseOnce sync.Once
	release := func() { releaseOnce.Do(func() { close(releaseApply) }) }
	defer release()

	completion := func(kind string, apply func()) pageRuntimeHostCompletion {
		return pageRuntimeHostCompletion{
			generation: 49,
			kind:       kind,
			apply: func(*headlessjs.Runtime, any, error) {
				applyCalls.Add(1)
				if apply != nil {
					apply()
				}
			},
			discard: func(err error) {
				discardCalls.Add(1)
				discarded <- discardResult{kind: kind, err: err}
			},
		}
	}
	if err := owner.enqueueNextHostCompletion(completion("in-flight", func() {
		close(applyStarted)
		<-releaseApply
		panic("in-flight completion panic after parent cancellation")
	})); err != nil {
		t.Fatalf("enqueue in-flight completion: %v", err)
	}
	select {
	case <-applyStarted:
	case <-time.After(time.Second):
		t.Fatal("in-flight completion did not start")
	}

	for _, kind := range []string{"queued-a", "queued-b"} {
		if err := owner.enqueueNextHostCompletion(completion(kind, nil)); err != nil {
			t.Fatalf("enqueue %s completion: %v", kind, err)
		}
	}

	cancelParent()
	select {
	case <-parent.Done():
	case <-time.After(time.Second):
		t.Fatal("parent context cancellation was not observable")
	}
	release()

	select {
	case <-owner.done:
	case <-time.After(time.Second):
		t.Fatal("owner did not finish after parent cancellation")
	}

	seen := make(map[string]int, 3)
	for i := 0; i < 3; i++ {
		select {
		case result := <-discarded:
			seen[result.kind]++
			switch result.kind {
			case "in-flight":
				if result.err == nil || !strings.Contains(result.err.Error(), "in-flight completion panic after parent cancellation") {
					t.Errorf("in-flight discard error = %v, want contained panic", result.err)
				}
			case "queued-a", "queued-b":
				if !errors.Is(result.err, errPageRuntimeOwnerClosed) {
					t.Errorf("%s discard error = %v, want owner-closed", result.kind, result.err)
				}
			default:
				t.Errorf("unexpected discarded completion %q", result.kind)
			}
		case <-time.After(time.Second):
			t.Fatalf("received %d/3 discard callbacks", i)
		}
	}
	for _, kind := range []string{"in-flight", "queued-a", "queued-b"} {
		if seen[kind] != 1 {
			t.Errorf("%s discard count = %d, want exactly 1", kind, seen[kind])
		}
	}
	if got := applyCalls.Load(); got != 1 {
		t.Errorf("completion apply count = %d, want only the in-flight callback", got)
	}
	if got := discardCalls.Load(); got != 3 {
		t.Errorf("completion discard count = %d, want 3", got)
	}
	if got := wakeCalls.Load(); got != 0 {
		t.Errorf("post-cancellation wake count = %d, want 0", got)
	}
}

func TestPageRuntimeOwnerCloseDuringPanickingCompletionDiscardsOnce(t *testing.T) {
	var applied atomic.Int32
	var discarded atomic.Int32
	var wakeCalls atomic.Int32
	discardResult := make(chan error, 1)
	owner, err := newPageRuntimeOwnerForGeneration(context.Background(), 47, nil, func(*headlessjs.Runtime) {
		wakeCalls.Add(1)
	})
	if err != nil {
		t.Fatalf("create Runtime owner: %v", err)
	}

	applyStarted := make(chan struct{})
	releaseApply := make(chan struct{})
	var releaseOnce sync.Once
	release := func() { releaseOnce.Do(func() { close(releaseApply) }) }
	defer release()

	if err := owner.enqueueNextHostCompletion(pageRuntimeHostCompletion{
		generation: 47,
		kind:       "in-flight-panic-close",
		apply: func(*headlessjs.Runtime, any, error) {
			applied.Add(1)
			close(applyStarted)
			<-releaseApply
			panic("in-flight completion panic during close")
		},
		discard: func(err error) {
			discarded.Add(1)
			discardResult <- err
		},
	}); err != nil {
		t.Fatalf("enqueue completion: %v", err)
	}

	select {
	case <-applyStarted:
	case <-time.After(time.Second):
		t.Fatal("completion apply callback did not start")
	}

	closeDone := make(chan struct{})
	go func() {
		owner.close()
		close(closeDone)
	}()
	select {
	case <-owner.stop:
	case <-time.After(time.Second):
		t.Fatal("owner close did not signal stop during apply callback")
	}

	release()
	select {
	case err := <-discardResult:
		if err == nil || !strings.Contains(err.Error(), "in-flight completion panic during close") {
			t.Fatalf("discard error = %v, want contained in-flight callback panic", err)
		}
	case <-time.After(time.Second):
		t.Fatal("in-flight callback panic was not reported to discard callback")
	}
	select {
	case <-closeDone:
	case <-time.After(time.Second):
		t.Fatal("owner close did not finish after panicking apply callback")
	}

	if got := applied.Load(); got != 1 {
		t.Fatalf("in-flight apply count = %d, want 1", got)
	}
	if got := discarded.Load(); got != 1 {
		t.Fatalf("in-flight discard count = %d, want exactly 1", got)
	}
	if got := wakeCalls.Load(); got != 0 {
		t.Fatalf("post-apply wake checkpoint count = %d, want 0 after shutdown", got)
	}
}

func TestPageRuntimeOwnerCloseDuringCompletionCallbackFinishesInFlightApply(t *testing.T) {
	var applied atomic.Int32
	var discarded atomic.Int32
	var wakeCalls atomic.Int32
	var cleanupCalls atomic.Int32
	owner, err := newPageRuntimeOwnerForGeneration(
		context.Background(),
		46,
		nil,
		func(*headlessjs.Runtime) { wakeCalls.Add(1) },
		func(*headlessjs.Runtime) { cleanupCalls.Add(1) },
	)
	if err != nil {
		t.Fatalf("create Runtime owner: %v", err)
	}

	applyStarted := make(chan struct{})
	releaseApply := make(chan struct{})
	var releaseOnce sync.Once
	release := func() { releaseOnce.Do(func() { close(releaseApply) }) }
	defer release()

	if err := owner.enqueueNextHostCompletion(pageRuntimeHostCompletion{
		generation: 46,
		kind:       "in-flight-close-boundary",
		apply: func(*headlessjs.Runtime, any, error) {
			applied.Add(1)
			close(applyStarted)
			<-releaseApply
		},
		discard: func(error) {
			discarded.Add(1)
		},
	}); err != nil {
		t.Fatalf("enqueue completion: %v", err)
	}

	select {
	case <-applyStarted:
	case <-time.After(time.Second):
		t.Fatal("completion apply callback did not start")
	}

	closeDone := make(chan struct{}, 2)
	for i := 0; i < 2; i++ {
		go func() {
			owner.close()
			closeDone <- struct{}{}
		}()
	}
	select {
	case <-owner.stop:
	case <-time.After(time.Second):
		t.Fatal("owner close did not signal stop during apply callback")
	}
	if got := cleanupCalls.Load(); got != 0 {
		t.Fatalf("cleanup calls before in-flight apply returned = %d, want 0", got)
	}

	// Close cannot preempt arbitrary host Go code. Every concurrent Close
	// caller must wait until the apply callback returns and cleanup completes.
	release()
	for i := 0; i < 2; i++ {
		select {
		case <-closeDone:
		case <-time.After(time.Second):
			t.Fatalf("owner close caller %d did not finish after in-flight apply returned", i+1)
		}
	}

	if got := applied.Load(); got != 1 {
		t.Fatalf("in-flight apply count = %d, want 1", got)
	}
	if got := discarded.Load(); got != 0 {
		t.Fatalf("in-flight discard count = %d, want 0", got)
	}
	if got := wakeCalls.Load(); got != 0 {
		t.Fatalf("post-apply wake checkpoint count = %d, want 0 after shutdown", got)
	}
	if got := cleanupCalls.Load(); got != 1 {
		t.Fatalf("cleanup calls = %d, want exactly once after both Close calls return", got)
	}
}

func TestPageRuntimeOwnerCompletionDeduplicatesAndRejectsExpiredIDs(t *testing.T) {
	owner, err := newPageRuntimeOwnerForGeneration(context.Background(), 17, nil)
	if err != nil {
		t.Fatalf("create Runtime owner: %v", err)
	}
	defer owner.close()

	activeStarted := make(chan struct{})
	releaseActive := make(chan struct{})
	var releaseOnce sync.Once
	release := func() { releaseOnce.Do(func() { close(releaseActive) }) }
	defer release()

	activeResult := make(chan error, 1)
	go func() {
		_, err := owner.doForGeneration(context.Background(), 17, func(*headlessjs.Runtime) (any, error) {
			close(activeStarted)
			<-releaseActive
			return nil, nil
		})
		activeResult <- err
	}()
	select {
	case <-activeStarted:
	case <-time.After(time.Second):
		t.Fatal("active owner request did not start")
	}

	type appliedCompletion struct {
		id uint64
	}
	applied := make(chan appliedCompletion, 8)
	discarded := make(chan error, 8)
	enqueue := func(id uint64) {
		t.Helper()
		err := owner.enqueueHostCompletion(pageRuntimeHostCompletion{
			generation: 17,
			id:         id,
			kind:       "dedup-test",
			apply: func(_ *headlessjs.Runtime, data any, _ error) {
				applied <- appliedCompletion{id: data.(uint64)}
			},
			data: id,
			discard: func(err error) {
				discarded <- err
			},
		})
		if err != nil {
			t.Fatalf("enqueue completion id %d: %v", id, err)
		}
	}

	// The second ID is out of order but still inside the 256-ID window.
	// ID 45 is exactly 255 behind 300 and remains valid; ID 44 is exactly
	// 256 behind and must be rejected. Also cover an older ID and a duplicate.
	enqueue(300)
	enqueue(299)
	enqueue(45)
	enqueue(44)
	enqueue(1)
	enqueue(300)

	release()
	select {
	case err := <-activeResult:
		if err != nil {
			t.Fatalf("active request returned error: %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("active request did not finish after release")
	}

	for _, wantID := range []uint64{300, 299, 45} {
		select {
		case got := <-applied:
			if got.id != wantID {
				t.Fatalf("applied completion id = %d, want %d", got.id, wantID)
			}
		case <-time.After(time.Second):
			t.Fatalf("completion id %d was not applied", wantID)
		}
	}
	for i := 0; i < 3; i++ {
		select {
		case err := <-discarded:
			if !errors.Is(err, errPageRuntimeOwnerInvalidCompletion) {
				t.Fatalf("discard error = %v, want %v", err, errPageRuntimeOwnerInvalidCompletion)
			}
		case <-time.After(time.Second):
			t.Fatalf("received only %d/3 invalid completion discards", i)
		}
	}
	select {
	case got := <-applied:
		t.Fatalf("unexpected extra applied completion id %d", got.id)
	default:
	}
}


// TestPageRuntimeOwnerConcurrentCompletionIDAllocationAndSequenceExhaustion
// verifies concurrent producers allocate a unique ID for each accepted
// completion and that sequence exhaustion rejects publication without wrap.
func TestPageRuntimeOwnerConcurrentCompletionIDAllocationAndSequenceExhaustion(t *testing.T) {
	owner, err := newPageRuntimeOwnerForGeneration(context.Background(), 19, nil)
	if err != nil {
		t.Fatalf("create Runtime owner: %v", err)
	}
	defer owner.close()

	activeStarted := make(chan struct{})
	releaseActive := make(chan struct{})
	var releaseOnce sync.Once
	release := func() { releaseOnce.Do(func() { close(releaseActive) }) }
	defer release()

	activeResult := make(chan error, 1)
	go func() {
		_, err := owner.doForGeneration(context.Background(), 19, func(*headlessjs.Runtime) (any, error) {
			close(activeStarted)
			<-releaseActive
			return nil, nil
		})
		activeResult <- err
	}()
	select {
	case <-activeStarted:
	case <-time.After(time.Second):
		t.Fatal("active owner request did not start")
	}

	const producerCount = 64
	var producers sync.WaitGroup
	var accepted atomic.Int32
	var producerErrors atomic.Int32
	for i := 0; i < producerCount; i++ {
		i := i
		producers.Add(1)
		go func() {
			defer producers.Done()
			err := owner.enqueueNextHostCompletion(pageRuntimeHostCompletion{
				generation: 19,
				kind:       "concurrent-id",
				data:       i,
				apply:      func(*headlessjs.Runtime, any, error) {},
			})
			if err != nil {
				producerErrors.Add(1)
				return
			}
			accepted.Add(1)
		}()
	}
	producers.Wait()
	if got := accepted.Load(); got != producerCount {
		t.Fatalf("accepted concurrent completions = %d, want %d (errors=%d)", got, producerCount, producerErrors.Load())
	}
	if got := producerErrors.Load(); got != 0 {
		t.Fatalf("concurrent completion enqueue errors = %d, want 0", got)
	}
	if got := owner.completionSequence.Load(); got != producerCount {
		t.Fatalf("completion sequence after concurrent enqueue = %d, want %d", got, producerCount)
	}

	// IDs must be assigned in the same critical section as publication:
	// queue order and ID order therefore form one monotonic sequence even
	// when producers race before acquiring completionMu.
	seenPayloads := make(map[int]struct{}, producerCount)
	for wantID := uint64(1); wantID <= producerCount; wantID++ {
		completion := <-owner.completions
		if completion.id != wantID {
			t.Fatalf("queued completion %d has ID %d, want %d", wantID, completion.id, wantID)
		}
		payload, ok := completion.data.(int)
		if !ok {
			t.Fatalf("queued completion %d payload type = %T, want int", wantID, completion.data)
		}
		if payload < 0 || payload >= producerCount {
			t.Fatalf("producer payload %d is outside [0, %d)", payload, producerCount)
		}
		if _, duplicate := seenPayloads[payload]; duplicate {
			t.Fatalf("producer payload %d was published more than once", payload)
		}
		seenPayloads[payload] = struct{}{}
	}
	if len(seenPayloads) != producerCount {
		t.Fatalf("distinct producer payloads = %d, want %d", len(seenPayloads), producerCount)
	}

	// The sequence must never wrap to zero or reuse an earlier identifier.
	owner.completionSequence.Store(^uint64(0))
	err = owner.enqueueNextHostCompletion(pageRuntimeHostCompletion{
		generation: 19,
		kind:       "sequence-exhaustion",
		apply:      func(*headlessjs.Runtime, any, error) {},
	})
	if !errors.Is(err, errPageRuntimeOwnerCompletionSequenceExhausted) {
		t.Fatalf("enqueue at exhausted sequence error = %v, want %v", err, errPageRuntimeOwnerCompletionSequenceExhausted)
	}
	if got := owner.completionSequence.Load(); got != ^uint64(0) {
		t.Fatalf("completion sequence wrapped or changed: got %d, want max uint64", got)
	}

	release()
	select {
	case err := <-activeResult:
		if err != nil {
			t.Fatalf("active request returned error: %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("active request did not finish after release")
	}
}


// TestPageRuntimeOwnerFullQueueDoesNotConsumeCompletionID verifies that
// failed auto-ID publications leave the sequence unchanged and the next
// accepted completion receives the immediately following identifier.
func TestPageRuntimeOwnerExplicitCompletionIDsAdvanceGeneratedSequence(t *testing.T) {
	owner, err := newPageRuntimeOwnerForGeneration(context.Background(), 37, nil)
	if err != nil {
		t.Fatalf("create Runtime owner: %v", err)
	}
	defer owner.close()

	activeStarted := make(chan struct{})
	releaseActive := make(chan struct{})
	var releaseOnce sync.Once
	release := func() { releaseOnce.Do(func() { close(releaseActive) }) }
	defer release()

	activeResult := make(chan error, 1)
	go func() {
		_, err := owner.doForGeneration(context.Background(), 37, func(*headlessjs.Runtime) (any, error) {
			close(activeStarted)
			<-releaseActive
			return nil, nil
		})
		activeResult <- err
	}()
	select {
	case <-activeStarted:
	case <-time.After(time.Second):
		t.Fatal("active owner request did not start")
	}

	for _, id := range []uint64{7, 5} {
		if err := owner.enqueueHostCompletion(pageRuntimeHostCompletion{
			generation: 37,
			id:         id,
			kind:       "explicit-id",
			apply:      func(*headlessjs.Runtime, any, error) {},
		}); err != nil {
			t.Fatalf("enqueue explicit completion %d: %v", id, err)
		}
	}
	if got := owner.completionSequence.Load(); got != 7 {
		t.Fatalf("high-water sequence after explicit IDs = %d, want 7", got)
	}

	if err := owner.enqueueNextHostCompletion(pageRuntimeHostCompletion{
		generation: 37,
		kind:       "generated-id",
		apply:      func(*headlessjs.Runtime, any, error) {},
	}); err != nil {
		t.Fatalf("enqueue generated completion after explicit IDs: %v", err)
	}
	if got := owner.completionSequence.Load(); got != 8 {
		t.Fatalf("sequence after generated completion = %d, want 8", got)
	}

	ids := make([]uint64, 0, 3)
	for i := 0; i < 3; i++ {
		completion := <-owner.completions
		ids = append(ids, completion.id)
	}
	want := []uint64{7, 5, 8}
	for i := range want {
		if ids[i] != want[i] {
			t.Fatalf("queued completion IDs = %v, want %v", ids, want)
		}
	}

	// An explicitly published maximum ID exhausts the shared sequence too;
	// the automatic path must reject rather than wrap and reuse ID zero.
	if err := owner.enqueueHostCompletion(pageRuntimeHostCompletion{
		generation: 37,
		id:         ^uint64(0),
		kind:       "explicit-maximum-id",
		apply:      func(*headlessjs.Runtime, any, error) {},
	}); err != nil {
		t.Fatalf("enqueue explicit maximum completion ID: %v", err)
	}
	if got := owner.completionSequence.Load(); got != ^uint64(0) {
		t.Fatalf("sequence after explicit maximum ID = %d, want max uint64", got)
	}
	if err := owner.enqueueNextHostCompletion(pageRuntimeHostCompletion{
		generation: 37,
		kind:       "generated-after-maximum",
		apply:      func(*headlessjs.Runtime, any, error) {},
	}); !errors.Is(err, errPageRuntimeOwnerCompletionSequenceExhausted) {
		t.Fatalf("generated enqueue after explicit maximum ID error = %v, want %v", err, errPageRuntimeOwnerCompletionSequenceExhausted)
	}

	release()
	select {
	case err := <-activeResult:
		if err != nil {
			t.Fatalf("active request returned error: %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("active request did not finish after release")
	}
}

func TestPageRuntimeOwnerFullQueueDoesNotConsumeCompletionID(t *testing.T) {
	owner, err := newPageRuntimeOwnerForGeneration(context.Background(), 31, nil)
	if err != nil {
		t.Fatalf("create Runtime owner: %v", err)
	}
	defer owner.close()

	activeStarted := make(chan struct{})
	releaseActive := make(chan struct{})
	var releaseOnce sync.Once
	release := func() { releaseOnce.Do(func() { close(releaseActive) }) }
	defer release()

	activeResult := make(chan error, 1)
	go func() {
		_, err := owner.doForGeneration(context.Background(), 31, func(*headlessjs.Runtime) (any, error) {
			close(activeStarted)
			<-releaseActive
			return nil, nil
		})
		activeResult <- err
	}()
	select {
	case <-activeStarted:
	case <-time.After(time.Second):
		t.Fatal("active owner request did not start")
	}

	for i := 0; i < cap(owner.completions); i++ {
		if err := owner.enqueueNextHostCompletion(pageRuntimeHostCompletion{
			generation: 31,
			kind:       "queue-capacity",
			apply:      func(*headlessjs.Runtime, any, error) {},
		}); err != nil {
			t.Fatalf("enqueue completion %d: %v", i+1, err)
		}
	}
	if got := owner.completionSequence.Load(); got != uint64(cap(owner.completions)) {
		t.Fatalf("sequence after filling queue = %d, want %d", got, cap(owner.completions))
	}
	err = owner.enqueueNextHostCompletion(pageRuntimeHostCompletion{
		generation: 31,
		kind:       "queue-overflow",
		apply:      func(*headlessjs.Runtime, any, error) {},
	})
	if !errors.Is(err, errPageRuntimeOwnerCompletionQueueFull) {
		t.Fatalf("overflow enqueue error = %v, want %v", err, errPageRuntimeOwnerCompletionQueueFull)
	}
	if got := owner.completionSequence.Load(); got != uint64(cap(owner.completions)) {
		t.Fatalf("failed enqueue consumed completion ID: sequence = %d, want %d", got, cap(owner.completions))
	}

	release()
	select {
	case err := <-activeResult:
		if err != nil {
			t.Fatalf("active request returned error: %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("active request did not finish after release")
	}
	deadline := time.After(2 * time.Second)
	for len(owner.completions) != 0 {
		select {
		case <-deadline:
			t.Fatal("owner did not drain the completion queue")
		default:
			time.Sleep(time.Millisecond)
		}
	}
	if err := owner.enqueueNextHostCompletion(pageRuntimeHostCompletion{
		generation: 31,
		kind:       "after-drain",
		apply:      func(*headlessjs.Runtime, any, error) {},
	}); err != nil {
		t.Fatalf("enqueue after queue drain: %v", err)
	}
	if got := owner.completionSequence.Load(); got != uint64(cap(owner.completions))+1 {
		t.Fatalf("sequence after accepted retry = %d, want %d", got, cap(owner.completions)+1)
	}
}

// TestPageRuntimeOwnerContainsCallbackPanics verifies completion, wake, and
// request callback panics are contained without killing or stranding the owner.
func TestPageRuntimeOwnerContainsCallbackPanics(t *testing.T) {
	wakeCalled := make(chan struct{}, 1)
	owner, err := newPageRuntimeOwnerForGeneration(context.Background(), 37, nil, func(*headlessjs.Runtime) {
		wakeCalled <- struct{}{}
		panic("wake callback failure")
	})
	if err != nil {
		t.Fatalf("create Runtime owner: %v", err)
	}
	defer owner.close()

	owner.notify()
	select {
	case <-wakeCalled:
	case <-time.After(time.Second):
		t.Fatal("panicking wake callback was not invoked")
	}
	if _, err := owner.doForGeneration(context.Background(), 37, func(*headlessjs.Runtime) (any, error) {
		panic("request callback failure")
	}); err == nil || !strings.Contains(err.Error(), "request callback failure") {
		t.Fatalf("request panic error = %v, want contained panic error", err)
	}

	discarded := make(chan error, 1)
	if err := owner.enqueueNextHostCompletion(pageRuntimeHostCompletion{
		generation: 37,
		kind:       "panic-regression",
		apply:      func(*headlessjs.Runtime, any, error) { panic("completion callback failure") },
		discard:    func(err error) { discarded <- err },
	}); err != nil {
		t.Fatalf("enqueue panicking completion: %v", err)
	}
	select {
	case err := <-discarded:
		if err == nil || !strings.Contains(err.Error(), "completion callback failure") {
			t.Fatalf("completion discard error = %v, want contained panic error", err)
		}
	case <-time.After(time.Second):
		t.Fatal("panicking completion was not discarded")
	}

	value, err := owner.doForGeneration(context.Background(), 37, func(*headlessjs.Runtime) (any, error) {
		return "owner-alive", nil
	})
	if err != nil || value != "owner-alive" {
		t.Fatalf("request after callback panics = (%v, %v), want (owner-alive, nil)", value, err)
	}
}

// TestPageRuntimeOwnerContainsInitializationAndShutdownCallbackPanics verifies
// initialization, cleanup, and pending-completion discard panics cannot strand
// construction or shutdown.
func TestPageRuntimeOwnerContainsInitializationAndShutdownCallbackPanics(t *testing.T) {
	cleanupCalled := make(chan struct{}, 1)
	_, err := newPageRuntimeOwnerForGeneration(
		context.Background(),
		41,
		func(*headlessjs.Runtime) error { panic("initialization callback failure") },
		func(*headlessjs.Runtime) {}, // Wake handler occupies the first optional slot.
		func(*headlessjs.Runtime) { cleanupCalled <- struct{}{}; panic("cleanup callback failure") },
	)
	if err == nil || !strings.Contains(err.Error(), "initialization callback failure") {
		t.Fatalf("initialization panic error = %v, want contained initialization panic", err)
	}
	select {
	case <-cleanupCalled:
	case <-time.After(time.Second):
		t.Fatal("cleanup callback was not invoked after initialization panic")
	}

	owner, err := newPageRuntimeOwnerForGeneration(context.Background(), 42, nil)
	if err != nil {
		t.Fatalf("create Runtime owner: %v", err)
	}
	started := make(chan struct{})
	release := make(chan struct{})
	requestResult := make(chan error, 1)
	go func() {
		_, err := owner.doForGeneration(context.Background(), 42, func(*headlessjs.Runtime) (any, error) {
			close(started)
			<-release
			return nil, nil
		})
		requestResult <- err
	}()
	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("blocking request did not start")
	}

	discardCalled := make(chan string, 2)
	if err := owner.enqueueNextHostCompletion(pageRuntimeHostCompletion{
		generation: 42,
		kind:       "shutdown-discard-panic",
		apply:      func(*headlessjs.Runtime, any, error) {},
		discard:    func(error) { discardCalled <- "panicking"; panic("discard callback failure") },
	}); err != nil {
		t.Fatalf("enqueue panicking pending completion: %v", err)
	}
	if err := owner.enqueueNextHostCompletion(pageRuntimeHostCompletion{
		generation: 42,
		kind:       "shutdown-discard-after-panic",
		apply:      func(*headlessjs.Runtime, any, error) {},
		discard:    func(error) { discardCalled <- "after-panic" },
	}); err != nil {
		t.Fatalf("enqueue pending completion after panicking callback: %v", err)
	}
	closed := make(chan struct{})
	go func() { owner.close(); close(closed) }()
	// Wait until shutdown is observable before allowing the active request to
	// finish. Otherwise the owner may legitimately dequeue and apply the
	// completion before close() has signaled stop, making this test racy.
	select {
	case <-owner.stop:
	case <-time.After(time.Second):
		t.Fatal("owner shutdown was not signaled")
	}
	close(release)
	select {
	case <-requestResult:
	case <-time.After(time.Second):
		t.Fatal("active request did not finish during shutdown")
	}
	select {
	case <-closed:
	case <-time.After(time.Second):
		t.Fatal("owner close was stranded by discard callback panic")
	}
	for _, want := range []string{"panicking", "after-panic"} {
		select {
		case got := <-discardCalled:
			if got != want {
				t.Fatalf("discard callback order = %q, want %q", got, want)
			}
		case <-time.After(time.Second):
			t.Fatalf("pending completion discard callback %q was not invoked", want)
		}
	}
}


// TestPageRuntimeOwnerParentCancellationDrainsPendingCompletions verifies
// parent-context cancellation follows the same queue-drain path as explicit
// owner shutdown, even when an active host callback must finish first.
func TestPageRuntimeOwnerParentCancellationDrainsPendingCompletions(t *testing.T) {
	ownerCtx, cancelOwner := context.WithCancel(context.Background())
	defer cancelOwner()
	owner, err := newPageRuntimeOwnerForGeneration(ownerCtx, 44, nil)
	if err != nil {
		t.Fatalf("create Runtime owner: %v", err)
	}

	activeStarted := make(chan struct{})
	releaseActive := make(chan struct{})
	var releaseOnce sync.Once
	release := func() { releaseOnce.Do(func() { close(releaseActive) }) }
	defer release()

	activeResult := make(chan error, 1)
	go func() {
		_, err := owner.doForGeneration(context.Background(), 44, func(*headlessjs.Runtime) (any, error) {
			close(activeStarted)
			<-releaseActive
			return nil, nil
		})
		activeResult <- err
	}()
	select {
	case <-activeStarted:
	case <-time.After(time.Second):
		t.Fatal("active owner request did not start")
	}

	var applyCalls atomic.Int32
	var discardCalls atomic.Int32
	discardResult := make(chan error, 1)
	if err := owner.enqueueNextHostCompletion(pageRuntimeHostCompletion{
		generation: 44,
		kind:       "parent-cancellation-drain",
		apply: func(*headlessjs.Runtime, any, error) {
			applyCalls.Add(1)
		},
		discard: func(err error) {
			discardCalls.Add(1)
			discardResult <- err
		},
	}); err != nil {
		t.Fatalf("enqueue pending completion: %v", err)
	}

	cancelOwner()
	release()
	select {
	case err := <-activeResult:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("active request error = %v, want context.Canceled", err)
		}
	case <-time.After(time.Second):
		t.Fatal("active request did not finish after parent cancellation")
	}

	closed := make(chan struct{})
	go func() { owner.close(); close(closed) }()
	select {
	case <-closed:
	case <-time.After(time.Second):
		t.Fatal("owner close did not finish after parent cancellation")
	}
	select {
	case err := <-discardResult:
		if !errors.Is(err, errPageRuntimeOwnerClosed) {
			t.Fatalf("discard error = %v, want owner-closed error", err)
		}
	case <-time.After(time.Second):
		t.Fatal("pending completion was not discarded after parent cancellation")
	}
	if got := applyCalls.Load(); got != 0 {
		t.Fatalf("completion apply calls = %d, want 0 after cancellation", got)
	}
	if got := discardCalls.Load(); got != 1 {
		t.Fatalf("completion discard calls = %d, want exactly 1", got)
	}
}

// TestPageRuntimeOwnerRemainsExecutingThroughCompletionWake verifies the
// Runtime stays marked busy while completion-triggered JavaScript jobs run.
func TestPageRuntimeOwnerRemainsExecutingThroughCompletionWake(t *testing.T) {
	const generation = uint64(101)
	jobExecuting := make(chan bool, 1)
	var owner *pageRuntimeOwner
	var err error
	owner, err = newPageRuntimeOwnerForGeneration(
		context.Background(),
		generation,
		nil,
		func(runtime *headlessjs.Runtime) {
			runtime.RunJobs()
		},
	)
	if err != nil {
		t.Fatalf("create Runtime owner: %v", err)
	}
	defer owner.close()

	if err := owner.enqueueNextHostCompletion(pageRuntimeHostCompletion{
		generation: generation,
		kind:       "verify-executing-through-wake",
		apply: func(runtime *headlessjs.Runtime, _ any, _ error) {
			runtime.EnqueueJob(func() {
				jobExecuting <- owner.executing.Load()
			})
		},
	}); err != nil {
		t.Fatalf("enqueue completion: %v", err)
	}
	select {
	case executing := <-jobExecuting:
		if !executing {
			t.Fatal("Runtime owner reported idle while executing a completion-triggered JavaScript job")
		}
	case <-time.After(time.Second):
		t.Fatal("completion-triggered JavaScript job did not run")
	}
}

func TestPageRuntimeOwnerWakeNotificationsCoalesceWhileBusy(t *testing.T) {
	wakeHandled := make(chan struct{}, 4)
	var wakeCount atomic.Int32
	owner, err := newPageRuntimeOwnerForGeneration(context.Background(), 23, nil, func(*headlessjs.Runtime) {
		wakeCount.Add(1)
		wakeHandled <- struct{}{}
	})
	if err != nil {
		t.Fatalf("create Runtime owner: %v", err)
	}
	defer owner.close()

	activeStarted := make(chan struct{})
	releaseActive := make(chan struct{})
	var releaseOnce sync.Once
	release := func() { releaseOnce.Do(func() { close(releaseActive) }) }
	defer release()

	activeResult := make(chan error, 1)
	go func() {
		_, err := owner.doForGeneration(context.Background(), 23, func(*headlessjs.Runtime) (any, error) {
			close(activeStarted)
			<-releaseActive
			return nil, nil
		})
		activeResult <- err
	}()
	select {
	case <-activeStarted:
	case <-time.After(time.Second):
		t.Fatal("active owner request did not start")
	}

	// While the owner is executing user work, repeated host/job notifications
	// must collapse into the single buffered wake token rather than blocking.
	for i := 0; i < 1000; i++ {
		owner.notify()
	}
	if got := len(owner.wake); got != 1 {
		t.Fatalf("buffered wake notifications = %d, want exactly 1 coalesced token", got)
	}

	release()
	select {
	case err := <-activeResult:
		if err != nil {
			t.Fatalf("active request returned error: %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("active request did not finish after release")
	}
	select {
	case <-wakeHandled:
	case <-time.After(time.Second):
		t.Fatal("coalesced wake notification was not handled")
	}
	if got := wakeCount.Load(); got != 1 {
		t.Fatalf("wake handler calls = %d, want exactly 1 for coalesced notifications", got)
	}

	// Notifications racing with shutdown are harmless and remain non-blocking.
	owner.close()
	for i := 0; i < 1000; i++ {
		owner.notify()
	}
}


func TestPageRuntimeOwnerServicesReadyCompletionWakeAndRequestEvents(t *testing.T) {
	const completionCount = 64
	var applied atomic.Int32
	var wakeCalls atomic.Int32
	owner, err := newPageRuntimeOwnerForGeneration(context.Background(), 29, nil, func(*headlessjs.Runtime) {
		wakeCalls.Add(1)
	})
	if err != nil {
		t.Fatalf("create Runtime owner: %v", err)
	}
	defer owner.close()

	activeStarted := make(chan struct{})
	releaseActive := make(chan struct{})
	var releaseOnce sync.Once
	release := func() { releaseOnce.Do(func() { close(releaseActive) }) }
	defer release()

	activeResult := make(chan error, 1)
	go func() {
		_, err := owner.doForGeneration(context.Background(), 29, func(*headlessjs.Runtime) (any, error) {
			close(activeStarted)
			<-releaseActive
			return nil, nil
		})
		activeResult <- err
	}()
	select {
	case <-activeStarted:
	case <-time.After(time.Second):
		t.Fatal("active owner request did not start")
	}

	// Make all three event classes ready before allowing the owner loop to
	// select again: queued completions, one coalesced wake, and a waiting request.
	for id := uint64(1); id <= completionCount; id++ {
		if err := owner.enqueueHostCompletion(pageRuntimeHostCompletion{
			generation: 29,
			id:         id,
			kind:       "fairness",
			apply: func(*headlessjs.Runtime, any, error) {
				applied.Add(1)
			},
		}); err != nil {
			t.Fatalf("enqueue completion %d: %v", id, err)
		}
	}
	owner.notify()

	requestStarted := make(chan struct{})
	requestAttempting := make(chan struct{})
	requestResult := make(chan error, 1)
	go func() {
			close(requestAttempting)
		_, err := owner.doForGeneration(context.Background(), 29, func(*headlessjs.Runtime) (any, error) {
			close(requestStarted)
			return nil, nil
		})
		requestResult <- err
	}()

	select {
	case <-requestAttempting:
	case <-time.After(time.Second):
		t.Fatal("competing request goroutine did not start")
	}
	release()
	select {
	case err := <-activeResult:
		if err != nil {
			t.Fatalf("active request returned error: %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("active request did not finish")
	}

	deadline := time.NewTimer(2 * time.Second)
	defer deadline.Stop()
	requestDone := false
waitForProgress:
	for !requestDone || wakeCalls.Load() < completionCount+1 || applied.Load() != completionCount {
		select {
		case err := <-requestResult:
			if err != nil {
				t.Fatalf("competing request returned error: %v", err)
			}
			requestDone = true
		case <-deadline.C:
			// The final callback may complete at the same instant the timer
			// becomes ready. Recheck the predicate before reporting a timeout;
			// select is allowed to choose either ready case.
			if requestDone && wakeCalls.Load() >= completionCount+1 && applied.Load() == completionCount {
				break waitForProgress
			}
			t.Fatalf("owner did not service all ready event classes: request=%v wake-calls=%d/%d completions=%d/%d", requestDone, wakeCalls.Load(), completionCount+1, applied.Load(), completionCount)
		}
	}
	select {
	case <-requestStarted:
	default:
		t.Fatal("competing request callback was not executed")
	}
}

func TestPageRuntimeOwnerConcurrentCloseWaitsForCleanupHandler(t *testing.T) {
	cleanupStarted := make(chan struct{})
	releaseCleanup := make(chan struct{})
	var cleanupStartedOnce sync.Once
	var releaseCleanupOnce sync.Once
	markCleanupStarted := func() { cleanupStartedOnce.Do(func() { close(cleanupStarted) }) }
	releaseCleanupHandler := func() { releaseCleanupOnce.Do(func() { close(releaseCleanup) }) }
	defer releaseCleanupHandler()
	owner, err := newPageRuntimeOwnerForGeneration(
		context.Background(),
		1,
		nil,
		nil,
		func(*headlessjs.Runtime) {
			markCleanupStarted()
			<-releaseCleanup
		},
	)
	if err != nil {
		t.Fatalf("create Runtime owner: %v", err)
	}
	// Always release the deliberately blocked cleanup handler before waiting
	// for the owner, including when an assertion below fails early.
	defer func() {
		releaseCleanupHandler()
		owner.close()
	}()

	firstClose := make(chan struct{})
	go func() {
		owner.close()
		close(firstClose)
	}()
	select {
	case <-cleanupStarted:
	case <-time.After(time.Second):
		releaseCleanupHandler()
		t.Fatal("Runtime owner did not enter its cleanup handler")
	}

	secondClose := make(chan struct{})
	go func() {
		owner.close()
		close(secondClose)
	}()
	for name, done := range map[string]<-chan struct{}{
		"first close": firstClose,
		"second close": secondClose,
	} {
		select {
		case <-done:
			t.Fatalf("%s returned before the cleanup handler completed", name)
		case <-time.After(25 * time.Millisecond):
		}
	}

	releaseCleanupHandler()
	for name, done := range map[string]<-chan struct{}{
		"first close": firstClose,
		"second close": secondClose,
	} {
		select {
		case <-done:
		case <-time.After(time.Second):
			t.Fatalf("%s did not return after the cleanup handler completed", name)
		}
	}
	select {
	case <-owner.done:
	default:
		t.Fatal("Runtime owner done channel was not closed before Close returned")
	}
}

func TestPageConcurrentCloseWaitsForCleanup(t *testing.T) {
	var phaseMu sync.Mutex
	phase := "test setup"
	setPhase := func(value string) { phaseMu.Lock(); phase = value; phaseMu.Unlock() }
	getPhase := func() string { phaseMu.Lock(); defer phaseMu.Unlock(); return phase }
	watchdogDone := make(chan struct{})
	defer close(watchdogDone)
	go func() {
		timer := time.NewTimer(6 * time.Second)
		defer timer.Stop()
		select {
		case <-watchdogDone:
			return
		case <-timer.C:
			t.Errorf("concurrent Page.Close cleanup stalled during %v\n goroutines:\n%s", getPhase(), pageTestGoroutineDump())
		}
	}()

	setPhase("browser creation")
	browser, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		closed := make(chan struct{})
		go func() {
			_ = browser.Close()
			close(closed)
		}()
		select {
		case <-closed:
		case <-time.After(time.Second):
			t.Errorf("Browser.Close cleanup did not finish within 1s; goroutines:\n%s", pageTestGoroutineDump())
		}
	}()
	setPhase("page creation")
	page, err := browser.NewPage()
	if err != nil {
		t.Fatal(err)
	}

	// Install an idle owner so this test covers both Runtime shutdown and
	// the subsequent page-state cleanup blocked by jsMu.
	setPhase("Runtime owner initialization")
	owner, err := newPageRuntimeOwnerForGeneration(context.Background(), 1, nil)
	if err != nil {
		t.Fatalf("create Runtime owner: %v", err)
	}
	page.ownerMu.Lock()
	page.jsOwner = owner
	page.jsGeneration = 1
	page.ownerMu.Unlock()

	// Hold the page state lock so the first Close has marked the page closed
	// and stopped its Runtime owner, but cannot yet finish page-state cleanup.
	setPhase("acquiring page state lock")
	lockDeadline := time.Now().Add(time.Second)
	for !page.jsMu.TryLock() {
		if time.Now().After(lockDeadline) {
			t.Fatalf("could not acquire page state lock within 1s before starting Close; goroutines:\n%s", pageTestGoroutineDump())
		}
		time.Sleep(time.Millisecond)
	}
	var unlockStateOnce sync.Once
	unlockState := func() { unlockStateOnce.Do(page.jsMu.Unlock) }
	// Ensure deferred Browser.Close cannot wait forever if this test exits early.
	defer unlockState()
	setPhase("first Close begins; waiting for close state")
	firstClose := make(chan error, 1)
	go func() { firstClose <- page.Close() }()

	deadline := time.Now().Add(time.Second)
	for {
		if !page.navigation.mu.TryLock() {
			if time.Now().After(deadline) {
				unlockState()
				t.Fatalf("could not inspect page close state within 1s; navigation.mu remained locked; goroutines:\n%s", pageTestGoroutineDump())
			}
			time.Sleep(time.Millisecond)
			continue
		}
		closed := page.closed
		page.navigation.mu.Unlock()
		if closed {
			break
		}
		if time.Now().After(deadline) {
			unlockState()
			t.Fatalf("first Close did not mark the page closed within 1s; goroutines:\n%s", pageTestGoroutineDump())
		}
		time.Sleep(time.Millisecond)
	}

	setPhase("second Close waits for first cleanup")
	secondClose := make(chan error, 1)
	go func() { secondClose <- page.Close() }()
	select {
	case err := <-secondClose:
		unlockState()
		t.Fatalf("concurrent Close returned before cleanup could proceed: %v", err)
	case <-time.After(50 * time.Millisecond):
	}
	// Runtime shutdown must finish independently of jsMu; Close cannot wait
	// for page-state cleanup before it interrupts/releases the owner.
	setPhase("waiting for Runtime owner shutdown while jsMu is held")
	select {
	case <-owner.done:
	case <-time.After(time.Second):
		unlockState()
		t.Fatalf("Runtime owner did not stop within 1s while the page state lock was held; goroutines:\n%s", pageTestGoroutineDump())
	}

	setPhase("released jsMu; waiting for both Close calls")
	unlockState()
	for name, result := range map[string]<-chan error{
		"first Close": firstClose,
		"second Close": secondClose,
	} {
		select {
		case err := <-result:
			if err != nil {
				t.Errorf("%s: %v", name, err)
			}
		case <-time.After(time.Second):
			t.Errorf("%s did not finish within 1s after the state lock was released; goroutines:\n%s", name, pageTestGoroutineDump())
		}
	}
	setPhase("final owner shutdown assertion")
	select {
	case <-owner.done:
	default:
		t.Fatal("Runtime owner was not stopped before Page.Close returned")
	}
}

func TestPageCloseCancelsInFlightNavigationAndPreservesCommittedSnapshot(t *testing.T) {
	bodyStarted := make(chan struct{})
	handlerCanceled := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/stable":
			w.Header().Set("X-Page-Version", "stable")
			_, _ = w.Write([]byte(`<html><head><title>stable</title></head><body><p>stable</p></body></html>`))
		case "/candidate":
			w.WriteHeader(http.StatusOK)
			_, _ = io.WriteString(w, `<html><head><title>candidate</title></head><body>`)
			if flusher, ok := w.(http.Flusher); ok {
				flusher.Flush()
			}
			close(bodyStarted)
			<-r.Context().Done()
			close(handlerCanceled)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	browser, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil {
		t.Fatal(err)
	}
	if err := page.Navigate(context.Background(), server.URL+"/stable"); err != nil {
		t.Fatalf("Navigate(stable): %v", err)
	}
	stableDocument := page.Document()
	stableURL := page.URL()
	stableTitle, err := page.Title()
	if err != nil {
		t.Fatal(err)
	}
	stableStatus := page.StatusCode()
	stableHeader := page.ResponseHeaders().Get("X-Page-Version")

	navigationResult := make(chan error, 1)
	go func() {
		navigationResult <- page.Navigate(context.Background(), server.URL+"/candidate")
	}()
	select {
	case <-bodyStarted:
	case <-time.After(3 * time.Second):
		t.Fatal("candidate response body did not start")
	}

	if err := page.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	select {
	case navigateErr := <-navigationResult:
		if navigateErr == nil {
			t.Fatal("in-flight navigation succeeded after Page.Close")
		}
	case <-time.After(3 * time.Second):
		t.Fatal("in-flight navigation did not return after Page.Close")
	}
	select {
	case <-handlerCanceled:
	case <-time.After(3 * time.Second):
		t.Fatal("HTTP handler did not observe cancellation after Page.Close")
	}

	if got := page.Document(); got != stableDocument {
		t.Fatal("Page.Close allowed an in-flight candidate to replace the committed Document")
	}
	if got := page.URL(); got != stableURL {
		t.Fatalf("committed URL after Close = %q, want %q", got, stableURL)
	}
	if got, err := page.Title(); err != nil || got != stableTitle {
		t.Fatalf("committed title after Close = %q, err = %v; want %q", got, err, stableTitle)
	}
	if got := page.StatusCode(); got != stableStatus {
		t.Fatalf("committed status after Close = %d, want %d", got, stableStatus)
	}
	if got := page.ResponseHeaders().Get("X-Page-Version"); got != stableHeader {
		t.Fatalf("committed response header after Close = %q, want %q", got, stableHeader)
	}
	if err := page.Navigate(context.Background(), server.URL+"/stable"); err == nil {
		t.Fatal("Navigate succeeded after Page.Close")
	}
}

// Stage 797: invalid navigation requests are rejected before they can
// supersede a valid navigation that is already in flight.
func TestPageRejectedNavigationIntentsDoNotSupersedeActiveNavigation(t *testing.T) {
	validStarted := make(chan struct{})
	releaseValid := make(chan struct{})
	var releaseValidOnce sync.Once
	releaseValidResponse := func() { releaseValidOnce.Do(func() { close(releaseValid) }) }
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/valid" {
			http.NotFound(w, r)
			return
		}
		close(validStarted)
		<-releaseValid
		w.Header().Set("X-Page-Version", "valid")
		_, _ = w.Write([]byte(`<html><head><title>valid navigation</title></head><body><div id="valid"></div></body></html>`))
	}))
	defer server.Close()
	// Always unblock the handler before httptest.Server.Close waits for its
	// active connections. Otherwise an earlier assertion failure is masked
	// by a test-timeout panic while the handler waits on releaseValid.
	defer releaseValidResponse()

	browser, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer browser.Close()
	// Release the blocked response before Browser.Close can cancel the
	// in-flight navigation and begin tearing down its Page.
	defer releaseValidResponse()
	page, err := browser.NewPage()
	if err != nil {
		t.Fatal(err)
	}

	requestCalls, loadCalls := 0, 0
	page.OnRequest(func(*http.Request, *http.Response) { requestCalls++ })
	page.OnLoad(func(*Page) { loadCalls++ })

	validResult := make(chan error, 1)
	go func() {
		validResult <- page.Navigate(context.Background(), server.URL+"/valid")
	}()
	select {
	case <-validStarted:
	case <-time.After(2 * time.Second):
		t.Fatal("valid navigation request did not start")
	}

	if err := page.Navigate(context.Background(), "file:///tmp/not-supported.html"); err == nil || !strings.Contains(err.Error(), "unsupported URL scheme") {
		t.Fatalf("unsupported-scheme Navigate error = %v, want validation error", err)
	}
	if err := page.Navigate(context.Background(), "http://[::1"); err == nil {
		t.Fatal("malformed URL Navigate succeeded, want validation error")
	}
	if err := page.Navigate(nil, server.URL+"/invalid-context"); err == nil || !strings.Contains(err.Error(), "context must not be nil") {
		t.Fatalf("nil-context Navigate error = %v, want context validation error", err)
	}
	canceledCtx, cancelCanceledNavigation := context.WithCancel(context.Background())
	cancelCanceledNavigation()
	if err := page.Navigate(canceledCtx, server.URL+"/pre-canceled"); !errors.Is(err, context.Canceled) {
		t.Fatalf("pre-canceled Navigate error = %v, want context.Canceled", err)
	}
	// Hold navigation.mu after the first context check to force cancellation in the
	// preflight-to-publication window using a real cancelable context.
	raceBase, cancelRaceNavigation := context.WithCancel(context.Background())
	raceCtx := &observedErrContext{Context: raceBase, firstErr: make(chan struct{})}
	raceResult := make(chan error, 1)
	page.navigation.mu.Lock()
	go func() {
		raceResult <- page.Navigate(raceCtx, server.URL+"/canceled-before-publication")
	}()
	select {
	case <-raceCtx.firstErr:
	case <-time.After(2 * time.Second):
		page.navigation.mu.Unlock()
		cancelRaceNavigation()
		t.Fatal("navigation did not reach its initial context check")
	}
	cancelRaceNavigation()
	page.navigation.mu.Unlock()
	select {
	case raceErr := <-raceResult:
		if !errors.Is(raceErr, context.Canceled) {
			t.Fatalf("context canceled before intent publication error = %v, want context.Canceled", raceErr)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("navigation did not reject context canceled while waiting for navigation.mu")
	}

	releaseValidResponse()
	select {
	case validErr := <-validResult:
		if validErr != nil {
			t.Fatalf("valid in-flight navigation was affected by rejected intents: %v", validErr)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("valid navigation did not finish after response release")
	}

	if got := page.URL(); got != server.URL+"/valid" {
		t.Fatalf("committed URL = %q, want valid URL", got)
	}
	if got, err := page.Title(); err != nil || got != "valid navigation" {
		t.Fatalf("committed title = %q, err = %v; want valid navigation", got, err)
	}
	if page.StatusCode() != http.StatusOK {
		t.Fatalf("committed status = %d, want %d", page.StatusCode(), http.StatusOK)
	}
	if got := page.ResponseHeaders().Get("X-Page-Version"); got != "valid" {
		t.Fatalf("committed response header = %q, want valid", got)
	}
	if page.Document().GetElementByID("valid") == nil {
		t.Fatal("valid navigation Document was not committed")
	}
	if requestCalls != 1 || loadCalls != 1 {
		t.Fatalf("valid navigation callbacks: OnRequest=%d OnLoad=%d, want 1 each", requestCalls, loadCalls)
	}
}


// Stage 798: cancellation after following a redirect but before the final
// response body completes must not publish redirect or candidate metadata.
func TestPageRedirectFinalResponseCancellationPreservesCommittedState(t *testing.T) {
	finalStarted := make(chan struct{})
	finalCanceled := make(chan struct{})
	finalURL := make(chan string, 1)
	releaseFinal := make(chan struct{})
	var releaseFinalOnce sync.Once
	releaseFinalHandler := func() { releaseFinalOnce.Do(func() { close(releaseFinal) }) }
	finalServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/stable" {
			w.Header().Set("X-Stable-Version", "committed")
			_, _ = io.WriteString(w, `<html><head><title>stable redirect baseline</title></head><body><p>stable</p></body></html>`)
			return
		}
		if r.URL.Path != "/final" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("X-Final-Only", "candidate")
		w.WriteHeader(http.StatusAccepted)
		_, _ = io.WriteString(w, `<html><head><title>partial final`)
		if flusher, ok := w.(http.Flusher); ok {
			flusher.Flush()
		}
		close(finalStarted)
		select {
		case <-r.Context().Done():
		case <-releaseFinal:
		}
		close(finalCanceled)
	}))
	defer finalServer.Close()
	// Release the blocked handler before server shutdown if an assertion fails.
	defer releaseFinalHandler()
	finalURL <- finalServer.URL + "/final"

	redirectServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Intermediate-Only", "redirect")
		http.Redirect(w, r, <-finalURL, http.StatusFound)
	}))
	defer redirectServer.Close()

	browser, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer browser.Close()
	// Unblock the final-response handler before Browser.Close waits for navigation cleanup.
	defer releaseFinalHandler()
	page, err := browser.NewPage()
	if err != nil {
		t.Fatal(err)
	}
	if err := page.Navigate(context.Background(), finalServer.URL+"/stable"); err != nil {
		t.Fatalf("Navigate(stable): %v", err)
	}
	stableDocument := page.Document()
	stableURL := page.URL()
	stableTitle, err := page.Title()
	if err != nil {
		t.Fatal(err)
	}
	stableStatus := page.StatusCode()
	stableHeaders := page.ResponseHeaders()
	_, err = page.Eval(context.Background(), `globalThis.redirectStableRealm = "still-alive"`)
	if err != nil {
		t.Fatal(err)
	}

	requestCalls, changeCalls, loadCalls := 0, 0, 0
	page.OnRequest(func(*http.Request, *http.Response) { requestCalls++ })
	page.OnChange(func(*Document) { changeCalls++ })
	page.OnLoad(func(*Page) { loadCalls++ })

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	result := make(chan error, 1)
	go func() {
		result <- page.Navigate(ctx, redirectServer.URL+"/start")
	}()
	select {
	case <-finalStarted:
	case <-time.After(2 * time.Second):
		cancel()
		releaseFinalHandler()
		t.Fatal("redirect chain did not reach the final response")
	}
	cancel()
	select {
	case navigateErr := <-result:
		if !errors.Is(navigateErr, context.Canceled) {
			t.Fatalf("redirected Navigate error = %v, want context.Canceled", navigateErr)
		}
	case <-time.After(2 * time.Second):
		releaseFinalHandler()
		t.Fatal("redirected Navigate did not stop after cancellation")
	}
	select {
	case <-finalCanceled:
	case <-time.After(2 * time.Second):
		releaseFinalHandler()
		t.Fatal("final response handler did not observe cancellation")
	}

	if page.Document() != stableDocument {
		t.Fatal("redirected candidate replaced committed Document")
	}
	if page.URL() != stableURL {
		t.Fatalf("committed URL = %q, want %q", page.URL(), stableURL)
	}
	if got, err := page.Title(); err != nil || got != stableTitle {
		t.Fatalf("committed title = %q, err = %v; want %q", got, err, stableTitle)
	}
	if page.StatusCode() != stableStatus {
		t.Fatalf("committed status = %d, want %d", page.StatusCode(), stableStatus)
	}
	headers := page.ResponseHeaders()
	if headers.Get("X-Intermediate-Only") != stableHeaders.Get("X-Intermediate-Only") ||
		headers.Get("X-Final-Only") != stableHeaders.Get("X-Final-Only") {
		t.Fatalf("committed headers leaked redirect/final candidate metadata: %#v", headers)
	}
	if requestCalls != 0 || changeCalls != 0 || loadCalls != 0 {
		t.Fatalf("callbacks for canceled redirect candidate: request=%d change=%d load=%d; want all zero", requestCalls, changeCalls, loadCalls)
	}
	value, err := page.Eval(context.Background(), "redirectStableRealm")
	if err != nil || fmt.Sprint(value) != "still-alive" {
		t.Fatalf("committed Runtime after redirect cancellation = %v, err = %v", value, err)
	}
}


// Stage 799: a redirect loop must fail within the HTTP client's redirect
// policy and leave the last committed Page state untouched.
func TestPageRedirectLoopFailurePreservesCommittedState(t *testing.T) {
	redirectRequests := 0
	loopServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		redirectRequests++
		http.Redirect(w, r, "/loop", http.StatusFound)
	}))
	defer loopServer.Close()

	stableServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Stable-Version", "committed")
		_, _ = io.WriteString(w, `<html><head><title>stable before redirect loop</title></head><body><div id="stable"></div></body></html>`)
	}))
	defer stableServer.Close()

	browser, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil {
		t.Fatal(err)
	}
	if err := page.Navigate(context.Background(), stableServer.URL+"/"); err != nil {
		t.Fatalf("Navigate(stable): %v", err)
	}
	stableDocument := page.Document()
	stableURL := page.URL()
	stableTitle, err := page.Title()
	if err != nil {
		t.Fatal(err)
	}
	stableStatus := page.StatusCode()
	stableHeaders := page.ResponseHeaders()
	if _, err := page.Eval(context.Background(), `globalThis.redirectLoopBaseline = "alive"`); err != nil {
		t.Fatal(err)
	}

	requestCalls, changeCalls, loadCalls := 0, 0, 0
	page.OnRequest(func(*http.Request, *http.Response) { requestCalls++ })
	page.OnChange(func(*Document) { changeCalls++ })
	page.OnLoad(func(*Page) { loadCalls++ })

	loopErr := page.Navigate(context.Background(), loopServer.URL+"/loop")
	if loopErr == nil || !strings.Contains(strings.ToLower(loopErr.Error()), "redirect") {
		t.Fatalf("redirect-loop Navigate error = %v, want redirect-policy error", loopErr)
	}
	if redirectRequests == 0 || redirectRequests > 20 {
		t.Fatalf("redirect loop requests = %d, want a bounded positive count (at most 20)", redirectRequests)
	}
	if page.Document() != stableDocument {
		t.Fatal("redirect loop replaced committed Document")
	}
	if page.URL() != stableURL {
		t.Fatalf("committed URL = %q, want %q", page.URL(), stableURL)
	}
	if got, err := page.Title(); err != nil || got != stableTitle {
		t.Fatalf("committed title = %q, err = %v; want %q", got, err, stableTitle)
	}
	if page.StatusCode() != stableStatus {
		t.Fatalf("committed status = %d, want %d", page.StatusCode(), stableStatus)
	}
	if got := page.ResponseHeaders().Get("X-Stable-Version"); got != stableHeaders.Get("X-Stable-Version") {
		t.Fatalf("committed response header = %q, want %q", got, stableHeaders.Get("X-Stable-Version"))
	}
	if requestCalls != 0 || changeCalls != 0 || loadCalls != 0 {
		t.Fatalf("callbacks for redirect-loop failure: request=%d change=%d load=%d; want all zero", requestCalls, changeCalls, loadCalls)
	}
	value, err := page.Eval(context.Background(), "redirectLoopBaseline")
	if err != nil || fmt.Sprint(value) != "alive" {
		t.Fatalf("committed Runtime after redirect-loop failure = %v, err = %v", value, err)
	}
}


// Stage 800: a newer navigation supersedes an older candidate paused between
// redirect hops inside a caller-provided CheckRedirect callback.
func TestPageNewNavigationSupersedesPausedRedirectCallback(t *testing.T) {
	redirectPolicyEntered := make(chan struct{})
	releaseRedirectPolicy := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/old":
			http.Redirect(w, r, "/old-final", http.StatusFound)
		case "/old-final":
			w.Header().Set("X-Candidate", "stale")
			_, _ = io.WriteString(w, `<html><head><title>old candidate</title></head><body><script>document.title = "old executed"</script></body></html>`)
		case "/new":
			w.Header().Set("X-Candidate", "current")
			_, _ = io.WriteString(w, `<html><head><title>new candidate</title></head><body><script>document.title = "new committed"</script></body></html>`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	client := &http.Client{
		Timeout: 5 * time.Second,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if req.URL.Path == "/old-final" {
				close(redirectPolicyEntered)
				<-releaseRedirectPolicy
			}
			return nil
		},
	}
	browser, err := New(WithHTTPClient(client))
	if err != nil {
		t.Fatal(err)
	}
	defer browser.Close()

	page, err := browser.NewPage()
	if err != nil {
		t.Fatal(err)
	}

	var callbackMu sync.Mutex
	requestPaths := make([]string, 0, 2)
	changeCalls, loadCalls := 0, 0
	page.OnRequest(func(req *http.Request, _ *http.Response) {
		callbackMu.Lock()
		requestPaths = append(requestPaths, req.URL.Path)
		callbackMu.Unlock()
	})
	page.OnChange(func(*Document) {
		callbackMu.Lock()
		changeCalls++
		callbackMu.Unlock()
	})
	page.OnLoad(func(*Page) {
		callbackMu.Lock()
		loadCalls++
		callbackMu.Unlock()
	})

	oldResult := make(chan error, 1)
	go func() {
		oldResult <- page.Navigate(context.Background(), server.URL+"/old")
	}()
	select {
	case <-redirectPolicyEntered:
	case <-time.After(2 * time.Second):
		close(releaseRedirectPolicy)
		t.Fatal("older navigation did not enter CheckRedirect")
	}

	if err := page.Navigate(context.Background(), server.URL+"/new"); err != nil {
		close(releaseRedirectPolicy)
		t.Fatalf("Navigate(new): %v", err)
	}
	close(releaseRedirectPolicy)

	select {
	case oldErr := <-oldResult:
		if oldErr == nil {
			t.Fatal("older redirect navigation succeeded after being superseded")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("older redirect navigation did not finish after redirect callback was released")
	}

	if got, err := page.Title(); err != nil || got != "new committed" {
		t.Fatalf("final title = %q, err = %v; want new committed", got, err)
	}
	if got := page.URL(); got != server.URL+"/new" {
		t.Fatalf("final URL = %q, want %q", got, server.URL+"/new")
	}
	if got := page.StatusCode(); got != http.StatusOK {
		t.Fatalf("final status = %d, want %d", got, http.StatusOK)
	}
	if got := page.ResponseHeaders().Get("X-Candidate"); got != "current" {
		t.Fatalf("final X-Candidate = %q, want current", got)
	}
	callbackMu.Lock()
	defer callbackMu.Unlock()
	if len(requestPaths) != 1 || requestPaths[0] != "/new" {
		t.Fatalf("OnRequest paths = %v, want only /new", requestPaths)
	}
	if changeCalls != 1 {
		t.Fatalf("OnChange calls = %d, want 1 for the committed new document", changeCalls)
	}
	if loadCalls != 1 {
		t.Fatalf("OnLoad calls = %d, want 1 for the committed new document", loadCalls)
	}
}


// Stage 801: caller cancellation while a redirect policy callback is paused
// must preserve the last committed page and suppress candidate callbacks.
func TestPageCallerCancellationDuringRedirectCallbackPreservesCommittedState(t *testing.T) {
	redirectPolicyEntered := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/stable":
			w.Header().Set("X-Stable", "committed")
			_, _ = io.WriteString(w, `<html><head><title>stable baseline</title></head><body></body></html>`)
		case "/redirect-start":
			http.Redirect(w, r, "/redirect-final", http.StatusFound)
		case "/redirect-final":
			w.Header().Set("X-Candidate", "must-not-commit")
			_, _ = io.WriteString(w, `<html><head><title>redirect candidate</title></head><body></body></html>`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	client := &http.Client{
		Timeout: 5 * time.Second,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if req.URL.Path == "/redirect-final" {
				close(redirectPolicyEntered)
				// Redirect policy callbacks run synchronously inside Client.Do.
				// Observe the request context so caller cancellation itself
				// releases this callback instead of relying on a test-only channel.
				<-req.Context().Done()
				return req.Context().Err()
			}
			return nil
		},
	}
	browser, err := New(WithHTTPClient(client))
	if err != nil {
		t.Fatal(err)
	}
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil {
		t.Fatal(err)
	}
	if err := page.Navigate(context.Background(), server.URL+"/stable"); err != nil {
		t.Fatalf("Navigate(stable): %v", err)
	}
	stableDocument := page.Document()
	stableURL := page.URL()
	stableTitle, err := page.Title()
	if err != nil {
		t.Fatal(err)
	}
	stableStatus := page.StatusCode()
	stableHeaders := page.ResponseHeaders()
	if _, err := page.Eval(context.Background(), `globalThis.redirectCancelBaseline = "alive"`); err != nil {
		t.Fatal(err)
	}

	requestCalls, changeCalls, loadCalls := 0, 0, 0
	page.OnRequest(func(*http.Request, *http.Response) { requestCalls++ })
	page.OnChange(func(*Document) { changeCalls++ })
	page.OnLoad(func(*Page) { loadCalls++ })

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	result := make(chan error, 1)
	go func() {
		result <- page.Navigate(ctx, server.URL+"/redirect-start")
	}()
	select {
	case <-redirectPolicyEntered:
	case <-time.After(2 * time.Second):
		t.Fatal("navigation did not enter CheckRedirect")
	}

	cancel()
	select {
	case navigateErr := <-result:
		if !errors.Is(navigateErr, context.Canceled) {
			t.Fatalf("Navigate error = %v, want context.Canceled", navigateErr)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Navigate did not stop after caller cancellation while CheckRedirect was active")
	}

	if page.Document() != stableDocument {
		t.Fatal("canceled redirect candidate replaced committed Document")
	}
	if page.URL() != stableURL {
		t.Fatalf("committed URL = %q, want %q", page.URL(), stableURL)
	}
	if got, err := page.Title(); err != nil || got != stableTitle {
		t.Fatalf("committed title = %q, err = %v; want %q", got, err, stableTitle)
	}
	if page.StatusCode() != stableStatus {
		t.Fatalf("committed status = %d, want %d", page.StatusCode(), stableStatus)
	}
	if got := page.ResponseHeaders().Get("X-Stable"); got != stableHeaders.Get("X-Stable") {
		t.Fatalf("committed X-Stable = %q, want %q", got, stableHeaders.Get("X-Stable"))
	}
	if got := page.ResponseHeaders().Get("X-Candidate"); got != "" {
		t.Fatalf("candidate header leaked into committed response: %q", got)
	}
	if requestCalls != 0 || changeCalls != 0 || loadCalls != 0 {
		t.Fatalf("callbacks for canceled redirect candidate: request=%d change=%d load=%d; want all zero", requestCalls, changeCalls, loadCalls)
	}
	value, err := page.Eval(context.Background(), "redirectCancelBaseline")
	if err != nil || fmt.Sprint(value) != "alive" {
		t.Fatalf("committed Runtime after redirect cancellation = %v, err = %v", value, err)
	}
}
// Stage 801: a caller-supplied redirect policy rejection must not replace
// the committed page or dispatch callbacks for the rejected candidate.
func TestPageRedirectPolicyRejectionPreservesCommittedState(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/stable":
			_, _ = io.WriteString(w, `<html><head><title>policy baseline</title></head><body></body></html>`)
		case "/redirect-start":
			http.Redirect(w, r, "/redirect-final", http.StatusFound)
		case "/redirect-final":
			_, _ = io.WriteString(w, `<html><head><title>must not be read</title></head><body></body></html>`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	client := &http.Client{
		Timeout: 5 * time.Second,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if req.URL.Path == "/redirect-final" {
				return errors.New("redirect blocked by test policy")
			}
			return nil
		},
	}
	browser, err := New(WithHTTPClient(client))
	if err != nil {
		t.Fatal(err)
	}
	page, err := browser.NewPage()
	if err != nil {
		t.Fatal(err)
	}
	if err := page.Navigate(context.Background(), server.URL+"/stable"); err != nil {
		t.Fatalf("Navigate(stable): %v", err)
	}
	stableDocument := page.Document()
	stableURL := page.URL()
	requestCalls, changeCalls, loadCalls := 0, 0, 0
	page.OnRequest(func(*http.Request, *http.Response) { requestCalls++ })
	page.OnChange(func(*Document) { changeCalls++ })
	page.OnLoad(func(*Page) { loadCalls++ })

	err = page.Navigate(context.Background(), server.URL+"/redirect-start")
	if err == nil || !strings.Contains(err.Error(), "redirect blocked by test policy") {
		t.Fatalf("Navigate(policy rejected) error = %v, want policy rejection", err)
	}
	if page.Document() != stableDocument || page.URL() != stableURL {
		t.Fatal("redirect policy rejection changed committed Document or URL")
	}
	if title, titleErr := page.Title(); titleErr != nil || title != "policy baseline" {
		t.Fatalf("committed title = %q, err = %v; want policy baseline", title, titleErr)
	}
	if requestCalls != 0 || changeCalls != 0 || loadCalls != 0 {
		t.Fatalf("callbacks for rejected redirect: request=%d change=%d load=%d; want all zero", requestCalls, changeCalls, loadCalls)
	}
}

// Stage 802: malformed, unsupported, and unreachable redirect targets must
// fail before callbacks or commit, leaving the previously committed page usable.
func TestPageRedirectTargetFailuresPreserveCommittedState(t *testing.T) {
	unreachable := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	unreachableURL := unreachable.URL
	unreachable.Close()

	redirectServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/stable":
			w.Header().Set("X-Stable", "committed")
			_, _ = io.WriteString(w, `<html><head><title>redirect failure baseline</title></head><body></body></html>`)
		case "/malformed":
			w.Header().Set("Location", "http://[::1")
			w.WriteHeader(http.StatusFound)
		case "/unsupported":
			w.Header().Set("Location", "file:///tmp/go-headless-redirect-target")
			w.WriteHeader(http.StatusFound)
		case "/unreachable":
			w.Header().Set("Location", unreachableURL)
			w.WriteHeader(http.StatusFound)
		default:
			http.NotFound(w, r)
		}
	}))
	defer redirectServer.Close()

	cases := []struct {
		name string
		path string
	}{
		{name: "malformed Location", path: "/malformed"},
		{name: "unsupported scheme", path: "/unsupported"},
		{name: "connection failure", path: "/unreachable"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			browser, err := New()
			if err != nil {
				t.Fatal(err)
			}
			defer browser.Close()

			page, err := browser.NewPage()
			if err != nil {
				t.Fatal(err)
			}
			if err := page.Navigate(context.Background(), redirectServer.URL+"/stable"); err != nil {
				t.Fatalf("Navigate(stable): %v", err)
			}

			stableDocument := page.Document()
			stableURL := page.URL()
			stableTitle, err := page.Title()
			if err != nil {
				t.Fatal(err)
			}
			stableStatus := page.StatusCode()
			stableHeaders := page.ResponseHeaders()
			if _, err := page.Eval(context.Background(), `globalThis.redirectTargetBaseline = "still usable"`); err != nil {
				t.Fatalf("seed Runtime: %v", err)
			}

			requestCalls, changeCalls, loadCalls := 0, 0, 0
			page.OnRequest(func(*http.Request, *http.Response) { requestCalls++ })
			page.OnChange(func(*Document) { changeCalls++ })
			page.OnLoad(func(*Page) { loadCalls++ })

			err = page.Navigate(context.Background(), redirectServer.URL+tc.path)
			if err == nil {
				t.Fatal("Navigate with invalid redirect target succeeded, want error")
			}

			if page.Document() != stableDocument {
				t.Fatal("failed redirect replaced committed Document")
			}
			if got := page.URL(); got != stableURL {
				t.Fatalf("committed URL = %q, want %q", got, stableURL)
			}
			if got, titleErr := page.Title(); titleErr != nil || got != stableTitle {
				t.Fatalf("committed title = %q, err = %v; want %q", got, titleErr, stableTitle)
			}
			if got := page.StatusCode(); got != stableStatus {
				t.Fatalf("committed status = %d, want %d", got, stableStatus)
			}
			if got := page.ResponseHeaders().Get("X-Stable"); got != stableHeaders.Get("X-Stable") {
				t.Fatalf("committed X-Stable = %q, want %q", got, stableHeaders.Get("X-Stable"))
			}
			if got := page.ResponseHeaders().Get("Location"); got != "" {
				t.Fatalf("redirect Location leaked into committed response: %q", got)
			}
			if requestCalls != 0 || changeCalls != 0 || loadCalls != 0 {
				t.Fatalf("callbacks for failed redirect: request=%d change=%d load=%d; want all zero", requestCalls, changeCalls, loadCalls)
			}
			value, evalErr := page.Eval(context.Background(), "redirectTargetBaseline")
			if evalErr != nil || fmt.Sprint(value) != "still usable" {
				t.Fatalf("committed Runtime after redirect failure = %v, err = %v", value, evalErr)
			}
		})
	}
}



// pageTestRoundTripperFunc allows deterministic response-body failures without
// relying on transport timing or a partially closed network connection.
type pageTestRoundTripperFunc func(*http.Request) (*http.Response, error)

func (fn pageTestRoundTripperFunc) RoundTrip(request *http.Request) (*http.Response, error) {
	return fn(request)
}

type pageTestReadErrorBody struct {
	delivered bool
}

func (body *pageTestReadErrorBody) Read(buffer []byte) (int, error) {
	if body.delivered {
		return 0, errors.New("injected response body read failure")
	}
	body.delivered = true
	return copy(buffer, []byte("<html><title>partial candidate")), errors.New("injected response body read failure")
}

func (body *pageTestReadErrorBody) Close() error { return nil }

// Stage 803: response buffering failures must not replace the committed page.
func TestPageResponseBodyFailuresPreserveCommittedState(t *testing.T) {
	// This regression covers transactional failure handling, not large-body
	// throughput. Keep the over-limit fixture small so the failure path remains
	// deterministic under the package's short test timeout.
	const maxDocumentBytes = 256
	tests := []struct {
		name string
		body func() io.ReadCloser
	}{
		{
			name: "read error",
			body: func() io.ReadCloser { return &pageTestReadErrorBody{} },
		},
		{
			name: "body exceeds navigation limit",
			body: func() io.ReadCloser {
				return io.NopCloser(strings.NewReader(strings.Repeat("x", maxDocumentBytes+1)))
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			transport := pageTestRoundTripperFunc(func(request *http.Request) (*http.Response, error) {
				body := io.ReadCloser(io.NopCloser(strings.NewReader(
					`<html><head><title>stable response baseline</title></head><body></body></html>`,
				)))
				header := make(http.Header)
				header.Set("X-Stable", "committed")
				if request.URL.Path == "/candidate" {
					body = tc.body()
					header = make(http.Header)
					header.Set("X-Candidate", "must-not-commit")
				}
				return &http.Response{
					StatusCode: http.StatusOK,
					Status:     "200 OK",
					Header:     header,
					Body:          body,
					ContentLength: -1,
					Request:       request,
				}, nil
			})
			browser, err := New(WithHTTPClient(&http.Client{Transport: transport}))
			if err != nil {
				t.Fatal(err)
			}
			defer browser.Close()
			page, err := browser.NewPage()
			if err != nil {
				t.Fatal(err)
			}
			page.pipeline.maxDocumentBytes = maxDocumentBytes

			const baseURL = "http://page-body-failure.test"
			t.Log("checkpoint: stable navigation begin")
			if err := page.Navigate(context.Background(), baseURL+"/stable"); err != nil {
				t.Fatalf("Navigate(stable): %v", err)
			}
			t.Log("checkpoint: stable navigation complete")
			stableDocument := page.Document()
			stableURL := page.URL()
			stableTitle, err := page.Title()
			if err != nil {
				t.Fatal(err)
			}
			stableStatus := page.StatusCode()
			stableHeaders := page.ResponseHeaders()
			t.Log("checkpoint: seed committed Runtime begin")
			if _, err := page.Eval(context.Background(), `globalThis.bodyFailureBaseline = "still usable"`); err != nil {
				t.Fatalf("seed Runtime: %v", err)
			}

			t.Log("checkpoint: seed committed Runtime complete")
			requestCalls, changeCalls, loadCalls := 0, 0, 0
			page.OnRequest(func(*http.Request, *http.Response) { requestCalls++ })
			page.OnChange(func(*Document) { changeCalls++ })
			page.OnLoad(func(*Page) { loadCalls++ })

			t.Log("checkpoint: candidate navigation begin")
			err = page.Navigate(context.Background(), baseURL+"/candidate")
			t.Logf("checkpoint: candidate navigation returned (err=%v)", err)
			if err == nil {
				t.Fatal("Navigate(candidate) succeeded, want response body failure")
			}
			if page.Document() != stableDocument {
				t.Fatal("failed response body replaced committed Document")
			}
			if page.URL() != stableURL {
				t.Fatalf("committed URL = %q, want %q", page.URL(), stableURL)
			}
			if got, titleErr := page.Title(); titleErr != nil || got != stableTitle {
				t.Fatalf("committed title = %q, err = %v; want %q", got, titleErr, stableTitle)
			}
			if page.StatusCode() != stableStatus {
				t.Fatalf("committed status = %d, want %d", page.StatusCode(), stableStatus)
			}
			if got := page.ResponseHeaders().Get("X-Stable"); got != stableHeaders.Get("X-Stable") {
				t.Fatalf("committed X-Stable = %q, want %q", got, stableHeaders.Get("X-Stable"))
			}
			if got := page.ResponseHeaders().Get("X-Candidate"); got != "" {
				t.Fatalf("candidate response headers leaked into committed page: %q", got)
			}
			if requestCalls != 0 || changeCalls != 0 || loadCalls != 0 {
				t.Fatalf("callbacks for failed response body: request=%d change=%d load=%d; want all zero", requestCalls, changeCalls, loadCalls)
			}
			t.Log("checkpoint: verify committed Runtime begin")
			value, evalErr := page.Eval(context.Background(), "bodyFailureBaseline")
			t.Log("checkpoint: verify committed Runtime complete")
			if evalErr != nil || fmt.Sprint(value) != "still usable" {
				t.Fatalf("committed Runtime after response body failure = %v, err = %v", value, evalErr)
			}
		})
	}
}


func TestPageNavigatesHTTPErrorStatusDocuments(t *testing.T) {
	responses := map[string]struct {
		status int
		title  string
		marker string
	}{
		"/not-found":  {status: http.StatusNotFound, title: "not found document", marker: "missing"},
		"/unavailable": {status: http.StatusServiceUnavailable, title: "unavailable document", marker: "temporarily unavailable"},
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		response, ok := responses[r.URL.Path]
		if !ok {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("X-Response-Marker", response.marker)
		w.WriteHeader(response.status)
		_, _ = fmt.Fprintf(w, "<html><head><title>%s</title></head><body>%s</body></html>", response.title, response.marker)
	}))
	defer server.Close()

	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }

	var events []string
	page.OnRequest(func(request *http.Request, response *http.Response) {
		expected, ok := responses[request.URL.Path]
		if !ok {
			t.Errorf("OnRequest path = %q, want a known error document", request.URL.Path)
			return
		}
		if response.StatusCode != expected.status {
			t.Errorf("OnRequest status = %d, want %d", response.StatusCode, expected.status)
		}
		body, readErr := io.ReadAll(response.Body)
		if readErr != nil { t.Errorf("read OnRequest body: %v", readErr) }
		if !strings.Contains(string(body), expected.title) {
			t.Errorf("OnRequest body %q does not contain title %q", body, expected.title)
		}
		events = append(events, "request:"+request.URL.Path)
	})
	page.OnRequest(func(request *http.Request, response *http.Response) {
		expected, ok := responses[request.URL.Path]
		if !ok { return }
		body, readErr := io.ReadAll(response.Body)
		if readErr != nil { t.Errorf("read independent OnRequest body: %v", readErr) }
		if !strings.Contains(string(body), expected.marker) {
			t.Errorf("independent OnRequest body %q does not contain marker %q", body, expected.marker)
		}
	})
	page.OnLoad(func(loaded *Page) {
		title, titleErr := loaded.Title()
		if titleErr != nil {
			t.Errorf("OnLoad Title: %v", titleErr)
			return
		}
		if title == "" { t.Error("OnLoad observed an empty committed title") }
		events = append(events, "load:"+title)
	})

	for path, expected := range responses {
		events = nil
		if err := page.Navigate(context.Background(), server.URL+path); err != nil {
			t.Fatalf("Navigate(%s) returned error for HTTP %d: %v", path, expected.status, err)
		}
		if got := page.StatusCode(); got != expected.status {
			t.Errorf("StatusCode() after %s = %d, want %d", path, got, expected.status)
		}
		if got, want := page.ResponseHeaders().Get("X-Response-Marker"), expected.marker; got != want {
			t.Errorf("X-Response-Marker after %s = %q, want %q", path, got, want)
		}
		if got, titleErr := page.Title(); titleErr != nil || got != expected.title {
			t.Errorf("Title() after %s = %q, err = %v; want %q", path, got, titleErr, expected.title)
		}
		if len(events) != 2 || !strings.HasPrefix(events[0], "request:") || events[1] != "load:"+expected.title {
			t.Errorf("lifecycle events after %s = %v, want request then load:%q", path, events, expected.title)
		}
	}
}

// Stage 805: each OnRequest observer receives an isolated response metadata snapshot.
func TestPageOnRequestResponseMetadataSnapshotsAreIsolated(t *testing.T) {
	var originalResponse *http.Response
	transport := pageTestRoundTripperFunc(func(request *http.Request) (*http.Response, error) {
		response := &http.Response{
			StatusCode: http.StatusOK,
			Status: "200 OK",
			Header: http.Header{"X-Response": []string{"original"}},
			Trailer: http.Header{"X-End": []string{"original-trailer"}},
			TransferEncoding: []string{"chunked"},
			Body: io.NopCloser(strings.NewReader(`<html><head><title>snapshot isolation</title></head><body>payload</body></html>`)),
			ContentLength: -1,
			Request: request,
		}
		originalResponse = response
		return response, nil
	})
	browser, err := New(WithHTTPClient(&http.Client{Transport: transport}))
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }

	var secondObserverCalled bool
	page.OnRequest(func(request *http.Request, response *http.Response) {
		if request.URL.Path != "/snapshot" { t.Errorf("first observer request path = %q", request.URL.Path) }
		request.URL.Path = "/mutated"
		response.Header.Set("X-Response", "mutated")
		response.Trailer["X-End"][0] = "mutated-trailer"
		response.Trailer["X-New"] = []string{"observer-only"}
		response.TransferEncoding[0] = "identity"
		body, readErr := io.ReadAll(response.Body)
		if readErr != nil { t.Errorf("first observer read body: %v", readErr) }
		if !strings.Contains(string(body), "payload") { t.Errorf("first observer body = %q", body) }
		_ = response.Body.Close()
	})
	page.OnRequest(func(request *http.Request, response *http.Response) {
		secondObserverCalled = true
		if request.URL.Path != "/snapshot" { t.Errorf("second observer request path = %q, want /snapshot", request.URL.Path) }
		if got := response.Header.Get("X-Response"); got != "original" { t.Errorf("second observer header = %q, want original", got) }
		if got := response.Trailer.Get("X-End"); got != "original-trailer" { t.Errorf("second observer trailer = %q, want original-trailer", got) }
		if _, ok := response.Trailer["X-New"]; ok { t.Error("second observer saw trailer key added by first observer") }
		if len(response.TransferEncoding) != 1 || response.TransferEncoding[0] != "chunked" { t.Errorf("second observer transfer encoding = %v, want [chunked]", response.TransferEncoding) }
		body, readErr := io.ReadAll(response.Body)
		if readErr != nil { t.Errorf("second observer read body: %v", readErr) }
		if !strings.Contains(string(body), "payload") { t.Errorf("second observer body = %q", body) }
	})

	if err := page.Navigate(context.Background(), "http://snapshot.test/snapshot"); err != nil { t.Fatalf("Navigate: %v", err) }
	if !secondObserverCalled { t.Fatal("second OnRequest observer was not called") }
	if originalResponse == nil { t.Fatal("transport response was not captured") }
	if got := originalResponse.Trailer.Get("X-End"); got != "original-trailer" { t.Errorf("transport trailer = %q, want original-trailer", got) }
	if _, ok := originalResponse.Trailer["X-New"]; ok { t.Error("first observer mutated transport response trailer") }
	if len(originalResponse.TransferEncoding) != 1 || originalResponse.TransferEncoding[0] != "chunked" { t.Errorf("transport transfer encoding = %v, want [chunked]", originalResponse.TransferEncoding) }
	if got := originalResponse.Header.Get("X-Response"); got != "original" { t.Errorf("transport response header = %q, want original", got) }
	if got, titleErr := page.Title(); titleErr != nil || got != "snapshot isolation" { t.Errorf("committed title = %q, err = %v", got, titleErr) }
}

// Stage 806: each OnRequest observer receives an isolated TLS connection-state snapshot.
func TestPageOnRequestTLSSnapshotsAreIsolated(t *testing.T) {
	var originalResponse *http.Response
	transport := pageTestRoundTripperFunc(func(request *http.Request) (*http.Response, error) {
		state := &tls.ConnectionState{
			ServerName: "original.example",
			PeerCertificates: []*x509.Certificate{&x509.Certificate{SerialNumber: big.NewInt(1)}},
			VerifiedChains: [][]*x509.Certificate{{&x509.Certificate{SerialNumber: big.NewInt(1)}}},
			TLSUnique: []byte("original-unique"),
			SignedCertificateTimestamps: [][]byte{[]byte("original-sct")},
		}
		response := &http.Response{
			StatusCode: http.StatusOK,
			Status: "200 OK",
			Header: make(http.Header),
			TLS: state,
			Body: io.NopCloser(strings.NewReader(`<html><head><title>TLS snapshot</title></head><body>ok</body></html>`)),
			ContentLength: -1,
			Request: request,
		}
		originalResponse = response
		return response, nil
	})
	browser, err := New(WithHTTPClient(&http.Client{Transport: transport}))
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }

	var firstTLS *tls.ConnectionState
	page.OnRequest(func(_ *http.Request, response *http.Response) {
		firstTLS = response.TLS
		response.TLS.ServerName = "mutated.example"
		response.TLS.PeerCertificates[0].SerialNumber.SetInt64(2)
		response.TLS.VerifiedChains[0][0].SerialNumber.SetInt64(3)
		response.TLS.TLSUnique[0] = 'X'
		response.TLS.SignedCertificateTimestamps[0][0] = 'X'
	})
	page.OnRequest(func(_ *http.Request, response *http.Response) {
		if response.TLS == nil { t.Fatal("second observer TLS snapshot is nil") }
		if response.TLS == firstTLS { t.Error("observers share the same TLS state pointer") }
		if response.TLS.ServerName != "original.example" { t.Errorf("second observer ServerName = %q", response.TLS.ServerName) }
		if got := response.TLS.PeerCertificates[0].SerialNumber; got.Cmp(big.NewInt(1)) != 0 { t.Errorf("second observer peer certificate serial = %v", got) }
		if got := response.TLS.VerifiedChains[0][0].SerialNumber; got.Cmp(big.NewInt(1)) != 0 { t.Errorf("second observer verified certificate serial = %v", got) }
		if got := string(response.TLS.TLSUnique); got != "original-unique" { t.Errorf("second observer TLSUnique = %q", got) }
		if got := string(response.TLS.SignedCertificateTimestamps[0]); got != "original-sct" { t.Errorf("second observer SCT = %q", got) }
	})

	if err := page.Navigate(context.Background(), "https://snapshot.test/tls"); err != nil { t.Fatalf("Navigate: %v", err) }
	if originalResponse == nil || originalResponse.TLS == nil { t.Fatal("transport TLS state was not captured") }
	if originalResponse.TLS.ServerName != "original.example" { t.Errorf("transport ServerName = %q", originalResponse.TLS.ServerName) }
	if got := originalResponse.TLS.PeerCertificates[0].SerialNumber; got.Cmp(big.NewInt(1)) != 0 { t.Errorf("transport peer certificate serial = %v", got) }
	if got := originalResponse.TLS.VerifiedChains[0][0].SerialNumber; got.Cmp(big.NewInt(1)) != 0 { t.Errorf("transport verified certificate serial = %v", got) }
	if got := string(originalResponse.TLS.TLSUnique); got != "original-unique" { t.Errorf("transport TLSUnique = %q", got) }
	if got := string(originalResponse.TLS.SignedCertificateTimestamps[0]); got != "original-sct" { t.Errorf("transport SCT = %q", got) }
}

// Stage 807: mutable request metadata is isolated between OnRequest observers.
func TestPageOnRequestRequestMetadataSnapshotsAreIsolated(t *testing.T) {
	var stageMu sync.Mutex
	stage := "test setup"
	setStage := func(next string) { stageMu.Lock(); stage = next; stageMu.Unlock() }
	getStage := func() string { stageMu.Lock(); defer stageMu.Unlock(); return stage }
	watchdogDone := make(chan struct{})
	defer close(watchdogDone)
	go func() {
		timer := time.NewTimer(6 * time.Second)
		defer timer.Stop()
		select {
		case <-watchdogDone:
			return
		case <-timer.C:
			t.Errorf("OnRequest request metadata snapshot test stalled during %q; goroutines:\\n%s", getStage(), pageTestGoroutineDump())
		}
	}()
	var originalRequest *http.Request
	setStage("construct custom transport")
	transport := pageTestRoundTripperFunc(func(request *http.Request) (*http.Response, error) {
		request.TransferEncoding = []string{"chunked"}
		request.Form = url.Values{"query": []string{"original-form"}}
		request.PostForm = url.Values{"body": []string{"original-post-form"}}
		originalRequest = request
		return &http.Response{
			StatusCode: http.StatusOK,
			Status: "200 OK",
			Header: make(http.Header),
			Body: io.NopCloser(strings.NewReader(`<html><head><title>request metadata</title></head><body>ok</body></html>`)),
			ContentLength: -1,
			Request: request,
		}, nil
	})
	setStage("create browser")
	browser, err := New(WithHTTPClient(&http.Client{Transport: transport}))
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	setStage("create page")
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }

	setStage("register request observers")
	var firstRequest *http.Request
	page.OnRequest(func(request *http.Request, _ *http.Response) {
		firstRequest = request
		request.TransferEncoding[0] = "identity"
		request.Form["query"][0] = "mutated-form"
		request.Form["new"] = []string{"observer-only"}
		request.PostForm["body"][0] = "mutated-post-form"
	})
	page.OnRequest(func(request *http.Request, _ *http.Response) {
		if request == firstRequest { t.Error("observers share the same request pointer") }
		if len(request.TransferEncoding) != 1 || request.TransferEncoding[0] != "chunked" { t.Errorf("second observer TransferEncoding = %v", request.TransferEncoding) }
		if got := request.Form.Get("query"); got != "original-form" { t.Errorf("second observer Form query = %q", got) }
		if _, ok := request.Form["new"]; ok { t.Error("second observer saw Form key added by first observer") }
		if got := request.PostForm.Get("body"); got != "original-post-form" { t.Errorf("second observer PostForm body = %q", got) }
	})

	setStage("Navigate and dispatch OnRequest observers")
	if err := page.Navigate(context.Background(), "http://request-snapshot.test/metadata"); err != nil { t.Fatalf("Navigate: %v", err) }
	setStage("validate original transport request metadata")
	if originalRequest == nil { t.Fatal("transport request was not captured") }
	if len(originalRequest.TransferEncoding) != 1 || originalRequest.TransferEncoding[0] != "chunked" { t.Errorf("transport TransferEncoding = %v", originalRequest.TransferEncoding) }
	if got := originalRequest.Form.Get("query"); got != "original-form" { t.Errorf("transport Form query = %q", got) }
	if got := originalRequest.PostForm.Get("body"); got != "original-post-form" { t.Errorf("transport PostForm body = %q", got) }
}

// Stage 808: OnRequest callbacks registered during dispatch join only later batches.
func TestPageOnRequestRegistrationDuringDispatchAppliesToNextResponse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = fmt.Fprintf(w, `<html><head><title>%s</title></head><body>ok</body></html>`, strings.TrimPrefix(r.URL.Path, "/"))
	}))
	defer server.Close()
	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }

	var events []string
	var registerOnce sync.Once
	page.OnRequest(func(request *http.Request, _ *http.Response) {
		events = append(events, "first:"+request.URL.Path)
		registerOnce.Do(func() {
			page.OnRequest(func(laterRequest *http.Request, _ *http.Response) {
				events = append(events, "late:"+laterRequest.URL.Path)
			})
		})
	})
	page.OnRequest(func(request *http.Request, _ *http.Response) {
		events = append(events, "second:"+request.URL.Path)
	})

	if err := page.Navigate(context.Background(), server.URL+"/one"); err != nil { t.Fatalf("first Navigate: %v", err) }
	wantFirst := []string{"first:/one", "second:/one"}
	if fmt.Sprint(events) != fmt.Sprint(wantFirst) { t.Fatalf("first dispatch events = %v, want %v", events, wantFirst) }

	events = nil
	if err := page.Navigate(context.Background(), server.URL+"/two"); err != nil { t.Fatalf("second Navigate: %v", err) }
	wantSecond := []string{"first:/two", "second:/two", "late:/two"}
	if fmt.Sprint(events) != fmt.Sprint(wantSecond) { t.Fatalf("second dispatch events = %v, want %v", events, wantSecond) }
}

// Stage 809: multipart form metadata is isolated while file backing storage remains readable.
func TestPageOnRequestMultipartFormSnapshotsAreIsolated(t *testing.T) {
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	if err := writer.WriteField("field", "original-value"); err != nil { t.Fatal(err) }
	fileWriter, err := writer.CreateFormFile("upload", "original.txt")
	if err != nil { t.Fatal(err) }
	if _, err := fileWriter.Write([]byte("original file bytes")); err != nil { t.Fatal(err) }
	if err := writer.Close(); err != nil { t.Fatal(err) }
	form, err := multipart.NewReader(bytes.NewReader(body.Bytes()), writer.Boundary()).ReadForm(1 << 20)
	if err != nil { t.Fatal(err) }
	defer form.RemoveAll()

	var originalRequest *http.Request
	transport := pageTestRoundTripperFunc(func(request *http.Request) (*http.Response, error) {
		request.MultipartForm = form
		originalRequest = request
		return &http.Response{StatusCode: http.StatusOK, Status: "200 OK", Header: make(http.Header), Body: io.NopCloser(strings.NewReader(`<html><head><title>multipart snapshot</title></head><body>ok</body></html>`)), ContentLength: -1, Request: request}, nil
	})
	browser, err := New(WithHTTPClient(&http.Client{Transport: transport}))
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }

	var firstForm *multipart.Form
	page.OnRequest(func(request *http.Request, _ *http.Response) {
		firstForm = request.MultipartForm
		request.MultipartForm.Value["field"][0] = "mutated-value"
		request.MultipartForm.Value["new"] = []string{"observer-only"}
		file := request.MultipartForm.File["upload"][0]
		file.Filename = "mutated.txt"
		file.Size = 1
		file.Header.Set("Content-Type", "application/x-mutated")
		request.MultipartForm.File["upload"][0] = nil
	})
	page.OnRequest(func(request *http.Request, _ *http.Response) {
		got := request.MultipartForm
		if got == firstForm { t.Error("observers share MultipartForm pointer") }
		if value := got.Value["field"][0]; value != "original-value" { t.Errorf("Value[field] = %q", value) }
		if _, ok := got.Value["new"]; ok { t.Error("second observer saw added multipart value") }
		file := got.File["upload"][0]
		if file == nil { t.Fatal("second observer file header is nil") }
		if file.Filename != "original.txt" { t.Errorf("Filename = %q", file.Filename) }
		if file.Size != int64(len("original file bytes")) { t.Errorf("Size = %d", file.Size) }
		if got := file.Header.Get("Content-Type"); got != "application/octet-stream" { t.Errorf("Content-Type = %q", got) }
		opened, err := file.Open()
		if err != nil { t.Fatalf("FileHeader.Open: %v", err) }
		data, readErr := io.ReadAll(opened)
		closeErr := opened.Close()
		if readErr != nil { t.Errorf("read uploaded file: %v", readErr) }
		if closeErr != nil { t.Errorf("close uploaded file: %v", closeErr) }
		if string(data) != "original file bytes" { t.Errorf("uploaded file bytes = %q", data) }
	})

	if err := page.Navigate(context.Background(), "http://multipart-snapshot.test/upload"); err != nil { t.Fatalf("Navigate: %v", err) }
	if originalRequest == nil || originalRequest.MultipartForm == nil { t.Fatal("transport multipart form was not retained") }
	if got := originalRequest.MultipartForm.Value["field"][0]; got != "original-value" { t.Errorf("transport Value[field] = %q", got) }
	if got := originalRequest.MultipartForm.File["upload"][0].Filename; got != "original.txt" { t.Errorf("transport Filename = %q", got) }
	if got := originalRequest.MultipartForm.File["upload"][0].Header.Get("Content-Type"); got != "application/octet-stream" { t.Errorf("transport Content-Type = %q", got) }
}

// Stage 810: a reentrant newer navigation stops the superseded request dispatch.
func TestPageOnRequestReentrantNavigationSupersedesDispatch(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = fmt.Fprintf(w, `<html><head><title>%s</title></head><body>ok</body></html>`, strings.TrimPrefix(r.URL.Path, "/"))
	}))
	defer server.Close()
	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }

	var events []string
	didReenter := false
	var nestedErr error
	page.OnRequest(func(request *http.Request, _ *http.Response) {
		events = append(events, "first:"+request.URL.Path)
		if !didReenter {
			didReenter = true
			nestedErr = page.Navigate(context.Background(), server.URL+"/new")
		}
	})
	page.OnRequest(func(request *http.Request, _ *http.Response) {
		events = append(events, "second:"+request.URL.Path)
	})

	outerErr := page.Navigate(context.Background(), server.URL+"/old")
	if nestedErr != nil { t.Fatalf("nested Navigate: %v", nestedErr) }
	if outerErr == nil || !strings.Contains(outerErr.Error(), "navigation superseded by a newer navigation") {
		t.Fatalf("outer Navigate error = %v, want superseded navigation error", outerErr)
	}
	wantEvents := []string{"first:/old", "first:/new", "second:/new"}
	if fmt.Sprint(events) != fmt.Sprint(wantEvents) { t.Fatalf("callback events = %v, want %v", events, wantEvents) }
	if got, err := page.Title(); err != nil || got != "new" { t.Fatalf("Title() = %q, err = %v; want new", got, err) }
	if got := page.URL(); got != server.URL+"/new" { t.Errorf("URL() = %q, want %q", got, server.URL+"/new") }
}

// Stage 811: OnRequest panics are reported and isolated only when opted in.
func TestPageOnRequestPanicReportingContinuesDispatch(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, `<html><head><title>panic handling</title></head><body>ok</body></html>`)
	}))
	defer server.Close()
	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }

	var observers []string
	var reported []string
	lateHandlerCalls := 0
	page.OnRequest(func(*http.Request, *http.Response) {
		observers = append(observers, "panic-one")
		panic("observer failure one")
	})
	page.OnRequest(func(*http.Request, *http.Response) {
		observers = append(observers, "panic-two")
		panic("observer failure two")
	})
	page.OnRequest(func(*http.Request, *http.Response) { observers = append(observers, "after-panics") })
	page.OnRequestError(func(request *http.Request, callbackErr error) {
		reported = append(reported, request.URL.Path+":"+callbackErr.Error())
		if len(reported) == 1 {
			page.OnRequestError(func(*http.Request, error) { lateHandlerCalls++ })
		}
	})

	if err := page.Navigate(context.Background(), server.URL+"/panic"); err != nil { t.Fatalf("Navigate: %v", err) }
	wantObservers := []string{"panic-one", "panic-two", "after-panics"}
	if fmt.Sprint(observers) != fmt.Sprint(wantObservers) { t.Fatalf("observers = %v, want %v", observers, wantObservers) }
	if len(reported) != 2 { t.Fatalf("reported panic count = %d, want 2: %v", len(reported), reported) }
	for _, message := range reported {
		if !strings.Contains(message, "/panic:goheadless: OnRequest callback panicked:") { t.Errorf("reported error lacks request context: %q", message) }
	}
	if lateHandlerCalls != 0 { t.Errorf("late error handler calls = %d, want 0 for current dispatch", lateHandlerCalls) }

	// The handler registered from the first error callback joins the next
	// request's error-handler snapshot, and handles both observer panics.
	if err := page.Navigate(context.Background(), server.URL+"/panic-next"); err != nil {
		t.Fatalf("second Navigate: %v", err)
	}
	if lateHandlerCalls != 2 {
		t.Errorf("late error handler calls after next dispatch = %d, want 2", lateHandlerCalls)
	}
}

func TestPageOnRequestPanicPropagatesWithoutErrorHandler(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, `<html><head><title>panic propagation</title></head><body>ok</body></html>`)
	}))
	defer server.Close()
	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }
	page.OnRequest(func(*http.Request, *http.Response) { panic("unhandled observer panic") })

	var recovered any
	func() {
		defer func() { recovered = recover() }()
		_ = page.Navigate(context.Background(), server.URL+"/panic")
	}()
	if recovered != "unhandled observer panic" { t.Fatalf("recovered panic = %v, want original panic value", recovered) }
}

func TestPageOnRequestErrorHandlerPanicPropagates(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, `<html><head><title>error handler panic</title></head><body>ok</body></html>`)
	}))
	defer server.Close()
	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }
	page.OnRequest(func(*http.Request, *http.Response) { panic("observer panic") })
	page.OnRequestError(func(*http.Request, error) { panic("error handler panic") })

	var recovered any
	func() {
		defer func() { recovered = recover() }()
		_ = page.Navigate(context.Background(), server.URL+"/panic")
	}()
	if recovered != "error handler panic" { t.Fatalf("recovered panic = %v, want error handler panic", recovered) }
}

// Stage 812: an error handler that navigates stops the stale error-handler batch.
func TestPageOnRequestErrorHandlerReentrantNavigationStopsStaleDispatch(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = fmt.Fprintf(w, `<html><head><title>%s</title></head><body>ok</body></html>`, strings.TrimPrefix(r.URL.Path, "/"))
	}))
	defer server.Close()
	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }

	var events []string
	var nestedErr error
	page.OnRequest(func(request *http.Request, _ *http.Response) {
		events = append(events, "observer-one:"+request.URL.Path)
		if request.URL.Path == "/old" { panic("old response observer panic") }
	})
	page.OnRequest(func(request *http.Request, _ *http.Response) { events = append(events, "observer-two:"+request.URL.Path) })
	page.OnRequestError(func(request *http.Request, _ error) {
		events = append(events, "error-one:"+request.URL.Path)
		if request.URL.Path == "/old" { nestedErr = page.Navigate(context.Background(), server.URL+"/new") }
	})
	page.OnRequestError(func(request *http.Request, _ error) { events = append(events, "error-two:"+request.URL.Path) })

	outerErr := page.Navigate(context.Background(), server.URL+"/old")
	if nestedErr != nil { t.Fatalf("nested Navigate: %v", nestedErr) }
	if outerErr == nil || !strings.Contains(outerErr.Error(), "navigation superseded by a newer navigation") {
		t.Fatalf("outer Navigate error = %v, want superseded navigation error", outerErr)
	}
	wantEvents := []string{"observer-one:/old", "error-one:/old", "observer-one:/new", "observer-two:/new"}
	if fmt.Sprint(events) != fmt.Sprint(wantEvents) { t.Fatalf("events = %v, want %v", events, wantEvents) }
	if got, err := page.Title(); err != nil || got != "new" { t.Fatalf("Title() = %q, err = %v; want new", got, err) }
}

// Stage 813: each OnRequestError handler receives its own request snapshot.
func TestPageOnRequestErrorHandlerRequestSnapshotsAreIsolated(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, `<html><head><title>error request snapshots</title></head><body>ok</body></html>`)
	}))
	defer server.Close()
	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }

	page.OnRequest(func(request *http.Request, _ *http.Response) {
		request.Form = url.Values{"form": {"original"}}
		request.PostForm = url.Values{"post": {"original"}}
		request.MultipartForm = &multipart.Form{Value: url.Values{"multi": {"original"}}}
		panic("trigger error handlers")
	})
	var firstHandlerRequest *http.Request
	page.OnRequestError(func(request *http.Request, _ error) {
		firstHandlerRequest = request
		request.URL.Path = "/mutated"
		request.Header.Set("X-Error-Handler", "mutated")
		request.TransferEncoding = append(request.TransferEncoding, "mutated")
		request.Form["form"][0] = "mutated"
		request.PostForm["post"][0] = "mutated"
		request.MultipartForm.Value["multi"][0] = "mutated"
	})
	page.OnRequestError(func(request *http.Request, _ error) {
		if request == firstHandlerRequest { t.Error("error handlers share the same request pointer") }
		if got := request.URL.Path; got != "/error-snapshots" { t.Errorf("URL.Path = %q", got) }
		if got := request.Header.Get("X-Error-Handler"); got != "" { t.Errorf("X-Error-Handler = %q", got) }
		if len(request.TransferEncoding) != 0 { t.Errorf("TransferEncoding = %v", request.TransferEncoding) }
		if got := request.Form.Get("form"); got != "original" { t.Errorf("Form[form] = %q", got) }
		if got := request.PostForm.Get("post"); got != "original" { t.Errorf("PostForm[post] = %q", got) }
		if got := request.MultipartForm.Value["multi"][0]; got != "original" { t.Errorf("MultipartForm.Value[multi] = %q", got) }
	})

	if err := page.Navigate(context.Background(), server.URL+"/error-snapshots"); err != nil { t.Fatalf("Navigate: %v", err) }
}

// Stage 814: redirected external scripts keep request/response snapshots aligned.
func TestPageExternalScriptRedirectOnRequestSnapshotsAreIndependent(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, `<html><body><p id="target">before</p><script src="/redirect.js"></script></body></html>`)
	})
	mux.HandleFunc("/redirect.js", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/actual.js", http.StatusFound)
	})
	mux.HandleFunc("/actual.js", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/javascript")
		_, _ = io.WriteString(w, `document.getElementById("target").textContent = "redirected";`)
	})
	server := httptest.NewServer(mux)
	defer server.Close()

	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }

	var callbackPaths []string
	page.OnRequest(func(request *http.Request, response *http.Response) {
		if request.URL.Path == "/" { return }
		if response.Request == nil || response.Request.URL == nil {
			t.Errorf("script response.Request is nil")
			return
		}
		callbackPaths = append(callbackPaths, request.URL.Path+"|"+response.Request.URL.Path)
		if request.URL.Path != "/actual.js" || response.Request.URL.Path != "/actual.js" {
			t.Errorf("redirect callback request/response paths = %q/%q, want /actual.js", request.URL.Path, response.Request.URL.Path)
		}
		oneByte := make([]byte, 1)
		if _, err := response.Body.Read(oneByte); err != nil && err != io.EOF {
			t.Errorf("first observer read: %v", err)
		}
		if err := response.Body.Close(); err != nil { t.Errorf("first observer close: %v", err) }
	})
	page.OnRequest(func(request *http.Request, response *http.Response) {
		if request.URL.Path == "/" { return }
		body, err := io.ReadAll(response.Body)
		if err != nil { t.Errorf("second observer read: %v", err) }
		if !strings.Contains(string(body), "redirected") {
			t.Errorf("second observer body = %q, want redirected script source", body)
		}
	})
	if err := page.Navigate(context.Background(), server.URL); err != nil { t.Fatalf("Navigate: %v", err) }
	if len(callbackPaths) != 1 || callbackPaths[0] != "/actual.js|/actual.js" {
		t.Fatalf("script callback paths = %v, want [/actual.js|/actual.js]", callbackPaths)
	}
	if got := page.Document().GetElementByID("target").TextContent(); got != "redirected" {
		t.Fatalf("script result = %q, want redirected", got)
	}
}

type pageCloseTrackingRoundTripper struct {
	base   http.RoundTripper
	mu     sync.Mutex
	closes map[string]int
}

func (rt *pageCloseTrackingRoundTripper) RoundTrip(request *http.Request) (*http.Response, error) {
	response, err := rt.base.RoundTrip(request)
	if err != nil { return nil, err }
	if response.Body == nil { return response, nil }
	original := response.Body
	response.Body = &pageCloseTrackingBody{
		ReadCloser: original,
		onClose: func() {
			rt.mu.Lock()
			rt.closes[request.URL.Path]++
			rt.mu.Unlock()
		},
	}
	return response, nil
}

type pageCloseTrackingBody struct {
	io.ReadCloser
	onClose func()
}

func (body *pageCloseTrackingBody) Close() error {
	err := body.ReadCloser.Close()
	body.onClose()
	return err
}

// Stage 814: callback panics still release both document and external-script bodies.
func TestPageExternalScriptResponseBodyClosesWhenOnRequestPanics(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, `<html><body><script src="/app.js"></script></body></html>`)
	})
	mux.HandleFunc("/app.js", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, `window.scriptExecuted = true;`)
	})
	server := httptest.NewServer(mux)
	defer server.Close()

	tracker := &pageCloseTrackingRoundTripper{base: http.DefaultTransport, closes: make(map[string]int)}
	client := &http.Client{Transport: tracker}
	browser, err := New(WithHTTPClient(client))
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }
	page.OnRequest(func(request *http.Request, _ *http.Response) {
		if request.URL.Path == "/app.js" { panic("script observer panic") }
	})

	var recovered any
	func() {
		defer func() { recovered = recover() }()
		_ = page.Navigate(context.Background(), server.URL)
	}()
	if recovered != "script observer panic" {
		t.Fatalf("recovered panic = %v, want script observer panic", recovered)
	}
	tracker.mu.Lock()
	defer tracker.mu.Unlock()
	if tracker.closes["/"] != 1 { t.Errorf("document response close count = %d, want 1", tracker.closes["/"]) }
	if tracker.closes["/app.js"] != 1 { t.Errorf("script response close count = %d, want 1", tracker.closes["/app.js"]) }
}

// Stage 815: external script HTTP errors are observable but do not commit candidates.
func TestPageExternalScriptHTTPErrorPreservesPreviousDocument(t *testing.T) {
	navigationCount := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, request *http.Request) {
		switch request.URL.Path {
		case "/":
			navigationCount++
			if navigationCount == 1 {
				_, _ = io.WriteString(w, `<html><head><title>previous</title></head><body><p id="target">stable</p></body></html>`)
				return
			}
			_, _ = io.WriteString(w, `<html><head><title>candidate</title></head><body><p id="target">unchanged</p><script src="/missing.js"></script></body></html>`)
		case "/missing.js":
			w.WriteHeader(http.StatusNotFound)
			_, _ = io.WriteString(w, `document.getElementById("target").textContent = "must-not-run";`)
		default:
			http.NotFound(w, request)
		}
	}))
	defer server.Close()

	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }

	loadCalls := 0
	page.OnLoad(func(*Page) { loadCalls++ })
	var scriptStatus int
	var scriptBody string
	page.OnRequest(func(request *http.Request, response *http.Response) {
		if request.URL.Path != "/missing.js" { return }
		scriptStatus = response.StatusCode
		body, readErr := io.ReadAll(response.Body)
		if readErr != nil { t.Errorf("read failed script response: %v", readErr) }
		scriptBody = string(body)
	})

	if err := page.Navigate(context.Background(), server.URL); err != nil {
		t.Fatalf("initial Navigate: %v", err)
	}
	if loadCalls != 1 { t.Fatalf("initial OnLoad calls = %d, want 1", loadCalls) }

	err = page.Navigate(context.Background(), server.URL)
	if err == nil || !strings.Contains(err.Error(), "load script") || !strings.Contains(err.Error(), "unexpected HTTP status 404") {
		t.Fatalf("failed script Navigate error = %v, want contextual 404 script-load error", err)
	}
	if scriptStatus != http.StatusNotFound { t.Fatalf("OnRequest script status = %d, want 404", scriptStatus) }
	if !strings.Contains(scriptBody, "must-not-run") { t.Fatalf("OnRequest script body = %q, want error response body", scriptBody) }
	if got := page.Document().Title(); got != "previous" {
		t.Fatalf("document title after script HTTP error = %q, want previous", got)
	}
	if got := page.Document().GetElementByID("target").TextContent(); got != "stable" {
		t.Fatalf("previous document target = %q, want stable", got)
	}
	if loadCalls != 1 { t.Fatalf("OnLoad calls after failed candidate = %d, want 1", loadCalls) }
}
// Stage 816: failed candidate scripts do not leak buffered DOM change notifications.
func TestPageScriptFailureDoesNotNotifyCandidateChangesOrRunLaterScripts(t *testing.T) {
	navigationCount := 0
	lateScriptRequests := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, request *http.Request) {
		if request.URL.Path == "/missing.js" {
			w.WriteHeader(http.StatusNotFound)
			_, _ = io.WriteString(w, "window.failedScriptLoaded = true;")
			return
		}
		if request.URL.Path == "/late.js" {
			lateScriptRequests++
			_, _ = io.WriteString(w, "window.lateScriptRan = true;")
			return
		}
		navigationCount++
		if navigationCount == 1 {
			_, _ = io.WriteString(w, `<html><head><title>previous</title></head><body><p id="target">stable</p></body></html>`)
			return
		}
		_, _ = io.WriteString(w, `<html><head><title>candidate</title></head><body><p id="target">before</p><script>document.getElementById("target").textContent = "mutated-before-failure";</script><script src="/missing.js"></script><script src="/late.js"></script></body></html>`)
	}))
	defer server.Close()

	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }

	changeCalls := 0
	loadCalls := 0
	page.OnChange(func(*Document) { changeCalls++ })
	page.OnLoad(func(*Page) { loadCalls++ })
	if err := page.Navigate(context.Background(), server.URL); err != nil { t.Fatalf("initial Navigate: %v", err) }
	if changeCalls != 0 { t.Fatalf("initial OnChange calls = %d, want 0", changeCalls) }
	if loadCalls != 1 { t.Fatalf("initial OnLoad calls = %d, want 1", loadCalls) }

	err = page.Navigate(context.Background(), server.URL)
	if err == nil || !strings.Contains(err.Error(), "load script") { t.Fatalf("Navigate error = %v, want external script load failure", err) }
	if got := page.Document().Title(); got != "previous" { t.Fatalf("active document title = %q, want previous", got) }
	if got := page.Document().GetElementByID("target").TextContent(); got != "stable" { t.Fatalf("active document target = %q, want stable", got) }
	if changeCalls != 0 { t.Fatalf("OnChange calls after failed candidate = %d, want 0", changeCalls) }
	if loadCalls != 1 { t.Fatalf("OnLoad calls after failed candidate = %d, want 1", loadCalls) }
	if lateScriptRequests != 0 { t.Fatalf("later external script requests = %d, want 0", lateScriptRequests) }
}

// Stage 817: detached JavaScript element references remain reusable after removal.
func TestPageEvalDOMRemoveAndReinsertRetainedNode(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, `<html><body><div id="target">before</div></body></html>`)
	}))
	defer server.Close()
	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }
	changes := 0
	page.OnChange(func(*Document) { changes++ })
	if err := page.Navigate(context.Background(), server.URL); err != nil { t.Fatal(err) }
	if changes != 0 { t.Fatalf("initial OnChange calls = %d, want 0", changes) }

	value, err := page.Eval(context.Background(), `
		globalThis.retainedNode = document.getElementById("target");
		retainedNode.remove();
		globalThis.absentAfterRemoval =
			document.getElementById("target") === null &&
			document.querySelector("#target") === null &&
			document.querySelectorAll("#target").length === 0;
		document.body.appendChild(retainedNode);
		retainedNode.textContent = "reinserted";
		globalThis.presentAfterReinsert =
			document.getElementById("target") === retainedNode &&
			document.querySelector("#target") === retainedNode;
		absentAfterRemoval && presentAfterReinsert;
	`)
	if err != nil { t.Fatalf("Eval remove/reinsert: %v", err) }
	if value != true { t.Fatalf("remove/reinsert result = %#v, want true", value) }
	if got := page.Document().GetElementByID("target").TextContent(); got != "reinserted" {
		t.Fatalf("reinserted node text = %q, want reinserted", got)
	}
	if changes != 3 { t.Fatalf("OnChange calls = %d, want 3 mutations (remove, append, text)", changes) }
}

// Stage 817: mutations preceding a JavaScript exception remain observable.
func TestPageEvalPartialDOMMutationsNotifyAfterScriptException(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, `<html><body><div id="target">before</div></body></html>`)
	}))
	defer server.Close()
	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }
	if err := page.Navigate(context.Background(), server.URL); err != nil { t.Fatal(err) }

	changes := 0
	page.OnChange(func(doc *Document) {
		changes++
		target := doc.GetElementByID("target")
		if target == nil { t.Error("OnChange target is missing"); return }
		if got, ok := target.GetAttribute("data-first"); !ok || got != "applied" {
			t.Errorf("OnChange observed data-first = %q, %v; want applied, true", got, ok)
		}
		if got := target.TextContent(); got != "after-error" {
			t.Errorf("OnChange observed text = %q, want final after-error state", got)
		}
	})

	_, err = page.Eval(context.Background(), `
		const target = document.getElementById("target");
		target.setAttribute("data-first", "applied");
		target.textContent = "after-error";
		throw new Error("stop after mutations");
	`)
	if err == nil || !strings.Contains(err.Error(), "stop after mutations") {
		t.Fatalf("Eval error = %v, want script exception", err)
	}
	if changes != 2 { t.Fatalf("OnChange calls = %d, want 2 committed mutations", changes) }
	target := page.Document().GetElementByID("target")
	if got, ok := target.GetAttribute("data-first"); !ok || got != "applied" {
		t.Fatalf("final data-first = %q, %v; want applied, true", got, ok)
	}
	if got := target.TextContent(); got != "after-error" {
		t.Fatalf("final target text = %q, want after-error", got)
	}
}

// Stage 818: Element.Remove must emit exactly one DOM change notification.
func TestPageEvalElementRemoveNotifiesOnce(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, `<html><body><div id="parent"><p id="child">remove me</p></div></body></html>`)
	}))
	defer server.Close()
	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }
	if err := page.Navigate(context.Background(), server.URL); err != nil { t.Fatal(err) }
	changes := 0
	page.OnChange(func(*Document) { changes++ })
	if _, err := page.Eval(context.Background(), `document.getElementById("child").remove()`); err != nil { t.Fatal(err) }
	if changes != 1 { t.Fatalf("OnChange calls for one remove = %d, want 1", changes) }
	if page.Document().GetElementByID("child") != nil { t.Fatal("removed child remains in document") }
}

// Stage 818: moving children between parents must leave a coherent tree and notify once per move.
func TestPageAppendAndPrependMoveChildrenOnce(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, `<html><body><div id="left"><i id="a">A</i><i id="b">B</i></div><div id="right"><i id="c">C</i></div></body></html>`)
	}))
	defer server.Close()
	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }
	if err := page.Navigate(context.Background(), server.URL); err != nil { t.Fatal(err) }
	changes := 0
	page.OnChange(func(*Document) { changes++ })
	doc := page.Document()
	left, right := doc.GetElementByID("left"), doc.GetElementByID("right")
	if err := right.AppendChild(doc.GetElementByID("a")); err != nil { t.Fatal(err) }
	if err := right.PrependChild(doc.GetElementByID("b")); err != nil { t.Fatal(err) }
	if changes != 2 { t.Fatalf("OnChange calls for two moves = %d, want 2", changes) }
	if doc.GetElementByID("a").node.Parent != right.node || doc.GetElementByID("b").node.Parent != right.node {
		t.Fatal("moved nodes do not belong to right parent")
	}
	if got := right.TextContent(); got != "BCA" { t.Fatalf("right text = %q, want BCA", got) }
	if got := left.TextContent(); got != "" { t.Fatalf("left text = %q, want empty", got) }
}

// Stage 818: replacement and innerHTML must detach old references and expose new nodes.
func TestPageReplaceChildAndInnerHTMLReferences(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, `<html><body><div id="host"><p id="old">old</p></div></body></html>`)
	}))
	defer server.Close()
	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }
	if err := page.Navigate(context.Background(), server.URL); err != nil { t.Fatal(err) }
	changes := 0
	page.OnChange(func(*Document) { changes++ })
	doc := page.Document()
	host, old := doc.GetElementByID("host"), doc.GetElementByID("old")
	replacement, err := doc.CreateElement("section")
	if err != nil { t.Fatal(err) }
	if err := replacement.SetAttribute("id", "replacement"); err != nil { t.Fatal(err) }
	if err := replacement.SetTextContent("new"); err != nil { t.Fatal(err) }
	if err := host.ReplaceChild(replacement, old); err != nil { t.Fatal(err) }
	if old.node.Parent != nil { t.Fatal("replaced node is still attached") }
	if doc.GetElementByID("old") != nil || doc.GetElementByID("replacement") == nil || doc.GetElementByID("replacement").node != replacement.node {
		t.Fatal("replaceChild query results are inconsistent")
	}
	if err := host.SetInnerHTML(`<article id="fresh">fresh</article>`); err != nil { t.Fatal(err) }
	if changes != 2 { t.Fatalf("OnChange calls for replace and innerHTML = %d, want 2", changes) }
	if replacement.node.Parent != nil { t.Fatal("innerHTML replacement left old child attached") }
	if doc.GetElementByID("replacement") != nil { t.Fatal("replaced node remains queryable") }
	fresh := doc.GetElementByID("fresh")
	if fresh == nil || fresh.TextContent() != "fresh" { t.Fatal("new innerHTML node is missing or has wrong text") }
	if replacement.TextContent() != "new" || old.TextContent() != "old" {
		t.Fatal("detached element references did not retain their own content")
	}
}

// Stage 818: invalid cyclic and cross-document insertions must not mutate either tree.
func TestElementInvalidInsertionIsAtomic(t *testing.T) {
	first, err := parseDocument(strings.NewReader(`<html><body><div id="parent"><span id="child"></span></div></body></html>`))
	if err != nil { t.Fatal(err) }
	second, err := parseDocument(strings.NewReader(`<html><body><div id="foreign"></div></body></html>`))
	if err != nil { t.Fatal(err) }
	parent := first.GetElementByID("parent")
	child := first.GetElementByID("child")
	foreign := second.GetElementByID("foreign")
	changes := 0
	first.onChange = func() { changes++ }
	if err := child.AppendChild(parent); err == nil { t.Fatal("cyclic insertion unexpectedly succeeded") }
	if err := parent.AppendChild(foreign); err == nil { t.Fatal("cross-document insertion unexpectedly succeeded") }
	if changes != 0 { t.Fatalf("OnChange calls after invalid insertions = %d, want 0", changes) }
	if got := parent.QuerySelector("#child"); got == nil || got.node != child.node { t.Fatal("cycle rejection changed first document tree") }
	if got := second.GetElementByID("foreign"); got == nil || got.node != foreign.node { t.Fatal("cross-document rejection changed second document tree") }
}

// Stage 819: unchanged text and fragment content must not emit DOM changes.
func TestElementSameTextAndInnerHTMLAreNoOps(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body><div id="text">same</div><div id="html"><b>same</b></div></body></html>`))
	if err != nil { t.Fatal(err) }
	changes := 0
	doc.onChange = func() { changes++ }
	textElement, htmlElement := doc.GetElementByID("text"), doc.GetElementByID("html")
	if err := textElement.SetTextContent("same"); err != nil { t.Fatal(err) }
	if err := htmlElement.SetInnerHTML(`<b>same</b>`); err != nil { t.Fatal(err) }
	if changes != 0 { t.Fatalf("no-op text/innerHTML changes = %d, want 0", changes) }
	if err := textElement.SetTextContent("changed"); err != nil { t.Fatal(err) }
	if err := htmlElement.SetInnerHTML(`<i>changed</i>`); err != nil { t.Fatal(err) }
	if changes != 2 { t.Fatalf("real text/innerHTML changes = %d, want 2", changes) }
}

// Stage 819: DOMTokenList no-ops must preserve original class formatting and avoid notifications.
func TestDOMTokenListNoOpsPreserveClassFormatting(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body><div id="target" class="  alpha   beta "></div></body></html>`))
	if err != nil { t.Fatal(err) }
	element := doc.GetElementByID("target")
	list := element.ClassList()
	original, _ := element.GetAttribute("class")
	changes := 0
	doc.onChange = func() { changes++ }

	if err := list.Add("alpha"); err != nil { t.Fatal(err) }
	if err := list.Remove("missing"); err != nil { t.Fatal(err) }
	if _, err := list.Toggle("alpha", true); err != nil { t.Fatal(err) }
	if _, err := list.Toggle("missing", false); err != nil { t.Fatal(err) }
	if _, err := list.Replace("missing", "gamma"); err != nil { t.Fatal(err) }
	got, _ := element.GetAttribute("class")
	if got != original { t.Fatalf("class after no-op token operations = %q, want original %q", got, original) }
	if changes != 0 { t.Fatalf("no-op token operations emitted %d changes, want 0", changes) }

	if err := list.Add("gamma"); err != nil { t.Fatal(err) }
	if changes != 1 { t.Fatalf("one real token addition emitted %d changes, want 1", changes) }
	if got, _ := element.GetAttribute("class"); got != "alpha beta gamma" {
		t.Fatalf("class after real addition = %q, want normalized token serialization", got)
	}
}

// Stage 819: invalid token batches must not partially mutate class or notify.
func TestDOMTokenListInvalidBatchIsAtomic(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body><div id="target" class="alpha beta"></div></body></html>`))
	if err != nil { t.Fatal(err) }
	element := doc.GetElementByID("target")
	list := element.ClassList()
	original, _ := element.GetAttribute("class")
	changes := 0
	doc.onChange = func() { changes++ }

	if err := list.Add("gamma", "bad token"); err == nil { t.Fatal("invalid Add batch unexpectedly succeeded") }
	if err := list.Remove("alpha", ""); err == nil { t.Fatal("invalid Remove batch unexpectedly succeeded") }
	got, _ := element.GetAttribute("class")
	if got != original { t.Fatalf("class after invalid batch = %q, want %q", got, original) }
	if changes != 0 { t.Fatalf("invalid token batches emitted %d changes, want 0", changes) }
}

// Stage 820: classList is a stable live view of the class attribute.
func TestPageEvalClassListAndClassNameStaySynchronized(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, `<html><body><div id="target" class="alpha"></div></body></html>`)
	}))
	defer server.Close()
	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }
	if err := page.Navigate(context.Background(), server.URL); err != nil { t.Fatal(err) }

	value, err := page.Eval(context.Background(), `
		const el = document.getElementById("target");
		const list = el.classList;
		const stable = list === el.classList;
		el.className = "beta gamma";
		const reflected = list.contains("beta") && !list.contains("alpha") &&
			el.getAttribute("class") === "beta gamma";
		list.add("delta");
		const added = el.className === "beta gamma delta" &&
			el.getAttribute("class") === "beta gamma delta";
		list.remove("gamma");
		const removed = el.className === "beta delta";
		list.toggle("epsilon");
		const toggled = el.className === "beta delta epsilon";
		const undefinedForce = list.toggle("epsilon", undefined) === false &&
			!list.contains("epsilon");
		list.toggle("epsilon");
		stable && reflected && added && removed && toggled && undefinedForce &&
			list.length === 3 && list.item(0) === "beta";
	`)
	if err != nil { t.Fatalf("Eval classList synchronization: %v", err) }
	if value != true { t.Fatalf("classList synchronization result = %#v, want true", value) }
	if page.Document().GetElementByID("target") == nil || len(page.Document().GetElementsByClassName("beta delta epsilon")) != 1 {
		t.Fatal("Go selectors did not observe JavaScript classList mutations")
	}
}

// Stage 820: id/class mutations are immediately reflected by selector APIs.
func TestPageEvalAttributeMutationUpdatesSelectors(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, `<html><body><div id="before" class="old"></div></body></html>`)
	}))
	defer server.Close()
	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }
	if err := page.Navigate(context.Background(), server.URL); err != nil { t.Fatal(err) }

	value, err := page.Eval(context.Background(), `
		const el = document.getElementById("before");
		el.setAttribute("ID", "after");
		el.setAttribute("CLASS", "fresh");
		document.getElementById("after") === el &&
			document.querySelector("#after") === el && document.querySelector(".fresh") === el &&
			document.querySelector("#before") === null &&
			el.getAttribute("Id") === "after" &&
			el.getAttribute("class") === "fresh";
	`)
	if err != nil { t.Fatalf("Eval attribute reflection: %v", err) }
	if value != true { t.Fatalf("attribute reflection result = %#v, want true", value) }
	if page.Document().GetElementByID("after") == nil || len(page.Document().GetElementsByClassName("fresh")) != 1 {
		t.Fatal("Go selectors did not observe JavaScript attribute mutations")
	}
}

// Stage 820: invalid attribute names must surface as JavaScript errors.
func TestPageEvalInvalidSetAttributeReturnsError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, `<html><body><div id="target"></div></body></html>`)
	}))
	defer server.Close()
	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }
	if err := page.Navigate(context.Background(), server.URL); err != nil { t.Fatal(err) }

	_, err = page.Eval(context.Background(), `document.getElementById("target").setAttribute("bad name", "value")`)
	if err == nil { t.Fatal("invalid setAttribute unexpectedly succeeded") }
	if page.Document().GetElementByID("target").HasAttribute("bad name") {
		t.Fatal("invalid attribute was added despite JavaScript error")
	}
}

// Stage 821: DOMTokenList methods reject omitted required arguments before mutation.
func TestPageEvalClassListRequiredArguments(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, `<html><body><div id="target" class="alpha"></div></body></html>`)
	}))
	defer server.Close()
	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }
	if err := page.Navigate(context.Background(), server.URL); err != nil { t.Fatal(err) }

	changes := 0
	page.OnChange(func(*Document) { changes++ })
	value, err := page.Eval(context.Background(), `(() => {
		const list = document.getElementById("target").classList;
		const expectTypeError = fn => {
			try { fn(); return false; }
			catch (error) { return error instanceof TypeError; }
		};
		return expectTypeError(() => list.contains()) &&
			expectTypeError(() => list.toggle()) &&
			expectTypeError(() => list.replace("alpha")) &&
			expectTypeError(() => list.item()) &&
			list.value === "alpha";
	})()`)
	if err != nil { t.Fatalf("Eval missing classList arguments: %v", err) }
	if value != true { t.Fatalf("missing-argument result = %#v, want true", value) }
	if changes != 0 { t.Fatalf("missing required arguments emitted %d changes, want 0", changes) }

	value, err = page.Eval(context.Background(), `(() => {
		const list = document.getElementById("target").classList;
		list.add();
		list.remove();
		return list.value === "alpha";
	})()`)
	if err != nil { t.Fatalf("zero-argument add/remove: %v", err) }
	if value != true { t.Fatalf("zero-argument add/remove result = %#v, want true", value) }
	if changes != 0 { t.Fatalf("zero-argument add/remove emitted %d changes, want 0", changes) }

	value, err = page.Eval(context.Background(), `document.getElementById("target").classList.toggle("alpha", undefined)`)
	if err != nil { t.Fatalf("toggle with undefined force: %v", err) }
	if value != false { t.Fatalf("toggle with undefined force = %#v, want false", value) }
	if got, _ := page.Document().GetElementByID("target").GetAttribute("class"); got != "" {
		t.Fatalf("class after toggle with undefined force = %q, want empty", got)
	}
}

// Stage 822: bridged Element methods reject omitted required arguments.
func TestPageEvalElementMethodsRequireArguments(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, `<html><body><main id="root"><div id="target"></div></main></body></html>`)
	}))
	defer server.Close()
	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }
	if err := page.Navigate(context.Background(), server.URL); err != nil { t.Fatal(err) }

	changes := 0
	page.OnChange(func(*Document) { changes++ })
	value, err := page.Eval(context.Background(), `(() => {
		const el = document.getElementById("target");
		const expectTypeError = fn => {
			try { fn(); return false; }
			catch (error) { return error instanceof TypeError; }
		};
		return expectTypeError(() => el.appendChild()) &&
			expectTypeError(() => el.removeChild()) &&
			expectTypeError(() => el.getAttribute()) &&
			expectTypeError(() => el.hasAttribute()) &&
			expectTypeError(() => el.setAttribute("probe")) &&
			expectTypeError(() => el.removeAttribute()) &&
			expectTypeError(() => el.querySelector()) &&
			expectTypeError(() => el.querySelectorAll()) &&
			expectTypeError(() => el.getElementsByTagName()) &&
			expectTypeError(() => el.getElementsByClassName()) &&
			el.childElementCount === 0 &&
			!el.hasAttribute("probe");
	})()`)
	if err != nil { t.Fatalf("Eval missing Element arguments: %v", err) }
	if value != true { t.Fatalf("missing-argument result = %#v, want true", value) }
	if changes != 0 { t.Fatalf("missing required Element arguments emitted %d changes, want 0", changes) }

	value, err = page.Eval(context.Background(), `(() => {
		const el = document.getElementById("target");
		el.remove();
		return document.getElementById("target") === null;
	})()`)
	if err != nil { t.Fatalf("zero-argument Element.remove(): %v", err) }
	if value != true { t.Fatalf("Element.remove() result = %#v, want true", value) }
}

// Stage 823: Document methods reject omitted required arguments.
func TestPageEvalDocumentMethodsRequireArguments(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, `<html><body><div id="target"></div></body></html>`)
	}))
	defer server.Close()
	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }
	if err := page.Navigate(context.Background(), server.URL); err != nil { t.Fatal(err) }

	changes := 0
	page.OnChange(func(*Document) { changes++ })
	value, err := page.Eval(context.Background(), `(() => {
		const expectTypeError = fn => {
			try { fn(); return false; }
			catch (error) { return error instanceof TypeError; }
		};
		return expectTypeError(() => document.createElement()) &&
			expectTypeError(() => document.getElementById()) &&
			expectTypeError(() => document.querySelector()) &&
			expectTypeError(() => document.querySelectorAll()) &&
			expectTypeError(() => document.getElementsByTagName()) &&
			expectTypeError(() => document.getElementsByClassName()) &&
			document.body.childElementCount === 1 &&
			document.getElementById("target") !== null;
	})()`)
	if err != nil { t.Fatalf("Eval missing Document arguments: %v", err) }
	if value != true { t.Fatalf("missing-argument result = %#v, want true", value) }
	if changes != 0 { t.Fatalf("missing required Document arguments emitted %d changes, want 0", changes) }

	value, err = page.Eval(context.Background(), `(() => {
		const created = document.createElement("section");
		return created.tagName === "SECTION" && document.getElementById("target") !== null;
	})()`)
	if err != nil { t.Fatalf("valid Document.createElement: %v", err) }
	if value != true { t.Fatalf("valid createElement result = %#v, want true", value) }
	if changes != 0 { t.Fatalf("detached createElement emitted %d changes, want 0", changes) }
}

// Stage 824: child mutation methods reject values that are not bridge Elements.
func TestPageEvalElementChildMethodsValidateArguments(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, `<html><body><main id="root"><div id="existing"></div></main></body></html>`)
	}))
	defer server.Close()
	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }
	if err := page.Navigate(context.Background(), server.URL); err != nil { t.Fatal(err) }

	changes := 0
	page.OnChange(func(*Document) { changes++ })
	value, err := page.Eval(context.Background(), `(() => {
		const root = document.getElementById("root");
		const expectTypeError = fn => {
			try { fn(); return false; }
			catch (error) { return error instanceof TypeError; }
		};
		const invalid = [
			() => root.appendChild(null),
			() => root.appendChild(undefined),
			() => root.appendChild("child"),
			() => root.appendChild(42),
			() => root.appendChild({}),
			() => root.appendChild(true),
			() => root.appendChild(Symbol("child")),
			() => root.appendChild(() => {}),
			() => root.removeChild(null),
			() => root.removeChild(undefined),
			() => root.removeChild("child"),
			() => root.removeChild({}),
			() => root.removeChild(false),
			() => root.removeChild(Symbol("child")),
			() => root.removeChild(() => {}),
		];
		return invalid.every(expectTypeError) &&
			root.childElementCount === 1 &&
			root.firstElementChild.id === "existing";
	})()`)
	if err != nil { t.Fatalf("Eval invalid child values: %v", err) }
	if value != true { t.Fatalf("invalid child argument result = %#v, want true", value) }
	if changes != 0 { t.Fatalf("invalid child arguments emitted %d changes, want 0", changes) }

	value, err = page.Eval(context.Background(), `(() => {
		const root = document.getElementById("root");
		const child = document.createElement("section");
		child.id = "new-child";
		const appended = root.appendChild(child);
		const appendPreservedIdentity = appended === child && root.lastElementChild === child;
		const removed = root.removeChild(child);
		return appendPreservedIdentity && removed === child &&
			root.childElementCount === 1 && document.getElementById("new-child") === null;
	})()`)
	if err != nil { t.Fatalf("valid appendChild/removeChild: %v", err) }
	if value != true { t.Fatalf("valid child operation result = %#v, want true", value) }
	if changes != 2 { t.Fatalf("valid append/remove emitted %d changes, want 2", changes) }
}

// Stage 825: expose validated prependChild and replaceChild operations to JavaScript.
func TestPageEvalElementPrependAndReplaceChild(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, `<html><body><main id="root"><div id="existing"></div></main></body></html>`)
	}))
	defer server.Close()
	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }
	if err := page.Navigate(context.Background(), server.URL); err != nil { t.Fatal(err) }

	changes := 0
	page.OnChange(func(*Document) { changes++ })
	value, err := page.Eval(context.Background(), `(() => {
		const root = document.getElementById("root");
		const expectTypeError = fn => {
			try { fn(); return false; }
			catch (error) { return error instanceof TypeError; }
		};
		const invalid = [
			() => root.prependChild(),
			() => root.prependChild(null),
			() => root.prependChild(undefined),
			() => root.prependChild(true),
			() => root.prependChild(Symbol("child")),
			() => root.prependChild(() => {}),
			() => root.replaceChild(document.createElement("i")),
			() => root.replaceChild({}, root.firstElementChild),
			() => root.replaceChild(null, root.firstElementChild),
			() => root.replaceChild(Symbol("child"), root.firstElementChild),
			() => root.replaceChild(() => {}, root.firstElementChild),
			() => root.replaceChild(document.createElement("i"), null),
			() => root.replaceChild(document.createElement("i"), undefined),
			() => root.replaceChild(document.createElement("i"), "child"),
			() => root.replaceChild(document.createElement("i"), true),
			() => root.replaceChild(document.createElement("i"), Symbol("child")),
			() => root.replaceChild(document.createElement("i"), () => {}),
		];
		if (!invalid.every(expectTypeError) ||
			root.childElementCount !== 1 ||
			root.firstElementChild.id !== "existing") return false;
		const first = document.createElement("section");
		first.id = "first";
		const prepended = root.prependChild(first);
		const replacement = document.createElement("article");
		replacement.id = "replacement";
		const oldChild = root.firstElementChild.nextElementSibling;
		const replaced = root.replaceChild(replacement, oldChild);
		const detached = document.createElement("aside");
		let rejectedDetachedOldChild = false;
		try { root.replaceChild(first, detached); }
		catch (_) { rejectedDetachedOldChild = true; }
		return prepended === first && replaced === oldChild &&
			root.children.length === 2 &&
			root.children[0] === first && root.children[1] === replacement &&
			rejectedDetachedOldChild && root.children[1] === replacement;
	})()`)
	if err != nil { t.Fatalf("Eval prependChild/replaceChild: %v", err) }
	if value != true { t.Fatalf("prepend/replace result = %#v, want true", value) }
	if changes != 2 { t.Fatalf("successful prepend/replace emitted %d changes, want 2", changes) }
}

// Stage 826: expose Element.matches and Element.closest to page JavaScript.
func TestPageEvalElementMatchesAndClosest(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, `<html><body><section id="ancestor" class="container"><div id="target" class="leaf active"></div></section></body></html>`)
	}))
	defer server.Close()
	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }
	if err := page.Navigate(context.Background(), server.URL); err != nil { t.Fatal(err) }

	value, err := page.Eval(context.Background(), `(() => {
		const target = document.getElementById("target");
		const ancestor = document.getElementById("ancestor");
		const expectTypeError = fn => {
			try { fn(); return false; }
			catch (error) { return error instanceof TypeError; }
		};
		return expectTypeError(() => target.matches()) &&
			expectTypeError(() => target.closest()) &&
			target.matches(".leaf") === true &&
			target.matches("section") === false &&
			target.closest(".leaf") === target &&
			target.closest("section") === ancestor &&
			target.closest(".missing") === null;
	})()`)
	if err != nil { t.Fatalf("Eval matches/closest: %v", err) }
	if value != true { t.Fatalf("matches/closest result = %#v, want true", value) }
}

// Stage 827: expose Element.textContent and Element.innerHTML as live accessors.
func TestPageEvalElementTextContentAndInnerHTML(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, `<html><body><main id="root"><span>old</span></main></body></html>`)
	}))
	defer server.Close()
	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }
	if err := page.Navigate(context.Background(), server.URL); err != nil { t.Fatal(err) }

	changes := 0
	page.OnChange(func(*Document) { changes++ })
	value, err := page.Eval(context.Background(), `(() => {
		const root = document.getElementById("root");
		const initialText = root.textContent === "old";
		root.textContent = "<b>literal</b>";
		const literalText = root.textContent === "<b>literal</b>" &&
			root.children.length === 0 && root.innerHTML === "&lt;b&gt;literal&lt;/b&gt;";
		root.textContent = "<b>literal</b>";
		const textNoOp = root.textContent === "<b>literal</b>";
		root.innerHTML = "<strong id='parsed'>parsed</strong><i>tail</i>";
		const parsedMarkup = root.children.length === 2 &&
			root.querySelector("#parsed") === root.firstElementChild &&
			root.textContent === "parsedtail";
		root.innerHTML = "<strong id='parsed'>parsed</strong><i>tail</i>";
		const htmlNoOp = root.children.length === 2;
		return initialText && literalText && textNoOp && parsedMarkup && htmlNoOp &&
			root.innerHTML === "<strong id=\"parsed\">parsed</strong><i>tail</i>";
	})()`)
	if err != nil { t.Fatalf("Eval textContent/innerHTML: %v", err) }
	if value != true { t.Fatalf("content accessor result = %#v, want true", value) }
	if changes != 2 { t.Fatalf("content writes emitted %d changes, want 2", changes) }
}

// Stage 828: id and className properties stay synchronized with attributes and classList.
func TestPageEvalElementIDAndClassNameAccessors(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, `<html><body><div id="before" class="old"></div></body></html>`)
	}))
	defer server.Close()
	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }
	if err := page.Navigate(context.Background(), server.URL); err != nil { t.Fatal(err) }

	changes := 0
	page.OnChange(func(*Document) { changes++ })
	value, err := page.Eval(context.Background(), `(() => {
		const element = document.getElementById("before");
		const initial = element.id === "before" && element.className === "old";
		element.id = "after";
		element.className = "new active";
		const reflected = element.getAttribute("id") === "after" &&
			element.getAttribute("class") === "new active" &&
			document.querySelector("#after") === element &&
			element.classList.contains("active");
		element.id = "after";
		element.className = "new active";
		const noOp = element.id === "after" && element.className === "new active";
		element.removeAttribute("id");
		element.removeAttribute("class");
		const removed = element.id === "" && element.className === "" &&
			!element.classList.contains("active");
		return initial && reflected && noOp && removed;
	})()`)
	if err != nil { t.Fatalf("Eval id/className accessors: %v", err) }
	if value != true { t.Fatalf("id/className result = %#v, want true", value) }
	if changes != 4 { t.Fatalf("id/className operations emitted %d changes, want 4", changes) }
}

 // Stage 834: a document retained across navigation must be detached from the active Page.
func TestPageDetachedDocumentDoesNotAffectActiveLifecycle(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/first":
			_, _ = w.Write([]byte(`<html><body><p id="target">first</p></body></html>`))
		case "/second":
			_, _ = w.Write([]byte(`<html><body><p id="target">second</p></body></html>`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }
	if err := page.Navigate(context.Background(), server.URL+"/first"); err != nil { t.Fatal(err) }
	oldDocument := page.Document()
	if oldDocument == nil { t.Fatal("first navigation did not install a document") }

	changes := 0
	page.OnChange(func(document *Document) {
		changes++
		if document != page.Document() { t.Error("active Page notified an observer with a detached document") }
	})
	if err := page.Navigate(context.Background(), server.URL+"/second"); err != nil { t.Fatal(err) }
	activeDocument := page.Document()
	if activeDocument == nil || activeDocument == oldDocument { t.Fatal("navigation did not replace the active document") }
	if changes != 0 { t.Fatalf("navigation emitted %d mutation notifications, want 0", changes) }

	oldTarget := oldDocument.GetElementByID("target")
	if oldTarget == nil { t.Fatal("detached document lost its existing DOM tree") }
	if err := oldTarget.SetTextContent("detached mutation"); err != nil { t.Fatalf("mutate detached document: %v", err) }
	if changes != 0 { t.Fatalf("detached mutation emitted %d active-page notifications, want 0", changes) }
	if got := oldDocument.GetElementByID("target").TextContent(); got != "detached mutation" {
		t.Fatalf("detached document text = %q, want detached mutation", got)
	}
	if got := activeDocument.GetElementByID("target").TextContent(); got != "second" {
		t.Fatalf("active document text = %q, want second", got)
	}

	if err := activeDocument.GetElementByID("target").SetTextContent("active mutation"); err != nil {
		t.Fatalf("mutate active document: %v", err)
	}
	if changes != 1 { t.Fatalf("active mutation notifications = %d, want 1", changes) }
}

 // Stage 835: one DOM node must have one stable wrapper identity within a Page Realm.
func TestPageEvalDOMBridgePreservesElementIdentity(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, `<html><body><main id="root"><span id="target">value</span></main></body></html>`)
	}))
	defer server.Close()
	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }
	if err := page.Navigate(context.Background(), server.URL); err != nil { t.Fatal(err) }

	value, err := page.Eval(context.Background(), `(() => {
		const target = document.getElementById("target");
		const byDocumentQuery = document.querySelector("#target");
		const byElementQuery = document.getElementById("root").querySelector("#target");
		const byChildren = document.getElementById("root").children[0];
		const byTag = document.getElementsByTagName("span")[0];
		return target === byDocumentQuery &&
			target === byElementQuery &&
			target === byChildren &&
			target === byTag &&
			document.querySelector("#root") === document.getElementById("root");
	})()`)
	if err != nil { t.Fatalf("Eval DOM wrapper identity: %v", err) }
	if value != true { t.Fatalf("DOM wrapper identity = %#v, want true", value) }
}

 // Stage 837: Promise jobs drain before Page.Eval returns, including nested jobs.
func TestPageEvalDrainsPromiseJobsBeforeReturning(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, `<html><body></body></html>`)
	}))
	defer server.Close()
	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }
	if err := page.Navigate(context.Background(), server.URL); err != nil { t.Fatal(err) }

	if _, err := page.Eval(context.Background(), `globalThis.promiseOrder = ["sync"];
		Promise.resolve().then(() => {
			promiseOrder.push("first");
			Promise.resolve().then(() => promiseOrder.push("nested"));
		});
		undefined`); err != nil {
		t.Fatalf("schedule Promise jobs: %v", err)
	}
	value, err := page.Eval(context.Background(), `promiseOrder.join(",")`)
	if err != nil { t.Fatalf("read Promise job order: %v", err) }
	if got, want := fmt.Sprint(value), "sync,first,nested"; got != want {
		t.Fatalf("Promise job order = %q, want %q", got, want)
	}
}


func TestBrowserConcurrentCloseWaitsForCleanup(t *testing.T) {
	var stageMu sync.Mutex
	stage := "starting"
	setStage := func(next string) {
		stageMu.Lock()
		stage = next
		stageMu.Unlock()
	}
	watchdogDone := make(chan struct{})
	defer close(watchdogDone)
	go func() {
		select {
		case <-watchdogDone:
		case <-time.After(4 * time.Second):
			stageMu.Lock()
			stalledAt := stage
			stageMu.Unlock()
			t.Errorf("TestBrowserConcurrentCloseWaitsForCleanup exceeded 4s at stage %q; goroutines:\n%s", stalledAt, pageTestGoroutineDump())
		}
	}()
	setStage("create browser")
	browser, err := New()
	if err != nil {
		t.Fatal(err)
	}
	// Keep cleanup bounded and register it immediately after Browser creation,
	// so even a NewPage failure cannot leak Browser-owned resources.
	var unlockPageOnce sync.Once
	pageLockHeld := false
	var page *Page
	unlockPage := func() {
		if !pageLockHeld || page == nil {
			return
		}
		unlockPageOnce.Do(func() {
			pageLockHeld = false
			page.jsMu.Unlock()
		})
	}
	defer func() {
		setStage("deferred Browser.Close cleanup")
		closed := make(chan struct{})
		go func() {
			_ = browser.Close()
			close(closed)
		}()
		select {
		case <-closed:
		case <-time.After(time.Second):
			t.Errorf("deferred Browser.Close cleanup did not finish within 1s; goroutines:\n%s", pageTestGoroutineDump())
		}
	}()

	setStage("create page")
	page, err = browser.NewPage()
	if err != nil {
		t.Fatal(err)
	}
	// Register after Browser cleanup so LIFO defer order releases the
	// deliberately held page lock before Browser.Close runs.
	defer unlockPage()

	// Hold the page lock so Browser.Close can publish its closed state but
	// cannot finish closing its managed Page.
	setStage("acquire page.jsMu")
	lockDeadline := time.Now().Add(time.Second)
	for !page.jsMu.TryLock() {
		if time.Now().After(lockDeadline) {
			t.Fatalf("could not acquire page state lock within 1s before Browser.Close; goroutines:\n%s", pageTestGoroutineDump())
		}
		time.Sleep(time.Millisecond)
	}
	pageLockHeld = true
	setStage("start first Browser.Close")
	firstClose := make(chan error, 1)
	go func() { firstClose <- browser.Close() }()

	setStage("wait for Browser.closed publication")
	deadline := time.Now().Add(time.Second)
	for {
		if !browser.mu.TryLock() {
			if time.Now().After(deadline) {
				unlockPage()
				t.Fatalf("could not inspect Browser close state within 1s; browser mutex remained locked; goroutines:\n%s", pageTestGoroutineDump())
			}
			time.Sleep(time.Millisecond)
			continue
		}
		closed := browser.closed
		browser.mu.Unlock()
		if closed {
			break
		}
		if time.Now().After(deadline) {
			unlockPage()
			t.Fatalf("first Browser.Close did not mark the Browser closed within 1s; goroutines:\n%s", pageTestGoroutineDump())
		}
		time.Sleep(time.Millisecond)
	}

	setStage("start and verify second Browser.Close waits")
	secondClose := make(chan error, 1)
	go func() { secondClose <- browser.Close() }()
	select {
	case err := <-secondClose:
		unlockPage()
		t.Fatalf("concurrent Browser.Close returned before cleanup completed: %v", err)
	case <-time.After(50 * time.Millisecond):
	}

	setStage("release page.jsMu and wait for both Browser.Close calls")
	unlockPage()
	for name, result := range map[string]<-chan error{
		"first Browser.Close": firstClose,
		"second Browser.Close": secondClose,
	} {
		select {
		case err := <-result:
			if err != nil {
				t.Errorf("%s: %v", name, err)
			}
		case <-time.After(time.Second):
			t.Errorf("%s did not finish within 1s after the page lock was released; goroutines:\n%s", name, pageTestGoroutineDump())
		}
	}

	setStage("verify Eval rejects closed page")
	if _, err := page.Eval(context.Background(), "1 + 1"); err == nil || !strings.Contains(err.Error(), "page is closed") {
		t.Fatalf("Eval after Browser.Close error = %v, want page closed", err)
	}
	setStage("finished")
}

// TestBrowserCloseCancelsInFlightNavigation verifies Browser.Close cancels
// page-owned navigation work and leaves no registered pages behind.
func TestBrowserCloseCancelsInFlightNavigation(t *testing.T) {
	bodyStarted := make(chan struct{})
	handlerCanceled := make(chan struct{})
	var startedOnce sync.Once
	var canceledOnce sync.Once
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, "<html><body>")
		if flusher, ok := w.(http.Flusher); ok {
			flusher.Flush()
		}
		startedOnce.Do(func() { close(bodyStarted) })
		<-r.Context().Done()
		canceledOnce.Do(func() { close(handlerCanceled) })
	}))
	defer server.Close()

	browser, err := New()
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	page, err := browser.NewPage()
	if err != nil {
		t.Fatalf("NewPage: %v", err)
	}

	navigationResult := make(chan error, 1)
	go func() {
		navigationResult <- page.Navigate(context.Background(), server.URL)
	}()
	select {
	case <-bodyStarted:
	case <-time.After(3 * time.Second):
		_ = browser.Close()
		t.Fatal("navigation response body did not start")
	}

	if err := browser.Close(); err != nil {
		t.Fatalf("Browser.Close: %v", err)
	}
	select {
	case err := <-navigationResult:
		if err == nil {
			t.Fatal("navigation succeeded after Browser.Close")
		}
	case <-time.After(3 * time.Second):
		t.Fatal("in-flight navigation did not return after Browser.Close")
	}
	select {
	case <-handlerCanceled:
	case <-time.After(3 * time.Second):
		t.Fatal("HTTP handler did not observe cancellation after Browser.Close")
	}

	browser.mu.Lock()
	remainingPages := len(browser.pages)
	browser.mu.Unlock()
	if remainingPages != 0 {
		t.Fatalf("registered pages after Browser.Close = %d, want 0", remainingPages)
	}
	if err := page.Close(); err != nil {
		t.Fatalf("repeated Page.Close after Browser.Close: %v", err)
	}
}

func TestBrowserCloseClosesPageRuntimeOwner(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, "<html><body><script>globalThis.active = true;</script></body></html>")
	}))
	defer server.Close()

	browser, err := New()
	if err != nil {
		t.Fatal(err)
	}
	page, err := browser.NewPage()
	if err != nil {
		t.Fatal(err)
	}
	if err := page.Navigate(context.Background(), server.URL); err != nil {
		t.Fatal(err)
	}
	page.jsMu.Lock()
	owner := page.jsOwner
	page.jsMu.Unlock()
	if owner == nil {
		t.Fatal("navigation did not publish a Runtime owner")
	}

	if err := browser.Close(); err != nil {
		t.Fatalf("close browser: %v", err)
	}
	select {
	case <-owner.done:
	case <-time.After(time.Second):
		t.Fatal("Browser.Close did not stop the page Runtime owner")
	}
	if _, err := page.Eval(context.Background(), "1 + 1"); err == nil || !strings.Contains(err.Error(), "page is closed") {
		t.Fatalf("Eval after Browser.Close error = %v, want page closed", err)
	}
	if _, err := browser.NewPage(); err == nil || !strings.Contains(err.Error(), "browser is closed") {
		t.Fatalf("NewPage after Browser.Close error = %v, want browser closed", err)
	}
	if err := page.Close(); err != nil {
		t.Fatalf("repeated page close: %v", err)
	}
}


// TestBrowserCloseWaitsForConcurrentPageClose verifies that Browser.Close
// joins an already-running Page.Close instead of racing its final registry cleanup.
func TestBrowserCloseWaitsForConcurrentPageClose(t *testing.T) {
	browser, err := New()
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil {
		t.Fatalf("NewPage: %v", err)
	}

	page.jsMu.Lock()
	var unlockOnce sync.Once
	unlockPage := func() { unlockOnce.Do(page.jsMu.Unlock) }
	defer unlockPage()

	pageClose := make(chan error, 1)
	go func() { pageClose <- page.Close() }()

	deadline := time.Now().Add(time.Second)
	for {
		page.navigation.mu.Lock()
		closed := page.closed
		page.navigation.mu.Unlock()
		if closed {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("Page.Close did not publish its closed state")
		}
		time.Sleep(time.Millisecond)
	}

	browserClose := make(chan error, 1)
	go func() { browserClose <- browser.Close() }()
	select {
	case err := <-browserClose:
		t.Fatalf("Browser.Close returned before the in-progress Page.Close cleanup: %v", err)
	case <-time.After(50 * time.Millisecond):
	}

	unlockPage()
	for name, result := range map[string]<-chan error{
		"Page.Close": pageClose,
		"Browser.Close": browserClose,
	} {
		select {
		case err := <-result:
			if err != nil {
				t.Errorf("%s: %v", name, err)
			}
		case <-time.After(time.Second):
			t.Errorf("%s did not finish after releasing page.jsMu", name)
		}
	}

	if err := page.Close(); err != nil {
		t.Fatalf("repeated Page.Close: %v", err)
	}
	if _, err := browser.NewPage(); err == nil || !strings.Contains(err.Error(), "browser is closed") {
		t.Fatalf("NewPage after concurrent close error = %v, want browser closed", err)
	}
}
 
// TestAsyncCompletionDOMNotificationCanReenterPageEval verifies that DOM
// mutations from a completion-triggered Runtime callback are dispatched only
// after the owner finishes its checkpoint, allowing observers to re-enter Eval.
func TestAsyncCompletionDOMNotificationCanReenterPageEval(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, "<html><head><title>initial</title></head><body></body></html>")
	}))
	defer server.Close()

	browser, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil {
		t.Fatal(err)
	}
	defer page.Close()
	if err := page.Navigate(context.Background(), server.URL); err != nil {
		t.Fatal(err)
	}

	page.ownerMu.Lock()
	owner := page.jsOwner
	page.ownerMu.Unlock()
	page.jsMu.Lock()
	generation := page.jsGeneration
	page.jsMu.Unlock()
	if owner == nil {
		t.Fatal("Page has no Runtime owner")
	}

	result := make(chan any, 1)
	page.OnChange(func(*Document) {
		value, evalErr := page.Eval(context.Background(), "document.title")
		if evalErr != nil {
			result <- evalErr
			return
		}
		result <- value
	})

	if err := owner.enqueueNextHostCompletion(pageRuntimeHostCompletion{
		generation: generation,
		kind:       "async-completion-dom-mutation",
		apply: func(runtime *headlessjs.Runtime, _ any, _ error) {
			if _, runErr := runtime.RunString("document.title = 'completion-owner-change'"); runErr != nil {
				panic(runErr)
			}
		},
	}); err != nil {
		t.Fatalf("enqueue DOM-mutating completion: %v", err)
	}

	select {
	case got := <-result:
		if got != "completion-owner-change" {
			t.Fatalf("reentrant Eval result = %#v, want completion-owner-change", got)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("completion-triggered DOM notification did not dispatch outside the Runtime owner")
	}
}

func TestAsyncOwnerDOMNotificationCanReenterPageEval(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, "<html><head><title>initial</title></head><body></body></html>")
	}))
	defer server.Close()
	browser, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil {
		t.Fatal(err)
	}
	if err := page.Navigate(context.Background(), server.URL); err != nil {
		t.Fatal(err)
	}
	result := make(chan any, 1)
	page.OnChange(func(*Document) {
		value, err := page.Eval(context.Background(), "document.title")
		if err != nil {
			result <- err
			return
		}
		result <- value
	})
	page.jsMu.Lock()
	owner := page.jsOwner
	generation := page.jsGeneration
	page.jsMu.Unlock()
	if _, err := owner.doForGeneration(context.Background(), generation, func(runtime *headlessjs.Runtime) (any, error) {
		_, err := runtime.RunString("document.title = 'async-owner-change'")
		return nil, err
	}); err != nil {
		t.Fatalf("mutate DOM on Runtime owner: %v", err)
	}
	select {
	case got := <-result:
		if got != "async-owner-change" {
			t.Fatalf("reentrant Eval result = %#v, want async-owner-change", got)
		}
	case <-time.After(time.Second):
		t.Fatal("OnChange callback did not run outside the Runtime owner")
	}
}


func TestPageOwnerRunsQueuedMicrotaskAfterEvalReturns(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, "<html><head><title>initial</title></head><body></body></html>")
	}))
	defer server.Close()
	browser, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil {
		t.Fatal(err)
	}
	if err := page.Navigate(context.Background(), server.URL); err != nil {
		t.Fatal(err)
	}

	changed := make(chan struct{}, 1)
	page.OnChange(func(doc *Document) {
		if doc.Title() == "queued-after-eval" {
			select {
			case changed <- struct{}{}:
			default:
			}
		}
	})
	if _, err := page.Eval(context.Background(), "queueMicrotask(() => { document.title = 'queued-after-eval' })"); err != nil {
		t.Fatalf("queue microtask: %v", err)
	}
	select {
	case <-changed:
	case <-time.After(time.Second):
		t.Fatal("queued microtask did not run after Page.Eval returned")
	}
}


type emptyNavigationResourceFetcher struct{}

func (emptyNavigationResourceFetcher) Fetch(context.Context, ResourceRequest, int64, *ResourceBudget) (*ResourceResponse, error) {
	return nil, nil
}

func TestNavigateRejectsEmptyDocumentResourceResponse(t *testing.T) {
	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }
	page.pipeline.fetcher = emptyNavigationResourceFetcher{}

	err = page.Navigate(context.Background(), "https://example.test/")
	if !errors.Is(err, errResourceFetcherEmptyResponse) {
		t.Fatalf("Navigate error = %v, want errResourceFetcherEmptyResponse", err)
	}
}


func TestPageOnRequestRetainsFallbackWhenResponseRequestURLIsMissing(t *testing.T) {
	fallbackURL, err := url.Parse("https://example.test/fallback.js")
	if err != nil { t.Fatal(err) }
	page := &Page{navigation: navigationController{sequence: 1}}
	called := false
	page.onRequest = []func(*http.Request, *http.Response){func(request *http.Request, response *http.Response) {
		called = true
		if request.URL == nil || request.URL.String() != fallbackURL.String() {
			t.Errorf("OnRequest URL = %v, want %s", request.URL, fallbackURL)
		}
		if response.Request != request {
			t.Error("response.Request does not reference the observer request snapshot")
		}
		if response.Request == nil || response.Request.URL == nil || response.Request.URL.String() != fallbackURL.String() {
			t.Errorf("response request URL = %#v, want %s", response.Request, fallbackURL)
		}
	}}
	response := &http.Response{StatusCode: http.StatusOK, Request: &http.Request{Method: http.MethodGet}}
	page.notifyRequest(&http.Request{Method: http.MethodGet, URL: fallbackURL}, response, []byte("ok"), 1)
	if !called { t.Fatal("OnRequest callback was not invoked") }
}


func TestPageOnRequestRejectsMissingRequestURL(t *testing.T) {
	validURL, err := url.Parse("https://example.test/recovered.js")
	if err != nil { t.Fatal(err) }
	page := &Page{navigation: navigationController{sequence: 1}}
	calls := 0
	page.onRequest = []func(*http.Request, *http.Response){func(request *http.Request, response *http.Response) {
		calls++
		if request.URL == nil || request.URL.String() != validURL.String() {
			t.Errorf("OnRequest URL = %v, want %s", request.URL, validURL)
		}
		if response.Request != request {
			t.Error("response.Request does not reference the observer request snapshot")
		}
	}}
	page.notifyRequest(&http.Request{Method: http.MethodGet}, &http.Response{
		StatusCode: http.StatusOK,
		Request: &http.Request{Method: http.MethodGet, URL: validURL},
	}, []byte("recovered"), 1)
	if calls != 1 { t.Fatalf("OnRequest calls after URL recovery = %d, want 1", calls) }

	page.notifyRequest(&http.Request{Method: http.MethodGet}, &http.Response{
		StatusCode: http.StatusOK,
		Request: &http.Request{Method: http.MethodGet},
	}, []byte("unknown"), 1)
	if calls != 1 { t.Fatalf("OnRequest calls after both URLs are missing = %d, want 1", calls) }
}



// Stage 1044: incomplete response request metadata must not erase a known resource URL.
func TestResourceObserverRequestPreservesFallbackIdentity(t *testing.T) {
	fallbackURL, err := url.Parse("https://example.test/requested.css")
	if err != nil {
		t.Fatal(err)
	}
	finalURL, err := url.Parse("https://cdn.example.test/final.css")
	if err != nil {
		t.Fatal(err)
	}
	fallback := &http.Request{Method: http.MethodGet, URL: fallbackURL}
	for _, tc := range []struct {
		name string
		response *http.Response
		want *http.Request
	}{
		{
			name: "missing response request",
			response: &http.Response{},
			want: fallback,
		},
		{
			name: "response request without URL",
			response: &http.Response{Request: &http.Request{Method: http.MethodGet}},
			want: fallback,
		},
		{
			name: "complete response request",
			response: &http.Response{Request: &http.Request{Method: http.MethodGet, URL: finalURL}},
			want: &http.Request{Method: http.MethodGet, URL: finalURL},
		},
		{
			name: "nil response",
			want: fallback,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := resourceObserverRequest(fallback, tc.response, false)
			if got == nil || got.URL == nil {
				t.Fatalf("observer request = %#v, want URL %v", got, tc.want.URL)
			}
			if got.URL.String() != tc.want.URL.String() {
				t.Fatalf("observer URL = %q, want %q", got.URL, tc.want.URL)
			}
		})
	}
}

// Stage 1049: response snapshots recover request metadata from ResourceResponse.Request.
func TestResourceHTTPResponseSnapshotRecoversEmptyRequestHeaders(t *testing.T) {
	requestURL, err := url.Parse("https://example.test/resource.css")
	if err != nil { t.Fatal(err) }
	resourceRequest := ResourceRequest{
		URL: requestURL,
		Kind: ResourceKindStylesheet,
		Method: http.MethodGet,
		Header: http.Header{"Accept": []string{"text/css"}, "X-Resource": []string{"call-site"}},
	}
	responseRequest := &http.Request{
		Method: http.MethodGet,
		URL: cloneURL(requestURL),
		Header: make(http.Header),
	}
	resource := &ResourceResponse{
		Request: resourceRequest,
		FinalURL: cloneURL(requestURL),
		StatusCode: http.StatusOK,
		Header: http.Header{"Content-Type": []string{"text/css"}},
		Body: []byte("body"),
		Response: &http.Response{
			Request: responseRequest,
			Header: make(http.Header),
			Trailer: http.Header{"X-Trailer": []string{"preserved"}},
			TransferEncoding: []string{"chunked"},
		},
	}

	got := resourceHTTPResponseSnapshot(resource)
	if got.Request == nil {
		t.Fatal("snapshot request is nil")
	}
	if got.Request.Header.Get("Accept") != "text/css" || got.Request.Header.Get("X-Resource") != "call-site" {
		t.Fatalf("snapshot request headers = %#v, want ResourceResponse.Request headers", got.Request.Header)
	}
	if responseRequest.Header == nil || len(responseRequest.Header) != 0 {
		t.Fatal("snapshot normalization mutated the fetcher's response request")
	}
	if got.Header.Get("Content-Type") != "text/css" {
		t.Fatalf("snapshot response headers = %#v, want top-level resource headers", got.Header)
	}
	if got.Trailer.Get("X-Trailer") != "preserved" {
		t.Fatalf("snapshot trailer = %#v, want preserved trailer", got.Trailer)
	}
	if len(got.TransferEncoding) != 1 || got.TransferEncoding[0] != "chunked" {
		t.Fatalf("snapshot transfer encoding = %#v, want cloned transfer encoding", got.TransferEncoding)
	}
	got.Request.Header.Set("X-Resource", "mutated")
	if resourceRequest.Header.Get("X-Resource") != "call-site" {
		t.Fatal("snapshot header mutation changed the ResourceResponse request")
	}

	t.Run("does not restore headers when complete response metadata is empty", func(t *testing.T) {
		complete := &ResourceResponse{
			Request: resourceRequest,
			FinalURL: cloneURL(requestURL),
			StatusCode: http.StatusOK,
			Header: make(http.Header),
			Body: []byte("body"),
			ResponseRequestMetadataComplete: true,
			Response: &http.Response{
				Request: &http.Request{
					URL: cloneURL(requestURL),
					Header: make(http.Header),
				},
			},
		}
		snapshot := resourceHTTPResponseSnapshot(complete)
		if len(snapshot.Request.Header) != 0 {
			t.Fatalf("snapshot restored headers despite complete empty response metadata: %#v", snapshot.Request.Header)
		}
		if snapshot.Request.Method != "" {
			t.Fatalf("snapshot method = %q, want authoritative empty method (GET semantics)", snapshot.Request.Method)
		}
	})

	t.Run("preserves non-empty response request headers", func(t *testing.T) {
		explicit := &ResourceResponse{
			Request: resourceRequest,
			FinalURL: cloneURL(requestURL),
			StatusCode: http.StatusOK,
			Header: make(http.Header),
			Body: []byte("body"),
			Response: &http.Response{
				Request: &http.Request{
					Method: http.MethodGet,
					URL: cloneURL(requestURL),
					Header: http.Header{"X-Response-Request": []string{"explicit"}},
				},
			},
		}
		snapshot := resourceHTTPResponseSnapshot(explicit)
		if snapshot.Request.Header.Get("X-Response-Request") != "explicit" {
			t.Fatalf("snapshot request headers = %#v, want explicit response-request headers", snapshot.Request.Header)
		}
		if snapshot.Request.Header.Get("Accept") != "" {
			t.Fatalf("snapshot unexpectedly merged fallback headers into authoritative response headers: %#v", snapshot.Request.Header)
		}
	})
}

// Stage 1045: redirect-aware observer requests retain known method and headers.
func TestResourceObserverRequestPreservesFallbackMetadata(t *testing.T) {
	fallbackURL, err := url.Parse("https://example.test/requested.css")
	if err != nil { t.Fatal(err) }
	finalURL, err := url.Parse("https://cdn.example.test/final.css")
	if err != nil { t.Fatal(err) }
	fallback := &http.Request{
		Method: http.MethodGet,
		URL: fallbackURL,
		Header: http.Header{"Accept": []string{"text/css"}, "X-Resource": []string{"known"}},
	}

	t.Run("fills missing method and headers", func(t *testing.T) {
		responseRequest := &http.Request{URL: finalURL}
		got := resourceObserverRequest(fallback, &http.Response{Request: responseRequest}, false)
		if got == nil || got.URL == nil || got.URL.String() != finalURL.String() {
			t.Fatalf("observer URL = %#v, want %s", got, finalURL)
		}
		if got.Method != http.MethodGet {
			t.Fatalf("observer method = %q, want GET", got.Method)
		}
		if got.Header.Get("Accept") != "text/css" || got.Header.Get("X-Resource") != "known" {
			t.Fatalf("observer headers = %#v, want fallback headers", got.Header)
		}
		got.Header.Set("X-Resource", "mutated")
		if fallback.Header.Get("X-Resource") != "known" {
			t.Fatal("observer header mutation changed fallback request")
		}
		if responseRequest.Method != "" || responseRequest.Header != nil {
			t.Fatal("observer metadata merge mutated the fetcher's response request")
		}
	})

	t.Run("fills empty response headers", func(t *testing.T) {
		responseRequest := &http.Request{Method: http.MethodGet, URL: finalURL, Header: make(http.Header)}
		got := resourceObserverRequest(fallback, &http.Response{Request: responseRequest}, false)
		if got.Header.Get("Accept") != "text/css" || got.Header.Get("X-Resource") != "known" {
			t.Fatalf("observer headers = %#v, want fallback headers", got.Header)
		}
		if responseRequest.Header == nil || len(responseRequest.Header) != 0 {
			t.Fatal("observer metadata merge mutated empty fetcher headers")
		}
	})

	t.Run("keeps explicitly complete empty response metadata", func(t *testing.T) {
		responseRequest := &http.Request{URL: finalURL, Header: make(http.Header)}
		got := resourceObserverRequest(fallback, &http.Response{Request: responseRequest}, true)
		if len(got.Header) != 0 {
			t.Fatalf("observer headers = %#v, want intentionally empty complete response metadata", got.Header)
		}
		if got.Method != "" {
			t.Fatalf("observer method = %q, want authoritative empty method (GET semantics)", got.Method)
		}
		if len(responseRequest.Header) != 0 || responseRequest.Method != "" {
			t.Fatal("observer normalization mutated complete response request metadata")
		}
	})

	t.Run("keeps explicit response metadata", func(t *testing.T) {
		responseRequest := &http.Request{
			Method: http.MethodHead,
			URL: finalURL,
			Header: http.Header{"X-Resource": []string{"redirected"}},
		}
		got := resourceObserverRequest(fallback, &http.Response{Request: responseRequest}, false)
		if got.Method != http.MethodHead || got.Header.Get("X-Resource") != "redirected" {
			t.Fatalf("observer request metadata = method %q headers %#v, want response metadata", got.Method, got.Header)
		}
	})
}


type emptyMetadataResourceFetcher struct {
	mu sync.Mutex
	responses map[string][]byte
	requests []ResourceRequest
	responseRequestMetadataComplete bool
}

func (f *emptyMetadataResourceFetcher) Fetch(_ context.Context, request ResourceRequest, _ int64, budget *ResourceBudget) (*ResourceResponse, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.requests = append(f.requests, request)
	body, ok := f.responses[request.URL.Path]
	if !ok {
		return nil, fmt.Errorf("unexpected resource path %q", request.URL.Path)
	}
	if !budget.Reserve(int64(len(body))) {
		return nil, errResourceBudgetExceeded
	}
	finalURL := cloneURL(request.URL)
	return &ResourceResponse{
		Request: ResourceRequest{URL: cloneURL(request.URL)},
		FinalURL: finalURL,
		StatusCode: http.StatusOK,
		Header: make(http.Header),
		Body: append([]byte(nil), body...),
		ResponseRequestMetadataComplete: f.responseRequestMetadataComplete,
		Response: &http.Response{
			StatusCode: http.StatusOK,
			Header: make(http.Header),
			Request: &http.Request{URL: cloneURL(finalURL), Header: make(http.Header)},
		},
	}, nil
}

func TestPageOnRequestRecoversEmptyFetcherMetadataAcrossResourceKinds(t *testing.T) {
	baseURL, err := url.Parse("https://example.test/index.html")
	if err != nil { t.Fatal(err) }
	fetcher := &emptyMetadataResourceFetcher{responses: map[string][]byte{
		"/index.html": []byte(`<!doctype html><html><head><link rel="stylesheet" href="/site.css"></head><body><img src="/image.png"></body></html>`),
		"/site.css": []byte(`@import url("/import.css"); body { color: red; }`),
		"/import.css": []byte(`p { color: blue; }`),
		"/image.png": []byte("image bytes"),
	}}
	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }
	page.pipeline.fetcher = fetcher

	observed := make(map[string]*http.Request)
	page.OnRequest(func(request *http.Request, response *http.Response) {
		if request == nil || request.URL == nil {
			t.Error("OnRequest received request without URL")
			return
		}
		if request.Method != http.MethodGet {
			t.Errorf("OnRequest method for %s = %q, want GET", request.URL.Path, request.Method)
		}
		if response.Request != request {
			t.Errorf("response.Request for %s does not reference callback request", request.URL.Path)
		}
		observed[request.URL.Path] = request
	})

	if err := page.Navigate(context.Background(), baseURL.String()); err != nil {
		t.Fatal(err)
	}
	for path, wantAccept := range map[string]string{
		"/site.css": "text/css,*/*;q=0.1",
		"/import.css": "text/css,*/*;q=0.1",
		"/image.png": "image/avif,image/webp,image/apng,image/svg+xml,image/*,*/*;q=0.8",
	} {
		request := observed[path]
		if request == nil {
			t.Errorf("OnRequest did not observe %s", path)
			continue
		}
		if got := request.Header.Get("Accept"); got != wantAccept {
			t.Errorf("OnRequest Accept for %s = %q, want %q", path, got, wantAccept)
		}
	}
	if len(observed) != 4 {
		t.Errorf("observed resource paths = %v, want document plus stylesheet, CSS import, and image", observed)
	}

	fetcher.mu.Lock()
	defer fetcher.mu.Unlock()
	seenKinds := make(map[string]ResourceKind)
	for _, request := range fetcher.requests {
		if request.URL != nil { seenKinds[request.URL.Path] = request.Kind }
	}
	if seenKinds["/site.css"] != ResourceKindStylesheet ||
		seenKinds["/import.css"] != ResourceKindStylesheet ||
		seenKinds["/image.png"] != ResourceKindImage {
		t.Errorf("fetcher resource kinds = %#v, want stylesheet/import stylesheet/image", seenKinds)
	}
}

// Stage 1046: each OnRequest callback receives an independent request/response snapshot.
func TestPageOnRequestSnapshotsAreIsolatedBetweenCallbacks(t *testing.T) {
	resourceURL, err := url.Parse("https://example.test/assets/app.css")
	if err != nil { t.Fatal(err) }
	page := &Page{navigation: navigationController{sequence: 7}}
	request := &http.Request{
		Method: http.MethodGet,
		URL: resourceURL,
		Header: http.Header{"X-Request": []string{"original"}},
	}
	response := &http.Response{
		StatusCode: http.StatusOK,
		Header: http.Header{"X-Response": []string{"original"}},
		Trailer: http.Header{"X-Trailer": []string{"original"}},
	}
	body := []byte("original response body")
	calls := 0
	page.onRequest = []func(*http.Request, *http.Response){
		func(req *http.Request, resp *http.Response) {
			calls++
			if resp.Request != req { t.Error("first response.Request does not match its request snapshot") }
			req.URL.Path = "/mutated.css"
			req.Header.Set("X-Request", "mutated")
			resp.Header.Set("X-Response", "mutated")
			resp.Trailer.Set("X-Trailer", "mutated")
			read, readErr := io.ReadAll(resp.Body)
			if readErr != nil { t.Errorf("read first callback body: %v", readErr) }
			if string(read) != string(body) { t.Errorf("first callback body = %q, want original body", read) }
		},
		func(req *http.Request, resp *http.Response) {
			calls++
			if resp.Request != req { t.Error("second response.Request does not match its request snapshot") }
			if req.URL.Path != "/assets/app.css" { t.Errorf("second callback URL path = %q, want /assets/app.css", req.URL.Path) }
			if got := req.Header.Get("X-Request"); got != "original" { t.Errorf("second callback request header = %q, want original", got) }
			if got := resp.Header.Get("X-Response"); got != "original" { t.Errorf("second callback response header = %q, want original", got) }
			if got := resp.Trailer.Get("X-Trailer"); got != "original" { t.Errorf("second callback trailer = %q, want original", got) }
			read, readErr := io.ReadAll(resp.Body)
			if readErr != nil { t.Errorf("read second callback body: %v", readErr) }
			if string(read) != string(body) { t.Errorf("second callback body = %q, want original body", read) }
		},
	}
	page.notifyRequest(request, response, body, 7)
	if calls != 2 { t.Fatalf("OnRequest callback count = %d, want 2", calls) }
	if request.URL.Path != "/assets/app.css" { t.Errorf("source request URL was mutated: %q", request.URL.Path) }
	if got := request.Header.Get("X-Request"); got != "original" { t.Errorf("source request header = %q, want original", got) }
	if got := response.Header.Get("X-Response"); got != "original" { t.Errorf("source response header = %q, want original", got) }
	if got := response.Trailer.Get("X-Trailer"); got != "original" { t.Errorf("source response trailer = %q, want original", got) }
}


// Stage 1060: OnRequest callbacks receive independent replayable request-body readers.
func TestPageOnRequestReplayableRequestBodiesAreIsolated(t *testing.T) {
	const payload = "request body for observer callbacks"
	request := &http.Request{
		Method: http.MethodPost,
		URL: &url.URL{Scheme: "https", Host: "example.test", Path: "/submit"},
		Body: io.NopCloser(bytes.NewBufferString(payload)),
		GetBody: func() (io.ReadCloser, error) {
			return io.NopCloser(bytes.NewBufferString(payload)), nil
		},
	}
	page := &Page{navigation: navigationController{sequence: 7}}
	calls := 0
	page.onRequest = []func(*http.Request, *http.Response){
		func(req *http.Request, response *http.Response) {
			calls++
			if response.Request != req { t.Error("first response.Request does not reference its request snapshot") }
			body, err := io.ReadAll(req.Body)
			if err != nil { t.Errorf("read first request snapshot body: %v", err) }
			if string(body) != payload { t.Errorf("first request snapshot body = %q, want %q", body, payload) }
			if err := req.Body.Close(); err != nil { t.Errorf("close first request snapshot body: %v", err) }
		},
		func(req *http.Request, response *http.Response) {
			calls++
			if response.Request != req { t.Error("second response.Request does not reference its request snapshot") }
			body, err := io.ReadAll(req.Body)
			if err != nil { t.Errorf("read second request snapshot body: %v", err) }
			if string(body) != payload { t.Errorf("second request snapshot body = %q, want %q", body, payload) }
		},
	}
	page.notifyRequest(request, &http.Response{StatusCode: http.StatusOK}, nil, 7)
	if calls != 2 { t.Fatalf("OnRequest callback count = %d, want 2", calls) }
	originalBody, err := io.ReadAll(request.Body)
	if err != nil { t.Fatalf("read original request body: %v", err) }
	if string(originalBody) != payload { t.Errorf("original request body = %q, want %q", originalBody, payload) }
}

// Stage 1061: observer-owned request body readers are closed even after callback panics.
func TestPageOnRequestClosesReplayableBodyAfterPanic(t *testing.T) {
	closes := 0
	newBody := func() io.ReadCloser {
		return &pageCloseTrackingBody{
			ReadCloser: io.NopCloser(bytes.NewBufferString("observer body")),
			onClose: func() { closes++ },
		}
	}
	request := &http.Request{
		Method: http.MethodPost,
		URL: &url.URL{Scheme: "https", Host: "example.test", Path: "/submit"},
		Body: newBody(),
		GetBody: func() (io.ReadCloser, error) { return newBody(), nil },
	}
	page := &Page{navigation: navigationController{sequence: 9}}
	page.onRequest = []func(*http.Request, *http.Response){
		func(*http.Request, *http.Response) { panic("observer failure") },
	}
	reported := 0
	page.onRequestError = []func(*http.Request, error){
		func(_ *http.Request, err error) {
			if err == nil { t.Error("OnRequestError received a nil error") }
			reported++
		},
	}
	page.notifyRequest(request, &http.Response{StatusCode: http.StatusOK}, []byte("response"), 9)
	if closes != 2 {
		t.Errorf("observer request body close count = %d, want 2 (OnRequest and OnRequestError snapshots)", closes)
	}
	if reported != 1 {
		t.Errorf("OnRequestError callback count = %d, want 1", reported)
	}
	_ = request.Body.Close()
}

// Stage 1061: failed GetBody replay must not transfer ownership of the source stream.
func TestPageOnRequestKeepsSourceBodyOpenWhenReplayFails(t *testing.T) {
	closes := 0
	requestBody := &pageCloseTrackingBody{
		ReadCloser: io.NopCloser(bytes.NewBufferString("one-shot")),
		onClose: func() { closes++ },
	}
	request := &http.Request{
		Method: http.MethodPost,
		URL: &url.URL{Scheme: "https", Host: "example.test", Path: "/submit"},
		Body: requestBody,
		GetBody: func() (io.ReadCloser, error) { return nil, errors.New("cannot replay") },
	}
	page := &Page{navigation: navigationController{sequence: 10}}
	page.onRequest = []func(*http.Request, *http.Response){
		func(snapshot *http.Request, _ *http.Response) {
			if snapshot.Body != requestBody { t.Error("failed replay unexpectedly replaced source body") }
		},
	}
	page.notifyRequest(request, &http.Response{StatusCode: http.StatusOK}, []byte("response"), 10)
	if closes != 0 {
		t.Errorf("source request body was closed by observer cleanup %d times", closes)
	}
	_ = requestBody.Close()
}

// Stage 1062: request snapshots are released when an OnRequestError handler panics.
func TestPageOnRequestErrorPanicClosesReplayableRequestSnapshots(t *testing.T) {
	closes := 0
	newBody := func() io.ReadCloser {
		return &pageCloseTrackingBody{
			ReadCloser: io.NopCloser(bytes.NewBufferString("observer body")),
			onClose: func() { closes++ },
		}
	}
	request := &http.Request{
		Method: http.MethodPost,
		URL: &url.URL{Scheme: "https", Host: "example.test", Path: "/submit"},
		Body: newBody(),
		GetBody: func() (io.ReadCloser, error) { return newBody(), nil },
	}
	page := &Page{navigation: navigationController{sequence: 11}}
	page.onRequest = []func(*http.Request, *http.Response){
		func(*http.Request, *http.Response) { panic("observer failure") },
	}
	page.onRequestError = []func(*http.Request, error){
		func(snapshot *http.Request, _ error) {
			if snapshot.Body == request.Body { t.Error("error observer received the source request body") }
			panic("error observer failure")
		},
	}
	var recovered any
	func() {
		defer func() { recovered = recover() }()
		page.notifyRequest(request, &http.Response{StatusCode: http.StatusOK}, []byte("response"), 11)
	}()
	if recovered != "error observer failure" {
		t.Fatalf("recovered panic = %v, want error observer failure", recovered)
	}
	if closes != 2 {
		t.Errorf("independent request body close count = %d, want 2", closes)
	}
	_ = request.Body.Close()
}

// Stage 1063: closing one error observer's body must not affect the next observer.
func TestPageOnRequestErrorBodiesAreIsolatedAcrossObservers(t *testing.T) {
	closes := 0
	newBody := func() io.ReadCloser {
		return &pageCloseTrackingBody{
			ReadCloser: io.NopCloser(bytes.NewBufferString("replayable error request")),
			onClose: func() { closes++ },
		}
	}
	request := &http.Request{
		Method: http.MethodPost,
		URL: &url.URL{Scheme: "https", Host: "example.test", Path: "/submit"},
		Body: newBody(),
		GetBody: func() (io.ReadCloser, error) { return newBody(), nil },
	}
	page := &Page{navigation: navigationController{sequence: 12}}
	page.onRequest = []func(*http.Request, *http.Response){
		func(*http.Request, *http.Response) { panic("observer failure") },
	}
	firstCalls, secondCalls := 0, 0
	page.onRequestError = []func(*http.Request, error){
		func(snapshot *http.Request, _ error) {
			firstCalls++
			got, err := io.ReadAll(snapshot.Body)
			if err != nil { t.Errorf("read first error observer body: %v", err) }
			if string(got) != "replayable error request" { t.Errorf("first body = %q", got) }
			if err := snapshot.Body.Close(); err != nil { t.Errorf("close first observer body: %v", err) }
		},
		func(snapshot *http.Request, _ error) {
			secondCalls++
			got, err := io.ReadAll(snapshot.Body)
			if err != nil { t.Errorf("read second error observer body: %v", err) }
			if string(got) != "replayable error request" { t.Errorf("second body = %q; first observer must not affect it", got) }
		},
	}
	page.notifyRequest(request, &http.Response{StatusCode: http.StatusOK}, []byte("response"), 12)
	if firstCalls != 1 || secondCalls != 1 {
		t.Errorf("error observer calls = (%d, %d), want (1, 1)", firstCalls, secondCalls)
	}
	if closes < 3 {
		t.Errorf("closed reader count = %d, want source-independent request and two error snapshots to be closed", closes)
	}
	_ = request.Body.Close()
}

// Stage 1064: superseding navigation during error dispatch stops later handlers and releases snapshots.
func TestPageOnRequestErrorReentrantNavigationStopsDispatchAndClosesBodies(t *testing.T) {
	closes := 0
	newBody := func() io.ReadCloser {
		return &pageCloseTrackingBody{
			ReadCloser: io.NopCloser(bytes.NewBufferString("replayable body")),
			onClose: func() { closes++ },
		}
	}
	request := &http.Request{
		Method: http.MethodPost,
		URL: &url.URL{Scheme: "https", Host: "example.test", Path: "/old"},
		Body: newBody(),
		GetBody: func() (io.ReadCloser, error) { return newBody(), nil },
	}
	page := &Page{navigation: navigationController{sequence: 21}}
	page.onRequest = []func(*http.Request, *http.Response){
		func(*http.Request, *http.Response) { panic("trigger error dispatch") },
	}
	firstCalls, secondCalls := 0, 0
	page.onRequestError = []func(*http.Request, error){
		func(snapshot *http.Request, _ error) {
			firstCalls++
			if snapshot.Body == request.Body { t.Error("error observer received source body") }
			page.navigation.mu.Lock()
			page.navigation.sequence++
			page.navigation.mu.Unlock()
		},
		func(*http.Request, error) { secondCalls++ },
	}
	page.notifyRequest(request, &http.Response{StatusCode: http.StatusOK}, []byte("response"), 21)
	if firstCalls != 1 || secondCalls != 0 {
		t.Errorf("error observer calls = (%d, %d), want (1, 0) after navigation is superseded", firstCalls, secondCalls)
	}
	if closes != 2 {
		t.Errorf("closed independent readers = %d, want 2 (request and first error snapshot)", closes)
	}
	_ = request.Body.Close()
}

// Stage 1055: complete empty response headers must remain empty in OnRequest callbacks.
func TestPageOnRequestPreservesCompleteEmptyResponseHeaders(t *testing.T) {
	baseURL, err := url.Parse("https://example.test/index.html")
	if err != nil {
		t.Fatal(err)
	}
	fetcher := &emptyMetadataResourceFetcher{
		responseRequestMetadataComplete: true,
		responses: map[string][]byte{
			"/index.html": []byte(`<!doctype html><html><head><link rel="stylesheet" href="/site.css"></head><body><img src="/image.png"></body></html>`),
			"/site.css": []byte(`@import url("/import.css"); body { color: red; }`),
			"/import.css": []byte(`p { color: blue; }`),
			"/image.png": []byte("image bytes"),
		},
	}
	browser, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil {
		t.Fatal(err)
	}
	page.pipeline.fetcher = fetcher

	observed := make(map[string]http.Header)
	page.OnRequest(func(request *http.Request, response *http.Response) {
		if request == nil || request.URL == nil {
			t.Error("OnRequest received request without URL")
			return
		}
		if response == nil || response.Request != request {
			t.Errorf("response request for %s does not reference callback request", request.URL.Path)
		}
		observed[request.URL.Path] = request.Header.Clone()
	})
	if err := page.Navigate(context.Background(), baseURL.String()); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"/site.css", "/import.css", "/image.png"} {
		headers, ok := observed[path]
		if !ok {
			t.Errorf("OnRequest did not observe %s", path)
			continue
		}
		if len(headers) != 0 {
			t.Errorf("OnRequest headers for %s = %#v, want intentionally empty final response headers", path, headers)
		}
	}
}


// Stage 1065: an error-observer panic stops later handlers and releases its request snapshot.
func TestPageOnRequestErrorPanicStopsLaterHandlersAndClosesBodies(t *testing.T) {
	closes := 0
	newBody := func() io.ReadCloser {
		return &pageCloseTrackingBody{
			ReadCloser: io.NopCloser(bytes.NewBufferString("replayable error body")),
			onClose: func() { closes++ },
		}
	}
	request := &http.Request{
		Method: http.MethodPost,
		URL: &url.URL{Scheme: "https", Host: "example.test", Path: "/submit"},
		Body: newBody(),
		GetBody: func() (io.ReadCloser, error) { return newBody(), nil },
	}
	page := &Page{navigation: navigationController{sequence: 22}}
	page.onRequest = []func(*http.Request, *http.Response){
		func(*http.Request, *http.Response) { panic("request observer failure") },
	}
	firstCalls, secondCalls := 0, 0
	page.onRequestError = []func(*http.Request, error){
		func(snapshot *http.Request, _ error) {
			firstCalls++
			if snapshot.Body == request.Body {
				t.Error("error observer received the source request body")
			}
			got, err := io.ReadAll(snapshot.Body)
			if err != nil {
				t.Errorf("read error observer body: %v", err)
			}
			if string(got) != "replayable error body" {
				t.Errorf("error observer body = %q", got)
			}
			panic("error observer failure")
		},
		func(*http.Request, error) { secondCalls++ },
	}
	var recovered any
	func() {
		defer func() { recovered = recover() }()
		page.notifyRequest(request, &http.Response{StatusCode: http.StatusOK}, []byte("response"), 22)
	}()
	if recovered != "error observer failure" {
		t.Errorf("recovered panic = %v, want error observer failure", recovered)
	}
	if firstCalls != 1 || secondCalls != 0 {
		t.Errorf("error observer calls = (%d, %d), want (1, 0)", firstCalls, secondCalls)
	}
	if closes != 2 {
		t.Errorf("independent request body close count = %d, want 2", closes)
	}
	_ = request.Body.Close()
}


// Stage 1066: each error observer receives an independent mutable request snapshot.
func TestPageOnRequestErrorMetadataIsolatedAcrossObservers(t *testing.T) {
	requestURL := &url.URL{Scheme: "https", Host: "example.test", Path: "/submit"}
	request := &http.Request{
		Method: http.MethodPost,
		URL: requestURL,
		Header: http.Header{"X-Observer": []string{"original"}},
		Form: url.Values{"field": []string{"original-form"}},
		PostForm: url.Values{"field": []string{"original-post-form"}},
		TransferEncoding: []string{"chunked"},
	}
	page := &Page{navigation: navigationController{sequence: 23}}
	page.onRequest = []func(*http.Request, *http.Response){
		func(*http.Request, *http.Response) { panic("request observer failure") },
	}
	firstCalls, secondCalls := 0, 0
	page.onRequestError = []func(*http.Request, error){
		func(snapshot *http.Request, _ error) {
			firstCalls++
			snapshot.URL.Path = "/mutated"
			snapshot.Header.Set("X-Observer", "mutated")
			snapshot.Form.Set("field", "mutated-form")
			snapshot.PostForm.Set("field", "mutated-post-form")
			snapshot.TransferEncoding[0] = "mutated"
		},
		func(snapshot *http.Request, _ error) {
			secondCalls++
			if snapshot.URL.Path != "/submit" {
				t.Errorf("second observer URL path = %q, want /submit", snapshot.URL.Path)
			}
			if got := snapshot.Header.Get("X-Observer"); got != "original" {
				t.Errorf("second observer header = %q, want original", got)
			}
			if got := snapshot.Form.Get("field"); got != "original-form" {
				t.Errorf("second observer Form = %q, want original-form", got)
			}
			if got := snapshot.PostForm.Get("field"); got != "original-post-form" {
				t.Errorf("second observer PostForm = %q, want original-post-form", got)
			}
			if got := snapshot.TransferEncoding[0]; got != "chunked" {
				t.Errorf("second observer TransferEncoding = %q, want chunked", got)
			}
		},
	}
	page.notifyRequest(request, &http.Response{StatusCode: http.StatusOK}, []byte("response"), 23)
	if firstCalls != 1 || secondCalls != 1 {
		t.Errorf("error observer calls = (%d, %d), want (1, 1)", firstCalls, secondCalls)
	}
	if request.URL.Path != "/submit" || request.Header.Get("X-Observer") != "original" ||
		request.Form.Get("field") != "original-form" || request.PostForm.Get("field") != "original-post-form" ||
		request.TransferEncoding[0] != "chunked" {
		t.Error("error observer mutation escaped into the original request")
	}
}


// Stage 1067: multipart form and uploaded-file metadata are isolated across error observers.
func TestPageOnRequestErrorMultipartMetadataIsolatedAcrossObservers(t *testing.T) {
	fileHeader := &multipart.FileHeader{
		Filename: "original.txt",
		Size:     int64(len("original file bytes")),
		Header:   textproto.MIMEHeader{"Content-Type": []string{"application/octet-stream"}},
	}
	form := &multipart.Form{
		Value: map[string][]string{"field": {"original-value"}},
		File:  map[string][]*multipart.FileHeader{"upload": {fileHeader}},
	}
	request := &http.Request{
		Method:       http.MethodPost,
		URL:          &url.URL{Scheme: "https", Host: "example.test", Path: "/upload"},
		MultipartForm: form,
	}
	page := &Page{navigation: navigationController{sequence: 24}}
	page.onRequest = []func(*http.Request, *http.Response){
		func(*http.Request, *http.Response) { panic("request observer failure") },
	}
	firstCalls, secondCalls := 0, 0
	page.onRequestError = []func(*http.Request, error){
		func(snapshot *http.Request, _ error) {
			firstCalls++
			snapshot.MultipartForm.Value["field"][0] = "mutated-value"
			snapshot.MultipartForm.Value["new"] = []string{"observer-only"}
			uploaded := snapshot.MultipartForm.File["upload"][0]
			uploaded.Filename = "mutated.txt"
			uploaded.Header.Set("Content-Type", "application/x-mutated")
			snapshot.MultipartForm.File["upload"][0] = nil
		},
		func(snapshot *http.Request, _ error) {
			secondCalls++
			got := snapshot.MultipartForm
			if got.Value["field"][0] != "original-value" {
				t.Errorf("second observer multipart value = %q, want original-value", got.Value["field"][0])
			}
			if _, ok := got.Value["new"]; ok {
				t.Error("second observer saw another observer's added multipart value")
			}
			uploaded := got.File["upload"][0]
			if uploaded == nil {
				t.Fatal("second observer upload metadata is nil")
			}
			if uploaded.Filename != "original.txt" {
				t.Errorf("second observer filename = %q, want original.txt", uploaded.Filename)
			}
			if got := uploaded.Header.Get("Content-Type"); got != "application/octet-stream" {
				t.Errorf("second observer content type = %q, want application/octet-stream", got)
			}
		},
	}
	page.notifyRequest(request, &http.Response{StatusCode: http.StatusOK}, []byte("response"), 24)
	if firstCalls != 1 || secondCalls != 1 {
		t.Errorf("error observer calls = (%d, %d), want (1, 1)", firstCalls, secondCalls)
	}
	if form.Value["field"][0] != "original-value" || form.File["upload"][0] != fileHeader ||
		fileHeader.Filename != "original.txt" || fileHeader.Header.Get("Content-Type") != "application/octet-stream" {
		t.Error("error observer multipart mutation escaped into the original request")
	}
}


// Stage 1068: OnRequest mutations must not leak into OnRequestError snapshots.
func TestPageOnRequestErrorSnapshotExcludesPanickingRequestObserverMutations(t *testing.T) {
	request := &http.Request{
		Method: http.MethodPost,
		URL: &url.URL{Scheme: "https", Host: "example.test", Path: "/original"},
		Header: http.Header{"X-Observer": []string{"original"}},
		Form: url.Values{"field": []string{"original-form"}},
		PostForm: url.Values{"field": []string{"original-post-form"}},
		TransferEncoding: []string{"chunked"},
		MultipartForm: &multipart.Form{
			Value: map[string][]string{"field": {"original-multipart"}},
			File: map[string][]*multipart.FileHeader{},
		},
	}
	page := &Page{navigation: navigationController{sequence: 25}}
	page.onRequest = []func(*http.Request, *http.Response){
		func(snapshot *http.Request, response *http.Response) {
			snapshot.URL.Path = "/mutated"
			snapshot.Header.Set("X-Observer", "mutated")
			snapshot.Form.Set("field", "mutated-form")
			snapshot.PostForm.Set("field", "mutated-post-form")
			snapshot.TransferEncoding[0] = "mutated"
			snapshot.MultipartForm.Value["field"][0] = "mutated-multipart"
			response.Request.URL.Path = "/mutated-again"
			panic("request observer failure")
		},
	}
	errorCalls := 0
	page.onRequestError = []func(*http.Request, error){
		func(snapshot *http.Request, callbackErr error) {
			errorCalls++
			if callbackErr == nil || !strings.Contains(callbackErr.Error(), "request observer failure") {
				t.Errorf("error callback error = %v, want request observer panic", callbackErr)
			}
			if snapshot.URL.Path != "/original" {
				t.Errorf("error observer URL path = %q, want /original", snapshot.URL.Path)
			}
			if got := snapshot.Header.Get("X-Observer"); got != "original" {
				t.Errorf("error observer header = %q, want original", got)
			}
			if got := snapshot.Form.Get("field"); got != "original-form" {
				t.Errorf("error observer Form = %q, want original-form", got)
			}
			if got := snapshot.PostForm.Get("field"); got != "original-post-form" {
				t.Errorf("error observer PostForm = %q, want original-post-form", got)
			}
			if got := snapshot.TransferEncoding[0]; got != "chunked" {
				t.Errorf("error observer TransferEncoding = %q, want chunked", got)
			}
			if got := snapshot.MultipartForm.Value["field"][0]; got != "original-multipart" {
				t.Errorf("error observer multipart value = %q, want original-multipart", got)
			}
		},
	}
	page.notifyRequest(request, &http.Response{StatusCode: http.StatusOK}, []byte("response"), 25)
	if errorCalls != 1 {
		t.Errorf("error observer calls = %d, want 1", errorCalls)
	}
	if request.URL.Path != "/original" || request.Header.Get("X-Observer") != "original" ||
		request.Form.Get("field") != "original-form" || request.PostForm.Get("field") != "original-post-form" ||
		request.TransferEncoding[0] != "chunked" || request.MultipartForm.Value["field"][0] != "original-multipart" {
		t.Error("request observer mutation escaped into the original request")
	}
}


// Stage 1069: a non-replayable source body remains caller-owned during error dispatch.
func TestPageOnRequestErrorKeepsNonReplayableSourceBodyOpen(t *testing.T) {
	closes := 0
	requestBody := &pageCloseTrackingBody{
		ReadCloser: io.NopCloser(bytes.NewBufferString("one-shot error body")),
		onClose: func() { closes++ },
	}
	request := &http.Request{
		Method: http.MethodPost,
		URL: &url.URL{Scheme: "https", Host: "example.test", Path: "/submit"},
		Body: requestBody,
		GetBody: func() (io.ReadCloser, error) { return nil, errors.New("cannot replay") },
	}
	page := &Page{navigation: navigationController{sequence: 26}}
	page.onRequest = []func(*http.Request, *http.Response){
		func(*http.Request, *http.Response) { panic("request observer failure") },
	}
	errorCalls := 0
	page.onRequestError = []func(*http.Request, error){
		func(snapshot *http.Request, callbackErr error) {
			errorCalls++
			if callbackErr == nil {
				t.Error("OnRequestError received a nil error")
			}
			if snapshot.Body != requestBody {
				t.Error("non-replayable error snapshot should retain the caller-owned source body")
			}
		},
	}
	page.notifyRequest(request, &http.Response{StatusCode: http.StatusOK}, []byte("response"), 26)
	if errorCalls != 1 {
		t.Errorf("OnRequestError callback count = %d, want 1", errorCalls)
	}
	if closes != 0 {
		t.Errorf("source request body was closed during error dispatch %d times", closes)
	}
	remaining, err := io.ReadAll(requestBody)
	if err != nil {
		t.Fatalf("read caller-owned source body after error dispatch: %v", err)
	}
	if string(remaining) != "one-shot error body" {
		t.Errorf("source request body after error dispatch = %q, want unchanged payload", remaining)
	}
	_ = requestBody.Close()
}

// Stage 1070: parsed certificate snapshots must not share DER with the source.
func TestCloneCertificateSnapshotDetachesDER(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	defer server.Close()
	source := server.Certificate()
	if source == nil || len(source.Raw) == 0 {
		t.Fatal("missing test certificate DER")
	}
	original := append([]byte(nil), source.Raw...)
	first := cloneCertificateSnapshot(source)
	second := cloneCertificateSnapshot(source)
	if first == nil || second == nil || len(first.Raw) == 0 || len(second.Raw) == 0 {
		t.Fatal("missing certificate snapshot")
	}
	first.Raw[0] ^= 0xff
	if !bytes.Equal(source.Raw, original) {
		t.Error("snapshot DER mutation changed source certificate")
	}
	if !bytes.Equal(second.Raw, original) {
		t.Error("snapshot DER mutation changed another snapshot")
	}
}

// Stage 1071: synthetic certificates must not share mutable serial numbers.
func TestCloneCertificateSnapshotSyntheticSerialNumber(t *testing.T) {
	source := &x509.Certificate{SerialNumber: big.NewInt(123)}
	first := cloneCertificateSnapshot(source)
	second := cloneCertificateSnapshot(source)
	first.SerialNumber.SetInt64(456)
	if source.SerialNumber.Int64() != 123 || second.SerialNumber.Int64() != 123 {
		t.Fatal("synthetic certificate serial number aliases another snapshot")
	}
	if got := cloneCertificateSnapshot(&x509.Certificate{}); got.SerialNumber != nil {
		t.Fatal("nil serial number should remain nil")
	}
}

// Stage 1072: synthetic extension OIDs and values must be independent.
func TestCloneCertificateSnapshotSyntheticExtensions(t *testing.T) {
	source := &x509.Certificate{
		Extensions: []pkix.Extension{{Id: asn1.ObjectIdentifier{1, 2, 3}, Value: []byte{4, 5}}},
		ExtraExtensions: []pkix.Extension{{Id: asn1.ObjectIdentifier{1, 2, 4}, Value: []byte{6, 7}}},
	}
	first := cloneCertificateSnapshot(source)
	second := cloneCertificateSnapshot(source)
	first.Extensions[0].Id[0] = 9
	first.Extensions[0].Value[0] = 9
	first.ExtraExtensions[0].Id[0] = 9
	first.ExtraExtensions[0].Value[0] = 9
	for _, cert := range []*x509.Certificate{source, second} {
		if cert.Extensions[0].Id[0] != 1 || cert.Extensions[0].Value[0] != 4 ||
			cert.ExtraExtensions[0].Id[0] != 1 || cert.ExtraExtensions[0].Value[0] != 6 {
			t.Fatal("synthetic certificate extensions alias another snapshot")
		}
	}
}

// Stage 1073: synthetic certificate key usages must be independent.
func TestCloneCertificateSnapshotSyntheticKeyUsages(t *testing.T) {
	source := &x509.Certificate{
		ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		UnknownExtKeyUsage: []asn1.ObjectIdentifier{{1, 2, 3}},
	}
	first := cloneCertificateSnapshot(source)
	second := cloneCertificateSnapshot(source)
	first.ExtKeyUsage[0] = x509.ExtKeyUsageClientAuth
	first.UnknownExtKeyUsage[0][0] = 9
	for _, cert := range []*x509.Certificate{source, second} {
		if cert.ExtKeyUsage[0] != x509.ExtKeyUsageServerAuth || cert.UnknownExtKeyUsage[0][0] != 1 {
			t.Fatal("synthetic certificate key usages alias another snapshot")
		}
	}
}

// Stage 1074: synthetic certificate distinguished names must be independent.
func TestCloneCertificateSnapshotSyntheticNames(t *testing.T) {
	source := &x509.Certificate{
		Subject: pkix.Name{Organization: []string{"subject"}},
		Issuer: pkix.Name{Country: []string{"issuer"}},
	}
	first := cloneCertificateSnapshot(source)
	second := cloneCertificateSnapshot(source)
	first.Subject.Organization[0] = "changed"
	first.Issuer.Country[0] = "changed"
	for _, cert := range []*x509.Certificate{source, second} {
		if cert.Subject.Organization[0] != "subject" || cert.Issuer.Country[0] != "issuer" {
			t.Fatal("synthetic certificate names alias another snapshot")
		}
	}
}

// Stage 1075: mutable distinguished-name attributes must be independent.
func TestCloneCertificateSnapshotSyntheticNameAttributes(t *testing.T) {
	source := &x509.Certificate{Subject: pkix.Name{
		Names: []pkix.AttributeTypeAndValue{{Type: asn1.ObjectIdentifier{1, 2, 3}, Value: []byte{4, 5}}},
		ExtraNames: []pkix.AttributeTypeAndValue{{Type: asn1.ObjectIdentifier{1, 2, 4}, Value: asn1.ObjectIdentifier{1, 2, 5}}},
	}}
	first := cloneCertificateSnapshot(source)
	second := cloneCertificateSnapshot(source)
	first.Subject.Names[0].Type[0] = 9
	first.Subject.Names[0].Value.([]byte)[0] = 9
	first.Subject.ExtraNames[0].Value.(asn1.ObjectIdentifier)[0] = 9
	for _, cert := range []*x509.Certificate{source, second} {
		if cert.Subject.Names[0].Type[0] != 1 || cert.Subject.Names[0].Value.([]byte)[0] != 4 ||
			cert.Subject.ExtraNames[0].Value.(asn1.ObjectIdentifier)[0] != 1 {
			t.Fatal("synthetic certificate name attributes alias another snapshot")
		}
	}
}

// Stage 1076: synthetic certificate constraints must be independent.
func TestCloneCertificateSnapshotSyntheticConstraints(t *testing.T) {
	source := &x509.Certificate{
		PermittedDNSDomains: []string{"example.com"},
		PermittedIPRanges: []*net.IPNet{{IP: net.IP{10, 0, 0, 0}, Mask: net.IPMask{255, 0, 0, 0}}, nil},
		PolicyIdentifiers: []asn1.ObjectIdentifier{{1, 2, 3}},
		UnhandledCriticalExtensions: []asn1.ObjectIdentifier{{1, 2, 4}},
	}
	first := cloneCertificateSnapshot(source)
	second := cloneCertificateSnapshot(source)
	first.PermittedDNSDomains[0] = "changed"
	first.PermittedIPRanges[0].IP[0] = 11
	first.PermittedIPRanges[0].Mask[0] = 0
	first.PolicyIdentifiers[0][0] = 9
	first.UnhandledCriticalExtensions[0][0] = 9
	for _, cert := range []*x509.Certificate{source, second} {
		if cert.PermittedDNSDomains[0] != "example.com" || cert.PermittedIPRanges[0].IP[0] != 10 ||
			cert.PermittedIPRanges[0].Mask[0] != 255 || cert.PermittedIPRanges[1] != nil ||
			cert.PolicyIdentifiers[0][0] != 1 || cert.UnhandledCriticalExtensions[0][0] != 1 {
			t.Fatal("synthetic certificate constraints alias another snapshot")
		}
	}
}


// pageTestUncomparableReadCloser is intentionally non-comparable because it
// contains a slice. Its pointer fields let value-receiver methods share state.
type pageTestUncomparableReadCloser struct {
	data []byte
	offset *int
	closed *bool
}

func (body pageTestUncomparableReadCloser) Read(buffer []byte) (int, error) {
	if *body.offset >= len(body.data) {
		return 0, io.EOF
	}
	n := copy(buffer, body.data[*body.offset:])
	*body.offset += n
	return n, nil
}

func (body pageTestUncomparableReadCloser) Close() error {
	*body.closed = true
	return nil
}

// Stage 1065: observer cleanup must track Body ownership without comparing
// interface values, which can panic for non-comparable custom ReadClosers.
func TestPageOnRequestSupportsNonComparableRequestBodyReaders(t *testing.T) {
	for _, panicObserver := range []bool{false, true} {
		name := "normal observer"
		if panicObserver {
			name = "observer panic and error dispatch"
		}
		t.Run(name, func(t *testing.T) {
			browser, err := New()
			if err != nil { t.Fatal(err) }
			defer browser.Close()
			page, err := browser.NewPage()
			if err != nil { t.Fatal(err) }

			originalClosed := false
			originalOffset := 0
			original := pageTestUncomparableReadCloser{
				data: []byte("original request body"),
				offset: &originalOffset,
				closed: &originalClosed,
			}
			var clonedClosed []*bool
			requestURL, err := url.Parse("https://example.test/non-comparable-body")
			if err != nil { t.Fatal(err) }
			request := &http.Request{
				Method: http.MethodPost,
				URL: requestURL,
				Body: original,
				GetBody: func() (io.ReadCloser, error) {
					closed := false
					offset := 0
					clonedClosed = append(clonedClosed, &closed)
					return pageTestUncomparableReadCloser{
						data: []byte("original request body"),
						offset: &offset,
						closed: &closed,
					}, nil
				},
			}
			page.OnRequest(func(*http.Request, *http.Response) {
				if panicObserver { panic("intentional observer panic") }
			})
			if panicObserver {
				page.OnRequestError(func(*http.Request, error) {})
			}
			response := &http.Response{
				StatusCode: http.StatusOK,
				Header: make(http.Header),
				Request: request,
				Body: io.NopCloser(strings.NewReader("response body")),
			}

			page.notifyRequest(request, response, []byte("response body"), 0)

			if originalClosed {
				t.Fatal("observer cleanup closed the original non-replayable request body")
			}
			if len(clonedClosed) == 0 {
				t.Fatal("GetBody was not used to create an observer-owned request body")
			}
			for i, closed := range clonedClosed {
				if !*closed {
					t.Errorf("observer-owned request body clone %d was not closed", i)
				}
			}
			if panicObserver && len(clonedClosed) < 2 {
				t.Fatalf("GetBody calls = %d, want callback and error-handler snapshots", len(clonedClosed))
			}
		})
	}
}


// TestPageRuntimeOwnerRejectsInvalidRequestsBeforeDispatch keeps rejected
// requests out of the unbuffered owner handoff and verifies the owner remains
// usable after each rejection.
func TestPageRuntimeOwnerRejectsInvalidRequestsBeforeDispatch(t *testing.T) {
	owner, err := newPageRuntimeOwnerForGeneration(context.Background(), 7, nil)
	if err != nil {
		t.Fatalf("create Runtime owner: %v", err)
	}
	defer owner.close()

	callbackCalls := 0
	callback := func(*headlessjs.Runtime) (any, error) {
		callbackCalls++
		return "executed", nil
	}

	canceledCtx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := owner.doForGeneration(canceledCtx, 7, callback); !errors.Is(err, context.Canceled) {
		t.Fatalf("pre-canceled request error = %v, want context.Canceled", err)
	}
	if callbackCalls != 0 {
		t.Fatalf("pre-canceled request invoked callback %d times", callbackCalls)
	}

	if _, err := owner.doForGeneration(context.Background(), 8, callback); !errors.Is(err, errPageRuntimeOwnerStaleGeneration) {
		t.Fatalf("stale-generation request error = %v, want %v", err, errPageRuntimeOwnerStaleGeneration)
	}
	if callbackCalls != 0 {
		t.Fatalf("stale-generation request invoked callback %d times", callbackCalls)
	}

	if _, err := owner.doForGeneration(context.Background(), 7, nil); err == nil {
		t.Fatal("nil callback request succeeded, want validation error")
	}
	if callbackCalls != 0 {
		t.Fatalf("nil-callback request invoked callback %d times", callbackCalls)
	}

	if _, err := owner.doForGeneration(nil, 7, callback); err == nil || !strings.Contains(err.Error(), "request context must not be nil") {
		t.Fatalf("nil-context request error = %v, want nil-context validation error", err)
	}
	if callbackCalls != 0 {
		t.Fatalf("nil-context request invoked callback %d times", callbackCalls)
	}

	value, err := owner.doForGeneration(context.Background(), 7, callback)
	if err != nil {
		t.Fatalf("valid request after rejected requests: %v", err)
	}
	if value != "executed" {
		t.Fatalf("valid request result = %v, want executed", value)
	}
	if callbackCalls != 1 {
		t.Fatalf("valid request callback calls = %d, want 1", callbackCalls)
	}
}

// TestNavigationCandidateCloseReleasesUncommittedRuntimeOwner verifies that
// failed or otherwise uncommitted navigation candidates release their private
// JavaScript Runtime when deferred candidate cleanup runs.
func TestNavigationCandidateCloseReleasesUncommittedRuntimeOwner(t *testing.T) {
	candidate, err := newNavigationCandidate(context.Background(), 901)
	if err != nil {
		t.Fatalf("create navigation candidate: %v", err)
	}
	owner, err := newPageRuntimeOwnerForGeneration(context.Background(), candidate.sequence, nil)
	if err != nil {
		t.Fatalf("create candidate Runtime owner: %v", err)
	}
	candidate.runtimeOwner = owner
	if err := candidate.progress.advance(NavigationPhaseFailed); err != nil {
		t.Fatalf("mark candidate failed: %v", err)
	}

	candidate.close()
	candidate.close() // Deferred cleanup must remain safe if reached more than once.

	if _, err := owner.doForGeneration(context.Background(), candidate.sequence, func(*headlessjs.Runtime) (any, error) {
		t.Error("uncommitted candidate Runtime callback ran after candidate cleanup")
		return nil, nil
	}); !errors.Is(err, errPageRuntimeOwnerClosed) {
		t.Fatalf("request after failed candidate cleanup error = %v, want %v", err, errPageRuntimeOwnerClosed)
	}
}

// TestNavigationCandidateClosePreservesCommittedRuntimeOwner verifies that
// candidate cleanup does not close the Runtime after ownership transfers to
// the active Page at the navigation commit boundary.
func TestNavigationCandidateClosePreservesCommittedRuntimeOwner(t *testing.T) {
	candidate, err := newNavigationCandidate(context.Background(), 902)
	if err != nil {
		t.Fatalf("create navigation candidate: %v", err)
	}
	owner, err := newPageRuntimeOwnerForGeneration(context.Background(), candidate.sequence, nil)
	if err != nil {
		t.Fatalf("create candidate Runtime owner: %v", err)
	}
	candidate.runtimeOwner = owner
	if err := candidate.progress.advance(NavigationPhaseReadyToCommit); err != nil {
		t.Fatalf("advance candidate to ready-to-commit: %v", err)
	}
	if err := candidate.progress.advance(NavigationPhaseCommitted); err != nil {
		t.Fatalf("mark candidate committed: %v", err)
	}

	candidate.close()

	var calls atomic.Int32
	if _, err := owner.doForGeneration(context.Background(), candidate.sequence, func(*headlessjs.Runtime) (any, error) {
		calls.Add(1)
		return nil, nil
	}); err != nil {
		t.Fatalf("committed candidate Runtime was closed by candidate cleanup: %v", err)
	}
	if got := calls.Load(); got != 1 {
		t.Fatalf("committed candidate Runtime callback calls = %d, want 1", got)
	}
	owner.close()
}

// TestPageCloseAfterNavigationCommitDoesNotFailCommittedNavigation verifies
// that Page.Close cannot turn a navigation that already published its new
// Document/Runtime owner into a failed Navigate result while the previous
// Runtime owner is still draining an in-flight request.
func TestPageCloseAfterNavigationCommitDoesNotFailCommittedNavigation(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, "<html><body><p id='committed'>committed</p></body></html>")
	}))
	defer server.Close()

	browser, err := New()
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil {
		t.Fatalf("NewPage: %v", err)
	}
	if err := page.Navigate(context.Background(), server.URL+"/initial"); err != nil {
		t.Fatalf("initial Navigate: %v", err)
	}

	page.ownerMu.Lock()
	previousOwner := page.jsOwner
	page.ownerMu.Unlock()
	if previousOwner == nil {
		t.Fatal("initial navigation did not install a Runtime owner")
	}

	requestStarted := make(chan struct{})
	releaseRequest := make(chan struct{})
	previousRequest := make(chan error, 1)
	go func() {
		_, requestErr := previousOwner.doForGeneration(context.Background(), previousOwner.generation, func(*headlessjs.Runtime) (any, error) {
			close(requestStarted)
			<-releaseRequest
			return nil, nil
		})
		previousRequest <- requestErr
	}()
	select {
	case <-requestStarted:
	case <-time.After(2 * time.Second):
		close(releaseRequest)
		t.Fatal("previous Runtime owner request did not start")
	}

	navigateResult := make(chan error, 1)
	go func() {
		navigateResult <- page.Navigate(context.Background(), server.URL+"/replacement")
	}()

	var committedOwner *pageRuntimeOwner
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		page.ownerMu.Lock()
		currentOwner := page.jsOwner
		page.ownerMu.Unlock()
		if currentOwner != nil && currentOwner != previousOwner {
			committedOwner = currentOwner
			break
		}
		time.Sleep(time.Millisecond)
	}
	if committedOwner == nil {
		close(releaseRequest)
		t.Fatal("replacement navigation did not publish its Runtime owner")
	}
	if got := page.Document(); got == nil || got.GetElementByID("committed") == nil {
		close(releaseRequest)
		t.Fatal("replacement navigation did not publish its Document before old-owner shutdown")
	}

	// Commit has happened, but Navigate is still waiting for previousOwner.close.
	if err := page.Close(); err != nil {
		close(releaseRequest)
		t.Fatalf("Page.Close after commit: %v", err)
	}
	close(releaseRequest)

	select {
	case err := <-previousRequest:
		if err != nil {
			t.Fatalf("previous Runtime request: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("previous Runtime request did not finish after release")
	}
	select {
	case err := <-navigateResult:
		if err != nil {
			t.Fatalf("Navigate returned %v after its commit boundary; want nil", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("committed Navigate did not return after Page.Close")
	}
	select {
	case <-committedOwner.done:
	case <-time.After(2 * time.Second):
		t.Fatal("Page.Close did not stop the committed Runtime owner")
	}
}

// TestPageNewerNavigationCommitRetiresOlderPostCommitLifecycle verifies that
// an older navigation blocked while closing the previous Runtime owner cannot
// dispatch OnLoad after a newer navigation has committed.
func TestPageNewerNavigationCommitRetiresOlderPostCommitLifecycle(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/initial":
			_, _ = io.WriteString(w, "<html><head><title>initial</title></head><body></body></html>")
		case "/first":
			_, _ = io.WriteString(w, "<html><head><title>first</title></head><body></body></html>")
		case "/second":
			_, _ = io.WriteString(w, "<html><head><title>second</title></head><body></body></html>")
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	browser, err := New()
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil {
		t.Fatalf("NewPage: %v", err)
	}
	if err := page.Navigate(context.Background(), server.URL+"/initial"); err != nil {
		t.Fatalf("initial Navigate: %v", err)
	}

	page.ownerMu.Lock()
	previousOwner := page.jsOwner
	page.ownerMu.Unlock()
	if previousOwner == nil {
		t.Fatal("initial navigation did not install a Runtime owner")
	}

	requestStarted := make(chan struct{})
	releaseRequest := make(chan struct{})
	previousRequestResult := make(chan error, 1)
	go func() {
		_, requestErr := previousOwner.doForGeneration(context.Background(), previousOwner.generation, func(*headlessjs.Runtime) (any, error) {
			close(requestStarted)
			<-releaseRequest
			return nil, nil
		})
		previousRequestResult <- requestErr
	}()
	select {
	case <-requestStarted:
	case <-time.After(2 * time.Second):
		close(releaseRequest)
		t.Fatal("previous Runtime owner request did not start")
	}

	loads := make(chan string, 4)
	page.OnLoad(func(loaded *Page) {
		if doc := loaded.Document(); doc != nil {
			loads <- doc.Title()
		}
	})

	firstResult := make(chan error, 1)
	go func() {
		firstResult <- page.Navigate(context.Background(), server.URL+"/first")
	}()

	var firstOwner *pageRuntimeOwner
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		page.ownerMu.Lock()
		currentOwner := page.jsOwner
		page.ownerMu.Unlock()
		if currentOwner != nil && currentOwner != previousOwner {
			firstOwner = currentOwner
			break
		}
		time.Sleep(time.Millisecond)
	}
	if firstOwner == nil {
		close(releaseRequest)
		t.Fatal("first navigation did not publish its Runtime owner")
	}

	// The first navigation has published its realm but is still blocked in
	// previousOwner.close. Commit a newer navigation before releasing it.
	secondResult := make(chan error, 1)
	go func() {
		secondResult <- page.Navigate(context.Background(), server.URL+"/second")
	}()
	select {
	case err := <-secondResult:
		if err != nil {
			close(releaseRequest)
			t.Fatalf("second Navigate: %v", err)
		}
	case <-time.After(3 * time.Second):
		close(releaseRequest)
		t.Fatal("second navigation did not commit while the first drained its previous owner")
	}

	if got := page.Document().Title(); got != "second" {
		close(releaseRequest)
		t.Fatalf("active document title = %q, want second", got)
	}
	close(releaseRequest)

	select {
	case err := <-previousRequestResult:
		if err != nil {
			t.Fatalf("previous Runtime request: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("previous Runtime request did not finish after release")
	}
	select {
	case err := <-firstResult:
		if err != nil {
			t.Fatalf("first Navigate returned %v after its commit; want nil", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("first navigation did not return after previous-owner release")
	}

	select {
	case title := <-loads:
		if title != "second" {
			t.Fatalf("OnLoad observed retired navigation %q; want only second", title)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("OnLoad was not dispatched for the latest committed navigation")
	}
	select {
	case title := <-loads:
		t.Fatalf("unexpected additional OnLoad for %q", title)
	case <-time.After(50 * time.Millisecond):
	}
	if _, err := firstOwner.doForGeneration(context.Background(), firstOwner.generation, func(*headlessjs.Runtime) (any, error) {
		return "unexpected", nil
	}); !errors.Is(err, errPageRuntimeOwnerClosed) {
		t.Fatalf("retired first Runtime owner error = %v, want closed", err)
	}
}


// TestPageCloseStopsRemainingLifecycleCallbacks verifies that closing a page
// from one lifecycle callback prevents later callbacks in the same dispatch batch.
func TestPageCloseStopsRemainingLifecycleCallbacks(t *testing.T) {
	t.Run("OnLoad", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = io.WriteString(w, "<html><body>loaded</body></html>")
		}))
		defer server.Close()
		browser, err := New()
		if err != nil { t.Fatal(err) }
		defer browser.Close()
		page, err := browser.NewPage()
		if err != nil { t.Fatal(err) }

		first, second := 0, 0
		page.OnLoad(func(*Page) {
			first++
			if err := page.Close(); err != nil { t.Errorf("Close in first OnLoad callback: %v", err) }
		})
		page.OnLoad(func(*Page) { second++ })
		if err := page.Navigate(context.Background(), server.URL); err != nil {
			t.Fatalf("Navigate: %v", err)
		}
		if first != 1 || second != 0 {
			t.Fatalf("OnLoad callbacks = (%d, %d), want (1, 0) after close", first, second)
		}
	})

	t.Run("OnChange", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = io.WriteString(w, "<html><body><div id='target'>before</div></body></html>")
		}))
		defer server.Close()
		browser, err := New()
		if err != nil { t.Fatal(err) }
		defer browser.Close()
		page, err := browser.NewPage()
		if err != nil { t.Fatal(err) }
		if err := page.Navigate(context.Background(), server.URL); err != nil {
			t.Fatalf("initial Navigate: %v", err)
		}

		first, second := 0, 0
		page.OnChange(func(*Document) {
			first++
			if err := page.Close(); err != nil { t.Errorf("Close in first OnChange callback: %v", err) }
		})
		page.OnChange(func(*Document) { second++ })
		element := page.Document().GetElementByID("target")
		if err := element.SetAttribute("data-state", "closed"); err != nil {
			t.Fatalf("SetAttribute: %v", err)
		}
		if first != 1 || second != 0 {
			t.Fatalf("OnChange callbacks = (%d, %d), want (1, 0) after close", first, second)
		}
	})
}


// TestBrowserCloseStopsRemainingPageLifecycleCallbacks verifies Browser.Close
// is safe when invoked reentrantly from a page lifecycle callback.
func TestBrowserCloseStopsRemainingPageLifecycleCallbacks(t *testing.T) {
	t.Run("OnLoad", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = io.WriteString(w, "<html><body>loaded</body></html>")
		}))
		defer server.Close()
		browser, err := New()
		if err != nil { t.Fatal(err) }
		page, err := browser.NewPage()
		if err != nil { t.Fatal(err) }
		first, second := 0, 0
		page.OnLoad(func(*Page) {
			first++
			if err := browser.Close(); err != nil { t.Errorf("Browser.Close in OnLoad callback: %v", err) }
		})
		page.OnLoad(func(*Page) { second++ })
		done := make(chan error, 1)
		go func() { done <- page.Navigate(context.Background(), server.URL) }()
		select {
		case err := <-done:
			if err != nil { t.Fatalf("Navigate after reentrant Browser.Close: %v", err) }
		case <-time.After(3 * time.Second):
			t.Fatal("Browser.Close from OnLoad callback deadlocked")
		}
		if first != 1 || second != 0 { t.Fatalf("OnLoad callbacks = (%d, %d), want (1, 0)", first, second) }
	})

	t.Run("OnChange", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = io.WriteString(w, "<html><body><div id='target'>before</div></body></html>")
		}))
		defer server.Close()
		browser, err := New()
		if err != nil { t.Fatal(err) }
		page, err := browser.NewPage()
		if err != nil { t.Fatal(err) }
		if err := page.Navigate(context.Background(), server.URL); err != nil { t.Fatalf("initial Navigate: %v", err) }
		first, second := 0, 0
		page.OnChange(func(*Document) {
			first++
			if err := browser.Close(); err != nil { t.Errorf("Browser.Close in OnChange callback: %v", err) }
		})
		page.OnChange(func(*Document) { second++ })
		if err := page.Document().GetElementByID("target").SetAttribute("data-state", "closed"); err != nil {
			t.Fatalf("SetAttribute: %v", err)
		}
		if first != 1 || second != 0 { t.Fatalf("OnChange callbacks = (%d, %d), want (1, 0)", first, second) }
	})
}


// TestBrowserCloseFromOnRequestStopsNavigationDispatch verifies that closing
// the Browser from a pre-commit request observer cancels that candidate and
// prevents later observers from receiving the same response.
func TestBrowserCloseFromOnRequestStopsNavigationDispatch(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, "<html><body><p id='candidate'>candidate</p></body></html>")
	}))
	defer server.Close()
	browser, err := New()
	if err != nil { t.Fatal(err) }
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }
	if err := page.Navigate(context.Background(), server.URL+"/initial"); err != nil {
		t.Fatalf("initial Navigate: %v", err)
	}
	committed := page.Document()
	if committed == nil { t.Fatal("initial navigation did not commit a Document") }

	first, second := 0, 0
	page.OnRequest(func(*http.Request, *http.Response) {
		first++
		if err := browser.Close(); err != nil { t.Errorf("Browser.Close in OnRequest callback: %v", err) }
	})
	page.OnRequest(func(*http.Request, *http.Response) { second++ })

	err = page.Navigate(context.Background(), server.URL+"/candidate")
	if err == nil || !strings.Contains(err.Error(), "navigation superseded by a newer navigation") {
		t.Fatalf("Navigate error = %v, want superseded navigation error", err)
	}
	if first != 1 || second != 0 {
		t.Fatalf("OnRequest callbacks = (%d, %d), want (1, 0)", first, second)
	}
	if got := page.Document(); got != committed {
		t.Fatal("pre-commit Browser.Close replaced the previously committed Document")
	}
}


// Stage 2778: closing a Page from either request observer suppresses the rest of the snapshot.
func TestPageCloseFromRequestObserversStopsDispatch(t *testing.T) {
	newPage := func(t *testing.T) (*Browser, *Page, *httptest.Server) {
		t.Helper()
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			_, _ = io.WriteString(w, "<html><body>ok</body></html>")
		}))
		browser, err := New()
		if err != nil {
			server.Close()
			t.Fatal(err)
		}
		page, err := browser.NewPage()
		if err != nil {
			_ = browser.Close()
			server.Close()
			t.Fatal(err)
		}
		return browser, page, server
	}

	t.Run("OnRequest", func(t *testing.T) {
		browser, page, server := newPage(t)
		defer server.Close()
		defer browser.Close()
		first, second := 0, 0
		page.OnRequest(func(*http.Request, *http.Response) {
			first++
			if err := page.Close(); err != nil {
				t.Errorf("Page.Close in OnRequest callback: %v", err)
			}
		})
		page.OnRequest(func(*http.Request, *http.Response) { second++ })
		err := page.Navigate(context.Background(), server.URL+"/close")
		if err == nil || !strings.Contains(err.Error(), "navigation superseded by a newer navigation") {
			t.Fatalf("Navigate error = %v, want superseded navigation error", err)
		}
		if first != 1 || second != 0 {
			t.Fatalf("OnRequest callbacks = (%d, %d), want (1, 0)", first, second)
		}
	})

	t.Run("OnRequestError", func(t *testing.T) {
		browser, page, server := newPage(t)
		defer server.Close()
		defer browser.Close()
		first, second := 0, 0
		page.OnRequest(func(*http.Request, *http.Response) { panic("observer failure") })
		page.OnRequestError(func(*http.Request, error) {
			first++
			if err := page.Close(); err != nil {
				t.Errorf("Page.Close in OnRequestError callback: %v", err)
			}
		})
		page.OnRequestError(func(*http.Request, error) { second++ })
		err := page.Navigate(context.Background(), server.URL+"/close-error")
		if err == nil || !strings.Contains(err.Error(), "navigation superseded by a newer navigation") {
			t.Fatalf("Navigate error = %v, want superseded navigation error", err)
		}
		if first != 1 || second != 0 {
			t.Fatalf("OnRequestError callbacks = (%d, %d), want (1, 0)", first, second)
		}
	})
}

// TestPageRuntimeOwnerDiscardsCompletionsOutsideLock verifies shutdown
// invokes host discard callbacks after releasing completionMu. The callback
// re-enters the enqueue API; it must observe the closed owner without deadlock.
func TestPageRuntimeOwnerDiscardsCompletionsOutsideLock(t *testing.T) {
	owner, err := newPageRuntimeOwner(context.Background(), nil)
	if err != nil {
		t.Fatalf("newPageRuntimeOwner: %v", err)
	}
	release := make(chan struct{})
	started := make(chan struct{})
	requestDone := make(chan error, 1)
	go func() {
		_, err := owner.do(context.Background(), func(*headlessjs.Runtime) (any, error) {
			close(started)
			<-release
			return nil, nil
		})
		requestDone <- err
	}()
	defer func() {
		select {
		case <-release:
		default:
			close(release)
		}
		owner.close()
	}()
	<-started

	discardDone := make(chan error, 1)
	completion := pageRuntimeHostCompletion{
		generation: owner.generation,
		id:         1,
		kind:       "reentrant-discard",
		apply:      func(*headlessjs.Runtime, any, error) {},
		discard: func(error) {
			discardDone <- owner.enqueueNextHostCompletion(pageRuntimeHostCompletion{
				generation: owner.generation,
				kind:       "from-discard",
				apply:      func(*headlessjs.Runtime, any, error) {},
			})
		},
	}
	if err := owner.enqueueHostCompletion(completion); err != nil {
		t.Fatalf("enqueueHostCompletion: %v", err)
	}

	closeDone := make(chan struct{})
	go func() {
		owner.close()
		close(closeDone)
	}()
	<-owner.stop
	close(release)
	if err := <-requestDone; err != nil {
		t.Fatalf("active owner request: %v", err)
	}
	select {
	case <-closeDone:
	case <-time.After(time.Second):
		t.Fatal("owner close deadlocked while invoking a reentrant discard callback")
	}
	select {
	case err := <-discardDone:
		if err != errPageRuntimeOwnerClosed {
			t.Fatalf("reentrant enqueue error = %v, want %v", err, errPageRuntimeOwnerClosed)
		}
	case <-time.After(time.Second):
		t.Fatal("pending completion discard callback was not invoked")
	}
}


// TestPageRuntimeOwnerContainsCompletionApplyPanic verifies a panicking
// completion callback is reported through discard and does not kill the owner.
func TestPageRuntimeOwnerContainsCompletionApplyPanic(t *testing.T) {
	owner, err := newPageRuntimeOwnerForGeneration(context.Background(), 41, nil)
	if err != nil {
		t.Fatalf("create Runtime owner: %v", err)
	}
	defer owner.close()

	activeStarted := make(chan struct{})
	releaseActive := make(chan struct{})
	var releaseOnce sync.Once
	release := func() { releaseOnce.Do(func() { close(releaseActive) }) }
	defer release()

	activeResult := make(chan error, 1)
	go func() {
		_, err := owner.doForGeneration(context.Background(), 41, func(*headlessjs.Runtime) (any, error) {
			close(activeStarted)
			<-releaseActive
			return nil, nil
		})
		activeResult <- err
	}()
	select {
	case <-activeStarted:
	case <-time.After(time.Second):
		t.Fatal("active owner request did not start")
	}

	discarded := make(chan error, 1)
	applied := make(chan struct{}, 1)
	if err := owner.enqueueHostCompletion(pageRuntimeHostCompletion{
		generation: 41,
		id:         1,
		kind:       "panicking-apply",
		apply: func(*headlessjs.Runtime, any, error) {
			panic("completion apply sentinel")
		},
		discard: func(err error) { discarded <- err },
	}); err != nil {
		t.Fatalf("enqueue panicking completion: %v", err)
	}
	if err := owner.enqueueHostCompletion(pageRuntimeHostCompletion{
		generation: 41,
		id:         2,
		kind:       "after-panic",
		apply: func(*headlessjs.Runtime, any, error) {
			applied <- struct{}{}
		},
	}); err != nil {
		t.Fatalf("enqueue follow-up completion: %v", err)
	}

	release()
	select {
	case err := <-activeResult:
		if err != nil {
			t.Fatalf("active owner request: %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("active owner request did not finish")
	}
	select {
	case err := <-discarded:
		if err == nil || !strings.Contains(err.Error(), "completion apply sentinel") {
			t.Fatalf("discard error = %v, want recovered completion panic", err)
		}
	case <-time.After(time.Second):
		t.Fatal("panicking completion was not reported through discard")
	}
	select {
	case <-applied:
	case <-time.After(time.Second):
		t.Fatal("Runtime owner did not apply completion after recovered panic")
	}
}


// TestPageRuntimeOwnerContainsWakeAndCleanupPanics verifies wake and cleanup
// host callbacks cannot terminate the owner or prevent shutdown completion.
func TestPageRuntimeOwnerContainsWakeAndCleanupPanics(t *testing.T) {
	wakeStarted := make(chan struct{})
	cleanupCalled := make(chan struct{})
	owner, err := newPageRuntimeOwnerForGeneration(context.Background(), 43, nil,
		func(*headlessjs.Runtime) {
			close(wakeStarted)
			panic("wake handler sentinel")
		},
		func(*headlessjs.Runtime) {
			close(cleanupCalled)
			panic("cleanup handler sentinel")
		},
	)
	if err != nil {
		t.Fatalf("create Runtime owner: %v", err)
	}

	owner.notify()
	select {
	case <-wakeStarted:
	case <-time.After(time.Second):
		t.Fatal("wake handler was not invoked")
	}

	value, err := owner.do(context.Background(), func(*headlessjs.Runtime) (any, error) {
		return "owner-alive", nil
	})
	if err != nil {
		t.Fatalf("owner request after wake panic: %v", err)
	}
	if value != "owner-alive" {
		t.Fatalf("owner request value = %v, want owner-alive", value)
	}

	closed := make(chan struct{})
	go func() {
		owner.close()
		close(closed)
	}()
	select {
	case <-cleanupCalled:
	case <-time.After(time.Second):
		t.Fatal("cleanup handler was not invoked")
	}
	select {
	case <-closed:
	case <-time.After(time.Second):
		t.Fatal("cleanup panic prevented Runtime owner shutdown")
	}
}


// TestPageRuntimeOwnerContainsRequestCallbackPanic verifies a panicking
// serialized request is returned as an error and does not terminate the owner.
func TestPageRuntimeOwnerContainsRequestCallbackPanic(t *testing.T) {
	owner, err := newPageRuntimeOwnerForGeneration(context.Background(), 47, nil)
	if err != nil {
		t.Fatalf("create Runtime owner: %v", err)
	}
	defer owner.close()

	value, err := owner.do(context.Background(), func(*headlessjs.Runtime) (any, error) {
		panic("request callback sentinel")
	})
	if err == nil || !strings.Contains(err.Error(), "request callback sentinel") {
		t.Fatalf("panicking request error = %v, want recovered panic", err)
	}
	if value != nil {
		t.Fatalf("panicking request value = %v, want nil", value)
	}

	value, err = owner.do(context.Background(), func(*headlessjs.Runtime) (any, error) {
		return "still-running", nil
	})
	if err != nil {
		t.Fatalf("request after recovered panic: %v", err)
	}
	if value != "still-running" {
		t.Fatalf("request after panic value = %v, want still-running", value)
	}
}


// TestPageRuntimeOwnerContainsInitializationPanic verifies initialization
// panics are returned to the constructor and cleanup still runs exactly once.
func TestPageRuntimeOwnerContainsInitializationPanic(t *testing.T) {
	cleanupCalls := 0
	owner, err := newPageRuntimeOwnerForGeneration(
		context.Background(),
		53,
		func(*headlessjs.Runtime) error {
			panic("initialization callback sentinel")
		},
		nil,
		func(*headlessjs.Runtime) {
			cleanupCalls++
		},
	)
	if owner != nil {
		owner.close()
		t.Fatal("owner = non-nil, want nil after initialization panic")
	}
	if err == nil || !strings.Contains(err.Error(), "initialization callback sentinel") {
		t.Fatalf("constructor error = %v, want recovered initialization panic", err)
	}
	if cleanupCalls != 1 {
		t.Fatalf("cleanup calls = %d, want exactly 1", cleanupCalls)
	}
}


// TestPageRuntimeOwnerInitializationErrorSurvivesCleanupPanic verifies an
// initialization error remains the constructor result even if cleanup panics.
func TestPageRuntimeOwnerInitializationErrorSurvivesCleanupPanic(t *testing.T) {
	wantErr := errors.New("initialization failure sentinel")
	var initializedRuntime *headlessjs.Runtime
	cleanupCalls := 0
	owner, err := newPageRuntimeOwnerForGeneration(
		context.Background(),
		54,
		func(runtime *headlessjs.Runtime) error {
			initializedRuntime = runtime
			return wantErr
		},
		nil,
		func(runtime *headlessjs.Runtime) {
			cleanupCalls++
			if runtime != initializedRuntime {
				t.Errorf("cleanup Runtime = %p, want initialized Runtime %p", runtime, initializedRuntime)
			}
			panic("cleanup panic sentinel")
		},
	)
	if owner != nil {
		owner.close()
		t.Fatal("owner = non-nil, want nil after initialization error")
	}
	if !errors.Is(err, wantErr) {
		t.Fatalf("constructor error = %v, want original initialization error %v", err, wantErr)
	}
	if cleanupCalls != 1 {
		t.Fatalf("cleanup calls = %d, want exactly 1", cleanupCalls)
	}
}


// TestPageRuntimeOwnerInitializationCancellationTakesPrecedence verifies that
// parent cancellation wins over an initialization callback error when both
// become observable before constructor handoff.
func TestPageRuntimeOwnerInitializationCancellationTakesPrecedence(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	initializationStarted := make(chan struct{})
	releaseInitialization := make(chan struct{})
	type constructionResult struct {
		owner *pageRuntimeOwner
		err   error
	}
	constructed := make(chan constructionResult, 1)
	cleanupCalls := 0
	go func() {
		owner, err := newPageRuntimeOwnerForGeneration(
			ctx,
			55,
			func(*headlessjs.Runtime) error {
				close(initializationStarted)
				<-releaseInitialization
				return errors.New("initialization callback error")
			},
			nil,
			func(*headlessjs.Runtime) {
				cleanupCalls++
			},
		)
		constructed <- constructionResult{owner: owner, err: err}
	}()

	select {
	case <-initializationStarted:
	case <-time.After(time.Second):
		close(releaseInitialization)
		t.Fatal("initialization callback did not start")
	}
	cancel()
	close(releaseInitialization)

	select {
	case result := <-constructed:
		if result.owner != nil {
			result.owner.close()
			t.Fatal("owner = non-nil, want nil after parent cancellation")
		}
		if !errors.Is(result.err, context.Canceled) {
			t.Fatalf("constructor error = %v, want context.Canceled", result.err)
		}
	case <-time.After(time.Second):
		t.Fatal("constructor did not return after initialization cancellation")
	}
	if cleanupCalls != 1 {
		t.Fatalf("cleanup calls = %d, want exactly 1", cleanupCalls)
	}
}


// TestPageRuntimeOwnerRunsCleanupWhenParentIsAlreadyCanceled verifies that
// startup cancellation still runs cleanup before constructor handoff.
func TestPageRuntimeOwnerRunsCleanupWhenParentIsAlreadyCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	var cleanupRuntime *headlessjs.Runtime
	cleanupCalls := 0
	owner, err := newPageRuntimeOwnerForGeneration(
		ctx,
		56,
		nil,
		nil,
		func(runtime *headlessjs.Runtime) {
			cleanupRuntime = runtime
			cleanupCalls++
		},
	)
	if owner != nil {
		owner.close()
		t.Fatal("owner = non-nil, want nil after startup cancellation")
	}
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("constructor error = %v, want context.Canceled", err)
	}
	if cleanupRuntime == nil {
		t.Fatal("cleanup Runtime = nil, want initialized Runtime")
	}
	if cleanupCalls != 1 {
		t.Fatalf("cleanup calls = %d, want exactly 1", cleanupCalls)
	}
}

// TestPageRuntimeOwnerRequestCancellationTakesPrecedenceOverParent verifies a request's own cancellation remains the reported error
// when the parent owner context is canceled while the callback is in flight.
func TestPageRuntimeOwnerRequestCancellationTakesPrecedenceOverParent(t *testing.T) {
	ownerCtx, cancelOwner := context.WithCancel(context.Background())
	defer cancelOwner()
	owner, err := newPageRuntimeOwnerForGeneration(ownerCtx, 57, nil)
	if err != nil {
		t.Fatalf("create Runtime owner: %v", err)
	}
	defer owner.close()

	requestCtx, cancelRequest := context.WithCancel(context.Background())
	defer cancelRequest()
	callbackStarted := make(chan struct{})
	releaseCallback := make(chan struct{})
	requestResult := make(chan error, 1)
	go func() {
		_, requestErr := owner.doForGeneration(requestCtx, 57, func(*headlessjs.Runtime) (any, error) {
			close(callbackStarted)
			<-releaseCallback
			return "completed", nil
		})
		requestResult <- requestErr
	}()

	select {
	case <-callbackStarted:
	case <-time.After(time.Second):
		close(releaseCallback)
		t.Fatal("request callback did not start")
	}
	cancelOwner()
	cancelRequest()
	close(releaseCallback)

	select {
	case requestErr := <-requestResult:
		if !errors.Is(requestErr, context.Canceled) {
			t.Fatalf("request error = %v, want request context cancellation", requestErr)
		}
	case <-time.After(time.Second):
		t.Fatal("request did not finish after both contexts were canceled")
	}
}

// TestPageRuntimeOwnerPreCanceledCleanupPanicPreservesContextError verifies cleanup panic cannot replace startup cancellation.
func TestPageRuntimeOwnerPreCanceledCleanupPanicPreservesContextError(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	cleanupCalls := 0
	owner, err := newPageRuntimeOwnerForGeneration(
		ctx,
		58,
		nil,
		nil,
		func(*headlessjs.Runtime) {
			cleanupCalls++
			panic("pre-canceled cleanup sentinel")
		},
	)
	if owner != nil {
		owner.close()
		t.Fatal("owner = non-nil, want nil after startup cancellation")
	}
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("constructor error = %v, want context.Canceled", err)
	}
	if cleanupCalls != 1 {
		t.Fatalf("cleanup calls = %d, want exactly 1", cleanupCalls)
	}
}


// TestPageRuntimeOwnerRequestPanicDoesNotOverrideCancellation verifies that
// request-context cancellation remains the primary result when the in-flight
// host callback also panics before returning to the Runtime owner.
func TestPageRuntimeOwnerRequestPanicDoesNotOverrideCancellation(t *testing.T) {
	ownerCtx, cancelOwner := context.WithCancel(context.Background())
	defer cancelOwner()
	owner, err := newPageRuntimeOwnerForGeneration(ownerCtx, 59, nil)
	if err != nil {
		t.Fatalf("create Runtime owner: %v", err)
	}
	defer owner.close()

	requestCtx, cancelRequest := context.WithCancel(context.Background())
	defer cancelRequest()
	callbackStarted := make(chan struct{})
	releaseCallback := make(chan struct{})
	type requestResult struct {
		value any
		err   error
	}
	result := make(chan requestResult, 1)
	go func() {
		value, requestErr := owner.doForGeneration(requestCtx, 59, func(*headlessjs.Runtime) (any, error) {
			close(callbackStarted)
			<-releaseCallback
			panic("canceled request callback sentinel")
		})
		result <- requestResult{value: value, err: requestErr}
	}()

	select {
	case <-callbackStarted:
	case <-time.After(time.Second):
		close(releaseCallback)
		t.Fatal("request callback did not start")
	}
	cancelRequest()
	cancelOwner()
	close(releaseCallback)

	select {
	case got := <-result:
		if !errors.Is(got.err, context.Canceled) {
			t.Fatalf("request error = %v, want context.Canceled to take precedence over callback panic", got.err)
		}
		if got.value != nil {
			t.Fatalf("request value = %v, want nil after cancellation", got.value)
		}
	case <-time.After(time.Second):
		t.Fatal("request did not finish after cancellation and callback panic")
	}
}


// TestPageRuntimeOwnerRejectsInvalidConstructionAndNilReceiverCalls verifies
// constructor arguments and nil-owner API calls fail safely without starting
// callbacks or panicking.
func TestPageRuntimeOwnerRejectsInvalidConstructionAndNilReceiverCalls(t *testing.T) {
	initializeCalls := 0
	initialize := func(*headlessjs.Runtime) error {
		initializeCalls++
		return nil
	}

	if owner, err := newPageRuntimeOwnerForGeneration(context.Background(), 0, initialize); err == nil || owner != nil {
		t.Fatalf("zero-generation constructor = (%v, %v), want (nil, error)", owner, err)
	}
	if owner, err := newPageRuntimeOwnerForGeneration(nil, 60, initialize); err == nil || owner != nil {
		t.Fatalf("nil-context constructor = (%v, %v), want (nil, error)", owner, err)
	}
	if initializeCalls != 0 {
		t.Fatalf("invalid constructors invoked initialization %d times, want 0", initializeCalls)
	}

	var owner *pageRuntimeOwner
	if _, err := owner.do(context.Background(), func(*headlessjs.Runtime) (any, error) {
		t.Fatal("nil-owner request callback must not run")
		return nil, nil
	}); !errors.Is(err, errPageRuntimeOwnerClosed) {
		t.Fatalf("nil-owner do error = %v, want %v", err, errPageRuntimeOwnerClosed)
	}
	if _, err := owner.doForGeneration(context.Background(), 60, func(*headlessjs.Runtime) (any, error) {
		t.Fatal("nil-owner generation request callback must not run")
		return nil, nil
	}); !errors.Is(err, errPageRuntimeOwnerClosed) {
		t.Fatalf("nil-owner doForGeneration error = %v, want %v", err, errPageRuntimeOwnerClosed)
	}
	if err := owner.enqueueHostCompletion(pageRuntimeHostCompletion{}); !errors.Is(err, errPageRuntimeOwnerClosed) {
		t.Fatalf("nil-owner enqueue error = %v, want %v", err, errPageRuntimeOwnerClosed)
	}
	if err := owner.enqueueNextHostCompletion(pageRuntimeHostCompletion{}); !errors.Is(err, errPageRuntimeOwnerClosed) {
		t.Fatalf("nil-owner enqueue-next error = %v, want %v", err, errPageRuntimeOwnerClosed)
	}
	owner.notify()
	owner.close()
}


// TestPageRuntimeOwnerRejectedCompletionsDoNotConsumeIDs verifies malformed
// and stale completion publications are rejected without advancing the shared
// sequence or occupying queue capacity.
func TestPageRuntimeOwnerRejectedCompletionsDoNotConsumeIDs(t *testing.T) {
	owner, err := newPageRuntimeOwnerForGeneration(context.Background(), 61, nil)
	if err != nil {
		t.Fatalf("create Runtime owner: %v", err)
	}
	defer owner.close()

	activeStarted := make(chan struct{})
	releaseActive := make(chan struct{})
	var releaseOnce sync.Once
	release := func() { releaseOnce.Do(func() { close(releaseActive) }) }
	defer release()
	activeResult := make(chan error, 1)
	go func() {
		_, requestErr := owner.doForGeneration(context.Background(), 61, func(*headlessjs.Runtime) (any, error) {
			close(activeStarted)
			<-releaseActive
			return nil, nil
		})
		activeResult <- requestErr
	}()
	select {
	case <-activeStarted:
	case <-time.After(time.Second):
		t.Fatal("active owner request did not start")
	}

	validApply := func(*headlessjs.Runtime, any, error) {}
	invalid := []struct {
		name       string
		completion pageRuntimeHostCompletion
		wantErr    error
	}{
		{
			name: "zero generation",
			completion: pageRuntimeHostCompletion{
				id: 1, kind: "invalid", apply: validApply,
			},
			wantErr: errPageRuntimeOwnerInvalidCompletion,
		},
		{
			name: "empty kind",
			completion: pageRuntimeHostCompletion{
				generation: 61, id: 1, apply: validApply,
			},
			wantErr: errPageRuntimeOwnerInvalidCompletion,
		},
		{
			name: "missing apply callback",
			completion: pageRuntimeHostCompletion{
				generation: 61, id: 1, kind: "invalid",
			},
			wantErr: errPageRuntimeOwnerInvalidCompletion,
		},
		{
			name: "zero explicit ID",
			completion: pageRuntimeHostCompletion{
				generation: 61, kind: "invalid", apply: validApply,
			},
			wantErr: errPageRuntimeOwnerInvalidCompletion,
		},
		{
			name: "stale generation",
			completion: pageRuntimeHostCompletion{
				generation: 60, id: 1, kind: "stale", apply: validApply,
			},
			wantErr: errPageRuntimeOwnerStaleGeneration,
		},
	}
	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if gotErr := owner.enqueueHostCompletion(tc.completion); !errors.Is(gotErr, tc.wantErr) {
				t.Fatalf("enqueue error = %v, want %v", gotErr, tc.wantErr)
			}
			if got := owner.completionSequence.Load(); got != 0 {
				t.Fatalf("rejected completion consumed ID: sequence = %d, want 0", got)
			}
			if got := len(owner.completions); got != 0 {
				t.Fatalf("rejected completion occupied queue: len = %d, want 0", got)
			}
		})
	}

	if err := owner.enqueueNextHostCompletion(pageRuntimeHostCompletion{
		generation: 61,
		kind:       "first-valid",
		apply:      validApply,
	}); err != nil {
		t.Fatalf("enqueue first valid completion after rejections: %v", err)
	}
	if got := owner.completionSequence.Load(); got != 1 {
		t.Fatalf("sequence after first valid completion = %d, want 1", got)
	}
	queued := <-owner.completions
	if queued.id != 1 {
		t.Fatalf("first valid completion ID = %d, want 1", queued.id)
	}

	release()
	select {
	case requestErr := <-activeResult:
		if requestErr != nil {
			t.Fatalf("active request returned error: %v", requestErr)
		}
	case <-time.After(time.Second):
		t.Fatal("active request did not finish after release")
	}
}


// TestPageRuntimeOwnerClosedPublicationTakesPrecedenceOverPayloadValidation
// verifies shutdown consistently wins over malformed or stale payload errors.
func TestPageRuntimeOwnerClosedPublicationTakesPrecedenceOverPayloadValidation(t *testing.T) {
	owner, err := newPageRuntimeOwnerForGeneration(context.Background(), 62, nil)
	if err != nil {
		t.Fatalf("create Runtime owner: %v", err)
	}
	owner.close()

	cases := []struct {
		name       string
		completion pageRuntimeHostCompletion
	}{
		{
			name: "zero-value completion",
			completion: pageRuntimeHostCompletion{},
		},
		{
			name: "malformed completion",
			completion: pageRuntimeHostCompletion{
				generation: 62,
				id:         1,
			},
		},
		{
			name: "stale generation",
			completion: pageRuntimeHostCompletion{
				generation: 61,
				id:         1,
				kind:       "stale",
				apply:      func(*headlessjs.Runtime, any, error) {},
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if gotErr := owner.enqueueHostCompletion(tc.completion); !errors.Is(gotErr, errPageRuntimeOwnerClosed) {
				t.Fatalf("enqueue after close error = %v, want %v", gotErr, errPageRuntimeOwnerClosed)
			}
		})
	}

	if err := owner.enqueueNextHostCompletion(pageRuntimeHostCompletion{
		generation: 62,
		kind:       "generated-after-close",
		apply:      func(*headlessjs.Runtime, any, error) {},
	}); !errors.Is(err, errPageRuntimeOwnerClosed) {
		t.Fatalf("generated enqueue after close error = %v, want %v", err, errPageRuntimeOwnerClosed)
	}
	if got := owner.completionSequence.Load(); got != 0 {
		t.Fatalf("closed publication changed completion sequence to %d, want 0", got)
	}
	if got := len(owner.completions); got != 0 {
		t.Fatalf("closed publication queued %d completions, want 0", got)
	}
}


func TestPageRuntimeOwnerFullQueueDoesNotConsumeExplicitCompletionID(t *testing.T) {
	owner, err := newPageRuntimeOwnerForGeneration(context.Background(), 63, nil)
	if err != nil {
		t.Fatalf("create Runtime owner: %v", err)
	}
	defer owner.close()

	activeStarted := make(chan struct{})
	releaseActive := make(chan struct{})
	var releaseOnce sync.Once
	release := func() { releaseOnce.Do(func() { close(releaseActive) }) }
	defer release()

	activeResult := make(chan error, 1)
	go func() {
		_, requestErr := owner.doForGeneration(context.Background(), 63, func(*headlessjs.Runtime) (any, error) {
			close(activeStarted)
			<-releaseActive
			return nil, nil
		})
		activeResult <- requestErr
	}()
	select {
	case <-activeStarted:
	case <-time.After(time.Second):
		t.Fatal("active owner request did not start")
	}

	for i := 0; i < cap(owner.completions); i++ {
		if err := owner.enqueueNextHostCompletion(pageRuntimeHostCompletion{
			generation: 63,
			kind:       "fill-before-explicit",
			apply:      func(*headlessjs.Runtime, any, error) {},
		}); err != nil {
			t.Fatalf("fill completion queue at %d: %v", i, err)
		}
	}
	before := owner.completionSequence.Load()
	if before != uint64(cap(owner.completions)) {
		t.Fatalf("sequence after filling queue = %d, want %d", before, cap(owner.completions))
	}

	err = owner.enqueueHostCompletion(pageRuntimeHostCompletion{
		generation: 63,
		id:         ^uint64(0),
		kind:       "explicit-overflow",
		apply:      func(*headlessjs.Runtime, any, error) {},
	})
	if !errors.Is(err, errPageRuntimeOwnerCompletionQueueFull) {
		t.Fatalf("full-queue explicit enqueue error = %v, want %v", err, errPageRuntimeOwnerCompletionQueueFull)
	}
	if got := owner.completionSequence.Load(); got != before {
		t.Fatalf("rejected explicit ID changed sequence: got %d, want %d", got, before)
	}

	// Free exactly one slot without allowing the owner goroutine to consume
	// the queue, then prove the automatic path can still allocate the next ID.
	<-owner.completions
	if err := owner.enqueueNextHostCompletion(pageRuntimeHostCompletion{
		generation: 63,
		kind:       "generated-after-explicit-overflow",
		apply:      func(*headlessjs.Runtime, any, error) {},
	}); err != nil {
		t.Fatalf("generated enqueue after rejected explicit ID: %v", err)
	}
	want := before + 1
	if got := owner.completionSequence.Load(); got != want {
		t.Fatalf("sequence after generated retry = %d, want %d", got, want)
	}

	release()
	select {
	case requestErr := <-activeResult:
		if requestErr != nil {
			t.Fatalf("active request returned error: %v", requestErr)
		}
	case <-time.After(time.Second):
		t.Fatal("active request did not finish")
	}
}


func TestPageRuntimeOwnerCompletionApplyReceivesOriginalPayloadAndError(t *testing.T) {
	owner, err := newPageRuntimeOwnerForGeneration(context.Background(), 64, nil)
	if err != nil {
		t.Fatalf("create Runtime owner: %v", err)
	}
	defer owner.close()

	activeStarted := make(chan struct{})
	releaseActive := make(chan struct{})
	var releaseOnce sync.Once
	release := func() { releaseOnce.Do(func() { close(releaseActive) }) }
	defer release()

	activeResult := make(chan error, 1)
	go func() {
		_, requestErr := owner.doForGeneration(context.Background(), 64, func(*headlessjs.Runtime) (any, error) {
			close(activeStarted)
			<-releaseActive
			return nil, nil
		})
		activeResult <- requestErr
	}()
	select {
	case <-activeStarted:
	case <-time.After(time.Second):
		t.Fatal("active owner request did not start")
	}

	type payload struct {
		value string
	}
	wantData := &payload{value: "host-owned-result"}
	wantErr := errors.New("host operation failed")
	type appliedResult struct {
		runtime *headlessjs.Runtime
		data    any
		err     error
	}
	applied := make(chan appliedResult, 1)
	var applyCount atomic.Int32
	if err := owner.enqueueNextHostCompletion(pageRuntimeHostCompletion{
		generation: 64,
		kind:       "payload-error-forwarding",
		data:       wantData,
		err:        wantErr,
		apply: func(runtime *headlessjs.Runtime, data any, completionErr error) {
			applyCount.Add(1)
			applied <- appliedResult{runtime: runtime, data: data, err: completionErr}
		},
	}); err != nil {
		t.Fatalf("enqueue host completion: %v", err)
	}

	release()
	select {
	case requestErr := <-activeResult:
		if requestErr != nil {
			t.Fatalf("active request returned error: %v", requestErr)
		}
	case <-time.After(time.Second):
		t.Fatal("active request did not finish")
	}

	select {
	case got := <-applied:
		if got.runtime == nil {
			t.Fatal("completion apply received nil Runtime")
		}
		if got.data != wantData {
			t.Fatalf("completion data = %#v, want original payload pointer %#v", got.data, wantData)
		}
		if got.err != wantErr {
			t.Fatalf("completion error = %v, want original error %v", got.err, wantErr)
		}
	case <-time.After(time.Second):
		t.Fatal("completion apply callback was not invoked")
	}
	if got := applyCount.Load(); got != 1 {
		t.Fatalf("completion apply count = %d, want exactly 1", got)
	}
}


func TestPageRuntimeOwnerHostErrorStillAppliesAndWakesRuntime(t *testing.T) {
	var wakeCalls atomic.Int32
	owner, err := newPageRuntimeOwnerForGeneration(context.Background(), 65, nil, func(*headlessjs.Runtime) {
		wakeCalls.Add(1)
	})
	if err != nil {
		t.Fatalf("create Runtime owner: %v", err)
	}
	defer owner.close()

	wantErr := errors.New("host fetch failed")
	applied := make(chan error, 1)
	var applyCount atomic.Int32
	var discardCount atomic.Int32
	if err := owner.enqueueNextHostCompletion(pageRuntimeHostCompletion{
		generation: 65,
		kind:       "host-error-is-payload",
		err:        wantErr,
		apply: func(_ *headlessjs.Runtime, _ any, completionErr error) {
			applyCount.Add(1)
			applied <- completionErr
		},
		discard: func(error) {
			discardCount.Add(1)
		},
	}); err != nil {
		t.Fatalf("enqueue completion with host error: %v", err)
	}

	select {
	case gotErr := <-applied:
		if gotErr != wantErr {
			t.Fatalf("apply received error = %v, want original host error %v", gotErr, wantErr)
		}
	case <-time.After(time.Second):
		t.Fatal("completion with host error was not applied")
	}

	deadline := time.After(time.Second)
	for wakeCalls.Load() == 0 {
		select {
		case <-deadline:
			t.Fatal("Runtime wake checkpoint did not run after applying host error")
		default:
			time.Sleep(time.Millisecond)
		}
	}
	if got := applyCount.Load(); got != 1 {
		t.Fatalf("apply count = %d, want exactly 1", got)
	}
	if got := discardCount.Load(); got != 0 {
		t.Fatalf("discard count = %d, want 0 for a successfully applied host error", got)
	}
	if got := wakeCalls.Load(); got != 1 {
		t.Fatalf("wake checkpoint count = %d, want exactly 1", got)
	}
}


func TestPageRuntimeOwnerContainsDiscardPanicAfterApplyPanic(t *testing.T) {
	owner, err := newPageRuntimeOwnerForGeneration(context.Background(), 66, nil)
	if err != nil {
		t.Fatalf("create Runtime owner: %v", err)
	}
	defer owner.close()

	activeStarted := make(chan struct{})
	releaseActive := make(chan struct{})
	var releaseOnce sync.Once
	release := func() { releaseOnce.Do(func() { close(releaseActive) }) }
	defer release()

	activeResult := make(chan error, 1)
	go func() {
		_, requestErr := owner.doForGeneration(context.Background(), 66, func(*headlessjs.Runtime) (any, error) {
			close(activeStarted)
			<-releaseActive
			return nil, nil
		})
		activeResult <- requestErr
	}()
	select {
	case <-activeStarted:
	case <-time.After(time.Second):
		t.Fatal("active owner request did not start")
	}

	var firstApply atomic.Int32
	var firstDiscard atomic.Int32
	var nextApply atomic.Int32
	if err := owner.enqueueNextHostCompletion(pageRuntimeHostCompletion{
		generation: 66,
		kind:       "apply-and-discard-panic",
		apply: func(*headlessjs.Runtime, any, error) {
			firstApply.Add(1)
			panic("apply callback sentinel")
		},
		discard: func(err error) {
			firstDiscard.Add(1)
			if err == nil || !strings.Contains(err.Error(), "apply callback sentinel") {
				t.Errorf("discard error = %v, want recovered apply panic", err)
			}
			panic("discard callback sentinel")
		},
	}); err != nil {
		t.Fatalf("enqueue panicking completion: %v", err)
	}

	nextApplied := make(chan struct{}, 1)
	if err := owner.enqueueNextHostCompletion(pageRuntimeHostCompletion{
		generation: 66,
		kind:       "after-discard-panic",
		apply: func(*headlessjs.Runtime, any, error) {
			nextApply.Add(1)
			nextApplied <- struct{}{}
		},
	}); err != nil {
		t.Fatalf("enqueue follow-up completion: %v", err)
	}

	release()
	select {
	case requestErr := <-activeResult:
		if requestErr != nil {
			t.Fatalf("active request returned error: %v", requestErr)
		}
	case <-time.After(time.Second):
		t.Fatal("active owner request did not finish")
	}
	select {
	case <-nextApplied:
	case <-time.After(time.Second):
		t.Fatal("owner stopped servicing completions after discard callback panic")
	}

	if got := firstApply.Load(); got != 1 {
		t.Fatalf("first apply count = %d, want exactly 1", got)
	}
	if got := firstDiscard.Load(); got != 1 {
		t.Fatalf("first discard count = %d, want exactly 1", got)
	}
	if got := nextApply.Load(); got != 1 {
		t.Fatalf("follow-up apply count = %d, want exactly 1", got)
	}
}


func TestPageRuntimeOwnerCompletionWakePanicDoesNotBlockFollowingCompletion(t *testing.T) {
	var wakeCalls atomic.Int32
	wakeObserved := make(chan struct{}, 2)
	owner, err := newPageRuntimeOwnerForGeneration(context.Background(), 67, nil, func(*headlessjs.Runtime) {
		wakeCalls.Add(1)
		wakeObserved <- struct{}{}
		panic("completion wake sentinel")
	})
	if err != nil {
		t.Fatalf("create Runtime owner: %v", err)
	}
	defer owner.close()

	activeStarted := make(chan struct{})
	releaseActive := make(chan struct{})
	var releaseOnce sync.Once
	release := func() { releaseOnce.Do(func() { close(releaseActive) }) }
	defer release()

	activeResult := make(chan error, 1)
	go func() {
		_, requestErr := owner.doForGeneration(context.Background(), 67, func(*headlessjs.Runtime) (any, error) {
			close(activeStarted)
			<-releaseActive
			return nil, nil
		})
		activeResult <- requestErr
	}()
	select {
	case <-activeStarted:
	case <-time.After(time.Second):
		t.Fatal("active owner request did not start")
	}

	var applied atomic.Int32
	var discarded atomic.Int32
	firstApplied := make(chan struct{}, 1)
	secondApplied := make(chan struct{}, 1)
	for i, signal := range []chan struct{}{firstApplied, secondApplied} {
		signal := signal
		if err := owner.enqueueNextHostCompletion(pageRuntimeHostCompletion{
			generation: 67,
			kind:       fmt.Sprintf("wake-panic-%d", i+1),
			apply: func(*headlessjs.Runtime, any, error) {
				applied.Add(1)
				signal <- struct{}{}
			},
			discard: func(error) {
				discarded.Add(1)
			},
		}); err != nil {
			t.Fatalf("enqueue completion %d: %v", i+1, err)
		}
	}

	release()
	select {
	case requestErr := <-activeResult:
		if requestErr != nil {
			t.Fatalf("active request returned error: %v", requestErr)
		}
	case <-time.After(time.Second):
		t.Fatal("active request did not finish")
	}
	for i, signal := range []chan struct{}{firstApplied, secondApplied} {
		select {
		case <-signal:
		case <-time.After(time.Second):
			t.Fatalf("completion %d was not applied after wake-handler panic", i+1)
		}
	}
	// Completion apply signals before the owner invokes the wake handler.
	// Synchronize with both callbacks instead of racing the second checkpoint.
	for i := 0; i < 2; i++ {
		select {
		case <-wakeObserved:
		case <-time.After(time.Second):
			t.Fatalf("wake-handler call %d did not occur", i+1)
		}
	}

	if got := applied.Load(); got != 2 {
		t.Fatalf("completion apply count = %d, want 2", got)
	}
	if got := wakeCalls.Load(); got != 2 {
		t.Fatalf("completion wake-handler calls = %d, want 2", got)
	}
	if got := discarded.Load(); got != 0 {
		t.Fatalf("discard count = %d, want 0 for successful apply callbacks", got)
	}
}


// TestPageRuntimeOwnerWakeHandlerPanicDoesNotBlockRequests verifies a panic
// from an ordinary job-queue wake checkpoint is contained and does not stop
// subsequent Runtime-owner requests.
func TestPageRuntimeOwnerWakeHandlerPanicDoesNotBlockRequests(t *testing.T) {
	wakeCalled := make(chan struct{}, 1)
	owner, err := newPageRuntimeOwnerForGeneration(context.Background(), 68, nil, func(*headlessjs.Runtime) {
		wakeCalled <- struct{}{}
		panic("ordinary wake sentinel")
	})
	if err != nil {
		t.Fatalf("create Runtime owner: %v", err)
	}
	defer owner.close()

	owner.notify()
	select {
	case <-wakeCalled:
	case <-time.After(time.Second):
		t.Fatal("ordinary wake handler was not invoked")
	}

	result, err := owner.doForGeneration(context.Background(), 68, func(*headlessjs.Runtime) (any, error) {
		return "request-after-wake-panic", nil
	})
	if err != nil {
		t.Fatalf("request after wake-handler panic: %v", err)
	}
	if got, want := result, "request-after-wake-panic"; got != want {
		t.Fatalf("request result after wake-handler panic = %#v, want %q", got, want)
	}
}


// TestPageRuntimeOwnerParentCancellationWaitsForInFlightWakeHandler verifies
// parent cancellation does not run cleanup or close the owner while a host wake
// callback is still executing, and that cleanup runs after the callback exits.
func TestPageRuntimeOwnerCloseWaitsForInFlightWakeHandler(t *testing.T) {
	var wakeCalls atomic.Int32
	var cleanupCalls atomic.Int32
	wakeStarted := make(chan struct{})
	releaseWake := make(chan struct{})
	var releaseOnce sync.Once
	release := func() { releaseOnce.Do(func() { close(releaseWake) }) }
	defer release()

	owner, err := newPageRuntimeOwnerForGeneration(
		context.Background(),
		82,
		nil,
		func(*headlessjs.Runtime) {
			wakeCalls.Add(1)
			close(wakeStarted)
			<-releaseWake
		},
		func(*headlessjs.Runtime) { cleanupCalls.Add(1) },
	)
	if err != nil {
		t.Fatalf("create Runtime owner: %v", err)
	}

	owner.notify()
	select {
	case <-wakeStarted:
	case <-time.After(time.Second):
		t.Fatal("ordinary wake handler did not start")
	}

	closeDone := make(chan struct{})
	go func() {
		owner.close()
		close(closeDone)
	}()
	select {
	case <-closeDone:
		t.Fatal("Close returned while the ordinary wake handler was still running")
	case <-time.After(25 * time.Millisecond):
	}
	if got := cleanupCalls.Load(); got != 0 {
		t.Fatalf("cleanup calls before ordinary wake handler returned = %d, want 0", got)
	}

	release()
	select {
	case <-closeDone:
	case <-time.After(time.Second):
		t.Fatal("Close did not return after the ordinary wake handler returned")
	}
	if got := wakeCalls.Load(); got != 1 {
		t.Fatalf("ordinary wake handler calls = %d, want exactly once", got)
	}
	if got := cleanupCalls.Load(); got != 1 {
		t.Fatalf("cleanup calls = %d, want exactly once", got)
	}
}


func TestPageRuntimeOwnerParentCancellationWaitsForInFlightWakeHandler(t *testing.T) {
	ownerCtx, cancelOwner := context.WithCancel(context.Background())
	var wakeCalls atomic.Int32
	var cleanupCalls atomic.Int32
	wakeStarted := make(chan struct{})
	releaseWake := make(chan struct{})
	owner, err := newPageRuntimeOwnerForGeneration(
		ownerCtx,
		78,
		nil,
		func(*headlessjs.Runtime) {
			wakeCalls.Add(1)
			close(wakeStarted)
			<-releaseWake
		},
		func(*headlessjs.Runtime) {
			cleanupCalls.Add(1)
		},
	)
	if err != nil {
		cancelOwner()
		t.Fatalf("create Runtime owner: %v", err)
	}

	owner.notify()
	select {
	case <-wakeStarted:
	case <-time.After(time.Second):
		close(releaseWake)
		owner.close()
		cancelOwner()
		t.Fatal("wake handler did not start")
	}

	cancelOwner()
	select {
	case <-owner.done:
		close(releaseWake)
		t.Fatal("owner finished while the wake handler was still running")
	default:
	}
	if got := cleanupCalls.Load(); got != 0 {
		t.Fatalf("cleanup handler calls before wake handler returned = %d, want 0", got)
	}

	close(releaseWake)
	select {
	case <-owner.done:
	case <-time.After(time.Second):
		t.Fatal("owner did not finish after the wake handler returned")
	}
	if got := wakeCalls.Load(); got != 1 {
		t.Fatalf("wake handler calls = %d, want exactly once", got)
	}
	if got := cleanupCalls.Load(); got != 1 {
		t.Fatalf("cleanup handler calls = %d, want exactly once", got)
	}
	owner.close()
}


// TestPageRuntimeOwnerParentCancellationWaitsForCompletionWakeHandler verifies
// parent cancellation waits for the wake callback triggered by an applied
// completion before shutting down the Runtime and running cleanup.
func TestPageRuntimeOwnerParentCancellationWaitsForCompletionWakeHandler(t *testing.T) {
	ownerCtx, cancelOwner := context.WithCancel(context.Background())
	var applyCalls atomic.Int32
	var wakeCalls atomic.Int32
	var discardCalls atomic.Int32
	var cleanupCalls atomic.Int32
	wakeStarted := make(chan struct{})
	releaseWake := make(chan struct{})
	owner, err := newPageRuntimeOwnerForGeneration(
		ownerCtx,
		79,
		nil,
		func(*headlessjs.Runtime) {
			wakeCalls.Add(1)
			close(wakeStarted)
			<-releaseWake
		},
		func(*headlessjs.Runtime) {
			cleanupCalls.Add(1)
		},
	)
	if err != nil {
		cancelOwner()
		t.Fatalf("create Runtime owner: %v", err)
	}

	if err := owner.enqueueNextHostCompletion(pageRuntimeHostCompletion{
		generation: 79,
		kind:       "parent-cancel-during-completion-wake",
		apply: func(*headlessjs.Runtime, any, error) {
			applyCalls.Add(1)
		},
		discard: func(error) {
			discardCalls.Add(1)
		},
	}); err != nil {
		close(releaseWake)
		owner.close()
		cancelOwner()
		t.Fatalf("enqueue host completion: %v", err)
	}

	select {
	case <-wakeStarted:
	case <-time.After(time.Second):
		close(releaseWake)
		owner.close()
		cancelOwner()
		t.Fatal("completion wake handler did not start")
	}

	cancelOwner()
	select {
	case <-owner.done:
		close(releaseWake)
		t.Fatal("owner finished while completion wake handler was still running")
	default:
	}
	if got := cleanupCalls.Load(); got != 0 {
		t.Fatalf("cleanup calls before completion wake handler returned = %d, want 0", got)
	}

	close(releaseWake)
	select {
	case <-owner.done:
	case <-time.After(time.Second):
		t.Fatal("owner did not finish after completion wake handler returned")
	}
	if got := applyCalls.Load(); got != 1 {
		t.Fatalf("completion apply calls = %d, want exactly once", got)
	}
	if got := wakeCalls.Load(); got != 1 {
		t.Fatalf("completion wake handler calls = %d, want exactly once", got)
	}
	if got := discardCalls.Load(); got != 0 {
		t.Fatalf("completion discard calls = %d, want 0 for an already-applied completion", got)
	}
	if got := cleanupCalls.Load(); got != 1 {
		t.Fatalf("cleanup calls = %d, want exactly once", got)
	}
	owner.close()
}

 
// TestPageRuntimeOwnerCloseWaitsForCompletionWakeHandler verifies explicit
// Close waits for a wake callback triggered by an already-applied completion.
func TestPageRuntimeOwnerCloseWaitsForCompletionWakeHandler(t *testing.T) {
	var applyCalls atomic.Int32
	var wakeCalls atomic.Int32
	var discardCalls atomic.Int32
	var cleanupCalls atomic.Int32
	wakeStarted := make(chan struct{})
	releaseWake := make(chan struct{})
	owner, err := newPageRuntimeOwnerForGeneration(
		context.Background(),
		81,
		nil,
		func(*headlessjs.Runtime) {
			wakeCalls.Add(1)
			close(wakeStarted)
			<-releaseWake
		},
		func(*headlessjs.Runtime) { cleanupCalls.Add(1) },
	)
	if err != nil {
		t.Fatalf("create Runtime owner: %v", err)
	}
	if err := owner.enqueueNextHostCompletion(pageRuntimeHostCompletion{
		generation: 81,
		kind:       "close-during-completion-wake",
		apply: func(*headlessjs.Runtime, any, error) { applyCalls.Add(1) },
		discard: func(error) { discardCalls.Add(1) },
	}); err != nil {
		close(releaseWake)
		owner.close()
		t.Fatalf("enqueue host completion: %v", err)
	}
	select {
	case <-wakeStarted:
	case <-time.After(time.Second):
		close(releaseWake)
		owner.close()
		t.Fatal("completion wake handler did not start")
	}

	closeReturned := make(chan struct{})
	go func() {
		owner.close()
		close(closeReturned)
	}()
	select {
	case <-closeReturned:
		close(releaseWake)
		t.Fatal("Close returned while completion wake handler was still running")
	case <-time.After(25 * time.Millisecond):
	}
	if got := cleanupCalls.Load(); got != 0 {
		t.Fatalf("cleanup calls before completion wake handler returned = %d, want 0", got)
	}

	close(releaseWake)
	select {
	case <-closeReturned:
	case <-time.After(time.Second):
		t.Fatal("Close did not return after completion wake handler returned")
	}
	if got := applyCalls.Load(); got != 1 {
		t.Fatalf("completion apply calls = %d, want exactly once", got)
	}
	if got := wakeCalls.Load(); got != 1 {
		t.Fatalf("completion wake handler calls = %d, want exactly once", got)
	}
	if got := discardCalls.Load(); got != 0 {
		t.Fatalf("discard calls = %d, want 0 for an already-applied completion", got)
	}
	if got := cleanupCalls.Load(); got != 1 {
		t.Fatalf("cleanup calls = %d, want exactly once", got)
	}
}


// TestPageRuntimeOwnerRequestPanicReturnsErrorAndKeepsOwnerAlive verifies a
// panicking request callback is converted into an error and does not terminate
// the Runtime owner or prevent later requests.
func TestPageRuntimeOwnerRequestPanicReturnsErrorAndKeepsOwnerAlive(t *testing.T) {
	owner, err := newPageRuntimeOwnerForGeneration(context.Background(), 69, nil)
	if err != nil {
		t.Fatalf("create Runtime owner: %v", err)
	}
	defer owner.close()

	_, err = owner.doForGeneration(context.Background(), 69, func(*headlessjs.Runtime) (any, error) {
		panic("request callback sentinel")
	})
	if err == nil || !strings.Contains(err.Error(), "request callback sentinel") {
		t.Fatalf("panicking request error = %v, want recovered panic", err)
	}

	result, err := owner.doForGeneration(context.Background(), 69, func(*headlessjs.Runtime) (any, error) {
		return "request-after-request-panic", nil
	})
	if err != nil {
		t.Fatalf("request after callback panic: %v", err)
	}
	if got, want := result, "request-after-request-panic"; got != want {
		t.Fatalf("request result after callback panic = %#v, want %q", got, want)
	}
}


// TestPageRuntimeOwnerRequestErrorPreservesIdentityAndKeepsOwnerAlive verifies
// ordinary request errors are returned unchanged and do not poison later
// requests on the same Runtime owner.
func TestPageRuntimeOwnerRequestErrorPreservesIdentityAndKeepsOwnerAlive(t *testing.T) {
	owner, err := newPageRuntimeOwnerForGeneration(context.Background(), 70, nil)
	if err != nil {
		t.Fatalf("create Runtime owner: %v", err)
	}
	defer owner.close()

	wantErr := errors.New("request operation failed")
	value, err := owner.doForGeneration(context.Background(), 70, func(*headlessjs.Runtime) (any, error) {
		return "partial-result", wantErr
	})
	if err != wantErr {
		t.Fatalf("request error = %v, want original error identity %v", err, wantErr)
	}
	if value != "partial-result" {
		t.Fatalf("request value = %#v, want partial result alongside error", value)
	}

	value, err = owner.doForGeneration(context.Background(), 70, func(*headlessjs.Runtime) (any, error) {
		return "request-after-error", nil
	})
	if err != nil {
		t.Fatalf("request after ordinary callback error: %v", err)
	}
	if value != "request-after-error" {
		t.Fatalf("request result after ordinary callback error = %#v, want request-after-error", value)
	}
}


// TestPageRuntimeOwnerConcurrentCloseRunsCleanupExactlyOnce stresses
// idempotent shutdown and verifies concurrent callers share one cleanup.
func TestPageRuntimeOwnerConcurrentCloseRunsCleanupExactlyOnce(t *testing.T) {
	var cleanupCalls atomic.Int32
	owner, err := newPageRuntimeOwnerForGeneration(
		context.Background(),
		71,
		nil,
		nil,
		func(*headlessjs.Runtime) {
			cleanupCalls.Add(1)
		},
	)
	if err != nil {
		t.Fatalf("create Runtime owner: %v", err)
	}

	const closers = 32
	start := make(chan struct{})
	done := make(chan struct{}, closers)
	for i := 0; i < closers; i++ {
		go func() {
			<-start
			owner.close()
			done <- struct{}{}
		}()
	}
	close(start)

	for i := 0; i < closers; i++ {
		select {
		case <-done:
		case <-time.After(time.Second):
			t.Fatalf("concurrent close caller %d did not return", i+1)
		}
	}
	if got := cleanupCalls.Load(); got != 1 {
		t.Fatalf("cleanup handler calls = %d, want exactly once", got)
	}
	select {
	case <-owner.done:
	default:
		t.Fatal("owner done channel was not closed after concurrent close calls")
	}
}


// TestPageRuntimeOwnerConcurrentCloseAfterParentCancellationKeepsCleanupOnce
// verifies callers can concurrently join a parent-triggered shutdown without
// invoking the cleanup handler more than once.
func TestPageRuntimeOwnerConcurrentCloseAfterParentCancellationKeepsCleanupOnce(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	var cleanupCalls atomic.Int32
	owner, err := newPageRuntimeOwnerForGeneration(
		ctx,
		72,
		nil,
		nil,
		func(*headlessjs.Runtime) {
			cleanupCalls.Add(1)
		},
	)
	if err != nil {
		cancel()
		t.Fatalf("create Runtime owner: %v", err)
	}
	cancel()

	select {
	case <-owner.done:
	case <-time.After(time.Second):
		owner.close()
		t.Fatal("owner did not stop after parent context cancellation")
	}

	const closers = 32
	start := make(chan struct{})
	done := make(chan struct{}, closers)
	for i := 0; i < closers; i++ {
		go func() {
			<-start
			owner.close()
			done <- struct{}{}
		}()
	}
	close(start)

	for i := 0; i < closers; i++ {
		select {
		case <-done:
		case <-time.After(time.Second):
			t.Fatalf("close caller %d did not return after parent shutdown", i+1)
		}
	}
	if got := cleanupCalls.Load(); got != 1 {
		t.Fatalf("cleanup handler calls after parent cancellation = %d, want exactly once", got)
	}
}


// TestPageRuntimeOwnerCloseDuringPanickingRequestReturnsResultAndCleansUp
// verifies shutdown waits for an in-flight host callback, reports its recovered
// panic to the caller, and still executes cleanup exactly once.
func TestPageRuntimeOwnerCloseDuringPanickingRequestReturnsResultAndCleansUp(t *testing.T) {
	var cleanupCalls atomic.Int32
	owner, err := newPageRuntimeOwnerForGeneration(
		context.Background(),
		73,
		nil,
		nil,
		func(*headlessjs.Runtime) {
			cleanupCalls.Add(1)
		},
	)
	if err != nil {
		t.Fatalf("create Runtime owner: %v", err)
	}

	callbackStarted := make(chan struct{})
	releaseCallback := make(chan struct{})
	requestResult := make(chan error, 1)
	go func() {
		_, requestErr := owner.doForGeneration(context.Background(), 73, func(*headlessjs.Runtime) (any, error) {
			close(callbackStarted)
			<-releaseCallback
			panic("in-flight shutdown panic")
		})
		requestResult <- requestErr
	}()

	select {
	case <-callbackStarted:
	case <-time.After(time.Second):
		close(releaseCallback)
		owner.close()
		t.Fatal("request callback did not start")
	}

	closeDone := make(chan struct{})
	go func() {
		owner.close()
		close(closeDone)
	}()
	select {
	case <-owner.stop:
	case <-time.After(time.Second):
		close(releaseCallback)
		owner.close()
		t.Fatal("close did not signal shutdown")
	}

	select {
	case <-closeDone:
		close(releaseCallback)
		t.Fatal("close returned while the request callback was still running")
	default:
	}

	close(releaseCallback)
	select {
	case requestErr := <-requestResult:
		if requestErr == nil || !strings.Contains(requestErr.Error(), "in-flight shutdown panic") {
			t.Fatalf("request error = %v, want recovered in-flight panic", requestErr)
		}
	case <-time.After(time.Second):
		t.Fatal("in-flight request did not receive its callback panic")
	}
	select {
	case <-closeDone:
	case <-time.After(time.Second):
		t.Fatal("close did not return after the request callback finished")
	}
	if got := cleanupCalls.Load(); got != 1 {
		t.Fatalf("cleanup handler calls = %d, want exactly once", got)
	}
}


// TestPageRuntimeOwnerCloseDuringRequestErrorPreservesResultAndCleansUp
// verifies shutdown waits for an in-flight request that returns an ordinary
// error, preserving both its partial value and original error identity.
func TestPageRuntimeOwnerCloseDuringRequestErrorPreservesResultAndCleansUp(t *testing.T) {
	var cleanupCalls atomic.Int32
	owner, err := newPageRuntimeOwnerForGeneration(
		context.Background(),
		74,
		nil,
		nil,
		func(*headlessjs.Runtime) {
			cleanupCalls.Add(1)
		},
	)
	if err != nil {
		t.Fatalf("create Runtime owner: %v", err)
	}

	wantErr := errors.New("in-flight request failure during close")
	callbackStarted := make(chan struct{})
	releaseCallback := make(chan struct{})
	type requestResult struct {
		value any
		err   error
	}
	requestDone := make(chan requestResult, 1)
	go func() {
		value, requestErr := owner.doForGeneration(context.Background(), 74, func(*headlessjs.Runtime) (any, error) {
			close(callbackStarted)
			<-releaseCallback
			return "partial-result", wantErr
		})
		requestDone <- requestResult{value: value, err: requestErr}
	}()

	select {
	case <-callbackStarted:
	case <-time.After(time.Second):
		close(releaseCallback)
		owner.close()
		t.Fatal("request callback did not start")
	}

	closeDone := make(chan struct{})
	go func() {
		owner.close()
		close(closeDone)
	}()
	select {
	case <-owner.stop:
	case <-time.After(time.Second):
		close(releaseCallback)
		owner.close()
		t.Fatal("close did not signal shutdown")
	}
	select {
	case <-closeDone:
		close(releaseCallback)
		t.Fatal("close returned while the request callback was still running")
	default:
	}

	close(releaseCallback)
	select {
	case got := <-requestDone:
		if got.err != wantErr {
			t.Fatalf("request error = %v, want original error identity %v", got.err, wantErr)
		}
		if got.value != "partial-result" {
			t.Fatalf("request value = %#v, want partial-result", got.value)
		}
	case <-time.After(time.Second):
		t.Fatal("in-flight request did not return after callback release")
	}
	select {
	case <-closeDone:
	case <-time.After(time.Second):
		t.Fatal("close did not return after the request callback finished")
	}
	if got := cleanupCalls.Load(); got != 1 {
		t.Fatalf("cleanup handler calls = %d, want exactly once", got)
	}
}


// TestPageRuntimeOwnerCloseDuringCanceledRequestPreservesCancellation
// verifies request cancellation remains the caller-visible result when close
// overlaps an in-flight callback that also returns a value and an error.
func TestPageRuntimeOwnerCloseDuringCanceledRequestPreservesCancellation(t *testing.T) {
	var cleanupCalls atomic.Int32
	owner, err := newPageRuntimeOwnerForGeneration(
		context.Background(),
		75,
		nil,
		nil,
		func(*headlessjs.Runtime) {
			cleanupCalls.Add(1)
		},
	)
	if err != nil {
		t.Fatalf("create Runtime owner: %v", err)
	}

	requestCtx, cancelRequest := context.WithCancel(context.Background())
	defer cancelRequest()
	callbackStarted := make(chan struct{})
	releaseCallback := make(chan struct{})
	callbackErr := errors.New("callback error after request cancellation")
	type requestResult struct {
		value any
		err   error
	}
	requestDone := make(chan requestResult, 1)
	go func() {
		value, requestErr := owner.doForGeneration(requestCtx, 75, func(*headlessjs.Runtime) (any, error) {
			close(callbackStarted)
			<-releaseCallback
			return "must-be-discarded", callbackErr
		})
		requestDone <- requestResult{value: value, err: requestErr}
	}()

	select {
	case <-callbackStarted:
	case <-time.After(time.Second):
		close(releaseCallback)
		owner.close()
		t.Fatal("request callback did not start")
	}

	closeDone := make(chan struct{})
	go func() {
		owner.close()
		close(closeDone)
	}()
	select {
	case <-owner.stop:
	case <-time.After(time.Second):
		close(releaseCallback)
		owner.close()
		t.Fatal("close did not signal shutdown")
	}

	cancelRequest()
	select {
	case <-closeDone:
		close(releaseCallback)
		t.Fatal("close returned while the canceled request callback was still running")
	default:
	}
	close(releaseCallback)

	select {
	case got := <-requestDone:
		if !errors.Is(got.err, context.Canceled) {
			t.Fatalf("request error = %v, want context.Canceled to take precedence", got.err)
		}
		if got.value != nil {
			t.Fatalf("request value = %#v, want nil after request cancellation", got.value)
		}
	case <-time.After(time.Second):
		t.Fatal("canceled in-flight request did not return")
	}
	select {
	case <-closeDone:
	case <-time.After(time.Second):
		t.Fatal("close did not return after canceled request finished")
	}
	if got := cleanupCalls.Load(); got != 1 {
		t.Fatalf("cleanup handler calls = %d, want exactly once", got)
	}
}


// TestPageRuntimeOwnerParentCancellationOverridesRequestError verifies parent
// cancellation clears a partial request result and takes precedence over an
// ordinary callback error after the in-flight callback returns.
func TestPageRuntimeOwnerParentCancellationOverridesRequestError(t *testing.T) {
	ownerCtx, cancelOwner := context.WithCancel(context.Background())
	defer cancelOwner()
	var cleanupCalls atomic.Int32
	owner, err := newPageRuntimeOwnerForGeneration(
		ownerCtx,
		76,
		nil,
		nil,
		func(*headlessjs.Runtime) {
			cleanupCalls.Add(1)
		},
	)
	if err != nil {
		t.Fatalf("create Runtime owner: %v", err)
	}

	callbackStarted := make(chan struct{})
	releaseCallback := make(chan struct{})
	callbackErr := errors.New("request callback error after parent cancellation")
	type requestResult struct {
		value any
		err   error
	}
	requestDone := make(chan requestResult, 1)
	go func() {
		value, requestErr := owner.doForGeneration(context.Background(), 76, func(*headlessjs.Runtime) (any, error) {
			close(callbackStarted)
			<-releaseCallback
			return "must-be-discarded", callbackErr
		})
		requestDone <- requestResult{value: value, err: requestErr}
	}()

	select {
	case <-callbackStarted:
	case <-time.After(time.Second):
		close(releaseCallback)
		owner.close()
		t.Fatal("request callback did not start")
	}

	cancelOwner()
	// CancelFunc publishes cancellation synchronously; release the blocked
	// callback immediately so the owner can observe ctx.Err() on return.
	close(releaseCallback)

	select {
	case got := <-requestDone:
		if !errors.Is(got.err, context.Canceled) {
			t.Fatalf("request error = %v, want parent context cancellation to take precedence", got.err)
		}
		if got.value != nil {
			t.Fatalf("request value = %#v, want nil after parent cancellation", got.value)
		}
	case <-time.After(time.Second):
		t.Fatal("in-flight request did not return after parent cancellation")
	}
	select {
	case <-owner.done:
	case <-time.After(time.Second):
		t.Fatal("owner did not finish after parent cancellation")
	}
	if got := cleanupCalls.Load(); got != 1 {
		t.Fatalf("cleanup handler calls = %d, want exactly once", got)
	}
	owner.close()
}

// TestPageRuntimeOwnerParentCancellationDiscardsSuccessfulRequestResult verifies
// parent cancellation clears a successful in-flight callback result before it
// is published to the caller.
func TestPageRuntimeOwnerParentCancellationDiscardsSuccessfulRequestResult(t *testing.T) {
	ownerCtx, cancelOwner := context.WithCancel(context.Background())
	defer cancelOwner()
	var cleanupCalls atomic.Int32
	owner, err := newPageRuntimeOwnerForGeneration(
		ownerCtx,
		77,
		nil,
		nil,
		func(*headlessjs.Runtime) {
			cleanupCalls.Add(1)
		},
	)
	if err != nil {
		t.Fatalf("create Runtime owner: %v", err)
	}

	callbackStarted := make(chan struct{})
	releaseCallback := make(chan struct{})
	type requestResult struct {
		value any
		err   error
	}
	requestDone := make(chan requestResult, 1)
	go func() {
		value, requestErr := owner.doForGeneration(context.Background(), 77, func(*headlessjs.Runtime) (any, error) {
			close(callbackStarted)
			<-releaseCallback
			return "must-be-discarded", nil
		})
		requestDone <- requestResult{value: value, err: requestErr}
	}()

	select {
	case <-callbackStarted:
	case <-time.After(time.Second):
		close(releaseCallback)
		owner.close()
		t.Fatal("request callback did not start")
	}

	cancelOwner()
	// CancelFunc publishes cancellation synchronously; release the blocked
	// callback immediately so the owner can observe ctx.Err() on return.
	close(releaseCallback)

	select {
	case got := <-requestDone:
		if !errors.Is(got.err, context.Canceled) {
			t.Fatalf("request error = %v, want parent context cancellation", got.err)
		}
		if got.value != nil {
			t.Fatalf("request value = %#v, want nil after parent cancellation", got.value)
		}
	case <-time.After(time.Second):
		t.Fatal("in-flight request did not return after parent cancellation")
	}
	select {
	case <-owner.done:
	case <-time.After(time.Second):
		t.Fatal("owner did not finish after parent cancellation")
	}
	if got := cleanupCalls.Load(); got != 1 {
		t.Fatalf("cleanup handler calls = %d, want exactly once", got)
	}
	owner.close()
}

func TestPageRuntimeOwnerCloseDrainContinuesAfterDiscardPanic(t *testing.T) {
	owner, err := newPageRuntimeOwnerForGeneration(context.Background(), 70, nil)
	if err != nil {
		t.Fatalf("create Runtime owner: %v", err)
	}

	activeStarted := make(chan struct{})
	releaseActive := make(chan struct{})
	var releaseOnce sync.Once
	release := func() { releaseOnce.Do(func() { close(releaseActive) }) }
	defer release()

	activeResult := make(chan error, 1)
	go func() {
		_, requestErr := owner.doForGeneration(context.Background(), 70, func(*headlessjs.Runtime) (any, error) {
			close(activeStarted)
			<-releaseActive
			return nil, nil
		})
		activeResult <- requestErr
	}()
	select {
	case <-activeStarted:
	case <-time.After(time.Second):
		t.Fatal("active owner request did not start")
	}

	discarded := make(chan string, 3)
	for _, item := range []struct {
		kind        string
		panicOnCall bool
	}{
		{kind: "panic-first", panicOnCall: true},
		{kind: "after-panic"},
		{kind: "last"},
	} {
		item := item
		if err := owner.enqueueNextHostCompletion(pageRuntimeHostCompletion{
			generation: 70,
			kind:       item.kind,
			apply:      func(*headlessjs.Runtime, any, error) {},
			discard: func(error) {
				discarded <- item.kind
				if item.panicOnCall {
					panic("discard callback panic during explicit close")
				}
			},
		}); err != nil {
			t.Fatalf("enqueue %s completion: %v", item.kind, err)
		}
	}

	closeDone := make(chan struct{})
	go func() {
		owner.close()
		close(closeDone)
	}()
	select {
	case <-owner.stop:
	case <-time.After(time.Second):
		t.Fatal("explicit close did not signal stop")
	}
	select {
	case <-closeDone:
		t.Fatal("owner close returned before the active callback was released")
	default:
	}

	release()
	select {
	case requestErr := <-activeResult:
		if requestErr != nil {
			t.Fatalf("active request returned error: %v", requestErr)
		}
	case <-time.After(time.Second):
		t.Fatal("active request did not finish after release")
	}
	select {
	case <-closeDone:
	case <-time.After(time.Second):
		t.Fatal("owner close did not finish draining pending completions")
	}

	for _, want := range []string{"panic-first", "after-panic", "last"} {
		select {
		case got := <-discarded:
			if got != want {
				t.Fatalf("discard callback order = %q, want %q", got, want)
			}
		case <-time.After(time.Second):
			t.Fatalf("discard callback %q was skipped after an earlier panic", want)
		}
	}
	if got := len(discarded); got != 0 {
		t.Fatalf("unexpected extra discard callbacks: %d", got)
	}
}

func TestPageRuntimeOwnerConcurrentCloseWaitsForPendingDiscardDrain(t *testing.T) {
	var cleanupCalls atomic.Int32
	owner, err := newPageRuntimeOwnerForGeneration(
		context.Background(),
		71,
		nil,
		nil,
		func(*headlessjs.Runtime) { cleanupCalls.Add(1) },
	)
	if err != nil {
		t.Fatalf("create Runtime owner: %v", err)
	}

	activeStarted := make(chan struct{})
	releaseActive := make(chan struct{})
	var releaseActiveOnce sync.Once
	releaseActiveRequest := func() { releaseActiveOnce.Do(func() { close(releaseActive) }) }
	defer releaseActiveRequest()

	activeResult := make(chan error, 1)
	go func() {
		_, requestErr := owner.doForGeneration(context.Background(), 71, func(*headlessjs.Runtime) (any, error) {
			close(activeStarted)
			<-releaseActive
			return nil, nil
		})
		activeResult <- requestErr
	}()
	select {
	case <-activeStarted:
	case <-time.After(time.Second):
		t.Fatal("active owner request did not start")
	}

	discardStarted := make(chan struct{})
	releaseDiscard := make(chan struct{})
	var releaseDiscardOnce sync.Once
	releaseDiscardCallback := func() { releaseDiscardOnce.Do(func() { close(releaseDiscard) }) }
	defer releaseDiscardCallback()
	if err := owner.enqueueNextHostCompletion(pageRuntimeHostCompletion{
		generation: 71,
		kind:       "blocked-shutdown-discard",
		apply:      func(*headlessjs.Runtime, any, error) {},
		discard: func(error) {
			close(discardStarted)
			<-releaseDiscard
		},
	}); err != nil {
		t.Fatalf("enqueue pending completion: %v", err)
	}

	closeResults := make(chan int, 2)
	startClose := func(id int) {
		go func() {
			owner.close()
			closeResults <- id
		}()
	}
	startClose(1)
	select {
	case <-owner.stop:
	case <-time.After(time.Second):
		t.Fatal("first Close call did not signal shutdown")
	}
	startClose(2)

	releaseActiveRequest()
	select {
	case requestErr := <-activeResult:
		if requestErr != nil {
			t.Fatalf("active request returned error: %v", requestErr)
		}
	case <-time.After(time.Second):
		t.Fatal("active request did not finish after shutdown")
	}
	select {
	case <-discardStarted:
	case <-time.After(time.Second):
		t.Fatal("shutdown discard callback did not start")
	}

	if got := cleanupCalls.Load(); got != 1 {
		t.Fatalf("cleanup calls while discard callback is blocked = %d, want exactly 1", got)
	}
	for i := 0; i < 2; i++ {
		select {
		case id := <-closeResults:
			t.Fatalf("Close caller %d returned before pending discard completed", id)
		default:
		}
	}

	releaseDiscardCallback()
	seen := make(map[int]bool, 2)
	for i := 0; i < 2; i++ {
		select {
		case id := <-closeResults:
			if seen[id] {
				t.Fatalf("Close caller %d returned more than once", id)
			}
			seen[id] = true
		case <-time.After(time.Second):
			t.Fatal("Close callers did not both return after pending discard completed")
		}
	}
	if !seen[1] || !seen[2] {
		t.Fatalf("Close caller completion set = %v, want both callers", seen)
	}
	if got := cleanupCalls.Load(); got != 1 {
		t.Fatalf("cleanup calls after Close = %d, want exactly once", got)
	}
}

// TestPageRuntimeOwnerCloseRejectsRequestWaitingForHandoff verifies a request blocked on the unbuffered owner handoff is
// rejected when shutdown wins, and its callback never runs.
func TestPageRuntimeOwnerCloseRejectsRequestWaitingForHandoff(t *testing.T) {
	owner, err := newPageRuntimeOwnerForGeneration(context.Background(), 78, nil)
	if err != nil {
		t.Fatalf("create Runtime owner: %v", err)
	}

	activeStarted := make(chan struct{})
	releaseActive := make(chan struct{})
	var releaseOnce sync.Once
	release := func() { releaseOnce.Do(func() { close(releaseActive) }) }
	defer release()

	activeResult := make(chan error, 1)
	go func() {
		_, requestErr := owner.doForGeneration(context.Background(), 78, func(*headlessjs.Runtime) (any, error) {
			close(activeStarted)
			<-releaseActive
			return nil, nil
		})
		activeResult <- requestErr
	}()
	select {
	case <-activeStarted:
	case <-time.After(time.Second):
		t.Fatal("active owner request did not start")
	}

	var queuedCallbackCalls atomic.Int32
	queuedCallStarted := make(chan struct{})
	queuedResult := make(chan error, 1)
	go func() {
		close(queuedCallStarted)
		_, requestErr := owner.doForGeneration(context.Background(), 78, func(*headlessjs.Runtime) (any, error) {
			queuedCallbackCalls.Add(1)
			return "unexpected", nil
		})
		queuedResult <- requestErr
	}()
	select {
	case <-queuedCallStarted:
	case <-time.After(time.Second):
		t.Fatal("queued request goroutine did not start")
	}
	// The active callback prevents the second request from completing its
	// unbuffered handoff. Allow the caller to reach that handoff before Close.
	time.Sleep(25 * time.Millisecond)

	closeDone := make(chan struct{})
	go func() {
		owner.close()
		close(closeDone)
	}()
	select {
	case <-owner.stop:
	case <-time.After(time.Second):
		t.Fatal("Close did not publish shutdown")
	}

	select {
	case requestErr := <-queuedResult:
		if !errors.Is(requestErr, errPageRuntimeOwnerClosed) {
			t.Fatalf("waiting request error = %v, want owner closed", requestErr)
		}
	case <-time.After(time.Second):
		t.Fatal("request waiting on owner handoff did not return after shutdown")
	}
	if got := queuedCallbackCalls.Load(); got != 0 {
		t.Fatalf("waiting request callback calls = %d, want 0", got)
	}

	release()
	select {
	case requestErr := <-activeResult:
		if requestErr != nil {
			t.Fatalf("active request error = %v, want nil", requestErr)
		}
	case <-time.After(time.Second):
		t.Fatal("active request did not finish after release")
	}
	select {
	case <-closeDone:
	case <-time.After(time.Second):
		t.Fatal("Close did not return after active request finished")
	}
}

// TestPageRuntimeOwnerCloseRejectsConcurrentRequestsWaitingForHandoff verifies shutdown releases every caller queued on the unbuffered
// request handoff while the owner is busy with an in-flight callback.
func TestPageRuntimeOwnerCloseRejectsConcurrentRequestsWaitingForHandoff(t *testing.T) {
	const queuedRequests = 16
	owner, err := newPageRuntimeOwnerForGeneration(context.Background(), 79, nil)
	if err != nil {
		t.Fatalf("create Runtime owner: %v", err)
	}

	activeStarted := make(chan struct{})
	releaseActive := make(chan struct{})
	var releaseOnce sync.Once
	release := func() { releaseOnce.Do(func() { close(releaseActive) }) }
	defer release()

	activeResult := make(chan error, 1)
	go func() {
		_, requestErr := owner.doForGeneration(context.Background(), 79, func(*headlessjs.Runtime) (any, error) {
			close(activeStarted)
			<-releaseActive
			return nil, nil
		})
		activeResult <- requestErr
	}()
	select {
	case <-activeStarted:
	case <-time.After(time.Second):
		t.Fatal("active owner request did not start")
	}

	var callbackCalls atomic.Int32
	started := make(chan struct{}, queuedRequests)
	results := make(chan error, queuedRequests)
	for i := 0; i < queuedRequests; i++ {
		go func() {
			started <- struct{}{}
			_, requestErr := owner.doForGeneration(context.Background(), 79, func(*headlessjs.Runtime) (any, error) {
				callbackCalls.Add(1)
				return "unexpected", nil
			})
			results <- requestErr
		}()
	}
	for i := 0; i < queuedRequests; i++ {
		select {
		case <-started:
		case <-time.After(time.Second):
			t.Fatalf("only %d of %d queued request callers started", i, queuedRequests)
		}
	}
	// The active callback prevents the owner from receiving any of these
	// unbuffered handoffs; let all callers enter their select before shutdown.
	time.Sleep(25 * time.Millisecond)

	closeDone := make(chan struct{})
	go func() {
		owner.close()
		close(closeDone)
	}()
	select {
	case <-owner.stop:
	case <-time.After(time.Second):
		t.Fatal("Close did not publish shutdown")
	}

	for i := 0; i < queuedRequests; i++ {
		select {
		case requestErr := <-results:
			if !errors.Is(requestErr, errPageRuntimeOwnerClosed) {
				t.Fatalf("queued request %d error = %v, want owner closed", i+1, requestErr)
			}
		case <-time.After(time.Second):
			t.Fatalf("queued request %d did not return after shutdown", i+1)
		}
	}
	if got := callbackCalls.Load(); got != 0 {
		t.Fatalf("queued request callbacks executed = %d, want 0", got)
	}

	release()
	select {
	case requestErr := <-activeResult:
		if requestErr != nil {
			t.Fatalf("active request error = %v, want nil", requestErr)
		}
	case <-time.After(time.Second):
		t.Fatal("active request did not finish after release")
	}
	select {
	case <-closeDone:
	case <-time.After(time.Second):
		t.Fatal("Close did not return after active request finished")
	}
}

// TestPageRuntimeOwnerConcurrentQueuedRequestCancellationDoesNotPoisonOwner verifies canceling many callers blocked on the unbuffered handoff
// does not dispatch their callbacks or poison the Runtime owner.
func TestPageRuntimeOwnerConcurrentQueuedRequestCancellationDoesNotPoisonOwner(t *testing.T) {
	const queuedRequests = 16
	owner, err := newPageRuntimeOwnerForGeneration(context.Background(), 80, nil)
	if err != nil {
		t.Fatalf("create Runtime owner: %v", err)
	}
	defer owner.close()

	activeStarted := make(chan struct{})
	releaseActive := make(chan struct{})
	activeResult := make(chan error, 1)
	go func() {
		_, requestErr := owner.doForGeneration(context.Background(), 80, func(*headlessjs.Runtime) (any, error) {
			close(activeStarted)
			<-releaseActive
			return "active", nil
		})
		activeResult <- requestErr
	}()
	select {
	case <-activeStarted:
	case <-time.After(time.Second):
		close(releaseActive)
		t.Fatal("active owner request did not start")
	}

	type queuedRequest struct {
		cancel context.CancelFunc
		result chan error
	}
	queued := make([]queuedRequest, 0, queuedRequests)
	started := make(chan struct{}, queuedRequests)
	var callbackCalls atomic.Int32
	for i := 0; i < queuedRequests; i++ {
		ctx, cancel := context.WithCancel(context.Background())
		request := queuedRequest{cancel: cancel, result: make(chan error, 1)}
		queued = append(queued, request)
		go func(result chan<- error, requestCtx context.Context) {
			started <- struct{}{}
			_, requestErr := owner.doForGeneration(requestCtx, 80, func(*headlessjs.Runtime) (any, error) {
				callbackCalls.Add(1)
				return "unexpected", nil
			})
			result <- requestErr
		}(request.result, ctx)
	}
	for i := 0; i < queuedRequests; i++ {
		select {
		case <-started:
		case <-time.After(time.Second):
			close(releaseActive)
			t.Fatalf("only %d of %d queued callers started", i, queuedRequests)
		}
	}
	// Keep the owner occupied until every caller has had an opportunity to
	// enter the handoff select, matching the existing single-caller regression.
	time.Sleep(25 * time.Millisecond)
	for _, request := range queued {
		request.cancel()
	}
	for i, request := range queued {
		select {
		case requestErr := <-request.result:
			if !errors.Is(requestErr, context.Canceled) {
				close(releaseActive)
				t.Fatalf("queued request %d error = %v, want context.Canceled", i+1, requestErr)
			}
		case <-time.After(time.Second):
			close(releaseActive)
			t.Fatalf("queued request %d did not return after cancellation", i+1)
		}
	}
	if got := callbackCalls.Load(); got != 0 {
		close(releaseActive)
		t.Fatalf("canceled queued callbacks executed = %d, want 0", got)
	}

	close(releaseActive)
	select {
	case requestErr := <-activeResult:
		if requestErr != nil {
			t.Fatalf("active request error = %v, want nil", requestErr)
		}
	case <-time.After(time.Second):
		t.Fatal("active request did not finish after release")
	}
	value, err := owner.doForGeneration(context.Background(), 80, func(*headlessjs.Runtime) (any, error) {
		return "recovered", nil
	})
	if err != nil {
		t.Fatalf("valid request after concurrent queued cancellations: %v", err)
	}
	if value != "recovered" {
		t.Fatalf("request result after queued cancellations = %v, want recovered", value)
	}
}

// TestPageRuntimeOwnerQueuedRequestCancellationPrecedesParentCancellation verifies request-context cancellation wins when it overlaps
// parent cancellation before the request is accepted by the owner.
func TestPageRuntimeOwnerQueuedRequestCancellationPrecedesParentCancellation(t *testing.T) {
	t.Run("both contexts canceled before handoff", func(t *testing.T) {
		ownerCtx, cancelOwner := context.WithCancel(context.Background())
		owner, err := newPageRuntimeOwnerForGeneration(ownerCtx, 82, nil)
		if err != nil {
			t.Fatalf("create Runtime owner: %v", err)
		}
		requestCtx, cancelRequest := context.WithCancel(context.Background())
		cancelRequest()
		cancelOwner()
		var callbackCalls atomic.Int32
		_, requestErr := owner.doForGeneration(requestCtx, 82, func(*headlessjs.Runtime) (any, error) {
			callbackCalls.Add(1)
			return nil, nil
		})
		if !errors.Is(requestErr, context.Canceled) {
			t.Fatalf("request error = %v, want request context cancellation", requestErr)
		}
		if got := callbackCalls.Load(); got != 0 {
			t.Fatalf("pre-canceled callback calls = %d, want 0", got)
		}
		owner.close()
		cancelRequest()
	})

	t.Run("both contexts canceled while waiting for handoff", func(t *testing.T) {
		ownerCtx, cancelOwner := context.WithCancel(context.Background())
		defer cancelOwner()
		owner, err := newPageRuntimeOwnerForGeneration(ownerCtx, 83, nil)
		if err != nil {
			t.Fatalf("create Runtime owner: %v", err)
		}

		activeStarted := make(chan struct{})
		releaseActive := make(chan struct{})
		activeResult := make(chan error, 1)
		go func() {
			_, requestErr := owner.doForGeneration(context.Background(), 83, func(*headlessjs.Runtime) (any, error) {
				close(activeStarted)
				<-releaseActive
				return nil, nil
			})
			activeResult <- requestErr
		}()
		select {
		case <-activeStarted:
		case <-time.After(time.Second):
			close(releaseActive)
			owner.close()
			t.Fatal("active request did not start")
		}

		requestCtx, cancelRequest := context.WithCancel(context.Background())
		defer cancelRequest()
		requestResult := make(chan error, 1)
		var queuedCallbackCalls atomic.Int32
		go func() {
			_, requestErr := owner.doForGeneration(requestCtx, 83, func(*headlessjs.Runtime) (any, error) {
				queuedCallbackCalls.Add(1)
				return nil, nil
			})
			requestResult <- requestErr
		}()
		time.Sleep(25 * time.Millisecond)
		cancelRequest()
		cancelOwner()

		select {
		case requestErr := <-requestResult:
			if !errors.Is(requestErr, context.Canceled) {
				close(releaseActive)
				t.Fatalf("queued request error = %v, want request context cancellation", requestErr)
			}
		case <-time.After(time.Second):
			close(releaseActive)
			t.Fatal("queued request did not return after both contexts were canceled")
		}
		if got := queuedCallbackCalls.Load(); got != 0 {
			close(releaseActive)
			t.Fatalf("queued callback calls = %d, want 0", got)
		}
		close(releaseActive)
		select {
		case activeErr := <-activeResult:
			if !errors.Is(activeErr, context.Canceled) {
				t.Fatalf("active request error = %v, want parent context cancellation", activeErr)
			}
		case <-time.After(time.Second):
			t.Fatal("active request did not finish after release")
		}
		owner.close()
	})
}

// TestPageRuntimeOwnerQueuedRequestCancellationPrecedesClose verifies a caller's cancellation wins when explicit Close
// becomes ready at the same time as its queued request context.
func TestPageRuntimeOwnerQueuedRequestCancellationPrecedesClose(t *testing.T) {
	owner, err := newPageRuntimeOwnerForGeneration(context.Background(), 84, nil)
	if err != nil {
		t.Fatalf("create Runtime owner: %v", err)
	}

	activeStarted := make(chan struct{})
	releaseActive := make(chan struct{})
	activeResult := make(chan error, 1)
	go func() {
		_, requestErr := owner.doForGeneration(context.Background(), 84, func(*headlessjs.Runtime) (any, error) {
			close(activeStarted)
			<-releaseActive
			return nil, nil
		})
		activeResult <- requestErr
	}()
	select {
	case <-activeStarted:
	case <-time.After(time.Second):
		close(releaseActive)
		owner.close()
		t.Fatal("active request did not start")
	}

	requestCtx, cancelRequest := context.WithCancel(context.Background())
	defer cancelRequest()
	requestResult := make(chan error, 1)
	var queuedCallbackCalls atomic.Int32
	go func() {
		_, requestErr := owner.doForGeneration(requestCtx, 84, func(*headlessjs.Runtime) (any, error) {
			queuedCallbackCalls.Add(1)
			return nil, nil
		})
		requestResult <- requestErr
	}()
	time.Sleep(25 * time.Millisecond)

	// Make cancellation observable before closing stop. The caller may still
	// have both select cases ready when it is scheduled, which exercises the
	// precedence recheck without relying on goroutine scheduling order.
	cancelRequest()
	closeDone := make(chan struct{})
	go func() {
		owner.close()
		close(closeDone)
	}()

	select {
	case requestErr := <-requestResult:
		if !errors.Is(requestErr, context.Canceled) {
			close(releaseActive)
			t.Fatalf("queued request error = %v, want request context cancellation", requestErr)
		}
	case <-time.After(time.Second):
		close(releaseActive)
		t.Fatal("queued request did not return after cancellation and Close")
	}
	if got := queuedCallbackCalls.Load(); got != 0 {
		close(releaseActive)
		t.Fatalf("queued callback calls = %d, want 0", got)
	}

	close(releaseActive)
	select {
	case activeErr := <-activeResult:
		if activeErr != nil {
			t.Fatalf("active request error = %v, want nil", activeErr)
		}
	case <-time.After(time.Second):
		t.Fatal("active request did not finish after release")
	}
	select {
	case <-closeDone:
	case <-time.After(time.Second):
		t.Fatal("Close did not return after active request finished")
	}
}

// TestPageRuntimeOwnerQueuedRequestParentCancellationPrecedesClose verifies owner-parent cancellation remains observable when explicit
// Close makes both shutdown branches ready during a queued request handoff.
func TestPageRuntimeOwnerQueuedRequestParentCancellationPrecedesClose(t *testing.T) {
	ownerCtx, cancelOwner := context.WithCancel(context.Background())
	owner, err := newPageRuntimeOwnerForGeneration(ownerCtx, 85, nil)
	if err != nil {
		cancelOwner()
		t.Fatalf("create Runtime owner: %v", err)
	}

	activeStarted := make(chan struct{})
	releaseActive := make(chan struct{})
	activeResult := make(chan error, 1)
	go func() {
		_, requestErr := owner.doForGeneration(context.Background(), 85, func(*headlessjs.Runtime) (any, error) {
			close(activeStarted)
			<-releaseActive
			return nil, nil
		})
		activeResult <- requestErr
	}()
	select {
	case <-activeStarted:
	case <-time.After(time.Second):
		close(releaseActive)
		owner.close()
		cancelOwner()
		t.Fatal("active request did not start")
	}

	requestResult := make(chan error, 1)
	go func() {
		_, requestErr := owner.doForGeneration(context.Background(), 85, func(*headlessjs.Runtime) (any, error) {
			return nil, errors.New("queued callback must not execute")
		})
		requestResult <- requestErr
	}()
	time.Sleep(25 * time.Millisecond)

	// Parent cancellation is published first. Close then makes stop ready
	// before the queued caller is guaranteed to be scheduled.
	cancelOwner()
	closeDone := make(chan struct{})
	go func() {
		owner.close()
		close(closeDone)
	}()

	select {
	case requestErr := <-requestResult:
		if !errors.Is(requestErr, context.Canceled) {
			close(releaseActive)
			t.Fatalf("queued request error = %v, want parent context cancellation", requestErr)
		}
	case <-time.After(time.Second):
		close(releaseActive)
		t.Fatal("queued request did not return after parent cancellation and Close")
	}

	close(releaseActive)
	select {
	case activeErr := <-activeResult:
		if !errors.Is(activeErr, context.Canceled) {
			t.Fatalf("active request error = %v, want parent context cancellation", activeErr)
		}
	case <-time.After(time.Second):
		t.Fatal("active request did not finish after release")
	}
	select {
	case <-closeDone:
	case <-time.After(time.Second):
		t.Fatal("Close did not return after active request finished")
	}
}

// TestPageRuntimeOwnerParentCancellationPrecedesCloseAfterRequestHandoff covers the owner-loop receive branch when request handoff,
// parent cancellation, and explicit Close become ready together.
func TestPageRuntimeOwnerParentCancellationPrecedesCloseAfterRequestHandoff(t *testing.T) {
	const attempts = 96
	for attempt := 0; attempt < attempts; attempt++ {
		ownerCtx, cancelOwner := context.WithCancel(context.Background())
		owner, err := newPageRuntimeOwnerForGeneration(ownerCtx, uint64(100+attempt), nil)
		if err != nil {
			cancelOwner()
			t.Fatalf("attempt %d: create Runtime owner: %v", attempt, err)
		}

		callbackStarted := make(chan struct{})
		releaseCallback := make(chan struct{})
		requestResult := make(chan error, 1)
		go func(generation uint64) {
			_, requestErr := owner.doForGeneration(context.Background(), generation, func(*headlessjs.Runtime) (any, error) {
				close(callbackStarted)
				<-releaseCallback
				return nil, nil
			})
			requestResult <- requestErr
		}(uint64(100 + attempt))

		// Give the caller time to reach the unbuffered handoff, then publish
		// parent cancellation and explicit shutdown from the same barrier.
		time.Sleep(time.Millisecond)
		// Publish parent cancellation synchronously before explicit Close,
		// so the shutdown result has an unambiguous expected precedence.
		cancelOwner()
		closeDone := make(chan struct{})
		go func() {
			owner.close()
			close(closeDone)
		}()

		// If the handoff won just before shutdown, the callback is already
		// in flight and Close must wait for it. Otherwise the shutdown branch
		// rejects the request before callback dispatch.
		var requestErr error
		resultReceived := false
		select {
		case <-callbackStarted:
		case requestErr = <-requestResult:
			resultReceived = true
		case <-time.After(time.Second):
			t.Fatalf("attempt %d: request neither started nor returned", attempt)
		}
		close(releaseCallback)
		if !resultReceived {
			select {
			case requestErr = <-requestResult:
			case <-time.After(time.Second):
				t.Fatalf("attempt %d: request did not return after callback release", attempt)
			}
		}
		if !errors.Is(requestErr, context.Canceled) {
			t.Errorf("attempt %d: request error = %v, want parent context cancellation", attempt, requestErr)
		}
		select {
		case <-closeDone:
		case <-time.After(time.Second):
			t.Fatalf("attempt %d: Close did not finish", attempt)
		}
		cancelOwner()
	}
}


func TestNavigateDeduplicatesRepeatedSiblingCSSImports(t *testing.T) {
	var sharedHits atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/":
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write([]byte(`<!doctype html><html><head><link rel="stylesheet" href="/root.css"></head><body><p>ready</p></body></html>`))
		case "/root.css":
			w.Header().Set("Content-Type", "text/css; charset=utf-8")
			_, _ = w.Write([]byte(`@import url("/shared.css"); @import url("/shared.css"); body { color: black; }`))
		case "/shared.css":
			sharedHits.Add(1)
			w.Header().Set("Content-Type", "text/css; charset=utf-8")
			_, _ = w.Write([]byte("p { color: red; }"))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	browser, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil {
		t.Fatal(err)
	}
	page.pipeline.fetcher = &HTTPResourceLoader{Client: server.Client()}

	var observed []string
	page.OnRequest(func(request *http.Request, _ *http.Response) {
		if request != nil && request.URL != nil && strings.HasSuffix(request.URL.Path, ".css") {
			observed = append(observed, request.URL.Path)
		}
	})
	if err := page.Navigate(context.Background(), server.URL+"/"); err != nil {
		t.Fatalf("Navigate: %v", err)
	}
	if got := sharedHits.Load(); got != 1 {
		t.Fatalf("duplicate sibling import fetch count = %d, want 1", got)
	}
	if got, want := strings.Join(observed, ","), "/root.css,/shared.css"; got != want {
		t.Fatalf("CSS OnRequest order = %q, want %q", got, want)
	}
	if got := page.Document().QuerySelector("p"); got == nil || got.TextContent() != "ready" {
		t.Fatal("document did not commit after duplicate CSS import reuse")
	}
}


func TestNavigateStopsRecursiveCSSImportCycles(t *testing.T) {
	var rootHits, nestedHits atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/css; charset=utf-8")
		switch r.URL.Path {
		case "/":
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write([]byte(`<!doctype html><html><head><link rel="stylesheet" href="/root.css"></head><body><p>ready</p></body></html>`))
		case "/root.css":
			rootHits.Add(1)
			_, _ = w.Write([]byte(`@import url("/nested.css"); body { color: black; }`))
		case "/nested.css":
			nestedHits.Add(1)
			_, _ = w.Write([]byte(`@import url("/root.css"); p { color: red; }`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	browser, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil {
		t.Fatal(err)
	}
	page.pipeline.fetcher = &HTTPResourceLoader{Client: server.Client()}

	var observed []string
	page.OnRequest(func(request *http.Request, _ *http.Response) {
		if request != nil && request.URL != nil && strings.HasSuffix(request.URL.Path, ".css") {
			observed = append(observed, request.URL.Path)
		}
	})
	if err := page.Navigate(context.Background(), server.URL+"/"); err != nil {
		t.Fatalf("Navigate: %v", err)
	}
	// The recursive ancestor import is skipped without fetching root.css again.
	if got := rootHits.Load(); got != 1 {
		t.Fatalf("root stylesheet fetch count = %d, want 1 (ordinary cycle must not refetch the root)", got)
	}
	if got := nestedHits.Load(); got != 1 {
		t.Fatalf("nested stylesheet fetch count = %d, want 1", got)
	}
	if got, want := strings.Join(observed, ","), "/root.css,/nested.css"; got != want {
		t.Fatalf("CSS OnRequest order = %q, want %q", got, want)
	}
	if got := page.Document().QuerySelector("p"); got == nil || got.TextContent() != "ready" {
		t.Fatal("document did not commit after cyclic CSS import was skipped")
	}
}


func TestNavigateStopsRedirectedCSSImportCycle(t *testing.T) {
	var rootHits, redirectHits atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/":
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write([]byte(`<!doctype html><html><head><link rel="stylesheet" href="/root.css"></head><body><p>ready</p></body></html>`))
		case "/root.css":
			rootHits.Add(1)
			w.Header().Set("Content-Type", "text/css; charset=utf-8")
			_, _ = w.Write([]byte(`@import url("/alias.css"); body { color: black; }`))
		case "/alias.css":
			redirectHits.Add(1)
			http.Redirect(w, r, "/root.css", http.StatusFound)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	browser, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil {
		t.Fatal(err)
	}
	page.pipeline.fetcher = &HTTPResourceLoader{Client: server.Client()}

	var observed []string
	page.OnRequest(func(request *http.Request, _ *http.Response) {
		if request != nil && request.URL != nil && strings.HasSuffix(request.URL.Path, ".css") {
			observed = append(observed, request.URL.Path)
		}
	})
	if err := page.Navigate(context.Background(), server.URL+"/"); err != nil {
		t.Fatalf("Navigate: %v", err)
	}
	// Following /alias.css's redirect necessarily requests /root.css a second time.
	if got := rootHits.Load(); got != 2 {
		t.Fatalf("root stylesheet fetch count including the redirect target = %d, want 2", got)
	}
	if got := redirectHits.Load(); got != 1 {
		t.Fatalf("redirected import fetch count = %d, want 1", got)
	}
	if len(observed) < 1 || observed[0] != "/root.css" {
		t.Fatalf("CSS OnRequest sequence = %v, want root stylesheet first", observed)
	}
	if got := page.Document().QuerySelector("p"); got == nil || got.TextContent() != "ready" {
		t.Fatal("document did not commit after redirected CSS import cycle was skipped")
	}
}



func TestNavigateEnforcesCSSImportCountBoundary(t *testing.T) {
	for _, tc := range []struct {
		name       string
		imports    int
		wantErr    bool
		wantFetched int32
	}{
		{name: "exact limit succeeds", imports: maxCSSImportCount, wantFetched: maxCSSImportCount},
		{name: "one beyond limit fails before fetching imports", imports: maxCSSImportCount + 1, wantErr: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var rootCSS strings.Builder
			for i := 0; i < tc.imports; i++ {
				_, _ = fmt.Fprintf(&rootCSS, "@import url(/i%d.css);", i)
			}
			if got := len(parseCSSImportPrelude(rootCSS.String())); got != tc.imports {
				t.Fatalf("CSS import parser found %d imports, want %d", got, tc.imports)
			}

			var importHits atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "text/css; charset=utf-8")
				if r.URL.Path == "/" {
					w.Header().Set("Content-Type", "text/html; charset=utf-8")
					_, _ = w.Write([]byte(`<!doctype html><html><head><link rel="stylesheet" href="/root.css"></head><body><p>ready</p></body></html>`))
					return
				}
				if r.URL.Path == "/root.css" {
					_, _ = w.Write([]byte(rootCSS.String()))
					return
				}
				var index int
				if _, err := fmt.Sscanf(r.URL.Path, "/i%d.css", &index); err != nil || index < 0 || index >= tc.imports {
					http.NotFound(w, r)
					return
				}
				importHits.Add(1)
				_, _ = w.Write([]byte("p { color: red; }"))
			}))
			defer server.Close()

			browser, err := New()
			if err != nil {
				t.Fatal(err)
			}
			defer browser.Close()
			page, err := browser.NewPage()
			if err != nil {
				t.Fatal(err)
			}
			page.pipeline.fetcher = &HTTPResourceLoader{Client: server.Client()}

			err = page.Navigate(context.Background(), server.URL+"/")
			if tc.wantErr {
				if err == nil || !strings.Contains(err.Error(), fmt.Sprintf("CSS @import count exceeds limit %d", maxCSSImportCount)) {
					t.Fatalf("Navigate error = %v, want CSS import count limit error", err)
				}
			} else if err != nil {
				t.Fatalf("Navigate at exact import count limit: %v", err)
			}
			if got := importHits.Load(); got != tc.wantFetched {
				t.Fatalf("import stylesheet fetch count = %d, want %d", got, tc.wantFetched)
			}
			if !tc.wantErr {
				if got := page.Document().QuerySelector("p"); got == nil || got.TextContent() != "ready" {
					t.Fatal("document did not commit at the exact CSS import count limit")
				}
			}
		})
	}
}


func TestNavigateSkipsNonMatchingMediaCSSImportsBeforeBudgeting(t *testing.T) {
	const skippedImports = maxCSSImportCount + 1
	var importedHits atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write([]byte(`<!doctype html><html><head><link rel="stylesheet" href="/root.css"></head><body><p>ready</p></body></html>`))
			return
		}
		w.Header().Set("Content-Type", "text/css; charset=utf-8")
		if r.URL.Path == "/root.css" {
			var source strings.Builder
			_, _ = source.WriteString("@import url(/screen.css) screen;")
			for i := 0; i < skippedImports; i++ {
				_, _ = fmt.Fprintf(&source, "@import url(/print-only-%d.css) print;", i)
			}
			if got, want := len(parseCSSImportPrelude(source.String())), skippedImports+1; got != want {
				t.Errorf("CSS import parser found %d media-qualified imports, want %d", got, want)
			}
			_, _ = w.Write([]byte(source.String()))
			return
		}
		if r.URL.Path == "/screen.css" {
			importedHits.Add(1)
			_, _ = w.Write([]byte("p { color: green; }"))
			return
		}
		importedHits.Add(1)
		http.NotFound(w, r)
	}))
	defer server.Close()

	browser, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil {
		t.Fatal(err)
	}
	page.pipeline.fetcher = &HTTPResourceLoader{Client: server.Client()}

	if err := page.Navigate(context.Background(), server.URL+"/"); err != nil {
		t.Fatalf("Navigate with %d non-matching print imports: %v", skippedImports, err)
	}
	if got := importedHits.Load(); got != 1 {
		t.Fatalf("applicable screen plus non-matching print stylesheet fetch count = %d, want only the screen stylesheet (1)", got)
	}
	if got := page.Document().QuerySelector("p"); got == nil || got.TextContent() != "ready" {
		t.Fatal("document did not commit after skipping non-matching print imports")
	}
}

func TestNavigateDeduplicatesCSSImportsSharedAcrossSiblingBranches(t *testing.T) {
	var sharedHits atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/css; charset=utf-8")
		switch r.URL.Path {
		case "/":
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write([]byte(`<!doctype html><html><head><link rel="stylesheet" href="/root.css"></head><body><p>ready</p></body></html>`))
		case "/root.css":
			_, _ = w.Write([]byte(`@import url(/branch-a.css); @import url(/branch-b.css);`))
		case "/branch-a.css", "/branch-b.css":
			_, _ = w.Write([]byte(`@import url(/shared.css);`))
		case "/shared.css":
			sharedHits.Add(1)
			_, _ = w.Write([]byte(`p { color: rgb(1, 2, 3); }`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }
	page.pipeline.fetcher = &HTTPResourceLoader{Client: server.Client()}

	if err := page.Navigate(context.Background(), server.URL+"/"); err != nil {
		t.Fatalf("Navigate with a shared nested import across sibling branches: %v", err)
	}
	if got := sharedHits.Load(); got != 1 {
		t.Fatalf("shared nested stylesheet fetch count = %d, want 1", got)
	}
	if got := page.Document().QuerySelector("p"); got == nil || got.TextContent() != "ready" {
		t.Fatal("document did not commit after resolving a shared nested import")
	}
}

func TestNavigateDeduplicatesCSSImportsThatDifferOnlyByFragment(t *testing.T) {
	var sharedHits atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/css; charset=utf-8")
		switch r.URL.Path {
		case "/":
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write([]byte(`<!doctype html><html><head><link rel="stylesheet" href="/root.css"></head><body><p>ready</p></body></html>`))
		case "/root.css":
			_, _ = w.Write([]byte(`@import url(/shared.css#first); @import url(/shared.css#second);`))
		case "/shared.css":
			sharedHits.Add(1)
			_, _ = w.Write([]byte(`p { color: rgb(1, 2, 3); }`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }
	page.pipeline.fetcher = &HTTPResourceLoader{Client: server.Client()}

	if err := page.Navigate(context.Background(), server.URL+"/"); err != nil {
		t.Fatalf("Navigate with fragment-distinct imports: %v", err)
	}
	if got := sharedHits.Load(); got != 1 {
		t.Fatalf("fragment-distinct shared stylesheet fetch count = %d, want 1", got)
	}
	if got := page.Document().QuerySelector("p"); got == nil || got.TextContent() != "ready" {
		t.Fatal("document did not commit after fragment-normalized CSS import deduplication")
	}
}

func TestNavigateDeduplicatesRedirectedCSSImportByFinalURL(t *testing.T) {
	var aliasHits, finalHits, branchHits atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/":
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write([]byte(`<!doctype html><html><head><link rel="stylesheet" href="/root.css"></head><body><p>ready</p></body></html>`))
		case "/root.css":
			w.Header().Set("Content-Type", "text/css; charset=utf-8")
			_, _ = w.Write([]byte(`@import url(/alias.css); @import url(/branch.css);`))
		case "/alias.css":
			aliasHits.Add(1)
			http.Redirect(w, r, "/final.css", http.StatusFound)
		case "/branch.css":
			branchHits.Add(1)
			w.Header().Set("Content-Type", "text/css; charset=utf-8")
			_, _ = w.Write([]byte(`@import url(/final.css);`))
		case "/final.css":
			finalHits.Add(1)
			w.Header().Set("Content-Type", "text/css; charset=utf-8")
			_, _ = w.Write([]byte(`p { color: rgb(1, 2, 3); }`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }
	page.pipeline.fetcher = &HTTPResourceLoader{Client: server.Client()}

	if err := page.Navigate(context.Background(), server.URL+"/"); err != nil {
		t.Fatalf("Navigate with redirected CSS import reused by its final URL: %v", err)
	}
	if got := aliasHits.Load(); got != 1 {
		t.Fatalf("redirect alias request count = %d, want 1", got)
	}
	if got := branchHits.Load(); got != 1 {
		t.Fatalf("sibling branch request count = %d, want 1", got)
	}
	if got := finalHits.Load(); got != 1 {
		t.Fatalf("final stylesheet request count = %d, want 1 (redirect target only)", got)
	}
	if got := page.Document().QuerySelector("p"); got == nil || got.TextContent() != "ready" {
		t.Fatal("document did not commit after reusing the redirected stylesheet cache entry")
	}
}

func TestNavigateStopsCycleThroughRedirectedCSSImportAlias(t *testing.T) {
	var aliasHits, nestedHits atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/":
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write([]byte(`<!doctype html><html><head><link rel="stylesheet" href="/root.css"></head><body><p>ready</p></body></html>`))
		case "/root.css":
			w.Header().Set("Content-Type", "text/css; charset=utf-8")
			_, _ = w.Write([]byte(`@import url(/alias.css); body { color: black; }`))
		case "/alias.css":
			aliasHits.Add(1)
			http.Redirect(w, r, "/nested.css", http.StatusFound)
		case "/nested.css":
			nestedHits.Add(1)
			w.Header().Set("Content-Type", "text/css; charset=utf-8")
			_, _ = w.Write([]byte(`@import url(/alias.css); p { color: red; }`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }
	page.pipeline.fetcher = &HTTPResourceLoader{Client: server.Client()}

	if err := page.Navigate(context.Background(), server.URL+"/"); err != nil {
		t.Fatalf("Navigate with a cycle through a redirected CSS alias: %v", err)
	}
	if got := aliasHits.Load(); got != 1 {
		t.Fatalf("redirect alias request count = %d, want 1 (recursive alias import must be skipped)", got)
	}
	if got := nestedHits.Load(); got != 1 {
		t.Fatalf("redirect target request count = %d, want 1", got)
	}
	if got := page.Document().QuerySelector("p"); got == nil || got.TextContent() != "ready" {
		t.Fatal("document did not commit after redirected alias cycle was skipped")
	}
}

func TestNavigateResolvesRelativeCSSImportsAgainstCrossOriginRedirectURL(t *testing.T) {
	var redirectedHits, nestedHits, wrongOriginHits atomic.Int32
	redirectedServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/css; charset=utf-8")
		switch r.URL.Path {
		case "/assets/css/main.css":
			redirectedHits.Add(1)
			_, _ = w.Write([]byte(`@import url("nested.css"); .main { color: red; }`))
		case "/assets/css/nested.css":
			nestedHits.Add(1)
			_, _ = w.Write([]byte(`p { color: rgb(1, 2, 3); }`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer redirectedServer.Close()

	originServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/":
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write([]byte(`<!doctype html><html><head><link rel="stylesheet" href="/root.css"></head><body><p>ready</p></body></html>`))
		case "/root.css":
			w.Header().Set("Content-Type", "text/css; charset=utf-8")
			_, _ = w.Write([]byte(`@import url("/redirect.css");`))
		case "/redirect.css":
			http.Redirect(w, r, redirectedServer.URL+"/assets/css/main.css", http.StatusFound)
		case "/assets/css/nested.css":
			wrongOriginHits.Add(1)
			http.NotFound(w, r)
		default:
			http.NotFound(w, r)
		}
	}))
	defer originServer.Close()

	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }
	page.pipeline.fetcher = &HTTPResourceLoader{Client: originServer.Client()}

	if err := page.Navigate(context.Background(), originServer.URL+"/"); err != nil {
		t.Fatalf("Navigate with cross-origin redirected stylesheet and relative import: %v", err)
	}
	if got := redirectedHits.Load(); got != 1 {
		t.Fatalf("redirected stylesheet request count = %d, want 1", got)
	}
	if got := nestedHits.Load(); got != 1 {
		t.Fatalf("relative nested stylesheet request at redirect origin = %d, want 1", got)
	}
	if got := wrongOriginHits.Load(); got != 0 {
		t.Fatalf("relative nested stylesheet requests at original origin = %d, want 0", got)
	}
	if got := page.Document().QuerySelector("p"); got == nil || got.TextContent() != "ready" {
		t.Fatal("document did not commit after resolving the redirected stylesheet's relative import")
	}
}

func TestNavigateEnforcesCSSImportCountAcrossNestedStylesheets(t *testing.T) {
	const directImports = maxCSSImportCount / 2
	for _, tc := range []struct {
		name          string
		nestedImports int
		wantErr       bool
		wantNested    int32
	}{
		{name: "aggregate exact limit succeeds", nestedImports: maxCSSImportCount - directImports, wantNested: maxCSSImportCount - directImports},
		{name: "aggregate one beyond limit fails before nested fetch", nestedImports: maxCSSImportCount - directImports + 1, wantErr: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var directHits atomic.Int32
			var nestedHits atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "text/css; charset=utf-8")
				if r.URL.Path == "/" {
					w.Header().Set("Content-Type", "text/html; charset=utf-8")
					_, _ = w.Write([]byte(`<!doctype html><html><head><link rel="stylesheet" href="/root.css"></head><body><p>ready</p></body></html>`))
					return
				}
				if r.URL.Path == "/root.css" {
					var source strings.Builder
					for i := 0; i < directImports; i++ {
						_, _ = fmt.Fprintf(&source, "@import url(/direct-%d.css);", i)
					}
					_, _ = w.Write([]byte(source.String()))
					return
				}
				var directIndex int
				if _, err := fmt.Sscanf(r.URL.Path, "/direct-%d.css", &directIndex); err == nil && directIndex >= 0 && directIndex < directImports {
					directHits.Add(1)
					if directIndex == 0 {
						var source strings.Builder
						for i := 0; i < tc.nestedImports; i++ {
							_, _ = fmt.Fprintf(&source, "@import url(/nested-%d.css);", i)
						}
						_, _ = w.Write([]byte(source.String()))
					}
					return
				}
				var nestedIndex int
				if _, err := fmt.Sscanf(r.URL.Path, "/nested-%d.css", &nestedIndex); err == nil && nestedIndex >= 0 && nestedIndex < tc.nestedImports {
					nestedHits.Add(1)
					return
				}
				http.NotFound(w, r)
			}))
			defer server.Close()

			browser, err := New()
			if err != nil {
				t.Fatal(err)
			}
			defer browser.Close()
			page, err := browser.NewPage()
			if err != nil {
				t.Fatal(err)
			}
			page.pipeline.fetcher = &HTTPResourceLoader{Client: server.Client()}

			err = page.Navigate(context.Background(), server.URL+"/")
			if tc.wantErr {
				if err == nil || !strings.Contains(err.Error(), fmt.Sprintf("CSS @import count exceeds limit %d", maxCSSImportCount)) {
					t.Fatalf("Navigate error = %v, want aggregate CSS import count limit error", err)
				}
			} else if err != nil {
				t.Fatalf("Navigate at aggregate CSS import count limit: %v", err)
			}
			if got := directHits.Load(); got != directImports {
				t.Fatalf("direct stylesheet fetch count = %d, want %d", got, directImports)
			}
			if got := nestedHits.Load(); got != tc.wantNested {
				t.Fatalf("nested stylesheet fetch count = %d, want %d", got, tc.wantNested)
			}
			if !tc.wantErr {
				if got := page.Document().QuerySelector("p"); got == nil || got.TextContent() != "ready" {
					t.Fatal("document did not commit at the aggregate CSS import count limit")
				}
			}
		})
	}
}

func TestNavigateDoesNotCountDuplicateCSSImportsAgainstLimit(t *testing.T) {
	const duplicateImports = maxCSSImportCount + 1
	var sharedHits atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write([]byte(`<!doctype html><html><head><link rel="stylesheet" href="/root.css"></head><body><p>ready</p></body></html>`))
			return
		}
		w.Header().Set("Content-Type", "text/css; charset=utf-8")
		if r.URL.Path == "/root.css" {
			var source strings.Builder
			for i := 0; i < duplicateImports; i++ {
				_, _ = source.WriteString(`@import url("/shared.css");` + "\n")
			}
			_, _ = w.Write([]byte(source.String()))
			return
		}
		if r.URL.Path == "/shared.css" {
			sharedHits.Add(1)
			_, _ = w.Write([]byte("p { color: red; }"))
			return
		}
		http.NotFound(w, r)
	}))
	defer server.Close()

	browser, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil {
		t.Fatal(err)
	}
	page.pipeline.fetcher = &HTTPResourceLoader{Client: server.Client()}

	if err := page.Navigate(context.Background(), server.URL+"/"); err != nil {
		t.Fatalf("Navigate with %d duplicate imports: %v", duplicateImports, err)
	}
	if got := sharedHits.Load(); got != 1 {
		t.Fatalf("duplicate stylesheet fetch count = %d, want 1", got)
	}
	if got := page.Document().QuerySelector("p"); got == nil || got.TextContent() != "ready" {
		t.Fatal("document did not commit after duplicate imports were deduplicated")
	}
}

func TestNavigateEnforcesCSSImportDepthBoundary(t *testing.T) {
	for _, tc := range []struct {
		name       string
		deepest    int
		wantErr    bool
		wantStyles int32
	}{
		{name: "exact limit succeeds", deepest: maxCSSImportDepth, wantStyles: maxCSSImportDepth + 1},
		{name: "one beyond limit fails before fetching next stylesheet", deepest: maxCSSImportDepth + 1, wantErr: true, wantStyles: maxCSSImportDepth + 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var stylesheetHits atomic.Int32
			var hitMu sync.Mutex
			stylesheetPaths := make(map[string]int)
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/" {
					w.Header().Set("Content-Type", "text/html; charset=utf-8")
					_, _ = w.Write([]byte(`<!doctype html><html><head><link rel="stylesheet" href="/s0.css"></head><body><p>ready</p></body></html>`))
					return
				}
				var index int
				if _, err := fmt.Sscanf(r.URL.Path, "/s%d.css", &index); err != nil {
					http.NotFound(w, r)
					return
				}
				stylesheetHits.Add(1)
				hitMu.Lock()
				stylesheetPaths[r.URL.Path]++
				hitMu.Unlock()
				w.Header().Set("Content-Type", "text/css; charset=utf-8")
				if index < tc.deepest {
					_, _ = fmt.Fprintf(w, `@import url("/s%d.css");`, index+1)
					return
				}
				_, _ = w.Write([]byte("p { color: red; }"))
			}))
			defer server.Close()

			browser, err := New()
			if err != nil {
				t.Fatal(err)
			}
			defer browser.Close()
			page, err := browser.NewPage()
			if err != nil {
				t.Fatal(err)
			}
			page.pipeline.fetcher = &HTTPResourceLoader{Client: server.Client()}

			err = page.Navigate(context.Background(), server.URL+"/")
			if tc.wantErr {
				if err == nil || !strings.Contains(err.Error(), fmt.Sprintf("CSS @import nesting exceeds limit %d", maxCSSImportDepth)) {
					t.Fatalf("Navigate error = %v, want CSS import depth limit error", err)
				}
			} else if err != nil {
				t.Fatalf("Navigate at exact depth limit: %v", err)
			}
			if got := stylesheetHits.Load(); got != tc.wantStyles {
				t.Fatalf("stylesheet fetch count = %d, want %d; per-path requests: %v", got, tc.wantStyles, stylesheetPaths)
			}
			if !tc.wantErr {
				if got := page.Document().QuerySelector("p"); got == nil || got.TextContent() != "ready" {
					t.Fatal("document did not commit at the exact CSS import depth limit")
				}
			}
		})
	}
}

func TestNavigateResolvesRelativeCSSImportsAgainstFinalURLAfterMultipleRedirects(t *testing.T) {
	var originNestedHits, intermediateNestedHits, finalStylesheetHits, finalNestedHits atomic.Int32
	finalServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/css; charset=utf-8")
		switch r.URL.Path {
		case "/assets/css/main.css":
			finalStylesheetHits.Add(1)
			_, _ = w.Write([]byte(`@import url("nested.css"); .main { color: red; }`))
		case "/assets/css/nested.css":
			finalNestedHits.Add(1)
			_, _ = w.Write([]byte(`p { color: rgb(1, 2, 3); }`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer finalServer.Close()

	intermediateServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/hop.css" {
			http.Redirect(w, r, finalServer.URL+"/assets/css/main.css", http.StatusFound)
			return
		}
		if r.URL.Path == "/assets/css/nested.css" {
			intermediateNestedHits.Add(1)
		}
		http.NotFound(w, r)
	}))
	defer intermediateServer.Close()

	originServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/":
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write([]byte(`<!doctype html><html><head><link rel="stylesheet" href="/root.css"></head><body><p>ready</p></body></html>`))
		case "/root.css":
			w.Header().Set("Content-Type", "text/css; charset=utf-8")
			_, _ = w.Write([]byte(`@import url("/redirect.css");`))
		case "/redirect.css":
			http.Redirect(w, r, intermediateServer.URL+"/hop.css", http.StatusFound)
		case "/assets/css/nested.css":
			originNestedHits.Add(1)
			http.NotFound(w, r)
		default:
			http.NotFound(w, r)
		}
	}))
	defer originServer.Close()

	browser, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil {
		t.Fatal(err)
	}
	page.pipeline.fetcher = &HTTPResourceLoader{Client: originServer.Client()}

	if err := page.Navigate(context.Background(), originServer.URL+"/"); err != nil {
		t.Fatalf("Navigate with a multi-hop redirected stylesheet and relative import: %v", err)
	}
	if got := finalStylesheetHits.Load(); got != 1 {
		t.Fatalf("final redirected stylesheet request count = %d, want 1", got)
	}
	if got := finalNestedHits.Load(); got != 1 {
		t.Fatalf("relative nested stylesheet requests at final redirect origin = %d, want 1", got)
	}
	if got := intermediateNestedHits.Load(); got != 0 {
		t.Fatalf("relative nested stylesheet requests at intermediate redirect origin = %d, want 0", got)
	}
	if got := originNestedHits.Load(); got != 0 {
		t.Fatalf("relative nested stylesheet requests at original origin = %d, want 0", got)
	}
	if got := page.Document().QuerySelector("p"); got == nil || got.TextContent() != "ready" {
		t.Fatal("document did not commit after resolving the multi-hop redirected stylesheet's relative import")
	}
}

func TestNavigateDeduplicatesMultiHopRedirectedCSSImportByFinalURL(t *testing.T) {
	var branchAHits, branchBHits, firstAliasHits, intermediateHits, finalHits atomic.Int32
	finalServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/assets/css/shared.css" {
			http.NotFound(w, r)
			return
		}
		finalHits.Add(1)
		w.Header().Set("Content-Type", "text/css; charset=utf-8")
		_, _ = w.Write([]byte("p { color: red; }"))
	}))
	defer finalServer.Close()

	intermediateServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/hop.css" {
			intermediateHits.Add(1)
			http.Redirect(w, r, finalServer.URL+"/assets/css/shared.css", http.StatusFound)
			return
		}
		http.NotFound(w, r)
	}))
	defer intermediateServer.Close()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/":
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write([]byte(`<!doctype html><html><head><link rel="stylesheet" href="/root.css"></head><body><p>ready</p></body></html>`))
		case "/root.css":
			w.Header().Set("Content-Type", "text/css; charset=utf-8")
			_, _ = w.Write([]byte(`@import url("/branch-a.css"); @import url("/branch-b.css");`))
		case "/branch-a.css":
			branchAHits.Add(1)
			w.Header().Set("Content-Type", "text/css; charset=utf-8")
			_, _ = w.Write([]byte(`@import url("/first.css");`))
		case "/branch-b.css":
			branchBHits.Add(1)
			w.Header().Set("Content-Type", "text/css; charset=utf-8")
			_, _ = fmt.Fprintf(w, `@import url("%s/assets/css/shared.css");`, finalServer.URL)
		case "/first.css":
			firstAliasHits.Add(1)
			http.Redirect(w, r, intermediateServer.URL+"/hop.css", http.StatusFound)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	browser, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil {
		t.Fatal(err)
	}
	page.pipeline.fetcher = &HTTPResourceLoader{Client: server.Client()}

	if err := page.Navigate(context.Background(), server.URL+"/"); err != nil {
		t.Fatalf("Navigate with a multi-hop redirected import followed by a direct final-URL import in another branch: %v", err)
	}
	if got := branchAHits.Load(); got != 1 {
		t.Fatalf("first branch stylesheet request count = %d, want 1", got)
	}
	if got := branchBHits.Load(); got != 1 {
		t.Fatalf("second branch stylesheet request count = %d, want 1", got)
	}
	if got := firstAliasHits.Load(); got != 1 {
		t.Fatalf("first redirect alias request count = %d, want 1", got)
	}
	if got := intermediateHits.Load(); got != 1 {
		t.Fatalf("intermediate redirect request count = %d, want 1", got)
	}
	if got := finalHits.Load(); got != 1 {
		t.Fatalf("shared final stylesheet request count = %d, want 1 after later branch reuses the final-URL cache entry", got)
	}
	if got := page.Document().QuerySelector("p"); got == nil || got.TextContent() != "ready" {
		t.Fatal("document did not commit after reusing the final stylesheet cache entry across recursive branches")
	}
}

func TestNavigateResolvesNestedCSSImportsFromRedirectedQueryURL(t *testing.T) {
	var redirectedHits, nestedHits, leafHits atomic.Int32
	finalServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/css; charset=utf-8")
		switch {
		case r.URL.Path == "/assets/css/main.css" && r.URL.Query().Get("version") == "42":
			redirectedHits.Add(1)
			_, _ = w.Write([]byte(`@import url("nested.css?theme=dark");`))
		case r.URL.Path == "/assets/css/nested.css" && r.URL.Query().Get("theme") == "dark":
			nestedHits.Add(1)
			_, _ = w.Write([]byte(`@import url("leaf.css");`))
		case r.URL.Path == "/assets/css/leaf.css" && r.URL.RawQuery == "":
			leafHits.Add(1)
			_, _ = w.Write([]byte("p { color: green; }"))
		default:
			http.NotFound(w, r)
		}
	}))
	defer finalServer.Close()

	originServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/":
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write([]byte(`<!doctype html><html><head><link rel="stylesheet" href="/root.css"></head><body><p>ready</p></body></html>`))
		case "/root.css":
			w.Header().Set("Content-Type", "text/css; charset=utf-8")
			_, _ = w.Write([]byte(`@import url("/redirect.css");`))
		case "/redirect.css":
			http.Redirect(w, r, finalServer.URL+"/assets/css/main.css?version=42", http.StatusFound)
		default:
			http.NotFound(w, r)
		}
	}))
	defer originServer.Close()

	browser, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil {
		t.Fatal(err)
	}
	page.pipeline.fetcher = &HTTPResourceLoader{Client: originServer.Client()}

	if err := page.Navigate(context.Background(), originServer.URL+"/"); err != nil {
		t.Fatalf("Navigate with a redirected stylesheet URL containing a query: %v", err)
	}
	if got := redirectedHits.Load(); got != 1 {
		t.Fatalf("redirected stylesheet request count = %d, want 1", got)
	}
	if got := nestedHits.Load(); got != 1 {
		t.Fatalf("relative nested stylesheet request count = %d, want 1", got)
	}
	if got := leafHits.Load(); got != 1 {
		t.Fatalf("relative leaf stylesheet request count = %d, want 1", got)
	}
	if got := page.Document().QuerySelector("p"); got == nil || got.TextContent() != "ready" {
		t.Fatal("document did not commit after resolving relative imports from a query-bearing redirect URL")
	}
}


func TestNavigateNormalizesDotSegmentsInNestedCSSImportURLs(t *testing.T) {
	var redirectedHits, nestedHits, leafHits atomic.Int32
	finalServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/css; charset=utf-8")
		switch r.URL.Path {
		case "/assets/css/components/main.css":
			redirectedHits.Add(1)
			_, _ = w.Write([]byte(`@import url("../shared/./theme.css");`))
		case "/assets/css/shared/theme.css":
			nestedHits.Add(1)
			_, _ = w.Write([]byte(`@import url("../../tokens.css");`))
		case "/assets/tokens.css":
			leafHits.Add(1)
			_, _ = w.Write([]byte("p { color: purple; }"))
		default:
			http.NotFound(w, r)
		}
	}))
	defer finalServer.Close()

	originServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/":
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write([]byte(`<!doctype html><html><head><link rel="stylesheet" href="/root.css"></head><body><p>ready</p></body></html>`))
		case "/root.css":
			w.Header().Set("Content-Type", "text/css; charset=utf-8")
			_, _ = w.Write([]byte(`@import url("/redirect.css");`))
		case "/redirect.css":
			http.Redirect(w, r, finalServer.URL+"/assets/css/components/main.css", http.StatusFound)
		default:
			http.NotFound(w, r)
		}
	}))
	defer originServer.Close()

	browser, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil {
		t.Fatal(err)
	}
	page.pipeline.fetcher = &HTTPResourceLoader{Client: originServer.Client()}

	if err := page.Navigate(context.Background(), originServer.URL+"/"); err != nil {
		t.Fatalf("Navigate with dot-segment relative CSS imports after redirect: %v", err)
	}
	if got := redirectedHits.Load(); got != 1 {
		t.Fatalf("redirected stylesheet request count = %d, want 1", got)
	}
	if got := nestedHits.Load(); got != 1 {
		t.Fatalf("normalized nested stylesheet request count = %d, want 1", got)
	}
	if got := leafHits.Load(); got != 1 {
		t.Fatalf("normalized second-level stylesheet request count = %d, want 1", got)
	}
	if got := page.Document().QuerySelector("p"); got == nil || got.TextContent() != "ready" {
		t.Fatal("document did not commit after resolving dot-segment relative CSS imports")
	}
}


func TestNavigateResolvesProtocolRelativeCSSImportsAndNestedURLs(t *testing.T) {
	var mainHits, nestedHits atomic.Int32
	cssServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/css; charset=utf-8")
		switch r.URL.Path {
		case "/assets/css/main.css":
			mainHits.Add(1)
			_, _ = w.Write([]byte(`@import url("nested/theme.css");`))
		case "/assets/css/nested/theme.css":
			nestedHits.Add(1)
			_, _ = w.Write([]byte("p { color: teal; }"))
		default:
			http.NotFound(w, r)
		}
	}))
	defer cssServer.Close()

	originServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/":
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write([]byte(`<!doctype html><html><head><link rel="stylesheet" href="/root.css"></head><body><p>ready</p></body></html>`))
		case "/root.css":
			w.Header().Set("Content-Type", "text/css; charset=utf-8")
			protocolRelativeURL := strings.TrimPrefix(cssServer.URL, "http:")
			_, _ = fmt.Fprintf(w, `@import url("%s/assets/css/main.css");`, protocolRelativeURL)
		default:
			http.NotFound(w, r)
		}
	}))
	defer originServer.Close()

	browser, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil {
		t.Fatal(err)
	}
	page.pipeline.fetcher = &HTTPResourceLoader{Client: originServer.Client()}

	if err := page.Navigate(context.Background(), originServer.URL+"/"); err != nil {
		t.Fatalf("Navigate with protocol-relative CSS import: %v", err)
	}
	if got := mainHits.Load(); got != 1 {
		t.Fatalf("protocol-relative stylesheet request count = %d, want 1", got)
	}
	if got := nestedHits.Load(); got != 1 {
		t.Fatalf("nested stylesheet request count on protocol-relative origin = %d, want 1", got)
	}
	if got := page.Document().QuerySelector("p"); got == nil || got.TextContent() != "ready" {
		t.Fatal("document did not commit after resolving protocol-relative CSS imports")
	}
}


func TestNavigateResolvesPercentEncodedPathsInRecursiveCSSImports(t *testing.T) {
	var mainHits, nestedHits atomic.Int32
	cssServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/css; charset=utf-8")
		switch r.URL.Path {
		case "/styles/themes/theme dark.css":
			mainHits.Add(1)
			if got := r.URL.EscapedPath(); got != "/styles/themes/theme%20dark.css" {
				t.Errorf("escaped main stylesheet path = %q, want /styles/themes/theme%%20dark.css", got)
			}
			_, _ = w.Write([]byte(`@import url("../tokens/color%20palette.css");`))
		case "/styles/tokens/color palette.css":
			nestedHits.Add(1)
			if got := r.URL.EscapedPath(); got != "/styles/tokens/color%20palette.css" {
				t.Errorf("escaped nested stylesheet path = %q, want /styles/tokens/color%%20palette.css", got)
			}
			_, _ = w.Write([]byte("p { color: navy; }"))
		default:
			http.NotFound(w, r)
		}
	}))
	defer cssServer.Close()

	originServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/":
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write([]byte(`<!doctype html><html><head><link rel="stylesheet" href="/root.css"></head><body><p>ready</p></body></html>`))
		case "/root.css":
			w.Header().Set("Content-Type", "text/css; charset=utf-8")
			_, _ = fmt.Fprintf(w, `@import url("%s/styles/themes/theme%%20dark.css");`, cssServer.URL)
		default:
			http.NotFound(w, r)
		}
	}))
	defer originServer.Close()

	browser, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil {
		t.Fatal(err)
	}
	page.pipeline.fetcher = &HTTPResourceLoader{Client: originServer.Client()}

	if err := page.Navigate(context.Background(), originServer.URL+"/"); err != nil {
		t.Fatalf("Navigate with percent-encoded recursive CSS import paths: %v", err)
	}
	if got := mainHits.Load(); got != 1 {
		t.Fatalf("percent-encoded main stylesheet request count = %d, want 1", got)
	}
	if got := nestedHits.Load(); got != 1 {
		t.Fatalf("percent-encoded nested stylesheet request count = %d, want 1", got)
	}
	if got := page.Document().QuerySelector("p"); got == nil || got.TextContent() != "ready" {
		t.Fatal("document did not commit after resolving percent-encoded CSS import paths")
	}
}


func TestNavigateResolvesEscapedReservedCharactersInRecursiveCSSImportPaths(t *testing.T) {
	var mainHits, nestedHits atomic.Int32
	cssServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/css; charset=utf-8")
		switch r.URL.Path {
		case "/styles/theme#dark?v1.css":
			mainHits.Add(1)
			if got := r.URL.EscapedPath(); got != "/styles/theme%23dark%3Fv1.css" {
				t.Errorf("escaped main stylesheet path = %q, want /styles/theme%%23dark%%3Fv1.css", got)
			}
			_, _ = w.Write([]byte("@import url(\"../tokens/color%3Bpalette.css\");"))
		case "/tokens/color;palette.css":
			nestedHits.Add(1)
			if got := r.URL.EscapedPath(); got != "/tokens/color%3Bpalette.css" {
				t.Errorf("escaped nested stylesheet path = %q, want /tokens/color%%3Bpalette.css", got)
			}
			_, _ = w.Write([]byte("p { color: maroon; }"))
		default:
			http.NotFound(w, r)
		}
	}))
	defer cssServer.Close()

	originServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/":
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write([]byte("<!doctype html><html><head><link rel=\"stylesheet\" href=\"/root.css\"></head><body><p>ready</p></body></html>"))
		case "/root.css":
			w.Header().Set("Content-Type", "text/css; charset=utf-8")
			_, _ = fmt.Fprintf(w, "@import url(\"%s/styles/theme%%23dark%%3Fv1.css\");", cssServer.URL)
		default:
			http.NotFound(w, r)
		}
	}))
	defer originServer.Close()

	browser, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil {
		t.Fatal(err)
	}
	page.pipeline.fetcher = &HTTPResourceLoader{Client: originServer.Client()}

	if err := page.Navigate(context.Background(), originServer.URL+"/"); err != nil {
		t.Fatalf("Navigate with escaped reserved characters in recursive CSS import paths: %v", err)
	}
	if got := mainHits.Load(); got != 1 {
		t.Fatalf("escaped main stylesheet request count = %d, want 1", got)
	}
	if got := nestedHits.Load(); got != 1 {
		t.Fatalf("escaped nested stylesheet request count = %d, want 1", got)
	}
	if got := page.Document().QuerySelector("p"); got == nil || got.TextContent() != "ready" {
		t.Fatal("document did not commit after resolving escaped reserved characters in CSS import paths")
	}
}


func TestNavigateResolvesQueryOnlyRecursiveCSSImportAgainstCurrentPath(t *testing.T) {
	var mainHits, themedHits, paletteHits atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/css; charset=utf-8")
		switch {
		case r.URL.Path == "/assets/css/main.css" && r.URL.Query().Get("version") == "42":
			mainHits.Add(1)
			_, _ = w.Write([]byte(`@import url("nested.css?theme=dark");`))
		case r.URL.Path == "/assets/css/nested.css" && r.URL.Query().Get("theme") == "dark":
			themedHits.Add(1)
			_, _ = w.Write([]byte(`@import url("?palette=warm");`))
		case r.URL.Path == "/assets/css/nested.css" && r.URL.Query().Get("palette") == "warm":
			paletteHits.Add(1)
			_, _ = w.Write([]byte("p { color: sienna; }"))
		case r.URL.Path == "/" :
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write([]byte(`<!doctype html><html><head><link rel="stylesheet" href="/root.css"></head><body><p>ready</p></body></html>`))
		case r.URL.Path == "/root.css":
			_, _ = w.Write([]byte(`@import url("/assets/css/main.css?version=42");`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	browser, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil {
		t.Fatal(err)
	}
	page.pipeline.fetcher = &HTTPResourceLoader{Client: server.Client()}

	if err := page.Navigate(context.Background(), server.URL+"/"); err != nil {
		t.Fatalf("Navigate with query-only nested CSS import: %v", err)
	}
	if got := mainHits.Load(); got != 1 {
		t.Fatalf("query-bearing main stylesheet request count = %d, want 1", got)
	}
	if got := themedHits.Load(); got != 1 {
		t.Fatalf("themed nested stylesheet request count = %d, want 1", got)
	}
	if got := paletteHits.Load(); got != 1 {
		t.Fatalf("query-only palette stylesheet request count = %d, want 1", got)
	}
	if got := page.Document().QuerySelector("p"); got == nil || got.TextContent() != "ready" {
		t.Fatal("document did not commit after resolving a query-only CSS import")
	}
}

// TestNavigateDetectsIndirectCSSImportCyclesAcrossRedirectAliases verifies
// that cycle detection considers both requested and final stylesheet URLs.
// The last alias redirects back to the first stylesheet's final URL.
func TestNavigateDetectsIndirectCSSImportCyclesAcrossRedirectAliases(t *testing.T) {
	var aliasAHits, aliasBHits, aliasCycleHits atomic.Int32
	var canonicalAHits, canonicalBHits atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/":
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write([]byte(`<!doctype html><html><head><link rel="stylesheet" href="/root.css"></head><body><p>ready</p></body></html>`))
		case "/root.css":
			w.Header().Set("Content-Type", "text/css; charset=utf-8")
			_, _ = w.Write([]byte(`@import url("/alias-a.css");`))
		case "/alias-a.css":
			aliasAHits.Add(1)
			http.Redirect(w, r, "/canonical-a.css", http.StatusFound)
		case "/canonical-a.css":
			canonicalAHits.Add(1)
			w.Header().Set("Content-Type", "text/css; charset=utf-8")
			_, _ = w.Write([]byte(`@import url("/alias-b.css"); p { color: teal; }`))
		case "/alias-b.css":
			aliasBHits.Add(1)
			http.Redirect(w, r, "/canonical-b.css", http.StatusFound)
		case "/canonical-b.css":
			canonicalBHits.Add(1)
			w.Header().Set("Content-Type", "text/css; charset=utf-8")
			_, _ = w.Write([]byte(`@import url("/alias-a-cycle.css"); h1 { color: navy; }`))
		case "/alias-a-cycle.css":
			aliasCycleHits.Add(1)
			http.Redirect(w, r, "/canonical-a.css", http.StatusFound)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	browser, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil {
		t.Fatal(err)
	}
	page.pipeline.fetcher = &HTTPResourceLoader{Client: server.Client()}

	if err := page.Navigate(context.Background(), server.URL+"/"); err != nil {
		t.Fatalf("Navigate with indirect redirected CSS import cycle: %v", err)
	}
	for name, got := range map[string]int32{
		"first redirect alias": aliasAHits.Load(),
		"second redirect alias": aliasBHits.Load(),
		"cycle redirect alias": aliasCycleHits.Load(),
		"canonical first stylesheet (initial plus redirect cycle target)": canonicalAHits.Load(),
		"canonical second stylesheet": canonicalBHits.Load(),
	} {
		want := int32(1)
		if name == "canonical first stylesheet (initial plus redirect cycle target)" { want = 2 }
		if got != want {
			t.Errorf("%s request count = %d, want %d", name, got, want)
		}
	}
	if got := page.Document().QuerySelector("p"); got == nil || got.TextContent() != "ready" {
		t.Fatal("document did not commit after detecting an indirect redirected CSS import cycle")
	}
}

// TestNavigateEvaluatesCSSImportMediaListsAtEveryRecursiveLevel verifies
// comma-separated media alternatives for both root and nested imports.
func TestNavigateEvaluatesCSSImportMediaListsAtEveryRecursiveLevel(t *testing.T) {
	var multiMediaHits, parentHits, nestedMultiMediaHits, printOnlyHits atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/":
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write([]byte(`<!doctype html><html><head><link rel="stylesheet" href="/root.css"></head><body><p>ready</p></body></html>`))
		case "/root.css":
			w.Header().Set("Content-Type", "text/css; charset=utf-8")
			_, _ = w.Write([]byte(`@import url("/multi.css") print, screen; @import url("/parent.css") screen;`))
		case "/multi.css":
			multiMediaHits.Add(1)
			w.Header().Set("Content-Type", "text/css; charset=utf-8")
			_, _ = w.Write([]byte(`h1 { color: teal; }`))
		case "/parent.css":
			parentHits.Add(1)
			w.Header().Set("Content-Type", "text/css; charset=utf-8")
			_, _ = w.Write([]byte(`@import url("/nested-multi.css") print, screen; @import url("/print-only.css") print;`))
		case "/nested-multi.css":
			nestedMultiMediaHits.Add(1)
			w.Header().Set("Content-Type", "text/css; charset=utf-8")
			_, _ = w.Write([]byte(`p { color: green; }`))
		case "/print-only.css":
			printOnlyHits.Add(1)
			w.Header().Set("Content-Type", "text/css; charset=utf-8")
			_, _ = w.Write([]byte(`p { color: red; }`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	browser, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil {
		t.Fatal(err)
	}
	page.pipeline.fetcher = &HTTPResourceLoader{Client: server.Client()}

	if err := page.Navigate(context.Background(), server.URL+"/"); err != nil {
		t.Fatalf("Navigate with comma-separated CSS import media alternatives: %v", err)
	}
	for name, got := range map[string]int32{
		"root comma-separated media import": multiMediaHits.Load(),
		"nested parent stylesheet": parentHits.Load(),
		"nested comma-separated media import": nestedMultiMediaHits.Load(),
		"print-only nested import": printOnlyHits.Load(),
	} {
		want := int32(1)
		if name == "print-only nested import" {
			want = 0
		}
		if got != want {
			t.Errorf("%s fetch count = %d, want %d", name, got, want)
		}
	}
	if got := page.Document().QuerySelector("p"); got == nil || got.TextContent() != "ready" {
		t.Fatal("document did not commit after evaluating recursive CSS import media lists")
	}
}

// TestNavigateEvaluatesOnlyAndNotQualifiersForRecursiveCSSImports verifies
// media-type qualifiers are applied to root and nested imports without
// fetching imports excluded by a negated media type.
func TestNavigateEvaluatesOnlyAndNotQualifiersForRecursiveCSSImports(t *testing.T) {
	var onlyRootHits, notRootHits, parentHits atomic.Int32
	var onlyNestedHits, notNestedHits, excludedHits atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/":
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write([]byte(`<!doctype html><html><head><link rel="stylesheet" href="/root.css"></head><body><p>ready</p></body></html>`))
		case "/root.css":
			w.Header().Set("Content-Type", "text/css; charset=utf-8")
			_, _ = w.Write([]byte(`@import url("/only-root.css") only screen; @import url("/not-root.css") not print; @import url("/parent.css") screen;`))
		case "/only-root.css":
			onlyRootHits.Add(1)
			w.Header().Set("Content-Type", "text/css; charset=utf-8")
			_, _ = w.Write([]byte(`h1 { color: teal; }`))
		case "/not-root.css":
			notRootHits.Add(1)
			w.Header().Set("Content-Type", "text/css; charset=utf-8")
			_, _ = w.Write([]byte(`h2 { color: teal; }`))
		case "/parent.css":
			parentHits.Add(1)
			w.Header().Set("Content-Type", "text/css; charset=utf-8")
			_, _ = w.Write([]byte(`@import url("/only-nested.css") only screen; @import url("/not-nested.css") not print; @import url("/excluded.css") not screen;`))
		case "/only-nested.css":
			onlyNestedHits.Add(1)
			w.Header().Set("Content-Type", "text/css; charset=utf-8")
			_, _ = w.Write([]byte(`p { color: green; }`))
		case "/not-nested.css":
			notNestedHits.Add(1)
			w.Header().Set("Content-Type", "text/css; charset=utf-8")
			_, _ = w.Write([]byte(`p { color: blue; }`))
		case "/excluded.css":
			excludedHits.Add(1)
			w.Header().Set("Content-Type", "text/css; charset=utf-8")
			_, _ = w.Write([]byte(`p { color: red; }`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	browser, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil {
		t.Fatal(err)
	}
	page.pipeline.fetcher = &HTTPResourceLoader{Client: server.Client()}

	if err := page.Navigate(context.Background(), server.URL+"/"); err != nil {
		t.Fatalf("Navigate with only/not CSS import media qualifiers: %v", err)
	}
	for name, got := range map[string]int32{
		"root only screen import": onlyRootHits.Load(),
		"root not print import": notRootHits.Load(),
		"nested parent stylesheet": parentHits.Load(),
		"nested only screen import": onlyNestedHits.Load(),
		"nested not print import": notNestedHits.Load(),
		"nested not screen import": excludedHits.Load(),
	} {
		want := int32(1)
		if name == "nested not screen import" {
			want = 0
		}
		if got != want {
			t.Errorf("%s fetch count = %d, want %d", name, got, want)
		}
	}
	if got := page.Document().QuerySelector("p"); got == nil || got.TextContent() != "ready" {
		t.Fatal("document did not commit after evaluating only/not recursive CSS import qualifiers")
	}
}

// TestCSSViewportMediaFeatureThresholdBoundaries verifies inclusive and
// exclusive viewport comparisons at exact CSS pixel thresholds.
func TestCSSViewportMediaFeatureThresholdBoundaries(t *testing.T) {
	tests := []struct {
		name   string
		query  string
		width  int
		height int
		want   bool
	}{
		{name: "min width equals threshold", query: "(min-width: 1280px)", width: 1280, height: 800, want: true},
		{name: "max width equals threshold", query: "(max-width: 1280px)", width: 1280, height: 800, want: true},
		{name: "exact width equals threshold", query: "(width: 1280px)", width: 1280, height: 800, want: true},
		{name: "min width just above threshold", query: "(min-width: 1280.5px)", width: 1280, height: 800, want: false},
		{name: "max width just below threshold", query: "(max-width: 1279.5px)", width: 1280, height: 800, want: false},
		{name: "range inclusive lower bound", query: "(width >= 1280px)", width: 1280, height: 800, want: true},
		{name: "range exclusive lower bound", query: "(1280px < width)", width: 1280, height: 800, want: false},
		{name: "range between adjacent bounds", query: "(1279px < width < 1281px)", width: 1280, height: 800, want: true},

		{name: "uppercase feature name", query: "(MIN-WIDTH: 1280px)", width: 1280, height: 800, want: true},
		{name: "mixed-case feature name", query: "(Min-Width: 1280px)", width: 1280, height: 800, want: true},
		{name: "uppercase range feature name", query: "(WIDTH >= 1280px)", width: 1280, height: 800, want: true},
		{name: "uppercase orientation keyword", query: "(orientation: LANDSCAPE)", width: 1280, height: 800, want: true},
		{name: "mixed-case orientation keyword", query: "(Orientation: Portrait)", width: 800, height: 1280, want: true},
		{name: "landscape excludes square viewport", query: "(orientation: landscape)", width: 800, height: 800, want: false},
		{name: "portrait includes square viewport", query: "(orientation: portrait)", width: 800, height: 800, want: true},
		{name: "zero viewport fails width feature closed", query: "(min-width: 1px)", width: 0, height: 800, want: false},
		{name: "negative viewport fails width feature closed", query: "(min-width: 1px)", width: -1, height: 800, want: false},
		{name: "negative threshold is invalid", query: "(min-width: -1px)", width: 1280, height: 800, want: false},
		{name: "unknown unit fails closed", query: "(min-width: 1vw)", width: 1280, height: 800, want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := stylesheetMediaAppliesForViewport(tt.query, tt.width, tt.height); got != tt.want {
				t.Errorf("stylesheetMediaAppliesForViewport(%q, %d, %d) = %t, want %t",
					tt.query, tt.width, tt.height, got, tt.want)
			}
		})
	}
}

// TestCSSViewportLengthUnitConversionsAndAspectRatioBoundaries locks down
// absolute CSS length conversion and aspect-ratio comparison boundaries.
func TestCSSViewportLengthUnitConversionsAndAspectRatioBoundaries(t *testing.T) {
	lengths := []struct { name, value string }{
		{name: "pixels", value: "96px"},
		{name: "root em", value: "6rem"},
		{name: "em", value: "6em"},
		{name: "inches", value: "1in"},
		{name: "centimeters", value: "2.54cm"},
		{name: "millimeters", value: "25.4mm"},
		{name: "quarter millimeters", value: "101.6q"},
		{name: "points", value: "72pt"},
		{name: "picas", value: "6pc"},
	}
	for _, tt := range lengths {
		t.Run(tt.name, func(t *testing.T) {
			if got := stylesheetMediaAppliesForViewport("(min-width: "+tt.value+")", 96, 40); !got {
				t.Errorf("equivalent length %q should match 96 CSS px", tt.value)
			}
		})
	}

	ratioTests := []struct {
		name, query string
		width, height int
		want bool
	}{
		{name: "exact aspect ratio", query: "(aspect-ratio: 16/9)", width: 1600, height: 900, want: true},
		{name: "decimal approximation of repeating ratio", query: "(aspect-ratio: 1.3333333333/1)", width: 800, height: 600, want: true},
		{name: "nearby but unequal ratio", query: "(aspect-ratio: 1/1)", width: 2000000000, height: 2000000001, want: false},
		{name: "large scaled integer ratio exact", query: "(aspect-ratio: 200000000000000000000/199999999900000000000)", width: 2000000000, height: 1999999999, want: true},
		{name: "large scaled integer ratio rejects adjacent height", query: "(aspect-ratio: 200000000000000000000/199999999900000000000)", width: 2000000000, height: 1999999998, want: false},
		{name: "large integer ratio above minimum boundary", query: "(min-aspect-ratio: 200000000000000000000/199999999900000000000)", width: 2000000000, height: 1999999998, want: true},
		{name: "large integer ratio below minimum boundary", query: "(min-aspect-ratio: 200000000000000000000/199999999900000000000)", width: 2000000000, height: 2000000000, want: false},
		{name: "large integer ratio below maximum boundary", query: "(max-aspect-ratio: 200000000000000000000/199999999900000000000)", width: 2000000000, height: 2000000000, want: true},
		{name: "large integer ratio above maximum boundary", query: "(max-aspect-ratio: 200000000000000000000/199999999900000000000)", width: 2000000000, height: 1999999998, want: false},
		{name: "minimum ratio equality", query: "(min-aspect-ratio: 16/9)", width: 1600, height: 900, want: true},
		{name: "maximum ratio equality", query: "(max-aspect-ratio: 16/9)", width: 1600, height: 900, want: true},
		{name: "above minimum ratio", query: "(min-aspect-ratio: 16/9)", width: 1600, height: 899, want: true},
		{name: "above maximum ratio", query: "(max-aspect-ratio: 16/9)", width: 1600, height: 899, want: false},
		{name: "below minimum ratio", query: "(min-aspect-ratio: 16/9)", width: 1599, height: 900, want: false},
		{name: "below maximum ratio", query: "(max-aspect-ratio: 16/9)", width: 1599, height: 900, want: true},
		{name: "ratio whitespace", query: "(aspect-ratio:  16 / 9 )", width: 1600, height: 900, want: true},
		{name: "zero numerator", query: "(aspect-ratio: 0/9)", width: 1600, height: 900, want: false},
		{name: "zero denominator", query: "(aspect-ratio: 16/0)", width: 1600, height: 900, want: false},
		{name: "negative numerator", query: "(aspect-ratio: -16/9)", width: 1600, height: 900, want: false},
		{name: "missing denominator", query: "(aspect-ratio: 16)", width: 1600, height: 900, want: false},
		{name: "invalid numeric component", query: "(aspect-ratio: wide/9)", width: 1600, height: 900, want: false},
		{name: "hexadecimal numerator rejected", query: "(aspect-ratio: 0x1p4/9)", width: 1600, height: 900, want: false},
		{name: "hexadecimal denominator rejected", query: "(aspect-ratio: 16/0x1p3)", width: 1600, height: 900, want: false},
		{name: "malformed exponent rejected", query: "(aspect-ratio: 1e+/9)", width: 1600, height: 900, want: false},
		{name: "underflowing numerator rejected", query: "(aspect-ratio: 1e-999/9)", width: 1600, height: 900, want: false},
		{name: "overflowing denominator rejected", query: "(aspect-ratio: 16/1e999)", width: 1600, height: 900, want: false},
		{name: "ratio quotient underflow rejected", query: "(aspect-ratio: 1e-300/1e300)", width: 1600, height: 900, want: false},
		{name: "ratio quotient overflow rejected", query: "(max-aspect-ratio: 1e300/1e-300)", width: 1600, height: 900, want: false},
		{name: "zero viewport width", query: "(min-aspect-ratio: 16/9)", width: 0, height: 900, want: false},
		{name: "zero viewport height", query: "(min-aspect-ratio: 16/9)", width: 1600, height: 0, want: false},
	}
	for _, tt := range ratioTests {
		t.Run(tt.name, func(t *testing.T) {
			if got := stylesheetMediaAppliesForViewport(tt.query, tt.width, tt.height); got != tt.want {
				t.Errorf("stylesheetMediaAppliesForViewport(%q, %d, %d) = %t, want %t", tt.query, tt.width, tt.height, got, tt.want)
			}
		})
	}
}

// TestCSSViewportMediaQueryClauseListsAndBooleanComposition verifies OR,
// clause-local negation, media types, and top-level AND parsing.
func TestCSSViewportMediaQueryClauseListsAndBooleanComposition(t *testing.T) {
	tests := []struct { name, query string; width, height int; want bool }{
		{name: "first comma alternative matches", query: "screen, print", width: 1280, height: 800, want: true},
		{name: "second comma alternative matches", query: "print, screen", width: 1280, height: 800, want: true},
		{name: "no comma alternative matches", query: "print, speech", width: 1280, height: 800, want: false},
		{name: "not applies to complete first clause", query: "not print and (min-width: 1200px), print", width: 1280, height: 800, want: true},
		{name: "negated matching clause does not leak", query: "not screen, print", width: 1280, height: 800, want: false},
		{name: "negated nonmatching clause matches", query: "not print, speech", width: 1280, height: 800, want: true},
		{name: "all media type", query: "all and (min-width: 1200px)", width: 1280, height: 800, want: true},
		{name: "unknown media type fails closed", query: "speech and (min-width: 1px)", width: 1280, height: 800, want: false},
		{name: "not unknown media type matches", query: "not speech", width: 1280, height: 800, want: true},
		{name: "not aural legacy media type matches", query: "not aural", width: 1280, height: 800, want: true},
		{name: "not braille legacy media type matches", query: "not braille", width: 1280, height: 800, want: true},
		{name: "not embossed legacy media type matches", query: "not embossed", width: 1280, height: 800, want: true},
		{name: "not handheld legacy media type matches", query: "not handheld", width: 1280, height: 800, want: true},
		{name: "not projection legacy media type matches", query: "not projection", width: 1280, height: 800, want: true},
		{name: "not tty legacy media type matches", query: "not tty", width: 1280, height: 800, want: true},
		{name: "not tv legacy media type matches", query: "not tv", width: 1280, height: 800, want: true},
		{name: "only tv legacy media type does not match", query: "only tv", width: 1280, height: 800, want: false},
		{name: "feature-level not matches false feature", query: "not (min-width: 1200px)", width: 800, height: 600, want: true},
		{name: "feature-level not rejects true feature", query: "not (min-width: 1200px)", width: 1280, height: 800, want: false},
		{name: "feature-level not invalid when combined with and", query: "not (min-width: 1200px) and (max-width: 2000px)", width: 1280, height: 800, want: false},
		{name: "feature-level not unknown feature fails closed", query: "not (unknown-feature: value)", width: 1280, height: 800, want: false},
		{name: "feature-level not invalid orientation fails closed", query: "not (orientation: diagonal)", width: 1280, height: 800, want: false},
		{name: "feature-level not unavailable viewport fails closed", query: "not (min-width: 1200px)", width: 0, height: 800, want: false},
		{name: "and feature conjunction", query: "screen and (min-width: 1200px) and (max-height: 900px)", width: 1280, height: 800, want: true},
		{name: "and feature conjunction fails", query: "screen and (min-width: 1200px) and (max-height: 700px)", width: 1280, height: 800, want: false},
		{name: "tab separated and", query: "screen\tand\t(min-width: 1200px)", width: 1280, height: 800, want: true},
		{name: "case insensitive media query", query: "SCREEN AND (MIN-WIDTH: 1200PX)", width: 1280, height: 800, want: true},
		{name: "leading media comment", query: "/* leading */ screen", width: 1280, height: 800, want: true},
		{name: "trailing media comment", query: "screen /* trailing */", width: 1280, height: 800, want: true},
		{name: "comments separate media tokens", query: "screen /* between */ and /* before feature */ (min-width: 1200px)", width: 1280, height: 800, want: true},
		{name: "comment inside feature value", query: "screen and (min-width: /* threshold */ 1200px)", width: 1280, height: 800, want: true},
		{name: "comment cannot join media type and operator", query: "screen/**/and (min-width: 1200px)", width: 1280, height: 800, want: false},
		{name: "unterminated media comment fails closed", query: "screen /* unterminated", width: 1280, height: 800, want: false},
		{name: "only modifier with conjunction", query: "only screen and (min-width: 1200px)", width: 1280, height: 800, want: true},
		{name: "empty alternative ignored", query: ", print, screen,", width: 1280, height: 800, want: true},
		{name: "dangling and feature fails closed", query: "screen and", width: 1280, height: 800, want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := stylesheetMediaAppliesForViewport(tt.query, tt.width, tt.height); got != tt.want {
				t.Errorf("stylesheetMediaAppliesForViewport(%q, %d, %d) = %t, want %t", tt.query, tt.width, tt.height, got, tt.want)
			}
		})
	}
}

func TestSplitCSSMediaAndParenthesisBoundaries(t *testing.T) {
	tests := []struct { name, input string; want []string }{
		{name: "and inside feature parentheses is preserved", input: "screen and (custom: a and b) and (min-width: 600px)", want: []string{"screen", "(custom: a and b)", "(min-width: 600px)"}},
		{name: "and inside nested parentheses is preserved", input: "screen and ((custom: a and b)) and (min-width: 600px)", want: []string{"screen", "((custom: a and b))", "(min-width: 600px)"}},
		{name: "and substring is not an operator", input: "screen and (brand: android) and (min-width: 600px)", want: []string{"screen", "(brand: android)", "(min-width: 600px)"}},
		{name: "all supported whitespace forms", input: "screen\nand\t(min-width: 600px)\fand\r(max-width: 1200px)", want: []string{"screen", "(min-width: 600px)", "(max-width: 1200px)"}},
		{name: "unclosed parenthesis shields following and", input: "screen and ((custom: a and b) and (min-width: 600px)", want: []string{"screen", "((custom: a and b) and (min-width: 600px)"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := splitCSSMediaAnd(tt.input)
			if len(got) != len(tt.want) {
				t.Fatalf("splitCSSMediaAnd(%q) = %#v, want %#v", tt.input, got, tt.want)
			}
			for i := range got {
				if got[i] != tt.want[i] {
					t.Fatalf("splitCSSMediaAnd(%q) = %#v, want %#v", tt.input, got, tt.want)
				}
			}
		})
	}
}

func TestCSSViewportMediaMalformedParenthesisBoundaries(t *testing.T) {
	tests := []struct { name, query string; want bool }{
		{name: "unclosed feature parenthesis", query: "screen and (min-width: 600px", want: false},
		{name: "extra closing feature parenthesis", query: "screen and (min-width: 600px))", want: false},
		{name: "nested feature wrapper is unsupported", query: "screen and ((min-width: 600px))", want: false},
		{name: "unmatched opening wrapper", query: "screen and ((min-width: 600px)", want: false},
		{name: "unmatched closing before feature", query: "screen) and (min-width: 600px)", want: false},
		{name: "valid sibling after balanced feature", query: "screen and (custom: a and b) and (min-width: 600px)", want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := stylesheetMediaAppliesForViewport(tt.query, 1280, 800); got != tt.want {
				t.Errorf("stylesheetMediaAppliesForViewport(%q) = %t, want %t", tt.query, got, tt.want)
			}
		})
	}
}

func TestCSSViewportRangeComparisonOperatorBoundaries(t *testing.T) {
	tests := []struct { name, query string; width, height int; want bool }{
		{name: "greater than", query: "(width > 600px)", width: 601, height: 800, want: true},
		{name: "greater than excludes equality", query: "(width > 600px)", width: 600, height: 800, want: false},
		{name: "greater than or equal includes equality", query: "(width >= 600px)", width: 600, height: 800, want: true},
		{name: "less than", query: "(width < 600px)", width: 599, height: 800, want: true},
		{name: "less than excludes equality", query: "(width < 600px)", width: 600, height: 800, want: false},
		{name: "less than or equal includes equality", query: "(width <= 600px)", width: 600, height: 800, want: true},
		{name: "equality", query: "(width = 600px)", width: 600, height: 800, want: true},
		{name: "equality rejects adjacent value", query: "(width = 600px)", width: 601, height: 800, want: false},
		{name: "reversed greater than", query: "(600px < width)", width: 601, height: 800, want: true},
		{name: "reversed greater than or equal", query: "(600px <= width)", width: 600, height: 800, want: true},
		{name: "reversed less than", query: "(600px > width)", width: 599, height: 800, want: true},
		{name: "reversed less than or equal", query: "(600px >= width)", width: 600, height: 800, want: true},
		{name: "reversed equality", query: "(600px = width)", width: 600, height: 800, want: true},
		{name: "chained open interval", query: "(600px < width < 1200px)", width: 900, height: 800, want: true},
		{name: "chained lower boundary is strict", query: "(600px < width < 1200px)", width: 600, height: 800, want: false},
		{name: "chained upper boundary is strict", query: "(600px < width < 1200px)", width: 1200, height: 800, want: false},
		{name: "chained reversed interval", query: "(1200px > width > 600px)", width: 900, height: 800, want: true},
		{name: "chained inclusive interval", query: "(600px <= width <= 1200px)", width: 600, height: 800, want: true},
		{name: "chained mixed inclusive interval", query: "(600px < width <= 1200px)", width: 1200, height: 800, want: true},
		{name: "height comparison", query: "(height >= 800px)", width: 600, height: 800, want: true},
		{name: "unsupported not-equal operator", query: "(width != 600px)", width: 601, height: 800, want: false},
		{name: "unsupported double-equal operator", query: "(width == 600px)", width: 600, height: 800, want: false},
		{name: "unsupported chained equality", query: "(600px = width = 1200px)", width: 900, height: 800, want: false},
		{name: "non-finite lower bound", query: "(NaNpx < width < 1200px)", width: 900, height: 800, want: false},
		{name: "zero viewport dimension fails closed", query: "(width >= 0px)", width: 0, height: 800, want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			query := "screen and " + tt.query
			if got := stylesheetMediaAppliesForViewport(query, tt.width, tt.height); got != tt.want {
				t.Errorf("stylesheetMediaAppliesForViewport(%q, %d, %d) = %t, want %t", query, tt.width, tt.height, got, tt.want)
			}
		})
	}
}

func TestCSSViewportLengthNumberTokenGrammar(t *testing.T) {
	tests := []struct { name, raw string; want float64; valid bool }{
		{name: "integer", raw: "12px", want: 12, valid: true},
		{name: "leading decimal point", raw: ".5px", want: .5, valid: true},
		{name: "trailing decimal point", raw: "1.px", want: 1, valid: true},
		{name: "explicit positive sign", raw: "+2px", want: 2, valid: true},
		{name: "negative zero", raw: "-0px", want: 0, valid: true},
		{name: "scientific notation", raw: "1e2px", want: 100, valid: true},
		{name: "signed exponent", raw: "1.25e+2px", want: 125, valid: true},
		{name: "negative exponent", raw: "5e-1px", want: .5, valid: true},
		{name: "outer whitespace", raw: "  12.5PX  ", want: 12.5, valid: true},
		{name: "unit case insensitive", raw: "2.54CM", want: 96, valid: true},
		{name: "zero length", raw: "0px", want: 0, valid: true},
		{name: "zero with underflowing exponent", raw: "0e-999px", want: 0, valid: true},
		{name: "space between number and unit", raw: "1 px", valid: false},
		{name: "tab between number and unit", raw: "1\tpx", valid: false},
		{name: "space inside number", raw: "1 .5px", valid: false},
		{name: "missing integer and fraction", raw: ".px", valid: false},
		{name: "missing exponent digits", raw: "1e px", valid: false},
		{name: "missing exponent sign digits", raw: "1e+px", valid: false},
		{name: "hexadecimal float rejected", raw: "0x1p2px", valid: false},
		{name: "unitless number rejected", raw: "12", valid: false},
		{name: "unknown unit rejected", raw: "12pixels", valid: false},
		{name: "duplicate unit rejected", raw: "12pxpx", valid: false},
		{name: "negative length rejected", raw: "-1px", valid: false},
		{name: "NaN rejected", raw: "NaNpx", valid: false},
		{name: "infinity rejected", raw: "Infpx", valid: false},
		{name: "overflow rejected", raw: "1e999px", valid: false},
		{name: "underflow rejected", raw: "1e-999px", valid: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, valid := cssViewportLength(tt.raw)
			if valid != tt.valid {
				t.Fatalf("cssViewportLength(%q) valid = %t, want %t (value %v)", tt.raw, valid, tt.valid, got)
			}
			if valid && math.Abs(got-tt.want) > 1e-9 {
				t.Errorf("cssViewportLength(%q) = %.12g, want %.12g", tt.raw, got, tt.want)
			}
		})
	}
}

func TestCSSViewportLengthConversionPrecisionAndOverflow(t *testing.T) {
	tests := []struct { name, raw string; want float64; valid bool }{
		{name: "inch fractional conversion", raw: "0.1in", want: 9.6, valid: true},
		{name: "centimeter fractional conversion", raw: "1.27cm", want: 48, valid: true},
		{name: "millimeter fractional conversion", raw: "12.7mm", want: 48, valid: true},
		{name: "quarter millimeter conversion", raw: "50.8q", want: 48, valid: true},
		{name: "point fractional conversion", raw: "36pt", want: 48, valid: true},
		{name: "pica fractional conversion", raw: "3pc", want: 48, valid: true},
		{name: "em conversion", raw: "3em", want: 48, valid: true},
		{name: "rem conversion", raw: "3rem", want: 48, valid: true},
		{name: "large finite pixel value", raw: "1e308px", want: 1e308, valid: true},
		{name: "large finite input overflows inch conversion", raw: "1e308in", valid: false},
		{name: "large finite input overflows centimeter conversion", raw: "1e308cm", valid: false},
		{name: "large finite input overflows rem conversion", raw: "1e308rem", valid: false},
		{name: "small representable pixel value", raw: "1e-300px", want: 1e-300, valid: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, valid := cssViewportLength(tt.raw)
			if valid != tt.valid {
				t.Fatalf("cssViewportLength(%q) valid = %t, want %t (value %v)", tt.raw, valid, tt.valid, got)
			}
			if valid {
				tolerance := math.Max(math.Abs(tt.want)*1e-12, 1e-310)
				if math.Abs(got-tt.want) > tolerance {
					t.Errorf("cssViewportLength(%q) = %.17g, want %.17g (tolerance %.3g)", tt.raw, got, tt.want, tolerance)
				}
			}
		})
	}
}


// TestPageWaitForSelectorFindsExistingElement verifies immediate selector resolution.
func TestPageWaitForSelectorFindsExistingElement(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`<html><body><button id="ready">go</button></body></html>`))
	}))
	defer server.Close()
	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }
	if err := page.Navigate(context.Background(), server.URL); err != nil { t.Fatal(err) }
	element, err := page.WaitForSelector(context.Background(), "#ready")
	if err != nil { t.Fatal(err) }
	if got := element.TagName(); got != "button" { t.Fatalf("TagName() = %q, want button", got) }
}

// TestPageWaitForSelectorHonorsContextAndValidatesArguments covers cancellation
// while waiting, nil contexts, and empty selectors.
func TestPageWaitForSelectorHonorsContextAndValidatesArguments(t *testing.T) {
	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	if _, err := page.WaitForSelector(ctx, "#missing"); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("WaitForSelector missing selector error = %v, want deadline exceeded", err)
	}
	if _, err := page.WaitForSelector(nil, "#missing"); err == nil {
		t.Fatal("WaitForSelector accepted nil context")
	}
	if _, err := page.WaitForSelector(context.Background(), " "); err == nil {
		t.Fatal("WaitForSelector accepted an empty selector")
	}
}

// TestPageClickDispatchesSyntheticBubblingEvent verifies click listeners and
// documents that the API dispatches an event rather than native pointer input.
func TestPageClickDispatchesSyntheticBubblingEvent(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`<html><body><div id="parent"><button id="target">go</button></div><output id="result">0</output>
<script>
document.querySelector("#parent").addEventListener("click", function(event) {
  if (event.target.id === "target") document.querySelector("#result").textContent = "clicked";
});
</script></body></html>`))
	}))
	defer server.Close()
	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }
	if err := page.Navigate(context.Background(), server.URL); err != nil { t.Fatal(err) }
	if err := page.Click(context.Background(), "#target"); err != nil { t.Fatal(err) }
	if got := page.Document().QuerySelector("#result").TextContent(); got != "clicked" {
		t.Fatalf("click listener result = %q, want clicked", got)
	}
	if err := page.Click(context.Background(), "#missing"); err == nil {
		t.Fatal("Click accepted a selector that matches no element")
	}
	if err := page.Click(nil, "#target"); err == nil {
		t.Fatal("Click accepted nil context")
	}
}


func TestPageFillDispatchesInputAndChangeEvents(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`<html><body>
<input id="field" value="before"><textarea id="memo">before</textarea>
<output id="events"></output>
<script>
const field = document.querySelector("#field");
const memo = document.querySelector("#memo");
const events = document.querySelector("#events");
field.addEventListener("input", () => { events.textContent += "input:" + field.value + ";"; });
field.addEventListener("change", () => { events.textContent += "change:" + field.value + ";"; });
memo.addEventListener("input", () => { events.textContent += "memo:" + memo.value + ";"; });
</script></body></html>`))
	}))
	defer server.Close()
	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }
	if err := page.Navigate(context.Background(), server.URL); err != nil { t.Fatal(err) }
	if err := page.Fill(context.Background(), "#field", "hello & goodbye"); err != nil { t.Fatal(err) }
	if err := page.Fill(context.Background(), "#memo", "multi-line\nvalue"); err != nil { t.Fatal(err) }
	value, err := page.Eval(context.Background(), `document.querySelector("#field").value`)
	if err != nil { t.Fatal(err) }
	if got := fmt.Sprint(value); got != "hello & goodbye" { t.Fatalf("input value = %q", got) }
	value, err = page.Eval(context.Background(), `document.querySelector("#memo").value`)
	if err != nil { t.Fatal(err) }
	if got := fmt.Sprint(value); got != "multi-line\nvalue" { t.Fatalf("textarea value = %q", got) }
	if got := page.Document().GetElementByID("events").TextContent(); got != "input:hello & goodbye;change:hello & goodbye;memo:multi-line\nvalue;" {
		t.Fatalf("input/change event log = %q", got)
	}
	if err := page.Fill(context.Background(), "#missing", "x"); err == nil { t.Fatal("Fill accepted missing selector") }
	if err := page.Fill(context.Background(), "#field", "x"); err != nil { t.Fatalf("Fill text input: %v", err) }
}

func TestPageFillRejectsUnsupportedControlTypes(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`<html><body><input id="check" type="checkbox"></body></html>`))
	}))
	defer server.Close()
	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }
	if err := page.Navigate(context.Background(), server.URL); err != nil { t.Fatal(err) }
	if err := page.Fill(context.Background(), "#check", "true"); err == nil {
		t.Fatal("Fill accepted checkbox input")
	}
	if err := page.Fill(nil, "#check", "true"); err == nil {
		t.Fatal("Fill accepted nil context")
	}
}


func TestPageJavaScriptWebStoragePropertyDescriptors(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("<html><body>storage</body></html>"))
	}))
	defer server.Close()
	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }
	if err := page.Navigate(context.Background(), server.URL); err != nil { t.Fatal(err) }

	checks := []struct{ source, want string }{
		{"Object.keys(localStorage).length", "0"},
		{"Object.keys(sessionStorage).length", "0"},
		{"Object.getOwnPropertyDescriptor(Storage.prototype, 'getItem').enumerable", "false"},
		{"Object.getOwnPropertyDescriptor(Storage.prototype, 'setItem').writable", "true"},
		{"Object.getOwnPropertyDescriptor(Storage.prototype, 'length').enumerable", "false"},
		{"Object.getOwnPropertyDescriptor(Storage.prototype, 'length').configurable", "true"},
		{"Object.prototype.hasOwnProperty.call(localStorage, 'getItem')", "false"},
		{"Object.getPrototypeOf(localStorage) === Storage.prototype", "true"},
		{"Object.getPrototypeOf(sessionStorage) === Storage.prototype", "true"},
		{"localStorage instanceof Storage", "true"},
		{"sessionStorage instanceof Storage", "true"},
		{"Object.getPrototypeOf(localStorage) === Object.getPrototypeOf(sessionStorage)", "true"},
		{"Object.keys(Storage.prototype).length", "0"},
	}
	for _, check := range checks {
		value, evalErr := page.Eval(context.Background(), check.source)
		if evalErr != nil { t.Fatalf("Eval(%q): %v", check.source, evalErr) }
		if got := fmt.Sprint(value); got != check.want {
			t.Errorf("Eval(%q) = %q, want %q", check.source, got, check.want)
		}
	}
}

func TestPageJavaScriptStorageConstructorIsIllegal(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("<html><body>storage</body></html>"))
	}))
	defer server.Close()
	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }
	if err := page.Navigate(context.Background(), server.URL); err != nil { t.Fatal(err) }
	if _, err := page.Eval(context.Background(), "new Storage()"); err == nil || !strings.Contains(err.Error(), "Illegal constructor") {
		t.Fatalf("new Storage() error = %v, want Illegal constructor", err)
	}
}

func TestPageJavaScriptWebStorageLengthGetterReceiverCheck(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("<html><body>storage</body></html>"))
	}))
	defer server.Close()
	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }
	if err := page.Navigate(context.Background(), server.URL); err != nil { t.Fatal(err) }

	for _, source := range []string{
		`Object.getOwnPropertyDescriptor(Storage.prototype, 'length').get.call({})`,
		`Object.getOwnPropertyDescriptor(Storage.prototype, 'length').get.call(null)`,
	} {
		if _, evalErr := page.Eval(context.Background(), source); evalErr == nil {
			t.Errorf("Eval(%q) succeeded; want incompatible Storage receiver error", source)
		}
	}
	if value, evalErr := page.Eval(context.Background(), `localStorage.setItem('x', 'y'); localStorage.length`); evalErr != nil {
		t.Fatalf("valid Storage length getter: %v", evalErr)
	} else if got := fmt.Sprint(value); got != "1" {
		t.Fatalf("Storage length getter = %q, want 1", got)
	}
}

func TestPageJavaScriptWebStorageMethodReceiverChecks(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("<html><body>storage</body></html>"))
	}))
	defer server.Close()
	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }
	if err := page.Navigate(context.Background(), server.URL); err != nil { t.Fatal(err) }

	checks := []string{
		"localStorage.getItem.call({}, 'x')",
		"localStorage.setItem.call({}, 'x', 'y')",
		"localStorage.removeItem.call({}, 'x')",
		"localStorage.clear.call({})",
		"localStorage.key.call({}, 0)",
		"(function(){ var f = localStorage.getItem; return f('x') })()",
	}
	for _, source := range checks {
		if _, evalErr := page.Eval(context.Background(), source); evalErr == nil {
			t.Errorf("Eval(%q) succeeded; want incompatible Storage receiver error", source)
		}
	}
	if value, evalErr := page.Eval(context.Background(), "localStorage.setItem('valid', 'yes'); localStorage.getItem('valid')"); evalErr != nil {
		t.Fatalf("valid Storage receiver: %v", evalErr)
	} else if got := fmt.Sprint(value); got != "yes" {
		t.Fatalf("valid Storage receiver returned %q, want yes", got)
	}
}

func TestPageJavaScriptWebStorageBindings(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("<html><body>storage</body></html>"))
	}))
	defer server.Close()
	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }
	if err := page.Navigate(context.Background(), server.URL); err != nil { t.Fatal(err) }

	checks := []struct{ source, want string }{
		{"localStorage.setItem('alpha', 'one'); localStorage.setItem('beta', 'two'); localStorage.length", "2"},
		{"localStorage.key(1)", "beta"},
		{"localStorage.getItem('alpha')", "one"},
		{"sessionStorage.setItem('tab', 'first'); sessionStorage.getItem('tab')", "first"},
		{"sessionStorage.length", "1"},
	}
	for _, check := range checks {
		value, evalErr := page.Eval(context.Background(), check.source)
		if evalErr != nil { t.Fatalf("Eval(%q): %v", check.source, evalErr) }
		if got := fmt.Sprint(value); got != check.want { t.Errorf("Eval(%q) = %q, want %q", check.source, got, check.want) }
	}
	local, err := page.browserContext.LocalStorage(server.URL)
	if err != nil { t.Fatal(err) }
	if got, ok := local.GetItem("beta"); !ok || got != "two" { t.Fatalf("Go LocalStorage beta = %q, %v; want two, true", got, ok) }
	if got, ok := page.SessionStorage().GetItem("tab"); !ok || got != "first" { t.Fatalf("Go SessionStorage tab = %q, %v; want first, true", got, ok) }

	if _, err := page.Eval(context.Background(), "localStorage.removeItem('alpha'); localStorage.getItem('alpha')"); err != nil { t.Fatal(err) }
	if _, ok := local.GetItem("alpha"); ok { t.Fatal("JavaScript removeItem did not update Go LocalStorage") }
	if _, err := page.Eval(context.Background(), "sessionStorage.clear(); sessionStorage.length"); err != nil { t.Fatal(err) }
	if page.SessionStorage().Length() != 0 { t.Fatal("JavaScript clear did not update Go SessionStorage") }
}


func TestPageJavaScriptWebStorageNamedAndIndexedProperties(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("<html><body>storage</body></html>"))
	}))
	defer server.Close()
	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }
	if err := page.Navigate(context.Background(), server.URL); err != nil { t.Fatal(err) }

	checks := []struct{ source, want string }{
		{`localStorage.alpha = 'one'; localStorage.alpha`, "one"},
		{`localStorage['0'] = 'zero'; localStorage[0]`, "zero"},
		{`localStorage.getItem('alpha')`, "one"},
		{`localStorage.getItem('0')`, "zero"},
		{`(() => { localStorage['01'] = 'leading-zero'; localStorage['-0'] = 'minus-zero'; localStorage['4294967295'] = 'large-index'; return [localStorage['01'], localStorage['-0'], localStorage['4294967295'], localStorage.getItem('01'), localStorage.getItem('-0'), localStorage.getItem('4294967295')].join(':'); })()`, "leading-zero:minus-zero:large-index:leading-zero:minus-zero:large-index"},
		{`(() => { localStorage[2] = 'numeric-index'; return [localStorage['2'], localStorage.getItem('2'), Reflect.has(localStorage, 2), Reflect.ownKeys(localStorage).includes('2')].join(':'); })()`, "numeric-index:numeric-index:true:true"},
		{`(() => { const ok = Reflect.defineProperty(localStorage, '3', { value: 'defined-index', writable: true, enumerable: true, configurable: true }); return [ok, localStorage[3], Reflect.deleteProperty(localStorage, 3), Reflect.has(localStorage, '3')].join(':'); })()`, "true:defined-index:true:false"},
		{`localStorage.length`, "6"},
		{`localStorage.key(0)`, "alpha"},
		{`localStorage.key(1)`, "0"},
		{`'alpha' in localStorage`, "true"},
		{`Object.keys(localStorage).length`, "6"},
		{`Object.getOwnPropertyDescriptor(localStorage, 'alpha').enumerable`, "true"},
		{`typeof localStorage.setItem`, "function"},
		{`(() => { localStorage.setItem('getItem', 'backing-value'); const d = Object.getOwnPropertyDescriptor(localStorage, 'getItem'); return [typeof localStorage.getItem, 'getItem' in localStorage, d === undefined, Reflect.ownKeys(localStorage).includes('getItem'), Object.keys(localStorage).includes('getItem'), localStorage.getItem('getItem')].join(':'); })()`, "function:true:true:false:false:backing-value"},
		{`(() => { localStorage.getItem = 'shadow-value'; const own = Object.prototype.hasOwnProperty.call(localStorage, 'getItem'); const value = localStorage.getItem; delete localStorage.getItem; return [own, value, typeof localStorage.getItem].join(':'); })()`, "true:shadow-value:function"},
		{`(() => { Object.defineProperty(localStorage, 'setItem', { value: 'defined-shadow', configurable: true }); const own = Object.prototype.hasOwnProperty.call(localStorage, 'setItem'); const value = localStorage.setItem; delete localStorage.setItem; return [own, value, typeof localStorage.setItem].join(':'); })()`, "true:defined-shadow:function"},
		{`(() => { Object.defineProperty(localStorage, 'locked', { value: 'fixed', configurable: false }); return 'defined'; })()`, "defined"},
		{`(() => { const d = Object.getOwnPropertyDescriptor(localStorage, 'locked'); return [d.value, d.writable, d.enumerable, d.configurable].join(':'); })()`, "fixed:false:false:false"},
		{`Reflect.ownKeys(localStorage).includes('locked')`, "true"},
		{`Reflect.deleteProperty(localStorage, 'locked')`, "false"},
		{`localStorage.locked = 'changed'; localStorage.locked`, "fixed"},
		{`localStorage.getItem('locked')`, "null"},
		{`(() => { localStorage.setItem('promote', 'before'); Object.defineProperty(localStorage, 'promote', { configurable: false }); const d = Object.getOwnPropertyDescriptor(localStorage, 'promote'); return [d.value, d.writable, d.enumerable, d.configurable].join(':'); })()`, "before:true:true:false"},
		{`localStorage.getItem('promote')`, "null"},
		{`(() => { Object.defineProperty(localStorage, 'mutableLocked', { value: 'before', writable: true, configurable: false }); localStorage.mutableLocked = 'after'; return Object.getOwnPropertyDescriptor(localStorage, 'mutableLocked').value; })()`, "after"},
		{`(() => { Object.defineProperty(localStorage, 'mutableLocked', { writable: false }); const d = Object.getOwnPropertyDescriptor(localStorage, 'mutableLocked'); return [d.value, d.writable, d.configurable].join(':'); })()`, "after:false:false"},
		{`(() => { try { Object.defineProperty(localStorage, 'mutableLocked', { value: 'invalid' }); return 'accepted'; } catch (error) { return error instanceof TypeError ? 'rejected' : error.name; } })()`, "rejected"},
		{`(() => { try { Object.defineProperty(localStorage, 'mutableLocked', { configurable: true }); return 'accepted'; } catch (error) { return error instanceof TypeError ? 'rejected' : error.name; } })()`, "rejected"},
		{`Reflect.ownKeys(localStorage).includes('promote') && !Reflect.deleteProperty(localStorage, 'promote')`, "true"},
		{`(() => { const key = Symbol('hidden'); Object.defineProperty(localStorage, key, { value: 'hidden', enumerable: false, configurable: true }); return Reflect.ownKeys(localStorage).includes(key); })()`, "true"},
		{`(() => { const key = Symbol('storage'); localStorage[key] = 'symbol'; return Reflect.ownKeys(localStorage).includes(key); })()`, "true"},
		{`(() => { const key = Symbol('locked-symbol'); Object.defineProperty(localStorage, key, { value: 'symbol-value', writable: false, enumerable: false, configurable: false }); const d = Object.getOwnPropertyDescriptor(localStorage, key); return [Reflect.ownKeys(localStorage).includes(key), Object.getOwnPropertySymbols(localStorage).includes(key), d.value, d.writable, d.enumerable, d.configurable].join(':'); })()`, "true:true:symbol-value:false:false:false"},
		{`(() => { const key = Object.getOwnPropertySymbols(localStorage).find(s => s.description === 'locked-symbol'); return [Reflect.set(localStorage, key, 'changed'), Reflect.deleteProperty(localStorage, key), localStorage[key]].join(':'); })()`, "false:false:symbol-value"},
		{`(() => { localStorage.clear(); Object.defineProperty(localStorage, 'explicitUndefined', { value: undefined, writable: true, enumerable: true, configurable: true }); const d = Object.getOwnPropertyDescriptor(localStorage, 'explicitUndefined'); return [typeof localStorage.explicitUndefined, typeof d.value, d.value, d.writable, d.enumerable, d.configurable, localStorage.getItem('explicitUndefined')].join(':'); })()`, "string:string:undefined:true:true:true:undefined"},
		{`(() => { const ok = Reflect.defineProperty(localStorage, 'accessorKey', { get() { return 'getter'; }, configurable: true }); return [ok, Object.prototype.hasOwnProperty.call(localStorage, 'accessorKey'), localStorage.getItem('accessorKey')].join(':'); })()`, "false:false:"},
		{`(() => { try { Object.defineProperty(localStorage, 'accessorKey', { get() { return 'getter'; }, configurable: true }); return 'accepted'; } catch (error) { return error instanceof TypeError ? 'rejected' : error.name; } })()`, "rejected"},
		{`(() => { Object.defineProperty(localStorage, 'toString', { value: 'shadow', configurable: true }); const own = Object.prototype.hasOwnProperty.call(localStorage, 'toString'); const value = localStorage.toString; delete localStorage.toString; return [own, value, typeof localStorage.toString].join(':'); })()`, "true:shadow:function"},
		{`(() => { localStorage.clear(); localStorage.setItem('alpha', 'A'); localStorage.beta = 'B'; localStorage.setItem('gamma', 'G'); localStorage.alpha = 'A2'; localStorage.removeItem('gamma'); localStorage.setItem('gamma', 'G2'); Object.defineProperty(localStorage, 'delta', { value: 'D', writable: true, enumerable: true, configurable: true }); Object.defineProperty(localStorage, 'beta', { value: 'B2' }); const order = [localStorage.key(0), localStorage.key(1), localStorage.key(2), localStorage.key(3)].join(','); const beta = Object.getOwnPropertyDescriptor(localStorage, 'beta'); localStorage.setItem('partial', 'P'); Object.defineProperty(localStorage, 'partial', { value: 'P2' }); const partial = Object.getOwnPropertyDescriptor(localStorage, 'partial'); localStorage.setItem('readonly', 'R'); Object.defineProperty(localStorage, 'readonly', { writable: false }); const readonly = Object.getOwnPropertyDescriptor(localStorage, 'readonly'); const setReadonly = Reflect.set(localStorage, 'readonly', 'changed'); const readonlyBacking = localStorage.getItem('readonly'); localStorage.setItem('hidden', 'H'); Object.defineProperty(localStorage, 'hidden', { enumerable: false }); const hidden = Object.getOwnPropertyDescriptor(localStorage, 'hidden'); Object.defineProperty(localStorage, 'newConfig', { value: 'N', configurable: true }); const fresh = Object.getOwnPropertyDescriptor(localStorage, 'newConfig'); const result = [order, localStorage.getItem('alpha'), beta.value, beta.writable, beta.enumerable, beta.configurable, partial.value, partial.writable, partial.enumerable, partial.configurable, readonly.value, readonly.writable, readonly.enumerable, readonly.configurable, setReadonly, readonlyBacking === null, hidden.value, hidden.writable, hidden.enumerable, hidden.configurable, fresh.value, fresh.writable, fresh.enumerable, fresh.configurable].join(':'); localStorage.clear(); localStorage.setItem('alpha', 'one'); localStorage.setItem('0', 'zero'); return result; })()`, "alpha,beta,gamma,delta:A2:B2:true:true:true:P2:true:true:true:R:false:true:true:false:true:H:true:false:true:N:false:false:true"},
		{`(() => { localStorage.clear(); localStorage.setItem('deleteProbe', 'remove'); localStorage.setItem('keepProbe', 'keep'); delete localStorage.deleteProbe; return [localStorage.length, localStorage.getItem('deleteProbe') === null, localStorage.getItem('keepProbe')].join(':'); })()`, "1:true:keep"},
		{`(() => { localStorage.setItem('freezeA', 'one'); localStorage.setItem('freezeB', 'two'); const count = Reflect.ownKeys(localStorage).length; Object.preventExtensions(localStorage); return [Object.isExtensible(localStorage), localStorage.freezeA, localStorage.freezeB, Reflect.ownKeys(localStorage).includes('freezeA'), Reflect.ownKeys(localStorage).length === count, localStorage.getItem('freezeA') === null].join(':'); })()`, "false:one:two:true:true:false"},
		{`Reflect.set(localStorage, 'lateKey', 'late')`, "false"},
		{`Reflect.defineProperty(localStorage, 'lateKey', { value: 'late' })`, "false"},
		{`(() => { const d = Object.getOwnPropertyDescriptor(localStorage, 'freezeA'); return [d.value, d.writable, d.enumerable, d.configurable].join(':'); })()`, "one:true:true:true"},
		{`(() => { localStorage.setItem('freezeA', 'updated'); const d = Object.getOwnPropertyDescriptor(localStorage, 'freezeA'); return [localStorage.freezeA, localStorage.getItem('freezeA'), d.value, Reflect.ownKeys(localStorage).includes('freezeA')].join(':'); })()`, "updated:updated:updated:true"},
		{`(() => { localStorage.removeItem('freezeB'); return [typeof localStorage.freezeB, localStorage.getItem('freezeB') === null, Reflect.ownKeys(localStorage).includes('freezeB'), Object.getOwnPropertyDescriptor(localStorage, 'freezeB') === undefined].join(':'); })()`, "undefined:true:false:true"},
		{`(() => { localStorage.setItem('postFreeze', 'value'); return [localStorage.postFreeze, localStorage.getItem('postFreeze'), Reflect.ownKeys(localStorage).includes('postFreeze'), Object.getOwnPropertyDescriptor(localStorage, 'postFreeze') === undefined].join(':'); })()`, "value:value:false:true"},
		{`(() => { Object.defineProperty(localStorage, 'freezeA', { writable: false }); const d = Object.getOwnPropertyDescriptor(localStorage, 'freezeA'); return [d.value, d.writable, d.enumerable, d.configurable].join(':'); })()`, "updated:false:true:true"},
		{`Reflect.deleteProperty(localStorage, 'freezeA') && !Reflect.ownKeys(localStorage).includes('freezeA')`, "true"},
		{`(() => { localStorage.clear(); return [localStorage.length, Reflect.ownKeys(localStorage).includes('freezeA'), Reflect.ownKeys(localStorage).includes('postFreeze'), localStorage.getItem('postFreeze') === null].join(':'); })()`, "0:false:false:true"},


	}
	local, err := page.browserContext.LocalStorage(server.URL)
	if err != nil { t.Fatal(err) }
	for _, check := range checks {
		value, evalErr := page.Eval(context.Background(), check.source)
		if evalErr != nil { t.Fatalf("Eval(%q): %v", check.source, evalErr) }
		if check.want == "null" {
			if value != nil { t.Errorf("Eval(%q) = %#v, want nil (JavaScript null)", check.source, value) }
		} else if got := fmt.Sprint(value); got != check.want {
			t.Errorf("Eval(%q) = %q, want %q", check.source, got, check.want)
		}
		// Check the shared Go storage immediately after the first JavaScript
		// writes, before later cases deliberately clear and replace its keys.
		if check.source == `localStorage.getItem('0')` {
			if got, ok := local.GetItem("alpha"); !ok || got != "one" { t.Fatalf("Go LocalStorage alpha after JavaScript writes = %q, %v; want one, true", got, ok) }
			if got, ok := local.GetItem("0"); !ok || got != "zero" { t.Fatalf("Go LocalStorage index 0 after JavaScript writes = %q, %v; want zero, true", got, ok) }
		}
	}
	// An own property may shadow an inherited Storage method, but deleting
	// that own property must expose the prototype method again.
	value, err := page.Eval(context.Background(), `localStorage.setItem = 'shadow'; delete localStorage.setItem; typeof localStorage.setItem`)
	if err != nil { t.Fatalf("delete shadowed Storage method: %v", err) }
	if got := fmt.Sprint(value); got != "function" {
		t.Fatalf("Storage method after deleting shadow = %q, want function", got)
	}
}

func TestPageJavaScriptWebStorageContextAndPageIsolation(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("<html><body>storage</body></html>"))
	}))
	defer server.Close()
	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	contextA, err := browser.NewContext()
	if err != nil { t.Fatal(err) }
	defer contextA.Close()
	contextB, err := browser.NewContext()
	if err != nil { t.Fatal(err) }
	defer contextB.Close()
	pageA1, err := contextA.NewPage()
	if err != nil { t.Fatal(err) }
	pageA2, err := contextA.NewPage()
	if err != nil { t.Fatal(err) }
	pageB, err := contextB.NewPage()
	if err != nil { t.Fatal(err) }
	for _, page := range []*Page{pageA1, pageA2, pageB} {
		if err := page.Navigate(context.Background(), server.URL); err != nil { t.Fatal(err) }
	}
	if _, err := pageA1.Eval(context.Background(), "localStorage.setItem('shared', 'context-a'); sessionStorage.setItem('private', 'page-a1')"); err != nil { t.Fatal(err) }
	var value any
	for _, check := range []struct{ page *Page; source, want string }{
		{pageA2, "localStorage.getItem('shared')", "context-a"},
		{pageA2, "sessionStorage.getItem('private')", "null"},
		{pageB, "localStorage.getItem('shared')", "null"},
		{pageB, "sessionStorage.getItem('private')", "null"},
	} {
		value, err = check.page.Eval(context.Background(), check.source)
		if err != nil { t.Fatalf("Eval(%q): %v", check.source, err) }
		if check.want == "null" {
			if value != nil { t.Errorf("Eval(%q) = %#v, want nil (JavaScript null)", check.source, value) }
			continue
		}
		if got := fmt.Sprint(value); got != check.want { t.Errorf("Eval(%q) = %q, want %q", check.source, got, check.want) }
	}
	if _, err := pageA1.Eval(context.Background(), `localStorage.setItem('getItem', 'hidden-method-collision')`); err != nil { t.Fatal(err) }
	value, err = pageA1.Eval(context.Background(), `(() => { const deleted = delete localStorage.getItem; return [deleted, typeof localStorage.getItem, localStorage.getItem('getItem')].join(':'); })()`)
	if err != nil { t.Fatalf("delete inherited Storage method with colliding key: %v", err) }
	if got, want := fmt.Sprint(value), "true:function:hidden-method-collision"; got != want {
		t.Fatalf("deleting inherited Storage method affected hidden entry = %q, want %q", got, want)
	}
	if _, err := pageA1.Eval(context.Background(), `localStorage.removeItem('getItem')`); err != nil { t.Fatalf("clean up colliding Storage key: %v", err) }
	if _, err = pageA2.Eval(context.Background(), "localStorage.setItem('shared', 'updated'); localStorage.setItem('added', 'from-page-a2')"); err != nil { t.Fatal(err) }
	sharedValue, sharedErr := pageA1.Eval(context.Background(), "localStorage.getItem('shared')")
	if sharedErr != nil { t.Fatal(sharedErr) }
	if got := fmt.Sprint(sharedValue); got != "updated" { t.Fatalf("same-context localStorage update = %q, want updated", got) }

	// Each page owns a distinct JS Proxy, but same-origin pages share the
	// underlying Storage area. Verify named properties, own-key enumeration,
	// and descriptors observe mutations made through another page's proxy.
	value, err = pageA1.Eval(context.Background(), `(() => {
		const d = Object.getOwnPropertyDescriptor(localStorage, 'added');
		return [localStorage.shared, localStorage.added,
			Object.keys(localStorage).includes('added'), d && d.value,
			localStorage.length].join(':');
	})()`)
	if err != nil { t.Fatalf("read cross-page Storage properties: %v", err) }
	if got, want := fmt.Sprint(value), "updated:from-page-a2:true:from-page-a2:2"; got != want {
		t.Fatalf("cross-page Storage properties = %q, want %q", got, want)
	}

	if _, err := pageA2.Eval(context.Background(), "localStorage.removeItem('shared')"); err != nil { t.Fatal(err) }
	value, err = pageA1.Eval(context.Background(), `[typeof localStorage.shared, 'shared' in localStorage, Object.keys(localStorage).includes('shared'), localStorage.length].join(':')`)
	if err != nil { t.Fatalf("observe cross-page Storage removal: %v", err) }
	if got, want := fmt.Sprint(value), "undefined:false:false:1"; got != want {
		t.Fatalf("cross-page Storage removal = %q, want %q", got, want)
	}

	// preventExtensions materializes keys on this page's local Proxy target.
	// Reads and descriptors must consult the shared Storage area instead of
	// attempting to mutate JavaScript objects owned by another Runtime.
	if _, err := pageA1.Eval(context.Background(), `localStorage.setItem('frozenShared', 'before'); localStorage.setItem('frozenClear', 'clear-me'); localStorage.setItem('frozenDelete', 'delete-me'); Object.preventExtensions(localStorage)`); err != nil {
		t.Fatalf("prevent extensions on first page Storage: %v", err)
	}
	value, err = pageA1.Eval(context.Background(), `[localStorage.frozenShared, localStorage.frozenClear, localStorage.frozenDelete, localStorage.length].join(':')`)
	if err != nil { t.Fatalf("read Storage immediately after preventExtensions: %v", err) }
	if got, want := fmt.Sprint(value), "before:clear-me:delete-me:4"; got != want {
		t.Fatalf("materialized Storage values after preventExtensions = %q, want %q", got, want)
	}
	if _, err := pageA2.Eval(context.Background(), `localStorage.setItem('frozenShared', 'updated-by-page-a2')`); err != nil {
		t.Fatalf("update frozen Storage property from second page: %v", err)
	}
	value, err = pageA1.Eval(context.Background(), `(() => { const d = Object.getOwnPropertyDescriptor(localStorage, 'frozenShared'); return [localStorage.frozenShared, d.value, Object.isExtensible(localStorage), Reflect.ownKeys(localStorage).includes('frozenShared')].join(':'); })()`)
	if err != nil { t.Fatalf("read cross-page frozen Storage property: %v", err) }
	if got, want := fmt.Sprint(value), "updated-by-page-a2:updated-by-page-a2:false:true"; got != want {
		t.Fatalf("cross-page frozen Storage update = %q, want %q", got, want)
	}

	if _, err := pageA1.Eval(context.Background(), `localStorage.frozenShared = 'updated-directly-on-page-a1'`); err != nil {
		t.Fatalf("assign frozen Storage property directly: %v", err)
	}
	value, err = pageA2.Eval(context.Background(), `localStorage.getItem('frozenShared')`)
	if err != nil { t.Fatalf("read direct frozen Storage assignment from second page: %v", err) }
	if got, want := fmt.Sprint(value), "updated-directly-on-page-a1"; got != want {
		t.Fatalf("cross-page direct frozen Storage assignment = %q, want %q", got, want)
	}
	value, err = pageA1.Eval(context.Background(), `delete localStorage.frozenDelete`)
	if err != nil { t.Fatalf("delete frozen Storage named property: %v", err) }
	if got := fmt.Sprint(value); got != "true" { t.Fatalf("delete frozen Storage named property = %q, want true", got) }
	value, err = pageA2.Eval(context.Background(), `localStorage.getItem('frozenDelete')`)
	if err != nil { t.Fatalf("read deleted frozen Storage key from second page: %v", err) }
	if value != nil { t.Fatalf("deleted frozen Storage key = %#v, want nil (JavaScript null)", value) }
	if _, err := pageA2.Eval(context.Background(), `localStorage.removeItem('frozenShared')`); err != nil {
		t.Fatalf("remove frozen Storage property from second page: %v", err)
	}
	value, err = pageA1.Eval(context.Background(), `(() => { const d = Object.getOwnPropertyDescriptor(localStorage, 'frozenShared'); return [localStorage.frozenShared, d.value, Reflect.ownKeys(localStorage).includes('frozenShared')].join(':'); })()`)
	if err != nil { t.Fatalf("read removed frozen Storage property: %v", err) }
	if got, want := fmt.Sprint(value), "::true"; got != want {
		t.Fatalf("cross-page frozen Storage removal = %q, want %q", got, want)
	}
	if _, err := pageA2.Eval(context.Background(), `localStorage.clear()`); err != nil {
		t.Fatalf("clear frozen Storage from second page: %v", err)
	}
	value, err = pageA1.Eval(context.Background(), `[localStorage.frozenClear, Object.getOwnPropertyDescriptor(localStorage, 'frozenClear').value, localStorage.length].join(':')`)
	if err != nil { t.Fatalf("read cleared frozen Storage property: %v", err) }
	if got, want := fmt.Sprint(value), "::0"; got != want {
		t.Fatalf("cross-page frozen Storage clear = %q, want %q", got, want)
	}

	if _, err := pageA1.Eval(context.Background(), `Object.defineProperty(localStorage, 'frozenClear', { enumerable: false })`); err != nil {
		t.Fatalf("change descriptor of removed materialized Storage property: %v", err)
	}
	if _, err := pageA2.Eval(context.Background(), `localStorage.setItem('frozenClear', 'recreated-after-descriptor-change')`); err != nil {
		t.Fatalf("recreate removed Storage key from second page: %v", err)
	}
	value, err = pageA1.Eval(context.Background(), `(() => { const d = Object.getOwnPropertyDescriptor(localStorage, 'frozenClear'); return [localStorage.frozenClear, d.value, d.enumerable, localStorage.getItem('frozenClear')].join(':'); })()`)
	if err != nil { t.Fatalf("inspect detached Storage property after backing recreation: %v", err) }
	if got, want := fmt.Sprint(value), "::false:recreated-after-descriptor-change"; got != want {
		t.Fatalf("removed Storage property after descriptor change = %q, want %q", got, want)
	}

	if _, err := pageA1.Eval(context.Background(), `localStorage.sealSnapshot = 'before-seal'; Object.seal(localStorage)`); err != nil {
		t.Fatalf("seal first page Storage: %v", err)
	}
	if _, err := pageA2.Eval(context.Background(), `localStorage.setItem('sealSnapshot', 'updated-after-seal')`); err != nil {
		t.Fatalf("update sealed Storage entry through second page: %v", err)
	}
	value, err = pageA1.Eval(context.Background(), `[Object.isSealed(localStorage), localStorage.sealSnapshot, localStorage.getItem('sealSnapshot')].join(':')`)
	if err != nil { t.Fatalf("inspect sealed Storage property: %v", err) }
	if got, want := fmt.Sprint(value), "true:updated-after-seal:updated-after-seal"; got != want {
		t.Fatalf("sealed Storage shared value = %q, want %q", got, want)
	}

	if _, err := pageA2.Eval(context.Background(), `localStorage.setItem('freezeSnapshot', 'before-freeze'); Object.freeze(localStorage)`); err != nil {
		t.Fatalf("freeze second page Storage: %v", err)
	}
	value, err = pageA2.Eval(context.Background(), `[Object.isFrozen(localStorage), localStorage.freezeSnapshot, localStorage.getItem('freezeSnapshot')].join(':')`)
	if err != nil { t.Fatalf("inspect frozen Storage property: %v", err) }
	if got, want := fmt.Sprint(value), "true:before-freeze:before-freeze"; got != want {
		t.Fatalf("frozen Storage initial state = %q, want %q", got, want)
	}
	if _, err := pageA1.Eval(context.Background(), `localStorage.setItem('freezeSnapshot', 'updated-through-storage-api')`); err != nil {
		t.Fatalf("update frozen Storage entry through API from first page: %v", err)
	}
	value, err = pageA2.Eval(context.Background(), `[localStorage.freezeSnapshot, localStorage.getItem('freezeSnapshot'), localStorage.length].join(':')`)
	if err != nil { t.Fatalf("inspect frozen property after backing update: %v", err) }
	// The same-origin area still contains frozenClear and sealSnapshot from the preceding cases; updating freezeSnapshot replaces its value without deleting those keys.
	if got, want := fmt.Sprint(value), "before-freeze:updated-through-storage-api:3"; got != want {
		t.Fatalf("frozen Storage property/backing state = %q, want %q", got, want)
	}

}


func TestPageJavaScriptWebStorageSurvivesNavigationWithOriginIsolation(t *testing.T) {
	newServer := func() *httptest.Server {
		return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			_, _ = w.Write([]byte("<html><body>storage</body></html>"))
		}))
	}
	originA, originB := newServer(), newServer()
	defer originA.Close()
	defer originB.Close()
	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }
	if err := page.Navigate(context.Background(), originA.URL); err != nil { t.Fatal(err) }
	if _, err := page.Eval(context.Background(), "localStorage.setItem('origin', 'a'); sessionStorage.setItem('tab', 'kept')"); err != nil { t.Fatal(err) }
	if err := page.Navigate(context.Background(), originB.URL); err != nil { t.Fatal(err) }
	for _, check := range []struct{ source, want string }{
		{"localStorage.getItem('origin')", "null"},
		{"sessionStorage.getItem('tab')", "kept"},
	} {
		value, err := page.Eval(context.Background(), check.source)
		if err != nil { t.Fatalf("Eval(%q) at second origin: %v", check.source, err) }
		if check.want == "null" {
			if value != nil { t.Errorf("Eval(%q) at second origin = %#v, want nil (JavaScript null)", check.source, value) }
			continue
		}
		if got := fmt.Sprint(value); got != check.want { t.Errorf("Eval(%q) at second origin = %q, want %q", check.source, got, check.want) }
	}
	if _, err := page.Eval(context.Background(), "localStorage.setItem('origin', 'b')"); err != nil { t.Fatal(err) }
	if err := page.Navigate(context.Background(), originA.URL); err != nil { t.Fatal(err) }
	value, err := page.Eval(context.Background(), "localStorage.getItem('origin') + ':' + sessionStorage.getItem('tab')")
	if err != nil { t.Fatal(err) }
	if got := fmt.Sprint(value); got != "a:kept" { t.Fatalf("return navigation storage = %q, want a:kept", got) }
}


func TestPageChildFramesOwnInitialAboutBlankDocumentsAndDetachLifecycle(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`<html><body><iframe id="child"></iframe></body></html>`))
	}))
	defer server.Close()

	browser, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil {
		t.Fatal(err)
	}
	if err := page.Navigate(context.Background(), server.URL); err != nil {
		t.Fatalf("navigate: %v", err)
	}

	main := page.MainFrame()
	children := main.Children()
	if len(children) != 1 {
		t.Fatalf("child frame count = %d, want 1", len(children))
	}
	child := children[0]
	childDocument := child.Document()
	if childDocument == nil {
		t.Fatal("child frame has no initial Document")
	}
	if got := child.URL(); got != "about:blank" {
		t.Fatalf("initial child URL = %q, want about:blank", got)
	}
	if child.IsDetached() {
		t.Fatal("newly attached child frame is detached")
	}
	if childDocument == page.Document() {
		t.Fatal("child frame shares the main document")
	}

	if err := page.Document().QuerySelector("body").RemoveChild(child.Element()); err != nil {
		t.Fatalf("remove iframe: %v", err)
	}
	if !child.IsDetached() {
		t.Fatal("removed child frame is not marked detached")
	}
	if child.Element() == nil {
		t.Fatal("detached child frame lost its owning iframe element")
	}
	if child.Document() != childDocument {
		t.Fatal("detaching a frame unexpectedly replaced its last Document")
	}

	body := page.Document().QuerySelector("body")
	if err := body.AppendChild(child.Element()); err != nil {
		t.Fatalf("reinsert iframe: %v", err)
	}
	children = main.Children()
	if len(children) != 1 || children[0] == child {
		t.Fatal("reinsertion did not create a fresh child frame")
	}
	reinserted := children[0]
	if reinserted.IsDetached() || reinserted.Document() == nil {
		t.Fatal("reinserted frame has invalid lifecycle or no initial Document")
	}
	if reinserted.Document() == childDocument {
		t.Fatal("reinserted frame reused the detached frame's Document")
	}

	if err := page.Close(); err != nil {
		t.Fatalf("close page: %v", err)
	}
	if !reinserted.IsDetached() {
		t.Fatal("Page.Close did not detach the child frame")
	}
}


func TestChildFrameNavigateCommitsIndependentDocumentAndURL(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body := "<html><body><p>" + r.URL.Path + "</p>"
		if r.URL.Path == "/parent" || r.URL.Path == "/child" {
			body += "<iframe></iframe>"
		}
		_, _ = w.Write([]byte(body + "</body></html>"))
	}))
	defer server.Close()
	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }
	if err := page.Navigate(context.Background(), server.URL+"/parent"); err != nil { t.Fatal(err) }
	child := page.MainFrame().Children()[0]
	parentDocument := page.Document()
	if err := child.Navigate(context.Background(), server.URL+"/child"); err != nil {
		t.Fatalf("child navigate: %v", err)
	}
	if child.Document() == nil || child.Document() == parentDocument {
		t.Fatal("child navigation did not commit an independent Document")
	}
	if got := child.URL(); got != server.URL+"/child" {
		t.Fatalf("child URL = %q, want %q", got, server.URL+"/child")
	}
	if got := child.Document().QuerySelector("p").TextContent(); got != "/child" {
		t.Fatalf("child document content = %q, want /child", got)
	}
	if page.Document() != parentDocument {
		t.Fatal("child navigation replaced the parent Document")
	}
	nested := child.Children()
	if len(nested) != 1 || nested[0].Document() == nil || nested[0].URL() != "about:blank" {
		t.Fatal("child navigation did not rebuild its nested frame tree")
	}
}

func TestChildFrameNavigationOwnsAndRetiresParserRuntime(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("<html><body><p>" + r.URL.Path + "</p></body></html>"))
	}))
	defer server.Close()
	browser, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil {
		t.Fatal(err)
	}
	if err := page.Navigate(context.Background(), server.URL+"/parent"); err != nil {
		t.Fatal(err)
	}
	// Install an iframe in the active parent document to obtain a child Frame.
	iframe, err := page.Document().CreateElement("iframe")
	if err != nil {
		t.Fatal(err)
	}
	if err := page.Document().QuerySelector("body").AppendChild(iframe); err != nil {
		t.Fatal(err)
	}
	child := page.MainFrame().Children()[0]
	if err := child.Navigate(context.Background(), server.URL+"/first"); err != nil {
		t.Fatalf("first child navigation: %v", err)
	}
	firstSession := child.parserSession
	if firstSession == nil || firstSession.owner == nil || child.runtimeCancel == nil {
		t.Fatal("committed child frame has no owned parser Runtime")
	}
	firstOwnerDone := firstSession.owner.done
	if err := child.Navigate(context.Background(), server.URL+"/second"); err != nil {
		t.Fatalf("second child navigation: %v", err)
	}
	if child.parserSession == nil || child.parserSession == firstSession {
		t.Fatal("successful replacement navigation did not replace the child parser Runtime")
	}
	select {
	case <-firstOwnerDone:
	default:
		t.Fatal("replaced child parser Runtime owner is still running")
	}

	// An unrelated parent-document mutation rebuilds the Frame tree. The
	// retained iframe must keep its committed Runtime and active browsing
	// context rather than being retired with the temporarily detached nodes.
	secondSession := child.parserSession
	if secondSession == nil || secondSession.owner == nil {
		t.Fatal("replacement child parser Runtime is missing its owner")
	}
	secondOwnerDone := secondSession.owner.done
	sibling, err := page.Document().CreateElement("div")
	if err != nil {
		t.Fatalf("create unrelated parent sibling: %v", err)
	}
	if err := page.Document().QuerySelector("body").AppendChild(sibling); err != nil {
		t.Fatalf("append unrelated parent sibling: %v", err)
	}
	if children := page.MainFrame().Children(); len(children) != 1 || children[0] != child {
		t.Fatalf("retained child Frame identity changed after sibling mutation: children=%d same=%v", len(children), len(children) == 1 && children[0] == child)
	}
	if child.IsDetached() {
		t.Fatal("retained child Frame was marked detached after unrelated parent mutation")
	}
	if child.parserSession != secondSession || child.runtimeCancel == nil {
		t.Fatal("unrelated parent mutation replaced or retired the retained child parser Runtime")
	}
	select {
	case <-secondOwnerDone:
		t.Fatal("unrelated parent mutation closed the retained child Runtime owner")
	default:
	}

	if err := page.Document().QuerySelector("body").RemoveChild(iframe); err != nil {
		t.Fatalf("remove iframe: %v", err)
	}
	if !child.IsDetached() {
		t.Fatal("removed iframe's child Frame was not marked detached")
	}
	if child.parserSession != nil || child.runtimeCancel != nil {
		t.Fatal("detached child frame retained its parser Runtime")
	}
	select {
	case <-secondOwnerDone:
	default:
		t.Fatal("detaching the child Frame did not stop its Runtime owner")
	}
}


func TestChildFrameNavigationDoesNotCommitAfterPageClose(t *testing.T) {
	scriptEntered := make(chan struct{})
	releaseScript := make(chan struct{})
	var enterOnce sync.Once
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/parent":
			_, _ = w.Write([]byte("<html><body><iframe></iframe></body></html>"))
		case "/child":
			_, _ = w.Write([]byte("<html><body><script>globalThis.candidateScriptRan = true</script></body></html>"))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	browser, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil {
		t.Fatal(err)
	}
	if err := page.Navigate(context.Background(), server.URL+"/parent"); err != nil {
		t.Fatal(err)
	}
	child := page.MainFrame().Children()[0]
	initialDocument := child.Document()
	initialURL := child.URL()
	page.pipeline.scriptExecutor = ScriptExecutorFunc(func(ctx context.Context, execution ScriptExecution) error {
		enterOnce.Do(func() { close(scriptEntered) })
		select {
		case <-releaseScript:
			return (headlessJSScriptExecutor{}).Execute(ctx, execution)
		case <-ctx.Done():
			return ctx.Err()
		}
	})

	navigationResult := make(chan error, 1)
	go func() { navigationResult <- child.Navigate(context.Background(), server.URL+"/child") }()
	select {
	case <-scriptEntered:
	case <-time.After(3 * time.Second):
		t.Fatal("child candidate script did not start")
	}

	closeResult := make(chan error, 1)
	go func() { closeResult <- page.Close() }()
	// Wait until Close has published the closed state, but do not wait for it
	// to finish: it must still retire the child candidate without allowing its
	// in-flight navigation to cross the commit boundary.
	deadline := time.NewTimer(3 * time.Second)
	ticker := time.NewTicker(time.Millisecond)
	defer deadline.Stop()
	defer ticker.Stop()
	closed := false
	for !closed {
		select {
		case <-deadline.C:
			t.Fatal("Page.Close did not publish the closed state")
		case <-ticker.C:
			page.navigation.mu.Lock()
			closed = page.closed
			page.navigation.mu.Unlock()
		}
	}
	close(releaseScript)

	select {
	case err := <-navigationResult:
		if err == nil {
			t.Fatal("child navigation committed after Page.Close published the closed state")
		}
	case <-time.After(3 * time.Second):
		t.Fatal("child navigation did not stop after Page.Close")
	}
	select {
	case err := <-closeResult:
		if err != nil {
			t.Fatalf("Page.Close: %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("Page.Close did not finish retiring the child candidate Runtime")
	}
	if child.parserSession != nil || child.runtimeCancel != nil {
		t.Fatal("uncommitted child candidate was retained on the detached Frame")
	}
	if child.Document() != initialDocument || child.URL() != initialURL {
		t.Fatal("child candidate changed the active Frame document or URL after Page.Close")
	}
	if !child.IsDetached() {
		t.Fatal("child Frame remained attached after Page.Close")
	}
}

func TestChildFrameNavigationExecutesInlineAndExternalClassicScripts(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/parent":
			_, _ = w.Write([]byte(`<html><body><script>globalThis.parentOnly = "parent"</script><iframe></iframe></body></html>`))
		case "/child":
			_, _ = w.Write([]byte(`<html><body><script>document.body.setAttribute("data-inline", "ran")</script><script src="/child.js"></script></body></html>`))
		case "/child.js":
			_, _ = w.Write([]byte(`globalThis.childOnly = "child"; document.body.setAttribute("data-external", "ran")`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }
	if err := page.Navigate(context.Background(), server.URL+"/parent"); err != nil { t.Fatal(err) }
	child := page.MainFrame().Children()[0]
	if err := child.Navigate(context.Background(), server.URL+"/child"); err != nil {
		t.Fatalf("child navigation: %v", err)
	}
	body := child.Document().QuerySelector("body")
	if got, _ := body.GetAttribute("data-inline"); got != "ran" {
		t.Fatalf("inline child script attribute = %q, want ran", got)
	}
	if got, _ := body.GetAttribute("data-external"); got != "ran" {
		t.Fatalf("external child script attribute = %q, want ran", got)
	}
	if child.parserSession == nil || len(child.parserSession.executedNodes) != 2 {
		t.Fatalf("child parser session executed %d scripts, want 2", len(child.parserSession.executedNodes))
	}
	if value, evalErr := page.Eval(context.Background(), `typeof childOnly`); evalErr != nil || value != "undefined" {
		t.Fatalf("child global leaked into parent Runtime: typeof childOnly = %#v, %v", value, evalErr)
	}
	if value, evalErr := page.Eval(context.Background(), `parentOnly`); evalErr != nil || value != "parent" {
		t.Fatalf("parent Runtime was disturbed by child scripts: parentOnly = %#v, %v", value, evalErr)
	}
}


func TestChildFrameNavigationExecutesOnlyParserBlockingClassicScripts(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/parent":
			_, _ = w.Write([]byte(`<html><body><iframe></iframe></body></html>`))
		case "/child":
			_, _ = w.Write([]byte(`<html><body>
<script>document.body.setAttribute("data-classic", "ran")</script>
<script type="application/json">document.body.setAttribute("data-json", "ran")</script>
<script type="module">document.body.setAttribute("data-module", "ran")</script>
<script async>document.body.setAttribute("data-async", "ran")</script>
<script defer>document.body.setAttribute("data-defer", "ran")</script>
</body></html>`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }
	if err := page.Navigate(context.Background(), server.URL+"/parent"); err != nil { t.Fatal(err) }
	child := page.MainFrame().Children()[0]
	if err := child.Navigate(context.Background(), server.URL+"/child"); err != nil {
		t.Fatalf("child navigation: %v", err)
	}
	body := child.Document().QuerySelector("body")
	if got, _ := body.GetAttribute("data-classic"); got != "ran" {
		t.Fatalf("parser-blocking classic script marker = %q, want ran", got)
	}
	for _, name := range []string{"data-json", "data-module", "data-async", "data-defer"} {
		if got, present := body.GetAttribute(name); present {
			t.Errorf("non-parser-blocking classic script unexpectedly executed: %s=%q", name, got)
		}
	}
	if child.parserSession == nil || len(child.parserSession.executedNodes) != 1 {
		t.Fatalf("child parser session executed %d scripts, want exactly one parser-blocking classic script", len(child.parserSession.executedNodes))
	}
}

func TestChildFrameExternalScriptHTTPFailureDispatchesErrorAndContinues(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/parent":
			_, _ = w.Write([]byte(`<html><body><iframe></iframe></body></html>`))
		case "/child":
			_, _ = w.Write([]byte(`<html><body><script>document.querySelector('script[src]').addEventListener('error', function () { document.body.setAttribute('data-script-error', 'yes') })</script><script src="/missing.js"></script><p>committed</p></body></html>`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }
	if err := page.Navigate(context.Background(), server.URL+"/parent"); err != nil { t.Fatal(err) }
	child := page.MainFrame().Children()[0]
	if err := child.Navigate(context.Background(), server.URL+"/child"); err != nil {
		t.Fatalf("child navigation should recover from an external script HTTP failure: %v", err)
	}
	body := child.Document().QuerySelector("body")
	if got, _ := body.GetAttribute("data-script-error"); got != "yes" {
		t.Fatalf("script error event marker = %q, want yes", got)
	}
	if got := child.Document().QuerySelector("p").TextContent(); got != "committed" {
		t.Fatalf("child document content = %q, want committed", got)
	}
	if child.parserSession == nil || len(child.parserSession.executedNodes) != 1 {
		t.Fatalf("child parser session executed %d scripts, want only the preceding inline listener", len(child.parserSession.executedNodes))
	}
}


func TestChildFrameDocumentTransportFailurePreservesCommittedDocumentAndRuntime(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/parent":
			_, _ = io.WriteString(w, `<html><body><iframe></iframe></body></html>`)
		case "/stable":
			_, _ = io.WriteString(w, `<html><head><title>stable child</title></head><body><p id="state">committed</p><script>window.stableChildRuntime = "alive"</script></body></html>`)
		case "/reset-document":
			hijacker, ok := w.(http.Hijacker)
			if !ok {
				http.Error(w, "hijacking unavailable", http.StatusInternalServerError)
				return
			}
			conn, _, err := hijacker.Hijack()
			if err != nil {
				return
			}
			if tcp, ok := conn.(*net.TCPConn); ok {
				_ = tcp.SetLinger(0)
			}
			_ = conn.Close()
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	browser, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil {
		t.Fatal(err)
	}
	if err := page.Navigate(context.Background(), server.URL+"/parent"); err != nil {
		t.Fatal(err)
	}
	child := page.MainFrame().Children()[0]
	if err := child.Navigate(context.Background(), server.URL+"/stable"); err != nil {
		t.Fatalf("establish stable child document: %v", err)
	}
	stableDocument := child.Document()
	stableSession := child.parserSession
	stableURL := child.URL()
	if stableDocument == nil || stableSession == nil || stableSession.owner == nil || child.runtimeCancel == nil {
		t.Fatal("stable child navigation did not commit its Document and Runtime")
	}

	err = child.Navigate(context.Background(), server.URL+"/reset-document")
	if err == nil {
		t.Fatal("child navigation unexpectedly succeeded after main-document transport reset")
	}
	if got := child.Document(); got != stableDocument {
		t.Fatal("main-document transport failure replaced the committed child Document")
	}
	if got := child.parserSession; got != stableSession {
		t.Fatal("main-document transport failure replaced the committed child parser Runtime")
	}
	if got := child.URL(); got != stableURL {
		t.Fatalf("child URL after failed candidate = %q, want committed URL %q", got, stableURL)
	}
	if got := child.Document().GetElementByID("state"); got == nil || got.TextContent() != "committed" {
		t.Fatal("committed child DOM was not preserved after main-document transport failure")
	}
}

func TestChildFrameScriptExecutionFailurePreservesCommittedDocumentAndRuntime(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/parent":
			_, _ = io.WriteString(w, `<html><body><iframe></iframe></body></html>`)
		case "/stable":
			_, _ = io.WriteString(w, `<html><body><p id="state">committed</p><script>window.stableChildRuntime = "alive"</script></body></html>`)
		case "/candidate":
			_, _ = io.WriteString(w, `<html><body><p id="state">candidate</p><script>window.failCandidate = true</script></body></html>`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	browser, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil {
		t.Fatal(err)
	}
	if err := page.Navigate(context.Background(), server.URL+"/parent"); err != nil {
		t.Fatal(err)
	}
	child := page.MainFrame().Children()[0]
	if err := child.Navigate(context.Background(), server.URL+"/stable"); err != nil {
		t.Fatalf("establish stable child document: %v", err)
	}
	stableDocument := child.Document()
	stableSession := child.parserSession
	stableURL := child.URL()
	if stableDocument == nil || stableSession == nil || stableSession.owner == nil || child.runtimeCancel == nil {
		t.Fatal("stable child navigation did not commit its Document and Runtime")
	}

	executionFailure := errors.New("injected child script execution failure")
	page.pipeline.scriptExecutor = ScriptExecutorFunc(func(context.Context, ScriptExecution) error {
		return executionFailure
	})
	err = child.Navigate(context.Background(), server.URL+"/candidate")
	if !errors.Is(err, executionFailure) {
		t.Fatalf("candidate navigation error = %v, want injected script execution failure", err)
	}
	if got := child.Document(); got != stableDocument {
		t.Fatal("script execution failure replaced the committed child Document")
	}
	if got := child.parserSession; got != stableSession {
		t.Fatal("script execution failure replaced the committed child parser Runtime")
	}
	if got := child.URL(); got != stableURL {
		t.Fatalf("child URL after failed candidate = %q, want committed URL %q", got, stableURL)
	}
	if got := child.Document().GetElementByID("state"); got == nil || got.TextContent() != "committed" {
		t.Fatal("committed child DOM was not preserved after candidate script execution failure")
	}
	if stableSession.owner == nil {
		t.Fatal("committed child Runtime owner was lost after candidate script execution failure")
	}
	select {
	case <-stableSession.owner.done:
		t.Fatal("candidate script execution failure closed the committed child Runtime owner")
	default:
	}
}

func TestChildFrameExternalScriptTransportFailurePreservesCommittedDocumentAndRuntime(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/parent":
			_, _ = io.WriteString(w, `<html><body><iframe></iframe></body></html>`)
		case "/stable":
			_, _ = io.WriteString(w, `<html><head><title>stable child</title></head><body><p id="state">committed</p><script>window.stableChildRuntime = "alive"</script></body></html>`)
		case "/candidate":
			_, _ = io.WriteString(w, `<html><body><script src="/reset.js"></script><p>candidate</p></body></html>`)
		case "/reset.js":
			hijacker, ok := w.(http.Hijacker)
			if !ok {
				http.Error(w, "hijacking unavailable", http.StatusInternalServerError)
				return
			}
			conn, _, err := hijacker.Hijack()
			if err != nil {
				return
			}
			if tcp, ok := conn.(*net.TCPConn); ok {
				_ = tcp.SetLinger(0)
			}
			_ = conn.Close()
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	browser, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil {
		t.Fatal(err)
	}
	if err := page.Navigate(context.Background(), server.URL+"/parent"); err != nil {
		t.Fatal(err)
	}
	child := page.MainFrame().Children()[0]
	if err := child.Navigate(context.Background(), server.URL+"/stable"); err != nil {
		t.Fatalf("establish stable child document: %v", err)
	}
	stableDocument := child.Document()
	stableSession := child.parserSession
	stableURL := child.URL()
	if stableDocument == nil || stableSession == nil || stableSession.owner == nil || child.runtimeCancel == nil {
		t.Fatal("stable child navigation did not commit its Document and Runtime")
	}

	err = child.Navigate(context.Background(), server.URL+"/candidate")
	if err == nil {
		t.Fatal("child navigation unexpectedly succeeded after external script transport reset")
	}
	if got := child.Document(); got != stableDocument {
		t.Fatal("failed external-script candidate replaced the committed child Document")
	}
	if got := child.parserSession; got != stableSession {
		t.Fatal("failed external-script candidate replaced the committed child parser Runtime")
	}
	if got := child.URL(); got != stableURL {
		t.Fatalf("child URL after failed candidate = %q, want committed URL %q", got, stableURL)
	}
	if got := child.Document().GetElementByID("state"); got == nil || got.TextContent() != "committed" {
		t.Fatal("committed child DOM was not preserved after external script transport failure")
	}
}

func TestChildFrameLocalStorageIsScopedToItsFinalOrigin(t *testing.T) {
	parentServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`<html><body><iframe></iframe></body></html>`))
	}))
	defer parentServer.Close()
	childServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`<html><body><script>localStorage.setItem("scope", "child"); document.body.setAttribute("data-storage", localStorage.getItem("scope"))</script><p>child</p></body></html>`))
	}))
	defer childServer.Close()
	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }
	if err := page.Navigate(context.Background(), parentServer.URL); err != nil { t.Fatal(err) }
	if _, err := page.Eval(context.Background(), `localStorage.setItem("scope", "parent")`); err != nil { t.Fatal(err) }
	child := page.MainFrame().Children()[0]
	if err := child.Navigate(context.Background(), childServer.URL); err != nil {
		t.Fatalf("cross-origin child navigation: %v", err)
	}
	value, err := page.Eval(context.Background(), `localStorage.getItem("scope")`)
	if err != nil { t.Fatal(err) }
	if got := fmt.Sprint(value); got != "parent" {
		t.Fatalf("parent localStorage value = %q, want parent after cross-origin child write", got)
	}
	if got, _ := child.Document().QuerySelector("body").GetAttribute("data-storage"); got != "child" {
		t.Fatalf("child localStorage value = %q, want child", got)
	}
}

func TestPageCloseRetiresCommittedChildFrameRuntime(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`<html><body><iframe></iframe></body></html>`))
	}))
	defer server.Close()
	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }
	if err := page.Navigate(context.Background(), server.URL); err != nil { t.Fatal(err) }
	child := page.MainFrame().Children()[0]
	if err := child.Navigate(context.Background(), server.URL+"/child"); err != nil {
		t.Fatalf("child navigation: %v", err)
	}
	grandchildren := child.Children()
	if len(grandchildren) != 1 {
		t.Fatalf("child frame has %d grandchildren, want 1", len(grandchildren))
	}
	grandchild := grandchildren[0]
	if err := grandchild.Navigate(context.Background(), server.URL+"/grandchild"); err != nil {
		t.Fatalf("grandchild navigation: %v", err)
	}
	childDocument, grandchildDocument := child.Document(), grandchild.Document()
	childURL, grandchildURL := child.URL(), grandchild.URL()
	if childDocument == nil || grandchildDocument == nil || childURL == "" || grandchildURL == "" {
		t.Fatal("nested Frames have no committed Document and URL snapshots")
	}
	childSession := child.parserSession
	grandchildSession := grandchild.parserSession
	if childSession == nil || childSession.owner == nil || child.runtimeCancel == nil {
		t.Fatal("child frame has no committed Runtime to retire")
	}
	if grandchildSession == nil || grandchildSession.owner == nil || grandchild.runtimeCancel == nil {
		t.Fatal("grandchild frame has no committed Runtime to retire")
	}
	if err := page.Close(); err != nil { t.Fatalf("close page: %v", err) }
	if child.parserSession != nil || child.runtimeCancel != nil {
		t.Fatal("Page.Close retained the child frame parser Runtime")
	}
	if grandchild.parserSession != nil || grandchild.runtimeCancel != nil {
		t.Fatal("Page.Close retained the grandchild frame parser Runtime")
	}
	if child.Document() != childDocument || child.URL() != childURL {
		t.Fatal("Page.Close did not preserve the detached child Document and URL snapshots")
	}
	if grandchild.Document() != grandchildDocument || grandchild.URL() != grandchildURL {
		t.Fatal("Page.Close did not preserve the detached grandchild Document and URL snapshots")
	}
	for name, frame := range map[string]*Frame{"child": child, "grandchild": grandchild} {
		if err := frame.Navigate(context.Background(), server.URL+"/after-close"); err == nil {
			t.Errorf("%s frame accepted navigation after Page.Close", name)
		}
	}
	if child.Document() != childDocument || child.URL() != childURL ||
		grandchild.Document() != grandchildDocument || grandchild.URL() != grandchildURL {
		t.Fatal("rejected post-close navigation changed a detached Frame snapshot")
	}
	for name, done := range map[string]<-chan struct{}{"child": childSession.owner.done, "grandchild": grandchildSession.owner.done} {
		select {
		case <-done:
		default:
			t.Fatalf("Page.Close did not stop the %s Runtime owner", name)
		}
	}

	// A repeated Close must preserve the recursively detached tree state.
	if err := page.Close(); err != nil {
		t.Fatalf("repeated Page.Close: %v", err)
	}
	if !child.IsDetached() || child.Parent() != nil || len(child.Children()) != 0 {
		t.Fatal("repeated Page.Close changed or retained the detached child Frame tree")
	}
	if !grandchild.IsDetached() || grandchild.Parent() != nil || len(grandchild.Children()) != 0 {
		t.Fatal("repeated Page.Close changed or retained the detached grandchild Frame tree")
	}
}


// TestConcurrentPageCloseWaitsForNestedFrameRuntimeRetirement verifies that
// repeated Close callers join the first teardown until nested Frame Runtime
// owners have actually exited.
func TestConcurrentPageCloseWaitsForNestedFrameRuntimeRetirement(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, "<html><body><iframe></iframe></body></html>")
	}))
	defer server.Close()

	browser, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil {
		t.Fatal(err)
	}
	if err := page.Navigate(context.Background(), server.URL+"/parent"); err != nil {
		t.Fatalf("parent Navigate: %v", err)
	}
	child := page.MainFrame().Children()[0]
	if err := child.Navigate(context.Background(), server.URL+"/child"); err != nil {
		t.Fatalf("child Navigate: %v", err)
	}
	grandchildren := child.Children()
	if len(grandchildren) != 1 {
		t.Fatalf("child frame has %d grandchildren, want 1", len(grandchildren))
	}
	grandchild := grandchildren[0]
	if err := grandchild.Navigate(context.Background(), server.URL+"/grandchild"); err != nil {
		t.Fatalf("grandchild Navigate: %v", err)
	}
	grandchildSession := grandchild.parserSession
	if grandchildSession == nil || grandchildSession.owner == nil {
		t.Fatal("grandchild frame has no committed Runtime owner")
	}
	grandchildOwnerDone := grandchildSession.owner.done

	// Page.Close must acquire this lock before retiring the grandchild Runtime.
	// Holding it creates a deterministic teardown boundary without a test hook.
	grandchild.navigation.mu.Lock()
	firstClose := make(chan error, 1)
	go func() { firstClose <- page.Close() }()

	deadline := time.Now().Add(3 * time.Second)
	for {
		page.navigation.mu.Lock()
		closed := page.closed
		page.navigation.mu.Unlock()
		if closed {
			break
		}
		if time.Now().After(deadline) {
			grandchild.navigation.mu.Unlock()
			t.Fatal("first Page.Close did not publish its closed state")
		}
		time.Sleep(time.Millisecond)
	}

	secondClose := make(chan error, 1)
	go func() { secondClose <- page.Close() }()
	select {
	case err := <-secondClose:
		grandchild.navigation.mu.Unlock()
		t.Fatalf("concurrent Page.Close returned before grandchild Runtime retirement: %v", err)
	case <-time.After(50 * time.Millisecond):
	}
	select {
	case <-grandchildOwnerDone:
		grandchild.navigation.mu.Unlock()
		t.Fatal("grandchild Runtime exited before its navigation teardown lock was released")
	default:
	}

	grandchild.navigation.mu.Unlock()
	for name, result := range map[string]<-chan error{
		"first Page.Close": firstClose,
		"second Page.Close": secondClose,
	} {
		select {
		case err := <-result:
			if err != nil {
				t.Errorf("%s: %v", name, err)
			}
		case <-time.After(3 * time.Second):
			t.Errorf("%s did not finish after nested Runtime teardown was unblocked", name)
		}
	}
	select {
	case <-grandchildOwnerDone:
	default:
		t.Fatal("concurrent Page.Close callers returned before the grandchild Runtime owner exited")
	}
	if grandchild.parserSession != nil || grandchild.runtimeCancel != nil {
		t.Fatal("Page.Close retained the grandchild Runtime")
	}
	if !grandchild.IsDetached() || grandchild.Parent() != nil {
		t.Fatal("Page.Close did not detach the grandchild Frame")
	}
}

// TestPageSynchronousMutationNotificationSerializesConcurrentOwnerRequest verifies
// that a Runtime-owner request cannot bypass a synchronous host-side notification.
// TestPageMutationQueueDrainsWhenScheduledRuntimeOwnerStops verifies that
// queued notifications are not stranded when the Runtime owner used to schedule
// their drain exits before the host drainer can start.
func TestPageMutationQueueDrainsWhenScheduledRuntimeOwnerStops(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("<html><body><p>content</p></body></html>"))
	}))
	defer server.Close()

	browser, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil {
		t.Fatal(err)
	}
	defer page.Close()
	if err := page.Navigate(context.Background(), server.URL); err != nil {
		t.Fatal(err)
	}

	page.ownerMu.Lock()
	owner := page.jsOwner
	page.ownerMu.Unlock()
	if owner == nil {
		t.Fatal("Page has no Runtime owner")
	}

	callbackCalled := make(chan struct{}, 1)
	page.OnChange(func(*Document) { callbackCalled <- struct{}{} })

	// Model a stale executing observation at the owner-shutdown boundary.
	// The owner loop itself is idle, so close can finish and release done.
	owner.executing.Store(true)
	page.changeMu.Lock()
	page.pendingChanges = append(page.pendingChanges, page.Document())
	page.pendingChangeDispatch = true
	page.changeMu.Unlock()

	drainDone := make(chan struct{})
	go func() {
		page.flushPendingChangesAfterOwner(owner)
		close(drainDone)
	}()
	owner.close()

	select {
	case <-drainDone:
	case <-time.After(2 * time.Second):
		t.Fatal("pending mutation drainer did not finish after Runtime owner shutdown")
	}
	select {
	case <-callbackCalled:
	case <-time.After(2 * time.Second):
		t.Fatal("queued mutation notification was stranded when its Runtime owner stopped")
	}
	page.changeMu.Lock()
	pendingCount := len(page.pendingChanges)
	pendingDispatch := page.pendingChangeDispatch
	page.changeMu.Unlock()
	if pendingCount != 0 || pendingDispatch {
		t.Fatalf("notification queue after owner shutdown: pending=%d scheduled=%v, want empty and unscheduled", pendingCount, pendingDispatch)
	}
}

func TestPageSynchronousMutationNotificationSerializesConcurrentOwnerRequest(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("<html><body><p>content</p></body></html>"))
	}))
	defer server.Close()

	browser, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil {
		t.Fatal(err)
	}
	defer page.Close()
	if err := page.Navigate(context.Background(), server.URL); err != nil {
		t.Fatal(err)
	}

	page.ownerMu.Lock()
	owner := page.jsOwner
	page.ownerMu.Unlock()
	if owner == nil {
		t.Fatal("Page has no Runtime owner")
	}
	document := page.Document()
	firstCallbackStarted := make(chan struct{})
	releaseFirstCallback := make(chan struct{})
	secondCallbackStarted := make(chan struct{})
	var callbackCount atomic.Int32
	page.OnChange(func(*Document) {
		switch callbackCount.Add(1) {
		case 1:
			close(firstCallbackStarted)
			<-releaseFirstCallback
		case 2:
			close(secondCallbackStarted)
		}
	})

	firstDispatchDone := make(chan struct{})
	go func() {
		page.notifyChange(document)
		close(firstDispatchDone)
	}()
	select {
	case <-firstCallbackStarted:
	case <-time.After(2 * time.Second):
		t.Fatal("synchronous mutation observer callback did not start")
	}

	secondRequestDone := make(chan error, 1)
	go func() {
		_, err := owner.do(context.Background(), func(*headlessjs.Runtime) (any, error) {
			page.notifyChange(document)
			return nil, nil
		})
		secondRequestDone <- err
	}()
	select {
	case err := <-secondRequestDone:
		if err != nil {
			close(releaseFirstCallback)
			t.Fatalf("Runtime request: %v", err)
		}
	case <-time.After(2 * time.Second):
		close(releaseFirstCallback)
		t.Fatal("Runtime request did not finish while the host observer was blocked")
	}

	select {
	case <-secondCallbackStarted:
		close(releaseFirstCallback)
		t.Fatal("Runtime mutation observer overlapped the synchronous host callback")
	case <-time.After(100 * time.Millisecond):
	}

	close(releaseFirstCallback)
	select {
	case <-firstDispatchDone:
	case <-time.After(2 * time.Second):
		t.Fatal("synchronous notification did not finish after releasing its callback")
	}
	select {
	case <-secondCallbackStarted:
	case <-time.After(2 * time.Second):
		t.Fatal("Runtime mutation observer was not dispatched after the first callback completed")
	}
}

// TestPageMutationNotificationsPreserveCallbackOrderAcrossOwnerRequests verifies
// that a second owner request cannot start a second notification drainer while
// the first observer callback is still running.
func TestPageMutationNotificationsPreserveCallbackOrderAcrossOwnerRequests(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("<html><body><p>content</p></body></html>"))
	}))
	defer server.Close()

	browser, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil {
		t.Fatal(err)
	}
	defer page.Close()
	if err := page.Navigate(context.Background(), server.URL); err != nil {
		t.Fatal(err)
	}

	page.ownerMu.Lock()
	owner := page.jsOwner
	page.ownerMu.Unlock()
	if owner == nil {
		t.Fatal("Page has no Runtime owner")
	}
	document := page.Document()
	firstCallbackStarted := make(chan struct{})
	releaseFirstCallback := make(chan struct{})
	secondCallbackStarted := make(chan struct{})
	var callbackCount atomic.Int32
	page.OnChange(func(*Document) {
		switch callbackCount.Add(1) {
		case 1:
			close(firstCallbackStarted)
			<-releaseFirstCallback
		case 2:
			close(secondCallbackStarted)
		}
	})

	firstRequestDone := make(chan error, 1)
	go func() {
		_, err := owner.do(context.Background(), func(*headlessjs.Runtime) (any, error) {
			page.notifyChange(document)
			return nil, nil
		})
		firstRequestDone <- err
	}()
	select {
	case err := <-firstRequestDone:
		if err != nil {
			t.Fatalf("first Runtime request: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("first Runtime request did not finish")
	}
	select {
	case <-firstCallbackStarted:
	case <-time.After(2 * time.Second):
		t.Fatal("first mutation observer callback did not start")
	}

	secondRequestDone := make(chan error, 1)
	go func() {
		_, err := owner.do(context.Background(), func(*headlessjs.Runtime) (any, error) {
			page.notifyChange(document)
			return nil, nil
		})
		secondRequestDone <- err
	}()
	select {
	case err := <-secondRequestDone:
		if err != nil {
			t.Fatalf("second Runtime request: %v", err)
		}
	case <-time.After(2 * time.Second):
		close(releaseFirstCallback)
		t.Fatal("second Runtime request did not finish")
	}

	select {
	case <-secondCallbackStarted:
		close(releaseFirstCallback)
		t.Fatal("second mutation observer callback overlapped the first callback")
	case <-time.After(100 * time.Millisecond):
	}

	close(releaseFirstCallback)
	select {
	case <-secondCallbackStarted:
	case <-time.After(2 * time.Second):
		t.Fatal("second mutation observer callback was not dispatched after the first completed")
	}
}

// TestPageMutationNotificationDrainAllowsReentrantEval verifies that a
// notification callback can call Eval while the single host drainer is active.
// Mutations produced by that Eval must be picked up after the callback returns.
func TestPageMutationNotificationDrainAllowsReentrantEval(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("<html><body><p>content</p></body></html>"))
	}))
	defer server.Close()

	browser, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil {
		t.Fatal(err)
	}
	defer page.Close()
	if err := page.Navigate(context.Background(), server.URL); err != nil {
		t.Fatal(err)
	}
	page.ownerMu.Lock()
	owner := page.jsOwner
	page.ownerMu.Unlock()
	if owner == nil {
		t.Fatal("Page has no Runtime owner")
	}

	var callbackCount atomic.Int32
	secondCallback := make(chan struct{})
	page.OnChange(func(*Document) {
		if callbackCount.Add(1) == 1 {
			if _, err := page.Eval(context.Background(), "document.body.setAttribute('data-reentrant', 'yes')"); err != nil {
				t.Errorf("re-entrant Eval from mutation observer: %v", err)
			}
			return
		}
		close(secondCallback)
	})

	requestDone := make(chan error, 1)
	go func() {
		_, err := owner.do(context.Background(), func(*headlessjs.Runtime) (any, error) {
			page.notifyChange(page.Document())
			return nil, nil
		})
		requestDone <- err
	}()
	select {
	case err := <-requestDone:
		if err != nil {
			t.Fatalf("Runtime request: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Runtime request did not finish")
	}
	select {
	case <-secondCallback:
	case <-time.After(3 * time.Second):
		t.Fatalf("re-entrant Eval mutation was not dispatched; callback count=%d", callbackCount.Load())
	}
	body := page.Document().QuerySelector("body")
	if body == nil {
		t.Fatal("document body not found after re-entrant Eval")
	}
	if got, _ := body.GetAttribute("data-reentrant"); got != "yes" {
		t.Fatalf("re-entrant Eval attribute = %q, want yes", got)
	}
}

func TestChildFrameMutationDoesNotBlockRuntimeOwnerOnPageLock(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/parent" {
			_, _ = w.Write([]byte(`<html><body><iframe></iframe></body></html>`))
			return
		}
		_, _ = w.Write([]byte(`<html><body><p id="target">before</p></body></html>`))
	}))
	defer server.Close()

	browser, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil {
		t.Fatal(err)
	}
	if err := page.Navigate(context.Background(), server.URL+"/parent"); err != nil {
		t.Fatal(err)
	}
	child := page.MainFrame().Children()[0]
	if err := child.Navigate(context.Background(), server.URL+"/child"); err != nil {
		t.Fatalf("navigate child: %v", err)
	}
	session := child.parserSession
	if session == nil || session.owner == nil {
		t.Fatal("child frame has no committed Runtime owner")
	}
	target := child.Document().QuerySelector("#target")
	if target == nil {
		t.Fatal("child mutation target not found")
	}

	// Holding the Page lock models frame-tree reconciliation. A child Runtime
	// mutation must return without waiting for that lock, otherwise reconciliation
	// can wait forever while closing the child owner.
	page.jsMu.Lock()
	started := make(chan struct{})
	result := make(chan error, 1)
	go func() {
		_, err := session.owner.do(context.Background(), func(*headlessjs.Runtime) (any, error) {
			close(started)
			return nil, target.SetTextContent("after")
		})
		result <- err
	}()
	select {
	case <-started:
	case <-time.After(2 * time.Second):
		page.jsMu.Unlock()
		t.Fatal("child Runtime mutation did not start")
	}

	var mutationErr error
	stalled := false
	select {
	case mutationErr = <-result:
	case <-time.After(500 * time.Millisecond):
		stalled = true
	}
	page.jsMu.Unlock()
	if stalled {
		select {
		case mutationErr = <-result:
		case <-time.After(2 * time.Second):
			t.Fatal("child Runtime owner remained blocked after Page lock release")
		}
		t.Fatal("child Runtime mutation blocked waiting for Page jsMu")
	}
	if mutationErr != nil {
		t.Fatalf("child Runtime mutation: %v", mutationErr)
	}
	if got := target.TextContent(); got != "after" {
		t.Fatalf("child textContent = %q, want after", got)
	}
}

func TestChildFrameNavigateRejectsDetachedFrameAndCanceledContext(t *testing.T) {
	slowStarted := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/slow" {
			close(slowStarted)
			<-r.Context().Done()
			return
		}
		_, _ = w.Write([]byte("<html><body><iframe></iframe></body></html>"))
	}))
	defer server.Close()
	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }
	if err := page.Navigate(context.Background(), server.URL); err != nil { t.Fatal(err) }
	child := page.MainFrame().Children()[0]
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := child.Navigate(ctx, server.URL); !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled child navigation error = %v, want context.Canceled", err)
	}

	// Caller cancellation after the request starts must remain distinguishable
	// from a newer navigation replacing this attempt.
	inFlightCtx, cancelInFlight := context.WithCancel(context.Background())
	inFlightResult := make(chan error, 1)
	go func() { inFlightResult <- child.Navigate(inFlightCtx, server.URL+"/slow") }()
	select {
	case <-slowStarted:
	case <-time.After(2 * time.Second):
		cancelInFlight()
		t.Fatal("in-flight child navigation did not start")
	}
	cancelInFlight()
	select {
	case err := <-inFlightResult:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("in-flight caller cancellation error = %v, want context.Canceled", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("caller cancellation did not stop the in-flight child navigation")
	}

	if err := page.Document().QuerySelector("body").RemoveChild(child.Element()); err != nil { t.Fatal(err) }
	if err := child.Navigate(context.Background(), server.URL); err == nil {
		t.Fatal("detached child frame accepted navigation")
	}
}


func TestChildFrameRemovalCancelsInFlightNavigation(t *testing.T) {
	started := make(chan struct{})
	requestCanceled := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/slow" {
			close(started)
			<-r.Context().Done()
			close(requestCanceled)
			return
		}
		_, _ = w.Write([]byte("<html><body><iframe></iframe></body></html>"))
	}))
	defer server.Close()
	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }
	if err := page.Navigate(context.Background(), server.URL+"/parent"); err != nil { t.Fatal(err) }
	child := page.MainFrame().Children()[0]
	if err := child.Navigate(context.Background(), server.URL+"/stable"); err != nil {
		t.Fatalf("initial child navigation: %v", err)
	}
	stableDocument, stableURL := child.Document(), child.URL()
	stableSession := child.parserSession
	if stableDocument == nil || stableSession == nil || stableSession.owner == nil || child.runtimeCancel == nil {
		t.Fatal("child frame did not retain its committed Document and Runtime")
	}
	stableOwnerDone := stableSession.owner.done

	result := make(chan error, 1)
	go func() { result <- child.Navigate(context.Background(), server.URL+"/slow") }()
	select {
	case <-started:
	case <-time.After(2 * time.Second):
		t.Fatal("child navigation request did not start")
	}
	child.navigation.mu.Lock()
	sequenceBeforeDetach := child.navigation.sequence
	cancelRegistered := child.navigation.cancel != nil
	child.navigation.mu.Unlock()
	if !cancelRegistered {
		t.Fatal("in-flight child navigation has no registered cancellation function")
	}
	if err := page.Document().QuerySelector("body").RemoveChild(child.Element()); err != nil {
		t.Fatalf("remove iframe during navigation: %v", err)
	}
	if !child.IsDetached() {
		t.Fatal("removed iframe's child Frame was not marked detached")
	}
	child.navigation.mu.Lock()
	sequenceAfterDetach := child.navigation.sequence
	cancelStillRegistered := child.navigation.cancel != nil
	child.navigation.mu.Unlock()
	if sequenceAfterDetach <= sequenceBeforeDetach || cancelStillRegistered {
		t.Fatalf("detachment did not invalidate the in-flight navigation: sequence %d -> %d, cancel still registered=%v", sequenceBeforeDetach, sequenceAfterDetach, cancelStillRegistered)
	}
	select {
	case err := <-result:
		if err == nil {
			t.Fatal("navigation succeeded after its frame was detached")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("detaching the iframe did not cancel its in-flight navigation")
	}
	select {
	case <-requestCanceled:
	case <-time.After(2 * time.Second):
		t.Fatal("detaching the iframe did not cancel the server-side request context")
	}
	select {
	case <-stableOwnerDone:
	default:
		t.Fatal("detaching the child Frame did not stop its previously committed Runtime owner")
	}
	if child.parserSession != nil || child.runtimeCancel != nil {
		t.Fatal("detached child Frame retained its previously committed Runtime")
	}
	if child.Document() != stableDocument || child.URL() != stableURL {
		t.Fatal("detaching the child Frame changed its last committed Document or URL snapshot")
	}
	if !child.IsDetached() {
		t.Fatal("child frame was not marked detached")
	}
}

func TestAncestorFrameNavigationCancelsNestedInFlightNavigation(t *testing.T) {
	started := make(chan struct{})
	requestCanceled := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/parent":
			_, _ = w.Write([]byte(`<html><body><iframe id="outer"></iframe></body></html>`))
		case "/outer-first":
			_, _ = w.Write([]byte(`<html><body><iframe id="inner"></iframe></body></html>`))
		case "/outer-second":
			_, _ = w.Write([]byte(`<html><body><iframe id="replacement"></iframe></body></html>`))
		case "/stable":
			_, _ = w.Write([]byte("<html><body><p>stable nested document</p></body></html>"))
		case "/slow":
			close(started)
			<-r.Context().Done()
			close(requestCanceled)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	browser, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil {
		t.Fatal(err)
	}
	if err := page.Navigate(context.Background(), server.URL+"/parent"); err != nil {
		t.Fatalf("navigate parent: %v", err)
	}
	outer := page.MainFrame().Children()[0]
	if err := outer.Navigate(context.Background(), server.URL+"/outer-first"); err != nil {
		t.Fatalf("initial ancestor navigation: %v", err)
	}
	if children := outer.Children(); len(children) != 1 {
		t.Fatalf("initial nested Frame count = %d, want 1", len(children))
	}
	inner := outer.Children()[0]
	if err := inner.Navigate(context.Background(), server.URL+"/stable"); err != nil {
		t.Fatalf("initial nested navigation: %v", err)
	}
	stableDocument, stableURL := inner.Document(), inner.URL()
	stableSession := inner.parserSession
	if stableDocument == nil || stableSession == nil || stableSession.owner == nil || inner.runtimeCancel == nil {
		t.Fatal("nested Frame did not retain its committed Document and Runtime")
	}
	stableOwnerDone := stableSession.owner.done

	nestedResult := make(chan error, 1)
	go func() {
		nestedResult <- inner.Navigate(context.Background(), server.URL+"/slow")
	}()
	select {
	case <-started:
	case <-time.After(2 * time.Second):
		t.Fatal("nested in-flight navigation request did not start")
	}

	ancestorResult := make(chan error, 1)
	go func() {
		ancestorResult <- outer.Navigate(context.Background(), server.URL+"/outer-second")
	}()
	select {
	case err := <-ancestorResult:
		if err != nil {
			t.Fatalf("replacement ancestor navigation: %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("ancestor navigation did not finish after replacing its Document")
	}

	select {
	case err := <-nestedResult:
		if err == nil {
			t.Fatal("nested navigation succeeded after its ancestor committed a replacement Document")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("ancestor Document replacement did not cancel nested navigation")
	}
	select {
	case <-requestCanceled:
	case <-time.After(2 * time.Second):
		t.Fatal("ancestor Document replacement did not cancel the nested request context")
	}
	select {
	case <-stableOwnerDone:
	case <-time.After(2 * time.Second):
		t.Fatal("ancestor Document replacement did not retire the nested Runtime owner")
	}
	if !inner.IsDetached() || inner.Parent() != nil {
		t.Fatal("old nested Frame remained attached after ancestor Document replacement")
	}
	if inner.parserSession != nil || inner.runtimeCancel != nil {
		t.Fatal("old nested Frame retained its committed parser Runtime")
	}
	if inner.Document() != stableDocument || inner.URL() != stableURL {
		t.Fatal("canceled nested navigation changed its last committed Document or URL snapshot")
	}
	if got := outer.URL(); got != server.URL+"/outer-second" {
		t.Fatalf("ancestor committed URL = %q, want replacement URL", got)
	}
	children := outer.Children()
	if len(children) != 1 || children[0] == inner {
		t.Fatalf("replacement ancestor child Frames = %d, old nested handle reused = %v", len(children), len(children) == 1 && children[0] == inner)
	}
	if owner := children[0].Element(); owner == nil {
		t.Fatal("replacement nested Frame has no owner element")
	} else if id, ok := owner.GetAttribute("id"); !ok || id != "replacement" {
		t.Fatalf("replacement nested iframe id = %q, %v; want replacement", id, ok)
	}
}

func TestAncestorFrameRemovalCancelsNestedInFlightNavigation(t *testing.T) {
	started := make(chan struct{})
	requestCanceled := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/parent":
			_, _ = w.Write([]byte(`<html><body><iframe id="outer"></iframe></body></html>`))
		case "/outer":
			_, _ = w.Write([]byte(`<html><body><iframe id="inner"></iframe></body></html>`))
		case "/stable":
			_, _ = w.Write([]byte("<html><body><p>stable nested document</p></body></html>"))
		case "/slow":
			close(started)
			<-r.Context().Done()
			close(requestCanceled)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	browser, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil {
		t.Fatal(err)
	}
	if err := page.Navigate(context.Background(), server.URL+"/parent"); err != nil {
		t.Fatalf("navigate parent: %v", err)
	}

	outer := page.MainFrame().Children()[0]
	if err := outer.Navigate(context.Background(), server.URL+"/outer"); err != nil {
		t.Fatalf("navigate outer child frame: %v", err)
	}
	nested := outer.Children()
	if len(nested) != 1 {
		t.Fatalf("outer child count = %d, want one nested Frame", len(nested))
	}
	inner := nested[0]
	if err := inner.Navigate(context.Background(), server.URL+"/stable"); err != nil {
		t.Fatalf("initial nested navigation: %v", err)
	}
	stableDocument, stableURL := inner.Document(), inner.URL()
	stableSession := inner.parserSession
	if stableDocument == nil || stableSession == nil || stableSession.owner == nil || inner.runtimeCancel == nil {
		t.Fatal("nested Frame did not retain its committed Document and Runtime")
	}
	stableOwnerDone := stableSession.owner.done

	result := make(chan error, 1)
	go func() {
		result <- inner.Navigate(context.Background(), server.URL+"/slow")
	}()
	select {
	case <-started:
	case <-time.After(2 * time.Second):
		t.Fatal("nested child navigation request did not start")
	}

	inner.navigation.mu.Lock()
	sequenceBeforeDetach := inner.navigation.sequence
	cancelRegistered := inner.navigation.cancel != nil
	inner.navigation.mu.Unlock()
	if !cancelRegistered {
		t.Fatal("in-flight nested navigation has no registered cancellation function")
	}

	if err := page.Document().QuerySelector("body").RemoveChild(outer.Element()); err != nil {
		t.Fatalf("remove ancestor iframe during nested navigation: %v", err)
	}
	if !outer.IsDetached() || !inner.IsDetached() {
		t.Fatal("removing the ancestor iframe did not detach every nested Frame")
	}
	inner.navigation.mu.Lock()
	sequenceAfterDetach := inner.navigation.sequence
	cancelStillRegistered := inner.navigation.cancel != nil
	inner.navigation.mu.Unlock()
	if sequenceAfterDetach <= sequenceBeforeDetach || cancelStillRegistered {
		t.Fatalf("ancestor detachment did not invalidate nested navigation: sequence %d -> %d, cancel still registered=%v", sequenceBeforeDetach, sequenceAfterDetach, cancelStillRegistered)
	}

	select {
	case err := <-result:
		if err == nil {
			t.Fatal("nested navigation succeeded after its ancestor Frame was detached")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("detaching the ancestor Frame did not cancel nested navigation")
	}
	select {
	case <-requestCanceled:
	case <-time.After(2 * time.Second):
		t.Fatal("ancestor Frame detachment did not cancel the nested request context")
	}
	select {
	case <-stableOwnerDone:
	case <-time.After(2 * time.Second):
		t.Fatal("ancestor Frame detachment did not retire the nested committed Runtime")
	}
	if inner.parserSession != nil || inner.runtimeCancel != nil {
		t.Fatal("detached nested Frame retained its committed parser Runtime")
	}
	if inner.Document() != stableDocument || inner.URL() != stableURL {
		t.Fatal("detached nested Frame changed its last committed Document or URL snapshot")
	}
	if outer.Parent() != nil || inner.Parent() != nil {
		t.Fatal("detached nested Frame subtree retained parent links")
	}
}

func TestAncestorScriptFailurePreservesCommittedDescendantRuntime(t *testing.T) {
	ancestorStarted := make(chan struct{})
	releaseAncestor := make(chan struct{})
	descendantStarted := make(chan struct{})
	releaseDescendant := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/parent":
			_, _ = io.WriteString(w, `<html><body><iframe id="outer"></iframe></body></html>`)
		case "/outer":
			_, _ = io.WriteString(w, `<html><body><iframe id="inner"></iframe></body></html>`)
		case "/ancestor-script-failure":
			close(ancestorStarted)
			select {
			case <-releaseAncestor:
			case <-r.Context().Done():
				return
			}
			_, _ = io.WriteString(w, `<html><body><script>throw new Error("ancestor candidate script failure")</script></body></html>`)
		case "/descendant-candidate":
			close(descendantStarted)
			select {
			case <-releaseDescendant:
			case <-r.Context().Done():
				return
			}
			_, _ = io.WriteString(w, "<html><body><p>descendant remains committed</p></body></html>")
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }
	if err := page.Navigate(context.Background(), server.URL+"/parent"); err != nil {
		t.Fatalf("navigate parent: %v", err)
	}
	outer := page.MainFrame().Children()[0]
	if err := outer.Navigate(context.Background(), server.URL+"/outer"); err != nil {
		t.Fatalf("initial outer navigation: %v", err)
	}
	inner := outer.Children()[0]

	ancestorResult := make(chan error, 1)
	go func() { ancestorResult <- outer.Navigate(context.Background(), server.URL+"/ancestor-script-failure") }()
	select {
	case <-ancestorStarted:
	case <-time.After(2 * time.Second):
		t.Fatal("ancestor candidate request did not start")
	}

	descendantResult := make(chan error, 1)
	go func() { descendantResult <- inner.Navigate(context.Background(), server.URL+"/descendant-candidate") }()
	select {
	case <-descendantStarted:
	case <-time.After(2 * time.Second):
		t.Fatal("descendant candidate request did not start")
	}
	close(releaseDescendant)
	select {
	case err := <-descendantResult:
		if err != nil { t.Fatalf("descendant navigation failed: %v", err) }
	case <-time.After(3 * time.Second):
		t.Fatal("descendant navigation did not commit")
	}
	committedDocument, committedURL := inner.Document(), inner.URL()
	session := inner.parserSession
	if committedDocument == nil || session == nil || session.owner == nil {
		t.Fatal("descendant did not retain a committed Document and Runtime")
	}
	ownerDone := session.owner.done

	close(releaseAncestor)
	select {
	case err := <-ancestorResult:
		if err == nil || !strings.Contains(err.Error(), "ancestor candidate script failure") {
			t.Fatalf("ancestor navigation error = %v, want script execution failure", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("ancestor candidate script failure did not return")
	}
	select {
	case <-ownerDone:
		t.Fatal("failed ancestor script candidate retired the descendant Runtime")
	default:
	}
	if inner.IsDetached() || inner.Parent() != outer {
		t.Fatal("failed ancestor script candidate detached the descendant Frame")
	}
	if inner.Document() != committedDocument || inner.URL() != committedURL {
		t.Fatal("failed ancestor script candidate changed descendant's committed snapshot")
	}
	if inner.parserSession != session || inner.runtimeCancel == nil {
		t.Fatal("failed ancestor script candidate changed descendant's Runtime ownership")
	}
	if outer.URL() != server.URL+"/outer" {
		t.Fatalf("outer URL after script failure = %q, want previous committed URL", outer.URL())
	}
}

func TestFailedAncestorCandidatePreservesCommittedDescendantRuntime(t *testing.T) {
	ancestorStarted := make(chan struct{})
	closeAncestor := make(chan struct{})
	descendantStarted := make(chan struct{})
	releaseDescendant := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/parent":
			_, _ = w.Write([]byte(`<html><body><iframe id="outer"></iframe></body></html>`))
		case "/outer":
			_, _ = w.Write([]byte(`<html><body><iframe id="inner"></iframe></body></html>`))
		case "/ancestor-failure":
			close(ancestorStarted)
			select {
			case <-closeAncestor:
			case <-r.Context().Done():
				return
			}
			hijacker, ok := w.(http.Hijacker)
			if !ok {
				return
			}
			conn, _, err := hijacker.Hijack()
			if err == nil {
				_ = conn.Close()
			}
		case "/descendant-candidate":
			close(descendantStarted)
			select {
			case <-releaseDescendant:
			case <-r.Context().Done():
				return
			}
			_, _ = w.Write([]byte("<html><body><p>descendant survives failed ancestor</p></body></html>"))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	browser, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil {
		t.Fatal(err)
	}
	if err := page.Navigate(context.Background(), server.URL+"/parent"); err != nil {
		t.Fatalf("navigate parent: %v", err)
	}
	outer := page.MainFrame().Children()[0]
	if err := outer.Navigate(context.Background(), server.URL+"/outer"); err != nil {
		t.Fatalf("initial outer navigation: %v", err)
	}
	inner := outer.Children()[0]
	initialDocument, initialURL := inner.Document(), inner.URL()

	ancestorResult := make(chan error, 1)
	go func() { ancestorResult <- outer.Navigate(context.Background(), server.URL+"/ancestor-failure") }()
	select {
	case <-ancestorStarted:
	case <-time.After(2 * time.Second):
		t.Fatal("ancestor failure candidate did not start")
	}

	descendantResult := make(chan error, 1)
	go func() { descendantResult <- inner.Navigate(context.Background(), server.URL+"/descendant-candidate") }()
	select {
	case <-descendantStarted:
	case <-time.After(2 * time.Second):
		t.Fatal("descendant navigation did not start")
	}
	close(releaseDescendant)
	select {
	case err := <-descendantResult:
		if err != nil {
			t.Fatalf("descendant navigation failed: %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("descendant navigation did not commit")
	}
	committedDocument, committedURL := inner.Document(), inner.URL()
	session := inner.parserSession
	if committedDocument == nil || committedDocument == initialDocument || session == nil || session.owner == nil {
		t.Fatal("descendant did not commit a fresh Document and Runtime")
	}
	ownerDone := session.owner.done

	close(closeAncestor)
	select {
	case err := <-ancestorResult:
		if err == nil {
			t.Fatal("ancestor candidate unexpectedly succeeded after its connection was closed")
		}
	case <-time.After(3 * time.Second):
		t.Fatal("failed ancestor candidate did not return")
	}
	select {
	case <-ownerDone:
		t.Fatal("failed ancestor candidate retired the committed descendant Runtime")
	default:
	}
	if inner.IsDetached() || inner.Parent() != outer {
		t.Fatal("failed ancestor candidate detached the committed descendant Frame")
	}
	if inner.Document() != committedDocument || inner.URL() != committedURL {
		t.Fatal("failed ancestor candidate changed descendant's committed Document/URL")
	}
	if inner.parserSession != session || inner.runtimeCancel == nil {
		t.Fatal("failed ancestor candidate replaced descendant's committed Runtime")
	}
	if outer.URL() != server.URL+"/outer" {
		t.Fatalf("outer URL = %q after failed candidate, want previous committed URL", outer.URL())
	}
	if initialDocument == nil || initialURL == "" {
		t.Fatal("initial descendant snapshot was not initialized")
	}
}

func TestSupersededAncestorCandidatePreservesDescendantNavigation(t *testing.T) {
	firstStarted := make(chan struct{})
	secondStarted := make(chan struct{})
	descendantStarted := make(chan struct{})
	releaseSecond := make(chan struct{})
	releaseDescendant := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/parent":
			_, _ = w.Write([]byte(`<html><body><iframe id="outer"></iframe></body></html>`))
		case "/outer":
			_, _ = w.Write([]byte(`<html><body><iframe id="inner"></iframe></body></html>`))
		case "/ancestor-first":
			close(firstStarted)
			<-r.Context().Done()
		case "/ancestor-second":
			close(secondStarted)
			select {
			case <-releaseSecond:
			case <-r.Context().Done():
				return
			}
			_, _ = w.Write([]byte(`<html><body><iframe id="replacement"></iframe></body></html>`))
		case "/descendant-candidate":
			close(descendantStarted)
			select {
			case <-releaseDescendant:
				_, _ = w.Write([]byte("<html><body><p>descendant survived supersession</p></body></html>"))
			case <-r.Context().Done():
			}
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	browser, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil {
		t.Fatal(err)
	}
	if err := page.Navigate(context.Background(), server.URL+"/parent"); err != nil {
		t.Fatalf("navigate parent: %v", err)
	}
	outer := page.MainFrame().Children()[0]
	if err := outer.Navigate(context.Background(), server.URL+"/outer"); err != nil {
		t.Fatalf("initial outer navigation: %v", err)
	}
	inner := outer.Children()[0]

	firstResult := make(chan error, 1)
	go func() { firstResult <- outer.Navigate(context.Background(), server.URL+"/ancestor-first") }()
	select {
	case <-firstStarted:
	case <-time.After(2 * time.Second):
		t.Fatal("first ancestor candidate did not start")
	}

	secondResult := make(chan error, 1)
	go func() { secondResult <- outer.Navigate(context.Background(), server.URL+"/ancestor-second") }()
	select {
	case <-secondStarted:
	case <-time.After(2 * time.Second):
		t.Fatal("replacement ancestor candidate did not start")
	}
	select {
	case err := <-firstResult:
		if err == nil {
			t.Fatal("superseded ancestor candidate unexpectedly succeeded")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("superseded ancestor candidate did not stop")
	}

	descendantResult := make(chan error, 1)
	go func() { descendantResult <- inner.Navigate(context.Background(), server.URL+"/descendant-candidate") }()
	select {
	case <-descendantStarted:
	case <-time.After(2 * time.Second):
		t.Fatal("descendant candidate did not start")
	}
	close(releaseDescendant)
	select {
	case err := <-descendantResult:
		if err != nil {
			t.Fatalf("descendant navigation was affected by ancestor candidate supersession: %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("descendant navigation did not commit after ancestor candidate supersession")
	}
	descendantDocument, descendantURL := inner.Document(), inner.URL()
	descendantSession := inner.parserSession
	if descendantDocument == nil || descendantSession == nil || descendantSession.owner == nil {
		t.Fatal("descendant did not retain its committed Document and Runtime")
	}
	ownerDone := descendantSession.owner.done

	close(releaseSecond)
	select {
	case err := <-secondResult:
		if err != nil {
			t.Fatalf("second ancestor candidate failed: %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("second ancestor candidate did not commit")
	}
	select {
	case <-ownerDone:
	case <-time.After(2 * time.Second):
		t.Fatal("committed ancestor replacement did not retire descendant Runtime")
	}
	if !inner.IsDetached() || inner.Parent() != nil {
		t.Fatal("committed ancestor replacement did not detach old descendant")
	}
	if inner.Document() != descendantDocument || inner.URL() != descendantURL {
		t.Fatal("ancestor replacement did not preserve descendant's final committed snapshot")
	}
	if outer.URL() != server.URL+"/ancestor-second" {
		t.Fatalf("outer URL = %q, want second ancestor candidate", outer.URL())
	}
}

func TestAncestorCommitRetiresDescendantCommittedDuringCandidateFetch(t *testing.T) {
	ancestorStarted := make(chan struct{})
	releaseAncestor := make(chan struct{})
	descendantStarted := make(chan struct{})
	releaseDescendant := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/parent":
			_, _ = w.Write([]byte(`<html><body><iframe id="outer"></iframe></body></html>`))
		case "/outer":
			_, _ = w.Write([]byte(`<html><body><iframe id="inner"></iframe></body></html>`))
		case "/ancestor-candidate":
			close(ancestorStarted)
			select {
			case <-releaseAncestor:
			case <-r.Context().Done():
				return
			}
			_, _ = w.Write([]byte(`<html><body><iframe id="replacement"></iframe></body></html>`))
		case "/descendant-candidate":
			close(descendantStarted)
			select {
			case <-releaseDescendant:
			case <-r.Context().Done():
				return
			}
			_, _ = w.Write([]byte("<html><body><p>descendant committed before ancestor</p></body></html>"))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	browser, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil {
		t.Fatal(err)
	}
	if err := page.Navigate(context.Background(), server.URL+"/parent"); err != nil {
		t.Fatalf("navigate parent: %v", err)
	}
	outer := page.MainFrame().Children()[0]
	if err := outer.Navigate(context.Background(), server.URL+"/outer"); err != nil {
		t.Fatalf("initial outer navigation: %v", err)
	}
	inner := outer.Children()[0]

	ancestorResult := make(chan error, 1)
	go func() {
		ancestorResult <- outer.Navigate(context.Background(), server.URL+"/ancestor-candidate")
	}()
	select {
	case <-ancestorStarted:
	case <-time.After(2 * time.Second):
		t.Fatal("ancestor candidate request did not start")
	}

	descendantResult := make(chan error, 1)
	go func() {
		descendantResult <- inner.Navigate(context.Background(), server.URL+"/descendant-candidate")
	}()
	select {
	case <-descendantStarted:
	case <-time.After(2 * time.Second):
		t.Fatal("descendant candidate request did not start")
	}

	close(releaseDescendant)
	select {
	case err := <-descendantResult:
		if err != nil {
			t.Fatalf("descendant navigation failed before ancestor commit: %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("descendant navigation did not commit while ancestor candidate was fetching")
	}
	descendantDocument, descendantURL := inner.Document(), inner.URL()
	descendantSession := inner.parserSession
	if descendantDocument == nil || descendantSession == nil || descendantSession.owner == nil {
		t.Fatal("descendant did not retain its newly committed Document and Runtime")
	}
	descendantOwnerDone := descendantSession.owner.done

	close(releaseAncestor)
	select {
	case err := <-ancestorResult:
		if err != nil {
			t.Fatalf("ancestor replacement navigation failed: %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("ancestor replacement navigation did not commit")
	}
	select {
	case <-descendantOwnerDone:
	case <-time.After(2 * time.Second):
		t.Fatal("ancestor commit did not retire descendant Runtime committed during candidate fetch")
	}
	if !inner.IsDetached() || inner.Parent() != nil {
		t.Fatal("ancestor commit did not detach the old descendant Frame")
	}
	if inner.parserSession != nil || inner.runtimeCancel != nil {
		t.Fatal("retired descendant retained its parser Runtime")
	}
	if inner.Document() != descendantDocument || inner.URL() != descendantURL {
		t.Fatal("ancestor commit rewrote the old descendant's last committed Document/URL snapshot")
	}
	if outer.URL() != server.URL+"/ancestor-candidate" {
		t.Fatalf("ancestor URL = %q, want committed candidate URL", outer.URL())
	}
	children := outer.Children()
	if len(children) != 1 || children[0] == inner {
		t.Fatalf("replacement child count = %d, old descendant reused = %v", len(children), len(children) == 1 && children[0] == inner)
	}
	if owner := children[0].Element(); owner == nil {
		t.Fatal("replacement child Frame has no owner element")
	} else if id, ok := owner.GetAttribute("id"); !ok || id != "replacement" {
		t.Fatalf("replacement iframe id = %q, %v; want replacement", id, ok)
	}
}

func TestCanceledAncestorNavigationPreservesDescendantNavigation(t *testing.T) {
	ancestorStarted := make(chan struct{})
	ancestorCanceled := make(chan struct{})
	descendantStarted := make(chan struct{})
	releaseDescendant := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/parent":
			_, _ = w.Write([]byte(`<html><body><iframe id="outer"></iframe></body></html>`))
		case "/outer":
			_, _ = w.Write([]byte(`<html><body><iframe id="inner"></iframe></body></html>`))
		case "/ancestor-candidate":
			close(ancestorStarted)
			<-r.Context().Done()
			close(ancestorCanceled)
		case "/descendant-candidate":
			close(descendantStarted)
			select {
			case <-releaseDescendant:
				_, _ = w.Write([]byte("<html><body><p>descendant committed</p></body></html>"))
			case <-r.Context().Done():
			}
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	browser, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil {
		t.Fatal(err)
	}
	if err := page.Navigate(context.Background(), server.URL+"/parent"); err != nil {
		t.Fatalf("navigate parent: %v", err)
	}
	outer := page.MainFrame().Children()[0]
	if err := outer.Navigate(context.Background(), server.URL+"/outer"); err != nil {
		t.Fatalf("initial outer navigation: %v", err)
	}
	inner := outer.Children()[0]
	initialDocument, initialURL := outer.Document(), outer.URL()

	descendantResult := make(chan error, 1)
	go func() {
		descendantResult <- inner.Navigate(context.Background(), server.URL+"/descendant-candidate")
	}()
	select {
	case <-descendantStarted:
	case <-time.After(2 * time.Second):
		t.Fatal("descendant navigation request did not start")
	}

	ancestorContext, cancelAncestor := context.WithCancel(context.Background())
	ancestorResult := make(chan error, 1)
	go func() {
		ancestorResult <- outer.Navigate(ancestorContext, server.URL+"/ancestor-candidate")
	}()
	select {
	case <-ancestorStarted:
	case <-time.After(2 * time.Second):
		t.Fatal("ancestor replacement request did not start")
	}
	cancelAncestor()

	select {
	case err := <-ancestorResult:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("ancestor navigation error = %v, want context.Canceled", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("canceled ancestor navigation did not return")
	}
	select {
	case <-ancestorCanceled:
	case <-time.After(2 * time.Second):
		t.Fatal("ancestor candidate request did not observe cancellation")
	}
	if outer.IsDetached() || inner.IsDetached() || inner.Parent() != outer {
		t.Fatal("canceling an uncommitted ancestor navigation detached its existing descendant Frame")
	}
	if outer.Document() != initialDocument || outer.URL() != initialURL {
		t.Fatal("canceled ancestor navigation changed the committed ancestor Document or URL")
	}

	close(releaseDescendant)
	select {
	case err := <-descendantResult:
		if err != nil {
			t.Fatalf("descendant navigation failed after ancestor candidate cancellation: %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("descendant navigation did not finish after ancestor candidate cancellation")
	}
	if inner.URL() != server.URL+"/descendant-candidate" {
		t.Fatalf("descendant committed URL = %q, want descendant candidate URL", inner.URL())
	}
	if doc := inner.Document(); doc == nil || doc.QuerySelector("p") == nil || doc.QuerySelector("p").TextContent() != "descendant committed" {
		t.Fatal("descendant candidate Document was not committed")
	}
}

func TestAncestorFrameNavigationCancelsDeepDescendantNavigation(t *testing.T) {
	started := make(chan struct{})
	requestCanceled := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/parent":
			_, _ = w.Write([]byte(`<html><body><iframe id="outer"></iframe></body></html>`))
		case "/outer-first":
			_, _ = w.Write([]byte(`<html><body><iframe id="inner"></iframe></body></html>`))
		case "/inner-first":
			_, _ = w.Write([]byte(`<html><body><iframe id="grandchild"></iframe></body></html>`))
		case "/grandchild-stable":
			_, _ = w.Write([]byte("<html><body>stable grandchild</body></html>"))
		case "/outer-second":
			_, _ = w.Write([]byte(`<html><body><iframe id="replacement"></iframe></body></html>`))
		case "/slow":
			close(started)
			<-r.Context().Done()
			close(requestCanceled)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	browser, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil {
		t.Fatal(err)
	}
	if err := page.Navigate(context.Background(), server.URL+"/parent"); err != nil {
		t.Fatalf("navigate parent: %v", err)
	}
	outer := page.MainFrame().Children()[0]
	if err := outer.Navigate(context.Background(), server.URL+"/outer-first"); err != nil {
		t.Fatalf("initial outer navigation: %v", err)
	}
	inner := outer.Children()[0]
	if err := inner.Navigate(context.Background(), server.URL+"/inner-first"); err != nil {
		t.Fatalf("initial inner navigation: %v", err)
	}
	grandchildren := inner.Children()
	if len(grandchildren) != 1 {
		t.Fatalf("inner child count = %d, want one grandchild Frame", len(grandchildren))
	}
	grandchild := grandchildren[0]
	if err := grandchild.Navigate(context.Background(), server.URL+"/grandchild-stable"); err != nil {
		t.Fatalf("initial grandchild navigation: %v", err)
	}
	stableDocument, stableURL := grandchild.Document(), grandchild.URL()
	stableSession := grandchild.parserSession
	if stableDocument == nil || stableSession == nil || stableSession.owner == nil || grandchild.runtimeCancel == nil {
		t.Fatal("grandchild did not retain its committed Document and Runtime")
	}
	stableOwnerDone := stableSession.owner.done

	navigationResult := make(chan error, 1)
	go func() {
		navigationResult <- grandchild.Navigate(context.Background(), server.URL+"/slow")
	}()
	select {
	case <-started:
	case <-time.After(2 * time.Second):
		t.Fatal("grandchild in-flight navigation request did not start")
	}

	if err := outer.Navigate(context.Background(), server.URL+"/outer-second"); err != nil {
		t.Fatalf("replacement outer navigation: %v", err)
	}
	if !inner.IsDetached() || !grandchild.IsDetached() {
		t.Fatal("replacing the outer Document did not detach every old descendant Frame")
	}
	select {
	case err := <-navigationResult:
		if err == nil {
			t.Fatal("grandchild navigation succeeded after its top-level ancestor committed a replacement Document")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("top-level ancestor replacement did not cancel grandchild navigation")
	}
	select {
	case <-requestCanceled:
	case <-time.After(2 * time.Second):
		t.Fatal("top-level ancestor replacement did not cancel grandchild request context")
	}
	select {
	case <-stableOwnerDone:
	case <-time.After(2 * time.Second):
		t.Fatal("top-level ancestor replacement did not retire grandchild Runtime owner")
	}
	if grandchild.parserSession != nil || grandchild.runtimeCancel != nil {
		t.Fatal("detached grandchild retained its committed parser Runtime")
	}
	if grandchild.Document() != stableDocument || grandchild.URL() != stableURL {
		t.Fatal("canceled grandchild navigation changed its last committed Document or URL snapshot")
	}
	if outer.URL() != server.URL+"/outer-second" {
		t.Fatalf("outer committed URL = %q, want replacement URL", outer.URL())
	}
	if outer.Parent() != page.MainFrame() || inner.Parent() != nil || grandchild.Parent() != nil {
		t.Fatal("Frame parent links are inconsistent after ancestor Document replacement")
	}
	children := outer.Children()
	if len(children) != 1 || children[0] == inner {
		t.Fatalf("replacement child count = %d, old inner handle reused = %v", len(children), len(children) == 1 && children[0] == inner)
	}
	if owner := children[0].Element(); owner == nil {
		t.Fatal("replacement child Frame has no owner element")
	} else if id, ok := owner.GetAttribute("id"); !ok || id != "replacement" {
		t.Fatalf("replacement child iframe id = %q, %v; want replacement", id, ok)
	}
}

func TestAncestorFrameRemovalCancelsDeepDescendantNavigation(t *testing.T) {
	started := make(chan struct{})
	requestCanceled := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/parent":
			_, _ = w.Write([]byte(`<html><body><iframe id="outer"></iframe></body></html>`))
		case "/outer":
			_, _ = w.Write([]byte(`<html><body><iframe id="inner"></iframe></body></html>`))
		case "/inner":
			_, _ = w.Write([]byte(`<html><body><iframe id="grandchild"></iframe></body></html>`))
		case "/grandchild-stable":
			_, _ = w.Write([]byte("<html><body>stable grandchild</body></html>"))
		case "/slow":
			close(started)
			<-r.Context().Done()
			close(requestCanceled)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	browser, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil {
		t.Fatal(err)
	}
	if err := page.Navigate(context.Background(), server.URL+"/parent"); err != nil {
		t.Fatalf("navigate parent: %v", err)
	}
	outer := page.MainFrame().Children()[0]
	if err := outer.Navigate(context.Background(), server.URL+"/outer"); err != nil {
		t.Fatalf("navigate outer: %v", err)
	}
	inner := outer.Children()[0]
	if err := inner.Navigate(context.Background(), server.URL+"/inner"); err != nil {
		t.Fatalf("navigate inner: %v", err)
	}
	grandchildren := inner.Children()
	if len(grandchildren) != 1 {
		t.Fatalf("inner child count = %d, want one grandchild Frame", len(grandchildren))
	}
	grandchild := grandchildren[0]
	if err := grandchild.Navigate(context.Background(), server.URL+"/grandchild-stable"); err != nil {
		t.Fatalf("initial grandchild navigation: %v", err)
	}
	stableDocument, stableURL := grandchild.Document(), grandchild.URL()
	stableSession := grandchild.parserSession
	if stableDocument == nil || stableSession == nil || stableSession.owner == nil || grandchild.runtimeCancel == nil {
		t.Fatal("grandchild did not retain its committed Document and Runtime")
	}
	stableOwnerDone := stableSession.owner.done

	navigationResult := make(chan error, 1)
	go func() {
		navigationResult <- grandchild.Navigate(context.Background(), server.URL+"/slow")
	}()
	select {
	case <-started:
	case <-time.After(2 * time.Second):
		t.Fatal("grandchild in-flight navigation request did not start")
	}

	if err := page.Document().QuerySelector("body").RemoveChild(outer.Element()); err != nil {
		t.Fatalf("remove top-level ancestor iframe: %v", err)
	}
	if !outer.IsDetached() || !inner.IsDetached() || !grandchild.IsDetached() {
		t.Fatal("removing top-level ancestor did not detach the complete three-level Frame subtree")
	}
	select {
	case err := <-navigationResult:
		if err == nil {
			t.Fatal("grandchild navigation succeeded after its top-level ancestor was detached")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("top-level ancestor removal did not cancel grandchild navigation")
	}
	select {
	case <-requestCanceled:
	case <-time.After(2 * time.Second):
		t.Fatal("top-level ancestor removal did not cancel grandchild request context")
	}
	select {
	case <-stableOwnerDone:
	case <-time.After(2 * time.Second):
		t.Fatal("top-level ancestor removal did not retire grandchild Runtime owner")
	}
	if grandchild.parserSession != nil || grandchild.runtimeCancel != nil {
		t.Fatal("detached grandchild retained its committed parser Runtime")
	}
	if grandchild.Document() != stableDocument || grandchild.URL() != stableURL {
		t.Fatal("canceled grandchild navigation changed its last committed Document or URL snapshot")
	}
	if outer.Parent() != nil || inner.Parent() != nil || grandchild.Parent() != nil {
		t.Fatal("detached three-level Frame subtree retained parent links")
	}
}

func TestFrameTreeReconciliationDoesNotRequirePageRuntimeLock(t *testing.T) {
	started := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/slow" {
			close(started)
			<-r.Context().Done()
			return
		}
		_, _ = w.Write([]byte("<html><body><iframe></iframe></body></html>"))
	}))
	defer server.Close()
	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }
	if err := page.Navigate(context.Background(), server.URL+"/parent"); err != nil { t.Fatal(err) }
	child := page.MainFrame().Children()[0]
	doc := page.Document()
	body := doc.QuerySelector("body")
	if body == nil { t.Fatal("parent body not found") }

	navigationResult := make(chan error, 1)
	go func() { navigationResult <- child.Navigate(context.Background(), server.URL+"/slow") }()
	select {
	case <-started:
	case <-time.After(2 * time.Second):
		t.Fatal("child navigation did not start")
	}

	// Bypass the public notification queue to isolate the structural observer:
	// the reconciliation and navigation cancellation must not need jsMu.
	page.jsMu.Lock()
	body.node.RemoveChild(child.Element().node)
	page.reconcileFrameTreeAfterDOMMutation(doc)
	page.jsMu.Unlock()

	if !child.IsDetached() { t.Fatal("frame reconciliation did not detach child while jsMu was held") }
	select {
	case err := <-navigationResult:
		if err == nil { t.Fatal("child navigation succeeded after structural detach") }
	case <-time.After(2 * time.Second):
		t.Fatal("structural detach did not cancel child navigation while jsMu was held")
	}
}

func TestChildFrameNavigationSupersedesPreviousAttempt(t *testing.T) {
	slowStarted := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/parent":
			_, _ = w.Write([]byte("<html><body><iframe></iframe></body></html>"))
		case "/slow":
			close(slowStarted)
			<-r.Context().Done()
		case "/fast":
			_, _ = w.Write([]byte("<html><body><p>fast</p></body></html>"))
		}
	}))
	defer server.Close()
	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }
	if err := page.Navigate(context.Background(), server.URL+"/parent"); err != nil { t.Fatal(err) }
	child := page.MainFrame().Children()[0]
	slowResult := make(chan error, 1)
	go func() { slowResult <- child.Navigate(context.Background(), server.URL+"/slow") }()
	select {
	case <-slowStarted:
	case <-time.After(2 * time.Second):
		t.Fatal("slow child navigation did not start")
	}
	if err := child.Navigate(context.Background(), server.URL+"/fast"); err != nil {
		t.Fatalf("replacement child navigation: %v", err)
	}
	select {
	case err := <-slowResult:
		if err == nil { t.Fatal("superseded child navigation unexpectedly succeeded") }
	case <-time.After(2 * time.Second):
		t.Fatal("replacement navigation did not cancel the previous attempt")
	}
	if got := child.URL(); got != server.URL+"/fast" {
		t.Fatalf("committed child URL = %q, want %q", got, server.URL+"/fast")
	}
	if got := child.Document().QuerySelector("p").TextContent(); got != "fast" {
		t.Fatalf("committed child content = %q, want fast", got)
	}
}

// TestChildFrameConcurrentNavigationsDoNotDeadlock stresses the lock handoff
// between a candidate commit and replacement navigation starts on one Frame.
// TestChildFrameNavigationDoesNotCommitSupersededCandidateAfterLateParserExecutorSuccess
// verifies that an executor ignoring cancellation cannot commit an older candidate after a
// newer child navigation has already committed.
// TestChildFrameNavigationDoesNotCommitSupersededCandidateAfterLateParserExecutorError
// verifies that a delayed parser-executor error from an obsolete candidate is
// classified as supersession and cannot disturb the newer committed Runtime.
func TestChildFrameNavigationDoesNotCommitSupersededCandidateAfterLateParserExecutorError(t *testing.T) {
	scriptEntered := make(chan struct{})
	releaseScript := make(chan struct{})
	sentinelErr := errors.New("late stale parser executor failure")
	var executionCalls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/parent":
			_, _ = io.WriteString(w, `<html><body><iframe></iframe></body></html>`)
		case "/stable":
			_, _ = io.WriteString(w, `<html><body><p id="state">stable</p></body></html>`)
		case "/first-candidate":
			_, _ = io.WriteString(w, `<html><body><p id="state">stale candidate</p><script>window.staleCandidate = true</script></body></html>`)
		case "/replacement":
			_, _ = io.WriteString(w, `<html><body><p id="state">replacement</p><script>window.replacementCandidate = true</script></body></html>`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }
	if err := page.Navigate(context.Background(), server.URL+"/parent"); err != nil { t.Fatal(err) }
	child := page.MainFrame().Children()[0]
	if err := child.Navigate(context.Background(), server.URL+"/stable"); err != nil { t.Fatalf("establish stable child context: %v", err) }

	page.pipeline.scriptExecutor = ScriptExecutorFunc(func(ctx context.Context, execution ScriptExecution) error {
		if executionCalls.Add(1) == 1 {
			close(scriptEntered)
			<-releaseScript // Ignore supersession cancellation and fail only after replacement commits.
			return sentinelErr
		}
		return (headlessJSScriptExecutor{}).Execute(ctx, execution)
	})
	firstResult := make(chan error, 1)
	go func() { firstResult <- child.Navigate(context.Background(), server.URL+"/first-candidate") }()
	select {
	case <-scriptEntered:
	case <-time.After(3 * time.Second): t.Fatal("first child candidate did not enter parser-script execution")
	}

	if err := child.Navigate(context.Background(), server.URL+"/replacement"); err != nil { t.Fatalf("replacement child navigation: %v", err) }
	replacementDocument := child.Document()
	replacementSession := child.parserSession
	if replacementDocument == nil || replacementSession == nil || child.runtimeCancel == nil { t.Fatal("replacement child Runtime was not committed") }

	close(releaseScript)
	select {
	case err := <-firstResult:
		if err == nil { t.Fatal("superseded candidate unexpectedly succeeded after late executor error") }
		if errors.Is(err, sentinelErr) { t.Fatalf("late stale executor error escaped instead of supersession classification: %v", err) }
	case <-time.After(3 * time.Second): t.Fatal("superseded parser-script execution did not finish after release")
	}
	if got := executionCalls.Load(); got != 2 { t.Fatalf("parser script executor calls = %d, want 2", got) }
	if child.Document() != replacementDocument || child.URL() != server.URL+"/replacement" { t.Fatal("late stale executor error replaced the newer committed Document or URL") }
	if child.parserSession != replacementSession || child.runtimeCancel == nil { t.Fatal("late stale executor error replaced the newer committed Runtime") }
	if got := child.Document().GetElementByID("state"); got == nil || got.TextContent() != "replacement" { t.Fatal("newer replacement Document was mutated by the stale candidate") }
}

func TestChildFrameNavigationDoesNotCommitSupersededCandidateAfterLateParserExecutorSuccess(t *testing.T) {
	scriptEntered := make(chan struct{})
	releaseScript := make(chan struct{})
	var executionCalls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/parent":
			_, _ = io.WriteString(w, `<html><body><iframe></iframe></body></html>`)
		case "/stable":
			_, _ = io.WriteString(w, `<html><body><p id="state">stable</p></body></html>`)
		case "/first-candidate":
			_, _ = io.WriteString(w, `<html><body><p id="state">stale candidate</p><script>window.staleCandidate = true</script></body></html>`)
		case "/replacement":
			_, _ = io.WriteString(w, `<html><body><p id="state">replacement</p><script>window.replacementCandidate = true</script></body></html>`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }
	if err := page.Navigate(context.Background(), server.URL+"/parent"); err != nil { t.Fatal(err) }
	child := page.MainFrame().Children()[0]
	if err := child.Navigate(context.Background(), server.URL+"/stable"); err != nil { t.Fatalf("establish stable child context: %v", err) }
	stableDocument := child.Document()

	page.pipeline.scriptExecutor = ScriptExecutorFunc(func(ctx context.Context, execution ScriptExecution) error {
		if executionCalls.Add(1) == 1 {
			close(scriptEntered)
			<-releaseScript // Ignore the superseded candidate's cancellation and return success late.
			return nil
		}
		return (headlessJSScriptExecutor{}).Execute(ctx, execution)
	})
	firstResult := make(chan error, 1)
	go func() { firstResult <- child.Navigate(context.Background(), server.URL+"/first-candidate") }()
	select {
	case <-scriptEntered:
	case <-time.After(3 * time.Second): t.Fatal("first child candidate did not enter parser-script execution")
	}

	if err := child.Navigate(context.Background(), server.URL+"/replacement"); err != nil { t.Fatalf("replacement child navigation: %v", err) }
	replacementDocument := child.Document()
	replacementSession := child.parserSession
	if replacementDocument == nil || replacementSession == nil || child.runtimeCancel == nil { t.Fatal("replacement child Runtime was not committed") }
	if replacementDocument == stableDocument { t.Fatal("replacement navigation did not replace the stable Document") }

	close(releaseScript)
	select {
	case err := <-firstResult:
		if err == nil { t.Fatal("superseded candidate unexpectedly succeeded after late executor return") }
	case <-time.After(3 * time.Second): t.Fatal("superseded parser-script execution did not finish after release")
	}
	if got := executionCalls.Load(); got != 2 { t.Fatalf("parser script executor calls = %d, want 2", got) }
	if child.Document() != replacementDocument || child.URL() != server.URL+"/replacement" { t.Fatal("late stale candidate replaced the newer committed Document or URL") }
	if child.parserSession != replacementSession || child.runtimeCancel == nil { t.Fatal("late stale candidate replaced the newer committed Runtime") }
	if got := child.Document().GetElementByID("state"); got == nil || got.TextContent() != "replacement" { t.Fatal("newer replacement Document was mutated by the stale candidate") }
}
func TestChildFrameNavigationSupersedesCandidateDuringScriptExecution(t *testing.T) {
	scriptEntered := make(chan struct{})
	var executionCalls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/parent":
			_, _ = io.WriteString(w, `<html><body><iframe></iframe></body></html>`)
		case "/stable":
			_, _ = io.WriteString(w, `<html><body><p id="state">stable</p></body></html>`)
		case "/first-candidate":
			_, _ = io.WriteString(w, `<html><body><p id="state">stale candidate</p><script>window.staleCandidate = true</script></body></html>`)
		case "/replacement":
			_, _ = io.WriteString(w, `<html><body><p id="state">replacement</p><script>window.replacementCandidate = true</script></body></html>`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	browser, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil {
		t.Fatal(err)
	}
	if err := page.Navigate(context.Background(), server.URL+"/parent"); err != nil {
		t.Fatal(err)
	}
	child := page.MainFrame().Children()[0]
	if err := child.Navigate(context.Background(), server.URL+"/stable"); err != nil {
		t.Fatalf("establish stable child context: %v", err)
	}

	page.pipeline.scriptExecutor = ScriptExecutorFunc(func(ctx context.Context, execution ScriptExecution) error {
		if executionCalls.Add(1) == 1 {
			close(scriptEntered)
			<-ctx.Done()
			return ctx.Err()
		}
		return (headlessJSScriptExecutor{}).Execute(ctx, execution)
	})

	firstResult := make(chan error, 1)
	go func() {
		firstResult <- child.Navigate(context.Background(), server.URL+"/first-candidate")
	}()
	select {
	case <-scriptEntered:
	case <-time.After(3 * time.Second):
		t.Fatal("first child candidate did not enter parser-script execution")
	}

	if err := child.Navigate(context.Background(), server.URL+"/replacement"); err != nil {
		t.Fatalf("replacement child navigation: %v", err)
	}
	select {
	case err := <-firstResult:
		if err == nil {
			t.Fatal("superseded candidate unexpectedly succeeded")
		}
	case <-time.After(3 * time.Second):
		t.Fatal("superseded parser-script execution did not stop")
	}
	if got := executionCalls.Load(); got != 2 {
		t.Fatalf("parser script executor calls = %d, want 2", got)
	}
	if got := child.URL(); got != server.URL+"/replacement" {
		t.Fatalf("committed child URL = %q, want replacement URL", got)
	}
	if got := child.Document().GetElementByID("state"); got == nil || got.TextContent() != "replacement" {
		t.Fatal("superseded candidate replaced the committed replacement Document")
	}
	if child.parserSession == nil || child.runtimeCancel == nil {
		t.Fatal("replacement child Runtime was not committed")
	}
}

// TestAncestorFrameReplacementCancelsDescendantParserScriptExecution verifies
// that detaching a descendant while its parser-blocking script is executing
// cancels the candidate before it can commit or retain a Runtime.
// TestAncestorFrameReplacementDoesNotCommitDescendantCandidateAfterParserScriptIgnoresCancellation
// verifies a late successful executor return cannot revive a detached descendant candidate.
func TestAncestorFrameReplacementDoesNotCommitDescendantCandidateAfterParserScriptIgnoresCancellation(t *testing.T) {
	scriptEntered := make(chan struct{})
	releaseScript := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/parent":
			_, _ = io.WriteString(w, "<html><body><iframe></iframe></body></html>")
		case "/outer":
			_, _ = io.WriteString(w, "<html><body><iframe></iframe></body></html>")
		case "/outer-replacement":
			_, _ = io.WriteString(w, "<html><body><p>replacement ancestor</p></body></html>")
		case "/stable":
			_, _ = io.WriteString(w, "<html><body><p>stable descendant</p></body></html>")
		case "/candidate":
			_, _ = io.WriteString(w, "<html><body><script>window.stale = true</script><p>stale descendant</p></body></html>")
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }
	if err := page.Navigate(context.Background(), server.URL+"/parent"); err != nil { t.Fatal(err) }
	outer := page.MainFrame().Children()[0]
	if err := outer.Navigate(context.Background(), server.URL+"/outer"); err != nil { t.Fatal(err) }
	descendant := outer.Children()[0]
	if err := descendant.Navigate(context.Background(), server.URL+"/stable"); err != nil { t.Fatal(err) }
	stableDocument, stableURL := descendant.Document(), descendant.URL()

	page.pipeline.scriptExecutor = ScriptExecutorFunc(func(context.Context, ScriptExecution) error {
		close(scriptEntered)
		<-releaseScript // Deliberately ignore the detached navigation's cancellation.
		return nil
	})
	descendantResult := make(chan error, 1)
	go func() { descendantResult <- descendant.Navigate(context.Background(), server.URL+"/candidate") }()
	select {
	case <-scriptEntered:
	case <-time.After(3 * time.Second): t.Fatal("descendant candidate did not enter parser-script execution")
	}

	if err := outer.Navigate(context.Background(), server.URL+"/outer-replacement"); err != nil {
		t.Fatalf("replacement ancestor Navigate: %v", err)
	}
	if !descendant.IsDetached() { t.Fatal("ancestor replacement did not detach the descendant Frame") }
	close(releaseScript)
	select {
	case err := <-descendantResult:
		if err == nil { t.Fatal("late successful parser executor allowed detached descendant candidate to commit") }
	case <-time.After(3 * time.Second): t.Fatal("descendant navigation did not exit after parser executor was released")
	}
	if descendant.Document() != stableDocument || descendant.URL() != stableURL {
		t.Fatal("late parser executor success replaced the detached descendant's committed snapshot")
	}
	if descendant.parserSession != nil || descendant.runtimeCancel != nil {
		t.Fatal("detached descendant retained candidate parser Runtime state")
	}
}
func TestAncestorFrameReplacementCancelsDescendantParserScriptExecution(t *testing.T) {
	scriptEntered := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/parent":
			_, _ = io.WriteString(w, "<html><body><iframe></iframe></body></html>")
		case "/outer":
			_, _ = io.WriteString(w, "<html><body><iframe></iframe></body></html>")
		case "/outer-replacement":
			_, _ = io.WriteString(w, "<html><body><p>replacement ancestor</p></body></html>")
		case "/stable":
			_, _ = io.WriteString(w, "<html><body><p>stable descendant</p></body></html>")
		case "/candidate":
			_, _ = io.WriteString(w, "<html><body><p>stale descendant</p><script>window.stale = true</script></body></html>")
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	browser, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil {
		t.Fatal(err)
	}
	if err := page.Navigate(context.Background(), server.URL+"/parent"); err != nil {
		t.Fatalf("parent Navigate: %v", err)
	}
	outer := page.MainFrame().Children()[0]
	if err := outer.Navigate(context.Background(), server.URL+"/outer"); err != nil {
		t.Fatalf("outer Navigate: %v", err)
	}
	descendant := outer.Children()[0]
	if err := descendant.Navigate(context.Background(), server.URL+"/stable"); err != nil {
		t.Fatalf("stable descendant Navigate: %v", err)
	}
	stableDocument, stableURL := descendant.Document(), descendant.URL()

	page.pipeline.scriptExecutor = ScriptExecutorFunc(func(ctx context.Context, _ ScriptExecution) error {
		close(scriptEntered)
		<-ctx.Done()
		return ctx.Err()
	})
	descendantResult := make(chan error, 1)
	go func() {
		descendantResult <- descendant.Navigate(context.Background(), server.URL+"/candidate")
	}()
	select {
	case <-scriptEntered:
	case <-time.After(3 * time.Second):
		t.Fatal("descendant candidate did not enter parser-script execution")
	}

	if err := outer.Navigate(context.Background(), server.URL+"/outer-replacement"); err != nil {
		t.Fatalf("replacement ancestor Navigate: %v", err)
	}
	select {
	case err := <-descendantResult:
		if err == nil {
			t.Fatal("descendant navigation succeeded after its ancestor replaced the Document")
		}
	case <-time.After(3 * time.Second):
		t.Fatal("ancestor replacement did not cancel descendant parser-script execution")
	}
	if !descendant.IsDetached() {
		t.Fatal("descendant Frame remained attached after ancestor replacement")
	}
	if descendant.Document() != stableDocument || descendant.URL() != stableURL {
		t.Fatal("detached descendant candidate changed the previously committed snapshot")
	}
	if descendant.parserSession != nil || descendant.runtimeCancel != nil {
		t.Fatal("detached descendant retained a parser Runtime")
	}
}

// TestCanceledAncestorNavigationPreservesDescendantParserScriptExecution verifies
// that an uncommitted ancestor candidate cannot cancel a descendant navigation.
// TestCanceledAncestorNavigationPreservesDescendantParserScriptExecutionAfterLateExecutorSuccess
// verifies an executor that returns success after ancestor cancellation cannot be mistaken for
// a canceled descendant navigation: the two candidates have independent lifetimes.
// TestCanceledAncestorNavigationPreservesDescendantRuntimeAfterLateParserScriptError
// verifies that an executor error arriving after an unrelated ancestor candidate is canceled
// leaves the descendant's previously committed Document and Runtime untouched.
func TestCanceledAncestorNavigationPreservesDescendantRuntimeAfterLateParserScriptError(t *testing.T) {
	ancestorStarted := make(chan struct{})
	ancestorCanceled := make(chan struct{})
	scriptEntered := make(chan struct{})
	releaseScript := make(chan struct{})
	scriptErr := errors.New("late descendant parser script failure")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/parent":
			_, _ = io.WriteString(w, "<html><body><iframe></iframe></body></html>")
		case "/outer":
			_, _ = io.WriteString(w, "<html><body><iframe></iframe></body></html>")
		case "/stable":
			_, _ = io.WriteString(w, "<html><body><p id='state'>stable descendant</p></body></html>")
		case "/ancestor-candidate":
			close(ancestorStarted)
			<-r.Context().Done()
			close(ancestorCanceled)
		case "/descendant-candidate":
			_, _ = io.WriteString(w, "<html><body><p id='state'>uncommitted descendant</p><script>window.candidateScriptRan = true</script></body></html>")
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }
	if err := page.Navigate(context.Background(), server.URL+"/parent"); err != nil { t.Fatal(err) }
	outer := page.MainFrame().Children()[0]
	if err := outer.Navigate(context.Background(), server.URL+"/outer"); err != nil { t.Fatal(err) }
	descendant := outer.Children()[0]
	if err := descendant.Navigate(context.Background(), server.URL+"/stable"); err != nil { t.Fatal(err) }
	stableDocument, stableURL := descendant.Document(), descendant.URL()
	stableSession := descendant.parserSession
	if stableDocument == nil || stableSession == nil || descendant.runtimeCancel == nil { t.Fatal("descendant did not retain its committed Document and Runtime") }
	ancestorDocument, ancestorURL := outer.Document(), outer.URL()

	ancestorContext, cancelAncestor := context.WithCancel(context.Background())
	defer cancelAncestor()
	ancestorResult := make(chan error, 1)
	go func() { ancestorResult <- outer.Navigate(ancestorContext, server.URL+"/ancestor-candidate") }()
	select {
	case <-ancestorStarted:
	case <-time.After(3 * time.Second): t.Fatal("ancestor candidate request did not start")
	}

	page.pipeline.scriptExecutor = ScriptExecutorFunc(func(context.Context, ScriptExecution) error {
		close(scriptEntered)
		<-releaseScript // Ignore cancellation; surface the executor error only after release.
		return scriptErr
	})
	descendantResult := make(chan error, 1)
	go func() { descendantResult <- descendant.Navigate(context.Background(), server.URL+"/descendant-candidate") }()
	select {
	case <-scriptEntered:
	case <-time.After(3 * time.Second): t.Fatal("descendant candidate did not enter parser-script execution")
	}

	cancelAncestor()
	select {
	case err := <-ancestorResult:
		if !errors.Is(err, context.Canceled) { t.Fatalf("ancestor navigation error = %v, want context.Canceled", err) }
	case <-time.After(3 * time.Second): t.Fatal("canceled ancestor navigation did not return")
	}
	select {
	case <-ancestorCanceled:
	case <-time.After(3 * time.Second): t.Fatal("ancestor request did not observe cancellation")
	}
	if outer.IsDetached() || descendant.IsDetached() { t.Fatal("canceling the ancestor candidate detached an existing Frame") }
	if outer.Document() != ancestorDocument || outer.URL() != ancestorURL { t.Fatal("canceled ancestor candidate changed the committed ancestor snapshot") }

	close(releaseScript)
	select {
	case err := <-descendantResult:
		if !errors.Is(err, scriptErr) { t.Fatalf("descendant navigation error = %v, want late parser script error %v", err, scriptErr) }
	case <-time.After(3 * time.Second): t.Fatal("descendant navigation did not finish after late executor error")
	}
	if descendant.IsDetached() || descendant.Parent() != outer { t.Fatal("descendant Frame detached after ancestor cancellation") }
	if descendant.Document() != stableDocument || descendant.URL() != stableURL { t.Fatal("failed late candidate replaced the committed descendant Document or URL") }
	if descendant.parserSession != stableSession || descendant.runtimeCancel == nil { t.Fatal("failed late candidate replaced the committed descendant Runtime") }
	if got := stableDocument.GetElementByID("state"); got == nil || got.TextContent() != "stable descendant" { t.Fatal("committed descendant Document was mutated by the failed candidate") }
}
func TestCanceledAncestorNavigationPreservesDescendantParserScriptExecutionAfterLateExecutorSuccess(t *testing.T) {
	ancestorStarted := make(chan struct{})
	ancestorCanceled := make(chan struct{})
	scriptEntered := make(chan struct{})
	releaseScript := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/parent":
			_, _ = io.WriteString(w, "<html><body><iframe></iframe></body></html>")
		case "/outer":
			_, _ = io.WriteString(w, "<html><body><iframe></iframe></body></html>")
		case "/ancestor-candidate":
			close(ancestorStarted)
			<-r.Context().Done()
			close(ancestorCanceled)
		case "/descendant-candidate":
			_, _ = io.WriteString(w, "<html><body><p id='state'>late descendant candidate</p><script>window.descendantScriptRan = true</script></body></html>")
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }
	if err := page.Navigate(context.Background(), server.URL+"/parent"); err != nil { t.Fatal(err) }
	outer := page.MainFrame().Children()[0]
	if err := outer.Navigate(context.Background(), server.URL+"/outer"); err != nil { t.Fatal(err) }
	descendant := outer.Children()[0]
	stableDocument, stableURL := outer.Document(), outer.URL()

	ancestorContext, cancelAncestor := context.WithCancel(context.Background())
	defer cancelAncestor()
	ancestorResult := make(chan error, 1)
	go func() { ancestorResult <- outer.Navigate(ancestorContext, server.URL+"/ancestor-candidate") }()
	select {
	case <-ancestorStarted:
	case <-time.After(3 * time.Second): t.Fatal("ancestor candidate request did not start")
	}

	page.pipeline.scriptExecutor = ScriptExecutorFunc(func(context.Context, ScriptExecution) error {
		close(scriptEntered)
		<-releaseScript // Ignore cancellation and return success after the ancestor is canceled.
		return nil
	})
	descendantResult := make(chan error, 1)
	go func() { descendantResult <- descendant.Navigate(context.Background(), server.URL+"/descendant-candidate") }()
	select {
	case <-scriptEntered:
	case <-time.After(3 * time.Second): t.Fatal("descendant candidate did not enter parser-script execution")
	}

	cancelAncestor()
	select {
	case err := <-ancestorResult:
		if !errors.Is(err, context.Canceled) { t.Fatalf("ancestor navigation error = %v, want context.Canceled", err) }
	case <-time.After(3 * time.Second): t.Fatal("canceled ancestor navigation did not return")
	}
	select {
	case <-ancestorCanceled:
	case <-time.After(3 * time.Second): t.Fatal("ancestor request did not observe cancellation")
	}
	if outer.IsDetached() || descendant.IsDetached() { t.Fatal("canceling the ancestor candidate detached an existing Frame") }
	if outer.Document() != stableDocument || outer.URL() != stableURL { t.Fatal("canceled ancestor candidate changed the committed ancestor snapshot") }

	close(releaseScript)
	select {
	case err := <-descendantResult:
		if err != nil { t.Fatalf("descendant navigation did not survive ancestor cancellation: %v", err) }
	case <-time.After(3 * time.Second): t.Fatal("descendant navigation did not finish after late executor success")
	}
	if descendant.IsDetached() || descendant.Parent() != outer { t.Fatal("descendant Frame detached after ancestor cancellation") }
	if got := descendant.Document().GetElementByID("state"); got == nil || got.TextContent() != "late descendant candidate" {
		t.Fatal("late descendant candidate Document was not committed")
	}
	if descendant.parserSession == nil || descendant.runtimeCancel == nil { t.Fatal("late descendant candidate Runtime was not committed") }
}
func TestCanceledAncestorNavigationPreservesDescendantParserScriptExecution(t *testing.T) {
	ancestorStarted := make(chan struct{})
	ancestorCanceled := make(chan struct{})
	scriptEntered := make(chan struct{})
	releaseScript := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/parent":
			_, _ = io.WriteString(w, "<html><body><iframe></iframe></body></html>")
		case "/outer":
			_, _ = io.WriteString(w, "<html><body><iframe></iframe></body></html>")
		case "/ancestor-candidate":
			close(ancestorStarted)
			<-r.Context().Done()
			close(ancestorCanceled)
		case "/descendant-candidate":
			_, _ = io.WriteString(w, "<html><body><p id='state'>descendant candidate</p><script>window.descendantScriptRan = true</script></body></html>")
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }
	if err := page.Navigate(context.Background(), server.URL+"/parent"); err != nil { t.Fatal(err) }
	outer := page.MainFrame().Children()[0]
	if err := outer.Navigate(context.Background(), server.URL+"/outer"); err != nil { t.Fatal(err) }
	descendant := outer.Children()[0]
	stableDocument, stableURL := outer.Document(), outer.URL()

	ancestorContext, cancelAncestor := context.WithCancel(context.Background())
	defer cancelAncestor()
	ancestorResult := make(chan error, 1)
	go func() { ancestorResult <- outer.Navigate(ancestorContext, server.URL+"/ancestor-candidate") }()
	select {
	case <-ancestorStarted:
	case <-time.After(3 * time.Second): t.Fatal("ancestor candidate request did not start")
	}

	page.pipeline.scriptExecutor = ScriptExecutorFunc(func(ctx context.Context, execution ScriptExecution) error {
		close(scriptEntered)
		select {
		case <-releaseScript:
			return (headlessJSScriptExecutor{}).Execute(ctx, execution)
		case <-ctx.Done():
			return ctx.Err()
		}
	})
	descendantResult := make(chan error, 1)
	go func() { descendantResult <- descendant.Navigate(context.Background(), server.URL+"/descendant-candidate") }()
	select {
	case <-scriptEntered:
	case <-time.After(3 * time.Second): t.Fatal("descendant candidate did not enter parser-script execution")
	}

	cancelAncestor()
	select {
	case err := <-ancestorResult:
		if !errors.Is(err, context.Canceled) { t.Fatalf("ancestor navigation error = %v, want context.Canceled", err) }
	case <-time.After(3 * time.Second): t.Fatal("canceled ancestor navigation did not return")
	}
	select {
	case <-ancestorCanceled:
	case <-time.After(3 * time.Second): t.Fatal("ancestor request did not observe cancellation")
	}
	if outer.IsDetached() || descendant.IsDetached() || descendant.Parent() != outer {
		t.Fatal("canceling the ancestor candidate detached the descendant Frame")
	}
	if outer.Document() != stableDocument || outer.URL() != stableURL {
		t.Fatal("canceled ancestor candidate changed the committed ancestor Document or URL")
	}

	close(releaseScript)
	select {
	case err := <-descendantResult:
		if err != nil { t.Fatalf("descendant navigation did not survive ancestor cancellation: %v", err) }
	case <-time.After(3 * time.Second): t.Fatal("descendant navigation did not finish after script release")
	}
	if descendant.IsDetached() || descendant.Parent() != outer { t.Fatal("descendant Frame detached after ancestor cancellation") }
	if got := descendant.Document().GetElementByID("state"); got == nil || got.TextContent() != "descendant candidate" {
		t.Fatal("descendant candidate Document was not committed")
	}
	if descendant.parserSession == nil || descendant.runtimeCancel == nil { t.Fatal("descendant candidate Runtime was not committed") }
}
func TestChildFrameConcurrentNavigationsDoNotDeadlock(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/parent" {
			_, _ = w.Write([]byte("<html><body><iframe></iframe></body></html>"))
			return
		}
		_, _ = w.Write([]byte("<html><body><p>"+r.URL.Path+"</p></body></html>"))
	}))
	defer server.Close()
	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }
	if err := page.Navigate(context.Background(), server.URL+"/parent"); err != nil { t.Fatal(err) }
	child := page.MainFrame().Children()[0]

	const attempts = 12
	start := make(chan struct{})
	results := make(chan error, attempts)
	for i := 0; i < attempts; i++ {
		go func(index int) {
			<-start
			results <- child.Navigate(context.Background(), fmt.Sprintf("%s/nav/%d", server.URL, index))
		}(i)
	}
	close(start)
	deadline := time.NewTimer(8 * time.Second)
	defer deadline.Stop()
	for i := 0; i < attempts; i++ {
		select {
		case <-results:
		case <-deadline.C:
			t.Fatalf("concurrent child navigations did not finish; completed %d of %d", i, attempts)
		}
	}
	if got := child.URL(); got == "" || got == "about:blank" {
		t.Fatalf("concurrent child navigations did not commit a document: URL = %q", got)
	}
}

func TestChildFrameNavigateCommitsRedirectFinalURL(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/redirect" {
			http.Redirect(w, r, "/final", http.StatusFound)
			return
		}
		if r.URL.Path == "/parent" {
			_, _ = w.Write([]byte("<html><body><iframe></iframe></body></html>"))
			return
		}
		if r.URL.Path != "/final" {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write([]byte("<html><body><p>redirected child</p></body></html>"))
	}))
	defer server.Close()

	browser, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil {
		t.Fatal(err)
	}
	if err := page.Navigate(context.Background(), server.URL+"/parent"); err != nil {
		t.Fatal(err)
	}
	child := page.MainFrame().Children()[0]
	if err := child.Navigate(context.Background(), server.URL+"/redirect"); err != nil {
		t.Fatalf("navigate redirected child: %v", err)
	}
	wantURL := server.URL + "/final"
	if got := child.URL(); got != wantURL {
		t.Fatalf("redirected child URL = %q, want final URL %q", got, wantURL)
	}
	if got := child.Document().QuerySelector("p").TextContent(); got != "redirected child" {
		t.Fatalf("redirected child document text = %q, want redirected child", got)
	}
}

func TestChildFrameNavigateLoadsExternalStylesheets(t *testing.T) {
	var stylesheetRequests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/parent":
			_, _ = w.Write([]byte("<html><body><iframe></iframe></body></html>"))
		case "/child":
			_, _ = w.Write([]byte("<html><head><link rel=\"stylesheet\" href=\"/child.css\"></head><body><p>styled child</p></body></html>"))
		case "/child.css":
			stylesheetRequests.Add(1)
			w.Header().Set("Content-Type", "text/css")
			_, _ = w.Write([]byte("@import url(\"/nested.css\"); p { color: rgb(1, 2, 3); }"))
		case "/nested.css":
			stylesheetRequests.Add(1)
			w.Header().Set("Content-Type", "text/css")
			_, _ = w.Write([]byte("body { background-color: rgb(4, 5, 6); }"))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	browser, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil {
		t.Fatal(err)
	}
	if err := page.Navigate(context.Background(), server.URL+"/parent"); err != nil {
		t.Fatal(err)
	}
	child := page.MainFrame().Children()[0]
	var observedRequests []string
	page.OnRequest(func(request *http.Request, _ *http.Response) {
		if request.URL != nil { observedRequests = append(observedRequests, request.URL.Path) }
	})
	if err := child.Navigate(context.Background(), server.URL+"/child"); err != nil {
		t.Fatalf("navigate child: %v", err)
	}
	if got := stylesheetRequests.Load(); got != 2 {
		t.Fatalf("child stylesheet and @import requests = %d, want 2", got)
	}
	observed := make(map[string]int, len(observedRequests))
	for _, path := range observedRequests { observed[path]++ }
	for _, path := range []string{"/child", "/child.css", "/nested.css"} {
		if observed[path] != 1 {
			t.Fatalf("OnRequest observed %q %d times; all child stylesheet requests: %v", path, observed[path], observedRequests)
		}
	}
	sources, rules, bases := child.Document().stylesheetResourcesSnapshot()
	var found bool
	for node, source := range sources {
		if strings.Contains(source, "rgb(1, 2, 3)") {
			found = true
			if !strings.Contains(source, "rgb(4, 5, 6)") {
				t.Fatal("child stylesheet source does not include its imported stylesheet")
			}
			if len(rules[node]) == 0 {
				t.Fatal("child stylesheet was fetched but no CSS rules were retained")
			}
			if bases[node] == nil || bases[node].String() != server.URL+"/child.css" {
				t.Fatalf("child stylesheet base URL = %v, want %s", bases[node], server.URL+"/child.css")
			}
		}
	}
	if !found {
		t.Fatal("child Document did not retain its external stylesheet source")
	}
}

func TestChildFrameStylesheetImportFailurePreservesCommittedDocumentAndRuntime(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/parent":
			_, _ = io.WriteString(w, `<html><body><iframe></iframe></body></html>`)
		case "/stable":
			_, _ = io.WriteString(w, `<html><head><title>stable child</title></head><body><p id="state">committed</p><script>window.stableChildRuntime = "alive"</script></body></html>`)
		case "/candidate":
			_, _ = io.WriteString(w, `<html><head><link rel="stylesheet" href="/candidate.css"></head><body><p>candidate</p></body></html>`)
		case "/candidate.css":
			_, _ = io.WriteString(w, `@import url("/missing.css"); p { color: red; }`)
		case "/missing.css":
			http.Error(w, "missing imported stylesheet", http.StatusNotFound)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	browser, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil {
		t.Fatal(err)
	}
	if err := page.Navigate(context.Background(), server.URL+"/parent"); err != nil {
		t.Fatal(err)
	}
	child := page.MainFrame().Children()[0]
	if err := child.Navigate(context.Background(), server.URL+"/stable"); err != nil {
		t.Fatalf("establish stable child document: %v", err)
	}
	stableDocument := child.Document()
	stableSession := child.parserSession
	stableURL := child.URL()
	if stableDocument == nil || stableSession == nil || stableSession.owner == nil || child.runtimeCancel == nil {
		t.Fatal("stable child navigation did not commit its Document and Runtime")
	}

	err = child.Navigate(context.Background(), server.URL+"/candidate")
	if err == nil || !strings.Contains(err.Error(), "missing.css") {
		t.Fatalf("child navigation error = %v, want imported stylesheet failure", err)
	}
	if got := child.Document(); got != stableDocument {
		t.Fatal("failed stylesheet-import candidate replaced the committed child Document")
	}
	if got := child.parserSession; got != stableSession {
		t.Fatal("failed stylesheet-import candidate replaced the committed child parser Runtime")
	}
	if got := child.URL(); got != stableURL {
		t.Fatalf("child URL after failed candidate = %q, want committed URL %q", got, stableURL)
	}
	if got := child.Document().GetElementByID("state"); got == nil || got.TextContent() != "committed" {
		t.Fatal("committed child DOM was not preserved after stylesheet import failure")
	}
}

func TestChildFrameNavigateLoadsImagesAndBackgroundImages(t *testing.T) {
	var imageRequests atomic.Int32
	var pngBuffer bytes.Buffer
	if err := png.Encode(&pngBuffer, image.NewRGBA(image.Rect(0, 0, 1, 1))); err != nil {
		t.Fatal(err)
	}
	pngBody := append([]byte(nil), pngBuffer.Bytes()...)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/parent":
			_, _ = w.Write([]byte("<html><body><iframe></iframe></body></html>"))
		case "/child":
			_, _ = w.Write([]byte("<html><head><link rel=\"stylesheet\" href=\"/child.css\"></head><body><img src=\"/inline.png\"><img src=\"/broken.png\"><img src=\"/invalid.png\"><p>background</p></body></html>"))
		case "/child.css":
			w.Header().Set("Content-Type", "text/css")
			_, _ = w.Write([]byte("p { background-image: url('/background.png'); }"))
		case "/inline.png", "/background.png":
			imageRequests.Add(1)
			w.Header().Set("Content-Type", "image/png")
			_, _ = w.Write(pngBody)
		case "/broken.png":
			imageRequests.Add(1)
			http.Error(w, "missing image", http.StatusNotFound)
		case "/invalid.png":
			imageRequests.Add(1)
			w.Header().Set("Content-Type", "image/png")
			_, _ = w.Write([]byte("not a valid PNG"))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	browser, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil {
		t.Fatal(err)
	}
	if err := page.Navigate(context.Background(), server.URL+"/parent"); err != nil {
		t.Fatal(err)
	}
	child := page.MainFrame().Children()[0]
	var observedRequests []string
	page.OnRequest(func(request *http.Request, _ *http.Response) {
		if request.URL != nil { observedRequests = append(observedRequests, request.URL.Path) }
	})
	if err := child.Navigate(context.Background(), server.URL+"/child"); err != nil {
		t.Fatalf("navigate child: %v", err)
	}
	if got := imageRequests.Load(); got != 4 {
		t.Fatalf("child image requests = %d, want 4", got)
	}
	observed := make(map[string]int, len(observedRequests))
	for _, path := range observedRequests { observed[path]++ }
	for _, path := range []string{"/child", "/child.css", "/inline.png", "/broken.png", "/invalid.png", "/background.png"} {
		if observed[path] != 1 {
			t.Fatalf("OnRequest observed %q %d times; all child resource requests: %v", path, observed[path], observedRequests)
		}
	}
	doc := child.Document()
	img := doc.QuerySelector("img")
	paragraph := doc.QuerySelector("p")
	if img == nil || paragraph == nil {
		t.Fatal("child document is missing image or background-image element")
	}
	if decoded := doc.imageResourcesSnapshot()[img.node]; decoded == nil {
		t.Fatal("child inline image was not decoded and retained")
	}
	if decoded := doc.backgroundImageResourcesSnapshot()[paragraph.node]; len(decoded) != 1 {
		t.Fatalf("child background image layers = %d, want 1", len(decoded))
	}
	if got := len(child.Resources()); got != 6 {
		t.Fatalf("child loaded resource snapshots = %d, want document + stylesheet + 4 image responses (6)", got)
	}
	resourceErrors := child.ResourceErrors()
	if len(resourceErrors) != 2 {
		t.Fatalf("child resource errors = %v, want HTTP and decode failures", resourceErrors)
	}
	var sawHTTPFailure, sawDecodeFailure bool
	for _, resourceErr := range resourceErrors {
		sawHTTPFailure = sawHTTPFailure || strings.Contains(resourceErr.Error(), "unexpected HTTP status 404")
		sawDecodeFailure = sawDecodeFailure || strings.Contains(resourceErr.Error(), "decode child frame image")
	}
	if !sawHTTPFailure || !sawDecodeFailure {
		t.Fatalf("child resource errors = %v, want HTTP 404 and image decode failures", resourceErrors)
	}
	if got := doc.QuerySelector("p"); got == nil || got.TextContent() != "background" {
		t.Fatal("recoverable image failures prevented unaffected child document content from committing")
	}
}


// Stage 2737: canceled child CSS imports must not notify observers after their
// owning Frame is detached or the Page is closed.
func TestChildFrameCSSImportObserverSuppressesCanceledDetachedAndClosedLoads(t *testing.T) {
	for _, action := range []string{"detach", "close"} {
		t.Run(action, func(t *testing.T) {
			importStarted := make(chan struct{})
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				switch r.URL.Path {
				case "/parent":
					_, _ = w.Write([]byte("<html><body><iframe></iframe></body></html>"))
				case "/child":
					_, _ = w.Write([]byte("<html><head><link rel=\"stylesheet\" href=\"/child.css\"></head><body>child</body></html>"))
				case "/child.css":
					w.Header().Set("Content-Type", "text/css")
					_, _ = w.Write([]byte("@import url('/nested.css'); p { color: red; }"))
				case "/nested.css":
					close(importStarted)
					<-r.Context().Done()
				default:
					http.NotFound(w, r)
				}
			}))
			defer server.Close()

			browser, err := New()
			if err != nil { t.Fatal(err) }
			defer browser.Close()
			page, err := browser.NewPage()
			if err != nil { t.Fatal(err) }
			if err := page.Navigate(context.Background(), server.URL+"/parent"); err != nil { t.Fatal(err) }
			child := page.MainFrame().Children()[0]

			var observed []string
			page.OnRequest(func(request *http.Request, _ *http.Response) {
				if request.URL != nil { observed = append(observed, request.URL.Path) }
			})
			navigationResult := make(chan error, 1)
			go func() { navigationResult <- child.Navigate(context.Background(), server.URL+"/child") }()
			select {
			case <-importStarted:
			case <-time.After(2 * time.Second):
				t.Fatal("nested child stylesheet import did not start")
			}
			child.navigation.mu.Lock()
			navigationCancelRegistered := child.navigation.cancel != nil
			child.navigation.mu.Unlock()
			if !navigationCancelRegistered {
				t.Fatal("in-flight child navigation has no registered cancellation function")
			}

			switch action {
			case "detach":
				if err := page.Document().QuerySelector("body").RemoveChild(child.Element()); err != nil {
					t.Fatalf("detach child frame: %v", err)
				}
				if !child.IsDetached() {
					t.Fatal("child frame remained attached after its iframe element was removed")
				}
			case "close":
				if err := page.Close(); err != nil { t.Fatalf("close page: %v", err) }
			}
			select {
			case err := <-navigationResult:
				if err == nil { t.Fatal("child navigation succeeded after its import was canceled") }
			case <-time.After(2 * time.Second):
				t.Fatal("canceling child import did not unblock navigation")
			}
			for _, path := range observed {
				if path == "/nested.css" {
					t.Fatalf("canceled nested import was delivered to OnRequest: %v", observed)
				}
			}
		})
	}
}


// Stage 2779: detaching a child frame from an observer must stop the current callback batch.
func TestChildFrameDetachFromOnRequestStopsDispatch(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/parent":
			_, _ = io.WriteString(w, "<html><body><iframe></iframe></body></html>")
		case "/child":
			_, _ = io.WriteString(w, "<html><body>child</body></html>")
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }
	if err := page.Navigate(context.Background(), server.URL+"/parent"); err != nil {
		t.Fatalf("parent Navigate: %v", err)
	}
	child := page.MainFrame().Children()[0]
	first, second := 0, 0
	page.OnRequest(func(request *http.Request, _ *http.Response) {
		if request.URL == nil || request.URL.Path != "/child" { return }
		first++
		if err := page.Document().QuerySelector("body").RemoveChild(child.Element()); err != nil {
			t.Errorf("detach child frame from OnRequest callback: %v", err)
		}
	})
	page.OnRequest(func(request *http.Request, _ *http.Response) {
		if request.URL != nil && request.URL.Path == "/child" { second++ }
	})
	err = child.Navigate(context.Background(), server.URL+"/child")
	if err == nil {
		t.Fatal("child navigation succeeded after its frame was detached from OnRequest")
	}
	if !child.IsDetached() {
		t.Fatal("child frame was not marked detached")
	}
	if first != 1 || second != 0 {
		t.Fatalf("child OnRequest callbacks = (%d, %d), want (1, 0)", first, second)
	}
}

// Stage 2780: a child navigation started reentrantly by an observer supersedes the old dispatch.
// TestChildFrameNavigationClassifiesCancellationDuringCSSImportParsing verifies
// cancellation inside a stylesheet parser is reported as navigation supersession.
func TestChildFrameNavigationClassifiesCancellationDuringCSSImportParsing(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/parent":
			_, _ = w.Write([]byte("<html><body><iframe></iframe></body></html>"))
		case "/child":
			_, _ = w.Write([]byte("<html><head><link rel=\"stylesheet\" href=\"/root.css\"></head><body>old</body></html>"))
		case "/root.css":
			w.Header().Set("Content-Type", "text/css")
			_, _ = w.Write([]byte("@import url(\"/nested.css\"); p { color: red; }"))
		case "/nested.css":
			w.Header().Set("Content-Type", "text/css")
			_, _ = w.Write([]byte("p { color: blue; }"))
		case "/replacement":
			_, _ = w.Write([]byte("<html><body><p>replacement</p></body></html>"))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }
	if err := page.Navigate(context.Background(), server.URL+"/parent"); err != nil {
		t.Fatalf("navigate parent: %v", err)
	}
	child := page.MainFrame().Children()[0]
	var replacementErr error
	page.pipeline.stylesheetProcessor = &cancelOnSecondStylesheetParse{
		onSecondParse: func() { replacementErr = child.Navigate(context.Background(), server.URL+"/replacement") },
	}

	oldErr := child.Navigate(context.Background(), server.URL+"/child")
	if replacementErr != nil { t.Fatalf("replacement child navigation: %v", replacementErr) }
	if oldErr == nil || !strings.Contains(oldErr.Error(), "superseded by a newer navigation") {
		t.Fatalf("old child navigation error = %v, want superseded navigation error", oldErr)
	}
	if got := child.Document().QuerySelector("p").TextContent(); got != "replacement" {
		t.Fatalf("committed child content = %q, want replacement", got)
	}
}
func TestChildFrameNavigationFromOnRequestSupersedesDispatch(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/parent":
			_, _ = io.WriteString(w, "<html><body><iframe></iframe></body></html>")
		case "/old":
			_, _ = io.WriteString(w, "<html><body>old</body></html>")
		case "/replacement":
			_, _ = io.WriteString(w, "<html><body>replacement</body></html>")
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }
	if err := page.Navigate(context.Background(), server.URL+"/parent"); err != nil {
		t.Fatalf("parent Navigate: %v", err)
	}
	child := page.MainFrame().Children()[0]
	firstOld, secondOld, replacementSeen := 0, 0, 0
	page.OnRequest(func(request *http.Request, _ *http.Response) {
		if request.URL == nil { return }
		switch request.URL.Path {
		case "/old":
			firstOld++
			if err := child.Navigate(context.Background(), server.URL+"/replacement"); err != nil {
				t.Errorf("replacement navigation from OnRequest: %v", err)
			}
		case "/replacement":
			replacementSeen++
		}
	})
	page.OnRequest(func(request *http.Request, _ *http.Response) {
		if request.URL != nil && request.URL.Path == "/old" { secondOld++ }
	})
	oldErr := child.Navigate(context.Background(), server.URL+"/old")
	if oldErr == nil {
		t.Fatal("original child navigation succeeded after reentrant replacement")
	}
	if firstOld != 1 || secondOld != 0 || replacementSeen != 1 {
		t.Fatalf("observer counts old-first=%d old-second=%d replacement=%d, want 1, 0, 1", firstOld, secondOld, replacementSeen)
	}
	if got := child.URL(); got != server.URL+"/replacement" {
		t.Fatalf("committed child URL = %q, want replacement URL", got)
	}
	if got := child.Document().QuerySelector("body").TextContent(); got != "replacement" {
		t.Fatalf("committed child content = %q, want replacement", got)
	}
}

// Stage 2781: a child navigation started from OnRequestError supersedes the old error dispatch.
// TestChildFrameNavigationFromScriptResourceObserverSupersedesDispatch verifies
// cancellation during parser-blocking script preparation preserves navigation sequence semantics.
// TestChildFrameNavigationClassifiesCancellationWhenDocumentParserReturnsEmpty verifies
// context cancellation wins over an empty-document result from an in-flight parser.
// TestChildFrameNavigationDoesNotCommitWhenContextCancelsAfterLastParserScript
// verifies cancellation is checked at the final pre-commit boundary.
func TestChildFrameNavigationDoesNotCommitWhenContextCancelsAfterLastParserScript(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/parent":
			_, _ = io.WriteString(w, "<html><body><iframe></iframe></body></html>")
		case "/old":
			_, _ = io.WriteString(w, "<html><body><script>window.finished = true;</script><p>old</p></body></html>")
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }
	if err := page.Navigate(context.Background(), server.URL+"/parent"); err != nil {
		t.Fatalf("parent Navigate: %v", err)
	}
	child := page.MainFrame().Children()[0]
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	page.pipeline.scriptExecutor = ScriptExecutorFunc(func(context.Context, ScriptExecution) error {
		cancel()
		return nil
	})
	err = child.Navigate(ctx, server.URL+"/old")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("child Navigate error = %v, want context.Canceled", err)
	}
	if got := child.URL(); got != "about:blank" {
		t.Fatalf("child URL after canceled pre-commit navigation = %q, want about:blank", got)
	}
	if got := child.Document().QuerySelector("p"); got != nil {
		t.Fatalf("canceled candidate document was committed: %v", got.TextContent())
	}
}

func TestChildFrameNavigationClassifiesCancellationWhenDocumentParserReturnsEmpty(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/parent":
			_, _ = io.WriteString(w, "<html><body><iframe></iframe></body></html>")
		case "/replacement":
			_, _ = io.WriteString(w, "<html><body><p>replacement</p></body></html>")
		case "/old":
			_, _ = io.WriteString(w, "<html><body><p>old</p></body></html>")
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }
	if err := page.Navigate(context.Background(), server.URL+"/parent"); err != nil {
		t.Fatalf("parent Navigate: %v", err)
	}
	child := page.MainFrame().Children()[0]
	var replacementErr error
	var parseCalls int
	page.pipeline.documentParser = HTMLDocumentParserFunc(func(ctx context.Context, reader io.Reader) (*Document, error) {
		parseCalls++
		if parseCalls == 1 {
			replacementErr = child.Navigate(context.Background(), server.URL+"/replacement")
			return nil, nil
		}
		return (html5DocumentParser{}).Parse(ctx, reader)
	})
	oldErr := child.Navigate(context.Background(), server.URL+"/old")
	if replacementErr != nil { t.Fatalf("replacement navigation from document parser: %v", replacementErr) }
	if oldErr == nil || !strings.Contains(oldErr.Error(), "frame navigation superseded by a newer navigation") {
		t.Fatalf("old child navigation error = %v, want superseded navigation error", oldErr)
	}
	if got := child.Document().QuerySelector("p").TextContent(); got != "replacement" {
		t.Fatalf("committed child content = %q, want replacement", got)
	}
}
func TestChildFrameNavigationFromScriptResourceObserverSupersedesDispatch(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/parent":
			_, _ = io.WriteString(w, "<html><body><iframe></iframe></body></html>")
		case "/old":
			_, _ = io.WriteString(w, `<html><body><script src="/script.js"></script><p>old</p></body></html>`)
		case "/script.js":
			w.Header().Set("Content-Type", "application/javascript")
			_, _ = io.WriteString(w, `window.scriptLoaded = true;`)
		case "/replacement":
			_, _ = io.WriteString(w, "<html><body><p>replacement</p></body></html>")
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }
	if err := page.Navigate(context.Background(), server.URL+"/parent"); err != nil {
		t.Fatalf("parent Navigate: %v", err)
	}
	child := page.MainFrame().Children()[0]
	var replacementErr error
	page.OnRequest(func(request *http.Request, _ *http.Response) {
		if request.URL != nil && request.URL.Path == "/script.js" {
			replacementErr = child.Navigate(context.Background(), server.URL+"/replacement")
		}
	})
	oldErr := child.Navigate(context.Background(), server.URL+"/old")
	if replacementErr != nil { t.Fatalf("replacement navigation from script request observer: %v", replacementErr) }
	if oldErr == nil || !strings.Contains(oldErr.Error(), "frame navigation superseded by a newer navigation") {
		t.Fatalf("old child navigation error = %v, want frame navigation superseded error", oldErr)
	}
	if got := child.URL(); got != server.URL+"/replacement" {
		t.Fatalf("committed child URL = %q, want replacement URL", got)
	}
	if got := child.Document().QuerySelector("p").TextContent(); got != "replacement" {
		t.Fatalf("committed child content = %q, want replacement", got)
	}
}
func TestChildFrameNavigationFromOnRequestErrorSupersedesDispatch(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/parent":
			_, _ = io.WriteString(w, "<html><body><iframe></iframe></body></html>")
		case "/old":
			_, _ = io.WriteString(w, "<html><body>old</body></html>")
		case "/replacement":
			_, _ = io.WriteString(w, "<html><body>replacement</body></html>")
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }
	if err := page.Navigate(context.Background(), server.URL+"/parent"); err != nil {
		t.Fatalf("parent Navigate: %v", err)
	}
	child := page.MainFrame().Children()[0]
	var events []string
	var replacementErr error
	page.OnRequest(func(request *http.Request, _ *http.Response) {
		if request.URL == nil { return }
		events = append(events, "observer-one:"+request.URL.Path)
		if request.URL.Path == "/old" { panic("old child response observer panic") }
	})
	page.OnRequest(func(request *http.Request, _ *http.Response) {
		if request.URL != nil { events = append(events, "observer-two:"+request.URL.Path) }
	})
	page.OnRequestError(func(request *http.Request, _ error) {
		if request.URL == nil { return }
		events = append(events, "error-one:"+request.URL.Path)
		if request.URL.Path == "/old" {
			replacementErr = child.Navigate(context.Background(), server.URL+"/replacement")
		}
	})
	page.OnRequestError(func(request *http.Request, _ error) {
		if request.URL != nil { events = append(events, "error-two:"+request.URL.Path) }
	})
	oldErr := child.Navigate(context.Background(), server.URL+"/old")
	if replacementErr != nil {
		t.Fatalf("replacement navigation from OnRequestError: %v", replacementErr)
	}
	if oldErr == nil || !strings.Contains(oldErr.Error(), "navigation superseded by a newer navigation") {
		t.Fatalf("old child navigation error = %v, want superseded navigation error", oldErr)
	}
	want := []string{"observer-one:/old", "error-one:/old", "observer-one:/replacement", "observer-two:/replacement"}
	if fmt.Sprint(events) != fmt.Sprint(want) {
		t.Fatalf("observer events = %v, want %v", events, want)
	}
	if got := child.URL(); got != server.URL+"/replacement" {
		t.Fatalf("committed child URL = %q, want replacement URL", got)
	}
	if got := child.Document().QuerySelector("body").TextContent(); got != "replacement" {
		t.Fatalf("committed child content = %q, want replacement", got)
	}
}

// Stage 2737: superseding a child navigation while a nested import is in
// flight must suppress stale observer delivery and stop later sibling imports.
func TestChildFrameCSSImportObserverSuppressesSupersededNavigation(t *testing.T) {
	firstImportStarted := make(chan struct{})
	var secondImportRequests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/parent":
			_, _ = w.Write([]byte("<html><body><iframe></iframe></body></html>"))
		case "/child":
			_, _ = w.Write([]byte("<html><head><link rel=\"stylesheet\" href=\"/child.css\"></head><body>old</body></html>"))
		case "/child.css":
			w.Header().Set("Content-Type", "text/css")
			_, _ = w.Write([]byte("@import url('/first.css'); @import url('/second.css');"))
		case "/first.css":
			close(firstImportStarted)
			<-r.Context().Done()
		case "/second.css":
			secondImportRequests.Add(1)
			w.Header().Set("Content-Type", "text/css")
			_, _ = w.Write([]byte("p { color: blue; }"))
		case "/replacement":
			_, _ = w.Write([]byte("<html><body><p>new</p></body></html>"))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }
	if err := page.Navigate(context.Background(), server.URL+"/parent"); err != nil { t.Fatal(err) }
	child := page.MainFrame().Children()[0]

	var observed []string
	page.OnRequest(func(request *http.Request, _ *http.Response) {
		if request.URL != nil { observed = append(observed, request.URL.Path) }
	})
	firstResult := make(chan error, 1)
	go func() { firstResult <- child.Navigate(context.Background(), server.URL+"/child") }()
	select {
	case <-firstImportStarted:
	case <-time.After(2 * time.Second):
		t.Fatal("first nested stylesheet import did not start")
	}

	if err := child.Navigate(context.Background(), server.URL+"/replacement"); err != nil {
		t.Fatalf("replacement child navigation: %v", err)
	}
	select {
	case err := <-firstResult:
		if err == nil { t.Fatal("superseded child navigation unexpectedly succeeded") }
	case <-time.After(2 * time.Second):
		t.Fatal("replacement navigation did not cancel the in-flight import")
	}
	if got := secondImportRequests.Load(); got != 0 {
		t.Fatalf("second sibling import requests = %d, want 0 after supersession", got)
	}
	for _, path := range observed {
		if path == "/first.css" || path == "/second.css" {
			t.Fatalf("stale import response reached OnRequest after supersession: %v", observed)
		}
	}
	if got := child.URL(); got != server.URL+"/replacement" {
		t.Fatalf("committed child URL = %q, want replacement URL", got)
	}
}


// Stage 2738: parser sessions validate their injected host and retire with
// the host-owned context rather than relying on a Page-global Runtime owner.
func TestParserScriptExecutionHostValidationAndCancellation(t *testing.T) {
	doc := newDocument()
	baseURL, err := url.Parse("https://child.example/document")
	if err != nil { t.Fatal(err) }

	validHost := parserScriptExecutionHost{
		ownerContext: context.Background(),
		localStorage: func(*url.URL) (*Storage, error) { return NewStorage(), nil },
		sessionStorage: func() *Storage { return NewStorage() },
		notifyChange: func(*Document, bool) {},
	}
	if _, err := newParserScriptExecutionSessionWithHost(nil, baseURL, nil, validHost); err == nil {
		t.Fatal("nil document was accepted")
	}
	if _, err := newParserScriptExecutionSessionWithHost(doc, baseURL, nil, parserScriptExecutionHost{}); err == nil {
		t.Fatal("empty host was accepted")
	}
	missingStorage := validHost
	missingStorage.localStorage = nil
	if _, err := newParserScriptExecutionSessionWithHost(doc, baseURL, nil, missingStorage); err == nil {
		t.Fatal("host without localStorage resolver was accepted")
	}
	missingSessionStorage := validHost
	missingSessionStorage.sessionStorage = nil
	if _, err := newParserScriptExecutionSessionWithHost(doc, baseURL, nil, missingSessionStorage); err == nil {
		t.Fatal("host without sessionStorage resolver was accepted")
	}
	missingNotifier := validHost
	missingNotifier.notifyChange = nil
	if _, err := newParserScriptExecutionSessionWithHost(doc, baseURL, nil, missingNotifier); err == nil {
		t.Fatal("host without mutation notifier was accepted")
	}

	ownerContext, cancelOwner := context.WithCancel(context.Background())
	defer cancelOwner()
	var asyncNotifications atomic.Int32
	var syncNotifications atomic.Int32
	host := validHost
	host.ownerContext = ownerContext
	host.notifyChange = func(_ *Document, synchronous bool) {
		if synchronous { syncNotifications.Add(1) } else { asyncNotifications.Add(1) }
	}
	session, err := newParserScriptExecutionSessionWithHost(doc, baseURL, []uint64{7}, host)
	if err != nil { t.Fatalf("create host-backed parser session: %v", err) }
	if session.owner == nil || session.owner.generation != 7 {
		t.Fatalf("Runtime owner = %#v, want generation 7", session.owner)
	}

	session.pendingChanges.Add(2)
	session.commitChanges()
	if got := syncNotifications.Load(); got != 2 {
		t.Fatalf("synchronous mutation notifications = %d, want 2", got)
	}
	if got := asyncNotifications.Load(); got != 0 {
		t.Fatalf("asynchronous mutation notifications before commit = %d, want 0", got)
	}

	cancelOwner()
	select {
	case <-session.owner.done:
	case <-time.After(2 * time.Second):
		session.owner.close()
		t.Fatal("Runtime owner did not retire after host context cancellation")
	}
}


// TestParserSessionCommitNotificationHandoffConcurrentMutations verifies
// mutations racing the parser-session commit boundary are published exactly
// once, regardless of which side of committed.Store(true) they observe.
func TestParserSessionCommitNotificationHandoffConcurrentMutations(t *testing.T) {
	doc := newDocument()
	baseURL, err := url.Parse("https://commit-handoff.example/document")
	if err != nil {
		t.Fatal(err)
	}
	var synchronous atomic.Int32
	var asynchronous atomic.Int32
	host := parserScriptExecutionHost{
		ownerContext: context.Background(),
		localStorage: func(*url.URL) (*Storage, error) { return NewStorage(), nil },
		sessionStorage: func() *Storage { return NewStorage() },
		notifyChange: func(_ *Document, sync bool) {
			if sync {
				synchronous.Add(1)
			} else {
				asynchronous.Add(1)
			}
		},
	}
	session, err := newParserScriptExecutionSessionWithHost(doc, baseURL, nil, host)
	if err != nil {
		t.Fatalf("create parser session: %v", err)
	}
	defer session.owner.close()
	if doc.onChange == nil {
		t.Fatal("parser session did not install Document.onChange")
	}

	const mutations = 256
	start := make(chan struct{})
	var workers sync.WaitGroup
	workers.Add(mutations)
	for i := 0; i < mutations; i++ {
		go func() {
			defer workers.Done()
			<-start
			doc.onChange()
		}()
	}
	close(start)
	session.commitChanges()
	workers.Wait()

	got := synchronous.Load() + asynchronous.Load()
	if got != mutations {
		t.Fatalf("published mutation notifications = %d (sync=%d async=%d), want exactly %d",
			got, synchronous.Load(), asynchronous.Load(), mutations)
	}
}


// Stage 2738: the legacy Page constructor remains a thin, behavior-preserving
// adapter over the injected parser-session host.
func TestPageParserScriptSessionWrapperPreservesHostServices(t *testing.T) {
	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }

	doc := newDocument()
	baseURL, err := url.Parse("https://wrapper.example/document")
	if err != nil { t.Fatal(err) }
	session, err := page.newParserScriptExecutionSession(doc, baseURL, 19)
	if err != nil { t.Fatalf("create Page parser session: %v", err) }
	defer session.owner.close()

	if session.document != doc { t.Fatal("Page wrapper did not retain the supplied Document") }
	if session.owner == nil || session.owner.generation != 19 {
		t.Fatalf("Page Runtime owner = %#v, want generation 19", session.owner)
	}
	if session.bridge == nil || session.bridge.document != doc {
		t.Fatal("Page wrapper did not initialize a DOM bridge for the supplied Document")
	}
	if session.executor == nil { t.Fatal("Page wrapper did not select a script executor") }
	if session.notifyChange == nil { t.Fatal("Page wrapper did not inject mutation notifications") }
	if session.eventLoop == nil { t.Fatal("Page wrapper did not initialize a browser event loop") }
}


// Stage 2738: classic-script response commit semantics are independent of
// whether the navigation host belongs to the Page or a child Frame.
func TestCommitFetchedScriptResourceWithHost(t *testing.T) {
	finalURL, err := url.Parse("https://scripts.example/app.js")
	if err != nil { t.Fatal(err) }

	t.Run("success notifies and records candidate resource", func(t *testing.T) {
		resource := &ResourceResponse{FinalURL: finalURL, StatusCode: http.StatusOK, Body: []byte("window.ready = true;")}
		fetched := &fetchedScriptResource{resource: resource, finalURL: finalURL}
		candidate := &navigationCandidate{}
		notified := 0
		body, sourceURL, err := commitFetchedScriptResourceWithHost(context.Background(), fetched, candidate,
			func(_ *http.Request, _ *http.Response, got []byte) {
				notified++
				if string(got) != "window.ready = true;" { t.Errorf("notified body = %q", got) }
			},
			func(_ *url.URL, cause error) error { return cause },
		)
		if err != nil { t.Fatalf("commit fetched script: %v", err) }
		if body != "window.ready = true;" || sourceURL != finalURL.String() {
			t.Fatalf("commit result = (%q, %q)", body, sourceURL)
		}
		if notified != 1 { t.Fatalf("notifications = %d, want 1", notified) }
		if len(candidate.loadedResources) != 1 || candidate.loadedResources[0] != resource {
			t.Fatalf("candidate resources = %#v, want fetched resource", candidate.loadedResources)
		}
	})

	t.Run("HTTP failure is notified but not committed", func(t *testing.T) {
		resource := &ResourceResponse{FinalURL: finalURL, StatusCode: http.StatusNotFound, Body: []byte("missing")}
		candidate := &navigationCandidate{}
		notified := 0
		_, _, err := commitFetchedScriptResourceWithHost(context.Background(), &fetchedScriptResource{resource: resource, finalURL: finalURL}, candidate,
			func(*http.Request, *http.Response, []byte) { notified++ },
			func(_ *url.URL, cause error) error { return cause },
		)
		if !errors.Is(err, errScriptHTTPStatus) { t.Fatalf("error = %v, want script HTTP status", err) }
		if notified != 1 { t.Fatalf("notifications = %d, want 1", notified) }
		if len(candidate.loadedResources) != 0 { t.Fatalf("failed response was committed: %#v", candidate.loadedResources) }
	})

	t.Run("cancellation is classified by the injected host", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		classified := false
		_, _, err := commitFetchedScriptResourceWithHost(ctx, &fetchedScriptResource{
			resource: &ResourceResponse{FinalURL: finalURL, StatusCode: http.StatusOK},
			finalURL: finalURL,
		}, nil,
			func(*http.Request, *http.Response, []byte) {},
			func(gotURL *url.URL, cause error) error {
				classified = gotURL == finalURL && errors.Is(cause, context.Canceled)
				return fmt.Errorf("frame navigation canceled: %w", cause)
			},
		)
		if !classified { t.Fatal("host cancellation classifier was not invoked with the final URL and context error") }
		if !errors.Is(err, context.Canceled) { t.Fatalf("error = %v, want context cancellation", err) }
	})
}


type parserScriptHostTestFetcher struct {
	response *ResourceResponse
	request ResourceRequest
	maxBytes int64
	calls int
	err error
}

func (f *parserScriptHostTestFetcher) Fetch(_ context.Context, request ResourceRequest, maxBytes int64, _ *ResourceBudget) (*ResourceResponse, error) {
	f.calls++
	f.request = request
	f.maxBytes = maxBytes
	return f.response, f.err
}

// Stage 2738: Page and child Frame hosts share the same bounded fetch and
// immutable response-snapshot behavior without sharing navigation state.
func TestFetchScriptResourceWithHost(t *testing.T) {
	requestedURL, err := url.Parse("https://scripts.example/original.js")
	if err != nil { t.Fatal(err) }
	finalURL, err := url.Parse("https://cdn.example/final.js")
	if err != nil { t.Fatal(err) }

	t.Run("uses the tightest byte limit and preserves redirect snapshot", func(t *testing.T) {
		fetcher := &parserScriptHostTestFetcher{response: &ResourceResponse{
			FinalURL: finalURL, StatusCode: http.StatusOK,
			Header: http.Header{"Content-Type": []string{"text/javascript"}},
			Body: []byte("globalThis.loaded = true;"),
		}}
		fetched, err := fetchScriptResourceWithHost(context.Background(), fetcher, 1024, requestedURL, NewResourceBudget(4096), 512)
		if err != nil { t.Fatalf("fetch script: %v", err) }
		if fetcher.calls != 1 || fetcher.maxBytes != 512 { t.Fatalf("fetch calls/limit = %d/%d", fetcher.calls, fetcher.maxBytes) }
		if fetcher.request.Kind != ResourceKindClassicScript || fetcher.request.Initiator != "script" || fetcher.request.Method != http.MethodGet {
			t.Fatalf("request metadata = %#v", fetcher.request)
		}
		if fetcher.request.URL == requestedURL || fetcher.request.URL.String() != requestedURL.String() {
			t.Fatal("fetcher did not receive an isolated copy of the requested URL")
		}
		if fetched.finalURL.String() != finalURL.String() || fetched.request.URL.String() != finalURL.String() {
			t.Fatalf("final request URL = %v / %v", fetched.finalURL, fetched.request.URL)
		}
		if string(fetched.resource.Body) != "globalThis.loaded = true;" { t.Fatalf("body = %q", fetched.resource.Body) }
		if fetched.response == nil || fetched.response.StatusCode != http.StatusOK { t.Fatal("response snapshot was not initialized") }
	})

	t.Run("preserves frame-specific request metadata and remaining byte budget", func(t *testing.T) {
		fetcher := &parserScriptHostTestFetcher{response: &ResourceResponse{
			FinalURL: finalURL, StatusCode: http.StatusOK, Body: []byte("frame script"),
		}}
		headers := make(http.Header)
		headers.Set("X-Frame-Script", "preserved")
		request := ResourceRequest{
			URL: requestedURL, Kind: ResourceKindClassicScript,
			Initiator: "child-frame-script", Order: 7,
			Method: http.MethodGet, Header: headers,
		}
		fetched, err := fetchScriptResourceWithRequest(context.Background(), fetcher, 1024, request, NewResourceBudget(4096), 128)
		if err != nil { t.Fatalf("fetch frame script: %v", err) }
		if fetcher.calls != 1 || fetcher.maxBytes != 128 {
			t.Fatalf("fetch calls/limit = %d/%d, want 1/128", fetcher.calls, fetcher.maxBytes)
		}
		if fetcher.request.Initiator != "child-frame-script" || fetcher.request.Order != 7 ||
			fetcher.request.Kind != ResourceKindClassicScript || fetcher.request.Method != http.MethodGet {
			t.Fatalf("frame request metadata was not preserved: %#v", fetcher.request)
		}
		if fetcher.request.Header.Get("X-Frame-Script") != "preserved" {
			t.Fatalf("custom request header = %q", fetcher.request.Header.Get("X-Frame-Script"))
		}
		if fetched.finalURL.String() != finalURL.String() || fetched.request.URL.String() != finalURL.String() {
			t.Fatalf("redirect snapshot URL = %v / %v", fetched.finalURL, fetched.request.URL)
		}
		if string(fetched.resource.Body) != "frame script" {
			t.Fatalf("fetched body = %q", fetched.resource.Body)
		}
	})

	t.Run("defaults zero resource kind without mutating caller headers", func(t *testing.T) {
		fetcher := &parserScriptHostTestFetcher{response: &ResourceResponse{
			FinalURL: finalURL, StatusCode: http.StatusOK, Body: []byte("default kind"),
		}}
		headers := make(http.Header)
		headers.Set("X-Caller", "unchanged")
		request := ResourceRequest{URL: requestedURL, Header: headers}
		fetched, err := fetchScriptResourceWithRequest(context.Background(), fetcher, 1024, request, NewResourceBudget(4096), 128)
		if err != nil { t.Fatalf("fetch zero-value request: %v", err) }
		if fetcher.request.Kind != ResourceKindClassicScript {
			t.Fatalf("default resource kind = %v, want classic script", fetcher.request.Kind)
		}
		if fetcher.request.Method != http.MethodGet || fetcher.request.Header.Get("Accept") != "*/*" {
			t.Fatalf("default request metadata = %#v", fetcher.request)
		}
		if headers.Get("Accept") != "" || headers.Get("X-Caller") != "unchanged" {
			t.Fatalf("caller headers were mutated: %#v", headers)
		}
		if fetcher.request.Header.Get("X-Caller") != "unchanged" || fetched == nil {
			t.Fatalf("caller header was not preserved in fetch request: %#v", fetcher.request.Header)
		}
	})
 
	t.Run("rejects missing host and invalid budget before fetching", func(t *testing.T) {
		fetcher := &parserScriptHostTestFetcher{}
		if _, err := fetchScriptResourceWithHost(context.Background(), nil, 0, requestedURL, nil, 10); err == nil {
			t.Fatal("nil fetcher was accepted")
		}
		if _, err := fetchScriptResourceWithHost(context.Background(), fetcher, 0, requestedURL, nil, 0); !errors.Is(err, errScriptSourceBudgetExceeded) {
			t.Fatalf("zero remaining budget error = %v", err)
		}
		if fetcher.calls != 0 { t.Fatalf("fetch calls = %d, want 0", fetcher.calls) }
	})
}


// TestPageParserCommitMutationNotificationUsesSharedDrainer verifies that
// parser-time mutations published at navigation commit cannot bypass an
// already-running Page mutation notification callback.
func TestPageParserCommitMutationNotificationUsesSharedDrainer(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/next" {
			_, _ = w.Write([]byte(`<html><body><script>document.body.setAttribute('data-parser-commit', 'yes')</script></body></html>`))
			return
		}
		_, _ = w.Write([]byte("<html><body><p>initial</p></body></html>"))
	}))
	defer server.Close()

	browser, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil {
		t.Fatal(err)
	}
	defer page.Close()
	if err := page.Navigate(context.Background(), server.URL); err != nil {
		t.Fatal(err)
	}

	firstDocument := page.Document()
	firstCallbackStarted := make(chan struct{})
	releaseFirstCallback := make(chan struct{})
	secondCallbackStarted := make(chan struct{})
	var callbackCount atomic.Int32
	page.OnChange(func(*Document) {
		switch callbackCount.Add(1) {
		case 1:
			close(firstCallbackStarted)
			<-releaseFirstCallback
		case 2:
			close(secondCallbackStarted)
		}
	})

	firstDispatchDone := make(chan struct{})
	go func() {
		page.notifyChange(firstDocument)
		close(firstDispatchDone)
	}()
	select {
	case <-firstCallbackStarted:
	case <-time.After(2 * time.Second):
		close(releaseFirstCallback)
		t.Fatal("initial mutation observer callback did not start")
	}

	navigationDone := make(chan error, 1)
	go func() {
		navigationDone <- page.Navigate(context.Background(), server.URL+"/next")
	}()
	select {
	case err := <-navigationDone:
		if err != nil {
			close(releaseFirstCallback)
			t.Fatalf("navigate to parser-mutating document: %v", err)
		}
	case <-time.After(3 * time.Second):
		close(releaseFirstCallback)
		t.Fatal("navigation did not finish while the prior observer callback was blocked")
	}

	select {
	case <-secondCallbackStarted:
		close(releaseFirstCallback)
		t.Fatal("parser-commit mutation callback bypassed the active notification drainer")
	case <-time.After(100 * time.Millisecond):
	}

	close(releaseFirstCallback)
	select {
	case <-firstDispatchDone:
	case <-time.After(2 * time.Second):
		t.Fatal("initial notification drainer did not finish after callback release")
	}
	select {
	case <-secondCallbackStarted:
	case <-time.After(2 * time.Second):
		t.Fatal("parser-commit mutation was not dispatched after the active callback completed")
	}
	if got := callbackCount.Load(); got != 2 {
		t.Fatalf("mutation callback count = %d, want 2", got)
	}
}


// TestPageMutationDrainerReleasesOwnershipAfterObserverPanic verifies that a
// panicking observer does not permanently own the shared drainer or discard
// notifications queued behind the callback.
func TestPageMutationDrainerReleasesOwnershipAfterObserverPanic(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("<html><body><p>content</p></body></html>"))
	}))
	defer server.Close()

	browser, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil {
		t.Fatal(err)
	}
	defer page.Close()
	if err := page.Navigate(context.Background(), server.URL); err != nil {
		t.Fatal(err)
	}

	document := page.Document()
	var callbackCount atomic.Int32
	page.OnChange(func(*Document) {
		if callbackCount.Add(1) == 1 {
			// Queue another notification while this drainer owns dispatch.
			page.notifyChange(document)
			panic("observer panic")
		}
	})

	var recovered any
	func() {
		defer func() { recovered = recover() }()
		page.notifyChange(document)
	}()
	if recovered != "observer panic" {
		t.Fatalf("observer panic = %v, want propagated panic", recovered)
	}

	page.changeMu.Lock()
	running := page.changeDispatchRunning
	scheduled := page.pendingChangeDispatch
	pending := len(page.pendingChanges)
	page.changeMu.Unlock()
	if running {
		t.Fatal("notification drainer retained ownership after observer panic")
	}
	if scheduled {
		t.Fatal("notification scheduler retained ownership after observer panic")
	}
	if pending != 1 {
		t.Fatalf("queued notifications after observer panic = %d, want 1", pending)
	}

	// A subsequent ordinary notification must restart the shared drainer and
	// deliver both the retained item and the new item.
	page.notifyChange(document)
	if got := callbackCount.Load(); got != 3 {
		t.Fatalf("observer callback count after resumed drain = %d, want 3", got)
	}
	page.changeMu.Lock()
	running = page.changeDispatchRunning
	pending = len(page.pendingChanges)
	scheduled = page.pendingChangeDispatch
	page.changeMu.Unlock()
	if running || scheduled || pending != 0 {
		t.Fatalf("queue state after resumed drain: running=%v scheduled=%v pending=%d; want all clear", running, scheduled, pending)
	}
}


// TestPageAsyncMutationDrainerContainsObserverPanic verifies that a panic in
// the detached Runtime-owner notification drainer is contained at its
// goroutine boundary, while queued notifications remain resumable.
func TestPageAsyncMutationDrainerContainsObserverPanic(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("<html><body><p>content</p></body></html>"))
	}))
	defer server.Close()

	browser, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil {
		t.Fatal(err)
	}
	defer page.Close()
	if err := page.Navigate(context.Background(), server.URL); err != nil {
		t.Fatal(err)
	}

	page.ownerMu.Lock()
	owner := page.jsOwner
	page.ownerMu.Unlock()
	if owner == nil {
		t.Fatal("Page has no Runtime owner")
	}
	document := page.Document()
	var callbackCount atomic.Int32
	panicStarted := make(chan struct{})
	page.OnChange(func(*Document) {
		if callbackCount.Add(1) == 1 {
			close(panicStarted)
			panic("async observer panic")
		}
	})

	requestDone := make(chan error, 1)
	go func() {
		_, err := owner.do(context.Background(), func(*headlessjs.Runtime) (any, error) {
			page.notifyChange(document)
			return nil, nil
		})
		requestDone <- err
	}()
	select {
	case err := <-requestDone:
		if err != nil {
			t.Fatalf("Runtime request: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Runtime request did not finish")
	}
	select {
	case <-panicStarted:
	case <-time.After(2 * time.Second):
		t.Fatal("asynchronous observer callback did not start")
	}

	deadline := time.Now().Add(2 * time.Second)
	for {
		page.changeMu.Lock()
		running := page.changeDispatchRunning
		scheduled := page.pendingChangeDispatch
		pending := len(page.pendingChanges)
		page.changeMu.Unlock()
		if !running && !scheduled && pending == 0 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("async panic did not release drainer: running=%v scheduled=%v pending=%d", running, scheduled, pending)
		}
		time.Sleep(time.Millisecond)
	}

	// A later ordinary notification must still be dispatched after the
	// asynchronous panic has been contained.
	page.notifyChange(document)
	if got := callbackCount.Load(); got != 2 {
		t.Fatalf("observer callback count after async panic recovery = %d, want 2", got)
	}
}


func TestPageMutationDrainerTransfersWaitToReplacementOwner(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("<html><body><p>content</p></body></html>"))
	}))
	defer server.Close()

	browser, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil {
		t.Fatal(err)
	}
	defer page.Close()
	if err := page.Navigate(context.Background(), server.URL); err != nil {
		t.Fatal(err)
	}

	page.ownerMu.Lock()
	originalOwner := page.jsOwner
	replacementOwner := &pageRuntimeOwner{done: make(chan struct{})}
	replacementOwner.executing.Store(true)
	page.jsOwner = replacementOwner
	page.ownerMu.Unlock()
	defer func() {
		page.ownerMu.Lock()
		page.jsOwner = originalOwner
		page.ownerMu.Unlock()
	}()

	oldOwner := &pageRuntimeOwner{done: make(chan struct{})}
	oldOwner.executing.Store(true)
	close(oldOwner.done)

	document := page.Document()
	callbackCalled := make(chan struct{}, 1)
	page.OnChange(func(*Document) {
		select {
		case callbackCalled <- struct{}{}:
		default:
		}
	})
	page.changeMu.Lock()
	page.pendingChanges = append(page.pendingChanges, document)
	page.pendingChangeDispatch = true
	page.changeMu.Unlock()

	drainDone := make(chan struct{})
	go func() {
		page.flushPendingChangesAfterOwner(oldOwner)
		close(drainDone)
	}()

	select {
	case <-callbackCalled:
		t.Fatal("notification dispatched while replacement Runtime owner was executing")
	case <-time.After(20 * time.Millisecond):
	}

	replacementOwner.executing.Store(false)
	select {
	case <-callbackCalled:
	case <-time.After(2 * time.Second):
		t.Fatal("notification was not dispatched after replacement owner became idle")
	}
	select {
	case <-drainDone:
	case <-time.After(2 * time.Second):
		t.Fatal("notification drainer did not finish")
	}
}


func TestPageMutationDrainerFollowsRepeatedReplacementOwners(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("<html><body><p>content</p></body></html>"))
	}))
	defer server.Close()

	browser, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil {
		t.Fatal(err)
	}
	defer page.Close()
	if err := page.Navigate(context.Background(), server.URL); err != nil {
		t.Fatal(err)
	}

	firstReplacement := &pageRuntimeOwner{done: make(chan struct{})}
	firstReplacement.executing.Store(true)
	secondReplacement := &pageRuntimeOwner{done: make(chan struct{})}
	secondReplacement.executing.Store(true)

	page.ownerMu.Lock()
	originalOwner := page.jsOwner
	page.jsOwner = firstReplacement
	page.ownerMu.Unlock()
	defer func() {
		page.ownerMu.Lock()
		page.jsOwner = originalOwner
		page.ownerMu.Unlock()
	}()

	oldOwner := &pageRuntimeOwner{done: make(chan struct{})}
	oldOwner.executing.Store(true)
	close(oldOwner.done)

	document := page.Document()
	callbackCalled := make(chan struct{}, 1)
	page.OnChange(func(*Document) {
		select {
		case callbackCalled <- struct{}{}:
		default:
		}
	})
	page.changeMu.Lock()
	page.pendingChanges = append(page.pendingChanges, document)
	page.pendingChangeDispatch = true
	page.changeMu.Unlock()

	drainDone := make(chan struct{})
	go func() {
		page.flushPendingChangesAfterOwner(oldOwner)
		close(drainDone)
	}()

	// Allow the waiter to transfer from the retired owner to the first
	// replacement before a second navigation replaces that owner.
	time.Sleep(20 * time.Millisecond)
	page.ownerMu.Lock()
	page.jsOwner = secondReplacement
	page.ownerMu.Unlock()
	firstReplacement.executing.Store(false)

	select {
	case <-callbackCalled:
		t.Fatal("notification dispatched while the second replacement owner was executing")
	case <-time.After(20 * time.Millisecond):
	}

	secondReplacement.executing.Store(false)
	select {
	case <-callbackCalled:
	case <-time.After(2 * time.Second):
		t.Fatal("notification was not dispatched after the second replacement owner became idle")
	}
	select {
	case <-drainDone:
	case <-time.After(2 * time.Second):
		t.Fatal("notification drainer did not finish after repeated owner handoffs")
	}
}
// TestPageMutationDrainerSuppressesQueuedNotificationsAfterClose verifies that
// queued notifications are drained without invoking observers once Page.Close
// has linearized shutdown.
func TestPageMutationDrainerSuppressesQueuedNotificationsAfterClose(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("<html><body><p>content</p></body></html>"))
	}))
	defer server.Close()
	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }
	if err := page.Navigate(context.Background(), server.URL); err != nil { t.Fatal(err) }
	document := page.Document()
	var callbacks atomic.Int32
	page.OnChange(func(*Document) { callbacks.Add(1) })
	page.changeMu.Lock()
	page.pendingChanges = append(page.pendingChanges, document)
	page.pendingChangeDispatch = true
	page.changeMu.Unlock()
	if err := page.Close(); err != nil { t.Fatalf("close page: %v", err) }
	page.flushPendingChanges()
	if got := callbacks.Load(); got != 0 {
		t.Fatalf("observer callbacks after Page.Close = %d, want 0", got)
	}
	page.changeMu.Lock()
	running := page.changeDispatchRunning
	scheduled := page.pendingChangeDispatch
	pending := len(page.pendingChanges)
	page.changeMu.Unlock()
	if running || scheduled || pending != 0 {
		t.Fatalf("queue after close drain: running=%v scheduled=%v pending=%d; want all clear", running, scheduled, pending)
	}
}

// TestPageMutationDrainerDiscardsReplacedDocument verifies that a queued
// notification for a retired Document cannot reach Page observers.
func TestPageMutationDrainerDiscardsReplacedDocument(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("<html><body><p>" + r.URL.Path + "</p></body></html>"))
	}))
	defer server.Close()
	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }
	defer page.Close()
	if err := page.Navigate(context.Background(), server.URL+"/old"); err != nil { t.Fatal(err) }
	oldDocument := page.Document()
	var callbacks atomic.Int32
	page.OnChange(func(*Document) { callbacks.Add(1) })
	// Queue the old Document while dispatch is deferred, then replace it
	// before allowing the shared drainer to consume the notification.
	page.changeMu.Lock()
	page.pendingChanges = append(page.pendingChanges, oldDocument)
	page.pendingChangeDispatch = true
	page.changeMu.Unlock()
	if err := page.Navigate(context.Background(), server.URL+"/new"); err != nil { t.Fatal(err) }
	if page.Document() == oldDocument { t.Fatal("navigation retained the previous Document") }
	page.flushPendingChanges()
	if got := callbacks.Load(); got != 0 {
		t.Fatalf("observer callbacks for replaced Document = %d, want 0", got)
	}
	page.changeMu.Lock()
	running := page.changeDispatchRunning
	scheduled := page.pendingChangeDispatch
	pending := len(page.pendingChanges)
	page.changeMu.Unlock()
	if running || scheduled || pending != 0 {
		t.Fatalf("queue after stale notification: running=%v scheduled=%v pending=%d; want all clear", running, scheduled, pending)
	}
}
// TestPageMutationObserverStopsAfterCallbackClosesPage verifies that closing
// a Page from one observer prevents later observers in the same dispatch batch.
func TestPageMutationObserverStopsAfterCallbackClosesPage(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("<html><body><p>content</p></body></html>"))
	}))
	defer server.Close()
	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }
	if err := page.Navigate(context.Background(), server.URL); err != nil { t.Fatal(err) }
	document := page.Document()
	var firstCallbacks atomic.Int32
	var secondCallbacks atomic.Int32
	page.OnChange(func(*Document) {
		firstCallbacks.Add(1)
		if err := page.Close(); err != nil { t.Errorf("close page from observer: %v", err) }
	})
	page.OnChange(func(*Document) { secondCallbacks.Add(1) })
	page.notifyChange(document)
	if got := firstCallbacks.Load(); got != 1 {
		t.Fatalf("first observer callbacks = %d, want 1", got)
	}
	if got := secondCallbacks.Load(); got != 0 {
		t.Fatalf("later observer callbacks after close = %d, want 0", got)
	}
	page.changeMu.Lock()
	running := page.changeDispatchRunning
	scheduled := page.pendingChangeDispatch
	pending := len(page.pendingChanges)
	page.changeMu.Unlock()
	if running || scheduled || pending != 0 {
		t.Fatalf("queue after callback closes Page: running=%v scheduled=%v pending=%d; want all clear", running, scheduled, pending)
	}
}

func TestPageRuntimeOwnerMarksCleanupCallbackExecuting(t *testing.T) {
	cleanupExecuting := make(chan bool, 1)
	var owner *pageRuntimeOwner
	var err error
	owner, err = newPageRuntimeOwnerForGeneration(
		context.Background(),
		1,
		nil,
		nil,
		func(*headlessjs.Runtime) {
			cleanupExecuting <- owner.executing.Load()
		},
	)
	if err != nil {
		t.Fatalf("create Runtime owner: %v", err)
	}

	owner.close()
	select {
	case executing := <-cleanupExecuting:
		if !executing {
			t.Fatal("Runtime owner was not marked executing during its cleanup callback")
		}
	default:
		t.Fatal("Runtime owner cleanup callback was not invoked")
	}
	if owner.executing.Load() {
		t.Fatal("Runtime owner remained marked executing after shutdown")
	}
}


func TestPageRuntimeOwnerMarksShutdownDiscardCallbackExecuting(t *testing.T) {
	wakeEntered := make(chan struct{})
	releaseWake := make(chan struct{})
	discardExecuting := make(chan bool, 1)
	owner, err := newPageRuntimeOwnerForGeneration(
		context.Background(),
		1,
		nil,
		func(*headlessjs.Runtime) {
			close(wakeEntered)
			<-releaseWake
		},
		nil,
	)
	if err != nil {
		t.Fatalf("create Runtime owner: %v", err)
	}

	owner.notify()
	select {
	case <-wakeEntered:
	case <-time.After(2 * time.Second):
		close(releaseWake)
		owner.close()
		t.Fatal("Runtime owner wake callback did not start")
	}
	if err := owner.enqueueHostCompletion(pageRuntimeHostCompletion{
		generation: 1,
		id:         1,
		kind:       "shutdown-discard-test",
		apply:      func(*headlessjs.Runtime, any, error) {},
		discard: func(error) {
			discardExecuting <- owner.executing.Load()
		},
	}); err != nil {
		close(releaseWake)
		owner.close()
		t.Fatalf("enqueue completion: %v", err)
	}

	closed := make(chan struct{})
	go func() {
		owner.close()
		close(closed)
	}()
	select {
	case <-owner.stop:
	case <-time.After(2 * time.Second):
		close(releaseWake)
		<-closed
		t.Fatal("Runtime owner stop was not published")
	}
	close(releaseWake)
	select {
	case <-closed:
	case <-time.After(2 * time.Second):
		t.Fatal("Runtime owner did not finish shutdown")
	}

	select {
	case executing := <-discardExecuting:
		if !executing {
			t.Fatal("Runtime owner was not marked executing during shutdown discard callback")
		}
	default:
		t.Fatal("queued completion was not discarded during shutdown")
	}
	if owner.executing.Load() {
		t.Fatal("Runtime owner remained marked executing after shutdown")
	}
}


// TestPageMutationObserverRegistrationAppliesToNextDispatch verifies that an
// observer registered from inside another observer does not join the callback
// snapshot already being dispatched, but is visible to the next notification.
func TestPageMutationObserverRegistrationAppliesToNextDispatch(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("<html><body><p>content</p></body></html>"))
	}))
	defer server.Close()

	browser, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil {
		t.Fatal(err)
	}
	defer page.Close()
	if err := page.Navigate(context.Background(), server.URL); err != nil {
		t.Fatal(err)
	}

	document := page.Document()
	var firstCallbacks atomic.Int32
	var lateCallbacks atomic.Int32
	var registerOnce sync.Once
	page.OnChange(func(*Document) {
		firstCallbacks.Add(1)
		registerOnce.Do(func() {
			page.OnChange(func(*Document) {
				lateCallbacks.Add(1)
			})
		})
	})

	page.notifyChange(document)
	if got := firstCallbacks.Load(); got != 1 {
		t.Fatalf("original observer callbacks after first dispatch = %d, want 1", got)
	}
	if got := lateCallbacks.Load(); got != 0 {
		t.Fatalf("observer registered during dispatch ran in the same batch: %d, want 0", got)
	}

	page.notifyChange(document)
	if got := firstCallbacks.Load(); got != 2 {
		t.Fatalf("original observer callbacks after second dispatch = %d, want 2", got)
	}
	if got := lateCallbacks.Load(); got != 1 {
		t.Fatalf("late observer callbacks after second dispatch = %d, want 1", got)
	}
}


// TestPageOnLoadObserverRegistrationAppliesToNextDispatch verifies that an
// OnLoad callback registered reentrantly is not added to the active snapshot.
func TestPageOnLoadObserverRegistrationAppliesToNextDispatch(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("<html><body></body></html>"))
	}))
	defer server.Close()
	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }
	defer page.Close()
	if err := page.Navigate(context.Background(), server.URL); err != nil { t.Fatal(err) }

	document := page.Document()
	var firstCalls, lateCalls atomic.Int32
	var registerOnce sync.Once
	page.OnLoad(func(*Page) {
		firstCalls.Add(1)
		registerOnce.Do(func() {
			page.OnLoad(func(*Page) { lateCalls.Add(1) })
		})
	})

	page.notifyLoad(document)
	if got := firstCalls.Load(); got != 1 {
		t.Fatalf("original OnLoad callback calls after first dispatch = %d, want 1", got)
	}
	if got := lateCalls.Load(); got != 0 {
		t.Fatalf("OnLoad callback registered during dispatch ran in the same batch: %d, want 0", got)
	}

	page.notifyLoad(document)
	if got := firstCalls.Load(); got != 2 {
		t.Fatalf("original OnLoad callback calls after second dispatch = %d, want 2", got)
	}
	if got := lateCalls.Load(); got != 1 {
		t.Fatalf("late OnLoad callback calls after second dispatch = %d, want 1", got)
	}
}


func TestChildFrameNavigationDoesNotCommitWhenContextCancelsWhileWaitingForCommitLock(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/parent":
			_, _ = io.WriteString(w, "<html><body><iframe></iframe></body></html>")
		case "/stable":
			_, _ = io.WriteString(w, "<html><body><p>stable</p><iframe></iframe></body></html>")
		case "/candidate":
			_, _ = io.WriteString(w, "<html><body><script>window.finished = true;</script><p>candidate</p></body></html>")
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	browser, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil {
		t.Fatal(err)
	}
	if err := page.Navigate(context.Background(), server.URL+"/parent"); err != nil {
		t.Fatalf("parent Navigate: %v", err)
	}
	child := page.MainFrame().Children()[0]
	if err := child.Navigate(context.Background(), server.URL+"/stable"); err != nil {
		t.Fatalf("initial child Navigate: %v", err)
	}
	previousDocument := child.Document()
	previousURL := child.URL()
	previousResources := append([]*ResourceResponse(nil), child.resources...)
	previousChildren := child.Children()
	if previousDocument.QuerySelector("p") == nil || len(previousResources) == 0 || len(previousChildren) != 1 {
		t.Fatalf("initial child state incomplete: document=%v resources=%d children=%d",
			previousDocument.QuerySelector("p") != nil, len(previousResources), len(previousChildren))
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	lockHeld := make(chan struct{})
	page.pipeline.scriptExecutor = ScriptExecutorFunc(func(context.Context, ScriptExecution) error {
		// Hold the Page navigation lock after script preparation has completed.
		// The child navigation must wait here before entering its commit section.
		page.navigation.mu.Lock()
		close(lockHeld)
		return nil
	})
	result := make(chan error, 1)
	go func() {
		result <- child.Navigate(ctx, server.URL+"/candidate")
	}()
	select {
	case <-lockHeld:
	case <-time.After(2 * time.Second):
		t.Fatal("parser script did not reach the commit-lock boundary")
	}
	cancel()
	page.navigation.mu.Unlock()

	select {
	case err := <-result:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("child Navigate error = %v, want context.Canceled", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("canceled child navigation did not leave the commit-lock wait")
	}
	if got := child.URL(); got != previousURL {
		t.Fatalf("child URL after cancellation while waiting for commit lock = %q, want %q", got, previousURL)
	}
	if child.Document() != previousDocument {
		t.Fatal("canceled candidate replaced the previously committed child Document")
	}
	if got := child.Document().QuerySelector("p"); got == nil || got.TextContent() != "stable" {
		t.Fatalf("previous child Document content changed after cancellation: %v", got)
	}
	if len(child.resources) != len(previousResources) {
		t.Fatalf("child resources after cancellation = %d, want %d", len(child.resources), len(previousResources))
	}
	for i, resource := range previousResources {
		if child.resources[i] != resource {
			t.Fatalf("child resource %d changed after cancellation", i)
		}
	}
	currentChildren := child.Children()
	if len(currentChildren) != len(previousChildren) || currentChildren[0] != previousChildren[0] {
		t.Fatal("canceled child navigation replaced the previously committed descendant Frame tree")
	}
}

func TestChildFrameNavigationDoesNotCommitWhenPageClosesAtCommitBoundary(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/parent":
			_, _ = io.WriteString(w, "<html><body><iframe></iframe></body></html>")
		case "/child":
			_, _ = io.WriteString(w, "<html><body><script>window.finished = true;</script><p>candidate</p></body></html>")
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	browser, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil {
		t.Fatal(err)
	}
	if err := page.Navigate(context.Background(), server.URL+"/parent"); err != nil {
		t.Fatalf("parent Navigate: %v", err)
	}
	child := page.MainFrame().Children()[0]
	lockHeld := make(chan struct{})
	page.pipeline.scriptExecutor = ScriptExecutorFunc(func(context.Context, ScriptExecution) error {
		// Freeze the child navigation at the final commit-lock boundary.
		child.navigation.mu.Lock()
		close(lockHeld)
		return nil
	})
	navigationResult := make(chan error, 1)
	go func() {
		navigationResult <- child.Navigate(context.Background(), server.URL+"/child")
	}()
	select {
	case <-lockHeld:
	case <-time.After(2 * time.Second):
		t.Fatal("child parser script did not reach the commit-lock boundary")
	}

	closeResult := make(chan error, 1)
	go func() { closeResult <- page.Close() }()
	deadline := time.After(2 * time.Second)
	for !page.isClosed() {
		select {
		case <-deadline:
			child.navigation.mu.Unlock()
			t.Fatal("Page.Close did not mark the Page closed while child commit lock was held")
		default:
			time.Sleep(time.Millisecond)
		}
	}
	child.navigation.mu.Unlock()

	select {
	case err := <-navigationResult:
		if err == nil {
			t.Fatal("child navigation succeeded after Page.Close")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("child navigation did not finish after Page.Close released the commit lock")
	}
	select {
	case err := <-closeResult:
		if err != nil {
			t.Fatalf("Page.Close: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Page.Close did not finish after child commit lock was released")
	}
	if !child.IsDetached() {
		t.Fatal("Page.Close did not detach the child Frame")
	}
}


func TestChildFrameNavigationDoesNotCommitAfterParentReplacesDocument(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/parent":
			_, _ = io.WriteString(w, "<html><body><p>parent</p><iframe></iframe></body></html>")
		case "/replacement":
			_, _ = io.WriteString(w, "<html><body><p>replacement</p></body></html>")
		case "/child":
			_, _ = io.WriteString(w, "<html><body><script>window.finished = true;</script><p>child candidate</p></body></html>")
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	browser, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil {
		t.Fatal(err)
	}
	if err := page.Navigate(context.Background(), server.URL+"/parent"); err != nil {
		t.Fatalf("initial parent Navigate: %v", err)
	}
	child := page.MainFrame().Children()[0]
	childLockHeld := make(chan struct{})
	page.pipeline.scriptExecutor = ScriptExecutorFunc(func(context.Context, ScriptExecution) error {
		// Pause the child after parsing, before it can enter its commit section.
		child.navigation.mu.Lock()
		close(childLockHeld)
		return nil
	})
	childResult := make(chan error, 1)
	go func() { childResult <- child.Navigate(context.Background(), server.URL+"/child") }()
	select {
	case <-childLockHeld:
	case <-time.After(2 * time.Second):
		t.Fatal("child parser script did not reach the commit boundary")
	}

	parentResult := make(chan error, 1)
	go func() { parentResult <- page.Navigate(context.Background(), server.URL+"/replacement") }()
	deadline := time.After(2 * time.Second)
	for {
		doc := page.Document()
		if doc != nil {
			if element := doc.QuerySelector("p"); element != nil && element.TextContent() == "replacement" {
				break
			}
		}
		select {
		case <-deadline:
			child.navigation.mu.Unlock()
			t.Fatal("parent replacement did not commit while child commit lock was held")
		default:
			time.Sleep(time.Millisecond)
		}
	}
	child.navigation.mu.Unlock()

	select {
	case err := <-childResult:
		if err == nil {
			t.Fatal("child navigation succeeded after its iframe was removed by parent replacement")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("child navigation did not finish after parent replacement")
	}
	select {
	case err := <-parentResult:
		if err != nil {
			t.Fatalf("parent replacement Navigate: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("parent replacement did not finish after child lock was released")
	}
	if !child.IsDetached() {
		t.Fatal("old child Frame was not detached by parent replacement")
	}
	if got := page.Document().QuerySelector("p").TextContent(); got != "replacement" {
		t.Fatalf("active parent content = %q, want replacement", got)
	}
}


func TestChildFrameNavigationDetachesNestedDescendantFrames(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/parent":
			_, _ = io.WriteString(w, "<html><body><iframe></iframe></body></html>")
		case "/nested":
			_, _ = io.WriteString(w, "<html><body><iframe></iframe></body></html>")
		case "/grandchild":
			_, _ = io.WriteString(w, "<html><body><p>grandchild</p></body></html>")
		case "/replacement":
			_, _ = io.WriteString(w, "<html><body><p>replacement</p></body></html>")
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	browser, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil {
		t.Fatal(err)
	}
	if err := page.Navigate(context.Background(), server.URL+"/parent"); err != nil {
		t.Fatalf("parent Navigate: %v", err)
	}
	child := page.MainFrame().Children()[0]
	if err := child.Navigate(context.Background(), server.URL+"/nested"); err != nil {
		t.Fatalf("nested child Navigate: %v", err)
	}
	grandchild := child.Children()[0]
	if grandchild.IsDetached() {
		t.Fatal("grandchild unexpectedly detached before ancestor navigation")
	}
	if err := grandchild.Navigate(context.Background(), server.URL+"/grandchild"); err != nil {
		t.Fatalf("grandchild Navigate: %v", err)
	}
	grandchildSession := grandchild.parserSession
	if grandchildSession == nil || grandchildSession.owner == nil || grandchild.runtimeCancel == nil {
		t.Fatal("grandchild did not retain its committed parser Runtime")
	}
	grandchildOwnerDone := grandchildSession.owner.done
	if err := child.Navigate(context.Background(), server.URL+"/replacement"); err != nil {
		t.Fatalf("replacement child Navigate: %v", err)
	}
	if !grandchild.IsDetached() {
		t.Fatal("grandchild remained attached after its ancestor Document was replaced")
	}
	if grandchild.Parent() != nil {
		t.Fatal("detached grandchild retained a parent Frame")
	}
	if grandchild.parserSession != nil || grandchild.runtimeCancel != nil {
		t.Fatal("detached grandchild retained its parser Runtime")
	}
	select {
	case <-grandchildOwnerDone:
	default:
		t.Fatal("ancestor replacement did not stop the grandchild Runtime owner")
	}
	if got := len(grandchild.Children()); got != 0 {
		t.Fatalf("detached grandchild retained %d child Frames", got)
	}
	if got := child.Children(); len(got) != 0 {
		t.Fatalf("replacement child retained %d descendants, want none", len(got))
	}
	if doc := child.Document(); doc == nil || doc.QuerySelector("p") == nil {
		t.Fatal("child Frame did not expose its replacement Document")
	}
}


func TestChildFrameReplacementCancelsNestedDescendantNavigation(t *testing.T) {
	requestStarted := make(chan struct{})
	requestCanceled := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/parent":
			_, _ = io.WriteString(w, "<html><body><iframe></iframe></body></html>")
		case "/nested":
			_, _ = io.WriteString(w, "<html><body><iframe></iframe></body></html>")
		case "/stable":
			_, _ = io.WriteString(w, "<html><body><p>stable grandchild</p></body></html>")
		case "/replacement":
			_, _ = io.WriteString(w, "<html><body><p>replacement</p></body></html>")
		case "/slow":
			close(requestStarted)
			<-r.Context().Done()
			close(requestCanceled)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	browser, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil {
		t.Fatal(err)
	}
	if err := page.Navigate(context.Background(), server.URL+"/parent"); err != nil {
		t.Fatalf("parent Navigate: %v", err)
	}
	child := page.MainFrame().Children()[0]
	if err := child.Navigate(context.Background(), server.URL+"/nested"); err != nil {
		t.Fatalf("nested child Navigate: %v", err)
	}
	grandchild := child.Children()[0]
	if err := grandchild.Navigate(context.Background(), server.URL+"/stable"); err != nil {
		t.Fatalf("initial grandchild Navigate: %v", err)
	}
	stableDocument, stableURL := grandchild.Document(), grandchild.URL()
	stableSession := grandchild.parserSession
	if stableDocument == nil || stableSession == nil || stableSession.owner == nil || grandchild.runtimeCancel == nil {
		t.Fatal("grandchild did not retain its committed Document and Runtime")
	}
	stableOwnerDone := stableSession.owner.done

	descendantResult := make(chan error, 1)
	go func() {
		descendantResult <- grandchild.Navigate(context.Background(), server.URL+"/slow")
	}()
	select {
	case <-requestStarted:
	case <-time.After(2 * time.Second):
		t.Fatal("grandchild navigation did not reach the server")
	}

	if err := child.Navigate(context.Background(), server.URL+"/replacement"); err != nil {
		t.Fatalf("replacement child Navigate: %v", err)
	}
	select {
	case err := <-descendantResult:
		if err == nil {
			t.Fatal("grandchild navigation succeeded after its ancestor Document was replaced")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("grandchild navigation did not stop after recursive detach")
	}
	select {
	case <-requestCanceled:
	case <-time.After(2 * time.Second):
		t.Fatal("detaching the grandchild did not cancel its in-flight resource request")
	}
	if !grandchild.IsDetached() {
		t.Fatal("grandchild remained attached after ancestor replacement")
	}
	if grandchild.Parent() != nil {
		t.Fatal("detached grandchild retained a parent Frame")
	}
	select {
	case <-stableOwnerDone:
	default:
		t.Fatal("ancestor replacement did not stop the grandchild's committed Runtime owner")
	}
	if grandchild.parserSession != nil || grandchild.runtimeCancel != nil {
		t.Fatal("detached grandchild retained its previously committed Runtime")
	}
	if grandchild.Document() != stableDocument || grandchild.URL() != stableURL {
		t.Fatal("ancestor replacement changed the grandchild's last committed Document or URL snapshot")
	}
}


// Stage 2799: Page.Close cancels an active child-frame fetch without replacing
// the last committed child Document or URL snapshot.
func TestPageCloseCancelsInFlightChildFrameNavigationAndPreservesSnapshot(t *testing.T) {
	candidateStarted := make(chan struct{})
	candidateCanceled := make(chan struct{})
	var canceledOnce sync.Once
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/parent":
			_, _ = io.WriteString(w, "<html><body><iframe></iframe></body></html>")
		case "/child-stable":
			_, _ = io.WriteString(w, "<html><head><title>stable child</title></head><body>stable</body></html>")
		case "/child-candidate":
			w.WriteHeader(http.StatusOK)
			_, _ = io.WriteString(w, "<html><body>candidate")
			if flusher, ok := w.(http.Flusher); ok {
				flusher.Flush()
			}
			close(candidateStarted)
			<-r.Context().Done()
			canceledOnce.Do(func() { close(candidateCanceled) })
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	browser, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil {
		t.Fatal(err)
	}
	if err := page.Navigate(context.Background(), server.URL+"/parent"); err != nil {
		t.Fatalf("parent Navigate: %v", err)
	}
	children := page.MainFrame().Children()
	if len(children) != 1 {
		t.Fatalf("parent has %d child Frames, want 1", len(children))
	}
	child := children[0]
	if err := child.Navigate(context.Background(), server.URL+"/child-stable"); err != nil {
		t.Fatalf("stable child Navigate: %v", err)
	}
	stableDocument, stableURL := child.Document(), child.URL()
	if stableDocument == nil || stableURL != server.URL+"/child-stable" {
		t.Fatalf("stable child snapshot = (%p, %q), want a committed document and stable URL", stableDocument, stableURL)
	}
	stableSession := child.parserSession
	if stableSession == nil || stableSession.owner == nil || child.runtimeCancel == nil {
		t.Fatal("stable child has no committed parser Runtime to retire")
	}
	stableOwnerDone := stableSession.owner.done

	navigationResult := make(chan error, 1)
	go func() {
		navigationResult <- child.Navigate(context.Background(), server.URL+"/child-candidate")
	}()
	select {
	case <-candidateStarted:
	case <-time.After(3 * time.Second):
		t.Fatal("candidate child navigation did not reach the server")
	}

	closeResult := make(chan error, 1)
	go func() { closeResult <- page.Close() }()
	select {
	case err := <-closeResult:
		if err != nil {
			t.Fatalf("Page.Close: %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("Page.Close did not finish after canceling child navigation")
	}
	select {
	case err := <-navigationResult:
		if err == nil {
			t.Fatal("child navigation succeeded after Page.Close")
		}
	case <-time.After(3 * time.Second):
		t.Fatal("in-flight child navigation did not return after Page.Close")
	}
	select {
	case <-candidateCanceled:
	case <-time.After(3 * time.Second):
		t.Fatal("Page.Close did not cancel the child-frame HTTP request")
	}

	if child.Document() != stableDocument || child.URL() != stableURL {
		t.Fatal("Page.Close or canceled child navigation replaced the last committed child snapshot")
	}
	if child.parserSession != nil || child.runtimeCancel != nil {
		t.Fatal("Page.Close retained the child's committed parser Runtime")
	}
	select {
	case <-stableOwnerDone:
	default:
		t.Fatal("Page.Close returned before the committed child Runtime owner exited")
	}
	if !child.IsDetached() || child.Parent() != nil || len(child.Children()) != 0 {
		t.Fatal("Page.Close did not leave the child Frame recursively detached")
	}
}


// Stage 2800: Page.Close cancels concurrent in-flight navigations in nested
// child Frames while retaining each Frame's last committed snapshot.
func TestPageCloseCancelsConcurrentNestedFrameNavigationsAndPreservesSnapshots(t *testing.T) {
	started := []chan struct{}{make(chan struct{}), make(chan struct{})}
	canceled := []chan struct{}{make(chan struct{}), make(chan struct{})}
	var canceledOnce [2]sync.Once
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/parent":
			_, _ = io.WriteString(w, "<html><body><iframe></iframe></body></html>")
		case "/child-stable":
			_, _ = io.WriteString(w, "<html><body><iframe></iframe></body></html>")
		case "/grandchild-stable":
			_, _ = io.WriteString(w, "<html><body>stable grandchild</body></html>")
		case "/child-pending", "/grandchild-pending":
			index := 0
			if r.URL.Path == "/grandchild-pending" {
				index = 1
			}
			w.WriteHeader(http.StatusOK)
			_, _ = io.WriteString(w, "<html><body>pending")
			if flusher, ok := w.(http.Flusher); ok {
				flusher.Flush()
			}
			close(started[index])
			<-r.Context().Done()
			canceledOnce[index].Do(func() { close(canceled[index]) })
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	browser, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil {
		t.Fatal(err)
	}
	if err := page.Navigate(context.Background(), server.URL+"/parent"); err != nil {
		t.Fatalf("parent Navigate: %v", err)
	}
	children := page.MainFrame().Children()
	if len(children) != 1 {
		t.Fatalf("parent has %d child Frames, want 1", len(children))
	}
	child := children[0]
	if err := child.Navigate(context.Background(), server.URL+"/child-stable"); err != nil {
		t.Fatalf("stable child Navigate: %v", err)
	}
	grandchildren := child.Children()
	if len(grandchildren) != 1 {
		t.Fatalf("child has %d grandchild Frames, want 1", len(grandchildren))
	}
	grandchild := grandchildren[0]
	if err := grandchild.Navigate(context.Background(), server.URL+"/grandchild-stable"); err != nil {
		t.Fatalf("stable grandchild Navigate: %v", err)
	}
	childDocument, childURL := child.Document(), child.URL()
	grandchildDocument, grandchildURL := grandchild.Document(), grandchild.URL()
	if childDocument == nil || grandchildDocument == nil {
		t.Fatal("expected committed child and grandchild Documents")
	}

	results := []chan error{make(chan error, 1), make(chan error, 1)}
	go func() { results[0] <- child.Navigate(context.Background(), server.URL+"/child-pending") }()
	go func() { results[1] <- grandchild.Navigate(context.Background(), server.URL+"/grandchild-pending") }()
	for i := range started {
		select {
		case <-started[i]:
		case <-time.After(3 * time.Second):
			t.Fatalf("nested Frame navigation %d did not reach the server", i)
		}
	}

	closeResult := make(chan error, 1)
	go func() { closeResult <- page.Close() }()
	select {
	case err := <-closeResult:
		if err != nil {
			t.Fatalf("Page.Close: %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Page.Close did not finish after canceling nested Frame navigations")
	}
	for i := range results {
		select {
		case err := <-results[i]:
			if err == nil {
				t.Fatalf("nested Frame navigation %d succeeded after Page.Close", i)
			}
		case <-time.After(3 * time.Second):
			t.Fatalf("nested Frame navigation %d did not return after Page.Close", i)
		}
		select {
		case <-canceled[i]:
		case <-time.After(3 * time.Second):
			t.Fatalf("Page.Close did not cancel nested Frame request %d", i)
		}
	}
	if child.Document() != childDocument || child.URL() != childURL {
		t.Fatal("Page.Close or canceled navigation replaced the child snapshot")
	}
	if grandchild.Document() != grandchildDocument || grandchild.URL() != grandchildURL {
		t.Fatal("Page.Close or canceled navigation replaced the grandchild snapshot")
	}
	if !child.IsDetached() || !grandchild.IsDetached() {
		t.Fatal("Page.Close did not detach both child and grandchild Frames")
	}
}


// Stage 2801: closing the Page reentrantly from the child document's request
// observer must prevent that candidate from reaching the Frame commit boundary.
func TestPageCloseFromChildNavigationRequestObserverPreventsCommit(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/parent":
			_, _ = io.WriteString(w, "<html><body><iframe></iframe></body></html>")
		case "/stable":
			_, _ = io.WriteString(w, "<html><body>stable child</body></html>")
		case "/candidate":
			_, _ = io.WriteString(w, "<html><body>candidate child</body></html>")
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }
	if err := page.Navigate(context.Background(), server.URL+"/parent"); err != nil {
		t.Fatalf("parent Navigate: %v", err)
	}
	children := page.MainFrame().Children()
	if len(children) != 1 { t.Fatalf("parent child Frames = %d, want 1", len(children)) }
	child := children[0]
	if err := child.Navigate(context.Background(), server.URL+"/stable"); err != nil {
		t.Fatalf("stable child Navigate: %v", err)
	}
	stableDocument, stableURL := child.Document(), child.URL()
	if stableDocument == nil || stableURL != server.URL+"/stable" {
		t.Fatalf("stable child snapshot = (%p, %q)", stableDocument, stableURL)
	}

	closeCalls, laterObservers := 0, 0
	page.OnRequest(func(request *http.Request, _ *http.Response) {
		if request.URL == nil || request.URL.Path != "/candidate" { return }
		closeCalls++
		if err := page.Close(); err != nil {
			t.Errorf("Page.Close from child request observer: %v", err)
		}
	})
	page.OnRequest(func(request *http.Request, _ *http.Response) {
		if request.URL != nil && request.URL.Path == "/candidate" { laterObservers++ }
	})

	err = child.Navigate(context.Background(), server.URL+"/candidate")
	if err == nil { t.Fatal("child navigation succeeded after Page.Close in its request observer") }
	if closeCalls != 1 { t.Fatalf("Page.Close observer calls = %d, want 1", closeCalls) }
	if laterObservers != 0 {
		t.Fatalf("request observers after reentrant Page.Close = %d, want 0", laterObservers)
	}
	if child.Document() != stableDocument || child.URL() != stableURL {
		t.Fatal("candidate navigation replaced the last committed child snapshot after Page.Close")
	}
	if !child.IsDetached() { t.Fatal("child Frame was not detached by Page.Close") }
}


// Stage 2802: Page.Close must complete while a child response observer is
// blocked, and the observer must not resume dispatch against the closed Page.
func TestPageCloseWhileChildNavigationRequestObserverIsBlocked(t *testing.T) {
	observerEntered := make(chan struct{})
	releaseObserver := make(chan struct{})
	var observerOnce sync.Once
	var releaseObserverOnce sync.Once
	releaseBlockedObserver := func() {
		releaseObserverOnce.Do(func() { close(releaseObserver) })
	}
	defer releaseBlockedObserver()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/parent":
			_, _ = io.WriteString(w, "<html><body><iframe></iframe></body></html>")
		case "/stable":
			_, _ = io.WriteString(w, "<html><body>stable child</body></html>")
		case "/candidate":
			_, _ = io.WriteString(w, "<html><body>candidate child</body></html>")
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }
	if err := page.Navigate(context.Background(), server.URL+"/parent"); err != nil {
		t.Fatalf("parent Navigate: %v", err)
	}
	children := page.MainFrame().Children()
	if len(children) != 1 { t.Fatalf("parent child Frames = %d, want 1", len(children)) }
	child := children[0]
	if err := child.Navigate(context.Background(), server.URL+"/stable"); err != nil {
		t.Fatalf("stable child Navigate: %v", err)
	}
	stableDocument, stableURL := child.Document(), child.URL()

	laterObservers := 0
	page.OnRequest(func(request *http.Request, _ *http.Response) {
		if request.URL == nil || request.URL.Path != "/candidate" { return }
		observerOnce.Do(func() { close(observerEntered) })
		<-releaseObserver
	})
	page.OnRequest(func(request *http.Request, _ *http.Response) {
		if request.URL != nil && request.URL.Path == "/candidate" { laterObservers++ }
	})

	navigationResult := make(chan error, 1)
	go func() { navigationResult <- child.Navigate(context.Background(), server.URL+"/candidate") }()
	select {
	case <-observerEntered:
	case <-time.After(2 * time.Second):
		t.Fatal("candidate child response observer did not start")
	}

	closeResults := make(chan error, 2)
	var closeStart sync.WaitGroup
	closeStart.Add(2)
	for i := 0; i < 2; i++ {
		go func() {
			closeStart.Done()
			closeResults <- page.Close()
		}()
	}
	closeStart.Wait()
	for i := 0; i < 2; i++ {
		select {
		case err := <-closeResults:
			if err != nil { t.Fatalf("concurrent Page.Close while request observer was blocked: %v", err) }
		case <-time.After(2 * time.Second):
			releaseBlockedObserver()
			t.Fatal("concurrent Page.Close calls did not both complete while a child request observer was blocked")
		}
	}
	releaseBlockedObserver()

	select {
	case err := <-navigationResult:
		if err == nil { t.Fatal("child navigation succeeded after Page.Close") }
	case <-time.After(2 * time.Second):
		t.Fatal("child navigation did not finish after its observer was released")
	}
	if laterObservers != 0 {
		t.Fatalf("request observers dispatched after Page.Close = %d, want 0", laterObservers)
	}
	if child.Document() != stableDocument || child.URL() != stableURL {
		t.Fatal("child navigation changed the last committed snapshot after Page.Close")
	}
	if !child.IsDetached() { t.Fatal("child Frame was not detached by Page.Close") }
}


// Stage 2804: shutdown during a child stylesheet fetch must cancel the
// outstanding subresource and leave the last committed child Document intact.
func TestPageCloseCancelsInFlightChildStylesheetNavigation(t *testing.T) {
	stylesheetStarted := make(chan struct{})
	stylesheetCanceled := make(chan struct{})
	var startedOnce sync.Once
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/parent":
			_, _ = io.WriteString(w, "<html><body><iframe></iframe></body></html>")
		case "/stable":
			_, _ = io.WriteString(w, "<html><body>stable child</body></html>")
		case "/candidate":
			_, _ = io.WriteString(w, "<html><head><link rel='stylesheet' href='/blocked.css'></head><body>candidate</body></html>")
		case "/blocked.css":
			startedOnce.Do(func() { close(stylesheetStarted) })
			<-r.Context().Done()
			close(stylesheetCanceled)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }
	if err := page.Navigate(context.Background(), server.URL+"/parent"); err != nil {
		t.Fatalf("parent Navigate: %v", err)
	}
	children := page.MainFrame().Children()
	if len(children) != 1 { t.Fatalf("parent child Frames = %d, want 1", len(children)) }
	child := children[0]
	if err := child.Navigate(context.Background(), server.URL+"/stable"); err != nil {
		t.Fatalf("stable child Navigate: %v", err)
	}
	stableDocument, stableURL := child.Document(), child.URL()

	navigationResult := make(chan error, 1)
	go func() { navigationResult <- child.Navigate(context.Background(), server.URL+"/candidate") }()
	select {
	case <-stylesheetStarted:
	case <-time.After(3 * time.Second):
		t.Fatal("child stylesheet request did not start")
	}

	if err := page.Close(); err != nil { t.Fatalf("Page.Close during child stylesheet fetch: %v", err) }
	select {
	case <-stylesheetCanceled:
	case <-time.After(3 * time.Second):
		t.Fatal("Page.Close did not cancel the in-flight child stylesheet request")
	}
	select {
	case err := <-navigationResult:
		if err == nil { t.Fatal("child navigation succeeded after Page.Close canceled its stylesheet") }
	case <-time.After(3 * time.Second):
		t.Fatal("child navigation did not return after stylesheet cancellation")
	}
	if child.Document() != stableDocument || child.URL() != stableURL {
		t.Fatal("canceled stylesheet navigation replaced the last committed child snapshot")
	}
	if !child.IsDetached() { t.Fatal("Page.Close did not detach the child Frame") }
}


// Stage 2805: Page shutdown must cancel nested CSS @import fetches belonging
// to an uncommitted child-frame navigation.
func TestPageCloseCancelsInFlightChildStylesheetImport(t *testing.T) {
	importStarted := make(chan struct{})
	importCanceled := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/parent":
			_, _ = io.WriteString(w, "<html><body><iframe></iframe></body></html>")
		case "/stable":
			_, _ = io.WriteString(w, "<html><body>stable child</body></html>")
		case "/candidate":
			_, _ = io.WriteString(w, "<html><head><link rel='stylesheet' href='/root.css'></head><body>candidate</body></html>")
		case "/root.css":
			w.Header().Set("Content-Type", "text/css")
			_, _ = io.WriteString(w, "@import url('/blocked-import.css'); body { color: red; }")
		case "/blocked-import.css":
			close(importStarted)
			<-r.Context().Done()
			close(importCanceled)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	browser, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil {
		t.Fatal(err)
	}
	if err := page.Navigate(context.Background(), server.URL+"/parent"); err != nil {
		t.Fatalf("parent Navigate: %v", err)
	}
	children := page.MainFrame().Children()
	if len(children) != 1 {
		t.Fatalf("parent child Frames = %d, want 1", len(children))
	}
	child := children[0]
	if err := child.Navigate(context.Background(), server.URL+"/stable"); err != nil {
		t.Fatalf("stable child Navigate: %v", err)
	}
	stableDocument, stableURL := child.Document(), child.URL()

	navigationResult := make(chan error, 1)
	go func() {
		navigationResult <- child.Navigate(context.Background(), server.URL+"/candidate")
	}()
	select {
	case <-importStarted:
	case <-time.After(3 * time.Second):
		t.Fatal("nested child stylesheet import did not start")
	}

	if err := page.Close(); err != nil {
		t.Fatalf("Page.Close during child stylesheet import: %v", err)
	}
	select {
	case <-importCanceled:
	case <-time.After(3 * time.Second):
		t.Fatal("Page.Close did not cancel the nested child stylesheet import")
	}
	select {
	case err := <-navigationResult:
		if err == nil {
			t.Fatal("child navigation succeeded after Page.Close canceled its stylesheet import")
		}
	case <-time.After(3 * time.Second):
		t.Fatal("child navigation did not return after stylesheet import cancellation")
	}
	if child.Document() != stableDocument || child.URL() != stableURL {
		t.Fatal("canceled stylesheet import navigation replaced the last committed child snapshot")
	}
	if !child.IsDetached() {
		t.Fatal("Page.Close did not detach the child Frame")
	}
}



func TestPageCloseCancelsNestedFrameStylesheetImport(t *testing.T) {
	importStarted := make(chan struct{})
	importCanceled := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/parent":
			_, _ = io.WriteString(w, "<html><body><iframe></iframe></body></html>")
		case "/child":
			_, _ = io.WriteString(w, "<html><body><iframe></iframe></body></html>")
		case "/grandchild-stable":
			_, _ = io.WriteString(w, "<html><body>stable grandchild</body></html>")
		case "/grandchild-candidate":
			_, _ = io.WriteString(w, "<html><head><link rel='stylesheet' href='/grandchild-root.css'></head><body>candidate</body></html>")
		case "/grandchild-root.css":
			w.Header().Set("Content-Type", "text/css")
			_, _ = io.WriteString(w, "@import url('/blocked-grandchild-import.css'); body { color: red; }")
		case "/blocked-grandchild-import.css":
			close(importStarted)
			<-r.Context().Done()
			close(importCanceled)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }
	if err := page.Navigate(context.Background(), server.URL+"/parent"); err != nil {
		t.Fatalf("parent Navigate: %v", err)
	}
	child := page.MainFrame().Children()[0]
	if err := child.Navigate(context.Background(), server.URL+"/child"); err != nil {
		t.Fatalf("child Navigate: %v", err)
	}
	grandchildren := child.Children()
	if len(grandchildren) != 1 {
		t.Fatalf("child grandchild Frames = %d, want 1", len(grandchildren))
	}
	grandchild := grandchildren[0]
	if err := grandchild.Navigate(context.Background(), server.URL+"/grandchild-stable"); err != nil {
		t.Fatalf("stable grandchild Navigate: %v", err)
	}
	stableDocument, stableURL := grandchild.Document(), grandchild.URL()

	navigationResult := make(chan error, 1)
	go func() {
		navigationResult <- grandchild.Navigate(context.Background(), server.URL+"/grandchild-candidate")
	}()
	select {
	case <-importStarted:
	case <-time.After(3 * time.Second):
		t.Fatal("grandchild stylesheet import did not start")
	}

	if err := page.Close(); err != nil {
		t.Fatalf("Page.Close during grandchild stylesheet import: %v", err)
	}
	select {
	case <-importCanceled:
	case <-time.After(3 * time.Second):
		t.Fatal("Page.Close did not cancel the grandchild stylesheet import")
	}
	select {
	case err := <-navigationResult:
		if err == nil {
			t.Fatal("grandchild navigation succeeded after Page.Close canceled its stylesheet import")
		}
	case <-time.After(3 * time.Second):
		t.Fatal("grandchild navigation did not return after stylesheet import cancellation")
	}
	if grandchild.Document() != stableDocument || grandchild.URL() != stableURL {
		t.Fatal("canceled stylesheet import navigation replaced the committed grandchild snapshot")
	}
	if !grandchild.IsDetached() || grandchild.Parent() != nil {
		t.Fatal("Page.Close did not detach the grandchild Frame")
	}
}

// Stage 2806: Page shutdown must cancel image fetches owned by an uncommitted
// child-frame navigation, just as it cancels document and stylesheet loads.
func TestPageCloseCancelsInFlightChildImageNavigation(t *testing.T) {
	imageStarted := make(chan struct{})
	imageCanceled := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/parent":
			_, _ = io.WriteString(w, "<html><body><iframe></iframe></body></html>")
		case "/stable":
			_, _ = io.WriteString(w, "<html><body>stable child</body></html>")
		case "/candidate":
			_, _ = io.WriteString(w, "<html><body><img src='/blocked-image.png'></body></html>")
		case "/blocked-image.png":
			close(imageStarted)
			<-r.Context().Done()
			close(imageCanceled)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	browser, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil {
		t.Fatal(err)
	}
	if err := page.Navigate(context.Background(), server.URL+"/parent"); err != nil {
		t.Fatalf("parent Navigate: %v", err)
	}
	children := page.MainFrame().Children()
	if len(children) != 1 {
		t.Fatalf("parent child Frames = %d, want 1", len(children))
	}
	child := children[0]
	if err := child.Navigate(context.Background(), server.URL+"/stable"); err != nil {
		t.Fatalf("stable child Navigate: %v", err)
	}
	stableDocument, stableURL := child.Document(), child.URL()

	navigationResult := make(chan error, 1)
	go func() {
		navigationResult <- child.Navigate(context.Background(), server.URL+"/candidate")
	}()
	select {
	case <-imageStarted:
	case <-time.After(3 * time.Second):
		t.Fatal("child image request did not start")
	}

	if err := page.Close(); err != nil {
		t.Fatalf("Page.Close during child image fetch: %v", err)
	}
	select {
	case <-imageCanceled:
	case <-time.After(3 * time.Second):
		t.Fatal("Page.Close did not cancel the child image request")
	}
	select {
	case err := <-navigationResult:
		if err == nil {
			t.Fatal("child navigation succeeded after Page.Close canceled its image request")
		}
	case <-time.After(3 * time.Second):
		t.Fatal("child navigation did not return after image request cancellation")
	}
	if child.Document() != stableDocument || child.URL() != stableURL {
		t.Fatal("canceled image navigation replaced the last committed child snapshot")
	}
	if !child.IsDetached() {
		t.Fatal("Page.Close did not detach the child Frame")
	}
}



func TestPageCloseCancelsNestedFrameImageNavigation(t *testing.T) {
	imageStarted := make(chan struct{})
	imageCanceled := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/parent":
			_, _ = io.WriteString(w, "<html><body><iframe></iframe></body></html>")
		case "/child":
			_, _ = io.WriteString(w, "<html><body><iframe></iframe></body></html>")
		case "/grandchild-stable":
			_, _ = io.WriteString(w, "<html><body>stable grandchild</body></html>")
		case "/grandchild-candidate":
			_, _ = io.WriteString(w, "<html><body><img src='/blocked-grandchild-image.png'></body></html>")
		case "/blocked-grandchild-image.png":
			close(imageStarted)
			<-r.Context().Done()
			close(imageCanceled)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }
	if err := page.Navigate(context.Background(), server.URL+"/parent"); err != nil {
		t.Fatalf("parent Navigate: %v", err)
	}
	child := page.MainFrame().Children()[0]
	if err := child.Navigate(context.Background(), server.URL+"/child"); err != nil {
		t.Fatalf("child Navigate: %v", err)
	}
	grandchildren := child.Children()
	if len(grandchildren) != 1 {
		t.Fatalf("child grandchild Frames = %d, want 1", len(grandchildren))
	}
	grandchild := grandchildren[0]
	if err := grandchild.Navigate(context.Background(), server.URL+"/grandchild-stable"); err != nil {
		t.Fatalf("stable grandchild Navigate: %v", err)
	}
	stableDocument, stableURL := grandchild.Document(), grandchild.URL()

	navigationResult := make(chan error, 1)
	go func() {
		navigationResult <- grandchild.Navigate(context.Background(), server.URL+"/grandchild-candidate")
	}()
	select {
	case <-imageStarted:
	case <-time.After(3 * time.Second):
		t.Fatal("grandchild image request did not start")
	}

	if err := page.Close(); err != nil {
		t.Fatalf("Page.Close during grandchild image fetch: %v", err)
	}
	select {
	case <-imageCanceled:
	case <-time.After(3 * time.Second):
		t.Fatal("Page.Close did not cancel the grandchild image request")
	}
	select {
	case err := <-navigationResult:
		if err == nil {
			t.Fatal("grandchild navigation succeeded after Page.Close canceled its image request")
		}
	case <-time.After(3 * time.Second):
		t.Fatal("grandchild navigation did not return after image request cancellation")
	}
	if grandchild.Document() != stableDocument || grandchild.URL() != stableURL {
		t.Fatal("canceled image navigation replaced the committed grandchild snapshot")
	}
	if !grandchild.IsDetached() || grandchild.Parent() != nil {
		t.Fatal("Page.Close did not detach the grandchild Frame")
	}
}


func TestPageCloseCancelsNestedFrameCSSBackgroundImage(t *testing.T) {
	imageStarted := make(chan struct{})
	imageCanceled := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/parent":
			_, _ = io.WriteString(w, "<html><body><iframe></iframe></body></html>")
		case "/child":
			_, _ = io.WriteString(w, "<html><body><iframe></iframe></body></html>")
		case "/grandchild-stable":
			_, _ = io.WriteString(w, "<html><body>stable grandchild</body></html>")
		case "/grandchild-candidate":
			_, _ = io.WriteString(w, "<html><head><link rel='stylesheet' href='/grandchild.css'></head><body>candidate</body></html>")
		case "/grandchild.css":
			w.Header().Set("Content-Type", "text/css")
			_, _ = io.WriteString(w, "body { background-image: url('/blocked-grandchild-background.png'); }")
		case "/blocked-grandchild-background.png":
			close(imageStarted)
			<-r.Context().Done()
			close(imageCanceled)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }
	if err := page.Navigate(context.Background(), server.URL+"/parent"); err != nil {
		t.Fatalf("parent Navigate: %v", err)
	}
	child := page.MainFrame().Children()[0]
	if err := child.Navigate(context.Background(), server.URL+"/child"); err != nil {
		t.Fatalf("child Navigate: %v", err)
	}
	grandchildren := child.Children()
	if len(grandchildren) != 1 {
		t.Fatalf("child grandchild Frames = %d, want 1", len(grandchildren))
	}
	grandchild := grandchildren[0]
	if err := grandchild.Navigate(context.Background(), server.URL+"/grandchild-stable"); err != nil {
		t.Fatalf("stable grandchild Navigate: %v", err)
	}
	stableDocument, stableURL := grandchild.Document(), grandchild.URL()

	navigationResult := make(chan error, 1)
	go func() {
		navigationResult <- grandchild.Navigate(context.Background(), server.URL+"/grandchild-candidate")
	}()
	select {
	case <-imageStarted:
	case <-time.After(3 * time.Second):
		t.Fatal("grandchild CSS background image request did not start")
	}

	if err := page.Close(); err != nil {
		t.Fatalf("Page.Close during grandchild CSS background image fetch: %v", err)
	}
	select {
	case <-imageCanceled:
	case <-time.After(3 * time.Second):
		t.Fatal("Page.Close did not cancel the grandchild CSS background image request")
	}
	select {
	case err := <-navigationResult:
		if err == nil {
			t.Fatal("grandchild navigation succeeded after Page.Close canceled its CSS background image")
		}
	case <-time.After(3 * time.Second):
		t.Fatal("grandchild navigation did not return after CSS background image cancellation")
	}
	if grandchild.Document() != stableDocument || grandchild.URL() != stableURL {
		t.Fatal("canceled CSS background image navigation replaced the committed grandchild snapshot")
	}
	if !grandchild.IsDetached() || grandchild.Parent() != nil {
		t.Fatal("Page.Close did not detach the grandchild Frame")
	}
}

// Stage 2807: child CSS background images are discovered after stylesheet
// preparation and must remain owned by the cancelable navigation transaction.
func TestPageCloseCancelsInFlightChildCSSBackgroundImage(t *testing.T) {
	imageStarted := make(chan struct{})
	imageCanceled := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/parent":
			_, _ = io.WriteString(w, "<html><body><iframe></iframe></body></html>")
		case "/stable":
			_, _ = io.WriteString(w, "<html><body>stable child</body></html>")
		case "/candidate":
			_, _ = io.WriteString(w, "<html><head><link rel='stylesheet' href='/candidate.css'></head><body>candidate</body></html>")
		case "/candidate.css":
			w.Header().Set("Content-Type", "text/css")
			_, _ = io.WriteString(w, "body { background-image: url('/blocked-background.png'); }")
		case "/blocked-background.png":
			close(imageStarted)
			<-r.Context().Done()
			close(imageCanceled)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	browser, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil {
		t.Fatal(err)
	}
	if err := page.Navigate(context.Background(), server.URL+"/parent"); err != nil {
		t.Fatalf("parent Navigate: %v", err)
	}
	children := page.MainFrame().Children()
	if len(children) != 1 {
		t.Fatalf("parent child Frames = %d, want 1", len(children))
	}
	child := children[0]
	if err := child.Navigate(context.Background(), server.URL+"/stable"); err != nil {
		t.Fatalf("stable child Navigate: %v", err)
	}
	stableDocument, stableURL := child.Document(), child.URL()

	navigationResult := make(chan error, 1)
	go func() {
		navigationResult <- child.Navigate(context.Background(), server.URL+"/candidate")
	}()
	select {
	case <-imageStarted:
	case <-time.After(3 * time.Second):
		t.Fatal("child CSS background image request did not start")
	}

	if err := page.Close(); err != nil {
		t.Fatalf("Page.Close during child CSS background image fetch: %v", err)
	}
	select {
	case <-imageCanceled:
	case <-time.After(3 * time.Second):
		t.Fatal("Page.Close did not cancel the child CSS background image request")
	}
	select {
	case err := <-navigationResult:
		if err == nil {
			t.Fatal("child navigation succeeded after Page.Close canceled its CSS background image")
		}
	case <-time.After(3 * time.Second):
		t.Fatal("child navigation did not return after CSS background image cancellation")
	}
	if child.Document() != stableDocument || child.URL() != stableURL {
		t.Fatal("canceled CSS background image navigation replaced the committed child snapshot")
	}
	if !child.IsDetached() {
		t.Fatal("Page.Close did not detach the child Frame")
	}
}


// Stage 2811: replacing a child Document must retire its previous
// Runtime even when that Runtime is still executing a lifecycle handler.
func TestPageReadyStateChangeEventsTargetDocumentBeforeLoad(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, `<html><body><script>
			document.addEventListener("readystatechange", function() {
				document.body.setAttribute("document-state-" + document.readyState, "yes");
			});
			window.addEventListener("readystatechange", function() {
				document.body.setAttribute("window-state-" + document.readyState, "yes");
			});
			document.addEventListener("DOMContentLoaded", function() {
				document.body.setAttribute("dom-content-loaded-state", document.readyState);
			});
			window.addEventListener("load", function() {
				document.body.setAttribute("load-state", document.readyState);
			});
		</script></body></html>`)
	}))
	defer server.Close()

	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }
	if err := page.Navigate(context.Background(), server.URL); err != nil {
		t.Fatalf("Page.Navigate: %v", err)
	}
	body := page.Document().QuerySelector("body")
	if body == nil { t.Fatal("page body is missing") }
	for name, want := range map[string]string{
		"document-state-interactive": "yes",
		"document-state-complete": "yes",
		"dom-content-loaded-state": "interactive",
		"load-state": "complete",
	} {
		if got, ok := body.GetAttribute(name); !ok || got != want {
			t.Errorf("body attribute %q = %q, %v; want %q", name, got, ok, want)
		}
	}
	for _, state := range []string{"interactive", "complete"} {
		if _, ok := body.GetAttribute("window-state-" + state); ok {
			t.Errorf("readystatechange for Document.readyState=%s was dispatched on Window", state)
		}
	}
}

func TestChildFrameReadyStateChangeEventsTargetDocumentBeforeLoad(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/parent":
			_, _ = io.WriteString(w, `<html><body><iframe></iframe></body></html>`)
		case "/child":
			_, _ = io.WriteString(w, `<html><body><script>
				document.addEventListener("readystatechange", function() {
					document.body.setAttribute("document-state-" + document.readyState, "yes");
				});
				window.addEventListener("readystatechange", function() {
					document.body.setAttribute("window-state-" + document.readyState, "yes");
				});
				document.addEventListener("DOMContentLoaded", function() {
					document.body.setAttribute("dom-content-loaded-state", document.readyState);
				});
				window.addEventListener("load", function() {
					document.body.setAttribute("load-state", document.readyState);
				});
			</script></body></html>`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }
	if err := page.Navigate(context.Background(), server.URL+"/parent"); err != nil { t.Fatal(err) }
	children := page.MainFrame().Children()
	if len(children) != 1 { t.Fatalf("child Frame count = %d, want 1", len(children)) }
	child := children[0]
	if err := child.Navigate(context.Background(), server.URL+"/child"); err != nil {
		t.Fatalf("child Navigate: %v", err)
	}

	body := child.Document().QuerySelector("body")
	if body == nil { t.Fatal("child body is missing") }
	for name, want := range map[string]string{
		"document-state-interactive": "yes",
		"document-state-complete": "yes",
		"dom-content-loaded-state": "interactive",
		"load-state": "complete",
	} {
		if got, ok := body.GetAttribute(name); !ok || got != want {
			t.Errorf("body attribute %q = %q, %v; want %q", name, got, ok, want)
		}
	}
	for _, state := range []string{"interactive", "complete"} {
		if _, ok := body.GetAttribute("window-state-" + state); ok {
			t.Errorf("readystatechange for Document.readyState=%s was dispatched on Window", state)
		}
	}
}

func TestChildFrameNavigationReplacesRuntimeDuringDOMContentLoaded(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/parent":
			_, _ = io.WriteString(w, "<html><body><iframe></iframe></body></html>")
		case "/stable":
			_, _ = io.WriteString(w, "<html><body>stable child</body></html>")
		case "/blocking":
			_, _ = io.WriteString(w, `<html><body><div id="marker"></div><script>
				document.addEventListener('DOMContentLoaded', function() {
					document.getElementById('marker').setAttribute('data-started', 'yes');
					queueMicrotask(function() {
						document.getElementById('marker').setAttribute('data-microtask-started', 'yes');
						while (true) {}
					});
					while (true) {}
				});
			</script></body></html>`)
		case "/replacement":
			_, _ = io.WriteString(w, "<html><body><div id='replacement'>new document</div></body></html>")
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	browser, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil {
		t.Fatal(err)
	}
	if err := page.Navigate(context.Background(), server.URL+"/parent"); err != nil {
		t.Fatalf("parent Navigate: %v", err)
	}
	children := page.MainFrame().Children()
	if len(children) != 1 {
		t.Fatalf("parent child Frames = %d, want 1", len(children))
	}
	child := children[0]
	if err := child.Navigate(context.Background(), server.URL+"/stable"); err != nil {
		t.Fatalf("stable child Navigate: %v", err)
	}

	firstResult := make(chan error, 1)
	go func() { firstResult <- child.Navigate(context.Background(), server.URL+"/blocking") }()
	deadline := time.After(3 * time.Second)
	for {
		select {
		case <-deadline:
			t.Fatal("old child DOMContentLoaded handler did not start")
		default:
			if marker := child.Document().GetElementByID("marker"); marker != nil {
				if value, ok := marker.GetAttribute("data-started"); ok && value == "yes" {
					goto handlerStarted
				}
			}
			time.Sleep(time.Millisecond)
		}
	}

handlerStarted:
	secondResult := make(chan error, 1)
	go func() { secondResult <- child.Navigate(context.Background(), server.URL+"/replacement") }()
	select {
	case err := <-secondResult:
		if err != nil {
			t.Fatalf("replacement child navigation: %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("replacement navigation was blocked by the previous child Runtime")
	}
	select {
	case err := <-firstResult:
		if err != nil {
			t.Fatalf("already committed child navigation returned an error after Runtime replacement: %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("previous child navigation did not finish after its Runtime was retired")
	}
	doc := child.Document()
	if doc == nil || doc.GetElementByID("replacement") == nil {
		t.Fatal("replacement child Document was not retained after retiring the old Runtime")
	}
	if got := child.URL(); got != server.URL+"/replacement" {
		t.Fatalf("child URL = %q, want replacement URL %q", got, server.URL+"/replacement")
	}
}

// Stage 2810: Page shutdown must interrupt a child Runtime while a
// DOMContentLoaded handler is executing after the candidate has committed.
func TestPageCloseInterruptsChildFrameDOMContentLoadedHandler(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/parent":
			_, _ = io.WriteString(w, "<html><body><iframe></iframe></body></html>")
		case "/stable":
			_, _ = io.WriteString(w, "<html><body>stable child</body></html>")
		case "/candidate":
			_, _ = io.WriteString(w, `<html><body><div id="marker"></div><script>
				document.addEventListener('DOMContentLoaded', function() {
					document.getElementById('marker').setAttribute('data-started', 'yes');
					while (true) {}
				});
				window.addEventListener('load', function() {
					document.getElementById('marker').setAttribute('data-load', 'yes');
				});
			</script></body></html>`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	browser, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil {
		t.Fatal(err)
	}
	if err := page.Navigate(context.Background(), server.URL+"/parent"); err != nil {
		t.Fatalf("parent Navigate: %v", err)
	}
	children := page.MainFrame().Children()
	if len(children) != 1 {
		t.Fatalf("parent child Frames = %d, want 1", len(children))
	}
	child := children[0]
	if err := child.Navigate(context.Background(), server.URL+"/stable"); err != nil {
		t.Fatalf("stable child Navigate: %v", err)
	}

	navigationResult := make(chan error, 1)
	go func() {
		navigationResult <- child.Navigate(context.Background(), server.URL+"/candidate")
	}()

	deadline := time.After(3 * time.Second)
	handlerStarted := false
	for !handlerStarted {
		select {
		case <-deadline:
			t.Fatal("child DOMContentLoaded handler did not start")
		default:
			doc := child.Document()
			if doc != nil {
				if marker := doc.GetElementByID("marker"); marker != nil {
					if value, ok := marker.GetAttribute("data-started"); ok && value == "yes" {
						handlerStarted = true
						break
					}
				}
			}
			time.Sleep(time.Millisecond)
		}
	}

	closeDone := make(chan error, 1)
	go func() { closeDone <- page.Close() }()
	select {
	case err := <-closeDone:
		if err != nil {
			t.Fatalf("Page.Close while child DOMContentLoaded handler was executing: %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("Page.Close did not interrupt the executing child DOMContentLoaded handler")
	}
	select {
	case err := <-navigationResult:
		// The candidate was already committed before lifecycle dispatch. Page
		// shutdown may interrupt the post-commit event, but must not retroactively
		// turn the successful navigation into a failed commit.
		if err != nil {
			t.Fatalf("committed child navigation returned an error after Page.Close interrupted DOMContentLoaded: %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("child navigation did not return after Page.Close interrupted DOMContentLoaded")
	}
	if !child.IsDetached() {
		t.Fatal("Page.Close did not detach the child Frame")
	}
	if marker := child.Document().GetElementByID("marker"); marker != nil {
		if _, ok := marker.GetAttribute("data-load"); ok {
			t.Fatal("window load handler ran after Page.Close interrupted DOMContentLoaded")
		}
	}
}


func TestChildFrameRemovalInterruptsDOMContentLoadedAndSkipsLoad(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/parent":
			_, _ = io.WriteString(w, "<html><body><iframe></iframe></body></html>")
		case "/stable":
			_, _ = io.WriteString(w, "<html><body>stable child</body></html>")
		case "/candidate":
			_, _ = io.WriteString(w, `<html><body><div id="marker"></div><script>
				document.addEventListener('DOMContentLoaded', function() {
					document.getElementById('marker').setAttribute('data-started', 'yes');
					while (true) {}
				});
				window.addEventListener('load', function() {
					document.getElementById('marker').setAttribute('data-load', 'yes');
				});
			</script></body></html>`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	browser, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil {
		t.Fatal(err)
	}
	if err := page.Navigate(context.Background(), server.URL+"/parent"); err != nil {
		t.Fatalf("parent Navigate: %v", err)
	}
	child := page.MainFrame().Children()[0]
	if err := child.Navigate(context.Background(), server.URL+"/stable"); err != nil {
		t.Fatalf("stable child Navigate: %v", err)
	}

	navigationResult := make(chan error, 1)
	go func() {
		navigationResult <- child.Navigate(context.Background(), server.URL+"/candidate")
	}()

	deadline := time.After(3 * time.Second)
	for {
		select {
		case <-deadline:
			t.Fatal("child DOMContentLoaded handler did not start")
		default:
			if marker := child.Document().GetElementByID("marker"); marker != nil {
				if value, ok := marker.GetAttribute("data-started"); ok && value == "yes" {
					goto handlerStarted
				}
			}
			time.Sleep(time.Millisecond)
		}
	}

handlerStarted:
	// Detach the committed child while its lifecycle handler is running. The
	// Frame observer must retire the Runtime so dispatch can stop and the
	// post-DOMContentLoaded active-frame check must suppress window load.
	parentDocument := page.Document()
	page.jsMu.Lock()
	body := parentDocument.QuerySelector("body")
	if body == nil {
		page.jsMu.Unlock()
		t.Fatal("parent Document body is missing")
	}
	body.node.RemoveChild(child.Element().node)
	page.reconcileFrameTreeAfterDOMMutation(parentDocument)
	page.jsMu.Unlock()

	select {
	case err := <-navigationResult:
		if err != nil {
			t.Fatalf("committed child navigation returned an error after iframe removal interrupted DOMContentLoaded: %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("child navigation did not return after iframe removal interrupted DOMContentLoaded")
	}
	if !child.IsDetached() {
		t.Fatal("removing the iframe did not detach the child Frame")
	}
	if marker := child.Document().GetElementByID("marker"); marker != nil {
		if _, ok := marker.GetAttribute("data-load"); ok {
			t.Fatal("window load handler ran after iframe removal interrupted DOMContentLoaded")
		}
	}
}


func TestPageCloseInterruptsChildFrameWindowLoadHandler(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/parent":
			_, _ = io.WriteString(w, "<html><body><iframe></iframe></body></html>")
		case "/stable":
			_, _ = io.WriteString(w, "<html><body>stable child</body></html>")
		case "/candidate":
			_, _ = io.WriteString(w, `<html><body><div id="marker"></div><script>
				window.addEventListener('load', function() {
					document.getElementById('marker').setAttribute('data-started', 'yes');
					while (true) {}
					document.getElementById('marker').setAttribute('data-after', 'yes');
				});
			</script></body></html>`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	browser, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil {
		t.Fatal(err)
	}
	if err := page.Navigate(context.Background(), server.URL+"/parent"); err != nil {
		t.Fatalf("parent Navigate: %v", err)
	}
	child := page.MainFrame().Children()[0]
	if err := child.Navigate(context.Background(), server.URL+"/stable"); err != nil {
		t.Fatalf("stable child Navigate: %v", err)
	}

	navigationResult := make(chan error, 1)
	go func() {
		navigationResult <- child.Navigate(context.Background(), server.URL+"/candidate")
	}()

	deadline := time.After(3 * time.Second)
	for {
		select {
		case <-deadline:
			t.Fatal("child window load handler did not start")
		default:
			if marker := child.Document().GetElementByID("marker"); marker != nil {
				if value, ok := marker.GetAttribute("data-started"); ok && value == "yes" {
					goto loadHandlerStarted
				}
			}
			time.Sleep(time.Millisecond)
		}
	}

loadHandlerStarted:
	closeDone := make(chan error, 1)
	go func() { closeDone <- page.Close() }()
	select {
	case err := <-closeDone:
		if err != nil {
			t.Fatalf("Page.Close while child window load handler was executing: %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("Page.Close did not interrupt the executing child window load handler")
	}
	select {
	case err := <-navigationResult:
		if err != nil {
			t.Fatalf("committed child navigation returned an error after Page.Close interrupted window load: %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("child navigation did not return after Page.Close interrupted window load")
	}
	if !child.IsDetached() {
		t.Fatal("Page.Close did not detach the child Frame")
	}
	if marker := child.Document().GetElementByID("marker"); marker != nil {
		if _, ok := marker.GetAttribute("data-after"); ok {
			t.Fatal("child window load handler continued after Page.Close")
		}
	}
}


func TestPageCloseInterruptsNestedChildFrameWindowLoadHandler(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/parent":
			_, _ = io.WriteString(w, "<html><body><iframe></iframe></body></html>")
		case "/outer":
			_, _ = io.WriteString(w, "<html><body><iframe></iframe></body></html>")
		case "/stable":
			_, _ = io.WriteString(w, "<html><body>stable nested child</body></html>")
		case "/candidate":
			_, _ = io.WriteString(w, `<html><body><div id="marker"></div><script>
				window.addEventListener('load', function() {
					document.getElementById('marker').setAttribute('data-started', 'yes');
					while (true) {}
					document.getElementById('marker').setAttribute('data-after', 'yes');
				});
			</script></body></html>`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	browser, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil {
		t.Fatal(err)
	}
	if err := page.Navigate(context.Background(), server.URL+"/parent"); err != nil {
		t.Fatalf("parent Navigate: %v", err)
	}
	outer := page.MainFrame().Children()[0]
	if err := outer.Navigate(context.Background(), server.URL+"/outer"); err != nil {
		t.Fatalf("outer child Navigate: %v", err)
	}
	nestedFrames := outer.Children()
	if len(nestedFrames) != 1 {
		t.Fatalf("nested child Frame count = %d, want 1", len(nestedFrames))
	}
	nested := nestedFrames[0]
	if err := nested.Navigate(context.Background(), server.URL+"/stable"); err != nil {
		t.Fatalf("stable nested child Navigate: %v", err)
	}

	navigationResult := make(chan error, 1)
	go func() {
		navigationResult <- nested.Navigate(context.Background(), server.URL+"/candidate")
	}()
	deadline := time.After(3 * time.Second)
	for {
		select {
		case <-deadline:
			t.Fatal("nested child window load handler did not start")
		default:
			if marker := nested.Document().GetElementByID("marker"); marker != nil {
				if value, ok := marker.GetAttribute("data-started"); ok && value == "yes" {
					goto nestedLoadHandlerStarted
				}
			}
			time.Sleep(time.Millisecond)
		}
	}

nestedLoadHandlerStarted:
	closeDone := make(chan error, 1)
	go func() { closeDone <- page.Close() }()
	select {
	case err := <-closeDone:
		if err != nil {
			t.Fatalf("Page.Close while nested child window load handler was executing: %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("Page.Close did not interrupt the nested child window load handler")
	}
	select {
	case err := <-navigationResult:
		if err != nil {
			t.Fatalf("committed nested child navigation returned an error after Page.Close: %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("nested child navigation did not return after Page.Close")
	}
	if !outer.IsDetached() || !nested.IsDetached() {
		t.Fatal("Page.Close did not detach the complete nested Frame subtree")
	}
	if marker := nested.Document().GetElementByID("marker"); marker != nil {
		if _, ok := marker.GetAttribute("data-after"); ok {
			t.Fatal("nested child window load handler continued after Page.Close")
		}
	}
}

// Stage 2809: Page shutdown must cancel a child navigation blocked fetching
// a parser-blocking external script, before the candidate can be committed.
// TestPageCloseCancelsChildFrameParserScriptExecution verifies Page shutdown
// interrupts a candidate blocked inside the script executor before commit.
// A parser executor may finish successfully even after its navigation context is canceled.
// The commit boundary must still reject that late success once Page.Close has begun.
func TestPageCloseDoesNotCommitChildCandidateAfterParserScriptIgnoresCancellation(t *testing.T) {
	scriptEntered := make(chan struct{})
	releaseScript := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/parent":
			_, _ = io.WriteString(w, "<html><body><iframe></iframe></body></html>")
		case "/stable":
			_, _ = io.WriteString(w, "<html><body><p>stable child</p></body></html>")
		case "/candidate":
			_, _ = io.WriteString(w, "<html><body><script>window.candidateRan = true</script><p>candidate child</p></body></html>")
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }
	if err := page.Navigate(context.Background(), server.URL+"/parent"); err != nil { t.Fatal(err) }
	child := page.MainFrame().Children()[0]
	if err := child.Navigate(context.Background(), server.URL+"/stable"); err != nil { t.Fatal(err) }
	stableDocument, stableURL := child.Document(), child.URL()

	page.pipeline.scriptExecutor = ScriptExecutorFunc(func(context.Context, ScriptExecution) error {
		close(scriptEntered)
		<-releaseScript // Deliberately ignore cancellation and report success later.
		return nil
	})
	navigationResult := make(chan error, 1)
	go func() { navigationResult <- child.Navigate(context.Background(), server.URL+"/candidate") }()
	select {
	case <-scriptEntered:
	case <-time.After(3 * time.Second): t.Fatal("child candidate did not enter parser-script execution")
	}

	closeDone := make(chan error, 1)
	go func() { closeDone <- page.Close() }()
	select {
	case err := <-closeDone:
		if err != nil { t.Fatalf("Page.Close: %v", err) }
	case <-time.After(3 * time.Second): t.Fatal("Page.Close did not finish while parser executor was blocked")
	}
	close(releaseScript)
	select {
	case err := <-navigationResult:
		if err == nil { t.Fatal("late successful parser executor allowed candidate navigation to commit after Page.Close") }
	case <-time.After(3 * time.Second): t.Fatal("child navigation did not exit after parser executor was released")
	}
	if child.Document() != stableDocument || child.URL() != stableURL {
		t.Fatal("late parser executor success replaced the committed child snapshot after Page.Close")
	}
	if !child.IsDetached() { t.Fatal("Page.Close did not detach the child Frame") }
}
func TestPageCloseCancelsChildFrameParserScriptExecution(t *testing.T) {
	scriptEntered := make(chan struct{})
	scriptCanceled := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/parent":
			_, _ = io.WriteString(w, "<html><body><iframe></iframe></body></html>")
		case "/stable":
			_, _ = io.WriteString(w, "<html><body><p>stable child</p></body></html>")
		case "/candidate":
			_, _ = io.WriteString(w, "<html><body><script>window.candidateRan = true</script><p>candidate child</p></body></html>")
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }
	if err := page.Navigate(context.Background(), server.URL+"/parent"); err != nil { t.Fatal(err) }
	child := page.MainFrame().Children()[0]
	if err := child.Navigate(context.Background(), server.URL+"/stable"); err != nil { t.Fatal(err) }
	stableDocument, stableURL := child.Document(), child.URL()

	page.pipeline.scriptExecutor = ScriptExecutorFunc(func(ctx context.Context, _ ScriptExecution) error {
		close(scriptEntered)
		<-ctx.Done()
		close(scriptCanceled)
		return ctx.Err()
	})
	navigationResult := make(chan error, 1)
	go func() { navigationResult <- child.Navigate(context.Background(), server.URL+"/candidate") }()
	select {
	case <-scriptEntered:
	case <-time.After(3 * time.Second): t.Fatal("child candidate did not enter parser-script execution")
	}

	if err := page.Close(); err != nil { t.Fatalf("Page.Close during child parser-script execution: %v", err) }
	select {
	case <-scriptCanceled:
	case <-time.After(3 * time.Second): t.Fatal("Page.Close did not cancel parser-script execution")
	}
	select {
	case err := <-navigationResult:
		if err == nil { t.Fatal("child navigation succeeded after Page.Close canceled parser-script execution") }
	case <-time.After(3 * time.Second): t.Fatal("child navigation did not return after Page.Close")
	}
	if child.Document() != stableDocument || child.URL() != stableURL {
		t.Fatal("Page.Close allowed the in-flight parser-script candidate to replace the committed child snapshot")
	}
	if !child.IsDetached() { t.Fatal("Page.Close did not detach the child Frame") }
}
func TestPageCloseCancelsChildFrameParserBlockingScriptRequest(t *testing.T) {
	scriptStarted := make(chan struct{})
	scriptCanceled := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/parent":
			_, _ = io.WriteString(w, "<html><body><iframe></iframe></body></html>")
		case "/stable":
			_, _ = io.WriteString(w, "<html><body>stable child</body></html>")
		case "/candidate":
			_, _ = io.WriteString(w, "<html><body><script src='/blocked.js'></script></body></html>")
		case "/blocked.js":
			close(scriptStarted)
			<-r.Context().Done()
			close(scriptCanceled)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	browser, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil {
		t.Fatal(err)
	}
	if err := page.Navigate(context.Background(), server.URL+"/parent"); err != nil {
		t.Fatalf("parent Navigate: %v", err)
	}
	children := page.MainFrame().Children()
	if len(children) != 1 {
		t.Fatalf("parent child Frames = %d, want 1", len(children))
	}
	child := children[0]
	if err := child.Navigate(context.Background(), server.URL+"/stable"); err != nil {
		t.Fatalf("stable child Navigate: %v", err)
	}
	stableDocument, stableURL := child.Document(), child.URL()

	navigationResult := make(chan error, 1)
	go func() {
		navigationResult <- child.Navigate(context.Background(), server.URL+"/candidate")
	}()
	select {
	case <-scriptStarted:
	case <-time.After(3 * time.Second):
		t.Fatal("child navigation did not start its parser-blocking script request")
	}

	if err := page.Close(); err != nil {
		t.Fatalf("Page.Close during child parser-blocking script fetch: %v", err)
	}
	select {
	case <-scriptCanceled:
	case <-time.After(3 * time.Second):
		t.Fatal("Page.Close did not cancel the child parser-blocking script request")
	}
	select {
	case err := <-navigationResult:
		if err == nil {
			t.Fatal("child navigation succeeded after Page.Close canceled its parser-blocking script")
		}
	case <-time.After(3 * time.Second):
		t.Fatal("child navigation did not return after parser-blocking script cancellation")
	}
	if child.Document() != stableDocument || child.URL() != stableURL {
		t.Fatal("canceled parser-blocking script navigation replaced the committed child snapshot")
	}
	if !child.IsDetached() {
		t.Fatal("Page.Close did not detach the child Frame")
	}
}


func TestPageCloseCancelsNestedFrameParserBlockingScriptRequest(t *testing.T) {
	scriptStarted := make(chan struct{})
	scriptCanceled := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/parent":
			_, _ = io.WriteString(w, "<html><body><iframe></iframe></body></html>")
		case "/child":
			_, _ = io.WriteString(w, "<html><body><iframe></iframe></body></html>")
		case "/grandchild-stable":
			_, _ = io.WriteString(w, "<html><body>stable grandchild</body></html>")
		case "/grandchild-candidate":
			_, _ = io.WriteString(w, "<html><body><script src='/blocked-grandchild.js'></script></body></html>")
		case "/blocked-grandchild.js":
			close(scriptStarted)
			<-r.Context().Done()
			close(scriptCanceled)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }
	if err := page.Navigate(context.Background(), server.URL+"/parent"); err != nil {
		t.Fatalf("parent Navigate: %v", err)
	}
	child := page.MainFrame().Children()[0]
	if err := child.Navigate(context.Background(), server.URL+"/child"); err != nil {
		t.Fatalf("child Navigate: %v", err)
	}
	grandchildren := child.Children()
	if len(grandchildren) != 1 {
		t.Fatalf("child grandchild Frames = %d, want 1", len(grandchildren))
	}
	grandchild := grandchildren[0]
	if err := grandchild.Navigate(context.Background(), server.URL+"/grandchild-stable"); err != nil {
		t.Fatalf("stable grandchild Navigate: %v", err)
	}
	stableDocument, stableURL := grandchild.Document(), grandchild.URL()

	navigationResult := make(chan error, 1)
	go func() {
		navigationResult <- grandchild.Navigate(context.Background(), server.URL+"/grandchild-candidate")
	}()
	select {
	case <-scriptStarted:
	case <-time.After(3 * time.Second):
		t.Fatal("grandchild navigation did not start its parser-blocking script request")
	}

	if err := page.Close(); err != nil {
		t.Fatalf("Page.Close during grandchild parser-blocking script fetch: %v", err)
	}
	select {
	case <-scriptCanceled:
	case <-time.After(3 * time.Second):
		t.Fatal("Page.Close did not cancel the grandchild parser-blocking script request")
	}
	select {
	case err := <-navigationResult:
		if err == nil {
			t.Fatal("grandchild navigation succeeded after Page.Close canceled its parser-blocking script")
		}
	case <-time.After(3 * time.Second):
		t.Fatal("grandchild navigation did not return after parser-blocking script cancellation")
	}
	if grandchild.Document() != stableDocument || grandchild.URL() != stableURL {
		t.Fatal("canceled parser-blocking script navigation replaced the committed grandchild snapshot")
	}
	if !grandchild.IsDetached() || grandchild.Parent() != nil {
		t.Fatal("Page.Close did not detach the grandchild Frame")
	}
}

// Stage 2808: every in-flight child image request in a resource batch must
// observe Page shutdown cancellation, not merely the first blocked request.
func TestPageCloseCancelsAllInFlightChildImageRequests(t *testing.T) {
	imageStarted := make(chan struct{}, 2)
	imageCanceled := make(chan struct{}, 2)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/parent":
			_, _ = io.WriteString(w, "<html><body><iframe></iframe></body></html>")
		case "/stable":
			_, _ = io.WriteString(w, "<html><body>stable child</body></html>")
		case "/candidate":
			_, _ = io.WriteString(w, "<html><body><img src='/blocked-one.png'><img src='/blocked-two.png'></body></html>")
		case "/blocked-one.png", "/blocked-two.png":
			imageStarted <- struct{}{}
			<-r.Context().Done()
			imageCanceled <- struct{}{}
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	browser, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil {
		t.Fatal(err)
	}
	if err := page.Navigate(context.Background(), server.URL+"/parent"); err != nil {
		t.Fatalf("parent Navigate: %v", err)
	}
	children := page.MainFrame().Children()
	if len(children) != 1 {
		t.Fatalf("parent child Frames = %d, want 1", len(children))
	}
	child := children[0]
	if err := child.Navigate(context.Background(), server.URL+"/stable"); err != nil {
		t.Fatalf("stable child Navigate: %v", err)
	}
	stableDocument, stableURL := child.Document(), child.URL()

	navigationResult := make(chan error, 1)
	go func() {
		navigationResult <- child.Navigate(context.Background(), server.URL+"/candidate")
	}()
	for i := 0; i < 2; i++ {
		select {
		case <-imageStarted:
		case <-time.After(3 * time.Second):
			t.Fatalf("only %d of 2 child image requests started", i)
		}
	}

	if err := page.Close(); err != nil {
		t.Fatalf("Page.Close during child image batch: %v", err)
	}
	for i := 0; i < 2; i++ {
		select {
		case <-imageCanceled:
		case <-time.After(3 * time.Second):
			t.Fatalf("only %d of 2 child image requests observed cancellation", i)
		}
	}
	select {
	case err := <-navigationResult:
		if err == nil {
			t.Fatal("child navigation succeeded after Page.Close canceled its image batch")
		}
	case <-time.After(3 * time.Second):
		t.Fatal("child navigation did not return after all image requests were canceled")
	}
	if child.Document() != stableDocument || child.URL() != stableURL {
		t.Fatal("canceled image batch replaced the committed child snapshot")
	}
	if !child.IsDetached() {
		t.Fatal("Page.Close did not detach the child Frame")
	}
}


func TestPageCloseCancelsAllInFlightNestedFrameImageRequests(t *testing.T) {
	imageStarted := make(chan struct{}, 2)
	imageCanceled := make(chan struct{}, 2)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/parent":
			_, _ = io.WriteString(w, "<html><body><iframe></iframe></body></html>")
		case "/child":
			_, _ = io.WriteString(w, "<html><body><iframe></iframe></body></html>")
		case "/grandchild-stable":
			_, _ = io.WriteString(w, "<html><body>stable grandchild</body></html>")
		case "/grandchild-candidate":
			_, _ = io.WriteString(w, "<html><body><img src='/nested-one.png'><img src='/nested-two.png'></body></html>")
		case "/nested-one.png", "/nested-two.png":
			imageStarted <- struct{}{}
			<-r.Context().Done()
			imageCanceled <- struct{}{}
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }
	if err := page.Navigate(context.Background(), server.URL+"/parent"); err != nil {
		t.Fatalf("parent Navigate: %v", err)
	}
	child := page.MainFrame().Children()[0]
	if err := child.Navigate(context.Background(), server.URL+"/child"); err != nil {
		t.Fatalf("child Navigate: %v", err)
	}
	grandchildren := child.Children()
	if len(grandchildren) != 1 {
		t.Fatalf("child grandchild Frames = %d, want 1", len(grandchildren))
	}
	grandchild := grandchildren[0]
	if err := grandchild.Navigate(context.Background(), server.URL+"/grandchild-stable"); err != nil {
		t.Fatalf("stable grandchild Navigate: %v", err)
	}
	stableDocument, stableURL := grandchild.Document(), grandchild.URL()

	navigationResult := make(chan error, 1)
	go func() {
		navigationResult <- grandchild.Navigate(context.Background(), server.URL+"/grandchild-candidate")
	}()
	for i := 0; i < 2; i++ {
		select {
		case <-imageStarted:
		case <-time.After(3 * time.Second):
			t.Fatalf("only %d of 2 grandchild image requests started", i)
		}
	}

	if err := page.Close(); err != nil {
		t.Fatalf("Page.Close during grandchild image batch: %v", err)
	}
	for i := 0; i < 2; i++ {
		select {
		case <-imageCanceled:
		case <-time.After(3 * time.Second):
			t.Fatalf("only %d of 2 grandchild image requests observed cancellation", i)
		}
	}
	select {
	case err := <-navigationResult:
		if err == nil {
			t.Fatal("grandchild navigation succeeded after Page.Close canceled its image batch")
		}
	case <-time.After(3 * time.Second):
		t.Fatal("grandchild navigation did not return after all image requests were canceled")
	}
	if grandchild.Document() != stableDocument || grandchild.URL() != stableURL {
		t.Fatal("canceled image batch replaced the committed grandchild snapshot")
	}
	if !grandchild.IsDetached() || grandchild.Parent() != nil {
		t.Fatal("Page.Close did not detach the grandchild Frame")
	}
}


func TestPageCloseCancelsConcurrentImageNavigationsAcrossNestedFrames(t *testing.T) {
	imageStarted := make(chan string, 2)
	imageCanceled := make(chan string, 2)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/parent":
			_, _ = io.WriteString(w, "<html><body><iframe></iframe><iframe></iframe></body></html>")
		case "/child-with-frame":
			_, _ = io.WriteString(w, "<html><body><iframe></iframe></body></html>")
		case "/stable":
			_, _ = io.WriteString(w, "<html><body>stable</body></html>")
		case "/child-candidate":
			_, _ = io.WriteString(w, "<html><body><img src='/child-image.png'></body></html>")
		case "/grandchild-candidate":
			_, _ = io.WriteString(w, "<html><body><img src='/grandchild-image.png'></body></html>")
		case "/child-image.png", "/grandchild-image.png":
			imageStarted <- r.URL.Path
			<-r.Context().Done()
			imageCanceled <- r.URL.Path
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }
	if err := page.Navigate(context.Background(), server.URL+"/parent"); err != nil {
		t.Fatalf("parent Navigate: %v", err)
	}
	children := page.MainFrame().Children()
	if len(children) != 2 {
		t.Fatalf("parent child Frames = %d, want 2", len(children))
	}
	child, sibling := children[0], children[1]
	if err := child.Navigate(context.Background(), server.URL+"/child-with-frame"); err != nil {
		t.Fatalf("child Navigate: %v", err)
	}
	if err := sibling.Navigate(context.Background(), server.URL+"/stable"); err != nil {
		t.Fatalf("sibling Navigate: %v", err)
	}
	grandchildren := child.Children()
	if len(grandchildren) != 1 {
		t.Fatalf("child grandchild Frames = %d, want 1", len(grandchildren))
	}
	grandchild := grandchildren[0]
	if err := grandchild.Navigate(context.Background(), server.URL+"/stable"); err != nil {
		t.Fatalf("grandchild stable Navigate: %v", err)
	}
	siblingDocument, siblingURL := sibling.Document(), sibling.URL()
	grandchildDocument, grandchildURL := grandchild.Document(), grandchild.URL()

	siblingResult := make(chan error, 1)
	grandchildResult := make(chan error, 1)
	go func() { siblingResult <- sibling.Navigate(context.Background(), server.URL+"/child-candidate") }()
	go func() { grandchildResult <- grandchild.Navigate(context.Background(), server.URL+"/grandchild-candidate") }()
	started := map[string]bool{}
	for len(started) < 2 {
		select {
		case path := <-imageStarted:
			started[path] = true
		case <-time.After(3 * time.Second):
			t.Fatalf("only %d of 2 nested image requests started", len(started))
		}
	}

	if err := page.Close(); err != nil {
		t.Fatalf("Page.Close during concurrent nested image navigations: %v", err)
	}
	canceled := map[string]bool{}
	for len(canceled) < 2 {
		select {
		case path := <-imageCanceled:
			canceled[path] = true
		case <-time.After(3 * time.Second):
			t.Fatalf("only %d of 2 nested image requests observed cancellation", len(canceled))
		}
	}
	for name, result := range map[string]<-chan error{"sibling": siblingResult, "grandchild": grandchildResult} {
		select {
		case err := <-result:
			if err == nil { t.Fatalf("%s navigation succeeded after Page.Close", name) }
		case <-time.After(3 * time.Second):
			t.Fatalf("%s navigation did not return after Page.Close", name)
		}
	}
	if sibling.Document() != siblingDocument || sibling.URL() != siblingURL {
		t.Fatal("canceled sibling image navigation replaced the committed snapshot")
	}
	if grandchild.Document() != grandchildDocument || grandchild.URL() != grandchildURL {
		t.Fatal("canceled grandchild image navigation replaced the committed snapshot")
	}
	if !child.IsDetached() || !grandchild.IsDetached() || !sibling.IsDetached() {
		t.Fatal("Page.Close did not detach every descendant Frame")
	}
}


func TestAncestorExternalScriptFailurePreservesCommittedDescendantRuntime(t *testing.T) {
	ancestorStarted := make(chan struct{})
	descendantStarted := make(chan struct{})
	releaseDescendant := make(chan struct{})
	externalScriptRequested := make(chan struct{})
	releaseExternalScript := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/parent":
			_, _ = io.WriteString(w, `<html><body><iframe id="outer"></iframe></body></html>`)
		case "/outer":
			_, _ = io.WriteString(w, `<html><body><iframe id="inner"></iframe></body></html>`)
		case "/ancestor-external-script-failure":
			close(ancestorStarted)
			_, _ = io.WriteString(w, `<html><body><script src="/ancestor-failure.js"></script></body></html>`)
		case "/ancestor-failure.js":
			close(externalScriptRequested)
			select {
			case <-releaseExternalScript:
			case <-r.Context().Done():
				return
			}
			_, _ = io.WriteString(w, `throw new Error("ancestor external script failure")`)
		case "/descendant-candidate":
			close(descendantStarted)
			select {
			case <-releaseDescendant:
			case <-r.Context().Done():
				return
			}
			_, _ = io.WriteString(w, "<html><body><p>descendant remains committed</p></body></html>")
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	browser, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil {
		t.Fatal(err)
	}
	if err := page.Navigate(context.Background(), server.URL+"/parent"); err != nil {
		t.Fatalf("navigate parent: %v", err)
	}
	outer := page.MainFrame().Children()[0]
	if err := outer.Navigate(context.Background(), server.URL+"/outer"); err != nil {
		t.Fatalf("initial outer navigation: %v", err)
	}
	inner := outer.Children()[0]

	ancestorResult := make(chan error, 1)
	go func() {
		ancestorResult <- outer.Navigate(context.Background(), server.URL+"/ancestor-external-script-failure")
	}()
	select {
	case <-ancestorStarted:
	case <-time.After(2 * time.Second):
		t.Fatal("ancestor candidate request did not start")
	}
	select {
	case <-externalScriptRequested:
	case <-time.After(2 * time.Second):
		t.Fatal("ancestor external parser-blocking script was not requested")
	}

	descendantResult := make(chan error, 1)
	go func() {
		descendantResult <- inner.Navigate(context.Background(), server.URL+"/descendant-candidate")
	}()
	select {
	case <-descendantStarted:
	case <-time.After(2 * time.Second):
		t.Fatal("descendant candidate request did not start")
	}
	close(releaseDescendant)
	select {
	case err := <-descendantResult:
		if err != nil {
			t.Fatalf("descendant navigation failed: %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("descendant navigation did not commit")
	}
	committedDocument, committedURL := inner.Document(), inner.URL()
	session := inner.parserSession
	if committedDocument == nil || session == nil || session.owner == nil {
		t.Fatal("descendant did not retain a committed Document and Runtime")
	}
	ownerDone := session.owner.done
	close(releaseExternalScript)

	select {
	case err := <-ancestorResult:
		if err == nil || !strings.Contains(err.Error(), "ancestor external script failure") {
			t.Fatalf("ancestor navigation error = %v, want external script execution failure", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("ancestor external script failure did not return")
	}
	select {
	case <-ownerDone:
		t.Fatal("failed ancestor external-script candidate retired the descendant Runtime")
	default:
	}
	if inner.IsDetached() || inner.Parent() != outer {
		t.Fatal("failed ancestor external-script candidate detached the descendant Frame")
	}
	if inner.Document() != committedDocument || inner.URL() != committedURL {
		t.Fatal("failed ancestor external-script candidate changed descendant's committed snapshot")
	}
	if inner.parserSession != session || inner.runtimeCancel == nil {
		t.Fatal("failed ancestor external-script candidate changed descendant's Runtime ownership")
	}
	if outer.URL() != server.URL+"/outer" {
		t.Fatalf("outer URL after external script failure = %q, want previous committed URL", outer.URL())
	}
}


func TestCanceledAncestorNavigationPreservesCommittedDescendantRuntime(t *testing.T) {
	ancestorStarted := make(chan struct{})
	descendantStarted := make(chan struct{})
	releaseDescendant := make(chan struct{})
	ancestorCanceled := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/parent":
			_, _ = io.WriteString(w, `<html><body><iframe id="outer"></iframe></body></html>`)
		case "/outer":
			_, _ = io.WriteString(w, `<html><body><iframe id="inner"></iframe></body></html>`)
		case "/ancestor-candidate":
			close(ancestorStarted)
			<-r.Context().Done()
			close(ancestorCanceled)
		case "/descendant-candidate":
			close(descendantStarted)
			select {
			case <-releaseDescendant:
			case <-r.Context().Done():
				return
			}
			_, _ = io.WriteString(w, "<html><body><p>descendant committed</p></body></html>")
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	browser, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil {
		t.Fatal(err)
	}
	if err := page.Navigate(context.Background(), server.URL+"/parent"); err != nil {
		t.Fatalf("navigate parent: %v", err)
	}
	outer := page.MainFrame().Children()[0]
	if err := outer.Navigate(context.Background(), server.URL+"/outer"); err != nil {
		t.Fatalf("initial outer navigation: %v", err)
	}
	inner := outer.Children()[0]
	initialAncestorDocument, initialAncestorURL := outer.Document(), outer.URL()

	ancestorContext, cancelAncestor := context.WithCancel(context.Background())
	defer cancelAncestor()
	ancestorResult := make(chan error, 1)
	go func() {
		ancestorResult <- outer.Navigate(ancestorContext, server.URL+"/ancestor-candidate")
	}()
	select {
	case <-ancestorStarted:
	case <-time.After(2 * time.Second):
		t.Fatal("ancestor candidate request did not start")
	}

	descendantResult := make(chan error, 1)
	go func() {
		descendantResult <- inner.Navigate(context.Background(), server.URL+"/descendant-candidate")
	}()
	select {
	case <-descendantStarted:
	case <-time.After(2 * time.Second):
		t.Fatal("descendant candidate request did not start")
	}
	close(releaseDescendant)
	select {
	case err := <-descendantResult:
		if err != nil {
			t.Fatalf("descendant navigation failed: %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("descendant navigation did not commit")
	}
	committedDocument, committedURL := inner.Document(), inner.URL()
	session := inner.parserSession
	if committedDocument == nil || session == nil || session.owner == nil {
		t.Fatal("descendant did not retain a committed Document and Runtime")
	}
	ownerDone := session.owner.done

	cancelAncestor()
	select {
	case err := <-ancestorResult:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("ancestor navigation error = %v, want context.Canceled", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("canceled ancestor navigation did not return")
	}
	select {
	case <-ancestorCanceled:
	case <-time.After(2 * time.Second):
		t.Fatal("ancestor request did not observe cancellation")
	}
	select {
	case <-ownerDone:
		t.Fatal("canceling the ancestor candidate retired the committed descendant Runtime")
	default:
	}
	if outer.IsDetached() || inner.IsDetached() || inner.Parent() != outer {
		t.Fatal("canceling the ancestor candidate detached the committed descendant Frame")
	}
	if outer.Document() != initialAncestorDocument || outer.URL() != initialAncestorURL {
		t.Fatal("canceled ancestor candidate changed the committed ancestor Document or URL")
	}
	if inner.Document() != committedDocument || inner.URL() != committedURL {
		t.Fatal("canceled ancestor candidate changed descendant's committed Document or URL")
	}
	if inner.parserSession != session || inner.runtimeCancel == nil {
		t.Fatal("canceled ancestor candidate changed descendant's Runtime ownership")
	}
}


func TestCanceledAncestorNavigationPreservesCommittedDeepDescendantRuntime(t *testing.T) {
	ancestorStarted := make(chan struct{})
	ancestorCanceled := make(chan struct{})
	deepDescendantStarted := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/parent":
			_, _ = io.WriteString(w, `<html><body><iframe id="outer"></iframe></body></html>`)
		case "/outer":
			_, _ = io.WriteString(w, `<html><body><iframe id="inner"></iframe></body></html>`)
		case "/inner":
			_, _ = io.WriteString(w, `<html><body><iframe id="grandchild"></iframe></body></html>`)
		case "/ancestor-candidate":
			close(ancestorStarted)
			<-r.Context().Done()
			close(ancestorCanceled)
		case "/deep-descendant-candidate":
			close(deepDescendantStarted)
			_, _ = io.WriteString(w, "<html><body><p>deep descendant committed</p></body></html>")
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	browser, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil {
		t.Fatal(err)
	}
	if err := page.Navigate(context.Background(), server.URL+"/parent"); err != nil {
		t.Fatalf("navigate parent: %v", err)
	}
	outer := page.MainFrame().Children()[0]
	if err := outer.Navigate(context.Background(), server.URL+"/outer"); err != nil {
		t.Fatalf("initial outer navigation: %v", err)
	}
	inner := outer.Children()[0]
	if err := inner.Navigate(context.Background(), server.URL+"/inner"); err != nil {
		t.Fatalf("initial inner navigation: %v", err)
	}
	grandchildren := inner.Children()
	if len(grandchildren) != 1 {
		t.Fatalf("inner child count = %d, want one grandchild Frame", len(grandchildren))
	}
	grandchild := grandchildren[0]
	initialOuterDocument, initialOuterURL := outer.Document(), outer.URL()
	initialInnerDocument, initialInnerURL := inner.Document(), inner.URL()

	ancestorContext, cancelAncestor := context.WithCancel(context.Background())
	defer cancelAncestor()
	ancestorResult := make(chan error, 1)
	go func() {
		ancestorResult <- outer.Navigate(ancestorContext, server.URL+"/ancestor-candidate")
	}()
	select {
	case <-ancestorStarted:
	case <-time.After(2 * time.Second):
		t.Fatal("ancestor candidate request did not start")
	}

	greatGrandchildResult := make(chan error, 1)
	go func() {
		greatGrandchildResult <- grandchild.Navigate(context.Background(), server.URL+"/deep-descendant-candidate")
	}()
	select {
	case <-deepDescendantStarted:
	case <-time.After(2 * time.Second):
		t.Fatal("deep descendant candidate request did not start")
	}
	select {
	case err := <-greatGrandchildResult:
		if err != nil {
			t.Fatalf("deep descendant navigation failed: %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("deep descendant navigation did not commit")
	}
	committedDocument, committedURL := grandchild.Document(), grandchild.URL()
	session := grandchild.parserSession
	if committedDocument == nil || session == nil || session.owner == nil || grandchild.runtimeCancel == nil {
		t.Fatal("deep descendant did not retain its committed Document and Runtime")
	}
	ownerDone := session.owner.done

	cancelAncestor()
	select {
	case err := <-ancestorResult:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("ancestor navigation error = %v, want context.Canceled", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("canceled ancestor navigation did not return")
	}
	select {
	case <-ancestorCanceled:
	case <-time.After(2 * time.Second):
		t.Fatal("ancestor request did not observe cancellation")
	}
	select {
	case <-ownerDone:
		t.Fatal("canceling ancestor candidate retired the committed deep descendant Runtime")
	default:
	}
	if outer.IsDetached() || inner.IsDetached() || grandchild.IsDetached() {
		t.Fatal("canceling ancestor candidate detached an existing descendant Frame")
	}
	if grandchild.Parent() != inner || inner.Parent() != outer {
		t.Fatal("canceling ancestor candidate changed deep descendant Frame parent links")
	}
	if outer.Document() != initialOuterDocument || outer.URL() != initialOuterURL ||
		inner.Document() != initialInnerDocument || inner.URL() != initialInnerURL {
		t.Fatal("canceled ancestor candidate changed a committed ancestor Document or URL")
	}
	if grandchild.Document() != committedDocument || grandchild.URL() != committedURL {
		t.Fatal("canceled ancestor candidate changed deep descendant's committed Document or URL")
	}
	if grandchild.parserSession != session || grandchild.runtimeCancel == nil {
		t.Fatal("canceled ancestor candidate changed deep descendant's Runtime ownership")
	}
}



func TestCanceledAncestorNavigationPreservesCommittedGreatGrandchildRuntime(t *testing.T) {
	ancestorStarted := make(chan struct{})
	ancestorCanceled := make(chan struct{})
	greatGrandchildStarted := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/parent":
			_, _ = io.WriteString(w, `<html><body><iframe id="outer"></iframe></body></html>`)
		case "/outer":
			_, _ = io.WriteString(w, `<html><body><iframe id="inner"></iframe></body></html>`)
		case "/inner":
			_, _ = io.WriteString(w, `<html><body><iframe id="grandchild"></iframe></body></html>`)
		case "/grandchild":
			_, _ = io.WriteString(w, `<html><body><iframe id="great-grandchild"></iframe></body></html>`)
		case "/ancestor-candidate":
			close(ancestorStarted)
			<-r.Context().Done()
			close(ancestorCanceled)
		case "/great-grandchild-candidate":
			close(greatGrandchildStarted)
			_, _ = io.WriteString(w, "<html><body><p>great-grandchild committed</p></body></html>")
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	browser, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil {
		t.Fatal(err)
	}
	if err := page.Navigate(context.Background(), server.URL+"/parent"); err != nil {
		t.Fatalf("navigate parent: %v", err)
	}
	outer := page.MainFrame().Children()[0]
	if err := outer.Navigate(context.Background(), server.URL+"/outer"); err != nil {
		t.Fatalf("initial outer navigation: %v", err)
	}
	inner := outer.Children()[0]
	if err := inner.Navigate(context.Background(), server.URL+"/inner"); err != nil {
		t.Fatalf("initial inner navigation: %v", err)
	}
	grandchildren := inner.Children()
	if len(grandchildren) != 1 {
		t.Fatalf("inner child count = %d, want one grandchild Frame", len(grandchildren))
	}
	grandchild := grandchildren[0]
	if err := grandchild.Navigate(context.Background(), server.URL+"/grandchild"); err != nil {
		t.Fatalf("initial grandchild navigation: %v", err)
	}
	greatGrandchildren := grandchild.Children()
	if len(greatGrandchildren) != 1 { t.Fatalf("great-grandchild count = %d, want one", len(greatGrandchildren)) }
	greatGrandchild := greatGrandchildren[0]
	initialOuterDocument, initialOuterURL := outer.Document(), outer.URL()
	initialInnerDocument, initialInnerURL := inner.Document(), inner.URL()

	ancestorContext, cancelAncestor := context.WithCancel(context.Background())
	defer cancelAncestor()
	ancestorResult := make(chan error, 1)
	go func() {
		ancestorResult <- outer.Navigate(ancestorContext, server.URL+"/ancestor-candidate")
	}()
	select {
	case <-ancestorStarted:
	case <-time.After(2 * time.Second):
		t.Fatal("ancestor candidate request did not start")
	}

	greatGrandchildResult := make(chan error, 1)
	go func() {
		greatGrandchildResult <- greatGrandchild.Navigate(context.Background(), server.URL+"/great-grandchild-candidate")
	}()
	select {
	case <-greatGrandchildStarted:
	case <-time.After(2 * time.Second):
		t.Fatal("great-grandchild candidate request did not start")
	}
	select {
	case err := <-greatGrandchildResult:
		if err != nil {
			t.Fatalf("great-grandchild navigation failed: %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("great-grandchild navigation did not commit")
	}
	committedDocument, committedURL := greatGrandchild.Document(), greatGrandchild.URL()
	session := greatGrandchild.parserSession
	if committedDocument == nil || session == nil || session.owner == nil || greatGrandchild.runtimeCancel == nil {
		t.Fatal("great-grandchild did not retain its committed Document and Runtime")
	}
	ownerDone := session.owner.done

	cancelAncestor()
	select {
	case err := <-ancestorResult:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("ancestor navigation error = %v, want context.Canceled", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("canceled ancestor navigation did not return")
	}
	select {
	case <-ancestorCanceled:
	case <-time.After(2 * time.Second):
		t.Fatal("ancestor request did not observe cancellation")
	}
	select {
	case <-ownerDone:
		t.Fatal("canceling ancestor candidate retired the committed great-grandchild Runtime")
	default:
	}
	if outer.IsDetached() || inner.IsDetached() || grandchild.IsDetached() || greatGrandchild.IsDetached() {
		t.Fatal("canceling ancestor candidate detached an existing descendant Frame")
	}
	if grandchild.Parent() != inner || greatGrandchild.Parent() != grandchild || inner.Parent() != outer {
		t.Fatal("canceling ancestor candidate changed great-grandchild Frame parent links")
	}
	if outer.Document() != initialOuterDocument || outer.URL() != initialOuterURL ||
		inner.Document() != initialInnerDocument || inner.URL() != initialInnerURL {
		t.Fatal("canceled ancestor candidate changed a committed ancestor Document or URL")
	}
	if greatGrandchild.Document() != committedDocument || greatGrandchild.URL() != committedURL {
		t.Fatal("canceled ancestor candidate changed great-grandchild's committed Document or URL")
	}
	if greatGrandchild.parserSession != session || greatGrandchild.runtimeCancel == nil {
		t.Fatal("canceled ancestor candidate changed great-grandchild's Runtime ownership")
	}
}

func TestFailedAncestorCandidatePreservesCommittedGreatGrandchildRuntime(t *testing.T) {
	ancestorStarted := make(chan struct{})
	closeAncestor := make(chan struct{})
	greatGrandchildStarted := make(chan struct{})
	releaseGreatGrandchild := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/parent":
			_, _ = io.WriteString(w, `<html><body><iframe id="outer"></iframe></body></html>`)
		case "/outer":
			_, _ = io.WriteString(w, `<html><body><iframe id="inner"></iframe></body></html>`)
		case "/inner":
			_, _ = io.WriteString(w, `<html><body><iframe id="grandchild"></iframe></body></html>`)
		case "/grandchild":
			_, _ = io.WriteString(w, `<html><body><iframe id="great-grandchild"></iframe></body></html>`)
		case "/ancestor-failure":
			close(ancestorStarted)
			select {
			case <-closeAncestor:
			case <-r.Context().Done():
				return
			}
			if hijacker, ok := w.(http.Hijacker); ok {
				conn, _, err := hijacker.Hijack()
				if err == nil {
					_ = conn.Close()
				}
			}
		case "/great-grandchild-candidate":
			close(greatGrandchildStarted)
			select {
			case <-releaseGreatGrandchild:
			case <-r.Context().Done():
				return
			}
			_, _ = io.WriteString(w, "<html><body><p>great-grandchild survives failed ancestor</p></body></html>")
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	browser, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil {
		t.Fatal(err)
	}
	if err := page.Navigate(context.Background(), server.URL+"/parent"); err != nil {
		t.Fatalf("navigate parent: %v", err)
	}
	outer := page.MainFrame().Children()[0]
	if err := outer.Navigate(context.Background(), server.URL+"/outer"); err != nil {
		t.Fatalf("initial outer navigation: %v", err)
	}
	inner := outer.Children()[0]
	if err := inner.Navigate(context.Background(), server.URL+"/inner"); err != nil {
		t.Fatalf("initial inner navigation: %v", err)
	}
	grandchildren := inner.Children()
	if len(grandchildren) != 1 {
		t.Fatalf("inner child count = %d, want one grandchild Frame", len(grandchildren))
	}
	grandchild := grandchildren[0]
	if err := grandchild.Navigate(context.Background(), server.URL+"/grandchild"); err != nil {
		t.Fatalf("initial grandchild navigation: %v", err)
	}
	greatGrandchildren := grandchild.Children()
	if len(greatGrandchildren) != 1 {
		t.Fatalf("great-grandchild count = %d, want one", len(greatGrandchildren))
	}
	greatGrandchild := greatGrandchildren[0]
	outerDocument, outerURL := outer.Document(), outer.URL()
	innerDocument, innerURL := inner.Document(), inner.URL()
	grandchildDocument, grandchildURL := grandchild.Document(), grandchild.URL()

	ancestorResult := make(chan error, 1)
	go func() { ancestorResult <- outer.Navigate(context.Background(), server.URL+"/ancestor-failure") }()
	select {
	case <-ancestorStarted:
	case <-time.After(2 * time.Second):
		t.Fatal("ancestor failure candidate did not start")
	}

	greatGrandchildResult := make(chan error, 1)
	go func() { greatGrandchildResult <- greatGrandchild.Navigate(context.Background(), server.URL+"/great-grandchild-candidate") }()
	select {
	case <-greatGrandchildStarted:
	case <-time.After(2 * time.Second):
		t.Fatal("great-grandchild navigation did not start")
	}
	close(releaseGreatGrandchild)
	select {
	case err := <-greatGrandchildResult:
		if err != nil {
			t.Fatalf("great-grandchild navigation failed: %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("great-grandchild navigation did not commit")
	}
	committedDocument, committedURL := greatGrandchild.Document(), greatGrandchild.URL()
	session := greatGrandchild.parserSession
	if committedDocument == nil || session == nil || session.owner == nil || greatGrandchild.runtimeCancel == nil {
		t.Fatal("great-grandchild did not commit a fresh Document and Runtime")
	}
	ownerDone := session.owner.done

	close(closeAncestor)
	select {
	case err := <-ancestorResult:
		if err == nil {
			t.Fatal("ancestor candidate unexpectedly succeeded after its connection was closed")
		}
	case <-time.After(3 * time.Second):
		t.Fatal("failed ancestor candidate did not return")
	}
	select {
	case <-ownerDone:
		t.Fatal("failed ancestor candidate retired the committed great-grandchild Runtime")
	default:
	}
	if outer.IsDetached() || inner.IsDetached() || grandchild.IsDetached() || greatGrandchild.IsDetached() {
		t.Fatal("failed ancestor candidate detached an existing nested Frame")
	}
	if outer.Document() != outerDocument || outer.URL() != outerURL ||
		inner.Document() != innerDocument || inner.URL() != innerURL ||
		grandchild.Document() != grandchildDocument || grandchild.URL() != grandchildURL {
		t.Fatal("failed ancestor candidate changed a committed ancestor snapshot")
	}
	if greatGrandchild.Parent() != grandchild || grandchild.Parent() != inner || inner.Parent() != outer {
		t.Fatal("failed ancestor candidate changed nested Frame parent links")
	}
	if greatGrandchild.Document() != committedDocument || greatGrandchild.URL() != committedURL {
		t.Fatal("failed ancestor candidate changed great-grandchild's committed Document/URL")
	}
	if greatGrandchild.parserSession != session || greatGrandchild.runtimeCancel == nil {
		t.Fatal("failed ancestor candidate replaced great-grandchild's committed Runtime")
	}
	if outer.URL() != server.URL+"/outer" {
		t.Fatalf("outer URL = %q after failed candidate, want previous committed URL", outer.URL())
	}
}

func TestAncestorTransportFailureThenCanceledReplacementPreservesCommittedGreatGrandchildRuntime(t *testing.T) {
	ancestorStarted := make(chan struct{})
	closeAncestor := make(chan struct{})
	replacementStarted := make(chan struct{})
	replacementCanceled := make(chan struct{})
	greatGrandchildStarted := make(chan struct{})
	releaseGreatGrandchild := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/parent":
			_, _ = io.WriteString(w, `<html><body><iframe id="outer"></iframe></body></html>`)
		case "/outer":
			_, _ = io.WriteString(w, `<html><body><iframe id="inner"></iframe></body></html>`)
		case "/inner":
			_, _ = io.WriteString(w, `<html><body><iframe id="grandchild"></iframe></body></html>`)
		case "/grandchild":
			_, _ = io.WriteString(w, `<html><body><iframe id="great-grandchild"></iframe></body></html>`)
		case "/ancestor-replacement":
			close(replacementStarted)
			<-r.Context().Done()
			close(replacementCanceled)
		case "/ancestor-failure":
			close(ancestorStarted)
			select {
			case <-closeAncestor:
			case <-r.Context().Done():
				return
			}
			if hijacker, ok := w.(http.Hijacker); ok {
				conn, _, err := hijacker.Hijack()
				if err == nil {
					_ = conn.Close()
				}
			}
		case "/great-grandchild-candidate":
			close(greatGrandchildStarted)
			select {
			case <-releaseGreatGrandchild:
			case <-r.Context().Done():
				return
			}
			_, _ = io.WriteString(w, "<html><body><p>great-grandchild survives ancestor transport failure</p></body></html>")
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	browser, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil {
		t.Fatal(err)
	}
	if err := page.Navigate(context.Background(), server.URL+"/parent"); err != nil {
		t.Fatalf("navigate parent: %v", err)
	}
	outer := page.MainFrame().Children()[0]
	if err := outer.Navigate(context.Background(), server.URL+"/outer"); err != nil {
		t.Fatalf("initial outer navigation: %v", err)
	}
	inner := outer.Children()[0]
	if err := inner.Navigate(context.Background(), server.URL+"/inner"); err != nil {
		t.Fatalf("initial inner navigation: %v", err)
	}
	grandchildren := inner.Children()
	if len(grandchildren) != 1 {
		t.Fatalf("inner child count = %d, want one grandchild Frame", len(grandchildren))
	}
	grandchild := grandchildren[0]
	if err := grandchild.Navigate(context.Background(), server.URL+"/grandchild"); err != nil {
		t.Fatalf("initial grandchild navigation: %v", err)
	}
	greatGrandchildren := grandchild.Children()
	if len(greatGrandchildren) != 1 {
		t.Fatalf("great-grandchild count = %d, want one", len(greatGrandchildren))
	}
	greatGrandchild := greatGrandchildren[0]
	outerDocument, outerURL := outer.Document(), outer.URL()
	innerDocument, innerURL := inner.Document(), inner.URL()
	grandchildDocument, grandchildURL := grandchild.Document(), grandchild.URL()

	ancestorResult := make(chan error, 1)
	go func() { ancestorResult <- outer.Navigate(context.Background(), server.URL+"/ancestor-failure") }()
	select {
	case <-ancestorStarted:
	case <-time.After(2 * time.Second):
		t.Fatal("ancestor failure candidate did not start")
	}

	greatGrandchildResult := make(chan error, 1)
	go func() { greatGrandchildResult <- greatGrandchild.Navigate(context.Background(), server.URL+"/great-grandchild-candidate") }()
	select {
	case <-greatGrandchildStarted:
	case <-time.After(2 * time.Second):
		t.Fatal("great-grandchild navigation did not start")
	}
	close(releaseGreatGrandchild)
	select {
	case err := <-greatGrandchildResult:
		if err != nil {
			t.Fatalf("great-grandchild navigation failed: %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("great-grandchild navigation did not commit")
	}
	committedDocument, committedURL := greatGrandchild.Document(), greatGrandchild.URL()
	session := greatGrandchild.parserSession
	if committedDocument == nil || session == nil || session.owner == nil || greatGrandchild.runtimeCancel == nil {
		t.Fatal("great-grandchild did not commit a fresh Document and Runtime")
	}
	ownerDone := session.owner.done

	close(closeAncestor)
	select {
	case err := <-ancestorResult:
		if err == nil {
			t.Fatal("ancestor candidate unexpectedly succeeded after its connection was closed")
		}
	case <-time.After(3 * time.Second):
		t.Fatal("ancestor transport failure followed by replacement cancellation did not return")
	}

	replacementContext, cancelReplacement := context.WithCancel(context.Background())
	defer cancelReplacement()
	replacementResult := make(chan error, 1)
	go func() { replacementResult <- outer.Navigate(replacementContext, server.URL+"/ancestor-replacement") }()
	select {
	case <-replacementStarted:
	case <-time.After(2 * time.Second): t.Fatal("replacement ancestor candidate did not start")
	}
	cancelReplacement()
	select {
	case err := <-replacementResult:
		if !errors.Is(err, context.Canceled) { t.Fatalf("replacement navigation error = %v, want context.Canceled", err) }
	case <-time.After(3 * time.Second): t.Fatal("canceled replacement navigation did not return")
	}
	select {
	case <-replacementCanceled:
	case <-time.After(2 * time.Second): t.Fatal("replacement request did not observe cancellation")
	}
	select {
	case <-ownerDone:
		t.Fatal("ancestor transport failure followed by replacement cancellation retired the committed great-grandchild Runtime")
	default:
	}
	if outer.IsDetached() || inner.IsDetached() || grandchild.IsDetached() || greatGrandchild.IsDetached() {
		t.Fatal("ancestor transport failure followed by replacement cancellation detached an existing nested Frame")
	}
	if outer.Document() != outerDocument || outer.URL() != outerURL ||
		inner.Document() != innerDocument || inner.URL() != innerURL ||
		grandchild.Document() != grandchildDocument || grandchild.URL() != grandchildURL {
		t.Fatal("ancestor transport failure followed by replacement cancellation changed a committed ancestor snapshot")
	}
	if greatGrandchild.Parent() != grandchild || grandchild.Parent() != inner || inner.Parent() != outer {
		t.Fatal("ancestor transport failure followed by replacement cancellation changed nested Frame parent links")
	}
	if greatGrandchild.Document() != committedDocument || greatGrandchild.URL() != committedURL {
		t.Fatal("ancestor transport failure followed by replacement cancellation changed great-grandchild's committed Document/URL")
	}
	if greatGrandchild.parserSession != session || greatGrandchild.runtimeCancel == nil {
		t.Fatal("ancestor transport failure followed by replacement cancellation replaced great-grandchild's committed Runtime")
	}
	if outer.URL() != server.URL+"/outer" {
		t.Fatalf("outer URL = %q after failed candidate, want previous committed URL", outer.URL())
	}
}

func TestSupersededReplacementTransportFailurePreservesCommittedGreatGrandchildRuntime(t *testing.T) {
	firstStarted := make(chan struct{})
	firstCanceled := make(chan struct{})
	secondStarted := make(chan struct{})
	failSecond := make(chan struct{})
	greatGrandchildStarted := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/parent":
			_, _ = io.WriteString(w, `<html><body><iframe id="outer"></iframe></body></html>`)
		case "/outer":
			_, _ = io.WriteString(w, `<html><body><iframe id="inner"></iframe></body></html>`)
		case "/inner":
			_, _ = io.WriteString(w, `<html><body><iframe id="grandchild"></iframe></body></html>`)
		case "/grandchild":
			_, _ = io.WriteString(w, `<html><body><iframe id="great-grandchild"></iframe></body></html>`)
		case "/ancestor-first":
			close(firstStarted)
			<-r.Context().Done()
			close(firstCanceled)
		case "/ancestor-second":
			close(secondStarted)
			select {
			case <-failSecond:
			case <-r.Context().Done():
				return
			}
			if hijacker, ok := w.(http.Hijacker); ok {
				conn, _, err := hijacker.Hijack()
				if err == nil { _ = conn.Close() }
			}
		case "/great-grandchild-candidate":
			close(greatGrandchildStarted)
			_, _ = io.WriteString(w, "<html><body>great-grandchild commit survives failed replacement</body></html>")
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	browser, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil {
		t.Fatal(err)
	}
	if err := page.Navigate(context.Background(), server.URL+"/parent"); err != nil {
		t.Fatalf("navigate parent: %v", err)
	}
	outer := page.MainFrame().Children()[0]
	if err := outer.Navigate(context.Background(), server.URL+"/outer"); err != nil {
		t.Fatalf("initial outer navigation: %v", err)
	}
	inner := outer.Children()[0]
	if err := inner.Navigate(context.Background(), server.URL+"/inner"); err != nil {
		t.Fatalf("initial inner navigation: %v", err)
	}
	grandchildren := inner.Children()
	if len(grandchildren) != 1 {
		t.Fatalf("inner child count = %d, want one grandchild Frame", len(grandchildren))
	}
	grandchild := grandchildren[0]
	if err := grandchild.Navigate(context.Background(), server.URL+"/grandchild"); err != nil {
		t.Fatalf("initial grandchild navigation: %v", err)
	}
	greatGrandchildren := grandchild.Children()
	if len(greatGrandchildren) != 1 {
		t.Fatalf("great-grandchild count = %d, want one", len(greatGrandchildren))
	}
	greatGrandchild := greatGrandchildren[0]
	outerDocument, outerURL := outer.Document(), outer.URL()
	innerDocument, innerURL := inner.Document(), inner.URL()
	grandchildDocument, grandchildURL := grandchild.Document(), grandchild.URL()

	firstResult := make(chan error, 1)
	go func() { firstResult <- outer.Navigate(context.Background(), server.URL+"/ancestor-first") }()
	select {
	case <-firstStarted:
	case <-time.After(2 * time.Second):
		t.Fatal("first ancestor candidate did not start")
	}

	secondContext, cancelSecond := context.WithCancel(context.Background())
	defer cancelSecond()
	secondResult := make(chan error, 1)
	go func() { secondResult <- outer.Navigate(secondContext, server.URL+"/ancestor-second") }()
	select {
	case <-secondStarted:
	case <-time.After(2 * time.Second):
		t.Fatal("replacement ancestor candidate did not start")
	}
	select {
	case <-firstCanceled:
	case <-time.After(2 * time.Second):
		t.Fatal("superseded ancestor candidate did not observe cancellation")
	}
	select {
	case err := <-firstResult:
		if err == nil {
			t.Fatal("superseded ancestor navigation unexpectedly succeeded")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("superseded ancestor navigation did not return")
	}

	greatGrandchildResult := make(chan error, 1)
	go func() { greatGrandchildResult <- greatGrandchild.Navigate(context.Background(), server.URL+"/great-grandchild-candidate") }()
	select {
	case <-greatGrandchildStarted:
	case <-time.After(2 * time.Second):
		t.Fatal("great-grandchild candidate did not start")
	}
	select {
	case err := <-greatGrandchildResult:
		if err != nil {
			t.Fatalf("great-grandchild navigation failed: %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("great-grandchild navigation did not commit")
	}
	greatGrandchildDocument, greatGrandchildURL := greatGrandchild.Document(), greatGrandchild.URL()
	session := greatGrandchild.parserSession
	if greatGrandchildDocument == nil || session == nil || session.owner == nil || greatGrandchild.runtimeCancel == nil {
		t.Fatal("great-grandchild did not retain its committed Runtime")
	}
	ownerDone := session.owner.done

	close(failSecond)
	select {
	case err := <-secondResult:
		if err == nil { t.Fatal("replacement ancestor navigation unexpectedly succeeded after transport failure") }
	case <-time.After(3 * time.Second):
		t.Fatal("replacement ancestor navigation did not return after transport failure")
	}
	select {
	case <-ownerDone:
		t.Fatal("superseding and failing replacement ancestor navigation retired great-grandchild Runtime")
	default:
	}
	if outer.IsDetached() || inner.IsDetached() || grandchild.IsDetached() || greatGrandchild.IsDetached() {
		t.Fatal("superseding and failing replacement ancestor navigation detached a committed Frame")
	}
	if outer.Document() != outerDocument || outer.URL() != outerURL ||
		inner.Document() != innerDocument || inner.URL() != innerURL ||
		grandchild.Document() != grandchildDocument || grandchild.URL() != grandchildURL {
		t.Fatal("superseding and failing replacement ancestor navigation changed an ancestor snapshot")
	}
	if greatGrandchild.Document() != greatGrandchildDocument || greatGrandchild.URL() != greatGrandchildURL ||
		greatGrandchild.parserSession != session || greatGrandchild.runtimeCancel == nil {
		t.Fatal("superseding and failing replacement ancestor navigation changed great-grandchild committed state")
	}

	if greatGrandchild.Parent() != grandchild || grandchild.Parent() != inner || inner.Parent() != outer {
		t.Fatal("superseding and failing replacement ancestor navigation changed nested Frame parent links")
	}
}

func TestSupersededCanceledAncestorNavigationPreservesCommittedGreatGrandchildRuntime(t *testing.T) {
	firstStarted := make(chan struct{})
	firstCanceled := make(chan struct{})
	secondStarted := make(chan struct{})
	secondCanceled := make(chan struct{})
	greatGrandchildStarted := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/parent":
			_, _ = io.WriteString(w, `<html><body><iframe id="outer"></iframe></body></html>`)
		case "/outer":
			_, _ = io.WriteString(w, `<html><body><iframe id="inner"></iframe></body></html>`)
		case "/inner":
			_, _ = io.WriteString(w, `<html><body><iframe id="grandchild"></iframe></body></html>`)
		case "/grandchild":
			_, _ = io.WriteString(w, `<html><body><iframe id="great-grandchild"></iframe></body></html>`)
		case "/ancestor-first":
			close(firstStarted)
			<-r.Context().Done()
			close(firstCanceled)
		case "/ancestor-second":
			close(secondStarted)
			<-r.Context().Done()
			close(secondCanceled)
		case "/great-grandchild-candidate":
			close(greatGrandchildStarted)
			_, _ = io.WriteString(w, "<html><body>great-grandchild commit survives canceled replacement</body></html>")
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	browser, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil {
		t.Fatal(err)
	}
	if err := page.Navigate(context.Background(), server.URL+"/parent"); err != nil {
		t.Fatalf("navigate parent: %v", err)
	}
	outer := page.MainFrame().Children()[0]
	if err := outer.Navigate(context.Background(), server.URL+"/outer"); err != nil {
		t.Fatalf("initial outer navigation: %v", err)
	}
	inner := outer.Children()[0]
	if err := inner.Navigate(context.Background(), server.URL+"/inner"); err != nil {
		t.Fatalf("initial inner navigation: %v", err)
	}
	grandchildren := inner.Children()
	if len(grandchildren) != 1 {
		t.Fatalf("inner child count = %d, want one grandchild Frame", len(grandchildren))
	}
	grandchild := grandchildren[0]
	if err := grandchild.Navigate(context.Background(), server.URL+"/grandchild"); err != nil {
		t.Fatalf("initial grandchild navigation: %v", err)
	}
	greatGrandchildren := grandchild.Children()
	if len(greatGrandchildren) != 1 {
		t.Fatalf("great-grandchild count = %d, want one", len(greatGrandchildren))
	}
	greatGrandchild := greatGrandchildren[0]
	outerDocument, outerURL := outer.Document(), outer.URL()
	innerDocument, innerURL := inner.Document(), inner.URL()
	grandchildDocument, grandchildURL := grandchild.Document(), grandchild.URL()

	firstResult := make(chan error, 1)
	go func() { firstResult <- outer.Navigate(context.Background(), server.URL+"/ancestor-first") }()
	select {
	case <-firstStarted:
	case <-time.After(2 * time.Second):
		t.Fatal("first ancestor candidate did not start")
	}

	secondContext, cancelSecond := context.WithCancel(context.Background())
	defer cancelSecond()
	secondResult := make(chan error, 1)
	go func() { secondResult <- outer.Navigate(secondContext, server.URL+"/ancestor-second") }()
	select {
	case <-secondStarted:
	case <-time.After(2 * time.Second):
		t.Fatal("replacement ancestor candidate did not start")
	}
	select {
	case <-firstCanceled:
	case <-time.After(2 * time.Second):
		t.Fatal("superseded ancestor candidate did not observe cancellation")
	}
	select {
	case err := <-firstResult:
		if err == nil {
			t.Fatal("superseded ancestor navigation unexpectedly succeeded")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("superseded ancestor navigation did not return")
	}

	greatGrandchildResult := make(chan error, 1)
	go func() { greatGrandchildResult <- greatGrandchild.Navigate(context.Background(), server.URL+"/great-grandchild-candidate") }()
	select {
	case <-greatGrandchildStarted:
	case <-time.After(2 * time.Second):
		t.Fatal("great-grandchild candidate did not start")
	}
	select {
	case err := <-greatGrandchildResult:
		if err != nil {
			t.Fatalf("great-grandchild navigation failed: %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("great-grandchild navigation did not commit")
	}
	greatGrandchildDocument, greatGrandchildURL := greatGrandchild.Document(), greatGrandchild.URL()
	session := greatGrandchild.parserSession
	if greatGrandchildDocument == nil || session == nil || session.owner == nil || greatGrandchild.runtimeCancel == nil {
		t.Fatal("great-grandchild did not retain its committed Runtime")
	}
	ownerDone := session.owner.done

	cancelSecond()
	select {
	case err := <-secondResult:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("replacement ancestor navigation error = %v, want context.Canceled", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("canceled replacement ancestor navigation did not return")
	}
	select {
	case <-secondCanceled:
	case <-time.After(2 * time.Second):
		t.Fatal("replacement ancestor request did not observe cancellation")
	}
	select {
	case <-ownerDone:
		t.Fatal("superseding and canceling ancestor navigation retired great-grandchild Runtime")
	default:
	}
	if outer.IsDetached() || inner.IsDetached() || grandchild.IsDetached() || greatGrandchild.IsDetached() {
		t.Fatal("superseding and canceling ancestor navigation detached a committed Frame")
	}
	if outer.Document() != outerDocument || outer.URL() != outerURL ||
		inner.Document() != innerDocument || inner.URL() != innerURL ||
		grandchild.Document() != grandchildDocument || grandchild.URL() != grandchildURL {
		t.Fatal("superseding and canceling ancestor navigation changed an ancestor snapshot")
	}
	if greatGrandchild.Document() != greatGrandchildDocument || greatGrandchild.URL() != greatGrandchildURL ||
		greatGrandchild.parserSession != session || greatGrandchild.runtimeCancel == nil {
		t.Fatal("superseding and canceling ancestor navigation changed great-grandchild committed state")
	}
}


func TestSupersededCanceledAncestorNavigationPreservesCommittedDeepDescendantRuntime(t *testing.T) {
	firstStarted := make(chan struct{})
	firstCanceled := make(chan struct{})
	secondStarted := make(chan struct{})
	secondCanceled := make(chan struct{})
	deepStarted := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/parent":
			_, _ = io.WriteString(w, `<html><body><iframe id="outer"></iframe></body></html>`)
		case "/outer":
			_, _ = io.WriteString(w, `<html><body><iframe id="inner"></iframe></body></html>`)
		case "/inner":
			_, _ = io.WriteString(w, `<html><body><iframe id="grandchild"></iframe></body></html>`)
		case "/ancestor-first":
			close(firstStarted)
			<-r.Context().Done()
			close(firstCanceled)
		case "/ancestor-second":
			close(secondStarted)
			<-r.Context().Done()
			close(secondCanceled)
		case "/deep-candidate":
			close(deepStarted)
			_, _ = io.WriteString(w, "<html><body>deep commit survives canceled replacement</body></html>")
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	browser, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil {
		t.Fatal(err)
	}
	if err := page.Navigate(context.Background(), server.URL+"/parent"); err != nil {
		t.Fatalf("navigate parent: %v", err)
	}
	outer := page.MainFrame().Children()[0]
	if err := outer.Navigate(context.Background(), server.URL+"/outer"); err != nil {
		t.Fatalf("initial outer navigation: %v", err)
	}
	inner := outer.Children()[0]
	if err := inner.Navigate(context.Background(), server.URL+"/inner"); err != nil {
		t.Fatalf("initial inner navigation: %v", err)
	}
	grandchildren := inner.Children()
	if len(grandchildren) != 1 {
		t.Fatalf("inner child count = %d, want one grandchild Frame", len(grandchildren))
	}
	grandchild := grandchildren[0]
	outerDocument, outerURL := outer.Document(), outer.URL()
	innerDocument, innerURL := inner.Document(), inner.URL()

	firstResult := make(chan error, 1)
	go func() { firstResult <- outer.Navigate(context.Background(), server.URL+"/ancestor-first") }()
	select {
	case <-firstStarted:
	case <-time.After(2 * time.Second):
		t.Fatal("first ancestor candidate did not start")
	}

	secondContext, cancelSecond := context.WithCancel(context.Background())
	defer cancelSecond()
	secondResult := make(chan error, 1)
	go func() { secondResult <- outer.Navigate(secondContext, server.URL+"/ancestor-second") }()
	select {
	case <-secondStarted:
	case <-time.After(2 * time.Second):
		t.Fatal("replacement ancestor candidate did not start")
	}
	select {
	case <-firstCanceled:
	case <-time.After(2 * time.Second):
		t.Fatal("superseded ancestor candidate did not observe cancellation")
	}
	select {
	case err := <-firstResult:
		if err == nil {
			t.Fatal("superseded ancestor navigation unexpectedly succeeded")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("superseded ancestor navigation did not return")
	}

	greatGrandchildResult := make(chan error, 1)
	go func() { greatGrandchildResult <- grandchild.Navigate(context.Background(), server.URL+"/deep-candidate") }()
	select {
	case <-deepStarted:
	case <-time.After(2 * time.Second):
		t.Fatal("deep descendant candidate did not start")
	}
	select {
	case err := <-greatGrandchildResult:
		if err != nil {
			t.Fatalf("deep descendant navigation failed: %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("deep descendant navigation did not commit")
	}
	deepDocument, deepURL := grandchild.Document(), grandchild.URL()
	session := grandchild.parserSession
	if deepDocument == nil || session == nil || session.owner == nil || grandchild.runtimeCancel == nil {
		t.Fatal("deep descendant did not retain its committed Runtime")
	}
	ownerDone := session.owner.done

	cancelSecond()
	select {
	case err := <-secondResult:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("replacement ancestor navigation error = %v, want context.Canceled", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("canceled replacement ancestor navigation did not return")
	}
	select {
	case <-secondCanceled:
	case <-time.After(2 * time.Second):
		t.Fatal("replacement ancestor request did not observe cancellation")
	}
	select {
	case <-ownerDone:
		t.Fatal("superseding and canceling ancestor navigation retired deep descendant Runtime")
	default:
	}
	if outer.IsDetached() || inner.IsDetached() || grandchild.IsDetached() {
		t.Fatal("superseding and canceling ancestor navigation detached a committed Frame")
	}
	if outer.Document() != outerDocument || outer.URL() != outerURL ||
		inner.Document() != innerDocument || inner.URL() != innerURL {
		t.Fatal("superseding and canceling ancestor navigation changed an ancestor snapshot")
	}
	if grandchild.Document() != deepDocument || grandchild.URL() != deepURL ||
		grandchild.parserSession != session || grandchild.runtimeCancel == nil {
		t.Fatal("superseding and canceling ancestor navigation changed deep descendant committed state")
	}
}


func TestFailedAncestorCandidatePreservesCommittedDeepDescendantRuntime(t *testing.T) {
	ancestorStarted := make(chan struct{})
	closeAncestor := make(chan struct{})
	deepDescendantStarted := make(chan struct{})
	releaseDeepDescendant := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/parent":
			_, _ = io.WriteString(w, `<html><body><iframe id="outer"></iframe></body></html>`)
		case "/outer":
			_, _ = io.WriteString(w, `<html><body><iframe id="inner"></iframe></body></html>`)
		case "/inner":
			_, _ = io.WriteString(w, `<html><body><iframe id="grandchild"></iframe></body></html>`)
		case "/ancestor-failure":
			close(ancestorStarted)
			select {
			case <-closeAncestor:
			case <-r.Context().Done():
				return
			}
			if hijacker, ok := w.(http.Hijacker); ok {
				conn, _, err := hijacker.Hijack()
				if err == nil {
					_ = conn.Close()
				}
			}
		case "/deep-descendant-candidate":
			close(deepDescendantStarted)
			select {
			case <-releaseDeepDescendant:
			case <-r.Context().Done():
				return
			}
			_, _ = io.WriteString(w, "<html><body><p>deep descendant survives failed ancestor</p></body></html>")
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	browser, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil {
		t.Fatal(err)
	}
	if err := page.Navigate(context.Background(), server.URL+"/parent"); err != nil {
		t.Fatalf("navigate parent: %v", err)
	}
	outer := page.MainFrame().Children()[0]
	if err := outer.Navigate(context.Background(), server.URL+"/outer"); err != nil {
		t.Fatalf("initial outer navigation: %v", err)
	}
	inner := outer.Children()[0]
	if err := inner.Navigate(context.Background(), server.URL+"/inner"); err != nil {
		t.Fatalf("initial inner navigation: %v", err)
	}
	grandchildren := inner.Children()
	if len(grandchildren) != 1 {
		t.Fatalf("inner child count = %d, want one grandchild Frame", len(grandchildren))
	}
	grandchild := grandchildren[0]
	outerDocument, outerURL := outer.Document(), outer.URL()
	innerDocument, innerURL := inner.Document(), inner.URL()

	ancestorResult := make(chan error, 1)
	go func() { ancestorResult <- outer.Navigate(context.Background(), server.URL+"/ancestor-failure") }()
	select {
	case <-ancestorStarted:
	case <-time.After(2 * time.Second):
		t.Fatal("ancestor failure candidate did not start")
	}

	greatGrandchildResult := make(chan error, 1)
	go func() { greatGrandchildResult <- grandchild.Navigate(context.Background(), server.URL+"/deep-descendant-candidate") }()
	select {
	case <-deepDescendantStarted:
	case <-time.After(2 * time.Second):
		t.Fatal("deep descendant navigation did not start")
	}
	close(releaseDeepDescendant)
	select {
	case err := <-greatGrandchildResult:
		if err != nil {
			t.Fatalf("deep descendant navigation failed: %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("deep descendant navigation did not commit")
	}
	committedDocument, committedURL := grandchild.Document(), grandchild.URL()
	session := grandchild.parserSession
	if committedDocument == nil || session == nil || session.owner == nil || grandchild.runtimeCancel == nil {
		t.Fatal("deep descendant did not commit a fresh Document and Runtime")
	}
	ownerDone := session.owner.done

	close(closeAncestor)
	select {
	case err := <-ancestorResult:
		if err == nil {
			t.Fatal("ancestor candidate unexpectedly succeeded after its connection was closed")
		}
	case <-time.After(3 * time.Second):
		t.Fatal("failed ancestor candidate did not return")
	}
	select {
	case <-ownerDone:
		t.Fatal("failed ancestor candidate retired the committed deep descendant Runtime")
	default:
	}
	if outer.IsDetached() || inner.IsDetached() || grandchild.IsDetached() {
		t.Fatal("failed ancestor candidate detached an existing nested Frame")
	}
	if outer.Document() != outerDocument || outer.URL() != outerURL ||
		inner.Document() != innerDocument || inner.URL() != innerURL {
		t.Fatal("failed ancestor candidate changed a committed ancestor snapshot")
	}
	if grandchild.Parent() != inner || inner.Parent() != outer {
		t.Fatal("failed ancestor candidate changed nested Frame parent links")
	}
	if grandchild.Document() != committedDocument || grandchild.URL() != committedURL {
		t.Fatal("failed ancestor candidate changed deep descendant's committed Document/URL")
	}
	if grandchild.parserSession != session || grandchild.runtimeCancel == nil {
		t.Fatal("failed ancestor candidate replaced deep descendant's committed Runtime")
	}
	if outer.URL() != server.URL+"/outer" {
		t.Fatalf("outer URL = %q after failed candidate, want previous committed URL", outer.URL())
	}
}


func TestAncestorExternalScriptFailurePreservesCommittedDeepDescendantRuntime(t *testing.T) {
	ancestorStarted := make(chan struct{})
	externalScriptRequested := make(chan struct{})
	releaseExternalScript := make(chan struct{})
	deepDescendantStarted := make(chan struct{})
	releaseDeepDescendant := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/parent":
			_, _ = io.WriteString(w, `<html><body><iframe id="outer"></iframe></body></html>`)
		case "/outer":
			_, _ = io.WriteString(w, `<html><body><iframe id="inner"></iframe></body></html>`)
		case "/inner":
			_, _ = io.WriteString(w, `<html><body><iframe id="grandchild"></iframe></body></html>`)
		case "/ancestor-external-script-failure":
			close(ancestorStarted)
			_, _ = io.WriteString(w, `<html><body><script src="/ancestor-failure.js"></script></body></html>`)
		case "/ancestor-failure.js":
			close(externalScriptRequested)
			select {
			case <-releaseExternalScript:
			case <-r.Context().Done():
				return
			}
			_, _ = io.WriteString(w, `throw new Error("deep ancestor external script failure")`)
		case "/deep-descendant-candidate":
			close(deepDescendantStarted)
			select {
			case <-releaseDeepDescendant:
			case <-r.Context().Done():
				return
			}
			_, _ = io.WriteString(w, "<html><body><p>deep descendant remains committed</p></body></html>")
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	browser, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil {
		t.Fatal(err)
	}
	if err := page.Navigate(context.Background(), server.URL+"/parent"); err != nil {
		t.Fatalf("navigate parent: %v", err)
	}
	outer := page.MainFrame().Children()[0]
	if err := outer.Navigate(context.Background(), server.URL+"/outer"); err != nil {
		t.Fatalf("initial outer navigation: %v", err)
	}
	inner := outer.Children()[0]
	if err := inner.Navigate(context.Background(), server.URL+"/inner"); err != nil {
		t.Fatalf("initial inner navigation: %v", err)
	}
	grandchildren := inner.Children()
	if len(grandchildren) != 1 {
		t.Fatalf("inner child count = %d, want one grandchild Frame", len(grandchildren))
	}
	grandchild := grandchildren[0]
	outerDocument, outerURL := outer.Document(), outer.URL()
	innerDocument, innerURL := inner.Document(), inner.URL()

	ancestorResult := make(chan error, 1)
	go func() {
		ancestorResult <- outer.Navigate(context.Background(), server.URL+"/ancestor-external-script-failure")
	}()
	select {
	case <-ancestorStarted:
	case <-time.After(2 * time.Second):
		t.Fatal("ancestor candidate request did not start")
	}
	select {
	case <-externalScriptRequested:
	case <-time.After(2 * time.Second):
		t.Fatal("ancestor external parser-blocking script was not requested")
	}

	greatGrandchildResult := make(chan error, 1)
	go func() {
		greatGrandchildResult <- grandchild.Navigate(context.Background(), server.URL+"/deep-descendant-candidate")
	}()
	select {
	case <-deepDescendantStarted:
	case <-time.After(2 * time.Second):
		t.Fatal("deep descendant candidate request did not start")
	}
	close(releaseDeepDescendant)
	select {
	case err := <-greatGrandchildResult:
		if err != nil {
			t.Fatalf("deep descendant navigation failed: %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("deep descendant navigation did not commit")
	}
	committedDocument, committedURL := grandchild.Document(), grandchild.URL()
	session := grandchild.parserSession
	if committedDocument == nil || session == nil || session.owner == nil || grandchild.runtimeCancel == nil {
		t.Fatal("deep descendant did not retain a committed Document and Runtime")
	}
	ownerDone := session.owner.done
	close(releaseExternalScript)

	select {
	case err := <-ancestorResult:
		if err == nil || !strings.Contains(err.Error(), "deep ancestor external script failure") {
			t.Fatalf("ancestor navigation error = %v, want external script execution failure", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("ancestor external script failure did not return")
	}
	select {
	case <-ownerDone:
		t.Fatal("failed ancestor external-script candidate retired the deep descendant Runtime")
	default:
	}
	if outer.IsDetached() || inner.IsDetached() || grandchild.IsDetached() {
		t.Fatal("failed ancestor external-script candidate detached a nested Frame")
	}
	if outer.Document() != outerDocument || outer.URL() != outerURL ||
		inner.Document() != innerDocument || inner.URL() != innerURL {
		t.Fatal("failed ancestor external-script candidate changed an ancestor snapshot")
	}
	if grandchild.Parent() != inner || inner.Parent() != outer {
		t.Fatal("failed ancestor external-script candidate changed nested Frame parent links")
	}
	if grandchild.Document() != committedDocument || grandchild.URL() != committedURL {
		t.Fatal("failed ancestor external-script candidate changed deep descendant's committed snapshot")
	}
	if grandchild.parserSession != session || grandchild.runtimeCancel == nil {
		t.Fatal("failed ancestor external-script candidate changed deep descendant Runtime ownership")
	}
	if outer.URL() != server.URL+"/outer" {
		t.Fatalf("outer URL after external script failure = %q, want previous committed URL", outer.URL())
	}
}


func TestAncestorCommitRetiresDeepDescendantCommittedDuringCandidateFetch(t *testing.T) {
	ancestorStarted := make(chan struct{})
	releaseAncestor := make(chan struct{})
	deepDescendantStarted := make(chan struct{})
	releaseDeepDescendant := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/parent":
			_, _ = io.WriteString(w, `<html><body><iframe id="outer"></iframe></body></html>`)
		case "/outer":
			_, _ = io.WriteString(w, `<html><body><iframe id="inner"></iframe></body></html>`)
		case "/inner":
			_, _ = io.WriteString(w, `<html><body><iframe id="grandchild"></iframe></body></html>`)
		case "/ancestor-candidate":
			close(ancestorStarted)
			select {
			case <-releaseAncestor:
			case <-r.Context().Done():
				return
			}
			_, _ = io.WriteString(w, `<html><body><iframe id="replacement"></iframe></body></html>`)
		case "/deep-descendant-candidate":
			close(deepDescendantStarted)
			select {
			case <-releaseDeepDescendant:
			case <-r.Context().Done():
				return
			}
			_, _ = io.WriteString(w, "<html><body><p>deep descendant committed before ancestor</p></body></html>")
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	browser, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil {
		t.Fatal(err)
	}
	if err := page.Navigate(context.Background(), server.URL+"/parent"); err != nil {
		t.Fatalf("navigate parent: %v", err)
	}
	outer := page.MainFrame().Children()[0]
	if err := outer.Navigate(context.Background(), server.URL+"/outer"); err != nil {
		t.Fatalf("initial outer navigation: %v", err)
	}
	inner := outer.Children()[0]
	if err := inner.Navigate(context.Background(), server.URL+"/inner"); err != nil {
		t.Fatalf("initial inner navigation: %v", err)
	}
	grandchildren := inner.Children()
	if len(grandchildren) != 1 {
		t.Fatalf("inner child count = %d, want one grandchild Frame", len(grandchildren))
	}
	grandchild := grandchildren[0]

	ancestorResult := make(chan error, 1)
	go func() { ancestorResult <- outer.Navigate(context.Background(), server.URL+"/ancestor-candidate") }()
	select {
	case <-ancestorStarted:
	case <-time.After(2 * time.Second):
		t.Fatal("ancestor candidate request did not start")
	}

	greatGrandchildResult := make(chan error, 1)
	go func() { greatGrandchildResult <- grandchild.Navigate(context.Background(), server.URL+"/deep-descendant-candidate") }()
	select {
	case <-deepDescendantStarted:
	case <-time.After(2 * time.Second):
		t.Fatal("deep descendant candidate request did not start")
	}
	close(releaseDeepDescendant)
	select {
	case err := <-greatGrandchildResult:
		if err != nil {
			t.Fatalf("deep descendant navigation failed before ancestor commit: %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("deep descendant navigation did not commit while ancestor candidate was fetching")
	}
	deepDocument, deepURL := grandchild.Document(), grandchild.URL()
	deepSession := grandchild.parserSession
	if deepDocument == nil || deepSession == nil || deepSession.owner == nil || grandchild.runtimeCancel == nil {
		t.Fatal("deep descendant did not commit a Document and Runtime")
	}
	deepOwnerDone := deepSession.owner.done

	close(releaseAncestor)
	select {
	case err := <-ancestorResult:
		if err != nil {
			t.Fatalf("ancestor replacement navigation failed: %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("ancestor replacement navigation did not commit")
	}
	select {
	case <-deepOwnerDone:
	case <-time.After(2 * time.Second):
		t.Fatal("ancestor commit did not retire deep descendant Runtime")
	}
	if !inner.IsDetached() || inner.Parent() != nil {
		t.Fatal("ancestor commit did not detach the old inner Frame")
	}
	if !grandchild.IsDetached() || grandchild.Parent() != nil {
		t.Fatal("ancestor commit did not detach the old grandchild Frame")
	}
	if inner.parserSession != nil || inner.runtimeCancel != nil {
		t.Fatal("retired inner Frame retained its parser Runtime")
	}
	if grandchild.parserSession != nil || grandchild.runtimeCancel != nil {
		t.Fatal("retired grandchild Frame retained its parser Runtime")
	}
	if grandchild.Document() != deepDocument || grandchild.URL() != deepURL {
		t.Fatal("ancestor commit rewrote deep descendant's last committed Document/URL snapshot")
	}
	if outer.URL() != server.URL+"/ancestor-candidate" {
		t.Fatalf("ancestor URL = %q, want committed candidate URL", outer.URL())
	}
	children := outer.Children()
	if len(children) != 1 || children[0] == inner {
		t.Fatalf("replacement child count = %d, old inner reused = %v", len(children), len(children) == 1 && children[0] == inner)
	}
	owner := children[0].Element()
	if owner == nil {
		t.Fatal("replacement child Frame has no owner element")
	}
	if id, ok := owner.GetAttribute("id"); !ok || id != "replacement" {
		t.Fatalf("replacement iframe id = %q, %v; want replacement", id, ok)
	}
}


func TestAncestorCommitRetiresGreatGrandchildCommittedDuringCandidateFetch(t *testing.T) {
	ancestorStarted := make(chan struct{})
	releaseAncestor := make(chan struct{})
	greatGrandchildStarted := make(chan struct{})
	releaseGreatGrandchild := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/parent":
			_, _ = io.WriteString(w, `<html><body><iframe id="outer"></iframe></body></html>`)
		case "/outer":
			_, _ = io.WriteString(w, `<html><body><iframe id="inner"></iframe></body></html>`)
		case "/inner":
			_, _ = io.WriteString(w, `<html><body><iframe id="grandchild"></iframe></body></html>`)
		case "/grandchild":
			_, _ = io.WriteString(w, `<html><body><iframe id="great-grandchild"></iframe></body></html>`)
		case "/ancestor-candidate":
			close(ancestorStarted)
			select {
			case <-releaseAncestor:
			case <-r.Context().Done():
				return
			}
			_, _ = io.WriteString(w, `<html><body><iframe id="replacement"></iframe></body></html>`)
		case "/great-grandchild-candidate":
			close(greatGrandchildStarted)
			select {
			case <-releaseGreatGrandchild:
			case <-r.Context().Done():
				return
			}
			_, _ = io.WriteString(w, "<html><body><p>great-grandchild committed before ancestor</p></body></html>")
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }
	if err := page.Navigate(context.Background(), server.URL+"/parent"); err != nil { t.Fatalf("navigate parent: %v", err) }
	outer := page.MainFrame().Children()[0]
	if err := outer.Navigate(context.Background(), server.URL+"/outer"); err != nil { t.Fatalf("navigate outer: %v", err) }
	inner := outer.Children()[0]
	if err := inner.Navigate(context.Background(), server.URL+"/inner"); err != nil { t.Fatalf("navigate inner: %v", err) }
	grandchild := inner.Children()[0]
	if err := grandchild.Navigate(context.Background(), server.URL+"/grandchild"); err != nil { t.Fatalf("navigate grandchild: %v", err) }
	greatGrandchildren := grandchild.Children()
	if len(greatGrandchildren) != 1 { t.Fatalf("great-grandchild count = %d, want one", len(greatGrandchildren)) }
	greatGrandchild := greatGrandchildren[0]

	ancestorResult := make(chan error, 1)
	go func() { ancestorResult <- outer.Navigate(context.Background(), server.URL+"/ancestor-candidate") }()
	select {
	case <-ancestorStarted:
	case <-time.After(2 * time.Second): t.Fatal("ancestor candidate request did not start")
	}
	greatResult := make(chan error, 1)
	go func() { greatResult <- greatGrandchild.Navigate(context.Background(), server.URL+"/great-grandchild-candidate") }()
	select {
	case <-greatGrandchildStarted:
	case <-time.After(2 * time.Second): t.Fatal("great-grandchild candidate request did not start")
	}
	close(releaseGreatGrandchild)
	select {
	case err := <-greatResult:
		if err != nil { t.Fatalf("great-grandchild navigation failed: %v", err) }
	case <-time.After(3 * time.Second): t.Fatal("great-grandchild navigation did not commit")
	}
	committedDocument, committedURL := greatGrandchild.Document(), greatGrandchild.URL()
	committedSession := greatGrandchild.parserSession
	if committedDocument == nil || committedSession == nil || committedSession.owner == nil || greatGrandchild.runtimeCancel == nil {
		t.Fatal("great-grandchild did not commit a Document and Runtime")
	}
	ownerDone := committedSession.owner.done

	close(releaseAncestor)
	select {
	case err := <-ancestorResult:
		if err != nil { t.Fatalf("ancestor replacement navigation failed: %v", err) }
	case <-time.After(3 * time.Second): t.Fatal("ancestor replacement navigation did not commit")
	}
	select {
	case <-ownerDone:
	case <-time.After(2 * time.Second): t.Fatal("ancestor commit did not retire great-grandchild Runtime")
	}
	for name, frame := range map[string]*Frame{"inner": inner, "grandchild": grandchild, "great-grandchild": greatGrandchild} {
		if !frame.IsDetached() || frame.Parent() != nil { t.Errorf("%s Frame was not detached from its parent", name) }
		if frame.parserSession != nil || frame.runtimeCancel != nil { t.Errorf("detached %s Frame retained parser Runtime state", name) }
	}
	if greatGrandchild.Document() != committedDocument || greatGrandchild.URL() != committedURL {
		t.Fatal("ancestor commit rewrote great-grandchild's last committed Document/URL snapshot")
	}
	if outer.URL() != server.URL+"/ancestor-candidate" { t.Fatalf("outer URL = %q, want committed ancestor candidate", outer.URL()) }
	children := outer.Children()
	if len(children) != 1 || children[0] == inner { t.Fatalf("replacement child count = %d, old inner reused = %v", len(children), len(children) == 1 && children[0] == inner) }
	if owner := children[0].Element(); owner == nil {
		t.Fatal("replacement child Frame has no owner element")
	} else if id, ok := owner.GetAttribute("id"); !ok || id != "replacement" {
		t.Fatalf("replacement iframe id = %q, %v; want replacement", id, ok)
	}
}

func TestSupersededAncestorReplacementCommitRetiresGreatGrandchildCommittedDuringFetch(t *testing.T) {
	firstStarted := make(chan struct{})
	firstCanceled := make(chan struct{})
	replacementStarted := make(chan struct{})
	releaseReplacement := make(chan struct{})
	greatGrandchildStarted := make(chan struct{})
	releaseGreatGrandchild := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/parent":
			_, _ = io.WriteString(w, `<html><body><iframe id="outer"></iframe></body></html>`)
		case "/outer":
			_, _ = io.WriteString(w, `<html><body><iframe id="inner"></iframe></body></html>`)
		case "/inner":
			_, _ = io.WriteString(w, `<html><body><iframe id="grandchild"></iframe></body></html>`)
		case "/grandchild":
			_, _ = io.WriteString(w, `<html><body><iframe id="great-grandchild"></iframe></body></html>`)
		case "/ancestor-first":
			close(firstStarted)
			<-r.Context().Done()
			close(firstCanceled)
		case "/ancestor-replacement":
			close(replacementStarted)
			select {
			case <-releaseReplacement:
			case <-r.Context().Done():
				return
			}
			_, _ = io.WriteString(w, `<html><body><iframe id="replacement"></iframe></body></html>`)
		case "/great-grandchild-candidate":
			close(greatGrandchildStarted)
			select {
			case <-releaseGreatGrandchild:
			case <-r.Context().Done():
				return
			}
			_, _ = io.WriteString(w, "<html><body><p>great-grandchild committed before ancestor</p></body></html>")
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }
	if err := page.Navigate(context.Background(), server.URL+"/parent"); err != nil { t.Fatalf("navigate parent: %v", err) }
	outer := page.MainFrame().Children()[0]
	if err := outer.Navigate(context.Background(), server.URL+"/outer"); err != nil { t.Fatalf("navigate outer: %v", err) }
	inner := outer.Children()[0]
	if err := inner.Navigate(context.Background(), server.URL+"/inner"); err != nil { t.Fatalf("navigate inner: %v", err) }
	grandchild := inner.Children()[0]
	if err := grandchild.Navigate(context.Background(), server.URL+"/grandchild"); err != nil { t.Fatalf("navigate grandchild: %v", err) }
	greatGrandchildren := grandchild.Children()
	if len(greatGrandchildren) != 1 { t.Fatalf("great-grandchild count = %d, want one", len(greatGrandchildren)) }
	greatGrandchild := greatGrandchildren[0]

	firstResult := make(chan error, 1)
	go func() { firstResult <- outer.Navigate(context.Background(), server.URL+"/ancestor-first") }()
	select {
	case <-firstStarted:
	case <-time.After(2 * time.Second): t.Fatal("first replacement ancestor candidate request did not start")
	}
	replacementResult := make(chan error, 1)
	go func() { replacementResult <- outer.Navigate(context.Background(), server.URL+"/ancestor-replacement") }()
	select {
	case <-replacementStarted:
	case <-time.After(2 * time.Second): t.Fatal("replacement ancestor candidate request did not start")
	}
	select {
	case <-firstCanceled:
	case <-time.After(2 * time.Second): t.Fatal("superseded first candidate did not observe cancellation")
	}
	select {
	case err := <-firstResult:
		if err == nil { t.Fatal("superseded first candidate unexpectedly succeeded") }
	case <-time.After(2 * time.Second): t.Fatal("superseded first candidate did not return")
	}
	greatResult := make(chan error, 1)
	go func() { greatResult <- greatGrandchild.Navigate(context.Background(), server.URL+"/great-grandchild-candidate") }()
	select {
	case <-greatGrandchildStarted:
	case <-time.After(2 * time.Second): t.Fatal("great-grandchild candidate request did not start")
	}
	close(releaseGreatGrandchild)
	select {
	case err := <-greatResult:
		if err != nil { t.Fatalf("great-grandchild navigation failed: %v", err) }
	case <-time.After(3 * time.Second): t.Fatal("great-grandchild navigation did not commit")
	}
	committedDocument, committedURL := greatGrandchild.Document(), greatGrandchild.URL()
	committedSession := greatGrandchild.parserSession
	if committedDocument == nil || committedSession == nil || committedSession.owner == nil || greatGrandchild.runtimeCancel == nil {
		t.Fatal("great-grandchild did not commit a Document and Runtime")
	}
	ownerDone := committedSession.owner.done

	close(releaseReplacement)
	select {
	case err := <-replacementResult:
		if err != nil { t.Fatalf("replacement ancestor navigation failed: %v", err) }
	case <-time.After(3 * time.Second): t.Fatal("ancestor replacement navigation did not commit")
	}
	select {
	case <-ownerDone:
	case <-time.After(2 * time.Second): t.Fatal("replacement ancestor commit did not retire great-grandchild Runtime")
	}
	for name, frame := range map[string]*Frame{"inner": inner, "grandchild": grandchild, "great-grandchild": greatGrandchild} {
		if !frame.IsDetached() || frame.Parent() != nil { t.Errorf("%s Frame was not detached from its parent", name) }
		if frame.parserSession != nil || frame.runtimeCancel != nil { t.Errorf("detached %s Frame retained parser Runtime state", name) }
	}
	if greatGrandchild.Document() != committedDocument || greatGrandchild.URL() != committedURL {
		t.Fatal("ancestor commit rewrote great-grandchild's last committed Document/URL snapshot")
	}
	if outer.URL() != server.URL+"/ancestor-replacement" { t.Fatalf("outer URL = %q, want committed ancestor candidate", outer.URL()) }
	children := outer.Children()
	if len(children) != 1 || children[0] == inner { t.Fatalf("replacement child count = %d, old inner reused = %v", len(children), len(children) == 1 && children[0] == inner) }
	if owner := children[0].Element(); owner == nil {
		t.Fatal("replacement child Frame has no owner element")
	} else if id, ok := owner.GetAttribute("id"); !ok || id != "replacement" {
		t.Fatalf("replacement iframe id = %q, %v; want replacement", id, ok)
	}
}

func TestSupersededAncestorReplacementCommitCancelsGreatGrandchildNavigationDuringFetch(t *testing.T) {
	firstStarted := make(chan struct{})
	firstCanceled := make(chan struct{})
	replacementStarted := make(chan struct{})
	releaseReplacement := make(chan struct{})
	greatGrandchildStarted := make(chan struct{})
	greatGrandchildRequestCanceled := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/parent":
			_, _ = io.WriteString(w, `<html><body><iframe id="outer"></iframe></body></html>`)
		case "/outer":
			_, _ = io.WriteString(w, `<html><body><iframe id="inner"></iframe></body></html>`)
		case "/inner":
			_, _ = io.WriteString(w, `<html><body><iframe id="grandchild"></iframe></body></html>`)
		case "/grandchild":
			_, _ = io.WriteString(w, `<html><body><iframe id="great-grandchild"></iframe></body></html>`)
		case "/great-grandchild-stable":
			_, _ = io.WriteString(w, "<html><body><p>great-grandchild stable baseline</p></body></html>")
		case "/ancestor-first":
			close(firstStarted)
			<-r.Context().Done()
			close(firstCanceled)
		case "/ancestor-replacement":
			close(replacementStarted)
			select {
			case <-releaseReplacement:
			case <-r.Context().Done():
				return
			}
			_, _ = io.WriteString(w, `<html><body><iframe id="replacement"></iframe></body></html>`)
		case "/great-grandchild-slow":
			close(greatGrandchildStarted)
			<-r.Context().Done()
			close(greatGrandchildRequestCanceled)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }
	if err := page.Navigate(context.Background(), server.URL+"/parent"); err != nil { t.Fatalf("navigate parent: %v", err) }
	outer := page.MainFrame().Children()[0]
	if err := outer.Navigate(context.Background(), server.URL+"/outer"); err != nil { t.Fatalf("navigate outer: %v", err) }
	inner := outer.Children()[0]
	if err := inner.Navigate(context.Background(), server.URL+"/inner"); err != nil { t.Fatalf("navigate inner: %v", err) }
	grandchild := inner.Children()[0]
	if err := grandchild.Navigate(context.Background(), server.URL+"/grandchild"); err != nil { t.Fatalf("navigate grandchild: %v", err) }
	greatGrandchildren := grandchild.Children()
	if len(greatGrandchildren) != 1 { t.Fatalf("great-grandchild count = %d, want one", len(greatGrandchildren)) }
	greatGrandchild := greatGrandchildren[0]
	if err := greatGrandchild.Navigate(context.Background(), server.URL+"/great-grandchild-stable"); err != nil {
		t.Fatalf("initial great-grandchild navigation: %v", err)
	}

	firstResult := make(chan error, 1)
	go func() { firstResult <- outer.Navigate(context.Background(), server.URL+"/ancestor-first") }()
	select {
	case <-firstStarted:
	case <-time.After(2 * time.Second): t.Fatal("first replacement ancestor candidate request did not start")
	}
	replacementResult := make(chan error, 1)
	go func() { replacementResult <- outer.Navigate(context.Background(), server.URL+"/ancestor-replacement") }()
	select {
	case <-replacementStarted:
	case <-time.After(2 * time.Second): t.Fatal("replacement ancestor candidate request did not start")
	}
	select {
	case <-firstCanceled:
	case <-time.After(2 * time.Second): t.Fatal("superseded first candidate did not observe cancellation")
	}
	select {
	case err := <-firstResult:
		if err == nil { t.Fatal("superseded first candidate unexpectedly succeeded") }
	case <-time.After(2 * time.Second): t.Fatal("superseded first candidate did not return")
	}
	committedDocument, committedURL := greatGrandchild.Document(), greatGrandchild.URL()
	committedSession := greatGrandchild.parserSession
	if committedDocument == nil || committedSession == nil || committedSession.owner == nil || greatGrandchild.runtimeCancel == nil {
		t.Fatal("great-grandchild did not retain its committed Document and Runtime")
	}
	ownerDone := committedSession.owner.done
	greatResult := make(chan error, 1)
	go func() { greatResult <- greatGrandchild.Navigate(context.Background(), server.URL+"/great-grandchild-slow") }()
	select {
	case <-greatGrandchildStarted:
	case <-time.After(2 * time.Second): t.Fatal("great-grandchild in-flight request did not start")
}
	close(releaseReplacement)
	select {
	case err := <-replacementResult:
		if err != nil { t.Fatalf("replacement ancestor navigation failed: %v", err) }
	case <-time.After(3 * time.Second): t.Fatal("ancestor replacement navigation did not commit")
	}
	select {
	case err := <-greatResult:
		if err == nil { t.Fatal("great-grandchild navigation succeeded after ancestor replacement committed") }
	case <-time.After(2 * time.Second): t.Fatal("ancestor replacement did not cancel great-grandchild navigation")
	}
	select {
	case <-greatGrandchildRequestCanceled:
	case <-time.After(2 * time.Second): t.Fatal("ancestor replacement did not cancel great-grandchild request context")
	}
	select {
	case <-ownerDone:
	case <-time.After(2 * time.Second): t.Fatal("replacement ancestor commit did not retire great-grandchild Runtime")
	}
	for name, frame := range map[string]*Frame{"inner": inner, "grandchild": grandchild, "great-grandchild": greatGrandchild} {
		if !frame.IsDetached() || frame.Parent() != nil { t.Errorf("%s Frame was not detached from its parent", name) }
		if frame.parserSession != nil || frame.runtimeCancel != nil { t.Errorf("detached %s Frame retained parser Runtime state", name) }
	}
	if greatGrandchild.Document() != committedDocument || greatGrandchild.URL() != committedURL {
		t.Fatal("ancestor commit rewrote great-grandchild's last committed Document/URL snapshot")
	}
	if outer.URL() != server.URL+"/ancestor-replacement" { t.Fatalf("outer URL = %q, want committed ancestor candidate", outer.URL()) }
	children := outer.Children()
	if len(children) != 1 || children[0] == inner { t.Fatalf("replacement child count = %d, old inner reused = %v", len(children), len(children) == 1 && children[0] == inner) }
	if owner := children[0].Element(); owner == nil {
		t.Fatal("replacement child Frame has no owner element")
	} else if id, ok := owner.GetAttribute("id"); !ok || id != "replacement" {
		t.Fatalf("replacement iframe id = %q, %v; want replacement", id, ok)
	}
}

func TestCanceledSupersededAncestorReplacementPreservesGreatGrandchildNavigationDuringFetch(t *testing.T) {
	firstStarted := make(chan struct{})
	firstCanceled := make(chan struct{})
	replacementStarted := make(chan struct{})
	replacementCanceled := make(chan struct{})
	greatGrandchildResponse := make(chan struct{})
	greatGrandchildStarted := make(chan struct{})
	greatGrandchildRequestCompleted := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/parent":
			_, _ = io.WriteString(w, `<html><body><iframe id="outer"></iframe></body></html>`)
		case "/outer":
			_, _ = io.WriteString(w, `<html><body><iframe id="inner"></iframe></body></html>`)
		case "/inner":
			_, _ = io.WriteString(w, `<html><body><iframe id="grandchild"></iframe></body></html>`)
		case "/grandchild":
			_, _ = io.WriteString(w, `<html><body><iframe id="great-grandchild"></iframe></body></html>`)
		case "/great-grandchild-stable":
			_, _ = io.WriteString(w, "<html><body><p>great-grandchild stable baseline</p></body></html>")
		case "/ancestor-first":
			close(firstStarted)
			<-r.Context().Done()
			close(firstCanceled)
		case "/ancestor-replacement":
			close(replacementStarted)
			<-r.Context().Done()
			close(replacementCanceled)
		case "/great-grandchild-slow":
			close(greatGrandchildStarted)
			select {
			case <-greatGrandchildResponse:
			case <-r.Context().Done():
				return
			}
			_, _ = io.WriteString(w, "<html><body><p>great-grandchild navigation survived ancestor cancellation</p></body></html>")
			close(greatGrandchildRequestCompleted)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }
	if err := page.Navigate(context.Background(), server.URL+"/parent"); err != nil { t.Fatalf("navigate parent: %v", err) }
	outer := page.MainFrame().Children()[0]
	if err := outer.Navigate(context.Background(), server.URL+"/outer"); err != nil { t.Fatalf("navigate outer: %v", err) }
	inner := outer.Children()[0]
	if err := inner.Navigate(context.Background(), server.URL+"/inner"); err != nil { t.Fatalf("navigate inner: %v", err) }
	grandchild := inner.Children()[0]
	if err := grandchild.Navigate(context.Background(), server.URL+"/grandchild"); err != nil { t.Fatalf("navigate grandchild: %v", err) }
	greatGrandchildren := grandchild.Children()
	if len(greatGrandchildren) != 1 { t.Fatalf("great-grandchild count = %d, want one", len(greatGrandchildren)) }
	greatGrandchild := greatGrandchildren[0]
	if err := greatGrandchild.Navigate(context.Background(), server.URL+"/great-grandchild-stable"); err != nil {
		t.Fatalf("initial great-grandchild navigation: %v", err)
	}

	firstResult := make(chan error, 1)
	go func() { firstResult <- outer.Navigate(context.Background(), server.URL+"/ancestor-first") }()
	select {
	case <-firstStarted:
	case <-time.After(2 * time.Second): t.Fatal("first replacement ancestor candidate request did not start")
	}
	replacementCtx, cancelReplacement := context.WithCancel(context.Background())
	defer cancelReplacement()
	replacementResult := make(chan error, 1)
	go func() { replacementResult <- outer.Navigate(replacementCtx, server.URL+"/ancestor-replacement") }()
	select {
	case <-replacementStarted:
	case <-time.After(2 * time.Second): t.Fatal("replacement ancestor candidate request did not start")
	}
	select {
	case <-firstCanceled:
	case <-time.After(2 * time.Second): t.Fatal("superseded first candidate did not observe cancellation")
	}
	select {
	case err := <-firstResult:
		if err == nil { t.Fatal("superseded first candidate unexpectedly succeeded") }
	case <-time.After(2 * time.Second): t.Fatal("superseded first candidate did not return")
	}
	committedDocument, committedURL := greatGrandchild.Document(), greatGrandchild.URL()
	committedSession := greatGrandchild.parserSession
	if committedDocument == nil || committedSession == nil || committedSession.owner == nil || greatGrandchild.runtimeCancel == nil {
		t.Fatal("great-grandchild did not retain its committed Document and Runtime")
	}
	ownerDone := committedSession.owner.done
	greatResult := make(chan error, 1)
	go func() { greatResult <- greatGrandchild.Navigate(context.Background(), server.URL+"/great-grandchild-slow") }()
	select {
	case <-greatGrandchildStarted:
	case <-time.After(2 * time.Second): t.Fatal("great-grandchild in-flight request did not start")
}
	cancelReplacement()
	select {
	case err := <-replacementResult:
		if err == nil { t.Fatal("canceled replacement ancestor navigation unexpectedly succeeded") }
	case <-time.After(2 * time.Second): t.Fatal("canceled replacement ancestor navigation did not return")
	}
	select {
	case <-replacementCanceled:
	case <-time.After(2 * time.Second): t.Fatal("replacement request did not observe cancellation")
	}
	select {
	case <-greatGrandchildRequestCompleted:
		t.Fatal("great-grandchild response completed before it was released")
	default:
	}
	close(greatGrandchildResponse)
	select {
	case err := <-greatResult:
		if err != nil { t.Fatalf("great-grandchild navigation did not survive ancestor cancellation: %v", err) }
	case <-time.After(3 * time.Second): t.Fatal("great-grandchild navigation did not commit after ancestor cancellation")
	}
	select {
	case <-greatGrandchildRequestCompleted:
	case <-time.After(2 * time.Second): t.Fatal("great-grandchild request did not complete")
	}
	select {
	case <-ownerDone:
	case <-time.After(2 * time.Second): t.Fatal("great-grandchild navigation did not retire its previous Runtime owner")
	}
	newSession := greatGrandchild.parserSession
	if newSession == nil || newSession.owner == nil || greatGrandchild.runtimeCancel == nil {
		t.Fatal("great-grandchild navigation did not install a replacement Runtime")
	}
	select {
	case <-newSession.owner.done:
		t.Fatal("great-grandchild replacement Runtime was unexpectedly retired")
	default:
	}
	if greatGrandchild.IsDetached() || greatGrandchild.Parent() != grandchild {
		t.Fatal("canceled ancestor replacement detached the great-grandchild Frame")
	}
	if greatGrandchild.Document() == committedDocument || greatGrandchild.URL() == committedURL {
		t.Fatal("great-grandchild navigation did not publish its new committed Document/URL")
	}
	if outer.URL() != server.URL+"/outer" {
		t.Fatalf("outer URL = %q, want previously committed URL", outer.URL())
	}
	if len(outer.Children()) != 1 || outer.Children()[0] != inner {
		t.Fatal("canceled ancestor replacement changed the committed descendant Frame tree")
	}

}

func TestFailedSupersededAncestorReplacementPreservesGreatGrandchildNavigationDuringFetch(t *testing.T) {
	firstStarted := make(chan struct{})
	firstCanceled := make(chan struct{})
	replacementStarted := make(chan struct{})
	failReplacement := make(chan struct{})
	greatGrandchildResponse := make(chan struct{})
	greatGrandchildStarted := make(chan struct{})
	greatGrandchildRequestCompleted := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/parent":
			_, _ = io.WriteString(w, `<html><body><iframe id="outer"></iframe></body></html>`)
		case "/outer":
			_, _ = io.WriteString(w, `<html><body><iframe id="inner"></iframe></body></html>`)
		case "/inner":
			_, _ = io.WriteString(w, `<html><body><iframe id="grandchild"></iframe></body></html>`)
		case "/grandchild":
			_, _ = io.WriteString(w, `<html><body><iframe id="great-grandchild"></iframe></body></html>`)
		case "/ancestor-first":
			close(firstStarted)
			<-r.Context().Done()
			close(firstCanceled)
		case "/ancestor-replacement":
			close(replacementStarted)
			select {
			case <-failReplacement:
			case <-r.Context().Done():
				return
			}
			if hijacker, ok := w.(http.Hijacker); ok {
				conn, _, err := hijacker.Hijack()
				if err == nil { _ = conn.Close() }
			}
		case "/great-grandchild-stable":
			_, _ = io.WriteString(w, "<html><body><p>great-grandchild stable baseline</p></body></html>")
		case "/great-grandchild-slow":
			close(greatGrandchildStarted)
			select {
			case <-greatGrandchildResponse:
			case <-r.Context().Done():
				return
			}
			_, _ = io.WriteString(w, "<html><body><p>great-grandchild navigation survived ancestor transport failure</p></body></html>")
			close(greatGrandchildRequestCompleted)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }
	if err := page.Navigate(context.Background(), server.URL+"/parent"); err != nil { t.Fatalf("navigate parent: %v", err) }
	outer := page.MainFrame().Children()[0]
	if err := outer.Navigate(context.Background(), server.URL+"/outer"); err != nil { t.Fatalf("navigate outer: %v", err) }
	inner := outer.Children()[0]
	if err := inner.Navigate(context.Background(), server.URL+"/inner"); err != nil { t.Fatalf("navigate inner: %v", err) }
	grandchild := inner.Children()[0]
	if err := grandchild.Navigate(context.Background(), server.URL+"/grandchild"); err != nil { t.Fatalf("navigate grandchild: %v", err) }
	greatGrandchildren := grandchild.Children()
	if len(greatGrandchildren) != 1 { t.Fatalf("great-grandchild count = %d, want one", len(greatGrandchildren)) }
	greatGrandchild := greatGrandchildren[0]
	if err := greatGrandchild.Navigate(context.Background(), server.URL+"/great-grandchild-stable"); err != nil {
		t.Fatalf("initial great-grandchild navigation: %v", err)
	}

	committedDocument, committedURL := greatGrandchild.Document(), greatGrandchild.URL()
	committedSession := greatGrandchild.parserSession
	if committedDocument == nil || committedSession == nil || committedSession.owner == nil || greatGrandchild.runtimeCancel == nil {
		t.Fatalf("great-grandchild baseline navigation did not install a committed Document and Runtime (detached=%t parentRetained=%t document=%t session=%t owner=%t runtimeCancel=%t)",
			greatGrandchild.IsDetached(), greatGrandchild.Parent() == grandchild, committedDocument != nil,
			committedSession != nil, committedSession != nil && committedSession.owner != nil, greatGrandchild.runtimeCancel != nil)
	}
	ownerDone := committedSession.owner.done

	firstResult := make(chan error, 1)
	go func() { firstResult <- outer.Navigate(context.Background(), server.URL+"/ancestor-first") }()
	select {
	case <-firstStarted:
	case <-time.After(2 * time.Second): t.Fatal("first replacement ancestor candidate request did not start")
	}
	replacementResult := make(chan error, 1)
	go func() { replacementResult <- outer.Navigate(context.Background(), server.URL+"/ancestor-replacement") }()
	select {
	case <-replacementStarted:
	case <-time.After(2 * time.Second): t.Fatal("replacement ancestor candidate request did not start")
	}
	select {
	case <-firstCanceled:
	case <-time.After(2 * time.Second): t.Fatal("superseded first candidate did not observe cancellation")
	}
	select {
	case err := <-firstResult:
		if err == nil { t.Fatal("superseded first candidate unexpectedly succeeded") }
	case <-time.After(2 * time.Second): t.Fatal("superseded first candidate did not return")
	}
	if currentSession := greatGrandchild.parserSession; greatGrandchild.IsDetached() ||
		greatGrandchild.Parent() != grandchild || greatGrandchild.Document() != committedDocument ||
		currentSession != committedSession || currentSession == nil || currentSession.owner == nil ||
		greatGrandchild.runtimeCancel == nil {
		t.Fatalf("superseded ancestor candidate changed the committed great-grandchild before replacement failure (detached=%t parentRetained=%t documentRetained=%t sessionRetained=%t ownerRetained=%t runtimeCancel=%t)",
			greatGrandchild.IsDetached(), greatGrandchild.Parent() == grandchild,
			greatGrandchild.Document() == committedDocument, currentSession == committedSession,
			currentSession != nil && currentSession.owner != nil, greatGrandchild.runtimeCancel != nil)
	}
	greatResult := make(chan error, 1)
	go func() { greatResult <- greatGrandchild.Navigate(context.Background(), server.URL+"/great-grandchild-slow") }()
	select {
	case <-greatGrandchildStarted:
	case <-time.After(2 * time.Second): t.Fatal("great-grandchild in-flight request did not start")
}
	close(failReplacement)
	select {
	case err := <-replacementResult:
		if err == nil { t.Fatal("replacement ancestor navigation unexpectedly succeeded after transport failure") }
	case <-time.After(2 * time.Second): t.Fatal("replacement ancestor navigation did not return after transport failure")
	}

	select {
	case <-greatGrandchildRequestCompleted:
		t.Fatal("great-grandchild response completed before it was released")
	default:
	}
	close(greatGrandchildResponse)
	select {
	case err := <-greatResult:
		if err != nil { t.Fatalf("great-grandchild navigation did not survive ancestor transport failure: %v", err) }
	case <-time.After(3 * time.Second): t.Fatal("great-grandchild navigation did not commit after ancestor transport failure")
	}
	select {
	case <-greatGrandchildRequestCompleted:
	case <-time.After(2 * time.Second): t.Fatal("great-grandchild request did not complete")
	}
	select {
	case <-ownerDone:
	case <-time.After(2 * time.Second): t.Fatal("great-grandchild navigation did not retire its previous Runtime owner")
	}
	newSession := greatGrandchild.parserSession
	if newSession == nil || newSession.owner == nil || greatGrandchild.runtimeCancel == nil {
		t.Fatal("great-grandchild navigation did not install a replacement Runtime")
	}
	select {
	case <-newSession.owner.done:
		t.Fatal("great-grandchild replacement Runtime was unexpectedly retired")
	default:
	}
	if greatGrandchild.IsDetached() || greatGrandchild.Parent() != grandchild {
		t.Fatal("failed ancestor replacement detached the great-grandchild Frame")
	}
	if greatGrandchild.Document() == committedDocument || greatGrandchild.URL() == committedURL {
		t.Fatal("great-grandchild navigation did not publish its new committed Document/URL")
	}
	if outer.URL() != server.URL+"/outer" {
		t.Fatalf("outer URL = %q, want previously committed URL", outer.URL())
	}
	if len(outer.Children()) != 1 || outer.Children()[0] != inner {
		t.Fatal("failed ancestor replacement changed the committed descendant Frame tree")
	}

}

func TestExternalScriptFailedSupersededAncestorReplacementPreservesGreatGrandchildNavigationDuringFetch(t *testing.T) {
	firstStarted := make(chan struct{})
	firstCanceled := make(chan struct{})
	replacementStarted := make(chan struct{})
	externalScriptRequested := make(chan struct{})
	releaseExternalScript := make(chan struct{})
	greatGrandchildResponse := make(chan struct{})
	greatGrandchildStarted := make(chan struct{})
	greatGrandchildRequestCompleted := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/parent":
			_, _ = io.WriteString(w, `<html><body><iframe id="outer"></iframe></body></html>`)
		case "/outer":
			_, _ = io.WriteString(w, `<html><body><iframe id="inner"></iframe></body></html>`)
		case "/inner":
			_, _ = io.WriteString(w, `<html><body><iframe id="grandchild"></iframe></body></html>`)
		case "/grandchild":
			_, _ = io.WriteString(w, `<html><body><iframe id="great-grandchild"></iframe></body></html>`)
		case "/ancestor-first":
			close(firstStarted)
			<-r.Context().Done()
			close(firstCanceled)
		case "/ancestor-replacement":
			close(replacementStarted)
			_, _ = io.WriteString(w, `<html><body><script src="/ancestor-failure.js"></script></body></html>`)
		case "/ancestor-failure.js":
			close(externalScriptRequested)
			select {
			case <-releaseExternalScript:
			case <-r.Context().Done():
				return
			}
			_, _ = io.WriteString(w, `throw new Error("superseded ancestor replacement script failure")`)
		case "/great-grandchild-stable":
			_, _ = io.WriteString(w, "<html><body><p>great-grandchild stable baseline</p></body></html>")
		case "/great-grandchild-slow":
			close(greatGrandchildStarted)
			select {
			case <-greatGrandchildResponse:
			case <-r.Context().Done():
				return
			}
			_, _ = io.WriteString(w, "<html><body><p>great-grandchild navigation survived ancestor script failure</p></body></html>")
			close(greatGrandchildRequestCompleted)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }
	if err := page.Navigate(context.Background(), server.URL+"/parent"); err != nil { t.Fatalf("navigate parent: %v", err) }
	outer := page.MainFrame().Children()[0]
	if err := outer.Navigate(context.Background(), server.URL+"/outer"); err != nil { t.Fatalf("navigate outer: %v", err) }
	inner := outer.Children()[0]
	if err := inner.Navigate(context.Background(), server.URL+"/inner"); err != nil { t.Fatalf("navigate inner: %v", err) }
	grandchild := inner.Children()[0]
	if err := grandchild.Navigate(context.Background(), server.URL+"/grandchild"); err != nil { t.Fatalf("navigate grandchild: %v", err) }
	greatGrandchildren := grandchild.Children()
	if len(greatGrandchildren) != 1 { t.Fatalf("great-grandchild count = %d, want one", len(greatGrandchildren)) }
	greatGrandchild := greatGrandchildren[0]
	if err := greatGrandchild.Navigate(context.Background(), server.URL+"/great-grandchild-stable"); err != nil {
		t.Fatalf("initial great-grandchild navigation: %v", err)
	}

	committedDocument, committedURL := greatGrandchild.Document(), greatGrandchild.URL()
	committedSession := greatGrandchild.parserSession
	if committedDocument == nil || committedSession == nil || committedSession.owner == nil || greatGrandchild.runtimeCancel == nil {
		t.Fatalf("great-grandchild baseline navigation did not install a committed Document and Runtime (detached=%t parentRetained=%t document=%t session=%t owner=%t runtimeCancel=%t)",
			greatGrandchild.IsDetached(), greatGrandchild.Parent() == grandchild, committedDocument != nil,
			committedSession != nil, committedSession != nil && committedSession.owner != nil, greatGrandchild.runtimeCancel != nil)
	}
	ownerDone := committedSession.owner.done

	firstResult := make(chan error, 1)
	go func() { firstResult <- outer.Navigate(context.Background(), server.URL+"/ancestor-first") }()
	select {
	case <-firstStarted:
	case <-time.After(2 * time.Second): t.Fatal("first replacement ancestor candidate request did not start")
	}
	replacementResult := make(chan error, 1)
	go func() { replacementResult <- outer.Navigate(context.Background(), server.URL+"/ancestor-replacement") }()
	select {
	case <-replacementStarted:
	case <-time.After(2 * time.Second): t.Fatal("replacement ancestor candidate request did not start")
	}
	select {
	case <-externalScriptRequested:
	case <-time.After(2 * time.Second): t.Fatal("replacement parser-blocking script was not requested")
	}
	select {
	case <-firstCanceled:
	case <-time.After(2 * time.Second): t.Fatal("superseded first candidate did not observe cancellation")
	}
	select {
	case err := <-firstResult:
		if err == nil { t.Fatal("superseded first candidate unexpectedly succeeded") }
	case <-time.After(2 * time.Second): t.Fatal("superseded first candidate did not return")
	}
	if currentSession := greatGrandchild.parserSession; greatGrandchild.IsDetached() ||
		greatGrandchild.Parent() != grandchild || greatGrandchild.Document() != committedDocument ||
		currentSession != committedSession || currentSession == nil || currentSession.owner == nil ||
		greatGrandchild.runtimeCancel == nil {
		t.Fatalf("superseded ancestor candidate changed the committed great-grandchild before replacement failure (detached=%t parentRetained=%t documentRetained=%t sessionRetained=%t ownerRetained=%t runtimeCancel=%t)",
			greatGrandchild.IsDetached(), greatGrandchild.Parent() == grandchild,
			greatGrandchild.Document() == committedDocument, currentSession == committedSession,
			currentSession != nil && currentSession.owner != nil, greatGrandchild.runtimeCancel != nil)
	}
	greatResult := make(chan error, 1)
	go func() { greatResult <- greatGrandchild.Navigate(context.Background(), server.URL+"/great-grandchild-slow") }()
	select {
	case <-greatGrandchildStarted:
	case <-time.After(2 * time.Second): t.Fatal("great-grandchild in-flight request did not start")
}
	close(releaseExternalScript)
	select {
	case err := <-replacementResult:
		if err == nil || !strings.Contains(err.Error(), "superseded ancestor replacement script failure") { t.Fatalf("replacement ancestor navigation error = %v, want external script failure", err) }
	case <-time.After(2 * time.Second): t.Fatal("replacement ancestor navigation did not return after external script failure")
	}

	select {
	case <-greatGrandchildRequestCompleted:
		t.Fatal("great-grandchild response completed before it was released")
	default:
	}
	close(greatGrandchildResponse)
	select {
	case err := <-greatResult:
		if err != nil { t.Fatalf("great-grandchild navigation did not survive ancestor script failure: %v", err) }
	case <-time.After(3 * time.Second): t.Fatal("great-grandchild navigation did not commit after ancestor script failure")
	}
	select {
	case <-greatGrandchildRequestCompleted:
	case <-time.After(2 * time.Second): t.Fatal("great-grandchild request did not complete")
	}
	select {
	case <-ownerDone:
	case <-time.After(2 * time.Second): t.Fatal("great-grandchild navigation did not retire its previous Runtime owner")
	}
	newSession := greatGrandchild.parserSession
	if newSession == nil || newSession.owner == nil || greatGrandchild.runtimeCancel == nil {
		t.Fatal("great-grandchild navigation did not install a replacement Runtime")
	}
	select {
	case <-newSession.owner.done:
		t.Fatal("great-grandchild replacement Runtime was unexpectedly retired")
	default:
	}
	if greatGrandchild.IsDetached() || greatGrandchild.Parent() != grandchild {
		t.Fatal("script-failed ancestor replacement detached the great-grandchild Frame")
	}
	if greatGrandchild.Document() == committedDocument || greatGrandchild.URL() == committedURL {
		t.Fatal("great-grandchild navigation did not publish its new committed Document/URL")
	}
	if outer.URL() != server.URL+"/outer" {
		t.Fatalf("outer URL = %q, want previously committed URL", outer.URL())
	}
	if len(outer.Children()) != 1 || outer.Children()[0] != inner {
		t.Fatal("failed ancestor replacement changed the committed descendant Frame tree")
	}

}

func TestExternalScriptTransportFailedSupersededAncestorReplacementPreservesGreatGrandchildNavigationDuringFetch(t *testing.T) {
	firstStarted := make(chan struct{})
	firstCanceled := make(chan struct{})
	replacementStarted := make(chan struct{})
	externalScriptRequested := make(chan struct{})
	releaseExternalScript := make(chan struct{})
	greatGrandchildResponse := make(chan struct{})
	greatGrandchildStarted := make(chan struct{})
	greatGrandchildRequestCompleted := make(chan struct{})
	var firstStartedOnce, firstCanceledOnce, replacementStartedOnce sync.Once
	var externalScriptRequestedOnce, greatGrandchildStartedOnce, greatGrandchildRequestCompletedOnce sync.Once
	signal := func(once *sync.Once, ch chan struct{}) { once.Do(func() { close(ch) }) }
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/parent":
			_, _ = io.WriteString(w, `<html><body><iframe id="outer"></iframe></body></html>`)
		case "/outer":
			_, _ = io.WriteString(w, `<html><body><iframe id="inner"></iframe></body></html>`)
		case "/inner":
			_, _ = io.WriteString(w, `<html><body><iframe id="grandchild"></iframe></body></html>`)
		case "/grandchild":
			_, _ = io.WriteString(w, `<html><body><iframe id="great-grandchild"></iframe></body></html>`)
		case "/ancestor-first":
			signal(&firstStartedOnce, firstStarted)
			<-r.Context().Done()
			signal(&firstCanceledOnce, firstCanceled)
		case "/ancestor-replacement":
			signal(&replacementStartedOnce, replacementStarted)
			_, _ = io.WriteString(w, `<html><body><script src="/ancestor-failure.js"></script></body></html>`)
		case "/ancestor-failure.js":
			signal(&externalScriptRequestedOnce, externalScriptRequested)
			select {
			case <-releaseExternalScript:
			case <-r.Context().Done():
				return
			}
			if hijacker, ok := w.(http.Hijacker); ok {
				conn, _, err := hijacker.Hijack()
				if err == nil {
					// Reset the TCP connection without sending response headers.
					// A zero-linger close produces a connection-reset transport
					// error rather than a valid but truncated response that an
					// intermediate fetch layer might treat as a partial resource.
					if tcp, ok := conn.(*net.TCPConn); ok {
						_ = tcp.SetLinger(0)
					}
					_ = conn.Close()
				}
			}
		case "/great-grandchild-stable":
			_, _ = io.WriteString(w, "<html><body><p>great-grandchild stable baseline</p></body></html>")
		case "/great-grandchild-slow":
			signal(&greatGrandchildStartedOnce, greatGrandchildStarted)
			select {
			case <-greatGrandchildResponse:
			case <-r.Context().Done():
				return
			}
			_, _ = io.WriteString(w, "<html><body><p>great-grandchild navigation survived external script transport failure</p></body></html>")
			signal(&greatGrandchildRequestCompletedOnce, greatGrandchildRequestCompleted)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }
	if err := page.Navigate(context.Background(), server.URL+"/parent"); err != nil { t.Fatalf("navigate parent: %v", err) }
	outer := page.MainFrame().Children()[0]
	if err := outer.Navigate(context.Background(), server.URL+"/outer"); err != nil { t.Fatalf("navigate outer: %v", err) }
	inner := outer.Children()[0]
	if err := inner.Navigate(context.Background(), server.URL+"/inner"); err != nil { t.Fatalf("navigate inner: %v", err) }
	grandchild := inner.Children()[0]
	if err := grandchild.Navigate(context.Background(), server.URL+"/grandchild"); err != nil { t.Fatalf("navigate grandchild: %v", err) }
	greatGrandchildren := grandchild.Children()
	if len(greatGrandchildren) != 1 { t.Fatalf("great-grandchild count = %d, want one", len(greatGrandchildren)) }
	greatGrandchild := greatGrandchildren[0]
	if err := greatGrandchild.Navigate(context.Background(), server.URL+"/great-grandchild-stable"); err != nil {
		t.Fatalf("initial great-grandchild navigation: %v", err)
	}

	committedDocument, committedURL := greatGrandchild.Document(), greatGrandchild.URL()
	committedSession := greatGrandchild.parserSession
	if committedDocument == nil || committedSession == nil || committedSession.owner == nil || greatGrandchild.runtimeCancel == nil {
		t.Fatalf("great-grandchild baseline navigation did not install a committed Document and Runtime (detached=%t parentRetained=%t document=%t session=%t owner=%t runtimeCancel=%t)",
			greatGrandchild.IsDetached(), greatGrandchild.Parent() == grandchild, committedDocument != nil,
			committedSession != nil, committedSession != nil && committedSession.owner != nil, greatGrandchild.runtimeCancel != nil)
	}
	ownerDone := committedSession.owner.done

	firstResult := make(chan error, 1)
	go func() { firstResult <- outer.Navigate(context.Background(), server.URL+"/ancestor-first") }()
	select {
	case <-firstStarted:
	case <-time.After(2 * time.Second): t.Fatal("first replacement ancestor candidate request did not start")
	}
	replacementResult := make(chan error, 1)
	go func() { replacementResult <- outer.Navigate(context.Background(), server.URL+"/ancestor-replacement") }()
	select {
	case <-replacementStarted:
	case <-time.After(2 * time.Second): t.Fatal("replacement ancestor candidate request did not start")
	}
	select {
	case <-externalScriptRequested:
	case <-time.After(2 * time.Second): t.Fatal("replacement parser-blocking script was not requested")
	}
	select {
	case <-firstCanceled:
	case <-time.After(2 * time.Second): t.Fatal("superseded first candidate did not observe cancellation")
	}
	select {
	case err := <-firstResult:
		if err == nil { t.Fatal("superseded first candidate unexpectedly succeeded") }
	case <-time.After(2 * time.Second): t.Fatal("superseded first candidate did not return")
	}
	if currentSession := greatGrandchild.parserSession; greatGrandchild.IsDetached() ||
		greatGrandchild.Parent() != grandchild || greatGrandchild.Document() != committedDocument ||
		currentSession != committedSession || currentSession == nil || currentSession.owner == nil ||
		greatGrandchild.runtimeCancel == nil {
		t.Fatalf("superseded ancestor candidate changed the committed great-grandchild before replacement failure (detached=%t parentRetained=%t documentRetained=%t sessionRetained=%t ownerRetained=%t runtimeCancel=%t)",
			greatGrandchild.IsDetached(), greatGrandchild.Parent() == grandchild,
			greatGrandchild.Document() == committedDocument, currentSession == committedSession,
			currentSession != nil && currentSession.owner != nil, greatGrandchild.runtimeCancel != nil)
	}
	greatResult := make(chan error, 1)
	go func() { greatResult <- greatGrandchild.Navigate(context.Background(), server.URL+"/great-grandchild-slow") }()
	select {
	case <-greatGrandchildStarted:
	case <-time.After(2 * time.Second): t.Fatal("great-grandchild in-flight request did not start")
}
	close(releaseExternalScript)
	select {
	case err := <-replacementResult:
		if err == nil { t.Fatal("replacement ancestor navigation unexpectedly succeeded after external script transport failure") }
	case <-time.After(2 * time.Second): t.Fatal("replacement ancestor navigation did not return after external script transport failure")
	}

	select {
	case <-greatGrandchildRequestCompleted:
		t.Fatal("great-grandchild response completed before it was released")
	default:
	}
	close(greatGrandchildResponse)
	select {
	case err := <-greatResult:
		if err != nil { t.Fatalf("great-grandchild navigation did not survive ancestor external script transport failure: %v", err) }
	case <-time.After(3 * time.Second): t.Fatal("great-grandchild navigation did not commit after ancestor external script transport failure")
	}
	select {
	case <-greatGrandchildRequestCompleted:
	case <-time.After(2 * time.Second): t.Fatal("great-grandchild request did not complete")
	}
	select {
	case <-ownerDone:
	case <-time.After(2 * time.Second): t.Fatal("great-grandchild navigation did not retire its previous Runtime owner")
	}
	newSession := greatGrandchild.parserSession
	if newSession == nil || newSession.owner == nil || greatGrandchild.runtimeCancel == nil {
		t.Fatal("great-grandchild navigation did not install a replacement Runtime")
	}
	select {
	case <-newSession.owner.done:
		t.Fatal("great-grandchild replacement Runtime was unexpectedly retired")
	default:
	}
	if greatGrandchild.IsDetached() || greatGrandchild.Parent() != grandchild {
		t.Fatal("script-failed ancestor replacement detached the great-grandchild Frame")
	}
	if greatGrandchild.Document() == committedDocument || greatGrandchild.URL() == committedURL {
		t.Fatal("great-grandchild navigation did not publish its new committed Document/URL")
	}
	if outer.URL() != server.URL+"/outer" {
		t.Fatalf("outer URL = %q, want previously committed URL", outer.URL())
	}
	if len(outer.Children()) != 1 || outer.Children()[0] != inner {
		t.Fatal("failed ancestor replacement changed the committed descendant Frame tree")
	}

}


func TestAncestorExternalScriptFailurePreservesCommittedGreatGrandchildRuntime(t *testing.T) {
	ancestorStarted := make(chan struct{})
	externalScriptRequested := make(chan struct{})
	releaseExternalScript := make(chan struct{})
	greatGrandchildStarted := make(chan struct{})
	releaseGreatGrandchild := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/parent":
			_, _ = io.WriteString(w, `<html><body><iframe id="outer"></iframe></body></html>`)
		case "/outer":
			_, _ = io.WriteString(w, `<html><body><iframe id="inner"></iframe></body></html>`)
		case "/inner":
			_, _ = io.WriteString(w, `<html><body><iframe id="grandchild"></iframe></body></html>`)
		case "/grandchild":
			_, _ = io.WriteString(w, `<html><body><iframe id="great-grandchild"></iframe></body></html>`)
		case "/ancestor-external-script-failure":
			close(ancestorStarted)
			_, _ = io.WriteString(w, `<html><body><script src="/ancestor-failure.js"></script></body></html>`)
		case "/ancestor-failure.js":
			close(externalScriptRequested)
			select {
			case <-releaseExternalScript:
			case <-r.Context().Done():
				return
			}
			_, _ = io.WriteString(w, `throw new Error("great-grandchild ancestor external script failure")`)
		case "/great-grandchild-candidate":
			close(greatGrandchildStarted)
			select {
			case <-releaseGreatGrandchild:
			case <-r.Context().Done():
				return
			}
			_, _ = io.WriteString(w, "<html><body><p>great-grandchild remains committed</p></body></html>")
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	browser, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil {
		t.Fatal(err)
	}
	if err := page.Navigate(context.Background(), server.URL+"/parent"); err != nil {
		t.Fatalf("navigate parent: %v", err)
	}
	outer := page.MainFrame().Children()[0]
	if err := outer.Navigate(context.Background(), server.URL+"/outer"); err != nil {
		t.Fatalf("initial outer navigation: %v", err)
	}
	inner := outer.Children()[0]
	if err := inner.Navigate(context.Background(), server.URL+"/inner"); err != nil {
		t.Fatalf("initial inner navigation: %v", err)
	}
	grandchildren := inner.Children()
	if len(grandchildren) != 1 {
		t.Fatalf("inner child count = %d, want one grandchild Frame", len(grandchildren))
	}
	grandchild := grandchildren[0]
	if err := grandchild.Navigate(context.Background(), server.URL+"/grandchild"); err != nil {
		t.Fatalf("initial grandchild navigation: %v", err)
	}
	greatGrandchildren := grandchild.Children()
	if len(greatGrandchildren) != 1 { t.Fatalf("great-grandchild count = %d, want one", len(greatGrandchildren)) }
	greatGrandchild := greatGrandchildren[0]
	outerDocument, outerURL := outer.Document(), outer.URL()
	innerDocument, innerURL := inner.Document(), inner.URL()

	ancestorResult := make(chan error, 1)
	go func() {
		ancestorResult <- outer.Navigate(context.Background(), server.URL+"/ancestor-external-script-failure")
	}()
	select {
	case <-ancestorStarted:
	case <-time.After(2 * time.Second):
		t.Fatal("ancestor candidate request did not start")
	}
	select {
	case <-externalScriptRequested:
	case <-time.After(2 * time.Second):
		t.Fatal("ancestor external parser-blocking script was not requested")
	}

	greatGrandchildResult := make(chan error, 1)
	go func() {
		greatGrandchildResult <- greatGrandchild.Navigate(context.Background(), server.URL+"/great-grandchild-candidate")
	}()
	select {
	case <-greatGrandchildStarted:
	case <-time.After(2 * time.Second):
		t.Fatal("great-grandchild candidate request did not start")
	}
	close(releaseGreatGrandchild)
	select {
	case err := <-greatGrandchildResult:
		if err != nil {
			t.Fatalf("great-grandchild navigation failed: %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("great-grandchild navigation did not commit")
	}
	committedDocument, committedURL := greatGrandchild.Document(), greatGrandchild.URL()
	session := greatGrandchild.parserSession
	if committedDocument == nil || session == nil || session.owner == nil || greatGrandchild.runtimeCancel == nil {
		t.Fatal("great-grandchild did not retain a committed Document and Runtime")
	}
	ownerDone := session.owner.done
	close(releaseExternalScript)

	select {
	case err := <-ancestorResult:
		if err == nil || !strings.Contains(err.Error(), "great-grandchild ancestor external script failure") {
			t.Fatalf("ancestor navigation error = %v, want external script execution failure", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("ancestor external script failure did not return")
	}
	select {
	case <-ownerDone:
		t.Fatal("failed ancestor external-script candidate retired the great-grandchild Runtime")
	default:
	}
	if outer.IsDetached() || inner.IsDetached() || grandchild.IsDetached() || greatGrandchild.IsDetached() {
		t.Fatal("failed ancestor external-script candidate detached a nested Frame")
	}
	if outer.Document() != outerDocument || outer.URL() != outerURL ||
		inner.Document() != innerDocument || inner.URL() != innerURL {
		t.Fatal("failed ancestor external-script candidate changed an ancestor snapshot")
	}
	if grandchild.Parent() != inner || greatGrandchild.Parent() != grandchild || inner.Parent() != outer {
		t.Fatal("failed ancestor external-script candidate changed nested Frame parent links")
	}
	if greatGrandchild.Document() != committedDocument || greatGrandchild.URL() != committedURL {
		t.Fatal("failed ancestor external-script candidate changed great-grandchild's committed snapshot")
	}
	if greatGrandchild.parserSession != session || greatGrandchild.runtimeCancel == nil {
		t.Fatal("failed ancestor external-script candidate changed great-grandchild Runtime ownership")
	}
	if outer.URL() != server.URL+"/outer" {
		t.Fatalf("outer URL after external script failure = %q, want previous committed URL", outer.URL())
	}
}

