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

// The class instance for the [GTReplayMTL4FXTemporalScaler] class.
var (
	_GTReplayMTL4FXTemporalScalerClass     GTReplayMTL4FXTemporalScalerClass
	_GTReplayMTL4FXTemporalScalerClassOnce sync.Once
)

func getGTReplayMTL4FXTemporalScalerClass() GTReplayMTL4FXTemporalScalerClass {
	_GTReplayMTL4FXTemporalScalerClassOnce.Do(func() {
		_GTReplayMTL4FXTemporalScalerClass = GTReplayMTL4FXTemporalScalerClass{class: objc.GetClass("GTReplayMTL4FXTemporalScaler")}
	})
	return _GTReplayMTL4FXTemporalScalerClass
}

// GetGTReplayMTL4FXTemporalScalerClass returns the class object for GTReplayMTL4FXTemporalScaler.
func GetGTReplayMTL4FXTemporalScalerClass() GTReplayMTL4FXTemporalScalerClass {
	return getGTReplayMTL4FXTemporalScalerClass()
}

type GTReplayMTL4FXTemporalScalerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTReplayMTL4FXTemporalScalerClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTReplayMTL4FXTemporalScalerClass) Alloc() GTReplayMTL4FXTemporalScaler {
	rv := objc.SendIfResponds[GTReplayMTL4FXTemporalScaler](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTReplayMTL4FXTemporalScaler.ColorContentOffsetX]
//   - [GTReplayMTL4FXTemporalScaler.SetColorContentOffsetX]
//   - [GTReplayMTL4FXTemporalScaler.ColorContentOffsetY]
//   - [GTReplayMTL4FXTemporalScaler.SetColorContentOffsetY]
//   - [GTReplayMTL4FXTemporalScaler.ColorTexture]
//   - [GTReplayMTL4FXTemporalScaler.SetColorTexture]
//   - [GTReplayMTL4FXTemporalScaler.ColorTextureBarrierStages]
//   - [GTReplayMTL4FXTemporalScaler.SetColorTextureBarrierStages]
//   - [GTReplayMTL4FXTemporalScaler.ColorTextureFormat]
//   - [GTReplayMTL4FXTemporalScaler.ColorTextureUsage]
//   - [GTReplayMTL4FXTemporalScaler.DebugTexture]
//   - [GTReplayMTL4FXTemporalScaler.SetDebugTexture]
//   - [GTReplayMTL4FXTemporalScaler.DepthContentOffsetX]
//   - [GTReplayMTL4FXTemporalScaler.SetDepthContentOffsetX]
//   - [GTReplayMTL4FXTemporalScaler.DepthContentOffsetY]
//   - [GTReplayMTL4FXTemporalScaler.SetDepthContentOffsetY]
//   - [GTReplayMTL4FXTemporalScaler.DepthTexture]
//   - [GTReplayMTL4FXTemporalScaler.SetDepthTexture]
//   - [GTReplayMTL4FXTemporalScaler.DepthTextureFormat]
//   - [GTReplayMTL4FXTemporalScaler.DepthTextureUsage]
//   - [GTReplayMTL4FXTemporalScaler.DilatedMotionVectors]
//   - [GTReplayMTL4FXTemporalScaler.EncodeToCommandBuffer]
//   - [GTReplayMTL4FXTemporalScaler.ExposureTexture]
//   - [GTReplayMTL4FXTemporalScaler.SetExposureTexture]
//   - [GTReplayMTL4FXTemporalScaler.Fence]
//   - [GTReplayMTL4FXTemporalScaler.SetFence]
//   - [GTReplayMTL4FXTemporalScaler.InputContentHeight]
//   - [GTReplayMTL4FXTemporalScaler.SetInputContentHeight]
//   - [GTReplayMTL4FXTemporalScaler.InputContentMaxScale]
//   - [GTReplayMTL4FXTemporalScaler.InputContentMinScale]
//   - [GTReplayMTL4FXTemporalScaler.InputContentWidth]
//   - [GTReplayMTL4FXTemporalScaler.SetInputContentWidth]
//   - [GTReplayMTL4FXTemporalScaler.InputHeight]
//   - [GTReplayMTL4FXTemporalScaler.InputWidth]
//   - [GTReplayMTL4FXTemporalScaler.JitterOffsetX]
//   - [GTReplayMTL4FXTemporalScaler.SetJitterOffsetX]
//   - [GTReplayMTL4FXTemporalScaler.JitterOffsetY]
//   - [GTReplayMTL4FXTemporalScaler.SetJitterOffsetY]
//   - [GTReplayMTL4FXTemporalScaler.MotionContentOffsetX]
//   - [GTReplayMTL4FXTemporalScaler.SetMotionContentOffsetX]
//   - [GTReplayMTL4FXTemporalScaler.MotionContentOffsetY]
//   - [GTReplayMTL4FXTemporalScaler.SetMotionContentOffsetY]
//   - [GTReplayMTL4FXTemporalScaler.MotionTexture]
//   - [GTReplayMTL4FXTemporalScaler.SetMotionTexture]
//   - [GTReplayMTL4FXTemporalScaler.MotionTextureFormat]
//   - [GTReplayMTL4FXTemporalScaler.MotionTextureUsage]
//   - [GTReplayMTL4FXTemporalScaler.MotionVectorScaleX]
//   - [GTReplayMTL4FXTemporalScaler.SetMotionVectorScaleX]
//   - [GTReplayMTL4FXTemporalScaler.MotionVectorScaleY]
//   - [GTReplayMTL4FXTemporalScaler.SetMotionVectorScaleY]
//   - [GTReplayMTL4FXTemporalScaler.OutputHeight]
//   - [GTReplayMTL4FXTemporalScaler.OutputOffsetX]
//   - [GTReplayMTL4FXTemporalScaler.SetOutputOffsetX]
//   - [GTReplayMTL4FXTemporalScaler.OutputOffsetY]
//   - [GTReplayMTL4FXTemporalScaler.SetOutputOffsetY]
//   - [GTReplayMTL4FXTemporalScaler.OutputTexture]
//   - [GTReplayMTL4FXTemporalScaler.SetOutputTexture]
//   - [GTReplayMTL4FXTemporalScaler.OutputTextureBarrierStages]
//   - [GTReplayMTL4FXTemporalScaler.OutputTextureFormat]
//   - [GTReplayMTL4FXTemporalScaler.OutputTextureUsage]
//   - [GTReplayMTL4FXTemporalScaler.OutputWidth]
//   - [GTReplayMTL4FXTemporalScaler.PreExposure]
//   - [GTReplayMTL4FXTemporalScaler.SetPreExposure]
//   - [GTReplayMTL4FXTemporalScaler.PreviousJitterOffset]
//   - [GTReplayMTL4FXTemporalScaler.SetPreviousJitterOffset]
//   - [GTReplayMTL4FXTemporalScaler.ReactiveMaskContentOffsetX]
//   - [GTReplayMTL4FXTemporalScaler.SetReactiveMaskContentOffsetX]
//   - [GTReplayMTL4FXTemporalScaler.ReactiveMaskContentOffsetY]
//   - [GTReplayMTL4FXTemporalScaler.SetReactiveMaskContentOffsetY]
//   - [GTReplayMTL4FXTemporalScaler.ReactiveMaskTexture]
//   - [GTReplayMTL4FXTemporalScaler.SetReactiveMaskTexture]
//   - [GTReplayMTL4FXTemporalScaler.ReactiveMaskTextureFormat]
//   - [GTReplayMTL4FXTemporalScaler.ReactiveMaskTextureUsage]
//   - [GTReplayMTL4FXTemporalScaler.ReactiveTextureUsage]
//   - [GTReplayMTL4FXTemporalScaler.Reset]
//   - [GTReplayMTL4FXTemporalScaler.SetReset]
//   - [GTReplayMTL4FXTemporalScaler.InitWithDeviceDescriptorCompiler]
//   - [GTReplayMTL4FXTemporalScaler.DebugDescription]
//   - [GTReplayMTL4FXTemporalScaler.IsDepthReversed]
//   - [GTReplayMTL4FXTemporalScaler.SetDepthReversed]
//   - [GTReplayMTL4FXTemporalScaler.Description]
//   - [GTReplayMTL4FXTemporalScaler.Hash]
//   - [GTReplayMTL4FXTemporalScaler.Superclass]
type GTReplayMTL4FXTemporalScaler struct {
	GTReplayWrapperBase
}

// GTReplayMTL4FXTemporalScalerFromID constructs a [GTReplayMTL4FXTemporalScaler] from an objc.ID.
func GTReplayMTL4FXTemporalScalerFromID(id objc.ID) GTReplayMTL4FXTemporalScaler {
	return GTReplayMTL4FXTemporalScaler{GTReplayWrapperBase: GTReplayWrapperBaseFromID(id)}
}

// Ensure GTReplayMTL4FXTemporalScaler implements IGTReplayMTL4FXTemporalScaler.
var _ IGTReplayMTL4FXTemporalScaler = GTReplayMTL4FXTemporalScaler{}

// An interface definition for the [GTReplayMTL4FXTemporalScaler] class.
//
// # Methods
//
//   - [IGTReplayMTL4FXTemporalScaler.ColorContentOffsetX]
//   - [IGTReplayMTL4FXTemporalScaler.SetColorContentOffsetX]
//   - [IGTReplayMTL4FXTemporalScaler.ColorContentOffsetY]
//   - [IGTReplayMTL4FXTemporalScaler.SetColorContentOffsetY]
//   - [IGTReplayMTL4FXTemporalScaler.ColorTexture]
//   - [IGTReplayMTL4FXTemporalScaler.SetColorTexture]
//   - [IGTReplayMTL4FXTemporalScaler.ColorTextureBarrierStages]
//   - [IGTReplayMTL4FXTemporalScaler.SetColorTextureBarrierStages]
//   - [IGTReplayMTL4FXTemporalScaler.ColorTextureFormat]
//   - [IGTReplayMTL4FXTemporalScaler.ColorTextureUsage]
//   - [IGTReplayMTL4FXTemporalScaler.DebugTexture]
//   - [IGTReplayMTL4FXTemporalScaler.SetDebugTexture]
//   - [IGTReplayMTL4FXTemporalScaler.DepthContentOffsetX]
//   - [IGTReplayMTL4FXTemporalScaler.SetDepthContentOffsetX]
//   - [IGTReplayMTL4FXTemporalScaler.DepthContentOffsetY]
//   - [IGTReplayMTL4FXTemporalScaler.SetDepthContentOffsetY]
//   - [IGTReplayMTL4FXTemporalScaler.DepthTexture]
//   - [IGTReplayMTL4FXTemporalScaler.SetDepthTexture]
//   - [IGTReplayMTL4FXTemporalScaler.DepthTextureFormat]
//   - [IGTReplayMTL4FXTemporalScaler.DepthTextureUsage]
//   - [IGTReplayMTL4FXTemporalScaler.DilatedMotionVectors]
//   - [IGTReplayMTL4FXTemporalScaler.EncodeToCommandBuffer]
//   - [IGTReplayMTL4FXTemporalScaler.ExposureTexture]
//   - [IGTReplayMTL4FXTemporalScaler.SetExposureTexture]
//   - [IGTReplayMTL4FXTemporalScaler.Fence]
//   - [IGTReplayMTL4FXTemporalScaler.SetFence]
//   - [IGTReplayMTL4FXTemporalScaler.InputContentHeight]
//   - [IGTReplayMTL4FXTemporalScaler.SetInputContentHeight]
//   - [IGTReplayMTL4FXTemporalScaler.InputContentMaxScale]
//   - [IGTReplayMTL4FXTemporalScaler.InputContentMinScale]
//   - [IGTReplayMTL4FXTemporalScaler.InputContentWidth]
//   - [IGTReplayMTL4FXTemporalScaler.SetInputContentWidth]
//   - [IGTReplayMTL4FXTemporalScaler.InputHeight]
//   - [IGTReplayMTL4FXTemporalScaler.InputWidth]
//   - [IGTReplayMTL4FXTemporalScaler.JitterOffsetX]
//   - [IGTReplayMTL4FXTemporalScaler.SetJitterOffsetX]
//   - [IGTReplayMTL4FXTemporalScaler.JitterOffsetY]
//   - [IGTReplayMTL4FXTemporalScaler.SetJitterOffsetY]
//   - [IGTReplayMTL4FXTemporalScaler.MotionContentOffsetX]
//   - [IGTReplayMTL4FXTemporalScaler.SetMotionContentOffsetX]
//   - [IGTReplayMTL4FXTemporalScaler.MotionContentOffsetY]
//   - [IGTReplayMTL4FXTemporalScaler.SetMotionContentOffsetY]
//   - [IGTReplayMTL4FXTemporalScaler.MotionTexture]
//   - [IGTReplayMTL4FXTemporalScaler.SetMotionTexture]
//   - [IGTReplayMTL4FXTemporalScaler.MotionTextureFormat]
//   - [IGTReplayMTL4FXTemporalScaler.MotionTextureUsage]
//   - [IGTReplayMTL4FXTemporalScaler.MotionVectorScaleX]
//   - [IGTReplayMTL4FXTemporalScaler.SetMotionVectorScaleX]
//   - [IGTReplayMTL4FXTemporalScaler.MotionVectorScaleY]
//   - [IGTReplayMTL4FXTemporalScaler.SetMotionVectorScaleY]
//   - [IGTReplayMTL4FXTemporalScaler.OutputHeight]
//   - [IGTReplayMTL4FXTemporalScaler.OutputOffsetX]
//   - [IGTReplayMTL4FXTemporalScaler.SetOutputOffsetX]
//   - [IGTReplayMTL4FXTemporalScaler.OutputOffsetY]
//   - [IGTReplayMTL4FXTemporalScaler.SetOutputOffsetY]
//   - [IGTReplayMTL4FXTemporalScaler.OutputTexture]
//   - [IGTReplayMTL4FXTemporalScaler.SetOutputTexture]
//   - [IGTReplayMTL4FXTemporalScaler.OutputTextureBarrierStages]
//   - [IGTReplayMTL4FXTemporalScaler.OutputTextureFormat]
//   - [IGTReplayMTL4FXTemporalScaler.OutputTextureUsage]
//   - [IGTReplayMTL4FXTemporalScaler.OutputWidth]
//   - [IGTReplayMTL4FXTemporalScaler.PreExposure]
//   - [IGTReplayMTL4FXTemporalScaler.SetPreExposure]
//   - [IGTReplayMTL4FXTemporalScaler.PreviousJitterOffset]
//   - [IGTReplayMTL4FXTemporalScaler.SetPreviousJitterOffset]
//   - [IGTReplayMTL4FXTemporalScaler.ReactiveMaskContentOffsetX]
//   - [IGTReplayMTL4FXTemporalScaler.SetReactiveMaskContentOffsetX]
//   - [IGTReplayMTL4FXTemporalScaler.ReactiveMaskContentOffsetY]
//   - [IGTReplayMTL4FXTemporalScaler.SetReactiveMaskContentOffsetY]
//   - [IGTReplayMTL4FXTemporalScaler.ReactiveMaskTexture]
//   - [IGTReplayMTL4FXTemporalScaler.SetReactiveMaskTexture]
//   - [IGTReplayMTL4FXTemporalScaler.ReactiveMaskTextureFormat]
//   - [IGTReplayMTL4FXTemporalScaler.ReactiveMaskTextureUsage]
//   - [IGTReplayMTL4FXTemporalScaler.ReactiveTextureUsage]
//   - [IGTReplayMTL4FXTemporalScaler.Reset]
//   - [IGTReplayMTL4FXTemporalScaler.SetReset]
//   - [IGTReplayMTL4FXTemporalScaler.InitWithDeviceDescriptorCompiler]
//   - [IGTReplayMTL4FXTemporalScaler.DebugDescription]
//   - [IGTReplayMTL4FXTemporalScaler.IsDepthReversed]
//   - [IGTReplayMTL4FXTemporalScaler.SetDepthReversed]
//   - [IGTReplayMTL4FXTemporalScaler.Description]
//   - [IGTReplayMTL4FXTemporalScaler.Hash]
//   - [IGTReplayMTL4FXTemporalScaler.Superclass]
type IGTReplayMTL4FXTemporalScaler interface {
	IGTReplayWrapperBase

	// Topic: Methods

	ColorContentOffsetX() uint64
	SetColorContentOffsetX(value uint64)
	ColorContentOffsetY() uint64
	SetColorContentOffsetY(value uint64)
	ColorTexture() unsafe.Pointer
	SetColorTexture(value unsafe.Pointer)
	ColorTextureBarrierStages() uint64
	SetColorTextureBarrierStages(value uint64)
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
	OutputTextureBarrierStages() uint64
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
	InitWithDeviceDescriptorCompiler(device objectivec.IObject, descriptor objectivec.IObject, compiler objectivec.IObject) GTReplayMTL4FXTemporalScaler
	DebugDescription() string
	IsDepthReversed() bool
	SetDepthReversed(value bool)
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (g GTReplayMTL4FXTemporalScaler) Init() GTReplayMTL4FXTemporalScaler {
	rv := objc.SendIfResponds[GTReplayMTL4FXTemporalScaler](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTReplayMTL4FXTemporalScaler) Autorelease() GTReplayMTL4FXTemporalScaler {
	rv := objc.SendIfResponds[GTReplayMTL4FXTemporalScaler](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTReplayMTL4FXTemporalScaler creates a new GTReplayMTL4FXTemporalScaler instance.
func NewGTReplayMTL4FXTemporalScaler() GTReplayMTL4FXTemporalScaler {
	class := getGTReplayMTL4FXTemporalScalerClass()
	rv := objc.SendIfResponds[GTReplayMTL4FXTemporalScaler](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTReplayMTL4FXTemporalScalerWithDeviceDescriptorCompiler(device objectivec.IObject, descriptor objectivec.IObject, compiler objectivec.IObject) GTReplayMTL4FXTemporalScaler {
	instance := getGTReplayMTL4FXTemporalScalerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithDevice:descriptor:compiler:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTReplayMTL4FXTemporalScaler{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDevice:descriptor:compiler:"), device, descriptor, compiler)
	return GTReplayMTL4FXTemporalScalerFromID(rv)
}

func (g GTReplayMTL4FXTemporalScaler) EncodeToCommandBuffer(buffer objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("encodeToCommandBuffer:"), buffer)
}
func (g GTReplayMTL4FXTemporalScaler) InitWithDeviceDescriptorCompiler(device objectivec.IObject, descriptor objectivec.IObject, compiler objectivec.IObject) GTReplayMTL4FXTemporalScaler {
	rv := objc.SendIfResponds[GTReplayMTL4FXTemporalScaler](g.ID, objc.Sel("initWithDevice:descriptor:compiler:"), device, descriptor, compiler)
	return rv
}

func (_GTReplayMTL4FXTemporalScalerClass GTReplayMTL4FXTemporalScalerClass) WrapperWithDeviceDescriptorCompiler(device objectivec.IObject, descriptor objectivec.IObject, compiler objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_GTReplayMTL4FXTemporalScalerClass.class), objc.Sel("wrapperWithDevice:descriptor:compiler:"), device, descriptor, compiler)
	return objectivec.Object{ID: rv}
}

func (g GTReplayMTL4FXTemporalScaler) ColorContentOffsetX() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("colorContentOffsetX"))
	return rv
}
func (g GTReplayMTL4FXTemporalScaler) SetColorContentOffsetX(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setColorContentOffsetX:"), value)
}
func (g GTReplayMTL4FXTemporalScaler) ColorContentOffsetY() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("colorContentOffsetY"))
	return rv
}
func (g GTReplayMTL4FXTemporalScaler) SetColorContentOffsetY(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setColorContentOffsetY:"), value)
}
func (g GTReplayMTL4FXTemporalScaler) ColorTexture() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("colorTexture"))
	return rv
}
func (g GTReplayMTL4FXTemporalScaler) SetColorTexture(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setColorTexture:"), value)
}
func (g GTReplayMTL4FXTemporalScaler) ColorTextureBarrierStages() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("colorTextureBarrierStages"))
	return rv
}
func (g GTReplayMTL4FXTemporalScaler) SetColorTextureBarrierStages(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setColorTextureBarrierStages:"), value)
}
func (g GTReplayMTL4FXTemporalScaler) ColorTextureFormat() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("colorTextureFormat"))
	return rv
}
func (g GTReplayMTL4FXTemporalScaler) ColorTextureUsage() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("colorTextureUsage"))
	return rv
}
func (g GTReplayMTL4FXTemporalScaler) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTReplayMTL4FXTemporalScaler) DebugTexture() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("debugTexture"))
	return rv
}
func (g GTReplayMTL4FXTemporalScaler) SetDebugTexture(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setDebugTexture:"), value)
}
func (g GTReplayMTL4FXTemporalScaler) DepthContentOffsetX() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("depthContentOffsetX"))
	return rv
}
func (g GTReplayMTL4FXTemporalScaler) SetDepthContentOffsetX(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setDepthContentOffsetX:"), value)
}
func (g GTReplayMTL4FXTemporalScaler) DepthContentOffsetY() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("depthContentOffsetY"))
	return rv
}
func (g GTReplayMTL4FXTemporalScaler) SetDepthContentOffsetY(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setDepthContentOffsetY:"), value)
}
func (g GTReplayMTL4FXTemporalScaler) IsDepthReversed() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("isDepthReversed"))
	return rv
}
func (g GTReplayMTL4FXTemporalScaler) SetDepthReversed(value bool) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setDepthReversed:"), value)
}
func (g GTReplayMTL4FXTemporalScaler) DepthTexture() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("depthTexture"))
	return rv
}
func (g GTReplayMTL4FXTemporalScaler) SetDepthTexture(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setDepthTexture:"), value)
}
func (g GTReplayMTL4FXTemporalScaler) DepthTextureFormat() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("depthTextureFormat"))
	return rv
}
func (g GTReplayMTL4FXTemporalScaler) DepthTextureUsage() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("depthTextureUsage"))
	return rv
}
func (g GTReplayMTL4FXTemporalScaler) Description() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTReplayMTL4FXTemporalScaler) DilatedMotionVectors() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("dilatedMotionVectors"))
	return rv
}
func (g GTReplayMTL4FXTemporalScaler) ExposureTexture() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("exposureTexture"))
	return rv
}
func (g GTReplayMTL4FXTemporalScaler) SetExposureTexture(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setExposureTexture:"), value)
}
func (g GTReplayMTL4FXTemporalScaler) Fence() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("fence"))
	return rv
}
func (g GTReplayMTL4FXTemporalScaler) SetFence(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setFence:"), value)
}
func (g GTReplayMTL4FXTemporalScaler) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("hash"))
	return rv
}
func (g GTReplayMTL4FXTemporalScaler) InputContentHeight() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("inputContentHeight"))
	return rv
}
func (g GTReplayMTL4FXTemporalScaler) SetInputContentHeight(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setInputContentHeight:"), value)
}
func (g GTReplayMTL4FXTemporalScaler) InputContentMaxScale() float32 {
	rv := objc.SendIfResponds[float32](g.ID, objc.Sel("inputContentMaxScale"))
	return rv
}
func (g GTReplayMTL4FXTemporalScaler) InputContentMinScale() float32 {
	rv := objc.SendIfResponds[float32](g.ID, objc.Sel("inputContentMinScale"))
	return rv
}
func (g GTReplayMTL4FXTemporalScaler) InputContentWidth() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("inputContentWidth"))
	return rv
}
func (g GTReplayMTL4FXTemporalScaler) SetInputContentWidth(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setInputContentWidth:"), value)
}
func (g GTReplayMTL4FXTemporalScaler) InputHeight() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("inputHeight"))
	return rv
}
func (g GTReplayMTL4FXTemporalScaler) InputWidth() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("inputWidth"))
	return rv
}
func (g GTReplayMTL4FXTemporalScaler) JitterOffsetX() float32 {
	rv := objc.SendIfResponds[float32](g.ID, objc.Sel("jitterOffsetX"))
	return rv
}
func (g GTReplayMTL4FXTemporalScaler) SetJitterOffsetX(value float32) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setJitterOffsetX:"), value)
}
func (g GTReplayMTL4FXTemporalScaler) JitterOffsetY() float32 {
	rv := objc.SendIfResponds[float32](g.ID, objc.Sel("jitterOffsetY"))
	return rv
}
func (g GTReplayMTL4FXTemporalScaler) SetJitterOffsetY(value float32) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setJitterOffsetY:"), value)
}
func (g GTReplayMTL4FXTemporalScaler) MotionContentOffsetX() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("motionContentOffsetX"))
	return rv
}
func (g GTReplayMTL4FXTemporalScaler) SetMotionContentOffsetX(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setMotionContentOffsetX:"), value)
}
func (g GTReplayMTL4FXTemporalScaler) MotionContentOffsetY() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("motionContentOffsetY"))
	return rv
}
func (g GTReplayMTL4FXTemporalScaler) SetMotionContentOffsetY(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setMotionContentOffsetY:"), value)
}
func (g GTReplayMTL4FXTemporalScaler) MotionTexture() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("motionTexture"))
	return rv
}
func (g GTReplayMTL4FXTemporalScaler) SetMotionTexture(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setMotionTexture:"), value)
}
func (g GTReplayMTL4FXTemporalScaler) MotionTextureFormat() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("motionTextureFormat"))
	return rv
}
func (g GTReplayMTL4FXTemporalScaler) MotionTextureUsage() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("motionTextureUsage"))
	return rv
}
func (g GTReplayMTL4FXTemporalScaler) MotionVectorScaleX() float32 {
	rv := objc.SendIfResponds[float32](g.ID, objc.Sel("motionVectorScaleX"))
	return rv
}
func (g GTReplayMTL4FXTemporalScaler) SetMotionVectorScaleX(value float32) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setMotionVectorScaleX:"), value)
}
func (g GTReplayMTL4FXTemporalScaler) MotionVectorScaleY() float32 {
	rv := objc.SendIfResponds[float32](g.ID, objc.Sel("motionVectorScaleY"))
	return rv
}
func (g GTReplayMTL4FXTemporalScaler) SetMotionVectorScaleY(value float32) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setMotionVectorScaleY:"), value)
}
func (g GTReplayMTL4FXTemporalScaler) OutputHeight() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("outputHeight"))
	return rv
}
func (g GTReplayMTL4FXTemporalScaler) OutputOffsetX() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("outputOffsetX"))
	return rv
}
func (g GTReplayMTL4FXTemporalScaler) SetOutputOffsetX(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setOutputOffsetX:"), value)
}
func (g GTReplayMTL4FXTemporalScaler) OutputOffsetY() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("outputOffsetY"))
	return rv
}
func (g GTReplayMTL4FXTemporalScaler) SetOutputOffsetY(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setOutputOffsetY:"), value)
}
func (g GTReplayMTL4FXTemporalScaler) OutputTexture() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("outputTexture"))
	return rv
}
func (g GTReplayMTL4FXTemporalScaler) SetOutputTexture(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setOutputTexture:"), value)
}
func (g GTReplayMTL4FXTemporalScaler) OutputTextureBarrierStages() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("outputTextureBarrierStages"))
	return rv
}
func (g GTReplayMTL4FXTemporalScaler) OutputTextureFormat() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("outputTextureFormat"))
	return rv
}
func (g GTReplayMTL4FXTemporalScaler) OutputTextureUsage() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("outputTextureUsage"))
	return rv
}
func (g GTReplayMTL4FXTemporalScaler) OutputWidth() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("outputWidth"))
	return rv
}
func (g GTReplayMTL4FXTemporalScaler) PreExposure() float32 {
	rv := objc.SendIfResponds[float32](g.ID, objc.Sel("preExposure"))
	return rv
}
func (g GTReplayMTL4FXTemporalScaler) SetPreExposure(value float32) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setPreExposure:"), value)
}
func (g GTReplayMTL4FXTemporalScaler) PreviousJitterOffset() corefoundation.CGPoint {
	rv := objc.SendIfResponds[corefoundation.CGPoint](g.ID, objc.Sel("previousJitterOffset"))
	return corefoundation.CGPoint(rv)
}
func (g GTReplayMTL4FXTemporalScaler) SetPreviousJitterOffset(value corefoundation.CGPoint) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setPreviousJitterOffset:"), value)
}
func (g GTReplayMTL4FXTemporalScaler) ReactiveMaskContentOffsetX() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("reactiveMaskContentOffsetX"))
	return rv
}
func (g GTReplayMTL4FXTemporalScaler) SetReactiveMaskContentOffsetX(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setReactiveMaskContentOffsetX:"), value)
}
func (g GTReplayMTL4FXTemporalScaler) ReactiveMaskContentOffsetY() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("reactiveMaskContentOffsetY"))
	return rv
}
func (g GTReplayMTL4FXTemporalScaler) SetReactiveMaskContentOffsetY(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setReactiveMaskContentOffsetY:"), value)
}
func (g GTReplayMTL4FXTemporalScaler) ReactiveMaskTexture() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("reactiveMaskTexture"))
	return rv
}
func (g GTReplayMTL4FXTemporalScaler) SetReactiveMaskTexture(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setReactiveMaskTexture:"), value)
}
func (g GTReplayMTL4FXTemporalScaler) ReactiveMaskTextureFormat() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("reactiveMaskTextureFormat"))
	return rv
}
func (g GTReplayMTL4FXTemporalScaler) ReactiveMaskTextureUsage() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("reactiveMaskTextureUsage"))
	return rv
}
func (g GTReplayMTL4FXTemporalScaler) ReactiveTextureUsage() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("reactiveTextureUsage"))
	return rv
}
func (g GTReplayMTL4FXTemporalScaler) Reset() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("reset"))
	return rv
}
func (g GTReplayMTL4FXTemporalScaler) SetReset(value bool) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setReset:"), value)
}
func (g GTReplayMTL4FXTemporalScaler) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](g.ID, objc.Sel("superclass"))
	return rv
}
