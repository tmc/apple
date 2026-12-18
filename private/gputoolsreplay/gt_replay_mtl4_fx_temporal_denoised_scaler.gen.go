// Code generated from Apple documentation for gputoolsreplay. DO NOT EDIT.

package gputoolsreplay

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTReplayMTL4FXTemporalDenoisedScaler] class.
var (
	_GTReplayMTL4FXTemporalDenoisedScalerClass     GTReplayMTL4FXTemporalDenoisedScalerClass
	_GTReplayMTL4FXTemporalDenoisedScalerClassOnce sync.Once
)

func getGTReplayMTL4FXTemporalDenoisedScalerClass() GTReplayMTL4FXTemporalDenoisedScalerClass {
	_GTReplayMTL4FXTemporalDenoisedScalerClassOnce.Do(func() {
		_GTReplayMTL4FXTemporalDenoisedScalerClass = GTReplayMTL4FXTemporalDenoisedScalerClass{class: objc.GetClass("GTReplayMTL4FXTemporalDenoisedScaler")}
	})
	return _GTReplayMTL4FXTemporalDenoisedScalerClass
}

// GetGTReplayMTL4FXTemporalDenoisedScalerClass returns the class object for GTReplayMTL4FXTemporalDenoisedScaler.
func GetGTReplayMTL4FXTemporalDenoisedScalerClass() GTReplayMTL4FXTemporalDenoisedScalerClass {
	return getGTReplayMTL4FXTemporalDenoisedScalerClass()
}

type GTReplayMTL4FXTemporalDenoisedScalerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTReplayMTL4FXTemporalDenoisedScalerClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTReplayMTL4FXTemporalDenoisedScalerClass) Alloc() GTReplayMTL4FXTemporalDenoisedScaler {
	rv := objc.SendIfResponds[GTReplayMTL4FXTemporalDenoisedScaler](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTReplayMTL4FXTemporalDenoisedScaler.ColorTexture]
//   - [GTReplayMTL4FXTemporalDenoisedScaler.SetColorTexture]
//   - [GTReplayMTL4FXTemporalDenoisedScaler.ColorTextureBarrierStages]
//   - [GTReplayMTL4FXTemporalDenoisedScaler.SetColorTextureBarrierStages]
//   - [GTReplayMTL4FXTemporalDenoisedScaler.ColorTextureFormat]
//   - [GTReplayMTL4FXTemporalDenoisedScaler.ColorTextureUsage]
//   - [GTReplayMTL4FXTemporalDenoisedScaler.DebugTexture]
//   - [GTReplayMTL4FXTemporalDenoisedScaler.SetDebugTexture]
//   - [GTReplayMTL4FXTemporalDenoisedScaler.DenoiseStrengthMaskTexture]
//   - [GTReplayMTL4FXTemporalDenoisedScaler.SetDenoiseStrengthMaskTexture]
//   - [GTReplayMTL4FXTemporalDenoisedScaler.DenoiseStrengthMaskTextureFormat]
//   - [GTReplayMTL4FXTemporalDenoisedScaler.DenoiseStrengthMaskTextureUsage]
//   - [GTReplayMTL4FXTemporalDenoisedScaler.DepthTexture]
//   - [GTReplayMTL4FXTemporalDenoisedScaler.SetDepthTexture]
//   - [GTReplayMTL4FXTemporalDenoisedScaler.DepthTextureFormat]
//   - [GTReplayMTL4FXTemporalDenoisedScaler.DepthTextureUsage]
//   - [GTReplayMTL4FXTemporalDenoisedScaler.DiffuseAlbedoTexture]
//   - [GTReplayMTL4FXTemporalDenoisedScaler.SetDiffuseAlbedoTexture]
//   - [GTReplayMTL4FXTemporalDenoisedScaler.DiffuseAlbedoTextureFormat]
//   - [GTReplayMTL4FXTemporalDenoisedScaler.DiffuseAlbedoTextureUsage]
//   - [GTReplayMTL4FXTemporalDenoisedScaler.DilatedMotionVectors]
//   - [GTReplayMTL4FXTemporalDenoisedScaler.EncodeToCommandBuffer]
//   - [GTReplayMTL4FXTemporalDenoisedScaler.ExposureTexture]
//   - [GTReplayMTL4FXTemporalDenoisedScaler.SetExposureTexture]
//   - [GTReplayMTL4FXTemporalDenoisedScaler.Fence]
//   - [GTReplayMTL4FXTemporalDenoisedScaler.SetFence]
//   - [GTReplayMTL4FXTemporalDenoisedScaler.InputContentHeight]
//   - [GTReplayMTL4FXTemporalDenoisedScaler.SetInputContentHeight]
//   - [GTReplayMTL4FXTemporalDenoisedScaler.InputContentMaxScale]
//   - [GTReplayMTL4FXTemporalDenoisedScaler.InputContentMinScale]
//   - [GTReplayMTL4FXTemporalDenoisedScaler.InputContentWidth]
//   - [GTReplayMTL4FXTemporalDenoisedScaler.SetInputContentWidth]
//   - [GTReplayMTL4FXTemporalDenoisedScaler.InputHeight]
//   - [GTReplayMTL4FXTemporalDenoisedScaler.InputWidth]
//   - [GTReplayMTL4FXTemporalDenoisedScaler.JitterOffsetX]
//   - [GTReplayMTL4FXTemporalDenoisedScaler.SetJitterOffsetX]
//   - [GTReplayMTL4FXTemporalDenoisedScaler.JitterOffsetY]
//   - [GTReplayMTL4FXTemporalDenoisedScaler.SetJitterOffsetY]
//   - [GTReplayMTL4FXTemporalDenoisedScaler.MotionTexture]
//   - [GTReplayMTL4FXTemporalDenoisedScaler.SetMotionTexture]
//   - [GTReplayMTL4FXTemporalDenoisedScaler.MotionTextureFormat]
//   - [GTReplayMTL4FXTemporalDenoisedScaler.MotionTextureUsage]
//   - [GTReplayMTL4FXTemporalDenoisedScaler.MotionVectorScaleX]
//   - [GTReplayMTL4FXTemporalDenoisedScaler.SetMotionVectorScaleX]
//   - [GTReplayMTL4FXTemporalDenoisedScaler.MotionVectorScaleY]
//   - [GTReplayMTL4FXTemporalDenoisedScaler.SetMotionVectorScaleY]
//   - [GTReplayMTL4FXTemporalDenoisedScaler.NormalTexture]
//   - [GTReplayMTL4FXTemporalDenoisedScaler.SetNormalTexture]
//   - [GTReplayMTL4FXTemporalDenoisedScaler.NormalTextureFormat]
//   - [GTReplayMTL4FXTemporalDenoisedScaler.NormalTextureUsage]
//   - [GTReplayMTL4FXTemporalDenoisedScaler.OutputHeight]
//   - [GTReplayMTL4FXTemporalDenoisedScaler.OutputTexture]
//   - [GTReplayMTL4FXTemporalDenoisedScaler.SetOutputTexture]
//   - [GTReplayMTL4FXTemporalDenoisedScaler.OutputTextureBarrierStages]
//   - [GTReplayMTL4FXTemporalDenoisedScaler.OutputTextureFormat]
//   - [GTReplayMTL4FXTemporalDenoisedScaler.OutputTextureUsage]
//   - [GTReplayMTL4FXTemporalDenoisedScaler.OutputWidth]
//   - [GTReplayMTL4FXTemporalDenoisedScaler.PreExposure]
//   - [GTReplayMTL4FXTemporalDenoisedScaler.SetPreExposure]
//   - [GTReplayMTL4FXTemporalDenoisedScaler.ReactiveMaskTexture]
//   - [GTReplayMTL4FXTemporalDenoisedScaler.SetReactiveMaskTexture]
//   - [GTReplayMTL4FXTemporalDenoisedScaler.ReactiveMaskTextureFormat]
//   - [GTReplayMTL4FXTemporalDenoisedScaler.ReactiveMaskTextureUsage]
//   - [GTReplayMTL4FXTemporalDenoisedScaler.ReactiveTextureUsage]
//   - [GTReplayMTL4FXTemporalDenoisedScaler.Reset]
//   - [GTReplayMTL4FXTemporalDenoisedScaler.SetReset]
//   - [GTReplayMTL4FXTemporalDenoisedScaler.RoughnessTexture]
//   - [GTReplayMTL4FXTemporalDenoisedScaler.SetRoughnessTexture]
//   - [GTReplayMTL4FXTemporalDenoisedScaler.RoughnessTextureFormat]
//   - [GTReplayMTL4FXTemporalDenoisedScaler.RoughnessTextureUsage]
//   - [GTReplayMTL4FXTemporalDenoisedScaler.ShouldResetHistory]
//   - [GTReplayMTL4FXTemporalDenoisedScaler.SetShouldResetHistory]
//   - [GTReplayMTL4FXTemporalDenoisedScaler.SpecularAlbedoTexture]
//   - [GTReplayMTL4FXTemporalDenoisedScaler.SetSpecularAlbedoTexture]
//   - [GTReplayMTL4FXTemporalDenoisedScaler.SpecularAlbedoTextureFormat]
//   - [GTReplayMTL4FXTemporalDenoisedScaler.SpecularAlbedoTextureUsage]
//   - [GTReplayMTL4FXTemporalDenoisedScaler.SpecularHitDistanceTexture]
//   - [GTReplayMTL4FXTemporalDenoisedScaler.SetSpecularHitDistanceTexture]
//   - [GTReplayMTL4FXTemporalDenoisedScaler.SpecularHitDistanceTextureFormat]
//   - [GTReplayMTL4FXTemporalDenoisedScaler.SpecularHitDistanceTextureUsage]
//   - [GTReplayMTL4FXTemporalDenoisedScaler.TransparencyOverlayTexture]
//   - [GTReplayMTL4FXTemporalDenoisedScaler.SetTransparencyOverlayTexture]
//   - [GTReplayMTL4FXTemporalDenoisedScaler.TransparencyOverlayTextureFormat]
//   - [GTReplayMTL4FXTemporalDenoisedScaler.TransparencyOverlayTextureUsage]
//   - [GTReplayMTL4FXTemporalDenoisedScaler.InitWithDeviceDescriptorCompiler]
//   - [GTReplayMTL4FXTemporalDenoisedScaler.DebugDescription]
//   - [GTReplayMTL4FXTemporalDenoisedScaler.IsDepthReversed]
//   - [GTReplayMTL4FXTemporalDenoisedScaler.SetDepthReversed]
//   - [GTReplayMTL4FXTemporalDenoisedScaler.Description]
//   - [GTReplayMTL4FXTemporalDenoisedScaler.Hash]
//   - [GTReplayMTL4FXTemporalDenoisedScaler.Superclass]
type GTReplayMTL4FXTemporalDenoisedScaler struct {
	GTReplayWrapperBase
}

// GTReplayMTL4FXTemporalDenoisedScalerFromID constructs a [GTReplayMTL4FXTemporalDenoisedScaler] from an objc.ID.
func GTReplayMTL4FXTemporalDenoisedScalerFromID(id objc.ID) GTReplayMTL4FXTemporalDenoisedScaler {
	return GTReplayMTL4FXTemporalDenoisedScaler{GTReplayWrapperBase: GTReplayWrapperBaseFromID(id)}
}

// Ensure GTReplayMTL4FXTemporalDenoisedScaler implements IGTReplayMTL4FXTemporalDenoisedScaler.
var _ IGTReplayMTL4FXTemporalDenoisedScaler = GTReplayMTL4FXTemporalDenoisedScaler{}

// An interface definition for the [GTReplayMTL4FXTemporalDenoisedScaler] class.
//
// # Methods
//
//   - [IGTReplayMTL4FXTemporalDenoisedScaler.ColorTexture]
//   - [IGTReplayMTL4FXTemporalDenoisedScaler.SetColorTexture]
//   - [IGTReplayMTL4FXTemporalDenoisedScaler.ColorTextureBarrierStages]
//   - [IGTReplayMTL4FXTemporalDenoisedScaler.SetColorTextureBarrierStages]
//   - [IGTReplayMTL4FXTemporalDenoisedScaler.ColorTextureFormat]
//   - [IGTReplayMTL4FXTemporalDenoisedScaler.ColorTextureUsage]
//   - [IGTReplayMTL4FXTemporalDenoisedScaler.DebugTexture]
//   - [IGTReplayMTL4FXTemporalDenoisedScaler.SetDebugTexture]
//   - [IGTReplayMTL4FXTemporalDenoisedScaler.DenoiseStrengthMaskTexture]
//   - [IGTReplayMTL4FXTemporalDenoisedScaler.SetDenoiseStrengthMaskTexture]
//   - [IGTReplayMTL4FXTemporalDenoisedScaler.DenoiseStrengthMaskTextureFormat]
//   - [IGTReplayMTL4FXTemporalDenoisedScaler.DenoiseStrengthMaskTextureUsage]
//   - [IGTReplayMTL4FXTemporalDenoisedScaler.DepthTexture]
//   - [IGTReplayMTL4FXTemporalDenoisedScaler.SetDepthTexture]
//   - [IGTReplayMTL4FXTemporalDenoisedScaler.DepthTextureFormat]
//   - [IGTReplayMTL4FXTemporalDenoisedScaler.DepthTextureUsage]
//   - [IGTReplayMTL4FXTemporalDenoisedScaler.DiffuseAlbedoTexture]
//   - [IGTReplayMTL4FXTemporalDenoisedScaler.SetDiffuseAlbedoTexture]
//   - [IGTReplayMTL4FXTemporalDenoisedScaler.DiffuseAlbedoTextureFormat]
//   - [IGTReplayMTL4FXTemporalDenoisedScaler.DiffuseAlbedoTextureUsage]
//   - [IGTReplayMTL4FXTemporalDenoisedScaler.DilatedMotionVectors]
//   - [IGTReplayMTL4FXTemporalDenoisedScaler.EncodeToCommandBuffer]
//   - [IGTReplayMTL4FXTemporalDenoisedScaler.ExposureTexture]
//   - [IGTReplayMTL4FXTemporalDenoisedScaler.SetExposureTexture]
//   - [IGTReplayMTL4FXTemporalDenoisedScaler.Fence]
//   - [IGTReplayMTL4FXTemporalDenoisedScaler.SetFence]
//   - [IGTReplayMTL4FXTemporalDenoisedScaler.InputContentHeight]
//   - [IGTReplayMTL4FXTemporalDenoisedScaler.SetInputContentHeight]
//   - [IGTReplayMTL4FXTemporalDenoisedScaler.InputContentMaxScale]
//   - [IGTReplayMTL4FXTemporalDenoisedScaler.InputContentMinScale]
//   - [IGTReplayMTL4FXTemporalDenoisedScaler.InputContentWidth]
//   - [IGTReplayMTL4FXTemporalDenoisedScaler.SetInputContentWidth]
//   - [IGTReplayMTL4FXTemporalDenoisedScaler.InputHeight]
//   - [IGTReplayMTL4FXTemporalDenoisedScaler.InputWidth]
//   - [IGTReplayMTL4FXTemporalDenoisedScaler.JitterOffsetX]
//   - [IGTReplayMTL4FXTemporalDenoisedScaler.SetJitterOffsetX]
//   - [IGTReplayMTL4FXTemporalDenoisedScaler.JitterOffsetY]
//   - [IGTReplayMTL4FXTemporalDenoisedScaler.SetJitterOffsetY]
//   - [IGTReplayMTL4FXTemporalDenoisedScaler.MotionTexture]
//   - [IGTReplayMTL4FXTemporalDenoisedScaler.SetMotionTexture]
//   - [IGTReplayMTL4FXTemporalDenoisedScaler.MotionTextureFormat]
//   - [IGTReplayMTL4FXTemporalDenoisedScaler.MotionTextureUsage]
//   - [IGTReplayMTL4FXTemporalDenoisedScaler.MotionVectorScaleX]
//   - [IGTReplayMTL4FXTemporalDenoisedScaler.SetMotionVectorScaleX]
//   - [IGTReplayMTL4FXTemporalDenoisedScaler.MotionVectorScaleY]
//   - [IGTReplayMTL4FXTemporalDenoisedScaler.SetMotionVectorScaleY]
//   - [IGTReplayMTL4FXTemporalDenoisedScaler.NormalTexture]
//   - [IGTReplayMTL4FXTemporalDenoisedScaler.SetNormalTexture]
//   - [IGTReplayMTL4FXTemporalDenoisedScaler.NormalTextureFormat]
//   - [IGTReplayMTL4FXTemporalDenoisedScaler.NormalTextureUsage]
//   - [IGTReplayMTL4FXTemporalDenoisedScaler.OutputHeight]
//   - [IGTReplayMTL4FXTemporalDenoisedScaler.OutputTexture]
//   - [IGTReplayMTL4FXTemporalDenoisedScaler.SetOutputTexture]
//   - [IGTReplayMTL4FXTemporalDenoisedScaler.OutputTextureBarrierStages]
//   - [IGTReplayMTL4FXTemporalDenoisedScaler.OutputTextureFormat]
//   - [IGTReplayMTL4FXTemporalDenoisedScaler.OutputTextureUsage]
//   - [IGTReplayMTL4FXTemporalDenoisedScaler.OutputWidth]
//   - [IGTReplayMTL4FXTemporalDenoisedScaler.PreExposure]
//   - [IGTReplayMTL4FXTemporalDenoisedScaler.SetPreExposure]
//   - [IGTReplayMTL4FXTemporalDenoisedScaler.ReactiveMaskTexture]
//   - [IGTReplayMTL4FXTemporalDenoisedScaler.SetReactiveMaskTexture]
//   - [IGTReplayMTL4FXTemporalDenoisedScaler.ReactiveMaskTextureFormat]
//   - [IGTReplayMTL4FXTemporalDenoisedScaler.ReactiveMaskTextureUsage]
//   - [IGTReplayMTL4FXTemporalDenoisedScaler.ReactiveTextureUsage]
//   - [IGTReplayMTL4FXTemporalDenoisedScaler.Reset]
//   - [IGTReplayMTL4FXTemporalDenoisedScaler.SetReset]
//   - [IGTReplayMTL4FXTemporalDenoisedScaler.RoughnessTexture]
//   - [IGTReplayMTL4FXTemporalDenoisedScaler.SetRoughnessTexture]
//   - [IGTReplayMTL4FXTemporalDenoisedScaler.RoughnessTextureFormat]
//   - [IGTReplayMTL4FXTemporalDenoisedScaler.RoughnessTextureUsage]
//   - [IGTReplayMTL4FXTemporalDenoisedScaler.ShouldResetHistory]
//   - [IGTReplayMTL4FXTemporalDenoisedScaler.SetShouldResetHistory]
//   - [IGTReplayMTL4FXTemporalDenoisedScaler.SpecularAlbedoTexture]
//   - [IGTReplayMTL4FXTemporalDenoisedScaler.SetSpecularAlbedoTexture]
//   - [IGTReplayMTL4FXTemporalDenoisedScaler.SpecularAlbedoTextureFormat]
//   - [IGTReplayMTL4FXTemporalDenoisedScaler.SpecularAlbedoTextureUsage]
//   - [IGTReplayMTL4FXTemporalDenoisedScaler.SpecularHitDistanceTexture]
//   - [IGTReplayMTL4FXTemporalDenoisedScaler.SetSpecularHitDistanceTexture]
//   - [IGTReplayMTL4FXTemporalDenoisedScaler.SpecularHitDistanceTextureFormat]
//   - [IGTReplayMTL4FXTemporalDenoisedScaler.SpecularHitDistanceTextureUsage]
//   - [IGTReplayMTL4FXTemporalDenoisedScaler.TransparencyOverlayTexture]
//   - [IGTReplayMTL4FXTemporalDenoisedScaler.SetTransparencyOverlayTexture]
//   - [IGTReplayMTL4FXTemporalDenoisedScaler.TransparencyOverlayTextureFormat]
//   - [IGTReplayMTL4FXTemporalDenoisedScaler.TransparencyOverlayTextureUsage]
//   - [IGTReplayMTL4FXTemporalDenoisedScaler.InitWithDeviceDescriptorCompiler]
//   - [IGTReplayMTL4FXTemporalDenoisedScaler.DebugDescription]
//   - [IGTReplayMTL4FXTemporalDenoisedScaler.IsDepthReversed]
//   - [IGTReplayMTL4FXTemporalDenoisedScaler.SetDepthReversed]
//   - [IGTReplayMTL4FXTemporalDenoisedScaler.Description]
//   - [IGTReplayMTL4FXTemporalDenoisedScaler.Hash]
//   - [IGTReplayMTL4FXTemporalDenoisedScaler.Superclass]
type IGTReplayMTL4FXTemporalDenoisedScaler interface {
	IGTReplayWrapperBase

	// Topic: Methods

	ColorTexture() unsafe.Pointer
	SetColorTexture(value unsafe.Pointer)
	ColorTextureBarrierStages() uint64
	SetColorTextureBarrierStages(value uint64)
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
	OutputTextureBarrierStages() uint64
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
	InitWithDeviceDescriptorCompiler(device objectivec.IObject, descriptor objectivec.IObject, compiler objectivec.IObject) GTReplayMTL4FXTemporalDenoisedScaler
	DebugDescription() string
	IsDepthReversed() bool
	SetDepthReversed(value bool)
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (g GTReplayMTL4FXTemporalDenoisedScaler) Init() GTReplayMTL4FXTemporalDenoisedScaler {
	rv := objc.SendIfResponds[GTReplayMTL4FXTemporalDenoisedScaler](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTReplayMTL4FXTemporalDenoisedScaler) Autorelease() GTReplayMTL4FXTemporalDenoisedScaler {
	rv := objc.SendIfResponds[GTReplayMTL4FXTemporalDenoisedScaler](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTReplayMTL4FXTemporalDenoisedScaler creates a new GTReplayMTL4FXTemporalDenoisedScaler instance.
func NewGTReplayMTL4FXTemporalDenoisedScaler() GTReplayMTL4FXTemporalDenoisedScaler {
	class := getGTReplayMTL4FXTemporalDenoisedScalerClass()
	rv := objc.SendIfResponds[GTReplayMTL4FXTemporalDenoisedScaler](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTReplayMTL4FXTemporalDenoisedScalerWithDeviceDescriptorCompiler(device objectivec.IObject, descriptor objectivec.IObject, compiler objectivec.IObject) GTReplayMTL4FXTemporalDenoisedScaler {
	instance := getGTReplayMTL4FXTemporalDenoisedScalerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithDevice:descriptor:compiler:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTReplayMTL4FXTemporalDenoisedScaler{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDevice:descriptor:compiler:"), device, descriptor, compiler)
	return GTReplayMTL4FXTemporalDenoisedScalerFromID(rv)
}

func (g GTReplayMTL4FXTemporalDenoisedScaler) EncodeToCommandBuffer(buffer objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("encodeToCommandBuffer:"), buffer)
}
func (g GTReplayMTL4FXTemporalDenoisedScaler) InitWithDeviceDescriptorCompiler(device objectivec.IObject, descriptor objectivec.IObject, compiler objectivec.IObject) GTReplayMTL4FXTemporalDenoisedScaler {
	rv := objc.SendIfResponds[GTReplayMTL4FXTemporalDenoisedScaler](g.ID, objc.Sel("initWithDevice:descriptor:compiler:"), device, descriptor, compiler)
	return rv
}

func (_GTReplayMTL4FXTemporalDenoisedScalerClass GTReplayMTL4FXTemporalDenoisedScalerClass) WrapperWithDeviceDescriptorCompiler(device objectivec.IObject, descriptor objectivec.IObject, compiler objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_GTReplayMTL4FXTemporalDenoisedScalerClass.class), objc.Sel("wrapperWithDevice:descriptor:compiler:"), device, descriptor, compiler)
	return objectivec.Object{ID: rv}
}

func (g GTReplayMTL4FXTemporalDenoisedScaler) ColorTexture() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("colorTexture"))
	return rv
}
func (g GTReplayMTL4FXTemporalDenoisedScaler) SetColorTexture(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setColorTexture:"), value)
}
func (g GTReplayMTL4FXTemporalDenoisedScaler) ColorTextureBarrierStages() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("colorTextureBarrierStages"))
	return rv
}
func (g GTReplayMTL4FXTemporalDenoisedScaler) SetColorTextureBarrierStages(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setColorTextureBarrierStages:"), value)
}
func (g GTReplayMTL4FXTemporalDenoisedScaler) ColorTextureFormat() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("colorTextureFormat"))
	return rv
}
func (g GTReplayMTL4FXTemporalDenoisedScaler) ColorTextureUsage() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("colorTextureUsage"))
	return rv
}
func (g GTReplayMTL4FXTemporalDenoisedScaler) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTReplayMTL4FXTemporalDenoisedScaler) DebugTexture() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("debugTexture"))
	return rv
}
func (g GTReplayMTL4FXTemporalDenoisedScaler) SetDebugTexture(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setDebugTexture:"), value)
}
func (g GTReplayMTL4FXTemporalDenoisedScaler) DenoiseStrengthMaskTexture() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("denoiseStrengthMaskTexture"))
	return rv
}
func (g GTReplayMTL4FXTemporalDenoisedScaler) SetDenoiseStrengthMaskTexture(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setDenoiseStrengthMaskTexture:"), value)
}
func (g GTReplayMTL4FXTemporalDenoisedScaler) DenoiseStrengthMaskTextureFormat() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("denoiseStrengthMaskTextureFormat"))
	return rv
}
func (g GTReplayMTL4FXTemporalDenoisedScaler) DenoiseStrengthMaskTextureUsage() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("denoiseStrengthMaskTextureUsage"))
	return rv
}
func (g GTReplayMTL4FXTemporalDenoisedScaler) IsDepthReversed() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("isDepthReversed"))
	return rv
}
func (g GTReplayMTL4FXTemporalDenoisedScaler) SetDepthReversed(value bool) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setDepthReversed:"), value)
}
func (g GTReplayMTL4FXTemporalDenoisedScaler) DepthTexture() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("depthTexture"))
	return rv
}
func (g GTReplayMTL4FXTemporalDenoisedScaler) SetDepthTexture(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setDepthTexture:"), value)
}
func (g GTReplayMTL4FXTemporalDenoisedScaler) DepthTextureFormat() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("depthTextureFormat"))
	return rv
}
func (g GTReplayMTL4FXTemporalDenoisedScaler) DepthTextureUsage() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("depthTextureUsage"))
	return rv
}
func (g GTReplayMTL4FXTemporalDenoisedScaler) Description() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTReplayMTL4FXTemporalDenoisedScaler) DiffuseAlbedoTexture() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("diffuseAlbedoTexture"))
	return rv
}
func (g GTReplayMTL4FXTemporalDenoisedScaler) SetDiffuseAlbedoTexture(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setDiffuseAlbedoTexture:"), value)
}
func (g GTReplayMTL4FXTemporalDenoisedScaler) DiffuseAlbedoTextureFormat() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("diffuseAlbedoTextureFormat"))
	return rv
}
func (g GTReplayMTL4FXTemporalDenoisedScaler) DiffuseAlbedoTextureUsage() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("diffuseAlbedoTextureUsage"))
	return rv
}
func (g GTReplayMTL4FXTemporalDenoisedScaler) DilatedMotionVectors() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("dilatedMotionVectors"))
	return rv
}
func (g GTReplayMTL4FXTemporalDenoisedScaler) ExposureTexture() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("exposureTexture"))
	return rv
}
func (g GTReplayMTL4FXTemporalDenoisedScaler) SetExposureTexture(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setExposureTexture:"), value)
}
func (g GTReplayMTL4FXTemporalDenoisedScaler) Fence() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("fence"))
	return rv
}
func (g GTReplayMTL4FXTemporalDenoisedScaler) SetFence(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setFence:"), value)
}
func (g GTReplayMTL4FXTemporalDenoisedScaler) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("hash"))
	return rv
}
func (g GTReplayMTL4FXTemporalDenoisedScaler) InputContentHeight() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("inputContentHeight"))
	return rv
}
func (g GTReplayMTL4FXTemporalDenoisedScaler) SetInputContentHeight(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setInputContentHeight:"), value)
}
func (g GTReplayMTL4FXTemporalDenoisedScaler) InputContentMaxScale() float32 {
	rv := objc.SendIfResponds[float32](g.ID, objc.Sel("inputContentMaxScale"))
	return rv
}
func (g GTReplayMTL4FXTemporalDenoisedScaler) InputContentMinScale() float32 {
	rv := objc.SendIfResponds[float32](g.ID, objc.Sel("inputContentMinScale"))
	return rv
}
func (g GTReplayMTL4FXTemporalDenoisedScaler) InputContentWidth() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("inputContentWidth"))
	return rv
}
func (g GTReplayMTL4FXTemporalDenoisedScaler) SetInputContentWidth(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setInputContentWidth:"), value)
}
func (g GTReplayMTL4FXTemporalDenoisedScaler) InputHeight() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("inputHeight"))
	return rv
}
func (g GTReplayMTL4FXTemporalDenoisedScaler) InputWidth() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("inputWidth"))
	return rv
}
func (g GTReplayMTL4FXTemporalDenoisedScaler) JitterOffsetX() float32 {
	rv := objc.SendIfResponds[float32](g.ID, objc.Sel("jitterOffsetX"))
	return rv
}
func (g GTReplayMTL4FXTemporalDenoisedScaler) SetJitterOffsetX(value float32) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setJitterOffsetX:"), value)
}
func (g GTReplayMTL4FXTemporalDenoisedScaler) JitterOffsetY() float32 {
	rv := objc.SendIfResponds[float32](g.ID, objc.Sel("jitterOffsetY"))
	return rv
}
func (g GTReplayMTL4FXTemporalDenoisedScaler) SetJitterOffsetY(value float32) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setJitterOffsetY:"), value)
}
func (g GTReplayMTL4FXTemporalDenoisedScaler) MotionTexture() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("motionTexture"))
	return rv
}
func (g GTReplayMTL4FXTemporalDenoisedScaler) SetMotionTexture(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setMotionTexture:"), value)
}
func (g GTReplayMTL4FXTemporalDenoisedScaler) MotionTextureFormat() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("motionTextureFormat"))
	return rv
}
func (g GTReplayMTL4FXTemporalDenoisedScaler) MotionTextureUsage() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("motionTextureUsage"))
	return rv
}
func (g GTReplayMTL4FXTemporalDenoisedScaler) MotionVectorScaleX() float32 {
	rv := objc.SendIfResponds[float32](g.ID, objc.Sel("motionVectorScaleX"))
	return rv
}
func (g GTReplayMTL4FXTemporalDenoisedScaler) SetMotionVectorScaleX(value float32) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setMotionVectorScaleX:"), value)
}
func (g GTReplayMTL4FXTemporalDenoisedScaler) MotionVectorScaleY() float32 {
	rv := objc.SendIfResponds[float32](g.ID, objc.Sel("motionVectorScaleY"))
	return rv
}
func (g GTReplayMTL4FXTemporalDenoisedScaler) SetMotionVectorScaleY(value float32) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setMotionVectorScaleY:"), value)
}
func (g GTReplayMTL4FXTemporalDenoisedScaler) NormalTexture() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("normalTexture"))
	return rv
}
func (g GTReplayMTL4FXTemporalDenoisedScaler) SetNormalTexture(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setNormalTexture:"), value)
}
func (g GTReplayMTL4FXTemporalDenoisedScaler) NormalTextureFormat() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("normalTextureFormat"))
	return rv
}
func (g GTReplayMTL4FXTemporalDenoisedScaler) NormalTextureUsage() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("normalTextureUsage"))
	return rv
}
func (g GTReplayMTL4FXTemporalDenoisedScaler) OutputHeight() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("outputHeight"))
	return rv
}
func (g GTReplayMTL4FXTemporalDenoisedScaler) OutputTexture() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("outputTexture"))
	return rv
}
func (g GTReplayMTL4FXTemporalDenoisedScaler) SetOutputTexture(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setOutputTexture:"), value)
}
func (g GTReplayMTL4FXTemporalDenoisedScaler) OutputTextureBarrierStages() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("outputTextureBarrierStages"))
	return rv
}
func (g GTReplayMTL4FXTemporalDenoisedScaler) OutputTextureFormat() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("outputTextureFormat"))
	return rv
}
func (g GTReplayMTL4FXTemporalDenoisedScaler) OutputTextureUsage() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("outputTextureUsage"))
	return rv
}
func (g GTReplayMTL4FXTemporalDenoisedScaler) OutputWidth() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("outputWidth"))
	return rv
}
func (g GTReplayMTL4FXTemporalDenoisedScaler) PreExposure() float32 {
	rv := objc.SendIfResponds[float32](g.ID, objc.Sel("preExposure"))
	return rv
}
func (g GTReplayMTL4FXTemporalDenoisedScaler) SetPreExposure(value float32) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setPreExposure:"), value)
}
func (g GTReplayMTL4FXTemporalDenoisedScaler) ReactiveMaskTexture() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("reactiveMaskTexture"))
	return rv
}
func (g GTReplayMTL4FXTemporalDenoisedScaler) SetReactiveMaskTexture(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setReactiveMaskTexture:"), value)
}
func (g GTReplayMTL4FXTemporalDenoisedScaler) ReactiveMaskTextureFormat() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("reactiveMaskTextureFormat"))
	return rv
}
func (g GTReplayMTL4FXTemporalDenoisedScaler) ReactiveMaskTextureUsage() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("reactiveMaskTextureUsage"))
	return rv
}
func (g GTReplayMTL4FXTemporalDenoisedScaler) ReactiveTextureUsage() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("reactiveTextureUsage"))
	return rv
}
func (g GTReplayMTL4FXTemporalDenoisedScaler) Reset() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("reset"))
	return rv
}
func (g GTReplayMTL4FXTemporalDenoisedScaler) SetReset(value bool) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setReset:"), value)
}
func (g GTReplayMTL4FXTemporalDenoisedScaler) RoughnessTexture() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("roughnessTexture"))
	return rv
}
func (g GTReplayMTL4FXTemporalDenoisedScaler) SetRoughnessTexture(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setRoughnessTexture:"), value)
}
func (g GTReplayMTL4FXTemporalDenoisedScaler) RoughnessTextureFormat() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("roughnessTextureFormat"))
	return rv
}
func (g GTReplayMTL4FXTemporalDenoisedScaler) RoughnessTextureUsage() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("roughnessTextureUsage"))
	return rv
}
func (g GTReplayMTL4FXTemporalDenoisedScaler) ShouldResetHistory() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("shouldResetHistory"))
	return rv
}
func (g GTReplayMTL4FXTemporalDenoisedScaler) SetShouldResetHistory(value bool) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setShouldResetHistory:"), value)
}
func (g GTReplayMTL4FXTemporalDenoisedScaler) SpecularAlbedoTexture() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("specularAlbedoTexture"))
	return rv
}
func (g GTReplayMTL4FXTemporalDenoisedScaler) SetSpecularAlbedoTexture(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setSpecularAlbedoTexture:"), value)
}
func (g GTReplayMTL4FXTemporalDenoisedScaler) SpecularAlbedoTextureFormat() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("specularAlbedoTextureFormat"))
	return rv
}
func (g GTReplayMTL4FXTemporalDenoisedScaler) SpecularAlbedoTextureUsage() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("specularAlbedoTextureUsage"))
	return rv
}
func (g GTReplayMTL4FXTemporalDenoisedScaler) SpecularHitDistanceTexture() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("specularHitDistanceTexture"))
	return rv
}
func (g GTReplayMTL4FXTemporalDenoisedScaler) SetSpecularHitDistanceTexture(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setSpecularHitDistanceTexture:"), value)
}
func (g GTReplayMTL4FXTemporalDenoisedScaler) SpecularHitDistanceTextureFormat() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("specularHitDistanceTextureFormat"))
	return rv
}
func (g GTReplayMTL4FXTemporalDenoisedScaler) SpecularHitDistanceTextureUsage() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("specularHitDistanceTextureUsage"))
	return rv
}
func (g GTReplayMTL4FXTemporalDenoisedScaler) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](g.ID, objc.Sel("superclass"))
	return rv
}
func (g GTReplayMTL4FXTemporalDenoisedScaler) TransparencyOverlayTexture() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("transparencyOverlayTexture"))
	return rv
}
func (g GTReplayMTL4FXTemporalDenoisedScaler) SetTransparencyOverlayTexture(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setTransparencyOverlayTexture:"), value)
}
func (g GTReplayMTL4FXTemporalDenoisedScaler) TransparencyOverlayTextureFormat() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("transparencyOverlayTextureFormat"))
	return rv
}
func (g GTReplayMTL4FXTemporalDenoisedScaler) TransparencyOverlayTextureUsage() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("transparencyOverlayTextureUsage"))
	return rv
}
