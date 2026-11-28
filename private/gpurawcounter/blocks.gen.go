// Code generated from Apple documentation. DO NOT EDIT.

package gpurawcounter

import (
	"github.com/tmc/apple/objc"
)

// Uint64Uint64Uint64Handler handles completion with primitive and object results.
//
// Used by:
//   - [GPURawCounterSource.PollCountersAtBufferIndexWithBlockError]
//   - [GPURawCounterSource.PollCountersAtBufferIndexWithBlock]
type Uint64Uint64Uint64Handler = func(*uint64, uint64, uint64)

// NewUint64Uint64Uint64Block wraps a Go [Uint64Uint64Uint64Handler] as an Objective-C block.
// The caller must defer the returned cleanup function.
//
// Used by:
//   - [GPURawCounterSource.PollCountersAtBufferIndexWithBlockError]
//   - [GPURawCounterSource.PollCountersAtBufferIndexWithBlock]
func NewUint64Uint64Uint64Block(handler Uint64Uint64Uint64Handler) (objc.ID, func()) {
	if handler == nil {
		return 0, func() {}
	}
	block := objc.NewBlock(func(b objc.Block, primitive *uint64, extra0 uint64, extra1 uint64) {
		handler(primitive, extra0, extra1)
	})
	return objc.ID(block), func() { block.Release() }
}

// VoidHandler is the signature for a completion handler block.
//
// Used by:
//   - [GPURawCounterSource.PollCountersAtBufferIndexWithBlockError]
//   - [GPURawCounterSource.PollCountersAtBufferIndexWithBlock]
type VoidHandler = func()

// NewVoidBlock wraps a Go [VoidHandler] as an Objective-C block.
// The caller must defer the returned cleanup function.
//
// Used by:
//   - [GPURawCounterSource.PollCountersAtBufferIndexWithBlockError]
//   - [GPURawCounterSource.PollCountersAtBufferIndexWithBlock]
func NewVoidBlock(handler VoidHandler) (objc.ID, func()) {
	if handler == nil {
		return 0, func() {}
	}
	block := objc.NewBlock(func(b objc.Block) {
		handler()
	})
	return objc.ID(block), func() { block.Release() }
}
