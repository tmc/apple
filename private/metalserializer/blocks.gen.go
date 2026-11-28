// Code generated from Apple documentation. DO NOT EDIT.

package metalserializer

import (
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
)

// MTLCommandBufferExceptionHandler is the signature for a completion handler block.
//
// Used by:
//   - [MTLDeserializer.SubmitCommandSegmentsLengthsCountSubmissionCompletedCommandBufferCompletedCommandQueueRef]
type MTLCommandBufferExceptionHandler = func(*unsafe.Pointer, *foundation.NSException)

// MTLRenderCommandEncoderSPIUint64Handler is the signature for a completion handler block.
//
// Used by:
//   - [MTLRenderCommandEncoderSPI.AddSplitHandler]
type MTLRenderCommandEncoderSPIUint64Handler = func(*unsafe.Pointer, uint64)

// Uint32Handler handles completion with a primitive value.
//
// Used by:
//   - [MTLDeserializer.NotifyListenerForEventWithSerializedDataSerializedDataSizeBlockAllocator]
type Uint32Handler = func(uint32)

// NewUint32Block wraps a Go [Uint32Handler] as an Objective-C block.
// The caller must defer the returned cleanup function.
//
// Used by:
//   - [MTLDeserializer.NotifyListenerForEventWithSerializedDataSerializedDataSizeBlockAllocator]
func NewUint32Block(handler Uint32Handler) (objc.ID, func()) {
	if handler == nil {
		return 0, func() {}
	}
	block := objc.NewBlock(func(b objc.Block, primitiveVal uint32) {
		handler(primitiveVal)
	})
	return objc.ID(block), func() { block.Release() }
}

// VoidHandler is the signature for a completion handler block.
//
// Used by:
//   - [MTLDeserializer.NotifyListenerForEventWithSerializedDataSerializedDataSizeBlockAllocator]
//   - [MTLDeserializer.SubmitCommandSegmentsLengthsCountSubmissionCompletedCommandBufferCompletedCommandQueueRef]
//   - [MTLSerializerRenderCommandEncoder.AddSplitHandler]
type VoidHandler = func()

// NewVoidBlock wraps a Go [VoidHandler] as an Objective-C block.
// The caller must defer the returned cleanup function.
//
// Used by:
//   - [MTLDeserializer.NotifyListenerForEventWithSerializedDataSerializedDataSizeBlockAllocator]
//   - [MTLDeserializer.SubmitCommandSegmentsLengthsCountSubmissionCompletedCommandBufferCompletedCommandQueueRef]
//   - [MTLSerializerRenderCommandEncoder.AddSplitHandler]
func NewVoidBlock(handler VoidHandler) (objc.ID, func()) {
	if handler == nil {
		return 0, func() {}
	}
	block := objc.NewBlock(func(b objc.Block) {
		handler()
	})
	return objc.ID(block), func() { block.Release() }
}
