//go:build ios

// Code generated from Apple documentation for AVFoundation. DO NOT EDIT.

package avfoundation

import (
	"fmt"
)

// See: https://developer.apple.com/documentation/AVFoundation/AVCaptureDevice/AutoFocusRangeRestriction-swift.enum
type AVCaptureAutoFocusRangeRestriction int

const (
	// AVCaptureAutoFocusRangeRestrictionFar: The device primarily attempts to focus on subjects far away from the camera.
	AVCaptureAutoFocusRangeRestrictionFar AVCaptureAutoFocusRangeRestriction = 2
	// AVCaptureAutoFocusRangeRestrictionNear: The device primarily attempts to focus on subjects near the camera.
	AVCaptureAutoFocusRangeRestrictionNear AVCaptureAutoFocusRangeRestriction = 1
	// AVCaptureAutoFocusRangeRestrictionNone: The device attempts to focus on objects at any range.
	AVCaptureAutoFocusRangeRestrictionNone AVCaptureAutoFocusRangeRestriction = 0
)

func (e AVCaptureAutoFocusRangeRestriction) String() string {
	switch e {
	case AVCaptureAutoFocusRangeRestrictionFar:
		return "AVCaptureAutoFocusRangeRestrictionFar"
	case AVCaptureAutoFocusRangeRestrictionNear:
		return "AVCaptureAutoFocusRangeRestrictionNear"
	case AVCaptureAutoFocusRangeRestrictionNone:
		return "AVCaptureAutoFocusRangeRestrictionNone"
	default:
		return fmt.Sprintf("AVCaptureAutoFocusRangeRestriction(%d)", e)
	}
}

// See: https://developer.apple.com/documentation/AVFoundation/AVCaptureDevice/LensStabilizationStatus
type AVCaptureLensStabilizationStatus int

const (
	// AVCaptureLensStabilizationStatusActive: Lens stabilization was active for the full duration of the photo capture.
	AVCaptureLensStabilizationStatusActive AVCaptureLensStabilizationStatus = 2
	// AVCaptureLensStabilizationStatusOff: Lens stabilization isn’t specified for this photo capture.
	AVCaptureLensStabilizationStatusOff AVCaptureLensStabilizationStatus = 1
	// AVCaptureLensStabilizationStatusOutOfRange: Lens stabilization was enabled for the photo capture, but device motion or capture duration exceeded the stabilization module’s correction limits.
	AVCaptureLensStabilizationStatusOutOfRange AVCaptureLensStabilizationStatus = 3
	// AVCaptureLensStabilizationStatusUnavailable: Lens stabilization was temporarily unavailable during the photo capture.
	AVCaptureLensStabilizationStatusUnavailable AVCaptureLensStabilizationStatus = 4
	// AVCaptureLensStabilizationStatusUnsupported: Lens stabilization isn’t available on the device or device configuration that captured this photo.
	AVCaptureLensStabilizationStatusUnsupported AVCaptureLensStabilizationStatus = 0
)

func (e AVCaptureLensStabilizationStatus) String() string {
	switch e {
	case AVCaptureLensStabilizationStatusActive:
		return "AVCaptureLensStabilizationStatusActive"
	case AVCaptureLensStabilizationStatusOff:
		return "AVCaptureLensStabilizationStatusOff"
	case AVCaptureLensStabilizationStatusOutOfRange:
		return "AVCaptureLensStabilizationStatusOutOfRange"
	case AVCaptureLensStabilizationStatusUnavailable:
		return "AVCaptureLensStabilizationStatusUnavailable"
	case AVCaptureLensStabilizationStatusUnsupported:
		return "AVCaptureLensStabilizationStatusUnsupported"
	default:
		return fmt.Sprintf("AVCaptureLensStabilizationStatus(%d)", e)
	}
}

// See: https://developer.apple.com/documentation/AVFoundation/AVCaptureVideoStabilizationMode
type AVCaptureVideoStabilizationMode int

const (
	// AVCaptureVideoStabilizationModeAuto: A mode that indicates the system chooses the most appropriate video stabilization mode for the device and format.
	AVCaptureVideoStabilizationModeAuto AVCaptureVideoStabilizationMode = -1
	// AVCaptureVideoStabilizationModeCinematic: A mode that uses the cinematic stabilization algorithm.
	AVCaptureVideoStabilizationModeCinematic AVCaptureVideoStabilizationMode = 2
	// AVCaptureVideoStabilizationModeCinematicExtended: A mode that uses the extended cinematic stabilization algorithm.
	AVCaptureVideoStabilizationModeCinematicExtended AVCaptureVideoStabilizationMode = 3
	// AVCaptureVideoStabilizationModeCinematicExtendedEnhanced: A mode that stabilizes video using the enhanced extended cinematic stabilization algorithm.
	AVCaptureVideoStabilizationModeCinematicExtendedEnhanced AVCaptureVideoStabilizationMode = 5
	// AVCaptureVideoStabilizationModeLowLatency: Indicates that video should be stabilized using the low latency stabilization algorithm.
	AVCaptureVideoStabilizationModeLowLatency AVCaptureVideoStabilizationMode = 6
	// AVCaptureVideoStabilizationModeOff: A mode that doesn’t stabilize video capture.
	AVCaptureVideoStabilizationModeOff AVCaptureVideoStabilizationMode = 0
	// AVCaptureVideoStabilizationModePreviewOptimized: A mode that uses the preview optimized stabilization algorithm.
	AVCaptureVideoStabilizationModePreviewOptimized AVCaptureVideoStabilizationMode = 4
	// AVCaptureVideoStabilizationModeStandard: A mode that uses the standard algorithm.
	AVCaptureVideoStabilizationModeStandard AVCaptureVideoStabilizationMode = 1
)

func (e AVCaptureVideoStabilizationMode) String() string {
	switch e {
	case AVCaptureVideoStabilizationModeAuto:
		return "AVCaptureVideoStabilizationModeAuto"
	case AVCaptureVideoStabilizationModeCinematic:
		return "AVCaptureVideoStabilizationModeCinematic"
	case AVCaptureVideoStabilizationModeCinematicExtended:
		return "AVCaptureVideoStabilizationModeCinematicExtended"
	case AVCaptureVideoStabilizationModeCinematicExtendedEnhanced:
		return "AVCaptureVideoStabilizationModeCinematicExtendedEnhanced"
	case AVCaptureVideoStabilizationModeLowLatency:
		return "AVCaptureVideoStabilizationModeLowLatency"
	case AVCaptureVideoStabilizationModeOff:
		return "AVCaptureVideoStabilizationModeOff"
	case AVCaptureVideoStabilizationModePreviewOptimized:
		return "AVCaptureVideoStabilizationModePreviewOptimized"
	case AVCaptureVideoStabilizationModeStandard:
		return "AVCaptureVideoStabilizationModeStandard"
	default:
		return fmt.Sprintf("AVCaptureVideoStabilizationMode(%d)", e)
	}
}

// Deprecated: The deprecated availableHDRModes uses this enum. Use eligibleForHDRPlayback instead
// See: https://developer.apple.com/documentation/AVFoundation/AVPlayer/HDRMode
type AVPlayerHDRMode int

const (
	// Deprecated.
	AVPlayerHDRModeDolbyVision AVPlayerHDRMode = 0x4
	// Deprecated.
	AVPlayerHDRModeHDR10 AVPlayerHDRMode = 0x2
	// Deprecated.
	AVPlayerHDRModeHLG AVPlayerHDRMode = 0x1
)

func (e AVPlayerHDRMode) String() string {
	switch e {
	case AVPlayerHDRModeDolbyVision:
		return "AVPlayerHDRModeDolbyVision"
	case AVPlayerHDRModeHDR10:
		return "AVPlayerHDRModeHDR10"
	case AVPlayerHDRModeHLG:
		return "AVPlayerHDRModeHLG"
	default:
		return fmt.Sprintf("AVPlayerHDRMode(%d)", e)
	}
}
