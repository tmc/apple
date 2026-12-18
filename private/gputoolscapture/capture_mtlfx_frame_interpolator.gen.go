// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [CaptureMTLFXFrameInterpolator] class.
var (
	_CaptureMTLFXFrameInterpolatorClass     CaptureMTLFXFrameInterpolatorClass
	_CaptureMTLFXFrameInterpolatorClassOnce sync.Once
)

func getCaptureMTLFXFrameInterpolatorClass() CaptureMTLFXFrameInterpolatorClass {
	_CaptureMTLFXFrameInterpolatorClassOnce.Do(func() {
		_CaptureMTLFXFrameInterpolatorClass = CaptureMTLFXFrameInterpolatorClass{class: objc.GetClass("CaptureMTLFXFrameInterpolator")}
	})
	return _CaptureMTLFXFrameInterpolatorClass
}

// GetCaptureMTLFXFrameInterpolatorClass returns the class object for CaptureMTLFXFrameInterpolator.
func GetCaptureMTLFXFrameInterpolatorClass() CaptureMTLFXFrameInterpolatorClass {
	return getCaptureMTLFXFrameInterpolatorClass()
}

type CaptureMTLFXFrameInterpolatorClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc CaptureMTLFXFrameInterpolatorClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc CaptureMTLFXFrameInterpolatorClass) Alloc() CaptureMTLFXFrameInterpolator {
	rv := objc.SendIfResponds[CaptureMTLFXFrameInterpolator](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [CaptureMTLFXFrameInterpolator.AspectRatio]
//   - [CaptureMTLFXFrameInterpolator.SetAspectRatio]
//   - [CaptureMTLFXFrameInterpolator.GetBaseObject]
//   - [CaptureMTLFXFrameInterpolator.ColorTexture]
//   - [CaptureMTLFXFrameInterpolator.SetColorTexture]
//   - [CaptureMTLFXFrameInterpolator.ColorTextureFormat]
//   - [CaptureMTLFXFrameInterpolator.ColorTextureUsage]
//   - [CaptureMTLFXFrameInterpolator.ContentHeight]
//   - [CaptureMTLFXFrameInterpolator.SetContentHeight]
//   - [CaptureMTLFXFrameInterpolator.ContentWidth]
//   - [CaptureMTLFXFrameInterpolator.SetContentWidth]
//   - [CaptureMTLFXFrameInterpolator.DebugTexture]
//   - [CaptureMTLFXFrameInterpolator.SetDebugTexture]
//   - [CaptureMTLFXFrameInterpolator.DeltaTime]
//   - [CaptureMTLFXFrameInterpolator.SetDeltaTime]
//   - [CaptureMTLFXFrameInterpolator.DepthContentOffsetX]
//   - [CaptureMTLFXFrameInterpolator.SetDepthContentOffsetX]
//   - [CaptureMTLFXFrameInterpolator.DepthContentOffsetY]
//   - [CaptureMTLFXFrameInterpolator.SetDepthContentOffsetY]
//   - [CaptureMTLFXFrameInterpolator.DepthTexture]
//   - [CaptureMTLFXFrameInterpolator.SetDepthTexture]
//   - [CaptureMTLFXFrameInterpolator.DepthTextureFormat]
//   - [CaptureMTLFXFrameInterpolator.DepthTextureUsage]
//   - [CaptureMTLFXFrameInterpolator.DistortionHeight]
//   - [CaptureMTLFXFrameInterpolator.SetDistortionHeight]
//   - [CaptureMTLFXFrameInterpolator.DistortionOffsetX]
//   - [CaptureMTLFXFrameInterpolator.SetDistortionOffsetX]
//   - [CaptureMTLFXFrameInterpolator.DistortionOffsetY]
//   - [CaptureMTLFXFrameInterpolator.SetDistortionOffsetY]
//   - [CaptureMTLFXFrameInterpolator.DistortionTexture]
//   - [CaptureMTLFXFrameInterpolator.SetDistortionTexture]
//   - [CaptureMTLFXFrameInterpolator.DistortionWidth]
//   - [CaptureMTLFXFrameInterpolator.SetDistortionWidth]
//   - [CaptureMTLFXFrameInterpolator.EncodeToCommandBuffer]
//   - [CaptureMTLFXFrameInterpolator.FarPlane]
//   - [CaptureMTLFXFrameInterpolator.SetFarPlane]
//   - [CaptureMTLFXFrameInterpolator.Fence]
//   - [CaptureMTLFXFrameInterpolator.SetFence]
//   - [CaptureMTLFXFrameInterpolator.FieldOfView]
//   - [CaptureMTLFXFrameInterpolator.SetFieldOfView]
//   - [CaptureMTLFXFrameInterpolator.InputHeight]
//   - [CaptureMTLFXFrameInterpolator.InputWidth]
//   - [CaptureMTLFXFrameInterpolator.JitterOffsetX]
//   - [CaptureMTLFXFrameInterpolator.SetJitterOffsetX]
//   - [CaptureMTLFXFrameInterpolator.JitterOffsetY]
//   - [CaptureMTLFXFrameInterpolator.SetJitterOffsetY]
//   - [CaptureMTLFXFrameInterpolator.MotionContentOffsetX]
//   - [CaptureMTLFXFrameInterpolator.SetMotionContentOffsetX]
//   - [CaptureMTLFXFrameInterpolator.MotionContentOffsetY]
//   - [CaptureMTLFXFrameInterpolator.SetMotionContentOffsetY]
//   - [CaptureMTLFXFrameInterpolator.MotionTexture]
//   - [CaptureMTLFXFrameInterpolator.SetMotionTexture]
//   - [CaptureMTLFXFrameInterpolator.MotionTextureFormat]
//   - [CaptureMTLFXFrameInterpolator.MotionTextureUsage]
//   - [CaptureMTLFXFrameInterpolator.MotionVectorScaleX]
//   - [CaptureMTLFXFrameInterpolator.SetMotionVectorScaleX]
//   - [CaptureMTLFXFrameInterpolator.MotionVectorScaleY]
//   - [CaptureMTLFXFrameInterpolator.SetMotionVectorScaleY]
//   - [CaptureMTLFXFrameInterpolator.NearPlane]
//   - [CaptureMTLFXFrameInterpolator.SetNearPlane]
//   - [CaptureMTLFXFrameInterpolator.OriginalObject]
//   - [CaptureMTLFXFrameInterpolator.OutputHeight]
//   - [CaptureMTLFXFrameInterpolator.OutputOffsetX]
//   - [CaptureMTLFXFrameInterpolator.SetOutputOffsetX]
//   - [CaptureMTLFXFrameInterpolator.OutputOffsetY]
//   - [CaptureMTLFXFrameInterpolator.SetOutputOffsetY]
//   - [CaptureMTLFXFrameInterpolator.OutputTexture]
//   - [CaptureMTLFXFrameInterpolator.SetOutputTexture]
//   - [CaptureMTLFXFrameInterpolator.OutputTextureFormat]
//   - [CaptureMTLFXFrameInterpolator.OutputTextureUsage]
//   - [CaptureMTLFXFrameInterpolator.OutputWidth]
//   - [CaptureMTLFXFrameInterpolator.PrevColorTexture]
//   - [CaptureMTLFXFrameInterpolator.SetPrevColorTexture]
//   - [CaptureMTLFXFrameInterpolator.ShouldResetHistory]
//   - [CaptureMTLFXFrameInterpolator.SetShouldResetHistory]
//   - [CaptureMTLFXFrameInterpolator.StreamReference]
//   - [CaptureMTLFXFrameInterpolator.Touch]
//   - [CaptureMTLFXFrameInterpolator.TraceContext]
//   - [CaptureMTLFXFrameInterpolator.TraceStream]
//   - [CaptureMTLFXFrameInterpolator.UiTexture]
//   - [CaptureMTLFXFrameInterpolator.SetUITexture]
//   - [CaptureMTLFXFrameInterpolator.UiTextureFormat]
//   - [CaptureMTLFXFrameInterpolator.UiTextureUsage]
//   - [CaptureMTLFXFrameInterpolator.InitWithBaseObjectCaptureDevice]
//   - [CaptureMTLFXFrameInterpolator.DebugDescription]
//   - [CaptureMTLFXFrameInterpolator.IsDepthReversed]
//   - [CaptureMTLFXFrameInterpolator.SetDepthReversed]
//   - [CaptureMTLFXFrameInterpolator.Description]
//   - [CaptureMTLFXFrameInterpolator.Hash]
//   - [CaptureMTLFXFrameInterpolator.Superclass]
//   - [CaptureMTLFXFrameInterpolator.IsUITextureComposited]
//   - [CaptureMTLFXFrameInterpolator.SetIsUITextureComposited]
type CaptureMTLFXFrameInterpolator struct {
	objectivec.Object
}

// CaptureMTLFXFrameInterpolatorFromID constructs a [CaptureMTLFXFrameInterpolator] from an objc.ID.
func CaptureMTLFXFrameInterpolatorFromID(id objc.ID) CaptureMTLFXFrameInterpolator {
	return CaptureMTLFXFrameInterpolator{objectivec.Object{ID: id}}
}

// Ensure CaptureMTLFXFrameInterpolator implements ICaptureMTLFXFrameInterpolator.
var _ ICaptureMTLFXFrameInterpolator = CaptureMTLFXFrameInterpolator{}

// An interface definition for the [CaptureMTLFXFrameInterpolator] class.
//
// # Methods
//
//   - [ICaptureMTLFXFrameInterpolator.AspectRatio]
//   - [ICaptureMTLFXFrameInterpolator.SetAspectRatio]
//   - [ICaptureMTLFXFrameInterpolator.GetBaseObject]
//   - [ICaptureMTLFXFrameInterpolator.ColorTexture]
//   - [ICaptureMTLFXFrameInterpolator.SetColorTexture]
//   - [ICaptureMTLFXFrameInterpolator.ColorTextureFormat]
//   - [ICaptureMTLFXFrameInterpolator.ColorTextureUsage]
//   - [ICaptureMTLFXFrameInterpolator.ContentHeight]
//   - [ICaptureMTLFXFrameInterpolator.SetContentHeight]
//   - [ICaptureMTLFXFrameInterpolator.ContentWidth]
//   - [ICaptureMTLFXFrameInterpolator.SetContentWidth]
//   - [ICaptureMTLFXFrameInterpolator.DebugTexture]
//   - [ICaptureMTLFXFrameInterpolator.SetDebugTexture]
//   - [ICaptureMTLFXFrameInterpolator.DeltaTime]
//   - [ICaptureMTLFXFrameInterpolator.SetDeltaTime]
//   - [ICaptureMTLFXFrameInterpolator.DepthContentOffsetX]
//   - [ICaptureMTLFXFrameInterpolator.SetDepthContentOffsetX]
//   - [ICaptureMTLFXFrameInterpolator.DepthContentOffsetY]
//   - [ICaptureMTLFXFrameInterpolator.SetDepthContentOffsetY]
//   - [ICaptureMTLFXFrameInterpolator.DepthTexture]
//   - [ICaptureMTLFXFrameInterpolator.SetDepthTexture]
//   - [ICaptureMTLFXFrameInterpolator.DepthTextureFormat]
//   - [ICaptureMTLFXFrameInterpolator.DepthTextureUsage]
//   - [ICaptureMTLFXFrameInterpolator.DistortionHeight]
//   - [ICaptureMTLFXFrameInterpolator.SetDistortionHeight]
//   - [ICaptureMTLFXFrameInterpolator.DistortionOffsetX]
//   - [ICaptureMTLFXFrameInterpolator.SetDistortionOffsetX]
//   - [ICaptureMTLFXFrameInterpolator.DistortionOffsetY]
//   - [ICaptureMTLFXFrameInterpolator.SetDistortionOffsetY]
//   - [ICaptureMTLFXFrameInterpolator.DistortionTexture]
//   - [ICaptureMTLFXFrameInterpolator.SetDistortionTexture]
//   - [ICaptureMTLFXFrameInterpolator.DistortionWidth]
//   - [ICaptureMTLFXFrameInterpolator.SetDistortionWidth]
//   - [ICaptureMTLFXFrameInterpolator.EncodeToCommandBuffer]
//   - [ICaptureMTLFXFrameInterpolator.FarPlane]
//   - [ICaptureMTLFXFrameInterpolator.SetFarPlane]
//   - [ICaptureMTLFXFrameInterpolator.Fence]
//   - [ICaptureMTLFXFrameInterpolator.SetFence]
//   - [ICaptureMTLFXFrameInterpolator.FieldOfView]
//   - [ICaptureMTLFXFrameInterpolator.SetFieldOfView]
//   - [ICaptureMTLFXFrameInterpolator.InputHeight]
//   - [ICaptureMTLFXFrameInterpolator.InputWidth]
//   - [ICaptureMTLFXFrameInterpolator.JitterOffsetX]
//   - [ICaptureMTLFXFrameInterpolator.SetJitterOffsetX]
//   - [ICaptureMTLFXFrameInterpolator.JitterOffsetY]
//   - [ICaptureMTLFXFrameInterpolator.SetJitterOffsetY]
//   - [ICaptureMTLFXFrameInterpolator.MotionContentOffsetX]
//   - [ICaptureMTLFXFrameInterpolator.SetMotionContentOffsetX]
//   - [ICaptureMTLFXFrameInterpolator.MotionContentOffsetY]
//   - [ICaptureMTLFXFrameInterpolator.SetMotionContentOffsetY]
//   - [ICaptureMTLFXFrameInterpolator.MotionTexture]
//   - [ICaptureMTLFXFrameInterpolator.SetMotionTexture]
//   - [ICaptureMTLFXFrameInterpolator.MotionTextureFormat]
//   - [ICaptureMTLFXFrameInterpolator.MotionTextureUsage]
//   - [ICaptureMTLFXFrameInterpolator.MotionVectorScaleX]
//   - [ICaptureMTLFXFrameInterpolator.SetMotionVectorScaleX]
//   - [ICaptureMTLFXFrameInterpolator.MotionVectorScaleY]
//   - [ICaptureMTLFXFrameInterpolator.SetMotionVectorScaleY]
//   - [ICaptureMTLFXFrameInterpolator.NearPlane]
//   - [ICaptureMTLFXFrameInterpolator.SetNearPlane]
//   - [ICaptureMTLFXFrameInterpolator.OriginalObject]
//   - [ICaptureMTLFXFrameInterpolator.OutputHeight]
//   - [ICaptureMTLFXFrameInterpolator.OutputOffsetX]
//   - [ICaptureMTLFXFrameInterpolator.SetOutputOffsetX]
//   - [ICaptureMTLFXFrameInterpolator.OutputOffsetY]
//   - [ICaptureMTLFXFrameInterpolator.SetOutputOffsetY]
//   - [ICaptureMTLFXFrameInterpolator.OutputTexture]
//   - [ICaptureMTLFXFrameInterpolator.SetOutputTexture]
//   - [ICaptureMTLFXFrameInterpolator.OutputTextureFormat]
//   - [ICaptureMTLFXFrameInterpolator.OutputTextureUsage]
//   - [ICaptureMTLFXFrameInterpolator.OutputWidth]
//   - [ICaptureMTLFXFrameInterpolator.PrevColorTexture]
//   - [ICaptureMTLFXFrameInterpolator.SetPrevColorTexture]
//   - [ICaptureMTLFXFrameInterpolator.ShouldResetHistory]
//   - [ICaptureMTLFXFrameInterpolator.SetShouldResetHistory]
//   - [ICaptureMTLFXFrameInterpolator.StreamReference]
//   - [ICaptureMTLFXFrameInterpolator.Touch]
//   - [ICaptureMTLFXFrameInterpolator.TraceContext]
//   - [ICaptureMTLFXFrameInterpolator.TraceStream]
//   - [ICaptureMTLFXFrameInterpolator.UiTexture]
//   - [ICaptureMTLFXFrameInterpolator.SetUITexture]
//   - [ICaptureMTLFXFrameInterpolator.UiTextureFormat]
//   - [ICaptureMTLFXFrameInterpolator.UiTextureUsage]
//   - [ICaptureMTLFXFrameInterpolator.InitWithBaseObjectCaptureDevice]
//   - [ICaptureMTLFXFrameInterpolator.DebugDescription]
//   - [ICaptureMTLFXFrameInterpolator.IsDepthReversed]
//   - [ICaptureMTLFXFrameInterpolator.SetDepthReversed]
//   - [ICaptureMTLFXFrameInterpolator.Description]
//   - [ICaptureMTLFXFrameInterpolator.Hash]
//   - [ICaptureMTLFXFrameInterpolator.Superclass]
//   - [ICaptureMTLFXFrameInterpolator.IsUITextureComposited]
//   - [ICaptureMTLFXFrameInterpolator.SetIsUITextureComposited]
type ICaptureMTLFXFrameInterpolator interface {
	objectivec.IObject

	// Topic: Methods

	AspectRatio() float32
	SetAspectRatio(value float32)
	GetBaseObject() unsafe.Pointer
	ColorTexture() unsafe.Pointer
	SetColorTexture(value unsafe.Pointer)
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
	OutputTextureFormat() uint64
	OutputTextureUsage() uint64
	OutputWidth() uint64
	PrevColorTexture() unsafe.Pointer
	SetPrevColorTexture(value unsafe.Pointer)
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
	InitWithBaseObjectCaptureDevice(object objectivec.IObject, device objectivec.IObject) CaptureMTLFXFrameInterpolator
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
func (c CaptureMTLFXFrameInterpolator) Init() CaptureMTLFXFrameInterpolator {
	rv := objc.SendIfResponds[CaptureMTLFXFrameInterpolator](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c CaptureMTLFXFrameInterpolator) Autorelease() CaptureMTLFXFrameInterpolator {
	rv := objc.SendIfResponds[CaptureMTLFXFrameInterpolator](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewCaptureMTLFXFrameInterpolator creates a new CaptureMTLFXFrameInterpolator instance.
func NewCaptureMTLFXFrameInterpolator() CaptureMTLFXFrameInterpolator {
	class := getCaptureMTLFXFrameInterpolatorClass()
	rv := objc.SendIfResponds[CaptureMTLFXFrameInterpolator](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewCaptureMTLFXFrameInterpolatorWithBaseObjectCaptureDevice(object objectivec.IObject, device objectivec.IObject) CaptureMTLFXFrameInterpolator {
	instance := getCaptureMTLFXFrameInterpolatorClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBaseObject:captureDevice:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return CaptureMTLFXFrameInterpolator{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBaseObject:captureDevice:"), object, device)
	return CaptureMTLFXFrameInterpolatorFromID(rv)
}

func (c CaptureMTLFXFrameInterpolator) EncodeToCommandBuffer(buffer objectivec.IObject) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("encodeToCommandBuffer:"), buffer)
}
func (c CaptureMTLFXFrameInterpolator) OriginalObject() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("originalObject"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLFXFrameInterpolator) Touch() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("touch"))
}
func (c CaptureMTLFXFrameInterpolator) InitWithBaseObjectCaptureDevice(object objectivec.IObject, device objectivec.IObject) CaptureMTLFXFrameInterpolator {
	rv := objc.SendIfResponds[CaptureMTLFXFrameInterpolator](c.ID, objc.Sel("initWithBaseObject:captureDevice:"), object, device)
	return rv
}

func (c CaptureMTLFXFrameInterpolator) AspectRatio() float32 {
	rv := objc.SendIfResponds[float32](c.ID, objc.Sel("aspectRatio"))
	return rv
}
func (c CaptureMTLFXFrameInterpolator) SetAspectRatio(value float32) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setAspectRatio:"), value)
}
func (c CaptureMTLFXFrameInterpolator) GetBaseObject() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("baseObject"))
	return rv
}
func (c CaptureMTLFXFrameInterpolator) ColorTexture() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("colorTexture"))
	return rv
}
func (c CaptureMTLFXFrameInterpolator) SetColorTexture(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setColorTexture:"), value)
}
func (c CaptureMTLFXFrameInterpolator) ColorTextureFormat() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("colorTextureFormat"))
	return rv
}
func (c CaptureMTLFXFrameInterpolator) ColorTextureUsage() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("colorTextureUsage"))
	return rv
}
func (c CaptureMTLFXFrameInterpolator) ContentHeight() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("contentHeight"))
	return rv
}
func (c CaptureMTLFXFrameInterpolator) SetContentHeight(value uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setContentHeight:"), value)
}
func (c CaptureMTLFXFrameInterpolator) ContentWidth() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("contentWidth"))
	return rv
}
func (c CaptureMTLFXFrameInterpolator) SetContentWidth(value uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setContentWidth:"), value)
}
func (c CaptureMTLFXFrameInterpolator) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLFXFrameInterpolator) DebugTexture() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("debugTexture"))
	return rv
}
func (c CaptureMTLFXFrameInterpolator) SetDebugTexture(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setDebugTexture:"), value)
}
func (c CaptureMTLFXFrameInterpolator) DeltaTime() float32 {
	rv := objc.SendIfResponds[float32](c.ID, objc.Sel("deltaTime"))
	return rv
}
func (c CaptureMTLFXFrameInterpolator) SetDeltaTime(value float32) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setDeltaTime:"), value)
}
func (c CaptureMTLFXFrameInterpolator) DepthContentOffsetX() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("depthContentOffsetX"))
	return rv
}
func (c CaptureMTLFXFrameInterpolator) SetDepthContentOffsetX(value uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setDepthContentOffsetX:"), value)
}
func (c CaptureMTLFXFrameInterpolator) DepthContentOffsetY() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("depthContentOffsetY"))
	return rv
}
func (c CaptureMTLFXFrameInterpolator) SetDepthContentOffsetY(value uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setDepthContentOffsetY:"), value)
}
func (c CaptureMTLFXFrameInterpolator) IsDepthReversed() bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("isDepthReversed"))
	return rv
}
func (c CaptureMTLFXFrameInterpolator) SetDepthReversed(value bool) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setDepthReversed:"), value)
}
func (c CaptureMTLFXFrameInterpolator) DepthTexture() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("depthTexture"))
	return rv
}
func (c CaptureMTLFXFrameInterpolator) SetDepthTexture(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setDepthTexture:"), value)
}
func (c CaptureMTLFXFrameInterpolator) DepthTextureFormat() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("depthTextureFormat"))
	return rv
}
func (c CaptureMTLFXFrameInterpolator) DepthTextureUsage() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("depthTextureUsage"))
	return rv
}
func (c CaptureMTLFXFrameInterpolator) Description() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLFXFrameInterpolator) DistortionHeight() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("distortionHeight"))
	return rv
}
func (c CaptureMTLFXFrameInterpolator) SetDistortionHeight(value uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setDistortionHeight:"), value)
}
func (c CaptureMTLFXFrameInterpolator) DistortionOffsetX() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("distortionOffsetX"))
	return rv
}
func (c CaptureMTLFXFrameInterpolator) SetDistortionOffsetX(value uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setDistortionOffsetX:"), value)
}
func (c CaptureMTLFXFrameInterpolator) DistortionOffsetY() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("distortionOffsetY"))
	return rv
}
func (c CaptureMTLFXFrameInterpolator) SetDistortionOffsetY(value uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setDistortionOffsetY:"), value)
}
func (c CaptureMTLFXFrameInterpolator) DistortionTexture() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("distortionTexture"))
	return rv
}
func (c CaptureMTLFXFrameInterpolator) SetDistortionTexture(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setDistortionTexture:"), value)
}
func (c CaptureMTLFXFrameInterpolator) DistortionWidth() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("distortionWidth"))
	return rv
}
func (c CaptureMTLFXFrameInterpolator) SetDistortionWidth(value uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setDistortionWidth:"), value)
}
func (c CaptureMTLFXFrameInterpolator) FarPlane() float32 {
	rv := objc.SendIfResponds[float32](c.ID, objc.Sel("farPlane"))
	return rv
}
func (c CaptureMTLFXFrameInterpolator) SetFarPlane(value float32) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setFarPlane:"), value)
}
func (c CaptureMTLFXFrameInterpolator) Fence() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("fence"))
	return rv
}
func (c CaptureMTLFXFrameInterpolator) SetFence(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setFence:"), value)
}
func (c CaptureMTLFXFrameInterpolator) FieldOfView() float32 {
	rv := objc.SendIfResponds[float32](c.ID, objc.Sel("fieldOfView"))
	return rv
}
func (c CaptureMTLFXFrameInterpolator) SetFieldOfView(value float32) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setFieldOfView:"), value)
}
func (c CaptureMTLFXFrameInterpolator) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("hash"))
	return rv
}
func (c CaptureMTLFXFrameInterpolator) InputHeight() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("inputHeight"))
	return rv
}
func (c CaptureMTLFXFrameInterpolator) InputWidth() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("inputWidth"))
	return rv
}
func (c CaptureMTLFXFrameInterpolator) JitterOffsetX() float32 {
	rv := objc.SendIfResponds[float32](c.ID, objc.Sel("jitterOffsetX"))
	return rv
}
func (c CaptureMTLFXFrameInterpolator) SetJitterOffsetX(value float32) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setJitterOffsetX:"), value)
}
func (c CaptureMTLFXFrameInterpolator) JitterOffsetY() float32 {
	rv := objc.SendIfResponds[float32](c.ID, objc.Sel("jitterOffsetY"))
	return rv
}
func (c CaptureMTLFXFrameInterpolator) SetJitterOffsetY(value float32) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setJitterOffsetY:"), value)
}
func (c CaptureMTLFXFrameInterpolator) MotionContentOffsetX() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("motionContentOffsetX"))
	return rv
}
func (c CaptureMTLFXFrameInterpolator) SetMotionContentOffsetX(value uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setMotionContentOffsetX:"), value)
}
func (c CaptureMTLFXFrameInterpolator) MotionContentOffsetY() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("motionContentOffsetY"))
	return rv
}
func (c CaptureMTLFXFrameInterpolator) SetMotionContentOffsetY(value uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setMotionContentOffsetY:"), value)
}
func (c CaptureMTLFXFrameInterpolator) MotionTexture() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("motionTexture"))
	return rv
}
func (c CaptureMTLFXFrameInterpolator) SetMotionTexture(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setMotionTexture:"), value)
}
func (c CaptureMTLFXFrameInterpolator) MotionTextureFormat() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("motionTextureFormat"))
	return rv
}
func (c CaptureMTLFXFrameInterpolator) MotionTextureUsage() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("motionTextureUsage"))
	return rv
}
func (c CaptureMTLFXFrameInterpolator) MotionVectorScaleX() float32 {
	rv := objc.SendIfResponds[float32](c.ID, objc.Sel("motionVectorScaleX"))
	return rv
}
func (c CaptureMTLFXFrameInterpolator) SetMotionVectorScaleX(value float32) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setMotionVectorScaleX:"), value)
}
func (c CaptureMTLFXFrameInterpolator) MotionVectorScaleY() float32 {
	rv := objc.SendIfResponds[float32](c.ID, objc.Sel("motionVectorScaleY"))
	return rv
}
func (c CaptureMTLFXFrameInterpolator) SetMotionVectorScaleY(value float32) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setMotionVectorScaleY:"), value)
}
func (c CaptureMTLFXFrameInterpolator) NearPlane() float32 {
	rv := objc.SendIfResponds[float32](c.ID, objc.Sel("nearPlane"))
	return rv
}
func (c CaptureMTLFXFrameInterpolator) SetNearPlane(value float32) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setNearPlane:"), value)
}
func (c CaptureMTLFXFrameInterpolator) OutputHeight() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("outputHeight"))
	return rv
}
func (c CaptureMTLFXFrameInterpolator) OutputOffsetX() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("outputOffsetX"))
	return rv
}
func (c CaptureMTLFXFrameInterpolator) SetOutputOffsetX(value uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setOutputOffsetX:"), value)
}
func (c CaptureMTLFXFrameInterpolator) OutputOffsetY() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("outputOffsetY"))
	return rv
}
func (c CaptureMTLFXFrameInterpolator) SetOutputOffsetY(value uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setOutputOffsetY:"), value)
}
func (c CaptureMTLFXFrameInterpolator) OutputTexture() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("outputTexture"))
	return rv
}
func (c CaptureMTLFXFrameInterpolator) SetOutputTexture(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setOutputTexture:"), value)
}
func (c CaptureMTLFXFrameInterpolator) OutputTextureFormat() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("outputTextureFormat"))
	return rv
}
func (c CaptureMTLFXFrameInterpolator) OutputTextureUsage() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("outputTextureUsage"))
	return rv
}
func (c CaptureMTLFXFrameInterpolator) OutputWidth() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("outputWidth"))
	return rv
}
func (c CaptureMTLFXFrameInterpolator) PrevColorTexture() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("prevColorTexture"))
	return rv
}
func (c CaptureMTLFXFrameInterpolator) SetPrevColorTexture(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setPrevColorTexture:"), value)
}
func (c CaptureMTLFXFrameInterpolator) ShouldResetHistory() bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("shouldResetHistory"))
	return rv
}
func (c CaptureMTLFXFrameInterpolator) SetShouldResetHistory(value bool) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setShouldResetHistory:"), value)
}
func (c CaptureMTLFXFrameInterpolator) StreamReference() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("streamReference"))
	return rv
}
func (c CaptureMTLFXFrameInterpolator) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](c.ID, objc.Sel("superclass"))
	return rv
}
func (c CaptureMTLFXFrameInterpolator) TraceContext() GTTraceContextRef {
	rv := objc.SendIfResponds[GTTraceContextRef](c.ID, objc.Sel("traceContext"))
	return GTTraceContextRef(rv)
}
func (c CaptureMTLFXFrameInterpolator) TraceStream() GTTraceStreamRef {
	rv := objc.SendIfResponds[GTTraceStreamRef](c.ID, objc.Sel("traceStream"))
	return GTTraceStreamRef(rv)
}
func (c CaptureMTLFXFrameInterpolator) UiTexture() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("uiTexture"))
	return rv
}
func (c CaptureMTLFXFrameInterpolator) SetUITexture(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setUITexture:"), value)
}
func (c CaptureMTLFXFrameInterpolator) IsUITextureComposited() bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("isUITextureComposited"))
	return rv
}
func (c CaptureMTLFXFrameInterpolator) SetIsUITextureComposited(value bool) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setIsUITextureComposited:"), value)
}
func (c CaptureMTLFXFrameInterpolator) UiTextureFormat() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("uiTextureFormat"))
	return rv
}
func (c CaptureMTLFXFrameInterpolator) UiTextureUsage() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("uiTextureUsage"))
	return rv
}
