package headlessjs

import (
	"bytes"
	"encoding/binary"
	"reflect"
	"sync"
	"testing"
	"time"
)

/*
func TestArrayBufferNew(t *testing.T) {
	const SCRIPT = `
	var b = new ArrayBuffer(16);
	b.byteLength;
	`

	testScript(SCRIPT, intToValue(16), t)
}
*/

func TestArrayBufferSetUint32(t *testing.T) {
	vm := New()
	b := vm._newArrayBuffer(vm.global.ArrayBufferPrototype, nil)
	b.data = make([]byte, 4)
	b.setUint32(0, 0xCAFEBABE, bigEndian)

	i := b.getUint32(0, bigEndian)
	if i != 0xCAFEBABE {
		t.Fatal(i)
	}
	i = b.getUint32(0, littleEndian)
	if i != 0xBEBAFECA {
		t.Fatal(i)
	}

	b.setUint32(0, 0xBEBAFECA, littleEndian)
	i = b.getUint32(0, bigEndian)
	if i != 0xCAFEBABE {
		t.Fatal(i)
	}
}

func TestArrayBufferSetInt32(t *testing.T) {
	vm := New()
	b := vm._newArrayBuffer(vm.global.ArrayBufferPrototype, nil)
	b.data = make([]byte, 4)
	b.setInt32(0, -42, littleEndian)
	if v := b.getInt32(0, littleEndian); v != -42 {
		t.Fatal(v)
	}

	b.setInt32(0, -42, bigEndian)
	if v := b.getInt32(0, bigEndian); v != -42 {
		t.Fatal(v)
	}
}

func TestNewUint8Array(t *testing.T) {
	const SCRIPT = `
	var a = new Uint8Array(1);
	a[0] = 42;
	a.byteLength === 1 && a.length === 1 && a[0] === 42;
	`

	testScript(SCRIPT, valueTrue, t)
}

func TestNewUint16Array(t *testing.T) {
	const SCRIPT = `
	var a = new Uint16Array(1);
	a[0] = 42;
	a.byteLength === 2 && a.length === 1 && a[0] === 42;
	`

	testScript(SCRIPT, valueTrue, t)
}

func TestTypedArraysSpeciesConstructor(t *testing.T) {
	const SCRIPT = `
    'use strict';
    function MyArray() {
        var NewTarget = this.__proto__.constructor;
        return Reflect.construct(Uint16Array, arguments, NewTarget);
    }
    MyArray.prototype = Object.create(Uint16Array.prototype, {
        constructor: {
            value: MyArray,
            writable: true,
            configurable: true
        }
    });
    var a = new MyArray(1);
    Object.defineProperty(MyArray, Symbol.species, {value: Uint8Array, configurable: true});
    a[0] = 32767;
    var b = a.filter(function() {
        return true;
    });
	if (a[0] !== 32767) {
		throw new Error("a[0]=" + a[0]); 
	}
	if (!(b instanceof Uint8Array)) {
		throw new Error("b instanceof Uint8Array");
	}
	if (b[0] != 255) {
		throw new Error("b[0]=" + b[0]);
	}
	`

	testScript(SCRIPT, _undefined, t)
}

func TestTypedArrayFromArrayBuffer(t *testing.T) {
	const SCRIPT = `
	var buf = new ArrayBuffer(2);
	var a16 = new Uint16Array(buf);
	if (!(a16 instanceof Uint16Array)) {
		throw new Error("a16 is not an instance");
	}
	if (a16.buffer !== buf) {
		throw new Error("a16.buffer !== buf");
	}
	if (a16.length !== 1) {
		throw new Error("a16.length=" + a16.length);
	}
	var a8 = new Uint8Array(buf);
	a8.fill(0xAA);
	if (a16[0] !== 0xAAAA) {
		throw new Error("a16[0]=" + a16[0]);
	}
	`

	testScript(SCRIPT, _undefined, t)
}

func TestTypedArraySetOverlapDifSize(t *testing.T) {
	const SCRIPT = `
	var buf = new ArrayBuffer(4);
	var src = new Uint8Array(buf, 1, 2);
	src[0] = 1;
	src[1] = 2;
	var dst = new Uint16Array(buf);
	dst.set(src);
	if (dst[0] !== 1 || dst[1] !== 2) {
		throw new Error("dst: " + dst.join(","));
	}	
	`
	testScript(SCRIPT, _undefined, t)
}

func TestTypedArraySetOverlapDifSize2(t *testing.T) {
	const SCRIPT = `
	var buf = new ArrayBuffer(4);
	var src = new Uint8Array(buf, 0, 2);
	src[0] = 1;
	src[1] = 2;
	var dst = new Uint16Array(buf);
	dst.set(src);
	if (dst[0] !== 1 || dst[1] !== 2) {
		throw new Error("dst: " + dst.join(","));
	}	
	`
	testScript(SCRIPT, _undefined, t)
}

func TestTypedArraySetOverlapDifSize3(t *testing.T) {
	const SCRIPT = `
	var buf = new ArrayBuffer(8);
	var src = new Uint8Array(buf, 2, 4);
	src[0] = 1;
	src[1] = 2;
	src[2] = 3;
	src[3] = 4;
	var dst = new Uint16Array(buf);
	dst.set(src);
	if (dst[0] !== 1 || dst[1] !== 2 || dst[2] !== 3 || dst[3] !== 4) {
		throw new Error("dst: " + dst.join(","));
	}	
	`
	testScript(SCRIPT, _undefined, t)
}

func TestTypedArraySetOverlapDifSize4(t *testing.T) {
	const SCRIPT = `
	var buf = new ArrayBuffer(10);
	var dst = new Uint8Array(buf, 2, 5);
	var src = new Uint16Array(buf);
	src[0] = 1;
	src[1] = 2;
	src[2] = 3;
	src[3] = 4;
	src[4] = 5;
	dst.set(src);
	if (dst[0] !== 1 || dst[1] !== 2 || dst[2] !== 3 || dst[3] !== 4 || dst[4] !== 5) {
		throw new Error("dst: " + dst.join(","));
	}	
	`
	testScript(SCRIPT, _undefined, t)
}

func TestTypedArraySetNoOverlapDifSizeForward(t *testing.T) {
	const SCRIPT = `
	var buf = new ArrayBuffer(10);
	var dst = new Uint8Array(buf, 7, 2);
	var src = new Uint16Array(buf, 0, 2);
	src[0] = 1;
	src[1] = 2;
	dst.set(src);
	if (dst[0] !== 1 || dst[1] !== 2 || src[0] !== 1 || src[1] !== 2) {
		throw new Error("dst: " + dst.join(","));
	}	
	`
	testScript(SCRIPT, _undefined, t)
}

func TestTypedArraySetNoOverlapDifSizeBackward(t *testing.T) {
	const SCRIPT = `
	var buf = new ArrayBuffer(10);
	var dst = new Uint8Array(buf, 0, 2);
	var src = new Uint16Array(buf, 6, 2);
	src[0] = 1;
	src[1] = 2;
	dst.set(src);
	if (dst[0] !== 1 || dst[1] !== 2 || src[0] !== 1 || src[1] !== 2) {
		throw new Error("dst: " + dst.join(","));
	}	
	`
	testScript(SCRIPT, _undefined, t)
}

func TestTypedArraySetNoOverlapDifSizeDifBuffers(t *testing.T) {
	const SCRIPT = `
	var dstBuf = new ArrayBuffer(1024);
	var dst = new Uint8Array(dstBuf, 0, 2);
	var src = new Uint16Array(2);
	src[0] = 1;
	src[1] = 2;
	dst.set(src);
	if (dst[0] !== 1 || dst[1] !== 2 || src[0] !== 1 || src[1] !== 2) {
		throw new Error("dst: " + dst.join(","));
	}	
	`
	testScript(SCRIPT, _undefined, t)
}

func TestTypedArraySliceSameType(t *testing.T) {
	const SCRIPT = `
	var src = Uint8Array.of(1,2,3,4);
	var dst = src.slice(1, 3);
	if (dst.length !== 2 || dst[0] !== 2 || dst[1] !== 3) {
		throw new Error("dst: " + dst.join(","));
	}	
	`
	testScript(SCRIPT, _undefined, t)
}

func TestTypedArraySliceDifType(t *testing.T) {
	const SCRIPT = `
	var src = Uint8Array.of(1,2,3,4);
	Object.defineProperty(Uint8Array, Symbol.species, {value: Uint16Array, configurable: true});
	var dst = src.slice(1, 3);
	if (!(dst instanceof Uint16Array)) {
		throw new Error("wrong dst type: " + dst);
	}
	if (dst.length !== 2 || dst[0] !== 2 || dst[1] !== 3) {
		throw new Error("dst: " + dst.join(","));
	}	
	`
	testScript(SCRIPT, _undefined, t)
}

func TestTypedArraySortComparatorReturnValueFloats(t *testing.T) {
	const SCRIPT = `
	var a = Float64Array.of(
		5.97,
		9.91,
		4.13,
		9.28,
		3.29
	);
	a.sort( function(a, b) { return a - b; } );
	for (var i = 1; i < a.length; i++) {
		if (a[i] < a[i-1]) {
			throw new Error("Array is not sorted: " + a);
		}
	}
	`
	testScript(SCRIPT, _undefined, t)
}

func TestTypedArraySortComparatorReturnValueNegZero(t *testing.T) {
	const SCRIPT = `
	var a = new Uint8Array([2, 1]);
	a.sort( function(a, b) { return a > b ? 0 : -0; } );
	for (var i = 1; i < a.length; i++) {
		if (a[i] < a[i-1]) {
			throw new Error("Array is not sorted: " + a);
		}
	}
	`
	testScript(SCRIPT, _undefined, t)
}

func TestInt32ArrayNegativeIndex(t *testing.T) {
	const SCRIPT = `
	new Int32Array()[-1] === undefined;
	`

	testScript(SCRIPT, valueTrue, t)
}

func TestTypedArrayDeleteUnconfigurable(t *testing.T) {
	const SCRIPT = `
	try {
		(function() {
			'use strict';
			delete Uint8Array.prototype.BYTES_PER_ELEMENT;
		})();
	} catch(e) {
		if (!(e instanceof TypeError)) {
			throw e;
		}
		if (!e.message.startsWith("Cannot delete property")) {
			throw e;
		}
	}
	`

	testScript(SCRIPT, _undefined, t)
}

func TestSharedByteStoreBoundsAndZeroLengthAccess(t *testing.T) {
	store, err := newSharedByteStore(4)
	if err != nil {
		t.Fatal(err)
	}
	if store.byteLength() != 4 {
		t.Fatalf("byteLength() = %d, want 4", store.byteLength())
	}

	if !store.writeAt(0, []byte{1, 2, 3, 4}) {
		t.Fatal("writeAt should accept an exact-size write")
	}
	got := make([]byte, 4)
	if !store.readAt(0, got) || !bytes.Equal(got, []byte{1, 2, 3, 4}) {
		t.Fatalf("readAt returned %v, want [1 2 3 4]", got)
	}

	if !store.readAt(4, nil) || !store.writeAt(4, nil) {
		t.Fatal("zero-length access at the end boundary should succeed")
	}
	if store.readAt(-1, nil) || store.writeAt(-1, nil) ||
		store.readAt(5, nil) || store.writeAt(5, nil) {
		t.Fatal("access outside the store should fail, including empty accesses")
	}
	if store.readAt(1, make([]byte, 4)) || store.writeAt(1, make([]byte, 4)) {
		t.Fatal("access extending beyond the store should fail")
	}
	if store.readAt(int(^uint(0)>>1), []byte{1}) ||
		store.writeAt(int(^uint(0)>>1), []byte{1}) {
		t.Fatal("large offsets must fail without integer overflow")
	}

	for _, size := range []int{0, 1, 2, 3, 5, 7} {
		if _, ok := store.loadAt(3, size, bool(nativeEndian)); ok {
			t.Fatalf("loadAt with unsupported element width %d unexpectedly succeeded", size)
		}
		waiter, equal, ok := store.waitAt(3, size, bool(nativeEndian), 0, nil)
		if ok || equal || waiter != nil {
			t.Fatalf("waitAt with unsupported element width %d = (%v, %v, %v), want (nil, false, false)", size, waiter, equal, ok)
		}
	}
}

func TestSharedByteStoreConcurrentReadsAndWrites(t *testing.T) {
	const workers = 8
	const rounds = 500
	store, err := newSharedByteStore(64)
	if err != nil {
		t.Fatal(err)
	}

	var wg sync.WaitGroup
	for worker := 0; worker < workers; worker++ {
		wg.Add(1)
		go func(worker int) {
			defer wg.Done()
			pattern := bytes.Repeat([]byte{byte(worker + 1)}, 64)
			for i := 0; i < rounds; i++ {
				if !store.writeAt(0, pattern) {
					t.Errorf("worker %d: writeAt failed", worker)
					return
				}
				read := make([]byte, 64)
				if !store.readAt(0, read) {
					t.Errorf("worker %d: readAt failed", worker)
					return
				}
				for _, value := range read {
					if value != read[0] {
						t.Errorf("worker %d: observed a torn read: %v", worker, read)
						return
					}
				}
			}
		}(worker)
	}
	wg.Wait()
}

func TestNewSharedByteStoreRejectsNegativeSize(t *testing.T) {
	if store, err := newSharedByteStore(-1); err == nil || store != nil {
		t.Fatalf("newSharedByteStore(-1) = (%v, %v), want (nil, error)", store, err)
	}
}

func TestSharedArrayBufferBytesReturnsIndependentSnapshot(t *testing.T) {
	vm := New()
	buf := vm._newArrayBuffer(vm.getArrayBufferPrototype(), nil)
	store, err := newSharedByteStore(4)
	if err != nil {
		t.Fatal(err)
	}
	if !store.writeAt(0, []byte{10, 20, 30, 40}) {
		t.Fatal("failed to initialize shared store")
	}
	buf.sharedData = store
	arrayBuffer := ArrayBuffer{buf: buf}

	snapshot := arrayBuffer.Bytes()
	if !bytes.Equal(snapshot, []byte{10, 20, 30, 40}) {
		t.Fatalf("Bytes() = %v, want [10 20 30 40]", snapshot)
	}
	snapshot[0] = 99
	snapshot = append(snapshot, 50)
	got := make([]byte, 4)
	if !store.readAt(0, got) || !bytes.Equal(got, []byte{10, 20, 30, 40}) {
		t.Fatalf("mutating exported snapshot changed shared storage: %v", got)
	}
	if arrayBuffer.Detach() {
		t.Fatal("shared backing storage must not be detached through ArrayBuffer.Detach")
	}
	if !bytes.Equal(arrayBuffer.Bytes(), []byte{10, 20, 30, 40}) {
		t.Fatal("a later Bytes() call must return a fresh snapshot")
	}
}

func TestSharedArrayBufferMultiByteAccessEndiannessAndBounds(t *testing.T) {
	vm := New()
	buf := vm._newArrayBuffer(vm.getArrayBufferPrototype(), nil)
	store, err := newSharedByteStore(8)
	if err != nil {
		t.Fatal(err)
	}
	buf.sharedData = store

	buf.setUint32(0, 0x12345678, littleEndian)
	if got := buf.getUint32(0, littleEndian); got != 0x12345678 {
		t.Fatalf("little-endian getUint32() = %#x, want %#x", got, uint32(0x12345678))
	}
	var little [4]byte
	if !store.readAt(0, little[:]) || !bytes.Equal(little[:], []byte{0x78, 0x56, 0x34, 0x12}) {
		t.Fatalf("little-endian bytes = %x, want 78563412", little)
	}

	buf.setUint32(4, 0x12345678, bigEndian)
	if got := buf.getUint32(4, bigEndian); got != 0x12345678 {
		t.Fatalf("big-endian getUint32() = %#x, want %#x", got, uint32(0x12345678))
	}
	var big [4]byte
	if !store.readAt(4, big[:]) || !bytes.Equal(big[:], []byte{0x12, 0x34, 0x56, 0x78}) {
		t.Fatalf("big-endian bytes = %x, want 12345678", big)
	}

	buf.setInt16(1, -1234, bigEndian)
	if got := buf.getInt16(1, bigEndian); got != -1234 {
		t.Fatalf("big-endian signed access = %d, want -1234", got)
	}

	assertOutOfBounds := func(name string, fn func()) {
		t.Helper()
		defer func() {
			if recover() == nil {
				t.Errorf("%s should panic for an out-of-bounds shared access", name)
			}
		}()
		fn()
	}
	assertOutOfBounds("getUint32", func() { buf.getUint32(5, littleEndian) })
	assertOutOfBounds("setUint32", func() { buf.setUint32(5, 1, bigEndian) })
}

func TestSharedArrayBufferMultiByteConcurrentAccessNoTornValues(t *testing.T) {
	vm := New()
	buf := vm._newArrayBuffer(vm.getArrayBufferPrototype(), nil)
	store, err := newSharedByteStore(4)
	if err != nil {
		t.Fatal(err)
	}
	buf.sharedData = store
	const first uint32 = 0x11223344
	const second uint32 = 0xaabbccdd
	buf.setUint32(0, first, littleEndian)

	const workers = 6
	const rounds = 1000
	var wg sync.WaitGroup
	errors := make(chan uint32, workers*rounds)
	for worker := 0; worker < workers; worker++ {
		wg.Add(1)
		go func(worker int) {
			defer wg.Done()
			for i := 0; i < rounds; i++ {
				if worker%2 == 0 {
					buf.setUint32(0, first, littleEndian)
				} else {
					buf.setUint32(0, second, littleEndian)
				}
				got := buf.getUint32(0, littleEndian)
				if got != first && got != second {
					errors <- got
					return
				}
			}
		}(worker)
	}
	wg.Wait()
	close(errors)
	for got := range errors {
		t.Errorf("observed torn 32-bit value %#08x", got)
	}
}

func TestDataViewSharedArrayBufferAccessUsesSharedStore(t *testing.T) {
	vm := New()
	buf := vm._newArrayBuffer(vm.getArrayBufferPrototype(), nil)
	store, err := newSharedByteStore(16)
	if err != nil {
		t.Fatal(err)
	}
	buf.sharedData = store
	if err := buf.val.SetPrototype(vm.getSharedArrayBufferPrototype()); err != nil { t.Fatal(err) }
	dv := vm.newDataView([]Value{buf.val}, vm.getDataView())
	if err := vm.Set("sharedView", dv); err != nil {
		t.Fatal(err)
	}

	if _, err := vm.RunString(`
		sharedView.setUint32(0, 0x12345678, true);
		if (sharedView.getUint32(0, true) !== 0x12345678) {
			throw new Error("little-endian shared DataView round trip failed");
		}
		sharedView.setUint32(4, 0x12345678, false);
		if (sharedView.getUint32(4, false) !== 0x12345678) {
			throw new Error("big-endian shared DataView round trip failed");
		}
		sharedView.setFloat64(8,  Math.PI, true);
		if (Math.abs(sharedView.getFloat64(8, true) - Math.PI) > 1e-12) {
			throw new Error("shared DataView float64 round trip failed");
		}
	`); err != nil {
		t.Fatal(err)
	}

	var got [16]byte
	if !store.readAt(0, got[:]) {
		t.Fatal("failed to inspect shared backing store")
	}
	if !bytes.Equal(got[:4], []byte{0x78, 0x56, 0x34, 0x12}) {
		t.Fatalf("little-endian DataView bytes = %x, want 78563412", got[:4])
	}
	if !bytes.Equal(got[4:8], []byte{0x12, 0x34, 0x56, 0x78}) {
		t.Fatalf("big-endian DataView bytes = %x, want 12345678", got[4:8])
	}

	// A non-zero-offset DataView must translate view-relative indices before
	// using the same shared backing store.
	offsetView := vm.newDataView([]Value{buf.val, intToValue(2), intToValue(12)}, vm.getDataView())
	if err := vm.Set("sharedOffsetView", offsetView); err != nil {
		t.Fatal(err)
	}
	if _, err := vm.RunString(`
		sharedOffsetView.setInt16(0, -1234, true);
		if (sharedOffsetView.getInt16(0, true) !== -1234) {
			throw new Error("offset shared DataView int16 round trip failed");
		}
		sharedOffsetView.setFloat32(4, 1.25, false);
		if (sharedOffsetView.getFloat32(4, false) !== 1.25) {
			throw new Error("offset shared DataView float32 round trip failed");
		}
	`); err != nil {
		t.Fatal(err)
	}
	var offsetBytes [6]byte
	if !store.readAt(2, offsetBytes[:]) {
		t.Fatal("failed to inspect offset DataView backing bytes")
	}
	if !bytes.Equal(offsetBytes[:2], []byte{0x2e, 0xfb}) {
		t.Fatalf("offset DataView int16 bytes = %x, want 2efb", offsetBytes[:2])
	}
	if !bytes.Equal(offsetBytes[4:], []byte{0x3f, 0xa0}) {
		t.Fatalf("offset DataView float32 prefix = %x, want 3fa0", offsetBytes[4:])
	}

	if _, err := vm.RunString(`
		sharedOffsetView.setBigInt64(0, -1234567890123456789n, true);
		if (sharedOffsetView.getBigInt64(0, true) !== -1234567890123456789n) {
			throw new Error("shared DataView BigInt64 round trip failed");
		}
		sharedOffsetView.setBigUint64(4, 0xfedcba9876543210n, false);
		if (sharedOffsetView.getBigUint64(4, false) !== 0xfedcba9876543210n) {
			throw new Error("shared DataView BigUint64 round trip failed");
		}
	`); err != nil {
		t.Fatal(err)
	}
	var bigIntBytes [12]byte
	if !store.readAt(2, bigIntBytes[:]) {
		t.Fatal("failed to inspect BigInt DataView backing bytes")
	}
	if !bytes.Equal(bigIntBytes[0:4], []byte{0xeb, 0x7e, 0x16, 0x82}) {
		t.Fatalf("BigInt64 bytes = %x, want eb7e16820befddee", bigIntBytes[0:4])
	}
	if !bytes.Equal(bigIntBytes[4:12], []byte{0xfe, 0xdc, 0xba, 0x98, 0x76, 0x54, 0x32, 0x10}) {
		t.Fatalf("BigUint64 bytes = %x, want fedcba9876543210", bigIntBytes[4:12])
	}

	if _, err := vm.RunString(`
		sharedView.setUint8(1.9, 0xa5);
		if (sharedView.getUint8(1) !== 0xa5) {
			throw new Error("DataView ToIndex fractional truncation failed");
		}
		let order = [];
		let outOfBounds = false;
		try {
			sharedView.setBigInt64(
				{ valueOf() { order.push("index"); return 16; } },
				{ valueOf() { order.push("value"); return 1n; } }
			);
		} catch (err) {
			outOfBounds = err instanceof RangeError;
		}
		if (!outOfBounds || order.join(",") !== "index,value") {
			throw new Error("DataView BigInt conversion must precede bounds validation");
		}
		let hugeIndexOutOfBounds = false;
		try {
			sharedView.getUint32(Number.MAX_SAFE_INTEGER, true);
		} catch (err) {
			hugeIndexOutOfBounds = err instanceof RangeError;
		}
		if (!hugeIndexOutOfBounds) {
			throw new Error("DataView huge index must throw RangeError");
		}
	`); err != nil {
		t.Fatal(err)
	}
}

func TestTypedArraySharedArrayBufferOperationsUseSharedStore(t *testing.T) {
	vm := New()
	buf := vm._newArrayBuffer(vm.getArrayBufferPrototype(), nil)
	store, err := newSharedByteStore(8)
	if err != nil {
		t.Fatal(err)
	}
	buf.sharedData = store
	if err := vm.Set("sharedBacking", buf.val); err != nil {
		t.Fatal(err)
	}

	if _, err := vm.RunString(`
		const sharedArray = new Uint8Array(sharedBacking);
		sharedArray[0] = 9;
		sharedArray.set([3, 1, 2], 1);
		sharedArray.copyWithin(1, 0, 2);
		if (sharedArray.join(",") !== "9,9,3,2,0,0,0,0") {
			throw new Error("shared TypedArray indexed/set/copyWithin access failed: " + sharedArray);
		}
		sharedArray.reverse();
		if (sharedArray.join(",") !== "0,0,0,0,2,3,9,9") {
			throw new Error("shared TypedArray reverse failed: " + sharedArray);
		}
		const slice = sharedArray.slice(4, 8);
		if (slice.join(",") !== "2,3,9,9") {
			throw new Error("shared TypedArray slice failed: " + slice);
		}
		const sorted = sharedArray.toSorted((a, b) => b - a);
		if (sorted.join(",") !== "9,9,3,2,0,0,0,0") {
			throw new Error("shared TypedArray toSorted failed: " + sorted);
		}
	`); err != nil {
		t.Fatal(err)
	}

	var got [8]byte
	if !store.readAt(0, got[:]) {
		t.Fatal("failed to inspect TypedArray shared backing store")
	}
	if !bytes.Equal(got[:], []byte{0, 0, 0, 0, 2, 3, 9, 9}) {
		t.Fatalf("shared TypedArray final bytes = %x, want 0000000002030909", got[:])
	}
}

func TestTypedArraySharedArrayBufferCallbackAndCopyMethods(t *testing.T) {
	vm := New()
	buf := vm._newArrayBuffer(vm.getArrayBufferPrototype(), nil)
	store, err := newSharedByteStore(4)
	if err != nil {
		t.Fatal(err)
	}
	buf.sharedData = store
	if !store.writeAt(0, []byte{4, 1, 3, 2}) {
		t.Fatal("failed to initialize shared TypedArray store")
	}
	if err := vm.Set("sharedCallbackBacking", buf.val); err != nil {
		t.Fatal(err)
	}

	if _, err := vm.RunString(`
		const source = new Uint8Array(sharedCallbackBacking);
		const mapped = source.map((value, index) => value + index);
		if (mapped.join(",") !== "4,2,5,5") {
			throw new Error("shared TypedArray map failed: " + mapped);
		}
		const filtered = source.filter(value => value > 2);
		if (filtered.join(",") !== "4,3") {
			throw new Error("shared TypedArray filter failed: " + filtered);
		}
		const sum = source.reduce((acc, value) => acc + value, 0);
		if (sum !== 10) {
			throw new Error("shared TypedArray reduce failed: " + sum);
		}
		let visited = 0;
		source.forEach((value, index) => { visited += value + index; });
		if (visited !== 16) {
			throw new Error("shared TypedArray forEach failed: " + visited);
		}
		source.fill(7, 1, 3);
		if (source.join(",") !== "4,7,7,2") {
			throw new Error("shared TypedArray fill failed: " + source);
		}
		const replaced = source.with(1, 9);
		if (replaced.join(",") !== "4,9,7,2" || source.join(",") !== "4,7,7,2") {
			throw new Error("shared TypedArray with failed");
		}
		source.sort((a, b) => a - b);
		if (source.join(",") !== "2,4,7,7") {
			throw new Error("shared TypedArray sort failed: " + source);
		}
	`); err != nil {
		t.Fatal(err)
	}

	var got [4]byte
	if !store.readAt(0, got[:]) {
		t.Fatal("failed to inspect shared callback backing store")
	}
	if !bytes.Equal(got[:], []byte{2, 4, 7, 7}) {
		t.Fatalf("shared callback final bytes = %v, want [2 4 7 7]", got)
	}
}

func TestSharedDataViewConcurrentMultiByteAccessIsAtomic(t *testing.T) {
	store, err := newSharedByteStore(8)
	if err != nil {
		t.Fatal(err)
	}
	if !store.writeAt(0, []byte{0x55, 0x55, 0x55, 0x55, 0x55, 0x55, 0x55, 0x55}) {
		t.Fatal("failed to initialize shared DataView store")
	}
	makeView := func() (*Runtime, error) {
		vm := New()
		buf := vm._newArrayBuffer(vm.getArrayBufferPrototype(), nil)
		buf.sharedData = store
		view := vm.newDataView([]Value{buf.val}, vm.getDataView())
		if err := vm.Set("sharedView", view); err != nil {
			return nil, err
		}
		return vm, nil
	}
	writer, err := makeView()
	if err != nil {
		t.Fatal(err)
	}
	reader, err := makeView()
	if err != nil {
		t.Fatal(err)
	}

	start := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		<-start
		if _, err := writer.RunString(`
			for (let i = 0; i < 10000; i++) {
				sharedView.setBigUint64(0,
					i % 2 === 0 ? 0xaaaaaaaaaaaaaaaan : 0x5555555555555555n,
					true);
			}
		`); err != nil {
			t.Errorf("writer runtime: %v", err)
		}
	}()
	go func() {
		defer wg.Done()
		<-start
		if _, err := reader.RunString(`
			for (let i = 0; i < 10000; i++) {
				const value = sharedView.getBigUint64(0, true);
				if (value !== 0xaaaaaaaaaaaaaaaan &&
					value !== 0x5555555555555555n) {
					throw new Error("observed torn DataView uint64 access: " + value);
				}
			}
		`); err != nil {
			t.Errorf("reader runtime: %v", err)
		}
	}()
	close(start)
	wg.Wait()
}

func TestSharedDataViewOutOfBoundsMultiByteAccessDoesNotWrite(t *testing.T) {
	vm := New()
	buf := vm._newArrayBuffer(vm.getArrayBufferPrototype(), nil)
	store, err := newSharedByteStore(4)
	if err != nil {
		t.Fatal(err)
	}
	initial := []byte{0x11, 0x22, 0x33, 0x44}
	if !store.writeAt(0, initial) {
		t.Fatal("failed to initialize shared DataView store")
	}
	buf.sharedData = store
	view := vm.newDataView([]Value{buf.val}, vm.getDataView())
	if err := vm.Set("sharedView", view); err != nil {
		t.Fatal(err)
	}

	if _, err := vm.RunString(`
		let setThrew = false;
		try {
			sharedView.setUint32(1, 0xaabbccdd, true);
		} catch (err) {
			setThrew = err instanceof RangeError;
		}
		if (!setThrew) {
			throw new Error("out-of-bounds shared DataView write must throw RangeError");
		}
		let getThrew = false;
		try {
			sharedView.getUint32(1, true);
		} catch (err) {
			getThrew = err instanceof RangeError;
		}
		if (!getThrew) {
			throw new Error("out-of-bounds shared DataView read must throw RangeError");
		}
	`); err != nil {
		t.Fatal(err)
	}

	var got [4]byte
	if !store.readAt(0, got[:]) {
		t.Fatal("failed to inspect shared DataView store after out-of-bounds access")
	}
	if !bytes.Equal(got[:], initial) {
		t.Fatalf("out-of-bounds DataView write changed backing bytes: got %x, want %x", got, initial)
	}
}

func TestSharedTypedArrayElementTypesAndBigIntBoundaries(t *testing.T) {
	vm := New()
	buf := vm._newArrayBuffer(vm.getArrayBufferPrototype(), nil)
	store, err := newSharedByteStore(48)
	if err != nil {
		t.Fatal(err)
	}
	buf.sharedData = store
	if err := vm.Set("sharedTypedBacking", buf.val); err != nil {
		t.Fatal(err)
	}

	if _, err := vm.RunString(`
		const i8 = new Int8Array(sharedTypedBacking, 0, 1);
		const u8 = new Uint8Array(sharedTypedBacking, 1, 1);
		const i16 = new Int16Array(sharedTypedBacking, 2, 1);
		const u16 = new Uint16Array(sharedTypedBacking, 4, 1);
		const i32 = new Int32Array(sharedTypedBacking, 8, 1);
		const u32 = new Uint32Array(sharedTypedBacking, 12, 1);
		const f32 = new Float32Array(sharedTypedBacking, 16, 1);
		const f64 = new Float64Array(sharedTypedBacking, 24, 1);
		const bi64 = new BigInt64Array(sharedTypedBacking, 32, 1);
		const bu64 = new BigUint64Array(sharedTypedBacking, 40, 1);

		i8[0] = -128;
		u8[0] = 255;
		i16[0] = -32768;
		u16[0] = 65535;
		i32[0] = -2147483648;
		u32[0] = 4294967295;
		f32[0] = 1.5;
		f64[0] = -Math.PI;
		bi64[0] = -9223372036854775808n;
		const unsignedAlias = new BigUint64Array(sharedTypedBacking, 32, 1);
		if (unsignedAlias[0] !== 9223372036854775808n) {
			throw new Error("BigInt64Array write was not visible through BigUint64Array alias");
		}
		bu64[0] = 18446744073709551615n;
		const signedAlias = new BigInt64Array(sharedTypedBacking, 40, 1);
		if (signedAlias[0] !== -1n) {
			throw new Error("BigUint64Array write was not visible through BigInt64Array alias");
		}

		if (i8[0] !== -128 || u8[0] !== 255 ||
			i16[0] !== -32768 || u16[0] !== 65535 ||
			i32[0] !== -2147483648 || u32[0] !== 4294967295 ||
			f32[0] !== 1.5 || f64[0] !== -Math.PI ||
			bi64[0] !== -9223372036854775808n ||
			bu64[0] !== 18446744073709551615n) {
			throw new Error("shared TypedArray element conversion or BigInt boundary mismatch");
		}
	`); err != nil {
		t.Fatal(err)
	}

	var got [48]byte
	if !store.readAt(0, got[:]) {
		t.Fatal("failed to inspect shared TypedArray backing bytes")
	}
	if bytes.Equal(got[:], make([]byte, len(got))) {
		t.Fatal("shared TypedArray writes did not update backing storage")
	}
}

func TestSharedTypedArraySetOverlappingViewsUsesSnapshotSemantics(t *testing.T) {
	vm := New()
	buf := vm._newArrayBuffer(vm.getArrayBufferPrototype(), nil)
	store, err := newSharedByteStore(8)
	if err != nil {
		t.Fatal(err)
	}
	buf.sharedData = store
	if !store.writeAt(0, []byte{1, 2, 3, 4, 5, 6, 7, 8}) {
		t.Fatal("failed to initialize shared TypedArray store")
	}
	if err := vm.Set("sharedOverlapBacking", buf.val); err != nil {
		t.Fatal(err)
	}

	if _, err := vm.RunString(`
		const source = new Uint8Array(sharedOverlapBacking, 0, 4);
		const target = new Uint8Array(sharedOverlapBacking, 2, 4);
		target.set(source);
		if (source.join(",") !== "1,2,1,2" ||
			target.join(",") !== "1,2,3,4") {
			throw new Error("overlapping shared TypedArray.set did not use source snapshot semantics: " +
				source.join(",") + " / " + target.join(","));
		}
	`); err != nil {
		t.Fatal(err)
	}

	var got [8]byte
	if !store.readAt(0, got[:]) {
		t.Fatal("failed to inspect shared TypedArray store")
	}
	want := []byte{1, 2, 1, 2, 3, 4, 7, 8}
	if !bytes.Equal(got[:], want) {
		t.Fatalf("shared overlapping set bytes = %v, want %v", got, want)
	}
}

func TestSharedTypedArraySetOverlappingDifferentElementWidths(t *testing.T) {
	vm := New()
	buf := vm._newArrayBuffer(vm.getArrayBufferPrototype(), nil)
	store, err := newSharedByteStore(8)
	if err != nil {
		t.Fatal(err)
	}
	buf.sharedData = store
	if !store.writeAt(0, []byte{2, 1, 4, 3, 6, 5, 7, 8}) {
		t.Fatal("failed to initialize shared mixed-width backing store")
	}
	if err := vm.Set("sharedMixedWidthBacking", buf.val); err != nil {
		t.Fatal(err)
	}

	if _, err := vm.RunString(`
		const source = new Uint16Array(sharedMixedWidthBacking, 0, 3);
		const target = new Uint8Array(sharedMixedWidthBacking, 2, 3);
		if (source.join(",") !== "258,772,1286") {
			throw new Error("unexpected initial Uint16 view: " + source.join(","));
		}
		target.set(source);
		if (target.join(",") !== "2,4,6") {
			throw new Error("mixed-width overlapping set produced wrong target: " + target.join(","));
		}
		if (source.join(",") !== "258,1026,1286") {
			throw new Error("mixed-width overlapping set did not preserve snapshot conversion: " + source.join(","));
		}
	`); err != nil {
		t.Fatal(err)
	}

	var got [8]byte
	if !store.readAt(0, got[:]) {
		t.Fatal("failed to inspect mixed-width shared backing store")
	}
	want := []byte{2, 1, 2, 4, 6, 5, 7, 8}
	if !bytes.Equal(got[:], want) {
		t.Fatalf("mixed-width overlapping set bytes = %v, want %v", got, want)
	}
}

func TestSharedTypedArrayCopyWithinMultiByteOverlapAndClampedConversions(t *testing.T) {
	vm := New()
	buf := vm._newArrayBuffer(vm.getArrayBufferPrototype(), nil)
	store, err := newSharedByteStore(16)
	if err != nil {
		t.Fatal(err)
	}
	buf.sharedData = store
	if err := vm.Set("sharedCopyWithinBacking", buf.val); err != nil {
		t.Fatal(err)
	}

	if _, err := vm.RunString(`
		const words = new Uint16Array(sharedCopyWithinBacking, 0, 4);
		words.set([0x0102, 0x0304, 0x0506, 0x0708]);
		words.copyWithin(1, 0, 3);
		if (words.join(",") !== "258,258,772,1286") {
			throw new Error("overlapping multi-byte copyWithin mismatch: " + words.join(","));
		}
		words.copyWithin(3, 0, 4);
		if (words.join(",") !== "258,258,772,258") {
			throw new Error("copyWithin count was not clipped to the remaining target length: " + words.join(","));
		}

		const clamped = new Uint8ClampedArray(sharedCopyWithinBacking, 8, 5);
		clamped.set([1.5, 2.5, 3.5, -1, 256]);
		if (clamped.join(",") !== "2,2,4,0,255") {
			throw new Error("shared Uint8ClampedArray conversion mismatch: " + clamped.join(","));
		}
	`); err != nil {
		t.Fatal(err)
	}

	var got [16]byte
	if !store.readAt(0, got[:]) {
		t.Fatal("failed to inspect shared copyWithin backing store")
	}
	clampedWant := []byte{2, 2, 4, 0, 255}
	if !bytes.Equal(got[8:13], clampedWant) {
		t.Fatalf("shared clamped bytes = %v, want %v", got[8:13], clampedWant)
	}
}

func TestSharedTypedArrayConcurrentIndexedAccessIsAtomic(t *testing.T) {
	store, err := newSharedByteStore(4)
	if err != nil { t.Fatal(err) }
	// Initialize the slot to an accepted value so the reader never relies on
	// goroutine scheduling to avoid observing zero-value initialization.
	if !store.writeAt(0, []byte{0x55, 0x55, 0x55, 0x55}) { t.Fatal("failed to initialize shared TypedArray store") }

	makeView := func() (*Runtime, error) {
		vm := New()
		buf := vm._newArrayBuffer(vm.getArrayBufferPrototype(), nil)
		buf.sharedData = store
		if err := vm.Set("sharedBacking", buf.val); err != nil { return nil, err }
		if _, err := vm.RunString("var sharedArray = new Uint32Array(sharedBacking)"); err != nil { return nil, err }
		return vm, nil
	}
	writer, err := makeView()
	if err != nil { t.Fatal(err) }
	reader, err := makeView()
	if err != nil { t.Fatal(err) }

	start := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		<-start
		if _, err := writer.RunString("for (let i = 0; i < 10000; i++) { sharedArray[0] = i % 2 === 0 ? 0xaaaaaaaa : 0x55555555; }"); err != nil { t.Errorf("writer runtime: %v", err) }
	}()
	go func() {
		defer wg.Done()
		<-start
		if _, err := reader.RunString("for (let i = 0; i < 10000; i++) { const value = sharedArray[0]; if (value !== 0xaaaaaaaa && value !== 0x55555555) { throw new Error('observed torn indexed TypedArray access: ' + value); } }"); err != nil { t.Errorf("reader runtime: %v", err) }
	}()
	close(start)
	wg.Wait()
}

func TestSharedTypedArraySubarrayAliasesAndSliceSnapshots(t *testing.T) {
	vm := New()
	buf := vm._newArrayBuffer(vm.getArrayBufferPrototype(), nil)
	store, err := newSharedByteStore(8)
	if err != nil { t.Fatal(err) }
	if !store.writeAt(0, []byte{10, 20, 30, 40, 50, 60, 70, 80}) { t.Fatal("failed to initialize shared view store") }
	buf.sharedData = store
	if err := vm.Set("sharedViewBacking", buf.val); err != nil { t.Fatal(err) }

	if _, err := vm.RunString("var sourceView = new Uint8Array(sharedViewBacking, 1, 6); var aliasView = sourceView.subarray(2, 5); var copiedView = sourceView.slice(2, 5);"); err != nil { t.Fatal(err) }
	if _, err := vm.RunString("sourceView[3] = 99; if (aliasView.join(',') !== '40,99,60') throw new Error('subarray did not retain shared backing alias'); if (copiedView.join(',') !== '40,50,60') throw new Error('slice did not retain its independent snapshot'); copiedView[0] = 7; if (sourceView[2] !== 40) throw new Error('slice mutation leaked into shared source');"); err != nil { t.Fatal(err) }

	var got [8]byte
	if !store.readAt(0, got[:]) { t.Fatal("failed to inspect shared view store") }
	want := []byte{10, 20, 30, 40, 99, 60, 70, 80}
	if !bytes.Equal(got[:], want) { t.Fatalf("shared subarray/slice backing bytes = %v, want %v", got, want) }
}

func TestSharedTypedArraySearchMethodsUseSynchronizedBacking(t *testing.T) {
	vm := New()
	buf := vm._newArrayBuffer(vm.getArrayBufferPrototype(), nil)
	store, err := newSharedByteStore(20)
	if err != nil { t.Fatal(err) }
	buf.sharedData = store
	if err := vm.Set("sharedSearchBacking", buf.val); err != nil { t.Fatal(err) }
	if _, err := vm.RunString("var searchable = new Uint32Array(sharedSearchBacking, 4, 3); searchable.set([11, 22, 11]); if (!searchable.includes(22) || searchable.includes(99)) throw new Error('shared includes mismatch'); if (searchable.indexOf(11) !== 0 || searchable.indexOf(22) !== 1 || searchable.indexOf(99) !== -1) throw new Error('shared indexOf mismatch'); if (searchable.lastIndexOf(11) !== 2 || searchable.lastIndexOf(22) !== 1 || searchable.lastIndexOf(99) !== -1) throw new Error('shared lastIndexOf mismatch'); if (searchable.indexOf(11, 1) !== 2 || searchable.lastIndexOf(11, -2) !== 0) throw new Error('shared search start-index mismatch');"); err != nil { t.Fatal(err) }
	var got [20]byte
	if !store.readAt(0, got[:]) { t.Fatal("failed to inspect shared search backing") }
	if bytes.Equal(got[4:16], make([]byte, 12)) { t.Fatal("shared search setup did not write the backing store") }
}

func TestSharedBigIntTypedArraySearchMethods(t *testing.T) {
	vm := New()
	buf := vm._newArrayBuffer(vm.getArrayBufferPrototype(), nil)
	store, err := newSharedByteStore(24)
	if err != nil { t.Fatal(err) }
	buf.sharedData = store
	if err := vm.Set("sharedBigIntSearchBacking", buf.val); err != nil { t.Fatal(err) }
	if _, err := vm.RunString("var bigSearch = new BigInt64Array(sharedBigIntSearchBacking, 8, 2); bigSearch.set([11n, -22n]); if (!bigSearch.includes(-22n) || bigSearch.includes(22n)) throw new Error('shared BigInt includes mismatch'); if (bigSearch.indexOf(11n) !== 0 || bigSearch.indexOf(-22n) !== 1 || bigSearch.indexOf(22n) !== -1) throw new Error('shared BigInt indexOf mismatch'); if (bigSearch.lastIndexOf(11n) !== 0 || bigSearch.lastIndexOf(-22n) !== 1 || bigSearch.lastIndexOf(22n) !== -1) throw new Error('shared BigInt lastIndexOf mismatch');"); err != nil { t.Fatal(err) }
	var got [24]byte
	if !store.readAt(0, got[:]) { t.Fatal("failed to inspect shared BigInt search backing") }
	if bytes.Equal(got[8:24], make([]byte, 16)) { t.Fatal("shared BigInt search setup did not write the backing store") }
}

func TestSharedTypedArraySearchMethodsAcrossElementWidths(t *testing.T) {
	vm := New()
	buf := vm._newArrayBuffer(vm.getArrayBufferPrototype(), nil)
	store, err := newSharedByteStore(32)
	if err != nil { t.Fatal(err) }
	buf.sharedData = store
	if err := vm.Set("sharedSearchWidthsBacking", buf.val); err != nil { t.Fatal(err) }
	if _, err := vm.RunString("var byteSearch = new Uint8Array(sharedSearchWidthsBacking, 1, 3); byteSearch.set([7, 8, 7]); if (!byteSearch.includes(8) || byteSearch.indexOf(7) !== 0 || byteSearch.lastIndexOf(7) !== 2) throw new Error('Uint8 shared search mismatch'); var shortSearch = new Uint16Array(sharedSearchWidthsBacking, 8, 3); shortSearch.set([300, 400, 300]); if (!shortSearch.includes(400) || shortSearch.indexOf(300) !== 0 || shortSearch.lastIndexOf(300) !== 2) throw new Error('Uint16 shared search mismatch'); var unsignedBigSearch = new BigUint64Array(sharedSearchWidthsBacking, 16, 2); unsignedBigSearch.set([99n, 18446744073709551615n]); if (!unsignedBigSearch.includes(18446744073709551615n) || unsignedBigSearch.indexOf(99n) !== 0 || unsignedBigSearch.lastIndexOf(99n) !== 0 || unsignedBigSearch.includes(100n)) throw new Error('BigUint64 shared search mismatch');"); err != nil { t.Fatal(err) }
	var got [32]byte
	if !store.readAt(0, got[:]) { t.Fatal("failed to inspect shared search backing") }
	if bytes.Equal(got[16:32], make([]byte, 16)) { t.Fatal("BigUint64 shared search setup did not write the backing store") }
}

func TestSharedDataViewAndTypedArrayCrossViewAliasing(t *testing.T) {
	vm := New()
	buf := vm._newArrayBuffer(vm.getArrayBufferPrototype(), nil)
	store, err := newSharedByteStore(12)
	if err != nil {
		t.Fatal(err)
	}
	buf.sharedData = store
	view := vm.newDataView([]Value{buf.val}, vm.getDataView())
	if err := vm.Set("crossViewDataView", view); err != nil {
		t.Fatal(err)
	}
	if err := vm.Set("crossViewBacking", buf.val); err != nil {
		t.Fatal(err)
	}
	if _, err := vm.RunString(`
		var crossViewBytes = new Uint8Array(crossViewBacking);
		crossViewDataView.setUint32(2, 0x12345678, true);
		if (crossViewBytes[2] !== 0x78 || crossViewBytes[3] !== 0x56 || crossViewBytes[4] !== 0x34 || crossViewBytes[5] !== 0x12) {
			throw new Error("DataView writes must be visible through TypedArray aliases");
		}
		crossViewBytes[6] = 0xaa;
		crossViewBytes[7] = 0xbb;
		if (crossViewDataView.getUint16(6, true) !== 0xbbaa) {
			throw new Error("TypedArray writes must be visible through DataView aliases");
		}
	`); err != nil {
		t.Fatal(err)
	}
	var got [12]byte
	if !store.readAt(0, got[:]) {
		t.Fatal("failed to inspect cross-view shared backing store")
	}
	want := [12]byte{0, 0, 0x78, 0x56, 0x34, 0x12, 0xaa, 0xbb}
	if got != want {
		t.Fatalf("cross-view backing bytes = %x, want %x", got, want)
	}
}

func TestSharedTypedArraySortComparatorUsesInitialSnapshot(t *testing.T) {
	vm := New()
	buf := vm._newArrayBuffer(vm.getArrayBufferPrototype(), nil)
	store, err := newSharedByteStore(12)
	if err != nil {
		t.Fatal(err)
	}
	buf.sharedData = store
	if err := vm.Set("sharedSortSnapshotBacking", buf.val); err != nil {
		t.Fatal(err)
	}
	if _, err := vm.RunString(`
		const values = new Int32Array(sharedSortSnapshotBacking);
		values.set([3, 1, 2]);
		values.sort((a, b) => {
			values[0] = 99;
			return a - b;
		});
		if (values.join(",") !== "1,2,3") {
			throw new Error("shared TypedArray sort must order the initial snapshot: " + values.join(","));
		}
	`); err != nil {
		t.Fatal(err)
	}
	var got [12]byte
	if !store.readAt(0, got[:]) {
		t.Fatal("failed to inspect shared sort backing store")
	}
	for i, want := range []uint32{1, 2, 3} {
		if value := buf.getUint32(i*4, nativeEndian); value != want {
			t.Fatalf("shared sort backing element %d = %d, want %d (bytes %x)", i, value, want, got)
		}
	}
}

func TestSharedTypedArrayCallbackMethodsObserveLiveIndexedValues(t *testing.T) {
	vm := New()
	buf := vm._newArrayBuffer(vm.getArrayBufferPrototype(), nil)
	store, err := newSharedByteStore(12)
	if err != nil {
		t.Fatal(err)
	}
	buf.sharedData = store
	if err := vm.Set("sharedCallbackBacking", buf.val); err != nil {
		t.Fatal(err)
	}
	if _, err := vm.RunString(`
		const values = new Int32Array(sharedCallbackBacking);
		values.set([1, 2, 3]);
		const mapped = values.map((value, index) => {
			if (index === 0) values[1] = 20;
			return value;
		});
		if (mapped.join(",") !== "1,20,3") {
			throw new Error("map did not observe a callback's later shared indexed write: " + mapped);
		}

		values.set([1, 2, 3]);
		const filtered = values.filter((value, index) => {
			if (index === 0) values[1] = 20;
			return value > 0;
		});
		if (filtered.join(",") !== "1,20,3") {
			throw new Error("filter did not observe a callback's later shared indexed write: " + filtered);
		}

		values.set([1, 2, 3]);
		const sum = values.reduce((total, value, index) => {
			if (index === 0) values[1] = 20;
			return total + value;
		}, 0);
		if (sum !== 24) {
			throw new Error("reduce did not observe a callback's later shared indexed write: " + sum);
		}

		values.set([1, 2, 3]);
		let everyObserved = false;
		const all = values.every((value, index) => {
			if (index === 0) values[1] = 20;
			if (index === 1 && value === 20) everyObserved = true;
			return value > 0;
		});
		if (!all || !everyObserved) throw new Error("every did not observe a later shared indexed write");

		values.set([1, 2, 3]);
		const some = values.some((value, index) => {
			if (index === 0) values[1] = 20;
			return value === 20;
		});
		if (!some) throw new Error("some did not observe a later shared indexed write");

		values.set([1, 2, 3]);
		const found = values.find((value, index) => {
			if (index === 0) values[1] = 20;
			return value === 20;
		});
		if (found !== 20) throw new Error("find did not observe a later shared indexed write: " + found);

		values.set([1, 2, 3]);
		const foundIndex = values.findIndex((value, index) => {
			if (index === 0) values[1] = 20;
			return value === 20;
		});
		if (foundIndex !== 1) throw new Error("findIndex did not observe a later shared indexed write: " + foundIndex);
	`); err != nil {
		t.Fatal(err)
	}
}

func TestSharedTypedArraySortComparatorThrowDoesNotWriteSortedSnapshot(t *testing.T) {
	vm := New()
	buf := vm._newArrayBuffer(vm.getArrayBufferPrototype(), nil)
	store, err := newSharedByteStore(12)
	if err != nil {
		t.Fatal(err)
	}
	buf.sharedData = store
	if err := vm.Set("sharedSortThrowBacking", buf.val); err != nil {
		t.Fatal(err)
	}
	if _, err := vm.RunString(`
		const values = new Int32Array(sharedSortThrowBacking);
		values.set([3, 1, 2]);
		try {
			values.sort((a, b) => {
				values[0] = 99;
				throw new Error("stop comparator");
			});
			throw new Error("sort comparator exception was swallowed");
		} catch (error) {
			if (error.message !== "stop comparator") throw error;
		}
		if (values.join(",") !== "99,1,2") {
			throw new Error("sort wrote its sorted snapshot after comparator threw: " + values);
		}
	`); err != nil {
		t.Fatal(err)
	}
}

func TestSharedTypedArrayReverseCallbackIterationMethodsObserveLiveValues(t *testing.T) {
	vm := New()
	buf := vm._newArrayBuffer(vm.getArrayBufferPrototype(), nil)
	store, err := newSharedByteStore(12)
	if err != nil { t.Fatal(err) }
	buf.sharedData = store
	if err := vm.Set("sharedReverseCallbackBacking", buf.val); err != nil { t.Fatal(err) }
	if _, err := vm.RunString(`
		const values = new Int32Array(sharedReverseCallbackBacking);
		values.set([1, 2, 3]);
		const last = values.findLast((value, index) => {
			if (index === 2) values[1] = 20;
			return value === 20;
		});
		if (last !== 20) throw new Error("findLast did not observe a later shared indexed write: " + last);

		values.set([1, 2, 3]);
		const lastIndex = values.findLastIndex((value, index) => {
			if (index === 2) values[1] = 20;
			return value === 20;
		});
		if (lastIndex !== 1) throw new Error("findLastIndex did not observe a later shared indexed write: " + lastIndex);

		values.set([1, 2, 3]);
		const reduced = values.reduceRight((total, value, index) => {
			if (index === 2) values[1] = 20;
			return total + value;
		}, 0);
		if (reduced !== 24) throw new Error("reduceRight did not observe a later shared indexed write: " + reduced);
	`); err != nil { t.Fatal(err) }
}

func TestSharedTypedArrayFillBoundsAndBigIntConversion(t *testing.T) {
	vm := New()
	buf := vm._newArrayBuffer(vm.getArrayBufferPrototype(), nil)
	store, err := newSharedByteStore(24)
	if err != nil { t.Fatal(err) }
	buf.sharedData = store
	if err := vm.Set("sharedFillBacking", buf.val); err != nil { t.Fatal(err) }
	if _, err := vm.RunString(`
		const bytes = new Uint8Array(sharedFillBacking, 2, 6);
		bytes.set([1, 2, 3, 4, 5, 6]);
		bytes.fill(9, -4, -1);
		if (bytes.join(",") !== "1,2,9,9,9,6") {
			throw new Error("shared fill negative bounds mismatch: " + bytes);
		}
		bytes.fill(7, 5, 2);
		if (bytes.join(",") !== "1,2,9,9,9,6") {
			throw new Error("shared fill with reversed bounds should be a no-op: " + bytes);
		}
		const big = new BigInt64Array(sharedFillBacking, 8, 2);
		big.fill(-17n, -2);
		if (big[0] !== -17n || big[1] !== -17n) {
			throw new Error("shared BigInt fill conversion mismatch: " + big);
		}
	`); err != nil { t.Fatal(err) }
}

func TestSharedTypedArrayIteratorsObserveLiveValues(t *testing.T) {
	vm := New()
	buf := vm._newArrayBuffer(vm.getArrayBufferPrototype(), nil)
	store, err := newSharedByteStore(12)
	if err != nil { t.Fatal(err) }
	buf.sharedData = store
	if err := vm.Set("sharedIteratorBacking", buf.val); err != nil { t.Fatal(err) }
	if _, err := vm.RunString(`
		const values = new Int32Array(sharedIteratorBacking);
		values.set([1, 2, 3]);
		const iterator = values.values();
		if (iterator.next().value !== 1) throw new Error("iterator first value mismatch");
		values[1] = 20;
		if (iterator.next().value !== 20) throw new Error("values iterator did not read the live shared value");

		values.set([4, 5, 6]);
		const entries = values.entries();
		entries.next();
		values[1] = 50;
		const entry = entries.next().value;
		if (entry[0] !== 1 || entry[1] !== 50) throw new Error("entries iterator did not read the live shared value: " + entry);
	`); err != nil { t.Fatal(err) }
}

func TestSharedTypedArrayFilterCapturesValueBeforeCallbackMutation(t *testing.T) {
	vm := New()
	buf := vm._newArrayBuffer(vm.getArrayBufferPrototype(), nil)
	store, err := newSharedByteStore(12)
	if err != nil { t.Fatal(err) }
	buf.sharedData = store
	if err := vm.Set("sharedFilterCaptureBacking", buf.val); err != nil { t.Fatal(err) }
	if _, err := vm.RunString(`
		const values = new Int32Array(sharedFilterCaptureBacking);
		values.set([1, 2, 3]);
		const selected = values.filter((value, index) => {
			if (index === 0) values[0] = 99;
			return true;
		});
		if (selected.join(",") !== "1,2,3") throw new Error("filter did not retain the pre-callback element value: " + selected);
		if (values[0] !== 99) throw new Error("filter callback mutation was not retained in shared storage");
	`); err != nil { t.Fatal(err) }
}

func TestTypedArrayMapAndFilterSpeciesValidationAndOrdering(t *testing.T) {
	vm := New()
	result, err := vm.RunString(`(() => {
		function withSpecies(source, species) {
			Object.defineProperty(source, "constructor", {
				configurable: true,
				value: { [Symbol.species]: species }
			});
			return source;
		}
		function throwsTypeError(fn) {
			try { fn(); } catch (error) { return error instanceof TypeError; }
			return false;
		}

		const mapSource = withSpecies(new Uint8Array([1, 2]), function(length) {
			if (length !== 2) throw new Error("map species length");
			return new Uint8Array(1);
		});
		if (!throwsTypeError(() => mapSource.map(value => value + 1))) return false;

		const mapWrongType = withSpecies(new Uint8Array([1]), function() { return {}; });
		if (!throwsTypeError(() => mapWrongType.map(value => value))) return false;

		let filterCallbackRan = false;
		const filterSource = withSpecies(new Uint8Array([1, 2]), function(length) {
			if (!filterCallbackRan || length !== 2) throw new Error("filter species must run after callbacks");
			return new Uint8Array(1);
		});
		if (!throwsTypeError(() => filterSource.filter(value => {
			filterCallbackRan = true;
			return true;
		}))) return false;

		const filterWrongType = withSpecies(new Uint8Array([1]), function() { return {}; });
		if (!throwsTypeError(() => filterWrongType.filter(value => true))) return false;

		let mapSpeciesRan = false;
		const mapOrder = withSpecies(new Uint8Array([1]), function(length) {
			mapSpeciesRan = true;
			return new Uint8Array(length);
		});
		mapOrder.map(value => {
			if (!mapSpeciesRan) throw new Error("map species must run before callbacks");
			return value + 1;
		});
		return true;
	})()`)
	if err != nil {
		t.Fatal(err)
	}
	if !result.ToBoolean() {
		t.Fatal("TypedArray map/filter must validate Species results and preserve constructor/callback ordering")
	}
}

func TestTypedArraySpeciesCreateRejectsBigIntContentTypeMismatch(t *testing.T) {
	vm := New()
	result, err := vm.RunString(`(() => {
		function throwsTypeError(fn) {
			try { fn(); } catch (error) { return error instanceof TypeError; }
			return false;
		}
		function setSpecies(source, species) {
			Object.defineProperty(source, "constructor", {
				configurable: true,
				value: { [Symbol.species]: species }
			});
			return source;
		}

		const mapSource = setSpecies(new Uint8Array([1, 2]), function(length) {
			return new BigInt64Array(length);
		});
		const checks = [];
		checks.push(["map Number to BigInt", throwsTypeError(() => mapSource.map(value => value + 1))]);

		const filterSource = setSpecies(new Uint8Array([1, 2]), function(length) {
			return new BigInt64Array(length);
		});
		checks.push(["filter Number to BigInt", throwsTypeError(() => filterSource.filter(value => true))]);

		const sliceSource = setSpecies(new Uint8Array([1, 2]), function(length) {
			return new BigInt64Array(length);
		});
		checks.push(["slice Number to BigInt", throwsTypeError(() => sliceSource.slice(0, 1))]);

		// The shared backing buffer must be large enough for the BigInt64Array
		// view; otherwise the constructor's RangeError masks the Species content-
		// type mismatch that this assertion is intended to cover.
		const subarraySource = setSpecies(new Uint8Array(new ArrayBuffer(16), 0, 2), function(buffer, byteOffset, length) {
			return new BigInt64Array(buffer, byteOffset, length);
		});
		checks.push(["subarray Number to BigInt", throwsTypeError(() => subarraySource.subarray(0, 1))]);

		const bigIntSource = setSpecies(new BigInt64Array([1n, 2n]), function(length) {
			return new Uint8Array(length);
		});
		checks.push(["slice BigInt to Number", throwsTypeError(() => bigIntSource.slice(0, 1))]);
		return checks;
	})()`)
	if err != nil {
		t.Fatal(err)
	}
	got, ok := result.Export().([]interface{})
	if !ok {
		t.Fatalf("TypedArray Species checks export = %#v", result.Export())
	}
	want := []interface{}{
		[]interface{}{"map Number to BigInt", true},
		[]interface{}{"filter Number to BigInt", true},
		[]interface{}{"slice Number to BigInt", true},
		[]interface{}{"subarray Number to BigInt", true},
		[]interface{}{"slice BigInt to Number", true},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("TypedArray Species Number/BigInt checks failed: %#v", got)
	}
}

func TestAtomicsIntegerOperationsOnSharedTypedArrays(t *testing.T) {
	vm := New()
	buf := vm._newArrayBuffer(vm.getArrayBufferPrototype(), nil)
	store, err := newSharedByteStore(16)
	if err != nil { t.Fatal(err) }
	buf.sharedData = store
	if err := vm.Set("atomicBacking", buf.val); err != nil { t.Fatal(err) }
	result, err := vm.RunString(`
		(() => {
			const bytes = new Uint8Array(atomicBacking);
			if (Atomics.isLockFree(4) !== true || Atomics.isLockFree(3) !== false || Atomics.isLockFree(1) !== false || Atomics.isLockFree(2) !== false || Atomics.isLockFree(8) !== false) return false;
			if (Atomics.store(bytes, 0, 255) !== 255 || Atomics.load(bytes, 0) !== 255) return false;
			if (Atomics.store(bytes, 1, 257) !== 257 || Atomics.load(bytes, 1) !== 1) return false;
			if (Atomics.add(bytes, 0, 2) !== 255 || Atomics.load(bytes, 0) !== 1) return false;
			if (Atomics.sub(bytes, 0, 3) !== 1 || Atomics.load(bytes, 0) !== 254) return false;
			if (Atomics.and(bytes, 0, 15) !== 254 || Atomics.load(bytes, 0) !== 14) return false;
			if (Atomics.or(bytes, 0, 16) !== 14 || Atomics.load(bytes, 0) !== 30) return false;
			if (Atomics.xor(bytes, 0, 31) !== 30 || Atomics.load(bytes, 0) !== 1) return false;
			if (Atomics.exchange(bytes, 0, 9) !== 1 || Atomics.load(bytes, 0) !== 9) return false;
			if (Atomics.compareExchange(bytes, 0, 9, 7) !== 9 || Atomics.load(bytes, 0) !== 7) return false;
			if (Atomics.compareExchange(bytes, 0, 9, 5) !== 7 || Atomics.load(bytes, 0) !== 7) return false;
			const signed = new Int16Array(atomicBacking, 2, 1);
			if (Atomics.store(signed, 0, -2) !== -2 || Atomics.add(signed, 0, 5) !== -2 || Atomics.load(signed, 0) !== 3) return false;
			const big = new BigInt64Array(atomicBacking, 8, 1);
			const huge = (1n << 64n) + 5n;
			if (Atomics.store(big, 0, huge) !== huge || Atomics.load(big, 0) !== 5n) return false;
			if (Atomics.store(big, 0, -2n) !== -2n || Atomics.add(big, 0, 5n) !== -2n || Atomics.load(big, 0) !== 3n) return false;
			if (Atomics.compareExchange(big, 0, 3n, 11n) !== 3n || Atomics.load(big, 0) !== 11n) return false;
			let rangeRejected = false;
			let bigintTypeRejected = false;
			try { Atomics.load(bytes, 16); } catch (e) { rangeRejected = e instanceof RangeError; }
			try { Atomics.add(big, 0, 1); } catch (e) { bigintTypeRejected = e instanceof TypeError; }
			return rangeRejected && bigintTypeRejected && Object.prototype.toString.call(Atomics) === "[object Atomics]";
		})()
	`)
	if err != nil { t.Fatal(err) }
	if !result.ToBoolean() { t.Fatal("Atomics integer operations returned unexpected values") }
}

func TestAtomicsRejectsUnsupportedTypedArraysAndSupportsOrdinaryIntegerViews(t *testing.T) {
	vm := New()
	ordinary := vm.NewArrayBuffer(make([]byte, 8))
	if err := vm.Set("ordinaryAtomicBuffer", ordinary); err != nil { t.Fatal(err) }
	shared := vm._newArrayBuffer(vm.getArrayBufferPrototype(), nil)
	store, err := newSharedByteStore(8)
	if err != nil { t.Fatal(err) }
	shared.sharedData = store
	if err := vm.Set("sharedAtomicBuffer", shared.val); err != nil { t.Fatal(err) }
	result, err := vm.RunString(`
		(() => {
			let floatRejected = false;
			let ordinarySupported = false;
			try { Atomics.load(new Float32Array(sharedAtomicBuffer), 0); } catch (e) { floatRejected = e instanceof TypeError; }
			const ordinary = new Int32Array(ordinaryAtomicBuffer);
			ordinarySupported = Atomics.store(ordinary, 0, 10) === 10 && Atomics.add(ordinary, 0, 2) === 10 && Atomics.load(ordinary, 0) === 12 && Atomics.compareExchange(ordinary, 0, 12, 19) === 12 && Atomics.exchange(ordinary, 0, 20) === 19 && Atomics.load(ordinary, 0) === 20 && Object.is(Atomics.store(ordinary, 1, -0), +0) && Object.is(ordinary[1], +0);
			return floatRejected && ordinarySupported;
		})()
	`)
	if err != nil { t.Fatal(err) }
	if !result.ToBoolean() { t.Fatal("Atomics must reject floating-point TypedArrays and support ordinary integer views") }
}

func TestAtomicsAddIsAtomicAcrossRuntimes(t *testing.T) {
	store, err := newSharedByteStore(4)
	if err != nil { t.Fatal(err) }
	const workers, increments = 4, 300
	var wg sync.WaitGroup
	errs := make(chan error, workers)
	for worker := 0; worker < workers; worker++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			vm := New()
			buf := vm._newArrayBuffer(vm.getArrayBufferPrototype(), nil)
			buf.sharedData = store
			if err := vm.Set("atomicShared", buf.val); err != nil { errs <- err; return }
			if _, err := vm.RunString(`
				const atomicView = new Int32Array(atomicShared);
				for (let i = 0; i < 300; i++) Atomics.add(atomicView, 0, 1);
			`); err != nil { errs <- err }
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs { t.Fatal(err) }
	var got [4]byte
	if !store.readAt(0, got[:]) { t.Fatal("failed to read shared atomic result") }
	if value := int32(nativeEndianValue(got[:])); value != workers*increments {
		t.Fatalf("concurrent Atomics.add result = %d, want %d", value, workers*increments)
	}
}

func nativeEndianValue(data []byte) uint32 {
	if nativeEndian == littleEndian { return binary.LittleEndian.Uint32(data) }
	return binary.BigEndian.Uint32(data)
}

func TestSharedArrayBufferPublicConstructorAndAtomicsBrand(t *testing.T) {
	vm := New()
	result, err := vm.RunString(`
		(() => {
			const checks = [];
			const shared = new SharedArrayBuffer(16);
			checks.push(["instanceof", shared instanceof SharedArrayBuffer]);
			checks.push(["byteLength", shared.byteLength === 16]);
			checks.push(["toStringTag", Object.prototype.toString.call(shared) === "[object SharedArrayBuffer]"]);
			const view = new Int32Array(shared);
			const storeResult = Atomics.store(view, 0, 41);
			const addResult = Atomics.add(view, 0, 1);
			checks.push(["atomics", storeResult === 41 && addResult === 41 && Atomics.load(view, 0) === 42]);
			const copy = shared.slice(0, 4);
			checks.push(["slice", copy instanceof SharedArrayBuffer && copy.byteLength === 4 && Atomics.load(new Int32Array(copy), 0) === 42]);
			let fakeBufferRejected = false;
			let fakeViewRejected = false;
			let borrowedGetterRejected = false;
			const fakeBuffer = Object.create(SharedArrayBuffer.prototype);
			try { Object.getOwnPropertyDescriptor(SharedArrayBuffer.prototype, "byteLength").get.call(fakeBuffer); }
			catch (e) { fakeBufferRejected = e instanceof TypeError; }
			try { Atomics.load(Object.create(Int32Array.prototype), 0); }
			catch (e) { fakeViewRejected = e instanceof TypeError; }
			try { Object.getOwnPropertyDescriptor(SharedArrayBuffer.prototype, "byteLength").get.call(new ArrayBuffer(4)); }
			catch (e) { borrowedGetterRejected = e instanceof TypeError; }
			checks.push(["fakeBufferRejected", fakeBufferRejected]);
			checks.push(["fakeViewRejected", fakeViewRejected]);
			checks.push(["borrowedGetterRejected", borrowedGetterRejected]);
			let arrayBufferGetterRejectsShared = false;
			let arrayBufferSliceRejectsShared = false;
			try { Object.getOwnPropertyDescriptor(ArrayBuffer.prototype, "byteLength").get.call(shared); }
			catch (e) { arrayBufferGetterRejectsShared = e instanceof TypeError; }
			try { ArrayBuffer.prototype.slice.call(shared, 0, 1); }
			catch (e) { arrayBufferSliceRejectsShared = e instanceof TypeError; }
			checks.push(["arrayBufferGetterRejectsShared", arrayBufferGetterRejectsShared]);
			checks.push(["arrayBufferSliceRejectsShared", arrayBufferSliceRejectsShared]);
			let sharedSliceRejectsOrdinarySpecies = false;
			const sharedSpeciesSource = new SharedArrayBuffer(4);
			sharedSpeciesSource.constructor = { [Symbol.species]: function (n) { return new ArrayBuffer(n); } };
			try { sharedSpeciesSource.slice(); }
			catch (e) { sharedSliceRejectsOrdinarySpecies = e instanceof TypeError; }
			let ordinarySliceRejectsSharedSpecies = false;
			const ordinarySpeciesSource = new ArrayBuffer(4);
			ordinarySpeciesSource.constructor = { [Symbol.species]: function (n) { return shared; } };
			try { ordinarySpeciesSource.slice(); }
			catch (e) { ordinarySliceRejectsSharedSpecies = e instanceof TypeError; }
			checks.push(["sharedSliceRejectsOrdinarySpecies", sharedSliceRejectsOrdinarySpecies]);
			checks.push(["ordinarySliceRejectsSharedSpecies", ordinarySliceRejectsSharedSpecies]);
			return checks;
		})()
	`)
	if err != nil { t.Fatal(err) }
	got, ok := result.Export().([]interface{})
	if !ok { t.Fatalf("SharedArrayBuffer checks export = %#v", result.Export()) }
	want := []interface{}{
		[]interface{}{"instanceof", true},
		[]interface{}{"byteLength", true},
		[]interface{}{"toStringTag", true},
		[]interface{}{"atomics", true},
		[]interface{}{"slice", true},
		[]interface{}{"fakeBufferRejected", true},
		[]interface{}{"fakeViewRejected", true},
		[]interface{}{"borrowedGetterRejected", true},
		[]interface{}{"arrayBufferGetterRejectsShared", true},
		[]interface{}{"arrayBufferSliceRejectsShared", true},
		[]interface{}{"sharedSliceRejectsOrdinarySpecies", true},
		[]interface{}{"ordinarySliceRejectsSharedSpecies", true},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("SharedArrayBuffer public constructor, slice, or brand checks failed: %#v", got)
	}
}

func TestAtomicsWaitNotifyAcrossRuntimes(t *testing.T) {
	store, err := newSharedByteStore(8)
	if err != nil { t.Fatal(err) }
	waitVM := New()
	waitBuffer := waitVM._newArrayBuffer(waitVM.getArrayBufferPrototype(), nil)
	waitBuffer.sharedData = store
	if err := waitVM.Set("waitBuffer", waitBuffer.val); err != nil { t.Fatal(err) }

	notifyVM := New()
	notifyBuffer := notifyVM._newArrayBuffer(notifyVM.getArrayBufferPrototype(), nil)
	notifyBuffer.sharedData = store
	if err := notifyVM.Set("notifyBuffer", notifyBuffer.val); err != nil { t.Fatal(err) }

	done := make(chan string, 1)
	errs := make(chan error, 1)
	go func() {
		result, runErr := waitVM.RunString(`Atomics.wait(new Int32Array(waitBuffer), 0, 0, 2000)`)
		if runErr != nil { errs <- runErr; return }
		done <- result.String()
	}()

	deadline := time.Now().Add(time.Second)
	for store.waiterCountAt(0, 4) == 0 && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	if store.waiterCountAt(0, 4) != 1 {
		t.Fatal("Atomics.wait did not register its waiter")
	}
	result, err := notifyVM.RunString(`Atomics.notify(new Int32Array(notifyBuffer), 0, 1)`)
	if err != nil { t.Fatal(err) }
	if result.ToInteger() != 1 {
		t.Fatalf("Atomics.notify returned %v, want 1", result)
	}
	select {
	case runErr := <-errs:
		t.Fatal(runErr)
	case status := <-done:
		if status != "ok" { t.Fatalf("Atomics.wait returned %q, want ok", status) }
	case <-time.After(time.Second):
		t.Fatal("Atomics.wait was not woken by Atomics.notify")
	}
}

func TestAtomicsWaitNotifyUsesSharedByteOffsetAcrossElementWidths(t *testing.T) {
	store, err := newSharedByteStore(8)
	if err != nil { t.Fatal(err) }
	waitVM := New()
	waitBuffer := waitVM._newArrayBuffer(waitVM.getArrayBufferPrototype(), nil)
	waitBuffer.sharedData = store
	if err := waitVM.Set("waitBufferWide", waitBuffer.val); err != nil { t.Fatal(err) }
	notifyVM := New()
	notifyBuffer := notifyVM._newArrayBuffer(notifyVM.getArrayBufferPrototype(), nil)
	notifyBuffer.sharedData = store
	if err := notifyVM.Set("notifyBufferNarrow", notifyBuffer.val); err != nil { t.Fatal(err) }

	done := make(chan string, 1)
	errs := make(chan error, 1)
	go func() {
		result, runErr := waitVM.RunString(`Atomics.wait(new BigInt64Array(waitBufferWide), 0, 0n, 2000)`)
		if runErr != nil { errs <- runErr; return }
		done <- result.String()
	}()
	deadline := time.Now().Add(time.Second)
	for store.waiterCountAt(0, 8) == 0 && time.Now().Before(deadline) { time.Sleep(time.Millisecond) }
	if store.waiterCountAt(0, 8) != 1 { t.Fatal("BigInt64 waiter was not registered") }
	result, err := notifyVM.RunString(`Atomics.notify(new Int32Array(notifyBufferNarrow), 0, 1)`)
	if err != nil { t.Fatal(err) }
	if result.ToInteger() != 1 { t.Fatalf("cross-width notify returned %v, want 1", result) }
	select {
	case runErr := <-errs: t.Fatal(runErr)
	case status := <-done:
		if status != "ok" { t.Fatalf("cross-width wait returned %q, want ok", status) }
	case <-time.After(time.Second): t.Fatal("cross-width notify did not wake waiter")
	}
}

func TestAtomicsWaitNaNTimeoutAndNotifyOrdinaryBuffer(t *testing.T) {
	store, err := newSharedByteStore(4)
	if err != nil { t.Fatal(err) }
	waitVM := New()
	waitBuffer := waitVM._newArrayBuffer(waitVM.getArrayBufferPrototype(), nil)
	waitBuffer.sharedData = store
	if err := waitVM.Set("waitNaNShared", waitBuffer.val); err != nil { t.Fatal(err) }
	notifyVM := New()
	notifyBuffer := notifyVM._newArrayBuffer(notifyVM.getArrayBufferPrototype(), nil)
	notifyBuffer.sharedData = store
	if err := notifyVM.Set("notifyNaNShared", notifyBuffer.val); err != nil { t.Fatal(err) }
	ordinaryVM := New()
	ordinary := ordinaryVM.NewArrayBuffer(make([]byte, 4))
	if err := ordinaryVM.Set("waitOrdinary", ordinary); err != nil { t.Fatal(err) }
	ordinaryResult, err := ordinaryVM.RunString(`
		(() => {
			let waitRejected = false;
			let waitAsyncRejected = false;
			const view = new Int32Array(waitOrdinary);
			const notified = Atomics.notify(view, 0);
			try { Atomics.wait(view, 0, 0, 0); } catch (e) { waitRejected = e instanceof TypeError; }
			try { Atomics.waitAsync(view, 0, 0, 0); } catch (e) { waitAsyncRejected = e instanceof TypeError; }
			return notified === 0 && waitRejected && waitAsyncRejected;
		})()
	`)
	if err != nil { t.Fatal(err) }
	if !ordinaryResult.ToBoolean() { t.Fatal("ordinary-buffer wait/notify brand behavior is incorrect") }

	done := make(chan string, 1)
	errs := make(chan error, 1)
	go func() {
		result, runErr := waitVM.RunString(`Atomics.wait(new Int32Array(waitNaNShared), 0, 0, { valueOf() { return NaN; } })`)
		if runErr != nil { errs <- runErr; return }
		done <- result.String()
	}()
	deadline := time.Now().Add(time.Second)
	for store.waiterCountAt(0, 4) == 0 && time.Now().Before(deadline) { time.Sleep(time.Millisecond) }
	if store.waiterCountAt(0, 4) != 1 { t.Fatal("NaN-timeout waiter was not registered as an infinite wait") }
	result, err := notifyVM.RunString(`Atomics.notify(new Int32Array(notifyNaNShared), 0, 1)`)
	if err != nil { t.Fatal(err) }
	if result.ToInteger() != 1 { t.Fatalf("Atomics.notify returned %v, want 1", result) }
	select {
	case runErr := <-errs: t.Fatal(runErr)
	case status := <-done:
		if status != "ok" { t.Fatalf("NaN-timeout wait returned %q, want ok", status) }
	case <-time.After(time.Second): t.Fatal("NaN-timeout waiter was not woken")
	}
}

func TestAtomicsWaitTimeoutMismatchAndCoercionOrder(t *testing.T) {
	vm := New()
	buf := vm._newArrayBuffer(vm.getArrayBufferPrototype(), nil)
	store, err := newSharedByteStore(8)
	if err != nil { t.Fatal(err) }
	buf.sharedData = store
	if err := vm.Set("waitOrderBuffer", buf.val); err != nil { t.Fatal(err) }
	result, err := vm.RunString(`
		(() => {
			const view = new Int32Array(waitOrderBuffer);
			let mismatchTimeoutCoerced = false;
			const mismatchTimeout = { valueOf() { mismatchTimeoutCoerced = true; return 100; } };
			if (Atomics.wait(view, 0, 1, mismatchTimeout) !== "not-equal" || !mismatchTimeoutCoerced) return false;
			if (Atomics.wait(view, 0, 0, 1) !== "timed-out") return false;
			const timeout = { valueOf() { Atomics.store(view, 0, 1); return 100; } };
			if (Atomics.wait(view, 0, 0, timeout) !== "not-equal") return false;
			const big = new BigInt64Array(waitOrderBuffer);
			Atomics.store(big, 0, 0n);
			if (Atomics.wait(big, 0, 1n, 1) !== "not-equal") return false;
			if (Atomics.wait(big, 0, 0n, 1) !== "timed-out") return false;
			if (Atomics.notify(big, 0) !== 0) return false;
			let unsupported = false;
			try { Atomics.wait(new Uint32Array(waitOrderBuffer), 0, 0, 1); }
			catch (e) { unsupported = e instanceof TypeError; }
			return unsupported;
		})()
	`)
	if err != nil { t.Fatal(err) }
	if !result.ToBoolean() { t.Fatal("Atomics.wait mismatch, timeout, coercion order, or type validation failed") }
	if count := store.waiterCountAt(0, 4); count != 0 {
		t.Fatalf("Atomics.wait left %d stale Int32 waiters", count)
	}
	if count := store.waiterCountAt(0, 8); count != 0 {
		t.Fatalf("Atomics.wait left %d stale BigInt64 waiters", count)
	}
}

func TestAtomicsWaitCanBeInterrupted(t *testing.T) {
	vm := New()
	buf := vm._newArrayBuffer(vm.getArrayBufferPrototype(), nil)
	store, err := newSharedByteStore(4)
	if err != nil { t.Fatal(err) }
	buf.sharedData = store
	if err := vm.Set("interruptWaitBuffer", buf.val); err != nil { t.Fatal(err) }
	done := make(chan error, 1)
	go func() {
		_, runErr := vm.RunString(`Atomics.wait(new Int32Array(interruptWaitBuffer), 0, 0)`)
		done <- runErr
	}()
	deadline := time.Now().Add(time.Second)
	for store.waiterCountAt(0, 4) == 0 && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	if store.waiterCountAt(0, 4) != 1 {
		t.Fatal("Atomics.wait did not register before interruption")
	}
	vm.Interrupt("cancel blocking wait")
	select {
	case runErr := <-done:
		if _, ok := runErr.(*InterruptedError); !ok {
			t.Fatalf("RunString error = %T (%v), want *InterruptedError", runErr, runErr)
		}
	case <-time.After(time.Second):
		t.Fatal("Runtime.Interrupt did not cancel Atomics.wait")
	}
	if count := store.waiterCountAt(0, 4); count != 0 {
		t.Fatalf("interrupted Atomics.wait left %d stale waiters", count)
	}
}

func TestSharedByteStoreNotifyCountPreservesFIFO(t *testing.T) {
	store, err := newSharedByteStore(8)
	if err != nil {
		t.Fatal(err)
	}
	otherOffsetWaiter, equal, ok := store.waitAt(4, 4, bool(nativeEndian), 0, nil)
	if !ok || !equal {
		t.Fatalf("register waiter at independent offset: equal=%v ok=%v", equal, ok)
	}
	waiters := make([]*sharedWaiter, 3)
	for i := range waiters {
		waiter, equal, ok := store.waitAt(0, 4, bool(nativeEndian), 0, nil)
		if !ok || !equal {
			t.Fatalf("register waiter %d: equal=%v ok=%v", i, equal, ok)
		}
		waiters[i] = waiter
	}

	if got := store.notifyAt(0, 4, 0, nil); got != 0 {
		t.Fatalf("zero-count notify = %d, want 0", got)
	}
	if got := store.notifyAt(0, 4, 1, nil); got != 1 {
		t.Fatalf("first notify = %d, want 1", got)
	}
	select {
	case <-waiters[0].ready:
	default:
		t.Fatal("first registered waiter was not notified first")
	}
	for i := 1; i < len(waiters); i++ {
		select {
		case <-waiters[i].ready:
			t.Fatalf("waiter %d was notified before its FIFO turn", i)
		default:
		}
	}

	if got := store.notifyAt(0, 4, 2, nil); got != 2 {
		t.Fatalf("notify remaining waiters = %d, want 2", got)
	}
	for i, waiter := range waiters[1:] {
		select {
		case <-waiter.ready:
		default:
			t.Fatalf("waiter %d was not notified", i+1)
		}
	}
	if got := store.waiterCountAt(0, 4); got != 0 {
		t.Fatalf("remaining waiter count = %d, want 0", got)
	}
	select {
	case <-otherOffsetWaiter.ready:
		t.Fatal("notify at offset zero woke a waiter registered at offset four")
	default:
	}
	if got := store.waiterCountAt(4, 4); got != 1 {
		t.Fatalf("independent-offset waiter count = %d, want 1", got)
	}
	if got := store.notifyAt(4, 4, 1, nil); got != 1 {
		t.Fatalf("notify at independent offset = %d, want 1", got)
	}
	select {
	case <-otherOffsetWaiter.ready:
	default:
		t.Fatal("notify at offset four did not wake its waiter")
	}
}

func TestSharedByteStoreWaiterNotifyTimeoutArbitration(t *testing.T) {
	t.Run("notify wins", func(t *testing.T) {
		store, err := newSharedByteStore(4)
		if err != nil {
			t.Fatal(err)
		}
		waiter, equal, ok := store.waitAt(0, 4, bool(nativeEndian), 0, nil)
		if !ok || !equal {
			t.Fatalf("register waiter: equal=%v ok=%v", equal, ok)
		}
		if got := store.notifyAt(0, 4, 1, nil); got != 1 {
			t.Fatalf("notify count = %d, want 1", got)
		}
		if store.removeWaiter(0, 4, waiter) {
			t.Fatal("timeout removal succeeded after notify had claimed the waiter")
		}
		select {
		case <-waiter.ready:
		default:
			t.Fatal("notify claimed waiter without closing its ready channel")
		}
		if got := store.waiterCountAt(0, 4); got != 0 {
			t.Fatalf("waiter count after notify = %d, want 0", got)
		}
	})

	t.Run("timeout wins", func(t *testing.T) {
		store, err := newSharedByteStore(4)
		if err != nil {
			t.Fatal(err)
		}
		waiter, equal, ok := store.waitAt(0, 4, bool(nativeEndian), 0, nil)
		if !ok || !equal {
			t.Fatalf("register waiter: equal=%v ok=%v", equal, ok)
		}
		if !store.removeWaiter(0, 4, waiter) {
			t.Fatal("timeout failed to remove registered waiter")
		}
		if got := store.notifyAt(0, 4, 1, nil); got != 0 {
			t.Fatalf("notify count after timeout = %d, want 0", got)
		}
		select {
		case <-waiter.ready:
			t.Fatal("timed-out waiter was subsequently notified")
		default:
		}
		if got := store.waiterCountAt(0, 4); got != 0 {
			t.Fatalf("waiter count after timeout = %d, want 0", got)
		}
	})
}

func TestSharedByteStoreWaiterNotifyTimeoutConcurrentRace(t *testing.T) {
	for iteration := 0; iteration < 200; iteration++ {
		store, err := newSharedByteStore(4)
		if err != nil {
			t.Fatal(err)
		}
		waiter, equal, ok := store.waitAt(0, 4, bool(nativeEndian), 0, nil)
		if !ok || !equal {
			t.Fatalf("iteration %d: register waiter: equal=%v ok=%v", iteration, equal, ok)
		}

		start := make(chan struct{})
		timeoutWon := make(chan bool, 1)
		notifyWon := make(chan int, 1)
		go func() {
			<-start
			timeoutWon <- store.removeWaiter(0, 4, waiter)
		}()
		go func() {
			<-start
			notifyWon <- store.notifyAt(0, 4, 1, nil)
		}()
		close(start)

		timeoutRemoved := <-timeoutWon
		notified := <-notifyWon
		if timeoutRemoved == (notified == 1) {
			t.Fatalf("iteration %d: timeoutRemoved=%v notifyCount=%d; want exactly one winner", iteration, timeoutRemoved, notified)
		}
		select {
		case <-waiter.ready:
			if notified != 1 {
				t.Fatalf("iteration %d: waiter signaled without notify winning", iteration)
			}
		default:
			if !timeoutRemoved {
				t.Fatalf("iteration %d: neither timeout nor notify completed waiter", iteration)
			}
		}
		if got := store.waiterCountAt(0, 4); got != 0 {
			t.Fatalf("iteration %d: waiter count = %d, want 0", iteration, got)
		}
	}
}

func TestAtomicsWaitAsyncCrossRuntimePromiseCompletion(t *testing.T) {
	store, err := newSharedByteStore(4)
	if err != nil { t.Fatal(err) }
	waitVM := New()
	waitBuffer := waitVM._newArrayBuffer(waitVM.getArrayBufferPrototype(), nil)
	waitBuffer.sharedData = store
	if err := waitVM.Set("waitAsyncBuffer", waitBuffer.val); err != nil { t.Fatal(err) }
	notifier := make(chan struct{}, 4)
	waitVM.SetJobQueueNotifier(func() { notifier <- struct{}{} })
	if _, err := waitVM.RunString(`
		const outcome = Atomics.waitAsync(new Int32Array(waitAsyncBuffer), 0, 0, 2000);
		if (!outcome.async || !(outcome.value instanceof Promise)) throw new Error("waitAsync should return a Promise");
		outcome.value.then(value => { globalThis.waitAsyncResult = value; });
	`); err != nil { t.Fatal(err) }

	notifyVM := New()
	notifyBuffer := notifyVM._newArrayBuffer(notifyVM.getArrayBufferPrototype(), nil)
	notifyBuffer.sharedData = store
	if err := notifyVM.Set("notifyAsyncBuffer", notifyBuffer.val); err != nil { t.Fatal(err) }
	if _, err := notifyVM.RunString(`Atomics.notify(new Int32Array(notifyAsyncBuffer), 0, 1)`); err != nil { t.Fatal(err) }
	select {
	case <-notifier:
	case <-time.After(time.Second):
		t.Fatal("waitAsync did not notify the host scheduler")
	}
	waitVM.RunJobs()
	result, err := waitVM.RunString(`globalThis.waitAsyncResult`)
	if err != nil { t.Fatal(err) }
	if result.String() != "ok" { t.Fatalf("waitAsync resolved to %q, want ok", result) }
}

func TestAtomicsWaitAsyncNotifyAcrossElementWidths(t *testing.T) {
	store, err := newSharedByteStore(8)
	if err != nil {
		t.Fatal(err)
	}

	waitVM := New()
	waitBuffer := waitVM._newArrayBuffer(waitVM.getArrayBufferPrototype(), nil)
	waitBuffer.sharedData = store
	if err := waitVM.Set("waitAsyncWideBuffer", waitBuffer.val); err != nil {
		t.Fatal(err)
	}
	notified := make(chan struct{}, 1)
	waitVM.SetJobQueueNotifier(func() {
		select {
		case notified <- struct{}{}:
		default:
		}
	})
	if _, err := waitVM.RunString(`
		const outcome = Atomics.waitAsync(new BigInt64Array(waitAsyncWideBuffer), 0, 0n);
		if (!outcome.async || !(outcome.value instanceof Promise)) {
			throw new Error("expected an asynchronous BigInt64 wait");
		}
		outcome.value.then(value => { globalThis.waitAsyncWideResult = value; });
	`); err != nil {
		t.Fatal(err)
	}

	notifyVM := New()
	notifyBuffer := notifyVM._newArrayBuffer(notifyVM.getArrayBufferPrototype(), nil)
	notifyBuffer.sharedData = store
	if err := notifyVM.Set("notifyAsyncNarrowBuffer", notifyBuffer.val); err != nil {
		t.Fatal(err)
	}
	count, err := notifyVM.RunString(`Atomics.notify(new Int32Array(notifyAsyncNarrowBuffer), 0, 1)`)
	if err != nil {
		t.Fatal(err)
	}
	if got := count.ToInteger(); got != 1 {
		t.Fatalf("cross-width Atomics.notify count = %d, want 1", got)
	}

	select {
	case <-notified:
	case <-time.After(time.Second):
		t.Fatal("cross-width notify did not enqueue the async waiter completion")
	}
	waitVM.RunJobs()
	result, err := waitVM.RunString(`globalThis.waitAsyncWideResult`)
	if err != nil {
		t.Fatal(err)
	}
	if result.String() != "ok" {
		t.Fatalf("cross-width waitAsync resolved to %q, want ok", result)
	}
	if got := store.waiterCountAt(0, 8); got != 0 {
		t.Fatalf("cross-width waitAsync left %d stale waiters", got)
	}
}

func TestAtomicsWaitAsyncImmediateAndTimeoutCompletion(t *testing.T) {
	vm := New()
	buf := vm._newArrayBuffer(vm.getArrayBufferPrototype(), nil)
	store, err := newSharedByteStore(4)
	if err != nil { t.Fatal(err) }
	buf.sharedData = store
	if err := vm.Set("waitAsyncImmediateBuffer", buf.val); err != nil { t.Fatal(err) }
	result, err := vm.RunString(`
		(() => {
			const view = new Int32Array(waitAsyncImmediateBuffer);
			const mismatch = Atomics.waitAsync(view, 0, 1, 100);
			if (mismatch.async || mismatch.value !== "not-equal") return false;
			const timeout = Atomics.waitAsync(view, 0, 0, 0);
			return !timeout.async && timeout.value === "timed-out";
		})()
	`)
	if err != nil { t.Fatal(err) }
	if !result.ToBoolean() { t.Fatal("waitAsync immediate result shape or status is incorrect") }

	notifier := make(chan struct{}, 2)
	vm.SetJobQueueNotifier(func() { notifier <- struct{}{} })
	if _, err := vm.RunString(`
		const timeoutOutcome = Atomics.waitAsync(new Int32Array(waitAsyncImmediateBuffer), 0, 0, 5);
		timeoutOutcome.value.then(value => { globalThis.waitAsyncTimeoutResult = value; });
	`); err != nil { t.Fatal(err) }
	select {
	case <-notifier:
	case <-time.After(time.Second):
		t.Fatal("waitAsync timeout did not notify the host scheduler")
	}
	vm.RunJobs()
	result, err = vm.RunString(`globalThis.waitAsyncTimeoutResult`)
	if err != nil { t.Fatal(err) }
	if result.String() != "timed-out" { t.Fatalf("waitAsync timeout resolved to %q, want timed-out", result) }
}

func TestAtomicsWaitAsyncImmediateAndNotify(t *testing.T) {
	store, err := newSharedByteStore(4)
	if err != nil {
		t.Fatal(err)
	}
	waitVM := New()
	waitBuffer := waitVM._newArrayBuffer(waitVM.getArrayBufferPrototype(), nil)
	waitBuffer.sharedData = store
	if err := waitVM.Set("waitAsyncBuffer", waitBuffer.val); err != nil {
		t.Fatal(err)
	}

	value, err := waitVM.RunString(`Atomics.waitAsync(new Int32Array(waitAsyncBuffer), 0, 1, 1000)`)
	if err != nil {
		t.Fatal(err)
	}
	immediate := value.(*Object)
	if immediate.Get("async").ToBoolean() || immediate.Get("value").String() != "not-equal" {
		t.Fatalf("mismatch result = {async:%v, value:%v}, want immediate not-equal", immediate.Get("async"), immediate.Get("value"))
	}

	value, err = waitVM.RunString(`Atomics.waitAsync(new Int32Array(waitAsyncBuffer), 0, 0, 0)`)
	if err != nil {
		t.Fatal(err)
	}
	immediate = value.(*Object)
	if immediate.Get("async").ToBoolean() || immediate.Get("value").String() != "timed-out" {
		t.Fatalf("zero-timeout result = {async:%v, value:%v}, want immediate timed-out", immediate.Get("async"), immediate.Get("value"))
	}

	notified := make(chan struct{}, 1)
	waitVM.SetJobQueueNotifier(func() {
		select {
		case notified <- struct{}{}:
		default:
		}
	})
	value, err = waitVM.RunString(`Atomics.waitAsync(new Int32Array(waitAsyncBuffer), 0, 0, 1000)`)
	if err != nil {
		t.Fatal(err)
	}
	asyncResult := value.(*Object)
	if !asyncResult.Get("async").ToBoolean() {
		t.Fatal("non-zero timeout result was not asynchronous")
	}
	promiseObject, ok := asyncResult.Get("value").(*Object)
	if !ok {
		t.Fatalf("async result value = %T, want Promise object", asyncResult.Get("value"))
	}
	promise, ok := promiseObject.self.(*Promise)
	if !ok {
		t.Fatalf("async result value has type %T, want *Promise", promiseObject.self)
	}
	if promise.State() != PromiseStatePending {
		t.Fatalf("Promise state before notify = %v, want pending", promise.State())
	}

	notifyVM := New()
	notifyBuffer := notifyVM._newArrayBuffer(notifyVM.getArrayBufferPrototype(), nil)
	notifyBuffer.sharedData = store
	if err := notifyVM.Set("notifyAsyncBuffer", notifyBuffer.val); err != nil {
		t.Fatal(err)
	}
	notifyResult, err := notifyVM.RunString(`Atomics.notify(new Int32Array(notifyAsyncBuffer), 0, 1)`)
	if err != nil {
		t.Fatal(err)
	}
	if got := notifyResult.ToInteger(); got != 1 {
		t.Fatalf("notify count = %d, want 1", got)
	}

	select {
	case <-notified:
	case <-time.After(time.Second):
		t.Fatal("async waiter did not notify the Runtime job queue")
	}
	waitVM.RunJobs()
	if promise.State() != PromiseStateFulfilled || promise.Result().String() != "ok" {
		t.Fatalf("Promise after notify = state %v, result %v; want fulfilled ok", promise.State(), promise.Result())
	}
}

func TestAtomicsWaitAsyncTimeout(t *testing.T) {
	store, err := newSharedByteStore(4)
	if err != nil {
		t.Fatal(err)
	}
	vm := New()
	buffer := vm._newArrayBuffer(vm.getArrayBufferPrototype(), nil)
	buffer.sharedData = store
	if err := vm.Set("waitAsyncTimeoutBuffer", buffer.val); err != nil {
		t.Fatal(err)
	}
	notified := make(chan struct{}, 1)
	vm.SetJobQueueNotifier(func() {
		select {
		case notified <- struct{}{}:
		default:
		}
	})

	value, err := vm.RunString(`Atomics.waitAsync(new Int32Array(waitAsyncTimeoutBuffer), 0, 0, 5)`)
	if err != nil {
		t.Fatal(err)
	}
	result := value.(*Object)
	if !result.Get("async").ToBoolean() {
		t.Fatal("finite positive timeout should return an asynchronous result")
	}
	promiseObject, ok := result.Get("value").(*Object)
	if !ok {
		t.Fatalf("result value = %T, want Promise", result.Get("value"))
	}
	promise, ok := promiseObject.self.(*Promise)
	if !ok {
		t.Fatalf("result value has type %T, want *Promise", promiseObject.self)
	}
	select {
	case <-notified:
	case <-time.After(time.Second):
		t.Fatal("timeout did not enqueue an async Runtime job")
	}
	vm.RunJobs()
	if promise.State() != PromiseStateFulfilled || promise.Result().String() != "timed-out" {
		t.Fatalf("Promise after timeout = state %v, result %v; want fulfilled timed-out", promise.State(), promise.Result())
	}
	if got := store.waiterCountAt(0, 4); got != 0 {
		t.Fatalf("timed-out waitAsync left %d stale waiters", got)
	}
}

func TestAtomicsWaitAsyncNotifyCountWakesWaitersInOrder(t *testing.T) {
	store, err := newSharedByteStore(8)
	if err != nil { t.Fatal(err) }
	makeWaiter := func(bufferName, resultName, byteOffset string) (*Runtime, chan struct{}) {
		vm := New()
		buf := vm._newArrayBuffer(vm.getArrayBufferPrototype(), nil)
		buf.sharedData = store
		if err := vm.Set(bufferName, buf.val); err != nil { t.Fatal(err) }
		notifier := make(chan struct{}, 2)
		vm.SetJobQueueNotifier(func() { notifier <- struct{}{} })
		script := "const outcome = Atomics.waitAsync(new Int32Array(" + bufferName + ", " + byteOffset + "), 0, 0); outcome.value.then(value => { globalThis." + resultName + " = value; });"
		if _, err := vm.RunString(script); err != nil { t.Fatal(err) }
		return vm, notifier
	}
	firstVM, firstNotifier := makeWaiter("firstWaitAsyncBuffer", "firstWaitAsyncResult", "0")
	secondVM, secondNotifier := makeWaiter("secondWaitAsyncBuffer", "secondWaitAsyncResult", "0")
	otherOffsetVM, otherOffsetNotifier := makeWaiter("otherOffsetWaitAsyncBuffer", "otherOffsetWaitAsyncResult", "4")
	notifyVM := New()
	notifyBuffer := notifyVM._newArrayBuffer(notifyVM.getArrayBufferPrototype(), nil)
	notifyBuffer.sharedData = store
	if err := notifyVM.Set("notifyWaitAsyncBuffer", notifyBuffer.val); err != nil { t.Fatal(err) }

	result, err := notifyVM.RunString(`Atomics.notify(new Int32Array(notifyWaitAsyncBuffer), 0, 1)`)
	if err != nil { t.Fatal(err) }
	if result.ToInteger() != 1 { t.Fatalf("first notify returned %v, want 1", result) }
	select {
	case <-firstNotifier:
	case <-time.After(time.Second): t.Fatal("first waiter was not woken first")
	}
	select {
	case <-secondNotifier:
		t.Fatal("notify count 1 woke more than one waiter")
	default:
	}
	select {
	case <-otherOffsetNotifier:
		t.Fatal("notify at byte offset zero woke a waiter at byte offset four")
	default:
	}
	firstVM.RunJobs()
	firstResult, err := firstVM.RunString(`globalThis.firstWaitAsyncResult`)
	if err != nil { t.Fatal(err) }
	if firstResult.String() != "ok" { t.Fatalf("first waiter resolved to %q", firstResult) }
	secondPending, err := secondVM.RunString(`globalThis.secondWaitAsyncResult`)
	if err != nil { t.Fatal(err) }
	if secondPending != _undefined { t.Fatalf("second waiter resolved early to %v", secondPending) }
	otherOffsetPending, err := otherOffsetVM.RunString(`globalThis.otherOffsetWaitAsyncResult`)
	if err != nil { t.Fatal(err) }
	if otherOffsetPending != _undefined { t.Fatalf("other-offset waiter resolved early to %v", otherOffsetPending) }

	result, err = notifyVM.RunString(`Atomics.notify(new Int32Array(notifyWaitAsyncBuffer), 0, 1)`)
	if err != nil { t.Fatal(err) }
	if result.ToInteger() != 1 { t.Fatalf("second notify returned %v, want 1", result) }
	select {
	case <-secondNotifier:
	case <-time.After(time.Second): t.Fatal("second waiter was not woken")
	}
	secondVM.RunJobs()
	secondResult, err := secondVM.RunString(`globalThis.secondWaitAsyncResult`)
	if err != nil { t.Fatal(err) }
	if secondResult.String() != "ok" { t.Fatalf("second waiter resolved to %q", secondResult) }

	result, err = notifyVM.RunString(`Atomics.notify(new Int32Array(notifyWaitAsyncBuffer, 4), 0, 1)`)
	if err != nil { t.Fatal(err) }
	if result.ToInteger() != 1 { t.Fatalf("other-offset notify returned %v, want 1", result) }
	select {
	case <-otherOffsetNotifier:
	case <-time.After(time.Second): t.Fatal("other-offset waiter was not woken")
	}
	otherOffsetVM.RunJobs()
	otherOffsetResult, err := otherOffsetVM.RunString(`globalThis.otherOffsetWaitAsyncResult`)
	if err != nil { t.Fatal(err) }
	if otherOffsetResult.String() != "ok" { t.Fatalf("other-offset waiter resolved to %q", otherOffsetResult) }
}

func TestAtomicsWaitAsyncTimeoutCoercionAndOrdinaryBuffer(t *testing.T) {
	vm := New()
	shared := vm._newArrayBuffer(vm.getArrayBufferPrototype(), nil)
	store, err := newSharedByteStore(4)
	if err != nil {
		t.Fatal(err)
	}
	shared.sharedData = store
	if err := vm.Set("waitAsyncCoercionBuffer", shared.val); err != nil {
		t.Fatal(err)
	}
	ordinary := vm.NewArrayBuffer(make([]byte, 4))
	if err := vm.Set("waitAsyncOrdinaryBuffer", ordinary); err != nil {
		t.Fatal(err)
	}

	result, err := vm.RunString(`
		(() => {
			const view = new Int32Array(waitAsyncCoercionBuffer);
			let coerced = false;
			const mismatch = Atomics.waitAsync(view, 0, 1, {
				valueOf() { coerced = true; return 10; }
			});
			if (mismatch.async || mismatch.value !== "not-equal" || !coerced) return false;

			const negative = Atomics.waitAsync(view, 0, 0, -1);
			if (negative.async || negative.value !== "timed-out") return false;

			const nan = Atomics.waitAsync(view, 0, 0, NaN);
			if (!nan.async || !(nan.value instanceof Promise)) return false;
			nan.value.then(value => { globalThis.waitAsyncCoercionStatus = value; });
			if (Atomics.notify(view, 0, 1) !== 1) return false;

			let rejected = false;
			try {
				Atomics.waitAsync(new Int32Array(waitAsyncOrdinaryBuffer), 0, 0, 1);
			} catch (e) {
				rejected = e instanceof TypeError;
			}
			return rejected;
		})()
	`)
	if err != nil {
		t.Fatal(err)
	}
	if !result.ToBoolean() {
		t.Fatal("waitAsync timeout coercion, NaN, or buffer brand behavior is incorrect")
	}
	status, err := vm.RunString("globalThis.waitAsyncCoercionStatus")
	if err != nil {
		t.Fatal(err)
	}
	if status.String() != "ok" {
		t.Fatalf("NaN-timeout waitAsync resolved to %q, want ok", status)
	}
	if got := store.waiterCountAt(0, 4); got != 0 {
		t.Fatalf("waitAsync coercion test left %d stale waiters", got)
	}
}


func TestAtomicsWaitAsyncValueAndTimeoutCoercionOrder(t *testing.T) {
	vm := New()
	buf := vm._newArrayBuffer(vm.getArrayBufferPrototype(), nil)
	store, err := newSharedByteStore(4)
	if err != nil {
		t.Fatal(err)
	}
	buf.sharedData = store
	if err := vm.Set("waitAsyncOrderBuffer", buf.val); err != nil {
		t.Fatal(err)
	}

	result, err := vm.RunString(`
		(() => {
			const events = [];
			const view = new Int32Array(waitAsyncOrderBuffer);
			const expected = { valueOf() { events.push("value"); return 0; } };
			const timeout = { valueOf() { events.push("timeout"); return 0; } };
			const outcome = Atomics.waitAsync(view, 0, expected, timeout);
			return events.join(",") === "value,timeout" &&
				!outcome.async && outcome.value === "timed-out";
		})()
	`)
	if err != nil {
		t.Fatal(err)
	}
	if !result.ToBoolean() {
		t.Fatal("Atomics.waitAsync must convert expected value before timeout")
	}
}

func TestAtomicsWaitAsyncBigInt64Notify(t *testing.T) {
	store, err := newSharedByteStore(8)
	if err != nil {
		t.Fatal(err)
	}
	waitVM := New()
	waitBuffer := waitVM._newArrayBuffer(waitVM.getArrayBufferPrototype(), nil)
	waitBuffer.sharedData = store
	if err := waitVM.Set("waitAsyncBigIntBuffer", waitBuffer.val); err != nil {
		t.Fatal(err)
	}
	notified := make(chan struct{}, 1)
	waitVM.SetJobQueueNotifier(func() {
		select {
		case notified <- struct{}{}:
		default:
		}
	})
	if _, err := waitVM.RunString(`
		const outcome = Atomics.waitAsync(new BigInt64Array(waitAsyncBigIntBuffer), 0, 0n, 2000);
		if (!outcome.async || !(outcome.value instanceof Promise)) throw new Error("expected async Promise");
		outcome.value.then(value => { globalThis.waitAsyncBigIntResult = value; });
	`); err != nil {
		t.Fatal(err)
	}

	notifyVM := New()
	notifyBuffer := notifyVM._newArrayBuffer(notifyVM.getArrayBufferPrototype(), nil)
	notifyBuffer.sharedData = store
	if err := notifyVM.Set("notifyAsyncBigIntBuffer", notifyBuffer.val); err != nil {
		t.Fatal(err)
	}
	count, err := notifyVM.RunString(`Atomics.notify(new BigInt64Array(notifyAsyncBigIntBuffer), 0, 1)`)
	if err != nil {
		t.Fatal(err)
	}
	if got := count.ToInteger(); got != 1 {
		t.Fatalf("BigInt64 notify count = %d, want 1", got)
	}
	select {
	case <-notified:
	case <-time.After(time.Second):
		t.Fatal("BigInt64 waitAsync did not enqueue its completion")
	}
	waitVM.RunJobs()
	result, err := waitVM.RunString("globalThis.waitAsyncBigIntResult")
	if err != nil {
		t.Fatal(err)
	}
	if result.String() != "ok" {
		t.Fatalf("BigInt64 waitAsync resolved to %q, want ok", result)
	}
}

func TestAtomicsWaitAsyncNotifyTimeoutRaceCompletesOnce(t *testing.T) {
	const iterations = 50
	for iteration := 0; iteration < iterations; iteration++ {
		store, err := newSharedByteStore(4)
		if err != nil {
			t.Fatal(err)
		}
		waitVM := New()
		waitBuffer := waitVM._newArrayBuffer(waitVM.getArrayBufferPrototype(), nil)
		waitBuffer.sharedData = store
		if err := waitVM.Set("waitAsyncRaceBuffer", waitBuffer.val); err != nil {
			t.Fatal(err)
		}
		completed := make(chan struct{}, 1)
		waitVM.SetJobQueueNotifier(func() {
			select {
			case completed <- struct{}{}:
			default:
			}
		})
		if _, err := waitVM.RunString(`
			const outcome = Atomics.waitAsync(new Int32Array(waitAsyncRaceBuffer), 0, 0, 1000);
			outcome.value.then(value => { globalThis.waitAsyncRaceResult = value; });
		`); err != nil {
			t.Fatal(err)
		}
		if got := store.waiterCountAt(0, 4); got != 1 {
			t.Fatalf("iteration %d: registered waiters = %d, want 1", iteration, got)
		}

		notifyVM := New()
		notifyBuffer := notifyVM._newArrayBuffer(notifyVM.getArrayBufferPrototype(), nil)
		notifyBuffer.sharedData = store
		if err := notifyVM.Set("notifyAsyncRaceBuffer", notifyBuffer.val); err != nil {
			t.Fatal(err)
		}
		type notifyResult struct {
			count int64
			err   error
		}
		notifyDone := make(chan notifyResult, 1)
		go func() {
			value, err := notifyVM.RunString(`Atomics.notify(new Int32Array(notifyAsyncRaceBuffer), 0, 1)`)
			if err != nil {
				notifyDone <- notifyResult{err: err}
				return
			}
			notifyDone <- notifyResult{count: value.ToInteger()}
		}()

		var notified notifyResult
		select {
		case notified = <-notifyDone:
		case <-time.After(time.Second):
			t.Fatalf("iteration %d: notify operation did not finish", iteration)
		}
		if notified.err != nil {
			t.Fatalf("iteration %d: notify failed: %v", iteration, notified.err)
		}
		select {
		case <-completed:
		case <-time.After(time.Second):
			t.Fatalf("iteration %d: neither notify nor timeout enqueued completion", iteration)
		}
		waitVM.RunJobs()
		result, err := waitVM.RunString("globalThis.waitAsyncRaceResult")
		if err != nil {
			t.Fatalf("iteration %d: read Promise result: %v", iteration, err)
		}
		switch notified.count {
		case 1:
			if result.String() != "ok" {
				t.Fatalf("iteration %d: notify won but Promise resolved to %q", iteration, result)
			}
		case 0:
			if result.String() != "timed-out" {
				t.Fatalf("iteration %d: timeout won but Promise resolved to %q", iteration, result)
			}
		default:
			t.Fatalf("iteration %d: notify count = %d, want 0 or 1", iteration, notified.count)
		}
		if got := store.waiterCountAt(0, 4); got != 0 {
			t.Fatalf("iteration %d: stale waiter count = %d, want 0", iteration, got)
		}
	}
}


func TestAtomicsWaitAsyncSameRuntimeNotifyPreservesPromiseJobOrder(t *testing.T) {
	vm := New()
	buf := vm._newArrayBuffer(vm.getArrayBufferPrototype(), nil)
	store, err := newSharedByteStore(4)
	if err != nil { t.Fatal(err) }
	buf.sharedData = store
	if err := vm.Set("sameRuntimeWaitAsyncBuffer", buf.val); err != nil { t.Fatal(err) }
	if _, err := vm.RunString(`
		globalThis.sameRuntimeWaitAsyncOrder = [];
		const view = new Int32Array(sameRuntimeWaitAsyncBuffer);
		const outcome = Atomics.waitAsync(view, 0, 0, 1000);
		outcome.value.then(() => sameRuntimeWaitAsyncOrder.push("wait"));
		Atomics.notify(view, 0, 1);
		Promise.resolve().then(() => sameRuntimeWaitAsyncOrder.push("later"));
	`); err != nil { t.Fatal(err) }
	result, err := vm.RunString(`sameRuntimeWaitAsyncOrder.join(",")`)
	if err != nil { t.Fatal(err) }
	if result.String() != "wait,later" {
		t.Fatalf("same-agent waitAsync Promise job order = %q, want wait,later", result)
	}
}



func TestSharedArrayBufferSliceReturnsIndependentSnapshot(t *testing.T) {
	const SCRIPT = `
	var source = new SharedArrayBuffer(8);
	var sourceView = new Uint8Array(source);
	for (var i = 0; i < sourceView.length; i++) {
		sourceView[i] = i + 10;
	}
	var copy = source.slice(2, 6);
	if (!(copy instanceof SharedArrayBuffer) || copy === source || copy.byteLength !== 4) {
		throw new Error("slice did not create an independent SharedArrayBuffer");
	}
	var copyView = new Uint8Array(copy);
	if (copyView.join(",") !== "12,13,14,15") {
		throw new Error("unexpected slice contents: " + copyView.join(","));
	}
	sourceView[2] = 99;
	if (copyView[0] !== 12) {
		throw new Error("slice result aliases the source buffer");
	}
	var tail = source.slice(-3, -1);
	if (new Uint8Array(tail).join(",") !== "15,16") {
		throw new Error("negative slice indices were not normalized");
	}
	`;
	testScript(SCRIPT, _undefined, t)
}


func TestSharedArrayBufferSliceSpeciesValidationAndOrdering(t *testing.T) {
	vm := New()
	result, err := vm.RunString(`(() => {
		function withSpecies(source, species) {
			Object.defineProperty(source, "constructor", {
				configurable: true,
				value: { [Symbol.species]: species }
			});
			return source;
		}
		function throwsTypeError(fn) {
			try { fn(); } catch (error) { return error instanceof TypeError; }
			return false;
		}

		const source = new SharedArrayBuffer(4);
		new Uint8Array(source).set([3, 5, 7, 9]);
		let requestedLength = -1;
		let speciesRan = false;
		const oversized = withSpecies(source, function(length) {
			speciesRan = true;
			requestedLength = length;
			return new SharedArrayBuffer(length + 2);
		});
		const copy = oversized.slice(1, 3);
		if (!speciesRan || requestedLength !== 2 || copy.byteLength !== 4) return false;
		if (new Uint8Array(copy).join(",") !== "5,7,0,0") return false;

		const tooSmall = withSpecies(new SharedArrayBuffer(4), function() {
			return new SharedArrayBuffer(1);
		});
		if (!throwsTypeError(() => tooSmall.slice(0, 2))) return false;

		const wrongType = withSpecies(new SharedArrayBuffer(4), function() {
			return new ArrayBuffer(4);
		});
		if (!throwsTypeError(() => wrongType.slice(0, 1))) return false;

		const sameBuffer = new SharedArrayBuffer(4);
		const sameResult = withSpecies(sameBuffer, function() { return sameBuffer; });
		if (!throwsTypeError(() => sameResult.slice(0, 1))) return false;

		const order = [];
		const ordered = withSpecies(new SharedArrayBuffer(8), function(length) {
			order.push("species");
			return new SharedArrayBuffer(length);
		});
		ordered.slice(
			{ valueOf() { order.push("start"); return 1; } },
			{ valueOf() { order.push("end"); return 5; } }
		);
		if (order.join(",") !== "start,end,species") return false;

		const zeroLengthWrongType = withSpecies(new SharedArrayBuffer(4), function() {
			return new ArrayBuffer(0);
		});
		if (!throwsTypeError(() => zeroLengthWrongType.slice(2, 2))) return false;
		const zeroLengthSame = new SharedArrayBuffer(4);
		const zeroLengthSameSpecies = withSpecies(zeroLengthSame, function() { return zeroLengthSame; });
		if (!throwsTypeError(() => zeroLengthSameSpecies.slice(2, 2))) return false;

		let speciesAfterAbruptConversion = false;
		const abrupt = withSpecies(new SharedArrayBuffer(4), function(length) {
			speciesAfterAbruptConversion = true;
			return new SharedArrayBuffer(length);
		});
		let conversionThrew = false;
		try {
			abrupt.slice({ valueOf() { throw new Error("start conversion"); } });
		} catch (error) {
			conversionThrew = error.message === "start conversion";
		}
		if (!conversionThrew || speciesAfterAbruptConversion) return false;
		return true;
	})()`)
	if err != nil {
		t.Fatal(err)
	}
	if !result.ToBoolean() {
		t.Fatal("SharedArrayBuffer slice must validate species results and preserve constructor length semantics")
	}
}
