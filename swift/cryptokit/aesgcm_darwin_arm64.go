//go:build darwin && arm64

package cryptokit

import (
	"errors"
	"unsafe"

	"github.com/tmc/apple/swift/foundation"
	"github.com/tmc/swiftgo"
)

// NewAESGCMNonceChecked creates a random 12-byte nonce and reports any
// error from this call. Use a fresh nonce for each message sealed with
// the same key. Call Close on the nonce when done.
func NewAESGCMNonceChecked() (*AESGCMNonce, error) {
	return Default().newAESGCMNonce()
}

func (l *Library) newAESGCMNonce() (*AESGCMNonce, error) {
	if err := l.ready(); err != nil {
		return nil, err
	}
	value, err := l.lib.CallIndirectValue(planAESGCMNonceTypeNew, "$s9CryptoKit3AESO3GCMO5NonceVMa")
	if err != nil {
		return nil, err
	}
	return &AESGCMNonce{lib: l, val: value}, nil
}

// ErrNoCombined means a sealed box has no combined representation.
// CryptoKit only provides one for a 12-byte nonce.
var ErrNoCombined = errors.New("cryptokit: no combined AES-GCM representation")

// CombinedChecked returns the nonce, ciphertext and authentication tag as
// a single owned Data value. Call Close on the result when done.
// It returns [ErrNoCombined] for an absent Swift optional and
// [swiftgo.ErrClosed] for a nil, zero or closed box.
func (v *AESGCMSealedBox) CombinedChecked() (*foundation.Data, error) {
	if v == nil || v.val.Closed() {
		return nil, swiftgo.ErrClosed
	}
	bp, err := v.lib.bind(planAESGCMSealedBoxCombined)
	if err != nil {
		return nil, err
	}
	data := foundation.Default().Data()
	elem, err := data.SwiftType()
	if err != nil {
		return nil, err
	}
	rt, err := v.lib.lib.Runtime()
	if err != nil {
		return nil, err
	}
	optional, err := rt.OptionalType(elem)
	if err != nil {
		return nil, err
	}
	// The generated getter returns Optional<Data> in two integer registers.
	// Check its layout before transferring those words to SwiftGo.
	type result [2]uintptr
	layout := optional.Layout()
	if layout.Size != unsafe.Sizeof(result{}) || layout.Alignment != unsafe.Alignof(result{}) || !layout.BitwiseTakable {
		return nil, errors.New("cryptokit: unsupported Optional<Data> layout")
	}
	value, ok, err := v.lib.lib.NewOptionalValue(elem, func(dst unsafe.Pointer) error {
		r, err := bp.ExecuteOn(v.val, 0, nil)
		if err != nil {
			return err
		}
		*(*result)(dst) = result{r.R1, r.R2}
		return nil
	})
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, ErrNoCombined
	}
	out, err := data.AdoptSwiftValue(value)
	if err != nil {
		_ = value.Close()
		return nil, err
	}
	return out, nil
}
