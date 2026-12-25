package headlessjs

import (
	"fmt"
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


func TestRuntimeInterruptInNestedCallablePropagatesToOuterRun(t *testing.T) {
	runtime := New()
	started := make(chan struct{})
	nestedResult := make(chan error, 1)

	if _, err := runtime.RunString(`
		globalThis.nestedInterruptTarget = function() {
			signalNestedStart();
			for (;;) {}
		};
	`); err != nil {
		t.Fatalf("define nested interrupt target: %v", err)
	}

	callable, ok := AssertFunction(runtime.Get("nestedInterruptTarget"))
	if !ok {
		t.Fatal("nested interrupt target is not callable")
	}
	if err := runtime.Set("signalNestedStart", func() {
		close(started)
	}); err != nil {
		t.Fatalf("set nested startup signal: %v", err)
	}
	if err := runtime.Set("invokeNestedInterruptTarget", func() {
		_, err := callable(nil)
		nestedResult <- err
		if err != nil {
			// The nested Callable reports the interruption to its Go caller.
			// Re-panic it here to propagate the uncatchable interruption
			// through this host callback into the active outer JavaScript run.
			panic(err)
		}
	}); err != nil {
		t.Fatalf("set nested callable bridge: %v", err)
	}

	if err := runtime.Set("outerContinued", false); err != nil {
		t.Fatalf("initialize outer continuation marker: %v", err)
	}

	outerResult := make(chan error, 1)
	go func() {
		_, err := runtime.RunString("invokeNestedInterruptTarget(); globalThis.outerContinued = true")
		outerResult <- err
	}()

	select {
	case <-started:
	case <-time.After(2 * time.Second):
		t.Fatal("nested callable did not reach the interruption point")
	}

	const reason = "nested callable interruption"
	runtime.Interrupt(reason)

	select {
	case err := <-nestedResult:
		interrupted, ok := err.(*InterruptedError)
		if !ok {
			t.Fatalf("nested callable error = %T (%v), want *InterruptedError", err, err)
		}
		if got := interrupted.Value(); got != reason {
			t.Fatalf("nested interruption value = %#v, want %q", got, reason)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("nested callable did not return after interruption")
	}

	select {
	case err := <-outerResult:
		interrupted, ok := err.(*InterruptedError)
		if !ok {
			t.Fatalf("outer RunString error = %T (%v), want *InterruptedError", err, err)
		}
		if got := interrupted.Value(); got != reason {
			t.Fatalf("outer interruption value = %#v, want %q", got, reason)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("outer RunString did not observe nested interruption")
	}

	if runtime.Get("outerContinued").ToBoolean() {
		t.Fatal("outer JavaScript continued after nested interruption")
	}
	value, err := runtime.RunString("6 * 7")
	if err != nil {
		t.Fatalf("Runtime was not reusable after nested interruption: %v", err)
	}
	if got := value.Export(); got != int64(42) && got != 42 {
		t.Fatalf("post-interruption result = %#v, want 42", got)
	}
}


func TestRuntimeClearInterruptWhileIdleAllowsReuseAndFutureInterrupts(t *testing.T) {
	runtime := New()

	runtime.Interrupt("stale idle interruption")
	runtime.ClearInterrupt()
	if got := runtime.vm.interruptVal; got != nil {
		t.Fatalf("interrupt reason retained after ClearInterrupt: %#v", got)
	}

	value, err := runtime.RunString("20 + 22")
	if err != nil {
		t.Fatalf("RunString after clearing idle interrupt: %v", err)
	}
	if got := value.Export(); got != int64(42) && got != 42 {
		t.Fatalf("RunString result after clear = %#v, want 42", got)
	}

	const nextReason = "next idle interruption"
	runtime.Interrupt(nextReason)
	_, err = runtime.RunString("1 + 1")
	interrupted, ok := err.(*InterruptedError)
	if !ok {
		t.Fatalf("RunString after subsequent interrupt = %T (%v), want *InterruptedError", err, err)
	}
	if got := interrupted.Value(); got != nextReason {
		t.Fatalf("subsequent interruption value = %#v, want %q", got, nextReason)
	}

	value, err = runtime.RunString("40 + 2")
	if err != nil {
		t.Fatalf("Runtime was not reusable after subsequent interruption: %v", err)
	}
	if got := value.Export(); got != int64(42) && got != 42 {
		t.Fatalf("post-interruption result = %#v, want 42", got)
	}
}


func TestRuntimeRepeatedInterruptCyclesUseCurrentReason(t *testing.T) {
	runtime := New()

	const firstReason = "first interruption cycle"
	runtime.Interrupt(firstReason)
	_, err := runtime.RunString("1 + 1")
	first, ok := err.(*InterruptedError)
	if !ok {
		t.Fatalf("first RunString error = %T (%v), want *InterruptedError", err, err)
	}
	if got := first.Value(); got != firstReason {
		t.Fatalf("first interruption value = %#v, want %q", got, firstReason)
	}

	value, err := runtime.RunString("20 + 22")
	if err != nil {
		t.Fatalf("Runtime was not reusable between interruption cycles: %v", err)
	}
	if got := value.Export(); got != int64(42) && got != 42 {
		t.Fatalf("between-cycle result = %#v, want 42", got)
	}

	const secondReason = "second interruption cycle"
	runtime.Interrupt(secondReason)
	_, err = runtime.RunString("2 + 2")
	second, ok := err.(*InterruptedError)
	if !ok {
		t.Fatalf("second RunString error = %T (%v), want *InterruptedError", err, err)
	}
	if got := second.Value(); got != secondReason {
		t.Fatalf("second interruption value = %#v, want %q", got, secondReason)
	}

	value, err = runtime.RunString("40 + 2")
	if err != nil {
		t.Fatalf("Runtime was not reusable after second interruption: %v", err)
	}
	if got := value.Export(); got != int64(42) && got != 42 {
		t.Fatalf("post-cycle result = %#v, want 42", got)
	}
}


func TestRuntimeInterruptSkipsFinallyAndRemainsReusable(t *testing.T) {
	runtime := New()
	const reason = "interrupt skips finally"
	if err := runtime.Set("requestFinallyInterrupt", func() {
		runtime.Interrupt(reason)
	}); err != nil {
		t.Fatalf("set interrupt callback: %v", err)
	}
	if err := runtime.Set("finallyWasExecuted", false); err != nil {
		t.Fatalf("initialize finally sentinel: %v", err)
	}

	_, err := runtime.RunString(`try {
		requestFinallyInterrupt();
		for (;;) {}
	} finally {
		finallyWasExecuted = true;
	}`)
	interrupted, ok := err.(*InterruptedError)
	if !ok {
		t.Fatalf("RunString error = %T (%v), want *InterruptedError", err, err)
	}
	if got := interrupted.Value(); got != reason {
		t.Fatalf("interruption value = %#v, want %q", got, reason)
	}
	if runtime.Get("finallyWasExecuted").ToBoolean() {
		t.Fatal("JavaScript finally block ran while an uncatchable interruption was unwinding")
	}

	value, err := runtime.RunString("6 * 7")
	if err != nil {
		t.Fatalf("Runtime was not reusable after skipped finally: %v", err)
	}
	if got := value.Export(); got != int64(42) && got != 42 {
		t.Fatalf("post-interruption result = %#v, want 42", got)
	}
}


func TestRuntimeInterruptDuringFinallySkipsRemainingHandlers(t *testing.T) {
	runtime := New()
	const reason = "interrupt during finally"
	if err := runtime.Set("requestFinallyInterrupt", func() {
		runtime.Interrupt(reason)
	}); err != nil {
		t.Fatalf("set interrupt callback: %v", err)
	}
	for _, name := range []string{"innerFinallyContinued", "outerCatchRan", "outerFinallyRan"} {
		if err := runtime.Set(name, false); err != nil {
			t.Fatalf("initialize %s: %v", name, err)
		}
	}

	_, err := runtime.RunString(`try {
		try {
			// The inner finally is entered normally; interruption occurs inside it.
		} finally {
			requestFinallyInterrupt();
			innerFinallyContinued = true;
		}
	} catch (err) {
		outerCatchRan = true;
	} finally {
		outerFinallyRan = true;
	}`)
	interrupted, ok := err.(*InterruptedError)
	if !ok {
		t.Fatalf("RunString error = %T (%v), want *InterruptedError", err, err)
	}
	if got := interrupted.Value(); got != reason {
		t.Fatalf("interruption value = %#v, want %q", got, reason)
	}
	for _, name := range []string{"innerFinallyContinued", "outerCatchRan", "outerFinallyRan"} {
		if runtime.Get(name).ToBoolean() {
			t.Fatalf("%s became true after an uncatchable interruption", name)
		}
	}

	value, err := runtime.RunString("6 * 7")
	if err != nil {
		t.Fatalf("Runtime was not reusable after interruption in finally: %v", err)
	}
	if got := value.Export(); got != int64(42) && got != 42 {
		t.Fatalf("post-interruption result = %#v, want 42", got)
	}
}


func TestRuntimeInterruptInNestedCallFromFinallySkipsOuterHandlers(t *testing.T) {
	runtime := New()
	const reason = "nested finally interruption"
	if err := runtime.Set("requestNestedInterrupt", func() { runtime.Interrupt(reason) }); err != nil {
		t.Fatalf("set interrupt callback: %v", err)
	}
	for _, name := range []string{"nestedFunctionReturned", "finallyContinued", "outerCatchRan", "outerFinallyRan"} {
		if err := runtime.Set(name, false); err != nil { t.Fatalf("initialize %s: %v", name, err) }
	}
	_, err := runtime.RunString("function interruptFromNestedCall() { requestNestedInterrupt(); nestedFunctionReturned = true; }\n" +
		"try { try { } finally { interruptFromNestedCall(); finallyContinued = true; } } " +
		"catch (err) { outerCatchRan = true; } finally { outerFinallyRan = true; }")
	interrupted, ok := err.(*InterruptedError)
	if !ok { t.Fatalf("RunString error = %T (%v), want *InterruptedError", err, err) }
	if got := interrupted.Value(); got != reason { t.Fatalf("interruption value = %#v, want %q", got, reason) }
	for _, name := range []string{"nestedFunctionReturned", "finallyContinued", "outerCatchRan", "outerFinallyRan"} {
		if runtime.Get(name).ToBoolean() { t.Fatalf("%s became true after nested interruption", name) }
	}
	value, err := runtime.RunString("6 * 7")
	if err != nil { t.Fatalf("Runtime was not reusable after nested interruption: %v", err) }
	if got := value.Export(); got != int64(42) && got != 42 { t.Fatalf("post-interruption result = %#v, want 42", got) }
}

func TestRuntimeInterruptedTurnRetainsAsyncCompletionsInFIFOOrder(t *testing.T) {
	runtime := New()
	started := make(chan struct{})
	release := make(chan struct{})
	var order []string
	if err := runtime.Set("queueCompletionsAndBlock", func() {
		for _, value := range []int{1, 2, 3} {
			value := value
			runtime.enqueueAsyncJob(func() {
				order = append(order, fmt.Sprintf("async-%d", value))
				runtime.enqueuePromiseJob(func() { order = append(order, fmt.Sprintf("promise-%d", value)) })
			})
		}
		close(started)
		<-release
	}); err != nil { t.Fatalf("set blocking callback: %v", err) }
	result := make(chan error, 1)
	go func() { _, err := runtime.RunString("queueCompletionsAndBlock(); for (;;) {}"); result <- err }()
	select {
	case <-started:
	case <-time.After(2 * time.Second): close(release); t.Fatal("JavaScript did not enter the blocking host callback")
	}
	runtime.Interrupt("retain queued completions")
	close(release)
	select {
	case err := <-result:
		if _, ok := err.(*InterruptedError); !ok { t.Fatalf("RunString error = %T (%v), want *InterruptedError", err, err) }
	case <-time.After(2 * time.Second): t.Fatal("RunString did not return after interruption")
	}
	if len(order) != 0 { t.Fatalf("queued work ran during interrupted turn: %v", order) }
	if _, err := runtime.RunString("0"); err != nil { t.Fatalf("next Runtime turn failed: %v", err) }
	want := []string{"async-1", "async-2", "async-3", "promise-1", "promise-2", "promise-3"}
	if len(order) != len(want) { t.Fatalf("job order = %v, want %v", order, want) }
	for i := range want { if order[i] != want[i] { t.Fatalf("job order = %v, want %v", order, want) } }
}

func TestRuntimeInterruptFromHostCallbackEscapesJavaScriptCatch(t *testing.T) {
	runtime := New()
	const reason = "host callback interruption"
	if err := runtime.Set("requestInterrupt", func() {
		runtime.Interrupt(reason)
	}); err != nil {
		t.Fatalf("set interrupt callback: %v", err)
	}
	if err := runtime.Set("afterInterrupt", false); err != nil {
		t.Fatalf("initialize continuation marker: %v", err)
	}

	_, err := runtime.RunString(`try {
		requestInterrupt();
		afterInterrupt = true;
	} catch (err) {
		afterInterrupt = true;
	}`)
	interrupted, ok := err.(*InterruptedError)
	if !ok {
		t.Fatalf("RunString error = %T (%v), want *InterruptedError", err, err)
	}
	if got := interrupted.Value(); got != reason {
		t.Fatalf("interruption value = %#v, want %q", got, reason)
	}
	if continued := runtime.Get("afterInterrupt").ToBoolean(); continued {
		t.Fatal("JavaScript continued or caught an interruption requested by its host callback")
	}

	value, err := runtime.RunString("6 * 7")
	if err != nil {
		t.Fatalf("Runtime was not reusable after host callback interruption: %v", err)
	}
	if got := value.Export(); got != int64(42) && got != 42 {
		t.Fatalf("post-interruption result = %#v, want 42", got)
	}
}


func TestRuntimeInterruptRequestedByAsyncCompletionAppliesToNextTurn(t *testing.T) {
	runtime := New()
	var completed []int
	runtime.enqueueAsyncJob(func() {
		completed = append(completed, 1)
		runtime.Interrupt("interrupt requested by async completion")
	})
	runtime.enqueueAsyncJob(func() {
		completed = append(completed, 2)
	})

	if _, err := runtime.RunString("1 + 1"); err != nil {
		t.Fatalf("turn draining async completions: %v", err)
	}
	if len(completed) != 2 || completed[0] != 1 || completed[1] != 2 {
		t.Fatalf("async completion order = %v, want [1 2]", completed)
	}

	_, err := runtime.RunString("globalThis.afterAsyncInterrupt = true")
	interrupted, ok := err.(*InterruptedError)
	if !ok {
		t.Fatalf("next RunString error = %T (%v), want *InterruptedError", err, err)
	}
	if interrupted.Value() != "interrupt requested by async completion" {
		t.Fatalf("interruption reason = %#v, want async completion reason", interrupted.Value())
	}

	if _, err := runtime.RunString("globalThis.afterAsyncInterrupt = true"); err != nil {
		t.Fatalf("Runtime turn after interruption was consumed: %v", err)
	}
	if !runtime.Get("afterAsyncInterrupt").ToBoolean() {
		t.Fatal("Runtime did not execute the turn after consuming async completion interruption")
	}
}


func TestRuntimeInterruptRequestedByPromiseJobAppliesAfterBatchAndAsyncPhase(t *testing.T) {
	runtime := New()
	var order []string
	runtime.enqueuePromiseJob(func() {
		order = append(order, "promise-1")
		runtime.Interrupt("interrupt requested by Promise job")
		runtime.enqueueAsyncJob(func() {
			order = append(order, "async")
		})
	})
	runtime.enqueuePromiseJob(func() {
		order = append(order, "promise-2")
	})

	if _, err := runtime.RunString("1 + 1"); err != nil {
		t.Fatalf("turn draining Promise and async jobs: %v", err)
	}
	want := []string{"promise-1", "promise-2", "async"}
	if len(order) != len(want) {
		t.Fatalf("job order = %v, want %v", order, want)
	}
	for i := range want {
		if order[i] != want[i] {
			t.Fatalf("job order = %v, want %v", order, want)
		}
	}

	_, err := runtime.RunString("globalThis.afterPromiseInterrupt = true")
	interrupted, ok := err.(*InterruptedError)
	if !ok {
		t.Fatalf("next RunString error = %T (%v), want *InterruptedError", err, err)
	}
	if interrupted.Value() != "interrupt requested by Promise job" {
		t.Fatalf("interruption reason = %#v, want Promise job reason", interrupted.Value())
	}

	if _, err := runtime.RunString("globalThis.afterPromiseInterrupt = true"); err != nil {
		t.Fatalf("Runtime turn after interruption was consumed: %v", err)
	}
	if !runtime.Get("afterPromiseInterrupt").ToBoolean() {
		t.Fatal("Runtime did not execute the turn after consuming Promise job interruption")
	}
}


func TestRuntimeInterruptRequestedByPromiseJobPreservesReentrantPromisePhase(t *testing.T) {
	runtime := New()
	var order []string

	runtime.enqueuePromiseJob(func() {
		order = append(order, "promise-first")
		runtime.Interrupt("interrupt with reentrant Promise work")
		runtime.enqueueAsyncJob(func() {
			order = append(order, "async-from-promise")
		})
		runtime.enqueuePromiseJob(func() {
			order = append(order, "reentrant-promise")
		})
	})
	runtime.enqueuePromiseJob(func() {
		order = append(order, "promise-tail")
	})

	if _, err := runtime.RunString("1 + 1"); err != nil {
		t.Fatalf("turn draining Promise and async jobs: %v", err)
	}
	want := []string{
		"promise-first",
		"promise-tail",
		"async-from-promise",
		"reentrant-promise",
	}
	if len(order) != len(want) {
		t.Fatalf("job order = %v, want %v", order, want)
	}
	for i := range want {
		if order[i] != want[i] {
			t.Fatalf("job order = %v, want %v", order, want)
		}
	}

	_, err := runtime.RunString("globalThis.afterReentrantPromiseInterrupt = true")
	interrupted, ok := err.(*InterruptedError)
	if !ok {
		t.Fatalf("next RunString error = %T (%v), want *InterruptedError", err, err)
	}
	if interrupted.Value() != "interrupt with reentrant Promise work" {
		t.Fatalf("interruption reason = %#v, want original reason", interrupted.Value())
	}

	if _, err := runtime.RunString("globalThis.afterReentrantPromiseInterrupt = true"); err != nil {
		t.Fatalf("Runtime turn after interruption was consumed: %v", err)
	}
	if !runtime.Get("afterReentrantPromiseInterrupt").ToBoolean() {
		t.Fatal("Runtime did not execute the turn after consuming Promise job interruption")
	}
}

func TestRuntimePromiseJobPanicPreservesQueuedWorkAndRuntimeReuse(t *testing.T) {
	runtime := New()
	var order []string

	runtime.enqueuePromiseJob(func() {
		order = append(order, "promise-panics")
		runtime.enqueueAsyncJob(func() {
			order = append(order, "async-from-panicking-promise")
		})
		runtime.enqueuePromiseJob(func() {
			order = append(order, "reentrant-promise")
		})
		// A nested drain must not overtake the detached Promise batch or
		// execute async work queued by the currently running Promise job.
		runtime.RunJobs()
		panic("promise job panic")
	})
	runtime.enqueuePromiseJob(func() {
		order = append(order, "promise-tail")
	})

	func() {
		defer func() {
			if recovered := recover(); recovered != "promise job panic" {
				t.Fatalf("RunJobs panic = %#v, want original Promise job panic", recovered)
			}
		}()
		runtime.RunJobs()
	}()

	want := []string{"promise-panics"}
	if len(order) != len(want) {
		t.Fatalf("order after Promise job panic = %v, want %v", order, want)
	}
	if order[0] != want[0] {
		t.Fatalf("first job = %q, want %q", order[0], want[0])
	}

	runtime.RunJobs()
	want = []string{
		"promise-panics",
		"async-from-panicking-promise",
		"promise-tail",
		"reentrant-promise",
	}
	if len(order) != len(want) {
		t.Fatalf("recovered job order = %v, want %v", order, want)
	}
	for i := range want {
		if order[i] != want[i] {
			t.Fatalf("recovered job order = %v, want %v", order, want)
		}
	}

	value, err := runtime.RunString("6 * 7")
	if err != nil {
		t.Fatalf("Runtime was not reusable after Promise job panic: %v", err)
	}
	if got := value.Export(); got != int64(42) && got != 42 {
		t.Fatalf("post-panic result = %#v, want 42", got)
	}
}

