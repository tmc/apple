// Code generated from Apple documentation for AVFoundation. DO NOT EDIT.

package avfoundation

import (
	"sync"

	"github.com/tmc/apple/coremedia"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
	"github.com/tmc/apple/quartzcore"
)

// The class instance for the [AVVideoCompositionCoreAnimationTool] class.
var (
	_AVVideoCompositionCoreAnimationToolClass     AVVideoCompositionCoreAnimationToolClass
	_AVVideoCompositionCoreAnimationToolClassOnce sync.Once
)

func getAVVideoCompositionCoreAnimationToolClass() AVVideoCompositionCoreAnimationToolClass {
	_AVVideoCompositionCoreAnimationToolClassOnce.Do(func() {
		_AVVideoCompositionCoreAnimationToolClass = AVVideoCompositionCoreAnimationToolClass{class: objc.GetClass("AVVideoCompositionCoreAnimationTool")}
	})
	return _AVVideoCompositionCoreAnimationToolClass
}

// GetAVVideoCompositionCoreAnimationToolClass returns the class object for AVVideoCompositionCoreAnimationTool.
func GetAVVideoCompositionCoreAnimationToolClass() AVVideoCompositionCoreAnimationToolClass {
	return getAVVideoCompositionCoreAnimationToolClass()
}

type AVVideoCompositionCoreAnimationToolClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (ac AVVideoCompositionCoreAnimationToolClass) Class() objc.Class {
	return ac.class
}

// Alloc allocates memory for a new instance of the class.
func (ac AVVideoCompositionCoreAnimationToolClass) Alloc() AVVideoCompositionCoreAnimationTool {
	rv := objc.Send[AVVideoCompositionCoreAnimationTool](objc.ID(ac.class), objc.Sel("alloc"))
	return rv
}

// An object used to incorporate Core Animation into a video composition.
//
// # Overview
//
// Any animations will be interpreted on the video’s timeline, not
// real-time, so you should:
//
// - Set animations’ [beginTime] property to
// [AVCoreAnimationBeginTimeAtZero] rather than `0` (which CoreAnimation
// replaces with [CACurrentMediaTime()]); - Set [isRemovedOnCompletion] to
// false on animations so they are not automatically removed; - Avoid using
// layers that are associated with [UIView] objects.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVVideoCompositionCoreAnimationTool
//
// [AVCoreAnimationBeginTimeAtZero]: https://developer.apple.com/documentation/AVFoundation/AVCoreAnimationBeginTimeAtZero
// [CACurrentMediaTime()]: https://developer.apple.com/documentation/QuartzCore/CACurrentMediaTime()
// [UIView]: https://developer.apple.com/documentation/UIKit/UIView
// [beginTime]: https://developer.apple.com/documentation/QuartzCore/CAMediaTiming/beginTime
// [isRemovedOnCompletion]: https://developer.apple.com/documentation/QuartzCore/CAAnimation/isRemovedOnCompletion
type AVVideoCompositionCoreAnimationTool struct {
	objectivec.Object
}

// AVVideoCompositionCoreAnimationToolFromID constructs a [AVVideoCompositionCoreAnimationTool] from an objc.ID.
//
// An object used to incorporate Core Animation into a video composition.
func AVVideoCompositionCoreAnimationToolFromID(id objc.ID) AVVideoCompositionCoreAnimationTool {
	return AVVideoCompositionCoreAnimationTool{objectivec.Object{ID: id}}
}

// NOTE: AVVideoCompositionCoreAnimationTool adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [AVVideoCompositionCoreAnimationTool] class.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVVideoCompositionCoreAnimationTool
type IAVVideoCompositionCoreAnimationTool interface {
	objectivec.IObject
}

// Init initializes the instance.
func (v AVVideoCompositionCoreAnimationTool) Init() AVVideoCompositionCoreAnimationTool {
	rv := objc.Send[AVVideoCompositionCoreAnimationTool](v.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (v AVVideoCompositionCoreAnimationTool) Autorelease() AVVideoCompositionCoreAnimationTool {
	rv := objc.Send[AVVideoCompositionCoreAnimationTool](v.ID, objc.Sel("autorelease"))
	return rv
}

// NewAVVideoCompositionCoreAnimationTool creates a new AVVideoCompositionCoreAnimationTool instance.
func NewAVVideoCompositionCoreAnimationTool() AVVideoCompositionCoreAnimationTool {
	class := getAVVideoCompositionCoreAnimationToolClass()
	rv := objc.Send[AVVideoCompositionCoreAnimationTool](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// Deprecated: Use [NewAVVideoCompositionCoreAnimationTool] instead.
//
//go:fix inline
func NewVideoCompositionCoreAnimationTool() AVVideoCompositionCoreAnimationTool {
	return NewAVVideoCompositionCoreAnimationTool()
}

// Adds a Core Animation layer to the video composition.
//
// layer: The Core Animation layer to add.
//
// trackID: A track ID to identify the track.
//
// `trackID` should not match any real trackID in the source.
//
// # Return Value
//
// A new Core Animation tool for the layer.
//
// # Discussion
//
// You use this method to include a Core Animation layer as an individual
// track input in video composition.
//
// Video composition instructions should reference `trackID` where the
// rendered animation should be included.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVVideoCompositionCoreAnimationTool/init(additionalLayer:asTrackID:)
func NewAVVideoCompositionCoreAnimationToolWithAdditionalLayerAsTrackID(layer quartzcore.CALayer, trackID coremedia.CMPersistentTrackID) AVVideoCompositionCoreAnimationTool {
	rv := objc.Send[objc.ID](objc.ID(getAVVideoCompositionCoreAnimationToolClass().class), objc.Sel("videoCompositionCoreAnimationToolWithAdditionalLayer:asTrackID:"), layer, trackID)
	return AVVideoCompositionCoreAnimationToolFromID(rv)
}

// Deprecated: Use [NewAVVideoCompositionCoreAnimationToolWithAdditionalLayerAsTrackID] instead.
//
//go:fix inline
func NewVideoCompositionCoreAnimationToolWithAdditionalLayerAsTrackID(layer quartzcore.CALayer, trackID coremedia.CMPersistentTrackID) AVVideoCompositionCoreAnimationTool {
	return NewAVVideoCompositionCoreAnimationToolWithAdditionalLayerAsTrackID(layer, trackID)
}

// Composes the composited video frame with a Core Animation layer.
//
// videoLayer: A video layer.
//
// animationLayer: An animation layer.
//
// # Return Value
//
// A new animation tool for the composition.
//
// # Discussion
//
// Place composited video frames in `videoLayer` and render `animationLayer`
// to produce the final frame.
//
// The `videoLayer` should be in the `animationLayer` sublayer tree. The
// `animationLayer` should not come from, or be added to, another layer tree.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVVideoCompositionCoreAnimationTool/init(postProcessingAsVideoLayer:in:)
func NewAVVideoCompositionCoreAnimationToolWithPostProcessingAsVideoLayerInLayer(videoLayer quartzcore.CALayer, animationLayer quartzcore.CALayer) AVVideoCompositionCoreAnimationTool {
	rv := objc.Send[objc.ID](objc.ID(getAVVideoCompositionCoreAnimationToolClass().class), objc.Sel("videoCompositionCoreAnimationToolWithPostProcessingAsVideoLayer:inLayer:"), videoLayer, animationLayer)
	return AVVideoCompositionCoreAnimationToolFromID(rv)
}

// Deprecated: Use [NewAVVideoCompositionCoreAnimationToolWithPostProcessingAsVideoLayerInLayer] instead.
//
//go:fix inline
func NewVideoCompositionCoreAnimationToolWithPostProcessingAsVideoLayerInLayer(videoLayer quartzcore.CALayer, animationLayer quartzcore.CALayer) AVVideoCompositionCoreAnimationTool {
	return NewAVVideoCompositionCoreAnimationToolWithPostProcessingAsVideoLayerInLayer(videoLayer, animationLayer)
}

// Composes the composited video frames with the Core Animation layer.
//
// videoLayers: An array containing the video layers
//
// animationLayer: The animation layer.
//
// # Return Value
//
// A new [AVVideoCompositionCoreAnimationTool] instance with the composited
// video frames and the rendered animation layer.
//
// # Discussion
//
// Duplicates the composited video frames in each videoLayer and renders
// animationLayer to produce the final frame. The `videoLayers` should be in
// `animationLayer`’s sublayer tree.
//
// The `animationLayer` should not come from, or be added to, another layer
// tree.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVVideoCompositionCoreAnimationTool/init(postProcessingAsVideoLayers:in:)
func NewAVVideoCompositionCoreAnimationToolWithPostProcessingAsVideoLayersInLayer(videoLayers []quartzcore.CALayer, animationLayer quartzcore.CALayer) AVVideoCompositionCoreAnimationTool {
	rv := objc.Send[objc.ID](objc.ID(getAVVideoCompositionCoreAnimationToolClass().class), objc.Sel("videoCompositionCoreAnimationToolWithPostProcessingAsVideoLayers:inLayer:"), objectivec.IObjectSliceToNSArray(videoLayers), animationLayer)
	return AVVideoCompositionCoreAnimationToolFromID(rv)
}

// Deprecated: Use [NewAVVideoCompositionCoreAnimationToolWithPostProcessingAsVideoLayersInLayer] instead.
//
//go:fix inline
func NewVideoCompositionCoreAnimationToolWithPostProcessingAsVideoLayersInLayer(videoLayers []quartzcore.CALayer, animationLayer quartzcore.CALayer) AVVideoCompositionCoreAnimationTool {
	return NewAVVideoCompositionCoreAnimationToolWithPostProcessingAsVideoLayersInLayer(videoLayers, animationLayer)
}
