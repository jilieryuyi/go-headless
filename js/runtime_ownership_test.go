package headlessjs

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestRuntimeGlobalStateIsIsolated(t *testing.T) {
	first := New()
	second := New()

	value, err := first.RunString("globalThis.runtimeOwnershipMarker = 41; runtimeOwnershipMarker")
	if err != nil {
		t.Fatalf("run first runtime: %v", err)
	}
	if got := value.Export(); got != int64(41) && got != 41 {
		t.Fatalf("first runtime marker = %#v, want 41", got)
	}

	value, err = second.RunString("typeof runtimeOwnershipMarker")
	if err != nil {
		t.Fatalf("run second runtime: %v", err)
	}
	if got := value.Export(); got != "undefined" {
		t.Fatalf("second runtime marker type = %#v, want undefined", got)
	}
}

func TestRuntimeGlobalStatePersistsAcrossExecutions(t *testing.T) {
	runtime := New()

	if _, err := runtime.RunString("globalThis.runtimeOwnershipCounter = 1"); err != nil {
		t.Fatalf("initialize runtime state: %v", err)
	}
	value, err := runtime.RunString("runtimeOwnershipCounter += 1; runtimeOwnershipCounter")
	if err != nil {
		t.Fatalf("read persistent runtime state: %v", err)
	}
	if got := value.Export(); got != int64(2) && got != 2 {
		t.Fatalf("persistent runtime counter = %#v, want 2", got)
	}
}


func TestRuntimeAsyncJobsRunOnlyWhenOwnerDrainsQueue(t *testing.T) {
	runtime := New()
	notified := make(chan struct{}, 1)
	jobRan := make(chan struct{}, 1)
	runtime.SetJobQueueNotifier(func() {
		notified <- struct{}{}
	})

	enqueued := make(chan struct{})
	go func() {
		runtime.enqueueAsyncJob(func() {
			jobRan <- struct{}{}
		})
		close(enqueued)
	}()
	<-enqueued

	select {
	case <-notified:
	case <-time.After(time.Second):
		t.Fatal("async enqueue did not notify the host")
	}
	select {
	case <-jobRan:
		t.Fatal("async job executed inline on the enqueue goroutine")
	default:
	}

	runtime.RunJobs()
	select {
	case <-jobRan:
	default:
		t.Fatal("RunJobs did not execute the queued async completion")
	}
}

func TestRuntimeAsyncJobsConcurrentEnqueue(t *testing.T) {
	runtime := New()
	runtime.SetJobQueueNotifier(func() {})

	const workers = 8
	const jobsPerWorker = 100
	var enqueued sync.WaitGroup
	var ran atomic.Int64
	enqueued.Add(workers)
	for worker := 0; worker < workers; worker++ {
		go func() {
			defer enqueued.Done()
			for i := 0; i < jobsPerWorker; i++ {
				runtime.enqueueAsyncJob(func() {
					ran.Add(1)
				})
			}
		}()
	}
	enqueued.Wait()

	runtime.RunJobs()
	if got, want := ran.Load(), int64(workers*jobsPerWorker); got != want {
		t.Fatalf("executed async jobs = %d, want %d", got, want)
	}
}


func TestRuntimeAtomicsWaitAsyncNotifiesOwnerWhenTimerCompletes(t *testing.T) {
	runtime := New()
	notified := make(chan struct{}, 1)
	runtime.SetJobQueueNotifier(func() {
		select {
		case notified <- struct{}{}:
		default:
		}
	})

	_, err := runtime.RunString(`
		globalThis.waitAsyncResult = "pending";
		const waitResult = Atomics.waitAsync(
			new Int32Array(new SharedArrayBuffer(4)), 0, 0, 5
		);
		waitResult.value.then(function (status) {
			globalThis.waitAsyncResult = status;
		});
	`)
	if err != nil {
		t.Fatalf("start Atomics.waitAsync: %v", err)
	}

	select {
	case <-notified:
	case <-time.After(time.Second):
		t.Fatal("Atomics.waitAsync completion did not notify the host")
	}

	runtime.RunJobs()
	value, err := runtime.RunString("waitAsyncResult")
	if err != nil {
		t.Fatalf("read waitAsync result: %v", err)
	}
	if got := value.Export(); got != "timed-out" {
		t.Fatalf("waitAsync result = %#v, want timed-out", got)
	}
}

func TestRuntimeAsyncJobsNotifierRegisteredAfterEnqueue(t *testing.T) {
	runtime := New()
	jobRan := false
	runtime.enqueueAsyncJob(func() {
		jobRan = true
	})

	notified := make(chan struct{}, 1)
	runtime.SetJobQueueNotifier(func() {
		select {
		case notified <- struct{}{}:
		default:
		}
	})

	select {
	case <-notified:
	case <-time.After(time.Second):
		t.Fatal("registering the notifier did not signal already-pending async work")
	}
	if jobRan {
		t.Fatal("registering the notifier executed the async job inline")
	}

	runtime.RunJobs()
	if !jobRan {
		t.Fatal("RunJobs did not execute the async job queued before notifier registration")
	}
}

func TestRuntimeAsyncJobsCanEnqueueMoreAsyncJobsWhileDraining(t *testing.T) {
	runtime := New()
	var order []int
	runtime.enqueueAsyncJob(func() {
		order = append(order, 1)
		runtime.enqueueAsyncJob(func() {
			order = append(order, 3)
		})
	})
	runtime.enqueueAsyncJob(func() {
		order = append(order, 2)
	})

	runtime.RunJobs()
	if len(order) != 3 || order[0] != 1 || order[1] != 2 || order[2] != 3 {
		t.Fatalf("async job execution order = %v, want [1 2 3]", order)
	}
}

func TestRuntimeEnqueueJobSharesPromiseFIFOQueue(t *testing.T) {
	runtime := New()
	if _, err := runtime.RunString(`
		globalThis.hostJobOrder = [];
		Promise.resolve().then(() => hostJobOrder.push("promise"));
	`); err != nil {
		t.Fatalf("queue Promise reaction: %v", err)
	}

	runtime.EnqueueJob(func() {
		runtime.RunString(`hostJobOrder.push("host-1")`)
		runtime.EnqueueJob(func() {
			runtime.RunString(`hostJobOrder.push("host-2")`)
		})
	})
	runtime.EnqueueJob(nil)
	runtime.RunJobs()

	value, err := runtime.RunString(`hostJobOrder.join(",")`)
	if err != nil {
		t.Fatalf("read job execution order: %v", err)
	}
	if got, want := value.String(), "promise,host-1,host-2"; got != want {
		t.Fatalf("job execution order = %q, want %q", got, want)
	}
}



// TestRuntimeAsyncJobsConcurrentDrainAndEnqueue verifies the owner can drain
// async jobs while host goroutines continue to enqueue additional completions.
func TestRuntimeAsyncJobsConcurrentDrainAndEnqueue(t *testing.T) {
	runtime := New()
	runtime.SetJobQueueNotifier(func() {})

	const producers = 8
	const jobsPerProducer = 500
	var jobsRun atomic.Int64
	var producersDone sync.WaitGroup
	producersDone.Add(producers)
	producersFinished := make(chan struct{})
	go func() {
		producersDone.Wait()
		close(producersFinished)
	}()

	drainDone := make(chan struct{})
	go func() {
		defer close(drainDone)
		for {
			runtime.RunJobs()
			select {
			case <-producersFinished:
				runtime.RunJobs()
				return
			default:
			}
			time.Sleep(time.Millisecond)
		}
	}()

	for worker := 0; worker < producers; worker++ {
		go func() {
			defer producersDone.Done()
			for i := 0; i < jobsPerProducer; i++ {
				runtime.enqueueAsyncJob(func() { jobsRun.Add(1) })
			}
		}()
	}

	select {
	case <-drainDone:
	case <-time.After(5 * time.Second):
		t.Fatal("concurrent async enqueue and drain did not finish")
	}
	if got, want := jobsRun.Load(), int64(producers*jobsPerProducer); got != want {
		t.Fatalf("executed async jobs = %d, want %d", got, want)
	}
}

// TestRuntimeJobQueueNotifierCanDetachItself verifies notifier callbacks run
// outside asyncJobsMu and can safely unregister themselves.
func TestRuntimeJobQueueNotifierCanDetachItself(t *testing.T) {
	runtime := New()
	runtime.enqueueAsyncJob(func() {})

	var calls atomic.Int32
	callbackDone := make(chan struct{})
	registerDone := make(chan struct{})
	go func() {
		runtime.SetJobQueueNotifier(func() {
			calls.Add(1)
			runtime.SetJobQueueNotifier(nil)
			close(callbackDone)
		})
		close(registerDone)
	}()

	select {
	case <-callbackDone:
	case <-time.After(time.Second):
		t.Fatal("notifier callback could not detach itself")
	}
	select {
	case <-registerDone:
	case <-time.After(time.Second):
		t.Fatal("notifier registration did not return after self-detachment")
	}

	runtime.enqueueAsyncJob(func() {})
	if got := calls.Load(); got != 1 {
		t.Fatalf("notifier callback count after self-detachment = %d, want 1", got)
	}
}

// TestRuntimeJobQueueNotifierConcurrentReplacementAndEnqueue verifies notifier
// replacement can race with asynchronous producers without losing queued work.
func TestRuntimeJobQueueNotifierConcurrentReplacementAndEnqueue(t *testing.T) {
	runtime := New()
	const producers = 8
	const jobsPerProducer = 100
	const replacers = 4
	const replacementsPerWorker = 100
	var callbackCalls atomic.Int64
	var jobsRun atomic.Int64
	var workers sync.WaitGroup

	newNotifier := func() func() {
		return func() { callbackCalls.Add(1) }
	}
	runtime.SetJobQueueNotifier(newNotifier())

	workers.Add(producers + replacers)
	for worker := 0; worker < producers; worker++ {
		go func() {
			defer workers.Done()
			for i := 0; i < jobsPerProducer; i++ {
				runtime.enqueueAsyncJob(func() { jobsRun.Add(1) })
			}
		}()
	}
	for worker := 0; worker < replacers; worker++ {
		go func() {
			defer workers.Done()
			for i := 0; i < replacementsPerWorker; i++ {
				if i%2 == 0 {
					runtime.SetJobQueueNotifier(newNotifier())
				} else {
					runtime.SetJobQueueNotifier(nil)
				}
			}
		}()
	}

	done := make(chan struct{})
	go func() { workers.Wait(); close(done) }()
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("concurrent notifier replacement and async enqueue did not finish")
	}

	runtime.SetJobQueueNotifier(nil)
	runtime.RunJobs()
	if got, want := jobsRun.Load(), int64(producers*jobsPerProducer); got != want {
		t.Fatalf("executed async jobs = %d, want %d", got, want)
	}
}

// TestRuntimeJobQueueNotifierCanBeDetached verifies retired Runtime owners can
// unregister host wake callbacks while delayed async work is still pending.
func TestRuntimeJobQueueNotifierCanBeDetached(t *testing.T) {
	runtime := New()
	notified := make(chan struct{}, 1)
	runtime.SetJobQueueNotifier(func() {
		select {
		case notified <- struct{}{}:
		default:
		}
	})
	runtime.SetJobQueueNotifier(nil)
	runtime.enqueueAsyncJob(func() {})

	select {
	case <-notified:
		t.Fatal("detached job queue notifier was invoked")
	case <-time.After(25 * time.Millisecond):
	}
}


// TestRuntimeJobQueueNotifierCanEnqueueAfterSelfDetachment verifies a
// notifier can unregister itself and enqueue follow-up work from its callback.
func TestRuntimeJobQueueNotifierCanEnqueueAfterSelfDetachment(t *testing.T) {
	runtime := New()
	var initialJobsRun atomic.Int32
	var followUpJobsRun atomic.Int32
	var laterJobsRun atomic.Int32
	var notifierCalls atomic.Int32
	callbackDone := make(chan struct{})

	runtime.enqueueAsyncJob(func() {
		initialJobsRun.Add(1)
	})
	runtime.SetJobQueueNotifier(func() {
		notifierCalls.Add(1)
		runtime.SetJobQueueNotifier(nil)
		runtime.enqueueAsyncJob(func() {
			followUpJobsRun.Add(1)
		})
		close(callbackDone)
	})

	select {
	case <-callbackDone:
	case <-time.After(time.Second):
		t.Fatal("notifier callback could not detach and enqueue follow-up work")
	}
	if got := notifierCalls.Load(); got != 1 {
		t.Fatalf("notifier callback count after self-detachment = %d, want 1", got)
	}
	if got := initialJobsRun.Load(); got != 0 {
		t.Fatalf("initial async jobs executed before owner drain = %d, want 0", got)
	}
	if got := followUpJobsRun.Load(); got != 0 {
		t.Fatalf("follow-up async jobs executed inline = %d, want 0", got)
	}

	runtime.RunJobs()
	if got := initialJobsRun.Load(); got != 1 {
		t.Fatalf("initial async jobs executed = %d, want 1", got)
	}
	if got := followUpJobsRun.Load(); got != 1 {
		t.Fatalf("follow-up async jobs executed = %d, want 1", got)
	}

	runtime.enqueueAsyncJob(func() {
		laterJobsRun.Add(1)
	})
	runtime.RunJobs()
	if got := laterJobsRun.Load(); got != 1 {
		t.Fatalf("later async jobs executed = %d, want 1", got)
	}
	if got := notifierCalls.Load(); got != 1 {
		t.Fatalf("detached notifier callback count after later enqueue = %d, want 1", got)
	}
}


// TestRuntimeAsyncJobsRemainQueuedAfterCompletionPanic verifies that a
// panicking completion does not discard the rest of its detached batch.
func TestRuntimeAsyncJobsRemainQueuedAfterCompletionPanic(t *testing.T) {
	runtime := New()
	var order []string

	runtime.enqueueAsyncJob(func() {
		order = append(order, "panic")
		runtime.enqueueAsyncJob(func() {
			order = append(order, "new")
		})
		panic("async completion failed")
	})
	runtime.enqueueAsyncJob(func() {
		order = append(order, "pending")
	})

	var recovered any
	func() {
		defer func() {
			recovered = recover()
		}()
		runtime.RunJobs()
	}()
	if recovered != "async completion failed" {
		t.Fatalf("RunJobs panic = %#v, want %q", recovered, "async completion failed")
	}
	if len(order) != 1 || order[0] != "panic" {
		t.Fatalf("jobs executed before panic = %v, want [panic]", order)
	}

	runtime.RunJobs()
	if len(order) != 3 || order[0] != "panic" || order[1] != "pending" || order[2] != "new" {
		t.Fatalf("job execution order after recovery = %v, want [panic pending new]", order)
	}

	value, err := runtime.RunString("6 * 7")
	if err != nil {
		t.Fatalf("Runtime execution after async completion panic: %v", err)
	}
	if got := value.Export(); got != int64(42) && got != 42 {
		t.Fatalf("Runtime result after async completion panic = %#v, want 42", got)
	}
}


// TestRuntimePromiseJobsRemainQueuedAfterCompletionPanic verifies a panicking
// Promise job does not discard the rest of the detached Promise job batch.
func TestRuntimePromiseJobsRemainQueuedAfterCompletionPanic(t *testing.T) {
	runtime := New()
	var order []string

	runtime.enqueuePromiseJob(func() {
		order = append(order, "panic")
		runtime.enqueuePromiseJob(func() {
			order = append(order, "new")
		})
		panic("promise job failed")
	})
	runtime.enqueuePromiseJob(func() {
		order = append(order, "pending")
	})

	var recovered any
	func() {
		defer func() {
			recovered = recover()
		}()
		runtime.RunJobs()
	}()
	if recovered != "promise job failed" {
		t.Fatalf("RunJobs panic = %#v, want %q", recovered, "promise job failed")
	}
	if len(order) != 1 || order[0] != "panic" {
		t.Fatalf("jobs executed before panic = %v, want [panic]", order)
	}

	runtime.RunJobs()
	if len(order) != 3 || order[0] != "panic" || order[1] != "pending" || order[2] != "new" {
		t.Fatalf("job execution order after recovery = %v, want [panic pending new]", order)
	}
}


// TestRuntimeRunJobsPreservesOrderingAcrossAsyncAndPromiseQueues verifies
// reentrant submissions preserve the Runtime's async/Promise queue phases.
func TestRuntimeRunJobsPreservesOrderingAcrossAsyncAndPromiseQueues(t *testing.T) {
	runtime := New()
	var order []string

	runtime.enqueueAsyncJob(func() {
		order = append(order, "async-first")
		runtime.enqueuePromiseJob(func() {
			order = append(order, "promise-from-async")
		})
	})
	runtime.enqueueAsyncJob(func() {
		order = append(order, "async-second")
	})
	runtime.enqueuePromiseJob(func() {
		order = append(order, "promise-initial")
		runtime.enqueueAsyncJob(func() {
			order = append(order, "async-from-promise")
		})
	})

	runtime.RunJobs()

	want := []string{
		"async-first",
		"async-second",
		"promise-initial",
		"promise-from-async",
		"async-from-promise",
	}
	if len(order) != len(want) {
		t.Fatalf("job execution order = %v, want %v", order, want)
	}
	for i := range want {
		if order[i] != want[i] {
			t.Fatalf("job execution order = %v, want %v", order, want)
		}
	}
}


// TestRuntimeAsyncJobNotifierPanicKeepsQueuedWork verifies a notifier panic
// cannot discard work that was appended before the notifier was invoked.
func TestRuntimeAsyncJobNotifierPanicKeepsQueuedWork(t *testing.T) {
	runtime := New()
	var notifierCalls atomic.Int32
	var jobsRun atomic.Int32

	runtime.SetJobQueueNotifier(func() {
		notifierCalls.Add(1)
		panic("job queue notifier failed")
	})

	var recovered any
	func() {
		defer func() {
			recovered = recover()
		}()
		runtime.enqueueAsyncJob(func() {
			jobsRun.Add(1)
		})
	}()
	if recovered != "job queue notifier failed" {
		t.Fatalf("enqueue panic = %#v, want %q", recovered, "job queue notifier failed")
	}
	if got := notifierCalls.Load(); got != 1 {
		t.Fatalf("notifier calls = %d, want 1", got)
	}
	if got := jobsRun.Load(); got != 0 {
		t.Fatalf("async jobs executed during enqueue = %d, want 0", got)
	}

	runtime.SetJobQueueNotifier(nil)
	runtime.RunJobs()
	if got := jobsRun.Load(); got != 1 {
		t.Fatalf("retained async jobs executed = %d, want 1", got)
	}
	if got := notifierCalls.Load(); got != 1 {
		t.Fatalf("notifier calls after drain = %d, want 1", got)
	}
}


// TestRuntimeAsyncJobNotifierRegistrationPanicKeepsPendingWork verifies an
// immediate notifier panic during registration leaves pending work drainable.
func TestRuntimeAsyncJobNotifierRegistrationPanicKeepsPendingWork(t *testing.T) {
	runtime := New()
	var jobsRun atomic.Int32
	runtime.enqueueAsyncJob(func() {
		jobsRun.Add(1)
	})

	var notifierCalls atomic.Int32
	var recovered any
	func() {
		defer func() {
			recovered = recover()
		}()
		runtime.SetJobQueueNotifier(func() {
			notifierCalls.Add(1)
			panic("registration notifier failed")
		})
	}()
	if recovered != "registration notifier failed" {
		t.Fatalf("notifier registration panic = %#v, want %q", recovered, "registration notifier failed")
	}
	if got := notifierCalls.Load(); got != 1 {
		t.Fatalf("notifier calls = %d, want 1", got)
	}
	if got := jobsRun.Load(); got != 0 {
		t.Fatalf("async jobs executed during notifier registration = %d, want 0", got)
	}

	runtime.SetJobQueueNotifier(nil)
	runtime.RunJobs()
	if got := jobsRun.Load(); got != 1 {
		t.Fatalf("pending async jobs executed = %d, want 1", got)
	}
	if got := notifierCalls.Load(); got != 1 {
		t.Fatalf("notifier calls after drain = %d, want 1", got)
	}
}


// TestRuntimeJobQueueNotifierCallbacksMayOverlap verifies async producers can
// invoke the same notifier concurrently and callbacks run outside asyncJobsMu.
func TestRuntimeJobQueueNotifierCallbacksMayOverlap(t *testing.T) {
	runtime := New()
	firstEntered := make(chan struct{})
	secondEntered := make(chan struct{})
	releaseFirst := make(chan struct{})
	var calls atomic.Int32

	runtime.SetJobQueueNotifier(func() {
		switch calls.Add(1) {
		case 1:
			close(firstEntered)
			<-releaseFirst
		case 2:
			// Replacing the notifier from inside a callback must not deadlock.
			runtime.SetJobQueueNotifier(nil)
			close(secondEntered)
		default:
			t.Errorf("notifier invoked more than twice")
		}
	})

	enqueueDone := make(chan struct{}, 2)
	for i := 0; i < 2; i++ {
		go func() {
			runtime.enqueueAsyncJob(func() {})
			enqueueDone <- struct{}{}
		}()
	}

	select {
	case <-firstEntered:
	case <-time.After(time.Second):
		t.Fatal("first notifier callback did not start")
	}
	select {
	case <-secondEntered:
	case <-time.After(time.Second):
		close(releaseFirst)
		t.Fatal("second notifier callback could not overlap the blocked first callback")
	}
	close(releaseFirst)

	for i := 0; i < 2; i++ {
		select {
		case <-enqueueDone:
		case <-time.After(time.Second):
			t.Fatal("concurrent async enqueue did not return")
		}
	}
	runtime.RunJobs()
}


// TestRuntimeJobQueueNotifierDetachDoesNotWaitForInflightCallback verifies
// clearing the notifier is not a quiescence barrier for callbacks already
// captured by concurrent async enqueues.
func TestRuntimeJobQueueNotifierDetachDoesNotWaitForInflightCallback(t *testing.T) {
	runtime := New()
	callbackStarted := make(chan struct{})
	releaseCallback := make(chan struct{})
	callbackDone := make(chan struct{})
	enqueueDone := make(chan struct{})
	var calls atomic.Int32

	runtime.SetJobQueueNotifier(func() {
		calls.Add(1)
		close(callbackStarted)
		<-releaseCallback
		close(callbackDone)
	})

	go func() {
		runtime.enqueueAsyncJob(func() {})
		close(enqueueDone)
	}()

	select {
	case <-callbackStarted:
	case <-time.After(time.Second):
		t.Fatal("notifier callback did not start")
	}

	// Detachment must only update the registered callback; it must not wait
	// for a callback that an enqueue operation has already captured.
	runtime.SetJobQueueNotifier(nil)
	select {
	case <-callbackDone:
		t.Fatal("in-flight notifier callback unexpectedly finished before release")
	default:
	}

	// Future enqueues observe the cleared notifier and do not invoke it.
	runtime.enqueueAsyncJob(func() {})
	if got := calls.Load(); got != 1 {
		t.Fatalf("notifier calls after detachment = %d, want 1", got)
	}

	close(releaseCallback)
	select {
	case <-enqueueDone:
	case <-time.After(time.Second):
		t.Fatal("enqueue with in-flight notifier did not return after callback release")
	}
	select {
	case <-callbackDone:
	case <-time.After(time.Second):
		t.Fatal("in-flight notifier callback did not finish")
	}

	runtime.RunJobs()
}


// TestRuntimeJobQueueNotifierPanicIsIsolatedAcrossConcurrentCallbacks verifies
// a callback panic unwinds only the producer that invoked that callback.
func TestRuntimeJobQueueNotifierPanicIsIsolatedAcrossConcurrentCallbacks(t *testing.T) {
	runtime := New()
	firstEntered := make(chan struct{})
	secondEntered := make(chan struct{})
	releaseFirst := make(chan struct{})
	var releaseOnce sync.Once
	release := func() { releaseOnce.Do(func() { close(releaseFirst) }) }
	defer release()

	var calls atomic.Int32
	var jobsRun atomic.Int32
	runtime.SetJobQueueNotifier(func() {
		switch calls.Add(1) {
		case 1:
			close(firstEntered)
			<-releaseFirst
			panic("notifier callback panic")
		case 2:
			close(secondEntered)
		default:
			t.Errorf("notifier invoked more than twice")
		}
	})

	type enqueueResult struct{ recovered any }
	results := make(chan enqueueResult, 2)
	for i := 0; i < 2; i++ {
		go func() {
			result := enqueueResult{}
			func() {
				defer func() { result.recovered = recover() }()
				runtime.enqueueAsyncJob(func() { jobsRun.Add(1) })
			}()
			results <- result
		}()
	}

	select {
	case <-firstEntered:
	case <-time.After(time.Second):
		t.Fatal("first notifier callback did not start")
	}
	select {
	case <-secondEntered:
	case <-time.After(time.Second):
		t.Fatal("second notifier callback did not overlap the blocked first callback")
	}

	// The non-panicking callback's producer must return while the first
	// callback remains blocked.
	select {
	case result := <-results:
		if result.recovered != nil {
			t.Fatalf("second notifier callback unexpectedly panicked: %v", result.recovered)
		}
	case <-time.After(time.Second):
		t.Fatal("non-panicking notifier producer did not return independently")
	}

	release()
	select {
	case result := <-results:
		if result.recovered != "notifier callback panic" {
			t.Fatalf("panicking notifier producer recovered %v, want %q", result.recovered, "notifier callback panic")
		}
	case <-time.After(time.Second):
		t.Fatal("panicking notifier producer did not return after callback release")
	}

	runtime.SetJobQueueNotifier(nil)
	runtime.RunJobs()
	if got := jobsRun.Load(); got != 2 {
		t.Fatalf("executed async jobs = %d, want 2", got)
	}
}


// TestRuntimeJobQueueNotifierReplacementSurvivesOldCallbackPanic verifies an
// in-flight callback from an old notifier cannot disturb a newer registration.
func TestRuntimeJobQueueNotifierReplacementSurvivesOldCallbackPanic(t *testing.T) {
	runtime := New()
	oldCallbackStarted := make(chan struct{})
	releaseOldCallback := make(chan struct{})
	oldEnqueueDone := make(chan any, 1)
	var oldCalls atomic.Int32
	var newCalls atomic.Int32
	var jobsRun atomic.Int32

	runtime.SetJobQueueNotifier(func() {
		oldCalls.Add(1)
		close(oldCallbackStarted)
		<-releaseOldCallback
		panic("stale notifier panic")
	})

	go func() {
		var recovered any
		func() {
			defer func() { recovered = recover() }()
			runtime.enqueueAsyncJob(func() { jobsRun.Add(1) })
		}()
		oldEnqueueDone <- recovered
	}()

	select {
	case <-oldCallbackStarted:
	case <-time.After(time.Second):
		close(releaseOldCallback)
		t.Fatal("old notifier callback did not start")
	}

	runtime.SetJobQueueNotifier(func() { newCalls.Add(1) })
	// Registration immediately notifies because the first job is still pending.
	if got := newCalls.Load(); got != 1 {
		close(releaseOldCallback)
		t.Fatalf("replacement notifier calls after registration = %d, want 1", got)
	}

	runtime.enqueueAsyncJob(func() { jobsRun.Add(1) })
	if got := newCalls.Load(); got != 2 {
		close(releaseOldCallback)
		t.Fatalf("replacement notifier calls after subsequent enqueue = %d, want 2", got)
	}

	close(releaseOldCallback)
	select {
	case recovered := <-oldEnqueueDone:
		if recovered != "stale notifier panic" {
			t.Fatalf("old notifier panic = %v, want %q", recovered, "stale notifier panic")
		}
	case <-time.After(time.Second):
		t.Fatal("old notifier producer did not return after callback release")
	}

	// The old callback's panic must not undo the replacement registration.
	runtime.enqueueAsyncJob(func() { jobsRun.Add(1) })
	if got := newCalls.Load(); got != 3 {
		t.Fatalf("replacement notifier calls after old callback panic = %d, want 3", got)
	}

	runtime.SetJobQueueNotifier(nil)
	runtime.RunJobs()
	if got := jobsRun.Load(); got != 3 {
		t.Fatalf("executed async jobs = %d, want 3", got)
	}
}


// TestRuntimeJobQueueNotifierRegistrationReplacementSurvivesOldCallbackPanic verifies an immediate callback captured during notifier
// registration cannot disturb a replacement installed while that callback runs.
func TestRuntimeJobQueueNotifierRegistrationReplacementSurvivesOldCallbackPanic(t *testing.T) {
	runtime := New()
	oldCallbackStarted := make(chan struct{})
	releaseOldCallback := make(chan struct{})
	oldRegistrationDone := make(chan any, 1)
	var oldCalls atomic.Int32
	var newCalls atomic.Int32
	var jobsRun atomic.Int32

	// Pending work makes notifier registration invoke its callback immediately.
	runtime.enqueueAsyncJob(func() { jobsRun.Add(1) })
	go func() {
		var recovered any
		func() {
			defer func() { recovered = recover() }()
			runtime.SetJobQueueNotifier(func() {
				oldCalls.Add(1)
				close(oldCallbackStarted)
				<-releaseOldCallback
				panic("stale registration notifier panic")
			})
		}()
		oldRegistrationDone <- recovered
	}()

	select {
	case <-oldCallbackStarted:
	case <-time.After(time.Second):
		close(releaseOldCallback)
		t.Fatal("old registration notifier callback did not start")
	}

	// Replacing the notifier while the old registration callback is in flight
	// immediately notifies the replacement because work remains pending.
	runtime.SetJobQueueNotifier(func() { newCalls.Add(1) })
	if got := newCalls.Load(); got != 1 {
		close(releaseOldCallback)
		t.Fatalf("replacement notifier calls after registration = %d, want 1", got)
	}

	runtime.enqueueAsyncJob(func() { jobsRun.Add(1) })
	if got := newCalls.Load(); got != 2 {
		close(releaseOldCallback)
		t.Fatalf("replacement notifier calls after subsequent enqueue = %d, want 2", got)
	}

	close(releaseOldCallback)
	select {
	case recovered := <-oldRegistrationDone:
		if recovered != "stale registration notifier panic" {
			t.Fatalf("old registration notifier panic = %v, want %q", recovered, "stale registration notifier panic")
		}
	case <-time.After(time.Second):
		t.Fatal("old notifier registration did not return after callback release")
	}

	// A stale registration callback must not undo the current registration.
	runtime.enqueueAsyncJob(func() { jobsRun.Add(1) })
	if got := newCalls.Load(); got != 3 {
		t.Fatalf("replacement notifier calls after old callback panic = %d, want 3", got)
	}

	runtime.SetJobQueueNotifier(nil)
	runtime.RunJobs()
	if got := jobsRun.Load(); got != 3 {
		t.Fatalf("executed async jobs = %d, want 3", got)
	}
	if got := oldCalls.Load(); got != 1 {
		t.Fatalf("old registration notifier calls = %d, want 1", got)
	}
}


// TestRuntimeAsyncJobsPanicRestoresDetachedTailBeforeConcurrentEnqueue verifies a concurrent producer cannot overtake the detached tail
// restored after an async completion panics.
func TestRuntimeAsyncJobsPanicRestoresDetachedTailBeforeConcurrentEnqueue(t *testing.T) {
	runtime := New()
	firstStarted := make(chan struct{})
	releaseFirst := make(chan struct{})
	concurrentEnqueueDone := make(chan struct{})
	var order []string

	runtime.enqueueAsyncJob(func() {
		order = append(order, "first")
		close(firstStarted)
		<-releaseFirst
		panic("first async completion failed")
	})
	runtime.enqueueAsyncJob(func() {
		order = append(order, "detached-tail")
	})

	go func() {
		<-firstStarted
		runtime.enqueueAsyncJob(func() {
			order = append(order, "concurrent")
		})
		close(concurrentEnqueueDone)
		close(releaseFirst)
	}()

	var recovered any
	func() {
		defer func() { recovered = recover() }()
		runtime.RunJobs()
	}()
	if recovered != "first async completion failed" {
		t.Fatalf("RunJobs panic = %#v, want %q", recovered, "first async completion failed")
	}
	select {
	case <-concurrentEnqueueDone:
	case <-time.After(time.Second):
		t.Fatal("concurrent async enqueue did not finish")
	}
	if len(order) != 1 || order[0] != "first" {
		t.Fatalf("jobs executed before panic returned = %v, want [first]", order)
	}

	runtime.RunJobs()
	want := []string{"first", "detached-tail", "concurrent"}
	if len(order) != len(want) {
		t.Fatalf("async job order after recovery = %v, want %v", order, want)
	}
	for i := range want {
		if order[i] != want[i] {
			t.Fatalf("async job order after recovery = %v, want %v", order, want)
		}
	}
}


// TestRuntimeAsyncCompletionPanicPreservesPromisePhaseOrdering verifies an async completion panic preserves the Runtime's
// async-before-Promise phase ordering across a later RunJobs call.
func TestRuntimeAsyncCompletionPanicPreservesPromisePhaseOrdering(t *testing.T) {
	runtime := New()
	var order []string

	runtime.enqueueAsyncJob(func() {
		order = append(order, "async-panic")
		runtime.enqueuePromiseJob(func() {
			order = append(order, "promise-from-async")
		})
		panic("async completion failed")
	})
	runtime.enqueueAsyncJob(func() {
		order = append(order, "async-tail")
	})
	runtime.enqueuePromiseJob(func() {
		order = append(order, "promise-existing")
	})

	var recovered any
	func() {
		defer func() { recovered = recover() }()
		runtime.RunJobs()
	}()
	if recovered != "async completion failed" {
		t.Fatalf("RunJobs panic = %#v, want %q", recovered, "async completion failed")
	}
	if len(order) != 1 || order[0] != "async-panic" {
		t.Fatalf("jobs executed before panic returned = %v, want [async-panic]", order)
	}

	runtime.RunJobs()
	want := []string{
		"async-panic",
		"async-tail",
		"promise-existing",
		"promise-from-async",
	}
	if len(order) != len(want) {
		t.Fatalf("job order after recovery = %v, want %v", order, want)
	}
	for i := range want {
		if order[i] != want[i] {
			t.Fatalf("job order after recovery = %v, want %v", order, want)
		}
	}
}


// TestRuntimePromisePanicPreservesAsyncBeforePromisePhaseOrdering verifies async work queued by a panicking Promise job runs before
// the restored Promise batch tail on the next owner-side drain.
func TestRuntimePromisePanicPreservesAsyncBeforePromisePhaseOrdering(t *testing.T) {
	runtime := New()
	var order []string

	runtime.enqueuePromiseJob(func() {
		order = append(order, "promise-panic")
		runtime.enqueueAsyncJob(func() {
			order = append(order, "async-from-promise")
		})
		panic("promise job failed")
	})
	runtime.enqueuePromiseJob(func() {
		order = append(order, "promise-tail")
	})

	var recovered any
	func() {
		defer func() { recovered = recover() }()
		runtime.RunJobs()
	}()
	if recovered != "promise job failed" {
		t.Fatalf("RunJobs panic = %#v, want %q", recovered, "promise job failed")
	}
	if len(order) != 1 || order[0] != "promise-panic" {
		t.Fatalf("jobs executed before panic returned = %v, want [promise-panic]", order)
	}

	runtime.RunJobs()
	want := []string{"promise-panic", "async-from-promise", "promise-tail"}
	if len(order) != len(want) {
		t.Fatalf("job order after recovery = %v, want %v", order, want)
	}
	for i := range want {
		if order[i] != want[i] {
			t.Fatalf("job order after recovery = %v, want %v", order, want)
		}
	}
}


// TestRuntimePromisePanicRestoresDetachedTailBeforeReentrantEnqueue verifies the detached Promise batch tail stays ahead of work
// enqueued reentrantly by the Promise job that later panics.
func TestRuntimePromisePanicRestoresDetachedTailBeforeReentrantEnqueue(t *testing.T) {
	runtime := New()
	var order []string

	runtime.enqueuePromiseJob(func() {
		order = append(order, "first")
		runtime.enqueuePromiseJob(func() {
			order = append(order, "reentrant")
		})
		panic("first promise job failed")
	})
	runtime.enqueuePromiseJob(func() {
		order = append(order, "detached-tail")
	})

	var recovered any
	func() {
		defer func() { recovered = recover() }()
		runtime.RunJobs()
	}()
	if recovered != "first promise job failed" {
		t.Fatalf("RunJobs panic = %#v, want %q", recovered, "first promise job failed")
	}
	if len(order) != 1 || order[0] != "first" {
		t.Fatalf("jobs executed before panic returned = %v, want [first]", order)
	}

	runtime.RunJobs()
	want := []string{"first", "detached-tail", "reentrant"}
	if len(order) != len(want) {
		t.Fatalf("Promise job order after recovery = %v, want %v", order, want)
	}
	for i := range want {
		if order[i] != want[i] {
			t.Fatalf("Promise job order after recovery = %v, want %v", order, want)
		}
	}
}


// TestRuntimePromisePanicPreservesAsyncAndReentrantPromiseOrder verifies async phase priority and Promise FIFO restoration together
// when a Promise job queues work in both queues before panicking.
func TestRuntimePromisePanicPreservesAsyncAndReentrantPromiseOrder(t *testing.T) {
	runtime := New()
	var order []string

	runtime.enqueuePromiseJob(func() {
		order = append(order, "promise-panic")
		runtime.enqueueAsyncJob(func() {
			order = append(order, "async-from-promise")
		})
		runtime.enqueuePromiseJob(func() {
			order = append(order, "reentrant-promise")
		})
		panic("promise job failed")
	})
	runtime.enqueuePromiseJob(func() {
		order = append(order, "detached-promise-tail")
	})

	var recovered any
	func() {
		defer func() { recovered = recover() }()
		runtime.RunJobs()
	}()
	if recovered != "promise job failed" {
		t.Fatalf("RunJobs panic = %#v, want %q", recovered, "promise job failed")
	}
	if len(order) != 1 || order[0] != "promise-panic" {
		t.Fatalf("jobs executed before panic returned = %v, want [promise-panic]", order)
	}

	runtime.RunJobs()
	want := []string{
		"promise-panic",
		"async-from-promise",
		"detached-promise-tail",
		"reentrant-promise",
	}
	if len(order) != len(want) {
		t.Fatalf("job order after recovery = %v, want %v", order, want)
	}
	for i := range want {
		if order[i] != want[i] {
			t.Fatalf("job order after recovery = %v, want %v", order, want)
		}
	}
}


// TestRuntimeRunJobsDrainsInitialAsyncBatchBeforePromiseJobs verifies async completions enqueued while draining the async batch
// are executed before RunJobs enters the pending Promise phase.
func TestRuntimeRunJobsDrainsInitialAsyncBatchBeforePromiseJobs(t *testing.T) {
	runtime := New()
	var order []string

	runtime.enqueueAsyncJob(func() {
		order = append(order, "async-first")
		runtime.enqueueAsyncJob(func() {
			order = append(order, "async-reentrant")
		})
	})
	runtime.enqueuePromiseJob(func() {
		order = append(order, "promise-first")
		runtime.enqueuePromiseJob(func() {
			order = append(order, "promise-reentrant")
		})
	})

	runtime.RunJobs()

	want := []string{
		"async-first",
		"promise-first",
		"async-reentrant",
		"promise-reentrant",
	}
	if len(order) != len(want) {
		t.Fatalf("job order = %v, want %v", order, want)
	}
	for i := range want {
		if order[i] != want[i] {
			t.Fatalf("job order = %v, want %v", order, want)
		}
	}
}


// TestRuntimeRunJobsFinishesPromiseBatchBeforeAsyncJobsEnqueuedDuringBatch verifies async work queued during a detached Promise batch runs
// after that batch completes, before any later Promise batch is started.
func TestRuntimeRunJobsFinishesPromiseBatchBeforeAsyncJobsEnqueuedDuringBatch(t *testing.T) {
	runtime := New()
	var order []string

	runtime.enqueuePromiseJob(func() {
		order = append(order, "promise-first")
		runtime.enqueueAsyncJob(func() {
			order = append(order, "async-from-promise")
			runtime.enqueuePromiseJob(func() {
				order = append(order, "promise-from-async")
			})
		})
	})
	runtime.enqueuePromiseJob(func() {
		order = append(order, "promise-tail")
	})

	runtime.RunJobs()

	want := []string{
		"promise-first",
		"promise-tail",
		"async-from-promise",
		"promise-from-async",
	}
	if len(order) != len(want) {
		t.Fatalf("job order = %v, want %v", order, want)
	}
	for i := range want {
		if order[i] != want[i] {
			t.Fatalf("job order = %v, want %v", order, want)
		}
	}
}

// TestRuntimeRunJobsPreservesPromiseBatchDuringConcurrentAsyncEnqueue verifies a host goroutine can enqueue async work while
// a detached Promise batch is running without interrupting that batch or reordering the next Promise phase.
func TestRuntimeRunJobsPreservesPromiseBatchDuringConcurrentAsyncEnqueue(t *testing.T) {
	runtime := New()
	var order []string
	promiseStarted := make(chan struct{})
	asyncEnqueued := make(chan struct{})

	go func() {
		<-promiseStarted
		runtime.enqueueAsyncJob(func() {
			order = append(order, "async-from-host")
			runtime.enqueuePromiseJob(func() {
				order = append(order, "promise-from-async")
			})
		})
		close(asyncEnqueued)
	}()

	runtime.enqueuePromiseJob(func() {
		order = append(order, "promise-first")
		runtime.enqueuePromiseJob(func() {
			order = append(order, "promise-reentrant")
		})
		close(promiseStarted)
		select {
		case <-asyncEnqueued:
		case <-time.After(time.Second):
			t.Error("host goroutine did not enqueue async work")
		}
	})
	runtime.enqueuePromiseJob(func() {
		order = append(order, "promise-tail")
	})

	runtime.RunJobs()

	want := []string{
		"promise-first",
		"promise-tail",
		"async-from-host",
		"promise-reentrant",
		"promise-from-async",
	}
	if len(order) != len(want) {
		t.Fatalf("job order = %v, want %v", order, want)
	}
	for i := range want {
		if order[i] != want[i] {
			t.Fatalf("job order = %v, want %v", order, want)
		}
	}
}


// TestRuntimePromisePanicPreservesConcurrentAsyncEnqueueOrder verifies a host
// completion queued during a Promise batch retains async priority after that
// Promise batch panics and its detached tail is restored.
func TestRuntimePromisePanicPreservesConcurrentAsyncEnqueueOrder(t *testing.T) {
	runtime := New()
	promiseStarted := make(chan struct{})
	asyncEnqueued := make(chan struct{})
	var order []string

	go func() {
		<-promiseStarted
		runtime.enqueueAsyncJob(func() {
			order = append(order, "async-from-host")
		})
		close(asyncEnqueued)
	}()

	runtime.enqueuePromiseJob(func() {
		order = append(order, "promise-panic")
		runtime.enqueuePromiseJob(func() {
			order = append(order, "promise-reentrant")
		})
		close(promiseStarted)
		select {
		case <-asyncEnqueued:
		case <-time.After(time.Second):
			t.Error("host goroutine did not enqueue async work")
		}
		panic("promise job failed")
	})
	runtime.enqueuePromiseJob(func() {
		order = append(order, "promise-detached-tail")
	})

	var recovered any
	func() {
		defer func() { recovered = recover() }()
		runtime.RunJobs()
	}()
	if recovered != "promise job failed" {
		t.Fatalf("RunJobs panic = %#v, want %q", recovered, "promise job failed")
	}
	if len(order) != 1 || order[0] != "promise-panic" {
		t.Fatalf("jobs executed before panic returned = %v, want [promise-panic]", order)
	}

	runtime.RunJobs()
	want := []string{
		"promise-panic",
		"async-from-host",
		"promise-detached-tail",
		"promise-reentrant",
	}
	if len(order) != len(want) {
		t.Fatalf("job order after recovery = %v, want %v", order, want)
	}
	for i := range want {
		if order[i] != want[i] {
			t.Fatalf("job order after recovery = %v, want %v", order, want)
		}
	}
}


// TestRuntimeAsyncPanicPreservesConcurrentEnqueueAndPromisePhaseOrder verifies
// a concurrent host enqueue cannot overtake a restored async batch after panic,
// and Promise jobs remain deferred until all pending async completions finish.
func TestRuntimeAsyncPanicPreservesConcurrentEnqueueAndPromisePhaseOrder(t *testing.T) {
	runtime := New()
	firstStarted := make(chan struct{})
	releaseFirst := make(chan struct{})
	concurrentEnqueueDone := make(chan struct{})
	var order []string

	runtime.enqueueAsyncJob(func() {
		order = append(order, "async-panic")
		runtime.enqueuePromiseJob(func() {
			order = append(order, "promise-from-panic")
		})
		close(firstStarted)
		<-releaseFirst
		panic("async completion failed")
	})
	runtime.enqueueAsyncJob(func() {
		order = append(order, "async-detached-tail")
	})
	runtime.enqueuePromiseJob(func() {
		order = append(order, "promise-existing")
	})

	go func() {
		<-firstStarted
		runtime.enqueueAsyncJob(func() {
			order = append(order, "async-from-host")
		})
		close(concurrentEnqueueDone)
		close(releaseFirst)
	}()

	var recovered any
	func() {
		defer func() { recovered = recover() }()
		runtime.RunJobs()
	}()
	if recovered != "async completion failed" {
		t.Fatalf("RunJobs panic = %#v, want %q", recovered, "async completion failed")
	}
	select {
	case <-concurrentEnqueueDone:
	case <-time.After(time.Second):
		t.Fatal("concurrent async enqueue did not finish")
	}
	if len(order) != 1 || order[0] != "async-panic" {
		t.Fatalf("jobs executed before panic returned = %v, want [async-panic]", order)
	}

	runtime.RunJobs()
	want := []string{
		"async-panic",
		"async-detached-tail",
		"async-from-host",
		"promise-existing",
		"promise-from-panic",
	}
	if len(order) != len(want) {
		t.Fatalf("job order after recovery = %v, want %v", order, want)
	}
	for i := range want {
		if order[i] != want[i] {
			t.Fatalf("job order after recovery = %v, want %v", order, want)
		}
	}
}


// TestRuntimeJobQueueNotifierReplacementDuringDetachedAsyncDrain verifies
// replacing the notifier while an async batch is detached routes subsequent
// host enqueues to the replacement notifier without interrupting the batch.
func TestRuntimeJobQueueNotifierReplacementDuringDetachedAsyncDrain(t *testing.T) {
	runtime := New()
	firstStarted := make(chan struct{})
	releaseFirst := make(chan struct{})
	drainDone := make(chan struct{})
	var oldCalls atomic.Int32
	var newCalls atomic.Int32
	var order []string

	runtime.SetJobQueueNotifier(func() { oldCalls.Add(1) })
	runtime.enqueueAsyncJob(func() {
		order = append(order, "detached-first")
		close(firstStarted)
		<-releaseFirst
	})
	runtime.enqueueAsyncJob(func() {
		order = append(order, "detached-tail")
	})

	go func() {
		runtime.RunJobs()
		close(drainDone)
	}()
	select {
	case <-firstStarted:
	case <-time.After(time.Second):
		close(releaseFirst)
		t.Fatal("first detached async job did not start")
	}

	runtime.SetJobQueueNotifier(func() { newCalls.Add(1) })
	runtime.enqueueAsyncJob(func() {
		order = append(order, "after-replacement")
	})
	if got := newCalls.Load(); got != 1 {
		close(releaseFirst)
		t.Fatalf("replacement notifier calls after enqueue = %d, want 1", got)
	}
	if got := oldCalls.Load(); got != 2 {
		close(releaseFirst)
		t.Fatalf("old notifier calls = %d, want 2", got)
	}

	close(releaseFirst)
	select {
	case <-drainDone:
	case <-time.After(time.Second):
		t.Fatal("RunJobs did not finish after releasing detached batch")
	}

	want := []string{"detached-first", "detached-tail", "after-replacement"}
	if len(order) != len(want) {
		t.Fatalf("job order = %v, want %v", order, want)
	}
	for i := range want {
		if order[i] != want[i] {
			t.Fatalf("job order = %v, want %v", order, want)
		}
	}
	if got := newCalls.Load(); got != 1 {
		t.Fatalf("replacement notifier calls = %d, want 1", got)
	}
}


// TestRuntimeJobQueueNotifierReplacementDuringDetachedDrainWithInflightCallback
// verifies an old callback already captured by a producer cannot interfere
// with notifier replacement while the owner drains a detached async batch.
func TestRuntimeJobQueueNotifierReplacementDuringDetachedDrainWithInflightCallback(t *testing.T) {
	runtime := New()
	oldCallbackStarted := make(chan struct{})
	releaseOldCallback := make(chan struct{})
	oldEnqueueDone := make(chan any, 1)
	var oldCalls atomic.Int32
	var newCalls atomic.Int32
	var jobsRun atomic.Int32

	runtime.SetJobQueueNotifier(func() {
		oldCalls.Add(1)
		close(oldCallbackStarted)
		<-releaseOldCallback
	})
	go func() {
		var recovered any
		func() {
			defer func() { recovered = recover() }()
			runtime.enqueueAsyncJob(func() { jobsRun.Add(1) })
		}()
		oldEnqueueDone <- recovered
	}()

	select {
	case <-oldCallbackStarted:
	case <-time.After(time.Second):
		close(releaseOldCallback)
		t.Fatal("old notifier callback did not start")
	}

	// The owner detaches and executes the queued job while the producer's
	// previously captured notifier callback remains blocked.
	runtime.RunJobs()
	if got := jobsRun.Load(); got != 1 {
		close(releaseOldCallback)
		t.Fatalf("jobs executed by detached drain = %d, want 1", got)
	}

	runtime.SetJobQueueNotifier(func() { newCalls.Add(1) })
	runtime.enqueueAsyncJob(func() { jobsRun.Add(1) })
	if got := newCalls.Load(); got != 1 {
		close(releaseOldCallback)
		t.Fatalf("replacement notifier calls after enqueue = %d, want 1", got)
	}

	close(releaseOldCallback)
	select {
	case recovered := <-oldEnqueueDone:
		if recovered != nil {
			t.Fatalf("old enqueue callback panic = %v, want nil", recovered)
		}
	case <-time.After(time.Second):
		t.Fatal("in-flight old notifier callback did not return")
	}

	runtime.RunJobs()
	if got := jobsRun.Load(); got != 2 {
		t.Fatalf("total executed async jobs = %d, want 2", got)
	}
	if got := oldCalls.Load(); got != 1 {
		t.Fatalf("old notifier calls = %d, want 1", got)
	}
	if got := newCalls.Load(); got != 1 {
		t.Fatalf("replacement notifier calls = %d, want 1", got)
	}
}


// TestRuntimeJobQueueNotifierRegistrationPanicAfterConcurrentDrainPreservesReplacement
// verifies a registration callback captured for pending work may panic after the
// owner drains that work, without disturbing a newer notifier registration.
func TestRuntimeJobQueueNotifierRegistrationPanicAfterConcurrentDrainPreservesReplacement(t *testing.T) {
	runtime := New()
	callbackStarted := make(chan struct{})
	releaseCallback := make(chan struct{})
	registrationDone := make(chan any, 1)
	var oldCalls atomic.Int32
	var newCalls atomic.Int32
	var jobsRun atomic.Int32

	runtime.enqueueAsyncJob(func() { jobsRun.Add(1) })
	go func() {
		var recovered any
		func() {
			defer func() { recovered = recover() }()
			runtime.SetJobQueueNotifier(func() {
				oldCalls.Add(1)
				close(callbackStarted)
				<-releaseCallback
				panic("stale registration callback failed")
			})
		}()
		registrationDone <- recovered
	}()

	select {
	case <-callbackStarted:
	case <-time.After(time.Second):
		close(releaseCallback)
		t.Fatal("registration notifier callback did not start")
	}

	// The pending work can be drained while the registration callback is
	// still executing outside asyncJobsMu.
	runtime.RunJobs()
	if got := jobsRun.Load(); got != 1 {
		close(releaseCallback)
		t.Fatalf("initial async jobs executed = %d, want 1", got)
	}

	runtime.SetJobQueueNotifier(func() { newCalls.Add(1) })
	runtime.enqueueAsyncJob(func() { jobsRun.Add(1) })
	if got := newCalls.Load(); got != 1 {
		close(releaseCallback)
		t.Fatalf("replacement notifier calls after enqueue = %d, want 1", got)
	}

	close(releaseCallback)
	select {
	case recovered := <-registrationDone:
		if recovered != "stale registration callback failed" {
			t.Fatalf("old registration callback panic = %v, want %q", recovered, "stale registration callback failed")
		}
	case <-time.After(time.Second):
		t.Fatal("registration callback did not return after release")
	}

	runtime.enqueueAsyncJob(func() { jobsRun.Add(1) })
	if got := newCalls.Load(); got != 2 {
		t.Fatalf("replacement notifier calls after stale panic = %d, want 2", got)
	}
	runtime.SetJobQueueNotifier(nil)
	runtime.RunJobs()
	if got := jobsRun.Load(); got != 3 {
		t.Fatalf("total executed async jobs = %d, want 3", got)
	}
	if got := oldCalls.Load(); got != 1 {
		t.Fatalf("old registration notifier calls = %d, want 1", got)
	}
}

// TestRuntimeJobQueueNotifierClearDuringInflightRegistrationPreservesPendingWork
// verifies clearing a notifier does not cancel an already captured registration
// callback and that work queued afterward is announced by the next registration.
func TestRuntimeJobQueueNotifierClearDuringInflightRegistrationPreservesPendingWork(t *testing.T) {
	runtime := New()
	callbackStarted := make(chan struct{})
	releaseCallback := make(chan struct{})
	registrationDone := make(chan struct{})
	var oldCalls atomic.Int32
	var newCalls atomic.Int32
	var jobsRun atomic.Int32

	runtime.enqueueAsyncJob(func() { jobsRun.Add(1) })
	go func() {
		runtime.SetJobQueueNotifier(func() {
			oldCalls.Add(1)
			close(callbackStarted)
			<-releaseCallback
		})
		close(registrationDone)
	}()

	select {
	case <-callbackStarted:
	case <-time.After(time.Second):
		close(releaseCallback)
		t.Fatal("registration notifier callback did not start")
	}

	// Clearing only changes future callback snapshots; the captured callback
	// remains in flight while newly queued jobs accumulate without notification.
	runtime.SetJobQueueNotifier(nil)
	runtime.enqueueAsyncJob(func() { jobsRun.Add(1) })
	if got := oldCalls.Load(); got != 1 {
		t.Fatalf("old notifier calls after clear and enqueue = %d, want 1", got)
	}
	if got := jobsRun.Load(); got != 0 {
		t.Fatalf("jobs executed before owner drain = %d, want 0", got)
	}

	// Registering a new callback observes all still-pending work exactly once.
	runtime.SetJobQueueNotifier(func() { newCalls.Add(1) })
	if got := newCalls.Load(); got != 1 {
		t.Fatalf("new notifier registration calls = %d, want 1", got)
	}

	close(releaseCallback)
	select {
	case <-registrationDone:
	case <-time.After(time.Second):
		t.Fatal("old registration callback did not return after release")
	}
	runtime.enqueueAsyncJob(func() { jobsRun.Add(1) })
	if got := newCalls.Load(); got != 2 {
		t.Fatalf("new notifier calls after subsequent enqueue = %d, want 2", got)
	}

	runtime.SetJobQueueNotifier(nil)
	runtime.RunJobs()
	if got := jobsRun.Load(); got != 3 {
		t.Fatalf("executed async jobs = %d, want 3", got)
	}
	if got := oldCalls.Load(); got != 1 {
		t.Fatalf("old notifier calls = %d, want 1", got)
	}
}

// TestRuntimeJobQueueNotifierReregisterSurvivesClearedCallbackPanic verifies
// a callback captured before clearing cannot disrupt a later registration.
func TestRuntimeJobQueueNotifierReregisterSurvivesClearedCallbackPanic(t *testing.T) {
	runtime := New()
	callbackStarted := make(chan struct{})
	releaseCallback := make(chan struct{})
	registrationDone := make(chan any, 1)
	var oldCalls atomic.Int32
	var newCalls atomic.Int32
	var jobsRun atomic.Int32

	runtime.enqueueAsyncJob(func() { jobsRun.Add(1) })
	go func() {
		var recovered any
		func() {
			defer func() { recovered = recover() }()
			runtime.SetJobQueueNotifier(func() {
				oldCalls.Add(1)
				close(callbackStarted)
				<-releaseCallback
				panic("cleared notifier callback panic")
			})
		}()
		registrationDone <- recovered
	}()

	select {
	case <-callbackStarted:
	case <-time.After(time.Second):
		close(releaseCallback)
		t.Fatal("old registration callback did not start")
	}

	runtime.SetJobQueueNotifier(nil)
	runtime.enqueueAsyncJob(func() { jobsRun.Add(1) })
	runtime.SetJobQueueNotifier(func() { newCalls.Add(1) })
	if got := newCalls.Load(); got != 1 {
		close(releaseCallback)
		t.Fatalf("replacement notifier registration calls = %d, want 1", got)
	}

	close(releaseCallback)
	select {
	case recovered := <-registrationDone:
		if recovered != "cleared notifier callback panic" {
			t.Fatalf("old callback panic = %v, want %q", recovered, "cleared notifier callback panic")
		}
	case <-time.After(time.Second):
		t.Fatal("old registration callback did not return after release")
	}

	runtime.enqueueAsyncJob(func() { jobsRun.Add(1) })
	if got := newCalls.Load(); got != 2 {
		t.Fatalf("replacement notifier calls after stale panic = %d, want 2", got)
	}
	runtime.SetJobQueueNotifier(nil)
	runtime.RunJobs()
	if got := jobsRun.Load(); got != 3 {
		t.Fatalf("executed async jobs = %d, want 3", got)
	}
	if got := oldCalls.Load(); got != 1 {
		t.Fatalf("old notifier calls = %d, want 1", got)
	}
}

func TestRuntimeRunJobsReentrantAsyncDrainPreservesDetachedBatch(t *testing.T) {
	runtime := New()
	var order []string

	runtime.enqueueAsyncJob(func() {
		order = append(order, "async-first")
		runtime.enqueueAsyncJob(func() {
			order = append(order, "async-reentrant")
		})
		runtime.enqueuePromiseJob(func() {
			order = append(order, "promise-from-async")
		})
		// A nested drain must not run work queued after the outer async batch
		// was detached; the outer drain remains responsible for phase order.
		runtime.RunJobs()
	})
	runtime.enqueueAsyncJob(func() {
		order = append(order, "async-detached-tail")
	})

	runtime.RunJobs()

	want := []string{
		"async-first",
		"async-detached-tail",
		"promise-from-async",
		"async-reentrant",
	}
	if len(order) != len(want) {
		t.Fatalf("job order = %v, want %v", order, want)
	}
	for i := range want {
		if order[i] != want[i] {
			t.Fatalf("job order = %v, want %v", order, want)
		}
	}
}

func TestRuntimeRunJobsReentrantPromiseDrainPreservesDetachedBatch(t *testing.T) {
	runtime := New()
	var order []string

	runtime.enqueuePromiseJob(func() {
		order = append(order, "promise-first")
		runtime.enqueueAsyncJob(func() {
			order = append(order, "async-from-promise")
		})
		runtime.enqueuePromiseJob(func() {
			order = append(order, "promise-reentrant")
		})
		// The detached Promise tail must finish before a nested drain can
		// observe newly queued async or Promise work.
		runtime.RunJobs()
	})
	runtime.enqueuePromiseJob(func() {
		order = append(order, "promise-detached-tail")
	})

	runtime.RunJobs()

	want := []string{
		"promise-first",
		"promise-detached-tail",
		"async-from-promise",
		"promise-reentrant",
	}
	if len(order) != len(want) {
		t.Fatalf("job order = %v, want %v", order, want)
	}
	for i := range want {
		if order[i] != want[i] {
			t.Fatalf("job order = %v, want %v", order, want)
		}
	}
}

// TestRuntimeAsyncCompletionPanicDoesNotRunNestedDrain verifies a reentrant
// RunJobs call from a panicking async completion cannot overtake the detached
// async batch or run work queued by the active completion.
func TestRuntimeAsyncCompletionPanicDoesNotRunNestedDrain(t *testing.T) {
	runtime := New()
	var order []string

	runtime.enqueueAsyncJob(func() {
		order = append(order, "async-panics")
		runtime.enqueueAsyncJob(func() {
			order = append(order, "async-reentrant")
		})
		runtime.enqueuePromiseJob(func() {
			order = append(order, "promise-reentrant")
		})
		runtime.RunJobs()
		panic("async completion panic")
	})
	runtime.enqueueAsyncJob(func() {
		order = append(order, "async-tail")
	})
	runtime.enqueuePromiseJob(func() {
		order = append(order, "promise-existing")
	})

	var recovered any
	func() {
		defer func() { recovered = recover() }()
		runtime.RunJobs()
	}()
	if recovered != "async completion panic" {
		t.Fatalf("RunJobs panic = %#v, want %q", recovered, "async completion panic")
	}
	if len(order) != 1 || order[0] != "async-panics" {
		t.Fatalf("jobs executed before panic returned = %v, want [async-panics]", order)
	}

	runtime.RunJobs()
	want := []string{
		"async-panics",
		"async-tail",
		"async-reentrant",
		"promise-existing",
		"promise-reentrant",
	}
	if len(order) != len(want) {
		t.Fatalf("job order after recovery = %v, want %v", order, want)
	}
	for i := range want {
		if order[i] != want[i] {
			t.Fatalf("job order after recovery = %v, want %v", order, want)
		}
	}

	value, err := runtime.RunString("6 * 7")
	if err != nil {
		t.Fatalf("Runtime was not reusable after async completion panic: %v", err)
	}
	if got := value.Export(); got != int64(42) && got != 42 {
		t.Fatalf("post-panic result = %#v, want 42", got)
	}
}

func TestRuntimeAsyncAndPromiseJobPanicNilPreserveDetachedTails(t *testing.T) {
	t.Run("async completion", func(t *testing.T) {
		runtime := New()
		var order []string
		runtime.enqueueAsyncJob(func() {
			order = append(order, "async-panics")
			panic(nil)
		})
		runtime.enqueueAsyncJob(func() {
			order = append(order, "async-tail")
		})

		var recovered any
		func() {
			defer func() { recovered = recover() }()
			runtime.RunJobs()
		}()
		if recovered == nil {
			t.Fatal("RunJobs did not propagate panic(nil) from async completion")
		}
		if len(order) != 1 || order[0] != "async-panics" {
			t.Fatalf("jobs executed before panic returned = %v, want [async-panics]", order)
		}

		runtime.RunJobs()
		if len(order) != 2 || order[1] != "async-tail" {
			t.Fatalf("async jobs after panic recovery = %v, want [async-panics async-tail]", order)
		}
	})

	t.Run("Promise job", func(t *testing.T) {
		runtime := New()
		var order []string
		runtime.enqueuePromiseJob(func() {
			order = append(order, "promise-panics")
			panic(nil)
		})
		runtime.enqueuePromiseJob(func() {
			order = append(order, "promise-tail")
		})

		var recovered any
		func() {
			defer func() { recovered = recover() }()
			runtime.RunJobs()
		}()
		if recovered == nil {
			t.Fatal("RunJobs did not propagate panic(nil) from Promise job")
		}
		if len(order) != 1 || order[0] != "promise-panics" {
			t.Fatalf("jobs executed before panic returned = %v, want [promise-panics]", order)
		}

		runtime.RunJobs()
		if len(order) != 2 || order[1] != "promise-tail" {
			t.Fatalf("Promise jobs after panic recovery = %v, want [promise-panics promise-tail]", order)
		}
	})
}

func TestRuntimeAsyncPanicNilRestoresDetachedTailBeforeConcurrentEnqueue(t *testing.T) {
	runtime := New()
	firstStarted := make(chan struct{})
	releaseFirst := make(chan struct{})
	concurrentEnqueueDone := make(chan struct{})
	var order []string

	runtime.enqueueAsyncJob(func() {
		order = append(order, "first")
		close(firstStarted)
		<-releaseFirst
		panic(nil)
	})
	runtime.enqueueAsyncJob(func() {
		order = append(order, "detached-tail")
	})

	go func() {
		<-firstStarted
		runtime.enqueueAsyncJob(func() {
			order = append(order, "concurrent")
		})
		close(concurrentEnqueueDone)
		close(releaseFirst)
	}()

	var recovered any
	func() {
		defer func() { recovered = recover() }()
		runtime.RunJobs()
	}()
	if recovered == nil {
		t.Fatal("RunJobs did not propagate panic(nil) from async completion")
	}
	select {
	case <-concurrentEnqueueDone:
	case <-time.After(time.Second):
		t.Fatal("concurrent async enqueue did not finish")
	}
	if len(order) != 1 || order[0] != "first" {
		t.Fatalf("jobs executed before panic returned = %v, want [first]", order)
	}

	runtime.RunJobs()
	want := []string{"first", "detached-tail", "concurrent"}
	if len(order) != len(want) {
		t.Fatalf("async job order after panic(nil) recovery = %v, want %v", order, want)
	}
	for i := range want {
		if order[i] != want[i] {
			t.Fatalf("async job order after panic(nil) recovery = %v, want %v", order, want)
		}
	}
}

func TestRuntimePromisePanicNilPreservesConcurrentAsyncEnqueueOrder(t *testing.T) {
	runtime := New()
	promiseStarted := make(chan struct{})
	asyncEnqueued := make(chan struct{})
	var order []string

	go func() {
		<-promiseStarted
		runtime.enqueueAsyncJob(func() {
			order = append(order, "async-from-host")
		})
		close(asyncEnqueued)
	}()

	runtime.enqueuePromiseJob(func() {
		order = append(order, "promise-panic")
		runtime.enqueuePromiseJob(func() {
			order = append(order, "promise-reentrant")
		})
		close(promiseStarted)
		select {
		case <-asyncEnqueued:
		case <-time.After(time.Second):
			t.Error("host goroutine did not enqueue async work")
		}
		panic(nil)
	})
	runtime.enqueuePromiseJob(func() {
		order = append(order, "promise-detached-tail")
	})

	var recovered any
	func() {
		defer func() { recovered = recover() }()
		runtime.RunJobs()
	}()
	if recovered == nil {
		t.Fatal("RunJobs did not propagate panic(nil) from Promise job")
	}
	if len(order) != 1 || order[0] != "promise-panic" {
		t.Fatalf("jobs executed before panic returned = %v, want [promise-panic]", order)
	}

	runtime.RunJobs()
	want := []string{"promise-panic", "async-from-host", "promise-detached-tail", "promise-reentrant"}
	if len(order) != len(want) {
		t.Fatalf("job order after panic(nil) recovery = %v, want %v", order, want)
	}
	for i := range want {
		if order[i] != want[i] {
			t.Fatalf("job order after panic(nil) recovery = %v, want %v", order, want)
		}
	}
}

func TestRuntimeAsyncPanicNilPreservesConcurrentEnqueueAndPromisePhaseOrder(t *testing.T) {
	runtime := New()
	firstStarted := make(chan struct{})
	releaseFirst := make(chan struct{})
	concurrentEnqueueDone := make(chan struct{})
	var order []string

	runtime.enqueueAsyncJob(func() {
		order = append(order, "async-panic")
		runtime.enqueuePromiseJob(func() {
			order = append(order, "promise-from-panic")
		})
		close(firstStarted)
		<-releaseFirst
		panic(nil)
	})
	runtime.enqueueAsyncJob(func() {
		order = append(order, "async-detached-tail")
	})
	runtime.enqueuePromiseJob(func() {
		order = append(order, "promise-existing")
	})

	go func() {
		<-firstStarted
		runtime.enqueueAsyncJob(func() {
			order = append(order, "async-from-host")
		})
		close(concurrentEnqueueDone)
		close(releaseFirst)
	}()

	var recovered any
	func() {
		defer func() { recovered = recover() }()
		runtime.RunJobs()
	}()
	if recovered == nil {
		t.Fatal("RunJobs did not propagate panic(nil) from async completion")
	}
	select {
	case <-concurrentEnqueueDone:
	case <-time.After(time.Second):
		t.Fatal("concurrent async enqueue did not finish")
	}
	if len(order) != 1 || order[0] != "async-panic" {
		t.Fatalf("jobs executed before panic returned = %v, want [async-panic]", order)
	}

	runtime.RunJobs()
	want := []string{
		"async-panic",
		"async-detached-tail",
		"async-from-host",
		"promise-existing",
		"promise-from-panic",
	}
	if len(order) != len(want) {
		t.Fatalf("job order after panic(nil) recovery = %v, want %v", order, want)
	}
	for i := range want {
		if order[i] != want[i] {
			t.Fatalf("job order after panic(nil) recovery = %v, want %v", order, want)
		}
	}
}

func TestRuntimeAsyncPanicNilDoesNotRunNestedDrain(t *testing.T) {
	runtime := New()
	var order []string

	runtime.enqueueAsyncJob(func() {
		order = append(order, "async-panics")
		runtime.enqueueAsyncJob(func() {
			order = append(order, "async-reentrant")
		})
		runtime.enqueuePromiseJob(func() {
			order = append(order, "promise-reentrant")
		})
		runtime.RunJobs()
		panic(nil)
	})
	runtime.enqueueAsyncJob(func() {
		order = append(order, "async-tail")
	})
	runtime.enqueuePromiseJob(func() {
		order = append(order, "promise-existing")
	})

	var recovered any
	func() {
		defer func() { recovered = recover() }()
		runtime.RunJobs()
	}()
	if recovered == nil {
		t.Fatal("RunJobs did not propagate panic(nil) from async completion")
	}
	if len(order) != 1 || order[0] != "async-panics" {
		t.Fatalf("jobs executed before panic returned = %v, want [async-panics]", order)
	}

	runtime.RunJobs()
	want := []string{"async-panics", "async-tail", "async-reentrant", "promise-existing", "promise-reentrant"}
	if len(order) != len(want) {
		t.Fatalf("job order after panic(nil) recovery = %v, want %v", order, want)
	}
	for i := range want {
		if order[i] != want[i] {
			t.Fatalf("job order after panic(nil) recovery = %v, want %v", order, want)
		}
	}

	value, err := runtime.RunString("6 * 7")
	if err != nil {
		t.Fatalf("Runtime was not reusable after panic(nil): %v", err)
	}
	if got := value.Export(); got != int64(42) && got != 42 {
		t.Fatalf("post-panic result = %#v, want 42", got)
	}
}

func TestRuntimePromisePanicNilDoesNotRunNestedDrain(t *testing.T) {
	runtime := New()
	var order []string

	runtime.enqueuePromiseJob(func() {
		order = append(order, "promise-panics")
		runtime.enqueueAsyncJob(func() {
			order = append(order, "async-from-promise")
		})
		runtime.enqueuePromiseJob(func() {
			order = append(order, "promise-reentrant")
		})
		runtime.RunJobs()
		panic(nil)
	})
	runtime.enqueuePromiseJob(func() {
		order = append(order, "promise-detached-tail")
	})

	var recovered any
	func() {
		defer func() { recovered = recover() }()
		runtime.RunJobs()
	}()
	if recovered == nil {
		t.Fatal("RunJobs did not propagate panic(nil) from Promise job")
	}
	if len(order) != 1 || order[0] != "promise-panics" {
		t.Fatalf("jobs executed before panic returned = %v, want [promise-panics]", order)
	}

	runtime.RunJobs()
	want := []string{"promise-panics", "async-from-promise", "promise-detached-tail", "promise-reentrant"}
	if len(order) != len(want) {
		t.Fatalf("job order after panic(nil) recovery = %v, want %v", order, want)
	}
	for i := range want {
		if order[i] != want[i] {
			t.Fatalf("job order after panic(nil) recovery = %v, want %v", order, want)
		}
	}

	value, err := runtime.RunString("6 * 7")
	if err != nil {
		t.Fatalf("Runtime was not reusable after panic(nil): %v", err)
	}
	if got := value.Export(); got != int64(42) && got != 42 {
		t.Fatalf("post-panic result = %#v, want 42", got)
	}
}

func TestRuntimePromisePanicNilNestedDrainPreservesConcurrentAsyncOrder(t *testing.T) {
	runtime := New()
	promiseStarted := make(chan struct{})
	concurrentEnqueueDone := make(chan struct{})
	var order []string

	go func() {
		<-promiseStarted
		runtime.enqueueAsyncJob(func() {
			order = append(order, "async-from-host")
		})
		close(concurrentEnqueueDone)
	}()

	runtime.enqueuePromiseJob(func() {
		order = append(order, "promise-panics")
		runtime.enqueueAsyncJob(func() {
			order = append(order, "async-from-promise")
		})
		runtime.enqueuePromiseJob(func() {
			order = append(order, "promise-reentrant")
		})
		close(promiseStarted)
		runtime.RunJobs()
		select {
		case <-concurrentEnqueueDone:
		case <-time.After(time.Second):
			t.Error("host goroutine did not enqueue async work")
		}
		panic(nil)
	})
	runtime.enqueuePromiseJob(func() {
		order = append(order, "promise-detached-tail")
	})

	var recovered any
	func() {
		defer func() { recovered = recover() }()
		runtime.RunJobs()
	}()
	if recovered == nil {
		t.Fatal("RunJobs did not propagate panic(nil) from Promise job")
	}
	if len(order) != 1 || order[0] != "promise-panics" {
		t.Fatalf("jobs executed before panic returned = %v, want [promise-panics]", order)
	}

	runtime.RunJobs()
	want := []string{
		"promise-panics",
		"async-from-promise",
		"async-from-host",
		"promise-detached-tail",
		"promise-reentrant",
	}
	if len(order) != len(want) {
		t.Fatalf("job order after panic(nil) recovery = %v, want %v", order, want)
	}
	for i := range want {
		if order[i] != want[i] {
			t.Fatalf("job order after panic(nil) recovery = %v, want %v", order, want)
		}
	}
}
