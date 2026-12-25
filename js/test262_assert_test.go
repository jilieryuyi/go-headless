package headlessjs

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
		"assertTruthy": "assert(1, 'assert requires literal true');",
		"sameValue": "assert.sameValue(0, -0);",
		"notSameValue": "assert.notSameValue(NaN, NaN);",
		"throwsNoThrow": "assert.throws(TypeError, function () {});",
		"throwsWrongType": "assert.throws(TypeError, function () { throw new RangeError(); });",
		"arrayLength": "assert.compareArray([1], [1, 2]);",
		"arrayElement": "assert.compareArray([1, 2], [1, 3]);",
		"arrayPrimitive": "assert.compareArray('ab', ['a', 'b']);",
		"throwsSubclass": "function Derived() {} Derived.prototype = Object.create(TypeError.prototype); Derived.prototype.constructor = Derived; assert.throws(TypeError, function () { throw new Derived(); });",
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

func TestTest262BuiltinAssertIsImplicitBaseline(t *testing.T) {
	tc := readyTest262Case("baseline-assert.js", "assert(true); assert.sameValue(1, 1);", test262Metadata{})
	if got := executeTest262Case(tc, test262ExecutionOptions{}); got.Status != test262Passed {
		t.Fatalf("ordinary non-raw test should receive baseline assert.js: %#v", got)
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


func TestTest262BuiltinAssertThrowValueAndInstanceOf(t *testing.T) {
	source := `
var primitive = { marker: 1 };
assert.sameValue(assert.throwsValue(primitive, function () { throw primitive; }), primitive);
assert.sameValue(assert.throwsValue(NaN, function () { throw NaN; }), NaN);
assert.sameValue(assert.throwsValue(-0, function () { throw -0; }), -0);
assert.sameValue(assert.throwsValue(undefined, function () { throw undefined; }), undefined);

function DerivedError() {}
DerivedError.prototype = Object.create(TypeError.prototype);
DerivedError.prototype.constructor = DerivedError;
var derived = new DerivedError();
assert.sameValue(assert.throwsInstanceOf(function () { throw derived; }, TypeError), derived);
assert.sameValue(assert.throwsInstanceOf(function () { throw derived; }, DerivedError), derived);

var returned = assert.throws(TypeError, function () { throw new TypeError("returned"); });
assert.sameValue(returned.message, "returned");
var derivedReturned = assert.throws(DerivedError, function () { throw derived; });
assert.sameValue(derivedReturned, derived);
`
	if got := runTest262Assert(t, source); got.Status != test262Passed {
		t.Fatalf("throw assertions should accept exact values and compatible instances: %#v", got)
	}
}

func TestTest262BuiltinAssertThrowAssertionsRejectMismatches(t *testing.T) {
	cases := map[string]string{
		"throwsPrimitiveMismatch": "assert.throwsValue(1, function () { throw 2; });",
		"throwsNaNMismatch":       "assert.throwsValue(0, function () { throw NaN; });",
		"throwsSignedZeroMismatch": "assert.throwsValue(0, function () { throw -0; });",
		"throwsValueNoThrow":      "assert.throwsValue(undefined, function () {});",
		"throwsInstanceMismatch":  "assert.throwsInstanceOf(function () { throw new RangeError(); }, TypeError);",
		"throwsInstancePrimitive": "assert.throwsInstanceOf(function () { throw 'value'; }, Error);",
		"throwsInstanceNoThrow":   "assert.throwsInstanceOf(function () {}, Error);",
		"throwsWrongPrimitive":    "assert.throws(TypeError, function () { throw 'value'; });",
	}
	for name, source := range cases {
		t.Run(name, func(t *testing.T) {
			if got := runTest262Assert(t, source); got.Status != test262Failed {
				t.Fatalf("mismatched throw assertion must fail, got %#v", got)
			}
		})
	}
}

func TestTest262BuiltinAssertThrowAssertionsRejectInvalidArguments(t *testing.T) {
	cases := map[string]string{
		"throwsValueCallback":       "assert.throwsValue(1, 1);",
		"throwsInstanceCallback":    "assert.throwsInstanceOf(1, TypeError);",
		"throwsInstanceConstructor": "assert.throwsInstanceOf(function () {}, 1);",
		"throwsWrongConstructor":    "assert.throws(function () {}, function () { throw new Error(); });",
		"throwsNonConstructor":      "assert.throws((() => {}), function () { throw new Error(); });",
	}
	for name, source := range cases {
		t.Run(name, func(t *testing.T) {
			if got := runTest262Assert(t, source); got.Status != test262Failed {
				t.Fatalf("invalid throw assertion arguments must fail, got %#v", got)
			}
		})
	}
}

func TestTest262BuiltinAssertUtilityHelpers(t *testing.T) {
	source := `
assert.sameValue(isNegativeZero(-0), true);
assert.sameValue(isNegativeZero(0), false);
assert.sameValue(isPrimitive(null), true);
assert.sameValue(isPrimitive(function () {}), false);
assert.sameValue(compareArray([1, NaN, -0], [1, NaN, -0]), true);
assert.sameValue(compareArray([1], [1, 2]), false);
assert.sameValue(compareArray.format([1, 2]), "[1, 2]");
`
	if got := runTest262Assert(t, source); got.Status != test262Passed {
		t.Fatalf("Test262 assertion utility helpers should behave as expected: %#v", got)
	}
}


func TestTest262BuiltinAssertFormattingHelpers(t *testing.T) {
	source := `
assert.sameValue(assert._isSameValue(NaN, NaN), true);
assert.sameValue(assert._isSameValue(0, -0), false);
assert.sameValue(assert._isSameValue("x", "x"), true);
assert.sameValue(assert._formatIdentityFreeValue("text"), '"text"');
assert.sameValue(assert._formatIdentityFreeValue(12n), "12n");
assert.sameValue(assert._formatIdentityFreeValue(-0), "-0");
assert.sameValue(assert._formatIdentityFreeValue(0), "0");
assert.sameValue(assert._formatIdentityFreeValue(null), "null");
assert.sameValue(assert._formatIdentityFreeValue(undefined), "undefined");
assert.sameValue(assert._formatIdentityFreeValue(true), "true");
assert.sameValue(assert._toString(Symbol("tag")), "Symbol(tag)");
assert.sameValue(assert._toString({ toString: function () { return "custom"; } }), "custom");
assert.sameValue(assert._toString({ toString: function () { throw new TypeError("coercion"); } }), "[object Object]");
`
	if got := runTest262Assert(t, source); got.Status != test262Passed {
		t.Fatalf("pinned Test262 formatting helpers should behave as expected: %#v", got)
	}
}

func TestTest262BuiltinAssertSameValueDiagnostics(t *testing.T) {
	cases := []struct {
		name string
		source string
		want string
	}{
		{name: "signedZero", source: "assert.sameValue(0, -0);", want: "Expected SameValue(«0», «-0») to be true"},
		{name: "notSameValue", source: "assert.notSameValue(NaN, NaN);", want: "Expected SameValue(«NaN», «NaN») to be false"},
		{name: "customMessage", source: "assert.sameValue(1, 2, 'custom detail');", want: "custom detail Expected SameValue(«1», «2») to be true"},
		{name: "comparisonThrows", source: "assert._isSameValue = function () { throw new TypeError('comparison'); }; assert.sameValue(1, 2);", want: "_isSameValue operation threw"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := runTest262Assert(t, tc.source)
			if got.Status != test262Failed || !containsTest262Text(got.Reason, tc.want) {
				t.Fatalf("expected failure containing %q, got %#v", tc.want, got)
			}
		})
	}
}

func TestTest262BuiltinAssertCompareArrayDiagnostics(t *testing.T) {
	cases := []struct {
		name string
		source string
		want string
	}{
		{name: "mismatch", source: "assert.compareArray([1], [2], 'detail');", want: "Actual [1] and expected [2] should have the same contents. detail"},
		{name: "actualPrimitive", source: "assert.compareArray(1, []);", want: "Actual argument [1] shouldn't be primitive."},
		{name: "expectedPrimitive", source: "assert.compareArray([], null);", want: "Expected argument [null] shouldn't be primitive."},
		{name: "actualSymbol", source: "assert.compareArray(Symbol('x'), []);", want: "Actual argument [Symbol(x)] shouldn't be primitive."},
		{name: "expectedSymbol", source: "assert.compareArray([], Symbol('x'));", want: "Expected argument [Symbol(x)] shouldn't be primitive."},
		{name: "symbolMessage", source: "assert.compareArray([1], [2], Symbol('detail'));", want: "Symbol(detail)"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := runTest262Assert(t, tc.source)
			if got.Status != test262Failed || !containsTest262Text(got.Reason, tc.want) {
				t.Fatalf("expected failure containing %q, got %#v", tc.want, got)
			}
		})
	}
}

func TestTest262BuiltinAssertThrowsDiagnostics(t *testing.T) {
	cases := []struct {
		name string
		source string
		want string
	}{
		{name: "primitiveThrown", source: "assert.throws(TypeError, function () { throw 1; });", want: "Thrown value was not an object!"},
		{name: "differentConstructorNames", source: "assert.throws(TypeError, function () { throw new RangeError(); });", want: "Expected a TypeError but got a RangeError"},
		{name: "sameConstructorName", source: "var First = function SameError() {}; var Second = function SameError() {}; assert.throws(Second, function () { throw new First(); });", want: "different error constructor with the same name"},
		{name: "noThrow", source: "assert.throws(TypeError, function () {});", want: "Expected a TypeError to be thrown but no exception was thrown at all"},
		{name: "customMessage", source: "assert.throws(TypeError, function () { throw new RangeError(); }, 'custom context');", want: "custom context Expected a TypeError but got a RangeError"},
		{name: "invalidArguments", source: "assert.throws(TypeError, 1);", want: "assert.throws requires two arguments: the error constructor and a function to run"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := runTest262Assert(t, tc.source)
			if got.Status != test262Failed || !containsTest262Text(got.Reason, tc.want) {
				t.Fatalf("expected failure containing %q, got %#v", tc.want, got)
			}
		})
	}
}

func TestTest262BuiltinAssertThrowsMissingConstructor(t *testing.T) {
	for _, source := range []string{
		"assert.throws(TypeError, function () { throw Object.create(null); });",
		"assert.throws(TypeError, function () { throw { constructor: null }; });",
	} {
		got := runTest262Assert(t, source)
		if got.Status != test262Failed || !containsTest262Text(got.Reason, "Expected a TypeError but got a undefined") {
			t.Fatalf("missing constructor must produce an assertion diagnostic, got %#v", got)
		}
	}
}

func TestTest262BuiltinAssertThrowsConstructorReadOnce(t *testing.T) {
	source := `
var reads = 0;
var thrown = { get constructor() { reads++; return RangeError; } };
try {
    assert.throws(TypeError, function () { throw thrown; });
} catch (error) {
    assert.sameValue(reads, 1);
    assert.sameValue(error.message, "Expected a TypeError but got a RangeError");
}
assert.sameValue(reads, 1);
`
	if got := runTest262Assert(t, source); got.Status != test262Passed {
		t.Fatalf("expected a single constructor read, got %#v", got)
	}
}

func TestTest262BuiltinAssertFormattingThrownNull(t *testing.T) {
	source := `
var value = { toString: function () { throw null; } };
var caught = false;
try { assert._toString(value); } catch (error) {
    caught = true;
    assert.sameValue(error, null);
}
assert.sameValue(caught, true);
`
	if got := runTest262Assert(t, source); got.Status != test262Passed {
		t.Fatalf("expected original thrown value, got %#v", got)
	}
}

func TestTest262BuiltinAssertFormattingThrownPrimitive(t *testing.T) {
	source := `
[undefined, 0, false, "failure"].forEach(function (value) {
    var caught = false;
    try {
        assert._toString({ toString: function () { throw value; } });
    } catch (error) {
        caught = true;
        assert.sameValue(error, value);
    }
    assert.sameValue(caught, true);
});
`
	if got := runTest262Assert(t, source); got.Status != test262Passed {
		t.Fatalf("expected original primitive exceptions, got %#v", got)
	}
}

func TestTest262BuiltinAssertThrowExtensions(t *testing.T) {
	source := `
var token = {};
var calls = 0;
assert.sameValue(assert.throwsValue(token, function () { calls++; throw token; }), token);
assert.sameValue(calls, 1);
assert.sameValue(assert.throwsValue(-0, function () { throw -0; }), -0);
assert.sameValue(assert.throwsValue(NaN, function () { throw NaN; }), NaN);
assert.sameValue(assert.throwsValue(undefined, function () { throw undefined; }), undefined);
var error = new TypeError("expected");
assert.sameValue(assert.throwsInstanceOf(function () { throw error; }, Error), error);
assert.sameValue(assert.throwsInstanceOf(function () { throw error; }, TypeError), error);
`
	if got := runTest262Assert(t, source); got.Status != test262Passed {
		t.Fatalf("throw extensions should preserve values and identity: %#v", got)
	}
}

func TestTest262BuiltinAssertThrowExtensionFailures(t *testing.T) {
	cases := []struct {
		name, source, want string
	}{
		{"valueNoThrow", "assert.throwsValue(undefined, function () {});", "Expected callback to throw"},
		{"valueSignedZero", "assert.throwsValue(0, function () { throw -0; });", "Thrown value does not match expected value"},
		{"valueIdentity", "assert.throwsValue({}, function () { throw {}; });", "Thrown value does not match expected value"},
		{"instanceNoThrow", "assert.throwsInstanceOf(function () {}, Error);", "Expected callback to throw"},
		{"instanceMismatch", "assert.throwsInstanceOf(function () { throw new RangeError(); }, TypeError);", "Thrown value is not an instance"},
		{"customMessage", "assert.throwsValue(1, function () { throw 2; }, 'detail');", "detail"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := runTest262Assert(t, tc.source)
			if got.Status != test262Failed || !containsTest262Text(got.Reason, tc.want) {
				t.Fatalf("expected failure containing %q, got %#v", tc.want, got)
			}
		})
	}
}

func TestTest262BuiltinAssertThrowExtensionArguments(t *testing.T) {
	cases := []struct {
		name, source, want string
	}{
		{"valueCallback", "assert.throwsValue(1, null);", "assert.throwsValue callback must be callable"},
		{"instanceCallback", "assert.throwsInstanceOf(null, Error);", "assert.throwsInstanceOf requires a callback and constructor"},
		{"instanceConstructor", "assert.throwsInstanceOf(function () {}, null);", "assert.throwsInstanceOf requires a callback and constructor"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := runTest262Assert(t, tc.source)
			if got.Status != test262Failed || !containsTest262Text(got.Reason, tc.want) {
				t.Fatalf("expected failure containing %q, got %#v", tc.want, got)
			}
		})
	}
}

func TestTest262BuiltinAssertFailDiagnostics(t *testing.T) {
	cases := []struct {
		name, source, want string
	}{
		{"default", "assert.fail();", "Test262 assertion failed"},
		{"empty", "assert.fail('');", ""},
		{"number", "assert.fail(42);", "42"},
		{"null", "assert.fail(null);", "null"},
		{"custom", "assert.fail('custom failure');", "custom failure"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := runTest262Assert(t, tc.source)
			if got.Status != test262Failed || !containsTest262Text(got.Reason, tc.want) {
				t.Fatalf("expected failure containing %q, got %#v", tc.want, got)
			}
		})
	}
}

func TestTest262BuiltinAssertFailMessageValues(t *testing.T) {
	source := `
var cases = [
    [undefined, "Test262 assertion failed"],
    ["", ""],
    [null, "null"],
    [42, "42"],
    [false, "false"],
    [Symbol("detail"), "Symbol(detail)"]
];
cases.forEach(function (entry) {
    var caught = false;
    try { assert.fail(entry[0]); } catch (error) {
        caught = true;
        assert.sameValue(error.message, entry[1]);
    }
    assert.sameValue(caught, true);
});
`;
	if got := runTest262Assert(t, source); got.Status != test262Passed {
		t.Fatalf("assert.fail should preserve the converted message: %#v", got)
	}
}

func TestTest262BuiltinAssertSameValueMessageValues(t *testing.T) {
	source := `
var cases = [
    [undefined, "Expected SameValue(«0», «-0») to be true"],
    ["context", "context Expected SameValue(«0», «-0») to be true"],
    ["", " Expected SameValue(«0», «-0») to be true"]
];
cases.forEach(function (entry) {
    var caught = false;
    try { assert.sameValue(0, -0, entry[0]); } catch (error) {
        caught = true;
        assert.sameValue(error.message, entry[1]);
    }
    assert.sameValue(caught, true);
});
`
	if got := runTest262Assert(t, source); got.Status != test262Passed {
		t.Fatalf("sameValue should preserve diagnostic messages: %#v", got)
	}
}

func TestTest262BuiltinAssertNotSameValueMessageValues(t *testing.T) {
	source := `
var cases = [
    [undefined, "Expected SameValue(«NaN», «NaN») to be false"],
    ["context", "context Expected SameValue(«NaN», «NaN») to be false"],
    ["", " Expected SameValue(«NaN», «NaN») to be false"]
];
cases.forEach(function (entry) {
    var caught = false;
    try { assert.notSameValue(NaN, NaN, entry[0]); } catch (error) {
        caught = true;
        assert.sameValue(error.message, entry[1]);
    }
    assert.sameValue(caught, true);
});
`
	if got := runTest262Assert(t, source); got.Status != test262Passed {
		t.Fatalf("notSameValue should preserve diagnostic messages: %#v", got)
	}
}

func TestTest262BuiltinAssertCallableMessageValues(t *testing.T) {
	source := `
var cases = [
    [undefined, "Expected true but got false"],
    ["context", "context"],
    ["", ""]
];
cases.forEach(function (entry) {
    var caught = false;
    try { assert(false, entry[0]); } catch (error) {
        caught = true;
        assert.sameValue(error.message, entry[1]);
    }
    assert.sameValue(caught, true);
});
`
	if got := runTest262Assert(t, source); got.Status != test262Passed {
		t.Fatalf("assert should preserve diagnostic messages: %#v", got)
	}
}

func TestTest262BuiltinAssertCompareArrayMessageValues(t *testing.T) {
	source := `
var cases = [
    [undefined, "Actual [1] and expected [2] should have the same contents. "],
    ["", "Actual [1] and expected [2] should have the same contents. "],
    ["context", "Actual [1] and expected [2] should have the same contents. context"],
    [Symbol("detail"), "Actual [1] and expected [2] should have the same contents. Symbol(detail)"]
];
cases.forEach(function (entry) {
    var caught = false;
    try { assert.compareArray([1], [2], entry[0]); } catch (error) {
        caught = true;
        assert.sameValue(error.message, entry[1]);
    }
    assert.sameValue(caught, true);
});
`
	if got := runTest262Assert(t, source); got.Status != test262Passed {
		t.Fatalf("compareArray should preserve diagnostic messages: %#v", got)
	}
}

func TestTest262BuiltinAssertThrowsMessageValues(t *testing.T) {
	source := `
var cases = [
    [undefined, "Expected a TypeError to be thrown but no exception was thrown at all"],
    ["", " Expected a TypeError to be thrown but no exception was thrown at all"],
    ["context", "context Expected a TypeError to be thrown but no exception was thrown at all"]
];
cases.forEach(function (entry) {
    var caught = false;
    try { assert.throws(TypeError, function () {}, entry[0]); } catch (error) {
        caught = true;
        assert.sameValue(error.message, entry[1]);
    }
    assert.sameValue(caught, true);
});
`
	if got := runTest262Assert(t, source); got.Status != test262Passed {
		t.Fatalf("assert.throws should preserve diagnostic message prefixes: %#v", got)
	}
}

func TestTest262BuiltinAssertThrowsMismatchMessages(t *testing.T) {
	source := `
function Other() {}
var cases = [
    [function () { throw 1; }, "Thrown value was not an object!"],
    [function () { throw null; }, "Thrown value was not an object!"],
    [function () { throw new Other(); }, "Expected a TypeError but got a Other"]
];
cases.forEach(function (entry) {
    var caught = false;
    try { assert.throws(TypeError, entry[0], "detail"); } catch (error) {
        caught = true;
        assert.sameValue(error.message, "detail " + entry[1]);
    }
    assert.sameValue(caught, true);
});
`
	if got := runTest262Assert(t, source); got.Status != test262Passed {
		t.Fatalf("assert.throws should preserve mismatch diagnostics: %#v", got)
	}
}
