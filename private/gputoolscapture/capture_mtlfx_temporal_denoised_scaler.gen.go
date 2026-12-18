// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [CaptureMTLFXTemporalDenoisedScaler] class.
var (
	_CaptureMTLFXTemporalDenoisedScalerClass     CaptureMTLFXTemporalDenoisedScalerClass
	_CaptureMTLFXTemporalDenoisedScalerClassOnce sync.Once
)

func getCaptureMTLFXTemporalDenoisedScalerClass() CaptureMTLFXTemporalDenoisedScalerClass {
	_CaptureMTLFXTemporalDenoisedScalerClassOnce.Do(func() {
		_CaptureMTLFXTemporalDenoisedScalerClass = CaptureMTLFXTemporalDenoisedScalerClass{class: objc.GetClass("CaptureMTLFXTemporalDenoisedScaler")}
	})
	return _CaptureMTLFXTemporalDenoisedScalerClass
}

// GetCaptureMTLFXTemporalDenoisedScalerClass returns the class object for CaptureMTLFXTemporalDenoisedScaler.
func GetCaptureMTLFXTemporalDenoisedScalerClass() CaptureMTLFXTemporalDenoisedScalerClass {
	return getCaptureMTLFXTemporalDenoisedScalerClass()
}

type CaptureMTLFXTemporalDenoisedScalerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc CaptureMTLFXTemporalDenoisedScalerClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc CaptureMTLFXTemporalDenoisedScalerClass) Alloc() CaptureMTLFXTemporalDenoisedScaler {
	rv := objc.SendIfResponds[CaptureMTLFXTemporalDenoisedScaler](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [CaptureMTLFXTemporalDenoisedScaler.GetBaseObject]
//   - [CaptureMTLFXTemporalDenoisedScaler.ColorTexture]
//   - [CaptureMTLFXTemporalDenoisedScaler.SetColorTexture]
//   - [CaptureMTLFXTemporalDenoisedScaler.ColorTextureFormat]
//   - [CaptureMTLFXTemporalDenoisedScaler.ColorTextureUsage]
//   - [CaptureMTLFXTemporalDenoisedScaler.DebugTexture]
//   - [CaptureMTLFXTemporalDenoisedScaler.SetDebugTexture]
//   - [CaptureMTLFXTemporalDenoisedScaler.DenoiseStrengthMaskTexture]
//   - [CaptureMTLFXTemporalDenoisedScaler.SetDenoiseStrengthMaskTexture]
//   - [CaptureMTLFXTemporalDenoisedScaler.DenoiseStrengthMaskTextureFormat]
//   - [CaptureMTLFXTemporalDenoisedScaler.DenoiseStrengthMaskTextureUsage]
//   - [CaptureMTLFXTemporalDenoisedScaler.DepthTexture]
//   - [CaptureMTLFXTemporalDenoisedScaler.SetDepthTexture]
//   - [CaptureMTLFXTemporalDenoisedScaler.DepthTextureFormat]
//   - [CaptureMTLFXTemporalDenoisedScaler.DepthTextureUsage]
//   - [CaptureMTLFXTemporalDenoisedScaler.DiffuseAlbedoTexture]
//   - [CaptureMTLFXTemporalDenoisedScaler.SetDiffuseAlbedoTexture]
//   - [CaptureMTLFXTemporalDenoisedScaler.DiffuseAlbedoTextureFormat]
//   - [CaptureMTLFXTemporalDenoisedScaler.DiffuseAlbedoTextureUsage]
//   - [CaptureMTLFXTemporalDenoisedScaler.DilatedMotionVectors]
//   - [CaptureMTLFXTemporalDenoisedScaler.EncodeToCommandBuffer]
//   - [CaptureMTLFXTemporalDenoisedScaler.EncodeToCommandQueue]
//   - [CaptureMTLFXTemporalDenoisedScaler.ExposureTexture]
//   - [CaptureMTLFXTemporalDenoisedScaler.SetExposureTexture]
//   - [CaptureMTLFXTemporalDenoisedScaler.Fence]
//   - [CaptureMTLFXTemporalDenoisedScaler.SetFence]
//   - [CaptureMTLFXTemporalDenoisedScaler.InputContentHeight]
//   - [CaptureMTLFXTemporalDenoisedScaler.SetInputContentHeight]
//   - [CaptureMTLFXTemporalDenoisedScaler.InputContentMaxScale]
//   - [CaptureMTLFXTemporalDenoisedScaler.InputContentMinScale]
//   - [CaptureMTLFXTemporalDenoisedScaler.InputContentWidth]
//   - [CaptureMTLFXTemporalDenoisedScaler.SetInputContentWidth]
//   - [CaptureMTLFXTemporalDenoisedScaler.InputHeight]
//   - [CaptureMTLFXTemporalDenoisedScaler.InputWidth]
//   - [CaptureMTLFXTemporalDenoisedScaler.JitterOffsetX]
//   - [CaptureMTLFXTemporalDenoisedScaler.SetJitterOffsetX]
//   - [CaptureMTLFXTemporalDenoisedScaler.JitterOffsetY]
//   - [CaptureMTLFXTemporalDenoisedScaler.SetJitterOffsetY]
//   - [CaptureMTLFXTemporalDenoisedScaler.MotionTexture]
//   - [CaptureMTLFXTemporalDenoisedScaler.SetMotionTexture]
//   - [CaptureMTLFXTemporalDenoisedScaler.MotionTextureFormat]
//   - [CaptureMTLFXTemporalDenoisedScaler.MotionTextureUsage]
//   - [CaptureMTLFXTemporalDenoisedScaler.MotionVectorScaleX]
//   - [CaptureMTLFXTemporalDenoisedScaler.SetMotionVectorScaleX]
//   - [CaptureMTLFXTemporalDenoisedScaler.MotionVectorScaleY]
//   - [CaptureMTLFXTemporalDenoisedScaler.SetMotionVectorScaleY]
//   - [CaptureMTLFXTemporalDenoisedScaler.NormalTexture]
//   - [CaptureMTLFXTemporalDenoisedScaler.SetNormalTexture]
//   - [CaptureMTLFXTemporalDenoisedScaler.NormalTextureFormat]
//   - [CaptureMTLFXTemporalDenoisedScaler.NormalTextureUsage]
//   - [CaptureMTLFXTemporalDenoisedScaler.OriginalObject]
//   - [CaptureMTLFXTemporalDenoisedScaler.OutputHeight]
//   - [CaptureMTLFXTemporalDenoisedScaler.OutputTexture]
//   - [CaptureMTLFXTemporalDenoisedScaler.SetOutputTexture]
//   - [CaptureMTLFXTemporalDenoisedScaler.OutputTextureFormat]
//   - [CaptureMTLFXTemporalDenoisedScaler.OutputTextureUsage]
//   - [CaptureMTLFXTemporalDenoisedScaler.OutputWidth]
//   - [CaptureMTLFXTemporalDenoisedScaler.PreExposure]
//   - [CaptureMTLFXTemporalDenoisedScaler.SetPreExposure]
//   - [CaptureMTLFXTemporalDenoisedScaler.ReactiveMaskTexture]
//   - [CaptureMTLFXTemporalDenoisedScaler.SetReactiveMaskTexture]
//   - [CaptureMTLFXTemporalDenoisedScaler.ReactiveMaskTextureFormat]
//   - [CaptureMTLFXTemporalDenoisedScaler.ReactiveMaskTextureUsage]
//   - [CaptureMTLFXTemporalDenoisedScaler.ReactiveTextureUsage]
//   - [CaptureMTLFXTemporalDenoisedScaler.Reset]
//   - [CaptureMTLFXTemporalDenoisedScaler.RoughnessTexture]
//   - [CaptureMTLFXTemporalDenoisedScaler.SetRoughnessTexture]
//   - [CaptureMTLFXTemporalDenoisedScaler.RoughnessTextureFormat]
//   - [CaptureMTLFXTemporalDenoisedScaler.RoughnessTextureUsage]
//   - [CaptureMTLFXTemporalDenoisedScaler.ShouldResetHistory]
//   - [CaptureMTLFXTemporalDenoisedScaler.SetShouldResetHistory]
//   - [CaptureMTLFXTemporalDenoisedScaler.SpecularAlbedoTexture]
//   - [CaptureMTLFXTemporalDenoisedScaler.SetSpecularAlbedoTexture]
//   - [CaptureMTLFXTemporalDenoisedScaler.SpecularAlbedoTextureFormat]
//   - [CaptureMTLFXTemporalDenoisedScaler.SpecularAlbedoTextureUsage]
//   - [CaptureMTLFXTemporalDenoisedScaler.SpecularHitDistanceTexture]
//   - [CaptureMTLFXTemporalDenoisedScaler.SetSpecularHitDistanceTexture]
//   - [CaptureMTLFXTemporalDenoisedScaler.SpecularHitDistanceTextureFormat]
//   - [CaptureMTLFXTemporalDenoisedScaler.SpecularHitDistanceTextureUsage]
//   - [CaptureMTLFXTemporalDenoisedScaler.StreamReference]
//   - [CaptureMTLFXTemporalDenoisedScaler.Touch]
//   - [CaptureMTLFXTemporalDenoisedScaler.TraceContext]
//   - [CaptureMTLFXTemporalDenoisedScaler.TraceStream]
//   - [CaptureMTLFXTemporalDenoisedScaler.TransparencyOverlayTexture]
//   - [CaptureMTLFXTemporalDenoisedScaler.SetTransparencyOverlayTexture]
//   - [CaptureMTLFXTemporalDenoisedScaler.TransparencyOverlayTextureFormat]
//   - [CaptureMTLFXTemporalDenoisedScaler.TransparencyOverlayTextureUsage]
//   - [CaptureMTLFXTemporalDenoisedScaler.InitWithBaseObjectCaptureDevice]
//   - [CaptureMTLFXTemporalDenoisedScaler.DebugDescription]
//   - [CaptureMTLFXTemporalDenoisedScaler.IsDepthReversed]
//   - [CaptureMTLFXTemporalDenoisedScaler.SetDepthReversed]
//   - [CaptureMTLFXTemporalDenoisedScaler.Description]
//   - [CaptureMTLFXTemporalDenoisedScaler.Hash]
//   - [CaptureMTLFXTemporalDenoisedScaler.Superclass]
type CaptureMTLFXTemporalDenoisedScaler struct {
	objectivec.Object
}

// CaptureMTLFXTemporalDenoisedScalerFromID constructs a [CaptureMTLFXTemporalDenoisedScaler] from an objc.ID.
func CaptureMTLFXTemporalDenoisedScalerFromID(id objc.ID) CaptureMTLFXTemporalDenoisedScaler {
	return CaptureMTLFXTemporalDenoisedScaler{objectivec.Object{ID: id}}
}

// Ensure CaptureMTLFXTemporalDenoisedScaler implements ICaptureMTLFXTemporalDenoisedScaler.
var _ ICaptureMTLFXTemporalDenoisedScaler = CaptureMTLFXTemporalDenoisedScaler{}

// An interface definition for the [CaptureMTLFXTemporalDenoisedScaler] class.
//
// # Methods
//
//   - [ICaptureMTLFXTemporalDenoisedScaler.GetBaseObject]
//   - [ICaptureMTLFXTemporalDenoisedScaler.ColorTexture]
//   - [ICaptureMTLFXTemporalDenoisedScaler.SetColorTexture]
//   - [ICaptureMTLFXTemporalDenoisedScaler.ColorTextureFormat]
//   - [ICaptureMTLFXTemporalDenoisedScaler.ColorTextureUsage]
//   - [ICaptureMTLFXTemporalDenoisedScaler.DebugTexture]
//   - [ICaptureMTLFXTemporalDenoisedScaler.SetDebugTexture]
//   - [ICaptureMTLFXTemporalDenoisedScaler.DenoiseStrengthMaskTexture]
//   - [ICaptureMTLFXTemporalDenoisedScaler.SetDenoiseStrengthMaskTexture]
//   - [ICaptureMTLFXTemporalDenoisedScaler.DenoiseStrengthMaskTextureFormat]
//   - [ICaptureMTLFXTemporalDenoisedScaler.DenoiseStrengthMaskTextureUsage]
//   - [ICaptureMTLFXTemporalDenoisedScaler.DepthTexture]
//   - [ICaptureMTLFXTemporalDenoisedScaler.SetDepthTexture]
//   - [ICaptureMTLFXTemporalDenoisedScaler.DepthTextureFormat]
//   - [ICaptureMTLFXTemporalDenoisedScaler.DepthTextureUsage]
//   - [ICaptureMTLFXTemporalDenoisedScaler.DiffuseAlbedoTexture]
//   - [ICaptureMTLFXTemporalDenoisedScaler.SetDiffuseAlbedoTexture]
//   - [ICaptureMTLFXTemporalDenoisedScaler.DiffuseAlbedoTextureFormat]
//   - [ICaptureMTLFXTemporalDenoisedScaler.DiffuseAlbedoTextureUsage]
//   - [ICaptureMTLFXTemporalDenoisedScaler.DilatedMotionVectors]
//   - [ICaptureMTLFXTemporalDenoisedScaler.EncodeToCommandBuffer]
//   - [ICaptureMTLFXTemporalDenoisedScaler.EncodeToCommandQueue]
//   - [ICaptureMTLFXTemporalDenoisedScaler.ExposureTexture]
//   - [ICaptureMTLFXTemporalDenoisedScaler.SetExposureTexture]
//   - [ICaptureMTLFXTemporalDenoisedScaler.Fence]
//   - [ICaptureMTLFXTemporalDenoisedScaler.SetFence]
//   - [ICaptureMTLFXTemporalDenoisedScaler.InputContentHeight]
//   - [ICaptureMTLFXTemporalDenoisedScaler.SetInputContentHeight]
//   - [ICaptureMTLFXTemporalDenoisedScaler.InputContentMaxScale]
//   - [ICaptureMTLFXTemporalDenoisedScaler.InputContentMinScale]
//   - [ICaptureMTLFXTemporalDenoisedScaler.InputContentWidth]
//   - [ICaptureMTLFXTemporalDenoisedScaler.SetInputContentWidth]
//   - [ICaptureMTLFXTemporalDenoisedScaler.InputHeight]
//   - [ICaptureMTLFXTemporalDenoisedScaler.InputWidth]
//   - [ICaptureMTLFXTemporalDenoisedScaler.JitterOffsetX]
//   - [ICaptureMTLFXTemporalDenoisedScaler.SetJitterOffsetX]
//   - [ICaptureMTLFXTemporalDenoisedScaler.JitterOffsetY]
//   - [ICaptureMTLFXTemporalDenoisedScaler.SetJitterOffsetY]
//   - [ICaptureMTLFXTemporalDenoisedScaler.MotionTexture]
//   - [ICaptureMTLFXTemporalDenoisedScaler.SetMotionTexture]
//   - [ICaptureMTLFXTemporalDenoisedScaler.MotionTextureFormat]
//   - [ICaptureMTLFXTemporalDenoisedScaler.MotionTextureUsage]
//   - [ICaptureMTLFXTemporalDenoisedScaler.MotionVectorScaleX]
//   - [ICaptureMTLFXTemporalDenoisedScaler.SetMotionVectorScaleX]
//   - [ICaptureMTLFXTemporalDenoisedScaler.MotionVectorScaleY]
//   - [ICaptureMTLFXTemporalDenoisedScaler.SetMotionVectorScaleY]
//   - [ICaptureMTLFXTemporalDenoisedScaler.NormalTexture]
//   - [ICaptureMTLFXTemporalDenoisedScaler.SetNormalTexture]
//   - [ICaptureMTLFXTemporalDenoisedScaler.NormalTextureFormat]
//   - [ICaptureMTLFXTemporalDenoisedScaler.NormalTextureUsage]
//   - [ICaptureMTLFXTemporalDenoisedScaler.OriginalObject]
//   - [ICaptureMTLFXTemporalDenoisedScaler.OutputHeight]
//   - [ICaptureMTLFXTemporalDenoisedScaler.OutputTexture]
//   - [ICaptureMTLFXTemporalDenoisedScaler.SetOutputTexture]
//   - [ICaptureMTLFXTemporalDenoisedScaler.OutputTextureFormat]
//   - [ICaptureMTLFXTemporalDenoisedScaler.OutputTextureUsage]
//   - [ICaptureMTLFXTemporalDenoisedScaler.OutputWidth]
//   - [ICaptureMTLFXTemporalDenoisedScaler.PreExposure]
//   - [ICaptureMTLFXTemporalDenoisedScaler.SetPreExposure]
//   - [ICaptureMTLFXTemporalDenoisedScaler.ReactiveMaskTexture]
//   - [ICaptureMTLFXTemporalDenoisedScaler.SetReactiveMaskTexture]
//   - [ICaptureMTLFXTemporalDenoisedScaler.ReactiveMaskTextureFormat]
//   - [ICaptureMTLFXTemporalDenoisedScaler.ReactiveMaskTextureUsage]
//   - [ICaptureMTLFXTemporalDenoisedScaler.ReactiveTextureUsage]
//   - [ICaptureMTLFXTemporalDenoisedScaler.Reset]
//   - [ICaptureMTLFXTemporalDenoisedScaler.RoughnessTexture]
//   - [ICaptureMTLFXTemporalDenoisedScaler.SetRoughnessTexture]
//   - [ICaptureMTLFXTemporalDenoisedScaler.RoughnessTextureFormat]
//   - [ICaptureMTLFXTemporalDenoisedScaler.RoughnessTextureUsage]
//   - [ICaptureMTLFXTemporalDenoisedScaler.ShouldResetHistory]
//   - [ICaptureMTLFXTemporalDenoisedScaler.SetShouldResetHistory]
//   - [ICaptureMTLFXTemporalDenoisedScaler.SpecularAlbedoTexture]
//   - [ICaptureMTLFXTemporalDenoisedScaler.SetSpecularAlbedoTexture]
//   - [ICaptureMTLFXTemporalDenoisedScaler.SpecularAlbedoTextureFormat]
//   - [ICaptureMTLFXTemporalDenoisedScaler.SpecularAlbedoTextureUsage]
//   - [ICaptureMTLFXTemporalDenoisedScaler.SpecularHitDistanceTexture]
//   - [ICaptureMTLFXTemporalDenoisedScaler.SetSpecularHitDistanceTexture]
//   - [ICaptureMTLFXTemporalDenoisedScaler.SpecularHitDistanceTextureFormat]
//   - [ICaptureMTLFXTemporalDenoisedScaler.SpecularHitDistanceTextureUsage]
//   - [ICaptureMTLFXTemporalDenoisedScaler.StreamReference]
//   - [ICaptureMTLFXTemporalDenoisedScaler.Touch]
//   - [ICaptureMTLFXTemporalDenoisedScaler.TraceContext]
//   - [ICaptureMTLFXTemporalDenoisedScaler.TraceStream]
//   - [ICaptureMTLFXTemporalDenoisedScaler.TransparencyOverlayTexture]
//   - [ICaptureMTLFXTemporalDenoisedScaler.SetTransparencyOverlayTexture]
//   - [ICaptureMTLFXTemporalDenoisedScaler.TransparencyOverlayTextureFormat]
//   - [ICaptureMTLFXTemporalDenoisedScaler.TransparencyOverlayTextureUsage]
//   - [ICaptureMTLFXTemporalDenoisedScaler.InitWithBaseObjectCaptureDevice]
//   - [ICaptureMTLFXTemporalDenoisedScaler.DebugDescription]
//   - [ICaptureMTLFXTemporalDenoisedScaler.IsDepthReversed]
//   - [ICaptureMTLFXTemporalDenoisedScaler.SetDepthReversed]
//   - [ICaptureMTLFXTemporalDenoisedScaler.Description]
//   - [ICaptureMTLFXTemporalDenoisedScaler.Hash]
//   - [ICaptureMTLFXTemporalDenoisedScaler.Superclass]
type ICaptureMTLFXTemporalDenoisedScaler interface {
	objectivec.IObject

	// Topic: Methods

	GetBaseObject() unsafe.Pointer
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
	OriginalObject() objectivec.IObject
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
	StreamReference() uint64
	Touch()
	TraceContext() GTTraceContextRef
	TraceStream() GTTraceStreamRef
	TransparencyOverlayTexture() unsafe.Pointer
	SetTransparencyOverlayTexture(value unsafe.Pointer)
	TransparencyOverlayTextureFormat() uint64
	TransparencyOverlayTextureUsage() uint64
	InitWithBaseObjectCaptureDevice(object objectivec.IObject, device objectivec.IObject) CaptureMTLFXTemporalDenoisedScaler
	DebugDescription() string
	IsDepthReversed() bool
	SetDepthReversed(value bool)
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (c CaptureMTLFXTemporalDenoisedScaler) Init() CaptureMTLFXTemporalDenoisedScaler {
	rv := objc.SendIfResponds[CaptureMTLFXTemporalDenoisedScaler](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c CaptureMTLFXTemporalDenoisedScaler) Autorelease() CaptureMTLFXTemporalDenoisedScaler {
	rv := objc.SendIfResponds[CaptureMTLFXTemporalDenoisedScaler](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewCaptureMTLFXTemporalDenoisedScaler creates a new CaptureMTLFXTemporalDenoisedScaler instance.
func NewCaptureMTLFXTemporalDenoisedScaler() CaptureMTLFXTemporalDenoisedScaler {
	class := getCaptureMTLFXTemporalDenoisedScalerClass()
	rv := objc.SendIfResponds[CaptureMTLFXTemporalDenoisedScaler](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewCaptureMTLFXTemporalDenoisedScalerWithBaseObjectCaptureDevice(object objectivec.IObject, device objectivec.IObject) CaptureMTLFXTemporalDenoisedScaler {
	instance := getCaptureMTLFXTemporalDenoisedScalerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBaseObject:captureDevice:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return CaptureMTLFXTemporalDenoisedScaler{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBaseObject:captureDevice:"), object, device)
	return CaptureMTLFXTemporalDenoisedScalerFromID(rv)
}

func (c CaptureMTLFXTemporalDenoisedScaler) EncodeToCommandBuffer(buffer objectivec.IObject) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("encodeToCommandBuffer:"), buffer)
}
func (c CaptureMTLFXTemporalDenoisedScaler) EncodeToCommandQueue(queue objectivec.IObject) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("encodeToCommandQueue:"), queue)
}
func (c CaptureMTLFXTemporalDenoisedScaler) OriginalObject() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("originalObject"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLFXTemporalDenoisedScaler) Touch() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("touch"))
}
func (c CaptureMTLFXTemporalDenoisedScaler) InitWithBaseObjectCaptureDevice(object objectivec.IObject, device objectivec.IObject) CaptureMTLFXTemporalDenoisedScaler {
	rv := objc.SendIfResponds[CaptureMTLFXTemporalDenoisedScaler](c.ID, objc.Sel("initWithBaseObject:captureDevice:"), object, device)
	return rv
}

func (c CaptureMTLFXTemporalDenoisedScaler) GetBaseObject() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("baseObject"))
	return rv
}
func (c CaptureMTLFXTemporalDenoisedScaler) ColorTexture() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("colorTexture"))
	return rv
}
func (c CaptureMTLFXTemporalDenoisedScaler) SetColorTexture(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setColorTexture:"), value)
}
func (c CaptureMTLFXTemporalDenoisedScaler) ColorTextureFormat() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("colorTextureFormat"))
	return rv
}
func (c CaptureMTLFXTemporalDenoisedScaler) ColorTextureUsage() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("colorTextureUsage"))
	return rv
}
func (c CaptureMTLFXTemporalDenoisedScaler) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLFXTemporalDenoisedScaler) DebugTexture() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("debugTexture"))
	return rv
}
func (c CaptureMTLFXTemporalDenoisedScaler) SetDebugTexture(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setDebugTexture:"), value)
}
func (c CaptureMTLFXTemporalDenoisedScaler) DenoiseStrengthMaskTexture() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("denoiseStrengthMaskTexture"))
	return rv
}
func (c CaptureMTLFXTemporalDenoisedScaler) SetDenoiseStrengthMaskTexture(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setDenoiseStrengthMaskTexture:"), value)
}
func (c CaptureMTLFXTemporalDenoisedScaler) DenoiseStrengthMaskTextureFormat() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("denoiseStrengthMaskTextureFormat"))
	return rv
}
func (c CaptureMTLFXTemporalDenoisedScaler) DenoiseStrengthMaskTextureUsage() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("denoiseStrengthMaskTextureUsage"))
	return rv
}
func (c CaptureMTLFXTemporalDenoisedScaler) IsDepthReversed() bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("isDepthReversed"))
	return rv
}
func (c CaptureMTLFXTemporalDenoisedScaler) SetDepthReversed(value bool) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setDepthReversed:"), value)
}
func (c CaptureMTLFXTemporalDenoisedScaler) DepthTexture() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("depthTexture"))
	return rv
}
func (c CaptureMTLFXTemporalDenoisedScaler) SetDepthTexture(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setDepthTexture:"), value)
}
func (c CaptureMTLFXTemporalDenoisedScaler) DepthTextureFormat() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("depthTextureFormat"))
	return rv
}
func (c CaptureMTLFXTemporalDenoisedScaler) DepthTextureUsage() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("depthTextureUsage"))
	return rv
}
func (c CaptureMTLFXTemporalDenoisedScaler) Description() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLFXTemporalDenoisedScaler) DiffuseAlbedoTexture() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("diffuseAlbedoTexture"))
	return rv
}
func (c CaptureMTLFXTemporalDenoisedScaler) SetDiffuseAlbedoTexture(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setDiffuseAlbedoTexture:"), value)
}
func (c CaptureMTLFXTemporalDenoisedScaler) DiffuseAlbedoTextureFormat() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("diffuseAlbedoTextureFormat"))
	return rv
}
func (c CaptureMTLFXTemporalDenoisedScaler) DiffuseAlbedoTextureUsage() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("diffuseAlbedoTextureUsage"))
	return rv
}
func (c CaptureMTLFXTemporalDenoisedScaler) DilatedMotionVectors() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("dilatedMotionVectors"))
	return rv
}
func (c CaptureMTLFXTemporalDenoisedScaler) ExposureTexture() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("exposureTexture"))
	return rv
}
func (c CaptureMTLFXTemporalDenoisedScaler) SetExposureTexture(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setExposureTexture:"), value)
}
func (c CaptureMTLFXTemporalDenoisedScaler) Fence() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("fence"))
	return rv
}
func (c CaptureMTLFXTemporalDenoisedScaler) SetFence(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setFence:"), value)
}
func (c CaptureMTLFXTemporalDenoisedScaler) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("hash"))
	return rv
}
func (c CaptureMTLFXTemporalDenoisedScaler) InputContentHeight() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("inputContentHeight"))
	return rv
}
func (c CaptureMTLFXTemporalDenoisedScaler) SetInputContentHeight(value uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setInputContentHeight:"), value)
}
func (c CaptureMTLFXTemporalDenoisedScaler) InputContentMaxScale() float32 {
	rv := objc.SendIfResponds[float32](c.ID, objc.Sel("inputContentMaxScale"))
	return rv
}
func (c CaptureMTLFXTemporalDenoisedScaler) InputContentMinScale() float32 {
	rv := objc.SendIfResponds[float32](c.ID, objc.Sel("inputContentMinScale"))
	return rv
}
func (c CaptureMTLFXTemporalDenoisedScaler) InputContentWidth() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("inputContentWidth"))
	return rv
}
func (c CaptureMTLFXTemporalDenoisedScaler) SetInputContentWidth(value uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setInputContentWidth:"), value)
}
func (c CaptureMTLFXTemporalDenoisedScaler) InputHeight() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("inputHeight"))
	return rv
}
func (c CaptureMTLFXTemporalDenoisedScaler) InputWidth() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("inputWidth"))
	return rv
}
func (c CaptureMTLFXTemporalDenoisedScaler) JitterOffsetX() float32 {
	rv := objc.SendIfResponds[float32](c.ID, objc.Sel("jitterOffsetX"))
	return rv
}
func (c CaptureMTLFXTemporalDenoisedScaler) SetJitterOffsetX(value float32) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setJitterOffsetX:"), value)
}
func (c CaptureMTLFXTemporalDenoisedScaler) JitterOffsetY() float32 {
	rv := objc.SendIfResponds[float32](c.ID, objc.Sel("jitterOffsetY"))
	return rv
}
func (c CaptureMTLFXTemporalDenoisedScaler) SetJitterOffsetY(value float32) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setJitterOffsetY:"), value)
}
func (c CaptureMTLFXTemporalDenoisedScaler) MotionTexture() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("motionTexture"))
	return rv
}
func (c CaptureMTLFXTemporalDenoisedScaler) SetMotionTexture(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setMotionTexture:"), value)
}
func (c CaptureMTLFXTemporalDenoisedScaler) MotionTextureFormat() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("motionTextureFormat"))
	return rv
}
func (c CaptureMTLFXTemporalDenoisedScaler) MotionTextureUsage() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("motionTextureUsage"))
	return rv
}
func (c CaptureMTLFXTemporalDenoisedScaler) MotionVectorScaleX() float32 {
	rv := objc.SendIfResponds[float32](c.ID, objc.Sel("motionVectorScaleX"))
	return rv
}
func (c CaptureMTLFXTemporalDenoisedScaler) SetMotionVectorScaleX(value float32) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setMotionVectorScaleX:"), value)
}
func (c CaptureMTLFXTemporalDenoisedScaler) MotionVectorScaleY() float32 {
	rv := objc.SendIfResponds[float32](c.ID, objc.Sel("motionVectorScaleY"))
	return rv
}
func (c CaptureMTLFXTemporalDenoisedScaler) SetMotionVectorScaleY(value float32) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setMotionVectorScaleY:"), value)
}
func (c CaptureMTLFXTemporalDenoisedScaler) NormalTexture() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("normalTexture"))
	return rv
}
func (c CaptureMTLFXTemporalDenoisedScaler) SetNormalTexture(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setNormalTexture:"), value)
}
func (c CaptureMTLFXTemporalDenoisedScaler) NormalTextureFormat() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("normalTextureFormat"))
	return rv
}
func (c CaptureMTLFXTemporalDenoisedScaler) NormalTextureUsage() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("normalTextureUsage"))
	return rv
}
func (c CaptureMTLFXTemporalDenoisedScaler) OutputHeight() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("outputHeight"))
	return rv
}
func (c CaptureMTLFXTemporalDenoisedScaler) OutputTexture() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("outputTexture"))
	return rv
}
func (c CaptureMTLFXTemporalDenoisedScaler) SetOutputTexture(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setOutputTexture:"), value)
}
func (c CaptureMTLFXTemporalDenoisedScaler) OutputTextureFormat() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("outputTextureFormat"))
	return rv
}
func (c CaptureMTLFXTemporalDenoisedScaler) OutputTextureUsage() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("outputTextureUsage"))
	return rv
}
func (c CaptureMTLFXTemporalDenoisedScaler) OutputWidth() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("outputWidth"))
	return rv
}
func (c CaptureMTLFXTemporalDenoisedScaler) PreExposure() float32 {
	rv := objc.SendIfResponds[float32](c.ID, objc.Sel("preExposure"))
	return rv
}
func (c CaptureMTLFXTemporalDenoisedScaler) SetPreExposure(value float32) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setPreExposure:"), value)
}
func (c CaptureMTLFXTemporalDenoisedScaler) ReactiveMaskTexture() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("reactiveMaskTexture"))
	return rv
}
func (c CaptureMTLFXTemporalDenoisedScaler) SetReactiveMaskTexture(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setReactiveMaskTexture:"), value)
}
func (c CaptureMTLFXTemporalDenoisedScaler) ReactiveMaskTextureFormat() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("reactiveMaskTextureFormat"))
	return rv
}
func (c CaptureMTLFXTemporalDenoisedScaler) ReactiveMaskTextureUsage() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("reactiveMaskTextureUsage"))
	return rv
}
func (c CaptureMTLFXTemporalDenoisedScaler) ReactiveTextureUsage() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("reactiveTextureUsage"))
	return rv
}
func (c CaptureMTLFXTemporalDenoisedScaler) Reset() bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("reset"))
	return rv
}
func (c CaptureMTLFXTemporalDenoisedScaler) RoughnessTexture() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("roughnessTexture"))
	return rv
}
func (c CaptureMTLFXTemporalDenoisedScaler) SetRoughnessTexture(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setRoughnessTexture:"), value)
}
func (c CaptureMTLFXTemporalDenoisedScaler) RoughnessTextureFormat() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("roughnessTextureFormat"))
	return rv
}
func (c CaptureMTLFXTemporalDenoisedScaler) RoughnessTextureUsage() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("roughnessTextureUsage"))
	return rv
}
func (c CaptureMTLFXTemporalDenoisedScaler) ShouldResetHistory() bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("shouldResetHistory"))
	return rv
}
func (c CaptureMTLFXTemporalDenoisedScaler) SetShouldResetHistory(value bool) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setShouldResetHistory:"), value)
}
func (c CaptureMTLFXTemporalDenoisedScaler) SpecularAlbedoTexture() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("specularAlbedoTexture"))
	return rv
}
func (c CaptureMTLFXTemporalDenoisedScaler) SetSpecularAlbedoTexture(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setSpecularAlbedoTexture:"), value)
}
func (c CaptureMTLFXTemporalDenoisedScaler) SpecularAlbedoTextureFormat() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("specularAlbedoTextureFormat"))
	return rv
}
func (c CaptureMTLFXTemporalDenoisedScaler) SpecularAlbedoTextureUsage() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("specularAlbedoTextureUsage"))
	return rv
}
func (c CaptureMTLFXTemporalDenoisedScaler) SpecularHitDistanceTexture() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("specularHitDistanceTexture"))
	return rv
}
func (c CaptureMTLFXTemporalDenoisedScaler) SetSpecularHitDistanceTexture(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setSpecularHitDistanceTexture:"), value)
}
func (c CaptureMTLFXTemporalDenoisedScaler) SpecularHitDistanceTextureFormat() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("specularHitDistanceTextureFormat"))
	return rv
}
func (c CaptureMTLFXTemporalDenoisedScaler) SpecularHitDistanceTextureUsage() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("specularHitDistanceTextureUsage"))
	return rv
}
func (c CaptureMTLFXTemporalDenoisedScaler) StreamReference() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("streamReference"))
	return rv
}
func (c CaptureMTLFXTemporalDenoisedScaler) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](c.ID, objc.Sel("superclass"))
	return rv
}
func (c CaptureMTLFXTemporalDenoisedScaler) TraceContext() GTTraceContextRef {
	rv := objc.SendIfResponds[GTTraceContextRef](c.ID, objc.Sel("traceContext"))
	return GTTraceContextRef(rv)
}
func (c CaptureMTLFXTemporalDenoisedScaler) TraceStream() GTTraceStreamRef {
	rv := objc.SendIfResponds[GTTraceStreamRef](c.ID, objc.Sel("traceStream"))
	return GTTraceStreamRef(rv)
}
func (c CaptureMTLFXTemporalDenoisedScaler) TransparencyOverlayTexture() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("transparencyOverlayTexture"))
	return rv
}
func (c CaptureMTLFXTemporalDenoisedScaler) SetTransparencyOverlayTexture(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setTransparencyOverlayTexture:"), value)
}
func (c CaptureMTLFXTemporalDenoisedScaler) TransparencyOverlayTextureFormat() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("transparencyOverlayTextureFormat"))
	return rv
}
func (c CaptureMTLFXTemporalDenoisedScaler) TransparencyOverlayTextureUsage() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("transparencyOverlayTextureUsage"))
	return rv
}
