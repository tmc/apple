// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DtGCDAsyncSpecialPacket] class.
var (
	_DtGCDAsyncSpecialPacketClass     DtGCDAsyncSpecialPacketClass
	_DtGCDAsyncSpecialPacketClassOnce sync.Once
)

func getDtGCDAsyncSpecialPacketClass() DtGCDAsyncSpecialPacketClass {
	_DtGCDAsyncSpecialPacketClassOnce.Do(func() {
		_DtGCDAsyncSpecialPacketClass = DtGCDAsyncSpecialPacketClass{class: objc.GetClass("_DT_GCDAsyncSpecialPacket")}
	})
	return _DtGCDAsyncSpecialPacketClass
}

// GetDtGCDAsyncSpecialPacketClass returns the class object for _DT_GCDAsyncSpecialPacket.
func GetDtGCDAsyncSpecialPacketClass() DtGCDAsyncSpecialPacketClass {
	return getDtGCDAsyncSpecialPacketClass()
}

type DtGCDAsyncSpecialPacketClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DtGCDAsyncSpecialPacketClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DtGCDAsyncSpecialPacketClass) Alloc() DtGCDAsyncSpecialPacket {
	rv := objc.SendIfResponds[DtGCDAsyncSpecialPacket](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DtGCDAsyncSpecialPacket.InitWithTLSSettings]
type DtGCDAsyncSpecialPacket struct {
	objectivec.Object
}

// DtGCDAsyncSpecialPacketFromID constructs a [DtGCDAsyncSpecialPacket] from an objc.ID.
func DtGCDAsyncSpecialPacketFromID(id objc.ID) DtGCDAsyncSpecialPacket {
	return DtGCDAsyncSpecialPacket{objectivec.Object{ID: id}}
}

// Ensure DtGCDAsyncSpecialPacket implements IDtGCDAsyncSpecialPacket.
var _ IDtGCDAsyncSpecialPacket = DtGCDAsyncSpecialPacket{}

// An interface definition for the [DtGCDAsyncSpecialPacket] class.
//
// # Methods
//
//   - [IDtGCDAsyncSpecialPacket.InitWithTLSSettings]
type IDtGCDAsyncSpecialPacket interface {
	objectivec.IObject

	// Topic: Methods

	InitWithTLSSettings(tLSSettings objectivec.IObject) DtGCDAsyncSpecialPacket
}

// Init initializes the instance.
func (d DtGCDAsyncSpecialPacket) Init() DtGCDAsyncSpecialPacket {
	rv := objc.SendIfResponds[DtGCDAsyncSpecialPacket](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DtGCDAsyncSpecialPacket) Autorelease() DtGCDAsyncSpecialPacket {
	rv := objc.SendIfResponds[DtGCDAsyncSpecialPacket](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDtGCDAsyncSpecialPacket creates a new DtGCDAsyncSpecialPacket instance.
func NewDtGCDAsyncSpecialPacket() DtGCDAsyncSpecialPacket {
	class := getDtGCDAsyncSpecialPacketClass()
	rv := objc.SendIfResponds[DtGCDAsyncSpecialPacket](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDtGCDAsyncSpecialPacketWithTLSSettings(tLSSettings objectivec.IObject) DtGCDAsyncSpecialPacket {
	instance := getDtGCDAsyncSpecialPacketClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithTLSSettings:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DtGCDAsyncSpecialPacket{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithTLSSettings:"), tLSSettings)
	return DtGCDAsyncSpecialPacketFromID(rv)
}

func (d DtGCDAsyncSpecialPacket) InitWithTLSSettings(tLSSettings objectivec.IObject) DtGCDAsyncSpecialPacket {
	rv := objc.SendIfResponds[DtGCDAsyncSpecialPacket](d.ID, objc.Sel("initWithTLSSettings:"), tLSSettings)
	return rv
}
