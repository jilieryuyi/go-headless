package goheadless

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/elliptic"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/asn1"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io"
	"math"
	"math/big"
	"mime/multipart"
	"net"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/textproto"
	"net/url"
	"reflect"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	headlessjs "github.com/jilieryuyi/go-headless/js"
	xhtml "github.com/jilieryuyi/go-headless/internal/html5"
)

func TestNavigationProgressTransitions(t *testing.T) {
	var progress navigationProgress
	for _, phase := range []NavigationPhase{
		NavigationPhaseFetchingDocument,
		NavigationPhaseParsingDocument,
		NavigationPhaseDiscoveringResources,
		NavigationPhaseLoadingResources,
		NavigationPhaseComputingStyles,
		NavigationPhasePreparingScripts,
		NavigationPhaseReadyToCommit,
		NavigationPhaseCommitted,
	} {
		if err := progress.advance(phase); err != nil { t.Fatalf("advance to %s: %v", phase, err) }
	}
	if got := progress.current(); got != NavigationPhaseCommitted { t.Fatalf("phase = %s, want committed", got) }
	if err := progress.advance(NavigationPhaseFailed); err == nil { t.Fatal("terminal navigation accepted another transition") }
}

func TestDiscoverResourcesSelectsOnlyFirstUsableMediaSource(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<!doctype html><html><body>
<audio id="explicit" src="/explicit.mp3">
  <source src="/ignored-explicit.mp3">
</audio>
<video id="fallback">
  <source src="data:video/mp4;base64,AAAA">
  <source src="javascript:alert(1)">
  <source src="https://example.test/media/first.webm" type="video/x-unsupported">
  <source src="/second.mp4" type="video/mp4">
  <div><source src="/nested.mp4"></div>
</video>
<audio id="no-usable-source">
  <source src="">
  <source src="mailto:media@example.test">
</audio>
</body></html>`))
	if err != nil {
		t.Fatalf("parse document: %v", err)
	}
	base, err := url.Parse("https://example.test/media/index.html")
	if err != nil {
		t.Fatalf("parse base URL: %v", err)
	}

	got := doc.DiscoverResources(base)
	if len(got.Resources) != 2 {
		t.Fatalf("resource count = %d, want 2: %#v", len(got.Resources), got.Resources)
	}
	want := []struct {
		url       string
		initiator string
		order     int
	}{
		{url: "https://example.test/explicit.mp3", initiator: "audio", order: 0},
		{url: "https://example.test/media/first.webm", initiator: "source", order: 1},
	}
	for i, resource := range got.Resources {
		if resource.URL.String() != want[i].url {
			t.Errorf("resource[%d] URL = %q, want %q", i, resource.URL, want[i].url)
		}
		if resource.Kind != ResourceKindMedia {
			t.Errorf("resource[%d] kind = %q, want media", i, resource.Kind)
		}
		if resource.Initiator != want[i].initiator {
			t.Errorf("resource[%d] initiator = %q, want %q", i, resource.Initiator, want[i].initiator)
		}
		if resource.Order != want[i].order {
			t.Errorf("resource[%d] order = %d, want %d", i, resource.Order, want[i].order)
		}
	}
}

func TestNavigationProgressRejectsBackwardAndRepeatedPhases(t *testing.T) {
	var progress navigationProgress
	if err := progress.advance(NavigationPhaseParsingDocument); err != nil { t.Fatalf("forward phase skip should remain possible for staged implementations: %v", err) }
	if err := progress.advance(NavigationPhaseFetchingDocument); err == nil { t.Fatal("accepted backward phase") }
	if err := progress.advance(NavigationPhaseParsingDocument); err == nil { t.Fatal("accepted repeated phase") }
	if err := progress.advance(NavigationPhaseFailed); err != nil { t.Fatal(err) }
	if err := progress.advance(NavigationPhaseParsingDocument); err == nil { t.Fatal("accepted transition after failure") }
}

func TestDiscoverResourcesPreservesDocumentOrderAndScheduling(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<!doctype html><html><head>
<link rel="preload" href="/ignored.css">
<link media="screen" rel="stylesheet" href="css/site.css">
<script>window.inline = true;</script>
<script async src="/async.js"></script>
<script defer src="/defer.js"></script>
<script type="module" src="/module.js"></script>
<script type="application/json">{"data":true}</script>
</head><body><img src="/images/a.png"><img src="//cdn.example/b.png"></body></html>`))
	if err != nil { t.Fatal(err) }
	base, _ := url.Parse("https://example.test/path/index.html")
	got := doc.DiscoverResources(base)
	if len(got.Resources) != 6 { t.Fatalf("resource count = %d, want 6: %#v", len(got.Resources), got.Resources) }
	wantURLs := []string{
		"https://example.test/path/css/site.css",
		"https://example.test/async.js",
		"https://example.test/defer.js",
		"https://example.test/module.js",
		"https://example.test/images/a.png",
		"https://cdn.example/b.png",
	}
	gotURLs := make([]string, len(got.Resources))
	for i, resource := range got.Resources { gotURLs[i] = resource.URL.String() }
	if !reflect.DeepEqual(gotURLs, wantURLs) { t.Fatalf("resource URLs = %#v, want %#v", gotURLs, wantURLs) }
	if len(got.Scripts) != 5 { t.Fatalf("script count = %d, want 5", len(got.Scripts)) }
	if got.Scripts[0].InlineSource != "window.inline = true;" || got.Scripts[0].External { t.Fatalf("inline script = %#v", got.Scripts[0]) }
	if got.Scripts[1].Scheduling != ScriptSchedulingAsync || got.Scripts[2].Scheduling != ScriptSchedulingDefer {
		t.Fatalf("async/defer scheduling not preserved: %#v", got.Scripts)
	}
	if got.Scripts[3].Kind != ScriptKindModule || got.Scripts[4].Kind != ScriptKindUnsupported {
		t.Fatalf("module/unsupported script classification = %#v", got.Scripts)
	}
	if got.Scripts[0].Order >= got.Scripts[1].Order || got.Scripts[1].Order >= got.Scripts[2].Order {
		t.Fatalf("script discovery order is not monotonic: %#v", got.Scripts)
	}
}

func TestDiscoverResourcesOrdersVideoPosterBeforeSelectedMediaSource(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<!doctype html><html><body>
<img src="/before.png">
<video poster="/poster.jpg">
  <source src="javascript:alert(1)">
  <source src="/selected.webm" type="video/webm">
  <source src="/later.mp4" type="video/mp4">
</video>
<img src="/after.png">
</body></html>`))
	if err != nil {
		t.Fatalf("parse document: %v", err)
	}
	base, err := url.Parse("https://example.test/watch/index.html")
	if err != nil {
		t.Fatalf("parse base URL: %v", err)
	}

	got := doc.DiscoverResources(base)
	want := []struct {
		url       string
		kind      ResourceKind
		initiator string
	}{
		{"https://example.test/before.png", ResourceKindImage, "img"},
		{"https://example.test/poster.jpg", ResourceKindImage, "video-poster"},
		{"https://example.test/selected.webm", ResourceKindMedia, "source"},
		{"https://example.test/after.png", ResourceKindImage, "img"},
	}
	if len(got.Resources) != len(want) {
		t.Fatalf("resource count = %d, want %d: %#v", len(got.Resources), len(want), got.Resources)
	}
	for i, expected := range want {
		resource := got.Resources[i]
		if resource.URL.String() != expected.url || resource.Kind != expected.kind ||
			resource.Initiator != expected.initiator || resource.Order != i {
			t.Errorf("resource[%d] = (%q, %s, %q, %d), want (%q, %s, %q, %d)",
				i, resource.URL, resource.Kind, resource.Initiator, resource.Order,
				expected.url, expected.kind, expected.initiator, i)
		}
	}
}

func TestResourceKindTextTrackIsDistinctAndStable(t *testing.T) {
	if ResourceKindMedia != 6 {
		t.Errorf("ResourceKindMedia = %d, want stable value 6", ResourceKindMedia)
	}
	if ResourceKindTextTrack != 7 {
		t.Errorf("ResourceKindTextTrack = %d, want appended value 7", ResourceKindTextTrack)
	}
	if got := ResourceKindTextTrack.String(); got != "text-track" {
		t.Errorf("ResourceKindTextTrack.String() = %q, want text-track", got)
	}
}

func TestDiscoverResourcesIncludesAudioVideoAndOwnedTracks(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<!doctype html><html><body>
<audio src="/audio.ogg"><track src="/captions.vtt"></audio>
<video src="/movie.mp4"><track src="/subtitles.vtt"></video>
<track src="/orphan.vtt">
<template><audio src="/inert.ogg"><track src="/inert.vtt"></audio></template>
</body></html>`))
	if err != nil {
		t.Fatal(err)
	}
	base, err := url.Parse("https://example.test/watch/index.html")
	if err != nil {
		t.Fatal(err)
	}
	discovery := doc.DiscoverResources(base)
	want := []struct {
		url       string
		initiator string
	}{
		{"https://example.test/audio.ogg", "audio"},
		{"https://example.test/captions.vtt", "track"},
		{"https://example.test/movie.mp4", "video"},
		{"https://example.test/subtitles.vtt", "track"},
	}
	if len(discovery.Resources) != len(want) {
		t.Fatalf("resource count = %d, want %d: %#v", len(discovery.Resources), len(want), discovery.Resources)
	}
	for i, expected := range want {
		got := discovery.Resources[i]
		wantKind := ResourceKindMedia
		if expected.initiator == "track" {
			wantKind = ResourceKindTextTrack
		}
		if got.Kind != wantKind {
			t.Errorf("resource %d kind = %s, want %s", i, got.Kind, wantKind)
		}
		if got.URL.String() != expected.url || got.Initiator != expected.initiator || got.Order != i {
			t.Errorf("resource %d = (%q, %q, %d), want (%q, %q, %d)", i, got.URL, got.Initiator, got.Order, expected.url, expected.initiator, i)
		}
	}
}

func TestDiscoverResourcesIgnoresSVGMediaLikeElements(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<!doctype html><html><body>
<svg xmlns="http://www.w3.org/2000/svg">
  <audio src="/svg-audio.ogg"><track src="/svg-track.vtt"></track></audio>
  <video poster="/svg-poster.jpg" src="/svg-video.mp4"></video>
</svg>
<audio src="/html-audio.ogg"><track src="/html-track.vtt"></track></audio>
</body></html>`))
	if err != nil {
		t.Fatal(err)
	}
	base, err := url.Parse("https://example.test/watch/index.html")
	if err != nil {
		t.Fatal(err)
	}
	discovery := doc.DiscoverResources(base)
	want := []string{
		"https://example.test/html-audio.ogg",
		"https://example.test/html-track.vtt",
	}
	if len(discovery.Resources) != len(want) {
		t.Fatalf("resource count = %d, want %d: %#v", len(discovery.Resources), len(want), discovery.Resources)
	}
	for i, expected := range want {
		got := discovery.Resources[i]
		wantKind := ResourceKindMedia
		if strings.HasSuffix(expected, "track.vtt") {
			wantKind = ResourceKindTextTrack
		}
		if got.URL.String() != expected || got.Kind != wantKind {
			t.Errorf("resource %d = (%q, %s), want (%q, %s)", i, got.URL, got.Kind, expected, wantKind)
		}
	}
}

func TestDiscoverResourcesIncludesVideoPosterAsImage(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<!doctype html><html><body>
<video poster="../images/poster.jpg" src="../media/movie.mp4"></video>
<video poster="javascript:alert(1)" src="data:video/mp4,invalid"></video>
<audio poster="/images/not-a-poster.jpg" src="/media/audio.ogg"></audio>
</body></html>`))
	if err != nil {
		t.Fatal(err)
	}
	base, err := url.Parse("https://example.test/watch/index.html")
	if err != nil {
		t.Fatal(err)
	}
	discovery := doc.DiscoverResources(base)
	want := []struct {
		url string
		kind ResourceKind
		initiator string
	}{
		{"https://example.test/images/poster.jpg", ResourceKindImage, "video-poster"},
		{"https://example.test/media/movie.mp4", ResourceKindMedia, "video"},
		{"https://example.test/media/audio.ogg", ResourceKindMedia, "audio"},
	}
	if len(discovery.Resources) != len(want) {
		t.Fatalf("resource count = %d, want %d: %#v", len(discovery.Resources), len(want), discovery.Resources)
	}
	for i, expected := range want {
		got := discovery.Resources[i]
		if got.URL.String() != expected.url || got.Kind != expected.kind || got.Initiator != expected.initiator || got.Order != i {
			t.Errorf("resource %d = (%q, %s, %q, %d), want (%q, %s, %q, %d)",
				i, got.URL, got.Kind, got.Initiator, got.Order,
				expected.url, expected.kind, expected.initiator, i)
		}
	}
}

func TestDiscoverResourcesSelectsSingleDirectMediaSourceCandidate(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<!doctype html><html><body>
<audio>
  <source src="javascript:alert(1)" type="audio/invalid">
  <source src="/media/first.ogg" type="audio/ogg">
  <source src="/media/second.mp3" type="audio/mpeg">
</audio>
<video src="/media/explicit.mp4">
  <source src="/media/ignored.mp4">
</video>
<video>
  <div><source src="/media/nested.mp4"></div>
  <source src="/media/first.webm">
  <source src="/media/second.webm">
</video>
<video src="data:video/mp4,invalid">
  <source src="/media/suppressed.mp4">
</video>
<source src="/media/orphan.mp4">
<svg xmlns="http://www.w3.org/2000/svg">
  <video><source src="/media/svg.mp4"></source></video>
</svg>
<template><video><source src="/media/inert.mp4"></source></video></template>
</body></html>`))
	if err != nil {
		t.Fatal(err)
	}
	base, err := url.Parse("https://example.test/watch/index.html")
	if err != nil {
		t.Fatal(err)
	}
	discovery := doc.DiscoverResources(base)
	want := []struct {
		url string
		initiator string
	}{
		{"https://example.test/media/first.ogg", "source"},
		{"https://example.test/media/explicit.mp4", "video"},
		{"https://example.test/media/first.webm", "source"},
	}
	if len(discovery.Resources) != len(want) {
		t.Fatalf("resource count = %d, want %d: %#v", len(discovery.Resources), len(want), discovery.Resources)
	}
	for i, expected := range want {
		got := discovery.Resources[i]
		if got.URL.String() != expected.url || got.Kind != ResourceKindMedia ||
			got.Initiator != expected.initiator || got.Order != i {
			t.Errorf("resource %d = (%q, %s, %q, %d), want (%q, media, %q, %d)",
				i, got.URL, got.Kind, got.Initiator, got.Order,
				expected.url, expected.initiator, i)
		}
	}
}

type cancelOnEOFReadCloser struct {
	io.ReadCloser
	cancel context.CancelFunc
	closed bool
}

var _ io.ReadCloser = (*cancelOnEOFReadCloser)(nil)

func (r *cancelOnEOFReadCloser) Read(p []byte) (int, error) {
	n, err := r.ReadCloser.Read(p)
	if err == io.EOF {
		r.cancel()
	}
	return n, err
}

func (r *cancelOnEOFReadCloser) Close() error {
	r.closed = true
	return r.ReadCloser.Close()
}


type resourceRoundTripperFunc func(*http.Request) (*http.Response, error)

func (f resourceRoundTripperFunc) RoundTrip(request *http.Request) (*http.Response, error) {
	return f(request)
}

func TestCloneRequestSnapshotPreservesAndIsolatesMutableMetadata(t *testing.T) {
	requestURL, err := url.Parse("https://example.test/path?source=original")
	if err != nil { t.Fatal(err) }
	request := &http.Request{
		Method: http.MethodPost,
		URL: requestURL,
		Host: "virtual.example",
		Proto: "HTTP/2.0",
		ProtoMajor: 2,
		ProtoMinor: 0,
		Header: http.Header{"X-Request": {"original"}},
		Trailer: http.Header{"X-Trailer": {"original"}},
		TransferEncoding: []string{"chunked"},
		Form: url.Values{"form": {"original"}},
		PostForm: url.Values{"post": {"original"}},
		MultipartForm: &multipart.Form{
			Value: map[string][]string{"field": {"original"}},
			File: map[string][]*multipart.FileHeader{
				"upload": {{
					Filename: "original.txt",
					Header: textproto.MIMEHeader{"X-File": {"original"}},
				}},
			},
		},
	}
	got := cloneRequestSnapshot(request)
	if got == nil { t.Fatal("snapshot is nil") }
	if got.Method != request.Method || got.Host != request.Host || got.Proto != request.Proto || got.ProtoMajor != 2 || got.ProtoMinor != 0 {
		t.Fatalf("request scalar metadata was not preserved: %#v", got)
	}
	if got.URL == request.URL || got.URL.String() != request.URL.String() {
		t.Fatalf("URL snapshot = %p %v, want independent copy of %v", got.URL, got.URL, request.URL)
	}
	if !reflect.DeepEqual(got.TransferEncoding, request.TransferEncoding) {
		t.Fatalf("transfer encoding = %#v, want %#v", got.TransferEncoding, request.TransferEncoding)
	}
	got.Header.Set("X-Request", "changed")
	got.Trailer.Set("X-Trailer", "changed")
	got.TransferEncoding[0] = "identity"
	got.Form.Set("form", "changed")
	got.PostForm.Set("post", "changed")
	got.MultipartForm.Value["field"][0] = "changed"
	got.MultipartForm.File["upload"][0].Header.Set("X-File", "changed")
	got.MultipartForm.File["upload"][0].Filename = "changed.txt"
	if request.Header.Get("X-Request") != "original" || request.Trailer.Get("X-Trailer") != "original" {
		t.Fatal("snapshot header/trailer mutation changed source request")
	}
	if request.TransferEncoding[0] != "chunked" || request.Form.Get("form") != "original" || request.PostForm.Get("post") != "original" {
		t.Fatal("snapshot transfer encoding or form mutation changed source request")
	}
	file := request.MultipartForm.File["upload"][0]
	if request.MultipartForm.Value["field"][0] != "original" || file.Header.Get("X-File") != "original" || file.Filename != "original.txt" {
		t.Fatal("snapshot multipart mutation changed source request")
	}
}


func TestCloneRequestSnapshotDetachesTLSConnectionState(t *testing.T) {
	certificate := &x509.Certificate{DNSNames: []string{"original.example"}}
	request := &http.Request{TLS: &tls.ConnectionState{
		PeerCertificates: []*x509.Certificate{certificate},
		VerifiedChains: [][]*x509.Certificate{{certificate}},
		SignedCertificateTimestamps: [][]byte{{1, 2}},
		OCSPResponse: []byte{3, 4},
		TLSUnique: []byte{5, 6},
	}}
	first, second := cloneRequestSnapshot(request), cloneRequestSnapshot(request)
	if first.TLS == nil || second.TLS == nil || first.TLS == request.TLS || second.TLS == request.TLS || first.TLS == second.TLS {
		t.Fatal("request TLS snapshots must own independent connection states")
	}
	if first.TLS.PeerCertificates[0] == certificate || first.TLS.VerifiedChains[0][0] == certificate {
		t.Fatal("request TLS snapshots must detach certificate objects")
	}
	first.TLS.PeerCertificates[0].DNSNames[0] = "changed.example"
	first.TLS.VerifiedChains[0][0].DNSNames[0] = "chain-changed.example"
	first.TLS.SignedCertificateTimestamps[0][0] = 9
	first.TLS.OCSPResponse[0] = 9
	first.TLS.TLSUnique[0] = 9
	if certificate.DNSNames[0] != "original.example" || second.TLS.PeerCertificates[0].DNSNames[0] != "original.example" {
		t.Fatal("TLS certificate mutation escaped its request snapshot")
	}
	if second.TLS.SignedCertificateTimestamps[0][0] != 1 || request.TLS.SignedCertificateTimestamps[0][0] != 1 ||
		second.TLS.OCSPResponse[0] != 3 || request.TLS.OCSPResponse[0] != 3 ||
		second.TLS.TLSUnique[0] != 5 || request.TLS.TLSUnique[0] != 5 {
		t.Fatal("TLS byte-slice mutation escaped its request snapshot")
	}
}

func TestCloneTLSConnectionStatePreservesNilAndEmptyCollections(t *testing.T) {
	empty := &tls.ConnectionState{
		PeerCertificates: []*x509.Certificate{},
		VerifiedChains: [][]*x509.Certificate{},
		SignedCertificateTimestamps: [][]byte{},
		OCSPResponse: []byte{},
		TLSUnique: []byte{},
	}
	cloned := cloneTLSConnectionState(empty)
	if cloned == nil || cloned.PeerCertificates == nil || cloned.VerifiedChains == nil ||
		cloned.SignedCertificateTimestamps == nil || cloned.OCSPResponse == nil || cloned.TLSUnique == nil {
		t.Fatalf("non-nil empty TLS collections were not preserved: %#v", cloned)
	}
	if cloneTLSConnectionState(nil) != nil { t.Fatal("nil TLS state must remain nil") }
}

type resourceFetcherFunc func(context.Context, ResourceRequest, int64, *ResourceBudget) (*ResourceResponse, error)

func TestPageResourceErrorsPreserveDiscoveryOrderAcrossConcurrentFetches(t *testing.T) {
	slowRelease := make(chan struct{})
	fastRelease := make(chan struct{})
	slowFailure := errors.New("slow image failure")
	fastFailure := errors.New("fast image failure")
	fetcher := &concurrentScriptTestFetcher{
		bodies: map[string][]byte{
			"/document": []byte(`<html><body><img src="/slow.png"><img src="/fast.png"></body></html>`),
		},
		failures: map[string]error{
			"/slow.png": slowFailure,
			"/fast.png": fastFailure,
		},
		fetchReleaseByPath: map[string]<-chan struct{}{
			"/slow.png": slowRelease,
			"/fast.png": fastRelease,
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

	navigateDone := make(chan error, 1)
	go func() {
		navigateDone <- page.Navigate(context.Background(), "https://example.test/document")
	}()

	deadline := time.Now().Add(time.Second)
	for {
		fetcher.mu.Lock()
		active := fetcher.active
		fetcher.mu.Unlock()
		if active == 2 {
			break
		}
		if time.Now().After(deadline) {
			close(fastRelease)
			close(slowRelease)
			t.Fatalf("active image fetches = %d, want both requests started", active)
		}
		time.Sleep(time.Millisecond)
	}

	// Complete the later-discovered image first, then release the first image.
	close(fastRelease)
	deadline = time.Now().Add(time.Second)
	for {
		fetcher.mu.Lock()
		active := fetcher.active
		fetcher.mu.Unlock()
		if active == 1 {
			break
		}
		if time.Now().After(deadline) {
			close(slowRelease)
			t.Fatal("fast image fetch did not finish before the slow image was released")
		}
		time.Sleep(time.Millisecond)
	}
	close(slowRelease)

	select {
	case err := <-navigateDone:
		if err != nil {
			t.Fatalf("Navigate: %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("navigation did not finish after image fetches were released")
	}

	got := page.ResourceErrors()
	if len(got) != 2 {
		t.Fatalf("resource error count = %d, want 2: %v", len(got), got)
	}
	if !errors.Is(got[0], slowFailure) || !strings.Contains(got[0].Error(), "/slow.png") {
		t.Errorf("first resource error = %v, want the first-discovered slow image failure", got[0])
	}
	if !errors.Is(got[1], fastFailure) || !strings.Contains(got[1].Error(), "/fast.png") {
		t.Errorf("second resource error = %v, want the second-discovered fast image failure", got[1])
	}
}


func TestPageResourceErrorSnapshotsPreserveFetcherCauseIdentity(t *testing.T) {
	fetchCause := errors.New("custom image fetch failure")
	fetcher := resourceFetcherFunc(func(_ context.Context, request ResourceRequest, maxBytes int64, budget *ResourceBudget) (*ResourceResponse, error) {
		if request.Kind == ResourceKindImage {
			return nil, fetchCause
		}
		// The fetcher also receives the document request. Only image requests
		// need to fail for this regression; serve all other requests normally.
		body := []byte(`<html><body><img src="/image.png"></body></html>`)
		if int64(len(body)) > maxBytes || !budget.Reserve(int64(len(body))) {
			return nil, errResourceBudgetExceeded
		}
		return &ResourceResponse{
			Request: request,
			FinalURL: cloneURL(request.URL),
			StatusCode: http.StatusOK,
			Header: make(http.Header),
			Body: body,
		}, nil
	})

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
	if err := page.Navigate(context.Background(), "https://example.test/document"); err != nil {
		t.Fatalf("Navigate: %v", err)
	}

	first := page.ResourceErrors()
	second := page.ResourceErrors()
	if len(first) != 1 || len(second) != 1 {
		t.Fatalf("resource error snapshots lengths = (%d, %d), want (1, 1)", len(first), len(second))
	}
	if first[0] == nil || second[0] == nil {
		t.Fatalf("resource error snapshots contain nil values: first=%v second=%v", first, second)
	}
	if !errors.Is(first[0], fetchCause) || !errors.Is(second[0], fetchCause) {
		t.Fatalf("resource errors do not preserve errors.Is cause: first=%v second=%v", first[0], second[0])
	}
	if errors.Unwrap(first[0]) != fetchCause || errors.Unwrap(second[0]) != fetchCause {
		t.Fatalf("resource errors do not preserve the original wrapped cause identity")
	}
	if first[0] != second[0] {
		t.Fatal("repeated snapshots unexpectedly replaced the published error value")
	}
	mainFrameSnapshot := page.mainFrame.ResourceErrors()
	if len(mainFrameSnapshot) != 1 || mainFrameSnapshot[0] != first[0] || !errors.Is(mainFrameSnapshot[0], fetchCause) {
		t.Fatalf("main Frame resource-error snapshot = %v, want the Page's same wrapped error value", mainFrameSnapshot)
	}
	first[0] = errors.New("caller replacement")
	if got := page.ResourceErrors(); len(got) != 1 || got[0] == nil || !errors.Is(got[0], fetchCause) {
		t.Fatalf("mutating caller-owned slice changed the published error value: %v", got)
	}
}


func TestChildFrameResourceErrorSnapshotsPreserveCauseIdentity(t *testing.T) {
	fetchCause := errors.New("custom child resource failure")
	fetcher := resourceFetcherFunc(func(_ context.Context, request ResourceRequest, maxBytes int64, budget *ResourceBudget) (*ResourceResponse, error) {
		var body []byte
		switch request.URL.Path {
		case "/document":
			body = []byte(`<html><body><iframe src="/child"></iframe></body></html>`)
		case "/child":
			body = []byte(`<html><body>child document</body></html>`)
		default:
			return nil, fmt.Errorf("unexpected resource request: %s", request.URL)
		}
		if int64(len(body)) > maxBytes || !budget.Reserve(int64(len(body))) {
			return nil, errResourceBudgetExceeded
		}
		return &ResourceResponse{
			Request: request,
			FinalURL: cloneURL(request.URL),
			StatusCode: http.StatusOK,
			Header: make(http.Header),
			Body: body,
		}, nil
	})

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
	if err := page.Navigate(context.Background(), "https://example.test/document"); err != nil {
		t.Fatalf("Navigate: %v", err)
	}

	children := page.mainFrame.Children()
	if len(children) != 1 {
		t.Fatalf("child frame count = %d, want 1", len(children))
	}
	child := children[0]
	if err := child.Navigate(context.Background(), "https://example.test/child"); err != nil {
		t.Fatalf("child Navigate: %v", err)
	}
	if child.Document() == nil {
		t.Fatal("child frame did not commit its document")
	}

	// Seed the Frame's committed diagnostic state directly. This regression
	// isolates the Frame snapshot contract from child-document resource
	// discovery, which is covered by separate pipeline tests.
	publishedError := fmt.Errorf("goheadless: child resource failed: %w", fetchCause)
	page.frameMu.Lock()
	child.resourceErrors = []error{publishedError}
	page.frameMu.Unlock()

	first := child.ResourceErrors()
	second := child.ResourceErrors()
	if len(first) != 1 || len(second) != 1 {
		t.Fatalf("child resource-error snapshot lengths = (%d, %d), want (1, 1): first=%v second=%v", len(first), len(second), first, second)
	}
	if first[0] == nil || second[0] == nil {
		t.Fatalf("child resource-error snapshots contain nil values: first=%v second=%v", first, second)
	}
	if !errors.Is(first[0], fetchCause) || !errors.Is(second[0], fetchCause) {
		t.Fatalf("child resource errors do not preserve errors.Is cause: first=%v second=%v", first[0], second[0])
	}
	if errors.Unwrap(first[0]) != fetchCause || errors.Unwrap(second[0]) != fetchCause {
		t.Fatal("child resource errors do not preserve the original wrapped cause identity")
	}
	if first[0] != second[0] || first[0] != publishedError {
		t.Fatal("repeated child snapshots unexpectedly replaced the published error value")
	}
	if got := page.ResourceErrors(); len(got) != 0 {
		t.Fatalf("main Page resource errors = %v, want no child-frame errors", got)
	}
	if got := page.mainFrame.ResourceErrors(); len(got) != 0 {
		t.Fatalf("main Frame resource errors = %v, want no child-frame errors", got)
	}

	first[0] = errors.New("caller replacement")
	got := child.ResourceErrors()
	if len(got) != 1 || got[0] == nil || got[0] != publishedError ||
		!errors.Is(got[0], fetchCause) || errors.Unwrap(got[0]) != fetchCause {
		t.Fatalf("mutating caller-owned child snapshot changed the published error value: %v", got)
	}

	if _, err := page.Eval(context.Background(), `document.body.removeChild(document.querySelector("iframe"))`); err != nil {
		t.Fatalf("remove child iframe: %v", err)
	}
	if !child.IsDetached() {
		t.Fatal("child Frame remained attached after its owner iframe was removed")
	}
	if got := child.ResourceErrors(); len(got) != 1 || got[0] == nil ||
		got[0] != publishedError || !errors.Is(got[0], fetchCause) || errors.Unwrap(got[0]) != fetchCause {
		t.Fatalf("detaching child Frame discarded its last committed resource errors: %v", got)
	}
	if child.Document() == nil {
		t.Fatal("detaching child Frame discarded its last committed Document snapshot")
	}
}

func (f resourceFetcherFunc) Fetch(ctx context.Context, request ResourceRequest, maxBytes int64, budget *ResourceBudget) (*ResourceResponse, error) {
	return f(ctx, request, maxBytes, budget)
}

type closeTrackingResourceBody struct {
	*bytes.Reader
	closeCalls int
}

func (body *closeTrackingResourceBody) Close() error {
	body.closeCalls++
	return nil
}

func TestCloseResourceFetchResultsReleasesUnclaimedResponses(t *testing.T) {
	body := &closeTrackingResourceBody{Reader: bytes.NewReader(nil)}
	results := []resourceFetchResult{
		{response: &ResourceResponse{Response: &http.Response{Body: body}}},
		{err: errors.New("fetch failed")},
	}
	closeResourceFetchResults(results)
	closeResourceFetchResults(results)
	if body.closeCalls != 1 {
		t.Errorf("unclaimed response Body Close calls = %d, want 1", body.closeCalls)
	}
	if results[0].response != nil {
		t.Errorf("unclaimed response remains reachable after cleanup: %#v", results[0].response)
	}
	if results[1].err == nil {
		t.Error("cleanup unexpectedly changed the fetch error")
	}
}

type reentrantResourceResponseBody struct {
	closeCalls int
	onClose func()
}

func (body *reentrantResourceResponseBody) Read([]byte) (int, error) {
	return 0, io.EOF
}

func (body *reentrantResourceResponseBody) Close() error {
	body.closeCalls++
	if body.onClose != nil {
		body.onClose()
	}
	return nil
}

func TestCloseResourceResponseBodyDetachesBeforeClosing(t *testing.T) {
	body := &reentrantResourceResponseBody{}
	response := &ResourceResponse{Response: &http.Response{Body: body}}
	detachedDuringClose := false
	body.onClose = func() {
		detachedDuringClose = response.Response.Body == nil
		closeResourceResponseBody(response)
	}

	closeResourceResponseBody(response)
	if !detachedDuringClose {
		t.Error("response Body was still attached while Close was running")
	}
	if body.closeCalls != 1 {
		t.Errorf("reentrant response Body Close calls = %d, want exactly 1", body.closeCalls)
	}
	if response.Response.Body != nil {
		t.Error("response Body was restored after cleanup")
	}
}

type errorResourceResponseBody struct {
	closeCalls int
	closeErr error
}

func (body *errorResourceResponseBody) Read([]byte) (int, error) {
	return 0, io.EOF
}

func (body *errorResourceResponseBody) Close() error {
	body.closeCalls++
	return body.closeErr
}

func TestCloseResourceResponseBodyDoesNotRetryCloseErrors(t *testing.T) {
	closeErr := errors.New("body close failed")
	body := &errorResourceResponseBody{closeErr: closeErr}
	response := &ResourceResponse{Response: &http.Response{Body: body}}

	closeResourceResponseBody(response)
	closeResourceResponseBody(response)
	if body.closeCalls != 1 {
		t.Errorf("response Body Close calls = %d, want exactly 1 after Close error", body.closeCalls)
	}
	if response.Response.Body != nil {
		t.Error("response Body remained attached after Close returned an error")
	}
}

func TestCloseResourceResponsesReleasesEachBodyOnlyOnce(t *testing.T) {
	body := &closeTrackingResourceBody{Reader: bytes.NewReader(nil)}
	response := &ResourceResponse{Response: &http.Response{Body: body}}
	resources := []*ResourceResponse{response, response}

	closeResourceResponses(resources)
	closeResourceResponses(resources)
	if body.closeCalls != 1 {
		t.Errorf("shared response Body Close calls = %d, want exactly 1", body.closeCalls)
	}
}

func TestNavigationCandidateCloseReleasesOnlyUncommittedResources(t *testing.T) {
	uncommittedBody := &closeTrackingResourceBody{Reader: bytes.NewReader(nil)}
	uncommitted := &navigationCandidate{
		loadedResources: []*ResourceResponse{{Response: &http.Response{Body: uncommittedBody}}},
	}
	uncommitted.close()
	if uncommittedBody.closeCalls != 1 {
		t.Errorf("uncommitted response Body Close calls = %d, want 1", uncommittedBody.closeCalls)
	}
	if len(uncommitted.loadedResources) != 0 {
		t.Errorf("abandoned candidate retained %d resources after close, want 0", len(uncommitted.loadedResources))
	}

	const committedPayload = "committed resource snapshot"
	committedBody := &closeTrackingResourceBody{Reader: bytes.NewReader([]byte(committedPayload))}
	committedResource := &ResourceResponse{
		Body: []byte(committedPayload),
		Response: &http.Response{Body: committedBody},
	}
	committed := &navigationCandidate{loadedResources: []*ResourceResponse{committedResource}}
	if err := committed.progress.advance(NavigationPhaseCommitted); err != nil {
		t.Fatalf("advance candidate to committed: %v", err)
	}
	committed.close()
	if committedBody.closeCalls != 0 {
		t.Errorf("committed response Body Close calls = %d, want 0", committedBody.closeCalls)
	}
	if len(committed.loadedResources) != 1 {
		t.Errorf("committed candidate resources = %d, want retained resource", len(committed.loadedResources))
	}
	retained, readErr := io.ReadAll(committedResource.Response.Body)
	if readErr != nil {
		t.Fatalf("read committed response body after candidate close: %v", readErr)
	}
	if string(retained) != committedPayload {
		t.Errorf("committed response body after candidate close = %q, want %q", retained, committedPayload)
	}
	if string(committedResource.Body) != committedPayload {
		t.Errorf("committed resource bytes changed after candidate close: %q", committedResource.Body)
	}
}

func TestFetchResourceClosesFetcherOwnedResponseBody(t *testing.T) {
	for _, test := range []struct {
		name string
		fetchErr error
	}{
		{name: "snapshot success"},
		{name: "response returned with error", fetchErr: errors.New("fetch failed")},
	} {
		t.Run(test.name, func(t *testing.T) {
			const payload = "snapshot response body"
			body := &closeTrackingResourceBody{Reader: bytes.NewReader([]byte(payload))}
			response := &ResourceResponse{
				Body: []byte(payload),
				Response: &http.Response{Body: body},
			}
			fetcher := resourceFetcherFunc(func(context.Context, ResourceRequest, int64, *ResourceBudget) (*ResourceResponse, error) {
				return response, test.fetchErr
			})
			got, err := fetchResource(context.Background(), fetcher, ResourceRequest{}, 128, NewResourceBudget(128))
			if test.fetchErr != nil {
				if !errors.Is(err, test.fetchErr) { t.Fatalf("fetch error = %v, want %v", err, test.fetchErr) }
				if got != nil { t.Fatalf("fetch result = %#v, want nil on error", got) }
			} else {
				if err != nil { t.Fatalf("fetchResource: %v", err) }
				if got == nil || got.Response == nil || got.Response.Body == nil {
					t.Fatal("successful fetch did not retain an independent response body")
				}
				retained, readErr := io.ReadAll(got.Response.Body)
				if readErr != nil { t.Fatalf("read retained response body: %v", readErr) }
				if string(retained) != payload { t.Fatalf("retained body = %q, want %q", retained, payload) }
			}
			if body.closeCalls != 1 {
				t.Errorf("fetcher-owned response body Close calls = %d, want 1", body.closeCalls)
			}
		})
	}
}

func TestFetchResourceIsolatesMutableRequestMetadata(t *testing.T) {
	requestURL, err := url.Parse("https://example.test/original")
	if err != nil { t.Fatal(err) }
	node := &xhtml.Node{Type: xhtml.ElementNode}
	request := ResourceRequest{
		URL: requestURL,
		Kind: ResourceKindStylesheet,
		Method: http.MethodGet,
		Header: http.Header{"X-Request": []string{"original"}},
		node: node,
		nodes: []*xhtml.Node{node},
	}
	fetcher := resourceFetcherFunc(func(_ context.Context, got ResourceRequest, _ int64, _ *ResourceBudget) (*ResourceResponse, error) {
		if got.URL == request.URL { t.Fatal("fetcher received the caller-owned URL pointer") }
		if got.Header == nil || got.Header.Get("X-Request") != "original" { t.Fatalf("fetcher header = %#v", got.Header) }
		if got.node != node || len(got.nodes) != 1 || got.nodes[0] != node {
			t.Fatal("isolating request metadata changed parser-owned node identity")
		}
		got.URL.Path = "/mutated"
		got.Header.Set("X-Request", "mutated")
		got.nodes[0] = nil
		return &ResourceResponse{}, nil
	})
	if _, err := fetchResource(context.Background(), fetcher, request, 128, NewResourceBudget(128)); err != nil {
		t.Fatalf("fetchResource: %v", err)
	}
	if request.URL.String() != "https://example.test/original" {
		t.Fatalf("fetcher mutation changed caller URL: %s", request.URL)
	}
	if request.Header.Get("X-Request") != "original" {
		t.Fatalf("fetcher mutation changed caller header: %q", request.Header.Get("X-Request"))
	}
	if len(request.nodes) != 1 || request.nodes[0] != node {
		t.Fatal("fetcher mutation changed caller's parser node slice")
	}
}

func TestFetchResourceSnapshotsMutableResponseMetadata(t *testing.T) {
	requestURL, err := url.Parse("https://example.test/request")
	if err != nil { t.Fatal(err) }
	finalURL, err := url.Parse("https://example.test/final")
	if err != nil { t.Fatal(err) }
	responseURL, err := url.Parse("https://example.test/response-request")
	if err != nil { t.Fatal(err) }
	responseRequest := &http.Request{
		Method: http.MethodPost,
		URL: responseURL,
		Header: http.Header{"X-Request": []string{"original"}},
	}
	body := []byte("original body")
	response := &ResourceResponse{
		Request: ResourceRequest{URL: requestURL, Method: http.MethodGet, Header: http.Header{"X-Input": []string{"original"}}},
		FinalURL: finalURL,
		StatusCode: http.StatusOK,
		Header: http.Header{"X-Response": []string{"original"}},
		Body: body,
		Response: &http.Response{
			StatusCode: http.StatusOK,
			Header: http.Header{"X-Http": []string{"original"}},
			Trailer: http.Header{"X-Trailer": []string{"original"}},
			TransferEncoding: []string{"chunked"},
			Request: responseRequest,
			Body: io.NopCloser(bytes.NewReader(body)),
		},
	}
	fetcher := resourceFetcherFunc(func(context.Context, ResourceRequest, int64, *ResourceBudget) (*ResourceResponse, error) {
		return response, nil
	})
	got, err := fetchResource(context.Background(), fetcher, ResourceRequest{}, 128, NewResourceBudget(128))
	if err != nil { t.Fatalf("fetchResource: %v", err) }
	if got == response || got.Response == response.Response {
		t.Fatal("fetchResource retained fetcher-owned response pointers")
	}
	if got.FinalURL == response.FinalURL || got.Header == nil || got.Header.Get("X-Response") != "original" {
		t.Fatal("top-level response URL/header were not snapshotted")
	}
	if &got.Body[0] == &response.Body[0] {
		t.Fatal("response body bytes are still shared with fetcher")
	}
	response.FinalURL.Path = "/mutated"
	response.Header.Set("X-Response", "mutated")
	response.Body[0] = 'X'
	response.Response.Header.Set("X-Http", "mutated")
	response.Response.Trailer.Set("X-Trailer", "mutated")
	response.Response.TransferEncoding[0] = "mutated"
	response.Response.Request.URL.Path = "/mutated"
	response.Response.Request.Header.Set("X-Request", "mutated")
	if got.FinalURL.String() != "https://example.test/final" || got.Header.Get("X-Response") != "original" || string(got.Body) != "original body" {
		t.Fatal("fetcher mutation changed the retained ResourceResponse snapshot")
	}
	if got.Response.Header.Get("X-Http") != "original" || got.Response.Trailer.Get("X-Trailer") != "original" || got.Response.TransferEncoding[0] != "chunked" {
		t.Fatalf("fetcher mutation changed retained HTTP response metadata: header=%#v trailer=%#v transferEncoding=%#v", got.Response.Header, got.Response.Trailer, got.Response.TransferEncoding)
	}
	if got.Response.Request.URL.String() != "https://example.test/response-request" || got.Response.Request.Header.Get("X-Request") != "original" {
		t.Fatal("fetcher mutation changed retained response request metadata")
	}
	copiedBody, err := io.ReadAll(got.Response.Body)
	if err != nil { t.Fatalf("read copied response body: %v", err) }
	if string(copiedBody) != "original body" {
		t.Fatalf("copied response body = %q, want original body", copiedBody)
	}
}

func TestCloneRequestSnapshotUsesGetBodyForIndependentReader(t *testing.T) {
	const payload = "replayable request payload"
	request := &http.Request{
		Body: io.NopCloser(bytes.NewBufferString(payload)),
		GetBody: func() (io.ReadCloser, error) {
			return io.NopCloser(bytes.NewBufferString(payload)), nil
		},
	}
	first := cloneRequestSnapshot(request)
	second := cloneRequestSnapshot(request)
	if first.Body == request.Body || second.Body == request.Body || first.Body == second.Body {
		t.Fatal("replayable request snapshots must own independent body readers")
	}
	firstBody, err := io.ReadAll(first.Body)
	if err != nil { t.Fatalf("read first snapshot body: %v", err) }
	if string(firstBody) != payload { t.Fatalf("first snapshot body = %q, want %q", firstBody, payload) }
	secondBody, err := io.ReadAll(second.Body)
	if err != nil { t.Fatalf("read second snapshot body: %v", err) }
	if string(secondBody) != payload { t.Fatalf("second snapshot body = %q, want %q", secondBody, payload) }
	originalBody, err := io.ReadAll(request.Body)
	if err != nil { t.Fatalf("read original request body: %v", err) }
	if string(originalBody) != payload { t.Fatalf("original request body = %q, want %q", originalBody, payload) }
}

func TestCloneRequestSnapshotKeepsNonReplayableBodyWithoutConsumingIt(t *testing.T) {
	const payload = "one-shot request payload"
	request := &http.Request{
		Body: io.NopCloser(bytes.NewBufferString(payload)),
		GetBody: func() (io.ReadCloser, error) {
			return nil, errors.New("body cannot be replayed")
		},
	}
	snapshot := cloneRequestSnapshot(request)
	if snapshot.Body != request.Body {
		t.Fatal("non-replayable request body should retain the documented shallow-copy behavior")
	}
	got, err := io.ReadAll(request.Body)
	if err != nil { t.Fatalf("read original request body: %v", err) }
	if string(got) != payload { t.Fatalf("original request body = %q, want %q", got, payload) }
}

type closeTrackingRequestBody struct {
	io.Reader
	closeCalls int
	closeErr   error
}

func (body *closeTrackingRequestBody) Close() error {
	body.closeCalls++
	return body.closeErr
}

func TestCloneRequestSnapshotClosesBodyReturnedWithGetBodyError(t *testing.T) {
	const payload = "rejected replay reader"
	sourceBody := io.NopCloser(bytes.NewBufferString("source request body"))
	rejectedBody := &closeTrackingRequestBody{Reader: strings.NewReader(payload)}
	request := &http.Request{
		Body: sourceBody,
		GetBody: func() (io.ReadCloser, error) {
			return rejectedBody, errors.New("replay failed after allocating reader")
		},
	}

	snapshot := cloneRequestSnapshot(request)
	if rejectedBody.closeCalls != 1 {
		t.Fatalf("rejected replay reader Close called %d times, want exactly once", rejectedBody.closeCalls)
	}
	if snapshot.Body != sourceBody {
		t.Fatal("failed replay should retain the source Body fallback")
	}
	got, err := io.ReadAll(sourceBody)
	if err != nil {
		t.Fatalf("read source request Body: %v", err)
	}
	if string(got) != "source request body" {
		t.Fatalf("source request Body = %q, want %q", got, "source request body")
	}
}

func TestCloneRequestSnapshotFallsBackWhenRejectedBodyCloseFails(t *testing.T) {
	sourceBody := io.NopCloser(strings.NewReader("source request body"))
	rejectedBody := &closeTrackingRequestBody{
		Reader:   strings.NewReader("rejected replay reader"),
		closeErr: errors.New("close failed"),
	}
	request := &http.Request{
		Body: sourceBody,
		GetBody: func() (io.ReadCloser, error) {
			return rejectedBody, errors.New("replay failed")
		},
	}

	snapshot := cloneRequestSnapshot(request)
	if rejectedBody.closeCalls != 1 {
		t.Fatalf("rejected replay reader Close called %d times, want exactly once", rejectedBody.closeCalls)
	}
	if snapshot.Body != sourceBody {
		t.Fatal("failed replay cleanup should retain the source Body fallback")
	}
	got, err := io.ReadAll(sourceBody)
	if err != nil {
		t.Fatalf("read source request Body: %v", err)
	}
	if string(got) != "source request body" {
		t.Fatalf("source request Body = %q, want %q", got, "source request body")
	}
}

func TestCloneRequestSnapshotKeepsBodyWhenGetBodyReturnsNilWithoutError(t *testing.T) {
	sourceBody := io.NopCloser(strings.NewReader("source request body"))
	request := &http.Request{
		Body: sourceBody,
		GetBody: func() (io.ReadCloser, error) {
			return nil, nil
		},
	}
	snapshot := cloneRequestSnapshot(request)
	if snapshot.Body != sourceBody {
		t.Fatal("nil replay reader should retain the source Body fallback")
	}
	got, err := io.ReadAll(sourceBody)
	if err != nil {
		t.Fatalf("read source request Body: %v", err)
	}
	if string(got) != "source request body" {
		t.Fatalf("source request Body = %q, want %q", got, "source request body")
	}
}

func TestHTTPResourceLoaderRejectsCancellationAtFinalEOF(t *testing.T) {
	requestURL, err := url.Parse("https://example.test/resource")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	body := &cancelOnEOFReadCloser{
		ReadCloser: io.NopCloser(strings.NewReader("complete body")),
		cancel: cancel,
	}
	client := &http.Client{Transport: resourceRoundTripperFunc(func(request *http.Request) (*http.Response, error) {
		return &http.Response{
			StatusCode: http.StatusOK,
			Header: make(http.Header),
			Body: body,
			Request: request,
		}, nil
	})}
	loader := &HTTPResourceLoader{Client: client}
	navigationBudget := NewResourceBudget(64)
	budget := newChildResourceBudget(64, navigationBudget)
	response, fetchErr := loader.Fetch(ctx, ResourceRequest{
		URL: requestURL, Kind: ResourceKindDocument,
	}, 64, budget)
	if !errors.Is(fetchErr, context.Canceled) {
		t.Fatalf("fetch error = %v, want context.Canceled", fetchErr)
	}
	if response != nil {
		t.Fatalf("loader returned response after cancellation at EOF: %#v", response)
	}
	if !body.closed {
		t.Fatal("HTTP response body was not closed after cancellation at EOF")
	}
	if got, want := budget.Used(), int64(len("complete body")); got != want {
		t.Errorf("resource budget used = %d, want %d for bytes consumed before final EOF cancellation", got, want)
	}
	if got, want := navigationBudget.Used(), int64(len("complete body")); got != want {
		t.Errorf("navigation budget used = %d, want %d for bytes consumed before final EOF cancellation", got, want)
	}
}

func TestHTTPResourceLoaderPreservesCompleteResponseRequestSnapshot(t *testing.T) {
	requestURL, err := url.Parse("https://example.test/resource")
	if err != nil { t.Fatal(err) }
	var responseRequest *http.Request
	client := &http.Client{Transport: resourceRoundTripperFunc(func(request *http.Request) (*http.Response, error) {
		responseRequest = request.Clone(request.Context())
		responseRequest.Host = "virtual.example"
		responseRequest.Proto = "HTTP/2.0"
		responseRequest.ProtoMajor = 2
		responseRequest.ProtoMinor = 0
		responseRequest.Close = true
		responseRequest.ContentLength = 17
		responseRequest.TransferEncoding = []string{"chunked"}
		responseRequest.Header.Set("X-Transport-Metadata", "complete")
		return &http.Response{
			StatusCode: http.StatusOK,
			Header: make(http.Header),
			Body: io.NopCloser(strings.NewReader("ok")),
			ContentLength: 2,
			Request: responseRequest,
		}, nil
	})}
	loader := &HTTPResourceLoader{Client: client}
	result, err := loader.Fetch(context.Background(), ResourceRequest{
		URL: requestURL, Kind: ResourceKindDocument, Method: http.MethodGet,
	}, 16, NewResourceBudget(16))
	if err != nil { t.Fatal(err) }
	if !result.ResponseRequestMetadataComplete {
		t.Fatal("HTTP loader did not mark response request metadata complete")
	}
	got := result.Response.Request
	if got == nil { t.Fatal("response request snapshot is nil") }
	if got.Host != "virtual.example" || got.Proto != "HTTP/2.0" || got.ProtoMajor != 2 || got.ProtoMinor != 0 {
		t.Fatalf("protocol/host metadata = host %q proto %q %d.%d", got.Host, got.Proto, got.ProtoMajor, got.ProtoMinor)
	}
	if !got.Close || got.ContentLength != 17 {
		t.Fatalf("connection/body metadata = Close %v ContentLength %d", got.Close, got.ContentLength)
	}
	if !reflect.DeepEqual(got.TransferEncoding, []string{"chunked"}) {
		t.Fatalf("transfer encoding = %#v, want chunked", got.TransferEncoding)
	}
	if got.Header.Get("X-Transport-Metadata") != "complete" {
		t.Fatalf("request headers = %#v, want transport metadata", got.Header)
	}
	if got.URL == nil || got.URL.String() != requestURL.String() {
		t.Fatalf("request URL = %v, want %s", got.URL, requestURL)
	}
	got.Header.Set("X-Transport-Metadata", "mutated")
	if responseRequest.Header.Get("X-Transport-Metadata") != "complete" {
		t.Fatal("snapshot header mutation changed the transport's response request")
	}
}

func TestHTTPResourceLoaderAcceptsCaseInsensitiveURLScheme(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, "ok")
	}))
	defer server.Close()

	requestURL, err := url.Parse(server.URL + "/resource")
	if err != nil {
		t.Fatal(err)
	}
	requestURL.Scheme = strings.ToUpper(requestURL.Scheme)
	result, err := (&HTTPResourceLoader{Client: server.Client()}).Fetch(context.Background(), ResourceRequest{
		URL: requestURL,
		Kind: ResourceKindDocument,
	}, 16, NewResourceBudget(16))
	if err != nil {
		t.Fatalf("Fetch with uppercase URL scheme: %v", err)
	}
	if string(result.Body) != "ok" {
		t.Fatalf("response body = %q, want ok", result.Body)
	}
	if requestURL.Scheme != "HTTP" {
		t.Fatalf("Fetch mutated caller URL scheme to %q", requestURL.Scheme)
	}
}


func TestHTTPResourceLoaderAcceptsUppercaseHTTPSURLScheme(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, "secure")
	}))
	defer server.Close()

	requestURL, err := url.Parse(server.URL + "/resource")
	if err != nil {
		t.Fatal(err)
	}
	requestURL.Scheme = strings.ToUpper(requestURL.Scheme)
	result, err := (&HTTPResourceLoader{Client: server.Client()}).Fetch(context.Background(), ResourceRequest{
		URL: requestURL,
		Kind: ResourceKindDocument,
	}, 16, NewResourceBudget(16))
	if err != nil {
		t.Fatalf("Fetch with uppercase HTTPS URL scheme: %v", err)
	}
	if string(result.Body) != "secure" {
		t.Fatalf("response body = %q, want secure", result.Body)
	}
	if requestURL.Scheme != "HTTPS" {
		t.Fatalf("Fetch mutated caller URL scheme to %q", requestURL.Scheme)
	}
}

func TestHTTPResourceLoaderRejectsUnicodeCaseFoldLookalikeScheme(t *testing.T) {
	var transportHits atomic.Int32
	client := &http.Client{Transport: resourceRoundTripperFunc(func(*http.Request) (*http.Response, error) {
		transportHits.Add(1)
		return nil, errors.New("transport must not be invoked")
	})}
	requestURL := &url.URL{Scheme: "httpſ", Host: "example.test", Path: "/resource"}
	_, err := (&HTTPResourceLoader{Client: client}).Fetch(context.Background(), ResourceRequest{
		URL: requestURL,
		Kind: ResourceKindDocument,
	}, 16, NewResourceBudget(16))
	if err == nil || !strings.Contains(err.Error(), "absolute HTTP(S)") {
		t.Fatalf("Fetch error = %v, want absolute HTTP(S) validation error", err)
	}
	if got := transportHits.Load(); got != 0 {
		t.Fatalf("transport calls = %d, want 0 for a non-ASCII scheme", got)
	}
}

func TestHTTPResourceLoaderRejectsOpaqueURLWithConflictingHost(t *testing.T) {
	var transportHits atomic.Int32
	client := &http.Client{Transport: resourceRoundTripperFunc(func(*http.Request) (*http.Response, error) {
		transportHits.Add(1)
		return nil, errors.New("transport must not be invoked")
	})}
	requestURL := &url.URL{
		Scheme: "http",
		Host: "expected.example",
		Opaque: "//unexpected.example/private",
	}
	_, err := (&HTTPResourceLoader{Client: client}).Fetch(context.Background(), ResourceRequest{
		URL: requestURL,
		Kind: ResourceKindDocument,
	}, 16, NewResourceBudget(16))
	if err == nil || !strings.Contains(err.Error(), "absolute HTTP(S)") {
		t.Fatalf("Fetch error = %v, want absolute hierarchical HTTP(S) URL validation error", err)
	}
	if got := transportHits.Load(); got != 0 {
		t.Fatalf("transport calls = %d, want 0 for an opaque URL", got)
	}
}

func TestHTTPResourceLoaderRedactsCredentialsInRequestConstructionError(t *testing.T) {
	for _, test := range []struct {
		name string
		path string
		method string
		wantCategory string
	}{
		{name: "malformed URL authority", path: "/resource", wantCategory: "invalid request URL"},
		{name: "invalid method", path: "/resource", method: "GE T", wantCategory: "invalid request method"},
	} {
		t.Run(test.name, func(t *testing.T) {
			var transportHits atomic.Int32
			client := &http.Client{Transport: resourceRoundTripperFunc(func(*http.Request) (*http.Response, error) {
				transportHits.Add(1)
				return nil, errors.New("transport must not be invoked")
			})}
			requestURL := &url.URL{
				Scheme: "http",
				Host: "alice:super-secret@example.test",
				Path: test.path,
			}
			_, err := (&HTTPResourceLoader{Client: client}).Fetch(context.Background(), ResourceRequest{
				URL: requestURL,
				Kind: ResourceKindDocument,
				Method: test.method,
			}, 16, NewResourceBudget(16))
			if err == nil { t.Fatal("Fetch unexpectedly succeeded") }
			message := err.Error()
			if strings.Contains(message, "super-secret") {
				t.Fatalf("request construction diagnostic leaked URL password: %q", message)
			}
			if !strings.Contains(message, test.wantCategory) {
				t.Fatalf("request construction diagnostic = %q, want category %q", message, test.wantCategory)
			}
			if strings.Contains(message, "alice") || strings.Contains(message, "example.test") {
				t.Fatalf("request construction diagnostic unexpectedly echoed URL authority: %q", message)
			}
			if got := transportHits.Load(); got != 0 {
				t.Fatalf("transport calls = %d, want 0 for invalid request input", got)
			}
		})
	}
}

func TestHTTPResourceLoaderRedirectAndBudget(t *testing.T) {
	var finalHits int
	final := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		finalHits++
		w.Header().Set("Content-Type", "text/css")
		_, _ = w.Write([]byte("body { color: red }"))
	}))
	defer final.Close()
	redirect := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, final.URL+"/style.css", http.StatusFound)
	}))
	defer redirect.Close()
	parsed, _ := url.Parse(redirect.URL + "/start")
	loader := &HTTPResourceLoader{Client: redirect.Client(), UserAgent: "pipeline-test"}
	budget := NewResourceBudget(128)
	result, err := loader.Fetch(context.Background(), ResourceRequest{URL: parsed, Kind: ResourceKindStylesheet}, 64, budget)
	if err != nil { t.Fatal(err) }
	if string(result.Body) != "body { color: red }" { t.Fatalf("body = %q", result.Body) }
	if result.FinalURL == nil || result.FinalURL.Host != strings.TrimPrefix(final.URL, "http://") {
		// Host comparison is kept explicit below for clearer diagnostics.
		if result.FinalURL == nil || result.FinalURL.String() != final.URL+"/style.css" {
			t.Fatalf("final URL = %v, want %s/style.css", result.FinalURL, final.URL)
		}
	}
	if result.StatusCode != http.StatusOK || result.Header.Get("Content-Type") != "text/css" { t.Fatalf("response metadata = %d %v", result.StatusCode, result.Header) }
	if result.Response == nil || result.Response.StatusCode != result.StatusCode || result.Response.Header.Get("Content-Type") != result.Header.Get("Content-Type") {
		t.Fatalf("HTTP response snapshot disagrees with canonical metadata: top-level=%d %v response=%#v", result.StatusCode, result.Header, result.Response)
	}
	if result.Request.URL == nil || result.Request.URL.String() != parsed.String() { t.Fatalf("original request URL = %v, want %s", result.Request.URL, parsed) }
	if result.Response.Request == nil || result.Response.Request.URL == nil || result.Response.Request.URL.String() != result.FinalURL.String() {
		t.Fatalf("response request URL = %#v, want final URL %s", result.Response.Request, result.FinalURL)
	}
	responseBody, readErr := io.ReadAll(result.Response.Body)
	if readErr != nil { t.Fatalf("read response snapshot body: %v", readErr) }
	if string(responseBody) != string(result.Body) { t.Fatalf("response snapshot body = %q, want %q", responseBody, result.Body) }
	if budget.Used() != int64(len(result.Body)) { t.Fatalf("budget used = %d, want %d", budget.Used(), len(result.Body)) }
	if finalHits != 1 { t.Fatalf("final endpoint hits = %d, want 1", finalHits) }
}

func TestHTTPResourceLoaderRedirectPreservesResponseProducingMethod(t *testing.T) {
	var finalMethod string
	var finalHeader string
	final := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		finalMethod = r.Method
		finalHeader = r.Header.Get("X-Redirect-Metadata")
		_, _ = w.Write([]byte("redirected response"))
	}))
	defer final.Close()
	redirect := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("initial request method = %q, want POST", r.Method)
		}
		http.Redirect(w, r, final.URL+"/final", http.StatusFound)
	}))
	defer redirect.Close()

	requestURL, err := url.Parse(redirect.URL + "/start")
	if err != nil { t.Fatal(err) }
	loader := &HTTPResourceLoader{Client: redirect.Client()}
	result, err := loader.Fetch(context.Background(), ResourceRequest{
		URL: requestURL,
		Kind: ResourceKindDocument,
		Method: http.MethodPost,
		Header: http.Header{"X-Redirect-Metadata": []string{"preserved"}},
	}, 128, NewResourceBudget(128))
	if err != nil { t.Fatal(err) }
	if finalMethod != http.MethodGet {
		t.Fatalf("final server method = %q, want GET after 302 redirect", finalMethod)
	}
	if finalHeader != "preserved" {
		t.Fatalf("final server header = %q, want preserved custom header", finalHeader)
	}
	if result.Request.Method != http.MethodPost {
		t.Fatalf("original resource request method = %q, want POST", result.Request.Method)
	}
	if result.Response == nil || result.Response.Request == nil {
		t.Fatal("response-producing request snapshot is missing")
	}
	if result.Response.Request.Method != http.MethodGet {
		t.Fatalf("response-producing method = %q, want GET", result.Response.Request.Method)
	}
	if result.Response.Request.Header.Get("X-Redirect-Metadata") != "preserved" {
		t.Fatalf("response-producing headers = %#v, want redirected request headers", result.Response.Request.Header)
	}
	observer := resourceHTTPResponseSnapshot(result)
	if observer.Request.Method != http.MethodGet {
		t.Fatalf("observer request method = %q, want final GET method", observer.Request.Method)
	}
	if observer.Request.Header.Get("X-Redirect-Metadata") != "preserved" {
		t.Fatalf("observer request headers = %#v, want response-producing request headers", observer.Request.Header)
	}
}

func TestHTTPResourceLoaderRedirectDoesNotRestoreStrippedAuthorization(t *testing.T) {
	var finalAuthorization string
	var finalCookie string
	var finalCustomHeader string
	final := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		finalAuthorization = r.Header.Get("Authorization")
		finalCookie = r.Header.Get("Cookie")
		finalCustomHeader = r.Header.Get("X-Redirect-Metadata")
		_, _ = w.Write([]byte("ok"))
	}))
	defer final.Close()
	targetURL := strings.Replace(final.URL, "127.0.0.1", "localhost", 1)
	redirect := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, targetURL+"/final", http.StatusFound)
	}))
	defer redirect.Close()
	requestURL, err := url.Parse(redirect.URL + "/start")
	if err != nil { t.Fatal(err) }
	result, err := (&HTTPResourceLoader{Client: redirect.Client()}).Fetch(context.Background(), ResourceRequest{
		URL: requestURL, Kind: ResourceKindDocument, Method: http.MethodGet,
		Header: http.Header{
			"Authorization": []string{"Bearer secret"},
			"Cookie": []string{"session=secret"},
			"X-Redirect-Metadata": []string{"still-present"},
		},
	}, 128, NewResourceBudget(128))
	if err != nil { t.Fatal(err) }
	if finalAuthorization != "" { t.Fatalf("cross-origin final Authorization = %q, want stripped", finalAuthorization) }
	if finalCookie != "" { t.Fatalf("cross-origin final Cookie = %q, want stripped", finalCookie) }
	if finalCustomHeader != "still-present" { t.Fatalf("non-sensitive final header = %q, want still-present", finalCustomHeader) }
	if result.Response == nil || result.Response.Request == nil { t.Fatal("final response request snapshot is missing") }
	if got := result.Response.Request.Header.Get("Authorization"); got != "" { t.Fatalf("final response retained Authorization: %q", got) }
	if got := result.Response.Request.Header.Get("Cookie"); got != "" { t.Fatalf("final response retained Cookie: %q", got) }
	if got := result.Response.Request.Header.Get("X-Redirect-Metadata"); got != "still-present" { t.Fatalf("final response lost non-sensitive header: %q", got) }
	if !result.ResponseRequestMetadataComplete { t.Fatal("HTTP loader did not mark final request metadata complete") }
	observer := resourceHTTPResponseSnapshot(result)
	if got := observer.Request.Header.Get("Authorization"); got != "" { t.Fatalf("observer restored stripped Authorization = %q", got) }
	if got := observer.Request.Header.Get("Cookie"); got != "" { t.Fatalf("observer restored stripped Cookie = %q", got) }
	if got := observer.Request.Header.Get("X-Redirect-Metadata"); got != "still-present" { t.Fatalf("observer lost non-sensitive header = %q", got) }
	if got := result.Request.Header.Get("Authorization"); got != "Bearer secret" { t.Fatalf("original request Authorization = %q, want original credential", got) }
	if got := result.Request.Header.Get("Cookie"); got != "session=secret" { t.Fatalf("original request Cookie = %q, want original cookie", got) }
}

func TestHTTPResourceLoaderCookieJarPersistsAcrossHTTPSRedirects(t *testing.T) {
	var nextCookie string
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/start" {
			http.SetCookie(w, &http.Cookie{Name: "session", Value: "persisted", Path: "/"})
			http.Redirect(w, r, "/next", http.StatusFound)
			return
		}
		nextCookie = r.Header.Get("Cookie")
		_, _ = w.Write([]byte("ok"))
	}))
	defer server.Close()

	jar, err := cookiejar.New(nil)
	if err != nil { t.Fatal(err) }
	client := server.Client()
	client.Jar = jar
	requestURL, err := url.Parse(server.URL + "/start")
	if err != nil { t.Fatal(err) }
	result, err := (&HTTPResourceLoader{Client: client}).Fetch(context.Background(), ResourceRequest{
		URL: requestURL, Kind: ResourceKindDocument, Method: http.MethodGet,
	}, 128, NewResourceBudget(128))
	if err != nil { t.Fatal(err) }
	if client.Jar != jar { t.Fatal("Fetch mutated the shared HTTP client CookieJar") }
	if !strings.Contains(nextCookie, "session=persisted") {
		t.Fatalf("same-origin HTTPS redirect Cookie = %q, want session=persisted", nextCookie)
	}
	if string(result.Body) != "ok" { t.Fatalf("body = %q, want ok", result.Body) }
}

func TestHTTPResourceLoaderHTTPSDowngradeStripsCredentialsAfterCustomRedirectPolicy(t *testing.T) {
	var finalAuthorization, finalCookie, finalMetadata string
	final := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		finalAuthorization = r.Header.Get("Authorization")
		finalCookie = r.Header.Get("Cookie")
		finalMetadata = r.Header.Get("X-Redirect-Metadata")
		_, _ = w.Write([]byte("ok"))
	}))
	defer final.Close()

	var intermediateAuthorization, intermediateCookie string
	intermediate := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		intermediateAuthorization = r.Header.Get("Authorization")
		intermediateCookie = r.Header.Get("Cookie")
		http.Redirect(w, r, final.URL+"/final", http.StatusFound)
	}))
	defer intermediate.Close()

	tlsServer := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, intermediate.URL+"/hop", http.StatusFound)
	}))
	defer tlsServer.Close()

	client := tlsServer.Client()
	client.CheckRedirect = func(next *http.Request, via []*http.Request) error {
		// A caller policy may add headers while inspecting or rewriting every
		// redirect. The loader must apply its sticky downgrade guard afterward.
		next.Header.Set("Authorization", "Bearer reintroduced")
		next.Header.Set("Cookie", "session=reintroduced")
		next.Header.Set("X-Redirect-Metadata", "preserved")
		return nil
	}
	requestURL, err := url.Parse(tlsServer.URL + "/start")
	if err != nil { t.Fatal(err) }
	result, err := (&HTTPResourceLoader{Client: client}).Fetch(context.Background(), ResourceRequest{
		URL: requestURL, Kind: ResourceKindDocument,
		Header: http.Header{"Authorization": {"Bearer original"}, "Cookie": {"session=original"}},
	}, 128, NewResourceBudget(128))
	if err != nil { t.Fatal(err) }
	if intermediateAuthorization != "" || intermediateCookie != "" {
		t.Fatalf("first downgraded request credentials = Authorization %q Cookie %q, want both empty", intermediateAuthorization, intermediateCookie)
	}
	if finalAuthorization != "" || finalCookie != "" {
		t.Fatalf("subsequent HTTP request credentials = Authorization %q Cookie %q, want both empty", finalAuthorization, finalCookie)
	}
	if finalMetadata != "preserved" {
		t.Fatalf("non-sensitive redirect metadata = %q, want preserved", finalMetadata)
	}
	if string(result.Body) != "ok" { t.Fatalf("body = %q, want ok", result.Body) }
}

type testRoundTripperFunc func(*http.Request) (*http.Response, error)

func (f testRoundTripperFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func TestDowngradeAwareRoundTripperStripsCredentialsAtSendBoundary(t *testing.T) {
	state := &redirectDowngradeState{}
	state.mark()
	var sent *http.Request
	transport := &downgradeAwareRoundTripper{
		state: state,
		base: testRoundTripperFunc(func(req *http.Request) (*http.Response, error) {
			sent = req
			return &http.Response{
				StatusCode: http.StatusOK,
				Header: make(http.Header),
				Body: io.NopCloser(strings.NewReader("ok")),
				Request: req,
			}, nil
		}),
	}
	target, err := url.Parse("http://example.test/final")
	if err != nil { t.Fatal(err) }
	original := &http.Request{
		Method: http.MethodGet,
		URL: target,
		Header: http.Header{
			"Authorization": {"Bearer secret"},
			"Proxy-Authorization": {"Basic secret"},
			"Cookie": {"session=secret"},
			"Cookie2": {"legacy=secret"},
			"X-Request-Metadata": {"preserved"},
		},
	}
	response, err := transport.RoundTrip(original)
	if err != nil { t.Fatal(err) }
	if response == nil { t.Fatal("transport returned nil response") }
	_ = response.Body.Close()
	if sent == nil { t.Fatal("base transport did not receive a request") }
	for _, header := range []string{"Authorization", "Proxy-Authorization", "Cookie", "Cookie2"} {
		if got := sent.Header.Get(header); got != "" {
			t.Errorf("sent %s = %q, want stripped", header, got)
		}
		if got := original.Header.Get(header); got == "" {
			t.Errorf("original request %s was mutated", header)
		}
	}
	if got := sent.Header.Get("X-Request-Metadata"); got != "preserved" {
		t.Errorf("sent non-sensitive metadata = %q, want preserved", got)
	}
}

func TestHTTPResourceLoaderRedirectPolicyErrorStopsRedirect(t *testing.T) {
	var destinationHits atomic.Int32
	destination := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		destinationHits.Add(1)
		_, _ = io.WriteString(w, "unexpected destination")
	}))
	defer destination.Close()

	redirect := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, destination.URL+"/target", http.StatusFound)
	}))
	defer redirect.Close()

	policyErr := errors.New("caller rejected redirect")
	var policyCalls atomic.Int32
	client := redirect.Client()
	client.CheckRedirect = func(next *http.Request, via []*http.Request) error {
		policyCalls.Add(1)
		return policyErr
	}
	requestURL, err := url.Parse(redirect.URL + "/start")
	if err != nil {
		t.Fatal(err)
	}
	result, err := (&HTTPResourceLoader{Client: client}).Fetch(context.Background(), ResourceRequest{
		URL: requestURL,
		Kind: ResourceKindDocument,
	}, 128, NewResourceBudget(128))
	if !errors.Is(err, policyErr) {
		t.Fatalf("Fetch error = %v, want wrapped caller policy error %v", err, policyErr)
	}
	if result != nil {
		t.Fatalf("Fetch result = %#v, want nil after redirect policy rejection", result)
	}
	if got := policyCalls.Load(); got != 1 {
		t.Fatalf("redirect policy calls = %d, want 1", got)
	}
	if got := destinationHits.Load(); got != 0 {
		t.Fatalf("redirect destination hits = %d, want 0 after policy rejection", got)
	}
}

func TestHTTPResourceLoaderRedirectPolicyCanReturnUseLastResponse(t *testing.T) {
	var destinationHits int
	destination := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		destinationHits++
		_, _ = w.Write([]byte("unexpected destination"))
	}))
	defer destination.Close()

	redirect := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Location", destination.URL+"/target")
		w.WriteHeader(http.StatusFound)
		_, _ = w.Write([]byte("redirect response body"))
	}))
	defer redirect.Close()

	client := redirect.Client()
	client.CheckRedirect = func(next *http.Request, via []*http.Request) error {
		return http.ErrUseLastResponse
	}
	requestURL, err := url.Parse(redirect.URL + "/start")
	if err != nil { t.Fatal(err) }
	result, err := (&HTTPResourceLoader{Client: client}).Fetch(context.Background(), ResourceRequest{
		URL: requestURL,
		Kind: ResourceKindDocument,
		Header: http.Header{"Authorization": {"Bearer original"}},
	}, 128, NewResourceBudget(128))
	if err != nil { t.Fatal(err) }
	if destinationHits != 0 {
		t.Fatalf("redirect destination hits = %d, want 0 when CheckRedirect returns ErrUseLastResponse", destinationHits)
	}
	if result.StatusCode != http.StatusFound {
		t.Fatalf("status = %d, want %d", result.StatusCode, http.StatusFound)
	}
	if string(result.Body) != "redirect response body" {
		t.Fatalf("body = %q, want redirect response body", result.Body)
	}
	if result.Request.Header.Get("Authorization") != "Bearer original" {
		t.Fatalf("original request snapshot Authorization = %q, want original credential", result.Request.Header.Get("Authorization"))
	}
}

func TestHTTPResourceLoaderHTTPSDowngradeStripsSensitiveHeaders(t *testing.T) {
	var finalAuthorization, finalCookie, finalCustomHeader string
	final := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		finalAuthorization = r.Header.Get("Authorization")
		finalCookie = r.Header.Get("Cookie")
		finalCustomHeader = r.Header.Get("X-Redirect-Metadata")
		_, _ = w.Write([]byte("ok"))
	}))
	defer final.Close()

	var intermediateAuthorization, intermediateCookie string
	intermediate := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		intermediateAuthorization = r.Header.Get("Authorization")
		intermediateCookie = r.Header.Get("Cookie")
		http.Redirect(w, r, final.URL+"/final", http.StatusFound)
	}))
	defer intermediate.Close()

	redirect := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer secret" {
			t.Errorf("initial HTTPS Authorization = %q, want original credential", r.Header.Get("Authorization"))
		}
		if !strings.Contains(r.Header.Get("Cookie"), "session=secret") {
			t.Errorf("initial HTTPS Cookie = %q, want original cookie", r.Header.Get("Cookie"))
		}
		if !strings.Contains(r.Header.Get("Cookie"), "jar-session=secret") {
			t.Errorf("initial HTTPS CookieJar cookie = %q, want jar-session=secret", r.Header.Get("Cookie"))
		}
		http.Redirect(w, r, intermediate.URL+"/hop", http.StatusFound)
	}))
	defer redirect.Close()

	requestURL, err := url.Parse(redirect.URL + "/start")
	if err != nil { t.Fatal(err) }
	jar, err := cookiejar.New(nil)
	if err != nil { t.Fatal(err) }
	jarURL, err := url.Parse(redirect.URL)
	if err != nil { t.Fatal(err) }
	jar.SetCookies(jarURL, []*http.Cookie{{Name: "jar-session", Value: "secret", Path: "/"}})
	client := redirect.Client()
	client.Jar = jar
	result, err := (&HTTPResourceLoader{Client: client}).Fetch(context.Background(), ResourceRequest{
		URL: requestURL, Kind: ResourceKindDocument, Method: http.MethodGet,
		Header: http.Header{
			"Authorization": []string{"Bearer secret"},
			"Cookie": []string{"session=secret"},
			"X-Redirect-Metadata": []string{"preserved"},
		},
	}, 128, NewResourceBudget(128))
	if err != nil { t.Fatal(err) }
	if client.Jar != jar { t.Fatal("Fetch mutated the shared HTTP client CookieJar") }
	if intermediateAuthorization != "" { t.Fatalf("first downgraded HTTP Authorization = %q, want stripped", intermediateAuthorization) }
	if intermediateCookie != "" { t.Fatalf("first downgraded HTTP Cookie = %q, want stripped", intermediateCookie) }
	if finalAuthorization != "" { t.Fatalf("subsequent HTTP Authorization = %q, want stripped", finalAuthorization) }
	if finalCookie != "" { t.Fatalf("subsequent HTTP Cookie = %q, want stripped", finalCookie) }
	if finalCustomHeader != "preserved" { t.Fatalf("non-sensitive header = %q, want preserved", finalCustomHeader) }
	if result.Response == nil || result.Response.Request == nil { t.Fatal("final response request snapshot is missing") }
	for _, header := range []string{"Authorization", "Cookie"} {
		if got := result.Response.Request.Header.Get(header); got != "" {
			t.Errorf("final response request retained %s = %q", header, got)
		}
	}
	if got := result.Response.Request.Header.Get("X-Redirect-Metadata"); got != "preserved" {
		t.Errorf("final response request custom header = %q, want preserved", got)
	}
	if got := result.Request.Header.Get("Authorization"); got != "Bearer secret" {
		t.Errorf("original request snapshot Authorization = %q, want original credential", got)
	}
	if got := result.Request.Header.Get("Cookie"); got != "session=secret" {
		t.Errorf("original request snapshot Cookie = %q, want original cookie", got)
	}
}

func TestResourceHTTPResponseSnapshotUsesCanonicalResourceFields(t *testing.T) {
	requestURL, err := url.Parse("https://example.test/original.css")
	if err != nil { t.Fatal(err) }
	finalURL, err := url.Parse("https://cdn.example.test/final.css")
	if err != nil { t.Fatal(err) }
	staleURL, err := url.Parse("https://stale.example.test/wrong.css")
	if err != nil { t.Fatal(err) }
	resource := &ResourceResponse{
		Request: ResourceRequest{URL: requestURL, Method: http.MethodGet, Header: http.Header{"X-Request": []string{"canonical"}}},
		FinalURL: finalURL,
		StatusCode: http.StatusCreated,
		Header: http.Header{"X-Source": []string{"canonical"}},
		Body: []byte("canonical body"),
		Response: &http.Response{
			StatusCode: http.StatusInternalServerError,
			Header: http.Header{"X-Source": []string{"stale"}},
			Request: &http.Request{Method: http.MethodPost, URL: staleURL},
			Body: io.NopCloser(strings.NewReader("stale body")),
		},
	}

	snapshot := resourceHTTPResponseSnapshot(resource)
	if snapshot.StatusCode != http.StatusCreated { t.Errorf("status = %d, want %d", snapshot.StatusCode, http.StatusCreated) }
	if snapshot.Status != "201 Created" { t.Errorf("status text = %q, want %q", snapshot.Status, "201 Created") }
	if got := snapshot.Header.Get("X-Source"); got != "canonical" { t.Errorf("header = %q, want canonical", got) }
	if snapshot.Request == nil || snapshot.Request.URL == nil || snapshot.Request.URL.String() != finalURL.String() {
		t.Errorf("response request URL = %#v, want %s", snapshot.Request, finalURL)
	}
	if snapshot.Request.Method != http.MethodGet { t.Errorf("response request method = %q, want GET", snapshot.Request.Method) }
	if got := snapshot.Request.Header.Get("X-Request"); got != "canonical" { t.Errorf("request header = %q, want canonical", got) }
	body, err := io.ReadAll(snapshot.Body)
	if err != nil { t.Fatal(err) }
	if string(body) != "canonical body" { t.Errorf("snapshot body = %q, want canonical body", body) }
}

func TestHTTPResourceLoaderEnforcesResourceAndAggregateLimits(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte("1234567890")) }))
	defer server.Close()
	parsed, _ := url.Parse(server.URL)
	loader := &HTTPResourceLoader{Client: server.Client()}
	if _, err := loader.Fetch(context.Background(), ResourceRequest{URL: parsed, Kind: ResourceKindImage}, 5, nil); err == nil {
		t.Fatal("resource limit was not enforced")
	}
	budget := NewResourceBudget(5)
	if _, err := loader.Fetch(context.Background(), ResourceRequest{URL: parsed, Kind: ResourceKindImage}, 32, budget); err == nil {
		t.Fatal("aggregate budget was not enforced")
	}
	if budget.Used() > 5 { t.Fatalf("budget over-reserved: %d", budget.Used()) }
}



func TestHTTPResourceLoaderReservesOnlyAcceptedResponseChunks(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/exact":
			_, _ = w.Write([]byte("12345"))
		case "/oversized":
			_, _ = w.Write([]byte("123456"))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	loader := &HTTPResourceLoader{Client: server.Client()}
	for _, tc := range []struct {
		name string
		path string
		wantBody string
		wantErr bool
		wantUsed int64
	}{
		{name: "exact limit", path: "/exact", wantBody: "12345", wantUsed: 5},
		{name: "one byte over", path: "/oversized", wantErr: true, wantUsed: 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			resourceURL, err := url.Parse(server.URL + tc.path)
			if err != nil {
				t.Fatalf("parse resource URL: %v", err)
			}
			parent := NewResourceBudget(16)
			child := newChildResourceBudget(8, parent)
			response, fetchErr := loader.Fetch(context.Background(), ResourceRequest{
				URL: resourceURL, Kind: ResourceKindImage,
			}, 5, child)
			if tc.wantErr {
				if fetchErr == nil {
					t.Fatal("oversized response unexpectedly succeeded")
				}
				if response != nil {
					t.Fatalf("oversized response returned partial response: %#v", response)
				}
			} else {
				if fetchErr != nil {
					t.Fatalf("fetch exact-limit response: %v", fetchErr)
				}
				if response == nil || string(response.Body) != tc.wantBody {
					t.Fatalf("response body = %#v, want %q", response, tc.wantBody)
				}
			}
			if got := child.Used(); got != tc.wantUsed {
				t.Errorf("child budget used = %d, want %d", got, tc.wantUsed)
			}
			if got := parent.Used(); got != tc.wantUsed {
				t.Errorf("parent budget used = %d, want %d", got, tc.wantUsed)
			}
		})
	}
}


type resourceBodyNoProgress struct{}

func (resourceBodyNoProgress) Read([]byte) (int, error) { return 0, nil }
func (resourceBodyNoProgress) Close() error { return nil }

type resourceBodyDataAndEOF struct {
	data []byte
	done bool
	closed bool
}

func (r *resourceBodyDataAndEOF) Read(buffer []byte) (int, error) {
	if r.done {
		return 0, io.EOF
	}
	r.done = true
	return copy(buffer, r.data), io.EOF
}

func (r *resourceBodyDataAndEOF) Close() error { r.closed = true; return nil }

type resourceBodyChunks struct {
	chunks [][]byte
	next int
	closed bool
}

func (r *resourceBodyChunks) Read(buffer []byte) (int, error) {
	if r.next >= len(r.chunks) {
		return 0, io.EOF
	}
	n := copy(buffer, r.chunks[r.next])
	r.next++
	return n, nil
}

func (r *resourceBodyChunks) Close() error {
	r.closed = true
	return nil
}

type resourceBodyReadError struct {
	done bool
	closed bool
}

func (r *resourceBodyReadError) Read(buffer []byte) (int, error) {
	if r.done {
		return 0, io.EOF
	}
	r.done = true
	return copy(buffer, []byte("partial")), errors.New("injected response-body read failure")
}

func (r *resourceBodyReadError) Close() error { r.closed = true; return nil }



type cancelOnNoProgressReadCloser struct {
	cancel context.CancelFunc
	closed bool
}

func (r *cancelOnNoProgressReadCloser) Read([]byte) (int, error) {
	r.cancel()
	return 0, nil
}

func (r *cancelOnNoProgressReadCloser) Close() error {
	r.closed = true
	return nil
}


type cancelOnBodyDataEOF struct {
	data []byte
	cancel context.CancelFunc
	done bool
	closed bool
}

func (r *cancelOnBodyDataEOF) Read(buffer []byte) (int, error) {
	if r.done {
		return 0, io.EOF
	}
	r.done = true
	n := copy(buffer, r.data)
	r.cancel()
	return n, io.EOF
}

func (r *cancelOnBodyDataEOF) Close() error {
	r.closed = true
	return nil
}


type cancelOnBodyReadError struct {
	cancel context.CancelFunc
	done bool
	closed bool
}

func (r *cancelOnBodyReadError) Read(buffer []byte) (int, error) {
	if r.done { return 0, io.EOF }
	r.done = true
	n := copy(buffer, []byte("partial"))
	r.cancel()
	return n, errors.New("injected response-body read failure")
}

func (r *cancelOnBodyReadError) Close() error { r.closed = true; return nil }

// TestHTTPResourceLoaderChargesBytesReadBeforeBodyFailure verifies that
// response bytes consumed before a transport body error remain charged to
// both the resource-class budget and every navigation ancestor.

// TestHTTPResourceLoaderPrefersCancellationOverConcurrentBodyReadFailure
// verifies cancellation wins when a body reader returns a transport error
// after the request context has been canceled, without refunding consumed bytes.


func TestHTTPResourceLoaderPrefersCancellationOverNoProgress(t *testing.T) {
	requestURL, err := url.Parse("https://example.test/canceled-no-progress")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	body := &cancelOnNoProgressReadCloser{cancel: cancel}
	loader := &HTTPResourceLoader{Client: &http.Client{
		Transport: resourceRoundTripperFunc(func(request *http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     make(http.Header),
				Body:       body,
				Request:    request,
			}, nil
		}),
	}}
	budget := NewResourceBudget(32)
	response, fetchErr := loader.Fetch(ctx, ResourceRequest{
		URL: requestURL, Kind: ResourceKindStylesheet,
	}, 16, budget)
	if !errors.Is(fetchErr, context.Canceled) {
		t.Fatalf("fetch error = %v, want context.Canceled to take precedence over io.ErrNoProgress", fetchErr)
	}
	if response != nil {
		t.Fatalf("canceled no-progress read returned response: %#v", response)
	}
	if !body.closed {
		t.Fatal("HTTP response body was not closed after cancellation")
	}
	if got := budget.Used(); got != 0 {
		t.Errorf("budget used = %d, want 0 because no response bytes were consumed", got)
	}
}


func TestHTTPResourceLoaderPreservesAccountingWhenCanceledWithDataAndEOF(t *testing.T) {
	requestURL, err := url.Parse("https://example.test/canceled-data-and-eof")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	const data = "partial"
	body := &cancelOnBodyDataEOF{data: []byte(data), cancel: cancel}
	loader := &HTTPResourceLoader{Client: &http.Client{
		Transport: resourceRoundTripperFunc(func(request *http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     make(http.Header),
				Body:       body,
				Request:    request,
			}, nil
		}),
	}}
	navigation := NewResourceBudget(32)
	resourceClass := newChildResourceBudget(16, navigation)
	response, fetchErr := loader.Fetch(ctx, ResourceRequest{
		URL: requestURL, Kind: ResourceKindStylesheet,
	}, 16, resourceClass)
	if !errors.Is(fetchErr, context.Canceled) {
		t.Fatalf("fetch error = %v, want context.Canceled to take precedence over EOF", fetchErr)
	}
	if response != nil {
		t.Fatalf("canceled data-and-EOF read returned response: %#v", response)
	}
	if !body.closed {
		t.Fatal("HTTP response body was not closed after cancellation")
	}
	wantUsed := int64(len(data))
	if got := resourceClass.Used(); got != wantUsed {
		t.Errorf("resource-class budget used = %d, want consumed bytes %d", got, wantUsed)
	}
	if got := navigation.Used(); got != wantUsed {
		t.Errorf("navigation budget used = %d, want consumed bytes %d", got, wantUsed)
	}
}


func TestHTTPResourceLoaderPrefersCancellationOverConcurrentBodyReadFailure(t *testing.T) {
	requestURL, err := url.Parse("https://example.test/canceled-read")
	if err != nil { t.Fatal(err) }
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	body := &cancelOnBodyReadError{cancel: cancel}
	loader := &HTTPResourceLoader{Client: &http.Client{
		Transport: resourceRoundTripperFunc(func(request *http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode: http.StatusOK,
				Header: make(http.Header),
				Body: body,
				Request: request,
			}, nil
		}),
	}}
	budget := NewResourceBudget(32)
	response, fetchErr := loader.Fetch(ctx, ResourceRequest{
		URL: requestURL, Kind: ResourceKindStylesheet,
	}, 16, budget)
	if response != nil { t.Fatalf("response = %#v, want nil after cancellation", response) }
	if !body.closed { t.Fatal("HTTP response body was not closed after cancellation") }
	if !errors.Is(fetchErr, context.Canceled) {
		t.Fatalf("fetch error = %v, want context.Canceled to take precedence over body read error", fetchErr)
	}
	if got, want := budget.Used(), int64(len("partial")); got != want {
		t.Fatalf("budget used = %d, want consumed bytes %d", got, want)
	}
}

// TestHTTPResourceLoaderAcceptsDataReturnedWithEOF verifies the legal
// io.Reader behavior of returning the final bytes and io.EOF in one Read call.
// TestHTTPResourceLoaderRejectsResponseBodyWithoutProgress ensures a
// broken body reader cannot make Fetch spin forever or publish a partial result.
func TestHTTPResourceLoaderRejectsResponseBodyWithoutProgress(t *testing.T) {
	requestURL, err := url.Parse("https://example.test/no-progress")
	if err != nil {
		t.Fatal(err)
	}
	loader := &HTTPResourceLoader{Client: &http.Client{
		Transport: resourceRoundTripperFunc(func(request *http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode: http.StatusOK,
				Header: make(http.Header),
				Body: resourceBodyNoProgress{},
				Request: request,
			}, nil
		}),
	}}
	navigation := NewResourceBudget(64)
	resourceClass := newChildResourceBudget(32, navigation)
	response, fetchErr := loader.Fetch(context.Background(), ResourceRequest{
		URL: requestURL, Kind: ResourceKindImage,
	}, 32, resourceClass)
	if !errors.Is(fetchErr, io.ErrNoProgress) {
		t.Fatalf("fetch error = %v, want io.ErrNoProgress", fetchErr)
	}
	if response != nil {
		t.Fatalf("fetch returned response %#v after a body read made no progress", response)
	}
	if got := resourceClass.Used(); got != 0 {
		t.Errorf("resource-class budget used = %d, want 0", got)
	}
	if got := navigation.Used(); got != 0 {
		t.Errorf("navigation budget used = %d, want 0", got)
	}
}

func TestHTTPResourceLoaderAcceptsDataReturnedWithEOF(t *testing.T) {
	requestURL, err := url.Parse("https://example.test/data-and-eof")
	if err != nil {
		t.Fatal(err)
	}
	const body = "complete in one read"
	loader := &HTTPResourceLoader{Client: &http.Client{
		Transport: resourceRoundTripperFunc(func(request *http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode: http.StatusOK,
				Header: make(http.Header),
				Body: &resourceBodyDataAndEOF{data: []byte(body)},
				Request: request,
			}, nil
		}),
	}}
	navigation := NewResourceBudget(64)
	resourceClass := newChildResourceBudget(32, navigation)
	response, fetchErr := loader.Fetch(context.Background(), ResourceRequest{
		URL: requestURL, Kind: ResourceKindStylesheet,
	}, 32, resourceClass)
	if fetchErr != nil {
		t.Fatalf("fetch body returned with EOF: %v", fetchErr)
	}
	if response == nil || string(response.Body) != body {
		t.Fatalf("response body = %#v, want %q", response, body)
	}
	wantUsed := int64(len(body))
	if got := resourceClass.Used(); got != wantUsed {
		t.Errorf("resource-class budget used = %d, want %d", got, wantUsed)
	}
	if got := navigation.Used(); got != wantUsed {
		t.Errorf("navigation budget used = %d, want %d", got, wantUsed)
	}
}



func TestHTTPResourceLoaderAcceptsDataAndEOFAtExactBudgetLimits(t *testing.T) {
	requestURL, err := url.Parse("https://example.test/exact-budget-data-and-eof")
	if err != nil {
		t.Fatal(err)
	}
	const bodyData = "12345"
	body := &resourceBodyDataAndEOF{data: []byte(bodyData)}
	loader := &HTTPResourceLoader{Client: &http.Client{
		Transport: resourceRoundTripperFunc(func(request *http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     make(http.Header),
				Body:       body,
				Request:    request,
			}, nil
		}),
	}}
	navigation := NewResourceBudget(int64(len(bodyData)))
	resourceClass := newChildResourceBudget(int64(len(bodyData)), navigation)
	response, fetchErr := loader.Fetch(context.Background(), ResourceRequest{
		URL: requestURL, Kind: ResourceKindImage,
	}, int64(len(bodyData)), resourceClass)
	if fetchErr != nil {
		t.Fatalf("fetch at exact response and budget limits: %v", fetchErr)
	}
	if response == nil || string(response.Body) != bodyData {
		t.Fatalf("response = %#v, want complete body %q", response, bodyData)
	}
	if !body.closed {
		t.Fatal("HTTP response body was not closed after successful data-and-EOF read")
	}
	wantUsed := int64(len(bodyData))
	if got := resourceClass.Used(); got != wantUsed {
		t.Errorf("resource-class budget used = %d, want exact limit %d", got, wantUsed)
	}
	if got := navigation.Used(); got != wantUsed {
		t.Errorf("navigation budget used = %d, want exact limit %d", got, wantUsed)
	}
}

func TestHTTPResourceLoaderRejectsOversizedDataReturnedWithEOF(t *testing.T) {
	requestURL, err := url.Parse("https://example.test/oversized-data-and-eof")
	if err != nil {
		t.Fatal(err)
	}
	body := &resourceBodyDataAndEOF{data: []byte("12345")}
	loader := &HTTPResourceLoader{Client: &http.Client{
		Transport: resourceRoundTripperFunc(func(request *http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     make(http.Header),
				Body:       body,
				Request:    request,
			}, nil
		}),
	}}
	navigation := NewResourceBudget(32)
	resourceClass := newChildResourceBudget(16, navigation)
	response, fetchErr := loader.Fetch(context.Background(), ResourceRequest{
		URL: requestURL, Kind: ResourceKindImage,
	}, 4, resourceClass)
	if !errors.Is(fetchErr, errResourceBudgetExceeded) {
		t.Fatalf("fetch error = %v, want response-size limit error despite simultaneous EOF", fetchErr)
	}
	if response != nil {
		t.Fatalf("oversized data-and-EOF read returned partial response: %#v", response)
	}
	if !body.closed {
		t.Fatal("HTTP response body was not closed after oversized data-and-EOF read")
	}
	if got := resourceClass.Used(); got != 0 {
		t.Errorf("resource-class budget used = %d, want 0", got)
	}
	if got := navigation.Used(); got != 0 {
		t.Errorf("navigation budget used = %d, want 0", got)
	}
}

func TestHTTPResourceLoaderClosesBodyAndPreservesBudgetOnResponseSizeLimit(t *testing.T) {
	requestURL, err := url.Parse("https://example.test/oversized")
	if err != nil {
		t.Fatal(err)
	}
	body := &resourceBodyChunks{chunks: [][]byte{[]byte("1234"), []byte("56")}}
	loader := &HTTPResourceLoader{Client: &http.Client{
		Transport: resourceRoundTripperFunc(func(request *http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode: http.StatusOK,
				Header: make(http.Header),
				Body: body,
				Request: request,
			}, nil
		}),
	}}
	navigation := NewResourceBudget(32)
	resourceClass := newChildResourceBudget(16, navigation)
	response, fetchErr := loader.Fetch(context.Background(), ResourceRequest{
		URL: requestURL, Kind: ResourceKindImage,
	}, 4, resourceClass)
	if !errors.Is(fetchErr, errResourceBudgetExceeded) {
		t.Fatalf("fetch error = %v, want response-size limit error", fetchErr)
	}
	if response != nil {
		t.Fatalf("oversized fetch returned partial response: %#v", response)
	}
	if !body.closed {
		t.Fatal("HTTP response body was not closed after response-size rejection")
	}
	if got, want := resourceClass.Used(), int64(4); got != want {
		t.Errorf("resource-class budget used = %d, want bytes consumed before oversized chunk %d", got, want)
	}
	if got, want := navigation.Used(), int64(4); got != want {
		t.Errorf("navigation budget used = %d, want bytes consumed before oversized chunk %d", got, want)
	}
}


func TestHTTPResourceLoaderClosesBodyWhenFirstChunkExceedsResponseLimit(t *testing.T) {
	requestURL, err := url.Parse("https://example.test/initial-oversized")
	if err != nil {
		t.Fatal(err)
	}
	body := &resourceBodyChunks{chunks: [][]byte{[]byte("12345")}}
	loader := &HTTPResourceLoader{Client: &http.Client{
		Transport: resourceRoundTripperFunc(func(request *http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     make(http.Header),
				Body:       body,
				Request:    request,
			}, nil
		}),
	}}
	navigation := NewResourceBudget(32)
	resourceClass := newChildResourceBudget(16, navigation)
	response, fetchErr := loader.Fetch(context.Background(), ResourceRequest{
		URL: requestURL, Kind: ResourceKindImage,
	}, 4, resourceClass)
	if !errors.Is(fetchErr, errResourceBudgetExceeded) {
		t.Fatalf("fetch error = %v, want response-size limit error", fetchErr)
	}
	if response != nil {
		t.Fatalf("initial oversized fetch returned partial response: %#v", response)
	}
	if !body.closed {
		t.Fatal("HTTP response body was not closed after initial response-size rejection")
	}
	if got := resourceClass.Used(); got != 0 {
		t.Errorf("resource-class budget used = %d, want 0 for rejected first chunk", got)
	}
	if got := navigation.Used(); got != 0 {
		t.Errorf("navigation budget used = %d, want 0 for rejected first chunk", got)
	}
}


func TestHTTPResourceLoaderPrioritizesResponseLimitWhenReadReturnsDataAndError(t *testing.T) {
	requestURL, err := url.Parse("https://example.test/oversized-read-error")
	if err != nil {
		t.Fatal(err)
	}
	body := &resourceBodyReadError{}
	loader := &HTTPResourceLoader{Client: &http.Client{
		Transport: resourceRoundTripperFunc(func(request *http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     make(http.Header),
				Body:       body,
				Request:    request,
			}, nil
		}),
	}}
	navigation := NewResourceBudget(32)
	resourceClass := newChildResourceBudget(16, navigation)
	response, fetchErr := loader.Fetch(context.Background(), ResourceRequest{
		URL: requestURL, Kind: ResourceKindStylesheet,
	}, 4, resourceClass)
	if !errors.Is(fetchErr, errResourceBudgetExceeded) {
		t.Fatalf("fetch error = %v, want response-size limit error to take precedence over body read error", fetchErr)
	}
	if response != nil {
		t.Fatalf("oversized read returned partial response: %#v", response)
	}
	if !body.closed {
		t.Fatal("HTTP response body was not closed after oversized read with an error")
	}
	if got := resourceClass.Used(); got != 0 {
		t.Errorf("resource-class budget used = %d, want 0 for rejected read", got)
	}
	if got := navigation.Used(); got != 0 {
		t.Errorf("navigation budget used = %d, want 0 for rejected read", got)
	}
}


func TestHTTPResourceLoaderPrioritizesBudgetRejectionWhenReadReturnsDataAndError(t *testing.T) {
	requestURL, err := url.Parse("https://example.test/budget-read-error")
	if err != nil {
		t.Fatal(err)
	}
	body := &resourceBodyReadError{}
	loader := &HTTPResourceLoader{Client: &http.Client{
		Transport: resourceRoundTripperFunc(func(request *http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     make(http.Header),
				Body:       body,
				Request:    request,
			}, nil
		}),
	}}
	navigation := NewResourceBudget(16)
	resourceClass := newChildResourceBudget(4, navigation)
	response, fetchErr := loader.Fetch(context.Background(), ResourceRequest{
		URL: requestURL, Kind: ResourceKindStylesheet,
	}, 16, resourceClass)
	if !errors.Is(fetchErr, errResourceBudgetExceeded) {
		t.Fatalf("fetch error = %v, want budget error to take precedence over body read error", fetchErr)
	}
	if response != nil {
		t.Fatalf("budget-rejected read returned partial response: %#v", response)
	}
	if !body.closed {
		t.Fatal("HTTP response body was not closed after budget rejection")
	}
	if got := resourceClass.Used(); got != 0 {
		t.Errorf("resource-class budget used = %d, want 0 after atomic reservation rejection", got)
	}
	if got := navigation.Used(); got != 0 {
		t.Errorf("navigation budget used = %d, want 0 after atomic reservation rejection", got)
	}
}


func TestHTTPResourceLoaderPrioritizesBudgetRejectionWhenReadReturnsDataAndEOF(t *testing.T) {
	requestURL, err := url.Parse("https://example.test/budget-data-and-eof")
	if err != nil {
		t.Fatal(err)
	}
	body := &resourceBodyDataAndEOF{data: []byte("12345")}
	loader := &HTTPResourceLoader{Client: &http.Client{
		Transport: resourceRoundTripperFunc(func(request *http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     make(http.Header),
				Body:       body,
				Request:    request,
			}, nil
		}),
	}}
	navigation := NewResourceBudget(16)
	resourceClass := newChildResourceBudget(4, navigation)
	response, fetchErr := loader.Fetch(context.Background(), ResourceRequest{
		URL: requestURL, Kind: ResourceKindImage,
	}, 16, resourceClass)
	if !errors.Is(fetchErr, errResourceBudgetExceeded) {
		t.Fatalf("fetch error = %v, want budget error to take precedence over EOF", fetchErr)
	}
	if response != nil {
		t.Fatalf("budget-rejected data-and-EOF read returned partial response: %#v", response)
	}
	if !body.closed {
		t.Fatal("HTTP response body was not closed after budget rejection")
	}
	if got := resourceClass.Used(); got != 0 {
		t.Errorf("resource-class budget used = %d, want 0 after atomic reservation rejection", got)
	}
	if got := navigation.Used(); got != 0 {
		t.Errorf("navigation budget used = %d, want 0 after atomic reservation rejection", got)
	}
}

func TestHTTPResourceLoaderChargesBytesReadBeforeBodyFailure(t *testing.T) {
	requestURL, err := url.Parse("https://example.test/partial")
	if err != nil {
		t.Fatal(err)
	}
	body := &resourceBodyReadError{}
	loader := &HTTPResourceLoader{Client: &http.Client{
		Transport: resourceRoundTripperFunc(func(request *http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode: http.StatusOK,
				Header: make(http.Header),
				Body: body,
				Request: request,
			}, nil
		}),
	}}
	navigation := NewResourceBudget(32)
	resourceClass := newChildResourceBudget(16, navigation)
	_, fetchErr := loader.Fetch(context.Background(), ResourceRequest{
		URL: requestURL, Kind: ResourceKindStylesheet,
	}, 16, resourceClass)
	if fetchErr == nil || !strings.Contains(fetchErr.Error(), "injected response-body read failure") {
		t.Fatalf("fetch error = %v, want injected body read failure", fetchErr)
	}
	if !body.closed {
		t.Error("HTTP response body was not closed after a read failure")
	}
	const consumed = int64(len("partial"))
	if got := resourceClass.Used(); got != consumed {
		t.Errorf("resource-class budget used = %d, want consumed bytes %d", got, consumed)
	}
	if got := navigation.Used(); got != consumed {
		t.Errorf("navigation budget used = %d, want consumed bytes %d", got, consumed)
	}
}

func TestHTTPResourceLoaderHonorsCancellation(t *testing.T) {
	started := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		close(started)
		<-r.Context().Done()
	}))
	defer server.Close()
	parsed, _ := url.Parse(server.URL)
	ctx, cancel := context.WithCancel(context.Background())
	loader := &HTTPResourceLoader{Client: server.Client()}
	done := make(chan error, 1)
	go func() {
		_, err := loader.Fetch(ctx, ResourceRequest{URL: parsed, Kind: ResourceKindMedia}, 64, nil)
		done <- err
	}()
	<-started
	cancel()
	if err := <-done; err == nil { t.Fatal("canceled resource fetch returned nil error") }
}

func TestNavigationCandidateOwnsCancelableContext(t *testing.T) {
	candidate, err := newNavigationCandidate(context.Background(), 42)
	if err != nil { t.Fatal(err) }
	candidate.close()
	if candidate.ctx.Err() == nil { t.Fatal("candidate close did not cancel its context") }
}


// TestResourceBudgetConcurrentReservationsStayWithinLimit protects the
// aggregate navigation cap when independent resource fetches reserve bytes
// concurrently.
func TestChildResourceBudgetEnforcesLocalAndNavigationLimitsConcurrently(t *testing.T) {
	parent := NewResourceBudget(20)
	child := newChildResourceBudget(17, parent)
	const workers = 256
	var wg sync.WaitGroup
	var mu sync.Mutex
	acceptedChild, acceptedParent := 0, 0
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(childReservation bool) {
			defer wg.Done()
			budget := parent
			if childReservation { budget = child }
			if budget.Reserve(1) {
				mu.Lock()
				if childReservation { acceptedChild++ } else { acceptedParent++ }
				mu.Unlock()
			}
		}(i%2 == 0)
	}
	wg.Wait()
	if acceptedChild > 17 { t.Fatalf("child reservations = %d, exceed local limit 17", acceptedChild) }
	if acceptedChild+acceptedParent != 20 {
		t.Fatalf("accepted child/parent reservations = %d/%d, want aggregate 20", acceptedChild, acceptedParent)
	}
	if got := child.Used(); got != int64(acceptedChild) {
		t.Fatalf("child used = %d, want %d", got, acceptedChild)
	}
	if got := parent.Used(); got != 20 { t.Fatalf("parent used = %d, want 20", got) }
	if child.Reserve(1) { t.Fatal("child accepted bytes beyond its local or parent limit") }
	if parent.Reserve(1) { t.Fatal("parent accepted bytes beyond navigation limit") }
	// A parent rejection must not publish usage in the child budget.
	limitedParent := NewResourceBudget(2)
	limitedChild := newChildResourceBudget(5, limitedParent)
	if !limitedChild.Reserve(2) { t.Fatal("child reservation within parent limit failed") }
	if limitedChild.Reserve(1) { t.Fatal("child accepted reservation rejected by parent") }
	if got := limitedChild.Used(); got != 2 { t.Fatalf("child usage after parent rejection = %d, want 2", got) }
	if got := limitedParent.Used(); got != 2 { t.Fatalf("parent usage after rejected reservation = %d, want 2", got) }
}



// TestResourceBudgetRejectsNegativeReservations verifies invalid negative
// byte counts cannot reduce usage in a budget or any of its ancestors.
// TestNestedSiblingResourceBudgetsShareEveryAncestorLimit verifies that
// concurrent reservations from sibling leaf budgets are charged atomically
// against both their shared resource-class budget and the navigation budget.
func TestNestedSiblingResourceBudgetsShareEveryAncestorLimit(t *testing.T) {
	for _, tc := range []struct {
		name string
		navigationLimit int64
		resourceClassLimit int64
		wantAccepted int64
	}{
		{name: "navigation ancestor limit", navigationLimit: 37, resourceClassLimit: 41, wantAccepted: 37},
		{name: "resource class ancestor limit", navigationLimit: 43, resourceClassLimit: 29, wantAccepted: 29},
	} {
		t.Run(tc.name, func(t *testing.T) {
			navigation := NewResourceBudget(tc.navigationLimit)
			resourceClass := newChildResourceBudget(tc.resourceClassLimit, navigation)
			leaves := []*ResourceBudget{
				newChildResourceBudget(40, resourceClass),
				newChildResourceBudget(40, resourceClass),
			}

			const workersPerLeaf = 64
			var wg sync.WaitGroup
			var accepted atomic.Int64
			for _, leaf := range leaves {
				for range workersPerLeaf {
					wg.Add(1)
					go func(budget *ResourceBudget) {
						defer wg.Done()
						if budget.Reserve(1) {
							accepted.Add(1)
						}
					}(leaf)
				}
			}
			wg.Wait()

			if got := accepted.Load(); got != tc.wantAccepted {
				t.Fatalf("accepted leaf reservations = %d, want shared ancestor limit %d", got, tc.wantAccepted)
			}
			var leafUsage int64
			for i, leaf := range leaves {
				used := leaf.Used()
				if used > 40 {
					t.Errorf("leaf %d usage = %d, exceeds local limit 40", i, used)
				}
				leafUsage += used
				if leaf.Reserve(1) {
					t.Errorf("leaf %d accepted reservation after shared ancestor exhaustion", i)
				}
			}
			if leafUsage != tc.wantAccepted {
				t.Errorf("sum of leaf usage = %d, want %d", leafUsage, tc.wantAccepted)
			}
			if got := resourceClass.Used(); got != tc.wantAccepted {
				t.Errorf("resource-class usage = %d, want %d", got, tc.wantAccepted)
			}
			if got := navigation.Used(); got != tc.wantAccepted {
				t.Errorf("navigation usage = %d, want %d", got, tc.wantAccepted)
			}
		})
	}
}

func TestResourceBudgetRejectsNegativeReservations(t *testing.T) {
	navigation := NewResourceBudget(32)
	resourceClass := newChildResourceBudget(24, navigation)

	for _, budget := range []*ResourceBudget{navigation, resourceClass} {
		if budget.Reserve(-1) {
			t.Fatal("budget accepted a negative reservation")
		}
		if budget.Reserve(-32) {
			t.Fatal("budget accepted a large negative reservation")
		}
		if !budget.Reserve(0) {
			t.Fatal("budget rejected a zero-byte reservation")
		}
	}

	if got := resourceClass.Used(); got != 0 {
		t.Fatalf("resource-class usage after invalid reservations = %d, want 0", got)
	}
	if got := navigation.Used(); got != 0 {
		t.Fatalf("navigation usage after invalid reservations = %d, want 0", got)
	}
}



func TestResourceBudgetNonPositiveLimitsAreUnlimited(t *testing.T) {
	for _, limit := range []int64{0, -1, -64} {
		t.Run(fmt.Sprintf("limit_%d", limit), func(t *testing.T) {
			budget := NewResourceBudget(limit)
			if !budget.Reserve(17) {
				t.Fatalf("budget with limit %d rejected a positive reservation", limit)
			}
			if got := budget.Used(); got != 17 {
				t.Errorf("usage = %d, want 17", got)
			}
			if !budget.Reserve(0) {
				t.Error("unlimited budget rejected a zero-byte reservation")
			}
			if got := budget.Used(); got != 17 {
				t.Errorf("usage after zero-byte reservation = %d, want 17", got)
			}
		})
	}

	// An unlimited child still participates in every ancestor's finite ceiling.
	parent := NewResourceBudget(23)
	child := newChildResourceBudget(0, parent)
	if !child.Reserve(23) {
		t.Fatal("unlimited child rejected a reservation within its parent's limit")
	}
	if child.Reserve(1) {
		t.Fatal("unlimited child bypassed its parent's finite limit")
	}
	if got := child.Used(); got != 23 {
		t.Errorf("child usage after parent rejection = %d, want 23", got)
	}
	if got := parent.Used(); got != 23 {
		t.Errorf("parent usage = %d, want 23", got)
	}

	// A negative local ceiling is unlimited too, but arithmetic overflow is not.
	const maxInt64 = int64(^uint64(0) >> 1)
	unlimited := NewResourceBudget(-1)
	if !unlimited.Reserve(maxInt64) {
		t.Fatal("unlimited budget rejected the largest representable reservation")
	}
	if unlimited.Reserve(1) {
		t.Fatal("unlimited budget accepted a reservation that overflows usage")
	}
	if got := unlimited.Used(); got != maxInt64 {
		t.Errorf("usage after overflow rejection = %d, want %d", got, maxInt64)
	}
}


func TestResourceBudgetConcurrentUnlimitedChildrenShareFiniteAncestor(t *testing.T) {
	const rootLimit int64 = 257
	const workersPerLeaf = 128
	root := NewResourceBudget(rootLimit)
	localLimits := []int64{0, -1, -64, 0}
	branches := make([]*ResourceBudget, len(localLimits))
	leaves := make([]*ResourceBudget, len(localLimits))
	for i, limit := range localLimits {
		branches[i] = newChildResourceBudget(limit, root)
		leaves[i] = newChildResourceBudget(-1, branches[i])
	}

	var wg sync.WaitGroup
	var accepted atomic.Int64
	for _, leaf := range leaves {
		for range workersPerLeaf {
			wg.Add(1)
			go func(budget *ResourceBudget) {
				defer wg.Done()
				if budget.Reserve(1) {
					accepted.Add(1)
				}
			}(leaf)
		}
	}
	wg.Wait()

	if got := accepted.Load(); got != rootLimit {
		t.Fatalf("accepted reservations = %d, want finite root capacity %d", got, rootLimit)
	}
	var totalLeafUsage int64
	for i, leaf := range leaves {
		used := leaf.Used()
		totalLeafUsage += used
		if got := branches[i].Used(); got != used {
			t.Errorf("branch %d usage = %d, want leaf usage %d", i, got, used)
		}
		if leaf.Reserve(1) {
			t.Errorf("leaf %d bypassed the exhausted finite root", i)
		}
	}
	if totalLeafUsage != rootLimit {
		t.Errorf("sum of leaf usage = %d, want %d", totalLeafUsage, rootLimit)
	}
	if got := root.Used(); got != rootLimit {
		t.Errorf("root usage = %d, want %d", got, rootLimit)
	}
}

func TestResourceBudgetNestedOverflowRejectionDoesNotPartiallyChargeDescendants(t *testing.T) {
	const maxInt64 = int64(^uint64(0) >> 1)

	t.Run("leaf overflow", func(t *testing.T) {
		root := NewResourceBudget(0)
		parent := newChildResourceBudget(0, root)
		leaf := newChildResourceBudget(0, parent)
		if !leaf.Reserve(maxInt64) {
			t.Fatal("initial maximum reservation failed")
		}
		if leaf.Reserve(1) {
			t.Fatal("leaf accepted an overflowing reservation")
		}
		for name, budget := range map[string]*ResourceBudget{
			"root": root, "parent": parent, "leaf": leaf,
		} {
			if got := budget.Used(); got != maxInt64 {
				t.Errorf("%s usage after rejected overflow = %d, want %d", name, got, maxInt64)
			}
		}
	})

	t.Run("intermediate overflow", func(t *testing.T) {
		root := NewResourceBudget(0)
		parent := newChildResourceBudget(0, root)
		leaf := newChildResourceBudget(0, parent)
		if !parent.Reserve(maxInt64) {
			t.Fatal("initial intermediate maximum reservation failed")
		}
		if leaf.Reserve(1) {
			t.Fatal("leaf reservation succeeded after intermediate overflow")
		}
		if got := leaf.Used(); got != 0 {
			t.Errorf("leaf usage after intermediate rejection = %d, want 0", got)
		}
		if got := parent.Used(); got != maxInt64 {
			t.Errorf("parent usage after rejected descendant reservation = %d, want %d", got, maxInt64)
		}
		if got := root.Used(); got != maxInt64 {
			t.Errorf("root usage after rejected descendant reservation = %d, want %d", got, maxInt64)
		}
	})

	t.Run("root overflow", func(t *testing.T) {
		root := NewResourceBudget(0)
		parent := newChildResourceBudget(0, root)
		leaf := newChildResourceBudget(0, parent)
		if !root.Reserve(maxInt64) {
			t.Fatal("initial root maximum reservation failed")
		}
		if leaf.Reserve(1) {
			t.Fatal("leaf reservation succeeded after root overflow")
		}
		if got := leaf.Used(); got != 0 {
			t.Errorf("leaf usage after root rejection = %d, want 0", got)
		}
		if got := parent.Used(); got != 0 {
			t.Errorf("parent usage after root rejection = %d, want 0", got)
		}
		if got := root.Used(); got != maxInt64 {
			t.Errorf("root usage after rejected descendant reservation = %d, want %d", got, maxInt64)
		}
	})
}

func TestResourceBudgetRejectsUsageOverflow(t *testing.T) {
	unlimited := NewResourceBudget(0)
	maxInt64 := int64(^uint64(0) >> 1)
	if !unlimited.Reserve(maxInt64) {
		t.Fatal("unlimited budget rejected the largest representable reservation")
	}
	if unlimited.Reserve(1) {
		t.Fatal("unlimited budget accepted a reservation that would overflow int64 usage")
	}
	if got := unlimited.Used(); got != maxInt64 {
		t.Fatalf("usage after rejected overflow = %d, want %d", got, maxInt64)
	}

	parent := NewResourceBudget(0)
	child := newChildResourceBudget(0, parent)
	if !child.Reserve(maxInt64) {
		t.Fatal("nested unlimited budget rejected the largest representable reservation")
	}
	if child.Reserve(1) {
		t.Fatal("nested unlimited budget accepted an overflowing reservation")
	}
	if got := child.Used(); got != maxInt64 {
		t.Errorf("child usage after rejected overflow = %d, want %d", got, maxInt64)
	}
	if got := parent.Used(); got != maxInt64 {
		t.Errorf("parent usage after rejected overflow = %d, want %d", got, maxInt64)
	}
}

// TestNestedChildResourceBudgetsAccountForEveryAncestor verifies reservations
// in a nested resource class are charged to every enclosing budget and that an
// ancestor rejection does not partially update descendants.
func TestNestedChildResourceBudgetsAccountForEveryAncestor(t *testing.T) {
	navigation := NewResourceBudget(12)
	resourceClass := newChildResourceBudget(10, navigation)
	nestedResource := newChildResourceBudget(8, resourceClass)

	if !nestedResource.Reserve(7) {
		t.Fatal("nested reservation within all ancestor limits failed")
	}
	if got := nestedResource.Used(); got != 7 {
		t.Errorf("nested usage = %d, want 7", got)
	}
	if got := resourceClass.Used(); got != 7 {
		t.Errorf("resource-class usage = %d, want 7", got)
	}
	if got := navigation.Used(); got != 7 {
		t.Errorf("navigation usage = %d, want 7", got)
	}

	// The intermediate class has only three bytes left, even though the
	// navigation budget has five. Rejection must not charge any ancestor.
	if nestedResource.Reserve(4) {
		t.Fatal("nested reservation exceeded the intermediate resource-class limit")
	}
	if got := nestedResource.Used(); got != 7 {
		t.Errorf("nested usage after rejected reservation = %d, want 7", got)
	}
	if got := resourceClass.Used(); got != 7 {
		t.Errorf("resource-class usage after rejected reservation = %d, want 7", got)
	}
	if got := navigation.Used(); got != 7 {
		t.Errorf("navigation usage after rejected reservation = %d, want 7", got)
	}

	// A fresh intermediate budget reaches the navigation limit first; its
	// rejection must likewise leave the nested budget unchanged.
	otherClass := newChildResourceBudget(10, navigation)
	otherNested := newChildResourceBudget(10, otherClass)
	if !otherNested.Reserve(5) {
		t.Fatal("second nested reservation within remaining navigation budget failed")
	}
	if otherNested.Reserve(1) {
		t.Fatal("nested reservation exceeded the navigation ancestor limit")
	}
	if got := otherNested.Used(); got != 5 {
		t.Errorf("second nested usage after navigation rejection = %d, want 5", got)
	}
	if got := otherClass.Used(); got != 5 {
		t.Errorf("second resource-class usage after navigation rejection = %d, want 5", got)
	}
	if got := navigation.Used(); got != 12 {
		t.Errorf("navigation usage after second reservation = %d, want 12", got)
	}
}


func TestResourceBudgetConcurrentReservationsStayWithinLimit(t *testing.T) {
	const limit = int64(17)
	const workers = 128
	budget := NewResourceBudget(limit)
	var wg sync.WaitGroup
	var mu sync.Mutex
	accepted := int64(0)
	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if budget.Reserve(1) {
				mu.Lock()
				accepted++
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	if accepted != limit {
		t.Fatalf("successful reservations = %d, want %d", accepted, limit)
	}
	if got := budget.Used(); got != limit {
		t.Fatalf("budget used = %d, want exactly %d", got, limit)
	}
	if budget.Reserve(1) {
		t.Fatal("reservation beyond aggregate limit succeeded")
	}
	if got := budget.Used(); got != limit {
		t.Fatalf("budget changed after rejected reservation: %d", got)
	}
}



// TestSiblingChildResourceBudgetsShareTheNavigationLimit verifies independent
// resource classes cannot each consume the full navigation allowance.
func TestSiblingChildResourceBudgetsShareTheNavigationLimit(t *testing.T) {
	const (
		navigationLimit = int64(37)
		childLimit = int64(20)
		workersPerChild = 64
	)
	parent := NewResourceBudget(navigationLimit)
	children := []*ResourceBudget{
		newChildResourceBudget(childLimit, parent),
		newChildResourceBudget(childLimit, parent),
		newChildResourceBudget(childLimit, parent),
	}
	var wg sync.WaitGroup
	var accepted atomic.Int64
	for _, child := range children {
		for range workersPerChild {
			wg.Add(1)
			go func(budget *ResourceBudget) {
				defer wg.Done()
				if budget.Reserve(1) {
					accepted.Add(1)
				}
			}(child)
		}
	}
	wg.Wait()

	if got := accepted.Load(); got != navigationLimit {
		t.Fatalf("accepted sibling reservations = %d, want shared navigation limit %d", got, navigationLimit)
	}
	var childUsage int64
	for i, child := range children {
		used := child.Used()
		if used > childLimit {
			t.Errorf("child %d usage = %d, exceeds local limit %d", i, used, childLimit)
		}
		childUsage += used
	}
	if got := parent.Used(); got != navigationLimit {
		t.Errorf("navigation budget usage = %d, want %d", got, navigationLimit)
	}
	if childUsage != parent.Used() {
		t.Errorf("sum of sibling usage = %d, parent usage = %d", childUsage, parent.Used())
	}
	if children[0].Reserve(1) || children[1].Reserve(1) || children[2].Reserve(1) {
		t.Fatal("a sibling child accepted bytes after the shared navigation budget was exhausted")
	}
}


// TestExternalScriptFetchUsesNavigationResourceBudget verifies external script
// bytes flow through the same loader and aggregate budget as the document.
func TestExternalScriptFetchUsesNavigationResourceBudget(t *testing.T) {
	const source = "window.sharedLoader = true;"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("User-Agent") != "pipeline-test" {
			t.Errorf("User-Agent = %q, want pipeline-test", r.Header.Get("User-Agent"))
		}
		_, _ = w.Write([]byte(source))
	}))
	defer server.Close()

	scriptURL, err := url.Parse(server.URL + "/app.js")
	if err != nil { t.Fatal(err) }
	client := server.Client()
	page := newInitializedPipelineTestPage(t, client, "pipeline-test")
	budget := NewResourceBudget(int64(len(source) + 1))
	got, finalURL, err := page.fetchScript(context.Background(), scriptURL, 0, budget)
	if err != nil { t.Fatalf("fetch external script: %v", err) }
	if got != source { t.Fatalf("script source = %q, want %q", got, source) }
	if finalURL != scriptURL.String() { t.Fatalf("final URL = %q, want %q", finalURL, scriptURL) }
	if used := budget.Used(); used != int64(len(source)) {
		t.Fatalf("navigation budget used = %d, want %d", used, len(source))
	}

	limited := NewResourceBudget(int64(len(source) - 1))
	if _, _, err := page.fetchScript(context.Background(), scriptURL, 0, limited); err == nil {
		t.Fatal("external script exceeded navigation budget without an error")
	}
	if used := limited.Used(); used > int64(len(source)-1) {
		t.Fatalf("failed script fetch exceeded navigation budget: %d", used)
	}
}


// TestNavigateLoadsExternalStylesheetsIntoDocumentCascade verifies relative
// stylesheet URLs, redirects, document-order cascade, and request observation.
func TestNavigateLoadsExternalStylesheetsIntoDocumentCascade(t *testing.T) {
	var stylesheetHits int
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/index.html":
			w.Header().Set("Content-Type", "text/html")
			_, _ = w.Write([]byte(`<!doctype html><html><head>
<link rel="stylesheet" href="assets/site.css">
<style>.target { color: blue; }</style>
</head><body><p class="target">value</p></body></html>`))
		case "/assets/site.css":
			http.Redirect(w, r, "/static/site.css", http.StatusFound)
		case "/static/site.css":
			stylesheetHits++
			w.Header().Set("Content-Type", "text/css")
			_, _ = w.Write([]byte(".target { color: red; background-color: yellow; }"))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	client := server.Client()
	page := newInitializedPipelineTestPage(t, client, "pipeline-test")
	var observedStylesheet bool
	page.OnRequest(func(request *http.Request, response *http.Response) {
		if request.URL.Path == "/static/site.css" && response.StatusCode == http.StatusOK {
			observedStylesheet = true
		}
	})
	if err := page.Navigate(context.Background(), server.URL+"/index.html"); err != nil {
		t.Fatalf("Navigate: %v", err)
	}
	if stylesheetHits != 1 { t.Fatalf("stylesheet requests = %d, want 1", stylesheetHits) }
	if !observedStylesheet { t.Fatal("OnRequest did not observe the redirected stylesheet response") }
	if got := len(page.Document().parsedStyleSheets); got != 2 {
		t.Fatalf("parsed stylesheet models = %d, want external and embedded styles parsed during navigation", got)
	}
	style, err := page.Document().ComputedStyle(".target")
	if err != nil { t.Fatalf("ComputedStyle: %v", err) }
	if got, _ := style.Get("color"); got != "blue" {
		t.Fatalf("cascade color = %q, want later embedded stylesheet blue", got)
	}
	if got, _ := style.Get("background-color"); got != "yellow" {
		t.Fatalf("external stylesheet background-color = %q, want yellow", got)
	}
}

func TestNavigateFailsWhenExternalStylesheetCannotBeLoaded(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/index.html" {
			_, _ = w.Write([]byte(`<html><head><link rel="stylesheet" href="/missing.css"></head><body>page</body></html>`))
			return
		}
		http.Error(w, "missing stylesheet", http.StatusNotFound)
	}))
	defer server.Close()

	client := server.Client()
	page := newInitializedPipelineTestPage(t, client, "pipeline-test")
	previous := page.Document()
	if previous == nil {
		t.Fatal("new Page did not initialize its initial document")
	}
	if err := page.Navigate(context.Background(), server.URL+"/index.html"); err == nil {
		t.Fatal("Navigate succeeded despite an HTTP error loading an external stylesheet")
	}
	if got := page.Document(); got != previous {
		t.Fatal("failed stylesheet navigation replaced the previously active document")
	}
}


// TestNavigateExternalStylesheetConsumesSharedNavigationBudget verifies that
// stylesheet bytes count against the same aggregate cap as the HTML response.
func TestNavigateExternalStylesheetConsumesSharedNavigationBudget(t *testing.T) {
	const html = `<html><head><link rel="stylesheet" href="/site.css"></head><body>page</body></html>`
	const stylesheet = ".target { color: purple; background-color: yellow; }"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/index.html":
			_, _ = w.Write([]byte(html))
		case "/site.css":
			_, _ = w.Write([]byte(stylesheet))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	client := server.Client()
	pipeline := newPagePipeline(client, "pipeline-test")
	pipeline.maxNavigationBytes = int64(len(html) + len(stylesheet) - 1)
	page := newInitializedPipelineTestPage(t, client, "pipeline-test")
	previous := page.Document()
	if previous == nil {
		t.Fatal("new Page did not initialize its initial document")
	}
	page.pipeline = pipeline
	if err := page.Navigate(context.Background(), server.URL+"/index.html"); err == nil {
		t.Fatal("Navigate succeeded after aggregate HTML+stylesheet bytes exceeded the navigation budget")
	}
	if got := page.Document(); got != previous {
		t.Fatal("over-budget stylesheet navigation replaced the previously active document")
	}
}


func TestFailedStylesheetNavigationPreservesCommittedDocument(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/good.html":
			_, _ = w.Write([]byte(`<html><head><title>stable</title></head><body><img src="/missing.png">active</body></html>`))
		case "/bad.html":
			_, _ = w.Write([]byte(`<html><head><link rel="stylesheet" href="/missing.css"></head><body>candidate</body></html>`))
		case "/clean.html":
			_, _ = w.Write([]byte("<html><head><title>clean</title></head><body>replacement</body></html>"))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	client := server.Client()
	browser, err := New(WithHTTPClient(client))
	if err != nil {
		t.Fatalf("create browser: %v", err)
	}
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil {
		t.Fatalf("create page: %v", err)
	}
	if err := page.Navigate(context.Background(), server.URL+"/good.html"); err != nil {
		t.Fatalf("initial navigation: %v", err)
	}
	committed := page.Document()
	if committed == nil { t.Fatal("initial navigation did not commit a document") }
	committedErrors := page.ResourceErrors()
	if len(committedErrors) != 1 || committedErrors[0] == nil {
		t.Fatalf("initial resource errors = %v, want one retained image failure", committedErrors)
	}
	committedErrorMessage := committedErrors[0].Error()

	var changeCalls, loadCalls int
	page.OnChange(func(*Document) { changeCalls++ })
	page.OnLoad(func(*Page) { loadCalls++ })

	if err := page.Navigate(context.Background(), server.URL+"/bad.html"); err == nil {
		t.Fatal("navigation with a missing stylesheet unexpectedly succeeded")
	}
	if page.Document() != committed {
		t.Fatal("failed stylesheet candidate replaced the previously committed document")
	}
	if got := page.Document().Title(); got != "stable" {
		t.Fatalf("committed title after failed navigation = %q, want stable", got)
	}
	if got := page.ResourceErrors(); len(got) != 1 || got[0].Error() != committedErrorMessage {
		t.Fatalf("resource errors after failed navigation = %v, want original committed error", got)
	}
	if changeCalls != 0 || loadCalls != 0 {
		t.Fatalf("failed stylesheet candidate dispatched lifecycle callbacks: OnChange=%d OnLoad=%d, want both 0", changeCalls, loadCalls)
	}

	if err := page.Navigate(context.Background(), server.URL+"/clean.html"); err != nil {
		t.Fatalf("successful replacement navigation: %v", err)
	}
	if got := page.ResourceErrors(); len(got) != 0 {
		t.Fatalf("resource errors after clean commit = %v, want empty", got)
	}
	if len(committedErrors) != 1 || committedErrors[0] == nil || committedErrors[0].Error() != committedErrorMessage {
		t.Fatalf("caller-held prior resource-error snapshot changed after replacement: %v", committedErrors)
	}
}


func TestNavigateFailsAfterParserBlockingScriptException(t *testing.T) {
	var laterScriptFetched atomic.Bool
	const html = `<!doctype html><html><head>
<script src="/missing.js"></script>
<script>window.failedScriptStarted = true; throw new Error("parser script failed");</script>
<script src="/later.js"></script>
</head><body>ready</body></html>`
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/missing.js":
			http.Error(w, "missing script", http.StatusNotFound)
		case "/later.js":
			laterScriptFetched.Store(true)
			_, _ = io.WriteString(w, "globalThis.laterParserScriptRan = true")
		default:
			w.Header().Set("Content-Type", "text/html")
			_, _ = w.Write([]byte(html))
		}
	}))
	defer server.Close()
	client := server.Client()
	page := newInitializedPipelineTestPage(t, client, "script-failure-navigation-test")
	if err := page.Navigate(context.Background(), server.URL+"/index.html"); err == nil || !strings.Contains(err.Error(), "unexpected HTTP status 404") {
		t.Fatalf("Navigate error = %v, want parser-blocking HTTP 404 failure", err)
	}
	if laterScriptFetched.Load() {
		t.Fatal("parser continued fetching scripts after a fatal parser-blocking execution exception")
	}
}

func TestNavigateWaitsForAsyncScriptsBeforeWindowLoad(t *testing.T) {
	slowStarted := make(chan struct{})
	releaseSlow := make(chan struct{})
	var startOnce, releaseOnce sync.Once
	release := func() { releaseOnce.Do(func() { close(releaseSlow) }) }
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/index.html":
			w.Header().Set("Content-Type", "text/html")
			_, _ = io.WriteString(w, `<!doctype html><html><head>
<script async src="/failed.js"></script>
<script async src="/slow.js"></script>
</head><body><script>
window.loadObserved = false;
window.failedAsyncErrorObserved = false;
window.asyncUnhandledRejectionObserved = false;
window.asyncRejectionEventOrder = [];
window.addEventListener("unhandledrejection", function(event) {
  window.asyncUnhandledRejectionObserved =
    event instanceof PromiseRejectionEvent &&
    event.reason === "async-script-rejection";
  window.asyncRejectionEventOrder.push(event.type);
  event.promise.catch(function() {});
});
window.addEventListener("rejectionhandled", function(event) {
  window.asyncRejectionEventOrder.push(event.type);
  window.asyncRejectionHandledObserved =
    event instanceof PromiseRejectionEvent &&
    event.reason === "async-script-rejection";
});
window.domContentLoadedObserved = false;
document.addEventListener("DOMContentLoaded", function() {
  window.domContentLoadedObserved = document.readyState === "interactive";
});
document.getElementsByTagName("script")[0].addEventListener("error", function(event) {
  window.failedAsyncErrorObserved = event.target === this && event.currentTarget === this && event.bubbles === false && event.cancelable === false;
});
window.addEventListener("load", function() {
  window.loadObserved = window.failedAsyncErrorObserved &&
    window.asyncMicrotaskObserved === true &&
    window.asyncNestedMicrotaskObserved === true &&
    window.asyncUnhandledRejectionObserved === true &&
    window.asyncRejectionHandledObserved === true &&
    window.asyncRejectionEventOrder.join("|") === "unhandledrejection|rejectionhandled";
});
</script></body></html>`)
		case "/failed.js":
			http.Error(w, "script unavailable", http.StatusNotFound)
		case "/slow.js":
			startOnce.Do(func() { close(slowStarted) })
			select {
			case <-releaseSlow:
				_, _ = io.WriteString(w, `window.slowAsyncScriptRan = true;
window.asyncObservedDOMContentLoaded = window.domContentLoadedObserved === true;
Promise.resolve().then(function() {
  window.asyncMicrotaskObserved = true;
  return Promise.resolve().then(function() {
    window.asyncNestedMicrotaskObserved = true;
  });
});
Promise.reject("async-script-rejection");`)
			case <-r.Context().Done():
				return
			}
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	defer release()
	client := server.Client()
	page := newInitializedPipelineTestPage(t, client, "async-load-wait-test")
	navigationDone := make(chan error, 1)
	go func() { navigationDone <- page.Navigate(context.Background(), server.URL+"/index.html") }()
	select {
	case <-slowStarted:
	case <-time.After(3 * time.Second):
		t.Fatal("slow async script fetch did not start")
	}
	select {
	case err := <-navigationDone:
		t.Fatalf("Navigate returned before async fetch settled: %v", err)
	case <-time.After(50 * time.Millisecond):
	}
	release()
	select {
	case err := <-navigationDone:
		if err != nil { t.Fatalf("Navigate: %v", err) }
	case <-time.After(3 * time.Second):
		t.Fatal("Navigate did not finish after async fetch was released")
	}
	for _, expression := range []string{"window.slowAsyncScriptRan", "window.failedAsyncErrorObserved", "window.domContentLoadedObserved", "window.asyncObservedDOMContentLoaded", "window.asyncMicrotaskObserved", "window.asyncNestedMicrotaskObserved", "window.asyncUnhandledRejectionObserved", "window.asyncRejectionHandledObserved", "window.loadObserved"} {
		value, err := page.Eval(context.Background(), expression)
		if err != nil { t.Fatalf("evaluate %s: %v", expression, err) }
		if value != true { t.Errorf("%s = %v, want true", expression, value) }
	}
}

func TestNavigateCancellationStopsAndJoinsAsyncScriptFetch(t *testing.T) {
	scriptStarted := make(chan struct{})
	scriptCanceled := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/index.html":
			w.Header().Set("Content-Type", "text/html")
			_, _ = io.WriteString(w, `<!doctype html><html><head><script async src="/slow.js"></script></head><body>pending</body></html>`)
		case "/slow.js":
			close(scriptStarted)
			<-r.Context().Done()
			close(scriptCanceled)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	client := server.Client()
	page := newInitializedPipelineTestPage(t, client, "script-cancel-navigation-test")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	navigationDone := make(chan error, 1)
	go func() { navigationDone <- page.Navigate(ctx, server.URL+"/index.html") }()
	select {
	case <-scriptStarted:
	case <-time.After(3 * time.Second):
		t.Fatal("async script fetch did not start")
	}
	cancel()
	select {
	case err := <-navigationDone:
		if err == nil { t.Fatal("Navigate succeeded after its context was canceled") }
		if !errors.Is(err, context.Canceled) { t.Fatalf("Navigate error = %v, want context.Canceled", err) }
	case <-time.After(3 * time.Second):
		t.Fatal("Navigate did not return after cancellation")
	}
	select {
	case <-scriptCanceled:
	case <-time.After(3 * time.Second):
		t.Fatal("async script worker was not canceled and joined")
	}
}

func TestNavigateUsesConfiguredScriptExecutorBoundary(t *testing.T) {
	const source = "window.pipelineHook = 'called';"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("<html><head><style>.pipeline { color: red; }</style></head><body><div class=\"pipeline\"></div><script>"+source+"</script></body></html>"))
	}))
	defer server.Close()

	client := server.Client()
	page := newInitializedPipelineTestPage(t, client, "pipeline-test")
	calls := 0
	page.pipeline.scriptExecutor = ScriptExecutorFunc(func(ctx context.Context, execution ScriptExecution) error {
		calls++
		if execution.Source != source { t.Errorf("executor source = %q, want %q", execution.Source, source) }
		if execution.Record.Kind != ScriptKindClassic || execution.Record.External {
			t.Errorf("executor record = %#v, want inline classic script", execution.Record)
		}
		if execution.Document == nil || execution.Runtime == nil {
			t.Error("executor did not receive the candidate document and opaque realm handle")
		} else {
			if len(execution.Document.parsedStyleSheets) != 1 {
				t.Errorf("parsed stylesheets visible to script executor = %d, want 1", len(execution.Document.parsedStyleSheets))
			}
			style, err := execution.Document.ComputedStyle(".pipeline")
			if err != nil { t.Errorf("computed style before script execution: %v", err)
			} else if got, ok := style.Get("color"); !ok || got != "red" {
				t.Errorf("style visible before script execution = %q (present %v), want red", got, ok)
			}
		}
		return ctx.Err()
	})
	if err := page.Navigate(context.Background(), server.URL); err != nil {
		t.Fatalf("Navigate: %v", err)
	}
	if calls != 1 { t.Fatalf("script executor calls = %d, want 1", calls) }
}


// TestDiscoverResourcesHonorsBasicStylesheetActivation verifies disabled,
// alternate, and non-screen stylesheets are not fetched by the current engine.
func TestDiscoverResourcesHonorsBasicStylesheetActivation(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><head>
<link rel="stylesheet" href="/default.css">
<link rel="stylesheet" href="/disabled.css" disabled>
<link rel="alternate stylesheet" href="/alternate.css" title="alternate">
<link rel="stylesheet" href="/print.css" media="print">
<link rel="stylesheet" href="/screen.css" media="screen">
<link rel="stylesheet" href="/mixed.css" media="print, screen">
<link rel="stylesheet" href="/feature-query.css" media="screen and (min-width: 600px)">
</head><body></body></html>`))
	if err != nil { t.Fatalf("parse document: %v", err) }
	base, err := url.Parse("https://example.test/index.html")
	if err != nil { t.Fatal(err) }
	discovery := doc.DiscoverResources(base)
	if len(discovery.Resources) != 3 {
		t.Fatalf("discovered stylesheets = %d, want 3", len(discovery.Resources))
	}
	want := []string{
		"https://example.test/default.css",
		"https://example.test/screen.css",
		"https://example.test/mixed.css",
	}
	for i, request := range discovery.Resources {
		if got := request.URL.String(); got != want[i] {
			t.Errorf("stylesheet[%d] URL = %q, want %q", i, got, want[i])
		}
	}
}


// TestCSSStylesheetProcessorExtractsImportPrelude verifies quoted and url()
// imports are exposed without performing network I/O and only from the prelude.
func TestCSSStylesheetProcessorExtractsImportPrelude(t *testing.T) {
	href, err := url.Parse("https://example.test/css/main.css")
	if err != nil { t.Fatal(err) }
	source := `@charset "UTF-8";
@import "theme/base.css" screen;
@import url("../shared/colors.css") all;
@import url("print.css") print;
.target { color: red; }
@import "late.css";`
	model, err := (cssStylesheetProcessor{}).ParseStylesheet(context.Background(), source, href)
	if err != nil { t.Fatalf("ParseStylesheet: %v", err) }
	if model == nil { t.Fatal("ParseStylesheet returned nil model") }
	if len(model.Imports) != 3 { t.Fatalf("imports = %#v, want 3 entries", model.Imports) }
	want := []CSSImport{
		{URL: "theme/base.css", Media: "screen"},
		{URL: "../shared/colors.css", Media: "all"},
		{URL: "print.css", Media: "print"},
	}
	if !reflect.DeepEqual(model.Imports, want) {
		t.Fatalf("imports = %#v, want %#v", model.Imports, want)
	}
	if got := model.Source; got != source {
		t.Fatalf("processor changed stylesheet source: %q", got)
	}
}


// TestNavigateLoadsNestedCSSImports verifies relative import resolution,
// document cascade integration, cycle protection, and request deduplication.
func TestNavigateLoadsNestedCSSImports(t *testing.T) {
	hits := map[string]int{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits[r.URL.Path]++
		w.Header().Set("Content-Type", "text/css")
		switch r.URL.Path {
		case "/index.html":
			w.Header().Set("Content-Type", "text/html")
			_, _ = w.Write([]byte(`<html><head><link rel="stylesheet" href="/css/main.css"></head><body><p class="target">x</p></body></html>`))
		case "/css/main.css":
			_, _ = w.Write([]byte(`@import "theme.css"; @import "theme.css"; .target { background-color: blue; }`))
		case "/css/theme.css":
			http.Redirect(w, r, "/static/theme.css", http.StatusFound)
		case "/static/theme.css":
			_, _ = w.Write([]byte(`@import url("nested/colors.css") screen; .target { color: red; }`))
		case "/static/nested/colors.css":
			_, _ = w.Write([]byte(`@import "../theme.css"; .target { font-size: 20px; }`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	client := server.Client()
	page := newInitializedPipelineTestPage(t, client, "css-import-test")
	if err := page.Navigate(context.Background(), server.URL+"/index.html"); err != nil {
		t.Fatalf("Navigate: %v", err)
	}
	for path, want := range map[string]int{
		"/css/main.css": 1, "/css/theme.css": 1, "/static/theme.css": 1, "/static/nested/colors.css": 1,
	} {
		if hits[path] != want { t.Errorf("requests for %s = %d, want %d", path, hits[path], want) }
	}
	if got := len(collectCSSRules(page.Document())); got != 5 {
		t.Fatalf("expanded CSS rule count = %d, want 5 (duplicate imports retain both cascade positions)", got)
	}
	style, err := page.Document().ComputedStyle(".target")
	if err != nil { t.Fatalf("ComputedStyle: %v", err) }
	for property, want := range map[string]string{
		"color": "red", "background-color": "blue", "font-size": "20px",
	} {
		if got, ok := style.Get(property); !ok || got != want {
			t.Errorf("computed %s = %q (present %v), want %q", property, got, ok, want)
		}
	}
}


// TestNavigateCSSImportsConsumeSharedNavigationBudget verifies imported CSS
// bytes are charged to the same aggregate budget as the HTML and parent CSS.
func TestNavigateCSSImportsConsumeSharedNavigationBudget(t *testing.T) {
	html := `<html><head><link rel="stylesheet" href="/main.css"></head><body></body></html>`
	mainCSS := `@import "imported.css"; .target { color: red; }`
	importedCSS := `.target { background-color: blue; }`
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/":
			w.Header().Set("Content-Type", "text/html")
			_, _ = w.Write([]byte(html))
		case "/main.css", "/imported.css":
			w.Header().Set("Content-Type", "text/css")
			if r.URL.Path == "/main.css" { _, _ = w.Write([]byte(mainCSS)) } else { _, _ = w.Write([]byte(importedCSS)) }
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	client := server.Client()
	pipeline := newPagePipeline(client, "css-import-budget-test")
	pipeline.maxNavigationBytes = int64(len(html) + len(mainCSS) + len(importedCSS) - 1)
	page := newInitializedPipelineTestPage(t, client, "css-import-budget-test")
	previous := page.Document()
	if previous == nil {
		t.Fatal("new Page did not initialize its initial document")
	}
	page.pipeline = pipeline
	if err := page.Navigate(context.Background(), server.URL+"/"); err == nil {
		t.Fatal("Navigate succeeded after imported CSS exceeded the aggregate navigation budget")
	}
	if got := page.Document(); got != previous {
		t.Fatal("failed CSS import navigation replaced the previously active document")
	}
}


// TestNavigateCSSImportFailuresAndLimits verifies import errors, cancellation,
// nesting limits, and per-stylesheet import-count limits fail closed.
func TestNavigateCSSImportFailuresAndLimits(t *testing.T) {
	newTestPage := func(t *testing.T, client *http.Client, userAgent string) *Page {
		t.Helper()
		browser, err := New(WithHTTPClient(client))
		if err != nil { t.Fatalf("New: %v", err) }
		t.Cleanup(func() { _ = browser.Close() })
		page, err := browser.NewPage()
		if err != nil { t.Fatalf("NewPage: %v", err) }
		page.pipeline = newPagePipeline(client, userAgent)
		return page
	}
	t.Run("http failure", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch r.URL.Path {
			case "/":
				_, _ = w.Write([]byte(`<link rel="stylesheet" href="/main.css">`))
			case "/main.css":
				_, _ = w.Write([]byte(`@import "missing.css";`))
			default:
				http.Error(w, "missing", http.StatusNotFound)
			}
		}))
		defer server.Close()
		client := server.Client()
		page := newTestPage(t, client, "css-import-failure")
		previous := page.Document()
		if previous == nil {
			t.Fatal("new Page did not initialize its initial document")
		}
		if err := page.Navigate(context.Background(), server.URL+"/"); err == nil {
			t.Fatal("Navigate succeeded despite imported stylesheet HTTP 404")
		}
		if got := page.Document(); got != previous {
			t.Fatal("failed import navigation replaced the previously active document")
		}
	})

	t.Run("caller cancellation", func(t *testing.T) {
		started := make(chan struct{}, 1)
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/" {
				_, _ = w.Write([]byte(`<link rel="stylesheet" href="/main.css">`))
				return
			}
			if r.URL.Path == "/main.css" {
				_, _ = w.Write([]byte(`@import "slow.css";`))
				return
			}
			started <- struct{}{}
			<-r.Context().Done()
		}))
		defer server.Close()
		client := server.Client()
		page := newTestPage(t, client, "css-import-cancel")
		previous := page.Document()
		if previous == nil {
			t.Fatal("new Page did not initialize its initial document")
		}
		ctx, cancel := context.WithCancel(context.Background())
		done := make(chan error, 1)
		go func() { done <- page.Navigate(ctx, server.URL+"/") }()
		<-started
		cancel()
		if err := <-done; err == nil { t.Fatal("Navigate succeeded after caller canceled an imported CSS request") }
		if got := page.Document(); got != previous {
			t.Fatal("canceled import navigation replaced the previously active document")
		}
	})

	t.Run("nesting limit", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/" {
				_, _ = w.Write([]byte(`<link rel="stylesheet" href="/css/0.css">`))
				return
			}
			n, err := strconv.Atoi(strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, "/css/"), ".css"))
			if err != nil { http.NotFound(w, r); return }
			if n < maxCSSImportDepth+2 {
				_, _ = w.Write([]byte(`@import "`+strconv.Itoa(n+1)+`.css";`))
				return
			}
			_, _ = w.Write([]byte(".target { color: red; }"))
		}))
		defer server.Close()
		client := server.Client()
		page := newTestPage(t, client, "css-import-depth")
		if err := page.Navigate(context.Background(), server.URL+"/"); err == nil {
			t.Fatal("Navigate succeeded beyond the CSS import nesting limit")
		}
	})

	t.Run("maximum allowed nesting depth", func(t *testing.T) {
		var hits atomic.Int32
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/" {
				_, _ = w.Write([]byte(`<link rel="stylesheet" href="/css/0.css">`))
				return
			}
			n, err := strconv.Atoi(strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, "/css/"), ".css"))
			if err != nil { http.NotFound(w, r); return }
			hits.Add(1)
			if n < maxCSSImportDepth {
				_, _ = w.Write([]byte(`@import "`+strconv.Itoa(n+1)+`.css";`))
				return
			}
			_, _ = w.Write([]byte(`.depth-boundary { color: green; }`))
		}))
		defer server.Close()
		client := server.Client()
		page := newTestPage(t, client, "css-import-depth-boundary")
		if err := page.Navigate(context.Background(), server.URL+"/"); err != nil {
			t.Fatalf("Navigate at maximum allowed depth: %v", err)
		}
		// The counter includes the top-level /css/0.css stylesheet in
		// addition to the maxCSSImportDepth nested @import requests.
		if want := int32(maxCSSImportDepth + 1); hits.Load() != want {
			t.Errorf("stylesheet requests at maximum depth = %d, want %d (one top-level stylesheet plus %d imports)", hits.Load(), want, maxCSSImportDepth)
		}
	})

	t.Run("import count limit", func(t *testing.T) {
		var imports strings.Builder
		for i := 0; i < maxCSSImportCount+1; i++ {
			imports.WriteString(`@import "`)
			imports.WriteString(strconv.Itoa(i))
			imports.WriteString(`.css";`)
		}
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/" {
				_, _ = w.Write([]byte(`<link rel="stylesheet" href="/main.css">`))
				return
			}
			if r.URL.Path == "/main.css" { _, _ = w.Write([]byte(imports.String())); return }
			_, _ = w.Write([]byte(`.target { color: red; }`))
		}))
		defer server.Close()
		client := server.Client()
		page := newTestPage(t, client, "css-import-count")
		if err := page.Navigate(context.Background(), server.URL+"/"); err == nil {
			t.Fatal("Navigate succeeded beyond the CSS import count limit")
		}
	})

	t.Run("cached import does not bypass nesting limit", func(t *testing.T) {
		var sharedHits, branchHits atomic.Int32
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch r.URL.Path {
			case "/":
				_, _ = w.Write([]byte(`<link rel="stylesheet" href="/main.css">`))
			case "/main.css":
				_, _ = w.Write([]byte(`@import "/shared.css"; @import "/branch/0.css";`))
			case "/shared.css":
				sharedHits.Add(1)
				_, _ = w.Write([]byte(`.cached { color: green; }`))
			default:
				if strings.HasPrefix(r.URL.Path, "/branch/") {
					branchHits.Add(1)
					n, err := strconv.Atoi(strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, "/branch/"), ".css"))
					if err != nil { http.NotFound(w, r); return }
					if n < maxCSSImportDepth-1 {
						_, _ = w.Write([]byte(`@import "`+strconv.Itoa(n+1)+`.css";`))
						return
					}
					// At this depth, importing /shared.css would hit the cache
					// but must still be rejected by the nesting limit.
					_, _ = w.Write([]byte(`@import "/shared.css";`))
					return
				}
				http.NotFound(w, r)
			}
		}))
		defer server.Close()
		client := server.Client()
		page := newTestPage(t, client, "css-import-cache-depth-limit-test")
		if err := page.Navigate(context.Background(), server.URL+"/"); err == nil {
			t.Fatal("Navigate succeeded: cached import bypassed maximum nesting depth")
		} else if !strings.Contains(err.Error(), "CSS @import nesting exceeds limit") {
			t.Fatalf("Navigate error = %v, want CSS import nesting limit error", err)
		}
		if got := sharedHits.Load(); got != 1 {
			t.Errorf("cached shared stylesheet requests = %d, want 1", got)
		}
		if got, want := branchHits.Load(), int32(maxCSSImportDepth); got != want {
			t.Errorf("branch stylesheet requests = %d, want %d before rejecting over-depth cached import", got, want)
		}
	})

	t.Run("maximum allowed import count", func(t *testing.T) {
		var imports strings.Builder
		for i := 0; i < maxCSSImportCount; i++ {
			imports.WriteString(`@import "`)
			imports.WriteString(strconv.Itoa(i))
			imports.WriteString(`.css";`)
		}
		var hits atomic.Int32
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/" {
				_, _ = w.Write([]byte(`<link rel="stylesheet" href="/main.css">`))
				return
			}
			if r.URL.Path == "/main.css" {
				_, _ = w.Write([]byte(imports.String()))
				return
			}
			hits.Add(1)
			_, _ = w.Write([]byte(`.count-boundary { color: green; }`))
		}))
		defer server.Close()
		client := server.Client()
		page := newTestPage(t, client, "css-import-count-boundary")
		if err := page.Navigate(context.Background(), server.URL+"/"); err != nil {
			t.Fatalf("Navigate at maximum allowed import count: %v", err)
		}
		if want := int32(maxCSSImportCount); hits.Load() != want {
			t.Errorf("import requests at maximum count = %d, want %d", hits.Load(), want)
		}
	})
}

 
func TestNavigateLoadsAndRetainsImageResourcesWithNonFatalErrors(t *testing.T) {
	var imageHits atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/index.html":
			_, _ = w.Write([]byte(`<html><body><img src="/ok.png"><img src="/missing.png"></body></html>`))
		case "/ok.png":
			imageHits.Add(1)
			w.Header().Set("Content-Type", "image/png")
			_, _ = w.Write([]byte("image-bytes"))
		case "/missing.png":
			imageHits.Add(1)
			http.Error(w, "not found", http.StatusNotFound)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	client := server.Client()
	page := newInitializedPipelineTestPage(t, client, "image-pipeline-test")
	if err := page.Navigate(context.Background(), server.URL+"/index.html"); err != nil {
		t.Fatalf("Navigate: %v", err)
	}
	if got := imageHits.Load(); got != 2 { t.Fatalf("image requests = %d, want 2", got) }
	resourceErrors := page.ResourceErrors()
	if len(resourceErrors) != 2 {
		t.Fatalf("resource errors = %v, want one HTTP failure and one malformed-image decode error", resourceErrors)
	}
	var sawHTTPFailure, sawDecodeFailure bool
	for _, resourceErr := range resourceErrors {
		message := resourceErr.Error()
		if strings.Contains(message, "/missing.png") && strings.Contains(message, "404") {
			sawHTTPFailure = true
		}
		if strings.Contains(message, "/ok.png") && strings.Contains(message, "decode image") {
			sawDecodeFailure = true
		}
	}
	if !sawHTTPFailure || !sawDecodeFailure {
		t.Fatalf("resource errors did not preserve both HTTP and image decode diagnostics: %v", resourceErrors)
	}
	found := false
	for _, resource := range page.resources {
		if resource.Request.Kind == ResourceKindImage && resource.FinalURL != nil && resource.FinalURL.Path == "/ok.png" {
			found = true
			if string(resource.Body) != "image-bytes" { t.Errorf("retained image bytes = %q", resource.Body) }
		}
	}
	if !found { t.Fatal("successful image resource was not retained on the committed page") }
	if page.Document() == nil { t.Fatal("non-fatal image failure prevented document commit") }
}

func TestNavigateLoadsVideoPosterAsImageResource(t *testing.T) {
	var posterHits, mediaHits atomic.Int32
	var poster bytes.Buffer
	if err := png.Encode(&poster, image.NewRGBA(image.Rect(0, 0, 2, 2))); err != nil {
		t.Fatalf("encode poster fixture: %v", err)
	}
	posterBytes := append([]byte(nil), poster.Bytes()...)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/index.html" {
			_, _ = w.Write([]byte(`<html><body><video poster="/poster.png" src="/movie.mp4"></video></body></html>`))
			return
		}
		if r.URL.Path == "/poster.png" {
			posterHits.Add(1)
			w.Header().Set("Content-Type", "image/png")
			_, _ = w.Write(posterBytes)
			return
		}
		if r.URL.Path == "/movie.mp4" {
			mediaHits.Add(1)
			w.Header().Set("Content-Type", "video/mp4")
			_, _ = w.Write([]byte("media-bytes"))
			return
		}
		http.NotFound(w, r)
	}))
	defer server.Close()

	page := newInitializedPipelineTestPage(t, server.Client(), "video-poster-pipeline-test")
	if err := page.Navigate(context.Background(), server.URL+"/index.html"); err != nil {
		t.Fatalf("Navigate: %v", err)
	}
	if got := posterHits.Load(); got != 1 {
		t.Fatalf("poster requests = %d, want 1", got)
	}
	if got := mediaHits.Load(); got != 1 {
		t.Fatalf("media requests = %d, want 1", got)
	}

	foundPoster, foundMedia := false, false
	for _, resource := range page.resources {
		if resource.FinalURL == nil {
			continue
		}
		switch resource.FinalURL.Path {
		case "/poster.png":
			foundPoster = true
			if resource.Request.Kind != ResourceKindImage || resource.Request.Initiator != "video-poster" {
				t.Errorf("poster request metadata = (%s, %q), want (image, video-poster)", resource.Request.Kind, resource.Request.Initiator)
			}
			if !bytes.Equal(resource.Body, posterBytes) {
				t.Errorf("retained poster bytes differ from fetched image")
			}
		case "/movie.mp4":
			foundMedia = true
			if resource.Request.Kind != ResourceKindMedia || resource.Request.Initiator != "video" {
				t.Errorf("video request metadata = (%s, %q), want (media, video)", resource.Request.Kind, resource.Request.Initiator)
			}
			if string(resource.Body) != "media-bytes" {
				t.Errorf("retained media bytes = %q, want media-bytes", resource.Body)
			}
		}
	}
	if !foundPoster {
		t.Fatal("video poster was not retained as an image resource")
	}
	if !foundMedia {
		t.Fatal("video source was not retained as a media resource")
	}
}



func TestSplitCSSMediaTopLevelRespectsCSSLexicalBoundaries(t *testing.T) {
	for _, tc := range []struct {
		name, source, separator string
		want []string
		valid bool
	}{
		{
			name: "comma inside quoted string and nested close parenthesis",
			source: "(feature: \"close ) , screen\"), print",
			separator: ",",
			want: []string{"(feature: \"close ) , screen\")", "print"},
			valid: true,
		},
		{
			name: "comma inside comment",
			source: "screen /* , print ) */ , all",
			separator: ",",
			want: []string{"screen /* , print ) */", "all"},
			valid: true,
		},
		{
			name: "escaped quote inside string",
			source: "(feature: \"escaped \\\" ) , screen\"), print",
			separator: ",",
			want: []string{"(feature: \"escaped \\\" ) , screen\")", "print"},
			valid: true,
		},
		{
			name: "escaped quote outside string does not open a string",
			source: `screen\" and print`,
			separator: "and",
			want: []string{`screen\"`, "print"},
			valid: true,
		},
		{
			name: "escaped backslash before quote leaves quote structural",
			source: `screen\\" and print", all`,
			separator: ",",
			want: []string{`screen\\" and print"`, "all"},
			valid: true,
		},
		{
			name: "and inside string",
			source: "screen and (feature: \"word and )\")",
			separator: "and",
			want: []string{"screen", "(feature: \"word and )\")"},
			valid: true,
		},
		{
			name: "and inside comment",
			source: "screen /* and print ) */ and (min-width: 1px)",
			separator: "and",
			want: []string{"screen /* and print ) */", "(min-width: 1px)"},
			valid: true,
		},
		{
			name: "unterminated string",
			source: "screen and (feature: \"unterminated)",
			separator: ",",
			valid: false,
		},
		{
			name: "unmatched close parenthesis",
			source: "screen)",
			separator: ",",
			valid: false,
		},
		{
			name: "escaped comma does not split media list",
			source: "screen\\,print, all",
			separator: ",",
			want: []string{"screen\\,print", "all"},
			valid: true,
		},
		{
			name: "escaped opening parenthesis does not change depth",
			source: "screen\\( and print",
			separator: "and",
			want: []string{"screen\\(", "print"},
			valid: true,
		},
		{
			name: "escaped closing parenthesis does not change depth",
			source: "screen\\) and print",
			separator: "and",
			want: []string{"screen\\)", "print"},
			valid: true,
		},
		{
			name: "escaped closing parenthesis inside nested group stays escaped",
			source: "(feature: \\)) and print",
			separator: "and",
			want: []string{"(feature: \\))", "print"},
			valid: true,
		},
		{
			name: "hex escape optional whitespace does not create conjunction",
			source: "screen\\61 nd and (min-width: 1px)",
			separator: "and",
			want: []string{"screen\\61 nd", "(min-width: 1px)"},
			valid: true,
		},
		{
			name: "hex escape terminating whitespace is not a conjunction boundary",
			source: "screen\\20 and (min-width: 1px)",
			separator: "and",
			want: []string{"screen\\20 and (min-width: 1px)"},
			valid: true,
		},
		{
			name: "escaped newline is not a conjunction boundary",
			source: "screen\\\nand (min-width: 1px)",
			separator: "and",
			want: []string{"screen\\\nand (min-width: 1px)"},
			valid: true,
		},
		{
			name: "comment after conjunction preserves following whitespace boundary",
			source: "screen and/**/ (min-width: 1px)",
			separator: "and",
			want: []string{"screen", "/**/ (min-width: 1px)"},
			valid: true,
		},
		{
			name: "conjunction without whitespace before opening parenthesis is invalid",
			source: "screen and(min-width: 1px)",
			separator: "and",
			valid: false,
		},
		{
			name: "comment cannot replace whitespace before opening parenthesis",
			source: "screen and/** comment */(min-width: 1px)",
			separator: "and",
			valid: false,
		},
		{
			name: "disjunction without whitespace before opening parenthesis is invalid",
			source: "((min-width: 1px) or(orientation: landscape))",
			separator: "or",
			valid: false,
		},
		{
			name: "comment between preceding whitespace and conjunction preserves boundary",
			source: "screen /**/and (min-width: 1px)",
			separator: "and",
			want: []string{"screen /**/", "(min-width: 1px)"},
			valid: true,
		},
		{
			name: "unterminated comment is invalid",
			source: "screen and /* unterminated",
			separator: "and",
			valid: false,
		},
		{
			name: "comma inside deeply nested quoted content",
			source: `((feature: "comma, and ) or (") and (min-width: 1px)), print`,
			separator: ",",
			want: []string{`((feature: "comma, and ) or (") and (min-width: 1px))`, "print"},
			valid: true,
		},
		{
			name: "logical operators inside nested group do not split outer query",
			source: "screen and ((min-width: 1px) or (orientation: landscape))",
			separator: "and",
			want: []string{"screen", "((min-width: 1px) or (orientation: landscape))"},
			valid: true,
		},
		{
			name: "comma after closed comment is a list separator",
			source: "screen/* hidden comma , */ , print",
			separator: ",",
			want: []string{"screen/* hidden comma , */", "print"},
			valid: true,
		},
		{
			name: "comment between escaped token and comma does not swallow separator",
			source: `screen\2c /**/ , print`,
			separator: ",",
			want: []string{`screen\2c /**/`, "print"},
			valid: true,
		},
		{
			name: "escaped comma and escaped parentheses remain lexical content",
			source: `screen\2c \28 feature\29, print`,
			separator: ",",
			want: []string{`screen\2c \28 feature\29`, "print"},
			valid: true,
		},
		{
			name: "nested comments cannot alter parenthesis depth",
			source: "((feature: value/* ) , and */)) and print",
			separator: "and",
			want: []string{"((feature: value/* ) , and */))", "print"},
			valid: true,
		},
		{
			name: "unterminated comment after valid separator invalidates entire input",
			source: "screen, print/* unterminated",
			separator: ",",
			valid: false,
		},
		{
			name: "escaped operator spelling remains unsplit inside nested group",
			source: `screen and ((min-width: 1px) o\72 (orientation: landscape))`,
			separator: "and",
			want: []string{"screen", `((min-width: 1px) o\72 (orientation: landscape))`},
			valid: true,
		},
		{
			name: "comment does not create left operator whitespace after media type",
			source: "screen/**/or (min-width: 1px)",
			separator: "or",
			valid: false,
		},
		{
			name: "real whitespace before comment preserves operator boundary",
			source: "screen /**/or (min-width: 1px)",
			separator: "or",
			want: []string{"screen /**/", "(min-width: 1px)"},
			valid: true,
		},
		{
			name: "comments after operator preserve required following whitespace",
			source: "screen and/**/ (min-width: 1px)",
			separator: "and",
			want: []string{"screen", "/**/ (min-width: 1px)"},
			valid: true,
		},
		{
			name: "comment joined identifier is not a logical operator",
			source: "col/**/or (min-width: 1px)",
			separator: "or",
			want: []string{"col/**/or (min-width: 1px)"},
			valid: true,
		},
		{
			name: "escaped media type cannot gain operator boundary through comment",
			source: `s\63 reen/**/and (min-width: 1px)`,
			separator: "and",
			valid: true,
			want: []string{`s\63 reen/**/and (min-width: 1px)`},
		},
		{
			name: "escaped media type cannot gain disjunction boundary through adjacent comments",
			source: `s\63 reen/**//**/or (min-width: 1px)`,
			separator: "or",
			valid: true,
			want: []string{`s\63 reen/**//**/or (min-width: 1px)`},
		},
		{
			name: "real whitespace before comment preserves escaped media type operator boundary",
			source: `s\63 reen /**/and (min-width: 1px)`,
			separator: "and",
			valid: true,
			want: []string{`s\63 reen /**/`, "(min-width: 1px)"},
		},
		{
			name: "comment separated escaped identifier fragment is not operator",
			source: `col\6f /**/or (min-width: 1px)`,
			separator: "or",
			want: []string{`col\6f /**/or (min-width: 1px)`},
			valid: true,
		},
		{
			name: "comment before operator cannot hide missing whitespace after keyword",
			source: "screen and/**/(min-width: 1px)",
			separator: "and",
			valid: false,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, valid := splitCSSMediaTopLevel(tc.source, tc.separator)
			if valid != tc.valid {
				t.Fatalf("splitCSSMediaTopLevel validity = %v, want %v (parts %q)", valid, tc.valid, got)
			}
			if len(got) != len(tc.want) {
				t.Fatalf("splitCSSMediaTopLevel parts = %q, want %q", got, tc.want)
			}
			for i := range tc.want {
				if got[i] != tc.want[i] {
					t.Errorf("part %d = %q, want %q", i, got[i], tc.want[i])
				}
			}
		})
	}
}

func TestStylesheetMediaAppliesHandlesOnlyAndNotModifiers(t *testing.T) {
	for _, tc := range []struct { media string; want bool }{
		{"", true}, {"screen", true}, {"all", true},
		{",print", false}, {"print,", false}, {"print,,", false},
		{"print,,screen", true}, {",screen", true}, {"screen,,print", true},
		{"only screen", true}, {"only print", false},
		{"not print", true}, {"not screen", false}, {"not all", false},
		{"not not screen", false}, {"not only screen", false},
		{"only (min-width: 600px)", false}, {"only", false},
		{"print, only screen", true}, {"not screen, screen", true},
		{"(unknown-feature: value, screen)", false},
		{"(unknown-feature: \"close ) and , screen\")", false},
		{"(unknown-feature: \"escaped \\\" ) and , screen\")", false},
		{"(unknown-feature: value /* ) , and screen */)", false},
		{"(unknown-feature: value, print) /* , screen */", false},
		{"(unknown-feature: value, print), screen", true},
		{"screen and (min-width: 600px", false},
		{"screen and min-width: 600px)", false},
		{"print, (unknown-feature: value, screen)", false},
		{"screen and (min-width: 600px)", false},
		{"only screen and (min-width: 600px)", false}, {"print", false},
		{"s\\63 reen", true}, {"pr\\69 nt", false}, {"a\\6c l", true},
		{"n\\6ft print", true}, {"n\\6ft screen", false},
		{"o\\6ely screen", true}, {"o\\6ely print", false},
		{"n\\6ft o\\6ely screen", false}, {"n\\6ft\\", false},
		{"p\\61 ged", false}, {"screen\\", false},
		{"SCREEN", true}, {"ScReEn", true}, {"ALL", true},
		{"ONLY SCREEN", true}, {"ONLY PRINT", false},
		{"NOT PRINT", true}, {"NOT SCREEN", false},
		{"NOT SCREEN AND (MIN-WIDTH: 700PX)", false},
		{"not/**/ print", true},
		{"not/**/ screen", false},
		{"only/**/ screen", true},
		{"sc/**/reen", true},
		{"screen/**/and (min-width: 600px)", false},
		{"PRINT, ONLY SCREEN", true},
	} {
		if got := stylesheetMediaApplies(tc.media); got != tc.want {
			t.Errorf("stylesheetMediaApplies(%q) = %v, want %v", tc.media, got, tc.want)
		}
	}
}


// TestStylesheetMediaAppliesForViewport evaluates supported CSS viewport
// media features using the same dimensions supplied to page rendering.
func TestCSSViewportDisplayFeatureMatchers(t *testing.T) {
	for _, tc := range []struct {
		feature string
		want bool
	}{
		{"(min-color: 8)", true},
		{"(min-monochrome: 0)", true},
		{"(max-monochrome: 0)", true},
		{"(max-color-index: 0)", true},
		{"(8 <= color)", true},
		{"(color > 7)", true},
		{"(7 < color < 9)", true},
		{"(0 = monochrome)", true},
		{"(1 > color-index)", true},
		{"(7 < color < 8)", false},
	} {
		if got := cssViewportFeatureMatches(tc.feature, 800, 600); got != tc.want {
			t.Errorf("cssViewportFeatureMatches(%q) = %v, want %v", tc.feature, got, tc.want)
		}
		if got := stylesheetMediaAppliesForViewport(tc.feature, 800, 600); got != tc.want {
			t.Errorf("stylesheetMediaAppliesForViewport(%q) = %v, want %v", tc.feature, got, tc.want)
		}
	}
	for _, feature := range []string{
		"(min-color: 8)",
		"(min-monochrome: 0)",
		"(max-monochrome: 0)",
		"(max-color-index: 0)",
	} {
		if !cssViewportFeatureCanEvaluate(feature, 800, 600) {
			t.Errorf("cssViewportFeatureCanEvaluate(%q) = false, want true", feature)
		}
		if !stylesheetMediaAppliesForViewport("screen and "+feature, 800, 600) {
			t.Errorf("stylesheetMediaAppliesForViewport(%q) = false, want true", "screen and "+feature)
		}
	}
}


func TestCSSViewportRangeChainOperatorValidation(t *testing.T) {
	for _, tc := range []struct {
		feature string
		valid   bool
	}{
        {`(min-width: 40p\78)`, true},
        {`(min-width: 40\70 x)`, true},
        {`(min-width: 900p\78)`, true},
		{"(-1px < width < 900px)", true},
		{`(40p\78 < width < 900px)`, true},
		{`(900px > width > 40p\78)`, true},
		{`(900p\78 > width > 700p\78)`, true},
		{`(40p\78	< width < 900px)`, true},
		{"(900px > width > 40p" + "\\" + "78\r\n)", true},
		{"(-1px <= width <= 800px)", true},
		{"(900px > width > 700px)", true},
		{"(900px >= width >= 800px)", true},
		{"(700px < width)", true},
		{"(1/1 < aspect-ratio < 2/1)", true},
		{"(2/1 > aspect-ratio >= 1/1)", true},
		{"(0.5dppx < resolution < 2dppx)", true},
		{"(2dppx > resolution >= 0.5dppx)", true},
		{"(7 < color < 9)", true},
		{"(9 > color >= 7)", true},
		{"(900px > width < 700px)", false},
		{"(900px >= width < 700px)", false},
		{"(700px < width > 900px)", false},
		{"(700px <= width > 900px)", false},
		{"(700px = width < 900px)", false},
		{"(700px < width = 900px)", false},
		{"(700px == width == 900px)", false},
		{"(700px < width < 900px < 1000px)", false},
		{"(700px <)", false},
		{"(700px < unknown-feature < 900px)", false},
	} {
		if strings.Contains(tc.feature, "40p\\78") && strings.Contains(tc.feature, " width ") && (strings.Contains(tc.feature, " < ") || strings.Contains(tc.feature, " > ")) {
			if got := cssViewportDecodeDimensionUnit("p\\78"); got != "px" {
				t.Fatalf("cssViewportDecodeDimensionUnit(%q) = %q, want px", "p\\78", got)
			}
			if got, ok := cssViewportRangeLength("40p\\78"); !ok || got != 40 {
				t.Fatalf("cssViewportRangeLength(%q) = %v, %v, want 40, true", "40p\\78", got, ok)
			}
			body := strings.TrimSpace(tc.feature[1:len(tc.feature)-1])
			fields := strings.Fields(cssViewportDecodeRangeFeatureIdentifiers(body))
			if len(fields) != 5 || fields[2] != "width" {
				t.Fatalf("escaped range tokenization = %#v, want five tokens with width in the feature position", fields)
			}
		}
		if got := cssViewportFeatureCanEvaluate(tc.feature, 800, 600); got != tc.valid {
			t.Errorf("cssViewportFeatureCanEvaluate(%q) = %v, want %v", tc.feature, got, tc.valid)
		}
		if got := stylesheetMediaAppliesForViewport(tc.feature, 800, 600); got != (tc.valid && cssViewportFeatureMatches(tc.feature, 800, 600)) {
			t.Errorf("stylesheetMediaAppliesForViewport(%q) = %v, want %v", tc.feature, got, tc.valid && cssViewportFeatureMatches(tc.feature, 800, 600))
		}
	}
}



func TestCSSViewportIntegerDisplayRangeChainsWithNegativeBounds(t *testing.T) {
	for _, tc := range []struct {
		feature string
		want    bool
	}{
		{"(-1 < color < 9)", true},
		{"(9 > color > -1)", true},
		{"(-1 < monochrome <= 0)", true},
		{"(1 > monochrome >= -1)", true},
		{"(-1 < color-index < 1)", true},
		{"(-1 < horizontal-viewport-segments < 2)", true},
		{"(9 < color < 10)", false},
		{"(-2 > monochrome > -3)", false},
	} {
		if !cssViewportFeatureCanEvaluate(tc.feature, 800, 600) {
			t.Errorf("cssViewportFeatureCanEvaluate(%q) = false, want true", tc.feature)
		}
		if got := cssViewportFeatureMatches(tc.feature, 800, 600); got != tc.want {
			t.Errorf("cssViewportFeatureMatches(%q) = %v, want %v", tc.feature, got, tc.want)
		}
		if got := stylesheetMediaAppliesForViewport(tc.feature, 800, 600); got != tc.want {
			t.Errorf("stylesheetMediaAppliesForViewport(%q) = %v, want %v", tc.feature, got, tc.want)
		}
	}
}



func TestCSSViewportIntegerDisplayRangeIntegerTokenBoundaries(t *testing.T) {
	for _, tc := range []struct {
		feature string
		valid   bool
		want    bool
	}{
		{"(+7 < color < +9)", true, true},
		{"(+09 > color >= +08)", true, true},
		{"(-01 < monochrome <= +00)", true, true},
		{"(+0 = color-index)", true, true},
		{"(7 < color < 9)", true, true},
		{"(9223372036854775808 < color < 9223372036854775809)", false, false},
		{"(-9223372036854775809 < color < -9223372036854775808)", false, false},
		{"(7.0 < color < 9)", false, false},
		{"(7px < color < 9)", false, false},
		{`(+7 < co\6cor < +9)`, true, true},
		{`(+9 > mono\63 hrome >= +0)`, true, true},
		{`(+0 < horizontal-viewport-seg\6d ents < +2)`, true, true},
	} {
		if got := cssViewportFeatureCanEvaluate(tc.feature, 800, 600); got != tc.valid {
			t.Errorf("cssViewportFeatureCanEvaluate(%q) = %v, want %v", tc.feature, got, tc.valid)
		}
		if got := cssViewportFeatureMatches(tc.feature, 800, 600); got != tc.want {
			t.Errorf("cssViewportFeatureMatches(%q) = %v, want %v", tc.feature, got, tc.want)
		}
		if got := stylesheetMediaAppliesForViewport(tc.feature, 800, 600); got != (tc.valid && tc.want) {
			t.Errorf("stylesheetMediaAppliesForViewport(%q) = %v, want %v", tc.feature, got, tc.valid && tc.want)
		}
	}
}


func TestCSSViewportIntegerDisplayFeatureColonSignedOperands(t *testing.T) {
	for _, tc := range []struct {
		feature string
		valid   bool
		want    bool
	}{
		{"(color: +8)", true, true},
		{"(color: -1)", true, false},
		{"(min-color: +8)", true, true},
		{"(max-color: +8)", true, true},
		{"(min-color: -1)", true, true},
		{"(max-color: -1)", true, false},
		{"(monochrome: +0)", true, true},
		{"(color-index: -0)", true, true},
		{"(horizontal-viewport-segments: +1)", true, true},
		{"(vertical-viewport-segments: +2)", true, false},
		{"(color: 9223372036854775808)", false, false},
		{"(min-color: -9223372036854775809)", false, false},
		{"(color: 8.0)", false, false},
		{`(\63 olor: +8)`, true, true},
		{`(min-\6donochrome: -1)`, true, true},
		{`(horizontal-viewport-seg\6d ents: +1)`, true, true},
	} {
		if got := cssViewportFeatureCanEvaluate(tc.feature, 800, 600); got != tc.valid {
			t.Errorf("cssViewportFeatureCanEvaluate(%q) = %v, want %v", tc.feature, got, tc.valid)
		}
		if got := cssViewportFeatureMatches(tc.feature, 800, 600); got != tc.want {
			t.Errorf("cssViewportFeatureMatches(%q) = %v, want %v", tc.feature, got, tc.want)
		}
		if got := stylesheetMediaAppliesForViewport(tc.feature, 800, 600); got != (tc.valid && tc.want) {
			t.Errorf("stylesheetMediaAppliesForViewport(%q) = %v, want %v", tc.feature, got, tc.valid && tc.want)
		}
	}
	for _, tc := range []struct {
		media string
		want  bool
	}{
		{"not (color: -1)", true},
		{"not (color: -0)", true},
		{"not (min-color: -1)", false},
		{"not (max-color: -1)", true},
		{"not (monochrome: -1)", true},
		{"not (monochrome: -0)", false},
		{"not (min-monochrome: -1)", false},
		{"not (max-monochrome: -1)", true},
		{"not (horizontal-viewport-segments: -1)", true},
		{"not (vertical-viewport-segments: -0)", true},
		{"not (color-index: -1)", true},
		{"not (color-index: -0)", false},
		{"not (min-color-index: -1)", false},
		{"not (max-color-index: -1)", true},
		{"not (min-horizontal-viewport-segments: 2)", true},
		{"not (max-horizontal-viewport-segments: 0)", true},
		{"not (min-vertical-viewport-segments: 1)", false},
		{"not (max-vertical-viewport-segments: 0)", true},
	} {
		if got := stylesheetMediaAppliesForViewport(tc.media, 800, 600); got != tc.want {
			t.Errorf("stylesheetMediaAppliesForViewport(%q) = %v, want %v", tc.media, got, tc.want)
		}
	}
}


func TestCSSViewportEscapedMediaFeatureIdentifiersAndValues(t *testing.T) {
	for _, tc := range []struct {
		name  string
		query string
		valid bool
		match bool
	}{
		{name: "escaped feature name", query: "(prefers-color-sch\\65 me: light)", valid: true, match: true},
		{name: "escaped feature name with tab terminator", query: "(prefers-color-sch\\65\tme: light)", valid: true, match: true},
		{name: "escaped feature name with CRLF terminator", query: "(prefers-color-sch\\65\r\nme: light)", valid: true, match: true},
		{name: "escaped preference value with tab terminator", query: "(prefers-color-scheme: l\\69\tght)", valid: true, match: true},
		{name: "escaped preference value with CRLF terminator", query: "(prefers-color-scheme: l\\69\r\nght)", valid: true, match: true},
		{name: "escaped preference value", query: "(prefers-color-scheme: l\\69 ght)", valid: true, match: true},
		{name: "escaped uppercase preference value", query: "(prefers-color-scheme: \\4C ight)", valid: true, match: true},
		{name: "escaped uppercase color gamut value", query: "(color-gamut: \\53 RGB)", valid: true, match: true},
		{name: "escaped nonmatching preference value", query: "(prefers-color-scheme: d\\61 rk)", valid: true, match: false},
		{name: "escaped color gamut value", query: "(color-gamut: s\\72 gb)", valid: true, match: true},
		{name: "escaped dynamic range value", query: "(dynamic-range: s\\74 andard)", valid: true, match: true},
		{name: "escaped invalid preference value", query: "(prefers-color-scheme: b\\61 d)", valid: false, match: false},
		{name: "escaped reduced motion value", query: "(prefers-reduced-motion: n\\6f -preference)", valid: true, match: true},
		{name: "escaped contrast value", query: "(prefers-contrast: n\\6f -preference)", valid: true, match: true},
		{name: "escaped reduced transparency value", query: "(prefers-reduced-transparency: n\\6f -preference)", valid: true, match: true},
		{name: "escaped reduced data value", query: "(prefers-reduced-data: n\\6f -preference)", valid: true, match: true},
		{name: "escaped light level value", query: "(light-level: n\\6f rmal)", valid: true, match: true},
		{name: "escaped video gamut value", query: "(video-color-gamut: s\\72 gb)", valid: true, match: true},
		{name: "escaped video dynamic range value", query: "(video-dynamic-range: s\\74 andard)", valid: true, match: true},
		{name: "escaped scripting value", query: "(scripting: e\\6e abled)", valid: true, match: true},
		{name: "escaped update value", query: "(update: f\\61 st)", valid: true, match: true},
		{name: "escaped overflow block value", query: "(overflow-block: s\\63 roll)", valid: true, match: true},
		{name: "escaped overflow inline value", query: "(overflow-inline: s\\63 roll)", valid: true, match: true},
		{name: "escaped display mode value", query: "(display-mode: b\\72 owser)", valid: true, match: true},
		{name: "escaped environment blending value", query: "(environment-blending: o\\70 aque)", valid: true, match: true},
		{name: "escaped device posture value", query: "(device-posture: c\\6f ntinuous)", valid: true, match: true},
		{name: "escaped forced colors value", query: "(forced-colors: n\\6f ne)", valid: true, match: true},
		{name: "escaped inverted colors value", query: "(inverted-colors: n\\6f ne)", valid: true, match: true},
		{name: "escaped hover value", query: "(hover: n\\6f ne)", valid: true, match: true},
		{name: "escaped any-hover value", query: "(any-hover: n\\6f ne)", valid: true, match: true},
		{name: "escaped pointer value", query: "(pointer: n\\6f ne)", valid: true, match: true},
		{name: "escaped scan value", query: "(scan: p\\72 ogressive)", valid: true, match: true},
		{name: "escaped nav controls value", query: "(nav-controls: n\\6f ne)", valid: true, match: true},
		{name: "escaped shape value", query: "(shape: r\\65 ct)", valid: true, match: true},
		{name: "escaped invalid gamut value", query: "(color-gamut: s\\72 gbx)", valid: false, match: false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := cssViewportFeatureCanEvaluate(tc.query, 800, 600); got != tc.valid {
				t.Fatalf("cssViewportFeatureCanEvaluate(%q) = %v, want %v", tc.query, got, tc.valid)
			}
			if got := cssViewportFeatureMatches(tc.query, 800, 600); got != tc.match {
				t.Fatalf("cssViewportFeatureMatches(%q) = %v, want %v", tc.query, got, tc.match)
			}
			if got := stylesheetMediaAppliesForViewport(tc.query, 800, 600); got != tc.match {
				t.Fatalf("stylesheetMediaAppliesForViewport(%q, 800, 600) = %v, want %v", tc.query, got, tc.match)
			}
		})
	}
}

func TestCSSViewportColorGamutMediaFeature(t *testing.T) {
	for _, tc := range []struct {
		feature string
		wantValid bool
		wantMatch bool
	}{
		{"(color-gamut: srgb)", true, true},
		{"(COLOR-GAMUT: SRGB)", true, true},
		{"(color-gamut: p3)", true, false},
		{"(color-gamut: rec2020)", true, false},
		{"(color-gamut: invalid)", false, false},
		{"(color-gamut)", false, false},
		{"(min-color-gamut: p3)", false, false},
		{"(color-gamut > srgb)", false, false},
	} {
		if got := cssViewportFeatureCanEvaluate(tc.feature, 800, 600); got != tc.wantValid {
			t.Errorf("cssViewportFeatureCanEvaluate(%q) = %v, want %v", tc.feature, got, tc.wantValid)
		}
		if got := cssViewportFeatureMatches(tc.feature, 800, 600); got != tc.wantMatch {
			t.Errorf("cssViewportFeatureMatches(%q) = %v, want %v", tc.feature, got, tc.wantMatch)
		}
		if got := stylesheetMediaAppliesForViewport(tc.feature, 800, 600); got != tc.wantMatch {
			t.Errorf("stylesheetMediaAppliesForViewport(%q) = %v, want %v", tc.feature, got, tc.wantMatch)
		}
	}
	for _, tc := range []struct {
		media string
		want bool
	}{
		{"not (color-gamut: p3)", true},
		{"not (color-gamut: invalid)", false},
		{"screen and (color-gamut: srgb)", true},
		{"screen and (color-gamut: rec2020)", false},
	} {
		if got := stylesheetMediaAppliesForViewport(tc.media, 800, 600); got != tc.want {
			t.Errorf("stylesheetMediaAppliesForViewport(%q) = %v, want %v", tc.media, got, tc.want)
		}
	}
}

func TestCSSViewportDynamicRangeMediaFeatures(t *testing.T) {
	for _, tc := range []struct {
		feature string
		wantValid bool
		wantMatch bool
	}{
		{"(dynamic-range: standard)", true, true},
		{"(DYNAMIC-RANGE: STANDARD)", true, true},
		{"(dynamic-range: high)", true, false},
		{"(dynamic-range: invalid)", false, false},
		{"(dynamic-range)", false, false},
		{"(video-dynamic-range: standard)", true, true},
		{"(VIDEO-DYNAMIC-RANGE: STANDARD)", true, true},
		{"(video-dynamic-range: high)", true, false},
		{"(video-dynamic-range: invalid)", false, false},
		{"(video-dynamic-range)", false, false},
		{"(min-dynamic-range: high)", false, false},
		{"(dynamic-range > high)", false, false},
	} {
		if got := cssViewportFeatureCanEvaluate(tc.feature, 800, 600); got != tc.wantValid {
			t.Errorf("cssViewportFeatureCanEvaluate(%q) = %v, want %v", tc.feature, got, tc.wantValid)
		}
		if got := cssViewportFeatureMatches(tc.feature, 800, 600); got != tc.wantMatch {
			t.Errorf("cssViewportFeatureMatches(%q) = %v, want %v", tc.feature, got, tc.wantMatch)
		}
		if got := stylesheetMediaAppliesForViewport(tc.feature, 800, 600); got != tc.wantMatch {
			t.Errorf("stylesheetMediaAppliesForViewport(%q) = %v, want %v", tc.feature, got, tc.wantMatch)
		}
	}
	for _, tc := range []struct {
		media string
		want bool
	}{
		{"not (dynamic-range: high)", true},
		{"not (dynamic-range: invalid)", false},
		{"screen and (video-dynamic-range: standard)", true},
		{"screen and (video-dynamic-range: high)", false},
	} {
		if got := stylesheetMediaAppliesForViewport(tc.media, 800, 600); got != tc.want {
			t.Errorf("stylesheetMediaAppliesForViewport(%q) = %v, want %v", tc.media, got, tc.want)
		}
	}
}

func TestCSSViewportScriptingMediaFeature(t *testing.T) {
	for _, tc := range []struct {
		feature string
		wantValid bool
		wantMatch bool
	}{
		{"(scripting: enabled)", true, true},
		{"(SCRIPTING: ENABLED)", true, true},
		{"(scripting: initial-only)", true, false},
		{"(scripting: none)", true, false},
		{"(scripting: invalid)", false, false},
		{"(scripting)", false, false},
		{"(min-scripting: enabled)", false, false},
		{"(scripting = enabled)", false, false},
	} {
		if got := cssViewportFeatureCanEvaluate(tc.feature, 800, 600); got != tc.wantValid {
			t.Errorf("cssViewportFeatureCanEvaluate(%q) = %v, want %v", tc.feature, got, tc.wantValid)
		}
		if got := cssViewportFeatureMatches(tc.feature, 800, 600); got != tc.wantMatch {
			t.Errorf("cssViewportFeatureMatches(%q) = %v, want %v", tc.feature, got, tc.wantMatch)
		}
		if got := stylesheetMediaAppliesForViewport(tc.feature, 800, 600); got != tc.wantMatch {
			t.Errorf("stylesheetMediaAppliesForViewport(%q) = %v, want %v", tc.feature, got, tc.wantMatch)
		}
	}
	for _, tc := range []struct {
		media string
		want bool
	}{
		{"not (scripting: initial-only)", true},
		{"not (scripting: invalid)", false},
		{"screen and (scripting: enabled)", true},
		{"screen and (scripting: none)", false},
	} {
		if got := stylesheetMediaAppliesForViewport(tc.media, 800, 600); got != tc.want {
			t.Errorf("stylesheetMediaAppliesForViewport(%q) = %v, want %v", tc.media, got, tc.want)
		}
	}
}

func TestCSSViewportUpdateMediaFeature(t *testing.T) {
	for _, tc := range []struct {
		feature string
		wantValid bool
		wantMatch bool
	}{
		{"(update: fast)", true, true},
		{"(UPDATE: FAST)", true, true},
		{"(update: slow)", true, false},
		{"(update: none)", true, false},
		{"(update: invalid)", false, false},
		{"(update)", false, false},
		{"(min-update: fast)", false, false},
		{"(update = fast)", false, false},
	} {
		if got := cssViewportFeatureCanEvaluate(tc.feature, 800, 600); got != tc.wantValid {
			t.Errorf("cssViewportFeatureCanEvaluate(%q) = %v, want %v", tc.feature, got, tc.wantValid)
		}
		if got := cssViewportFeatureMatches(tc.feature, 800, 600); got != tc.wantMatch {
			t.Errorf("cssViewportFeatureMatches(%q) = %v, want %v", tc.feature, got, tc.wantMatch)
		}
		if got := stylesheetMediaAppliesForViewport(tc.feature, 800, 600); got != tc.wantMatch {
			t.Errorf("stylesheetMediaAppliesForViewport(%q) = %v, want %v", tc.feature, got, tc.wantMatch)
		}
	}
	for _, tc := range []struct { media string; want bool }{
		{"not (update: slow)", true},
		{"not (update: invalid)", false},
		{"screen and (update: fast)", true},
		{"screen and (update: none)", false},
	} {
		if got := stylesheetMediaAppliesForViewport(tc.media, 800, 600); got != tc.want {
			t.Errorf("stylesheetMediaAppliesForViewport(%q) = %v, want %v", tc.media, got, tc.want)
		}
	}
}

func TestCSSViewportOverflowMediaFeatures(t *testing.T) {
	for _, tc := range []struct {
		feature string
		wantValid bool
		wantMatch bool
	}{
		{"(overflow-block: scroll)", true, true},
		{"(OVERFLOW-BLOCK: SCROLL)", true, true},
		{"(overflow-block: none)", true, false},
		{"(overflow-block: optional-paged)", true, false},
		{"(overflow-block: paged)", true, false},
		{"(overflow-inline: scroll)", true, true},
		{"(overflow-inline: none)", true, false},
		{"(overflow-inline: paged)", false, false},
		{"(overflow-block: invalid)", false, false},
		{"(overflow-inline)", false, false},
		{"(min-overflow-block: scroll)", false, false},
		{"(overflow-block = scroll)", false, false},
	} {
		if got := cssViewportFeatureCanEvaluate(tc.feature, 800, 600); got != tc.wantValid {
			t.Errorf("cssViewportFeatureCanEvaluate(%q) = %v, want %v", tc.feature, got, tc.wantValid)
		}
		if got := cssViewportFeatureMatches(tc.feature, 800, 600); got != tc.wantMatch {
			t.Errorf("cssViewportFeatureMatches(%q) = %v, want %v", tc.feature, got, tc.wantMatch)
		}
		if got := stylesheetMediaAppliesForViewport(tc.feature, 800, 600); got != tc.wantMatch {
			t.Errorf("stylesheetMediaAppliesForViewport(%q) = %v, want %v", tc.feature, got, tc.wantMatch)
		}
	}
	for _, tc := range []struct { media string; want bool }{
		{"not (overflow-block: none)", true},
		{"not (overflow-inline: none)", true},
		{"screen and (overflow-block: scroll)", true},
		{"screen and (overflow-inline: none)", false},
	} {
		if got := stylesheetMediaAppliesForViewport(tc.media, 800, 600); got != tc.want {
			t.Errorf("stylesheetMediaAppliesForViewport(%q) = %v, want %v", tc.media, got, tc.want)
		}
	}
}

func TestCSSViewportDisplayModeMediaFeature(t *testing.T) {
	for _, tc := range []struct {
		media string
		valid bool
		match bool
	}{
		{"(display-mode: browser)", true, true},
		{"(DISPLAY-MODE: BROWSER)", true, true},
		{"(display-mode: minimal-ui)", true, false},
		{"(display-mode: standalone)", true, false},
		{"(display-mode: fullscreen)", true, false},
		{"(display-mode: window-controls-overlay)", true, false},
		{"(display-mode: picture-in-picture)", true, false},
		{"(DISPLAY-MODE: PICTURE-IN-PICTURE)", true, false},
		{"(display-mode: invalid)", false, false},
		{"(display-mode)", false, false},
		{"(min-display-mode: browser)", false, false},
		{"(display-mode = browser)", false, false},
	} {
		if got := cssViewportFeatureCanEvaluate(tc.media, 800, 600); got != tc.valid {
			t.Errorf("cssViewportFeatureCanEvaluate(%q) = %v, want %v", tc.media, got, tc.valid)
		}
		if got := cssViewportFeatureMatches(tc.media, 800, 600); got != tc.match {
			t.Errorf("cssViewportFeatureMatches(%q) = %v, want %v", tc.media, got, tc.match)
		}
		if got := stylesheetMediaAppliesForViewport(tc.media, 800, 600); got != tc.match {
			t.Errorf("stylesheetMediaAppliesForViewport(%q) = %v, want %v", tc.media, got, tc.match)
		}
	}
	for _, tc := range []struct { media string; want bool }{
		{"not (display-mode: minimal-ui)", true},
		{"not (display-mode: browser)", false},
		{"screen and (display-mode: browser)", true},
		{"screen and (display-mode: standalone)", false},
	} {
		if got := stylesheetMediaAppliesForViewport(tc.media, 800, 600); got != tc.want {
			t.Errorf("stylesheetMediaAppliesForViewport(%q) = %v, want %v", tc.media, got, tc.want)
		}
	}
}

func TestCSSViewportEnvironmentBlendingMediaFeature(t *testing.T) {
	for _, tc := range []struct {
		media string
		valid bool
		match bool
	}{
		{"(environment-blending: opaque)", true, true},
		{"(ENVIRONMENT-BLENDING: OPAQUE)", true, true},
		{"(environment-blending: additive)", true, false},
		{"(environment-blending: subtractive)", true, false},
		{"(environment-blending: invalid)", false, false},
		{"(environment-blending)", false, false},
		{"(min-environment-blending: opaque)", false, false},
		{"(environment-blending = opaque)", false, false},
	} {
		if got := cssViewportFeatureCanEvaluate(tc.media, 800, 600); got != tc.valid {
			t.Errorf("cssViewportFeatureCanEvaluate(%q) = %v, want %v", tc.media, got, tc.valid)
		}
		if got := cssViewportFeatureMatches(tc.media, 800, 600); got != tc.match {
			t.Errorf("cssViewportFeatureMatches(%q) = %v, want %v", tc.media, got, tc.match)
		}
		if got := stylesheetMediaAppliesForViewport(tc.media, 800, 600); got != tc.match {
			t.Errorf("stylesheetMediaAppliesForViewport(%q) = %v, want %v", tc.media, got, tc.match)
		}
	}
	for _, tc := range []struct { media string; want bool }{
		{"not (environment-blending: additive)", true},
		{"not (environment-blending: opaque)", false},
		{"screen and (environment-blending: opaque)", true},
		{"screen and (environment-blending: subtractive)", false},
	} {
		if got := stylesheetMediaAppliesForViewport(tc.media, 800, 600); got != tc.want {
			t.Errorf("stylesheetMediaAppliesForViewport(%q) = %v, want %v", tc.media, got, tc.want)
		}
	}
}

func TestCSSViewportDevicePostureMediaFeature(t *testing.T) {
	for _, tc := range []struct {
		media string
		valid bool
		match bool
	}{
		{"(device-posture: continuous)", true, true},
		{"(DEVICE-POSTURE: CONTINUOUS)", true, true},
		{"(device-posture: folded)", true, false},
		{"(device-posture: invalid)", false, false},
		{"(device-posture)", false, false},
		{"(min-device-posture: continuous)", false, false},
		{"(device-posture = continuous)", false, false},
	} {
		if got := cssViewportFeatureCanEvaluate(tc.media, 800, 600); got != tc.valid {
			t.Errorf("cssViewportFeatureCanEvaluate(%q) = %v, want %v", tc.media, got, tc.valid)
		}
		if got := cssViewportFeatureMatches(tc.media, 800, 600); got != tc.match {
			t.Errorf("cssViewportFeatureMatches(%q) = %v, want %v", tc.media, got, tc.match)
		}
		if got := stylesheetMediaAppliesForViewport(tc.media, 800, 600); got != tc.match {
			t.Errorf("stylesheetMediaAppliesForViewport(%q) = %v, want %v", tc.media, got, tc.match)
		}
	}
	for _, tc := range []struct { media string; want bool }{
		{"not (device-posture: folded)", true},
		{"not (device-posture: continuous)", false},
		{"screen and (device-posture: continuous)", true},
		{"screen and (device-posture: folded)", false},
	} {
		if got := stylesheetMediaAppliesForViewport(tc.media, 800, 600); got != tc.want {
			t.Errorf("stylesheetMediaAppliesForViewport(%q) = %v, want %v", tc.media, got, tc.want)
		}
	}
}

func TestCSSViewportSegmentCountMediaFeatures(t *testing.T) {
	for _, tc := range []struct {
		media string
		valid bool
		match bool
	}{
		{"(horizontal-viewport-segments: 1)", true, true},
		{"(vertical-viewport-segments: 1)", true, true},
		{"(HORIZONTAL-VIEWPORT-SEGMENTS: 1)", true, true},
		{"(horizontal-viewport-segments: 2)", true, false},
		{"(vertical-viewport-segments: 2)", true, false},
		{"(horizontal-viewport-segments)", true, true},
		{"(vertical-viewport-segments)", true, true},
		{"(min-horizontal-viewport-segments: 1)", true, true},
		{"(max-vertical-viewport-segments: 1)", true, true},
		{"(horizontal-viewport-segments: 1.5)", false, false},
		{"(horizontal-viewport-segments: -1)", true, false},
		{"(vertical-viewport-segments: -1)", true, false},
		{"(horizontal-viewport-segments: +1)", true, true},
		{"(min-horizontal-viewport-segments: -1)", true, true},
		{"(max-vertical-viewport-segments: -1)", true, false},
		{"(horizontal-viewport-segments: -9223372036854775809)", false, false},
		{"(horizontal-viewport-segments: invalid)", false, false},
		{"(min-horizontal-viewport-segments: 1.5)", false, false},
		{"(horizontal-viewport-segments = 1)", true, true},
		{"(1 = horizontal-viewport-segments)", true, true},
		{"(0 <= horizontal-viewport-segments = 1)", false, false},
		{"(-2 < horizontal-viewport-segments = 1)", false, false},
		{"(-1 = horizontal-viewport-segments)", true, false},
		{"(1 = horizontal-viewport-segments <= 2)", false, false},
		{"(0 < horizontal-viewport-segments <= 2)", true, true},
		{"(0 < horizontal-viewport-segments < 2)", true, true},
		{"(2 > horizontal-viewport-segments >= 1)", true, true},
		{"(2 > horizontal-viewport-segments > 0)", true, true},
		{"(horizontal-viewport-segments = 1 = 2)", false, false},
		{"(0 = horizontal-viewport-segments = 2)", false, false},
		{"(-1 < horizontal-viewport-segments = 1)", false, false},
	} {
		if got := cssViewportFeatureCanEvaluate(tc.media, 800, 600); got != tc.valid {
			t.Errorf("cssViewportFeatureCanEvaluate(%q) = %v, want %v", tc.media, got, tc.valid)
		}
		if got := cssViewportFeatureMatches(tc.media, 800, 600); got != tc.match {
			t.Errorf("cssViewportFeatureMatches(%q) = %v, want %v", tc.media, got, tc.match)
		}
		if got := stylesheetMediaAppliesForViewport(tc.media, 800, 600); got != tc.match {
			t.Errorf("stylesheetMediaAppliesForViewport(%q) = %v, want %v", tc.media, got, tc.match)
		}
	}
	for _, tc := range []struct { media string; want bool }{
		{"(horizontal-viewport-segments >= 1)", true},
		{"(horizontal-viewport-segments > -1)", true},
		{"(-1 < horizontal-viewport-segments)", true},
		{"(-2 < horizontal-viewport-segments < 2)", true},
		{"(vertical-viewport-segments < 2)", true},
		{"(horizontal-viewport-segments > 1)", false},
		{"(vertical-viewport-segments <= 0)", false},
		{"not (horizontal-viewport-segments: 2)", true},
		{"not (horizontal-viewport-segments: -1)", true},
		{"not (horizontal-viewport-segments = -1)", true},
		{"not (max-horizontal-viewport-segments: -1)", true},
		{"not (vertical-viewport-segments: 1)", false},
	} {
		if got := stylesheetMediaAppliesForViewport(tc.media, 800, 600); got != tc.want {
			t.Errorf("stylesheetMediaAppliesForViewport(%q) = %v, want %v", tc.media, got, tc.want)
		}
	}
}




func TestCSSViewportResolutionNegativeRange(t *testing.T) {
	for _, tc := range []struct {
		media string
		valid bool
		match bool
	}{
		{"(resolution > -1dppx)", true, true},
		{`(\72 esolution: 1dppx)`, true, true},
		{`(0.5dppx < \72 esolution < 2dppx)`, true, true},
		{`(2dppx > \72 esolution >= 0.5dppx)`, true, true},
		{`(0.5dp\70 x < resolution < 2dpp\78)`, true, true},
		{"(resolution >= -1dppx)", true, true},
		{"(resolution = -1dppx)", true, false},
		{"(resolution < -1dppx)", true, false},
		{"(resolution <= -1dppx)", true, false},
		{"(-1dppx < resolution)", true, true},
		{"(-1dppx <= resolution)", true, true},
		{"(-1dppx > resolution)", true, false},
		{"(-1dppx >= resolution)", true, false},
		{"(-2dppx < resolution < 2dppx)", true, true},
		{"(-2dppx < resolution <= 0.5dppx)", true, false},
		{"(resolution: -1dppx)", true, false},
		{"(min-resolution: -1dppx)", true, true},
		{"(max-resolution: -1dppx)", true, false},
		{"(resolution: 0dppx)", false, false},
		{"(resolution > 0dppx)", true, true},
		{"(resolution >= 0dpi)", true, true},
		{"(0dpcm < resolution)", true, true},
		{"(resolution >= 0dppx)", true, true},
		{"(0dppx < resolution)", true, true},
		{"(resolution > -96dpi)", true, true},
		{"(resolution > -2.54dpcm)", true, true},
		{"(resolution < 1.00000000001dppx)", true, true},
		{"(resolution > 0.99999999999dppx)", true, true},
		{"(resolution = 1.00000000001dppx)", true, false},
		{"(1.00000000001dppx > resolution)", true, true},
		{"(0.99999999999dppx < resolution)", true, true},
		{"(0.99999999999dppx < resolution < 1.00000000001dppx)", true, true},
		{"(1.00000000001dppx < resolution < 2dppx)", true, false},
		{"(0.5dppx < resolution < 0.99999999999dppx)", true, false},
		{"(resolution: 1x)", true, true},
		{"(resolution: 1.00000000001dppx)", true, false},
		{"(resolution: 0.99999999999dppx)", true, false},
		{"(min-resolution: 1.00000000001dppx)", true, false},
		{"(min-resolution: 0.99999999999dppx)", true, true},
		{"(max-resolution: 1.00000000001dppx)", true, true},
		{"(max-resolution: 0.99999999999dppx)", true, false},
		{"(resolution: 1e0dppx)", true, true},
		{"(resolution: 1.0e0dppx)", true, true},
		{"(resolution: +1e0x)", true, true},
		{"(resolution > 9.6e1dpi)", true, false},
		{"(resolution >= 9.6e1dpi)", true, true},
		{"(resolution > 9.999e-1dppx)", true, true},
		{"(resolution < 1.001e0dppx)", true, true},
		{"(resolution < 1e+400dppx)", true, true},
		{"(resolution > 1e+400dppx)", true, false},
		{"(resolution < 1e401dppx)", false, false},
		{"(resolution > 1e-401dppx)", false, false},
		{"(resolution: 1e-400dppx)", true, false},
		{"(resolution: 1e400dppx)", true, false},
		{"(resolution > 1e-400dppx)", true, true},
		{"(resolution < 1e-400dppx)", true, false},
		{"(resolution < 1e400dppx)", true, true},
		{"(1e400dppx > resolution)", true, true},
		{"(resolution = 1e-400dppx)", true, false},
		{"(resolution: 2x)", true, false},
		{"(resolution: 0.5x)", true, false},
		{"(resolution = 1X)", true, true},
		{"(resolution > -1x)", true, true},
		{"(-1x < resolution)", true, true},
		{"(min-resolution: 1x)", true, true},
		{"(max-resolution: 1x)", true, true},
		{"(resolution: 37.7952755906dpcm)", true, true},
		{"(resolution: 37.7952756dpcm)", true, false},
		{"(min-resolution: 37.7952755906dpcm)", true, true},
		{"(min-resolution: 37.7952756dpcm)", true, false},
		{"(max-resolution: 37.7952755906dpcm)", true, true},
		{"(max-resolution: 37.7952756dpcm)", true, true},
		{"(max-resolution: 37.7952755dpcm)", true, false},
		{"(resolution: 1e0dpi)", true, false},
		{"(min-resolution: 1e0dppx)", true, true},
		{"(max-resolution: 1e0dppx)", true, true},
		{"(resolution: 96DPI)", true, true},
		{"(resolution: 37.7952755906DPCM)", true, true},
		{"(resolution: 1dp\\70 x)", true, true},
		{"(resolution: 96d\\70 i)", true, true},
		{"(resolution: 37.7952755906d\\70 cm)", true, true},
		{"(resolution: 1\\78)", true, true},
		{"(resolution = 1dp\\70 x)", true, true},
		{"(resolution > -1dpp\\78)", true, true},
		{"(min-resolution: 1dp\\70 x)", true, true},
		{"(max-resolution: 96d\\70 i)", true, true},
		{"(resolution: 1dppxx)", false, false},
		{"(resolution > 1dppxfoo)", false, false},
		{"(resolution: 1dppx/)", false, false},
		{"(resolution: 1dppx2)", false, false},
		{"(resolution: 1dpp)", false, false},
		{"(resolution: 1)", false, false},
		{"(resolution: 1e+dppx)", false, false},
		{"(resolution: 1e-dppx)", false, false},
		{"(resolution: .e1dppx)", false, false},
		{"(resolution: 1..0dppx)", false, false},
		{`(resolution: 1dpp\78foo)`, false, false},
		{"(resolution: 0x)", false, false},
	} {
		if got := cssViewportFeatureCanEvaluate(tc.media, 800, 600); got != tc.valid {
			t.Errorf("cssViewportFeatureCanEvaluate(%q) = %v, want %v", tc.media, got, tc.valid)
		}
		if got := cssViewportFeatureMatches(tc.media, 800, 600); got != tc.match {
			t.Errorf("cssViewportFeatureMatches(%q) = %v, want %v", tc.media, got, tc.match)
		}
		if got := stylesheetMediaAppliesForViewport(tc.media, 800, 600); got != tc.match {
			t.Errorf("stylesheetMediaAppliesForViewport(%q) = %v, want %v", tc.media, got, tc.match)
		}
	}
	for _, tc := range []struct {
		media string
		want bool
	}{
		{"not (resolution = -1dppx)", true},
		{"not (resolution < -1dppx)", true},
		{"not (resolution > -1dppx)", false},
		{"not (resolution: 0dppx)", false},
		{"not (resolution: -1dppx)", true},
	} {
		if got := stylesheetMediaAppliesForViewport(tc.media, 800, 600); got != tc.want {
			t.Errorf("stylesheetMediaAppliesForViewport(%q) = %v, want %v", tc.media, got, tc.want)
		}
	}
}

func TestCSSViewportDisplayFeatureRangeNegation(t *testing.T) {
	for _, tc := range []struct {
		feature string
		valid   bool
		match   bool
	}{
		{"(color > 8)", true, false},
		{"(color = 8)", true, true},
		{"(color < 8)", true, false},
		{"(8 < color)", true, false},
		{"(7 < color < 9)", true, true},
		{"(8 < color < 9)", true, false},
		{"(monochrome = 0)", true, true},
		{"(monochrome)", true, false},
		{"(color-index)", true, false},
		{"(monochrome > 0)", true, false},
		{"(0 <= monochrome <= 0)", true, true},
		{"(color > invalid)", false, false},
		{"(7 < color < invalid)", false, false},
		{"(color: -1)", true, false},
		{"(monochrome: -1)", true, false},
		{"(color-index: -1)", true, false},
		{"(color > -1)", true, true},
		{"(color >= -1)", true, true},
		{"(-1 < color)", true, true},
		{"(-1 <= color)", true, true},
		{"(color < -1)", true, false},
		{"(color <= -1)", true, false},
		{"(-1 > color)", true, false},
		{"(-1 >= color)", true, false},
		{"(-1 < color < 9)", true, true},
		{"(-1 < color <= 9)", true, true},
		{"(-1 < color >= 9)", false, false},
		{"(9 >= color > -1)", true, true},
		{"(-1 < monochrome <= 0)", true, true},
		{"(0 < color-index < -1)", true, false},
		{"(min-color: -1)", true, true},
		{"(max-color: -1)", true, false},
		{"(min-monochrome: -1)", true, true},
		{"(max-color-index: -1)", true, false},
	} {
		if got := cssViewportFeatureCanEvaluate(tc.feature, 800, 600); got != tc.valid {
			t.Errorf("cssViewportFeatureCanEvaluate(%q) = %v, want %v", tc.feature, got, tc.valid)
		}
		if got := cssViewportFeatureMatches(tc.feature, 800, 600); got != tc.match {
			t.Errorf("cssViewportFeatureMatches(%q) = %v, want %v", tc.feature, got, tc.match)
		}
		if got := stylesheetMediaAppliesForViewport(tc.feature, 800, 600); got != tc.match {
			t.Errorf("stylesheetMediaAppliesForViewport(%q) = %v, want %v", tc.feature, got, tc.match)
		}
	}
	for _, tc := range []struct {
		media string
		want  bool
	}{
		{"not (color > 8)", true},
		{"not (color < 8)", true},
		{"not (color = 8)", false},
		{"not (7 < color < 9)", false},
		{"not (8 < color < 9)", true},
		{"not (monochrome > 0)", true},
		{"not (monochrome)", true},
		{"not (color-index)", true},
		{"not (monochrome = 0)", false},
		{"not (color > invalid)", false},
		{"not (-1 < color >= 9)", false},
		{"not (color: -1)", true},
		{"not (color > -1)", false},
		{"not (color < -1)", true},
		{"not (-1 < color)", false},
		{"not (-1 > color)", true},
		{"not (min-color: -1)", false},
		{"not (max-color: -1)", true},
	} {
		if got := stylesheetMediaAppliesForViewport(tc.media, 800, 600); got != tc.want {
			t.Errorf("stylesheetMediaAppliesForViewport(%q) = %v, want %v", tc.media, got, tc.want)
		}
	}
}


func TestCSSViewportShapeMediaFeature(t *testing.T) {
	for _, tc := range []struct {
		media string
		valid bool
		match bool
	}{
		{"(shape: rect)", true, true},
		{"(SHAPE: RECT)", true, true},
		{"(shape: round)", true, false},
		{"(shape: invalid)", false, false},
		{"(shape)", true, false},
		{"(not-shape: rect)", false, false},
	} {
		if got := cssViewportFeatureCanEvaluate(tc.media, 800, 600); got != tc.valid {
			t.Errorf("cssViewportFeatureCanEvaluate(%q) = %v, want %v", tc.media, got, tc.valid)
		}
		if got := cssViewportFeatureMatches(tc.media, 800, 600); got != tc.match {
			t.Errorf("cssViewportFeatureMatches(%q) = %v, want %v", tc.media, got, tc.match)
		}
		if got := stylesheetMediaAppliesForViewport(tc.media, 800, 600); got != tc.match {
			t.Errorf("stylesheetMediaAppliesForViewport(%q) = %v, want %v", tc.media, got, tc.match)
		}
	}
	for _, tc := range []struct {
		media string
		want  bool
	}{
		{"(shape)", false},
		{"not (shape)", true},
		{"not (shape: round)", true},
		{"not (shape: rect)", false},
		{"screen and (shape: rect)", true},
		{"screen and (shape: round)", false},
	} {
		if got := stylesheetMediaAppliesForViewport(tc.media, 800, 600); got != tc.want {
			t.Errorf("stylesheetMediaAppliesForViewport(%q) = %v, want %v", tc.media, got, tc.want)
		}
	}
}

func TestCSSViewportNavControlsMediaFeature(t *testing.T) {
	for _, tc := range []struct {
		feature string
		valid   bool
		match   bool
	}{
		{"(nav-controls)", true, false},
		{"(nav-controls: none)", true, true},
		{"(nav-controls: back)", true, false},
		{"(NAV-CONTROLS: NONE)", true, true},
		{"(nav-controls: invalid)", false, false},
		{"(nav-controls: none )", true, true},
	} {
		if got := cssViewportFeatureCanEvaluate(tc.feature, 800, 600); got != tc.valid {
			t.Errorf("cssViewportFeatureCanEvaluate(%q) = %v, want %v", tc.feature, got, tc.valid)
		}
		if got := cssViewportFeatureMatches(tc.feature, 800, 600); got != tc.match {
			t.Errorf("cssViewportFeatureMatches(%q) = %v, want %v", tc.feature, got, tc.match)
		}
		if got := stylesheetMediaAppliesForViewport(tc.feature, 800, 600); got != tc.match {
			t.Errorf("stylesheetMediaAppliesForViewport(%q) = %v, want %v", tc.feature, got, tc.match)
		}
	}
	for _, tc := range []struct {
		media string
		want  bool
	}{
		{"not (nav-controls)", true},
		{"not (nav-controls: none)", false},
		{"not (nav-controls: back)", true},
		{"not (nav-controls: invalid)", false},
		{"screen and (nav-controls: none)", true},
	} {
		if got := stylesheetMediaAppliesForViewport(tc.media, 800, 600); got != tc.want {
			t.Errorf("stylesheetMediaAppliesForViewport(%q) = %v, want %v", tc.media, got, tc.want)
		}
	}
}

func TestCSSViewportMediaFeatureSyntaxIndependentOfViewportValues(t *testing.T) {
	for _, tc := range []struct {
		feature string
	}{
		{"(width)"},
		{"(height)"},
		{"(aspect-ratio)"},
		{"(width: 800px)"},
		{"(min-width: 600px)"},
		{"(height: 600px)"},
		{"(max-height: 900px)"},
		{"(aspect-ratio: 4/3)"},
		{"(orientation: portrait)"},
		{"(800px < width)"},
		{"(600px < height < 900px)"},
		{"(1/1 < aspect-ratio < 2/1)"},
		{"(device-width: 800px)"},
		{"(device-height: 600px)"},
		{"(device-aspect-ratio: 4/3)"},
	} {
		if !cssViewportFeatureCanEvaluate(tc.feature, 0, 0) {
			t.Errorf("cssViewportFeatureCanEvaluate(%q, 0, 0) = false, want true", tc.feature)
		}
		if cssViewportFeatureMatches(tc.feature, 0, 0) {
			t.Errorf("cssViewportFeatureMatches(%q, 0, 0) = true, want false", tc.feature)
		}
		if stylesheetMediaAppliesForViewport(tc.feature, 0, 0) {
			t.Errorf("stylesheetMediaAppliesForViewport(%q, 0, 0) = true, want false", tc.feature)
		}
	}
}

func TestCSSViewportNotWithUnavailableViewportDimensions(t *testing.T) {
	for _, tc := range []struct {
		query string
		want  bool
	}{
		{"not (width)", false},
		{"not (height)", false},
		{"not (aspect-ratio)", false},
		{"not (width: 800px)", false},
		{"not (min-width: 600px)", false},
		{"not (height: 600px)", false},
		{"not (orientation: portrait)", false},
		{"not (aspect-ratio: 4/3)", false},
		{"not (800px < width)", false},
		{"not (600px < height < 900px)", false},
		{"not (1/1 < aspect-ratio < 2/1)", false},
		{"not (device-width: 800px)", false},
		{"not (device-height: 600px)", false},
		{"not (device-aspect-ratio: 4/3)", false},
		{"not (unknown-feature: value)", false},
		{"not (width: invalid)", false},
		{"not (orientation: diagonal)", false},
		{"not (aspect-ratio: 4/0)", false},
		{"not (800px < unknown-feature)", false},
	} {
		if got := stylesheetMediaAppliesForViewport(tc.query, 0, 0); got != tc.want {
			t.Errorf("stylesheetMediaAppliesForViewport(%q, 0, 0) = %v, want %v", tc.query, got, tc.want)
		}
	}
}

func TestCSSViewportLegacyDeviceDimensionMediaFeatures(t *testing.T) {
	for _, tc := range []struct { media string; valid, match bool }{
		{"(device-width: 800px)", true, true},
		{"(DEVICE-WIDTH: 800PX)", true, true},
		{"(min-device-width: 700px)", true, true},
		{"(max-device-width: 799px)", true, false},
		{"(device-height: 600px)", true, true},
		{"(min-device-height: 601px)", true, false},
		{"(max-device-height: 600px)", true, true},
		{"(device-aspect-ratio: 4/3)", true, true},
		{"(min-device-aspect-ratio: 1/1)", true, true},
		{"(max-device-aspect-ratio: 1/1)", true, false},
		{"(device-width)", true, true},
		{"(device-height)", true, true},
		{"(device-aspect-ratio)", true, true},
		{"(device-width: invalid)", false, false},
		{"(device-depth: 24)", false, false},
	} {
		if got := cssViewportFeatureCanEvaluate(tc.media, 800, 600); got != tc.valid {
			t.Errorf("cssViewportFeatureCanEvaluate(%q) = %v, want %v", tc.media, got, tc.valid)
		}
		if got := cssViewportFeatureMatches(tc.media, 800, 600); got != tc.match {
			t.Errorf("cssViewportFeatureMatches(%q) = %v, want %v", tc.media, got, tc.match)
		}
		if got := stylesheetMediaAppliesForViewport(tc.media, 800, 600); got != tc.match {
			t.Errorf("stylesheetMediaAppliesForViewport(%q) = %v, want %v", tc.media, got, tc.match)
		}
	}
	for _, tc := range []struct { media string; want bool }{
		{"(device-width >= 800px)", true},
		{"(600px < device-width)", true},
		{"(600px < device-width < 900px)", true},
		{"(device-height > 600px)", false},
		{"(device-aspect-ratio = 4/3)", true},
		{"not (device-width: 900px)", true},
		{"not (device-height: 600px)", false},
	} {
		if got := stylesheetMediaAppliesForViewport(tc.media, 800, 600); got != tc.want {
			t.Errorf("stylesheetMediaAppliesForViewport(%q) = %v, want %v", tc.media, got, tc.want)
		}
	}
}

func TestCSSViewportLightLevelMediaFeature(t *testing.T) {
	for _, tc := range []struct { media string; valid bool; match bool }{
		{"(light-level: normal)", true, true},
		{"(LIGHT-LEVEL: NORMAL)", true, true},
		{"(light-level: dim)", true, false},
		{"(light-level: washed)", true, false},
		{"(light-level: invalid)", false, false},
		{"(light-level)", false, false},
		{"(min-light-level: normal)", false, false},
		{"(light-level = normal)", false, false},
	} {
		if got := cssViewportFeatureCanEvaluate(tc.media, 800, 600); got != tc.valid {
			t.Errorf("cssViewportFeatureCanEvaluate(%q) = %v, want %v", tc.media, got, tc.valid)
		}
		if got := cssViewportFeatureMatches(tc.media, 800, 600); got != tc.match {
			t.Errorf("cssViewportFeatureMatches(%q) = %v, want %v", tc.media, got, tc.match)
		}
		if got := stylesheetMediaAppliesForViewport(tc.media, 800, 600); got != tc.match {
			t.Errorf("stylesheetMediaAppliesForViewport(%q) = %v, want %v", tc.media, got, tc.match)
		}
	}
	for _, tc := range []struct { media string; want bool }{
		{"not (light-level: dim)", true},
		{"not (light-level: normal)", false},
		{"screen and (light-level: normal)", true},
		{"screen and (light-level: washed)", false},
	} {
		if got := stylesheetMediaAppliesForViewport(tc.media, 800, 600); got != tc.want {
			t.Errorf("stylesheetMediaAppliesForViewport(%q) = %v, want %v", tc.media, got, tc.want)
		}
	}
}

func TestCSSViewportVideoColorGamutMediaFeature(t *testing.T) {
	for _, tc := range []struct { media string; valid, match bool }{
		{"(video-color-gamut: srgb)", true, true},
		{"(VIDEO-COLOR-GAMUT: SRGB)", true, true},
		{"(video-color-gamut: p3)", true, false},
		{"(video-color-gamut: rec2020)", true, false},
		{"(video-color-gamut: invalid)", false, false},
		{"(video-color-gamut)", false, false},
		{"(min-video-color-gamut: srgb)", false, false},
		{"(video-color-gamut = srgb)", false, false},
	} {
		if got := cssViewportFeatureCanEvaluate(tc.media, 800, 600); got != tc.valid {
			t.Errorf("cssViewportFeatureCanEvaluate(%q) = %v, want %v", tc.media, got, tc.valid)
		}
		if got := cssViewportFeatureMatches(tc.media, 800, 600); got != tc.match {
			t.Errorf("cssViewportFeatureMatches(%q) = %v, want %v", tc.media, got, tc.match)
		}
		if got := stylesheetMediaAppliesForViewport(tc.media, 800, 600); got != tc.match {
			t.Errorf("stylesheetMediaAppliesForViewport(%q) = %v, want %v", tc.media, got, tc.match)
		}
	}
	for _, tc := range []struct { media string; want bool }{
		{"not (video-color-gamut: p3)", true},
		{"not (video-color-gamut: srgb)", false},
		{"screen and (video-color-gamut: srgb)", true},
		{"screen and (video-color-gamut: rec2020)", false},
	} {
		if got := stylesheetMediaAppliesForViewport(tc.media, 800, 600); got != tc.want {
			t.Errorf("stylesheetMediaAppliesForViewport(%q) = %v, want %v", tc.media, got, tc.want)
		}
	}
}

func TestCSSViewportReversedNegativeRangeComparisons(t *testing.T) {
	for _, tc := range []struct {
		name string
		media string
		width, height int
		want bool
	}{
		{"width less-than negative lower bound", "(-1px < width)", 800, 600, true},
		{"width less-than-or-equal negative lower bound", "(-1px <= width)", 800, 600, true},
		{"width greater-than negative lower bound", "(-1px > width)", 800, 600, false},
		{"width greater-than-or-equal negative lower bound", "(-1px >= width)", 800, 600, false},
		{"height less-than negative lower bound", "(-1px < height)", 800, 600, true},
		{"height less-than-or-equal negative lower bound", "(-1px <= height)", 800, 600, true},
		{"height greater-than negative lower bound", "(-1px > height)", 800, 600, false},
		{"height greater-than-or-equal negative lower bound", "(-1px >= height)", 800, 600, false},
		{"zero width against negative bound", "(-1px < width)", 0, 600, true},
		{"zero height against negative bound", "(-1px < height)", 800, 0, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := cssViewportFeatureMatches(tc.media, tc.width, tc.height); got != tc.want {
				t.Errorf("cssViewportFeatureMatches(%q, %d, %d) = %v, want %v", tc.media, tc.width, tc.height, got, tc.want)
			}
		})
	}
}

func TestCSSViewportNegativeLowerBoundRangeChains(t *testing.T) {
	for _, tc := range []struct {
		name string
		media string
		width, height int
		valid, want bool
	}{
		{"width ascending negative lower bound", "(-1px < width < 900px)", 800, 600, true, true},
		{"width descending negative lower bound", "(900px > width > -1px)", 800, 600, true, true},
		{"height ascending negative lower bound", "(-1px < height < 700px)", 800, 600, true, true},
		{"height descending negative lower bound", "(700px > height > -1px)", 800, 600, true, true},
		{"min-width alias chain", "(-1px < min-width < 900px)", 800, 600, true, true},
		{"max-width alias chain", "(-1px < max-width < 900px)", 800, 600, true, true},
		{"min-height alias chain", "(-1px < min-height < 700px)", 800, 600, true, true},
		{"max-height alias chain", "(-1px < max-height < 700px)", 800, 600, true, true},
		{"min-width alias descending chain", "(900px > min-width > 700px)", 800, 600, true, true},
		{"max-width alias descending chain", "(900px > max-width > 700px)", 800, 600, true, true},
		{"min-height alias descending chain", "(700px > min-height > 500px)", 800, 600, true, true},
		{"max-height alias descending chain", "(700px > max-height > 500px)", 800, 600, true, true},
		{"min-width alias outside upper bound", "(700px < min-width < 750px)", 800, 600, true, false},
		{"max-height alias outside lower bound", "(700px > max-height > 650px)", 800, 600, true, false},
		{"zero width inclusive upper boundary", "(-1px < width <= 0px)", 0, 600, true, true},
		{"zero height inclusive upper boundary", "(-1px < height <= 0px)", 800, 0, true, true},
		{"zero width descending negative lower bound", "(900px > width > -1px)", 0, 600, true, true},
		{"zero height descending negative lower bound", "(700px > height > -1px)", 800, 0, true, true},
		{"zero width descending inclusive negative lower bound", "(900px >= width >= -0px)", 0, 600, true, true},
		{"zero height descending inclusive negative lower bound", "(700px >= height >= -0px)", 800, 0, true, true},
		{"zero width descending strict negative zero", "(900px >= width > -0px)", 0, 600, true, false},
		{"zero height descending strict negative zero", "(700px >= height > -0px)", 800, 0, true, false},
		{"zero min-width descending negative lower bound", "(900px > min-width > -1px)", 0, 600, true, true},
		{"zero max-width descending negative lower bound", "(900px > max-width > -1px)", 0, 600, true, true},
		{"zero min-height descending negative lower bound", "(700px > min-height > -1px)", 800, 0, true, true},
		{"zero max-height descending negative lower bound", "(700px > max-height > -1px)", 800, 0, true, true},
		{"zero width descending escaped negative rem bound", "(900px > width > -1r\\65 m)", 0, 600, true, true},
		{"zero height descending negative exponent zero bound", "(700px >= height >= -0e0px)", 800, 0, true, true},
		{"zero min-width ascending negative subnormal lower bound", "(-1e-320px < min-width <= 0px)", 0, 600, true, true},
		{"zero max-width ascending negative subnormal lower bound", "(-1e-320px < max-width <= 0px)", 0, 600, true, true},
		{"zero min-height ascending negative subnormal lower bound", "(-1e-320px < min-height <= 0px)", 800, 0, true, true},
		{"zero max-height ascending negative subnormal lower bound", "(-1e-320px < max-height <= 0px)", 800, 0, true, true},
		{"zero width ascending strict negative zero lower bound", "(-0e-320px < width <= 0px)", 0, 600, true, false},
		{"zero height ascending inclusive negative zero lower bound", "(-0e-320px <= height <= 0px)", 800, 0, true, true},
		{"zero width ascending strict zero upper bound", "(-1e-320px < width < 0px)", 0, 600, true, false},
		{"zero height ascending inclusive zero upper bound", "(-1e-320px < height <= 0px)", 800, 0, true, true},
		{"width outside upper boundary", "(-1px < width < 700px)", 800, 600, true, false},
		{"height outside upper boundary", "(-1px < height < 500px)", 800, 600, true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := cssViewportFeatureCanEvaluate(tc.media, tc.width, tc.height); got != tc.valid {
				t.Fatalf("cssViewportFeatureCanEvaluate(%q) = %v, want %v", tc.media, got, tc.valid)
			}
			if got := cssViewportFeatureMatches(tc.media, tc.width, tc.height); got != tc.want {
				t.Fatalf("cssViewportFeatureMatches(%q, %d, %d) = %v, want %v", tc.media, tc.width, tc.height, got, tc.want)
			}
			query := "screen and " + tc.media
			if got := stylesheetMediaAppliesForViewport(query, tc.width, tc.height); got != tc.want {
				t.Fatalf("stylesheetMediaAppliesForViewport(%q, %d, %d) = %v, want %v", query, tc.width, tc.height, got, tc.want)
			}
		})
	}
}

func TestStylesheetMediaAppliesForViewport(t *testing.T) {
	if got, ok := cssViewportRangeLength("-1px"); !ok || got != -1 {
		t.Fatalf("cssViewportRangeLength(-1px) = %v, %v; want -1, true", got, ok)
	}
	if !cssViewportFeatureMatches("(-1px < width)", 800, 600) {
		t.Fatal("reversed negative width range should match an 800px viewport")
	}
	for _, tc := range []struct {
		media string
		width, height int
		want bool
	}{
		{"screen and (min-width: 600px)", 800, 600, true},
		{"(min-width: 900px) or (max-width: 900px)", 800, 600, true},
		{"(min-width: 900px) or (max-width: 700px)", 800, 600, false},
		{"(min-width: 900px) or (max-width: 700px), (min-height: 500px)", 800, 600, true},
		{"(min-width: 900px) or (unknown-feature: value)", 800, 600, false},
		{"((min-width: 700px) and (max-width: 900px)) or (orientation: portrait)", 800, 600, true},
		{"((min-width: 900px) and (max-width: 1000px)) or (orientation: portrait)", 800, 600, false},
		{"((min-width: 900px) or (max-width: 900px)) or (unknown-feature: value)", 800, 600, false},
		{"(((min-width: 700px) and (max-width: 900px)) or (orientation: portrait)) or (hover: hover)", 800, 600, true},
		{"((not (orientation: portrait)) and (min-width: 700px)) or (hover: hover)", 800, 600, true},
		{"((NOT (orientation: portrait)) AND (MIN-WIDTH: 700PX)) OR (HOVER: HOVER)", 800, 600, true},
		{"((nOt (orientation: landscape)) and (min-width: 700px)) or (hover: hover)", 800, 600, false},
		{"((NOT (unknown-feature: value)) AND (MIN-WIDTH: 700PX)) OR (HOVER: HOVER)", 800, 600, false},
		{"not ((min-width: 700px) and (max-width: 900px))", 800, 600, false},
		{"not ((min-width: 900px) or (orientation: portrait))", 800, 600, true},
		{"not ((min-width: 700px) or (orientation: portrait))", 800, 600, false},
		{"not ((min-width: 900px) or (unknown-feature: value))", 800, 600, false},
		{"not ((min-width: 700px) and (max-width: 900px) or (orientation: portrait))", 800, 600, false},
		{"((not (orientation: landscape)) and (min-width: 700px)) or (hover: hover)", 800, 600, false},
		{"((not (unknown-feature: value)) and (min-width: 700px)) or (hover: hover)", 800, 600, false},
		{"((not not (orientation: portrait)) and (min-width: 700px)) or (hover: hover)", 800, 600, false},
		{"((min-width: 700px) and (max-width: 900px) or (orientation: portrait))", 800, 600, false},
		{"(min-width: 900px) and (max-height: 700px) or (hover: none)", 800, 600, false},
		{"screen and (min-width: 900px) or (max-width: 900px)", 800, 600, false},
		{"not (min-width: 900px)", 800, 600, true},
		{"not (min-width: 600px)", 800, 600, false},
		{"not/**/(min-width: 900px)", 800, 600, false},
		{"not/**/(min-width: 600px)", 800, 600, false},
		{"not/**/(orientation: diagonal)", 800, 600, false},
		{"not/**/(min-width: 900px) and (max-width: 900px)", 800, 600, false},
		{"not/**/(min-width: 900px), screen and (min-width: 700px)", 800, 600, true},
		{"not/**/(min-width: 900px)", 0, 0, false},
		{"not (min-width: 600px) and (max-width: 900px)", 800, 600, false},
		{"not (min-width: 900px) and (max-width: 900px)", 800, 600, false},
		{"only screen", 800, 600, true},
		{"only print", 800, 600, false},
		{"ONLY SCREEN", 800, 600, true},
		{"only all", 800, 600, true},
		{"only screen and (min-width: 600px)", 800, 600, true},
		{"only screen and (min-width: 900px)", 800, 600, false},
		{"only (min-width: 600px)", 800, 600, false},
		{"only unknown", 800, 600, false},
		{"only", 800, 600, false},
		{"not screen", 800, 600, false},
		{"not print", 800, 600, true},
		{"not all", 800, 600, false},
		{"NOT PRINT", 800, 600, true},
		{"not print and (min-width: 600px)", 800, 600, true},
		{"not print and (min-width: 900px)", 800, 600, true},
		{"not screen and (min-width: 600px)", 800, 600, false},
		{"not screen and (min-width: 900px)", 800, 600, true},
		{"not unknown", 800, 600, false},
		{"not only print", 800, 600, false},
		{"only not print", 800, 600, false},
		{"speech", 800, 600, false},
		{"aural", 800, 600, false},
		{"braille", 800, 600, false},
		{"embossed", 800, 600, false},
		{"handheld", 800, 600, false},
		{"projection", 800, 600, false},
		{"tty", 800, 600, false},
		{"tv", 800, 600, false},
		{"AURAL", 800, 600, false},
		{"SPEECH", 800, 600, false},
		{"BRAILLE", 800, 600, false},
		{"EMBOSSED", 800, 600, false},
		{"HANDHELD", 800, 600, false},
		{"PROJECTION", 800, 600, false},
		{"TTY", 800, 600, false},
		{"TV", 800, 600, false},
		{"NOT SPEECH", 800, 600, true},
		{"NOT HANDHELD", 800, 600, true},
		{"ONLY TV", 800, 600, false},
		{"NOT AURAL AND (MIN-WIDTH: 600PX)", 800, 600, true},
		{"NOT TV AND (MIN-WIDTH: 600PX)", 800, 600, true},
		{"SCREEN AND (MIN-WIDTH: 600PX)", 800, 600, true},
		{"SCREEN AND (MIN-WIDTH: 900PX)", 800, 600, false},
		{"ONLY SCREEN AND (MAX-HEIGHT: 600PX)", 800, 600, true},
		{"ONLY SCREEN AND (MAX-HEIGHT: 500PX)", 800, 600, false},
		{"(ORIENTATION: LANDSCAPE)", 800, 600, true},
		{"(ORIENTATION: PORTRAIT)", 800, 600, false},
		{"NOT (MIN-WIDTH: 900PX)", 800, 600, true},
		{"NOT (MIN-WIDTH: 600PX)", 800, 600, false},
		{"NOT SCREEN AND (MIN-WIDTH: 900PX)", 800, 600, true},
		{"NOT SCREEN AND (MIN-WIDTH: 600PX)", 800, 600, false},
		{"SCREEN AND (MIN-WIDTH: 600PX) AND (MAX-HEIGHT: 700PX)", 800, 600, true},
		{"SCREEN AND (MIN-WIDTH: 600PX) AND (MAX-HEIGHT: 500PX)", 800, 600, false},
		{"(WIDTH >= 700PX)", 800, 600, true},
		{"(WIDTH >= 900PX)", 800, 600, false},
		{"(600PX < WIDTH <= 900PX)", 800, 600, true},
		{"(600PX < WIDTH <= 700PX)", 800, 600, false},
		{"(RESOLUTION >= 1DPPX)", 800, 600, true},
		{"(RESOLUTION > 1DPPX)", 800, 600, false},
		{"(1DPPX <= RESOLUTION < 2DPPX)", 800, 600, true},
		{"(1DPPX < RESOLUTION < 2DPPX)", 800, 600, false},
		{"(ASPECT-RATIO >= 4/3)", 800, 600, true},
		{"(ASPECT-RATIO > 4/3)", 800, 600, false},
		{"(1/1 < ASPECT-RATIO <= 4/3)", 800, 600, true},
		{"(1/1 < ASPECT-RATIO < 4/3)", 800, 600, false},
		{"(RESOLUTION > -1DPPX)", 800, 600, true},
		{"(RESOLUTION >= -1DPPX)", 800, 600, true},
		{"(RESOLUTION = -1DPPX)", 800, 600, false},
		{"(RESOLUTION < -1DPPX)", 800, 600, false},
		{"(-1DPPX < RESOLUTION)", 800, 600, true},
		{"(-1DPPX >= RESOLUTION)", 800, 600, false},
		{"(-2DPPX < RESOLUTION < 2DPPX)", 800, 600, true},
		{"(-2DPPX < RESOLUTION <= 0.5DPPX)", 800, 600, false},
		{"(MIN-RESOLUTION: -1DPPX)", 800, 600, true},
		{"(MAX-RESOLUTION: -1DPPX)", 800, 600, false},
		{"(WIDTH >= -1PX)", 800, 600, false},
		{"(-1PX < WIDTH)", 800, 600, true},
		{"(-1PX < WIDTH <= 900PX)", 800, 600, true},
		{"(-1PX < WIDTH < 700PX)", 800, 600, false},
		{"(-1PX < HEIGHT)", 800, 600, true},

		// Chained width/height ranges cover both legal directions and strict
		// versus inclusive endpoints, including negative lower bounds.
		{"(-1PX < WIDTH < 900PX)", 800, 600, true},
		{"(-1PX < WIDTH <= 800PX)", 800, 600, true},
		{"(-1PX < WIDTH < 800PX)", 800, 600, false},
		{"(900PX > WIDTH > 700PX)", 800, 600, true},
		{"(900PX >= WIDTH >= 800PX)", 800, 600, true},
		{"(900PX > WIDTH > 800PX)", 800, 600, false},
		{"(-1PX < HEIGHT < 700PX)", 800, 600, true},
		{"(-1PX < HEIGHT <= 600PX)", 800, 600, true},
		{"(-1PX < HEIGHT < 600PX)", 800, 600, false},
		{"(700PX > HEIGHT > 500PX)", 800, 600, true},
		{"(600PX >= HEIGHT >= 600PX)", 800, 600, true},
		{"(700PX > HEIGHT > 600PX)", 800, 600, false},


		// Reversed one-sided MQ4 ranges preserve the source operand order
		// for every comparison operator, including exact equality boundaries.
		{"(900PX > WIDTH)", 800, 600, true},
		{"(700PX > WIDTH)", 800, 600, false},
		{"(800PX >= WIDTH)", 800, 600, true},
		{"(700PX >= WIDTH)", 800, 600, false},
		{"(700PX < WIDTH)", 800, 600, true},
		{"(900PX < WIDTH)", 800, 600, false},
		{"(800PX <= WIDTH)", 800, 600, true},
		{"(900PX <= WIDTH)", 800, 600, false},
		{"(800PX = WIDTH)", 800, 600, true},
		{"(900PX = WIDTH)", 800, 600, false},
		{"(700PX > HEIGHT)", 800, 600, true},
		{"(500PX > HEIGHT)", 800, 600, false},
		{"(600PX >= HEIGHT)", 800, 600, true},
		{"(500PX < HEIGHT)", 800, 600, true},
		{"(700PX < HEIGHT)", 800, 600, false},
		{"(600PX = HEIGHT)", 800, 600, true},

		{"(-1PX >= WIDTH)", 800, 600, false},
		{"NOT (RESOLUTION < -1DPPX)", 800, 600, true},
		{"NOT (RESOLUTION > -1DPPX)", 800, 600, false},
		{"not speech", 800, 600, true},
		{"not aural", 800, 600, true},
		{"not braille", 800, 600, true},
		{"not embossed", 800, 600, true},
		{"not handheld", 800, 600, true},
		{"not projection", 800, 600, true},
		{"not tty", 800, 600, true},
		{"not tv", 800, 600, true},
		{"only tv", 800, 600, false},
		{"not aural and (min-width: 600px)", 800, 600, true},
		{"not unknown and (min-width: 600px)", 800, 600, false},
		{"not unknown, screen", 800, 600, true},
		{"unknown, not print", 800, 600, true},
		{"not unknown, print", 800, 600, false},
		{"print, not unknown", 800, 600, false},
		{"screen, not unknown", 800, 600, true},
		{"only unknown, screen", 800, 600, true},
		{"unknown, only screen", 800, 600, true},
		{"not only print, screen", 800, 600, true},
		{"not screen, not print", 800, 600, true},
		{"print,  screen", 800, 600, true},
		{"print , screen", 800, 600, true},
		{"print,,screen and (min-width: 600px)", 800, 600, true},
		{",print", 800, 600, false},
		{"print,", 800, 600, false},
		{"screen   and\t(min-width: 600px)", 800, 600, true},
		{"screen\tand   (min-width: 600px)  and\t(max-height: 700px)", 800, 600, true},
		{"screen and (min-width: 600px) and (max-height: 500px)", 800, 600, false},
		{"screen and (prefers-color-scheme: dark)", 800, 600, false},
		{"screen and (max-width: 600px)", 800, 600, false},
		{"screen and (min-height: 600px)", 800, 600, true},
		{"screen and (max-height: 599px)", 800, 600, false},
		{"(width)", 800, 600, true},
		{"(height)", 800, 600, true},
		{"(aspect-ratio)", 800, 600, true},
		{"(ASPECT-RATIO)", 800, 600, true},
		{"(aspect-ratio)", 0, 600, false},
		{"(aspect-ratio)", 800, 0, false},
		{"not (aspect-ratio)", 0, 600, false},
		{"(orientation: portrait)", 800, 800, true},
		{"(orientation: landscape)", 800, 800, false},
		{"(aspect-ratio: 1/1)", 800, 800, true},
		{"(min-aspect-ratio: 1/1)", 800, 800, true},
		{"(max-aspect-ratio: 1/1)", 800, 800, true},
		{"(aspect-ratio = 1/1)", 800, 800, true},
		{"(1/1 = aspect-ratio)", 800, 800, true},
		{"(aspect-ratio > 1/1)", 800, 800, false},
		{"(aspect-ratio < 1/1)", 800, 800, false},
		{"(1/1 <= aspect-ratio <= 1/1)", 800, 800, true},
		{"(1/1 < aspect-ratio <= 4/3)", 800, 600, true},
		{"(1/1 <= aspect-ratio < 4/3)", 800, 600, false},
		{"(4/3 >= aspect-ratio >= 1/1)", 800, 600, true},
		{"(3/2 > aspect-ratio > 1/1)", 800, 600, true},
		{"(3/2 > aspect-ratio > 5/4)", 800, 600, true},
		{"(3/2 > aspect-ratio > 7/5)", 800, 600, false},
		{"(1/1 < aspect-ratio < 4/3)", 800, 600, false},
		{"(1/1 <= aspect-ratio <= 4/3)", 800, 600, true},
		{"(1/1 <= aspect-ratio <= 4/3)", 0, 600, false},
		{"(1/1 < aspect-ratio <= 1/1)", 800, 800, false},
		{"(aspect-ratio: 4/3)", 800, 800, false},
		{"(orientation: portrait)", 600, 800, true},
		{"(orientation: landscape)", 600, 800, false},
		{"not (resolution >= 2dppx)", 800, 600, true},
		{"not (resolution >= 1dppx)", 800, 600, false},
		{"not (resolution: 2dppx)", 800, 600, true},
		{"not (resolution: 1dppx)", 800, 600, false},
		{"not (resolution: 1)", 800, 600, false},
		{"(orientation: landscape)", 800, 600, true},
		{"(ORIENTATION: LANDSCAPE)", 800, 600, true},
		{"(Orientation: Portrait)", 800, 600, false},
		{"(orientation: diagonal)", 800, 600, false},
		{"(prefers-color-scheme: light)", 800, 600, true},
		{"(prefers-color-scheme: dark)", 800, 600, false},
		{"(prefers-color-scheme: no-preference)", 800, 600, false},
		{"(prefers-color-scheme: LIGHT)", 800, 600, true},
		{"(prefers-reduced-motion: no-preference)", 800, 600, true},
		{"(prefers-reduced-motion: reduce)", 800, 600, false},
		{"(prefers-reduced-motion: none)", 800, 600, false},
		{"(prefers-reduced-motion: NO-PREFERENCE)", 800, 600, true},
		{"not (prefers-color-scheme: dark)", 800, 600, true},
		{"not (prefers-reduced-motion: reduce)", 800, 600, true},
		{"(prefers-contrast: no-preference)", 800, 600, true},
		{"(prefers-contrast: more)", 800, 600, false},
		{"(prefers-contrast: less)", 800, 600, false},
		{"(prefers-contrast: custom)", 800, 600, false},
		{"(PREFERS-CONTRAST: NO-PREFERENCE)", 800, 600, true},
		{"(prefers-contrast: invalid)", 800, 600, false},
		{"(prefers-reduced-transparency: no-preference)", 800, 600, true},
		{"(prefers-reduced-transparency: reduce)", 800, 600, false},
		{"(PREFERS-REDUCED-TRANSPARENCY: REDUCE)", 800, 600, false},
		{"(prefers-reduced-transparency: invalid)", 800, 600, false},
		{"(prefers-reduced-data: no-preference)", 800, 600, true},
		{"(prefers-reduced-data: reduce)", 800, 600, false},
		{"(PREFERS-REDUCED-DATA: REDUCE)", 800, 600, false},
		{"(prefers-reduced-data: invalid)", 800, 600, false},
		{"not (prefers-reduced-data: reduce)", 800, 600, true},
		{"not (prefers-reduced-data: invalid)", 800, 600, false},
		{"(forced-colors: none)", 800, 600, true},
		{"(forced-colors: active)", 800, 600, false},
		{"(FORCED-COLORS: ACTIVE)", 800, 600, false},
		{"(forced-colors: invalid)", 800, 600, false},
		{"(inverted-colors: none)", 800, 600, true},
		{"(inverted-colors: inverted)", 800, 600, false},
		{"(INVERTED-COLORS: INVERTED)", 800, 600, false},
		{"(inverted-colors: invalid)", 800, 600, false},
		{"not (prefers-contrast: more)", 800, 600, true},
		{"not (prefers-contrast: invalid)", 800, 600, false},
		{"not (prefers-reduced-transparency: reduce)", 800, 600, true},
		{"not (forced-colors: active)", 800, 600, true},
		{"not (inverted-colors: inverted)", 800, 600, true},
		{"(hover: none)", 800, 600, true},
		{"(hover: hover)", 800, 600, false},
		{"(any-hover: none)", 800, 600, true},
		{"(any-hover: hover)", 800, 600, false},
		{"(pointer: none)", 800, 600, true},
		{"(pointer: coarse)", 800, 600, false},
		{"(pointer: fine)", 800, 600, false},
		{"(any-pointer: none)", 800, 600, true},
		{"(any-pointer: coarse)", 800, 600, false},
		{"(any-pointer: fine)", 800, 600, false},
		{"(HOVER: NONE)", 800, 600, true},
		{"(POINTER: NONE)", 800, 600, true},
		{"(hover: invalid)", 800, 600, false},
		{"(pointer: invalid)", 800, 600, false},
		{"not (hover: hover)", 800, 600, true},
		{"not (pointer: fine)", 800, 600, true},
		{"not (hover: invalid)", 800, 600, false},
		{"not (pointer: invalid)", 800, 600, false},
		{"(scan: progressive)", 800, 600, true},
		{"(scan: interlace)", 800, 600, false},
		{"(SCAN: PROGRESSIVE)", 800, 600, true},
		{"(scan: invalid)", 800, 600, false},
		{"(grid: 0)", 800, 600, true},
		{"(grid: 1)", 800, 600, false},
		{"(GRID: 0)", 800, 600, true},
		{"(grid: 2)", 800, 600, false},
		{"not (scan: interlace)", 800, 600, true},
		{"not (grid: 1)", 800, 600, true},
		{"not (scan: invalid)", 800, 600, false},
		{"not (grid: 2)", 800, 600, false},
		{"(color)", 800, 600, true},
		{"(color: 8)", 800, 600, true},
		{"(color: 24)", 800, 600, false},
		{"(min-color: 8)", 800, 600, true},
		{"(max-color: 7)", 800, 600, false},
		{"(min-color: 9)", 800, 600, false},
		{"(color: 08)", 800, 600, true},
		{"(color: -1)", 800, 600, false},
		{"(color: 8.0)", 800, 600, false},
		{"(monochrome)", 800, 600, false},
		{"(monochrome: 0)", 800, 600, true},
		{"(min-monochrome: 0)", 800, 600, true},
		{"(max-monochrome: 0)", 800, 600, true},
		{"(monochrome: 1)", 800, 600, false},
		{"(color-index)", 800, 600, false},
		{"(color-index: 0)", 800, 600, true},
		{"(min-color-index: 1)", 800, 600, false},
		{"(max-color-index: 0)", 800, 600, true},
		{"(color-index: 1)", 800, 600, false},
		{"(8 <= color)", 800, 600, true},
		{"(color > 7)", 800, 600, true},
		{"(7 < color < 9)", 800, 600, true},
		{"(7 < color <= 9)", 800, 600, true},
		{"(7 < color >= 9)", 800, 600, false},
		{"(9 >= color > 7)", 800, 600, true},
		{"(9 < color < 12)", 800, 600, false},
		{"(0 = monochrome)", 800, 600, true},
		{"(1 > color-index)", 800, 600, true},
		{"(7 < color < 9)", 800, 600, true},
		{"(7 < color < 8)", 800, 600, false},
		{"(color > 7.5)", 800, 600, false},
		{"(color > -1)", 800, 600, true},
		{"not (color: 7)", 800, 600, true},
		{"not (monochrome: 1)", 800, 600, true},
		{"not (color-index: 1)", 800, 600, true},
		{"not (color: invalid)", 800, 600, false},
		{"not (orientation: diagonal)", 800, 600, false},
		{"NOT (ORIENTATION: DIAGONAL)", 800, 600, false},
		{"not (orientation: landscape)", 0, 600, false},
		{"not (orientation: portrait)", 800, 0, false},
		{"(orientation: portrait)", 800, 600, false},
		{"(orientation: portrait)", 600, 600, true},
		{"(orientation: landscape)", 600, 600, false},
		{"(orientation: portrait)", 600, 800, true},
		{"(orientation: landscape)", 600, 800, false},
		{"(orientation: portrait)", 800, 600, false},
		{"(orientation: landscape)", 800, 600, true},
		{"(aspect-ratio: 4/3)", 800, 600, true},
		{"(aspect-ratio: 1.3333333333/1)", 800, 600, true},
		{"(max-aspect-ratio: 4/3)", 800, 600, true},
		{"(max-aspect-ratio: 1/1)", 800, 600, false},
		{"(min-aspect-ratio: 16/9)", 800, 600, false},
		{"all", 800, 600, true},
		{"print", 800, 600, false},
		{"not print", 800, 600, true},
		{"speech", 800, 600, false},
		{"not speech", 800, 600, true},
		{"only speech", 800, 600, false},
		{"not all", 800, 600, false},
		{"bogus", 800, 600, false},
		{"not bogus", 800, 600, false},
		{"only bogus", 800, 600, false},
		{"not bogus and (min-width: 600px)", 800, 600, false},
		{"only screen and (min-width: 700px)", 800, 600, true},
		{"not screen and (min-width: 700px)", 800, 600, false},
		{"not screen and (min-width: 900px)", 800, 600, true},
		{"print, screen and (min-width: 700px)", 800, 600, true},
		{"screen and (min-width: 900px)", 800, 600, false},
		{"NOT SCREEN AND (MIN-WIDTH: 900PX)", 800, 600, true},
		{"NOT SCREEN AND (MIN-WIDTH: 700PX)", 800, 600, false},
		{"ONLY SCREEN AND (MIN-WIDTH: 700PX)", 800, 600, true},
		{"screen /**/ and (min-width: 600px)", 800, 600, true},
		{"screen/**/and (min-width: 600px)", 800, 600, false},
		{"screen and (prefers-color-scheme: dark)", 800, 600, false},
		{"screen and (min-width: 700px)", 0, 0, false},
		{"not (min-width: 700px)", 0, 0, false},
		{"not (width)", 0, 600, false},
		{"not (height)", 800, 0, false},
		{"NOT SCREEN AND (MIN-WIDTH: 700PX)", 0, 0, false},
		{"NOT SCREEN AND (MIN-WIDTH: 700PX)", 0, 600, false},
		{"NOT SCREEN AND (MIN-HEIGHT: 700PX)", 800, 0, false},
	} {
		if got := stylesheetMediaAppliesForViewport(tc.media, tc.width, tc.height); got != tc.want {
			t.Errorf("stylesheetMediaAppliesForViewport(%q, %d, %d) = %v, want %v", tc.media, tc.width, tc.height, got, tc.want)
		}
	}
}

// TestStylesheetMediaAppliesViewportRangesAndUnits covers modern range
// syntax and CSS absolute/relative viewport length units.
func TestStylesheetMediaAppliesViewportRangesAndUnits(t *testing.T) {
	for _, tc := range []struct {
		media string
		width, height int
		want bool
	}{
		{"(width)", 800, 600, true},
		{"(height)", 800, 600, true},
		{"(width)", 0, 600, false},
		{"(height)", 800, 0, false},
		{"(WIDTH)", 800, 600, true},
		{"(aspect-ratio: 1)", 800, 800, true},
		{"(aspect-ratio: 1.3333333333)", 800, 600, true},
		{"(aspect-ratio: 0/1)", 800, 600, false},
		{"(min-aspect-ratio: 0)", 800, 600, true},
		{"(aspect-ratio: 4/0)", 800, 600, false},
		{"(aspect-ratio >= 1)", 800, 600, true},
		{"(aspect-ratio >= 1)", 800, 800, true},
		{"(1 <= aspect-ratio)", 800, 800, true},
		{"(1 < aspect-ratio < 2)", 800, 600, true},
		{"(aspect-ratio >= 4/3)", 800, 600, true},
		{"(aspect-ratio > 4/3)", 800, 600, false},
		{"(4/3 <= aspect-ratio)", 800, 600, true},
		{"(16/9 > aspect-ratio)", 800, 600, true},
		{"(1/1 < aspect-ratio < 2/1)", 800, 600, true},
		{"(4/3 <= aspect-ratio <= 16/9)", 800, 600, true},
		{"(aspect-ratio >= 4/0)", 800, 600, false},
		{"(aspect-ratio >= 4/3)", 0, 600, false},
		{"(aspect-ratio >= 4/3)", 800, 0, false},
		{"(width >= 600px)", 800, 600, true},
		{"(width >= 0)", 800, 600, true},
		{"(width = 0)", 800, 600, false},
		{"(0 < width)", 800, 600, true},
		{"(0 <= width <= 800px)", 800, 600, true},
		{"(width >= 1)", 800, 600, false},
		{"(width > 800px)", 800, 600, false},
		{"(600px < width)", 800, 600, true},
		{"(800px <= width)", 800, 600, true},
		{"(width < 900px)", 800, 600, true},
		{"(width = 800px)", 800, 600, true},
		{"(600px < width < 900px)", 800, 600, true},
		{"(600px <= width <= 800px)", 800, 600, true},
		{"(width >= 50em)", 800, 600, true},
		{"(width = 50rem)", 800, 600, true},
		{"(width >= 8.333in)", 800, 600, true},
		{"(width >= 20cm)", 800, 600, true},
		{"(width >= 200mm)", 800, 600, true},
		{"(width >= 600pt)", 800, 600, true},
		{"(width >= 37.5pc)", 800, 600, true},
		{"(width >= 600q)", 800, 600, true},
		{"(width >= -1px)", 800, 600, false},
		{"(width >= NaNpx)", 800, 600, false},
		{"(width <= Infpx)", 800, 600, false},
		{"(NaNpx < width)", 800, 600, false},
		{"(600px < width < Infpx)", 800, 600, false},
		{"(600px < width < 900px)", 500, 600, false},
		{"(900px > width > 600px)", 800, 600, true},
		{"(width >= 10vw)", 800, 600, false},
		{"(resolution)", 800, 600, true},
		{"(resolution: 1dppx)", 800, 600, true},
		{"(resolution: 96dpi)", 800, 600, true},
		{"(resolution: 37.7952755906dpcm)", 800, 600, true},
		{"(resolution: 37.7952756dpcm)", 800, 600, false},
		{"(37.7952755906dpcm <= resolution)", 800, 600, true},
		{"(37.7952756dpcm <= resolution)", 800, 600, false},
		{"(min-resolution: 96dpi)", 800, 600, true},
		{"(max-resolution: 1dppx)", 800, 600, true},
		{"(min-resolution: 1.01dppx)", 800, 600, false},
		{"(max-resolution: 95dpi)", 800, 600, false},
		{"(resolution >= 1dppx)", 800, 600, true},
		{"(96dpi <= resolution)", 800, 600, true},
		{"(0.9dppx < resolution < 1.1dppx)", 800, 600, true},
		{"(96dpi <= resolution <= 120dpi)", 800, 600, true},
		{"(resolution >= 4/3)", 800, 600, false},
		{"(resolution >= NaNdppx)", 800, 600, false},
		{"(resolution >= -1dpi)", 800, 600, true},
		{"(resolution >= 1)", 800, 600, false},
		{"(resolution >= 1dppx)", 0, 0, true},
		{"(height >= 400px)", 800, 600, true},
		{"(height > 600px)", 800, 600, false},
		{"(400px < height)", 800, 600, true},
		{"(600px >= height)", 800, 600, true},
		{"(height < 700px)", 800, 600, true},
		{"(400px < height < 700px)", 800, 600, true},
		{"(700px > height > 400px)", 800, 600, true},
		{"(height >= 50em)", 800, 600, false},
		{"(height = 37.5rem)", 800, 600, true},
		{"(height >= -1px)", 800, 600, false},
		{"(height >= NaNpx)", 800, 600, false},
		{"(400px < height < Infpx)", 800, 600, false},
		{"(height >= 400px)", 800, 0, false},
		{"(400px < height < 700px)", 800, 0, false},
	} {
		if got := stylesheetMediaAppliesForViewport(tc.media, tc.width, tc.height); got != tc.want {
			t.Errorf("stylesheetMediaAppliesForViewport(%q, %d, %d) = %v, want %v", tc.media, tc.width, tc.height, got, tc.want)
		}
	}
}

func TestDiscoverBackgroundImageResources(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><head><style>
		.hero { background-image: url("../images/hero.png"); }
		.card { background-image: url("../images/hero.png"), url('/shared.png'); }
		@media print { .print-only { background-image: url('/print.png'); } }
	</style></head><body>
		<div class="hero"></div><div class="card"></div>
		<div class="print-only"></div>
		<template><div style="background-image:url('/inert.png')"></div></template>
	</body></html>`))
	if err != nil { t.Fatal(err) }
	base, _ := url.Parse("https://example.test/pages/index.html")
	requests := doc.DiscoverBackgroundImageResources(base)
	if len(requests) != 2 {
		t.Fatalf("background requests = %#v, want two deduplicated URLs", requests)
	}
	if got, want := requests[0].URL.String(), "https://example.test/images/hero.png"; got != want {
		t.Errorf("first background URL = %q, want %q", got, want)
	}
	if len(requests[0].nodes) != 2 {
		t.Errorf("shared background consumers = %d, want 2", len(requests[0].nodes))
	}
	if got, want := requests[1].URL.String(), "https://example.test/shared.png"; got != want {
		t.Errorf("second background URL = %q, want %q", got, want)
	}
	if requests[0].Initiator != "css-background-image" {
		t.Errorf("initiator = %q, want css-background-image", requests[0].Initiator)
	}
}

func TestDiscoverBackgroundImageResourcesUsesWinningStylesheetOrigin(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><head><link rel="stylesheet" href="/css/site.css"></head><body>
		<div class="external" id="external"></div>
		<div class="external" id="inline" style="background-image:url('../inline.png')"></div>
	</body></html>`))
	if err != nil { t.Fatal(err) }
	documentURL, _ := url.Parse("https://example.test/pages/index.html")
	stylesheetURL, _ := url.Parse("https://cdn.example/assets/css/site.css")
	link := doc.QuerySelector("link").node
	doc.parsedStyleSheets = map[*xhtml.Node][]cssRule{
		link: parseCSS(".external { background-image: url('../images/bg.png'); }", 0),
	}
	doc.stylesheetBaseURLs = map[*xhtml.Node]*url.URL{link: stylesheetURL}

	requests := doc.DiscoverBackgroundImageResources(documentURL)
	if len(requests) != 2 { t.Fatalf("background requests = %#v, want external and inline URLs", requests) }
	if got, want := requests[0].URL.String(), "https://cdn.example/assets/images/bg.png"; got != want {
		t.Errorf("external stylesheet background URL = %q, want %q", got, want)
	}
	if got, want := requests[1].URL.String(), "https://example.test/inline.png"; got != want {
		t.Errorf("inline style background URL = %q, want %q", got, want)
	}
}

func TestDiscoverBackgroundImageResourcesSkipsInvalidAndUnsupportedURLs(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<div style="background-image:linear-gradient(red, blue), url(data:image/png;base64,AAAA), url(javascript:alert(1)), url(https://example.test/a.png)"></div>`))
	if err != nil { t.Fatal(err) }
	base, _ := url.Parse("https://example.test/index.html")
	requests := doc.DiscoverBackgroundImageResources(base)
	if len(requests) != 1 || requests[0].URL.String() != "https://example.test/a.png" {
		t.Fatalf("background requests = %#v, want only the HTTP(S) URL", requests)
	}
}

// TestDiscoverResourcesForViewport filters stylesheet links with viewport
// feature queries before any network request is made.
func TestDiscoverResourcesForViewport(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><head>
<link rel="stylesheet" href="/wide.css" media="screen and (min-width: 700px)">
<link rel="stylesheet" href="/narrow.css" media="screen and (max-width: 699px)">
<link rel="stylesheet" href="/portrait.css" media="(orientation: portrait)">
<link rel="stylesheet" href="/unknown.css" media="(prefers-color-scheme: dark)">
<link rel="stylesheet" href="/data-default.css" media="screen and (prefers-reduced-data: no-preference)">
<link rel="stylesheet" href="/data-reduced.css" media="(prefers-reduced-data: reduce)">
<link rel="stylesheet" href="/contrast-default.css" media="(prefers-contrast: no-preference)">
<link rel="stylesheet" href="/data-negated.css" media="not (prefers-reduced-data: reduce)">
</head><body></body></html>`))
	if err != nil { t.Fatal(err) }
	base, err := url.Parse("https://example.test/")
	if err != nil { t.Fatal(err) }
	got := doc.DiscoverResourcesForViewport(base, 800, 600)
	wantPaths := []string{"/wide.css", "/data-default.css", "/contrast-default.css", "/data-negated.css"}
	if len(got.Resources) != len(wantPaths) {
		t.Fatalf("viewport stylesheet resources = %#v, want paths %v", got.Resources, wantPaths)
	}
	for i, wantPath := range wantPaths {
		if got.Resources[i].URL.Path != wantPath {
			t.Errorf("viewport stylesheet resource[%d] = %q, want %q", i, got.Resources[i].URL.Path, wantPath)
		}
	}
}


// TestNavigateCSSImportMediaUsesViewport verifies @import media conditions
// are evaluated against the same viewport as linked stylesheet discovery.
// newInitializedPipelineTestPage creates a page with the same fully initialized
// browser context used by normal callers while allowing tests to replace pipeline hooks.
func newInitializedPipelineTestPage(t *testing.T, client *http.Client, userAgent string) *Page {
	t.Helper()
	browser, err := New(WithHTTPClient(client))
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	t.Cleanup(func() { _ = browser.Close() })
	page, err := browser.NewPage()
	if err != nil {
		t.Fatalf("NewPage: %v", err)
	}
	page.pipeline = newPagePipeline(client, userAgent)
	return page
}

func TestNavigateCSSImportMediaUsesViewport(t *testing.T) {
	hits := make(map[string]int)
	var hitsMu sync.Mutex
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hitsMu.Lock()
		hits[r.URL.Path]++
		hitsMu.Unlock()
		w.Header().Set("Content-Type", "text/css")
		switch r.URL.Path {
		case "/":
			w.Header().Set("Content-Type", "text/html")
			_, _ = w.Write([]byte(`<html><head><link rel="stylesheet" href="/main.css"></head><body></body></html>`))
		case "/main.css":
			_, _ = w.Write([]byte(`@import "wide.css" screen and (min-width: 700px);
@import "narrow.css" screen and (max-width: 699px);
@import "motion-default.css" screen and (prefers-reduced-motion: no-preference);
@import "scheme-light.css" screen and (prefers-color-scheme: light);
@import "transparency-default.css" screen and (prefers-reduced-transparency: no-preference);
@import "data-reduced.css" screen and (prefers-reduced-data: reduce);`))
		case "/wide.css":
			_, _ = w.Write([]byte(`@import "nested-motion.css" screen and (prefers-reduced-motion: no-preference);
@import "nested-data.css" screen and (prefers-reduced-data: reduce);
.wide { color: red; }`))
		case "/nested-motion.css":
			_, _ = w.Write([]byte(`.nested-motion { transition-duration: 1s; }`))
		case "/nested-data.css":
			_, _ = w.Write([]byte(`.nested-data { image-rendering: pixelated; }`))
		case "/narrow.css":
			_, _ = w.Write([]byte(`.narrow { color: blue; }`))
		case "/motion-default.css":
			_, _ = w.Write([]byte(`.motion-default { animation-duration: 1s; }`))
		case "/scheme-light.css":
			_, _ = w.Write([]byte(`.scheme-light { color-scheme: light; }`))
		case "/transparency-default.css":
			_, _ = w.Write([]byte(`.transparency-default { opacity: 1; }`))
		case "/data-reduced.css":
			_, _ = w.Write([]byte(`.data-reduced { image-rendering: pixelated; }`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	client := server.Client()
	page := newInitializedPipelineTestPage(t, client, "viewport-import-test")
	page.renderConfig = RenderConfig{ViewportWidth: 800, ViewportHeight: 600}
	if err := page.Navigate(context.Background(), server.URL+"/"); err != nil {
		t.Fatalf("Navigate: %v", err)
	}
	if len(page.document.externalStyleSheets) != 1 {
		t.Fatalf("external stylesheet entries = %d, want 1", len(page.document.externalStyleSheets))
	}
	for _, source := range page.document.externalStyleSheets {
		for _, selector := range []string{".wide", ".motion-default", ".scheme-light", ".transparency-default", ".nested-motion"} {
			if !strings.Contains(source, selector) {
				t.Errorf("matching import %s missing from stylesheet: %q", selector, source)
			}
		}
		for _, selector := range []string{".narrow", ".data-reduced", ".nested-data"} {
			if strings.Contains(source, selector) {
				t.Errorf("non-matching import %s unexpectedly loaded: %q", selector, source)
			}
		}
	}
	hitsMu.Lock()
	defer hitsMu.Unlock()
	for path, want := range map[string]int{
		"/wide.css": 1,
		"/nested-motion.css": 1,
		"/nested-data.css": 0,
		"/motion-default.css": 1,
		"/scheme-light.css": 1,
		"/transparency-default.css": 1,
		"/narrow.css": 0,
		"/data-reduced.css": 0,
	} {
		if hits[path] != want {
			t.Errorf("requests for %s = %d, want %d", path, hits[path], want)
		}
	}
}


func TestNavigateLoadsImportsFromEmbeddedStylesheets(t *testing.T) {
	var importHits int
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/index.html":
			w.Header().Set("Content-Type", "text/html")
			_, _ = w.Write([]byte(`<html><head><style>@import "/theme.css"; .target { background-color: blue; }</style></head><body><p class="target">x</p></body></html>`))
		case "/theme.css":
			importHits++
			w.Header().Set("Content-Type", "text/css")
			_, _ = w.Write([]byte(".target { color: red; }"))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	client := server.Client()
	page := newInitializedPipelineTestPage(t, client, "inline-css-import-test")
	if err := page.Navigate(context.Background(), server.URL+"/index.html"); err != nil {
		t.Fatalf("Navigate: %v", err)
	}
	if importHits != 1 { t.Fatalf("inline stylesheet import hits = %d, want 1", importHits) }
	style, err := page.Document().ComputedStyle(".target")
	if err != nil { t.Fatalf("ComputedStyle: %v", err) }
	if got, ok := style.Get("color"); !ok || got != "red" {
		t.Fatalf("imported inline style color = %q (present %v), want red", got, ok)
	}
	if got, ok := style.Get("background-color"); !ok || got != "blue" {
		t.Fatalf("inline style background-color = %q (present %v), want blue", got, ok)
	}
}


// TestNavigatePreservesInterleavedStylesheetDocumentOrder verifies that
// external stylesheet loading does not reorder the CSS cascade relative to
// embedded style elements in the document tree.
func TestNavigatePreservesInterleavedStylesheetDocumentOrder(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/embedded-first.html":
			_, _ = w.Write([]byte(`<html><head>
<style>.target { color: red; }</style>
<link rel="stylesheet" href="/blue.css">
</head><body><p class="target">value</p></body></html>`))
		case "/linked-first.html":
			_, _ = w.Write([]byte(`<html><head>
<link rel="stylesheet" href="/blue.css">
<style>.target { color: red; }</style>
</head><body><p class="target">value</p></body></html>`))
		case "/blue.css":
			w.Header().Set("Content-Type", "text/css")
			_, _ = w.Write([]byte(".target { color: blue; }"))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	client := server.Client()
	page := newInitializedPipelineTestPage(t, client, "stylesheet-order-test")
	for _, tc := range []struct {
		path string
		want string
	}{
		{path: "/embedded-first.html", want: "blue"},
		{path: "/linked-first.html", want: "red"},
	} {
		t.Run(tc.path, func(t *testing.T) {
			if err := page.Navigate(context.Background(), server.URL+tc.path); err != nil {
				t.Fatalf("Navigate: %v", err)
			}
			style, err := page.Document().ComputedStyle(".target")
			if err != nil {
				t.Fatalf("ComputedStyle: %v", err)
			}
			if got, ok := style.Get("color"); !ok || got != tc.want {
				t.Fatalf("computed color = %q (present %v), want %q", got, ok, tc.want)
			}
		})
	}
}

// TestNavigatePreservesInlineImportCascadePositions verifies that imports in
// embedded style blocks resolve against the document URL and occupy the
// importing block's position in the document cascade.
func TestNavigatePreservesInlineImportCascadePositions(t *testing.T) {
	hits := make(map[string]int)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits[r.URL.Path]++
		w.Header().Set("Content-Type", "text/css")
		switch r.URL.Path {
		case "/pages/index.html":
			w.Header().Set("Content-Type", "text/html")
			_, _ = w.Write([]byte(`<html><head>
<style>@import "styles/first.css"; .target { color: green; }</style>
<link rel="stylesheet" href="/styles/middle.css">
<style>@import "styles/last.css";</style>
</head><body><p class="target">value</p></body></html>`))
		case "/pages/styles/first.css":
			_, _ = w.Write([]byte(`.target { color: red; }`))
		case "/styles/middle.css":
			_, _ = w.Write([]byte(`.target { color: blue; }`))
		case "/pages/styles/last.css":
			_, _ = w.Write([]byte(`.target { color: purple; }`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	client := server.Client()
	page := newInitializedPipelineTestPage(t, client, "inline-import-order-test")
	if err := page.Navigate(context.Background(), server.URL+"/pages/index.html"); err != nil {
		t.Fatalf("Navigate: %v", err)
	}
	for path, want := range map[string]int{
		"/pages/styles/first.css": 1,
		"/styles/middle.css": 1,
		"/pages/styles/last.css": 1,
	} {
		if hits[path] != want { t.Errorf("requests for %s = %d, want %d", path, hits[path], want) }
	}
	style, err := page.Document().ComputedStyle(".target")
	if err != nil { t.Fatalf("ComputedStyle: %v", err) }
	if got, ok := style.Get("color"); !ok || got != "purple" {
		t.Fatalf("computed color = %q (present %v), want purple from the last embedded import", got, ok)
	}
}

// TestNavigateResolvesNestedImportsFromEachRedirectedStylesheetURL verifies
// every imported stylesheet uses its own final response URL as the base for
// the next relative @import, including multiple redirect hops.
func TestNavigateResolvesNestedImportsFromEachRedirectedStylesheetURL(t *testing.T) {
	var imageData bytes.Buffer
	pixel := image.NewRGBA(image.Rect(0, 0, 1, 1))
	pixel.Set(0, 0, color.RGBA{R: 255, A: 255})
	if err := png.Encode(&imageData, pixel); err != nil { t.Fatal(err) }
	hits := make(map[string]int)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits[r.URL.Path]++
		switch r.URL.Path {
		case "/index.html":
			w.Header().Set("Content-Type", "text/html")
			_, _ = w.Write([]byte(`<link rel="stylesheet" href="/assets/entry.css"><p class="target">x</p>`))
		case "/assets/entry.css":
			http.Redirect(w, r, "/cdn/v3/main.css", http.StatusFound)
		case "/cdn/v3/main.css":
			w.Header().Set("Content-Type", "text/css")
			_, _ = w.Write([]byte(`@import "parts/colors.css"; .target { background-color: yellow; }`))
		case "/cdn/v3/parts/colors.css":
			http.Redirect(w, r, "/shared/v4/colors.css", http.StatusTemporaryRedirect)
		case "/shared/v4/colors.css":
			w.Header().Set("Content-Type", "text/css")
			_, _ = w.Write([]byte(`@import "tokens/base.css"; .target { color: blue; }`))
		case "/shared/v4/tokens/base.css":
			w.Header().Set("Content-Type", "text/css")
			_, _ = w.Write([]byte(`.target { font-size: 21px; background-image: url("../img/bg.png"); }`))
		case "/shared/v4/img/bg.png":
			w.Header().Set("Content-Type", "image/png")
			_, _ = w.Write(imageData.Bytes())
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	client := server.Client()
	page := newInitializedPipelineTestPage(t, client, "redirected-css-import-test")
	if err := page.Navigate(context.Background(), server.URL+"/index.html"); err != nil {
		t.Fatalf("Navigate: %v", err)
	}
	for path, want := range map[string]int{
		"/assets/entry.css": 1,
		"/cdn/v3/main.css": 1,
		"/cdn/v3/parts/colors.css": 1,
		"/shared/v4/colors.css": 1,
		"/shared/v4/tokens/base.css": 1,
		"/shared/v4/img/bg.png": 1,
	} {
		if hits[path] != want { t.Errorf("requests for %s = %d, want %d", path, hits[path], want) }
	}
	style, err := page.Document().ComputedStyle(".target")
	if err != nil { t.Fatalf("ComputedStyle: %v", err) }
	for property, want := range map[string]string{
		"color": "blue", "background-color": "yellow", "font-size": "21px",
	} {
		if got, ok := style.Get(property); !ok || got != want {
			t.Errorf("computed %s = %q (present %v), want %q", property, got, ok, want)
		}
	}
}

// TestNavigateReusesImportedStylesheetAcrossDocumentStylesheets verifies a
// navigation-wide import cache avoids duplicate fetches while preserving each
// importing stylesheet's distinct cascade position.
func TestNavigateReusesImportedStylesheetAcrossDocumentStylesheets(t *testing.T) {
	hits := make(map[string]int)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits[r.URL.Path]++
		w.Header().Set("Content-Type", "text/css")
		switch r.URL.Path {
		case "/index.html":
			w.Header().Set("Content-Type", "text/html")
			_, _ = w.Write([]byte(`<html><head><link rel="stylesheet" href="/one.css"><link rel="stylesheet" href="/two.css"><style>@import "/shared.css"; .target { color: purple; }</style></head><body><p class="target">x</p></body></html>`))
		case "/one.css":
			_, _ = w.Write([]byte(`@import "/shared.css"; .target { color: green; }`))
		case "/two.css":
			_, _ = w.Write([]byte(`@import "/shared.css"; .target { color: blue; }`))
		case "/shared.css":
			_, _ = w.Write([]byte(`.target { background-color: yellow; }`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	client := server.Client()
	page := newInitializedPipelineTestPage(t, client, "css-import-cache-test")
	if err := page.Navigate(context.Background(), server.URL+"/index.html"); err != nil {
		t.Fatalf("Navigate: %v", err)
	}
	for path, want := range map[string]int{"/one.css": 1, "/two.css": 1, "/shared.css": 1} {
		if hits[path] != want { t.Errorf("requests for %s = %d, want %d", path, hits[path], want) }
	}
	style, err := page.Document().ComputedStyle(".target")
	if err != nil { t.Fatalf("ComputedStyle: %v", err) }
	if got, ok := style.Get("color"); !ok || got != "purple" {
		t.Errorf("computed color = %q (present %v), want purple from the last importing style block", got, ok)
	}
	if got, ok := style.Get("background-color"); !ok || got != "yellow" {
		t.Errorf("computed background-color = %q (present %v), want yellow from the shared import", got, ok)
	}
}

// TestNavigateDeduplicatesCSSImportsWithDifferentFragments verifies URL
// fragments do not split the fetch/cache identity of a stylesheet resource.
func TestNavigateDeduplicatesCSSImportsWithDifferentFragments(t *testing.T) {
	hits := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/index.html":
			w.Header().Set("Content-Type", "text/html")
			_, _ = w.Write([]byte(`<link rel="stylesheet" href="/main.css">`))
		case "/main.css":
			w.Header().Set("Content-Type", "text/css")
			_, _ = w.Write([]byte(`@import "/shared.css#first"; @import "/shared.css#second";`))
		case "/shared.css":
			hits++
			w.Header().Set("Content-Type", "text/css")
			_, _ = w.Write([]byte(`.target { color: teal; }`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	client := server.Client()
	page := newInitializedPipelineTestPage(t, client, "css-import-fragment-cache-test")
	if err := page.Navigate(context.Background(), server.URL+"/index.html"); err != nil {
		t.Fatalf("Navigate: %v", err)
	}
	if hits != 1 { t.Fatalf("shared stylesheet requests = %d, want 1", hits) }
	if got := len(collectCSSRules(page.Document())); got != 2 {
		t.Fatalf("expanded CSS rule count = %d, want 2 (both import positions retained)", got)
	}
}

// TestNavigateSharesCSSImportCacheAcrossTopLevelStylesheets verifies one
// imported URL is fetched once when referenced by separate top-level stylesheets,
// while its rules remain present at both cascade positions.
func TestNavigateSharesCSSImportCacheAcrossTopLevelStylesheets(t *testing.T) {
	var sharedHits atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/index.html":
			w.Header().Set("Content-Type", "text/html")
			_, _ = w.Write([]byte(`<html><head><link rel="stylesheet" href="/first.css"><link rel="stylesheet" href="/second.css"></head><body><p class="target">x</p></body></html>`))
		case "/first.css":
			w.Header().Set("Content-Type", "text/css")
			_, _ = w.Write([]byte(`@import "/shared.css"; .target { color: red; }`))
		case "/second.css":
			w.Header().Set("Content-Type", "text/css")
			_, _ = w.Write([]byte(`@import "/shared.css"; .target { background-color: blue; }`))
		case "/shared.css":
			sharedHits.Add(1)
			w.Header().Set("Content-Type", "text/css")
			_, _ = w.Write([]byte(`.target { font-size: 18px; }`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	client := server.Client()
	page := newInitializedPipelineTestPage(t, client, "css-import-shared-top-level-cache-test")
	if err := page.Navigate(context.Background(), server.URL+"/index.html"); err != nil {
		t.Fatalf("Navigate: %v", err)
	}
	if got := sharedHits.Load(); got != 1 {
		t.Fatalf("shared stylesheet requests = %d, want 1 across top-level stylesheets", got)
	}
	style, err := page.Document().ComputedStyle(".target")
	if err != nil { t.Fatalf("ComputedStyle: %v", err) }
	for property, want := range map[string]string{
		"color": "red", "background-color": "blue", "font-size": "18px",
	} {
		if got, ok := style.Get(property); !ok || got != want {
			t.Errorf("computed %s = %q (present %v), want %q", property, got, ok, want)
		}
	}
	if got := len(collectCSSRules(page.Document())); got != 4 {
		t.Errorf("expanded CSS rule count = %d, want 4 (shared rules retained in both stylesheets)", got)
	}
}

// TestNavigateReusesCanonicalCSSImportExpansionAfterRedirects verifies
// distinct import aliases that redirect to one canonical stylesheet reuse its
// already-expanded nested imports and preserve each parent's cascade.
func TestNavigateReusesCanonicalCSSImportExpansionAfterRedirects(t *testing.T) {
	var aliasA, aliasB, canonical, nested atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/index.html":
			_, _ = w.Write([]byte(`<link rel="stylesheet" href="/first.css"><link rel="stylesheet" href="/second.css"><p class="target">x</p>`))
		case "/first.css":
			_, _ = w.Write([]byte(`@import "/alias-a.css"; .target { color: red; }`))
		case "/second.css":
			_, _ = w.Write([]byte(`@import "/alias-b.css"; .target { background-color: blue; }`))
		case "/alias-a.css":
			aliasA.Add(1)
			http.Redirect(w, r, "/canonical/shared.css", http.StatusFound)
		case "/alias-b.css":
			aliasB.Add(1)
			http.Redirect(w, r, "/canonical/shared.css", http.StatusFound)
		case "/canonical/shared.css":
			canonical.Add(1)
			_, _ = w.Write([]byte(`@import "/nested.css"; .target { font-size: 18px; }`))
		case "/nested.css":
			nested.Add(1)
			_, _ = w.Write([]byte(`.target { line-height: 1.5; }`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	client := server.Client()
	page := newInitializedPipelineTestPage(t, client, "css-import-redirect-alias-cache-test")
	if err := page.Navigate(context.Background(), server.URL+"/index.html"); err != nil {
		t.Fatalf("Navigate: %v", err)
	}
	for name, check := range map[string]struct{ got, want int32 }{
		"alias A": {aliasA.Load(), 1}, "alias B": {aliasB.Load(), 1},
		// Both aliases must be fetched to discover their redirects. The
		// canonical response is therefore observed twice, but its nested
		// stylesheet must only be traversed and fetched once.
		"canonical stylesheet": {canonical.Load(), 2}, "nested stylesheet": {nested.Load(), 1},
	} {
		if check.got != check.want { t.Errorf("%s requests = %d, want %d", name, check.got, check.want) }
	}
	style, err := page.Document().ComputedStyle(".target")
	if err != nil { t.Fatalf("ComputedStyle: %v", err) }
	for property, want := range map[string]string{
		"color": "red", "background-color": "blue", "font-size": "18px", "line-height": "1.5",
	} {
		if got, ok := style.Get(property); !ok || got != want {
			t.Errorf("computed %s = %q (present %v), want %q", property, got, ok, want)
		}
	}
}

// TestNavigateCSSImportRedirectToAncestorStopsCycle verifies that a redirect
// whose final URL is already in the active import ancestry is treated as a cycle.
func TestNavigateCSSImportRedirectToAncestorStopsCycle(t *testing.T) {
	var rootHits, aliasAHits, nestedHits, aliasRootHits atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/index.html":
			_, _ = w.Write([]byte(`<link rel="stylesheet" href="/root.css"><p class="root nested">x</p>`))
		case "/root.css":
			rootHits.Add(1)
			_, _ = w.Write([]byte(`@import "/alias-a.css"; .root { color: green; }`))
		case "/alias-a.css":
			aliasAHits.Add(1)
			http.Redirect(w, r, "/nested/a.css", http.StatusFound)
		case "/nested/a.css":
			nestedHits.Add(1)
			_, _ = w.Write([]byte(`@import "/alias-root.css"; .nested { font-size: 17px; }`))
		case "/alias-root.css":
			aliasRootHits.Add(1)
			http.Redirect(w, r, "/root.css", http.StatusFound)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	client := server.Client()
	page := newInitializedPipelineTestPage(t, client, "css-import-redirect-ancestor-cycle-test")
	if err := page.Navigate(context.Background(), server.URL+"/index.html"); err != nil {
		t.Fatalf("Navigate: redirect back to an ancestor should be skipped, got %v", err)
	}
	for name, check := range map[string]struct{ got, want int32 }{
		"root stylesheet (initial plus redirect target)": {rootHits.Load(), 2},
		"first redirect alias": {aliasAHits.Load(), 1},
		"nested stylesheet": {nestedHits.Load(), 1},
		"ancestor redirect alias": {aliasRootHits.Load(), 1},
	} {
		if check.got != check.want {
			t.Errorf("%s requests = %d, want %d", name, check.got, check.want)
		}
	}
	style, err := page.Document().ComputedStyle(".root")
	if err != nil { t.Fatalf("ComputedStyle(.root): %v", err) }
	if got, ok := style.Get("color"); !ok || got != "green" {
		t.Errorf("root color = %q (present %v), want green", got, ok)
	}
	style, err = page.Document().ComputedStyle(".nested")
	if err != nil { t.Fatalf("ComputedStyle(.nested): %v", err) }
	if got, ok := style.Get("font-size"); !ok || got != "17px" {
		t.Errorf("nested font-size = %q (present %v), want 17px", got, ok)
	}
}

// TestNavigateKeepsActiveDocumentWhenNextStylesheetFails verifies a failed
// candidate navigation does not replace the previously committed document.
func TestNavigateKeepsActiveDocumentWhenNextStylesheetFails(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/good":
			w.Header().Set("Content-Type", "text/html")
			_, _ = w.Write([]byte(`<html><body><p id="stable">active page</p></body></html>`))
		case "/bad":
			w.Header().Set("Content-Type", "text/html")
			_, _ = w.Write([]byte(`<html><head><link rel="stylesheet" href="/broken.css"></head><body><p id="candidate">not committed</p></body></html>`))
		case "/broken.css":
			http.Error(w, "stylesheet unavailable", http.StatusServiceUnavailable)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	client := server.Client()
	page := newInitializedPipelineTestPage(t, client, "css-failure-transaction-test")
	if err := page.Navigate(context.Background(), server.URL+"/good"); err != nil {
		t.Fatalf("initial Navigate: %v", err)
	}
	previous := page.Document()
	if previous == nil { t.Fatal("initial navigation did not commit a document") }
	if err := page.Navigate(context.Background(), server.URL+"/bad"); err == nil {
		t.Fatal("second navigation succeeded despite stylesheet HTTP 503")
	}
	if got := page.Document(); got != previous {
		t.Fatal("failed stylesheet navigation replaced the previously committed document")
	}
	if page.Document().QuerySelector("#stable") == nil {
		t.Fatal("previous document is no longer queryable")
	}
}

func TestPlanPageScriptExecutionPreservesOrderWithinSchedulingClasses(t *testing.T) {
	scripts := []pageScript{
		{order: 4, scheduling: ScriptSchedulingDefer, src: "/defer-b.js"},
		{order: 1, scheduling: ScriptSchedulingAsync, src: "/async-a.js"},
		{order: 3, scheduling: ScriptSchedulingParserBlocking, src: "/blocking-b.js"},
		{order: 0, scheduling: ScriptSchedulingParserBlocking, src: "/blocking-a.js"},
		{order: 2, scheduling: ScriptSchedulingAsync, src: "/async-b.js"},
		{order: 5, scheduling: ScriptSchedulingDefer, src: "/defer-c.js"},
	}
	plan := planPageScriptExecution(scripts)
	assertSources := func(name string, got []pageScript, want []string) {
		t.Helper()
		if len(got) != len(want) { t.Fatalf("%s script count = %d, want %d", name, len(got), len(want)) }
		for i := range want {
			if got[i].src != want[i] { t.Errorf("%s[%d] = %q, want %q", name, i, got[i].src, want[i]) }
		}
	}
	assertSources("ordered", plan.ordered, []string{"/blocking-a.js", "/async-a.js", "/async-b.js", "/blocking-b.js", "/defer-b.js", "/defer-c.js"})
	assertSources("parser-blocking", plan.parserBlocking, []string{"/blocking-a.js", "/blocking-b.js"})
	assertSources("async", plan.async, []string{"/async-a.js", "/async-b.js"})
	assertSources("defer", plan.deferScripts, []string{"/defer-b.js", "/defer-c.js"})
	if scripts[0].src != "/defer-b.js" { t.Fatal("execution planning mutated caller's script slice") }
}

func TestPageScriptExecutionPlanRunsDeferPhaseLast(t *testing.T) {
	plan := planPageScriptExecution([]pageScript{
		{order: 0, scheduling: ScriptSchedulingDefer, src: "/defer-first.js"},
		{order: 1, scheduling: ScriptSchedulingAsync, src: "/async-first.js"},
		{order: 2, scheduling: ScriptSchedulingParserBlocking, src: "/blocking.js"},
		{order: 3, scheduling: ScriptSchedulingDefer, src: "/defer-second.js"},
		{order: 4, scheduling: ScriptSchedulingAsync, src: "/async-second.js"},
	})
	got := plan.executionOrder()
	want := []string{"/blocking.js", "/async-first.js", "/async-second.js", "/defer-first.js", "/defer-second.js"}
	if len(got) != len(want) { t.Fatalf("execution order count = %d, want %d", len(got), len(want)) }
	for i, src := range want {
		if got[i].src != src { t.Errorf("execution order[%d] = %q, want %q", i, got[i].src, src) }
	}
	if len(plan.ordered) != len(want) || plan.ordered[0].src != "/defer-first.js" {
		t.Fatal("execution phase ordering mutated the original document-order plan")
	}
}

func TestScriptParserLifecyclePauseResumeAndTerminalStates(t *testing.T) {
	var lifecycle scriptParserLifecycle
	blocking := pageScript{order: 7, scheduling: ScriptSchedulingParserBlocking}
	if err := lifecycle.pauseForBlockingScript(blocking); err != nil { t.Fatalf("pause: %v", err) }
	if lifecycle.state != scriptParserStatePausedForBlockingScript || lifecycle.pausedOrder != 7 { t.Fatalf("paused lifecycle = %#v", lifecycle) }
	if err := lifecycle.complete(); err == nil { t.Fatal("completed while paused") }
	if err := lifecycle.resumeAfterBlockingScript(); err != nil { t.Fatalf("resume: %v", err) }
	if err := lifecycle.complete(); err != nil { t.Fatalf("complete: %v", err) }
	if lifecycle.state != scriptParserStateCompleted { t.Fatalf("state = %d, want completed", lifecycle.state) }
	lifecycle.fail()
	if lifecycle.state != scriptParserStateCompleted { t.Fatal("failure changed completed lifecycle") }
}

func TestScriptParserLifecycleRejectsNonBlockingPauseAndInvalidResume(t *testing.T) {
	var lifecycle scriptParserLifecycle
	async := pageScript{order: 2, scheduling: ScriptSchedulingAsync}
	if err := lifecycle.pauseForBlockingScript(async); err == nil { t.Fatal("async script paused parser") }
	if err := lifecycle.resumeAfterBlockingScript(); err == nil { t.Fatal("resumed parser that was not paused") }
	lifecycle.fail()
	if lifecycle.state != scriptParserStateFailed { t.Fatalf("state = %d, want failed", lifecycle.state) }
	if err := lifecycle.complete(); err == nil { t.Fatal("completed failed parser") }
}

func TestBrowserEventLoopDrainsPromiseAndQueueMicrotaskJobsAfterScript(t *testing.T) {
	runtime := headlessjs.New()
	loop := &browserEventLoop{}
	if err := installBrowserEventLoopBindings(runtime, loop); err != nil {
		t.Fatalf("install event-loop bindings: %v", err)
	}
	execution := ScriptExecution{
		Runtime: runtime,
		Source: `globalThis.order = [];
			queueMicrotask(function () {
				order.push("queued");
				queueMicrotask(function () { order.push("nested"); });
			});
			Promise.resolve().then(function () { order.push("promise"); });
			order.push("script");`,
	}
	if err := loop.enqueueTask(func(ctx context.Context) error {
		return (headlessJSScriptExecutor{}).Execute(ctx, execution)
	}); err != nil { t.Fatalf("enqueue script task: %v", err) }
	if ran, err := loop.runNextTask(context.Background()); err != nil || !ran {
		t.Fatalf("run script task: ran=%v err=%v", ran, err)
	}
	value, err := runtime.RunString(`order.join(",")`)
	if err != nil { t.Fatalf("read script order: %v", err) }
	if got, want := value.String(), "script,queued,promise,nested"; got != want {
		t.Fatalf("microtask order = %q, want %q", got, want)
	}
	if _, err := runtime.RunString(`queueMicrotask(1)`); err == nil {
		t.Fatal("queueMicrotask accepted a non-callable callback")
	}
}

func TestBrowserEventLoopRunsTasksAndMicrotaskCheckpointsFIFO(t *testing.T) {
	var loop browserEventLoop
	var got []string
	if err := loop.enqueueTask(func(ctx context.Context) error {
		got = append(got, "task-1")
		if err := loop.enqueueMicrotask(func(context.Context) error {
			got = append(got, "microtask-1")
			return loop.enqueueMicrotask(func(context.Context) error {
				got = append(got, "microtask-2")
				return nil
			})
		}); err != nil { return err }
		return loop.enqueueTask(func(context.Context) error {
			got = append(got, "task-2")
			return nil
		})
	}); err != nil { t.Fatalf("enqueue first task: %v", err) }
	if err := loop.runUntilIdle(context.Background()); err != nil { t.Fatalf("runUntilIdle: %v", err) }
	want := []string{"task-1", "microtask-1", "microtask-2", "task-2"}
	if !reflect.DeepEqual(got, want) { t.Fatalf("execution order = %#v, want %#v", got, want) }
}

func TestBrowserEventLoopRejectsInvalidAndClosedScheduling(t *testing.T) {
	var loop browserEventLoop
	if err := loop.enqueueTask(nil); err == nil { t.Fatal("accepted nil task") }
	if err := loop.enqueueMicrotask(nil); err == nil { t.Fatal("accepted nil microtask") }
	if _, err := loop.runNextTask(nil); err == nil { t.Fatal("accepted nil context") }
	loop.close()
	if err := loop.enqueueTask(func(context.Context) error { return nil }); err == nil {
		t.Fatal("accepted task after close")
	}
}

func TestBrowserEventLoopHonorsCancellationAndTaskErrors(t *testing.T) {
	var loop browserEventLoop
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := loop.enqueueTask(func(context.Context) error { t.Fatal("ran task after cancellation"); return nil }); err != nil {
		t.Fatalf("enqueue: %v", err)
	}
	if _, err := loop.runNextTask(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("runNextTask error = %v, want context.Canceled", err)
	}

	wantErr := errors.New("task failure")
	var failed browserEventLoop
	if err := failed.enqueueTask(func(context.Context) error { return wantErr }); err != nil { t.Fatalf("enqueue failing task: %v", err) }
	if _, err := failed.runNextTask(context.Background()); !errors.Is(err, wantErr) {
		t.Fatalf("task error = %v, want wrapped %v", err, wantErr)
	}
}

func TestScanHTMLScriptTokensDiscoversScriptsIncrementally(t *testing.T) {
	input := `<!doctype html><html><head><script>window.first = 1;</script><script async src="/async.js"></script><script defer src="/defer.js"></script></head><body><p>after</p></body></html>`
	var got []pageScript
	err := scanHTMLScriptTokens(strings.NewReader(input), func(script pageScript) error { got = append(got, script); return nil })
	if err != nil { t.Fatalf("scanHTMLScriptTokens: %v", err) }
	if len(got) != 3 { t.Fatalf("script count = %d, want 3", len(got)) }
	if got[0].order != 0 || got[0].code != "window.first = 1;" || got[0].scheduling != ScriptSchedulingParserBlocking { t.Errorf("inline script = %#v", got[0]) }
	if got[1].order != 1 || got[1].src != "/async.js" || got[1].scheduling != ScriptSchedulingAsync { t.Errorf("async script = %#v", got[1]) }
	if got[2].order != 2 || got[2].src != "/defer.js" || got[2].scheduling != ScriptSchedulingDefer { t.Errorf("defer script = %#v", got[2]) }
}

func TestScanHTMLScriptTokensKeepsInlineAsyncAndDeferInParserOrder(t *testing.T) {
	input := `<script async>inlineAsync()</script>
<script defer>inlineDefer()</script>
<script async src="/external.js"></script>`
	var got []pageScript
	if err := scanHTMLScriptTokens(strings.NewReader(input), func(script pageScript) error {
		got = append(got, script)
		return nil
	}); err != nil {
		t.Fatalf("scanHTMLScriptTokens: %v", err)
	}
	if len(got) != 3 { t.Fatalf("script count = %d, want 3", len(got)) }
	for i := 0; i < 2; i++ {
		if got[i].scheduling != ScriptSchedulingParserBlocking {
			t.Errorf("inline script %d scheduling = %v, want parser-blocking", i, got[i].scheduling)
		}
	}
	if got[2].scheduling != ScriptSchedulingAsync || got[2].src != "/external.js" {
		t.Errorf("external async script = %#v", got[2])
	}
}

func TestScanHTMLScriptTokensRejectsUnterminatedScript(t *testing.T) {
	err := scanHTMLScriptTokens(strings.NewReader(`<script>unfinished`), func(pageScript) error { return nil })
	if err == nil { t.Fatal("unterminated script accepted") }
}

func TestScanHTMLScriptTokensTreatsSelfClosingFlagAsHTMLScriptStart(t *testing.T) {
	input := `<script/>window.after = true;</script><script src="/next.js"></script>`
	var got []pageScript
	if err := scanHTMLScriptTokens(strings.NewReader(input), func(script pageScript) error { got = append(got, script); return nil }); err != nil { t.Fatalf("scanHTMLScriptTokens: %v", err) }
	if len(got) != 2 { t.Fatalf("script count = %d, want 2", len(got)) }
	if got[0].code != "window.after = true;" { t.Fatalf("self-closing-flag script source = %q", got[0].code) }
	if got[1].src != "/next.js" { t.Fatalf("following script src = %q", got[1].src) }
}

func TestScanHTMLScriptTokensPropagatesVisitorError(t *testing.T) {
	want := context.Canceled
	err := scanHTMLScriptTokens(strings.NewReader(`<script>1</script><script>2</script>`), func(pageScript) error { return want })
	if err != want { t.Fatalf("error = %v, want identical error %v", err, want) }
}

// TestScanHTMLScriptTokensSkipsNonClassicScriptTypes verifies token discovery
// emits only classic JavaScript while retaining source positions across data
// blocks and unsupported module scripts.
func TestScanHTMLScriptTokensSkipsNonClassicScriptTypes(t *testing.T) {
	input := `<script type="application/ld+json">{"name":"data"}</script>
<script type="module">import "./module.js";</script>
<script type="TEXT/JAVASCRIPT; charset=utf-8">window.classic = true;</script>
<script>window.defaultClassic = true;</script>`
	var got []pageScript
	if err := scanHTMLScriptTokens(strings.NewReader(input), func(script pageScript) error {
		got = append(got, script)
		return nil
	}); err != nil {
		t.Fatalf("scanHTMLScriptTokens: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("classic script count = %d, want 2", len(got))
	}
	if got[0].order != 2 || got[0].code != "window.classic = true;" {
		t.Errorf("typed classic script = %#v", got[0])
	}
	if got[1].order != 3 || got[1].code != "window.defaultClassic = true;" {
		t.Errorf("default classic script = %#v", got[1])
	}
}

// TestNavigateUsesConfiguredHTMLDocumentParser verifies navigation delegates
// tree construction through the pipeline boundary while retaining the default
// HTML5 parser as an injectable implementation detail.
func TestNavigateUsesConfiguredHTMLDocumentParser(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte(`<!doctype html><title>parser boundary</title><p id="parsed">ok</p>`))
	}))
	defer server.Close()

	client := server.Client()
	page := newInitializedPipelineTestPage(t, client, "document-parser-boundary-test")
	calls := 0
	page.pipeline.documentParser = HTMLDocumentParserFunc(func(ctx context.Context, reader io.Reader) (*Document, error) {
		calls++
		if err := ctx.Err(); err != nil { return nil, err }
		return parseDocument(reader)
	})
	if err := page.Navigate(context.Background(), server.URL); err != nil {
		t.Fatalf("Navigate: %v", err)
	}
	if calls != 1 { t.Fatalf("document parser calls = %d, want 1", calls) }
	if got := page.Document().Title(); got != "parser boundary" {
		t.Fatalf("document title = %q, want parser boundary", got)
	}
	if page.Document().GetElementByID("parsed") == nil {
		t.Fatal("configured parser's document was not committed")
	}
}

// TestHTML5DocumentParserHonorsCancellationBeforeTreeConstruction verifies
// the default parser rejects already-canceled navigation before parsing input.
func TestHTML5DocumentParserHonorsCancellationBeforeTreeConstruction(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := (html5DocumentParser{}).Parse(ctx, strings.NewReader(`<p>ignored</p>`))
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("Parse error = %v, want context.Canceled", err)
	}
}

type cancelOnFirstRead struct {
	reader io.Reader
	cancel context.CancelFunc
	reads int
}

func (r *cancelOnFirstRead) Read(buffer []byte) (int, error) {
	n, err := r.reader.Read(buffer)
	r.reads++
	if r.reads == 1 { r.cancel() }
	return n, err
}

func TestHTML5DocumentParserHonorsCancellationDuringTreeConstruction(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	reader := &cancelOnFirstRead{reader: strings.NewReader("<!doctype html><html><body>" + strings.Repeat("<p>content</p>", 2048) + "</body></html>"), cancel: cancel}
	_, err := (html5DocumentParser{}).Parse(ctx, reader)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("Parse error = %v, want context.Canceled", err)
	}
	if reader.reads < 1 { t.Fatal("parser did not read the document") }
}

func TestScanHTMLScriptTokensContextRejectsPreCanceledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	err := scanHTMLScriptTokensContext(ctx, strings.NewReader(`<script>1</script>`), func(pageScript) error { return nil })
	if !errors.Is(err, context.Canceled) { t.Fatalf("scan error = %v, want context.Canceled", err) }
}

func TestScanHTMLScriptTokensContextStopsAfterCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	reader := &cancelOnFirstRead{reader: strings.NewReader(strings.Repeat(`<div>buffered content</div>`, 4096) + `<script>window.late = true;</script>`), cancel: cancel}
	visited := 0
	err := scanHTMLScriptTokensContext(ctx, reader, func(pageScript) error { visited++; return nil })
	if !errors.Is(err, context.Canceled) { t.Fatalf("scan error = %v, want context.Canceled", err) }
	if visited != 0 { t.Fatalf("visitor calls = %d, want 0 after early cancellation", visited) }
	if reader.reads == 0 { t.Fatal("scanner did not read input") }
}

func TestScanHTMLScriptTokensEnforcesInlineScriptLimit(t *testing.T) {
	input := `<script>` + strings.Repeat("x", maxScriptBytes+1) + `</script>`
	err := scanHTMLScriptTokens(strings.NewReader(input), func(pageScript) error { return nil })
	if err == nil {
		t.Fatal("oversized inline script was accepted")
	}
}

func TestScanHTMLScriptTokensDoesNotAccumulateExternalScriptBody(t *testing.T) {
	input := `<script src="/external.js">fallback text is not inline source</script>`
	var got []pageScript
	if err := scanHTMLScriptTokens(strings.NewReader(input), func(script pageScript) error { got = append(got, script); return nil }); err != nil {
		t.Fatalf("scan external script: %v", err)
	}
	if len(got) != 1 || got[0].src != "/external.js" || got[0].code != "" {
		t.Fatalf("external script discovery = %#v", got)
	}
}

func TestScanHTMLScriptTokensEnforcesAggregateInlineScriptLimit(t *testing.T) {
	var input strings.Builder
	for i := 0; i < maxTotalScriptBytes/maxScriptBytes; i++ {
		input.WriteString(`<script>`)
		input.WriteString(strings.Repeat("x", maxScriptBytes))
		input.WriteString(`</script>`)
	}
	input.WriteString(`<script>x</script>`)
	err := scanHTMLScriptTokens(strings.NewReader(input.String()), func(pageScript) error { return nil })
	if err == nil || !strings.Contains(err.Error(), "total inline script source exceeds") {
		t.Fatalf("scan error = %v, want aggregate inline script size-limit error", err)
	}
}

func newScriptTextNode(source string) *xhtml.Node {
	return &xhtml.Node{Type: xhtml.ElementNode, Data: "script", FirstChild: &xhtml.Node{Type: xhtml.TextNode, Data: source}}
}

func TestBoundedScriptTextContentEnforcesPerScriptLimit(t *testing.T) {
	node := newScriptTextNode(strings.Repeat("x", maxScriptBytes+1))
	if _, _, err := boundedScriptTextContent(node, maxScriptBytes, maxTotalScriptBytes); err == nil || !strings.Contains(err.Error(), "inline script exceeds") {
		t.Fatalf("extraction error = %v, want per-script limit error", err)
	}
}

func TestBoundedScriptTextContentEnforcesAggregateLimit(t *testing.T) {
	scripts := []*xhtml.Node{
		newScriptTextNode(strings.Repeat("a", maxScriptBytes)),
		newScriptTextNode(strings.Repeat("b", maxScriptBytes)),
		newScriptTextNode(strings.Repeat("c", maxScriptBytes)),
		newScriptTextNode(strings.Repeat("d", maxScriptBytes)),
		newScriptTextNode("e"),
	}
	total := 0
	for i, node := range scripts {
		_, size, err := boundedScriptTextContent(node, maxScriptBytes, maxTotalScriptBytes-total)
		if i < 4 && err != nil { t.Fatalf("extract script %d: %v", i, err) }
		if i == 4 && (err == nil || !strings.Contains(err.Error(), "total inline script source exceeds")) { t.Fatalf("extract final script error = %v, want aggregate limit error", err) }
		total += size
	}
}

func TestBoundedScriptTextContentPreservesTextAndCountsBytes(t *testing.T) {
	source := "alpha & beta — 页面"
	got, size, err := boundedScriptTextContent(newScriptTextNode(source), maxScriptBytes, maxTotalScriptBytes)
	if err != nil { t.Fatalf("extract script: %v", err) }
	if got != source { t.Fatalf("script text = %q, want %q", got, source) }
	if size != len(got) { t.Fatalf("source bytes = %d, want %d", size, len(got)) }
}

func TestExecuteDocumentScriptsRejectsOversizedInlineSourceBeforeRuntime(t *testing.T) {
	candidate, err := newNavigationCandidate(context.Background(), 1)
	if err != nil { t.Fatalf("create navigation candidate: %v", err) }
	defer candidate.close()
	script := newScriptTextNode(strings.Repeat("x", maxScriptBytes+1))
	body := &xhtml.Node{Type: xhtml.ElementNode, Data: "body", FirstChild: script}
	script.Parent = body
	html := &xhtml.Node{Type: xhtml.ElementNode, Data: "html", FirstChild: body}
	body.Parent = html
	doc := &Document{root: html}
	owner, err := (&Page{}).executeDocumentScripts(context.Background(), doc, nil, 1, candidate)
	if err == nil || !strings.Contains(err.Error(), "inline script exceeds") { t.Fatalf("execution error = %v, want inline source limit error", err) }
	if owner != nil { t.Fatal("JavaScript Runtime owner was initialized for rejected source") }
	if len(candidate.scripts) != 0 { t.Fatalf("recorded executions = %d, want none", len(candidate.scripts)) }
}

func TestExecuteDocumentScriptsRejectsAggregateInlineSourceBeforeRuntime(t *testing.T) {
	candidate, err := newNavigationCandidate(context.Background(), 2)
	if err != nil { t.Fatalf("create navigation candidate: %v", err) }
	defer candidate.close()
	var first, last *xhtml.Node
	for i := 0; i < 5; i++ {
		source := strings.Repeat("x", maxScriptBytes)
		if i == 4 { source = "y" }
		script := newScriptTextNode(source)
		if first == nil { first = script } else { last.NextSibling = script; script.PrevSibling = last }
		last = script
	}
	body := &xhtml.Node{Type: xhtml.ElementNode, Data: "body", FirstChild: first, LastChild: last}
	for node := first; node != nil; node = node.NextSibling { node.Parent = body }
	html := &xhtml.Node{Type: xhtml.ElementNode, Data: "html", FirstChild: body}
	body.Parent = html
	doc := &Document{root: html}
	owner, err := (&Page{}).executeDocumentScripts(context.Background(), doc, nil, 2, candidate)
	if err == nil || !strings.Contains(err.Error(), "total inline script source exceeds") { t.Fatalf("execution error = %v, want aggregate inline source limit error", err) }
	if owner != nil { t.Fatal("JavaScript Runtime owner was initialized for aggregate-rejected source") }
	if len(candidate.scripts) != 0 { t.Fatalf("recorded executions = %d, want none", len(candidate.scripts)) }
}

func TestExecuteDocumentScriptsRejectsNilContext(t *testing.T) {
	_, err := (&Page{}).executeDocumentScripts(nil, nil, nil, 0, nil)
	if err == nil || !strings.Contains(err.Error(), "context must not be nil") { t.Fatalf("execution error = %v, want nil-context error", err) }
}

type recordingScriptFetcher struct {
	maxBytes int64
	calls int
	statusCode int
	finalURL *url.URL
	fetchErr error
}

func (f *recordingScriptFetcher) Fetch(ctx context.Context, request ResourceRequest, maxBytes int64, budget *ResourceBudget) (*ResourceResponse, error) {
	f.calls++
	f.maxBytes = maxBytes
	if err := ctx.Err(); err != nil { return nil, err }
	if f.fetchErr != nil { return nil, f.fetchErr }
	body := []byte("external")
	if maxBytes <= 0 || int64(len(body)) > maxBytes {
		return nil, fmt.Errorf("%w: test response exceeds %d byte resource limit", errResourceBudgetExceeded, maxBytes)
	}
	if !budget.Reserve(int64(len(body))) { return nil, fmt.Errorf("%w: resource budget exhausted", errResourceBudgetExceeded) }
	status := f.statusCode
	if status == 0 { status = http.StatusOK }
	finalURL := f.finalURL
	if finalURL == nil { finalURL = request.URL }
	return &ResourceResponse{Request: request, FinalURL: cloneURL(finalURL), StatusCode: status, Header: make(http.Header), Body: body}, nil
}



func TestRecordingScriptFetcherHonorsResourceFetcherLimits(t *testing.T) {
	baseURL, err := url.Parse("https://example.test/script.js")
	if err != nil { t.Fatal(err) }
	request := ResourceRequest{URL: baseURL, Kind: ResourceKindClassicScript}

	t.Run("cancellation", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		budget := NewResourceBudget(32)
		response, fetchErr := (&recordingScriptFetcher{}).Fetch(ctx, request, 32, budget)
		if !errors.Is(fetchErr, context.Canceled) { t.Fatalf("fetch error = %v, want context.Canceled", fetchErr) }
		if response != nil { t.Fatalf("canceled fetch returned response: %#v", response) }
		if got := budget.Used(); got != 0 { t.Fatalf("budget used after canceled fetch = %d, want 0", got) }
	})

	t.Run("per-response limit", func(t *testing.T) {
		budget := NewResourceBudget(32)
		response, fetchErr := (&recordingScriptFetcher{}).Fetch(context.Background(), request, 7, budget)
		if !errors.Is(fetchErr, errResourceBudgetExceeded) { t.Fatalf("fetch error = %v, want resource-limit error", fetchErr) }
		if response != nil { t.Fatalf("oversized fetch returned response: %#v", response) }
		if got := budget.Used(); got != 0 { t.Fatalf("budget used after oversized fetch = %d, want 0", got) }
	})

	t.Run("aggregate budget", func(t *testing.T) {
		budget := NewResourceBudget(7)
		response, fetchErr := (&recordingScriptFetcher{}).Fetch(context.Background(), request, 32, budget)
		if !errors.Is(fetchErr, errResourceBudgetExceeded) { t.Fatalf("fetch error = %v, want aggregate-budget error", fetchErr) }
		if response != nil { t.Fatalf("budget-rejected fetch returned response: %#v", response) }
		if got := budget.Used(); got != 0 { t.Fatalf("budget used after rejected fetch = %d, want 0", got) }
	})
}


// installScriptOnErrorHandler configures a script EventTarget on its owning
// Runtime goroutine. Tests must not create or mutate bridge-backed JS objects
// directly from the test goroutine.
func installScriptOnErrorHandler(t *testing.T, session *parserScriptExecutionSession, node *xhtml.Node, handler func(headlessjs.FunctionCall) headlessjs.Value) {
	t.Helper()
	if session == nil || session.owner == nil || session.bridge == nil {
		t.Fatal("script error handler requires an initialized parser session")
	}
	_, err := session.owner.do(context.Background(), func(runtime *headlessjs.Runtime) (any, error) {
		target, ok := session.bridge.elementValue(&Element{node: node, document: session.document}).(*headlessjs.Object)
		if !ok {
			return nil, errors.New("script element did not resolve to an EventTarget")
		}
		return nil, target.Set("onerror", handler)
	})
	if err != nil {
		t.Fatalf("install script error handler on Runtime owner: %v", err)
	}
}

type gatedConcurrentScriptTestFetcher struct {
	*concurrentScriptTestFetcher
	supportsEntered chan struct{}
	supportsRelease chan struct{}
}

func (f *gatedConcurrentScriptTestFetcher) SupportsConcurrentFetch() bool {
	close(f.supportsEntered)
	<-f.supportsRelease
	return true
}

type concurrentScriptTestFetcher struct {
	mu sync.Mutex
	active int
	maxActive int
	supportsCalls int
	delays map[string]time.Duration
	bodies map[string][]byte
	failures map[string]error
	ignoreCancellation map[string]bool
	statusCodes map[string]int
	fetchStarted chan struct{}
	fetchStartedOnce sync.Once
	fetchRelease chan struct{}
	fetchReleaseByPath map[string]<-chan struct{}
	fetchCompleted chan string
	fetchStartedPaths []string
}

func (f *concurrentScriptTestFetcher) SupportsConcurrentFetch() bool {
	f.mu.Lock()
	f.supportsCalls++
	f.mu.Unlock()
	return true
}

func (f *concurrentScriptTestFetcher) Fetch(ctx context.Context, request ResourceRequest, maxBytes int64, budget *ResourceBudget) (*ResourceResponse, error) {
	f.mu.Lock()
	f.fetchStartedPaths = append(f.fetchStartedPaths, request.URL.Path)
	f.active++
	if f.active > f.maxActive {
		f.maxActive = f.active
	}
	delay := f.delays[request.URL.Path]
	f.mu.Unlock()
	defer func() {
		f.mu.Lock()
		f.active--
		f.mu.Unlock()
	}()

	if f.fetchStarted != nil {
		f.fetchStartedOnce.Do(func() { close(f.fetchStarted) })
	}
	release := f.fetchReleaseByPath[request.URL.Path]
	ignoreCancellation := f.ignoreCancellation[request.URL.Path]
	if release != nil {
		if ignoreCancellation {
			<-release
		} else {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-release:
			}
		}
	} else if f.fetchRelease != nil {
		if ignoreCancellation {
			<-f.fetchRelease
		} else {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-f.fetchRelease:
			}
		}
	} else {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(delay):
		}
	}
	if !ignoreCancellation {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
	}
	if failure := f.failures[request.URL.Path]; failure != nil {
		return nil, failure
	}
	body := []byte(request.URL.Path)
	if configured, ok := f.bodies[request.URL.Path]; ok {
		body = configured
	}
	if maxBytes <= 0 || int64(len(body)) > maxBytes {
		return nil, fmt.Errorf("%w: test response exceeds %d byte resource limit", errResourceBudgetExceeded, maxBytes)
	}
	if !budget.Reserve(int64(len(body))) {
		return nil, fmt.Errorf("%w: test resource budget exhausted", errResourceBudgetExceeded)
	}
	if f.fetchCompleted != nil {
		select {
		case f.fetchCompleted <- request.URL.Path:
		default:
		}
	}
	statusCode := f.statusCodes[request.URL.Path]
	if statusCode == 0 {
		statusCode = http.StatusOK
	}
	return &ResourceResponse{Request: request, FinalURL: cloneURL(request.URL), StatusCode: statusCode, Header: make(http.Header), Body: body}, nil
}



func TestConcurrentScriptTestFetcherHonorsCancellationAndLimits(t *testing.T) {
	resourceURL, err := url.Parse("https://example.test/resource.js")
	if err != nil { t.Fatal(err) }
	request := ResourceRequest{URL: resourceURL, Kind: ResourceKindClassicScript}

	t.Run("canceled after release becomes available", func(t *testing.T) {
		release := make(chan struct{})
		close(release)
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		budget := NewResourceBudget(64)
		fetcher := &concurrentScriptTestFetcher{fetchRelease: release}
		response, fetchErr := fetcher.Fetch(ctx, request, 64, budget)
		if !errors.Is(fetchErr, context.Canceled) { t.Fatalf("fetch error = %v, want context.Canceled", fetchErr) }
		if response != nil { t.Fatalf("canceled fetch returned response: %#v", response) }
		if got := budget.Used(); got != 0 { t.Fatalf("budget used after cancellation = %d, want 0", got) }
	})

	t.Run("canceled while waiting for release", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		started := make(chan struct{})
		fetcher := &concurrentScriptTestFetcher{
			fetchStarted: started,
			fetchRelease: make(chan struct{}),
		}
		budget := NewResourceBudget(64)
		done := make(chan error, 1)
		joined := false
		defer func() {
			cancel()
			if joined {
				return
			}
			select {
			case <-done:
			case <-time.After(time.Second):
				t.Error("fetch worker did not exit during test cleanup")
			}
		}()
		go func() {
			response, fetchErr := fetcher.Fetch(ctx, request, 64, budget)
			if response != nil {
				done <- fmt.Errorf("canceled fetch returned response: %#v", response)
				return
			}
			done <- fetchErr
		}()
		select {
		case <-started:
		case <-time.After(time.Second):
			t.Fatal("fetch did not reach its release wait")
		}
		cancel()
		select {
		case fetchErr := <-done:
			joined = true
			if !errors.Is(fetchErr, context.Canceled) {
				t.Fatalf("fetch error = %v, want context.Canceled", fetchErr)
			}
		case <-time.After(time.Second):
			t.Fatal("fetch did not stop after context cancellation")
		}
		if got := budget.Used(); got != 0 {
			t.Fatalf("budget used after canceled fetch = %d, want 0", got)
		}
	})

	t.Run("per-response limit", func(t *testing.T) {
		budget := NewResourceBudget(64)
		fetcher := &concurrentScriptTestFetcher{bodies: map[string][]byte{resourceURL.Path: []byte("123456")}}
		response, fetchErr := fetcher.Fetch(context.Background(), request, 5, budget)
		if !errors.Is(fetchErr, errResourceBudgetExceeded) { t.Fatalf("fetch error = %v, want resource-limit error", fetchErr) }
		if response != nil { t.Fatalf("oversized fetch returned response: %#v", response) }
		if got := budget.Used(); got != 0 { t.Fatalf("budget used after size rejection = %d, want 0", got) }
	})

	t.Run("aggregate budget", func(t *testing.T) {
		budget := NewResourceBudget(5)
		fetcher := &concurrentScriptTestFetcher{bodies: map[string][]byte{resourceURL.Path: []byte("123456")}}
		response, fetchErr := fetcher.Fetch(context.Background(), request, 64, budget)
		if !errors.Is(fetchErr, errResourceBudgetExceeded) { t.Fatalf("fetch error = %v, want aggregate-budget error", fetchErr) }
		if response != nil { t.Fatalf("budget-rejected fetch returned response: %#v", response) }
		if got := budget.Used(); got != 0 { t.Fatalf("budget used after aggregate rejection = %d, want 0", got) }
	})
}

func TestStartAsyncScriptResourceFetchesDeliversEveryResultWhenOwnerCloses(t *testing.T) {
	fetcher := &concurrentScriptTestFetcher{
		fetchRelease: make(chan struct{}),
		bodies: map[string][]byte{
			"/one.js": []byte("one"),
			"/two.js": []byte("two"),
			"/three.js": []byte("three"),
		},
	}
	page := &Page{pipeline: pagePipeline{fetcher: fetcher},
	}
	owner, err := newPageRuntimeOwnerForGeneration(context.Background(), 1017, nil)
	if err != nil {
		t.Fatalf("create Runtime owner: %v", err)
	}
	defer owner.close()

	ownerEntered := make(chan struct{})
	releaseOwner := make(chan struct{})
	ownerCallDone := make(chan error, 1)
	go func() {
		_, callErr := owner.do(context.Background(), func(*headlessjs.Runtime) (any, error) {
			close(ownerEntered)
			<-releaseOwner
			return nil, nil
		})
		ownerCallDone <- callErr
	}()
	select {
	case <-ownerEntered:
	case <-time.After(time.Second):
		t.Fatal("Runtime owner did not enter blocking request")
	}

	baseURL, _ := url.Parse("https://example.test/index.html")
	results, done, err := page.startAsyncScriptResourceFetches(context.Background(), owner, []pageScript{
		{src: "/one.js"}, {src: "/two.js"}, {src: "/three.js"},
	}, baseURL, NewResourceBudget(1024), 1024)
	if err != nil {
		t.Fatalf("start async fetches: %v", err)
	}

	deadline := time.Now().Add(time.Second)
	for {
		fetcher.mu.Lock()
		active := fetcher.active
		fetcher.mu.Unlock()
		if active == 3 {
			break
		}
		if time.Now().After(deadline) {
			close(fetcher.fetchRelease)
			close(releaseOwner)
			t.Fatal("all async fetch workers did not start")
		}
		time.Sleep(time.Millisecond)
	}
	close(fetcher.fetchRelease)

	deadline = time.Now().Add(time.Second)
	for len(owner.completions) != 3 {
		if time.Now().After(deadline) {
			close(releaseOwner)
			t.Fatalf("queued host completions = %d, want 3", len(owner.completions))
		}
		time.Sleep(time.Millisecond)
	}

	// Publish shutdown before releasing the in-flight owner callback. This
	// removes the race where the owner could apply a queued completion just
	// before the close goroutine was scheduled.
	owner.stopOnce.Do(func() { close(owner.stop) })
	close(releaseOwner)
	closeOwnerDone := make(chan struct{})
	go func() {
		owner.close()
		close(closeOwnerDone)
	}()
	select {
	case <-closeOwnerDone:
	case <-time.After(time.Second):
		t.Fatal("Runtime owner did not finish shutdown")
	}
	// A callback that was already running is allowed to finish and publish
	// its own result. Shutdown rejects the queued host completions below, but
	// must not rewrite a completed in-flight callback's successful result.
	if callErr := <-ownerCallDone; callErr != nil {
		t.Fatalf("in-flight owner request error = %v, want completed callback result", callErr)
	}

	for i := 0; i < 3; i++ {
		select {
		case result := <-results:
			if !errors.Is(result.err, errPageRuntimeOwnerClosed) {
				t.Fatalf("async result %d error = %v, want Runtime owner closed", i+1, result.err)
			}
		case <-time.After(time.Second):
			t.Fatalf("timed out waiting for terminal owner-shutdown result %d/3", i+1)
		}
	}
	select {
	case coordinatorErr := <-done:
		if coordinatorErr != nil {
			t.Fatalf("fetch coordinator returned unexpected error: %v", coordinatorErr)
		}
	case <-time.After(time.Second):
		t.Fatal("async fetch coordinator did not join after owner shutdown")
	}
	fetcher.mu.Lock()
	active := fetcher.active
	fetcher.mu.Unlock()
	if active != 0 {
		t.Fatalf("fetch workers still active after owner shutdown: %d", active)
	}
}

func TestStartAsyncScriptResourceFetchesTreatsAggregateBudgetAsFatal(t *testing.T) {
	firstRelease := make(chan struct{})
	secondRelease := make(chan struct{})
	siblingRelease := make(chan struct{})
	fetcher := &concurrentScriptTestFetcher{
		fetchReleaseByPath: map[string]<-chan struct{}{
			"/first.js": firstRelease,
			"/second.js": secondRelease,
			"/cancelled-sibling.js": siblingRelease,
			"/cancelled-sibling-2.js": siblingRelease,
		},
		bodies: map[string][]byte{
			"/first.js": []byte("12345678"),
			"/second.js": []byte("abcdefgh"),
			"/cancelled-sibling.js": []byte("sibling!"),
			"/cancelled-sibling-2.js": []byte("sibling2"),
		},
	}
	page := &Page{pipeline: pagePipeline{fetcher: fetcher},
	}
	owner, err := newPageRuntimeOwnerForGeneration(context.Background(), 1008, nil)
	if err != nil {
		t.Fatalf("create Runtime owner: %v", err)
	}
	defer owner.close()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	baseURL, _ := url.Parse("https://example.test/index.html")
	results, done, err := page.startAsyncScriptResourceFetches(ctx, owner, []pageScript{
		{src: "/first.js", order: 0}, {src: "/second.js", order: 1}, {src: "/cancelled-sibling.js", order: 2},
		{src: "/cancelled-sibling-2.js", order: 3},
	}, baseURL, NewResourceBudget(1024), 10)
	if err != nil {
		t.Fatalf("start async fetches: %v", err)
	}

	// Hold the two budget contenders until all four bounded workers are
	// active. Release the first successful reservation before allowing the
	// second fetch to complete, making the aggregate-budget failure deterministic.
	startedDeadline := time.After(2 * time.Second)
	for {
		fetcher.mu.Lock()
		started := append([]string(nil), fetcher.fetchStartedPaths...)
		fetcher.mu.Unlock()
		if len(started) == maxConcurrentScriptFetches {
			break
		}
		select {
		case <-startedDeadline:
			close(firstRelease)
			close(secondRelease)
			t.Fatalf("async fetch workers did not all start: started=%v active=%d\n%s", started, len(started), pageTestGoroutineDump())
		case <-time.After(time.Millisecond):
		}
	}
	close(firstRelease)

	select {
	case result := <-results:
		if result.script.src != "/first.js" || result.err != nil {
			close(secondRelease)
			t.Fatalf("first aggregate-budget result = (%q, %v), want successful /first.js", result.script.src, result.err)
		}
	case <-time.After(2 * time.Second):
		close(secondRelease)
		t.Fatalf("first successful aggregate-budget result was not delivered\n%s", pageTestGoroutineDump())
	}
	close(secondRelease)

	budgetFailures, cancelledResults := 0, 0
	for i := 0; i < 3; i++ {
		select {
		case result := <-results:
			switch {
			case errors.Is(result.err, errResourceBudgetExceeded):
				budgetFailures++
				if result.script.src != "/second.js" {
					t.Errorf("aggregate budget failure came from %q, want /second.js", result.script.src)
				}
			case errors.Is(result.err, context.Canceled):
				cancelledResults++
			default:
				t.Errorf("unexpected terminal result for %q: %v", result.script.src, result.err)
			}
		case <-time.After(2 * time.Second):
			fetcher.mu.Lock()
			active := fetcher.active
			fetcher.mu.Unlock()
			t.Fatalf("timed out waiting for remaining terminal async fetch results %d/3: budgetFailures=%d canceled=%d activeWorkers=%d queuedCompletions=%d ownerExecuting=%v\n%s", i+1, budgetFailures, cancelledResults, active, len(owner.completions), owner.executing.Load(), pageTestGoroutineDump())
		}
	}
	if budgetFailures != 1 {
		t.Fatalf("aggregate budget failures = %d, want 1", budgetFailures)
	}
	if cancelledResults != 2 {
		t.Fatalf("canceled terminal results = %d, want 2", cancelledResults)
	}
	// The fatal budget error is carried by its job result. Internal pool
	// cancellation must not be confused with parent navigation cancellation.
	select {
	case coordinatorErr := <-done:
		if coordinatorErr != nil {
			t.Fatalf("fetch coordinator returned unexpected parent-context error: %v", coordinatorErr)
		}
	case <-time.After(2 * time.Second):
		fetcher.mu.Lock()
		active := fetcher.active
		fetcher.mu.Unlock()
		ownerDone := false
		select {
		case <-owner.done:
			ownerDone = true
		default:
		}
		t.Fatalf("fetch coordinator did not finish after all four terminal results: activeWorkers=%d queuedCompletions=%d ownerDone=%v ownerExecuting=%v\n%s", active, len(owner.completions), ownerDone, owner.executing.Load(), pageTestGoroutineDump())
	}
	fetcher.mu.Lock()
	active := fetcher.active
	fetcher.mu.Unlock()
	if active != 0 {
		t.Fatalf("fetch workers still active after fatal budget failure returned: %d", active)
	}
}

func TestStartAsyncScriptResourceFetchesReturnsQueuedJobsAfterParentCancellation(t *testing.T) {
	fetcher := &concurrentScriptTestFetcher{fetchRelease: make(chan struct{})}
	page := &Page{pipeline: pagePipeline{fetcher: fetcher},
	}
	owner, err := newPageRuntimeOwnerForGeneration(context.Background(), 1009, nil)
	if err != nil {
		t.Fatalf("create Runtime owner: %v", err)
	}
	defer owner.close()
	baseURL, _ := url.Parse("https://example.test/index.html")
	scripts := []pageScript{
		{src: "/cancel-1.js", order: 0},
		{src: "/cancel-2.js", order: 1},
		{src: "/cancel-3.js", order: 2},
		{src: "/cancel-4.js", order: 3},
		{src: "/queued-5.js", order: 4},
		{src: "/queued-6.js", order: 5},
	}
	ctx, cancel := context.WithCancel(context.Background())
	results, done, err := page.startAsyncScriptResourceFetches(ctx, owner, scripts, baseURL, NewResourceBudget(1024), 1024)
	if err != nil {
		cancel()
		t.Fatalf("start async fetches: %v", err)
	}
	deadline := time.After(2 * time.Second)
	for {
		fetcher.mu.Lock()
		active := fetcher.active
		fetcher.mu.Unlock()
		if active == maxConcurrentScriptFetches {
			break
		}
		select {
		case <-deadline:
			cancel()
			t.Fatalf("active fetch workers = %d, want %d before cancellation", active, maxConcurrentScriptFetches)
		case <-time.After(time.Millisecond):
		}
	}
	cancel()
	canceledResults := 0
	for i := 0; i < len(scripts); i++ {
		select {
		case result := <-results:
			if !errors.Is(result.err, context.Canceled) {
				t.Errorf("result %d error = %v, want context.Canceled", i+1, result.err)
			} else {
				canceledResults++
			}
		case <-time.After(2 * time.Second):
			t.Fatalf("timed out waiting for canceled async result %d/%d", i+1, len(scripts))
		}
	}
	if canceledResults != len(scripts) {
		t.Fatalf("canceled terminal results = %d, want %d", canceledResults, len(scripts))
	}
	if err := <-done; !errors.Is(err, context.Canceled) {
		t.Fatalf("fetch coordinator error = %v, want context.Canceled", err)
	}
	fetcher.mu.Lock()
	active := fetcher.active
	started := append([]string(nil), fetcher.fetchStartedPaths...)
	fetcher.mu.Unlock()
	if active != 0 {
		t.Fatalf("fetch workers still active after cancellation: %d", active)
	}
	if len(started) != maxConcurrentScriptFetches {
		t.Fatalf("fetches started after cancellation race: started %v (%d), want exactly the %d already-active workers", started, len(started), maxConcurrentScriptFetches)
	}
}

func TestStartAsyncScriptResourceFetchesStreamsBeforeSlowSiblingCompletes(t *testing.T) {
	fetcher := &concurrentScriptTestFetcher{delays: map[string]time.Duration{
		"/slow.js": 180 * time.Millisecond,
		"/fast.js": 15 * time.Millisecond,
	}}
	page := &Page{pipeline: pagePipeline{fetcher: fetcher},
	}
	owner, err := newPageRuntimeOwnerForGeneration(context.Background(), 77, nil)
	if err != nil { t.Fatalf("create Runtime owner: %v", err) }
	defer owner.close()
	baseURL, _ := url.Parse("https://example.test/index.html")
	results, done, err := page.startAsyncScriptResourceFetches(context.Background(), owner, []pageScript{
		{src: "/slow.js", order: 0}, {src: "/fast.js", order: 1},
	}, baseURL, NewResourceBudget(1024), 1024)
	if err != nil { t.Fatalf("start async fetches: %v", err) }
	select {
	case result, open := <-results:
		if !open { t.Fatal("results closed before first completion") }
		if result.err != nil { t.Fatalf("fast fetch error: %v", result.err) }
		if result.script.src != "/fast.js" { t.Fatalf("first streamed result = %q, want fast.js", result.script.src) }
	case <-time.After(120 * time.Millisecond):
		t.Fatal("fast result was not streamed before slow sibling completed")
	}
	select {
	case result := <-results:
		if result.err != nil { t.Fatalf("slow fetch error: %v", result.err) }
		if result.script.src != "/slow.js" { t.Fatalf("second streamed result = %q, want slow.js", result.script.src) }
	case <-time.After(time.Second):
		t.Fatal("slow result was not delivered")
	}
	if err := <-done; err != nil { t.Fatalf("fetch coordinator: %v", err) }
}

func TestFetchAsyncScriptResourcesReturnsCompletionOrderAndBoundsWorkers(t *testing.T) {
	fetcher := &concurrentScriptTestFetcher{delays: map[string]time.Duration{
		// Keep the intervals wide enough to remain distinguishable on
		// platforms with coarse timer resolution and scheduler jitter.
		"/slow.js": 500 * time.Millisecond,
		"/fast.js": 50 * time.Millisecond,
		"/middle.js": 250 * time.Millisecond,
	}}
	page := &Page{pipeline: pagePipeline{fetcher: fetcher},
	}
	candidate, err := newNavigationCandidate(context.Background(), 31)
	if err != nil { t.Fatalf("create navigation candidate: %v", err) }
	defer candidate.close()
	baseURL, _ := url.Parse("https://example.test/index.html")
	scripts := []pageScript{
		{src: "/slow.js", order: 0, scheduling: ScriptSchedulingAsync},
		{src: "/fast.js", order: 1, scheduling: ScriptSchedulingAsync},
		{src: "/middle.js", order: 2, scheduling: ScriptSchedulingAsync},
	}
	completed, err := page.fetchAsyncScriptResources(context.Background(), scripts, baseURL, candidate.budget, maxTotalScriptBytes)
	if err != nil { t.Fatalf("fetch async scripts: %v", err) }
	want := []string{"/fast.js", "/middle.js", "/slow.js"}
	if len(completed) != len(want) { t.Fatalf("completed fetches = %d, want %d", len(completed), len(want)) }
	for i, path := range want {
		if got := completed[i].script.src; got != path { t.Errorf("completion[%d] = %q, want %q", i, got, path) }
		if completed[i].err != nil { t.Errorf("completion[%d] error = %v", i, completed[i].err) }
	}
	fetcher.mu.Lock()
	maxActive := fetcher.maxActive
	fetcher.mu.Unlock()
	if maxActive < 2 || maxActive > maxConcurrentScriptFetches {
		t.Fatalf("maximum concurrent fetches = %d, want 2..%d", maxActive, maxConcurrentScriptFetches)
	}
	if len(candidate.loadedResources) != 0 { t.Fatalf("fetch workers mutated candidate resources: %d", len(candidate.loadedResources)) }
}

func TestExecuteDocumentScriptsPerformsMicrotaskCheckpointBetweenScripts(t *testing.T) {
	var executions []string
	page := newInitializedPipelineTestPage(t, http.DefaultClient, "parser-pipeline-ExecuteDocumentScriptsPerformsMicrotaskCheckpointBetweenScripts")
	page.pipeline = pagePipeline{
		fetcher: &recordingScriptFetcher{},
		scriptExecutor: ScriptExecutorFunc(func(ctx context.Context, execution ScriptExecution) error {
			executions = append(executions, execution.Source)
			return (headlessJSScriptExecutor{}).Execute(ctx, execution)
		}),
	}
	candidate, err := newNavigationCandidate(context.Background(), 33)
	if err != nil { t.Fatalf("create navigation candidate: %v", err) }
	defer candidate.close()

	first := newScriptTextNode(`globalThis.order = ["script-1"]; queueMicrotask(function () { order.push("microtask-1"); });`)
	second := newScriptTextNode(`if (order.join(",") !== "script-1,microtask-1") throw new Error("microtask checkpoint missing between scripts"); order.push("script-2");`)
	first.NextSibling = second
	second.PrevSibling = first
	body := &xhtml.Node{Type: xhtml.ElementNode, Data: "body", FirstChild: first, LastChild: second}
	first.Parent, second.Parent = body, body
	html := &xhtml.Node{Type: xhtml.ElementNode, Data: "html", FirstChild: body, LastChild: body}
	body.Parent = html
	doc := &Document{root: html}
	baseURL, _ := url.Parse("https://example.test/index.html")
	owner, err := page.executeDocumentScripts(context.Background(), doc, baseURL, 33, candidate)
	if err != nil { t.Fatalf("execute document scripts: %v", err) }
	defer owner.close()
	if len(executions) != 2 { t.Fatalf("executed scripts = %d, want 2", len(executions)) }
	value, err := owner.do(context.Background(), func(runtime *headlessjs.Runtime) (any, error) {
		result, err := runtime.RunString(`order.join(",")`)
		if err != nil { return nil, err }
		return result.String(), nil
	})
	if err != nil { t.Fatalf("read final script order: %v", err) }
	if got, want := value.(string), "script-1,microtask-1,script-2"; got != want {
		t.Fatalf("final script order = %q, want %q", got, want)
	}
}

func TestRecoverableClassicScriptFailureClassification(t *testing.T) {
	cases := []struct {
		name string
		err error
		recoverable bool
	}{
		{name: "network", err: errors.New("connection reset"), recoverable: true},
		{name: "http status", err: fmt.Errorf("%w: 404", errScriptHTTPStatus), recoverable: true},
		{name: "canceled", err: context.Canceled, recoverable: false},
		{name: "deadline", err: context.DeadlineExceeded, recoverable: false},
		{name: "runtime owner", err: errPageRuntimeOwnerClosed, recoverable: false},
		{name: "resource budget", err: fmt.Errorf("%w: exhausted", errResourceBudgetExceeded), recoverable: false},
		{name: "script source budget", err: errScriptSourceBudgetExceeded, recoverable: false},
		{name: "scheduler invariant", err: errScriptExecutionInfrastructure, recoverable: false},
		{name: "commit invariant", err: errScriptCommitInfrastructure, recoverable: false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := isRecoverableClassicScriptFailure(tc.err); got != tc.recoverable {
				t.Fatalf("recoverable = %v, want %v", got, tc.recoverable)
			}
		})
	}
}

func TestExecuteDocumentScriptsDoesNotRecordFailedScriptAsExecuted(t *testing.T) {
	bad := newScriptTextNode("throw new Error('script execution failed')")
	goodSource := "document.addEventListener('DOMContentLoaded', function() { globalThis.domContentLoadedAfterScriptFailure = true; }); globalThis.laterScriptRan = true"
	good := newScriptTextNode(goodSource)
	bad.NextSibling, good.PrevSibling = good, bad
	body := &xhtml.Node{Type: xhtml.ElementNode, Data: "body", FirstChild: bad, LastChild: good}
	bad.Parent, good.Parent = body, body
	html := &xhtml.Node{Type: xhtml.ElementNode, Data: "html", FirstChild: body, LastChild: body}
	body.Parent = html
	doc := &Document{root: html}
	baseURL, _ := url.Parse("https://example.test/index.html")
	var laterScriptExecutions int
	page := newInitializedPipelineTestPage(t, http.DefaultClient, "parser-failed-script-record-test")
	page.pipeline.fetcher = &recordingScriptFetcher{}
	page.pipeline.scriptExecutor = ScriptExecutorFunc(func(ctx context.Context, execution ScriptExecution) error {
		if strings.Contains(execution.Source, "laterScriptRan") {
			laterScriptExecutions++
		}
		if strings.Contains(execution.Source, "script execution failed") { return errors.New("script execution failed") }
		return (headlessJSScriptExecutor{}).Execute(ctx, execution)
	})
	candidate, err := newNavigationCandidate(context.Background(), 35)
	if err != nil { t.Fatalf("create navigation candidate: %v", err) }
	defer candidate.close()
	session, err := page.newParserScriptExecutionSession(doc, baseURL, 35)
	if err != nil { t.Fatalf("create parser script session: %v", err) }
	defer session.owner.close()
	candidate.runtimeOwner = session.owner
	var errorEvents int
	installScriptOnErrorHandler(t, session, bad, func(headlessjs.FunctionCall) headlessjs.Value { errorEvents++; return headlessjs.Undefined() })

	owner, err := page.executeDocumentScripts(context.Background(), doc, baseURL, 35, candidate, session)
	if err == nil || !strings.Contains(err.Error(), "script execution failed") {
		t.Fatalf("execute document scripts error = %v, want parser-blocking execution failure", err)
	}
	if owner != nil { t.Fatal("failed document scripts returned an active Runtime owner") }
	if errorEvents != 0 { t.Fatalf("script error events = %d, want no recovery event for fatal parser-blocking exception", errorEvents) }
	if len(candidate.scripts) != 0 { t.Fatalf("successful script records = %d, want 0", len(candidate.scripts)) }
	if laterScriptExecutions != 0 {
		t.Fatalf("later script executions = %d, want 0 after the fatal parser-blocking exception", laterScriptExecutions)
	}
}

func TestExecuteDocumentScriptsContinuesAfterAsyncFetchFailure(t *testing.T) {
	fetcher := &concurrentScriptTestFetcher{
		delays: map[string]time.Duration{"/bad.js": 5 * time.Millisecond, "/good.js": 20 * time.Millisecond},
		bodies: map[string][]byte{"/good.js": []byte("globalThis.asyncSiblingRan = true")},
		failures: map[string]error{"/bad.js": errors.New("network unavailable")},
	}
	bad := &xhtml.Node{Type: xhtml.ElementNode, Data: "script", Attr: []xhtml.Attribute{{Key: "src", Val: "/bad.js"}, {Key: "async", Val: ""}}}
	good := &xhtml.Node{Type: xhtml.ElementNode, Data: "script", Attr: []xhtml.Attribute{{Key: "src", Val: "/good.js"}, {Key: "async", Val: ""}}}
	bad.NextSibling, good.PrevSibling = good, bad
	body := &xhtml.Node{Type: xhtml.ElementNode, Data: "body", FirstChild: bad, LastChild: good}
	bad.Parent, good.Parent = body, body
	html := &xhtml.Node{Type: xhtml.ElementNode, Data: "html", FirstChild: body, LastChild: body}
	body.Parent = html
	doc := &Document{root: html}
	baseURL, _ := url.Parse("https://example.test/index.html")
	page := newInitializedPipelineTestPage(t, http.DefaultClient, "parser-async-fetch-failure-test")
	page.pipeline.fetcher = fetcher
	candidate, err := newNavigationCandidate(context.Background(), 1008)
	if err != nil { t.Fatalf("create navigation candidate: %v", err) }
	defer candidate.close()
	session, err := page.newParserScriptExecutionSession(doc, baseURL, 1008)
	if err != nil { t.Fatalf("create parser script session: %v", err) }
	defer session.owner.close()
	candidate.runtimeOwner = session.owner
	var badErrorEvents int
	installScriptOnErrorHandler(t, session, bad, func(headlessjs.FunctionCall) headlessjs.Value { badErrorEvents++; return headlessjs.Undefined() })

	owner, err := page.executeDocumentScripts(context.Background(), doc, baseURL, 1008, candidate, session)
	if err != nil { t.Fatalf("execute document scripts: %v", err) }
	if owner != session.owner { t.Fatal("document scripts returned a different Runtime owner") }
	if badErrorEvents != 1 { t.Fatalf("failed async script error events = %d, want 1", badErrorEvents) }
	if len(candidate.scripts) != 1 { t.Fatalf("successful script records = %d, want 1", len(candidate.scripts)) }
	if got := candidate.scripts[0].Record.SourceURL.Path; got != "/good.js" {
		t.Fatalf("successful async script URL = %q, want /good.js", got)
	}
	value, err := owner.do(context.Background(), func(runtime *headlessjs.Runtime) (any, error) {
		return runtime.Get("asyncSiblingRan").ToBoolean(), nil
	})
	if err != nil { t.Fatalf("read async sibling state: %v", err) }
	if !value.(bool) { t.Fatal("successful async sibling did not execute") }
}

func TestExecuteDocumentScriptsContinuesAfterDeferredFetchFailure(t *testing.T) {
	fetcher := &concurrentScriptTestFetcher{
		failures: map[string]error{"/bad-defer.js": errors.New("deferred network unavailable")},
		bodies: map[string][]byte{"/good-defer.js": []byte("globalThis.deferredSiblingRan = true")},
	}
	bad := &xhtml.Node{Type: xhtml.ElementNode, Data: "script", Attr: []xhtml.Attribute{{Key: "src", Val: "/bad-defer.js"}, {Key: "defer", Val: ""}}}
	good := &xhtml.Node{Type: xhtml.ElementNode, Data: "script", Attr: []xhtml.Attribute{{Key: "src", Val: "/good-defer.js"}, {Key: "defer", Val: ""}}}
	bad.NextSibling, good.PrevSibling = good, bad
	body := &xhtml.Node{Type: xhtml.ElementNode, Data: "body", FirstChild: bad, LastChild: good}
	bad.Parent, good.Parent = body, body
	html := &xhtml.Node{Type: xhtml.ElementNode, Data: "html", FirstChild: body, LastChild: body}
	body.Parent = html
	doc := &Document{root: html}
	baseURL, _ := url.Parse("https://example.test/index.html")
	page := newInitializedPipelineTestPage(t, http.DefaultClient, "parser-defer-fetch-failure-test")
	page.pipeline.fetcher = fetcher
	candidate, err := newNavigationCandidate(context.Background(), 1009)
	if err != nil { t.Fatalf("create navigation candidate: %v", err) }
	defer candidate.close()
	session, err := page.newParserScriptExecutionSession(doc, baseURL, 1009)
	if err != nil { t.Fatalf("create parser script session: %v", err) }
	defer session.owner.close()
	candidate.runtimeOwner = session.owner
	var badErrorEvents int
	installScriptOnErrorHandler(t, session, bad, func(headlessjs.FunctionCall) headlessjs.Value { badErrorEvents++; return headlessjs.Undefined() })

	owner, err := page.executeDocumentScripts(context.Background(), doc, baseURL, 1009, candidate, session)
	if err != nil { t.Fatalf("execute document scripts: %v", err) }
	if owner != session.owner { t.Fatal("document scripts returned a different Runtime owner") }
	if badErrorEvents != 1 { t.Fatalf("failed defer script error events = %d, want 1", badErrorEvents) }
	if len(candidate.scripts) != 1 { t.Fatalf("successful defer script records = %d, want 1", len(candidate.scripts)) }
	if got := candidate.scripts[0].Record.SourceURL.Path; got != "/good-defer.js" {
		t.Fatalf("successful defer script URL = %q, want /good-defer.js", got)
	}
	value, err := owner.do(context.Background(), func(runtime *headlessjs.Runtime) (any, error) {
		return runtime.Get("deferredSiblingRan").ToBoolean(), nil
	})
	if err != nil { t.Fatalf("read deferred sibling state: %v", err) }
	if !value.(bool) { t.Fatal("successful defer sibling did not execute") }
}

func TestParserScriptExecutionSessionDispatchesNonBubblingScriptError(t *testing.T) {
	script := newScriptTextNode("")
	body := &xhtml.Node{Type: xhtml.ElementNode, Data: "body", FirstChild: script, LastChild: script}
	script.Parent = body
	html := &xhtml.Node{Type: xhtml.ElementNode, Data: "html", FirstChild: body, LastChild: body}
	body.Parent = html
	doc := &Document{root: html}
	baseURL, _ := url.Parse("https://example.test/index.html")
	page := newInitializedPipelineTestPage(t, http.DefaultClient, "parser-script-error-event-test")
	page.pipeline.fetcher = &recordingScriptFetcher{}
	session, err := page.newParserScriptExecutionSession(doc, baseURL, 36)
	if err != nil { t.Fatalf("create parser script session: %v", err) }
	defer session.owner.close()

	_, err = session.owner.do(context.Background(), func(runtime *headlessjs.Runtime) (any, error) {
		_, runErr := runtime.RunString(`
			globalThis.scriptErrorEvent = null;
			globalThis.parentErrorCount = 0;
			var script = document.querySelector("script");
			var body = document.querySelector("body");
			script.addEventListener("error", function(event) {
				scriptErrorEvent = {
					targetIsScript: event.target === script,
						currentTargetIsScript: event.currentTarget === script,
						bubbles: event.bubbles,
						cancelable: event.cancelable
				};
			});
			body.addEventListener("error", function() { parentErrorCount++; });
		`)
		return nil, runErr
	})
	if err != nil { t.Fatalf("install script error listeners: %v", err) }

	if err := session.dispatchScriptError(context.Background(), script); err != nil {
		t.Fatalf("dispatch script error: %v", err)
	}
	value, err := session.owner.do(context.Background(), func(runtime *headlessjs.Runtime) (any, error) {
		result, runErr := runtime.RunString(`JSON.stringify({event: scriptErrorEvent, parentCount: parentErrorCount})`)
		if runErr != nil { return nil, runErr }
		return result.String(), nil
	})
	if err != nil { t.Fatalf("read script error event result: %v", err) }
	got := value.(string)
	want := `{"event":{"targetIsScript":true,"currentTargetIsScript":true,"bubbles":false,"cancelable":false},"parentCount":0}`
	if got != want { t.Fatalf("script error event result = %s, want %s", got, want) }
}

func TestParserScriptErrorListenerExceptionDoesNotAbortDispatch(t *testing.T) {
	script := newScriptTextNode("")
	body := &xhtml.Node{Type: xhtml.ElementNode, Data: "body", FirstChild: script, LastChild: script}
	script.Parent = body
	html := &xhtml.Node{Type: xhtml.ElementNode, Data: "html", FirstChild: body, LastChild: body}
	body.Parent = html
	doc := &Document{root: html}
	baseURL, _ := url.Parse("https://example.test/index.html")
	page := newInitializedPipelineTestPage(t, http.DefaultClient, "parser-script-error-listener-test")
	page.pipeline.fetcher = &recordingScriptFetcher{}
	session, err := page.newParserScriptExecutionSession(doc, baseURL, 37)
	if err != nil { t.Fatalf("create parser script session: %v", err) }
	defer session.owner.close()

	_, err = session.owner.do(context.Background(), func(runtime *headlessjs.Runtime) (any, error) {
		_, runErr := runtime.RunString(`
			globalThis.afterThrowingErrorListener = 0;
			var script = document.querySelector("script");
			script.addEventListener("error", function() { throw new Error("listener failure must be reported, not propagated"); });
			script.addEventListener("error", function() { afterThrowingErrorListener++; });
		`)
		return nil, runErr
	})
	if err != nil { t.Fatalf("install script error listeners: %v", err) }
	if err := session.dispatchScriptError(context.Background(), script); err != nil {
		t.Fatalf("dispatch script error after listener exception: %v", err)
	}
	value, err := session.owner.do(context.Background(), func(runtime *headlessjs.Runtime) (any, error) {
		return runtime.Get("afterThrowingErrorListener").ToInteger(), nil
	})
	if err != nil { t.Fatalf("read subsequent listener count: %v", err) }
	if got := value.(int64); got != 1 {
		t.Fatalf("listener after throwing error listener ran %d times, want 1", got)
	}
}

func TestDispatchLifecycleEventRejectsInvalidTargetWithoutChangingReadyState(t *testing.T) {
	body := &xhtml.Node{Type: xhtml.ElementNode, Data: "body"}
	html := &xhtml.Node{Type: xhtml.ElementNode, Data: "html", FirstChild: body, LastChild: body}
	body.Parent = html
	doc := &Document{root: html}
	baseURL, _ := url.Parse("https://example.test/index.html")
	page := newInitializedPipelineTestPage(t, http.DefaultClient, "invalid-lifecycle-target-test")
	session, err := page.newParserScriptExecutionSession(doc, baseURL, 38)
	if err != nil {
		t.Fatalf("create parser script session: %v", err)
	}
	defer session.owner.close()

	if got := session.bridge.readyState; got != "loading" {
		t.Fatalf("initial Document.readyState = %q, want loading", got)
	}
	err = session.dispatchLifecycleEvent(context.Background(), "worker", "load", "complete")
	if err == nil {
		t.Fatal("dispatchLifecycleEvent with unsupported target succeeded")
	}
	if got := session.bridge.readyState; got != "loading" {
		t.Fatalf("Document.readyState after rejected lifecycle target = %q, want loading", got)
	}
}

func TestDocumentLifecycleEventsAdvanceReadyStateInOrder(t *testing.T) {
	script := newScriptTextNode(`
		if (document.readyState !== "loading") throw new Error("initial readyState must be loading");
		globalThis.lifecycle = [];
		document.addEventListener("readystatechange", function() { lifecycle.push("document:" + document.readyState); });
		document.addEventListener("DOMContentLoaded", function() {
			lifecycle.push("DOMContentLoaded:" + document.readyState);
			queueMicrotask(function() { lifecycle.push("DOMContentLoaded:microtask"); });
		});
		window.addEventListener("readystatechange", function() { lifecycle.push("window:" + document.readyState); });
		window.addEventListener("load", function() {
			if (lifecycle.indexOf("DOMContentLoaded:microtask") === -1) throw new Error("DOMContentLoaded microtask was not checkpointed before load");
			lifecycle.push("load:" + document.readyState);
		});
	`)
	deferred := &xhtml.Node{Type: xhtml.ElementNode, Data: "script", Attr: []xhtml.Attribute{
		{Key: "src", Val: "/defer.js"}, {Key: "defer", Val: ""},
	}}
	script.NextSibling = deferred
	deferred.PrevSibling = script
	body := &xhtml.Node{Type: xhtml.ElementNode, Data: "body", FirstChild: script, LastChild: deferred}
	script.Parent, deferred.Parent = body, body
	html := &xhtml.Node{Type: xhtml.ElementNode, Data: "html", FirstChild: body, LastChild: body}
	body.Parent = html
	doc := &Document{root: html}
	baseURL, _ := url.Parse("https://example.test/index.html")
	page := newInitializedPipelineTestPage(t, http.DefaultClient, "document-lifecycle-ready-state-test")
	page.pipeline.fetcher = &recordingScriptFetcher{}
	page.pipeline.scriptExecutor = ScriptExecutorFunc(func(ctx context.Context, execution ScriptExecution) error {
		if execution.Record.Scheduling == ScriptSchedulingDefer {
			execution.Source = `if (document.readyState !== "interactive") throw new Error("defer script must run after interactive transition"); lifecycle.push("defer:" + document.readyState);`
		}
		return (headlessJSScriptExecutor{}).Execute(ctx, execution)
	})
	session, err := page.newParserScriptExecutionSession(doc, baseURL, 34)
	if err != nil { t.Fatalf("create parser script session: %v", err) }
	defer session.owner.close()
	candidate, err := newNavigationCandidate(context.Background(), 34)
	if err != nil { t.Fatalf("create navigation candidate: %v", err) }
	defer candidate.close()
	candidate.runtimeOwner = session.owner

	owner, err := page.executeDocumentScripts(context.Background(), doc, baseURL, 34, candidate, session)
	if err != nil { t.Fatalf("execute document scripts: %v", err) }
	if owner != session.owner { t.Fatal("document scripts returned a different Runtime owner") }
	if err := session.dispatchLifecycleEvent(context.Background(), "window", "load", "complete"); err != nil {
		t.Fatalf("dispatch window load: %v", err)
	}
	value, err := owner.do(context.Background(), func(runtime *headlessjs.Runtime) (any, error) {
		result, err := runtime.RunString(`lifecycle.join("|") + "|" + document.readyState`)
		if err != nil { return nil, err }
		return result.String(), nil
	})
	if err != nil { t.Fatalf("read lifecycle sequence: %v", err) }
	want := "document:interactive|defer:interactive|DOMContentLoaded:interactive|DOMContentLoaded:microtask|document:complete|load:complete|complete"
	if got := value.(string); got != want {
		t.Fatalf("lifecycle sequence = %q, want %q", got, want)
	}
}

func TestExecuteDocumentScriptsPumpsAsyncCompletionDuringDeferredFetch(t *testing.T) {
	deferFetchRelease := make(chan struct{})
	var releaseDeferOnce sync.Once
	fetcher := &concurrentScriptTestFetcher{
		delays: map[string]time.Duration{
			"/async.js": 15 * time.Millisecond,
			"/async-later.js": 45 * time.Millisecond,
		},
		fetchReleaseByPath: map[string]<-chan struct{}{
			"/defer.js": deferFetchRelease,
		},
	}
	var mu sync.Mutex
	var executed []string
	asyncFirstExecuted, asyncLaterExecuted := false, false
	page := newInitializedPipelineTestPage(t, http.DefaultClient, "parser-pipeline-ExecuteDocumentScriptsPumpsAsyncCompletionDuringDeferredFetch")
	page.pipeline = pagePipeline{
			fetcher: fetcher,
			scriptExecutor: ScriptExecutorFunc(func(ctx context.Context, execution ScriptExecution) error {
			if !execution.Record.External { return (headlessJSScriptExecutor{}).Execute(ctx, execution) }
			mu.Lock()
			executed = append(executed, execution.Record.SourceURL.Path)
			mu.Unlock()
			switch execution.Record.SourceURL.Path {
			case "/async.js":
				execution.Source = `order.push("async-first"); Promise.resolve().then(function() { order.push("async-microtask"); })`
			case "/async-later.js":
				execution.Source = `order.push("async-second")`
			case "/defer.js":
				execution.Source = `if (order.join("|") !== "async-first|async-microtask|async-second") throw new Error("async microtasks must drain before defer execution"); order.push("defer")`
			}
			err := (headlessJSScriptExecutor{}).Execute(ctx, execution)
			if err == nil {
				switch execution.Record.SourceURL.Path {
				case "/async.js":
					asyncFirstExecuted = true
				case "/async-later.js":
					asyncLaterExecuted = true
				}
				if asyncFirstExecuted && asyncLaterExecuted {
					// Release defer only after both async execution tasks have
					// returned from their microtask checkpoints.
					releaseDeferOnce.Do(func() { close(deferFetchRelease) })
				}
			}
			return err
		}),
	}
	candidate, err := newNavigationCandidate(context.Background(), 1007)
	if err != nil { t.Fatalf("create navigation candidate: %v", err) }
	defer candidate.close()

	listener := newScriptTextNode(`globalThis.order = []; document.addEventListener("DOMContentLoaded", function() { order.push("DOMContentLoaded"); });`)
	async := &xhtml.Node{Type: xhtml.ElementNode, Data: "script", Attr: []xhtml.Attribute{{Key: "src", Val: "/async.js"}, {Key: "async", Val: ""}}}
	asyncLater := &xhtml.Node{Type: xhtml.ElementNode, Data: "script", Attr: []xhtml.Attribute{{Key: "src", Val: "/async-later.js"}, {Key: "async", Val: ""}}}
	deferred := &xhtml.Node{Type: xhtml.ElementNode, Data: "script", Attr: []xhtml.Attribute{{Key: "src", Val: "/defer.js"}, {Key: "defer", Val: ""}}}
	listener.NextSibling, async.PrevSibling = async, listener
	async.NextSibling, asyncLater.PrevSibling = asyncLater, async
	asyncLater.NextSibling, deferred.PrevSibling = deferred, asyncLater
	body := &xhtml.Node{Type: xhtml.ElementNode, Data: "body", FirstChild: listener, LastChild: deferred}
	listener.Parent, async.Parent, asyncLater.Parent, deferred.Parent = body, body, body, body
	html := &xhtml.Node{Type: xhtml.ElementNode, Data: "html", FirstChild: body, LastChild: body}
	body.Parent = html
	doc := &Document{root: html}
	baseURL, _ := url.Parse("https://example.test/index.html")
	owner, err := page.executeDocumentScripts(context.Background(), doc, baseURL, 1007, candidate)
	if err != nil { t.Fatalf("execute document scripts: %v", err) }

	mu.Lock()
	gotExecutions := append([]string(nil), executed...)
	mu.Unlock()
	if want := []string{"/async.js", "/async-later.js", "/defer.js"}; !reflect.DeepEqual(gotExecutions, want) {
		t.Fatalf("external script execution order = %#v, want %#v", gotExecutions, want)
	}
	value, err := owner.do(context.Background(), func(runtime *headlessjs.Runtime) (any, error) {
		result, err := runtime.RunString(`order.join("|")`)
		if err != nil { return nil, err }
		return result.String(), nil
	})
	if err != nil { t.Fatalf("read lifecycle order: %v", err) }
	if got, want := value.(string), "async-first|async-microtask|async-second|defer|DOMContentLoaded"; got != want {
		t.Fatalf("lifecycle order = %q, want %q", got, want)
	}
}

func TestExecuteDocumentScriptsPumpsAsyncCompletionDuringLaterDeferredFetch(t *testing.T) {
	firstDeferRelease := make(chan struct{})
	laterDeferRelease := make(chan struct{})
	thirdAsyncRelease := make(chan struct{})
	var releaseFirstDeferOnce, releaseLaterDeferOnce sync.Once
	fetcher := &concurrentScriptTestFetcher{
		delays: map[string]time.Duration{
			"/async.js":       10 * time.Millisecond,
			"/async-later.js": 20 * time.Millisecond,
		},
		fetchReleaseByPath: map[string]<-chan struct{}{
			"/defer.js":       firstDeferRelease,
			"/defer-later.js": laterDeferRelease,
			"/async-third.js": thirdAsyncRelease,
		},
	}
	var mu sync.Mutex
	var executed []string
	asyncFirstExecuted, asyncLaterExecuted, asyncFirstMicrotaskCompleted := false, false, false
	releaseDeferIfReady := func() {
		mu.Lock()
		ready := asyncFirstExecuted && asyncLaterExecuted && asyncFirstMicrotaskCompleted
		mu.Unlock()
		if ready {
			releaseFirstDeferOnce.Do(func() { close(firstDeferRelease) })
		}
	}
	page := newInitializedPipelineTestPage(t, http.DefaultClient, "parser-pipeline-async-completion-during-later-defer-fetch")
	page.pipeline = pagePipeline{
		fetcher: fetcher,
		scriptExecutor: ScriptExecutorFunc(func(ctx context.Context, execution ScriptExecution) error {
			if !execution.Record.External {
				return (headlessJSScriptExecutor{}).Execute(ctx, execution)
			}
			path := execution.Record.SourceURL.Path
			mu.Lock()
			executed = append(executed, path)
			mu.Unlock()
			switch path {
			case "/async.js":
				runtime, ok := execution.Runtime.(*headlessjs.Runtime)
				if !ok || runtime == nil { return fmt.Errorf("async script Runtime is unavailable") }
				if err := runtime.Set("notifyInitialAsyncMicrotask", func() {
					mu.Lock()
					asyncFirstMicrotaskCompleted = true
					mu.Unlock()
					releaseDeferIfReady()
				}); err != nil { return err }
				execution.Source = `order.push("async-first"); Promise.resolve().then(function() { order.push("async-first-microtask"); notifyInitialAsyncMicrotask(); })`
			case "/async-later.js":
				execution.Source = `order.push("async-second")`
			case "/async-third.js":
				execution.Source = `order.push("async-third"); Promise.resolve().then(function() { order.push("async-third-microtask"); })`
			case "/defer.js":
				execution.Source = `if (order.join("|") !== "async-first|async-first-microtask|async-second") throw new Error("first defer overtook initial async microtasks"); order.push("defer-first")`
			case "/defer-later.js":
				execution.Source = `if (order.join("|") !== "async-first|async-first-microtask|async-second|defer-first|async-third|async-third-microtask") throw new Error("later defer overtook async microtasks pumped during its fetch"); order.push("defer-second")`
			}
			err := (headlessJSScriptExecutor{}).Execute(ctx, execution)
			if err == nil {
				switch path {
				case "/async.js":
					mu.Lock()
					asyncFirstExecuted = true
					mu.Unlock()
				case "/async-later.js":
					mu.Lock()
					asyncLaterExecuted = true
					mu.Unlock()
				case "/async-third.js":
					// The later deferred fetch is held until this async task is
					// pumped by that fetch's wait loop.
					releaseLaterDeferOnce.Do(func() { close(laterDeferRelease) })
				}
				releaseDeferIfReady()
			}
			return err
		}),
	}

	candidate, err := newNavigationCandidate(context.Background(), 1017)
	if err != nil {
		t.Fatalf("create navigation candidate: %v", err)
	}
	defer candidate.close()

	// Cancel outstanding fetches before closing the Runtime owner if an
	// assertion fails; otherwise a blocked test fetch can strand teardown.
	runCtx, cancelRun := context.WithCancel(context.Background())
	defer cancelRun()

	listener := newScriptTextNode(`globalThis.order = []; document.addEventListener("DOMContentLoaded", function() { order.push("DOMContentLoaded"); });`)
	async := &xhtml.Node{Type: xhtml.ElementNode, Data: "script", Attr: []xhtml.Attribute{{Key: "src", Val: "/async.js"}, {Key: "async", Val: ""}}}
	asyncLater := &xhtml.Node{Type: xhtml.ElementNode, Data: "script", Attr: []xhtml.Attribute{{Key: "src", Val: "/async-later.js"}, {Key: "async", Val: ""}}}
	asyncThird := &xhtml.Node{Type: xhtml.ElementNode, Data: "script", Attr: []xhtml.Attribute{{Key: "src", Val: "/async-third.js"}, {Key: "async", Val: ""}}}
	deferred := &xhtml.Node{Type: xhtml.ElementNode, Data: "script", Attr: []xhtml.Attribute{{Key: "src", Val: "/defer.js"}, {Key: "defer", Val: ""}}}
	deferredLater := &xhtml.Node{Type: xhtml.ElementNode, Data: "script", Attr: []xhtml.Attribute{{Key: "src", Val: "/defer-later.js"}, {Key: "defer", Val: ""}}}
	nodes := []*xhtml.Node{listener, async, asyncLater, asyncThird, deferred, deferredLater}
	for i, node := range nodes {
		if i > 0 {
			nodes[i-1].NextSibling = node
			node.PrevSibling = nodes[i-1]
		}
	}
	body := &xhtml.Node{Type: xhtml.ElementNode, Data: "body", FirstChild: listener, LastChild: deferredLater}
	for _, node := range nodes {
		node.Parent = body
	}
	html := &xhtml.Node{Type: xhtml.ElementNode, Data: "html", FirstChild: body, LastChild: body}
	body.Parent = html
	doc := &Document{root: html}
	baseURL, _ := url.Parse("https://example.test/index.html")

	finished := make(chan error, 1)
	go func() {
		_, runErr := page.executeDocumentScripts(runCtx, doc, baseURL, 1017, candidate)
		finished <- runErr
	}()

	// Do not release the third async fetch until the second deferred fetch is
	// demonstrably blocked. Its completion must therefore be pumped by that
	// fetch, not by the drain at the start of the defer loop.
	deadline := time.Now().Add(time.Second)
	for {
		fetcher.mu.Lock()
		laterDeferStarted := false
		for _, path := range fetcher.fetchStartedPaths {
			if path == "/defer-later.js" {
				laterDeferStarted = true
				break
			}
		}
		fetcher.mu.Unlock()
		if laterDeferStarted {
			close(thirdAsyncRelease)
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("later deferred fetch did not start")
		}
		select {
		case runErr := <-finished:
			t.Fatalf("script execution returned before later deferred fetch: %v", runErr)
		case <-time.After(time.Millisecond):
		}
	}

	select {
	case runErr := <-finished:
		if runErr != nil {
			t.Fatalf("execute document scripts: %v", runErr)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("script execution did not finish after async completion was released")
	}

	mu.Lock()
	gotExecutions := append([]string(nil), executed...)
	mu.Unlock()
	if want := []string{"/async.js", "/async-later.js", "/defer.js", "/async-third.js", "/defer-later.js"}; !reflect.DeepEqual(gotExecutions, want) {
		t.Fatalf("external script execution order = %#v, want %#v", gotExecutions, want)
	}
	value, err := candidate.runtimeOwner.do(context.Background(), func(runtime *headlessjs.Runtime) (any, error) {
		result, err := runtime.RunString(`order.join("|")`)
		if err != nil {
			return nil, err
		}
		return result.String(), nil
	})
	if err != nil {
		t.Fatalf("read lifecycle order: %v", err)
	}
	if got, want := value.(string), "async-first|async-first-microtask|async-second|defer-first|async-third|async-third-microtask|defer-second|DOMContentLoaded"; got != want {
		t.Fatalf("lifecycle order = %q, want %q", got, want)
	}
}

func TestExecuteDocumentScriptsCancelsRequiredAndAsyncFetches(t *testing.T) {
	fetcher := &concurrentScriptTestFetcher{delays: map[string]time.Duration{
		"/async.js": 5 * time.Second,
		"/defer.js": 5 * time.Second,
	}}
	page := newInitializedPipelineTestPage(t, http.DefaultClient, "parser-invalid-async-url-test")
	page.pipeline.fetcher = fetcher
	candidate, err := newNavigationCandidate(context.Background(), 1008)
	if err != nil { t.Fatalf("create navigation candidate: %v", err) }
	defer candidate.close()

	listener := newScriptTextNode(`globalThis.executedDuringCancel = false;`)
	async := &xhtml.Node{Type: xhtml.ElementNode, Data: "script", Attr: []xhtml.Attribute{{Key: "src", Val: "/async.js"}, {Key: "async", Val: ""}}}
	deferred := &xhtml.Node{Type: xhtml.ElementNode, Data: "script", Attr: []xhtml.Attribute{{Key: "src", Val: "/defer.js"}, {Key: "defer", Val: ""}}}
	listener.NextSibling, async.PrevSibling = async, listener
	async.NextSibling, deferred.PrevSibling = deferred, async
	body := &xhtml.Node{Type: xhtml.ElementNode, Data: "body", FirstChild: listener, LastChild: deferred}
	listener.Parent, async.Parent, deferred.Parent = body, body, body
	html := &xhtml.Node{Type: xhtml.ElementNode, Data: "html", FirstChild: body, LastChild: body}
	body.Parent = html
	doc := &Document{root: html}
	baseURL, _ := url.Parse("https://example.test/index.html")
	ctx, cancel := context.WithCancel(context.Background())
	finished := make(chan error, 1)
	go func() {
		_, runErr := page.executeDocumentScripts(ctx, doc, baseURL, 1008, candidate)
		finished <- runErr
	}()
	deadline := time.Now().Add(time.Second)
	for {
		fetcher.mu.Lock()
		active := fetcher.active
		fetcher.mu.Unlock()
		if active >= 2 { break }
		if time.Now().After(deadline) { cancel(); t.Fatal("required and async fetches did not overlap") }
		time.Sleep(time.Millisecond)
	}
	cancel()
	select {
	case runErr := <-finished:
		if runErr == nil || !errors.Is(runErr, context.Canceled) {
			t.Fatalf("execution error = %v, want context cancellation", runErr)
		}
	case <-time.After(time.Second):
		t.Fatal("script execution did not stop after cancellation")
	}
	fetcher.mu.Lock()
	active := fetcher.active
	fetcher.mu.Unlock()
	if active != 0 { t.Fatalf("fetches still active after cancellation returned: %d", active) }
	if len(candidate.loadedResources) != 0 { t.Fatalf("cancelled fetches committed %d resources", len(candidate.loadedResources)) }
}

func TestExecuteDocumentScriptsStopsRequiredFetchWhenRuntimeOwnerCloses(t *testing.T) {
	fetcher := &concurrentScriptTestFetcher{delays: map[string]time.Duration{
		"/async.js": 30 * time.Second,
		"/defer.js": 30 * time.Second,
	}}
	page := newInitializedPipelineTestPage(t, http.DefaultClient, "parser-async-http-status-test")
	page.pipeline.fetcher = fetcher
	candidate, err := newNavigationCandidate(context.Background(), 1009)
	if err != nil { t.Fatalf("create navigation candidate: %v", err) }
	defer candidate.close()
	listener := newScriptTextNode(`globalThis.ownerCloseScriptRan = false;`)
	async := &xhtml.Node{Type: xhtml.ElementNode, Data: "script", Attr: []xhtml.Attribute{{Key: "src", Val: "/async.js"}, {Key: "async", Val: ""}}}
	deferred := &xhtml.Node{Type: xhtml.ElementNode, Data: "script", Attr: []xhtml.Attribute{{Key: "src", Val: "/defer.js"}, {Key: "defer", Val: ""}}}
	listener.NextSibling, async.PrevSibling = async, listener
	async.NextSibling, deferred.PrevSibling = deferred, async
	body := &xhtml.Node{Type: xhtml.ElementNode, Data: "body", FirstChild: listener, LastChild: deferred}
	listener.Parent, async.Parent, deferred.Parent = body, body, body
	html := &xhtml.Node{Type: xhtml.ElementNode, Data: "html", FirstChild: body, LastChild: body}
	body.Parent = html
	doc := &Document{root: html}
	baseURL, _ := url.Parse("https://example.test/index.html")
	finished := make(chan error, 1)
	go func() {
		_, runErr := page.executeDocumentScripts(context.Background(), doc, baseURL, 1009, candidate)
		finished <- runErr
	}()
	deadline := time.Now().Add(10 * time.Second)
	for {
		fetcher.mu.Lock()
		active := fetcher.active
		fetcher.mu.Unlock()
		if active >= 2 { break }
		if time.Now().After(deadline) { candidate.runtimeOwner.close(); t.Fatal("required and async fetches did not overlap") }
		time.Sleep(time.Millisecond)
	}
	candidate.runtimeOwner.close()
	select {
	case runErr := <-finished:
		if !errors.Is(runErr, errPageRuntimeOwnerClosed) {
			t.Fatalf("execution error = %v, want Runtime owner closed", runErr)
		}
	case <-time.After(time.Second):
		t.Fatal("script execution did not stop after Runtime owner close")
	}
	fetcher.mu.Lock()
	active := fetcher.active
	fetcher.mu.Unlock()
	if active != 0 { t.Fatalf("fetches still active after owner close returned: %d", active) }
	if len(candidate.loadedResources) != 0 { t.Fatalf("owner-closed fetches committed %d resources", len(candidate.loadedResources)) }
}

func TestExecuteDocumentScriptsKeepsAsyncResourceBudgetFailureNavigationFatal(t *testing.T) {
	fetcher := &concurrentScriptTestFetcher{
		delays: map[string]time.Duration{
			"/sibling-1.js": 5 * time.Second,
			"/sibling-2.js": 5 * time.Second,
			"/sibling-3.js": 5 * time.Second,
			"/sibling-4.js": 5 * time.Second,
			"/sibling-5.js": 5 * time.Second,
		},
		failures: map[string]error{
			"/fatal.js": fmt.Errorf("%w: injected async source budget failure", errResourceBudgetExceeded),
		},
	}
	var externalExecutions atomic.Int32
	page := newInitializedPipelineTestPage(t, http.DefaultClient, "parser-pipeline-ExecuteDocumentScriptsKeepsAsyncResourceBudgetFailureNavigationFatal")
	page.pipeline = pagePipeline{
			fetcher: fetcher,
			scriptExecutor: ScriptExecutorFunc(func(_ context.Context, execution ScriptExecution) error {
				if execution.Record.External {
					externalExecutions.Add(1)
				}
				return nil
			}),
		}
	candidate, err := newNavigationCandidate(context.Background(), 1018)
	if err != nil {
		t.Fatalf("create navigation candidate: %v", err)
	}
	defer candidate.close()

	// Exceed the four-worker limit so this regression covers both in-flight
	// sibling cancellation and terminal results for jobs still queued when the
	// fatal resource-budget error stops the pool.
	sources := []string{
		"/fatal.js",
		"/sibling-1.js",
		"/sibling-2.js",
		"/sibling-3.js",
		"/sibling-4.js",
		"/sibling-5.js",
	}
	scripts := make([]*xhtml.Node, 0, len(sources))
	for _, src := range sources {
		script := &xhtml.Node{Type: xhtml.ElementNode, Data: "script", Attr: []xhtml.Attribute{
			{Key: "src", Val: src}, {Key: "async", Val: ""},
		}}
		if len(scripts) > 0 {
			previous := scripts[len(scripts)-1]
			previous.NextSibling = script
			script.PrevSibling = previous
		}
		scripts = append(scripts, script)
	}
	body := &xhtml.Node{Type: xhtml.ElementNode, Data: "body", FirstChild: scripts[0], LastChild: scripts[len(scripts)-1]}
	for _, script := range scripts {
		script.Parent = body
	}
	html := &xhtml.Node{Type: xhtml.ElementNode, Data: "html", FirstChild: body, LastChild: body}
	body.Parent = html
	doc := &Document{root: html}
	baseURL, _ := url.Parse("https://example.test/index.html")

	_, err = page.executeDocumentScripts(context.Background(), doc, baseURL, 1018, candidate)
	if !errors.Is(err, errResourceBudgetExceeded) {
		t.Fatalf("execution error = %v, want fatal resource budget failure", err)
	}
	if got := externalExecutions.Load(); got != 0 {
		t.Fatalf("external async scripts executed after fatal fetch failure: %d", got)
	}
	if len(candidate.loadedResources) != 0 {
		t.Fatalf("fatal async fetch batch committed %d resources, want none", len(candidate.loadedResources))
	}
	fetcher.mu.Lock()
	active := fetcher.active
	fetcher.mu.Unlock()
	if active != 0 {
		t.Fatalf("async fetch workers still active after fatal navigation error: %d", active)
	}
}

// TestExecuteDocumentScriptsSharesSourceBudgetWhenRequiredFetchWins verifies
// the inverse completion order: a defer resource reserves the shared navigation
// budget before concurrently fetched async siblings. The later async fetches must
// not exceed the aggregate ceiling or turn a budget failure into a recoverable
// per-script network error.
func TestExecuteDocumentScriptsSharesSourceBudgetWhenRequiredFetchWins(t *testing.T) {
	largeSource := []byte(strings.Repeat("x", maxScriptBytes))
	asyncRelease := make(chan struct{})
	deferExecuted := make(chan struct{})
	var deferExecutedOnce sync.Once
	fetcher := &concurrentScriptTestFetcher{
		fetchReleaseByPath: map[string]<-chan struct{}{
			"/async-1.js": asyncRelease,
			"/async-2.js": asyncRelease,
			"/async-3.js": asyncRelease,
			"/async-4.js": asyncRelease,
		},
		bodies: map[string][]byte{
			"/async-1.js": largeSource,
			"/async-2.js": largeSource,
			"/async-3.js": largeSource,
			"/async-4.js": largeSource,
			"/defer.js":   []byte("globalThis.deferBudgetWinner = true"),
		},
	}
	page := newInitializedPipelineTestPage(t, http.DefaultClient, "parser-pipeline-ExecuteDocumentScriptsSharesSourceBudgetWhenRequiredFetchWins")
	page.pipeline = pagePipeline{
		fetcher: fetcher,
		scriptExecutor: ScriptExecutorFunc(func(_ context.Context, execution ScriptExecution) error {
			if execution.Source == "globalThis.deferBudgetWinner = true" {
				deferExecutedOnce.Do(func() { close(deferExecuted) })
			}
			return nil
		}),
	}
	candidate, err := newNavigationCandidate(context.Background(), 1030)
	if err != nil {
		t.Fatalf("create navigation candidate: %v", err)
	}
	defer candidate.close()

	var first, last *xhtml.Node
	appendScript := func(node *xhtml.Node) {
		if first == nil {
			first = node
		} else {
			last.NextSibling = node
			node.PrevSibling = last
		}
		last = node
	}
	for i := 1; i <= 4; i++ {
		appendScript(&xhtml.Node{Type: xhtml.ElementNode, Data: "script", Attr: []xhtml.Attribute{
			{Key: "src", Val: fmt.Sprintf("/async-%d.js", i)},
			{Key: "async", Val: ""},
		}})
	}
	appendScript(&xhtml.Node{Type: xhtml.ElementNode, Data: "script", Attr: []xhtml.Attribute{
		{Key: "src", Val: "/defer.js"},
		{Key: "defer", Val: ""},
	}})
	body := &xhtml.Node{Type: xhtml.ElementNode, Data: "body", FirstChild: first, LastChild: last}
	for node := first; node != nil; node = node.NextSibling {
		node.Parent = body
	}
	html := &xhtml.Node{Type: xhtml.ElementNode, Data: "html", FirstChild: body, LastChild: body}
	body.Parent = html
	doc := &Document{root: html}
	baseURL, _ := url.Parse("https://example.test/index.html")

	executionDone := make(chan error, 1)
	go func() {
		_, executeErr := page.executeDocumentScripts(context.Background(), doc, baseURL, 1030, candidate)
		executionDone <- executeErr
	}()
	// Async responses stay blocked until the defer script has been committed
	// and executed. This makes the required-first budget race deterministic
	// without depending on relative sleep durations.
	select {
	case <-deferExecuted:
	case executeErr := <-executionDone:
		close(asyncRelease)
		t.Fatalf("script execution returned before defer script executed: %v", executeErr)
	case <-time.After(5 * time.Second):
		close(asyncRelease)
		<-executionDone
		t.Fatal("timed out waiting for defer script to execute before async release")
	}
	close(asyncRelease)
	err = <-executionDone
	if err == nil || !errors.Is(err, errResourceBudgetExceeded) {
		t.Fatalf("execution error = %v, want fatal aggregate resource budget error", err)
	}
	deferCommitted := false
	var committedBytes int
	committedAsync := make(map[string]bool, 3)
	for _, resource := range candidate.loadedResources {
		if resource == nil || resource.FinalURL == nil {
			t.Fatalf("committed resource has no final URL: %#v", resource)
		}
		path := resource.FinalURL.Path
		if path == "/defer.js" {
			deferCommitted = true
		}
		if strings.HasPrefix(path, "/async-") {
			if path != "/async-1.js" && path != "/async-2.js" && path != "/async-3.js" && path != "/async-4.js" {
				t.Fatalf("unexpected async resource committed: %q", path)
			}
			if committedAsync[path] {
				t.Fatalf("async resource %q committed more than once", path)
			}
			committedAsync[path] = true
		}
		committedBytes += len(resource.Body)
	}
	if len(committedAsync) != 3 {
		t.Fatalf("committed async resources = %d (%v), want exactly three of four concurrent requests", len(committedAsync), committedAsync)
	}
	if !deferCommitted {
		t.Fatal("fast required defer resource was not committed before slower async siblings")
	}
	expectedCommittedBytes := 3*maxScriptBytes + len(fetcher.bodies["/defer.js"])
	if committedBytes != expectedCommittedBytes {
		t.Fatalf("committed script bytes = %d, want exactly %d (defer plus three async scripts, within aggregate limit %d)", committedBytes, expectedCommittedBytes, maxTotalScriptBytes)
	}
	if len(candidate.loadedResources) != 4 || len(committedAsync) != 3 {
		t.Fatalf("committed script resources = %d (async=%d), want defer plus exactly three async resources", len(candidate.loadedResources), len(committedAsync))
	}
	fetcher.mu.Lock()
	active := fetcher.active
	fetcher.mu.Unlock()
	if active != 0 {
		t.Fatalf("async fetch workers still active after budget failure: %d", active)
	}
}

func TestExecuteDocumentScriptsRevalidatesBudgetAfterConcurrentAsyncFetch(t *testing.T) {
	largeSource := []byte(strings.Repeat("x", maxScriptBytes))
	asyncRelease := make(chan struct{})
	close(asyncRelease)
	deferRelease := make(chan struct{})
	fetcher := &concurrentScriptTestFetcher{
		fetchReleaseByPath: map[string]<-chan struct{}{
			"/async-1.js": asyncRelease,
			"/async-2.js": asyncRelease,
			"/async-3.js": asyncRelease,
			"/async-4.js": asyncRelease,
			"/defer.js":   deferRelease,
		},
		bodies: map[string][]byte{
			"/async-1.js": largeSource,
			"/async-2.js": largeSource,
			"/async-3.js": largeSource,
			"/async-4.js": largeSource,
			"/defer.js":   []byte("x"),
		},
	}
	page := newInitializedPipelineTestPage(t, http.DefaultClient, "parser-pipeline-ExecuteDocumentScriptsRevalidatesBudgetAfterConcurrentAsyncFetch")
	asyncExecuted := make(chan string, 4)
	page.pipeline = pagePipeline{
		fetcher: fetcher,
		scriptExecutor: ScriptExecutorFunc(func(_ context.Context, execution ScriptExecution) error {
			if execution.Record.SourceURL != nil && strings.HasPrefix(execution.Record.SourceURL.Path, "/async-") {
				asyncExecuted <- execution.Record.SourceURL.Path
			}
			return nil
		}),
	}
	candidate, err := newNavigationCandidate(context.Background(), 1010)
	if err != nil {
		t.Fatalf("create navigation candidate: %v", err)
	}
	defer candidate.close()

	var first, last *xhtml.Node
	appendScript := func(node *xhtml.Node) {
		if first == nil {
			first = node
		} else {
			last.NextSibling = node
			node.PrevSibling = last
		}
		last = node
	}
	for i := 1; i <= 4; i++ {
		appendScript(&xhtml.Node{Type: xhtml.ElementNode, Data: "script", Attr: []xhtml.Attribute{
			{Key: "src", Val: fmt.Sprintf("/async-%d.js", i)}, {Key: "async", Val: ""},
		}})
	}
	appendScript(&xhtml.Node{Type: xhtml.ElementNode, Data: "script", Attr: []xhtml.Attribute{{Key: "src", Val: "/defer.js"}, {Key: "defer", Val: ""}}})
	body := &xhtml.Node{Type: xhtml.ElementNode, Data: "body", FirstChild: first, LastChild: last}
	for node := first; node != nil; node = node.NextSibling {
		node.Parent = body
	}
	html := &xhtml.Node{Type: xhtml.ElementNode, Data: "html", FirstChild: body, LastChild: body}
	body.Parent = html
	doc := &Document{root: html}
	baseURL, _ := url.Parse("https://example.test/index.html")

	executionDone := make(chan error, 1)
	go func() {
		_, executeErr := page.executeDocumentScripts(context.Background(), doc, baseURL, 1010, candidate)
		executionDone <- executeErr
	}()

	// Fetch completion is earlier than navigation commit: workers publish
	// their result only after Fetch returns, and the navigation goroutine must
	// still apply the completion on its owner thread. Wait for each async script
	// executor callback so the candidate definitely contains all four async
	// resources before allowing the required defer response to proceed.
	completedAsync := make(map[string]bool, 4)
	deferReleased := false
	releaseDefer := func() {
		if !deferReleased {
			close(deferRelease)
			deferReleased = true
		}
	}
	deadline := time.NewTimer(5 * time.Second)
	defer deadline.Stop()
	for len(completedAsync) < 4 {
		select {
		case path := <-asyncExecuted:
			if completedAsync[path] {
				releaseDefer()
				t.Fatalf("async resource executed more than once: %s", path)
			}
			completedAsync[path] = true
		case executeErr := <-executionDone:
			releaseDefer()
			t.Fatalf("script execution returned before all async scripts executed: %v", executeErr)
		case <-deadline.C:
			releaseDefer()
			<-executionDone
			t.Fatalf("timed out waiting for four async scripts to execute; completed %d", len(completedAsync))
		}
	}
	for _, path := range []string{"/async-1.js", "/async-2.js", "/async-3.js", "/async-4.js"} {
		if !completedAsync[path] {
			releaseDefer()
			<-executionDone
			t.Fatalf("async script %q did not execute; executed set = %v", path, completedAsync)
		}
	}
	releaseDefer()
	err = <-executionDone
	if err == nil || !errors.Is(err, errResourceBudgetExceeded) {
		t.Fatalf("execution error = %v, want aggregate script source budget rejection", err)
	}
	if len(candidate.loadedResources) != 4 {
		paths := make([]string, 0, len(candidate.loadedResources))
		for _, resource := range candidate.loadedResources {
			if resource != nil && resource.FinalURL != nil {
				paths = append(paths, resource.FinalURL.Path)
			}
		}
		t.Fatalf("committed resources = %d (%v), want only four async resources", len(candidate.loadedResources), paths)
	}
	committedAsync := make(map[string]bool, 4)
	for _, resource := range candidate.loadedResources {
		if resource == nil || resource.FinalURL == nil {
			t.Fatalf("committed async resource has no final URL: %#v", resource)
		}
		path := resource.FinalURL.Path
		if path == "/defer.js" {
			t.Fatal("deferred resource was committed after async scripts exhausted the aggregate budget")
		}
		if !completedAsync[path] {
			t.Fatalf("committed unexpected resource %q; completed async fetches = %v", path, completedAsync)
		}
		if committedAsync[path] {
			t.Fatalf("async resource %q was committed more than once", path)
		}
		committedAsync[path] = true
	}
	for path := range completedAsync {
		if !committedAsync[path] {
			t.Fatalf("completed async resource %q was not committed; committed = %v", path, committedAsync)
		}
	}
}

func TestExecuteDocumentScriptsRunsAsyncScriptsWithoutBlockingDOMContentLoaded(t *testing.T) {
	slowRelease := make(chan struct{})
	fastRelease := make(chan struct{})
	var slowOnce, fastOnce sync.Once
	releaseSlow := func() { slowOnce.Do(func() { close(slowRelease) }) }
	releaseFast := func() { fastOnce.Do(func() { close(fastRelease) }) }
	defer releaseSlow()
	defer releaseFast()
	fetcher := &concurrentScriptTestFetcher{
		fetchReleaseByPath: map[string]<-chan struct{}{
			"/slow.js": slowRelease,
			"/fast.js": fastRelease,
		},
		fetchCompleted: make(chan string, 2),
	}
	var mu sync.Mutex
	var executed []string
	fastExecuted := make(chan struct{}, 1)
	deferredExecuted := make(chan struct{})
	var deferredOnce sync.Once
	page := newInitializedPipelineTestPage(t, http.DefaultClient, "parser-pipeline-ExecuteDocumentScriptsRunsAsyncScriptsWithoutBlockingDOMContentLoaded")
	page.pipeline = pagePipeline{
			fetcher: fetcher,
			scriptExecutor: ScriptExecutorFunc(func(ctx context.Context, execution ScriptExecution) error {
						mu.Lock()
			executed = append(executed, execution.Source)
			mu.Unlock()
			isFast := execution.Record.SourceURL != nil && execution.Record.SourceURL.Path == "/fast.js"
			isDeferred := execution.Source == `order.push("deferred")`
			switch {
			case isFast:
				execution.Source = `order.push("fast"); Promise.resolve().then(function() { order.push("fast-microtask"); Promise.resolve().then(function() { order.push("fast-nested-microtask"); }); });`
			case execution.Record.SourceURL != nil && execution.Record.SourceURL.Path == "/slow.js":
				execution.Source = `order.push("slow")`
			}
			executeErr := (headlessJSScriptExecutor{}).Execute(ctx, execution)
			// Publish these barriers only after JavaScript and its task checkpoint
			// have completed, so the test never mistakes executor entry for
			// completed script execution.
			if isFast {
				fastExecuted <- struct{}{}
			}
			if isDeferred {
				deferredOnce.Do(func() { close(deferredExecuted) })
			}
			return executeErr
		}),
	}
	candidate, err := newNavigationCandidate(context.Background(), 32)
	if err != nil { t.Fatalf("create navigation candidate: %v", err) }
	defer candidate.close()

	var first, last *xhtml.Node
	appendNode := func(node *xhtml.Node) {
		if first == nil { first = node } else { last.NextSibling = node; node.PrevSibling = last }
		last = node
	}
	listenerScript := newScriptTextNode(`globalThis.order = []; globalThis.domContentLoadedReached = false; document.addEventListener("DOMContentLoaded", function() { globalThis.domContentLoadedReached = true; order.push("DOMContentLoaded"); Promise.resolve().then(function() { order.push("DOMContentLoaded-microtask"); Promise.resolve().then(function() { order.push("DOMContentLoaded-nested-microtask"); }); }); });`)
	appendNode(listenerScript)
	inlineAsync := newScriptTextNode(`order.push("inline-async")`)
	inlineAsync.Attr = []xhtml.Attribute{{Key: "async", Val: ""}}
	appendNode(inlineAsync)
	for _, path := range []string{"/slow.js", "/fast.js"} {
		appendNode(&xhtml.Node{Type: xhtml.ElementNode, Data: "script", Attr: []xhtml.Attribute{
			{Key: "src", Val: path}, {Key: "async", Val: ""},
		}})
	}
	appendNode(newScriptTextNode(`order.push("deferred")`))
	last.Attr = []xhtml.Attribute{{Key: "defer", Val: ""}}
	body := &xhtml.Node{Type: xhtml.ElementNode, Data: "body", FirstChild: first, LastChild: last}
	for node := first; node != nil; node = node.NextSibling { node.Parent = body }
	html := &xhtml.Node{Type: xhtml.ElementNode, Data: "html", FirstChild: body}
	body.Parent = html
	doc := &Document{root: html}
	baseURL, _ := url.Parse("https://example.test/index.html")
	executionDone := make(chan error, 1)
	go func() {
		_, executeErr := page.executeDocumentScripts(context.Background(), doc, baseURL, 32, candidate)
		executionDone <- executeErr
	}()
	// Do not infer fetch completion order from wall-clock delays: under load,
	// goroutine startup skew can exceed the configured delay difference. Hold
	// both requests until they are in flight, then release them in a known order.
	fetchDeadline := time.NewTimer(3 * time.Second)
	defer fetchDeadline.Stop()
	for {
		fetcher.mu.Lock()
		startedSlow, startedFast := false, false
		for _, path := range fetcher.fetchStartedPaths {
			startedSlow = startedSlow || path == "/slow.js"
			startedFast = startedFast || path == "/fast.js"
		}
		fetcher.mu.Unlock()
		if startedSlow && startedFast { break }
		select {
		case err := <-executionDone:
			t.Fatalf("script execution returned before both async fetches started: %v", err)
		case <-fetchDeadline.C:
			t.Fatal("both async script fetches did not start")
		case <-time.After(time.Millisecond):
		}
	}
	// Let parser/defer execution reach its boundary before allowing the
	// async responses to complete. This makes the DOMContentLoaded assertion
	// deterministic while still proving async work does not block it.
	select {
	case <-deferredExecuted:
	case err := <-executionDone:
		t.Fatalf("script execution returned before deferred script: %v", err)
	case <-fetchDeadline.C:
		t.Fatal("deferred script did not execute while async fetches were blocked")
	}
	// Wait for the actual DOMContentLoaded listener, not merely entry into the
	// deferred script executor, before releasing the async response. This proves
	// the lifecycle event does not wait for async fetch completion.
	dclCtx, cancelDCLCheck := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancelDCLCheck()
	for {
		value, checkErr := candidate.runtimeOwner.do(dclCtx, func(runtime *headlessjs.Runtime) (any, error) {
			result, runErr := runtime.RunString(`globalThis.domContentLoadedReached === true`)
			if runErr != nil {
				return nil, runErr
			}
			return result.ToBoolean(), nil
		})
		if checkErr != nil {
			t.Fatalf("check DOMContentLoaded barrier: %v", checkErr)
		}
		if value.(bool) {
			break
		}
		if dclCtx.Err() != nil {
			t.Fatalf("DOMContentLoaded was blocked by the pending async fetch: %v", dclCtx.Err())
		}
		time.Sleep(time.Millisecond)
	}
	releaseFast()
	select {
	case completed := <-fetcher.fetchCompleted:
		if completed != "/fast.js" {
			t.Fatalf("first completed async fetch = %q, want /fast.js", completed)
		}
	case err := <-executionDone:
		t.Fatalf("script execution returned before fast fetch completion: %v", err)
	case <-fetchDeadline.C:
		t.Fatal("fast async script fetch did not complete")
	}
	// Fetch completion is reported by the fetcher before the worker has
	// necessarily handed the result to the navigation goroutine. Keep the slow
	// response blocked until the fast script and its task checkpoint have
	// completed; this makes the completion-order assertion independent of
	// worker scheduling between Fetch returning and result publication.
	select {
	case <-fastExecuted:
	case err := <-executionDone:
		t.Fatalf("script execution returned before fast async script execution: %v", err)
	case <-fetchDeadline.C:
		t.Fatal("fast async script was fetched but not executed before slow fetch release")
	}
	releaseSlow()
	select {
	case err := <-executionDone:
		if err != nil { t.Fatalf("execute document scripts: %v", err) }
	case <-fetchDeadline.C:
		t.Fatal("document script execution did not finish")
	}
	mu.Lock()
	got := append([]string(nil), executed...)
	mu.Unlock()
	want := []string{`globalThis.order = []; globalThis.domContentLoadedReached = false; document.addEventListener("DOMContentLoaded", function() { globalThis.domContentLoadedReached = true; order.push("DOMContentLoaded"); Promise.resolve().then(function() { order.push("DOMContentLoaded-microtask"); Promise.resolve().then(function() { order.push("DOMContentLoaded-nested-microtask"); }); }); });`, `order.push("inline-async")`, `order.push("deferred")`, "/fast.js", "/slow.js"}
	if !reflect.DeepEqual(got, want) { t.Fatalf("script execution order = %#v, want %#v", got, want) }
	owner := candidate.runtimeOwner
	value, err := owner.do(context.Background(), func(runtime *headlessjs.Runtime) (any, error) {
		result, err := runtime.RunString(`order.join("|")`)
		if err != nil { return nil, err }
		return result.String(), nil
	})
	if err != nil { t.Fatalf("read async lifecycle order: %v", err) }
	wantLifecycle := "inline-async|deferred|DOMContentLoaded|DOMContentLoaded-microtask|DOMContentLoaded-nested-microtask|fast|fast-microtask|fast-nested-microtask|slow"
	if got := value.(string); got != wantLifecycle { t.Fatalf("lifecycle order = %q, want %q", got, wantLifecycle) }
	if len(candidate.loadedResources) != 2 { t.Fatalf("committed async resources = %d, want 2", len(candidate.loadedResources)) }
}

func TestExecuteDocumentScriptsSequentialAsyncFallbackDoesNotBlockDOMContentLoaded(t *testing.T) {
	page := newInitializedPipelineTestPage(t, http.DefaultClient, "parser-pipeline-ExecuteDocumentScriptsSequentialAsyncFallbackDoesNotBlockDOMContentLoaded")
	page.pipeline = pagePipeline{
			fetcher: &recordingScriptFetcher{},
			scriptExecutor: ScriptExecutorFunc(func(ctx context.Context, execution ScriptExecution) error {
			if execution.Record.External {
				execution.Source = `order.push("async")`
			}
			return (headlessJSScriptExecutor{}).Execute(ctx, execution)
		}),
	}
	candidate, err := newNavigationCandidate(context.Background(), 35)
	if err != nil { t.Fatalf("create navigation candidate: %v", err) }
	defer candidate.close()

	listener := newScriptTextNode(`globalThis.order = []; document.addEventListener("DOMContentLoaded", function() { order.push("DOMContentLoaded"); Promise.resolve().then(function() { order.push("DOMContentLoaded-microtask"); Promise.resolve().then(function() { order.push("DOMContentLoaded-nested-microtask"); }); }); });`)
	async := &xhtml.Node{Type: xhtml.ElementNode, Data: "script", Attr: []xhtml.Attribute{
		{Key: "src", Val: "/async.js"}, {Key: "async", Val: ""},
	}}
	deferred := newScriptTextNode(`order.push("deferred")`)
	deferred.Attr = []xhtml.Attribute{{Key: "defer", Val: ""}}
	listener.NextSibling, async.PrevSibling = async, listener
	async.NextSibling, deferred.PrevSibling = deferred, async
	body := &xhtml.Node{Type: xhtml.ElementNode, Data: "body", FirstChild: listener, LastChild: deferred}
	listener.Parent, async.Parent, deferred.Parent = body, body, body
	html := &xhtml.Node{Type: xhtml.ElementNode, Data: "html", FirstChild: body, LastChild: body}
	body.Parent = html
	doc := &Document{root: html}
	baseURL, _ := url.Parse("https://example.test/index.html")
	owner, err := page.executeDocumentScripts(context.Background(), doc, baseURL, 35, candidate)
	if err != nil { t.Fatalf("execute document scripts: %v", err) }
	value, err := owner.do(context.Background(), func(runtime *headlessjs.Runtime) (any, error) {
		result, err := runtime.RunString(`order.join("|")`)
		if err != nil { return nil, err }
		return result.String(), nil
	})
	if err != nil { t.Fatalf("read lifecycle order: %v", err) }
	if got, want := value.(string), "deferred|DOMContentLoaded|DOMContentLoaded-microtask|DOMContentLoaded-nested-microtask|async"; got != want {
		t.Fatalf("lifecycle order = %q, want %q", got, want)
	}
}

func TestFetchAsyncScriptResourcesStopsAfterCancellationDuringCapabilityCheck(t *testing.T) {
	baseFetcher := &concurrentScriptTestFetcher{
		fetchStarted: make(chan struct{}),
	}
	fetcher := &gatedConcurrentScriptTestFetcher{
		concurrentScriptTestFetcher: baseFetcher,
		supportsEntered: make(chan struct{}),
		supportsRelease: make(chan struct{}),
	}
	page := &Page{pipeline: pagePipeline{fetcher: fetcher}}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	baseURL, _ := url.Parse("https://example.test/index.html")
	type fetchResult struct {
		completed []completedScriptFetch
		err error
	}
	returned := make(chan fetchResult, 1)
	go func() {
		completed, err := page.fetchAsyncScriptResources(
			ctx, []pageScript{{src: "/must-not-fetch.js"}},
			baseURL, NewResourceBudget(1024), 1024,
		)
		returned <- fetchResult{completed: completed, err: err}
	}()
	select {
	case <-fetcher.supportsEntered:
	case <-time.After(time.Second):
		close(fetcher.supportsRelease)
		t.Fatal("fetch did not reach concurrent-fetch capability check")
	}
	cancel()
	close(fetcher.supportsRelease)
	select {
	case result := <-returned:
		if !errors.Is(result.err, context.Canceled) {
			t.Fatalf("fetch error = %v, want context.Canceled", result.err)
		}
		if len(result.completed) != 0 {
			t.Fatalf("completed fetches = %d, want none", len(result.completed))
		}
	case <-time.After(time.Second):
		t.Fatal("fetch did not return after capability check was released")
	}
	select {
	case <-fetcher.fetchStarted:
		t.Fatal("network fetch started after caller context was canceled")
	default:
	}
	baseFetcher.mu.Lock()
	startedPaths := append([]string(nil), baseFetcher.fetchStartedPaths...)
	active := baseFetcher.active
	baseFetcher.mu.Unlock()
	if len(startedPaths) != 0 || active != 0 {
		t.Fatalf("fetcher started work after cancellation: paths=%v active=%d", startedPaths, active)
	}
}

func TestFetchAsyncScriptResourcesDoesNotStartQueuedJobsAfterWorkerFailure(t *testing.T) {
	firstRelease := make(chan struct{})
	blockedRelease := make(chan struct{})
	fetcher := &concurrentScriptTestFetcher{
		failures: map[string]error{"/one.js": errors.New("first fetch failed")},
		fetchReleaseByPath: map[string]<-chan struct{}{
			"/one.js": firstRelease,
			"/two.js": blockedRelease,
			"/three.js": blockedRelease,
			"/four.js": blockedRelease,
		},
	}
	page := &Page{pipeline: pagePipeline{fetcher: fetcher}}
	baseURL, _ := url.Parse("https://example.test/index.html")
	scripts := []pageScript{
		{src: "/one.js"}, {src: "/two.js"}, {src: "/three.js"},
		{src: "/four.js"}, {src: "/five.js"},
	}
	type fetchResult struct {
		completed []completedScriptFetch
		err error
	}
	returned := make(chan fetchResult, 1)
	go func() {
		completed, err := page.fetchAsyncScriptResources(
			context.Background(), scripts, baseURL, NewResourceBudget(1024), 1024,
		)
		returned <- fetchResult{completed: completed, err: err}
	}()
	deadline := time.After(time.Second)
	for {
		fetcher.mu.Lock()
		active := fetcher.active
		fetcher.mu.Unlock()
		if active == maxConcurrentScriptFetches {
			break
		}
		select {
		case <-deadline:
			close(firstRelease)
			t.Fatal("workers did not claim the initial batch of fetch jobs")
		case <-time.After(time.Millisecond):
		}
	}
	close(firstRelease)
	select {
	case result := <-returned:
		if result.err == nil || result.err.Error() != "first fetch failed" {
			t.Fatalf("fetch error = %v, want first fetch failure", result.err)
		}
	case <-time.After(time.Second):
		t.Fatal("fetch batch did not stop after first worker failure")
	}
	fetcher.mu.Lock()
	startedPaths := append([]string(nil), fetcher.fetchStartedPaths...)
	active := fetcher.active
	fetcher.mu.Unlock()
	if active != 0 {
		t.Fatalf("active fetches after return = %d, want 0", active)
	}
	if len(startedPaths) != maxConcurrentScriptFetches {
		t.Fatalf("started fetch paths = %v, want only initial %d jobs", startedPaths, maxConcurrentScriptFetches)
	}
	for _, path := range startedPaths {
		if path == "/five.js" {
			t.Fatalf("queued fetch started after cancellation: %v", startedPaths)
		}
	}
}

func TestFetchAsyncScriptResourcesJoinsWorkersAfterBudgetFailure(t *testing.T) {
	fetcher := &concurrentScriptTestFetcher{bodies: map[string][]byte{
		"/one.js": []byte("one"),
		"/two.js": []byte("two"),
		"/three.js": []byte("three"),
		"/four.js": []byte("four"),
	}}
	page := &Page{pipeline: pagePipeline{fetcher: fetcher},
	}
	baseURL, _ := url.Parse("https://example.test/index.html")
	scripts := []pageScript{
		{src: "/one.js"}, {src: "/two.js"}, {src: "/three.js"}, {src: "/four.js"},
	}
	completed, err := page.fetchAsyncScriptResources(context.Background(), scripts, baseURL, NewResourceBudget(1), 64)
	if err == nil { t.Fatal("budget exhaustion did not fail async fetch batch") }
	if len(completed) == 0 { t.Fatal("async fetch batch returned no failure completion") }
	fetcher.mu.Lock()
	active := fetcher.active
	fetcher.mu.Unlock()
	if active != 0 { t.Fatalf("async fetch workers still active after return: %d", active) }
}

func TestFetchAsyncScriptResourcesRequiresConcurrentFetcherOptIn(t *testing.T) {
	page := &Page{pipeline: pagePipeline{fetcher: &recordingScriptFetcher{}},
	}
	baseURL, _ := url.Parse("https://example.test/")
	_, err := page.fetchAsyncScriptResources(context.Background(), []pageScript{{src: "/async.js"}}, baseURL, NewResourceBudget(1024), 1024)
	if err == nil || !strings.Contains(err.Error(), "does not opt in") {
		t.Fatalf("fetch error = %v, want concurrent-fetch opt-in error", err)
	}
}


func TestNotifyRequestDetachesTLSConnectionStatePerObserver(t *testing.T) {
	certificate := &x509.Certificate{DNSNames: []string{"original.example"}}
	sourceTLS := &tls.ConnectionState{
		PeerCertificates: []*x509.Certificate{certificate},
		VerifiedChains: [][]*x509.Certificate{{certificate}},
		SignedCertificateTimestamps: [][]byte{{1, 2}},
		OCSPResponse: []byte{3, 4},
		TLSUnique: []byte{5, 6},
	}
	page := &Page{}
	request := &http.Request{Method: http.MethodGet, URL: &url.URL{Scheme: "https", Host: "example.test", Path: "/"}}
	response := &http.Response{StatusCode: http.StatusOK, TLS: sourceTLS}
	var callbacks int
	page.onRequest = []func(*http.Request, *http.Response){
		func(_ *http.Request, observed *http.Response) {
			callbacks++
			if observed.TLS == nil || observed.TLS == sourceTLS {
				t.Fatal("observer did not receive an independent TLS state")
			}
			observed.TLS.PeerCertificates[0].DNSNames[0] = "mutated.example"
			observed.TLS.VerifiedChains[0][0].DNSNames[0] = "mutated-chain.example"
			observed.TLS.SignedCertificateTimestamps[0][0] = 9
			observed.TLS.OCSPResponse[0] = 9
			observed.TLS.TLSUnique[0] = 9
		},
		func(_ *http.Request, observed *http.Response) {
			callbacks++
			if observed.TLS.PeerCertificates[0].DNSNames[0] != "original.example" ||
				observed.TLS.VerifiedChains[0][0].DNSNames[0] != "original.example" ||
				observed.TLS.SignedCertificateTimestamps[0][0] != 1 ||
				observed.TLS.OCSPResponse[0] != 3 || observed.TLS.TLSUnique[0] != 5 {
				t.Fatal("TLS mutation from a previous observer leaked into this observer")
			}
		},
	}
	page.notifyRequestWithCurrent(request, response, nil, func() bool { return true })
	if callbacks != 2 {
		t.Fatalf("observer callbacks = %d, want 2", callbacks)
	}
	if certificate.DNSNames[0] != "original.example" ||
		sourceTLS.SignedCertificateTimestamps[0][0] != 1 ||
		sourceTLS.OCSPResponse[0] != 3 || sourceTLS.TLSUnique[0] != 5 {
		t.Fatal("observer TLS mutation escaped into the source response")
	}
}


func TestCloneRequestSnapshotDetachesRedirectResponseMetadata(t *testing.T) {
	request := &http.Request{
		Method: http.MethodGet,
		URL: &url.URL{Scheme: "https", Host: "example.test", Path: "/redirected"},
		Header: http.Header{"X-Request": {"source"}},
	}
	redirectResponse := &http.Response{
		StatusCode: http.StatusFound,
		Header: http.Header{"Location": {"/redirected"}},
		Trailer: http.Header{"X-Trailer": {"source"}},
		TransferEncoding: []string{"chunked"},
		TLS: &tls.ConnectionState{OCSPResponse: []byte{1, 2}},
		Request: request,
		Body: io.NopCloser(strings.NewReader("redirect body")),
	}
	request.Response = redirectResponse

	snapshot := cloneRequestSnapshot(request)
	if snapshot.Response == nil || snapshot.Response == redirectResponse {
		t.Fatal("request snapshot did not detach its redirect response")
	}
	if snapshot.Response.Request != snapshot {
		t.Fatal("redirect response back-reference does not point to the cloned request")
	}
	snapshot.Response.Header.Set("Location", "/mutated")
	snapshot.Response.Trailer.Set("X-Trailer", "mutated")
	snapshot.Response.TransferEncoding[0] = "identity"
	snapshot.Response.TLS.OCSPResponse[0] = 9
	if redirectResponse.Header.Get("Location") != "/redirected" ||
		redirectResponse.Trailer.Get("X-Trailer") != "source" ||
		redirectResponse.TransferEncoding[0] != "chunked" ||
		redirectResponse.TLS.OCSPResponse[0] != 1 {
		t.Fatal("redirect response metadata mutation escaped into the source response")
	}
	if snapshot.Response.Body != redirectResponse.Body {
		t.Fatal("redirect response body stream ownership should remain shared")
	}
}


func TestCloneResourceResponsePreservesMultiRequestRedirectGraph(t *testing.T) {
	firstRequest := &http.Request{Method: http.MethodGet, Header: http.Header{"X-Request": {"first"}}}
	secondRequest := &http.Request{Method: http.MethodPost, Header: http.Header{"X-Request": {"second"}}}
	rootResponse := &http.Response{
		StatusCode: http.StatusOK,
		Header: http.Header{"X-Response": {"root"}},
		Trailer: make(http.Header),
		TransferEncoding: []string{},
		Body: io.NopCloser(strings.NewReader("root body")),
		Request: firstRequest,
	}
	redirectResponse := &http.Response{
		StatusCode: http.StatusTemporaryRedirect,
		Header: http.Header{"Location": {"/next"}},
		Trailer: http.Header{"X-Trailer": {"redirect"}},
		TransferEncoding: []string{"chunked"},
		Request: secondRequest,
	}
	firstRequest.Response = redirectResponse
	secondRequest.Response = rootResponse

	cloned := cloneResourceResponse(&ResourceResponse{Response: rootResponse})
	if cloned == nil || cloned.Response == nil || cloned.Response == rootResponse {
		t.Fatal("root response was not detached")
	}
	clonedFirst := cloned.Response.Request
	if clonedFirst == nil || clonedFirst == firstRequest {
		t.Fatal("first request was not detached")
	}
	clonedRedirect := clonedFirst.Response
	if clonedRedirect == nil || clonedRedirect == redirectResponse {
		t.Fatal("redirect response was not detached")
	}
	clonedSecond := clonedRedirect.Request
	if clonedSecond == nil || clonedSecond == secondRequest {
		t.Fatal("second request was not detached")
	}
	if clonedSecond.Response != cloned.Response {
		t.Fatal("multi-request redirect graph did not preserve the root response back-reference")
	}
	if cloned.Response.Body == rootResponse.Body {
		t.Fatal("root ResourceResponse body should use the cloned body reader")
	}
	cloned.Response.Header.Set("X-Response", "mutated-root")
	clonedFirst.Header.Set("X-Request", "mutated-first")
	clonedRedirect.Header.Set("Location", "/mutated")
	clonedSecond.Header.Set("X-Request", "mutated-second")
	if rootResponse.Header.Get("X-Response") != "root" ||
		firstRequest.Header.Get("X-Request") != "first" ||
		redirectResponse.Header.Get("Location") != "/next" ||
		secondRequest.Header.Get("X-Request") != "second" {
		t.Fatal("mutating cloned redirect graph changed source metadata")
	}
}

func TestFetchScriptResourceDefersNavigationSideEffectsUntilCommit(t *testing.T) {
	fetcher := &recordingScriptFetcher{}
	page := &Page{pipeline: pagePipeline{fetcher: fetcher},
	}
	var observed int
	page.onRequest = []func(*http.Request, *http.Response){func(request *http.Request, response *http.Response) {
		observed++
		if request.URL.String() != "https://example.test/external.js" {
			t.Errorf("observed request URL = %q", request.URL)
		}
		if response.StatusCode != http.StatusOK {
			t.Errorf("observed response status = %d", response.StatusCode)
		}
	}}
	candidate, err := newNavigationCandidate(context.Background(), 1)
	if err != nil { t.Fatalf("create navigation candidate: %v", err) }
	defer candidate.close()
	scriptURL, _ := url.Parse("https://example.test/external.js")

	fetched, err := page.fetchScriptResource(context.Background(), scriptURL, candidate.budget, maxScriptBytes)
	if err != nil { t.Fatalf("fetch script resource: %v", err) }
	if observed != 0 { t.Fatalf("request callbacks before commit = %d, want 0", observed) }
	if len(candidate.loadedResources) != 0 { t.Fatalf("candidate resources before commit = %d, want 0", len(candidate.loadedResources)) }
	if fetched == nil || fetched.resource == nil || string(fetched.resource.Body) != "external" {
		t.Fatalf("fetched resource = %#v, want external body", fetched)
	}

	source, sourceURL, err := page.commitFetchedScriptResource(context.Background(), fetched, 0, candidate)
	if err != nil { t.Fatalf("commit fetched script resource: %v", err) }
	if source != "external" { t.Fatalf("source = %q, want external", source) }
	if sourceURL != scriptURL.String() { t.Fatalf("source URL = %q, want %q", sourceURL, scriptURL) }
	if observed != 1 { t.Fatalf("request callbacks after commit = %d, want 1", observed) }
	if len(candidate.loadedResources) != 1 { t.Fatalf("candidate resources after commit = %d, want 1", len(candidate.loadedResources)) }
}

func TestExecuteDocumentScriptsCapsExternalFetchByRemainingSourceBudget(t *testing.T) {
	fetcher := &recordingScriptFetcher{}
	var executions int
	page := newInitializedPipelineTestPage(t, http.DefaultClient, "parser-pipeline-ExecuteDocumentScriptsCapsExternalFetchByRemainingSourceBudget")
	page.pipeline = pagePipeline{fetcher: fetcher, scriptExecutor: ScriptExecutorFunc(func(ctx context.Context, execution ScriptExecution) error { executions++; return nil })}
	candidate, err := newNavigationCandidate(context.Background(), 3)
	if err != nil { t.Fatalf("create navigation candidate: %v", err) }
	defer candidate.close()
	var first, last *xhtml.Node
	appendScript := func(node *xhtml.Node) {
		if first == nil { first = node } else { last.NextSibling = node; node.PrevSibling = last }
		last = node
	}
	for i := 0; i < 3; i++ { appendScript(newScriptTextNode(strings.Repeat("x", maxScriptBytes))) }
	appendScript(newScriptTextNode(strings.Repeat("y", 3<<20)))
	external := &xhtml.Node{Type: xhtml.ElementNode, Data: "script", Attr: []xhtml.Attribute{{Key: "src", Val: "/external.js"}}}
	appendScript(external)
	body := &xhtml.Node{Type: xhtml.ElementNode, Data: "body", FirstChild: first, LastChild: last}
	for node := first; node != nil; node = node.NextSibling { node.Parent = body }
	html := &xhtml.Node{Type: xhtml.ElementNode, Data: "html", FirstChild: body}
	body.Parent = html
	doc := &Document{root: html}
	baseURL, _ := url.Parse("https://example.test/index.html")
	_, err = page.executeDocumentScripts(context.Background(), doc, baseURL, 3, candidate)
	if err != nil { t.Fatalf("execute document scripts: %v", err) }
	wantLimit := int64(1 << 20)
	if fetcher.calls != 1 { t.Fatalf("external fetch calls = %d, want 1", fetcher.calls) }
	if fetcher.maxBytes != wantLimit { t.Fatalf("external fetch maxBytes = %d, want remaining budget %d", fetcher.maxBytes, wantLimit) }
	if executions != 5 { t.Fatalf("script executions = %d, want 5", executions) }
	if len(candidate.scripts) != 5 || !candidate.scripts[4].Record.External { t.Fatalf("external execution record missing: %#v", candidate.scripts) }
}

func TestExecuteDocumentScriptsSkipsExternalFetchWhenAggregateBudgetIsExhausted(t *testing.T) {
	fetcher := &recordingScriptFetcher{}
	page := newInitializedPipelineTestPage(t, http.DefaultClient, "parser-pipeline-ExecuteDocumentScriptsSkipsExternalFetchWhenAggregateBudgetIsExhausted")
	page.pipeline = pagePipeline{fetcher: fetcher, scriptExecutor: ScriptExecutorFunc(func(context.Context, ScriptExecution) error { return nil })}
	candidate, err := newNavigationCandidate(context.Background(), 4)
	if err != nil { t.Fatalf("create navigation candidate: %v", err) }
	defer candidate.close()
	var first, last *xhtml.Node
	appendScript := func(node *xhtml.Node) { if first == nil { first = node } else { last.NextSibling = node; node.PrevSibling = last }; last = node }
	for i := 0; i < 4; i++ { appendScript(newScriptTextNode(strings.Repeat("x", maxScriptBytes))) }
	appendScript(&xhtml.Node{Type: xhtml.ElementNode, Data: "script", Attr: []xhtml.Attribute{{Key: "src", Val: "/external.js"}}})
	body := &xhtml.Node{Type: xhtml.ElementNode, Data: "body", FirstChild: first, LastChild: last}
	for node := first; node != nil; node = node.NextSibling { node.Parent = body }
	html := &xhtml.Node{Type: xhtml.ElementNode, Data: "html", FirstChild: body}; body.Parent = html
	baseURL, _ := url.Parse("https://example.test/index.html")
	_, err = page.executeDocumentScripts(context.Background(), &Document{root: html}, baseURL, 4, candidate)
	if err == nil || !strings.Contains(err.Error(), "script source budget exceeded") { t.Fatalf("execution error = %v, want exhausted aggregate budget error", err) }
	if fetcher.calls != 0 { t.Fatalf("external fetch calls = %d, want 0", fetcher.calls) }
}

func TestExecuteDocumentScriptsRecordsRedirectedExternalScriptURL(t *testing.T) {
	fetchedURL, _ := url.Parse("https://cdn.example.test/assets/app.js")
	fetcher := &recordingScriptFetcher{finalURL: fetchedURL}
	page := newInitializedPipelineTestPage(t, http.DefaultClient, "parser-pipeline-ExecuteDocumentScriptsRecordsRedirectedExternalScriptURL")
	page.pipeline = pagePipeline{fetcher: fetcher, scriptExecutor: ScriptExecutorFunc(func(context.Context, ScriptExecution) error { return nil })}
	candidate, err := newNavigationCandidate(context.Background(), 5); if err != nil { t.Fatal(err) }; defer candidate.close()
	script := &xhtml.Node{Type: xhtml.ElementNode, Data: "script", Attr: []xhtml.Attribute{{Key: "src", Val: "https://origin.example.test/app.js"}}}
	doc := scriptDocument(script)
	baseURL, _ := url.Parse("https://origin.example.test/index.html")
	_, err = page.executeDocumentScripts(context.Background(), doc, baseURL, 5, candidate); if err != nil { t.Fatalf("execute scripts: %v", err) }
	if len(candidate.scripts) != 1 || candidate.scripts[0].Record.SourceURL == nil { t.Fatalf("script record missing final URL: %#v", candidate.scripts) }
	if got := candidate.scripts[0].Record.SourceURL.String(); got != fetchedURL.String() { t.Fatalf("record source URL = %q, want final URL %q", got, fetchedURL) }
	if len(candidate.loadedResources) != 1 { t.Fatalf("loaded resources = %d, want 1", len(candidate.loadedResources)) }
}

func TestExecuteDocumentScriptsDoesNotRecordHTTPErrorAsLoadedResource(t *testing.T) {
	fetcher := &recordingScriptFetcher{statusCode: http.StatusNotFound}
	page := newInitializedPipelineTestPage(t, http.DefaultClient, "parser-pipeline-ExecuteDocumentScriptsDoesNotRecordHTTPErrorAsLoadedResource")
	page.pipeline = pagePipeline{fetcher: fetcher, scriptExecutor: ScriptExecutorFunc(func(context.Context, ScriptExecution) error { t.Fatal("executor called for HTTP error"); return nil })}
	candidate, err := newNavigationCandidate(context.Background(), 6); if err != nil { t.Fatal(err) }; defer candidate.close()
	baseURL, _ := url.Parse("https://example.test/index.html")
	_, err = page.executeDocumentScripts(context.Background(), scriptDocument(&xhtml.Node{Type: xhtml.ElementNode, Data: "script", Attr: []xhtml.Attribute{{Key: "src", Val: "/missing.js"}}}), baseURL, 6, candidate)
	// Classic script HTTP failures dispatch an error event without aborting navigation.
	if err != nil { t.Fatalf("recoverable HTTP 404 aborted execution: %v", err) }
	if len(candidate.loadedResources) != 0 { t.Fatalf("failed response polluted loaded resources: %d", len(candidate.loadedResources)) }
	if len(candidate.scripts) != 0 { t.Fatalf("failed response created script executions: %d", len(candidate.scripts)) }
}

func TestFetchScriptResourceRejectsCanceledContextBeforeFetcherCall(t *testing.T) {
	resourceURL, err := url.Parse("https://example.test/already-canceled.js")
	if err != nil { t.Fatal(err) }
	fetcher := &concurrentScriptTestFetcher{fetchStarted: make(chan struct{})}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	budget := NewResourceBudget(64)

	fetched, fetchErr := fetchScriptResourceWithHost(ctx, fetcher, 64, resourceURL, budget, 64)
	if fetched != nil { t.Fatalf("fetched resource = %#v, want nil", fetched) }
	if !errors.Is(fetchErr, context.Canceled) { t.Fatalf("fetch error = %v, want context.Canceled", fetchErr) }
	select {
	case <-fetcher.fetchStarted:
		t.Fatal("resource fetcher was invoked after context cancellation")
	default:
	}
	fetcher.mu.Lock()
	started := append([]string(nil), fetcher.fetchStartedPaths...)
	active := fetcher.active
	fetcher.mu.Unlock()
	if len(started) != 0 || active != 0 {
		t.Fatalf("fetcher activity after pre-cancellation = paths %v, active %d; want no work", started, active)
	}
	if got := budget.Used(); got != 0 { t.Fatalf("budget used = %d, want 0", got) }
}

func TestFetchScriptResourceDiscardsSuccessReturnedAfterCancellation(t *testing.T) {
	resourceURL, err := url.Parse("https://example.test/late-success.js")
	if err != nil { t.Fatal(err) }
	release := make(chan struct{})
	fetcher := &concurrentScriptTestFetcher{
		fetchStarted: make(chan struct{}),
		fetchRelease: release,
		ignoreCancellation: map[string]bool{resourceURL.Path: true},
		bodies: map[string][]byte{resourceURL.Path: []byte("late-script")},
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	budget := NewResourceBudget(64)
	type fetchResult struct {
		fetched *fetchedScriptResource
		err error
	}
	resultCh := make(chan fetchResult, 1)
	go func() {
		fetched, fetchErr := fetchScriptResourceWithHost(ctx, fetcher, 64, resourceURL, budget, 64)
		resultCh <- fetchResult{fetched: fetched, err: fetchErr}
	}()
	select {
	case <-fetcher.fetchStarted:
	case <-time.After(time.Second):
		close(release)
		t.Fatal("resource fetcher did not start")
	}
	cancel()
	close(release)
	select {
	case result := <-resultCh:
		if result.fetched != nil { t.Fatalf("fetched resource = %#v, want nil after cancellation", result.fetched) }
		if !errors.Is(result.err, context.Canceled) { t.Fatalf("fetch error = %v, want context.Canceled", result.err) }
	case <-time.After(time.Second):
		t.Fatal("script fetch did not return after late successful response")
	}
	if got, want := budget.Used(), int64(len("late-script")); got != want {
		t.Fatalf("budget used = %d, want consumed response bytes %d", got, want)
	}
	fetcher.mu.Lock()
	active := fetcher.active
	fetcher.mu.Unlock()
	if active != 0 { t.Fatalf("fetch workers still active = %d, want 0", active) }
}

func TestCommitFetchedScriptResourceSkipsNotificationWhenAlreadyCanceled(t *testing.T) {
	finalURL, err := url.Parse("https://example.test/canceled-before-commit.js")
	if err != nil { t.Fatal(err) }
	request := &http.Request{Method: http.MethodGet, URL: finalURL, Header: make(http.Header)}
	fetched := &fetchedScriptResource{
		resource: &ResourceResponse{
			Request: ResourceRequest{URL: finalURL, Method: http.MethodGet},
			FinalURL: finalURL, StatusCode: http.StatusOK,
			Header: make(http.Header), Body: []byte("must-not-commit"),
		},
		finalURL: finalURL, request: request,
		response: &http.Response{StatusCode: http.StatusOK, Header: make(http.Header), Request: request},
	}
	candidate, err := newNavigationCandidate(context.Background(), 3037)
	if err != nil { t.Fatalf("create navigation candidate: %v", err) }
	defer candidate.close()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	var notifications atomic.Int32
	_, _, commitErr := commitFetchedScriptResourceWithHost(ctx, fetched, candidate,
		func(*http.Request, *http.Response, []byte) { notifications.Add(1) },
		func(_ *url.URL, cause error) error { return cause },
	)
	if !errors.Is(commitErr, context.Canceled) {
		t.Fatalf("commit error = %v, want context.Canceled", commitErr)
	}
	if got := notifications.Load(); got != 0 {
		t.Fatalf("request notifications = %d, want 0 for pre-canceled commit", got)
	}
	if len(candidate.loadedResources) != 0 {
		t.Fatalf("canceled commit appended %d candidate resources, want 0", len(candidate.loadedResources))
	}
}

func TestCommitFetchedScriptResourceDoesNotPublishAfterObserverCancels(t *testing.T) {
	finalURL, err := url.Parse("https://example.test/observer-canceled-commit.js")
	if err != nil { t.Fatal(err) }
	request := &http.Request{Method: http.MethodGet, URL: finalURL, Header: make(http.Header)}
	fetched := &fetchedScriptResource{
		resource: &ResourceResponse{
			Request: ResourceRequest{URL: finalURL, Method: http.MethodGet},
			FinalURL: finalURL, StatusCode: http.StatusOK,
			Header: make(http.Header), Body: []byte("must-not-commit"),
		},
		finalURL: finalURL, request: request,
		response: &http.Response{StatusCode: http.StatusOK, Header: make(http.Header), Request: request},
	}
	candidate, err := newNavigationCandidate(context.Background(), 3038)
	if err != nil { t.Fatalf("create navigation candidate: %v", err) }
	defer candidate.close()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var notifications atomic.Int32
	_, _, commitErr := commitFetchedScriptResourceWithHost(ctx, fetched, candidate,
		func(*http.Request, *http.Response, []byte) {
			notifications.Add(1)
			cancel() // Model a request observer synchronously canceling navigation.
		},
		func(_ *url.URL, cause error) error { return cause },
	)
	if !errors.Is(commitErr, context.Canceled) {
		t.Fatalf("commit error = %v, want context.Canceled", commitErr)
	}
	if got := notifications.Load(); got != 1 {
		t.Fatalf("request notifications = %d, want exactly one observer delivery", got)
	}
	if len(candidate.loadedResources) != 0 {
		t.Fatalf("observer-canceled commit appended %d candidate resources, want 0", len(candidate.loadedResources))
	}
}
 
func TestExecuteDocumentScriptsPreservesFetchCancellation(t *testing.T) {
	fetcher := &recordingScriptFetcher{fetchErr: context.Canceled}
	page := newInitializedPipelineTestPage(t, http.DefaultClient, "parser-pipeline-ExecuteDocumentScriptsPreservesFetchCancellation")
	page.pipeline = pagePipeline{fetcher: fetcher}
	candidate, err := newNavigationCandidate(context.Background(), 7); if err != nil { t.Fatal(err) }; defer candidate.close()
	baseURL, _ := url.Parse("https://example.test/index.html")
	_, err = page.executeDocumentScripts(context.Background(), scriptDocument(&xhtml.Node{Type: xhtml.ElementNode, Data: "script", Attr: []xhtml.Attribute{{Key: "src", Val: "/cancel.js"}}}), baseURL, 7, candidate)
	if !errors.Is(err, context.Canceled) { t.Fatalf("execution error = %v, want context.Canceled", err) }
	if len(candidate.loadedResources) != 0 || len(candidate.scripts) != 0 { t.Fatalf("cancelled fetch changed candidate state: resources=%d scripts=%d", len(candidate.loadedResources), len(candidate.scripts)) }
}

func scriptDocument(script *xhtml.Node) *Document {
	body := &xhtml.Node{Type: xhtml.ElementNode, Data: "body", FirstChild: script, LastChild: script}
	script.Parent = body
	html := &xhtml.Node{Type: xhtml.ElementNode, Data: "html", FirstChild: body, LastChild: body}
	body.Parent = html
	return &Document{root: html}
}


// TestAsyncSchedulingTakesPrecedenceOverDefer protects the HTML script
// scheduling rule when both boolean attributes are present.
func TestAsyncSchedulingTakesPrecedenceOverDefer(t *testing.T) {
	markup := `<html><head>
<script async defer src="/async-first.js"></script>
<script defer async src="/async-second.js"></script>
<script defer src="/defer.js"></script>
</head><body></body></html>`
	doc, err := parseDocument(strings.NewReader(markup))
	if err != nil { t.Fatalf("parse document: %v", err) }
	baseURL, _ := url.Parse("https://example.test/index.html")
	discovery := doc.DiscoverResources(baseURL)
	if len(discovery.Scripts) != 3 { t.Fatalf("discovered scripts = %d, want 3", len(discovery.Scripts)) }
	want := []ScriptScheduling{ScriptSchedulingAsync, ScriptSchedulingAsync, ScriptSchedulingDefer}
	for i, script := range discovery.Scripts {
		if script.Scheduling != want[i] {
			t.Errorf("DOM discovery scheduling[%d] = %v, want %v", i, script.Scheduling, want[i])
		}
	}

	var coordinator scriptParserCoordinator
	if err := coordinator.Parse(context.Background(), strings.NewReader(markup), func(context.Context, pageScript) error {
		t.Fatal("async/defer scripts must not execute at parser-blocking pauses")
		return nil
	}); err != nil { t.Fatalf("scan script scheduling: %v", err) }
	async := coordinator.AsyncScripts()
	deferred := coordinator.DeferredScripts()
	if len(async) != 2 || async[0].src != "/async-first.js" || async[1].src != "/async-second.js" {
		t.Fatalf("tokenizer async queue = %#v", async)
	}
	if len(deferred) != 1 || deferred[0].src != "/defer.js" {
		t.Fatalf("tokenizer defer queue = %#v", deferred)
	}
}

func TestScriptParserCoordinatorExecutesBlockingScriptsAndQueuesOthers(t *testing.T) {
	input := `<script>first()</script>
<script async src="/async-a.js"></script>
<script defer src="/defer-a.js"></script>
<script>second()</script>
<script async src="/async-b.js"></script>`
	var coordinator scriptParserCoordinator
	var executed []string
	if err := coordinator.Parse(context.Background(), strings.NewReader(input), func(ctx context.Context, script pageScript) error {
		if err := ctx.Err(); err != nil { return err }
		executed = append(executed, script.code)
		if coordinator.lifecycle.state != scriptParserStatePausedForBlockingScript {
			t.Fatalf("blocking script callback observed parser state %d, want paused", coordinator.lifecycle.state)
		}
		if coordinator.lifecycle.pausedOrder != script.order {
			t.Fatalf("paused script order = %d, want %d", coordinator.lifecycle.pausedOrder, script.order)
		}
		return nil
	}); err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if !reflect.DeepEqual(executed, []string{"first()", "second()"}) {
		t.Fatalf("blocking execution order = %#v", executed)
	}
	if coordinator.lifecycle.state != scriptParserStateCompleted {
		t.Fatalf("final parser state = %d, want completed", coordinator.lifecycle.state)
	}
	async := coordinator.AsyncScripts()
	if len(async) != 2 || async[0].src != "/async-a.js" || async[1].src != "/async-b.js" {
		t.Fatalf("async queue = %#v", async)
	}
	deferred := coordinator.DeferredScripts()
	if len(deferred) != 1 || deferred[0].src != "/defer-a.js" {
		t.Fatalf("deferred queue = %#v", deferred)
	}
	// Returned queues are snapshots and cannot mutate coordinator-owned state.
	async[0].src = "/mutated.js"
	if coordinator.AsyncScripts()[0].src != "/async-a.js" {
		t.Fatal("AsyncScripts exposed its internal queue")
	}
}

func TestScriptParserCoordinatorExecutesInlineAsyncAndDeferImmediately(t *testing.T) {
	input := `<script async>inlineAsync()</script>
<script defer>inlineDefer()</script>
<script async src="/external.js"></script>`
	var coordinator scriptParserCoordinator
	var executed []string
	if err := coordinator.Parse(context.Background(), strings.NewReader(input), func(_ context.Context, script pageScript) error {
		executed = append(executed, script.code)
		if script.scheduling != ScriptSchedulingParserBlocking {
			t.Errorf("inline script scheduling = %v, want parser-blocking", script.scheduling)
		}
		return nil
	}); err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if !reflect.DeepEqual(executed, []string{"inlineAsync()", "inlineDefer()"}) {
		t.Fatalf("executed inline scripts = %#v", executed)
	}
	if len(coordinator.AsyncScripts()) != 1 || coordinator.AsyncScripts()[0].src != "/external.js" {
		t.Fatalf("external async queue = %#v", coordinator.AsyncScripts())
	}
	if len(coordinator.DeferredScripts()) != 0 {
		t.Fatalf("inline defer unexpectedly queued: %#v", coordinator.DeferredScripts())
	}
}

func TestScriptParserCoordinatorFailureIsTerminal(t *testing.T) {
	wantErr := errors.New("script execution failed")
	var coordinator scriptParserCoordinator
	err := coordinator.Parse(context.Background(), strings.NewReader(`<script>broken()</script><script>unreached()</script>`), func(context.Context, pageScript) error {
		return wantErr
	})
	if !errors.Is(err, wantErr) {
		t.Fatalf("Parse error = %v, want wrapped execution error %v", err, wantErr)
	}
	if coordinator.lifecycle.state != scriptParserStateFailed {
		t.Fatalf("parser state = %d, want failed", coordinator.lifecycle.state)
	}
	if err := coordinator.Parse(context.Background(), strings.NewReader(""), func(context.Context, pageScript) error { return nil }); err == nil {
		t.Fatal("reused terminal parser coordinator")
	}
}

func TestScriptParserCoordinatorRejectsInvalidInputsAndCancellation(t *testing.T) {
	var coordinator scriptParserCoordinator
	if err := coordinator.Parse(context.Background(), strings.NewReader(""), nil); err == nil {
		t.Fatal("accepted nil script executor")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	err := coordinator.Parse(ctx, strings.NewReader(`<script>ignored()</script>`), func(context.Context, pageScript) error {
		t.Fatal("executed script after cancellation")
		return nil
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("Parse error = %v, want context.Canceled", err)
	}
	if coordinator.lifecycle.state != scriptParserStateFailed {
		t.Fatalf("parser state = %d, want failed after cancellation", coordinator.lifecycle.state)
	}
}


func TestHTML5TreeBuilderPreservesTableInsertionModes(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<!doctype html><table id="grid">before<tr><td id="cell">value</td></tr>after</table>`))
	if err != nil { t.Fatalf("parseDocument: %v", err) }
	table := doc.GetElementByID("grid")
	cell := doc.GetElementByID("cell")
	if table == nil || cell == nil { t.Fatal("HTML5 tree builder lost table or cell") }
	if cell.node.Parent == nil || cell.node.Parent.Data != "tr" { t.Fatalf("cell parent = %#v, want tr", cell.node.Parent) }
	if cell.node.Parent.Parent == nil || cell.node.Parent.Parent.Data != "tbody" {
		t.Fatalf("row parent = %#v, want implied tbody", cell.node.Parent.Parent)
	}
	var fostered strings.Builder
	for node := table.node.PrevSibling; node != nil && node.Type == xhtml.TextNode; node = node.PrevSibling {
		fostered.WriteString(node.Data)
	}
	if got := fostered.String(); !strings.Contains(got, "before") || !strings.Contains(got, "after") {
		t.Fatalf("foster-parented text before table = %q, want both before and after table text", got)
	}
}

func TestHTML5TreeBuilderKeepsScriptRawTextOutOfDOMMarkup(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<!doctype html><script id="raw">if (a < b) { value = "<p>"; }</script><p id="after">visible</p>`))
	if err != nil { t.Fatalf("parseDocument: %v", err) }
	script := doc.GetElementByID("raw")
	after := doc.GetElementByID("after")
	if script == nil || after == nil { t.Fatal("HTML5 tree builder lost script or following paragraph") }
	if script.node.FirstChild == nil || script.node.FirstChild.Type != xhtml.TextNode {
		t.Fatalf("script first child = %#v, want raw-text node", script.node.FirstChild)
	}
	if got := textContent(script.node); got != `if (a < b) { value = "<p>"; }` {
		t.Fatalf("script raw text = %q", got)
	}
	if doc.GetElementByID("p") != nil { t.Fatal("parsed markup-like script text as a DOM paragraph") }
}

func TestHTML5TreeBuilderRecoversMisnestedFormattingElements(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<!doctype html><p id="formatting"><b>one<i>two</b>three</i>four`))
	if err != nil { t.Fatalf("parseDocument: %v", err) }
	paragraph := doc.GetElementByID("formatting")
	if paragraph == nil { t.Fatal("HTML5 tree builder lost paragraph after misnested formatting markup") }
	bold := findFirst(paragraph.node, func(node *xhtml.Node) bool {
		return node.Type == xhtml.ElementNode && node.Data == "b"
	})
	if bold == nil || bold.Parent != paragraph.node { t.Fatal("HTML5 adoption-agency recovery lost the expected bold element") }
	boldItalic := findFirst(bold, func(node *xhtml.Node) bool {
		return node.Type == xhtml.ElementNode && node.Data == "i"
	})
	if boldItalic == nil || textContent(boldItalic) != "two" {
		got := ""
		if boldItalic != nil { got = textContent(boldItalic) }
		t.Fatalf("bold's recovered italic content = %q, want two", got)
	}
	var reconstructedItalic *xhtml.Node
	for sibling := bold.NextSibling; sibling != nil; sibling = sibling.NextSibling {
		if sibling.Type == xhtml.ElementNode && sibling.Data == "i" {
			reconstructedItalic = sibling
			break
		}
	}
	reconstructedItalicText := ""
	if reconstructedItalic != nil { reconstructedItalicText = textContent(reconstructedItalic) }
	if reconstructedItalic == nil || reconstructedItalicText != "three" {
		t.Fatalf("reconstructed italic sibling content = %q, want three", reconstructedItalicText)
	}
	if got := textContent(paragraph.node); got != "onetwothreefour" {
		t.Fatalf("recovered paragraph text = %q, want onetwothreefour", got)
	}
}
func TestIncrementalHTML5ParserPausesAfterCompletedScript(t *testing.T) {
	source := `<!doctype html><html><body><p id="before">before</p><table id="grid">before<tr><td>cell</td></tr>after</table><p id="formatting"><b>one<i>two</b>three</i>four</p><svg><title>vector</title></svg><script id="blocking">window.flag = 1;</script><p id="after-first">after first</p><script id="second">window.second = 2;</script><table id="later">x<tr><td>y</td></tr></table><p id="after">after</p></body></html>`
	session := xhtml.NewParserSession(strings.NewReader(source))
	script, err := session.NextScript()
	if err != nil { t.Fatalf("NextScript: %v", err) }
	if script == nil || script.Data != "script" { t.Fatalf("script = %#v, want completed script node", script) }
	if script.FirstChild == nil || script.FirstChild.Type != xhtml.TextNode || script.FirstChild.Data != "window.flag = 1;" {
		t.Fatalf("script text node = %#v, want complete script source", script.FirstChild)
	}
	hasID := func(root *xhtml.Node, id string) bool {
		var visit func(*xhtml.Node) bool
		visit = func(node *xhtml.Node) bool {
			if node == nil { return false }
			for _, attr := range node.Attr {
				if attr.Key == "id" && attr.Val == id { return true }
			}
			for child := node.FirstChild; child != nil; child = child.NextSibling {
				if visit(child) { return true }
			}
			return false
		}
		return visit(root)
	}
	partial := session.Document()
	if !hasID(partial, "before") || !hasID(partial, "blocking") {
		t.Fatal("document at script pause is missing preceding content or the completed script")
	}
	if hasID(partial, "after-first") || hasID(partial, "second") {
		t.Fatal("parser consumed markup after the first script before yielding control")
	}
	next, err := session.NextScript()
	if err != nil { t.Fatalf("resume NextScript: %v", err) }
	if next == nil || next.Data != "script" || next.FirstChild == nil || next.FirstChild.Data != "window.second = 2;" {
		t.Fatalf("second script = %#v, want the next complete script in document order", next)
	}
	if !hasID(session.Document(), "after-first") || !hasID(session.Document(), "second") || hasID(session.Document(), "after") {
		t.Fatal("second pause did not preserve the expected partial DOM boundary")
	}
	if next, err = session.NextScript(); err != nil || next != nil {
		t.Fatalf("resume after second script = (%#v, %v), want (nil, nil)", next, err)
	}
	if !hasID(session.Document(), "after") || !hasID(session.Document(), "later") {
		t.Fatal("resumed parser did not construct markup after the second script")
	}
	if next, err = session.NextScript(); err != nil || next != nil {
		t.Fatalf("NextScript after EOF = (%#v, %v), want (nil, nil)", next, err)
	}
	want, err := xhtml.Parse(strings.NewReader(source))
	if err != nil { t.Fatalf("one-shot HTML5 parse: %v", err) }
	var gotMarkup, wantMarkup bytes.Buffer
	if err := xhtml.Render(&gotMarkup, session.Document()); err != nil { t.Fatalf("render resumed tree: %v", err) }
	if err := xhtml.Render(&wantMarkup, want); err != nil { t.Fatalf("render one-shot tree: %v", err) }
	if !bytes.Equal(gotMarkup.Bytes(), wantMarkup.Bytes()) {
		t.Fatalf("resumed HTML5 tree differs from one-shot tree\nresumed: %s\none-shot: %s", gotMarkup.String(), wantMarkup.String())
	}
}


func TestHTMLDocumentParserSessionSharesLiveDocument(t *testing.T) {
	var parser ResumableHTMLDocumentParser = html5DocumentParser{}
	ctx := context.Background()
	session, err := parser.NewSession(ctx, strings.NewReader(`<!doctype html><html><body><p id="before">before</p><script id="blocking">window.flag = 1;</script><p id="after">after</p></body></html>`))
	if err != nil { t.Fatalf("NewSession: %v", err) }
	first, err := session.NextScript()
	if err != nil { t.Fatalf("NextScript: %v", err) }
	if first == nil || first.node == nil || first.node.Data != "script" { t.Fatalf("first script = %#v", first) }
	if first.document != session.Document() { t.Fatal("script element is not attached to the session's live Document wrapper") }
	if session.Document().GetElementByID("before") == nil || session.Document().GetElementByID("after") != nil {
		t.Fatal("live Document does not reflect the parser pause boundary")
	}
	first.node.Attr = append(first.node.Attr, xhtml.Attribute{Key: "data-executed", Val: "true"})
	next, err := session.NextScript()
	if err != nil { t.Fatalf("resume NextScript: %v", err) }
	if next != nil { t.Fatalf("next script = %#v, want EOF", next) }
	blocking := session.Document().GetElementByID("blocking")
	if blocking == nil { t.Fatal("resumed document lost the paused script element") }
	foundMutation := false
	for _, attr := range blocking.node.Attr {
		if attr.Key == "data-executed" && attr.Val == "true" { foundMutation = true }
	}
	if !foundMutation { t.Fatal("script-side DOM mutation was not retained by the resumed parser document") }
	if session.Document().GetElementByID("after") == nil { t.Fatal("resumed parser did not finish the live document") }
}

func TestHTMLDocumentParserSessionHonorsCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	var parser ResumableHTMLDocumentParser = html5DocumentParser{}
	session, err := parser.NewSession(ctx, strings.NewReader(`<script>1</script><p>later</p>`))
	if err != nil { t.Fatalf("NewSession: %v", err) }
	cancel()
	if _, err := session.NextScript(); !errors.Is(err, context.Canceled) {
		t.Fatalf("NextScript error = %v, want context.Canceled", err)
	}
}


func TestIncrementalHTML5ParserDistinguishesTemplateAndForeignScripts(t *testing.T) {
	session := xhtml.NewParserSession(strings.NewReader(`<!doctype html><template id="template"><script id="inert">template()</script></template><svg><script>foreign()</script></svg><script id="active">active()</script>`))
	first, err := session.NextScript()
	if err != nil { t.Fatalf("first NextScript: %v", err) }
	if first == nil || first.Data != "script" || first.Namespace != "" {
		t.Fatalf("first script = %#v, want HTML-namespace template script", first)
	}
	insideTemplate := false
	for ancestor := first.Parent; ancestor != nil; ancestor = ancestor.Parent {
		if ancestor.Type == xhtml.ElementNode && ancestor.Data == "template" { insideTemplate = true }
	}
	if !insideTemplate { t.Fatal("first yielded script is not inside the template; caller cannot classify it as inert") }
	second, err := session.NextScript()
	if err != nil { t.Fatalf("second NextScript: %v", err) }
	if second == nil || second.Data != "script" { t.Fatalf("second script = %#v, want active HTML script", second) }
	activeID := ""
	for _, attr := range second.Attr {
		if attr.Key == "id" { activeID = attr.Val }
	}
	if activeID != "active" { t.Fatalf("second script id = %q, want active (foreign SVG script must not pause HTML parsing)", activeID) }
	if third, err := session.NextScript(); err != nil || third != nil {
		t.Fatalf("third NextScript = (%#v, %v), want (nil, nil)", third, err)
	}
}


func TestResourceDiscoveryIgnoresTemplateAndForeignScripts(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<!doctype html><template><link rel="stylesheet" href="/inert.css"><img src="/inert.png"><script src="/inert.js">inert()</script></template><svg><script src="/foreign.js">foreign()</script></svg><script src="/active.js">active()</script>`))
	if err != nil { t.Fatalf("parseDocument: %v", err) }
	base, _ := url.Parse("https://example.test/index.html")
	discovery := doc.DiscoverResources(base)
	if len(discovery.Scripts) != 1 {
		t.Fatalf("discovered scripts = %d, want only the active HTML script: %#v", len(discovery.Scripts), discovery.Scripts)
	}
	if discovery.Scripts[0].SourceURL == nil || discovery.Scripts[0].SourceURL.Path != "/active.js" {
		t.Fatalf("discovered script URL = %#v, want /active.js", discovery.Scripts[0].SourceURL)
	}
	if len(discovery.Resources) != 1 || discovery.Resources[0].Kind != ResourceKindClassicScript || discovery.Resources[0].URL.Path != "/active.js" {
		t.Fatalf("discovered resources = %#v, want only active classic script resource", discovery.Resources)
	}
}

func TestExecuteDocumentScriptsSkipsTemplateAndForeignScripts(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<!doctype html><template><script>template()</script></template><svg><script>foreign()</script></svg><script>active()</script>`))
	if err != nil { t.Fatalf("parseDocument: %v", err) }
	var executed []string
	page := newInitializedPipelineTestPage(t, http.DefaultClient, "parser-pipeline-ExecuteDocumentScriptsSkipsTemplateAndForeignScripts")
	page.pipeline = pagePipeline{
			scriptExecutor: ScriptExecutorFunc(func(_ context.Context, execution ScriptExecution) error {
				executed = append(executed, execution.Source)
			return nil
		}),
	}
	candidate := &navigationCandidate{budget: NewResourceBudget(defaultMaxNavigationBytes)}
	defer candidate.close()
	base, _ := url.Parse("https://example.test/index.html")
	if _, err := page.executeDocumentScripts(context.Background(), doc, base, 1, candidate); err != nil {
		t.Fatalf("executeDocumentScripts: %v", err)
	}
	if !reflect.DeepEqual(executed, []string{"active()"}) {
		t.Fatalf("executed scripts = %#v, want only active HTML script", executed)
	}
}

func TestResourceDiscoveryClassifiesScriptKindsAndScheduling(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<!doctype html><script id="blocking">blocking()</script><script id="async" async src="/async.js"></script><script id="defer" defer src="/defer.js"></script><script id="module" type="module" src="/module.js"></script><script id="json" type="application/json">{"ok":true}</script>`))
	if err != nil { t.Fatalf("parseDocument: %v", err) }
	base, _ := url.Parse("https://example.test/index.html")
	discovery := doc.DiscoverResources(base)
	if len(discovery.Scripts) != 5 { t.Fatalf("script records = %d, want 5: %#v", len(discovery.Scripts), discovery.Scripts) }
	want := []struct { kind ScriptKind; scheduling ScriptScheduling; external bool }{
		{ScriptKindClassic, ScriptSchedulingParserBlocking, false},
		{ScriptKindClassic, ScriptSchedulingAsync, true},
		{ScriptKindClassic, ScriptSchedulingDefer, true},
		{ScriptKindModule, ScriptSchedulingDefer, true},
		{ScriptKindUnsupported, ScriptSchedulingParserBlocking, false},
	}
	for i, expected := range want {
		got := discovery.Scripts[i]
		if got.Kind != expected.kind || got.Scheduling != expected.scheduling || got.External != expected.external {
			t.Errorf("script[%d] = {kind:%v scheduling:%v external:%v}, want {kind:%v scheduling:%v external:%v}", i, got.Kind, got.Scheduling, got.External, expected.kind, expected.scheduling, expected.external)
		}
	}
	if len(discovery.Resources) != 3 {
		t.Fatalf("script resources = %#v, want async classic, defer classic, and module external resources", discovery.Resources)
	}
	if discovery.Resources[0].Order != 1 || discovery.Resources[1].Order != 2 || discovery.Resources[2].Order != 3 {
		t.Fatalf("script resource order = [%d %d %d], want [1 2 3]", discovery.Resources[0].Order, discovery.Resources[1].Order, discovery.Resources[2].Order)
	}
}

func TestResourceDiscoveryCapturesPrecedingStylesheetBlockers(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<!doctype html><link rel="stylesheet" href="/before.css"><script id="blocking">blocking()</script><script async src="/async.js"></script><link rel="stylesheet" href="/after.css"><script id="later">later()</script>`))
	if err != nil { t.Fatalf("parseDocument: %v", err) }
	base, _ := url.Parse("https://example.test/index.html")
	discovery := doc.DiscoverResources(base)
	if len(discovery.Scripts) != 3 { t.Fatalf("scripts = %d, want 3", len(discovery.Scripts)) }
	want := [][]int{{0}, nil, {0, 3}}
	for i, expected := range want {
		if !reflect.DeepEqual(discovery.Scripts[i].BlockingStylesheetOrders, expected) {
			t.Errorf("script[%d] blocking stylesheet orders = %v, want %v", i, discovery.Scripts[i].BlockingStylesheetOrders, expected)
		}
	}
	if len(discovery.Resources) != 3 {
		t.Fatalf("resources = %#v, want two stylesheets and one external async script", discovery.Resources)
	}
	if discovery.Resources[0].Kind != ResourceKindStylesheet || discovery.Resources[0].Order != 0 ||
		discovery.Resources[1].Kind != ResourceKindClassicScript || discovery.Resources[1].Order != 2 ||
		discovery.Resources[2].Kind != ResourceKindStylesheet || discovery.Resources[2].Order != 3 {
		t.Fatalf("resource order/kinds = %#v, want stylesheet(0), async script(2), stylesheet(3)", discovery.Resources)
	}
}

func TestBuildScriptResourceCheckpointsResolveOnlyPrecedingStylesheets(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<!doctype html><link rel="stylesheet" href="/before.css"><script src="/blocking.js">ignored</script><link id="after-style" rel="stylesheet" href="/after.css"><script async src="/async.js"></script><script defer>deferred()</script>`))
	if err != nil { t.Fatalf("parseDocument: %v", err) }
	base, _ := url.Parse("https://example.test/index.html")
	discovery := doc.DiscoverResources(base)
	checkpoints := BuildScriptResourceCheckpoints(discovery)
	if len(checkpoints) != 1 {
		t.Fatalf("checkpoints = %d, want only one parser-blocking classic checkpoint", len(checkpoints))
	}
	checkpoint := checkpoints[0]
	if checkpoint.Script.Order != 1 || checkpoint.Script.Kind != ScriptKindClassic || checkpoint.Script.Scheduling != ScriptSchedulingParserBlocking {
		t.Fatalf("checkpoint script = %#v, want parser-blocking classic script at order 1", checkpoint.Script)
	}
	if len(checkpoint.Stylesheets) != 1 || checkpoint.Stylesheets[0].Order != 0 || checkpoint.Stylesheets[0].URL.Path != "/before.css" {
		t.Fatalf("checkpoint stylesheets = %#v, want only preceding /before.css", checkpoint.Stylesheets)
	}
	if checkpoint.ExternalScript == nil || checkpoint.ExternalScript.Order != 1 || checkpoint.ExternalScript.URL.Path != "/blocking.js" {
		t.Fatalf("external script request = %#v, want /blocking.js at order 1", checkpoint.ExternalScript)
	}
}

func TestRunParserBlockingScriptSessionHandlesScriptsBeforeResuming(t *testing.T) {
	ctx := context.Background()
	base, _ := url.Parse("https://example.test/index.html")
	var parser ResumableHTMLDocumentParser = html5DocumentParser{}
	session, err := parser.NewSession(ctx, strings.NewReader(`<!doctype html><html><head><link rel="stylesheet" href="/before.css"><script src="/first.js"></script><link id="after-style" rel="stylesheet" href="/after.css"><script async src="/async.js"></script><script>inline()</script></head><body><p id="after">after</p></body></html>`))
	if err != nil { t.Fatalf("NewSession: %v", err) }

	var gotOrders []int
	var gotStylesheets []int
	liveDocument := session.Document()
	err = runParserBlockingScriptSession(ctx, session, base, 1024, 768, func(_ context.Context, element *Element, checkpoint ScriptResourceCheckpoint) error {
		if session.Document() != liveDocument { t.Fatal("parser replaced the live document between pauses") }
		if len(gotOrders) == 0 && liveDocument.GetElementByID("after-style") != nil {
			t.Fatal("parser consumed content after the first script before its checkpoint handler ran")
		}
		if len(gotOrders) == 1 && liveDocument.GetElementByID("after-style") == nil {
			t.Fatal("parser did not resume through the stylesheet after the first script")
		}
		if element == nil || element.node == nil { t.Fatal("handler received an empty script element") }
		gotOrders = append(gotOrders, checkpoint.Script.Order)
		gotStylesheets = append(gotStylesheets, len(checkpoint.Stylesheets))
		if checkpoint.Script.External && checkpoint.ExternalScript == nil {
			t.Fatalf("external parser-blocking script at order %d has no request", checkpoint.Script.Order)
		}
		if !checkpoint.Script.External && checkpoint.ExternalScript != nil {
			t.Fatalf("inline parser-blocking script unexpectedly has external request: %#v", checkpoint.ExternalScript)
		}
		return nil
	})
	if err != nil { t.Fatalf("runParserBlockingScriptSession: %v", err) }
	if !reflect.DeepEqual(gotStylesheets, []int{1, 2}) {
		t.Fatalf("stylesheet checkpoint sizes = %#v, want [1 2]", gotStylesheets)
	}
	if len(gotOrders) != 2 || gotOrders[0] >= gotOrders[1] {
		t.Fatalf("handled script orders = %#v, want two ordered parser-blocking classic scripts", gotOrders)
	}
	if session.Document().GetElementByID("after") == nil {
		t.Fatal("parser session did not resume through the document after the final script")
	}
}

func TestRunParserBlockingScriptSessionStopsOnHandlerError(t *testing.T) {
	ctx := context.Background()
	base, _ := url.Parse("https://example.test/index.html")
	var parser ResumableHTMLDocumentParser = html5DocumentParser{}
	session, err := parser.NewSession(ctx, strings.NewReader(`<script>first()</script><script>second()</script>`))
	if err != nil { t.Fatalf("NewSession: %v", err) }
	wantErr := errors.New("script execution failed")
	calls := 0
	err = runParserBlockingScriptSession(ctx, session, base, 0, 0, func(context.Context, *Element, ScriptResourceCheckpoint) error {
		calls++
		return wantErr
	})
	if !errors.Is(err, wantErr) { t.Fatalf("error = %v, want handler error", err) }
	if calls != 1 { t.Fatalf("handler calls = %d, want 1", calls) }
}

func TestParserScriptExecutionSessionReusesRuntimeAndDocument(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body><p id="target">before</p></body></html>`))
	if err != nil { t.Fatalf("parseDocument: %v", err) }
	base, _ := url.Parse("https://example.test/index.html")
	var runtimes []any
	var documents []*Document
	var sources []string
	page := newInitializedPipelineTestPage(t, http.DefaultClient, "parser-session-reuse-test")
	page.pipeline.scriptExecutor = ScriptExecutorFunc(func(_ context.Context, execution ScriptExecution) error {
		runtimes = append(runtimes, execution.Runtime)
		documents = append(documents, execution.Document)
		sources = append(sources, execution.Source)
		return nil
	})
	session, err := page.newParserScriptExecutionSession(doc, base)
	if err != nil { t.Fatalf("newParserScriptExecutionSession: %v", err) }
	defer session.owner.close()
	candidate := &navigationCandidate{}
	defer candidate.close()
	first := ScriptRecord{Kind: ScriptKindClassic, Scheduling: ScriptSchedulingParserBlocking, Order: 1}
	second := ScriptRecord{Kind: ScriptKindClassic, Scheduling: ScriptSchedulingParserBlocking, Order: 2}
	if err := session.Execute(context.Background(), candidate, first, "window.first = true;"); err != nil { t.Fatalf("execute first: %v", err) }
	if err := session.Execute(context.Background(), candidate, second, "window.second = true;"); err != nil { t.Fatalf("execute second: %v", err) }
	if len(runtimes) != 2 || runtimes[0] == nil || runtimes[0] != runtimes[1] {
		t.Fatalf("runtime handles = %#v, want the same non-nil runtime", runtimes)
	}
	if len(documents) != 2 || documents[0] != doc || documents[1] != doc {
		t.Fatalf("documents = %#v, want the same live document", documents)
	}
	if !reflect.DeepEqual(sources, []string{"window.first = true;", "window.second = true;"}) {
		t.Fatalf("sources = %#v", sources)
	}
	if len(candidate.scripts) != 2 || candidate.scripts[0].Record.Order != 1 || candidate.scripts[1].Record.Order != 2 {
		t.Fatalf("candidate script records = %#v", candidate.scripts)
	}
	if len(session.eventLoop.tasks) != 0 || len(session.eventLoop.microtasks) != 0 {
		t.Fatalf("parser event loop retained work after script checkpoints: tasks=%d microtasks=%d", len(session.eventLoop.tasks), len(session.eventLoop.microtasks))
	}
}

func TestParserScriptExecutionSessionDoesNotRecordFailedScript(t *testing.T) {
	doc, err := parseDocument(strings.NewReader("<html><body></body></html>"))
	if err != nil { t.Fatalf("parseDocument: %v", err) }
	page := &Page{
		browserContext: &BrowserContext{browser: &Browser{}, localStorage: make(map[string]*Storage)},
		sessionStorage: NewStorage(),pipeline: pagePipeline{scriptExecutor: ScriptExecutorFunc(func(context.Context, ScriptExecution) error {
		return errors.New("parser script execution failed")
	})}}
	session, err := page.newParserScriptExecutionSession(doc, nil, 1)
	if err != nil { t.Fatalf("newParserScriptExecutionSession: %v", err) }
	defer session.owner.close()
	candidate := &navigationCandidate{sequence: 1}
	record := ScriptRecord{Kind: ScriptKindClassic, Scheduling: ScriptSchedulingParserBlocking, Order: 1}
	if err := session.Execute(context.Background(), candidate, record, "throw new Error('failure')"); err == nil {
		t.Fatal("failed parser script unexpectedly executed")
	}
	if len(candidate.scripts) != 0 {
		t.Fatalf("failed parser script records = %d, want 0", len(candidate.scripts))
	}
}

func TestParserScriptExecutionSessionRejectsNonBlockingAndOversizedScripts(t *testing.T) {
	doc, err := parseDocument(strings.NewReader("<html><body></body></html>"))
	if err != nil { t.Fatalf("parseDocument: %v", err) }
	page := &Page{
		browserContext: &BrowserContext{browser: &Browser{}, localStorage: make(map[string]*Storage)},
		sessionStorage: NewStorage(),pipeline: pagePipeline{scriptExecutor: ScriptExecutorFunc(func(context.Context, ScriptExecution) error { return nil })}}
	session, err := page.newParserScriptExecutionSession(doc, nil)
	if err != nil { t.Fatalf("newParserScriptExecutionSession: %v", err) }
	defer session.owner.close()
	if err := session.Execute(context.Background(), nil, ScriptRecord{Kind: ScriptKindClassic, Scheduling: ScriptSchedulingAsync}, "1"); err == nil {
		t.Fatal("async script was accepted by parser-blocking execution session")
	}
	if err := session.Execute(context.Background(), nil, ScriptRecord{Kind: ScriptKindClassic, Scheduling: ScriptSchedulingParserBlocking}, strings.Repeat("x", maxScriptBytes+1)); err == nil {
		t.Fatal("oversized script was accepted")
	}
}

func TestHandleParserBlockingCheckpointLoadsDependenciesBeforeExecuting(t *testing.T) {
	var requests []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests = append(requests, r.URL.Path)
		switch r.URL.Path {
		case "/a.css": _, _ = io.WriteString(w, `@import url("/import.css"); .a { color: red; }`)
		case "/import.css": _, _ = io.WriteString(w, `.imported { display: block; }`)
		case "/a.js": _, _ = io.WriteString(w, `window.checkpointRan = true;`)
		default: http.NotFound(w, r)
		}
	}))
	defer server.Close()

	markup := `<html><head><link rel="stylesheet" href="/a.css"><style>.inline { color: blue; }</style><script src="/a.js"></script><style>.later { color: green; }</style></head><body></body></html>`
	doc, err := parseDocument(strings.NewReader(markup))
	if err != nil { t.Fatalf("parseDocument: %v", err) }
	base, _ := url.Parse(server.URL + "/index.html")
	discovery := doc.DiscoverResourcesForViewport(base, 1024, 768)
	checkpoints := BuildScriptResourceCheckpoints(discovery)
	if len(checkpoints) != 1 || len(checkpoints[0].Stylesheets) != 1 || checkpoints[0].ExternalScript == nil {
		t.Fatalf("unexpected checkpoints: %#v", checkpoints)
	}
	var executed ScriptExecution
	browser, err := New(WithHTTPClient(server.Client()))
	if err != nil { t.Fatalf("New: %v", err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatalf("NewPage: %v", err) }
	page.renderConfig = RenderConfig{ViewportWidth: 1024, ViewportHeight: 768}
	page.pipeline = pagePipeline{
		fetcher: &HTTPResourceLoader{Client: server.Client()},
		maxResourceBytes: 1 << 20,
		scriptExecutor: ScriptExecutorFunc(func(_ context.Context, execution ScriptExecution) error {
			executed = execution
			return nil
		}),
	}
	scriptSession, err := page.newParserScriptExecutionSession(doc, base)
	if err != nil { t.Fatalf("newParserScriptExecutionSession: %v", err) }
	defer scriptSession.owner.close()
	candidate := &navigationCandidate{budget: NewResourceBudget(4 << 20)}
	defer candidate.close()
	if err := page.handleParserBlockingCheckpoint(context.Background(), checkpoints[0], scriptSession, candidate, 1, cssStylesheetProcessor{}, make(map[string]string), make(map[string][]cssStylesheetSource)); err != nil {
		t.Fatalf("handleParserBlockingCheckpoint: %v", err)
	}
	if !reflect.DeepEqual(requests, []string{"/a.css", "/import.css", "/a.js"}) {
		t.Fatalf("request order = %#v", requests)
	}
	if executed.Source != `window.checkpointRan = true;` || executed.Document != doc || executed.Runtime == nil {
		t.Fatalf("script execution = %#v", executed)
	}
	if len(candidate.loadedResources) != 3 {
		t.Fatalf("loaded resources = %d, want stylesheet, import, and script", len(candidate.loadedResources))
	}
	if len(candidate.stylesheets) != 2 {
		t.Fatalf("prepared stylesheet models = %d, want preceding inline and external stylesheets", len(candidate.stylesheets))
	}
	if len(doc.parsedStyleSheets) != 2 {
		t.Fatalf("parsed stylesheet nodes = %d, want inline and external stylesheets", len(doc.parsedStyleSheets))
	}
	if len(candidate.scripts) != 1 || candidate.scripts[0].Record.Order != checkpoints[0].Script.Order {
		t.Fatalf("candidate scripts = %#v", candidate.scripts)
	}
}

func TestHandleParserBlockingCheckpointStopsOnStylesheetFailure(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "missing stylesheet", http.StatusNotFound)
	}))
	defer server.Close()
	doc, err := parseDocument(strings.NewReader(`<html><head><link rel="stylesheet" href="/missing.css"><script>window.shouldNotRun = true;</script></head></html>`))
	if err != nil { t.Fatalf("parseDocument: %v", err) }
	base, _ := url.Parse(server.URL + "/index.html")
	discovery := doc.DiscoverResourcesForViewport(base, 800, 600)
	checkpoints := BuildScriptResourceCheckpoints(discovery)
	if len(checkpoints) != 1 { t.Fatalf("checkpoints = %d", len(checkpoints)) }
	executed := false
	browser, err := New(WithHTTPClient(server.Client()))
	if err != nil { t.Fatalf("New: %v", err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatalf("NewPage: %v", err) }
	page.pipeline = pagePipeline{
		fetcher: &HTTPResourceLoader{Client: server.Client()},
		scriptExecutor: ScriptExecutorFunc(func(context.Context, ScriptExecution) error { executed = true; return nil }),
	}
	session, err := page.newParserScriptExecutionSession(doc, base)
	if err != nil { t.Fatalf("newParserScriptExecutionSession: %v", err) }
	defer session.owner.close()
	candidate := &navigationCandidate{budget: NewResourceBudget(1 << 20)}
	defer candidate.close()
	err = page.handleParserBlockingCheckpoint(context.Background(), checkpoints[0], session, candidate, 1, cssStylesheetProcessor{}, nil, nil)
	if err == nil { t.Fatal("expected stylesheet HTTP status error") }
	if executed { t.Fatal("script executed after preceding stylesheet failed") }
}

func TestNavigateUsesResumableParserAndExecutesBlockingScriptsBeforeLaterDOM(t *testing.T) {
	var mu sync.Mutex
	var requests []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		requests = append(requests, r.URL.Path)
		mu.Unlock()
		switch r.URL.Path {
		case "/index.html":
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = io.WriteString(w, `<!doctype html><html><head><link rel="stylesheet" href="/before.css"><script src="/blocking.js"></script><script>window.inlineAfterExternal = true;</script></head><body><div id="later">parsed later</div></body></html>`)
		case "/before.css":
			_, _ = io.WriteString(w, `.before { color: red; }`)
		case "/blocking.js":
			_, _ = io.WriteString(w, `window.externalRan = true;`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	var executions []ScriptExecution
	page := newInitializedPipelineTestPage(t, server.Client(), "resumable-navigation-test")
	page.renderConfig = RenderConfig{ViewportWidth: 1024, ViewportHeight: 768}
	page.pipeline.scriptExecutor = ScriptExecutorFunc(func(_ context.Context, execution ScriptExecution) error {
		if execution.Document.GetElementByID("later") != nil {
			return errors.New("parser-blocking script ran after later body content was parsed")
		}
		if len(execution.Document.parsedStyleSheets) != 1 {
			return errors.New("blocking script did not observe exactly one prepared stylesheet node")
		}
		executions = append(executions, execution)
		return nil
	})
	if err := page.Navigate(context.Background(), server.URL+"/index.html"); err != nil {
		t.Fatalf("Navigate: %v", err)
	}
	if len(executions) != 2 {
		t.Fatalf("executed scripts = %d, want two parser-blocking classic scripts", len(executions))
	}
	if executions[0].Record.External != true || executions[0].Source != `window.externalRan = true;` {
		t.Fatalf("first execution = %#v, want fetched external classic script", executions[0])
	}
	if executions[1].Record.External || executions[1].Source != `window.inlineAfterExternal = true;` {
		t.Fatalf("second execution = %#v, want following inline classic script", executions[1])
	}
	if executions[0].Runtime == nil || executions[0].Runtime != executions[1].Runtime {
		t.Fatal("parser-blocking scripts did not share one JavaScript runtime")
	}
	if page.Document() == nil || page.Document().GetElementByID("later") == nil {
		t.Fatal("committed document is missing content parsed after the scripts")
	}
	mu.Lock()
	gotRequests := append([]string(nil), requests...)
	mu.Unlock()
	if !reflect.DeepEqual(gotRequests, []string{"/index.html", "/before.css", "/blocking.js"}) {
		t.Fatalf("request order = %#v", gotRequests)
	}
}

func TestComputedStyleHonorsExplicitlySkippedInlineStylesheet(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><head><style media="print">#target { color: red; }</style></head><body><div id="target">content</div></body></html>`))
	if err != nil { t.Fatalf("parseDocument: %v", err) }
	styleNode := findFirst(doc.root, func(node *xhtml.Node) bool {
		return node.Type == xhtml.ElementNode && node.Data == "style"
	})
	if styleNode == nil { t.Fatal("style element not found") }
	doc.parsedStyleSheets = map[*xhtml.Node][]cssRule{styleNode: nil}
	computed, err := doc.ComputedStyle("#target")
	if err != nil { t.Fatalf("ComputedStyle: %v", err) }
	if color, _ := computed.Get("color"); color != "black" {
		t.Fatalf("color = %q, want initial black because print stylesheet is inactive", color)
	}
}


func TestBrowserEventLoopRuntimeNotifierWakesNavigationOwner(t *testing.T) {
	var loop browserEventLoop
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	notified := make(chan struct{})
	go func() {
		loop.notifyRuntimeJobs()
		close(notified)
	}()
	<-notified

	if err := loop.waitForRuntimeJobs(ctx); err != nil {
		t.Fatalf("wait for runtime notification: %v", err)
	}
}

func TestBrowserEventLoopRuntimeNotifierCoalescesSignals(t *testing.T) {
	var loop browserEventLoop
	loop.notifyRuntimeJobs()
	loop.notifyRuntimeJobs()

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if err := loop.waitForRuntimeJobs(ctx); err != nil {
		t.Fatalf("consume coalesced runtime notification: %v", err)
	}
}


func TestBrowserEventLoopDrainsAtomicsWaitAsyncAfterWake(t *testing.T) {
	runtime := headlessjs.New()
	var loop browserEventLoop
	if err := installBrowserEventLoopBindings(runtime, &loop); err != nil {
		t.Fatalf("install browser event-loop bindings: %v", err)
	}
	_, err := runtime.RunString(`
		globalThis.waitAsyncResult = "pending";
		Atomics.waitAsync(
			new Int32Array(new SharedArrayBuffer(4)), 0, 0, 5
		).value.then(function (status) {
			globalThis.waitAsyncResult = status;
		});
	`)
	if err != nil {
		t.Fatalf("start Atomics.waitAsync: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if err := loop.waitForRuntimeJobs(ctx); err != nil {
		t.Fatalf("wait for Atomics.waitAsync completion: %v", err)
	}
	if err := loop.performMicrotaskCheckpoint(ctx); err != nil {
		t.Fatalf("drain runtime microtasks: %v", err)
	}
	value := runtime.Get("waitAsyncResult")
	if got := value.Export(); got != "timed-out" {
		t.Fatalf("waitAsync result = %#v, want timed-out", got)
	}
}


func TestRuntimeJobNotifierCloseWaitsForInFlightSignal(t *testing.T) {
	entered := make(chan struct{})
	release := make(chan struct{})
	var calls atomic.Int32
	notifier := newRuntimeJobNotifier(func() {
		calls.Add(1)
		close(entered)
		<-release
	})

	signaled := make(chan struct{})
	go func() {
		notifier.signal()
		close(signaled)
	}()
	select {
	case <-entered:
	case <-time.After(time.Second):
		t.Fatal("runtime notifier callback did not start")
	}

	closeStarted := make(chan struct{})
	closed := make(chan struct{})
	go func() {
		close(closeStarted)
		notifier.close()
		close(closed)
	}()
	<-closeStarted
	select {
	case <-closed:
		t.Fatal("closing the runtime notifier completed while its callback was still in flight")
	case <-time.After(20 * time.Millisecond):
	}

	close(release)
	select {
	case <-signaled:
	case <-time.After(time.Second):
		t.Fatal("in-flight runtime notifier signal did not finish")
	}
	select {
	case <-closed:
	case <-time.After(time.Second):
		t.Fatal("closing runtime notifier did not finish after the in-flight signal")
	}

	notifier.signal()
	if got := calls.Load(); got != 1 {
		t.Fatalf("runtime notifier callback count = %d, want 1 after close", got)
	}
}

func TestBrowserEventLoopCloseUnblocksRuntimeWait(t *testing.T) {
	loop := &browserEventLoop{}
	started := make(chan struct{})
	result := make(chan error, 1)
	go func() {
		close(started)
		result <- loop.waitForRuntimeJobs(context.Background())
	}()
	<-started
	// Give the waiter time to pass the closed-state check and block on wake.
	time.Sleep(10 * time.Millisecond)

	loop.close()
	select {
	case err := <-result:
		if err == nil || !strings.Contains(err.Error(), "browser event loop is closed") {
			t.Fatalf("wait error = %v, want closed event-loop error", err)
		}
	case <-time.After(time.Second):
		t.Fatal("closing the event loop did not unblock the runtime waiter")
	}
}

func TestBrowserEventLoopCloseUnblocksMultipleRuntimeWaiters(t *testing.T) {
	loop := &browserEventLoop{}
	const waiters = 32
	started := make(chan struct{}, waiters)
	results := make(chan error, waiters)

	for range waiters {
		go func() {
			started <- struct{}{}
			results <- loop.waitForRuntimeJobs(context.Background())
		}()
	}
	for range waiters {
		<-started
	}
	// Let every goroutine enter the wake select before shutdown broadcasts.
	time.Sleep(10 * time.Millisecond)
	loop.close()

	for range waiters {
		select {
		case err := <-results:
			if err == nil || !strings.Contains(err.Error(), "browser event loop is closed") {
				t.Fatalf("wait error = %v, want closed event-loop error", err)
			}
		case <-time.After(time.Second):
			t.Fatal("closing the event loop did not release every runtime waiter")
		}
	}
}

func TestBrowserEventLoopWaitRejectsPendingWakeAfterClose(t *testing.T) {
	loop := &browserEventLoop{}
	loop.notifyRuntimeJobs()
	loop.close()
	if err := loop.waitForRuntimeJobs(context.Background()); err == nil || !strings.Contains(err.Error(), "browser event loop is closed") {
		t.Fatalf("wait error = %v, want closed event-loop error", err)
	}
}

func TestBrowserEventLoopConcurrentNotifyAndClose(t *testing.T) {
	loop := &browserEventLoop{}
	const notifiers = 64
	const notificationsPerGoroutine = 32

	var wg sync.WaitGroup
	wg.Add(notifiers)
	for range notifiers {
		go func() {
			defer wg.Done()
			for range notificationsPerGoroutine {
				loop.notifyRuntimeJobs()
			}
		}()
	}
	loop.close()
	wg.Wait()

	if err := loop.waitForRuntimeJobs(context.Background()); err == nil || !strings.Contains(err.Error(), "browser event loop is closed") {
		t.Fatalf("wait after concurrent notification/close = %v, want closed event-loop error", err)
	}
	// Repeated close must remain harmless after racing with notifier goroutines.
	loop.close()
}

func TestBrowserEventLoopRuntimeWaitHonorsContextCancellation(t *testing.T) {
	var loop browserEventLoop
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if err := loop.waitForRuntimeJobs(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("wait error = %v, want context.Canceled", err)
	}
}


func TestBrowserEventLoopQueueMicrotaskReportsExceptionWithoutPromiseRejection(t *testing.T) {
	runtime := headlessjs.New()
	loop := &browserEventLoop{}
	if err := installBrowserEventLoopBindings(runtime, loop); err != nil {
		t.Fatalf("install event-loop bindings: %v", err)
	}
	_, err := runtime.RunString(`
		globalThis.order = [];
		queueMicrotask(function () {
			order.push("throws");
			throw new Error("microtask failure");
		});
		queueMicrotask(function () { order.push("continues"); });
		Promise.resolve().then(function () { order.push("promise"); });
	`)
	if err != nil {
		t.Fatalf("schedule microtasks: %v", err)
	}
	if err := loop.performMicrotaskCheckpoint(context.Background()); err != nil {
		t.Fatalf("perform microtask checkpoint: %v", err)
	}
	value, err := runtime.RunString(`order.join(",")`)
	if err != nil {
		t.Fatalf("read microtask order: %v", err)
	}
	if got, want := value.String(), "throws,continues,promise"; got != want {
		t.Fatalf("microtask order = %q, want %q", got, want)
	}
	if len(loop.reportedErrors) != 1 {
		t.Fatalf("reported microtask exceptions = %d, want 1", len(loop.reportedErrors))
	}
	if !strings.Contains(loop.reportedErrors[0].Error(), "microtask failure") {
		t.Fatalf("reported exception = %v, want original callback error", loop.reportedErrors[0])
	}
}


func TestBrowserEventLoopStopsRejectionFlushWhenClosedDuringDispatch(t *testing.T) {
	runtime := headlessjs.New()
	loop := &browserEventLoop{}
	runtime.SetPromiseRejectionTracker(loop.trackPromiseRejection)
	if _, err := runtime.RunString(`
		Promise.reject("first");
		Promise.reject("second");
	`); err != nil {
		t.Fatalf("create rejected promises: %v", err)
	}
	dispatches := 0
	loop.dispatchPromiseRejection = func(string, browserPromiseRejection) bool {
		dispatches++
		loop.close()
		return false
	}
	if err := loop.performMicrotaskCheckpoint(context.Background()); err != nil {
		t.Fatalf("perform checkpoint: %v", err)
	}
	if dispatches != 1 {
		t.Fatalf("rejection dispatches after close = %d, want exactly 1", dispatches)
	}
	if loop.pendingPromiseRejections != nil ||
		loop.pendingPromiseRejectionOrder != nil ||
		loop.pendingHandledPromiseRejections != nil ||
		loop.reportedPromiseRejections != nil ||
		loop.unhandledPromiseRejections != nil ||
		loop.handledPromiseRejections != nil {
		t.Fatal("Promise rejection state was repopulated after event-loop close")
	}
}

func TestBrowserEventLoopIgnoresPromiseRejectionNotificationsAfterClose(t *testing.T) {
	runtime := headlessjs.New()
	loop := &browserEventLoop{}
	if err := installBrowserEventLoopBindings(runtime, loop); err != nil {
		t.Fatalf("install event-loop bindings: %v", err)
	}
	if _, err := runtime.RunString(`globalThis.closedRejection = Promise.reject("closed");`); err != nil {
		t.Fatalf("create rejected promise: %v", err)
	}
	promise, ok := runtime.Get("closedRejection").Export().(*headlessjs.Promise)
	if !ok || promise == nil {
		t.Fatal("export rejected Promise")
	}
	loop.close()

	loop.trackPromiseRejection(promise, headlessjs.PromiseRejectionReject)
	loop.trackPromiseRejection(promise, headlessjs.PromiseRejectionHandle)

	if loop.pendingPromiseRejections != nil ||
		loop.pendingPromiseRejectionOrder != nil ||
		loop.pendingHandledPromiseRejections != nil ||
		loop.reportedPromiseRejections != nil ||
		loop.handledPromiseSet != nil ||
		loop.unhandledPromiseRejections != nil ||
		loop.handledPromiseRejections != nil {
		t.Fatal("late Promise tracker notification retained state after close")
	}
	if loop.droppedPromiseRejectionEvents != 0 {
		t.Fatalf("late tracker notifications incremented dropped count to %d", loop.droppedPromiseRejectionEvents)
	}
}

func TestBrowserEventLoopTracksPromiseRejectionLifecycle(t *testing.T) {
	runtime := headlessjs.New()
	loop := &browserEventLoop{}
	if err := installBrowserEventLoopBindings(runtime, loop); err != nil {
		t.Fatalf("install event-loop bindings: %v", err)
	}

	_, err := runtime.RunString(`
		globalThis.sameTurn = Promise.reject("handled in same turn");
		sameTurn.catch(function () {});
		globalThis.later = Promise.reject("handled in a later turn");
	`)
	if err != nil {
		t.Fatalf("create rejected promises: %v", err)
	}
	if err := loop.performMicrotaskCheckpoint(context.Background()); err != nil {
		t.Fatalf("perform first checkpoint: %v", err)
	}
	if got := len(loop.unhandledPromiseRejections); got != 1 {
		t.Fatalf("unhandled rejections after first checkpoint = %d, want 1", got)
	}
	if !strings.Contains(loop.unhandledPromiseRejections[0].Reason.String(), "handled in a later turn") {
		t.Fatalf("unhandled rejection = %v, want later-turn reason", loop.unhandledPromiseRejections[0])
	}

	if _, err := runtime.RunString("later.catch(function () {})"); err != nil {
		t.Fatalf("attach late rejection handler: %v", err)
	}
	if err := loop.performMicrotaskCheckpoint(context.Background()); err != nil {
		t.Fatalf("perform second checkpoint: %v", err)
	}
	if got := len(loop.handledPromiseRejections); got != 1 {
		t.Fatalf("late-handled rejection events = %d, want 1", got)
	}
	if !strings.Contains(loop.handledPromiseRejections[0].Reason.String(), "handled in a later turn") {
		t.Fatalf("late-handled rejection = %v, want original reason", loop.handledPromiseRejections[0])
	}
}


func TestBrowserEventLoopClearsHandledPromiseFromPendingOrderBackingArray(t *testing.T) {
	runtime := headlessjs.New()
	loop := &browserEventLoop{}
	if err := installBrowserEventLoopBindings(runtime, loop); err != nil {
		t.Fatalf("install event-loop bindings: %v", err)
	}
	if _, err := runtime.RunString(`globalThis.pending = Promise.reject("handled before checkpoint");`); err != nil {
		t.Fatalf("create rejected promise: %v", err)
	}
	if got := len(loop.pendingPromiseRejectionOrder); got != 1 {
		t.Fatalf("pending rejection order length = %d, want 1", got)
	}
	// Keep a view of the backing array so the test catches stale references
	// beyond the visible slice length.
	storage := loop.pendingPromiseRejectionOrder[:cap(loop.pendingPromiseRejectionOrder)]
	if _, err := runtime.RunString(`pending.catch(function() {});`); err != nil {
		t.Fatalf("attach same-checkpoint handler: %v", err)
	}
	if got := len(loop.pendingPromiseRejectionOrder); got != 0 {
		t.Fatalf("pending rejection order length after handler = %d, want 0", got)
	}
	if storage[0] != nil {
		t.Fatal("handled Promise remains referenced by pending-order backing array")
	}
	if got := len(loop.pendingPromiseRejections); got != 0 {
		t.Fatalf("pending rejection map length after handler = %d, want 0", got)
	}
}

func TestBrowserEventLoopPreservesPromiseRejectionReasonValue(t *testing.T) {
	runtime := headlessjs.New()
	loop := &browserEventLoop{}
	if err := installBrowserEventLoopBindings(runtime, loop); err != nil {
		t.Fatalf("install event-loop bindings: %v", err)
	}
	if _, err := runtime.RunString(`
		globalThis.rejectionReason = { code: 42 };
		Promise.reject(rejectionReason);
	`); err != nil {
		t.Fatalf("create rejected promise: %v", err)
	}
	if err := loop.performMicrotaskCheckpoint(context.Background()); err != nil {
		t.Fatalf("perform microtask checkpoint: %v", err)
	}
	if len(loop.unhandledPromiseRejections) != 1 {
		t.Fatalf("unhandled rejections = %d, want 1", len(loop.unhandledPromiseRejections))
	}
	want := runtime.Get("rejectionReason")
	got := loop.unhandledPromiseRejections[0].Reason
	if !got.SameAs(want) {
		t.Fatalf("rejection reason identity was not preserved: got %s, want original object", got)
	}
}

func TestBrowserEventLoopBoundsPromiseRejectionDiagnostics(t *testing.T) {
	runtime := headlessjs.New()
	loop := &browserEventLoop{}
	if err := installBrowserEventLoopBindings(runtime, loop); err != nil {
		t.Fatalf("install event-loop bindings: %v", err)
	}
	if _, err := runtime.RunString(`
		for (let i = 0; i < 125; i++) Promise.reject(i);
	`); err != nil {
		t.Fatalf("create rejected promises: %v", err)
	}
	if err := loop.performMicrotaskCheckpoint(context.Background()); err != nil {
		t.Fatalf("perform microtask checkpoint: %v", err)
	}
	if got := len(loop.unhandledPromiseRejections); got != maxReportedMicrotaskErrors {
		t.Fatalf("retained unhandled rejections = %d, want %d", got, maxReportedMicrotaskErrors)
	}
	if got := loop.droppedPromiseRejectionEvents; got != 25 {
		t.Fatalf("dropped rejection diagnostics = %d, want 25", got)
	}
	if got := len(loop.pendingPromiseRejections); got != 0 {
		t.Fatalf("pending rejections after checkpoint = %d, want 0", got)
	}
}


func TestPageRuntimeOwnerSerializesRequests(t *testing.T) {
	owner, err := newPageRuntimeOwner(context.Background(), func(runtime *headlessjs.Runtime) error {
		return runtime.Set("counter", 0)
	})
	if err != nil {
		t.Fatalf("create Runtime owner: %v", err)
	}
	defer owner.close()

	for i := 0; i < 3; i++ {
		if _, err := owner.do(context.Background(), func(runtime *headlessjs.Runtime) (any, error) {
			_, err := runtime.RunString("counter++")
			return nil, err
		}); err != nil {
			t.Fatalf("increment counter: %v", err)
		}
	}
	value, err := owner.do(context.Background(), func(runtime *headlessjs.Runtime) (any, error) {
		return runtime.Get("counter").String(), nil
	})
	if err != nil {
		t.Fatalf("read counter: %v", err)
	}
	if got, want := value, "3"; got != want {
		t.Fatalf("counter = %#v, want %q", got, want)
	}
}

func TestPageRuntimeOwnerDrainsAsyncJobsAfterWake(t *testing.T) {
	completed := make(chan struct{})
	owner, err := newPageRuntimeOwner(context.Background(), func(runtime *headlessjs.Runtime) error {
		loop := &browserEventLoop{}
		if err := installBrowserEventLoopBindings(runtime, loop); err != nil {
			return err
		}
		return runtime.Set("hostDone", func() {
			select {
			case <-completed:
			default:
				close(completed)
			}
		})
	})
	if err != nil {
		t.Fatalf("create Runtime owner: %v", err)
	}
	defer owner.close()

	_, err = owner.do(context.Background(), func(runtime *headlessjs.Runtime) (any, error) {
		_, err := runtime.RunString(`
			Atomics.waitAsync(
				new Int32Array(new SharedArrayBuffer(4)), 0, 0, 5
			).value.then(function () { hostDone(); });
		`)
		return nil, err
	})
	if err != nil {
		t.Fatalf("schedule async Runtime completion: %v", err)
	}

	select {
	case <-completed:
	case <-time.After(time.Second):
		t.Fatal("Runtime owner did not drain async jobs after notifier wake")
	}
}

func TestPageRuntimeOwnerRejectsCancelledRequestsAndCloses(t *testing.T) {
	owner, err := newPageRuntimeOwner(context.Background(), nil)
	if err != nil {
		t.Fatalf("create Runtime owner: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	called := make(chan struct{}, 1)
	if _, err := owner.do(ctx, func(*headlessjs.Runtime) (any, error) {
		called <- struct{}{}
		return nil, nil
	}); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled request error = %v, want context.Canceled", err)
	}
	select {
	case <-called:
		t.Fatal("cancelled request callback must not execute")
	default:
	}
	owner.close()
	if _, err := owner.do(context.Background(), func(*headlessjs.Runtime) (any, error) {
		return nil, nil
	}); !errors.Is(err, errPageRuntimeOwnerClosed) {
		t.Fatalf("request after close error = %v, want owner-closed error", err)
	}
}


func TestPageRuntimeOwnerDoesNotStartQueuedRequestAfterParentCancellation(t *testing.T) {
	for attempt := 0; attempt < 64; attempt++ {
		ownerCtx, cancelOwner := context.WithCancel(context.Background())
		owner, err := newPageRuntimeOwner(ownerCtx, nil)
		if err != nil {
			cancelOwner()
			t.Fatalf("attempt %d: create Runtime owner: %v", attempt, err)
		}

		firstStarted := make(chan struct{})
		releaseFirst := make(chan struct{})
		firstDone := make(chan error, 1)
		go func() {
			_, err := owner.do(context.Background(), func(*headlessjs.Runtime) (any, error) {
				close(firstStarted)
				<-releaseFirst
				return nil, nil
			})
			firstDone <- err
		}()
		select {
		case <-firstStarted:
		case <-time.After(time.Second):
			cancelOwner()
			owner.close()
			t.Fatalf("attempt %d: first request did not start", attempt)
		}

		var secondCalled atomic.Bool
		secondAttempting := make(chan struct{})
		secondDone := make(chan error, 1)
		go func() {
			close(secondAttempting)
			_, err := owner.do(context.Background(), func(*headlessjs.Runtime) (any, error) {
				secondCalled.Store(true)
				return nil, nil
			})
			secondDone <- err
		}()
		<-secondAttempting
		// Let the second caller reach the unbuffered request handoff while
		// the owner is still occupied by the first callback.
		time.Sleep(time.Millisecond)
		cancelOwner()
		close(releaseFirst)

		select {
		case err := <-firstDone:
			if !errors.Is(err, context.Canceled) {
				t.Fatalf("attempt %d: first request error = %v, want context.Canceled", attempt, err)
			}
		case <-time.After(time.Second):
			owner.close()
			t.Fatalf("attempt %d: first request did not finish after cancellation", attempt)
		}
		select {
		case <-owner.done:
		case <-time.After(time.Second):
			owner.close()
			t.Fatalf("attempt %d: owner did not stop after parent cancellation", attempt)
		}
		select {
		case <-secondDone:
		case <-time.After(time.Second):
			t.Fatalf("attempt %d: queued request caller was not released", attempt)
		}
		if secondCalled.Load() {
			t.Fatalf("attempt %d: queued request callback ran after parent cancellation", attempt)
		}
		owner.close()
	}
}

func TestPageRuntimeOwnerInterruptsActiveScriptOnCancellation(t *testing.T) {
	owner, err := newPageRuntimeOwner(context.Background(), nil)
	if err != nil {
		t.Fatalf("create Runtime owner: %v", err)
	}
	defer owner.close()

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	_, err = owner.do(ctx, func(runtime *headlessjs.Runtime) (any, error) {
		_, err := runtime.RunString("while (true) {}")
		return nil, err
	})
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("infinite script error = %v, want context deadline exceeded", err)
	}

	value, err := owner.do(context.Background(), func(runtime *headlessjs.Runtime) (any, error) {
		result, err := runtime.RunString("6 * 7")
		if err != nil {
			return nil, err
		}
		return result.String(), nil
	})
	if err != nil {
		t.Fatalf("Runtime was not reusable after interruption: %v", err)
	}
	if got, want := value, "42"; got != want {
		t.Fatalf("post-interruption evaluation = %#v, want %q", got, want)
	}
}


func TestPageRuntimeOwnerRejectsStaleGeneration(t *testing.T) {
	if _, err := newPageRuntimeOwnerForGeneration(context.Background(), 0, nil); err == nil {
		t.Fatal("generation zero must be rejected")
	}
	owner, err := newPageRuntimeOwnerForGeneration(context.Background(), 12, nil)
	if err != nil {
		t.Fatalf("create generation 12 Runtime owner: %v", err)
	}
	defer owner.close()

	called := false
	for _, generation := range []uint64{11, 13} {
		if _, err := owner.doForGeneration(context.Background(), generation, func(*headlessjs.Runtime) (any, error) {
			called = true
			return nil, nil
		}); !errors.Is(err, errPageRuntimeOwnerStaleGeneration) {
			t.Fatalf("generation %d request error = %v, want stale-generation error", generation, err)
		}
	}
	if called {
		t.Fatal("stale-generation request callback must not execute")
	}

	if _, err := owner.doForGeneration(context.Background(), 12, func(runtime *headlessjs.Runtime) (any, error) {
		value, err := runtime.RunString("40 + 2")
		if err != nil {
			return nil, err
		}
		return value.String(), nil
	}); err != nil {
		t.Fatalf("current-generation request failed: %v", err)
	}
}


func TestPageRuntimeOwnerContextCancellationInterruptsActiveScript(t *testing.T) {
	ownerCtx, cancelOwner := context.WithCancel(context.Background())
	owner, err := newPageRuntimeOwner(ownerCtx, nil)
	if err != nil {
		t.Fatalf("create Runtime owner: %v", err)
	}

	started := make(chan struct{})
	result := make(chan error, 1)
	go func() {
		_, err := owner.do(context.Background(), func(runtime *headlessjs.Runtime) (any, error) {
			close(started)
			_, err := runtime.RunString("while (true) {}")
			return nil, err
		})
		result <- err
	}()
	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("owner did not start the active script")
	}
	cancelOwner()
	select {
	case err := <-result:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("active request error = %v, want context.Canceled", err)
		}
	case <-time.After(time.Second):
		t.Fatal("owner context cancellation did not interrupt active script")
	}
	owner.close()
}

func TestPageRuntimeOwnerCloseInterruptsActiveScript(t *testing.T) {
	owner, err := newPageRuntimeOwner(context.Background(), nil)
	if err != nil {
		t.Fatalf("create Runtime owner: %v", err)
	}

	started := make(chan struct{})
	result := make(chan error, 1)
	go func() {
		_, err := owner.do(context.Background(), func(runtime *headlessjs.Runtime) (any, error) {
			close(started)
			_, err := runtime.RunString("while (true) {}")
			return nil, err
		})
		result <- err
	}()
	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("owner did not start the active script")
	}
	closed := make(chan struct{})
	go func() {
		owner.close()
		close(closed)
	}()
	select {
	case err := <-result:
		if !errors.Is(err, errPageRuntimeOwnerClosed) {
			t.Fatalf("active request error = %v, want owner-closed error", err)
		}
	case <-time.After(time.Second):
		t.Fatal("owner close did not interrupt active script")
	}
	select {
	case <-closed:
	case <-time.After(time.Second):
		t.Fatal("owner close did not wait for Runtime shutdown")
	}
}


func TestPageRuntimeOwnerWakeRunsBrowserMicrotaskCheckpoint(t *testing.T) {
	loop := &browserEventLoop{}
	wakeHandled := make(chan struct{}, 1)
	owner, err := newPageRuntimeOwnerForGeneration(context.Background(), 33, func(runtime *headlessjs.Runtime) error {
		return installBrowserEventLoopBindings(runtime, loop)
	}, func(runtime *headlessjs.Runtime) {
		if err := loop.performMicrotaskCheckpoint(context.Background()); err != nil {
			t.Errorf("perform asynchronous browser checkpoint: %v", err)
		}
		wakeHandled <- struct{}{}
	})
	if err != nil {
		t.Fatalf("create Runtime owner: %v", err)
	}
	defer owner.close()

	if _, err := owner.do(context.Background(), func(runtime *headlessjs.Runtime) (any, error) {
		_, err := runtime.RunString("queueMicrotask(() => { globalThis.asyncCheckpointRan = true }); Promise.reject({ reason: 'unhandled' })")
		return nil, err
	}); err != nil {
		t.Fatalf("schedule asynchronous jobs: %v", err)
	}
	owner.notify()
	select {
	case <-wakeHandled:
	case <-time.After(time.Second):
		t.Fatal("owner did not perform the asynchronous browser checkpoint")
	}

	value, err := owner.do(context.Background(), func(runtime *headlessjs.Runtime) (any, error) {
		result, err := runtime.RunString("asyncCheckpointRan")
		if err != nil {
			return nil, err
		}
		return result.Export(), nil
	})
	if err != nil {
		t.Fatalf("inspect asynchronous job result: %v", err)
	}
	if value != true {
		t.Fatalf("asyncCheckpointRan = %#v, want true", value)
	}
	if len(loop.unhandledPromiseRejections) != 1 {
		t.Fatalf("unhandled Promise records = %d, want 1", len(loop.unhandledPromiseRejections))
	}
	if loop.unhandledPromiseRejections[0].Reason == nil || loop.unhandledPromiseRejections[0].Reason.String() != "[object Object]" {
		t.Fatalf("unhandled Promise reason = %v, want original object value", loop.unhandledPromiseRejections[0].Reason)
	}
}


func TestPageRuntimeOwnerCloseInterruptsWakeCheckpoint(t *testing.T) {
	started := make(chan struct{})
	owner, err := newPageRuntimeOwnerForGeneration(context.Background(), 34, nil, func(runtime *headlessjs.Runtime) {
		close(started)
		_, _ = runtime.RunString("while (true) {}")
	})
	if err != nil {
		t.Fatalf("create Runtime owner: %v", err)
	}
	owner.notify()
	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("owner did not start its wake checkpoint")
	}
	closed := make(chan struct{})
	go func() {
		owner.close()
		close(closed)
	}()
	select {
	case <-closed:
	case <-time.After(time.Second):
		t.Fatal("owner close did not interrupt an active async checkpoint")
	}
}


// Host completion delivery is generation-bound, non-blocking, and serialized
// with all other Runtime access on the owner goroutine.
func TestPageRuntimeOwnerHostCompletionLifecycle(t *testing.T) {
	owner, err := newPageRuntimeOwnerForGeneration(context.Background(), 51, nil)
	if err != nil {
		t.Fatalf("create Runtime owner: %v", err)
	}
	defer owner.close()

	applied := make(chan string, 2)
	completion := pageRuntimeHostCompletion{
		generation: 51,
		id:         1,
		kind:       "test-result",
		data:       "ready",
		apply: func(runtime *headlessjs.Runtime, data any, completionErr error) {
			if completionErr != nil {
				t.Errorf("completion error = %v", completionErr)
			}
			if _, err := runtime.RunString("globalThis.hostCompletionApplied = true"); err != nil {
				t.Errorf("apply host completion: %v", err)
			}
			applied <- data.(string)
		},
	}
	if err := owner.enqueueHostCompletion(completion); err != nil {
		t.Fatalf("enqueue host completion: %v", err)
	}
	// Re-delivery with the same stable ID must not apply twice.
	if err := owner.enqueueHostCompletion(completion); err != nil {
		t.Fatalf("enqueue duplicate host completion: %v", err)
	}
	select {
	case got := <-applied:
		if got != "ready" {
			t.Fatalf("completion data = %q, want ready", got)
		}
	case <-time.After(time.Second):
		t.Fatal("owner did not apply host completion")
	}
	select {
	case got := <-applied:
		t.Fatalf("duplicate completion was applied: %q", got)
	case <-time.After(20 * time.Millisecond):
	}

	if err := owner.enqueueHostCompletion(pageRuntimeHostCompletion{
		generation: 50, id: 2, kind: "stale", apply: func(*headlessjs.Runtime, any, error) {},
	}); !errors.Is(err, errPageRuntimeOwnerStaleGeneration) {
		t.Fatalf("stale completion error = %v, want stale-generation error", err)
	}
	if err := owner.enqueueHostCompletion(pageRuntimeHostCompletion{
		generation: 51, id: 0, kind: "invalid", apply: func(*headlessjs.Runtime, any, error) {},
	}); !errors.Is(err, errPageRuntimeOwnerInvalidCompletion) {
		t.Fatalf("zero-ID completion error = %v, want invalid-completion error", err)
	}

	owner.close()
	if err := owner.enqueueHostCompletion(completion); !errors.Is(err, errPageRuntimeOwnerClosed) {
		t.Fatalf("completion after close error = %v, want owner-closed error", err)
	}
}

func TestPageRuntimeOwnerHostCompletionQueueDoesNotBlockAndBoundsCapacity(t *testing.T) {
	owner, err := newPageRuntimeOwnerForGeneration(context.Background(), 52, nil)
	if err != nil {
		t.Fatalf("create Runtime owner: %v", err)
	}
	defer owner.close()

	entered := make(chan struct{})
	release := make(chan struct{})
	requestDone := make(chan error, 1)
	go func() {
		_, err := owner.do(context.Background(), func(*headlessjs.Runtime) (any, error) {
			close(entered)
			<-release
			return nil, nil
		})
		requestDone <- err
	}()
	select {
	case <-entered:
	case <-time.After(time.Second):
		t.Fatal("owner did not enter blocking test request")
	}

	for i := uint64(1); i <= 64; i++ {
		if err := owner.enqueueHostCompletion(pageRuntimeHostCompletion{
			generation: 52, id: i, kind: "queued", apply: func(*headlessjs.Runtime, any, error) {},
		}); err != nil {
			t.Fatalf("enqueue completion %d: %v", i, err)
		}
	}
	if err := owner.enqueueHostCompletion(pageRuntimeHostCompletion{
		generation: 52, id: 65, kind: "overflow", apply: func(*headlessjs.Runtime, any, error) {},
	}); !errors.Is(err, errPageRuntimeOwnerCompletionQueueFull) {
		t.Fatalf("overflow enqueue error = %v, want queue-full error", err)
	}
	close(release)
	select {
	case err := <-requestDone:
		if err != nil {
			t.Fatalf("blocking request: %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("owner did not resume after releasing request")
	}
}


func TestPageRuntimeOwnerContextCancellationInterruptsInitialization(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	started := make(chan struct{})
	var cleaned atomic.Bool
	initDone := make(chan error, 1)
	go func() {
		_, err := newPageRuntimeOwnerForGeneration(ctx, 1051, func(runtime *headlessjs.Runtime) error {
			close(started)
			_, runErr := runtime.RunString("while (true) {}")
			return runErr
		}, nil, func(*headlessjs.Runtime) {
			cleaned.Store(true)
		})
		initDone <- err
	}()
	select {
	case <-started:
	case <-time.After(time.Second):
		cancel()
		t.Fatal("Runtime initialization did not start")
	}
	cancel()
	select {
	case err := <-initDone:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("owner initialization error = %v, want context.Canceled", err)
		}
	case <-time.After(time.Second):
		t.Fatal("context cancellation did not interrupt Runtime initialization")
	}
	if !cleaned.Load() {
		t.Fatal("Runtime cleanup handler did not run after initialization cancellation")
	}
}

func TestPageRuntimeOwnerContextCancellationInterruptsHostCompletion(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	started := make(chan struct{})
	var completionStarted atomic.Bool
	var wakeAfterCompletion atomic.Int32
	var cleaned atomic.Bool
	owner, err := newPageRuntimeOwnerForGeneration(ctx, 1050, nil, func(*headlessjs.Runtime) {
		if completionStarted.Load() {
			wakeAfterCompletion.Add(1)
		}
	}, func(*headlessjs.Runtime) {
		cleaned.Store(true)
	})
	if err != nil {
		t.Fatalf("create Runtime owner: %v", err)
	}
	if err := owner.enqueueHostCompletion(pageRuntimeHostCompletion{
		generation: 1050,
		id:         1,
		kind:       "context-canceled-script",
		apply: func(runtime *headlessjs.Runtime, _ any, _ error) {
			completionStarted.Store(true)
			close(started)
			_, _ = runtime.RunString("while (true) {}")
		},
	}); err != nil {
		owner.close()
		t.Fatalf("enqueue blocking completion: %v", err)
	}
	select {
	case <-started:
	case <-time.After(time.Second):
		owner.close()
		t.Fatal("owner did not start host completion")
	}

	cancel()
	select {
	case <-owner.done:
	case <-time.After(time.Second):
		owner.close()
		t.Fatal("context cancellation did not interrupt active host completion")
	}
	if !cleaned.Load() {
		t.Fatal("Runtime cleanup handler did not run after context cancellation")
	}
	if got := wakeAfterCompletion.Load(); got != 0 {
		t.Fatalf("wake handler calls after canceled completion = %d, want 0", got)
	}
	if err := owner.enqueueHostCompletion(pageRuntimeHostCompletion{
		generation: 1050,
		id:         2,
		kind:       "after-context-cancel",
		apply:      func(*headlessjs.Runtime, any, error) {},
	}); !errors.Is(err, errPageRuntimeOwnerClosed) {
		t.Fatalf("enqueue after context cancellation = %v, want owner-closed", err)
	}
}

func TestPageRuntimeOwnerCloseInterruptsHostCompletion(t *testing.T) {
	started := make(chan struct{})
	owner, err := newPageRuntimeOwnerForGeneration(context.Background(), 53, nil)
	if err != nil {
		t.Fatalf("create Runtime owner: %v", err)
	}
	if err := owner.enqueueHostCompletion(pageRuntimeHostCompletion{
		generation: 53,
		id:         1,
		kind:       "blocking-script",
		apply: func(runtime *headlessjs.Runtime, _ any, _ error) {
			close(started)
			_, _ = runtime.RunString("while (true) {}")
		},
	}); err != nil {
		t.Fatalf("enqueue blocking completion: %v", err)
	}
	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("owner did not start host completion")
	}
	closed := make(chan struct{})
	go func() {
		owner.close()
		close(closed)
	}()
	select {
	case <-closed:
	case <-time.After(time.Second):
		t.Fatal("owner close did not interrupt active host completion")
	}
}


func TestPageRuntimeOwnerHostCompletionConcurrentDuplicateDelivery(t *testing.T) {
	owner, err := newPageRuntimeOwnerForGeneration(context.Background(), 54, nil)
	if err != nil {
		t.Fatalf("create Runtime owner: %v", err)
	}
	defer owner.close()

	entered := make(chan struct{})
	release := make(chan struct{})
	requestDone := make(chan error, 1)
	go func() {
		_, err := owner.do(context.Background(), func(*headlessjs.Runtime) (any, error) {
			close(entered)
			<-release
			return nil, nil
		})
		requestDone <- err
	}()
	select {
	case <-entered:
	case <-time.After(time.Second):
		t.Fatal("owner did not enter blocking request")
	}

	var applied atomic.Int32
	completion := pageRuntimeHostCompletion{
		generation: 54,
		id:         99,
		kind:       "concurrent-duplicate",
		apply: func(*headlessjs.Runtime, any, error) {
			applied.Add(1)
		},
	}
	const producers = 32
	var producersDone sync.WaitGroup
	producerErrors := make(chan error, producers)
	for i := 0; i < producers; i++ {
		producersDone.Add(1)
		go func() {
			defer producersDone.Done()
			if err := owner.enqueueHostCompletion(completion); err != nil {
				producerErrors <- err
			}
		}()
	}
	producersDone.Wait()
	close(producerErrors)
	for err := range producerErrors {
		t.Errorf("concurrent duplicate enqueue failed: %v", err)
	}
	close(release)
	select {
	case err := <-requestDone:
		if err != nil {
			t.Fatalf("blocking owner request: %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("owner did not resume after releasing request")
	}

	deadline := time.After(time.Second)
	for applied.Load() == 0 {
		select {
		case <-deadline:
			t.Fatal("owner did not apply concurrent completion")
		case <-time.After(time.Millisecond):
		}
	}
	// Wait until every duplicate has left the queue. Any completion already
	// dequeued is applied before the owner can select another request.
	for len(owner.completions) != 0 {
		select {
		case <-deadline:
			t.Fatal("owner did not drain duplicate completion queue")
		case <-time.After(time.Millisecond):
		}
	}
	// A request round trip is an owner-thread barrier after the last completion.
	if _, err := owner.do(context.Background(), func(*headlessjs.Runtime) (any, error) {
		return nil, nil
	}); err != nil {
		t.Fatalf("owner barrier request: %v", err)
	}
	if got := applied.Load(); got != 1 {
		t.Fatalf("completion apply count = %d, want exactly 1", got)
	}
}


func TestBrowserEventLoopIgnoresDuplicatePromiseRejectionNotifications(t *testing.T) {
	runtime := headlessjs.New()
	loop := &browserEventLoop{}
	if err := installBrowserEventLoopBindings(runtime, loop); err != nil {
		t.Fatalf("install event-loop bindings: %v", err)
	}
	if _, err := runtime.RunString(`globalThis.duplicateRejection = Promise.reject("duplicate");`); err != nil {
		t.Fatalf("create rejected promise: %v", err)
	}
	promise, ok := runtime.Get("duplicateRejection").Export().(*headlessjs.Promise)
	if !ok || promise == nil {
		t.Fatal("export rejected Promise")
	}

	// Replaying the reject transition while pending must not duplicate it.
	loop.trackPromiseRejection(promise, headlessjs.PromiseRejectionReject)
	loop.trackPromiseRejection(promise, headlessjs.PromiseRejectionReject)
	if got := len(loop.pendingPromiseRejections); got != 1 {
		t.Fatalf("pending rejection count = %d, want 1", got)
	}
	if got := loop.droppedPromiseRejectionEvents; got != 0 {
		t.Fatalf("dropped rejection count = %d, want 0", got)
	}

	if err := loop.performMicrotaskCheckpoint(context.Background()); err != nil {
		t.Fatalf("perform checkpoint: %v", err)
	}
	if got := len(loop.unhandledPromiseRejections); got != 1 {
		t.Fatalf("unhandled rejection count = %d, want 1", got)
	}

	// Replaying the same transition after reporting must remain idempotent.
	loop.trackPromiseRejection(promise, headlessjs.PromiseRejectionReject)
	if got := len(loop.pendingPromiseRejections); got != 0 {
		t.Fatalf("pending rejection count after duplicate = %d, want 0", got)
	}
	if got := len(loop.unhandledPromiseRejections); got != 1 {
		t.Fatalf("unhandled rejection count after duplicate = %d, want 1", got)
	}
	// Once the rejection has been handled, a delayed duplicate reject
	// notification must not resurrect it as unhandled.
	loop.trackPromiseRejection(promise, headlessjs.PromiseRejectionHandle)
	loop.trackPromiseRejection(promise, headlessjs.PromiseRejectionReject)
	if got := len(loop.pendingPromiseRejections); got != 0 {
		t.Fatalf("pending rejection count after late duplicate = %d, want 0", got)
	}
	if got := len(loop.handledPromiseRejections); got != 1 {
		t.Fatalf("handled rejection count = %d, want 1", got)
	}
}


func TestBrowserEventLoopDispatchesPromiseRejectionEvents(t *testing.T) {
	runtime := headlessjs.New()
	loop := &browserEventLoop{}
	bridge := newJSDOMBridge(runtime, newDocument(), NewStorage(), NewStorage())
	bridge.eventLoop = loop
	if err := bridge.install(); err != nil {
		t.Fatalf("install DOM bridge: %v", err)
	}
	if err := installBrowserEventLoopBindings(runtime, loop); err != nil {
		t.Fatalf("install event-loop bindings: %v", err)
	}
	loop.dispatchPromiseRejection = bridge.dispatchPromiseRejection

	if _, err := runtime.RunString(`
		globalThis.unhandledCount = 0;
		globalThis.handledCount = 0;
		globalThis.originalPromise = Promise.reject({ code: 17 });
		globalThis.unhandledEvent = null;
		window.addEventListener("unhandledrejection", function(event) {
			unhandledCount++;
			unhandledEvent = event;
			if (!(event instanceof Event) || !(event instanceof PromiseRejectionEvent)) throw new Error("wrong event prototype");
			if (event.type !== "unhandledrejection") throw new Error("wrong event type");
			if (event.target !== window || event.currentTarget !== window || event.eventPhase !== 2) throw new Error("wrong dispatch state");
			if (event.promise !== originalPromise) throw new Error("wrong promise");
			if (event.reason.code !== 17) throw new Error("wrong rejection reason");
			if (Object.getOwnPropertyDescriptor(event, "promise").set !== undefined ||
				Object.getOwnPropertyDescriptor(event, "reason").set !== undefined) throw new Error("payload properties are writable");
			event.promise = null;
			event.reason = null;
			if (event.promise !== originalPromise || event.reason.code !== 17) throw new Error("payload properties changed");
			event.preventDefault();
			if (!event.defaultPrevented || !event.cancelable) throw new Error("preventDefault not reflected");
		});
		window.onrejectionhandled = function(event) {
			handledCount++;
			if (!(event instanceof PromiseRejectionEvent)) throw new Error("wrong handled event prototype");
			if (event.promise !== originalPromise) throw new Error("wrong handled promise");
			if (event.reason.code !== 17) throw new Error("wrong handled reason");
		};
	`); err != nil {
		t.Fatalf("register rejection handlers: %v", err)
	}
	if err := loop.performMicrotaskCheckpoint(context.Background()); err != nil {
		t.Fatalf("dispatch unhandledrejection: %v", err)
	}
	if got := runtime.Get("unhandledCount").ToInteger(); got != 1 {
		t.Fatalf("unhandledrejection handler calls = %d, want 1", got)
	}
	if event, ok := runtime.Get("unhandledEvent").(*headlessjs.Object); !ok {
		t.Fatal("unhandledrejection event was not retained")
	} else {
		if got := event.Get("currentTarget"); !headlessjs.IsNull(got) {
			t.Fatalf("currentTarget after dispatch = %v, want null", got)
		}
		if got := event.Get("eventPhase").ToInteger(); got != 0 {
			t.Fatalf("eventPhase after dispatch = %d, want 0", got)
		}
		if got := event.Get("target"); !got.SameAs(runtime.Get("window")) {
			t.Fatal("event target was not preserved after dispatch")
		}
	}
	if _, err := runtime.RunString("originalPromise.catch(function() {})"); err != nil {
		t.Fatalf("attach late handler: %v", err)
	}
	if err := loop.performMicrotaskCheckpoint(context.Background()); err != nil {
		t.Fatalf("dispatch rejectionhandled: %v", err)
	}
	if got := runtime.Get("handledCount").ToInteger(); got != 1 {
		t.Fatalf("rejectionhandled handler calls = %d, want 1", got)
	}
	if got := len(loop.reportedErrors); got != 0 {
		t.Fatalf("reported listener errors = %d, want 0", got)
	}
}


func TestBrowserEventLoopAllowsHandlingDuringUnhandledEvent(t *testing.T) {
	runtime := headlessjs.New()
	loop := &browserEventLoop{}
	bridge := newJSDOMBridge(runtime, newDocument(), NewStorage(), NewStorage())
	bridge.eventLoop = loop
	if err := bridge.install(); err != nil {
		t.Fatalf("install DOM bridge: %v", err)
	}
	if err := installBrowserEventLoopBindings(runtime, loop); err != nil {
		t.Fatalf("install event-loop bindings: %v", err)
	}
	loop.dispatchPromiseRejection = bridge.dispatchPromiseRejection

	if _, err := runtime.RunString(`
		globalThis.handledDuringEvent = 0;
		globalThis.eventPromise = Promise.reject("handled during event");
		window.addEventListener("unhandledrejection", function(event) {
			if (event.promise !== eventPromise) throw new Error("wrong promise");
			eventPromise.catch(function() {});
		});
		window.addEventListener("rejectionhandled", function(event) {
			if (event.promise !== eventPromise) throw new Error("wrong handled promise");
			handledDuringEvent++;
		});
	`); err != nil {
		t.Fatalf("register event handlers: %v", err)
	}
	if err := loop.performMicrotaskCheckpoint(context.Background()); err != nil {
		t.Fatalf("perform checkpoint: %v", err)
	}
	if got := runtime.Get("handledDuringEvent").ToInteger(); got != 1 {
		t.Fatalf("rejectionhandled events during dispatch = %d, want 1", got)
	}
	if got := len(loop.reportedPromiseRejections); got != 0 {
		t.Fatalf("reported Promise rejections after synchronous handling = %d, want 0", got)
	}
	if got := len(loop.handledPromiseRejections); got != 1 {
		t.Fatalf("handled Promise rejections = %d, want 1", got)
	}
}


func TestBrowserEventLoopDispatchesUnhandledRejectionsInTrackerOrder(t *testing.T) {
	runtime := headlessjs.New()
	loop := &browserEventLoop{}
	bridge := newJSDOMBridge(runtime, newDocument(), NewStorage(), NewStorage())
	bridge.eventLoop = loop
	if err := bridge.install(); err != nil {
		t.Fatalf("install DOM bridge: %v", err)
	}
	if err := installBrowserEventLoopBindings(runtime, loop); err != nil {
		t.Fatalf("install event-loop bindings: %v", err)
	}
	loop.dispatchPromiseRejection = bridge.dispatchPromiseRejection

	if _, err := runtime.RunString(`
		globalThis.rejectionOrder = [];
		Promise.reject("first");
		Promise.reject("second");
		window.addEventListener("unhandledrejection", function(event) {
			rejectionOrder.push(event.reason);
		});
	`); err != nil {
		t.Fatalf("create rejected Promises: %v", err)
	}
	if err := loop.performMicrotaskCheckpoint(context.Background()); err != nil {
		t.Fatalf("perform checkpoint: %v", err)
	}
	order := runtime.Get("rejectionOrder").Export().([]interface{})
	if len(order) != 2 || order[0] != "first" || order[1] != "second" {
		t.Fatalf("unhandled rejection order = %#v, want [first second]", order)
	}
}

func TestBrowserEventLoopDefersRejectionHandledUntilCheckpointFlush(t *testing.T) {
	runtime := headlessjs.New()
	loop := &browserEventLoop{}
	bridge := newJSDOMBridge(runtime, newDocument(), NewStorage(), NewStorage())
	bridge.eventLoop = loop
	if err := bridge.install(); err != nil {
		t.Fatalf("install DOM bridge: %v", err)
	}
	if err := installBrowserEventLoopBindings(runtime, loop); err != nil {
		t.Fatalf("install event-loop bindings: %v", err)
	}
	loop.dispatchPromiseRejection = bridge.dispatchPromiseRejection

	if _, err := runtime.RunString(`
		globalThis.handledEvents = 0;
		globalThis.deferredPromise = Promise.reject("deferred");
	`); err != nil {
		t.Fatalf("create rejected Promise: %v", err)
	}
	if err := loop.performMicrotaskCheckpoint(context.Background()); err != nil {
		t.Fatalf("initial checkpoint: %v", err)
	}
	if _, err := runtime.RunString(`
		window.addEventListener("rejectionhandled", function() { handledEvents++; });
		deferredPromise.catch(function() {});
	`); err != nil {
		t.Fatalf("attach Promise handler: %v", err)
	}
	if got := runtime.Get("handledEvents").ToInteger(); got != 0 {
		t.Fatalf("rejectionhandled fired before checkpoint, got %d events", got)
	}
	if err := loop.performMicrotaskCheckpoint(context.Background()); err != nil {
		t.Fatalf("handled checkpoint: %v", err)
	}
	if got := runtime.Get("handledEvents").ToInteger(); got != 1 {
		t.Fatalf("rejectionhandled events after checkpoint = %d, want 1", got)
	}
}


func TestBrowserEventLoopPreservesRejectionsQueuedDuringDispatch(t *testing.T) {
	runtime := headlessjs.New()
	loop := &browserEventLoop{}
	bridge := newJSDOMBridge(runtime, newDocument(), NewStorage(), NewStorage())
	bridge.eventLoop = loop
	if err := bridge.install(); err != nil {
		t.Fatalf("install DOM bridge: %v", err)
	}
	if err := installBrowserEventLoopBindings(runtime, loop); err != nil {
		t.Fatalf("install event-loop bindings: %v", err)
	}
	loop.dispatchPromiseRejection = bridge.dispatchPromiseRejection

	if _, err := runtime.RunString(`
		globalThis.dispatchReasons = [];
		Promise.reject("first");
		window.addEventListener("unhandledrejection", function(event) {
			dispatchReasons.push(event.reason);
			if (event.reason === "first") Promise.reject("second");
		});
	`); err != nil {
		t.Fatalf("create first rejected Promise: %v", err)
	}
	if err := loop.performMicrotaskCheckpoint(context.Background()); err != nil {
		t.Fatalf("first checkpoint: %v", err)
	}
	first := runtime.Get("dispatchReasons").Export().([]interface{})
	if len(first) != 1 || first[0] != "first" {
		t.Fatalf("first checkpoint events = %#v, want [first]", first)
	}
	if err := loop.performMicrotaskCheckpoint(context.Background()); err != nil {
		t.Fatalf("second checkpoint: %v", err)
	}
	all := runtime.Get("dispatchReasons").Export().([]interface{})
	if len(all) != 2 || all[0] != "first" || all[1] != "second" {
		t.Fatalf("events after second checkpoint = %#v, want [first second]", all)
	}
}


func TestWindowRejectionEventTargetListenerSemantics(t *testing.T) {
	runtime := headlessjs.New()
	loop := &browserEventLoop{}
	bridge := newJSDOMBridge(runtime, newDocument(), NewStorage(), NewStorage())
	bridge.eventLoop = loop
	if err := bridge.install(); err != nil {
		t.Fatalf("install DOM bridge: %v", err)
	}
	if err := installBrowserEventLoopBindings(runtime, loop); err != nil {
		t.Fatalf("install event-loop bindings: %v", err)
	}
	loop.dispatchPromiseRejection = bridge.dispatchPromiseRejection

	if _, err := runtime.RunString(`
		globalThis.listenerCalls = 0;
		globalThis.listenerThis = false;
		function duplicateListener(event) {
			throw new Error("removed duplicate listener should not run");
		}
		window.addEventListener("unhandledrejection", duplicateListener);
		window.addEventListener("unhandledrejection", duplicateListener);
		window.removeEventListener("unhandledrejection", duplicateListener);
		globalThis.objectListener = {
			handleEvent: function(event) {
				listenerCalls++;
				listenerThis = this === objectListener;
				if (event.target !== window || event.currentTarget !== window) {
					throw new Error("wrong event target");
				}
			}
		};
		window.addEventListener("unhandledrejection", objectListener);
		Promise.reject("listener object");
	`); err != nil {
		t.Fatalf("register event listeners: %v", err)
	}
	if err := loop.performMicrotaskCheckpoint(context.Background()); err != nil {
		t.Fatalf("perform checkpoint: %v", err)
	}
	if got := runtime.Get("listenerCalls").ToInteger(); got != 1 {
		t.Fatalf("object listener calls = %d, want 1", got)
	}
	if got := runtime.Get("listenerThis").ToBoolean(); !got {
		t.Fatal("object listener this value was not the listener object")
	}
	if got := len(loop.reportedErrors); got != 0 {
		t.Fatalf("reported listener errors = %d, want 0", got)
	}
}


func TestWindowRejectionEventSkipsListenerRemovedDuringDispatch(t *testing.T) {
	runtime := headlessjs.New()
	loop := &browserEventLoop{}
	bridge := newJSDOMBridge(runtime, newDocument(), NewStorage(), NewStorage())
	bridge.eventLoop = loop
	if err := bridge.install(); err != nil {
		t.Fatalf("install DOM bridge: %v", err)
	}
	if err := installBrowserEventLoopBindings(runtime, loop); err != nil {
		t.Fatalf("install event-loop bindings: %v", err)
	}
	loop.dispatchPromiseRejection = bridge.dispatchPromiseRejection

	if _, err := runtime.RunString(`
		globalThis.firstListenerCalls = 0;
		globalThis.removedListenerCalls = 0;
		function removedListener() { removedListenerCalls++; }
		window.addEventListener("unhandledrejection", function() {
			firstListenerCalls++;
			window.removeEventListener("unhandledrejection", removedListener);
		});
		window.addEventListener("unhandledrejection", removedListener);
		Promise.reject("remove during dispatch");
	`); err != nil {
		t.Fatalf("register listeners: %v", err)
	}
	if err := loop.performMicrotaskCheckpoint(context.Background()); err != nil {
		t.Fatalf("perform checkpoint: %v", err)
	}
	if got := runtime.Get("firstListenerCalls").ToInteger(); got != 1 {
		t.Fatalf("first listener calls = %d, want 1", got)
	}
	if got := runtime.Get("removedListenerCalls").ToInteger(); got != 0 {
		t.Fatalf("removed listener calls = %d, want 0", got)
	}
}


func TestSharedEventTargetRegistrationAndDispatch(t *testing.T) {
	runtime := headlessjs.New()
	bridge := newJSDOMBridge(runtime, newDocument(), NewStorage(), NewStorage())
	if err := bridge.install(); err != nil {
		t.Fatalf("install DOM bridge: %v", err)
	}
	if _, err := runtime.RunString(`
		globalThis.eventTargets = [];
		const element = document.createElement("div");
		function onPing(event) {
			eventTargets.push(this === event.currentTarget);
		}
		document.addEventListener("ping", onPing);
		element.addEventListener("ping", onPing);
		window.addEventListener("ping", onPing);
		const makeEvent = () => ({
			type: "ping",
			defaultPrevented: false,
			preventDefault() { this.defaultPrevented = true; }
		});
		globalThis.documentDispatchResult = document.dispatchEvent(makeEvent());
		globalThis.elementDispatchResult = element.dispatchEvent(makeEvent());
		globalThis.windowDispatchResult = window.dispatchEvent(makeEvent());
		globalThis.eventElement = element;
	`); err != nil {
		t.Fatalf("register and dispatch events: %v", err)
	}
	if got := runtime.Get("eventTargets").Export().([]interface{}); len(got) != 3 || got[0] != true || got[1] != true || got[2] != true {
		t.Fatalf("event listener target bindings = %#v, want three true values", got)
	}
	for _, name := range []string{"documentDispatchResult", "elementDispatchResult", "windowDispatchResult"} {
		if got := runtime.Get(name).ToBoolean(); !got {
			t.Fatalf("%s = false, want true", name)
		}
	}
	if _, err := runtime.RunString(`
		eventElement.addEventListener("cancel", function(event) { event.preventDefault(); });
		globalThis.cancelDispatchResult = eventElement.dispatchEvent({
			type: "cancel",
			defaultPrevented: false,
			preventDefault() { this.defaultPrevented = true; }
		});
	`); err != nil {
		t.Fatalf("dispatch cancelable event: %v", err)
	}
	if got := runtime.Get("cancelDispatchResult").ToBoolean(); got {
		t.Fatal("dispatchEvent returned true after preventDefault")
	}
}


func TestSharedEventTargetContinuesAfterListenerException(t *testing.T) {
	runtime := headlessjs.New()
	loop := &browserEventLoop{}
	bridge := newJSDOMBridge(runtime, newDocument(), NewStorage(), NewStorage())
	bridge.eventLoop = loop
	if err := bridge.install(); err != nil {
		t.Fatalf("install DOM bridge: %v", err)
	}
	if _, err := runtime.RunString(`
		globalThis.eventListenerOrder = [];
		document.addEventListener("isolated", function() {
			eventListenerOrder.push("throws");
			throw new Error("listener failure");
		});
		document.addEventListener("isolated", function() {
			eventListenerOrder.push("continues");
		});
		document.dispatchEvent({ type: "isolated", defaultPrevented: false });
	`); err != nil {
		t.Fatalf("dispatch event with throwing listener: %v", err)
	}
	order := runtime.Get("eventListenerOrder").Export().([]interface{})
	if len(order) != 2 || order[0] != "throws" || order[1] != "continues" {
		t.Fatalf("listener order = %#v, want [throws continues]", order)
	}
	if len(loop.reportedErrors) != 1 {
		t.Fatalf("reported listener errors = %d, want 1", len(loop.reportedErrors))
	}
	if !strings.Contains(loop.reportedErrors[0].Error(), "listener failure") {
		t.Fatalf("reported listener error = %v", loop.reportedErrors[0])
	}
}


func TestSharedEventTargetPropertyHandler(t *testing.T) {
	runtime := headlessjs.New()
	bridge := newJSDOMBridge(runtime, newDocument(), NewStorage(), NewStorage())
	if err := bridge.install(); err != nil {
		t.Fatalf("install DOM bridge: %v", err)
	}
	if _, err := runtime.RunString(`
		globalThis.propertyHandlerTargets = [];
		const element = document.createElement("span");
		document.onready = function(event) {
			propertyHandlerTargets.push(this === document && event.currentTarget === document);
		};
		element.onready = function(event) {
			propertyHandlerTargets.push(this === element && event.currentTarget === element);
		};
		document.dispatchEvent({ type: "ready" });
		element.dispatchEvent({ type: "ready" });
	`); err != nil {
		t.Fatalf("dispatch property handler events: %v", err)
	}
	got := runtime.Get("propertyHandlerTargets").Export().([]interface{})
	if len(got) != 2 || got[0] != true || got[1] != true {
		t.Fatalf("property handler targets = %#v, want [true true]", got)
	}
}


func TestEventTargetOnceAndCaptureListenerIdentity(t *testing.T) {
	runtime := headlessjs.New()
	bridge := newJSDOMBridge(runtime, newDocument(), NewStorage(), NewStorage())
	if err := bridge.install(); err != nil {
		t.Fatalf("install DOM bridge: %v", err)
	}
	if _, err := runtime.RunString(`
		globalThis.optionListenerCalls = 0;
		globalThis.captureListenerCalls = 0;
		function onceListener() { optionListenerCalls++; }
		function captureListener() { captureListenerCalls++; }
		document.addEventListener("once-event", onceListener, { once: true });
		document.dispatchEvent({ type: "once-event" });
		document.dispatchEvent({ type: "once-event" });

		document.addEventListener("capture-identity", captureListener, true);
		document.addEventListener("capture-identity", captureListener, false);
		document.removeEventListener("capture-identity", captureListener, true);
		document.dispatchEvent({ type: "capture-identity" });
	`); err != nil {
		t.Fatalf("register and dispatch option listeners: %v", err)
	}
	if got := runtime.Get("optionListenerCalls").ToInteger(); got != 1 {
		t.Fatalf("once listener calls = %d, want 1", got)
	}
	if got := runtime.Get("captureListenerCalls").ToInteger(); got != 1 {
		t.Fatalf("capture-aware listener calls = %d, want 1", got)
	}
}


func TestEventTargetPassiveListenerCannotCancelEvent(t *testing.T) {
	runtime := headlessjs.New()
	bridge := newJSDOMBridge(runtime, newDocument(), NewStorage(), NewStorage())
	if err := bridge.install(); err != nil {
		t.Fatalf("install DOM bridge: %v", err)
	}
	if _, err := runtime.RunString(`
		globalThis.passiveCalls = 0;
		document.addEventListener("passive-event", function(event) {
			passiveCalls++;
			event.preventDefault();
		}, { passive: true });
		const passiveEvent = {
			type: "passive-event",
			cancelable: true,
			defaultPrevented: false,
			preventDefault() { this.defaultPrevented = true; }
		};
		globalThis.passiveDispatchResult = document.dispatchEvent(passiveEvent);
		globalThis.passiveDefaultPrevented = passiveEvent.defaultPrevented;

		const fixedEvent = {
			type: "non-cancelable",
			cancelable: false,
			defaultPrevented: false,
			preventDefault() { this.defaultPrevented = true; }
		};
		document.addEventListener("non-cancelable", function(event) { event.preventDefault(); });
		globalThis.nonCancelableDispatchResult = document.dispatchEvent(fixedEvent);
		globalThis.nonCancelableDefaultPrevented = fixedEvent.defaultPrevented;
	`); err != nil {
		t.Fatalf("dispatch passive and non-cancelable events: %v", err)
	}
	if got := runtime.Get("passiveCalls").ToInteger(); got != 1 {
		t.Fatalf("passive listener calls = %d, want 1", got)
	}
	if got := runtime.Get("passiveDispatchResult").ToBoolean(); !got {
		t.Fatal("passive dispatch returned false")
	}
	if got := runtime.Get("passiveDefaultPrevented").ToBoolean(); got {
		t.Fatal("passive listener canceled the event")
	}
	if got := runtime.Get("nonCancelableDispatchResult").ToBoolean(); !got {
		t.Fatal("non-cancelable dispatch returned false")
	}
	if got := runtime.Get("nonCancelableDefaultPrevented").ToBoolean(); got {
		t.Fatal("non-cancelable event was canceled")
	}
}


func TestEventTargetAbortSignalRemovesListenersAndDetachesHooks(t *testing.T) {
	runtime := headlessjs.New()
	bridge := newJSDOMBridge(runtime, newDocument(), NewStorage(), NewStorage())
	if err := bridge.install(); err != nil {
		t.Fatalf("install DOM bridge: %v", err)
	}
	if _, err := runtime.RunString(`
		function makeAbortSignal(initiallyAborted) {
			return {
				aborted: !!initiallyAborted,
				listeners: [],
				addEventListener(type, callback) {
					if (type === "abort") this.listeners.push(callback);
				},
				removeEventListener(type, callback) {
					if (type !== "abort") return;
					this.listeners = this.listeners.filter(item => item !== callback);
				},
				abort() {
					if (this.aborted) return;
					this.aborted = true;
					const callbacks = this.listeners.slice();
					for (const callback of callbacks) callback.call(this, { type: "abort" });
				}
			};
		}
		globalThis.abortSignalCalls = 0;
		const abortSignal = makeAbortSignal(false);
		function abortSignalListener() { abortSignalCalls++; }
		document.addEventListener("abortable", abortSignalListener, { signal: abortSignal });
		globalThis.abortHookCountBefore = abortSignal.listeners.length;
		abortSignal.abort();
		globalThis.abortHookCountAfter = abortSignal.listeners.length;
		document.dispatchEvent({ type: "abortable" });

		const manualSignal = makeAbortSignal(false);
		function manualSignalListener() { abortSignalCalls += 10; }
		document.addEventListener("manual-remove", manualSignalListener, { signal: manualSignal });
		document.removeEventListener("manual-remove", manualSignalListener);
		globalThis.manualHookCountAfter = manualSignal.listeners.length;
		document.dispatchEvent({ type: "manual-remove" });

		const onceSignal = makeAbortSignal(false);
		document.addEventListener("once-remove", function() {}, { once: true, signal: onceSignal });
		document.dispatchEvent({ type: "once-remove" });
		globalThis.onceHookCountAfter = onceSignal.listeners.length;

		const preAbortedSignal = makeAbortSignal(true);
		document.addEventListener("pre-aborted", function() { abortSignalCalls += 100; }, { signal: preAbortedSignal });
		globalThis.preAbortedHookCount = preAbortedSignal.listeners.length;
		document.dispatchEvent({ type: "pre-aborted" });
	`); err != nil {
		t.Fatalf("exercise AbortSignal listener lifecycle: %v", err)
	}
	if got := runtime.Get("abortSignalCalls").ToInteger(); got != 0 {
		t.Fatalf("listener calls after abort = %d, want 0", got)
	}
	for name, want := range map[string]int64{
		"abortHookCountBefore": 1,
		"abortHookCountAfter": 0,
		"manualHookCountAfter": 0,
		"onceHookCountAfter": 0,
		"preAbortedHookCount": 0,
	} {
		if got := runtime.Get(name).ToInteger(); got != want {
			t.Errorf("%s = %d, want %d", name, got, want)
		}
	}
}


func TestDOMEventConstructorReadonlyStateAndDispatch(t *testing.T) {
	runtime := headlessjs.New()
	bridge := newJSDOMBridge(runtime, newDocument(), NewStorage(), NewStorage())
	if err := bridge.install(); err != nil {
		t.Fatalf("install DOM bridge: %v", err)
	}
	if _, err := runtime.RunString(`
		globalThis.eventConstructorObservations = [];
		const event = new Event("constructed", { bubbles: true, cancelable: true, composed: true });
		globalThis.eventBeforeDispatch = [
			event.type, event.bubbles, event.cancelable, event.composed,
			event.target === null, event.currentTarget === null, event.eventPhase,
			event.defaultPrevented, event.isTrusted,
			Number.isFinite(event.timeStamp) && event.timeStamp >= 0
		];
		event.type = "mutated";
		event.cancelable = false;
		const timestampDescriptor = Object.getOwnPropertyDescriptor(Event.prototype, "timeStamp");
		globalThis.eventTimestampReadonly = timestampDescriptor.get !== undefined &&
			timestampDescriptor.set === undefined && event.timeStamp >= 0;
		document.addEventListener("constructed", function(current) {
			eventConstructorObservations.push([
				current === event,
				current.type,
				current.target === document,
				current.currentTarget === document,
				current.eventPhase,
				current.bubbles,
				current.cancelable
			]);
			current.preventDefault();
		});
		globalThis.constructedDispatchResult = document.dispatchEvent(event);
		globalThis.eventAfterDispatch = [
			event.type, event.target === document, event.currentTarget === null,
			event.eventPhase, event.defaultPrevented
		];

		const passiveEvent = new Event("constructed-passive", { cancelable: true });
		document.addEventListener("constructed-passive", current => current.preventDefault(), { passive: true });
		globalThis.passiveConstructedDispatchResult = document.dispatchEvent(passiveEvent);
		globalThis.passiveConstructedPrevented = passiveEvent.defaultPrevented;

		const fixedEvent = new Event("constructed-fixed");
		document.addEventListener("constructed-fixed", current => current.preventDefault());
		globalThis.fixedConstructedDispatchResult = document.dispatchEvent(fixedEvent);
		globalThis.fixedConstructedPrevented = fixedEvent.defaultPrevented;
	`); err != nil {
		t.Fatalf("construct and dispatch DOM Events: %v", err)
	}
	before := runtime.Get("eventBeforeDispatch").Export().([]interface{})
	if len(before) != 10 || before[0] != "constructed" || before[1] != true || before[2] != true || before[3] != true ||
		before[4] != true || before[5] != true || before[6] != int64(0) || before[7] != false || before[8] != false || before[9] != true {
		t.Fatalf("initial Event state = %#v", before)
	}
	if !runtime.Get("eventTimestampReadonly").ToBoolean() {
		t.Fatal("Event.timeStamp is not a readonly prototype accessor")
	}
	observations := runtime.Get("eventConstructorObservations").Export().([]interface{})
	if len(observations) != 1 {
		t.Fatalf("Event listener observations = %#v", observations)
	}
	row := observations[0].([]interface{})
	if len(row) != 7 || row[0] != true || row[1] != "constructed" || row[2] != true || row[3] != true ||
		row[4] != int64(2) || row[5] != true || row[6] != true {
		t.Fatalf("Event state during dispatch = %#v", row)
	}
	after := runtime.Get("eventAfterDispatch").Export().([]interface{})
	if len(after) != 5 || after[0] != "constructed" || after[1] != true || after[2] != true ||
		after[3] != int64(0) || after[4] != true {
		t.Fatalf("Event state after dispatch = %#v", after)
	}
	if got := runtime.Get("constructedDispatchResult").ToBoolean(); got {
		t.Fatal("cancelable Event dispatch returned true after preventDefault")
	}
	if got := runtime.Get("passiveConstructedDispatchResult").ToBoolean(); !got {
		t.Fatal("passive Event dispatch returned false")
	}
	if got := runtime.Get("passiveConstructedPrevented").ToBoolean(); got {
		t.Fatal("passive Event was canceled")
	}
	if got := runtime.Get("fixedConstructedDispatchResult").ToBoolean(); !got {
		t.Fatal("non-cancelable Event dispatch returned false")
	}
	if got := runtime.Get("fixedConstructedPrevented").ToBoolean(); got {
		t.Fatal("non-cancelable Event was canceled")
	}
}


func TestDOMEventCaptureTargetBubblePropagation(t *testing.T) {
	runtime := headlessjs.New()
	bridge := newJSDOMBridge(runtime, newDocument(), NewStorage(), NewStorage())
	if err := bridge.install(); err != nil {
		t.Fatalf("install DOM bridge: %v", err)
	}
	if _, err := runtime.RunString(`
		const parent = document.createElement("div");
		const child = document.createElement("button");
		parent.appendChild(child);
		globalThis.propagationOrder = [];
		parent.addEventListener("tree", () => propagationOrder.push("parent-capture"), true);
		parent.addEventListener("tree", () => propagationOrder.push("parent-bubble"));
		child.addEventListener("tree", () => propagationOrder.push("target-capture"), true);
		child.addEventListener("tree", () => propagationOrder.push("target-bubble"));
		child.dispatchEvent(new Event("tree", { bubbles: true }));
	
globalThis.stoppedOrder = [];
		parent.addEventListener("stopped", event => {
			stoppedOrder.push("parent-capture");
			event.stopPropagation();
		}, true);
		child.addEventListener("stopped", () => stoppedOrder.push("target"));
		child.dispatchEvent(new Event("stopped", { bubbles: true }));
		globalThis.immediateOrder = [];
		child.addEventListener("immediate", event => {
			immediateOrder.push("first-capture");
			event.stopImmediatePropagation();
		}, true);
		child.addEventListener("immediate", () => immediateOrder.push("second-capture"), true);
		child.addEventListener("immediate", () => immediateOrder.push("target-bubble"));
		child.dispatchEvent(new Event("immediate", { bubbles: true }));
	`); err != nil {
		t.Fatalf("dispatch propagated DOM events: %v", err)
	}
	assertOrder := func(name string, want []interface{}) {
		t.Helper()
		got, ok := runtime.Get(name).Export().([]interface{})
		if !ok || len(got) != len(want) {
			t.Fatalf("%s = %#v, want %#v", name, got, want)
		}
		for i := range want {
			if got[i] != want[i] {
				t.Fatalf("%s = %#v, want %#v", name, got, want)
			}
		}
	}
	assertOrder("propagationOrder", []interface{}{"parent-capture", "target-capture", "target-bubble", "parent-bubble"})
	assertOrder("stoppedOrder", []interface{}{"parent-capture"})
	assertOrder("immediateOrder", []interface{}{"first-capture"})
}




func TestDOMAbortControllerSignalListenerLifecycle(t *testing.T) {
	runtime := headlessjs.New()
	bridge := newJSDOMBridge(runtime, newDocument(), NewStorage(), NewStorage())
	if err := bridge.install(); err != nil {
		t.Fatalf("install DOM bridge: %v", err)
	}
	if _, err := runtime.RunString(`
		const target = document.createElement("div");
		const controller = new AbortController();
		const defaultController = new AbortController();
		defaultController.abort();
		const undefinedController = new AbortController();
		undefinedController.abort(undefined);
		globalThis.abortDefaultReason = [
			defaultController.signal.reason.name, defaultController.signal.aborted,
			undefinedController.signal.reason.name, undefinedController.signal.aborted
		];
		globalThis.abortSignalStable = controller.signal === controller.signal;
		globalThis.abortSignalIllegalConstructor = false;
		try { new AbortSignal(); } catch (error) { abortSignalIllegalConstructor = true; }
		globalThis.abortObservations = [];
		const listener = () => abortObservations.push("listener");
		target.addEventListener("work", listener, { signal: controller.signal });
		controller.signal.addEventListener("abort", () => abortObservations.push("abort"));
		controller.abort("cancelled");
		controller.abort("ignored");
		target.dispatchEvent(new Event("work"));
		globalThis.abortState = [controller.signal.aborted, controller.signal.reason, controller.signal instanceof AbortSignal];
		globalThis.abortReadonly = false;
		try { controller.signal.aborted = false; } catch (error) {}
		abortReadonly = controller.signal.aborted;
		globalThis.abortThrow = false;
		try { controller.signal.throwIfAborted(); } catch (error) { abortThrow = error === "cancelled"; }
	`); err != nil {
		t.Fatalf("exercise AbortController: %v", err)
	}
	observed, ok := runtime.Get("abortObservations").Export().([]interface{})
	if !ok || !reflect.DeepEqual(observed, []interface{}{"abort"}) {
		t.Fatalf("abortObservations = %#v", runtime.Get("abortObservations").Export())
	}
	state, ok := runtime.Get("abortState").Export().([]interface{})
	if !ok || !reflect.DeepEqual(state, []interface{}{true, "cancelled", true}) {
		t.Fatalf("abortState = %#v", runtime.Get("abortState").Export())
	}
	if !runtime.Get("abortReadonly").ToBoolean() || !runtime.Get("abortThrow").ToBoolean() {
		t.Fatal("AbortSignal readonly state or throwIfAborted behavior failed")
	}
	if !runtime.Get("abortSignalStable").ToBoolean() || !runtime.Get("abortSignalIllegalConstructor").ToBoolean() {
		t.Fatal("AbortController.signal identity or AbortSignal constructor visibility failed")
	}
	defaultReason, ok := runtime.Get("abortDefaultReason").Export().([]interface{})
	if !ok || !reflect.DeepEqual(defaultReason, []interface{}{"AbortError", true, "AbortError", true}) {
		t.Fatalf("abortDefaultReason = %#v", runtime.Get("abortDefaultReason").Export())
	}
}



func TestPageRuntimeOwnerRunsCleanupOnClose(t *testing.T) {
	cleaned := make(chan struct{}, 1)
	owner, err := newPageRuntimeOwnerForGeneration(context.Background(), 7, nil, nil, func(runtime *headlessjs.Runtime) {
		if runtime == nil {
			t.Error("cleanup received nil Runtime")
		}
		cleaned <- struct{}{}
	})
	if err != nil {
		t.Fatalf("create Runtime owner: %v", err)
	}
	owner.close()
	select {
	case <-cleaned:
	case <-time.After(time.Second):
		t.Fatal("Runtime owner cleanup was not invoked")
	}
	owner.close()
	select {
	case <-cleaned:
		t.Fatal("Runtime owner cleanup ran more than once")
	default:
	}
}


func TestPageRuntimeOwnerRunsCleanupAfterInitializationFailure(t *testing.T) {
	cleaned := false
	wantErr := errors.New("initialize failed")
	owner, err := newPageRuntimeOwnerForGeneration(context.Background(), 8, func(runtime *headlessjs.Runtime) error {
		return wantErr
	}, nil, func(runtime *headlessjs.Runtime) {
		cleaned = runtime != nil
	})
	if err == nil || !errors.Is(err, wantErr) {
		t.Fatalf("create Runtime owner error = %v, want %v", err, wantErr)
	}
	if owner != nil {
		t.Fatal("failed initialization returned a Runtime owner")
	}
	if !cleaned {
		t.Fatal("cleanup was not run after initialization failure")
	}
}

func TestDOMBridgeCloseReleasesEventTargetAndAbortHooks(t *testing.T) {
	runtime := headlessjs.New()
	bridge := newJSDOMBridge(runtime, newDocument(), NewStorage(), NewStorage())
	if err := bridge.install(); err != nil {
		t.Fatalf("install DOM bridge: %v", err)
	}
	if _, err := runtime.RunString(`
		globalThis.closeController = new AbortController();
		globalThis.closeTarget = document.createElement("div");
		closeTarget.addEventListener("work", () => {}, { signal: closeController.signal });
		closeTarget.addEventListener("other", () => {});
		closeController.signal.addEventListener("custom", () => {});
	`); err != nil {
		t.Fatalf("register listeners: %v", err)
	}
	if len(bridge.eventListeners) == 0 {
		t.Fatal("expected EventTarget registrations before close")
	}
	bridge.Close()
	bridge.Close()
	if len(bridge.eventListeners) != 0 || len(bridge.eventStates) != 0 || len(bridge.abortSignalStates) != 0 {
		t.Fatalf("bridge registries retained after close: listeners=%d events=%d signals=%d", len(bridge.eventListeners), len(bridge.eventStates), len(bridge.abortSignalStates))
	}
	if bridge.documentTarget != nil || bridge.windowTarget != nil || len(bridge.elements) != 0 || len(bridge.nodes) != 0 {
		t.Fatal("bridge DOM references retained after close")
	}
	if _, err := runtime.RunString(`
		closeController.abort();
		closeTarget.addEventListener("late", () => {});
		closeTarget.dispatchEvent(new Event("work"));
	`); err != nil {
		t.Fatalf("dispatch after close: %v", err)
	}
	if len(bridge.eventListeners) != 0 {
		t.Fatalf("closed bridge accepted new listeners: %d targets", len(bridge.eventListeners))
	}
}


func TestDOMEventComposedPathSnapshot(t *testing.T) {
	runtime := headlessjs.New()
	bridge := newJSDOMBridge(runtime, newDocument(), NewStorage(), NewStorage())
	if err := bridge.install(); err != nil {
		t.Fatalf("install DOM bridge: %v", err)
	}
	if _, err := runtime.RunString(`
		const parent = document.documentElement;
		const child = document.createElement("button");
		parent.appendChild(child);
		globalThis.composedPathSnapshots = [];
		const capture = event => composedPathSnapshots.push(event.composedPath().map(node =>
			node === child ? "child" : node === parent ? "parent" :
				node === document ? "document" : node === window ? "window" : "other"));
		parent.addEventListener("path", capture, true);
		child.addEventListener("path", capture);
		parent.addEventListener("path", capture);
		const event = new Event("path", { bubbles: true, composed: true });
		child.dispatchEvent(event);
		globalThis.composedPathAfterDispatch = event.composedPath().length;
	`); err != nil {
		t.Fatalf("dispatch composed-path event: %v", err)
	}
	want := []interface{}{"child", "parent", "document", "window"}
	got, ok := runtime.Get("composedPathSnapshots").Export().([]interface{})
	if !ok || len(got) != 3 {
		t.Fatalf("composedPathSnapshots = %#v", runtime.Get("composedPathSnapshots").Export())
	}
	for i, entry := range got {
		path, ok := entry.([]interface{})
		if !ok || !reflect.DeepEqual(path, want) {
			t.Fatalf("composedPathSnapshots[%d] = %#v, want %#v", i, entry, want)
		}
	}
	if runtime.Get("composedPathAfterDispatch").ToInteger() != 0 {
		t.Fatal("composedPath must be empty after dispatch completes")
	}
}

func TestDOMCustomEventReadonlyDetail(t *testing.T) {
	runtime := headlessjs.New()
	bridge := newJSDOMBridge(runtime, newDocument(), NewStorage(), NewStorage())
	if err := bridge.install(); err != nil {
		t.Fatalf("install DOM bridge: %v", err)
	}
	if _, err := runtime.RunString(`
		const target = document.createElement("div");
		globalThis.customEventObserved = null;
		const custom = new CustomEvent("custom-data", { bubbles: true, cancelable: true, detail: { value: 42 } });
		const plainEvent = new Event("plain", { bubbles: true });
		globalThis.customEventPrototype = custom instanceof Event &&
			Object.getPrototypeOf(CustomEvent.prototype) === Event.prototype &&
			Object.prototype.hasOwnProperty.call(Event.prototype, "preventDefault") &&
			!Object.prototype.hasOwnProperty.call(custom, "preventDefault") &&
			!Object.prototype.hasOwnProperty.call(custom, "type") &&
			!Object.prototype.hasOwnProperty.call(custom, "detail") &&
			!Object.prototype.hasOwnProperty.call(plainEvent, "bubbles") &&
			Object.getPrototypeOf(custom).hasOwnProperty("detail");
		target.addEventListener("custom-data", event => {
			customEventObserved = [event.type, event.detail.value, event.bubbles, event.cancelable];
		});
		target.dispatchEvent(custom);
		globalThis.customEventReadonly = false;
		try { custom.detail = "changed"; } catch (error) {}
		customEventReadonly = custom.detail.value === 42;
	`); err != nil {
		t.Fatalf("construct and dispatch CustomEvent: %v", err)
	}
	got, ok := runtime.Get("customEventObserved").Export().([]interface{})
	if !ok || !reflect.DeepEqual(got, []interface{}{"custom-data", int64(42), true, true}) {
		t.Fatalf("customEventObserved = %#v", runtime.Get("customEventObserved").Export())
	}
	if !runtime.Get("customEventReadonly").ToBoolean() {
		t.Fatal("CustomEvent.detail was mutable")
	}
	if !runtime.Get("customEventPrototype").ToBoolean() {
		t.Fatal("CustomEvent does not inherit Event.prototype methods")
	}
}

func TestDOMEventConnectedPathAndPropagationSnapshot(t *testing.T) {
	document, err := parseDocument(strings.NewReader("<html><body><main id='parent'></main></body></html>"))
	if err != nil {
		t.Fatalf("parse document: %v", err)
	}
	runtime := headlessjs.New()
	bridge := newJSDOMBridge(runtime, document, NewStorage(), NewStorage())
	if err := bridge.install(); err != nil {
		t.Fatalf("install DOM bridge: %v", err)
	}
	if _, err := runtime.RunString(`
		const parent = document.getElementById("parent");
		const child = document.createElement("button");
		const detached = document.createElement("aside");
		parent.appendChild(child);
		globalThis.connectedOrder = [];
		window.addEventListener("connected", () => connectedOrder.push("window-capture"), true);
		document.addEventListener("connected", () => connectedOrder.push("document-capture"), true);
		parent.addEventListener("connected", () => connectedOrder.push("parent-capture"), true);
		child.addEventListener("connected", () => connectedOrder.push("target"));
		parent.addEventListener("connected", () => connectedOrder.push("parent-bubble"));
		document.addEventListener("connected", () => connectedOrder.push("document-bubble"));
		window.addEventListener("connected", () => connectedOrder.push("window-bubble"));
		child.dispatchEvent(new Event("connected", { bubbles: true }));
		globalThis.nonBubblingOrder = [];
		window.addEventListener("quiet", () => nonBubblingOrder.push("window-capture"), true);
		parent.addEventListener("quiet", () => nonBubblingOrder.push("parent-capture"), true);
		parent.addEventListener("quiet", () => nonBubblingOrder.push("parent-bubble"));
		child.addEventListener("quiet", () => nonBubblingOrder.push("target"));
		child.dispatchEvent(new Event("quiet"));
		globalThis.snapshotOrder = [];
		parent.addEventListener("snapshot", () => {
			snapshotOrder.push("old-parent-capture");
			detached.appendChild(child);
		}, true);
		parent.addEventListener("snapshot", () => snapshotOrder.push("old-parent-bubble"));
		detached.addEventListener("snapshot", () => snapshotOrder.push("new-parent"));
		child.dispatchEvent(new Event("snapshot", { bubbles: true }));
	`); err != nil {
		t.Fatalf("dispatch connected DOM events: %v", err)
	}
	assertOrder := func(name string, want []interface{}) {
		t.Helper()
		got, ok := runtime.Get(name).Export().([]interface{})
		if !ok || len(got) != len(want) {
			t.Fatalf("%s = %#v, want %#v", name, got, want)
		}
		for i := range want {
			if got[i] != want[i] {
				t.Fatalf("%s = %#v, want %#v", name, got, want)
			}
		}
	}
	assertOrder("connectedOrder", []interface{}{"window-capture", "document-capture", "parent-capture", "target", "parent-bubble", "document-bubble", "window-bubble"})
	assertOrder("nonBubblingOrder", []interface{}{"window-capture", "parent-capture", "target"})
	assertOrder("snapshotOrder", []interface{}{"old-parent-capture", "old-parent-bubble"})
}


func TestDOMEventListenerMutationUsesDispatchSnapshot(t *testing.T) {
	runtime := headlessjs.New()
	bridge := newJSDOMBridge(runtime, newDocument(), NewStorage(), NewStorage())
	if err := bridge.install(); err != nil {
		t.Fatalf("install DOM bridge: %v", err)
	}
	if _, err := runtime.RunString(`
		const target = document.createElement("div");
		globalThis.listenerMutationOrder = [];
		function removedDuringDispatch() { listenerMutationOrder.push("removed"); }
		function addedDuringDispatch() { listenerMutationOrder.push("added"); }
		function firstListener() {
			listenerMutationOrder.push("first");
			target.removeEventListener("mutation", removedDuringDispatch);
			target.addEventListener("mutation", addedDuringDispatch, { once: true });
		}
		target.addEventListener("mutation", firstListener);
		target.addEventListener("mutation", removedDuringDispatch);
		target.dispatchEvent(new Event("mutation"));
		globalThis.firstDispatchOrder = listenerMutationOrder.slice();
		target.dispatchEvent(new Event("mutation"));
	`); err != nil {
		t.Fatalf("mutate listeners during dispatch: %v", err)
	}
	first, ok := runtime.Get("firstDispatchOrder").Export().([]interface{})
	if !ok || !reflect.DeepEqual(first, []interface{}{"first"}) {
		t.Fatalf("first dispatch order = %#v, want [first]", runtime.Get("firstDispatchOrder").Export())
	}
	got, ok := runtime.Get("listenerMutationOrder").Export().([]interface{})
	if !ok || !reflect.DeepEqual(got, []interface{}{"first", "first", "added"}) {
		t.Fatalf("listener mutation order = %#v, want [first first added]", runtime.Get("listenerMutationOrder").Export())
	}
}

func TestDOMEventPropagationStopsAtCorrectPhaseBoundaries(t *testing.T) {
	runtime := headlessjs.New()
	bridge := newJSDOMBridge(runtime, newDocument(), NewStorage(), NewStorage())
	if err := bridge.install(); err != nil {
		t.Fatalf("install DOM bridge: %v", err)
	}
	if _, err := runtime.RunString(`
		const parent = document.documentElement;
		const child = document.createElement("button");
		parent.appendChild(child);
		globalThis.captureStoppedOrder = [];
		window.addEventListener("capture-stop", event => { captureStoppedOrder.push("window"); event.stopPropagation(); }, true);
		parent.addEventListener("capture-stop", () => captureStoppedOrder.push("parent"), true);
		child.addEventListener("capture-stop", () => captureStoppedOrder.push("target"));
		child.dispatchEvent(new Event("capture-stop", { bubbles: true }));
		globalThis.targetStoppedOrder = [];
		child.addEventListener("target-stop", event => { targetStoppedOrder.push("target-capture"); event.stopPropagation(); }, true);
		child.addEventListener("target-stop", () => targetStoppedOrder.push("target-bubble"));
		parent.addEventListener("target-stop", () => targetStoppedOrder.push("parent-bubble"));
		child.dispatchEvent(new Event("target-stop", { bubbles: true }));
		globalThis.immediateStoppedOrder = [];
		child.addEventListener("immediate-stop", event => { immediateStoppedOrder.push("first"); event.stopImmediatePropagation(); });
		child.addEventListener("immediate-stop", () => immediateStoppedOrder.push("second"));
		child["onimmediate-stop"] = () => immediateStoppedOrder.push("handler");
		child.dispatchEvent(new Event("immediate-stop"));
	`); err != nil {
		t.Fatalf("dispatch stopped events: %v", err)
	}
	assertOrder := func(name string, want []interface{}) {
		t.Helper()
		got, ok := runtime.Get(name).Export().([]interface{})
		if !ok || !reflect.DeepEqual(got, want) {
			t.Fatalf("%s = %#v, want %#v", name, runtime.Get(name).Export(), want)
		}
	}
	assertOrder("captureStoppedOrder", []interface{}{"window"})
	assertOrder("targetStoppedOrder", []interface{}{"target-capture", "target-bubble"})
	assertOrder("immediateStoppedOrder", []interface{}{"first"})
}

func TestDOMEventListenerExceptionDoesNotAbortDispatch(t *testing.T) {
	runtime := headlessjs.New()
	bridge := newJSDOMBridge(runtime, newDocument(), NewStorage(), NewStorage())
	if err := bridge.install(); err != nil {
		t.Fatalf("install DOM bridge: %v", err)
	}
	if _, err := runtime.RunString(`
		const target = document.createElement("button");
		globalThis.listenerExceptionOrder = [];
		target.addEventListener("listener-error", () => { listenerExceptionOrder.push("throwing"); throw new Error("listener failure"); });
		target.addEventListener("listener-error", () => listenerExceptionOrder.push("following"));
		globalThis.listenerExceptionDispatchResult = target.dispatchEvent(new Event("listener-error"));
	`); err != nil {
		t.Fatalf("dispatch with throwing listener: %v", err)
	}
	got, ok := runtime.Get("listenerExceptionOrder").Export().([]interface{})
	if !ok || !reflect.DeepEqual(got, []interface{}{"throwing", "following"}) {
		t.Fatalf("listenerExceptionOrder = %#v, want [throwing following]", runtime.Get("listenerExceptionOrder").Export())
	}
	if !runtime.Get("listenerExceptionDispatchResult").ToBoolean() {
		t.Fatal("listener exception unexpectedly canceled event dispatch")
	}
}

func TestDOMEventRejectsReentrantDispatchAndAllowsRedispatchAfterCompletion(t *testing.T) {
	runtime := headlessjs.New()
	bridge := newJSDOMBridge(runtime, newDocument(), NewStorage(), NewStorage())
	if err := bridge.install(); err != nil {
		t.Fatalf("install DOM bridge: %v", err)
	}
	if _, err := runtime.RunString(`
		const firstTarget = document.createElement("button");
		const secondTarget = document.createElement("button");
		const nestedEvent = new Event("nested");
		const reusableEvent = new Event("reusable");
		globalThis.reentrantDispatchRejected = false;
		globalThis.nestedDispatchOrder = [];
		globalThis.redispatchTargets = [];
		firstTarget.addEventListener("reusable", event => {
			nestedDispatchOrder.push("outer-start");
			try { secondTarget.dispatchEvent(event); } catch (error) {
				reentrantDispatchRejected = error instanceof TypeError;
			}
			firstTarget.dispatchEvent(nestedEvent);
			nestedDispatchOrder.push("outer-end");
		});
		firstTarget.addEventListener("nested", () => nestedDispatchOrder.push("nested"));
		secondTarget.addEventListener("reusable", event => redispatchTargets.push(event.target === secondTarget ? "second" : "wrong"));
		firstTarget.dispatchEvent(reusableEvent);
		globalThis.targetAfterFirstDispatch = reusableEvent.target === firstTarget;
		secondTarget.dispatchEvent(reusableEvent);
	`); err != nil {
		t.Fatalf("dispatch nested and reusable events: %v", err)
	}
	if !runtime.Get("reentrantDispatchRejected").ToBoolean() {
		t.Fatal("redispatching the same Event during dispatch was not rejected")
	}
	if !runtime.Get("targetAfterFirstDispatch").ToBoolean() {
		t.Fatal("event target was not retained after the first dispatch")
	}
	order, ok := runtime.Get("nestedDispatchOrder").Export().([]interface{})
	if !ok || !reflect.DeepEqual(order, []interface{}{"outer-start", "nested", "outer-end"}) {
		t.Fatalf("nestedDispatchOrder = %#v", runtime.Get("nestedDispatchOrder").Export())
	}
	targets, ok := runtime.Get("redispatchTargets").Export().([]interface{})
	if !ok || !reflect.DeepEqual(targets, []interface{}{"second"}) {
		t.Fatalf("redispatchTargets = %#v, want [second]", runtime.Get("redispatchTargets").Export())
	}
}

func TestDOMAbortSignalRemovesSiblingListenerDuringDispatch(t *testing.T) {
	runtime := headlessjs.New()
	bridge := newJSDOMBridge(runtime, newDocument(), NewStorage(), NewStorage())
	if err := bridge.install(); err != nil {
		t.Fatalf("install DOM bridge: %v", err)
	}
	if _, err := runtime.RunString(`
		const target = document.createElement("button");
		const controller = new AbortController();
		globalThis.abortDuringDispatchOrder = [];
		target.addEventListener("abort-during-dispatch", () => {
			abortDuringDispatchOrder.push("aborter");
			controller.abort("cancelled during dispatch");
		});
		target.addEventListener("abort-during-dispatch", () => abortDuringDispatchOrder.push("aborted-sibling"), { signal: controller.signal });
		controller.signal.addEventListener("abort", event => {
			abortDuringDispatchOrder.push(event.target === controller.signal ? "signal-abort" : "wrong-signal-target");
		});
		target.dispatchEvent(new Event("abort-during-dispatch"));
		globalThis.abortDuringDispatchState = [controller.signal.aborted, controller.signal.reason];
		target.dispatchEvent(new Event("abort-during-dispatch"));
	`); err != nil {
		t.Fatalf("abort sibling listener during dispatch: %v", err)
	}
	order, ok := runtime.Get("abortDuringDispatchOrder").Export().([]interface{})
	want := []interface{}{"aborter", "signal-abort", "aborter"}
	if !ok || !reflect.DeepEqual(order, want) {
		t.Fatalf("abortDuringDispatchOrder = %#v, want %#v", runtime.Get("abortDuringDispatchOrder").Export(), want)
	}
	state, ok := runtime.Get("abortDuringDispatchState").Export().([]interface{})
	if !ok || len(state) != 2 || state[0] != true || state[1] != "cancelled during dispatch" {
		t.Fatalf("abort signal state = %#v", runtime.Get("abortDuringDispatchState").Export())
	}
}

func TestDOMEventDispatchRestoresStateAfterHostAccessorPanic(t *testing.T) {
	runtime := headlessjs.New()
	bridge := newJSDOMBridge(runtime, newDocument(), NewStorage(), NewStorage())
	if err := bridge.install(); err != nil {
		t.Fatalf("install DOM bridge: %v", err)
	}
	if _, err := runtime.RunString(`
		const target = document.createElement("button");
		const event = new Event("cleanup");
		Object.defineProperty(target, "oncleanup", {
			configurable: true,
			get() { throw new Error("host accessor failure"); }
		});
		globalThis.dispatchAccessorErrorCaught = false;
		try { target.dispatchEvent(event); } catch (error) {
			dispatchAccessorErrorCaught = error.message === "host accessor failure";
		}
		globalThis.dispatchStateAfterAccessorError = [
			event.currentTarget === null, event.eventPhase, event.target === target
		];
		Object.defineProperty(target, "oncleanup", { configurable: true, value: null });
		globalThis.redispatchAfterAccessorError = target.dispatchEvent(event);
		globalThis.dispatchStateAfterRetry = [event.currentTarget === null, event.eventPhase];
	`); err != nil {
		t.Fatalf("recover after event accessor panic: %v", err)
	}
	if !runtime.Get("dispatchAccessorErrorCaught").ToBoolean() {
		t.Fatal("dispatch did not surface the throwing event-handler accessor")
	}
	state, ok := runtime.Get("dispatchStateAfterAccessorError").Export().([]interface{})
	if !ok || !reflect.DeepEqual(state, []interface{}{true, int64(0), true}) {
		t.Fatalf("dispatch state after accessor error = %#v", runtime.Get("dispatchStateAfterAccessorError").Export())
	}
	if !runtime.Get("redispatchAfterAccessorError").ToBoolean() {
		t.Fatal("Event could not be redispatched after accessor error")
	}
	state, ok = runtime.Get("dispatchStateAfterRetry").Export().([]interface{})
	if !ok || !reflect.DeepEqual(state, []interface{}{true, int64(0)}) {
		t.Fatalf("dispatch state after retry = %#v", runtime.Get("dispatchStateAfterRetry").Export())
	}
}

func TestDOMEventPropagationUsesPathSnapshotAfterNodeReparenting(t *testing.T) {
	runtime := headlessjs.New()
	bridge := newJSDOMBridge(runtime, newDocument(), NewStorage(), NewStorage())
	if err := bridge.install(); err != nil {
		t.Fatalf("install DOM bridge: %v", err)
	}
	if _, err := runtime.RunString(`
		const root = document.documentElement;
		const oldParent = document.createElement("section");
		const newParent = document.createElement("section");
		const target = document.createElement("button");
		root.appendChild(oldParent);
		root.appendChild(newParent);
		oldParent.appendChild(target);
		globalThis.reparentedEventOrder = [];
		oldParent.addEventListener("reparent", () => {
			reparentedEventOrder.push("old-parent-capture");
			oldParent.removeChild(target);
			newParent.appendChild(target);
		}, true);
		target.addEventListener("reparent", () => reparentedEventOrder.push("target"));
		oldParent.addEventListener("reparent", () => reparentedEventOrder.push("old-parent-bubble"));
		newParent.addEventListener("reparent", () => reparentedEventOrder.push("new-parent-bubble"));
		root.addEventListener("reparent", () => reparentedEventOrder.push("root-bubble"));
		target.dispatchEvent(new Event("reparent", { bubbles: true }));
		globalThis.reparentedEventParentIsNewParent = target.parentElement === newParent;
	`); err != nil {
		t.Fatalf("dispatch while reparenting target: %v", err)
	}
	want := []interface{}{"old-parent-capture", "target", "old-parent-bubble", "root-bubble"}
	got, ok := runtime.Get("reparentedEventOrder").Export().([]interface{})
	if !ok || !reflect.DeepEqual(got, want) {
		t.Fatalf("reparentedEventOrder = %#v, want %#v", runtime.Get("reparentedEventOrder").Export(), want)
	}
	if !runtime.Get("reparentedEventParentIsNewParent").ToBoolean() {
		t.Fatal("target was not reparented during capture")
	}
}

func TestDOMEventPropagationRecomputesPathAfterDetachAndReattach(t *testing.T) {
	runtime := headlessjs.New()
	bridge := newJSDOMBridge(runtime, newDocument(), NewStorage(), NewStorage())
	if err := bridge.install(); err != nil {
		t.Fatalf("install DOM bridge: %v", err)
	}
	if _, err := runtime.RunString(`
		const root = document.documentElement;
		const parent = document.createElement("section");
		const target = document.createElement("button");
		root.appendChild(parent);
		parent.appendChild(target);
		globalThis.detachPathOrder = [];
		parent.addEventListener("detach-path", () => detachPathOrder.push("parent"));
		document.addEventListener("detach-path", () => detachPathOrder.push("document"));
		window.addEventListener("detach-path", () => detachPathOrder.push("window"));
		root.removeChild(parent);
		target.dispatchEvent(new Event("detach-path", { bubbles: true }));
		globalThis.detachedPathOrder = detachPathOrder.slice();
		root.appendChild(parent);
		target.dispatchEvent(new Event("detach-path", { bubbles: true }));
	`); err != nil {
		t.Fatalf("dispatch after detach and reattach: %v", err)
	}
	detached, ok := runtime.Get("detachedPathOrder").Export().([]interface{})
	if !ok || !reflect.DeepEqual(detached, []interface{}{"parent"}) {
		t.Fatalf("detachedPathOrder = %#v, want [parent]", runtime.Get("detachedPathOrder").Export())
	}
	all, ok := runtime.Get("detachPathOrder").Export().([]interface{})
	want := []interface{}{"parent", "parent", "document", "window"}
	if !ok || !reflect.DeepEqual(all, want) {
		t.Fatalf("detachPathOrder = %#v, want %#v", runtime.Get("detachPathOrder").Export(), want)
	}
}

func TestDOMEventListenerGetterExceptionsDoNotAbortDispatch(t *testing.T) {
	runtime := headlessjs.New()
	bridge := newJSDOMBridge(runtime, newDocument(), NewStorage(), NewStorage())
	bridge.eventLoop = &browserEventLoop{}
	if err := bridge.install(); err != nil {
		t.Fatalf("install DOM bridge: %v", err)
	}
	dispatchResult, err := runtime.RunString(`
		const target = document.createElement("button");
		globalThis.getterExceptionOrder = [];
		globalThis.throwHandleEventGetter = false;
		const listenerObject = {};
		Object.defineProperty(listenerObject, "handleEvent", {
			get() {
				if (throwHandleEventGetter) throw new Error("handleEvent getter failure");
				return function() { getterExceptionOrder.push("object"); };
			}
		});
		target.addEventListener("getter-error", listenerObject);
		target.addEventListener("getter-error", () => getterExceptionOrder.push("following"));
		throwHandleEventGetter = true;
		Object.defineProperty(target, "ongetter-error", {
			get() { throw new Error("property handler getter failure"); }
		});
		target.dispatchEvent(new Event("getter-error"));
	`); if err != nil {
		t.Fatalf("dispatch with throwing listener getters: %v", err)
	}
	got, ok := runtime.Get("getterExceptionOrder").Export().([]interface{})
	if !ok || !reflect.DeepEqual(got, []interface{}{"following"}) {
		t.Fatalf("getterExceptionOrder = %#v, want [following]", runtime.Get("getterExceptionOrder").Export())
	}
	if dispatchResult == nil {
		t.Fatal("dispatch with throwing listener getters returned a nil completion value")
	}
	if !dispatchResult.ToBoolean() {
		t.Fatal("listener getter exceptions unexpectedly canceled dispatch")
	}
	if got := len(bridge.eventLoop.reportedErrors); got != 2 {
		t.Fatalf("reported listener getter errors = %d, want 2 (%v)", got, bridge.eventLoop.reportedErrors)
	}
}

func TestDOMEventSyntheticPreventDefaultGetterDoesNotAbortDispatch(t *testing.T) {
	runtime := headlessjs.New()
	bridge := newJSDOMBridge(runtime, newDocument(), NewStorage(), NewStorage())
	bridge.eventLoop = &browserEventLoop{}
	if err := bridge.install(); err != nil {
		t.Fatalf("install DOM bridge: %v", err)
	}
	if _, err := runtime.RunString(`
		globalThis.syntheticEventTarget = document.createElement("button");
		globalThis.syntheticEventOrder = [];
		syntheticEventTarget.addEventListener("synthetic", event => syntheticEventOrder.push("first"));
		syntheticEventTarget.addEventListener("synthetic", event => syntheticEventOrder.push("second"));
		globalThis.syntheticEvent = {};
		Object.defineProperty(syntheticEvent, "preventDefault", {
			get() { throw new Error("preventDefault getter failure"); }
		});
	`); err != nil {
		t.Fatalf("prepare synthetic event: %v", err)
	}
	target := runtime.Get("syntheticEventTarget").ToObject(runtime)
	event := runtime.Get("syntheticEvent").ToObject(runtime)
	bridge.dispatchEventListeners(target, "synthetic", event, false, true)
	got, ok := runtime.Get("syntheticEventOrder").Export().([]interface{})
	if !ok || !reflect.DeepEqual(got, []interface{}{"first", "second"}) {
		t.Fatalf("syntheticEventOrder = %#v, want [first second]", runtime.Get("syntheticEventOrder").Export())
	}
	if len(bridge.eventLoop.reportedErrors) != 2 {
		t.Fatalf("reported errors = %d, want 2 (one accessor failure per listener; %v)", len(bridge.eventLoop.reportedErrors), bridge.eventLoop.reportedErrors)
	}
}

func TestDOMEventObjectListenerResolvesHandleEventAtDispatchTime(t *testing.T) {
	runtime := headlessjs.New()
	bridge := newJSDOMBridge(runtime, newDocument(), NewStorage(), NewStorage())
	if err := bridge.install(); err != nil {
		t.Fatalf("install DOM bridge: %v", err)
	}
	if _, err := runtime.RunString(`
		const target = document.createElement("button");
		globalThis.objectListenerOrder = [];
		globalThis.handleEventGetterReads = 0;
		const listenerObject = {};
		Object.defineProperty(listenerObject, "handleEvent", {
			get() {
				handleEventGetterReads++;
				return function(event) {
					objectListenerOrder.push(this === listenerObject ? "correct-this" : "wrong-this");
				};
			}
		});
		target.addEventListener("object-listener", listenerObject);
		globalThis.getterReadsAfterRegistration = handleEventGetterReads;
		target.dispatchEvent(new Event("object-listener"));
	`); err != nil {
		t.Fatalf("register and dispatch object listener: %v", err)
	}
	if got := runtime.Get("getterReadsAfterRegistration").ToInteger(); got != 0 {
		t.Fatalf("handleEvent getter reads during registration = %d, want 0", got)
	}
	if got := runtime.Get("handleEventGetterReads").ToInteger(); got != 1 {
		t.Fatalf("handleEvent getter reads during dispatch = %d, want 1", got)
	}
	got, ok := runtime.Get("objectListenerOrder").Export().([]interface{})
	if !ok || !reflect.DeepEqual(got, []interface{}{"correct-this"}) {
		t.Fatalf("objectListenerOrder = %#v, want [correct-this]", runtime.Get("objectListenerOrder").Export())
	}
}

func TestDOMEventObjectListenerCanChangeHandleEventBetweenDispatches(t *testing.T) {
	runtime := headlessjs.New()
	bridge := newJSDOMBridge(runtime, newDocument(), NewStorage(), NewStorage())
	if err := bridge.install(); err != nil {
		t.Fatalf("install DOM bridge: %v", err)
	}
	if _, err := runtime.RunString(`
		const target = document.createElement("button");
		globalThis.dynamicHandleEventCalls = [];
		const listenerObject = {
			handleEvent() {
				dynamicHandleEventCalls.push("initial");
				this.handleEvent = function() { dynamicHandleEventCalls.push("replacement"); };
			}
		};
		target.addEventListener("dynamic-object-listener", listenerObject);
		target.dispatchEvent(new Event("dynamic-object-listener"));
		target.dispatchEvent(new Event("dynamic-object-listener"));
	`); err != nil {
		t.Fatalf("dispatch with dynamically replaced handleEvent: %v", err)
	}
	got, ok := runtime.Get("dynamicHandleEventCalls").Export().([]interface{})
	want := []interface{}{"initial", "replacement"}
	if !ok || !reflect.DeepEqual(got, want) {
		t.Fatalf("dynamicHandleEventCalls = %#v, want %#v", runtime.Get("dynamicHandleEventCalls").Export(), want)
	}
}

func TestDOMEventOnceObjectListenerIsRemovedBeforeRecursiveDispatch(t *testing.T) {
	runtime := headlessjs.New()
	bridge := newJSDOMBridge(runtime, newDocument(), NewStorage(), NewStorage())
	if err := bridge.install(); err != nil {
		t.Fatalf("install DOM bridge: %v", err)
	}
	if _, err := runtime.RunString(`
		const target = document.createElement("button");
		globalThis.onceObjectListenerCalls = 0;
		const listenerObject = {
			handleEvent() {
				onceObjectListenerCalls++;
				target.dispatchEvent(new Event("once-object-listener"));
			}
		};
		target.addEventListener("once-object-listener", listenerObject, { once: true });
		target.dispatchEvent(new Event("once-object-listener"));
		target.dispatchEvent(new Event("once-object-listener"));
	`); err != nil {
		t.Fatalf("dispatch once object listener recursively: %v", err)
	}
	if got := runtime.Get("onceObjectListenerCalls").ToInteger(); got != 1 {
		t.Fatalf("onceObjectListenerCalls = %d, want 1", got)
	}
}

func TestDOMEventOnceListenerSurvivesAbortSignalCleanupGetterFailure(t *testing.T) {
	runtime := headlessjs.New()
	bridge := newJSDOMBridge(runtime, newDocument(), NewStorage(), NewStorage())
	bridge.eventLoop = &browserEventLoop{}
	if err := bridge.install(); err != nil {
		t.Fatalf("install DOM bridge: %v", err)
	}
	if _, err := runtime.RunString(`
		const target = document.createElement("button");
		const controller = new AbortController();
		globalThis.abortCleanupOrder = [];
		const onceListener = () => abortCleanupOrder.push("once");
		target.addEventListener("abort-cleanup", onceListener, { once: true, signal: controller.signal });
		Object.defineProperty(controller.signal, "removeEventListener", {
			configurable: true,
			get() { throw new Error("removeEventListener getter failure"); }
		});
		target.addEventListener("abort-cleanup", () => abortCleanupOrder.push("following"));
		target.dispatchEvent(new Event("abort-cleanup"));
		target.dispatchEvent(new Event("abort-cleanup"));
	`); err != nil {
		t.Fatalf("dispatch with failing AbortSignal cleanup getter: %v", err)
	}
	got, ok := runtime.Get("abortCleanupOrder").Export().([]interface{})
	want := []interface{}{"once", "following", "following"}
	if !ok || !reflect.DeepEqual(got, want) {
		t.Fatalf("abortCleanupOrder = %#v, want %#v", runtime.Get("abortCleanupOrder").Export(), want)
	}
	if len(bridge.eventLoop.reportedErrors) != 1 {
		t.Fatalf("reported cleanup errors = %d, want 1 (%v)", len(bridge.eventLoop.reportedErrors), bridge.eventLoop.reportedErrors)
	}
}

func TestDOMEventOncePassiveListenerWithAbortSignal(t *testing.T) {
	runtime := headlessjs.New()
	bridge := newJSDOMBridge(runtime, newDocument(), NewStorage(), NewStorage())
	if err := bridge.install(); err != nil {
		t.Fatalf("install DOM bridge: %v", err)
	}
	if _, err := runtime.RunString(`
		const target = document.createElement("button");
		const controller = new AbortController();
		globalThis.passiveOnceCalls = 0;
		const listener = event => {
			passiveOnceCalls++;
			event.preventDefault();
			controller.abort("listener completed");
		};
		target.addEventListener("passive-once-abort", listener, {
			once: true, passive: true, signal: controller.signal
		});
		globalThis.passiveOnceEvent = new Event("passive-once-abort", { cancelable: true });
		target.dispatchEvent(passiveOnceEvent);
		target.dispatchEvent(new Event("passive-once-abort", { cancelable: true }));
	`); err != nil {
		t.Fatalf("dispatch passive once listener with AbortSignal: %v", err)
	}
	if got := runtime.Get("passiveOnceCalls").ToInteger(); got != 1 {
		t.Fatalf("passiveOnceCalls = %d, want 1", got)
	}
	if runtime.Get("passiveOnceEvent").ToObject(runtime).Get("defaultPrevented").ToBoolean() {
		t.Fatal("passive listener unexpectedly canceled the event")
	}
	if !runtime.Get("passiveOnceEvent").ToObject(runtime).Get("cancelable").ToBoolean() {
		t.Fatal("test event should be cancelable")
	}
}

func TestDOMAbortSignalAlreadyAbortedAndDuplicateRegistration(t *testing.T) {
	runtime := headlessjs.New()
	bridge := newJSDOMBridge(runtime, newDocument(), NewStorage(), NewStorage())
	if err := bridge.install(); err != nil {
		t.Fatalf("install DOM bridge: %v", err)
	}
	if _, err := runtime.RunString(`
		const target = document.createElement("button");
		const alreadyAborted = new AbortController();
		alreadyAborted.abort("too late");
		globalThis.alreadyAbortedCalls = 0;
		target.addEventListener("already-aborted", () => alreadyAbortedCalls++, {
			signal: alreadyAborted.signal
		});

		const first = new AbortController();
		const second = new AbortController();
		globalThis.duplicateSignalCalls = 0;
		const sharedListener = () => duplicateSignalCalls++;
		target.addEventListener("duplicate-signal", sharedListener, { signal: first.signal });
		// Duplicate callback + capture must preserve the original registration,
		// including its original AbortSignal.
		target.addEventListener("duplicate-signal", sharedListener, { signal: second.signal });
		second.abort();
		target.dispatchEvent(new Event("duplicate-signal"));
		first.abort();
		target.dispatchEvent(new Event("duplicate-signal"));
	`); err != nil {
		t.Fatalf("exercise AbortSignal registration boundaries: %v", err)
	}
	if got := runtime.Get("alreadyAbortedCalls").ToInteger(); got != 0 {
		t.Fatalf("alreadyAbortedCalls = %d, want 0", got)
	}
	if got := runtime.Get("duplicateSignalCalls").ToInteger(); got != 1 {
		t.Fatalf("duplicateSignalCalls = %d, want 1", got)
	}
}

func TestDOMEventSignalSynchronousAbortDuringRegistration(t *testing.T) {
	runtime := headlessjs.New()
	bridge := newJSDOMBridge(runtime, newDocument(), NewStorage(), NewStorage())
	if err := bridge.install(); err != nil {
		t.Fatalf("install DOM bridge: %v", err)
	}
	if _, err := runtime.RunString(`
		const target = document.createElement("button");
		globalThis.syncSignalCalls = 0;
		globalThis.syncSignalCleanupCalls = 0;
		const synchronousSignal = {
			aborted: false,
			addEventListener(type, callback) {
				if (type === "abort") callback();
			},
			removeEventListener(type, callback) {
				if (type === "abort") syncSignalCleanupCalls++;
			}
		};
		target.addEventListener("sync-abort-registration", () => syncSignalCalls++, {
			signal: synchronousSignal
		});
		target.dispatchEvent(new Event("sync-abort-registration"));
	`); err != nil {
		t.Fatalf("register listener with synchronously aborting signal: %v", err)
	}
	if got := runtime.Get("syncSignalCalls").ToInteger(); got != 0 {
		t.Fatalf("syncSignalCalls = %d, want 0", got)
	}
	if got := runtime.Get("syncSignalCleanupCalls").ToInteger(); got != 1 {
		t.Fatalf("syncSignalCleanupCalls = %d, want 1", got)
	}
}


// TestEventListenerRemovalReleasesBackingArrayReferences ensures removing a
// listener clears the old slice slot as well as shortening the visible list.
func TestEventListenerRemovalReleasesBackingArrayReferences(t *testing.T) {
	runtime := headlessjs.New()
	bridge := newJSDOMBridge(runtime, newDocument(), NewStorage(), NewStorage())
	target := runtime.NewObject()
	if err := bridge.installEventTarget(target); err != nil {
		t.Fatalf("install EventTarget: %v", err)
	}
	if err := runtime.Set("target", target); err != nil {
		t.Fatal(err)
	}
	if _, err := runtime.RunString(`
		globalThis.first = function () {};
		globalThis.middle = function () {};
		globalThis.last = function () {};
		target.addEventListener("retained", first);
		target.addEventListener("retained", middle);
		target.addEventListener("retained", last);
	`); err != nil {
		t.Fatalf("register listeners: %v", err)
	}
	listeners := bridge.eventListeners[target]["retained"]
	if len(listeners) != 3 || cap(listeners) < 3 {
		t.Fatalf("listener slice = len %d cap %d, want three entries", len(listeners), cap(listeners))
	}
	backingView := listeners[:cap(listeners)]
	if _, err := runtime.RunString(`target.removeEventListener("retained", middle);`); err != nil {
		t.Fatalf("remove middle listener: %v", err)
	}
	listeners = bridge.eventListeners[target]["retained"]
	if len(listeners) != 2 {
		t.Fatalf("listeners after middle removal = %d, want 2", len(listeners))
	}
	if !listeners[0].callback.SameAs(runtime.Get("first")) || !listeners[1].callback.SameAs(runtime.Get("last")) {
		t.Fatal("removing middle listener changed the order of remaining listeners")
	}
	if backingView[2].callback != nil || backingView[2].signal != nil || backingView[2].abortCallback != nil {
		t.Fatalf("middle removal retained stale tail entry: %#v", backingView[2])
	}
	if _, err := runtime.RunString(`target.removeEventListener("retained", first);`); err != nil {
		t.Fatalf("remove first listener: %v", err)
	}
	listeners = bridge.eventListeners[target]["retained"]
	if len(listeners) != 1 || !listeners[0].callback.SameAs(runtime.Get("last")) {
		t.Fatal("removing first listener did not preserve the remaining listener")
	}
	if backingView[1].callback != nil || backingView[1].signal != nil || backingView[1].abortCallback != nil {
		t.Fatalf("first removal retained stale tail entry: %#v", backingView[1])
	}
	if _, err := runtime.RunString(`target.removeEventListener("retained", last);`); err != nil {
		t.Fatalf("remove final listener: %v", err)
	}
	if _, ok := bridge.eventListeners[target]; ok {
		t.Fatal("empty target listener map was retained")
	}
	if backingView[0].callback != nil || backingView[0].signal != nil || backingView[0].abortCallback != nil {
		t.Fatalf("final removal retained stale listener entry: %#v", backingView[0])
	}
}


func TestBrowserEventLoopReportsUnhandledRejectionOnlyWhenNotCanceled(t *testing.T) {
	runtime := headlessjs.New()
	loop := &browserEventLoop{}
	bridge := newJSDOMBridge(runtime, newDocument(), NewStorage(), NewStorage())
	bridge.eventLoop = loop
	if err := bridge.install(); err != nil {
		t.Fatalf("install DOM bridge: %v", err)
	}
	if err := installBrowserEventLoopBindings(runtime, loop); err != nil {
		t.Fatalf("install event-loop bindings: %v", err)
	}
	loop.dispatchPromiseRejection = bridge.dispatchPromiseRejection
	var reported []any
	loop.reportUnhandledPromiseRejection = func(rejection browserPromiseRejection) {
		reported = append(reported, rejection.Reason.Export())
	}
	if _, err := runtime.RunString(`
		window.addEventListener("unhandledrejection", function(event) {
			if (event.reason === "suppressed") event.preventDefault();
		});
		Promise.reject("suppressed");
		Promise.reject("reported");
	`); err != nil {
		t.Fatalf("create rejected promises: %v", err)
	}
	if err := loop.performMicrotaskCheckpoint(context.Background()); err != nil {
		t.Fatalf("perform microtask checkpoint: %v", err)
	}
	if got, want := len(reported), 1; got != want {
		t.Fatalf("host reports = %d, want %d (%#v)", got, want, reported)
	}
	if got, want := reported[0], any("reported"); got != want {
		t.Fatalf("host reported reason = %#v, want %#v", got, want)
	}
	if got, want := len(loop.unhandledPromiseRejections), 2; got != want {
		t.Fatalf("page unhandledrejection events = %d, want %d", got, want)
	}
}

func TestBrowserUnhandledPromiseRejectionHandlerOptionValidationAndWiring(t *testing.T) {
	if _, err := New(WithUnhandledPromiseRejectionHandler(nil)); err == nil {
		t.Fatal("nil unhandled Promise rejection handler was accepted")
	}
	calls := 0
	browser, err := New(WithUnhandledPromiseRejectionHandler(func(any) { calls++ }))
	if err != nil {
		t.Fatalf("create browser with rejection handler: %v", err)
	}
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil {
		t.Fatalf("create page: %v", err)
	}
	if page.unhandledPromiseRejectionHandler == nil {
		t.Fatal("page did not inherit browser rejection handler")
	}
	if calls != 0 {
		t.Fatalf("handler calls during setup = %d, want 0", calls)
	}
}


func TestParserScriptSessionIsolatesUnhandledPromiseHandlerPanic(t *testing.T) {
	page := newInitializedPipelineTestPage(t, http.DefaultClient, "parser-promise-isolation-test")
	page.pipeline.fetcher = &recordingScriptFetcher{}
	page.unhandledPromiseRejectionHandler = func(any) {
		panic("host rejection callback failure")
	}
	baseURL, err := url.Parse("https://example.test/index.html")
	if err != nil {
		t.Fatalf("parse base URL: %v", err)
	}
	session, err := page.newParserScriptExecutionSession(newDocument(), baseURL, 1004)
	if err != nil {
		t.Fatalf("create parser script session: %v", err)
	}
	defer session.owner.close()

	if _, err := session.owner.do(context.Background(), func(runtime *headlessjs.Runtime) (any, error) {
		_, runErr := runtime.RunString(`Promise.reject("host callback must be isolated");`)
		if runErr != nil {
			return nil, runErr
		}
		if checkpointErr := session.eventLoop.performMicrotaskCheckpoint(context.Background()); checkpointErr != nil {
			return nil, checkpointErr
		}
		return nil, nil
	}); err != nil {
		t.Fatalf("rejected Promise escaped through Runtime owner request: %v", err)
	}
	if got := len(session.eventLoop.unhandledPromiseRejections); got != 1 {
		t.Fatalf("unhandled rejection records = %d, want 1", got)
	}
	if got := len(session.eventLoop.reportedErrors); got != 1 {
		t.Fatalf("isolated host callback errors = %d, want 1", got)
	}
	if !strings.Contains(session.eventLoop.reportedErrors[0].Error(), "host rejection handler panicked: host rejection callback failure") {
		t.Fatalf("isolated host callback error = %v", session.eventLoop.reportedErrors[0])
	}
}

func TestParserScriptSessionBoundsUnhandledPromiseHandlerPanicDiagnostics(t *testing.T) {
	page := newInitializedPipelineTestPage(t, http.DefaultClient, "parser-promise-diagnostics-test")
	page.pipeline.fetcher = &recordingScriptFetcher{}
	page.unhandledPromiseRejectionHandler = func(any) {
		panic("repeated host rejection callback failure")
	}
	baseURL, err := url.Parse("https://example.test/index.html")
	if err != nil {
		t.Fatalf("parse base URL: %v", err)
	}
	session, err := page.newParserScriptExecutionSession(newDocument(), baseURL, 1004)
	if err != nil {
		t.Fatalf("create parser script session: %v", err)
	}
	defer session.owner.close()

	// Simulate an almost-full diagnostics buffer so two callback panics
	// exercise both the final retained slot and the dropped-error counter.
	session.eventLoop.reportedErrors = make([]error, maxReportedMicrotaskErrors-1)
	for i := range session.eventLoop.reportedErrors {
		session.eventLoop.reportedErrors[i] = errors.New("prior diagnostic")
	}
	if _, err := session.owner.do(context.Background(), func(runtime *headlessjs.Runtime) (any, error) {
		_, runErr := runtime.RunString(`
			Promise.reject("first callback panic");
			Promise.reject("second callback panic");
		`)
		if runErr != nil {
			return nil, runErr
		}
		if checkpointErr := session.eventLoop.performMicrotaskCheckpoint(context.Background()); checkpointErr != nil {
			return nil, checkpointErr
		}
		return nil, nil
	}); err != nil {
		t.Fatalf("rejected Promises escaped through Runtime owner request: %v", err)
	}
	if got := len(session.eventLoop.reportedErrors); got != maxReportedMicrotaskErrors {
		t.Fatalf("retained diagnostics = %d, want cap %d", got, maxReportedMicrotaskErrors)
	}
	if got := session.eventLoop.droppedReportedErrors; got != 1 {
		t.Fatalf("dropped callback panic diagnostics = %d, want 1", got)
	}
}

func TestBrowserEventLoopCloseReleasesRetainedRuntimeState(t *testing.T) {
	loop := &browserEventLoop{
		tasks: []func(context.Context) error{func(context.Context) error { return nil }},
		microtasks: []func(context.Context) error{func(context.Context) error { return nil }},
		runRuntimeJobs: func() {},
		reportedErrors: []error{context.Canceled},
		pendingPromiseRejections: map[*headlessjs.Promise]headlessjs.Value{nil: headlessjs.Undefined()},
		pendingPromiseRejectionOrder: []*headlessjs.Promise{nil},
		pendingHandledPromiseRejections: []browserPromiseRejection{{Reason: headlessjs.Undefined()}},
		reportedPromiseRejections: map[*headlessjs.Promise]headlessjs.Value{nil: headlessjs.Undefined()},
		handledPromiseSet: map[*headlessjs.Promise]struct{}{nil: {}},
		unhandledPromiseRejections: []browserPromiseRejection{{Reason: headlessjs.Undefined()}},
		handledPromiseRejections: []browserPromiseRejection{{Reason: headlessjs.Undefined()}},
		dispatchPromiseRejection: func(string, browserPromiseRejection) bool { return false },
		reportUnhandledPromiseRejection: func(browserPromiseRejection) {},
	}
	loop.close()
	if !loop.closed {
		t.Fatal("event loop was not marked closed")
	}
	if loop.tasks != nil || loop.microtasks != nil || loop.runRuntimeJobs != nil {
		t.Fatal("event-loop task queues or Runtime callback were retained")
	}
	if loop.reportedErrors != nil {
		t.Fatal("reported error diagnostics were retained")
	}
	if loop.pendingPromiseRejections != nil || loop.pendingPromiseRejectionOrder != nil ||
		loop.pendingHandledPromiseRejections != nil || loop.reportedPromiseRejections != nil ||
		loop.handledPromiseSet != nil || loop.unhandledPromiseRejections != nil ||
		loop.handledPromiseRejections != nil {
		t.Fatal("Promise lifecycle state was retained after close")
	}
	if loop.dispatchPromiseRejection != nil || loop.reportUnhandledPromiseRejection != nil {
		t.Fatal("Promise event callbacks were retained after close")
	}
	if err := loop.enqueueTask(func(context.Context) error { return nil }); err == nil {
		t.Fatal("closed event loop accepted a new task")
	}
	if err := loop.enqueueMicrotask(func(context.Context) error { return nil }); err == nil {
		t.Fatal("closed event loop accepted a new microtask")
	}
}


func TestPageRuntimeOwnerShutdownDrainsPendingHostCompletions(t *testing.T) {
	started := make(chan struct{})
	owner, err := newPageRuntimeOwnerForGeneration(context.Background(), 55, nil)
	if err != nil {
		t.Fatalf("create Runtime owner: %v", err)
	}
	if err := owner.enqueueHostCompletion(pageRuntimeHostCompletion{
		generation: 55,
		id: 1,
		kind: "blocking-shutdown",
		apply: func(runtime *headlessjs.Runtime, _ any, _ error) {
			close(started)
			_, _ = runtime.RunString("while (true) {}")
		},
	}); err != nil {
		t.Fatalf("enqueue blocking completion: %v", err)
	}
	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("owner did not start blocking completion")
	}

	var applied atomic.Int32
	var producers sync.WaitGroup
	var enqueueErrors atomic.Int32
	for i := uint64(2); i <= 65; i++ {
		producers.Add(1)
		go func(id uint64) {
			defer producers.Done()
			err := owner.enqueueHostCompletion(pageRuntimeHostCompletion{
				generation: 55,
				id: id,
				kind: "pending-shutdown",
				data: &struct{ value int }{value: int(id)},
				apply: func(*headlessjs.Runtime, any, error) { applied.Add(1) },
			})
			if err != nil && !errors.Is(err, errPageRuntimeOwnerCompletionQueueFull) &&
				!errors.Is(err, errPageRuntimeOwnerClosed) {
				t.Errorf("enqueue pending completion %d: %v", id, err)
			}
			if errors.Is(err, errPageRuntimeOwnerCompletionQueueFull) {
				enqueueErrors.Add(1)
			}
		}(i)
	}
	producers.Wait()
	owner.close()

	if got := len(owner.completions); got != 0 {
		t.Fatalf("pending host completions after shutdown = %d, want 0", got)
	}
	owner.completionMu.Lock()
	closed := owner.completionsClosed
	owner.completionMu.Unlock()
	if !closed {
		t.Fatal("host completion queue was not marked closed")
	}
	if got := applied.Load(); got != 0 {
		t.Fatalf("pending completions applied during shutdown = %d, want 0", got)
	}
	if err := owner.enqueueHostCompletion(pageRuntimeHostCompletion{
		generation: 55, id: 100, kind: "after-shutdown",
		apply: func(*headlessjs.Runtime, any, error) {},
	}); !errors.Is(err, errPageRuntimeOwnerClosed) {
		t.Fatalf("enqueue after shutdown error = %v, want owner-closed", err)
	}
}


func TestFetchResourceBatchRejectsCancellationDuringCapabilityCheck(t *testing.T) {
	base, err := url.Parse("https://example.test")
	if err != nil {
		t.Fatal(err)
	}
	baseFetcher := &concurrentScriptTestFetcher{fetchStarted: make(chan struct{})}
	fetcher := &gatedConcurrentScriptTestFetcher{
		concurrentScriptTestFetcher: baseFetcher,
		supportsEntered: make(chan struct{}),
		supportsRelease: make(chan struct{}),
	}
	requests := []ResourceRequest{
		{URL: &url.URL{Scheme: base.Scheme, Host: base.Host, Path: "/one.png"}, Kind: ResourceKindImage},
		{URL: &url.URL{Scheme: base.Scheme, Host: base.Host, Path: "/two.png"}, Kind: ResourceKindImage},
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	batchDone := make(chan []resourceFetchResult, 1)
	go func() {
		batchDone <- fetchResourceBatch(ctx, fetcher, requests, 1024, NewResourceBudget(1024))
	}()
	select {
	case <-fetcher.supportsEntered:
	case <-time.After(time.Second):
		close(fetcher.supportsRelease)
		t.Fatal("batch did not reach concurrent-fetch capability check")
	}
	cancel()
	close(fetcher.supportsRelease)
	var results []resourceFetchResult
	select {
	case results = <-batchDone:
	case <-time.After(time.Second):
		t.Fatal("batch did not return after capability check was released")
	}
	if len(results) != len(requests) {
		t.Fatalf("result count = %d, want %d", len(results), len(requests))
	}
	for i, result := range results {
		if !errors.Is(result.err, context.Canceled) {
			t.Errorf("result %d error = %v, want context.Canceled", i, result.err)
		}
		if result.response != nil {
			t.Errorf("result %d unexpectedly returned a response: %#v", i, result.response)
		}
	}
	select {
	case <-baseFetcher.fetchStarted:
		t.Fatal("network fetch started after cancellation during capability negotiation")
	default:
	}
	baseFetcher.mu.Lock()
	startedPaths := append([]string(nil), baseFetcher.fetchStartedPaths...)
	active := baseFetcher.active
	baseFetcher.mu.Unlock()
	if len(startedPaths) != 0 || active != 0 {
		t.Fatalf("fetcher started work after cancellation: paths=%v active=%d", startedPaths, active)
	}
}

func TestFetchResourceBatchDiscardsLateResponsesAfterCancellation(t *testing.T) {
	for _, paths := range [][]string{{"/single.png"}, {"/one.png", "/two.png"}} {
		t.Run(fmt.Sprintf("%d requests", len(paths)), func(t *testing.T) {
			base, err := url.Parse("https://example.test")
			if err != nil {
				t.Fatal(err)
			}
			requests := make([]ResourceRequest, len(paths))
			ignoreCancellation := make(map[string]bool, len(paths))
			for i, path := range paths {
				requests[i] = ResourceRequest{
					URL: &url.URL{Scheme: base.Scheme, Host: base.Host, Path: path},
					Kind: ResourceKindImage,
				}
				ignoreCancellation[path] = true
			}
			release := make(chan struct{})
			defer func() {
				select {
				case <-release:
				default:
					close(release)
				}
			}()
			fetcher := &concurrentScriptTestFetcher{
				fetchRelease: release,
				ignoreCancellation: ignoreCancellation,
			}
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			batchDone := make(chan []resourceFetchResult, 1)
			go func() {
				batchDone <- fetchResourceBatch(ctx, fetcher, requests, 1024, NewResourceBudget(1024))
			}()
			deadline := time.Now().Add(time.Second)
			for {
				fetcher.mu.Lock()
				active := fetcher.active
				fetcher.mu.Unlock()
				if active == len(requests) {
					break
				}
				if time.Now().After(deadline) {
					t.Fatalf("active fetches = %d, want %d", active, len(requests))
				}
				time.Sleep(time.Millisecond)
			}
			cancel()
			close(release)
			var results []resourceFetchResult
			select {
			case results = <-batchDone:
			case <-time.After(time.Second):
				t.Fatal("batch did not finish after late fetches were released")
			}
			if len(results) != len(requests) {
				t.Fatalf("result count = %d, want %d", len(results), len(requests))
			}
			for i, result := range results {
				if !errors.Is(result.err, context.Canceled) {
					t.Errorf("result %d error = %v, want context.Canceled", i, result.err)
				}
				if result.response != nil {
					t.Errorf("result %d exposed a late response: %#v", i, result.response)
				}
			}
		})
	}
}

func TestFetchResourceBatchSkipsConcurrencyNegotiationForSingleRequest(t *testing.T) {
	base, err := url.Parse("https://example.test")
	if err != nil {
		t.Fatal(err)
	}
	fetcher := &concurrentScriptTestFetcher{
		bodies: map[string][]byte{"/only.png": []byte("image")},
	}
	requests := []ResourceRequest{{
		URL: &url.URL{Scheme: base.Scheme, Host: base.Host, Path: "/only.png"},
		Kind: ResourceKindImage,
	}}
	results := fetchResourceBatch(context.Background(), fetcher, requests, 1024, NewResourceBudget(1024))
	if len(results) != 1 || results[0].err != nil || results[0].response == nil {
		t.Fatalf("single-request result = %#v, want one successful response", results)
	}
	fetcher.mu.Lock()
	supportsCalls := fetcher.supportsCalls
	fetchStarted := append([]string(nil), fetcher.fetchStartedPaths...)
	active := fetcher.active
	fetcher.mu.Unlock()
	if supportsCalls != 0 {
		t.Fatalf("concurrent-fetch capability checks = %d, want 0 for a single request", supportsCalls)
	}
	if len(fetchStarted) != 1 || fetchStarted[0] != "/only.png" || active != 0 {
		t.Fatalf("single-request fetches = %v, active = %d; want exactly one completed fetch", fetchStarted, active)
	}
}

func TestFetchResourceBatchUsesBoundedConcurrencyAndPreservesOrder(t *testing.T) {
	base, err := url.Parse("https://example.test")
	if err != nil { t.Fatal(err) }
	requests := make([]ResourceRequest, 9)
	delays := make(map[string]time.Duration, len(requests))
	for i := range requests {
		path := fmt.Sprintf("/image-%02d.png", i)
		requests[i] = ResourceRequest{
			URL: &url.URL{Scheme: base.Scheme, Host: base.Host, Path: path},
			Kind: ResourceKindImage, Order: i,
		}
		delays[path] = 25 * time.Millisecond
	}
	fetcher := &concurrentScriptTestFetcher{delays: delays}
	results := fetchResourceBatch(context.Background(), fetcher, requests, 1024, NewResourceBudget(1<<20))
	fetcher.mu.Lock()
	maxActive := fetcher.maxActive
	fetcher.mu.Unlock()
	if maxActive < 2 {
		t.Fatalf("maximum concurrent fetches = %d, want more than one", maxActive)
	}
	if maxActive > maxConcurrentSubresourceFetches {
		t.Fatalf("maximum concurrent fetches = %d, limit = %d", maxActive, maxConcurrentSubresourceFetches)
	}
	for i, result := range results {
		if result.err != nil { t.Fatalf("fetch result %d: %v", i, result.err) }
		if result.response == nil { t.Fatalf("fetch result %d is nil", i) }
		if got, want := result.response.Request.URL.Path, requests[i].URL.Path; got != want {
			t.Fatalf("result[%d] URL = %q, want %q", i, got, want)
		}
		if got, want := result.response.Request.Order, i; got != want {
			t.Fatalf("result[%d] order = %d, want %d", i, got, want)
		}
	}
}


func TestFetchResourceBatchPreservesSlotsWhenSomeConcurrentFetchesFail(t *testing.T) {
	baseURL, err := url.Parse("https://example.test")
	if err != nil { t.Fatal(err) }
	requests := []ResourceRequest{
		{URL: &url.URL{Scheme: baseURL.Scheme, Host: baseURL.Host, Path: "/slow.js"}, Kind: ResourceKindClassicScript},
		{URL: &url.URL{Scheme: baseURL.Scheme, Host: baseURL.Host, Path: "/failed.js"}, Kind: ResourceKindClassicScript},
		{URL: &url.URL{Scheme: baseURL.Scheme, Host: baseURL.Host, Path: "/fast.js"}, Kind: ResourceKindClassicScript},
	}
	expectedFailure := errors.New("intentional concurrent fetch failure")
	fetcher := &concurrentScriptTestFetcher{
		delays: map[string]time.Duration{
			"/slow.js": 30 * time.Millisecond,
			"/fast.js": time.Millisecond,
		},
		failures: map[string]error{"/failed.js": expectedFailure},
		bodies: map[string][]byte{
			"/slow.js": []byte("slow"),
			"/fast.js": []byte("fast"),
		},
	}
	budget := NewResourceBudget(64)
	results := fetchResourceBatch(context.Background(), fetcher, requests, 16, budget)
	if len(results) != len(requests) { t.Fatalf("result count = %d, want %d", len(results), len(requests)) }
	if results[0].err != nil || results[0].response == nil || string(results[0].response.Body) != "slow" {
		t.Fatalf("slow result = (%#v, %v), want successful slow response", results[0].response, results[0].err)
	}
	if !errors.Is(results[1].err, expectedFailure) || results[1].response != nil {
		t.Fatalf("failed result = (%#v, %v), want the configured error and nil response", results[1].response, results[1].err)
	}
	if results[2].err != nil || results[2].response == nil || string(results[2].response.Body) != "fast" {
		t.Fatalf("fast result = (%#v, %v), want successful fast response", results[2].response, results[2].err)
	}
	for i, want := range []string{"/slow.js", "/fast.js"} {
		index := i
		if i == 1 { index = 2 }
		if got := results[index].response.Request.URL.Path; got != want {
			t.Errorf("result[%d] request path = %q, want %q", index, got, want)
		}
	}
	if got := budget.Used(); got != int64(len("slow")+len("fast")) {
		t.Errorf("budget used = %d, want %d", got, len("slow")+len("fast"))
	}
	fetcher.mu.Lock()
	active := fetcher.active
	fetcher.mu.Unlock()
	if active != 0 { t.Errorf("active fetches after batch = %d, want 0", active) }
}



func TestFetchResourceBatchCancellationDiscardsCompletedResultsAndCancelsPending(t *testing.T) {
	base, err := url.Parse("https://example.test")
	if err != nil { t.Fatal(err) }
	requests := []ResourceRequest{
		{URL: &url.URL{Scheme: base.Scheme, Host: base.Host, Path: "/completed.js"}, Kind: ResourceKindClassicScript},
		{URL: &url.URL{Scheme: base.Scheme, Host: base.Host, Path: "/pending-one.js"}, Kind: ResourceKindClassicScript},
		{URL: &url.URL{Scheme: base.Scheme, Host: base.Host, Path: "/pending-two.js"}, Kind: ResourceKindClassicScript},
		{URL: &url.URL{Scheme: base.Scheme, Host: base.Host, Path: "/pending-three.js"}, Kind: ResourceKindClassicScript},
		{URL: &url.URL{Scheme: base.Scheme, Host: base.Host, Path: "/queued.js"}, Kind: ResourceKindClassicScript},
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	completed := make(chan string, len(requests))
	fetcher := &concurrentScriptTestFetcher{
		delays: map[string]time.Duration{
			"/completed.js": time.Millisecond,
			"/pending-one.js": time.Hour,
			"/pending-two.js": time.Hour,
			"/pending-three.js": time.Hour,
			"/queued.js": time.Hour,
		},
		bodies: map[string][]byte{"/completed.js": []byte("done")},
		fetchCompleted: completed,
	}
	budget := NewResourceBudget(64)
	batchDone := make(chan []resourceFetchResult, 1)
	go func() { batchDone <- fetchResourceBatch(ctx, fetcher, requests, 16, budget) }()

	select {
	case path := <-completed:
		if path != "/completed.js" { cancel(); t.Fatalf("first completed path = %q, want /completed.js", path) }
	case <-time.After(time.Second):
		cancel()
		t.Fatal("successful request did not complete before cancellation")
	}
	cancel()

	var results []resourceFetchResult
	select {
	case results = <-batchDone:
	case <-time.After(time.Second):
		t.Fatal("batch did not drain workers after cancellation")
	}
	if len(results) != len(requests) { t.Fatalf("result count = %d, want %d", len(results), len(requests)) }
	for i, result := range results {
		if !errors.Is(result.err, context.Canceled) {
			t.Errorf("result %d error = %v, want context.Canceled", i, result.err)
		}
		if result.response != nil {
			t.Errorf("result %d exposed a response after batch cancellation: %#v", i, result.response)
		}
	}
	if got := budget.Used(); got != int64(len("done")) {
		t.Errorf("budget used after cancellation = %d, want %d", got, len("done"))
	}
	fetcher.mu.Lock()
	active := fetcher.active
	fetcher.mu.Unlock()
	if active != 0 { t.Errorf("active fetches after canceled batch = %d, want 0", active) }
}



type emptyResponseResourceFetcher struct {
	concurrent bool
}

func (f *emptyResponseResourceFetcher) Fetch(context.Context, ResourceRequest, int64, *ResourceBudget) (*ResourceResponse, error) {
	return nil, nil
}

func (f *emptyResponseResourceFetcher) SupportsConcurrentFetch() bool { return f.concurrent }

// These named nil-able types implement ResourceFetcher so the interface boundary
// is exercised for every reflect.Kind accepted by isNilResourceFetcher.
type nilChannelResourceFetcher chan struct{}
type nilFuncResourceFetcher func()
type nilMapResourceFetcher map[string]struct{}
type nilSliceResourceFetcher []byte

func (nilChannelResourceFetcher) Fetch(context.Context, ResourceRequest, int64, *ResourceBudget) (*ResourceResponse, error) {
	panic("nil channel fetcher must not be invoked")
}

func (nilFuncResourceFetcher) Fetch(context.Context, ResourceRequest, int64, *ResourceBudget) (*ResourceResponse, error) {
	panic("nil func fetcher must not be invoked")
}

func (nilMapResourceFetcher) Fetch(context.Context, ResourceRequest, int64, *ResourceBudget) (*ResourceResponse, error) {
	panic("nil map fetcher must not be invoked")
}

func (nilSliceResourceFetcher) Fetch(context.Context, ResourceRequest, int64, *ResourceBudget) (*ResourceResponse, error) {
	panic("nil slice fetcher must not be invoked")
}

// valueResourceFetcher deliberately has a value receiver: ResourceFetcher
// implementations are not required to be pointers.
type valueResourceFetcher struct {
	calls *int
}

func (f valueResourceFetcher) Fetch(_ context.Context, request ResourceRequest, _ int64, _ *ResourceBudget) (*ResourceResponse, error) {
	*f.calls++
	return &ResourceResponse{
		Request: request,
		FinalURL: cloneURL(request.URL),
		StatusCode: http.StatusOK,
		Header: make(http.Header),
		Body: []byte("value-fetcher"),
	}, nil
}

type valueConcurrentResourceFetcher struct {
	calls *atomic.Int32
	capabilityCalls *atomic.Int32
	failures map[string]error
	budgetOverrides map[string]*ResourceBudget
}

func (f valueConcurrentResourceFetcher) SupportsConcurrentFetch() bool {
	f.capabilityCalls.Add(1)
	return true
}

func (f valueConcurrentResourceFetcher) Fetch(_ context.Context, request ResourceRequest, maxBytes int64, budget *ResourceBudget) (*ResourceResponse, error) {
	f.calls.Add(1)
	if err := f.failures[request.URL.Path]; err != nil {
		return nil, err
	}
	body := []byte(request.URL.Path)
	if maxBytes <= 0 || int64(len(body)) > maxBytes {
		return nil, errResourceBudgetExceeded
	}
	if override := f.budgetOverrides[request.URL.Path]; override != nil {
		budget = override
	}
	if !budget.Reserve(int64(len(body))) {
		return nil, errResourceBudgetExceeded
	}
	return &ResourceResponse{
		Request: request,
		FinalURL: cloneURL(request.URL),
		StatusCode: http.StatusOK,
		Header: make(http.Header),
		Body: body,
	}, nil
}

type valueLateConcurrentResourceFetcher struct {
	started chan<- struct{}
	release <-chan struct{}
}

func (valueLateConcurrentResourceFetcher) SupportsConcurrentFetch() bool { return true }

func (f valueLateConcurrentResourceFetcher) Fetch(_ context.Context, request ResourceRequest, _ int64, _ *ResourceBudget) (*ResourceResponse, error) {
	f.started <- struct{}{}
	<-f.release // Deliberately return after cancellation to exercise batch cleanup.
	return &ResourceResponse{
		Request: request,
		FinalURL: cloneURL(request.URL),
		StatusCode: http.StatusOK,
		Header: make(http.Header),
		Body: []byte("late-value-response"),
	}, nil
}

func TestFetchResourceBatchDiscardsLateValueFetcherResponsesAfterCancellation(t *testing.T) {
	requests := []ResourceRequest{
		{URL: &url.URL{Scheme: "https", Host: "example.test", Path: "/late-one"}, Kind: ResourceKindImage},
		{URL: &url.URL{Scheme: "https", Host: "example.test", Path: "/late-two"}, Kind: ResourceKindImage},
	}
	started := make(chan struct{}, len(requests))
	release := make(chan struct{})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	fetcher := valueLateConcurrentResourceFetcher{started: started, release: release}
	batchDone := make(chan []resourceFetchResult, 1)
	go func() {
		batchDone <- fetchResourceBatch(ctx, fetcher, requests, 1024, NewResourceBudget(1024))
	}()

	for range requests {
		select {
		case <-started:
		case <-time.After(time.Second):
			cancel()
			close(release)
			t.Fatal("value fetcher did not start every request")
		}
	}
	cancel()
	close(release)

	var results []resourceFetchResult
	select {
	case results = <-batchDone:
	case <-time.After(time.Second):
		t.Fatal("batch did not finish after late value-fetcher responses were released")
	}
	if len(results) != len(requests) {
		t.Fatalf("result count = %d, want %d", len(results), len(requests))
	}
	for i, result := range results {
		if !errors.Is(result.err, context.Canceled) {
			t.Errorf("result %d error = %v, want context.Canceled", i, result.err)
		}
		if result.response != nil {
			t.Errorf("result %d exposed a late value-fetcher response: %#v", i, result.response)
		}
	}
}

func TestFetchResourceBatchPreservesNestedBudgetAccountingForValueConcurrentFetcher(t *testing.T) {
	requests := []ResourceRequest{
		{URL: &url.URL{Scheme: "https", Host: "example.test", Path: "/first"}, Kind: ResourceKindImage},
		{URL: &url.URL{Scheme: "https", Host: "example.test", Path: "/second"}, Kind: ResourceKindImage},
	}
	parent := NewResourceBudget(int64(len("/first")))
	firstChild := newChildResourceBudget(1024, parent)
	secondChild := newChildResourceBudget(1024, parent)
	var calls, capabilityCalls atomic.Int32
	fetcher := valueConcurrentResourceFetcher{
		calls: &calls,
		capabilityCalls: &capabilityCalls,
		budgetOverrides: map[string]*ResourceBudget{
			"/first": firstChild,
			"/second": secondChild,
		},
	}
	results := fetchResourceBatch(context.Background(), fetcher, requests, 1024, parent)
	if got := calls.Load(); got != int32(len(requests)) {
		t.Errorf("fetch calls = %d, want %d", got, len(requests))
	}
	if got := capabilityCalls.Load(); got != 1 {
		t.Errorf("concurrent capability checks = %d, want 1", got)
	}
	if len(results) != len(requests) {
		t.Fatalf("result count = %d, want %d", len(results), len(requests))
	}
	successes, failures := 0, 0
	for i, result := range results {
		if result.err != nil {
			failures++
			if !errors.Is(result.err, errResourceBudgetExceeded) {
				t.Errorf("result %d error = %v, want resource-budget error", i, result.err)
			}
			if result.response != nil {
				t.Errorf("rejected result %d returned response: %#v", i, result.response)
			}
			continue
		}
		successes++
		if result.response == nil {
			t.Errorf("successful result %d has nil response", i)
			continue
		}
		if got, want := string(result.response.Body), requests[i].URL.Path; got != want {
			t.Errorf("successful result %d body = %q, want %q", i, got, want)
		}
	}
	if successes != 1 || failures != 1 {
		t.Errorf("successes = %d, failures = %d, want one of each", successes, failures)
	}
	firstUsed, secondUsed := firstChild.Used(), secondChild.Used()
	if (firstUsed == 0) == (secondUsed == 0) {
		t.Errorf("child budget usage = %d/%d, want exactly one admitted child", firstUsed, secondUsed)
	}
	if got, want := firstUsed+secondUsed, int64(len("/first")); got != want {
		t.Errorf("sum of child usage = %d, want %d", got, want)
	}
	if got, want := parent.Used(), int64(len("/first")); got != want {
		t.Errorf("parent budget used = %d, want %d", got, want)
	}
}

func TestResourceBudgetConcurrentReservationsAcrossDifferentDepthsShareRoot(t *testing.T) {
	const (
		rootLimit      = int64(113)
		workersPerPath = 128
	)
	root := NewResourceBudget(rootLimit)
	shallowBranch := newChildResourceBudget(rootLimit, root)
	shallowLeaf := newChildResourceBudget(rootLimit, shallowBranch)
	deepBranch := newChildResourceBudget(rootLimit, root)
	deepIntermediate := newChildResourceBudget(rootLimit, deepBranch)
	deepLeaf := newChildResourceBudget(rootLimit, deepIntermediate)

	start := make(chan struct{})
	var wg sync.WaitGroup
	var directAccepted atomic.Int64
	var shallowAccepted atomic.Int64
	var deepAccepted atomic.Int64
	reserveConcurrently := func(budget *ResourceBudget, accepted *atomic.Int64) {
		defer wg.Done()
		<-start
		if budget.Reserve(1) {
			accepted.Add(1)
		}
	}
	for i := 0; i < workersPerPath; i++ {
		wg.Add(3)
		go reserveConcurrently(root, &directAccepted)
		go reserveConcurrently(shallowLeaf, &shallowAccepted)
		go reserveConcurrently(deepLeaf, &deepAccepted)
	}
	close(start)
	wg.Wait()

	direct := directAccepted.Load()
	shallow := shallowAccepted.Load()
	deep := deepAccepted.Load()
	if total := direct + shallow + deep; total != rootLimit {
		t.Fatalf("accepted reservations across paths = %d (direct=%d shallow=%d deep=%d), want shared root limit %d", total, direct, shallow, deep, rootLimit)
	}
	if got := shallowLeaf.Used(); got != shallow || shallowBranch.Used() != shallow {
		t.Errorf("shallow path accounting leaf/branch/accepted = %d/%d/%d", got, shallowBranch.Used(), shallow)
	}
	if got := deepLeaf.Used(); got != deep || deepIntermediate.Used() != deep || deepBranch.Used() != deep {
		t.Errorf("deep path accounting leaf/intermediate/branch/accepted = %d/%d/%d/%d", got, deepIntermediate.Used(), deepBranch.Used(), deep)
	}
	if got := root.Used(); got != rootLimit {
		t.Errorf("root usage = %d, want %d", got, rootLimit)
	}
	if root.Reserve(1) || shallowLeaf.Reserve(1) || deepLeaf.Reserve(1) {
		t.Fatal("a path accepted a reservation after the shared root budget was exhausted")
	}
	if got := root.Used(); got != rootLimit {
		t.Errorf("root usage changed after rejected reservations = %d, want %d", got, rootLimit)
	}
}

func TestResourceBudgetConcurrentSiblingLocalExhaustionPreservesSharedCapacity(t *testing.T) {
	const (
		rootLimit = int64(100)
		narrowLimit = int64(10)
		wideLimit = int64(90)
		narrowWorkers = 40
		wideWorkers = 120
	)
	root := NewResourceBudget(rootLimit)
	narrowBranch := newChildResourceBudget(narrowLimit, root)
	wideBranch := newChildResourceBudget(wideLimit, root)
	narrowLeaf := newChildResourceBudget(narrowLimit, narrowBranch)
	wideLeaf := newChildResourceBudget(wideLimit, wideBranch)

	start := make(chan struct{})
	var wg sync.WaitGroup
	var narrowAccepted atomic.Int64
	var wideAccepted atomic.Int64
	for i := 0; i < narrowWorkers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			if narrowLeaf.Reserve(1) {
				narrowAccepted.Add(1)
			}
		}()
	}
	for i := 0; i < wideWorkers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			if wideLeaf.Reserve(1) {
				wideAccepted.Add(1)
			}
		}()
	}
	close(start)
	wg.Wait()

	if got := narrowAccepted.Load(); got != narrowLimit {
		t.Errorf("narrow branch accepted = %d, want its local limit %d", got, narrowLimit)
	}
	if got := wideAccepted.Load(); got != wideLimit {
		t.Errorf("wide branch accepted = %d, want remaining shared capacity %d", got, wideLimit)
	}
	if got := narrowLeaf.Used(); got != narrowBranch.Used() || got != narrowLimit {
		t.Errorf("narrow branch leaf/intermediate usage = %d/%d, want %d", narrowLeaf.Used(), narrowBranch.Used(), narrowLimit)
	}
	if got := wideLeaf.Used(); got != wideBranch.Used() || got != wideLimit {
		t.Errorf("wide branch leaf/intermediate usage = %d/%d, want %d", wideLeaf.Used(), wideBranch.Used(), wideLimit)
	}
	if got := root.Used(); got != rootLimit {
		t.Errorf("root usage = %d, want %d", got, rootLimit)
	}
	if narrowLeaf.Reserve(1) || narrowBranch.Reserve(1) {
		t.Fatal("narrow branch accepted a reservation after reaching its local limit")
	}
	if wideLeaf.Reserve(1) || wideBranch.Reserve(1) || root.Reserve(1) {
		t.Fatal("a budget accepted a reservation after the shared root limit was exhausted")
	}
	if got := root.Used(); got != rootLimit {
		t.Errorf("root usage changed after rejected boundary reservations = %d, want %d", got, rootLimit)
	}
}

func TestResourceBudgetConcurrentVariableSizeReservationsKeepHierarchyAccounting(t *testing.T) {
	const (
		rootLimit = int64(101)
		branchLimit = int64(73)
		workersPerBranch = 256
	)
	root := NewResourceBudget(rootLimit)
	branches := []*ResourceBudget{
		newChildResourceBudget(branchLimit, root),
		newChildResourceBudget(branchLimit, root),
	}
	leaves := []*ResourceBudget{
		newChildResourceBudget(branchLimit, branches[0]),
		newChildResourceBudget(branchLimit, branches[1]),
	}
	var acceptedBytes [2]atomic.Int64
	var acceptedRequests [2]atomic.Int64
	for branch, leaf := range leaves {
		if !leaf.Reserve(1) {
			t.Fatalf("could not establish initial reservation for branch %d", branch)
		}
		acceptedBytes[branch].Store(1)
		acceptedRequests[branch].Store(1)
	}
	start := make(chan struct{})
	var wg sync.WaitGroup
	for branch := range leaves {
		for worker := 0; worker < workersPerBranch; worker++ {
			size := int64(worker%7 + 1)
			wg.Add(1)
			go func(index int, n int64) {
				defer wg.Done()
				<-start
				if leaves[index].Reserve(n) {
					acceptedBytes[index].Add(n)
					acceptedRequests[index].Add(1)
				}
			}(branch, size)
		}
	}
	close(start)
	wg.Wait()

	var totalAccepted int64
	var totalRequests int64
	for i := range leaves {
		leafUsage := leaves[i].Used()
		branchUsage := branches[i].Used()
		if got := acceptedBytes[i].Load(); leafUsage != got {
			t.Errorf("branch %d leaf usage = %d, accepted bytes = %d", i, leafUsage, got)
		}
		if leafUsage != branchUsage {
			t.Errorf("branch %d leaf usage = %d, intermediate usage = %d", i, leafUsage, branchUsage)
		}
		if leafUsage > branchLimit {
			t.Errorf("branch %d usage = %d, exceeds local limit %d", i, leafUsage, branchLimit)
		}
		if acceptedRequests[i].Load() == 0 {
			t.Errorf("branch %d accepted no reservations", i)
		}
		totalAccepted += leafUsage
		totalRequests += acceptedRequests[i].Load()
	}
	if totalAccepted != root.Used() {
		t.Errorf("combined branch usage = %d, root usage = %d", totalAccepted, root.Used())
	}
	if got := root.Used(); got > rootLimit {
		t.Errorf("root usage = %d, exceeds limit %d", got, rootLimit)
	}
	if totalRequests >= int64(2*workersPerBranch) {
		t.Errorf("all %d requests were accepted despite aggregate and branch limits", totalRequests)
	}

	rootBefore := root.Used()
	branchBefore := [2]int64{branches[0].Used(), branches[1].Used()}
	leafBefore := [2]int64{leaves[0].Used(), leaves[1].Used()}
	if root.Reserve(rootLimit) {
		t.Error("root accepted an oversized reservation after contention")
	}
	for i, leaf := range leaves {
		if leaf.Reserve(branchLimit) {
			t.Errorf("branch %d accepted an oversized reservation after contention", i)
		}
	}
	if got := root.Used(); got != rootBefore {
		t.Errorf("root usage changed after rejected reservations: got %d, want %d", got, rootBefore)
	}
	for i := range leaves {
		if got := branches[i].Used(); got != branchBefore[i] {
			t.Errorf("branch %d intermediate usage changed: got %d, want %d", i, got, branchBefore[i])
		}
		if got := leaves[i].Used(); got != leafBefore[i] {
			t.Errorf("branch %d leaf usage changed: got %d, want %d", i, got, leafBefore[i])
		}
	}
}

func TestResourceBudgetConcurrentDirectAndNestedReservationsShareRootCapacity(t *testing.T) {
	const (
		rootLimit = int64(97)
		workersPerSource = 128
	)
	root := NewResourceBudget(rootLimit)
	branches := []*ResourceBudget{
		newChildResourceBudget(70, root),
		newChildResourceBudget(70, root),
	}
	leaves := []*ResourceBudget{
		newChildResourceBudget(70, branches[0]),
		newChildResourceBudget(70, branches[1]),
	}

	start := make(chan struct{})
	var wg sync.WaitGroup
	var directAccepted atomic.Int64
	var nestedAccepted [2]atomic.Int64
	for i := 0; i < workersPerSource; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			if root.Reserve(1) {
				directAccepted.Add(1)
			}
		}()
		for branch := range leaves {
			wg.Add(1)
			go func(index int) {
				defer wg.Done()
				<-start
				if leaves[index].Reserve(1) {
					nestedAccepted[index].Add(1)
				}
			}(branch)
		}
	}
	close(start)
	wg.Wait()

	var nestedTotal int64
	for i := range leaves {
		accepted := nestedAccepted[i].Load()
		leafUsage := leaves[i].Used()
		branchUsage := branches[i].Used()
		if accepted != leafUsage {
			t.Errorf("branch %d accepted nested reservations = %d, leaf usage = %d", i, accepted, leafUsage)
		}
		if leafUsage != branchUsage {
			t.Errorf("branch %d leaf usage = %d, intermediate usage = %d", i, leafUsage, branchUsage)
		}
		if leafUsage > 70 {
			t.Errorf("branch %d usage = %d, exceeds local limit 70", i, leafUsage)
		}
		nestedTotal += leafUsage
	}
	if got := root.Used(); got != rootLimit {
		t.Errorf("root usage = %d, want exactly %d", got, rootLimit)
	}
	if got := directAccepted.Load() + nestedTotal; got != rootLimit {
		t.Errorf("direct plus nested accepted reservations = %d, want root capacity %d", got, rootLimit)
	}
	if directAccepted.Load() > rootLimit {
		t.Errorf("direct accepted reservations = %d, exceeds root capacity %d", directAccepted.Load(), rootLimit)
	}
	if root.Reserve(1) {
		t.Fatal("root accepted a direct reservation after mixed direct/nested exhaustion")
	}
	for i, leaf := range leaves {
		if leaf.Reserve(1) {
			t.Errorf("branch %d accepted a nested reservation after mixed direct/nested exhaustion", i)
		}
	}
	if got := root.Used(); got != rootLimit {
		t.Errorf("root usage changed after rejected boundary reservations = %d, want %d", got, rootLimit)
	}
}

func TestResourceBudgetConcurrentPositiveAndZeroReservationsStayConsistent(t *testing.T) {
	const (
		limit   = int64(64)
		workers = 256
	)
	root := NewResourceBudget(limit)
	group := newChildResourceBudget(limit, root)
	leaves := []*ResourceBudget{
		newChildResourceBudget(limit, group),
		newChildResourceBudget(limit, group),
	}

	start := make(chan struct{})
	var wg sync.WaitGroup
	var positiveAccepted atomic.Int64
	var zeroAccepted atomic.Int64
	for i := 0; i < workers; i++ {
		leaf := leaves[i%len(leaves)]
		wg.Add(1)
		go func(budget *ResourceBudget) {
			defer wg.Done()
			<-start
			if budget.Reserve(0) {
				zeroAccepted.Add(1)
			}
			if budget.Reserve(1) {
				positiveAccepted.Add(1)
			}
		}(leaf)
	}
	close(start)
	wg.Wait()

	if got := zeroAccepted.Load(); got != workers {
		t.Errorf("accepted zero-byte reservations = %d, want %d", got, workers)
	}
	if got := positiveAccepted.Load(); got != limit {
		t.Errorf("accepted positive reservations = %d, want shared limit %d", got, limit)
	}
	var leafUsage int64
	var leafUsageBefore [2]int64
	for i, leaf := range leaves {
		used := leaf.Used()
		if used > limit {
			t.Errorf("leaf %d usage = %d, exceeds limit %d", i, used, limit)
		}
		leafUsageBefore[i] = used
		leafUsage += used
	}
	if leafUsage != limit {
		t.Errorf("combined leaf usage = %d, want %d", leafUsage, limit)
	}
	if got := group.Used(); got != limit {
		t.Errorf("group usage = %d, want %d", got, limit)
	}
	if got := root.Used(); got != limit {
		t.Errorf("root usage = %d, want %d", got, limit)
	}

	// Once the shared hierarchy is full, zero-byte reservations remain valid
	// no-ops while every positive reservation is rejected.
	for i, leaf := range leaves {
		if !leaf.Reserve(0) {
			t.Errorf("leaf %d rejected zero-byte reservation after exhaustion", i)
		}
		if leaf.Reserve(1) {
			t.Errorf("leaf %d accepted positive reservation after shared exhaustion", i)
		}
	}
	for name, budget := range map[string]*ResourceBudget{"root": root, "group": group} {
		if got := budget.Used(); got != limit {
			t.Errorf("%s usage after final boundary checks = %d, want %d", name, got, limit)
		}
	}
	for i, leaf := range leaves {
		if got := leaf.Used(); got != leafUsageBefore[i] {
			t.Errorf("leaf %d usage after final boundary checks = %d, want unchanged %d", i, got, leafUsageBefore[i])
		}
	}
}

func TestResourceBudgetZeroByteReservationAtExhaustedNestedLimits(t *testing.T) {
	t.Run("leaf limit exhausted while ancestors have capacity", func(t *testing.T) {
		root := NewResourceBudget(12)
		parent := newChildResourceBudget(8, root)
		leaf := newChildResourceBudget(4, parent)
		if !leaf.Reserve(4) {
			t.Fatal("initial reservation failed")
		}
		if !leaf.Reserve(0) {
			t.Fatal("zero-byte reservation rejected at exhausted leaf limit")
		}
		for name, budget := range map[string]*ResourceBudget{
			"root": root, "parent": parent, "leaf": leaf,
		} {
			if got := budget.Used(); got != 4 {
				t.Errorf("%s usage after zero-byte reservation = %d, want 4", name, got)
			}
		}
	})

	t.Run("root and every descendant exhausted", func(t *testing.T) {
		root := NewResourceBudget(4)
		parent := newChildResourceBudget(4, root)
		leaf := newChildResourceBudget(4, parent)
		if !leaf.Reserve(4) {
			t.Fatal("initial reservation failed")
		}
		if !leaf.Reserve(0) {
			t.Fatal("zero-byte reservation rejected when every ancestor is exhausted")
		}
		for name, budget := range map[string]*ResourceBudget{
			"root": root, "parent": parent, "leaf": leaf,
		} {
			if got := budget.Used(); got != 4 {
				t.Errorf("%s usage after zero-byte reservation = %d, want 4", name, got)
			}
		}
	})
}

func TestResourceBudgetConcurrentNestedReservationsKeepEveryLevelConsistent(t *testing.T) {
	const reservation = int64(6)
	root := NewResourceBudget(reservation)
	firstParent := newChildResourceBudget(reservation, root)
	firstLeaf := newChildResourceBudget(reservation, firstParent)
	secondParent := newChildResourceBudget(reservation, root)
	secondLeaf := newChildResourceBudget(reservation, secondParent)

	start := make(chan struct{})
	results := make(chan bool, 2)
	var wg sync.WaitGroup
	for _, budget := range []*ResourceBudget{firstLeaf, secondLeaf} {
		wg.Add(1)
		go func(budget *ResourceBudget) {
			defer wg.Done()
			<-start
			results <- budget.Reserve(reservation)
		}(budget)
	}
	close(start)
	wg.Wait()
	close(results)

	successes := 0
	for reserved := range results {
		if reserved {
			successes++
		}
	}
	if successes != 1 {
		t.Fatalf("successful nested reservations = %d, want exactly 1", successes)
	}
	if got := root.Used(); got != reservation {
		t.Errorf("root budget used = %d, want %d", got, reservation)
	}

	firstUsage := firstLeaf.Used()
	secondUsage := secondLeaf.Used()
	if (firstUsage == reservation) == (secondUsage == reservation) {
		t.Errorf("leaf usage = %d/%d, want exactly one fully reserved leaf", firstUsage, secondUsage)
	}
	if firstUsage != firstParent.Used() {
		t.Errorf("first branch usage = leaf %d, parent %d; want equality", firstUsage, firstParent.Used())
	}
	if secondUsage != secondParent.Used() {
		t.Errorf("second branch usage = leaf %d, parent %d; want equality", secondUsage, secondParent.Used())
	}
	if got := firstUsage + secondUsage; got != reservation {
		t.Errorf("combined leaf usage = %d, want %d", got, reservation)
	}
}

func TestFetchResourceBatchChildLocalBudgetRejectionDoesNotConsumeParentCapacity(t *testing.T) {
	requests := []ResourceRequest{
		{URL: &url.URL{Scheme: "https", Host: "example.test", Path: "/too-large-for-child"}, Kind: ResourceKindImage},
		{URL: &url.URL{Scheme: "https", Host: "example.test", Path: "/admitted"}, Kind: ResourceKindImage},
	}
	parent := NewResourceBudget(int64(len("/admitted")))
	rejectedChild := newChildResourceBudget(1, parent)
	admittedChild := newChildResourceBudget(1024, parent)
	var calls, capabilityCalls atomic.Int32
	fetcher := valueConcurrentResourceFetcher{
		calls: &calls,
		capabilityCalls: &capabilityCalls,
		budgetOverrides: map[string]*ResourceBudget{
			"/too-large-for-child": rejectedChild,
			"/admitted": admittedChild,
		},
	}

	results := fetchResourceBatch(context.Background(), fetcher, requests, 1024, parent)
	if got := calls.Load(); got != int32(len(requests)) {
		t.Errorf("fetch calls = %d, want %d", got, len(requests))
	}
	if got := capabilityCalls.Load(); got != 1 {
		t.Errorf("concurrent capability checks = %d, want 1", got)
	}
	if len(results) != len(requests) {
		t.Fatalf("result count = %d, want %d", len(results), len(requests))
	}

	if !errors.Is(results[0].err, errResourceBudgetExceeded) {
		t.Errorf("child-limited result error = %v, want resource-budget error", results[0].err)
	}
	if results[0].response != nil {
		t.Errorf("child-limited result returned response: %#v", results[0].response)
	}
	if results[1].err != nil {
		t.Errorf("admitted sibling result error = %v, want nil", results[1].err)
	}
	if results[1].response == nil {
		t.Fatal("admitted sibling result has nil response")
	}
	if got, want := string(results[1].response.Body), "/admitted"; got != want {
		t.Errorf("admitted sibling response body = %q, want %q", got, want)
	}

	if got := rejectedChild.Used(); got != 0 {
		t.Errorf("rejected child budget used = %d, want 0", got)
	}
	if got, want := admittedChild.Used(), int64(len("/admitted")); got != want {
		t.Errorf("admitted child budget used = %d, want %d", got, want)
	}
	if got, want := parent.Used(), int64(len("/admitted")); got != want {
		t.Errorf("parent budget used = %d, want only admitted sibling's %d bytes", got, want)
	}
}

func TestFetchResourceBatchEnforcesSharedBudgetForValueConcurrentFetcher(t *testing.T) {
	requests := []ResourceRequest{
		{URL: &url.URL{Scheme: "https", Host: "example.test", Path: "/first"}, Kind: ResourceKindImage},
		{URL: &url.URL{Scheme: "https", Host: "example.test", Path: "/second"}, Kind: ResourceKindImage},
	}
	var calls, capabilityCalls atomic.Int32
	fetcher := valueConcurrentResourceFetcher{calls: &calls, capabilityCalls: &capabilityCalls}
	budget := NewResourceBudget(int64(len("/first")))
	results := fetchResourceBatch(context.Background(), fetcher, requests, 1024, budget)
	if got := calls.Load(); got != int32(len(requests)) {
		t.Errorf("fetch calls = %d, want %d", got, len(requests))
	}
	if got := capabilityCalls.Load(); got != 1 {
		t.Errorf("concurrent capability checks = %d, want 1", got)
	}
	if len(results) != len(requests) {
		t.Fatalf("result count = %d, want %d", len(results), len(requests))
	}
	successes, failures := 0, 0
	for i, result := range results {
		if result.err != nil {
			failures++
			if !errors.Is(result.err, errResourceBudgetExceeded) {
				t.Errorf("result %d error = %v, want resource-budget error", i, result.err)
			}
			if result.response != nil {
				t.Errorf("budget-rejected result %d returned response: %#v", i, result.response)
			}
			continue
		}
		successes++
		if result.response == nil {
			t.Errorf("successful result %d has nil response", i)
			continue
		}
		if got, want := string(result.response.Body), requests[i].URL.Path; got != want {
			t.Errorf("successful result %d body = %q, want %q", i, got, want)
		}
	}
	if successes != 1 || failures != 1 {
		t.Errorf("successes = %d, failures = %d, want one of each", successes, failures)
	}
	if got, want := budget.Used(), int64(len("/first")); got != want {
		t.Errorf("shared budget used = %d, want %d", got, want)
	}
}

func TestFetchResourceBatchPreservesValueConcurrentFetcherErrors(t *testing.T) {
	requests := []ResourceRequest{
		{URL: &url.URL{Scheme: "https", Host: "example.test", Path: "/success-before"}, Kind: ResourceKindImage},
		{URL: &url.URL{Scheme: "https", Host: "example.test", Path: "/failure"}, Kind: ResourceKindImage},
		{URL: &url.URL{Scheme: "https", Host: "example.test", Path: "/success-after"}, Kind: ResourceKindImage},
	}
	expectedFailure := errors.New("value concurrent fetch failed")
	var calls, capabilityCalls atomic.Int32
	fetcher := valueConcurrentResourceFetcher{
		calls: &calls,
		capabilityCalls: &capabilityCalls,
		failures: map[string]error{"/failure": expectedFailure},
	}
	results := fetchResourceBatch(context.Background(), fetcher, requests, 1024, NewResourceBudget(1024))
	if got := calls.Load(); got != int32(len(requests)) {
		t.Errorf("fetch calls = %d, want %d", got, len(requests))
	}
	if got := capabilityCalls.Load(); got != 1 {
		t.Errorf("concurrent capability checks = %d, want 1", got)
	}
	if len(results) != len(requests) {
		t.Fatalf("result count = %d, want %d", len(results), len(requests))
	}
	for i, result := range results {
		if i == 1 {
			if !errors.Is(result.err, expectedFailure) {
				t.Errorf("failed result error = %v, want wrapped expected failure", result.err)
			}
			if result.response != nil {
				t.Errorf("failed result unexpectedly returned response: %#v", result.response)
			}
			continue
		}
		if result.err != nil {
			t.Errorf("successful result %d error = %v, want nil", i, result.err)
		}
		if result.response == nil {
			t.Errorf("successful result %d response is nil", i)
			continue
		}
		if got, want := string(result.response.Body), requests[i].URL.Path; got != want {
			t.Errorf("successful result %d body = %q, want %q", i, got, want)
		}
	}
}

func TestFetchResourceBatchUsesValueConcurrentFetcher(t *testing.T) {
	requests := []ResourceRequest{
		{URL: &url.URL{Scheme: "https", Host: "example.test", Path: "/first"}, Kind: ResourceKindImage},
		{URL: &url.URL{Scheme: "https", Host: "example.test", Path: "/second"}, Kind: ResourceKindImage},
	}
	var calls, capabilityCalls atomic.Int32
	fetcher := valueConcurrentResourceFetcher{calls: &calls, capabilityCalls: &capabilityCalls}
	results := fetchResourceBatch(context.Background(), fetcher, requests, 1024, NewResourceBudget(1024))
	if got := capabilityCalls.Load(); got != 1 {
		t.Errorf("concurrent capability checks = %d, want 1", got)
	}
	if got := calls.Load(); got != int32(len(requests)) {
		t.Errorf("fetch calls = %d, want %d", got, len(requests))
	}
	if len(results) != len(requests) {
		t.Fatalf("result count = %d, want %d", len(results), len(requests))
	}
	for i, result := range results {
		if result.err != nil {
			t.Errorf("result %d error = %v, want nil", i, result.err)
		}
		if result.response == nil {
			t.Errorf("result %d response is nil", i)
			continue
		}
		if got, want := string(result.response.Body), requests[i].URL.Path; got != want {
			t.Errorf("result %d body = %q, want %q", i, got, want)
		}
	}
}

func TestFetchResourceBatchAcceptsNonNilValueFetcher(t *testing.T) {
	base, err := url.Parse("https://example.test")
	if err != nil {
		t.Fatal(err)
	}
	requests := []ResourceRequest{
		{URL: &url.URL{Scheme: base.Scheme, Host: base.Host, Path: "/one"}, Kind: ResourceKindImage},
		{URL: &url.URL{Scheme: base.Scheme, Host: base.Host, Path: "/two"}, Kind: ResourceKindImage},
	}
	calls := 0
	results := fetchResourceBatch(context.Background(), valueResourceFetcher{calls: &calls}, requests, 1024, NewResourceBudget(1024))
	if calls != len(requests) {
		t.Fatalf("fetch calls = %d, want %d", calls, len(requests))
	}
	if len(results) != len(requests) {
		t.Fatalf("result count = %d, want %d", len(results), len(requests))
	}
	for i, result := range results {
		if result.err != nil {
			t.Errorf("result %d error = %v, want nil", i, result.err)
		}
		if result.response == nil {
			t.Errorf("result %d response is nil", i)
			continue
		}
		if !bytes.Equal(result.response.Body, []byte("value-fetcher")) {
			t.Errorf("result %d body = %q, want %q", i, result.response.Body, "value-fetcher")
		}
	}
}

func TestFetchResourceBatchRejectsNilAbleFetcherImplementations(t *testing.T) {
	requests := []ResourceRequest{
		{URL: &url.URL{Scheme: "https", Host: "example.test", Path: "/one"}, Kind: ResourceKindImage},
		{URL: &url.URL{Scheme: "https", Host: "example.test", Path: "/two"}, Kind: ResourceKindImage},
	}
	fetchers := []struct {
		name string
		fetcher ResourceFetcher
	}{
		{name: "channel", fetcher: nilChannelResourceFetcher(nil)},
		{name: "func", fetcher: nilFuncResourceFetcher(nil)},
		{name: "map", fetcher: nilMapResourceFetcher(nil)},
		{name: "slice", fetcher: nilSliceResourceFetcher(nil)},
	}
	for _, test := range fetchers {
		t.Run(test.name, func(t *testing.T) {
			results := fetchResourceBatch(context.Background(), test.fetcher, requests, 1024, NewResourceBudget(1024))
			if len(results) != len(requests) {
				t.Fatalf("result count = %d, want %d", len(results), len(requests))
			}
			for i, result := range results {
				if result.err == nil || result.err.Error() != "goheadless: resource batch fetcher must not be nil" {
					t.Errorf("result %d error = %v, want nil-able-fetcher error", i, result.err)
				}
				if result.response != nil {
					t.Errorf("result %d unexpectedly returned response: %#v", i, result.response)
				}
			}
		})
	}
}

func TestFetchResourceBatchRejectsTypedNilFetcher(t *testing.T) {
	requests := []ResourceRequest{
		{URL: &url.URL{Scheme: "https", Host: "example.test", Path: "/one"}, Kind: ResourceKindImage},
	}
	var fetcher *recordingScriptFetcher
	var resourceFetcher ResourceFetcher = fetcher
	results := fetchResourceBatch(context.Background(), resourceFetcher, requests, 1024, NewResourceBudget(1024))
	if len(results) != len(requests) {
		t.Fatalf("result count = %d, want %d", len(results), len(requests))
	}
	for i, result := range results {
		if result.err == nil || result.err.Error() != "goheadless: resource batch fetcher must not be nil" {
			t.Errorf("result %d error = %v, want typed-nil-fetcher error", i, result.err)
		}
		if result.response != nil {
			t.Errorf("result %d unexpectedly returned response: %#v", i, result.response)
		}
	}
}

func TestFetchResourceBatchRejectsNilFetcher(t *testing.T) {
	requests := []ResourceRequest{
		{URL: &url.URL{Scheme: "https", Host: "example.test", Path: "/one"}, Kind: ResourceKindImage},
		{URL: &url.URL{Scheme: "https", Host: "example.test", Path: "/two"}, Kind: ResourceKindImage},
	}
	results := fetchResourceBatch(context.Background(), nil, requests, 1024, NewResourceBudget(1024))
	if len(results) != len(requests) {
		t.Fatalf("result count = %d, want %d", len(results), len(requests))
	}
	for i, result := range results {
		if result.err == nil || result.err.Error() != "goheadless: resource batch fetcher must not be nil" {
			t.Errorf("result %d error = %v, want nil-fetcher error", i, result.err)
		}
		if result.response != nil {
			t.Errorf("result %d unexpectedly returned response: %#v", i, result.response)
		}
	}
}

func TestFetchResourceBatchRejectsNilContext(t *testing.T) {
	requests := []ResourceRequest{
		{URL: &url.URL{Scheme: "https", Host: "example.test", Path: "/one"}, Kind: ResourceKindImage},
		{URL: &url.URL{Scheme: "https", Host: "example.test", Path: "/two"}, Kind: ResourceKindImage},
	}
	results := fetchResourceBatch(nil, &recordingScriptFetcher{}, requests, 1024, NewResourceBudget(1024))
	if len(results) != len(requests) {
		t.Fatalf("result count = %d, want %d", len(results), len(requests))
	}
	for i, result := range results {
		if result.err == nil || result.err.Error() != "goheadless: resource batch context must not be nil" {
			t.Errorf("result %d error = %v, want nil-context error", i, result.err)
		}
		if result.response != nil {
			t.Errorf("result %d unexpectedly returned response: %#v", i, result.response)
		}
	}
}

func TestFetchResourceBatchRejectsEmptyFetcherResponses(t *testing.T) {
	base, err := url.Parse("https://example.test")
	if err != nil { t.Fatal(err) }
	requests := []ResourceRequest{
		{URL: &url.URL{Scheme: base.Scheme, Host: base.Host, Path: "/one"}, Kind: ResourceKindImage},
		{URL: &url.URL{Scheme: base.Scheme, Host: base.Host, Path: "/two"}, Kind: ResourceKindImage},
	}
	for _, concurrent := range []bool{false, true} {
		name := "sequential"
		if concurrent { name = "concurrent" }
		t.Run(name, func(t *testing.T) {
			results := fetchResourceBatch(context.Background(), &emptyResponseResourceFetcher{concurrent: concurrent}, requests, 1024, NewResourceBudget(1024))
			if len(results) != len(requests) { t.Fatalf("result count = %d, want %d", len(results), len(requests)) }
			for i, result := range results {
				if !errors.Is(result.err, errResourceFetcherEmptyResponse) {
					t.Errorf("result %d error = %v, want errResourceFetcherEmptyResponse", i, result.err)
				}
				if result.response != nil { t.Errorf("result %d unexpectedly returned response: %#v", i, result.response) }
			}
		})
	}
}


func TestFetchResourceBatchFallsBackToSequentialFetcher(t *testing.T) {
	base, err := url.Parse("https://example.test")
	if err != nil { t.Fatal(err) }
	fetcher := &recordingScriptFetcher{}
	requests := []ResourceRequest{
		{URL: base, Kind: ResourceKindImage},
		{URL: &url.URL{Scheme: base.Scheme, Host: base.Host, Path: "/second"}, Kind: ResourceKindImage},
	}
	results := fetchResourceBatch(context.Background(), fetcher, requests, 1024, NewResourceBudget(1024))
	if fetcher.calls != len(requests) {
		t.Fatalf("fetch calls = %d, want %d", fetcher.calls, len(requests))
	}
	for i, result := range results {
		if result.err != nil || result.response == nil {
			t.Fatalf("sequential result %d = (%v, %v)", i, result.response, result.err)
		}
	}
}

func TestFetchResourceBatchMarksUnstartedWorkCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	base, err := url.Parse("https://example.test")
	if err != nil { t.Fatal(err) }
	requests := []ResourceRequest{
		{URL: base, Kind: ResourceKindImage},
		{URL: &url.URL{Scheme: base.Scheme, Host: base.Host, Path: "/second"}, Kind: ResourceKindImage},
	}
	results := fetchResourceBatch(ctx, &recordingScriptFetcher{}, requests, 1024, NewResourceBudget(1024))
	for i, result := range results {
		if !errors.Is(result.err, context.Canceled) {
			t.Fatalf("result %d error = %v, want context.Canceled", i, result.err)
		}
	}
}




func TestPageRuntimeOwnerCloseDrainsQueuedHostCompletions(t *testing.T) {
	owner, err := newPageRuntimeOwnerForGeneration(context.Background(), 79, nil)
	if err != nil { t.Fatalf("create Runtime owner: %v", err) }
	started := make(chan struct{})
	release := make(chan struct{})
	operationDone := make(chan error, 1)
	go func() {
		_, runErr := owner.do(context.Background(), func(*headlessjs.Runtime) (any, error) {
			close(started)
			<-release
			return nil, nil
		})
		operationDone <- runErr
	}()
	select { case <-started: case <-time.After(time.Second): t.Fatal("Runtime owner operation did not start") }
	var applied atomic.Bool
	discarded := make(chan error, 1)
	reentrantEnqueue := make(chan error, 1)
	completion := pageRuntimeHostCompletion{
		generation: owner.generation, id: 1, kind: "test-close-drain",
		apply: func(*headlessjs.Runtime, any, error) { applied.Store(true) },
		discard: func(discardErr error) {
			discarded <- discardErr
			reentrantEnqueue <- owner.enqueueNextHostCompletion(pageRuntimeHostCompletion{
				generation: owner.generation, kind: "discard-callback-reentry",
				apply: func(*headlessjs.Runtime, any, error) {},
			})
		},
	}
	if err := owner.enqueueHostCompletion(completion); err != nil { t.Fatalf("enqueue completion: %v", err) }
	closed := make(chan struct{})
	go func() { owner.close(); close(closed) }()
	deadline := time.After(time.Second)
	for !isClosed(owner.stop) { select { case <-deadline: t.Fatal("owner close did not signal stop"); default: time.Sleep(time.Millisecond) } }
	close(release)
	select { case err := <-operationDone: if err != nil { t.Fatalf("owner operation: %v", err) }; case <-time.After(time.Second): t.Fatal("owner operation did not finish") }
	select { case <-closed: case <-time.After(time.Second): t.Fatal("owner close deadlocked while invoking a reentrant discard callback") }
	select {
	case discardErr := <-discarded:
		if !errors.Is(discardErr, errPageRuntimeOwnerClosed) { t.Fatalf("discard error = %v, want owner closed", discardErr) }
	case <-time.After(time.Second):
		t.Fatal("queued completion discard callback was not invoked")
	}
	select {
	case enqueueErr := <-reentrantEnqueue:
		if !errors.Is(enqueueErr, errPageRuntimeOwnerClosed) { t.Fatalf("reentrant enqueue error = %v, want owner closed", enqueueErr) }
	case <-time.After(time.Second):
		t.Fatal("discard callback did not finish its reentrant enqueue")
	}
	if applied.Load() { t.Fatal("queued completion was applied after shutdown began") }
	if got := len(owner.completions); got != 0 { t.Fatalf("pending completion queue length = %d, want 0", got) }
	if err := owner.enqueueHostCompletion(completion); !errors.Is(err, errPageRuntimeOwnerClosed) { t.Fatalf("enqueue after close error = %v, want owner closed", err) }
}
func TestStartAsyncScriptResourceFetchesDeliversWhenOwnerClosesAfterEnqueue(t *testing.T) {
	releaseByPath := map[string]chan struct{}{
		"/fast-a.js": make(chan struct{}),
		"/fast-b.js": make(chan struct{}),
		"/fast-c.js": make(chan struct{}),
	}
	var releaseOnce sync.Once
	releaseAll := func() { releaseOnce.Do(func() {
		for _, release := range releaseByPath { close(release) }
	}) }
	defer releaseAll()
	fetchReleases := make(map[string]<-chan struct{}, len(releaseByPath))
	for path, release := range releaseByPath { fetchReleases[path] = release }
	fetcher := &concurrentScriptTestFetcher{fetchReleaseByPath: fetchReleases}
	page := &Page{pipeline: pagePipeline{fetcher: fetcher},
	}
	owner, err := newPageRuntimeOwnerForGeneration(context.Background(), 1011, nil)
	if err != nil { t.Fatalf("create Runtime owner: %v", err) }
	baseURL, _ := url.Parse("https://example.test/index.html")

	entered := make(chan struct{})
	release := make(chan struct{})
	requestDone := make(chan error, 1)
	go func() {
		_, runErr := owner.do(context.Background(), func(*headlessjs.Runtime) (any, error) {
			close(entered)
			<-release
			return nil, nil
		})
		requestDone <- runErr
	}()
	select {
	case <-entered:
	case <-time.After(time.Second):
		owner.close()
		t.Fatal("Runtime owner did not enter blocking request")
	}

	results, done, err := page.startAsyncScriptResourceFetches(context.Background(), owner, []pageScript{
		{src: "/fast-a.js", order: 0}, {src: "/fast-b.js", order: 1}, {src: "/fast-c.js", order: 2},
	}, baseURL, NewResourceBudget(1024), 1024)
	if err != nil { close(release); owner.close(); t.Fatalf("start async fetches: %v", err) }

	deadline := time.After(time.Second)
	for {
		fetcher.mu.Lock()
		started := len(fetcher.fetchStartedPaths)
		fetcher.mu.Unlock()
		if started == len(releaseByPath) { break }
		select {
		case <-deadline:
			close(release)
			owner.close()
			t.Fatal("all async fetch workers did not start")
		case <-time.After(time.Millisecond):
		}
	}
	releaseAll()
	deadline = time.After(time.Second)
	for len(owner.completions) != 3 {
		select {
		case <-deadline:
			close(release)
			owner.close()
			t.Fatal("all async fetch completions were not queued")
		case <-time.After(time.Millisecond):
		}
	}
	closed := make(chan struct{})
	go func() { owner.close(); close(closed) }()
	select {
	case <-owner.stop:
	case <-time.After(time.Second):
		close(release)
		t.Fatal("Runtime owner shutdown was not signaled")
	}
	close(release)
	select {
	case err := <-requestDone:
		if err != nil { t.Fatalf("blocking Runtime owner request: %v", err) }
	case <-time.After(time.Second):
		t.Fatal("blocking Runtime owner request did not finish")
	}
	select {
	case <-closed:
	case <-time.After(time.Second):
		t.Fatal("Runtime owner did not finish closing")
	}
	seen := make(map[string]bool)
	for i := 0; i < 3; i++ {
		select {
		case result, open := <-results:
			if !open { t.Fatal("async results closed before delivering every queued fetch") }
			if !errors.Is(result.err, errPageRuntimeOwnerClosed) {
				t.Fatalf("async completion error for %s = %v, want Runtime owner closed", result.script.src, result.err)
			}
			seen[result.script.src] = true
		case <-time.After(time.Second):
			t.Fatal("one or more queued async fetch results were lost when Runtime owner closed")
		}
	}
	if len(seen) != 3 { t.Fatalf("distinct async results delivered = %d, want 3", len(seen)) }
	if err := <-done; err != nil { t.Fatalf("fetch coordinator: %v", err) }
	fetcher.mu.Lock()
	active := fetcher.active
	fetcher.mu.Unlock()
	if active != 0 { t.Fatalf("active fetch workers after owner shutdown = %d, want 0", active) }
}

func TestStartAsyncScriptResourceFetchesReportsClosedRuntimeOwner(t *testing.T) {
	fetcher := &concurrentScriptTestFetcher{delays: map[string]time.Duration{"/fast.js": 10 * time.Millisecond}}
	page := &Page{pipeline: pagePipeline{fetcher: fetcher},
	}
	owner, err := newPageRuntimeOwnerForGeneration(context.Background(), 78, nil)
	if err != nil { t.Fatalf("create Runtime owner: %v", err) }
	baseURL, _ := url.Parse("https://example.test/index.html")
	results, done, err := page.startAsyncScriptResourceFetches(context.Background(), owner, []pageScript{
		{src: "/fast.js", order: 0},
	}, baseURL, NewResourceBudget(1024), 1024)
	if err != nil { t.Fatalf("start async fetches: %v", err) }
	owner.close()
	select {
	case result := <-results:
		if !errors.Is(result.err, errPageRuntimeOwnerClosed) {
			t.Fatalf("completion error = %v, want Runtime owner closed", result.err)
		}
	case <-time.After(time.Second):
		t.Fatal("closed Runtime owner did not release async script fetch result")
	}
	if err := <-done; err != nil { t.Fatalf("fetch coordinator: %v", err) }
}

func TestExecuteDocumentScriptsRecoversInvalidExternalScriptURL(t *testing.T) {
	bad := &xhtml.Node{Type: xhtml.ElementNode, Data: "script", Attr: []xhtml.Attribute{{Key: "src", Val: "http://[::1"}}}
	good := newScriptTextNode("globalThis.afterInvalidScriptURL = true")
	bad.NextSibling, good.PrevSibling = good, bad
	body := &xhtml.Node{Type: xhtml.ElementNode, Data: "body", FirstChild: bad, LastChild: good}
	bad.Parent, good.Parent = body, body
	html := &xhtml.Node{Type: xhtml.ElementNode, Data: "html", FirstChild: body, LastChild: body}
	body.Parent = html
	doc := &Document{root: html}
	baseURL, _ := url.Parse("https://example.test/index.html")
	page := newInitializedPipelineTestPage(t, http.DefaultClient, "parser-invalid-script-url-test")
	page.pipeline.fetcher = &recordingScriptFetcher{}
	candidate, err := newNavigationCandidate(context.Background(), 1010)
	if err != nil { t.Fatalf("create navigation candidate: %v", err) }
	defer candidate.close()
	session, err := page.newParserScriptExecutionSession(doc, baseURL, 1010)
	if err != nil { t.Fatalf("create parser script session: %v", err) }
	defer session.owner.close()
	candidate.runtimeOwner = session.owner
	var errorEvents int
	installScriptOnErrorHandler(t, session, bad, func(headlessjs.FunctionCall) headlessjs.Value { errorEvents++; return headlessjs.Undefined() })

	owner, err := page.executeDocumentScripts(context.Background(), doc, baseURL, 1010, candidate, session)
	if err != nil { t.Fatalf("execute document scripts after invalid URL: %v", err) }
	if owner != session.owner { t.Fatal("document scripts returned a different Runtime owner") }
	if errorEvents != 1 { t.Fatalf("invalid-URL error events = %d, want 1", errorEvents) }
	if len(candidate.scripts) != 1 || candidate.scripts[0].Source != "globalThis.afterInvalidScriptURL = true" {
		t.Fatalf("successful scripts after invalid URL = %#v", candidate.scripts)
	}
	value, err := owner.do(context.Background(), func(runtime *headlessjs.Runtime) (any, error) {
		return runtime.Get("afterInvalidScriptURL").ToBoolean(), nil
	})
	if err != nil { t.Fatalf("read later script state: %v", err) }
	if !value.(bool) { t.Fatal("later script did not execute after invalid external URL") }
}

func TestExecuteDocumentScriptsRecoversInvalidAsyncScriptURLAlongsideSibling(t *testing.T) {
	fetcher := &concurrentScriptTestFetcher{
		bodies: map[string][]byte{"/good-async.js": []byte("globalThis.afterInvalidAsyncURL = true")},
	}
	bad := &xhtml.Node{Type: xhtml.ElementNode, Data: "script", Attr: []xhtml.Attribute{
		{Key: "src", Val: "http://[::1"}, {Key: "async", Val: ""},
	}}
	good := &xhtml.Node{Type: xhtml.ElementNode, Data: "script", Attr: []xhtml.Attribute{
		{Key: "src", Val: "/good-async.js"}, {Key: "async", Val: ""},
	}}
	bad.NextSibling, good.PrevSibling = good, bad
	body := &xhtml.Node{Type: xhtml.ElementNode, Data: "body", FirstChild: bad, LastChild: good}
	bad.Parent, good.Parent = body, body
	html := &xhtml.Node{Type: xhtml.ElementNode, Data: "html", FirstChild: body, LastChild: body}
	body.Parent = html
	doc := &Document{root: html}
	baseURL, _ := url.Parse("https://example.test/index.html")
	page := newInitializedPipelineTestPage(t, http.DefaultClient, "parser-pipeline-ExecuteDocumentScriptsRecoversInvalidAsyncScriptURLAlongsideSibling")
	page.pipeline = pagePipeline{fetcher: fetcher}
	candidate, err := newNavigationCandidate(context.Background(), 1011)
	if err != nil { t.Fatalf("create navigation candidate: %v", err) }
	defer candidate.close()
	session, err := page.newParserScriptExecutionSession(doc, baseURL, 1011)
	if err != nil { t.Fatalf("create parser script session: %v", err) }
	defer session.owner.close()
	candidate.runtimeOwner = session.owner
	var errorEvents int
	installScriptOnErrorHandler(t, session, bad, func(headlessjs.FunctionCall) headlessjs.Value { errorEvents++; return headlessjs.Undefined() })

	owner, err := page.executeDocumentScripts(context.Background(), doc, baseURL, 1011, candidate, session)
	if err != nil { t.Fatalf("execute document scripts with invalid async URL: %v", err) }
	if owner != session.owner { t.Fatal("document scripts returned a different Runtime owner") }
	if errorEvents != 1 { t.Fatalf("invalid async URL error events = %d, want 1", errorEvents) }
	if len(candidate.scripts) != 1 || candidate.scripts[0].Record.SourceURL.Path != "/good-async.js" {
		t.Fatalf("successful async scripts = %#v", candidate.scripts)
	}
	value, err := owner.do(context.Background(), func(runtime *headlessjs.Runtime) (any, error) {
		return runtime.Get("afterInvalidAsyncURL").ToBoolean(), nil
	})
	if err != nil { t.Fatalf("read sibling async script state: %v", err) }
	if !value.(bool) { t.Fatal("valid async sibling did not execute after invalid URL") }
}

func TestIsRecoverableClassicScriptFailureSeparatesScriptAndNavigationErrors(t *testing.T) {
	tests := []struct {
		name string
		err error
		want bool
	}{
		{name: "network failure", err: errors.New("connection reset"), want: true},
		{name: "HTTP status failure", err: fmt.Errorf("%w: 503", errScriptHTTPStatus), want: true},
		{name: "script execution exception", err: errors.New("script threw"), want: true},
		{name: "context canceled", err: context.Canceled, want: false},
		{name: "context deadline", err: context.DeadlineExceeded, want: false},
		{name: "runtime owner closed", err: errPageRuntimeOwnerClosed, want: false},
		{name: "runtime owner stale generation", err: errPageRuntimeOwnerStaleGeneration, want: false},
		{name: "runtime completion queue full", err: errPageRuntimeOwnerCompletionQueueFull, want: false},
		{name: "runtime completion ID sequence exhausted", err: errPageRuntimeOwnerCompletionSequenceExhausted, want: false},
		{name: "invalid runtime completion", err: errPageRuntimeOwnerInvalidCompletion, want: false},
		{name: "resource budget", err: fmt.Errorf("%w: aggregate limit", errResourceBudgetExceeded), want: false},
		{name: "source budget", err: fmt.Errorf("%w: source limit", errScriptSourceBudgetExceeded), want: false},
		{name: "execution infrastructure", err: fmt.Errorf("%w: task queue unavailable", errScriptExecutionInfrastructure), want: false},
		{name: "commit invariant", err: fmt.Errorf("%w: incomplete resource", errScriptCommitInfrastructure), want: false},
		{name: "nil", err: nil, want: false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := isRecoverableClassicScriptFailure(test.err); got != test.want {
				t.Fatalf("isRecoverableClassicScriptFailure(%v) = %t, want %t", test.err, got, test.want)
			}
		})
	}
}

type concurrentStatusScriptTestFetcher struct {
	*concurrentScriptTestFetcher
	statuses map[string]int
}

func (f *concurrentStatusScriptTestFetcher) Fetch(ctx context.Context, request ResourceRequest, maxBytes int64, budget *ResourceBudget) (*ResourceResponse, error) {
	response, err := f.concurrentScriptTestFetcher.Fetch(ctx, request, maxBytes, budget)
	if err == nil {
		if status, ok := f.statuses[request.URL.Path]; ok {
			response.StatusCode = status
		}
	}
	return response, err
}

func TestExecuteDocumentScriptsContinuesAfterAsyncHTTPStatusFailure(t *testing.T) {
	fetcher := &concurrentStatusScriptTestFetcher{
		concurrentScriptTestFetcher: &concurrentScriptTestFetcher{
			delays: map[string]time.Duration{"/bad-status.js": 5 * time.Millisecond, "/good-status.js": 20 * time.Millisecond},
			bodies: map[string][]byte{"/bad-status.js": []byte("globalThis.badStatusMustNotRun = true"), "/good-status.js": []byte("globalThis.asyncHTTPSiblingRan = true")},
		},
		statuses: map[string]int{"/bad-status.js": http.StatusServiceUnavailable},
	}
	bad := &xhtml.Node{Type: xhtml.ElementNode, Data: "script", Attr: []xhtml.Attribute{{Key: "src", Val: "/bad-status.js"}, {Key: "async", Val: ""}}}
	good := &xhtml.Node{Type: xhtml.ElementNode, Data: "script", Attr: []xhtml.Attribute{{Key: "src", Val: "/good-status.js"}, {Key: "async", Val: ""}}}
	bad.NextSibling, good.PrevSibling = good, bad
	body := &xhtml.Node{Type: xhtml.ElementNode, Data: "body", FirstChild: bad, LastChild: good}
	bad.Parent, good.Parent = body, body
	html := &xhtml.Node{Type: xhtml.ElementNode, Data: "html", FirstChild: body, LastChild: body}
	body.Parent = html
	doc := &Document{root: html}
	baseURL, _ := url.Parse("https://example.test/index.html")
	page := newInitializedPipelineTestPage(t, http.DefaultClient, "parser-pipeline-ExecuteDocumentScriptsContinuesAfterAsyncHTTPStatusFailure")
	page.pipeline = pagePipeline{fetcher: fetcher}
	candidate, err := newNavigationCandidate(context.Background(), 1012)
	if err != nil { t.Fatalf("create navigation candidate: %v", err) }
	defer candidate.close()
	session, err := page.newParserScriptExecutionSession(doc, baseURL, 1012)
	if err != nil { t.Fatalf("create parser script session: %v", err) }
	defer session.owner.close()
	candidate.runtimeOwner = session.owner
	var badErrorEvents int
	installScriptOnErrorHandler(t, session, bad, func(headlessjs.FunctionCall) headlessjs.Value { badErrorEvents++; return headlessjs.Undefined() })

	owner, err := page.executeDocumentScripts(context.Background(), doc, baseURL, 1012, candidate, session)
	if err != nil { t.Fatalf("execute document scripts after async HTTP error: %v", err) }
	if owner != session.owner { t.Fatal("document scripts returned a different Runtime owner") }
	if badErrorEvents != 1 { t.Fatalf("HTTP-failed async script error events = %d, want 1", badErrorEvents) }
	if len(candidate.scripts) != 1 || candidate.scripts[0].Record.SourceURL.Path != "/good-status.js" {
		t.Fatalf("successful async scripts = %#v, want only /good-status.js", candidate.scripts)
	}
	value, err := owner.do(context.Background(), func(runtime *headlessjs.Runtime) (any, error) {
		badStatus := runtime.Get("badStatusMustNotRun")
		asyncSibling := runtime.Get("asyncHTTPSiblingRan")
		return []bool{
			badStatus != nil && badStatus.ToBoolean(),
			asyncSibling != nil && asyncSibling.ToBoolean(),
		}, nil
	})
	if err != nil { t.Fatalf("read async HTTP sibling state: %v", err) }
	states := value.([]bool)
	if states[0] { t.Fatal("script with unsuccessful HTTP status executed") }
	if !states[1] { t.Fatal("valid async sibling did not execute after HTTP status failure") }
}

func TestExecuteDocumentScriptsPumpsAsyncHTTPFailureDuringDeferredFetch(t *testing.T) {
	watchdogDone := make(chan struct{})
	defer close(watchdogDone)
	go func() {
		select {
		case <-watchdogDone:
		case <-time.After(6 * time.Second):
			t.Errorf("TestExecuteDocumentScriptsPumpsAsyncHTTPFailureDuringDeferredFetch exceeded 6s; goroutines:\n%s", pageTestGoroutineDump())
		}
	}()
	fetcher := &concurrentStatusScriptTestFetcher{
		concurrentScriptTestFetcher: &concurrentScriptTestFetcher{
			delays: map[string]time.Duration{
				"/bad-async.js": 15 * time.Millisecond,
				"/slow-defer.js": 180 * time.Millisecond,
			},
			bodies: map[string][]byte{
				"/slow-defer.js": []byte("globalThis.slowDeferredScriptRan = true"),
			},
		},
		statuses: map[string]int{"/bad-async.js": http.StatusServiceUnavailable},
	}
	var badErrorEvents int
	page := newInitializedPipelineTestPage(t, http.DefaultClient, "parser-pipeline-ExecuteDocumentScriptsPumpsAsyncHTTPFailureDuringDeferredFetch")
	page.pipeline = pagePipeline{
		fetcher: fetcher,
		scriptExecutor: ScriptExecutorFunc(func(ctx context.Context, execution ScriptExecution) error {
			if !execution.Record.External { return (headlessJSScriptExecutor{}).Execute(ctx, execution) }
			if execution.Record.SourceURL.Path == "/slow-defer.js" && badErrorEvents != 1 {
				return fmt.Errorf("deferred script began before async HTTP error was dispatched: %d", badErrorEvents)
			}
			return (headlessJSScriptExecutor{}).Execute(ctx, execution)
		}),
	}
	candidate, err := newNavigationCandidate(context.Background(), 1013)
	if err != nil { t.Fatalf("create navigation candidate: %v", err) }
	defer candidate.close()
	listener := newScriptTextNode(`globalThis.lifecycle = []; document.addEventListener("DOMContentLoaded", function() { lifecycle.push("DOMContentLoaded"); });`)
	bad := &xhtml.Node{Type: xhtml.ElementNode, Data: "script", Attr: []xhtml.Attribute{{Key: "src", Val: "/bad-async.js"}, {Key: "async", Val: ""}}}
	deferred := &xhtml.Node{Type: xhtml.ElementNode, Data: "script", Attr: []xhtml.Attribute{{Key: "src", Val: "/slow-defer.js"}, {Key: "defer", Val: ""}}}
	listener.NextSibling, bad.PrevSibling = bad, listener
	bad.NextSibling, deferred.PrevSibling = deferred, bad
	body := &xhtml.Node{Type: xhtml.ElementNode, Data: "body", FirstChild: listener, LastChild: deferred}
	listener.Parent, bad.Parent, deferred.Parent = body, body, body
	html := &xhtml.Node{Type: xhtml.ElementNode, Data: "html", FirstChild: body, LastChild: body}
	body.Parent = html
	doc := &Document{root: html}
	baseURL, _ := url.Parse("https://example.test/index.html")
	session, err := page.newParserScriptExecutionSession(doc, baseURL, 1013)
	if err != nil { t.Fatalf("create parser script session: %v", err) }
	defer session.owner.close()
	candidate.runtimeOwner = session.owner
	installScriptOnErrorHandler(t, session, bad, func(headlessjs.FunctionCall) headlessjs.Value {
		badErrorEvents++
		return headlessjs.Undefined()
	})
	diagnostics := func(phase string) string {
		fetcher.concurrentScriptTestFetcher.mu.Lock()
		started := append([]string(nil), fetcher.concurrentScriptTestFetcher.fetchStartedPaths...)
		active := fetcher.concurrentScriptTestFetcher.active
		maxActive := fetcher.concurrentScriptTestFetcher.maxActive
		fetcher.concurrentScriptTestFetcher.mu.Unlock()
		return fmt.Sprintf("phase=%s fetch_started=%v active_fetches=%d max_active_fetches=%d owner_completion_queue=%d/%d\n%s",
			phase, started, active, maxActive, len(session.owner.completions), cap(session.owner.completions), pageTestGoroutineDump())
	}

	type executionResult struct {
		owner *pageRuntimeOwner
		err error
	}
	executionDone := make(chan executionResult, 1)
	go func() {
		owner, executeErr := page.executeDocumentScripts(context.Background(), doc, baseURL, 1013, candidate, session)
		executionDone <- executionResult{owner: owner, err: executeErr}
	}()
	var owner *pageRuntimeOwner
	select {
	case result := <-executionDone:
		owner = result.owner
		if result.err != nil { t.Fatalf("execute document scripts: %v", result.err) }
	case <-time.After(3 * time.Second):
		t.Fatalf("executeDocumentScripts stalled while pumping async HTTP failure during deferred fetch\n%s", diagnostics("executeDocumentScripts"))
	}
	if badErrorEvents != 1 { t.Fatalf("async HTTP error events = %d, want 1", badErrorEvents) }
	type lifecycleResult struct {
		value any
		err error
	}
	lifecycleDone := make(chan lifecycleResult, 1)
	go func() {
		value, readErr := owner.do(context.Background(), func(runtime *headlessjs.Runtime) (any, error) {
			result, runErr := runtime.RunString(`lifecycle.join("|")`)
			if runErr != nil { return nil, runErr }
			return result.String(), nil
		})
		lifecycleDone <- lifecycleResult{value: value, err: readErr}
	}()
	var value any
	select {
	case result := <-lifecycleDone:
		value = result.value
		if result.err != nil { t.Fatalf("read lifecycle order: %v", result.err) }
	case <-time.After(3 * time.Second):
		t.Fatalf("Runtime owner stalled while reading lifecycle order after deferred fetch\n%s", diagnostics("lifecycle-read"))
	}
	if got, want := value.(string), "DOMContentLoaded"; got != want {
		t.Fatalf("lifecycle order = %q, want %q", got, want)
	}
}


func TestStartAsyncScriptResourceFetchesRacesOwnerApplyAndShutdown(t *testing.T) {
	// Repeatedly release the Runtime owner and begin shutdown at the same
	// boundary. Either terminal path may win, but every fetch must be
	// delivered exactly once and all workers must be joined.
	for iteration := 0; iteration < 32; iteration++ {
		fetchRelease := make(chan struct{})
		fetcher := &concurrentScriptTestFetcher{
			fetchStarted: make(chan struct{}),
			fetchRelease: fetchRelease,
		}
		page := &Page{pipeline: pagePipeline{fetcher: fetcher},
	}
		owner, err := newPageRuntimeOwnerForGeneration(context.Background(), uint64(1100+iteration), nil)
		if err != nil {
			t.Fatalf("iteration %d: create Runtime owner: %v", iteration, err)
		}
		baseURL, _ := url.Parse("https://example.test/index.html")
		entered := make(chan struct{})
		release := make(chan struct{})
		requestDone := make(chan error, 1)
		go func() {
			_, runErr := owner.do(context.Background(), func(*headlessjs.Runtime) (any, error) {
				close(entered)
				<-release
				return nil, nil
			})
			requestDone <- runErr
		}()
		select {
		case <-entered:
		case <-time.After(time.Second):
			owner.close()
			t.Fatalf("iteration %d: Runtime owner did not enter blocking request", iteration)
		}
		results, done, err := page.startAsyncScriptResourceFetches(context.Background(), owner,
			[]pageScript{{src: "/race.js", order: 0}}, baseURL, NewResourceBudget(1024), 1024)
		if err != nil {
			close(release)
			owner.close()
			t.Fatalf("iteration %d: start async fetch: %v", iteration, err)
		}
		select {
		case <-fetcher.fetchStarted:
		case <-time.After(time.Second):
			close(release)
			owner.close()
			t.Fatalf("iteration %d: async fetch did not start", iteration)
		}
		close(fetchRelease)
		deadline := time.After(time.Second)
		for len(owner.completions) == 0 {
			select {
			case <-deadline:
				close(release)
				owner.close()
				t.Fatalf("iteration %d: completion was not queued", iteration)
			case <-time.After(time.Millisecond):
			}
		}
		start := make(chan struct{})
		var racers sync.WaitGroup
		racers.Add(2)
		go func() {
			defer racers.Done()
			<-start
			owner.close()
		}()
		go func() {
			defer racers.Done()
			<-start
			close(release)
		}()
		close(start)
		racers.Wait()
		select {
		case requestErr := <-requestDone:
			if requestErr != nil && !errors.Is(requestErr, errPageRuntimeOwnerClosed) {
				t.Fatalf("iteration %d: blocking owner request: %v", iteration, requestErr)
			}
		case <-time.After(time.Second):
			t.Fatalf("iteration %d: Runtime owner request did not finish", iteration)
		}
		select {
		case result, open := <-results:
			if !open {
				t.Fatalf("iteration %d: result stream closed without a result", iteration)
			}
			if result.script.src != "/race.js" {
				t.Fatalf("iteration %d: result script = %q, want /race.js", iteration, result.script.src)
			}
			if result.err != nil && !errors.Is(result.err, errPageRuntimeOwnerClosed) {
				t.Fatalf("iteration %d: unexpected completion error: %v", iteration, result.err)
			}
		case <-time.After(time.Second):
			t.Fatalf("iteration %d: fetch completion was lost during owner shutdown", iteration)
		}
		if err := <-done; err != nil {
			t.Fatalf("iteration %d: fetch coordinator: %v", iteration, err)
		}
		select {
		case duplicate := <-results:
			t.Fatalf("iteration %d: duplicate completion result delivered: %#v", iteration, duplicate)
		default:
		}
		fetcher.mu.Lock()
		active := fetcher.active
		fetcher.mu.Unlock()
		if active != 0 {
			t.Fatalf("iteration %d: active fetch workers = %d, want 0", iteration, active)
		}
	}
}

func TestNavigationPhaseStringNames(t *testing.T) {
	tests := []struct {
		phase NavigationPhase
		want  string
	}{
		{NavigationPhaseCreated, "created"},
		{NavigationPhaseFetchingDocument, "fetching-document"},
		{NavigationPhaseParsingDocument, "parsing-document"},
		{NavigationPhaseDiscoveringResources, "discovering-resources"},
		{NavigationPhaseLoadingResources, "loading-resources"},
		{NavigationPhaseComputingStyles, "computing-styles"},
		{NavigationPhasePreparingScripts, "preparing-scripts"},
		{NavigationPhaseReadyToCommit, "ready-to-commit"},
		{NavigationPhaseCommitted, "committed"},
		{NavigationPhaseFailed, "failed"},
		{NavigationPhase(255), "unknown"},
	}
	for _, test := range tests {
		if got := test.phase.String(); got != test.want {
			t.Errorf("NavigationPhase(%d).String() = %q, want %q", test.phase, got, test.want)
		}
	}
}



// TestExecuteDocumentScriptsPumpsAsyncCompletionDuringParserBlockingFetch
// verifies that a ready async script runs while the navigation waits for a
// later parser-blocking external script, without advancing parser completion.
func TestExecuteDocumentScriptsPumpsAsyncCompletionDuringParserBlockingFetch(t *testing.T) {
	fetcher := &concurrentScriptTestFetcher{delays: map[string]time.Duration{
		"/async.js": 15 * time.Millisecond,
		"/blocking.js": 180 * time.Millisecond,
	}}
	var mu sync.Mutex
	var executed []string
	page := newInitializedPipelineTestPage(t, http.DefaultClient, "parser-pipeline-ExecuteDocumentScriptsPumpsAsyncCompletionDuringParserBlockingFetch")
	page.pipeline = pagePipeline{
		fetcher: fetcher,
		scriptExecutor: ScriptExecutorFunc(func(ctx context.Context, execution ScriptExecution) error {
			if !execution.Record.External { return (headlessJSScriptExecutor{}).Execute(ctx, execution) }
			mu.Lock()
			executed = append(executed, execution.Record.SourceURL.Path)
			mu.Unlock()
			switch execution.Record.SourceURL.Path {
			case "/async.js":
				execution.Source = `order.push("async")`
			case "/blocking.js":
				execution.Source = `order.push("blocking")`
			}
			return (headlessJSScriptExecutor{}).Execute(ctx, execution)
		}),
	}
	candidate, err := newNavigationCandidate(context.Background(), 1010)
	if err != nil {
		t.Fatalf("create navigation candidate: %v", err)
	}
	defer candidate.close()

	listener := newScriptTextNode(`globalThis.order = []; document.addEventListener("DOMContentLoaded", function() { order.push("DOMContentLoaded"); });`)
	async := &xhtml.Node{Type: xhtml.ElementNode, Data: "script", Attr: []xhtml.Attribute{{Key: "src", Val: "/async.js"}, {Key: "async", Val: ""}}}
	blocking := &xhtml.Node{Type: xhtml.ElementNode, Data: "script", Attr: []xhtml.Attribute{{Key: "src", Val: "/blocking.js"}}}
	listener.NextSibling, async.PrevSibling = async, listener
	async.NextSibling, blocking.PrevSibling = blocking, async
	body := &xhtml.Node{Type: xhtml.ElementNode, Data: "body", FirstChild: listener, LastChild: blocking}
	listener.Parent, async.Parent, blocking.Parent = body, body, body
	html := &xhtml.Node{Type: xhtml.ElementNode, Data: "html", FirstChild: body, LastChild: body}
	body.Parent = html
	doc := &Document{root: html}
	baseURL, _ := url.Parse("https://example.test/index.html")
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	owner, err := page.executeDocumentScripts(ctx, doc, baseURL, 1010, candidate)
	if err != nil {
		t.Fatalf("execute document scripts: %v", err)
	}

	mu.Lock()
	gotExecutions := append([]string(nil), executed...)
	mu.Unlock()
	if want := []string{"/async.js", "/blocking.js"}; !reflect.DeepEqual(gotExecutions, want) {
		t.Fatalf("external script execution order = %#v, want %#v", gotExecutions, want)
	}
	value, err := owner.do(context.Background(), func(runtime *headlessjs.Runtime) (any, error) {
		result, err := runtime.RunString(`order.join("|")`)
		if err != nil {
			return nil, err
		}
		return result.String(), nil
	})
	if err != nil {
		t.Fatalf("read lifecycle order: %v", err)
	}
	if got, want := value.(string), "async|blocking|DOMContentLoaded"; got != want {
		t.Fatalf("lifecycle order = %q, want %q", got, want)
	}
}


// TestExecuteDocumentScriptsPumpsAsyncHTTPFailureDuringParserBlockingFetch
// verifies recoverable async failures are dispatched while a required
// parser-blocking external script is still being fetched.
func TestExecuteDocumentScriptsPumpsAsyncHTTPFailureDuringParserBlockingFetch(t *testing.T) {
	fetcher := &concurrentStatusScriptTestFetcher{
		concurrentScriptTestFetcher: &concurrentScriptTestFetcher{
			delays: map[string]time.Duration{
				"/bad-async.js": 15 * time.Millisecond,
				"/slow-blocking.js": 180 * time.Millisecond,
			},
			bodies: map[string][]byte{
				"/slow-blocking.js": []byte(`globalThis.blockingScriptRan = true`),
			},
		},
		statuses: map[string]int{"/bad-async.js": http.StatusServiceUnavailable},
	}
	var badErrorEvents int
	page := newInitializedPipelineTestPage(t, http.DefaultClient, "parser-pipeline-ExecuteDocumentScriptsPumpsAsyncHTTPFailureDuringParserBlockingFetch")
	page.pipeline = pagePipeline{
		fetcher: fetcher,
		scriptExecutor: ScriptExecutorFunc(func(ctx context.Context, execution ScriptExecution) error {
			if !execution.Record.External { return (headlessJSScriptExecutor{}).Execute(ctx, execution) }
			if execution.Record.SourceURL.Path == "/slow-blocking.js" && badErrorEvents != 1 {
				return fmt.Errorf("parser-blocking script began before async HTTP error was dispatched: %d", badErrorEvents)
			}
			return (headlessJSScriptExecutor{}).Execute(ctx, execution)
		}),
	}
	candidate, err := newNavigationCandidate(context.Background(), 1014)
	if err != nil {
		t.Fatalf("create navigation candidate: %v", err)
	}
	defer candidate.close()
	listener := newScriptTextNode(`globalThis.lifecycle = []; document.addEventListener("DOMContentLoaded", function() { lifecycle.push("DOMContentLoaded"); });`)
	bad := &xhtml.Node{Type: xhtml.ElementNode, Data: "script", Attr: []xhtml.Attribute{{Key: "src", Val: "/bad-async.js"}, {Key: "async", Val: ""}}}
	blocking := &xhtml.Node{Type: xhtml.ElementNode, Data: "script", Attr: []xhtml.Attribute{{Key: "src", Val: "/slow-blocking.js"}}}
	listener.NextSibling, bad.PrevSibling = bad, listener
	bad.NextSibling, blocking.PrevSibling = blocking, bad
	body := &xhtml.Node{Type: xhtml.ElementNode, Data: "body", FirstChild: listener, LastChild: blocking}
	listener.Parent, bad.Parent, blocking.Parent = body, body, body
	html := &xhtml.Node{Type: xhtml.ElementNode, Data: "html", FirstChild: body, LastChild: body}
	body.Parent = html
	doc := &Document{root: html}
	baseURL, _ := url.Parse("https://example.test/index.html")
	session, err := page.newParserScriptExecutionSession(doc, baseURL, 1014)
	if err != nil {
		t.Fatalf("create parser script session: %v", err)
	}
	defer session.owner.close()
	candidate.runtimeOwner = session.owner
	_, err = session.owner.do(context.Background(), func(runtime *headlessjs.Runtime) (any, error) {
		target, ok := session.bridge.elementValue(&Element{node: bad, document: doc}).(*headlessjs.Object)
		if !ok {
			return nil, errors.New("async script element did not resolve to an EventTarget")
		}
		return nil, target.Set("onerror", func(headlessjs.FunctionCall) headlessjs.Value {
			badErrorEvents++
			return headlessjs.Undefined()
		})
	})
	if err != nil {
		t.Fatalf("install async error handler on Runtime owner: %v", err)
	}

	owner, err := page.executeDocumentScripts(context.Background(), doc, baseURL, 1014, candidate, session)
	if err != nil {
		t.Fatalf("execute document scripts: %v", err)
	}
	if badErrorEvents != 1 {
		t.Fatalf("async HTTP error events = %d, want 1", badErrorEvents)
	}
	value, err := owner.do(context.Background(), func(runtime *headlessjs.Runtime) (any, error) {
		result, runErr := runtime.RunString(`[blockingScriptRan, lifecycle.join("|")]`)
		if runErr != nil {
			return nil, runErr
		}
		return result.Export(), nil
	})
	if err != nil {
		t.Fatalf("read parser-blocking lifecycle state: %v", err)
	}
	state := value.([]interface{})
	if !state[0].(bool) {
		t.Fatal("parser-blocking script did not execute after async HTTP failure")
	}
	if got, want := state[1].(string), "DOMContentLoaded"; got != want {
		t.Fatalf("lifecycle order = %q, want %q", got, want)
	}
}


// TestExecuteDocumentScriptsPumpsAsyncExecutionFailureAndMicrotasksDuringParserBlockingFetch
// verifies script exceptions are isolated and error-listener microtasks are
// checkpointed before the waiting parser-blocking script executes.
func TestExecuteDocumentScriptsPumpsAsyncExecutionFailureAndMicrotasksDuringParserBlockingFetch(t *testing.T) {
	blockingFetchRelease := make(chan struct{})
	var blockingFetchReleaseOnce sync.Once
	releaseBlockingFetch := func() { blockingFetchReleaseOnce.Do(func() { close(blockingFetchRelease) }) }
	defer releaseBlockingFetch()
	fetcher := &concurrentScriptTestFetcher{
		fetchReleaseByPath: map[string]<-chan struct{}{
			"/slow-blocking.js": blockingFetchRelease,
		},
		bodies: map[string][]byte{
			"/throw-async.js": []byte(`throw new Error("async boom")`),
			"/slow-blocking.js": []byte(`globalThis.blockingScriptRan = true`),
		},
	}
	var executionOrder []string
	var diagnosticPhase atomic.Value
	diagnosticPhase.Store("test setup")
	page := newInitializedPipelineTestPage(t, http.DefaultClient, "parser-pipeline-ExecuteDocumentScriptsPumpsAsyncExecutionFailureAndMicrotasksDuringParserBlockingFetch")
	page.pipeline = pagePipeline{
		fetcher: fetcher,
		scriptExecutor: ScriptExecutorFunc(func(ctx context.Context, execution ScriptExecution) error {
			if !execution.Record.External { return (headlessJSScriptExecutor{}).Execute(ctx, execution) }
			// Script records can lack a resolved URL on error/partial pipeline paths.
			// Keep this diagnostic test executor nil-safe instead of panicking while
			// trying to classify the script being executed.
			path := ""
			if execution.Record.SourceURL != nil {
				path = execution.Record.SourceURL.Path
			}
			if path == "" {
				return errors.New("external script execution has no source URL")
			}
			if path == "/slow-blocking.js" {
				diagnosticPhase.Store("parser-blocking executor entered")
				runtime, ok := execution.Runtime.(*headlessjs.Runtime)
				if !ok || runtime == nil { return errors.New("unexpected or nil runtime") }
				microtaskState := runtime.Get("asyncErrorMicrotask")
				eventState := runtime.Get("asyncErrorEvents")
				// Runtime.Get returns a Go nil Value for an absent global binding.
				// Preserve both observations in the failure so the next local run
				// distinguishes a missed error event from a missed microtask job.
				eventCount, microtaskValue := "<missing>", "<missing>"
				if eventState != nil { eventCount = eventState.String() }
				if microtaskState != nil { microtaskValue = microtaskState.String() }
				if microtaskState == nil || !microtaskState.ToBoolean() {
					return fmt.Errorf("parser-blocking script began before async error-listener microtask (error events=%s, microtask=%s)", eventCount, microtaskValue)
				}
				executionOrder = append(executionOrder, "blocking")
			}
			if path == "/throw-async.js" {
				diagnosticPhase.Store("async executor entered")
				executionOrder = append(executionOrder, "async")
			}
			executeErr := (headlessJSScriptExecutor{}).Execute(ctx, execution)
			if path == "/throw-async.js" {
				// Release the parser-blocking fetch only after the async script
				// (including its thrown exception) has completed on the owner.
				releaseBlockingFetch()
				diagnosticPhase.Store("async executor returned")
			} else if path == "/slow-blocking.js" {
				diagnosticPhase.Store("parser-blocking executor returned")
			}
			return executeErr
		}),
	}
	candidate, err := newNavigationCandidate(context.Background(), 1015)
	if err != nil {
		t.Fatalf("create navigation candidate: %v", err)
	}
	defer candidate.close()
	listener := newScriptTextNode(`globalThis.lifecycle = []; document.addEventListener("DOMContentLoaded", function() { lifecycle.push("DOMContentLoaded"); });`)
	bad := &xhtml.Node{Type: xhtml.ElementNode, Data: "script", Attr: []xhtml.Attribute{{Key: "src", Val: "/throw-async.js"}, {Key: "async", Val: ""}}}
	blocking := &xhtml.Node{Type: xhtml.ElementNode, Data: "script", Attr: []xhtml.Attribute{{Key: "src", Val: "/slow-blocking.js"}}}
	listener.NextSibling, bad.PrevSibling = bad, listener
	bad.NextSibling, blocking.PrevSibling = blocking, bad
	body := &xhtml.Node{Type: xhtml.ElementNode, Data: "body", FirstChild: listener, LastChild: blocking}
	listener.Parent, bad.Parent, blocking.Parent = body, body, body
	html := &xhtml.Node{Type: xhtml.ElementNode, Data: "html", FirstChild: body, LastChild: body}
	body.Parent = html
	doc := &Document{root: html}
	baseURL, _ := url.Parse("https://example.test/index.html")
	session, err := page.newParserScriptExecutionSession(doc, baseURL, 1015)
	if err != nil {
		t.Fatalf("create parser script session: %v", err)
	}
	defer session.owner.close()
	candidate.runtimeOwner = session.owner
	_, err = session.owner.do(context.Background(), func(runtime *headlessjs.Runtime) (any, error) {
		target, ok := session.bridge.elementValue(&Element{node: bad, document: doc}).(*headlessjs.Object)
		if !ok {
			return nil, errors.New("async script element did not resolve to an EventTarget")
		}
		handler, runErr := runtime.RunString(`(function() {
			globalThis.asyncErrorEvents = (globalThis.asyncErrorEvents || 0) + 1;
			queueMicrotask(function() {
				globalThis.asyncErrorMicrotask = true;
			});
		})`)
		if runErr != nil {
			return nil, runErr
		}
		addEventListener, ok := headlessjs.AssertFunction(target.Get("addEventListener"))
		if !ok {
			return nil, errors.New("async script element does not expose addEventListener")
		}
		_, listenErr := addEventListener(target, runtime.ToValue("error"), handler)
		return nil, listenErr
	})
	if err != nil {
		t.Fatalf("install async error listener: %v", err)
	}

	// Capture the live scheduler state before the package-level test timeout
	// aborts this regression. Keep this failure-only watchdog local to the test.
	diagnosticDone := make(chan struct{})
	diagnosticExited := make(chan struct{})
	defer func() {
		close(diagnosticDone)
		<-diagnosticExited
	}()
	go func() {
		defer close(diagnosticExited)
		select {
		case <-diagnosticDone:
			return
		case <-time.After(7 * time.Second):
		}
		fetcher.mu.Lock()
		started := append([]string(nil), fetcher.fetchStartedPaths...)
		active, maxActive := fetcher.active, fetcher.maxActive
		fetcher.mu.Unlock()
		ownerDone := false
		select {
		case <-session.owner.done:
			ownerDone = true
		default:
		}
		buf := make([]byte, 1<<20)
		n := runtime.Stack(buf, true)
		t.Logf("\n--- async script failure diagnostic ---\nphase=%v\nowner{generation=%d executing=%t done=%t queue=%d/%d completionSequence=%d requests=%d}\nfetcher{active=%d maxActive=%d started=%v}\n--- all goroutines ---\n%s\n--- end goroutines ---",
			diagnosticPhase.Load(), session.owner.generation, session.owner.executing.Load(), ownerDone,
			len(session.owner.completions), cap(session.owner.completions), session.owner.completionSequence.Load(), len(session.owner.requests),
			active, maxActive, started, buf[:n])
	}()

	diagnosticPhase.Store("executeDocumentScripts entered")
	owner, err := page.executeDocumentScripts(context.Background(), doc, baseURL, 1015, candidate, session)
	diagnosticPhase.Store("executeDocumentScripts returned")
	if err != nil {
		t.Fatalf("execute document scripts: %v", err)
	}
	if got, want := strings.Join(executionOrder, "|"), "async|blocking"; got != want {
		t.Fatalf("script execution order = %q, want %q", got, want)
	}
	value, err := owner.do(context.Background(), func(runtime *headlessjs.Runtime) (any, error) {
		result, runErr := runtime.RunString(`[asyncErrorEvents === 1, asyncErrorMicrotask, blockingScriptRan, lifecycle.join("|")]`)
		if runErr != nil {
			return nil, runErr
		}
		return result.Export(), nil
	})
	if err != nil {
		t.Fatalf("read async exception lifecycle state: %v", err)
	}
	state := value.([]interface{})
	if !state[0].(bool) {
		t.Fatalf("async error events = %v, want exactly one", state[0])
	}
	if !state[1].(bool) {
		t.Fatal("async error-listener microtask was not checkpointed before parser-blocking execution")
	}
	if !state[2].(bool) {
		t.Fatal("parser-blocking script did not execute after async exception")
	}
	if got, want := state[3].(string), "DOMContentLoaded"; got != want {
		t.Fatalf("lifecycle order = %q, want %q", got, want)
	}
}


func TestExecuteDocumentScriptsDoesNotCommitReadyAsyncResultAfterCancellation(t *testing.T) {
	fetcher := &concurrentScriptTestFetcher{
		fetchStarted: make(chan struct{}),
		fetchRelease: make(chan struct{}),
		fetchCompleted: make(chan string, 1),
		bodies: map[string][]byte{
			"/async.js": []byte(`globalThis.cancelledAsyncScriptRan = true`),
		},
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var session *parserScriptExecutionSession
	var asyncExecuted atomic.Bool
	page := newInitializedPipelineTestPage(t, http.DefaultClient, "parser-pipeline-ExecuteDocumentScriptsDoesNotCommitReadyAsyncResultAfterCancellation")
	page.pipeline = pagePipeline{
		fetcher: fetcher,
		scriptExecutor: ScriptExecutorFunc(func(execCtx context.Context, execution ScriptExecution) error {
			if !execution.Record.External {
				// Hold the Runtime owner until the async response has been fetched
				// and its worker has exited. This makes the cancellation boundary
				// deterministic without observing the owner's private queue.
				select {
				case <-fetcher.fetchStarted:
				case <-time.After(time.Second):
					return errors.New("async fetch did not start")
				}
				close(fetcher.fetchRelease)
				select {
				case path := <-fetcher.fetchCompleted:
					if path != "/async.js" {
						return fmt.Errorf("completed async fetch path = %q, want /async.js", path)
					}
				case <-time.After(time.Second):
					return errors.New("async fetch did not produce a completed response")
				}
				deadline := time.Now().Add(time.Second)
				for {
					fetcher.mu.Lock()
					active := fetcher.active
					fetcher.mu.Unlock()
					if active == 0 {
						break
					}
					if time.Now().After(deadline) {
						return errors.New("async fetch worker did not finish after producing its response")
					}
					time.Sleep(time.Millisecond)
				}
				cancel()
				return nil
			}
			if execution.Record.SourceURL != nil && execution.Record.SourceURL.Path == "/async.js" {
				asyncExecuted.Store(true)
			}
			return nil
		}),
	}
	page.navigation = navigationController{sequence: 1017}
	candidate, err := newNavigationCandidate(context.Background(), 1016)
	if err != nil {
		t.Fatalf("create navigation candidate: %v", err)
	}
	defer candidate.close()
	async := &xhtml.Node{Type: xhtml.ElementNode, Data: "script", Attr: []xhtml.Attribute{
		{Key: "src", Val: "/async.js"}, {Key: "async", Val: ""},
	}}
	blocking := newScriptTextNode("globalThis.parserScriptRan = true")
	async.NextSibling, blocking.PrevSibling = blocking, async
	body := &xhtml.Node{Type: xhtml.ElementNode, Data: "body", FirstChild: async, LastChild: blocking}
	async.Parent, blocking.Parent = body, body
	html := &xhtml.Node{Type: xhtml.ElementNode, Data: "html", FirstChild: body, LastChild: body}
	body.Parent = html
	doc := &Document{root: html}
	baseURL, _ := url.Parse("https://example.test/index.html")
	session, err = page.newParserScriptExecutionSession(doc, baseURL, 1016)
	if err != nil {
		t.Fatalf("create parser script session: %v", err)
	}
	defer session.owner.close()
	candidate.runtimeOwner = session.owner
	_, err = page.executeDocumentScripts(ctx, doc, baseURL, 1016, candidate, session)
	if err == nil || !errors.Is(err, context.Canceled) {
		t.Fatalf("execution error = %v, want context cancellation", err)
	}
	if asyncExecuted.Load() {
		t.Fatal("async script executed after navigation cancellation")
	}
	if len(candidate.loadedResources) != 0 {
		t.Fatalf("canceled async result committed %d candidate resources", len(candidate.loadedResources))
	}
	fetcher.mu.Lock()
	active := fetcher.active
	fetcher.mu.Unlock()
	if active != 0 {
		t.Fatalf("fetch workers still active after cancellation returned: %d", active)
	}
}


func TestStartAsyncScriptResourceFetchesTreatsCompletionQueueFullAsFatal(t *testing.T) {
	fetcher := &concurrentScriptTestFetcher{
		fetchStarted: make(chan struct{}),
		bodies: map[string][]byte{"/queue-full.js": []byte("globalThis.shouldNotRun = true")},
	}
	page := &Page{pipeline: pagePipeline{fetcher: fetcher},
	}
	owner, err := newPageRuntimeOwnerForGeneration(context.Background(), 1018, nil)
	if err != nil {
		t.Fatalf("create Runtime owner: %v", err)
	}
	defer owner.close()

	ownerEntered := make(chan struct{})
	releaseOwner := make(chan struct{})
	var releaseOwnerOnce sync.Once
	releaseOwnerFunc := func() { releaseOwnerOnce.Do(func() { close(releaseOwner) }) }
	defer releaseOwnerFunc()
	ownerCallDone := make(chan error, 1)
	go func() {
		_, callErr := owner.do(context.Background(), func(*headlessjs.Runtime) (any, error) {
			close(ownerEntered)
			<-releaseOwner
			return nil, nil
		})
		ownerCallDone <- callErr
	}()
	select {
	case <-ownerEntered:
	case <-time.After(time.Second):
		t.Fatal("Runtime owner did not enter blocking request")
	}

	// Keep the owner occupied while filling its bounded host-completion queue.
	for i := 0; i < cap(owner.completions); i++ {
		id := owner.completionSequence.Add(1)
		if err := owner.enqueueHostCompletion(pageRuntimeHostCompletion{
			generation: owner.generation,
			id: id,
			kind: "queue-saturation-test",
			apply: func(*headlessjs.Runtime, any, error) {},
		}); err != nil {
			t.Fatalf("fill completion queue at slot %d: %v", i, err)
		}
	}
	if got := len(owner.completions); got != cap(owner.completions) {
		t.Fatalf("queued completions = %d, want capacity %d", got, cap(owner.completions))
	}

	baseURL, _ := url.Parse("https://example.test/index.html")
	results, done, err := page.startAsyncScriptResourceFetches(
		context.Background(), owner, []pageScript{{src: "/queue-full.js"}},
		baseURL, NewResourceBudget(1024), 1024,
	)
	if err != nil {
		t.Fatalf("start async fetches: %v", err)
	}
	select {
	case <-fetcher.fetchStarted:
	case <-time.After(time.Second):
		t.Fatal("async resource fetch did not start")
	}

	select {
	case result := <-results:
		if !errors.Is(result.err, errPageRuntimeOwnerCompletionQueueFull) {
			t.Fatalf("completion failure = %v, want queue-full error", result.err)
		}
		if isRecoverableClassicScriptFailure(result.err) {
			t.Fatal("completion queue saturation was classified as a recoverable script failure")
		}
		if result.fetched == nil {
			t.Fatal("successfully fetched resource was lost from the terminal result")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("queue-full terminal result was not delivered")
	}
	select {
	case coordinatorErr := <-done:
		if coordinatorErr != nil {
			t.Fatalf("coordinator reported unexpected parent-context error: %v", coordinatorErr)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("async fetch coordinator did not join after queue saturation")
	}
	fetcher.mu.Lock()
	active := fetcher.active
	fetcher.mu.Unlock()
	if active != 0 {
		t.Fatalf("fetch workers still active after queue saturation: %d", active)
	}

	releaseOwnerFunc()
	select {
	case err := <-ownerCallDone:
		if err != nil {
			t.Fatalf("release Runtime owner request: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Runtime owner did not finish after release")
	}
	owner.close()
}



func TestExecuteDocumentScriptsTreatsCompletionQueueFullAsNavigationFatal(t *testing.T) {
	fetcher := &concurrentScriptTestFetcher{
		fetchStarted: make(chan struct{}),
		bodies: map[string][]byte{"/queue-full-navigation.js": []byte("globalThis.mustNotExecute = true")},
	}
	page := newInitializedPipelineTestPage(t, http.DefaultClient, "parser-completion-queue-full-test")
	page.pipeline.fetcher = fetcher
	candidate, err := newNavigationCandidate(context.Background(), 1022)
	if err != nil {
		t.Fatalf("create navigation candidate: %v", err)
	}
	defer candidate.close()

	script := &xhtml.Node{Type: xhtml.ElementNode, Data: "script", Attr: []xhtml.Attribute{
		{Key: "src", Val: "/queue-full-navigation.js"}, {Key: "async", Val: ""},
	}}
	body := &xhtml.Node{Type: xhtml.ElementNode, Data: "body", FirstChild: script, LastChild: script}
	script.Parent = body
	html := &xhtml.Node{Type: xhtml.ElementNode, Data: "html", FirstChild: body, LastChild: body}
	body.Parent = html
	doc := &Document{root: html}
	baseURL, _ := url.Parse("https://example.test/index.html")
	session, err := page.newParserScriptExecutionSession(doc, baseURL, candidate.sequence)
	if err != nil {
		t.Fatalf("create parser script session: %v", err)
	}
	candidate.runtimeOwner = session.owner

	ownerEntered := make(chan struct{})
	releaseOwner := make(chan struct{})
	var releaseOnce sync.Once
	release := func() { releaseOnce.Do(func() { close(releaseOwner) }) }
	defer release()
	ownerDone := make(chan error, 1)
	go func() {
		_, callErr := session.owner.do(context.Background(), func(*headlessjs.Runtime) (any, error) {
			close(ownerEntered)
			<-releaseOwner
			return nil, nil
		})
		ownerDone <- callErr
	}()
	select {
	case <-ownerEntered:
	case <-time.After(time.Second):
		t.Fatal("Runtime owner did not enter blocking request")
	}

	for i := 0; i < cap(session.owner.completions); i++ {
		if err := session.owner.enqueueNextHostCompletion(pageRuntimeHostCompletion{
			generation: session.owner.generation,
			kind: "queue-saturation-test",
			apply: func(*headlessjs.Runtime, any, error) {},
		}); err != nil {
			t.Fatalf("fill completion queue at slot %d: %v", i, err)
		}
	}

	type executionResult struct {
		owner *pageRuntimeOwner
		err error
	}
	executionDone := make(chan executionResult, 1)
	go func() {
		resultOwner, executionErr := page.executeDocumentScripts(context.Background(), doc, baseURL, candidate.sequence, candidate, session)
		executionDone <- executionResult{owner: resultOwner, err: executionErr}
	}()
	var result executionResult
	select {
	case result = <-executionDone:
	case <-time.After(2 * time.Second):
		// If the failure were misclassified as recoverable, the scheduler
		// would try to dispatch a script error event on the deliberately
		// blocked owner. Release it so the test can fail cleanly, not hang.
		release()
		select {
		case result = <-executionDone:
			t.Fatalf("script scheduler blocked on Runtime owner while handling queue saturation; eventual error = %v", result.err)
		case <-time.After(2 * time.Second):
			t.Fatal("script scheduler did not return after releasing Runtime owner")
		}
	}
	if !errors.Is(result.err, errPageRuntimeOwnerCompletionQueueFull) {
		t.Fatalf("script execution error = %v, want navigation-fatal completion queue-full error", result.err)
	}
	if isRecoverableClassicScriptFailure(result.err) {
		t.Fatal("completion queue saturation was treated as a recoverable script failure")
	}
	if len(candidate.loadedResources) != 0 {
		t.Fatalf("navigation committed %d resources after completion queue saturation", len(candidate.loadedResources))
	}
	fetcher.mu.Lock()
	activeFetches := fetcher.active
	fetcher.mu.Unlock()
	if activeFetches != 0 {
		t.Fatalf("fetch workers still active after navigation failure: %d", activeFetches)
	}

	release()
	select {
	case ownerErr := <-ownerDone:
		if ownerErr != nil {
			t.Fatalf("release Runtime owner request: %v", ownerErr)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Runtime owner did not finish after release")
	}
}


func TestPageRuntimeOwnerCompletionDeduplicationWindowBoundary(t *testing.T) {
	owner, err := newPageRuntimeOwnerForGeneration(context.Background(), 1023, nil)
	if err != nil {
		t.Fatalf("create Runtime owner: %v", err)
	}
	defer owner.close()

	entered := make(chan struct{})
	release := make(chan struct{})
	var releaseOnce sync.Once
	releaseOwner := func() { releaseOnce.Do(func() { close(release) }) }
	defer releaseOwner()
	requestDone := make(chan error, 1)
	go func() {
		_, requestErr := owner.do(context.Background(), func(*headlessjs.Runtime) (any, error) {
			close(entered)
			<-release
			return nil, nil
		})
		requestDone <- requestErr
	}()
	select {
	case <-entered:
	case <-time.After(time.Second):
		t.Fatal("owner did not enter blocking request")
	}

	var applied atomic.Int32
	for _, id := range []uint64{1, 256, 1, 257, 1} {
		if err := owner.enqueueHostCompletion(pageRuntimeHostCompletion{
			generation: 1023,
			id: id,
			kind: "dedup-window-boundary",
			apply: func(*headlessjs.Runtime, any, error) { applied.Add(1) },
		}); err != nil {
			t.Fatalf("enqueue completion %d: %v", id, err)
		}
	}

	releaseOwner()
	select {
	case requestErr := <-requestDone:
		if requestErr != nil {
			t.Fatalf("blocking owner request: %v", requestErr)
		}
	case <-time.After(time.Second):
		t.Fatal("owner did not resume after release")
	}
	deadline := time.After(time.Second)
	for len(owner.completions) != 0 {
		select {
		case <-deadline:
			t.Fatal("owner did not drain deduplication boundary completions")
		case <-time.After(time.Millisecond):
		}
	}
	if _, err := owner.do(context.Background(), func(*headlessjs.Runtime) (any, error) {
		return nil, nil
	}); err != nil {
		t.Fatalf("owner barrier request: %v", err)
	}
	if got := applied.Load(); got != 3 {
		t.Fatalf("completion apply count = %d, want 3 (IDs 1, 256, and 257 exactly once)", got)
	}
}


func TestPageRuntimeOwnerCompletionDeduplicationNearUint64Maximum(t *testing.T) {
	owner, err := newPageRuntimeOwnerForGeneration(context.Background(), 1024, nil)
	if err != nil {
		t.Fatalf("create Runtime owner: %v", err)
	}
	defer owner.close()

	entered := make(chan struct{})
	release := make(chan struct{})
	var releaseOnce sync.Once
	releaseOwner := func() { releaseOnce.Do(func() { close(release) }) }
	defer releaseOwner()

	requestDone := make(chan error, 1)
	go func() {
		_, requestErr := owner.do(context.Background(), func(*headlessjs.Runtime) (any, error) {
			close(entered)
			<-release
			return nil, nil
		})
		requestDone <- requestErr
	}()
	select {
	case <-entered:
	case <-time.After(time.Second):
		t.Fatal("owner did not enter blocking request")
	}

	maxID := ^uint64(0)
	var applied atomic.Int32
	for _, id := range []uint64{maxID - 256, maxID - 1, maxID - 256, maxID, maxID - 1, maxID} {
		if err := owner.enqueueHostCompletion(pageRuntimeHostCompletion{
			generation: 1024,
			id:         id,
			kind:       "max-id-dedup-boundary",
			apply:      func(*headlessjs.Runtime, any, error) { applied.Add(1) },
		}); err != nil {
			t.Fatalf("enqueue completion %d: %v", id, err)
		}
	}

	releaseOwner()
	select {
	case requestErr := <-requestDone:
		if requestErr != nil {
			t.Fatalf("blocking owner request: %v", requestErr)
		}
	case <-time.After(time.Second):
		t.Fatal("owner did not resume after release")
	}

	deadline := time.After(time.Second)
	for len(owner.completions) != 0 {
		select {
		case <-deadline:
			t.Fatal("owner did not drain maximum-ID completions")
		case <-time.After(time.Millisecond):
		}
	}
	if _, err := owner.do(context.Background(), func(*headlessjs.Runtime) (any, error) { return nil, nil }); err != nil {
		t.Fatalf("owner barrier request: %v", err)
	}
	if got := applied.Load(); got != 3 {
		t.Fatalf("completion apply count = %d, want 3 (maximum-256, maximum-1, maximum)", got)
	}
}
func TestStartAsyncScriptResourceFetchesRejectsClosedOwnerBeforeStartingFetches(t *testing.T) {
	fetcher := &concurrentScriptTestFetcher{}
	page := &Page{pipeline: pagePipeline{fetcher: fetcher}}
	owner, err := newPageRuntimeOwnerForGeneration(context.Background(), 1024, nil)
	if err != nil {
		t.Fatalf("create Runtime owner: %v", err)
	}
	owner.close()

	baseURL, _ := url.Parse("https://example.test/index.html")
	results, done, err := page.startAsyncScriptResourceFetches(
		context.Background(), owner,
		[]pageScript{{src: "/must-not-fetch.js", order: 0}},
		baseURL, NewResourceBudget(1024), 1024,
	)
	if !errors.Is(err, errPageRuntimeOwnerClosed) {
		t.Fatalf("start async fetches with closed owner error = %v, want owner-closed", err)
	}
	if results != nil || done != nil {
		t.Fatalf("closed-owner start returned channels (%v, %v), want nil channels", results, done)
	}
	fetcher.mu.Lock()
	started := append([]string(nil), fetcher.fetchStartedPaths...)
	active := fetcher.active
	fetcher.mu.Unlock()
	if len(started) != 0 || active != 0 {
		t.Fatalf("fetches started after Runtime owner shutdown: paths=%v active=%d", started, active)
	}
}

func TestStartAsyncScriptResourceFetchesRejectsCancellationDuringCapabilityCheck(t *testing.T) {
	baseFetcher := &concurrentScriptTestFetcher{fetchStarted: make(chan struct{})}
	fetcher := &gatedConcurrentScriptTestFetcher{
		concurrentScriptTestFetcher: baseFetcher,
		supportsEntered: make(chan struct{}),
		supportsRelease: make(chan struct{}),
	}
	page := &Page{pipeline: pagePipeline{fetcher: fetcher}}
	owner, err := newPageRuntimeOwnerForGeneration(context.Background(), 1031, nil)
	if err != nil {
		t.Fatalf("create Runtime owner: %v", err)
	}
	defer owner.close()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	baseURL, _ := url.Parse("https://example.test/index.html")
	type startResult struct {
		results <-chan completedScriptFetch
		done <-chan error
		err error
	}
	started := make(chan startResult, 1)
	go func() {
		results, done, startErr := page.startAsyncScriptResourceFetches(
			ctx, owner, []pageScript{{src: "/must-not-fetch.js"}},
			baseURL, NewResourceBudget(1024), 1024,
		)
		started <- startResult{results: results, done: done, err: startErr}
	}()
	select {
	case <-fetcher.supportsEntered:
	case <-time.After(time.Second):
		close(fetcher.supportsRelease)
		t.Fatal("startup did not reach concurrent-fetch capability check")
	}
	cancel()
	close(fetcher.supportsRelease)
	select {
	case result := <-started:
		if !errors.Is(result.err, context.Canceled) {
			t.Fatalf("startup error = %v, want context.Canceled", result.err)
		}
		if result.results != nil || result.done != nil {
			t.Fatal("canceled startup returned worker channels")
		}
	case <-time.After(time.Second):
		t.Fatal("startup did not return after capability check was released")
	}
	select {
	case <-fetcher.fetchStarted:
		t.Fatal("network fetch started after caller cancellation")
	default:
	}
	baseFetcher.mu.Lock()
	startedPaths := append([]string(nil), baseFetcher.fetchStartedPaths...)
	active := baseFetcher.active
	baseFetcher.mu.Unlock()
	if len(startedPaths) != 0 || active != 0 {
		t.Fatalf("fetcher started work after cancellation: paths=%v active=%d", startedPaths, active)
	}
}

func TestStartAsyncScriptResourceFetchesRejectsOwnerShutdownDuringCapabilityCheck(t *testing.T) {
	baseFetcher := &concurrentScriptTestFetcher{fetchStarted: make(chan struct{})}
	fetcher := &gatedConcurrentScriptTestFetcher{
		concurrentScriptTestFetcher: baseFetcher,
		supportsEntered: make(chan struct{}),
		supportsRelease: make(chan struct{}),
	}
	page := &Page{pipeline: pagePipeline{fetcher: fetcher}}
	owner, err := newPageRuntimeOwnerForGeneration(context.Background(), 1032, nil)
	if err != nil {
		t.Fatalf("create Runtime owner: %v", err)
	}
	baseURL, _ := url.Parse("https://example.test/index.html")
	type startResult struct {
		results <-chan completedScriptFetch
		done <-chan error
		err error
	}
	started := make(chan startResult, 1)
	go func() {
		results, done, startErr := page.startAsyncScriptResourceFetches(
			context.Background(), owner, []pageScript{{src: "/must-not-fetch.js"}},
			baseURL, NewResourceBudget(1024), 1024,
		)
		started <- startResult{results: results, done: done, err: startErr}
	}()
	select {
	case <-fetcher.supportsEntered:
	case <-time.After(time.Second):
		owner.close()
		close(fetcher.supportsRelease)
		t.Fatal("startup did not reach concurrent-fetch capability check")
	}
	owner.close()
	close(fetcher.supportsRelease)
	select {
	case result := <-started:
		if !errors.Is(result.err, errPageRuntimeOwnerClosed) {
			t.Fatalf("startup error = %v, want Runtime owner closed", result.err)
		}
		if result.results != nil || result.done != nil {
			t.Fatal("owner-closed startup returned worker channels")
		}
	case <-time.After(time.Second):
		t.Fatal("startup did not return after capability check was released")
	}
	select {
	case <-fetcher.fetchStarted:
		t.Fatal("network fetch started after Runtime owner shutdown")
	default:
	}
	baseFetcher.mu.Lock()
	startedPaths := append([]string(nil), baseFetcher.fetchStartedPaths...)
	active := baseFetcher.active
	baseFetcher.mu.Unlock()
	if len(startedPaths) != 0 || active != 0 {
		t.Fatalf("fetcher started work after owner shutdown: paths=%v active=%d", startedPaths, active)
	}
}

func TestStartAsyncScriptResourceFetchesRejectsCanceledContextBeforeStartingFetches(t *testing.T) {
	fetcher := &concurrentScriptTestFetcher{
		fetchStarted: make(chan struct{}),
	}
	page := &Page{pipeline: pagePipeline{fetcher: fetcher}}
	owner, err := newPageRuntimeOwnerForGeneration(context.Background(), 1022, nil)
	if err != nil {
		t.Fatalf("create Runtime owner: %v", err)
	}
	defer owner.close()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	baseURL, _ := url.Parse("https://example.test/index.html")
	results, done, err := page.startAsyncScriptResourceFetches(
		ctx, owner,
		[]pageScript{{src: "/must-not-fetch.js", order: 0}},
		baseURL, NewResourceBudget(1024), 1024,
	)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("start async fetches with canceled context error = %v, want context.Canceled", err)
	}
	if results != nil || done != nil {
		t.Fatalf("canceled-context start returned channels (%v, %v), want nil channels", results, done)
	}
	select {
	case <-fetcher.fetchStarted:
		t.Fatal("fetch started after caller context was already canceled")
	default:
	}
	fetcher.mu.Lock()
	started := append([]string(nil), fetcher.fetchStartedPaths...)
	active := fetcher.active
	fetcher.mu.Unlock()
	if len(started) != 0 || active != 0 {
		t.Fatalf("fetches started with canceled context: paths=%v active=%d", started, active)
	}
}

func TestStartAsyncScriptResourceFetchesOverridesLateFetcherErrorAfterOwnerCloses(t *testing.T) {
	fetcher := &concurrentScriptTestFetcher{
		fetchStarted: make(chan struct{}),
		fetchRelease: make(chan struct{}),
		ignoreCancellation: map[string]bool{"/late-error.js": true},
		failures: map[string]error{"/late-error.js": errors.New("late transport failure")},
	}
	page := &Page{pipeline: pagePipeline{fetcher: fetcher}}
	owner, err := newPageRuntimeOwnerForGeneration(context.Background(), 1021, nil)
	if err != nil {
		t.Fatalf("create Runtime owner: %v", err)
	}

	baseURL, _ := url.Parse("https://example.test/index.html")
	results, done, err := page.startAsyncScriptResourceFetches(
		context.Background(), owner,
		[]pageScript{{src: "/late-error.js", order: 0}},
		baseURL, NewResourceBudget(1024), 1024,
	)
	if err != nil {
		owner.close()
		t.Fatalf("start async fetches: %v", err)
	}
	select {
	case <-fetcher.fetchStarted:
	case <-time.After(time.Second):
		owner.close()
		close(fetcher.fetchRelease)
		t.Fatal("late-error fetch did not start")
	}

	closed := make(chan struct{})
	go func() {
		owner.close()
		close(closed)
	}()
	select {
	case <-closed:
	case <-time.After(time.Second):
		close(fetcher.fetchRelease)
		owner.close()
		t.Fatal("Runtime owner did not close while fetcher ignored cancellation")
	}
	// Let the fetcher return an ordinary error only after Runtime shutdown.
	close(fetcher.fetchRelease)

	select {
	case result := <-results:
		if !errors.Is(result.err, errPageRuntimeOwnerClosed) {
			t.Fatalf("late fetch result error = %v, want Runtime owner closed", result.err)
		}
	case <-time.After(time.Second):
		t.Fatal("late fetch did not publish a terminal owner-closed result")
	}
	if err := <-done; err != nil {
		t.Fatalf("fetch coordinator error = %v, want nil", err)
	}
	fetcher.mu.Lock()
	active := fetcher.active
	fetcher.mu.Unlock()
	if active != 0 {
		t.Fatalf("active fetch workers after late return = %d, want 0", active)
	}
}

func TestStartAsyncScriptResourceFetchesReportsOwnerClosedForUnclaimedJobs(t *testing.T) {
	fetcher := &concurrentScriptTestFetcher{fetchRelease: make(chan struct{})}
	page := &Page{pipeline: pagePipeline{fetcher: fetcher}}
	owner, err := newPageRuntimeOwnerForGeneration(context.Background(), 1022, nil)
	if err != nil {
		t.Fatalf("create Runtime owner: %v", err)
	}
	defer owner.close()

	const jobCount = maxConcurrentScriptFetches + 2
	scripts := make([]pageScript, jobCount)
	for i := range scripts {
		scripts[i] = pageScript{src: fmt.Sprintf("/unclaimed-%d.js", i), order: i}
	}
	baseURL, _ := url.Parse("https://example.test/index.html")
	results, done, err := page.startAsyncScriptResourceFetches(
		context.Background(), owner, scripts, baseURL, NewResourceBudget(4096), 4096,
	)
	if err != nil {
		t.Fatalf("start async fetches: %v", err)
	}

	deadline := time.After(time.Second)
	for {
		fetcher.mu.Lock()
		active := fetcher.active
		fetcher.mu.Unlock()
		if active == maxConcurrentScriptFetches {
			break
		}
		select {
		case <-deadline:
			owner.close()
			t.Fatalf("active fetch workers did not reach concurrency limit")
		case <-time.After(time.Millisecond):
		}
	}

	// The remaining jobs are still queued when owner shutdown cancels the
	// bounded worker pool. They must receive the same terminal owner error
	// as workers whose in-flight fetches are canceled.
	owner.close()
	seen := make(map[string]bool, jobCount)
	for i := 0; i < jobCount; i++ {
		select {
		case result := <-results:
			if !errors.Is(result.err, errPageRuntimeOwnerClosed) {
				t.Fatalf("result for %q error = %v, want Runtime owner closed", result.script.src, result.err)
			}
			if seen[result.script.src] {
				t.Fatalf("duplicate terminal result for %q", result.script.src)
			}
			seen[result.script.src] = true
		case <-time.After(time.Second):
			t.Fatalf("received %d/%d terminal results after owner shutdown", i, jobCount)
		}
	}
	if len(seen) != jobCount {
		t.Fatalf("distinct terminal results = %d, want %d", len(seen), jobCount)
	}
	if err := <-done; err != nil {
		t.Fatalf("fetch coordinator error = %v, want nil", err)
	}
	fetcher.mu.Lock()
	active := fetcher.active
	fetcher.mu.Unlock()
	if active != 0 {
		t.Fatalf("active fetch workers after owner shutdown = %d, want 0", active)
	}
}

func TestStartAsyncScriptResourceFetchesCancelsInFlightFetchWhenOwnerCloses(t *testing.T) {
	fetcher := &concurrentScriptTestFetcher{
		fetchStarted: make(chan struct{}),
		fetchRelease: make(chan struct{}),
	}
	page := &Page{pipeline: pagePipeline{fetcher: fetcher}}
	owner, err := newPageRuntimeOwnerForGeneration(context.Background(), 1023, nil)
	if err != nil {
		t.Fatalf("create Runtime owner: %v", err)
	}
	baseURL, _ := url.Parse("https://example.test/index.html")
	results, done, err := page.startAsyncScriptResourceFetches(
		context.Background(), owner,
		[]pageScript{{src: "/owner-close.js", order: 0}},
		baseURL, NewResourceBudget(1024), 1024,
	)
	if err != nil {
		owner.close()
		t.Fatalf("start async fetches: %v", err)
	}
	select {
	case <-fetcher.fetchStarted:
	case <-time.After(time.Second):
		owner.close()
		t.Fatal("async fetch did not start")
	}

	closed := make(chan struct{})
	go func() {
		owner.close()
		close(closed)
	}()
	select {
	case <-closed:
	case <-time.After(time.Second):
		close(fetcher.fetchRelease)
		owner.close()
		t.Fatal("Runtime owner close did not cancel and join the in-flight fetch")
	}
	select {
	case result, open := <-results:
		if !open {
			t.Fatal("async result stream closed without a terminal fetch result")
		}
		if result.script.src != "/owner-close.js" {
			t.Fatalf("result script = %q, want /owner-close.js", result.script.src)
		}
		if !errors.Is(result.err, errPageRuntimeOwnerClosed) {
			t.Fatalf("fetch result error = %v, want Runtime owner closed", result.err)
		}
	case <-time.After(time.Second):
		t.Fatal("owner shutdown did not publish a terminal async fetch result")
	}
	if err := <-done; err != nil {
		t.Fatalf("fetch coordinator error = %v, want nil", err)
	}
	fetcher.mu.Lock()
	active := fetcher.active
	fetcher.mu.Unlock()
	if active != 0 {
		t.Fatalf("active fetch workers after owner shutdown = %d, want 0", active)
	}
}

func TestStartAsyncScriptResourceFetchesDeliversCanceledFetchResult(t *testing.T) {
	fetcher := &concurrentScriptTestFetcher{
		fetchStarted: make(chan struct{}),
		fetchRelease: make(chan struct{}),
	}
	page := &Page{pipeline: pagePipeline{fetcher: fetcher},
	}
	owner, err := newPageRuntimeOwnerForGeneration(context.Background(), 1025, nil)
	if err != nil {
		t.Fatalf("create Runtime owner: %v", err)
	}
	defer owner.close()
	baseURL, _ := url.Parse("https://example.test/index.html")
	ctx, cancel := context.WithCancel(context.Background())
	results, done, err := page.startAsyncScriptResourceFetches(ctx, owner,
		[]pageScript{{src: "/cancel-me.js", order: 0}}, baseURL, NewResourceBudget(1024), 1024)
	if err != nil {
		cancel()
		t.Fatalf("start async fetches: %v", err)
	}
	select {
	case <-fetcher.fetchStarted:
	case <-time.After(time.Second):
		cancel()
		t.Fatal("async fetch did not start")
	}
	cancel()
	select {
	case result, open := <-results:
		if !open {
			t.Fatal("async result stream closed without delivering canceled fetch")
		}
		if result.script.src != "/cancel-me.js" {
			t.Fatalf("result script = %q, want /cancel-me.js", result.script.src)
		}
		if !errors.Is(result.err, context.Canceled) {
			t.Fatalf("fetch result error = %v, want context.Canceled", result.err)
		}
	case <-time.After(time.Second):
		t.Fatal("canceled async fetch result was not delivered")
	}
	if err := <-done; !errors.Is(err, context.Canceled) {
		t.Fatalf("fetch coordinator error = %v, want context.Canceled", err)
	}
	fetcher.mu.Lock()
	active := fetcher.active
	fetcher.mu.Unlock()
	if active != 0 {
		t.Fatalf("active fetch workers after cancellation = %d, want 0", active)
	}
}

func TestStartAsyncScriptResourceFetchesPreservesQueuedResultAfterCancellation(t *testing.T) {
	releaseByPath := map[string]chan struct{}{
		"/accepted-a.js": make(chan struct{}),
		"/accepted-b.js": make(chan struct{}),
		"/accepted-c.js": make(chan struct{}),
		"/accepted-d.js": make(chan struct{}),
		"/accepted-e.js": make(chan struct{}),
		"/accepted-f.js": make(chan struct{}),
	}
	released := make(map[string]bool, len(releaseByPath))
	defer func() {
		for path, release := range releaseByPath {
			if !released[path] {
				close(release)
			}
		}
	}()
	fetchReleases := make(map[string]<-chan struct{}, len(releaseByPath))
	for path, release := range releaseByPath {
		fetchReleases[path] = release
	}
	fetcher := &concurrentScriptTestFetcher{fetchReleaseByPath: fetchReleases}
	page := &Page{pipeline: pagePipeline{fetcher: fetcher},
	}
	owner, err := newPageRuntimeOwnerForGeneration(context.Background(), 1026, nil)
	if err != nil {
		t.Fatalf("create Runtime owner: %v", err)
	}
	defer owner.close()

	entered := make(chan struct{})
	release := make(chan struct{})
	requestDone := make(chan error, 1)
	go func() {
		_, requestErr := owner.do(context.Background(), func(*headlessjs.Runtime) (any, error) {
			close(entered)
			<-release
			return nil, nil
		})
		requestDone <- requestErr
	}()
	select {
	case <-entered:
	case <-time.After(time.Second):
		t.Fatal("owner did not enter blocking request")
	}

	baseURL, _ := url.Parse("https://example.test/index.html")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	results, done, err := page.startAsyncScriptResourceFetches(
		ctx, owner, []pageScript{
			{src: "/accepted-a.js", order: 0},
			{src: "/accepted-b.js", order: 1},
			{src: "/accepted-c.js", order: 2},
			{src: "/accepted-d.js", order: 3},
			{src: "/accepted-e.js", order: 4},
			{src: "/accepted-f.js", order: 5},
		},
		baseURL, NewResourceBudget(1024), 1024,
	)
	if err != nil {
		close(release)
		t.Fatalf("start async fetches: %v", err)
	}

	releaseStarted := func(paths []string) {
		for _, path := range paths {
			if !released[path] {
				close(releaseByPath[path])
				released[path] = true
			}
		}
	}
	deadline := time.After(time.Second)
	for {
		fetcher.mu.Lock()
		started := append([]string(nil), fetcher.fetchStartedPaths...)
		fetcher.mu.Unlock()
		if len(started) >= maxConcurrentScriptFetches {
			releaseStarted(started)
			break
		}
		select {
		case <-deadline:
			close(release)
			t.Fatal("initial async fetch workers did not start")
		case <-time.After(time.Millisecond):
		}
	}
	deadline = time.After(time.Second)
	for {
		fetcher.mu.Lock()
		started := append([]string(nil), fetcher.fetchStartedPaths...)
		fetcher.mu.Unlock()
		if len(started) == len(releaseByPath) {
			releaseStarted(started)
			break
		}
		select {
		case <-deadline:
			close(release)
			t.Fatal("remaining async fetch workers did not start after the first batch completed")
		case <-time.After(time.Millisecond):
		}
	}
	deadline = time.After(time.Second)
	for len(owner.completions) != 6 {
		select {
		case <-deadline:
			close(release)
			t.Fatal("all six fetch completions were not accepted by Runtime owner")
		case <-time.After(time.Millisecond):
		}
	}

	cancel()
	// Cancellation must release the coordinator even while the Runtime owner
	// remains blocked. The queued completion itself is still preserved and is
	// delivered when the owner resumes below.
	select {
	case coordinatorErr := <-done:
		if !errors.Is(coordinatorErr, context.Canceled) {
			t.Fatalf("coordinator error before owner release = %v, want context.Canceled", coordinatorErr)
		}
	case <-time.After(time.Second):
		close(release)
		t.Fatal("coordinator waited for queued Runtime handoff after cancellation")
	}

	close(release)
	select {
	case requestErr := <-requestDone:
		if requestErr != nil {
			t.Fatalf("blocking owner request: %v", requestErr)
		}
	case <-time.After(time.Second):
		t.Fatal("owner request did not finish")
	}

	seen := make(map[string]bool, 6)
	for i := 0; i < 6; i++ {
		select {
		case result := <-results:
			if result.err != nil {
				t.Fatalf("accepted completion %q error = %v, want nil", result.script.src, result.err)
			}
			if seen[result.script.src] {
				t.Fatalf("duplicate completion delivered for %q", result.script.src)
			}
			seen[result.script.src] = true
		case <-time.After(time.Second):
			t.Fatalf("accepted completion %d/6 was lost after parent cancellation", i+1)
		}
	}
	for _, src := range []string{"/accepted-a.js", "/accepted-b.js", "/accepted-c.js", "/accepted-d.js", "/accepted-e.js", "/accepted-f.js"} {
		if !seen[src] {
			t.Errorf("accepted completion %q was not delivered", src)
		}
	}
	select {
	case duplicate := <-results:
		t.Fatalf("duplicate terminal result delivered: %#v", duplicate)
	default:
	}
	fetcher.mu.Lock()
	active := fetcher.active
	fetcher.mu.Unlock()
	if active != 0 {
		t.Fatalf("active fetch workers after cancellation = %d, want 0", active)
	}
}
func TestPageRuntimeOwnerAssignsCompletionIDsInQueueOrder(t *testing.T) {
	owner, err := newPageRuntimeOwnerForGeneration(context.Background(), 56, nil)
	if err != nil {
		t.Fatalf("create Runtime owner: %v", err)
	}
	defer owner.close()

	entered := make(chan struct{})
	release := make(chan struct{})
	var releaseOnce sync.Once
	releaseOwner := func() { releaseOnce.Do(func() { close(release) }) }
	defer releaseOwner()
	requestDone := make(chan error, 1)
	go func() {
		_, err := owner.do(context.Background(), func(*headlessjs.Runtime) (any, error) {
			close(entered)
			<-release
			return nil, nil
		})
		requestDone <- err
	}()
	select {
	case <-entered:
	case <-time.After(time.Second):
		t.Fatal("owner did not enter blocking request")
	}

	const producers = 48
	var producerGroup sync.WaitGroup
	producerErrors := make(chan error, producers)
	for i := 0; i < producers; i++ {
		producerGroup.Add(1)
		go func() {
			defer producerGroup.Done()
			if err := owner.enqueueNextHostCompletion(pageRuntimeHostCompletion{
				generation: owner.generation,
				kind: "ordered-producer",
				apply: func(*headlessjs.Runtime, any, error) {},
			}); err != nil {
				producerErrors <- err
			}
		}()
	}
	producerGroup.Wait()
	close(producerErrors)
	for err := range producerErrors {
		t.Errorf("enqueue concurrent completion: %v", err)
	}

	for wantID := uint64(1); wantID <= producers; wantID++ {
		select {
		case completion := <-owner.completions:
			if completion.id != wantID {
				t.Fatalf("completion at queue position %d has ID %d", wantID, completion.id)
			}
		default:
			t.Fatalf("completion queue ended before position %d", wantID)
		}
	}
	if got := owner.completionSequence.Load(); got != producers {
		t.Fatalf("completion sequence = %d, want %d", got, producers)
	}

	releaseOwner()
	select {
	case err := <-requestDone:
		if err != nil {
			t.Fatalf("blocking owner request: %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("owner did not resume after release")
	}
}


func TestPageRuntimeOwnerCompletionIDSequenceExhaustion(t *testing.T) {
	owner, err := newPageRuntimeOwnerForGeneration(context.Background(), 1020, nil)
	if err != nil {
		t.Fatalf("create Runtime owner: %v", err)
	}
	defer owner.close()

	entered := make(chan struct{})
	release := make(chan struct{})
	var releaseOnce sync.Once
	releaseOwner := func() { releaseOnce.Do(func() { close(release) }) }
	defer releaseOwner()
	requestDone := make(chan error, 1)
	go func() {
		_, err := owner.do(context.Background(), func(*headlessjs.Runtime) (any, error) {
			close(entered)
			<-release
			return nil, nil
		})
		requestDone <- err
	}()
	select {
	case <-entered:
	case <-time.After(time.Second):
		t.Fatal("owner did not enter blocking request")
	}

	owner.completionSequence.Store(^uint64(0) - 1)
	completion := pageRuntimeHostCompletion{
		generation: owner.generation,
		kind:       "last-ordered-completion",
		apply:      func(*headlessjs.Runtime, any, error) {},
	}
	if err := owner.enqueueNextHostCompletion(completion); err != nil {
		t.Fatalf("enqueue final completion ID: %v", err)
	}
	queued := <-owner.completions
	if queued.id != ^uint64(0) {
		t.Fatalf("final completion ID = %d, want %d", queued.id, ^uint64(0))
	}

	if err := owner.enqueueNextHostCompletion(completion); !errors.Is(err, errPageRuntimeOwnerCompletionSequenceExhausted) {
		t.Fatalf("enqueue after sequence exhaustion = %v, want sequence-exhausted error", err)
	}
	if got := owner.completionSequence.Load(); got != ^uint64(0) {
		t.Fatalf("completion sequence wrapped or changed: got %d, want %d", got, ^uint64(0))
	}

	releaseOwner()
	select {
	case err := <-requestDone:
		if err != nil {
			t.Fatalf("blocking owner request: %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("owner did not resume after release")
	}
}

func TestPageRuntimeOwnerContextCancellationInterruptsWakeCheckpoint(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	started := make(chan struct{})
	var cleaned atomic.Bool
	owner, err := newPageRuntimeOwnerForGeneration(ctx, 1052, nil, func(runtime *headlessjs.Runtime) {
		close(started)
		_, _ = runtime.RunString("while (true) {}")
	}, func(*headlessjs.Runtime) {
		cleaned.Store(true)
	})
	if err != nil {
		t.Fatalf("create Runtime owner: %v", err)
	}

	owner.notify()
	select {
	case <-started:
	case <-time.After(time.Second):
		owner.close()
		t.Fatal("owner did not start its wake checkpoint")
	}

	cancel()
	select {
	case <-owner.done:
	case <-time.After(time.Second):
		owner.close()
		t.Fatal("parent context cancellation did not interrupt the wake checkpoint")
	}
	if !cleaned.Load() {
		t.Fatal("Runtime cleanup handler did not run after wake cancellation")
	}
	if err := owner.enqueueHostCompletion(pageRuntimeHostCompletion{
		generation: 1052,
		kind: "after-wake-cancellation",
		apply: func(*headlessjs.Runtime, any, error) {},
	}); !errors.Is(err, errPageRuntimeOwnerClosed) {
		t.Fatalf("completion after wake cancellation error = %v, want owner-closed error", err)
	}
}


func TestStartAsyncScriptResourceFetchesReleasesCoordinatorAfterPartialHandoffFailure(t *testing.T) {
	acceptedRelease := make(chan struct{})
	rejectedRelease := make(chan struct{})
	fetcher := &concurrentScriptTestFetcher{
		fetchReleaseByPath: map[string]<-chan struct{}{
			"/accepted-before-full.js": acceptedRelease,
			"/rejected-after-full.js":  rejectedRelease,
		},
	}
	page := &Page{pipeline: pagePipeline{fetcher: fetcher},
	}
	owner, err := newPageRuntimeOwnerForGeneration(context.Background(), 1120, nil)
	if err != nil {
		t.Fatalf("create Runtime owner: %v", err)
	}
	defer owner.close()

	diagnosticDump := func(stage string, results <-chan completedScriptFetch, done <-chan error) string {
		fetcher.mu.Lock()
		started := append([]string(nil), fetcher.fetchStartedPaths...)
		active, maxActive := fetcher.active, fetcher.maxActive
		fetcher.mu.Unlock()
		ownerDone := false
		select {
		case <-owner.done:
			ownerDone = true
		default:
		}
		buf := make([]byte, 1<<20)
		n := runtime.Stack(buf, true)
		return fmt.Sprintf(
			"\n--- BF-117 diagnostic: %s ---\n"+
				"owner{generation=%d executing=%t done=%t queue=%d/%d completionSequence=%d requests=%d}\n"+
				"fetcher{active=%d maxActive=%d started=%v}\n"+
				"channels{results=%d/%d coordinatorDoneBuffered=%d}\n"+
				"--- all goroutines ---\n%s\n--- end goroutines ---",
			stage, owner.generation, owner.executing.Load(), ownerDone,
			len(owner.completions), cap(owner.completions), owner.completionSequence.Load(), len(owner.requests),
			active, maxActive, started, len(results), cap(results), len(done), buf[:n],
		)
	}

	entered := make(chan struct{})
	release := make(chan struct{})
	requestDone := make(chan error, 1)
	go func() {
		_, requestErr := owner.do(context.Background(), func(*headlessjs.Runtime) (any, error) {
			close(entered)
			<-release
			return nil, nil
		})
		requestDone <- requestErr
	}()
	select {
	case <-entered:
	case <-time.After(time.Second):
		close(release)
		t.Fatal("Runtime owner did not enter blocking request")
	}

	// Leave exactly one slot for the first async completion. The second
	// completion must be rejected while the owner is still blocked.
	for i := 0; i < cap(owner.completions)-1; i++ {
		id := owner.completionSequence.Add(1)
		if err := owner.enqueueHostCompletion(pageRuntimeHostCompletion{
			generation: owner.generation,
			id:         id,
			kind:       "partial-handoff-saturation-test",
			apply:      func(*headlessjs.Runtime, any, error) {},
		}); err != nil {
			close(release)
			t.Fatalf("fill completion queue at slot %d: %v", i, err)
		}
	}

	baseURL, _ := url.Parse("https://example.test/index.html")
	results, done, err := page.startAsyncScriptResourceFetches(
		context.Background(), owner,
		[]pageScript{
			{src: "/accepted-before-full.js", order: 0},
			{src: "/rejected-after-full.js", order: 1},
		},
		baseURL, NewResourceBudget(1024), 1024,
	)
	if err != nil {
		close(acceptedRelease)
		close(rejectedRelease)
		close(release)
		t.Fatalf("start async fetches: %v", err)
	}

	// Wait until both workers are inside Fetch, then release them in a
	// controlled order. Timing-based delays can invert the intended handoff
	// order under scheduler load and make this saturation test flaky.
	startedDeadline := time.After(2 * time.Second)
	for {
		fetcher.mu.Lock()
		started := append([]string(nil), fetcher.fetchStartedPaths...)
		fetcher.mu.Unlock()
		if len(started) == 2 {
			break
		}
		select {
		case <-startedDeadline:
			close(acceptedRelease)
			close(rejectedRelease)
			close(release)
			t.Fatalf("async fetch workers did not both start: started=%v queued=%d ownerExecuting=%v\n%s", started, len(owner.completions), owner.executing.Load(), diagnosticDump("timeout", results, done))
		case <-time.After(time.Millisecond):
		}
	}
	close(acceptedRelease)

	deadline := time.After(2 * time.Second)
	for len(owner.completions) != cap(owner.completions) {
		select {
		case <-deadline:
			close(rejectedRelease)
			close(release)
			t.Fatalf("first async completion did not occupy the final queue slot: queued=%d capacity=%d ownerExecuting=%v\n%s", len(owner.completions), cap(owner.completions), owner.executing.Load(), diagnosticDump("timeout", results, done))
		case <-time.After(time.Millisecond):
		}
	}
	close(rejectedRelease)

	select {
	case result := <-results:
		if result.script.src != "/rejected-after-full.js" {
			close(release)
			t.Fatalf("rejected result script = %q, want /rejected-after-full.js", result.script.src)
		}
		if !errors.Is(result.err, errPageRuntimeOwnerCompletionQueueFull) {
			close(release)
			t.Fatalf("rejected completion error = %v, want queue-full error", result.err)
		}
	case <-time.After(2 * time.Second):
		close(release)
		t.Fatalf("queue-full result was not delivered: queued=%d ownerExecuting=%v\n%s", len(owner.completions), owner.executing.Load(), diagnosticDump("timeout", results, done))
	}

	// A prior accepted completion is still queued, but a later rejected
	// handoff must let the coordinator terminate without waiting for it.
	select {
	case coordinatorErr := <-done:
		if coordinatorErr != nil {
			close(release)
			t.Fatalf("coordinator error = %v, want nil", coordinatorErr)
		}
	case <-time.After(time.Second):
		close(release)
		t.Fatalf("coordinator waited for the previously accepted completion after a handoff failure: queued=%d ownerExecuting=%v\n%s", len(owner.completions), owner.executing.Load(), diagnosticDump("timeout", results, done))
	}

	close(release)
	select {
	case requestErr := <-requestDone:
		if requestErr != nil {
			t.Fatalf("blocking Runtime owner request: %v", requestErr)
		}
	case <-time.After(time.Second):
		t.Fatalf("Runtime owner did not finish after release: queued=%d ownerExecuting=%v\n%s", len(owner.completions), owner.executing.Load(), diagnosticDump("timeout", results, done))
	}
	select {
	case result := <-results:
		if result.script.src != "/accepted-before-full.js" {
			t.Fatalf("accepted result script = %q, want /accepted-before-full.js", result.script.src)
		}
		if result.err != nil {
			t.Fatalf("accepted result error = %v, want nil", result.err)
		}
	case <-time.After(time.Second):
		t.Fatalf("previously accepted completion was lost: queued=%d ownerExecuting=%v\n%s", len(owner.completions), owner.executing.Load(), diagnosticDump("timeout", results, done))
	}
}


// TestBrowserCloseFromCSSImportObserverStopsCandidate verifies closing the
// Browser while an imported stylesheet response is being observed aborts the
// uncommitted navigation and preserves the previous document snapshot.
func TestBrowserCloseFromCSSImportObserverStopsCandidate(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/initial":
			_, _ = io.WriteString(w, "<html><body><p id='old'>old</p></body></html>")
		case "/candidate":
			_, _ = io.WriteString(w, "<html><head><link rel='stylesheet' href='/main.css'></head><body>candidate</body></html>")
		case "/main.css":
			_, _ = io.WriteString(w, "@import '/theme.css'; .main { color: red; }")
		case "/theme.css":
			_, _ = io.WriteString(w, ".theme { color: blue; }")
		default:
			http.NotFound(w, r)
		}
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

	firstTheme, secondTheme := 0, 0
	page.OnRequest(func(request *http.Request, _ *http.Response) {
		if request.URL.Path == "/theme.css" {
			firstTheme++
			if err := browser.Close(); err != nil { t.Errorf("Browser.Close in CSS OnRequest callback: %v", err) }
		}
	})
	page.OnRequest(func(request *http.Request, _ *http.Response) {
		if request.URL.Path == "/theme.css" { secondTheme++ }
	})

	err = page.Navigate(context.Background(), server.URL+"/candidate")
	if err == nil { t.Fatal("candidate Navigate succeeded after Browser.Close during CSS import") }
	if firstTheme != 1 || secondTheme != 0 {
		t.Fatalf("CSS import observers = (%d, %d), want (1, 0)", firstTheme, secondTheme)
	}
	if got := page.Document(); got != committed {
		t.Fatal("CSS import cancellation replaced the previously committed Document")
	}
}


type recordingStylesheetProcessor struct {
	delegate StylesheetProcessor
	parsedURLs []string
}

func (p *recordingStylesheetProcessor) ParseStylesheet(ctx context.Context, source string, href *url.URL) (*StylesheetModel, error) {
	if href != nil { p.parsedURLs = append(p.parsedURLs, href.Path) }
	return p.delegate.ParseStylesheet(ctx, source, href)
}

// TestBrowserCloseFromCSSImportObserverSkipsCanceledStylesheetParsing ensures
// a response observer that closes the Browser prevents parsing the now-canceled
// imported stylesheet, not merely the eventual candidate commit.
func TestBrowserCloseFromCSSImportObserverSkipsCanceledStylesheetParsing(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/initial":
			_, _ = io.WriteString(w, "<html><body>initial</body></html>")
		case "/candidate":
			_, _ = io.WriteString(w, "<html><head><link rel='stylesheet' href='/main.css'></head><body>candidate</body></html>")
		case "/main.css":
			_, _ = io.WriteString(w, "@import '/theme.css'; .main { color: red; }")
		case "/theme.css":
			_, _ = io.WriteString(w, ".theme { color: blue; }")
		default:
			http.NotFound(w, r)
		}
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
	processor := &recordingStylesheetProcessor{delegate: cssStylesheetProcessor{}}
	page.pipeline.stylesheetProcessor = processor

	page.OnRequest(func(request *http.Request, _ *http.Response) {
		if request.URL.Path == "/theme.css" {
			if err := browser.Close(); err != nil { t.Errorf("Browser.Close in CSS OnRequest callback: %v", err) }
		}
	})

	err = page.Navigate(context.Background(), server.URL+"/candidate")
	if err == nil { t.Fatal("candidate Navigate succeeded after Browser.Close during CSS import") }
	if len(processor.parsedURLs) != 1 || processor.parsedURLs[0] != "/main.css" {
		t.Fatalf("stylesheet parse URLs = %v, want only [/main.css]; canceled /theme.css must not be parsed", processor.parsedURLs)
	}
	if got := page.Document(); got != committed {
		t.Fatal("CSS import cancellation replaced the previously committed Document")
	}
}


// TestBrowserCloseFromTopLevelResourceObserverStopsCandidateProcessing
// covers both top-level stylesheets and images: once an observer closes the
// Browser, the candidate must stop before parsing or accepting more resources.
func TestBrowserCloseFromTopLevelResourceObserverStopsCandidateProcessing(t *testing.T) {
	t.Run("stylesheet is not parsed", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch r.URL.Path {
			case "/initial":
				_, _ = io.WriteString(w, "<html><body>initial</body></html>")
			case "/candidate":
				_, _ = io.WriteString(w, "<html><head><link rel='stylesheet' href='/main.css'></head><body>candidate</body></html>")
			case "/main.css":
				_, _ = io.WriteString(w, ".candidate { color: red; }")
			default:
				http.NotFound(w, r)
			}
		}))
		defer server.Close()
		browser, err := New()
		if err != nil { t.Fatal(err) }
		page, err := browser.NewPage()
		if err != nil { t.Fatal(err) }
		if err := page.Navigate(context.Background(), server.URL+"/initial"); err != nil { t.Fatalf("initial Navigate: %v", err) }
		committed := page.Document()
		processor := &recordingStylesheetProcessor{delegate: cssStylesheetProcessor{}}
		page.pipeline.stylesheetProcessor = processor
		first, second := 0, 0
		page.OnRequest(func(request *http.Request, _ *http.Response) {
			if request.URL.Path == "/main.css" {
				first++
				if err := browser.Close(); err != nil { t.Errorf("Browser.Close in stylesheet observer: %v", err) }
			}
		})
		page.OnRequest(func(request *http.Request, _ *http.Response) {
			if request.URL.Path == "/main.css" { second++ }
		})
		err = page.Navigate(context.Background(), server.URL+"/candidate")
		if err == nil { t.Fatal("candidate navigation succeeded after Browser.Close from stylesheet observer") }
		if first != 1 || second != 0 { t.Fatalf("stylesheet observers = (%d, %d), want (1, 0)", first, second) }
		if len(processor.parsedURLs) != 0 { t.Fatalf("parsed stylesheets = %v, want none after observer cancellation", processor.parsedURLs) }
		if page.Document() != committed { t.Fatal("stylesheet cancellation replaced committed Document") }
	})

	t.Run("image observer stops candidate", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch r.URL.Path {
			case "/initial":
				_, _ = io.WriteString(w, "<html><body>initial</body></html>")
			case "/candidate":
				_, _ = io.WriteString(w, "<html><body><img src='/pixel.png'></body></html>")
			case "/pixel.png":
				w.Header().Set("Content-Type", "image/png")
				_, _ = w.Write([]byte{0x89, 'P', 'N', 'G', 0x0d, 0x0a, 0x1a, 0x0a})
			default:
				http.NotFound(w, r)
			}
		}))
		defer server.Close()
		browser, err := New()
		if err != nil { t.Fatal(err) }
		page, err := browser.NewPage()
		if err != nil { t.Fatal(err) }
		if err := page.Navigate(context.Background(), server.URL+"/initial"); err != nil { t.Fatalf("initial Navigate: %v", err) }
		committed := page.Document()
		first, second := 0, 0
		page.OnRequest(func(request *http.Request, _ *http.Response) {
			if request.URL.Path == "/pixel.png" {
				first++
				if err := browser.Close(); err != nil { t.Errorf("Browser.Close in image observer: %v", err) }
			}
		})
		page.OnRequest(func(request *http.Request, _ *http.Response) {
			if request.URL.Path == "/pixel.png" { second++ }
		})
		err = page.Navigate(context.Background(), server.URL+"/candidate")
		if err == nil { t.Fatal("candidate navigation succeeded after Browser.Close from image observer") }
		if first != 1 || second != 0 { t.Fatalf("image observers = (%d, %d), want (1, 0)", first, second) }
		if page.Document() != committed { t.Fatal("image cancellation replaced committed Document") }
	})
}


func TestNavigateStopsDocumentParsingWhenRequestObserverCancelsContext(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/initial", "/candidate":
			_, _ = io.WriteString(w, "<html><body>document</body></html>")
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	browser, err := New()
	if err != nil { t.Fatal(err) }
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }
	parseCalls := 0
	page.pipeline.documentParser = HTMLDocumentParserFunc(func(ctx context.Context, reader io.Reader) (*Document, error) {
		parseCalls++
		return (html5DocumentParser{}).Parse(ctx, reader)
	})
	if err := page.Navigate(context.Background(), server.URL+"/initial"); err != nil {
		t.Fatalf("initial Navigate: %v", err)
	}
	committed := page.Document()
	if parseCalls != 1 { t.Fatalf("initial parse calls = %d, want 1", parseCalls) }

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	observerCalls := 0
	page.OnRequest(func(request *http.Request, _ *http.Response) {
		if request.URL.Path == "/candidate" {
			observerCalls++
			cancel()
		}
	})
	err = page.Navigate(ctx, server.URL+"/candidate")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("candidate Navigate error = %v, want context.Canceled", err)
	}
	if observerCalls != 1 { t.Fatalf("document observer calls = %d, want 1", observerCalls) }
	if parseCalls != 1 { t.Fatalf("document parser calls = %d, want no parse after cancellation", parseCalls) }
	if page.Document() != committed { t.Fatal("canceled candidate replaced the committed Document") }
}


func TestBrowserCloseFromParserBlockingStylesheetObserverSkipsParsing(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/initial":
			_, _ = io.WriteString(w, "<html><body>initial</body></html>")
		case "/candidate":
			_, _ = io.WriteString(w, "<html><head><link rel='stylesheet' href='/blocking.css'><script>window.afterBlockingStyle = true;</script></head><body>candidate</body></html>")
		case "/blocking.css":
			_, _ = io.WriteString(w, "body { color: red; }")
		default:
			http.NotFound(w, r)
		}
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
	processor := &recordingStylesheetProcessor{delegate: cssStylesheetProcessor{}}
	page.pipeline.stylesheetProcessor = processor
	first, second := 0, 0
	page.OnRequest(func(request *http.Request, _ *http.Response) {
		if request.URL.Path == "/blocking.css" {
			first++
			if err := browser.Close(); err != nil { t.Errorf("Browser.Close in parser-blocking stylesheet observer: %v", err) }
		}
	})
	page.OnRequest(func(request *http.Request, _ *http.Response) {
		if request.URL.Path == "/blocking.css" { second++ }
	})
	err = page.Navigate(context.Background(), server.URL+"/candidate")
	if err == nil { t.Fatal("candidate navigation succeeded after Browser.Close from parser-blocking stylesheet observer") }
	if first != 1 || second != 0 { t.Fatalf("stylesheet observers = (%d, %d), want (1, 0)", first, second) }
	if len(processor.parsedURLs) != 0 { t.Fatalf("parsed stylesheets = %v, want none after observer cancellation", processor.parsedURLs) }
	if page.Document() != committed { t.Fatal("parser-blocking stylesheet cancellation replaced committed Document") }
}


func TestBrowserCloseFromParserBlockingScriptObserverSkipsExecution(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/initial":
			_, _ = io.WriteString(w, "<html><body>initial</body></html>")
		case "/candidate":
			_, _ = io.WriteString(w, "<html><head><script src='/blocking.js'></script></head><body>candidate</body></html>")
		case "/blocking.js":
			_, _ = io.WriteString(w, "window.parserBlockingScriptRan = true;")
		default:
			http.NotFound(w, r)
		}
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
	executions := 0
	page.pipeline.scriptExecutor = ScriptExecutorFunc(func(context.Context, ScriptExecution) error {
		executions++
		return nil
	})
	first, second := 0, 0
	page.OnRequest(func(request *http.Request, _ *http.Response) {
		if request.URL.Path == "/blocking.js" {
			first++
			if err := browser.Close(); err != nil { t.Errorf("Browser.Close in parser-blocking script observer: %v", err) }
		}
	})
	page.OnRequest(func(request *http.Request, _ *http.Response) {
		if request.URL.Path == "/blocking.js" { second++ }
	})
	err = page.Navigate(context.Background(), server.URL+"/candidate")
	if err == nil { t.Fatal("candidate navigation succeeded after Browser.Close from parser-blocking script observer") }
	if first != 1 || second != 0 { t.Fatalf("script observers = (%d, %d), want (1, 0)", first, second) }
	if executions != 0 { t.Fatalf("script executions = %d, want 0 after observer cancellation", executions) }
	if page.Document() != committed { t.Fatal("parser-blocking script cancellation replaced committed Document") }
}


func TestExecuteDocumentScriptsStopsAsyncCommitWhenObserverCancels(t *testing.T) {
	fetcher := &concurrentScriptTestFetcher{
		fetchStarted: make(chan struct{}),
		fetchRelease: make(chan struct{}),
		fetchReleaseByPath: map[string]<-chan struct{}{
			// Keep the sibling fetch in flight until the observed /async.js
			// response cancels navigation. Otherwise the sibling may win the
			// concurrent completion race and be committed before cancellation.
			"/sibling.js": make(chan struct{}),
		},
		bodies: map[string][]byte{"/async.js": []byte("globalThis.asyncObserverCanceledScriptRan = true")},
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var session *parserScriptExecutionSession
	var observerCalls atomic.Int32
	var asyncExecuted atomic.Bool
	page := newInitializedPipelineTestPage(t, http.DefaultClient, "parser-pipeline-ExecuteDocumentScriptsStopsAsyncCommitWhenObserverCancels")
	page.pipeline = pagePipeline{
		fetcher: fetcher,
		scriptExecutor: ScriptExecutorFunc(func(execCtx context.Context, execution ScriptExecution) error {
			if !execution.Record.External {
				select {
				case <-fetcher.fetchStarted:
				case <-time.After(time.Second):
					return errors.New("async fetch did not start")
				}
				// Release /async.js while /sibling.js remains gated by its path-specific channel.
				close(fetcher.fetchRelease)
				deadline := time.After(time.Second)
				for {
					fetcher.mu.Lock()
					started := len(fetcher.fetchStartedPaths)
					fetcher.mu.Unlock()
					if started == 2 && len(session.owner.completions) > 0 {
						break
					}
					select {
					case <-deadline:
						return errors.New("async and sibling fetches did not reach the expected in-flight/completion state")
					case <-time.After(time.Millisecond):
					}
				}
				return nil
			}
			if execution.Record.SourceURL != nil && execution.Record.SourceURL.Path == "/async.js" {
				asyncExecuted.Store(true)
			}
			return nil
		}),
	}
	page.navigation = navigationController{sequence: 1}
	page.onRequest = []func(*http.Request, *http.Response){func(request *http.Request, _ *http.Response) {
		if request.URL.Path == "/async.js" {
			observerCalls.Add(1)
			cancel()
		}
	}}
	candidate, err := newNavigationCandidate(context.Background(), 1)
	if err != nil { t.Fatalf("create navigation candidate: %v", err) }
	defer candidate.close()
	async := &xhtml.Node{Type: xhtml.ElementNode, Data: "script", Attr: []xhtml.Attribute{
		{Key: "src", Val: "/async.js"}, {Key: "async", Val: ""},
	}}
	sibling := &xhtml.Node{Type: xhtml.ElementNode, Data: "script", Attr: []xhtml.Attribute{
		{Key: "src", Val: "/sibling.js"}, {Key: "async", Val: ""},
	}}
	inline := newScriptTextNode("globalThis.inlineScriptRan = true")
	async.NextSibling, sibling.PrevSibling = sibling, async
	sibling.NextSibling, inline.PrevSibling = inline, sibling
	body := &xhtml.Node{Type: xhtml.ElementNode, Data: "body", FirstChild: async, LastChild: inline}
	async.Parent, sibling.Parent, inline.Parent = body, body, body
	html := &xhtml.Node{Type: xhtml.ElementNode, Data: "html", FirstChild: body, LastChild: body}
	body.Parent = html
	doc := &Document{root: html}
	baseURL, _ := url.Parse("https://example.test/index.html")
	session, err = page.newParserScriptExecutionSession(doc, baseURL, 1)
	if err != nil { t.Fatalf("create parser script session: %v", err) }
	defer session.owner.close()
	candidate.runtimeOwner = session.owner

	_, err = page.executeDocumentScripts(ctx, doc, baseURL, 1, candidate, session)
	if err == nil || !errors.Is(err, context.Canceled) {
		t.Fatalf("execution error = %v, want context cancellation from async resource observer", err)
	}
	if got := observerCalls.Load(); got != 1 {
		t.Fatalf("async resource observer calls = %d, want 1", got)
	}
	if asyncExecuted.Load() {
		t.Fatal("async script executed after its resource observer canceled navigation")
	}
	if len(candidate.loadedResources) != 0 {
		t.Fatalf("canceled async resource was committed %d times", len(candidate.loadedResources))
	}
	fetcher.mu.Lock()
	active := fetcher.active
	fetcher.mu.Unlock()
	if active != 0 { t.Fatalf("async fetch workers still active after cancellation: %d", active) }
}

func TestExecuteDocumentScriptsStopsAsyncHTTPStatusRecoveryWhenObserverCancels(t *testing.T) {
	firstFetchRelease := make(chan struct{})
	siblingFetchRelease := make(chan struct{})
	fetcher := &concurrentScriptTestFetcher{
		fetchStarted: make(chan struct{}),
		fetchReleaseByPath: map[string]<-chan struct{}{
			"/async.js": firstFetchRelease,
			"/sibling.js": siblingFetchRelease,
		},
		statusCodes: map[string]int{"/async.js": http.StatusNotFound},
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var session *parserScriptExecutionSession
	var observerCalls atomic.Int32
	var errorEvents atomic.Int32
	page := newInitializedPipelineTestPage(t, http.DefaultClient, "parser-pipeline-async-http-status-observer-cancel")
	page.pipeline = pagePipeline{
		fetcher: fetcher,
		scriptExecutor: ScriptExecutorFunc(func(execCtx context.Context, execution ScriptExecution) error {
			if !execution.Record.External {
				select {
				case <-fetcher.fetchStarted:
				case <-time.After(time.Second):
					return errors.New("async HTTP-status fetch did not start")
				}
				deadline := time.After(time.Second)
				for {
					fetcher.mu.Lock()
					started := len(fetcher.fetchStartedPaths)
					fetcher.mu.Unlock()
					if started == 2 {
						break
					}
					select {
					case <-deadline:
						return errors.New("async sibling fetch did not start")
					case <-time.After(time.Millisecond):
					}
				}
				// Let the HTTP-status response complete while the sibling remains
				// blocked. The request observer below cancels the shared fetch pool.
				close(firstFetchRelease)
				return nil
			}
			return nil
		}),
	}
	page.navigation = navigationController{sequence: 1}
	page.onRequest = []func(*http.Request, *http.Response){func(request *http.Request, response *http.Response) {
		if request.URL.Path == "/async.js" {
			observerCalls.Add(1)
			if response == nil || response.StatusCode != http.StatusNotFound {
				t.Errorf("async response status = %v, want %d", response, http.StatusNotFound)
			}
			cancel()
		}
	}}
	candidate, err := newNavigationCandidate(context.Background(), 1)
	if err != nil { t.Fatalf("create navigation candidate: %v", err) }
	defer candidate.close()
	async := &xhtml.Node{Type: xhtml.ElementNode, Data: "script", Attr: []xhtml.Attribute{
		{Key: "src", Val: "/async.js"}, {Key: "async", Val: ""},
	}}
	sibling := &xhtml.Node{Type: xhtml.ElementNode, Data: "script", Attr: []xhtml.Attribute{
		{Key: "src", Val: "/sibling.js"}, {Key: "async", Val: ""},
	}}
	inline := newScriptTextNode("globalThis.inlineScriptRan = true")
	async.NextSibling, sibling.PrevSibling = sibling, async
	sibling.NextSibling, inline.PrevSibling = inline, sibling
	body := &xhtml.Node{Type: xhtml.ElementNode, Data: "body", FirstChild: async, LastChild: inline}
	async.Parent, sibling.Parent, inline.Parent = body, body, body
	html := &xhtml.Node{Type: xhtml.ElementNode, Data: "html", FirstChild: body, LastChild: body}
	body.Parent = html
	doc := &Document{root: html}
	baseURL, _ := url.Parse("https://example.test/index.html")
	session, err = page.newParserScriptExecutionSession(doc, baseURL, 1)
	if err != nil { t.Fatalf("create parser script session: %v", err) }
	defer session.owner.close()
	candidate.runtimeOwner = session.owner
	for _, scriptNode := range []*xhtml.Node{async, sibling} {
		installScriptOnErrorHandler(t, session, scriptNode, func(headlessjs.FunctionCall) headlessjs.Value {
			errorEvents.Add(1)
			return headlessjs.Undefined()
		})
	}

	_, err = page.executeDocumentScripts(ctx, doc, baseURL, 1, candidate, session)
	if err == nil || !errors.Is(err, context.Canceled) {
		t.Fatalf("execution error = %v, want observer-triggered context cancellation", err)
	}
	if got := observerCalls.Load(); got != 1 {
		t.Fatalf("async HTTP-status request observer calls = %d, want 1", got)
	}
	if got := errorEvents.Load(); got != 0 {
		t.Fatalf("async HTTP-status script error events = %d, want 0 after observer cancellation", got)
	}
	if len(candidate.loadedResources) != 0 {
		t.Fatalf("canceled async HTTP-status resource was committed %d times", len(candidate.loadedResources))
	}
	var executedAsyncScripts []string
	for _, script := range candidate.scripts {
		if script.Record.External {
			url := "<nil>"
			if script.Record.SourceURL != nil {
				url = script.Record.SourceURL.Redacted()
			}
			executedAsyncScripts = append(executedAsyncScripts, url)
		}
	}
	if len(executedAsyncScripts) != 0 {
		t.Fatalf("canceled async HTTP-status scripts recorded as executed: %v", executedAsyncScripts)
	}
	fetcher.mu.Lock()
	active := fetcher.active
	startedPaths := append([]string(nil), fetcher.fetchStartedPaths...)
	fetcher.mu.Unlock()
	if active != 0 {
		t.Fatalf("async HTTP-status fetch workers still active after cancellation: %d", active)
	}
	if len(startedPaths) != 2 {
		t.Fatalf("async fetches started = %v, want both HTTP-status and sibling fetches", startedPaths)
	}
}

func TestCSSViewportGridMediaFeature(t *testing.T) {
	for _, tc := range []struct {
		media string
		valid bool
		match bool
	}{
		{"(grid)", true, false},
		{"(GRID)", true, false},
		{"(grid: 0)", true, true},
		{"(grid: 1)", true, false},
		{"(grid: 2)", false, false},
		{"(min-grid: 0)", false, false},
		{"(max-grid: 1)", false, false},
		{"(grid = 0)", false, false},
	} {
		if got := cssViewportFeatureCanEvaluate(tc.media, 800, 600); got != tc.valid {
			t.Errorf("cssViewportFeatureCanEvaluate(%q) = %v, want %v", tc.media, got, tc.valid)
		}
		if got := cssViewportFeatureMatches(tc.media, 800, 600); got != tc.match {
			t.Errorf("cssViewportFeatureMatches(%q) = %v, want %v", tc.media, got, tc.match)
		}
		if got := stylesheetMediaAppliesForViewport(tc.media, 800, 600); got != tc.match {
			t.Errorf("stylesheetMediaAppliesForViewport(%q) = %v, want %v", tc.media, got, tc.match)
		}
	}
	for _, tc := range []struct { media string; want bool }{
		{"not (grid)", true},
		{"not (grid: 0)", false},
		{"not (grid: 1)", true},
		{"not (grid: 2)", false},
	} {
		if got := stylesheetMediaAppliesForViewport(tc.media, 800, 600); got != tc.want {
			t.Errorf("stylesheetMediaAppliesForViewport(%q) = %v, want %v", tc.media, got, tc.want)
		}
	}
}


// TestCSSViewportNestedNotRequiresAvailableFeatureValues ensures nested MQ4
// negation cannot turn an unavailable viewport feature into a matching query.
func TestCSSViewportNestedNotRequiresAvailableFeatureValues(t *testing.T) {
	for _, tc := range []struct {
		name   string
		query  string
		width  int
		height int
		want   bool
	}{
		{name: "unavailable width", query: "(not (width))", width: 0, height: 600, want: false},
		{name: "unavailable height", query: "(not (height))", width: 800, height: 0, want: false},
		{name: "unavailable nested conjunction", query: "(not ((width) and (color: 8)))", width: 0, height: 600, want: false},
		{name: "unavailable nested disjunction", query: "(not ((height) or (color: 8)))", width: 800, height: 0, want: false},
		{name: "available matching operand", query: "(not (color: 0))", width: 800, height: 600, want: true},
		{name: "available nonmatching operand", query: "(not (color: 8))", width: 800, height: 600, want: false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if !cssViewportMediaConditionCanEvaluate(tc.query, tc.width, tc.height) {
				t.Fatalf("condition %q should be syntactically valid", tc.query)
			}
			if got := cssViewportMediaConditionMatches(tc.query, tc.width, tc.height); got != tc.want {
				t.Fatalf("cssViewportMediaConditionMatches(%q, %d, %d) = %v, want %v",
					tc.query, tc.width, tc.height, got, tc.want)
			}
		})
	}
}


func TestCSSViewportTopLevelNotRequiresAvailableNestedValues(t *testing.T) {
	for _, tc := range []struct {
		name   string
		query  string
		width  int
		height int
		want   bool
	}{
		{name: "unavailable nested width", query: "not ((width) and (color: 8))", width: 0, height: 600, want: false},
		{name: "unavailable nested height", query: "not ((height) or (color: 0))", width: 800, height: 0, want: false},
		{name: "available nested conjunction false", query: "not ((width) and (color: 0))", width: 800, height: 600, want: true},
		{name: "available nested conjunction true", query: "not ((width) and (color: 0))", width: 0, height: 600, want: false},
		{name: "available nested disjunction false", query: "not ((width) or (color: 0))", width: 800, height: 600, want: false},
		{name: "available nested disjunction true", query: "not ((width) or (color: 8))", width: 800, height: 600, want: false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if !cssViewportMediaConditionCanEvaluate(strings.TrimPrefix(tc.query, "not "), tc.width, tc.height) {
				t.Fatalf("operand of %q should be syntactically valid", tc.query)
			}
		if got := stylesheetMediaAppliesForViewport(tc.query, tc.width, tc.height); got != tc.want {
				t.Fatalf("stylesheetMediaAppliesForViewport(%q, %d, %d) = %v, want %v",
					tc.query, tc.width, tc.height, got, tc.want)
			}
		})
	}
}


func TestCSSViewportMediaTypeWithNestedConditions(t *testing.T) {
	// Keep the lexical, syntax-validation, and runtime-matching stages
	// observable independently when an escaped range identifier regresses.
	for _, tc := range []struct {
		name string
		body string
		decoded string
	}{
		{name: "forward", body: `min-\77 idth >= 600px`, decoded: "min-width >= 600px"},
		{name: "reversed", body: `900px > min-\77 idth`, decoded: "900px > min-width"},
		{name: "chained", body: `600px < min-\77 idth < 900px`, decoded: "600px < min-width < 900px"},
		{name: "escaped aspect ratio", body: `1/1 < aspect-\72 atio < 2/1`, decoded: "1/1 < aspect-ratio < 2/1"},
	} {
		t.Run("escaped_range_identifier_stages/"+tc.name, func(t *testing.T) {
			if got := cssViewportDecodeRangeFeatureIdentifiers(tc.body); got != tc.decoded {
				t.Fatalf("cssViewportDecodeRangeFeatureIdentifiers(%q) = %q, want %q", tc.body, got, tc.decoded)
			}
			feature := "(" + tc.body + ")"
			if !cssViewportFeatureCanEvaluate(feature, 800, 600) {
				t.Fatalf("cssViewportFeatureCanEvaluate(%q) = false, want true", feature)
			}
			if !cssViewportFeatureMatches(feature, 800, 600) {
				t.Fatalf("cssViewportFeatureMatches(%q) = false, want true", feature)
			}
		})
	}
	for _, tc := range []struct {
		name   string
		query  string
		width  int
		height int
		want   bool
	}{
		{name: "screen nested conjunction matches", query: "screen and ((width) and (color: 8))", width: 800, height: 600, want: true},
		{name: "screen nested conjunction does not match", query: "screen and ((color: 0) and (grid: 0))", width: 800, height: 600, want: false},
		{name: "screen nested disjunction matches", query: "screen and ((color: 0) or (grid: 0))", width: 800, height: 600, want: true},
		{name: "print nested condition does not match", query: "print and ((width) and (color: 8))", width: 800, height: 600, want: false},
		{name: "negated screen nested condition", query: "not screen and ((color: 0) and (grid: 0))", width: 800, height: 600, want: true},
		{name: "negated nested condition unavailable width", query: "not screen and ((width) and (color: 8))", width: 0, height: 600, want: false},
		{name: "escaped nested not rejects matching feature", query: "screen and (n\\6ft (min-width: 600px))", width: 800, height: 600, want: false},
		{name: "escaped nested not accepts non-matching feature", query: "screen and (n\\6ft (min-width: 900px))", width: 800, height: 600, want: true},
		{name: "escaped nested not rejects unavailable value", query: "screen and (n\\6ft (min-width: 600px))", width: 0, height: 600, want: false},
		{name: "escaped boolean feature identifier", query: "screen and (\\77 idth)", width: 800, height: 600, want: true},
		{name: "escaped colon feature identifier", query: "screen and (min-\\77 idth: 600px)", width: 800, height: 600, want: true},
		{name: "escaped feature identifier preserves comparison", query: "screen and (min-\\77 idth: 900px)", width: 800, height: 600, want: false},
		{name: "escaped range feature identifier", query: "screen and (min-\\77 idth >= 600px)", width: 800, height: 600, want: true},
		{name: "escaped reversed range feature identifier", query: "screen and (900px > min-\\77 idth)", width: 800, height: 600, want: true},
		{name: "escaped chained range feature identifier", query: "screen and (600px < min-\\77 idth < 900px)", width: 800, height: 600, want: true},
		{name: "escaped range feature and escaped length unit", query: "screen and (min-\\77 idth >= 600p\\78)", width: 800, height: 600, want: true},
		{name: "escaped legacy device width boolean alias", query: "screen and (dev\\69 ce-width)", width: 800, height: 600, want: true},
		{name: "escaped legacy minimum device width range alias", query: "screen and (600px < min-dev\\69 ce-width)", width: 800, height: 600, want: true},
		{name: "escaped legacy device aspect ratio chained alias", query: "screen and (1/1 < dev\\69 ce-aspect-ratio < 2/1)", width: 800, height: 600, want: true},
		{name: "escaped reversed legacy device aspect ratio alias", query: "screen and (2/1 > dev\\69 ce-aspect-ratio >= 1/1)", width: 800, height: 600, want: true},
		{name: "escaped aspect ratio colon feature identifier", query: "screen and (aspect-\\72 atio: 4/3)", width: 800, height: 600, want: true},
		{name: "escaped minimum aspect ratio colon alias", query: "screen and (min-aspect-\\72 atio: 4/3)", width: 800, height: 600, want: true},
		{name: "escaped maximum aspect ratio colon alias", query: "screen and (max-aspect-\\72 atio: 2/1)", width: 800, height: 600, want: true},
		{name: "escaped aspect ratio ascending chained range", query: "screen and (1/1 < aspect-\\72 atio < 2/1)", width: 800, height: 600, want: true},
		{name: "escaped aspect ratio descending chained range", query: "screen and (2/1 > aspect-\\72 atio >= 1/1)", width: 800, height: 600, want: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.name == "escaped boolean feature identifier" {
				if !cssMediaOperatorBoundariesValid(tc.query) {
					t.Fatal("cssMediaOperatorBoundariesValid rejected escaped boolean feature query")
				}
				clauses, balanced := splitCSSMediaList(tc.query)
				if !balanced || len(clauses) != 1 {
					t.Fatalf("splitCSSMediaList(%q) = %#v, %v", tc.query, clauses, balanced)
				}
				parts := splitCSSMediaAnd(clauses[0])
				if len(parts) != 2 || strings.TrimSpace(parts[0]) != "screen" {
					t.Fatalf("splitCSSMediaAnd(%q) = %#v", clauses[0], parts)
				}
				feature := strings.TrimSpace(parts[1])
				if !cssViewportFeatureCanEvaluate(feature, tc.width, tc.height) {
					t.Fatalf("feature validation rejected %q", feature)
				}
				if !cssViewportFeatureMatches(feature, tc.width, tc.height) {
					t.Fatalf("feature matching rejected %q", feature)
				}
			}
			if got := stylesheetMediaAppliesForViewport(tc.query, tc.width, tc.height); got != tc.want {
				t.Fatalf("stylesheetMediaAppliesForViewport(%q, %d, %d) = %v, want %v",
					tc.query, tc.width, tc.height, got, tc.want)
			}
		})
	}
}


func TestCSSViewportNestedMediaConditionOperatorPrecedence(t *testing.T) {
	for _, tc := range []struct {
		name  string
		query string
		want  bool
	}{
		{name: "nested disjunction grouped inside conjunction", query: "screen and ((min-width: 600px) and ((orientation: landscape) or (color: 8)))", want: true},
		{name: "nested disjunction remains grouped when false", query: "screen and ((min-width: 900px) and ((orientation: landscape) or (color: 8)))", want: false},
		{name: "nested disjunction matches second alternative", query: "screen and ((min-width: 900px) or (orientation: landscape))", want: true},
		{name: "nested disjunction rejects both alternatives", query: "screen and ((min-width: 900px) or (orientation: portrait))", want: false},
		{name: "mixed and or at same level is invalid", query: "screen and ((min-width: 600px) and (orientation: landscape) or (color: 8))", want: false},
		{name: "comments separate nested conjunction and disjunction", query: "screen and ((min-width: 600px)/* left */and/* middle */ ((orientation: landscape)/* or */or/* right */ (color: 8)))", want: true},
		{name: "comments preserve false nested conjunction", query: "screen and ((min-width: 900px)/* left */and/* middle */ ((orientation: landscape)/* or */or/* right */ (color: 8)))", want: false},
		{name: "comments preserve second disjunction alternative", query: "screen and ((min-width: 900px)/* separator */or/* separator */ (orientation: landscape))", want: true},
		{name: "comments do not legalize mixed same-level operators", query: "screen and ((min-width: 600px)/* conjunction */and/* disjunction */ (orientation: landscape)/* disjunction */or/* final */ (color: 8))", want: false},
		{name: "comments inside nested feature names preserve matching", query: "screen and ((min-width: 600px) and ((orient/* feature */ation: landscape) or (color: 8)))", want: true},
		{name: "closing parenthesis may directly precede nested operators", query: "screen and ((min-width: 600px)and ((orientation: landscape)or (color: 8)))", want: true},
		{name: "closing parenthesis may directly precede disjunction keyword", query: "screen and ((min-width: 900px)or (orientation: landscape))", want: true},
		{name: "comments do not replace required whitespace after conjunction", query: "screen and ((min-width: 600px)/* left */and/* right */(orientation: landscape))", want: false},
		{name: "comments do not replace required whitespace after disjunction", query: "screen and ((min-width: 900px)/* left */or/* right */(orientation: landscape))", want: false},
		{name: "adjacent identifier remains unsplit across comments", query: "screen and ((min-width: 600px)/* join */andrew (orientation: landscape))", want: false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := stylesheetMediaAppliesForViewport(tc.query, 800, 600); got != tc.want {
				t.Fatalf("stylesheetMediaAppliesForViewport(%q, 800, 600) = %v, want %v",
					tc.query, got, tc.want)
			}
		})
	}
}


func TestCSSViewportNegatedMediaTypeRejectsInvalidConditions(t *testing.T) {
	for _, tc := range []struct {
		name   string
		query  string
		width  int
		height int
	}{
		{name: "unknown feature", query: "not screen and (unknown-feature: x)", width: 800, height: 600},
		{name: "invalid nested feature", query: "not screen and ((unknown-feature: x) and (color: 8))", width: 800, height: 600},
		{name: "empty nested conjunction operand", query: "not screen and ((width) and ())", width: 800, height: 600},
		{name: "invalid comparison", query: "not screen and ((width > nope))", width: 800, height: 600},
		{name: "invalid media feature value", query: "not screen and (orientation: sideways)", width: 800, height: 600},
		{name: "valid media type but invalid nested disjunction", query: "not screen and ((width) or (unknown-feature: x))", width: 800, height: 600},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := stylesheetMediaAppliesForViewport(tc.query, tc.width, tc.height); got {
				t.Fatalf("stylesheetMediaAppliesForViewport(%q, %d, %d) = true, want false",
					tc.query, tc.width, tc.height)
			}
		})
	}
}


func TestCSSViewportMediaListModifierCombinations(t *testing.T) {
	for _, tc := range []struct {
		name   string
		query  string
		width  int
		height int
		want   bool
	}{
		{name: "only screen before matching print alternative", query: "only print, only screen", width: 800, height: 600, want: true},
		{name: "only print before matching screen alternative", query: "only print, screen", width: 800, height: 600, want: true},
		{name: "not print before only screen nested condition", query: "not print, only screen and ((color: 8) or (grid: 0))", width: 800, height: 600, want: true},
		{name: "not screen and print both fail", query: "not screen, print", width: 800, height: 600, want: false},
		{name: "not screen and not all both fail", query: "not screen, not all", width: 800, height: 600, want: false},
		{name: "not print matches screen media", query: "not print", width: 800, height: 600, want: true},
		{name: "escaped screen media type", query: "s\\63 reen", width: 800, height: 600, want: true},
		{name: "escaped print media type", query: "p\\72 int", width: 800, height: 600, want: false},
		{name: "escaped all media type", query: "a\\6c l", width: 800, height: 600, want: true},
		{name: "escaped only modifier", query: "o\\6ely screen", width: 800, height: 600, want: true},
		{name: "escaped not modifier matches opposite media type", query: "n\\6ft print", width: 800, height: 600, want: true},
		{name: "escaped not modifier rejects matching media type", query: "n\\6ft screen", width: 800, height: 600, want: false},
		{name: "escaped media type with feature conjunction", query: "s\\63 reen and (min-width: 600px)", width: 800, height: 600, want: true},
		{name: "invalid media type ignored beside valid alternative", query: "not unknown-media, screen", width: 800, height: 600, want: true},
		{name: "invalid condition ignored beside valid alternative", query: "not screen and (unknown-feature: x), only screen", width: 800, height: 600, want: true},
		{name: "empty list entries do not suppress valid alternative", query: ",, only screen,", width: 800, height: 600, want: true},
		{name: "valid alternatives all fail", query: "only print, not screen", width: 800, height: 600, want: false},
		{name: "matching first alternative short circuits later invalid item", query: "screen, not unknown-media", width: 800, height: 600, want: true},
		{name: "comma inside comment does not split first alternative", query: "screen/*, not print*/, print", width: 800, height: 600, want: true},
		{name: "comment after list comma preserves second alternative", query: "print,/* second alternative */screen", width: 800, height: 600, want: true},
		{name: "comments around modifiers preserve each list item", query: "only/* modifier */ screen, not/* modifier */ print", width: 800, height: 600, want: true},
		{name: "comment comma inside condition does not split media list", query: "screen /*, print */ and (min-width: 600px)", width: 800, height: 600, want: true},
		{name: "comment removal does not create media type operator whitespace", query: "screen/*, print */and (min-width: 600px)", width: 800, height: 600, want: false},
		{name: "comma inside quoted token does not split media list", query: `print, "screen, print"`, width: 800, height: 600, want: false},
		{name: "escaped comma does not split media list", query: `print, screen\, screen`, width: 800, height: 600, want: false},
		{name: "escaped comma cannot expose matching trailing alternative", query: `print, screen\, screen and (min-width: 600px)`, width: 800, height: 600, want: false},
		{name: "commented comma and false alternatives remain false", query: "screen and ((min-width: 900px) or (orientation: portrait))/*, screen */, print", width: 800, height: 600, want: false},
		{name: "false disjunction followed by false media type", query: "((min-width: 900px) or (orientation: portrait)), print", width: 800, height: 600, want: false},
		{name: "false disjunction does not suppress later matching media type", query: "((min-width: 900px) or (orientation: portrait)), screen", width: 800, height: 600, want: true},
		{name: "matching disjunction before nonmatching media type", query: "((min-width: 900px) or (orientation: landscape)), print", width: 800, height: 600, want: true},
		{name: "invalid disjunction is isolated from later matching list item", query: "((min-width: 900px) or (unknown-feature: x)), screen", width: 800, height: 600, want: true},
		{name: "invalid disjunction alone remains nonmatching", query: "((min-width: 900px) or (unknown-feature: x))", width: 800, height: 600, want: false},
		{name: "independent disjunctions across list items", query: "((min-width: 900px) or (orientation: portrait)), ((min-width: 900px) or (color: 8))", width: 800, height: 600, want: true},
		{name: "all disjunction list items remain false", query: "((min-width: 900px) or (orientation: portrait)), ((min-width: 900px) or (color: 0))", width: 800, height: 600, want: false},
		{name: "media type conjunction with nested disjunction before list separator", query: "screen and ((min-width: 900px) or (orientation: landscape)), print", width: 800, height: 600, want: true},
		{name: "nested disjunction after nonmatching media type", query: "print, ((min-width: 900px) or (orientation: landscape))", width: 800, height: 600, want: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := stylesheetMediaAppliesForViewport(tc.query, tc.width, tc.height); got != tc.want {
				t.Fatalf("stylesheetMediaAppliesForViewport(%q, %d, %d) = %v, want %v",
					tc.query, tc.width, tc.height, got, tc.want)
			}
		})
	}
}


func TestCSSViewportNestedUnaryNotConditions(t *testing.T) {
	for _, tc := range []struct {
		name   string
		query  string
		width  int
		height int
		want   bool
	}{
		{name: "not nested feature condition matches", query: "screen and (not (orientation: portrait))", width: 800, height: 600, want: true},
		{name: "not nested disjunction matches", query: "screen and (not ((min-width: 900px) or (orientation: portrait)))", width: 800, height: 600, want: true},
		{name: "not nested disjunction rejects matching branch", query: "screen and (not ((min-width: 600px) or (orientation: portrait)))", width: 800, height: 600, want: false},
		{name: "double nested not restores original condition", query: "screen and (not (not (orientation: landscape)))", width: 800, height: 600, want: true},
		{name: "nested not does not invert unavailable width", query: "screen and (not (width))", width: 0, height: 600, want: false},
		{name: "nested not rejects malformed operand", query: "screen and (not ((width) and ()))", width: 800, height: 600, want: false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := stylesheetMediaAppliesForViewport(tc.query, tc.width, tc.height); got != tc.want {
				t.Fatalf("stylesheetMediaAppliesForViewport(%q, %d, %d) = %v, want %v",
					tc.query, tc.width, tc.height, got, tc.want)
			}
		})
	}
}


func TestCSSViewportMediaCommentsAroundModifiersAndOperators(t *testing.T) {
	for _, tc := range []struct {
		name  string
		query string
		want  bool
	}{
		{name: "comment between only and media type", query: "only/**/ screen", want: true},
		{name: "tab separates conjunction tokens", query: "screen\tand\t(min-width: 600px)", want: true},
		{name: "line feed separates conjunction tokens", query: "screen\nand\n(min-width: 600px)", want: true},
		{name: "carriage return separates conjunction tokens", query: "screen\rand\r(min-width: 600px)", want: true},
		{name: "form feed separates disjunction tokens", query: "((min-width: 600px)\for\f(orientation: landscape))", want: true},
		{name: "vertical tab is not CSS media whitespace", query: "screen\\vand\\v(min-width: 600px)", want: false},
		{name: "logical operators are ASCII case insensitive", query: "screen AND (min-width: 600px)", want: true},
		{name: "escaped conjunction spelling is not an operator", query: "screen a\\6e d (min-width: 600px)", want: false},
		{name: "escaped final character cannot complete conjunction", query: "screen an\\64 (min-width: 600px)", want: false},
		{name: "escaped whitespace remains part of identifier token", query: "screen and\\20 (min-width: 600px)", want: false},
		{name: "escaped disjunction spelling is not an operator", query: "((min-width: 600px) o\\72 (orientation: landscape))", want: false},
		{name: "unterminated escape rejects media query", query: "screen and (min-width: 600px)\\", want: false},
		{name: "consecutive comments inside conjunction preserve token", query: "((min-width: 600px) a/**//**/nd (orientation: landscape))", want: true},
		{name: "separated comments inside conjunction preserve token", query: "((min-width: 600px) a/**/n/**/d (orientation: landscape))", want: true},
		{name: "escaped media type remains a single identifier before conjunction", query: "scr\\65 en and (min-width: 600px)", want: true},
		{name: "escaped media type does not create a logical operator boundary", query: "scr\\65 en/**/and(min-width: 600px)", want: false},
		{name: "escaped media type tab terminator does not create operator boundary", query: "scr\\65\ten/**/and(min-width: 600px)", want: false},
		{name: "escaped media type CRLF terminator does not create operator boundary", query: "scr\\65\r\nen/**/and(min-width: 600px)", want: false},
		{name: "comment between not and media type", query: "not/**/ print", want: true},
		{name: "comment between media type and and", query: "screen/**/ and (min-width: 600px)", want: true},
		{name: "comment between whitespace and and", query: "screen /**/and (min-width: 600px)", want: true},
		{name: "comment after and", query: "screen and/**/ (min-width: 600px)", want: true},
		{name: "comma inside comment does not create list item", query: "print/*, screen, all*/, print", want: false},
		{name: "comment containing unmatched delimiters is ignored", query: "print/* ) , and ( */ , only screen", want: true},
		{name: "comment inside feature value is removed", query: "screen and (min-width: 6/* value */00px)", want: true},
		{name: "comment cannot repair missing conjunction whitespace", query: "screen/**/and(min-width: 600px)", want: false},
		{name: "conjunction requires whitespace before opening parenthesis", query: "screen and(min-width: 600px)", want: false},
		{name: "comment does not replace whitespace after conjunction", query: "screen and/* comment */(min-width: 600px)", want: false},
		{name: "disjunction requires whitespace before opening parenthesis", query: "((min-width: 600px) or(orientation: landscape))", want: false},
		{name: "comment cannot replace disjunction whitespace", query: "((min-width: 600px) or/* comment */(orientation: landscape))", want: false},
		{name: "negation requires whitespace before opening parenthesis", query: "not(screen and (min-width: 600px))", want: false},
		{name: "unterminated comment rejects complete query", query: "screen, only/**/ print/*", want: false},
		{name: "comment inside negative integer lower bound", query: "screen and (-1/* lower bound */ < color <= 8)", want: true},
		{name: "comment inside integer feature name", query: "screen and (9 > col/* feature name */or >= 7)", want: true},
		{name: "comment between range operator and feature", query: "screen and (-1 </**/ color <= 8)", want: true},
		{name: "comment between feature and second range operator", query: "screen and (-1 < color </**/ 9)", want: true},
		{name: "comment between range operator characters", query: "screen and (9 > color >/**/= 8)", want: true},
		{name: "comment does not make mixed direction valid", query: "screen and (9 > color /* direction */ < 7)", want: false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := stylesheetMediaAppliesForViewport(tc.query, 800, 600); got != tc.want {
				t.Fatalf("stylesheetMediaAppliesForViewport(%q, 800, 600) = %v, want %v", tc.query, got, tc.want)
			}
		})
	}
}

// TestCSSViewportRangeChainOperatorDirection verifies that Media Queries Level 4
// chained ranges use one consistent direction and reject equality/mixed chains.
func TestCSSViewportRangeChainOperatorDirection(t *testing.T) {
	for _, tc := range []struct {
		name  string
		query     string
		condition string
		valid     bool
		want      bool
	}{
		{name: "ascending inclusive upper bound", query: "(400px < width <= 900px)", valid: true, want: true},
		{name: "ascending inclusive lower bound", query: "(400px <= width < 900px)", valid: true, want: true},
		{name: "descending inclusive upper bound", query: "(900px > width >= 400px)", valid: true, want: true},
		{name: "descending inclusive lower bound", query: "(900px >= width > 400px)", valid: true, want: true},
		{name: "ascending range does not match outside upper bound", query: "(400px < width < 700px)", valid: true, want: false},
		{name: "descending range does not match outside lower bound", query: "(900px > width > 900px)", valid: true, want: false},
		{name: "mixed ascending and descending operators", query: "(400px < width >= 900px)", valid: false, want: false},
		{name: "mixed descending and ascending operators", query: "(900px > width <= 400px)", valid: false, want: false},
		{name: "equality cannot be a chain operator", query: "(400px = width < 900px)", valid: false, want: false},
		{name: "equality cannot be the second chain operator", query: "(400px < width = 900px)", valid: false, want: false},
		{name: "opposing strict operators are invalid", query: "(400px < width > 900px)", valid: false, want: false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := cssViewportFeatureCanEvaluate(tc.query, 800, 600); got != tc.valid {
				t.Fatalf("cssViewportFeatureCanEvaluate(%q) = %v, want %v", tc.query, got, tc.valid)
			}
			if got := cssViewportFeatureMatches(tc.query, 800, 600); got != tc.want {
				t.Fatalf("cssViewportFeatureMatches(%q, 800, 600) = %v, want %v", tc.query, got, tc.want)
			}
			query := "screen and " + tc.query
			if got := stylesheetMediaAppliesForViewport(query, 800, 600); got != tc.want {
				t.Fatalf("stylesheetMediaAppliesForViewport(%q, 800, 600) = %v, want %v", query, got, tc.want)
			}
		})
	}
}

// TestCSSViewportRangeChainDirectionAcrossFeatureFamilies keeps the MQ4
// chained-range grammar consistent for ratios, resolutions, and integer features.
func TestCSSViewportRangeChainDirectionAcrossFeatureFamilies(t *testing.T) {
	for _, tc := range []struct {
		name    string
		feature string
		valid   bool
		want    bool
	}{
		{name: "aspect ratio ascending", feature: "(1/1 < aspect-ratio < 2/1)", valid: true, want: true},
		{name: "aspect ratio descending", feature: "(2/1 > aspect-ratio >= 1/1)", valid: true, want: true},
		{name: "aspect ratio mixed direction", feature: "(2/1 > aspect-ratio < 1/1)", valid: false, want: false},
		{name: "resolution ascending", feature: "(0.5dppx < resolution < 2dppx)", valid: true, want: true},
		{name: "resolution descending", feature: "(2dppx > resolution >= 1dppx)", valid: true, want: true},
		{name: "resolution ascending includes lower equivalent dpi boundary", feature: "(96dpi <= resolution < 2dppx)", valid: true, want: true},
		{name: "resolution ascending includes upper equivalent dpcm boundary", feature: "(0.5dppx < resolution <= 37.7952755906dpcm)", valid: true, want: true},
		{name: "resolution descending includes lower equivalent dpcm boundary", feature: "(37.7952755906dpcm >= resolution > 0.5dppx)", valid: true, want: true},
		{name: "resolution descending includes upper equivalent dpi boundary", feature: "(2dppx > resolution >= 96dpi)", valid: true, want: true},
		{name: "resolution ascending strict lower equivalent boundary excludes equality", feature: "(96dpi < resolution < 2dppx)", valid: true, want: false},
		{name: "resolution ascending strict upper equivalent boundary excludes equality", feature: "(0.5dppx < resolution < 96dpi)", valid: true, want: false},
		{name: "resolution descending strict lower equivalent boundary excludes equality", feature: "(96dpi > resolution > 0.5dppx)", valid: true, want: false},
		{name: "resolution descending strict upper equivalent boundary excludes equality", feature: "(2dppx > resolution > 96dpi)", valid: true, want: false},
		{name: "resolution ascending rounded dpcm lower and upper boundaries", feature: "(37.7952755906dpcm <= resolution <= 37.7952755906dpcm)", valid: true, want: true},
		{name: "resolution descending rounded dpcm boundaries", feature: "(37.7952755906dpcm >= resolution >= 37.7952755906dpcm)", valid: true, want: true},
		{name: "resolution x alias ascending inclusive", feature: "(1x <= resolution <= 2x)", valid: true, want: true},
		{name: "resolution x alias descending inclusive", feature: "(2x >= resolution >= 1x)", valid: true, want: true},
		{name: "resolution x alias strict lower excludes equality", feature: "(1x < resolution < 2x)", valid: true, want: false},
		{name: "resolution x alias strict upper excludes equality", feature: "(0.5x < resolution < 1x)", valid: true, want: false},
		{name: "resolution dpcm just below exact equivalent", feature: "(37.7952755905dpcm <= resolution < 2dppx)", valid: true, want: true},
		{name: "resolution dpcm just above exact equivalent", feature: "(37.7952755906dpcm < resolution < 2dppx)", valid: true, want: false},
		{name: "resolution negative lower bound", feature: "(-1dppx < resolution <= 1dppx)", valid: true, want: true},
		{name: "resolution signed negative zero lower bound", feature: "(-0dppx < resolution <= 1dppx)", valid: true, want: true},
		{name: "resolution signed negative zero inclusive lower bound", feature: "(-0dppx <= resolution < 1dppx)", valid: true, want: false},
		{name: "resolution signed negative zero upper bound", feature: "(0dppx < resolution <= 1dppx)", valid: true, want: true},
		{name: "resolution signed negative zero equality remains distinct from positive actual resolution", feature: "(-0dppx = resolution)", valid: true, want: false},
		{name: "resolution negative upper bound excludes positive viewport", feature: "(-2dppx < resolution < 0dppx)", valid: true, want: false},
		{name: "resolution non-finite bound rejected", feature: "(1e999dppx < resolution < 2dppx)", valid: false, want: false},
		{name: "resolution minimum supported positive exponent ascending", feature: "(1e-400dppx < resolution < 2dppx)", valid: true, want: true},
		{name: "resolution minimum supported positive exponent inclusive ascending", feature: "(1e-400dppx <= resolution <= 1e400dppx)", valid: true, want: true},
		{name: "resolution maximum supported positive exponent descending", feature: "(1e400dppx > resolution > 1e-400dppx)", valid: true, want: true},
		{name: "resolution maximum supported positive exponent feature first", feature: "(resolution < 1e400dppx)", valid: true, want: true},
		{name: "resolution minimum supported positive exponent value first", feature: "(1e-400dppx < resolution)", valid: true, want: true},
		{name: "resolution maximum exponent strict lower boundary excludes equality", feature: "(1e400dppx < resolution)", valid: true, want: false},
		{name: "resolution minimum exponent strict upper boundary excludes positive resolution", feature: "(resolution < 1e-400dppx)", valid: true, want: false},
		{name: "resolution exponent below supported limit rejected", feature: "(1e-401dppx < resolution < 2dppx)", valid: false, want: false},
		{name: "resolution exponent above supported limit rejected", feature: "(1e401dppx > resolution > 0.5dppx)", valid: false, want: false},
		{name: "resolution minimum exponent dpi conversion", feature: "(1e-400dpi < resolution < 2dppx)", valid: true, want: true},
		{name: "resolution maximum exponent dpi conversion", feature: "(1e400dpi > resolution > 0.5dppx)", valid: true, want: true},
		{name: "resolution minimum exponent dpcm conversion", feature: "(1e-400dpcm < resolution < 2dppx)", valid: true, want: true},
		{name: "resolution maximum exponent dpcm conversion", feature: "(1e400dpcm > resolution > 0.5dppx)", valid: true, want: true},
		{name: "resolution maximum exponent x alias conversion", feature: "(1e400x > resolution > 1e-400dppx)", valid: true, want: true},
		{name: "resolution minimum exponent x alias conversion", feature: "(1e-400x < resolution < 2dppx)", valid: true, want: true},
		{name: "resolution maximum exponent x alias descending conversion", feature: "(2dppx > resolution > 1e400x)", valid: true, want: false},
		{name: "resolution direct comparison with minimum exponent x alias", feature: "(resolution > 1e-400x)", valid: true, want: true},
		{name: "resolution direct comparison with maximum exponent x alias value first", feature: "(1e400x > resolution)", valid: true, want: true},
		{name: "resolution exponent below supported limit rejected for dpi", feature: "(1e-401dpi < resolution < 2dppx)", valid: false, want: false},
		{name: "resolution exponent above supported limit rejected for dpcm", feature: "(1e401dpcm > resolution > 0.5dppx)", valid: false, want: false},
		{name: "resolution exponent below supported limit rejected for x alias", feature: "(1e-401x < resolution < 2dppx)", valid: false, want: false},
		{name: "resolution exponent above supported limit rejected for x alias", feature: "(1e401x > resolution > 0.5dppx)", valid: false, want: false},
		{name: "resolution direct comparison with minimum exponent dpcm", feature: "(resolution > 1e-400dpcm)", valid: true, want: true},
		{name: "resolution direct comparison with maximum exponent dpi", feature: "(resolution < 1e400dpi)", valid: true, want: true},
		{name: "resolution mixed direction", feature: "(2dppx > resolution < 0.5dppx)", valid: false, want: false},
		{name: "color depth ascending", feature: "(7 < color < 9)", valid: true, want: true},
		{name: "color depth descending", feature: "(9 > color >= 7)", valid: true, want: true},
		{name: "color depth mixed direction", feature: "(9 > color < 7)", valid: false, want: false},
		{name: "viewport segments ascending", feature: "(0 < horizontal-viewport-segments <= 2)", valid: true, want: true},
		{name: "viewport segments descending", feature: "(2 >= horizontal-viewport-segments > 0)", valid: true, want: true},
		{name: "viewport segments mixed direction", feature: "(2 > horizontal-viewport-segments < 0)", valid: false, want: false},
		{name: "color depth inclusive exact value", feature: "(8 <= color <= 8)", valid: true, want: true},
		{name: "color depth strict exact lower boundary", feature: "(8 < color < 9)", valid: true, want: false},
		{name: "color depth strict exact upper boundary", feature: "(7 < color < 8)", valid: true, want: false},
		{name: "color depth outside lower bound", feature: "(9 < color < 10)", valid: true, want: false},
		{name: "color depth negative lower bound", feature: "(-1 < color <= 8)", valid: true, want: true},
		{name: "monochrome zero inclusive chain", feature: "(-1 < monochrome <= 0)", valid: true, want: true},
		{name: "monochrome zero strict chain", feature: "(-1 < monochrome < 0)", valid: true, want: false},
		{name: "color index zero inclusive chain", feature: "(-1 <= color-index <= 0)", valid: true, want: true},
		{name: "color index negative upper bound", feature: "(-2 < color-index < -1)", valid: true, want: false},
		{name: "horizontal segments exact inclusive", feature: "(1 <= horizontal-viewport-segments <= 1)", valid: true, want: true},
		{name: "horizontal segments strict exact", feature: "(1 < horizontal-viewport-segments < 2)", valid: true, want: false},
		{name: "vertical segments descending inclusive", feature: "(2 >= vertical-viewport-segments >= 1)", valid: true, want: true},
		{name: "vertical segments outside lower bound", feature: "(2 > vertical-viewport-segments > 1)", valid: true, want: false},
		{name: "integer range fractional bound rejected", feature: "(0.5 < color < 9)", valid: false, want: false},
		{name: "integer range exponent bound rejected", feature: "(1e2 < color < 200)", valid: false, want: false},
		{name: "monochrome fractional lower bound rejected", feature: "(0.5 < monochrome < 2)", valid: false, want: false},
		{name: "monochrome exponent upper bound rejected", feature: "(0 < monochrome < 1e2)", valid: false, want: false},
		{name: "color index fractional upper bound rejected", feature: "(0 < color-index < 1.5)", valid: false, want: false},
		{name: "color index exponent lower bound rejected", feature: "(1e1 < color-index < 20)", valid: false, want: false},
		{name: "horizontal segments fractional bound rejected", feature: "(0 < horizontal-viewport-segments < 1.5)", valid: false, want: false},
		{name: "horizontal segments exponent bound rejected", feature: "(1e0 < horizontal-viewport-segments < 2)", valid: false, want: false},
		{name: "vertical segments fractional bound rejected", feature: "(0.5 < vertical-viewport-segments < 2)", valid: false, want: false},
		{name: "vertical segments exponent bound rejected", feature: "(0 < vertical-viewport-segments < 2e0)", valid: false, want: false},
		{name: "monochrome mixed direction rejected", feature: "(1 > monochrome < 0)", valid: false, want: false},
		{name: "color index mixed direction rejected", feature: "(0 < color-index > 2)", valid: false, want: false},
		{name: "horizontal segments mixed direction rejected", feature: "(2 > horizontal-viewport-segments < 0)", valid: false, want: false},
		{name: "vertical segments mixed direction rejected", feature: "(0 < vertical-viewport-segments > 2)", valid: false, want: false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := cssViewportFeatureCanEvaluate(tc.feature, 800, 600); got != tc.valid {
				t.Fatalf("cssViewportFeatureCanEvaluate(%q) = %v, want %v", tc.feature, got, tc.valid)
			}
			if got := cssViewportFeatureMatches(tc.feature, 800, 600); got != tc.want {
				t.Fatalf("cssViewportFeatureMatches(%q, 800, 600) = %v, want %v", tc.feature, got, tc.want)
			}
			query := "screen and " + tc.feature
			if got := stylesheetMediaAppliesForViewport(query, 800, 600); got != tc.want {
				t.Fatalf("stylesheetMediaAppliesForViewport(%q, 800, 600) = %v, want %v", query, got, tc.want)
			}
		})
	}
}

// TestCSSViewportRangeComparisonOperandOrder checks that the feature-first
// and value-first forms preserve comparison direction for every range family.
func TestCSSViewportRangeComparisonOperandOrder(t *testing.T) {
	for _, tc := range []struct {
		name    string
		feature string
		valid   bool
		want    bool
	}{
		{name: "aspect ratio equality feature first", feature: "(aspect-ratio = 4/3)", valid: true, want: true},
		{name: "range equality rejects adjacent decimal below viewport ratio", feature: "(aspect-ratio = 1.3333333333333332)", valid: true, want: false},
		{name: "range greater-than accepts adjacent decimal below viewport ratio", feature: "(aspect-ratio > 1.3333333333333332)", valid: true, want: true},
		{name: "range value-first exact decimal comparison", feature: "(1.3333333333333332 < aspect-ratio)", valid: true, want: true},
		{name: "range exponent ratio exact equality", feature: "(aspect-ratio = 4e0/3e0)", valid: true, want: true},
		{name: "range exponent ratio exact upper bound", feature: "(aspect-ratio < 4.1e0/3e0)", valid: true, want: true},
		{name: "single-number ratio uses implicit denominator", feature: "(aspect-ratio = 1.3333333333333333)", valid: true, want: true},
		{name: "single-number ratio equality value first", feature: "(1.3333333333333333 = aspect-ratio)", valid: true, want: true},
		{name: "single-number ratio equality does not absorb next decimal", feature: "(aspect-ratio = 1.3333333333333334)", valid: true, want: false},
		{name: "single-number ratio equality does not absorb previous decimal", feature: "(aspect-ratio = 1.3333333333333332)", valid: true, want: false},
		{name: "exponent ratio numerator and denominator", feature: "(aspect-ratio = 4e0/3e0)", valid: true, want: true},
		{name: "exponent ratio greater-than comparison", feature: "(aspect-ratio > 1e0)", valid: true, want: true},
		{name: "signed positive ratio operands", feature: "(aspect-ratio = +4/+3)", valid: true, want: true},
		{name: "zero ratio numerator is valid but unequal", feature: "(aspect-ratio = 0/1)", valid: true, want: false},
		{name: "zero ratio denominator is invalid", feature: "(aspect-ratio = 4/0)", valid: false, want: false},
		{name: "negative ratio numerator is invalid", feature: "(aspect-ratio = -4/3)", valid: false, want: false},
		{name: "multiple ratio separators are invalid", feature: "(aspect-ratio = 4/3/2)", valid: false, want: false},
		{name: "positive sign in feature-first length", feature: "(width >= +6e2px)", valid: true, want: true},
		{name: "positive sign in value-first length", feature: "(+600px <= width)", valid: true, want: true},
		{name: "fractional exponent length", feature: "(width > .5e3px)", valid: true, want: true},
		{name: "fractional exponent exact equality", feature: "(.8e3px = width)", valid: true, want: true},
		{name: "unitless zero range bound", feature: "(width >= 0)", valid: true, want: true},
		{name: "positive unitless zero range bound", feature: "(+0 = width)", valid: true, want: false},
		{name: "negative zero strict greater feature first", feature: "(width > -0px)", valid: true, want: true},
		{name: "negative zero strict less value first", feature: "(-0px < width)", valid: true, want: true},
		{name: "negative zero inclusive greater feature first", feature: "(width >= -0px)", valid: true, want: true},
		{name: "negative zero inclusive less value first", feature: "(-0px <= width)", valid: true, want: true},
		{name: "negative zero strict less feature first", feature: "(width < -0px)", valid: true, want: false},
		{name: "negative zero strict greater value first", feature: "(-0px > width)", valid: true, want: false},
		{name: "negative zero inclusive less feature first", feature: "(width <= -0px)", valid: true, want: false},
		{name: "negative zero inclusive greater value first", feature: "(-0px >= width)", valid: true, want: false},
		{name: "negative subnormal strict greater feature first", feature: "(width > -1e-320px)", valid: true, want: true},
		{name: "negative subnormal strict less value first", feature: "(-1e-320px < width)", valid: true, want: true},
		{name: "negative subnormal strict less feature first", feature: "(width < -1e-320px)", valid: true, want: false},
		{name: "negative subnormal strict greater value first", feature: "(-1e-320px > width)", valid: true, want: false},
		{name: "missing numeric significand", feature: "(width >= +px)", valid: false, want: false},
		{name: "incomplete exponent", feature: "(width >= 1e+px)", valid: false, want: false},
		{name: "multiple decimal points", feature: "(width >= 1..0px)", valid: false, want: false},
		{name: "aspect ratio equality value first", feature: "(4/3 = aspect-ratio)", valid: true, want: true},
		{name: "aspect ratio greater feature first", feature: "(aspect-ratio > 1/1)", valid: true, want: true},
		{name: "aspect ratio less value first", feature: "(1/1 < aspect-ratio)", valid: true, want: true},
		{name: "aspect ratio inclusive boundary", feature: "(4/3 >= aspect-ratio)", valid: true, want: true},
		{name: "aspect ratio chain rejects lower decimal bound above actual", feature: "(1.3333333333333334 < aspect-ratio < 1.34)", valid: true, want: false},
		{name: "aspect ratio unequal", feature: "(aspect-ratio = 16/9)", valid: true, want: false},
		{name: "resolution equality feature first", feature: "(resolution = 1dppx)", valid: true, want: true},
		{name: "resolution equality value first", feature: "(1dppx = resolution)", valid: true, want: true},
		{name: "resolution greater feature first", feature: "(resolu\\74 ion > 0.5dppx)", valid: true, want: true},
		{name: "resolution less value first", feature: "(0.5dppx < resolution)", valid: true, want: true},
		{name: "resolution unequal", feature: "(resolution = 2dppx)", valid: true, want: false},
		{name: "resolution negative zero strict greater feature first", feature: "(resolution > -0dppx)", valid: true, want: true},
		{name: "resolution negative zero strict less value first", feature: "(-0dppx < resolution)", valid: true, want: true},
		{name: "resolution negative zero inclusive greater feature first", feature: "(resolution >= -0dppx)", valid: true, want: true},
		{name: "resolution negative zero inclusive less value first", feature: "(-0dppx <= resolution)", valid: true, want: true},
		{name: "resolution negative zero strict less feature first", feature: "(resolution < -0dppx)", valid: true, want: false},
		{name: "resolution negative zero strict greater value first", feature: "(-0dppx > resolution)", valid: true, want: false},
		{name: "resolution negative subnormal strict greater feature first", feature: "(resolution > -1e-320dppx)", valid: true, want: true},
		{name: "resolution negative subnormal strict less value first", feature: "(-1e-320dppx < resolution)", valid: true, want: true},
		{name: "resolution negative subnormal strict less feature first", feature: "(resolution < -1e-320dppx)", valid: true, want: false},
		{name: "resolution negative subnormal strict greater value first", feature: "(-1e-320dppx > resolution)", valid: true, want: false},
		{name: "color equality feature first", feature: "(color = 8)", valid: true, want: true},
		{name: "color equality value first", feature: "(8 = color)", valid: true, want: true},
		{name: "color greater feature first", feature: "(color > 7)", valid: true, want: true},
		{name: "color less value first", feature: "(7 < color)", valid: true, want: true},
		{name: "color inclusive boundary", feature: "(8 >= color)", valid: true, want: true},
		{name: "color unequal", feature: "(color = 9)", valid: true, want: false},
		{name: "segment equality feature first", feature: "(horizontal-viewport-segments = 1)", valid: true, want: true},
		{name: "segment equality value first", feature: "(1 = horizontal-viewport-segments)", valid: true, want: true},
		{name: "segment greater feature first", feature: "(horizontal-viewport-segments > 0)", valid: true, want: true},
		{name: "segment less value first", feature: "(0 < \\68 orizontal-viewport-segments)", valid: true, want: true},
		{name: "segment unequal", feature: "(horizontal-viewport-segments = 2)", valid: true, want: false},
		{name: "escaped aspect ratio feature first", feature: "(aspect-\\72 atio > 1/1)", valid: true, want: true},
		{name: "escaped aspect ratio value first", feature: "(1/1 < aspect-\\72 atio)", valid: true, want: true},
		{name: "escaped aspect ratio inclusive value first", feature: "(2/1 >= aspect-\\72 atio)", valid: true, want: true},
		{name: "escaped resolution feature first", feature: "(resolution > 0.5dppx)", valid: true, want: true},
		{name: "escaped resolution value first", feature: "(0.5dppx < resolu\\74 ion)", valid: true, want: true},
		{name: "escaped width feature first", feature: "(wi\\64 th >= 600px)", valid: true, want: true},
		{name: "escaped width feature with tab terminator", feature: "(wi\\64\tth >= 600px)", valid: true, want: true},
		{name: "escaped width feature with CRLF terminator", feature: "(wi\\64\r\nth >= 600px)", valid: true, want: true},
		{name: "escaped width feature with form-feed terminator", feature: "(wi\\64\fth >= 600px)", valid: true, want: true},
		{name: "escaped width feature with LF terminator", feature: "(wi\\64\nth >= 600px)", valid: true, want: true},
		{name: "escaped resolution unit with LF terminator", feature: "(resolution > 0.5dpp\\78\n)", valid: true, want: true},
		{name: "escaped resolution unit with form-feed terminator", feature: "(resolution > 0.5dpp\\78\f)", valid: true, want: true},
		{name: "escaped resolution unit with tab terminator", feature: "(resolution > 0.5dpp\\78\t)", valid: true, want: true},
		{name: "escaped resolution unit with CRLF terminator", feature: "(resolution > 0.5dpp\\78\r\n)", valid: true, want: true},
		{name: "six-digit width feature escape", feature: "(wi\\000064th >= 600px)", valid: true, want: true},
		{name: "six-digit resolution unit escape", feature: "(resolution > 0.5dpp\\000078)", valid: true, want: true},
		{name: "six-digit escaped px unit in width range", feature: "(width >= 600p\\000078)", valid: true, want: true},
		{name: "six-digit escaped px unit in reversed width range", feature: "(600p\\000078 <= width)", valid: true, want: true},
		{name: "escaped px unit with space terminator in width range", feature: "(width >= 600p\\78 )", valid: true, want: true},
		{name: "escaped px unit with tab terminator in width range", feature: "(width >= 600p\\78\t)", valid: true, want: true},
		{name: "escaped px unit with CRLF terminator in width range", feature: "(width >= 600p\\78\r\n)", valid: true, want: true},
		{name: "seventh hexadecimal digit is not part of px unit escape", feature: "(width >= 600p\\0000780)", valid: false, want: false},
		{name: "escaped rem length unit in width range", feature: "(width >= 1r\\65 m)", valid: true, want: true},
		{name: "escaped em length unit in width range", feature: "(width >= 1e\\6d)", valid: true, want: true},
		{name: "escaped inch length unit in width range", feature: "(width >= 1i\\6e)", valid: true, want: true},
		{name: "escaped centimeter length unit in width range", feature: "(width >= 1c\\6d)", valid: true, want: true},
		{name: "escaped millimeter length unit in width range", feature: "(width >= 1m\\6d)", valid: true, want: true},
		{name: "escaped quarter-millimeter length unit in width range", feature: "(width >= 1\\71)", valid: true, want: true},
		{name: "escaped point length unit in width range", feature: "(width >= 1p\\74)", valid: true, want: true},
		{name: "escaped pica length unit in width range", feature: "(width >= 1p\\63)", valid: true, want: true},
		{name: "escaped rem unit in negative width range bound", feature: "(width > -1r\\65 m)", valid: true, want: false},
		{name: "seventh hexadecimal digit is not part of width escape", feature: "(wi\\0000640th >= 600px)", valid: false, want: false},
		{name: "seventh hexadecimal digit is not part of resolution unit escape", feature: "(resolution > 0.5dpp\\0000780)", valid: false, want: false},
		{name: "null code point escape does not form width feature", feature: "(wi\\0th >= 600px)", valid: false, want: false},
		{name: "surrogate code point escape does not form width feature", feature: "(wi\\D800th >= 600px)", valid: false, want: false},
		{name: "out-of-range code point escape does not form width feature", feature: "(wi\\110000th >= 600px)", valid: false, want: false},
		{name: "out-of-range code point escape does not form resolution unit", feature: "(resolution > 0.5dpp\\110000)", valid: false, want: false},
		{name: "escaped width value first", feature: "(600px <= wi\\64 th)", valid: true, want: true},
		{name: "escaped color feature first", feature: "(col\\6fr > 7)", valid: true, want: true},
		{name: "escaped color value first", feature: "(7 < col\\6fr)", valid: true, want: true},
		{name: "escaped horizontal segments feature first", feature: "(\\68 orizontal-viewport-segments >= 1)", valid: true, want: true},
		{name: "escaped horizontal segments value first", feature: "(0 < horizontal-viewport-segments)", valid: true, want: true},
		{name: "escaped aspect ratio descending chained range", feature: "(2/1 > aspect-\\72 atio >= 1/1)", valid: true, want: true},
		{name: "escaped width ascending chained range", feature: "(600px < wi\\64 th <= 900px)", valid: true, want: true},
		{name: "escaped resolution descending chained range", feature: "(2dppx > resolu\\74 ion >= 0.5dppx)", valid: true, want: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := cssViewportFeatureCanEvaluate(tc.feature, 800, 600); got != tc.valid {
				t.Fatalf("cssViewportFeatureCanEvaluate(%q) = %v, want %v", tc.feature, got, tc.valid)
			}
			if got := cssViewportFeatureMatches(tc.feature, 800, 600); got != tc.want {
				t.Fatalf("cssViewportFeatureMatches(%q, 800, 600) = %v, want %v", tc.feature, got, tc.want)
			}
			query := "screen and " + tc.feature
			if got := stylesheetMediaAppliesForViewport(query, 800, 600); got != tc.want {
				t.Fatalf("stylesheetMediaAppliesForViewport(%q, 800, 600) = %v, want %v", query, got, tc.want)
			}
		})
	}
}

func TestCSSViewportRangeResolutionEquivalentUnitEquality(t *testing.T) {
	for _, tc := range []struct {
		name    string
		feature string
		want    bool
	}{
		{name: "dppx equals equivalent dpcm feature first", feature: "(resolution = 37.79527559055118dpcm)", want: true},
		{name: "dpcm equals dppx value first", feature: "(37.79527559055118dpcm = resolution)", want: true},
		{name: "dppx equals equivalent dpi", feature: "(96dpi = resolution)", want: true},
		{name: "resolution strict greater than equivalent dpi is false", feature: "(resolution > 96dpi)", want: false},
		{name: "resolution inclusive greater than equivalent dpi", feature: "(resolution >= 96dpi)", want: true},
		{name: "equivalent dpi strict less than resolution is false", feature: "(96dpi < resolution)", want: false},
		{name: "equivalent dpi inclusive less than resolution", feature: "(96dpi <= resolution)", want: true},
		{name: "resolution strict greater than rounded dpcm is false", feature: "(resolution > 37.7952755906dpcm)", want: false},
		{name: "resolution inclusive greater than rounded dpcm", feature: "(resolution >= 37.7952755906dpcm)", want: true},
		{name: "rounded dpcm strict less than resolution is false", feature: "(37.7952755906dpcm < resolution)", want: false},
		{name: "rounded dpcm inclusive less than resolution", feature: "(37.7952755906dpcm <= resolution)", want: true},
		{name: "equivalent unit chained range includes boundary", feature: "(96dpi <= resolution <= 37.7952755906dpcm)", want: true},
		{name: "equivalent unit chained strict range excludes boundary", feature: "(96dpi < resolution <= 37.7952755906dpcm)", want: false},
		{name: "dpcm outside conversion tolerance stays unequal", feature: "(resolution = 37.7952756dpcm)", want: false},
		{name: "dpi above dppx equality remains distinct without dpcm tolerance", feature: "(resolution = 96.0000000096dpi)", want: false},
		{name: "dpi below dppx equality remains distinct without dpcm tolerance", feature: "(95.9999999904dpi = resolution)", want: false},
		{name: "dppx above equality remains distinct without unit tolerance", feature: "(resolution = 1.0000000001dppx)", want: false},
		{name: "dppx below equality remains distinct without unit tolerance", feature: "(0.9999999999dppx = resolution)", want: false},
		{name: "dpi above equality remains strict greater from feature side", feature: "(resolution > 96.0000000096dpi)", want: false},
		{name: "dpi above equality remains strict greater value first", feature: "(96.0000000096dpi > resolution)", want: true},
		{name: "dpi above equality remains inclusive greater from feature side", feature: "(resolution >= 96.0000000096dpi)", want: false},
		{name: "dpi below equality remains strict less value first", feature: "(95.9999999904dpi < resolution)", want: true},
		{name: "dpi below equality remains strict less from feature side", feature: "(resolution < 95.9999999904dpi)", want: false},
		{name: "dpi below equality remains inclusive less value first", feature: "(95.9999999904dpi <= resolution)", want: true},
		{name: "dppx above equality remains strict greater from feature side", feature: "(resolution > 1.0000000001dppx)", want: false},
		{name: "dppx above equality remains strict greater value first", feature: "(1.0000000001dppx > resolution)", want: true},
		{name: "dppx above equality remains inclusive greater from feature side", feature: "(resolution >= 1.0000000001dppx)", want: false},
		{name: "dppx below equality remains strict less value first", feature: "(0.9999999999dppx < resolution)", want: true},
		{name: "dppx below equality remains strict less from feature side", feature: "(resolution < 0.9999999999dppx)", want: false},
		{name: "dppx below equality remains inclusive less value first", feature: "(0.9999999999dppx <= resolution)", want: true},
		{name: "x alias above dppx equality remains distinct without dpcm tolerance", feature: "(resolution = 1.0000000001x)", want: false},
		{name: "x alias below dppx equality remains distinct without dpcm tolerance", feature: "(0.9999999999x = resolution)", want: false},
		{name: "x alias above equality remains distinct in reversed order", feature: "(1.0000000001x = resolution)", want: false},
		{name: "x alias below equality remains distinct in feature-first order", feature: "(resolution = 0.9999999999x)", want: false},
		{name: "dpcm lower equality tolerance boundary is inclusive", feature: "(resolution = 37.795275586771653544dpcm)", want: true},
		{name: "dpcm upper equality tolerance boundary is inclusive", feature: "(resolution = 37.795275594330708661dpcm)", want: true},
		{name: "dpcm just below lower equality tolerance is distinct", feature: "(resolution = 37.795275586771275591dpcm)", want: false},
		{name: "dpcm just above upper equality tolerance is distinct", feature: "(resolution = 37.795275594331086614dpcm)", want: false},
		{name: "dpcm below lower tolerance is strictly less than resolution", feature: "(37.795275586771275591dpcm < resolution)", want: true},
		{name: "dpcm below lower tolerance is inclusively less than resolution", feature: "(37.795275586771275591dpcm <= resolution)", want: true},
		{name: "dpcm below lower tolerance is not greater than resolution", feature: "(37.795275586771275591dpcm > resolution)", want: false},
		{name: "dpcm above upper tolerance is strictly greater than resolution", feature: "(37.795275594331086614dpcm > resolution)", want: true},
		{name: "dpcm above upper tolerance is inclusively greater than resolution", feature: "(37.795275594331086614dpcm >= resolution)", want: true},
		{name: "resolution is strictly greater than dpcm below lower tolerance", feature: "(resolution > 37.795275586771275591dpcm)", want: true},
		{name: "resolution is inclusively greater than dpcm below lower tolerance", feature: "(resolution >= 37.795275586771275591dpcm)", want: true},
		{name: "resolution is strictly less than dpcm above upper tolerance", feature: "(resolution < 37.795275594331086614dpcm)", want: true},
		{name: "resolution is inclusively less than dpcm above upper tolerance", feature: "(resolution <= 37.795275594331086614dpcm)", want: true},
		{name: "dpcm lower equality tolerance boundary is inclusive value first", feature: "(37.795275586771653544dpcm = resolution)", want: true},
		{name: "dpcm rounded lower equality edge is inclusive value first", feature: "(37.795275586771653543dpcm = resolution)", want: true},
		{name: "dpcm upper equality tolerance boundary is inclusive value first", feature: "(37.795275594330708661dpcm = resolution)", want: true},
		{name: "dpcm just below lower equality tolerance is distinct value first", feature: "(37.795275586771275591dpcm = resolution)", want: false},
		{name: "dpcm just above upper equality tolerance is distinct value first", feature: "(37.795275594331086614dpcm = resolution)", want: false},
		{name: "scientific dpcm lower equality tolerance boundary is inclusive", feature: "(resolution = 3.7795275586771653544e1dpcm)", want: true},
		{name: "scientific dpcm upper equality tolerance boundary is inclusive value first", feature: "(3.7795275594330708661e1dpcm = resolution)", want: true},
		{name: "escaped dpcm lower tolerance boundary remains inclusive", feature: `(resolution = 37.795275586771653544d\70 cm)`, want: true},
		{name: "escaped dpcm just outside lower tolerance remains distinct", feature: `(37.795275586771275591d\70 cm = resolution)`, want: false},
		{name: "dpcm lower tolerance boundary strict value-first comparison excludes equality", feature: "(37.795275586771653544dpcm < resolution)", want: false},
		{name: "dpcm rounded lower equality edge strict value-first comparison excludes equality", feature: "(37.795275586771653543dpcm < resolution)", want: false},
		{name: "dpcm lower tolerance boundary inclusive value-first comparison includes equality", feature: "(37.795275586771653544dpcm <= resolution)", want: true},
		{name: "dpcm upper tolerance boundary strict value-first comparison excludes equality", feature: "(37.795275594330708661dpcm > resolution)", want: false},
		{name: "dpcm upper tolerance boundary inclusive value-first comparison includes equality", feature: "(37.795275594330708661dpcm >= resolution)", want: true},
		{name: "unequal resolution remains false", feature: "(2dppx = resolution)", want: false},
		{name: "uppercase DPPX is equivalent to one", feature: "(resolution = 1DPPX)", want: true},
		{name: "uppercase DPI is equivalent to one", feature: "(96DPI = resolution)", want: true},
		{name: "uppercase DPCM is equivalent within decimal tolerance", feature: "(resolution = 37.7952755906DPCM)", want: true},
		{name: "escaped DPPX unit remains equivalent", feature: `(resolution = 1dpp\78)`, want: true},
		{name: "escaped DPI unit remains equivalent value first", feature: `(96d\70 i = resolution)`, want: true},
		{name: "escaped DPCM unit remains equivalent", feature: `(resolution = 37.7952755906d\70 cm)`, want: true},
		{name: "escaped unit strict comparison preserves equality", feature: `(resolution > 1dp\70 x)`, want: false},
		{name: "escaped unit inclusive comparison preserves equality", feature: `(1dp\70 x <= resolution)`, want: true},
		{name: "uppercase non-equivalent DPI remains unequal", feature: "(resolution = 97DPI)", want: false},
		{name: "negative resolution equality remains false", feature: "(resolution = -1dppx)", want: false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := cssViewportFeatureCanEvaluate(tc.feature, 800, 600); !got {
				t.Fatalf("cssViewportFeatureCanEvaluate(%q) = false, want true", tc.feature)
			}
			if got := cssViewportFeatureMatches(tc.feature, 800, 600); got != tc.want {
				t.Fatalf("cssViewportFeatureMatches(%q) = %v, want %v", tc.feature, got, tc.want)
			}
			query := "screen and " + tc.feature
			if got := stylesheetMediaAppliesForViewport(query, 800, 600); got != tc.want {
				t.Fatalf("stylesheetMediaAppliesForViewport(%q) = %v, want %v", query, got, tc.want)
			}
		})
	}
}

func TestCSSViewportRangeLengthEquivalentUnitEquality(t *testing.T) {
	for _, tc := range []struct {
		name    string
		feature string
		width   int
		height  int
		want    bool
	}{
		{name: "width rem equals px", feature: "(width = 50rem)", width: 800, height: 600, want: true},
		{name: "width px value first", feature: "(800px = width)", width: 800, height: 600, want: true},
		{name: "width inches equals px", feature: "(width = 8.333333333333334in)", width: 800, height: 600, want: true},
		{name: "width centimeters equals px", feature: "(2.54cm = width)", width: 96, height: 600, want: true},
		{name: "width millimeters equals px", feature: "(width = 25.4mm)", width: 96, height: 600, want: true},
		{name: "width points equals px", feature: "(width = 600pt)", width: 800, height: 600, want: true},
		{name: "width picas equals px", feature: "(6pc = width)", width: 96, height: 600, want: true},
		{name: "height rem equals px", feature: "(height = 37.5rem)", width: 800, height: 600, want: true},
		{name: "near but distinct width remains unequal", feature: "(width = 800.0000002px)", width: 800, height: 600, want: false},
		{name: "uppercase PX unit equals viewport width", feature: "(width = 800PX)", width: 800, height: 600, want: true},
		{name: "uppercase REM unit equals viewport width", feature: "(50REM = width)", width: 800, height: 600, want: true},
		{name: "uppercase physical unit equals viewport width", feature: "(width = 8.333333333333334IN)", width: 800, height: 600, want: true},
		{name: "escaped PX unit equals viewport width", feature: `(width = 800p\78)`, width: 800, height: 600, want: true},
		{name: "escaped REM unit equals viewport width value first", feature: `(50r\65 m = width)`, width: 800, height: 600, want: true},
		{name: "escaped EM unit equals viewport width", feature: `(width = 50e\6d)`, width: 800, height: 600, want: true},
		{name: "escaped unit strict comparison preserves equality", feature: `(width > 800p\78)`, width: 800, height: 600, want: false},
		{name: "escaped unit inclusive comparison preserves equality", feature: `(800p\78 <= width)`, width: 800, height: 600, want: true},
		{name: "near but distinct uppercase PX remains unequal", feature: "(width = 800.0000002PX)", width: 800, height: 600, want: false},
		{name: "width quarter millimeters equals px", feature: "(width = 101.6q)", width: 96, height: 600, want: true},
		{name: "width millimeters exact conversion", feature: "(25.4mm = width)", width: 96, height: 600, want: true},
		{name: "width centimeters exact conversion", feature: "(width = 2.54cm)", width: 96, height: 600, want: true},
		{name: "width points exact conversion", feature: "(72pt = width)", width: 96, height: 600, want: true},
		{name: "width picas exact conversion", feature: "(width = 6pc)", width: 96, height: 600, want: true},
		{name: "width scientific notation px", feature: "(width = 8e2px)", width: 800, height: 600, want: true},
		{name: "width signed scientific notation physical unit", feature: "(+8.0e2px = width)", width: 800, height: 600, want: true},
		{name: "width uppercase scientific notation unit", feature: "(width = 8E2PX)", width: 800, height: 600, want: true},
		{name: "width scientific notation remains distinct", feature: "(width = 8.000001e2px)", width: 800, height: 600, want: false},
		{name: "different width remains unequal", feature: "(width = 801px)", width: 800, height: 600, want: false},
		{name: "physical length strict greater rejects equality", feature: "(width > 25.4mm)", width: 96, height: 600, want: false},
		{name: "physical length inclusive greater accepts equality", feature: "(width >= 25.4mm)", width: 96, height: 600, want: true},
		{name: "physical length strict less rejects equality", feature: "(width < 72pt)", width: 96, height: 600, want: false},
		{name: "physical length inclusive less accepts equality", feature: "(width <= 72pt)", width: 96, height: 600, want: true},
		{name: "reversed physical length strict comparison rejects equality", feature: "(25.4mm < width)", width: 96, height: 600, want: false},
		{name: "reversed physical length inclusive comparison accepts equality", feature: "(25.4mm <= width)", width: 96, height: 600, want: true},
		{name: "negative physical length lower bound", feature: "(-25.4mm < width)", width: 96, height: 600, want: true},
		{name: "negative physical length upper bound remains false", feature: "(width < -25.4mm)", width: 96, height: 600, want: false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := cssViewportFeatureCanEvaluate(tc.feature, tc.width, tc.height); !got {
				t.Fatalf("cssViewportFeatureCanEvaluate(%q) = false, want true", tc.feature)
			}
			if got := cssViewportFeatureMatches(tc.feature, tc.width, tc.height); got != tc.want {
				t.Fatalf("cssViewportFeatureMatches(%q, %d, %d) = %v, want %v", tc.feature, tc.width, tc.height, got, tc.want)
			}
			query := "screen and " + tc.feature
			if got := stylesheetMediaAppliesForViewport(query, tc.width, tc.height); got != tc.want {
				t.Fatalf("stylesheetMediaAppliesForViewport(%q, %d, %d) = %v, want %v", query, tc.width, tc.height, got, tc.want)
			}
		})
	}
}

// TestCSSViewportLengthDimensionTokenBoundaries keeps malformed length
// dimensions from being accepted as valid viewport range operands.
func TestCSSViewportLengthDimensionTokenBoundaries(t *testing.T) {
	for _, tc := range []struct {
		media string
		valid bool
		match bool
	}{
		{"(width = 800px)", true, true},
		{`(width = 800p\78)`, true, true},
		{"(width = 800pxfoo)", false, false},
		{"(width = 800px2)", false, false},
		{"(width = 800px/)", false, false},
		{"(width = 800p)", false, false},
		{"(width = 800)", false, false},
		{"(width = 8e+px)", false, false},
		{"(width = 8e-px)", false, false},
		{"(width = .epx)", false, false},
		{"(width = 8..0px)", false, false},
		{`(width = 800p\78foo)`, false, false},
		{"(width = 0x)", false, false},
		{"(width = 1unknown)", false, false},
	} {
		if got := cssViewportFeatureCanEvaluate(tc.media, 800, 600); got != tc.valid {
			t.Errorf("cssViewportFeatureCanEvaluate(%q) = %v, want %v", tc.media, got, tc.valid)
		}
		if got := cssViewportFeatureMatches(tc.media, 800, 600); got != tc.match {
			t.Errorf("cssViewportFeatureMatches(%q) = %v, want %v", tc.media, got, tc.match)
		}
		if got := stylesheetMediaAppliesForViewport(tc.media, 800, 600); got != tc.match {
			t.Errorf("stylesheetMediaAppliesForViewport(%q) = %v, want %v", tc.media, got, tc.match)
		}
	}
}

func TestCSSViewportLengthNumericRangeBoundaries(t *testing.T) {
	for _, tc := range []struct {
		raw  string
		want bool
	}{
		{"0", true},
		{"0px", true},
		{"0e+100px", true},
		{"1e-320px", true},
		{"1e308px", true},
		{"1e308q", true},
		{"1e308in", false}, // finite input overflows during px conversion.
		{"1e309px", false}, // numeric token overflows float64.
		{"1e-400px", false}, // non-zero input underflows during parsing.
		{"-1px", false},
		{"NaNpx", false},
		{"Infpx", false},
	} {
		t.Run(tc.raw, func(t *testing.T) {
			got, ok := cssViewportLength(tc.raw)
			if ok != tc.want {
				t.Fatalf("cssViewportLength(%q) = (%v, %v), want valid=%v", tc.raw, got, ok, tc.want)
			}
			if ok && (math.IsNaN(got) || math.IsInf(got, 0)) {
				t.Fatalf("cssViewportLength(%q) returned non-finite value %v", tc.raw, got)
			}
		})
	}
}

func TestCSSViewportRangeLengthSignedZeroAndSubnormal(t *testing.T) {
	for _, tc := range []struct {
		raw  string
		want bool
		neg  bool
	}{
		{"-0px", true, true},
		{"-0e+100px", true, true},
		{"+0px", true, false},
		{"-1e-320px", true, true},
		{"-0e-320px", true, true},
		{"-1e-400px", false, false},
		{"--0px", false, false},
		{"-+0px", false, false},
	} {
		t.Run(tc.raw, func(t *testing.T) {
			got, ok := cssViewportRangeLength(tc.raw)
			if ok != tc.want {
				t.Fatalf("cssViewportRangeLength(%q) = (%v, %v), want valid=%v", tc.raw, got, ok, tc.want)
			}
			if ok && math.Signbit(got) != tc.neg {
				t.Fatalf("cssViewportRangeLength(%q) = %v (signbit=%v), want negative=%v", tc.raw, got, math.Signbit(got), tc.neg)
			}
		})
	}

	for _, tc := range []struct {
		feature string
		want    bool
	}{
		{"(width > -1e-320px)", true},
		{"(width < -1e-320px)", false},
		{"(width >= -0px)", true},
		{"(width < -0px)", false},
	} {
		if got := cssViewportFeatureCanEvaluate(tc.feature, 1, 600); !got {
			t.Fatalf("cssViewportFeatureCanEvaluate(%q) = false, want true", tc.feature)
		}
		if got := cssViewportFeatureMatches(tc.feature, 1, 600); got != tc.want {
			t.Errorf("cssViewportFeatureMatches(%q, 1, 600) = %v, want %v", tc.feature, got, tc.want)
		}
		if got := stylesheetMediaAppliesForViewport("screen and "+tc.feature, 1, 600); got != tc.want {
			t.Errorf("stylesheetMediaAppliesForViewport(%q) = %v, want %v", tc.feature, got, tc.want)
		}
	}
}

func TestCSSViewportRangeEqualityToleranceAtLargeRatios(t *testing.T) {
	for _, tc := range []struct {
		name    string
		feature string
		width   int
		height  int
		want    bool
	}{
		{name: "large exact ratio equality", feature: "(aspect-ratio = 2000000000/1)", width: 2000000000, height: 1, want: true},
		{name: "large materially different ratio is not equal", feature: "(aspect-ratio = 1999999999.9/1)", width: 2000000000, height: 1, want: false},
		{name: "large ratio inclusive lower bound", feature: "(aspect-ratio >= 1999999999.9/1)", width: 2000000000, height: 1, want: true},
		{name: "large ratio strict lower bound", feature: "(aspect-ratio > 2000000000/1)", width: 2000000000, height: 1, want: false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := cssViewportFeatureCanEvaluate(tc.feature, tc.width, tc.height); !got {
				t.Fatalf("cssViewportFeatureCanEvaluate(%q) = false, want true", tc.feature)
			}
			if got := cssViewportFeatureMatches(tc.feature, tc.width, tc.height); got != tc.want {
				t.Fatalf("cssViewportFeatureMatches(%q, %d, %d) = %v, want %v", tc.feature, tc.width, tc.height, got, tc.want)
			}
			query := "screen and " + tc.feature
			if got := stylesheetMediaAppliesForViewport(query, tc.width, tc.height); got != tc.want {
				t.Fatalf("stylesheetMediaAppliesForViewport(%q, %d, %d) = %v, want %v", query, tc.width, tc.height, got, tc.want)
			}
		})
	}
}

func TestCSSViewportRangeEqualityRejectsNearDistinctRatios(t *testing.T) {
	for _, tc := range []struct {
		name    string
		feature string
		want    bool
	}{
		{name: "exact repeating ratio remains equal", feature: "(aspect-ratio = 4/3)", want: true},
		{name: "nearby decimal ratio is not equal", feature: "(aspect-ratio = 1.33333333333334)", want: false},
		{name: "nearby value first is not equal", feature: "(1.33333333333334 = aspect-ratio)", want: false},
		{name: "nearby strict greater comparison remains true", feature: "(aspect-ratio > 1.3333333333333)", want: true},
		{name: "nearby inclusive greater boundary remains true", feature: "(aspect-ratio >= 1.3333333333333)", want: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := cssViewportFeatureCanEvaluate(tc.feature, 800, 600); !got {
				t.Fatalf("cssViewportFeatureCanEvaluate(%q) = false, want true", tc.feature)
			}
			if got := cssViewportFeatureMatches(tc.feature, 800, 600); got != tc.want {
				t.Fatalf("cssViewportFeatureMatches(%q, 800, 600) = %v, want %v", tc.feature, got, tc.want)
			}
			query := "screen and " + tc.feature
			if got := stylesheetMediaAppliesForViewport(query, 800, 600); got != tc.want {
				t.Fatalf("stylesheetMediaAppliesForViewport(%q, 800, 600) = %v, want %v", query, got, tc.want)
			}
		})
	}
}

func TestCSSViewportColonRatioDecimalApproximationCompatibility(t *testing.T) {
	for _, tc := range []struct {
		feature string
		width   int
		height  int
		want    bool
	}{
		{feature: "(aspect-ratio: 1.3333333333/1)", width: 800, height: 600, want: true},
		{feature: "(aspect-ratio: 1.3333333333)", width: 800, height: 600, want: true},
		{feature: "(aspect-ratio: 1.3333333333/1)", width: 1600, height: 1200, want: true},
		{feature: "(aspect-ratio: 1.333333/1)", width: 800, height: 600, want: false},
		{feature: "(aspect-ratio: 1/1)", width: 2000000000, height: 2000000001, want: false},
	} {
		if got := cssViewportFeatureCanEvaluate(tc.feature, tc.width, tc.height); !got {
			t.Fatalf("cssViewportFeatureCanEvaluate(%q) = false, want true", tc.feature)
		}
		if got := stylesheetMediaAppliesForViewport("screen and "+tc.feature, tc.width, tc.height); got != tc.want {
			t.Errorf("stylesheetMediaAppliesForViewport(%q, %d, %d) = %v, want %v", tc.feature, tc.width, tc.height, got, tc.want)
		}
	}
}

// TestCSSViewportNestedUnaryNotComposition covers recursively nested MQ4
// unary-not conditions, including boolean groups and fail-closed unknown features.
func TestCSSViewportNestedUnaryNotComposition(t *testing.T) {
	for _, tc := range []struct {
		name        string
		query       string
		condition   string
		width       int
		height      int
		unavailable bool
		valid       bool
		want        bool
	}{
		{name: "double negation of false feature", query: "(not (not (min-width: 900px)))", valid: true, want: false},
		{name: "double negation of true feature", query: "(not (not (min-width: 600px)))", valid: true, want: true},
		{name: "nested negation inside conjunction", query: "((not (not (min-width: 600px))) and (max-width: 900px))", valid: true, want: true},
		{name: "negation of nested disjunction", query: "(not ((min-width: 900px) or (orientation: portrait)))", valid: true, want: true},
		{name: "query modifier negates nested unary condition", query: "not (not (min-width: 900px))", condition: "(not (min-width: 900px))", valid: true, want: false},
		{name: "mixed-case nested unary operators", query: "(NoT (nOt (MIN-WIDTH: 600PX)))", valid: true, want: true},
		{name: "unknown feature remains invalid under double negation", query: "(not (not (unknown-feature: value)))", valid: false, want: false},
		{name: "unknown feature cannot be hidden in a conjunction", query: "((not (unknown-feature: value)) and (min-width: 700px))", valid: false, want: false},
		{name: "unavailable width is not inverted by nested double negation", query: "(not (not (min-width: 1px)))", width: 0, height: 600, unavailable: true, valid: true, want: false},
		{name: "unavailable orientation is not inverted by nested negation", query: "(not (orientation: portrait))", width: 800, height: 0, unavailable: true, valid: true, want: false},
		{name: "unavailable disjunct prevents outer negation", query: "(not ((min-width: 1px) or (orientation: portrait)))", width: 0, height: 600, unavailable: true, valid: true, want: false},
		{name: "unavailable width range is not inverted", query: "(not (width > 1px))", width: 0, height: 600, unavailable: true, valid: true, want: false},
		{name: "unavailable reversed width range is not inverted", query: "(not (1px < width))", width: 0, height: 600, unavailable: true, valid: true, want: false},
		{name: "unavailable chained width range is not inverted", query: "(not (1px < width < 900px))", width: 0, height: 600, unavailable: true, valid: true, want: false},
		{name: "unavailable device-width alias range is not inverted", query: "(not (device-width > 1px))", width: 0, height: 600, unavailable: true, valid: true, want: false},
		{name: "unavailable reversed device-width alias range is not inverted", query: "(not (1px < device-width))", width: 0, height: 600, unavailable: true, valid: true, want: false},
		{name: "unavailable min-device-width alias range is not inverted", query: "(not (min-device-width > 1px))", width: 0, height: 600, unavailable: true, valid: true, want: false},
		{name: "unavailable reversed min-device-width alias range is not inverted", query: "(not (1px < min-device-width))", width: 0, height: 600, unavailable: true, valid: true, want: false},
		{name: "unavailable device-height alias range is not inverted", query: "(not (device-height > 1px))", width: 800, height: 0, unavailable: true, valid: true, want: false},
		{name: "unavailable device-aspect-ratio alias range is not inverted", query: "(not (device-aspect-ratio > 1/1))", width: 0, height: 600, unavailable: true, valid: true, want: false},
		{name: "unavailable height range is not inverted", query: "(not (height >= 1px))", width: 800, height: 0, unavailable: true, valid: true, want: false},
		{name: "unavailable aspect-ratio range is not inverted", query: "(not (aspect-ratio > 1/1))", width: 0, height: 600, unavailable: true, valid: true, want: false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			condition := tc.condition
			if condition == "" {
				condition = tc.query
			}
			width, height := tc.width, tc.height
			if width == 0 && height == 0 {
				width, height = 800, 600
			}
			if got := cssViewportMediaConditionCanEvaluate(condition, width, height); got != tc.valid {
				t.Fatalf("cssViewportMediaConditionCanEvaluate(%q) = %v, want %v", condition, got, tc.valid)
			}
			if tc.valid {
				if got := cssViewportMediaConditionValuesAvailable(condition, width, height); got == tc.unavailable {
					t.Fatalf("cssViewportMediaConditionValuesAvailable(%q) = %v, want %v", condition, got, !tc.unavailable)
				}
			}
			if got := stylesheetMediaAppliesForViewport(tc.query, width, height); got != tc.want {
				t.Fatalf("stylesheetMediaAppliesForViewport(%q, %d, %d) = %v, want %v", tc.query, width, height, got, tc.want)
			}
		})
	}
}

func TestNavigateFetchesDecodesAndPaintsCSSBackgroundImage(t *testing.T) {
	var imageData bytes.Buffer
	source := image.NewRGBA(image.Rect(0, 0, 2, 1))
	source.Set(0, 0, color.RGBA{R: 255, A: 255})
	source.Set(1, 0, color.RGBA{B: 255, A: 255})
	if err := png.Encode(&imageData, source); err != nil { t.Fatal(err) }

	var imageHits atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/":
			w.Header().Set("Content-Type", "text/html")
			_, _ = io.WriteString(w, `<html><head><style>
				html,body{margin:0}
				.tile{display:block;width:2px;height:1px;background-image:url('/background.png')}
			</style></head><body><div class="tile" id="tile"></div></body></html>`)
		case "/background.png":
			imageHits.Add(1)
			w.Header().Set("Content-Type", "image/png")
			_, _ = w.Write(imageData.Bytes())
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	browser, err := New(WithViewport(4, 2))
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }
	if err := page.Navigate(context.Background(), server.URL+"/"); err != nil { t.Fatalf("Navigate: %v", err) }
	if got := imageHits.Load(); got != 1 { t.Fatalf("background image requests = %d, want 1", got) }

	var retained bool
	for _, resource := range page.resources {
		if resource.Request.Kind == ResourceKindImage && resource.Request.Initiator == "css-background-image" &&
			resource.FinalURL != nil && resource.FinalURL.Path == "/background.png" {
			retained = true
			if len(resource.Body) == 0 { t.Error("retained CSS background resource has an empty body") }
		}
	}
	if !retained { t.Fatal("CSS background image response was not retained on the committed page") }

	list, err := page.DisplayList()
	if err != nil { t.Fatalf("DisplayList: %v", err) }
	var found bool
	for _, command := range list.Items {
		if command.Kind == PaintImage { found = true; break }
	}
	if !found { t.Fatalf("display list has no CSS background image paint command: %#v", list.Items) }
	pixels, err := RasterizeDisplayList(list)
	if err != nil { t.Fatalf("RasterizeDisplayList: %v", err) }
	if got := color.RGBAModel.Convert(pixels.At(0, 0)).(color.RGBA); got.R != 255 || got.B != 0 {
		t.Fatalf("first CSS background pixel = %#v, want red", got)
	}
	if got := color.RGBAModel.Convert(pixels.At(1, 0)).(color.RGBA); got.B != 255 || got.R != 0 {
		t.Fatalf("second CSS background pixel = %#v, want blue", got)
	}
}

func TestNavigateDecodesAndPaintsLoadedBlockImage(t *testing.T) {
	var imageData bytes.Buffer
	source := image.NewRGBA(image.Rect(0,0,2,1))
	source.Set(0,0,color.RGBA{R:255,A:255})
	source.Set(1,0,color.RGBA{G:255,A:255})
	if err := png.Encode(&imageData, source); err != nil { t.Fatal(err) }
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/":
			w.Header().Set("Content-Type","text/html")
			_, _ = w.Write([]byte("<html><head><style>html,body{margin:0} img{display:block;width:2px;height:1px;margin:0}</style></head><body><img id='photo' src='/photo.png'></body></html>"))
		case "/photo.png":
			w.Header().Set("Content-Type","image/png")
			_, _ = w.Write(imageData.Bytes())
		default:
			http.NotFound(w,r)
		}
	}))
	defer server.Close()
	browser, err := New(WithViewport(4,2))
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }
	if err := page.Navigate(context.Background(), server.URL+"/"); err != nil { t.Fatal(err) }
	list, err := page.DisplayList()
	if err != nil { t.Fatal(err) }
	var found bool
	for _, command := range list.Items { if command.Kind == PaintImage { found = true } }
	if !found { t.Fatalf("navigation display list has no image paint command: %#v", list.Items) }
	pixels, err := RasterizeDisplayList(list)
	if err != nil { t.Fatal(err) }
	if got := color.RGBAModel.Convert(pixels.At(0,0)).(color.RGBA); got.R != 255 || got.G != 0 { t.Fatalf("first image pixel = %#v", got) }
	if got := color.RGBAModel.Convert(pixels.At(1,0)).(color.RGBA); got.G != 255 || got.R != 0 { t.Fatalf("second image pixel = %#v", got) }
}


// TestNavigationRepresentativePageCorpus exercises a compact set of real
// navigation fixtures through shared CSS/script/image loading and PNG output.
// It deliberately keeps the corpus in this existing integration test file.
func TestNavigationRepresentativePageCorpus(t *testing.T) {
	var imageData bytes.Buffer
	imageSource := image.NewRGBA(image.Rect(0, 0, 2, 1))
	imageSource.Set(0, 0, color.RGBA{R: 255, A: 255})
	imageSource.Set(1, 0, color.RGBA{B: 255, A: 255})
	if err := png.Encode(&imageData, imageSource); err != nil {
		t.Fatal(err)
	}

	fixtures := []struct {
		name  string
		path  string
		title string
		body  string
	}{
		{name: "article", path: "/article", title: "Article fixture", body: `<main><article id="content"><h1>Article</h1><p>Representative article content.</p></article></main>`},
		{name: "documentation", path: "/docs", title: "Documentation fixture", body: `<main><nav id="navigation">Contents</nav><section id="content"><h1>Guide</h1><p>Documentation section.</p></section></main>`},
		{name: "landing page", path: "/landing", title: "Landing fixture", body: `<main><section id="hero"><h1>Welcome</h1><button id="action">Continue</button></section></main>`},
		{name: "form", path: "/form", title: "Form fixture", body: `<main><form id="contact"><label for="email">Email</label><input id="email" type="email" value="person@example.test"><button id="submit">Send</button></form></main>`},
		{name: "image-heavy", path: "/images", title: "Image fixture", body: `<main><img id="first" src="/one.png"><img id="second" src="/two.png"></main>`},
	}

	var stylesheetHits, scriptHits, imageHits atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/shared.css":
			stylesheetHits.Add(1)
			w.Header().Set("Content-Type", "text/css")
			_, _ = io.WriteString(w, `html,body{margin:0} #panel{display:block;width:4px;height:3px;margin:0;background-color:#ff0000} main{display:block;margin:0}`)
		case "/boot.js":
			scriptHits.Add(1)
			w.Header().Set("Content-Type", "application/javascript")
			_, _ = io.WriteString(w, `document.querySelector("html").setAttribute("data-booted","yes")`)
		case "/one.png", "/two.png":
			imageHits.Add(1)
			w.Header().Set("Content-Type", "image/png")
			_, _ = w.Write(imageData.Bytes())
		default:
			for _, fixture := range fixtures {
				if r.URL.Path == fixture.path {
					w.Header().Set("Content-Type", "text/html; charset=utf-8")
					_, _ = fmt.Fprintf(w, `<!doctype html><html><head><title>%s</title><link rel="stylesheet" href="/shared.css"><script src="/boot.js"></script></head><body><div id="panel"></div>%s</body></html>`, fixture.title, fixture.body)
					return
				}
			}
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	browser, err := New(WithViewport(16, 12), WithOutputFormat(FormatPNG))
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }

	for _, fixture := range fixtures {
		t.Run(fixture.name, func(t *testing.T) {
			if err := page.Navigate(context.Background(), server.URL+fixture.path); err != nil {
				t.Fatalf("Navigate: %v", err)
			}
			if got, err := page.Title(); err != nil || got != fixture.title {
				t.Fatalf("Title() = %q, err = %v; want %q", got, err, fixture.title)
			}
			if got, ok := page.Document().QuerySelector("html").GetAttribute("data-booted"); !ok || got != "yes" {
				t.Fatalf("external script marker = %q (present=%v), want yes", got, ok)
			}
			if page.Document().QuerySelector("#panel") == nil {
				t.Fatal("shared fixture panel is missing from committed DOM")
			}
			shot, err := page.Screenshot()
			if err != nil { t.Fatalf("Screenshot: %v", err) }
			decoded, err := png.Decode(bytes.NewReader(shot))
			if err != nil { t.Fatalf("decode PNG screenshot: %v", err) }
			if got := decoded.Bounds().Size(); got != image.Pt(16, 12) {
				t.Fatalf("screenshot dimensions = %v, want 16x12", got)
			}
			if got := color.RGBAModel.Convert(decoded.At(0, 0)).(color.RGBA); got.R != 255 || got.G != 0 || got.B != 0 {
				t.Fatalf("shared CSS panel pixel = %#v, want opaque red", got)
			}
		})
	}
	if got := stylesheetHits.Load(); got != int32(len(fixtures)) {
		t.Fatalf("stylesheet requests = %d, want %d", got, len(fixtures))
	}
	if got := scriptHits.Load(); got != int32(len(fixtures)) {
		t.Fatalf("external script requests = %d, want %d", got, len(fixtures))
	}
	if got := imageHits.Load(); got != 2 {
		t.Fatalf("image resource requests = %d, want 2", got)
	}
}

// TestNavigateStylesheetFailurePreservesCommittedDocument verifies that a
// failed external stylesheet load aborts only the candidate navigation and
// leaves the previously committed page snapshot intact.
func TestNavigateStylesheetFailurePreservesCommittedDocument(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/initial":
			w.WriteHeader(http.StatusOK)
			_, _ = io.WriteString(w, "<html><body><p id='committed'>stable page</p></body></html>")
		case "/candidate":
			w.WriteHeader(http.StatusOK)
			_, _ = io.WriteString(w, "<html><head><link rel='stylesheet' href='/missing.css'></head><body><p id='candidate'>candidate page</p></body></html>")
		case "/missing.css":
			http.Error(w, "stylesheet unavailable", http.StatusServiceUnavailable)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	browser, err := New()
	if err != nil { t.Fatalf("New: %v", err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatalf("NewPage: %v", err) }

	if err := page.Navigate(context.Background(), server.URL+"/initial"); err != nil {
		t.Fatalf("initial Navigate: %v", err)
	}
	committed := page.Document()
	if committed == nil { t.Fatal("initial navigation did not commit a Document") }
	if got := page.StatusCode(); got != http.StatusOK {
		t.Fatalf("initial StatusCode = %d, want %d", got, http.StatusOK)
	}

	err = page.Navigate(context.Background(), server.URL+"/candidate")
	if err == nil { t.Fatal("candidate navigation succeeded despite stylesheet HTTP 503") }
	if !strings.Contains(err.Error(), "unexpected HTTP status 503") {
		t.Fatalf("candidate navigation error = %v, want stylesheet HTTP 503 diagnostic", err)
	}
	if got := page.Document(); got != committed {
		t.Fatal("failed stylesheet navigation replaced the previously committed Document")
	}
	if got := page.StatusCode(); got != http.StatusOK {
		t.Fatalf("StatusCode after failed candidate = %d, want previously committed %d", got, http.StatusOK)
	}
	if element := page.Document().QuerySelector("#committed"); element == nil {
		t.Fatal("previously committed DOM is unavailable after stylesheet failure")
	}
	if element := page.Document().QuerySelector("#candidate"); element != nil {
		t.Fatal("uncommitted candidate DOM leaked into the committed Document")
	}
}



// TestNavigateCSSImportFailurePreservesCommittedDocument verifies that a
// nested @import HTTP failure rolls back the candidate navigation just like
// a top-level stylesheet failure.
func TestNavigateCSSImportFailurePreservesCommittedDocument(t *testing.T) {
	var importedHits atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/initial":
			w.Header().Set("Content-Type", "text/html")
			_, _ = io.WriteString(w, "<html><body><p id='committed'>stable page</p></body></html>")
		case "/candidate":
			w.Header().Set("Content-Type", "text/html")
			_, _ = io.WriteString(w, "<html><head><link rel='stylesheet' href='/main.css'></head><body><p id='candidate'>candidate page</p></body></html>")
		case "/main.css":
			w.Header().Set("Content-Type", "text/css")
			_, _ = io.WriteString(w, `@import "/nested/missing.css"; .candidate { color: red; }`)
		case "/nested/missing.css":
			importedHits.Add(1)
			http.Error(w, "import unavailable", http.StatusServiceUnavailable)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	browser, err := New()
	if err != nil { t.Fatalf("New: %v", err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatalf("NewPage: %v", err) }

	if err := page.Navigate(context.Background(), server.URL+"/initial"); err != nil {
		t.Fatalf("initial Navigate: %v", err)
	}
	committed := page.Document()
	if committed == nil { t.Fatal("initial navigation did not commit a Document") }

	err = page.Navigate(context.Background(), server.URL+"/candidate")
	if err == nil { t.Fatal("candidate navigation succeeded despite nested CSS import HTTP 503") }
	if !strings.Contains(err.Error(), "unexpected HTTP status 503") {
		t.Fatalf("candidate navigation error = %v, want nested import HTTP 503 diagnostic", err)
	}
	if got := importedHits.Load(); got != 1 {
		t.Fatalf("nested import requests = %d, want exactly 1", got)
	}
	if got := page.Document(); got != committed {
		t.Fatal("failed nested CSS import replaced the previously committed Document")
	}
	if got := page.StatusCode(); got != http.StatusOK {
		t.Fatalf("StatusCode after failed import = %d, want previously committed %d", got, http.StatusOK)
	}
	if page.Document().QuerySelector("#committed") == nil {
		t.Fatal("previously committed DOM is unavailable after nested import failure")
	}
	if page.Document().QuerySelector("#candidate") != nil {
		t.Fatal("uncommitted candidate DOM leaked after nested import failure")
	}
}


func TestResourceResponseOpenBodyProvidesIndependentConcurrentReaders(t *testing.T) {
	const payload = "resource snapshot with an independent reader position"
	resource := &ResourceResponse{Body: []byte(payload)}
	const readers = 16
	start := make(chan struct{})
	errs := make(chan error, readers)
	var wg sync.WaitGroup
	for i := 0; i < readers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			body := resource.OpenBody()
			if body == nil {
				errs <- errors.New("OpenBody returned nil for a non-nil resource")
				return
			}
			defer body.Close()
			got, err := io.ReadAll(body)
			if err != nil {
				errs <- fmt.Errorf("read resource snapshot: %w", err)
				return
			}
			if string(got) != payload {
				errs <- fmt.Errorf("reader returned %q, want %q", got, payload)
			}
		}()
	}
	close(start)
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Error(err)
	}
	if got := resource.OpenBody(); got == nil {
		t.Fatal("OpenBody returned nil on a non-nil resource")
	} else {
		_ = got.Close()
	}
	var nilResource *ResourceResponse
	if got := nilResource.OpenBody(); got != nil {
		t.Errorf("nil ResourceResponse.OpenBody() = %v, want nil", got)
	}
}


func TestResourceResponseOpenBodyCloseIsIndependent(t *testing.T) {
	const payload = "resource snapshot lifecycle"
	resource := &ResourceResponse{
		Body: []byte(payload),
		Response: &http.Response{Body: io.NopCloser(bytes.NewReader([]byte("legacy response body")))},
	}
	first := resource.OpenBody()
	second := resource.OpenBody()
	if first == nil || second == nil {
		t.Fatal("OpenBody returned nil for a non-nil resource")
	}
	if _, err := first.Read(make([]byte, 4)); err != nil {
		t.Fatalf("read first reader prefix: %v", err)
	}
	if err := first.Close(); err != nil {
		t.Fatalf("close first reader: %v", err)
	}
	got, err := io.ReadAll(second)
	if err != nil {
		t.Fatalf("read second reader after first was closed: %v", err)
	}
	if string(got) != payload {
		t.Errorf("second reader = %q, want %q", got, payload)
	}
	if string(resource.Body) != payload {
		t.Errorf("canonical snapshot changed after reader close: %q", resource.Body)
	}
	legacy, err := io.ReadAll(resource.Response.Body)
	if err != nil {
		t.Fatalf("read legacy Response.Body: %v", err)
	}
	if string(legacy) != "legacy response body" {
		t.Errorf("legacy Response.Body = %q, want independent original body", legacy)
	}
}

func TestResourceResponseOpenBodyHandlesEmptySnapshot(t *testing.T) {
	resource := &ResourceResponse{}
	body := resource.OpenBody()
	if body == nil {
		t.Fatal("OpenBody returned nil for an empty non-nil resource")
	}
	defer body.Close()
	buffer := make([]byte, 1)
	if n, err := body.Read(buffer); n != 0 || err != io.EOF {
		t.Errorf("empty snapshot Read() = (%d, %v), want (0, EOF)", n, err)
	}
}


func TestCloneResourceResponseDetachesTLSMetadata(t *testing.T) {
	certificate := &x509.Certificate{
		Raw: []byte("synthetic-certificate"),
		SerialNumber: big.NewInt(42),
		DNSNames: []string{"original.example"},
	}
	response := &ResourceResponse{
		Body: []byte("body"),
		Response: &http.Response{
			Body: io.NopCloser(strings.NewReader("body")),
			TLS: &tls.ConnectionState{
				PeerCertificates: []*x509.Certificate{certificate},
				VerifiedChains: [][]*x509.Certificate{{certificate}},
				SignedCertificateTimestamps: [][]byte{{1, 2, 3}},
				OCSPResponse: []byte{4, 5, 6},
				TLSUnique: []byte{7, 8, 9},
			},
		},
	}
	cloned := cloneResourceResponse(response)
	if cloned == nil || cloned.Response == nil || cloned.Response.TLS == nil {
		t.Fatal("cloneResourceResponse did not retain TLS metadata")
	}
	state := cloned.Response.TLS
	if state == response.Response.TLS || state.PeerCertificates[0] == certificate ||
		state.VerifiedChains[0][0] == certificate {
		t.Fatal("TLS state or certificate pointers are shared with the source")
	}
	certificate.Raw[0] = 'X'
	certificate.SerialNumber.SetInt64(99)
	certificate.DNSNames[0] = "mutated.example"
	response.Response.TLS.SignedCertificateTimestamps[0][0] = 10
	response.Response.TLS.OCSPResponse[0] = 11
	response.Response.TLS.TLSUnique[0] = 12
	if string(state.PeerCertificates[0].Raw) != "synthetic-certificate" ||
		state.PeerCertificates[0].SerialNumber.Int64() != 42 ||
		state.PeerCertificates[0].DNSNames[0] != "original.example" {
		t.Fatal("source certificate mutation changed cloned TLS certificate metadata")
	}
	if !bytes.Equal(state.SignedCertificateTimestamps[0], []byte{1, 2, 3}) ||
		!bytes.Equal(state.OCSPResponse, []byte{4, 5, 6}) ||
		!bytes.Equal(state.TLSUnique, []byte{7, 8, 9}) {
		t.Fatal("source TLS byte mutation changed cloned TLS connection metadata")
	}
	if state.VerifiedChains[0][0] == state.PeerCertificates[0] {
		t.Fatal("verified-chain certificate unexpectedly aliases the peer certificate snapshot")
	}
}


func TestCloneResourceResponsePreservesTLSNilAndEmptyCollections(t *testing.T) {
	source := &ResourceResponse{Response: &http.Response{
		Body: io.NopCloser(strings.NewReader("body")),
		TLS: &tls.ConnectionState{
			PeerCertificates: []*x509.Certificate{},
			VerifiedChains: [][]*x509.Certificate{
				nil,
				{},
				{nil},
			},
			SignedCertificateTimestamps: [][]byte{
				nil,
				{},
				{1, 2, 3},
			},
			OCSPResponse: []byte{},
			TLSUnique: []byte{},
		},
	}}
	cloned := cloneResourceResponse(source)
	if cloned == nil || cloned.Response == nil || cloned.Response.TLS == nil {
		t.Fatal("TLS connection state was not cloned")
	}
	got := cloned.Response.TLS
	if got.PeerCertificates == nil || len(got.PeerCertificates) != 0 {
		t.Fatalf("empty PeerCertificates changed: %#v", got.PeerCertificates)
	}
	if got.VerifiedChains == nil || len(got.VerifiedChains) != 3 ||
		got.VerifiedChains[0] != nil ||
		got.VerifiedChains[1] == nil || len(got.VerifiedChains[1]) != 0 ||
		got.VerifiedChains[2] == nil || len(got.VerifiedChains[2]) != 1 ||
		got.VerifiedChains[2][0] != nil {
		t.Fatalf("VerifiedChains nil/empty shape changed: %#v", got.VerifiedChains)
	}
	if got.SignedCertificateTimestamps == nil ||
		len(got.SignedCertificateTimestamps) != 3 ||
		got.SignedCertificateTimestamps[0] != nil ||
		got.SignedCertificateTimestamps[1] == nil ||
		len(got.SignedCertificateTimestamps[1]) != 0 ||
		!bytes.Equal(got.SignedCertificateTimestamps[2], []byte{1, 2, 3}) {
		t.Fatalf("SignedCertificateTimestamps nil/empty shape changed: %#v", got.SignedCertificateTimestamps)
	}
	if got.OCSPResponse == nil || len(got.OCSPResponse) != 0 {
		t.Fatalf("empty OCSPResponse changed: %#v", got.OCSPResponse)
	}
	if got.TLSUnique == nil || len(got.TLSUnique) != 0 {
		t.Fatalf("empty TLSUnique changed: %#v", got.TLSUnique)
	}

	source.Response.TLS.PeerCertificates = nil
	source.Response.TLS.VerifiedChains = nil
	source.Response.TLS.SignedCertificateTimestamps = nil
	source.Response.TLS.OCSPResponse = nil
	source.Response.TLS.TLSUnique = nil
	if got.PeerCertificates == nil || got.VerifiedChains == nil ||
		got.SignedCertificateTimestamps == nil ||
		got.OCSPResponse == nil || got.TLSUnique == nil {
		t.Fatal("cloned TLS empty collections changed after source fields were replaced")
	}
	if empty := cloneResourceResponse(&ResourceResponse{Response: &http.Response{
		TLS: &tls.ConnectionState{},
	}}).Response.TLS; empty.PeerCertificates != nil ||
		empty.VerifiedChains != nil || empty.SignedCertificateTimestamps != nil ||
		empty.OCSPResponse != nil || empty.TLSUnique != nil {
		t.Fatalf("nil TLS collections changed during clone: %#v", empty)
	}
	if nilTLS := cloneResourceResponse(&ResourceResponse{Response: &http.Response{}}); nilTLS.Response.TLS != nil {
		t.Fatalf("nil TLS state changed during clone: %#v", nilTLS.Response.TLS)
	}
}


func TestCloneResourceResponsePreservesTLSCertificateEntryShape(t *testing.T) {
	certificate := &x509.Certificate{
		Raw:          []byte("tls-certificate"),
		SerialNumber: big.NewInt(314),
		DNSNames:     []string{"peer.snapshot.example"},
	}
	source := &ResourceResponse{Response: &http.Response{
		TLS: &tls.ConnectionState{
			PeerCertificates: []*x509.Certificate{nil, certificate, certificate},
			VerifiedChains: [][]*x509.Certificate{
				nil,
				{},
				{nil, certificate, certificate},
			},
		},
	}}
	cloned := cloneResourceResponse(source)
	if cloned == nil || cloned.Response == nil || cloned.Response.TLS == nil {
		t.Fatal("TLS state was not retained")
	}
	state := cloned.Response.TLS
	if len(state.PeerCertificates) != 3 ||
		state.PeerCertificates[0] != nil ||
		state.PeerCertificates[1] == nil ||
		state.PeerCertificates[1] == certificate ||
		state.PeerCertificates[2] == nil ||
		state.PeerCertificates[2] == certificate ||
		state.PeerCertificates[1] == state.PeerCertificates[2] {
		t.Fatalf("peer certificate entry shape or per-entry isolation changed: %#v", state.PeerCertificates)
	}
	if len(state.VerifiedChains) != 3 ||
		state.VerifiedChains[0] != nil ||
		state.VerifiedChains[1] == nil || len(state.VerifiedChains[1]) != 0 ||
		len(state.VerifiedChains[2]) != 3 ||
		state.VerifiedChains[2][0] != nil ||
		state.VerifiedChains[2][1] == nil ||
		state.VerifiedChains[2][1] == certificate ||
		state.VerifiedChains[2][2] == nil ||
		state.VerifiedChains[2][2] == certificate ||
		state.VerifiedChains[2][1] == state.VerifiedChains[2][2] {
		t.Fatalf("verified-chain entry shape or per-entry isolation changed: %#v", state.VerifiedChains)
	}
	certificate.Raw[0] = 'X'
	certificate.SerialNumber.SetInt64(999)
	certificate.DNSNames[0] = "mutated.example"
	for _, snapshot := range []*x509.Certificate{
		state.PeerCertificates[1],
		state.PeerCertificates[2],
		state.VerifiedChains[2][1],
		state.VerifiedChains[2][2],
	} {
		if string(snapshot.Raw) != "tls-certificate" ||
			snapshot.SerialNumber.Int64() != 314 ||
			snapshot.DNSNames[0] != "peer.snapshot.example" {
			t.Fatal("TLS certificate snapshot changed after source certificate mutation")
		}
	}
}


func TestCloneResourceResponseDetachesSyntheticCertificateCollections(t *testing.T) {
	uri, err := url.Parse("https://original.example/certificate")
	if err != nil {
		t.Fatal(err)
	}
	certificate := &x509.Certificate{
		Subject: pkix.Name{Organization: []string{"Original Org"}},
		IPAddresses: []net.IP{net.ParseIP("192.0.2.1")},
		URIs: []*url.URL{uri},
		PermittedDNSDomains: []string{"original.example"},
		OCSPServer: []string{"https://ocsp.original.example"},
		CRLDistributionPoints: []string{"https://crl.original.example/list"},
	}
	response := &ResourceResponse{Response: &http.Response{
		Body: io.NopCloser(strings.NewReader("body")),
		TLS: &tls.ConnectionState{
			Version: tls.VersionTLS13,
			HandshakeComplete: true,
			DidResume: true,
			CipherSuite: tls.TLS_AES_128_GCM_SHA256,
			NegotiatedProtocol: "h2",
			NegotiatedProtocolIsMutual: true,
			ServerName: "original.example",
			PeerCertificates: []*x509.Certificate{certificate},
		},
	}}
	cloned := cloneResourceResponse(response)
	if cloned == nil || cloned.Response == nil || cloned.Response.TLS == nil {
		t.Fatal("cloneResourceResponse did not retain synthetic TLS metadata")
	}
	state := cloned.Response.TLS
	if state.Version != tls.VersionTLS13 || !state.HandshakeComplete || !state.DidResume ||
		state.CipherSuite != tls.TLS_AES_128_GCM_SHA256 || state.NegotiatedProtocol != "h2" ||
		!state.NegotiatedProtocolIsMutual || state.ServerName != "original.example" {
		t.Fatalf("TLS scalar metadata was not preserved: %+v", state)
	}
	got := state.PeerCertificates[0]
	if got == certificate {
		t.Fatal("peer certificate pointer is shared with the source")
	}

	certificate.Subject.Organization[0] = "Mutated Org"
	certificate.IPAddresses[0][0] = 203
	certificate.URIs[0].Host = "mutated.example"
	certificate.PermittedDNSDomains[0] = "mutated.example"
	certificate.OCSPServer[0] = "https://ocsp.mutated.example"
	certificate.CRLDistributionPoints[0] = "https://crl.mutated.example/list"

	if got.Subject.Organization[0] != "Original Org" ||
		got.IPAddresses[0].String() != "192.0.2.1" ||
		got.URIs[0].Host != "original.example" ||
		got.PermittedDNSDomains[0] != "original.example" ||
		got.OCSPServer[0] != "https://ocsp.original.example" ||
		got.CRLDistributionPoints[0] != "https://crl.original.example/list" {
		t.Fatalf("synthetic certificate snapshot changed after source mutation: %+v", got)
	}
}


func TestCloneResourceResponseDetachesSyntheticCertificateNestedFields(t *testing.T) {
	certificate := &x509.Certificate{
		Raw: []byte{1, 2, 3},
		RawTBSCertificate: []byte{4, 5, 6},
		RawSubjectPublicKeyInfo: []byte{7, 8, 9},
		RawSubject: []byte{10, 11},
		RawIssuer: []byte{12, 13},
		Signature: []byte{14, 15},
		SubjectKeyId: []byte{16, 17},
		AuthorityKeyId: []byte{18, 19},
		Extensions: []pkix.Extension{{Id: asn1.ObjectIdentifier{2, 5, 4, 3}, Value: []byte{20, 21}}},
		ExtraExtensions: []pkix.Extension{{Id: asn1.ObjectIdentifier{2, 5, 4, 4}, Value: []byte{22, 23}}},
		Subject: pkix.Name{
			Names: []pkix.AttributeTypeAndValue{{
				Type: asn1.ObjectIdentifier{2, 5, 4, 10},
				Value: []byte{24, 25},
			}},
			ExtraNames: []pkix.AttributeTypeAndValue{{
				Type: asn1.ObjectIdentifier{2, 5, 4, 11},
				Value: asn1.ObjectIdentifier{1, 2, 3, 4},
			}},
		},
		UnknownExtKeyUsage: []asn1.ObjectIdentifier{{1, 2, 3, 5}},
		UnhandledCriticalExtensions: []asn1.ObjectIdentifier{{1, 2, 3, 6}},
		PolicyIdentifiers: []asn1.ObjectIdentifier{{1, 2, 3, 7}},
		PermittedIPRanges: []*net.IPNet{
			{IP: net.ParseIP("192.0.2.0"), Mask: net.CIDRMask(24, 32)},
			nil,
		},
		ExcludedIPRanges: []*net.IPNet{
			{IP: net.ParseIP("198.51.100.0"), Mask: net.CIDRMask(25, 32)},
		},
	}
	response := &ResourceResponse{Response: &http.Response{
		Body: io.NopCloser(strings.NewReader("body")),
		TLS: &tls.ConnectionState{PeerCertificates: []*x509.Certificate{certificate, nil}},
	}}
	cloned := cloneResourceResponse(response)
	if cloned == nil || cloned.Response == nil || cloned.Response.TLS == nil {
		t.Fatal("cloneResourceResponse did not retain synthetic TLS metadata")
	}
	if len(cloned.Response.TLS.PeerCertificates) != 2 || cloned.Response.TLS.PeerCertificates[1] != nil {
		t.Fatalf("nil peer certificate entry was not preserved: %#v", cloned.Response.TLS.PeerCertificates)
	}
	got := cloned.Response.TLS.PeerCertificates[0]
	if got == certificate {
		t.Fatal("peer certificate pointer is shared with the source")
	}

	certificate.Raw[0]++
	certificate.RawTBSCertificate[0]++
	certificate.RawSubjectPublicKeyInfo[0]++
	certificate.RawSubject[0]++
	certificate.RawIssuer[0]++
	certificate.Signature[0]++
	certificate.SubjectKeyId[0]++
	certificate.AuthorityKeyId[0]++
	certificate.Extensions[0].Id[0]++
	certificate.Extensions[0].Value[0]++
	certificate.ExtraExtensions[0].Id[0]++
	certificate.ExtraExtensions[0].Value[0]++
	certificate.Subject.Names[0].Type[0]++
	certificate.Subject.Names[0].Value.([]byte)[0]++
	certificate.Subject.ExtraNames[0].Type[0]++
	certificate.Subject.ExtraNames[0].Value.(asn1.ObjectIdentifier)[0]++
	certificate.UnknownExtKeyUsage[0][0]++
	certificate.UnhandledCriticalExtensions[0][0]++
	certificate.PolicyIdentifiers[0][0]++
	certificate.PermittedIPRanges[0].IP[0]++
	certificate.PermittedIPRanges[0].Mask[0]++
	certificate.ExcludedIPRanges[0].IP[0]++
	certificate.ExcludedIPRanges[0].Mask[0]++

	if !bytes.Equal(got.Raw, []byte{1, 2, 3}) ||
		!bytes.Equal(got.RawTBSCertificate, []byte{4, 5, 6}) ||
		!bytes.Equal(got.RawSubjectPublicKeyInfo, []byte{7, 8, 9}) ||
		!bytes.Equal(got.RawSubject, []byte{10, 11}) ||
		!bytes.Equal(got.RawIssuer, []byte{12, 13}) ||
		!bytes.Equal(got.Signature, []byte{14, 15}) ||
		!bytes.Equal(got.SubjectKeyId, []byte{16, 17}) ||
		!bytes.Equal(got.AuthorityKeyId, []byte{18, 19}) {
		t.Fatal("raw certificate byte slices changed after source mutation")
	}
	if !reflect.DeepEqual(got.Extensions[0].Id, asn1.ObjectIdentifier{2, 5, 4, 3}) ||
		!bytes.Equal(got.Extensions[0].Value, []byte{20, 21}) ||
		!reflect.DeepEqual(got.ExtraExtensions[0].Id, asn1.ObjectIdentifier{2, 5, 4, 4}) ||
		!bytes.Equal(got.ExtraExtensions[0].Value, []byte{22, 23}) {
		t.Fatal("certificate extension metadata changed after source mutation")
	}
	if !reflect.DeepEqual(got.Subject.Names[0].Type, asn1.ObjectIdentifier{2, 5, 4, 10}) ||
		!bytes.Equal(got.Subject.Names[0].Value.([]byte), []byte{24, 25}) ||
		!reflect.DeepEqual(got.Subject.ExtraNames[0].Type, asn1.ObjectIdentifier{2, 5, 4, 11}) ||
		!reflect.DeepEqual(got.Subject.ExtraNames[0].Value, asn1.ObjectIdentifier{1, 2, 3, 4}) {
		t.Fatal("distinguished-name attribute metadata changed after source mutation")
	}
	if !reflect.DeepEqual(got.UnknownExtKeyUsage, []asn1.ObjectIdentifier{{1, 2, 3, 5}}) ||
		!reflect.DeepEqual(got.UnhandledCriticalExtensions, []asn1.ObjectIdentifier{{1, 2, 3, 6}}) ||
		!reflect.DeepEqual(got.PolicyIdentifiers, []asn1.ObjectIdentifier{{1, 2, 3, 7}}) {
		t.Fatal("certificate OID collections changed after source mutation")
	}
	if got.PermittedIPRanges[0].IP.String() != "192.0.2.0" ||
		!bytes.Equal(got.PermittedIPRanges[0].Mask, net.CIDRMask(24, 32)) ||
		got.PermittedIPRanges[1] != nil ||
		got.ExcludedIPRanges[0].IP.String() != "198.51.100.0" ||
		!bytes.Equal(got.ExcludedIPRanges[0].Mask, net.CIDRMask(25, 32)) {
		t.Fatal("certificate IP range metadata changed after source mutation")
	}
}


func TestCloneResourceResponseDetachesSyntheticCertificatePublicKey(t *testing.T) {
	key := &rsa.PublicKey{N: big.NewInt(65537), E: 3}
	response := &ResourceResponse{Response: &http.Response{
		Body: io.NopCloser(strings.NewReader("body")),
		TLS: &tls.ConnectionState{PeerCertificates: []*x509.Certificate{{PublicKey: key}}},
	}}
	cloned := cloneResourceResponse(response)
	if cloned == nil || cloned.Response == nil || cloned.Response.TLS == nil ||
		len(cloned.Response.TLS.PeerCertificates) != 1 {
		t.Fatal("cloneResourceResponse did not retain synthetic certificate public key")
	}
	got, ok := cloned.Response.TLS.PeerCertificates[0].PublicKey.(*rsa.PublicKey)
	if !ok || got == key || got.N == key.N {
		t.Fatalf("public key was not independently cloned: %#v", cloned.Response.TLS.PeerCertificates[0].PublicKey)
	}
	key.N.SetInt64(99991)
	if got.N.Int64() != 65537 {
		t.Fatalf("cloned RSA modulus changed after source mutation: %v", got.N)
	}
}


type mutableSyntheticPublicKey struct {
	value []byte
}

func TestCloneResourceResponseDropsUnsupportedSyntheticPublicKey(t *testing.T) {
	key := &mutableSyntheticPublicKey{value: []byte{1, 2, 3}}
	response := &ResourceResponse{Response: &http.Response{
		Body: io.NopCloser(strings.NewReader("body")),
		TLS: &tls.ConnectionState{PeerCertificates: []*x509.Certificate{
			{PublicKey: key},
			{},
		}},
	}}
	cloned := cloneResourceResponse(response)
	if cloned == nil || cloned.Response == nil || cloned.Response.TLS == nil ||
		len(cloned.Response.TLS.PeerCertificates) != 2 {
		t.Fatal("cloneResourceResponse did not retain synthetic peer certificates")
	}
	if got := cloned.Response.TLS.PeerCertificates[0].PublicKey; got != nil {
		t.Fatalf("unsupported mutable public key must not be aliased into snapshot: %#v", got)
	}
	if got := cloned.Response.TLS.PeerCertificates[1].PublicKey; got != nil {
		t.Fatalf("nil public key changed during cloning: %#v", got)
	}
	key.value[0] = 9
	if cloned.Response.TLS.PeerCertificates[0].PublicKey != nil {
		t.Fatal("snapshot unexpectedly retained unsupported public key")
	}
}


type mutableNameAttributeValue struct {
	bytes []byte
}

func TestCloneResourceResponseDetachesSyntheticNameAttributeValues(t *testing.T) {
	integer := big.NewInt(123456)
	custom := &mutableNameAttributeValue{bytes: []byte{1, 2, 3}}
	certificate := &x509.Certificate{
		Subject: pkix.Name{
			Names: []pkix.AttributeTypeAndValue{
				{Type: asn1.ObjectIdentifier{2, 5, 4, 3}, Value: integer},
				{Type: asn1.ObjectIdentifier{2, 5, 4, 4}, Value: asn1.BitString{Bytes: []byte{4, 5}, BitLength: 9}},
				{Type: asn1.ObjectIdentifier{2, 5, 4, 5}, Value: custom},
			},
		},
	}
	response := &ResourceResponse{Response: &http.Response{
		Body: io.NopCloser(strings.NewReader("body")),
		TLS: &tls.ConnectionState{PeerCertificates: []*x509.Certificate{certificate}},
	}}
	cloned := cloneResourceResponse(response)
	if cloned == nil || cloned.Response == nil || cloned.Response.TLS == nil ||
		len(cloned.Response.TLS.PeerCertificates) != 1 {
		t.Fatal("cloneResourceResponse did not retain synthetic certificate")
	}
	attributes := cloned.Response.TLS.PeerCertificates[0].Subject.Names
	if got, ok := attributes[0].Value.(*big.Int); !ok || got == integer || got.Int64() != 123456 {
		t.Fatalf("big.Int attribute was not independently cloned: %#v", attributes[0].Value)
	}
	bitString, ok := attributes[1].Value.(asn1.BitString)
	if !ok || !bytes.Equal(bitString.Bytes, []byte{4, 5}) || bitString.BitLength != 9 {
		t.Fatalf("ASN.1 bit string attribute was not preserved: %#v", attributes[1].Value)
	}
	if attributes[2].Value != nil {
		t.Fatalf("unsupported mutable attribute value must not be aliased: %#v", attributes[2].Value)
	}
	integer.SetInt64(999)
	custom.bytes[0] = 9
	if got := attributes[0].Value.(*big.Int).Int64(); got != 123456 {
		t.Fatalf("cloned integer attribute changed after source mutation: %d", got)
	}
	if got := attributes[1].Value.(asn1.BitString).Bytes; !bytes.Equal(got, []byte{4, 5}) {
		t.Fatalf("cloned bit string changed after source mutation: %v", got)
	}
}

func TestCloneResourceResponseDetachesSyntheticNameRawASN1Values(t *testing.T) {
	value := asn1.RawValue{
		Class: 2, Tag: 3, IsCompound: true,
		Bytes: []byte{1, 2, 3},
		FullBytes: []byte{4, 5, 6},
	}
	pointerValue := &asn1.RawValue{
		Class: 1, Tag: 7,
		Bytes: []byte{7, 8},
		FullBytes: []byte{9, 10},
	}
	certificate := &x509.Certificate{
		Subject: pkix.Name{Names: []pkix.AttributeTypeAndValue{
			{Type: asn1.ObjectIdentifier{2, 5, 4, 3}, Value: value},
			{Type: asn1.ObjectIdentifier{2, 5, 4, 4}, Value: pointerValue},
			{Type: asn1.ObjectIdentifier{2, 5, 4, 5}, Value: (*asn1.RawValue)(nil)},
		}},
	}
	response := &ResourceResponse{Response: &http.Response{
		Body: io.NopCloser(strings.NewReader("body")),
		TLS: &tls.ConnectionState{PeerCertificates: []*x509.Certificate{certificate}},
	}}
	cloned := cloneResourceResponse(response)
	if cloned == nil || cloned.Response == nil || cloned.Response.TLS == nil ||
		len(cloned.Response.TLS.PeerCertificates) != 1 {
		t.Fatal("cloneResourceResponse did not retain synthetic certificate")
	}
	attributes := cloned.Response.TLS.PeerCertificates[0].Subject.Names
	valueClone, ok := attributes[0].Value.(asn1.RawValue)
	if !ok || !bytes.Equal(valueClone.Bytes, []byte{1, 2, 3}) ||
		!bytes.Equal(valueClone.FullBytes, []byte{4, 5, 6}) {
		t.Fatalf("RawValue attribute was not preserved: %#v", attributes[0].Value)
	}
	pointerClone, ok := attributes[1].Value.(*asn1.RawValue)
	if !ok || pointerClone == pointerValue ||
		!bytes.Equal(pointerClone.Bytes, []byte{7, 8}) ||
		!bytes.Equal(pointerClone.FullBytes, []byte{9, 10}) {
		t.Fatalf("RawValue pointer attribute was not detached: %#v", attributes[1].Value)
	}
	if attributes[2].Value != (*asn1.RawValue)(nil) {
		t.Fatalf("nil RawValue pointer changed during cloning: %#v", attributes[2].Value)
	}

	value.Bytes[0] = 99
	value.FullBytes[0] = 99
	pointerValue.Bytes[0] = 99
	pointerValue.FullBytes[0] = 99
	if !bytes.Equal(valueClone.Bytes, []byte{1, 2, 3}) ||
		!bytes.Equal(valueClone.FullBytes, []byte{4, 5, 6}) ||
		!bytes.Equal(pointerClone.Bytes, []byte{7, 8}) ||
		!bytes.Equal(pointerClone.FullBytes, []byte{9, 10}) {
		t.Fatal("cloned RawValue buffers changed after source mutation")
	}
}

func TestCloneResourceResponseDetachesSyntheticCertificateURIUserinfo(t *testing.T) {
	uri := &url.URL{
		Scheme: "https",
		Host: "example.test",
		User: url.UserPassword("snapshot-user", "snapshot-password"),
		Path: "/certificate",
	}
	certificate := &x509.Certificate{URIs: []*url.URL{uri}}
	response := &ResourceResponse{Response: &http.Response{
		Body: io.NopCloser(strings.NewReader("body")),
		TLS: &tls.ConnectionState{PeerCertificates: []*x509.Certificate{certificate}},
	}}
	cloned := cloneResourceResponse(response)
	if cloned == nil || cloned.Response == nil || cloned.Response.TLS == nil ||
		len(cloned.Response.TLS.PeerCertificates) != 1 {
		t.Fatal("cloneResourceResponse did not retain synthetic certificate")
	}
	got := cloned.Response.TLS.PeerCertificates[0].URIs[0]
	if got == uri || got.User == uri.User {
		t.Fatal("certificate URI or its userinfo pointer was not detached")
	}
	password, ok := got.User.Password()
	if !ok || got.User.Username() != "snapshot-user" || password != "snapshot-password" {
		t.Fatalf("certificate URI userinfo changed during clone: %v", got.User)
	}
}


func TestCloneCertificateSnapshotDetachesIPRangeBytes(t *testing.T) {
	ip := net.IP{10, 20, 30, 40}
	mask := net.IPMask{255, 255, 255, 0}
	network := &net.IPNet{IP: ip, Mask: mask}
	certificate := &x509.Certificate{
		PermittedIPRanges: []*net.IPNet{network, nil},
		ExcludedIPRanges:  []*net.IPNet{network},
	}
	cloned := cloneCertificateSnapshot(certificate)
	if cloned == nil || len(cloned.PermittedIPRanges) != 2 ||
		cloned.PermittedIPRanges[0] == nil || cloned.PermittedIPRanges[1] != nil {
		t.Fatalf("permitted IP ranges were not preserved: %#v", cloned)
	}
	if cloned.PermittedIPRanges[0] == network ||
		cloned.PermittedIPRanges[0].IP[0] != 10 ||
		!bytes.Equal(cloned.PermittedIPRanges[0].Mask, []byte{255, 255, 255, 0}) {
		t.Fatalf("permitted IP range was not detached: %#v", cloned.PermittedIPRanges[0])
	}
	if cloned.ExcludedIPRanges[0] == network {
		t.Fatal("excluded IP range pointer was not detached")
	}

	ip[0] = 99
	mask[0] = 0
	network.IP[1] = 98
	network.Mask[1] = 0
	for _, got := range []*net.IPNet{cloned.PermittedIPRanges[0], cloned.ExcludedIPRanges[0]} {
		if !bytes.Equal(got.IP, []byte{10, 20, 30, 40}) ||
			!bytes.Equal(got.Mask, []byte{255, 255, 255, 0}) {
			t.Fatalf("cloned IP range changed after source mutation: %#v", got)
		}
	}
}


func TestCloneCertificateSnapshotDetachesIPSubjectAlternativeNames(t *testing.T) {
	firstIP := net.IP{192, 0, 2, 10}
	secondIP := net.ParseIP("2001:db8::1").To16()
	certificate := &x509.Certificate{
		IPAddresses: []net.IP{firstIP, nil, secondIP},
	}
	cloned := cloneCertificateSnapshot(certificate)
	if cloned == nil || len(cloned.IPAddresses) != 3 {
		t.Fatalf("IP subject alternative names were not preserved: %#v", cloned)
	}
	if cloned.IPAddresses[0] == nil || cloned.IPAddresses[1] != nil || cloned.IPAddresses[2] == nil {
		t.Fatalf("nil IP entries changed during clone: %#v", cloned.IPAddresses)
	}
	if &cloned.IPAddresses[0][0] == &firstIP[0] ||
		&cloned.IPAddresses[2][0] == &secondIP[0] {
		t.Fatal("IP subject alternative name bytes were not detached")
	}

	firstIP[0] = 1
	secondIP[0] = 2
	if !bytes.Equal(cloned.IPAddresses[0], []byte{192, 0, 2, 10}) ||
		!bytes.Equal(cloned.IPAddresses[2], []byte{0x20, 0x01, 0x0d, 0xb8, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1}) {
		t.Fatalf("cloned IP subject alternative names changed after source mutation: %#v", cloned.IPAddresses)
	}
}


func TestCloneCertificateSnapshotDetachesStringCollections(t *testing.T) {
	certificate := &x509.Certificate{
		DNSNames:                []string{"san.example.test"},
		EmailAddresses:          []string{"san@example.test"},
		PermittedDNSDomains:     []string{"allowed.example.test"},
		ExcludedDNSDomains:      []string{"blocked.example.test"},
		PermittedEmailAddresses: []string{"allowed@example.test"},
		ExcludedEmailAddresses:  []string{"blocked@example.test"},
		PermittedURIDomains:     []string{"allowed-uri.example.test"},
		ExcludedURIDomains:      []string{"blocked-uri.example.test"},
		OCSPServer:              []string{"https://ocsp.example.test"},
		IssuingCertificateURL:  []string{"https://issuer.example.test/cert"},
		CRLDistributionPoints:  []string{"https://crl.example.test/list"},
	}
	cloned := cloneCertificateSnapshot(certificate)
	if cloned == nil {
		t.Fatal("cloneCertificateSnapshot returned nil")
	}
	if cloned.DNSNames[0] != "san.example.test" ||
		cloned.EmailAddresses[0] != "san@example.test" ||
		cloned.PermittedDNSDomains[0] != "allowed.example.test" ||
		cloned.ExcludedDNSDomains[0] != "blocked.example.test" ||
		cloned.PermittedEmailAddresses[0] != "allowed@example.test" ||
		cloned.ExcludedEmailAddresses[0] != "blocked@example.test" ||
		cloned.PermittedURIDomains[0] != "allowed-uri.example.test" ||
		cloned.ExcludedURIDomains[0] != "blocked-uri.example.test" ||
		cloned.OCSPServer[0] != "https://ocsp.example.test" ||
		cloned.IssuingCertificateURL[0] != "https://issuer.example.test/cert" ||
		cloned.CRLDistributionPoints[0] != "https://crl.example.test/list" {
		t.Fatalf("certificate string collections were not preserved: %#v", cloned)
	}

	certificate.DNSNames[0] = "mutated.example.test"
	certificate.EmailAddresses[0] = "mutated@example.test"
	certificate.PermittedDNSDomains[0] = "mutated-allowed.example.test"
	certificate.ExcludedDNSDomains[0] = "mutated-blocked.example.test"
	certificate.PermittedEmailAddresses[0] = "mutated-allowed@example.test"
	certificate.ExcludedEmailAddresses[0] = "mutated-blocked@example.test"
	certificate.PermittedURIDomains[0] = "mutated-allowed-uri.example.test"
	certificate.ExcludedURIDomains[0] = "mutated-blocked-uri.example.test"
	certificate.OCSPServer[0] = "https://mutated-ocsp.example.test"
	certificate.IssuingCertificateURL[0] = "https://mutated-issuer.example.test/cert"
	certificate.CRLDistributionPoints[0] = "https://mutated-crl.example.test/list"
	if cloned.DNSNames[0] != "san.example.test" ||
		cloned.EmailAddresses[0] != "san@example.test" ||
		cloned.PermittedDNSDomains[0] != "allowed.example.test" ||
		cloned.ExcludedDNSDomains[0] != "blocked.example.test" ||
		cloned.PermittedEmailAddresses[0] != "allowed@example.test" ||
		cloned.ExcludedEmailAddresses[0] != "blocked@example.test" ||
		cloned.PermittedURIDomains[0] != "allowed-uri.example.test" ||
		cloned.ExcludedURIDomains[0] != "blocked-uri.example.test" ||
		cloned.OCSPServer[0] != "https://ocsp.example.test" ||
		cloned.IssuingCertificateURL[0] != "https://issuer.example.test/cert" ||
		cloned.CRLDistributionPoints[0] != "https://crl.example.test/list" {
		t.Fatal("certificate string snapshot changed after source mutation")
	}

	certificate.DNSNames = nil
	certificate.EmailAddresses = []string{}
	cloned = cloneCertificateSnapshot(certificate)
	if cloned.DNSNames != nil {
		t.Fatalf("nil DNSNames slice changed during clone: %#v", cloned.DNSNames)
	}
	if cloned.EmailAddresses == nil || len(cloned.EmailAddresses) != 0 {
		t.Fatalf("non-nil empty EmailAddresses slice changed during clone: %#v", cloned.EmailAddresses)
	}
}


func TestCloneCertificateSnapshotDetachesOIDCollections(t *testing.T) {
	policyOID := asn1.ObjectIdentifier{1, 2, 840, 113549, 1, 1, 11}
	criticalOID := asn1.ObjectIdentifier{2, 5, 29, 15}
	certificate := &x509.Certificate{
		PolicyIdentifiers:           []asn1.ObjectIdentifier{policyOID, nil},
		UnhandledCriticalExtensions: []asn1.ObjectIdentifier{criticalOID, nil},
	}
	cloned := cloneCertificateSnapshot(certificate)
	if cloned == nil || len(cloned.PolicyIdentifiers) != 2 ||
		len(cloned.UnhandledCriticalExtensions) != 2 {
		t.Fatalf("certificate OID collections were not preserved: %#v", cloned)
	}
	if cloned.PolicyIdentifiers[1] != nil || cloned.UnhandledCriticalExtensions[1] != nil {
		t.Fatal("nil OID entries changed during clone")
	}
	if &cloned.PolicyIdentifiers[0][0] == &policyOID[0] ||
		&cloned.UnhandledCriticalExtensions[0][0] == &criticalOID[0] {
		t.Fatal("certificate OID backing arrays were not detached")
	}

	policyOID[0] = 9
	criticalOID[0] = 9
	certificate.PolicyIdentifiers[0] = nil
	certificate.UnhandledCriticalExtensions[0] = nil
	if !reflect.DeepEqual(cloned.PolicyIdentifiers[0], asn1.ObjectIdentifier{1, 2, 840, 113549, 1, 1, 11}) ||
		!reflect.DeepEqual(cloned.UnhandledCriticalExtensions[0], asn1.ObjectIdentifier{2, 5, 29, 15}) {
		t.Fatalf("certificate OID snapshot changed after source mutation: %#v", cloned)
	}
}


func TestCloneCertificateSnapshotPreservesEmptyCollections(t *testing.T) {
	certificate := &x509.Certificate{
		Subject: pkix.Name{
			Country:            []string{},
			Organization:       []string{},
			OrganizationalUnit: []string{},
			Locality:           []string{},
			Province:           []string{},
			StreetAddress:      []string{},
			PostalCode:         []string{},
		},
		Issuer: pkix.Name{
			Country: []string{},
		},
		ExtKeyUsage: []x509.ExtKeyUsage{},
		IPAddresses: []net.IP{},
		URIs:        []*url.URL{},
	}
	cloned := cloneCertificateSnapshot(certificate)
	if cloned == nil {
		t.Fatal("cloneCertificateSnapshot returned nil")
	}
	for name, values := range map[string][]string{
		"Subject.Country":           cloned.Subject.Country,
		"Subject.Organization":      cloned.Subject.Organization,
		"Subject.OrganizationalUnit": cloned.Subject.OrganizationalUnit,
		"Subject.Locality":          cloned.Subject.Locality,
		"Subject.Province":          cloned.Subject.Province,
		"Subject.StreetAddress":     cloned.Subject.StreetAddress,
		"Subject.PostalCode":        cloned.Subject.PostalCode,
		"Issuer.Country":            cloned.Issuer.Country,
	} {
		if values == nil || len(values) != 0 {
			t.Errorf("%s = %#v, want non-nil empty slice", name, values)
		}
	}
	if cloned.ExtKeyUsage == nil || len(cloned.ExtKeyUsage) != 0 {
		t.Errorf("ExtKeyUsage = %#v, want non-nil empty slice", cloned.ExtKeyUsage)
	}
	if cloned.IPAddresses == nil || len(cloned.IPAddresses) != 0 {
		t.Errorf("IPAddresses = %#v, want non-nil empty slice", cloned.IPAddresses)
	}
	if cloned.URIs == nil || len(cloned.URIs) != 0 {
		t.Errorf("URIs = %#v, want non-nil empty slice", cloned.URIs)
	}

	certificate.Subject.Country = nil
	certificate.Subject.Organization = nil
	certificate.Subject.OrganizationalUnit = nil
	certificate.Subject.Locality = nil
	certificate.Subject.Province = nil
	certificate.Subject.StreetAddress = nil
	certificate.Subject.PostalCode = nil
	certificate.Issuer.Country = nil
	certificate.ExtKeyUsage = nil
	certificate.IPAddresses = nil
	certificate.URIs = nil
	cloned = cloneCertificateSnapshot(certificate)
	if cloned.Subject.Country != nil || cloned.Subject.Organization != nil ||
		cloned.Subject.OrganizationalUnit != nil || cloned.Subject.Locality != nil ||
		cloned.Subject.Province != nil || cloned.Subject.StreetAddress != nil ||
		cloned.Subject.PostalCode != nil || cloned.Issuer.Country != nil ||
		cloned.ExtKeyUsage != nil || cloned.IPAddresses != nil || cloned.URIs != nil {
		t.Fatalf("nil certificate collections changed during clone: %#v", cloned)
	}
}


func TestCloneCertificateSnapshotPreservesEmptyByteCollections(t *testing.T) {
	certificate := &x509.Certificate{
		Raw:                     []byte{},
		RawTBSCertificate:       []byte{},
		RawSubjectPublicKeyInfo: []byte{},
		RawSubject:              []byte{},
		RawIssuer:               []byte{},
		Signature:               []byte{},
		SubjectKeyId:            []byte{},
		AuthorityKeyId:          []byte{},
		Extensions: []pkix.Extension{{
			Id:    asn1.ObjectIdentifier{},
			Value: []byte{},
		}},
		ExtraExtensions: []pkix.Extension{{
			Id:    asn1.ObjectIdentifier{},
			Value: []byte{},
		}},
	}
	cloned := cloneCertificateSnapshot(certificate)
	if cloned == nil {
		t.Fatal("cloneCertificateSnapshot returned nil")
	}
	for name, value := range map[string][]byte{
		"Raw":                     cloned.Raw,
		"RawTBSCertificate":       cloned.RawTBSCertificate,
		"RawSubjectPublicKeyInfo": cloned.RawSubjectPublicKeyInfo,
		"RawSubject":              cloned.RawSubject,
		"RawIssuer":               cloned.RawIssuer,
		"Signature":               cloned.Signature,
		"SubjectKeyId":            cloned.SubjectKeyId,
		"AuthorityKeyId":          cloned.AuthorityKeyId,
		"Extensions[0].Value":     cloned.Extensions[0].Value,
		"ExtraExtensions[0].Value": cloned.ExtraExtensions[0].Value,
	} {
		if value == nil || len(value) != 0 {
			t.Errorf("%s = %#v, want non-nil empty byte slice", name, value)
		}
	}
	if cloned.Extensions[0].Id == nil || len(cloned.Extensions[0].Id) != 0 {
		t.Errorf("Extensions[0].Id = %#v, want non-nil empty OID", cloned.Extensions[0].Id)
	}
	if cloned.ExtraExtensions[0].Id == nil || len(cloned.ExtraExtensions[0].Id) != 0 {
		t.Errorf("ExtraExtensions[0].Id = %#v, want non-nil empty OID", cloned.ExtraExtensions[0].Id)
	}

	certificate.Raw = nil
	certificate.RawTBSCertificate = nil
	certificate.RawSubjectPublicKeyInfo = nil
	certificate.RawSubject = nil
	certificate.RawIssuer = nil
	certificate.Signature = nil
	certificate.SubjectKeyId = nil
	certificate.AuthorityKeyId = nil
	certificate.Extensions[0].Value = nil
	certificate.ExtraExtensions[0].Value = nil
	certificate.Extensions[0].Id = nil
	certificate.ExtraExtensions[0].Id = nil
	cloned = cloneCertificateSnapshot(certificate)
	if cloned.Raw != nil || cloned.RawTBSCertificate != nil ||
		cloned.RawSubjectPublicKeyInfo != nil || cloned.RawSubject != nil ||
		cloned.RawIssuer != nil || cloned.Signature != nil ||
		cloned.SubjectKeyId != nil || cloned.AuthorityKeyId != nil ||
		cloned.Extensions[0].Value != nil || cloned.ExtraExtensions[0].Value != nil ||
		cloned.Extensions[0].Id != nil || cloned.ExtraExtensions[0].Id != nil {
		t.Fatalf("nil certificate byte collections changed during clone: %#v", cloned)
	}
}


func TestCloneCertificateSnapshotPreservesEmptyExtensionCollections(t *testing.T) {
	certificate := &x509.Certificate{
		Extensions:      []pkix.Extension{},
		ExtraExtensions: []pkix.Extension{},
		UnknownExtKeyUsage: []asn1.ObjectIdentifier{
			{},
			{1, 2, 3, 4},
			nil,
		},
	}
	cloned := cloneCertificateSnapshot(certificate)
	if cloned == nil {
		t.Fatal("cloneCertificateSnapshot returned nil")
	}
	if cloned.Extensions == nil || len(cloned.Extensions) != 0 {
		t.Errorf("Extensions = %#v, want non-nil empty slice", cloned.Extensions)
	}
	if cloned.ExtraExtensions == nil || len(cloned.ExtraExtensions) != 0 {
		t.Errorf("ExtraExtensions = %#v, want non-nil empty slice", cloned.ExtraExtensions)
	}
	if len(cloned.UnknownExtKeyUsage) != 3 {
		t.Fatalf("UnknownExtKeyUsage = %#v, want three OIDs", cloned.UnknownExtKeyUsage)
	}
	if cloned.UnknownExtKeyUsage[0] == nil || len(cloned.UnknownExtKeyUsage[0]) != 0 {
		t.Errorf("empty UnknownExtKeyUsage OID = %#v, want non-nil empty OID", cloned.UnknownExtKeyUsage[0])
	}
	if cloned.UnknownExtKeyUsage[1] == nil || cloned.UnknownExtKeyUsage[2] != nil {
		t.Fatalf("UnknownExtKeyUsage nil/empty entries not preserved: %#v", cloned.UnknownExtKeyUsage)
	}
	certificate.UnknownExtKeyUsage[1][0] = 9
	certificate.UnknownExtKeyUsage[1] = nil
	if !reflect.DeepEqual(cloned.UnknownExtKeyUsage[1], asn1.ObjectIdentifier{1, 2, 3, 4}) {
		t.Fatalf("UnknownExtKeyUsage snapshot changed after source mutation: %#v", cloned.UnknownExtKeyUsage)
	}
	if cloned.UnknownExtKeyUsage[2] != nil {
		t.Fatalf("nil UnknownExtKeyUsage entry changed during clone: %#v", cloned.UnknownExtKeyUsage[2])
	}

	certificate.Extensions = nil
	certificate.ExtraExtensions = nil
	certificate.UnknownExtKeyUsage = nil
	cloned = cloneCertificateSnapshot(certificate)
	if cloned.Extensions != nil || cloned.ExtraExtensions != nil || cloned.UnknownExtKeyUsage != nil {
		t.Fatalf("nil extension collections changed during clone: %#v", cloned)
	}
}


func TestCloneNameAttributesPreservesEmptyBuffers(t *testing.T) {
	emptyIP := net.IP{}
	emptyOID := asn1.ObjectIdentifier{}
	emptyBitString := asn1.BitString{Bytes: []byte{}, BitLength: 0}
	emptyRawValue := asn1.RawValue{Bytes: []byte{}, FullBytes: []byte{}}
	emptyRawValuePointer := &asn1.RawValue{Bytes: []byte{}, FullBytes: []byte{}}
	attributes := []pkix.AttributeTypeAndValue{
		{Type: asn1.ObjectIdentifier{}, Value: []byte{}},
		{Type: asn1.ObjectIdentifier{1, 2, 3}, Value: emptyIP},
		{Type: asn1.ObjectIdentifier{1, 2, 4}, Value: emptyOID},
		{Type: asn1.ObjectIdentifier{1, 2, 5}, Value: emptyBitString},
		{Type: asn1.ObjectIdentifier{1, 2, 6}, Value: emptyRawValue},
		{Type: asn1.ObjectIdentifier{1, 2, 7}, Value: emptyRawValuePointer},
		{Type: nil, Value: []byte(nil)},
		{Type: asn1.ObjectIdentifier{1, 2, 8}, Value: net.IP(nil)},
		{Type: asn1.ObjectIdentifier{1, 2, 9}, Value: asn1.ObjectIdentifier(nil)},
		{Type: asn1.ObjectIdentifier{1, 2, 10}, Value: asn1.BitString{Bytes: nil}},
		{Type: asn1.ObjectIdentifier{1, 2, 11}, Value: asn1.RawValue{Bytes: nil, FullBytes: nil}},
	}
	cloned := cloneNameAttributes(attributes)
	if cloned == nil || len(cloned) != len(attributes) {
		t.Fatalf("cloneNameAttributes returned %#v", cloned)
	}
	if cloned[0].Type == nil || len(cloned[0].Type) != 0 {
		t.Errorf("empty attribute Type = %#v, want non-nil empty OID", cloned[0].Type)
	}
	if value, ok := cloned[0].Value.([]byte); !ok || value == nil || len(value) != 0 {
		t.Errorf("empty byte attribute = %#v, want non-nil empty []byte", cloned[0].Value)
	}
	if value, ok := cloned[1].Value.(net.IP); !ok || value == nil || len(value) != 0 {
		t.Errorf("empty IP attribute = %#v, want non-nil empty net.IP", cloned[1].Value)
	}
	if value, ok := cloned[2].Value.(asn1.ObjectIdentifier); !ok || value == nil || len(value) != 0 {
		t.Errorf("empty OID attribute = %#v, want non-nil empty OID", cloned[2].Value)
	}
	if value, ok := cloned[3].Value.(asn1.BitString); !ok || value.Bytes == nil || len(value.Bytes) != 0 {
		t.Errorf("empty bit string attribute = %#v, want non-nil empty bytes", cloned[3].Value)
	}
	if value, ok := cloned[4].Value.(asn1.RawValue); !ok || value.Bytes == nil || value.FullBytes == nil {
		t.Errorf("empty raw value attribute = %#v, want non-nil empty buffers", cloned[4].Value)
	}
	if value, ok := cloned[5].Value.(*asn1.RawValue); !ok || value == nil || value.Bytes == nil || value.FullBytes == nil {
		t.Errorf("empty raw value pointer attribute = %#v, want non-nil empty buffers", cloned[5].Value)
	}
	if cloned[6].Type != nil {
		t.Errorf("nil attribute Type changed during clone: %#v", cloned[6].Type)
	}
	if value, ok := cloned[6].Value.([]byte); !ok || value != nil {
		t.Errorf("nil byte attribute changed during clone: %#v", cloned[6].Value)
	}
	if value, ok := cloned[7].Value.(net.IP); !ok || value != nil {
		t.Errorf("nil IP attribute changed during clone: %#v", cloned[7].Value)
	}
	if value, ok := cloned[8].Value.(asn1.ObjectIdentifier); !ok || value != nil {
		t.Errorf("nil OID attribute changed during clone: %#v", cloned[8].Value)
	}
	if value, ok := cloned[9].Value.(asn1.BitString); !ok || value.Bytes != nil {
		t.Errorf("nil bit string buffer changed during clone: %#v", cloned[9].Value)
	}
	if value, ok := cloned[10].Value.(asn1.RawValue); !ok || value.Bytes != nil || value.FullBytes != nil {
		t.Errorf("nil raw value buffers changed during clone: %#v", cloned[10].Value)
	}
}


func TestCloneCertificateSnapshotPreservesEmptyIPBuffers(t *testing.T) {
	certificate := &x509.Certificate{
		IPAddresses: []net.IP{net.IP{}, nil},
		PermittedIPRanges: []*net.IPNet{
			{IP: net.IP{}, Mask: net.IPMask{}},
			{IP: nil, Mask: nil},
		},
		ExcludedIPRanges: []*net.IPNet{
			{IP: net.IP{192, 0, 2, 1}, Mask: net.IPMask{}},
		},
	}
	cloned := cloneCertificateSnapshot(certificate)
	if cloned == nil {
		t.Fatal("cloneCertificateSnapshot returned nil")
	}
	if len(cloned.IPAddresses) != 2 || cloned.IPAddresses[0] == nil ||
		len(cloned.IPAddresses[0]) != 0 || cloned.IPAddresses[1] != nil {
		t.Fatalf("IPAddresses nil/empty state changed: %#v", cloned.IPAddresses)
	}
	permitted := cloned.PermittedIPRanges
	if len(permitted) != 2 || permitted[0] == nil || permitted[1] == nil {
		t.Fatalf("permitted IP ranges changed: %#v", permitted)
	}
	if permitted[0].IP == nil || len(permitted[0].IP) != 0 ||
		permitted[0].Mask == nil || len(permitted[0].Mask) != 0 ||
		permitted[1].IP != nil || permitted[1].Mask != nil {
		t.Fatalf("permitted IP range buffers changed nil/empty state: %#v", permitted)
	}
	excluded := cloned.ExcludedIPRanges
	if len(excluded) != 1 || excluded[0] == nil ||
		!bytes.Equal(excluded[0].IP, []byte{192, 0, 2, 1}) ||
		excluded[0].Mask == nil || len(excluded[0].Mask) != 0 {
		t.Fatalf("excluded IP range buffers changed nil/empty state: %#v", excluded)
	}

	certificate.IPAddresses[0] = []byte{1}
	certificate.PermittedIPRanges[0].IP = []byte{2}
	certificate.PermittedIPRanges[0].Mask = []byte{3}
	certificate.ExcludedIPRanges[0].IP[0] = 4
	if cloned.IPAddresses[0] == nil || len(cloned.IPAddresses[0]) != 0 ||
		cloned.PermittedIPRanges[0].IP == nil || len(cloned.PermittedIPRanges[0].IP) != 0 ||
		cloned.PermittedIPRanges[0].Mask == nil || len(cloned.PermittedIPRanges[0].Mask) != 0 ||
		!bytes.Equal(cloned.ExcludedIPRanges[0].IP, []byte{192, 0, 2, 1}) {
		t.Fatalf("IP snapshot changed after source mutation: %#v", cloned)
	}
}


func TestCloneCertificateSnapshotDetachesURIPointers(t *testing.T) {
	first := &url.URL{
		Scheme: "https", Host: "example.test", Path: "/certificate",
		User: url.UserPassword("alice", "secret"),
	}
	second := &url.URL{Scheme: "spiffe", Opaque: "trust-domain/workload"}
	certificate := &x509.Certificate{URIs: []*url.URL{first, nil, second}}
	cloned := cloneCertificateSnapshot(certificate)
	if cloned == nil || len(cloned.URIs) != 3 {
		t.Fatalf("URI SANs were not preserved: %#v", cloned)
	}
	if cloned.URIs[0] == nil || cloned.URIs[0] == first ||
		cloned.URIs[1] != nil || cloned.URIs[2] == nil || cloned.URIs[2] == second {
		t.Fatalf("URI pointers or nil entries were not detached: %#v", cloned.URIs)
	}
	if cloned.URIs[0].String() != first.String() || cloned.URIs[2].String() != second.String() {
		t.Fatalf("URI values changed during clone: got %#v, want %#v", cloned.URIs, certificate.URIs)
	}
	if cloned.URIs[0].User == nil || cloned.URIs[0].User == first.User {
		t.Fatal("URI user information pointer was not detached")
	}
	username := cloned.URIs[0].User.Username()
	password, hasPassword := cloned.URIs[0].User.Password()
	if username != "alice" || !hasPassword || password != "secret" {
		t.Fatalf("URI credentials changed during clone: %q, %q, %v", username, password, hasPassword)
	}
	first.Path = "/mutated"
	first.User = url.User("mallory")
	second.Opaque = "mutated"
	if cloned.URIs[0].Path != "/certificate" || cloned.URIs[0].User.Username() != "alice" ||
		cloned.URIs[2].Opaque != "trust-domain/workload" {
		t.Fatalf("URI snapshot changed after source mutation: %#v", cloned.URIs)
	}
}


func TestCloneCertificateSnapshotPreservesScalarMetadata(t *testing.T) {
	notBefore := time.Date(2024, time.January, 2, 3, 4, 5, 0, time.UTC)
	notAfter := time.Date(2034, time.January, 2, 3, 4, 5, 0, time.UTC)
	certificate := &x509.Certificate{
		Version: 3,
		SignatureAlgorithm: x509.SHA256WithRSA,
		PublicKeyAlgorithm: x509.RSA,
		KeyUsage: x509.KeyUsageDigitalSignature | x509.KeyUsageKeyEncipherment,
		NotBefore: notBefore,
		NotAfter: notAfter,
		BasicConstraintsValid: true,
		IsCA: true,
		MaxPathLen: 4,
		MaxPathLenZero: false,
	}
	cloned := cloneCertificateSnapshot(certificate)
	if cloned == nil {
		t.Fatal("cloneCertificateSnapshot returned nil")
	}
	if cloned.Version != certificate.Version ||
		cloned.SignatureAlgorithm != certificate.SignatureAlgorithm ||
		cloned.PublicKeyAlgorithm != certificate.PublicKeyAlgorithm ||
		cloned.KeyUsage != certificate.KeyUsage ||
		!cloned.NotBefore.Equal(notBefore) ||
		!cloned.NotAfter.Equal(notAfter) ||
		cloned.BasicConstraintsValid != certificate.BasicConstraintsValid ||
		cloned.IsCA != certificate.IsCA ||
		cloned.MaxPathLen != certificate.MaxPathLen ||
		cloned.MaxPathLenZero != certificate.MaxPathLenZero {
		t.Fatalf("scalar certificate metadata changed during clone: got %#v, want %#v", cloned, certificate)
	}
}


func TestCloneCertificateSnapshotDetachesStandardPublicKeys(t *testing.T) {
	ecdsaX, ecdsaY := elliptic.P256().ScalarBaseMult([]byte{1})
	ecdsaKey := &ecdsa.PublicKey{
		Curve: elliptic.P256(),
		X: ecdsaX,
		Y: ecdsaY,
	}
	ed25519Key := ed25519.NewKeyFromSeed(bytes.Repeat([]byte{1}, ed25519.SeedSize)).Public().(ed25519.PublicKey)
	rsaKey := &rsa.PublicKey{N: big.NewInt(65537), E: 3}
	cases := []struct {
		name string
		key  any
	}{
		{name: "RSA", key: rsaKey},
		{name: "ECDSA", key: ecdsaKey},
		{name: "Ed25519", key: ed25519Key},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			cloned := cloneCertificateSnapshot(&x509.Certificate{PublicKey: test.key})
			if cloned == nil || cloned.PublicKey == nil {
				t.Fatal("standard public key was not retained")
			}
			switch source := test.key.(type) {
			case *rsa.PublicKey:
				got, ok := cloned.PublicKey.(*rsa.PublicKey)
				if !ok || got == source || got.N == source.N {
					t.Fatalf("RSA key was not detached: %#v", cloned.PublicKey)
				}
				source.N.SetInt64(99)
				if got.N.Int64() != 65537 {
					t.Fatalf("cloned RSA key changed after source mutation: %v", got.N)
				}
			case *ecdsa.PublicKey:
				got, ok := cloned.PublicKey.(*ecdsa.PublicKey)
				if !ok || got == source || got.X == source.X || got.Y == source.Y {
					t.Fatalf("ECDSA key was not detached: %#v", cloned.PublicKey)
				}
				wantX, wantY := new(big.Int).Set(source.X), new(big.Int).Set(source.Y)
				source.X.SetInt64(99)
				source.Y.SetInt64(100)
				if got.X.Cmp(wantX) != 0 || got.Y.Cmp(wantY) != 0 {
					t.Fatalf("cloned ECDSA key changed after source mutation: %#v", got)
				}
			case ed25519.PublicKey:
				got, ok := cloned.PublicKey.(ed25519.PublicKey)
				if !ok || len(got) != ed25519.PublicKeySize || &got[0] == &source[0] {
					t.Fatalf("Ed25519 key was not detached: %#v", cloned.PublicKey)
				}
				originalFirstByte := source[0]
				source[0] = 99
				if got[0] != originalFirstByte {
					t.Fatalf("cloned Ed25519 key changed after source mutation: %v", got)
				}
			default:
				t.Fatalf("unexpected key type %T", test.key)
			}
		})
	}
}



func TestCloneCertificateSnapshotPreservesStandardPublicKeyEmptyValues(t *testing.T) {
	t.Run("RSA nil modulus", func(t *testing.T) {
		source := &rsa.PublicKey{E: 3}
		cloned := cloneCertificateSnapshot(&x509.Certificate{PublicKey: source})
		got, ok := cloned.PublicKey.(*rsa.PublicKey)
		if !ok || got == source || got.N != nil || got.E != source.E {
			t.Fatalf("RSA nil modulus was not preserved in detached key: %#v", cloned.PublicKey)
		}
	})

	t.Run("ECDSA nil coordinates", func(t *testing.T) {
		source := &ecdsa.PublicKey{Curve: elliptic.P256()}
		cloned := cloneCertificateSnapshot(&x509.Certificate{PublicKey: source})
		got, ok := cloned.PublicKey.(*ecdsa.PublicKey)
		if !ok || got == source || got.Curve != source.Curve || got.X != nil || got.Y != nil {
			t.Fatalf("ECDSA nil coordinates were not preserved in detached key: %#v", cloned.PublicKey)
		}
	})

	t.Run("Ed25519 empty key", func(t *testing.T) {
		source := make(ed25519.PublicKey, 0)
		cloned := cloneCertificateSnapshot(&x509.Certificate{PublicKey: source})
		got, ok := cloned.PublicKey.(ed25519.PublicKey)
		if !ok || got == nil || len(got) != 0 {
			t.Fatalf("non-nil empty Ed25519 key was not preserved: %#v", cloned.PublicKey)
		}
	})

	t.Run("Ed25519 nil key", func(t *testing.T) {
		var source ed25519.PublicKey
		cloned := cloneCertificateSnapshot(&x509.Certificate{PublicKey: source})
		got, ok := cloned.PublicKey.(ed25519.PublicKey)
		if !ok || got != nil {
			t.Fatalf("nil Ed25519 key was not preserved: %#v", cloned.PublicKey)
		}
	})
}


func TestCloneCertificateSnapshotDetachesNonCanonicalEd25519PublicKey(t *testing.T) {
	source := ed25519.PublicKey{1, 2, 3, 4, 5}
	cloned := cloneCertificateSnapshot(&x509.Certificate{PublicKey: source})
	got, ok := cloned.PublicKey.(ed25519.PublicKey)
	if !ok {
		t.Fatalf("non-canonical Ed25519 public key type was not retained: %T", cloned.PublicKey)
	}
	if len(got) != len(source) {
		t.Fatalf("non-canonical Ed25519 public key length changed: got %d, want %d", len(got), len(source))
	}
	for i := range source {
		if got[i] != source[i] {
			t.Fatalf("non-canonical Ed25519 public key byte %d changed: got %d, want %d", i, got[i], source[i])
		}
	}
	source[0] = 99
	if got[0] != 1 {
		t.Fatalf("snapshot shares non-canonical Ed25519 key storage: got first byte %d", got[0])
	}
}


func TestCloneCertificateSnapshotPreservesTypedNilStandardPublicKeys(t *testing.T) {
	tests := []struct {
		name string
		key  any
		want string
	}{
		{name: "RSA", key: (*rsa.PublicKey)(nil), want: "*rsa.PublicKey"},
		{name: "ECDSA", key: (*ecdsa.PublicKey)(nil), want: "*ecdsa.PublicKey"},
		{name: "Ed25519", key: ed25519.PublicKey(nil), want: "ed25519.PublicKey"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cloned := cloneCertificateSnapshot(&x509.Certificate{PublicKey: tt.key})
			if cloned == nil {
				t.Fatal("cloneCertificateSnapshot returned nil")
			}
			if cloned.PublicKey == nil {
				t.Fatal("typed nil public key lost its dynamic type")
			}
			if got := fmt.Sprintf("%T", cloned.PublicKey); got != tt.want {
				t.Fatalf("public key dynamic type = %q, want %q", got, tt.want)
			}
			switch key := cloned.PublicKey.(type) {
			case *rsa.PublicKey:
				if key != nil {
					t.Fatal("RSA public key should remain typed nil")
				}
			case *ecdsa.PublicKey:
				if key != nil {
					t.Fatal("ECDSA public key should remain typed nil")
				}
			case ed25519.PublicKey:
				if key != nil {
					t.Fatal("Ed25519 public key should remain nil")
				}
			}
		})
	}
}


func TestCloneCertificateSnapshotRetainsStandardECDSACurves(t *testing.T) {
	curves := []struct {
		name  string
		curve elliptic.Curve
	}{
		{name: "P224", curve: elliptic.P224()},
		{name: "P256", curve: elliptic.P256()},
		{name: "P384", curve: elliptic.P384()},
		{name: "P521", curve: elliptic.P521()},
	}
	for _, tt := range curves {
		t.Run(tt.name, func(t *testing.T) {
			source := &ecdsa.PublicKey{
				Curve: tt.curve,
				X:     big.NewInt(11),
				Y:     big.NewInt(22),
			}
			cloned := cloneCertificateSnapshot(&x509.Certificate{PublicKey: source})
			got, ok := cloned.PublicKey.(*ecdsa.PublicKey)
			if !ok || got == nil {
				t.Fatalf("standard %s ECDSA key was not retained: %T", tt.name, cloned.PublicKey)
			}
			if got.Curve != tt.curve {
				t.Fatalf("standard %s curve identity changed", tt.name)
			}
			if got.X == source.X || got.Y == source.Y {
				t.Fatalf("standard %s coordinates share big.Int pointers with source", tt.name)
			}
			source.X.SetInt64(99)
			source.Y.SetInt64(100)
			if got.X.Int64() != 11 || got.Y.Int64() != 22 {
				t.Fatalf("standard %s coordinates changed after source mutation: X=%s Y=%s", tt.name, got.X, got.Y)
			}
		})
	}
}


func TestCloneCertificateSnapshotParsesAndDetachesValidRawDER(t *testing.T) {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("generate certificate key: %v", err)
	}
	template := &x509.Certificate{
		SerialNumber: big.NewInt(101),
		Subject: pkix.Name{
			CommonName:   "snapshot.example",
			Organization: []string{"snapshot test"},
		},
		DNSNames:  []string{"snapshot.example", "www.snapshot.example"},
		NotBefore: time.Date(2025, time.January, 1, 0, 0, 0, 0, time.UTC),
		NotAfter:  time.Date(2027, time.January, 1, 0, 0, 0, 0, time.UTC),
		KeyUsage:  x509.KeyUsageDigitalSignature,
		ExtraExtensions: []pkix.Extension{{
			Id:    asn1.ObjectIdentifier{1, 2, 3, 4},
			Value: []byte{0x05, 0x00},
		}},
	}
	der, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	if err != nil {
		t.Fatalf("create certificate DER: %v", err)
	}
	certificate, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatalf("parse source certificate: %v", err)
	}
	cloned := cloneCertificateSnapshot(certificate)
	if cloned == nil || cloned == certificate {
		t.Fatal("valid DER certificate was not cloned")
	}
	if !bytes.Equal(cloned.Raw, certificate.Raw) ||
		cloned.SerialNumber.Cmp(certificate.SerialNumber) != 0 ||
		cloned.Subject.CommonName != "snapshot.example" ||
		!reflect.DeepEqual(cloned.DNSNames, []string{"snapshot.example", "www.snapshot.example"}) {
		t.Fatalf("parsed certificate values changed during snapshot: %#v", cloned)
	}
	if len(cloned.Raw) == 0 || &cloned.Raw[0] == &certificate.Raw[0] {
		t.Fatal("parsed certificate Raw bytes alias the source")
	}
	clonedKey, ok := cloned.PublicKey.(*ecdsa.PublicKey)
	if !ok || clonedKey == nil {
		t.Fatalf("parsed ECDSA public key was not retained: %T", cloned.PublicKey)
	}
	sourceKey, ok := certificate.PublicKey.(*ecdsa.PublicKey)
	if !ok || sourceKey == nil || clonedKey.X == sourceKey.X || clonedKey.Y == sourceKey.Y {
		t.Fatal("parsed ECDSA coordinates were not independently allocated")
	}
	var sourceExtension, clonedExtension *pkix.Extension
	for i := range certificate.Extensions {
		if certificate.Extensions[i].Id.Equal(asn1.ObjectIdentifier{1, 2, 3, 4}) {
			sourceExtension = &certificate.Extensions[i]
			break
		}
	}
	for i := range cloned.Extensions {
		if cloned.Extensions[i].Id.Equal(asn1.ObjectIdentifier{1, 2, 3, 4}) {
			clonedExtension = &cloned.Extensions[i]
			break
		}
	}
	if sourceExtension == nil || clonedExtension == nil ||
		len(sourceExtension.Value) == 0 || len(clonedExtension.Value) == 0 {
		t.Fatalf("custom extension missing from parsed certificates: source=%#v clone=%#v", certificate.Extensions, cloned.Extensions)
	}
	if &sourceExtension.Value[0] == &clonedExtension.Value[0] ||
		!reflect.DeepEqual(sourceExtension.Id, asn1.ObjectIdentifier{1, 2, 3, 4}) ||
		!reflect.DeepEqual(clonedExtension.Id, asn1.ObjectIdentifier{1, 2, 3, 4}) {
		t.Fatal("parsed extension fields were not retained independently")
	}
	clonedX := new(big.Int).Set(clonedKey.X)
	expectedRaw := append([]byte(nil), cloned.Raw...)

	certificate.Raw[0] ^= 0xff
	certificate.SerialNumber.SetInt64(999)
	certificate.DNSNames[0] = "mutated.example"
	certificate.Subject.Organization[0] = "mutated organization"
	sourceKey.X.SetInt64(999)
	sourceExtension.Value[0] ^= 0xff
	sourceExtension.Id[0]++
	if !bytes.Equal(cloned.Raw, expectedRaw) ||
		cloned.SerialNumber.Int64() != 101 ||
		cloned.DNSNames[0] != "snapshot.example" ||
		cloned.Subject.Organization[0] != "snapshot test" ||
		clonedKey.X.Cmp(clonedX) != 0 ||
		!bytes.Equal(clonedExtension.Value, []byte{0x05, 0x00}) ||
		!reflect.DeepEqual(clonedExtension.Id, asn1.ObjectIdentifier{1, 2, 3, 4}) {
		t.Fatalf("parsed snapshot changed after source mutation: rawEqual=%t serial=%v dns=%q organization=%q publicKeyX=%s extensionValue=%x extensionOID=%v",
			bytes.Equal(cloned.Raw, expectedRaw),
			cloned.SerialNumber,
			cloned.DNSNames[0],
			cloned.Subject.Organization[0],
			clonedKey.X,
			clonedExtension.Value,
			clonedExtension.Id)
	}
}


func TestCloneCertificateSnapshotDetachesParsedSANAndRawMetadata(t *testing.T) {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("generate certificate key: %v", err)
	}
	sanURI, err := url.Parse("https://snapshot.example/path")
	if err != nil {
		t.Fatalf("parse SAN URI: %v", err)
	}
	template := &x509.Certificate{
		SerialNumber: big.NewInt(102),
		Subject: pkix.Name{
			Country:      []string{"US"},
			Organization: []string{"snapshot issuer"},
			CommonName:   "metadata.snapshot.example",
		},
		DNSNames:       []string{"metadata.snapshot.example"},
		EmailAddresses: []string{"snapshot@example.test"},
		IPAddresses:    []net.IP{net.ParseIP("192.0.2.10")},
		URIs:           []*url.URL{sanURI},
		SubjectKeyId:   []byte{1, 2, 3},
		AuthorityKeyId: []byte{4, 5, 6},
		PolicyIdentifiers: []asn1.ObjectIdentifier{
			{1, 2, 3, 5},
		},
		OCSPServer:           []string{"https://ocsp.example.test"},
		IssuingCertificateURL: []string{"https://ca.example.test/issuer.der"},
		CRLDistributionPoints: []string{"https://ca.example.test/crl.der"},
		NotBefore: time.Date(2025, time.January, 1, 0, 0, 0, 0, time.UTC),
		NotAfter:  time.Date(2027, time.January, 1, 0, 0, 0, 0, time.UTC),
	}
	der, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	if err != nil {
		t.Fatalf("create certificate DER: %v", err)
	}
	source, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatalf("parse source certificate: %v", err)
	}
	cloned := cloneCertificateSnapshot(source)
	if cloned == nil || cloned == source {
		t.Fatal("valid DER certificate was not cloned")
	}
	if len(source.RawTBSCertificate) == 0 || len(source.RawSubjectPublicKeyInfo) == 0 ||
		len(source.RawSubject) == 0 || len(source.RawIssuer) == 0 || len(source.Signature) == 0 ||
		len(source.IPAddresses) != 1 || len(source.EmailAddresses) != 1 || len(source.URIs) != 1 ||
		len(source.PolicyIdentifiers) != 1 {
		t.Fatalf("generated certificate is missing expected parsed metadata: %#v", source)
	}
	if &source.RawTBSCertificate[0] == &cloned.RawTBSCertificate[0] ||
		&source.RawSubjectPublicKeyInfo[0] == &cloned.RawSubjectPublicKeyInfo[0] ||
		&source.RawSubject[0] == &cloned.RawSubject[0] ||
		&source.RawIssuer[0] == &cloned.RawIssuer[0] ||
		&source.Signature[0] == &cloned.Signature[0] ||
		&source.IPAddresses[0][0] == &cloned.IPAddresses[0][0] ||
		source.URIs[0] == cloned.URIs[0] {
		t.Fatal("parsed raw or SAN metadata shares mutable storage with its snapshot")
	}

	clonedRawTBS := append([]byte(nil), cloned.RawTBSCertificate...)
	clonedRawSPKI := append([]byte(nil), cloned.RawSubjectPublicKeyInfo...)
	clonedRawSubject := append([]byte(nil), cloned.RawSubject...)
	clonedRawIssuer := append([]byte(nil), cloned.RawIssuer...)
	clonedSignature := append([]byte(nil), cloned.Signature...)
	clonedIP := append(net.IP(nil), cloned.IPAddresses[0]...)
	clonedURI := *cloned.URIs[0]
	clonedPolicy := append(asn1.ObjectIdentifier(nil), cloned.PolicyIdentifiers[0]...)

	source.RawTBSCertificate[0] ^= 0xff
	source.RawSubjectPublicKeyInfo[0] ^= 0xff
	source.RawSubject[0] ^= 0xff
	source.RawIssuer[0] ^= 0xff
	source.Signature[0] ^= 0xff
	source.Subject.Country[0] = "CA"
	source.Issuer.Organization[0] = "mutated issuer"
	source.EmailAddresses[0] = "mutated@example.test"
	source.IPAddresses[0][0] ^= 0xff
	source.URIs[0].Path = "/mutated"
	source.SubjectKeyId[0] ^= 0xff
	source.AuthorityKeyId[0] ^= 0xff
	source.PolicyIdentifiers[0][0]++
	source.OCSPServer[0] = "https://mutated.example.test"
	source.IssuingCertificateURL[0] = "https://mutated.example.test/issuer.der"
	source.CRLDistributionPoints[0] = "https://mutated.example.test/crl.der"

	if !bytes.Equal(cloned.RawTBSCertificate, clonedRawTBS) ||
		!bytes.Equal(cloned.RawSubjectPublicKeyInfo, clonedRawSPKI) ||
		!bytes.Equal(cloned.RawSubject, clonedRawSubject) ||
		!bytes.Equal(cloned.RawIssuer, clonedRawIssuer) ||
		!bytes.Equal(cloned.Signature, clonedSignature) ||
		!bytes.Equal(cloned.IPAddresses[0], clonedIP) ||
		cloned.URIs[0].Path != clonedURI.Path ||
		cloned.Subject.Country[0] != "US" ||
		cloned.Issuer.Organization[0] != "snapshot issuer" ||
		cloned.EmailAddresses[0] != "snapshot@example.test" ||
		cloned.SubjectKeyId[0] != 1 ||
		cloned.AuthorityKeyId[0] != 4 ||
		!reflect.DeepEqual(cloned.PolicyIdentifiers[0], clonedPolicy) ||
		cloned.OCSPServer[0] != "https://ocsp.example.test" ||
		cloned.IssuingCertificateURL[0] != "https://ca.example.test/issuer.der" ||
		cloned.CRLDistributionPoints[0] != "https://ca.example.test/crl.der" {
		t.Fatal("parsed SAN or raw certificate metadata changed after source mutation")
	}
}


func TestCloneCertificateSnapshotDetachesParsedNameConstraints(t *testing.T) {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("generate certificate key: %v", err)
	}
	_, permittedNetwork, err := net.ParseCIDR("192.0.2.0/24")
	if err != nil {
		t.Fatalf("parse permitted IP range: %v", err)
	}
	_, excludedNetwork, err := net.ParseCIDR("198.51.100.0/24")
	if err != nil {
		t.Fatalf("parse excluded IP range: %v", err)
	}
	template := &x509.Certificate{
		SerialNumber: big.NewInt(103),
		Subject: pkix.Name{
			CommonName:   "constraints.snapshot.example",
			Organization: []string{"snapshot constraints"},
		},
		NotBefore:             time.Date(2025, time.January, 1, 0, 0, 0, 0, time.UTC),
		NotAfter:              time.Date(2027, time.January, 1, 0, 0, 0, 0, time.UTC),
		IsCA:                  true,
		BasicConstraintsValid: true,
		MaxPathLen:            3,
		MaxPathLenZero:        false,
		KeyUsage:              x509.KeyUsageCertSign | x509.KeyUsageCRLSign,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth, x509.ExtKeyUsageClientAuth},
		UnknownExtKeyUsage:    []asn1.ObjectIdentifier{{1, 2, 3, 6}},
		PermittedDNSDomains:   []string{"allowed.snapshot.example"},
		ExcludedDNSDomains:    []string{"blocked.snapshot.example"},
		PermittedEmailAddresses: []string{
			"mail.allowed.snapshot.example",
		},
		ExcludedEmailAddresses: []string{
			"mail.blocked.snapshot.example",
		},
		PermittedURIDomains: []string{"uri.allowed.snapshot.example"},
		ExcludedURIDomains:  []string{"uri.blocked.snapshot.example"},
		PermittedIPRanges:   []*net.IPNet{permittedNetwork},
		ExcludedIPRanges:    []*net.IPNet{excludedNetwork},
	}
	der, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	if err != nil {
		t.Fatalf("create constrained certificate DER: %v", err)
	}
	source, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatalf("parse constrained source certificate: %v", err)
	}
	cloned := cloneCertificateSnapshot(source)
	if cloned == nil || cloned == source {
		t.Fatal("valid constrained DER certificate was not cloned")
	}
	if !cloned.IsCA || !cloned.BasicConstraintsValid || cloned.MaxPathLen != 3 ||
		cloned.KeyUsage != source.KeyUsage ||
		!reflect.DeepEqual(cloned.ExtKeyUsage, source.ExtKeyUsage) ||
		len(cloned.UnknownExtKeyUsage) != 1 ||
		len(cloned.PermittedDNSDomains) != 1 || len(cloned.ExcludedDNSDomains) != 1 ||
		len(cloned.PermittedEmailAddresses) != 1 || len(cloned.ExcludedEmailAddresses) != 1 ||
		len(cloned.PermittedURIDomains) != 1 || len(cloned.ExcludedURIDomains) != 1 ||
		len(cloned.PermittedIPRanges) != 1 || len(cloned.ExcludedIPRanges) != 1 {
		t.Fatalf("parsed constraints or CA metadata were not retained: %#v", cloned)
	}
	if &source.PermittedDNSDomains[0] == &cloned.PermittedDNSDomains[0] ||
		&source.ExcludedDNSDomains[0] == &cloned.ExcludedDNSDomains[0] ||
		&source.PermittedEmailAddresses[0] == &cloned.PermittedEmailAddresses[0] ||
		&source.ExcludedEmailAddresses[0] == &cloned.ExcludedEmailAddresses[0] ||
		&source.PermittedURIDomains[0] == &cloned.PermittedURIDomains[0] ||
		&source.ExcludedURIDomains[0] == &cloned.ExcludedURIDomains[0] ||
		source.PermittedIPRanges[0] == cloned.PermittedIPRanges[0] ||
		source.ExcludedIPRanges[0] == cloned.ExcludedIPRanges[0] ||
		&source.PermittedIPRanges[0].IP[0] == &cloned.PermittedIPRanges[0].IP[0] ||
		&source.PermittedIPRanges[0].Mask[0] == &cloned.PermittedIPRanges[0].Mask[0] {
		t.Fatal("parsed name-constraint fields share mutable storage with their snapshot")
	}

	clonedPermittedIP := append(net.IP(nil), cloned.PermittedIPRanges[0].IP...)
	clonedPermittedMask := append(net.IPMask(nil), cloned.PermittedIPRanges[0].Mask...)
	clonedExcludedIP := append(net.IP(nil), cloned.ExcludedIPRanges[0].IP...)
	clonedExcludedMask := append(net.IPMask(nil), cloned.ExcludedIPRanges[0].Mask...)
	clonedUnknownOID := append(asn1.ObjectIdentifier(nil), cloned.UnknownExtKeyUsage[0]...)

	source.PermittedDNSDomains[0] = "mutated.allowed.example"
	source.ExcludedDNSDomains[0] = "mutated.blocked.example"
	source.PermittedEmailAddresses[0] = "mutated.allowed.example"
	source.ExcludedEmailAddresses[0] = "mutated.blocked.example"
	source.PermittedURIDomains[0] = "mutated.allowed.example"
	source.ExcludedURIDomains[0] = "mutated.blocked.example"
	source.PermittedIPRanges[0].IP[0] ^= 0xff
	source.PermittedIPRanges[0].Mask[0] ^= 0xff
	source.ExcludedIPRanges[0].IP[0] ^= 0xff
	source.ExcludedIPRanges[0].Mask[0] ^= 0xff
	source.UnknownExtKeyUsage[0][0]++

	if cloned.PermittedDNSDomains[0] != "allowed.snapshot.example" ||
		cloned.ExcludedDNSDomains[0] != "blocked.snapshot.example" ||
		cloned.PermittedEmailAddresses[0] != "mail.allowed.snapshot.example" ||
		cloned.ExcludedEmailAddresses[0] != "mail.blocked.snapshot.example" ||
		cloned.PermittedURIDomains[0] != "uri.allowed.snapshot.example" ||
		cloned.ExcludedURIDomains[0] != "uri.blocked.snapshot.example" ||
		!bytes.Equal(cloned.PermittedIPRanges[0].IP, clonedPermittedIP) ||
		!bytes.Equal(cloned.PermittedIPRanges[0].Mask, clonedPermittedMask) ||
		!bytes.Equal(cloned.ExcludedIPRanges[0].IP, clonedExcludedIP) ||
		!bytes.Equal(cloned.ExcludedIPRanges[0].Mask, clonedExcludedMask) ||
		!reflect.DeepEqual(cloned.UnknownExtKeyUsage[0], clonedUnknownOID) {
		t.Fatal("parsed name constraints changed after source certificate mutation")
	}
}


func TestCloneCertificateSnapshotPreservesNilNestedCertificateValues(t *testing.T) {
	uri, err := url.Parse("https://nested.snapshot.example/path")
	if err != nil {
		t.Fatalf("parse nested URI: %v", err)
	}
	source := &x509.Certificate{
		Extensions: []pkix.Extension{
			{Id: nil, Value: nil},
			{Id: asn1.ObjectIdentifier{}, Value: []byte{}},
		},
		ExtraExtensions: []pkix.Extension{
			{Id: nil, Value: []byte{1}},
		},
		PolicyIdentifiers: []asn1.ObjectIdentifier{
			nil,
			{},
			{1, 2, 3},
		},
		UnknownExtKeyUsage: []asn1.ObjectIdentifier{
			nil,
			{},
			{1, 2, 3, 7},
		},
		UnhandledCriticalExtensions: []asn1.ObjectIdentifier{
			nil,
			{1, 2, 3, 8},
		},
		IPAddresses: []net.IP{
			nil,
			net.IP{},
			net.IP{192, 0, 2, 1},
		},
		URIs: []*url.URL{
			nil,
			uri,
		},
		PermittedIPRanges: []*net.IPNet{
			nil,
			{IP: nil, Mask: nil},
			{IP: net.IP{}, Mask: net.IPMask{}},
			{IP: net.IP{192, 0, 2, 0}, Mask: net.IPMask{255, 255, 255, 0}},
		},
		ExcludedIPRanges: []*net.IPNet{
			nil,
			{IP: net.IP{198, 51, 100, 0}, Mask: net.IPMask{255, 255, 255, 0}},
		},
	}
	cloned := cloneCertificateSnapshot(source)
	if cloned == nil || cloned == source {
		t.Fatal("synthetic certificate was not cloned")
	}
	if cloned.Extensions[0].Id != nil || cloned.Extensions[0].Value != nil ||
		cloned.Extensions[1].Id == nil || cloned.Extensions[1].Value == nil ||
		cloned.PolicyIdentifiers[0] != nil || cloned.PolicyIdentifiers[1] == nil ||
		cloned.UnknownExtKeyUsage[0] != nil || cloned.UnknownExtKeyUsage[1] == nil ||
		cloned.UnhandledCriticalExtensions[0] != nil ||
		cloned.IPAddresses[0] != nil || cloned.IPAddresses[1] == nil ||
		cloned.URIs[0] != nil || cloned.URIs[1] == uri ||
		cloned.PermittedIPRanges[0] != nil ||
		cloned.PermittedIPRanges[1] == nil ||
		cloned.PermittedIPRanges[1].IP != nil || cloned.PermittedIPRanges[1].Mask != nil ||
		cloned.PermittedIPRanges[2].IP == nil || cloned.PermittedIPRanges[2].Mask == nil ||
		cloned.ExcludedIPRanges[0] != nil {
		t.Fatalf("nil and empty nested values were not preserved: %#v", cloned)
	}
	if &source.PolicyIdentifiers[2][0] == &cloned.PolicyIdentifiers[2][0] ||
		&source.UnknownExtKeyUsage[2][0] == &cloned.UnknownExtKeyUsage[2][0] ||
		&source.IPAddresses[2][0] == &cloned.IPAddresses[2][0] ||
		&source.PermittedIPRanges[3].IP[0] == &cloned.PermittedIPRanges[3].IP[0] ||
		&source.PermittedIPRanges[3].Mask[0] == &cloned.PermittedIPRanges[3].Mask[0] {
		t.Fatal("nested certificate values share mutable backing storage")
	}
	source.PolicyIdentifiers[2][0]++
	source.UnknownExtKeyUsage[2][0]++
	source.IPAddresses[2][0] ^= 0xff
	source.PermittedIPRanges[3].IP[0] ^= 0xff
	source.PermittedIPRanges[3].Mask[0] ^= 0xff
	if cloned.PolicyIdentifiers[2][0] != 1 ||
		cloned.UnknownExtKeyUsage[2][0] != 1 ||
		cloned.IPAddresses[2][0] != 192 ||
		cloned.PermittedIPRanges[3].IP[0] != 192 ||
		cloned.PermittedIPRanges[3].Mask[0] != 255 {
		t.Fatal("nested certificate snapshot changed after source mutation")
	}
}


func TestCloneCertificateSnapshotDetachesGoX509Policies(t *testing.T) {
	policyDER := []byte{0x2a, 0x03} // 1.2.3
	var sourcePolicy x509.OID
	if err := sourcePolicy.UnmarshalBinary(policyDER); err != nil {
		t.Fatalf("unmarshal source policy OID: %v", err)
	}
	largePolicy, err := x509.ParseOID("2.999999999999999999999.3")
	if err != nil {
		t.Fatalf("parse large policy OID: %v", err)
	}
	source := &x509.Certificate{
		Policies: []x509.OID{
			sourcePolicy,
			largePolicy,
			{},
		},
	}
	cloned := cloneCertificateSnapshot(source)
	if cloned == nil || cloned == source {
		t.Fatal("synthetic certificate was not cloned")
	}
	if cloned.Policies == nil || len(cloned.Policies) != len(source.Policies) ||
		!cloned.Policies[0].Equal(source.Policies[0]) ||
		!cloned.Policies[1].Equal(source.Policies[1]) ||
		cloned.Policies[2].String() != "" {
		t.Fatalf("x509 policy OIDs were not retained: source=%v clone=%v", source.Policies, cloned.Policies)
	}

	// Replacing the source OID value must not replace the snapshot's value.
	if err := source.Policies[0].UnmarshalBinary([]byte{0x2a, 0x04}); err != nil {
		t.Fatalf("replace source policy OID: %v", err)
	}
	if source.Policies[0].String() != "1.2.4" ||
		cloned.Policies[0].String() != "1.2.3" ||
		!cloned.Policies[1].Equal(largePolicy) {
		t.Fatalf("cloned x509 policy OIDs changed after source replacement: source=%v clone=%v", source.Policies, cloned.Policies)
	}

	empty := cloneCertificateSnapshot(&x509.Certificate{Policies: []x509.OID{}})
	if empty.Policies == nil || len(empty.Policies) != 0 {
		t.Fatalf("non-nil empty policy slice was not preserved: %#v", empty.Policies)
	}
	if nilSnapshot := cloneCertificateSnapshot(&x509.Certificate{}); nilSnapshot.Policies != nil {
		t.Fatalf("nil policy slice was not preserved: %#v", nilSnapshot.Policies)
	}
}


func TestCloneNameAttributesDetachesSupportedMutableValues(t *testing.T) {
	byteValue := []byte{1, 2, 3}
	ipValue := net.IP{192, 0, 2, 10}
	oidValue := asn1.ObjectIdentifier{1, 2, 840, 113549}
	bitStringValue := asn1.BitString{Bytes: []byte{4, 5}, BitLength: 9}
	rawValue := asn1.RawValue{
		Class: 2, Tag: 3, IsCompound: true,
		Bytes: []byte{6, 7}, FullBytes: []byte{8, 9},
	}
	rawPointer := &asn1.RawValue{
		Class: 1, Tag: 4,
		Bytes: []byte{10, 11}, FullBytes: []byte{12, 13},
	}
	bigPointer := big.NewInt(123456)
	bigValue := *big.NewInt(654321)
	var nilRawPointer *asn1.RawValue
	var nilBigPointer *big.Int
	attributes := []pkix.AttributeTypeAndValue{
		{Value: byteValue},
		{Value: ipValue},
		{Value: oidValue},
		{Value: bitStringValue},
		{Value: rawValue},
		{Value: rawPointer},
		{Value: bigPointer},
		{Value: bigValue},
		{Value: nilRawPointer},
		{Value: nilBigPointer},
	}
	cloned := cloneNameAttributes(attributes)
	if len(cloned) != len(attributes) {
		t.Fatalf("cloned %d attributes, want %d", len(cloned), len(attributes))
	}

	clonedBytes, ok := cloned[0].Value.([]byte)
	if !ok || &clonedBytes[0] == &byteValue[0] {
		t.Fatalf("byte attribute was not detached: %#v", cloned[0].Value)
	}
	clonedIP, ok := cloned[1].Value.(net.IP)
	if !ok || &clonedIP[0] == &ipValue[0] {
		t.Fatalf("IP attribute was not detached: %#v", cloned[1].Value)
	}
	clonedOID, ok := cloned[2].Value.(asn1.ObjectIdentifier)
	if !ok || &clonedOID[0] == &oidValue[0] {
		t.Fatalf("OID attribute was not detached: %#v", cloned[2].Value)
	}
	clonedBits, ok := cloned[3].Value.(asn1.BitString)
	if !ok || &clonedBits.Bytes[0] == &bitStringValue.Bytes[0] {
		t.Fatalf("BitString attribute was not detached: %#v", cloned[3].Value)
	}
	clonedRaw, ok := cloned[4].Value.(asn1.RawValue)
	if !ok || &clonedRaw.Bytes[0] == &rawValue.Bytes[0] ||
		&clonedRaw.FullBytes[0] == &rawValue.FullBytes[0] {
		t.Fatalf("RawValue attribute was not detached: %#v", cloned[4].Value)
	}
	clonedRawPointer, ok := cloned[5].Value.(*asn1.RawValue)
	if !ok || clonedRawPointer == rawPointer ||
		&clonedRawPointer.Bytes[0] == &rawPointer.Bytes[0] ||
		&clonedRawPointer.FullBytes[0] == &rawPointer.FullBytes[0] {
		t.Fatalf("RawValue pointer attribute was not detached: %#v", cloned[5].Value)
	}
	clonedBigPointer, ok := cloned[6].Value.(*big.Int)
	if !ok || clonedBigPointer == bigPointer || clonedBigPointer.Cmp(bigPointer) != 0 {
		t.Fatalf("big.Int pointer attribute was not detached: %#v", cloned[6].Value)
	}
	clonedBigValue, ok := cloned[7].Value.(big.Int)
	if !ok || clonedBigValue.Cmp(&bigValue) != 0 {
		t.Fatalf("big.Int value attribute was not preserved: %#v", cloned[7].Value)
	}
	if cloned[8].Value != (*asn1.RawValue)(nil) ||
		cloned[9].Value != (*big.Int)(nil) {
		t.Fatalf("typed nil pointer attributes changed: %#v, %#v", cloned[8].Value, cloned[9].Value)
	}

	byteValue[0] = 99
	ipValue[0] = 99
	oidValue[0] = 9
	bitStringValue.Bytes[0] = 99
	rawValue.Bytes[0] = 99
	rawValue.FullBytes[0] = 99
	rawPointer.Bytes[0] = 99
	rawPointer.FullBytes[0] = 99
	bigPointer.SetInt64(999)
	bigValue.SetInt64(999)
	if !bytes.Equal(clonedBytes, []byte{1, 2, 3}) ||
		!bytes.Equal(clonedIP, []byte{192, 0, 2, 10}) ||
		!reflect.DeepEqual(clonedOID, asn1.ObjectIdentifier{1, 2, 840, 113549}) ||
		!bytes.Equal(clonedBits.Bytes, []byte{4, 5}) ||
		!bytes.Equal(clonedRaw.Bytes, []byte{6, 7}) ||
		!bytes.Equal(clonedRaw.FullBytes, []byte{8, 9}) ||
		!bytes.Equal(clonedRawPointer.Bytes, []byte{10, 11}) ||
		!bytes.Equal(clonedRawPointer.FullBytes, []byte{12, 13}) ||
		clonedBigPointer.Int64() != 123456 ||
		clonedBigValue.Int64() != 654321 {
		t.Fatal("a cloned mutable name attribute changed after source mutation")
	}
}


func TestCloneCertificateSnapshotFallsBackForInvalidRawDER(t *testing.T) {
	certificate := &x509.Certificate{
		Raw:          []byte{0x30, 0x03, 0x01, 0x01, 0xff},
		SerialNumber: big.NewInt(73),
		DNSNames:     []string{"synthetic.example"},
		Subject: pkix.Name{
			CommonName:   "synthetic subject",
			Organization: []string{"snapshot test"},
		},
	}
	cloned := cloneCertificateSnapshot(certificate)
	if cloned == nil {
		t.Fatal("cloneCertificateSnapshot returned nil")
	}
	if !bytes.Equal(cloned.Raw, certificate.Raw) ||
		cloned.SerialNumber == nil || cloned.SerialNumber.Int64() != 73 ||
		len(cloned.DNSNames) != 1 || cloned.DNSNames[0] != "synthetic.example" ||
		cloned.Subject.CommonName != "synthetic subject" {
		t.Fatalf("invalid DER fallback lost synthetic certificate metadata: %#v", cloned)
	}
	if len(cloned.Raw) == 0 || &cloned.Raw[0] == &certificate.Raw[0] {
		t.Fatal("invalid DER fallback did not detach Raw bytes")
	}
	if cloned.SerialNumber == certificate.SerialNumber {
		t.Fatal("invalid DER fallback did not detach serial number")
	}
	certificate.Raw[0] = 0
	certificate.SerialNumber.SetInt64(99)
	certificate.DNSNames[0] = "mutated.example"
	certificate.Subject.Organization[0] = "mutated"
	if cloned.Raw[0] != 0x30 || cloned.SerialNumber.Int64() != 73 ||
		cloned.DNSNames[0] != "synthetic.example" ||
		cloned.Subject.Organization[0] != "snapshot test" {
		t.Fatalf("fallback snapshot changed after source mutation: %#v", cloned)
	}
}


func TestCloneCertificateSnapshotDropsMutableCustomECDSACurve(t *testing.T) {
	curve := &mutableSyntheticCurve{
		Curve:  elliptic.P256(),
		marker: []byte{1, 2, 3},
	}
	source := &ecdsa.PublicKey{
		Curve: curve,
		X:     big.NewInt(10),
		Y:     big.NewInt(20),
	}
	cloned := cloneCertificateSnapshot(&x509.Certificate{PublicKey: source})
	if cloned == nil {
		t.Fatal("cloneCertificateSnapshot returned nil")
	}
	if cloned.PublicKey != nil {
		t.Fatalf("custom mutable ECDSA curve must not be retained: %#v", cloned.PublicKey)
	}
	curve.marker[0] = 99
	if source.Curve.(*mutableSyntheticCurve).marker[0] != 99 {
		t.Fatal("test setup failed to mutate custom curve state")
	}
}

type mutableSyntheticCurve struct {
	elliptic.Curve
	marker []byte
}


func TestCloneCertificateSnapshotDropsUnsupportedPublicKey(t *testing.T) {
	key := &mutableSyntheticPublicKey{value: []byte{1, 2, 3}}
	cloned := cloneCertificateSnapshot(&x509.Certificate{PublicKey: key})
	if cloned == nil {
		t.Fatal("cloneCertificateSnapshot returned nil")
	}
	if cloned.PublicKey != nil {
		t.Fatalf("unsupported mutable public key must not be retained: %#v", cloned.PublicKey)
	}
	key.value[0] = 9
	if cloned.PublicKey != nil {
		t.Fatal("snapshot unexpectedly retained unsupported public key after source mutation")
	}
}

// TestCloneResourceResponsePreservesTransferEncodingSliceShape verifies that
// HTTP response snapshots retain nil-versus-empty transfer-encoding metadata.
func TestCloneResourceResponsePreservesTransferEncodingSliceShape(t *testing.T) {
	tests := []struct {
		name string
		input []string
		wantNil bool
	}{
		{name: "nil", input: nil, wantNil: true},
		{name: "empty", input: []string{}, wantNil: false},
		{name: "populated", input: []string{"chunked", "identity"}, wantNil: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			source := &ResourceResponse{Response: &http.Response{
				TransferEncoding: tt.input,
			}}
			cloned := cloneResourceResponse(source)
			if cloned == nil || cloned.Response == nil {
				t.Fatal("cloneResourceResponse did not retain HTTP response")
			}
			got := cloned.Response.TransferEncoding
			if (got == nil) != tt.wantNil {
				t.Fatalf("TransferEncoding nil shape = %t, want %t (got %#v)", got == nil, tt.wantNil, got)
			}
			if len(got) != len(tt.input) {
				t.Fatalf("TransferEncoding = %#v, want %#v", got, tt.input)
			}
			if len(tt.input) > 0 {
				if &got[0] == &tt.input[0] {
					t.Fatal("TransferEncoding backing array is shared with source")
				}
				tt.input[0] = "mutated"
				if got[0] != "chunked" {
					t.Fatalf("cloned TransferEncoding changed after source mutation: %#v", got)
				}
			}
		})
	}
}

// TestCloneResourceResponsePreservesBodySliceShape verifies that the canonical
// resource body snapshot retains nil-versus-empty shape and owns populated bytes.
func TestCloneResourceResponsePreservesBodySliceShape(t *testing.T) {
	tests := []struct {
		name string
		input []byte
		wantNil bool
	}{
		{name: "nil", input: nil, wantNil: true},
		{name: "empty", input: []byte{}, wantNil: false},
		{name: "populated", input: []byte("resource body"), wantNil: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			source := &ResourceResponse{Body: tt.input}
			cloned := cloneResourceResponse(source)
			if cloned == nil {
				t.Fatal("cloneResourceResponse returned nil")
			}
			if (cloned.Body == nil) != tt.wantNil {
				t.Fatalf("Body nil shape = %t, want %t (got %#v)", cloned.Body == nil, tt.wantNil, cloned.Body)
			}
			if !bytes.Equal(cloned.Body, tt.input) {
				t.Fatalf("Body = %q, want %q", cloned.Body, tt.input)
			}
			if len(tt.input) > 0 {
				if &cloned.Body[0] == &tt.input[0] {
					t.Fatal("Body backing array is shared with source")
				}
				tt.input[0] = 'X'
				if string(cloned.Body) != "resource body" {
					t.Fatalf("cloned Body changed after source mutation: %q", cloned.Body)
				}
			}
		})
	}
}

func TestCloneHTTPHeaderPreservesNilAndEmptyValueSlices(t *testing.T) {
	if got := cloneHTTPHeader(nil); got != nil {
		t.Fatalf("nil Header cloned as non-nil: %#v", got)
	}
	if got := cloneHTTPHeader(http.Header{}); got == nil || len(got) != 0 {
		t.Fatalf("empty Header shape changed: %#v", got)
	}

	source := http.Header{
		"X-Nil":     nil,
		"X-Empty":   {},
		"X-Populated": {"first", "second"},
	}
	cloned := cloneHTTPHeader(source)
	if cloned == nil || len(cloned) != len(source) {
		t.Fatalf("Header map was not independently retained: %#v", cloned)
	}
	if cloned["X-Nil"] != nil {
		t.Fatalf("nil header value slice changed: %#v", cloned["X-Nil"])
	}
	if cloned["X-Empty"] == nil || len(cloned["X-Empty"]) != 0 {
		t.Fatalf("non-nil empty header value slice changed: %#v", cloned["X-Empty"])
	}
	if !reflect.DeepEqual(cloned["X-Populated"], []string{"first", "second"}) {
		t.Fatalf("populated header values changed: %#v", cloned["X-Populated"])
	}
	if &cloned["X-Populated"][0] == &source["X-Populated"][0] {
		t.Fatal("header value backing array is shared with source")
	}

	source["X-Populated"][0] = "mutated"
	source["X-Added"] = []string{"source only"}
	if cloned["X-Populated"][0] != "first" {
		t.Fatalf("cloned header value changed after source mutation: %#v", cloned["X-Populated"])
	}
	if _, ok := cloned["X-Added"]; ok {
		t.Fatal("cloned Header map changed after source mutation")
	}
}

func TestCloneRequestMetadataSnapshotPreservesSliceShapes(t *testing.T) {
	nilSnapshot := cloneRequestMetadataSnapshot(&http.Request{})
	if nilSnapshot == nil || nilSnapshot.TransferEncoding != nil || nilSnapshot.Form != nil || nilSnapshot.PostForm != nil {
		t.Fatalf("nil request metadata shape changed: %#v", nilSnapshot)
	}

	source := &http.Request{
		TransferEncoding: []string{},
		Form: url.Values{
			"nil":       nil,
			"empty":     {},
			"populated": {"first", "second"},
		},
		PostForm: url.Values{},
		Header: http.Header{
			"X-Nil":       nil,
			"X-Empty":     {},
			"X-Populated": {"header"},
		},
		Trailer: http.Header{
			"X-Nil":   nil,
			"X-Empty": {},
		},
	}
	cloned := cloneRequestMetadataSnapshot(source)
	if cloned == nil {
		t.Fatal("cloneRequestMetadataSnapshot returned nil")
	}
	if cloned.TransferEncoding == nil || len(cloned.TransferEncoding) != 0 {
		t.Fatalf("non-nil empty TransferEncoding changed: %#v", cloned.TransferEncoding)
	}
	if cloned.Form == nil || len(cloned.Form) != len(source.Form) {
		t.Fatalf("Form map shape changed: %#v", cloned.Form)
	}
	if cloned.Form["nil"] != nil {
		t.Fatalf("nil Form value changed: %#v", cloned.Form["nil"])
	}
	if cloned.Form["empty"] == nil || len(cloned.Form["empty"]) != 0 {
		t.Fatalf("empty Form value changed: %#v", cloned.Form["empty"])
	}
	if !reflect.DeepEqual(cloned.Form["populated"], []string{"first", "second"}) {
		t.Fatalf("populated Form value changed: %#v", cloned.Form["populated"])
	}
	if cloned.PostForm == nil || len(cloned.PostForm) != 0 {
		t.Fatalf("non-nil empty PostForm map changed: %#v", cloned.PostForm)
	}
	if cloned.Header["X-Nil"] != nil || cloned.Header["X-Empty"] == nil || len(cloned.Header["X-Empty"]) != 0 {
		t.Fatalf("request Header value shape changed: %#v", cloned.Header)
	}
	if !reflect.DeepEqual(cloned.Header["X-Populated"], []string{"header"}) {
		t.Fatalf("request Header values changed: %#v", cloned.Header["X-Populated"])
	}
	if cloned.Trailer["X-Nil"] != nil || cloned.Trailer["X-Empty"] == nil || len(cloned.Trailer["X-Empty"]) != 0 {
		t.Fatalf("request Trailer value shape changed: %#v", cloned.Trailer)
	}
	if &cloned.Header["X-Populated"][0] == &source.Header["X-Populated"][0] {
		t.Fatal("request Header value backing array is shared with source")
	}
	if &cloned.Form["populated"][0] == &source.Form["populated"][0] {
		t.Fatal("Form value backing array is shared with source")
	}

	source.TransferEncoding = append(source.TransferEncoding, "chunked")
	source.Form["populated"][0] = "mutated"
	source.Form["added"] = []string{"source only"}
	source.Header["X-Populated"][0] = "mutated"
	source.Header["X-Added"] = []string{"source only"}
	source.Trailer["X-Added"] = []string{"source only"}
	if len(cloned.TransferEncoding) != 0 {
		t.Fatalf("cloned TransferEncoding changed after source mutation: %#v", cloned.TransferEncoding)
	}
	if cloned.Form["populated"][0] != "first" {
		t.Fatalf("cloned Form changed after source mutation: %#v", cloned.Form)
	}
	if _, ok := cloned.Form["added"]; ok {
		t.Fatal("cloned Form map changed after source mutation")
	}
	if cloned.Header["X-Populated"][0] != "header" {
		t.Fatalf("cloned Header changed after source mutation: %#v", cloned.Header)
	}
	if _, ok := cloned.Header["X-Added"]; ok {
		t.Fatal("cloned Header map changed after source mutation")
	}
	if _, ok := cloned.Trailer["X-Added"]; ok {
		t.Fatal("cloned Trailer map changed after source mutation")
	}
}

func TestCloneMultipartFormPreservesFileCollectionShapes(t *testing.T) {
	if got := cloneMultipartForm(nil); got != nil {
		t.Fatalf("nil multipart form cloned as non-nil: %#v", got)
	}
	nilFileMap := cloneMultipartForm(&multipart.Form{})
	if nilFileMap == nil || nilFileMap.File != nil {
		t.Fatalf("nil File map shape changed: %#v", nilFileMap)
	}
	emptyFileMap := cloneMultipartForm(&multipart.Form{File: map[string][]*multipart.FileHeader{}})
	if emptyFileMap == nil || emptyFileMap.File == nil || len(emptyFileMap.File) != 0 {
		t.Fatalf("empty File map shape changed: %#v", emptyFileMap)
	}

	sourceHeader := textproto.MIMEHeader{
		"Content-Type": {"text/plain"},
	}
	source := &multipart.Form{
		Value: url.Values{"field": {"value"}},
		File: map[string][]*multipart.FileHeader{
			"nil-list":     nil,
			"empty-list":   {},
			"populated": {
				nil,
				{Filename: "sample.txt", Header: sourceHeader},
			},
		},
	}
	cloned := cloneMultipartForm(source)
	if cloned == nil || cloned.File == nil || len(cloned.File) != len(source.File) {
		t.Fatalf("File map was not retained: %#v", cloned)
	}
	if cloned.File["nil-list"] != nil {
		t.Fatalf("nil file list changed: %#v", cloned.File["nil-list"])
	}
	if cloned.File["empty-list"] == nil || len(cloned.File["empty-list"]) != 0 {
		t.Fatalf("empty file list changed: %#v", cloned.File["empty-list"])
	}
	files := cloned.File["populated"]
	if len(files) != 2 || files[0] != nil || files[1] == nil {
		t.Fatalf("file entry shape changed: %#v", files)
	}
	if files[1] == source.File["populated"][1] {
		t.Fatal("FileHeader pointer is shared with source")
	}
	if files[1].Filename != "sample.txt" || files[1].Header.Get("Content-Type") != "text/plain" {
		t.Fatalf("FileHeader metadata changed: %#v", files[1])
	}
	files[1].Header.Set("Content-Type", "application/octet-stream")
	files[1].Filename = "changed.txt"
	source.File["populated"][1].Header.Set("X-Source", "changed")
	source.File["new-list"] = []*multipart.FileHeader{{Filename: "source-only"}}
	if source.File["populated"][1].Header.Get("Content-Type") != "text/plain" {
		t.Fatal("cloned FileHeader header mutation affected source")
	}
	if files[1].Filename != "changed.txt" {
		t.Fatalf("cloned FileHeader filename changed unexpectedly: %q", files[1].Filename)
	}
	if source.File["populated"][1].Filename != "sample.txt" {
		t.Fatalf("source FileHeader filename changed with clone: %q", source.File["populated"][1].Filename)
	}
	if _, ok := cloned.File["new-list"]; ok {
		t.Fatal("cloned File map changed after source mutation")
	}
}

func TestCloneResourceRequestPreservesCollectionShapes(t *testing.T) {
	nilRequest := cloneResourceRequest(ResourceRequest{})
	if nilRequest.Header != nil || nilRequest.nodes != nil {
		t.Fatalf("nil request collection shape changed: %#v", nilRequest)
	}

	emptyRequest := cloneResourceRequest(ResourceRequest{
		Header: http.Header{},
		nodes:  []*xhtml.Node{},
	})
	if emptyRequest.Header == nil || len(emptyRequest.Header) != 0 {
		t.Fatalf("empty Header map shape changed: %#v", emptyRequest.Header)
	}
	if emptyRequest.nodes == nil || len(emptyRequest.nodes) != 0 {
		t.Fatalf("empty node slice shape changed: %#v", emptyRequest.nodes)
	}

	node := &xhtml.Node{Type: xhtml.ElementNode, Data: "div"}
	source := ResourceRequest{
		URL: &url.URL{Scheme: "https", Host: "example.test", Path: "/resource"},
		Header: http.Header{
			"X-Nil":       nil,
			"X-Empty":     {},
			"X-Populated": {"before"},
		},
		nodes: []*xhtml.Node{node},
	}
	cloned := cloneResourceRequest(source)
	if cloned.URL == source.URL || cloned.URL.String() != source.URL.String() {
		t.Fatalf("URL was not independently cloned: %#v", cloned.URL)
	}
	if cloned.Header["X-Nil"] != nil || cloned.Header["X-Empty"] == nil || len(cloned.Header["X-Empty"]) != 0 {
		t.Fatalf("Header value shape changed: %#v", cloned.Header)
	}
	if !reflect.DeepEqual(cloned.Header["X-Populated"], []string{"before"}) {
		t.Fatalf("Header values changed: %#v", cloned.Header["X-Populated"])
	}
	if &cloned.Header["X-Populated"][0] == &source.Header["X-Populated"][0] {
		t.Fatal("Header backing array is shared with source")
	}
	if len(cloned.nodes) != 1 || cloned.nodes[0] != node {
		t.Fatalf("internal node references were not retained: %#v", cloned.nodes)
	}
	if &cloned.nodes[0] == &source.nodes[0] {
		t.Fatal("node slice backing array is shared with source")
	}

	source.Header["X-Populated"][0] = "after"
	source.Header["X-Added"] = []string{"source only"}
	source.nodes[0] = &xhtml.Node{Type: xhtml.ElementNode, Data: "span"}
	source.URL.Path = "/changed"
	if cloned.Header["X-Populated"][0] != "before" {
		t.Fatalf("cloned Header changed after source mutation: %#v", cloned.Header)
	}
	if _, ok := cloned.Header["X-Added"]; ok {
		t.Fatal("cloned Header map changed after source mutation")
	}
	if cloned.nodes[0] != node {
		t.Fatal("cloned node slice changed after source mutation")
	}
	if cloned.URL.Path != "/resource" {
		t.Fatalf("cloned URL changed after source mutation: %q", cloned.URL.Path)
	}
}

func TestCloneResourceResponsePreservesHeaderShapes(t *testing.T) {
	nilSource := &ResourceResponse{}
	nilClone := cloneResourceResponse(nilSource)
	if nilClone.Header != nil {
		t.Fatalf("nil Header changed: %#v", nilClone.Header)
	}

	emptySource := &ResourceResponse{Header: http.Header{}}
	emptyClone := cloneResourceResponse(emptySource)
	if emptyClone.Header == nil || len(emptyClone.Header) != 0 {
		t.Fatalf("empty Header map changed: %#v", emptyClone.Header)
	}

	source := &ResourceResponse{Header: http.Header{
		"X-Nil":       nil,
		"X-Empty":     {},
		"X-Populated": {"before"},
	}}
	cloned := cloneResourceResponse(source)
	if cloned.Header["X-Nil"] != nil || cloned.Header["X-Empty"] == nil || len(cloned.Header["X-Empty"]) != 0 {
		t.Fatalf("Header value shape changed: %#v", cloned.Header)
	}
	if !reflect.DeepEqual(cloned.Header["X-Populated"], []string{"before"}) {
		t.Fatalf("Header values changed: %#v", cloned.Header["X-Populated"])
	}
	if &cloned.Header["X-Populated"][0] == &source.Header["X-Populated"][0] {
		t.Fatal("Header backing array is shared with source")
	}
	source.Header["X-Populated"][0] = "after"
	source.Header["X-Added"] = []string{"source only"}
	if cloned.Header["X-Populated"][0] != "before" {
		t.Fatalf("cloned Header changed after source mutation: %#v", cloned.Header)
	}
	if _, ok := cloned.Header["X-Added"]; ok {
		t.Fatal("cloned Header map changed after source mutation")
	}
}

func TestCloneResourceResponsePreservesHTTPResponseHeaderShapes(t *testing.T) {
	// Header and Trailer maps preserve nil versus explicitly empty shape.
	nilMaps := cloneResourceResponse(&ResourceResponse{Response: &http.Response{}})
	if nilMaps.Response.Header != nil || nilMaps.Response.Trailer != nil {
		t.Fatalf("nil nested maps changed: Header=%#v Trailer=%#v", nilMaps.Response.Header, nilMaps.Response.Trailer)
	}
	emptyMaps := cloneResourceResponse(&ResourceResponse{Response: &http.Response{
		Header: http.Header{}, Trailer: http.Header{},
	}})
	if emptyMaps.Response.Header == nil || len(emptyMaps.Response.Header) != 0 {
		t.Fatalf("empty response Header map changed: %#v", emptyMaps.Response.Header)
	}
	if emptyMaps.Response.Trailer == nil || len(emptyMaps.Response.Trailer) != 0 {
		t.Fatalf("empty response Trailer map changed: %#v", emptyMaps.Response.Trailer)
	}

	source := &ResourceResponse{Response: &http.Response{
		Header: http.Header{
			"X-Nil":       nil,
			"X-Empty":     {},
			"X-Populated": {"header-before"},
		},
		Trailer: http.Header{
			"X-Nil":       nil,
			"X-Empty":     {},
			"X-Populated": {"trailer-before"},
		},
	}}
	cloned := cloneResourceResponse(source)
	if cloned.Response.Header["X-Nil"] != nil ||
		cloned.Response.Header["X-Empty"] == nil || len(cloned.Response.Header["X-Empty"]) != 0 {
		t.Fatalf("response Header value shape changed: %#v", cloned.Response.Header)
	}
	if cloned.Response.Trailer["X-Nil"] != nil ||
		cloned.Response.Trailer["X-Empty"] == nil || len(cloned.Response.Trailer["X-Empty"]) != 0 {
		t.Fatalf("response Trailer value shape changed: %#v", cloned.Response.Trailer)
	}
	if &cloned.Response.Header["X-Populated"][0] == &source.Response.Header["X-Populated"][0] {
		t.Fatal("response Header backing array is shared with source")
	}
	if &cloned.Response.Trailer["X-Populated"][0] == &source.Response.Trailer["X-Populated"][0] {
		t.Fatal("response Trailer backing array is shared with source")
	}
	source.Response.Header["X-Populated"][0] = "header-after"
	source.Response.Trailer["X-Populated"][0] = "trailer-after"
	if cloned.Response.Header["X-Populated"][0] != "header-before" {
		t.Fatalf("cloned response Header changed after source mutation: %#v", cloned.Response.Header)
	}
	if cloned.Response.Trailer["X-Populated"][0] != "trailer-before" {
		t.Fatalf("cloned response Trailer changed after source mutation: %#v", cloned.Response.Trailer)
	}
}

func TestCloneResourceResponseDetachesNestedRequestMetadata(t *testing.T) {
	requestURL, err := url.Parse("https://example.test/request?source=original")
	if err != nil {
		t.Fatal(err)
	}
	sourceRequest := &http.Request{
		Method: http.MethodPost,
		URL: requestURL,
		Host: "virtual.example",
		Header: http.Header{"X-Request": {"before"}},
		Trailer: http.Header{"X-Trailer": {"before"}},
		TransferEncoding: []string{"chunked"},
		Form: url.Values{"form": {"before"}},
		PostForm: url.Values{"post": {"before"}},
	}
	source := &ResourceResponse{
		Response: &http.Response{Request: sourceRequest},
	}

	cloned := cloneResourceResponse(source)
	if cloned == nil || cloned.Response == nil || cloned.Response.Request == nil {
		t.Fatal("cloned response is missing its nested Request")
	}
	got := cloned.Response.Request
	if got == sourceRequest {
		t.Fatal("nested Request pointer is shared with source")
	}
	if got.URL == requestURL || got.URL.String() != requestURL.String() {
		t.Fatalf("nested Request URL = %p %v, want detached copy of %v", got.URL, got.URL, requestURL)
	}
	if got.Method != sourceRequest.Method || got.Host != sourceRequest.Host {
		t.Fatalf("nested Request scalar metadata changed: Method=%q Host=%q", got.Method, got.Host)
	}
	if !reflect.DeepEqual(got.TransferEncoding, sourceRequest.TransferEncoding) {
		t.Fatalf("nested Request TransferEncoding = %#v, want %#v", got.TransferEncoding, sourceRequest.TransferEncoding)
	}

	got.Header.Set("X-Request", "after")
	got.Trailer.Set("X-Trailer", "after")
	got.TransferEncoding[0] = "identity"
	got.Form.Set("form", "after")
	got.PostForm.Set("post", "after")
	got.URL.Path = "/changed"

	if sourceRequest.Header.Get("X-Request") != "before" ||
		sourceRequest.Trailer.Get("X-Trailer") != "before" {
		t.Fatal("nested Request header mutation changed source")
	}
	if sourceRequest.TransferEncoding[0] != "chunked" ||
		sourceRequest.Form.Get("form") != "before" ||
		sourceRequest.PostForm.Get("post") != "before" {
		t.Fatal("nested Request collection mutation changed source")
	}
	if sourceRequest.URL.Path != "/request" {
		t.Fatalf("nested Request URL mutation changed source: %q", sourceRequest.URL.Path)
	}
}



func TestCloneResourceResponseDetachesNestedRequestBody(t *testing.T) {
	const payload = "nested response request body"
	sourceRequest := &http.Request{
		Body: io.NopCloser(bytes.NewBufferString(payload)),
		GetBody: func() (io.ReadCloser, error) {
			return io.NopCloser(bytes.NewBufferString(payload)), nil
		},
	}
	cloned := cloneResourceResponse(&ResourceResponse{
		Response: &http.Response{Request: sourceRequest},
	})
	if cloned == nil || cloned.Response == nil || cloned.Response.Request == nil {
		t.Fatal("cloned response is missing its nested Request")
	}
	gotRequest := cloned.Response.Request
	if gotRequest.Body == nil || gotRequest.Body == sourceRequest.Body {
		t.Fatal("nested Request snapshot must own an independent replayable Body")
	}
	gotBody, err := io.ReadAll(gotRequest.Body)
	if err != nil {
		t.Fatalf("read cloned nested Request Body: %v", err)
	}
	if string(gotBody) != payload {
		t.Fatalf("cloned nested Request Body = %q, want %q", gotBody, payload)
	}
	sourceBody, err := io.ReadAll(sourceRequest.Body)
	if err != nil {
		t.Fatalf("read source nested Request Body: %v", err)
	}
	if string(sourceBody) != payload {
		t.Fatalf("source nested Request Body = %q, want %q", sourceBody, payload)
	}
}


func TestCloneResourceResponsePreservesSharedRequestSnapshotIdentity(t *testing.T) {
	const payload = "shared response request body"
	getBodyCalls := 0
	sourceRequest := &http.Request{
		Body: io.NopCloser(bytes.NewBufferString(payload)),
		GetBody: func() (io.ReadCloser, error) {
			getBodyCalls++
			return io.NopCloser(bytes.NewBufferString(payload)), nil
		},
	}
	redirectResponse := &http.Response{Request: sourceRequest}
	rootResponse := &http.Response{Request: sourceRequest}
	sourceRequest.Response = redirectResponse

	cloned := cloneResourceResponse(&ResourceResponse{Response: rootResponse})
	if cloned == nil || cloned.Response == nil || cloned.Response.Request == nil {
		t.Fatal("cloned response is missing its Request snapshot")
	}
	snapshotRequest := cloned.Response.Request
	if snapshotRequest.Response == nil || snapshotRequest.Response.Request != snapshotRequest {
		t.Fatal("shared Request references must preserve snapshot pointer identity")
	}
	if getBodyCalls != 1 {
		t.Fatalf("GetBody called %d times, want exactly once for the shared Request", getBodyCalls)
	}
	if snapshotRequest.Body == nil || snapshotRequest.Body == sourceRequest.Body {
		t.Fatal("shared Request snapshot must own an independent Body")
	}
	body, err := io.ReadAll(snapshotRequest.Body)
	if err != nil {
		t.Fatalf("read snapshot Request Body: %v", err)
	}
	if string(body) != payload {
		t.Fatalf("snapshot Request Body = %q, want %q", body, payload)
	}
	sourceBody, err := io.ReadAll(sourceRequest.Body)
	if err != nil {
		t.Fatalf("read source Request Body: %v", err)
	}
	if string(sourceBody) != payload {
		t.Fatalf("source Request Body = %q, want %q", sourceBody, payload)
	}
}

func TestCloneResourceResponsePreservesNestedRequestBodyWhenGetBodyFails(t *testing.T) {
	const payload = "non-replayable nested request body"
	sourceBody := io.NopCloser(bytes.NewBufferString(payload))
	sourceRequest := &http.Request{
		Body: sourceBody,
		GetBody: func() (io.ReadCloser, error) {
			return nil, errors.New("body cannot be replayed")
		},
	}
	cloned := cloneResourceResponse(&ResourceResponse{
		Response: &http.Response{Request: sourceRequest},
	})
	if cloned == nil || cloned.Response == nil || cloned.Response.Request == nil {
		t.Fatal("cloned response is missing its nested Request")
	}
	if cloned.Response.Request.Body != sourceBody {
		t.Fatal("non-replayable nested Request Body should retain the documented shallow-copy behavior")
	}
	got, err := io.ReadAll(sourceBody)
	if err != nil {
		t.Fatalf("read source nested Request Body: %v", err)
	}
	if string(got) != payload {
		t.Fatalf("source nested Request Body = %q, want %q", got, payload)
	}
}


func TestCloneResourceResponsePreservesNestedMultipartFileHeaderBackingStore(t *testing.T) {
	const payload = "multipart file snapshot payload"
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile("upload", "sample.txt")
	if err != nil {
		t.Fatalf("create multipart file part: %v", err)
	}
	if _, err := io.WriteString(part, payload); err != nil {
		t.Fatalf("write multipart file part: %v", err)
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("close multipart writer: %v", err)
	}
	request := httptest.NewRequest(http.MethodPost, "https://example.test/upload", bytes.NewReader(body.Bytes()))
	request.Header.Set("Content-Type", writer.FormDataContentType())
	if err := request.ParseMultipartForm(1); err != nil {
		t.Fatalf("parse multipart request: %v", err)
	}
	defer request.MultipartForm.RemoveAll()
	sourceFile := request.MultipartForm.File["upload"][0]
	cloned := cloneResourceResponse(&ResourceResponse{
		Response: &http.Response{Request: request},
	})
	if cloned == nil || cloned.Response == nil || cloned.Response.Request == nil ||
		cloned.Response.Request.MultipartForm == nil {
		t.Fatal("cloned response is missing nested MultipartForm")
	}
	clonedFile := cloned.Response.Request.MultipartForm.File["upload"][0]
	if clonedFile == nil || clonedFile == sourceFile {
		t.Fatal("cloned MultipartForm must contain a detached FileHeader")
	}
	clonedHandle, err := clonedFile.Open()
	if err != nil {
		t.Fatalf("open cloned FileHeader: %v", err)
	}
	clonedPayload, err := io.ReadAll(clonedHandle)
	if err != nil {
		clonedHandle.Close()
		t.Fatalf("read cloned FileHeader: %v", err)
	}
	if err := clonedHandle.Close(); err != nil {
		t.Fatalf("close cloned FileHeader: %v", err)
	}
	if string(clonedPayload) != payload {
		t.Fatalf("cloned multipart file content = %q, want %q", clonedPayload, payload)
	}
	sourceHandle, err := sourceFile.Open()
	if err != nil {
		t.Fatalf("open source FileHeader after closing clone: %v", err)
	}
	sourcePayload, err := io.ReadAll(sourceHandle)
	if err != nil {
		sourceHandle.Close()
		t.Fatalf("read source FileHeader: %v", err)
	}
	if err := sourceHandle.Close(); err != nil {
		t.Fatalf("close source FileHeader: %v", err)
	}
	if string(sourcePayload) != payload {
		t.Fatalf("source multipart file content = %q, want %q", sourcePayload, payload)
	}
}

func TestCloneResourceResponsePreservesNestedRequestNilAndEmptyShapes(t *testing.T) {
	nilRequest := cloneResourceResponse(&ResourceResponse{
		Response: &http.Response{Request: nil},
	})
	if nilRequest == nil || nilRequest.Response == nil || nilRequest.Response.Request != nil {
		t.Fatalf("nil nested Request shape changed: %#v", nilRequest)
	}

	sourceRequest := &http.Request{
		URL: nil,
		Header: make(http.Header),
		Trailer: make(http.Header),
		TransferEncoding: []string{},
		Form: url.Values{},
		PostForm: url.Values{},
		MultipartForm: &multipart.Form{
			Value: url.Values{},
			File: map[string][]*multipart.FileHeader{},
		},
	}
	cloned := cloneResourceResponse(&ResourceResponse{
		Response: &http.Response{Request: sourceRequest},
	})
	if cloned == nil || cloned.Response == nil || cloned.Response.Request == nil {
		t.Fatal("non-nil nested Request was lost")
	}
	got := cloned.Response.Request
	if got.URL != nil {
		t.Fatalf("nil nested Request URL became non-nil: %#v", got.URL)
	}
	if got.Header == nil || len(got.Header) != 0 {
		t.Fatalf("empty nested Request Header shape changed: %#v", got.Header)
	}
	if got.Trailer == nil || len(got.Trailer) != 0 {
		t.Fatalf("empty nested Request Trailer shape changed: %#v", got.Trailer)
	}
	if got.TransferEncoding == nil || len(got.TransferEncoding) != 0 {
		t.Fatalf("empty nested Request TransferEncoding shape changed: %#v", got.TransferEncoding)
	}
	if got.Form == nil || len(got.Form) != 0 {
		t.Fatalf("empty nested Request Form shape changed: %#v", got.Form)
	}
	if got.PostForm == nil || len(got.PostForm) != 0 {
		t.Fatalf("empty nested Request PostForm shape changed: %#v", got.PostForm)
	}
	if got.MultipartForm == nil || got.MultipartForm.Value == nil || len(got.MultipartForm.Value) != 0 {
		t.Fatalf("empty nested MultipartForm Value shape changed: %#v", got.MultipartForm)
	}
	if got.MultipartForm.File == nil || len(got.MultipartForm.File) != 0 {
		t.Fatalf("empty nested MultipartForm File shape changed: %#v", got.MultipartForm)
	}
	if got.MultipartForm == sourceRequest.MultipartForm {
		t.Fatal("nested MultipartForm pointer is shared with source")
	}
	got.Header["X-Clone-Only"] = []string{"clone"}
	got.Trailer["X-Clone-Only"] = []string{"clone"}
	got.Form["clone-only"] = []string{"clone"}
	got.PostForm["clone-only"] = []string{"clone"}
	got.MultipartForm.Value["clone-only"] = []string{"clone"}
	got.MultipartForm.File["clone-only"] = []*multipart.FileHeader{}
	if _, ok := sourceRequest.Header["X-Clone-Only"]; ok {
		t.Fatal("cloned Header mutation changed source")
	}
	if _, ok := sourceRequest.Trailer["X-Clone-Only"]; ok {
		t.Fatal("cloned Trailer mutation changed source")
	}
	if _, ok := sourceRequest.Form["clone-only"]; ok {
		t.Fatal("cloned Form mutation changed source")
	}
	if _, ok := sourceRequest.PostForm["clone-only"]; ok {
		t.Fatal("cloned PostForm mutation changed source")
	}
	if _, ok := sourceRequest.MultipartForm.Value["clone-only"]; ok {
		t.Fatal("cloned MultipartForm Value mutation changed source")
	}
	if _, ok := sourceRequest.MultipartForm.File["clone-only"]; ok {
		t.Fatal("cloned MultipartForm File mutation changed source")
	}
}

func TestCloneResourceResponseDetachesNestedRequestMultipartForm(t *testing.T) {
	sourceFileHeader := &multipart.FileHeader{
		Filename: "source.txt",
		Header: textproto.MIMEHeader{
			"Content-Type": {"text/plain"},
			"X-File":       {"source"},
		},
		Size: 12,
	}
	sourceRequest := &http.Request{
		MultipartForm: &multipart.Form{
			Value: url.Values{"field": {"source-value"}},
			File: map[string][]*multipart.FileHeader{
				"upload": {sourceFileHeader},
			},
		},
	}
	cloned := cloneResourceResponse(&ResourceResponse{
		Response: &http.Response{Request: sourceRequest},
	})
	if cloned == nil || cloned.Response == nil || cloned.Response.Request == nil ||
		cloned.Response.Request.MultipartForm == nil {
		t.Fatal("nested Request MultipartForm was not cloned")
	}
	gotForm := cloned.Response.Request.MultipartForm
	if gotForm == sourceRequest.MultipartForm {
		t.Fatal("nested MultipartForm pointer is shared with source")
	}
	if !reflect.DeepEqual(gotForm.Value, sourceRequest.MultipartForm.Value) {
		t.Fatalf("MultipartForm Value = %#v, want %#v", gotForm.Value, sourceRequest.MultipartForm.Value)
	}
	gotFiles := gotForm.File["upload"]
	sourceFiles := sourceRequest.MultipartForm.File["upload"]
	if len(gotFiles) != 1 || gotFiles[0] == nil {
		t.Fatalf("cloned upload entries = %#v, want one FileHeader", gotFiles)
	}
	if &gotFiles[0] == &sourceFiles[0] {
		t.Fatal("nested MultipartForm File slice backing array is shared with source")
	}
	gotFile := gotFiles[0]
	gotFiles[0] = &multipart.FileHeader{Filename: "clone-only.txt"}
	if sourceFiles[0] != sourceFileHeader {
		t.Fatal("cloned MultipartForm File slice mutation changed source")
	}
	gotFiles[0] = gotFile
	gotForm.File["clone-only"] = []*multipart.FileHeader{}
	if _, ok := sourceRequest.MultipartForm.File["clone-only"]; ok {
		t.Fatal("cloned MultipartForm File map mutation changed source")
	}
	if gotFile == sourceFileHeader {
		t.Fatal("nested FileHeader pointer is shared with source")
	}
	if gotFile.Filename != sourceFileHeader.Filename || gotFile.Size != sourceFileHeader.Size ||
		!reflect.DeepEqual(gotFile.Header, sourceFileHeader.Header) {
		t.Fatalf("cloned FileHeader metadata = %#v, want %#v", gotFile, sourceFileHeader)
	}
	if &gotForm.Value["field"][0] == &sourceRequest.MultipartForm.Value["field"][0] {
		t.Fatal("nested MultipartForm Value backing array is shared with source")
	}
	if &gotFile.Header["Content-Type"][0] == &sourceFileHeader.Header["Content-Type"][0] {
		t.Fatal("nested FileHeader Header backing array is shared with source")
	}

	gotForm.Value["field"] = []string{"clone-value"}
	gotFile.Filename = "clone.txt"
	gotFile.Header.Set("Content-Type", "application/octet-stream")
	gotFile.Header.Set("X-Clone", "clone-only")
	if got := sourceRequest.MultipartForm.Value["field"]; len(got) != 1 || got[0] != "source-value" {
		t.Fatal("cloned MultipartForm Value mutation changed source")
	}
	if sourceFileHeader.Filename != "source.txt" {
		t.Fatalf("cloned FileHeader filename mutation changed source: %q", sourceFileHeader.Filename)
	}
	if sourceFileHeader.Header.Get("Content-Type") != "text/plain" {
		t.Fatalf("cloned FileHeader Header mutation changed source: %#v", sourceFileHeader.Header)
	}
	if sourceFileHeader.Header.Get("X-Clone") != "" {
		t.Fatal("cloned FileHeader Header map mutation changed source")
	}
}


func TestFetchResourceBatchSkipsConcurrencyNegotiationWhenAlreadyCanceled(t *testing.T) {
	base, err := url.Parse("https://example.test")
	if err != nil {
		t.Fatal(err)
	}
	fetcher := &concurrentScriptTestFetcher{
		bodies: map[string][]byte{
			"/first.png":  []byte("first"),
			"/second.png": []byte("second"),
		},
	}
	requests := []ResourceRequest{
		{URL: &url.URL{Scheme: base.Scheme, Host: base.Host, Path: "/first.png"}, Kind: ResourceKindImage},
		{URL: &url.URL{Scheme: base.Scheme, Host: base.Host, Path: "/second.png"}, Kind: ResourceKindImage},
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	results := fetchResourceBatch(ctx, fetcher, requests, 1024, NewResourceBudget(1024))
	if len(results) != len(requests) {
		t.Fatalf("result count = %d, want %d", len(results), len(requests))
	}
	for i, result := range results {
		if !errors.Is(result.err, context.Canceled) {
			t.Errorf("result %d error = %v, want context.Canceled", i, result.err)
		}
		if result.response != nil {
			t.Errorf("result %d response = %#v, want nil", i, result.response)
		}
	}
	fetcher.mu.Lock()
	defer fetcher.mu.Unlock()
	if fetcher.supportsCalls != 0 {
		t.Errorf("concurrent-fetch capability checks = %d, want 0", fetcher.supportsCalls)
	}
	if len(fetcher.fetchStartedPaths) != 0 || fetcher.active != 0 {
		t.Errorf("fetches started = %v, active = %d; want no fetches", fetcher.fetchStartedPaths, fetcher.active)
	}
}


func TestHTTPResourceLoaderSkipsTransportWhenAlreadyCanceled(t *testing.T) {
	requestURL, err := url.Parse("https://example.test/pre-canceled")
	if err != nil {
		t.Fatal(err)
	}
	transportCalls := 0
	loader := &HTTPResourceLoader{Client: &http.Client{
		Transport: resourceRoundTripperFunc(func(request *http.Request) (*http.Response, error) {
			transportCalls++
			return nil, errors.New("transport must not be called")
		}),
	}}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	response, fetchErr := loader.Fetch(ctx, ResourceRequest{URL: requestURL, Kind: ResourceKindMedia}, 1024, NewResourceBudget(1024))
	if !errors.Is(fetchErr, context.Canceled) {
		t.Fatalf("fetch error = %v, want context.Canceled", fetchErr)
	}
	if response != nil {
		t.Fatalf("fetch response = %#v, want nil", response)
	}
	if transportCalls != 0 {
		t.Fatalf("RoundTrip calls = %d, want 0 for an already-canceled context", transportCalls)
	}
}


func TestHTTPResourceLoaderPrefersCancellationOverTransportFailure(t *testing.T) {
	requestURL, err := url.Parse("https://example.test/cancel-during-roundtrip")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	transportErr := errors.New("transport failed after cancellation")
	loader := &HTTPResourceLoader{Client: &http.Client{
		Transport: resourceRoundTripperFunc(func(request *http.Request) (*http.Response, error) {
			cancel()
			return nil, transportErr
		}),
	}}

	response, fetchErr := loader.Fetch(ctx, ResourceRequest{URL: requestURL, Kind: ResourceKindMedia}, 1024, NewResourceBudget(1024))
	if !errors.Is(fetchErr, context.Canceled) {
		t.Fatalf("fetch error = %v, want context.Canceled (transport error: %v)", fetchErr, transportErr)
	}
	if errors.Is(fetchErr, transportErr) {
		t.Fatalf("fetch error = %v, unexpectedly preserves transport error over cancellation", fetchErr)
	}
	if response != nil {
		t.Fatalf("fetch response = %#v, want nil", response)
	}
}


func TestHTTPResourceLoaderClosesResponseWhenTransportCancelsBeforeReturning(t *testing.T) {
	requestURL, err := url.Parse("https://example.test/cancel-with-response")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	body := &closeTrackingResourceBody{Reader: bytes.NewReader([]byte("unread response body"))}
	client := &http.Client{Transport: resourceRoundTripperFunc(func(request *http.Request) (*http.Response, error) {
		cancel()
		return &http.Response{
			StatusCode: http.StatusOK,
			Header: make(http.Header),
			Body: body,
			Request: request,
		}, nil
	})}
	loader := &HTTPResourceLoader{Client: client}
	budget := NewResourceBudget(128)

	response, fetchErr := loader.Fetch(ctx, ResourceRequest{URL: requestURL, Kind: ResourceKindMedia}, 128, budget)
	if !errors.Is(fetchErr, context.Canceled) {
		t.Fatalf("fetch error = %v, want context.Canceled", fetchErr)
	}
	if response != nil {
		t.Fatalf("fetch response = %#v, want nil after transport-time cancellation", response)
	}
	if body.closeCalls != 1 {
		t.Fatalf("response body Close calls = %d, want 1", body.closeCalls)
	}
	if got := budget.Used(); got != 0 {
		t.Fatalf("resource budget used = %d, want 0 because response body was never read", got)
	}
}


type zeroProgressResourceBody struct { closeCalls int }

func (*zeroProgressResourceBody) Read([]byte) (int, error) { return 0, nil }

func (body *zeroProgressResourceBody) Close() error {
	body.closeCalls++
	return nil
}

func TestHTTPResourceLoaderStopsOnZeroProgressResponseBody(t *testing.T) {
	requestURL, err := url.Parse("https://example.test/zero-progress")
	if err != nil {
		t.Fatal(err)
	}
	body := &zeroProgressResourceBody{}
	loader := &HTTPResourceLoader{Client: &http.Client{
		Transport: resourceRoundTripperFunc(func(request *http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode: http.StatusOK,
				Header: make(http.Header),
				Body: body,
				Request: request,
			}, nil
		}),
	}}

	budget := NewResourceBudget(128)
	response, fetchErr := loader.Fetch(context.Background(), ResourceRequest{URL: requestURL, Kind: ResourceKindMedia}, 128, budget)
	if !errors.Is(fetchErr, io.ErrNoProgress) {
		t.Fatalf("fetch error = %v, want io.ErrNoProgress", fetchErr)
	}
	if response != nil {
		t.Fatalf("fetch response = %#v, want nil", response)
	}
	if body.closeCalls != 1 {
		t.Fatalf("response body Close calls = %d, want 1", body.closeCalls)
	}
	if got := budget.Used(); got != 0 {
		t.Fatalf("resource budget used = %d, want 0", got)
	}
}


func TestNavigateFetchesOnlySelectedMediaSourceCandidates(t *testing.T) {
	var firstHits, alternativeHits, explicitHits, suppressedHits atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/index.html":
			_, _ = w.Write([]byte(`<html><body>
<audio><source src="/first.ogg"><source src="/alternative.mp3"></audio>
<video src="/explicit.mp4"><source src="/suppressed.webm"></video>
</body></html>`))
		case "/first.ogg":
			firstHits.Add(1)
			_, _ = w.Write([]byte("first"))
		case "/alternative.mp3":
			alternativeHits.Add(1)
			_, _ = w.Write([]byte("alternative"))
		case "/explicit.mp4":
			explicitHits.Add(1)
			_, _ = w.Write([]byte("explicit"))
		case "/suppressed.webm":
			suppressedHits.Add(1)
			_, _ = w.Write([]byte("suppressed"))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	page := newInitializedPipelineTestPage(t, server.Client(), "media-source-selection-pipeline-test")
	if err := page.Navigate(context.Background(), server.URL+"/index.html"); err != nil {
		t.Fatalf("Navigate: %v", err)
	}
	for _, tc := range []struct {
		name string
		got int32
		want int32
	}{
		{"first direct source", firstHits.Load(), 1},
		{"alternative source", alternativeHits.Load(), 0},
		{"explicit media src", explicitHits.Load(), 1},
		{"source suppressed by explicit src", suppressedHits.Load(), 0},
	} {
		if tc.got != tc.want {
			t.Errorf("%s requests = %d, want %d", tc.name, tc.got, tc.want)
		}
	}
}

func TestNavigateRetainsTextTrackResponsesWithoutParsingThem(t *testing.T) {
	var validHits, malformedHits atomic.Int32
	validBody := "WEBVTT\n\n00:00:01.000 --> 00:00:02.000\nHello\n"
	malformedBody := "not a WebVTT document"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/index.html":
			_, _ = w.Write([]byte(`<html><body>
<video><track src="/captions.vtt" kind="captions"></video>
<audio><track src="/malformed.vtt" kind="subtitles"></audio>
</body></html>`))
		case "/captions.vtt":
			validHits.Add(1)
			w.Header().Set("Content-Type", "text/vtt")
			_, _ = w.Write([]byte(validBody))
		case "/malformed.vtt":
			malformedHits.Add(1)
			w.Header().Set("Content-Type", "text/vtt")
			_, _ = w.Write([]byte(malformedBody))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	page := newInitializedPipelineTestPage(t, server.Client(), "text-track-retention-test")
	if err := page.Navigate(context.Background(), server.URL+"/index.html"); err != nil {
		t.Fatalf("Navigate: %v", err)
	}
	if got := validHits.Load(); got != 1 {
		t.Errorf("valid track requests = %d, want 1", got)
	}
	if got := malformedHits.Load(); got != 1 {
		t.Errorf("malformed track requests = %d, want 1", got)
	}
	found := map[string]bool{}
	for _, resource := range page.resources {
		if resource.FinalURL == nil {
			continue
		}
		switch resource.FinalURL.Path {
		case "/captions.vtt", "/malformed.vtt":
			found[resource.FinalURL.Path] = true
			if resource.Request.Kind != ResourceKindTextTrack {
				t.Errorf("%s kind = %s, want text-track", resource.FinalURL.Path, resource.Request.Kind)
			}
			want := validBody
			if resource.FinalURL.Path == "/malformed.vtt" {
				want = malformedBody
			}
			if string(resource.Body) != want {
				t.Errorf("%s retained body = %q, want %q", resource.FinalURL.Path, resource.Body, want)
			}
		}
	}
	if !found["/captions.vtt"] || !found["/malformed.vtt"] {
		t.Fatalf("track responses not both retained: %#v", found)
	}
}


func TestNavigateRetainsFailedPassiveMediaResponsesAndReportsErrors(t *testing.T) {
	var mediaHits, trackHits atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/index.html":
			_, _ = io.WriteString(w, `<html><body>
<video src="/missing.mp4"><track src="/missing.vtt"></video>
</body></html>`)
		case "/missing.mp4":
			mediaHits.Add(1)
			http.Error(w, "media unavailable", http.StatusNotFound)
		case "/missing.vtt":
			trackHits.Add(1)
			http.Error(w, "track unavailable", http.StatusGone)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	page := newInitializedPipelineTestPage(t, server.Client(), "failed-passive-media-retention-test")
	if err := page.Navigate(context.Background(), server.URL+"/index.html"); err != nil {
		t.Fatalf("Navigate should commit despite passive media HTTP failures: %v", err)
	}
	if got := mediaHits.Load(); got != 1 {
		t.Errorf("media requests = %d, want 1", got)
	}
	if got := trackHits.Load(); got != 1 {
		t.Errorf("text-track requests = %d, want 1", got)
	}

	retained := map[string]bool{}
	for _, resource := range page.resources {
		if resource.FinalURL == nil {
			continue
		}
		switch resource.FinalURL.Path {
		case "/missing.mp4":
			retained[resource.FinalURL.Path] = true
			if resource.Request.Kind != ResourceKindMedia || resource.StatusCode != http.StatusNotFound {
				t.Errorf("media response = (kind %s, status %d), want (media, 404)", resource.Request.Kind, resource.StatusCode)
			}
			if string(resource.Body) != "media unavailable\n" {
				t.Errorf("failed media body = %q, want diagnostic payload", resource.Body)
			}
		case "/missing.vtt":
			retained[resource.FinalURL.Path] = true
			if resource.Request.Kind != ResourceKindTextTrack || resource.StatusCode != http.StatusGone {
				t.Errorf("track response = (kind %s, status %d), want (text-track, 410)", resource.Request.Kind, resource.StatusCode)
			}
			if string(resource.Body) != "track unavailable\n" {
				t.Errorf("failed text-track body = %q, want diagnostic payload", resource.Body)
			}
		}
	}
	if !retained["/missing.mp4"] || !retained["/missing.vtt"] {
		t.Fatalf("failed passive responses were not retained: %#v", retained)
	}

	errorsByPath := map[string]bool{}
	for _, err := range page.ResourceErrors() {
		message := err.Error()
		if strings.Contains(message, "/missing.mp4") && strings.Contains(message, "404") {
			errorsByPath["/missing.mp4"] = true
		}
		if strings.Contains(message, "/missing.vtt") && strings.Contains(message, "410") {
			errorsByPath["/missing.vtt"] = true
		}
	}
	if !errorsByPath["/missing.mp4"] || !errorsByPath["/missing.vtt"] {
		t.Errorf("resource errors = %#v, want media 404 and text-track 410 diagnostics", page.ResourceErrors())
	}
}

func TestNavigateMediaResourcesShareNavigationByteBudget(t *testing.T) {
	markup := `<html><body><video src="/large.mp4"></video></body></html>`
	var mediaHits atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/index.html":
			_, _ = w.Write([]byte(markup))
		case "/large.mp4":
			mediaHits.Add(1)
			_, _ = w.Write([]byte("media-payload-exceeds-remaining-budget"))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	page := newInitializedPipelineTestPage(t, server.Client(), "media-budget-test")
	// The document consumes its exact body size; leave only a few bytes for
	// subresources so the media fetch must fail against the shared budget.
	page.pipeline.maxNavigationBytes = int64(len(markup) + 4)
	if err := page.Navigate(context.Background(), server.URL+"/index.html"); err != nil {
		t.Fatalf("Navigate should commit despite a non-fatal media budget error: %v", err)
	}
	if got := mediaHits.Load(); got != 1 {
		t.Fatalf("media requests = %d, want 1", got)
	}
	for _, resource := range page.resources {
		if resource.FinalURL != nil && resource.FinalURL.Path == "/large.mp4" {
			t.Fatal("over-budget media response was unexpectedly retained")
		}
	}
	foundBudgetError := false
	for _, err := range page.ResourceErrors() {
		if errors.Is(err, errResourceBudgetExceeded) {
			foundBudgetError = true
			break
		}
	}
	if !foundBudgetError {
		t.Fatalf("resource errors = %#v, want navigation byte-budget error", page.ResourceErrors())
	}
}

func TestNavigateCancellationDuringMediaFetchDoesNotCommitCandidate(t *testing.T) {
	mediaStarted := make(chan struct{})
	releaseMedia := make(chan struct{})
	var mediaHits atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/baseline.html":
			_, _ = w.Write([]byte(`<html><body><main>committed baseline</main></body></html>`))
		case "/index.html":
			_, _ = w.Write([]byte(`<html><body><video src="/slow.mp4"></video></body></html>`))
		case "/slow.mp4":
			mediaHits.Add(1)
			close(mediaStarted)
			<-releaseMedia
			_, _ = w.Write([]byte("late-media-response"))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	defer func() {
		select {
		case <-releaseMedia:
		default:
			close(releaseMedia)
		}
	}()

	page := newInitializedPipelineTestPage(t, server.Client(), "media-cancel-test")
	if err := page.Navigate(context.Background(), server.URL+"/baseline.html"); err != nil {
		t.Fatalf("Navigate baseline: %v", err)
	}
	// A canceled candidate must leave an already committed, non-blank page intact.
	initialDocument := page.document
	if initialDocument == nil {
		t.Fatal("baseline navigation did not commit a Document")
	}
	initialURL := page.current.String()
	if initialURL != server.URL+"/baseline.html" {
		t.Fatalf("baseline URL = %q, want %q", initialURL, server.URL+"/baseline.html")
	}
	initialResourceCount := len(page.resources)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	navigateDone := make(chan error, 1)
	go func() {
		navigateDone <- page.Navigate(ctx, server.URL+"/index.html")
	}()
	select {
	case <-mediaStarted:
	case err := <-navigateDone:
		t.Fatalf("Navigate returned before media request started: %v", err)
	case <-time.After(5 * time.Second):
		t.Fatal("timed out waiting for media request")
	}
	cancel()
	close(releaseMedia)
	select {
	case err := <-navigateDone:
		if err == nil || !errors.Is(err, context.Canceled) {
			t.Fatalf("Navigate error = %v, want context cancellation", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Navigate did not stop after media-fetch cancellation")
	}
	if got := mediaHits.Load(); got != 1 {
		t.Fatalf("media requests = %d, want 1", got)
	}
	if page.document != initialDocument {
		t.Fatal("canceled candidate replaced the previously committed Document")
	}
	if page.current == nil || page.current.String() != initialURL {
		t.Fatalf("canceled candidate changed committed URL: got %v, want %q", page.current, initialURL)
	}
	if len(page.resources) != initialResourceCount {
		t.Fatalf("canceled candidate changed committed resource count: got %d, want %d", len(page.resources), initialResourceCount)
	}
	for _, resource := range page.resources {
		if resource.FinalURL != nil && resource.FinalURL.Path == "/slow.mp4" {
			t.Fatal("late media response from canceled navigation was retained")
		}
	}
}


func TestNavigateMediaObserverCancellationDoesNotCommitCandidate(t *testing.T) {
	var mediaHits atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/baseline.html":
			_, _ = io.WriteString(w, `<html><body><main>committed baseline</main></body></html>`)
		case "/index.html":
			_, _ = io.WriteString(w, `<html><body><video src="/movie.mp4"></video></body></html>`)
		case "/movie.mp4":
			mediaHits.Add(1)
			_, _ = io.WriteString(w, "media-response")
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	page := newInitializedPipelineTestPage(t, server.Client(), "media-observer-cancel-test")
	if err := page.Navigate(context.Background(), server.URL+"/baseline.html"); err != nil {
		t.Fatalf("Navigate baseline: %v", err)
	}
	initialDocument := page.document
	initialURL := page.current.String()
	initialResourceCount := len(page.resources)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var observedMedia atomic.Int32
	page.OnRequest(func(request *http.Request, response *http.Response) {
		if request.URL.Path == "/movie.mp4" {
			observedMedia.Add(1)
			cancel()
		}
	})

	err := page.Navigate(ctx, server.URL+"/index.html")
	if err == nil || !errors.Is(err, context.Canceled) {
		t.Fatalf("Navigate error = %v, want context cancellation from media observer", err)
	}
	if got := mediaHits.Load(); got != 1 {
		t.Fatalf("media requests = %d, want 1", got)
	}
	if got := observedMedia.Load(); got != 1 {
		t.Fatalf("media observer calls = %d, want 1", got)
	}
	if page.document != initialDocument {
		t.Fatal("observer-canceled media candidate replaced the committed Document")
	}
	if page.current == nil || page.current.String() != initialURL {
		t.Fatalf("observer-canceled media candidate changed committed URL: got %v, want %q", page.current, initialURL)
	}
	if len(page.resources) != initialResourceCount {
		t.Fatalf("observer-canceled media candidate changed committed resource count: got %d, want %d", len(page.resources), initialResourceCount)
	}
	for _, resource := range page.resources {
		if resource.FinalURL != nil && resource.FinalURL.Path == "/movie.mp4" {
			t.Fatal("observer-canceled media response was retained")
		}
	}
}

func TestNavigateMediaObserverReplacementNavigationWins(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/baseline.html":
			_, _ = io.WriteString(w, `<html><body><main>baseline</main></body></html>`)
		case "/candidate.html":
			_, _ = io.WriteString(w, `<html><body><video src="/movie.mp4"></video></body></html>`)
		case "/movie.mp4":
			_, _ = io.WriteString(w, "candidate-media")
		case "/replacement.html":
			_, _ = io.WriteString(w, `<html><body><main>replacement committed</main></body></html>`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	page := newInitializedPipelineTestPage(t, server.Client(), "media-observer-replacement-test")
	if err := page.Navigate(context.Background(), server.URL+"/baseline.html"); err != nil {
		t.Fatalf("Navigate baseline: %v", err)
	}
	baselineDocument := page.document
	replacementNavigations := atomic.Int32{}
	var replacementErr error
	page.OnRequest(func(request *http.Request, _ *http.Response) {
		if request.URL.Path != "/movie.mp4" {
			return
		}
		replacementNavigations.Add(1)
		replacementErr = page.Navigate(context.Background(), server.URL+"/replacement.html")
	})

	err := page.Navigate(context.Background(), server.URL+"/candidate.html")
	if err == nil || !strings.Contains(err.Error(), "superseded") {
		t.Fatalf("candidate Navigate error = %v, want superseded", err)
	}
	if got := replacementNavigations.Load(); got != 1 {
		t.Fatalf("replacement navigations = %d, want 1", got)
	}
	if replacementErr != nil {
		t.Fatalf("replacement Navigate: %v", replacementErr)
	}
	if page.document == nil || page.document == baselineDocument {
		t.Fatal("replacement navigation did not commit a new Document")
	}
	if page.current == nil || page.current.String() != server.URL+"/replacement.html" {
		t.Fatalf("committed URL = %v, want replacement URL", page.current)
	}
	if got := page.document.TextContent(); !strings.Contains(got, "replacement committed") {
		t.Fatalf("committed Document text = %q, want replacement content", got)
	}
	for _, resource := range page.resources {
		if resource.FinalURL != nil && resource.FinalURL.Path == "/movie.mp4" {
			t.Fatal("superseded candidate media response leaked into replacement resource snapshot")
		}
	}
}
func TestNavigateMediaObserverFailedReplacementStillSupersedesCandidate(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/baseline.html":
			_, _ = io.WriteString(w, `<html><body><main>baseline remains</main></body></html>`)
		case "/candidate.html":
			_, _ = io.WriteString(w, `<html><body><video src="/movie.mp4"></video></body></html>`)
		case "/movie.mp4":
			_, _ = io.WriteString(w, "candidate-media")
		case "/replacement.html":
			_, _ = io.WriteString(w, `<html><body><main>replacement parse failure</main></body></html>`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	page := newInitializedPipelineTestPage(t, server.Client(), "media-observer-failed-replacement-test")
	if err := page.Navigate(context.Background(), server.URL+"/baseline.html"); err != nil {
		t.Fatalf("Navigate baseline: %v", err)
	}
	baselineDocument := page.document
	baselineURL := page.current.String()
	baselineResources := len(page.resources)
	page.pipeline.documentParser = HTMLDocumentParserFunc(func(ctx context.Context, reader io.Reader) (*Document, error) {
		body, err := io.ReadAll(reader)
		if err != nil {
			return nil, err
		}
		if strings.Contains(string(body), "replacement parse failure") {
			return nil, errors.New("intentional replacement parser failure")
		}
		return (html5DocumentParser{}).Parse(ctx, strings.NewReader(string(body)))
	})
	var replacementErr error
	var observerCalls atomic.Int32
	page.OnRequest(func(request *http.Request, _ *http.Response) {
		if request.URL.Path == "/movie.mp4" {
			observerCalls.Add(1)
			replacementErr = page.Navigate(context.Background(), server.URL+"/replacement.html")
		}
	})

	candidateErr := page.Navigate(context.Background(), server.URL+"/candidate.html")
	if candidateErr == nil || !strings.Contains(candidateErr.Error(), "superseded") {
		t.Fatalf("candidate Navigate error = %v, want superseded", candidateErr)
	}
	if replacementErr == nil || !strings.Contains(replacementErr.Error(), "intentional replacement parser failure") {
		t.Fatalf("replacement Navigate error = %v, want intentional parser failure", replacementErr)
	}
	if got := observerCalls.Load(); got != 1 {
		t.Fatalf("media observer calls = %d, want 1", got)
	}
	if page.document != baselineDocument {
		t.Fatal("failed replacement allowed the superseded media candidate to replace the baseline Document")
	}
	if page.current == nil || page.current.String() != baselineURL {
		t.Fatalf("committed URL = %v, want baseline URL %q", page.current, baselineURL)
	}
	if len(page.resources) != baselineResources {
		t.Fatalf("committed resource count = %d, want baseline count %d", len(page.resources), baselineResources)
	}
	for _, resource := range page.resources {
		if resource.FinalURL != nil && resource.FinalURL.Path == "/movie.mp4" {
			t.Fatal("superseded candidate media response leaked into the baseline resource snapshot")
		}
	}
}
func TestNavigateMediaObserverPanicErrorHandlerPreservesResourceCommit(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/index.html":
			_, _ = io.WriteString(w, `<html><body><video src="/movie.mp4"></video></body></html>`)
		case "/movie.mp4":
			w.Header().Set("Content-Type", "video/mp4")
			_, _ = io.WriteString(w, "media-payload")
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	page := newInitializedPipelineTestPage(t, server.Client(), "media-observer-panic-handler-test")
	var observerCalls atomic.Int32
	var errorCalls atomic.Int32
	page.OnRequest(func(request *http.Request, _ *http.Response) {
		if request.URL.Path == "/movie.mp4" {
			observerCalls.Add(1)
			panic("intentional media observer panic")
		}
	})
	page.OnRequestError(func(request *http.Request, err error) {
		if request.URL.Path == "/movie.mp4" && strings.Contains(err.Error(), "intentional media observer panic") {
			errorCalls.Add(1)
		}
	})

	if err := page.Navigate(context.Background(), server.URL+"/index.html"); err != nil {
		t.Fatalf("Navigate: %v", err)
	}
	if got := observerCalls.Load(); got != 1 {
		t.Fatalf("media observer calls = %d, want 1", got)
	}
	if got := errorCalls.Load(); got != 1 {
		t.Fatalf("media observer error calls = %d, want 1", got)
	}
	foundMedia := false
	for _, resource := range page.resources {
		if resource.FinalURL != nil && resource.FinalURL.Path == "/movie.mp4" {
			foundMedia = true
			if string(resource.Body) != "media-payload" {
				t.Fatalf("committed media body = %q, want media-payload", resource.Body)
			}
		}
	}
	if !foundMedia {
		t.Fatal("media resource was not committed after observer panic was handled")
	}
}
func TestNavigateMediaObserverPanicWithoutErrorHandlerPreservesCommittedState(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/baseline.html":
			_, _ = io.WriteString(w, `<html><body><main>baseline committed</main></body></html>`)
		case "/candidate.html":
			_, _ = io.WriteString(w, `<html><body><video src="/movie.mp4"></video></body></html>`)
		case "/movie.mp4":
			_, _ = io.WriteString(w, "media-payload")
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	page := newInitializedPipelineTestPage(t, server.Client(), "media-observer-unhandled-panic-test")
	if err := page.Navigate(context.Background(), server.URL+"/baseline.html"); err != nil {
		t.Fatalf("Navigate baseline: %v", err)
	}
	baselineDocument := page.document
	baselineURL := page.current.String()
	baselineResources := len(page.resources)
	var observerCalls atomic.Int32
	page.OnRequest(func(request *http.Request, _ *http.Response) {
		if request.URL.Path == "/movie.mp4" {
			observerCalls.Add(1)
			panic("unhandled media observer panic")
		}
	})

	var recovered any
	func() {
		defer func() { recovered = recover() }()
		_ = page.Navigate(context.Background(), server.URL+"/candidate.html")
	}()
	if recovered != "unhandled media observer panic" {
		t.Fatalf("Navigate panic = %v, want original observer panic", recovered)
	}
	if got := observerCalls.Load(); got != 1 {
		t.Fatalf("media observer calls = %d, want 1", got)
	}
	if page.document != baselineDocument {
		t.Fatal("unhandled observer panic allowed candidate Document to replace committed baseline")
	}
	if page.current == nil || page.current.String() != baselineURL {
		t.Fatalf("committed URL = %v, want baseline URL %q", page.current, baselineURL)
	}
	if len(page.resources) != baselineResources {
		t.Fatalf("committed resource count = %d, want baseline count %d", len(page.resources), baselineResources)
	}
	for _, resource := range page.resources {
		if resource.FinalURL != nil && resource.FinalURL.Path == "/movie.mp4" {
			t.Fatal("unhandled observer panic leaked candidate media into committed resources")
		}
	}
}
func TestNavigateMediaObserverErrorHandlerPanicPreservesCommittedState(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/baseline.html":
			_, _ = io.WriteString(w, `<html><body><main>baseline committed</main></body></html>`)
		case "/candidate.html":
			_, _ = io.WriteString(w, `<html><body><video src="/movie.mp4"></video></body></html>`)
		case "/movie.mp4":
			_, _ = io.WriteString(w, "media-payload")
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	page := newInitializedPipelineTestPage(t, server.Client(), "media-observer-error-handler-panic-test")
	if err := page.Navigate(context.Background(), server.URL+"/baseline.html"); err != nil {
		t.Fatalf("Navigate baseline: %v", err)
	}
	baselineDocument := page.document
	baselineURL := page.current.String()
	baselineResources := len(page.resources)
	var observerCalls atomic.Int32
	var errorHandlerCalls atomic.Int32
	page.OnRequest(func(request *http.Request, _ *http.Response) {
		if request.URL.Path == "/movie.mp4" {
			observerCalls.Add(1)
			panic("trigger observer panic")
		}
	})
	page.OnRequestError(func(request *http.Request, err error) {
		if request.URL.Path != "/movie.mp4" {
			t.Errorf("error handler request path = %q, want /movie.mp4", request.URL.Path)
		}
		if err == nil || !strings.Contains(err.Error(), "trigger observer panic") {
			t.Errorf("error handler error = %v, want observer panic", err)
		}
		errorHandlerCalls.Add(1)
		panic("unhandled request error handler panic")
	})

	var recovered any
	func() {
		defer func() { recovered = recover() }()
		_ = page.Navigate(context.Background(), server.URL+"/candidate.html")
	}()
	if recovered != "unhandled request error handler panic" {
		t.Fatalf("Navigate panic = %v, want original error-handler panic", recovered)
	}
	if got := observerCalls.Load(); got != 1 {
		t.Fatalf("media observer calls = %d, want 1", got)
	}
	if got := errorHandlerCalls.Load(); got != 1 {
		t.Fatalf("request error handler calls = %d, want 1", got)
	}
	if page.document != baselineDocument {
		t.Fatal("error-handler panic allowed candidate Document to replace committed baseline")
	}
	if page.current == nil || page.current.String() != baselineURL {
		t.Fatalf("committed URL = %v, want baseline URL %q", page.current, baselineURL)
	}
	if len(page.resources) != baselineResources {
		t.Fatalf("committed resource count = %d, want baseline count %d", len(page.resources), baselineResources)
	}
}
func TestNavigateMediaObserverErrorHandlersReceiveIndependentRequestSnapshots(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/index.html":
			_, _ = io.WriteString(w, `<html><body><video src="/movie.mp4"></video></body></html>`)
		case "/movie.mp4":
			_, _ = io.WriteString(w, "media-payload")
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	page := newInitializedPipelineTestPage(t, server.Client(), "media-observer-error-snapshot-isolation-test")
	var observerCalls atomic.Int32
	var firstErrorCalls atomic.Int32
	var secondErrorCalls atomic.Int32
	page.OnRequest(func(request *http.Request, _ *http.Response) {
		if request.URL.Path == "/movie.mp4" {
			observerCalls.Add(1)
			panic("observer snapshot isolation")
		}
	})
	page.OnRequestError(func(request *http.Request, err error) {
		if err == nil || !strings.Contains(err.Error(), "observer snapshot isolation") {
			t.Errorf("first error handler error = %v, want observer panic", err)
		}
		firstErrorCalls.Add(1)
		request.URL.Path = "/mutated-by-first-error-handler"
		request.Header.Set("X-Error-Handler-Mutation", "first")
	})
	page.OnRequestError(func(request *http.Request, err error) {
		if err == nil || !strings.Contains(err.Error(), "observer snapshot isolation") {
			t.Errorf("second error handler error = %v, want observer panic", err)
		}
		secondErrorCalls.Add(1)
		if request.URL.Path != "/movie.mp4" {
			t.Errorf("second error handler path = %q, want /movie.mp4", request.URL.Path)
		}
		if got := request.Header.Get("X-Error-Handler-Mutation"); got != "" {
			t.Errorf("second error handler observed first handler mutation %q", got)
		}
	})

	if err := page.Navigate(context.Background(), server.URL+"/index.html"); err != nil {
		t.Fatalf("Navigate: %v", err)
	}
	if got := observerCalls.Load(); got != 1 {
		t.Fatalf("media observer calls = %d, want 1", got)
	}
	if got := firstErrorCalls.Load(); got != 1 {
		t.Fatalf("first error handler calls = %d, want 1", got)
	}
	if got := secondErrorCalls.Load(); got != 1 {
		t.Fatalf("second error handler calls = %d, want 1", got)
	}
}
func TestNavigateMediaObserverErrorHandlerReplacementNavigationStopsDispatch(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/baseline.html":
			_, _ = io.WriteString(w, `<html><body><main>baseline</main></body></html>`)
		case "/candidate.html":
			_, _ = io.WriteString(w, `<html><body><video src="/movie.mp4"></video></body></html>`)
		case "/movie.mp4":
			_, _ = io.WriteString(w, "candidate-media")
		case "/replacement.html":
			_, _ = io.WriteString(w, `<html><body><main>replacement committed</main></body></html>`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	page := newInitializedPipelineTestPage(t, server.Client(), "media-observer-error-handler-replacement-test")
	if err := page.Navigate(context.Background(), server.URL+"/baseline.html"); err != nil {
		t.Fatalf("Navigate baseline: %v", err)
	}
	var observerCalls atomic.Int32
	var firstErrorCalls atomic.Int32
	var secondErrorCalls atomic.Int32
	var replacementErr error
	page.OnRequest(func(request *http.Request, _ *http.Response) {
		if request.URL.Path == "/movie.mp4" {
			observerCalls.Add(1)
			panic("replace from request error handler")
		}
	})
	page.OnRequestError(func(request *http.Request, err error) {
		if request.URL.Path != "/movie.mp4" || err == nil || !strings.Contains(err.Error(), "replace from request error handler") {
			t.Errorf("first error handler received request %v and error %v", request.URL, err)
		}
		firstErrorCalls.Add(1)
		replacementErr = page.Navigate(context.Background(), server.URL+"/replacement.html")
	})
	page.OnRequestError(func(_ *http.Request, _ error) {
		secondErrorCalls.Add(1)
	})

	candidateErr := page.Navigate(context.Background(), server.URL+"/candidate.html")
	if candidateErr == nil || !strings.Contains(candidateErr.Error(), "superseded") {
		t.Fatalf("candidate Navigate error = %v, want superseded", candidateErr)
	}
	if replacementErr != nil {
		t.Fatalf("replacement Navigate: %v", replacementErr)
	}
	if got := observerCalls.Load(); got != 1 {
		t.Fatalf("media observer calls = %d, want 1", got)
	}
	if got := firstErrorCalls.Load(); got != 1 {
		t.Fatalf("first error handler calls = %d, want 1", got)
	}
	if got := secondErrorCalls.Load(); got != 0 {
		t.Fatalf("second error handler calls = %d, want 0 after replacement navigation", got)
	}
	if page.current == nil || page.current.String() != server.URL+"/replacement.html" {
		t.Fatalf("committed URL = %v, want replacement URL", page.current)
	}
	if page.document == nil || !strings.Contains(page.document.TextContent(), "replacement committed") {
		t.Fatal("replacement navigation did not commit its Document")
	}
	for _, resource := range page.resources {
		if resource.FinalURL != nil && resource.FinalURL.Path == "/movie.mp4" {
			t.Fatal("superseded media candidate leaked into replacement resources")
		}
	}
}
func TestNavigateRetainsFailedMediaHTTPResponsesAsResourceErrors(t *testing.T) {
	var mediaHits atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/index.html":
			_, _ = io.WriteString(w, `<html><body><video src="/missing.mp4"></video></body></html>`)
		case "/missing.mp4":
			mediaHits.Add(1)
			http.Error(w, "media unavailable", http.StatusNotFound)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	page := newInitializedPipelineTestPage(t, server.Client(), "media-http-failure-retention-test")
	var observedStatus int
	var observedPath string
	page.OnRequest(func(request *http.Request, response *http.Response) {
		if request.URL.Path == "/missing.mp4" {
			observedPath = request.URL.Path
			observedStatus = response.StatusCode
		}
	})
	if err := page.Navigate(context.Background(), server.URL+"/index.html"); err != nil {
		t.Fatalf("Navigate should remain successful after a non-fatal media HTTP failure: %v", err)
	}
	if got := mediaHits.Load(); got != 1 {
		t.Fatalf("failed media requests = %d, want 1", got)
	}
	if observedPath != "/missing.mp4" || observedStatus != http.StatusNotFound {
		t.Fatalf("OnRequest media observation = (%q, %d), want (%q, %d)", observedPath, observedStatus, "/missing.mp4", http.StatusNotFound)
	}

	resourceErrors := page.ResourceErrors()
	if len(resourceErrors) != 1 || !strings.Contains(resourceErrors[0].Error(), "unexpected HTTP status 404") {
		t.Fatalf("resource errors = %v, want one non-fatal HTTP 404 error", resourceErrors)
	}
	var retained *ResourceResponse
	for _, resource := range page.resources {
		if resource.FinalURL != nil && resource.FinalURL.Path == "/missing.mp4" {
			retained = resource
			break
		}
	}
	if retained == nil {
		t.Fatal("failed media response was not retained for diagnostics")
	}
	if retained.Request.Kind != ResourceKindMedia || retained.Request.Initiator != "video" {
		t.Fatalf("retained failed media metadata = (%s, %q), want (media, video)", retained.Request.Kind, retained.Request.Initiator)
	}
	if retained.StatusCode != http.StatusNotFound {
		t.Fatalf("retained failed media status = %d, want %d", retained.StatusCode, http.StatusNotFound)
	}
}


func TestNavigateFollowsPassiveMediaAndTextTrackRedirects(t *testing.T) {
	var mediaRedirects, mediaFinalHits, trackRedirects, trackFinalHits atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/index.html":
			_, _ = io.WriteString(w, `<html><body>
<video src="/redirect/movie"></video>
<audio><track src="/redirect/captions" kind="captions"></audio>
</body></html>`)
		case "/redirect/movie":
			mediaRedirects.Add(1)
			http.Redirect(w, r, "/assets/movie.mp4", http.StatusFound)
		case "/assets/movie.mp4":
			mediaFinalHits.Add(1)
			w.Header().Set("Content-Type", "video/mp4")
			_, _ = io.WriteString(w, "final-media-payload")
		case "/redirect/captions":
			trackRedirects.Add(1)
			http.Redirect(w, r, "/assets/captions.vtt", http.StatusTemporaryRedirect)
		case "/assets/captions.vtt":
			trackFinalHits.Add(1)
			w.Header().Set("Content-Type", "text/vtt")
			_, _ = io.WriteString(w, "WEBVTT\n\n")
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	page := newInitializedPipelineTestPage(t, server.Client(), "passive-media-redirects-test")
	if err := page.Navigate(context.Background(), server.URL+"/index.html"); err != nil {
		t.Fatalf("Navigate: %v", err)
	}
	for _, tc := range []struct {
		name string
		got int32
	}{
		{"media redirect", mediaRedirects.Load()},
		{"media final resource", mediaFinalHits.Load()},
		{"text-track redirect", trackRedirects.Load()},
		{"text-track final resource", trackFinalHits.Load()},
	} {
		if tc.got != 1 {
			t.Errorf("%s requests = %d, want 1", tc.name, tc.got)
		}
	}

	seen := map[string]bool{}
	for _, resource := range page.resources {
		if resource.FinalURL == nil {
			continue
		}
		switch resource.FinalURL.Path {
		case "/assets/movie.mp4":
			seen["media"] = true
			if resource.Request.Kind != ResourceKindMedia || resource.Request.Initiator != "video" {
				t.Errorf("redirected media request metadata = (%s, %q), want (media, video)", resource.Request.Kind, resource.Request.Initiator)
			}
			if resource.StatusCode != http.StatusOK || string(resource.Body) != "final-media-payload" {
				t.Errorf("redirected media response = (status %d, body %q), want (200, final-media-payload)", resource.StatusCode, resource.Body)
			}
		case "/assets/captions.vtt":
			seen["track"] = true
			if resource.Request.Kind != ResourceKindTextTrack || resource.Request.Initiator != "track" {
				t.Errorf("redirected text-track request metadata = (%s, %q), want (text-track, track)", resource.Request.Kind, resource.Request.Initiator)
			}
			if resource.StatusCode != http.StatusOK || string(resource.Body) != "WEBVTT\n\n" {
				t.Errorf("redirected text-track response = (status %d, body %q), want (200, WebVTT payload)", resource.StatusCode, resource.Body)
			}
		}
	}
	if !seen["media"] || !seen["track"] {
		t.Fatalf("redirected passive resources not retained at final URLs: %#v", seen)
	}
	if got := page.ResourceErrors(); len(got) != 0 {
		t.Errorf("resource errors = %v, want none", got)
	}
}


func TestNavigateRetainsFailedRedirectedPassiveMediaResponse(t *testing.T) {
	var redirectHits, finalHits atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/index.html":
			_, _ = io.WriteString(w, `<html><body><video src="/redirect/missing.mp4"></video></body></html>`)
		case "/redirect/missing.mp4":
			redirectHits.Add(1)
			http.Redirect(w, r, "/assets/missing.mp4", http.StatusFound)
		case "/assets/missing.mp4":
			finalHits.Add(1)
			http.Error(w, "final media unavailable", http.StatusNotFound)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	page := newInitializedPipelineTestPage(t, server.Client(), "redirected-failed-media-retention-test")
	if err := page.Navigate(context.Background(), server.URL+"/index.html"); err != nil {
		t.Fatalf("Navigate should remain successful after a non-fatal redirected media HTTP failure: %v", err)
	}
	if got := redirectHits.Load(); got != 1 {
		t.Fatalf("media redirect requests = %d, want 1", got)
	}
	if got := finalHits.Load(); got != 1 {
		t.Fatalf("final media requests = %d, want 1", got)
	}

	var retained *ResourceResponse
	for _, resource := range page.resources {
		if resource.FinalURL != nil && resource.FinalURL.Path == "/assets/missing.mp4" {
			retained = resource
			break
		}
	}
	if retained == nil {
		t.Fatal("redirected failed media response was not retained at its final URL")
	}
	if retained.Request.Kind != ResourceKindMedia || retained.Request.Initiator != "video" {
		t.Errorf("retained request metadata = (%s, %q), want (media, video)", retained.Request.Kind, retained.Request.Initiator)
	}
	if retained.StatusCode != http.StatusNotFound || string(retained.Body) != "final media unavailable\n" {
		t.Errorf("retained final response = (status %d, body %q), want (404, final media body)", retained.StatusCode, retained.Body)
	}
	resourceErrors := page.ResourceErrors()
	if len(resourceErrors) != 1 {
		t.Fatalf("resource errors = %v, want one redirected media HTTP failure", resourceErrors)
	}
	if message := resourceErrors[0].Error(); !strings.Contains(message, "/redirect/missing.mp4") || !strings.Contains(message, "unexpected HTTP status 404") {
		t.Errorf("resource error = %q, want original media URL and final HTTP status", message)
	}
}


func TestNavigateStopsPassiveMediaRedirectLoopAsResourceError(t *testing.T) {
	var redirectHits atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/index.html":
			_, _ = io.WriteString(w, `<html><body><video src="/loop/a"></video></body></html>`)
		case "/loop/a":
			redirectHits.Add(1)
			http.Redirect(w, r, "/loop/b", http.StatusFound)
		case "/loop/b":
			redirectHits.Add(1)
			http.Redirect(w, r, "/loop/a", http.StatusFound)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	page := newInitializedPipelineTestPage(t, server.Client(), "passive-media-redirect-loop-test")
	if err := page.Navigate(context.Background(), server.URL+"/index.html"); err != nil {
		t.Fatalf("Navigate should remain successful after a passive media redirect loop: %v", err)
	}
	if got := redirectHits.Load(); got != 10 {
		t.Fatalf("redirect endpoint requests = %d, want 10 before net/http redirect limit", got)
	}
	if got := len(page.ResourceErrors()); got != 1 {
		t.Fatalf("resource errors = %d, want one redirect-loop diagnostic", got)
	}
	resourceErrors := page.ResourceErrors()
	if message := resourceErrors[0].Error(); !strings.Contains(message, "/loop/a") {
		t.Errorf("redirect-loop diagnostic = %q, want original discovered media URL /loop/a", message)
	} else if !strings.Contains(message, "stopped after 10 redirects") {
		t.Errorf("redirect-loop diagnostic = %q, want net/http redirect-limit cause", message)
	}
	for _, resource := range page.resources {
		if resource.FinalURL != nil && (resource.FinalURL.Path == "/loop/a" || resource.FinalURL.Path == "/loop/b") {
			t.Errorf("redirect-loop response unexpectedly committed as a resource: %s", resource.FinalURL)
		}
	}
}


func TestNavigateRedactsPasswordFromPassiveMediaResourceError(t *testing.T) {
	var redirectHits atomic.Int32
	var mediaURL string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/index.html":
			_, _ = io.WriteString(w, `<html><body><video src="`+mediaURL+`"></video></body></html>`)
		case "/loop":
			redirectHits.Add(1)
			http.Redirect(w, r, "/loop", http.StatusFound)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	mediaURL = strings.Replace(server.URL, "http://", "http://alice:super-secret@", 1) + "/loop"
	page := newInitializedPipelineTestPage(t, server.Client(), "passive-media-error-redaction-test")
	if err := page.Navigate(context.Background(), server.URL+"/index.html"); err != nil {
		t.Fatalf("Navigate should remain successful after a passive media redirect loop: %v", err)
	}
	if got := redirectHits.Load(); got != 10 {
		t.Fatalf("redirect endpoint requests = %d, want 10 before net/http redirect limit", got)
	}
	resourceErrors := page.ResourceErrors()
	if len(resourceErrors) != 1 {
		t.Fatalf("resource errors = %d, want one redirect-loop diagnostic", len(resourceErrors))
	}
	message := resourceErrors[0].Error()
	if !strings.Contains(message, "alice:xxxxx@") {
		t.Errorf("resource diagnostic = %q, want redacted media URL userinfo", message)
	}
	if strings.Contains(message, "super-secret") {
		t.Errorf("resource diagnostic leaked URL password: %q", message)
	}
}

func TestNavigateRedactsPasswordFromPassiveMediaHTTPStatusError(t *testing.T) {
	var mediaURL string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/index.html":
			_, _ = io.WriteString(w, `<html><body><video src="`+mediaURL+`"></video></body></html>`)
		case "/missing":
			http.Error(w, "media unavailable", http.StatusNotFound)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	mediaURL = strings.Replace(server.URL, "http://", "http://alice:super-secret@", 1) + "/missing"
	page := newInitializedPipelineTestPage(t, server.Client(), "passive-media-status-error-redaction-test")
	if err := page.Navigate(context.Background(), server.URL+"/index.html"); err != nil {
		t.Fatalf("Navigate should remain successful after a passive media HTTP error: %v", err)
	}
	resourceErrors := page.ResourceErrors()
	if len(resourceErrors) != 1 {
		t.Fatalf("resource errors = %d, want one non-fatal HTTP status diagnostic", len(resourceErrors))
	}
	message := resourceErrors[0].Error()
	if !strings.Contains(message, "alice:xxxxx@") {
		t.Errorf("resource diagnostic = %q, want redacted media URL userinfo", message)
	}
	if strings.Contains(message, "super-secret") {
		t.Errorf("resource diagnostic leaked URL password: %q", message)
	}
	if !strings.Contains(message, "unexpected HTTP status 404") {
		t.Errorf("resource diagnostic = %q, want HTTP 404 context", message)
	}
}


func TestNavigateRedactsPasswordFromRedirectedPassiveMediaHTTPStatusError(t *testing.T) {
	var redirectHits, finalHits atomic.Int32
	var mediaURL string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/index.html":
			_, _ = io.WriteString(w, `<html><body><video src="`+mediaURL+`"></video></body></html>`)
		case "/redirect/missing":
			redirectHits.Add(1)
			http.Redirect(w, r, "/assets/missing", http.StatusFound)
		case "/assets/missing":
			finalHits.Add(1)
			http.Error(w, "media unavailable", http.StatusNotFound)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	mediaURL = strings.Replace(server.URL, "http://", "http://alice:super-secret@", 1) + "/redirect/missing"
	page := newInitializedPipelineTestPage(t, server.Client(), "redirected-passive-media-status-error-redaction-test")
	if err := page.Navigate(context.Background(), server.URL+"/index.html"); err != nil {
		t.Fatalf("Navigate should remain successful after a redirected passive media HTTP error: %v", err)
	}
	if got := redirectHits.Load(); got != 1 {
		t.Fatalf("media redirect requests = %d, want 1", got)
	}
	if got := finalHits.Load(); got != 1 {
		t.Fatalf("final media requests = %d, want 1", got)
	}

	resourceErrors := page.ResourceErrors()
	if len(resourceErrors) != 1 {
		t.Fatalf("resource errors = %d, want one non-fatal redirected HTTP status diagnostic", len(resourceErrors))
	}
	message := resourceErrors[0].Error()
	if !strings.Contains(message, "alice:xxxxx@") || !strings.Contains(message, "/redirect/missing") {
		t.Errorf("resource diagnostic = %q, want redacted original media URL", message)
	}
	if !strings.Contains(message, "/assets/missing") || !strings.Contains(message, "unexpected HTTP status 404") {
		t.Errorf("resource diagnostic = %q, want final URL and HTTP 404 context", message)
	}
	if strings.Contains(message, "super-secret") {
		t.Errorf("resource diagnostic leaked URL password: %q", message)
	}
}


func TestNavigateRedactsPasswordFromRedirectedPassiveTextTrackHTTPStatusError(t *testing.T) {
	var redirectHits, finalHits atomic.Int32
	var trackURL string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/index.html":
			_, _ = io.WriteString(w, `<html><body><audio><track kind="captions" src="`+trackURL+`"></audio></body></html>`)
		case "/redirect/captions":
			redirectHits.Add(1)
			http.Redirect(w, r, "/assets/captions.vtt", http.StatusFound)
		case "/assets/captions.vtt":
			finalHits.Add(1)
			http.Error(w, "captions unavailable", http.StatusNotFound)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	trackURL = strings.Replace(server.URL, "http://", "http://alice:super-secret@", 1) + "/redirect/captions"
	page := newInitializedPipelineTestPage(t, server.Client(), "redirected-passive-track-status-error-redaction-test")
	if err := page.Navigate(context.Background(), server.URL+"/index.html"); err != nil {
		t.Fatalf("Navigate should remain successful after a redirected passive text-track HTTP error: %v", err)
	}
	if got := redirectHits.Load(); got != 1 {
		t.Fatalf("text-track redirect requests = %d, want 1", got)
	}
	if got := finalHits.Load(); got != 1 {
		t.Fatalf("final text-track requests = %d, want 1", got)
	}

	resourceErrors := page.ResourceErrors()
	if len(resourceErrors) != 1 {
		t.Fatalf("resource errors = %d, want one non-fatal redirected text-track HTTP diagnostic", len(resourceErrors))
	}
	message := resourceErrors[0].Error()
	if !strings.Contains(message, "text-track") || !strings.Contains(message, "alice:xxxxx@") ||
		!strings.Contains(message, "/redirect/captions") {
		t.Errorf("resource diagnostic = %q, want redacted original text-track URL", message)
	}
	if !strings.Contains(message, "/assets/captions.vtt") || !strings.Contains(message, "unexpected HTTP status 404") {
		t.Errorf("resource diagnostic = %q, want final URL and HTTP 404 context", message)
	}
	if strings.Contains(message, "super-secret") {
		t.Errorf("resource diagnostic leaked URL password: %q", message)
	}
}


func TestNavigateRedactsPasswordFromRedirectedPassiveTextTrackTransportError(t *testing.T) {
	var redirectHits, finalHits atomic.Int32
	var trackURL string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/index.html":
			_, _ = io.WriteString(w, `<html><body><audio><track kind="captions" src="`+trackURL+`"></audio></body></html>`)
		case "/redirect/captions":
			redirectHits.Add(1)
			// Avoid a stale keep-alive retry obscuring the single redirected fetch.
			w.Header().Set("Connection", "close")
			http.Redirect(w, r, "/assets/captions.vtt", http.StatusFound)
		case "/assets/captions.vtt":
			finalHits.Add(1)
			hijacker, ok := w.(http.Hijacker)
			if !ok {
				t.Error("HTTP server does not support hijacking")
				return
			}
			conn, _, err := hijacker.Hijack()
			if err != nil {
				t.Errorf("hijack final text-track connection: %v", err)
				return
			}
			_ = conn.Close()
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	trackURL = strings.Replace(server.URL, "http://", "http://alice:super-secret@", 1) + "/redirect/captions"
	client := server.Client()
	transport := client.Transport.(*http.Transport).Clone()
	transport.DisableKeepAlives = true
	client.Transport = transport
	page := newInitializedPipelineTestPage(t, client, "redirected-passive-track-transport-error-redaction-test")
	if err := page.Navigate(context.Background(), server.URL+"/index.html"); err != nil {
		t.Fatalf("Navigate should remain successful after a redirected passive text-track transport error: %v", err)
	}
	if got := redirectHits.Load(); got != 1 {
		t.Fatalf("text-track redirect requests = %d, want 1", got)
	}
	if got := finalHits.Load(); got != 1 {
		t.Fatalf("final text-track requests = %d, want 1", got)
	}

	resourceErrors := page.ResourceErrors()
	if len(resourceErrors) != 1 {
		t.Fatalf("resource errors = %d, want one non-fatal redirected text-track transport diagnostic", len(resourceErrors))
	}
	message := resourceErrors[0].Error()
	if !strings.Contains(message, "text-track") || !strings.Contains(message, "alice:xxxxx@") ||
		!strings.Contains(message, "/redirect/captions") {
		t.Errorf("resource diagnostic = %q, want redacted original text-track URL", message)
	}
	if strings.Contains(message, "super-secret") {
		t.Errorf("resource diagnostic leaked URL password: %q", message)
	}
}



func TestNavigateRedactsPasswordFromRedirectedPassiveMediaTransportError(t *testing.T) {
	var redirectHits, finalHits atomic.Int32
	var mediaURL string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/index.html":
			_, _ = io.WriteString(w, `<html><body><video src="`+mediaURL+`"></video></body></html>`)
		case "/redirect/media":
			redirectHits.Add(1)
			// Avoid a stale keep-alive retry obscuring the single redirected fetch.
			w.Header().Set("Connection", "close")
			http.Redirect(w, r, "/assets/media.mp4", http.StatusFound)
		case "/assets/media.mp4":
			finalHits.Add(1)
			hijacker, ok := w.(http.Hijacker)
			if !ok {
				t.Error("HTTP server does not support hijacking")
				return
			}
			conn, _, err := hijacker.Hijack()
			if err != nil {
				t.Errorf("hijack final media connection: %v", err)
				return
			}
			_ = conn.Close()
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	mediaURL = strings.Replace(server.URL, "http://", "http://alice:super-secret@", 1) + "/redirect/media"
	client := server.Client()
	transport := client.Transport.(*http.Transport).Clone()
	transport.DisableKeepAlives = true
	client.Transport = transport
	page := newInitializedPipelineTestPage(t, client, "redirected-passive-media-transport-error-redaction-test")
	if err := page.Navigate(context.Background(), server.URL+"/index.html"); err != nil {
		t.Fatalf("Navigate should remain successful after a redirected passive media transport error: %v", err)
	}
	if got := redirectHits.Load(); got != 1 {
		t.Fatalf("media redirect requests = %d, want 1", got)
	}
	if got := finalHits.Load(); got != 1 {
		t.Fatalf("final media requests = %d, want 1", got)
	}

	resourceErrors := page.ResourceErrors()
	if len(resourceErrors) != 1 {
		t.Fatalf("resource errors = %d, want one non-fatal redirected passive media transport diagnostic", len(resourceErrors))
	}
	message := resourceErrors[0].Error()
	if !strings.Contains(message, "media") || !strings.Contains(message, "alice:xxxxx@") ||
		!strings.Contains(message, "/redirect/media") {
		t.Errorf("resource diagnostic = %q, want redacted original media URL", message)
	}
	if strings.Contains(message, "super-secret") {
		t.Errorf("resource diagnostic leaked URL password: %q", message)
	}
}

func TestHTTPResourceLoaderRedactsCredentialsInWrappedTransportError(t *testing.T) {
	client := &http.Client{
		Transport: resourceRoundTripperFunc(func(request *http.Request) (*http.Response, error) {
			return nil, errors.New("transport refused request")
		}),
	}
	resourceURL, err := url.Parse("https://alice:super-secret@example.test/private.js")
	if err != nil { t.Fatal(err) }
	_, err = (&HTTPResourceLoader{Client: client}).Fetch(
		context.Background(),
		ResourceRequest{Kind: ResourceKindScript, URL: resourceURL},
		1024,
		nil,
	)
	if err == nil { t.Fatal("Fetch unexpectedly succeeded") }
	message := err.Error()
	if strings.Contains(message, "super-secret") {
		t.Fatalf("transport diagnostic leaked URL password: %v", err)
	}
	if !strings.Contains(message, "alice:xxxxx@example.test") {
		t.Fatalf("transport diagnostic lost sanitized URL context: %v", err)
	}
	var urlErr *url.Error
	if !errors.As(err, &urlErr) {
		t.Fatalf("Fetch error no longer unwraps to *url.Error: %T", err)
	}
}


type diagnosticErrorReadCloser struct {
	err error
}

func (body diagnosticErrorReadCloser) Read([]byte) (int, error) { return 0, body.err }
func (diagnosticErrorReadCloser) Close() error { return nil }

func TestRedactResourceFetchErrorSanitizesCustomFetcherURLCause(t *testing.T) {
	cause := errors.New("custom fetch failed")
	original := &url.Error{
		Op: "fetch",
		URL: "https://alice:super-secret@example.test/custom",
		Err: fmt.Errorf("wrapped custom cause: %w", cause),
	}
	_, err := fetchResource(context.Background(), resourceFetcherFunc(func(context.Context, ResourceRequest, int64, *ResourceBudget) (*ResourceResponse, error) {
		return nil, original
	}), ResourceRequest{}, 1024, nil)
	if err == nil { t.Fatal("fetchResource unexpectedly succeeded") }
	if strings.Contains(err.Error(), "super-secret") {
		t.Fatalf("custom fetcher diagnostic leaked URL password: %v", err)
	}
	if !strings.Contains(err.Error(), "alice:xxxxx@example.test") {
		t.Fatalf("custom fetcher diagnostic lost sanitized URL context: %v", err)
	}
	if !errors.Is(err, cause) {
		t.Fatalf("sanitized error no longer unwraps to custom cause: %v", err)
	}
}

func TestHTTPResourceLoaderRedactsCredentialsInResponseBodyReadError(t *testing.T) {
	requestURL, err := url.Parse("https://example.test/resource")
	if err != nil { t.Fatal(err) }
	cause := errors.New("body read failed")
	bodyErr := &url.Error{
		Op: "read",
		URL: "https://bob:body-secret@example.test/private-body",
		Err: cause,
	}
	client := &http.Client{Transport: resourceRoundTripperFunc(func(request *http.Request) (*http.Response, error) {
		return &http.Response{
			StatusCode: http.StatusOK,
			Header: make(http.Header),
			Body: diagnosticErrorReadCloser{err: bodyErr},
			Request: request,
		}, nil
	})}
	_, fetchErr := (&HTTPResourceLoader{Client: client}).Fetch(context.Background(), ResourceRequest{
		URL: requestURL, Kind: ResourceKindDocument,
	}, 1024, NewResourceBudget(1024))
	if fetchErr == nil { t.Fatal("Fetch unexpectedly succeeded") }
	if strings.Contains(fetchErr.Error(), "body-secret") {
		t.Fatalf("response body diagnostic leaked URL password: %v", fetchErr)
	}
	if !strings.Contains(fetchErr.Error(), "bob:xxxxx@example.test") {
		t.Fatalf("response body diagnostic lost sanitized URL context: %v", fetchErr)
	}
	if !errors.Is(fetchErr, cause) {
		t.Fatalf("response body diagnostic lost its underlying cause: %v", fetchErr)
	}
}


func TestRedactResourceFetchErrorSanitizesJoinedURLCauses(t *testing.T) {
	firstCause := errors.New("first transport cause")
	secondCause := errors.New("second transport cause")
	thirdCause := errors.New("malformed authority cause")
	fourthCause := errors.New("nested malformed authority cause")
	nested := errors.Join(
		fmt.Errorf("nested failure: %w", &url.Error{Op: "redirect", URL: "http://dave:fourth-secret@example.test:bad/nested", Err: fourthCause}),
	)
	joined := errors.Join(
		&url.Error{Op: "fetch", URL: "https://alice:first-secret@example.test/one", Err: firstCause},
		fmt.Errorf("secondary failure: %w", &url.Error{Op: "redirect", URL: "https://bob:second-secret@example.test/two", Err: secondCause}),
		fmt.Errorf("tertiary failure: %w", &url.Error{Op: "redirect", URL: "http://carol:third-secret@example.test:bad/path", Err: thirdCause}),
		&url.Error{Op: "outer", URL: "https://outer-user:outer-secret@example.test/wrapper", Err: nested},
	)
	_, err := fetchResource(context.Background(), resourceFetcherFunc(func(context.Context, ResourceRequest, int64, *ResourceBudget) (*ResourceResponse, error) {
		return nil, fmt.Errorf("aggregate wrapper: %w", joined)
	}), ResourceRequest{}, 1024, nil)
	if err == nil { t.Fatal("fetchResource unexpectedly succeeded") }
	message := err.Error()
	for _, secret := range []string{"first-secret", "second-secret", "third-secret", "fourth-secret", "outer-secret", "carol", "dave", "example.test:bad"} {
		if strings.Contains(message, secret) {
			t.Fatalf("joined resource diagnostic leaked sensitive URL text %q: %v", secret, err)
		}
	}
	for _, safe := range []string{"alice:xxxxx@example.test", "bob:xxxxx@example.test", "outer-user:xxxxx@example.test", "invalid URL"} {
		if !strings.Contains(message, safe) {
			t.Fatalf("joined resource diagnostic lost sanitized URL marker %q: %v", safe, err)
		}
	}
	if !errors.Is(err, firstCause) || !errors.Is(err, secondCause) || !errors.Is(err, thirdCause) || !errors.Is(err, fourthCause) {
		t.Fatalf("sanitized joined error lost a cause: %v", err)
	}
}


// TestPageStylesheetImportFailureRedactsURLPassword verifies that a
// credential-bearing imported stylesheet URL is redacted in main-page
// navigation errors.
func TestPageStylesheetImportFailureRedactsURLPassword(t *testing.T) {
	importURL := ""
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/page":
			_, _ = io.WriteString(w, `<!doctype html><html><head><link rel="stylesheet" href="/site.css"></head><body>candidate</body></html>`)
		case "/site.css":
			_, _ = io.WriteString(w, `@import url("`+importURL+`"); p { color: red; }`)
		case "/missing.css":
			http.Error(w, "missing imported stylesheet", http.StatusNotFound)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	importURL = strings.Replace(server.URL, "http://", "http://alice:super-secret@", 1) + "/missing.css"

	browser, err := New(WithHTTPClient(server.Client()))
	if err != nil {
		t.Fatalf("create browser: %v", err)
	}
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil {
		t.Fatalf("create page: %v", err)
	}
	err = page.Navigate(context.Background(), server.URL+"/page")
	if err == nil {
		t.Fatal("main-page navigation unexpectedly succeeded despite imported stylesheet HTTP 404")
	}
	message := err.Error()
	if !strings.Contains(message, "alice:xxxxx@") {
		t.Errorf("main-page navigation error = %q, want redacted imported stylesheet URL userinfo", message)
	}
	if strings.Contains(message, "super-secret") {
		t.Errorf("main-page navigation error leaked imported stylesheet URL password: %q", message)
	}
	if !strings.Contains(message, "missing.css") || !strings.Contains(message, "unexpected HTTP status 404") {
		t.Errorf("main-page navigation error = %q, want imported stylesheet URL and HTTP 404 context", message)
	}
}


// TestPageInlineStylesheetImportFailureRedactsURLPassword verifies that
// credential-bearing @import URLs in embedded style elements are redacted
// when their fetch fails during main-page navigation.
func TestPageInlineStylesheetImportFailureRedactsURLPassword(t *testing.T) {
	importURL := ""
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/page":
			_, _ = io.WriteString(w, `<!doctype html><html><head><style>@import url("`+importURL+`"); p { color: red; }</style></head><body>candidate</body></html>`)
		case "/missing.css":
			http.Error(w, "missing imported stylesheet", http.StatusNotFound)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	importURL = strings.Replace(server.URL, "http://", "http://alice:super-secret@", 1) + "/missing.css"

	browser, err := New(WithHTTPClient(server.Client()))
	if err != nil {
		t.Fatalf("create browser: %v", err)
	}
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil {
		t.Fatalf("create page: %v", err)
	}
	err = page.Navigate(context.Background(), server.URL+"/page")
	if err == nil {
		t.Fatal("main-page navigation unexpectedly succeeded despite embedded stylesheet import HTTP 404")
	}
	message := err.Error()
	if !strings.Contains(message, "alice:xxxxx@") {
		t.Errorf("main-page navigation error = %q, want redacted embedded import URL userinfo", message)
	}
	if strings.Contains(message, "super-secret") {
		t.Errorf("main-page navigation error leaked embedded import URL password: %q", message)
	}
	if !strings.Contains(message, "missing.css") || !strings.Contains(message, "unexpected HTTP status 404") {
		t.Errorf("main-page navigation error = %q, want embedded import URL and HTTP 404 context", message)
	}
}


// TestPageStylesheetImportRedirectFailureRedactsURLPassword verifies that
// redirect-loop errors from imported stylesheets retain safe URL context.
func TestPageStylesheetImportRedirectFailureRedactsURLPassword(t *testing.T) {
	importURL := ""
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/page":
			_, _ = io.WriteString(w, `<!doctype html><html><head><style>@import url("`+importURL+`");</style></head><body>candidate</body></html>`)
		case "/loop.css":
			http.Redirect(w, r, "/loop.css", http.StatusFound)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	importURL = strings.Replace(server.URL, "http://", "http://alice:super-secret@", 1) + "/loop.css"

	browser, err := New(WithHTTPClient(server.Client()))
	if err != nil {
		t.Fatalf("create browser: %v", err)
	}
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil {
		t.Fatalf("create page: %v", err)
	}
	err = page.Navigate(context.Background(), server.URL+"/page")
	if err == nil {
		t.Fatal("main-page navigation unexpectedly succeeded despite imported stylesheet redirect loop")
	}
	message := err.Error()
	if !strings.Contains(message, "alice:xxxxx@") {
		t.Errorf("main-page navigation error = %q, want redacted imported stylesheet URL userinfo", message)
	}
	if strings.Contains(message, "super-secret") {
		t.Errorf("main-page navigation error leaked imported stylesheet URL password: %q", message)
	}
	if !strings.Contains(message, "/loop.css") || !strings.Contains(strings.ToLower(message), "redirect") {
		t.Errorf("main-page navigation error = %q, want imported stylesheet redirect context", message)
	}
}


// TestPageNestedStylesheetImportRedirectFailureRedactsURLPassword verifies
// credential redaction when a nested CSS import fails in its redirect chain.
func TestPageNestedStylesheetImportRedirectFailureRedactsURLPassword(t *testing.T) {
	nestedImportURL := ""
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/page":
			_, _ = io.WriteString(w, `<!doctype html><html><head><link rel="stylesheet" href="/site.css"></head><body>candidate</body></html>`)
		case "/site.css":
			_, _ = io.WriteString(w, `@import url("`+nestedImportURL+`"); body { color: red; }`)
		case "/nested-loop.css":
			http.Redirect(w, r, "/nested-loop.css", http.StatusFound)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	nestedImportURL = strings.Replace(server.URL, "http://", "http://bob:nested-secret@", 1) + "/nested-loop.css"

	browser, err := New(WithHTTPClient(server.Client()))
	if err != nil {
		t.Fatalf("create browser: %v", err)
	}
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil {
		t.Fatalf("create page: %v", err)
	}
	err = page.Navigate(context.Background(), server.URL+"/page")
	if err == nil {
		t.Fatal("main-page navigation unexpectedly succeeded despite nested stylesheet import redirect loop")
	}
	message := err.Error()
	if !strings.Contains(message, "bob:xxxxx@") {
		t.Errorf("main-page navigation error = %q, want redacted nested import URL userinfo", message)
	}
	if strings.Contains(message, "nested-secret") {
		t.Errorf("main-page navigation error leaked nested import URL password: %q", message)
	}
	if !strings.Contains(message, "/nested-loop.css") || !strings.Contains(strings.ToLower(message), "redirect") {
		t.Errorf("main-page navigation error = %q, want nested import redirect context", message)
	}
}


// TestNavigateCSSImportDirectCycleStopsRecursion verifies a direct A -> B -> A
// import cycle terminates without refetching an ancestor or dropping rules
// parsed before the back-edge.
func TestNavigateCSSImportDirectCycleStopsRecursion(t *testing.T) {
	var rootHits, nestedHits atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/index.html":
			_, _ = io.WriteString(w, `<!doctype html><html><head><link rel="stylesheet" href="/root.css"></head><body><p class="root nested">cycle</p></body></html>`)
		case "/root.css":
			rootHits.Add(1)
			_, _ = io.WriteString(w, `@import url("/nested/child.css"); .root { color: green; }`)
		case "/nested/child.css":
			nestedHits.Add(1)
			_, _ = io.WriteString(w, `@import url("/root.css"); .nested { font-size: 17px; }`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	page := newInitializedPipelineTestPage(t, server.Client(), "css-import-direct-cycle-test")
	if err := page.Navigate(context.Background(), server.URL+"/index.html"); err != nil {
		t.Fatalf("Navigate: direct CSS import cycle should terminate: %v", err)
	}
	if got := rootHits.Load(); got != 1 {
		t.Errorf("root stylesheet requests = %d, want 1 (ancestor back-edge must not refetch)", got)
	}
	if got := nestedHits.Load(); got != 1 {
		t.Errorf("nested stylesheet requests = %d, want 1", got)
	}
	for _, check := range []struct{ selector, property, want string }{
		{".root", "color", "green"},
		{".nested", "font-size", "17px"},
	} {
		style, err := page.Document().ComputedStyle(check.selector)
		if err != nil {
			t.Errorf("ComputedStyle(%s): %v", check.selector, err)
			continue
		}
		if got, ok := style.Get(check.property); !ok || got != check.want {
			t.Errorf("%s %s = %q (present %v), want %q", check.selector, check.property, got, ok, check.want)
		}
	}
}


// TestResourceBudgetConcurrentVariableSizeReservationsAcrossDifferentDepths
// verifies that variable-sized direct and nested reservations share one root
// ceiling regardless of the number of intermediate budget levels.
func TestResourceBudgetConcurrentVariableSizeReservationsAcrossDifferentDepths(t *testing.T) {
	const (
		rootLimit = int64(113)
		workersPerPath = 128
	)
	root := NewResourceBudget(rootLimit)
	shallowBranch := newChildResourceBudget(rootLimit, root)
	shallowLeaf := newChildResourceBudget(rootLimit, shallowBranch)
	deepBranch := newChildResourceBudget(rootLimit, root)
	deepIntermediate := newChildResourceBudget(rootLimit, deepBranch)
	deepLeaf := newChildResourceBudget(rootLimit, deepIntermediate)

	budgets := []*ResourceBudget{root, shallowLeaf, deepLeaf}
	var acceptedBytes [3]atomic.Int64
	start := make(chan struct{})
	var wg sync.WaitGroup
	for path, budget := range budgets {
		for worker := 0; worker < workersPerPath; worker++ {
			size := int64(worker%7 + 1)
			wg.Add(1)
			go func(index int, target *ResourceBudget, n int64) {
				defer wg.Done()
				<-start
				if target.Reserve(n) {
					acceptedBytes[index].Add(n)
				}
			}(path, budget, size)
		}
	}
	close(start)
	wg.Wait()

	direct := acceptedBytes[0].Load()
	shallow := acceptedBytes[1].Load()
	deep := acceptedBytes[2].Load()
	if total := direct + shallow + deep; total != root.Used() {
		t.Fatalf("accepted bytes across paths = %d (direct=%d shallow=%d deep=%d), root usage = %d", total, direct, shallow, deep, root.Used())
	}
	if got := root.Used(); got <= 0 || got > rootLimit {
		t.Errorf("root usage = %d, want a positive value no greater than limit %d", got, rootLimit)
	}
	if got := shallowLeaf.Used(); got != shallow || shallowBranch.Used() != shallow {
		t.Errorf("shallow path accounting leaf/branch/accepted = %d/%d/%d", got, shallowBranch.Used(), shallow)
	}
	if got := deepLeaf.Used(); got != deep || deepIntermediate.Used() != deep || deepBranch.Used() != deep {
		t.Errorf("deep path accounting leaf/intermediate/branch/accepted = %d/%d/%d/%d", got, deepIntermediate.Used(), deepBranch.Used(), deep)
	}

	before := [6]int64{
		root.Used(), shallowBranch.Used(), shallowLeaf.Used(),
		deepBranch.Used(), deepIntermediate.Used(), deepLeaf.Used(),
	}
	if root.Reserve(rootLimit) || shallowLeaf.Reserve(rootLimit) || deepLeaf.Reserve(rootLimit) {
		t.Fatal("a reservation path accepted an oversized request after contention")
	}
	after := [6]int64{
		root.Used(), shallowBranch.Used(), shallowLeaf.Used(),
		deepBranch.Used(), deepIntermediate.Used(), deepLeaf.Used(),
	}
	if after != before {
		t.Errorf("budget accounting changed after rejected reservations: before=%v after=%v", before, after)
	}
}
