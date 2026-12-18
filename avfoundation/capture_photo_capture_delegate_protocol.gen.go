// Code generated from Apple documentation for AVFoundation. DO NOT EDIT.

package avfoundation

import (
	"fmt"

	"github.com/tmc/apple/coremedia"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

var _ = fmt.Sprintf

// Methods for monitoring progress and receiving results from a photo capture output.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVCapturePhotoCaptureDelegate
type AVCapturePhotoCaptureDelegate interface {
	objectivec.IObject
}

// AVCapturePhotoCaptureDelegateObject wraps an existing Objective-C object that conforms to the AVCapturePhotoCaptureDelegate protocol.
type AVCapturePhotoCaptureDelegateObject struct {
	objectivec.Object
}

func (o AVCapturePhotoCaptureDelegateObject) BaseObject() objectivec.Object {
	return o.Object
}

// AVCapturePhotoCaptureDelegateObjectFromID constructs a [AVCapturePhotoCaptureDelegateObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func AVCapturePhotoCaptureDelegateObjectFromID(id objc.ID) AVCapturePhotoCaptureDelegateObject {
	return AVCapturePhotoCaptureDelegateObject{
		Object: objectivec.ObjectFromID(id),
	}
}

// Notifies the delegate that the capture output has resolved settings and
// will soon begin its capture process.
//
// output: The photo output performing the capture.
//
// resolvedSettings: An object describing the settings used for this capture. Match this
// object’s [AVCapturePhotoSettings.UniqueID] value to the
// [AVCapturePhotoSettings.UniqueID] property of the photo settings object you
// initiated capture with to determine which capture request this delegate
// call corresponds to. You can also use this object to find out which values
// the photo output has chosen for automatic settings.
//
// # Discussion
//
// The photo output calls this method when it has committed to a choice of
// settings and will soon begin the capture process. This call occurs as early
// as possible after your call to the
// [AVCapturePhotoOutput.CapturePhotoWithSettingsDelegate] method, letting you
// know what to expect for other delegate method calls related to the same
// capture.
//
// Use this method and the [AVCaptureResolvedPhotoSettings] it provides to
// find out at the earliest possible opportunity which values the photo output
// has chosen for automatic settings, and what the output dimensions for
// captured images and movies will be. For example, if you requested capture
// with the [AVCapturePhotoSettings.FlashMode] property set to
// [AVCaptureFlashModeAuto], the resolved photo settings’
// [AVCaptureResolvedPhotoSettings.FlashEnabled] property indicates whether
// the flash will fire during capture.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVCapturePhotoCaptureDelegate/photoOutput(_:willBeginCaptureFor:)
func (o AVCapturePhotoCaptureDelegateObject) CaptureOutputWillBeginCaptureForResolvedSettings(output IAVCapturePhotoOutput, resolvedSettings IAVCaptureResolvedPhotoSettings) {
	objc.Send[struct{}](o.ID, objc.Sel("captureOutput:willBeginCaptureForResolvedSettings:"), output, resolvedSettings)
}

// Notifies the delegate that photo capture is about to occur.
//
// output: The photo output performing the capture.
//
// resolvedSettings: An object describing the settings used for this capture. Match this
// object’s [AVCapturePhotoSettings.UniqueID] value to the
// [AVCapturePhotoSettings.UniqueID] property of the photo settings object you
// initiated capture with to determine which capture request this delegate
// call corresponds to. You can also use this object to find out which values
// the photo output has chosen for automatic settings.
//
// # Discussion
//
// The photo output calls this method as close as possible to the initial
// moment of capture. If the shutter sound is enabled, this call occurs
// immediately after the photo output begins playing the shutter sound.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVCapturePhotoCaptureDelegate/photoOutput(_:willCapturePhotoFor:)
func (o AVCapturePhotoCaptureDelegateObject) CaptureOutputWillCapturePhotoForResolvedSettings(output IAVCapturePhotoOutput, resolvedSettings IAVCaptureResolvedPhotoSettings) {
	objc.Send[struct{}](o.ID, objc.Sel("captureOutput:willCapturePhotoForResolvedSettings:"), output, resolvedSettings)
}

// Notifies the delegate that the photo has been taken.
//
// output: The photo output performing the capture.
//
// resolvedSettings: An object describing the settings used for this capture. Match this
// object’s [AVCapturePhotoSettings.UniqueID] value to the
// [AVCapturePhotoSettings.UniqueID] property of the photo settings object you
// initiated capture with to determine which capture request this delegate
// call corresponds to. You can also use this object to find out which values
// the photo output has chosen for automatic settings.
//
// # Discussion
//
// The photo output calls this method as soon as the first step of capture
// ends—that is, at the end of the photographic exposure time.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVCapturePhotoCaptureDelegate/photoOutput(_:didCapturePhotoFor:)
func (o AVCapturePhotoCaptureDelegateObject) CaptureOutputDidCapturePhotoForResolvedSettings(output IAVCapturePhotoOutput, resolvedSettings IAVCaptureResolvedPhotoSettings) {
	objc.Send[struct{}](o.ID, objc.Sel("captureOutput:didCapturePhotoForResolvedSettings:"), output, resolvedSettings)
}

// Notifies the delegate that the capture process is complete.
//
// output: The photo output performing the capture.
//
// resolvedSettings: An object describing the settings used for this capture. Match this
// object’s [AVCapturePhotoSettings.UniqueID] value to the
// [AVCapturePhotoSettings.UniqueID] property of the photo settings object you
// initiated capture with to determine which capture request this delegate
// call corresponds to. You can also use this object to find out which values
// the photo output has chosen for automatic settings.
//
// error: If the capture process did not complete successfully, an error object
// describing the failure; otherwise, `nil`.
//
// # Discussion
//
// The photo output calls this method when the entire capture process has
// finished, and no more delegate messages will be sent for this capture
// request. Use this time to clean up any resources you’ve allocated that
// relate to this capture request.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVCapturePhotoCaptureDelegate/photoOutput(_:didFinishCaptureFor:error:)
func (o AVCapturePhotoCaptureDelegateObject) CaptureOutputDidFinishCaptureForResolvedSettingsError(output IAVCapturePhotoOutput, resolvedSettings IAVCaptureResolvedPhotoSettings, error_ foundation.NSError) {
	objc.Send[struct{}](o.ID, objc.Sel("captureOutput:didFinishCaptureForResolvedSettings:error:"), output, resolvedSettings, error_)
}

// Provides the delegate with the captured image and associated metadata
// resulting from a photo capture.
//
// output: The photo output performing the capture.
//
// photo: An object containing the captured image pixel buffer, along with any
// metadata and attachments captured along with the photo (such as a preview
// image or depth map).
//
// This parameter is always non-`nil`: if an error prevented successful
// capture, this object still contains metadata for the intended capture.
//
// error: If the capture process could not proceed successfully, an error object
// describing the failure; otherwise, `nil`.
//
// # Discussion
//
// Use this method to receive the results of photo capture regardless of
// format.
//
// The photo output calls this method once for each primary image to be
// delivered in a capture request. If you request capture in both RAW and
// processed formats, this method fires once for each format. If you request a
// bracketed capture with multiple exposures, this method fires once for each
// exposure.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVCapturePhotoCaptureDelegate/photoOutput(_:didFinishProcessingPhoto:error:)
func (o AVCapturePhotoCaptureDelegateObject) CaptureOutputDidFinishProcessingPhotoError(output IAVCapturePhotoOutput, photo IAVCapturePhoto, error_ foundation.NSError) {
	objc.Send[struct{}](o.ID, objc.Sel("captureOutput:didFinishProcessingPhoto:error:"), output, photo, error_)
}

// Notifies the delegate that the movie content of a Live Photo has finished
// recording.
//
// output: The photo output performing the capture.
//
// outputFileURL: The file URL at which the Live Photo movie will be written.
//
// resolvedSettings: An object describing the settings used for this capture. Match this
// object’s [AVCapturePhotoSettings.UniqueID] value to the
// [AVCapturePhotoSettings.UniqueID] property of the photo settings object you
// initiated capture with to determine which capture request this delegate
// call corresponds to. You can also use this object to find out which values
// the photo output has chosen for automatic settings.
//
// # Discussion
//
// The photo output calls this method as soon as it has captured all movie
// data for a Live Photo. However, at this moment, that media content has not
// yet been processed or written to storage. (To be notified when the complete
// movie file has finished writing and is ready for consumption, implement the
// [CaptureOutputDidFinishProcessingLivePhotoToMovieFileAtURLDurationPhotoDisplayTimeResolvedSettingsError]
// method.)
//
// Use this method to determine when it is appropriate to change your
// displayed UI to indicate that Live Photo movie capture is no longer in
// progress. For example, the Camera app displays a “LIVE” icon when the
// user presses the shutter button, then hides that icon when movie capture
// ends.
//
// The photo output calls this method only once for each Live Photo capture.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVCapturePhotoCaptureDelegate/photoOutput(_:didFinishRecordingLivePhotoMovieForEventualFileAt:resolvedSettings:)
func (o AVCapturePhotoCaptureDelegateObject) CaptureOutputDidFinishRecordingLivePhotoMovieForEventualFileAtURLResolvedSettings(output IAVCapturePhotoOutput, outputFileURL foundation.NSURL, resolvedSettings IAVCaptureResolvedPhotoSettings) {
	objc.Send[struct{}](o.ID, objc.Sel("captureOutput:didFinishRecordingLivePhotoMovieForEventualFileAtURL:resolvedSettings:"), output, outputFileURL, resolvedSettings)
}

// Provides the delegate the movie file URL resulting from a Live Photo
// capture.
//
// output: The photo output performing the capture.
//
// outputFileURL: The file URL at which the movie content of the Live Photo was written.
//
// duration: The duration of the Live Photo movie.
//
// photoDisplayTime: The timestamp within the movie to which the still image part of the Live
// Photo corresponds.
//
// resolvedSettings: An object describing the settings used for this capture. Match this
// object’s [AVCapturePhotoSettings.UniqueID] value to the
// [AVCapturePhotoSettings.UniqueID] property of the photo settings object you
// initiated capture with to determine which capture request this delegate
// call corresponds to. You can also use this object to find out which values
// the photo output has chosen for automatic settings.
//
// error: If the capture process could not proceed successfully, an error object
// describing the failure; otherwise, `nil`.
//
// # Discussion
//
// Use this method to receive the results of a Live Photo capture. When the
// photo output calls this method, the movie component of the Live Photo has
// been written to the location specified by the `outputFileURL` parameter and
// the Live Photo is ready for consumption. (To receive the still image
// component of the Live Photo, implement the
// [CaptureOutputDidFinishProcessingPhotoSampleBufferPreviewPhotoSampleBufferResolvedSettingsBracketSettingsError]
// method.)
//
// You don’t need to implement this method if you’re not requesting Live
// Photo capture.
//
// The photo output calls this method only once for each Live Photo capture.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVCapturePhotoCaptureDelegate/photoOutput(_:didFinishProcessingLivePhotoToMovieFileAt:duration:photoDisplayTime:resolvedSettings:error:)
func (o AVCapturePhotoCaptureDelegateObject) CaptureOutputDidFinishProcessingLivePhotoToMovieFileAtURLDurationPhotoDisplayTimeResolvedSettingsError(output IAVCapturePhotoOutput, outputFileURL foundation.NSURL, duration coremedia.CMTime, photoDisplayTime coremedia.CMTime, resolvedSettings IAVCaptureResolvedPhotoSettings, error_ foundation.NSError) {
	objc.Send[struct{}](o.ID, objc.Sel("captureOutput:didFinishProcessingLivePhotoToMovieFileAtURL:duration:photoDisplayTime:resolvedSettings:error:"), output, outputFileURL, duration, photoDisplayTime, resolvedSettings, error_)
}

// Tells the delegate when the system finishes capturing the photo proxy.
//
// output: The output instance.
//
// deferredPhotoProxy: A [AVCaptureDeferredPhotoProxy] instance that contains a proxy
// [CVPixelBuffer] as a placeholder for the final image.
//
// error: If the system couldn’t create the photo proxy, or any of the underlying
// intermediate files, an error object that describes the failure.
//
// # Discussion
//
// You can use the output’s [AVCapturePhoto.FileDataRepresentation] with
// [PHAssetCreationRequest] to eventually produce the final, processed photo
// into the user’s Photo Library. Add the in-memory proxy file data
// representation to the photo library as quickly as possible after this call
// to ensure that the photo library can begin background processing. It’s
// also important so that the intermediates aren’t removed by a periodic
// clean-up job looking for abandoned intermediates produced by using the
// deferred photo processing APIs.
//
// Your delegate implementation must adopt this method to opt into deferred
// photo processing, otherwise calling
// [AVCapturePhotoOutput.CapturePhotoWithSettingsDelegate] throws an
// exception.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVCapturePhotoCaptureDelegate/photoOutput(_:didFinishCapturingDeferredPhotoProxy:error:)
//
// [AVCaptureDeferredPhotoProxy]: https://developer.apple.com/documentation/AVFoundation/AVCaptureDeferredPhotoProxy
// [CVPixelBuffer]: https://developer.apple.com/documentation/CoreVideo/cvpixelbuffer-q2e
// [PHAssetCreationRequest]: https://developer.apple.com/documentation/Photos/PHAssetCreationRequest
func (o AVCapturePhotoCaptureDelegateObject) CaptureOutputDidFinishCapturingDeferredPhotoProxyError(output IAVCapturePhotoOutput, deferredPhotoProxy objectivec.IObject, error_ foundation.NSError) {
	objc.Send[struct{}](o.ID, objc.Sel("captureOutput:didFinishCapturingDeferredPhotoProxy:error:"), output, deferredPhotoProxy, error_)
}

// Provides the delegate a captured image in a processed format (such as
// JPEG).
//
// output: The photo output performing the capture.
//
// photoSampleBuffer: A sample buffer containing the captured photo, either as uncompressed pixel
// buffer or compressed image data (see the [AVCapturePhotoSettings.Format]
// property of your photo settings object), along with timing information and
// other metadata.
//
// If an error prevented successful capture, this parameter is `nil`—see the
// `error` parameter for a description of the failure.
//
// previewPhotoSampleBuffer: If you requested a thumbnail-sized version of the photo (with the
// [AVCapturePhotoSettings.PreviewPhotoFormat] property of your photo settings
// object), a sample buffer containing the thumbnail photo in the requested
// format. If you did not request preview delivery, or if an error prevented
// capture, this parameter is `nil`.
//
// resolvedSettings: An object describing the settings used for this capture. Match this
// object’s [AVCapturePhotoSettings.UniqueID] value to the
// [AVCapturePhotoSettings.UniqueID] property of the photo settings object you
// initiated capture with to determine which capture request this delegate
// call corresponds to. You can also use this object to find out which values
// the photo output has chosen for automatic settings.
//
// bracketSettings: If you requested a bracketed capture of multiple images with a
// [AVCapturePhotoBracketSettings], a bracketed still image settings object
// describing which image in the bracket this delegate call corresponds to. If
// you did not request bracketed capture, this parameter is `nil`.
//
// error: If an the capture process could not proceed successfully, an error object
// describing the failure; otherwise, `nil`.
//
// # Discussion
//
// Use this method to receive the results of photo capture in a processed
// format such as JPEG. (If you request capture in both RAW and a processed
// format, the photo output calls both this method and the
// [CaptureOutputDidFinishProcessingRawPhotoSampleBufferPreviewPhotoSampleBufferResolvedSettingsBracketSettingsError]
// method.)
//
// If you request capture in a processed format, the photo output calls this
// method once for each exposure in the capture request. If you request a
// single image capture, this method is called once. If you request a
// bracketed capture with multiple exposures, this method is called once for
// each exposure.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVCapturePhotoCaptureDelegate/photoOutput(_:didFinishProcessingPhoto:previewPhoto:resolvedSettings:bracketSettings:error:)
//
// [AVCapturePhotoBracketSettings]: https://developer.apple.com/documentation/AVFoundation/AVCapturePhotoBracketSettings
func (o AVCapturePhotoCaptureDelegateObject) CaptureOutputDidFinishProcessingPhotoSampleBufferPreviewPhotoSampleBufferResolvedSettingsBracketSettingsError(output IAVCapturePhotoOutput, photoSampleBuffer coremedia.CMSampleBufferRef, previewPhotoSampleBuffer coremedia.CMSampleBufferRef, resolvedSettings IAVCaptureResolvedPhotoSettings, bracketSettings objectivec.IObject, error_ foundation.NSError) {
	objc.Send[struct{}](o.ID, objc.Sel("captureOutput:didFinishProcessingPhotoSampleBuffer:previewPhotoSampleBuffer:resolvedSettings:bracketSettings:error:"), output, photoSampleBuffer, previewPhotoSampleBuffer, resolvedSettings, bracketSettings, error_)
}

// Provides the delegate a captured image in RAW format.
//
// output: The photo output performing the capture.
//
// rawSampleBuffer: A sample buffer containing the captured RAW image. The format of this
// buffer matches the format you requested for the RAW image (see the
// [AVCapturePhotoSettings.RawPhotoPixelFormatType] property of your photo
// settings).
//
// If an error prevented successful capture, this parameter is `nil`—see the
// `error` parameter for a description of the failure.
//
// previewPhotoSampleBuffer: If you requested a thumbnail-sized version of the photo (with the
// [AVCapturePhotoSettings.PreviewPhotoFormat] property of your photo settings
// object), a sample buffer containing the thumbnail photo in the requested
// format. If you did not request preview delivery, or if an error prevented
// capture, this parameter is `nil`.
//
// resolvedSettings: An object describing the settings used for this capture. Match this
// object’s [AVCapturePhotoSettings.UniqueID] value to the
// [AVCapturePhotoSettings.UniqueID] property of the photo settings object you
// initiated capture with to determine which capture request this delegate
// call corresponds to. You can also use this object to find out which values
// the photo output has chosen for automatic settings.
//
// bracketSettings: If you requested a bracketed capture of multiple images with a
// [AVCapturePhotoBracketSettings], a bracketed still image settings object
// describing which image in the bracket this delegate call corresponds to. If
// you did not request bracketed capture, this parameter is `nil`.
//
// error: If an the capture process could not proceed successfully, an error object
// describing the failure; otherwise, `nil`.
//
// # Discussion
//
// Use this method to receive the results of a RAW format capture. (If you
// request capture in both RAW and a processed format, the photo output calls
// both this method and the
// [CaptureOutputDidFinishProcessingPhotoSampleBufferPreviewPhotoSampleBufferResolvedSettingsBracketSettingsError]
// method.)
//
// If you request RAW format capture, the photo output calls this method once
// for each exposure in the capture request. If you request a single image
// capture, this method is called once. If you request a bracketed capture
// with multiple exposures, this method is called once for each exposure.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVCapturePhotoCaptureDelegate/photoOutput(_:didFinishProcessingRawPhoto:previewPhoto:resolvedSettings:bracketSettings:error:)
//
// [AVCapturePhotoBracketSettings]: https://developer.apple.com/documentation/AVFoundation/AVCapturePhotoBracketSettings
func (o AVCapturePhotoCaptureDelegateObject) CaptureOutputDidFinishProcessingRawPhotoSampleBufferPreviewPhotoSampleBufferResolvedSettingsBracketSettingsError(output IAVCapturePhotoOutput, rawSampleBuffer coremedia.CMSampleBufferRef, previewPhotoSampleBuffer coremedia.CMSampleBufferRef, resolvedSettings IAVCaptureResolvedPhotoSettings, bracketSettings objectivec.IObject, error_ foundation.NSError) {
	objc.Send[struct{}](o.ID, objc.Sel("captureOutput:didFinishProcessingRawPhotoSampleBuffer:previewPhotoSampleBuffer:resolvedSettings:bracketSettings:error:"), output, rawSampleBuffer, previewPhotoSampleBuffer, resolvedSettings, bracketSettings, error_)
}

// AVCapturePhotoCaptureDelegateConfig holds optional typed callbacks for [AVCapturePhotoCaptureDelegate] methods.
// Set non-nil fields to register the corresponding Objective-C delegate method.
// Methods with nil callbacks are not registered, so [NSObject.RespondsToSelector]
// returns false for them — matching the Objective-C delegate pattern exactly.
//
// See [Apple Documentation] for protocol details.
//
// [Apple Documentation]: https://developer.apple.com/documentation/avfoundation/avcapturephotocapturedelegate
type AVCapturePhotoCaptureDelegateConfig struct {

	// Other Methods
	// CaptureOutputWillBeginCaptureForResolvedSettings — Notifies the delegate that the capture output has resolved settings and will soon begin its capture process.
	CaptureOutputWillBeginCaptureForResolvedSettings func(output AVCapturePhotoOutput, resolvedSettings AVCaptureResolvedPhotoSettings)
	// CaptureOutputWillCapturePhotoForResolvedSettings — Notifies the delegate that photo capture is about to occur.
	CaptureOutputWillCapturePhotoForResolvedSettings func(output AVCapturePhotoOutput, resolvedSettings AVCaptureResolvedPhotoSettings)
	// CaptureOutputDidCapturePhotoForResolvedSettings — Notifies the delegate that the photo has been taken.
	CaptureOutputDidCapturePhotoForResolvedSettings func(output AVCapturePhotoOutput, resolvedSettings AVCaptureResolvedPhotoSettings)
	// CaptureOutputDidFinishCaptureForResolvedSettingsError — Notifies the delegate that the capture process is complete.
	CaptureOutputDidFinishCaptureForResolvedSettingsError func(output AVCapturePhotoOutput, resolvedSettings AVCaptureResolvedPhotoSettings, error_ foundation.NSError)
	// CaptureOutputDidFinishProcessingPhotoError — Provides the delegate with the captured image and associated metadata resulting from a photo capture.
	CaptureOutputDidFinishProcessingPhotoError func(output AVCapturePhotoOutput, photo AVCapturePhoto, error_ foundation.NSError)
}

// NewAVCapturePhotoCaptureDelegate creates an Objective-C object implementing the [AVCapturePhotoCaptureDelegate] protocol.
//
// The object implements only the methods set in config, so
// [NSObject.RespondsToSelector] reports optional delegate methods
// accurately. Objects with the same set of methods share one Objective-C
// class, registered on first use, so creating many of them costs no
// class or callback registration. The caller owns the returned object;
// config is dropped when it deallocates.
//
// The returned [AVCapturePhotoCaptureDelegateObject] satisfies the [AVCapturePhotoCaptureDelegate] interface
// and can be passed directly to SetDelegate and similar methods.
//
// See [Apple Documentation] for protocol details.
//
// [Apple Documentation]: https://developer.apple.com/documentation/avfoundation/avcapturephotocapturedelegate
func NewAVCapturePhotoCaptureDelegate(config AVCapturePhotoCaptureDelegateConfig) AVCapturePhotoCaptureDelegateObject {
	instance, err := delegateClassAVCapturePhotoCaptureDelegate.New(&config, []bool{
		config.CaptureOutputWillBeginCaptureForResolvedSettings != nil,
		config.CaptureOutputWillCapturePhotoForResolvedSettings != nil,
		config.CaptureOutputDidCapturePhotoForResolvedSettings != nil,
		config.CaptureOutputDidFinishCaptureForResolvedSettingsError != nil,
		config.CaptureOutputDidFinishProcessingPhotoError != nil,
	})
	if err != nil {
		panic(fmt.Sprintf("NewAVCapturePhotoCaptureDelegate: %v", err))
	}
	return AVCapturePhotoCaptureDelegateObjectFromID(instance)
}

// delegateClassAVCapturePhotoCaptureDelegate holds the Objective-C classes behind
// [NewAVCapturePhotoCaptureDelegate]. Its methods are shared by every object and find the
// object's [AVCapturePhotoCaptureDelegateConfig] with [objc.DelegateConfig].
var delegateClassAVCapturePhotoCaptureDelegate = objc.NewDelegateClass("AVCapturePhotoCaptureDelegate",
	objc.DelegateMethod{
		Selector: "captureOutput:willBeginCaptureForResolvedSettings:",
		Fn: func(self objc.ID, _cmd objc.SEL, outputID objc.ID, resolvedSettingsID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*AVCapturePhotoCaptureDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.CaptureOutputWillBeginCaptureForResolvedSettings == nil {
				return
			}
			fn := _delegateConfig.CaptureOutputWillBeginCaptureForResolvedSettings
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("AVCapturePhotoCaptureDelegate", "captureOutput:willBeginCaptureForResolvedSettings:")
				}
			}()
			output := AVCapturePhotoOutputFromID(outputID)
			resolvedSettings := AVCaptureResolvedPhotoSettingsFromID(resolvedSettingsID)
			fn(output, resolvedSettings)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "captureOutput:willCapturePhotoForResolvedSettings:",
		Fn: func(self objc.ID, _cmd objc.SEL, outputID objc.ID, resolvedSettingsID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*AVCapturePhotoCaptureDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.CaptureOutputWillCapturePhotoForResolvedSettings == nil {
				return
			}
			fn := _delegateConfig.CaptureOutputWillCapturePhotoForResolvedSettings
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("AVCapturePhotoCaptureDelegate", "captureOutput:willCapturePhotoForResolvedSettings:")
				}
			}()
			output := AVCapturePhotoOutputFromID(outputID)
			resolvedSettings := AVCaptureResolvedPhotoSettingsFromID(resolvedSettingsID)
			fn(output, resolvedSettings)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "captureOutput:didCapturePhotoForResolvedSettings:",
		Fn: func(self objc.ID, _cmd objc.SEL, outputID objc.ID, resolvedSettingsID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*AVCapturePhotoCaptureDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.CaptureOutputDidCapturePhotoForResolvedSettings == nil {
				return
			}
			fn := _delegateConfig.CaptureOutputDidCapturePhotoForResolvedSettings
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("AVCapturePhotoCaptureDelegate", "captureOutput:didCapturePhotoForResolvedSettings:")
				}
			}()
			output := AVCapturePhotoOutputFromID(outputID)
			resolvedSettings := AVCaptureResolvedPhotoSettingsFromID(resolvedSettingsID)
			fn(output, resolvedSettings)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "captureOutput:didFinishCaptureForResolvedSettings:error:",
		Fn: func(self objc.ID, _cmd objc.SEL, outputID objc.ID, resolvedSettingsID objc.ID, error_ID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*AVCapturePhotoCaptureDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.CaptureOutputDidFinishCaptureForResolvedSettingsError == nil {
				return
			}
			fn := _delegateConfig.CaptureOutputDidFinishCaptureForResolvedSettingsError
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("AVCapturePhotoCaptureDelegate", "captureOutput:didFinishCaptureForResolvedSettings:error:")
				}
			}()
			output := AVCapturePhotoOutputFromID(outputID)
			resolvedSettings := AVCaptureResolvedPhotoSettingsFromID(resolvedSettingsID)
			error_ := foundation.NSErrorFromID(error_ID)
			fn(output, resolvedSettings, error_)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "captureOutput:didFinishProcessingPhoto:error:",
		Fn: func(self objc.ID, _cmd objc.SEL, outputID objc.ID, photoID objc.ID, error_ID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*AVCapturePhotoCaptureDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.CaptureOutputDidFinishProcessingPhotoError == nil {
				return
			}
			fn := _delegateConfig.CaptureOutputDidFinishProcessingPhotoError
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("AVCapturePhotoCaptureDelegate", "captureOutput:didFinishProcessingPhoto:error:")
				}
			}()
			output := AVCapturePhotoOutputFromID(outputID)
			photo := AVCapturePhotoFromID(photoID)
			error_ := foundation.NSErrorFromID(error_ID)
			fn(output, photo, error_)
			_delegateDone = true
		},
	},
)
