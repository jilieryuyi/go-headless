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

const test262AssertSource = `
// Project-maintained synchronous subset of Test262 harness assert.js.
var assert = function assert(condition, message) {
    if (!condition) {
        throw new Error(message === undefined ? "Test262 assertion failed" : String(message));
    }
};
assert.fail = function fail(message) {
    throw new Error(message === undefined ? "Test262 assertion failed" : String(message));
};
assert.sameValue = function sameValue(actual, expected, message) {
    if (!Object.is(actual, expected)) {
        throw new Error(message === undefined ? "Expected SameValue equality" : String(message));
    }
};
assert.notSameValue = function notSameValue(actual, unexpected, message) {
    if (Object.is(actual, unexpected)) {
        throw new Error(message === undefined ? "Expected values to differ" : String(message));
    }
};
assert.throws = function throws(expectedError, callback, message) {
    if (typeof expectedError !== "function") {
        throw new TypeError("assert.throws expectedError must be a constructor");
    }
    if (typeof callback !== "function") {
        throw new TypeError("assert.throws callback must be callable");
    }
    var thrown = false;
    var thrownValue;
    try {
        callback();
    } catch (error) {
        thrown = true;
        thrownValue = error;
    }
    if (!thrown) {
        throw new Error(message === undefined ? "Expected callback to throw" : String(message));
    }
    if (!(thrownValue instanceof expectedError)) {
        throw new Error(message === undefined ? "Thrown value has an unexpected error type" : String(message));
    }
    return thrownValue;
};
assert.throwsValue = function throwsValue(expectedValue, callback, message) {
    if (typeof callback !== "function") {
        throw new TypeError("assert.throwsValue callback must be callable");
    }
    var thrown = false;
    var thrownValue;
    try {
        callback();
    } catch (error) {
        thrown = true;
        thrownValue = error;
    }
    if (!thrown) {
        throw new Error(message === undefined ? "Expected callback to throw" : String(message));
    }
    if (!Object.is(thrownValue, expectedValue)) {
        throw new Error(message === undefined ? "Thrown value does not match expected value" : String(message));
    }
    return thrownValue;
};
assert.throwsInstanceOf = function throwsInstanceOf(callback, expectedError, message) {
    if (typeof callback !== "function") {
        throw new TypeError("assert.throwsInstanceOf callback must be callable");
    }
    if (typeof expectedError !== "function") {
        throw new TypeError("assert.throwsInstanceOf expectedError must be a constructor");
    }
    var thrown = false;
    var thrownValue;
    try {
        callback();
    } catch (error) {
        thrown = true;
        thrownValue = error;
    }
    if (!thrown) {
        throw new Error(message === undefined ? "Expected callback to throw" : String(message));
    }
    if (!(thrownValue instanceof expectedError)) {
        throw new Error(message === undefined ? "Thrown value is not an instance of the expected error" : String(message));
    }
    return thrownValue;
};
assert.compareArray = function compareArray(actual, expected, message) {
    if (actual === null || expected === null ||
        actual === undefined || expected === undefined ||
        actual.length !== expected.length) {
        throw new Error(message === undefined ? "Array lengths differ" : String(message));
    }
    for (var i = 0; i < actual.length; i++) {
        if (!Object.is(actual[i], expected[i])) {
            throw new Error(message === undefined ? "Array values differ at index " + i : String(message));
        }
    }
};
`
