package goja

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

	value, err := runtime.RunString("waitAsyncResult")
	if err != nil {
		t.Fatalf("read waitAsync result: %v", err)
	}
	if got := value.Export(); got != "timed-out" {
		t.Fatalf("waitAsync result = %#v, want timed-out", got)
	}
}
