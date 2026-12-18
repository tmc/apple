// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTTapHeartbeatMessage] class.
var (
	_DTTapHeartbeatMessageClass     DTTapHeartbeatMessageClass
	_DTTapHeartbeatMessageClassOnce sync.Once
)

func getDTTapHeartbeatMessageClass() DTTapHeartbeatMessageClass {
	_DTTapHeartbeatMessageClassOnce.Do(func() {
		_DTTapHeartbeatMessageClass = DTTapHeartbeatMessageClass{class: objc.GetClass("DTTapHeartbeatMessage")}
	})
	return _DTTapHeartbeatMessageClass
}

// GetDTTapHeartbeatMessageClass returns the class object for DTTapHeartbeatMessage.
func GetDTTapHeartbeatMessageClass() DTTapHeartbeatMessageClass {
	return getDTTapHeartbeatMessageClass()
}

type DTTapHeartbeatMessageClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTTapHeartbeatMessageClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTTapHeartbeatMessageClass) Alloc() DTTapHeartbeatMessage {
	rv := objc.SendIfResponds[DTTapHeartbeatMessage](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DTTapHeartbeatMessage.HeartbeatTime]
//   - [DTTapHeartbeatMessage.SetHeartbeatTime]
type DTTapHeartbeatMessage struct {
	DTTapMessage
}

// DTTapHeartbeatMessageFromID constructs a [DTTapHeartbeatMessage] from an objc.ID.
func DTTapHeartbeatMessageFromID(id objc.ID) DTTapHeartbeatMessage {
	return DTTapHeartbeatMessage{DTTapMessage: DTTapMessageFromID(id)}
}

// Ensure DTTapHeartbeatMessage implements IDTTapHeartbeatMessage.
var _ IDTTapHeartbeatMessage = DTTapHeartbeatMessage{}

// An interface definition for the [DTTapHeartbeatMessage] class.
//
// # Methods
//
//   - [IDTTapHeartbeatMessage.HeartbeatTime]
//   - [IDTTapHeartbeatMessage.SetHeartbeatTime]
type IDTTapHeartbeatMessage interface {
	IDTTapMessage

	// Topic: Methods

	HeartbeatTime() uint64
	SetHeartbeatTime(value uint64)
}

// Init initializes the instance.
func (d DTTapHeartbeatMessage) Init() DTTapHeartbeatMessage {
	rv := objc.SendIfResponds[DTTapHeartbeatMessage](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTTapHeartbeatMessage) Autorelease() DTTapHeartbeatMessage {
	rv := objc.SendIfResponds[DTTapHeartbeatMessage](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTTapHeartbeatMessage creates a new DTTapHeartbeatMessage instance.
func NewDTTapHeartbeatMessage() DTTapHeartbeatMessage {
	class := getDTTapHeartbeatMessageClass()
	rv := objc.SendIfResponds[DTTapHeartbeatMessage](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDTTapHeartbeatMessageAsKind(kind int32) DTTapHeartbeatMessage {
	instance := getDTTapHeartbeatMessageClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initAsKind:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DTTapHeartbeatMessage{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initAsKind:"), kind)
	return DTTapHeartbeatMessageFromID(rv)
}

func NewDTTapHeartbeatMessageWithCoder(coder objectivec.IObject) DTTapHeartbeatMessage {
	instance := getDTTapHeartbeatMessageClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DTTapHeartbeatMessage{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return DTTapHeartbeatMessageFromID(rv)
}

func (d DTTapHeartbeatMessage) HeartbeatTime() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("heartbeatTime"))
	return rv
}
func (d DTTapHeartbeatMessage) SetHeartbeatTime(value uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setHeartbeatTime:"), value)
}
