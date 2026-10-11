// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SignpostSupportLogMessage] class.
var (
	_SignpostSupportLogMessageClass     SignpostSupportLogMessageClass
	_SignpostSupportLogMessageClassOnce sync.Once
)

func getSignpostSupportLogMessageClass() SignpostSupportLogMessageClass {
	_SignpostSupportLogMessageClassOnce.Do(func() {
		_SignpostSupportLogMessageClass = SignpostSupportLogMessageClass{class: objc.GetClass("SignpostSupportLogMessage")}
	})
	return _SignpostSupportLogMessageClass
}

// GetSignpostSupportLogMessageClass returns the class object for SignpostSupportLogMessage.
func GetSignpostSupportLogMessageClass() SignpostSupportLogMessageClass {
	return getSignpostSupportLogMessageClass()
}

type SignpostSupportLogMessageClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SignpostSupportLogMessageClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SignpostSupportLogMessageClass) Alloc() SignpostSupportLogMessage {
	rv := objc.SendIfResponds[SignpostSupportLogMessage](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SignpostSupportLogMessage.InitWithSubsystemCategoryTimebaseRatioUnixDateUnixTimeZone]
//   - [SignpostSupportLogMessage._machContinuousTimestamp]
//   - [SignpostSupportLogMessage.Set_machContinuousTimestamp]
//   - [SignpostSupportLogMessage.ProcessID]
//   - [SignpostSupportLogMessage.SetProcessID]
//   - [SignpostSupportLogMessage.ProcessUniqueID]
//   - [SignpostSupportLogMessage.SetProcessUniqueID]
//   - [SignpostSupportLogMessage.ThreadID]
//   - [SignpostSupportLogMessage.SetThreadID]
//   - [SignpostSupportLogMessage.MessageType]
//   - [SignpostSupportLogMessage.SetMessageType]
//   - [SignpostSupportLogMessage.ProcessImageUUID]
//   - [SignpostSupportLogMessage.SetProcessImageUUID]
//   - [SignpostSupportLogMessage.ProcessImagePath]
//   - [SignpostSupportLogMessage.SetProcessImagePath]
//   - [SignpostSupportLogMessage.ProcessName]
//   - [SignpostSupportLogMessage.SetProcessName]
//   - [SignpostSupportLogMessage.SenderImageUUID]
//   - [SignpostSupportLogMessage.SetSenderImageUUID]
//   - [SignpostSupportLogMessage.SenderImagePath]
//   - [SignpostSupportLogMessage.SetSenderImagePath]
//   - [SignpostSupportLogMessage.Message]
//   - [SignpostSupportLogMessage.SetMessage]
//   - [SignpostSupportLogMessage.HasNonScalarDynamicData]
//   - [SignpostSupportLogMessage.SetHasNonScalarDynamicData]
type SignpostSupportLogMessage struct {
	SignpostSupportObject
}

// SignpostSupportLogMessageFromID constructs a [SignpostSupportLogMessage] from an objc.ID.
func SignpostSupportLogMessageFromID(id objc.ID) SignpostSupportLogMessage {
	return SignpostSupportLogMessage{SignpostSupportObject: SignpostSupportObjectFromID(id)}
}

// Ensure SignpostSupportLogMessage implements ISignpostSupportLogMessage.
var _ ISignpostSupportLogMessage = SignpostSupportLogMessage{}

// An interface definition for the [SignpostSupportLogMessage] class.
//
// # Methods
//
//   - [ISignpostSupportLogMessage.InitWithSubsystemCategoryTimebaseRatioUnixDateUnixTimeZone]
//   - [ISignpostSupportLogMessage._machContinuousTimestamp]
//   - [ISignpostSupportLogMessage.Set_machContinuousTimestamp]
//   - [ISignpostSupportLogMessage.ProcessID]
//   - [ISignpostSupportLogMessage.SetProcessID]
//   - [ISignpostSupportLogMessage.ProcessUniqueID]
//   - [ISignpostSupportLogMessage.SetProcessUniqueID]
//   - [ISignpostSupportLogMessage.ThreadID]
//   - [ISignpostSupportLogMessage.SetThreadID]
//   - [ISignpostSupportLogMessage.MessageType]
//   - [ISignpostSupportLogMessage.SetMessageType]
//   - [ISignpostSupportLogMessage.ProcessImageUUID]
//   - [ISignpostSupportLogMessage.SetProcessImageUUID]
//   - [ISignpostSupportLogMessage.ProcessImagePath]
//   - [ISignpostSupportLogMessage.SetProcessImagePath]
//   - [ISignpostSupportLogMessage.ProcessName]
//   - [ISignpostSupportLogMessage.SetProcessName]
//   - [ISignpostSupportLogMessage.SenderImageUUID]
//   - [ISignpostSupportLogMessage.SetSenderImageUUID]
//   - [ISignpostSupportLogMessage.SenderImagePath]
//   - [ISignpostSupportLogMessage.SetSenderImagePath]
//   - [ISignpostSupportLogMessage.Message]
//   - [ISignpostSupportLogMessage.SetMessage]
//   - [ISignpostSupportLogMessage.HasNonScalarDynamicData]
//   - [ISignpostSupportLogMessage.SetHasNonScalarDynamicData]
type ISignpostSupportLogMessage interface {
	ISignpostSupportObject

	// Topic: Methods

	InitWithSubsystemCategoryTimebaseRatioUnixDateUnixTimeZone(subsystem objectivec.IObject, category objectivec.IObject, ratio float64, date unsafe.Pointer, zone unsafe.Pointer) SignpostSupportLogMessage
	_machContinuousTimestamp() uint64
	Set_machContinuousTimestamp(value uint64)
	ProcessID() int
	SetProcessID(value int)
	ProcessUniqueID() uint64
	SetProcessUniqueID(value uint64)
	ThreadID() uint64
	SetThreadID(value uint64)
	MessageType() byte
	SetMessageType(value byte)
	ProcessImageUUID() foundation.NSUUID
	SetProcessImageUUID(value foundation.NSUUID)
	ProcessImagePath() string
	SetProcessImagePath(value string)
	ProcessName() string
	SetProcessName(value string)
	SenderImageUUID() foundation.NSUUID
	SetSenderImageUUID(value foundation.NSUUID)
	SenderImagePath() string
	SetSenderImagePath(value string)
	Message() string
	SetMessage(value string)
	HasNonScalarDynamicData() bool
	SetHasNonScalarDynamicData(value bool)
}

// Init initializes the instance.
func (s SignpostSupportLogMessage) Init() SignpostSupportLogMessage {
	rv := objc.SendIfResponds[SignpostSupportLogMessage](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SignpostSupportLogMessage) Autorelease() SignpostSupportLogMessage {
	rv := objc.SendIfResponds[SignpostSupportLogMessage](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSignpostSupportLogMessage creates a new SignpostSupportLogMessage instance.
func NewSignpostSupportLogMessage() SignpostSupportLogMessage {
	class := getSignpostSupportLogMessageClass()
	rv := objc.SendIfResponds[SignpostSupportLogMessage](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewSignpostSupportLogMessageWithDictionary(dictionary objectivec.IObject) SignpostSupportLogMessage {
	instance := getSignpostSupportLogMessageClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDictionary:"), dictionary)
	return SignpostSupportLogMessageFromID(rv)
}

func NewSignpostSupportLogMessageWithSubsystemCategoryTimebaseRatio(subsystem objectivec.IObject, category objectivec.IObject, ratio float64) SignpostSupportLogMessage {
	instance := getSignpostSupportLogMessageClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithSubsystem:category:timebaseRatio:"), subsystem, category, ratio)
	return SignpostSupportLogMessageFromID(rv)
}

func NewSignpostSupportLogMessageWithSubsystemCategoryTimebaseRatioUnixDateUnixTimeZone(subsystem objectivec.IObject, category objectivec.IObject, ratio float64, date unsafe.Pointer, zone unsafe.Pointer) SignpostSupportLogMessage {
	instance := getSignpostSupportLogMessageClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithSubsystem:category:timebaseRatio:unixDate:unixTimeZone:"), subsystem, category, ratio, date, zone)
	return SignpostSupportLogMessageFromID(rv)
}

func (s SignpostSupportLogMessage) InitWithSubsystemCategoryTimebaseRatioUnixDateUnixTimeZone(subsystem objectivec.IObject, category objectivec.IObject, ratio float64, date unsafe.Pointer, zone unsafe.Pointer) SignpostSupportLogMessage {
	rv := objc.SendIfResponds[SignpostSupportLogMessage](s.ID, objc.Sel("initWithSubsystem:category:timebaseRatio:unixDate:unixTimeZone:"), subsystem, category, ratio, date, zone)
	return rv
}

func (s SignpostSupportLogMessage) _machContinuousTimestamp() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("_machContinuousTimestamp"))
	return rv
}

// CanMachContinuousTimestamp reports whether the receiver responds to the private selector _machContinuousTimestamp.
func (s SignpostSupportLogMessage) CanMachContinuousTimestamp() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_machContinuousTimestamp"))
}

// MachContinuousTimestamp is an exported wrapper for the private property _machContinuousTimestamp.
func (s SignpostSupportLogMessage) MachContinuousTimestamp() (uint64, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_machContinuousTimestamp")) {
		return 0, &objc.UnrecognizedSelectorError{Selector: "_machContinuousTimestamp"}
	}
	return s._machContinuousTimestamp(), nil
}
func (s SignpostSupportLogMessage) Set_machContinuousTimestamp(value uint64) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("set_machContinuousTimestamp:"), value)
}
func (s SignpostSupportLogMessage) ProcessID() int {
	rv := objc.SendIfResponds[int](s.ID, objc.Sel("processID"))
	return rv
}
func (s SignpostSupportLogMessage) SetProcessID(value int) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setProcessID:"), value)
}
func (s SignpostSupportLogMessage) ProcessUniqueID() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("processUniqueID"))
	return rv
}
func (s SignpostSupportLogMessage) SetProcessUniqueID(value uint64) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setProcessUniqueID:"), value)
}
func (s SignpostSupportLogMessage) ThreadID() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("threadID"))
	return rv
}
func (s SignpostSupportLogMessage) SetThreadID(value uint64) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setThreadID:"), value)
}
func (s SignpostSupportLogMessage) MessageType() byte {
	rv := objc.SendIfResponds[byte](s.ID, objc.Sel("messageType"))
	return rv
}
func (s SignpostSupportLogMessage) SetMessageType(value byte) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setMessageType:"), value)
}
func (s SignpostSupportLogMessage) ProcessImageUUID() foundation.NSUUID {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("processImageUUID"))
	return foundation.NSUUIDFromID(objc.ID(rv))
}
func (s SignpostSupportLogMessage) SetProcessImageUUID(value foundation.NSUUID) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setProcessImageUUID:"), value)
}
func (s SignpostSupportLogMessage) ProcessImagePath() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("processImagePath"))
	return foundation.NSStringFromID(rv).String()
}
func (s SignpostSupportLogMessage) SetProcessImagePath(value string) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setProcessImagePath:"), objc.String(value))
}
func (s SignpostSupportLogMessage) ProcessName() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("processName"))
	return foundation.NSStringFromID(rv).String()
}
func (s SignpostSupportLogMessage) SetProcessName(value string) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setProcessName:"), objc.String(value))
}
func (s SignpostSupportLogMessage) SenderImageUUID() foundation.NSUUID {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("senderImageUUID"))
	return foundation.NSUUIDFromID(objc.ID(rv))
}
func (s SignpostSupportLogMessage) SetSenderImageUUID(value foundation.NSUUID) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setSenderImageUUID:"), value)
}
func (s SignpostSupportLogMessage) SenderImagePath() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("senderImagePath"))
	return foundation.NSStringFromID(rv).String()
}
func (s SignpostSupportLogMessage) SetSenderImagePath(value string) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setSenderImagePath:"), objc.String(value))
}
func (s SignpostSupportLogMessage) Message() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("message"))
	return foundation.NSStringFromID(rv).String()
}
func (s SignpostSupportLogMessage) SetMessage(value string) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setMessage:"), objc.String(value))
}
func (s SignpostSupportLogMessage) HasNonScalarDynamicData() bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("hasNonScalarDynamicData"))
	return rv
}
func (s SignpostSupportLogMessage) SetHasNonScalarDynamicData(value bool) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setHasNonScalarDynamicData:"), value)
}
