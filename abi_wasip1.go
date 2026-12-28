package wassel

import (
	"errors"
	"runtime"
	"unsafe"
)

// Canonical ABI for wassel:guest/application and wassel:database/sql 0.1.0.
// Go's wasm pointers are 64 bits, but all canonical pointers and lengths here
// occupy exactly one 32-bit word. Never overlay Go strings/slices on the wire.
type span struct{ addr, size uint32 }

func lower(s string) span {
	return span{uint32(uintptr(unsafe.Pointer(unsafe.StringData(s)))), uint32(len(s))}
}

func view[T any](s span) []T {
	if s.size == 0 {
		return nil
	}
	// The host lowers each list into a cabi_realloc buffer. Recover the
	// original Go pointer and check the extent before viewing its contents.
	buf := allocations[s.addr]
	var elem T
	if uintptr(s.size)*unsafe.Sizeof(elem) > uintptr(len(buf)) {
		panic("wassel: invalid SQL result span")
	}
	return unsafe.Slice((*T)(unsafe.Pointer(&buf[0])), s.size)
}

// A synchronous guest has one active call. Retain all buffers while the caller
// fills them (including nested lists returned by SQL), and retain the response
// strings until the caller has lifted them. The wire addresses are not GC roots.
var allocations = make(map[uint32][]byte)
var response Response
var result [5]uint32

//go:wasmexport cabi_realloc
func realloc(old *byte, oldSize, align, size uint32) *byte {
	if size == 0 {
		return nil
	}
	// Eight bytes covers the maximum alignment in the canonical ABI.
	buf := make([]uint64, (uint64(size)+7)/8)
	ptr := (*byte)(unsafe.Pointer(&buf[0]))
	data := unsafe.Slice(ptr, size)
	if oldSize != 0 {
		copy(data, unsafe.Slice(old, oldSize))
	}
	allocations[uint32(uintptr(unsafe.Pointer(ptr)))] = data
	return ptr
}

//go:wasmexport wassel:guest/application@0.1.0#handle
func handle(method, path, body string) *[5]uint32 {
	response = handler(Request{method, path, body})
	ct, b := lower(response.ContentType), lower(response.Body)
	result = [5]uint32{uint32(response.Status), ct.addr, ct.size, b.addr, b.size}
	return &result
}

//go:wasmexport cabi_post_wassel:guest/application@0.1.0#handle
func postHandle(_ *[5]uint32) {
	response = Response{}
	clear(allocations)
}

//go:wasmimport wassel:database/sql@0.1.0 query
func hostQuery(statement string, params unsafe.Pointer, n uint32, out *[3]uint32)

func query(statement string, params []string) ([]Row, error) {
	args := make([]span, len(params))
	for i, p := range params {
		args[i] = lower(p)
	}
	// Both result variants use a discriminant followed by a span.
	var out [3]uint32
	hostQuery(statement, unsafe.Pointer(unsafe.SliceData(args)), uint32(len(args)), &out)
	runtime.KeepAlive(params)
	payload := span{out[1], out[2]}
	if byte(out[0]) != 0 {
		return nil, errors.New(string(view[byte](payload)))
	}
	type cell struct {
		present uint32 // option tag and three padding bytes
		value   span
	}
	rows := make([]Row, payload.size)
	for i, row := range view[span](payload) {
		rows[i] = make(Row, row.size)
		for j, c := range view[cell](row) {
			if byte(c.present) != 0 {
				s := string(view[byte](c.value))
				rows[i][j] = &s
			}
		}
	}
	return rows, nil
}
