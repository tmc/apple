// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTActivityTraceTapMessage] class.
var (
	_DTActivityTraceTapMessageClass     DTActivityTraceTapMessageClass
	_DTActivityTraceTapMessageClassOnce sync.Once
)

func getDTActivityTraceTapMessageClass() DTActivityTraceTapMessageClass {
	_DTActivityTraceTapMessageClassOnce.Do(func() {
		_DTActivityTraceTapMessageClass = DTActivityTraceTapMessageClass{class: objc.GetClass("DTActivityTraceTapMessage")}
	})
	return _DTActivityTraceTapMessageClass
}

// GetDTActivityTraceTapMessageClass returns the class object for DTActivityTraceTapMessage.
func GetDTActivityTraceTapMessageClass() DTActivityTraceTapMessageClass {
	return getDTActivityTraceTapMessageClass()
}

type DTActivityTraceTapMessageClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTActivityTraceTapMessageClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTActivityTraceTapMessageClass) Alloc() DTActivityTraceTapMessage {
	rv := objc.SendIfResponds[DTActivityTraceTapMessage](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

type DTActivityTraceTapMessage struct {
	DTTapMessage
}

// DTActivityTraceTapMessageFromID constructs a [DTActivityTraceTapMessage] from an objc.ID.
func DTActivityTraceTapMessageFromID(id objc.ID) DTActivityTraceTapMessage {
	return DTActivityTraceTapMessage{DTTapMessage: DTTapMessageFromID(id)}
}

// Ensure DTActivityTraceTapMessage implements IDTActivityTraceTapMessage.
var _ IDTActivityTraceTapMessage = DTActivityTraceTapMessage{}

// An interface definition for the [DTActivityTraceTapMessage] class.
type IDTActivityTraceTapMessage interface {
	IDTTapMessage
}

// Init initializes the instance.
func (d DTActivityTraceTapMessage) Init() DTActivityTraceTapMessage {
	rv := objc.SendIfResponds[DTActivityTraceTapMessage](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTActivityTraceTapMessage) Autorelease() DTActivityTraceTapMessage {
	rv := objc.SendIfResponds[DTActivityTraceTapMessage](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTActivityTraceTapMessage creates a new DTActivityTraceTapMessage instance.
func NewDTActivityTraceTapMessage() DTActivityTraceTapMessage {
	class := getDTActivityTraceTapMessageClass()
	rv := objc.SendIfResponds[DTActivityTraceTapMessage](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDTActivityTraceTapMessageAsKind(kind int32) DTActivityTraceTapMessage {
	instance := getDTActivityTraceTapMessageClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initAsKind:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DTActivityTraceTapMessage{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initAsKind:"), kind)
	return DTActivityTraceTapMessageFromID(rv)
}

func NewDTActivityTraceTapMessageWithCoder(coder objectivec.IObject) DTActivityTraceTapMessage {
	instance := getDTActivityTraceTapMessageClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DTActivityTraceTapMessage{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return DTActivityTraceTapMessageFromID(rv)
}
