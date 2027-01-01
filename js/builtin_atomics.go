package headlessjs

import (
	"math"
	"math/big"
	"sync/atomic"
	"time"
)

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
	t.putStr("wait", func(r *Runtime) Value { return r.methodProp(r.atomics_wait, "wait", 4) })
	t.putStr("waitAsync", func(r *Runtime) Value { return r.methodProp(r.atomics_waitAsync, "waitAsync", 4) })
	t.putStr("notify", func(r *Runtime) Value { return r.methodProp(r.atomics_notify, "notify", 3) })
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
	ta.viewedArrayBuf.ensureNotDetached(true)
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

func (r *Runtime) revalidateAtomicsAccess(ta *typedArrayObject, index int) {
	ta.viewedArrayBuf.ensureNotDetached(true)
	if index >= ta.length || !ta.isValidIntegerIndex(index) {
		panic(r.newError(r.getRangeError(), "Atomics index is out of range"))
	}
}

func (r *Runtime) atomics_load(call FunctionCall) Value {
	ta, index := r.validateAtomicsArgs(call)
	if ta.viewedArrayBuf.sharedData != nil {
		return ta.getSharedElement(index)
	}
	return ta.typedArray.get(index)
}

func (r *Runtime) atomics_store(call FunctionCall) Value {
	ta, index := r.validateAtomicsArgs(call)
	var converted Value
	switch ta.typedArray.(type) {
	case *bigInt64Array, *bigUint64Array:
		converted = toBigInt(call.Argument(2))
	default:
		number := call.Argument(2).ToNumber().ToFloat()
		if math.IsNaN(number) || number == 0 {
			number = 0
		} else if !math.IsInf(number, 0) {
			number = math.Trunc(number)
		}
		converted = valueFloat(number)
	}
	r.revalidateAtomicsAccess(ta, index)
	raw := ta.typedArray.toRaw(converted)
	if ta.viewedArrayBuf.sharedData != nil {
		ta.setSharedRawElement(index, raw)
	} else {
		ta.typedArray.setRaw(index, raw)
	}
	return converted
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
	r.revalidateAtomicsAccess(ta, index)
	offset := (ta.offset + index) * ta.elemSize
	mask := ^uint64(0)
	if ta.elemSize < 8 {
		mask = (uint64(1) << (ta.elemSize * 8)) - 1
	}
	update := func(old uint64) uint64 {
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
	}
	var old uint64
	if ta.viewedArrayBuf.sharedData != nil {
		var ok bool
		old, ok = ta.viewedArrayBuf.sharedData.updateAt(offset, ta.elemSize, bool(nativeEndian), update)
		if !ok {
			panic(r.NewTypeError("Atomics access is outside the shared backing store"))
		}
	} else {
		old = ta.typedArray.getRaw(index)
		ta.typedArray.setRaw(index, update(old))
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
	// ECMAScript requires four-byte atomic operations to be lock-free.
	size := call.Argument(0).ToInteger()
	return valueBool(size == 4)
}

func (r *Runtime) validateAtomicsWaitableArray(call FunctionCall) *typedArrayObject {
	o, ok := call.Argument(0).(*Object)
	if !ok {
		panic(r.NewTypeError("Atomics operation requires an integer TypedArray"))
	}
	ta, ok := o.self.(*typedArrayObject)
	if !ok {
		panic(r.NewTypeError("Atomics operation requires an integer TypedArray"))
	}
	switch ta.typedArray.(type) {
	case *int32Array, *bigInt64Array:
		// Waitable integer element types.
	default:
		panic(r.NewTypeError("Atomics.wait and notify require an Int32Array or BigInt64Array"))
	}
	ta.viewedArrayBuf.ensureNotDetached(true)
	return ta
}

func (r *Runtime) atomics_wait(call FunctionCall) Value {
	ta := r.validateAtomicsWaitableArray(call)
	if ta.viewedArrayBuf.sharedData == nil {
		panic(r.NewTypeError("Atomics.wait requires a SharedArrayBuffer-backed TypedArray"))
	}
	index := r.toIndex(call.Argument(1))
	if index >= ta.length || !ta.isValidIntegerIndex(index) {
		panic(r.newError(r.getRangeError(), "Atomics index is out of range"))
	}
	expected := ta.typedArray.toRaw(call.Argument(2))
	timeout := math.Inf(1)
	if arg := call.Argument(3); arg != _undefined {
		timeout = arg.ToFloat()
	}
	if math.IsNaN(timeout) || math.IsInf(timeout, 1) {
		timeout = math.Inf(1)
	} else if math.IsInf(timeout, -1) || timeout < 0 {
		timeout = 0
	}

	offset := (ta.offset + index) * ta.elemSize
	store := ta.viewedArrayBuf.sharedData
	// The shared-store lock covers both the expected-value check and waiter
	// registration, matching DoWait and preventing lost notifications.
	waiter, equal, ok := store.waitAt(offset, ta.elemSize, bool(nativeEndian), expected, nil)
	if !ok {
		panic(r.NewTypeError("Atomics.wait access is outside the shared backing store"))
	}
	if !equal {
		return asciiString("not-equal")
	}
	if timeout == 0 {
		if store.removeWaiter(offset, ta.elemSize, waiter) {
			return asciiString("timed-out")
		}
		return asciiString("ok")
	}

	var timer *time.Timer
	var timerC <-chan time.Time
	if !math.IsInf(timeout, 1) && timeout <= float64(int64(^uint64(0)>>1)/int64(time.Millisecond)) {
		timer = time.NewTimer(time.Duration(timeout * float64(time.Millisecond)))
		timerC = timer.C
		defer timer.Stop()
	}
	ticker := time.NewTicker(10 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-waiter.ready:
			return asciiString("ok")
		case <-timerC:
			if store.removeWaiter(offset, ta.elemSize, waiter) {
				return asciiString("timed-out")
			}
			return asciiString("ok")
		case <-ticker.C:
			if atomic.LoadUint32(&r.vm.interrupted) != 0 {
				store.removeWaiter(offset, ta.elemSize, waiter)
				r.vm.interruptLock.Lock()
				interrupted := &InterruptedError{iface: r.vm.interruptVal}
				interrupted.stack = r.vm.captureStack(nil, 0)
				r.vm.interruptLock.Unlock()
				panic(interrupted)
			}
		}
	}
}

func (r *Runtime) atomics_notify(call FunctionCall) Value {
	ta := r.validateAtomicsWaitableArray(call)
	index := r.toIndex(call.Argument(1))
	if index >= ta.length || !ta.isValidIntegerIndex(index) {
		panic(r.newError(r.getRangeError(), "Atomics index is out of range"))
	}
	count := int(^uint(0) >> 1)
	if arg := call.Argument(2); arg != _undefined {
		value := arg.ToFloat()
		if math.IsNaN(value) || value <= 0 {
			count = 0
		} else if math.IsInf(value, 1) || value >= float64(count) {
			// Keep the host count bounded while preserving the ECMAScript Infinity behavior.
		} else {
			count = int(value)
		}
	}
	if ta.viewedArrayBuf.sharedData == nil {
		return intToValue(0)
	}
	offset := (ta.offset + index) * ta.elemSize
	return intToValue(int64(ta.viewedArrayBuf.sharedData.notifyAt(offset, ta.elemSize, count, r)))
}


func (r *Runtime) newAtomicsWaitAsyncResult(async bool, value Value) Value {
	obj := r.newBaseObject(r.global.ObjectPrototype, classObject)
	asyncValue := valueFalse
	if async {
		asyncValue = valueTrue
	}
	obj._putProp("async", asyncValue, true, true, true)
	obj._putProp("value", value, true, true, true)
	return obj.val
}

func (r *Runtime) atomics_waitAsync(call FunctionCall) Value {
	ta := r.validateAtomicsWaitableArray(call)
	if ta.viewedArrayBuf.sharedData == nil {
		panic(r.NewTypeError("Atomics.waitAsync requires a SharedArrayBuffer-backed TypedArray"))
	}
	index := r.toIndex(call.Argument(1))
	if index >= ta.length || !ta.isValidIntegerIndex(index) {
		panic(r.newError(r.getRangeError(), "Atomics index is out of range"))
	}
	expected := ta.typedArray.toRaw(call.Argument(2))
	timeout := math.Inf(1)
	if arg := call.Argument(3); arg != _undefined {
		timeout = arg.ToFloat()
	}
	if math.IsNaN(timeout) || math.IsInf(timeout, 1) {
		timeout = math.Inf(1)
	} else if math.IsInf(timeout, -1) || timeout < 0 {
		timeout = 0
	}

	offset := (ta.offset + index) * ta.elemSize
	store := ta.viewedArrayBuf.sharedData
	promise := r.newPromise(r.getPromisePrototype())
	resolve, _ := promise.createResolvingFunctions()
	resolveFn, _ := resolve.self.assertCallable()

	if timeout == 0 {
		current, ok := store.loadAt(offset, ta.elemSize, bool(nativeEndian))
		if !ok {
			panic(r.NewTypeError("Atomics.waitAsync access is outside the shared backing store"))
		}
		if current != expected {
			return r.newAtomicsWaitAsyncResult(false, asciiString("not-equal"))
		}
		return r.newAtomicsWaitAsyncResult(false, asciiString("timed-out"))
	}

	onWake := func(status string, notifyingRuntime *Runtime) {
		if notifyingRuntime == r {
			resolveFn(FunctionCall{Arguments: []Value{asciiString(status)}})
			return
		}
		r.enqueueAsyncJob(func() {
			resolveFn(FunctionCall{Arguments: []Value{asciiString(status)}})
		})
	}
	waiter, equal, ok := store.waitAt(offset, ta.elemSize, bool(nativeEndian), expected, onWake)
	if !ok {
		panic(r.NewTypeError("Atomics.waitAsync access is outside the shared backing store"))
	}
	if !equal {
		return r.newAtomicsWaitAsyncResult(false, asciiString("not-equal"))
	}
	if !math.IsInf(timeout, 1) && timeout <= float64(int64(^uint64(0)>>1)/int64(time.Millisecond)) {
		timer := time.AfterFunc(time.Duration(timeout*float64(time.Millisecond)), func() {
			if store.removeWaiter(offset, ta.elemSize, waiter) {
				waiter.finish("timed-out", nil)
			}
		})
		waiter.setTimer(timer)
	}
	return r.newAtomicsWaitAsyncResult(true, promise.val)
}

