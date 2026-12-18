// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTTapStatusMessage] class.
var (
	_DTTapStatusMessageClass     DTTapStatusMessageClass
	_DTTapStatusMessageClassOnce sync.Once
)

func getDTTapStatusMessageClass() DTTapStatusMessageClass {
	_DTTapStatusMessageClassOnce.Do(func() {
		_DTTapStatusMessageClass = DTTapStatusMessageClass{class: objc.GetClass("DTTapStatusMessage")}
	})
	return _DTTapStatusMessageClass
}

// GetDTTapStatusMessageClass returns the class object for DTTapStatusMessage.
func GetDTTapStatusMessageClass() DTTapStatusMessageClass {
	return getDTTapStatusMessageClass()
}

type DTTapStatusMessageClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTTapStatusMessageClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTTapStatusMessageClass) Alloc() DTTapStatusMessage {
	rv := objc.SendIfResponds[DTTapStatusMessage](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DTTapStatusMessage.Info]
//   - [DTTapStatusMessage.Notice]
//   - [DTTapStatusMessage.SetInfo]
//   - [DTTapStatusMessage.SetNotice]
//   - [DTTapStatusMessage.SetStatus]
//   - [DTTapStatusMessage.SetTimestamp]
//   - [DTTapStatusMessage.Status]
//   - [DTTapStatusMessage.Timestamp]
//   - [DTTapStatusMessage.InitWithStatusTimestampNoticeInfo]
type DTTapStatusMessage struct {
	DTTapMessage
}

// DTTapStatusMessageFromID constructs a [DTTapStatusMessage] from an objc.ID.
func DTTapStatusMessageFromID(id objc.ID) DTTapStatusMessage {
	return DTTapStatusMessage{DTTapMessage: DTTapMessageFromID(id)}
}

// Ensure DTTapStatusMessage implements IDTTapStatusMessage.
var _ IDTTapStatusMessage = DTTapStatusMessage{}

// An interface definition for the [DTTapStatusMessage] class.
//
// # Methods
//
//   - [IDTTapStatusMessage.Info]
//   - [IDTTapStatusMessage.Notice]
//   - [IDTTapStatusMessage.SetInfo]
//   - [IDTTapStatusMessage.SetNotice]
//   - [IDTTapStatusMessage.SetStatus]
//   - [IDTTapStatusMessage.SetTimestamp]
//   - [IDTTapStatusMessage.Status]
//   - [IDTTapStatusMessage.Timestamp]
//   - [IDTTapStatusMessage.InitWithStatusTimestampNoticeInfo]
type IDTTapStatusMessage interface {
	IDTTapMessage

	// Topic: Methods

	Info() foundation.INSDictionary
	Notice() string
	SetInfo(info objectivec.IObject)
	SetNotice(notice objectivec.IObject)
	SetStatus(status uint32)
	SetTimestamp(timestamp uint64)
	Status() uint32
	Timestamp() uint64
	InitWithStatusTimestampNoticeInfo(status uint32, timestamp uint64, notice objectivec.IObject, info objectivec.IObject) DTTapStatusMessage
}

// Init initializes the instance.
func (d DTTapStatusMessage) Init() DTTapStatusMessage {
	rv := objc.SendIfResponds[DTTapStatusMessage](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTTapStatusMessage) Autorelease() DTTapStatusMessage {
	rv := objc.SendIfResponds[DTTapStatusMessage](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTTapStatusMessage creates a new DTTapStatusMessage instance.
func NewDTTapStatusMessage() DTTapStatusMessage {
	class := getDTTapStatusMessageClass()
	rv := objc.SendIfResponds[DTTapStatusMessage](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDTTapStatusMessageAsKind(kind int32) DTTapStatusMessage {
	instance := getDTTapStatusMessageClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initAsKind:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DTTapStatusMessage{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initAsKind:"), kind)
	return DTTapStatusMessageFromID(rv)
}

func NewDTTapStatusMessageWithCoder(coder objectivec.IObject) DTTapStatusMessage {
	instance := getDTTapStatusMessageClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DTTapStatusMessage{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return DTTapStatusMessageFromID(rv)
}

func NewDTTapStatusMessageWithStatusTimestampNoticeInfo(status uint32, timestamp uint64, notice objectivec.IObject, info objectivec.IObject) DTTapStatusMessage {
	instance := getDTTapStatusMessageClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithStatus:timestamp:notice:info:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DTTapStatusMessage{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithStatus:timestamp:notice:info:"), status, timestamp, notice, info)
	return DTTapStatusMessageFromID(rv)
}

func (d DTTapStatusMessage) SetInfo(info objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setInfo:"), info)
}
func (d DTTapStatusMessage) SetNotice(notice objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setNotice:"), notice)
}
func (d DTTapStatusMessage) SetStatus(status uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setStatus:"), status)
}
func (d DTTapStatusMessage) SetTimestamp(timestamp uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setTimestamp:"), timestamp)
}
func (d DTTapStatusMessage) InitWithStatusTimestampNoticeInfo(status uint32, timestamp uint64, notice objectivec.IObject, info objectivec.IObject) DTTapStatusMessage {
	rv := objc.SendIfResponds[DTTapStatusMessage](d.ID, objc.Sel("initWithStatus:timestamp:notice:info:"), status, timestamp, notice, info)
	return rv
}

func (d DTTapStatusMessage) Info() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("info"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (d DTTapStatusMessage) Notice() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("notice"))
	return foundation.NSStringFromID(rv).String()
}
func (d DTTapStatusMessage) Status() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("status"))
	return rv
}
func (d DTTapStatusMessage) Timestamp() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("timestamp"))
	return rv
}
