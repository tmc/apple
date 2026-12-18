// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [CaptureMTL4FXTemporalScaler] class.
var (
	_CaptureMTL4FXTemporalScalerClass     CaptureMTL4FXTemporalScalerClass
	_CaptureMTL4FXTemporalScalerClassOnce sync.Once
)

func getCaptureMTL4FXTemporalScalerClass() CaptureMTL4FXTemporalScalerClass {
	_CaptureMTL4FXTemporalScalerClassOnce.Do(func() {
		_CaptureMTL4FXTemporalScalerClass = CaptureMTL4FXTemporalScalerClass{class: objc.GetClass("CaptureMTL4FXTemporalScaler")}
	})
	return _CaptureMTL4FXTemporalScalerClass
}

// GetCaptureMTL4FXTemporalScalerClass returns the class object for CaptureMTL4FXTemporalScaler.
func GetCaptureMTL4FXTemporalScalerClass() CaptureMTL4FXTemporalScalerClass {
	return getCaptureMTL4FXTemporalScalerClass()
}

type CaptureMTL4FXTemporalScalerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc CaptureMTL4FXTemporalScalerClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc CaptureMTL4FXTemporalScalerClass) Alloc() CaptureMTL4FXTemporalScaler {
	rv := objc.SendIfResponds[CaptureMTL4FXTemporalScaler](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [CaptureMTL4FXTemporalScaler.GetBaseObject]
//   - [CaptureMTL4FXTemporalScaler.ColorContentOffsetX]
//   - [CaptureMTL4FXTemporalScaler.SetColorContentOffsetX]
//   - [CaptureMTL4FXTemporalScaler.ColorContentOffsetY]
//   - [CaptureMTL4FXTemporalScaler.SetColorContentOffsetY]
//   - [CaptureMTL4FXTemporalScaler.ColorTexture]
//   - [CaptureMTL4FXTemporalScaler.SetColorTexture]
//   - [CaptureMTL4FXTemporalScaler.ColorTextureBarrierStages]
//   - [CaptureMTL4FXTemporalScaler.ColorTextureFormat]
//   - [CaptureMTL4FXTemporalScaler.ColorTextureUsage]
//   - [CaptureMTL4FXTemporalScaler.DebugTexture]
//   - [CaptureMTL4FXTemporalScaler.DepthContentOffsetX]
//   - [CaptureMTL4FXTemporalScaler.SetDepthContentOffsetX]
//   - [CaptureMTL4FXTemporalScaler.DepthContentOffsetY]
//   - [CaptureMTL4FXTemporalScaler.SetDepthContentOffsetY]
//   - [CaptureMTL4FXTemporalScaler.DepthTexture]
//   - [CaptureMTL4FXTemporalScaler.SetDepthTexture]
//   - [CaptureMTL4FXTemporalScaler.DepthTextureFormat]
//   - [CaptureMTL4FXTemporalScaler.DepthTextureUsage]
//   - [CaptureMTL4FXTemporalScaler.DilatedMotionVectors]
//   - [CaptureMTL4FXTemporalScaler.EncodeToCommandBuffer]
//   - [CaptureMTL4FXTemporalScaler.ExecutionMode]
//   - [CaptureMTL4FXTemporalScaler.ExposureTexture]
//   - [CaptureMTL4FXTemporalScaler.SetExposureTexture]
//   - [CaptureMTL4FXTemporalScaler.Fence]
//   - [CaptureMTL4FXTemporalScaler.SetFence]
//   - [CaptureMTL4FXTemporalScaler.InputContentHeight]
//   - [CaptureMTL4FXTemporalScaler.SetInputContentHeight]
//   - [CaptureMTL4FXTemporalScaler.InputContentMaxScale]
//   - [CaptureMTL4FXTemporalScaler.InputContentMinScale]
//   - [CaptureMTL4FXTemporalScaler.InputContentWidth]
//   - [CaptureMTL4FXTemporalScaler.SetInputContentWidth]
//   - [CaptureMTL4FXTemporalScaler.InputHeight]
//   - [CaptureMTL4FXTemporalScaler.InputWidth]
//   - [CaptureMTL4FXTemporalScaler.JitterOffsetX]
//   - [CaptureMTL4FXTemporalScaler.SetJitterOffsetX]
//   - [CaptureMTL4FXTemporalScaler.JitterOffsetY]
//   - [CaptureMTL4FXTemporalScaler.SetJitterOffsetY]
//   - [CaptureMTL4FXTemporalScaler.MotionContentOffsetX]
//   - [CaptureMTL4FXTemporalScaler.SetMotionContentOffsetX]
//   - [CaptureMTL4FXTemporalScaler.MotionContentOffsetY]
//   - [CaptureMTL4FXTemporalScaler.SetMotionContentOffsetY]
//   - [CaptureMTL4FXTemporalScaler.MotionTexture]
//   - [CaptureMTL4FXTemporalScaler.SetMotionTexture]
//   - [CaptureMTL4FXTemporalScaler.MotionTextureFormat]
//   - [CaptureMTL4FXTemporalScaler.MotionTextureUsage]
//   - [CaptureMTL4FXTemporalScaler.MotionVectorScaleX]
//   - [CaptureMTL4FXTemporalScaler.SetMotionVectorScaleX]
//   - [CaptureMTL4FXTemporalScaler.MotionVectorScaleY]
//   - [CaptureMTL4FXTemporalScaler.SetMotionVectorScaleY]
//   - [CaptureMTL4FXTemporalScaler.OriginalObject]
//   - [CaptureMTL4FXTemporalScaler.OutputHeight]
//   - [CaptureMTL4FXTemporalScaler.OutputOffsetX]
//   - [CaptureMTL4FXTemporalScaler.SetOutputOffsetX]
//   - [CaptureMTL4FXTemporalScaler.OutputOffsetY]
//   - [CaptureMTL4FXTemporalScaler.SetOutputOffsetY]
//   - [CaptureMTL4FXTemporalScaler.OutputTexture]
//   - [CaptureMTL4FXTemporalScaler.SetOutputTexture]
//   - [CaptureMTL4FXTemporalScaler.OutputTextureBarrierStages]
//   - [CaptureMTL4FXTemporalScaler.OutputTextureFormat]
//   - [CaptureMTL4FXTemporalScaler.OutputTextureUsage]
//   - [CaptureMTL4FXTemporalScaler.OutputWidth]
//   - [CaptureMTL4FXTemporalScaler.PreExposure]
//   - [CaptureMTL4FXTemporalScaler.SetPreExposure]
//   - [CaptureMTL4FXTemporalScaler.PreviousJitterOffset]
//   - [CaptureMTL4FXTemporalScaler.ReactiveMaskContentOffsetX]
//   - [CaptureMTL4FXTemporalScaler.SetReactiveMaskContentOffsetX]
//   - [CaptureMTL4FXTemporalScaler.ReactiveMaskContentOffsetY]
//   - [CaptureMTL4FXTemporalScaler.SetReactiveMaskContentOffsetY]
//   - [CaptureMTL4FXTemporalScaler.ReactiveMaskTexture]
//   - [CaptureMTL4FXTemporalScaler.SetReactiveMaskTexture]
//   - [CaptureMTL4FXTemporalScaler.ReactiveMaskTextureFormat]
//   - [CaptureMTL4FXTemporalScaler.ReactiveMaskTextureUsage]
//   - [CaptureMTL4FXTemporalScaler.ReactiveTextureUsage]
//   - [CaptureMTL4FXTemporalScaler.Reset]
//   - [CaptureMTL4FXTemporalScaler.SetReset]
//   - [CaptureMTL4FXTemporalScaler.SetColorTextureBarrierStages]
//   - [CaptureMTL4FXTemporalScaler.SetDebugTexture]
//   - [CaptureMTL4FXTemporalScaler.SetPreviousJitterOffset]
//   - [CaptureMTL4FXTemporalScaler.StreamReference]
//   - [CaptureMTL4FXTemporalScaler.Touch]
//   - [CaptureMTL4FXTemporalScaler.TraceContext]
//   - [CaptureMTL4FXTemporalScaler.TraceStream]
//   - [CaptureMTL4FXTemporalScaler.InitWithBaseObjectCaptureDeviceCaptureCompiler]
//   - [CaptureMTL4FXTemporalScaler.DebugDescription]
//   - [CaptureMTL4FXTemporalScaler.IsDepthReversed]
//   - [CaptureMTL4FXTemporalScaler.SetDepthReversed]
//   - [CaptureMTL4FXTemporalScaler.Description]
//   - [CaptureMTL4FXTemporalScaler.Hash]
//   - [CaptureMTL4FXTemporalScaler.Superclass]
type CaptureMTL4FXTemporalScaler struct {
	objectivec.Object
}

// CaptureMTL4FXTemporalScalerFromID constructs a [CaptureMTL4FXTemporalScaler] from an objc.ID.
func CaptureMTL4FXTemporalScalerFromID(id objc.ID) CaptureMTL4FXTemporalScaler {
	return CaptureMTL4FXTemporalScaler{objectivec.Object{ID: id}}
}

// Ensure CaptureMTL4FXTemporalScaler implements ICaptureMTL4FXTemporalScaler.
var _ ICaptureMTL4FXTemporalScaler = CaptureMTL4FXTemporalScaler{}

// An interface definition for the [CaptureMTL4FXTemporalScaler] class.
//
// # Methods
//
//   - [ICaptureMTL4FXTemporalScaler.GetBaseObject]
//   - [ICaptureMTL4FXTemporalScaler.ColorContentOffsetX]
//   - [ICaptureMTL4FXTemporalScaler.SetColorContentOffsetX]
//   - [ICaptureMTL4FXTemporalScaler.ColorContentOffsetY]
//   - [ICaptureMTL4FXTemporalScaler.SetColorContentOffsetY]
//   - [ICaptureMTL4FXTemporalScaler.ColorTexture]
//   - [ICaptureMTL4FXTemporalScaler.SetColorTexture]
//   - [ICaptureMTL4FXTemporalScaler.ColorTextureBarrierStages]
//   - [ICaptureMTL4FXTemporalScaler.ColorTextureFormat]
//   - [ICaptureMTL4FXTemporalScaler.ColorTextureUsage]
//   - [ICaptureMTL4FXTemporalScaler.DebugTexture]
//   - [ICaptureMTL4FXTemporalScaler.DepthContentOffsetX]
//   - [ICaptureMTL4FXTemporalScaler.SetDepthContentOffsetX]
//   - [ICaptureMTL4FXTemporalScaler.DepthContentOffsetY]
//   - [ICaptureMTL4FXTemporalScaler.SetDepthContentOffsetY]
//   - [ICaptureMTL4FXTemporalScaler.DepthTexture]
//   - [ICaptureMTL4FXTemporalScaler.SetDepthTexture]
//   - [ICaptureMTL4FXTemporalScaler.DepthTextureFormat]
//   - [ICaptureMTL4FXTemporalScaler.DepthTextureUsage]
//   - [ICaptureMTL4FXTemporalScaler.DilatedMotionVectors]
//   - [ICaptureMTL4FXTemporalScaler.EncodeToCommandBuffer]
//   - [ICaptureMTL4FXTemporalScaler.ExecutionMode]
//   - [ICaptureMTL4FXTemporalScaler.ExposureTexture]
//   - [ICaptureMTL4FXTemporalScaler.SetExposureTexture]
//   - [ICaptureMTL4FXTemporalScaler.Fence]
//   - [ICaptureMTL4FXTemporalScaler.SetFence]
//   - [ICaptureMTL4FXTemporalScaler.InputContentHeight]
//   - [ICaptureMTL4FXTemporalScaler.SetInputContentHeight]
//   - [ICaptureMTL4FXTemporalScaler.InputContentMaxScale]
//   - [ICaptureMTL4FXTemporalScaler.InputContentMinScale]
//   - [ICaptureMTL4FXTemporalScaler.InputContentWidth]
//   - [ICaptureMTL4FXTemporalScaler.SetInputContentWidth]
//   - [ICaptureMTL4FXTemporalScaler.InputHeight]
//   - [ICaptureMTL4FXTemporalScaler.InputWidth]
//   - [ICaptureMTL4FXTemporalScaler.JitterOffsetX]
//   - [ICaptureMTL4FXTemporalScaler.SetJitterOffsetX]
//   - [ICaptureMTL4FXTemporalScaler.JitterOffsetY]
//   - [ICaptureMTL4FXTemporalScaler.SetJitterOffsetY]
//   - [ICaptureMTL4FXTemporalScaler.MotionContentOffsetX]
//   - [ICaptureMTL4FXTemporalScaler.SetMotionContentOffsetX]
//   - [ICaptureMTL4FXTemporalScaler.MotionContentOffsetY]
//   - [ICaptureMTL4FXTemporalScaler.SetMotionContentOffsetY]
//   - [ICaptureMTL4FXTemporalScaler.MotionTexture]
//   - [ICaptureMTL4FXTemporalScaler.SetMotionTexture]
//   - [ICaptureMTL4FXTemporalScaler.MotionTextureFormat]
//   - [ICaptureMTL4FXTemporalScaler.MotionTextureUsage]
//   - [ICaptureMTL4FXTemporalScaler.MotionVectorScaleX]
//   - [ICaptureMTL4FXTemporalScaler.SetMotionVectorScaleX]
//   - [ICaptureMTL4FXTemporalScaler.MotionVectorScaleY]
//   - [ICaptureMTL4FXTemporalScaler.SetMotionVectorScaleY]
//   - [ICaptureMTL4FXTemporalScaler.OriginalObject]
//   - [ICaptureMTL4FXTemporalScaler.OutputHeight]
//   - [ICaptureMTL4FXTemporalScaler.OutputOffsetX]
//   - [ICaptureMTL4FXTemporalScaler.SetOutputOffsetX]
//   - [ICaptureMTL4FXTemporalScaler.OutputOffsetY]
//   - [ICaptureMTL4FXTemporalScaler.SetOutputOffsetY]
//   - [ICaptureMTL4FXTemporalScaler.OutputTexture]
//   - [ICaptureMTL4FXTemporalScaler.SetOutputTexture]
//   - [ICaptureMTL4FXTemporalScaler.OutputTextureBarrierStages]
//   - [ICaptureMTL4FXTemporalScaler.OutputTextureFormat]
//   - [ICaptureMTL4FXTemporalScaler.OutputTextureUsage]
//   - [ICaptureMTL4FXTemporalScaler.OutputWidth]
//   - [ICaptureMTL4FXTemporalScaler.PreExposure]
//   - [ICaptureMTL4FXTemporalScaler.SetPreExposure]
//   - [ICaptureMTL4FXTemporalScaler.PreviousJitterOffset]
//   - [ICaptureMTL4FXTemporalScaler.ReactiveMaskContentOffsetX]
//   - [ICaptureMTL4FXTemporalScaler.SetReactiveMaskContentOffsetX]
//   - [ICaptureMTL4FXTemporalScaler.ReactiveMaskContentOffsetY]
//   - [ICaptureMTL4FXTemporalScaler.SetReactiveMaskContentOffsetY]
//   - [ICaptureMTL4FXTemporalScaler.ReactiveMaskTexture]
//   - [ICaptureMTL4FXTemporalScaler.SetReactiveMaskTexture]
//   - [ICaptureMTL4FXTemporalScaler.ReactiveMaskTextureFormat]
//   - [ICaptureMTL4FXTemporalScaler.ReactiveMaskTextureUsage]
//   - [ICaptureMTL4FXTemporalScaler.ReactiveTextureUsage]
//   - [ICaptureMTL4FXTemporalScaler.Reset]
//   - [ICaptureMTL4FXTemporalScaler.SetReset]
//   - [ICaptureMTL4FXTemporalScaler.SetColorTextureBarrierStages]
//   - [ICaptureMTL4FXTemporalScaler.SetDebugTexture]
//   - [ICaptureMTL4FXTemporalScaler.SetPreviousJitterOffset]
//   - [ICaptureMTL4FXTemporalScaler.StreamReference]
//   - [ICaptureMTL4FXTemporalScaler.Touch]
//   - [ICaptureMTL4FXTemporalScaler.TraceContext]
//   - [ICaptureMTL4FXTemporalScaler.TraceStream]
//   - [ICaptureMTL4FXTemporalScaler.InitWithBaseObjectCaptureDeviceCaptureCompiler]
//   - [ICaptureMTL4FXTemporalScaler.DebugDescription]
//   - [ICaptureMTL4FXTemporalScaler.IsDepthReversed]
//   - [ICaptureMTL4FXTemporalScaler.SetDepthReversed]
//   - [ICaptureMTL4FXTemporalScaler.Description]
//   - [ICaptureMTL4FXTemporalScaler.Hash]
//   - [ICaptureMTL4FXTemporalScaler.Superclass]
type ICaptureMTL4FXTemporalScaler interface {
	objectivec.IObject

	// Topic: Methods

	GetBaseObject() unsafe.Pointer
	ColorContentOffsetX() uint64
	SetColorContentOffsetX(value uint64)
	ColorContentOffsetY() uint64
	SetColorContentOffsetY(value uint64)
	ColorTexture() unsafe.Pointer
	SetColorTexture(value unsafe.Pointer)
	ColorTextureBarrierStages() uint64
	ColorTextureFormat() uint64
	ColorTextureUsage() uint64
	DebugTexture() objectivec.IObject
	DepthContentOffsetX() uint64
	SetDepthContentOffsetX(value uint64)
	DepthContentOffsetY() uint64
	SetDepthContentOffsetY(value uint64)
	DepthTexture() unsafe.Pointer
	SetDepthTexture(value unsafe.Pointer)
	DepthTextureFormat() uint64
	DepthTextureUsage() uint64
	DilatedMotionVectors() objectivec.IObject
	EncodeToCommandBuffer(buffer objectivec.IObject)
	ExecutionMode() uint64
	ExposureTexture() unsafe.Pointer
	SetExposureTexture(value unsafe.Pointer)
	Fence() unsafe.Pointer
	SetFence(value unsafe.Pointer)
	InputContentHeight() uint64
	SetInputContentHeight(value uint64)
	InputContentMaxScale() float32
	InputContentMinScale() float32
	InputContentWidth() uint64
	SetInputContentWidth(value uint64)
	InputHeight() uint64
	InputWidth() uint64
	JitterOffsetX() float32
	SetJitterOffsetX(value float32)
	JitterOffsetY() float32
	SetJitterOffsetY(value float32)
	MotionContentOffsetX() uint64
	SetMotionContentOffsetX(value uint64)
	MotionContentOffsetY() uint64
	SetMotionContentOffsetY(value uint64)
	MotionTexture() unsafe.Pointer
	SetMotionTexture(value unsafe.Pointer)
	MotionTextureFormat() uint64
	MotionTextureUsage() uint64
	MotionVectorScaleX() float32
	SetMotionVectorScaleX(value float32)
	MotionVectorScaleY() float32
	SetMotionVectorScaleY(value float32)
	OriginalObject() objectivec.IObject
	OutputHeight() uint64
	OutputOffsetX() uint64
	SetOutputOffsetX(value uint64)
	OutputOffsetY() uint64
	SetOutputOffsetY(value uint64)
	OutputTexture() unsafe.Pointer
	SetOutputTexture(value unsafe.Pointer)
	OutputTextureBarrierStages() uint64
	OutputTextureFormat() uint64
	OutputTextureUsage() uint64
	OutputWidth() uint64
	PreExposure() float32
	SetPreExposure(value float32)
	PreviousJitterOffset() corefoundation.CGPoint
	ReactiveMaskContentOffsetX() uint64
	SetReactiveMaskContentOffsetX(value uint64)
	ReactiveMaskContentOffsetY() uint64
	SetReactiveMaskContentOffsetY(value uint64)
	ReactiveMaskTexture() unsafe.Pointer
	SetReactiveMaskTexture(value unsafe.Pointer)
	ReactiveMaskTextureFormat() uint64
	ReactiveMaskTextureUsage() uint64
	ReactiveTextureUsage() uint64
	Reset() bool
	SetReset(value bool)
	SetColorTextureBarrierStages(stages uint64)
	SetDebugTexture(texture objectivec.IObject)
	SetPreviousJitterOffset(offset corefoundation.CGPoint)
	StreamReference() uint64
	Touch()
	TraceContext() GTTraceContextRef
	TraceStream() GTTraceStreamRef
	InitWithBaseObjectCaptureDeviceCaptureCompiler(object objectivec.IObject, device objectivec.IObject, compiler objectivec.IObject) CaptureMTL4FXTemporalScaler
	DebugDescription() string
	IsDepthReversed() bool
	SetDepthReversed(value bool)
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (c CaptureMTL4FXTemporalScaler) Init() CaptureMTL4FXTemporalScaler {
	rv := objc.SendIfResponds[CaptureMTL4FXTemporalScaler](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c CaptureMTL4FXTemporalScaler) Autorelease() CaptureMTL4FXTemporalScaler {
	rv := objc.SendIfResponds[CaptureMTL4FXTemporalScaler](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewCaptureMTL4FXTemporalScaler creates a new CaptureMTL4FXTemporalScaler instance.
func NewCaptureMTL4FXTemporalScaler() CaptureMTL4FXTemporalScaler {
	class := getCaptureMTL4FXTemporalScalerClass()
	rv := objc.SendIfResponds[CaptureMTL4FXTemporalScaler](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewCaptureMTL4FXTemporalScalerWithBaseObjectCaptureDeviceCaptureCompiler(object objectivec.IObject, device objectivec.IObject, compiler objectivec.IObject) CaptureMTL4FXTemporalScaler {
	instance := getCaptureMTL4FXTemporalScalerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBaseObject:captureDevice:captureCompiler:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return CaptureMTL4FXTemporalScaler{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBaseObject:captureDevice:captureCompiler:"), object, device, compiler)
	return CaptureMTL4FXTemporalScalerFromID(rv)
}

func (c CaptureMTL4FXTemporalScaler) ColorTextureBarrierStages() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("colorTextureBarrierStages"))
	return rv
}
func (c CaptureMTL4FXTemporalScaler) DebugTexture() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("debugTexture"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTL4FXTemporalScaler) DilatedMotionVectors() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("dilatedMotionVectors"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTL4FXTemporalScaler) EncodeToCommandBuffer(buffer objectivec.IObject) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("encodeToCommandBuffer:"), buffer)
}
func (c CaptureMTL4FXTemporalScaler) ExecutionMode() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("executionMode"))
	return rv
}
func (c CaptureMTL4FXTemporalScaler) OriginalObject() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("originalObject"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTL4FXTemporalScaler) OutputTextureBarrierStages() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("outputTextureBarrierStages"))
	return rv
}
func (c CaptureMTL4FXTemporalScaler) PreviousJitterOffset() corefoundation.CGPoint {
	rv := objc.SendIfResponds[corefoundation.CGPoint](c.ID, objc.Sel("previousJitterOffset"))
	return corefoundation.CGPoint(rv)
}
func (c CaptureMTL4FXTemporalScaler) SetColorTextureBarrierStages(stages uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setColorTextureBarrierStages:"), stages)
}
func (c CaptureMTL4FXTemporalScaler) SetDebugTexture(texture objectivec.IObject) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setDebugTexture:"), texture)
}
func (c CaptureMTL4FXTemporalScaler) SetPreviousJitterOffset(offset corefoundation.CGPoint) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setPreviousJitterOffset:"), offset)
}
func (c CaptureMTL4FXTemporalScaler) Touch() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("touch"))
}
func (c CaptureMTL4FXTemporalScaler) InitWithBaseObjectCaptureDeviceCaptureCompiler(object objectivec.IObject, device objectivec.IObject, compiler objectivec.IObject) CaptureMTL4FXTemporalScaler {
	rv := objc.SendIfResponds[CaptureMTL4FXTemporalScaler](c.ID, objc.Sel("initWithBaseObject:captureDevice:captureCompiler:"), object, device, compiler)
	return rv
}

func (c CaptureMTL4FXTemporalScaler) GetBaseObject() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("baseObject"))
	return rv
}
func (c CaptureMTL4FXTemporalScaler) ColorContentOffsetX() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("colorContentOffsetX"))
	return rv
}
func (c CaptureMTL4FXTemporalScaler) SetColorContentOffsetX(value uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setColorContentOffsetX:"), value)
}
func (c CaptureMTL4FXTemporalScaler) ColorContentOffsetY() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("colorContentOffsetY"))
	return rv
}
func (c CaptureMTL4FXTemporalScaler) SetColorContentOffsetY(value uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setColorContentOffsetY:"), value)
}
func (c CaptureMTL4FXTemporalScaler) ColorTexture() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("colorTexture"))
	return rv
}
func (c CaptureMTL4FXTemporalScaler) SetColorTexture(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setColorTexture:"), value)
}
func (c CaptureMTL4FXTemporalScaler) ColorTextureFormat() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("colorTextureFormat"))
	return rv
}
func (c CaptureMTL4FXTemporalScaler) ColorTextureUsage() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("colorTextureUsage"))
	return rv
}
func (c CaptureMTL4FXTemporalScaler) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTL4FXTemporalScaler) DepthContentOffsetX() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("depthContentOffsetX"))
	return rv
}
func (c CaptureMTL4FXTemporalScaler) SetDepthContentOffsetX(value uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setDepthContentOffsetX:"), value)
}
func (c CaptureMTL4FXTemporalScaler) DepthContentOffsetY() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("depthContentOffsetY"))
	return rv
}
func (c CaptureMTL4FXTemporalScaler) SetDepthContentOffsetY(value uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setDepthContentOffsetY:"), value)
}
func (c CaptureMTL4FXTemporalScaler) IsDepthReversed() bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("isDepthReversed"))
	return rv
}
func (c CaptureMTL4FXTemporalScaler) SetDepthReversed(value bool) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setDepthReversed:"), value)
}
func (c CaptureMTL4FXTemporalScaler) DepthTexture() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("depthTexture"))
	return rv
}
func (c CaptureMTL4FXTemporalScaler) SetDepthTexture(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setDepthTexture:"), value)
}
func (c CaptureMTL4FXTemporalScaler) DepthTextureFormat() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("depthTextureFormat"))
	return rv
}
func (c CaptureMTL4FXTemporalScaler) DepthTextureUsage() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("depthTextureUsage"))
	return rv
}
func (c CaptureMTL4FXTemporalScaler) Description() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTL4FXTemporalScaler) ExposureTexture() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("exposureTexture"))
	return rv
}
func (c CaptureMTL4FXTemporalScaler) SetExposureTexture(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setExposureTexture:"), value)
}
func (c CaptureMTL4FXTemporalScaler) Fence() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("fence"))
	return rv
}
func (c CaptureMTL4FXTemporalScaler) SetFence(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setFence:"), value)
}
func (c CaptureMTL4FXTemporalScaler) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("hash"))
	return rv
}
func (c CaptureMTL4FXTemporalScaler) InputContentHeight() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("inputContentHeight"))
	return rv
}
func (c CaptureMTL4FXTemporalScaler) SetInputContentHeight(value uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setInputContentHeight:"), value)
}
func (c CaptureMTL4FXTemporalScaler) InputContentMaxScale() float32 {
	rv := objc.SendIfResponds[float32](c.ID, objc.Sel("inputContentMaxScale"))
	return rv
}
func (c CaptureMTL4FXTemporalScaler) InputContentMinScale() float32 {
	rv := objc.SendIfResponds[float32](c.ID, objc.Sel("inputContentMinScale"))
	return rv
}
func (c CaptureMTL4FXTemporalScaler) InputContentWidth() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("inputContentWidth"))
	return rv
}
func (c CaptureMTL4FXTemporalScaler) SetInputContentWidth(value uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setInputContentWidth:"), value)
}
func (c CaptureMTL4FXTemporalScaler) InputHeight() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("inputHeight"))
	return rv
}
func (c CaptureMTL4FXTemporalScaler) InputWidth() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("inputWidth"))
	return rv
}
func (c CaptureMTL4FXTemporalScaler) JitterOffsetX() float32 {
	rv := objc.SendIfResponds[float32](c.ID, objc.Sel("jitterOffsetX"))
	return rv
}
func (c CaptureMTL4FXTemporalScaler) SetJitterOffsetX(value float32) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setJitterOffsetX:"), value)
}
func (c CaptureMTL4FXTemporalScaler) JitterOffsetY() float32 {
	rv := objc.SendIfResponds[float32](c.ID, objc.Sel("jitterOffsetY"))
	return rv
}
func (c CaptureMTL4FXTemporalScaler) SetJitterOffsetY(value float32) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setJitterOffsetY:"), value)
}
func (c CaptureMTL4FXTemporalScaler) MotionContentOffsetX() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("motionContentOffsetX"))
	return rv
}
func (c CaptureMTL4FXTemporalScaler) SetMotionContentOffsetX(value uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setMotionContentOffsetX:"), value)
}
func (c CaptureMTL4FXTemporalScaler) MotionContentOffsetY() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("motionContentOffsetY"))
	return rv
}
func (c CaptureMTL4FXTemporalScaler) SetMotionContentOffsetY(value uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setMotionContentOffsetY:"), value)
}
func (c CaptureMTL4FXTemporalScaler) MotionTexture() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("motionTexture"))
	return rv
}
func (c CaptureMTL4FXTemporalScaler) SetMotionTexture(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setMotionTexture:"), value)
}
func (c CaptureMTL4FXTemporalScaler) MotionTextureFormat() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("motionTextureFormat"))
	return rv
}
func (c CaptureMTL4FXTemporalScaler) MotionTextureUsage() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("motionTextureUsage"))
	return rv
}
func (c CaptureMTL4FXTemporalScaler) MotionVectorScaleX() float32 {
	rv := objc.SendIfResponds[float32](c.ID, objc.Sel("motionVectorScaleX"))
	return rv
}
func (c CaptureMTL4FXTemporalScaler) SetMotionVectorScaleX(value float32) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setMotionVectorScaleX:"), value)
}
func (c CaptureMTL4FXTemporalScaler) MotionVectorScaleY() float32 {
	rv := objc.SendIfResponds[float32](c.ID, objc.Sel("motionVectorScaleY"))
	return rv
}
func (c CaptureMTL4FXTemporalScaler) SetMotionVectorScaleY(value float32) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setMotionVectorScaleY:"), value)
}
func (c CaptureMTL4FXTemporalScaler) OutputHeight() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("outputHeight"))
	return rv
}
func (c CaptureMTL4FXTemporalScaler) OutputOffsetX() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("outputOffsetX"))
	return rv
}
func (c CaptureMTL4FXTemporalScaler) SetOutputOffsetX(value uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setOutputOffsetX:"), value)
}
func (c CaptureMTL4FXTemporalScaler) OutputOffsetY() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("outputOffsetY"))
	return rv
}
func (c CaptureMTL4FXTemporalScaler) SetOutputOffsetY(value uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setOutputOffsetY:"), value)
}
func (c CaptureMTL4FXTemporalScaler) OutputTexture() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("outputTexture"))
	return rv
}
func (c CaptureMTL4FXTemporalScaler) SetOutputTexture(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setOutputTexture:"), value)
}
func (c CaptureMTL4FXTemporalScaler) OutputTextureFormat() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("outputTextureFormat"))
	return rv
}
func (c CaptureMTL4FXTemporalScaler) OutputTextureUsage() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("outputTextureUsage"))
	return rv
}
func (c CaptureMTL4FXTemporalScaler) OutputWidth() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("outputWidth"))
	return rv
}
func (c CaptureMTL4FXTemporalScaler) PreExposure() float32 {
	rv := objc.SendIfResponds[float32](c.ID, objc.Sel("preExposure"))
	return rv
}
func (c CaptureMTL4FXTemporalScaler) SetPreExposure(value float32) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setPreExposure:"), value)
}
func (c CaptureMTL4FXTemporalScaler) ReactiveMaskContentOffsetX() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("reactiveMaskContentOffsetX"))
	return rv
}
func (c CaptureMTL4FXTemporalScaler) SetReactiveMaskContentOffsetX(value uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setReactiveMaskContentOffsetX:"), value)
}
func (c CaptureMTL4FXTemporalScaler) ReactiveMaskContentOffsetY() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("reactiveMaskContentOffsetY"))
	return rv
}
func (c CaptureMTL4FXTemporalScaler) SetReactiveMaskContentOffsetY(value uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setReactiveMaskContentOffsetY:"), value)
}
func (c CaptureMTL4FXTemporalScaler) ReactiveMaskTexture() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("reactiveMaskTexture"))
	return rv
}
func (c CaptureMTL4FXTemporalScaler) SetReactiveMaskTexture(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setReactiveMaskTexture:"), value)
}
func (c CaptureMTL4FXTemporalScaler) ReactiveMaskTextureFormat() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("reactiveMaskTextureFormat"))
	return rv
}
func (c CaptureMTL4FXTemporalScaler) ReactiveMaskTextureUsage() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("reactiveMaskTextureUsage"))
	return rv
}
func (c CaptureMTL4FXTemporalScaler) ReactiveTextureUsage() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("reactiveTextureUsage"))
	return rv
}
func (c CaptureMTL4FXTemporalScaler) Reset() bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("reset"))
	return rv
}
func (c CaptureMTL4FXTemporalScaler) SetReset(value bool) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setReset:"), value)
}
func (c CaptureMTL4FXTemporalScaler) StreamReference() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("streamReference"))
	return rv
}
func (c CaptureMTL4FXTemporalScaler) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](c.ID, objc.Sel("superclass"))
	return rv
}
func (c CaptureMTL4FXTemporalScaler) TraceContext() GTTraceContextRef {
	rv := objc.SendIfResponds[GTTraceContextRef](c.ID, objc.Sel("traceContext"))
	return GTTraceContextRef(rv)
}
func (c CaptureMTL4FXTemporalScaler) TraceStream() GTTraceStreamRef {
	rv := objc.SendIfResponds[GTTraceStreamRef](c.ID, objc.Sel("traceStream"))
	return GTTraceStreamRef(rv)
}
