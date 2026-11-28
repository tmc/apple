// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// MTLIOHandleSPI protocol.
type MTLIOHandleSPI interface {
	objectivec.IObject

	// DecompressSizeOffsetStagingBufferStagingBufferSize protocol.
	DecompressSizeOffsetStagingBufferStagingBufferSize(decompress unsafe.Pointer, size uint64, offset uint64, buffer unsafe.Pointer, size2 uint64) int64

	// GetHandleOffsetOffset protocol.
	GetHandleOffsetOffset(offset uint64, offset2 uint64) uint64

	// GlobalTraceObjectID protocol.
	GlobalTraceObjectID() uint64

	// ReadSizeOffsetStagingBufferStagingBufferSize protocol.
	ReadSizeOffsetStagingBufferStagingBufferSize(read unsafe.Pointer, size uint64, offset uint64, buffer unsafe.Pointer, size2 uint64) int64

	// ReadSizeOffsetStagingBufferStagingBufferSizeNeedsDecompress protocol.
	ReadSizeOffsetStagingBufferStagingBufferSizeNeedsDecompress(read unsafe.Pointer, size uint64, offset uint64, buffer unsafe.Pointer, size2 uint64, decompress *bool) int64

	// ReadIntoStagingBufferOffsetStagingBufferStagingBufferSize protocol.
	ReadIntoStagingBufferOffsetStagingBufferStagingBufferSize(buffer uint64, offset uint64, buffer2 unsafe.Pointer, size uint64) unsafe.Pointer

	// ReadIntoStagingBufferOffsetStagingBufferStagingBufferSizeNeedsDecompress protocol.
	ReadIntoStagingBufferOffsetStagingBufferStagingBufferSizeNeedsDecompress(buffer uint64, offset uint64, buffer2 unsafe.Pointer, size uint64, decompress *bool) unsafe.Pointer

	// StagingBufferSizeOffset protocol.
	StagingBufferSizeOffset(size uint64, offset uint64) uint64

	// VnioID protocol.
	VnioID() uint32
}

// MTLIOHandleSPIObject wraps an existing Objective-C object that conforms to the MTLIOHandleSPI protocol.
type MTLIOHandleSPIObject struct {
	objectivec.Object
}

func (o MTLIOHandleSPIObject) BaseObject() objectivec.Object {
	return o.Object
}

// MTLIOHandleSPIObjectFromID constructs a [MTLIOHandleSPIObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func MTLIOHandleSPIObjectFromID(id objc.ID) MTLIOHandleSPIObject {
	return MTLIOHandleSPIObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o MTLIOHandleSPIObject) DecompressSizeOffsetStagingBufferStagingBufferSize(decompress unsafe.Pointer, size uint64, offset uint64, buffer unsafe.Pointer, size2 uint64) int64 {
	rv := objc.SendIfResponds[int64](o.ID, objc.Sel("decompress:size:offset:stagingBuffer:stagingBufferSize:"), decompress, size, offset, buffer, size2)
	return rv
}
func (o MTLIOHandleSPIObject) GetHandleOffsetOffset(offset uint64, offset2 uint64) uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("getHandleOffset:offset:"), offset, offset2)
	return rv
}
func (o MTLIOHandleSPIObject) GlobalTraceObjectID() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("globalTraceObjectID"))
	return rv
}
func (o MTLIOHandleSPIObject) ReadSizeOffsetStagingBufferStagingBufferSize(read unsafe.Pointer, size uint64, offset uint64, buffer unsafe.Pointer, size2 uint64) int64 {
	rv := objc.SendIfResponds[int64](o.ID, objc.Sel("read:size:offset:stagingBuffer:stagingBufferSize:"), read, size, offset, buffer, size2)
	return rv
}
func (o MTLIOHandleSPIObject) ReadSizeOffsetStagingBufferStagingBufferSizeNeedsDecompress(read unsafe.Pointer, size uint64, offset uint64, buffer unsafe.Pointer, size2 uint64, decompress *bool) int64 {
	rv := objc.SendIfResponds[int64](o.ID, objc.Sel("read:size:offset:stagingBuffer:stagingBufferSize:needsDecompress:"), read, size, offset, buffer, size2, decompress)
	return rv
}
func (o MTLIOHandleSPIObject) ReadIntoStagingBufferOffsetStagingBufferStagingBufferSize(buffer uint64, offset uint64, buffer2 unsafe.Pointer, size uint64) unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](o.ID, objc.Sel("readIntoStagingBuffer:offset:stagingBuffer:stagingBufferSize:"), buffer, offset, buffer2, size)
	return rv
}
func (o MTLIOHandleSPIObject) ReadIntoStagingBufferOffsetStagingBufferStagingBufferSizeNeedsDecompress(buffer uint64, offset uint64, buffer2 unsafe.Pointer, size uint64, decompress *bool) unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](o.ID, objc.Sel("readIntoStagingBuffer:offset:stagingBuffer:stagingBufferSize:needsDecompress:"), buffer, offset, buffer2, size, decompress)
	return rv
}
func (o MTLIOHandleSPIObject) StagingBufferSizeOffset(size uint64, offset uint64) uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("stagingBufferSize:offset:"), size, offset)
	return rv
}
func (o MTLIOHandleSPIObject) VnioID() uint32 {
	rv := objc.SendIfResponds[uint32](o.ID, objc.Sel("vnioID"))
	return rv
}
