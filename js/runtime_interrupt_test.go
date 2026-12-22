package headlessjs

import (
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
	started := make(chan struct{})
	if err := runtime.Set("signalStarted", func() { close(started) }); err != nil {
		t.Fatalf("set startup signal: %v", err)
	}
	result := make(chan error, 1)
	go func() {
		_, err := runtime.RunString(`globalThis.interruptionWasCaught = false;\n\t\ttry {
			signalStarted();
			for (;;) {}
		} catch (err) {
			globalThis.interruptionWasCaught = true;
		}`)
		result <- err
	}()

	select {
	case <-started:
	case <-time.After(2 * time.Second):
		t.Fatal("JavaScript did not reach the interruption point")
	}
	runtime.Interrupt("uncatchable cancellation")

	select {
	case err := <-result:
		interrupted, ok := err.(*InterruptedError)
		if !ok {
			t.Fatalf("RunString error = %T (%v), want *InterruptedError", err, err)
		}
		if interrupted.Value() != "uncatchable cancellation" {
			t.Fatalf("interruption value = %#v, want cancellation reason", interrupted.Value())
		}
	case <-time.After(2 * time.Second):
		t.Fatal("RunString did not escape JavaScript try/catch after interruption")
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
