package goja

import "testing"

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
