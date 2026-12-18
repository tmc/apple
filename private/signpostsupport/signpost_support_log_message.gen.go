// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/kernel"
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
//   - [SignpostSupportLogMessage._machContinuousTimestamp]
//   - [SignpostSupportLogMessage.Set_machContinuousTimestamp]
//   - [SignpostSupportLogMessage.BootUUID]
//   - [SignpostSupportLogMessage.SetBootUUID]
//   - [SignpostSupportLogMessage.HasNonScalarDynamicData]
//   - [SignpostSupportLogMessage.SetHasNonScalarDynamicData]
//   - [SignpostSupportLogMessage.Message]
//   - [SignpostSupportLogMessage.SetMessage]
//   - [SignpostSupportLogMessage.MessageSegments]
//   - [SignpostSupportLogMessage.SetMessageSegments]
//   - [SignpostSupportLogMessage.MessageSegmentsWithPlaceholderToken]
//   - [SignpostSupportLogMessage.MessageSegmentsWithPlaceholderTokenKeyValue]
//   - [SignpostSupportLogMessage.MessageType]
//   - [SignpostSupportLogMessage.SetMessageType]
//   - [SignpostSupportLogMessage.MetadataSegments]
//   - [SignpostSupportLogMessage.OsActivityId]
//   - [SignpostSupportLogMessage.SetOsActivityId]
//   - [SignpostSupportLogMessage.PlaceholderTokenValueDictForTokenKey]
//   - [SignpostSupportLogMessage.ProcessID]
//   - [SignpostSupportLogMessage.SetProcessID]
//   - [SignpostSupportLogMessage.ProcessImagePath]
//   - [SignpostSupportLogMessage.SetProcessImagePath]
//   - [SignpostSupportLogMessage.ProcessImageUUID]
//   - [SignpostSupportLogMessage.SetProcessImageUUID]
//   - [SignpostSupportLogMessage.ProcessName]
//   - [SignpostSupportLogMessage.SetProcessName]
//   - [SignpostSupportLogMessage.ProcessUniqueID]
//   - [SignpostSupportLogMessage.SetProcessUniqueID]
//   - [SignpostSupportLogMessage.SenderImagePath]
//   - [SignpostSupportLogMessage.SetSenderImagePath]
//   - [SignpostSupportLogMessage.SenderImageUUID]
//   - [SignpostSupportLogMessage.SetSenderImageUUID]
//   - [SignpostSupportLogMessage.SizeBytes]
//   - [SignpostSupportLogMessage.SetSizeBytes]
//   - [SignpostSupportLogMessage.ThreadID]
//   - [SignpostSupportLogMessage.SetThreadID]
//   - [SignpostSupportLogMessage.SetTv_sec]
//   - [SignpostSupportLogMessage.SetTv_usec]
//   - [SignpostSupportLogMessage.SetTz_dsttime]
//   - [SignpostSupportLogMessage.SetTz_minuteswest]
//   - [SignpostSupportLogMessage.InitWithSubsystemCategoryTimebaseRatioUnixDateUnixTimeZone]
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
//   - [ISignpostSupportLogMessage._machContinuousTimestamp]
//   - [ISignpostSupportLogMessage.Set_machContinuousTimestamp]
//   - [ISignpostSupportLogMessage.BootUUID]
//   - [ISignpostSupportLogMessage.SetBootUUID]
//   - [ISignpostSupportLogMessage.HasNonScalarDynamicData]
//   - [ISignpostSupportLogMessage.SetHasNonScalarDynamicData]
//   - [ISignpostSupportLogMessage.Message]
//   - [ISignpostSupportLogMessage.SetMessage]
//   - [ISignpostSupportLogMessage.MessageSegments]
//   - [ISignpostSupportLogMessage.SetMessageSegments]
//   - [ISignpostSupportLogMessage.MessageSegmentsWithPlaceholderToken]
//   - [ISignpostSupportLogMessage.MessageSegmentsWithPlaceholderTokenKeyValue]
//   - [ISignpostSupportLogMessage.MessageType]
//   - [ISignpostSupportLogMessage.SetMessageType]
//   - [ISignpostSupportLogMessage.MetadataSegments]
//   - [ISignpostSupportLogMessage.OsActivityId]
//   - [ISignpostSupportLogMessage.SetOsActivityId]
//   - [ISignpostSupportLogMessage.PlaceholderTokenValueDictForTokenKey]
//   - [ISignpostSupportLogMessage.ProcessID]
//   - [ISignpostSupportLogMessage.SetProcessID]
//   - [ISignpostSupportLogMessage.ProcessImagePath]
//   - [ISignpostSupportLogMessage.SetProcessImagePath]
//   - [ISignpostSupportLogMessage.ProcessImageUUID]
//   - [ISignpostSupportLogMessage.SetProcessImageUUID]
//   - [ISignpostSupportLogMessage.ProcessName]
//   - [ISignpostSupportLogMessage.SetProcessName]
//   - [ISignpostSupportLogMessage.ProcessUniqueID]
//   - [ISignpostSupportLogMessage.SetProcessUniqueID]
//   - [ISignpostSupportLogMessage.SenderImagePath]
//   - [ISignpostSupportLogMessage.SetSenderImagePath]
//   - [ISignpostSupportLogMessage.SenderImageUUID]
//   - [ISignpostSupportLogMessage.SetSenderImageUUID]
//   - [ISignpostSupportLogMessage.SizeBytes]
//   - [ISignpostSupportLogMessage.SetSizeBytes]
//   - [ISignpostSupportLogMessage.ThreadID]
//   - [ISignpostSupportLogMessage.SetThreadID]
//   - [ISignpostSupportLogMessage.SetTv_sec]
//   - [ISignpostSupportLogMessage.SetTv_usec]
//   - [ISignpostSupportLogMessage.SetTz_dsttime]
//   - [ISignpostSupportLogMessage.SetTz_minuteswest]
//   - [ISignpostSupportLogMessage.InitWithSubsystemCategoryTimebaseRatioUnixDateUnixTimeZone]
type ISignpostSupportLogMessage interface {
	ISignpostSupportObject

	// Topic: Methods

	_machContinuousTimestamp() uint64
	Set_machContinuousTimestamp(value uint64)
	BootUUID() foundation.NSUUID
	SetBootUUID(value foundation.NSUUID)
	HasNonScalarDynamicData() bool
	SetHasNonScalarDynamicData(value bool)
	Message() string
	SetMessage(value string)
	MessageSegments() foundation.INSArray
	SetMessageSegments(value foundation.INSArray)
	MessageSegmentsWithPlaceholderToken(token objectivec.IObject) objectivec.IObject
	MessageSegmentsWithPlaceholderTokenKeyValue(key objectivec.IObject, value objectivec.IObject) objectivec.IObject
	MessageType() byte
	SetMessageType(value byte)
	MetadataSegments() foundation.INSArray
	OsActivityId() foundation.NSNumber
	SetOsActivityId(value foundation.NSNumber)
	PlaceholderTokenValueDictForTokenKey(key objectivec.IObject) objectivec.IObject
	ProcessID() int32
	SetProcessID(value int32)
	ProcessImagePath() string
	SetProcessImagePath(value string)
	ProcessImageUUID() foundation.NSUUID
	SetProcessImageUUID(value foundation.NSUUID)
	ProcessName() string
	SetProcessName(value string)
	ProcessUniqueID() uint64
	SetProcessUniqueID(value uint64)
	SenderImagePath() string
	SetSenderImagePath(value string)
	SenderImageUUID() foundation.NSUUID
	SetSenderImageUUID(value foundation.NSUUID)
	SizeBytes() foundation.NSNumber
	SetSizeBytes(value foundation.NSNumber)
	ThreadID() uint64
	SetThreadID(value uint64)
	SetTv_sec(value int64)
	SetTv_usec(value int32)
	SetTz_dsttime(value int32)
	SetTz_minuteswest(value int32)
	InitWithSubsystemCategoryTimebaseRatioUnixDateUnixTimeZone(subsystem objectivec.IObject, category objectivec.IObject, ratio float64, date *kernel.Timeval, zone *kernel.Timezone) SignpostSupportLogMessage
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
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithDictionary:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SignpostSupportLogMessage{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDictionary:"), dictionary)
	return SignpostSupportLogMessageFromID(rv)
}

func NewSignpostSupportLogMessageWithSubsystemCategoryTimebaseRatio(subsystem objectivec.IObject, category objectivec.IObject, ratio float64) SignpostSupportLogMessage {
	instance := getSignpostSupportLogMessageClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithSubsystem:category:timebaseRatio:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SignpostSupportLogMessage{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithSubsystem:category:timebaseRatio:"), subsystem, category, ratio)
	return SignpostSupportLogMessageFromID(rv)
}

func NewSignpostSupportLogMessageWithSubsystemCategoryTimebaseRatioUnixDateUnixTimeZone(subsystem objectivec.IObject, category objectivec.IObject, ratio float64, date *kernel.Timeval, zone *kernel.Timezone) SignpostSupportLogMessage {
	instance := getSignpostSupportLogMessageClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithSubsystem:category:timebaseRatio:unixDate:unixTimeZone:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SignpostSupportLogMessage{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithSubsystem:category:timebaseRatio:unixDate:unixTimeZone:"), subsystem, category, ratio, unsafe.Pointer(date), unsafe.Pointer(zone))
	return SignpostSupportLogMessageFromID(rv)
}

func (s SignpostSupportLogMessage) MessageSegmentsWithPlaceholderToken(token objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("messageSegmentsWithPlaceholderToken:"), token)
	return objectivec.Object{ID: rv}
}
func (s SignpostSupportLogMessage) MessageSegmentsWithPlaceholderTokenKeyValue(key objectivec.IObject, value objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("messageSegmentsWithPlaceholderTokenKey:value:"), key, value)
	return objectivec.Object{ID: rv}
}
func (s SignpostSupportLogMessage) PlaceholderTokenValueDictForTokenKey(key objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("placeholderTokenValueDictForTokenKey:"), key)
	return objectivec.Object{ID: rv}
}
func (s SignpostSupportLogMessage) InitWithSubsystemCategoryTimebaseRatioUnixDateUnixTimeZone(subsystem objectivec.IObject, category objectivec.IObject, ratio float64, date *kernel.Timeval, zone *kernel.Timezone) SignpostSupportLogMessage {
	rv := objc.SendIfResponds[SignpostSupportLogMessage](s.ID, objc.Sel("initWithSubsystem:category:timebaseRatio:unixDate:unixTimeZone:"), subsystem, category, ratio, unsafe.Pointer(date), unsafe.Pointer(zone))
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
func (s SignpostSupportLogMessage) BootUUID() foundation.NSUUID {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("bootUUID"))
	return foundation.NSUUIDFromID(objc.ID(rv))
}
func (s SignpostSupportLogMessage) SetBootUUID(value foundation.NSUUID) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setBootUUID:"), value)
}
func (s SignpostSupportLogMessage) HasNonScalarDynamicData() bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("hasNonScalarDynamicData"))
	return rv
}
func (s SignpostSupportLogMessage) SetHasNonScalarDynamicData(value bool) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setHasNonScalarDynamicData:"), value)
}
func (s SignpostSupportLogMessage) Message() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("message"))
	return foundation.NSStringFromID(rv).String()
}
func (s SignpostSupportLogMessage) SetMessage(value string) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setMessage:"), objc.String(value))
}
func (s SignpostSupportLogMessage) MessageSegments() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("messageSegments"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (s SignpostSupportLogMessage) SetMessageSegments(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setMessageSegments:"), value)
}
func (s SignpostSupportLogMessage) MessageType() byte {
	rv := objc.SendIfResponds[byte](s.ID, objc.Sel("messageType"))
	return rv
}
func (s SignpostSupportLogMessage) SetMessageType(value byte) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setMessageType:"), value)
}
func (s SignpostSupportLogMessage) MetadataSegments() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("metadataSegments"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (s SignpostSupportLogMessage) OsActivityId() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("osActivityId"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
func (s SignpostSupportLogMessage) SetOsActivityId(value foundation.NSNumber) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setOsActivityId:"), value)
}
func (s SignpostSupportLogMessage) ProcessID() int32 {
	rv := objc.SendIfResponds[int32](s.ID, objc.Sel("processID"))
	return rv
}
func (s SignpostSupportLogMessage) SetProcessID(value int32) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setProcessID:"), value)
}
func (s SignpostSupportLogMessage) ProcessImagePath() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("processImagePath"))
	return foundation.NSStringFromID(rv).String()
}
func (s SignpostSupportLogMessage) SetProcessImagePath(value string) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setProcessImagePath:"), objc.String(value))
}
func (s SignpostSupportLogMessage) ProcessImageUUID() foundation.NSUUID {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("processImageUUID"))
	return foundation.NSUUIDFromID(objc.ID(rv))
}
func (s SignpostSupportLogMessage) SetProcessImageUUID(value foundation.NSUUID) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setProcessImageUUID:"), value)
}
func (s SignpostSupportLogMessage) ProcessName() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("processName"))
	return foundation.NSStringFromID(rv).String()
}
func (s SignpostSupportLogMessage) SetProcessName(value string) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setProcessName:"), objc.String(value))
}
func (s SignpostSupportLogMessage) ProcessUniqueID() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("processUniqueID"))
	return rv
}
func (s SignpostSupportLogMessage) SetProcessUniqueID(value uint64) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setProcessUniqueID:"), value)
}
func (s SignpostSupportLogMessage) SenderImagePath() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("senderImagePath"))
	return foundation.NSStringFromID(rv).String()
}
func (s SignpostSupportLogMessage) SetSenderImagePath(value string) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setSenderImagePath:"), objc.String(value))
}
func (s SignpostSupportLogMessage) SenderImageUUID() foundation.NSUUID {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("senderImageUUID"))
	return foundation.NSUUIDFromID(objc.ID(rv))
}
func (s SignpostSupportLogMessage) SetSenderImageUUID(value foundation.NSUUID) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setSenderImageUUID:"), value)
}
func (s SignpostSupportLogMessage) SizeBytes() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("sizeBytes"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
func (s SignpostSupportLogMessage) SetSizeBytes(value foundation.NSNumber) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setSizeBytes:"), value)
}
func (s SignpostSupportLogMessage) ThreadID() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("threadID"))
	return rv
}
func (s SignpostSupportLogMessage) SetThreadID(value uint64) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setThreadID:"), value)
}

// SetTv_sec sets the tv_sec property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/SignpostSupport/SignpostSupportLogMessage/tv_sec
func (s SignpostSupportLogMessage) SetTv_sec(value int64) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setTv_sec:"), value)
}

// SetTv_usec sets the tv_usec property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/SignpostSupport/SignpostSupportLogMessage/tv_usec
func (s SignpostSupportLogMessage) SetTv_usec(value int32) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setTv_usec:"), value)
}

// SetTz_dsttime sets the tz_dsttime property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/SignpostSupport/SignpostSupportLogMessage/tz_dsttime
func (s SignpostSupportLogMessage) SetTz_dsttime(value int32) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setTz_dsttime:"), value)
}

// SetTz_minuteswest sets the tz_minuteswest property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/SignpostSupport/SignpostSupportLogMessage/tz_minuteswest
func (s SignpostSupportLogMessage) SetTz_minuteswest(value int32) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setTz_minuteswest:"), value)
}
