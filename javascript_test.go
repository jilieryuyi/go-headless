package goheadless

import (
	"context"
	"errors"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	js "github.com/jilieryuyi/go-headless/js"
)

// Stage 3594: runtime interruption and stack exhaustion are execution-control
// failures, not recoverable classic-script exceptions.
func TestClassicScriptFailureClassificationKeepsRuntimeControlErrorsFatal(t *testing.T) {
	if isRecoverableClassicScriptFailure(&js.InterruptedError{}) {
		t.Fatal("Goja InterruptedError must remain fatal even without a context error")
	}
	if isRecoverableClassicScriptFailure(&js.StackOverflowError{}) {
		t.Fatal("Goja StackOverflowError must remain fatal")
	}
	if isRecoverableClassicScriptFailure(context.Canceled) {
		t.Fatal("context cancellation must remain fatal")
	}
	if isRecoverableClassicScriptFailure(context.DeadlineExceeded) {
		t.Fatal("context deadline must remain fatal")
	}
	if !isRecoverableClassicScriptFailure(errors.New("ordinary script exception")) {
		t.Fatal("ordinary script exception should remain recoverable")
	}
}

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
	start := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(workers + 1)
	for i := 0; i < workers; i++ {
		go func() {
			defer wg.Done()
			<-start
			for j := 0; j < 100; j++ {
				loop.notifyRuntimeJobs()
			}
		}()
	}

	// Release notifiers and shutdown together so both sides contend for
	// wakeMu. close must serialize the closed-state transition with sends.
	go func() {
		defer wg.Done()
		<-start
		loop.close()
	}()
	close(start)
	wg.Wait()

	loop.wakeMu.Lock()
	closed := loop.closed
	wake := loop.wake
	loop.wakeMu.Unlock()
	if !closed {
		t.Fatal("event loop did not enter the closed state")
	}
	if wake == nil {
		t.Fatal("close did not initialize the Runtime wake channel")
	}

	// The buffer can contain at most one notification. Consume at most that
	// notification and the receive that observes channel closure.
	observedClosed := false
	for i := 0; i < 2; i++ {
		select {
		case _, open := <-wake:
			if !open {
				observedClosed = true
			}
		default:
			t.Fatal("Runtime wake channel was neither buffered nor closed")
		}
		if observedClosed {
			break
		}
	}
	if !observedClosed {
		t.Fatal("Runtime wake channel remained open after event-loop shutdown")
	}

	// A post-close notification must be ignored without sending to the
	// closed channel (which would panic).
	loop.notifyRuntimeJobs()
	select {
	case _, open := <-wake:
		if open {
			t.Fatal("closed event loop accepted a Runtime wake notification")
		}
	default:
		t.Fatal("closed Runtime wake channel unexpectedly became unreadable")
	}
}


// Stage 3403: concurrent signal and close operations must serialize, and
// no callback may begin after close has returned.
func TestRuntimeJobNotifierConcurrentSignalAndClose(t *testing.T) {
	const iterations = 64
	const signalWorkers = 16
	const closeWorkers = 8

	for iteration := 0; iteration < iterations; iteration++ {
		var calls atomic.Int32
		notifier := newRuntimeJobNotifier(func() {
			calls.Add(1)
		})
		start := make(chan struct{})
		var workers sync.WaitGroup
		workers.Add(signalWorkers + closeWorkers)

		for worker := 0; worker < signalWorkers; worker++ {
			go func() {
				defer workers.Done()
				<-start
				for signal := 0; signal < 32; signal++ {
					notifier.signal()
				}
			}()
		}
		for worker := 0; worker < closeWorkers; worker++ {
			go func() {
				defer workers.Done()
				<-start
				notifier.close()
			}()
		}

		close(start)
		done := make(chan struct{})
		go func() {
			workers.Wait()
			close(done)
		}()
		select {
		case <-done:
		case <-time.After(time.Second):
			t.Fatalf("iteration %d: concurrent signal/close workers did not finish", iteration)
		}

		callsAfterClose := calls.Load()
		for signal := 0; signal < 32; signal++ {
			notifier.signal()
		}
		if got := calls.Load(); got != callsAfterClose {
			t.Fatalf("iteration %d: callback count after close = %d, want unchanged %d", iteration, got, callsAfterClose)
		}
	}
}

// Stage 2814: detaching a Runtime notifier waits for any callback that was
// already copied by an asynchronous enqueue, and prevents later invocations.
// TestRuntimeJobNotifierConcurrentCloseWaitsForCallback verifies every
// concurrent close caller waits until an in-flight notification callback exits.
func TestRuntimeJobNotifierConcurrentCloseWaitsForCallback(t *testing.T) {
	const closeWorkers = 8
	started := make(chan struct{})
	release := make(chan struct{})
	var calls atomic.Int32
	notifier := newRuntimeJobNotifier(func() {
		calls.Add(1)
		close(started)
		<-release
	})

	go notifier.signal()
	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("notification callback did not start")
	}

	closeResults := make(chan struct{}, closeWorkers)
	closeStarted := make(chan struct{}, closeWorkers)
	for worker := 0; worker < closeWorkers; worker++ {
		go func() {
			closeStarted <- struct{}{}
			notifier.close()
			closeResults <- struct{}{}
		}()
	}
	for worker := 0; worker < closeWorkers; worker++ {
		select {
		case <-closeStarted:
		case <-time.After(time.Second):
			t.Fatal("concurrent close caller did not start")
		}
	}
	select {
	case <-closeResults:
		t.Fatal("a close caller returned while the callback was still running")
	case <-time.After(10 * time.Millisecond):
	}

	close(release)
	for worker := 0; worker < closeWorkers; worker++ {
		select {
		case <-closeResults:
		case <-time.After(time.Second):
			t.Fatal("concurrent close caller did not finish after callback exit")
		}
	}
	notifier.signal()
	if got := calls.Load(); got != 1 {
		t.Fatalf("notification callback count = %d, want 1", got)
	}
}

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


// Stage 3336: closing the EventLoop from a rejectionhandled dispatch must
// stop the current handled-notification batch and release retained Promise state.
func TestBrowserEventLoopCloseDuringHandledRejectionDispatchStopsBatch(t *testing.T) {
	runtime := js.New()
	first, _, _ := runtime.NewPromise()
	second, _, _ := runtime.NewPromise()

	loop := &browserEventLoop{
		pendingPromiseRejections: map[*js.Promise]js.Value{
			first:  runtime.ToValue("first"),
			second: runtime.ToValue("second"),
		},
		reportedPromiseRejections: map[*js.Promise]js.Value{
			first:  runtime.ToValue("first"),
			second: runtime.ToValue("second"),
		},
		handledPromiseSet: map[*js.Promise]struct{}{
			first:  {},
			second: {},
		},
		unhandledPromiseRejections: []browserPromiseRejection{
			{Promise: first, Reason: runtime.ToValue("first")},
		},
		handledPromiseRejections: []browserPromiseRejection{
			{Promise: first, Reason: runtime.ToValue("first")},
			{Promise: second, Reason: runtime.ToValue("second")},
		},
		pendingHandledPromiseRejections: []browserPromiseRejection{
			{Promise: first, Reason: runtime.ToValue("first")},
			{Promise: second, Reason: runtime.ToValue("second")},
		},
	}

	dispatches := 0
	loop.dispatchPromiseRejection = func(event string, _ browserPromiseRejection) bool {
		if event != "rejectionhandled" {
			t.Fatalf("dispatch event = %q, want rejectionhandled", event)
		}
		dispatches++
		if dispatches == 1 {
			loop.close()
		}
		return false
	}

	loop.flushPromiseRejections()

	if dispatches != 1 {
		t.Fatalf("rejectionhandled dispatches = %d, want 1 after reentrant close", dispatches)
	}
	if !loop.closed {
		t.Fatal("dispatch callback did not close the EventLoop")
	}
	if len(loop.pendingHandledPromiseRejections) != 0 ||
		len(loop.handledPromiseRejections) != 0 ||
		len(loop.unhandledPromiseRejections) != 0 ||
		len(loop.pendingPromiseRejections) != 0 ||
		len(loop.reportedPromiseRejections) != 0 ||
		len(loop.handledPromiseSet) != 0 {
		t.Fatal("EventLoop retained Promise lifecycle state after reentrant close")
	}
}


// Stage 3337: an unhandledrejection listener may synchronously retire its
// EventLoop; shutdown must suppress the host fallback reporter as well.
func TestBrowserEventLoopCloseDuringUnhandledRejectionDispatchStopsFallback(t *testing.T) {
	runtime := js.New()
	promise, _, _ := runtime.NewPromise()
	reason := runtime.ToValue("unhandled")
	loop := &browserEventLoop{
		pendingPromiseRejections: map[*js.Promise]js.Value{
			promise: reason,
		},
		pendingPromiseRejectionOrder: []*js.Promise{promise},
	}
	fallbackCalls := 0
	loop.reportUnhandledPromiseRejection = func(browserPromiseRejection) {
		fallbackCalls++
	}
	dispatches := 0
	loop.dispatchPromiseRejection = func(event string, _ browserPromiseRejection) bool {
		if event != "unhandledrejection" {
			t.Fatalf("dispatch event = %q, want unhandledrejection", event)
		}
		dispatches++
		loop.close()
		return false
	}

	loop.flushPromiseRejections()

	if dispatches != 1 {
		t.Fatalf("unhandledrejection dispatches = %d, want 1", dispatches)
	}
	if fallbackCalls != 0 {
		t.Fatalf("host fallback reporter calls = %d, want 0 after close", fallbackCalls)
	}
	if !loop.closed {
		t.Fatal("dispatch callback did not close the EventLoop")
	}
	if len(loop.pendingPromiseRejections) != 0 ||
		len(loop.pendingPromiseRejectionOrder) != 0 ||
		len(loop.reportedPromiseRejections) != 0 ||
		len(loop.unhandledPromiseRejections) != 0 ||
		len(loop.pendingHandledPromiseRejections) != 0 {
		t.Fatal("EventLoop retained Promise lifecycle state after reentrant close")
	}
}


// Stage 3338: canceling unhandledrejection suppresses only the host fallback;
// the reported Promise remains tracked until its later handled transition.
func TestBrowserEventLoopCanceledUnhandledRejectionKeepsLifecycleState(t *testing.T) {
	runtime := js.New()
	promise, _, _ := runtime.NewPromise()
	reason := runtime.ToValue("canceled")
	loop := &browserEventLoop{
		pendingPromiseRejections: map[*js.Promise]js.Value{
			promise: reason,
		},
		pendingPromiseRejectionOrder: []*js.Promise{promise},
	}
	fallbackCalls := 0
	loop.reportUnhandledPromiseRejection = func(browserPromiseRejection) {
		fallbackCalls++
	}
	dispatches := 0
	loop.dispatchPromiseRejection = func(event string, rejection browserPromiseRejection) bool {
		if event != "unhandledrejection" {
			t.Fatalf("dispatch event = %q, want unhandledrejection", event)
		}
		if rejection.Promise != promise || rejection.Reason.String() != reason.String() {
			t.Fatal("dispatch received the wrong Promise rejection")
		}
		dispatches++
		return true
	}

	loop.flushPromiseRejections()

	if dispatches != 1 {
		t.Fatalf("unhandledrejection dispatches = %d, want 1", dispatches)
	}
	if fallbackCalls != 0 {
		t.Fatalf("host fallback reporter calls = %d, want 0 for canceled event", fallbackCalls)
	}
	if len(loop.pendingPromiseRejections) != 0 {
		t.Fatalf("pending rejection count = %d, want 0 after dispatch", len(loop.pendingPromiseRejections))
	}
	if got := loop.reportedPromiseRejections[promise]; got.String() != reason.String() {
		t.Fatal("canceled event did not retain the reported Promise reason")
	}
	if len(loop.unhandledPromiseRejections) != 1 {
		t.Fatalf("unhandled rejection diagnostics = %d, want 1", len(loop.unhandledPromiseRejections))
	}

	loop.trackPromiseRejection(promise, js.PromiseRejectionHandle)
	if _, retained := loop.reportedPromiseRejections[promise]; retained {
		t.Fatal("handled transition retained the reported Promise")
	}
	if len(loop.pendingHandledPromiseRejections) != 1 {
		t.Fatalf("pending handled notifications = %d, want 1", len(loop.pendingHandledPromiseRejections))
	}
}


// Stage 3339: repeated tracker callbacks for one Promise must remain
// idempotent, and a handler attached before the checkpoint cancels reporting.
func TestBrowserEventLoopDeduplicatesPendingPromiseRejection(t *testing.T) {
	runtime := js.New()
	promise, _, reject := runtime.NewPromise()
	reason := runtime.ToValue("duplicate")
	reject(reason)

	loop := &browserEventLoop{}
	loop.trackPromiseRejection(promise, js.PromiseRejectionReject)
	loop.trackPromiseRejection(promise, js.PromiseRejectionReject)

	if len(loop.pendingPromiseRejections) != 1 {
		t.Fatalf("pending rejection count = %d, want 1", len(loop.pendingPromiseRejections))
	}
	if len(loop.pendingPromiseRejectionOrder) != 1 || loop.pendingPromiseRejectionOrder[0] != promise {
		t.Fatalf("pending rejection order = %#v, want one entry for the Promise", loop.pendingPromiseRejectionOrder)
	}

	loop.trackPromiseRejection(promise, js.PromiseRejectionHandle)
	loop.trackPromiseRejection(promise, js.PromiseRejectionReject)

	if len(loop.pendingPromiseRejections) != 0 {
		t.Fatalf("pending rejection count after handling = %d, want 0", len(loop.pendingPromiseRejections))
	}
	if len(loop.pendingPromiseRejectionOrder) != 0 {
		t.Fatalf("pending rejection order after handling = %d, want 0", len(loop.pendingPromiseRejectionOrder))
	}
	if _, retained := loop.handledPromiseSet[promise]; !retained {
		t.Fatal("handled Promise was not retained in the deduplication set")
	}

	dispatches := 0
	loop.dispatchPromiseRejection = func(string, browserPromiseRejection) bool {
		dispatches++
		return false
	}
	fallbackCalls := 0
	loop.reportUnhandledPromiseRejection = func(browserPromiseRejection) {
		fallbackCalls++
	}

	loop.flushPromiseRejections()

	if dispatches != 0 || fallbackCalls != 0 {
		t.Fatalf("prematurely handled Promise produced dispatches=%d fallback calls=%d, want 0", dispatches, fallbackCalls)
	}
	if len(loop.pendingPromiseRejections) != 0 || len(loop.pendingPromiseRejectionOrder) != 0 {
		t.Fatal("flush retained a canceled pending Promise rejection")
	}
}


// Stage 3340: pending rejection tracking is bounded and overflow is counted.
func TestBrowserEventLoopBoundsPendingPromiseRejections(t *testing.T) {
	runtime := js.New()
	loop := &browserEventLoop{}
	const overflow = 1
	promises := make([]*js.Promise, maxReportedMicrotaskErrors+overflow)
	for i := range promises {
		promise, _, reject := runtime.NewPromise()
		reject(runtime.ToValue(i))
		promises[i] = promise
		loop.trackPromiseRejection(promise, js.PromiseRejectionReject)
	}

	if got := len(loop.pendingPromiseRejections); got != maxReportedMicrotaskErrors {
		t.Fatalf("pending rejection count = %d, want cap %d", got, maxReportedMicrotaskErrors)
	}
	if got := len(loop.pendingPromiseRejectionOrder); got != maxReportedMicrotaskErrors {
		t.Fatalf("pending rejection order length = %d, want cap %d", got, maxReportedMicrotaskErrors)
	}
	if loop.droppedPromiseRejectionEvents != overflow {
		t.Fatalf("dropped rejection events = %d, want %d", loop.droppedPromiseRejectionEvents, overflow)
	}
	for i, promise := range promises[:maxReportedMicrotaskErrors] {
		if loop.pendingPromiseRejectionOrder[i] != promise {
			t.Fatalf("pending rejection order[%d] does not preserve tracker order", i)
		}
	}
	if _, retained := loop.pendingPromiseRejections[promises[maxReportedMicrotaskErrors]]; retained {
		t.Fatal("overflow Promise was retained in the pending map")
	}

	dispatches := 0
	loop.dispatchPromiseRejection = func(event string, rejection browserPromiseRejection) bool {
		if event != "unhandledrejection" {
			t.Fatalf("dispatch event = %q, want unhandledrejection", event)
		}
		dispatches++
		return true
	}
	loop.flushPromiseRejections()

	if dispatches != maxReportedMicrotaskErrors {
		t.Fatalf("unhandledrejection dispatches = %d, want %d", dispatches, maxReportedMicrotaskErrors)
	}
	if len(loop.pendingPromiseRejections) != 0 || len(loop.pendingPromiseRejectionOrder) != 0 {
		t.Fatal("flush retained pending Promise rejection state")
	}
	if len(loop.unhandledPromiseRejections) != maxReportedMicrotaskErrors {
		t.Fatalf("unhandled rejection diagnostics = %d, want %d", len(loop.unhandledPromiseRejections), maxReportedMicrotaskErrors)
	}
}


// Stage 3341: handled Promise history, deduplication, and notifications are
// bounded independently when a burst exceeds the lifecycle retention limit.
func TestBrowserEventLoopBoundsHandledPromiseLifecycle(t *testing.T) {
	runtime := js.New()
	loop := &browserEventLoop{
		reportedPromiseRejections: make(map[*js.Promise]js.Value),
	}
	promises := make([]*js.Promise, maxReportedMicrotaskErrors+1)
	for i := range promises {
		promise, _, _ := runtime.NewPromise()
		promises[i] = promise
		loop.reportedPromiseRejections[promise] = runtime.ToValue(i)
	}

	for _, promise := range promises {
		loop.trackPromiseRejection(promise, js.PromiseRejectionHandle)
	}

	if got := len(loop.handledPromiseSet); got != maxReportedMicrotaskErrors {
		t.Fatalf("handled Promise set size = %d, want cap %d", got, maxReportedMicrotaskErrors)
	}
	if got := len(loop.handledPromiseRejections); got != maxReportedMicrotaskErrors {
		t.Fatalf("handled rejection history size = %d, want cap %d", got, maxReportedMicrotaskErrors)
	}
	if got := len(loop.pendingHandledPromiseRejections); got != maxReportedMicrotaskErrors {
		t.Fatalf("pending handled notification count = %d, want cap %d", got, maxReportedMicrotaskErrors)
	}
	if len(loop.reportedPromiseRejections) != 0 {
		t.Fatalf("reported Promise records = %d, want 0 after handled transitions", len(loop.reportedPromiseRejections))
	}
	if loop.droppedPromiseRejectionEvents != 1 {
		t.Fatalf("dropped handled notifications = %d, want 1", loop.droppedPromiseRejectionEvents)
	}
	for i, promise := range promises[:maxReportedMicrotaskErrors] {
		if _, retained := loop.handledPromiseSet[promise]; !retained {
			t.Fatalf("handled Promise %d missing from deduplication set", i)
		}
	}
	if _, retained := loop.handledPromiseSet[promises[maxReportedMicrotaskErrors]]; retained {
		t.Fatal("overflow Promise unexpectedly retained in handled deduplication set")
	}

	dispatches := 0
	loop.dispatchPromiseRejection = func(event string, rejection browserPromiseRejection) bool {
		if event != "rejectionhandled" {
			t.Fatalf("dispatch event = %q, want rejectionhandled", event)
		}
		dispatches++
		return false
	}
	loop.flushPromiseRejections()
	if dispatches != maxReportedMicrotaskErrors {
		t.Fatalf("rejectionhandled dispatches = %d, want %d", dispatches, maxReportedMicrotaskErrors)
	}
	if len(loop.pendingHandledPromiseRejections) != 0 {
		t.Fatal("flush retained pending handled notifications")
	}
}


// Stage 3342: a saturated handled set must not interfere with cancellation
// of an already-pending rejection or the FIFO order of neighboring entries.
func TestBrowserEventLoopCancelsPendingRejectionWhenHandledSetIsFull(t *testing.T) {
	runtime := js.New()
	loop := &browserEventLoop{}

	for i := 0; i < maxReportedMicrotaskErrors; i++ {
		promise, _, _ := runtime.NewPromise()
		loop.trackPromiseRejection(promise, js.PromiseRejectionHandle)
	}
	if got := len(loop.handledPromiseSet); got != maxReportedMicrotaskErrors {
		t.Fatalf("handled Promise set size = %d, want cap %d", got, maxReportedMicrotaskErrors)
	}

	promises := make([]*js.Promise, 3)
	for i := range promises {
		promise, _, reject := runtime.NewPromise()
		reject(runtime.ToValue(i))
		promises[i] = promise
		loop.trackPromiseRejection(promise, js.PromiseRejectionReject)
	}
	loop.trackPromiseRejection(promises[1], js.PromiseRejectionHandle)

	if got := len(loop.pendingPromiseRejections); got != 2 {
		t.Fatalf("pending rejection count after cancellation = %d, want 2", got)
	}
	if got := len(loop.pendingPromiseRejectionOrder); got != 2 {
		t.Fatalf("pending rejection order length after cancellation = %d, want 2", got)
	}
	if loop.pendingPromiseRejectionOrder[0] != promises[0] || loop.pendingPromiseRejectionOrder[1] != promises[2] {
		t.Fatalf("pending rejection order after cancellation = %#v, want first and third Promises", loop.pendingPromiseRejectionOrder)
	}
	if cap(loop.pendingPromiseRejectionOrder) > 2 {
		if stale := loop.pendingPromiseRejectionOrder[:cap(loop.pendingPromiseRejectionOrder)][2]; stale != nil {
			t.Fatal("canceled Promise remains in the pending order slice backing array")
		}
	}
	if _, retained := loop.pendingPromiseRejections[promises[1]]; retained {
		t.Fatal("handled Promise remains in pending rejection map")
	}

	var dispatched []*js.Promise
	loop.dispatchPromiseRejection = func(event string, rejection browserPromiseRejection) bool {
		if event != "unhandledrejection" {
			t.Fatalf("dispatch event = %q, want unhandledrejection", event)
		}
		dispatched = append(dispatched, rejection.Promise)
		return true
	}
	loop.flushPromiseRejections()
	if len(dispatched) != 2 || dispatched[0] != promises[0] || dispatched[1] != promises[2] {
		t.Fatalf("dispatched Promise order = %#v, want first and third Promises in FIFO order", dispatched)
	}
}


// Stage 3343: repeated handled tracker callbacks for one reported Promise
// must not duplicate its diagnostic history or queued notification.
func TestBrowserEventLoopDeduplicatesHandledPromiseRejection(t *testing.T) {
	runtime := js.New()
	promise, _, _ := runtime.NewPromise()
	loop := &browserEventLoop{
		reportedPromiseRejections: map[*js.Promise]js.Value{
			promise: runtime.ToValue("rejected"),
		},
	}

	for i := 0; i < 3; i++ {
		loop.trackPromiseRejection(promise, js.PromiseRejectionHandle)
	}

	if len(loop.reportedPromiseRejections) != 0 {
		t.Fatalf("reported Promise records = %d, want 0", len(loop.reportedPromiseRejections))
	}
	if len(loop.handledPromiseSet) != 1 {
		t.Fatalf("handled Promise set size = %d, want 1", len(loop.handledPromiseSet))
	}
	if len(loop.handledPromiseRejections) != 1 {
		t.Fatalf("handled rejection history size = %d, want 1", len(loop.handledPromiseRejections))
	}
	if len(loop.pendingHandledPromiseRejections) != 1 {
		t.Fatalf("pending handled notification count = %d, want 1", len(loop.pendingHandledPromiseRejections))
	}
	if loop.droppedPromiseRejectionEvents != 0 {
		t.Fatalf("dropped rejection events = %d, want 0", loop.droppedPromiseRejectionEvents)
	}

	dispatches := 0
	loop.dispatchPromiseRejection = func(event string, rejection browserPromiseRejection) bool {
		if event != "rejectionhandled" {
			t.Fatalf("dispatch event = %q, want rejectionhandled", event)
		}
		if rejection.Promise != promise {
			t.Fatal("rejectionhandled dispatched for a different Promise")
		}
		dispatches++
		return false
	}
	loop.flushPromiseRejections()
	loop.flushPromiseRejections()
	if dispatches != 1 {
		t.Fatalf("rejectionhandled dispatches = %d, want 1", dispatches)
	}
	if len(loop.pendingHandledPromiseRejections) != 0 {
		t.Fatal("flush retained handled notifications")
	}
}


// Stage 3344: handled notification order follows tracker transitions rather
// than Promise creation order or nondeterministic map iteration.
func TestBrowserEventLoopPreservesHandledPromiseNotificationOrder(t *testing.T) {
	runtime := js.New()
	first, _, _ := runtime.NewPromise()
	second, _, _ := runtime.NewPromise()
	third, _, _ := runtime.NewPromise()
	loop := &browserEventLoop{
		reportedPromiseRejections: map[*js.Promise]js.Value{
			first:  runtime.ToValue("first"),
			second: runtime.ToValue("second"),
			third:  runtime.ToValue("third"),
		},
	}

	// Deliberately handle in reverse/non-creation order.
	for _, promise := range []*js.Promise{third, first, second} {
		loop.trackPromiseRejection(promise, js.PromiseRejectionHandle)
	}

	want := []*js.Promise{third, first, second}
	if len(loop.handledPromiseRejections) != len(want) {
		t.Fatalf("handled history length = %d, want %d", len(loop.handledPromiseRejections), len(want))
	}
	if len(loop.pendingHandledPromiseRejections) != len(want) {
		t.Fatalf("pending handled notification count = %d, want %d", len(loop.pendingHandledPromiseRejections), len(want))
	}
	for i, promise := range want {
		if loop.handledPromiseRejections[i].Promise != promise {
			t.Fatalf("handled history[%d] = %p, want %p", i, loop.handledPromiseRejections[i].Promise, promise)
		}
		if loop.pendingHandledPromiseRejections[i].Promise != promise {
			t.Fatalf("pending handled notification[%d] = %p, want %p", i, loop.pendingHandledPromiseRejections[i].Promise, promise)
		}
	}

	var dispatched []*js.Promise
	loop.dispatchPromiseRejection = func(event string, rejection browserPromiseRejection) bool {
		if event != "rejectionhandled" {
			t.Fatalf("dispatch event = %q, want rejectionhandled", event)
		}
		dispatched = append(dispatched, rejection.Promise)
		return false
	}
	loop.flushPromiseRejections()
	if len(dispatched) != len(want) {
		t.Fatalf("rejectionhandled dispatch count = %d, want %d", len(dispatched), len(want))
	}
	for i, promise := range want {
		if dispatched[i] != promise {
			t.Fatalf("dispatched Promise[%d] = %p, want %p", i, dispatched[i], promise)
		}
	}
}


// Stage 3345: handled notifications queued by a dispatch callback belong to
// the next flush, not the detached batch currently being dispatched.
func TestBrowserEventLoopPreservesHandledNotificationQueuedDuringDispatch(t *testing.T) {
	runtime := js.New()
	first, _, _ := runtime.NewPromise()
	second, _, _ := runtime.NewPromise()
	loop := &browserEventLoop{
		reportedPromiseRejections: map[*js.Promise]js.Value{
			first:  runtime.ToValue("first"),
			second: runtime.ToValue("second"),
		},
	}
	loop.trackPromiseRejection(first, js.PromiseRejectionHandle)

	var dispatched []*js.Promise
	loop.dispatchPromiseRejection = func(event string, rejection browserPromiseRejection) bool {
		if event != "rejectionhandled" {
			t.Fatalf("dispatch event = %q, want rejectionhandled", event)
		}
		dispatched = append(dispatched, rejection.Promise)
		if rejection.Promise == first {
			loop.trackPromiseRejection(second, js.PromiseRejectionHandle)
		}
		return false
	}

	loop.flushPromiseRejections()
	if len(dispatched) != 1 || dispatched[0] != first {
		t.Fatalf("first flush dispatched %#v, want only first Promise", dispatched)
	}
	if len(loop.pendingHandledPromiseRejections) != 1 ||
		loop.pendingHandledPromiseRejections[0].Promise != second {
		t.Fatal("handled notification queued during dispatch was not retained for next flush")
	}
	if len(loop.handledPromiseRejections) != 2 ||
		loop.handledPromiseRejections[1].Promise != second {
		t.Fatal("reentrant handled transition was not recorded exactly once")
	}

	loop.flushPromiseRejections()
	if len(dispatched) != 2 || dispatched[1] != second {
		t.Fatalf("dispatches after second flush = %#v, want first then second", dispatched)
	}
	if len(loop.pendingHandledPromiseRejections) != 0 {
		t.Fatal("second flush retained handled notifications")
	}
	loop.flushPromiseRejections()
	if len(dispatched) != 2 {
		t.Fatalf("additional flush duplicated dispatch; count = %d, want 2", len(dispatched))
	}
}


// Stage 3346: unhandled rejections created during dispatch belong to the next
// checkpoint, not the detached pending-order batch currently being flushed.
func TestBrowserEventLoopPreservesUnhandledRejectionQueuedDuringDispatch(t *testing.T) {
	runtime := js.New()
	first, _, _ := runtime.NewPromise()
	second, _, _ := runtime.NewPromise()
	loop := &browserEventLoop{
		pendingPromiseRejections: map[*js.Promise]js.Value{
			first: runtime.ToValue("first"),
		},
		pendingPromiseRejectionOrder: []*js.Promise{first},
	}

	var dispatched []*js.Promise
	loop.dispatchPromiseRejection = func(event string, rejection browserPromiseRejection) bool {
		if event != "unhandledrejection" {
			t.Fatalf("dispatch event = %q, want unhandledrejection", event)
		}
		dispatched = append(dispatched, rejection.Promise)
		if rejection.Promise == first {
			loop.trackPromiseRejection(second, js.PromiseRejectionReject)
		}
		return false
	}

	loop.flushPromiseRejections()
	if len(dispatched) != 1 || dispatched[0] != first {
		t.Fatalf("first flush dispatched %#v, want only first Promise", dispatched)
	}
	if _, pending := loop.pendingPromiseRejections[second]; !pending ||
		len(loop.pendingPromiseRejectionOrder) != 1 ||
		loop.pendingPromiseRejectionOrder[0] != second {
		t.Fatal("rejection queued during dispatch was not retained for the next flush")
	}

	loop.flushPromiseRejections()
	if len(dispatched) != 2 || dispatched[1] != second {
		t.Fatalf("dispatches after second flush = %#v, want first then second", dispatched)
	}
	if _, pending := loop.pendingPromiseRejections[second]; pending ||
		len(loop.pendingPromiseRejectionOrder) != 0 {
		t.Fatal("second flush retained the newly reported rejection")
	}
	loop.flushPromiseRejections()
	if len(dispatched) != 2 {
		t.Fatalf("additional flush duplicated dispatch; count = %d, want 2", len(dispatched))
	}
}


// Stage 3348: handling a later pending Promise from an earlier
// unhandledrejection callback must cancel that Promise in the detached batch.
func TestBrowserEventLoopDispatchCanCancelLaterPendingRejection(t *testing.T) {
	runtime := js.New()
	first, _, _ := runtime.NewPromise()
	second, _, _ := runtime.NewPromise()
	third, _, _ := runtime.NewPromise()
	loop := &browserEventLoop{
		pendingPromiseRejections: map[*js.Promise]js.Value{
			first:  runtime.ToValue("first"),
			second: runtime.ToValue("second"),
			third:  runtime.ToValue("third"),
		},
		pendingPromiseRejectionOrder: []*js.Promise{first, second, third},
	}

	var dispatched []*js.Promise
	loop.dispatchPromiseRejection = func(event string, rejection browserPromiseRejection) bool {
		if event != "unhandledrejection" {
			t.Fatalf("dispatch event = %q, want unhandledrejection", event)
		}
		dispatched = append(dispatched, rejection.Promise)
		if rejection.Promise == first {
			loop.trackPromiseRejection(second, js.PromiseRejectionHandle)
		}
		return true
	}

	loop.flushPromiseRejections()

	if len(dispatched) != 2 || dispatched[0] != first || dispatched[1] != third {
		t.Fatalf("unhandledrejection dispatches = %#v, want first then third", dispatched)
	}
	if _, pending := loop.pendingPromiseRejections[second]; pending {
		t.Fatal("handled Promise remained in pending rejection map")
	}
	if len(loop.pendingPromiseRejectionOrder) != 0 {
		t.Fatalf("live pending rejection order length = %d, want 0", len(loop.pendingPromiseRejectionOrder))
	}
	if len(loop.reportedPromiseRejections) != 2 {
		t.Fatalf("reported Promise count = %d, want first and third", len(loop.reportedPromiseRejections))
	}
	if _, reported := loop.reportedPromiseRejections[first]; !reported {
		t.Fatal("first Promise was not retained as reported")
	}
	if _, reported := loop.reportedPromiseRejections[second]; reported {
		t.Fatal("canceled second Promise was incorrectly marked reported")
	}
	if _, reported := loop.reportedPromiseRejections[third]; !reported {
		t.Fatal("third Promise was not reported after the canceled second Promise was skipped")
	}
	if len(loop.pendingHandledPromiseRejections) != 0 {
		t.Fatal("handling a not-yet-reported Promise queued rejectionhandled")
	}

	loop.flushPromiseRejections()
	if len(dispatched) != 2 {
		t.Fatalf("subsequent flush duplicated or reported canceled Promise; dispatch count = %d", len(dispatched))
	}
}

// Stage 3349: attaching a handler from the unhandledrejection callback for
// that same Promise must queue one handled notification after dispatch returns.
func TestBrowserEventLoopHandlesCurrentRejectionDuringDispatch(t *testing.T) {
	runtime := js.New()
	promise, _, _ := runtime.NewPromise()
	loop := &browserEventLoop{
		pendingPromiseRejections: map[*js.Promise]js.Value{
			promise: runtime.ToValue("reason"),
		},
		pendingPromiseRejectionOrder: []*js.Promise{promise},
	}

	var events []string
	fallbackReports := 0
	loop.dispatchPromiseRejection = func(event string, rejection browserPromiseRejection) bool {
		events = append(events, event)
		if rejection.Promise != promise {
			t.Fatalf("%s dispatched for an unexpected Promise", event)
		}
		if event == "unhandledrejection" {
			loop.trackPromiseRejection(promise, js.PromiseRejectionHandle)
			return true
		}
		if event != "rejectionhandled" {
			t.Fatalf("unexpected rejection event %q", event)
		}
		return false
	}
	loop.reportUnhandledPromiseRejection = func(browserPromiseRejection) {
		fallbackReports++
	}

	loop.flushPromiseRejections()

	if len(events) != 2 || events[0] != "unhandledrejection" || events[1] != "rejectionhandled" {
		t.Fatalf("rejection events = %#v, want unhandledrejection then rejectionhandled", events)
	}
	if fallbackReports != 0 {
		t.Fatalf("fallback reports = %d, want 0 after canceled unhandled event", fallbackReports)
	}
	if len(loop.reportedPromiseRejections) != 0 {
		t.Fatalf("reported Promise records = %d, want 0 after handling during dispatch", len(loop.reportedPromiseRejections))
	}
	if len(loop.handledPromiseSet) != 1 {
		t.Fatalf("handled Promise set size = %d, want 1", len(loop.handledPromiseSet))
	}
	if len(loop.handledPromiseRejections) != 1 || loop.handledPromiseRejections[0].Promise != promise {
		t.Fatal("handled rejection history does not contain exactly the current Promise")
	}
	if len(loop.pendingHandledPromiseRejections) != 0 {
		t.Fatal("handled notification remained queued after the same flush")
	}

	loop.flushPromiseRejections()
	if len(events) != 2 {
		t.Fatalf("subsequent flush duplicated rejection events: %#v", events)
	}
}



// Stage 3352: handling the current and another reported Promise during the
// same unhandledrejection callback preserves tracker order after the batch.
func TestBrowserEventLoopPreservesMixedHandledTransitionsDuringUnhandledDispatch(t *testing.T) {
	runtime := js.New()
	current, _, _ := runtime.NewPromise()
	other, _, _ := runtime.NewPromise()
	loop := &browserEventLoop{
		pendingPromiseRejections: map[*js.Promise]js.Value{
			current: runtime.ToValue("current"),
		},
		pendingPromiseRejectionOrder: []*js.Promise{current},
		reportedPromiseRejections: map[*js.Promise]js.Value{
			other: runtime.ToValue("other"),
		},
	}

	var events []string
	var handledOrder []*js.Promise
	loop.dispatchPromiseRejection = func(event string, rejection browserPromiseRejection) bool {
		events = append(events, event)
		switch event {
		case "unhandledrejection":
			if rejection.Promise != current {
				t.Fatal("unhandledrejection dispatched for an unexpected Promise")
			}
			// The other Promise's transition precedes the current Promise's
			// transition, even though the current Promise is being dispatched.
			loop.trackPromiseRejection(other, js.PromiseRejectionHandle)
			loop.trackPromiseRejection(current, js.PromiseRejectionHandle)
			return true
		case "rejectionhandled":
			handledOrder = append(handledOrder, rejection.Promise)
			return false
		default:
			t.Fatalf("unexpected rejection event %q", event)
			return false
		}
	}

	loop.flushPromiseRejections()

	if len(events) != 3 || events[0] != "unhandledrejection" ||
		events[1] != "rejectionhandled" || events[2] != "rejectionhandled" {
		t.Fatalf("rejection event order = %#v, want unhandledrejection then two rejectionhandled events", events)
	}
	if len(handledOrder) != 2 || handledOrder[0] != other || handledOrder[1] != current {
		t.Fatalf("handled notification order = %#v, want other then current by tracker order", handledOrder)
	}
	if len(loop.reportedPromiseRejections) != 0 {
		t.Fatalf("reported Promise records = %d, want 0 after both Promises are handled", len(loop.reportedPromiseRejections))
	}
	if len(loop.pendingHandledPromiseRejections) != 0 {
		t.Fatal("handled notifications remained queued after the same flush")
	}
	if len(loop.handledPromiseRejections) != 2 ||
		loop.handledPromiseRejections[0].Promise != other ||
		loop.handledPromiseRejections[1].Promise != current {
		t.Fatal("handled rejection history did not preserve tracker transition order")
	}

	loop.flushPromiseRejections()
	if len(events) != 3 {
		t.Fatalf("subsequent flush duplicated rejection events: %#v", events)
	}
}


// Stage 3353: a host fallback reporter may attach a handler reentrantly.
func TestBrowserEventLoopFallbackReporterHandlesCurrentRejectionReentrantly(t *testing.T) {
	runtime := js.New()
	promise, _, _ := runtime.NewPromise()
	reason := runtime.ToValue("fallback-reentrant")
	loop := &browserEventLoop{
		pendingPromiseRejections: map[*js.Promise]js.Value{promise: reason},
		pendingPromiseRejectionOrder: []*js.Promise{promise},
	}

	var events []string
	loop.dispatchPromiseRejection = func(event string, rejection browserPromiseRejection) bool {
		events = append(events, event)
		if event == "unhandledrejection" && rejection.Promise != promise {
			t.Fatal("unhandledrejection dispatched for an unexpected Promise")
		}
		if event == "rejectionhandled" && (rejection.Promise != promise || rejection.Reason.String() != reason.String()) {
			t.Fatal("rejectionhandled dispatched with the wrong Promise or reason")
		}
		return false
	}
	fallbackCalls := 0
	loop.reportUnhandledPromiseRejection = func(rejection browserPromiseRejection) {
		fallbackCalls++
		if rejection.Promise != promise || rejection.Reason.String() != reason.String() {
			t.Fatal("fallback reporter received the wrong Promise rejection")
		}
		loop.trackPromiseRejection(promise, js.PromiseRejectionHandle)
	}

	loop.flushPromiseRejections()

	if fallbackCalls != 1 {
		t.Fatalf("fallback reporter calls = %d, want 1", fallbackCalls)
	}
	if len(events) != 2 || events[0] != "unhandledrejection" || events[1] != "rejectionhandled" {
		t.Fatalf("rejection event order = %#v, want unhandledrejection then rejectionhandled", events)
	}
	if len(loop.reportedPromiseRejections) != 0 {
		t.Fatalf("reported Promise records = %d, want 0 after reentrant handling", len(loop.reportedPromiseRejections))
	}
	if len(loop.pendingHandledPromiseRejections) != 0 || len(loop.handledPromiseRejections) != 1 {
		t.Fatal("reentrant fallback handling did not leave exactly one completed handled transition")
	}
	loop.flushPromiseRejections()
	if len(events) != 2 || fallbackCalls != 1 {
		t.Fatal("subsequent flush duplicated fallback or rejection events")
	}
}


// Stage 3355: rejections queued by the host fallback reporter wait for the next flush.
func TestBrowserEventLoopPreservesUnhandledRejectionQueuedDuringFallbackReporter(t *testing.T) {
	runtime := js.New()
	first, _, _ := runtime.NewPromise()
	second, _, _ := runtime.NewPromise()
	loop := &browserEventLoop{
		pendingPromiseRejections: map[*js.Promise]js.Value{first: runtime.ToValue("first")},
		pendingPromiseRejectionOrder: []*js.Promise{first},
	}

	var dispatched []*js.Promise
	loop.dispatchPromiseRejection = func(event string, rejection browserPromiseRejection) bool {
		if event != "unhandledrejection" {
			t.Fatalf("dispatch event = %q, want unhandledrejection", event)
		}
		dispatched = append(dispatched, rejection.Promise)
		return false
	}
	fallbackCalls := 0
	loop.reportUnhandledPromiseRejection = func(rejection browserPromiseRejection) {
		fallbackCalls++
		if rejection.Promise == first {
			loop.trackPromiseRejection(second, js.PromiseRejectionReject)
		}
	}

	loop.flushPromiseRejections()
	if fallbackCalls != 1 || len(dispatched) != 1 || dispatched[0] != first {
		t.Fatalf("first flush: fallback calls=%d, dispatched=%#v; want first only", fallbackCalls, dispatched)
	}
	if _, pending := loop.pendingPromiseRejections[second]; !pending ||
		len(loop.pendingPromiseRejectionOrder) != 1 || loop.pendingPromiseRejectionOrder[0] != second {
		t.Fatal("rejection queued by fallback reporter was not retained for the next flush")
	}

	loop.flushPromiseRejections()
	if fallbackCalls != 2 || len(dispatched) != 2 || dispatched[1] != second {
		t.Fatalf("second flush: fallback calls=%d, dispatched=%#v; want first then second", fallbackCalls, dispatched)
	}
	if _, pending := loop.pendingPromiseRejections[second]; pending || len(loop.pendingPromiseRejectionOrder) != 0 {
		t.Fatal("second flush retained the fallback-queued rejection")
	}
	loop.flushPromiseRejections()
	if fallbackCalls != 2 || len(dispatched) != 2 {
		t.Fatal("additional flush duplicated fallback or rejection dispatch")
	}
}


// Stage 3356: a fallback-queued rejection handled before the next flush is canceled.
func TestBrowserEventLoopFallbackReporterCanCancelNewlyQueuedRejection(t *testing.T) {
	runtime := js.New()
	first, _, _ := runtime.NewPromise()
	second, _, _ := runtime.NewPromise()
	firstReason := runtime.ToValue("first")
	loop := &browserEventLoop{
		pendingPromiseRejections: map[*js.Promise]js.Value{first: firstReason},
		pendingPromiseRejectionOrder: []*js.Promise{first},
	}

	var dispatched []*js.Promise
	loop.dispatchPromiseRejection = func(event string, rejection browserPromiseRejection) bool {
		if event != "unhandledrejection" {
			t.Fatalf("dispatch event = %q, want unhandledrejection", event)
		}
		dispatched = append(dispatched, rejection.Promise)
		return false
	}
	fallbackCalls := 0
	loop.reportUnhandledPromiseRejection = func(rejection browserPromiseRejection) {
		fallbackCalls++
		if rejection.Promise != first {
			return
		}
		loop.trackPromiseRejection(second, js.PromiseRejectionReject)
		if _, pending := loop.pendingPromiseRejections[second]; !pending || len(loop.pendingPromiseRejectionOrder) != 1 {
			t.Fatal("fallback reporter failed to queue the second rejection")
		}
		loop.trackPromiseRejection(second, js.PromiseRejectionHandle)
	}

	loop.flushPromiseRejections()
	if fallbackCalls != 1 || len(dispatched) != 1 || dispatched[0] != first {
		t.Fatalf("first flush: fallback calls=%d, dispatched=%#v; want first only", fallbackCalls, dispatched)
	}
	if _, pending := loop.pendingPromiseRejections[second]; pending || len(loop.pendingPromiseRejectionOrder) != 0 {
		t.Fatal("handled fallback-queued rejection remained pending")
	}

	loop.flushPromiseRejections()
	if fallbackCalls != 1 || len(dispatched) != 1 {
		t.Fatalf("later flush dispatched canceled rejection: fallback calls=%d, dispatched=%#v", fallbackCalls, dispatched)
	}
}


// Stage 3357: multiple rejections queued by a fallback reporter retain FIFO order.
func TestBrowserEventLoopPreservesFallbackQueuedRejectionOrder(t *testing.T) {
	runtime := js.New()
	first, _, _ := runtime.NewPromise()
	second, _, _ := runtime.NewPromise()
	third, _, _ := runtime.NewPromise()
	loop := &browserEventLoop{
		pendingPromiseRejections: map[*js.Promise]js.Value{first: runtime.ToValue("first")},
		pendingPromiseRejectionOrder: []*js.Promise{first},
	}

	var dispatched []*js.Promise
	loop.dispatchPromiseRejection = func(event string, rejection browserPromiseRejection) bool {
		if event != "unhandledrejection" {
			t.Fatalf("dispatch event = %q, want unhandledrejection", event)
		}
		dispatched = append(dispatched, rejection.Promise)
		return false
	}
	fallbackCalls := 0
	loop.reportUnhandledPromiseRejection = func(rejection browserPromiseRejection) {
		fallbackCalls++
		if rejection.Promise != first {
			return
		}
		loop.trackPromiseRejection(second, js.PromiseRejectionReject)
		loop.trackPromiseRejection(third, js.PromiseRejectionReject)
	}

	loop.flushPromiseRejections()
	if fallbackCalls != 1 || len(dispatched) != 1 || dispatched[0] != first {
		t.Fatalf("first flush: fallback calls=%d, dispatched=%#v; want first only", fallbackCalls, dispatched)
	}
	if len(loop.pendingPromiseRejections) != 2 || len(loop.pendingPromiseRejectionOrder) != 2 ||
		loop.pendingPromiseRejectionOrder[0] != second || loop.pendingPromiseRejectionOrder[1] != third {
		t.Fatal("fallback-queued rejections were not retained in insertion order")
	}

	loop.flushPromiseRejections()
	if fallbackCalls != 3 || len(dispatched) != 3 || dispatched[0] != first ||
		dispatched[1] != second || dispatched[2] != third {
		t.Fatalf("dispatch order = %#v, fallback calls = %d; want first, second, third", dispatched, fallbackCalls)
	}
	if len(loop.pendingPromiseRejections) != 0 || len(loop.pendingPromiseRejectionOrder) != 0 {
		t.Fatal("second flush retained fallback-queued Promise rejections")
	}
	loop.flushPromiseRejections()
	if fallbackCalls != 3 || len(dispatched) != 3 {
		t.Fatal("additional flush duplicated fallback or rejection dispatch")
	}
}

// Stage 3358: handling one fallback-queued rejection preserves its queued siblings.
func TestBrowserEventLoopFallbackCanCancelOneQueuedRejectionWithoutReorderingOthers(t *testing.T) {
	runtime := js.New()
	first, _, _ := runtime.NewPromise()
	second, _, _ := runtime.NewPromise()
	third, _, _ := runtime.NewPromise()
	fourth, _, _ := runtime.NewPromise()
	loop := &browserEventLoop{
		pendingPromiseRejections: map[*js.Promise]js.Value{first: runtime.ToValue("first")},
		pendingPromiseRejectionOrder: []*js.Promise{first},
	}

	var dispatched []*js.Promise
	loop.dispatchPromiseRejection = func(event string, rejection browserPromiseRejection) bool {
		if event != "unhandledrejection" {
			t.Fatalf("dispatch event = %q, want unhandledrejection", event)
		}
		dispatched = append(dispatched, rejection.Promise)
		return false
	}
	fallbackCalls := 0
	loop.reportUnhandledPromiseRejection = func(rejection browserPromiseRejection) {
		fallbackCalls++
		if rejection.Promise != first {
			return
		}
		loop.trackPromiseRejection(second, js.PromiseRejectionReject)
		loop.trackPromiseRejection(third, js.PromiseRejectionReject)
		loop.trackPromiseRejection(fourth, js.PromiseRejectionReject)
		loop.trackPromiseRejection(third, js.PromiseRejectionHandle)
	}

	loop.flushPromiseRejections()
	if fallbackCalls != 1 || len(dispatched) != 1 || dispatched[0] != first {
		t.Fatalf("first flush: fallback calls=%d, dispatched=%#v; want first only", fallbackCalls, dispatched)
	}
	if len(loop.pendingPromiseRejections) != 2 || len(loop.pendingPromiseRejectionOrder) != 2 ||
		loop.pendingPromiseRejectionOrder[0] != second || loop.pendingPromiseRejectionOrder[1] != fourth {
		t.Fatal("canceling the middle rejection did not preserve the remaining FIFO order")
	}

	loop.flushPromiseRejections()
	if fallbackCalls != 3 || len(dispatched) != 3 || dispatched[0] != first ||
		dispatched[1] != second || dispatched[2] != fourth {
		t.Fatalf("dispatch order = %#v, fallback calls = %d; want first, second, fourth", dispatched, fallbackCalls)
	}
	if len(loop.pendingPromiseRejections) != 0 || len(loop.pendingPromiseRejectionOrder) != 0 {
		t.Fatal("second flush retained pending Promise rejections")
	}
	loop.flushPromiseRejections()
	if fallbackCalls != 3 || len(dispatched) != 3 {
		t.Fatal("additional flush duplicated rejection dispatch")
	}
}

// Stage 3359: repeated cancellations clear removed queue slots and preserve survivors.
func TestBrowserEventLoopFallbackCanCancelMultipleQueuedRejections(t *testing.T) {
	runtime := js.New()
	first, _, _ := runtime.NewPromise()
	second, _, _ := runtime.NewPromise()
	third, _, _ := runtime.NewPromise()
	fourth, _, _ := runtime.NewPromise()
	fifth, _, _ := runtime.NewPromise()
	loop := &browserEventLoop{
		pendingPromiseRejections: map[*js.Promise]js.Value{first: runtime.ToValue("first")},
		pendingPromiseRejectionOrder: []*js.Promise{first},
	}

	var dispatched []*js.Promise
	loop.dispatchPromiseRejection = func(event string, rejection browserPromiseRejection) bool {
		if event != "unhandledrejection" {
			t.Fatalf("dispatch event = %q, want unhandledrejection", event)
		}
		dispatched = append(dispatched, rejection.Promise)
		return false
	}
	fallbackCalls := 0
	loop.reportUnhandledPromiseRejection = func(rejection browserPromiseRejection) {
		fallbackCalls++
		if rejection.Promise != first {
			return
		}
		for _, promise := range []*js.Promise{second, third, fourth, fifth} {
			loop.trackPromiseRejection(promise, js.PromiseRejectionReject)
		}
		// Remove a middle entry and then the head of the remaining queue.
		loop.trackPromiseRejection(fourth, js.PromiseRejectionHandle)
		loop.trackPromiseRejection(second, js.PromiseRejectionHandle)
	}

	loop.flushPromiseRejections()
	if fallbackCalls != 1 || len(dispatched) != 1 || dispatched[0] != first {
		t.Fatalf("first flush: fallback calls=%d, dispatched=%#v; want first only", fallbackCalls, dispatched)
	}
	if len(loop.pendingPromiseRejections) != 2 || len(loop.pendingPromiseRejectionOrder) != 2 ||
		loop.pendingPromiseRejectionOrder[0] != third || loop.pendingPromiseRejectionOrder[1] != fifth {
		t.Fatal("repeated cancellations did not preserve the surviving FIFO entries")
	}
	for _, queued := range loop.pendingPromiseRejectionOrder[len(loop.pendingPromiseRejectionOrder):cap(loop.pendingPromiseRejectionOrder)] {
		if queued != nil {
			t.Fatal("canceled Promise remains referenced in the pending-order backing array")
		}
	}

	loop.flushPromiseRejections()
	if fallbackCalls != 3 || len(dispatched) != 3 || dispatched[0] != first ||
		dispatched[1] != third || dispatched[2] != fifth {
		t.Fatalf("dispatch order = %#v, fallback calls = %d; want first, third, fifth", dispatched, fallbackCalls)
	}
	if len(loop.pendingPromiseRejections) != 0 || len(loop.pendingPromiseRejectionOrder) != 0 {
		t.Fatal("second flush retained pending Promise rejections")
	}
	loop.flushPromiseRejections()
	if fallbackCalls != 3 || len(dispatched) != 3 {
		t.Fatal("additional flush duplicated rejection dispatch")
	}
}

// Stage 3354: closing from the host fallback reporter stops handled dispatch.
func TestBrowserEventLoopCloseDuringFallbackReporterStopsHandledDispatch(t *testing.T) {
	runtime := js.New()
	promise, _, _ := runtime.NewPromise()
	reason := runtime.ToValue("fallback-close")
	loop := &browserEventLoop{
		pendingPromiseRejections: map[*js.Promise]js.Value{promise: reason},
		pendingPromiseRejectionOrder: []*js.Promise{promise},
	}

	var events []string
	loop.dispatchPromiseRejection = func(event string, rejection browserPromiseRejection) bool {
		events = append(events, event)
		if event != "unhandledrejection" || rejection.Promise != promise {
			t.Fatalf("unexpected rejection dispatch: event=%q promise=%p", event, rejection.Promise)
		}
		return false
	}
	fallbackCalls := 0
	loop.reportUnhandledPromiseRejection = func(rejection browserPromiseRejection) {
		fallbackCalls++
		if rejection.Promise != promise || rejection.Reason.String() != reason.String() {
			t.Fatal("fallback reporter received the wrong Promise rejection")
		}
		loop.trackPromiseRejection(promise, js.PromiseRejectionHandle)
		if len(loop.pendingHandledPromiseRejections) != 1 {
			t.Fatal("fallback reporter did not queue the reentrant handled transition")
		}
		loop.close()
	}

	loop.flushPromiseRejections()

	if fallbackCalls != 1 {
		t.Fatalf("fallback reporter calls = %d, want 1", fallbackCalls)
	}
	if len(events) != 1 || events[0] != "unhandledrejection" {
		t.Fatalf("rejection events = %#v, want only unhandledrejection before close", events)
	}
	if !loop.closed {
		t.Fatal("fallback reporter did not close the EventLoop")
	}
	if len(loop.pendingPromiseRejections) != 0 || len(loop.pendingPromiseRejectionOrder) != 0 ||
		len(loop.reportedPromiseRejections) != 0 || len(loop.pendingHandledPromiseRejections) != 0 ||
		len(loop.handledPromiseRejections) != 0 || len(loop.unhandledPromiseRejections) != 0 ||
		len(loop.handledPromiseSet) != 0 {
		t.Fatal("EventLoop retained Promise lifecycle state after fallback-triggered close")
	}
	if loop.dispatchPromiseRejection != nil || loop.reportUnhandledPromiseRejection != nil {
		t.Fatal("EventLoop retained rejection callbacks after fallback-triggered close")
	}
}
// Stage 3350: handled transitions created during unhandled dispatch are
// delivered only after the detached unhandled batch has completed.
func TestBrowserEventLoopDefersHandledNotificationsUntilUnhandledBatchCompletes(t *testing.T) {
	runtime := js.New()
	unhandled, _, _ := runtime.NewPromise()
	handledFirst, _, _ := runtime.NewPromise()
	handledSecond, _, _ := runtime.NewPromise()
	loop := &browserEventLoop{
		pendingPromiseRejections: map[*js.Promise]js.Value{
			unhandled: runtime.ToValue("unhandled"),
		},
		pendingPromiseRejectionOrder: []*js.Promise{unhandled},
		reportedPromiseRejections: map[*js.Promise]js.Value{
			handledFirst:  runtime.ToValue("first handled"),
			handledSecond: runtime.ToValue("second handled"),
		},
	}

	var events []string
	var handledOrder []*js.Promise
	fallbackReports := 0
	loop.dispatchPromiseRejection = func(event string, rejection browserPromiseRejection) bool {
		events = append(events, event)
		switch event {
		case "unhandledrejection":
			if rejection.Promise != unhandled {
				t.Fatal("unhandledrejection dispatched for an unexpected Promise")
			}
			loop.trackPromiseRejection(handledFirst, js.PromiseRejectionHandle)
			loop.trackPromiseRejection(handledSecond, js.PromiseRejectionHandle)
			return true
		case "rejectionhandled":
			handledOrder = append(handledOrder, rejection.Promise)
			return false
		default:
			t.Fatalf("unexpected rejection event %q", event)
			return false
		}
	}
	loop.reportUnhandledPromiseRejection = func(browserPromiseRejection) {
		fallbackReports++
	}

	loop.flushPromiseRejections()

	if len(events) != 3 || events[0] != "unhandledrejection" ||
		events[1] != "rejectionhandled" || events[2] != "rejectionhandled" {
		t.Fatalf("rejection event order = %#v, want unhandledrejection then two rejectionhandled events", events)
	}
	if len(handledOrder) != 2 || handledOrder[0] != handledFirst || handledOrder[1] != handledSecond {
		t.Fatalf("handled notification order = %#v, want first handled then second handled", handledOrder)
	}
	if fallbackReports != 0 {
		t.Fatalf("fallback reports = %d, want 0 for canceled unhandled dispatch", fallbackReports)
	}
	if len(loop.reportedPromiseRejections) != 1 {
		t.Fatalf("reported Promise records = %d, want only the still-unhandled Promise", len(loop.reportedPromiseRejections))
	}
	if got := loop.reportedPromiseRejections[unhandled]; got.String() != "unhandled" {
		t.Fatalf("remaining reported Promise reason = %q, want the unhandled Promise reason", got.String())
	}
	if _, retained := loop.reportedPromiseRejections[handledFirst]; retained {
		t.Fatal("first handled Promise remained in reported rejection records")
	}
	if _, retained := loop.reportedPromiseRejections[handledSecond]; retained {
		t.Fatal("second handled Promise remained in reported rejection records")
	}
	if len(loop.handledPromiseSet) != 2 {
		t.Fatalf("handled Promise set size = %d, want 2", len(loop.handledPromiseSet))
	}
	if len(loop.handledPromiseRejections) != 2 ||
		loop.handledPromiseRejections[0].Promise != handledFirst ||
		loop.handledPromiseRejections[1].Promise != handledSecond {
		t.Fatal("handled rejection history did not preserve both tracker transitions in order")
	}
	if len(loop.pendingHandledPromiseRejections) != 0 {
		t.Fatal("handled notifications remained queued after the same flush")
	}

	loop.flushPromiseRejections()
	if len(events) != 3 {
		t.Fatalf("subsequent flush duplicated rejection events: %#v", events)
	}
}



// Stage 3360: pending rejection capacity is bounded and recovers after handling.
func TestBrowserEventLoopBoundsPendingPromiseRejectionsAndRecoversCapacity(t *testing.T) {
	runtime := js.New()
	loop := &browserEventLoop{}
	promises := make([]*js.Promise, maxReportedMicrotaskErrors+1)

	for i := range promises {
		promise, _, reject := runtime.NewPromise()
		reject(runtime.ToValue(i))
		promises[i] = promise
		loop.trackPromiseRejection(promise, js.PromiseRejectionReject)
	}

	if got := len(loop.pendingPromiseRejections); got != maxReportedMicrotaskErrors {
		t.Fatalf("pending rejection count = %d, want capacity %d", got, maxReportedMicrotaskErrors)
	}
	if got := len(loop.pendingPromiseRejectionOrder); got != maxReportedMicrotaskErrors {
		t.Fatalf("pending rejection order length = %d, want capacity %d", got, maxReportedMicrotaskErrors)
	}
	if loop.droppedPromiseRejectionEvents != 1 {
		t.Fatalf("dropped rejection events = %d, want 1 for the overflow Promise", loop.droppedPromiseRejectionEvents)
	}

	// A duplicate notification for an already-pending Promise is ignored and
	// must not consume another capacity slot or increment the drop counter.
	loop.trackPromiseRejection(promises[0], js.PromiseRejectionReject)
	if loop.droppedPromiseRejectionEvents != 1 {
		t.Fatalf("duplicate pending notification changed drop count to %d, want 1", loop.droppedPromiseRejectionEvents)
	}

	// Handling the oldest pending Promise releases one slot. The overflow
	// Promise can now be tracked again, retaining its original rejection reason.
	loop.trackPromiseRejection(promises[0], js.PromiseRejectionHandle)
	loop.trackPromiseRejection(promises[0], js.PromiseRejectionReject)
	loop.trackPromiseRejection(promises[maxReportedMicrotaskErrors], js.PromiseRejectionReject)

	if got := len(loop.pendingPromiseRejections); got != maxReportedMicrotaskErrors {
		t.Fatalf("pending rejection count after capacity recovery = %d, want %d", got, maxReportedMicrotaskErrors)
	}
	if got := len(loop.pendingPromiseRejectionOrder); got != maxReportedMicrotaskErrors {
		t.Fatalf("pending rejection order length after recovery = %d, want %d", got, maxReportedMicrotaskErrors)
	}
	for i := 1; i < maxReportedMicrotaskErrors; i++ {
		if loop.pendingPromiseRejectionOrder[i-1] != promises[i] {
			t.Fatalf("pending FIFO entry %d = %p, want Promise %d", i-1, loop.pendingPromiseRejectionOrder[i-1], i)
		}
	}
	if got := loop.pendingPromiseRejectionOrder[maxReportedMicrotaskErrors-1]; got != promises[maxReportedMicrotaskErrors] {
		t.Fatal("new rejection did not occupy the released tail slot")
	}
	if _, retained := loop.pendingPromiseRejections[promises[0]]; retained {
		t.Fatal("handled Promise was re-enqueued after a duplicate rejection notification")
	}
	if got, want := loop.pendingPromiseRejections[promises[maxReportedMicrotaskErrors]].String(), runtime.ToValue(maxReportedMicrotaskErrors).String(); got != want {
		t.Fatalf("recovered overflow rejection reason = %q, want %q", got, want)
	}
	if loop.droppedPromiseRejectionEvents != 1 {
		t.Fatalf("drop count after capacity recovery = %d, want 1", loop.droppedPromiseRejectionEvents)
	}
}


// Stage 3361: closing the loop from an unhandledrejection callback must stop
// the detached batch immediately and release all retained Promise lifecycle state.
func TestBrowserEventLoopCloseDuringUnhandledRejectionDispatchClearsLifecycleState(t *testing.T) {
	runtime := js.New()
	first, _, rejectFirst := runtime.NewPromise()
	second, _, rejectSecond := runtime.NewPromise()
	handled, _, _ := runtime.NewPromise()
	handledSecond, _, _ := runtime.NewPromise()
	pendingOrder := []*js.Promise{first, second}
	rejectFirst(runtime.ToValue("first"))
	rejectSecond(runtime.ToValue("second"))

	loop := &browserEventLoop{
		pendingPromiseRejections: map[*js.Promise]js.Value{
			first: runtime.ToValue("first"),
			second: runtime.ToValue("second"),
		},
		pendingPromiseRejectionOrder: pendingOrder,
		pendingHandledPromiseRejections: []browserPromiseRejection{
			{Promise: handled, Reason: runtime.ToValue("handled")},
			{Promise: handledSecond, Reason: runtime.ToValue("handled-second")},
		},
		reportedPromiseRejections: map[*js.Promise]js.Value{
			handled: runtime.ToValue("reported"),
		},
		handledPromiseSet: map[*js.Promise]struct{}{
			handled: {},
		},
		unhandledPromiseRejections: []browserPromiseRejection{
			{Promise: handled, Reason: runtime.ToValue("diagnostic")},
		},
		handledPromiseRejections: []browserPromiseRejection{
			{Promise: handled, Reason: runtime.ToValue("history")},
		},
	}

	dispatches := 0
	fallbackReports := 0
	loop.dispatchPromiseRejection = func(event string, rejection browserPromiseRejection) bool {
		dispatches++
		if event != "unhandledrejection" || rejection.Promise != first {
			t.Fatalf("dispatch %d = %q for Promise %p, want first unhandledrejection", dispatches, event, rejection.Promise)
		}
		loop.close()
		return false
	}
	loop.reportUnhandledPromiseRejection = func(browserPromiseRejection) {
		fallbackReports++
	}

	loop.flushPromiseRejections()

	if dispatches != 1 {
		t.Fatalf("dispatches after reentrant close = %d, want 1", dispatches)
	}
	if fallbackReports != 0 {
		t.Fatalf("fallback reports after reentrant close = %d, want 0", fallbackReports)
	}
	if !loop.closed {
		t.Fatal("event loop was not marked closed")
	}
	if loop.pendingPromiseRejections != nil || loop.pendingPromiseRejectionOrder != nil ||
		loop.pendingHandledPromiseRejections != nil || loop.reportedPromiseRejections != nil ||
		loop.handledPromiseSet != nil || loop.unhandledPromiseRejections != nil ||
		loop.handledPromiseRejections != nil {
		t.Fatal("reentrant close did not nil all Promise rejection lifecycle collections")
	}
	if loop.dispatchPromiseRejection != nil || loop.reportUnhandledPromiseRejection != nil {
		t.Fatal("reentrant close retained rejection callbacks")
	}
	for i, promise := range pendingOrder {
		if promise != nil {
			t.Fatalf("detached unhandled queue retained Promise at index %d", i)
		}
	}
}


// Stage 3362: EventLoop shutdown is idempotent after the Runtime wake channel
// has been initialized and must keep rejecting notifications on that channel.
func TestBrowserEventLoopCloseIsIdempotentAfterRuntimeWakeInitialization(t *testing.T) {
	loop := &browserEventLoop{
		tasks: []func(context.Context) error{
			func(context.Context) error { t.Fatal("closed task was executed"); return nil },
		},
		microtasks: []func(context.Context) error{
			func(context.Context) error { t.Fatal("closed microtask was executed"); return nil },
		},
		runRuntimeJobs: func() { t.Fatal("closed Runtime jobs were executed") },
		pendingPromiseRejections: make(map[*js.Promise]js.Value),
		pendingPromiseRejectionOrder: make([]*js.Promise, 0, 1),
		pendingHandledPromiseRejections: make([]browserPromiseRejection, 0, 1),
		reportedPromiseRejections: make(map[*js.Promise]js.Value),
		handledPromiseSet: make(map[*js.Promise]struct{}),
		unhandledPromiseRejections: make([]browserPromiseRejection, 0, 1),
		handledPromiseRejections: make([]browserPromiseRejection, 0, 1),
		dispatchPromiseRejection: func(string, browserPromiseRejection) bool {
			t.Fatal("closed rejection callback was invoked")
			return false
		},
		reportUnhandledPromiseRejection: func(browserPromiseRejection) {
			t.Fatal("closed fallback callback was invoked")
		},
	}

	loop.notifyRuntimeJobs()
	if loop.wake == nil {
		t.Fatal("Runtime notification did not initialize the wake channel")
	}
	wake := loop.wake

	loop.close()
	loop.close()
	loop.notifyRuntimeJobs()

	if !loop.closed {
		t.Fatal("event loop did not remain closed after repeated shutdown")
	}
	if loop.wake != wake {
		t.Fatal("repeated close replaced the Runtime wake channel")
	}
	if loop.tasks != nil || loop.microtasks != nil || loop.runRuntimeJobs != nil ||
		loop.pendingPromiseRejections != nil || loop.pendingPromiseRejectionOrder != nil ||
		loop.pendingHandledPromiseRejections != nil || loop.reportedPromiseRejections != nil ||
		loop.handledPromiseSet != nil || loop.unhandledPromiseRejections != nil ||
		loop.handledPromiseRejections != nil || loop.dispatchPromiseRejection != nil ||
		loop.reportUnhandledPromiseRejection != nil {
		t.Fatal("repeated close retained EventLoop work or Promise lifecycle state")
	}

	// A possibly buffered pre-close notification may be consumed first; the
	// next receive must observe the permanently closed channel.
	select {
	case _, open := <-wake:
		if !open {
			return
		}
	default:
	}
	select {
	case _, open := <-wake:
		if open {
			t.Fatal("Runtime wake channel remained open after repeated close")
		}
	default:
		t.Fatal("Runtime wake channel was not closed after repeated close")
	}
}


// Stage 3363: closing from rejectionhandled must clear the detached batch's
// backing array, not only the EventLoop field that previously referenced it.
func TestBrowserEventLoopCloseClearsDetachedHandledRejectionQueue(t *testing.T) {
	runtime := js.New()
	first, _, _ := runtime.NewPromise()
	second, _, _ := runtime.NewPromise()
	handledQueue := []browserPromiseRejection{
		{Promise: first, Reason: runtime.ToValue("first")},
		{Promise: second, Reason: runtime.ToValue("second")},
	}
	loop := &browserEventLoop{
		pendingHandledPromiseRejections: handledQueue,
	}
	dispatches := 0
	loop.dispatchPromiseRejection = func(event string, rejection browserPromiseRejection) bool {
		dispatches++
		if event != "rejectionhandled" || rejection.Promise != first {
			t.Fatalf("dispatch %d = %q for Promise %p, want first rejectionhandled", dispatches, event, rejection.Promise)
		}
		loop.close()
		return false
	}

	loop.flushPromiseRejections()

	if dispatches != 1 {
		t.Fatalf("rejectionhandled dispatches = %d, want 1", dispatches)
	}
	if !loop.closed || loop.pendingHandledPromiseRejections != nil {
		t.Fatal("reentrant close did not clear EventLoop handled queue")
	}
	for i, rejection := range handledQueue {
		if rejection.Promise != nil || rejection.Reason != nil {
			t.Fatalf("detached handled queue retained rejection at index %d: %#v", i, rejection)
		}
	}
	if loop.dispatchPromiseRejection != nil || loop.reportUnhandledPromiseRejection != nil {
		t.Fatal("reentrant close retained rejection callbacks")
	}
}


// Stage 3364: a rejection tracked during event dispatch must not be flushed
// recursively ahead of the remainder of the detached FIFO batch.
func TestBrowserEventLoopReentrantPromiseRejectionFlushPreservesFIFO(t *testing.T) {
	runtime := js.New()
	first, _, rejectFirst := runtime.NewPromise()
	second, _, rejectSecond := runtime.NewPromise()
	third, _, rejectThird := runtime.NewPromise()
	rejectFirst(runtime.ToValue("first"))
	rejectSecond(runtime.ToValue("second"))
	rejectThird(runtime.ToValue("third"))

	loop := &browserEventLoop{
		pendingPromiseRejections: map[*js.Promise]js.Value{
			first: runtime.ToValue("first"),
			second: runtime.ToValue("second"),
		},
		pendingPromiseRejectionOrder: []*js.Promise{first, second},
	}
	var order []*js.Promise
	reentrant := false
	loop.dispatchPromiseRejection = func(event string, rejection browserPromiseRejection) bool {
		if event != "unhandledrejection" {
			t.Fatalf("dispatch event = %q, want unhandledrejection", event)
		}
		order = append(order, rejection.Promise)
		if rejection.Promise == first && !reentrant {
			reentrant = true
			loop.trackPromiseRejection(third, js.PromiseRejectionReject)
			loop.flushPromiseRejections()
			if len(order) != 1 {
				t.Fatalf("nested flush dispatched %d events, want none before outer batch resumes", len(order)-1)
			}
		}
		return true
	}

	loop.flushPromiseRejections()

	if len(order) != 2 || order[0] != first || order[1] != second {
		t.Fatalf("first flush order = %#v, want [first second]", order)
	}
	thirdReason, thirdPending := loop.pendingPromiseRejections[third]
	if !thirdPending || thirdReason.String() != "third" {
		t.Fatal("reentrant flush did not leave the newly tracked rejection queued")
	}
	if len(loop.pendingPromiseRejectionOrder) != 1 || loop.pendingPromiseRejectionOrder[0] != third {
		t.Fatalf("pending order after first flush = %#v, want [third]", loop.pendingPromiseRejectionOrder)
	}

	loop.flushPromiseRejections()
	if len(order) != 3 || order[2] != third {
		t.Fatalf("second flush order = %#v, want [first second third]", order)
	}
	if len(loop.pendingPromiseRejections) != 0 || len(loop.pendingPromiseRejectionOrder) != 0 {
		t.Fatal("second flush did not drain the newly queued rejection")
	}
}


// Stage 3365: shutdown from inside a reentrant flush must clear the detached
// batch and leave the recursion guard reset after the outer call unwinds.
func TestBrowserEventLoopReentrantPromiseRejectionFlushThenCloseClearsState(t *testing.T) {
	runtime := js.New()
	first, _, rejectFirst := runtime.NewPromise()
	second, _, rejectSecond := runtime.NewPromise()
	third, _, rejectThird := runtime.NewPromise()
	rejectFirst(runtime.ToValue("first"))
	rejectSecond(runtime.ToValue("second"))
	rejectThird(runtime.ToValue("third"))

	pendingOrder := []*js.Promise{first, second}
	loop := &browserEventLoop{
		pendingPromiseRejections: map[*js.Promise]js.Value{
			first: runtime.ToValue("first"),
			second: runtime.ToValue("second"),
		},
		pendingPromiseRejectionOrder: pendingOrder,
	}
	dispatches := 0
	loop.dispatchPromiseRejection = func(event string, rejection browserPromiseRejection) bool {
		dispatches++
		if event != "unhandledrejection" || rejection.Promise != first {
			t.Fatalf("dispatch %d = %q for Promise %p, want first unhandledrejection", dispatches, event, rejection.Promise)
		}
		loop.trackPromiseRejection(third, js.PromiseRejectionReject)
		loop.flushPromiseRejections()
		if dispatches != 1 {
			t.Fatalf("nested flush dispatches = %d, want 1 total before close", dispatches)
		}
		loop.close()
		return false
	}
	fallbackCalls := 0
	loop.reportUnhandledPromiseRejection = func(browserPromiseRejection) {
		fallbackCalls++
	}

	loop.flushPromiseRejections()

	if dispatches != 1 || fallbackCalls != 0 {
		t.Fatalf("dispatches=%d fallback calls=%d, want 1 and 0", dispatches, fallbackCalls)
	}
	if !loop.closed || loop.flushingPromiseRejections {
		t.Fatal("close did not leave the EventLoop closed with the flush guard reset")
	}
	if loop.pendingPromiseRejections != nil || loop.pendingPromiseRejectionOrder != nil ||
		loop.pendingHandledPromiseRejections != nil || loop.reportedPromiseRejections != nil ||
		loop.handledPromiseSet != nil || loop.unhandledPromiseRejections != nil ||
		loop.handledPromiseRejections != nil || loop.dispatchPromiseRejection != nil ||
		loop.reportUnhandledPromiseRejection != nil {
		t.Fatal("reentrant close retained Promise rejection state or callbacks")
	}
	for i, promise := range pendingOrder {
		if promise != nil {
			t.Fatalf("outer detached batch retained Promise at index %d", i)
		}
	}
}


// Stage 3366: a handled transition queued during dispatch must not overtake
// the remainder of the detached handled-transition FIFO batch.
func TestBrowserEventLoopReentrantHandledRejectionFlushPreservesFIFO(t *testing.T) {
	runtime := js.New()
	first, _, _ := runtime.NewPromise()
	second, _, _ := runtime.NewPromise()
	third, _, _ := runtime.NewPromise()
	firstReason := runtime.ToValue("first")
	secondReason := runtime.ToValue("second")
	thirdReason := runtime.ToValue("third")
	loop := &browserEventLoop{
		reportedPromiseRejections: map[*js.Promise]js.Value{
			first: firstReason,
			second: secondReason,
			third: thirdReason,
		},
		pendingHandledPromiseRejections: []browserPromiseRejection{
			{Promise: first, Reason: firstReason},
			{Promise: second, Reason: secondReason},
		},
	}
	var dispatched []*js.Promise
	loop.dispatchPromiseRejection = func(event string, rejection browserPromiseRejection) bool {
		if event != "rejectionhandled" {
			t.Fatalf("event = %q, want rejectionhandled", event)
		}
		dispatched = append(dispatched, rejection.Promise)
		if rejection.Promise == first {
			loop.trackPromiseRejection(third, js.PromiseRejectionHandle)
			loop.flushPromiseRejections()
			if len(dispatched) != 1 {
				t.Fatalf("nested flush dispatched %d transitions, want 0 additional", len(dispatched)-1)
			}
		}
		return true
	}

	loop.flushPromiseRejections()
	if len(dispatched) != 2 || dispatched[0] != first || dispatched[1] != second {
		t.Fatalf("first flush order = %v, want [first second]", dispatched)
	}
	if len(loop.pendingHandledPromiseRejections) != 1 ||
		loop.pendingHandledPromiseRejections[0].Promise != third ||
		loop.pendingHandledPromiseRejections[0].Reason.String() != "third" {
		t.Fatal("reentrant handled transition was not retained for the next checkpoint")
	}

	loop.flushPromiseRejections()
	if len(dispatched) != 3 || dispatched[2] != third {
		t.Fatalf("final dispatch order = %v, want [first second third]", dispatched)
	}
	if len(loop.pendingHandledPromiseRejections) != 0 {
		t.Fatal("handled transition queue was not drained")
	}
}


// Stage 3367: closing from a handled-transition callback after a recursive
// flush attempt must clear both detached and newly queued transition storage.
func TestBrowserEventLoopReentrantHandledFlushThenCloseClearsQueues(t *testing.T) {
	runtime := js.New()
	first, _, _ := runtime.NewPromise()
	second, _, _ := runtime.NewPromise()
	third, _, _ := runtime.NewPromise()
	firstReason := runtime.ToValue("first")
	secondReason := runtime.ToValue("second")
	thirdReason := runtime.ToValue("third")
	detached := []browserPromiseRejection{
		{Promise: first, Reason: firstReason},
		{Promise: second, Reason: secondReason},
	}
	loop := &browserEventLoop{
		reportedPromiseRejections: map[*js.Promise]js.Value{
			first: firstReason,
			second: secondReason,
			third: thirdReason,
		},
		pendingHandledPromiseRejections: detached,
	}
	dispatches := 0
	loop.dispatchPromiseRejection = func(event string, rejection browserPromiseRejection) bool {
		dispatches++
		if event != "rejectionhandled" || rejection.Promise != first {
			t.Fatalf("dispatch %d = %q for Promise %p, want first rejectionhandled", dispatches, event, rejection.Promise)
		}
		loop.trackPromiseRejection(third, js.PromiseRejectionHandle)
		loop.flushPromiseRejections()
		if dispatches != 1 {
			t.Fatalf("nested flush dispatches = %d, want 1", dispatches)
		}
		loop.close()
		return false
	}

	loop.flushPromiseRejections()

	if dispatches != 1 {
		t.Fatalf("rejectionhandled dispatches = %d, want 1", dispatches)
	}
	if !loop.closed || loop.flushingPromiseRejections {
		t.Fatal("close did not leave EventLoop closed with flush guard reset")
	}
	if loop.pendingHandledPromiseRejections != nil || loop.reportedPromiseRejections != nil ||
		loop.handledPromiseSet != nil || loop.handledPromiseRejections != nil ||
		loop.unhandledPromiseRejections != nil || loop.dispatchPromiseRejection != nil ||
		loop.reportUnhandledPromiseRejection != nil {
		t.Fatal("reentrant close retained handled rejection state or callbacks")
	}
	for i, rejection := range detached {
		if rejection.Promise != nil || rejection.Reason != nil {
			t.Fatalf("detached handled queue retained entry %d: %#v", i, rejection)
		}
	}
}


// Stage 3368: tasks queued by tasks or microtasks are deferred to later turns,
// while microtasks queued during a checkpoint drain before the next task.
func TestBrowserEventLoopPreservesTaskTurnsAndMicrotaskQuiescence(t *testing.T) {
	loop := &browserEventLoop{}
	var order []string

	if err := loop.enqueueTask(func(context.Context) error {
		order = append(order, "task-1")
		if err := loop.enqueueTask(func(context.Context) error {
			order = append(order, "task-3")
			return nil
		}); err != nil {
			return err
		}
		return loop.enqueueMicrotask(func(context.Context) error {
			order = append(order, "microtask-1")
			if err := loop.enqueueTask(func(context.Context) error {
				order = append(order, "task-4")
				return nil
			}); err != nil {
				return err
			}
			return loop.enqueueMicrotask(func(context.Context) error {
				order = append(order, "microtask-2")
				return nil
			})
		})
	}); err != nil {
		t.Fatalf("enqueue first task: %v", err)
	}
	if err := loop.enqueueTask(func(context.Context) error {
		order = append(order, "task-2")
		return nil
	}); err != nil {
		t.Fatalf("enqueue second task: %v", err)
	}

	run, err := loop.runNextTask(context.Background())
	if err != nil || !run {
		t.Fatalf("first runNextTask = (%v, %v), want (true, nil)", run, err)
	}
	want := []string{"task-1", "microtask-1", "microtask-2"}
	if strings.Join(order, ",") != strings.Join(want, ",") {
		t.Fatalf("first turn order = %v, want %v", order, want)
	}
	if len(loop.tasks) != 3 || len(loop.microtasks) != 0 {
		t.Fatalf("queues after first turn = tasks:%d microtasks:%d, want tasks:3 microtasks:0", len(loop.tasks), len(loop.microtasks))
	}

	for _, expected := range []string{"task-2", "task-3", "task-4"} {
		run, err = loop.runNextTask(context.Background())
		if err != nil || !run {
			t.Fatalf("runNextTask for %s = (%v, %v), want (true, nil)", expected, run, err)
		}
		if got := order[len(order)-1]; got != expected {
			t.Fatalf("last callback = %q, want %q (full order %v)", got, expected, order)
		}
	}
	run, err = loop.runNextTask(context.Background())
	if err != nil || run {
		t.Fatalf("runNextTask after draining = (%v, %v), want (false, nil)", run, err)
	}
	want = []string{"task-1", "microtask-1", "microtask-2", "task-2", "task-3", "task-4"}
	if strings.Join(order, ",") != strings.Join(want, ",") {
		t.Fatalf("final event-loop order = %v, want %v", order, want)
	}
}


// Stage 3517: cancellation after an event-loop task has started consumes only
// that task and preserves queued tasks and microtasks for the next turn.
func TestBrowserEventLoopTaskCancellationPreservesPendingWork(t *testing.T) {
	loop := &browserEventLoop{}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var order []string

	if err := loop.enqueueTask(func(context.Context) error {
		order = append(order, "active-task")
		cancel()
		return nil
	}); err != nil {
		t.Fatalf("enqueue active task: %v", err)
	}
	if err := loop.enqueueTask(func(context.Context) error {
		order = append(order, "pending-task")
		return nil
	}); err != nil {
		t.Fatalf("enqueue pending task: %v", err)
	}
	if err := loop.enqueueMicrotask(func(context.Context) error {
		order = append(order, "pending-microtask")
		return nil
	}); err != nil {
		t.Fatalf("enqueue pending microtask: %v", err)
	}

	run, err := loop.runNextTask(ctx)
	if !run || err != context.Canceled {
		t.Fatalf("canceled runNextTask = (%v, %v), want (true, context.Canceled)", run, err)
	}
	if len(loop.tasks) != 1 || len(loop.microtasks) != 1 {
		t.Fatalf("queues after cancellation = tasks:%d microtasks:%d, want 1 and 1", len(loop.tasks), len(loop.microtasks))
	}
	if len(order) != 1 || order[0] != "active-task" {
		t.Fatalf("callbacks before recovery = %v, want [active-task]", order)
	}

	run, err = loop.runNextTask(context.Background())
	if !run || err != nil {
		t.Fatalf("resumed runNextTask = (%v, %v), want (true, nil)", run, err)
	}
	want := []string{"active-task", "pending-task", "pending-microtask"}
	if strings.Join(order, ",") != strings.Join(want, ",") {
		t.Fatalf("callbacks after recovery = %v, want %v", order, want)
	}
	if len(loop.tasks) != 0 || len(loop.microtasks) != 0 {
		t.Fatalf("queues after recovery = tasks:%d microtasks:%d, want both empty", len(loop.tasks), len(loop.microtasks))
	}
}

// Stage 3518: work enqueued by a task that then cancels its context must
// remain available for a later event-loop turn.
func TestBrowserEventLoopTaskCancellationPreservesReentrantWork(t *testing.T) {
	loop := &browserEventLoop{}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var order []string

	if err := loop.enqueueTask(func(context.Context) error {
		order = append(order, "active-task")
		if err := loop.enqueueTask(func(context.Context) error {
			order = append(order, "reentrant-task")
			return nil
		}); err != nil {
			return err
		}
		if err := loop.enqueueMicrotask(func(context.Context) error {
			order = append(order, "reentrant-microtask")
			return nil
		}); err != nil {
			return err
		}
		cancel()
		return nil
	}); err != nil {
		t.Fatalf("enqueue active task: %v", err)
	}

	run, err := loop.runNextTask(ctx)
	if !run || err != context.Canceled {
		t.Fatalf("canceled runNextTask = (%v, %v), want (true, context.Canceled)", run, err)
	}
	if len(loop.tasks) != 1 || len(loop.microtasks) != 1 {
		t.Fatalf("queues after cancellation = tasks:%d microtasks:%d, want 1 and 1", len(loop.tasks), len(loop.microtasks))
	}
	if strings.Join(order, ",") != "active-task" {
		t.Fatalf("callbacks before recovery = %v, want [active-task]", order)
	}

	run, err = loop.runNextTask(context.Background())
	if !run || err != nil {
		t.Fatalf("resumed runNextTask = (%v, %v), want (true, nil)", run, err)
	}
	want := []string{"active-task", "reentrant-task", "reentrant-microtask"}
	if strings.Join(order, ",") != strings.Join(want, ",") {
		t.Fatalf("callbacks after recovery = %v, want %v", order, want)
	}
	if len(loop.tasks) != 0 || len(loop.microtasks) != 0 {
		t.Fatalf("queues after recovery = tasks:%d microtasks:%d, want both empty", len(loop.tasks), len(loop.microtasks))
	}
}

// Stage 3519: work enqueued by a microtask that then cancels its context
// must remain available for a later event-loop turn.
func TestBrowserEventLoopMicrotaskCancellationPreservesReentrantWork(t *testing.T) {
	loop := &browserEventLoop{}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var order []string

	if err := loop.enqueueTask(func(context.Context) error {
		order = append(order, "active-task")
		return loop.enqueueMicrotask(func(context.Context) error {
			order = append(order, "active-microtask")
			if err := loop.enqueueTask(func(context.Context) error {
				order = append(order, "reentrant-task")
				return nil
			}); err != nil {
				return err
			}
			if err := loop.enqueueMicrotask(func(context.Context) error {
				order = append(order, "reentrant-microtask")
				return nil
			}); err != nil {
				return err
			}
			cancel()
			return nil
		})
	}); err != nil {
		t.Fatalf("enqueue active task: %v", err)
	}

	run, err := loop.runNextTask(ctx)
	if !run || err != context.Canceled {
		t.Fatalf("canceled runNextTask = (%v, %v), want (true, context.Canceled)", run, err)
	}
	if len(loop.tasks) != 1 || len(loop.microtasks) != 1 {
		t.Fatalf("queues after cancellation = tasks:%d microtasks:%d, want 1 and 1", len(loop.tasks), len(loop.microtasks))
	}
	if strings.Join(order, ",") != "active-task,active-microtask" {
		t.Fatalf("callbacks before recovery = %v, want [active-task active-microtask]", order)
	}

	run, err = loop.runNextTask(context.Background())
	if !run || err != nil {
		t.Fatalf("resumed runNextTask = (%v, %v), want (true, nil)", run, err)
	}
	want := []string{"active-task", "active-microtask", "reentrant-task", "reentrant-microtask"}
	if strings.Join(order, ",") != strings.Join(want, ",") {
		t.Fatalf("callbacks after recovery = %v, want %v", order, want)
	}
	if len(loop.tasks) != 0 || len(loop.microtasks) != 0 {
		t.Fatalf("queues after recovery = tasks:%d microtasks:%d, want both empty", len(loop.tasks), len(loop.microtasks))
	}
}

// Stage 3520: Runtime jobs that enqueue event-loop work before canceling
// their context must leave that work available for a later turn.
func TestBrowserEventLoopRuntimeJobCancellationPreservesReentrantWork(t *testing.T) {
	loop := &browserEventLoop{}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var order []string
	jobRuns := 0
	loop.runRuntimeJobs = func() {
		jobRuns++
		if jobRuns != 1 {
			return
		}
		if err := loop.enqueueTask(func(context.Context) error {
			order = append(order, "runtime-enqueued-task")
			return nil
		}); err != nil {
			panic(err)
		}
		if err := loop.enqueueMicrotask(func(context.Context) error {
			order = append(order, "runtime-enqueued-microtask")
			return nil
		}); err != nil {
			panic(err)
		}
		cancel()
	}

	if err := loop.enqueueMicrotask(func(context.Context) error {
		order = append(order, "preexisting-microtask")
		return nil
	}); err != nil {
		t.Fatalf("enqueue preexisting microtask: %v", err)
	}
	err := loop.performMicrotaskCheckpoint(ctx)
	if err != context.Canceled {
		t.Fatalf("canceled checkpoint error = %v, want context.Canceled", err)
	}
	if len(loop.tasks) != 1 || len(loop.microtasks) != 2 {
		t.Fatalf("queues after cancellation = tasks:%d microtasks:%d, want 1 and 2", len(loop.tasks), len(loop.microtasks))
	}
	if len(order) != 0 {
		t.Fatalf("callbacks before recovery = %v, want none", order)
	}

	run, err := loop.runNextTask(context.Background())
	if !run || err != nil {
		t.Fatalf("resumed runNextTask = (%v, %v), want (true, nil)", run, err)
	}
	want := []string{"runtime-enqueued-task", "preexisting-microtask", "runtime-enqueued-microtask"}
	if strings.Join(order, ",") != strings.Join(want, ",") {
		t.Fatalf("callbacks after recovery = %v, want %v", order, want)
	}
	if len(loop.tasks) != 0 || len(loop.microtasks) != 0 {
		t.Fatalf("queues after recovery = tasks:%d microtasks:%d, want both empty", len(loop.tasks), len(loop.microtasks))
	}
}

// Stage 3521: Runtime jobs that cancel after a microtask must preserve
// the remaining FIFO queue and any work they enqueue before cancellation.
func TestBrowserEventLoopRuntimeJobCancellationAfterMicrotaskPreservesPendingWork(t *testing.T) {
	loop := &browserEventLoop{}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var order []string
	jobRuns := 0
	loop.runRuntimeJobs = func() {
		jobRuns++
		if jobRuns != 2 {
			return
		}
		if err := loop.enqueueTask(func(context.Context) error {
			order = append(order, "runtime-enqueued-task")
			return nil
		}); err != nil {
			panic(err)
		}
		if err := loop.enqueueMicrotask(func(context.Context) error {
			order = append(order, "runtime-enqueued-microtask")
			return nil
		}); err != nil {
			panic(err)
		}
		cancel()
	}

	if err := loop.enqueueMicrotask(func(context.Context) error {
		order = append(order, "completed-microtask")
		return nil
	}); err != nil {
		t.Fatalf("enqueue completed microtask: %v", err)
	}
	if err := loop.enqueueMicrotask(func(context.Context) error {
		order = append(order, "pending-microtask")
		return nil
	}); err != nil {
		t.Fatalf("enqueue pending microtask: %v", err)
	}

	err := loop.performMicrotaskCheckpoint(ctx)
	if err != context.Canceled {
		t.Fatalf("canceled checkpoint error = %v, want context.Canceled", err)
	}
	if jobRuns != 2 {
		t.Fatalf("Runtime job runs before recovery = %d, want 2", jobRuns)
	}
	if len(loop.tasks) != 1 || len(loop.microtasks) != 2 {
		t.Fatalf("queues after cancellation = tasks:%d microtasks:%d, want 1 and 2", len(loop.tasks), len(loop.microtasks))
	}
	if strings.Join(order, ",") != "completed-microtask" {
		t.Fatalf("callbacks before recovery = %v, want [completed-microtask]", order)
	}

	run, err := loop.runNextTask(context.Background())
	if !run || err != nil {
		t.Fatalf("resumed runNextTask = (%v, %v), want (true, nil)", run, err)
	}
	want := []string{"completed-microtask", "runtime-enqueued-task", "pending-microtask", "runtime-enqueued-microtask"}
	if strings.Join(order, ",") != strings.Join(want, ",") {
		t.Fatalf("callbacks after recovery = %v, want %v", order, want)
	}
	if len(loop.tasks) != 0 || len(loop.microtasks) != 0 {
		t.Fatalf("queues after recovery = tasks:%d microtasks:%d, want both empty", len(loop.tasks), len(loop.microtasks))
	}
}

// Stage 3522: cancellation during Promise rejection event dispatch must
// be returned by the enclosing microtask checkpoint after the FIFO batch.
func TestBrowserEventLoopPromiseRejectionDispatchCancellationIsReturned(t *testing.T) {
	runtime := js.New()
	first, _, rejectFirst := runtime.NewPromise()
	second, _, rejectSecond := runtime.NewPromise()
	rejectFirst(runtime.ToValue("first"))
	rejectSecond(runtime.ToValue("second"))

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	loop := &browserEventLoop{
		pendingPromiseRejections: map[*js.Promise]js.Value{
			first: runtime.ToValue("first"),
			second: runtime.ToValue("second"),
		},
		pendingPromiseRejectionOrder: []*js.Promise{first, second},
	}
	var order []*js.Promise
	loop.dispatchPromiseRejection = func(event string, rejection browserPromiseRejection) bool {
		if event != "unhandledrejection" {
			t.Fatalf("dispatch event = %q, want unhandledrejection", event)
		}
		order = append(order, rejection.Promise)
		if rejection.Promise == first {
			cancel()
		}
		return true
	}

	err := loop.performMicrotaskCheckpoint(ctx)
	if err != context.Canceled {
		t.Fatalf("checkpoint error = %v, want context.Canceled", err)
	}
	if len(order) != 2 || order[0] != first || order[1] != second {
		t.Fatalf("rejection dispatch order = %#v, want [first second]", order)
	}
	if len(loop.pendingPromiseRejections) != 0 || len(loop.pendingPromiseRejectionOrder) != 0 {
		t.Fatal("completed rejection batch remains queued after checkpoint")
	}
}

// Stage 3523: cancellation from a rejectionhandled listener must also
// propagate after the checkpoint finishes its synchronous handled-event batch.
func TestBrowserEventLoopHandledRejectionDispatchCancellationIsReturned(t *testing.T) {
	runtime := js.New()
	first, _, _ := runtime.NewPromise()
	second, _, _ := runtime.NewPromise()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	loop := &browserEventLoop{
		pendingHandledPromiseRejections: []browserPromiseRejection{
			{Promise: first, Reason: runtime.ToValue("first")},
			{Promise: second, Reason: runtime.ToValue("second")},
		},
	}
	var order []*js.Promise
	loop.dispatchPromiseRejection = func(event string, rejection browserPromiseRejection) bool {
		if event != "rejectionhandled" {
			t.Fatalf("dispatch event = %q, want rejectionhandled", event)
		}
		order = append(order, rejection.Promise)
		if rejection.Promise == first {
			cancel()
		}
		return false
	}

	err := loop.performMicrotaskCheckpoint(ctx)
	if err != context.Canceled {
		t.Fatalf("checkpoint error = %v, want context.Canceled", err)
	}
	if len(order) != 2 || order[0] != first || order[1] != second {
		t.Fatalf("handled rejection dispatch order = %#v, want [first second]", order)
	}
	if len(loop.pendingHandledPromiseRejections) != 0 {
		t.Fatalf("pending handled rejection count = %d, want 0", len(loop.pendingHandledPromiseRejections))
	}
}

// Stage 3524: cancellation from the fallback rejection reporter must be
// propagated after the synchronous unhandled-rejection batch is drained.
func TestBrowserEventLoopFallbackRejectionReporterCancellationIsReturned(t *testing.T) {
	runtime := js.New()
	first, _, rejectFirst := runtime.NewPromise()
	second, _, rejectSecond := runtime.NewPromise()
	rejectFirst(runtime.ToValue("first"))
	rejectSecond(runtime.ToValue("second"))

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	loop := &browserEventLoop{
		pendingPromiseRejections: map[*js.Promise]js.Value{
			first: runtime.ToValue("first"),
			second: runtime.ToValue("second"),
		},
		pendingPromiseRejectionOrder: []*js.Promise{first, second},
		dispatchPromiseRejection: func(event string, rejection browserPromiseRejection) bool {
			if event != "unhandledrejection" {
				t.Fatalf("dispatch event = %q, want unhandledrejection", event)
			}
			return false
		},
	}
	var reported []*js.Promise
	loop.reportUnhandledPromiseRejection = func(rejection browserPromiseRejection) {
		reported = append(reported, rejection.Promise)
		if rejection.Promise == first {
			cancel()
		}
	}

	err := loop.performMicrotaskCheckpoint(ctx)
	if err != context.Canceled {
		t.Fatalf("checkpoint error = %v, want context.Canceled", err)
	}
	if len(reported) != 2 || reported[0] != first || reported[1] != second {
		t.Fatalf("fallback report order = %#v, want [first second]", reported)
	}
	if len(loop.pendingPromiseRejections) != 0 || len(loop.pendingPromiseRejectionOrder) != 0 {
		t.Fatal("completed fallback rejection batch remains queued")
	}
}

// Stage 3369: a canceled context must prevent Runtime jobs from starting,
// and cancellation during a microtask must preserve the unexecuted queue.
func TestBrowserEventLoopMicrotaskCheckpointHonorsContextCancellation(t *testing.T) {
	t.Run("already canceled", func(t *testing.T) {
		loop := &browserEventLoop{}
		var runtimeJobs, microtasks int
		loop.runRuntimeJobs = func() { runtimeJobs++ }
		if err := loop.enqueueMicrotask(func(context.Context) error {
			microtasks++
			return nil
		}); err != nil {
			t.Fatalf("enqueue microtask: %v", err)
		}

		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		err := loop.performMicrotaskCheckpoint(ctx)
		if err != context.Canceled {
			t.Fatalf("checkpoint error = %v, want context.Canceled", err)
		}
		if runtimeJobs != 0 || microtasks != 0 {
			t.Fatalf("callbacks after pre-cancellation: Runtime jobs=%d microtasks=%d, want 0 and 0", runtimeJobs, microtasks)
		}
		if len(loop.microtasks) != 1 {
			t.Fatalf("pending microtasks = %d, want 1 preserved callback", len(loop.microtasks))
		}
	})

	t.Run("canceled by Runtime jobs", func(t *testing.T) {
		loop := &browserEventLoop{}
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		var microtaskCalls int
		loop.runRuntimeJobs = cancel
		if err := loop.enqueueMicrotask(func(context.Context) error {
			microtaskCalls++
			return nil
		}); err != nil {
			t.Fatalf("enqueue microtask: %v", err)
		}

		err := loop.performMicrotaskCheckpoint(ctx)
		if err != context.Canceled {
			t.Fatalf("checkpoint error = %v, want context.Canceled", err)
		}
		if microtaskCalls != 0 || len(loop.microtasks) != 1 {
			t.Fatalf("microtask calls=%d pending=%d, want 0 calls and 1 preserved callback", microtaskCalls, len(loop.microtasks))
		}
	})

	t.Run("canceled by running microtask", func(t *testing.T) {
		loop := &browserEventLoop{}
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		var runtimeJobs, firstCalls, secondCalls int
		loop.runRuntimeJobs = func() { runtimeJobs++ }
		if err := loop.enqueueMicrotask(func(context.Context) error {
			firstCalls++
			cancel()
			return nil
		}); err != nil {
			t.Fatalf("enqueue first microtask: %v", err)
		}
		if err := loop.enqueueMicrotask(func(context.Context) error {
			secondCalls++
			return nil
		}); err != nil {
			t.Fatalf("enqueue second microtask: %v", err)
		}

		err := loop.performMicrotaskCheckpoint(ctx)
		if err != context.Canceled {
			t.Fatalf("checkpoint error = %v, want context.Canceled", err)
		}
		if firstCalls != 1 || secondCalls != 0 {
			t.Fatalf("microtask calls = (%d, %d), want (1, 0)", firstCalls, secondCalls)
		}
		if runtimeJobs != 1 {
			t.Fatalf("Runtime job callbacks = %d, want only the initial callback", runtimeJobs)
		}
		if len(loop.microtasks) != 1 {
			t.Fatalf("pending microtasks = %d, want 1 preserved callback", len(loop.microtasks))
		}
	})
}


// Stage 3370: hitting the per-checkpoint budget must leave queued work
// available for a later checkpoint instead of dropping the remaining task.
func TestBrowserEventLoopMicrotaskCheckpointBudgetPreservesPendingWork(t *testing.T) {
	loop := &browserEventLoop{}
	var calls int
	var enqueueNext func() error
	enqueueNext = func() error {
		return loop.enqueueMicrotask(func(context.Context) error {
			calls++
			if calls <= maxMicrotasksPerCheckpoint {
				return enqueueNext()
			}
			return nil
		})
	}
	if err := enqueueNext(); err != nil {
		t.Fatalf("enqueue initial microtask: %v", err)
	}

	err := loop.performMicrotaskCheckpoint(context.Background())
	if err == nil || !strings.Contains(err.Error(), "microtask checkpoint exceeded") {
		t.Fatalf("first checkpoint error = %v, want microtask budget error", err)
	}
	if calls != maxMicrotasksPerCheckpoint {
		t.Fatalf("microtask calls after budget = %d, want %d", calls, maxMicrotasksPerCheckpoint)
	}
	if len(loop.microtasks) != 1 {
		t.Fatalf("pending microtasks after budget = %d, want 1 retained callback", len(loop.microtasks))
	}

	if err := loop.performMicrotaskCheckpoint(context.Background()); err != nil {
		t.Fatalf("second checkpoint after budget: %v", err)
	}
	if calls != maxMicrotasksPerCheckpoint+1 {
		t.Fatalf("total microtask calls = %d, want %d", calls, maxMicrotasksPerCheckpoint+1)
	}
	if len(loop.microtasks) != 0 {
		t.Fatalf("pending microtasks after recovery = %d, want 0", len(loop.microtasks))
	}
}


// Stage 3371: callback failures stop the current turn without discarding
// callbacks that were already queued behind the failing callback.
func TestBrowserEventLoopCallbackErrorsPreservePendingWork(t *testing.T) {
	t.Run("task failure", func(t *testing.T) {
		loop := &browserEventLoop{}
		var order []string
		if err := loop.enqueueTask(func(context.Context) error {
			order = append(order, "failed-task")
			return context.Canceled
		}); err != nil {
			t.Fatalf("enqueue failing task: %v", err)
		}
		if err := loop.enqueueTask(func(context.Context) error {
			order = append(order, "next-task")
			return nil
		}); err != nil {
			t.Fatalf("enqueue next task: %v", err)
		}
		if err := loop.enqueueMicrotask(func(context.Context) error {
			order = append(order, "pending-microtask")
			return nil
		}); err != nil {
			t.Fatalf("enqueue microtask: %v", err)
		}

		run, err := loop.runNextTask(context.Background())
		if !run || err == nil || !strings.Contains(err.Error(), "context canceled") {
			t.Fatalf("first runNextTask = (%v, %v), want (true, wrapped cancellation)", run, err)
		}
		if len(loop.tasks) != 1 || len(loop.microtasks) != 1 {
			t.Fatalf("queues after task failure = tasks:%d microtasks:%d, want 1 and 1", len(loop.tasks), len(loop.microtasks))
		}

		run, err = loop.runNextTask(context.Background())
		if !run || err != nil {
			t.Fatalf("second runNextTask = (%v, %v), want (true, nil)", run, err)
		}
		want := []string{"failed-task", "next-task", "pending-microtask"}
		if strings.Join(order, ",") != strings.Join(want, ",") {
			t.Fatalf("callback order = %v, want %v", order, want)
		}
	})

	t.Run("microtask failure", func(t *testing.T) {
		loop := &browserEventLoop{}
		var order []string
		if err := loop.enqueueTask(func(context.Context) error {
			order = append(order, "task-1")
			return nil
		}); err != nil {
			t.Fatalf("enqueue first task: %v", err)
		}
		if err := loop.enqueueTask(func(context.Context) error {
			order = append(order, "task-2")
			return nil
		}); err != nil {
			t.Fatalf("enqueue second task: %v", err)
		}
		if err := loop.enqueueMicrotask(func(context.Context) error {
			order = append(order, "failed-microtask")
			return context.Canceled
		}); err != nil {
			t.Fatalf("enqueue failing microtask: %v", err)
		}
		if err := loop.enqueueMicrotask(func(context.Context) error {
			order = append(order, "pending-microtask")
			return nil
		}); err != nil {
			t.Fatalf("enqueue pending microtask: %v", err)
		}

		run, err := loop.runNextTask(context.Background())
		if !run || err == nil || !strings.Contains(err.Error(), "context canceled") {
			t.Fatalf("first runNextTask = (%v, %v), want (true, wrapped cancellation)", run, err)
		}
		if len(loop.tasks) != 1 || len(loop.microtasks) != 1 {
			t.Fatalf("queues after microtask failure = tasks:%d microtasks:%d, want 1 and 1", len(loop.tasks), len(loop.microtasks))
		}

		run, err = loop.runNextTask(context.Background())
		if !run || err != nil {
			t.Fatalf("second runNextTask = (%v, %v), want (true, nil)", run, err)
		}
		want := []string{"task-1", "failed-microtask", "task-2", "pending-microtask"}
		if strings.Join(order, ",") != strings.Join(want, ",") {
			t.Fatalf("callback order = %v, want %v", order, want)
		}
	})
}


// Stage 3372: a panic from Promise rejection event dispatch must not drop
// the not-yet-dispatched tail of either detached FIFO batch.
func TestBrowserEventLoopPromiseRejectionDispatchPanicPreservesPendingEvents(t *testing.T) {
	t.Run("unhandled rejection", func(t *testing.T) {
		runtime := js.New()
		first, _, rejectFirst := runtime.NewPromise()
		second, _, rejectSecond := runtime.NewPromise()
		third, _, rejectThird := runtime.NewPromise()
		rejectFirst(runtime.ToValue("first"))
		rejectSecond(runtime.ToValue("second"))
		rejectThird(runtime.ToValue("third"))
		loop := &browserEventLoop{
			pendingPromiseRejections: map[*js.Promise]js.Value{
				first: runtime.ToValue("first"),
				second: runtime.ToValue("second"),
				third: runtime.ToValue("third"),
			},
			pendingPromiseRejectionOrder: []*js.Promise{first, second, third},
		}
		var dispatched []*js.Promise
		shouldPanic := true
		loop.dispatchPromiseRejection = func(event string, rejection browserPromiseRejection) bool {
			if event != "unhandledrejection" {
				t.Fatalf("event = %q, want unhandledrejection", event)
			}
			dispatched = append(dispatched, rejection.Promise)
			if shouldPanic {
				shouldPanic = false
				panic("dispatch failed")
			}
			return true
		}

		func() {
			defer func() {
				if recovered := recover(); recovered != "dispatch failed" {
					t.Fatalf("panic = %v, want dispatch failed", recovered)
				}
			}()
			loop.flushPromiseRejections()
		}()
		if len(dispatched) != 1 || dispatched[0] != first {
			t.Fatalf("dispatched before recovery = %#v, want [first]", dispatched)
		}
		if len(loop.pendingPromiseRejectionOrder) != 2 ||
			loop.pendingPromiseRejectionOrder[0] != second ||
			loop.pendingPromiseRejectionOrder[1] != third {
			t.Fatalf("pending order after panic = %#v, want [second third]", loop.pendingPromiseRejectionOrder)
		}

		loop.flushPromiseRejections()
		if len(dispatched) != 3 || dispatched[1] != second || dispatched[2] != third {
			t.Fatalf("dispatch order after recovery = %#v, want [first second third]", dispatched)
		}
	})

	t.Run("rejection handled", func(t *testing.T) {
		runtime := js.New()
		first, _, _ := runtime.NewPromise()
		second, _, _ := runtime.NewPromise()
		third, _, _ := runtime.NewPromise()
		loop := &browserEventLoop{
			pendingHandledPromiseRejections: []browserPromiseRejection{
				{Promise: first, Reason: runtime.ToValue("first")},
				{Promise: second, Reason: runtime.ToValue("second")},
				{Promise: third, Reason: runtime.ToValue("third")},
			},
		}
		var dispatched []*js.Promise
		shouldPanic := true
		loop.dispatchPromiseRejection = func(event string, rejection browserPromiseRejection) bool {
			if event != "rejectionhandled" {
				t.Fatalf("event = %q, want rejectionhandled", event)
			}
			dispatched = append(dispatched, rejection.Promise)
			if shouldPanic {
				shouldPanic = false
				panic("handled dispatch failed")
			}
			return false
		}

		func() {
			defer func() {
				if recovered := recover(); recovered != "handled dispatch failed" {
					t.Fatalf("panic = %v, want handled dispatch failed", recovered)
				}
			}()
			loop.flushPromiseRejections()
		}()
		if len(dispatched) != 1 || dispatched[0] != first {
			t.Fatalf("dispatched before recovery = %#v, want [first]", dispatched)
		}
		if len(loop.pendingHandledPromiseRejections) != 2 ||
			loop.pendingHandledPromiseRejections[0].Promise != second ||
			loop.pendingHandledPromiseRejections[1].Promise != third {
			t.Fatalf("pending handled queue after panic = %#v, want [second third]", loop.pendingHandledPromiseRejections)
		}

		loop.flushPromiseRejections()
		if len(dispatched) != 3 || dispatched[1] != second || dispatched[2] != third {
			t.Fatalf("handled dispatch order after recovery = %#v, want [first second third]", dispatched)
		}
	})
}

// Stage 3373: a Runtime Jobs panic must not consume the queued microtask batch.
func TestBrowserEventLoopRuntimeJobsPanicPreservesPendingMicrotasks(t *testing.T) {
	loop := &browserEventLoop{}
	var order []string
	loop.microtasks = append(loop.microtasks, func(context.Context) error {
		order = append(order, "microtask")
		return nil
	})
	jobRuns := 0
	loop.runRuntimeJobs = func() {
		jobRuns++
		if jobRuns == 1 {
			panic("runtime jobs failed")
		}
		order = append(order, "runtime-jobs")
	}

	func() {
		defer func() {
			if recovered := recover(); recovered != "runtime jobs failed" {
				t.Fatalf("panic = %v, want runtime jobs failed", recovered)
			}
		}()
		if err := loop.performMicrotaskCheckpoint(context.Background()); err != nil {
			t.Fatalf("first checkpoint error = %v", err)
		}
	}()
	if len(loop.microtasks) != 1 || len(order) != 0 {
		t.Fatalf("after Runtime Jobs panic: microtasks=%d order=%v, want one pending microtask and no callbacks", len(loop.microtasks), order)
	}

	if err := loop.performMicrotaskCheckpoint(context.Background()); err != nil {
		t.Fatalf("second checkpoint error = %v", err)
	}
	if len(loop.microtasks) != 0 {
		t.Fatalf("microtasks after recovery = %d, want 0", len(loop.microtasks))
	}
	if len(order) != 3 || order[0] != "runtime-jobs" || order[1] != "microtask" || order[2] != "runtime-jobs" {
		t.Fatalf("callback order after recovery = %v, want [runtime-jobs microtask runtime-jobs]", order)
	}
}


func TestBrowserEventLoopRuntimeJobsPanicAfterMicrotaskPreservesRemainingWork(t *testing.T) {
	loop := &browserEventLoop{}
	var order []string
	loop.microtasks = append(loop.microtasks,
		func(context.Context) error {
			order = append(order, "first-microtask")
			return nil
		},
		func(context.Context) error {
			order = append(order, "second-microtask")
			return nil
		},
	)
	jobRuns := 0
	loop.runRuntimeJobs = func() {
		jobRuns++
		switch jobRuns {
		case 1:
			order = append(order, "initial-runtime-jobs")
		case 2:
			order = append(order, "panicking-runtime-jobs")
			panic("runtime jobs failed after microtask")
		default:
			order = append(order, "resumed-runtime-jobs")
		}
	}

	func() {
		defer func() {
			if recovered := recover(); recovered != "runtime jobs failed after microtask" {
				t.Fatalf("panic = %v, want runtime jobs failed after microtask", recovered)
			}
		}()
		if err := loop.performMicrotaskCheckpoint(context.Background()); err != nil {
			t.Fatalf("first checkpoint error = %v", err)
		}
	}()
	if len(loop.microtasks) != 1 || len(order) != 3 {
		t.Fatalf("after Runtime Jobs panic: microtasks=%d order=%v, want one pending microtask and three completed callbacks", len(loop.microtasks), order)
	}
	if order[0] != "initial-runtime-jobs" || order[1] != "first-microtask" || order[2] != "panicking-runtime-jobs" {
		t.Fatalf("callback order before recovery = %v, want [initial-runtime-jobs first-microtask panicking-runtime-jobs]", order)
	}

	if err := loop.performMicrotaskCheckpoint(context.Background()); err != nil {
		t.Fatalf("second checkpoint error = %v", err)
	}
	if len(loop.microtasks) != 0 {
		t.Fatalf("microtasks after recovery = %d, want 0", len(loop.microtasks))
	}
	want := []string{
		"initial-runtime-jobs",
		"first-microtask",
		"panicking-runtime-jobs",
		"resumed-runtime-jobs",
		"second-microtask",
		"resumed-runtime-jobs",
	}
	if len(order) != len(want) {
		t.Fatalf("callback order after recovery = %v, want %v", order, want)
	}
	for i := range want {
		if order[i] != want[i] {
			t.Fatalf("callback order after recovery = %v, want %v", order, want)
		}
	}
}

// Stage 3376: callback panics consume only the active callback and preserve
// later task and microtask work for a subsequent event-loop turn.
func TestBrowserEventLoopCallbackPanicsPreservePendingWork(t *testing.T) {
	t.Run("task panic", func(t *testing.T) {
		loop := &browserEventLoop{}
		var order []string
		if err := loop.enqueueTask(func(context.Context) error {
			order = append(order, "panicking-task")
			panic("task failed")
		}); err != nil {
			t.Fatalf("enqueue panicking task: %v", err)
		}
		if err := loop.enqueueTask(func(context.Context) error {
			order = append(order, "next-task")
			return nil
		}); err != nil {
			t.Fatalf("enqueue next task: %v", err)
		}
		if err := loop.enqueueMicrotask(func(context.Context) error {
			order = append(order, "pending-microtask")
			return nil
		}); err != nil {
			t.Fatalf("enqueue pending microtask: %v", err)
		}

		func() {
			defer func() {
				if recovered := recover(); recovered != "task failed" {
					t.Fatalf("task panic = %v, want task failed", recovered)
				}
			}()
			_, _ = loop.runNextTask(context.Background())
		}()
		if len(loop.tasks) != 1 || len(loop.microtasks) != 1 {
			t.Fatalf("queues after task panic = tasks:%d microtasks:%d, want 1 and 1", len(loop.tasks), len(loop.microtasks))
		}
		if len(order) != 1 || order[0] != "panicking-task" {
			t.Fatalf("callbacks before task recovery = %v, want [panicking-task]", order)
		}

		run, err := loop.runNextTask(context.Background())
		if err != nil || !run {
			t.Fatalf("resumed runNextTask = (%v, %v), want (true, nil)", run, err)
		}
		want := []string{"panicking-task", "next-task", "pending-microtask"}
		if len(order) != len(want) {
			t.Fatalf("callbacks after task recovery = %v, want %v", order, want)
		}
		for i := range want {
			if order[i] != want[i] {
				t.Fatalf("callbacks after task recovery = %v, want %v", order, want)
			}
		}
	})

	t.Run("microtask panic", func(t *testing.T) {
		loop := &browserEventLoop{}
		var order []string
		if err := loop.enqueueMicrotask(func(context.Context) error {
			order = append(order, "panicking-microtask")
			panic("microtask failed")
		}); err != nil {
			t.Fatalf("enqueue panicking microtask: %v", err)
		}
		if err := loop.enqueueMicrotask(func(context.Context) error {
			order = append(order, "next-microtask")
			return nil
		}); err != nil {
			t.Fatalf("enqueue next microtask: %v", err)
		}
		if err := loop.enqueueTask(func(context.Context) error {
			order = append(order, "pending-task")
			return nil
		}); err != nil {
			t.Fatalf("enqueue pending task: %v", err)
		}

		func() {
			defer func() {
				if recovered := recover(); recovered != "microtask failed" {
					t.Fatalf("microtask panic = %v, want microtask failed", recovered)
				}
			}()
			if err := loop.performMicrotaskCheckpoint(context.Background()); err != nil {
				t.Fatalf("first checkpoint error = %v", err)
			}
		}()
		if len(loop.microtasks) != 1 || len(loop.tasks) != 1 {
			t.Fatalf("queues after microtask panic = microtasks:%d tasks:%d, want 1 and 1", len(loop.microtasks), len(loop.tasks))
		}
		if len(order) != 1 || order[0] != "panicking-microtask" {
			t.Fatalf("callbacks before microtask recovery = %v, want [panicking-microtask]", order)
		}

		run, err := loop.runNextTask(context.Background())
		if err != nil || !run {
			t.Fatalf("resumed runNextTask = (%v, %v), want (true, nil)", run, err)
		}
		want := []string{"panicking-microtask", "pending-task", "next-microtask"}
		if len(order) != len(want) {
			t.Fatalf("callbacks after microtask recovery = %v, want %v", order, want)
		}
		for i := range want {
			if order[i] != want[i] {
				t.Fatalf("callbacks after microtask recovery = %v, want %v", order, want)
			}
		}
	})
}

// Stage 3377: work enqueued reentrantly by a callback remains behind the
// already-pending FIFO tail even when that callback panics.
func TestBrowserEventLoopReentrantEnqueueBeforeCallbackPanicPreservesFIFO(t *testing.T) {
	t.Run("task", func(t *testing.T) {
		loop := &browserEventLoop{}
		var order []string
		_ = loop.enqueueTask(func(context.Context) error {
			order = append(order, "first")
			if err := loop.enqueueTask(func(context.Context) error {
				order = append(order, "new")
				return nil
			}); err != nil {
				t.Fatalf("enqueue reentrant task: %v", err)
			}
			panic("task panic")
		})
		_ = loop.enqueueTask(func(context.Context) error {
			order = append(order, "existing")
			return nil
		})
		func() {
			defer func() {
				if recovered := recover(); recovered != "task panic" {
					t.Fatalf("panic = %v, want task panic", recovered)
				}
			}()
			_, _ = loop.runNextTask(context.Background())
		}()
		for loop.tasks != nil && len(loop.tasks) > 0 {
			if _, err := loop.runNextTask(context.Background()); err != nil {
				t.Fatalf("resume task queue: %v", err)
			}
		}
		want := []string{"first", "existing", "new"}
		if len(order) != len(want) {
			t.Fatalf("task order = %v, want %v", order, want)
		}
		for i := range want {
			if order[i] != want[i] {
				t.Fatalf("task order = %v, want %v", order, want)
			}
		}
	})

	t.Run("microtask", func(t *testing.T) {
		loop := &browserEventLoop{}
		var order []string
		_ = loop.enqueueMicrotask(func(context.Context) error {
			order = append(order, "first")
			if err := loop.enqueueMicrotask(func(context.Context) error {
				order = append(order, "new")
				return nil
			}); err != nil {
				t.Fatalf("enqueue reentrant microtask: %v", err)
			}
			panic("microtask panic")
		})
		_ = loop.enqueueMicrotask(func(context.Context) error {
			order = append(order, "existing")
			return nil
		})
		func() {
			defer func() {
				if recovered := recover(); recovered != "microtask panic" {
					t.Fatalf("panic = %v, want microtask panic", recovered)
				}
			}()
			_ = loop.performMicrotaskCheckpoint(context.Background())
		}()
		if err := loop.performMicrotaskCheckpoint(context.Background()); err != nil {
			t.Fatalf("resume microtask queue: %v", err)
		}
		want := []string{"first", "existing", "new"}
		if len(order) != len(want) {
			t.Fatalf("microtask order = %v, want %v", order, want)
		}
		for i := range want {
			if order[i] != want[i] {
				t.Fatalf("microtask order = %v, want %v", order, want)
			}
		}
	})
}
// Stage 3378: a callback that closes the EventLoop stops the checkpoint before
// any later Runtime Jobs or microtasks can execute.
func TestBrowserEventLoopCloseDuringCheckpointStopsRemainingWork(t *testing.T) {
	t.Run("close from Runtime Jobs", func(t *testing.T) {
		loop := &browserEventLoop{}
		var runtimeCalls, microtaskCalls int
		loop.runRuntimeJobs = func() { runtimeCalls++; loop.close() }
		_ = loop.enqueueMicrotask(func(context.Context) error { microtaskCalls++; return nil })
		err := loop.performMicrotaskCheckpoint(context.Background())
		if err == nil || !strings.Contains(err.Error(), "event loop is closed") { t.Fatalf("checkpoint error = %v, want closed EventLoop error", err) }
		if runtimeCalls != 1 || microtaskCalls != 0 { t.Fatalf("callbacks = Runtime:%d microtask:%d, want 1 and 0", runtimeCalls, microtaskCalls) }
		if len(loop.microtasks) != 0 { t.Fatalf("microtasks retained after close = %d, want 0", len(loop.microtasks)) }
	})
	t.Run("close from microtask", func(t *testing.T) {
		loop := &browserEventLoop{}
		var runtimeCalls, microtaskCalls int
		loop.runRuntimeJobs = func() { runtimeCalls++ }
		_ = loop.enqueueMicrotask(func(context.Context) error { microtaskCalls++; loop.close(); return nil })
		_ = loop.enqueueMicrotask(func(context.Context) error { microtaskCalls++; return nil })
		err := loop.performMicrotaskCheckpoint(context.Background())
		if err == nil || !strings.Contains(err.Error(), "event loop is closed") { t.Fatalf("checkpoint error = %v, want closed EventLoop error", err) }
		if runtimeCalls != 1 || microtaskCalls != 1 { t.Fatalf("callbacks = Runtime:%d microtask:%d, want 1 and 1", runtimeCalls, microtaskCalls) }
		if len(loop.microtasks) != 0 { t.Fatalf("microtasks retained after close = %d, want 0", len(loop.microtasks)) }
	})
	t.Run("close from Runtime Jobs after microtask", func(t *testing.T) {
		loop := &browserEventLoop{}
		var runtimeCalls, microtaskCalls int
		loop.runRuntimeJobs = func() { runtimeCalls++; if runtimeCalls == 2 { loop.close() } }
		_ = loop.enqueueMicrotask(func(context.Context) error { microtaskCalls++; return nil })
		_ = loop.enqueueMicrotask(func(context.Context) error { microtaskCalls++; return nil })
		err := loop.performMicrotaskCheckpoint(context.Background())
		if err == nil || !strings.Contains(err.Error(), "event loop is closed") { t.Fatalf("checkpoint error = %v, want closed EventLoop error", err) }
		if runtimeCalls != 2 || microtaskCalls != 1 { t.Fatalf("callbacks = Runtime:%d microtask:%d, want 2 and 1", runtimeCalls, microtaskCalls) }
		if len(loop.microtasks) != 0 { t.Fatalf("microtasks retained after close = %d, want 0", len(loop.microtasks)) }
	})
}
// Stage 3379: closing the EventLoop from a task callback prevents the
// post-task microtask checkpoint from starting any Runtime Jobs or microtasks.
func TestBrowserEventLoopCloseDuringTaskStopsCheckpoint(t *testing.T) {
	loop := &browserEventLoop{}
	var taskCalls, runtimeCalls, microtaskCalls int
	loop.runRuntimeJobs = func() { runtimeCalls++ }
	if err := loop.enqueueTask(func(context.Context) error {
		taskCalls++
		loop.close()
		return nil
	}); err != nil {
		t.Fatalf("enqueue task: %v", err)
	}
	if err := loop.enqueueMicrotask(func(context.Context) error {
		microtaskCalls++
		return nil
	}); err != nil {
		t.Fatalf("enqueue microtask: %v", err)
	}
	run, err := loop.runNextTask(context.Background())
	if !run || err == nil || !strings.Contains(err.Error(), "event loop is closed") {
		t.Fatalf("runNextTask = (%v, %v), want (true, closed EventLoop error)", run, err)
	}
	if taskCalls != 1 || runtimeCalls != 0 || microtaskCalls != 0 {
		t.Fatalf("callback counts = task:%d Runtime:%d microtask:%d, want 1, 0, 0", taskCalls, runtimeCalls, microtaskCalls)
	}
	if len(loop.tasks) != 0 || len(loop.microtasks) != 0 {
		t.Fatalf("queues retained after task-triggered close: tasks=%d microtasks=%d", len(loop.tasks), len(loop.microtasks))
	}
}

// Stage 3380: closing from a task discards both pre-existing and reentrantly queued tasks.
func TestBrowserEventLoopCloseDuringTaskDiscardsReentrantTasks(t *testing.T) {
	loop := &browserEventLoop{}
	var order []string
	if err := loop.enqueueTask(func(context.Context) error {
		order = append(order, "closing-task")
		if err := loop.enqueueTask(func(context.Context) error { order = append(order, "reentrant-task"); return nil }); err != nil { return err }
		loop.close()
		return nil
	}); err != nil { t.Fatalf("enqueue closing task: %v", err) }
	if err := loop.enqueueTask(func(context.Context) error { order = append(order, "existing-task"); return nil }); err != nil { t.Fatalf("enqueue existing task: %v", err) }
	run, err := loop.runNextTask(context.Background())
	if !run || err == nil || !strings.Contains(err.Error(), "event loop is closed") { t.Fatalf("runNextTask = (%v, %v), want (true, closed EventLoop error)", run, err) }
	if strings.Join(order, ",") != "closing-task" { t.Fatalf("task order after close = %v, want only closing-task", order) }
	if loop.tasks != nil { t.Fatalf("task queue after close = %#v, want nil", loop.tasks) }
	if _, err := loop.runNextTask(context.Background()); err == nil { t.Fatal("runNextTask after close succeeded") }
	if strings.Join(order, ",") != "closing-task" { t.Fatalf("tasks ran after close: %v", order) }
}

// Stage 3381: closing an EventLoop wakes a goroutine blocked on Runtime work.
func TestBrowserEventLoopCloseWakesRuntimeJobsWaiter(t *testing.T) {
	loop := &browserEventLoop{}
	result := make(chan error, 1)
	go func() { result <- loop.waitForRuntimeJobs(context.Background()) }()

	// Wait until the goroutine has initialized the channel and is about to
	// block, so this exercises close waking an established waiter.
	deadline := time.Now().Add(time.Second)
	for {
		loop.wakeMu.Lock()
		ready := loop.wake != nil
		loop.wakeMu.Unlock()
		if ready {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("waitForRuntimeJobs did not initialize its wake channel")
		}
		time.Sleep(time.Millisecond)
	}

	loop.close()
	select {
	case err := <-result:
		if err == nil || !strings.Contains(err.Error(), "event loop is closed") {
			t.Fatalf("waitForRuntimeJobs error = %v, want closed EventLoop error", err)
		}
	case <-time.After(time.Second):
		t.Fatal("waitForRuntimeJobs did not wake after EventLoop close")
	}
}

// Stage 3383: canceling a Runtime-job waiter must not consume a later wake.
func TestBrowserEventLoopCanceledRuntimeJobsWaiterPreservesNotification(t *testing.T) {
	loop := &browserEventLoop{}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if err := loop.waitForRuntimeJobs(ctx); err != context.Canceled {
		t.Fatalf("waitForRuntimeJobs error = %v, want context.Canceled", err)
	}

	loop.notifyRuntimeJobs()
	if err := loop.waitForRuntimeJobs(context.Background()); err != nil {
		t.Fatalf("waitForRuntimeJobs after notification = %v, want nil", err)
	}
}

// Stage 3384: canceling an actively blocked Runtime waiter releases it promptly.
func TestBrowserEventLoopCancelBlockedRuntimeJobsWaiterPreservesNotification(t *testing.T) {
	loop := &browserEventLoop{}
	ctx, cancel := context.WithCancel(context.Background())
	result := make(chan error, 1)
	go func() {
		result <- loop.waitForRuntimeJobs(ctx)
	}()

	// Synchronize on channel initialization before canceling so the test
	// exercises the blocking select rather than the pre-canceled fast path.
	deadline := time.Now().Add(time.Second)
	for {
		loop.wakeMu.Lock()
		ready := loop.wake != nil
		loop.wakeMu.Unlock()
		if ready {
			break
		}
		if time.Now().After(deadline) {
			cancel()
			t.Fatal("waitForRuntimeJobs did not initialize its wake channel")
		}
		time.Sleep(time.Millisecond)
	}

	cancel()
	select {
	case err := <-result:
		if err != context.Canceled {
			t.Fatalf("waitForRuntimeJobs error = %v, want context.Canceled", err)
		}
	case <-time.After(time.Second):
		t.Fatal("blocked waitForRuntimeJobs did not return after context cancellation")
	}

	loop.notifyRuntimeJobs()
	if err := loop.waitForRuntimeJobs(context.Background()); err != nil {
		t.Fatalf("waitForRuntimeJobs after canceled waiter = %v, want nil", err)
	}
	loop.close()
}

// Stage 3385: cancellation racing with EventLoop shutdown always releases the waiter.
func TestBrowserEventLoopCancelRuntimeJobsWaiterRacesWithClose(t *testing.T) {
	for i := 0; i < 100; i++ {
		loop := &browserEventLoop{}
		ctx, cancel := context.WithCancel(context.Background())
		result := make(chan error, 1)
		go func() { result <- loop.waitForRuntimeJobs(ctx) }()

		deadline := time.Now().Add(time.Second)
		for {
			loop.wakeMu.Lock()
			ready := loop.wake != nil
			loop.wakeMu.Unlock()
			if ready { break }
			if time.Now().After(deadline) {
				cancel()
				loop.close()
				t.Fatalf("iteration %d: waiter did not initialize wake channel", i)
			}
			time.Sleep(time.Millisecond)
		}

		start := make(chan struct{})
		go func() { <-start; cancel() }()
		go func() { <-start; loop.close() }()
		close(start)

		select {
		case err := <-result:
			if err != context.Canceled && (err == nil || !strings.Contains(err.Error(), "event loop is closed")) {
				t.Fatalf("iteration %d: waitForRuntimeJobs error = %v, want cancellation or closed-loop error", i, err)
			}
		case <-time.After(time.Second):
			cancel()
			loop.close()
			t.Fatalf("iteration %d: waiter did not return after cancellation and close", i)
		}

		cancel()
		loop.close()
		loop.notifyRuntimeJobs()
	}
}

// Stage 3386: Runtime wake notifications coalesce while one signal is pending.
func TestBrowserEventLoopRuntimeNotificationsCoalesce(t *testing.T) {
	loop := &browserEventLoop{}

	loop.notifyRuntimeJobs()
	loop.notifyRuntimeJobs()
	loop.notifyRuntimeJobs()
	if err := loop.waitForRuntimeJobs(context.Background()); err != nil {
		t.Fatalf("waitForRuntimeJobs after notification burst = %v, want nil", err)
	}

	loop.wakeMu.Lock()
	pending := len(loop.wake)
	loop.wakeMu.Unlock()
	if pending != 0 {
		t.Fatalf("pending Runtime wake signals after consuming burst = %d, want 0", pending)
	}

	loop.notifyRuntimeJobs()
	if err := loop.waitForRuntimeJobs(context.Background()); err != nil {
		t.Fatalf("waitForRuntimeJobs after fresh notification = %v, want nil", err)
	}

	loop.wakeMu.Lock()
	pending = len(loop.wake)
	loop.wakeMu.Unlock()
	if pending != 0 {
		t.Fatalf("pending Runtime wake signals after fresh wait = %d, want 0", pending)
	}
	loop.close()
}

// Stage 3387: one Runtime notification wakes only one of several waiters.
func TestBrowserEventLoopSingleRuntimeNotificationWakesOneWaiter(t *testing.T) {
	const waiterCount = 3
	loop := &browserEventLoop{}
	results := make(chan error, waiterCount)
	ready := make(chan struct{}, waiterCount)

	for i := 0; i < waiterCount; i++ {
		go func() {
			ready <- struct{}{}
			results <- loop.waitForRuntimeJobs(context.Background())
		}()
	}
	for i := 0; i < waiterCount; i++ {
		select {
		case <-ready:
		case <-time.After(time.Second):
			loop.close()
			t.Fatal("Runtime waiter did not start")
		}
	}

	deadline := time.Now().Add(time.Second)
	for {
		loop.wakeMu.Lock()
		initialized := loop.wake != nil
		loop.wakeMu.Unlock()
		if initialized {
			break
		}
		if time.Now().After(deadline) {
			loop.close()
			t.Fatal("Runtime wake channel was not initialized")
		}
		time.Sleep(time.Millisecond)
	}

	loop.notifyRuntimeJobs()
	select {
	case err := <-results:
		if err != nil {
			loop.close()
			t.Fatalf("waiter awakened by one notification returned %v, want nil", err)
		}
	case <-time.After(time.Second):
		loop.close()
		t.Fatal("no waiter received the Runtime notification")
	}

	loop.close()
	for i := 1; i < waiterCount; i++ {
		select {
		case err := <-results:
			if err == nil || !strings.Contains(err.Error(), "event loop is closed") {
				t.Fatalf("remaining waiter error = %v, want closed EventLoop error", err)
			}
		case <-time.After(time.Second):
			t.Fatalf("remaining waiter %d did not wake after EventLoop close", i)
		}
	}
}

// Stage 3388: a canceled waiter must not consume a simultaneously pending Runtime wake.
func TestBrowserEventLoopCanceledWaiterPreservesSimultaneousRuntimeNotification(t *testing.T) {
	for i := 0; i < 128; i++ {
		loop := &browserEventLoop{}
		loop.notifyRuntimeJobs()

		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		if err := loop.waitForRuntimeJobs(ctx); err != context.Canceled {
			loop.close()
			t.Fatalf("iteration %d: canceled waitForRuntimeJobs error = %v, want context.Canceled", i, err)
		}

		if err := loop.waitForRuntimeJobs(context.Background()); err != nil {
			loop.close()
			t.Fatalf("iteration %d: active waiter did not receive preserved notification: %v", i, err)
		}
		loop.close()
	}
}

// Stage 3389: each separate Runtime notification releases one additional waiter.
func TestBrowserEventLoopSeparateRuntimeNotificationsWakeSeparateWaiters(t *testing.T) {
	const waiterCount = 3
	loop := &browserEventLoop{}
	results := make(chan error, waiterCount)
	ready := make(chan struct{}, waiterCount)

	for i := 0; i < waiterCount; i++ {
		go func() {
			ready <- struct{}{}
			results <- loop.waitForRuntimeJobs(context.Background())
		}()
	}
	for i := 0; i < waiterCount; i++ {
		select {
		case <-ready:
		case <-time.After(time.Second):
			loop.close()
			t.Fatal("Runtime waiter did not start")
		}
	}

	deadline := time.Now().Add(time.Second)
	for {
		loop.wakeMu.Lock()
		initialized := loop.wake != nil
		loop.wakeMu.Unlock()
		if initialized {
			break
		}
		if time.Now().After(deadline) {
			loop.close()
			t.Fatal("Runtime wake channel was not initialized")
		}
		time.Sleep(time.Millisecond)
	}

	for notification := 1; notification <= 2; notification++ {
		loop.notifyRuntimeJobs()
		select {
		case err := <-results:
			if err != nil {
				loop.close()
				t.Fatalf("waiter %d awakened by notification %d returned %v, want nil", notification, notification, err)
			}
		case <-time.After(time.Second):
			loop.close()
			t.Fatalf("notification %d did not wake a waiter", notification)
		}
	}

	loop.close()
	select {
	case err := <-results:
		if err == nil || !strings.Contains(err.Error(), "event loop is closed") {
			t.Fatalf("remaining waiter error = %v, want closed EventLoop error", err)
		}
	case <-time.After(time.Second):
		t.Fatal("remaining waiter did not wake after EventLoop close")
	}
}

// Stage 3390: canceling one Runtime waiter must not disrupt its peers.
func TestBrowserEventLoopCancelOneRuntimeWaiterPreservesPeerDelivery(t *testing.T) {
	const waiterCount = 3
	type waiterResult struct {
		id  int
		err error
	}

	loop := &browserEventLoop{}
	results := make(chan waiterResult, waiterCount)
	ready := make(chan int, waiterCount)
	contexts := make([]context.Context, waiterCount)
	cancels := make([]context.CancelFunc, waiterCount)

	for i := 0; i < waiterCount; i++ {
		contexts[i], cancels[i] = context.WithCancel(context.Background())
		id, ctx := i, contexts[i]
		go func() {
			ready <- id
			results <- waiterResult{id: id, err: loop.waitForRuntimeJobs(ctx)}
		}()
	}
	defer func() {
		for _, cancel := range cancels {
			cancel()
		}
		loop.close()
	}()

	for i := 0; i < waiterCount; i++ {
		select {
		case <-ready:
		case <-time.After(time.Second):
			t.Fatal("Runtime waiter did not start")
		}
	}

	cancels[0]()
	select {
	case result := <-results:
		if result.id != 0 || result.err != context.Canceled {
			t.Fatalf("canceled waiter result = {id:%d err:%v}, want {id:0 err:context.Canceled}", result.id, result.err)
		}
	case <-time.After(time.Second):
		t.Fatal("canceled Runtime waiter did not return")
	}

	loop.notifyRuntimeJobs()
	select {
	case result := <-results:
		if result.id == 0 || result.err != nil {
			t.Fatalf("peer waiter result = {id:%d err:%v}, want a non-canceled waiter with nil error", result.id, result.err)
		}
	case <-time.After(time.Second):
		t.Fatal("Runtime notification did not reach a remaining waiter")
	}

	loop.close()
	select {
	case result := <-results:
		if result.id == 0 || result.err == nil || !strings.Contains(result.err.Error(), "event loop is closed") {
			t.Fatalf("last waiter result = {id:%d err:%v}, want closed EventLoop error", result.id, result.err)
		}
	case <-time.After(time.Second):
		t.Fatal("last Runtime waiter did not exit after EventLoop close")
	}
}

// Stage 3391: a pending Runtime wake survives cancellation of a peer waiter.
func TestBrowserEventLoopCanceledWaiterPreservesPendingWakeForPeer(t *testing.T) {
	for iteration := 0; iteration < 128; iteration++ {
		loop := &browserEventLoop{}
		// Make both select cases ready before either waiter starts: the canceled
		// waiter must not consume the only notification needed by its active peer.
		loop.notifyRuntimeJobs()
		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		canceledResult := make(chan error, 1)
		peerResult := make(chan error, 1)
		ready := make(chan struct{}, 2)
		go func() {
			ready <- struct{}{}
			canceledResult <- loop.waitForRuntimeJobs(ctx)
		}()
		go func() {
			ready <- struct{}{}
			peerResult <- loop.waitForRuntimeJobs(context.Background())
		}()
		for waiter := 0; waiter < 2; waiter++ {
			select {
			case <-ready:
			case <-time.After(time.Second):
				loop.close()
				t.Fatalf("iteration %d: waiter %d did not start", iteration, waiter)
			}
		}

		select {
		case err := <-canceledResult:
			if err != context.Canceled {
				loop.close()
				t.Fatalf("iteration %d: canceled waiter error = %v, want context.Canceled", iteration, err)
			}
		case <-time.After(time.Second):
			loop.close()
			t.Fatalf("iteration %d: canceled waiter did not return", iteration)
		}

		select {
		case err := <-peerResult:
			if err != nil {
				loop.close()
				t.Fatalf("iteration %d: peer waiter error = %v, want nil", iteration, err)
			}
		case <-time.After(time.Second):
			loop.close()
			t.Fatalf("iteration %d: peer did not receive the pending Runtime wake", iteration)
		}
		loop.close()
	}
}

func TestBrowserEventLoopConcurrentRuntimeNotificationsAfterClose(t *testing.T) {
	for iteration := 0; iteration < 64; iteration++ {
		loop := &browserEventLoop{}
		loop.notifyRuntimeJobs()

		loop.wakeMu.Lock()
		wake := loop.wake
		loop.wakeMu.Unlock()
		if wake == nil {
			t.Fatalf("iteration %d: notify did not initialize wake channel", iteration)
		}

		start := make(chan struct{})
		var workers sync.WaitGroup
		for worker := 0; worker < 8; worker++ {
			workers.Add(1)
			go func() {
				defer workers.Done()
				<-start
				for notification := 0; notification < 64; notification++ {
					loop.notifyRuntimeJobs()
				}
			}()
		}
		close(start)
		loop.close()
		workers.Wait()

		select {
		case _, open := <-wake:
			if open {
				// The buffered notification may remain queued, but the next
				// receive must observe the closed channel.
				select {
				case _, stillOpen := <-wake:
					if stillOpen {
						t.Fatalf("iteration %d: wake channel remained open after close", iteration)
					}
				case <-time.After(time.Second):
					t.Fatalf("iteration %d: wake channel did not close", iteration)
				}
			}
		case <-time.After(time.Second):
			t.Fatalf("iteration %d: wake channel did not close", iteration)
		}

		if err := loop.waitForRuntimeJobs(context.Background()); err == nil || !strings.Contains(err.Error(), "event loop is closed") {
			t.Fatalf("iteration %d: wait after close error = %v, want closed-loop error", iteration, err)
		}
	}
}

func TestBrowserEventLoopCloseReleasesAllRuntimeWaiters(t *testing.T) {
	const waiterCount = 16
	for iteration := 0; iteration < 64; iteration++ {
		loop := &browserEventLoop{}
		start := make(chan struct{})
		ready := make(chan struct{}, waiterCount)
		results := make(chan error, waiterCount)

		for waiter := 0; waiter < waiterCount; waiter++ {
			go func() {
				<-start
				ready <- struct{}{}
				results <- loop.waitForRuntimeJobs(context.Background())
			}()
		}
		close(start)

		for waiter := 0; waiter < waiterCount; waiter++ {
			select {
			case <-ready:
			case <-time.After(time.Second):
				loop.close()
				t.Fatalf("iteration %d: waiter %d did not start", iteration, waiter)
			}
		}

		loop.close()
		for waiter := 0; waiter < waiterCount; waiter++ {
			select {
			case err := <-results:
				if err == nil || !strings.Contains(err.Error(), "event loop is closed") {
					t.Fatalf("iteration %d: waiter %d error = %v, want closed-loop error", iteration, waiter, err)
				}
			case <-time.After(time.Second):
				 t.Fatalf("iteration %d: waiter %d remained blocked after close", iteration, waiter)
			}
		}
		loop.close()
	}
}

func TestBrowserEventLoopWaiterCancellationRacesWithMultiWaiterClose(t *testing.T) {
	const waiterCount = 16
	for iteration := 0; iteration < 64; iteration++ {
		loop := &browserEventLoop{}
		start := make(chan struct{})
		ready := make(chan struct{}, waiterCount)
		results := make(chan error, waiterCount)
		cancels := make([]context.CancelFunc, waiterCount)

		for waiter := 0; waiter < waiterCount; waiter++ {
			ctx, cancel := context.WithCancel(context.Background())
			cancels[waiter] = cancel
			go func(ctx context.Context) {
				<-start
				ready <- struct{}{}
				results <- loop.waitForRuntimeJobs(ctx)
			}(ctx)
		}
		close(start)

		for waiter := 0; waiter < waiterCount; waiter++ {
			select {
			case <-ready:
			case <-time.After(time.Second):
				for _, cancel := range cancels { cancel() }
				loop.close()
				t.Fatalf("iteration %d: waiter %d did not start", iteration, waiter)
			}
		}

		cancelDone := make(chan struct{})
		closeDone := make(chan struct{})
		go func() {
			for waiter := 0; waiter < waiterCount; waiter += 2 {
				cancels[waiter]()
			}
			close(cancelDone)
		}()
		go func() {
			loop.close()
			close(closeDone)
		}()
		// Both cancellation and shutdown must complete before collecting
		// results; either outcome is valid for each waiter.
		for _, done := range []<-chan struct{}{cancelDone, closeDone} {
			select {
			case <-done:
			case <-time.After(time.Second):
				loop.close()
				t.Fatalf("iteration %d: cancellation/close operation stalled", iteration)
			}
		}

		for waiter := 0; waiter < waiterCount; waiter++ {
			select {
			case err := <-results:
				if err != context.Canceled && (err == nil || !strings.Contains(err.Error(), "event loop is closed")) {
					t.Fatalf("iteration %d: waiter %d error = %v, want cancellation or closed-loop error", iteration, waiter, err)
				}
			case <-time.After(time.Second):
				loop.close()
				t.Fatalf("iteration %d: waiter %d remained blocked", iteration, waiter)
			}
		}
		for _, cancel := range cancels { cancel() }
		loop.close()
	}
}

func TestBrowserEventLoopCloseDoesNotDeliverPendingRuntimeWake(t *testing.T) {
	const waiterCount = 16
	for iteration := 0; iteration < 64; iteration++ {
		loop := &browserEventLoop{}
		loop.notifyRuntimeJobs()

		loop.wakeMu.Lock()
		wake := loop.wake
		loop.wakeMu.Unlock()
		if wake == nil {
			t.Fatalf("iteration %d: notification did not initialize wake channel", iteration)
		}

		loop.close()
		for waiter := 0; waiter < waiterCount; waiter++ {
			if err := loop.waitForRuntimeJobs(context.Background()); err == nil || !strings.Contains(err.Error(), "event loop is closed") {
				t.Fatalf("iteration %d: waiter %d error = %v, want closed-loop error", iteration, waiter, err)
			}
		}

		// Closing a channel preserves buffered values. Drain the pending wake
		// and verify the next receive observes closure rather than another signal.
		select {
		case _, open := <-wake:
			if !open {
				t.Fatalf("iteration %d: pending Runtime notification was unexpectedly lost", iteration)
			}
		default:
			t.Fatalf("iteration %d: expected the buffered Runtime notification", iteration)
		}
		select {
		case _, open := <-wake:
			if open {
				t.Fatalf("iteration %d: wake channel delivered more than one notification", iteration)
			}
		default:
			t.Fatalf("iteration %d: wake channel did not report closure after draining notification", iteration)
		}
	}
}

func TestBrowserEventLoopPendingRuntimeWakeRacesWithMultiWaiterClose(t *testing.T) {
	const waiterCount = 16
	for iteration := 0; iteration < 64; iteration++ {
		loop := &browserEventLoop{}
		loop.notifyRuntimeJobs()

		start := make(chan struct{})
		ready := make(chan struct{}, waiterCount)
		results := make(chan error, waiterCount)
		for waiter := 0; waiter < waiterCount; waiter++ {
			go func() {
				<-start
				ready <- struct{}{}
				results <- loop.waitForRuntimeJobs(context.Background())
			}()
		}
		close(start)

		for waiter := 0; waiter < waiterCount; waiter++ {
			select {
			case <-ready:
			case <-time.After(time.Second):
				loop.close()
				t.Fatalf("iteration %d: waiter %d did not start", iteration, waiter)
			}
		}

		// The notification may be consumed before close, but close must wake
		// every other waiter and prevent any post-close successful return.
		loop.close()
		for waiter := 0; waiter < waiterCount; waiter++ {
			select {
			case err := <-results:
				if err != nil && !strings.Contains(err.Error(), "event loop is closed") {
					t.Fatalf("iteration %d: waiter %d error = %v, want success or closed-loop error", iteration, waiter, err)
				}
			case <-time.After(time.Second):
				t.Fatalf("iteration %d: waiter %d remained blocked after close", iteration, waiter)
			}
		}
	}
}

func TestBrowserEventLoopConcurrentCloseIsIdempotent(t *testing.T) {
	const closerCount = 16
	for iteration := 0; iteration < 64; iteration++ {
		loop := &browserEventLoop{}
		loop.notifyRuntimeJobs()

		start := make(chan struct{})
		completed := make(chan struct{}, closerCount)
		for closer := 0; closer < closerCount; closer++ {
			go func() {
				<-start
				loop.close()
				completed <- struct{}{}
			}()
		}
		close(start)

		for closer := 0; closer < closerCount; closer++ {
			select {
			case <-completed:
			case <-time.After(time.Second):
				t.Fatalf("iteration %d: concurrent closer %d did not finish", iteration, closer)
			}
		}

		loop.wakeMu.Lock()
		closed := loop.closed
		wake := loop.wake
		loop.wakeMu.Unlock()
		if !closed {
			t.Fatalf("iteration %d: EventLoop remained open after concurrent close", iteration)
		}
		if wake == nil {
			t.Fatalf("iteration %d: close did not initialize wake channel", iteration)
		}
		select {
		case _, open := <-wake:
			if open {
				select {
				case _, stillOpen := <-wake:
					if stillOpen {
						t.Fatalf("iteration %d: wake channel remained open", iteration)
					}
				case <-time.After(time.Second):
					t.Fatalf("iteration %d: wake channel did not close", iteration)
				}
			}
		case <-time.After(time.Second):
			t.Fatalf("iteration %d: wake channel did not become readable after close", iteration)
		}

		if err := loop.waitForRuntimeJobs(context.Background()); err == nil || !strings.Contains(err.Error(), "event loop is closed") {
			t.Fatalf("iteration %d: wait after concurrent close error = %v, want closed-loop error", iteration, err)
		}
		loop.close()
	}
}

func TestBrowserEventLoopConcurrentCloseInitializesWakeChannel(t *testing.T) {
	const closerCount = 16
	for iteration := 0; iteration < 64; iteration++ {
		loop := &browserEventLoop{}
		start := make(chan struct{})
		completed := make(chan struct{}, closerCount)
		for closer := 0; closer < closerCount; closer++ {
			go func() {
				<-start
				loop.close()
				completed <- struct{}{}
			}()
		}
		close(start)

		for closer := 0; closer < closerCount; closer++ {
			select {
			case <-completed:
			case <-time.After(time.Second):
				t.Fatalf("iteration %d: closer %d did not finish", iteration, closer)
			}
		}

		loop.wakeMu.Lock()
		closed := loop.closed
		wake := loop.wake
		loop.wakeMu.Unlock()
		if !closed {
			t.Fatalf("iteration %d: EventLoop remained open", iteration)
		}
		if wake == nil {
			t.Fatalf("iteration %d: close did not initialize the wake channel", iteration)
		}

		// A late notifier must not recreate or reopen the channel after close.
		loop.notifyRuntimeJobs()
		loop.wakeMu.Lock()
		wakeAfterNotify := loop.wake
		loop.wakeMu.Unlock()
		if wakeAfterNotify != wake {
			t.Fatalf("iteration %d: late notification replaced the closed wake channel", iteration)
		}
		select {
		case _, open := <-wake:
			if open {
				t.Fatalf("iteration %d: late notification delivered on the closed wake channel", iteration)
			}
		default:
			t.Fatalf("iteration %d: wake channel was not closed", iteration)
		}

		if err := loop.waitForRuntimeJobs(context.Background()); err == nil || !strings.Contains(err.Error(), "event loop is closed") {
			t.Fatalf("iteration %d: wait error = %v, want closed-loop error", iteration, err)
		}
	}
}

func TestBrowserEventLoopConcurrentNotifyAndCloseFromZeroValue(t *testing.T) {
	const workerCount = 16
	for iteration := 0; iteration < 64; iteration++ {
		loop := &browserEventLoop{}
		start := make(chan struct{})
		completed := make(chan struct{}, workerCount*2)

		for worker := 0; worker < workerCount; worker++ {
			go func() {
				<-start
				for notification := 0; notification < 32; notification++ {
					loop.notifyRuntimeJobs()
				}
				completed <- struct{}{}
			}()
		}
		for worker := 0; worker < workerCount; worker++ {
			go func() {
				<-start
				loop.close()
				completed <- struct{}{}
			}()
		}
		close(start)

		for worker := 0; worker < workerCount*2; worker++ {
			select {
			case <-completed:
			case <-time.After(time.Second):
				t.Fatalf("iteration %d: notifier/closer %d did not finish", iteration, worker)
			}
		}

		loop.wakeMu.Lock()
		closed := loop.closed
		wake := loop.wake
		loop.wakeMu.Unlock()
		if !closed {
			t.Fatalf("iteration %d: EventLoop remained open", iteration)
		}
		if wake == nil {
			t.Fatalf("iteration %d: concurrent notify/close left wake channel uninitialized", iteration)
		}
		select {
		case _, open := <-wake:
			if open {
				select {
				case _, stillOpen := <-wake:
					if stillOpen {
						t.Fatalf("iteration %d: wake channel remained open", iteration)
					}
				case <-time.After(time.Second):
					t.Fatalf("iteration %d: wake channel did not close", iteration)
				}
			}
		case <-time.After(time.Second):
			t.Fatalf("iteration %d: wake channel did not become readable", iteration)
		}

		if err := loop.waitForRuntimeJobs(context.Background()); err == nil || !strings.Contains(err.Error(), "event loop is closed") {
			t.Fatalf("iteration %d: wait error = %v, want closed-loop error", iteration, err)
		}
	}
}

func TestBrowserEventLoopWaitersRaceWithNotifyAndCloseFromZeroValue(t *testing.T) {
	const waiterCount = 8
	const notifierCount = 8

	for iteration := 0; iteration < 64; iteration++ {
		loop := &browserEventLoop{}
		start := make(chan struct{})
		waiterStarted := make(chan struct{}, waiterCount)
		waiterResults := make(chan error, waiterCount)
		workersDone := make(chan struct{}, notifierCount+1)

		for waiter := 0; waiter < waiterCount; waiter++ {
			go func() {
				waiterStarted <- struct{}{}
				<-start
				waiterResults <- loop.waitForRuntimeJobs(context.Background())
			}()
		}
		for notifier := 0; notifier < notifierCount; notifier++ {
			go func() {
				<-start
				for notification := 0; notification < 16; notification++ {
					loop.notifyRuntimeJobs()
				}
				workersDone <- struct{}{}
			}()
		}
		go func() {
			<-start
			loop.close()
			workersDone <- struct{}{}
		}()

		for waiter := 0; waiter < waiterCount; waiter++ {
			select {
			case <-waiterStarted:
			case <-time.After(time.Second):
				t.Fatalf("iteration %d: waiter %d did not reach the start barrier", iteration, waiter)
			}
		}
		close(start)

		for worker := 0; worker < notifierCount+1; worker++ {
			select {
			case <-workersDone:
			case <-time.After(time.Second):
				t.Fatalf("iteration %d: notifier/closer %d did not finish", iteration, worker)
			}
		}
		for waiter := 0; waiter < waiterCount; waiter++ {
			select {
			case err := <-waiterResults:
				if err != nil && !strings.Contains(err.Error(), "event loop is closed") {
					t.Fatalf("iteration %d: waiter %d returned unexpected error %v", iteration, waiter, err)
				}
			case <-time.After(time.Second):
				t.Fatalf("iteration %d: waiter %d remained blocked after close", iteration, waiter)
			}
		}

		loop.wakeMu.Lock()
		closed, wake := loop.closed, loop.wake
		loop.wakeMu.Unlock()
		if !closed || wake == nil {
			t.Fatalf("iteration %d: final state closed=%v wakeInitialized=%v, want closed and initialized", iteration, closed, wake != nil)
		}
		// Closing a buffered channel preserves its queued value. Drain any
		// pending wake before asserting that the channel itself is closed.
		deadline := time.After(time.Second)
		channelClosed := false
		for !channelClosed {
			select {
			case _, open := <-wake:
				channelClosed = !open
			case <-deadline:
				t.Fatalf("iteration %d: wake channel did not close after draining pending signals", iteration)
			}
		}
	}
}

// TestBrowserEventLoopCoalescesBurstRuntimeNotifications verifies that the
// capacity-one wake channel represents pending work, not a count of callbacks.
func TestBrowserEventLoopCoalescesBurstRuntimeNotifications(t *testing.T) {
	const iterations = 64
	const burstSize = 32

	for iteration := 0; iteration < iterations; iteration++ {
		loop := &browserEventLoop{}
		for notification := 0; notification < burstSize; notification++ {
			loop.notifyRuntimeJobs()
		}

		if err := loop.waitForRuntimeJobs(context.Background()); err != nil {
			loop.close()
			t.Fatalf("iteration %d: first wait error = %v, want nil", iteration, err)
		}

		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
		err := loop.waitForRuntimeJobs(ctx)
		cancel()
		if err != context.DeadlineExceeded {
			loop.close()
			t.Fatalf("iteration %d: second wait error = %v, want context deadline", iteration, err)
		}

		loop.notifyRuntimeJobs()
		if err := loop.waitForRuntimeJobs(context.Background()); err != nil {
			loop.close()
			t.Fatalf("iteration %d: wait after a fresh notification = %v, want nil", iteration, err)
		}
		loop.close()
	}
}


// Timer scheduler tests use an injected clock so deadline ordering and
// cancellation never depend on wall-clock sleeps.
func TestBrowserTimerSchedulerOrdersDeadlinesAndClampsNegativeDelay(t *testing.T) {
	now := time.Date(2026, 12, 26, 0, 0, 0, 0, time.UTC)
	scheduler := newBrowserTimerScheduler(func() time.Time { return now })
	callback := func(context.Context) error { return nil }

	first, err := scheduler.schedule(5*time.Millisecond, 0, callback)
	if err != nil { t.Fatalf("schedule first timer: %v", err) }
	second, err := scheduler.schedule(5*time.Millisecond, 0, callback)
	if err != nil { t.Fatalf("schedule second timer: %v", err) }
	immediate, err := scheduler.schedule(-time.Second, 0, callback)
	if err != nil { t.Fatalf("schedule immediate timer: %v", err) }

	if got, ok := scheduler.nextDeadline(); !ok || !got.Equal(now) {
		t.Fatalf("next deadline = (%v, %v), want (%v, true)", got, ok, now)
	}
	timer, ok := scheduler.takeDue(now)
	if !ok || timer.id != immediate {
		t.Fatalf("first due timer = (%+v, %v), want immediate timer %d", timer, ok, immediate)
	}
	if _, ok := scheduler.takeDue(now); ok {
		t.Fatal("future timers fired before their deadlines")
	}

	now = now.Add(5 * time.Millisecond)
	for _, wantID := range []uint64{first, second} {
		timer, ok = scheduler.takeDue(now)
		if !ok || timer.id != wantID {
			t.Fatalf("due timer = (%+v, %v), want timer %d", timer, ok, wantID)
		}
	}
	if _, ok := scheduler.nextDeadline(); ok {
		t.Fatal("one-shot timers remained scheduled after firing")
	}
}

func TestBrowserTimerSchedulerClearAndIntervalReschedule(t *testing.T) {
	now := time.Date(2026, 12, 26, 0, 0, 0, 0, time.UTC)
	scheduler := newBrowserTimerScheduler(func() time.Time { return now })
	callback := func(context.Context) error { return nil }

	canceled, err := scheduler.schedule(time.Second, 0, callback)
	if err != nil { t.Fatalf("schedule canceled timer: %v", err) }
	if !scheduler.clear(canceled) || scheduler.clear(canceled) {
		t.Fatal("clear did not remove exactly one pending timer")
	}

	interval, err := scheduler.schedule(10*time.Millisecond, 10*time.Millisecond, callback)
	if err != nil { t.Fatalf("schedule interval: %v", err) }
	now = now.Add(time.Hour)
	timer, ok := scheduler.takeDue(now)
	if !ok || timer.id != interval || timer.interval != 10*time.Millisecond {
		t.Fatalf("due interval = (%+v, %v), want interval timer %d", timer, ok, interval)
	}
	wantNext := now.Add(10 * time.Millisecond)
	if got, ok := scheduler.nextDeadline(); !ok || !got.Equal(wantNext) {
		t.Fatalf("interval next deadline = (%v, %v), want (%v, true)", got, ok, wantNext)
	}
	if !scheduler.clear(interval) {
		t.Fatal("clear did not cancel rescheduled interval")
	}
	if _, ok := scheduler.nextDeadline(); ok {
		t.Fatal("cleared interval remained scheduled")
	}
}

func TestBrowserTimerSchedulerRejectsNilCallback(t *testing.T) {
	scheduler := newBrowserTimerScheduler(nil)
	if _, err := scheduler.schedule(time.Second, 0, nil); err == nil {
		t.Fatal("schedule accepted a nil callback")
	}
	if _, err := (*browserTimerScheduler)(nil).schedule(time.Second, 0, func(context.Context) error { return nil }); err == nil {
		t.Fatal("nil scheduler accepted a timer")
	}
}


func TestBrowserEventLoopTimerBindingsExecuteOnOwnerTaskTurn(t *testing.T) {
	now := time.Date(2026, 12, 26, 0, 0, 0, 0, time.UTC)
	runtime := js.New()
	loop := &browserEventLoop{timers: newBrowserTimerScheduler(func() time.Time { return now })}
	if err := installBrowserEventLoopBindings(runtime, loop); err != nil {
		t.Fatalf("install event-loop bindings: %v", err)
	}
	if _, err := runtime.RunString(`globalThis.timerHits = 0; globalThis.timerID = setTimeout(() => timerHits++, 10);`); err != nil {
		t.Fatalf("schedule JavaScript timer: %v", err)
	}
	deadline, ok := loop.timers.nextDeadline()
	if !ok {
		t.Fatal("setTimeout did not register a deadline")
	}
	wantDeadline := now.Add(10 * time.Millisecond)
	if !deadline.Equal(wantDeadline) {
		t.Fatalf("timer deadline = %v, want %v", deadline, wantDeadline)
	}
	// Other task sources may already have queued work; drain the owner task
	// queue after advancing the clock rather than assuming it was globally idle.
	now = wantDeadline
	if err := loop.runUntilIdle(context.Background()); err != nil {
		t.Fatalf("run due timer tasks: %v", err)
	}
	value, err := runtime.RunString(`timerHits`)
	if err != nil { t.Fatalf("read timer callback count: %v", err) }
	if got := value.ToInteger(); got != 1 {
		t.Fatalf("timer callback count = %d, want 1", got)
	}
}

func TestBrowserEventLoopTimerBindingsClearTimeoutAndInterval(t *testing.T) {
	now := time.Date(2026, 12, 26, 0, 0, 0, 0, time.UTC)
	runtime := js.New()
	loop := &browserEventLoop{timers: newBrowserTimerScheduler(func() time.Time { return now })}
	if err := installBrowserEventLoopBindings(runtime, loop); err != nil {
		t.Fatalf("install event-loop bindings: %v", err)
	}
	if _, err := runtime.RunString(`
		globalThis.timerHits = 0;
		const timeoutID = setTimeout(() => timerHits++, 1);
		clearTimeout(timeoutID);
		const intervalID = setInterval(() => timerHits++, 1);
		clearInterval(intervalID);
	`); err != nil {
		t.Fatalf("schedule and clear JavaScript timers: %v", err)
	}
	now = now.Add(time.Second)
	if ran, err := loop.runNextTask(context.Background()); err != nil || ran {
		t.Fatalf("run after cleared timers = (%v, %v), want (false, nil)", ran, err)
	}
	value, err := runtime.RunString(`timerHits`)
	if err != nil { t.Fatalf("read timer callback count: %v", err) }
	if got := value.ToInteger(); got != 0 {
		t.Fatalf("cleared timer callback count = %d, want 0", got)
	}
}


func TestPageRuntimeOwnerWakesForJavaScriptTimerDeadline(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	loop := &browserEventLoop{}
	owner, err := newPageRuntimeOwnerForGeneration(ctx, 1, func(runtime *js.Runtime) error {
		return installBrowserEventLoopBindings(runtime, loop)
	})
	if err != nil { t.Fatalf("create Runtime owner: %v", err) }
	defer owner.close()
	owner.setTimerHooks(
		func() (time.Time, bool) { return loop.timers.nextDeadline() },
		func(runtime *js.Runtime) {
			if _, runErr := loop.runNextTask(ctx); runErr != nil {
				t.Errorf("run timer task on owner: %v", runErr)
			}
		},
	)
	fired := make(chan struct{})
	_, err = owner.doForGeneration(ctx, 1, func(runtime *js.Runtime) (any, error) {
		if err := runtime.Set("timerSignal", func() { close(fired) }); err != nil { return nil, err }
		_, err := runtime.RunString(`setTimeout(() => timerSignal(), 20)`)
		return nil, err
	})
	if err != nil { t.Fatalf("schedule JavaScript timer: %v", err) }
	select {
	case <-fired:
	case <-time.After(2 * time.Second):
		t.Fatal("Runtime owner did not wake for the timer deadline")
	}
}

// Stage 3588: queueMicrotask callback exceptions are reported as ordinary
// script errors, do not become Promise rejections, and do not abort later jobs.
func TestQueueMicrotaskExceptionDoesNotStopFollowingJobs(t *testing.T) {
	runtime := js.New()
	loop := &browserEventLoop{}
	if err := installBrowserEventLoopBindings(runtime, loop); err != nil {
		t.Fatalf("install event-loop bindings: %v", err)
	}
	if _, err := runtime.RunString(`
		queueMicrotask(() => { throw new Error("microtask boom") });
		queueMicrotask(() => { globalThis.followingMicrotaskRan = true });
	`); err != nil {
		t.Fatalf("schedule microtasks: %v", err)
	}
	if err := loop.performMicrotaskCheckpoint(context.Background()); err != nil {
		t.Fatalf("perform microtask checkpoint: %v", err)
	}
	if got := runtime.Get("followingMicrotaskRan").ToBoolean(); !got {
		t.Fatal("a throwing queueMicrotask callback prevented the next microtask from running")
	}
	if len(loop.reportedErrors) != 1 {
		t.Fatalf("reported microtask errors = %d, want 1", len(loop.reportedErrors))
	}
	if !strings.Contains(loop.reportedErrors[0].Error(), "microtask boom") {
		t.Fatalf("reported microtask error = %q, want original exception", loop.reportedErrors[0])
	}
	if len(loop.pendingPromiseRejections) != 0 || len(loop.unhandledPromiseRejections) != 0 {
		t.Fatal("queueMicrotask exception was incorrectly classified as a Promise rejection")
	}
}


// Stage 3596: queueMicrotask callbacks share FIFO order with Promise reactions.
func TestQueueMicrotaskPreservesFIFOWithPromiseReactions(t *testing.T) {
	runtime := js.New()
	loop := &browserEventLoop{}
	if err := installBrowserEventLoopBindings(runtime, loop); err != nil {
		t.Fatalf("install event-loop bindings: %v", err)
	}
	if _, err := runtime.RunString(`
		globalThis.jobOrder = [];
		queueMicrotask(() => jobOrder.push("microtask-1"));
		Promise.resolve().then(() => jobOrder.push("promise"));
		queueMicrotask(() => jobOrder.push("microtask-2"));
	`); err != nil {
		t.Fatalf("schedule jobs: %v", err)
	}
	if _, err := runtime.RunString(`globalThis.jobOrderResult = jobOrder.join(",")`); err != nil {
		t.Fatalf("serialize job order: %v", err)
	}
	if got := runtime.Get("jobOrderResult").String(); got != "microtask-1,promise,microtask-2" {
		t.Fatalf("runtime job order = %q, want microtask-1,promise,microtask-2", got)
	}
}


// Stage 3597: closing the EventLoop from a Window error listener retires
// the Runtime completion hook and prevents later queued queueMicrotask jobs.
func TestQueueMicrotaskErrorListenerCloseStopsRemainingJobs(t *testing.T) {
	document, err := parseDocument(strings.NewReader("<html><body></body></html>"))
	if err != nil {
		t.Fatalf("parse document: %v", err)
	}
	runtime := js.New()
	loop := &browserEventLoop{}
	bridge := newJSDOMBridge(runtime, document, NewStorage(), NewStorage())
	bridge.eventLoop = loop
	loop.dispatchScriptError = bridge.dispatchScriptError
	if err := bridge.install(); err != nil {
		t.Fatalf("install DOM bridge: %v", err)
	}
	if err := installBrowserEventLoopBindings(runtime, loop); err != nil {
		t.Fatalf("install event-loop bindings: %v", err)
	}
	if err := runtime.Set("closeEventLoop", func() { loop.close() }); err != nil {
		t.Fatalf("install EventLoop close callback: %v", err)
	}

	if _, err := runtime.RunString(`
		globalThis.followingMicrotaskRanAfterClose = false;
		window.addEventListener("error", event => {
			event.preventDefault();
			closeEventLoop();
		});
		queueMicrotask(() => { throw new Error("close during error dispatch") });
		queueMicrotask(() => { followingMicrotaskRanAfterClose = true });
	`); err != nil {
		t.Fatalf("run script and drain Runtime jobs: %v", err)
	}
	if !loop.closed {
		t.Fatal("Window error listener did not close the EventLoop")
	}
	if runtime.Get("followingMicrotaskRanAfterClose").ToBoolean() {
		t.Fatal("a queued queueMicrotask callback ran after EventLoop close")
	}
	if loop.runtime != nil || loop.runRuntimeJobs != nil || loop.dispatchScriptError != nil {
		t.Fatal("closed EventLoop retained Runtime or script-error callbacks")
	}
}

// Stage 3594: Window error listeners may enqueue microtasks without
// disturbing the FIFO order of jobs already queued at the checkpoint.
func TestQueueMicrotaskErrorListenerEnqueuesMicrotaskAfterExistingJobs(t *testing.T) {
	document, err := parseDocument(strings.NewReader("<html><body></body></html>"))
	if err != nil { t.Fatalf("parse document: %v", err) }
	runtime := js.New()
	loop := &browserEventLoop{}
	bridge := newJSDOMBridge(runtime, document, NewStorage(), NewStorage())
	bridge.eventLoop = loop
	loop.dispatchScriptError = bridge.dispatchScriptError
	if err := bridge.install(); err != nil { t.Fatalf("install DOM bridge: %v", err) }
	if err := installBrowserEventLoopBindings(runtime, loop); err != nil { t.Fatalf("install event-loop bindings: %v", err) }

	if _, err := runtime.RunString(`
		globalThis.microtaskOrder = [];
		window.addEventListener("error", () => {
			microtaskOrder.push("error");
			queueMicrotask(() => microtaskOrder.push("queued-by-error-listener"));
		});
		queueMicrotask(() => { throw new Error("checkpoint ordering failure") });
		queueMicrotask(() => microtaskOrder.push("already-queued"));
	`); err != nil { t.Fatalf("schedule microtasks: %v", err) }
	if err := loop.performMicrotaskCheckpoint(context.Background()); err != nil {
		t.Fatalf("perform microtask checkpoint: %v", err)
	}
	if _, err := runtime.RunString(`globalThis.microtaskOrderResult = microtaskOrder.join(",")`); err != nil {
		t.Fatalf("serialize microtask order: %v", err)
	}
	if got := runtime.Get("microtaskOrderResult").String(); got != "error,already-queued,queued-by-error-listener" {
		t.Fatalf("microtask order = %q, want error,already-queued,queued-by-error-listener", got)
	}
}


// Stage 3595: errors from microtasks queued by Window error listeners are
// reported in a later checkpoint turn without losing already queued work.
func TestQueueMicrotaskErrorListenerQueuedThrowIsReportedAndCheckpointContinues(t *testing.T) {
	document, err := parseDocument(strings.NewReader("<html><body></body></html>"))
	if err != nil { t.Fatalf("parse document: %v", err) }
	runtime := js.New()
	loop := &browserEventLoop{}
	bridge := newJSDOMBridge(runtime, document, NewStorage(), NewStorage())
	bridge.eventLoop = loop
	loop.dispatchScriptError = bridge.dispatchScriptError
	if err := bridge.install(); err != nil { t.Fatalf("install DOM bridge: %v", err) }
	if err := installBrowserEventLoopBindings(runtime, loop); err != nil { t.Fatalf("install event-loop bindings: %v", err) }

	if _, err := runtime.RunString(`
		globalThis.errorDispatchOrder = [];
		globalThis.errorDispatchCount = 0;
		window.addEventListener("error", event => {
			errorDispatchCount++;
			errorDispatchOrder.push("error-" + errorDispatchCount);
			if (errorDispatchCount === 1) {
				queueMicrotask(() => { throw new Error("listener-enqueued microtask failure") });
			}
			event.preventDefault();
		});
		queueMicrotask(() => { throw new Error("initial microtask failure") });
		queueMicrotask(() => errorDispatchOrder.push("already-queued"));
	`); err != nil { t.Fatalf("schedule microtasks: %v", err) }
	if err := loop.performMicrotaskCheckpoint(context.Background()); err != nil {
		t.Fatalf("perform microtask checkpoint: %v", err)
	}
	if _, err := runtime.RunString(`globalThis.errorDispatchOrderResult = errorDispatchOrder.join(",")`); err != nil {
		t.Fatalf("serialize dispatch order: %v", err)
	}
	if got := runtime.Get("errorDispatchOrderResult").String(); got != "error-1,already-queued,error-2" {
		t.Fatalf("error/microtask order = %q, want error-1,already-queued,error-2", got)
	}
	if got := runtime.Get("errorDispatchCount").ToInteger(); got != 2 {
		t.Fatalf("Window error event count = %d, want 2", got)
	}
	if len(loop.pendingScriptErrors) != 0 {
		t.Fatalf("pending script errors = %d, want 0 after checkpoint", len(loop.pendingScriptErrors))
	}
	if len(loop.reportedErrors) != 0 {
		t.Fatalf("unhandled script errors = %d, want 0 because both events were canceled", len(loop.reportedErrors))
	}
}

// Stage 3589: ordinary queueMicrotask exceptions dispatch cancelable Window
// ErrorEvents and support both addEventListener and the onerror handler.
func TestQueueMicrotaskExceptionDispatchesWindowErrorEvent(t *testing.T) {
	document, err := parseDocument(strings.NewReader("<html><body></body></html>"))
	if err != nil { t.Fatalf("parse document: %v", err) }
	runtime := js.New()
	loop := &browserEventLoop{}
	bridge := newJSDOMBridge(runtime, document, NewStorage(), NewStorage())
	bridge.eventLoop = loop
	loop.dispatchScriptError = bridge.dispatchScriptError
	if err := bridge.install(); err != nil { t.Fatalf("install DOM bridge: %v", err) }
	if err := installBrowserEventLoopBindings(runtime, loop); err != nil { t.Fatalf("install event-loop bindings: %v", err) }

	if _, err := runtime.RunString(`
		globalThis.errorEventCount = 0;
		globalThis.microtaskFailure = new Error("global microtask failure");
		window.addEventListener("error", event => {
			errorEventCount++;
			globalThis.errorValueIsOriginal = event.error === microtaskFailure;
			globalThis.errorMessage = event.message;
			globalThis.errorType = event.type;
			globalThis.errorCancelable = event.cancelable;
			globalThis.errorTargetIsWindow = event.target === window;
			globalThis.errorFilename = event.filename;
			globalThis.errorLine = event.lineno;
			globalThis.errorColumn = event.colno;
			globalThis.errorValue = event.error;
			event.preventDefault();
		});
		window.addEventListener("error", () => { throw new Error("error listener failure") });
		queueMicrotask(() => { throw microtaskFailure });
		queueMicrotask(() => { globalThis.followingMicrotaskRan = true });
	`); err != nil { t.Fatalf("schedule microtasks: %v", err) }
	if err := loop.performMicrotaskCheckpoint(context.Background()); err != nil { t.Fatalf("checkpoint: %v", err) }
	for name, want := range map[string]bool{
		"followingMicrotaskRan": true,
		"errorCancelable": true,
		"errorTargetIsWindow": true,
		"errorValueIsOriginal": true,
	} {
		if got := runtime.Get(name).ToBoolean(); got != want { t.Errorf("%s = %v, want %v", name, got, want) }
	}
	if got := runtime.Get("errorEventCount").ToInteger(); got != 1 { t.Fatalf("error event count = %d, want 1", got) }
	if got := runtime.Get("errorType").String(); got != "error" { t.Fatalf("error event type = %q, want error", got) }
	if got := runtime.Get("errorMessage").String(); !strings.Contains(got, "global microtask failure") { t.Fatalf("error message = %q", got) }
	if got := runtime.Get("errorFilename").String(); got != "" { t.Fatalf("error filename = %q, want empty", got) }
	if got := runtime.Get("errorLine").ToInteger(); got <= 0 { t.Fatalf("error line = %d, want a positive source line for the queued callback", got) }
	if got := runtime.Get("errorColumn").ToInteger(); got <= 0 { t.Fatalf("error column = %d, want a positive source column for the queued callback", got) }
	if got := runtime.Get("errorValue").String(); !strings.Contains(got, "global microtask failure") { t.Fatalf("error value = %q", got) }
	if len(loop.pendingScriptErrors) != 0 { t.Fatalf("pending script errors = %d, want 0", len(loop.pendingScriptErrors)) }
	if len(loop.reportedErrors) != 1 || !strings.Contains(loop.reportedErrors[0].Error(), "error listener failure") {
		t.Fatalf("error-listener diagnostics = %v, want one isolated listener exception", loop.reportedErrors)
	}
}

// Stage 3606: compile-time ErrorEvent columns use UTF-16 code units, not UTF-8 bytes.
func TestSyntaxErrorEventReportsUTF16ColumnAfterTabsAndUnicode(t *testing.T) {
	tests := []struct {
		name   string
		source string
		column int64
	}{
		{name: "tab and BMP character", source: "\tvar label = '界'; @;", column: 19},
		{name: "tab and supplementary character", source: "\tvar label = '😀'; @;", column: 20},
		{name: "tab after BMP character", source: "\tvar label = '界';\t@;", column: 19},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			document, err := parseDocument(strings.NewReader("<html><body></body></html>"))
			if err != nil {
				t.Fatalf("parse document: %v", err)
			}
			runtime := js.New()
			bridge := newJSDOMBridge(runtime, document, NewStorage(), NewStorage())
			if err := bridge.install(); err != nil {
				t.Fatalf("install DOM bridge: %v", err)
			}
			if _, err := runtime.RunString(`
				window.addEventListener("error", event => {
					globalThis.syntaxErrorColumn = event.colno;
					globalThis.syntaxErrorFilename = event.filename;
					globalThis.syntaxErrorLine = event.lineno;
					globalThis.syntaxErrorValueIsSyntaxError = event.error instanceof SyntaxError;
					event.preventDefault();
				});
			`); err != nil {
				t.Fatalf("install error listener: %v", err)
			}
			if _, err := runtime.RunScript("unicode-error.js", test.source); err == nil {
				t.Fatal("invalid source unexpectedly compiled")
			} else {
				bridge.dispatchScriptError(err)
			}
			if got := runtime.Get("syntaxErrorColumn").ToInteger(); got != test.column {
				t.Errorf("ErrorEvent.colno = %d, want %d", got, test.column)
			}
			if got := runtime.Get("syntaxErrorFilename").String(); got != "unicode-error.js" {
				t.Errorf("ErrorEvent.filename = %q, want unicode-error.js", got)
			}
			if got := runtime.Get("syntaxErrorLine").ToInteger(); got != 1 {
				t.Errorf("ErrorEvent.lineno = %d, want 1", got)
			}
			if !runtime.Get("syntaxErrorValueIsSyntaxError").ToBoolean() {
				t.Error("ErrorEvent.error does not preserve the original SyntaxError")
			}
		})
	}
}

// Stage 3589: window.onerror returning true suppresses the ErrorEvent default
// report, while exceptions thrown by the handler remain diagnostics only.
func TestQueueMicrotaskErrorEventSupportsWindowOnerror(t *testing.T) {
	document, err := parseDocument(strings.NewReader("<html><body></body></html>"))
	if err != nil { t.Fatalf("parse document: %v", err) }
	runtime := js.New()
	loop := &browserEventLoop{}
	bridge := newJSDOMBridge(runtime, document, NewStorage(), NewStorage())
	bridge.eventLoop = loop
	loop.dispatchScriptError = bridge.dispatchScriptError
	if err := bridge.install(); err != nil { t.Fatalf("install DOM bridge: %v", err) }
	if err := installBrowserEventLoopBindings(runtime, loop); err != nil { t.Fatalf("install event-loop bindings: %v", err) }

	if _, err := runtime.RunString(`
		globalThis.onerrorArgs = null;
		globalThis.onerrorThrown = new Error("onerror failure");
		window.onerror = function(message, filename, lineno, colno, error) {
			onerrorArgs = [message, filename, lineno, colno, error];
			globalThis.onerrorValueIsOriginal = error === onerrorThrown;
			return true;
		};
		queueMicrotask(() => { throw onerrorThrown });
	`); err != nil { t.Fatalf("schedule microtask: %v", err) }
	if err := loop.performMicrotaskCheckpoint(context.Background()); err != nil { t.Fatalf("checkpoint: %v", err) }
	if got := runtime.Get("onerrorArgs").ToObject(runtime).Get("0").String(); !strings.Contains(got, "onerror failure") {
		t.Fatalf("window.onerror message = %q", got)
	}
	if got := runtime.Get("onerrorValueIsOriginal").ToBoolean(); !got {
		t.Fatal("window.onerror did not receive the original thrown JavaScript value")
	}
	if len(loop.reportedErrors) != 0 { t.Fatalf("reported diagnostics = %d, want 0", len(loop.reportedErrors)) }
}

// Stage 3590: timer callback exceptions use the same Window error-event path
// as queueMicrotask failures and do not skip the task's microtask checkpoint.
func TestTimerCallbackExceptionDispatchesWindowErrorAndContinuesCheckpoint(t *testing.T) {
	for _, timerKind := range []string{"setTimeout", "setInterval"} {
		t.Run(timerKind, func(t *testing.T) {
			now := time.Unix(100, 0)
			loop := &browserEventLoop{timers: newBrowserTimerScheduler(func() time.Time { return now })}
			document, err := parseDocument(strings.NewReader("<html><body></body></html>"))
			if err != nil { t.Fatalf("parse document: %v", err) }
			runtime := js.New()
			bridge := newJSDOMBridge(runtime, document, NewStorage(), NewStorage())
			bridge.eventLoop = loop
			loop.dispatchScriptError = bridge.dispatchScriptError
			if err := bridge.install(); err != nil { t.Fatalf("install DOM bridge: %v", err) }
			if err := installBrowserEventLoopBindings(runtime, loop); err != nil { t.Fatalf("install event-loop bindings: %v", err) }

			script := `
				globalThis.timerErrorCount = 0;
				globalThis.timerMicrotaskRan = false;
				window.addEventListener("error", event => {
					timerErrorCount++;
					globalThis.timerErrorMessage = event.message;
					event.preventDefault();
				});
				window.addEventListener("error", () => {
					queueMicrotask(() => { globalThis.timerMicrotaskRan = true });
				});
				` + timerKind + `(() => { throw new Error("timer callback exploded") }, 1);
			`
			if _, err := runtime.RunString(script); err != nil { t.Fatalf("schedule timer: %v", err) }
			now = now.Add(2 * time.Millisecond)
			ran, err := loop.runNextTask(context.Background())
			if err != nil { t.Fatalf("run timer task: %v", err) }
			if !ran { t.Fatal("expected due timer task to run") }
			if got := runtime.Get("timerErrorCount").ToInteger(); got != 1 { t.Fatalf("error event count = %d, want 1", got) }
			if got := runtime.Get("timerErrorMessage").String(); !strings.Contains(got, "timer callback exploded") { t.Fatalf("error message = %q", got) }
			if !runtime.Get("timerMicrotaskRan").ToBoolean() { t.Fatal("microtask queued by the error listener did not run in the timer checkpoint") }
			if len(loop.pendingScriptErrors) != 0 { t.Fatalf("pending script errors = %d, want 0", len(loop.pendingScriptErrors)) }
			if len(loop.reportedErrors) != 0 { t.Fatalf("reported errors = %v, want none after preventDefault", loop.reportedErrors) }
			if timerKind == "setInterval" && len(loop.timers.pending) != 1 {
				t.Fatalf("throwing interval was not rescheduled: pending timers = %d", len(loop.timers.pending))
			}
			loop.close()
		})
	}
}

// Stage 3590: an uncanceled timer ErrorEvent retains the default diagnostic.
func TestTimerCallbackExceptionWithoutCancellationIsReported(t *testing.T) {
	now := time.Unix(200, 0)
	loop := &browserEventLoop{timers: newBrowserTimerScheduler(func() time.Time { return now })}
	document, err := parseDocument(strings.NewReader("<html><body></body></html>"))
	if err != nil { t.Fatalf("parse document: %v", err) }
	runtime := js.New()
	bridge := newJSDOMBridge(runtime, document, NewStorage(), NewStorage())
	bridge.eventLoop = loop
	loop.dispatchScriptError = bridge.dispatchScriptError
	if err := bridge.install(); err != nil { t.Fatalf("install DOM bridge: %v", err) }
	if err := installBrowserEventLoopBindings(runtime, loop); err != nil { t.Fatalf("install event-loop bindings: %v", err) }
	if _, err := runtime.RunString(`setTimeout(() => { throw new Error("uncanceled timer failure") }, 1)`); err != nil {
		t.Fatalf("schedule timer: %v", err)
	}
	now = now.Add(2 * time.Millisecond)
	ran, err := loop.runNextTask(context.Background())
	if err != nil { t.Fatalf("run timer task: %v", err) }
	if !ran { t.Fatal("expected due timer task to run") }
	if len(loop.reportedErrors) != 1 || !strings.Contains(loop.reportedErrors[0].Error(), "uncanceled timer failure") {
		t.Fatalf("reported errors = %v, want the uncanceled timer exception", loop.reportedErrors)
	}
	loop.close()
}

// Stage 3590: an error handler can clear a different pending timer before it fires.
func TestTimerErrorHandlerCanClearAnotherTimer(t *testing.T) {
	now := time.Unix(300, 0)
	loop := &browserEventLoop{timers: newBrowserTimerScheduler(func() time.Time { return now })}
	document, err := parseDocument(strings.NewReader("<html><body></body></html>"))
	if err != nil { t.Fatalf("parse document: %v", err) }
	runtime := js.New()
	bridge := newJSDOMBridge(runtime, document, NewStorage(), NewStorage())
	bridge.eventLoop = loop
	loop.dispatchScriptError = bridge.dispatchScriptError
	if err := bridge.install(); err != nil { t.Fatalf("install DOM bridge: %v", err) }
	if err := installBrowserEventLoopBindings(runtime, loop); err != nil { t.Fatalf("install event-loop bindings: %v", err) }
	if _, err := runtime.RunString(`
		globalThis.laterTimerRan = false;
		const laterTimer = setTimeout(() => { laterTimerRan = true }, 20);
		window.addEventListener("error", () => clearTimeout(laterTimer));
		setTimeout(() => { throw new Error("clear another timer") }, 1);
	`); err != nil { t.Fatalf("schedule timers: %v", err) }
	now = now.Add(2 * time.Millisecond)
	if ran, err := loop.runNextTask(context.Background()); err != nil || !ran {
		t.Fatalf("run failing timer: ran=%v err=%v", ran, err)
	}
	now = now.Add(time.Second)
	if ran, err := loop.runNextTask(context.Background()); err != nil {
		t.Fatalf("run after clearTimeout: %v", err)
	} else if ran {
		t.Fatal("cleared timer unexpectedly ran")
	}
	if runtime.Get("laterTimerRan").ToBoolean() { t.Fatal("cleared timer callback executed") }
	loop.close()
}


func TestRedactScriptSourceURL(t *testing.T) {
	tests := []struct {
		name string
		input string
		want string
	}{
		{name: "credentials", input: "https://alice:super-secret@example.test/app.js", want: "https://alice:xxxxx@example.test/app.js"},
		{name: "without credentials", input: "https://example.test/app.js", want: "https://example.test/app.js"},
		{name: "malformed URL does not echo input", input: "https://alice:super-secret%zz@example.test/app.js", want: "invalid script URL"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := redactScriptSourceURL(tt.input)
			if got != tt.want {
				t.Fatalf("redactScriptSourceURL(%q) = %q, want %q", tt.input, got, tt.want)
			}
			if strings.Contains(got, "super-secret") {
				t.Fatalf("redacted script URL leaked password: %q", got)
			}
		})
	}
}

func TestPageRuntimeOwnerTimerCallbackIsInterruptedOnCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	started := make(chan struct{})
	owner, err := newPageRuntimeOwnerForGeneration(ctx, 1, nil)
	if err != nil {
		cancel()
		t.Fatalf("create Runtime owner: %v", err)
	}
	owner.setTimerHooks(
		func() (time.Time, bool) { return time.Now(), true },
		func(runtime *js.Runtime) {
			close(started)
			_, _ = runtime.RunString(`for (;;) {}`)
		},
	)

	select {
	case <-started:
	case <-time.After(time.Second):
		cancel()
		owner.close()
		t.Fatal("Runtime owner did not dispatch the due timer")
	}
	cancel()
	select {
	case <-owner.done:
	case <-time.After(2 * time.Second):
		owner.close()
		t.Fatal("Runtime owner did not interrupt a running timer callback after cancellation")
	}
}

func TestPageRuntimeOwnerTimerCallbackIsInterruptedOnExplicitClose(t *testing.T) {
	started := make(chan struct{})
	owner, err := newPageRuntimeOwnerForGeneration(context.Background(), 1, nil)
	if err != nil {
		t.Fatalf("create Runtime owner: %v", err)
	}
	owner.setTimerHooks(
		func() (time.Time, bool) { return time.Now(), true },
		func(runtime *js.Runtime) {
			close(started)
			_, _ = runtime.RunString(`for (;;) {}`)
		},
	)

	select {
	case <-started:
	case <-time.After(time.Second):
		owner.close()
		t.Fatal("Runtime owner did not dispatch the due timer")
	}

	closed := make(chan struct{})
	go func() {
		owner.close()
		close(closed)
	}()
	select {
	case <-closed:
	case <-time.After(2 * time.Second):
		t.Fatal("explicit owner close did not interrupt the running timer callback")
	}
}

func TestPageRuntimeOwnerWakeCallbackPanicRestoresExecutionState(t *testing.T) {
	started := make(chan struct{})
	var panicOnce sync.Once
	var owner *pageRuntimeOwner
	var err error
	owner, err = newPageRuntimeOwnerForGeneration(context.Background(), 1, nil, func(*js.Runtime) {
		panicOnce.Do(func() {
			if !owner.executing.Load() {
				t.Error("wake callback ran without marking the owner as executing")
			}
			close(started)
			panic("wake callback failure")
		})
	})
	if err != nil {
		t.Fatalf("create Runtime owner: %v", err)
	}
	defer owner.close()

	owner.notify()
	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("Runtime owner did not dispatch the wake callback")
	}

	value, err := owner.do(context.Background(), func(*js.Runtime) (any, error) {
		return "owner-alive", nil
	})
	if err != nil {
		t.Fatalf("Runtime owner request failed after wake callback panic: %v", err)
	}
	if value != "owner-alive" {
		t.Fatalf("Runtime owner request result = %v, want owner-alive", value)
	}
	if owner.executing.Load() {
		t.Fatal("Runtime owner remained marked as executing after wake callback panic")
	}
	select {
	case <-owner.done:
		t.Fatal("wake callback panic unexpectedly terminated the Runtime owner")
	default:
	}
}

func TestPageRuntimeOwnerTimerCallbackPanicRestoresExecutionState(t *testing.T) {
	started := make(chan struct{})
	wakeHandled := make(chan struct{}, 1)
	owner, err := newPageRuntimeOwnerForGeneration(context.Background(), 1, nil, func(*js.Runtime) {
		select {
		case wakeHandled <- struct{}{}:
		default:
		}
	})
	if err != nil {
		t.Fatalf("create Runtime owner: %v", err)
	}
	defer owner.close()

	owner.setTimerHooks(
		func() (time.Time, bool) { return time.Now().Add(100 * time.Millisecond), true },
		func(*js.Runtime) {
			owner.setTimerHooks(nil, nil)
			if !owner.executing.Load() {
				t.Error("timer callback ran without marking the owner as executing")
			}
			close(started)
			panic("timer callback failure")
		},
	)

	// Let the wake generated by setTimerHooks finish before the timer becomes
	// due. Otherwise the owner may legitimately run that queued wake callback
	// after the timer panic, making an external executing-state observation race
	// with a separate, valid owner task.
	select {
	case <-wakeHandled:
	case <-time.After(time.Second):
		t.Fatal("Runtime owner did not handle the timer-hook wake")
	}
	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("Runtime owner did not dispatch the timer callback")
	}

	value, err := owner.do(context.Background(), func(*js.Runtime) (any, error) {
		return "owner-alive", nil
	})
	if err != nil {
		t.Fatalf("Runtime owner request failed after timer callback panic: %v", err)
	}
	if value != "owner-alive" {
		t.Fatalf("Runtime owner request result = %v, want owner-alive", value)
	}
	// The timer callback clears its hooks, which queues a second wake. Wait
	// until that independent owner task has completed before observing the
	// idle marker; otherwise this assertion can race with valid wake handling.
	select {
	case <-wakeHandled:
	case <-time.After(time.Second):
		t.Fatal("Runtime owner did not handle the timer callback's hook-clear wake")
	}
	deadline := time.Now().Add(time.Second)
	for owner.executing.Load() && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	if owner.executing.Load() {
		t.Fatal("Runtime owner remained marked as executing after timer callback panic")
	}
	select {
	case <-owner.done:
		t.Fatal("timer callback panic unexpectedly terminated the Runtime owner")
	default:
	}
}

func TestPageRuntimeOwnerTimerDeadlinePanicIsIsolated(t *testing.T) {
	deadlineCalled := make(chan struct{})
	deadlineObservedExecuting := make(chan bool, 1)
	var panicOnce sync.Once
	owner, err := newPageRuntimeOwnerForGeneration(context.Background(), 1, nil)
	if err != nil {
		t.Fatalf("create Runtime owner: %v", err)
	}
	defer owner.close()

	owner.setTimerHooks(
		func() (time.Time, bool) {
			panicOnce.Do(func() {
				deadlineObservedExecuting <- owner.executing.Load()
				close(deadlineCalled)
				panic("timer deadline failure")
			})
			// Only the first lookup panics. Later loop iterations report no
			// deadline, so the test observes the restored execution state
			// rather than racing a second intentionally panicking callback.
			return time.Time{}, false
		},
		func(*js.Runtime) {},
	)

	select {
	case <-deadlineCalled:
	case <-time.After(time.Second):
		t.Fatal("Runtime owner did not evaluate the timer deadline")
	}
	if executing := <-deadlineObservedExecuting; !executing {
		t.Fatal("timer deadline callback ran without marking the owner as executing")
	}

	value, err := owner.do(context.Background(), func(*js.Runtime) (any, error) {
		return "owner-alive", nil
	})
	if err != nil {
		t.Fatalf("Runtime owner request failed after deadline panic: %v", err)
	}
	if value != "owner-alive" {
		t.Fatalf("Runtime owner request result = %v, want owner-alive", value)
	}
	if owner.executing.Load() {
		t.Fatal("Runtime owner remained marked as executing after deadline panic")
	}
	select {
	case <-owner.done:
		t.Fatal("timer deadline panic unexpectedly terminated the Runtime owner")
	default:
	}
}

func TestPageRuntimeOwnerReleasesTimerHooksOnClose(t *testing.T) {
	owner, err := newPageRuntimeOwnerForGeneration(context.Background(), 1, nil)
	if err != nil {
		t.Fatalf("create Runtime owner: %v", err)
	}
	deadline := func() (time.Time, bool) { return time.Now().Add(time.Hour), true }
	handler := func(*js.Runtime) {}
	owner.setTimerHooks(deadline, handler)

	gotDeadline, gotHandler, installedVersion := owner.timerHooks()
	if installedVersion == 0 {
		t.Fatal("installing timer hooks did not advance their version")
	}
	if gotDeadline == nil || gotHandler == nil {
		t.Fatal("timer hooks were not installed before shutdown")
	}

	owner.close()
	gotDeadline, gotHandler, closedVersion := owner.timerHooks()
	if closedVersion != installedVersion {
		t.Fatalf("timer hook version changed during shutdown: got %d, want %d", closedVersion, installedVersion)
	}
	if gotDeadline != nil || gotHandler != nil {
		t.Fatal("Runtime owner retained timer hooks after shutdown")
	}

	// A late Page update must not reattach callbacks to an already closed
	// owner and recreate references to the Page graph.
	owner.setTimerHooks(deadline, handler)
	gotDeadline, gotHandler, lateUpdateVersion := owner.timerHooks()
	if lateUpdateVersion != closedVersion {
		t.Fatalf("late timer hook update changed closed owner version: got %d, want %d", lateUpdateVersion, closedVersion)
	}
	if gotDeadline != nil || gotHandler != nil {
		t.Fatal("closed Runtime owner accepted timer hooks")
	}
}

func TestPageRuntimeOwnerCleanupCallbackIsInterruptedOnExplicitClose(t *testing.T) {
	started := make(chan struct{})
	owner, err := newPageRuntimeOwnerForGeneration(
		context.Background(),
		1,
		nil,
		nil,
		func(runtime *js.Runtime) {
			close(started)
			_, _ = runtime.RunString(`for (;;) {}`)
		},
	)
	if err != nil {
		t.Fatalf("create Runtime owner: %v", err)
	}

	closed := make(chan struct{})
	go func() {
		owner.close()
		close(closed)
	}()
	select {
	case <-started:
	case <-time.After(time.Second):
		owner.close()
		t.Fatal("Runtime owner did not start its cleanup callback")
	}
	select {
	case <-closed:
	case <-time.After(2 * time.Second):
		t.Fatal("explicit owner close did not interrupt a running cleanup callback")
	}
	select {
	case <-owner.done:
	default:
		t.Fatal("owner close returned before the Runtime owner exited")
	}
}
