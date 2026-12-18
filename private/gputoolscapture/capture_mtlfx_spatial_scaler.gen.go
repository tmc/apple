// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [CaptureMTLFXSpatialScaler] class.
var (
	_CaptureMTLFXSpatialScalerClass     CaptureMTLFXSpatialScalerClass
	_CaptureMTLFXSpatialScalerClassOnce sync.Once
)

func getCaptureMTLFXSpatialScalerClass() CaptureMTLFXSpatialScalerClass {
	_CaptureMTLFXSpatialScalerClassOnce.Do(func() {
		_CaptureMTLFXSpatialScalerClass = CaptureMTLFXSpatialScalerClass{class: objc.GetClass("CaptureMTLFXSpatialScaler")}
	})
	return _CaptureMTLFXSpatialScalerClass
}

// GetCaptureMTLFXSpatialScalerClass returns the class object for CaptureMTLFXSpatialScaler.
func GetCaptureMTLFXSpatialScalerClass() CaptureMTLFXSpatialScalerClass {
	return getCaptureMTLFXSpatialScalerClass()
}

type CaptureMTLFXSpatialScalerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc CaptureMTLFXSpatialScalerClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc CaptureMTLFXSpatialScalerClass) Alloc() CaptureMTLFXSpatialScaler {
	rv := objc.SendIfResponds[CaptureMTLFXSpatialScaler](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [CaptureMTLFXSpatialScaler.GetBaseObject]
//   - [CaptureMTLFXSpatialScaler.ColorProcessingMode]
//   - [CaptureMTLFXSpatialScaler.ColorTexture]
//   - [CaptureMTLFXSpatialScaler.SetColorTexture]
//   - [CaptureMTLFXSpatialScaler.ColorTextureFormat]
//   - [CaptureMTLFXSpatialScaler.ColorTextureUsage]
//   - [CaptureMTLFXSpatialScaler.DebugTexture]
//   - [CaptureMTLFXSpatialScaler.SetDebugTexture]
//   - [CaptureMTLFXSpatialScaler.EncodeToCommandBuffer]
//   - [CaptureMTLFXSpatialScaler.EncodeToCommandQueue]
//   - [CaptureMTLFXSpatialScaler.Fence]
//   - [CaptureMTLFXSpatialScaler.SetFence]
//   - [CaptureMTLFXSpatialScaler.InputContentHeight]
//   - [CaptureMTLFXSpatialScaler.SetInputContentHeight]
//   - [CaptureMTLFXSpatialScaler.InputContentWidth]
//   - [CaptureMTLFXSpatialScaler.SetInputContentWidth]
//   - [CaptureMTLFXSpatialScaler.InputHeight]
//   - [CaptureMTLFXSpatialScaler.InputWidth]
//   - [CaptureMTLFXSpatialScaler.OriginalObject]
//   - [CaptureMTLFXSpatialScaler.OutputHeight]
//   - [CaptureMTLFXSpatialScaler.OutputTexture]
//   - [CaptureMTLFXSpatialScaler.SetOutputTexture]
//   - [CaptureMTLFXSpatialScaler.OutputTextureFormat]
//   - [CaptureMTLFXSpatialScaler.OutputTextureUsage]
//   - [CaptureMTLFXSpatialScaler.OutputWidth]
//   - [CaptureMTLFXSpatialScaler.StreamReference]
//   - [CaptureMTLFXSpatialScaler.Touch]
//   - [CaptureMTLFXSpatialScaler.TraceContext]
//   - [CaptureMTLFXSpatialScaler.TraceStream]
//   - [CaptureMTLFXSpatialScaler.InitWithBaseObjectCaptureDevice]
//   - [CaptureMTLFXSpatialScaler.DebugDescription]
//   - [CaptureMTLFXSpatialScaler.Description]
//   - [CaptureMTLFXSpatialScaler.Hash]
//   - [CaptureMTLFXSpatialScaler.Superclass]
type CaptureMTLFXSpatialScaler struct {
	objectivec.Object
}

// CaptureMTLFXSpatialScalerFromID constructs a [CaptureMTLFXSpatialScaler] from an objc.ID.
func CaptureMTLFXSpatialScalerFromID(id objc.ID) CaptureMTLFXSpatialScaler {
	return CaptureMTLFXSpatialScaler{objectivec.Object{ID: id}}
}

// Ensure CaptureMTLFXSpatialScaler implements ICaptureMTLFXSpatialScaler.
var _ ICaptureMTLFXSpatialScaler = CaptureMTLFXSpatialScaler{}

// An interface definition for the [CaptureMTLFXSpatialScaler] class.
//
// # Methods
//
//   - [ICaptureMTLFXSpatialScaler.GetBaseObject]
//   - [ICaptureMTLFXSpatialScaler.ColorProcessingMode]
//   - [ICaptureMTLFXSpatialScaler.ColorTexture]
//   - [ICaptureMTLFXSpatialScaler.SetColorTexture]
//   - [ICaptureMTLFXSpatialScaler.ColorTextureFormat]
//   - [ICaptureMTLFXSpatialScaler.ColorTextureUsage]
//   - [ICaptureMTLFXSpatialScaler.DebugTexture]
//   - [ICaptureMTLFXSpatialScaler.SetDebugTexture]
//   - [ICaptureMTLFXSpatialScaler.EncodeToCommandBuffer]
//   - [ICaptureMTLFXSpatialScaler.EncodeToCommandQueue]
//   - [ICaptureMTLFXSpatialScaler.Fence]
//   - [ICaptureMTLFXSpatialScaler.SetFence]
//   - [ICaptureMTLFXSpatialScaler.InputContentHeight]
//   - [ICaptureMTLFXSpatialScaler.SetInputContentHeight]
//   - [ICaptureMTLFXSpatialScaler.InputContentWidth]
//   - [ICaptureMTLFXSpatialScaler.SetInputContentWidth]
//   - [ICaptureMTLFXSpatialScaler.InputHeight]
//   - [ICaptureMTLFXSpatialScaler.InputWidth]
//   - [ICaptureMTLFXSpatialScaler.OriginalObject]
//   - [ICaptureMTLFXSpatialScaler.OutputHeight]
//   - [ICaptureMTLFXSpatialScaler.OutputTexture]
//   - [ICaptureMTLFXSpatialScaler.SetOutputTexture]
//   - [ICaptureMTLFXSpatialScaler.OutputTextureFormat]
//   - [ICaptureMTLFXSpatialScaler.OutputTextureUsage]
//   - [ICaptureMTLFXSpatialScaler.OutputWidth]
//   - [ICaptureMTLFXSpatialScaler.StreamReference]
//   - [ICaptureMTLFXSpatialScaler.Touch]
//   - [ICaptureMTLFXSpatialScaler.TraceContext]
//   - [ICaptureMTLFXSpatialScaler.TraceStream]
//   - [ICaptureMTLFXSpatialScaler.InitWithBaseObjectCaptureDevice]
//   - [ICaptureMTLFXSpatialScaler.DebugDescription]
//   - [ICaptureMTLFXSpatialScaler.Description]
//   - [ICaptureMTLFXSpatialScaler.Hash]
//   - [ICaptureMTLFXSpatialScaler.Superclass]
type ICaptureMTLFXSpatialScaler interface {
	objectivec.IObject

	// Topic: Methods

	GetBaseObject() unsafe.Pointer
	ColorProcessingMode() int64
	ColorTexture() unsafe.Pointer
	SetColorTexture(value unsafe.Pointer)
	ColorTextureFormat() uint64
	ColorTextureUsage() uint64
	DebugTexture() unsafe.Pointer
	SetDebugTexture(value unsafe.Pointer)
	EncodeToCommandBuffer(buffer objectivec.IObject)
	EncodeToCommandQueue(queue objectivec.IObject)
	Fence() unsafe.Pointer
	SetFence(value unsafe.Pointer)
	InputContentHeight() uint64
	SetInputContentHeight(value uint64)
	InputContentWidth() uint64
	SetInputContentWidth(value uint64)
	InputHeight() uint64
	InputWidth() uint64
	OriginalObject() objectivec.IObject
	OutputHeight() uint64
	OutputTexture() unsafe.Pointer
	SetOutputTexture(value unsafe.Pointer)
	OutputTextureFormat() uint64
	OutputTextureUsage() uint64
	OutputWidth() uint64
	StreamReference() uint64
	Touch()
	TraceContext() GTTraceContextRef
	TraceStream() GTTraceStreamRef
	InitWithBaseObjectCaptureDevice(object objectivec.IObject, device objectivec.IObject) CaptureMTLFXSpatialScaler
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (c CaptureMTLFXSpatialScaler) Init() CaptureMTLFXSpatialScaler {
	rv := objc.SendIfResponds[CaptureMTLFXSpatialScaler](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c CaptureMTLFXSpatialScaler) Autorelease() CaptureMTLFXSpatialScaler {
	rv := objc.SendIfResponds[CaptureMTLFXSpatialScaler](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewCaptureMTLFXSpatialScaler creates a new CaptureMTLFXSpatialScaler instance.
func NewCaptureMTLFXSpatialScaler() CaptureMTLFXSpatialScaler {
	class := getCaptureMTLFXSpatialScalerClass()
	rv := objc.SendIfResponds[CaptureMTLFXSpatialScaler](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewCaptureMTLFXSpatialScalerWithBaseObjectCaptureDevice(object objectivec.IObject, device objectivec.IObject) CaptureMTLFXSpatialScaler {
	instance := getCaptureMTLFXSpatialScalerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBaseObject:captureDevice:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return CaptureMTLFXSpatialScaler{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBaseObject:captureDevice:"), object, device)
	return CaptureMTLFXSpatialScalerFromID(rv)
}

func (c CaptureMTLFXSpatialScaler) EncodeToCommandBuffer(buffer objectivec.IObject) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("encodeToCommandBuffer:"), buffer)
}
func (c CaptureMTLFXSpatialScaler) EncodeToCommandQueue(queue objectivec.IObject) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("encodeToCommandQueue:"), queue)
}
func (c CaptureMTLFXSpatialScaler) OriginalObject() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("originalObject"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLFXSpatialScaler) Touch() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("touch"))
}
func (c CaptureMTLFXSpatialScaler) InitWithBaseObjectCaptureDevice(object objectivec.IObject, device objectivec.IObject) CaptureMTLFXSpatialScaler {
	rv := objc.SendIfResponds[CaptureMTLFXSpatialScaler](c.ID, objc.Sel("initWithBaseObject:captureDevice:"), object, device)
	return rv
}

func (c CaptureMTLFXSpatialScaler) GetBaseObject() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("baseObject"))
	return rv
}
func (c CaptureMTLFXSpatialScaler) ColorProcessingMode() int64 {
	rv := objc.SendIfResponds[int64](c.ID, objc.Sel("colorProcessingMode"))
	return rv
}
func (c CaptureMTLFXSpatialScaler) ColorTexture() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("colorTexture"))
	return rv
}
func (c CaptureMTLFXSpatialScaler) SetColorTexture(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setColorTexture:"), value)
}
func (c CaptureMTLFXSpatialScaler) ColorTextureFormat() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("colorTextureFormat"))
	return rv
}
func (c CaptureMTLFXSpatialScaler) ColorTextureUsage() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("colorTextureUsage"))
	return rv
}
func (c CaptureMTLFXSpatialScaler) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLFXSpatialScaler) DebugTexture() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("debugTexture"))
	return rv
}
func (c CaptureMTLFXSpatialScaler) SetDebugTexture(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setDebugTexture:"), value)
}
func (c CaptureMTLFXSpatialScaler) Description() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLFXSpatialScaler) Fence() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("fence"))
	return rv
}
func (c CaptureMTLFXSpatialScaler) SetFence(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setFence:"), value)
}
func (c CaptureMTLFXSpatialScaler) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("hash"))
	return rv
}
func (c CaptureMTLFXSpatialScaler) InputContentHeight() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("inputContentHeight"))
	return rv
}
func (c CaptureMTLFXSpatialScaler) SetInputContentHeight(value uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setInputContentHeight:"), value)
}
func (c CaptureMTLFXSpatialScaler) InputContentWidth() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("inputContentWidth"))
	return rv
}
func (c CaptureMTLFXSpatialScaler) SetInputContentWidth(value uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setInputContentWidth:"), value)
}
func (c CaptureMTLFXSpatialScaler) InputHeight() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("inputHeight"))
	return rv
}
func (c CaptureMTLFXSpatialScaler) InputWidth() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("inputWidth"))
	return rv
}
func (c CaptureMTLFXSpatialScaler) OutputHeight() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("outputHeight"))
	return rv
}
func (c CaptureMTLFXSpatialScaler) OutputTexture() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("outputTexture"))
	return rv
}
func (c CaptureMTLFXSpatialScaler) SetOutputTexture(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setOutputTexture:"), value)
}
func (c CaptureMTLFXSpatialScaler) OutputTextureFormat() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("outputTextureFormat"))
	return rv
}
func (c CaptureMTLFXSpatialScaler) OutputTextureUsage() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("outputTextureUsage"))
	return rv
}
func (c CaptureMTLFXSpatialScaler) OutputWidth() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("outputWidth"))
	return rv
}
func (c CaptureMTLFXSpatialScaler) StreamReference() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("streamReference"))
	return rv
}
func (c CaptureMTLFXSpatialScaler) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](c.ID, objc.Sel("superclass"))
	return rv
}
func (c CaptureMTLFXSpatialScaler) TraceContext() GTTraceContextRef {
	rv := objc.SendIfResponds[GTTraceContextRef](c.ID, objc.Sel("traceContext"))
	return GTTraceContextRef(rv)
}
func (c CaptureMTLFXSpatialScaler) TraceStream() GTTraceStreamRef {
	rv := objc.SendIfResponds[GTTraceStreamRef](c.ID, objc.Sel("traceStream"))
	return GTTraceStreamRef(rv)
}
