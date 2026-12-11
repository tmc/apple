//go:build darwin

package coremedia_test

import (
	"testing"
	"unsafe"

	"github.com/tmc/apple/coremedia"
)

func TestCallbackSignaturesAndBlockCreation(t *testing.T) {
	var _ func(coremedia.CMBufferQueueRef, func(coremedia.CMBufferRef, unsafe.Pointer) int32, uintptr) int32 = coremedia.CMBufferQueueCallForEachBuffer
	var _ func(coremedia.CMBufferQueueRef, func(coremedia.CMBufferRef, unsafe.Pointer), uintptr) int32 = coremedia.CMBufferQueueResetWithCallback
	var _ func(coremedia.CMSampleBufferRef, func(uintptr, coremedia.CMItemCount) int32) int32 = coremedia.CMSampleBufferCallBlockForEachSample
	var _ func(coremedia.CMSampleBufferRef, func(coremedia.CMSampleBufferRef, coremedia.CMItemCount, unsafe.Pointer) int32, uintptr) int32 = coremedia.CMSampleBufferCallForEachSample

	blk, cleanup := coremedia.NewCMBufferGetBooleanHandlerBlock(func(unsafe.Pointer) byte { return 1 })
	if blk == 0 {
		t.Fatal("NewCMBufferGetBooleanHandlerBlock returned 0")
	}
	cleanup()
}
