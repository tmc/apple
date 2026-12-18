// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTTapMessage] class.
var (
	_DTTapMessageClass     DTTapMessageClass
	_DTTapMessageClassOnce sync.Once
)

func getDTTapMessageClass() DTTapMessageClass {
	_DTTapMessageClassOnce.Do(func() {
		_DTTapMessageClass = DTTapMessageClass{class: objc.GetClass("DTTapMessage")}
	})
	return _DTTapMessageClass
}

// GetDTTapMessageClass returns the class object for DTTapMessage.
func GetDTTapMessageClass() DTTapMessageClass {
	return getDTTapMessageClass()
}

type DTTapMessageClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTTapMessageClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTTapMessageClass) Alloc() DTTapMessage {
	rv := objc.SendIfResponds[DTTapMessage](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DTTapMessage.EncodeWithCoder]
//   - [DTTapMessage.Kind]
//   - [DTTapMessage.SetKind]
//   - [DTTapMessage.Plist]
//   - [DTTapMessage.InitAsKind]
//   - [DTTapMessage.InitWithCoder]
type DTTapMessage struct {
	objectivec.Object
}

// DTTapMessageFromID constructs a [DTTapMessage] from an objc.ID.
func DTTapMessageFromID(id objc.ID) DTTapMessage {
	return DTTapMessage{objectivec.Object{ID: id}}
}

// Ensure DTTapMessage implements IDTTapMessage.
var _ IDTTapMessage = DTTapMessage{}

// An interface definition for the [DTTapMessage] class.
//
// # Methods
//
//   - [IDTTapMessage.EncodeWithCoder]
//   - [IDTTapMessage.Kind]
//   - [IDTTapMessage.SetKind]
//   - [IDTTapMessage.Plist]
//   - [IDTTapMessage.InitAsKind]
//   - [IDTTapMessage.InitWithCoder]
type IDTTapMessage interface {
	objectivec.IObject

	// Topic: Methods

	EncodeWithCoder(coder foundation.INSCoder)
	Kind() int32
	SetKind(value int32)
	Plist() objectivec.IObject
	InitAsKind(kind int32) DTTapMessage
	InitWithCoder(coder foundation.INSCoder) DTTapMessage
}

// Init initializes the instance.
func (d DTTapMessage) Init() DTTapMessage {
	rv := objc.SendIfResponds[DTTapMessage](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTTapMessage) Autorelease() DTTapMessage {
	rv := objc.SendIfResponds[DTTapMessage](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTTapMessage creates a new DTTapMessage instance.
func NewDTTapMessage() DTTapMessage {
	class := getDTTapMessageClass()
	rv := objc.SendIfResponds[DTTapMessage](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDTTapMessageAsKind(kind int32) DTTapMessage {
	instance := getDTTapMessageClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initAsKind:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DTTapMessage{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initAsKind:"), kind)
	return DTTapMessageFromID(rv)
}

func NewDTTapMessageWithCoder(coder objectivec.IObject) DTTapMessage {
	instance := getDTTapMessageClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DTTapMessage{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return DTTapMessageFromID(rv)
}

func (d DTTapMessage) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (d DTTapMessage) Plist() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("plist"))
	return objectivec.Object{ID: rv}
}
func (d DTTapMessage) InitAsKind(kind int32) DTTapMessage {
	rv := objc.SendIfResponds[DTTapMessage](d.ID, objc.Sel("initAsKind:"), kind)
	return rv
}
func (d DTTapMessage) InitWithCoder(coder foundation.INSCoder) DTTapMessage {
	rv := objc.SendIfResponds[DTTapMessage](d.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}

func (_DTTapMessageClass DTTapMessageClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_DTTapMessageClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

func (d DTTapMessage) Kind() int32 {
	rv := objc.SendIfResponds[int32](d.ID, objc.Sel("kind"))
	return rv
}
func (d DTTapMessage) SetKind(value int32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setKind:"), value)
}
