// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DtGCDAsyncReadPacket] class.
var (
	_DtGCDAsyncReadPacketClass     DtGCDAsyncReadPacketClass
	_DtGCDAsyncReadPacketClassOnce sync.Once
)

func getDtGCDAsyncReadPacketClass() DtGCDAsyncReadPacketClass {
	_DtGCDAsyncReadPacketClassOnce.Do(func() {
		_DtGCDAsyncReadPacketClass = DtGCDAsyncReadPacketClass{class: objc.GetClass("_DT_GCDAsyncReadPacket")}
	})
	return _DtGCDAsyncReadPacketClass
}

// GetDtGCDAsyncReadPacketClass returns the class object for _DT_GCDAsyncReadPacket.
func GetDtGCDAsyncReadPacketClass() DtGCDAsyncReadPacketClass {
	return getDtGCDAsyncReadPacketClass()
}

type DtGCDAsyncReadPacketClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DtGCDAsyncReadPacketClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DtGCDAsyncReadPacketClass) Alloc() DtGCDAsyncReadPacket {
	rv := objc.SendIfResponds[DtGCDAsyncReadPacket](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DtGCDAsyncReadPacket.EnsureCapacityForAdditionalDataOfLength]
//   - [DtGCDAsyncReadPacket.OptimalReadLengthWithDefaultShouldPreBuffer]
//   - [DtGCDAsyncReadPacket.ReadLengthForNonTermWithHint]
//   - [DtGCDAsyncReadPacket.ReadLengthForTermWithHintShouldPreBuffer]
//   - [DtGCDAsyncReadPacket.ReadLengthForTermWithPreBufferFound]
//   - [DtGCDAsyncReadPacket.SearchForTermAfterPreBuffering]
//   - [DtGCDAsyncReadPacket.InitWithDataStartOffsetMaxLengthTimeoutReadLengthTerminatorTag]
type DtGCDAsyncReadPacket struct {
	objectivec.Object
}

// DtGCDAsyncReadPacketFromID constructs a [DtGCDAsyncReadPacket] from an objc.ID.
func DtGCDAsyncReadPacketFromID(id objc.ID) DtGCDAsyncReadPacket {
	return DtGCDAsyncReadPacket{objectivec.Object{ID: id}}
}

// Ensure DtGCDAsyncReadPacket implements IDtGCDAsyncReadPacket.
var _ IDtGCDAsyncReadPacket = DtGCDAsyncReadPacket{}

// An interface definition for the [DtGCDAsyncReadPacket] class.
//
// # Methods
//
//   - [IDtGCDAsyncReadPacket.EnsureCapacityForAdditionalDataOfLength]
//   - [IDtGCDAsyncReadPacket.OptimalReadLengthWithDefaultShouldPreBuffer]
//   - [IDtGCDAsyncReadPacket.ReadLengthForNonTermWithHint]
//   - [IDtGCDAsyncReadPacket.ReadLengthForTermWithHintShouldPreBuffer]
//   - [IDtGCDAsyncReadPacket.ReadLengthForTermWithPreBufferFound]
//   - [IDtGCDAsyncReadPacket.SearchForTermAfterPreBuffering]
//   - [IDtGCDAsyncReadPacket.InitWithDataStartOffsetMaxLengthTimeoutReadLengthTerminatorTag]
type IDtGCDAsyncReadPacket interface {
	objectivec.IObject

	// Topic: Methods

	EnsureCapacityForAdditionalDataOfLength(length uint64)
	OptimalReadLengthWithDefaultShouldPreBuffer(default_ uint64, buffer *bool) uint64
	ReadLengthForNonTermWithHint(hint uint64) uint64
	ReadLengthForTermWithHintShouldPreBuffer(hint uint64, buffer *bool) uint64
	ReadLengthForTermWithPreBufferFound(buffer objectivec.IObject, found *bool) uint64
	SearchForTermAfterPreBuffering(buffering int64) int64
	InitWithDataStartOffsetMaxLengthTimeoutReadLengthTerminatorTag(data objectivec.IObject, offset uint64, length uint64, timeout float64, length2 uint64, terminator objectivec.IObject, tag int64) DtGCDAsyncReadPacket
}

// Init initializes the instance.
func (d DtGCDAsyncReadPacket) Init() DtGCDAsyncReadPacket {
	rv := objc.SendIfResponds[DtGCDAsyncReadPacket](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DtGCDAsyncReadPacket) Autorelease() DtGCDAsyncReadPacket {
	rv := objc.SendIfResponds[DtGCDAsyncReadPacket](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDtGCDAsyncReadPacket creates a new DtGCDAsyncReadPacket instance.
func NewDtGCDAsyncReadPacket() DtGCDAsyncReadPacket {
	class := getDtGCDAsyncReadPacketClass()
	rv := objc.SendIfResponds[DtGCDAsyncReadPacket](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDtGCDAsyncReadPacketWithDataStartOffsetMaxLengthTimeoutReadLengthTerminatorTag(data objectivec.IObject, offset uint64, length uint64, timeout float64, length2 uint64, terminator objectivec.IObject, tag int64) DtGCDAsyncReadPacket {
	instance := getDtGCDAsyncReadPacketClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithData:startOffset:maxLength:timeout:readLength:terminator:tag:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DtGCDAsyncReadPacket{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithData:startOffset:maxLength:timeout:readLength:terminator:tag:"), data, offset, length, timeout, length2, terminator, tag)
	return DtGCDAsyncReadPacketFromID(rv)
}

func (d DtGCDAsyncReadPacket) EnsureCapacityForAdditionalDataOfLength(length uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("ensureCapacityForAdditionalDataOfLength:"), length)
}
func (d DtGCDAsyncReadPacket) OptimalReadLengthWithDefaultShouldPreBuffer(default_ uint64, buffer *bool) uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("optimalReadLengthWithDefault:shouldPreBuffer:"), default_, buffer)
	return rv
}
func (d DtGCDAsyncReadPacket) ReadLengthForNonTermWithHint(hint uint64) uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("readLengthForNonTermWithHint:"), hint)
	return rv
}
func (d DtGCDAsyncReadPacket) ReadLengthForTermWithHintShouldPreBuffer(hint uint64, buffer *bool) uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("readLengthForTermWithHint:shouldPreBuffer:"), hint, buffer)
	return rv
}
func (d DtGCDAsyncReadPacket) ReadLengthForTermWithPreBufferFound(buffer objectivec.IObject, found *bool) uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("readLengthForTermWithPreBuffer:found:"), buffer, found)
	return rv
}
func (d DtGCDAsyncReadPacket) SearchForTermAfterPreBuffering(buffering int64) int64 {
	rv := objc.SendIfResponds[int64](d.ID, objc.Sel("searchForTermAfterPreBuffering:"), buffering)
	return rv
}
func (d DtGCDAsyncReadPacket) InitWithDataStartOffsetMaxLengthTimeoutReadLengthTerminatorTag(data objectivec.IObject, offset uint64, length uint64, timeout float64, length2 uint64, terminator objectivec.IObject, tag int64) DtGCDAsyncReadPacket {
	rv := objc.SendIfResponds[DtGCDAsyncReadPacket](d.ID, objc.Sel("initWithData:startOffset:maxLength:timeout:readLength:terminator:tag:"), data, offset, length, timeout, length2, terminator, tag)
	return rv
}
