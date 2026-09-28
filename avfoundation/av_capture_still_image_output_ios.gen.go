// Code generated from Apple documentation for AVFoundation. DO NOT EDIT.
//go:build ios
// +build ios

package avfoundation

import (
	"github.com/tmc/apple/objc"
)

// Indicates whether still image stabilization is in use for the current
// capture.
//
// # Discussion
//
// The property returns true if video stabilization is currently in use;
// otherwise false.
//
// This property supports key-value observing.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVCaptureStillImageOutput/isStillImageStabilizationActive
func (c AVCaptureStillImageOutput) IsStillImageStabilizationActive() bool {
	rv := objc.Send[bool](c.ID, objc.Sel("isStillImageStabilizationActive"))
	return rv
}

// A Boolean value that indicates whether still image stabilization should be
// automatically enabled.
//
// # Discussion
//
// If [AVCaptureStillImageOutput.StillImageStabilizationSupported] returns
// true, image stabilization may be applied to reduce blur commonly found in
// low light photos. When stabilization is enabled, still image captures incur
// additional latency.
//
// The default value is true when supported by the input device; otherwise
// false.
//
// Setting this property throws an exception ([invalidArgumentException]) if
// [AVCaptureStillImageOutput.StillImageStabilizationSupported] returns false.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVCaptureStillImageOutput/automaticallyEnablesStillImageStabilizationWhenAvailable
//
// [invalidArgumentException]: https://developer.apple.com/documentation/Foundation/NSExceptionName/invalidArgumentException
func (c AVCaptureStillImageOutput) AutomaticallyEnablesStillImageStabilizationWhenAvailable() bool {
	rv := objc.Send[bool](c.ID, objc.Sel("automaticallyEnablesStillImageStabilizationWhenAvailable"))
	return rv
}
func (c AVCaptureStillImageOutput) SetAutomaticallyEnablesStillImageStabilizationWhenAvailable(value bool) {
	objc.Send[struct{}](c.ID, objc.Sel("setAutomaticallyEnablesStillImageStabilizationWhenAvailable:"), value)
}

// A Boolean value that indicates whether the still image currently being
// captured supports still image stabilization.
//
// # Discussion
//
// The
// [AVCaptureStillImageOutput.AutomaticallyEnablesStillImageStabilizationWhenAvailable]
// property can only be set if this property returns true.
//
// The value may change as the session’s [AVCaptureSession.SessionPreset] or
// the input device’s [AVCaptureDevice.ActiveFormat] changes.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVCaptureStillImageOutput/isStillImageStabilizationSupported
func (c AVCaptureStillImageOutput) IsStillImageStabilizationSupported() bool {
	rv := objc.Send[bool](c.ID, objc.Sel("isStillImageStabilizationSupported"))
	return rv
}

// # Discussion
//
// A read-only BOOL value indicating whether still image buffers may be
// rotated to match the sensor orientation of earlier generation hardware.
//
// Value is YES for camera configurations which support compensation for the
// sensor orientation, which is applied to HEIC, JPEG, and uncompressed
// processed photos only; compensation is never applied to Bayer RAW or Apple
// ProRaw captures.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVCaptureStillImageOutput/isCameraSensorOrientationCompensationSupported
func (c AVCaptureStillImageOutput) IsCameraSensorOrientationCompensationSupported() bool {
	rv := objc.Send[bool](c.ID, objc.Sel("isCameraSensorOrientationCompensationSupported"))
	return rv
}

// # Discussion
//
// A BOOL value indicating that still image buffers will be rotated to match
// the sensor orientation of earlier generation hardware.
//
// Default is YES when cameraSensorOrientationCompensationSupported is YES.
// Set to NO if your app does not require sensor orientation compensation.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVCaptureStillImageOutput/isCameraSensorOrientationCompensationEnabled
func (c AVCaptureStillImageOutput) IsCameraSensorOrientationCompensationEnabled() bool {
	rv := objc.Send[bool](c.ID, objc.Sel("isCameraSensorOrientationCompensationEnabled"))
	return rv
}
func (c AVCaptureStillImageOutput) SetCameraSensorOrientationCompensationEnabled(value bool) {
	objc.Send[struct{}](c.ID, objc.Sel("setCameraSensorOrientationCompensationEnabled:"), value)
}

// Specifies the maximum number of still images that may be taken in a single
// bracket.
//
// # Discussion
//
// AVCaptureStillImageOutput can only satisfy a limited number of image
// requests in a single bracket without exhausting system resources.
//
// The maximum number of still images that may be taken in a single bracket
// depends on the size of the images being captured, and consequently may vary
// with AVCaptureSession -sessionPreset and AVCaptureDevice -activeFormat
// values.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVCaptureStillImageOutput/maxBracketedCaptureStillImageCount
func (c AVCaptureStillImageOutput) MaxBracketedCaptureStillImageCount() uint {
	rv := objc.Send[uint](c.ID, objc.Sel("maxBracketedCaptureStillImageCount"))
	return rv
}

// A Boolean value that indicates whether the capture output supports lens
// stabilization across the duration of a bracketed capture.
//
// # Discussion
//
// You may set the
// [AVCaptureStillImageOutput.LensStabilizationDuringBracketedCaptureEnabled]
// property only if this property’s value is true. This value may change as
// the session’s [AVCaptureSession.SessionPreset] property or the input
// device’s [AVCaptureDevice.ActiveFormat] property changes.
//
// This property supports key-value observing.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVCaptureStillImageOutput/isLensStabilizationDuringBracketedCaptureSupported
func (c AVCaptureStillImageOutput) IsLensStabilizationDuringBracketedCaptureSupported() bool {
	rv := objc.Send[bool](c.ID, objc.Sel("isLensStabilizationDuringBracketedCaptureSupported"))
	return rv
}

// A Boolean value that specifies whether to stabilize the lens across the
// duration of a bracketed capture.
//
// # Discussion
//
// Applying lens stabilization to bracketed capture attempts to keep the lens
// steady for the entire duration of the bracket, resulting in more consistent
// images across the bracket. When lens stabilization is enabled, bracketed
// still image captures incur additional latency. Lens stabilization is more
// effective with longer-exposure captures, and offers limited or no benefit
// for exposure durations shorter than 1/30 of a second. It is possible that
// during the bracket, the lens stabilization module may run out of correction
// range and therefore will not be active for every frame in the bracket. Each
// emitted sample buffer from the bracket has an attachment of
// `kCMSampleBufferAttachmentKey_StillImageLensStabilizationInfo` indicating
// additional information about stabilization applied to the buffer.
//
// This property’s default value is false. You may set this property’s
// value to true only if the
// [AVCaptureStillImageOutput.LensStabilizationDuringBracketedCaptureSupported]
// value is true. Otherwise, setting this property raises an exception
// ([invalidArgumentException]). If the
// [AVCaptureStillImageOutput.LensStabilizationDuringBracketedCaptureSupported]
// property’s value changes to false, this property’s value also becomes
// false.
//
// This property supports key-value observing.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVCaptureStillImageOutput/isLensStabilizationDuringBracketedCaptureEnabled
//
// [invalidArgumentException]: https://developer.apple.com/documentation/Foundation/NSExceptionName/invalidArgumentException
func (c AVCaptureStillImageOutput) IsLensStabilizationDuringBracketedCaptureEnabled() bool {
	rv := objc.Send[bool](c.ID, objc.Sel("isLensStabilizationDuringBracketedCaptureEnabled"))
	return rv
}
func (c AVCaptureStillImageOutput) SetLensStabilizationDuringBracketedCaptureEnabled(value bool) {
	objc.Send[struct{}](c.ID, objc.Sel("setLensStabilizationDuringBracketedCaptureEnabled:"), value)
}
