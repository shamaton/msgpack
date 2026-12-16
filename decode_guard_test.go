package msgpack_test

import (
	"bytes"
	"errors"
	"io"
	"reflect"
	"testing"

	"github.com/shamaton/msgpack/v3"
	"github.com/shamaton/msgpack/v3/def"
	"github.com/shamaton/msgpack/v3/ext"
)

type decodeFunc struct {
	name string
	fn   func(data []byte, v interface{}) error
}

var decodeFuncs = []decodeFunc{
	{"Unmarshal", msgpack.Unmarshal},
	{"UnmarshalRead", func(data []byte, v interface{}) error {
		return msgpack.UnmarshalRead(bytes.NewReader(data), v)
	}},
}

func mustNotPanic(t *testing.T, f func() error) error {
	t.Helper()
	var err error
	func() {
		defer func() {
			if r := recover(); r != nil {
				t.Fatalf("panic: %v", r)
			}
		}()
		err = f()
	}()
	return err
}

func TestDecodeBinMapKey(t *testing.T) {
	inputs := map[string][]byte{
		// fixmap(1){ bin8(len 0): nil }
		"bin8": {0x81, 0xc4, 0x00, 0xc0},
		// fixmap(1){ bin16(len 1): nil }
		"bin16": {0x81, 0xc5, 0x00, 0x01, 0x61, 0xc0},
		// fixmap(1){ bin32(len 1): nil }
		"bin32": {0x81, 0xc6, 0x00, 0x00, 0x00, 0x01, 0x61, 0xc0},
		// fixarray(1){ fixmap(1){ bin8(len 0): 1 } }
		"nested": {0x91, 0x81, 0xc4, 0x00, 0x01},
	}
	dests := map[string]func() interface{}{
		"interface":       func() interface{} { var v interface{}; return &v },
		"mapIfaceIface":   func() interface{} { var v map[interface{}]interface{}; return &v },
		"mapIfaceString":  func() interface{} { var v map[interface{}]string; return &v },
		"sliceOfMapIface": func() interface{} { var v []map[interface{}]interface{}; return &v },
	}
	for _, df := range decodeFuncs {
		for in, data := range inputs {
			for dn, newV := range dests {
				if in == "nested" && dn != "interface" && dn != "sliceOfMapIface" {
					continue
				}
				if in != "nested" && dn == "sliceOfMapIface" {
					continue
				}
				t.Run(df.name+"/"+in+"/"+dn, func(t *testing.T) {
					err := mustNotPanic(t, func() error { return df.fn(data, newV()) })
					if !errors.Is(err, def.ErrCanNotSetBinAsMapKey) && !errors.Is(err, def.ErrUnhashableMapKey) {
						t.Fatalf("unexpected error: %v", err)
					}
				})
			}
		}
	}
}

func TestDecodeBinMapValueStillAllowed(t *testing.T) {
	// fixmap(1){ "a": bin8(len 1) }
	data := []byte{0x81, 0xa1, 0x61, 0xc4, 0x01, 0x62}
	for _, df := range decodeFuncs {
		t.Run(df.name, func(t *testing.T) {
			var v map[interface{}]interface{}
			if err := df.fn(data, &v); err != nil {
				t.Fatal(err)
			}
			if b, ok := v["a"].([]byte); !ok || string(b) != "b" {
				t.Fatalf("unexpected value: %#v", v)
			}
		})
	}
}

func nestedArrays(n int) []byte {
	return append(bytes.Repeat([]byte{0x91}, n), 0xc0)
}

func nestedMaps(n int) []byte {
	// fixmap(1){ 0: ... }
	return append(bytes.Repeat([]byte{0x81, 0x00}, n), 0xc0)
}

type depthNode struct {
	C []depthNode
}

type depthPtrNode struct {
	C *depthPtrNode
}

func TestDecodeMaxDepth(t *testing.T) {
	const limit = 10000

	dests := map[string]func() interface{}{
		"interface":      func() interface{} { var v interface{}; return &v },
		"sliceIface":     func() interface{} { var v []interface{}; return &v },
		"mapIfaceIface":  func() interface{} { var v map[interface{}]interface{}; return &v },
		"structSlice":    func() interface{} { return &depthNode{} },
		"structPtr":      func() interface{} { return &depthPtrNode{} },
		"structSliceArr": func() interface{} { return &[]depthNode{} },
	}

	t.Run("within limit", func(t *testing.T) {
		for _, df := range decodeFuncs {
			var v interface{}
			if err := df.fn(nestedArrays(limit), &v); err != nil {
				t.Fatalf("%s arrays: %v", df.name, err)
			}
			v = nil
			if err := df.fn(nestedMaps(limit), &v); err != nil {
				t.Fatalf("%s maps: %v", df.name, err)
			}
		}
	})

	inputs := map[string][]byte{
		"arrays":     nestedArrays(limit + 1),
		"maps":       nestedMaps(limit + 1),
		"arraysHuge": nestedArrays(5_000_000),
	}
	for _, df := range decodeFuncs {
		for in, data := range inputs {
			for dn, newV := range dests {
				t.Run(df.name+"/"+in+"/"+dn, func(t *testing.T) {
					err := mustNotPanic(t, func() error { return df.fn(data, newV()) })
					if err == nil {
						t.Fatal("expected error")
					}
					// other destinations may reject the shape before reaching the limit
					if dn == "interface" || (dn == "sliceIface" && in != "maps") {
						if !errors.Is(err, def.ErrExceededMaxDepth) {
							t.Fatalf("unexpected error: %v", err)
						}
					}
				})
			}
		}
	}
}

func TestDecodeMaxDepthStruct(t *testing.T) {
	// {"C": [{"C": [ ... ]}]} nested beyond the limit
	var buf bytes.Buffer
	n := 6000
	for i := 0; i < n; i++ {
		buf.Write([]byte{0x81, 0xa1, 'C', 0x91})
	}
	buf.Write([]byte{0x80})
	data := buf.Bytes()

	for _, df := range decodeFuncs {
		t.Run(df.name, func(t *testing.T) {
			var v depthNode
			err := mustNotPanic(t, func() error { return df.fn(data, &v) })
			if !errors.Is(err, def.ErrExceededMaxDepth) {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}

func TestDecodeMaxDepthSkippedValue(t *testing.T) {
	const limit = 10000
	type S struct{ A int }

	asMap := func(nested []byte) []byte {
		// fixmap(1){ "z": nested } where "z" is not a field of S
		return append([]byte{0x81, 0xa1, 'z'}, nested...)
	}
	asArray := func(nested []byte) []byte {
		// fixarray(2){ 1, nested } where the second element has no field in S
		return append([]byte{0x92, 0x01}, nested...)
	}
	funcs := []struct {
		decodeFunc
		wrap func([]byte) []byte
	}{
		{decodeFunc{"UnmarshalAsMap", msgpack.UnmarshalAsMap}, asMap},
		{decodeFunc{"UnmarshalReadAsMap", func(data []byte, v interface{}) error {
			return msgpack.UnmarshalReadAsMap(bytes.NewReader(data), v)
		}}, asMap},
		{decodeFunc{"UnmarshalAsArray", msgpack.UnmarshalAsArray}, asArray},
		{decodeFunc{"UnmarshalReadAsArray", func(data []byte, v interface{}) error {
			return msgpack.UnmarshalReadAsArray(bytes.NewReader(data), v)
		}}, asArray},
	}

	for _, f := range funcs {
		t.Run(f.name+"/within limit", func(t *testing.T) {
			// the struct itself counts as one level
			for _, nested := range [][]byte{nestedArrays(limit - 1), nestedMaps(limit - 1)} {
				var v S
				if err := f.fn(f.wrap(nested), &v); err != nil {
					t.Fatal(err)
				}
			}
		})

		inputs := map[string][]byte{
			"arrays":     nestedArrays(limit),
			"maps":       nestedMaps(limit),
			"arraysHuge": nestedArrays(5_000_000),
		}
		for in, nested := range inputs {
			data := f.wrap(nested)
			t.Run(f.name+"/"+in, func(t *testing.T) {
				var v S
				err := mustNotPanic(t, func() error { return f.fn(data, &v) })
				if !errors.Is(err, def.ErrExceededMaxDepth) {
					t.Fatalf("unexpected error: %v", err)
				}
			})
		}
	}
}

func TestDecodeContainerMapKeyIntoReflectMap(t *testing.T) {
	inputs := map[string][]byte{
		// fixmap(1){ fixarray(0): nil }
		"array": {0x81, 0x90, 0xc0},
		// fixmap(1){ fixmap(0): nil }
		"map": {0x81, 0x80, 0xc0},
	}
	for _, df := range decodeFuncs {
		for in, data := range inputs {
			t.Run(df.name+"/"+in, func(t *testing.T) {
				var v map[interface{}]string
				err := mustNotPanic(t, func() error { return df.fn(data, &v) })
				if !errors.Is(err, def.ErrCanNotSetSliceAsMapKey) && !errors.Is(err, def.ErrCanNotSetMapAsMapKey) {
					t.Fatalf("unexpected error: %v", err)
				}
			})
		}
	}
}

const unhashableExtCode int8 = 99

type unhashableExtEncoder struct{ ext.EncoderCommon }

func (*unhashableExtEncoder) Code() int8                              { return unhashableExtCode }
func (*unhashableExtEncoder) Type() reflect.Type                      { return reflect.TypeOf(unhashableExtValue{}) }
func (*unhashableExtEncoder) CalcByteSize(reflect.Value) (int, error) { return 3, nil }
func (*unhashableExtEncoder) WriteToBytes(_ reflect.Value, offset int, _ *[]byte) int {
	return offset
}

type unhashableExtValue struct{}

type unhashableExtDecoder struct{ ext.DecoderCommon }

func (*unhashableExtDecoder) Code() int8 { return unhashableExtCode }
func (*unhashableExtDecoder) IsType(offset int, d *[]byte) bool {
	return (*d)[offset] == def.Fixext1 && int8((*d)[offset+1]) == unhashableExtCode
}
func (*unhashableExtDecoder) AsValue(offset int, _ reflect.Kind, _ *[]byte) (interface{}, int, error) {
	return []int{1}, offset + 3, nil
}

type unhashableExtStreamEncoder struct{}

func (*unhashableExtStreamEncoder) Code() int8                                  { return unhashableExtCode }
func (*unhashableExtStreamEncoder) Type() reflect.Type                          { return reflect.TypeOf(unhashableExtValue{}) }
func (*unhashableExtStreamEncoder) Write(ext.StreamWriter, reflect.Value) error { return nil }

type unhashableExtStreamDecoder struct{}

func (*unhashableExtStreamDecoder) Code() int8 { return unhashableExtCode }
func (*unhashableExtStreamDecoder) IsType(code byte, innerType int8, _ int) bool {
	return code == def.Fixext1 && innerType == unhashableExtCode
}
func (*unhashableExtStreamDecoder) ToValue(byte, []byte, reflect.Kind) (interface{}, error) {
	return []int{1}, nil
}

// Regression tests for GHSA-4c9r-hc5q-wwfq. Decoding untrusted MessagePack
// must return an error, never panic, for these crafted inputs.

// Bug 1: a str/bin value targeting a non-byte slice reached rv.SetBytes, which
// panics ("reflect.Value.SetBytes of non-byte slice") unless the slice is
// []byte. Covers the byte-slice (Unmarshal) and streaming (UnmarshalRead)
// decoders and the bin, fixstr and str8 codes.
func TestDecodeStrBinIntoNonByteSlice(t *testing.T) {
	inputs := map[string][]byte{
		"bin8":   {0xc4, 0x01, 0x00}, // bin8(len 1)
		"fixstr": {0xa1, '0'},        // fixstr "0"
		"str8":   {0xd9, 0x01, '0'},  // str8(len 1) "0"
	}
	dests := map[string]func() interface{}{
		"sliceString": func() interface{} { var v []string; return &v },
		"sliceInt":    func() interface{} { var v []int; return &v },
	}
	for _, df := range decodeFuncs {
		for in, data := range inputs {
			for dn, newV := range dests {
				t.Run(df.name+"/"+in+"/"+dn, func(t *testing.T) {
					err := mustNotPanic(t, func() error { return df.fn(data, newV()) })
					if !errors.Is(err, def.ErrCanNotDecode) {
						t.Fatalf("unexpected error: %v", err)
					}
				})
			}
		}
	}
}

// Bug 1, the shape from the report: struct{ Tags []string } fed a str where the
// slice is expected. fixmap(1){ "tags": fixstr "0" }.
func TestDecodeStrIntoStructByteSliceField(t *testing.T) {
	type Msg struct {
		Tags []string `msgpack:"tags"`
	}
	data := []byte{0x81, 0xa4, 't', 'a', 'g', 's', 0xa1, '0'}
	for _, df := range decodeFuncs {
		t.Run(df.name, func(t *testing.T) {
			var m Msg
			err := mustNotPanic(t, func() error { return df.fn(data, &m) })
			if !errors.Is(err, def.ErrCanNotDecode) {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}

// The guard rejects only non-byte element kinds: a str/bin into an actual
// []byte must still decode.
func TestDecodeStrBinIntoByteSliceStillAllowed(t *testing.T) {
	inputs := map[string][]byte{
		"bin8":   {0xc4, 0x01, 'b'}, // bin8(len 1) "b"
		"fixstr": {0xa1, 'b'},       // fixstr "b"
	}
	for _, df := range decodeFuncs {
		for in, data := range inputs {
			t.Run(df.name+"/"+in, func(t *testing.T) {
				var v []byte
				if err := df.fn(data, &v); err != nil {
					t.Fatal(err)
				}
				if string(v) != "b" {
					t.Fatalf("unexpected value: %q", v)
				}
			})
		}
	}
}

// Bug 2: a value promised by a container header but truncated away made
// decode() read d.data[offset] past the end of the buffer (an out-of-range
// panic). The guard at the top of decode() turns that into ErrTooShortBytes.
//
// The missing value must be decoded into a concrete type whose case reads
// d.data[offset] directly (string, []byte, slice, array, map or pointer). A
// map[string]interface{} value instead goes through the interface path, which
// already bounds-checks and errors even on the unpatched code, so it would not
// exercise the guard or reproduce the panic. fixmap(1){ "b": <value missing> }.
func TestDecodeTruncatedValueNoPanic(t *testing.T) {
	data := []byte{0x81, 0xa1, 'b'}
	dests := map[string]func() interface{}{
		"string": func() interface{} {
			return &struct {
				B string `msgpack:"b"`
			}{}
		},
		"byteSlice": func() interface{} {
			return &struct {
				B []byte `msgpack:"b"`
			}{}
		},
		"slice": func() interface{} {
			return &struct {
				B []int `msgpack:"b"`
			}{}
		},
		"array": func() interface{} {
			return &struct {
				B [1]int `msgpack:"b"`
			}{}
		},
		"map": func() interface{} {
			return &struct {
				B map[string]int `msgpack:"b"`
			}{}
		},
		"pointer": func() interface{} {
			return &struct {
				B *int `msgpack:"b"`
			}{}
		},
	}
	for dn, newV := range dests {
		// Byte-slice decoder: the guard converts the out-of-range read into
		// ErrTooShortBytes. Before the fix this panicked.
		t.Run("Unmarshal/"+dn, func(t *testing.T) {
			err := mustNotPanic(t, func() error { return msgpack.Unmarshal(data, newV()) })
			if !errors.Is(err, def.ErrTooShortBytes) {
				t.Fatalf("unexpected error: %v", err)
			}
		})
		// Streaming decoder: the short read surfaces as io.EOF, never a panic.
		t.Run("UnmarshalRead/"+dn, func(t *testing.T) {
			err := mustNotPanic(t, func() error {
				return msgpack.UnmarshalRead(bytes.NewReader(data), newV())
			})
			if !errors.Is(err, io.EOF) {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}

func TestDecodeUnhashableExtMapKey(t *testing.T) {
	enc, dec := &unhashableExtEncoder{}, &unhashableExtDecoder{}
	if err := msgpack.AddExtCoder(enc, dec); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = msgpack.RemoveExtCoder(enc, dec) })
	senc, sdec := &unhashableExtStreamEncoder{}, &unhashableExtStreamDecoder{}
	if err := msgpack.AddExtStreamCoder(senc, sdec); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = msgpack.RemoveExtStreamCoder(senc, sdec) })

	// fixmap(1){ fixext1(code 99, 0x00): nil }
	data := []byte{0x81, def.Fixext1, byte(unhashableExtCode), 0x00, 0xc0}
	dests := map[string]func() interface{}{
		"interface":     func() interface{} { var v interface{}; return &v },
		"mapIfaceIface": func() interface{} { var v map[interface{}]interface{}; return &v },
	}
	for _, df := range decodeFuncs {
		for dn, newV := range dests {
			t.Run(df.name+"/"+dn, func(t *testing.T) {
				err := mustNotPanic(t, func() error { return df.fn(data, newV()) })
				if !errors.Is(err, def.ErrUnhashableMapKey) {
					t.Fatalf("unexpected error: %v", err)
				}
			})
		}
	}
}
