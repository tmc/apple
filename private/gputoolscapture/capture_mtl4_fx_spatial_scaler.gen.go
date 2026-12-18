// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [CaptureMTL4FXSpatialScaler] class.
var (
	_CaptureMTL4FXSpatialScalerClass     CaptureMTL4FXSpatialScalerClass
	_CaptureMTL4FXSpatialScalerClassOnce sync.Once
)

func getCaptureMTL4FXSpatialScalerClass() CaptureMTL4FXSpatialScalerClass {
	_CaptureMTL4FXSpatialScalerClassOnce.Do(func() {
		_CaptureMTL4FXSpatialScalerClass = CaptureMTL4FXSpatialScalerClass{class: objc.GetClass("CaptureMTL4FXSpatialScaler")}
	})
	return _CaptureMTL4FXSpatialScalerClass
}

// GetCaptureMTL4FXSpatialScalerClass returns the class object for CaptureMTL4FXSpatialScaler.
func GetCaptureMTL4FXSpatialScalerClass() CaptureMTL4FXSpatialScalerClass {
	return getCaptureMTL4FXSpatialScalerClass()
}

type CaptureMTL4FXSpatialScalerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc CaptureMTL4FXSpatialScalerClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc CaptureMTL4FXSpatialScalerClass) Alloc() CaptureMTL4FXSpatialScaler {
	rv := objc.SendIfResponds[CaptureMTL4FXSpatialScaler](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [CaptureMTL4FXSpatialScaler.GetBaseObject]
//   - [CaptureMTL4FXSpatialScaler.ColorProcessingMode]
//   - [CaptureMTL4FXSpatialScaler.ColorTexture]
//   - [CaptureMTL4FXSpatialScaler.SetColorTexture]
//   - [CaptureMTL4FXSpatialScaler.ColorTextureBarrierStages]
//   - [CaptureMTL4FXSpatialScaler.SetColorTextureBarrierStages]
//   - [CaptureMTL4FXSpatialScaler.ColorTextureFormat]
//   - [CaptureMTL4FXSpatialScaler.ColorTextureUsage]
//   - [CaptureMTL4FXSpatialScaler.DebugTexture]
//   - [CaptureMTL4FXSpatialScaler.SetDebugTexture]
//   - [CaptureMTL4FXSpatialScaler.EncodeToCommandBuffer]
//   - [CaptureMTL4FXSpatialScaler.Fence]
//   - [CaptureMTL4FXSpatialScaler.SetFence]
//   - [CaptureMTL4FXSpatialScaler.InputContentHeight]
//   - [CaptureMTL4FXSpatialScaler.SetInputContentHeight]
//   - [CaptureMTL4FXSpatialScaler.InputContentWidth]
//   - [CaptureMTL4FXSpatialScaler.SetInputContentWidth]
//   - [CaptureMTL4FXSpatialScaler.InputHeight]
//   - [CaptureMTL4FXSpatialScaler.InputWidth]
//   - [CaptureMTL4FXSpatialScaler.OriginalObject]
//   - [CaptureMTL4FXSpatialScaler.OutputHeight]
//   - [CaptureMTL4FXSpatialScaler.OutputTexture]
//   - [CaptureMTL4FXSpatialScaler.SetOutputTexture]
//   - [CaptureMTL4FXSpatialScaler.OutputTextureBarrierStages]
//   - [CaptureMTL4FXSpatialScaler.OutputTextureFormat]
//   - [CaptureMTL4FXSpatialScaler.OutputTextureUsage]
//   - [CaptureMTL4FXSpatialScaler.OutputWidth]
//   - [CaptureMTL4FXSpatialScaler.StreamReference]
//   - [CaptureMTL4FXSpatialScaler.Touch]
//   - [CaptureMTL4FXSpatialScaler.TraceContext]
//   - [CaptureMTL4FXSpatialScaler.TraceStream]
//   - [CaptureMTL4FXSpatialScaler.InitWithBaseObjectCaptureDeviceCaptureCompiler]
//   - [CaptureMTL4FXSpatialScaler.DebugDescription]
//   - [CaptureMTL4FXSpatialScaler.Description]
//   - [CaptureMTL4FXSpatialScaler.Hash]
//   - [CaptureMTL4FXSpatialScaler.Superclass]
type CaptureMTL4FXSpatialScaler struct {
	objectivec.Object
}

// CaptureMTL4FXSpatialScalerFromID constructs a [CaptureMTL4FXSpatialScaler] from an objc.ID.
func CaptureMTL4FXSpatialScalerFromID(id objc.ID) CaptureMTL4FXSpatialScaler {
	return CaptureMTL4FXSpatialScaler{objectivec.Object{ID: id}}
}

// Ensure CaptureMTL4FXSpatialScaler implements ICaptureMTL4FXSpatialScaler.
var _ ICaptureMTL4FXSpatialScaler = CaptureMTL4FXSpatialScaler{}

// An interface definition for the [CaptureMTL4FXSpatialScaler] class.
//
// # Methods
//
//   - [ICaptureMTL4FXSpatialScaler.GetBaseObject]
//   - [ICaptureMTL4FXSpatialScaler.ColorProcessingMode]
//   - [ICaptureMTL4FXSpatialScaler.ColorTexture]
//   - [ICaptureMTL4FXSpatialScaler.SetColorTexture]
//   - [ICaptureMTL4FXSpatialScaler.ColorTextureBarrierStages]
//   - [ICaptureMTL4FXSpatialScaler.SetColorTextureBarrierStages]
//   - [ICaptureMTL4FXSpatialScaler.ColorTextureFormat]
//   - [ICaptureMTL4FXSpatialScaler.ColorTextureUsage]
//   - [ICaptureMTL4FXSpatialScaler.DebugTexture]
//   - [ICaptureMTL4FXSpatialScaler.SetDebugTexture]
//   - [ICaptureMTL4FXSpatialScaler.EncodeToCommandBuffer]
//   - [ICaptureMTL4FXSpatialScaler.Fence]
//   - [ICaptureMTL4FXSpatialScaler.SetFence]
//   - [ICaptureMTL4FXSpatialScaler.InputContentHeight]
//   - [ICaptureMTL4FXSpatialScaler.SetInputContentHeight]
//   - [ICaptureMTL4FXSpatialScaler.InputContentWidth]
//   - [ICaptureMTL4FXSpatialScaler.SetInputContentWidth]
//   - [ICaptureMTL4FXSpatialScaler.InputHeight]
//   - [ICaptureMTL4FXSpatialScaler.InputWidth]
//   - [ICaptureMTL4FXSpatialScaler.OriginalObject]
//   - [ICaptureMTL4FXSpatialScaler.OutputHeight]
//   - [ICaptureMTL4FXSpatialScaler.OutputTexture]
//   - [ICaptureMTL4FXSpatialScaler.SetOutputTexture]
//   - [ICaptureMTL4FXSpatialScaler.OutputTextureBarrierStages]
//   - [ICaptureMTL4FXSpatialScaler.OutputTextureFormat]
//   - [ICaptureMTL4FXSpatialScaler.OutputTextureUsage]
//   - [ICaptureMTL4FXSpatialScaler.OutputWidth]
//   - [ICaptureMTL4FXSpatialScaler.StreamReference]
//   - [ICaptureMTL4FXSpatialScaler.Touch]
//   - [ICaptureMTL4FXSpatialScaler.TraceContext]
//   - [ICaptureMTL4FXSpatialScaler.TraceStream]
//   - [ICaptureMTL4FXSpatialScaler.InitWithBaseObjectCaptureDeviceCaptureCompiler]
//   - [ICaptureMTL4FXSpatialScaler.DebugDescription]
//   - [ICaptureMTL4FXSpatialScaler.Description]
//   - [ICaptureMTL4FXSpatialScaler.Hash]
//   - [ICaptureMTL4FXSpatialScaler.Superclass]
type ICaptureMTL4FXSpatialScaler interface {
	objectivec.IObject

	// Topic: Methods

	GetBaseObject() unsafe.Pointer
	ColorProcessingMode() int64
	ColorTexture() unsafe.Pointer
	SetColorTexture(value unsafe.Pointer)
	ColorTextureBarrierStages() uint64
	SetColorTextureBarrierStages(value uint64)
	ColorTextureFormat() uint64
	ColorTextureUsage() uint64
	DebugTexture() unsafe.Pointer
	SetDebugTexture(value unsafe.Pointer)
	EncodeToCommandBuffer(buffer objectivec.IObject)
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
	OutputTextureBarrierStages() uint64
	OutputTextureFormat() uint64
	OutputTextureUsage() uint64
	OutputWidth() uint64
	StreamReference() uint64
	Touch()
	TraceContext() GTTraceContextRef
	TraceStream() GTTraceStreamRef
	InitWithBaseObjectCaptureDeviceCaptureCompiler(object objectivec.IObject, device objectivec.IObject, compiler objectivec.IObject) CaptureMTL4FXSpatialScaler
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (c CaptureMTL4FXSpatialScaler) Init() CaptureMTL4FXSpatialScaler {
	rv := objc.SendIfResponds[CaptureMTL4FXSpatialScaler](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c CaptureMTL4FXSpatialScaler) Autorelease() CaptureMTL4FXSpatialScaler {
	rv := objc.SendIfResponds[CaptureMTL4FXSpatialScaler](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewCaptureMTL4FXSpatialScaler creates a new CaptureMTL4FXSpatialScaler instance.
func NewCaptureMTL4FXSpatialScaler() CaptureMTL4FXSpatialScaler {
	class := getCaptureMTL4FXSpatialScalerClass()
	rv := objc.SendIfResponds[CaptureMTL4FXSpatialScaler](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewCaptureMTL4FXSpatialScalerWithBaseObjectCaptureDeviceCaptureCompiler(object objectivec.IObject, device objectivec.IObject, compiler objectivec.IObject) CaptureMTL4FXSpatialScaler {
	instance := getCaptureMTL4FXSpatialScalerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBaseObject:captureDevice:captureCompiler:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return CaptureMTL4FXSpatialScaler{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBaseObject:captureDevice:captureCompiler:"), object, device, compiler)
	return CaptureMTL4FXSpatialScalerFromID(rv)
}

func (c CaptureMTL4FXSpatialScaler) EncodeToCommandBuffer(buffer objectivec.IObject) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("encodeToCommandBuffer:"), buffer)
}
func (c CaptureMTL4FXSpatialScaler) OriginalObject() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("originalObject"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTL4FXSpatialScaler) Touch() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("touch"))
}
func (c CaptureMTL4FXSpatialScaler) InitWithBaseObjectCaptureDeviceCaptureCompiler(object objectivec.IObject, device objectivec.IObject, compiler objectivec.IObject) CaptureMTL4FXSpatialScaler {
	rv := objc.SendIfResponds[CaptureMTL4FXSpatialScaler](c.ID, objc.Sel("initWithBaseObject:captureDevice:captureCompiler:"), object, device, compiler)
	return rv
}

func (c CaptureMTL4FXSpatialScaler) GetBaseObject() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("baseObject"))
	return rv
}
func (c CaptureMTL4FXSpatialScaler) ColorProcessingMode() int64 {
	rv := objc.SendIfResponds[int64](c.ID, objc.Sel("colorProcessingMode"))
	return rv
}
func (c CaptureMTL4FXSpatialScaler) ColorTexture() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("colorTexture"))
	return rv
}
func (c CaptureMTL4FXSpatialScaler) SetColorTexture(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setColorTexture:"), value)
}
func (c CaptureMTL4FXSpatialScaler) ColorTextureBarrierStages() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("colorTextureBarrierStages"))
	return rv
}
func (c CaptureMTL4FXSpatialScaler) SetColorTextureBarrierStages(value uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setColorTextureBarrierStages:"), value)
}
func (c CaptureMTL4FXSpatialScaler) ColorTextureFormat() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("colorTextureFormat"))
	return rv
}
func (c CaptureMTL4FXSpatialScaler) ColorTextureUsage() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("colorTextureUsage"))
	return rv
}
func (c CaptureMTL4FXSpatialScaler) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTL4FXSpatialScaler) DebugTexture() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("debugTexture"))
	return rv
}
func (c CaptureMTL4FXSpatialScaler) SetDebugTexture(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setDebugTexture:"), value)
}
func (c CaptureMTL4FXSpatialScaler) Description() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTL4FXSpatialScaler) Fence() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("fence"))
	return rv
}
func (c CaptureMTL4FXSpatialScaler) SetFence(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setFence:"), value)
}
func (c CaptureMTL4FXSpatialScaler) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("hash"))
	return rv
}
func (c CaptureMTL4FXSpatialScaler) InputContentHeight() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("inputContentHeight"))
	return rv
}
func (c CaptureMTL4FXSpatialScaler) SetInputContentHeight(value uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setInputContentHeight:"), value)
}
func (c CaptureMTL4FXSpatialScaler) InputContentWidth() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("inputContentWidth"))
	return rv
}
func (c CaptureMTL4FXSpatialScaler) SetInputContentWidth(value uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setInputContentWidth:"), value)
}
func (c CaptureMTL4FXSpatialScaler) InputHeight() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("inputHeight"))
	return rv
}
func (c CaptureMTL4FXSpatialScaler) InputWidth() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("inputWidth"))
	return rv
}
func (c CaptureMTL4FXSpatialScaler) OutputHeight() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("outputHeight"))
	return rv
}
func (c CaptureMTL4FXSpatialScaler) OutputTexture() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("outputTexture"))
	return rv
}
func (c CaptureMTL4FXSpatialScaler) SetOutputTexture(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setOutputTexture:"), value)
}
func (c CaptureMTL4FXSpatialScaler) OutputTextureBarrierStages() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("outputTextureBarrierStages"))
	return rv
}
func (c CaptureMTL4FXSpatialScaler) OutputTextureFormat() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("outputTextureFormat"))
	return rv
}
func (c CaptureMTL4FXSpatialScaler) OutputTextureUsage() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("outputTextureUsage"))
	return rv
}
func (c CaptureMTL4FXSpatialScaler) OutputWidth() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("outputWidth"))
	return rv
}
func (c CaptureMTL4FXSpatialScaler) StreamReference() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("streamReference"))
	return rv
}
func (c CaptureMTL4FXSpatialScaler) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](c.ID, objc.Sel("superclass"))
	return rv
}
func (c CaptureMTL4FXSpatialScaler) TraceContext() GTTraceContextRef {
	rv := objc.SendIfResponds[GTTraceContextRef](c.ID, objc.Sel("traceContext"))
	return GTTraceContextRef(rv)
}
func (c CaptureMTL4FXSpatialScaler) TraceStream() GTTraceStreamRef {
	rv := objc.SendIfResponds[GTTraceStreamRef](c.ID, objc.Sel("traceStream"))
	return GTTraceStreamRef(rv)
}
