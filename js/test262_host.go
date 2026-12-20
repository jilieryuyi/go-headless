package goja

import (
	"fmt"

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
		arg := call.Argument(0)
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
	}, unistring.NewFromString("evalScript"), 1)
	host.self.setOwnStr(unistring.NewFromString("evalScript"), evalScript, true)
	return r.Set("$262", host)
}
