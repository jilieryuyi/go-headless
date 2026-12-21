package goja

import "math/big"

func createAtomicsTemplate() *objectTemplate {
	t := newObjectTemplate()
	t.protoFactory = func(r *Runtime) *Object { return r.global.ObjectPrototype }
	t.putSym(SymToStringTag, func(r *Runtime) Value { return valueProp(asciiString("Atomics"), false, false, true) })
	t.putStr("load", func(r *Runtime) Value { return r.methodProp(r.atomics_load, "load", 2) })
	t.putStr("store", func(r *Runtime) Value { return r.methodProp(r.atomics_store, "store", 3) })
	t.putStr("exchange", func(r *Runtime) Value { return r.methodProp(r.atomics_exchange, "exchange", 3) })
	t.putStr("compareExchange", func(r *Runtime) Value { return r.methodProp(r.atomics_compareExchange, "compareExchange", 4) })
	t.putStr("add", func(r *Runtime) Value { return r.methodProp(r.atomics_add, "add", 3) })
	t.putStr("sub", func(r *Runtime) Value { return r.methodProp(r.atomics_sub, "sub", 3) })
	t.putStr("and", func(r *Runtime) Value { return r.methodProp(r.atomics_and, "and", 3) })
	t.putStr("or", func(r *Runtime) Value { return r.methodProp(r.atomics_or, "or", 3) })
	t.putStr("xor", func(r *Runtime) Value { return r.methodProp(r.atomics_xor, "xor", 3) })
	t.putStr("isLockFree", func(r *Runtime) Value { return r.methodProp(r.atomics_isLockFree, "isLockFree", 1) })
	return t
}

func (r *Runtime) getAtomics() *Object {
	ret := r.global.Atomics
	if ret == nil {
		ret = &Object{runtime: r}
		r.global.Atomics = ret
		r.newTemplatedObject(createAtomicsTemplate(), ret)
	}
	return ret
}

func (r *Runtime) validateAtomicsArgs(call FunctionCall) (*typedArrayObject, int) {
	o, ok := call.Argument(0).(*Object)
	if !ok {
		panic(r.NewTypeError("Atomics operation requires an integer TypedArray"))
	}
	ta, ok := o.self.(*typedArrayObject)
	if !ok {
		panic(r.NewTypeError("Atomics operation requires an integer TypedArray"))
	}
	switch ta.typedArray.(type) {
	case *uint8Array, *int8Array, *uint16Array, *int16Array, *uint32Array, *int32Array, *bigInt64Array, *bigUint64Array:
		// Supported integer element types.
	default:
		panic(r.NewTypeError("Atomics operation requires an integer TypedArray"))
	}
	if ta.viewedArrayBuf.sharedData == nil {
		panic(r.NewTypeError("Atomics operation requires a SharedArrayBuffer-backed TypedArray"))
	}
	index := r.toIndex(call.Argument(1))
	ta.viewedArrayBuf.ensureNotDetached(true)
	if index >= ta.length || !ta.isValidIntegerIndex(index) {
		panic(r.newError(r.getRangeError(), "Atomics index is out of range"))
	}
	return ta, index
}

func atomicsRawValue(ta *typedArrayObject, raw uint64) Value {
	switch ta.typedArray.(type) {
	case *uint8Array:
		return intToValue(int64(uint8(raw)))
	case *int8Array:
		return intToValue(int64(int8(raw)))
	case *uint16Array:
		return intToValue(int64(uint16(raw)))
	case *int16Array:
		return intToValue(int64(int16(raw)))
	case *uint32Array:
		return intToValue(int64(uint32(raw)))
	case *int32Array:
		return intToValue(int64(int32(raw)))
	case *bigInt64Array:
		return (*valueBigInt)(big.NewInt(int64(raw)))
	case *bigUint64Array:
		return (*valueBigInt)(new(big.Int).SetUint64(raw))
	default:
		panic("unsupported Atomics element type")
	}
}

func (r *Runtime) atomics_load(call FunctionCall) Value {
	ta, index := r.validateAtomicsArgs(call)
	return ta.getSharedElement(index)
}

func (r *Runtime) atomics_store(call FunctionCall) Value {
	ta, index := r.validateAtomicsArgs(call)
	raw := ta.typedArray.toRaw(call.Argument(2))
	ta.setSharedRawElement(index, raw)
	return atomicsRawValue(ta, raw)
}

type atomicRMWKind uint8

const (
	atomicExchange atomicRMWKind = iota
	atomicAdd
	atomicSub
	atomicAnd
	atomicOr
	atomicXor
	atomicCompareExchange
)

func (r *Runtime) atomicsRMW(call FunctionCall, kind atomicRMWKind) Value {
	ta, index := r.validateAtomicsArgs(call)
	value := ta.typedArray.toRaw(call.Argument(2))
	var expected, replacement uint64
	if kind == atomicCompareExchange {
		expected = value
		replacement = ta.typedArray.toRaw(call.Argument(3))
	}
	offset := (ta.offset + index) * ta.elemSize
	mask := ^uint64(0)
	if ta.elemSize < 8 {
		mask = (uint64(1) << (ta.elemSize * 8)) - 1
	}
	old, ok := ta.viewedArrayBuf.sharedData.updateAt(offset, ta.elemSize, bool(nativeEndian), func(old uint64) uint64 {
		switch kind {
		case atomicExchange:
			return value & mask
		case atomicAdd:
			return (old + value) & mask
		case atomicSub:
			return (old - value) & mask
		case atomicAnd:
			return old & value & mask
		case atomicOr:
			return (old | value) & mask
		case atomicXor:
			return (old ^ value) & mask
		case atomicCompareExchange:
			if old == expected { return replacement & mask }
			return old
		default:
			return old
		}
	})
	if !ok {
		panic(r.NewTypeError("Atomics access is outside the shared backing store"))
	}
	return atomicsRawValue(ta, old)
}

func (r *Runtime) atomics_exchange(call FunctionCall) Value {
	return r.atomicsRMW(call, atomicExchange)
}
func (r *Runtime) atomics_add(call FunctionCall) Value {
	return r.atomicsRMW(call, atomicAdd)
}
func (r *Runtime) atomics_sub(call FunctionCall) Value {
	return r.atomicsRMW(call, atomicSub)
}
func (r *Runtime) atomics_and(call FunctionCall) Value {
	return r.atomicsRMW(call, atomicAnd)
}
func (r *Runtime) atomics_or(call FunctionCall) Value {
	return r.atomicsRMW(call, atomicOr)
}
func (r *Runtime) atomics_xor(call FunctionCall) Value {
	return r.atomicsRMW(call, atomicXor)
}
func (r *Runtime) atomics_compareExchange(call FunctionCall) Value {
	return r.atomicsRMW(call, atomicCompareExchange)
}

func (r *Runtime) atomics_isLockFree(call FunctionCall) Value {
	// All current shared-memory operations use the synchronized byte-store lock.
	call.Argument(0).ToInteger() // Preserve the required argument coercion and abrupt completion.
	return valueFalse
}
