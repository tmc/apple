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
//   - [GTReplayMTLFXTemporalDenoisedScaler.EncodeToCommandQueue]
//   - [GTReplayMTLFXTemporalDenoisedScaler.IsDepthReversed]
//   - [GTReplayMTLFXTemporalDenoisedScaler.EncodeToCommandBuffer]
//   - [GTReplayMTLFXTemporalDenoisedScaler.InitWithDeviceDescriptor]
//   - [GTReplayMTLFXTemporalDenoisedScaler.DebugTexture]
//   - [GTReplayMTLFXTemporalDenoisedScaler.SetDebugTexture]
//   - [GTReplayMTLFXTemporalDenoisedScaler.Reset]
//   - [GTReplayMTLFXTemporalDenoisedScaler.SetReset]
//   - [GTReplayMTLFXTemporalDenoisedScaler.InputContentWidth]
//   - [GTReplayMTLFXTemporalDenoisedScaler.SetInputContentWidth]
//   - [GTReplayMTLFXTemporalDenoisedScaler.InputContentHeight]
//   - [GTReplayMTLFXTemporalDenoisedScaler.SetInputContentHeight]
//   - [GTReplayMTLFXTemporalDenoisedScaler.DilatedMotionVectors]
//   - [GTReplayMTLFXTemporalDenoisedScaler.ColorTextureUsage]
//   - [GTReplayMTLFXTemporalDenoisedScaler.DepthTextureUsage]
//   - [GTReplayMTLFXTemporalDenoisedScaler.MotionTextureUsage]
//   - [GTReplayMTLFXTemporalDenoisedScaler.ReactiveTextureUsage]
//   - [GTReplayMTLFXTemporalDenoisedScaler.DiffuseAlbedoTextureUsage]
//   - [GTReplayMTLFXTemporalDenoisedScaler.SpecularAlbedoTextureUsage]
//   - [GTReplayMTLFXTemporalDenoisedScaler.NormalTextureUsage]
//   - [GTReplayMTLFXTemporalDenoisedScaler.RoughnessTextureUsage]
//   - [GTReplayMTLFXTemporalDenoisedScaler.SpecularHitDistanceTextureUsage]
//   - [GTReplayMTLFXTemporalDenoisedScaler.DenoiseStrengthMaskTextureUsage]
//   - [GTReplayMTLFXTemporalDenoisedScaler.TransparencyOverlayTextureUsage]
//   - [GTReplayMTLFXTemporalDenoisedScaler.OutputTextureUsage]
//   - [GTReplayMTLFXTemporalDenoisedScaler.ColorTexture]
//   - [GTReplayMTLFXTemporalDenoisedScaler.SetColorTexture]
//   - [GTReplayMTLFXTemporalDenoisedScaler.DepthTexture]
//   - [GTReplayMTLFXTemporalDenoisedScaler.SetDepthTexture]
//   - [GTReplayMTLFXTemporalDenoisedScaler.MotionTexture]
//   - [GTReplayMTLFXTemporalDenoisedScaler.SetMotionTexture]
//   - [GTReplayMTLFXTemporalDenoisedScaler.DiffuseAlbedoTexture]
//   - [GTReplayMTLFXTemporalDenoisedScaler.SetDiffuseAlbedoTexture]
//   - [GTReplayMTLFXTemporalDenoisedScaler.SpecularAlbedoTexture]
//   - [GTReplayMTLFXTemporalDenoisedScaler.SetSpecularAlbedoTexture]
//   - [GTReplayMTLFXTemporalDenoisedScaler.NormalTexture]
//   - [GTReplayMTLFXTemporalDenoisedScaler.SetNormalTexture]
//   - [GTReplayMTLFXTemporalDenoisedScaler.RoughnessTexture]
//   - [GTReplayMTLFXTemporalDenoisedScaler.SetRoughnessTexture]
//   - [GTReplayMTLFXTemporalDenoisedScaler.SpecularHitDistanceTexture]
//   - [GTReplayMTLFXTemporalDenoisedScaler.SetSpecularHitDistanceTexture]
//   - [GTReplayMTLFXTemporalDenoisedScaler.DenoiseStrengthMaskTexture]
//   - [GTReplayMTLFXTemporalDenoisedScaler.SetDenoiseStrengthMaskTexture]
//   - [GTReplayMTLFXTemporalDenoisedScaler.TransparencyOverlayTexture]
//   - [GTReplayMTLFXTemporalDenoisedScaler.SetTransparencyOverlayTexture]
//   - [GTReplayMTLFXTemporalDenoisedScaler.OutputTexture]
//   - [GTReplayMTLFXTemporalDenoisedScaler.SetOutputTexture]
//   - [GTReplayMTLFXTemporalDenoisedScaler.ExposureTexture]
//   - [GTReplayMTLFXTemporalDenoisedScaler.SetExposureTexture]
//   - [GTReplayMTLFXTemporalDenoisedScaler.PreExposure]
//   - [GTReplayMTLFXTemporalDenoisedScaler.SetPreExposure]
//   - [GTReplayMTLFXTemporalDenoisedScaler.ReactiveMaskTexture]
//   - [GTReplayMTLFXTemporalDenoisedScaler.SetReactiveMaskTexture]
//   - [GTReplayMTLFXTemporalDenoisedScaler.JitterOffsetX]
//   - [GTReplayMTLFXTemporalDenoisedScaler.SetJitterOffsetX]
//   - [GTReplayMTLFXTemporalDenoisedScaler.JitterOffsetY]
//   - [GTReplayMTLFXTemporalDenoisedScaler.SetJitterOffsetY]
//   - [GTReplayMTLFXTemporalDenoisedScaler.MotionVectorScaleX]
//   - [GTReplayMTLFXTemporalDenoisedScaler.SetMotionVectorScaleX]
//   - [GTReplayMTLFXTemporalDenoisedScaler.MotionVectorScaleY]
//   - [GTReplayMTLFXTemporalDenoisedScaler.SetMotionVectorScaleY]
//   - [GTReplayMTLFXTemporalDenoisedScaler.ShouldResetHistory]
//   - [GTReplayMTLFXTemporalDenoisedScaler.SetShouldResetHistory]
//   - [GTReplayMTLFXTemporalDenoisedScaler.DepthReversed]
//   - [GTReplayMTLFXTemporalDenoisedScaler.SetDepthReversed]
//   - [GTReplayMTLFXTemporalDenoisedScaler.ColorTextureFormat]
//   - [GTReplayMTLFXTemporalDenoisedScaler.DepthTextureFormat]
//   - [GTReplayMTLFXTemporalDenoisedScaler.MotionTextureFormat]
//   - [GTReplayMTLFXTemporalDenoisedScaler.DiffuseAlbedoTextureFormat]
//   - [GTReplayMTLFXTemporalDenoisedScaler.SpecularAlbedoTextureFormat]
//   - [GTReplayMTLFXTemporalDenoisedScaler.NormalTextureFormat]
//   - [GTReplayMTLFXTemporalDenoisedScaler.RoughnessTextureFormat]
//   - [GTReplayMTLFXTemporalDenoisedScaler.SpecularHitDistanceTextureFormat]
//   - [GTReplayMTLFXTemporalDenoisedScaler.DenoiseStrengthMaskTextureFormat]
//   - [GTReplayMTLFXTemporalDenoisedScaler.TransparencyOverlayTextureFormat]
//   - [GTReplayMTLFXTemporalDenoisedScaler.ReactiveMaskTextureFormat]
//   - [GTReplayMTLFXTemporalDenoisedScaler.OutputTextureFormat]
//   - [GTReplayMTLFXTemporalDenoisedScaler.InputWidth]
//   - [GTReplayMTLFXTemporalDenoisedScaler.InputHeight]
//   - [GTReplayMTLFXTemporalDenoisedScaler.OutputWidth]
//   - [GTReplayMTLFXTemporalDenoisedScaler.OutputHeight]
//   - [GTReplayMTLFXTemporalDenoisedScaler.InputContentMinScale]
//   - [GTReplayMTLFXTemporalDenoisedScaler.InputContentMaxScale]
//   - [GTReplayMTLFXTemporalDenoisedScaler.WorldToViewMatrix]
//   - [GTReplayMTLFXTemporalDenoisedScaler.SetWorldToViewMatrix]
//   - [GTReplayMTLFXTemporalDenoisedScaler.ViewToClipMatrix]
//   - [GTReplayMTLFXTemporalDenoisedScaler.SetViewToClipMatrix]
//   - [GTReplayMTLFXTemporalDenoisedScaler.Fence]
//   - [GTReplayMTLFXTemporalDenoisedScaler.SetFence]
//   - [GTReplayMTLFXTemporalDenoisedScaler.Hash]
//   - [GTReplayMTLFXTemporalDenoisedScaler.Superclass]
//   - [GTReplayMTLFXTemporalDenoisedScaler.Description]
//   - [GTReplayMTLFXTemporalDenoisedScaler.DebugDescription]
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
//   - [IGTReplayMTLFXTemporalDenoisedScaler.EncodeToCommandQueue]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.IsDepthReversed]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.EncodeToCommandBuffer]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.InitWithDeviceDescriptor]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.DebugTexture]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.SetDebugTexture]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.Reset]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.SetReset]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.InputContentWidth]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.SetInputContentWidth]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.InputContentHeight]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.SetInputContentHeight]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.DilatedMotionVectors]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.ColorTextureUsage]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.DepthTextureUsage]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.MotionTextureUsage]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.ReactiveTextureUsage]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.DiffuseAlbedoTextureUsage]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.SpecularAlbedoTextureUsage]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.NormalTextureUsage]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.RoughnessTextureUsage]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.SpecularHitDistanceTextureUsage]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.DenoiseStrengthMaskTextureUsage]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.TransparencyOverlayTextureUsage]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.OutputTextureUsage]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.ColorTexture]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.SetColorTexture]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.DepthTexture]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.SetDepthTexture]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.MotionTexture]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.SetMotionTexture]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.DiffuseAlbedoTexture]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.SetDiffuseAlbedoTexture]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.SpecularAlbedoTexture]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.SetSpecularAlbedoTexture]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.NormalTexture]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.SetNormalTexture]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.RoughnessTexture]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.SetRoughnessTexture]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.SpecularHitDistanceTexture]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.SetSpecularHitDistanceTexture]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.DenoiseStrengthMaskTexture]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.SetDenoiseStrengthMaskTexture]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.TransparencyOverlayTexture]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.SetTransparencyOverlayTexture]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.OutputTexture]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.SetOutputTexture]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.ExposureTexture]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.SetExposureTexture]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.PreExposure]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.SetPreExposure]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.ReactiveMaskTexture]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.SetReactiveMaskTexture]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.JitterOffsetX]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.SetJitterOffsetX]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.JitterOffsetY]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.SetJitterOffsetY]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.MotionVectorScaleX]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.SetMotionVectorScaleX]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.MotionVectorScaleY]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.SetMotionVectorScaleY]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.ShouldResetHistory]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.SetShouldResetHistory]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.DepthReversed]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.SetDepthReversed]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.ColorTextureFormat]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.DepthTextureFormat]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.MotionTextureFormat]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.DiffuseAlbedoTextureFormat]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.SpecularAlbedoTextureFormat]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.NormalTextureFormat]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.RoughnessTextureFormat]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.SpecularHitDistanceTextureFormat]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.DenoiseStrengthMaskTextureFormat]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.TransparencyOverlayTextureFormat]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.ReactiveMaskTextureFormat]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.OutputTextureFormat]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.InputWidth]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.InputHeight]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.OutputWidth]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.OutputHeight]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.InputContentMinScale]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.InputContentMaxScale]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.WorldToViewMatrix]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.SetWorldToViewMatrix]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.ViewToClipMatrix]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.SetViewToClipMatrix]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.Fence]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.SetFence]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.Hash]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.Superclass]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.Description]
//   - [IGTReplayMTLFXTemporalDenoisedScaler.DebugDescription]
type IGTReplayMTLFXTemporalDenoisedScaler interface {
	IGTReplayWrapperBase

	// Topic: Methods

	EncodeToCommandQueue(queue objectivec.IObject)
	IsDepthReversed() bool
	EncodeToCommandBuffer(buffer objectivec.IObject)
	InitWithDeviceDescriptor(device objectivec.IObject, descriptor objectivec.IObject) GTReplayMTLFXTemporalDenoisedScaler
	DebugTexture() unsafe.Pointer
	SetDebugTexture(value unsafe.Pointer)
	Reset() bool
	SetReset(value bool)
	InputContentWidth() uint64
	SetInputContentWidth(value uint64)
	InputContentHeight() uint64
	SetInputContentHeight(value uint64)
	DilatedMotionVectors() unsafe.Pointer
	ColorTextureUsage() uint64
	DepthTextureUsage() uint64
	MotionTextureUsage() uint64
	ReactiveTextureUsage() uint64
	DiffuseAlbedoTextureUsage() uint64
	SpecularAlbedoTextureUsage() uint64
	NormalTextureUsage() uint64
	RoughnessTextureUsage() uint64
	SpecularHitDistanceTextureUsage() uint64
	DenoiseStrengthMaskTextureUsage() uint64
	TransparencyOverlayTextureUsage() uint64
	OutputTextureUsage() uint64
	ColorTexture() unsafe.Pointer
	SetColorTexture(value unsafe.Pointer)
	DepthTexture() unsafe.Pointer
	SetDepthTexture(value unsafe.Pointer)
	MotionTexture() unsafe.Pointer
	SetMotionTexture(value unsafe.Pointer)
	DiffuseAlbedoTexture() unsafe.Pointer
	SetDiffuseAlbedoTexture(value unsafe.Pointer)
	SpecularAlbedoTexture() unsafe.Pointer
	SetSpecularAlbedoTexture(value unsafe.Pointer)
	NormalTexture() unsafe.Pointer
	SetNormalTexture(value unsafe.Pointer)
	RoughnessTexture() unsafe.Pointer
	SetRoughnessTexture(value unsafe.Pointer)
	SpecularHitDistanceTexture() unsafe.Pointer
	SetSpecularHitDistanceTexture(value unsafe.Pointer)
	DenoiseStrengthMaskTexture() unsafe.Pointer
	SetDenoiseStrengthMaskTexture(value unsafe.Pointer)
	TransparencyOverlayTexture() unsafe.Pointer
	SetTransparencyOverlayTexture(value unsafe.Pointer)
	OutputTexture() unsafe.Pointer
	SetOutputTexture(value unsafe.Pointer)
	ExposureTexture() unsafe.Pointer
	SetExposureTexture(value unsafe.Pointer)
	PreExposure() float32
	SetPreExposure(value float32)
	ReactiveMaskTexture() unsafe.Pointer
	SetReactiveMaskTexture(value unsafe.Pointer)
	JitterOffsetX() float32
	SetJitterOffsetX(value float32)
	JitterOffsetY() float32
	SetJitterOffsetY(value float32)
	MotionVectorScaleX() float32
	SetMotionVectorScaleX(value float32)
	MotionVectorScaleY() float32
	SetMotionVectorScaleY(value float32)
	ShouldResetHistory() bool
	SetShouldResetHistory(value bool)
	DepthReversed() bool
	SetDepthReversed(value bool)
	ColorTextureFormat() uint64
	DepthTextureFormat() uint64
	MotionTextureFormat() uint64
	DiffuseAlbedoTextureFormat() uint64
	SpecularAlbedoTextureFormat() uint64
	NormalTextureFormat() uint64
	RoughnessTextureFormat() uint64
	SpecularHitDistanceTextureFormat() uint64
	DenoiseStrengthMaskTextureFormat() uint64
	TransparencyOverlayTextureFormat() uint64
	ReactiveMaskTextureFormat() uint64
	OutputTextureFormat() uint64
	InputWidth() uint64
	InputHeight() uint64
	OutputWidth() uint64
	OutputHeight() uint64
	InputContentMinScale() float32
	InputContentMaxScale() float32
	WorldToViewMatrix() unsafe.Pointer
	SetWorldToViewMatrix(value unsafe.Pointer)
	ViewToClipMatrix() unsafe.Pointer
	SetViewToClipMatrix(value unsafe.Pointer)
	Fence() unsafe.Pointer
	SetFence(value unsafe.Pointer)
	Hash() uint64
	Superclass() objectivec.Class
	Description() string
	DebugDescription() string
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
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDevice:descriptor:"), device, descriptor)
	return GTReplayMTLFXTemporalDenoisedScalerFromID(rv)
}

func (g GTReplayMTLFXTemporalDenoisedScaler) EncodeToCommandQueue(queue objectivec.IObject) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("encodeToCommandQueue:"), queue)
}
func (g GTReplayMTLFXTemporalDenoisedScaler) IsDepthReversed() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("isDepthReversed"))
	return rv
}
func (g GTReplayMTLFXTemporalDenoisedScaler) EncodeToCommandBuffer(buffer objectivec.IObject) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("encodeToCommandBuffer:"), buffer)
}
func (g GTReplayMTLFXTemporalDenoisedScaler) InitWithDeviceDescriptor(device objectivec.IObject, descriptor objectivec.IObject) GTReplayMTLFXTemporalDenoisedScaler {
	rv := objc.SendIfResponds[GTReplayMTLFXTemporalDenoisedScaler](g.ID, objc.Sel("initWithDevice:descriptor:"), device, descriptor)
	return rv
}

func (_GTReplayMTLFXTemporalDenoisedScalerClass GTReplayMTLFXTemporalDenoisedScalerClass) WrapperWithDeviceDescriptor(device objectivec.IObject, descriptor objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_GTReplayMTLFXTemporalDenoisedScalerClass.class), objc.Sel("wrapperWithDevice:descriptor:"), device, descriptor)
	return objectivec.Object{ID: rv}
}

func (g GTReplayMTLFXTemporalDenoisedScaler) DebugTexture() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("debugTexture"))
	return rv
}
func (g GTReplayMTLFXTemporalDenoisedScaler) SetDebugTexture(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setDebugTexture:"), value)
}
func (g GTReplayMTLFXTemporalDenoisedScaler) Reset() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("reset"))
	return rv
}
func (g GTReplayMTLFXTemporalDenoisedScaler) SetReset(value bool) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setReset:"), value)
}
func (g GTReplayMTLFXTemporalDenoisedScaler) InputContentWidth() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("inputContentWidth"))
	return rv
}
func (g GTReplayMTLFXTemporalDenoisedScaler) SetInputContentWidth(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setInputContentWidth:"), value)
}
func (g GTReplayMTLFXTemporalDenoisedScaler) InputContentHeight() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("inputContentHeight"))
	return rv
}
func (g GTReplayMTLFXTemporalDenoisedScaler) SetInputContentHeight(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setInputContentHeight:"), value)
}
func (g GTReplayMTLFXTemporalDenoisedScaler) DilatedMotionVectors() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("dilatedMotionVectors"))
	return rv
}
func (g GTReplayMTLFXTemporalDenoisedScaler) ColorTextureUsage() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("colorTextureUsage"))
	return rv
}
func (g GTReplayMTLFXTemporalDenoisedScaler) DepthTextureUsage() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("depthTextureUsage"))
	return rv
}
func (g GTReplayMTLFXTemporalDenoisedScaler) MotionTextureUsage() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("motionTextureUsage"))
	return rv
}
func (g GTReplayMTLFXTemporalDenoisedScaler) ReactiveTextureUsage() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("reactiveTextureUsage"))
	return rv
}
func (g GTReplayMTLFXTemporalDenoisedScaler) DiffuseAlbedoTextureUsage() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("diffuseAlbedoTextureUsage"))
	return rv
}
func (g GTReplayMTLFXTemporalDenoisedScaler) SpecularAlbedoTextureUsage() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("specularAlbedoTextureUsage"))
	return rv
}
func (g GTReplayMTLFXTemporalDenoisedScaler) NormalTextureUsage() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("normalTextureUsage"))
	return rv
}
func (g GTReplayMTLFXTemporalDenoisedScaler) RoughnessTextureUsage() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("roughnessTextureUsage"))
	return rv
}
func (g GTReplayMTLFXTemporalDenoisedScaler) SpecularHitDistanceTextureUsage() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("specularHitDistanceTextureUsage"))
	return rv
}
func (g GTReplayMTLFXTemporalDenoisedScaler) DenoiseStrengthMaskTextureUsage() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("denoiseStrengthMaskTextureUsage"))
	return rv
}
func (g GTReplayMTLFXTemporalDenoisedScaler) TransparencyOverlayTextureUsage() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("transparencyOverlayTextureUsage"))
	return rv
}
func (g GTReplayMTLFXTemporalDenoisedScaler) OutputTextureUsage() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("outputTextureUsage"))
	return rv
}
func (g GTReplayMTLFXTemporalDenoisedScaler) ColorTexture() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("colorTexture"))
	return rv
}
func (g GTReplayMTLFXTemporalDenoisedScaler) SetColorTexture(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setColorTexture:"), value)
}
func (g GTReplayMTLFXTemporalDenoisedScaler) DepthTexture() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("depthTexture"))
	return rv
}
func (g GTReplayMTLFXTemporalDenoisedScaler) SetDepthTexture(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setDepthTexture:"), value)
}
func (g GTReplayMTLFXTemporalDenoisedScaler) MotionTexture() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("motionTexture"))
	return rv
}
func (g GTReplayMTLFXTemporalDenoisedScaler) SetMotionTexture(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setMotionTexture:"), value)
}
func (g GTReplayMTLFXTemporalDenoisedScaler) DiffuseAlbedoTexture() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("diffuseAlbedoTexture"))
	return rv
}
func (g GTReplayMTLFXTemporalDenoisedScaler) SetDiffuseAlbedoTexture(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setDiffuseAlbedoTexture:"), value)
}
func (g GTReplayMTLFXTemporalDenoisedScaler) SpecularAlbedoTexture() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("specularAlbedoTexture"))
	return rv
}
func (g GTReplayMTLFXTemporalDenoisedScaler) SetSpecularAlbedoTexture(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setSpecularAlbedoTexture:"), value)
}
func (g GTReplayMTLFXTemporalDenoisedScaler) NormalTexture() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("normalTexture"))
	return rv
}
func (g GTReplayMTLFXTemporalDenoisedScaler) SetNormalTexture(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setNormalTexture:"), value)
}
func (g GTReplayMTLFXTemporalDenoisedScaler) RoughnessTexture() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("roughnessTexture"))
	return rv
}
func (g GTReplayMTLFXTemporalDenoisedScaler) SetRoughnessTexture(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setRoughnessTexture:"), value)
}
func (g GTReplayMTLFXTemporalDenoisedScaler) SpecularHitDistanceTexture() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("specularHitDistanceTexture"))
	return rv
}
func (g GTReplayMTLFXTemporalDenoisedScaler) SetSpecularHitDistanceTexture(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setSpecularHitDistanceTexture:"), value)
}
func (g GTReplayMTLFXTemporalDenoisedScaler) DenoiseStrengthMaskTexture() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("denoiseStrengthMaskTexture"))
	return rv
}
func (g GTReplayMTLFXTemporalDenoisedScaler) SetDenoiseStrengthMaskTexture(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setDenoiseStrengthMaskTexture:"), value)
}
func (g GTReplayMTLFXTemporalDenoisedScaler) TransparencyOverlayTexture() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("transparencyOverlayTexture"))
	return rv
}
func (g GTReplayMTLFXTemporalDenoisedScaler) SetTransparencyOverlayTexture(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setTransparencyOverlayTexture:"), value)
}
func (g GTReplayMTLFXTemporalDenoisedScaler) OutputTexture() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("outputTexture"))
	return rv
}
func (g GTReplayMTLFXTemporalDenoisedScaler) SetOutputTexture(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setOutputTexture:"), value)
}
func (g GTReplayMTLFXTemporalDenoisedScaler) ExposureTexture() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("exposureTexture"))
	return rv
}
func (g GTReplayMTLFXTemporalDenoisedScaler) SetExposureTexture(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setExposureTexture:"), value)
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
func (g GTReplayMTLFXTemporalDenoisedScaler) ShouldResetHistory() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("shouldResetHistory"))
	return rv
}
func (g GTReplayMTLFXTemporalDenoisedScaler) SetShouldResetHistory(value bool) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setShouldResetHistory:"), value)
}
func (g GTReplayMTLFXTemporalDenoisedScaler) DepthReversed() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("depthReversed"))
	return rv
}
func (g GTReplayMTLFXTemporalDenoisedScaler) SetDepthReversed(value bool) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setDepthReversed:"), value)
}
func (g GTReplayMTLFXTemporalDenoisedScaler) ColorTextureFormat() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("colorTextureFormat"))
	return rv
}
func (g GTReplayMTLFXTemporalDenoisedScaler) DepthTextureFormat() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("depthTextureFormat"))
	return rv
}
func (g GTReplayMTLFXTemporalDenoisedScaler) MotionTextureFormat() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("motionTextureFormat"))
	return rv
}
func (g GTReplayMTLFXTemporalDenoisedScaler) DiffuseAlbedoTextureFormat() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("diffuseAlbedoTextureFormat"))
	return rv
}
func (g GTReplayMTLFXTemporalDenoisedScaler) SpecularAlbedoTextureFormat() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("specularAlbedoTextureFormat"))
	return rv
}
func (g GTReplayMTLFXTemporalDenoisedScaler) NormalTextureFormat() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("normalTextureFormat"))
	return rv
}
func (g GTReplayMTLFXTemporalDenoisedScaler) RoughnessTextureFormat() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("roughnessTextureFormat"))
	return rv
}
func (g GTReplayMTLFXTemporalDenoisedScaler) SpecularHitDistanceTextureFormat() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("specularHitDistanceTextureFormat"))
	return rv
}
func (g GTReplayMTLFXTemporalDenoisedScaler) DenoiseStrengthMaskTextureFormat() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("denoiseStrengthMaskTextureFormat"))
	return rv
}
func (g GTReplayMTLFXTemporalDenoisedScaler) TransparencyOverlayTextureFormat() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("transparencyOverlayTextureFormat"))
	return rv
}
func (g GTReplayMTLFXTemporalDenoisedScaler) ReactiveMaskTextureFormat() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("reactiveMaskTextureFormat"))
	return rv
}
func (g GTReplayMTLFXTemporalDenoisedScaler) OutputTextureFormat() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("outputTextureFormat"))
	return rv
}
func (g GTReplayMTLFXTemporalDenoisedScaler) InputWidth() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("inputWidth"))
	return rv
}
func (g GTReplayMTLFXTemporalDenoisedScaler) InputHeight() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("inputHeight"))
	return rv
}
func (g GTReplayMTLFXTemporalDenoisedScaler) OutputWidth() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("outputWidth"))
	return rv
}
func (g GTReplayMTLFXTemporalDenoisedScaler) OutputHeight() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("outputHeight"))
	return rv
}
func (g GTReplayMTLFXTemporalDenoisedScaler) InputContentMinScale() float32 {
	rv := objc.SendIfResponds[float32](g.ID, objc.Sel("inputContentMinScale"))
	return rv
}
func (g GTReplayMTLFXTemporalDenoisedScaler) InputContentMaxScale() float32 {
	rv := objc.SendIfResponds[float32](g.ID, objc.Sel("inputContentMaxScale"))
	return rv
}
func (g GTReplayMTLFXTemporalDenoisedScaler) WorldToViewMatrix() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("worldToViewMatrix"))
	return rv
}
func (g GTReplayMTLFXTemporalDenoisedScaler) SetWorldToViewMatrix(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setWorldToViewMatrix:"), value)
}
func (g GTReplayMTLFXTemporalDenoisedScaler) ViewToClipMatrix() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("viewToClipMatrix"))
	return rv
}
func (g GTReplayMTLFXTemporalDenoisedScaler) SetViewToClipMatrix(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setViewToClipMatrix:"), value)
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
func (g GTReplayMTLFXTemporalDenoisedScaler) Superclass() objectivec.Class {
	rv := objc.SendIfResponds[objectivec.Class](g.ID, objc.Sel("superclass"))
	return objectivec.Class(rv)
}
func (g GTReplayMTLFXTemporalDenoisedScaler) Description() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTReplayMTLFXTemporalDenoisedScaler) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
