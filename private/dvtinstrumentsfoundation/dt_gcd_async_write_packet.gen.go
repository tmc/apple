// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DtGCDAsyncWritePacket] class.
var (
	_DtGCDAsyncWritePacketClass     DtGCDAsyncWritePacketClass
	_DtGCDAsyncWritePacketClassOnce sync.Once
)

func getDtGCDAsyncWritePacketClass() DtGCDAsyncWritePacketClass {
	_DtGCDAsyncWritePacketClassOnce.Do(func() {
		_DtGCDAsyncWritePacketClass = DtGCDAsyncWritePacketClass{class: objc.GetClass("_DT_GCDAsyncWritePacket")}
	})
	return _DtGCDAsyncWritePacketClass
}

// GetDtGCDAsyncWritePacketClass returns the class object for _DT_GCDAsyncWritePacket.
func GetDtGCDAsyncWritePacketClass() DtGCDAsyncWritePacketClass {
	return getDtGCDAsyncWritePacketClass()
}

type DtGCDAsyncWritePacketClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DtGCDAsyncWritePacketClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DtGCDAsyncWritePacketClass) Alloc() DtGCDAsyncWritePacket {
	rv := objc.SendIfResponds[DtGCDAsyncWritePacket](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DtGCDAsyncWritePacket.InitWithDataTimeoutTag]
type DtGCDAsyncWritePacket struct {
	objectivec.Object
}

// DtGCDAsyncWritePacketFromID constructs a [DtGCDAsyncWritePacket] from an objc.ID.
func DtGCDAsyncWritePacketFromID(id objc.ID) DtGCDAsyncWritePacket {
	return DtGCDAsyncWritePacket{objectivec.Object{ID: id}}
}

// Ensure DtGCDAsyncWritePacket implements IDtGCDAsyncWritePacket.
var _ IDtGCDAsyncWritePacket = DtGCDAsyncWritePacket{}

// An interface definition for the [DtGCDAsyncWritePacket] class.
//
// # Methods
//
//   - [IDtGCDAsyncWritePacket.InitWithDataTimeoutTag]
type IDtGCDAsyncWritePacket interface {
	objectivec.IObject

	// Topic: Methods

	InitWithDataTimeoutTag(data objectivec.IObject, timeout float64, tag int64) DtGCDAsyncWritePacket
}

// Init initializes the instance.
func (d DtGCDAsyncWritePacket) Init() DtGCDAsyncWritePacket {
	rv := objc.SendIfResponds[DtGCDAsyncWritePacket](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DtGCDAsyncWritePacket) Autorelease() DtGCDAsyncWritePacket {
	rv := objc.SendIfResponds[DtGCDAsyncWritePacket](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDtGCDAsyncWritePacket creates a new DtGCDAsyncWritePacket instance.
func NewDtGCDAsyncWritePacket() DtGCDAsyncWritePacket {
	class := getDtGCDAsyncWritePacketClass()
	rv := objc.SendIfResponds[DtGCDAsyncWritePacket](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDtGCDAsyncWritePacketWithDataTimeoutTag(data objectivec.IObject, timeout float64, tag int64) DtGCDAsyncWritePacket {
	instance := getDtGCDAsyncWritePacketClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithData:timeout:tag:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DtGCDAsyncWritePacket{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithData:timeout:tag:"), data, timeout, tag)
	return DtGCDAsyncWritePacketFromID(rv)
}

func (d DtGCDAsyncWritePacket) InitWithDataTimeoutTag(data objectivec.IObject, timeout float64, tag int64) DtGCDAsyncWritePacket {
	rv := objc.SendIfResponds[DtGCDAsyncWritePacket](d.ID, objc.Sel("initWithData:timeout:tag:"), data, timeout, tag)
	return rv
}
