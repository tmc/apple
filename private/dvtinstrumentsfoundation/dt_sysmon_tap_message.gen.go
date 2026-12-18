// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTSysmonTapMessage] class.
var (
	_DTSysmonTapMessageClass     DTSysmonTapMessageClass
	_DTSysmonTapMessageClassOnce sync.Once
)

func getDTSysmonTapMessageClass() DTSysmonTapMessageClass {
	_DTSysmonTapMessageClassOnce.Do(func() {
		_DTSysmonTapMessageClass = DTSysmonTapMessageClass{class: objc.GetClass("DTSysmonTapMessage")}
	})
	return _DTSysmonTapMessageClass
}

// GetDTSysmonTapMessageClass returns the class object for DTSysmonTapMessage.
func GetDTSysmonTapMessageClass() DTSysmonTapMessageClass {
	return getDTSysmonTapMessageClass()
}

type DTSysmonTapMessageClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTSysmonTapMessageClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTSysmonTapMessageClass) Alloc() DTSysmonTapMessage {
	rv := objc.SendIfResponds[DTSysmonTapMessage](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DTSysmonTapMessage.RunningMetadata]
//   - [DTSysmonTapMessage.SetRunningMetadata]
//   - [DTSysmonTapMessage.SessionMetadata]
//   - [DTSysmonTapMessage.SetSessionMetadata]
//   - [DTSysmonTapMessage.TapVersion]
//   - [DTSysmonTapMessage.SetTapVersion]
type DTSysmonTapMessage struct {
	DTTapMessage
}

// DTSysmonTapMessageFromID constructs a [DTSysmonTapMessage] from an objc.ID.
func DTSysmonTapMessageFromID(id objc.ID) DTSysmonTapMessage {
	return DTSysmonTapMessage{DTTapMessage: DTTapMessageFromID(id)}
}

// Ensure DTSysmonTapMessage implements IDTSysmonTapMessage.
var _ IDTSysmonTapMessage = DTSysmonTapMessage{}

// An interface definition for the [DTSysmonTapMessage] class.
//
// # Methods
//
//   - [IDTSysmonTapMessage.RunningMetadata]
//   - [IDTSysmonTapMessage.SetRunningMetadata]
//   - [IDTSysmonTapMessage.SessionMetadata]
//   - [IDTSysmonTapMessage.SetSessionMetadata]
//   - [IDTSysmonTapMessage.TapVersion]
//   - [IDTSysmonTapMessage.SetTapVersion]
type IDTSysmonTapMessage interface {
	IDTTapMessage

	// Topic: Methods

	RunningMetadata() foundation.INSDictionary
	SetRunningMetadata(value foundation.INSDictionary)
	SessionMetadata() objectivec.IObject
	SetSessionMetadata(metadata objectivec.IObject)
	TapVersion() uint32
	SetTapVersion(value uint32)
}

// Init initializes the instance.
func (d DTSysmonTapMessage) Init() DTSysmonTapMessage {
	rv := objc.SendIfResponds[DTSysmonTapMessage](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTSysmonTapMessage) Autorelease() DTSysmonTapMessage {
	rv := objc.SendIfResponds[DTSysmonTapMessage](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTSysmonTapMessage creates a new DTSysmonTapMessage instance.
func NewDTSysmonTapMessage() DTSysmonTapMessage {
	class := getDTSysmonTapMessageClass()
	rv := objc.SendIfResponds[DTSysmonTapMessage](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDTSysmonTapMessageAsKind(kind int32) DTSysmonTapMessage {
	instance := getDTSysmonTapMessageClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initAsKind:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DTSysmonTapMessage{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initAsKind:"), kind)
	return DTSysmonTapMessageFromID(rv)
}

func NewDTSysmonTapMessageWithCoder(coder objectivec.IObject) DTSysmonTapMessage {
	instance := getDTSysmonTapMessageClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DTSysmonTapMessage{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return DTSysmonTapMessageFromID(rv)
}

func (d DTSysmonTapMessage) SessionMetadata() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("sessionMetadata"))
	return objectivec.Object{ID: rv}
}
func (d DTSysmonTapMessage) SetSessionMetadata(metadata objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setSessionMetadata:"), metadata)
}

func (d DTSysmonTapMessage) RunningMetadata() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("runningMetadata"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (d DTSysmonTapMessage) SetRunningMetadata(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setRunningMetadata:"), value)
}
func (d DTSysmonTapMessage) TapVersion() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("tapVersion"))
	return rv
}
func (d DTSysmonTapMessage) SetTapVersion(value uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setTapVersion:"), value)
}
