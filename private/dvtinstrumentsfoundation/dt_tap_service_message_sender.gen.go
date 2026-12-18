// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTTapServiceMessageSender] class.
var (
	_DTTapServiceMessageSenderClass     DTTapServiceMessageSenderClass
	_DTTapServiceMessageSenderClassOnce sync.Once
)

func getDTTapServiceMessageSenderClass() DTTapServiceMessageSenderClass {
	_DTTapServiceMessageSenderClassOnce.Do(func() {
		_DTTapServiceMessageSenderClass = DTTapServiceMessageSenderClass{class: objc.GetClass("DTTapServiceMessageSender")}
	})
	return _DTTapServiceMessageSenderClass
}

// GetDTTapServiceMessageSenderClass returns the class object for DTTapServiceMessageSender.
func GetDTTapServiceMessageSenderClass() DTTapServiceMessageSenderClass {
	return getDTTapServiceMessageSenderClass()
}

type DTTapServiceMessageSenderClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTTapServiceMessageSenderClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTTapServiceMessageSenderClass) Alloc() DTTapServiceMessageSender {
	rv := objc.SendIfResponds[DTTapServiceMessageSender](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DTTapServiceMessageSender.Channel]
//   - [DTTapServiceMessageSender.SendBarrierMessage]
//   - [DTTapServiceMessageSender.SendMessage]
//   - [DTTapServiceMessageSender.InitWithChannel]
type DTTapServiceMessageSender struct {
	objectivec.Object
}

// DTTapServiceMessageSenderFromID constructs a [DTTapServiceMessageSender] from an objc.ID.
func DTTapServiceMessageSenderFromID(id objc.ID) DTTapServiceMessageSender {
	return DTTapServiceMessageSender{objectivec.Object{ID: id}}
}

// Ensure DTTapServiceMessageSender implements IDTTapServiceMessageSender.
var _ IDTTapServiceMessageSender = DTTapServiceMessageSender{}

// An interface definition for the [DTTapServiceMessageSender] class.
//
// # Methods
//
//   - [IDTTapServiceMessageSender.Channel]
//   - [IDTTapServiceMessageSender.SendBarrierMessage]
//   - [IDTTapServiceMessageSender.SendMessage]
//   - [IDTTapServiceMessageSender.InitWithChannel]
type IDTTapServiceMessageSender interface {
	objectivec.IObject

	// Topic: Methods

	Channel() unsafe.Pointer
	SendBarrierMessage()
	SendMessage(message objectivec.IObject)
	InitWithChannel(channel objectivec.IObject) DTTapServiceMessageSender
}

// Init initializes the instance.
func (d DTTapServiceMessageSender) Init() DTTapServiceMessageSender {
	rv := objc.SendIfResponds[DTTapServiceMessageSender](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTTapServiceMessageSender) Autorelease() DTTapServiceMessageSender {
	rv := objc.SendIfResponds[DTTapServiceMessageSender](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTTapServiceMessageSender creates a new DTTapServiceMessageSender instance.
func NewDTTapServiceMessageSender() DTTapServiceMessageSender {
	class := getDTTapServiceMessageSenderClass()
	rv := objc.SendIfResponds[DTTapServiceMessageSender](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDTTapServiceMessageSenderWithChannel(channel objectivec.IObject) DTTapServiceMessageSender {
	instance := getDTTapServiceMessageSenderClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithChannel:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DTTapServiceMessageSender{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithChannel:"), channel)
	return DTTapServiceMessageSenderFromID(rv)
}

func (d DTTapServiceMessageSender) SendBarrierMessage() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("sendBarrierMessage"))
}
func (d DTTapServiceMessageSender) SendMessage(message objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("sendMessage:"), message)
}
func (d DTTapServiceMessageSender) InitWithChannel(channel objectivec.IObject) DTTapServiceMessageSender {
	rv := objc.SendIfResponds[DTTapServiceMessageSender](d.ID, objc.Sel("initWithChannel:"), channel)
	return rv
}

func (d DTTapServiceMessageSender) Channel() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("channel"))
	return rv
}
