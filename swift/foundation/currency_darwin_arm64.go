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
	count, err := v.lib.lib.CallScalar(planDataCount, nil, false, arg)
	if err != nil {
		return nil, err
	}
	if count.R1 > math.MaxInt {
		return nil, errors.New("foundation: invalid Data count")
	}
	if count.R1 == 0 {
		return []byte{}, nil
	}

	b := make([]byte, count.R1)
	bp, err := v.lib.bind(planCopyBytes)
	if err != nil {
		return nil, err
	}
	snap := &Data{lib: v.lib, val: value}
	genMeta, genWT, err := v.lib.typeAndWitness(snap, "$s10Foundation12DataProtocolMp")
	if err != nil {
		return nil, err
	}

	var pin runtime.Pinner
	pin.Pin(&b[0])
	defer pin.Unpin()
	bptr := uintptr(unsafe.Pointer(&b[0]))
	args := [1]swiftcall.Arg{
		{Lo: bptr, Hi: bptr + uintptr(len(b)), Kind: swiftcall.KindInt},
	}

	selfPtr, err := value.PointerFor(v.lib.lib)
	if err != nil {
		return nil, err
	}
	res, err := bp.Execute(uintptr(selfPtr), 0, args[:], genMeta.Pointer(), genWT)
	if err != nil {
		return nil, err
	}
	if int(res.R1) != len(b) {
		return nil, errors.New("foundation: short Data copy")
	}
	return b, nil
}
