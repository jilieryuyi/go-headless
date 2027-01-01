package headlessjs

import (
	"fmt"
	stdruntime "runtime"

	"github.com/jilieryuyi/go-headless/js/unistring"
)

// installTest262Host installs the currently implemented synchronous subset of
// the Test262 host object into one Runtime. It is intentionally opt-in and
// must be called once for each isolated Test262 case Runtime.
func installTest262Host(r *Runtime) error {
	if r == nil {
		return fmt.Errorf("Test262 host requires a Runtime")
	}
	host := r.NewObject()
	host.self.setOwnStr(unistring.NewFromString("global"), r.ToValue(r.GlobalObject()), true)
	evalScript := r.newNativeFunc(func(call FunctionCall) Value {
		return evalTest262Script(r, call.Argument(0))
	}, unistring.NewFromString("evalScript"), 1)
	host.self.setOwnStr(unistring.NewFromString("evalScript"), evalScript, true)
	createRealm := r.newNativeFunc(func(FunctionCall) Value {
		realmRuntime := New()
		if err := installTest262Host(realmRuntime); err != nil {
			panic(r.NewGoError(err))
		}
		return realmRuntime.Get("$262")
	}, unistring.NewFromString("createRealm"), 0)
	host.self.setOwnStr(unistring.NewFromString("createRealm"), createRealm, true)
	detachArrayBuffer := r.newNativeFunc(func(call FunctionCall) Value {
		object, ok := call.Argument(0).(*Object)
		if !ok {
			panic(r.NewTypeError("$262.detachArrayBuffer requires an ArrayBuffer"))
		}
		buffer, ok := object.Export().(ArrayBuffer)
		if !ok || buffer.buf == nil {
			panic(r.NewTypeError("$262.detachArrayBuffer requires an ArrayBuffer"))
		}
		if buffer.buf.sharedData != nil {
			panic(r.NewTypeError("$262.detachArrayBuffer cannot detach a SharedArrayBuffer"))
		}
		buffer.Detach()
		return _undefined
	}, unistring.NewFromString("detachArrayBuffer"), 1)
	host.self.setOwnStr(unistring.NewFromString("detachArrayBuffer"), detachArrayBuffer, true)
	gc := r.newNativeFunc(func(FunctionCall) Value {
		stdruntime.GC()
		return _undefined
	}, unistring.NewFromString("gc"), 0)
	host.self.setOwnStr(unistring.NewFromString("gc"), gc, true)
	return r.Set("$262", host)
}

// evalTest262Script evaluates source in the supplied Realm's global
// environment and preserves JavaScript-thrown values across the host boundary.
func evalTest262Script(r *Runtime, arg Value) Value {
	source, ok := arg.(String)
	if !ok {
		panic(r.NewTypeError("$262.evalScript requires a string argument"))
	}
	value, err := r.RunString(source.String())
	if err != nil {
		if ex, ok := err.(*Exception); ok {
			panic(ex.val)
		}
		panic(r.NewGoError(err))
	}
	return nilSafe(value)
}
