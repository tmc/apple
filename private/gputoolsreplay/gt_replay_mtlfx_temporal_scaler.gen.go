// Code generated from Apple documentation for gputoolsreplay. DO NOT EDIT.

package gputoolsreplay

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/corefoundation"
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
//   - [GTReplayMTLFXTemporalScaler.ColorContentOffsetX]
//   - [GTReplayMTLFXTemporalScaler.SetColorContentOffsetX]
//   - [GTReplayMTLFXTemporalScaler.ColorContentOffsetY]
//   - [GTReplayMTLFXTemporalScaler.SetColorContentOffsetY]
//   - [GTReplayMTLFXTemporalScaler.ColorTexture]
//   - [GTReplayMTLFXTemporalScaler.SetColorTexture]
//   - [GTReplayMTLFXTemporalScaler.ColorTextureFormat]
//   - [GTReplayMTLFXTemporalScaler.ColorTextureUsage]
//   - [GTReplayMTLFXTemporalScaler.DebugTexture]
//   - [GTReplayMTLFXTemporalScaler.SetDebugTexture]
//   - [GTReplayMTLFXTemporalScaler.DepthContentOffsetX]
//   - [GTReplayMTLFXTemporalScaler.SetDepthContentOffsetX]
//   - [GTReplayMTLFXTemporalScaler.DepthContentOffsetY]
//   - [GTReplayMTLFXTemporalScaler.SetDepthContentOffsetY]
//   - [GTReplayMTLFXTemporalScaler.DepthTexture]
//   - [GTReplayMTLFXTemporalScaler.SetDepthTexture]
//   - [GTReplayMTLFXTemporalScaler.DepthTextureFormat]
//   - [GTReplayMTLFXTemporalScaler.DepthTextureUsage]
//   - [GTReplayMTLFXTemporalScaler.DilatedMotionVectors]
//   - [GTReplayMTLFXTemporalScaler.EncodeToCommandBuffer]
//   - [GTReplayMTLFXTemporalScaler.EncodeToCommandQueue]
//   - [GTReplayMTLFXTemporalScaler.ExposureTexture]
//   - [GTReplayMTLFXTemporalScaler.SetExposureTexture]
//   - [GTReplayMTLFXTemporalScaler.Fence]
//   - [GTReplayMTLFXTemporalScaler.SetFence]
//   - [GTReplayMTLFXTemporalScaler.InputContentHeight]
//   - [GTReplayMTLFXTemporalScaler.SetInputContentHeight]
//   - [GTReplayMTLFXTemporalScaler.InputContentMaxScale]
//   - [GTReplayMTLFXTemporalScaler.InputContentMinScale]
//   - [GTReplayMTLFXTemporalScaler.InputContentWidth]
//   - [GTReplayMTLFXTemporalScaler.SetInputContentWidth]
//   - [GTReplayMTLFXTemporalScaler.InputHeight]
//   - [GTReplayMTLFXTemporalScaler.InputWidth]
//   - [GTReplayMTLFXTemporalScaler.JitterOffsetX]
//   - [GTReplayMTLFXTemporalScaler.SetJitterOffsetX]
//   - [GTReplayMTLFXTemporalScaler.JitterOffsetY]
//   - [GTReplayMTLFXTemporalScaler.SetJitterOffsetY]
//   - [GTReplayMTLFXTemporalScaler.MotionContentOffsetX]
//   - [GTReplayMTLFXTemporalScaler.SetMotionContentOffsetX]
//   - [GTReplayMTLFXTemporalScaler.MotionContentOffsetY]
//   - [GTReplayMTLFXTemporalScaler.SetMotionContentOffsetY]
//   - [GTReplayMTLFXTemporalScaler.MotionTexture]
//   - [GTReplayMTLFXTemporalScaler.SetMotionTexture]
//   - [GTReplayMTLFXTemporalScaler.MotionTextureFormat]
//   - [GTReplayMTLFXTemporalScaler.MotionTextureUsage]
//   - [GTReplayMTLFXTemporalScaler.MotionVectorScaleX]
//   - [GTReplayMTLFXTemporalScaler.SetMotionVectorScaleX]
//   - [GTReplayMTLFXTemporalScaler.MotionVectorScaleY]
//   - [GTReplayMTLFXTemporalScaler.SetMotionVectorScaleY]
//   - [GTReplayMTLFXTemporalScaler.OutputHeight]
//   - [GTReplayMTLFXTemporalScaler.OutputOffsetX]
//   - [GTReplayMTLFXTemporalScaler.SetOutputOffsetX]
//   - [GTReplayMTLFXTemporalScaler.OutputOffsetY]
//   - [GTReplayMTLFXTemporalScaler.SetOutputOffsetY]
//   - [GTReplayMTLFXTemporalScaler.OutputTexture]
//   - [GTReplayMTLFXTemporalScaler.SetOutputTexture]
//   - [GTReplayMTLFXTemporalScaler.OutputTextureFormat]
//   - [GTReplayMTLFXTemporalScaler.OutputTextureUsage]
//   - [GTReplayMTLFXTemporalScaler.OutputWidth]
//   - [GTReplayMTLFXTemporalScaler.PreExposure]
//   - [GTReplayMTLFXTemporalScaler.SetPreExposure]
//   - [GTReplayMTLFXTemporalScaler.PreviousJitterOffset]
//   - [GTReplayMTLFXTemporalScaler.SetPreviousJitterOffset]
//   - [GTReplayMTLFXTemporalScaler.ReactiveMaskContentOffsetX]
//   - [GTReplayMTLFXTemporalScaler.SetReactiveMaskContentOffsetX]
//   - [GTReplayMTLFXTemporalScaler.ReactiveMaskContentOffsetY]
//   - [GTReplayMTLFXTemporalScaler.SetReactiveMaskContentOffsetY]
//   - [GTReplayMTLFXTemporalScaler.ReactiveMaskTexture]
//   - [GTReplayMTLFXTemporalScaler.SetReactiveMaskTexture]
//   - [GTReplayMTLFXTemporalScaler.ReactiveMaskTextureFormat]
//   - [GTReplayMTLFXTemporalScaler.ReactiveMaskTextureUsage]
//   - [GTReplayMTLFXTemporalScaler.ReactiveTextureUsage]
//   - [GTReplayMTLFXTemporalScaler.Reset]
//   - [GTReplayMTLFXTemporalScaler.SetReset]
//   - [GTReplayMTLFXTemporalScaler.InitWithDeviceDescriptor]
//   - [GTReplayMTLFXTemporalScaler.DebugDescription]
//   - [GTReplayMTLFXTemporalScaler.IsDepthReversed]
//   - [GTReplayMTLFXTemporalScaler.SetDepthReversed]
//   - [GTReplayMTLFXTemporalScaler.Description]
//   - [GTReplayMTLFXTemporalScaler.Hash]
//   - [GTReplayMTLFXTemporalScaler.Superclass]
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
//   - [IGTReplayMTLFXTemporalScaler.ColorContentOffsetX]
//   - [IGTReplayMTLFXTemporalScaler.SetColorContentOffsetX]
//   - [IGTReplayMTLFXTemporalScaler.ColorContentOffsetY]
//   - [IGTReplayMTLFXTemporalScaler.SetColorContentOffsetY]
//   - [IGTReplayMTLFXTemporalScaler.ColorTexture]
//   - [IGTReplayMTLFXTemporalScaler.SetColorTexture]
//   - [IGTReplayMTLFXTemporalScaler.ColorTextureFormat]
//   - [IGTReplayMTLFXTemporalScaler.ColorTextureUsage]
//   - [IGTReplayMTLFXTemporalScaler.DebugTexture]
//   - [IGTReplayMTLFXTemporalScaler.SetDebugTexture]
//   - [IGTReplayMTLFXTemporalScaler.DepthContentOffsetX]
//   - [IGTReplayMTLFXTemporalScaler.SetDepthContentOffsetX]
//   - [IGTReplayMTLFXTemporalScaler.DepthContentOffsetY]
//   - [IGTReplayMTLFXTemporalScaler.SetDepthContentOffsetY]
//   - [IGTReplayMTLFXTemporalScaler.DepthTexture]
//   - [IGTReplayMTLFXTemporalScaler.SetDepthTexture]
//   - [IGTReplayMTLFXTemporalScaler.DepthTextureFormat]
//   - [IGTReplayMTLFXTemporalScaler.DepthTextureUsage]
//   - [IGTReplayMTLFXTemporalScaler.DilatedMotionVectors]
//   - [IGTReplayMTLFXTemporalScaler.EncodeToCommandBuffer]
//   - [IGTReplayMTLFXTemporalScaler.EncodeToCommandQueue]
//   - [IGTReplayMTLFXTemporalScaler.ExposureTexture]
//   - [IGTReplayMTLFXTemporalScaler.SetExposureTexture]
//   - [IGTReplayMTLFXTemporalScaler.Fence]
//   - [IGTReplayMTLFXTemporalScaler.SetFence]
//   - [IGTReplayMTLFXTemporalScaler.InputContentHeight]
//   - [IGTReplayMTLFXTemporalScaler.SetInputContentHeight]
//   - [IGTReplayMTLFXTemporalScaler.InputContentMaxScale]
//   - [IGTReplayMTLFXTemporalScaler.InputContentMinScale]
//   - [IGTReplayMTLFXTemporalScaler.InputContentWidth]
//   - [IGTReplayMTLFXTemporalScaler.SetInputContentWidth]
//   - [IGTReplayMTLFXTemporalScaler.InputHeight]
//   - [IGTReplayMTLFXTemporalScaler.InputWidth]
//   - [IGTReplayMTLFXTemporalScaler.JitterOffsetX]
//   - [IGTReplayMTLFXTemporalScaler.SetJitterOffsetX]
//   - [IGTReplayMTLFXTemporalScaler.JitterOffsetY]
//   - [IGTReplayMTLFXTemporalScaler.SetJitterOffsetY]
//   - [IGTReplayMTLFXTemporalScaler.MotionContentOffsetX]
//   - [IGTReplayMTLFXTemporalScaler.SetMotionContentOffsetX]
//   - [IGTReplayMTLFXTemporalScaler.MotionContentOffsetY]
//   - [IGTReplayMTLFXTemporalScaler.SetMotionContentOffsetY]
//   - [IGTReplayMTLFXTemporalScaler.MotionTexture]
//   - [IGTReplayMTLFXTemporalScaler.SetMotionTexture]
//   - [IGTReplayMTLFXTemporalScaler.MotionTextureFormat]
//   - [IGTReplayMTLFXTemporalScaler.MotionTextureUsage]
//   - [IGTReplayMTLFXTemporalScaler.MotionVectorScaleX]
//   - [IGTReplayMTLFXTemporalScaler.SetMotionVectorScaleX]
//   - [IGTReplayMTLFXTemporalScaler.MotionVectorScaleY]
//   - [IGTReplayMTLFXTemporalScaler.SetMotionVectorScaleY]
//   - [IGTReplayMTLFXTemporalScaler.OutputHeight]
//   - [IGTReplayMTLFXTemporalScaler.OutputOffsetX]
//   - [IGTReplayMTLFXTemporalScaler.SetOutputOffsetX]
//   - [IGTReplayMTLFXTemporalScaler.OutputOffsetY]
//   - [IGTReplayMTLFXTemporalScaler.SetOutputOffsetY]
//   - [IGTReplayMTLFXTemporalScaler.OutputTexture]
//   - [IGTReplayMTLFXTemporalScaler.SetOutputTexture]
//   - [IGTReplayMTLFXTemporalScaler.OutputTextureFormat]
//   - [IGTReplayMTLFXTemporalScaler.OutputTextureUsage]
//   - [IGTReplayMTLFXTemporalScaler.OutputWidth]
//   - [IGTReplayMTLFXTemporalScaler.PreExposure]
//   - [IGTReplayMTLFXTemporalScaler.SetPreExposure]
//   - [IGTReplayMTLFXTemporalScaler.PreviousJitterOffset]
//   - [IGTReplayMTLFXTemporalScaler.SetPreviousJitterOffset]
//   - [IGTReplayMTLFXTemporalScaler.ReactiveMaskContentOffsetX]
//   - [IGTReplayMTLFXTemporalScaler.SetReactiveMaskContentOffsetX]
//   - [IGTReplayMTLFXTemporalScaler.ReactiveMaskContentOffsetY]
//   - [IGTReplayMTLFXTemporalScaler.SetReactiveMaskContentOffsetY]
//   - [IGTReplayMTLFXTemporalScaler.ReactiveMaskTexture]
//   - [IGTReplayMTLFXTemporalScaler.SetReactiveMaskTexture]
//   - [IGTReplayMTLFXTemporalScaler.ReactiveMaskTextureFormat]
//   - [IGTReplayMTLFXTemporalScaler.ReactiveMaskTextureUsage]
//   - [IGTReplayMTLFXTemporalScaler.ReactiveTextureUsage]
//   - [IGTReplayMTLFXTemporalScaler.Reset]
//   - [IGTReplayMTLFXTemporalScaler.SetReset]
//   - [IGTReplayMTLFXTemporalScaler.InitWithDeviceDescriptor]
//   - [IGTReplayMTLFXTemporalScaler.DebugDescription]
//   - [IGTReplayMTLFXTemporalScaler.IsDepthReversed]
//   - [IGTReplayMTLFXTemporalScaler.SetDepthReversed]
//   - [IGTReplayMTLFXTemporalScaler.Description]
//   - [IGTReplayMTLFXTemporalScaler.Hash]
//   - [IGTReplayMTLFXTemporalScaler.Superclass]
type IGTReplayMTLFXTemporalScaler interface {
	IGTReplayWrapperBase

	// Topic: Methods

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
	SetPreviousJitterOffset(value corefoundation.CGPoint)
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
	InitWithDeviceDescriptor(device objectivec.IObject, descriptor objectivec.IObject) GTReplayMTLFXTemporalScaler
	DebugDescription() string
	IsDepthReversed() bool
	SetDepthReversed(value bool)
	Description() string
	Hash() uint64
	Superclass() objc.Class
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
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithDevice:descriptor:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTReplayMTLFXTemporalScaler{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDevice:descriptor:"), device, descriptor)
	return GTReplayMTLFXTemporalScalerFromID(rv)
}

func (g GTReplayMTLFXTemporalScaler) EncodeToCommandBuffer(buffer objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("encodeToCommandBuffer:"), buffer)
}
func (g GTReplayMTLFXTemporalScaler) EncodeToCommandQueue(queue objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("encodeToCommandQueue:"), queue)
}
func (g GTReplayMTLFXTemporalScaler) InitWithDeviceDescriptor(device objectivec.IObject, descriptor objectivec.IObject) GTReplayMTLFXTemporalScaler {
	rv := objc.SendIfResponds[GTReplayMTLFXTemporalScaler](g.ID, objc.Sel("initWithDevice:descriptor:"), device, descriptor)
	return rv
}

func (_GTReplayMTLFXTemporalScalerClass GTReplayMTLFXTemporalScalerClass) WrapperWithDeviceDescriptor(device objectivec.IObject, descriptor objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_GTReplayMTLFXTemporalScalerClass.class), objc.Sel("wrapperWithDevice:descriptor:"), device, descriptor)
	return objectivec.Object{ID: rv}
}

func (g GTReplayMTLFXTemporalScaler) ColorContentOffsetX() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("colorContentOffsetX"))
	return rv
}
func (g GTReplayMTLFXTemporalScaler) SetColorContentOffsetX(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setColorContentOffsetX:"), value)
}
func (g GTReplayMTLFXTemporalScaler) ColorContentOffsetY() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("colorContentOffsetY"))
	return rv
}
func (g GTReplayMTLFXTemporalScaler) SetColorContentOffsetY(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setColorContentOffsetY:"), value)
}
func (g GTReplayMTLFXTemporalScaler) ColorTexture() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("colorTexture"))
	return rv
}
func (g GTReplayMTLFXTemporalScaler) SetColorTexture(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setColorTexture:"), value)
}
func (g GTReplayMTLFXTemporalScaler) ColorTextureFormat() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("colorTextureFormat"))
	return rv
}
func (g GTReplayMTLFXTemporalScaler) ColorTextureUsage() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("colorTextureUsage"))
	return rv
}
func (g GTReplayMTLFXTemporalScaler) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTReplayMTLFXTemporalScaler) DebugTexture() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("debugTexture"))
	return rv
}
func (g GTReplayMTLFXTemporalScaler) SetDebugTexture(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setDebugTexture:"), value)
}
func (g GTReplayMTLFXTemporalScaler) DepthContentOffsetX() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("depthContentOffsetX"))
	return rv
}
func (g GTReplayMTLFXTemporalScaler) SetDepthContentOffsetX(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setDepthContentOffsetX:"), value)
}
func (g GTReplayMTLFXTemporalScaler) DepthContentOffsetY() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("depthContentOffsetY"))
	return rv
}
func (g GTReplayMTLFXTemporalScaler) SetDepthContentOffsetY(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setDepthContentOffsetY:"), value)
}
func (g GTReplayMTLFXTemporalScaler) IsDepthReversed() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("isDepthReversed"))
	return rv
}
func (g GTReplayMTLFXTemporalScaler) SetDepthReversed(value bool) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setDepthReversed:"), value)
}
func (g GTReplayMTLFXTemporalScaler) DepthTexture() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("depthTexture"))
	return rv
}
func (g GTReplayMTLFXTemporalScaler) SetDepthTexture(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setDepthTexture:"), value)
}
func (g GTReplayMTLFXTemporalScaler) DepthTextureFormat() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("depthTextureFormat"))
	return rv
}
func (g GTReplayMTLFXTemporalScaler) DepthTextureUsage() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("depthTextureUsage"))
	return rv
}
func (g GTReplayMTLFXTemporalScaler) Description() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTReplayMTLFXTemporalScaler) DilatedMotionVectors() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("dilatedMotionVectors"))
	return rv
}
func (g GTReplayMTLFXTemporalScaler) ExposureTexture() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("exposureTexture"))
	return rv
}
func (g GTReplayMTLFXTemporalScaler) SetExposureTexture(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setExposureTexture:"), value)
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
func (g GTReplayMTLFXTemporalScaler) InputContentHeight() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("inputContentHeight"))
	return rv
}
func (g GTReplayMTLFXTemporalScaler) SetInputContentHeight(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setInputContentHeight:"), value)
}
func (g GTReplayMTLFXTemporalScaler) InputContentMaxScale() float32 {
	rv := objc.SendIfResponds[float32](g.ID, objc.Sel("inputContentMaxScale"))
	return rv
}
func (g GTReplayMTLFXTemporalScaler) InputContentMinScale() float32 {
	rv := objc.SendIfResponds[float32](g.ID, objc.Sel("inputContentMinScale"))
	return rv
}
func (g GTReplayMTLFXTemporalScaler) InputContentWidth() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("inputContentWidth"))
	return rv
}
func (g GTReplayMTLFXTemporalScaler) SetInputContentWidth(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setInputContentWidth:"), value)
}
func (g GTReplayMTLFXTemporalScaler) InputHeight() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("inputHeight"))
	return rv
}
func (g GTReplayMTLFXTemporalScaler) InputWidth() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("inputWidth"))
	return rv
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
func (g GTReplayMTLFXTemporalScaler) MotionContentOffsetX() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("motionContentOffsetX"))
	return rv
}
func (g GTReplayMTLFXTemporalScaler) SetMotionContentOffsetX(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setMotionContentOffsetX:"), value)
}
func (g GTReplayMTLFXTemporalScaler) MotionContentOffsetY() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("motionContentOffsetY"))
	return rv
}
func (g GTReplayMTLFXTemporalScaler) SetMotionContentOffsetY(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setMotionContentOffsetY:"), value)
}
func (g GTReplayMTLFXTemporalScaler) MotionTexture() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("motionTexture"))
	return rv
}
func (g GTReplayMTLFXTemporalScaler) SetMotionTexture(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setMotionTexture:"), value)
}
func (g GTReplayMTLFXTemporalScaler) MotionTextureFormat() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("motionTextureFormat"))
	return rv
}
func (g GTReplayMTLFXTemporalScaler) MotionTextureUsage() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("motionTextureUsage"))
	return rv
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
func (g GTReplayMTLFXTemporalScaler) OutputHeight() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("outputHeight"))
	return rv
}
func (g GTReplayMTLFXTemporalScaler) OutputOffsetX() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("outputOffsetX"))
	return rv
}
func (g GTReplayMTLFXTemporalScaler) SetOutputOffsetX(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setOutputOffsetX:"), value)
}
func (g GTReplayMTLFXTemporalScaler) OutputOffsetY() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("outputOffsetY"))
	return rv
}
func (g GTReplayMTLFXTemporalScaler) SetOutputOffsetY(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setOutputOffsetY:"), value)
}
func (g GTReplayMTLFXTemporalScaler) OutputTexture() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("outputTexture"))
	return rv
}
func (g GTReplayMTLFXTemporalScaler) SetOutputTexture(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setOutputTexture:"), value)
}
func (g GTReplayMTLFXTemporalScaler) OutputTextureFormat() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("outputTextureFormat"))
	return rv
}
func (g GTReplayMTLFXTemporalScaler) OutputTextureUsage() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("outputTextureUsage"))
	return rv
}
func (g GTReplayMTLFXTemporalScaler) OutputWidth() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("outputWidth"))
	return rv
}
func (g GTReplayMTLFXTemporalScaler) PreExposure() float32 {
	rv := objc.SendIfResponds[float32](g.ID, objc.Sel("preExposure"))
	return rv
}
func (g GTReplayMTLFXTemporalScaler) SetPreExposure(value float32) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setPreExposure:"), value)
}
func (g GTReplayMTLFXTemporalScaler) PreviousJitterOffset() corefoundation.CGPoint {
	rv := objc.SendIfResponds[corefoundation.CGPoint](g.ID, objc.Sel("previousJitterOffset"))
	return corefoundation.CGPoint(rv)
}
func (g GTReplayMTLFXTemporalScaler) SetPreviousJitterOffset(value corefoundation.CGPoint) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setPreviousJitterOffset:"), value)
}
func (g GTReplayMTLFXTemporalScaler) ReactiveMaskContentOffsetX() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("reactiveMaskContentOffsetX"))
	return rv
}
func (g GTReplayMTLFXTemporalScaler) SetReactiveMaskContentOffsetX(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setReactiveMaskContentOffsetX:"), value)
}
func (g GTReplayMTLFXTemporalScaler) ReactiveMaskContentOffsetY() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("reactiveMaskContentOffsetY"))
	return rv
}
func (g GTReplayMTLFXTemporalScaler) SetReactiveMaskContentOffsetY(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setReactiveMaskContentOffsetY:"), value)
}
func (g GTReplayMTLFXTemporalScaler) ReactiveMaskTexture() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("reactiveMaskTexture"))
	return rv
}
func (g GTReplayMTLFXTemporalScaler) SetReactiveMaskTexture(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setReactiveMaskTexture:"), value)
}
func (g GTReplayMTLFXTemporalScaler) ReactiveMaskTextureFormat() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("reactiveMaskTextureFormat"))
	return rv
}
func (g GTReplayMTLFXTemporalScaler) ReactiveMaskTextureUsage() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("reactiveMaskTextureUsage"))
	return rv
}
func (g GTReplayMTLFXTemporalScaler) ReactiveTextureUsage() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("reactiveTextureUsage"))
	return rv
}
func (g GTReplayMTLFXTemporalScaler) Reset() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("reset"))
	return rv
}
func (g GTReplayMTLFXTemporalScaler) SetReset(value bool) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setReset:"), value)
}
func (g GTReplayMTLFXTemporalScaler) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](g.ID, objc.Sel("superclass"))
	return rv
}
