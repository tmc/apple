// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// MTLDebugCommandEncoder protocol.
type MTLDebugCommandEncoder interface {
	objectivec.IObject

	// IOLog protocol.
	IOLog(oLog objectivec.IObject)

	// IOLogBytesLength protocol.
	IOLogBytesLength(bytes string, length uint64)

	// DumpBuffer protocol.
	DumpBuffer(buffer objectivec.IObject)

	// DumpBufferName protocol.
	DumpBufferName(buffer objectivec.IObject, name string)

	// DumpTexture protocol.
	DumpTexture(texture objectivec.IObject)

	// DumpTextureName protocol.
	DumpTextureName(texture objectivec.IObject, name string)

	// DumpTextureNameGlMode protocol.
	DumpTextureNameGlMode(texture objectivec.IObject, name string, mode bool)

	// GetLastStartStopCaptureResult protocol.
	GetLastStartStopCaptureResult() uint32

	// Kprintf protocol.
	Kprintf(kprintf objectivec.IObject)

	// KprintfBytesLength protocol.
	KprintfBytesLength(bytes string, length uint64)

	// PostFinishEvent protocol.
	PostFinishEvent()

	// PostFinishEvent protocol.
	PostFinishEventWithEvent(event string)

	// StartCapture protocol.
	StartCapture()

	// StartCaptureWithSettings protocol.
	StartCaptureWithSettings(settings string)

	// StartCaptureWithSettingsFrom protocol.
	StartCaptureWithSettingsFrom(settings string, from string)

	// StopCapture protocol.
	StopCapture()

	// StopCapture protocol.
	StopCaptureWithCapture(capture string)
}

// MTLDebugCommandEncoderObject wraps an existing Objective-C object that conforms to the MTLDebugCommandEncoder protocol.
type MTLDebugCommandEncoderObject struct {
	objectivec.Object
}

func (o MTLDebugCommandEncoderObject) BaseObject() objectivec.Object {
	return o.Object
}

// MTLDebugCommandEncoderObjectFromID constructs a [MTLDebugCommandEncoderObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func MTLDebugCommandEncoderObjectFromID(id objc.ID) MTLDebugCommandEncoderObject {
	return MTLDebugCommandEncoderObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o MTLDebugCommandEncoderObject) IOLog(oLog objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("IOLog:"), oLog)
}
func (o MTLDebugCommandEncoderObject) IOLogBytesLength(bytes string, length uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("IOLogBytes:length:"), unsafe.Pointer(unsafe.StringData(bytes+"\x00")), length)
}
func (o MTLDebugCommandEncoderObject) DumpBuffer(buffer objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("dumpBuffer:"), buffer)
}
func (o MTLDebugCommandEncoderObject) DumpBufferName(buffer objectivec.IObject, name string) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("dumpBuffer:name:"), buffer, unsafe.Pointer(unsafe.StringData(name+"\x00")))
}
func (o MTLDebugCommandEncoderObject) DumpTexture(texture objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("dumpTexture:"), texture)
}
func (o MTLDebugCommandEncoderObject) DumpTextureName(texture objectivec.IObject, name string) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("dumpTexture:name:"), texture, unsafe.Pointer(unsafe.StringData(name+"\x00")))
}
func (o MTLDebugCommandEncoderObject) DumpTextureNameGlMode(texture objectivec.IObject, name string, mode bool) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("dumpTexture:name:glMode:"), texture, unsafe.Pointer(unsafe.StringData(name+"\x00")), mode)
}
func (o MTLDebugCommandEncoderObject) GetLastStartStopCaptureResult() uint32 {
	rv := objc.SendIfResponds[uint32](o.ID, objc.Sel("getLastStartStopCaptureResult"))
	return rv
}
func (o MTLDebugCommandEncoderObject) Kprintf(kprintf objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("kprintf:"), kprintf)
}
func (o MTLDebugCommandEncoderObject) KprintfBytesLength(bytes string, length uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("kprintfBytes:length:"), unsafe.Pointer(unsafe.StringData(bytes+"\x00")), length)
}
func (o MTLDebugCommandEncoderObject) PostFinishEvent() {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("postFinishEvent"))
}
func (o MTLDebugCommandEncoderObject) PostFinishEventWithEvent(event string) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("postFinishEvent:"), unsafe.Pointer(unsafe.StringData(event+"\x00")))
}
func (o MTLDebugCommandEncoderObject) StartCapture() {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("startCapture"))
}
func (o MTLDebugCommandEncoderObject) StartCaptureWithSettings(settings string) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("startCaptureWithSettings:"), unsafe.Pointer(unsafe.StringData(settings+"\x00")))
}
func (o MTLDebugCommandEncoderObject) StartCaptureWithSettingsFrom(settings string, from string) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("startCaptureWithSettings:from:"), unsafe.Pointer(unsafe.StringData(settings+"\x00")), unsafe.Pointer(unsafe.StringData(from+"\x00")))
}
func (o MTLDebugCommandEncoderObject) StopCapture() {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("stopCapture"))
}
func (o MTLDebugCommandEncoderObject) StopCaptureWithCapture(capture string) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("stopCapture:"), unsafe.Pointer(unsafe.StringData(capture+"\x00")))
}
