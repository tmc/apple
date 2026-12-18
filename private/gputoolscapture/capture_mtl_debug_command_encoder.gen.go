// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [CaptureMTLDebugCommandEncoder] class.
var (
	_CaptureMTLDebugCommandEncoderClass     CaptureMTLDebugCommandEncoderClass
	_CaptureMTLDebugCommandEncoderClassOnce sync.Once
)

func getCaptureMTLDebugCommandEncoderClass() CaptureMTLDebugCommandEncoderClass {
	_CaptureMTLDebugCommandEncoderClassOnce.Do(func() {
		_CaptureMTLDebugCommandEncoderClass = CaptureMTLDebugCommandEncoderClass{class: objc.GetClass("CaptureMTLDebugCommandEncoder")}
	})
	return _CaptureMTLDebugCommandEncoderClass
}

// GetCaptureMTLDebugCommandEncoderClass returns the class object for CaptureMTLDebugCommandEncoder.
func GetCaptureMTLDebugCommandEncoderClass() CaptureMTLDebugCommandEncoderClass {
	return getCaptureMTLDebugCommandEncoderClass()
}

type CaptureMTLDebugCommandEncoderClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc CaptureMTLDebugCommandEncoderClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc CaptureMTLDebugCommandEncoderClass) Alloc() CaptureMTLDebugCommandEncoder {
	rv := objc.SendIfResponds[CaptureMTLDebugCommandEncoder](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [CaptureMTLDebugCommandEncoder.GetBaseObject]
//   - [CaptureMTLDebugCommandEncoder.Device]
//   - [CaptureMTLDebugCommandEncoder.DumpBuffer]
//   - [CaptureMTLDebugCommandEncoder.DumpBufferName]
//   - [CaptureMTLDebugCommandEncoder.DumpTexture]
//   - [CaptureMTLDebugCommandEncoder.DumpTextureName]
//   - [CaptureMTLDebugCommandEncoder.DumpTextureNameGlMode]
//   - [CaptureMTLDebugCommandEncoder.OriginalObject]
//   - [CaptureMTLDebugCommandEncoder.StreamReference]
//   - [CaptureMTLDebugCommandEncoder.Touch]
//   - [CaptureMTLDebugCommandEncoder.TraceContext]
//   - [CaptureMTLDebugCommandEncoder.TraceStream]
//   - [CaptureMTLDebugCommandEncoder.InitWithBaseObjectCaptureCommandBuffer]
//   - [CaptureMTLDebugCommandEncoder.DebugDescription]
//   - [CaptureMTLDebugCommandEncoder.Description]
//   - [CaptureMTLDebugCommandEncoder.Hash]
//   - [CaptureMTLDebugCommandEncoder.Superclass]
type CaptureMTLDebugCommandEncoder struct {
	objectivec.Object
}

// CaptureMTLDebugCommandEncoderFromID constructs a [CaptureMTLDebugCommandEncoder] from an objc.ID.
func CaptureMTLDebugCommandEncoderFromID(id objc.ID) CaptureMTLDebugCommandEncoder {
	return CaptureMTLDebugCommandEncoder{objectivec.Object{ID: id}}
}

// Ensure CaptureMTLDebugCommandEncoder implements ICaptureMTLDebugCommandEncoder.
var _ ICaptureMTLDebugCommandEncoder = CaptureMTLDebugCommandEncoder{}

// An interface definition for the [CaptureMTLDebugCommandEncoder] class.
//
// # Methods
//
//   - [ICaptureMTLDebugCommandEncoder.GetBaseObject]
//   - [ICaptureMTLDebugCommandEncoder.Device]
//   - [ICaptureMTLDebugCommandEncoder.DumpBuffer]
//   - [ICaptureMTLDebugCommandEncoder.DumpBufferName]
//   - [ICaptureMTLDebugCommandEncoder.DumpTexture]
//   - [ICaptureMTLDebugCommandEncoder.DumpTextureName]
//   - [ICaptureMTLDebugCommandEncoder.DumpTextureNameGlMode]
//   - [ICaptureMTLDebugCommandEncoder.OriginalObject]
//   - [ICaptureMTLDebugCommandEncoder.StreamReference]
//   - [ICaptureMTLDebugCommandEncoder.Touch]
//   - [ICaptureMTLDebugCommandEncoder.TraceContext]
//   - [ICaptureMTLDebugCommandEncoder.TraceStream]
//   - [ICaptureMTLDebugCommandEncoder.InitWithBaseObjectCaptureCommandBuffer]
//   - [ICaptureMTLDebugCommandEncoder.DebugDescription]
//   - [ICaptureMTLDebugCommandEncoder.Description]
//   - [ICaptureMTLDebugCommandEncoder.Hash]
//   - [ICaptureMTLDebugCommandEncoder.Superclass]
type ICaptureMTLDebugCommandEncoder interface {
	objectivec.IObject

	// Topic: Methods

	GetBaseObject() unsafe.Pointer
	Device() unsafe.Pointer
	DumpBuffer(buffer objectivec.IObject)
	DumpBufferName(buffer objectivec.IObject, name string)
	DumpTexture(texture objectivec.IObject)
	DumpTextureName(texture objectivec.IObject, name string)
	DumpTextureNameGlMode(texture objectivec.IObject, name string, mode bool)
	OriginalObject() objectivec.IObject
	StreamReference() uint64
	Touch()
	TraceContext() GTTraceContextRef
	TraceStream() GTTraceStreamRef
	InitWithBaseObjectCaptureCommandBuffer(object objectivec.IObject, buffer objectivec.IObject) CaptureMTLDebugCommandEncoder
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (c CaptureMTLDebugCommandEncoder) Init() CaptureMTLDebugCommandEncoder {
	rv := objc.SendIfResponds[CaptureMTLDebugCommandEncoder](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c CaptureMTLDebugCommandEncoder) Autorelease() CaptureMTLDebugCommandEncoder {
	rv := objc.SendIfResponds[CaptureMTLDebugCommandEncoder](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewCaptureMTLDebugCommandEncoder creates a new CaptureMTLDebugCommandEncoder instance.
func NewCaptureMTLDebugCommandEncoder() CaptureMTLDebugCommandEncoder {
	class := getCaptureMTLDebugCommandEncoderClass()
	rv := objc.SendIfResponds[CaptureMTLDebugCommandEncoder](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewCaptureMTLDebugCommandEncoderWithBaseObjectCaptureCommandBuffer(object objectivec.IObject, buffer objectivec.IObject) CaptureMTLDebugCommandEncoder {
	instance := getCaptureMTLDebugCommandEncoderClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBaseObject:captureCommandBuffer:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return CaptureMTLDebugCommandEncoder{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBaseObject:captureCommandBuffer:"), object, buffer)
	return CaptureMTLDebugCommandEncoderFromID(rv)
}

func (c CaptureMTLDebugCommandEncoder) DumpBuffer(buffer objectivec.IObject) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("dumpBuffer:"), buffer)
}
func (c CaptureMTLDebugCommandEncoder) DumpBufferName(buffer objectivec.IObject, name string) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("dumpBuffer:name:"), buffer, unsafe.Pointer(unsafe.StringData(name+"\x00")))
}
func (c CaptureMTLDebugCommandEncoder) DumpTexture(texture objectivec.IObject) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("dumpTexture:"), texture)
}
func (c CaptureMTLDebugCommandEncoder) DumpTextureName(texture objectivec.IObject, name string) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("dumpTexture:name:"), texture, unsafe.Pointer(unsafe.StringData(name+"\x00")))
}
func (c CaptureMTLDebugCommandEncoder) DumpTextureNameGlMode(texture objectivec.IObject, name string, mode bool) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("dumpTexture:name:glMode:"), texture, unsafe.Pointer(unsafe.StringData(name+"\x00")), mode)
}
func (c CaptureMTLDebugCommandEncoder) OriginalObject() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("originalObject"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLDebugCommandEncoder) Touch() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("touch"))
}
func (c CaptureMTLDebugCommandEncoder) InitWithBaseObjectCaptureCommandBuffer(object objectivec.IObject, buffer objectivec.IObject) CaptureMTLDebugCommandEncoder {
	rv := objc.SendIfResponds[CaptureMTLDebugCommandEncoder](c.ID, objc.Sel("initWithBaseObject:captureCommandBuffer:"), object, buffer)
	return rv
}

func (c CaptureMTLDebugCommandEncoder) GetBaseObject() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("baseObject"))
	return rv
}
func (c CaptureMTLDebugCommandEncoder) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLDebugCommandEncoder) Description() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLDebugCommandEncoder) Device() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("device"))
	return rv
}
func (c CaptureMTLDebugCommandEncoder) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("hash"))
	return rv
}
func (c CaptureMTLDebugCommandEncoder) StreamReference() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("streamReference"))
	return rv
}
func (c CaptureMTLDebugCommandEncoder) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](c.ID, objc.Sel("superclass"))
	return rv
}
func (c CaptureMTLDebugCommandEncoder) TraceContext() GTTraceContextRef {
	rv := objc.SendIfResponds[GTTraceContextRef](c.ID, objc.Sel("traceContext"))
	return GTTraceContextRef(rv)
}
func (c CaptureMTLDebugCommandEncoder) TraceStream() GTTraceStreamRef {
	rv := objc.SendIfResponds[GTTraceStreamRef](c.ID, objc.Sel("traceStream"))
	return GTTraceStreamRef(rv)
}
