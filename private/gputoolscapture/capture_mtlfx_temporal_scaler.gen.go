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

// The class instance for the [CaptureMTLFXTemporalScaler] class.
var (
	_CaptureMTLFXTemporalScalerClass     CaptureMTLFXTemporalScalerClass
	_CaptureMTLFXTemporalScalerClassOnce sync.Once
)

func getCaptureMTLFXTemporalScalerClass() CaptureMTLFXTemporalScalerClass {
	_CaptureMTLFXTemporalScalerClassOnce.Do(func() {
		_CaptureMTLFXTemporalScalerClass = CaptureMTLFXTemporalScalerClass{class: objc.GetClass("CaptureMTLFXTemporalScaler")}
	})
	return _CaptureMTLFXTemporalScalerClass
}

// GetCaptureMTLFXTemporalScalerClass returns the class object for CaptureMTLFXTemporalScaler.
func GetCaptureMTLFXTemporalScalerClass() CaptureMTLFXTemporalScalerClass {
	return getCaptureMTLFXTemporalScalerClass()
}

type CaptureMTLFXTemporalScalerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc CaptureMTLFXTemporalScalerClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc CaptureMTLFXTemporalScalerClass) Alloc() CaptureMTLFXTemporalScaler {
	rv := objc.SendIfResponds[CaptureMTLFXTemporalScaler](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [CaptureMTLFXTemporalScaler.GetBaseObject]
//   - [CaptureMTLFXTemporalScaler.ColorContentOffsetX]
//   - [CaptureMTLFXTemporalScaler.SetColorContentOffsetX]
//   - [CaptureMTLFXTemporalScaler.ColorContentOffsetY]
//   - [CaptureMTLFXTemporalScaler.SetColorContentOffsetY]
//   - [CaptureMTLFXTemporalScaler.ColorTexture]
//   - [CaptureMTLFXTemporalScaler.SetColorTexture]
//   - [CaptureMTLFXTemporalScaler.ColorTextureFormat]
//   - [CaptureMTLFXTemporalScaler.ColorTextureUsage]
//   - [CaptureMTLFXTemporalScaler.DebugTexture]
//   - [CaptureMTLFXTemporalScaler.SetDebugTexture]
//   - [CaptureMTLFXTemporalScaler.DepthContentOffsetX]
//   - [CaptureMTLFXTemporalScaler.SetDepthContentOffsetX]
//   - [CaptureMTLFXTemporalScaler.DepthContentOffsetY]
//   - [CaptureMTLFXTemporalScaler.SetDepthContentOffsetY]
//   - [CaptureMTLFXTemporalScaler.DepthTexture]
//   - [CaptureMTLFXTemporalScaler.SetDepthTexture]
//   - [CaptureMTLFXTemporalScaler.DepthTextureFormat]
//   - [CaptureMTLFXTemporalScaler.DepthTextureUsage]
//   - [CaptureMTLFXTemporalScaler.DilatedMotionVectors]
//   - [CaptureMTLFXTemporalScaler.EncodeToCommandBuffer]
//   - [CaptureMTLFXTemporalScaler.EncodeToCommandQueue]
//   - [CaptureMTLFXTemporalScaler.ExecutionMode]
//   - [CaptureMTLFXTemporalScaler.ExposureTexture]
//   - [CaptureMTLFXTemporalScaler.SetExposureTexture]
//   - [CaptureMTLFXTemporalScaler.Fence]
//   - [CaptureMTLFXTemporalScaler.SetFence]
//   - [CaptureMTLFXTemporalScaler.InputContentHeight]
//   - [CaptureMTLFXTemporalScaler.SetInputContentHeight]
//   - [CaptureMTLFXTemporalScaler.InputContentMaxScale]
//   - [CaptureMTLFXTemporalScaler.InputContentMinScale]
//   - [CaptureMTLFXTemporalScaler.InputContentWidth]
//   - [CaptureMTLFXTemporalScaler.SetInputContentWidth]
//   - [CaptureMTLFXTemporalScaler.InputHeight]
//   - [CaptureMTLFXTemporalScaler.InputWidth]
//   - [CaptureMTLFXTemporalScaler.JitterOffsetX]
//   - [CaptureMTLFXTemporalScaler.SetJitterOffsetX]
//   - [CaptureMTLFXTemporalScaler.JitterOffsetY]
//   - [CaptureMTLFXTemporalScaler.SetJitterOffsetY]
//   - [CaptureMTLFXTemporalScaler.MotionContentOffsetX]
//   - [CaptureMTLFXTemporalScaler.SetMotionContentOffsetX]
//   - [CaptureMTLFXTemporalScaler.MotionContentOffsetY]
//   - [CaptureMTLFXTemporalScaler.SetMotionContentOffsetY]
//   - [CaptureMTLFXTemporalScaler.MotionTexture]
//   - [CaptureMTLFXTemporalScaler.SetMotionTexture]
//   - [CaptureMTLFXTemporalScaler.MotionTextureFormat]
//   - [CaptureMTLFXTemporalScaler.MotionTextureUsage]
//   - [CaptureMTLFXTemporalScaler.MotionVectorScaleX]
//   - [CaptureMTLFXTemporalScaler.SetMotionVectorScaleX]
//   - [CaptureMTLFXTemporalScaler.MotionVectorScaleY]
//   - [CaptureMTLFXTemporalScaler.SetMotionVectorScaleY]
//   - [CaptureMTLFXTemporalScaler.OriginalObject]
//   - [CaptureMTLFXTemporalScaler.OutputHeight]
//   - [CaptureMTLFXTemporalScaler.OutputOffsetX]
//   - [CaptureMTLFXTemporalScaler.SetOutputOffsetX]
//   - [CaptureMTLFXTemporalScaler.OutputOffsetY]
//   - [CaptureMTLFXTemporalScaler.SetOutputOffsetY]
//   - [CaptureMTLFXTemporalScaler.OutputTexture]
//   - [CaptureMTLFXTemporalScaler.SetOutputTexture]
//   - [CaptureMTLFXTemporalScaler.OutputTextureFormat]
//   - [CaptureMTLFXTemporalScaler.OutputTextureUsage]
//   - [CaptureMTLFXTemporalScaler.OutputWidth]
//   - [CaptureMTLFXTemporalScaler.PreExposure]
//   - [CaptureMTLFXTemporalScaler.SetPreExposure]
//   - [CaptureMTLFXTemporalScaler.PreviousJitterOffset]
//   - [CaptureMTLFXTemporalScaler.ReactiveMaskContentOffsetX]
//   - [CaptureMTLFXTemporalScaler.SetReactiveMaskContentOffsetX]
//   - [CaptureMTLFXTemporalScaler.ReactiveMaskContentOffsetY]
//   - [CaptureMTLFXTemporalScaler.SetReactiveMaskContentOffsetY]
//   - [CaptureMTLFXTemporalScaler.ReactiveMaskTexture]
//   - [CaptureMTLFXTemporalScaler.SetReactiveMaskTexture]
//   - [CaptureMTLFXTemporalScaler.ReactiveMaskTextureFormat]
//   - [CaptureMTLFXTemporalScaler.ReactiveMaskTextureUsage]
//   - [CaptureMTLFXTemporalScaler.ReactiveTextureUsage]
//   - [CaptureMTLFXTemporalScaler.Reset]
//   - [CaptureMTLFXTemporalScaler.SetReset]
//   - [CaptureMTLFXTemporalScaler.StreamReference]
//   - [CaptureMTLFXTemporalScaler.Touch]
//   - [CaptureMTLFXTemporalScaler.TraceContext]
//   - [CaptureMTLFXTemporalScaler.TraceStream]
//   - [CaptureMTLFXTemporalScaler.InitWithBaseObjectCaptureDevice]
//   - [CaptureMTLFXTemporalScaler.DebugDescription]
//   - [CaptureMTLFXTemporalScaler.IsDepthReversed]
//   - [CaptureMTLFXTemporalScaler.SetDepthReversed]
//   - [CaptureMTLFXTemporalScaler.Description]
//   - [CaptureMTLFXTemporalScaler.Hash]
//   - [CaptureMTLFXTemporalScaler.Superclass]
type CaptureMTLFXTemporalScaler struct {
	objectivec.Object
}

// CaptureMTLFXTemporalScalerFromID constructs a [CaptureMTLFXTemporalScaler] from an objc.ID.
func CaptureMTLFXTemporalScalerFromID(id objc.ID) CaptureMTLFXTemporalScaler {
	return CaptureMTLFXTemporalScaler{objectivec.Object{ID: id}}
}

// Ensure CaptureMTLFXTemporalScaler implements ICaptureMTLFXTemporalScaler.
var _ ICaptureMTLFXTemporalScaler = CaptureMTLFXTemporalScaler{}

// An interface definition for the [CaptureMTLFXTemporalScaler] class.
//
// # Methods
//
//   - [ICaptureMTLFXTemporalScaler.GetBaseObject]
//   - [ICaptureMTLFXTemporalScaler.ColorContentOffsetX]
//   - [ICaptureMTLFXTemporalScaler.SetColorContentOffsetX]
//   - [ICaptureMTLFXTemporalScaler.ColorContentOffsetY]
//   - [ICaptureMTLFXTemporalScaler.SetColorContentOffsetY]
//   - [ICaptureMTLFXTemporalScaler.ColorTexture]
//   - [ICaptureMTLFXTemporalScaler.SetColorTexture]
//   - [ICaptureMTLFXTemporalScaler.ColorTextureFormat]
//   - [ICaptureMTLFXTemporalScaler.ColorTextureUsage]
//   - [ICaptureMTLFXTemporalScaler.DebugTexture]
//   - [ICaptureMTLFXTemporalScaler.SetDebugTexture]
//   - [ICaptureMTLFXTemporalScaler.DepthContentOffsetX]
//   - [ICaptureMTLFXTemporalScaler.SetDepthContentOffsetX]
//   - [ICaptureMTLFXTemporalScaler.DepthContentOffsetY]
//   - [ICaptureMTLFXTemporalScaler.SetDepthContentOffsetY]
//   - [ICaptureMTLFXTemporalScaler.DepthTexture]
//   - [ICaptureMTLFXTemporalScaler.SetDepthTexture]
//   - [ICaptureMTLFXTemporalScaler.DepthTextureFormat]
//   - [ICaptureMTLFXTemporalScaler.DepthTextureUsage]
//   - [ICaptureMTLFXTemporalScaler.DilatedMotionVectors]
//   - [ICaptureMTLFXTemporalScaler.EncodeToCommandBuffer]
//   - [ICaptureMTLFXTemporalScaler.EncodeToCommandQueue]
//   - [ICaptureMTLFXTemporalScaler.ExecutionMode]
//   - [ICaptureMTLFXTemporalScaler.ExposureTexture]
//   - [ICaptureMTLFXTemporalScaler.SetExposureTexture]
//   - [ICaptureMTLFXTemporalScaler.Fence]
//   - [ICaptureMTLFXTemporalScaler.SetFence]
//   - [ICaptureMTLFXTemporalScaler.InputContentHeight]
//   - [ICaptureMTLFXTemporalScaler.SetInputContentHeight]
//   - [ICaptureMTLFXTemporalScaler.InputContentMaxScale]
//   - [ICaptureMTLFXTemporalScaler.InputContentMinScale]
//   - [ICaptureMTLFXTemporalScaler.InputContentWidth]
//   - [ICaptureMTLFXTemporalScaler.SetInputContentWidth]
//   - [ICaptureMTLFXTemporalScaler.InputHeight]
//   - [ICaptureMTLFXTemporalScaler.InputWidth]
//   - [ICaptureMTLFXTemporalScaler.JitterOffsetX]
//   - [ICaptureMTLFXTemporalScaler.SetJitterOffsetX]
//   - [ICaptureMTLFXTemporalScaler.JitterOffsetY]
//   - [ICaptureMTLFXTemporalScaler.SetJitterOffsetY]
//   - [ICaptureMTLFXTemporalScaler.MotionContentOffsetX]
//   - [ICaptureMTLFXTemporalScaler.SetMotionContentOffsetX]
//   - [ICaptureMTLFXTemporalScaler.MotionContentOffsetY]
//   - [ICaptureMTLFXTemporalScaler.SetMotionContentOffsetY]
//   - [ICaptureMTLFXTemporalScaler.MotionTexture]
//   - [ICaptureMTLFXTemporalScaler.SetMotionTexture]
//   - [ICaptureMTLFXTemporalScaler.MotionTextureFormat]
//   - [ICaptureMTLFXTemporalScaler.MotionTextureUsage]
//   - [ICaptureMTLFXTemporalScaler.MotionVectorScaleX]
//   - [ICaptureMTLFXTemporalScaler.SetMotionVectorScaleX]
//   - [ICaptureMTLFXTemporalScaler.MotionVectorScaleY]
//   - [ICaptureMTLFXTemporalScaler.SetMotionVectorScaleY]
//   - [ICaptureMTLFXTemporalScaler.OriginalObject]
//   - [ICaptureMTLFXTemporalScaler.OutputHeight]
//   - [ICaptureMTLFXTemporalScaler.OutputOffsetX]
//   - [ICaptureMTLFXTemporalScaler.SetOutputOffsetX]
//   - [ICaptureMTLFXTemporalScaler.OutputOffsetY]
//   - [ICaptureMTLFXTemporalScaler.SetOutputOffsetY]
//   - [ICaptureMTLFXTemporalScaler.OutputTexture]
//   - [ICaptureMTLFXTemporalScaler.SetOutputTexture]
//   - [ICaptureMTLFXTemporalScaler.OutputTextureFormat]
//   - [ICaptureMTLFXTemporalScaler.OutputTextureUsage]
//   - [ICaptureMTLFXTemporalScaler.OutputWidth]
//   - [ICaptureMTLFXTemporalScaler.PreExposure]
//   - [ICaptureMTLFXTemporalScaler.SetPreExposure]
//   - [ICaptureMTLFXTemporalScaler.PreviousJitterOffset]
//   - [ICaptureMTLFXTemporalScaler.ReactiveMaskContentOffsetX]
//   - [ICaptureMTLFXTemporalScaler.SetReactiveMaskContentOffsetX]
//   - [ICaptureMTLFXTemporalScaler.ReactiveMaskContentOffsetY]
//   - [ICaptureMTLFXTemporalScaler.SetReactiveMaskContentOffsetY]
//   - [ICaptureMTLFXTemporalScaler.ReactiveMaskTexture]
//   - [ICaptureMTLFXTemporalScaler.SetReactiveMaskTexture]
//   - [ICaptureMTLFXTemporalScaler.ReactiveMaskTextureFormat]
//   - [ICaptureMTLFXTemporalScaler.ReactiveMaskTextureUsage]
//   - [ICaptureMTLFXTemporalScaler.ReactiveTextureUsage]
//   - [ICaptureMTLFXTemporalScaler.Reset]
//   - [ICaptureMTLFXTemporalScaler.SetReset]
//   - [ICaptureMTLFXTemporalScaler.StreamReference]
//   - [ICaptureMTLFXTemporalScaler.Touch]
//   - [ICaptureMTLFXTemporalScaler.TraceContext]
//   - [ICaptureMTLFXTemporalScaler.TraceStream]
//   - [ICaptureMTLFXTemporalScaler.InitWithBaseObjectCaptureDevice]
//   - [ICaptureMTLFXTemporalScaler.DebugDescription]
//   - [ICaptureMTLFXTemporalScaler.IsDepthReversed]
//   - [ICaptureMTLFXTemporalScaler.SetDepthReversed]
//   - [ICaptureMTLFXTemporalScaler.Description]
//   - [ICaptureMTLFXTemporalScaler.Hash]
//   - [ICaptureMTLFXTemporalScaler.Superclass]
type ICaptureMTLFXTemporalScaler interface {
	objectivec.IObject

	// Topic: Methods

	GetBaseObject() unsafe.Pointer
	ColorContentOffsetX() uint64
	SetColorContentOffsetX(value uint64)
	ColorContentOffsetY() uint64
	SetColorContentOffsetY(value uint64)
	ColorTexture() unsafe.Pointer
	SetColorTexture(value unsafe.Pointer)
	ColorTextureFormat() uint64
	ColorTextureUsage() uint64
	DebugTexture() unsafe.Pointer
	SetDebugTexture(value unsafe.Pointer)
	DepthContentOffsetX() uint64
	SetDepthContentOffsetX(value uint64)
	DepthContentOffsetY() uint64
	SetDepthContentOffsetY(value uint64)
	DepthTexture() unsafe.Pointer
	SetDepthTexture(value unsafe.Pointer)
	DepthTextureFormat() uint64
	DepthTextureUsage() uint64
	DilatedMotionVectors() unsafe.Pointer
	EncodeToCommandBuffer(buffer objectivec.IObject)
	EncodeToCommandQueue(queue objectivec.IObject)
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
	StreamReference() uint64
	Touch()
	TraceContext() GTTraceContextRef
	TraceStream() GTTraceStreamRef
	InitWithBaseObjectCaptureDevice(object objectivec.IObject, device objectivec.IObject) CaptureMTLFXTemporalScaler
	DebugDescription() string
	IsDepthReversed() bool
	SetDepthReversed(value bool)
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (c CaptureMTLFXTemporalScaler) Init() CaptureMTLFXTemporalScaler {
	rv := objc.SendIfResponds[CaptureMTLFXTemporalScaler](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c CaptureMTLFXTemporalScaler) Autorelease() CaptureMTLFXTemporalScaler {
	rv := objc.SendIfResponds[CaptureMTLFXTemporalScaler](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewCaptureMTLFXTemporalScaler creates a new CaptureMTLFXTemporalScaler instance.
func NewCaptureMTLFXTemporalScaler() CaptureMTLFXTemporalScaler {
	class := getCaptureMTLFXTemporalScalerClass()
	rv := objc.SendIfResponds[CaptureMTLFXTemporalScaler](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewCaptureMTLFXTemporalScalerWithBaseObjectCaptureDevice(object objectivec.IObject, device objectivec.IObject) CaptureMTLFXTemporalScaler {
	instance := getCaptureMTLFXTemporalScalerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBaseObject:captureDevice:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return CaptureMTLFXTemporalScaler{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBaseObject:captureDevice:"), object, device)
	return CaptureMTLFXTemporalScalerFromID(rv)
}

func (c CaptureMTLFXTemporalScaler) EncodeToCommandBuffer(buffer objectivec.IObject) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("encodeToCommandBuffer:"), buffer)
}
func (c CaptureMTLFXTemporalScaler) EncodeToCommandQueue(queue objectivec.IObject) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("encodeToCommandQueue:"), queue)
}
func (c CaptureMTLFXTemporalScaler) OriginalObject() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("originalObject"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLFXTemporalScaler) Touch() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("touch"))
}
func (c CaptureMTLFXTemporalScaler) InitWithBaseObjectCaptureDevice(object objectivec.IObject, device objectivec.IObject) CaptureMTLFXTemporalScaler {
	rv := objc.SendIfResponds[CaptureMTLFXTemporalScaler](c.ID, objc.Sel("initWithBaseObject:captureDevice:"), object, device)
	return rv
}

func (c CaptureMTLFXTemporalScaler) GetBaseObject() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("baseObject"))
	return rv
}
func (c CaptureMTLFXTemporalScaler) ColorContentOffsetX() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("colorContentOffsetX"))
	return rv
}
func (c CaptureMTLFXTemporalScaler) SetColorContentOffsetX(value uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setColorContentOffsetX:"), value)
}
func (c CaptureMTLFXTemporalScaler) ColorContentOffsetY() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("colorContentOffsetY"))
	return rv
}
func (c CaptureMTLFXTemporalScaler) SetColorContentOffsetY(value uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setColorContentOffsetY:"), value)
}
func (c CaptureMTLFXTemporalScaler) ColorTexture() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("colorTexture"))
	return rv
}
func (c CaptureMTLFXTemporalScaler) SetColorTexture(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setColorTexture:"), value)
}
func (c CaptureMTLFXTemporalScaler) ColorTextureFormat() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("colorTextureFormat"))
	return rv
}
func (c CaptureMTLFXTemporalScaler) ColorTextureUsage() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("colorTextureUsage"))
	return rv
}
func (c CaptureMTLFXTemporalScaler) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLFXTemporalScaler) DebugTexture() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("debugTexture"))
	return rv
}
func (c CaptureMTLFXTemporalScaler) SetDebugTexture(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setDebugTexture:"), value)
}
func (c CaptureMTLFXTemporalScaler) DepthContentOffsetX() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("depthContentOffsetX"))
	return rv
}
func (c CaptureMTLFXTemporalScaler) SetDepthContentOffsetX(value uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setDepthContentOffsetX:"), value)
}
func (c CaptureMTLFXTemporalScaler) DepthContentOffsetY() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("depthContentOffsetY"))
	return rv
}
func (c CaptureMTLFXTemporalScaler) SetDepthContentOffsetY(value uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setDepthContentOffsetY:"), value)
}
func (c CaptureMTLFXTemporalScaler) IsDepthReversed() bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("isDepthReversed"))
	return rv
}
func (c CaptureMTLFXTemporalScaler) SetDepthReversed(value bool) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setDepthReversed:"), value)
}
func (c CaptureMTLFXTemporalScaler) DepthTexture() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("depthTexture"))
	return rv
}
func (c CaptureMTLFXTemporalScaler) SetDepthTexture(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setDepthTexture:"), value)
}
func (c CaptureMTLFXTemporalScaler) DepthTextureFormat() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("depthTextureFormat"))
	return rv
}
func (c CaptureMTLFXTemporalScaler) DepthTextureUsage() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("depthTextureUsage"))
	return rv
}
func (c CaptureMTLFXTemporalScaler) Description() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLFXTemporalScaler) DilatedMotionVectors() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("dilatedMotionVectors"))
	return rv
}
func (c CaptureMTLFXTemporalScaler) ExecutionMode() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("executionMode"))
	return rv
}
func (c CaptureMTLFXTemporalScaler) ExposureTexture() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("exposureTexture"))
	return rv
}
func (c CaptureMTLFXTemporalScaler) SetExposureTexture(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setExposureTexture:"), value)
}
func (c CaptureMTLFXTemporalScaler) Fence() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("fence"))
	return rv
}
func (c CaptureMTLFXTemporalScaler) SetFence(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setFence:"), value)
}
func (c CaptureMTLFXTemporalScaler) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("hash"))
	return rv
}
func (c CaptureMTLFXTemporalScaler) InputContentHeight() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("inputContentHeight"))
	return rv
}
func (c CaptureMTLFXTemporalScaler) SetInputContentHeight(value uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setInputContentHeight:"), value)
}
func (c CaptureMTLFXTemporalScaler) InputContentMaxScale() float32 {
	rv := objc.SendIfResponds[float32](c.ID, objc.Sel("inputContentMaxScale"))
	return rv
}
func (c CaptureMTLFXTemporalScaler) InputContentMinScale() float32 {
	rv := objc.SendIfResponds[float32](c.ID, objc.Sel("inputContentMinScale"))
	return rv
}
func (c CaptureMTLFXTemporalScaler) InputContentWidth() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("inputContentWidth"))
	return rv
}
func (c CaptureMTLFXTemporalScaler) SetInputContentWidth(value uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setInputContentWidth:"), value)
}
func (c CaptureMTLFXTemporalScaler) InputHeight() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("inputHeight"))
	return rv
}
func (c CaptureMTLFXTemporalScaler) InputWidth() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("inputWidth"))
	return rv
}
func (c CaptureMTLFXTemporalScaler) JitterOffsetX() float32 {
	rv := objc.SendIfResponds[float32](c.ID, objc.Sel("jitterOffsetX"))
	return rv
}
func (c CaptureMTLFXTemporalScaler) SetJitterOffsetX(value float32) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setJitterOffsetX:"), value)
}
func (c CaptureMTLFXTemporalScaler) JitterOffsetY() float32 {
	rv := objc.SendIfResponds[float32](c.ID, objc.Sel("jitterOffsetY"))
	return rv
}
func (c CaptureMTLFXTemporalScaler) SetJitterOffsetY(value float32) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setJitterOffsetY:"), value)
}
func (c CaptureMTLFXTemporalScaler) MotionContentOffsetX() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("motionContentOffsetX"))
	return rv
}
func (c CaptureMTLFXTemporalScaler) SetMotionContentOffsetX(value uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setMotionContentOffsetX:"), value)
}
func (c CaptureMTLFXTemporalScaler) MotionContentOffsetY() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("motionContentOffsetY"))
	return rv
}
func (c CaptureMTLFXTemporalScaler) SetMotionContentOffsetY(value uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setMotionContentOffsetY:"), value)
}
func (c CaptureMTLFXTemporalScaler) MotionTexture() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("motionTexture"))
	return rv
}
func (c CaptureMTLFXTemporalScaler) SetMotionTexture(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setMotionTexture:"), value)
}
func (c CaptureMTLFXTemporalScaler) MotionTextureFormat() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("motionTextureFormat"))
	return rv
}
func (c CaptureMTLFXTemporalScaler) MotionTextureUsage() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("motionTextureUsage"))
	return rv
}
func (c CaptureMTLFXTemporalScaler) MotionVectorScaleX() float32 {
	rv := objc.SendIfResponds[float32](c.ID, objc.Sel("motionVectorScaleX"))
	return rv
}
func (c CaptureMTLFXTemporalScaler) SetMotionVectorScaleX(value float32) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setMotionVectorScaleX:"), value)
}
func (c CaptureMTLFXTemporalScaler) MotionVectorScaleY() float32 {
	rv := objc.SendIfResponds[float32](c.ID, objc.Sel("motionVectorScaleY"))
	return rv
}
func (c CaptureMTLFXTemporalScaler) SetMotionVectorScaleY(value float32) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setMotionVectorScaleY:"), value)
}
func (c CaptureMTLFXTemporalScaler) OutputHeight() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("outputHeight"))
	return rv
}
func (c CaptureMTLFXTemporalScaler) OutputOffsetX() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("outputOffsetX"))
	return rv
}
func (c CaptureMTLFXTemporalScaler) SetOutputOffsetX(value uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setOutputOffsetX:"), value)
}
func (c CaptureMTLFXTemporalScaler) OutputOffsetY() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("outputOffsetY"))
	return rv
}
func (c CaptureMTLFXTemporalScaler) SetOutputOffsetY(value uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setOutputOffsetY:"), value)
}
func (c CaptureMTLFXTemporalScaler) OutputTexture() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("outputTexture"))
	return rv
}
func (c CaptureMTLFXTemporalScaler) SetOutputTexture(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setOutputTexture:"), value)
}
func (c CaptureMTLFXTemporalScaler) OutputTextureFormat() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("outputTextureFormat"))
	return rv
}
func (c CaptureMTLFXTemporalScaler) OutputTextureUsage() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("outputTextureUsage"))
	return rv
}
func (c CaptureMTLFXTemporalScaler) OutputWidth() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("outputWidth"))
	return rv
}
func (c CaptureMTLFXTemporalScaler) PreExposure() float32 {
	rv := objc.SendIfResponds[float32](c.ID, objc.Sel("preExposure"))
	return rv
}
func (c CaptureMTLFXTemporalScaler) SetPreExposure(value float32) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setPreExposure:"), value)
}
func (c CaptureMTLFXTemporalScaler) PreviousJitterOffset() corefoundation.CGPoint {
	rv := objc.SendIfResponds[corefoundation.CGPoint](c.ID, objc.Sel("previousJitterOffset"))
	return corefoundation.CGPoint(rv)
}
func (c CaptureMTLFXTemporalScaler) ReactiveMaskContentOffsetX() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("reactiveMaskContentOffsetX"))
	return rv
}
func (c CaptureMTLFXTemporalScaler) SetReactiveMaskContentOffsetX(value uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setReactiveMaskContentOffsetX:"), value)
}
func (c CaptureMTLFXTemporalScaler) ReactiveMaskContentOffsetY() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("reactiveMaskContentOffsetY"))
	return rv
}
func (c CaptureMTLFXTemporalScaler) SetReactiveMaskContentOffsetY(value uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setReactiveMaskContentOffsetY:"), value)
}
func (c CaptureMTLFXTemporalScaler) ReactiveMaskTexture() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("reactiveMaskTexture"))
	return rv
}
func (c CaptureMTLFXTemporalScaler) SetReactiveMaskTexture(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setReactiveMaskTexture:"), value)
}
func (c CaptureMTLFXTemporalScaler) ReactiveMaskTextureFormat() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("reactiveMaskTextureFormat"))
	return rv
}
func (c CaptureMTLFXTemporalScaler) ReactiveMaskTextureUsage() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("reactiveMaskTextureUsage"))
	return rv
}
func (c CaptureMTLFXTemporalScaler) ReactiveTextureUsage() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("reactiveTextureUsage"))
	return rv
}
func (c CaptureMTLFXTemporalScaler) Reset() bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("reset"))
	return rv
}
func (c CaptureMTLFXTemporalScaler) SetReset(value bool) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setReset:"), value)
}
func (c CaptureMTLFXTemporalScaler) StreamReference() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("streamReference"))
	return rv
}
func (c CaptureMTLFXTemporalScaler) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](c.ID, objc.Sel("superclass"))
	return rv
}
func (c CaptureMTLFXTemporalScaler) TraceContext() GTTraceContextRef {
	rv := objc.SendIfResponds[GTTraceContextRef](c.ID, objc.Sel("traceContext"))
	return GTTraceContextRef(rv)
}
func (c CaptureMTLFXTemporalScaler) TraceStream() GTTraceStreamRef {
	rv := objc.SendIfResponds[GTTraceStreamRef](c.ID, objc.Sel("traceStream"))
	return GTTraceStreamRef(rv)
}
