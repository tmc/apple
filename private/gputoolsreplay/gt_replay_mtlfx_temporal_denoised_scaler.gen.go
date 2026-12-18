// Code generated from Apple documentation for gputoolsreplay. DO NOT EDIT.

package gputoolsreplay

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTReplayMTLFXTemporalDenoisedScaler] class.
var (
	_GTReplayMTLFXTemporalDenoisedScalerClass     GTReplayMTLFXTemporalDenoisedScalerClass
	_GTReplayMTLFXTemporalDenoisedScalerClassOnce sync.Once
)

func getGTReplayMTLFXTemporalDenoisedScalerClass() GTReplayMTLFXTemporalDenoisedScalerClass {
	_GTReplayMTLFXTemporalDenoisedScalerClassOnce.Do(func() {
		_GTReplayMTLFXTemporalDenoisedScalerClass = GTReplayMTLFXTemporalDenoisedScalerClass{class: objc.GetClass("GTReplayMTLFXTemporalDenoisedScaler")}
	})
	return _GTReplayMTLFXTemporalDenoisedScalerClass
}

// GetGTReplayMTLFXTemporalDenoisedScalerClass returns the class object for GTReplayMTLFXTemporalDenoisedScaler.
func GetGTReplayMTLFXTemporalDenoisedScalerClass() GTReplayMTLFXTemporalDenoisedScalerClass {
	return getGTReplayMTLFXTemporalDenoisedScalerClass()
}

type GTReplayMTLFXTemporalDenoisedScalerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTReplayMTLFXTemporalDenoisedScalerClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTReplayMTLFXTemporalDenoisedScalerClass) Alloc() GTReplayMTLFXTemporalDenoisedScaler {
	rv := objc.SendIfResponds[GTReplayMTLFXTemporalDenoisedScaler](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTReplayMTLFXTemporalDenoisedScaler.ColorTexture]
//   - [GTReplayMTLFXTemporalDenoisedScaler.SetColorTexture]
//   - [GTReplayMTLFXTemporalDenoisedScaler.ColorTextureFormat]
//   - [GTReplayMTLFXTemporalDenoisedScaler.ColorTextureUsage]
//   - [GTReplayMTLFXTemporalDenoisedScaler.DebugTexture]
//   - [GTReplayMTLFXTemporalDenoisedScaler.SetDebugTexture]
//   - [GTReplayMTLFXTemporalDenoisedScaler.DenoiseStrengthMaskTexture]
//   - [GTReplayMTLFXTemporalDenoisedScaler.SetDenoiseStrengthMaskTexture]
//   - [GTReplayMTLFXTemporalDenoisedScaler.DenoiseStrengthMaskTextureFormat]
//   - [GTReplayMTLFXTemporalDenoisedScaler.DenoiseStrengthMaskTextureUsage]
//   - [GTReplayMTLFXTemporalDenoisedScaler.DepthTexture]
//   - [GTReplayMTLFXTemporalDenoisedScaler.SetDepthTexture]
//   - [GTReplayMTLFXTemporalDenoisedScaler.DepthTextureFormat]
//   - [GTReplayMTLFXTemporalDenoisedScaler.DepthTextureUsage]
//   - [GTReplayMTLFXTemporalDenoisedScaler.DiffuseAlbedoTexture]
//   - [GTReplayMTLFXTemporalDenoisedScaler.SetDiffuseAlbedoTexture]
//   - [GTReplayMTLFXTemporalDenoisedScaler.DiffuseAlbedoTextureFormat]
//   - [GTReplayMTLFXTemporalDenoisedScaler.DiffuseAlbedoTextureUsage]
//   - [GTReplayMTLFXTemporalDenoisedScaler.DilatedMotionVectors]
//   - [GTReplayMTLFXTemporalDenoisedScaler.EncodeToCommandBuffer]
//   - [GTReplayMTLFXTemporalDenoisedScaler.EncodeToCommandQueue]
//   - [GTReplayMTLFXTemporalDenoisedScaler.ExposureTexture]
//   - [GTReplayMTLFXTemporalDenoisedScaler.SetExposureTexture]
//   - [GTReplayMTLFXTemporalDenoisedScaler.Fence]
//   - [GTReplayMTLFXTemporalDenoisedScaler.SetFence]
//   - [GTReplayMTLFXTemporalDenoisedScaler.InputContentHeight]
//   - [GTReplayMTLFXTemporalDenoisedScaler.SetInputContentHeight]
//   - [GTReplayMTLFXTemporalDenoisedScaler.InputContentMaxScale]
//   - [GTReplayMTLFXTemporalDenoisedScaler.InputContentMinScale]
//   - [GTReplayMTLFXTemporalDenoisedScaler.InputContentWidth]
//   - [GTReplayMTLFXTemporalDenoisedScaler.SetInputContentWidth]
//   - [GTReplayMTLFXTemporalDenoisedScaler.InputHeight]
//   - [GTReplayMTLFXTemporalDenoisedScaler.InputWidth]
//   - [GTReplayMTLFXTemporalDenoisedScaler.JitterOffsetX]
//   - [GTReplayMTLFXTemporalDenoisedScaler.SetJitterOffsetX]
//   - [GTReplayMTLFXTemporalDenoisedScaler.JitterOffsetY]
//   - [GTReplayMTLFXTemporalDenoisedScaler.SetJitterOffsetY]
//   - [GTReplayMTLFXTemporalDenoisedScaler.MotionTexture]
//   - [GTReplayMTLFXTemporalDenoisedScaler.SetMotionTexture]
//   - [GTReplayMTLFXTemporalDenoisedScaler.MotionTextureFormat]
//   - [GTReplayMTLFXTemporalDenoisedScaler.MotionTextureUsage]
//   - [GTReplayMTLFXTemporalDenoisedScaler.MotionVectorScaleX]
//   - [GTReplayMTLFXTemporalDenoisedScaler.SetMotionVectorScaleX]
//   - [GTReplayMTLFXTemporalDenoisedScaler.MotionVectorScaleY]
//   - [GTReplayMTLFXTemporalDenoisedScaler.SetMotionVectorScaleY]
//   - [GTReplayMTLFXTemporalDenoisedScaler.NormalTexture]
//   - [GTReplayMTLFXTemporalDenoisedScaler.SetNormalTexture]
//   - [GTReplayMTLFXTemporalDenoisedScaler.NormalTextureFormat]
//   - [GTReplayMTLFXTemporalDenoisedScaler.NormalTextureUsage]
//   - [GTReplayMTLFXTemporalDenoisedScaler.OutputHeight]
//   - [GTReplayMTLFXTemporalDenoisedScaler.OutputTexture]
//   - [GTReplayMTLFXTemporalDenoisedScaler.SetOutputTexture]
//   - [GTReplayMTLFXTemporalDenoisedScaler.OutputTextureFormat]
//   - [GTReplayMTLFXTemporalDenoisedScaler.OutputTextureUsage]
//   - [GTReplayMTLFXTemporalDenoisedScaler.OutputWidth]
//   - [GTReplayMTLFXTemporalDenoisedScaler.PreExposure]
//   - [GTReplayMTLFXTemporalDenoisedScaler.SetPreExposure]
//   - [GTReplayMTLFXTemporalDenoisedScaler.ReactiveMaskTexture]
//   - [GTReplayMTLFXTemporalDenoisedScaler.SetReactiveMaskTexture]
//   - [GTReplayMTLFXTemporalDenoisedScaler.ReactiveMaskTextureFormat]
//   - [GTReplayMTLFXTemporalDenoisedScaler.ReactiveMaskTextureUsage]
//   - [GTReplayMTLFXTemporalDenoisedScaler.ReactiveTextureUsage]
//   - [GTReplayMTLFXTemporalDenoisedScaler.Reset]
//   - [GTReplayMTLFXTemporalDenoisedScaler.SetReset]
//   - [GTReplayMTLFXTemporalDenoisedScaler.RoughnessTexture]
//   - [GTReplayMTLFXTemporalDenoisedScaler.SetRoughnessTexture]
//   - [GTReplayMTLFXTemporalDenoisedScaler.RoughnessTextureFormat]
//   - [GTReplayMTLFXTemporalDenoisedScaler.RoughnessTextureUsage]
//   - [GTReplayMTLFXTemporalDenoisedScaler.ShouldResetHistory]
//   - [GTReplayMTLFXTemporalDenoisedScaler.SetShouldResetHistory]
//   - [GTReplayMTLFXTemporalDenoisedScaler.SpecularAlbedoTexture]
//   - [GTReplayMTLFXTemporalDenoisedScaler.SetSpecularAlbedoTexture]
//   - [GTReplayMTLFXTemporalDenoisedScaler.SpecularAlbedoTextureFormat]
//   - [GTReplayMTLFXTemporalDenoisedScaler.SpecularAlbedoTextureUsage]
//   - [GTReplayMTLFXTemporalDenoisedScaler.SpecularHitDistanceTexture]
//   - [GTReplayMTLFXTemporalDenoisedScaler.SetSpecularHitDistanceTexture]
//   - [GTReplayMTLFXTemporalDenoisedScaler.SpecularHitDistanceTextureFormat]
//   - [GTReplayMTLFXTemporalDenoisedScaler.SpecularHitDistanceTextureUsage]
//   - [GTReplayMTLFXTemporalDenoisedScaler.TransparencyOverlayTexture]
//   - [GTReplayMTLFXTemporalDenoisedScaler.SetTransparencyOverlayTexture]
//   - [GTReplayMTLFXTemporalDenoisedScaler.TransparencyOverlayTextureFormat]
//   - [GTReplayMTLFXTemporalDenoisedScaler.TransparencyOverlayTextureUsage]
//   - [GTReplayMTLFXTemporalDenoisedScaler.InitWithDeviceDescriptor]
//   - [GTReplayMTLFXTemporalDenoisedScaler.DebugDescription]
//   - [GTReplayMTLFXTemporalDenoisedScaler.IsDepthReversed]
//   - [GTReplayMTLFXTemporalDenoisedScaler.SetDepthReversed]
//   - [GTReplayMTLFXTemporalDenoisedScaler.Description]
//   - [GTReplayMTLFXTemporalDenoisedScaler.Hash]
//   - [GTReplayMTLFXTemporalDenoisedScaler.Superclass]
type GTReplayMTLFXTemporalDenoisedScaler struct {
	GTReplayWrapperBase
}

// GTReplayMTLFXTemporalDenoisedScalerFromID constructs a [GTReplayMTLFXTemporalDenoisedScaler] from an objc.ID.
func GTReplayMTLFXTemporalDenoisedScalerFromID(id objc.ID) GTReplayMTLFXTemporalDenoisedScaler {
	return GTReplayMTLFXTemporalDenoisedScaler{GTReplayWrapperBase: GTReplayWrapperBaseFromID(id)}
}

// Ensure GTReplayMTLFXTemporalDenoisedScaler implements IGTReplayMTLFXTemporalDenoisedScaler.
var _ IGTReplayMTLFXTemporalDenoisedScaler = GTReplayMTLFXTemporalDenoisedScaler{}

// An interface definition for the [GTReplayMTLFXTemporalDenoisedScaler] class.
//
// # Methods
//
//   - [IGTReplayMTLFXTemporalDenoisedScaler.ColorTexture]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.SetColorTexture]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.ColorTextureFormat]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.ColorTextureUsage]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.DebugTexture]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.SetDebugTexture]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.DenoiseStrengthMaskTexture]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.SetDenoiseStrengthMaskTexture]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.DenoiseStrengthMaskTextureFormat]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.DenoiseStrengthMaskTextureUsage]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.DepthTexture]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.SetDepthTexture]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.DepthTextureFormat]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.DepthTextureUsage]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.DiffuseAlbedoTexture]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.SetDiffuseAlbedoTexture]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.DiffuseAlbedoTextureFormat]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.DiffuseAlbedoTextureUsage]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.DilatedMotionVectors]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.EncodeToCommandBuffer]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.EncodeToCommandQueue]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.ExposureTexture]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.SetExposureTexture]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.Fence]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.SetFence]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.InputContentHeight]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.SetInputContentHeight]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.InputContentMaxScale]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.InputContentMinScale]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.InputContentWidth]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.SetInputContentWidth]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.InputHeight]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.InputWidth]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.JitterOffsetX]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.SetJitterOffsetX]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.JitterOffsetY]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.SetJitterOffsetY]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.MotionTexture]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.SetMotionTexture]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.MotionTextureFormat]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.MotionTextureUsage]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.MotionVectorScaleX]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.SetMotionVectorScaleX]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.MotionVectorScaleY]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.SetMotionVectorScaleY]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.NormalTexture]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.SetNormalTexture]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.NormalTextureFormat]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.NormalTextureUsage]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.OutputHeight]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.OutputTexture]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.SetOutputTexture]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.OutputTextureFormat]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.OutputTextureUsage]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.OutputWidth]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.PreExposure]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.SetPreExposure]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.ReactiveMaskTexture]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.SetReactiveMaskTexture]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.ReactiveMaskTextureFormat]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.ReactiveMaskTextureUsage]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.ReactiveTextureUsage]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.Reset]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.SetReset]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.RoughnessTexture]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.SetRoughnessTexture]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.RoughnessTextureFormat]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.RoughnessTextureUsage]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.ShouldResetHistory]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.SetShouldResetHistory]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.SpecularAlbedoTexture]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.SetSpecularAlbedoTexture]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.SpecularAlbedoTextureFormat]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.SpecularAlbedoTextureUsage]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.SpecularHitDistanceTexture]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.SetSpecularHitDistanceTexture]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.SpecularHitDistanceTextureFormat]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.SpecularHitDistanceTextureUsage]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.TransparencyOverlayTexture]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.SetTransparencyOverlayTexture]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.TransparencyOverlayTextureFormat]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.TransparencyOverlayTextureUsage]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.InitWithDeviceDescriptor]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.DebugDescription]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.IsDepthReversed]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.SetDepthReversed]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.Description]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.Hash]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.Superclass]
type IGTReplayMTLFXTemporalDenoisedScaler interface {
	IGTReplayWrapperBase

	// Topic: Methods

	ColorTexture() unsafe.Pointer
	SetColorTexture(value unsafe.Pointer)
	ColorTextureFormat() uint64
	ColorTextureUsage() uint64
	DebugTexture() unsafe.Pointer
	SetDebugTexture(value unsafe.Pointer)
	DenoiseStrengthMaskTexture() unsafe.Pointer
	SetDenoiseStrengthMaskTexture(value unsafe.Pointer)
	DenoiseStrengthMaskTextureFormat() uint64
	DenoiseStrengthMaskTextureUsage() uint64
	DepthTexture() unsafe.Pointer
	SetDepthTexture(value unsafe.Pointer)
	DepthTextureFormat() uint64
	DepthTextureUsage() uint64
	DiffuseAlbedoTexture() unsafe.Pointer
	SetDiffuseAlbedoTexture(value unsafe.Pointer)
	DiffuseAlbedoTextureFormat() uint64
	DiffuseAlbedoTextureUsage() uint64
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
	MotionTexture() unsafe.Pointer
	SetMotionTexture(value unsafe.Pointer)
	MotionTextureFormat() uint64
	MotionTextureUsage() uint64
	MotionVectorScaleX() float32
	SetMotionVectorScaleX(value float32)
	MotionVectorScaleY() float32
	SetMotionVectorScaleY(value float32)
	NormalTexture() unsafe.Pointer
	SetNormalTexture(value unsafe.Pointer)
	NormalTextureFormat() uint64
	NormalTextureUsage() uint64
	OutputHeight() uint64
	OutputTexture() unsafe.Pointer
	SetOutputTexture(value unsafe.Pointer)
	OutputTextureFormat() uint64
	OutputTextureUsage() uint64
	OutputWidth() uint64
	PreExposure() float32
	SetPreExposure(value float32)
	ReactiveMaskTexture() unsafe.Pointer
	SetReactiveMaskTexture(value unsafe.Pointer)
	ReactiveMaskTextureFormat() uint64
	ReactiveMaskTextureUsage() uint64
	ReactiveTextureUsage() uint64
	Reset() bool
	SetReset(value bool)
	RoughnessTexture() unsafe.Pointer
	SetRoughnessTexture(value unsafe.Pointer)
	RoughnessTextureFormat() uint64
	RoughnessTextureUsage() uint64
	ShouldResetHistory() bool
	SetShouldResetHistory(value bool)
	SpecularAlbedoTexture() unsafe.Pointer
	SetSpecularAlbedoTexture(value unsafe.Pointer)
	SpecularAlbedoTextureFormat() uint64
	SpecularAlbedoTextureUsage() uint64
	SpecularHitDistanceTexture() unsafe.Pointer
	SetSpecularHitDistanceTexture(value unsafe.Pointer)
	SpecularHitDistanceTextureFormat() uint64
	SpecularHitDistanceTextureUsage() uint64
	TransparencyOverlayTexture() unsafe.Pointer
	SetTransparencyOverlayTexture(value unsafe.Pointer)
	TransparencyOverlayTextureFormat() uint64
	TransparencyOverlayTextureUsage() uint64
	InitWithDeviceDescriptor(device objectivec.IObject, descriptor objectivec.IObject) GTReplayMTLFXTemporalDenoisedScaler
	DebugDescription() string
	IsDepthReversed() bool
	SetDepthReversed(value bool)
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (g GTReplayMTLFXTemporalDenoisedScaler) Init() GTReplayMTLFXTemporalDenoisedScaler {
	rv := objc.SendIfResponds[GTReplayMTLFXTemporalDenoisedScaler](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTReplayMTLFXTemporalDenoisedScaler) Autorelease() GTReplayMTLFXTemporalDenoisedScaler {
	rv := objc.SendIfResponds[GTReplayMTLFXTemporalDenoisedScaler](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTReplayMTLFXTemporalDenoisedScaler creates a new GTReplayMTLFXTemporalDenoisedScaler instance.
func NewGTReplayMTLFXTemporalDenoisedScaler() GTReplayMTLFXTemporalDenoisedScaler {
	class := getGTReplayMTLFXTemporalDenoisedScalerClass()
	rv := objc.SendIfResponds[GTReplayMTLFXTemporalDenoisedScaler](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTReplayMTLFXTemporalDenoisedScalerWithDeviceDescriptor(device objectivec.IObject, descriptor objectivec.IObject) GTReplayMTLFXTemporalDenoisedScaler {
	instance := getGTReplayMTLFXTemporalDenoisedScalerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithDevice:descriptor:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTReplayMTLFXTemporalDenoisedScaler{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDevice:descriptor:"), device, descriptor)
	return GTReplayMTLFXTemporalDenoisedScalerFromID(rv)
}

func (g GTReplayMTLFXTemporalDenoisedScaler) EncodeToCommandBuffer(buffer objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("encodeToCommandBuffer:"), buffer)
}
func (g GTReplayMTLFXTemporalDenoisedScaler) EncodeToCommandQueue(queue objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("encodeToCommandQueue:"), queue)
}
func (g GTReplayMTLFXTemporalDenoisedScaler) InitWithDeviceDescriptor(device objectivec.IObject, descriptor objectivec.IObject) GTReplayMTLFXTemporalDenoisedScaler {
	rv := objc.SendIfResponds[GTReplayMTLFXTemporalDenoisedScaler](g.ID, objc.Sel("initWithDevice:descriptor:"), device, descriptor)
	return rv
}

func (_GTReplayMTLFXTemporalDenoisedScalerClass GTReplayMTLFXTemporalDenoisedScalerClass) WrapperWithDeviceDescriptor(device objectivec.IObject, descriptor objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_GTReplayMTLFXTemporalDenoisedScalerClass.class), objc.Sel("wrapperWithDevice:descriptor:"), device, descriptor)
	return objectivec.Object{ID: rv}
}

func (g GTReplayMTLFXTemporalDenoisedScaler) ColorTexture() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("colorTexture"))
	return rv
}
func (g GTReplayMTLFXTemporalDenoisedScaler) SetColorTexture(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setColorTexture:"), value)
}
func (g GTReplayMTLFXTemporalDenoisedScaler) ColorTextureFormat() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("colorTextureFormat"))
	return rv
}
func (g GTReplayMTLFXTemporalDenoisedScaler) ColorTextureUsage() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("colorTextureUsage"))
	return rv
}
func (g GTReplayMTLFXTemporalDenoisedScaler) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTReplayMTLFXTemporalDenoisedScaler) DebugTexture() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("debugTexture"))
	return rv
}
func (g GTReplayMTLFXTemporalDenoisedScaler) SetDebugTexture(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setDebugTexture:"), value)
}
func (g GTReplayMTLFXTemporalDenoisedScaler) DenoiseStrengthMaskTexture() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("denoiseStrengthMaskTexture"))
	return rv
}
func (g GTReplayMTLFXTemporalDenoisedScaler) SetDenoiseStrengthMaskTexture(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setDenoiseStrengthMaskTexture:"), value)
}
func (g GTReplayMTLFXTemporalDenoisedScaler) DenoiseStrengthMaskTextureFormat() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("denoiseStrengthMaskTextureFormat"))
	return rv
}
func (g GTReplayMTLFXTemporalDenoisedScaler) DenoiseStrengthMaskTextureUsage() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("denoiseStrengthMaskTextureUsage"))
	return rv
}
func (g GTReplayMTLFXTemporalDenoisedScaler) IsDepthReversed() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("isDepthReversed"))
	return rv
}
func (g GTReplayMTLFXTemporalDenoisedScaler) SetDepthReversed(value bool) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setDepthReversed:"), value)
}
func (g GTReplayMTLFXTemporalDenoisedScaler) DepthTexture() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("depthTexture"))
	return rv
}
func (g GTReplayMTLFXTemporalDenoisedScaler) SetDepthTexture(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setDepthTexture:"), value)
}
func (g GTReplayMTLFXTemporalDenoisedScaler) DepthTextureFormat() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("depthTextureFormat"))
	return rv
}
func (g GTReplayMTLFXTemporalDenoisedScaler) DepthTextureUsage() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("depthTextureUsage"))
	return rv
}
func (g GTReplayMTLFXTemporalDenoisedScaler) Description() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTReplayMTLFXTemporalDenoisedScaler) DiffuseAlbedoTexture() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("diffuseAlbedoTexture"))
	return rv
}
func (g GTReplayMTLFXTemporalDenoisedScaler) SetDiffuseAlbedoTexture(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setDiffuseAlbedoTexture:"), value)
}
func (g GTReplayMTLFXTemporalDenoisedScaler) DiffuseAlbedoTextureFormat() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("diffuseAlbedoTextureFormat"))
	return rv
}
func (g GTReplayMTLFXTemporalDenoisedScaler) DiffuseAlbedoTextureUsage() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("diffuseAlbedoTextureUsage"))
	return rv
}
func (g GTReplayMTLFXTemporalDenoisedScaler) DilatedMotionVectors() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("dilatedMotionVectors"))
	return rv
}
func (g GTReplayMTLFXTemporalDenoisedScaler) ExposureTexture() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("exposureTexture"))
	return rv
}
func (g GTReplayMTLFXTemporalDenoisedScaler) SetExposureTexture(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setExposureTexture:"), value)
}
func (g GTReplayMTLFXTemporalDenoisedScaler) Fence() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("fence"))
	return rv
}
func (g GTReplayMTLFXTemporalDenoisedScaler) SetFence(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setFence:"), value)
}
func (g GTReplayMTLFXTemporalDenoisedScaler) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("hash"))
	return rv
}
func (g GTReplayMTLFXTemporalDenoisedScaler) InputContentHeight() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("inputContentHeight"))
	return rv
}
func (g GTReplayMTLFXTemporalDenoisedScaler) SetInputContentHeight(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setInputContentHeight:"), value)
}
func (g GTReplayMTLFXTemporalDenoisedScaler) InputContentMaxScale() float32 {
	rv := objc.SendIfResponds[float32](g.ID, objc.Sel("inputContentMaxScale"))
	return rv
}
func (g GTReplayMTLFXTemporalDenoisedScaler) InputContentMinScale() float32 {
	rv := objc.SendIfResponds[float32](g.ID, objc.Sel("inputContentMinScale"))
	return rv
}
func (g GTReplayMTLFXTemporalDenoisedScaler) InputContentWidth() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("inputContentWidth"))
	return rv
}
func (g GTReplayMTLFXTemporalDenoisedScaler) SetInputContentWidth(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setInputContentWidth:"), value)
}
func (g GTReplayMTLFXTemporalDenoisedScaler) InputHeight() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("inputHeight"))
	return rv
}
func (g GTReplayMTLFXTemporalDenoisedScaler) InputWidth() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("inputWidth"))
	return rv
}
func (g GTReplayMTLFXTemporalDenoisedScaler) JitterOffsetX() float32 {
	rv := objc.SendIfResponds[float32](g.ID, objc.Sel("jitterOffsetX"))
	return rv
}
func (g GTReplayMTLFXTemporalDenoisedScaler) SetJitterOffsetX(value float32) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setJitterOffsetX:"), value)
}
func (g GTReplayMTLFXTemporalDenoisedScaler) JitterOffsetY() float32 {
	rv := objc.SendIfResponds[float32](g.ID, objc.Sel("jitterOffsetY"))
	return rv
}
func (g GTReplayMTLFXTemporalDenoisedScaler) SetJitterOffsetY(value float32) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setJitterOffsetY:"), value)
}
func (g GTReplayMTLFXTemporalDenoisedScaler) MotionTexture() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("motionTexture"))
	return rv
}
func (g GTReplayMTLFXTemporalDenoisedScaler) SetMotionTexture(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setMotionTexture:"), value)
}
func (g GTReplayMTLFXTemporalDenoisedScaler) MotionTextureFormat() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("motionTextureFormat"))
	return rv
}
func (g GTReplayMTLFXTemporalDenoisedScaler) MotionTextureUsage() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("motionTextureUsage"))
	return rv
}
func (g GTReplayMTLFXTemporalDenoisedScaler) MotionVectorScaleX() float32 {
	rv := objc.SendIfResponds[float32](g.ID, objc.Sel("motionVectorScaleX"))
	return rv
}
func (g GTReplayMTLFXTemporalDenoisedScaler) SetMotionVectorScaleX(value float32) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setMotionVectorScaleX:"), value)
}
func (g GTReplayMTLFXTemporalDenoisedScaler) MotionVectorScaleY() float32 {
	rv := objc.SendIfResponds[float32](g.ID, objc.Sel("motionVectorScaleY"))
	return rv
}
func (g GTReplayMTLFXTemporalDenoisedScaler) SetMotionVectorScaleY(value float32) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setMotionVectorScaleY:"), value)
}
func (g GTReplayMTLFXTemporalDenoisedScaler) NormalTexture() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("normalTexture"))
	return rv
}
func (g GTReplayMTLFXTemporalDenoisedScaler) SetNormalTexture(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setNormalTexture:"), value)
}
func (g GTReplayMTLFXTemporalDenoisedScaler) NormalTextureFormat() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("normalTextureFormat"))
	return rv
}
func (g GTReplayMTLFXTemporalDenoisedScaler) NormalTextureUsage() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("normalTextureUsage"))
	return rv
}
func (g GTReplayMTLFXTemporalDenoisedScaler) OutputHeight() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("outputHeight"))
	return rv
}
func (g GTReplayMTLFXTemporalDenoisedScaler) OutputTexture() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("outputTexture"))
	return rv
}
func (g GTReplayMTLFXTemporalDenoisedScaler) SetOutputTexture(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setOutputTexture:"), value)
}
func (g GTReplayMTLFXTemporalDenoisedScaler) OutputTextureFormat() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("outputTextureFormat"))
	return rv
}
func (g GTReplayMTLFXTemporalDenoisedScaler) OutputTextureUsage() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("outputTextureUsage"))
	return rv
}
func (g GTReplayMTLFXTemporalDenoisedScaler) OutputWidth() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("outputWidth"))
	return rv
}
func (g GTReplayMTLFXTemporalDenoisedScaler) PreExposure() float32 {
	rv := objc.SendIfResponds[float32](g.ID, objc.Sel("preExposure"))
	return rv
}
func (g GTReplayMTLFXTemporalDenoisedScaler) SetPreExposure(value float32) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setPreExposure:"), value)
}
func (g GTReplayMTLFXTemporalDenoisedScaler) ReactiveMaskTexture() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("reactiveMaskTexture"))
	return rv
}
func (g GTReplayMTLFXTemporalDenoisedScaler) SetReactiveMaskTexture(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setReactiveMaskTexture:"), value)
}
func (g GTReplayMTLFXTemporalDenoisedScaler) ReactiveMaskTextureFormat() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("reactiveMaskTextureFormat"))
	return rv
}
func (g GTReplayMTLFXTemporalDenoisedScaler) ReactiveMaskTextureUsage() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("reactiveMaskTextureUsage"))
	return rv
}
func (g GTReplayMTLFXTemporalDenoisedScaler) ReactiveTextureUsage() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("reactiveTextureUsage"))
	return rv
}
func (g GTReplayMTLFXTemporalDenoisedScaler) Reset() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("reset"))
	return rv
}
func (g GTReplayMTLFXTemporalDenoisedScaler) SetReset(value bool) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setReset:"), value)
}
func (g GTReplayMTLFXTemporalDenoisedScaler) RoughnessTexture() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("roughnessTexture"))
	return rv
}
func (g GTReplayMTLFXTemporalDenoisedScaler) SetRoughnessTexture(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setRoughnessTexture:"), value)
}
func (g GTReplayMTLFXTemporalDenoisedScaler) RoughnessTextureFormat() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("roughnessTextureFormat"))
	return rv
}
func (g GTReplayMTLFXTemporalDenoisedScaler) RoughnessTextureUsage() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("roughnessTextureUsage"))
	return rv
}
func (g GTReplayMTLFXTemporalDenoisedScaler) ShouldResetHistory() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("shouldResetHistory"))
	return rv
}
func (g GTReplayMTLFXTemporalDenoisedScaler) SetShouldResetHistory(value bool) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setShouldResetHistory:"), value)
}
func (g GTReplayMTLFXTemporalDenoisedScaler) SpecularAlbedoTexture() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("specularAlbedoTexture"))
	return rv
}
func (g GTReplayMTLFXTemporalDenoisedScaler) SetSpecularAlbedoTexture(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setSpecularAlbedoTexture:"), value)
}
func (g GTReplayMTLFXTemporalDenoisedScaler) SpecularAlbedoTextureFormat() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("specularAlbedoTextureFormat"))
	return rv
}
func (g GTReplayMTLFXTemporalDenoisedScaler) SpecularAlbedoTextureUsage() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("specularAlbedoTextureUsage"))
	return rv
}
func (g GTReplayMTLFXTemporalDenoisedScaler) SpecularHitDistanceTexture() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("specularHitDistanceTexture"))
	return rv
}
func (g GTReplayMTLFXTemporalDenoisedScaler) SetSpecularHitDistanceTexture(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setSpecularHitDistanceTexture:"), value)
}
func (g GTReplayMTLFXTemporalDenoisedScaler) SpecularHitDistanceTextureFormat() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("specularHitDistanceTextureFormat"))
	return rv
}
func (g GTReplayMTLFXTemporalDenoisedScaler) SpecularHitDistanceTextureUsage() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("specularHitDistanceTextureUsage"))
	return rv
}
func (g GTReplayMTLFXTemporalDenoisedScaler) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](g.ID, objc.Sel("superclass"))
	return rv
}
func (g GTReplayMTLFXTemporalDenoisedScaler) TransparencyOverlayTexture() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("transparencyOverlayTexture"))
	return rv
}
func (g GTReplayMTLFXTemporalDenoisedScaler) SetTransparencyOverlayTexture(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setTransparencyOverlayTexture:"), value)
}
func (g GTReplayMTLFXTemporalDenoisedScaler) TransparencyOverlayTextureFormat() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("transparencyOverlayTextureFormat"))
	return rv
}
func (g GTReplayMTLFXTemporalDenoisedScaler) TransparencyOverlayTextureUsage() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("transparencyOverlayTextureUsage"))
	return rv
}
