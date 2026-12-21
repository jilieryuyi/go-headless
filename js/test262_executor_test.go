package headlessjs

import (
	"reflect"
	"fmt"
	"strings"
	"testing"
)

func readyTest262Case(id, source string, metadata test262Metadata) test262ScheduledCase {
	return test262ScheduledCase{ID: id, Source: source, Metadata: metadata, Status: test262Ready}
}

func TestExecuteTest262CasePassesSynchronousScript(t *testing.T) {
	got := executeTest262Case(readyTest262Case("language/basic.js", "if (1 + 1 !== 2) throw new Error('bad');", test262Metadata{}), test262ExecutionOptions{})
	if got.Status != test262Passed || got.Reason != "" {
		t.Fatalf("unexpected execution result: %#v", got)
	}
}

func TestExecuteTest262CaseHonorsStrictness(t *testing.T) {
	tc := readyTest262Case("language/strict.js", "test262UndeclaredBinding = 1;", test262Metadata{Flags: []string{"onlyStrict"}})
	got := executeTest262Case(tc, test262ExecutionOptions{})
	if got.Status != test262Failed || !strings.Contains(got.Reason, "ReferenceError") {
		t.Fatalf("strict-only script should fail on an undeclared assignment: %#v", got)
	}
}

func TestExecuteTest262CaseChecksExpectedParseError(t *testing.T) {
	tc := readyTest262Case("language/negative-parse.js", "const = ;", test262Metadata{
		Negative: &test262Negative{Phase: "parse", Type: "SyntaxError"},
	})
	got := executeTest262Case(tc, test262ExecutionOptions{})
	if got.Status != test262Passed {
		t.Fatalf("expected parse error was not recognized: %#v", got)
	}
}

func TestExecuteTest262CaseChecksExpectedRuntimeError(t *testing.T) {
	tc := readyTest262Case("language/negative-runtime.js", "throw new TypeError('expected');", test262Metadata{
		Negative: &test262Negative{Phase: "runtime", Type: "TypeError"},
	})
	got := executeTest262Case(tc, test262ExecutionOptions{})
	if got.Status != test262Passed {
		t.Fatalf("expected runtime error was not recognized: %#v", got)
	}
}

func TestExecuteTest262CaseRejectsWrongNegativeError(t *testing.T) {
	tc := readyTest262Case("language/negative-wrong.js", "throw new TypeError('actual');", test262Metadata{
		Negative: &test262Negative{Phase: "runtime", Type: "RangeError"},
	})
	got := executeTest262Case(tc, test262ExecutionOptions{})
	if got.Status != test262Failed || !strings.Contains(got.Reason, "expected runtime error instance RangeError") {
		t.Fatalf("wrong negative error must fail: %#v", got)
	}
}

func TestExecuteTest262CaseLoadsDeclaredIncludes(t *testing.T) {
	tc := readyTest262Case("language/include.js", "if (test262Helper !== 42) throw new Error('missing helper');", test262Metadata{
		Includes: []string{"helper.js"},
	})
	got := executeTest262Case(tc, test262ExecutionOptions{Includes: map[string]string{
		"helper.js": "var test262Helper = 42;",
	}})
	if got.Status != test262Passed {
		t.Fatalf("declared include was not executed: %#v", got)
	}
}

func TestExecuteTest262CaseMarksMissingIncludesUnsupported(t *testing.T) {
	tc := readyTest262Case("language/missing-include.js", "true;", test262Metadata{
		Includes: []string{"test262-helper.js"},
	})
	got := executeTest262Case(tc, test262ExecutionOptions{})
	if got.Status != test262Unsupported || got.Reason != "unavailable harness include: test262-helper.js" {
		t.Fatalf("missing include must be unsupported: %#v", got)
	}
}

func TestExecuteTest262CaseDoesNotExecuteScheduledSkip(t *testing.T) {
	tc := test262ScheduledCase{ID: "skip.js", Source: "throw new Error('must not run');", Status: test262Skipped, Reasons: []string{"excluded"}}
	got := executeTest262Case(tc, test262ExecutionOptions{})
	if got.Status != test262Skipped || got.Reason != "excluded" {
		t.Fatalf("scheduled skip was not preserved: %#v", got)
	}
}

func TestExecuteTest262CaseMarksUnsupportedFacilities(t *testing.T) {
	for name, metadata := range map[string]test262Metadata{
		"module": {Flags: []string{"module"}},
		"resolution": {Negative: &test262Negative{Phase: "resolution", Type: "SyntaxError"}},
	} {
		t.Run(name, func(t *testing.T) {
			got := executeTest262Case(readyTest262Case(name+".js", "true;", metadata), test262ExecutionOptions{})
			if got.Status != test262Unsupported {
				t.Fatalf("unsupported facility must not pass: %#v", got)
			}
		})
	}
}


func TestExecuteTest262SuiteSortsResultsAndCountsStatuses(t *testing.T) {
	cases := []test262ScheduledCase{
		readyTest262Case("z-pass.js", "true;", test262Metadata{}),
		{ID: "b-skip.js", Status: test262Skipped, Reasons: []string{"excluded"}},
		readyTest262Case("a-fail.js", "throw new Error('failure');", test262Metadata{}),
		readyTest262Case("m-unsupported.js", "true;", test262Metadata{Flags: []string{"module"}}),
	}
	got, err := executeTest262Suite(cases, test262ExecutionOptions{})
	if err != nil {
		t.Fatal(err)
	}
	wantIDs := []string{"a-fail.js", "b-skip.js", "m-unsupported.js", "z-pass.js"}
	for i, want := range wantIDs {
		if got.Results[i].ID != want {
			t.Fatalf("result[%d].ID = %q, want %q", i, got.Results[i].ID, want)
		}
	}
	if got.Counts[test262Failed] != 1 || got.Counts[test262Skipped] != 1 ||
		got.Counts[test262Unsupported] != 1 || got.Counts[test262Passed] != 1 {
		t.Fatalf("unexpected status counts: %#v", got.Counts)
	}
}

func TestExecuteTest262SuiteRejectsDuplicateIDs(t *testing.T) {
	cases := []test262ScheduledCase{
		readyTest262Case("duplicate.js", "true;", test262Metadata{}),
		readyTest262Case("duplicate.js", "false;", test262Metadata{}),
	}
	got, err := executeTest262Suite(cases, test262ExecutionOptions{})
	if err == nil || err.Error() != `duplicate Test262 case ID "duplicate.js"` {
		t.Fatalf("duplicate case ID error = %v", err)
	}
	if got.Results != nil || got.Counts != nil {
		t.Fatalf("duplicate IDs must not return a partial report: %#v", got)
	}
}

func TestExecuteTest262SuiteRejectsInvalidIDsAtomically(t *testing.T) {
	for _, id := range []string{"", " ", "../escape.js", "/absolute.js", "a//b.js", "./case.js", `dir\case.js`} {
		t.Run(fmt.Sprintf("%q", id), func(t *testing.T) {
			cases := []test262ScheduledCase{
				readyTest262Case("a-valid.js", "throw new Error('must not execute');", test262Metadata{}),
				readyTest262Case(id, "true;", test262Metadata{}),
			}
			got, err := executeTest262Suite(cases, test262ExecutionOptions{})
			if err == nil || !strings.Contains(err.Error(), "invalid Test262 case ID") {
				t.Fatalf("expected invalid ID error, got %v", err)
			}
			if got.Results != nil || got.Counts != nil {
				t.Fatalf("invalid IDs must not return a partial report: %#v", got)
			}
		})
	}
}

func TestExecuteTest262SuiteEmptyInputHasConsistentSummary(t *testing.T) {
	summary, err := executeTest262Suite(nil, test262ExecutionOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if summary.Results == nil || len(summary.Results) != 0 {
		t.Fatalf("empty suite results = %#v, want initialized empty slice", summary.Results)
	}
	if summary.Counts == nil || len(summary.Counts) != 0 {
		t.Fatalf("empty suite counts = %#v, want initialized empty map", summary.Counts)
	}
}

func TestExecuteTest262SuiteCountsExactlyOneTerminalStatusPerResult(t *testing.T) {
	cases := []test262ScheduledCase{
		readyTest262Case("pass.js", "true;", test262Metadata{}),
		{ID: "skip.js", Status: test262Skipped, Reasons: []string{"excluded"}},
		readyTest262Case("unsupported.js", "true;", test262Metadata{Flags: []string{"module"}}),
		readyTest262Case("fail.js", "throw new Error('expected');", test262Metadata{}),
	}
	summary, err := executeTest262Suite(cases, test262ExecutionOptions{})
	if err != nil {
		t.Fatal(err)
	}
	observed := make(map[test262CaseStatus]int)
	for _, result := range summary.Results {
		if result.Status == test262Ready {
			t.Fatalf("executor left a non-terminal READY result: %#v", result)
		}
		observed[result.Status]++
	}
	if !reflect.DeepEqual(summary.Counts, observed) {
		t.Fatalf("summary counts = %#v, result-derived counts = %#v", summary.Counts, observed)
	}
	total := 0
	for _, count := range summary.Counts {
		if count <= 0 {
			t.Fatalf("summary contains non-positive status count: %#v", summary.Counts)
		}
		total += count
	}
	if total != len(summary.Results) {
		t.Fatalf("sum of status counts = %d, result count = %d", total, len(summary.Results))
	}
}

func TestExecuteTest262SuiteDoesNotMutateInputOrder(t *testing.T) {
	cases := []test262ScheduledCase{
		readyTest262Case("z.js", "true;", test262Metadata{}),
		readyTest262Case("a.js", "true;", test262Metadata{}),
	}
	_, err := executeTest262Suite(cases, test262ExecutionOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if cases[0].ID != "z.js" || cases[1].ID != "a.js" {
		t.Fatalf("suite execution mutated caller input: %#v", cases)
	}
}

func TestExecuteTest262CaseInstallsHostObject(t *testing.T) {
	tc := readyTest262Case("host/eval-script.js", "if ($262.global !== globalThis) throw new Error('wrong global'); $262.evalScript('var hostEvalValue = 42'); if (hostEvalValue !== 42) throw new Error('evalScript did not share globals');", test262Metadata{})
	got := executeTest262Case(tc, test262ExecutionOptions{})
	if got.Status != test262Passed {
		t.Fatalf("Test262 host object was not installed correctly: %#v", got)
	}
}


func TestExecuteTest262RuntimeNegativeUsesErrorInstanceIdentity(t *testing.T) {
	tests := map[string]struct {
		source string
		typeName string
		want test262CaseStatus
	}{
		"subclass accepted": {
			source: `function CustomTypeError() {} CustomTypeError.prototype = Object.create(TypeError.prototype); CustomTypeError.prototype.constructor = CustomTypeError; throw new CustomTypeError();`,
			typeName: "TypeError",
			want: test262Passed,
		},
		"spoofed plain object rejected": {
			source: `throw { name: "TypeError", message: "spoofed" };`,
			typeName: "TypeError",
			want: test262Failed,
		},
		"spoofed Error name rejected": {
			source: `var err = new RangeError("actual"); err.name = "TypeError"; throw err;`,
			typeName: "TypeError",
			want: test262Failed,
		},
		"primitive rejected": {
			source: `throw "TypeError: looks similar";`,
			typeName: "TypeError",
			want: test262Failed,
		},
		"wrong constructor rejected": {
			source: `throw new RangeError("actual");`,
			typeName: "TypeError",
			want: test262Failed,
		},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			got := executeTest262Case(readyTest262Case(
				"language/negative-runtime/"+name+".js",
				tc.source,
				test262Metadata{Negative: &test262Negative{Phase: "runtime", Type: tc.typeName}},
			), test262ExecutionOptions{})
			if got.Status != tc.want {
				t.Fatalf("runtime negative classification = %#v, want status %s", got, tc.want)
			}
		})
	}
}

func TestTest262RuntimeErrorMatcherRequiresJavaScriptException(t *testing.T) {
	if test262RuntimeErrorHasType(nil, "TypeError") {
		t.Fatal("nil error must not match")
	}
	if test262RuntimeErrorHasType(fmt.Errorf("TypeError: forged"), "TypeError") {
		t.Fatal("formatted Go error must not match a JavaScript Error instance")
	}
	if test262RuntimeErrorHasType(fmt.Errorf("TypeError"), "") {
		t.Fatal("empty expected name must not match")
	}
}


func TestTest262ParseNegativeUsesStructuredCompilerDiagnostic(t *testing.T) {
	_, syntaxErr := Compile("negative.js", "const = ;", false)
	if syntaxErr == nil {
		t.Fatal("expected parser/compiler syntax diagnostic")
	}
	if !test262ParseErrorHasType(syntaxErr, "SyntaxError") {
		t.Fatalf("structured syntax diagnostic was not recognized: %T: %v", syntaxErr, syntaxErr)
	}
	if test262ParseErrorHasType(syntaxErr, "TypeError") {
		t.Fatal("syntax diagnostic must not match TypeError")
	}
	if test262ParseErrorHasType(fmt.Errorf("SyntaxError: fabricated message"), "SyntaxError") {
		t.Fatal("formatted Go error must not impersonate a parser diagnostic")
	}
	if test262ParseErrorHasType(nil, "SyntaxError") {
		t.Fatal("nil error must not match")
	}
}

func TestExecuteTest262CaseProvidesImplicitAssertBaseline(t *testing.T) {
	tc := readyTest262Case("language/assert-baseline.js",
		`assert.sameValue(1 + 1, 2); assert.notSameValue(1, 2);`,
		test262Metadata{})
	got := executeTest262Case(tc, test262ExecutionOptions{})
	if got.Status != test262Passed {
		t.Fatalf("ordinary Test262 script did not receive baseline assert.js: %#v", got)
	}
}

func TestExecuteTest262CaseUsesCallerAssertBaseline(t *testing.T) {
	tc := readyTest262Case("language/assert-override.js",
		`if (!assert.callerProvided) throw new Error("caller assert.js was not used");`,
		test262Metadata{Includes: []string{"assert.js"}})
	got := executeTest262Case(tc, test262ExecutionOptions{Includes: map[string]string{
		"assert.js": `var assert = function() {}; assert.callerProvided = true;`,
	}})
	if got.Status != test262Passed {
		t.Fatalf("caller-provided assert.js did not take precedence: %#v", got)
	}
}

func TestExecuteTest262CaseLoadsExplicitAssertOnlyOnce(t *testing.T) {
	tc := readyTest262Case("language/assert-once.js",
		`if (assertLoadCount !== 1) throw new Error("assert.js loaded more than once");`,
		test262Metadata{Includes: []string{"assert.js"}})
	got := executeTest262Case(tc, test262ExecutionOptions{Includes: map[string]string{
		"assert.js": `var assertLoadCount = (typeof assertLoadCount === "undefined" ? 0 : assertLoadCount) + 1; var assert = function() {};`,
	}})
	if got.Status != test262Passed {
		t.Fatalf("explicit baseline assert.js was not loaded exactly once: %#v", got)
	}
}

func TestExecuteTest262CaseRawFlagDoesNotInjectHarness(t *testing.T) {
	tc := readyTest262Case("language/raw-no-harness.js",
		`if (typeof assert !== "undefined") throw new Error("raw test received assert.js");`,
		test262Metadata{Flags: []string{"raw"}})
	got := executeTest262Case(tc, test262ExecutionOptions{})
	if got.Status != test262Passed {
		t.Fatalf("raw test unexpectedly received a harness prelude: %#v", got)
	}
}

func TestExecuteTest262CaseRawFlagRejectsExplicitHarnessIncludes(t *testing.T) {
	tc := readyTest262Case("language/raw-with-include.js", "true;",
		test262Metadata{Flags: []string{"raw"}, Includes: []string{"assert.js"}})
	got := executeTest262Case(tc, test262ExecutionOptions{})
	if got.Status != test262Unsupported || got.Reason != "raw test cannot use injected harness includes" {
		t.Fatalf("raw test with harness includes must remain unsupported: %#v", got)
	}
}

func TestExecuteTest262CaseProvidesPinnedSTABaseline(t *testing.T) {
	tc := readyTest262Case("language/sta-baseline.js", `
var direct = new Test262Error("direct");
var called = Test262Error("called");
if (!(direct instanceof Test262Error) || !(called instanceof Test262Error)) throw new Error("Test262Error construction failed");
if (direct.message !== "direct" || called.message !== "called") throw new Error("Test262Error message mismatch");
if (direct.toString() !== "Test262Error: direct") throw new Error("Test262Error toString mismatch");
assert.throws(Test262Error, Test262Error.thrower);
try {
    $DONOTEVALUATE();
    throw new Error("$DONOTEVALUATE returned normally");
} catch (error) {
    if (error !== "Test262: This statement should not be evaluated.") throw error;
}
`, test262Metadata{})
	got := executeTest262Case(tc, test262ExecutionOptions{})
	if got.Status != test262Passed {
		t.Fatalf("ordinary Test262 script did not receive sta.js baseline: %#v", got)
	}
}

func TestExecuteTest262CaseCallerSTABaselineTakesPrecedence(t *testing.T) {
	tc := readyTest262Case("language/sta-override.js",
		`if (!Test262Error.callerProvided) throw new Error("caller sta.js was not used");`,
		test262Metadata{Includes: []string{"sta.js"}})
	got := executeTest262Case(tc, test262ExecutionOptions{Includes: map[string]string{
		"sta.js": `function Test262Error() {} Test262Error.callerProvided = true;`,
	}})
	if got.Status != test262Passed {
		t.Fatalf("caller-provided sta.js did not take precedence: %#v", got)
	}
}

func TestExecuteTest262CaseLoadsSTABeforeAssertAndOnlyOnce(t *testing.T) {
	tc := readyTest262Case("language/sta-order.js",
			`if (staLoadCount !== 1 || !assert.sawSTA) throw new Error("baseline harness order or count is wrong");`,
		test262Metadata{Includes: []string{"sta.js", "assert.js"}})
	got := executeTest262Case(tc, test262ExecutionOptions{Includes: map[string]string{
		"sta.js": `var staLoadCount = (typeof staLoadCount === "undefined" ? 0 : staLoadCount) + 1; var Test262Error = function() {};`,
		"assert.js": `if (typeof Test262Error !== "function") throw new Error("sta.js must load before assert.js"); var assert = function() {}; assert.sawSTA = true;`,
	}})
	if got.Status != test262Passed {
		t.Fatalf("baseline harness order or duplicate suppression failed: %#v", got)
	}
}


func TestExecuteTest262AsyncPromiseCompletion(t *testing.T) {
	tests := []struct {
		name   string
		source string
	}{
		{
			name:   "fulfilled promise",
			source: `Promise.resolve().then(function() { $DONE(); });`,
		},
		{
			name:   "nested promise jobs",
			source: `Promise.resolve().then(function() { return Promise.resolve(); }).then(function() { $DONE(); });`,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			tc := readyTest262Case("language/async/"+test.name+".js", test.source, test262Metadata{Flags: []string{"async"}})
			got := executeTest262Case(tc, test262ExecutionOptions{})
			if got.Status != test262Passed {
				t.Fatalf("async Promise completion = %#v, want PASS", got)
			}
		})
	}
}

func TestExecuteTest262AsyncRequiresDone(t *testing.T) {
	tc := readyTest262Case("language/async/missing-done.js", `Promise.resolve();`, test262Metadata{Flags: []string{"async"}})
	got := executeTest262Case(tc, test262ExecutionOptions{})
	if got.Status != test262Failed || !strings.Contains(got.Reason, "did not call $DONE") {
		t.Fatalf("missing $DONE must fail: %#v", got)
	}
}

func TestExecuteTest262AsyncRejectsDuplicateDone(t *testing.T) {
	tc := readyTest262Case("language/async/duplicate-done.js", `$DONE(); $DONE();`, test262Metadata{Flags: []string{"async"}})
	got := executeTest262Case(tc, test262ExecutionOptions{})
	if got.Status != test262Failed || !strings.Contains(got.Reason, "more than once") {
		t.Fatalf("duplicate $DONE must fail: %#v", got)
	}
}

func TestExecuteTest262AsyncRejectsDeferredDuplicateDone(t *testing.T) {
	tc := readyTest262Case("language/async/deferred-duplicate-done.js",
		`$DONE(); Promise.resolve().then(function() { $DONE(); });`,
		test262Metadata{Flags: []string{"async"}})
	got := executeTest262Case(tc, test262ExecutionOptions{})
	if got.Status != test262Failed || got.Reason != "async test called $DONE more than once" {
		t.Fatalf("a second $DONE call in a later Promise job must fail: %#v", got)
	}
}

func TestExecuteTest262AsyncReportsDoneError(t *testing.T) {
	tc := readyTest262Case("language/async/done-error.js", `$DONE(new Error("async failure"));`, test262Metadata{Flags: []string{"async"}})
	got := executeTest262Case(tc, test262ExecutionOptions{})
	if got.Status != test262Failed || !strings.Contains(got.Reason, "async failure") {
		t.Fatalf("$DONE(error) must fail with the supplied reason: %#v", got)
	}
}

func TestExecuteTest262SyncCaseDoesNotInstallDone(t *testing.T) {
	tc := readyTest262Case("language/sync/no-done.js", `if (typeof $DONE !== "undefined") throw new Error("$DONE leaked into sync test");`, test262Metadata{})
	got := executeTest262Case(tc, test262ExecutionOptions{})
	if got.Status != test262Passed {
		t.Fatalf("synchronous test must not receive $DONE: %#v", got)
	}
}


func TestExecuteTest262AsyncPromiseRejectionReportsDoneError(t *testing.T) {
	tc := readyTest262Case("language/async/promise-rejection.js",
		`Promise.reject(new Error("async rejection")).then(function() {}, function(error) { $DONE(error); });`,
		test262Metadata{Flags: []string{"async"}})
	got := executeTest262Case(tc, test262ExecutionOptions{})
	if got.Status != test262Failed || !strings.Contains(got.Reason, "async rejection") {
		t.Fatalf("rejected Promise passed its error to $DONE and must fail: %#v", got)
	}
}


func TestExecuteTest262AsyncFailsOnUnhandledPromiseRejection(t *testing.T) {
	tc := readyTest262Case("language/async/unhandled-rejection.js",
		`Promise.reject(new Error("unhandled")); $DONE();`,
		test262Metadata{Flags: []string{"async"}})
	got := executeTest262Case(tc, test262ExecutionOptions{})
	if got.Status != test262Failed || !strings.Contains(got.Reason, "unhandled Promise rejection") {
		t.Fatalf("unhandled Promise rejection must fail async case: %#v", got)
	}
}

func TestExecuteTest262AsyncAllowsHandledPromiseRejection(t *testing.T) {
	tests := []struct {
		name   string
		source string
	}{
		{
			name:   "catch handler",
			source: `Promise.reject(new Error("handled")).catch(function() {}); $DONE();`,
		},
		{
			name:   "then rejection handler",
			source: `Promise.reject(new Error("handled")).then(undefined, function() {}); $DONE();`,
		},
		{
			name:   "handler attached in a Promise job",
			source: `var rejected = Promise.reject(new Error("late handled")); Promise.resolve().then(function() { rejected.catch(function() {}); }); Promise.resolve().then(function() { $DONE(); });`,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			tc := readyTest262Case("language/async/handled-rejection.js", test.source, test262Metadata{Flags: []string{"async"}})
			got := executeTest262Case(tc, test262ExecutionOptions{})
			if got.Status != test262Passed {
				t.Fatalf("handled Promise rejection = %#v, want PASS", got)
			}
		})
	}
}

func TestExecuteTest262AsyncDetectsChainedUnhandledRejection(t *testing.T) {
	tc := readyTest262Case("language/async/chained-unhandled-rejection.js",
		`Promise.reject(new Error("source handled")).then(function() {}); $DONE();`,
		test262Metadata{Flags: []string{"async"}})
	got := executeTest262Case(tc, test262ExecutionOptions{})
	if got.Status != test262Failed || !strings.Contains(got.Reason, "unhandled Promise rejection") {
		t.Fatalf("unhandled chained Promise rejection must fail: %#v", got)
	}
}


func TestExecuteTest262AsyncDoneUsesJavaScriptTruthyErrorSemantics(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   test262CaseStatus
	}{
		{name: "no argument", source: `$DONE();`, want: test262Passed},
		{name: "undefined", source: `$DONE(undefined);`, want: test262Passed},
		{name: "null", source: `$DONE(null);`, want: test262Passed},
		{name: "false", source: `$DONE(false);`, want: test262Passed},
		{name: "zero", source: `$DONE(0);`, want: test262Passed},
		{name: "empty string", source: `$DONE("");`, want: test262Passed},
		{name: "truthy string", source: `$DONE("async failure");`, want: test262Failed},
		{name: "error object", source: `$DONE(new Error("async failure"));`, want: test262Failed},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			tc := readyTest262Case("language/async/done-truthiness.js", test.source, test262Metadata{Flags: []string{"async"}})
			got := executeTest262Case(tc, test262ExecutionOptions{})
			if got.Status != test.want {
				t.Fatalf("$DONE argument truthiness = %#v, want status %s", got, test.want)
			}
			if test.want == test262Failed && !strings.Contains(got.Reason, "$DONE called with error") {
				t.Fatalf("truthy completion error reason = %q", got.Reason)
			}
		})
	}
}


func TestExecuteTest262EarlyNegativeUsesStructuredCompilerDiagnostic(t *testing.T) {
	tc := readyTest262Case(
		"language/negative-early/duplicate-lexical.js",
		`let value; let value;`,
		test262Metadata{Negative: &test262Negative{Phase: "early", Type: "SyntaxError"}},
	)
	got := executeTest262Case(tc, test262ExecutionOptions{})
	if got.Status != test262Passed || got.Reason != "expected parse error observed" {
		t.Fatalf("early negative SyntaxError = %#v, want PASS", got)
	}

	tc = readyTest262Case(
		"language/negative-early/no-error.js",
		`var value = 1;`,
		test262Metadata{Negative: &test262Negative{Phase: "early", Type: "SyntaxError"}},
	)
	got = executeTest262Case(tc, test262ExecutionOptions{})
	if got.Status != test262Failed || !strings.Contains(got.Reason, "expected parse error SyntaxError") {
		t.Fatalf("early negative without a compiler error = %#v, want FAIL", got)
	}
}


func TestExecuteTest262RejectsConflictingStrictnessFlags(t *testing.T) {
	for _, flags := range [][]string{
		{"onlyStrict", "noStrict"},
		{"noStrict", "onlyStrict"},
	} {
		tc := readyTest262Case("language/strict/conflicting-flags.js", `this === globalThis;`, test262Metadata{Flags: flags})
		got := executeTest262Case(tc, test262ExecutionOptions{})
		if got.Status != test262Unsupported || got.Reason != "conflicting strictness flags: onlyStrict and noStrict" {
			t.Fatalf("flags %v execution = %#v, want UNSUPPORTED conflict", flags, got)
		}
	}
}


func TestExecuteTest262ParseNegativeDoesNotPassOnHarnessSyntaxError(t *testing.T) {
	tc := readyTest262Case("language/negative-parse/broken-harness.js", `var validTestSource = 1;`, test262Metadata{
		Includes: []string{"assert.js"},
		Negative: &test262Negative{Phase: "parse", Type: "SyntaxError"},
	})
	got := executeTest262Case(tc, test262ExecutionOptions{Includes: map[string]string{
		"assert.js": `function broken( {`,
	}})
	if got.Status != test262Failed || !strings.Contains(got.Reason, "compile harness failed") {
		t.Fatalf("malformed harness must not satisfy a test-source parse negative: %#v", got)
	}
}

func TestExecuteTest262ParseNegativeMatchesOnlyTestSourceAfterHarness(t *testing.T) {
	tc := readyTest262Case("language/negative-parse/valid-harness.js", `const = ;`, test262Metadata{
		Includes: []string{"helper.js"},
		Negative: &test262Negative{Phase: "parse", Type: "SyntaxError"},
	})
	got := executeTest262Case(tc, test262ExecutionOptions{Includes: map[string]string{
		"helper.js": `var helperLoadedBeforeTest = true;`,
	}})
	if got.Status != test262Passed || got.Reason != "expected parse error observed" {
		t.Fatalf("valid harness followed by expected test-source SyntaxError = %#v, want PASS", got)
	}
}


func TestExecuteTest262OnlyStrictAppliesStrictThisBinding(t *testing.T) {
	tc := readyTest262Case("language/strict/only-strict-this.js",
		`function plainCallThis() { return this; } if (plainCallThis() !== undefined) throw new Error("onlyStrict did not apply strict this binding");`,
		test262Metadata{Flags: []string{"onlyStrict"}})
	got := executeTest262Case(tc, test262ExecutionOptions{})
	if got.Status != test262Passed {
		t.Fatalf("onlyStrict execution did not use strict mode: %#v", got)
	}
}

func TestExecuteTest262NoStrictKeepsSloppyThisBinding(t *testing.T) {
	tc := readyTest262Case("language/strict/no-strict-this.js",
		`function plainCallThis() { return this; } if (plainCallThis() !== globalThis) throw new Error("noStrict did not preserve sloppy this binding");`,
		test262Metadata{Flags: []string{"noStrict"}})
	got := executeTest262Case(tc, test262ExecutionOptions{})
	if got.Status != test262Passed {
		t.Fatalf("noStrict execution did not use non-strict mode: %#v", got)
	}
}

func TestExecuteTest262SuiteEmpty(t *testing.T) {
	got, err := executeTest262Suite(nil, test262ExecutionOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if got.Results == nil || len(got.Results) != 0 || got.Counts == nil || len(got.Counts) != 0 {
		t.Fatalf("empty suite must return an initialized empty report, got %#v", got)
	}
}

func TestExecuteTest262SuiteIsolatesCaseGlobals(t *testing.T) {
	cases := []test262ScheduledCase{
		readyTest262Case("a.js", "globalThis.suiteLeak = 42;", test262Metadata{}),
		readyTest262Case("b.js", "if ('suiteLeak' in globalThis) throw new Error('shared global');", test262Metadata{}),
	}
	got, err := executeTest262Suite(cases, test262ExecutionOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Results) != 2 || got.Counts[test262Passed] != 2 {
		t.Fatalf("suite cases must run in isolated runtimes: %#v", got)
	}
}

func TestExecuteTest262RejectsUnsupportedNegativePhases(t *testing.T) {
	for _, tc := range []struct {
		name string
		phase string
		flags []string
		reason string
	}{
		{"unknown", "unknown", nil, "unsupported negative phase: unknown"},
		{"async-runtime", "runtime", []string{"async"}, "async negative tests are not supported by the bounded $DONE adapter"},
		{"resolution", "resolution", nil, "resolution-phase negative tests require a module linker"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			input := readyTest262Case(tc.name+".js", "throw new SyntaxError('must not execute');", test262Metadata{
				Flags: tc.flags, Negative: &test262Negative{Phase: tc.phase, Type: "SyntaxError"},
			})
			got := executeTest262Case(input, test262ExecutionOptions{})
			if got.Status != test262Unsupported || got.Reason != tc.reason {
				t.Fatalf("unsupported negative phase = %#v, want reason %q", got, tc.reason)
			}
		})
	}
}

func TestExecuteTest262RuntimeNegativeDoesNotPassOnHarnessFailure(t *testing.T) {
	tc := readyTest262Case("language/negative-runtime/broken-harness.js",
		`throw new TypeError("test must not execute");`, test262Metadata{
			Includes: []string{"helper.js"},
			Negative: &test262Negative{Phase: "runtime", Type: "TypeError"},
		})
	got := executeTest262Case(tc, test262ExecutionOptions{Includes: map[string]string{
		"helper.js": `throw new TypeError("harness failure");`,
	}})
	if got.Status != test262Failed || !strings.Contains(got.Reason, "execute harness failed") {
		t.Fatalf("harness failure must not satisfy a runtime negative: %#v", got)
	}
}

func TestExecuteTest262RawIgnoresCallerBaseline(t *testing.T) {
	tc := readyTest262Case("language/raw-caller-baseline.js",
		`if (typeof assert !== "undefined" || typeof Test262Error !== "undefined") throw new Error("raw baseline leaked");`,
		test262Metadata{Flags: []string{"raw"}})
	got := executeTest262Case(tc, test262ExecutionOptions{Includes: map[string]string{
		"assert.js": `throw new Error("assert baseline must not run");`,
		"sta.js":    `throw new Error("sta baseline must not run");`,
	}})
	if got.Status != test262Passed {
		t.Fatalf("raw case must not execute caller baseline: %#v", got)
	}
}

func TestExecuteTest262MissingIncludeDoesNotPassRuntimeNegative(t *testing.T) {
	tc := readyTest262Case("language/negative-runtime/missing-include.js",
		`throw new TypeError("test must not execute");`, test262Metadata{
			Includes: []string{"missing-helper.js"},
			Negative: &test262Negative{Phase: "runtime", Type: "TypeError"},
		})
	got := executeTest262Case(tc, test262ExecutionOptions{})
	if got.Status != test262Unsupported || got.Reason != "unavailable harness include: missing-helper.js" {
		t.Fatalf("missing harness must not satisfy runtime negative: %#v", got)
	}
}

func TestExecuteTest262ScheduledNonReadyNeverRuns(t *testing.T) {
	for _, status := range []test262CaseStatus{test262Skipped, test262Unsupported} {
		t.Run(string(status), func(t *testing.T) {
			tc := test262ScheduledCase{
				ID: "not-ready.js", Source: `throw new Error("must not run");`,
				Status: status, Reasons: []string{"first reason", "second reason"},
			}
			got := executeTest262Case(tc, test262ExecutionOptions{})
			if got.ID != tc.ID || got.Status != status || got.Reason != "first reason; second reason" {
				t.Fatalf("non-ready case must preserve scheduling outcome: %#v", got)
			}
		})
	}
}

func TestExecuteTest262SuiteStableOrderAndCounts(t *testing.T) {
	cases := []test262ScheduledCase{
		{ID: "z.js", Status: test262Skipped, Reasons: []string{"excluded"}},
		readyTest262Case("a.js", "void 0;", test262Metadata{}),
		{ID: "m.js", Status: test262Unsupported, Reasons: []string{"not supported"}},
	}
	got, err := executeTest262Suite(cases, test262ExecutionOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Results) != 3 || got.Results[0].ID != "a.js" || got.Results[1].ID != "m.js" || got.Results[2].ID != "z.js" {
		t.Fatalf("suite results must be sorted by ID: %#v", got.Results)
	}
	if len(got.Counts) != 3 || got.Counts[test262Passed] != 1 || got.Counts[test262Unsupported] != 1 || got.Counts[test262Skipped] != 1 {
		t.Fatalf("suite counts must reflect final outcomes: %#v", got.Counts)
	}
	if cases[0].ID != "z.js" || cases[1].ID != "a.js" || cases[2].ID != "m.js" {
		t.Fatalf("suite must not reorder caller cases: %#v", cases)
	}
}

func TestExecuteTest262RuntimeNegativeRejectsPrimitiveThrows(t *testing.T) {
	for _, source := range []string{"throw null;", "throw undefined;", "throw 1;", "throw 'TypeError';"} {
		t.Run(source, func(t *testing.T) {
			tc := readyTest262Case("language/negative-primitive.js", source, test262Metadata{
				Negative: &test262Negative{Phase: "runtime", Type: "TypeError"},
			})
			got := executeTest262Case(tc, test262ExecutionOptions{})
			if got.Status != test262Failed || !strings.Contains(got.Reason, "expected runtime error instance TypeError") {
				t.Fatalf("primitive throw must not satisfy a TypeError negative: %#v", got)
			}
		})
	}
}

func TestExecuteTest262SuiteContinuesAfterFailure(t *testing.T) {
	cases := []test262ScheduledCase{
		readyTest262Case("a.js", "throw new Error('case failed');", test262Metadata{}),
		readyTest262Case("b.js", "void 0;", test262Metadata{}),
	}
	got, err := executeTest262Suite(cases, test262ExecutionOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Results) != 2 || got.Results[0].Status != test262Failed || got.Results[1].Status != test262Passed {
		t.Fatalf("suite must continue after a case failure: %#v", got.Results)
	}
	if got.Counts[test262Failed] != 1 || got.Counts[test262Passed] != 1 {
		t.Fatalf("suite must count failed and passed cases: %#v", got.Counts)
	}
}

func TestExecuteTest262SuiteDuplicateAfterValidCaseIsAtomic(t *testing.T) {
	cases := []test262ScheduledCase{
		readyTest262Case("a.js", "throw new Error('must not execute');", test262Metadata{}),
		{ID: "z.js", Status: test262Skipped},
		{ID: "z.js", Status: test262Unsupported},
	}
	got, err := executeTest262Suite(cases, test262ExecutionOptions{})
	if err == nil || err.Error() != `duplicate Test262 case ID "z.js"` {
		t.Fatalf("duplicate ID must be reported: %v", err)
	}
	if got.Results != nil || got.Counts != nil {
		t.Fatalf("duplicate IDs must not produce a partial report: %#v", got)
	}
}

func TestExecuteTest262AsyncCompletionFailurePrecedence(t *testing.T) {
	for _, tc := range []struct {
		name, source, reason string
	}{
		{"duplicate", `$DONE("first"); $DONE();`, "async test called $DONE more than once"},
		{"error before rejection", `Promise.reject("unhandled"); $DONE("failure");`, "$DONE called with error:"},
		{"missing before rejection", `Promise.reject("unhandled");`, "async test did not call $DONE"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := executeTest262Case(readyTest262Case("async-precedence.js", tc.source,
				test262Metadata{Flags: []string{"async"}}), test262ExecutionOptions{})
			if got.Status != test262Failed || !strings.Contains(got.Reason, tc.reason) {
				t.Fatalf("async failure = %#v, want reason containing %q", got, tc.reason)
			}
		})
	}
}

func TestExecuteTest262AsyncExecutionErrorPrecedesCompletion(t *testing.T) {
	for _, tc := range []struct {
		name, source string
	}{
		{"missing done", `throw new Error("script failure");`},
		{"successful done", `$DONE(); throw new Error("script failure");`},
		{"failed done", `$DONE("completion failure"); throw new Error("script failure");`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := executeTest262Case(readyTest262Case("async-execution-error.js", tc.source,
				test262Metadata{Flags: []string{"async"}}), test262ExecutionOptions{})
			if got.Status != test262Failed || !strings.Contains(got.Reason, "execution failed:") || !strings.Contains(got.Reason, "script failure") {
				t.Fatalf("execution error must take precedence over completion: %#v", got)
			}
		})
	}
}

func TestExecuteTest262RuntimeNegativePreservesExpectedConstructor(t *testing.T) {
	for _, tc := range []struct {
		name, source string
		want test262CaseStatus
	}{
		{"replacement cannot forge match", `TypeError = RangeError; throw new RangeError("wrong");`, test262Failed},
		{"original constructor still matches", `var Original = TypeError; TypeError = RangeError; throw new Original("right");`, test262Passed},
		{"removed global still matches", `var Original = TypeError; TypeError = null; throw new Original("right");`, test262Passed},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := executeTest262Case(readyTest262Case("negative-global.js", tc.source,
				test262Metadata{Negative: &test262Negative{Phase: "runtime", Type: "TypeError"}}), test262ExecutionOptions{})
			if got.Status != tc.want {
				t.Fatalf("runtime negative = %#v, want %s", got, tc.want)
			}
		})
	}
}

func TestExecuteTest262RuntimeNegativeConstructorCapturedAfterHarness(t *testing.T) {
	tc := readyTest262Case("negative-harness.js", `throw new TypeError("expected");`,
		test262Metadata{Negative: &test262Negative{Phase: "runtime", Type: "TypeError"}})
	got := executeTest262Case(tc, test262ExecutionOptions{Includes: map[string]string{
		"sta.js": `var TypeError = RangeError;`,
	}})
	if got.Status != test262Passed {
		t.Fatalf("constructor must be captured after harness execution: %#v", got)
	}
}

func TestExecuteTest262RuntimeNegativeUnknownConstructor(t *testing.T) {
	for _, name := range []string{"MissingError", "undefined", ""} {
		t.Run(name, func(t *testing.T) {
			got := executeTest262Case(readyTest262Case("negative-unknown.js", `throw new TypeError("actual");`,
				test262Metadata{Negative: &test262Negative{Phase: "runtime", Type: name}}), test262ExecutionOptions{})
			if got.Status != test262Failed || !strings.Contains(got.Reason, "expected runtime error instance") {
				t.Fatalf("unknown constructor must not match: %#v", got)
			}
		})
	}
}

func TestExecuteTest262RuntimeNegativeRequiresThrow(t *testing.T) {
	for _, source := range []string{"void 0;", "new TypeError('not thrown');"} {
		t.Run(source, func(t *testing.T) {
			got := executeTest262Case(readyTest262Case("negative-no-throw.js", source,
				test262Metadata{Negative: &test262Negative{Phase: "runtime", Type: "TypeError"}}), test262ExecutionOptions{})
			if got.Status != test262Failed || got.Reason != "expected runtime error TypeError, but execution succeeded" {
				t.Fatalf("normal completion must not satisfy a negative test: %#v", got)
			}
		})
	}
}

func TestExecuteTest262AsyncDoneErrorFormattingThrows(t *testing.T) {
	got := executeTest262Case(readyTest262Case("async-format-error.js",
		`$DONE({toString: function() { throw new Error("format failed"); }});`,
		test262Metadata{Flags: []string{"async"}}), test262ExecutionOptions{})
	if got.Status != test262Failed || got.Reason != "$DONE called with error: <error formatting failed>" {
		t.Fatalf("throwing error coercion must produce a failed result: %#v", got)
	}
}

func TestExecuteTest262AsyncDoneFalsyArguments(t *testing.T) {
	for _, arg := range []string{"undefined", "null", "false", "0", "''", "NaN"} {
		t.Run(arg, func(t *testing.T) {
			got := executeTest262Case(readyTest262Case("async-falsy.js", "$DONE("+arg+");",
				test262Metadata{Flags: []string{"async"}}), test262ExecutionOptions{})
			if got.Status != test262Passed {
				t.Fatalf("falsy completion argument %s must succeed: %#v", arg, got)
			}
		})
	}
}

func TestExecuteTest262AsyncDoneTruthyObject(t *testing.T) {
	got := executeTest262Case(readyTest262Case("async-truthy.js",
		`$DONE({valueOf: function() { throw new Error("unexpected coercion"); }, toString: function() { return "failure"; }});`,
		test262Metadata{Flags: []string{"async"}}), test262ExecutionOptions{})
	if got.Status != test262Failed || got.Reason != "$DONE called with error: failure" {
		t.Fatalf("truthy object must be reported as a completion error: %#v", got)
	}
}

func TestExecuteTest262AsyncNegativeRemainsUnsupported(t *testing.T) {
	for _, phase := range []string{"parse", "early", "runtime", "resolution"} {
		t.Run(phase, func(t *testing.T) {
			tc := readyTest262Case("async-negative.js", "throw new TypeError('must not run');",
				test262Metadata{Flags: []string{"async"}, Negative: &test262Negative{Phase: phase, Type: "TypeError"}})
			got := executeTest262Case(tc, test262ExecutionOptions{})
			if got.Status != test262Unsupported || got.Reason != "async negative tests are not supported by the bounded $DONE adapter" {
				t.Fatalf("async negative must remain unsupported: %#v", got)
			}
		})
	}
}

func TestExecuteTest262BaselineIncludesAreNotRepeated(t *testing.T) {
	tc := readyTest262Case("baseline-once.js",
		"if (baselineCount !== 2) throw new Error('baseline repeated');",
		test262Metadata{Includes: []string{"sta.js", "assert.js", "sta.js"}})
	got := executeTest262Case(tc, test262ExecutionOptions{Includes: map[string]string{
		"sta.js": "var baselineCount = 1;",
		"assert.js": "baselineCount++;",
	}})
	if got.Status != test262Passed {
		t.Fatalf("explicit baseline includes must not execute twice: %#v", got)
	}
}

func TestExecuteTest262DeclaredIncludesRunInOrder(t *testing.T) {
	tc := readyTest262Case("include-order.js",
		"if (includeOrder !== 'AB') throw new Error('wrong include order');",
		test262Metadata{Includes: []string{"a.js", "b.js"}})
	got := executeTest262Case(tc, test262ExecutionOptions{Includes: map[string]string{
		"a.js": "var includeOrder = 'A';",
		"b.js": "includeOrder += 'B';",
	}})
	if got.Status != test262Passed {
		t.Fatalf("declared includes must run in metadata order: %#v", got)
	}
}

func TestExecuteTest262MissingIncludeDoesNotPassParseNegative(t *testing.T) {
	tc := readyTest262Case("missing-parse.js", "var = ;",
		test262Metadata{Includes: []string{"missing.js"}, Negative: &test262Negative{Phase: "parse", Type: "SyntaxError"}})
	got := executeTest262Case(tc, test262ExecutionOptions{})
	if got.Status != test262Unsupported || got.Reason != "unavailable harness include: missing.js" {
		t.Fatalf("missing harness must not satisfy a parse negative: %#v", got)
	}
}

func TestExecuteTest262HarnessScriptsHaveIndependentDirectivePrologues(t *testing.T) {
	tc := readyTest262Case("harness-directives.js",
		"if (!strictInclude) throw new Error('include was not strict');",
		test262Metadata{Includes: []string{"a.js", "b.js"}})
	got := executeTest262Case(tc, test262ExecutionOptions{Includes: map[string]string{
		"a.js": "var strictInclude = false;",
		"b.js": `"use strict"; strictInclude = (function() { return this; })() === undefined;`,
	}})
	if got.Status != test262Passed {
		t.Fatalf("each harness include must have its own directive prologue: %#v", got)
	}
}

func TestExecuteTest262HarnessCannotCompleteAdjacentScript(t *testing.T) {
	tc := readyTest262Case("harness-boundary.js", "void 0;",
		test262Metadata{Includes: []string{"a.js", "b.js"}})
	got := executeTest262Case(tc, test262ExecutionOptions{Includes: map[string]string{
		"a.js": "var value = (",
		"b.js": "1);",
	}})
	if got.Status != test262Failed || !strings.HasPrefix(got.Reason, "compile harness failed:") {
		t.Fatalf("invalid include must not be repaired by the next script: %#v", got)
	}
}

func TestExecuteTest262RepeatedDeclaredIncludeRunsEachTime(t *testing.T) {
	tc := readyTest262Case("include-repeat.js",
		"if (includeCount !== 2) throw new Error('wrong include count');",
		test262Metadata{Includes: []string{"repeat.js", "repeat.js"}})
	got := executeTest262Case(tc, test262ExecutionOptions{Includes: map[string]string{
		"repeat.js": "var includeCount = (typeof includeCount === 'undefined' ? 0 : includeCount) + 1;",
	}})
	if got.Status != test262Passed {
		t.Fatalf("non-baseline includes must retain metadata multiplicity: %#v", got)
	}
}

func TestExecuteTest262HarnessFailureStopsLaterIncludes(t *testing.T) {
	tc := readyTest262Case("include-failure.js", "void 0;",
		test262Metadata{Includes: []string{"first.js", "second.js"}})
	got := executeTest262Case(tc, test262ExecutionOptions{Includes: map[string]string{
		"first.js":  "throw new TypeError('first include failed');",
		"second.js": "var = ;",
	}})
	if got.Status != test262Failed || !strings.HasPrefix(got.Reason, "execute harness failed:") ||
		!strings.Contains(got.Reason, "first include failed") {
		t.Fatalf("earlier harness failure must take precedence: %#v", got)
	}
}

func TestExecuteTest262HarnessEmptyIncludes(t *testing.T) {
	tc := readyTest262Case("empty-include.js", "if (marker !== 42) throw new Error('missing marker');",
		test262Metadata{Includes: []string{"empty.js", "marker.js", "empty.js"}})
	got := executeTest262Case(tc, test262ExecutionOptions{Includes: map[string]string{
		"empty.js": "", "marker.js": "var marker = 42;",
	}})
	if got.Status != test262Passed {
		t.Fatalf("empty supplied includes must be accepted: %#v", got)
	}
}

func TestExecuteTest262HarnessBaselineFailurePrecedesTest(t *testing.T) {
	tc := readyTest262Case("baseline-failure.js", "var = ;",
		test262Metadata{Negative: &test262Negative{Phase: "parse", Type: "SyntaxError"}})
	got := executeTest262Case(tc, test262ExecutionOptions{Includes: map[string]string{
		"sta.js": "throw new TypeError('baseline failed');",
		"assert.js": "var = ;",
	}})
	if got.Status != test262Failed || !strings.HasPrefix(got.Reason, "execute harness failed:") ||
		!strings.Contains(got.Reason, "baseline failed") {
		t.Fatalf("baseline failure must precede later harness and test errors: %#v", got)
	}
}

func TestExecuteTest262HarnessBaselineCompileFailure(t *testing.T) {
	tc := readyTest262Case("baseline-compile.js", "throw new Error('test ran');",
		test262Metadata{Negative: &test262Negative{Phase: "runtime", Type: "SyntaxError"}})
	got := executeTest262Case(tc, test262ExecutionOptions{Includes: map[string]string{
		"sta.js": "var = ;",
		"assert.js": "throw new Error('later baseline');",
	}})
	if got.Status != test262Failed || !strings.HasPrefix(got.Reason, "compile harness failed:") {
		t.Fatalf("baseline compilation failure must not satisfy a runtime negative: %#v", got)
	}
}

func TestExecuteTest262HarnessDeclaredCompileFailureStopsExecution(t *testing.T) {
	tc := readyTest262Case("include-compile.js", "throw new Error('test ran');",
		test262Metadata{Includes: []string{"bad.js", "later.js"}})
	got := executeTest262Case(tc, test262ExecutionOptions{Includes: map[string]string{
		"bad.js": "var = ;",
		"later.js": "throw new Error('later include');",
	}})
	if got.Status != test262Failed || !strings.HasPrefix(got.Reason, "compile harness failed:") {
		t.Fatalf("invalid declared include must stop execution: %#v", got)
	}
}


func TestExecuteTest262CaseRejectsPreassignedExecutionStatuses(t *testing.T) {
	for _, status := range []test262CaseStatus{test262Passed, test262Failed, "UNKNOWN"} {
		t.Run(string(status), func(t *testing.T) {
			tc := readyTest262Case("forged-status.js", "throw new Error('must not run');", test262Metadata{})
			tc.Status = status
			got := executeTest262Case(tc, test262ExecutionOptions{})
			if got.Status != test262Unsupported || !strings.Contains(got.Reason, "invalid pre-execution Test262 status") {
				t.Fatalf("preassigned status must not be trusted: %#v", got)
			}
		})
	}
}

func TestExecuteTest262SuiteDoesNotCountForgedPassAsPassed(t *testing.T) {
	tc := readyTest262Case("forged-pass.js", "throw new Error('must not run');", test262Metadata{})
	tc.Status = test262Passed
	summary, err := executeTest262Suite([]test262ScheduledCase{tc}, test262ExecutionOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if summary.Counts[test262Passed] != 0 || summary.Counts[test262Unsupported] != 1 {
		t.Fatalf("forged PASS must not enter suite pass count: %#v", summary.Counts)
	}
	if len(summary.Results) != 1 || summary.Results[0].Status != test262Unsupported {
		t.Fatalf("unexpected suite results: %#v", summary.Results)
	}
}


func TestExecuteTest262SuiteUsesFreshRuntimeForEveryCase(t *testing.T) {
	cases := []test262ScheduledCase{
		readyTest262Case("a-writes-global.js", "globalThis.__test262LeakProbe = 42;", test262Metadata{}),
		readyTest262Case("b-checks-global.js", "if (typeof globalThis.__test262LeakProbe !== 'undefined') throw new Error('runtime state leaked');", test262Metadata{}),
	}
	summary, err := executeTest262Suite(cases, test262ExecutionOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if len(summary.Results) != 2 {
		t.Fatalf("got %d results, want 2", len(summary.Results))
	}
	for _, result := range summary.Results {
		if result.Status != test262Passed {
			t.Fatalf("each Test262 case must execute in an isolated Runtime: %#v", summary.Results)
		}
	}
}

func TestExecuteTest262SuiteHarnessGlobalsDoNotLeakBetweenCases(t *testing.T) {
	cases := []test262ScheduledCase{
		readyTest262Case("a-harness-writes.js", "if (harnessLeakProbe !== 7) throw new Error('first harness missing');", test262Metadata{Includes: []string{"probe.js"}}),
		readyTest262Case("b-harness-checks.js", "if (typeof harnessLeakProbe !== 'undefined') throw new Error('harness state leaked');", test262Metadata{}),
	}
	summary, err := executeTest262Suite(cases, test262ExecutionOptions{
		Includes: map[string]string{"probe.js": "var harnessLeakProbe = 7;"},
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, result := range summary.Results {
		if result.Status != test262Passed {
			t.Fatalf("harness globals must remain isolated per case: %#v", summary.Results)
		}
	}
}


func TestExecuteTest262RuntimeNegativeDoesNotAcceptDeclaredIncludeError(t *testing.T) {
	tc := readyTest262Case("language/negative-runtime/include-throws.js",
		`throw new TypeError("test source must not run");`,
		test262Metadata{
			Includes: []string{"throws.js"},
			Negative: &test262Negative{Phase: "runtime", Type: "TypeError"},
		})
	got := executeTest262Case(tc, test262ExecutionOptions{Includes: map[string]string{
		"throws.js": `throw new TypeError("harness failure is not the test result");`,
	}})
	if got.Status != test262Failed ||
		!strings.HasPrefix(got.Reason, "execute harness failed:") ||
		!strings.Contains(got.Reason, "harness failure is not the test result") {
		t.Fatalf("declared include exception must not satisfy runtime negative expectation: %#v", got)
	}
}


func TestExecuteTest262NegativePhaseBoundaries(t *testing.T) {
	tests := []struct {
		name     string
		source   string
		negative *test262Negative
		want     test262CaseStatus
		contains string
	}{
		{
			name: "runtime negative cannot accept parse error",
			source: "const = ;",
			negative: &test262Negative{Phase: "runtime", Type: "SyntaxError"},
			want: test262Failed, contains: "compile failed:",
		},
		{
			name: "parse negative cannot accept runtime throw",
			source: "throw new SyntaxError('runtime only');",
			negative: &test262Negative{Phase: "parse", Type: "SyntaxError"},
			want: test262Failed, contains: "expected parse error SyntaxError",
		},
		{
			name: "early negative cannot accept runtime throw",
			source: "throw new SyntaxError('runtime only');",
			negative: &test262Negative{Phase: "early", Type: "SyntaxError"},
			want: test262Failed, contains: "expected parse error SyntaxError",
		},
		{
			name: "runtime negative requires runtime phase",
			source: "throw new TypeError('runtime');",
			negative: &test262Negative{Phase: "runtime", Type: "TypeError"},
			want: test262Passed, contains: "expected runtime error observed",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := executeTest262Case(readyTest262Case("negative-phase.js", test.source,
				test262Metadata{Negative: test.negative}), test262ExecutionOptions{})
			if got.Status != test.want || !strings.Contains(got.Reason, test.contains) {
				t.Fatalf("negative phase result = %#v, want %s containing %q", got, test.want, test.contains)
			}
		})
	}
}
