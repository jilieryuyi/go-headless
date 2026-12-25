package headlessjs

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestRuntimeInterruptRunningScriptAndRecover(t *testing.T) {
	runtime := New()
	started := make(chan struct{})
	if err := runtime.Set("signalStarted", func() {
		close(started)
	}); err != nil {
		t.Fatalf("set startup signal: %v", err)
	}

	type runResult struct {
		err error
	}
	result := make(chan runResult, 1)
	go func() {
		_, err := runtime.RunString("signalStarted(); for (;;) {}")
		result <- runResult{err: err}
	}()

	select {
	case <-started:
	case <-time.After(2 * time.Second):
		t.Fatal("JavaScript did not reach the interruption point")
	}

	const reason = "test interruption"
	runtime.Interrupt(reason)

	select {
	case got := <-result:
		interrupted, ok := got.err.(*InterruptedError)
		if !ok {
			t.Fatalf("RunString error = %T (%v), want *InterruptedError", got.err, got.err)
		}
		if interrupted.Value() != reason {
			t.Fatalf("interruption value = %#v, want %q", interrupted.Value(), reason)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("RunString did not return after interruption")
	}

	value, err := runtime.RunString("6 * 7")
	if err != nil {
		t.Fatalf("Runtime was not reusable after interruption: %v", err)
	}
	if got := value.Export(); got != int64(42) && got != 42 {
		t.Fatalf("post-interruption result = %#v, want 42", got)
	}
}

func TestRuntimeInterruptWhileIdleInterruptsNextRun(t *testing.T) {
	runtime := New()
	const reason = "idle interruption"

	runtime.Interrupt(reason)
	_, err := runtime.RunString("1 + 1")
	interrupted, ok := err.(*InterruptedError)
	if !ok {
		t.Fatalf("RunString error = %T (%v), want *InterruptedError", err, err)
	}
	if interrupted.Value() != reason {
		t.Fatalf("interruption value = %#v, want %q", interrupted.Value(), reason)
	}

	value, err := runtime.RunString("20 + 22")
	if err != nil {
		t.Fatalf("Runtime was not reusable after idle interruption: %v", err)
	}
	if got := value.Export(); got != int64(42) && got != 42 {
		t.Fatalf("post-interruption result = %#v, want 42", got)
	}
}


func TestRuntimeInterruptEscapesJavaScriptTryCatch(t *testing.T) {
	runtime := New()
	if err := runtime.Set("interruptionWasCaught", false); err != nil {
		t.Fatalf("set catch sentinel: %v", err)
	}

	const reason = "uncatchable cancellation"
	timer := time.AfterFunc(20*time.Millisecond, func() {
		runtime.Interrupt(reason)
	})
	_, err := runtime.RunString(`try {
		for (;;) {}
	} catch (err) {
		interruptionWasCaught = true;
	}`)
	timer.Stop()

	interrupted, ok := err.(*InterruptedError)
	if !ok {
		t.Fatalf("RunString error = %T (%v), want *InterruptedError", err, err)
	}
	if interrupted.Value() != reason {
		t.Fatalf("interruption value = %#v, want cancellation reason", interrupted.Value())
	}
	if caught := runtime.Get("interruptionWasCaught"); caught.ToBoolean() {
		t.Fatal("JavaScript catch block observed an uncatchable interruption")
	}

	value, err := runtime.RunString("40 + 2")
	if err != nil {
		t.Fatalf("Runtime was not reusable after interrupted try/catch: %v", err)
	}
	if got := value.Export(); got != int64(42) && got != 42 {
		t.Fatalf("post-interruption result = %#v, want 42", got)
	}
}


func TestRuntimeConcurrentInterruptsReportLatestReason(t *testing.T) {
	runtime := New()
	started := make(chan struct{})
	release := make(chan struct{})
	if err := runtime.Set("blockBeforeLoop", func() {
		close(started)
		<-release
	}); err != nil {
		t.Fatalf("set blocking callback: %v", err)
	}

	result := make(chan error, 1)
	go func() {
		_, err := runtime.RunString("blockBeforeLoop(); for (;;) {}")
		result <- err
	}()

	select {
	case <-started:
	case <-time.After(2 * time.Second):
		close(release)
		t.Fatal("JavaScript did not enter the blocking host callback")
	}

	const callers = 8
	var wg sync.WaitGroup
	wg.Add(callers)
	for i := 0; i < callers; i++ {
		go func(i int) {
			defer wg.Done()
			runtime.Interrupt(i)
		}(i)
	}
	wg.Wait()

	const finalReason = "final interruption"
	runtime.Interrupt(finalReason)
	close(release)

	select {
	case err := <-result:
		interrupted, ok := err.(*InterruptedError)
		if !ok {
			t.Fatalf("RunString error = %T (%v), want *InterruptedError", err, err)
		}
		if got := interrupted.Value(); got != finalReason {
			t.Fatalf("interruption value = %#v, want %q", got, finalReason)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("RunString did not return after concurrent interruptions")
	}

	value, err := runtime.RunString("6 * 7")
	if err != nil {
		t.Fatalf("Runtime was not reusable after concurrent interruption: %v", err)
	}
	if got := value.Export(); got != int64(42) && got != 42 {
		t.Fatalf("post-interruption result = %#v, want 42", got)
	}
}


func TestRuntimeInterruptedTurnDiscardsPromiseJobsButKeepsAsyncCompletions(t *testing.T) {
	runtime := New()
	started := make(chan struct{})
	release := make(chan struct{})
	var asyncRuns atomic.Int32
	var promiseRuns atomic.Int32

	if err := runtime.Set("blockAndQueueCompletion", func() {
		runtime.enqueueAsyncJob(func() {
			asyncRuns.Add(1)
			runtime.enqueuePromiseJob(func() {
				promiseRuns.Add(1)
			})
		})
		close(started)
		<-release
	}); err != nil {
		t.Fatalf("set blocking callback: %v", err)
	}

	result := make(chan error, 1)
	go func() {
		_, err := runtime.RunString(`
			globalThis.stalePromiseRan = false;
			Promise.resolve().then(() => { stalePromiseRan = true; });
			blockAndQueueCompletion();
			for (;;) {}
		`)
		result <- err
	}()

	select {
	case <-started:
	case <-time.After(2 * time.Second):
		close(release)
		t.Fatal("JavaScript did not enter the blocking host callback")
	}

	runtime.Interrupt("stop current turn")
	close(release)

	select {
	case err := <-result:
		if _, ok := err.(*InterruptedError); !ok {
			t.Fatalf("RunString error = %T (%v), want *InterruptedError", err, err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("RunString did not return after interruption")
	}

	if got := asyncRuns.Load(); got != 0 {
		t.Fatalf("async completion ran during interrupted turn: %d", got)
	}
	if got := promiseRuns.Load(); got != 0 {
		t.Fatalf("Promise reaction from async completion ran too early: %d", got)
	}

	if _, err := runtime.RunString("0"); err != nil {
		t.Fatalf("next Runtime turn failed: %v", err)
	}

	if runtime.Get("stalePromiseRan").ToBoolean() {
		t.Fatal("Promise reaction from interrupted turn leaked into the next turn")
	}
	if got := asyncRuns.Load(); got != 1 {
		t.Fatalf("surviving async completions executed = %d, want 1", got)
	}
	if got := promiseRuns.Load(); got != 1 {
		t.Fatalf("Promise reactions from surviving async completion executed = %d, want 1", got)
	}
}
