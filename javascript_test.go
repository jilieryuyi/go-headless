package goheadless

import (
	"strings"
	"testing"

	"github.com/jilieryuyi/go-headless/js"
)

// Stage 835: a bridge must only resolve host objects it created itself.
func TestJSDOMBridgeRejectsForeignAndPlainObjects(t *testing.T) {
	document, err := parseDocument(strings.NewReader(`<html><body><p id="target">value</p></body></html>`))
	if err != nil { t.Fatal(err) }

	runtime := js.New()
	bridge := newJSDOMBridge(runtime, document)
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
