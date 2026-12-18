// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTProcessorTraceTapMessage] class.
var (
	_DTProcessorTraceTapMessageClass     DTProcessorTraceTapMessageClass
	_DTProcessorTraceTapMessageClassOnce sync.Once
)

func getDTProcessorTraceTapMessageClass() DTProcessorTraceTapMessageClass {
	_DTProcessorTraceTapMessageClassOnce.Do(func() {
		_DTProcessorTraceTapMessageClass = DTProcessorTraceTapMessageClass{class: objc.GetClass("DTProcessorTraceTapMessage")}
	})
	return _DTProcessorTraceTapMessageClass
}

// GetDTProcessorTraceTapMessageClass returns the class object for DTProcessorTraceTapMessage.
func GetDTProcessorTraceTapMessageClass() DTProcessorTraceTapMessageClass {
	return getDTProcessorTraceTapMessageClass()
}

type DTProcessorTraceTapMessageClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTProcessorTraceTapMessageClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTProcessorTraceTapMessageClass) Alloc() DTProcessorTraceTapMessage {
	rv := objc.SendIfResponds[DTProcessorTraceTapMessage](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

type DTProcessorTraceTapMessage struct {
	DTTapMessage
}

// DTProcessorTraceTapMessageFromID constructs a [DTProcessorTraceTapMessage] from an objc.ID.
func DTProcessorTraceTapMessageFromID(id objc.ID) DTProcessorTraceTapMessage {
	return DTProcessorTraceTapMessage{DTTapMessage: DTTapMessageFromID(id)}
}

// Ensure DTProcessorTraceTapMessage implements IDTProcessorTraceTapMessage.
var _ IDTProcessorTraceTapMessage = DTProcessorTraceTapMessage{}

// An interface definition for the [DTProcessorTraceTapMessage] class.
type IDTProcessorTraceTapMessage interface {
	IDTTapMessage
}

// Init initializes the instance.
func (d DTProcessorTraceTapMessage) Init() DTProcessorTraceTapMessage {
	rv := objc.SendIfResponds[DTProcessorTraceTapMessage](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTProcessorTraceTapMessage) Autorelease() DTProcessorTraceTapMessage {
	rv := objc.SendIfResponds[DTProcessorTraceTapMessage](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTProcessorTraceTapMessage creates a new DTProcessorTraceTapMessage instance.
func NewDTProcessorTraceTapMessage() DTProcessorTraceTapMessage {
	class := getDTProcessorTraceTapMessageClass()
	rv := objc.SendIfResponds[DTProcessorTraceTapMessage](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDTProcessorTraceTapMessageAsKind(kind int32) DTProcessorTraceTapMessage {
	instance := getDTProcessorTraceTapMessageClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initAsKind:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DTProcessorTraceTapMessage{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initAsKind:"), kind)
	return DTProcessorTraceTapMessageFromID(rv)
}

func NewDTProcessorTraceTapMessageWithCoder(coder objectivec.IObject) DTProcessorTraceTapMessage {
	instance := getDTProcessorTraceTapMessageClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DTProcessorTraceTapMessage{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return DTProcessorTraceTapMessageFromID(rv)
}
