// Code generated from Apple documentation for AVFoundation. DO NOT EDIT.
//go:build ios
// +build ios

package avfoundation

import (
	"github.com/tmc/apple/objc"
)

// A Boolean value indicating whether the camera flash fires for this capture.
//
// # Discussion
//
// This property corresponds to the [AVCapturePhotoSettings] property
// [AVCapturePhotoSettings.FlashMode].
//
// If you specify a flash mode of [AVCaptureFlashModeAuto] when requesting a
// capture, the device automatically chooses whether to use the flash based on
// the scene contents at the moment of capture. Therefore, you don’t know
// whether the flash will fire until right before the moment of capture. When
// the photo output calls your
// [CaptureOutputWillBeginCaptureForResolvedSettings] method (or other
// delegate methods that occur later in the capture process), you can use this
// property to determine whether a capture uses the flash.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVCaptureResolvedPhotoSettings/isFlashEnabled
func (c AVCaptureResolvedPhotoSettings) IsFlashEnabled() bool {
	rv := objc.Send[bool](c.ID, objc.Sel("isFlashEnabled"))
	return rv
}

// A Boolean value indicating whether the camera automatically reduces red-eye
// when capturing photos.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVCaptureResolvedPhotoSettings/isRedEyeReductionEnabled
func (c AVCaptureResolvedPhotoSettings) IsRedEyeReductionEnabled() bool {
	rv := objc.Send[bool](c.ID, objc.Sel("isRedEyeReductionEnabled"))
	return rv
}

// A Boolean value that specifies whether the system automatically uses
// virtual device image fusion.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVCaptureResolvedPhotoSettings/isVirtualDeviceFusionEnabled
func (c AVCaptureResolvedPhotoSettings) IsVirtualDeviceFusionEnabled() bool {
	rv := objc.Send[bool](c.ID, objc.Sel("isVirtualDeviceFusionEnabled"))
	return rv
}

// A Boolean value that indicates whether the system applies content-aware
// distortion correction when capturing the photo.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVCaptureResolvedPhotoSettings/isContentAwareDistortionCorrectionEnabled
func (c AVCaptureResolvedPhotoSettings) IsContentAwareDistortionCorrectionEnabled() bool {
	rv := objc.Send[bool](c.ID, objc.Sel("isContentAwareDistortionCorrectionEnabled"))
	return rv
}

// A Boolean value indicating whether this capture uses image stabilization.
//
// # Discussion
//
// This property corresponds to the [AVCapturePhotoSettings] property
// [AVCapturePhotoSettings.AutoStillImageStabilizationEnabled].
//
// When this value is true, the device automatically applies stabilization in
// low-light conditions to counteract hand shake. Automatic stabilization
// always includes digital image stabilization, and may also include optical
// lens stabilization, based on the current device.
//
// If you specify automatic stabilization when requesting a capture, the
// device automatically chooses whether to use image stabilization based on
// the scene contents at the moment of capture. Therefore, you don’t know
// whether the system uses stabilization until right before the moment of
// capture. When the photo output calls your
// [CaptureOutputWillBeginCaptureForResolvedSettings] method (or other
// delegate methods that occur later in the capture process), you can use this
// property to determine whether stabilization is active.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVCaptureResolvedPhotoSettings/isStillImageStabilizationEnabled
func (c AVCaptureResolvedPhotoSettings) IsStillImageStabilizationEnabled() bool {
	rv := objc.Send[bool](c.ID, objc.Sel("isStillImageStabilizationEnabled"))
	return rv
}

// A Boolean value indicating whether this capture combines image data from a
// dual camera.
//
// # Discussion
//
// This property corresponds to the [AVCapturePhotoSettings] property
// [AVCapturePhotoSettings.AutoDualCameraFusionEnabled].
//
// When this value is true, a dual-camera device automatically combines
// samples from both cameras to produce a higher quality image. This property
// applies only when using the [builtInDualCamera] device type on supported
// devices.
//
// If you specify automatic image fusion when requesting a capture, the device
// automatically chooses whether to use image fusion based on the scene
// conditions at the moment of capture. Therefore, you don’t know whether
// the system uses image fusion until right before the moment of capture. When
// the photo output calls your
// [CaptureOutputWillBeginCaptureForResolvedSettings] method (or other
// delegate methods that occur later in the capture process), you can use this
// property to determine whether image fusion is active.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVCaptureResolvedPhotoSettings/isDualCameraFusionEnabled
//
// [builtInDualCamera]: https://developer.apple.com/documentation/AVFoundation/AVCaptureDevice/DeviceType-swift.struct/builtInDualCamera
func (c AVCaptureResolvedPhotoSettings) IsDualCameraFusionEnabled() bool {
	rv := objc.Send[bool](c.ID, objc.Sel("isDualCameraFusionEnabled"))
	return rv
}
