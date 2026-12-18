// Code generated from Apple documentation for AVFoundation. DO NOT EDIT.

package avfoundation

import (
	"context"
	"sync"

	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/coremedia"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/internal/objcresult"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [AVMutableVideoComposition] class.
var (
	_AVMutableVideoCompositionClass     AVMutableVideoCompositionClass
	_AVMutableVideoCompositionClassOnce sync.Once
)

func getAVMutableVideoCompositionClass() AVMutableVideoCompositionClass {
	_AVMutableVideoCompositionClassOnce.Do(func() {
		_AVMutableVideoCompositionClass = AVMutableVideoCompositionClass{class: objc.GetClass("AVMutableVideoComposition")}
	})
	return _AVMutableVideoCompositionClass
}

// GetAVMutableVideoCompositionClass returns the class object for AVMutableVideoComposition.
func GetAVMutableVideoCompositionClass() AVMutableVideoCompositionClass {
	return getAVMutableVideoCompositionClass()
}

type AVMutableVideoCompositionClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (ac AVMutableVideoCompositionClass) Class() objc.Class {
	return ac.class
}

// Alloc allocates memory for a new instance of the class.
func (ac AVMutableVideoCompositionClass) Alloc() AVMutableVideoComposition {
	rv := objc.Send[AVMutableVideoComposition](objc.ID(ac.class), objc.Sel("alloc"))
	return rv
}

// A mutable video composition subclass.
//
// # Overview
//
// If you use the built-in video compositor, the instructions a video
// composition contain can specify a spatial transformation, an opacity value,
// and a cropping rectangle for each video source. This values can vary over
// time by applying linear ramping functions.
//
// You can create a custom video compositor by implementing the
// [AVVideoCompositing] protocol. The system provides the custom video
// compositor with pixel buffers for each of its video sources during
// playback, and can perform arbitrary graphical operations on them to produce
// visual output.
//
// # Configuring video composition properties
//
//   - [AVMutableVideoComposition.SetFrameDuration]: A time interval for which the video composition should render composed video frames.
//   - [AVMutableVideoComposition.SetRenderSize]: The size at which the video composition should render.
//   - [AVMutableVideoComposition.SetRenderScale]: The scale at which the video composition should render.
//   - [AVMutableVideoComposition.SetAnimationTool]: A video composition tool to use with Core Animation in offline rendering.
//
// # Specifying composition instructions
//
//   - [AVMutableVideoComposition.SetInstructions]: The video composition instructions.
//
// # Configuring HDR metadata
//
//   - [AVMutableVideoComposition.SetPerFrameHDRDisplayMetadataPolicy]: Configures the policy for display of HDR display metadata on the rendered frame.
//
// # Configuring color
//
//   - [AVMutableVideoComposition.SetColorPrimaries]: The color primaries used for video composition.
//   - [AVMutableVideoComposition.SetColorTransferFunction]: The transfer function used for video composition.
//   - [AVMutableVideoComposition.SetColorYCbCrMatrix]: The YCbCr matrix used for video composition.
//
// # Identifying source tracks
//
//   - [AVMutableVideoComposition.SetSourceTrackIDForFrameTiming]: An identifier of the source track from which the video composition derives frame timing.
//   - [AVMutableVideoComposition.SetSourceSampleDataTrackIDs]: The identifiers of source sample data tracks in the composition that the compositor requires to compose frames.
//
// # Specifying a custom compositor
//
//   - [AVMutableVideoComposition.SetCustomVideoCompositorClass]: The custom compositor class to use.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVMutableVideoComposition
type AVMutableVideoComposition struct {
	AVVideoComposition
}

// AVMutableVideoCompositionFromID constructs a [AVMutableVideoComposition] from an objc.ID.
//
// A mutable video composition subclass.
func AVMutableVideoCompositionFromID(id objc.ID) AVMutableVideoComposition {
	return AVMutableVideoComposition{AVVideoComposition: AVVideoCompositionFromID(id)}
}

// NOTE: AVMutableVideoComposition adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [AVMutableVideoComposition] class.
//
// # Configuring video composition properties
//
//   - [IAVMutableVideoComposition.SetFrameDuration]: A time interval for which the video composition should render composed video frames.
//   - [IAVMutableVideoComposition.SetRenderSize]: The size at which the video composition should render.
//   - [IAVMutableVideoComposition.SetRenderScale]: The scale at which the video composition should render.
//   - [IAVMutableVideoComposition.SetAnimationTool]: A video composition tool to use with Core Animation in offline rendering.
//
// # Specifying composition instructions
//
//   - [IAVMutableVideoComposition.SetInstructions]: The video composition instructions.
//
// # Configuring HDR metadata
//
//   - [IAVMutableVideoComposition.SetPerFrameHDRDisplayMetadataPolicy]: Configures the policy for display of HDR display metadata on the rendered frame.
//
// # Configuring color
//
//   - [IAVMutableVideoComposition.SetColorPrimaries]: The color primaries used for video composition.
//   - [IAVMutableVideoComposition.SetColorTransferFunction]: The transfer function used for video composition.
//   - [IAVMutableVideoComposition.SetColorYCbCrMatrix]: The YCbCr matrix used for video composition.
//
// # Identifying source tracks
//
//   - [IAVMutableVideoComposition.SetSourceTrackIDForFrameTiming]: An identifier of the source track from which the video composition derives frame timing.
//   - [IAVMutableVideoComposition.SetSourceSampleDataTrackIDs]: The identifiers of source sample data tracks in the composition that the compositor requires to compose frames.
//
// # Specifying a custom compositor
//
//   - [IAVMutableVideoComposition.SetCustomVideoCompositorClass]: The custom compositor class to use.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVMutableVideoComposition
type IAVMutableVideoComposition interface {
	IAVVideoComposition

	// Topic: Configuring video composition properties

	// A time interval for which the video composition should render composed video frames.
	SetFrameDuration(value coremedia.CMTime)
	// The size at which the video composition should render.
	SetRenderSize(value corefoundation.CGSize)
	// The scale at which the video composition should render.
	SetRenderScale(value float32)
	// A video composition tool to use with Core Animation in offline rendering.
	SetAnimationTool(value IAVVideoCompositionCoreAnimationTool)

	// Topic: Specifying composition instructions

	// The video composition instructions.
	SetInstructions(value []objectivec.IObject)

	// Topic: Configuring HDR metadata

	// Configures the policy for display of HDR display metadata on the rendered frame.
	SetPerFrameHDRDisplayMetadataPolicy(value AVVideoCompositionPerFrameHDRDisplayMetadataPolicy)

	// Topic: Configuring color

	// The color primaries used for video composition.
	SetColorPrimaries(value string)
	// The transfer function used for video composition.
	SetColorTransferFunction(value string)
	// The YCbCr matrix used for video composition.
	SetColorYCbCrMatrix(value string)

	// Topic: Identifying source tracks

	// An identifier of the source track from which the video composition derives frame timing.
	SetSourceTrackIDForFrameTiming(value coremedia.CMPersistentTrackID)
	// The identifiers of source sample data tracks in the composition that the compositor requires to compose frames.
	SetSourceSampleDataTrackIDs(value []foundation.NSNumber)

	// Topic: Specifying a custom compositor

	// The custom compositor class to use.
	SetCustomVideoCompositorClass(value objc.Class)

	// The output buffers of the video composition can be specified with the outputBufferDescription. The value is an array of CMTagCollectionRef objects that describes the output buffers.
	SetOutputBufferDescription(value foundation.INSArray)
}

// Init initializes the instance.
func (m AVMutableVideoComposition) Init() AVMutableVideoComposition {
	rv := objc.Send[AVMutableVideoComposition](m.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (m AVMutableVideoComposition) Autorelease() AVMutableVideoComposition {
	rv := objc.Send[AVMutableVideoComposition](m.ID, objc.Sel("autorelease"))
	return rv
}

// NewAVMutableVideoComposition creates a new AVMutableVideoComposition instance.
func NewAVMutableVideoComposition() AVMutableVideoComposition {
	class := getAVMutableVideoCompositionClass()
	rv := objc.Send[AVMutableVideoComposition](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// Deprecated: Use [NewAVMutableVideoComposition] instead.
//
//go:fix inline
func NewMutableVideoComposition() AVMutableVideoComposition {
	return NewAVMutableVideoComposition()
}

// Creates a mutable video composition with the specified asset properties.
//
// asset: An instance of [AVAsset]. Ensure that the duration and tracks properties of
// the asset are already loaded before invoking this method.
//
// # Discussion
//
// The returned [AVMutableVideoComposition] has instructions that respect the
// spatial properties and time ranges of the specified asset’s video tracks.
//
// It also has the following values for its properties:
//
// - A value for [AVMutableVideoComposition.FrameDuration] short enough to
// accommodate the greatest [AVAssetTrack.NominalFrameRate] among the
// asset’s video tracks. If the [AVAssetTrack.NominalFrameRate] of all of
// the asset’s video tracks is 0, a default frame rate of 30fps is used. -
// If the specified asset is an instance of [AVComposition], the
// [AVMutableVideoComposition.RenderSize] is set to the
// [AVComposition.NaturalSize] of the [AVComposition]; otherwise the
// [AVMutableVideoComposition.RenderSize] will be set to a value that
// encompasses all of the asset’s video tracks. - A
// [AVMutableVideoComposition.RenderScale] of 1.0. - The
// [AVMutableVideoComposition.AnimationTool] property set to `nil`.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVMutableVideoComposition/init(propertiesOf:)
func NewAVMutableVideoCompositionWithPropertiesOfAsset(asset IAVAsset) AVMutableVideoComposition {
	rv := objc.Send[objc.ID](objc.ID(getAVMutableVideoCompositionClass().class), objc.Sel("videoCompositionWithPropertiesOfAsset:"), asset)
	return AVMutableVideoCompositionFromID(rv)
}

// Deprecated: Use [NewAVMutableVideoCompositionWithPropertiesOfAsset] instead.
//
//go:fix inline
func NewMutableVideoCompositionWithPropertiesOfAsset(asset IAVAsset) AVMutableVideoComposition {
	return NewAVMutableVideoCompositionWithPropertiesOfAsset(asset)
}

// Creates a mutable video composition with the specified asset properties and
// a prototype video composition instruction.
//
// asset: The asset for which to create a video composition. Load the asset’s
// [AVAsset.Duration] and [AVAsset.Tracks] properties before invoking this
// method.
//
// prototypeInstruction: A video composition instruction to use as a prototype.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVMutableVideoComposition/init(propertiesOf:prototypeInstruction:)
func NewAVMutableVideoCompositionWithPropertiesOfAssetPrototypeInstruction(asset IAVAsset, prototypeInstruction IAVVideoCompositionInstruction) AVMutableVideoComposition {
	rv := objc.Send[objc.ID](objc.ID(getAVMutableVideoCompositionClass().class), objc.Sel("videoCompositionWithPropertiesOfAsset:prototypeInstruction:"), asset, prototypeInstruction)
	return AVMutableVideoCompositionFromID(rv)
}

// Deprecated: Use [NewAVMutableVideoCompositionWithPropertiesOfAssetPrototypeInstruction] instead.
//
//go:fix inline
func NewMutableVideoCompositionWithPropertiesOfAssetPrototypeInstruction(asset IAVAsset, prototypeInstruction IAVVideoCompositionInstruction) AVMutableVideoComposition {
	return NewAVMutableVideoCompositionWithPropertiesOfAssetPrototypeInstruction(asset, prototypeInstruction)
}

// Returns a new video composition that’s configured to apply Core Image
// filters to each video frame of the specified asset.
//
// asset: The asset whose configuration matches the intended use of the video
// composition.
//
// applier: A block that AVFoundation calls when processing each video frame.
//
// The block takes a single parameter and has no return value:
//
// request: An [AVAsynchronousCIImageFilteringRequest] object representing the
// frame to be processed.
//
// completionHandler: A block the system calls when it finishes creating the new video
// composition.
//
// # Discussion
//
// The composition calls the specified handler one time for each frame to
// display (or processed for export) from the asset’s first enabled video
// track. In that block, you access the video frame and return a filtered
// result using the provided [AVAsynchronousCIImageFilteringRequest] object.
// Use that object’s [AVAsynchronousCIImageFilteringRequest.SourceImage]
// property to get the video frame in the form of a [CIImage] object you can
// apply filters to. Pass the result of your filters to the `request`
// object’s [finish(with:context:)] method. (If your filter rendering fails,
// call the `request` object’s [finish(with:)] method if you can’t apply
// filters).
//
// Creating a composition with this method sets values for the following
// properties:
//
// - The value of the [AVVideoComposition.FrameDuration] property accommodates
// the [AVAssetTrack.NominalFrameRate] value for the asset’s first enabled
// video track. If the nominal frame rate is zero, AVFoundation uses a default
// frame rate of 30 fps. - The [AVVideoComposition.RenderSize] property value
// a size that encompasses the asset’s first enabled video track, respecting
// the track’s [AVAssetTrack.PreferredTransform] property. - The
// [AVVideoComposition.RenderScale] property value is `1.0`.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVMutableVideoComposition/videoComposition(with:applyingCIFiltersWithHandler:completionHandler:)
//
// [CIImage]: https://developer.apple.com/documentation/CoreImage/CIImage
// [finish(with:)]: https://developer.apple.com/documentation/AVFoundation/AVAsynchronousCIImageFilteringRequest/finish(with:)
// [finish(with:context:)]: https://developer.apple.com/documentation/AVFoundation/AVAsynchronousCIImageFilteringRequest/finish(with:context:)
func (_AVMutableVideoCompositionClass AVMutableVideoCompositionClass) VideoCompositionWithAssetApplyingCIFiltersWithHandlerCompletionHandler(asset IAVAsset, applier AVAsynchronousCIImageFilteringRequestHandler, completionHandler AVMutableVideoCompositionErrorHandler) {
	_block1, _cleanup1 := NewAVAsynchronousCIImageFilteringRequestBlock(applier)
	defer _cleanup1()
	_block2, _cleanup2 := NewAVMutableVideoCompositionErrorBlock(completionHandler)
	defer _cleanup2()
	objc.Send[struct{}](objc.ID(_AVMutableVideoCompositionClass.class), objc.Sel("videoCompositionWithAsset:applyingCIFiltersWithHandler:completionHandler:"), asset, _block1, _block2)
}

// Creates a new mutable video composition.
//
// # Return Value
//
// A newly created and initialized instance of [AVMutableVideoComposition].
//
// # Discussion
//
// The returned [AVMutableVideoComposition] has the following properties:
//
// - A [AVMutableVideoComposition.FrameDuration] of [zero]. - A
// [AVMutableVideoComposition.RenderSize] of `{0.0, 0.0}`. - A `nil` array of
// [AVMutableVideoComposition.Instructions]. - The
// [AVMutableVideoComposition.AnimationTool] property set to `nil`.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVMutableVideoComposition/videoComposition
//
// [zero]: https://developer.apple.com/documentation/CoreMedia/CMTime/zero
func (_AVMutableVideoCompositionClass AVMutableVideoCompositionClass) VideoComposition() AVMutableVideoComposition {
	rv := objc.Send[objc.ID](objc.ID(_AVMutableVideoCompositionClass.class), objc.Sel("videoComposition"))
	return AVMutableVideoCompositionFromID(rv)
}

// SetFrameDuration sets the frameDuration property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVMutableVideoComposition/frameDuration
func (m AVMutableVideoComposition) SetFrameDuration(value coremedia.CMTime) {
	objc.Send[struct{}](m.ID, objc.Sel("setFrameDuration:"), value)
}

// SetRenderSize sets the renderSize property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVMutableVideoComposition/renderSize
func (m AVMutableVideoComposition) SetRenderSize(value corefoundation.CGSize) {
	objc.Send[struct{}](m.ID, objc.Sel("setRenderSize:"), value)
}

// SetRenderScale sets the renderScale property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVMutableVideoComposition/renderScale
func (m AVMutableVideoComposition) SetRenderScale(value float32) {
	objc.Send[struct{}](m.ID, objc.Sel("setRenderScale:"), value)
}

// SetAnimationTool sets the animationTool property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVMutableVideoComposition/animationTool
func (m AVMutableVideoComposition) SetAnimationTool(value IAVVideoCompositionCoreAnimationTool) {
	objc.Send[struct{}](m.ID, objc.Sel("setAnimationTool:"), value)
}

// SetInstructions sets the instructions property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVMutableVideoComposition/instructions
func (m AVMutableVideoComposition) SetInstructions(value []objectivec.IObject) {
	objc.Send[struct{}](m.ID, objc.Sel("setInstructions:"), objectivec.IObjectSliceToNSArray(value))
}

// SetPerFrameHDRDisplayMetadataPolicy sets the perFrameHDRDisplayMetadataPolicy property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVMutableVideoComposition/perFrameHDRDisplayMetadataPolicy
func (m AVMutableVideoComposition) SetPerFrameHDRDisplayMetadataPolicy(value AVVideoCompositionPerFrameHDRDisplayMetadataPolicy) {
	objc.Send[struct{}](m.ID, objc.Sel("setPerFrameHDRDisplayMetadataPolicy:"), objc.String(string(value)))
}

// SetColorPrimaries sets the colorPrimaries property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVMutableVideoComposition/colorPrimaries
func (m AVMutableVideoComposition) SetColorPrimaries(value string) {
	objc.Send[struct{}](m.ID, objc.Sel("setColorPrimaries:"), objc.String(value))
}

// SetColorTransferFunction sets the colorTransferFunction property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVMutableVideoComposition/colorTransferFunction
func (m AVMutableVideoComposition) SetColorTransferFunction(value string) {
	objc.Send[struct{}](m.ID, objc.Sel("setColorTransferFunction:"), objc.String(value))
}

// SetColorYCbCrMatrix sets the colorYCbCrMatrix property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVMutableVideoComposition/colorYCbCrMatrix
func (m AVMutableVideoComposition) SetColorYCbCrMatrix(value string) {
	objc.Send[struct{}](m.ID, objc.Sel("setColorYCbCrMatrix:"), objc.String(value))
}

// SetSourceTrackIDForFrameTiming sets the sourceTrackIDForFrameTiming property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVMutableVideoComposition/sourceTrackIDForFrameTiming
func (m AVMutableVideoComposition) SetSourceTrackIDForFrameTiming(value coremedia.CMPersistentTrackID) {
	objc.Send[struct{}](m.ID, objc.Sel("setSourceTrackIDForFrameTiming:"), value)
}

// SetSourceSampleDataTrackIDs sets the sourceSampleDataTrackIDs property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVMutableVideoComposition/sourceSampleDataTrackIDs-21o6b
func (m AVMutableVideoComposition) SetSourceSampleDataTrackIDs(value []foundation.NSNumber) {
	objc.Send[struct{}](m.ID, objc.Sel("setSourceSampleDataTrackIDs:"), objectivec.IObjectSliceToNSArray(value))
}

// SetCustomVideoCompositorClass sets the customVideoCompositorClass property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVMutableVideoComposition/customVideoCompositorClass
func (m AVMutableVideoComposition) SetCustomVideoCompositorClass(value objc.Class) {
	objc.Send[struct{}](m.ID, objc.Sel("setCustomVideoCompositorClass:"), value)
}

// SetOutputBufferDescription sets the outputBufferDescription property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVMutableVideoComposition/outputBufferDescription
func (m AVMutableVideoComposition) SetOutputBufferDescription(value foundation.INSArray) {
	objc.Send[struct{}](m.ID, objc.Sel("setOutputBufferDescription:"), value)
}

// VideoCompositionWithAssetApplyingCIFiltersWithHandler is a synchronous wrapper around [AVMutableVideoComposition.VideoCompositionWithAssetApplyingCIFiltersWithHandlerCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (mc AVMutableVideoCompositionClass) VideoCompositionWithAssetApplyingCIFiltersWithHandler(ctx context.Context, asset IAVAsset, applier AVAsynchronousCIImageFilteringRequestHandler) (*AVMutableVideoComposition, error) {
	type result struct {
		val *AVMutableVideoComposition
		err error
	}
	done := objcresult.New(func(r *result) {
		if r.val != nil {
			if rel, ok := any(r.val).(interface{ Release() }); ok {
				rel.Release()
			}
		}
		if r.err != nil {
			if rel, ok := r.err.(interface{ Release() }); ok {
				rel.Release()
			}
		}
	})
	mc.VideoCompositionWithAssetApplyingCIFiltersWithHandlerCompletionHandler(asset, applier, func(val *AVMutableVideoComposition, err error) {
		done.Deliver(&result{val, err})
	})
	_res, _err := done.Wait(ctx, nil)
	if _err != nil {
		return nil, _err
	}
	return _res.val, _res.err
}
