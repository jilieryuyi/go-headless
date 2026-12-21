package headlessjs

import (
	"strings"
	"testing"
)

func newTest262HostRuntime(t *testing.T) *Runtime {
	t.Helper()
	r := New()
	if err := installTest262Host(r); err != nil {
		t.Fatal(err)
	}
	return r
}

func TestTest262HostGlobalReferencesCurrentRuntime(t *testing.T) {
	r := newTest262HostRuntime(t)
	got, err := r.RunString("$262.global === globalThis")
	if err != nil || !got.ToBoolean() {
		t.Fatalf("$262.global must be the current global object: value=%v err=%v", got, err)
	}
}

func TestTest262HostEvalScriptSharesGlobalEnvironment(t *testing.T) {
	r := newTest262HostRuntime(t)
	got, err := r.RunString("$262.evalScript('var test262HostValue = 42'); test262HostValue")
	if err != nil || got.ToInteger() != 42 {
		t.Fatalf("evalScript did not share the global environment: value=%v err=%v", got, err)
	}
}

func TestTest262HostEvalScriptPropagatesJavaScriptException(t *testing.T) {
	r := newTest262HostRuntime(t)
	_, err := r.RunString("$262.evalScript(\"throw new TypeError('host boom')\")")
	if err == nil || !strings.Contains(err.Error(), "host boom") {
		t.Fatalf("expected original JavaScript exception, got %v", err)
	}
}

func TestTest262HostEvalScriptRequiresString(t *testing.T) {
	r := newTest262HostRuntime(t)
	for _, source := range []string{"$262.evalScript()", "$262.evalScript(42)", "$262.evalScript(null)"} {
		if _, err := r.RunString(source); err == nil || !strings.Contains(err.Error(), "TypeError") {
			t.Errorf("expected TypeError for %s, got %v", source, err)
		}
	}
}

func TestTest262HostGC(t *testing.T) {
	r := newTest262HostRuntime(t)
	got, err := r.RunString(`
		typeof $262.gc === "function" &&
		$262.gc() === undefined &&
		$262.gc() === undefined
	`)
	if err != nil || !got.ToBoolean() {
		t.Fatalf("$262.gc must trigger host garbage collection and return undefined: value=%v err=%v", got, err)
	}
}

func TestTest262HostDetachArrayBuffer(t *testing.T) {
	r := newTest262HostRuntime(t)
	got, err := r.RunString(`
		var buffer = new ArrayBuffer(8);
		var view = new Uint8Array(buffer);
		view[0] = 42;
		$262.detachArrayBuffer(buffer);
		buffer.byteLength === 0 &&
		view.length === 0 &&
		view.byteLength === 0
	`)
	if err != nil || !got.ToBoolean() {
		t.Fatalf("detachArrayBuffer must detach the buffer and its views: value=%v err=%v", got, err)
	}
}

func TestTest262HostDetachArrayBufferRejectsNonArrayBuffer(t *testing.T) {
	r := newTest262HostRuntime(t)
	for _, source := range []string{
		"$262.detachArrayBuffer()",
		"$262.detachArrayBuffer({})",
	} {
		if _, err := r.RunString(source); err == nil || !strings.Contains(err.Error(), "TypeError") {
			t.Errorf("expected TypeError for %s, got %v", source, err)
		}
	}
}

func TestTest262HostDetachArrayBufferIsIdempotent(t *testing.T) {
	r := newTest262HostRuntime(t)
	got, err := r.RunString(`
		var buffer = new ArrayBuffer(4);
		$262.detachArrayBuffer(buffer);
		$262.detachArrayBuffer(buffer);
		buffer.byteLength === 0
	`)
	if err != nil || !got.ToBoolean() {
		t.Fatalf("detaching an already detached buffer must remain harmless: value=%v err=%v", got, err)
	}
}

func TestTest262HostIsIsolatedPerRuntime(t *testing.T) {
	first := newTest262HostRuntime(t)
	second := newTest262HostRuntime(t)
	if _, err := first.RunString("$262.evalScript('var isolatedHostValue = 1')"); err != nil {
		t.Fatal(err)
	}
	got, err := second.RunString("typeof isolatedHostValue")
	if err != nil || got.String() != "undefined" {
		t.Fatalf("host state leaked between Runtime instances: value=%v err=%v", got, err)
	}
}


func TestTest262HostCreateRealmReturnsIndependentGlobal(t *testing.T) {
	parent := newTest262HostRuntime(t)
	got, err := parent.RunString(`
		var parentOnly = 1;
		var child = $262.createRealm();
		child.evalScript("var childOnly = 2");
		child.global !== globalThis &&
		child.global.childOnly === 2 &&
		typeof child.global.parentOnly === "undefined" &&
		typeof childOnly === "undefined"
	`)
	if err != nil || !got.ToBoolean() {
		t.Fatalf("createRealm must expose an isolated global: value=%v err=%v", got, err)
	}
}

func TestTest262HostCreateRealmIsolatesSiblings(t *testing.T) {
	r := newTest262HostRuntime(t)
	got, err := r.RunString(`
		var firstRealm = $262.createRealm();
		var secondRealm = $262.createRealm();
		firstRealm.evalScript("var realmMarker = 'first'");
		typeof secondRealm.global.realmMarker === "undefined"
	`)
	if err != nil || !got.ToBoolean() {
		t.Fatalf("sibling Realm globals must be isolated: value=%v err=%v", got, err)
	}
}

func TestTest262HostCreateRealmSupportsNestedCreation(t *testing.T) {
	r := newTest262HostRuntime(t)
	got, err := r.RunString(`
		var childRealm = $262.createRealm();
		var grandchildRealm = childRealm.createRealm();
		grandchildRealm.evalScript("var nestedRealmMarker = 42");
		grandchildRealm.global.nestedRealmMarker === 42 &&
		typeof childRealm.global.nestedRealmMarker === "undefined"
	`)
	if err != nil || !got.ToBoolean() {
		t.Fatalf("nested createRealm must create a new isolated Realm: value=%v err=%v", got, err)
	}
}

func TestTest262HostCreateRealmEvalScriptPropagatesException(t *testing.T) {
	r := newTest262HostRuntime(t)
	_, err := r.RunString(`
		var childRealm = $262.createRealm();
		childRealm.evalScript("throw new TypeError('realm boom')");
	`)
	if err == nil || !strings.Contains(err.Error(), "realm boom") || !strings.Contains(err.Error(), "TypeError") {
		t.Fatalf("expected original child-Realm JavaScript exception, got %v", err)
	}
}


func TestTest262HostCreateRealmHasIndependentIntrinsics(t *testing.T) {
	r := newTest262HostRuntime(t)
	got, err := r.RunString(`
		var childRealm = $262.createRealm();
		childRealm.global.Object !== Object &&
		childRealm.evalScript("Object.prototype") !== Object.prototype &&
		childRealm.evalScript("Array") !== Array
	`)
	if err != nil || !got.ToBoolean() {
		t.Fatalf("each Realm must own independent intrinsic objects: value=%v err=%v", got, err)
	}
}


func TestTest262HostCreateRealmEvalScriptPreservesReturnedObjectIdentity(t *testing.T) {
	r := newTest262HostRuntime(t)
	got, err := r.RunString(`
		var childRealm = $262.createRealm();
		var childObject = childRealm.evalScript("(function() { return { marker: 42 }; })()");
		childObject.marker === 42 &&
		childObject.constructor === childRealm.evalScript("Object") &&
		childObject !== ({ marker: 42 })
	`)
	if err != nil || !got.ToBoolean() {
		t.Fatalf("evalScript must preserve child-Realm object identity and prototype: value=%v err=%v", got, err)
	}
}

func TestTest262HostCreateRealmEvalScriptPreservesPrimitiveResults(t *testing.T) {
	r := newTest262HostRuntime(t)
	got, err := r.RunString(`
		var childRealm = $262.createRealm();
		childRealm.evalScript("42") === 42 &&
		childRealm.evalScript("'child realm'") === "child realm" &&
		typeof childRealm.evalScript("void 0") === "undefined"
	`)
	if err != nil || !got.ToBoolean() {
		t.Fatalf("evalScript must preserve primitive and undefined results: value=%v err=%v", got, err)
	}
}

func TestTest262HostCreateRealmEvalScriptPreservesThrownObjectIdentity(t *testing.T) {
	r := newTest262HostRuntime(t)
	got, err := r.RunString(`
		var childRealm = $262.createRealm();
		var childThrown = childRealm.evalScript("(function() { return new TypeError('realm identity'); })()");
		childRealm.global.childThrown = childThrown;
		var caught;
		try {
			childRealm.evalScript("throw childThrown");
		} catch (error) {
			caught = error;
		}
		caught === childThrown &&
		caught.constructor === childRealm.evalScript("TypeError") &&
		caught.message === "realm identity"
	`)
	if err != nil || !got.ToBoolean() {
		t.Fatalf("evalScript must preserve thrown child-Realm object identity: value=%v err=%v", got, err)
	}
}

func TestTest262HostEvalScriptPreservesThrownPrimitives(t *testing.T) {
	r := newTest262HostRuntime(t)
	got, err := r.RunString(`
		(function () {
			var sources = ["throw undefined", "throw null", "throw false", "throw 0", "throw 'marker'"];
			var values = [undefined, null, false, 0, "marker"];
			var hosts = [$262, $262.createRealm()];
			for (var h = 0; h < hosts.length; h++) {
				for (var i = 0; i < sources.length; i++) {
					var caught = false;
					try {
						hosts[h].evalScript(sources[i]);
					} catch (value) {
						caught = true;
						if (value !== values[i]) return false;
					}
					if (!caught) return false;
				}
			}
			return true;
		})()
	`)
	if err != nil || !got.ToBoolean() {
		t.Fatalf("evalScript must preserve thrown primitive values: value=%v err=%v", got, err)
	}
}

func TestTest262HostEvalScriptKeepsRealmStateAfterThrow(t *testing.T) {
	r := newTest262HostRuntime(t)
	got, err := r.RunString(`
		(function () {
			var child = $262.createRealm();
			child.evalScript("let hostLexical = 41; var hostGlobal = 1;");
			var caught = false;
			try {
				child.evalScript("hostLexical++; throw 'stop'");
			} catch (value) {
				caught = value === "stop";
			}
			return caught &&
				child.evalScript("hostLexical + hostGlobal") === 43 &&
				typeof hostLexical === "undefined" &&
				typeof hostGlobal === "undefined";
		})()
	`)
	if err != nil || !got.ToBoolean() {
		t.Fatalf("evalScript must retain isolated global state after a throw: value=%v err=%v", got, err)
	}
}

func TestTest262HostEvalScriptRecoversAfterSyntaxError(t *testing.T) {
	r := newTest262HostRuntime(t)
	got, err := r.RunString(`
		(function () {
			var child = $262.createRealm();
			child.evalScript("var existing = 41;");
			var caught = false;
			try {
				child.evalScript("var neverInitialized = ;");
			} catch (error) {
				caught = error instanceof child.global.SyntaxError;
			}
			return caught &&
				child.evalScript("existing + 1") === 42 &&
				child.evalScript("typeof neverInitialized") === "undefined";
		})()
	`)
	if err != nil || !got.ToBoolean() {
		t.Fatalf("evalScript must recover from child-Realm syntax errors: value=%v err=%v", got, err)
	}
}

func TestTest262HostEvalScriptPreservesLexicalBindingOnRedeclaration(t *testing.T) {
	r := newTest262HostRuntime(t)
	got, err := r.RunString(`
		(function () {
			var child = $262.createRealm();
			child.evalScript("let persistent = 42;");
			var caught = false;
			try {
				child.evalScript("let persistent = 7;");
			} catch (error) {
				caught = error instanceof child.global.SyntaxError;
			}
			return caught && child.evalScript("persistent") === 42 &&
				typeof persistent === "undefined";
		})()
	`)
	if err != nil || !got.ToBoolean() {
		t.Fatalf("failed redeclaration must preserve child-Realm lexical binding: value=%v err=%v", got, err)
	}
}

func TestTest262HostEvalScriptRejectsNonStringWithoutCoercion(t *testing.T) {
	r := newTest262HostRuntime(t)
	got, err := r.RunString(`
		(function () {
			var touched = false;
			var input = { toString: function () { touched = true; return "42"; } };
			var hosts = [$262, $262.createRealm()];
			var invalid = [undefined, null, false, 42, input];
			for (var h = 0; h < hosts.length; h++) {
				for (var i = 0; i < invalid.length; i++) {
					var caught = false;
					try {
						hosts[h].evalScript(invalid[i]);
					} catch (error) {
						caught = error instanceof hosts[h].global.TypeError;
					}
					if (!caught || touched) return false;
				}
			}
			return true;
		})()
	`)
	if err != nil || !got.ToBoolean() {
		t.Fatalf("evalScript must reject non-strings without coercion: value=%v err=%v", got, err)
	}
}

func TestTest262HostDetachArrayBufferRejectsViews(t *testing.T) {
	r := newTest262HostRuntime(t)
	got, err := r.RunString(`
		(function () {
			var buffer = new ArrayBuffer(4);
			var view = new Uint8Array(buffer);
			view[0] = 23;
			var caught = false;
			try {
				$262.detachArrayBuffer(view);
			} catch (error) {
				caught = error instanceof TypeError;
			}
			return caught && buffer.byteLength === 4 && view[0] === 23;
		})()
	`)
	if err != nil || !got.ToBoolean() {
		t.Fatalf("detachArrayBuffer must reject views without detaching their buffer: value=%v err=%v", got, err)
	}
}

func TestTest262HostDetachArrayBufferDetachesAllViews(t *testing.T) {
	r := newTest262HostRuntime(t)
	got, err := r.RunString(`
		(function () {
			var buffer = new ArrayBuffer(16);
			var bytes = new Uint8Array(buffer, 2, 4);
			var words = new Uint16Array(buffer, 4, 2);
			bytes[0] = 42;
			$262.detachArrayBuffer(buffer);
			return buffer.byteLength === 0 &&
				bytes.length === 0 && bytes.byteLength === 0 &&
				words.length === 0 && words.byteLength === 0;
		})()
	`)
	if err != nil || !got.ToBoolean() {
		t.Fatalf("detaching must invalidate all typed array views: value=%v err=%v", got, err)
	}
}

func TestTest262HostDetachArrayBufferInvalidatesDataView(t *testing.T) {
	r := newTest262HostRuntime(t)
	got, err := r.RunString(`
		(function () {
			var buffer = new ArrayBuffer(8);
			var view = new DataView(buffer, 2, 4);
			view.setUint8(0, 42);
			$262.detachArrayBuffer(buffer);
			var caught = false;
			try {
				view.getUint8(0);
			} catch (error) {
				caught = error instanceof TypeError;
			}
			return caught && buffer.byteLength === 0;
		})()
	`)
	if err != nil || !got.ToBoolean() {
		t.Fatalf("detached DataView access must throw TypeError: value=%v err=%v", got, err)
	}
}

func TestTest262HostDetachArrayBufferRejectsSharedArrayBuffer(t *testing.T) {
	r := newTest262HostRuntime(t)
	got, err := r.RunString(`
		(function () {
			var buffer = new SharedArrayBuffer(4);
			var view = new Uint8Array(buffer);
			view[0] = 42;
			var caught = false;
			try {
				$262.detachArrayBuffer(buffer);
			} catch (error) {
				caught = error instanceof TypeError;
			}
			return caught && buffer.byteLength === 4 && view[0] === 42;
		})()
	`)
	if err != nil || !got.ToBoolean() {
		t.Fatalf("shared buffers must not be detached: value=%v err=%v", got, err)
	}
}

func TestTest262HostEvalScriptReturnsCompletionValue(t *testing.T) {
	r := newTest262HostRuntime(t)
	got, err := r.RunString(`
		(function () {
			var child = $262.createRealm();
			return $262.evalScript("1; 2;") === 2 &&
				child.evalScript("3; 4;") === 4 &&
				$262.evalScript("") === undefined &&
				child.evalScript("") === undefined;
		})()
	`)
	if err != nil || !got.ToBoolean() {
		t.Fatalf("evalScript must return script completion values: value=%v err=%v", got, err)
	}
}

func TestTest262HostEvalScriptEmptyCompletionDoesNotReusePreviousValue(t *testing.T) {
	r := newTest262HostRuntime(t)
	got, err := r.RunString(`
		(function () {
			var hosts = [$262, $262.createRealm()];
			for (var i = 0; i < hosts.length; i++) {
				var host = hosts[i];
				if (host.evalScript("var completionMarker = 42; completionMarker") !== 42 ||
					host.evalScript("") !== undefined ||
					host.evalScript("var completionMarker;") !== undefined ||
					host.evalScript("completionMarker") !== 42) return false;
			}
			return true;
		})()
	`)
	if err != nil || !got.ToBoolean() {
		t.Fatalf("empty script completion must not reuse a previous value: value=%v err=%v", got, err)
	}
}

func TestTest262HostEvalScriptPreservesThrownObjectIdentity(t *testing.T) {
	r := newTest262HostRuntime(t)
	got, err := r.RunString(`
		(function () {
			var hosts = [$262, $262.createRealm()];
			for (var i = 0; i < hosts.length; i++) {
				var host = hosts[i];
				host.evalScript("var thrownMarker = { value: 42 };");
				var marker = host.evalScript("thrownMarker");
				var caught = false;
				try {
					host.evalScript("throw thrownMarker;");
				} catch (error) {
					caught = error === marker && error.value === 42;
				}
				if (!caught || host.evalScript("thrownMarker") !== marker) return false;
			}
			return true;
		})()
	`)
	if err != nil || !got.ToBoolean() {
		t.Fatalf("evalScript must preserve thrown object identity: value=%v err=%v", got, err)
	}
}

func TestTest262HostGCReturnsUndefined(t *testing.T) {
	r := newTest262HostRuntime(t)
	got, err := r.RunString(`
		(function () {
			var hosts = [$262, $262.createRealm()];
			for (var i = 0; i < hosts.length; i++) {
				var host = hosts[i];
				host.evalScript("var gcMarker = { value: 42 };");
				if (host.gc() !== undefined ||
					host.evalScript("gcMarker.value") !== 42) return false;
			}
			return true;
		})()
	`)
	if err != nil || !got.ToBoolean() {
		t.Fatalf("gc must return undefined and preserve reachable globals: value=%v err=%v", got, err)
	}
}

func TestTest262HostNestedRealmsKeepGlobalsSeparate(t *testing.T) {
	r := newTest262HostRuntime(t)
	got, err := r.RunString(`
		(function () {
			var child = $262.createRealm();
			var grandchild = child.createRealm();
			$262.evalScript("var realmMarker = 1;");
			child.evalScript("var realmMarker = 2;");
			grandchild.evalScript("var realmMarker = 3;");
			return $262.evalScript("realmMarker") === 1 &&
				child.evalScript("realmMarker") === 2 &&
				grandchild.evalScript("realmMarker") === 3 &&
				$262.global !== child.global && child.global !== grandchild.global &&
				$262.global !== grandchild.global;
		})()
	`)
	if err != nil || !got.ToBoolean() {
		t.Fatalf("nested Realms must have separate globals: value=%v err=%v", got, err)
	}
}

func TestTest262HostEvalScriptFunctionPersists(t *testing.T) {
	r := newTest262HostRuntime(t)
	got, err := r.RunString(`
		(function () {
			var hosts = [$262, $262.createRealm()];
			for (var i = 0; i < hosts.length; i++) {
				var host = hosts[i];
				host.evalScript("var counter = 0; function increment() { return ++counter; }");
				var increment = host.evalScript("increment");
				var first = increment();
				if (first !== 1) throw new Error("realm " + i + ": first increment = " + first);
				var second = host.evalScript("increment()");
				if (second !== 2) throw new Error("realm " + i + ": second increment = " + second);
				var counter = host.evalScript("counter");
				if (counter !== 2) throw new Error("realm " + i + ": counter = " + counter);
			}
			return true;
		})()
	`)
	if err != nil || !got.ToBoolean() {
		t.Fatalf("evalScript functions must retain their Realm globals: value=%v err=%v", got, err)
	}
}

func TestTest262HostEvalScriptThrownFunctionRetainsState(t *testing.T) {
	r := newTest262HostRuntime(t)
	got, err := r.RunString(`
		(function () {
			var hosts = [$262, $262.createRealm()];
			for (var i = 0; i < hosts.length; i++) {
				var host = hosts[i];
				var fn;
				try {
					host.evalScript("var thrownCounter = 0; throw function () { return ++thrownCounter; };");
				} catch (error) {
					fn = error;
				}
				if (typeof fn !== "function") throw new Error("realm " + i + ": not a function");
				var first = fn();
				if (first !== 1) throw new Error("realm " + i + ": first call = " + first);
				var counter = host.evalScript("thrownCounter");
				if (counter !== 1) throw new Error("realm " + i + ": counter = " + counter);
				var second = fn();
				if (second !== 2) throw new Error("realm " + i + ": second call = " + second);
			}
			return true;
		})()
	`)
	if err != nil || !got.ToBoolean() {
		t.Fatalf("thrown functions must retain their Realm state: value=%v err=%v", got, err)
	}
}

func TestTest262HostEvalScriptReturnedObjectIdentity(t *testing.T) {
	r := newTest262HostRuntime(t)
	got, err := r.RunString(`
		(function () {
			var hosts = [$262, $262.createRealm()];
			for (var i = 0; i < hosts.length; i++) {
				var host = hosts[i];
				var obj = host.evalScript("var returnedMarker = { value: 1 }; returnedMarker;");
				obj.value = 42;
				if (host.evalScript("returnedMarker") !== obj ||
					host.evalScript("returnedMarker.value") !== 42) return false;
			}
			return true;
		})()
	`)
	if err != nil || !got.ToBoolean() {
		t.Fatalf("evalScript must return the original global object: value=%v err=%v", got, err)
	}
}
