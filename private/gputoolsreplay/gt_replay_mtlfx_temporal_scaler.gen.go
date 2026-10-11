// Code generated from Apple documentation for gputoolsreplay. DO NOT EDIT.

package gputoolsreplay

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTReplayMTLFXTemporalScaler] class.
var (
	_GTReplayMTLFXTemporalScalerClass     GTReplayMTLFXTemporalScalerClass
	_GTReplayMTLFXTemporalScalerClassOnce sync.Once
)

func getGTReplayMTLFXTemporalScalerClass() GTReplayMTLFXTemporalScalerClass {
	_GTReplayMTLFXTemporalScalerClassOnce.Do(func() {
		_GTReplayMTLFXTemporalScalerClass = GTReplayMTLFXTemporalScalerClass{class: objc.GetClass("GTReplayMTLFXTemporalScaler")}
	})
	return _GTReplayMTLFXTemporalScalerClass
}

// GetGTReplayMTLFXTemporalScalerClass returns the class object for GTReplayMTLFXTemporalScaler.
func GetGTReplayMTLFXTemporalScalerClass() GTReplayMTLFXTemporalScalerClass {
	return getGTReplayMTLFXTemporalScalerClass()
}

type GTReplayMTLFXTemporalScalerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTReplayMTLFXTemporalScalerClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTReplayMTLFXTemporalScalerClass) Alloc() GTReplayMTLFXTemporalScaler {
	rv := objc.SendIfResponds[GTReplayMTLFXTemporalScaler](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTReplayMTLFXTemporalScaler.EncodeToCommandQueue]
//   - [GTReplayMTLFXTemporalScaler.IsDepthReversed]
//   - [GTReplayMTLFXTemporalScaler.EncodeToCommandBuffer]
//   - [GTReplayMTLFXTemporalScaler.InitWithDeviceDescriptor]
//   - [GTReplayMTLFXTemporalScaler.PreviousJitterOffset]
//   - [GTReplayMTLFXTemporalScaler.SetPreviousJitterOffset]
//   - [GTReplayMTLFXTemporalScaler.CurrentWorldToViewMatrix]
//   - [GTReplayMTLFXTemporalScaler.SetCurrentWorldToViewMatrix]
//   - [GTReplayMTLFXTemporalScaler.CurrentViewToClipMatrix]
//   - [GTReplayMTLFXTemporalScaler.SetCurrentViewToClipMatrix]
//   - [GTReplayMTLFXTemporalScaler.PreviousWorldToViewMatrix]
//   - [GTReplayMTLFXTemporalScaler.SetPreviousWorldToViewMatrix]
//   - [GTReplayMTLFXTemporalScaler.PreviousViewToClipMatrix]
//   - [GTReplayMTLFXTemporalScaler.SetPreviousViewToClipMatrix]
//   - [GTReplayMTLFXTemporalScaler.DilatedMotionVectors]
//   - [GTReplayMTLFXTemporalScaler.DebugTexture]
//   - [GTReplayMTLFXTemporalScaler.SetDebugTexture]
//   - [GTReplayMTLFXTemporalScaler.ColorTextureUsage]
//   - [GTReplayMTLFXTemporalScaler.DepthTextureUsage]
//   - [GTReplayMTLFXTemporalScaler.MotionTextureUsage]
//   - [GTReplayMTLFXTemporalScaler.ReactiveTextureUsage]
//   - [GTReplayMTLFXTemporalScaler.OutputTextureUsage]
//   - [GTReplayMTLFXTemporalScaler.InputContentWidth]
//   - [GTReplayMTLFXTemporalScaler.SetInputContentWidth]
//   - [GTReplayMTLFXTemporalScaler.InputContentHeight]
//   - [GTReplayMTLFXTemporalScaler.SetInputContentHeight]
//   - [GTReplayMTLFXTemporalScaler.ColorTexture]
//   - [GTReplayMTLFXTemporalScaler.SetColorTexture]
//   - [GTReplayMTLFXTemporalScaler.DepthTexture]
//   - [GTReplayMTLFXTemporalScaler.SetDepthTexture]
//   - [GTReplayMTLFXTemporalScaler.MotionTexture]
//   - [GTReplayMTLFXTemporalScaler.SetMotionTexture]
//   - [GTReplayMTLFXTemporalScaler.OutputTexture]
//   - [GTReplayMTLFXTemporalScaler.SetOutputTexture]
//   - [GTReplayMTLFXTemporalScaler.ExposureTexture]
//   - [GTReplayMTLFXTemporalScaler.SetExposureTexture]
//   - [GTReplayMTLFXTemporalScaler.ReactiveMaskTexture]
//   - [GTReplayMTLFXTemporalScaler.SetReactiveMaskTexture]
//   - [GTReplayMTLFXTemporalScaler.PreExposure]
//   - [GTReplayMTLFXTemporalScaler.SetPreExposure]
//   - [GTReplayMTLFXTemporalScaler.JitterOffsetX]
//   - [GTReplayMTLFXTemporalScaler.SetJitterOffsetX]
//   - [GTReplayMTLFXTemporalScaler.JitterOffsetY]
//   - [GTReplayMTLFXTemporalScaler.SetJitterOffsetY]
//   - [GTReplayMTLFXTemporalScaler.MotionVectorScaleX]
//   - [GTReplayMTLFXTemporalScaler.SetMotionVectorScaleX]
//   - [GTReplayMTLFXTemporalScaler.MotionVectorScaleY]
//   - [GTReplayMTLFXTemporalScaler.SetMotionVectorScaleY]
//   - [GTReplayMTLFXTemporalScaler.Reset]
//   - [GTReplayMTLFXTemporalScaler.SetReset]
//   - [GTReplayMTLFXTemporalScaler.DepthReversed]
//   - [GTReplayMTLFXTemporalScaler.SetDepthReversed]
//   - [GTReplayMTLFXTemporalScaler.ColorTextureFormat]
//   - [GTReplayMTLFXTemporalScaler.DepthTextureFormat]
//   - [GTReplayMTLFXTemporalScaler.MotionTextureFormat]
//   - [GTReplayMTLFXTemporalScaler.ReactiveMaskTextureFormat]
//   - [GTReplayMTLFXTemporalScaler.OutputTextureFormat]
//   - [GTReplayMTLFXTemporalScaler.InputWidth]
//   - [GTReplayMTLFXTemporalScaler.InputHeight]
//   - [GTReplayMTLFXTemporalScaler.OutputWidth]
//   - [GTReplayMTLFXTemporalScaler.OutputHeight]
//   - [GTReplayMTLFXTemporalScaler.InputContentMinScale]
//   - [GTReplayMTLFXTemporalScaler.InputContentMaxScale]
//   - [GTReplayMTLFXTemporalScaler.Fence]
//   - [GTReplayMTLFXTemporalScaler.SetFence]
//   - [GTReplayMTLFXTemporalScaler.Hash]
//   - [GTReplayMTLFXTemporalScaler.Superclass]
//   - [GTReplayMTLFXTemporalScaler.Description]
//   - [GTReplayMTLFXTemporalScaler.DebugDescription]
type GTReplayMTLFXTemporalScaler struct {
	GTReplayWrapperBase
}

// GTReplayMTLFXTemporalScalerFromID constructs a [GTReplayMTLFXTemporalScaler] from an objc.ID.
func GTReplayMTLFXTemporalScalerFromID(id objc.ID) GTReplayMTLFXTemporalScaler {
	return GTReplayMTLFXTemporalScaler{GTReplayWrapperBase: GTReplayWrapperBaseFromID(id)}
}

// Ensure GTReplayMTLFXTemporalScaler implements IGTReplayMTLFXTemporalScaler.
var _ IGTReplayMTLFXTemporalScaler = GTReplayMTLFXTemporalScaler{}

// An interface definition for the [GTReplayMTLFXTemporalScaler] class.
//
// # Methods
//
//   - [IGTReplayMTLFXTemporalScaler.EncodeToCommandQueue]
//   - [IGTReplayMTLFXTemporalScaler.IsDepthReversed]
//   - [IGTReplayMTLFXTemporalScaler.EncodeToCommandBuffer]
//   - [IGTReplayMTLFXTemporalScaler.InitWithDeviceDescriptor]
//   - [IGTReplayMTLFXTemporalScaler.PreviousJitterOffset]
//   - [IGTReplayMTLFXTemporalScaler.SetPreviousJitterOffset]
//   - [IGTReplayMTLFXTemporalScaler.CurrentWorldToViewMatrix]
//   - [IGTReplayMTLFXTemporalScaler.SetCurrentWorldToViewMatrix]
//   - [IGTReplayMTLFXTemporalScaler.CurrentViewToClipMatrix]
//   - [IGTReplayMTLFXTemporalScaler.SetCurrentViewToClipMatrix]
//   - [IGTReplayMTLFXTemporalScaler.PreviousWorldToViewMatrix]
//   - [IGTReplayMTLFXTemporalScaler.SetPreviousWorldToViewMatrix]
//   - [IGTReplayMTLFXTemporalScaler.PreviousViewToClipMatrix]
//   - [IGTReplayMTLFXTemporalScaler.SetPreviousViewToClipMatrix]
//   - [IGTReplayMTLFXTemporalScaler.DilatedMotionVectors]
//   - [IGTReplayMTLFXTemporalScaler.DebugTexture]
//   - [IGTReplayMTLFXTemporalScaler.SetDebugTexture]
//   - [IGTReplayMTLFXTemporalScaler.ColorTextureUsage]
//   - [IGTReplayMTLFXTemporalScaler.DepthTextureUsage]
//   - [IGTReplayMTLFXTemporalScaler.MotionTextureUsage]
//   - [IGTReplayMTLFXTemporalScaler.ReactiveTextureUsage]
//   - [IGTReplayMTLFXTemporalScaler.OutputTextureUsage]
//   - [IGTReplayMTLFXTemporalScaler.InputContentWidth]
//   - [IGTReplayMTLFXTemporalScaler.SetInputContentWidth]
//   - [IGTReplayMTLFXTemporalScaler.InputContentHeight]
//   - [IGTReplayMTLFXTemporalScaler.SetInputContentHeight]
//   - [IGTReplayMTLFXTemporalScaler.ColorTexture]
//   - [IGTReplayMTLFXTemporalScaler.SetColorTexture]
//   - [IGTReplayMTLFXTemporalScaler.DepthTexture]
//   - [IGTReplayMTLFXTemporalScaler.SetDepthTexture]
//   - [IGTReplayMTLFXTemporalScaler.MotionTexture]
//   - [IGTReplayMTLFXTemporalScaler.SetMotionTexture]
//   - [IGTReplayMTLFXTemporalScaler.OutputTexture]
//   - [IGTReplayMTLFXTemporalScaler.SetOutputTexture]
//   - [IGTReplayMTLFXTemporalScaler.ExposureTexture]
//   - [IGTReplayMTLFXTemporalScaler.SetExposureTexture]
//   - [IGTReplayMTLFXTemporalScaler.ReactiveMaskTexture]
//   - [IGTReplayMTLFXTemporalScaler.SetReactiveMaskTexture]
//   - [IGTReplayMTLFXTemporalScaler.PreExposure]
//   - [IGTReplayMTLFXTemporalScaler.SetPreExposure]
//   - [IGTReplayMTLFXTemporalScaler.JitterOffsetX]
//   - [IGTReplayMTLFXTemporalScaler.SetJitterOffsetX]
//   - [IGTReplayMTLFXTemporalScaler.JitterOffsetY]
//   - [IGTReplayMTLFXTemporalScaler.SetJitterOffsetY]
//   - [IGTReplayMTLFXTemporalScaler.MotionVectorScaleX]
//   - [IGTReplayMTLFXTemporalScaler.SetMotionVectorScaleX]
//   - [IGTReplayMTLFXTemporalScaler.MotionVectorScaleY]
//   - [IGTReplayMTLFXTemporalScaler.SetMotionVectorScaleY]
//   - [IGTReplayMTLFXTemporalScaler.Reset]
//   - [IGTReplayMTLFXTemporalScaler.SetReset]
//   - [IGTReplayMTLFXTemporalScaler.DepthReversed]
//   - [IGTReplayMTLFXTemporalScaler.SetDepthReversed]
//   - [IGTReplayMTLFXTemporalScaler.ColorTextureFormat]
//   - [IGTReplayMTLFXTemporalScaler.DepthTextureFormat]
//   - [IGTReplayMTLFXTemporalScaler.MotionTextureFormat]
//   - [IGTReplayMTLFXTemporalScaler.ReactiveMaskTextureFormat]
//   - [IGTReplayMTLFXTemporalScaler.OutputTextureFormat]
//   - [IGTReplayMTLFXTemporalScaler.InputWidth]
//   - [IGTReplayMTLFXTemporalScaler.InputHeight]
//   - [IGTReplayMTLFXTemporalScaler.OutputWidth]
//   - [IGTReplayMTLFXTemporalScaler.OutputHeight]
//   - [IGTReplayMTLFXTemporalScaler.InputContentMinScale]
//   - [IGTReplayMTLFXTemporalScaler.InputContentMaxScale]
//   - [IGTReplayMTLFXTemporalScaler.Fence]
//   - [IGTReplayMTLFXTemporalScaler.SetFence]
//   - [IGTReplayMTLFXTemporalScaler.Hash]
//   - [IGTReplayMTLFXTemporalScaler.Superclass]
//   - [IGTReplayMTLFXTemporalScaler.Description]
//   - [IGTReplayMTLFXTemporalScaler.DebugDescription]
type IGTReplayMTLFXTemporalScaler interface {
	IGTReplayWrapperBase

	// Topic: Methods

	EncodeToCommandQueue(queue objectivec.IObject)
	IsDepthReversed() bool
	EncodeToCommandBuffer(buffer objectivec.IObject)
	InitWithDeviceDescriptor(device objectivec.IObject, descriptor objectivec.IObject) GTReplayMTLFXTemporalScaler
	PreviousJitterOffset() unsafe.Pointer
	SetPreviousJitterOffset(value unsafe.Pointer)
	CurrentWorldToViewMatrix() unsafe.Pointer
	SetCurrentWorldToViewMatrix(value unsafe.Pointer)
	CurrentViewToClipMatrix() unsafe.Pointer
	SetCurrentViewToClipMatrix(value unsafe.Pointer)
	PreviousWorldToViewMatrix() unsafe.Pointer
	SetPreviousWorldToViewMatrix(value unsafe.Pointer)
	PreviousViewToClipMatrix() unsafe.Pointer
	SetPreviousViewToClipMatrix(value unsafe.Pointer)
	DilatedMotionVectors() unsafe.Pointer
	DebugTexture() unsafe.Pointer
	SetDebugTexture(value unsafe.Pointer)
	ColorTextureUsage() uint64
	DepthTextureUsage() uint64
	MotionTextureUsage() uint64
	ReactiveTextureUsage() uint64
	OutputTextureUsage() uint64
	InputContentWidth() uint64
	SetInputContentWidth(value uint64)
	InputContentHeight() uint64
	SetInputContentHeight(value uint64)
	ColorTexture() unsafe.Pointer
	SetColorTexture(value unsafe.Pointer)
	DepthTexture() unsafe.Pointer
	SetDepthTexture(value unsafe.Pointer)
	MotionTexture() unsafe.Pointer
	SetMotionTexture(value unsafe.Pointer)
	OutputTexture() unsafe.Pointer
	SetOutputTexture(value unsafe.Pointer)
	ExposureTexture() unsafe.Pointer
	SetExposureTexture(value unsafe.Pointer)
	ReactiveMaskTexture() unsafe.Pointer
	SetReactiveMaskTexture(value unsafe.Pointer)
	PreExposure() float32
	SetPreExposure(value float32)
	JitterOffsetX() float32
	SetJitterOffsetX(value float32)
	JitterOffsetY() float32
	SetJitterOffsetY(value float32)
	MotionVectorScaleX() float32
	SetMotionVectorScaleX(value float32)
	MotionVectorScaleY() float32
	SetMotionVectorScaleY(value float32)
	Reset() bool
	SetReset(value bool)
	DepthReversed() bool
	SetDepthReversed(value bool)
	ColorTextureFormat() uint64
	DepthTextureFormat() uint64
	MotionTextureFormat() uint64
	ReactiveMaskTextureFormat() uint64
	OutputTextureFormat() uint64
	InputWidth() uint64
	InputHeight() uint64
	OutputWidth() uint64
	OutputHeight() uint64
	InputContentMinScale() float32
	InputContentMaxScale() float32
	Fence() unsafe.Pointer
	SetFence(value unsafe.Pointer)
	Hash() uint64
	Superclass() objectivec.Class
	Description() string
	DebugDescription() string
}

// Init initializes the instance.
func (g GTReplayMTLFXTemporalScaler) Init() GTReplayMTLFXTemporalScaler {
	rv := objc.SendIfResponds[GTReplayMTLFXTemporalScaler](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTReplayMTLFXTemporalScaler) Autorelease() GTReplayMTLFXTemporalScaler {
	rv := objc.SendIfResponds[GTReplayMTLFXTemporalScaler](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTReplayMTLFXTemporalScaler creates a new GTReplayMTLFXTemporalScaler instance.
func NewGTReplayMTLFXTemporalScaler() GTReplayMTLFXTemporalScaler {
	class := getGTReplayMTLFXTemporalScalerClass()
	rv := objc.SendIfResponds[GTReplayMTLFXTemporalScaler](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTReplayMTLFXTemporalScalerWithDeviceDescriptor(device objectivec.IObject, descriptor objectivec.IObject) GTReplayMTLFXTemporalScaler {
	instance := getGTReplayMTLFXTemporalScalerClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDevice:descriptor:"), device, descriptor)
	return GTReplayMTLFXTemporalScalerFromID(rv)
}

func (g GTReplayMTLFXTemporalScaler) EncodeToCommandQueue(queue objectivec.IObject) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("encodeToCommandQueue:"), queue)
}
func (g GTReplayMTLFXTemporalScaler) IsDepthReversed() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("isDepthReversed"))
	return rv
}
func (g GTReplayMTLFXTemporalScaler) EncodeToCommandBuffer(buffer objectivec.IObject) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("encodeToCommandBuffer:"), buffer)
}
func (g GTReplayMTLFXTemporalScaler) InitWithDeviceDescriptor(device objectivec.IObject, descriptor objectivec.IObject) GTReplayMTLFXTemporalScaler {
	rv := objc.SendIfResponds[GTReplayMTLFXTemporalScaler](g.ID, objc.Sel("initWithDevice:descriptor:"), device, descriptor)
	return rv
}

func (_GTReplayMTLFXTemporalScalerClass GTReplayMTLFXTemporalScalerClass) WrapperWithDeviceDescriptor(device objectivec.IObject, descriptor objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_GTReplayMTLFXTemporalScalerClass.class), objc.Sel("wrapperWithDevice:descriptor:"), device, descriptor)
	return objectivec.Object{ID: rv}
}

func (g GTReplayMTLFXTemporalScaler) PreviousJitterOffset() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("previousJitterOffset"))
	return rv
}
func (g GTReplayMTLFXTemporalScaler) SetPreviousJitterOffset(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setPreviousJitterOffset:"), value)
}
func (g GTReplayMTLFXTemporalScaler) CurrentWorldToViewMatrix() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("currentWorldToViewMatrix"))
	return rv
}
func (g GTReplayMTLFXTemporalScaler) SetCurrentWorldToViewMatrix(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setCurrentWorldToViewMatrix:"), value)
}
func (g GTReplayMTLFXTemporalScaler) CurrentViewToClipMatrix() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("currentViewToClipMatrix"))
	return rv
}
func (g GTReplayMTLFXTemporalScaler) SetCurrentViewToClipMatrix(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setCurrentViewToClipMatrix:"), value)
}
func (g GTReplayMTLFXTemporalScaler) PreviousWorldToViewMatrix() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("previousWorldToViewMatrix"))
	return rv
}
func (g GTReplayMTLFXTemporalScaler) SetPreviousWorldToViewMatrix(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setPreviousWorldToViewMatrix:"), value)
}
func (g GTReplayMTLFXTemporalScaler) PreviousViewToClipMatrix() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("previousViewToClipMatrix"))
	return rv
}
func (g GTReplayMTLFXTemporalScaler) SetPreviousViewToClipMatrix(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setPreviousViewToClipMatrix:"), value)
}
func (g GTReplayMTLFXTemporalScaler) DilatedMotionVectors() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("dilatedMotionVectors"))
	return rv
}
func (g GTReplayMTLFXTemporalScaler) DebugTexture() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("debugTexture"))
	return rv
}
func (g GTReplayMTLFXTemporalScaler) SetDebugTexture(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setDebugTexture:"), value)
}
func (g GTReplayMTLFXTemporalScaler) ColorTextureUsage() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("colorTextureUsage"))
	return rv
}
func (g GTReplayMTLFXTemporalScaler) DepthTextureUsage() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("depthTextureUsage"))
	return rv
}
func (g GTReplayMTLFXTemporalScaler) MotionTextureUsage() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("motionTextureUsage"))
	return rv
}
func (g GTReplayMTLFXTemporalScaler) ReactiveTextureUsage() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("reactiveTextureUsage"))
	return rv
}
func (g GTReplayMTLFXTemporalScaler) OutputTextureUsage() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("outputTextureUsage"))
	return rv
}
func (g GTReplayMTLFXTemporalScaler) InputContentWidth() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("inputContentWidth"))
	return rv
}
func (g GTReplayMTLFXTemporalScaler) SetInputContentWidth(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setInputContentWidth:"), value)
}
func (g GTReplayMTLFXTemporalScaler) InputContentHeight() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("inputContentHeight"))
	return rv
}
func (g GTReplayMTLFXTemporalScaler) SetInputContentHeight(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setInputContentHeight:"), value)
}
func (g GTReplayMTLFXTemporalScaler) ColorTexture() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("colorTexture"))
	return rv
}
func (g GTReplayMTLFXTemporalScaler) SetColorTexture(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setColorTexture:"), value)
}
func (g GTReplayMTLFXTemporalScaler) DepthTexture() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("depthTexture"))
	return rv
}
func (g GTReplayMTLFXTemporalScaler) SetDepthTexture(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setDepthTexture:"), value)
}
func (g GTReplayMTLFXTemporalScaler) MotionTexture() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("motionTexture"))
	return rv
}
func (g GTReplayMTLFXTemporalScaler) SetMotionTexture(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setMotionTexture:"), value)
}
func (g GTReplayMTLFXTemporalScaler) OutputTexture() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("outputTexture"))
	return rv
}
func (g GTReplayMTLFXTemporalScaler) SetOutputTexture(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setOutputTexture:"), value)
}
func (g GTReplayMTLFXTemporalScaler) ExposureTexture() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("exposureTexture"))
	return rv
}
func (g GTReplayMTLFXTemporalScaler) SetExposureTexture(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setExposureTexture:"), value)
}
func (g GTReplayMTLFXTemporalScaler) ReactiveMaskTexture() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("reactiveMaskTexture"))
	return rv
}
func (g GTReplayMTLFXTemporalScaler) SetReactiveMaskTexture(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setReactiveMaskTexture:"), value)
}
func (g GTReplayMTLFXTemporalScaler) PreExposure() float32 {
	rv := objc.SendIfResponds[float32](g.ID, objc.Sel("preExposure"))
	return rv
}
func (g GTReplayMTLFXTemporalScaler) SetPreExposure(value float32) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setPreExposure:"), value)
}
func (g GTReplayMTLFXTemporalScaler) JitterOffsetX() float32 {
	rv := objc.SendIfResponds[float32](g.ID, objc.Sel("jitterOffsetX"))
	return rv
}
func (g GTReplayMTLFXTemporalScaler) SetJitterOffsetX(value float32) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setJitterOffsetX:"), value)
}
func (g GTReplayMTLFXTemporalScaler) JitterOffsetY() float32 {
	rv := objc.SendIfResponds[float32](g.ID, objc.Sel("jitterOffsetY"))
	return rv
}
func (g GTReplayMTLFXTemporalScaler) SetJitterOffsetY(value float32) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setJitterOffsetY:"), value)
}
func (g GTReplayMTLFXTemporalScaler) MotionVectorScaleX() float32 {
	rv := objc.SendIfResponds[float32](g.ID, objc.Sel("motionVectorScaleX"))
	return rv
}
func (g GTReplayMTLFXTemporalScaler) SetMotionVectorScaleX(value float32) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setMotionVectorScaleX:"), value)
}
func (g GTReplayMTLFXTemporalScaler) MotionVectorScaleY() float32 {
	rv := objc.SendIfResponds[float32](g.ID, objc.Sel("motionVectorScaleY"))
	return rv
}
func (g GTReplayMTLFXTemporalScaler) SetMotionVectorScaleY(value float32) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setMotionVectorScaleY:"), value)
}
func (g GTReplayMTLFXTemporalScaler) Reset() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("reset"))
	return rv
}
func (g GTReplayMTLFXTemporalScaler) SetReset(value bool) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setReset:"), value)
}
func (g GTReplayMTLFXTemporalScaler) DepthReversed() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("depthReversed"))
	return rv
}
func (g GTReplayMTLFXTemporalScaler) SetDepthReversed(value bool) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setDepthReversed:"), value)
}
func (g GTReplayMTLFXTemporalScaler) ColorTextureFormat() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("colorTextureFormat"))
	return rv
}
func (g GTReplayMTLFXTemporalScaler) DepthTextureFormat() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("depthTextureFormat"))
	return rv
}
func (g GTReplayMTLFXTemporalScaler) MotionTextureFormat() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("motionTextureFormat"))
	return rv
}
func (g GTReplayMTLFXTemporalScaler) ReactiveMaskTextureFormat() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("reactiveMaskTextureFormat"))
	return rv
}
func (g GTReplayMTLFXTemporalScaler) OutputTextureFormat() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("outputTextureFormat"))
	return rv
}
func (g GTReplayMTLFXTemporalScaler) InputWidth() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("inputWidth"))
	return rv
}
func (g GTReplayMTLFXTemporalScaler) InputHeight() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("inputHeight"))
	return rv
}
func (g GTReplayMTLFXTemporalScaler) OutputWidth() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("outputWidth"))
	return rv
}
func (g GTReplayMTLFXTemporalScaler) OutputHeight() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("outputHeight"))
	return rv
}
func (g GTReplayMTLFXTemporalScaler) InputContentMinScale() float32 {
	rv := objc.SendIfResponds[float32](g.ID, objc.Sel("inputContentMinScale"))
	return rv
}
func (g GTReplayMTLFXTemporalScaler) InputContentMaxScale() float32 {
	rv := objc.SendIfResponds[float32](g.ID, objc.Sel("inputContentMaxScale"))
	return rv
}
func (g GTReplayMTLFXTemporalScaler) Fence() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("fence"))
	return rv
}
func (g GTReplayMTLFXTemporalScaler) SetFence(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setFence:"), value)
}
func (g GTReplayMTLFXTemporalScaler) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("hash"))
	return rv
}
func (g GTReplayMTLFXTemporalScaler) Superclass() objectivec.Class {
	rv := objc.SendIfResponds[objectivec.Class](g.ID, objc.Sel("superclass"))
	return objectivec.Class(rv)
}
func (g GTReplayMTLFXTemporalScaler) Description() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTReplayMTLFXTemporalScaler) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
