// Code generated from Apple documentation. DO NOT EDIT.

package signpostcollection

import (
	"github.com/tmc/apple/objc"
)

// VoidHandler is the signature for a completion handler block.
//
// Used by:
//   - [SignpostSupportObjectSerializer.SetSerializedLogMessageBlock]
//   - [SignpostSupportObjectSerializer.SetSerializedSignpostEventBlock]
type VoidHandler = func()

// NewVoidBlock wraps a Go [VoidHandler] as an Objective-C block.
// The caller must defer the returned cleanup function.
//
// Used by:
//   - [SignpostSupportObjectSerializer.SetSerializedLogMessageBlock]
//   - [SignpostSupportObjectSerializer.SetSerializedSignpostEventBlock]
func NewVoidBlock(handler VoidHandler) (objc.ID, func()) {
	if handler == nil {
		return 0, func() {}
	}
	block := objc.NewBlock(func(b objc.Block) {
		handler()
	})
	return objc.ID(block), func() { block.Release() }
}
