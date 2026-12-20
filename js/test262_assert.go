package goja

// test262BuiltinInclude returns the project-maintained, deliberately bounded
// source for a well-known Test262 include. Caller-provided sources take
// precedence in the executor.
func test262BuiltinInclude(name string) (string, bool) {
	switch name {
	case "sta.js":
		return test262STASource, true
	case "assert.js":
		return test262AssertSource, true
	default:
		return "", false
	}
}

const test262STASource = `
// Copyright (c) 2012 Ecma International. All rights reserved.
// This code is governed by the BSD license found in the LICENSE file.
function Test262Error(message) {
    if (!(this instanceof Test262Error)) return new Test262Error(message);
    this.message = message || "";
}
Test262Error.prototype.toString = function () {
    return "Test262Error: " + this.message;
};
Test262Error.thrower = function (message) {
    throw new Test262Error(message);
};
function $DONOTEVALUATE() {
    throw "Test262: This statement should not be evaluated.";
}
`


const test262AssertSource = \`
/* Project-maintained bounded subset aligned with Test262 harness/assert.js. */
function isNegativeZero(value) { return value === 0 && 1 / value === -Infinity; }
function isPrimitive(value) { return !value || (typeof value !== "object" && typeof value !== "function"); }
function compareArray(actual, expected) {
    if (isPrimitive(actual) || isPrimitive(expected) || actual.length !== expected.length) return false;
    for (var i = 0; i < actual.length; i++) if (!Object.is(actual[i], expected[i])) return false;
    return true;
}
compareArray.format = function (arrayLike) {
    return "[" + Array.prototype.map.call(arrayLike, String).join(", ") + "]";
};
var assert = function assert(mustBeTrue, message) {
    if (mustBeTrue !== true) throw new Test262Error(message === undefined ? "Expected true but got " + String(mustBeTrue) : String(message));
};
assert.fail = function fail(message) {
    throw new Test262Error(message === undefined ? "Test262 assertion failed" : String(message));
};
assert.sameValue = function sameValue(actual, expected, message) {
    if (!Object.is(actual, expected)) throw new Test262Error(message === undefined ? "Expected SameValue equality" : String(message));
};
assert.notSameValue = function notSameValue(actual, unexpected, message) {
    if (Object.is(actual, unexpected)) throw new Test262Error(message === undefined ? "Expected values to differ" : String(message));
};
assert.throws = function throws(expectedError, callback, message) {
    if (typeof expectedError !== "function" || typeof callback !== "function") throw new Test262Error("assert.throws requires an error constructor and a callback");
    var thrown = false, thrownValue;
    try { callback(); } catch (error) { thrown = true; thrownValue = error; }
    if (!thrown) throw new Test262Error(message === undefined ? "Expected callback to throw" : String(message));
    if (thrownValue === null || typeof thrownValue !== "object" || thrownValue.constructor !== expectedError) {
        throw new Test262Error(message === undefined ? "Thrown value has an unexpected error constructor" : String(message));
    }
    return thrownValue;
};
assert.throwsValue = function throwsValue(expectedValue, callback, message) {
    if (typeof callback !== "function") throw new TypeError("assert.throwsValue callback must be callable");
    var thrown = false, thrownValue;
    try { callback(); } catch (error) { thrown = true; thrownValue = error; }
    if (!thrown) throw new Test262Error(message === undefined ? "Expected callback to throw" : String(message));
    if (!Object.is(thrownValue, expectedValue)) throw new Test262Error(message === undefined ? "Thrown value does not match expected value" : String(message));
    return thrownValue;
};
assert.throwsInstanceOf = function throwsInstanceOf(callback, expectedError, message) {
    if (typeof callback !== "function" || typeof expectedError !== "function") throw new TypeError("assert.throwsInstanceOf requires a callback and constructor");
    var thrown = false, thrownValue;
    try { callback(); } catch (error) { thrown = true; thrownValue = error; }
    if (!thrown) throw new Test262Error(message === undefined ? "Expected callback to throw" : String(message));
    if (!(thrownValue instanceof expectedError)) throw new Test262Error(message === undefined ? "Thrown value is not an instance of the expected error" : String(message));
    return thrownValue;
};
assert.compareArray = function assertCompareArray(actual, expected, message) {
    if (isPrimitive(actual) || isPrimitive(expected)) throw new Test262Error(message === undefined ? "compareArray arguments must be array-like objects" : String(message));
    if (!compareArray(actual, expected)) throw new Test262Error(message === undefined ? "Array-like values differ: " + compareArray.format(actual) + " vs " + compareArray.format(expected) : String(message));
};
\`;
