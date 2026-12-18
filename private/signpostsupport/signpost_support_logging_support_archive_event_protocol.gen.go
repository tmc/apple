// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// SignpostSupportLoggingSupportArchiveEvent protocol.
type SignpostSupportLoggingSupportArchiveEvent interface {
	objectivec.IObject

	// _machContinuousTimestamp protocol.
	_machContinuousTimestamp() uint64

	// BeginWallTimeStringWithTimeZoneName protocol.
	BeginWallTimeStringWithTimeZoneName(name objectivec.IObject) objectivec.IObject

	// BootUUID protocol.
	BootUUID() objectivec.IObject

	// EndWallTimeStringWithTimeZoneName protocol.
	EndWallTimeStringWithTimeZoneName(name objectivec.IObject) objectivec.IObject

	// OsActivityId protocol.
	OsActivityId() objectivec.IObject

	// ProcessID protocol.
	ProcessID() int32

	// ProcessImagePath protocol.
	ProcessImagePath() objectivec.IObject

	// ProcessImageUUID protocol.
	ProcessImageUUID() objectivec.IObject

	// ProcessName protocol.
	ProcessName() objectivec.IObject

	// ProcessUniqueID protocol.
	ProcessUniqueID() uint64

	// SenderImagePath protocol.
	SenderImagePath() objectivec.IObject

	// SenderImageUUID protocol.
	SenderImageUUID() objectivec.IObject

	// SetBootUUID protocol.
	SetBootUUID(uuid objectivec.IObject)

	// SetOsActivityId protocol.
	SetOsActivityId(id objectivec.IObject)

	// SetProcessID protocol.
	SetProcessID(id int32)

	// SetProcessImagePath protocol.
	SetProcessImagePath(path objectivec.IObject)

	// SetProcessImageUUID protocol.
	SetProcessImageUUID(uuid objectivec.IObject)

	// SetProcessName protocol.
	SetProcessName(name objectivec.IObject)

	// SetProcessUniqueID protocol.
	SetProcessUniqueID(id uint64)

	// SetSenderImagePath protocol.
	SetSenderImagePath(path objectivec.IObject)

	// SetSenderImageUUID protocol.
	SetSenderImageUUID(uuid objectivec.IObject)

	// SetSizeBytes protocol.
	SetSizeBytes(bytes objectivec.IObject)

	// SetThreadID protocol.
	SetThreadID(id uint64)

	// SetTv_sec protocol.
	SetTv_sec(tv_sec int64)

	// SetTv_usec protocol.
	SetTv_usec(tv_usec int32)

	// SetTz_dsttime protocol.
	SetTz_dsttime(tz_dsttime int32)

	// SetTz_minuteswest protocol.
	SetTz_minuteswest(tz_minuteswest int32)

	// Set_machContinuousTimestamp protocol.
	Set_machContinuousTimestamp(timestamp uint64)

	// SizeBytes protocol.
	SizeBytes() objectivec.IObject

	// ThreadID protocol.
	ThreadID() uint64

	// Tv_sec protocol.
	Tv_sec() int64

	// Tv_usec protocol.
	Tv_usec() int32

	// Tz_dsttime protocol.
	Tz_dsttime() int32

	// Tz_minuteswest protocol.
	Tz_minuteswest() int32
}

// SignpostSupportLoggingSupportArchiveEventObject wraps an existing Objective-C object that conforms to the SignpostSupportLoggingSupportArchiveEvent protocol.
type SignpostSupportLoggingSupportArchiveEventObject struct {
	objectivec.Object
}

func (o SignpostSupportLoggingSupportArchiveEventObject) BaseObject() objectivec.Object {
	return o.Object
}

// SignpostSupportLoggingSupportArchiveEventObjectFromID constructs a [SignpostSupportLoggingSupportArchiveEventObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func SignpostSupportLoggingSupportArchiveEventObjectFromID(id objc.ID) SignpostSupportLoggingSupportArchiveEventObject {
	return SignpostSupportLoggingSupportArchiveEventObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o SignpostSupportLoggingSupportArchiveEventObject) _machContinuousTimestamp() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("_machContinuousTimestamp"))
	return rv
}
func (o SignpostSupportLoggingSupportArchiveEventObject) BeginWallTimeStringWithTimeZoneName(name objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("beginWallTimeStringWithTimeZoneName:"), name)
	return objectivec.Object{ID: rv}
}
func (o SignpostSupportLoggingSupportArchiveEventObject) BootUUID() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("bootUUID"))
	return objectivec.Object{ID: rv}
}
func (o SignpostSupportLoggingSupportArchiveEventObject) EndWallTimeStringWithTimeZoneName(name objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("endWallTimeStringWithTimeZoneName:"), name)
	return objectivec.Object{ID: rv}
}
func (o SignpostSupportLoggingSupportArchiveEventObject) OsActivityId() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("osActivityId"))
	return objectivec.Object{ID: rv}
}
func (o SignpostSupportLoggingSupportArchiveEventObject) ProcessID() int32 {
	rv := objc.SendIfResponds[int32](o.ID, objc.Sel("processID"))
	return rv
}
func (o SignpostSupportLoggingSupportArchiveEventObject) ProcessImagePath() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("processImagePath"))
	return objectivec.Object{ID: rv}
}
func (o SignpostSupportLoggingSupportArchiveEventObject) ProcessImageUUID() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("processImageUUID"))
	return objectivec.Object{ID: rv}
}
func (o SignpostSupportLoggingSupportArchiveEventObject) ProcessName() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("processName"))
	return objectivec.Object{ID: rv}
}
func (o SignpostSupportLoggingSupportArchiveEventObject) ProcessUniqueID() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("processUniqueID"))
	return rv
}
func (o SignpostSupportLoggingSupportArchiveEventObject) SenderImagePath() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("senderImagePath"))
	return objectivec.Object{ID: rv}
}
func (o SignpostSupportLoggingSupportArchiveEventObject) SenderImageUUID() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("senderImageUUID"))
	return objectivec.Object{ID: rv}
}
func (o SignpostSupportLoggingSupportArchiveEventObject) SetBootUUID(uuid objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setBootUUID:"), uuid)
}
func (o SignpostSupportLoggingSupportArchiveEventObject) SetOsActivityId(id objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setOsActivityId:"), id)
}
func (o SignpostSupportLoggingSupportArchiveEventObject) SetProcessID(id int32) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setProcessID:"), id)
}
func (o SignpostSupportLoggingSupportArchiveEventObject) SetProcessImagePath(path objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setProcessImagePath:"), path)
}
func (o SignpostSupportLoggingSupportArchiveEventObject) SetProcessImageUUID(uuid objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setProcessImageUUID:"), uuid)
}
func (o SignpostSupportLoggingSupportArchiveEventObject) SetProcessName(name objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setProcessName:"), name)
}
func (o SignpostSupportLoggingSupportArchiveEventObject) SetProcessUniqueID(id uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setProcessUniqueID:"), id)
}
func (o SignpostSupportLoggingSupportArchiveEventObject) SetSenderImagePath(path objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setSenderImagePath:"), path)
}
func (o SignpostSupportLoggingSupportArchiveEventObject) SetSenderImageUUID(uuid objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setSenderImageUUID:"), uuid)
}
func (o SignpostSupportLoggingSupportArchiveEventObject) SetSizeBytes(bytes objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setSizeBytes:"), bytes)
}
func (o SignpostSupportLoggingSupportArchiveEventObject) SetThreadID(id uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setThreadID:"), id)
}
func (o SignpostSupportLoggingSupportArchiveEventObject) SetTv_sec(tv_sec int64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setTv_sec:"), tv_sec)
}
func (o SignpostSupportLoggingSupportArchiveEventObject) SetTv_usec(tv_usec int32) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setTv_usec:"), tv_usec)
}
func (o SignpostSupportLoggingSupportArchiveEventObject) SetTz_dsttime(tz_dsttime int32) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setTz_dsttime:"), tz_dsttime)
}
func (o SignpostSupportLoggingSupportArchiveEventObject) SetTz_minuteswest(tz_minuteswest int32) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setTz_minuteswest:"), tz_minuteswest)
}
func (o SignpostSupportLoggingSupportArchiveEventObject) Set_machContinuousTimestamp(timestamp uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("set_machContinuousTimestamp:"), timestamp)
}
func (o SignpostSupportLoggingSupportArchiveEventObject) SizeBytes() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("sizeBytes"))
	return objectivec.Object{ID: rv}
}
func (o SignpostSupportLoggingSupportArchiveEventObject) ThreadID() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("threadID"))
	return rv
}
func (o SignpostSupportLoggingSupportArchiveEventObject) Tv_sec() int64 {
	rv := objc.SendIfResponds[int64](o.ID, objc.Sel("tv_sec"))
	return rv
}
func (o SignpostSupportLoggingSupportArchiveEventObject) Tv_usec() int32 {
	rv := objc.SendIfResponds[int32](o.ID, objc.Sel("tv_usec"))
	return rv
}
func (o SignpostSupportLoggingSupportArchiveEventObject) Tz_dsttime() int32 {
	rv := objc.SendIfResponds[int32](o.ID, objc.Sel("tz_dsttime"))
	return rv
}
func (o SignpostSupportLoggingSupportArchiveEventObject) Tz_minuteswest() int32 {
	rv := objc.SendIfResponds[int32](o.ID, objc.Sel("tz_minuteswest"))
	return rv
}
