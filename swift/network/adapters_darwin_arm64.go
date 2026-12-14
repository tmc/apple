//go:build darwin && arm64

package network

import (
	"errors"
	"strings"
	"unsafe"

	"github.com/tmc/apple/dispatch"
	"github.com/tmc/apple/swift/foundation"
	"github.com/tmc/swiftgo"
)

// NewDispatchQueue returns a serial queue for listener and connection
// callbacks. Call Close after cancelling the connections and listener.
func NewDispatchQueue(label string) (*DispatchQueue, error) {
	if strings.IndexByte(label, 0) >= 0 {
		return nil, errors.New("network: queue label contains NUL")
	}
	l := Default()
	typ, err := l.DispatchQueue().SwiftType()
	if err != nil {
		return nil, err
	}
	if typ.Layout().Size != unsafe.Sizeof(uintptr(0)) {
		return nil, errors.New("network: unexpected DispatchQueue layout")
	}
	// Allocate the Swift storage first. The Swift destroy witness takes
	// responsibility for the +1 reference returned by dispatch_queue_create.
	v, err := l.lib.NewValue(typ, func(dst unsafe.Pointer) error {
		id := dispatch.QueueCreate(label).ID()
		if id == 0 {
			return errors.New("network: could not create dispatch queue")
		}
		*(*uintptr)(dst) = uintptr(id)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &DispatchQueue{lib: l, val: v}, nil
}

// Clone returns an owned reference to the same connection. Use it inside a
// new-connection handler to keep the connection after the callback returns.
// Cancel affects all references. Close releases only the caller's reference.
func (v *NWConnection) Clone() (*NWConnection, error) {
	if v == nil {
		return nil, swiftgo.ErrClosed
	}
	cp, err := v.val.Clone()
	if err != nil {
		return nil, err
	}
	return &NWConnection{lib: v.lib, val: cp}, nil
}

// CopyBytes returns a Go copy of received Foundation.Data. Call it before
// returning from a receive callback. A nil callback value means no data was
// delivered. A nil, zero or closed receiver returns [swiftgo.ErrClosed].
func (v *Data) CopyBytes() ([]byte, error) {
	if v == nil {
		return nil, swiftgo.ErrClosed
	}
	cp, err := v.val.Clone()
	if err != nil {
		return nil, err
	}
	data, err := foundation.Default().Data().AdoptSwiftValue(cp)
	if err != nil {
		cp.Close()
		return nil, err
	}
	defer data.Close()
	return data.CopyBytes()
}

// SendBytes submits one complete, idempotent message. It copies b before
// returning. A nil error reports submission only. Use a default message
// context for ordinary TCP writes or a final message to close the write side.
// The caller owns ctx. Do not use this method for non-idempotent operations.
func (v *NWConnection) SendBytes(b []byte, ctx *NWConnectionContentContext) error {
	if v == nil || v.val.Closed() || ctx == nil || ctx.val.Closed() {
		return swiftgo.ErrClosed
	}
	data, err := foundation.NewData(b)
	if err != nil {
		return err
	}
	defer data.Close()
	return v.Send(SwiftOptional[*foundation.Data]{Present: true, Value: data}, ctx, true, NWConnectionSendCompletionIdempotent)
}
