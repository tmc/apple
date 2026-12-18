// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTKTraceTapMessage] class.
var (
	_DTKTraceTapMessageClass     DTKTraceTapMessageClass
	_DTKTraceTapMessageClassOnce sync.Once
)

func getDTKTraceTapMessageClass() DTKTraceTapMessageClass {
	_DTKTraceTapMessageClassOnce.Do(func() {
		_DTKTraceTapMessageClass = DTKTraceTapMessageClass{class: objc.GetClass("DTKTraceTapMessage")}
	})
	return _DTKTraceTapMessageClass
}

// GetDTKTraceTapMessageClass returns the class object for DTKTraceTapMessage.
func GetDTKTraceTapMessageClass() DTKTraceTapMessageClass {
	return getDTKTraceTapMessageClass()
}

type DTKTraceTapMessageClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTKTraceTapMessageClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTKTraceTapMessageClass) Alloc() DTKTraceTapMessage {
	rv := objc.SendIfResponds[DTKTraceTapMessage](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DTKTraceTapMessage.CoreCount]
//   - [DTKTraceTapMessage.SetCoreCount]
//   - [DTKTraceTapMessage.LocalFilePath]
//   - [DTKTraceTapMessage.SetLocalFilePath]
//   - [DTKTraceTapMessage.LogicalProcessorCore]
//   - [DTKTraceTapMessage.SetLogicalProcessorCore]
//   - [DTKTraceTapMessage.RecordCount]
//   - [DTKTraceTapMessage.SetRecordCount]
//   - [DTKTraceTapMessage.SessionMetadata]
//   - [DTKTraceTapMessage.SetSessionMetadata]
//   - [DTKTraceTapMessage.TapVersion]
//   - [DTKTraceTapMessage.SetTapVersion]
//   - [DTKTraceTapMessage.TriggerCount]
//   - [DTKTraceTapMessage.SetTriggerCount]
//   - [DTKTraceTapMessage.TriggerIndex]
//   - [DTKTraceTapMessage.SetTriggerIndex]
//   - [DTKTraceTapMessage.TriggerMetadata]
//   - [DTKTraceTapMessage.SetTriggerMetadata]
type DTKTraceTapMessage struct {
	DTTapMessage
}

// DTKTraceTapMessageFromID constructs a [DTKTraceTapMessage] from an objc.ID.
func DTKTraceTapMessageFromID(id objc.ID) DTKTraceTapMessage {
	return DTKTraceTapMessage{DTTapMessage: DTTapMessageFromID(id)}
}

// Ensure DTKTraceTapMessage implements IDTKTraceTapMessage.
var _ IDTKTraceTapMessage = DTKTraceTapMessage{}

// An interface definition for the [DTKTraceTapMessage] class.
//
// # Methods
//
//   - [IDTKTraceTapMessage.CoreCount]
//   - [IDTKTraceTapMessage.SetCoreCount]
//   - [IDTKTraceTapMessage.LocalFilePath]
//   - [IDTKTraceTapMessage.SetLocalFilePath]
//   - [IDTKTraceTapMessage.LogicalProcessorCore]
//   - [IDTKTraceTapMessage.SetLogicalProcessorCore]
//   - [IDTKTraceTapMessage.RecordCount]
//   - [IDTKTraceTapMessage.SetRecordCount]
//   - [IDTKTraceTapMessage.SessionMetadata]
//   - [IDTKTraceTapMessage.SetSessionMetadata]
//   - [IDTKTraceTapMessage.TapVersion]
//   - [IDTKTraceTapMessage.SetTapVersion]
//   - [IDTKTraceTapMessage.TriggerCount]
//   - [IDTKTraceTapMessage.SetTriggerCount]
//   - [IDTKTraceTapMessage.TriggerIndex]
//   - [IDTKTraceTapMessage.SetTriggerIndex]
//   - [IDTKTraceTapMessage.TriggerMetadata]
//   - [IDTKTraceTapMessage.SetTriggerMetadata]
type IDTKTraceTapMessage interface {
	IDTTapMessage

	// Topic: Methods

	CoreCount() uint64
	SetCoreCount(value uint64)
	LocalFilePath() string
	SetLocalFilePath(value string)
	LogicalProcessorCore() uint64
	SetLogicalProcessorCore(value uint64)
	RecordCount() uint64
	SetRecordCount(value uint64)
	SessionMetadata() foundation.INSDictionary
	SetSessionMetadata(value foundation.INSDictionary)
	TapVersion() uint32
	SetTapVersion(value uint32)
	TriggerCount() uint64
	SetTriggerCount(value uint64)
	TriggerIndex() uint64
	SetTriggerIndex(value uint64)
	TriggerMetadata() foundation.INSDictionary
	SetTriggerMetadata(value foundation.INSDictionary)
}

// Init initializes the instance.
func (d DTKTraceTapMessage) Init() DTKTraceTapMessage {
	rv := objc.SendIfResponds[DTKTraceTapMessage](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTKTraceTapMessage) Autorelease() DTKTraceTapMessage {
	rv := objc.SendIfResponds[DTKTraceTapMessage](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTKTraceTapMessage creates a new DTKTraceTapMessage instance.
func NewDTKTraceTapMessage() DTKTraceTapMessage {
	class := getDTKTraceTapMessageClass()
	rv := objc.SendIfResponds[DTKTraceTapMessage](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDTKTraceTapMessageAsKind(kind int32) DTKTraceTapMessage {
	instance := getDTKTraceTapMessageClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initAsKind:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DTKTraceTapMessage{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initAsKind:"), kind)
	return DTKTraceTapMessageFromID(rv)
}

func NewDTKTraceTapMessageWithCoder(coder objectivec.IObject) DTKTraceTapMessage {
	instance := getDTKTraceTapMessageClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DTKTraceTapMessage{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return DTKTraceTapMessageFromID(rv)
}

func (d DTKTraceTapMessage) CoreCount() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("coreCount"))
	return rv
}
func (d DTKTraceTapMessage) SetCoreCount(value uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setCoreCount:"), value)
}
func (d DTKTraceTapMessage) LocalFilePath() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("localFilePath"))
	return foundation.NSStringFromID(rv).String()
}
func (d DTKTraceTapMessage) SetLocalFilePath(value string) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setLocalFilePath:"), objc.String(value))
}
func (d DTKTraceTapMessage) LogicalProcessorCore() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("logicalProcessorCore"))
	return rv
}
func (d DTKTraceTapMessage) SetLogicalProcessorCore(value uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setLogicalProcessorCore:"), value)
}
func (d DTKTraceTapMessage) RecordCount() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("recordCount"))
	return rv
}
func (d DTKTraceTapMessage) SetRecordCount(value uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setRecordCount:"), value)
}
func (d DTKTraceTapMessage) SessionMetadata() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("sessionMetadata"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (d DTKTraceTapMessage) SetSessionMetadata(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setSessionMetadata:"), value)
}
func (d DTKTraceTapMessage) TapVersion() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("tapVersion"))
	return rv
}
func (d DTKTraceTapMessage) SetTapVersion(value uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setTapVersion:"), value)
}
func (d DTKTraceTapMessage) TriggerCount() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("triggerCount"))
	return rv
}
func (d DTKTraceTapMessage) SetTriggerCount(value uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setTriggerCount:"), value)
}
func (d DTKTraceTapMessage) TriggerIndex() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("triggerIndex"))
	return rv
}
func (d DTKTraceTapMessage) SetTriggerIndex(value uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setTriggerIndex:"), value)
}
func (d DTKTraceTapMessage) TriggerMetadata() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("triggerMetadata"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (d DTKTraceTapMessage) SetTriggerMetadata(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setTriggerMetadata:"), value)
}
