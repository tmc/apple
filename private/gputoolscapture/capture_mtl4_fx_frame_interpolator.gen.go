// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [CaptureMTL4FXFrameInterpolator] class.
var (
	_CaptureMTL4FXFrameInterpolatorClass     CaptureMTL4FXFrameInterpolatorClass
	_CaptureMTL4FXFrameInterpolatorClassOnce sync.Once
)

func getCaptureMTL4FXFrameInterpolatorClass() CaptureMTL4FXFrameInterpolatorClass {
	_CaptureMTL4FXFrameInterpolatorClassOnce.Do(func() {
		_CaptureMTL4FXFrameInterpolatorClass = CaptureMTL4FXFrameInterpolatorClass{class: objc.GetClass("CaptureMTL4FXFrameInterpolator")}
	})
	return _CaptureMTL4FXFrameInterpolatorClass
}

// GetCaptureMTL4FXFrameInterpolatorClass returns the class object for CaptureMTL4FXFrameInterpolator.
func GetCaptureMTL4FXFrameInterpolatorClass() CaptureMTL4FXFrameInterpolatorClass {
	return getCaptureMTL4FXFrameInterpolatorClass()
}

type CaptureMTL4FXFrameInterpolatorClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc CaptureMTL4FXFrameInterpolatorClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc CaptureMTL4FXFrameInterpolatorClass) Alloc() CaptureMTL4FXFrameInterpolator {
	rv := objc.SendIfResponds[CaptureMTL4FXFrameInterpolator](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [CaptureMTL4FXFrameInterpolator.AspectRatio]
//   - [CaptureMTL4FXFrameInterpolator.SetAspectRatio]
//   - [CaptureMTL4FXFrameInterpolator.GetBaseObject]
//   - [CaptureMTL4FXFrameInterpolator.ColorTexture]
//   - [CaptureMTL4FXFrameInterpolator.SetColorTexture]
//   - [CaptureMTL4FXFrameInterpolator.ColorTextureBarrierStages]
//   - [CaptureMTL4FXFrameInterpolator.SetColorTextureBarrierStages]
//   - [CaptureMTL4FXFrameInterpolator.ColorTextureFormat]
//   - [CaptureMTL4FXFrameInterpolator.ColorTextureUsage]
//   - [CaptureMTL4FXFrameInterpolator.ContentHeight]
//   - [CaptureMTL4FXFrameInterpolator.SetContentHeight]
//   - [CaptureMTL4FXFrameInterpolator.ContentWidth]
//   - [CaptureMTL4FXFrameInterpolator.SetContentWidth]
//   - [CaptureMTL4FXFrameInterpolator.DebugTexture]
//   - [CaptureMTL4FXFrameInterpolator.SetDebugTexture]
//   - [CaptureMTL4FXFrameInterpolator.DeltaTime]
//   - [CaptureMTL4FXFrameInterpolator.SetDeltaTime]
//   - [CaptureMTL4FXFrameInterpolator.DepthContentOffsetX]
//   - [CaptureMTL4FXFrameInterpolator.SetDepthContentOffsetX]
//   - [CaptureMTL4FXFrameInterpolator.DepthContentOffsetY]
//   - [CaptureMTL4FXFrameInterpolator.SetDepthContentOffsetY]
//   - [CaptureMTL4FXFrameInterpolator.DepthTexture]
//   - [CaptureMTL4FXFrameInterpolator.SetDepthTexture]
//   - [CaptureMTL4FXFrameInterpolator.DepthTextureFormat]
//   - [CaptureMTL4FXFrameInterpolator.DepthTextureUsage]
//   - [CaptureMTL4FXFrameInterpolator.DistortionHeight]
//   - [CaptureMTL4FXFrameInterpolator.SetDistortionHeight]
//   - [CaptureMTL4FXFrameInterpolator.DistortionOffsetX]
//   - [CaptureMTL4FXFrameInterpolator.SetDistortionOffsetX]
//   - [CaptureMTL4FXFrameInterpolator.DistortionOffsetY]
//   - [CaptureMTL4FXFrameInterpolator.SetDistortionOffsetY]
//   - [CaptureMTL4FXFrameInterpolator.DistortionTexture]
//   - [CaptureMTL4FXFrameInterpolator.SetDistortionTexture]
//   - [CaptureMTL4FXFrameInterpolator.DistortionWidth]
//   - [CaptureMTL4FXFrameInterpolator.SetDistortionWidth]
//   - [CaptureMTL4FXFrameInterpolator.EncodeToCommandBuffer]
//   - [CaptureMTL4FXFrameInterpolator.FarPlane]
//   - [CaptureMTL4FXFrameInterpolator.SetFarPlane]
//   - [CaptureMTL4FXFrameInterpolator.Fence]
//   - [CaptureMTL4FXFrameInterpolator.SetFence]
//   - [CaptureMTL4FXFrameInterpolator.FieldOfView]
//   - [CaptureMTL4FXFrameInterpolator.SetFieldOfView]
//   - [CaptureMTL4FXFrameInterpolator.InputHeight]
//   - [CaptureMTL4FXFrameInterpolator.InputWidth]
//   - [CaptureMTL4FXFrameInterpolator.JitterOffsetX]
//   - [CaptureMTL4FXFrameInterpolator.SetJitterOffsetX]
//   - [CaptureMTL4FXFrameInterpolator.JitterOffsetY]
//   - [CaptureMTL4FXFrameInterpolator.SetJitterOffsetY]
//   - [CaptureMTL4FXFrameInterpolator.MotionContentOffsetX]
//   - [CaptureMTL4FXFrameInterpolator.SetMotionContentOffsetX]
//   - [CaptureMTL4FXFrameInterpolator.MotionContentOffsetY]
//   - [CaptureMTL4FXFrameInterpolator.SetMotionContentOffsetY]
//   - [CaptureMTL4FXFrameInterpolator.MotionTexture]
//   - [CaptureMTL4FXFrameInterpolator.SetMotionTexture]
//   - [CaptureMTL4FXFrameInterpolator.MotionTextureFormat]
//   - [CaptureMTL4FXFrameInterpolator.MotionTextureUsage]
//   - [CaptureMTL4FXFrameInterpolator.MotionVectorScaleX]
//   - [CaptureMTL4FXFrameInterpolator.SetMotionVectorScaleX]
//   - [CaptureMTL4FXFrameInterpolator.MotionVectorScaleY]
//   - [CaptureMTL4FXFrameInterpolator.SetMotionVectorScaleY]
//   - [CaptureMTL4FXFrameInterpolator.NearPlane]
//   - [CaptureMTL4FXFrameInterpolator.SetNearPlane]
//   - [CaptureMTL4FXFrameInterpolator.OriginalObject]
//   - [CaptureMTL4FXFrameInterpolator.OutputHeight]
//   - [CaptureMTL4FXFrameInterpolator.OutputOffsetX]
//   - [CaptureMTL4FXFrameInterpolator.SetOutputOffsetX]
//   - [CaptureMTL4FXFrameInterpolator.OutputOffsetY]
//   - [CaptureMTL4FXFrameInterpolator.SetOutputOffsetY]
//   - [CaptureMTL4FXFrameInterpolator.OutputTexture]
//   - [CaptureMTL4FXFrameInterpolator.SetOutputTexture]
//   - [CaptureMTL4FXFrameInterpolator.OutputTextureBarrierStages]
//   - [CaptureMTL4FXFrameInterpolator.OutputTextureFormat]
//   - [CaptureMTL4FXFrameInterpolator.OutputTextureUsage]
//   - [CaptureMTL4FXFrameInterpolator.OutputWidth]
//   - [CaptureMTL4FXFrameInterpolator.PrevColorTexture]
//   - [CaptureMTL4FXFrameInterpolator.SetPrevColorTexture]
//   - [CaptureMTL4FXFrameInterpolator.Reset]
//   - [CaptureMTL4FXFrameInterpolator.ShouldResetHistory]
//   - [CaptureMTL4FXFrameInterpolator.SetShouldResetHistory]
//   - [CaptureMTL4FXFrameInterpolator.StreamReference]
//   - [CaptureMTL4FXFrameInterpolator.Touch]
//   - [CaptureMTL4FXFrameInterpolator.TraceContext]
//   - [CaptureMTL4FXFrameInterpolator.TraceStream]
//   - [CaptureMTL4FXFrameInterpolator.UiTexture]
//   - [CaptureMTL4FXFrameInterpolator.SetUITexture]
//   - [CaptureMTL4FXFrameInterpolator.UiTextureFormat]
//   - [CaptureMTL4FXFrameInterpolator.UiTextureUsage]
//   - [CaptureMTL4FXFrameInterpolator.InitWithBaseObjectCaptureDeviceCaptureCompiler]
//   - [CaptureMTL4FXFrameInterpolator.DebugDescription]
//   - [CaptureMTL4FXFrameInterpolator.IsDepthReversed]
//   - [CaptureMTL4FXFrameInterpolator.SetDepthReversed]
//   - [CaptureMTL4FXFrameInterpolator.Description]
//   - [CaptureMTL4FXFrameInterpolator.Hash]
//   - [CaptureMTL4FXFrameInterpolator.Superclass]
//   - [CaptureMTL4FXFrameInterpolator.IsUITextureComposited]
//   - [CaptureMTL4FXFrameInterpolator.SetIsUITextureComposited]
type CaptureMTL4FXFrameInterpolator struct {
	objectivec.Object
}

// CaptureMTL4FXFrameInterpolatorFromID constructs a [CaptureMTL4FXFrameInterpolator] from an objc.ID.
func CaptureMTL4FXFrameInterpolatorFromID(id objc.ID) CaptureMTL4FXFrameInterpolator {
	return CaptureMTL4FXFrameInterpolator{objectivec.Object{ID: id}}
}

// Ensure CaptureMTL4FXFrameInterpolator implements ICaptureMTL4FXFrameInterpolator.
var _ ICaptureMTL4FXFrameInterpolator = CaptureMTL4FXFrameInterpolator{}

// An interface definition for the [CaptureMTL4FXFrameInterpolator] class.
//
// # Methods
//
//   - [ICaptureMTL4FXFrameInterpolator.AspectRatio]
//   - [ICaptureMTL4FXFrameInterpolator.SetAspectRatio]
//   - [ICaptureMTL4FXFrameInterpolator.GetBaseObject]
//   - [ICaptureMTL4FXFrameInterpolator.ColorTexture]
//   - [ICaptureMTL4FXFrameInterpolator.SetColorTexture]
//   - [ICaptureMTL4FXFrameInterpolator.ColorTextureBarrierStages]
//   - [ICaptureMTL4FXFrameInterpolator.SetColorTextureBarrierStages]
//   - [ICaptureMTL4FXFrameInterpolator.ColorTextureFormat]
//   - [ICaptureMTL4FXFrameInterpolator.ColorTextureUsage]
//   - [ICaptureMTL4FXFrameInterpolator.ContentHeight]
//   - [ICaptureMTL4FXFrameInterpolator.SetContentHeight]
//   - [ICaptureMTL4FXFrameInterpolator.ContentWidth]
//   - [ICaptureMTL4FXFrameInterpolator.SetContentWidth]
//   - [ICaptureMTL4FXFrameInterpolator.DebugTexture]
//   - [ICaptureMTL4FXFrameInterpolator.SetDebugTexture]
//   - [ICaptureMTL4FXFrameInterpolator.DeltaTime]
//   - [ICaptureMTL4FXFrameInterpolator.SetDeltaTime]
//   - [ICaptureMTL4FXFrameInterpolator.DepthContentOffsetX]
//   - [ICaptureMTL4FXFrameInterpolator.SetDepthContentOffsetX]
//   - [ICaptureMTL4FXFrameInterpolator.DepthContentOffsetY]
//   - [ICaptureMTL4FXFrameInterpolator.SetDepthContentOffsetY]
//   - [ICaptureMTL4FXFrameInterpolator.DepthTexture]
//   - [ICaptureMTL4FXFrameInterpolator.SetDepthTexture]
//   - [ICaptureMTL4FXFrameInterpolator.DepthTextureFormat]
//   - [ICaptureMTL4FXFrameInterpolator.DepthTextureUsage]
//   - [ICaptureMTL4FXFrameInterpolator.DistortionHeight]
//   - [ICaptureMTL4FXFrameInterpolator.SetDistortionHeight]
//   - [ICaptureMTL4FXFrameInterpolator.DistortionOffsetX]
//   - [ICaptureMTL4FXFrameInterpolator.SetDistortionOffsetX]
//   - [ICaptureMTL4FXFrameInterpolator.DistortionOffsetY]
//   - [ICaptureMTL4FXFrameInterpolator.SetDistortionOffsetY]
//   - [ICaptureMTL4FXFrameInterpolator.DistortionTexture]
//   - [ICaptureMTL4FXFrameInterpolator.SetDistortionTexture]
//   - [ICaptureMTL4FXFrameInterpolator.DistortionWidth]
//   - [ICaptureMTL4FXFrameInterpolator.SetDistortionWidth]
//   - [ICaptureMTL4FXFrameInterpolator.EncodeToCommandBuffer]
//   - [ICaptureMTL4FXFrameInterpolator.FarPlane]
//   - [ICaptureMTL4FXFrameInterpolator.SetFarPlane]
//   - [ICaptureMTL4FXFrameInterpolator.Fence]
//   - [ICaptureMTL4FXFrameInterpolator.SetFence]
//   - [ICaptureMTL4FXFrameInterpolator.FieldOfView]
//   - [ICaptureMTL4FXFrameInterpolator.SetFieldOfView]
//   - [ICaptureMTL4FXFrameInterpolator.InputHeight]
//   - [ICaptureMTL4FXFrameInterpolator.InputWidth]
//   - [ICaptureMTL4FXFrameInterpolator.JitterOffsetX]
//   - [ICaptureMTL4FXFrameInterpolator.SetJitterOffsetX]
//   - [ICaptureMTL4FXFrameInterpolator.JitterOffsetY]
//   - [ICaptureMTL4FXFrameInterpolator.SetJitterOffsetY]
//   - [ICaptureMTL4FXFrameInterpolator.MotionContentOffsetX]
//   - [ICaptureMTL4FXFrameInterpolator.SetMotionContentOffsetX]
//   - [ICaptureMTL4FXFrameInterpolator.MotionContentOffsetY]
//   - [ICaptureMTL4FXFrameInterpolator.SetMotionContentOffsetY]
//   - [ICaptureMTL4FXFrameInterpolator.MotionTexture]
//   - [ICaptureMTL4FXFrameInterpolator.SetMotionTexture]
//   - [ICaptureMTL4FXFrameInterpolator.MotionTextureFormat]
//   - [ICaptureMTL4FXFrameInterpolator.MotionTextureUsage]
//   - [ICaptureMTL4FXFrameInterpolator.MotionVectorScaleX]
//   - [ICaptureMTL4FXFrameInterpolator.SetMotionVectorScaleX]
//   - [ICaptureMTL4FXFrameInterpolator.MotionVectorScaleY]
//   - [ICaptureMTL4FXFrameInterpolator.SetMotionVectorScaleY]
//   - [ICaptureMTL4FXFrameInterpolator.NearPlane]
//   - [ICaptureMTL4FXFrameInterpolator.SetNearPlane]
//   - [ICaptureMTL4FXFrameInterpolator.OriginalObject]
//   - [ICaptureMTL4FXFrameInterpolator.OutputHeight]
//   - [ICaptureMTL4FXFrameInterpolator.OutputOffsetX]
//   - [ICaptureMTL4FXFrameInterpolator.SetOutputOffsetX]
//   - [ICaptureMTL4FXFrameInterpolator.OutputOffsetY]
//   - [ICaptureMTL4FXFrameInterpolator.SetOutputOffsetY]
//   - [ICaptureMTL4FXFrameInterpolator.OutputTexture]
//   - [ICaptureMTL4FXFrameInterpolator.SetOutputTexture]
//   - [ICaptureMTL4FXFrameInterpolator.OutputTextureBarrierStages]
//   - [ICaptureMTL4FXFrameInterpolator.OutputTextureFormat]
//   - [ICaptureMTL4FXFrameInterpolator.OutputTextureUsage]
//   - [ICaptureMTL4FXFrameInterpolator.OutputWidth]
//   - [ICaptureMTL4FXFrameInterpolator.PrevColorTexture]
//   - [ICaptureMTL4FXFrameInterpolator.SetPrevColorTexture]
//   - [ICaptureMTL4FXFrameInterpolator.Reset]
//   - [ICaptureMTL4FXFrameInterpolator.ShouldResetHistory]
//   - [ICaptureMTL4FXFrameInterpolator.SetShouldResetHistory]
//   - [ICaptureMTL4FXFrameInterpolator.StreamReference]
//   - [ICaptureMTL4FXFrameInterpolator.Touch]
//   - [ICaptureMTL4FXFrameInterpolator.TraceContext]
//   - [ICaptureMTL4FXFrameInterpolator.TraceStream]
//   - [ICaptureMTL4FXFrameInterpolator.UiTexture]
//   - [ICaptureMTL4FXFrameInterpolator.SetUITexture]
//   - [ICaptureMTL4FXFrameInterpolator.UiTextureFormat]
//   - [ICaptureMTL4FXFrameInterpolator.UiTextureUsage]
//   - [ICaptureMTL4FXFrameInterpolator.InitWithBaseObjectCaptureDeviceCaptureCompiler]
//   - [ICaptureMTL4FXFrameInterpolator.DebugDescription]
//   - [ICaptureMTL4FXFrameInterpolator.IsDepthReversed]
//   - [ICaptureMTL4FXFrameInterpolator.SetDepthReversed]
//   - [ICaptureMTL4FXFrameInterpolator.Description]
//   - [ICaptureMTL4FXFrameInterpolator.Hash]
//   - [ICaptureMTL4FXFrameInterpolator.Superclass]
//   - [ICaptureMTL4FXFrameInterpolator.IsUITextureComposited]
//   - [ICaptureMTL4FXFrameInterpolator.SetIsUITextureComposited]
type ICaptureMTL4FXFrameInterpolator interface {
	objectivec.IObject

	// Topic: Methods

	AspectRatio() float32
	SetAspectRatio(value float32)
	GetBaseObject() unsafe.Pointer
	ColorTexture() unsafe.Pointer
	SetColorTexture(value unsafe.Pointer)
	ColorTextureBarrierStages() uint64
	SetColorTextureBarrierStages(value uint64)
	ColorTextureFormat() uint64
	ColorTextureUsage() uint64
	ContentHeight() uint64
	SetContentHeight(value uint64)
	ContentWidth() uint64
	SetContentWidth(value uint64)
	DebugTexture() unsafe.Pointer
	SetDebugTexture(value unsafe.Pointer)
	DeltaTime() float32
	SetDeltaTime(value float32)
	DepthContentOffsetX() uint64
	SetDepthContentOffsetX(value uint64)
	DepthContentOffsetY() uint64
	SetDepthContentOffsetY(value uint64)
	DepthTexture() unsafe.Pointer
	SetDepthTexture(value unsafe.Pointer)
	DepthTextureFormat() uint64
	DepthTextureUsage() uint64
	DistortionHeight() uint64
	SetDistortionHeight(value uint64)
	DistortionOffsetX() uint64
	SetDistortionOffsetX(value uint64)
	DistortionOffsetY() uint64
	SetDistortionOffsetY(value uint64)
	DistortionTexture() unsafe.Pointer
	SetDistortionTexture(value unsafe.Pointer)
	DistortionWidth() uint64
	SetDistortionWidth(value uint64)
	EncodeToCommandBuffer(buffer objectivec.IObject)
	FarPlane() float32
	SetFarPlane(value float32)
	Fence() unsafe.Pointer
	SetFence(value unsafe.Pointer)
	FieldOfView() float32
	SetFieldOfView(value float32)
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
	NearPlane() float32
	SetNearPlane(value float32)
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
	PrevColorTexture() unsafe.Pointer
	SetPrevColorTexture(value unsafe.Pointer)
	Reset() bool
	ShouldResetHistory() bool
	SetShouldResetHistory(value bool)
	StreamReference() uint64
	Touch()
	TraceContext() GTTraceContextRef
	TraceStream() GTTraceStreamRef
	UiTexture() unsafe.Pointer
	SetUITexture(value unsafe.Pointer)
	UiTextureFormat() uint64
	UiTextureUsage() uint64
	InitWithBaseObjectCaptureDeviceCaptureCompiler(object objectivec.IObject, device objectivec.IObject, compiler objectivec.IObject) CaptureMTL4FXFrameInterpolator
	DebugDescription() string
	IsDepthReversed() bool
	SetDepthReversed(value bool)
	Description() string
	Hash() uint64
	Superclass() objc.Class
	IsUITextureComposited() bool
	SetIsUITextureComposited(value bool)
}

// Init initializes the instance.
func (c CaptureMTL4FXFrameInterpolator) Init() CaptureMTL4FXFrameInterpolator {
	rv := objc.SendIfResponds[CaptureMTL4FXFrameInterpolator](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c CaptureMTL4FXFrameInterpolator) Autorelease() CaptureMTL4FXFrameInterpolator {
	rv := objc.SendIfResponds[CaptureMTL4FXFrameInterpolator](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewCaptureMTL4FXFrameInterpolator creates a new CaptureMTL4FXFrameInterpolator instance.
func NewCaptureMTL4FXFrameInterpolator() CaptureMTL4FXFrameInterpolator {
	class := getCaptureMTL4FXFrameInterpolatorClass()
	rv := objc.SendIfResponds[CaptureMTL4FXFrameInterpolator](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewCaptureMTL4FXFrameInterpolatorWithBaseObjectCaptureDeviceCaptureCompiler(object objectivec.IObject, device objectivec.IObject, compiler objectivec.IObject) CaptureMTL4FXFrameInterpolator {
	instance := getCaptureMTL4FXFrameInterpolatorClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBaseObject:captureDevice:captureCompiler:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return CaptureMTL4FXFrameInterpolator{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBaseObject:captureDevice:captureCompiler:"), object, device, compiler)
	return CaptureMTL4FXFrameInterpolatorFromID(rv)
}

func (c CaptureMTL4FXFrameInterpolator) EncodeToCommandBuffer(buffer objectivec.IObject) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("encodeToCommandBuffer:"), buffer)
}
func (c CaptureMTL4FXFrameInterpolator) OriginalObject() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("originalObject"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTL4FXFrameInterpolator) Touch() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("touch"))
}
func (c CaptureMTL4FXFrameInterpolator) InitWithBaseObjectCaptureDeviceCaptureCompiler(object objectivec.IObject, device objectivec.IObject, compiler objectivec.IObject) CaptureMTL4FXFrameInterpolator {
	rv := objc.SendIfResponds[CaptureMTL4FXFrameInterpolator](c.ID, objc.Sel("initWithBaseObject:captureDevice:captureCompiler:"), object, device, compiler)
	return rv
}

func (c CaptureMTL4FXFrameInterpolator) AspectRatio() float32 {
	rv := objc.SendIfResponds[float32](c.ID, objc.Sel("aspectRatio"))
	return rv
}
func (c CaptureMTL4FXFrameInterpolator) SetAspectRatio(value float32) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setAspectRatio:"), value)
}
func (c CaptureMTL4FXFrameInterpolator) GetBaseObject() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("baseObject"))
	return rv
}
func (c CaptureMTL4FXFrameInterpolator) ColorTexture() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("colorTexture"))
	return rv
}
func (c CaptureMTL4FXFrameInterpolator) SetColorTexture(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setColorTexture:"), value)
}
func (c CaptureMTL4FXFrameInterpolator) ColorTextureBarrierStages() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("colorTextureBarrierStages"))
	return rv
}
func (c CaptureMTL4FXFrameInterpolator) SetColorTextureBarrierStages(value uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setColorTextureBarrierStages:"), value)
}
func (c CaptureMTL4FXFrameInterpolator) ColorTextureFormat() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("colorTextureFormat"))
	return rv
}
func (c CaptureMTL4FXFrameInterpolator) ColorTextureUsage() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("colorTextureUsage"))
	return rv
}
func (c CaptureMTL4FXFrameInterpolator) ContentHeight() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("contentHeight"))
	return rv
}
func (c CaptureMTL4FXFrameInterpolator) SetContentHeight(value uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setContentHeight:"), value)
}
func (c CaptureMTL4FXFrameInterpolator) ContentWidth() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("contentWidth"))
	return rv
}
func (c CaptureMTL4FXFrameInterpolator) SetContentWidth(value uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setContentWidth:"), value)
}
func (c CaptureMTL4FXFrameInterpolator) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTL4FXFrameInterpolator) DebugTexture() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("debugTexture"))
	return rv
}
func (c CaptureMTL4FXFrameInterpolator) SetDebugTexture(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setDebugTexture:"), value)
}
func (c CaptureMTL4FXFrameInterpolator) DeltaTime() float32 {
	rv := objc.SendIfResponds[float32](c.ID, objc.Sel("deltaTime"))
	return rv
}
func (c CaptureMTL4FXFrameInterpolator) SetDeltaTime(value float32) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setDeltaTime:"), value)
}
func (c CaptureMTL4FXFrameInterpolator) DepthContentOffsetX() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("depthContentOffsetX"))
	return rv
}
func (c CaptureMTL4FXFrameInterpolator) SetDepthContentOffsetX(value uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setDepthContentOffsetX:"), value)
}
func (c CaptureMTL4FXFrameInterpolator) DepthContentOffsetY() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("depthContentOffsetY"))
	return rv
}
func (c CaptureMTL4FXFrameInterpolator) SetDepthContentOffsetY(value uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setDepthContentOffsetY:"), value)
}
func (c CaptureMTL4FXFrameInterpolator) IsDepthReversed() bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("isDepthReversed"))
	return rv
}
func (c CaptureMTL4FXFrameInterpolator) SetDepthReversed(value bool) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setDepthReversed:"), value)
}
func (c CaptureMTL4FXFrameInterpolator) DepthTexture() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("depthTexture"))
	return rv
}
func (c CaptureMTL4FXFrameInterpolator) SetDepthTexture(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setDepthTexture:"), value)
}
func (c CaptureMTL4FXFrameInterpolator) DepthTextureFormat() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("depthTextureFormat"))
	return rv
}
func (c CaptureMTL4FXFrameInterpolator) DepthTextureUsage() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("depthTextureUsage"))
	return rv
}
func (c CaptureMTL4FXFrameInterpolator) Description() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTL4FXFrameInterpolator) DistortionHeight() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("distortionHeight"))
	return rv
}
func (c CaptureMTL4FXFrameInterpolator) SetDistortionHeight(value uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setDistortionHeight:"), value)
}
func (c CaptureMTL4FXFrameInterpolator) DistortionOffsetX() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("distortionOffsetX"))
	return rv
}
func (c CaptureMTL4FXFrameInterpolator) SetDistortionOffsetX(value uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setDistortionOffsetX:"), value)
}
func (c CaptureMTL4FXFrameInterpolator) DistortionOffsetY() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("distortionOffsetY"))
	return rv
}
func (c CaptureMTL4FXFrameInterpolator) SetDistortionOffsetY(value uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setDistortionOffsetY:"), value)
}
func (c CaptureMTL4FXFrameInterpolator) DistortionTexture() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("distortionTexture"))
	return rv
}
func (c CaptureMTL4FXFrameInterpolator) SetDistortionTexture(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setDistortionTexture:"), value)
}
func (c CaptureMTL4FXFrameInterpolator) DistortionWidth() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("distortionWidth"))
	return rv
}
func (c CaptureMTL4FXFrameInterpolator) SetDistortionWidth(value uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setDistortionWidth:"), value)
}
func (c CaptureMTL4FXFrameInterpolator) FarPlane() float32 {
	rv := objc.SendIfResponds[float32](c.ID, objc.Sel("farPlane"))
	return rv
}
func (c CaptureMTL4FXFrameInterpolator) SetFarPlane(value float32) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setFarPlane:"), value)
}
func (c CaptureMTL4FXFrameInterpolator) Fence() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("fence"))
	return rv
}
func (c CaptureMTL4FXFrameInterpolator) SetFence(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setFence:"), value)
}
func (c CaptureMTL4FXFrameInterpolator) FieldOfView() float32 {
	rv := objc.SendIfResponds[float32](c.ID, objc.Sel("fieldOfView"))
	return rv
}
func (c CaptureMTL4FXFrameInterpolator) SetFieldOfView(value float32) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setFieldOfView:"), value)
}
func (c CaptureMTL4FXFrameInterpolator) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("hash"))
	return rv
}
func (c CaptureMTL4FXFrameInterpolator) InputHeight() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("inputHeight"))
	return rv
}
func (c CaptureMTL4FXFrameInterpolator) InputWidth() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("inputWidth"))
	return rv
}
func (c CaptureMTL4FXFrameInterpolator) JitterOffsetX() float32 {
	rv := objc.SendIfResponds[float32](c.ID, objc.Sel("jitterOffsetX"))
	return rv
}
func (c CaptureMTL4FXFrameInterpolator) SetJitterOffsetX(value float32) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setJitterOffsetX:"), value)
}
func (c CaptureMTL4FXFrameInterpolator) JitterOffsetY() float32 {
	rv := objc.SendIfResponds[float32](c.ID, objc.Sel("jitterOffsetY"))
	return rv
}
func (c CaptureMTL4FXFrameInterpolator) SetJitterOffsetY(value float32) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setJitterOffsetY:"), value)
}
func (c CaptureMTL4FXFrameInterpolator) MotionContentOffsetX() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("motionContentOffsetX"))
	return rv
}
func (c CaptureMTL4FXFrameInterpolator) SetMotionContentOffsetX(value uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setMotionContentOffsetX:"), value)
}
func (c CaptureMTL4FXFrameInterpolator) MotionContentOffsetY() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("motionContentOffsetY"))
	return rv
}
func (c CaptureMTL4FXFrameInterpolator) SetMotionContentOffsetY(value uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setMotionContentOffsetY:"), value)
}
func (c CaptureMTL4FXFrameInterpolator) MotionTexture() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("motionTexture"))
	return rv
}
func (c CaptureMTL4FXFrameInterpolator) SetMotionTexture(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setMotionTexture:"), value)
}
func (c CaptureMTL4FXFrameInterpolator) MotionTextureFormat() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("motionTextureFormat"))
	return rv
}
func (c CaptureMTL4FXFrameInterpolator) MotionTextureUsage() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("motionTextureUsage"))
	return rv
}
func (c CaptureMTL4FXFrameInterpolator) MotionVectorScaleX() float32 {
	rv := objc.SendIfResponds[float32](c.ID, objc.Sel("motionVectorScaleX"))
	return rv
}
func (c CaptureMTL4FXFrameInterpolator) SetMotionVectorScaleX(value float32) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setMotionVectorScaleX:"), value)
}
func (c CaptureMTL4FXFrameInterpolator) MotionVectorScaleY() float32 {
	rv := objc.SendIfResponds[float32](c.ID, objc.Sel("motionVectorScaleY"))
	return rv
}
func (c CaptureMTL4FXFrameInterpolator) SetMotionVectorScaleY(value float32) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setMotionVectorScaleY:"), value)
}
func (c CaptureMTL4FXFrameInterpolator) NearPlane() float32 {
	rv := objc.SendIfResponds[float32](c.ID, objc.Sel("nearPlane"))
	return rv
}
func (c CaptureMTL4FXFrameInterpolator) SetNearPlane(value float32) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setNearPlane:"), value)
}
func (c CaptureMTL4FXFrameInterpolator) OutputHeight() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("outputHeight"))
	return rv
}
func (c CaptureMTL4FXFrameInterpolator) OutputOffsetX() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("outputOffsetX"))
	return rv
}
func (c CaptureMTL4FXFrameInterpolator) SetOutputOffsetX(value uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setOutputOffsetX:"), value)
}
func (c CaptureMTL4FXFrameInterpolator) OutputOffsetY() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("outputOffsetY"))
	return rv
}
func (c CaptureMTL4FXFrameInterpolator) SetOutputOffsetY(value uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setOutputOffsetY:"), value)
}
func (c CaptureMTL4FXFrameInterpolator) OutputTexture() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("outputTexture"))
	return rv
}
func (c CaptureMTL4FXFrameInterpolator) SetOutputTexture(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setOutputTexture:"), value)
}
func (c CaptureMTL4FXFrameInterpolator) OutputTextureBarrierStages() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("outputTextureBarrierStages"))
	return rv
}
func (c CaptureMTL4FXFrameInterpolator) OutputTextureFormat() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("outputTextureFormat"))
	return rv
}
func (c CaptureMTL4FXFrameInterpolator) OutputTextureUsage() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("outputTextureUsage"))
	return rv
}
func (c CaptureMTL4FXFrameInterpolator) OutputWidth() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("outputWidth"))
	return rv
}
func (c CaptureMTL4FXFrameInterpolator) PrevColorTexture() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("prevColorTexture"))
	return rv
}
func (c CaptureMTL4FXFrameInterpolator) SetPrevColorTexture(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setPrevColorTexture:"), value)
}
func (c CaptureMTL4FXFrameInterpolator) Reset() bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("reset"))
	return rv
}
func (c CaptureMTL4FXFrameInterpolator) ShouldResetHistory() bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("shouldResetHistory"))
	return rv
}
func (c CaptureMTL4FXFrameInterpolator) SetShouldResetHistory(value bool) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setShouldResetHistory:"), value)
}
func (c CaptureMTL4FXFrameInterpolator) StreamReference() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("streamReference"))
	return rv
}
func (c CaptureMTL4FXFrameInterpolator) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](c.ID, objc.Sel("superclass"))
	return rv
}
func (c CaptureMTL4FXFrameInterpolator) TraceContext() GTTraceContextRef {
	rv := objc.SendIfResponds[GTTraceContextRef](c.ID, objc.Sel("traceContext"))
	return GTTraceContextRef(rv)
}
func (c CaptureMTL4FXFrameInterpolator) TraceStream() GTTraceStreamRef {
	rv := objc.SendIfResponds[GTTraceStreamRef](c.ID, objc.Sel("traceStream"))
	return GTTraceStreamRef(rv)
}
func (c CaptureMTL4FXFrameInterpolator) UiTexture() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("uiTexture"))
	return rv
}
func (c CaptureMTL4FXFrameInterpolator) SetUITexture(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setUITexture:"), value)
}
func (c CaptureMTL4FXFrameInterpolator) IsUITextureComposited() bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("isUITextureComposited"))
	return rv
}
func (c CaptureMTL4FXFrameInterpolator) SetIsUITextureComposited(value bool) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setIsUITextureComposited:"), value)
}
func (c CaptureMTL4FXFrameInterpolator) UiTextureFormat() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("uiTextureFormat"))
	return rv
}
func (c CaptureMTL4FXFrameInterpolator) UiTextureUsage() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("uiTextureUsage"))
	return rv
}
