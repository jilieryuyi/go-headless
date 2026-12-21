package headlessjs

import (
	"bytes"
	"math/big"
	"reflect"
	"sync"
	"testing"
)

func TestUint16ArrayObject(t *testing.T) {
	vm := New()
	buf := vm._newArrayBuffer(vm.global.ArrayBufferPrototype, nil)
	buf.data = make([]byte, 16)
	if nativeEndian == littleEndian {
		buf.data[2] = 0xFE
		buf.data[3] = 0xCA
	} else {
		buf.data[2] = 0xCA
		buf.data[3] = 0xFE
	}
	a := vm.newUint16ArrayObject(buf, 1, 1, nil)
	v := a.getIdx(valueInt(0), nil)
	if v != valueInt(0xCAFE) {
		t.Fatalf("v: %v", v)
	}
}

func TestArrayBufferGoWrapper(t *testing.T) {
	vm := New()
	data := []byte{0xAA, 0xBB}
	buf := vm.NewArrayBuffer(data)
	vm.Set("buf", buf)
	_, err := vm.RunString(`
	var a = new Uint8Array(buf);
	if (a.length !== 2 || a[0] !== 0xAA || a[1] !== 0xBB) {
		throw new Error(a);
	}
	`)
	if err != nil {
		t.Fatal(err)
	}
	ret, err := vm.RunString(`
	var b = Uint8Array.of(0xCC, 0xDD);
	b.buffer;
	`)
	if err != nil {
		t.Fatal(err)
	}
	buf1 := ret.Export().(ArrayBuffer)
	data1 := buf1.Bytes()
	if len(data1) != 2 || data1[0] != 0xCC || data1[1] != 0xDD {
		t.Fatal(data1)
	}
	if buf1.Detached() {
		t.Fatal("buf1.Detached() returned true")
	}
	if !buf1.Detach() {
		t.Fatal("buf1.Detach() returned false")
	}
	if !buf1.Detached() {
		t.Fatal("buf1.Detached() returned false")
	}
	_, err = vm.RunString(`
	if (b[0] !== undefined) {
		throw new Error("b[0] !== undefined");
	}
	`)
	if err != nil {
		t.Fatal(err)
	}
}

func TestTypedArrayIdx(t *testing.T) {
	const SCRIPT = `
	var a = new Uint8Array(1);

	// 32-bit integer overflow, should not panic on 32-bit architectures
	if (a[4294967297] !== undefined) {
		throw new Error("4294967297");
	}

	// Canonical non-integer
	a["Infinity"] = 8;
	if (a["Infinity"] !== undefined) {
		throw new Error("Infinity");
	}
	a["NaN"] = 1;
	if (a["NaN"] !== undefined) {
		throw new Error("NaN");
	}

	// Non-canonical integer
	a["00"] = "00";
	if (a["00"] !== "00") {
		throw new Error("00");
	}

	// Non-canonical non-integer
	a["1e-3"] = "1e-3";
	if (a["1e-3"] !== "1e-3") {
		throw new Error("1e-3");
	}
	if (a["0.001"] !== undefined) {
		throw new Error("0.001");
	}

	// Negative zero
	a["-0"] = 88;
	if (a["-0"] !== undefined) {
		throw new Error("-0");
	}

	if (a[0] !== 0) {
		throw new Error("0");
	}

	a["9007199254740992"] = 1;
	if (a["9007199254740992"] !== undefined) {
		throw new Error("9007199254740992");
	}
	a["-9007199254740992"] = 1;
	if (a["-9007199254740992"] !== undefined) {
		throw new Error("-9007199254740992");
	}

	// Safe integer overflow, not canonical (Number("9007199254740993") === 9007199254740992)
	a["9007199254740993"] = 1;
	if (a["9007199254740993"] !== 1) {
		throw new Error("9007199254740993");
	}
	a["-9007199254740993"] = 1;
	if (a["-9007199254740993"] !== 1) {
		throw new Error("-9007199254740993");
	}

	// Safe integer overflow, canonical Number("9007199254740994") == 9007199254740994
	a["9007199254740994"] = 1;
	if (a["9007199254740994"] !== undefined) {
		throw new Error("9007199254740994");
	}
	a["-9007199254740994"] = 1;
	if (a["-9007199254740994"] !== undefined) {
		throw new Error("-9007199254740994");
	}
	`

	testScript(SCRIPT, _undefined, t)
}

func TestTypedArraySetDetachedBuffer(t *testing.T) {
	const SCRIPT = `
	let sample = new Uint8Array([42]);
	$DETACHBUFFER(sample.buffer);
	sample[0] = 1;

	assert.sameValue(sample[0], undefined, 'sample[0] = 1 is undefined');
	sample['1.1'] = 1;
	assert.sameValue(sample['1.1'], undefined, 'sample[\'1.1\'] = 1 is undefined');
	sample['-0'] = 1;
	assert.sameValue(sample['-0'], undefined, 'sample[\'-0\'] = 1 is undefined');
	sample['-1'] = 1;
	assert.sameValue(sample['-1'], undefined, 'sample[\'-1\'] = 1 is undefined');
	sample['1'] = 1;
	assert.sameValue(sample['1'], undefined, 'sample[\'1\'] = 1 is undefined');
	sample['2'] = 1;
	assert.sameValue(sample['2'], undefined, 'sample[\'2\'] = 1 is undefined');	
	`
	vm := New()
	vm.Set("$DETACHBUFFER", func(buf *ArrayBuffer) {
		buf.Detach()
	})
	vm.testScriptWithTestLib(SCRIPT, _undefined, t)
}

func TestTypedArrayDefinePropDetachedBuffer(t *testing.T) {
	const SCRIPT = `
	var desc = {
	  value: 0,
	  configurable: false,
	  enumerable: true,
	  writable: true
	};
	
	var obj = {
	  valueOf: function() {
		throw new Error("valueOf() was called");
	  }
	};
	let sample = new Uint8Array(42);
	$DETACHBUFFER(sample.buffer);
	
	assert.sameValue(
	Reflect.defineProperty(sample, "0", desc),
	false,
	'Reflect.defineProperty(sample, "0", {value: 0, configurable: false, enumerable: true, writable: true} ) must return false'
	);
	
	assert.sameValue(
	Reflect.defineProperty(sample, "-1", desc),
	false,
	'Reflect.defineProperty(sample, "-1", {value: 0, configurable: false, enumerable: true, writable: true} ) must return false'
	);
	
	assert.sameValue(
	Reflect.defineProperty(sample, "1.1", desc),
	false,
	'Reflect.defineProperty(sample, "1.1", {value: 0, configurable: false, enumerable: true, writable: true} ) must return false'
	);
	
	assert.sameValue(
	Reflect.defineProperty(sample, "-0", desc),
	false,
	'Reflect.defineProperty(sample, "-0", {value: 0, configurable: false, enumerable: true, writable: true} ) must return false'
	);
	
	assert.sameValue(
	Reflect.defineProperty(sample, "2", {
	  configurable: true,
	  enumerable: true,
	  writable: true,
	  value: obj
	}),
	false,
	'Reflect.defineProperty(sample, "2", {configurable: true, enumerable: true, writable: true, value: obj}) must return false'
	);
	
	assert.sameValue(
	Reflect.defineProperty(sample, "3", {
	  configurable: false,
	  enumerable: false,
	  writable: true,
	  value: obj
	}),
	false,
	'Reflect.defineProperty(sample, "3", {configurable: false, enumerable: false, writable: true, value: obj}) must return false'
	);
	
	assert.sameValue(
	Reflect.defineProperty(sample, "4", {
	  writable: false,
	  configurable: false,
	  enumerable: true,
	  value: obj
	}),
	false,
	'Reflect.defineProperty("new TA(42)", "4", {writable: false, configurable: false, enumerable: true, value: obj}) must return false'
	);
	
	assert.sameValue(
	Reflect.defineProperty(sample, "42", desc),
	false,
	'Reflect.defineProperty(sample, "42", {value: 0, configurable: false, enumerable: true, writable: true} ) must return false'
	);
	
	assert.sameValue(
	Reflect.defineProperty(sample, "43", desc),
	false,
	'Reflect.defineProperty(sample, "43", {value: 0, configurable: false, enumerable: true, writable: true} ) must return false'
	);
	
	assert.sameValue(
	Reflect.defineProperty(sample, "5", {
	  get: function() {}
	}),
	false,
	'Reflect.defineProperty(sample, "5", {get: function() {}}) must return false'
	);
	
	assert.sameValue(
	Reflect.defineProperty(sample, "6", {
	  configurable: false,
	  enumerable: true,
	  writable: true
	}),
	false,
	'Reflect.defineProperty(sample, "6", {configurable: false, enumerable: true, writable: true}) must return false'
	);
	`
	vm := New()
	vm.Set("$DETACHBUFFER", func(buf *ArrayBuffer) {
		buf.Detach()
	})
	vm.testScriptWithTestLib(SCRIPT, _undefined, t)
}

func TestTypedArrayDefineProperty(t *testing.T) {
	const SCRIPT = `
	var a = new Uint8Array(1);

	assert.throws(TypeError, function() {
		Object.defineProperty(a, "1", {value: 1});
	});
	assert.sameValue(Reflect.defineProperty(a, "1", {value: 1}), false, "1");

	assert.throws(TypeError, function() {
		Object.defineProperty(a, "Infinity", {value: 8});
	});
	assert.sameValue(Reflect.defineProperty(a, "Infinity", {value: 8}), false, "Infinity");

	Object.defineProperty(a, "test", {value: "passed"});
	assert.sameValue(a.test, "passed", "string property");

	assert.throws(TypeError, function() {
		Object.defineProperty(a, "0", {value: 1, writable: false});
	}, "define non-writable");

	assert.throws(TypeError, function() {
		Object.defineProperty(a, "0", {get() { return 1; }});
	}, "define accessor");

	var sample = new Uint8Array([42, 42]);

	assert.sameValue(
	Reflect.defineProperty(sample, "0", {
	  value: 8,
	  configurable: true,
	  enumerable: true,
	  writable: true
	}),
	true
	);

	assert.sameValue(sample[0], 8, "property value was set");
	let descriptor0 = Object.getOwnPropertyDescriptor(sample, "0");
	assert.sameValue(descriptor0.value, 8);
	assert.sameValue(descriptor0.configurable, true, "configurable");
	assert.sameValue(descriptor0.enumerable, true);
	assert.sameValue(descriptor0.writable, true);
	`
	testScriptWithTestLib(SCRIPT, _undefined, t)
}

func TestTypedArrayGetInvalidIndex(t *testing.T) {
	const SCRIPT = `
	var TypedArray = Object.getPrototypeOf(Int8Array);
	var proto = TypedArray.prototype;
	Object.defineProperty(proto, "1", {
		get: function() {
			throw new Error("OrdinaryGet was called!");
		}
	});
	var a = new Uint8Array(1);
	assert.sameValue(a[1], undefined);
	assert.sameValue(a["1"], undefined);
	`
	testScriptWithTestLib(SCRIPT, _undefined, t)
}

func TestExportArrayBufferToBytes(t *testing.T) {
	vm := New()
	bb := []byte("test")
	ab := vm.NewArrayBuffer(bb)
	var b []byte
	err := vm.ExportTo(vm.ToValue(ab), &b)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(b, bb) {
		t.Fatal("Not equal")
	}

	err = vm.ExportTo(vm.ToValue(123), &b)
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestTypedArrayExport(t *testing.T) {
	vm := New()

	t.Run("uint8", func(t *testing.T) {
		v, err := vm.RunString("new Uint8Array([1, 2])")
		if err != nil {
			t.Fatal(err)
		}
		if a, ok := v.Export().([]uint8); ok {
			if len(a) != 2 || a[0] != 1 || a[1] != 2 {
				t.Fatal(a)
			}
		} else {
			t.Fatal("Wrong export type")
		}
		_, err = vm.RunString(`{
		let a = new Uint8Array([1, 2]);
		if (a[0] !== 1 || a[1] !== 2) {
			throw new Error(a);
		}
		}`)
		if err != nil {
			t.Fatal(err)
		}
	})

	t.Run("uint8-slice", func(t *testing.T) {
		v, err := vm.RunString(`{
			const buf = new Uint8Array([1, 2]).buffer;
			new Uint8Array(buf, 1, 1);
		}`)
		if err != nil {
			t.Fatal(err)
		}
		if a, ok := v.Export().([]uint8); ok {
			if len(a) != 1 || a[0] != 2 {
				t.Fatal(a)
			}
		} else {
			t.Fatal("Wrong export type")
		}
		_, err = vm.RunString(`{
		let a = new Uint8Array([1, 2]);
		if (a[0] !== 1 || a[1] !== 2) {
			throw new Error(a);
		}
		}`)
		if err != nil {
			t.Fatal(err)
		}
	})

	t.Run("int8", func(t *testing.T) {
		v, err := vm.RunString("new Int8Array([1, -2])")
		if err != nil {
			t.Fatal(err)
		}
		if a, ok := v.Export().([]int8); ok {
			if len(a) != 2 || a[0] != 1 || a[1] != -2 {
				t.Fatal(a)
			}
		} else {
			t.Fatal("Wrong export type")
		}
	})

	t.Run("uint16", func(t *testing.T) {
		v, err := vm.RunString("new Uint16Array([1, 63000])")
		if err != nil {
			t.Fatal(err)
		}
		if a, ok := v.Export().([]uint16); ok {
			if len(a) != 2 || a[0] != 1 || a[1] != 63000 {
				t.Fatal(a)
			}
		} else {
			t.Fatal("Wrong export type")
		}
	})

	t.Run("int16", func(t *testing.T) {
		v, err := vm.RunString("new Int16Array([1, -31000])")
		if err != nil {
			t.Fatal(err)
		}
		if a, ok := v.Export().([]int16); ok {
			if len(a) != 2 || a[0] != 1 || a[1] != -31000 {
				t.Fatal(a)
			}
		} else {
			t.Fatal("Wrong export type")
		}
	})

	t.Run("uint32", func(t *testing.T) {
		v, err := vm.RunString("new Uint32Array([1, 123456])")
		if err != nil {
			t.Fatal(err)
		}
		if a, ok := v.Export().([]uint32); ok {
			if len(a) != 2 || a[0] != 1 || a[1] != 123456 {
				t.Fatal(a)
			}
		} else {
			t.Fatal("Wrong export type")
		}
	})

	t.Run("int32", func(t *testing.T) {
		v, err := vm.RunString("new Int32Array([1, -123456])")
		if err != nil {
			t.Fatal(err)
		}
		if a, ok := v.Export().([]int32); ok {
			if len(a) != 2 || a[0] != 1 || a[1] != -123456 {
				t.Fatal(a)
			}
		} else {
			t.Fatal("Wrong export type")
		}
	})

	t.Run("float32", func(t *testing.T) {
		v, err := vm.RunString("new Float32Array([1, -1.23456])")
		if err != nil {
			t.Fatal(err)
		}
		if a, ok := v.Export().([]float32); ok {
			if len(a) != 2 || a[0] != 1 || a[1] != -1.23456 {
				t.Fatal(a)
			}
		} else {
			t.Fatal("Wrong export type")
		}
	})

	t.Run("float64", func(t *testing.T) {
		v, err := vm.RunString("new Float64Array([1, -1.23456789])")
		if err != nil {
			t.Fatal(err)
		}
		if a, ok := v.Export().([]float64); ok {
			if len(a) != 2 || a[0] != 1 || a[1] != -1.23456789 {
				t.Fatal(a)
			}
		} else {
			t.Fatal("Wrong export type")
		}
	})

	t.Run("bigint64", func(t *testing.T) {
		v, err := vm.RunString("new BigInt64Array([18446744073709551617n, 2n])")
		if err != nil {
			t.Fatal(err)
		}
		if a, ok := v.Export().([]int64); ok {
			if len(a) != 2 || a[0] != 1 || a[1] != 2 {
				t.Fatal(a)
			}
		} else {
			t.Fatal("Wrong export type")
		}
	})

	t.Run("biguint64", func(t *testing.T) {
		v, err := vm.RunString("new BigUint64Array([18446744073709551617n, 2n])")
		if err != nil {
			t.Fatal(err)
		}
		if a, ok := v.Export().([]uint64); ok {
			if len(a) != 2 || a[0] != 1 || a[1] != 2 {
				t.Fatal(a)
			}
		} else {
			t.Fatal("Wrong export type")
		}
	})

}

func TestSharedByteStoreAccess(t *testing.T) {
	store, err := newSharedByteStore(4)
	if err != nil { t.Fatal(err) }
	if store.byteLength() != 4 {
		t.Fatalf("byteLength: %d", store.byteLength())
	}
	if !store.writeAt(1, []byte{0x12, 0x34}) {
		t.Fatal("writeAt failed")
	}
	got := make([]byte, 2)
	if !store.readAt(1, got) {
		t.Fatal("readAt failed")
	}
	if !bytes.Equal(got, []byte{0x12, 0x34}) {
		t.Fatalf("readAt: %v", got)
	}

	for _, tc := range []struct {
		offset int
		data   []byte
	}{
		{-1, []byte{1}},
		{4, []byte{1}},
		{3, []byte{1, 2}},
	} {
		if store.writeAt(tc.offset, tc.data) {
			t.Fatalf("writeAt(%d, %v) unexpectedly succeeded", tc.offset, tc.data)
		}
	}
	if store.readAt(-1, got) || store.readAt(3, got) {
		t.Fatal("out-of-bounds read unexpectedly succeeded")
	}
}

func TestSharedByteStoreConcurrentAccess(t *testing.T) {
	store, err := newSharedByteStore(8)
	if err != nil { t.Fatal(err) }
	const workers = 8
	const iterations = 500
	var wg sync.WaitGroup
	wg.Add(workers * 2)
	for i := 0; i < workers; i++ {
		go func(value byte) {
			defer wg.Done()
			src := []byte{value, value, value, value}
			for j := 0; j < iterations; j++ {
				if !store.writeAt(0, src) {
					t.Error("writeAt failed")
					return
				}
			}
		}(byte(i + 1))
		go func() {
			defer wg.Done()
			dst := make([]byte, 4)
			for j := 0; j < iterations; j++ {
				if !store.readAt(0, dst) {
					t.Error("readAt failed")
					return
				}
				for _, value := range dst {
					if value != dst[0] {
						t.Errorf("observed torn write: %v", dst)
						return
					}
				}
			}
		}()
	}
	wg.Wait()
}

func TestSharedByteStoreRejectsNegativeSize(t *testing.T) {
	if store, err := newSharedByteStore(-1); err == nil || store != nil {
		t.Fatalf("newSharedByteStore(-1) = (%v, %v), want (nil, error)", store, err)
	}
}


func TestArrayBufferBackingStoreAccess(t *testing.T) {
	t.Run("ordinary", func(t *testing.T) {
		buf := &arrayBufferObject{data: []byte{1, 2, 3, 4}}
		got := make([]byte, 2)
		if buf.byteLength() != 4 || !buf.readBytes(1, got) || !bytes.Equal(got, []byte{2, 3}) {
			t.Fatalf("ordinary read: length=%d bytes=%v", buf.byteLength(), got)
		}
		if !buf.writeBytes(2, []byte{8, 9}) || !bytes.Equal(buf.data, []byte{1, 2, 8, 9}) {
			t.Fatalf("ordinary write: %v", buf.data)
		}
	})

	t.Run("shared", func(t *testing.T) {
		store, err := newSharedByteStore(4)
		if err != nil {
			t.Fatal(err)
		}
		buf := &arrayBufferObject{sharedData: store}
		got := make([]byte, 2)
		if buf.byteLength() != 4 || !buf.writeBytes(1, []byte{7, 8}) || !buf.readBytes(1, got) || !bytes.Equal(got, []byte{7, 8}) {
			t.Fatalf("shared access: length=%d bytes=%v", buf.byteLength(), got)
		}
	})

	for _, tc := range []struct {
		name   string
		offset int
		size   int
	}{
		{name: "negative offset", offset: -1, size: 1},
		{name: "offset past end", offset: 5, size: 0},
		{name: "range past end", offset: 3, size: 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			buf := &arrayBufferObject{data: make([]byte, 4)}
			if buf.readBytes(tc.offset, make([]byte, tc.size)) {
				t.Fatal("out-of-bounds read unexpectedly succeeded")
			}
			if buf.writeBytes(tc.offset, make([]byte, tc.size)) {
				t.Fatal("out-of-bounds write unexpectedly succeeded")
			}
		})
	}
}


func TestArrayBufferNumericAccessUsesBackingStore(t *testing.T) {
	store, err := newSharedByteStore(16)
	if err != nil {
		t.Fatal(err)
	}
	buf := &arrayBufferObject{sharedData: store}

	buf.setUint16(0, 0x1234, bigEndian)
	if got := buf.getUint16(0, bigEndian); got != 0x1234 {
		t.Fatalf("big-endian uint16 = %#x", got)
	}
	buf.setUint32(2, 0x12345678, littleEndian)
	if got := buf.getUint32(2, littleEndian); got != 0x12345678 {
		t.Fatalf("little-endian uint32 = %#x", got)
	}
	buf.setUint64(6, 0x0123456789abcdef, bigEndian)
	if got := buf.getUint64(6, bigEndian); got != 0x0123456789abcdef {
		t.Fatalf("big-endian uint64 = %#x", got)
	}
	buf.setUint8(14, 0xFE)
	if got := buf.getUint8(14); got != 0xFE {
		t.Fatalf("uint8 = %#x", got)
	}
	buf.setInt8(15, -2)
	if got := buf.getInt8(15); got != -2 {
		t.Fatalf("int8 = %d", got)
	}
}


func TestSharedTypedArrayIndexedAccess(t *testing.T) {
	store, err := newSharedByteStore(24)
	if err != nil {
		t.Fatal(err)
	}
	buf := &arrayBufferObject{sharedData: store}
	cases := []struct {
		name string
		array typedArray
		size int
		value Value
		want Value
	}{
		{"uint8", (*uint8Array)(nil), 1, intToValue(255), intToValue(255)},
		{"int16", (*int16Array)(nil), 2, intToValue(-1234), intToValue(-1234)},
		{"uint32", (*uint32Array)(nil), 4, intToValue(123456), intToValue(123456)},
		{"float32", (*float32Array)(nil), 4, floatToValue(1.25), floatToValue(1.25)},
		{"float64", (*float64Array)(nil), 8, floatToValue(-2.5), floatToValue(-2.5)},
	}
	offset := 0
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ta := &typedArrayObject{
				viewedArrayBuf: buf,
				length: 1,
				offset: offset / tc.size,
				elemSize: tc.size,
				typedArray: tc.array,
			}
			ta._putIdx(0, tc.value)
			got := ta._getIdx(0)
			if got == nil || got.String() != tc.want.String() {
				t.Fatalf("round trip = %v, want %v", got, tc.want)
			}
		})
		offset += tc.size
	}
}


func TestSharedTypedArraySwapElements(t *testing.T) {
	store, err := newSharedByteStore(8)
	if err != nil {
		t.Fatal(err)
	}
	buf := &arrayBufferObject{sharedData: store}
	if !buf.writeBytes(0, []byte{1, 2, 3, 4, 5, 6, 7, 8}) {
		t.Fatal("initial write failed")
	}
	ta := &typedArrayObject{viewedArrayBuf: buf, offset: 1, elemSize: 2}
	ta.swapSharedElements(0, 2)
	got := make([]byte, 8)
	if !buf.readBytes(0, got) {
		t.Fatal("read failed")
	}
	want := []byte{1, 2, 7, 8, 5, 6, 3, 4}
	if !bytes.Equal(got, want) {
		t.Fatalf("swapped bytes = %v, want %v", got, want)
	}
}


func TestSharedTypedArrayLessElements(t *testing.T) {
	for _, tc := range []struct {
		name string
		kind typedArray
		values []Value
		want bool
	}{
		{"uint8", (*uint8Array)(nil), []Value{intToValue(2), intToValue(9)}, true},
		{"float64", (*float64Array)(nil), []Value{floatToValue(1.5), floatToValue(2.5)}, true},
		{"bigint64", (*bigInt64Array)(nil), []Value{(*valueBigInt)(big.NewInt(-5)), (*valueBigInt)(big.NewInt(7))}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			store, err := newSharedByteStore(16)
			if err != nil { t.Fatal(err) }
			buf := &arrayBufferObject{sharedData: store}
			ta := &typedArrayObject{viewedArrayBuf: buf, length: 2, elemSize: 1, typedArray: tc.kind}
			switch tc.kind.(type) {
			case *float64Array, *bigInt64Array:
				ta.elemSize = 8
			}
			ta._putIdx(0, tc.values[0])
			ta._putIdx(1, tc.values[1])
			if got := ta.lessSharedElements(0, 1); got != tc.want {
				t.Fatalf("lessSharedElements = %v, want %v", got, tc.want)
			}
		})
	}
}


func TestSharedBackingStoreExportsAreSnapshots(t *testing.T) {
	store, err := newSharedByteStore(4)
	if err != nil {
		t.Fatal(err)
	}
	buf := &arrayBufferObject{sharedData: store}
	if !buf.writeBytes(0, []byte{1, 2, 3, 4}) {
		t.Fatal("initial shared write failed")
	}

	arrayBufferBytes := (ArrayBuffer{buf: buf}).Bytes()
	if !bytes.Equal(arrayBufferBytes, []byte{1, 2, 3, 4}) {
		t.Fatalf("ArrayBuffer.Bytes() = %v", arrayBufferBytes)
	}
	if !buf.writeBytes(0, []byte{5}) {
		t.Fatal("shared update failed")
	}
	if !bytes.Equal(arrayBufferBytes, []byte{1, 2, 3, 4}) {
		t.Fatalf("ArrayBuffer.Bytes() exposed shared storage: %v", arrayBufferBytes)
	}
	var exportedArrayBufferBytes []byte
	if err := buf.exportToArrayOrSlice(reflect.ValueOf(&exportedArrayBufferBytes).Elem(), typeBytes, nil); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(exportedArrayBufferBytes, []byte{5, 2, 3, 4}) {
		t.Fatalf("ArrayBuffer export = %v", exportedArrayBufferBytes)
	}
	if !buf.writeBytes(0, []byte{6}) {
		t.Fatal("third shared update failed")
	}
	if !bytes.Equal(exportedArrayBufferBytes, []byte{5, 2, 3, 4}) {
		t.Fatalf("ArrayBuffer export exposed shared storage: %v", exportedArrayBufferBytes)
	}
	if (ArrayBuffer{buf: buf}).Detach() {
		t.Fatal("shared backing store must not be detached")
	}
	if buf.detached {
		t.Fatal("shared backing store unexpectedly detached")
	}

	vm := New()
	ta := &typedArrayObject{
		viewedArrayBuf: buf,
		length:         2,
		elemSize:       1,
		typedArray:     (*uint8Array)(nil),
	}
	exported := ta.export(nil).([]uint8)
	if !bytes.Equal(exported, []byte{6, 2}) {
		t.Fatalf("TypedArray export = %v", exported)
	}
	if !buf.writeBytes(0, []byte{9}) {
		t.Fatal("second shared update failed")
	}
	if !bytes.Equal(exported, []byte{6, 2}) {
		t.Fatalf("TypedArray export exposed shared storage: %v", exported)
	}

	dv := &dataViewObject{viewedArrayBuf: buf}
	var dataViewBytes []byte
	if err := dv.exportToArrayOrSlice(reflect.ValueOf(&dataViewBytes).Elem(), typeBytes, nil); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(dataViewBytes, []byte{9, 2, 3, 4}) {
		t.Fatalf("DataView byte export = %v", dataViewBytes)
	}
	if !buf.writeBytes(1, []byte{8}) {
		t.Fatal("third shared update failed")
	}
	if !bytes.Equal(dataViewBytes, []byte{9, 2, 3, 4}) {
		t.Fatalf("DataView export exposed shared storage: %v", dataViewBytes)
	}
	_ = vm
}


func TestSharedTypedArrayBulkOperations(t *testing.T) {
	vm := New()
	if _, err := vm.RunString(`
		var target = new Uint8Array([1, 2, 3, 4]);
		var source = new Uint8Array([8, 9]);
		var fillTarget = new Uint8Array(1);
	`); err != nil {
		t.Fatal(err)
	}
	makeShared := func(name string) *typedArrayObject {
		obj := vm.Get(name).(*Object).self.(*typedArrayObject)
		buf := obj.viewedArrayBuf
		store, err := newSharedByteStore(len(buf.data))
		if err != nil {
			t.Fatal(err)
		}
		if !store.writeAt(0, buf.data) {
			t.Fatal("initial shared-store copy failed")
		}
		buf.sharedData = store
		if err := buf.val.SetPrototype(vm.getSharedArrayBufferPrototype()); err != nil { t.Fatal(err) }
		buf.data = nil
		return obj
	}
	target := makeShared("target")
	makeShared("source")
	makeShared("fillTarget")

	if _, err := vm.RunString(`
		target.copyWithin(1, 0, 3);
		if (target.join(",") !== "1,1,2,3") throw new Error("copyWithin: " + target);
		target.fill(7, 1, 3);
		if (target.join(",") !== "1,7,7,3") throw new Error("fill: " + target);
		target.set(source, 2);
		if (target.join(",") !== "1,7,8,9") throw new Error("set: " + target);
		var sliced = target.slice(1, 3);
		if (sliced.join(",") !== "7,8") throw new Error("slice: " + sliced);
		var sorted = target.toSorted((a, b) => b - a);
		if (sorted.join(",") !== "9,8,7,1") throw new Error("toSorted: " + sorted);
		var copiedSource = new Uint8Array(source);
		if (copiedSource.join(",") !== "8,9") throw new Error("same-type shared copy constructor");
		var convertedSource = new Uint16Array(source);
		if (convertedSource.join(",") !== "8,9") throw new Error("converted shared copy constructor");
		var sharedBuffer = target.buffer;
		if (sharedBuffer.byteLength !== 4) throw new Error("shared ArrayBuffer byteLength");
		var slicedBuffer = sharedBuffer.slice(1, 3);
		if (new Uint8Array(slicedBuffer).join(",") !== "7,8") throw new Error("ArrayBuffer slice");
		if (new Uint8Array(sharedBuffer, 1, 2).join(",") !== "7,8") throw new Error("TypedArray from shared buffer");
		var dataView = new DataView(sharedBuffer);
		if (dataView.getUint8(2) !== 8) throw new Error("DataView from shared buffer");
		dataView.setUint32(0, 0x12345678, true);
		if (dataView.getUint32(0, true) !== 0x12345678) throw new Error("DataView shared uint32 roundtrip");
		if (dataView.getUint16(0, true) !== 0x5678) throw new Error("DataView shared uint16 read");
		dataView.setInt8(0, -1);
		if (dataView.getInt8(0) !== -1) throw new Error("DataView shared int8 roundtrip");
		var dataViewBoundsError = false;
		try { dataView.getUint32(Number.MAX_SAFE_INTEGER); } catch (e) { dataViewBoundsError = e instanceof RangeError; }
		if (!dataViewBoundsError) throw new Error("DataView huge index must throw RangeError");
		dataViewBoundsError = false;
		try { dataView.setFloat64(0, 1); } catch (e) { dataViewBoundsError = e instanceof RangeError; }
		if (!dataViewBoundsError) throw new Error("DataView width bounds must throw RangeError");
		// DataView writes above intentionally mutate the same shared backing store.
		// Restore the TypedArray fixture before checking the bulk algorithms below.
		target.set([1, 7, 8, 9]);
		if (!target.every((v) => v > 0)) throw new Error("every failed");
		if (target.at(-1) !== 9) throw new Error("at failed");
		if (target.map((v) => v + 1).join(",") !== "2,8,9,10") throw new Error("map failed");
		if (target.filter((v) => v > 7).join(",") !== "8,9") throw new Error("filter failed");
		if (target.toReversed().join(",") !== "9,8,7,1") throw new Error("toReversed failed");
		if (target.with(0, 6).join(",") !== "6,7,8,9") throw new Error("with failed");
		if (target.reduce((sum, v) => sum + v, 0) !== 25) throw new Error("reduce failed");
		var overlapping = new Uint8Array(sharedBuffer);
		overlapping.set(overlapping.subarray(0, 3), 1);
		if (overlapping.join(",") !== "1,1,7,8") throw new Error("overlapping shared set: " + overlapping);
		target.set([1, 7, 8, 9]);
		var conversions = 0;
		fillTarget.fill({ valueOf() { conversions++; return 6; } });
		if (conversions !== 1 || fillTarget[0] !== 6) throw new Error("fill conversion count: " + conversions);
	`); err != nil {
		t.Fatal(err)
	}

	got := make([]byte, target.length)
	if !target.viewedArrayBuf.readBytes(0, got) {
		t.Fatal("failed to read shared target")
	}
	if !bytes.Equal(got, []byte{1, 7, 8, 9}) {
		t.Fatalf("shared target bytes = %v", got)
	}
}


func TestDataViewConstructorBoundsAvoidIntegerOverflow(t *testing.T) {
	vm := New()
	_, err := vm.RunString(`
		var buffer = new ArrayBuffer(4);
		var threw = false;
		try {
			new DataView(buffer, 1, Number.MAX_SAFE_INTEGER);
		} catch (e) {
			threw = e instanceof RangeError;
		}
		if (!threw) throw new Error("oversized DataView length must throw RangeError");

		threw = false;
		try {
			new DataView(buffer, Number.MAX_SAFE_INTEGER, 1);
		} catch (e) {
			threw = e instanceof RangeError;
		}
		if (!threw) throw new Error("oversized DataView offset must throw RangeError");

		threw = false;
		try {
			new Uint32Array(buffer, 0, Number.MAX_SAFE_INTEGER);
		} catch (e) {
			threw = e instanceof RangeError;
		}
		if (!threw) throw new Error("oversized TypedArray length must throw RangeError");

		threw = false;
		try {
			new Uint32Array(buffer, Number.MAX_SAFE_INTEGER);
		} catch (e) {
			threw = e instanceof RangeError;
		}
		if (!threw) throw new Error("oversized TypedArray offset must throw RangeError");

		var exact = new DataView(buffer, 4, 0);
		if (exact.byteLength !== 0 || exact.byteOffset !== 4) {
			throw new Error("zero-length DataView at end of buffer was rejected");
		}
	`)
	if err != nil {
		t.Fatal(err)
	}
}

func TestArrayBufferDetachViewLifecycle(t *testing.T) {
	const SCRIPT = `
		var buffer = new ArrayBuffer(8);
		var typed = new Uint16Array(buffer, 2, 2);
		var view = new DataView(buffer, 2, 4);

		assert.sameValue(typed.length, 2);
		assert.sameValue(typed.byteLength, 4);
		assert.sameValue(typed.byteOffset, 2);
		assert.sameValue(view.byteLength, 4);
		assert.sameValue(view.byteOffset, 2);

		$DETACHBUFFER(buffer);
		assert.sameValue(buffer.byteLength, 0);
		assert.sameValue(typed.buffer, buffer);
		assert.sameValue(typed.length, 0);
		assert.sameValue(typed.byteLength, 0);
		assert.sameValue(typed.byteOffset, 0);
		assert.sameValue(typed[0], undefined);

		assert.sameValue(view.buffer, buffer);
		var threw = false;
		try {
			view.byteLength;
		} catch (e) {
			threw = e instanceof TypeError;
		}
		if (!threw) throw new Error("detached DataView byteLength must throw TypeError");

		threw = false;
		try {
			view.byteOffset;
		} catch (e) {
			threw = e instanceof TypeError;
		}
		if (!threw) throw new Error("detached DataView byteOffset must throw TypeError");

		threw = false;
		try {
			view.getUint8(0);
		} catch (e) {
			threw = e instanceof TypeError;
		}
		if (!threw) throw new Error("detached DataView access must throw TypeError");
	`
	vm := New()
	vm.Set("$DETACHBUFFER", func(buf *ArrayBuffer) {
		if !buf.Detach() {
			t.Fatal("expected attached ArrayBuffer to detach")
		}
	})
	vm.testScriptWithTestLib(SCRIPT, _undefined, t)
}

func TestDetachedTypedArrayExportDoesNotExposeBackingBytes(t *testing.T) {
	vm := New()
	value, err := vm.RunString("new Uint8Array(new Uint8Array([1, 2, 3, 4]).buffer, 2, 2)")
	if err != nil {
		t.Fatal(err)
	}
	ta := value.(*Object).self.(*typedArrayObject)
	ta.viewedArrayBuf.detach()

	exported, ok := value.Export().([]uint8)
	if !ok {
		t.Fatalf("unexpected export type: %T", value.Export())
	}
	if len(exported) != 0 {
		t.Fatalf("detached TypedArray exported stale backing bytes: %v", exported)
	}
}

func TestDetachedViewExportToBytesDoesNotExposeBackingBytes(t *testing.T) {
	vm := New()
	for _, tc := range []struct {
		name   string
		source string
	}{
		{
			name:   "TypedArray",
			source: "new Uint8Array(new Uint8Array([1, 2, 3, 4]).buffer, 2, 2)",
		},
		{
			name:   "DataView",
			source: "new DataView(new Uint8Array([1, 2, 3, 4]).buffer, 2, 2)",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			value, err := vm.RunString(tc.source)
			if err != nil {
				t.Fatal(err)
			}
			switch view := value.(*Object).self.(type) {
			case *typedArrayObject:
				view.viewedArrayBuf.detach()
			case *dataViewObject:
				view.viewedArrayBuf.detach()
			default:
				t.Fatalf("unexpected view type: %T", value.(*Object).self)
			}

			var exported []byte
			if err := vm.ExportTo(value, &exported); err != nil {
				t.Fatal(err)
			}
			if len(exported) != 0 {
				t.Fatalf("detached view exported stale backing bytes: %v", exported)
			}
		})
	}
}

func TestTypedArrayMethodsRecheckDetachedBufferAfterArgumentCoercion(t *testing.T) {
	for _, method := range []string{"copyWithin", "set"} {
		t.Run(method, func(t *testing.T) {
			vm := New()
			value, err := vm.RunString("new Uint8Array([1, 2, 3])")
			if err != nil {
				t.Fatal(err)
			}
			ta := value.(*Object).self.(*typedArrayObject)
			vm.Set("ta", value)
			vm.Set("$DETACHBUFFER", func() {
				ta.viewedArrayBuf.detach()
			})

			script := ""
			switch method {
			case "copyWithin":
				script = "ta.copyWithin({valueOf: function() { $DETACHBUFFER(); return 0; }}, 1)"
			case "set":
				script = "ta.set([], {valueOf: function() { $DETACHBUFFER(); return 0; }})"
			}
			if _, err := vm.RunString(script); err == nil {
				t.Fatal("expected detached ArrayBuffer access to throw")
			}
		})
	}
}



func TestDataViewSettersCheckDetachedBufferAfterValueCoercion(t *testing.T) {
	methods := []struct {
		name      string
		valueExpr string
	}{
		{"setFloat32", "1"},
		{"setFloat64", "1"},
		{"setInt8", "1"},
		{"setInt16", "1"},
		{"setInt32", "1"},
		{"setUint8", "1"},
		{"setUint16", "1"},
		{"setUint32", "1"},
		{"setBigInt64", "1n"},
		{"setBigUint64", "1n"},
	}
	for _, method := range methods {
		t.Run(method.name, func(t *testing.T) {
			vm := New()
			value, err := vm.RunString("new DataView(new ArrayBuffer(8))")
			if err != nil {
				t.Fatal(err)
			}
			if err := vm.Set("view", value); err != nil {
				t.Fatal(err)
			}
			view := value.(*Object).self.(*dataViewObject)
			if err := vm.Set("$DETACHBUFFER", func() {
				view.viewedArrayBuf.detach()
			}); err != nil {
				t.Fatal(err)
			}
			script := `(() => {
				let converted = false;
				try {
					view.` + method.name + `(0, {
						valueOf() {
							$DETACHBUFFER();
							converted = true;
							return ` + method.valueExpr + `;
						}
					});
				} catch (error) {
					if (!(error instanceof TypeError)) throw error;
				}
				return converted;
			})()`
			result, err := vm.RunString(script)
			if err != nil {
				t.Fatal(err)
			}
			if !result.ToBoolean() {
				t.Fatal("value argument was not coerced before detached-buffer check")
			}
		})
	}
}


func TestTypedArraySortUsesSnapshotWhenComparatorDetachesBuffer(t *testing.T) {
	for _, test := range []struct {
		name string
		compare string
	}{
		{
			name: "comparator",
			compare: `(a, b) => {
				calls++;
				$DETACHBUFFER();
				return a - b;
			}`,
		},
		{
			name: "comparison-result-conversion",
			compare: `(a, b) => ({
				valueOf() {
					calls++;
					$DETACHBUFFER();
					return a - b;
				}
			})`,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			vm := New()
			value, err := vm.RunString("new Uint8Array([3, 1, 2])")
			if err != nil {
				t.Fatal(err)
			}
			ta := value.(*Object).self.(*typedArrayObject)
			if err := vm.Set("values", value); err != nil {
				t.Fatal(err)
			}
			if err := vm.Set("$DETACHBUFFER", func() {
				ta.viewedArrayBuf.detach()
			}); err != nil {
				t.Fatal(err)
			}
			result, err := vm.RunString("(function() { let calls = 0; try { values.sort(" + test.compare + "); } catch (error) { return false; } return calls > 1; })()")
			if err != nil {
				t.Fatal(err)
			}
			if !result.ToBoolean() {
				t.Fatal("sort must finish comparisons from its snapshot after the source buffer is detached")
			}
		})
	}
}


func TestTypedArrayCallbacksObserveUndefinedAfterBufferDetachment(t *testing.T) {
	for _, method := range []string{"map", "forEach"} {
		t.Run(method, func(t *testing.T) {
			vm := New()
			value, err := vm.RunString("new Uint8Array([7, 8, 9])")
			if err != nil {
				t.Fatal(err)
			}
			ta := value.(*Object).self.(*typedArrayObject)
			if err := vm.Set("values", value); err != nil {
				t.Fatal(err)
			}
			if err := vm.Set("$DETACHBUFFER", func() {
				ta.viewedArrayBuf.detach()
			}); err != nil {
				t.Fatal(err)
			}
			script := "(function() { const seen = []; "
			if method == "map" {
				script += "const mapped = values.map((value, index) => { seen.push(value); if (index === 0) $DETACHBUFFER(); return index + 1; }); return seen.length === 3 && seen[0] === 7 && seen[1] === undefined && seen[2] === undefined && mapped[0] === 1 && mapped[1] === 2 && mapped[2] === 3; "
			} else {
				script += "values.forEach((value, index) => { seen.push(value); if (index === 0) $DETACHBUFFER(); }); return seen.length === 3 && seen[0] === 7 && seen[1] === undefined && seen[2] === undefined; "
			}
			script += "})()"
			result, err := vm.RunString(script)
			if err != nil {
				t.Fatal(err)
			}
			if !result.ToBoolean() {
				t.Fatal("callbacks must continue with undefined values for detached integer-indexed properties")
			}
		})
	}
}


func TestTypedArrayToSortedCopiesOffsetViewRange(t *testing.T) {
	vm := New()
	result, err := vm.RunString(`(() => {
		const source = new Uint8Array([99, 3, 1, 2, 88]);
		const view = source.subarray(1, 4);
		const sorted = view.toSorted((a, b) => a - b);
		return sorted.join(",") === "1,2,3" &&
			view.join(",") === "3,1,2" &&
			source.join(",") === "99,3,1,2,88";
	})()`)
	if err != nil {
		t.Fatal(err)
	}
	if !result.ToBoolean() {
		t.Fatal("toSorted must copy and sort only the elements in the offset view")
	}
}


func TestTypedArraySetSnapshotsOverlappingDifferentElementSizes(t *testing.T) {
	vm := New()
	result, err := vm.RunString(`(() => {
		const firstBuffer = new ArrayBuffer(16);
		const wideSource = new Uint16Array(firstBuffer, 0, 4);
		wideSource.set([0x1122, 0x3344, 0x5566, 0x7788]);
		const expectedNarrow = Array.from(wideSource, value => value & 0xff);
		const narrowTarget = new Uint8Array(firstBuffer, 1, 10);
		narrowTarget.set(wideSource);
		for (let i = 0; i < expectedNarrow.length; i++) {
			if (narrowTarget[i] !== expectedNarrow[i]) return false;
		}

		const secondBuffer = new ArrayBuffer(16);
		const narrowSource = new Uint8Array(secondBuffer, 2, 4);
		narrowSource.set([11, 22, 33, 44]);
		const expectedWide = Array.from(narrowSource);
		const wideTarget = new Uint16Array(secondBuffer, 0, 6);
		wideTarget.set(narrowSource, 1);
		for (let i = 0; i < expectedWide.length; i++) {
			if (wideTarget[i + 1] !== expectedWide[i]) return false;
		}
		return true;
	})()`)
	if err != nil {
		t.Fatal(err)
	}
	if !result.ToBoolean() {
		t.Fatal("TypedArray.set must read all source values before overlapping cross-type writes")
	}
}


func TestTypedArraySubarrayValidatesDetachedBufferBeforeIndexCoercion(t *testing.T) {
	vm := New()
	value, err := vm.RunString("new Uint8Array([1, 2, 3])")
	if err != nil {
		t.Fatal(err)
	}
	ta := value.(*Object).self.(*typedArrayObject)
	if err := vm.Set("values", value); err != nil {
		t.Fatal(err)
	}
	if err := vm.Set("$DETACHBUFFER", func() {
		ta.viewedArrayBuf.detach()
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := vm.RunString("$DETACHBUFFER()"); err != nil {
		t.Fatal(err)
	}
	result, err := vm.RunString(`(() => {
		let coerced = false;
		try {
			values.subarray({ valueOf() { coerced = true; return 0; } });
		} catch (error) {}
		return !coerced;
	})()`)
	if err != nil {
		t.Fatal(err)
	}
	if !result.ToBoolean() {
		t.Fatal("subarray must validate its TypedArray before coercing begin/end indices")
	}
}


func TestTypedArrayToReversedCopiesOffsetView(t *testing.T) {
	vm := New()
	result, err := vm.RunString(`(() => {
		const source = new Uint16Array([99, 3, 1, 2, 88]);
		const view = source.subarray(1, 4);
		const reversed = view.toReversed();
		return reversed.join(",") === "2,1,3" &&
			view.join(",") === "3,1,2" &&
			source.join(",") === "99,3,1,2,88";
	})()`)
	if err != nil {
		t.Fatal(err)
	}
	if !result.ToBoolean() {
		t.Fatal("toReversed must write each reversed element at the result-relative index")
	}
}


func TestTypedArrayWithChecksIndexAfterValueCoercion(t *testing.T) {
	vm := New()
	value, err := vm.RunString("new Uint8Array([1, 2, 3])")
	if err != nil {
		t.Fatal(err)
	}
	ta := value.(*Object).self.(*typedArrayObject)
	if err := vm.Set("values", value); err != nil {
		t.Fatal(err)
	}
	if err := vm.Set("$DETACHBUFFER", func() {
		ta.viewedArrayBuf.detach()
	}); err != nil {
		t.Fatal(err)
	}
	result, err := vm.RunString(`(() => {
		let coerced = false;
		try {
			values.with(1, {
				valueOf() {
					coerced = true;
					$DETACHBUFFER();
					return 42;
				}
			});
		} catch (error) {
			return coerced && error instanceof RangeError;
		}
		return false;
	})()`)
	if err != nil {
		t.Fatal(err)
	}
	if !result.ToBoolean() {
		t.Fatal("with must coerce value before checking whether the index remains valid")
	}
}


func TestTypedArrayCopyWithinDoesNotWritePastViewBounds(t *testing.T) {
	vm := New()
	result, err := vm.RunString(`(() => {
		for (const BufferCtor of [ArrayBuffer, SharedArrayBuffer]) {
			const buffer = new BufferCtor(10);
			const all = new Uint8Array(buffer);
			all.set([90, 91, 1, 2, 3, 4, 5, 6, 7, 8]);
			const view = new Uint8Array(buffer, 2, 4);
			const suffix = new Uint8Array(buffer, 6, 4);
			view.copyWithin(3, 0, 4);
			if (all.join(",") !== "90,91,1,2,3,1,5,6,7,8" ||
				suffix.join(",") !== "5,6,7,8") {
				return false;
			}
		}
		return true;
	})()`)
	if err != nil {
		t.Fatal(err)
	}
	if !result.ToBoolean() {
		t.Fatal("copyWithin must clamp the copy count to the remaining elements in the target view")
	}
}

func TestTypedArrayCopyWithinOverlappingOffsetViews(t *testing.T) {
	vm := New()
	result, err := vm.RunString(`(() => {
		for (const BufferCtor of [ArrayBuffer, SharedArrayBuffer]) {
			const buffer = new BufferCtor(16);
			const all = new Uint16Array(buffer);
			const view = new Uint16Array(buffer, 4, 4);

			all.set([0xaaaa, 0xbbbb, 1, 2, 3, 4, 0xcccc, 0xdddd]);
			view.copyWithin(1, 0, 3);
			if (view.join(",") !== "1,1,2,3" ||
				all.join(",") !== "43690,48059,1,1,2,3,52428,56797") {
				return false;
			}

			all.set([0xaaaa, 0xbbbb, 1, 2, 3, 4, 0xcccc, 0xdddd]);
			view.copyWithin(0, 1, 4);
			if (view.join(",") !== "2,3,4,4" ||
				all.join(",") !== "43690,48059,2,3,4,4,52428,56797") {
				return false;
			}
		}
		return true;
	})()`);
	if err != nil {
		t.Fatal(err)
	}
	if !result.ToBoolean() {
		t.Fatal("copyWithin must preserve overlapping source values and stay within an offset view for ordinary and shared buffers")
	}
}


func TestSharedTypedArrayToSortedCopiesOffsetViewRange(t *testing.T) {
	vm := New()
	value, err := vm.RunString("new Uint8Array([99, 3, 1, 2, 88]).subarray(1, 4)")
	if err != nil {
		t.Fatal(err)
	}
	view := value.(*Object).self.(*typedArrayObject)
	store, err := newSharedByteStore(len(view.viewedArrayBuf.data))
	if err != nil {
		t.Fatal(err)
	}
	if !store.writeAt(0, view.viewedArrayBuf.data) {
		t.Fatal("initial shared-store copy failed")
	}
	view.viewedArrayBuf.sharedData = store
	view.viewedArrayBuf.data = nil
	if err := vm.Set("sharedView", value); err != nil {
		t.Fatal(err)
	}
	result, err := vm.RunString(`(() => {
		const sorted = sharedView.toSorted((a, b) => a - b);
		return sorted.join(",") === "1,2,3" &&
			sharedView.join(",") === "3,1,2";
	})()`)
	if err != nil {
		t.Fatal(err)
	}
	if !result.ToBoolean() {
		t.Fatal("shared toSorted must snapshot exactly the elements in an offset view")
	}
}


func TestSharedByteStoreConcurrentReadsObserveWholeWrites(t *testing.T) {
	store, err := newSharedByteStore(64)
	if err != nil {
		t.Fatal(err)
	}
	first := bytes.Repeat([]byte{0x55}, 64)
	second := bytes.Repeat([]byte{0xaa}, 64)
	if !store.writeAt(0, first) {
		t.Fatal("initial shared-store write failed")
	}
	start := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		<-start
		for i := 0; i < 10000; i++ {
			value := first
			if i%2 != 0 {
				value = second
			}
			if !store.writeAt(0, value) {
				t.Errorf("write %d failed", i)
				return
			}
		}
	}()
	go func() {
		defer wg.Done()
		<-start
		got := make([]byte, 64)
		for i := 0; i < 10000; i++ {
			if !store.readAt(0, got) {
				t.Errorf("read %d failed", i)
				return
			}
			if !bytes.Equal(got, first) && !bytes.Equal(got, second) {
				t.Errorf("read %d observed a torn write: %x", i, got)
				return
			}
		}
	}()
	close(start)
	wg.Wait()
}


func TestSharedByteStoreZeroLengthAndOverflowBounds(t *testing.T) {
	store, err := newSharedByteStore(4)
	if err != nil {
		t.Fatal(err)
	}
	if !store.readAt(4, nil) || !store.writeAt(4, nil) {
		t.Fatal("zero-length access at the end of the store must succeed")
	}
	maxInt := int(^uint(0) >> 1)
	for _, offset := range []int{-1, 5, maxInt} {
		if store.readAt(offset, nil) {
			t.Errorf("readAt(%d, empty) unexpectedly succeeded", offset)
		}
		if store.writeAt(offset, nil) {
			t.Errorf("writeAt(%d, empty) unexpectedly succeeded", offset)
		}
	}
}


func TestSharedTypedArrayCallbacksReadLiveValues(t *testing.T) {
	for _, tc := range []struct {
		name   string
		script string
	}{
		{
			name: "forEach",
			script: `(() => {
				const values = new Int32Array(sharedCallbackBacking);
				values.set([1, 2, 3]);
				const seen = [];
				values.forEach((value, index) => {
					seen.push(value);
					if (index === 0) values[1] = 20;
				});
				return seen.join(",") === "1,20,3";
			})()`,
		},
		{
			name: "map",
			script: `(() => {
				const values = new Int32Array(sharedCallbackBacking);
				values.set([1, 2, 3]);
				const mapped = values.map((value, index) => {
					if (index === 0) values[1] = 20;
					return value;
				});
				return mapped.join(",") === "1,20,3";
			})()`,
		},
		{
			name: "reduce",
			script: `(() => {
				const values = new Int32Array(sharedCallbackBacking);
				values.set([1, 2, 3]);
				const seen = [];
				const sum = values.reduce((total, value, index) => {
					seen.push(value);
					if (index === 0) values[1] = 20;
					return total + value;
				}, 0);
				return seen.join(",") === "1,20,3" && sum === 24;
			})()`,
		},
		{
			name: "reduceRight",
			script: `(() => {
				const values = new Int32Array(sharedCallbackBacking);
				values.set([1, 2, 3]);
				const seen = [];
				const sum = values.reduceRight((total, value, index) => {
					seen.push(value);
					if (index === 2) values[1] = 50;
					return total + value;
				}, 0);
				return seen.join(",") === "3,50,1" && sum === 54;
			})()`,
		},
		{
			name: "some",
			script: `(() => {
				const values = new Int32Array(sharedCallbackBacking);
				values.set([1, 2, 3]);
				return values.some((value, index) => {
					if (index === 0) values[1] = 20;
					return index === 1 && value === 20;
				});
			})()`,
		},
		{
			name: "every",
			script: `(() => {
				const values = new Int32Array(sharedCallbackBacking);
				values.set([1, 2, 3]);
				const seen = [];
				const result = values.every((value, index) => {
					seen.push(value);
					if (index === 0) values[1] = 20;
					return true;
				});
				return result && seen.join(",") === "1,20,3";
			})()`,
		},
		{
			name: "find",
			script: `(() => {
				const values = new Int32Array(sharedCallbackBacking);
				values.set([1, 2, 3]);
				return values.find((value, index) => {
					if (index === 0) values[1] = 20;
					return index === 1 && value === 20;
				}) === 20;
			})()`,
		},
		{
			name: "findLast",
			script: `(() => {
				const values = new Int32Array(sharedCallbackBacking);
				values.set([1, 2, 3]);
				return values.findLast((value, index) => {
					if (index === 2) values[1] = 50;
					return index === 1 && value === 50;
				}) === 50;
			})()`,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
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
			result, err := vm.RunString(tc.script)
			if err != nil {
				t.Fatal(err)
			}
			if !result.ToBoolean() {
				t.Fatal("callback must read the current shared element value when its index is visited")
			}
		})
	}
}


func TestSharedByteStoreBoundsAndSnapshots(t *testing.T) {
	store, err := newSharedByteStore(4)
	if err != nil {
		t.Fatal(err)
	}
	if store.byteLength() != 4 {
		t.Fatalf("byteLength = %d, want 4", store.byteLength())
	}
	if !store.writeAt(1, []byte{2, 3}) {
		t.Fatal("valid writeAt rejected")
	}
	got := make([]byte, 4)
	if !store.readAt(0, got) || !bytes.Equal(got, []byte{0, 2, 3, 0}) {
		t.Fatalf("readAt snapshot = %v", got)
	}
	for _, offset := range []int{-1, 5, int(^uint(0) >> 1)} {
		if store.readAt(offset, make([]byte, 1)) {
			t.Errorf("readAt unexpectedly accepted offset %d", offset)
		}
		if store.writeAt(offset, []byte{1}) {
			t.Errorf("writeAt unexpectedly accepted offset %d", offset)
		}
	}
	if store.readAt(4, nil) != true || store.writeAt(4, nil) != true {
		t.Fatal("zero-length access at end must be valid")
	}
}

func TestSharedByteStoreConcurrentSnapshotsAreConsistent(t *testing.T) {
	const size = 128
	store, err := newSharedByteStore(size)
	if err != nil {
		t.Fatal(err)
	}
	patternA := bytes.Repeat([]byte{0xA5}, size)
	patternB := bytes.Repeat([]byte{0x5A}, size)
	if !store.writeAt(0, patternA) {
		t.Fatal("initial write failed")
	}

	var wg sync.WaitGroup
	errCh := make(chan string, 8)
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; i < 2000; i++ {
			pattern := patternA
			if i%2 != 0 {
				pattern = patternB
			}
			if !store.writeAt(0, pattern) {
				errCh <- "writer rejected an in-bounds write"
				return
			}
		}
	}()
	for reader := 0; reader < 7; reader++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			snapshot := make([]byte, size)
			for i := 0; i < 2000; i++ {
				if !store.readAt(0, snapshot) {
					errCh <- "reader rejected an in-bounds read"
					return
				}
				if !bytes.Equal(snapshot, patternA) && !bytes.Equal(snapshot, patternB) {
					errCh <- "reader observed a torn shared-store snapshot"
					return
				}
			}
		}()
	}
	wg.Wait()
	close(errCh)
	for message := range errCh {
		t.Error(message)
	}
}


func TestSharedTypedArrayConcurrentElementAccessUsesStoreLock(t *testing.T) {
	store, err := newSharedByteStore(8)
	if err != nil {
		t.Fatal(err)
	}
	buf := &arrayBufferObject{sharedData: store}
	makeView := func() *typedArrayObject {
		return &typedArrayObject{
			viewedArrayBuf: buf,
			length:         1,
			elemSize:       8,
			typedArray:     (*bigUint64Array)(nil),
		}
	}
	writerView, readerView := makeView(), makeView()
	const patternA uint64 = 0xaaaaaaaaaaaaaaaa
	const patternB uint64 = 0x5555555555555555
	writerView.setSharedRawElement(0, patternA)

	var wg sync.WaitGroup
	errCh := make(chan uint64, 1)
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; i < 5000; i++ {
			raw := patternA
			if i%2 != 0 {
				raw = patternB
			}
			writerView.setSharedRawElement(0, raw)
		}
	}()
	for i := 0; i < 3; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 5000; j++ {
				raw := readerView.getSharedRawElement(0)
				if raw != patternA && raw != patternB {
					select {
					case errCh <- raw:
					default:
					}
					return
				}
			}
		}()
	}
	wg.Wait()
	close(errCh)
	for raw := range errCh {
		t.Errorf("shared 64-bit element read observed torn value %#016x", raw)
	}
}


func TestSharedDataViewNumericAccessUsesBackingStore(t *testing.T) {
	vm := New()
	value, err := vm.RunString("new DataView(new ArrayBuffer(12), 2, 8)")
	if err != nil {
		t.Fatal(err)
	}
	view := value.(*Object).self.(*dataViewObject)
	store, err := newSharedByteStore(12)
	if err != nil {
		t.Fatal(err)
	}
	view.viewedArrayBuf.sharedData = store
	view.viewedArrayBuf.data = nil
	if err := vm.Set("sharedDataView", value); err != nil {
		t.Fatal(err)
	}
	result, err := vm.RunString(`(() => {
		const bytes = new Uint8Array(sharedDataView.buffer);
		sharedDataView.setUint32(0, 0x12345678, false);
		sharedDataView.setUint32(4, 0x90abcdef, true);
		if (sharedDataView.getUint32(0, false) !== 0x12345678 ||
			sharedDataView.getUint32(4, true) !== 0x90abcdef ||
			bytes[2] !== 0x12 || bytes[6] !== 0xef) return false;
		bytes.set([0x89, 0xab, 0xcd, 0xef], 2);
		return sharedDataView.getUint32(0, false) === 0x89abcdef &&
			sharedDataView.getUint8(0) === 0x89;
	})()`)
	if err != nil {
		t.Fatal(err)
	}
	if !result.ToBoolean() {
		t.Fatal("DataView numeric access must honor shared storage, view offsets, and byte order")
	}
	if got := store.byteLength(); got != 12 {
		t.Fatalf("shared backing length = %d, want 12", got)
	}
}


func TestSharedDataViewWideNumericAccessUsesBackingStore(t *testing.T) {
	vm := New()
	value, err := vm.RunString("new DataView(new ArrayBuffer(8))")
	if err != nil {
		t.Fatal(err)
	}
	view := value.(*Object).self.(*dataViewObject)
	store, err := newSharedByteStore(8)
	if err != nil {
		t.Fatal(err)
	}
	view.viewedArrayBuf.sharedData = store
	view.viewedArrayBuf.data = nil
	if err := vm.Set("sharedWideDataView", value); err != nil {
		t.Fatal(err)
	}
	result, err := vm.RunString(`(() => {
		sharedWideDataView.setFloat64(0, 123.5, true);
		if (sharedWideDataView.getFloat64(0, true) !== 123.5) return false;
		sharedWideDataView.setBigUint64(0, 0xfedcba9876543210n, false);
		return sharedWideDataView.getBigUint64(0, false) === 0xfedcba9876543210n &&
			sharedWideDataView.getUint8(0) === 0xfe;
	})()`)
	if err != nil {
		t.Fatal(err)
	}
	if !result.ToBoolean() {
		t.Fatal("shared DataView 64-bit float and BigUint access must use synchronized backing storage")
	}
}


func TestSharedTypedArraySortAndReverseUseSharedAccessors(t *testing.T) {
	vm := New()
	if _, err := vm.RunString(`
		var sharedOrder = new Uint32Array([9, 1, 7, 3, 5]);
		var sharedOrderBuffer = sharedOrder.buffer;
	`); err != nil {
		t.Fatal(err)
	}
	array := vm.Get("sharedOrder").(*Object).self.(*typedArrayObject)
	store, err := newSharedByteStore(len(array.viewedArrayBuf.data))
	if err != nil {
		t.Fatal(err)
	}
	if !store.writeAt(0, array.viewedArrayBuf.data) {
		t.Fatal("failed to initialize shared order store")
	}
	array.viewedArrayBuf.sharedData = store
	array.viewedArrayBuf.data = nil

	if err := vm.Set("sharedOrder", array.val); err != nil {
		t.Fatal(err)
	}
	result, err := vm.RunString(`(() => {
		sharedOrder.sort((a, b) => a - b);
		if (sharedOrder.join(",") !== "1,3,5,7,9") return false;
		sharedOrder.reverse();
		if (sharedOrder.join(",") !== "9,7,5,3,1") return false;
		const sortedCopy = sharedOrder.toSorted((a, b) => a - b);
		if (sortedCopy.join(",") !== "1,3,5,7,9") return false;
		const reversedCopy = sharedOrder.toReversed();
		if (reversedCopy.join(",") !== "1,3,5,7,9") return false;
		const replaced = sharedOrder.with(2, 42);
		return replaced.join(",") === "9,7,42,3,1" &&
			sharedOrder.join(",") === "9,7,5,3,1";
	})()`)
	if err != nil {
		t.Fatal(err)
	}
	if !result.ToBoolean() {
		t.Fatal("shared TypedArray sorting, reversing, and copying algorithms produced incorrect results")
	}
	snapshot := make([]byte, array.length*array.elemSize)
	if !store.readAt(0, snapshot) {
		t.Fatal("failed to read shared order store")
	}
	got := make([]uint32, array.length)
	for i := range got {
		got[i] = nativeEndianValue(snapshot[i*4 : (i+1)*4])
	}
	want := []uint32{9, 7, 5, 3, 1}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("shared backing element %d = %d, want %d", i, got[i], want[i])
		}
	}
}


func TestSharedTypedArrayAliasingAndCopyingAlgorithms(t *testing.T) {
	vm := New()
	if _, err := vm.RunString(`
		var sharedBytes = new Uint8Array([1, 2, 3, 4, 5, 6]);
	`); err != nil {
		t.Fatal(err)
	}
	array := vm.Get("sharedBytes").(*Object).self.(*typedArrayObject)
	store, err := newSharedByteStore(len(array.viewedArrayBuf.data))
	if err != nil {
		t.Fatal(err)
	}
	if !store.writeAt(0, array.viewedArrayBuf.data) {
		t.Fatal("failed to initialize shared byte store")
	}
	array.viewedArrayBuf.sharedData = store
	array.viewedArrayBuf.data = nil

	if err := vm.Set("sharedBytes", array.val); err != nil {
		t.Fatal(err)
	}
	result, err := vm.RunString(`(() => {
		const buffer = sharedBytes.buffer;
		const source = new Uint8Array(buffer, 0, 5);
		const target = new Uint8Array(buffer, 1, 5);
		target.set(source);
		// Overlapping set copies the original source range into target[0..5].
		if (sharedBytes.join(",") !== "1,1,2,3,4,5") return false;

		const sharedView = sharedBytes.subarray(1, 4);
		sharedView[0] = 9;
		if (sharedBytes[1] !== 9) return false;

		const sliced = sharedBytes.slice(1, 4);
		const copied = new Uint8Array(sharedBytes);
		sliced[0] = 8;
		copied[1] = 7;
		return sharedBytes.join(",") === "1,9,2,3,4,5" &&
			sliced.join(",") === "8,2,3" &&
			copied.join(",") === "1,7,2,3,4,5";
	})()`)
	if err != nil {
		t.Fatal(err)
	}
	if !result.ToBoolean() {
		t.Fatal("shared TypedArray aliasing or copying algorithm produced incorrect results")
	}
	snapshot := make([]byte, 6)
	if !store.readAt(0, snapshot) {
		t.Fatal("failed to read shared byte store")
	}
	want := []byte{1, 9, 2, 3, 4, 5}
	for i := range want {
		if snapshot[i] != want[i] {
			t.Fatalf("shared backing byte %d = %d, want %d", i, snapshot[i], want[i])
		}
	}
}


func TestSharedTypedArraySliceSpeciesHonorsDestinationOffset(t *testing.T) {
	vm := New()
	if _, err := vm.RunString(`var speciesSource = new Uint8Array([1, 2, 3, 4, 5, 6]);`); err != nil {
		t.Fatal(err)
	}
	array := vm.Get("speciesSource").(*Object).self.(*typedArrayObject)
	store, err := newSharedByteStore(len(array.viewedArrayBuf.data))
	if err != nil {
		t.Fatal(err)
	}
	if !store.writeAt(0, array.viewedArrayBuf.data) {
		t.Fatal("failed to initialize shared species source")
	}
	array.viewedArrayBuf.sharedData = store
	array.viewedArrayBuf.data = nil
	if err := vm.Set("speciesSource", array.val); err != nil {
		t.Fatal(err)
	}

	result, err := vm.RunString(`(() => {
		const backing = speciesSource.buffer;
		const customConstructor = {};
		customConstructor[Symbol.species] = function(length) {
			return new Uint8Array(backing, 2, length);
		};
		Object.defineProperty(speciesSource, "constructor", { value: customConstructor });
		const sliced = speciesSource.slice(1, 3);
		return sliced.byteOffset === 2 &&
			sliced.join(",") === "2,3" &&
			speciesSource.join(",") === "1,2,2,3,5,6";
	})()`)
	if err != nil {
		t.Fatal(err)
	}
	if !result.ToBoolean() {
		t.Fatal("slice must write copied elements at the Species result's view offset")
	}
	snapshot := make([]byte, 6)
	if !store.readAt(0, snapshot) {
		t.Fatal("failed to read shared species source")
	}
	want := []byte{1, 2, 2, 3, 5, 6}
	for i := range want {
		if snapshot[i] != want[i] {
			t.Fatalf("shared species backing byte %d = %d, want %d", i, snapshot[i], want[i])
		}
	}
}


func TestTypedArraySliceSpeciesHonorsDestinationOffsetForOrdinaryBuffer(t *testing.T) {
	vm := New()
	result, err := vm.RunString(`(() => {
		const source = new Uint8Array([1, 2, 3, 4, 5, 6]);
		const customConstructor = {};
		customConstructor[Symbol.species] = function(length) {
			return new Uint8Array(source.buffer, 2, length);
		};
		Object.defineProperty(source, "constructor", { value: customConstructor });
		const sliced = source.slice(1, 3);
		return sliced.byteOffset === 2 &&
			sliced.join(",") === "2,3" &&
			source.join(",") === "1,2,2,3,5,6";
	})()`)
	if err != nil {
		t.Fatal(err)
	}
	if !result.ToBoolean() {
		t.Fatal("ordinary-buffer slice must write copied elements at the Species result's view offset")
	}
}


func TestTypedArraySetRejectsNumberBigIntContentTypeMixing(t *testing.T) {
	vm := New()
	result, err := vm.RunString(`(() => {
		const numberSource = new Uint8Array([1, 2]);
		const bigIntTarget = new BigInt64Array([7n, 8n]);
		let numberToBigIntThrew = false;
		try {
			bigIntTarget.set(numberSource);
		} catch (error) {
			numberToBigIntThrew = error instanceof TypeError;
		}

		const bigIntSource = new BigInt64Array([3n, 4n]);
		const numberTarget = new Uint8Array([9, 10]);
		let bigIntToNumberThrew = false;
		try {
			numberTarget.set(bigIntSource);
		} catch (error) {
			bigIntToNumberThrew = error instanceof TypeError;
		}

		return numberToBigIntThrew && bigIntToNumberThrew &&
			bigIntTarget.join(",") === "7,8" &&
			numberTarget.join(",") === "9,10";
	})()`)
	if err != nil {
		t.Fatal(err)
	}
	if !result.ToBoolean() {
		t.Fatal("TypedArray.set must reject Number/BigInt content-type mixing in both directions without modifying the target")
	}
}


func TestSharedTypedArrayFilterSpeciesHonorsDestinationOffset(t *testing.T) {
	vm := New()
	buf := vm._newArrayBuffer(vm.getArrayBufferPrototype(), nil)
	store, err := newSharedByteStore(6)
	if err != nil { t.Fatal(err) }
	if !store.writeAt(0, []byte{1, 2, 3, 4, 5, 6}) { t.Fatal("failed to initialize shared filter backing") }
	buf.sharedData = store
	if err := vm.Set("sharedFilterBacking", buf.val); err != nil { t.Fatal(err) }
	result, err := vm.RunString(`(() => {
		const source = new Uint8Array(sharedFilterBacking);
		const customConstructor = {};
		customConstructor[Symbol.species] = function(length) {
			return new Uint8Array(sharedFilterBacking, 2, length);
		};
		Object.defineProperty(source, "constructor", { value: customConstructor });
		const filtered = source.filter(value => value % 2 === 0);
		return JSON.stringify({
			byteOffset: filtered.byteOffset,
			filtered: filtered.join(","),
			source: source.join(",")
		});
	})()`)
	if err != nil { t.Fatal(err) }
	// The Species view aliases the source. Earlier accepted values can
	// overwrite later source elements before filter reaches those indices.
	want := `{"byteOffset":2,"filtered":"2,4,6","source":"1,2,2,4,6,6"}`
	if result.String() != want {
		t.Fatalf("filter Species destination view mismatch: got %s, want %s", result.String(), want)
	}
	snapshot := make([]byte, 6)
	if !store.readAt(0, snapshot) { t.Fatal("failed to read shared filter backing") }
	wantBytes := []byte{1, 2, 2, 4, 6, 6}
	if !bytes.Equal(snapshot, wantBytes) {
		t.Fatalf("shared filter backing bytes = %v, want %v", snapshot, wantBytes)
	}
}

func TestSharedTypedArrayMapSpeciesHonorsDestinationOffset(t *testing.T) {
	vm := New()
	buf := vm._newArrayBuffer(vm.getArrayBufferPrototype(), nil)
	store, err := newSharedByteStore(8)
	if err != nil {
		t.Fatal(err)
	}
	if !store.writeAt(0, []byte{1, 2, 3, 4, 5, 6, 7, 8}) {
		t.Fatal("failed to initialize shared map backing")
	}
	buf.sharedData = store
	if err := vm.Set("sharedMapBacking", buf.val); err != nil {
		t.Fatal(err)
	}
	result, err := vm.RunString(`(() => {
		const source = new Uint8Array(sharedMapBacking, 0, 4);
		const customConstructor = {};
		customConstructor[Symbol.species] = function(length) {
			return new Uint8Array(sharedMapBacking, 2, length);
		};
		Object.defineProperty(source, "constructor", { value: customConstructor });
		const mapped = source.map(value => value + 1);
		return mapped.byteOffset === 2 &&
			mapped.join(",") === "2,3,3,4" &&
			source.join(",") === "1,2,2,3";
	})()`)
	if err != nil {
		t.Fatal(err)
	}
	if !result.ToBoolean() {
		t.Fatal("map must write callback results through the Species destination view, including its offset")
	}
	snapshot := make([]byte, 8)
	if !store.readAt(0, snapshot) {
		t.Fatal("failed to read shared map backing")
	}
	want := []byte{1, 2, 2, 3, 3, 4, 7, 8}
	for i := range want {
		if snapshot[i] != want[i] {
			t.Fatalf("shared map backing byte %d = %d, want %d", i, snapshot[i], want[i])
		}
	}
}

func TestTypedArraySetSharedBackingStoreOffsetAndWidthMatrix(t *testing.T) {
	vm := New()
	sourceBuffer := vm._newArrayBuffer(vm.getArrayBufferPrototype(), nil)
	sourceStore, err := newSharedByteStore(12)
	if err != nil { t.Fatal(err) }
	if !sourceStore.writeAt(0, make([]byte, 12)) { t.Fatal("failed to initialize shared set source") }
	sourceBuffer.sharedData = sourceStore
	targetBuffer := vm._newArrayBuffer(vm.getArrayBufferPrototype(), nil)
	targetStore, err := newSharedByteStore(16)
	if err != nil { t.Fatal(err) }
	targetBuffer.sharedData = targetStore
	if err := vm.Set("sharedSetSource", sourceBuffer.val); err != nil { t.Fatal(err) }
	if err := vm.Set("sharedSetTarget", targetBuffer.val); err != nil { t.Fatal(err) }

	result, err := vm.RunString(`(() => {
		const sharedSource = new Uint16Array(sharedSetSource, 2, 3);
		sharedSource.set([0x1234, 0x5678, 0x9abc]);

		const sharedTarget = new Uint8Array(sharedSetTarget, 3, 8);
		sharedTarget.set(sharedSource, 2);

		const ordinaryTarget = new Uint8Array(8);
		ordinaryTarget.set(sharedSource, 1);

		const ordinarySource = new Uint16Array([0x1234, 0x5678, 0x9abc]);
		const secondSharedTarget = new Uint8Array(sharedSetTarget, 8, 8);
		secondSharedTarget.set(ordinarySource, 1);

		return JSON.stringify({
			sharedSource: sharedSource.join(","),
			sharedTarget: sharedTarget.join(","),
			ordinaryTarget: ordinaryTarget.join(","),
			secondSharedTarget: secondSharedTarget.join(","),
			sharedTargetByteOffset: sharedTarget.byteOffset,
			secondSharedTargetByteOffset: secondSharedTarget.byteOffset
		});
	})()`)
	if err != nil { t.Fatal(err) }
	// The second shared target overlaps the tail of sharedTarget's view.
	want := `{"sharedSource":"4660,22136,39612","sharedTarget":"0,0,52,120,188,0,52,120","ordinaryTarget":"0,52,120,188,0,0,0,0","secondSharedTarget":"0,52,120,188,0,0,0,0","sharedTargetByteOffset":3,"secondSharedTargetByteOffset":8}`
	if result.String() != want {
		t.Fatalf("TypedArray.set offset/width matrix mismatch: got %s, want %s", result.String(), want)
	}

	snapshot := make([]byte, 16)
	if !targetStore.readAt(0, snapshot) { t.Fatal("failed to read shared set destination") }
	wantBytes := []byte{0, 0, 0, 0, 0, 52, 120, 188, 0, 52, 120, 188, 0, 0, 0, 0}
	if !bytes.Equal(snapshot, wantBytes) {
		t.Fatalf("shared set destination bytes = %v, want %v", snapshot, wantBytes)
	}
}

func TestTypedArraySpeciesConstructorDetachmentSideEffects(t *testing.T) {
	t.Run("map observes detached source after species construction", func(t *testing.T) {
		vm := New()
		value, err := vm.RunString("new Uint8Array([4, 5])")
		if err != nil {
			t.Fatal(err)
		}
		ta := value.(*Object).self.(*typedArrayObject)
		if err := vm.Set("source", value); err != nil {
			t.Fatal(err)
		}
		if err := vm.Set("$DETACH_SOURCE", func() { ta.viewedArrayBuf.detach() }); err != nil {
			t.Fatal(err)
		}
		result, err := vm.RunString(`(() => {
			Object.defineProperty(source, "constructor", {
				configurable: true,
				value: { [Symbol.species]: function(length) {
					$DETACH_SOURCE();
					return new Uint8Array(length);
				} }
			});
			const seen = [];
			const mapped = source.map((value, index) => {
				seen.push(value);
				return index + 1;
			});
			return seen.length === 2 && seen[0] === undefined &&
				seen[1] === undefined && mapped.join(",") === "1,2";
		})()`)
		if err != nil {
			t.Fatal(err)
		}
		if !result.ToBoolean() {
			t.Fatal("map must retain its captured length and observe detached integer-indexed source values after Species construction")
		}
	})

	t.Run("filter preserves captured values when species detaches source", func(t *testing.T) {
		vm := New()
		value, err := vm.RunString("new Uint8Array([4, 5])")
		if err != nil {
			t.Fatal(err)
		}
		ta := value.(*Object).self.(*typedArrayObject)
		if err := vm.Set("source", value); err != nil {
			t.Fatal(err)
		}
		if err := vm.Set("$DETACH_SOURCE", func() { ta.viewedArrayBuf.detach() }); err != nil {
			t.Fatal(err)
		}
		result, err := vm.RunString(`(() => {
			Object.defineProperty(source, "constructor", {
				configurable: true,
				value: { [Symbol.species]: function(length) {
					$DETACH_SOURCE();
					return new Uint8Array(length);
				} }
			});
			const selected = source.filter(value => value > 0);
			return selected.join(",") === "4,5";
		})()`)
		if err != nil {
			t.Fatal(err)
		}
		if !result.ToBoolean() {
			t.Fatal("filter must copy the values captured before its Species constructor detaches the source")
		}
	})

	t.Run("slice rejects source detached by species", func(t *testing.T) {
		vm := New()
		value, err := vm.RunString("new Uint8Array([4, 5])")
		if err != nil {
			t.Fatal(err)
		}
		ta := value.(*Object).self.(*typedArrayObject)
		if err := vm.Set("source", value); err != nil {
			t.Fatal(err)
		}
		if err := vm.Set("$DETACH_SOURCE", func() { ta.viewedArrayBuf.detach() }); err != nil {
			t.Fatal(err)
		}
		if _, err := vm.RunString(`(() => {
			Object.defineProperty(source, "constructor", {
				configurable: true,
				value: { [Symbol.species]: function(length) {
					$DETACH_SOURCE();
					return new Uint8Array(length);
				} }
			});
			return source.slice(0, 2);
		})()`); err == nil {
			t.Fatal("slice must reject copying from a source detached during Species construction")
		}
	})

	t.Run("subarray permits independent species result after source detachment", func(t *testing.T) {
		vm := New()
		value, err := vm.RunString("new Uint8Array([4, 5])")
		if err != nil {
			t.Fatal(err)
		}
		ta := value.(*Object).self.(*typedArrayObject)
		if err := vm.Set("source", value); err != nil {
			t.Fatal(err)
		}
		if err := vm.Set("$DETACH_SOURCE", func() { ta.viewedArrayBuf.detach() }); err != nil {
			t.Fatal(err)
		}
		result, err := vm.RunString(`(() => {
			Object.defineProperty(source, "constructor", {
				configurable: true,
				value: { [Symbol.species]: function(buffer, byteOffset, length) {
					$DETACH_SOURCE();
					return new Uint8Array(length);
				} }
			});
			const view = source.subarray(0, 2);
			return view.length === 2 && view[0] === 0 && view[1] === 0;
		})()`)
		if err != nil {
			t.Fatal(err)
		}
		if !result.ToBoolean() {
			t.Fatal("subarray must honor the independent TypedArray returned by its Species constructor")
		}
	})
}

func TestTypedArraySetCoercesOffsetBeforeArrayLikeSource(t *testing.T) {
	vm := New()
	result, err := vm.RunString(`(() => {
		const target = new Uint8Array(1);
		let offsetCoerced = false;
		try {
			target.set(null, {
				valueOf() {
					offsetCoerced = true;
					return 0;
				}
			});
		} catch (error) {
			return offsetCoerced && error instanceof TypeError;
		}
		return false;
	})()`)
	if err != nil {
		t.Fatal(err)
	}
	if !result.ToBoolean() {
		t.Fatal("TypedArray.set must coerce offset before converting a non-TypedArray source to an object")
	}
}

func TestSharedTypedArrayCopyWithinAndReverseRespectViewOffset(t *testing.T) {
	vm := New()
	if _, err := vm.RunString(`var sharedWindowBuffer = new Uint8Array([160, 161, 1, 2, 3, 4, 166, 167]).buffer;`); err != nil {
		t.Fatal(err)
	}
	buffer := vm.Get("sharedWindowBuffer").(*Object).self.(*arrayBufferObject)
	store, err := newSharedByteStore(len(buffer.data))
	if err != nil {
		t.Fatal(err)
	}
	if !store.writeAt(0, buffer.data) {
		t.Fatal("failed to initialize shared window store")
	}
	buffer.sharedData = store
	buffer.data = nil
	if err := vm.Set("sharedWindowBuffer", buffer.val); err != nil {
		t.Fatal(err)
	}
	result, err := vm.RunString(`(() => {
		const view = new Uint8Array(sharedWindowBuffer, 2, 4);
		view.copyWithin(1, 0, 3);
		if (view.join(",") !== "1,1,2,3") return false;
		view.reverse();
		return view.join(",") === "3,2,1,1";
	})()`)
	if err != nil {
		t.Fatal(err)
	}
	if !result.ToBoolean() {
		t.Fatal("shared copyWithin and reverse must preserve overlapping element semantics within a non-zero-offset view")
	}
	snapshot := make([]byte, 8)
	if !store.readAt(0, snapshot) {
		t.Fatal("failed to read shared window store")
	}
	want := []byte{160, 161, 3, 2, 1, 1, 166, 167}
	for i := range want {
		if snapshot[i] != want[i] {
			t.Fatalf("shared window byte %d = %d, want %d (all bytes: %v)", i, snapshot[i], want[i], snapshot)
		}
	}
}
