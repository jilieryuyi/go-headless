package headlessjs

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
/* Project-maintained bounded subset aligned with the pinned Test262 harness. */
function isNegativeZero(value) { return value === 0 && 1 / value === -Infinity; }
function isPrimitive(value) { return !value || (typeof value !== "object" && typeof value !== "function"); }
function formatIdentityFreeValue(value) {
    switch (value === null ? "null" : typeof value) {
    case "string":
        return typeof JSON !== "undefined" ? JSON.stringify(value) : '"' + value + '"';
    case "bigint":
        return String(value) + "n";
    case "number":
        if (isNegativeZero(value)) return "-0";
        return String(value);
    case "boolean":
    case "undefined":
    case "null":
        return String(value);
    }
}
function formatSimpleValue(value) {
    var basic = formatIdentityFreeValue(value);
    if (basic) return basic;
    try {
        return String(value);
    } catch (error) {
        if (error != null && error.name === "TypeError") return Object.prototype.toString.call(value);
        throw error;
    }
}
function compareArray(actual, expected) {
    if (isPrimitive(actual) || isPrimitive(expected) || actual.length !== expected.length) return false;
    for (var i = 0; i < actual.length; i++) if (!assert._isSameValue(expected[i], actual[i])) return false;
    return true;
}
compareArray.format = function (arrayLike) {
    return "[" + Array.prototype.map.call(arrayLike, String).join(", ") + "]";
};
var assert = function assert(mustBeTrue, message) {
    if (mustBeTrue === true) return;
    if (message === undefined) message = "Expected true but got " + assert._toString(mustBeTrue);
    throw new Test262Error(message);
};
assert.fail = function fail(message) {
    throw new Test262Error(message === undefined ? "Test262 assertion failed" : String(message));
};
assert._isSameValue = function (actual, expected) {
    if (actual === expected) return actual !== 0 || 1 / actual === 1 / expected;
    return actual !== actual && expected !== expected;
};
assert.sameValue = function sameValue(actual, expected, message) {
    try {
        if (assert._isSameValue(actual, expected)) return;
    } catch (error) {
        throw new Test262Error(message + " (_isSameValue operation threw) " + error);
    }
    if (message === undefined) message = "";
    else message += " ";
    message += "Expected SameValue(«" + assert._toString(actual) + "», «" + assert._toString(expected) + "») to be true";
    throw new Test262Error(message);
};
assert.notSameValue = function notSameValue(actual, unexpected, message) {
    if (!assert._isSameValue(actual, unexpected)) return;
    if (message === undefined) message = "";
    else message += " ";
    message += "Expected SameValue(«" + assert._toString(actual) + "», «" + assert._toString(unexpected) + "») to be false";
    throw new Test262Error(message);
};
assert.throws = function throws(expectedError, callback, message) {
    if (typeof expectedError !== "function" || typeof callback !== "function") {
        throw new Test262Error("assert.throws requires two arguments: the error constructor and a function to run");
    }
    if (message === undefined) message = "";
    else message += " ";
    try {
        callback();
    } catch (thrown) {
        if (thrown === null || typeof thrown !== "object") {
            message += "Thrown value was not an object!";
            throw new Test262Error(message);
        }
        var actualConstructor = thrown.constructor;
        if (actualConstructor !== expectedError) {
            var expectedName = expectedError.name;
            var actualName = actualConstructor == null ? undefined : actualConstructor.name;
            if (expectedName === actualName) {
                message += "Expected a " + expectedName + " but got a different error constructor with the same name";
            } else {
                message += "Expected a " + expectedName + " but got a " + actualName;
            }
            throw new Test262Error(message);
        }
        return thrown;
    }
    message += "Expected a " + expectedError.name + " to be thrown but no exception was thrown at all";
    throw new Test262Error(message);
};
assert.throwsValue = function throwsValue(expectedValue, callback, message) {
    if (typeof callback !== "function") throw new TypeError("assert.throwsValue callback must be callable");
    var thrown = false, thrownValue;
    try { callback(); } catch (error) { thrown = true; thrownValue = error; }
    if (!thrown) throw new Test262Error(message === undefined ? "Expected callback to throw" : String(message));
    if (!assert._isSameValue(thrownValue, expectedValue)) throw new Test262Error(message === undefined ? "Thrown value does not match expected value" : String(message));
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
    message = message === undefined ? "" : message;
    if (typeof message === "symbol") message = message.toString();
    if (isPrimitive(actual)) throw new Test262Error("Actual argument [" + String(actual) + "] shouldn't be primitive. " + String(message));
    if (isPrimitive(expected)) throw new Test262Error("Expected argument [" + String(expected) + "] shouldn't be primitive. " + String(message));
    if (compareArray(actual, expected)) return;
    throw new Test262Error("Actual " + compareArray.format(actual) + " and expected " + compareArray.format(expected) + " should have the same contents. " + String(message));
};
assert._formatIdentityFreeValue = formatIdentityFreeValue;
assert._toString = formatSimpleValue;
`;
