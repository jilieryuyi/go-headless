package goja

import "testing"

func runTest262Assert(t *testing.T, source string) test262ExecutionResult {
	t.Helper()
	return executeTest262Case(readyTest262Case("harness/assert.js", source, test262Metadata{
		Includes: []string{"assert.js"},
	}), test262ExecutionOptions{})
}

func TestTest262BuiltinAssertCoreMethods(t *testing.T) {
	source := `
assert(true);
assert.sameValue(NaN, NaN);
assert.sameValue(0, 0);
assert.notSameValue(0, -0);
assert.notSameValue(1, 2);
assert.throws(TypeError, function () { throw new TypeError("expected"); });
assert.compareArray([1, NaN, -0], [1, NaN, -0]);
`
	if got := runTest262Assert(t, source); got.Status != test262Passed {
		t.Fatalf("core assertions should pass: %#v", got)
	}
}

func TestTest262BuiltinAssertFailsOnMismatches(t *testing.T) {
	cases := map[string]string{
		"assert": "assert(false, 'condition failed');",
		"sameValue": "assert.sameValue(0, -0);",
		"notSameValue": "assert.notSameValue(NaN, NaN);",
		"throwsNoThrow": "assert.throws(TypeError, function () {});",
		"throwsWrongType": "assert.throws(TypeError, function () { throw new RangeError(); });",
		"arrayLength": "assert.compareArray([1], [1, 2]);",
		"arrayElement": "assert.compareArray([1, 2], [1, 3]);",
	}
	for name, source := range cases {
		t.Run(name, func(t *testing.T) {
			if got := runTest262Assert(t, source); got.Status != test262Failed {
				t.Fatalf("mismatched assertion must fail, got %#v", got)
			}
		})
	}
}

func TestTest262BuiltinAssertRejectsInvalidThrowsArguments(t *testing.T) {
	for name, source := range map[string]string{
		"constructor": "assert.throws(1, function () {});",
		"callback": "assert.throws(TypeError, 1);",
	} {
		t.Run(name, func(t *testing.T) {
			if got := runTest262Assert(t, source); got.Status != test262Failed {
				t.Fatalf("invalid throws arguments must fail: %#v", got)
			}
		})
	}
}

func TestTest262BuiltinAssertOnlyLoadsWhenRequested(t *testing.T) {
	tc := readyTest262Case("no-assert.js", "assert(true);", test262Metadata{})
	if got := executeTest262Case(tc, test262ExecutionOptions{}); got.Status != test262Failed {
		t.Fatalf("assert include must not be injected implicitly: %#v", got)
	}
}

func TestTest262CallerAssertIncludeOverridesBuiltin(t *testing.T) {
	tc := readyTest262Case("custom-assert.js", "assert();", test262Metadata{
		Includes: []string{"assert.js"},
	})
	got := executeTest262Case(tc, test262ExecutionOptions{Includes: map[string]string{
		"assert.js": "var assert = function () { throw new Error('caller include used'); };",
	}})
	if got.Status != test262Failed {
		t.Fatalf("caller-provided include should take precedence: %#v", got)
	}
	if got.Reason == "" || !containsTest262Text(got.Reason, "caller include used") {
		t.Fatalf("expected caller-provided include to execute, got %#v", got)
	}
}

func containsTest262Text(value, part string) bool {
	for i := 0; i+len(part) <= len(value); i++ {
		if value[i:i+len(part)] == part {
			return true
		}
	}
	return false
}
