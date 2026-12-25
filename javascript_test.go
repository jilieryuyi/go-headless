package goheadless

import (
	"context"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	js "github.com/jilieryuyi/go-headless/js"
)

// Stage 835: a bridge must only resolve host objects it created itself.
func TestJSDOMBridgeRejectsForeignAndPlainObjects(t *testing.T) {
	document, err := parseDocument(strings.NewReader(`<html><body><p id="target">value</p></body></html>`))
	if err != nil { t.Fatal(err) }

	runtime := js.New()
	bridge := newJSDOMBridge(runtime, document, NewStorage(), NewStorage())
	if err := bridge.install(); err != nil { t.Fatalf("install bridge: %v", err) }

	element := document.GetElementByID("target")
	wrapped := bridge.elementValue(element)
	if got := bridge.elementFromValue(wrapped); got != element {
		t.Fatal("bridge did not resolve its own wrapper to the original Element")
	}
	if got := bridge.elementFromValue(runtime.NewObject()); got != nil {
		t.Fatal("bridge accepted a plain JavaScript object as an Element")
	}

	foreignRuntime := js.New()
	foreignObject := foreignRuntime.NewObject()
	if got := bridge.elementFromValue(foreignObject); got != nil {
		t.Fatal("bridge accepted an object created by a different Runtime")
	}
}

 // BenchmarkJSDOMBridgeRealmInitialization measures fresh Realm/Bridge setup
 // plus lazy wrapper materialization for a stable 256-element DOM fixture.
func BenchmarkJSDOMBridgeRealmInitialization(b *testing.B) {
	markup := "<html><body>" + strings.Repeat(`<div class="item">value</div>`, 256) + "</body></html>"
	b.ReportAllocs()
	b.SetBytes(int64(len(markup)))
	for i := 0; i < b.N; i++ {
		document, err := parseDocument(strings.NewReader(markup))
		if err != nil { b.Fatal(err) }
		runtime := js.New()
		bridge := newJSDOMBridge(runtime, document, NewStorage(), NewStorage())
		if err := bridge.install(); err != nil { b.Fatal(err) }
		for _, element := range document.GetElementsByTagName("div") {
			bridge.elementValue(element)
		}
	}
}


// Stage 2812: closing a browser event loop discards pending work and makes
// subsequent task or microtask checkpoints fail without invoking callbacks.
func TestBrowserEventLoopCloseDiscardsPendingWork(t *testing.T) {
	loop := &browserEventLoop{}
	calls := 0
	task := func(context.Context) error {
		calls++
		return nil
	}
	if err := loop.enqueueTask(task); err != nil {
		t.Fatalf("enqueue task: %v", err)
	}
	if err := loop.enqueueMicrotask(task); err != nil {
		t.Fatalf("enqueue microtask: %v", err)
	}

	loop.close()
	if len(loop.tasks) != 0 || len(loop.microtasks) != 0 {
		t.Fatalf("closed event loop retained queued work: tasks=%d microtasks=%d", len(loop.tasks), len(loop.microtasks))
	}
	if _, err := loop.runNextTask(context.Background()); err == nil {
		t.Fatal("runNextTask after close succeeded")
	}
	if err := loop.performMicrotaskCheckpoint(context.Background()); err == nil {
		t.Fatal("performMicrotaskCheckpoint after close succeeded")
	}
	if err := loop.waitForRuntimeJobs(context.Background()); err == nil {
		t.Fatal("waitForRuntimeJobs after close succeeded")
	}
	if err := loop.enqueueTask(task); err == nil {
		t.Fatal("enqueueTask after close succeeded")
	}
	if err := loop.enqueueMicrotask(task); err == nil {
		t.Fatal("enqueueMicrotask after close succeeded")
	}
	if calls != 0 {
		t.Fatalf("closed event loop invoked %d queued callbacks, want 0", calls)
	}
}


// Stage 2813: async Runtime notifications may race with owner shutdown.
// A retired event loop must not accept any further wake signals.
func TestBrowserEventLoopNotifyRuntimeJobsRacesWithClose(t *testing.T) {
	loop := &browserEventLoop{}
	const workers = 16
	var wg sync.WaitGroup
	wg.Add(workers)
	for i := 0; i < workers; i++ {
		go func() {
			defer wg.Done()
			for j := 0; j < 100; j++ {
				loop.notifyRuntimeJobs()
			}
		}()
	}
	loop.close()
	wg.Wait()

	// A closed channel remains readable forever. Consume at most its
	// buffered notification plus one receive that observes closure.
	if loop.wake == nil {
		t.Fatal("close did not initialize the Runtime wake channel")
	}
	closed := false
	for i := 0; i <= cap(loop.wake); i++ {
		_, open := <-loop.wake
		if !open {
			closed = true
			break
		}
	}
	if !closed {
		t.Fatal("Runtime wake channel was not closed after event-loop shutdown")
	}

	// A post-close notification must be ignored without reopening or sending
	// to the closed channel (which would panic).
	loop.notifyRuntimeJobs()
	select {
	case _, open := <-loop.wake:
		if open {
			t.Fatal("closed event loop accepted a Runtime wake notification")
		}
	default:
		t.Fatal("closed Runtime wake channel unexpectedly became unreadable")
	}
}


// Stage 2814: detaching a Runtime notifier waits for any callback that was
// already copied by an asynchronous enqueue, and prevents later invocations.
func TestRuntimeJobNotifierCloseWaitsForInFlightCallback(t *testing.T) {
	started := make(chan struct{})
	release := make(chan struct{})
	closed := make(chan struct{})
	var calls atomic.Int32
	notifier := newRuntimeJobNotifier(func() {
		calls.Add(1)
		close(started)
		<-release
	})

	go notifier.signal()
	<-started

	go func() {
		notifier.close()
		close(closed)
	}()
	select {
	case <-closed:
		t.Fatal("notifier close returned while a callback was still running")
	default:
	}

	close(release)
	<-closed
	notifier.signal()
	if got := calls.Load(); got != 1 {
		t.Fatalf("notifier callback count = %d, want 1", got)
	}
}
