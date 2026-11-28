// Code generated from Apple documentation. DO NOT EDIT.

package gttimeline

import (
	"github.com/tmc/apple/objc"
)

// VoidHandler is the signature for a completion handler block.
//
// Used by:
//   - [GTTimelineGTTimelineLinePalette.InitTransform]
//   - [GTTimelineGTTimelineSquirclePalette.InitTransform]
//   - [GTTimelineGTTimelineSquirclePalette.InitWithNumberOfColorsGenerate]
//   - [GTTimelineGTTimelineUnemphasizedLinePalette.InitTransform]
type VoidHandler = func()

// NewVoidBlock wraps a Go [VoidHandler] as an Objective-C block.
// The caller must defer the returned cleanup function.
//
// Used by:
//   - [GTTimelineGTTimelineLinePalette.InitTransform]
//   - [GTTimelineGTTimelineSquirclePalette.InitTransform]
//   - [GTTimelineGTTimelineSquirclePalette.InitWithNumberOfColorsGenerate]
//   - [GTTimelineGTTimelineUnemphasizedLinePalette.InitTransform]
func NewVoidBlock(handler VoidHandler) (objc.ID, func()) {
	if handler == nil {
		return 0, func() {}
	}
	block := objc.NewBlock(func(b objc.Block) {
		handler()
	})
	return objc.ID(block), func() { block.Release() }
}
