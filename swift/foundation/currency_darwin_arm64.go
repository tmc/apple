//go:build darwin && arm64

package foundation

import (
	"errors"
	"math"
	"runtime"
	"unsafe"

	"github.com/tmc/swiftgo"
	"github.com/tmc/swiftgo/swiftcall"
)

// NewData copies bytes into a new Swift Data value. Call Close when done.
func NewData(bytes []byte) (*Data, error) {
	l := Default()
	if err := l.ready(); err != nil {
		return nil, err
	}

	// This copying initializer takes a non-null UnsafeRawPointer, including
	// when the byte count is zero.
	var empty byte
	start := unsafe.SliceData(bytes)
	if len(bytes) == 0 {
		start = &empty
	}
	var pin runtime.Pinner
	pin.Pin(start)
	defer pin.Unpin()

	value, err := l.lib.CallDirectValue(planDataTypeNewBytes, "$s10Foundation4DataVMa", 16,
		swiftgo.RawArg(swiftcall.Int(uintptr(unsafe.Pointer(start)))),
		swiftgo.RawArg(swiftcall.Int(uintptr(len(bytes)))),
	)
	if err != nil {
		return nil, err
	}
	return &Data{lib: l, val: value}, nil
}

// Bytes copies the contents of v. It returns nil when v is closed or unreadable.
func (v *Data) Bytes() []byte {
	b, _ := v.CopyBytes()
	return b
}

// CopyBytes copies the contents of v to a new Go slice. The copy remains
// valid after Close. A nil, zero or closed Data returns [swiftgo.ErrClosed].
func (v *Data) CopyBytes() ([]byte, error) {
	if v == nil || v.val == nil {
		return nil, swiftgo.ErrClosed
	}
	// Read length, base index, and elements from the same Swift value snapshot.
	value, err := v.val.Clone()
	if err != nil {
		return nil, err
	}
	defer value.Close()

	arg := swiftgo.ValDirect(value)
	start, err := v.lib.lib.CallScalar(planDataStartIndex, nil, false, arg)
	if err != nil {
		return nil, err
	}
	count, err := v.lib.lib.CallScalar(planDataCount, nil, false, arg)
	if err != nil {
		return nil, err
	}
	if start.R1 > math.MaxInt || count.R1 > math.MaxInt-start.R1 {
		return nil, errors.New("foundation: invalid Data indices")
	}
	b := make([]byte, count.R1)
	for i := range b {
		index := swiftgo.RawArg(swiftcall.Int(start.R1 + uintptr(i)))
		element, err := v.lib.lib.CallScalar(planDataGetAt, nil, false, index, arg)
		if err != nil {
			return nil, err
		}
		b[i] = byte(element.R1)
	}
	return b, nil
}
