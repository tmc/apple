// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [CaptureMTL4FXTemporalDenoisedScaler] class.
var (
	_CaptureMTL4FXTemporalDenoisedScalerClass     CaptureMTL4FXTemporalDenoisedScalerClass
	_CaptureMTL4FXTemporalDenoisedScalerClassOnce sync.Once
)

func getCaptureMTL4FXTemporalDenoisedScalerClass() CaptureMTL4FXTemporalDenoisedScalerClass {
	_CaptureMTL4FXTemporalDenoisedScalerClassOnce.Do(func() {
		_CaptureMTL4FXTemporalDenoisedScalerClass = CaptureMTL4FXTemporalDenoisedScalerClass{class: objc.GetClass("CaptureMTL4FXTemporalDenoisedScaler")}
	})
	return _CaptureMTL4FXTemporalDenoisedScalerClass
}

// GetCaptureMTL4FXTemporalDenoisedScalerClass returns the class object for CaptureMTL4FXTemporalDenoisedScaler.
func GetCaptureMTL4FXTemporalDenoisedScalerClass() CaptureMTL4FXTemporalDenoisedScalerClass {
	return getCaptureMTL4FXTemporalDenoisedScalerClass()
}

type CaptureMTL4FXTemporalDenoisedScalerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc CaptureMTL4FXTemporalDenoisedScalerClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc CaptureMTL4FXTemporalDenoisedScalerClass) Alloc() CaptureMTL4FXTemporalDenoisedScaler {
	rv := objc.SendIfResponds[CaptureMTL4FXTemporalDenoisedScaler](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [CaptureMTL4FXTemporalDenoisedScaler.GetBaseObject]
//   - [CaptureMTL4FXTemporalDenoisedScaler.ColorTexture]
//   - [CaptureMTL4FXTemporalDenoisedScaler.SetColorTexture]
//   - [CaptureMTL4FXTemporalDenoisedScaler.ColorTextureBarrierStages]
//   - [CaptureMTL4FXTemporalDenoisedScaler.ColorTextureFormat]
//   - [CaptureMTL4FXTemporalDenoisedScaler.ColorTextureUsage]
//   - [CaptureMTL4FXTemporalDenoisedScaler.DebugTexture]
//   - [CaptureMTL4FXTemporalDenoisedScaler.DenoiseStrengthMaskTexture]
//   - [CaptureMTL4FXTemporalDenoisedScaler.SetDenoiseStrengthMaskTexture]
//   - [CaptureMTL4FXTemporalDenoisedScaler.DenoiseStrengthMaskTextureFormat]
//   - [CaptureMTL4FXTemporalDenoisedScaler.DenoiseStrengthMaskTextureUsage]
//   - [CaptureMTL4FXTemporalDenoisedScaler.DepthTexture]
//   - [CaptureMTL4FXTemporalDenoisedScaler.SetDepthTexture]
//   - [CaptureMTL4FXTemporalDenoisedScaler.DepthTextureFormat]
//   - [CaptureMTL4FXTemporalDenoisedScaler.DepthTextureUsage]
//   - [CaptureMTL4FXTemporalDenoisedScaler.DiffuseAlbedoTexture]
//   - [CaptureMTL4FXTemporalDenoisedScaler.SetDiffuseAlbedoTexture]
//   - [CaptureMTL4FXTemporalDenoisedScaler.DiffuseAlbedoTextureFormat]
//   - [CaptureMTL4FXTemporalDenoisedScaler.DiffuseAlbedoTextureUsage]
//   - [CaptureMTL4FXTemporalDenoisedScaler.DilatedMotionVectors]
//   - [CaptureMTL4FXTemporalDenoisedScaler.EncodeToCommandBuffer]
//   - [CaptureMTL4FXTemporalDenoisedScaler.ExposureTexture]
//   - [CaptureMTL4FXTemporalDenoisedScaler.SetExposureTexture]
//   - [CaptureMTL4FXTemporalDenoisedScaler.Fence]
//   - [CaptureMTL4FXTemporalDenoisedScaler.SetFence]
//   - [CaptureMTL4FXTemporalDenoisedScaler.InputContentHeight]
//   - [CaptureMTL4FXTemporalDenoisedScaler.InputContentMaxScale]
//   - [CaptureMTL4FXTemporalDenoisedScaler.InputContentMinScale]
//   - [CaptureMTL4FXTemporalDenoisedScaler.InputContentWidth]
//   - [CaptureMTL4FXTemporalDenoisedScaler.InputHeight]
//   - [CaptureMTL4FXTemporalDenoisedScaler.InputWidth]
//   - [CaptureMTL4FXTemporalDenoisedScaler.JitterOffsetX]
//   - [CaptureMTL4FXTemporalDenoisedScaler.SetJitterOffsetX]
//   - [CaptureMTL4FXTemporalDenoisedScaler.JitterOffsetY]
//   - [CaptureMTL4FXTemporalDenoisedScaler.SetJitterOffsetY]
//   - [CaptureMTL4FXTemporalDenoisedScaler.MotionTexture]
//   - [CaptureMTL4FXTemporalDenoisedScaler.SetMotionTexture]
//   - [CaptureMTL4FXTemporalDenoisedScaler.MotionTextureFormat]
//   - [CaptureMTL4FXTemporalDenoisedScaler.MotionTextureUsage]
//   - [CaptureMTL4FXTemporalDenoisedScaler.MotionVectorScaleX]
//   - [CaptureMTL4FXTemporalDenoisedScaler.SetMotionVectorScaleX]
//   - [CaptureMTL4FXTemporalDenoisedScaler.MotionVectorScaleY]
//   - [CaptureMTL4FXTemporalDenoisedScaler.SetMotionVectorScaleY]
//   - [CaptureMTL4FXTemporalDenoisedScaler.NormalTexture]
//   - [CaptureMTL4FXTemporalDenoisedScaler.SetNormalTexture]
//   - [CaptureMTL4FXTemporalDenoisedScaler.NormalTextureFormat]
//   - [CaptureMTL4FXTemporalDenoisedScaler.NormalTextureUsage]
//   - [CaptureMTL4FXTemporalDenoisedScaler.OriginalObject]
//   - [CaptureMTL4FXTemporalDenoisedScaler.OutputHeight]
//   - [CaptureMTL4FXTemporalDenoisedScaler.OutputTexture]
//   - [CaptureMTL4FXTemporalDenoisedScaler.SetOutputTexture]
//   - [CaptureMTL4FXTemporalDenoisedScaler.OutputTextureBarrierStages]
//   - [CaptureMTL4FXTemporalDenoisedScaler.OutputTextureFormat]
//   - [CaptureMTL4FXTemporalDenoisedScaler.OutputTextureUsage]
//   - [CaptureMTL4FXTemporalDenoisedScaler.OutputWidth]
//   - [CaptureMTL4FXTemporalDenoisedScaler.PreExposure]
//   - [CaptureMTL4FXTemporalDenoisedScaler.SetPreExposure]
//   - [CaptureMTL4FXTemporalDenoisedScaler.ReactiveMaskTexture]
//   - [CaptureMTL4FXTemporalDenoisedScaler.SetReactiveMaskTexture]
//   - [CaptureMTL4FXTemporalDenoisedScaler.ReactiveMaskTextureFormat]
//   - [CaptureMTL4FXTemporalDenoisedScaler.ReactiveMaskTextureUsage]
//   - [CaptureMTL4FXTemporalDenoisedScaler.ReactiveTextureUsage]
//   - [CaptureMTL4FXTemporalDenoisedScaler.Reset]
//   - [CaptureMTL4FXTemporalDenoisedScaler.RoughnessTexture]
//   - [CaptureMTL4FXTemporalDenoisedScaler.SetRoughnessTexture]
//   - [CaptureMTL4FXTemporalDenoisedScaler.RoughnessTextureFormat]
//   - [CaptureMTL4FXTemporalDenoisedScaler.RoughnessTextureUsage]
//   - [CaptureMTL4FXTemporalDenoisedScaler.SetColorTextureBarrierStages]
//   - [CaptureMTL4FXTemporalDenoisedScaler.SetDebugTexture]
//   - [CaptureMTL4FXTemporalDenoisedScaler.SetInputContentHeight]
//   - [CaptureMTL4FXTemporalDenoisedScaler.SetInputContentWidth]
//   - [CaptureMTL4FXTemporalDenoisedScaler.ShouldResetHistory]
//   - [CaptureMTL4FXTemporalDenoisedScaler.SetShouldResetHistory]
//   - [CaptureMTL4FXTemporalDenoisedScaler.SpecularAlbedoTexture]
//   - [CaptureMTL4FXTemporalDenoisedScaler.SetSpecularAlbedoTexture]
//   - [CaptureMTL4FXTemporalDenoisedScaler.SpecularAlbedoTextureFormat]
//   - [CaptureMTL4FXTemporalDenoisedScaler.SpecularAlbedoTextureUsage]
//   - [CaptureMTL4FXTemporalDenoisedScaler.SpecularHitDistanceTexture]
//   - [CaptureMTL4FXTemporalDenoisedScaler.SetSpecularHitDistanceTexture]
//   - [CaptureMTL4FXTemporalDenoisedScaler.SpecularHitDistanceTextureFormat]
//   - [CaptureMTL4FXTemporalDenoisedScaler.SpecularHitDistanceTextureUsage]
//   - [CaptureMTL4FXTemporalDenoisedScaler.StreamReference]
//   - [CaptureMTL4FXTemporalDenoisedScaler.Touch]
//   - [CaptureMTL4FXTemporalDenoisedScaler.TraceContext]
//   - [CaptureMTL4FXTemporalDenoisedScaler.TraceStream]
//   - [CaptureMTL4FXTemporalDenoisedScaler.TransparencyOverlayTexture]
//   - [CaptureMTL4FXTemporalDenoisedScaler.SetTransparencyOverlayTexture]
//   - [CaptureMTL4FXTemporalDenoisedScaler.TransparencyOverlayTextureFormat]
//   - [CaptureMTL4FXTemporalDenoisedScaler.TransparencyOverlayTextureUsage]
//   - [CaptureMTL4FXTemporalDenoisedScaler.InitWithBaseObjectCaptureDeviceCaptureCompiler]
//   - [CaptureMTL4FXTemporalDenoisedScaler.DebugDescription]
//   - [CaptureMTL4FXTemporalDenoisedScaler.IsDepthReversed]
//   - [CaptureMTL4FXTemporalDenoisedScaler.SetDepthReversed]
//   - [CaptureMTL4FXTemporalDenoisedScaler.Description]
//   - [CaptureMTL4FXTemporalDenoisedScaler.Hash]
//   - [CaptureMTL4FXTemporalDenoisedScaler.Superclass]
type CaptureMTL4FXTemporalDenoisedScaler struct {
	objectivec.Object
}

// CaptureMTL4FXTemporalDenoisedScalerFromID constructs a [CaptureMTL4FXTemporalDenoisedScaler] from an objc.ID.
func CaptureMTL4FXTemporalDenoisedScalerFromID(id objc.ID) CaptureMTL4FXTemporalDenoisedScaler {
	return CaptureMTL4FXTemporalDenoisedScaler{objectivec.Object{ID: id}}
}

// Ensure CaptureMTL4FXTemporalDenoisedScaler implements ICaptureMTL4FXTemporalDenoisedScaler.
var _ ICaptureMTL4FXTemporalDenoisedScaler = CaptureMTL4FXTemporalDenoisedScaler{}

// An interface definition for the [CaptureMTL4FXTemporalDenoisedScaler] class.
//
// # Methods
//
//   - [ICaptureMTL4FXTemporalDenoisedScaler.GetBaseObject]
//   - [ICaptureMTL4FXTemporalDenoisedScaler.ColorTexture]
//   - [ICaptureMTL4FXTemporalDenoisedScaler.SetColorTexture]
//   - [ICaptureMTL4FXTemporalDenoisedScaler.ColorTextureBarrierStages]
//   - [ICaptureMTL4FXTemporalDenoisedScaler.ColorTextureFormat]
//   - [ICaptureMTL4FXTemporalDenoisedScaler.ColorTextureUsage]
//   - [ICaptureMTL4FXTemporalDenoisedScaler.DebugTexture]
//   - [ICaptureMTL4FXTemporalDenoisedScaler.DenoiseStrengthMaskTexture]
//   - [ICaptureMTL4FXTemporalDenoisedScaler.SetDenoiseStrengthMaskTexture]
//   - [ICaptureMTL4FXTemporalDenoisedScaler.DenoiseStrengthMaskTextureFormat]
//   - [ICaptureMTL4FXTemporalDenoisedScaler.DenoiseStrengthMaskTextureUsage]
//   - [ICaptureMTL4FXTemporalDenoisedScaler.DepthTexture]
//   - [ICaptureMTL4FXTemporalDenoisedScaler.SetDepthTexture]
//   - [ICaptureMTL4FXTemporalDenoisedScaler.DepthTextureFormat]
//   - [ICaptureMTL4FXTemporalDenoisedScaler.DepthTextureUsage]
//   - [ICaptureMTL4FXTemporalDenoisedScaler.DiffuseAlbedoTexture]
//   - [ICaptureMTL4FXTemporalDenoisedScaler.SetDiffuseAlbedoTexture]
//   - [ICaptureMTL4FXTemporalDenoisedScaler.DiffuseAlbedoTextureFormat]
//   - [ICaptureMTL4FXTemporalDenoisedScaler.DiffuseAlbedoTextureUsage]
//   - [ICaptureMTL4FXTemporalDenoisedScaler.DilatedMotionVectors]
//   - [ICaptureMTL4FXTemporalDenoisedScaler.EncodeToCommandBuffer]
//   - [ICaptureMTL4FXTemporalDenoisedScaler.ExposureTexture]
//   - [ICaptureMTL4FXTemporalDenoisedScaler.SetExposureTexture]
//   - [ICaptureMTL4FXTemporalDenoisedScaler.Fence]
//   - [ICaptureMTL4FXTemporalDenoisedScaler.SetFence]
//   - [ICaptureMTL4FXTemporalDenoisedScaler.InputContentHeight]
//   - [ICaptureMTL4FXTemporalDenoisedScaler.InputContentMaxScale]
//   - [ICaptureMTL4FXTemporalDenoisedScaler.InputContentMinScale]
//   - [ICaptureMTL4FXTemporalDenoisedScaler.InputContentWidth]
//   - [ICaptureMTL4FXTemporalDenoisedScaler.InputHeight]
//   - [ICaptureMTL4FXTemporalDenoisedScaler.InputWidth]
//   - [ICaptureMTL4FXTemporalDenoisedScaler.JitterOffsetX]
//   - [ICaptureMTL4FXTemporalDenoisedScaler.SetJitterOffsetX]
//   - [ICaptureMTL4FXTemporalDenoisedScaler.JitterOffsetY]
//   - [ICaptureMTL4FXTemporalDenoisedScaler.SetJitterOffsetY]
//   - [ICaptureMTL4FXTemporalDenoisedScaler.MotionTexture]
//   - [ICaptureMTL4FXTemporalDenoisedScaler.SetMotionTexture]
//   - [ICaptureMTL4FXTemporalDenoisedScaler.MotionTextureFormat]
//   - [ICaptureMTL4FXTemporalDenoisedScaler.MotionTextureUsage]
//   - [ICaptureMTL4FXTemporalDenoisedScaler.MotionVectorScaleX]
//   - [ICaptureMTL4FXTemporalDenoisedScaler.SetMotionVectorScaleX]
//   - [ICaptureMTL4FXTemporalDenoisedScaler.MotionVectorScaleY]
//   - [ICaptureMTL4FXTemporalDenoisedScaler.SetMotionVectorScaleY]
//   - [ICaptureMTL4FXTemporalDenoisedScaler.NormalTexture]
//   - [ICaptureMTL4FXTemporalDenoisedScaler.SetNormalTexture]
//   - [ICaptureMTL4FXTemporalDenoisedScaler.NormalTextureFormat]
//   - [ICaptureMTL4FXTemporalDenoisedScaler.NormalTextureUsage]
//   - [ICaptureMTL4FXTemporalDenoisedScaler.OriginalObject]
//   - [ICaptureMTL4FXTemporalDenoisedScaler.OutputHeight]
//   - [ICaptureMTL4FXTemporalDenoisedScaler.OutputTexture]
//   - [ICaptureMTL4FXTemporalDenoisedScaler.SetOutputTexture]
//   - [ICaptureMTL4FXTemporalDenoisedScaler.OutputTextureBarrierStages]
//   - [ICaptureMTL4FXTemporalDenoisedScaler.OutputTextureFormat]
//   - [ICaptureMTL4FXTemporalDenoisedScaler.OutputTextureUsage]
//   - [ICaptureMTL4FXTemporalDenoisedScaler.OutputWidth]
//   - [ICaptureMTL4FXTemporalDenoisedScaler.PreExposure]
//   - [ICaptureMTL4FXTemporalDenoisedScaler.SetPreExposure]
//   - [ICaptureMTL4FXTemporalDenoisedScaler.ReactiveMaskTexture]
//   - [ICaptureMTL4FXTemporalDenoisedScaler.SetReactiveMaskTexture]
//   - [ICaptureMTL4FXTemporalDenoisedScaler.ReactiveMaskTextureFormat]
//   - [ICaptureMTL4FXTemporalDenoisedScaler.ReactiveMaskTextureUsage]
//   - [ICaptureMTL4FXTemporalDenoisedScaler.ReactiveTextureUsage]
//   - [ICaptureMTL4FXTemporalDenoisedScaler.Reset]
//   - [ICaptureMTL4FXTemporalDenoisedScaler.RoughnessTexture]
//   - [ICaptureMTL4FXTemporalDenoisedScaler.SetRoughnessTexture]
//   - [ICaptureMTL4FXTemporalDenoisedScaler.RoughnessTextureFormat]
//   - [ICaptureMTL4FXTemporalDenoisedScaler.RoughnessTextureUsage]
//   - [ICaptureMTL4FXTemporalDenoisedScaler.SetColorTextureBarrierStages]
//   - [ICaptureMTL4FXTemporalDenoisedScaler.SetDebugTexture]
//   - [ICaptureMTL4FXTemporalDenoisedScaler.SetInputContentHeight]
//   - [ICaptureMTL4FXTemporalDenoisedScaler.SetInputContentWidth]
//   - [ICaptureMTL4FXTemporalDenoisedScaler.ShouldResetHistory]
//   - [ICaptureMTL4FXTemporalDenoisedScaler.SetShouldResetHistory]
//   - [ICaptureMTL4FXTemporalDenoisedScaler.SpecularAlbedoTexture]
//   - [ICaptureMTL4FXTemporalDenoisedScaler.SetSpecularAlbedoTexture]
//   - [ICaptureMTL4FXTemporalDenoisedScaler.SpecularAlbedoTextureFormat]
//   - [ICaptureMTL4FXTemporalDenoisedScaler.SpecularAlbedoTextureUsage]
//   - [ICaptureMTL4FXTemporalDenoisedScaler.SpecularHitDistanceTexture]
//   - [ICaptureMTL4FXTemporalDenoisedScaler.SetSpecularHitDistanceTexture]
//   - [ICaptureMTL4FXTemporalDenoisedScaler.SpecularHitDistanceTextureFormat]
//   - [ICaptureMTL4FXTemporalDenoisedScaler.SpecularHitDistanceTextureUsage]
//   - [ICaptureMTL4FXTemporalDenoisedScaler.StreamReference]
//   - [ICaptureMTL4FXTemporalDenoisedScaler.Touch]
//   - [ICaptureMTL4FXTemporalDenoisedScaler.TraceContext]
//   - [ICaptureMTL4FXTemporalDenoisedScaler.TraceStream]
//   - [ICaptureMTL4FXTemporalDenoisedScaler.TransparencyOverlayTexture]
//   - [ICaptureMTL4FXTemporalDenoisedScaler.SetTransparencyOverlayTexture]
//   - [ICaptureMTL4FXTemporalDenoisedScaler.TransparencyOverlayTextureFormat]
//   - [ICaptureMTL4FXTemporalDenoisedScaler.TransparencyOverlayTextureUsage]
//   - [ICaptureMTL4FXTemporalDenoisedScaler.InitWithBaseObjectCaptureDeviceCaptureCompiler]
//   - [ICaptureMTL4FXTemporalDenoisedScaler.DebugDescription]
//   - [ICaptureMTL4FXTemporalDenoisedScaler.IsDepthReversed]
//   - [ICaptureMTL4FXTemporalDenoisedScaler.SetDepthReversed]
//   - [ICaptureMTL4FXTemporalDenoisedScaler.Description]
//   - [ICaptureMTL4FXTemporalDenoisedScaler.Hash]
//   - [ICaptureMTL4FXTemporalDenoisedScaler.Superclass]
type ICaptureMTL4FXTemporalDenoisedScaler interface {
	objectivec.IObject

	// Topic: Methods

	GetBaseObject() unsafe.Pointer
	ColorTexture() unsafe.Pointer
	SetColorTexture(value unsafe.Pointer)
	ColorTextureBarrierStages() uint64
	ColorTextureFormat() uint64
	ColorTextureUsage() uint64
	DebugTexture() objectivec.IObject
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
	DilatedMotionVectors() objectivec.IObject
	EncodeToCommandBuffer(buffer objectivec.IObject)
	ExposureTexture() unsafe.Pointer
	SetExposureTexture(value unsafe.Pointer)
	Fence() unsafe.Pointer
	SetFence(value unsafe.Pointer)
	InputContentHeight() uint64
	InputContentMaxScale() float32
	InputContentMinScale() float32
	InputContentWidth() uint64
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
	OriginalObject() objectivec.IObject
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
	RoughnessTexture() unsafe.Pointer
	SetRoughnessTexture(value unsafe.Pointer)
	RoughnessTextureFormat() uint64
	RoughnessTextureUsage() uint64
	SetColorTextureBarrierStages(stages uint64)
	SetDebugTexture(texture objectivec.IObject)
	SetInputContentHeight(height uint64)
	SetInputContentWidth(width uint64)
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
	StreamReference() uint64
	Touch()
	TraceContext() GTTraceContextRef
	TraceStream() GTTraceStreamRef
	TransparencyOverlayTexture() unsafe.Pointer
	SetTransparencyOverlayTexture(value unsafe.Pointer)
	TransparencyOverlayTextureFormat() uint64
	TransparencyOverlayTextureUsage() uint64
	InitWithBaseObjectCaptureDeviceCaptureCompiler(object objectivec.IObject, device objectivec.IObject, compiler objectivec.IObject) CaptureMTL4FXTemporalDenoisedScaler
	DebugDescription() string
	IsDepthReversed() bool
	SetDepthReversed(value bool)
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (c CaptureMTL4FXTemporalDenoisedScaler) Init() CaptureMTL4FXTemporalDenoisedScaler {
	rv := objc.SendIfResponds[CaptureMTL4FXTemporalDenoisedScaler](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c CaptureMTL4FXTemporalDenoisedScaler) Autorelease() CaptureMTL4FXTemporalDenoisedScaler {
	rv := objc.SendIfResponds[CaptureMTL4FXTemporalDenoisedScaler](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewCaptureMTL4FXTemporalDenoisedScaler creates a new CaptureMTL4FXTemporalDenoisedScaler instance.
func NewCaptureMTL4FXTemporalDenoisedScaler() CaptureMTL4FXTemporalDenoisedScaler {
	class := getCaptureMTL4FXTemporalDenoisedScalerClass()
	rv := objc.SendIfResponds[CaptureMTL4FXTemporalDenoisedScaler](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewCaptureMTL4FXTemporalDenoisedScalerWithBaseObjectCaptureDeviceCaptureCompiler(object objectivec.IObject, device objectivec.IObject, compiler objectivec.IObject) CaptureMTL4FXTemporalDenoisedScaler {
	instance := getCaptureMTL4FXTemporalDenoisedScalerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBaseObject:captureDevice:captureCompiler:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return CaptureMTL4FXTemporalDenoisedScaler{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBaseObject:captureDevice:captureCompiler:"), object, device, compiler)
	return CaptureMTL4FXTemporalDenoisedScalerFromID(rv)
}

func (c CaptureMTL4FXTemporalDenoisedScaler) ColorTextureBarrierStages() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("colorTextureBarrierStages"))
	return rv
}
func (c CaptureMTL4FXTemporalDenoisedScaler) DebugTexture() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("debugTexture"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTL4FXTemporalDenoisedScaler) DilatedMotionVectors() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("dilatedMotionVectors"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTL4FXTemporalDenoisedScaler) EncodeToCommandBuffer(buffer objectivec.IObject) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("encodeToCommandBuffer:"), buffer)
}
func (c CaptureMTL4FXTemporalDenoisedScaler) InputContentHeight() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("inputContentHeight"))
	return rv
}
func (c CaptureMTL4FXTemporalDenoisedScaler) InputContentWidth() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("inputContentWidth"))
	return rv
}
func (c CaptureMTL4FXTemporalDenoisedScaler) OriginalObject() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("originalObject"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTL4FXTemporalDenoisedScaler) OutputTextureBarrierStages() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("outputTextureBarrierStages"))
	return rv
}
func (c CaptureMTL4FXTemporalDenoisedScaler) Reset() bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("reset"))
	return rv
}
func (c CaptureMTL4FXTemporalDenoisedScaler) SetColorTextureBarrierStages(stages uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setColorTextureBarrierStages:"), stages)
}
func (c CaptureMTL4FXTemporalDenoisedScaler) SetDebugTexture(texture objectivec.IObject) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setDebugTexture:"), texture)
}
func (c CaptureMTL4FXTemporalDenoisedScaler) SetInputContentHeight(height uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setInputContentHeight:"), height)
}
func (c CaptureMTL4FXTemporalDenoisedScaler) SetInputContentWidth(width uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setInputContentWidth:"), width)
}
func (c CaptureMTL4FXTemporalDenoisedScaler) Touch() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("touch"))
}
func (c CaptureMTL4FXTemporalDenoisedScaler) InitWithBaseObjectCaptureDeviceCaptureCompiler(object objectivec.IObject, device objectivec.IObject, compiler objectivec.IObject) CaptureMTL4FXTemporalDenoisedScaler {
	rv := objc.SendIfResponds[CaptureMTL4FXTemporalDenoisedScaler](c.ID, objc.Sel("initWithBaseObject:captureDevice:captureCompiler:"), object, device, compiler)
	return rv
}

func (c CaptureMTL4FXTemporalDenoisedScaler) GetBaseObject() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("baseObject"))
	return rv
}
func (c CaptureMTL4FXTemporalDenoisedScaler) ColorTexture() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("colorTexture"))
	return rv
}
func (c CaptureMTL4FXTemporalDenoisedScaler) SetColorTexture(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setColorTexture:"), value)
}
func (c CaptureMTL4FXTemporalDenoisedScaler) ColorTextureFormat() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("colorTextureFormat"))
	return rv
}
func (c CaptureMTL4FXTemporalDenoisedScaler) ColorTextureUsage() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("colorTextureUsage"))
	return rv
}
func (c CaptureMTL4FXTemporalDenoisedScaler) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTL4FXTemporalDenoisedScaler) DenoiseStrengthMaskTexture() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("denoiseStrengthMaskTexture"))
	return rv
}
func (c CaptureMTL4FXTemporalDenoisedScaler) SetDenoiseStrengthMaskTexture(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setDenoiseStrengthMaskTexture:"), value)
}
func (c CaptureMTL4FXTemporalDenoisedScaler) DenoiseStrengthMaskTextureFormat() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("denoiseStrengthMaskTextureFormat"))
	return rv
}
func (c CaptureMTL4FXTemporalDenoisedScaler) DenoiseStrengthMaskTextureUsage() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("denoiseStrengthMaskTextureUsage"))
	return rv
}
func (c CaptureMTL4FXTemporalDenoisedScaler) IsDepthReversed() bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("isDepthReversed"))
	return rv
}
func (c CaptureMTL4FXTemporalDenoisedScaler) SetDepthReversed(value bool) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setDepthReversed:"), value)
}
func (c CaptureMTL4FXTemporalDenoisedScaler) DepthTexture() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("depthTexture"))
	return rv
}
func (c CaptureMTL4FXTemporalDenoisedScaler) SetDepthTexture(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setDepthTexture:"), value)
}
func (c CaptureMTL4FXTemporalDenoisedScaler) DepthTextureFormat() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("depthTextureFormat"))
	return rv
}
func (c CaptureMTL4FXTemporalDenoisedScaler) DepthTextureUsage() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("depthTextureUsage"))
	return rv
}
func (c CaptureMTL4FXTemporalDenoisedScaler) Description() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTL4FXTemporalDenoisedScaler) DiffuseAlbedoTexture() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("diffuseAlbedoTexture"))
	return rv
}
func (c CaptureMTL4FXTemporalDenoisedScaler) SetDiffuseAlbedoTexture(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setDiffuseAlbedoTexture:"), value)
}
func (c CaptureMTL4FXTemporalDenoisedScaler) DiffuseAlbedoTextureFormat() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("diffuseAlbedoTextureFormat"))
	return rv
}
func (c CaptureMTL4FXTemporalDenoisedScaler) DiffuseAlbedoTextureUsage() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("diffuseAlbedoTextureUsage"))
	return rv
}
func (c CaptureMTL4FXTemporalDenoisedScaler) ExposureTexture() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("exposureTexture"))
	return rv
}
func (c CaptureMTL4FXTemporalDenoisedScaler) SetExposureTexture(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setExposureTexture:"), value)
}
func (c CaptureMTL4FXTemporalDenoisedScaler) Fence() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("fence"))
	return rv
}
func (c CaptureMTL4FXTemporalDenoisedScaler) SetFence(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setFence:"), value)
}
func (c CaptureMTL4FXTemporalDenoisedScaler) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("hash"))
	return rv
}
func (c CaptureMTL4FXTemporalDenoisedScaler) InputContentMaxScale() float32 {
	rv := objc.SendIfResponds[float32](c.ID, objc.Sel("inputContentMaxScale"))
	return rv
}
func (c CaptureMTL4FXTemporalDenoisedScaler) InputContentMinScale() float32 {
	rv := objc.SendIfResponds[float32](c.ID, objc.Sel("inputContentMinScale"))
	return rv
}
func (c CaptureMTL4FXTemporalDenoisedScaler) InputHeight() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("inputHeight"))
	return rv
}
func (c CaptureMTL4FXTemporalDenoisedScaler) InputWidth() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("inputWidth"))
	return rv
}
func (c CaptureMTL4FXTemporalDenoisedScaler) JitterOffsetX() float32 {
	rv := objc.SendIfResponds[float32](c.ID, objc.Sel("jitterOffsetX"))
	return rv
}
func (c CaptureMTL4FXTemporalDenoisedScaler) SetJitterOffsetX(value float32) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setJitterOffsetX:"), value)
}
func (c CaptureMTL4FXTemporalDenoisedScaler) JitterOffsetY() float32 {
	rv := objc.SendIfResponds[float32](c.ID, objc.Sel("jitterOffsetY"))
	return rv
}
func (c CaptureMTL4FXTemporalDenoisedScaler) SetJitterOffsetY(value float32) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setJitterOffsetY:"), value)
}
func (c CaptureMTL4FXTemporalDenoisedScaler) MotionTexture() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("motionTexture"))
	return rv
}
func (c CaptureMTL4FXTemporalDenoisedScaler) SetMotionTexture(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setMotionTexture:"), value)
}
func (c CaptureMTL4FXTemporalDenoisedScaler) MotionTextureFormat() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("motionTextureFormat"))
	return rv
}
func (c CaptureMTL4FXTemporalDenoisedScaler) MotionTextureUsage() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("motionTextureUsage"))
	return rv
}
func (c CaptureMTL4FXTemporalDenoisedScaler) MotionVectorScaleX() float32 {
	rv := objc.SendIfResponds[float32](c.ID, objc.Sel("motionVectorScaleX"))
	return rv
}
func (c CaptureMTL4FXTemporalDenoisedScaler) SetMotionVectorScaleX(value float32) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setMotionVectorScaleX:"), value)
}
func (c CaptureMTL4FXTemporalDenoisedScaler) MotionVectorScaleY() float32 {
	rv := objc.SendIfResponds[float32](c.ID, objc.Sel("motionVectorScaleY"))
	return rv
}
func (c CaptureMTL4FXTemporalDenoisedScaler) SetMotionVectorScaleY(value float32) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setMotionVectorScaleY:"), value)
}
func (c CaptureMTL4FXTemporalDenoisedScaler) NormalTexture() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("normalTexture"))
	return rv
}
func (c CaptureMTL4FXTemporalDenoisedScaler) SetNormalTexture(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setNormalTexture:"), value)
}
func (c CaptureMTL4FXTemporalDenoisedScaler) NormalTextureFormat() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("normalTextureFormat"))
	return rv
}
func (c CaptureMTL4FXTemporalDenoisedScaler) NormalTextureUsage() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("normalTextureUsage"))
	return rv
}
func (c CaptureMTL4FXTemporalDenoisedScaler) OutputHeight() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("outputHeight"))
	return rv
}
func (c CaptureMTL4FXTemporalDenoisedScaler) OutputTexture() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("outputTexture"))
	return rv
}
func (c CaptureMTL4FXTemporalDenoisedScaler) SetOutputTexture(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setOutputTexture:"), value)
}
func (c CaptureMTL4FXTemporalDenoisedScaler) OutputTextureFormat() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("outputTextureFormat"))
	return rv
}
func (c CaptureMTL4FXTemporalDenoisedScaler) OutputTextureUsage() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("outputTextureUsage"))
	return rv
}
func (c CaptureMTL4FXTemporalDenoisedScaler) OutputWidth() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("outputWidth"))
	return rv
}
func (c CaptureMTL4FXTemporalDenoisedScaler) PreExposure() float32 {
	rv := objc.SendIfResponds[float32](c.ID, objc.Sel("preExposure"))
	return rv
}
func (c CaptureMTL4FXTemporalDenoisedScaler) SetPreExposure(value float32) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setPreExposure:"), value)
}
func (c CaptureMTL4FXTemporalDenoisedScaler) ReactiveMaskTexture() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("reactiveMaskTexture"))
	return rv
}
func (c CaptureMTL4FXTemporalDenoisedScaler) SetReactiveMaskTexture(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setReactiveMaskTexture:"), value)
}
func (c CaptureMTL4FXTemporalDenoisedScaler) ReactiveMaskTextureFormat() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("reactiveMaskTextureFormat"))
	return rv
}
func (c CaptureMTL4FXTemporalDenoisedScaler) ReactiveMaskTextureUsage() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("reactiveMaskTextureUsage"))
	return rv
}
func (c CaptureMTL4FXTemporalDenoisedScaler) ReactiveTextureUsage() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("reactiveTextureUsage"))
	return rv
}
func (c CaptureMTL4FXTemporalDenoisedScaler) RoughnessTexture() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("roughnessTexture"))
	return rv
}
func (c CaptureMTL4FXTemporalDenoisedScaler) SetRoughnessTexture(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setRoughnessTexture:"), value)
}
func (c CaptureMTL4FXTemporalDenoisedScaler) RoughnessTextureFormat() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("roughnessTextureFormat"))
	return rv
}
func (c CaptureMTL4FXTemporalDenoisedScaler) RoughnessTextureUsage() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("roughnessTextureUsage"))
	return rv
}
func (c CaptureMTL4FXTemporalDenoisedScaler) ShouldResetHistory() bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("shouldResetHistory"))
	return rv
}
func (c CaptureMTL4FXTemporalDenoisedScaler) SetShouldResetHistory(value bool) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setShouldResetHistory:"), value)
}
func (c CaptureMTL4FXTemporalDenoisedScaler) SpecularAlbedoTexture() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("specularAlbedoTexture"))
	return rv
}
func (c CaptureMTL4FXTemporalDenoisedScaler) SetSpecularAlbedoTexture(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setSpecularAlbedoTexture:"), value)
}
func (c CaptureMTL4FXTemporalDenoisedScaler) SpecularAlbedoTextureFormat() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("specularAlbedoTextureFormat"))
	return rv
}
func (c CaptureMTL4FXTemporalDenoisedScaler) SpecularAlbedoTextureUsage() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("specularAlbedoTextureUsage"))
	return rv
}
func (c CaptureMTL4FXTemporalDenoisedScaler) SpecularHitDistanceTexture() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("specularHitDistanceTexture"))
	return rv
}
func (c CaptureMTL4FXTemporalDenoisedScaler) SetSpecularHitDistanceTexture(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setSpecularHitDistanceTexture:"), value)
}
func (c CaptureMTL4FXTemporalDenoisedScaler) SpecularHitDistanceTextureFormat() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("specularHitDistanceTextureFormat"))
	return rv
}
func (c CaptureMTL4FXTemporalDenoisedScaler) SpecularHitDistanceTextureUsage() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("specularHitDistanceTextureUsage"))
	return rv
}
func (c CaptureMTL4FXTemporalDenoisedScaler) StreamReference() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("streamReference"))
	return rv
}
func (c CaptureMTL4FXTemporalDenoisedScaler) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](c.ID, objc.Sel("superclass"))
	return rv
}
func (c CaptureMTL4FXTemporalDenoisedScaler) TraceContext() GTTraceContextRef {
	rv := objc.SendIfResponds[GTTraceContextRef](c.ID, objc.Sel("traceContext"))
	return GTTraceContextRef(rv)
}
func (c CaptureMTL4FXTemporalDenoisedScaler) TraceStream() GTTraceStreamRef {
	rv := objc.SendIfResponds[GTTraceStreamRef](c.ID, objc.Sel("traceStream"))
	return GTTraceStreamRef(rv)
}
func (c CaptureMTL4FXTemporalDenoisedScaler) TransparencyOverlayTexture() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("transparencyOverlayTexture"))
	return rv
}
func (c CaptureMTL4FXTemporalDenoisedScaler) SetTransparencyOverlayTexture(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setTransparencyOverlayTexture:"), value)
}
func (c CaptureMTL4FXTemporalDenoisedScaler) TransparencyOverlayTextureFormat() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("transparencyOverlayTextureFormat"))
	return rv
}
func (c CaptureMTL4FXTemporalDenoisedScaler) TransparencyOverlayTextureUsage() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("transparencyOverlayTextureUsage"))
	return rv
}
