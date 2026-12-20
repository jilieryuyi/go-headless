package goja

import (
	"reflect"
	"strings"
	"testing"
)

func TestParseTest262Frontmatter(t *testing.T) {
	source := `// Copyright notice
/*---
description: Promise.resolve delegates to foreign thenable
esid: sec-promise.resolve
includes: [promiseHelper.js, assert.js]
flags: [async]
features:
  - Promise
  - Symbol
negative:
  phase: runtime
  type: TypeError
---*/
assert.sameValue(1, 1);
`
	metadata, body, err := parseTest262Frontmatter(source)
	if err != nil {
		t.Fatal(err)
	}
	if metadata.Description != "Promise.resolve delegates to foreign thenable" {
		t.Fatalf("unexpected description: %q", metadata.Description)
	}
	if !reflect.DeepEqual(metadata.Includes, []string{"promiseHelper.js", "assert.js"}) {
		t.Fatalf("unexpected includes: %#v", metadata.Includes)
	}
	if !reflect.DeepEqual(metadata.Flags, []string{"async"}) {
		t.Fatalf("unexpected flags: %#v", metadata.Flags)
	}
	if !reflect.DeepEqual(metadata.Features, []string{"Promise", "Symbol"}) {
		t.Fatalf("unexpected features: %#v", metadata.Features)
	}
	if metadata.Negative == nil || metadata.Negative.Phase != "runtime" || metadata.Negative.Type != "TypeError" {
		t.Fatalf("unexpected negative metadata: %#v", metadata.Negative)
	}
	if !strings.Contains(body, "assert.sameValue(1, 1);") {
		t.Fatalf("JavaScript body was not preserved: %q", body)
	}
}

func TestParseTest262FrontmatterRejectsMissingAndIncompleteMetadata(t *testing.T) {
	for name, source := range map[string]string{
		"missing": "assert.sameValue(1, 1);",
		"unclosed": "/*---\nflags: [onlyStrict]\n",
		"incomplete-negative": "/*---\nnegative:\n  phase: parse\n---*/\n",
	} {
		t.Run(name, func(t *testing.T) {
			if _, _, err := parseTest262Frontmatter(source); err == nil {
				t.Fatal("expected metadata parsing error")
			}
		})
	}
}

func TestClassifyTest262Capabilities(t *testing.T) {
	metadata := test262Metadata{
		Features: []string{"Promise", "Temporal"},
		Flags: []string{"onlyStrict", "async"},
		Includes: []string{"assert.js"},
		Negative: &test262Negative{Phase: "runtime", Type: "TypeError"},
	}
	capabilities := test262Capabilities{
		Features: map[string]bool{"Promise": true},
		Flags: map[string]bool{"onlyStrict": true},
		Includes: map[string]bool{},
	}
	got := classifyTest262(metadata, capabilities)
	wantReasons := []string{
		"unsupported feature: Temporal",
		"unsupported flag: async",
		"unsupported include: assert.js",
	}
	if got.Supported || !reflect.DeepEqual(got.Reasons, wantReasons) {
		t.Fatalf("unexpected classification: %#v", got)
	}
}

func TestClassifyTest262SupportedRequirements(t *testing.T) {
	metadata := test262Metadata{
		Features: []string{"Promise"},
		Flags: []string{"noStrict"},
		Includes: []string{"assert.js"},
		Negative: &test262Negative{Phase: "parse", Type: "SyntaxError"},
	}
	capabilities := test262Capabilities{
		Features: map[string]bool{"Promise": true},
		Flags: map[string]bool{"noStrict": true},
		Includes: map[string]bool{"assert.js": true},
	}
	got := classifyTest262(metadata, capabilities)
	if !got.Supported || len(got.Reasons) != 0 {
		t.Fatalf("unexpected classification: %#v", got)
	}
}

func TestClassifyTest262RejectsUnknownNegativePhase(t *testing.T) {
	got := classifyTest262(test262Metadata{
		Negative: &test262Negative{Phase: "early", Type: "SyntaxError"},
	}, test262Capabilities{})
	if got.Supported || !reflect.DeepEqual(got.Reasons, []string{"unsupported negative phase: early"}) {
		t.Fatalf("unexpected classification: %#v", got)
	}
}
