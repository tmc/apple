// Code generated from Apple documentation. DO NOT EDIT.

package ganachetensorviewer

import (
	"unsafe"

	"github.com/tmc/apple/objc"
)

// GanacheBufferViewerValueNumberHandler is the signature for a completion handler block.
//
// Used by:
//   - [GanacheBufferViewerValueNumber.AsyncValueWithCompletion]
type GanacheBufferViewerValueNumberHandler = func(*unsafe.Pointer)

// VoidHandler is the signature for a completion handler block.
//
// Used by:
//   - [GanacheTensorViewerGanacheTensorViewerValue.AsyncValueWithCompletion]
type VoidHandler = func()

// NewVoidBlock wraps a Go [VoidHandler] as an Objective-C block.
// The caller must defer the returned cleanup function.
//
// Used by:
//   - [GanacheTensorViewerGanacheTensorViewerValue.AsyncValueWithCompletion]
func NewVoidBlock(handler VoidHandler) (objc.ID, func()) {
	if handler == nil {
		return 0, func() {}
	}
	block := objc.NewBlock(func(b objc.Block) {
		handler()
	})
	return objc.ID(block), func() { block.Release() }
}
