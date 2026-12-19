package goheadless

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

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
	if got := page.URL(); got != server.URL {
		t.Fatalf("URL() = %q, want %q", got, server.URL)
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
		if request.Method != http.MethodGet || request.URL.String() != server.URL {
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
