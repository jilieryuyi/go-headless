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
		Negative: &test262Negative{Phase: "linking", Type: "SyntaxError"},
	}, test262Capabilities{})
	if got.Supported || !reflect.DeepEqual(got.Reasons, []string{"unsupported negative phase: linking"}) {
		t.Fatalf("unexpected classification: %#v", got)
	}
}

func TestParseTest262FrontmatterUsesYAMLScalarAndSequenceRules(t *testing.T) {
	source := `/*---
description: |
  Preserve a multiline description.
  Keep punctuation: commas, colons, and # markers.
features: [Promise, "Intl,Segmenter"]
flags:
  - onlyStrict
  - noStrict
includes: ["assert.js", 'sta.js']
negative: {phase: runtime, type: TypeError}
esid: sec-promise.resolve
---*/
const result = Promise.resolve(1);
`
	metadata, body, err := parseTest262Frontmatter(source)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(metadata.Description, "multiline description.") ||
		!strings.Contains(metadata.Description, "commas, colons, and # markers.") {
		t.Fatalf("multiline YAML description was not preserved: %q", metadata.Description)
	}
	if !reflect.DeepEqual(metadata.Features, []string{"Promise", "Intl,Segmenter"}) {
		t.Fatalf("quoted comma in flow sequence was split: %#v", metadata.Features)
	}
	if !reflect.DeepEqual(metadata.Flags, []string{"onlyStrict", "noStrict"}) {
		t.Fatalf("block sequence was not decoded: %#v", metadata.Flags)
	}
	if !reflect.DeepEqual(metadata.Includes, []string{"assert.js", "sta.js"}) {
		t.Fatalf("quoted include sequence was not decoded: %#v", metadata.Includes)
	}
	if metadata.Negative == nil || metadata.Negative.Phase != "runtime" || metadata.Negative.Type != "TypeError" {
		t.Fatalf("inline negative mapping was not decoded: %#v", metadata.Negative)
	}
	if body != "const result = Promise.resolve(1);\n" {
		t.Fatalf("JavaScript body changed: %q", body)
	}
}

func TestParseTest262FrontmatterRemovesOnlyDelimiterLineEnding(t *testing.T) {
	for name, suffix := range map[string]string{
		"LF": "\nfirst();\n\nsecond();",
		"CRLF": "\r\nfirst();\r\n\r\nsecond();",
		"no delimiter newline": "first();",
	} {
		t.Run(name, func(t *testing.T) {
			source := "/*---\nflags: []\n---*/" + suffix
			_, body, err := parseTest262Frontmatter(source)
			if err != nil { t.Fatal(err) }
			want := strings.TrimPrefix(strings.TrimPrefix(suffix, "\r\n"), "\n")
			if suffix == "first();" { want = suffix }
			if body != want { t.Fatalf("body = %q, want %q", body, want) }
		})
	}
}

func TestParseTest262FrontmatterRejectsInvalidYAMLFieldTypes(t *testing.T) {
	for name, source := range map[string]string{
		"features-not-sequence": "/*---\nfeatures: true\n---*/\n",
		"negative-not-mapping":  "/*---\nnegative: runtime\n---*/\n",
		"malformed-yaml":        "/*---\nfeatures: [Promise\n---*/\n",
	} {
		t.Run(name, func(t *testing.T) {
			if _, _, err := parseTest262Frontmatter(source); err == nil {
				t.Fatal("expected YAML decoding error")
			}
		})
	}
}


func TestClassifyTest262MatchesExecutorUnsupportedBoundaries(t *testing.T) {
	tests := []struct {
		name     string
		metadata test262Metadata
		caps     test262Capabilities
		want     string
	}{
		{
			name: "resolution negative",
			metadata: test262Metadata{Negative: &test262Negative{Phase: "resolution", Type: "SyntaxError"}},
			want: "unsupported negative phase: resolution",
		},
		{
			name: "async negative",
			metadata: test262Metadata{Flags: []string{"async"}, Negative: &test262Negative{Phase: "runtime", Type: "TypeError"}},
			caps: test262Capabilities{Flags: map[string]bool{"async": true}},
			want: "unsupported async negative tests",
		},
		{
			name: "module even if capability claims support",
			metadata: test262Metadata{Flags: []string{"module"}},
			caps: test262Capabilities{Flags: map[string]bool{"module": true}},
			want: "unsupported flag: module",
		},
		{
			name: "raw with includes",
			metadata: test262Metadata{Flags: []string{"raw"}, Includes: []string{"assert.js"}},
			caps: test262Capabilities{Flags: map[string]bool{"raw": true}, Includes: map[string]bool{"assert.js": true}},
			want: "raw test cannot use injected harness includes",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := classifyTest262(tc.metadata, tc.caps)
			if got.Supported || !containsString(got.Reasons, tc.want) {
				t.Fatalf("classification = %#v, want unsupported reason %q", got, tc.want)
			}
		})
	}
}

func containsString(values []string, wanted string) bool {
	for _, value := range values {
		if value == wanted {
			return true
		}
	}
	return false
}


func TestClassifyTest262AcceptsEarlyNegativePhase(t *testing.T) {
	got := classifyTest262(test262Metadata{
		Negative: &test262Negative{Phase: "early", Type: "SyntaxError"},
	}, test262Capabilities{})
	if !got.Supported || len(got.Reasons) != 0 {
		t.Fatalf("early negative phase should be supported by the compiler diagnostic bridge: %#v", got)
	}
}


func TestClassifyTest262RejectsConflictingStrictnessFlags(t *testing.T) {
	for _, flags := range [][]string{
		{"onlyStrict", "noStrict"},
		{"noStrict", "onlyStrict"},
	} {
		got := classifyTest262(test262Metadata{Flags: flags}, test262Capabilities{
			Flags: map[string]bool{"onlyStrict": true, "noStrict": true},
		})
		want := []string{"conflicting strictness flags: onlyStrict and noStrict"}
		if got.Supported || !reflect.DeepEqual(got.Reasons, want) {
			t.Fatalf("flags %v classification = %#v, want reasons %v", flags, got, want)
		}
	}
}

func TestClassifyTest262AcceptsEitherStrictnessFlagAlone(t *testing.T) {
	for _, flag := range []string{"onlyStrict", "noStrict"} {
		got := classifyTest262(test262Metadata{Flags: []string{flag}}, test262Capabilities{
			Flags: map[string]bool{flag: true},
		})
		if !got.Supported || len(got.Reasons) != 0 {
			t.Fatalf("single %s flag should be supported: %#v", flag, got)
		}
	}
}


func TestParseTest262FrontmatterRejectsWhitespaceOnlyNegativeFields(t *testing.T) {
	for name, negative := range map[string]string{
		"phase": "phase: '   '\ntype: TypeError",
		"type":  "phase: runtime\ntype: '   '",
	} {
		t.Run(name, func(t *testing.T) {
			source := "/*---\nnegative:\n  " + strings.ReplaceAll(negative, "\n", "\n  ") + "\n---*/\n"
			if _, _, err := parseTest262Frontmatter(source); err == nil {
				t.Fatal("whitespace-only negative metadata must be rejected")
			}
		})
	}
}

func TestClassifyTest262RejectsUnknownFlagEvenWhenCapabilityClaimsSupport(t *testing.T) {
	got := classifyTest262(test262Metadata{Flags: []string{"futureFlag"}}, test262Capabilities{
		Flags: map[string]bool{"futureFlag": true},
	})
	want := []string{"unsupported flag: futureFlag"}
	if got.Supported || !reflect.DeepEqual(got.Reasons, want) {
		t.Fatalf("unknown executor flag classification = %#v, want %v", got, want)
	}
}


func TestParseTest262FrontmatterRejectsBlankOrPaddedRequirementNames(t *testing.T) {
	tests := []struct {
		name   string
		field  string
		value  string
		want   string
	}{
		{name: "blank feature", field: "features", value: "'   '", want: "features entry 0 must not be empty"},
		{name: "padded feature", field: "features", value: "' Promise '", want: "features entry 0 must not have surrounding whitespace"},
		{name: "blank flag", field: "flags", value: "''", want: "flags entry 0 must not be empty"},
		{name: "padded flag", field: "flags", value: "' onlyStrict '", want: "flags entry 0 must not have surrounding whitespace"},
		{name: "blank include", field: "includes", value: "''", want: "includes entry 0 must not be empty"},
		{name: "padded include", field: "includes", value: "' assert.js '", want: "includes entry 0 must not have surrounding whitespace"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			source := "/*---\n" + tc.field + ": [" + tc.value + "]\n---*/\ntrue;"
			_, _, err := parseTest262Frontmatter(source)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("error = %v, want message containing %q", err, tc.want)
			}
		})
	}
}


func TestParseTest262FrontmatterRejectsPaddedNegativeFields(t *testing.T) {
	tests := []struct {
		name     string
		negative string
		want     string
	}{
		{name: "phase", negative: "phase: ' runtime '\ntype: TypeError", want: "negative phase must not have surrounding whitespace"},
		{name: "type", negative: "phase: runtime\ntype: ' TypeError '", want: "negative type must not have surrounding whitespace"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			source := "/*---\nnegative:\n  " + strings.ReplaceAll(tc.negative, "\n", "\n  ") + "\n---*/\ntrue;"
			_, _, err := parseTest262Frontmatter(source)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("error = %v, want message containing %q", err, tc.want)
			}
		})
	}
}


func TestParseTest262FrontmatterRejectsDuplicateRequirementNames(t *testing.T) {
	tests := []struct {
		name  string
		field string
		value string
		want  string
	}{
		{name: "feature", field: "features", value: "[Promise, Promise]", want: "duplicate features entry \"Promise\""},
		{name: "flag", field: "flags", value: "[onlyStrict, onlyStrict]", want: "duplicate flags entry \"onlyStrict\""},
		{name: "include", field: "includes", value: "[assert.js, assert.js]", want: "duplicate includes entry \"assert.js\""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			source := "/*---\n" + tc.field + ": " + tc.value + "\n---*/\ntrue;"
			_, _, err := parseTest262Frontmatter(source)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("error = %v, want message containing %q", err, tc.want)
			}
		})
	}
}


func TestParseTest262FrontmatterRejectsDuplicateYAMLMappingKeys(t *testing.T) {
	tests := []struct {
		name   string
		yaml   string
		want   string
	}{
		{name: "top-level recognized key", yaml: "flags: [onlyStrict]\nflags: [noStrict]", want: "duplicate YAML key \"flags\" in frontmatter"},
		{name: "nested negative key", yaml: "negative:\n  phase: runtime\n  phase: parse\n  type: TypeError", want: "duplicate YAML key \"phase\" in negative"},
		{name: "unknown key", yaml: "futureField: one\nfutureField: two", want: "duplicate YAML key \"futureField\" in frontmatter"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			source := "/*---\n" + tc.yaml + "\n---*/\ntrue;"
			_, _, err := parseTest262Frontmatter(source)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("error = %v, want message containing %q", err, tc.want)
			}
		})
	}
}

func TestParseTest262FrontmatterAcceptsDistinctNestedYAMLKeys(t *testing.T) {
	source := "/*---\nnegative:\n  phase: runtime\n  type: TypeError\nfutureField: ignored\n---*/\ntrue;"
	metadata, body, err := parseTest262Frontmatter(source)
	if err != nil {
		t.Fatal(err)
	}
	if metadata.Negative == nil || metadata.Negative.Phase != "runtime" || metadata.Negative.Type != "TypeError" {
		t.Fatalf("unexpected negative metadata: %#v", metadata.Negative)
	}
	if body != "true;" {
		t.Fatalf("body = %q, want %q", body, "true;")
	}
}


func TestParseTest262FrontmatterRejectsDuplicateKeysInsideYAMLAliases(t *testing.T) {
	source := "/*---\\nshared: &shared\\n  phase: runtime\\n  phase: parse\\nnegative: *shared\\n---*/\\ntrue;"
	_, _, err := parseTest262Frontmatter(source)
	if err == nil || !strings.Contains(err.Error(), "duplicate YAML key \\"phase\\" in shared") {
		t.Fatalf("error = %v, want duplicate key inside anchored mapping", err)
	}
}

func TestParseTest262FrontmatterAcceptsYAMLScalarAliases(t *testing.T) {
	source := "/*---\\nstrictFlag: &strict onlyStrict\\nflags: [*strict]\\n---*/\\ntrue;"
	metadata, body, err := parseTest262Frontmatter(source)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(metadata.Flags, []string{"onlyStrict"}) {
		t.Fatalf("flags = %v, want [onlyStrict]", metadata.Flags)
	}
	if body != "true;" {
		t.Fatalf("body = %q, want %q", body, "true;")
	}
}
