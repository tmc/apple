// Code generated from Apple documentation. DO NOT EDIT.

package avfoundation

import (
	"github.com/tmc/apple/coregraphics"
	"github.com/tmc/apple/coremedia"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// AVAssetImageGeneratorCompletionHandler handles A type alias for a closure that provides the result of an image generation request.

// AVAssetTrackArrayErrorHandler handles A callback that the system invokes after it finishes the loading operation.
//   - tracks: An array of tracks, which may be empty if no tracks with the specified media type exist. The value is `nil` if an error occurs.
//   - error: An error object if the request fails; otherwise, `nil`.
//
// The error can be type-asserted to *foundation.NSError for Domain, Code, and UserInfo.
//
// Used by:
//   - [AVAsset.LoadTracksWithMediaCharacteristicCompletionHandler]
//   - [AVAsset.LoadTracksWithMediaTypeCompletionHandler]
//   - [AVAssetTrack.LoadAssociatedTracksOfTypeCompletionHandler]
type AVAssetTrackArrayErrorHandler = func(*[]AVAssetTrack, error)

// NewAVAssetTrackArrayErrorBlock wraps a Go [AVAssetTrackArrayErrorHandler] as an Objective-C block.
// The caller must defer the returned cleanup function.
//
// Used by:
//   - [AVAsset.LoadTracksWithMediaCharacteristicCompletionHandler]
//   - [AVAsset.LoadTracksWithMediaTypeCompletionHandler]
//   - [AVAssetTrack.LoadAssociatedTracksOfTypeCompletionHandler]
func NewAVAssetTrackArrayErrorBlock(handler AVAssetTrackArrayErrorHandler) (objc.ID, func()) {
	if handler == nil {
		return 0, func() {}
	}
	block := objc.NewBlock(func(b objc.Block, resultID objc.ID, errID objc.ID) {
		var result *[]AVAssetTrack
		if resultID != 0 {
			objc.Send[objc.ID](resultID, objc.Sel("retain"))
			obj := foundation.NSArrayFromID(resultID)
			count := obj.Count()
			res := make([]AVAssetTrack, count)
			for i := uint(0); i < count; i++ {
				item := obj.ObjectAtIndex(i)
				res[i] = AVAssetTrackFromID(item.GetID())
			}
			result = &res
		}
		handler(result, foundation.SafeErrorFrom(errID))
	})
	return objc.ID(block), func() { block.Release() }
}

// AVAssetTrackErrorHandler handles A callback that the system invokes after it finishes the loading request.
//   - track: The loaded track, or `nil` if no track with the specified identifier exists or if an error occurs.
//   - error: An error object if the request fails; otherwise, `nil`.
//
// The error can be type-asserted to *foundation.NSError for Domain, Code, and UserInfo.
//
// Used by:
//   - [AVAsset.LoadTrackWithTrackIDCompletionHandler]
//   - [AVURLAsset.FindCompatibleTrackForCompositionTrackCompletionHandler]
type AVAssetTrackErrorHandler = func(*AVAssetTrack, error)

// NewAVAssetTrackErrorBlock wraps a Go [AVAssetTrackErrorHandler] as an Objective-C block.
// The caller must defer the returned cleanup function.
//
// Used by:
//   - [AVAsset.LoadTrackWithTrackIDCompletionHandler]
//   - [AVURLAsset.FindCompatibleTrackForCompositionTrackCompletionHandler]
func NewAVAssetTrackErrorBlock(handler AVAssetTrackErrorHandler) (objc.ID, func()) {
	if handler == nil {
		return 0, func() {}
	}
	block := objc.NewBlock(func(b objc.Block, resultID objc.ID, errID objc.ID) {
		var result *AVAssetTrack
		if resultID != 0 {
			objc.Send[objc.ID](resultID, objc.Sel("retain"))
			v := AVAssetTrackFromID(resultID)
			result = &v
		}
		handler(result, foundation.SafeErrorFrom(errID))
	})
	return objc.ID(block), func() { block.Release() }
}

// AVAssetTrackSegmentErrorHandler handles A callback that the system invokes after it finishes the loading request.
//   - segment: The loaded track segment, or `nil` if an error occurs.
//   - error: An error object if the request fails; otherwise, `nil`.
//
// The error can be type-asserted to *foundation.NSError for Domain, Code, and UserInfo.
//
// Used by:
//   - [AVAssetTrack.LoadSegmentForTrackTimeCompletionHandler]
type AVAssetTrackSegmentErrorHandler = func(*AVAssetTrackSegment, error)

// NewAVAssetTrackSegmentErrorBlock wraps a Go [AVAssetTrackSegmentErrorHandler] as an Objective-C block.
// The caller must defer the returned cleanup function.
//
// Used by:
//   - [AVAssetTrack.LoadSegmentForTrackTimeCompletionHandler]
func NewAVAssetTrackSegmentErrorBlock(handler AVAssetTrackSegmentErrorHandler) (objc.ID, func()) {
	if handler == nil {
		return 0, func() {}
	}
	block := objc.NewBlock(func(b objc.Block, resultID objc.ID, errID objc.ID) {
		var result *AVAssetTrackSegment
		if resultID != 0 {
			objc.Send[objc.ID](resultID, objc.Sel("retain"))
			v := AVAssetTrackSegmentFromID(resultID)
			result = &v
		}
		handler(result, foundation.SafeErrorFrom(errID))
	})
	return objc.ID(block), func() { block.Release() }
}

// AVAsynchronousCIImageFilteringRequestHandler handles A block that AVFoundation calls when processing each video frame.
//   - request: An [AVAsynchronousCIImageFilteringRequest](<https://developer.apple.com/documentation/AVFoundation/AVAsynchronousCIImageFilteringRequest>) object representing the frame to be processed.
//
// Used by:
//   - [AVMutableVideoComposition.VideoCompositionWithAssetApplyingCIFiltersWithHandlerCompletionHandler]
//   - [AVMutableVideoComposition.VideoCompositionWithAssetApplyingCIFiltersWithHandler]
//   - [AVVideoComposition.VideoCompositionWithAssetApplyingCIFiltersWithHandlerCompletionHandler]
//   - [AVVideoComposition.VideoCompositionWithAssetApplyingCIFiltersWithHandler]
type AVAsynchronousCIImageFilteringRequestHandler = func(*objectivec.Object)

// NewAVAsynchronousCIImageFilteringRequestBlock wraps a Go [AVAsynchronousCIImageFilteringRequestHandler] as an Objective-C block.
// The caller must defer the returned cleanup function.
//
// Used by:
//   - [AVMutableVideoComposition.VideoCompositionWithAssetApplyingCIFiltersWithHandlerCompletionHandler]
//   - [AVMutableVideoComposition.VideoCompositionWithAssetApplyingCIFiltersWithHandler]
//   - [AVVideoComposition.VideoCompositionWithAssetApplyingCIFiltersWithHandlerCompletionHandler]
//   - [AVVideoComposition.VideoCompositionWithAssetApplyingCIFiltersWithHandler]
func NewAVAsynchronousCIImageFilteringRequestBlock(handler AVAsynchronousCIImageFilteringRequestHandler) (objc.ID, func()) {
	if handler == nil {
		return 0, func() {}
	}
	block := objc.NewBlock(func(b objc.Block, resultID objc.ID) {
		var result *objectivec.Object
		if resultID != 0 {
			objc.Send[objc.ID](resultID, objc.Sel("retain"))
			v := objectivec.ObjectFromID(resultID)
			result = &v
		}
		handler(result)
	})
	return objc.ID(block), func() { block.Release() }
}

// AVCaptionConversionWarningHandler handles The callback the system invokes when it finishes validation.
//
// Used by:
//   - [AVCaptionConversionValidator.ValidateCaptionConversionWithWarningHandler]
type AVCaptionConversionWarningHandler = func(*AVCaptionConversionWarning)

// NewAVCaptionConversionWarningBlock wraps a Go [AVCaptionConversionWarningHandler] as an Objective-C block.
// The caller must defer the returned cleanup function.
//
// Used by:
//   - [AVCaptionConversionValidator.ValidateCaptionConversionWithWarningHandler]
func NewAVCaptionConversionWarningBlock(handler AVCaptionConversionWarningHandler) (objc.ID, func()) {
	if handler == nil {
		return 0, func() {}
	}
	block := objc.NewBlock(func(b objc.Block, resultID objc.ID) {
		var result *AVCaptionConversionWarning
		if resultID != 0 {
			objc.Send[objc.ID](resultID, objc.Sel("retain"))
			v := AVCaptionConversionWarningFromID(resultID)
			result = &v
		}
		handler(result)
	})
	return objc.ID(block), func() { block.Release() }
}

// AVCompositionTrackArrayErrorHandler handles A callback that the system invokes after it finishes the loading operation.
//   - tracks: An array of tracks, which may be empty if no tracks with the specified media type exist. The value is `nil` if an error occurs.
//   - error: An error object if the request fails; otherwise, `nil`.
//
// The error can be type-asserted to *foundation.NSError for Domain, Code, and UserInfo.
//
// Used by:
//   - [AVComposition.LoadTracksWithMediaCharacteristicCompletionHandler]
//   - [AVComposition.LoadTracksWithMediaTypeCompletionHandler]
type AVCompositionTrackArrayErrorHandler = func(*[]AVCompositionTrack, error)

// NewAVCompositionTrackArrayErrorBlock wraps a Go [AVCompositionTrackArrayErrorHandler] as an Objective-C block.
// The caller must defer the returned cleanup function.
//
// Used by:
//   - [AVComposition.LoadTracksWithMediaCharacteristicCompletionHandler]
//   - [AVComposition.LoadTracksWithMediaTypeCompletionHandler]
func NewAVCompositionTrackArrayErrorBlock(handler AVCompositionTrackArrayErrorHandler) (objc.ID, func()) {
	if handler == nil {
		return 0, func() {}
	}
	block := objc.NewBlock(func(b objc.Block, resultID objc.ID, errID objc.ID) {
		var result *[]AVCompositionTrack
		if resultID != 0 {
			objc.Send[objc.ID](resultID, objc.Sel("retain"))
			obj := foundation.NSArrayFromID(resultID)
			count := obj.Count()
			res := make([]AVCompositionTrack, count)
			for i := uint(0); i < count; i++ {
				item := obj.ObjectAtIndex(i)
				res[i] = AVCompositionTrackFromID(item.GetID())
			}
			result = &res
		}
		handler(result, foundation.SafeErrorFrom(errID))
	})
	return objc.ID(block), func() { block.Release() }
}

// AVCompositionTrackErrorHandler handles A callback that the system invokes after it finishes the loading request.
//   - track: The loaded track, or `nil` if no track with the specified identifier exists or if an error occurs.
//   - error: An error object if the request fails; otherwise, `nil`.
//
// The error can be type-asserted to *foundation.NSError for Domain, Code, and UserInfo.
//
// Used by:
//   - [AVComposition.LoadTrackWithTrackIDCompletionHandler]
type AVCompositionTrackErrorHandler = func(*AVCompositionTrack, error)

// NewAVCompositionTrackErrorBlock wraps a Go [AVCompositionTrackErrorHandler] as an Objective-C block.
// The caller must defer the returned cleanup function.
//
// Used by:
//   - [AVComposition.LoadTrackWithTrackIDCompletionHandler]
func NewAVCompositionTrackErrorBlock(handler AVCompositionTrackErrorHandler) (objc.ID, func()) {
	if handler == nil {
		return 0, func() {}
	}
	block := objc.NewBlock(func(b objc.Block, resultID objc.ID, errID objc.ID) {
		var result *AVCompositionTrack
		if resultID != 0 {
			objc.Send[objc.ID](resultID, objc.Sel("retain"))
			v := AVCompositionTrackFromID(resultID)
			result = &v
		}
		handler(result, foundation.SafeErrorFrom(errID))
	})
	return objc.ID(block), func() { block.Release() }
}

// AVFragmentedAssetTrackArrayErrorHandler handles A callback that the system invokes after it finishes the loading operation.
//   - tracks: An array of tracks, which may be empty if no tracks with the specified media type exist. The value is `nil` if an error occurs.
//   - error: An error object if the request fails; otherwise, `nil`.
//
// The error can be type-asserted to *foundation.NSError for Domain, Code, and UserInfo.
//
// Used by:
//   - [AVFragmentedAsset.LoadTracksWithMediaCharacteristicCompletionHandler]
//   - [AVFragmentedAsset.LoadTracksWithMediaTypeCompletionHandler]
type AVFragmentedAssetTrackArrayErrorHandler = func(*[]AVFragmentedAssetTrack, error)

// NewAVFragmentedAssetTrackArrayErrorBlock wraps a Go [AVFragmentedAssetTrackArrayErrorHandler] as an Objective-C block.
// The caller must defer the returned cleanup function.
//
// Used by:
//   - [AVFragmentedAsset.LoadTracksWithMediaCharacteristicCompletionHandler]
//   - [AVFragmentedAsset.LoadTracksWithMediaTypeCompletionHandler]
func NewAVFragmentedAssetTrackArrayErrorBlock(handler AVFragmentedAssetTrackArrayErrorHandler) (objc.ID, func()) {
	if handler == nil {
		return 0, func() {}
	}
	block := objc.NewBlock(func(b objc.Block, resultID objc.ID, errID objc.ID) {
		var result *[]AVFragmentedAssetTrack
		if resultID != 0 {
			objc.Send[objc.ID](resultID, objc.Sel("retain"))
			obj := foundation.NSArrayFromID(resultID)
			count := obj.Count()
			res := make([]AVFragmentedAssetTrack, count)
			for i := uint(0); i < count; i++ {
				item := obj.ObjectAtIndex(i)
				res[i] = AVFragmentedAssetTrackFromID(item.GetID())
			}
			result = &res
		}
		handler(result, foundation.SafeErrorFrom(errID))
	})
	return objc.ID(block), func() { block.Release() }
}

// AVFragmentedAssetTrackErrorHandler handles A callback that the system invokes after it finishes the loading request.
//   - track: The loaded track, or `nil` if no track with the specified identifier exists or if an error occurs.
//   - error: An error object if the request fails; otherwise, `nil`.
//
// The error can be type-asserted to *foundation.NSError for Domain, Code, and UserInfo.
//
// Used by:
//   - [AVFragmentedAsset.LoadTrackWithTrackIDCompletionHandler]
type AVFragmentedAssetTrackErrorHandler = func(*AVFragmentedAssetTrack, error)

// NewAVFragmentedAssetTrackErrorBlock wraps a Go [AVFragmentedAssetTrackErrorHandler] as an Objective-C block.
// The caller must defer the returned cleanup function.
//
// Used by:
//   - [AVFragmentedAsset.LoadTrackWithTrackIDCompletionHandler]
func NewAVFragmentedAssetTrackErrorBlock(handler AVFragmentedAssetTrackErrorHandler) (objc.ID, func()) {
	if handler == nil {
		return 0, func() {}
	}
	block := objc.NewBlock(func(b objc.Block, resultID objc.ID, errID objc.ID) {
		var result *AVFragmentedAssetTrack
		if resultID != 0 {
			objc.Send[objc.ID](resultID, objc.Sel("retain"))
			v := AVFragmentedAssetTrackFromID(resultID)
			result = &v
		}
		handler(result, foundation.SafeErrorFrom(errID))
	})
	return objc.ID(block), func() { block.Release() }
}

// AVFragmentedMovieTrackArrayErrorHandler handles A callback that the system invokes after it finishes the loading operation.
//   - tracks: An array of tracks, which may be empty if no tracks with the specified media type exist. The value is `nil` if an error occurs.
//   - error: An error object if the request fails; otherwise, `nil`.
//
// The error can be type-asserted to *foundation.NSError for Domain, Code, and UserInfo.
//
// Used by:
//   - [AVFragmentedMovie.LoadTracksWithMediaCharacteristicCompletionHandler]
//   - [AVFragmentedMovie.LoadTracksWithMediaTypeCompletionHandler]
type AVFragmentedMovieTrackArrayErrorHandler = func(*[]AVFragmentedMovieTrack, error)

// NewAVFragmentedMovieTrackArrayErrorBlock wraps a Go [AVFragmentedMovieTrackArrayErrorHandler] as an Objective-C block.
// The caller must defer the returned cleanup function.
//
// Used by:
//   - [AVFragmentedMovie.LoadTracksWithMediaCharacteristicCompletionHandler]
//   - [AVFragmentedMovie.LoadTracksWithMediaTypeCompletionHandler]
func NewAVFragmentedMovieTrackArrayErrorBlock(handler AVFragmentedMovieTrackArrayErrorHandler) (objc.ID, func()) {
	if handler == nil {
		return 0, func() {}
	}
	block := objc.NewBlock(func(b objc.Block, resultID objc.ID, errID objc.ID) {
		var result *[]AVFragmentedMovieTrack
		if resultID != 0 {
			objc.Send[objc.ID](resultID, objc.Sel("retain"))
			obj := foundation.NSArrayFromID(resultID)
			count := obj.Count()
			res := make([]AVFragmentedMovieTrack, count)
			for i := uint(0); i < count; i++ {
				item := obj.ObjectAtIndex(i)
				res[i] = AVFragmentedMovieTrackFromID(item.GetID())
			}
			result = &res
		}
		handler(result, foundation.SafeErrorFrom(errID))
	})
	return objc.ID(block), func() { block.Release() }
}

// AVFragmentedMovieTrackErrorHandler handles A callback that the system invokes after it finishes the loading request.
//   - track: The loaded track, or `nil` if no track with the specified identifier exists or if an error occurs.
//   - error: An error object if the request fails; otherwise, `nil`.
//
// The error can be type-asserted to *foundation.NSError for Domain, Code, and UserInfo.
//
// Used by:
//   - [AVFragmentedMovie.LoadTrackWithTrackIDCompletionHandler]
type AVFragmentedMovieTrackErrorHandler = func(*AVFragmentedMovieTrack, error)

// NewAVFragmentedMovieTrackErrorBlock wraps a Go [AVFragmentedMovieTrackErrorHandler] as an Objective-C block.
// The caller must defer the returned cleanup function.
//
// Used by:
//   - [AVFragmentedMovie.LoadTrackWithTrackIDCompletionHandler]
func NewAVFragmentedMovieTrackErrorBlock(handler AVFragmentedMovieTrackErrorHandler) (objc.ID, func()) {
	if handler == nil {
		return 0, func() {}
	}
	block := objc.NewBlock(func(b objc.Block, resultID objc.ID, errID objc.ID) {
		var result *AVFragmentedMovieTrack
		if resultID != 0 {
			objc.Send[objc.ID](resultID, objc.Sel("retain"))
			v := AVFragmentedMovieTrackFromID(resultID)
			result = &v
		}
		handler(result, foundation.SafeErrorFrom(errID))
	})
	return objc.ID(block), func() { block.Release() }
}

// AVMediaSelectionGroupErrorHandler handles A callback that the system invokes after it finishes the loading request.
//   - mediaSelectionGroup: The loaded media selection group, or `nil` if no group is available or if an error occurs.
//   - error: An error object if the request fails; otherwise, `nil`.
//
// The error can be type-asserted to *foundation.NSError for Domain, Code, and UserInfo.
//
// Used by:
//   - [AVAsset.LoadMediaSelectionGroupForMediaCharacteristicCompletionHandler]
type AVMediaSelectionGroupErrorHandler = func(*AVMediaSelectionGroup, error)

// NewAVMediaSelectionGroupErrorBlock wraps a Go [AVMediaSelectionGroupErrorHandler] as an Objective-C block.
// The caller must defer the returned cleanup function.
//
// Used by:
//   - [AVAsset.LoadMediaSelectionGroupForMediaCharacteristicCompletionHandler]
func NewAVMediaSelectionGroupErrorBlock(handler AVMediaSelectionGroupErrorHandler) (objc.ID, func()) {
	if handler == nil {
		return 0, func() {}
	}
	block := objc.NewBlock(func(b objc.Block, resultID objc.ID, errID objc.ID) {
		var result *AVMediaSelectionGroup
		if resultID != 0 {
			objc.Send[objc.ID](resultID, objc.Sel("retain"))
			v := AVMediaSelectionGroupFromID(resultID)
			result = &v
		}
		handler(result, foundation.SafeErrorFrom(errID))
	})
	return objc.ID(block), func() { block.Release() }
}

// AVMetadataItemArrayErrorHandler handles A callback that the system invokes after it finishes the loading request.
//   - metadata: An array of metadata items, which may be empty if there are no items of the specified format. The value is `nil` if an error occurs.
//   - error: An error object if the request fails; otherwise, `nil`.
//
// The error can be type-asserted to *foundation.NSError for Domain, Code, and UserInfo.
//
// Used by:
//   - [AVAsset.LoadMetadataForFormatCompletionHandler]
//   - [AVAssetTrack.LoadMetadataForFormatCompletionHandler]
type AVMetadataItemArrayErrorHandler = func(*[]AVMetadataItem, error)

// NewAVMetadataItemArrayErrorBlock wraps a Go [AVMetadataItemArrayErrorHandler] as an Objective-C block.
// The caller must defer the returned cleanup function.
//
// Used by:
//   - [AVAsset.LoadMetadataForFormatCompletionHandler]
//   - [AVAssetTrack.LoadMetadataForFormatCompletionHandler]
func NewAVMetadataItemArrayErrorBlock(handler AVMetadataItemArrayErrorHandler) (objc.ID, func()) {
	if handler == nil {
		return 0, func() {}
	}
	block := objc.NewBlock(func(b objc.Block, resultID objc.ID, errID objc.ID) {
		var result *[]AVMetadataItem
		if resultID != 0 {
			objc.Send[objc.ID](resultID, objc.Sel("retain"))
			obj := foundation.NSArrayFromID(resultID)
			count := obj.Count()
			res := make([]AVMetadataItem, count)
			for i := uint(0); i < count; i++ {
				item := obj.ObjectAtIndex(i)
				res[i] = AVMetadataItemFromID(item.GetID())
			}
			result = &res
		}
		handler(result, foundation.SafeErrorFrom(errID))
	})
	return objc.ID(block), func() { block.Release() }
}

// AVMetadataItemValueRequestHandler handles A block that loads the value of the metadata item.
//
// Used by:
//   - [AVMetadataItem.MetadataItemWithPropertiesOfMetadataItemValueLoadingHandler]
//   - [AVMutableMetadataItem.MetadataItemWithPropertiesOfMetadataItemValueLoadingHandler]
type AVMetadataItemValueRequestHandler = func(*AVMetadataItemValueRequest)

// NewAVMetadataItemValueRequestBlock wraps a Go [AVMetadataItemValueRequestHandler] as an Objective-C block.
// The caller must defer the returned cleanup function.
//
// Used by:
//   - [AVMetadataItem.MetadataItemWithPropertiesOfMetadataItemValueLoadingHandler]
//   - [AVMutableMetadataItem.MetadataItemWithPropertiesOfMetadataItemValueLoadingHandler]
func NewAVMetadataItemValueRequestBlock(handler AVMetadataItemValueRequestHandler) (objc.ID, func()) {
	if handler == nil {
		return 0, func() {}
	}
	block := objc.NewBlock(func(b objc.Block, resultID objc.ID) {
		var result *AVMetadataItemValueRequest
		if resultID != 0 {
			objc.Send[objc.ID](resultID, objc.Sel("retain"))
			v := AVMetadataItemValueRequestFromID(resultID)
			result = &v
		}
		handler(result)
	})
	return objc.ID(block), func() { block.Release() }
}

// AVMovieTrackArrayErrorHandler handles A callback that the system invokes after it finishes the loading operation.
//   - tracks: An array of tracks, which may be empty if no tracks with the specified media type exist. The value is `nil` if an error occurs.
//   - error: An error object if the request fails; otherwise, `nil`.
//
// The error can be type-asserted to *foundation.NSError for Domain, Code, and UserInfo.
//
// Used by:
//   - [AVMovie.LoadTracksWithMediaCharacteristicCompletionHandler]
//   - [AVMovie.LoadTracksWithMediaTypeCompletionHandler]
type AVMovieTrackArrayErrorHandler = func(*[]AVMovieTrack, error)

// NewAVMovieTrackArrayErrorBlock wraps a Go [AVMovieTrackArrayErrorHandler] as an Objective-C block.
// The caller must defer the returned cleanup function.
//
// Used by:
//   - [AVMovie.LoadTracksWithMediaCharacteristicCompletionHandler]
//   - [AVMovie.LoadTracksWithMediaTypeCompletionHandler]
func NewAVMovieTrackArrayErrorBlock(handler AVMovieTrackArrayErrorHandler) (objc.ID, func()) {
	if handler == nil {
		return 0, func() {}
	}
	block := objc.NewBlock(func(b objc.Block, resultID objc.ID, errID objc.ID) {
		var result *[]AVMovieTrack
		if resultID != 0 {
			objc.Send[objc.ID](resultID, objc.Sel("retain"))
			obj := foundation.NSArrayFromID(resultID)
			count := obj.Count()
			res := make([]AVMovieTrack, count)
			for i := uint(0); i < count; i++ {
				item := obj.ObjectAtIndex(i)
				res[i] = AVMovieTrackFromID(item.GetID())
			}
			result = &res
		}
		handler(result, foundation.SafeErrorFrom(errID))
	})
	return objc.ID(block), func() { block.Release() }
}

// AVMovieTrackErrorHandler handles A callback that the system invokes after it finishes the loading request.
//   - track: The loaded track, or `nil` if no track with the specified identifier exists or if an error occurs.
//   - error: An error object if the request fails; otherwise, `nil`.
//
// The error can be type-asserted to *foundation.NSError for Domain, Code, and UserInfo.
//
// Used by:
//   - [AVMovie.LoadTrackWithTrackIDCompletionHandler]
type AVMovieTrackErrorHandler = func(*AVMovieTrack, error)

// NewAVMovieTrackErrorBlock wraps a Go [AVMovieTrackErrorHandler] as an Objective-C block.
// The caller must defer the returned cleanup function.
//
// Used by:
//   - [AVMovie.LoadTrackWithTrackIDCompletionHandler]
func NewAVMovieTrackErrorBlock(handler AVMovieTrackErrorHandler) (objc.ID, func()) {
	if handler == nil {
		return 0, func() {}
	}
	block := objc.NewBlock(func(b objc.Block, resultID objc.ID, errID objc.ID) {
		var result *AVMovieTrack
		if resultID != 0 {
			objc.Send[objc.ID](resultID, objc.Sel("retain"))
			v := AVMovieTrackFromID(resultID)
			result = &v
		}
		handler(result, foundation.SafeErrorFrom(errID))
	})
	return objc.ID(block), func() { block.Release() }
}

// AVMutableCompositionTrackArrayErrorHandler handles A callback that the system invokes after it finishes the loading operation.
//   - tracks: An array of tracks, which may be empty if no tracks with the specified media type exist. The value is `nil` if an error occurs.
//   - error: An error object if the request fails; otherwise, `nil`.
//
// The error can be type-asserted to *foundation.NSError for Domain, Code, and UserInfo.
//
// Used by:
//   - [AVMutableComposition.LoadTracksWithMediaCharacteristicCompletionHandler]
//   - [AVMutableComposition.LoadTracksWithMediaTypeCompletionHandler]
type AVMutableCompositionTrackArrayErrorHandler = func(*[]AVMutableCompositionTrack, error)

// NewAVMutableCompositionTrackArrayErrorBlock wraps a Go [AVMutableCompositionTrackArrayErrorHandler] as an Objective-C block.
// The caller must defer the returned cleanup function.
//
// Used by:
//   - [AVMutableComposition.LoadTracksWithMediaCharacteristicCompletionHandler]
//   - [AVMutableComposition.LoadTracksWithMediaTypeCompletionHandler]
func NewAVMutableCompositionTrackArrayErrorBlock(handler AVMutableCompositionTrackArrayErrorHandler) (objc.ID, func()) {
	if handler == nil {
		return 0, func() {}
	}
	block := objc.NewBlock(func(b objc.Block, resultID objc.ID, errID objc.ID) {
		var result *[]AVMutableCompositionTrack
		if resultID != 0 {
			objc.Send[objc.ID](resultID, objc.Sel("retain"))
			obj := foundation.NSArrayFromID(resultID)
			count := obj.Count()
			res := make([]AVMutableCompositionTrack, count)
			for i := uint(0); i < count; i++ {
				item := obj.ObjectAtIndex(i)
				res[i] = AVMutableCompositionTrackFromID(item.GetID())
			}
			result = &res
		}
		handler(result, foundation.SafeErrorFrom(errID))
	})
	return objc.ID(block), func() { block.Release() }
}

// AVMutableCompositionTrackErrorHandler handles A callback that the system invokes after it finishes the loading request.
//   - track: The loaded track, or `nil` if no track with the specified identifier exists or if an error occurs.
//   - error: An error object if the request fails; otherwise, `nil`.
//
// The error can be type-asserted to *foundation.NSError for Domain, Code, and UserInfo.
//
// Used by:
//   - [AVMutableComposition.LoadTrackWithTrackIDCompletionHandler]
type AVMutableCompositionTrackErrorHandler = func(*AVMutableCompositionTrack, error)

// NewAVMutableCompositionTrackErrorBlock wraps a Go [AVMutableCompositionTrackErrorHandler] as an Objective-C block.
// The caller must defer the returned cleanup function.
//
// Used by:
//   - [AVMutableComposition.LoadTrackWithTrackIDCompletionHandler]
func NewAVMutableCompositionTrackErrorBlock(handler AVMutableCompositionTrackErrorHandler) (objc.ID, func()) {
	if handler == nil {
		return 0, func() {}
	}
	block := objc.NewBlock(func(b objc.Block, resultID objc.ID, errID objc.ID) {
		var result *AVMutableCompositionTrack
		if resultID != 0 {
			objc.Send[objc.ID](resultID, objc.Sel("retain"))
			v := AVMutableCompositionTrackFromID(resultID)
			result = &v
		}
		handler(result, foundation.SafeErrorFrom(errID))
	})
	return objc.ID(block), func() { block.Release() }
}

// AVMutableMovieTrackArrayErrorHandler handles A callback that the system invokes after it finishes the loading operation.
//   - tracks: An array of tracks, which may be empty if no tracks with the specified media type exist. The value is `nil` if an error occurs.
//   - error: An error object if the request fails; otherwise, `nil`.
//
// The error can be type-asserted to *foundation.NSError for Domain, Code, and UserInfo.
//
// Used by:
//   - [AVMutableMovie.LoadTracksWithMediaCharacteristicCompletionHandler]
//   - [AVMutableMovie.LoadTracksWithMediaTypeCompletionHandler]
type AVMutableMovieTrackArrayErrorHandler = func(*[]AVMutableMovieTrack, error)

// NewAVMutableMovieTrackArrayErrorBlock wraps a Go [AVMutableMovieTrackArrayErrorHandler] as an Objective-C block.
// The caller must defer the returned cleanup function.
//
// Used by:
//   - [AVMutableMovie.LoadTracksWithMediaCharacteristicCompletionHandler]
//   - [AVMutableMovie.LoadTracksWithMediaTypeCompletionHandler]
func NewAVMutableMovieTrackArrayErrorBlock(handler AVMutableMovieTrackArrayErrorHandler) (objc.ID, func()) {
	if handler == nil {
		return 0, func() {}
	}
	block := objc.NewBlock(func(b objc.Block, resultID objc.ID, errID objc.ID) {
		var result *[]AVMutableMovieTrack
		if resultID != 0 {
			objc.Send[objc.ID](resultID, objc.Sel("retain"))
			obj := foundation.NSArrayFromID(resultID)
			count := obj.Count()
			res := make([]AVMutableMovieTrack, count)
			for i := uint(0); i < count; i++ {
				item := obj.ObjectAtIndex(i)
				res[i] = AVMutableMovieTrackFromID(item.GetID())
			}
			result = &res
		}
		handler(result, foundation.SafeErrorFrom(errID))
	})
	return objc.ID(block), func() { block.Release() }
}

// AVMutableMovieTrackErrorHandler handles A callback that the system invokes after it finishes the loading request.
//   - track: The loaded track, or `nil` if no track with the specified identifier exists or if an error occurs.
//   - error: An error object if the request fails; otherwise, `nil`.
//
// The error can be type-asserted to *foundation.NSError for Domain, Code, and UserInfo.
//
// Used by:
//   - [AVMutableMovie.LoadTrackWithTrackIDCompletionHandler]
type AVMutableMovieTrackErrorHandler = func(*AVMutableMovieTrack, error)

// NewAVMutableMovieTrackErrorBlock wraps a Go [AVMutableMovieTrackErrorHandler] as an Objective-C block.
// The caller must defer the returned cleanup function.
//
// Used by:
//   - [AVMutableMovie.LoadTrackWithTrackIDCompletionHandler]
func NewAVMutableMovieTrackErrorBlock(handler AVMutableMovieTrackErrorHandler) (objc.ID, func()) {
	if handler == nil {
		return 0, func() {}
	}
	block := objc.NewBlock(func(b objc.Block, resultID objc.ID, errID objc.ID) {
		var result *AVMutableMovieTrack
		if resultID != 0 {
			objc.Send[objc.ID](resultID, objc.Sel("retain"))
			v := AVMutableMovieTrackFromID(resultID)
			result = &v
		}
		handler(result, foundation.SafeErrorFrom(errID))
	})
	return objc.ID(block), func() { block.Release() }
}

// AVMutableVideoCompositionErrorHandler handles A callback the system invokes with the created video composition, or an error if a failure occurs.
// The error can be type-asserted to *foundation.NSError for Domain, Code, and UserInfo.
//
// Used by:
//   - [AVMutableVideoComposition.VideoCompositionWithAssetApplyingCIFiltersWithHandlerCompletionHandler]
//   - [AVMutableVideoComposition.VideoCompositionWithPropertiesOfAssetCompletionHandler]
//   - [AVMutableVideoComposition.VideoCompositionWithPropertiesOfAssetPrototypeInstructionCompletionHandler]
type AVMutableVideoCompositionErrorHandler = func(*AVMutableVideoComposition, error)

// NewAVMutableVideoCompositionErrorBlock wraps a Go [AVMutableVideoCompositionErrorHandler] as an Objective-C block.
// The caller must defer the returned cleanup function.
//
// Used by:
//   - [AVMutableVideoComposition.VideoCompositionWithAssetApplyingCIFiltersWithHandlerCompletionHandler]
//   - [AVMutableVideoComposition.VideoCompositionWithPropertiesOfAssetCompletionHandler]
//   - [AVMutableVideoComposition.VideoCompositionWithPropertiesOfAssetPrototypeInstructionCompletionHandler]
func NewAVMutableVideoCompositionErrorBlock(handler AVMutableVideoCompositionErrorHandler) (objc.ID, func()) {
	if handler == nil {
		return 0, func() {}
	}
	block := objc.NewBlock(func(b objc.Block, resultID objc.ID, errID objc.ID) {
		var result *AVMutableVideoComposition
		if resultID != 0 {
			objc.Send[objc.ID](resultID, objc.Sel("retain"))
			v := AVMutableVideoCompositionFromID(resultID)
			result = &v
		}
		handler(result, foundation.SafeErrorFrom(errID))
	})
	return objc.ID(block), func() { block.Release() }
}

// AVTimedMetadataGroupArrayErrorHandler handles A callback that the system invokes after it finishes the loading request.
//   - metadataGroups: An array of metadata groups, which may be empty if no groups exist for the specified languages. The value is `nil` if an error occurs.
//   - error: An error object if the request fails; otherwise, `nil`.
//
// The error can be type-asserted to *foundation.NSError for Domain, Code, and UserInfo.
//
// Used by:
//   - [AVAsset.LoadChapterMetadataGroupsBestMatchingPreferredLanguagesCompletionHandler]
//   - [AVAsset.LoadChapterMetadataGroupsWithTitleLocaleContainingItemsWithCommonKeysCompletionHandler]
type AVTimedMetadataGroupArrayErrorHandler = func(*[]AVTimedMetadataGroup, error)

// NewAVTimedMetadataGroupArrayErrorBlock wraps a Go [AVTimedMetadataGroupArrayErrorHandler] as an Objective-C block.
// The caller must defer the returned cleanup function.
//
// Used by:
//   - [AVAsset.LoadChapterMetadataGroupsBestMatchingPreferredLanguagesCompletionHandler]
//   - [AVAsset.LoadChapterMetadataGroupsWithTitleLocaleContainingItemsWithCommonKeysCompletionHandler]
func NewAVTimedMetadataGroupArrayErrorBlock(handler AVTimedMetadataGroupArrayErrorHandler) (objc.ID, func()) {
	if handler == nil {
		return 0, func() {}
	}
	block := objc.NewBlock(func(b objc.Block, resultID objc.ID, errID objc.ID) {
		var result *[]AVTimedMetadataGroup
		if resultID != 0 {
			objc.Send[objc.ID](resultID, objc.Sel("retain"))
			obj := foundation.NSArrayFromID(resultID)
			count := obj.Count()
			res := make([]AVTimedMetadataGroup, count)
			for i := uint(0); i < count; i++ {
				item := obj.ObjectAtIndex(i)
				res[i] = AVTimedMetadataGroupFromID(item.GetID())
			}
			result = &res
		}
		handler(result, foundation.SafeErrorFrom(errID))
	})
	return objc.ID(block), func() { block.Release() }
}

// AVVideoCompositionErrorHandler handles A block the system calls when it finishes creating the new video composition.
// The error can be type-asserted to *foundation.NSError for Domain, Code, and UserInfo.
//
// Used by:
//   - [AVVideoComposition.VideoCompositionWithAssetApplyingCIFiltersWithHandlerCompletionHandler]
//   - [AVVideoComposition.VideoCompositionWithPropertiesOfAssetCompletionHandler]
type AVVideoCompositionErrorHandler = func(*AVVideoComposition, error)

// NewAVVideoCompositionErrorBlock wraps a Go [AVVideoCompositionErrorHandler] as an Objective-C block.
// The caller must defer the returned cleanup function.
//
// Used by:
//   - [AVVideoComposition.VideoCompositionWithAssetApplyingCIFiltersWithHandlerCompletionHandler]
//   - [AVVideoComposition.VideoCompositionWithPropertiesOfAssetCompletionHandler]
func NewAVVideoCompositionErrorBlock(handler AVVideoCompositionErrorHandler) (objc.ID, func()) {
	if handler == nil {
		return 0, func() {}
	}
	block := objc.NewBlock(func(b objc.Block, resultID objc.ID, errID objc.ID) {
		var result *AVVideoComposition
		if resultID != 0 {
			objc.Send[objc.ID](resultID, objc.Sel("retain"))
			v := AVVideoCompositionFromID(resultID)
			result = &v
		}
		handler(result, foundation.SafeErrorFrom(errID))
	})
	return objc.ID(block), func() { block.Release() }
}

// AVVideoPerformanceMetricsHandler is the signature for a completion handler block.
//
// Used by:
//   - [AVSampleBufferVideoRenderer.LoadVideoPerformanceMetricsWithCompletionHandler]
type AVVideoPerformanceMetricsHandler = func(*AVVideoPerformanceMetrics)

// NewAVVideoPerformanceMetricsBlock wraps a Go [AVVideoPerformanceMetricsHandler] as an Objective-C block.
// The caller must defer the returned cleanup function.
//
// Used by:
//   - [AVSampleBufferVideoRenderer.LoadVideoPerformanceMetricsWithCompletionHandler]
func NewAVVideoPerformanceMetricsBlock(handler AVVideoPerformanceMetricsHandler) (objc.ID, func()) {
	if handler == nil {
		return 0, func() {}
	}
	block := objc.NewBlock(func(b objc.Block, resultID objc.ID) {
		var result *AVVideoPerformanceMetrics
		if resultID != 0 {
			objc.Send[objc.ID](resultID, objc.Sel("retain"))
			v := AVVideoPerformanceMetricsFromID(resultID)
			result = &v
		}
		handler(result)
	})
	return objc.ID(block), func() { block.Release() }
}

// BoolErrorHandler handles A completion block to be called on a serial dispatch queue after the photo output has finished preparing resources.
//   - prepared: If sufficient resources could not be allocated, this parameter is [false](<https://developer.apple.com/documentation/Swift/false>), and the `error` parameter contains a non-`nil` error value.
//   - error: The value is non-`nil` if an error is encountered.
//
// The error can be type-asserted to *foundation.NSError for Domain, Code, and UserInfo.
//
// Used by:
//   - [AVCapturePhotoOutput.SetPreparedPhotoSettingsArrayCompletionHandler]
//   - [AVCaptureStillImageOutput.PrepareToCaptureStillImageBracketFromConnectionWithSettingsArrayCompletionHandler]
//   - [AVPlayerItem.RequestPlaybackRestrictionsAuthorization]
//   - [AVSampleBufferGenerator.NotifyOfDataReadyForSampleBufferCompletionHandler]
//   - [AVVideoComposition.DetermineValidityForAssetTimeRangeValidationDelegateCompletionHandler]
type BoolErrorHandler = func(bool, error)

// NewBoolErrorBlock wraps a Go [BoolErrorHandler] as an Objective-C block.
// The caller must defer the returned cleanup function.
//
// Used by:
//   - [AVCapturePhotoOutput.SetPreparedPhotoSettingsArrayCompletionHandler]
//   - [AVCaptureStillImageOutput.PrepareToCaptureStillImageBracketFromConnectionWithSettingsArrayCompletionHandler]
//   - [AVPlayerItem.RequestPlaybackRestrictionsAuthorization]
//   - [AVSampleBufferGenerator.NotifyOfDataReadyForSampleBufferCompletionHandler]
//   - [AVVideoComposition.DetermineValidityForAssetTimeRangeValidationDelegateCompletionHandler]
func NewBoolErrorBlock(handler BoolErrorHandler) (objc.ID, func()) {
	if handler == nil {
		return 0, func() {}
	}
	block := objc.NewBlock(func(b objc.Block, primitiveVal bool, errID objc.ID) {
		handler(primitiveVal, foundation.SafeErrorFrom(errID))
	})
	return objc.ID(block), func() { block.Release() }
}

// BoolHandler handles A callback the system passes a Boolean result when it determines the compatibility of the preset.
//   - finished: Indicates whether the seek operation completed.
//
// Used by:
//   - [AVAssetExportSession.DetermineCompatibilityOfExportPresetWithAssetOutputFileTypeCompletionHandler]
//   - [AVCaptureDevice.RequestAccessForMediaTypeCompletionHandler]
//   - [AVExternalStorageDevice.RequestAccessWithCompletionHandler]
//   - [AVPlayer.PrerollAtRateCompletionHandler]
//   - [AVPlayer.SeekToDateCompletionHandler]
//   - [AVPlayer.SeekToTimeCompletionHandler]
//   - [AVPlayer.SeekToTimeToleranceBeforeToleranceAfterCompletionHandler]
//   - [AVPlayerItem.SeekToDateCompletionHandler]
//   - [AVPlayerItem.SeekToTimeCompletionHandler]
//   - [AVPlayerItem.SeekToTimeToleranceBeforeToleranceAfterCompletionHandler]
//   - [AVPlayerItemIntegratedTimeline.AddBoundaryTimeObserverForSegmentOffsetsIntoSegmentQueueUsingBlock]
//   - [AVPlayerItemIntegratedTimeline.SeekToDateCompletionHandler]
//   - [AVPlayerItemIntegratedTimeline.SeekToTimeToleranceBeforeToleranceAfterCompletionHandler]
//   - [AVSampleBufferAudioRenderer.FlushFromSourceTimeCompletionHandler]
//   - [AVSampleBufferRenderSynchronizer.RemoveRendererAtTimeCompletionHandler]
type BoolHandler = func(bool)

// NewBoolBlock wraps a Go [BoolHandler] as an Objective-C block.
// The caller must defer the returned cleanup function.
//
// Used by:
//   - [AVAssetExportSession.DetermineCompatibilityOfExportPresetWithAssetOutputFileTypeCompletionHandler]
//   - [AVCaptureDevice.RequestAccessForMediaTypeCompletionHandler]
//   - [AVExternalStorageDevice.RequestAccessWithCompletionHandler]
//   - [AVPlayer.PrerollAtRateCompletionHandler]
//   - [AVPlayer.SeekToDateCompletionHandler]
//   - [AVPlayer.SeekToTimeCompletionHandler]
//   - [AVPlayer.SeekToTimeToleranceBeforeToleranceAfterCompletionHandler]
//   - [AVPlayerItem.SeekToDateCompletionHandler]
//   - [AVPlayerItem.SeekToTimeCompletionHandler]
//   - [AVPlayerItem.SeekToTimeToleranceBeforeToleranceAfterCompletionHandler]
//   - [AVPlayerItemIntegratedTimeline.AddBoundaryTimeObserverForSegmentOffsetsIntoSegmentQueueUsingBlock]
//   - [AVPlayerItemIntegratedTimeline.SeekToDateCompletionHandler]
//   - [AVPlayerItemIntegratedTimeline.SeekToTimeToleranceBeforeToleranceAfterCompletionHandler]
//   - [AVSampleBufferAudioRenderer.FlushFromSourceTimeCompletionHandler]
//   - [AVSampleBufferRenderSynchronizer.RemoveRendererAtTimeCompletionHandler]
func NewBoolBlock(handler BoolHandler) (objc.ID, func()) {
	if handler == nil {
		return 0, func() {}
	}
	block := objc.NewBlock(func(b objc.Block, primitiveVal bool) {
		handler(primitiveVal)
	})
	return objc.ID(block), func() { block.Release() }
}

// CGImageRefCMTimeErrorHandler handles A callback that the image generator invokes with the result of the request.
//
// Used by:
//   - [AVAssetImageGenerator.GenerateCGImageAsynchronouslyForTimeCompletionHandler]
type CGImageRefCMTimeErrorHandler = func(coremedia.CMTime, error)

// CMPersistentTrackIDErrorHandler handles A completion handler the system calls after it finishes the request.
// The error can be type-asserted to *foundation.NSError for Domain, Code, and UserInfo.
//
// Used by:
//   - [AVAsset.FindUnusedTrackIDWithCompletionHandler]
type CMPersistentTrackIDErrorHandler = func(coremedia.CMPersistentTrackID, error)

// NewCMPersistentTrackIDErrorBlock wraps a Go [CMPersistentTrackIDErrorHandler] as an Objective-C block.
// The caller must defer the returned cleanup function.
//
// Used by:
//   - [AVAsset.FindUnusedTrackIDWithCompletionHandler]
func NewCMPersistentTrackIDErrorBlock(handler CMPersistentTrackIDErrorHandler) (objc.ID, func()) {
	if handler == nil {
		return 0, func() {}
	}
	block := objc.NewBlock(func(b objc.Block, primitiveVal coremedia.CMPersistentTrackID, errID objc.ID) {
		handler(primitiveVal, foundation.SafeErrorFrom(errID))
	})
	return objc.ID(block), func() { block.Release() }
}

// CMSampleBufferRefAVCaptureBracketedStillImageSettingsErrorHandler handles A user provided block that will be called asynchronously as each still image in the bracket is captured.
//   - sampleBuffer: If the capture request is successful,  contains a valid CMSampleBuffer.
//   - stillImageSettings: Contains the [AVCaptureBracketedStillImageSettings](<https://developer.apple.com/documentation/AVFoundation/AVCaptureBracketedStillImageSettings>) object corresponding to this still image.
//   - error: If the bracketed capture fails, `sampleBuffer` is [NULL] and error is non-`nil`.
//
// The error can be type-asserted to *foundation.NSError for Domain, Code, and UserInfo.
//
// Used by:
//   - [AVCaptureStillImageOutput.CaptureStillImageBracketAsynchronouslyFromConnectionWithSettingsArrayCompletionHandler]
type CMSampleBufferRefAVCaptureBracketedStillImageSettingsErrorHandler = func(coremedia.CMSampleBufferRef, *objectivec.Object, error)

// NewCMSampleBufferRefAVCaptureBracketedStillImageSettingsErrorBlock wraps a Go [CMSampleBufferRefAVCaptureBracketedStillImageSettingsErrorHandler] as an Objective-C block.
// The caller must defer the returned cleanup function.
//
// Used by:
//   - [AVCaptureStillImageOutput.CaptureStillImageBracketAsynchronouslyFromConnectionWithSettingsArrayCompletionHandler]
func NewCMSampleBufferRefAVCaptureBracketedStillImageSettingsErrorBlock(handler CMSampleBufferRefAVCaptureBracketedStillImageSettingsErrorHandler) (objc.ID, func()) {
	if handler == nil {
		return 0, func() {}
	}
	block := objc.NewBlock(func(b objc.Block, primitive coremedia.CMSampleBufferRef, extra0ID objc.ID, errID objc.ID) {
		var extra0 *objectivec.Object
		if extra0ID != 0 {
			objc.Send[objc.ID](extra0ID, objc.Sel("retain"))
			v := objectivec.ObjectFromID(extra0ID)
			extra0 = &v
		}
		handler(primitive, extra0, foundation.SafeErrorFrom(errID))
	})
	return objc.ID(block), func() { block.Release() }
}

// CMSampleBufferRefErrorHandler handles A block to invoke after the image has been captured.
//   - imageDataSampleBuffer: The data that was captured.
//   - error: If the request could not be completed, an [NSError] object that describes the problem; otherwise `nil`.
//
// The error can be type-asserted to *foundation.NSError for Domain, Code, and UserInfo.
//
// Used by:
//   - [AVCaptureStillImageOutput.CaptureStillImageAsynchronouslyFromConnectionCompletionHandler]
type CMSampleBufferRefErrorHandler = func(coremedia.CMSampleBufferRef, error)

// NewCMSampleBufferRefErrorBlock wraps a Go [CMSampleBufferRefErrorHandler] as an Objective-C block.
// The caller must defer the returned cleanup function.
//
// Used by:
//   - [AVCaptureStillImageOutput.CaptureStillImageAsynchronouslyFromConnectionCompletionHandler]
func NewCMSampleBufferRefErrorBlock(handler CMSampleBufferRefErrorHandler) (objc.ID, func()) {
	if handler == nil {
		return 0, func() {}
	}
	block := objc.NewBlock(func(b objc.Block, primitiveVal coremedia.CMSampleBufferRef, errID objc.ID) {
		handler(primitiveVal, foundation.SafeErrorFrom(errID))
	})
	return objc.ID(block), func() { block.Release() }
}

// CMTimeCGImageRefCMTimeIntErrorHandler handles A callback that the image generator invokes for each requested image time.
//
// Used by:
//   - [AVAssetImageGenerator.GenerateCGImagesAsynchronouslyForTimesCompletionHandler]
type CMTimeCGImageRefCMTimeIntErrorHandler = func(*coregraphics.CGImageRef, coremedia.CMTime, int, error)

// CMTimeErrorHandler handles A callback the system invokes when it finishes its estimation.
//   - time: A [CMTime](<https://developer.apple.com/documentation/CoreMedia/CMTime>) value, which is [invalid](<https://developer.apple.com/documentation/CoreMedia/CMTime/invalid>) if the track time is out of range or if an error occurs.
//   - error: An error object if the request fails; otherwise, `nil`.
//
// Used by:
//   - [AVAssetExportSession.EstimateMaximumDurationWithCompletionHandler]
//   - [AVAssetTrack.LoadSamplePresentationTimeForTrackTimeCompletionHandler]
//   - [AVCaptureDevice.SetDynamicAspectRatioCompletionHandler]
type CMTimeErrorHandler = func(error)

// CMTimeHandler handles A callback the system invokes when the adjustment to the exposure duration and ISO is complete.
//   - time: The time at which the system invokes the block.
//
// Used by:
//   - [AVCaptureDevice.SetExposureModeCustomWithDurationISOCompletionHandler]
//   - [AVCaptureDevice.SetExposureTargetBiasCompletionHandler]
//   - [AVCaptureDevice.SetFocusModeLockedWithLensPositionCompletionHandler]
//   - [AVCaptureDevice.SetWhiteBalanceModeLockedWithDeviceWhiteBalanceGainsCompletionHandler]
//   - [AVCaptureDevice.SetWhiteBalanceModeLockedWithDeviceWhiteBalanceTemperatureAndTintValuesCompletionHandler]
//   - [AVPlayer.AddPeriodicTimeObserverForIntervalQueueUsingBlock]
//   - [AVPlayerItemIntegratedTimeline.AddPeriodicTimeObserverForIntervalQueueUsingBlock]
//   - [AVSampleBufferRenderSynchronizer.AddPeriodicTimeObserverForIntervalQueueUsingBlock]
type CMTimeHandler = func()

// DataErrorHandler handles A block called after the streaming content key request has been prepared.
//   - contentKeyRequestData: The streaming content key request data.
//   - error: An object that describes the error, if one occurred; otherwise, the value is `nil`.
//
// The error can be type-asserted to *foundation.NSError for Domain, Code, and UserInfo.
//
// Used by:
//   - [AVContentKeyRequest.MakeStreamingContentKeyRequestDataForAppContentIdentifierOptionsCompletionHandler]
//   - [AVContentKeySession.InvalidateAllPersistableContentKeysForAppOptionsCompletionHandler]
//   - [AVContentKeySession.InvalidatePersistableContentKeyOptionsCompletionHandler]
//   - [AVContentKeySession.MakeSecureTokenForExpirationDateOfPersistableContentKeyCompletionHandler]
type DataErrorHandler = func(*foundation.NSData, error)

// NewDataErrorBlock wraps a Go [DataErrorHandler] as an Objective-C block.
// The caller must defer the returned cleanup function.
//
// Used by:
//   - [AVContentKeyRequest.MakeStreamingContentKeyRequestDataForAppContentIdentifierOptionsCompletionHandler]
//   - [AVContentKeySession.InvalidateAllPersistableContentKeysForAppOptionsCompletionHandler]
//   - [AVContentKeySession.InvalidatePersistableContentKeyOptionsCompletionHandler]
//   - [AVContentKeySession.MakeSecureTokenForExpirationDateOfPersistableContentKeyCompletionHandler]
func NewDataErrorBlock(handler DataErrorHandler) (objc.ID, func()) {
	if handler == nil {
		return 0, func() {}
	}
	block := objc.NewBlock(func(b objc.Block, resultID objc.ID, errID objc.ID) {
		var result *foundation.NSData
		if resultID != 0 {
			objc.Send[objc.ID](resultID, objc.Sel("retain"))
			v := foundation.NSDataFromID(resultID)
			result = &v
		}
		handler(result, foundation.SafeErrorFrom(errID))
	})
	return objc.ID(block), func() { block.Release() }
}

// ErrorHandler handles The code to perform after the system displays Desk View.
// The error can be type-asserted to *foundation.NSError for Domain, Code, and UserInfo.
//
// Used by:
//   - [AVCaptureDeskViewApplication.PresentWithCompletionHandler]
//   - [AVCaptureDeskViewApplication.PresentWithLaunchConfigurationCompletionHandler]
//   - [AVMutableComposition.InsertTimeRangeOfAssetAtTimeCompletionHandler]
//   - [AVSampleBufferGeneratorBatch.MakeDataReadyWithCompletionHandler]
type ErrorHandler = func(error)

// NewErrorBlock wraps a Go [ErrorHandler] as an Objective-C block.
// The caller must defer the returned cleanup function.
//
// Used by:
//   - [AVCaptureDeskViewApplication.PresentWithCompletionHandler]
//   - [AVCaptureDeskViewApplication.PresentWithLaunchConfigurationCompletionHandler]
//   - [AVMutableComposition.InsertTimeRangeOfAssetAtTimeCompletionHandler]
//   - [AVSampleBufferGeneratorBatch.MakeDataReadyWithCompletionHandler]
func NewErrorBlock(handler ErrorHandler) (objc.ID, func()) {
	if handler == nil {
		return 0, func() {}
	}
	block := objc.NewBlock(func(b objc.Block, errID objc.ID) {
		handler(foundation.SafeErrorFrom(errID))
	})
	objc.SetNSErrorBlockSignature(block)
	return objc.ID(block), func() { block.Release() }
}

// Float32Handler handles The action to perform in response to changes to the slider’s value.
//
// Used by:
//   - [AVCaptureSlider.SetActionQueueAction]
//   - [AVCaptureSystemExposureBiasSlider.InitWithDeviceAction]
type Float32Handler = func(float32)

// NewFloat32Block wraps a Go [Float32Handler] as an Objective-C block.
// The caller must defer the returned cleanup function.
//
// Used by:
//   - [AVCaptureSlider.SetActionQueueAction]
//   - [AVCaptureSystemExposureBiasSlider.InitWithDeviceAction]
func NewFloat32Block(handler Float32Handler) (objc.ID, func()) {
	if handler == nil {
		return 0, func() {}
	}
	block := objc.NewBlock(func(b objc.Block, primitiveVal float32) {
		handler(primitiveVal)
	})
	return objc.ID(block), func() { block.Release() }
}

// Float64Handler handles An action the system calls on the main actor to respond to changes to the device’s videoZoomFactor property.
//
// Used by:
//   - [AVCaptureSystemZoomSlider.InitWithDeviceAction]
type Float64Handler = func(float64)

// NewFloat64Block wraps a Go [Float64Handler] as an Objective-C block.
// The caller must defer the returned cleanup function.
//
// Used by:
//   - [AVCaptureSystemZoomSlider.InitWithDeviceAction]
func NewFloat64Block(handler Float64Handler) (objc.ID, func()) {
	if handler == nil {
		return 0, func() {}
	}
	block := objc.NewBlock(func(b objc.Block, primitiveVal float64) {
		handler(primitiveVal)
	})
	return objc.ID(block), func() { block.Release() }
}

// IntErrorHandler handles The completion handler is called on an arbitrary dispatch queue when the replenish operation finishes.
// The error can be type-asserted to *foundation.NSError for Domain, Code, and UserInfo.
//
// Used by:
//   - [AVProVideoStorage.ReplenishCapacityWithCompletionHandler]
type IntErrorHandler = func(int, error)

// NewIntErrorBlock wraps a Go [IntErrorHandler] as an Objective-C block.
// The caller must defer the returned cleanup function.
//
// Used by:
//   - [AVProVideoStorage.ReplenishCapacityWithCompletionHandler]
func NewIntErrorBlock(handler IntErrorHandler) (objc.ID, func()) {
	if handler == nil {
		return 0, func() {}
	}
	block := objc.NewBlock(func(b objc.Block, primitiveVal int, errID objc.ID) {
		handler(primitiveVal, foundation.SafeErrorFrom(errID))
	})
	return objc.ID(block), func() { block.Release() }
}

// IntHandler handles The action to perform in response to changes to the control’s value.
//
// Used by:
//   - [AVCaptureIndexPicker.SetActionQueueAction]
type IntHandler = func(int)

// NewIntBlock wraps a Go [IntHandler] as an Objective-C block.
// The caller must defer the returned cleanup function.
//
// Used by:
//   - [AVCaptureIndexPicker.SetActionQueueAction]
func NewIntBlock(handler IntHandler) (objc.ID, func()) {
	if handler == nil {
		return 0, func() {}
	}
	block := objc.NewBlock(func(b objc.Block, primitiveVal int) {
		handler(primitiveVal)
	})
	return objc.ID(block), func() { block.Release() }
}

// StringIntHandler handles A transformation from index to localized title.
//
// Used by:
//   - [AVCaptureIndexPicker.InitWithLocalizedTitleSymbolNameNumberOfIndexesLocalizedTitleTransform]
type StringIntHandler = func(int) string

// NewStringIntBlock wraps a Go [StringIntHandler] as an Objective-C block.
// The caller must defer the returned cleanup function.
//
// Used by:
//   - [AVCaptureIndexPicker.InitWithLocalizedTitleSymbolNameNumberOfIndexesLocalizedTitleTransform]
func NewStringIntBlock(handler StringIntHandler) (objc.ID, func()) {
	if handler == nil {
		return 0, func() {}
	}
	block := objc.NewBlock(func(b objc.Block, primitiveVal int) objc.ID {
		return objc.String(handler(primitiveVal))
	})
	return objc.ID(block), func() { block.Release() }
}

// VoidHandler handles The closure the system calls when the load request completes.
//
// Used by:
//   - [AVAsset.LoadValuesAsynchronouslyForKeysCompletionHandler]
//   - [AVAssetExportSession.ExportAsynchronouslyWithCompletionHandler]
//   - [AVAssetTrack.LoadValuesAsynchronouslyForKeysCompletionHandler]
//   - [AVAssetWriter.FinishWritingWithCompletionHandler]
//   - [AVAssetWriterInput.RequestMediaDataWhenReadyOnQueueUsingBlock]
//   - [AVAsynchronousKeyValueLoading.LoadValuesAsynchronouslyForKeysCompletionHandler]
//   - [AVComposition.LoadValuesAsynchronouslyForKeysCompletionHandler]
//   - [AVCompositionTrack.LoadValuesAsynchronouslyForKeysCompletionHandler]
//   - [AVFragmentedAsset.LoadValuesAsynchronouslyForKeysCompletionHandler]
//   - [AVFragmentedAssetTrack.LoadValuesAsynchronouslyForKeysCompletionHandler]
//   - [AVFragmentedMovie.LoadValuesAsynchronouslyForKeysCompletionHandler]
//   - [AVFragmentedMovieTrack.LoadValuesAsynchronouslyForKeysCompletionHandler]
//   - [AVMetadataItem.LoadValuesAsynchronouslyForKeysCompletionHandler]
//   - [AVMovie.LoadValuesAsynchronouslyForKeysCompletionHandler]
//   - [AVMovieTrack.LoadValuesAsynchronouslyForKeysCompletionHandler]
//   - [AVMutableComposition.LoadValuesAsynchronouslyForKeysCompletionHandler]
//   - [AVMutableCompositionTrack.LoadValuesAsynchronouslyForKeysCompletionHandler]
//   - [AVMutableMetadataItem.LoadValuesAsynchronouslyForKeysCompletionHandler]
//   - [AVMutableMovie.LoadValuesAsynchronouslyForKeysCompletionHandler]
//   - [AVMutableMovieTrack.LoadValuesAsynchronouslyForKeysCompletionHandler]
//   - [AVPlaybackCoordinatorPlaybackControlDelegate.PlaybackCoordinatorDidIssueBufferingCommandCompletionHandler]
//   - [AVPlaybackCoordinatorPlaybackControlDelegate.PlaybackCoordinatorDidIssuePauseCommandCompletionHandler]
//   - [AVPlaybackCoordinatorPlaybackControlDelegate.PlaybackCoordinatorDidIssuePlayCommandCompletionHandler]
//   - [AVPlaybackCoordinatorPlaybackControlDelegate.PlaybackCoordinatorDidIssueSeekCommandCompletionHandler]
//   - [AVPlayer.AddBoundaryTimeObserverForTimesQueueUsingBlock]
//   - [AVPlayerItem.RequestContentAuthorizationAsynchronouslyWithTimeoutIntervalCompletionHandler]
//   - [AVQueuedSampleBufferRendering.RequestMediaDataWhenReadyOnQueueUsingBlock]
//   - [AVSampleBufferAudioRenderer.RequestMediaDataWhenReadyOnQueueUsingBlock]
//   - [AVSampleBufferDisplayLayer.RequestMediaDataWhenReadyOnQueueUsingBlock]
//   - [AVSampleBufferRenderSynchronizer.AddBoundaryTimeObserverForTimesQueueUsingBlock]
//   - [AVSampleBufferVideoRenderer.FlushWithRemovalOfDisplayedImageCompletionHandler]
//   - [AVSampleBufferVideoRenderer.RequestMediaDataWhenReadyOnQueueUsingBlock]
//   - [AVURLAsset.LoadValuesAsynchronouslyForKeysCompletionHandler]
type VoidHandler = func()

// NewVoidBlock wraps a Go [VoidHandler] as an Objective-C block.
// The caller must defer the returned cleanup function.
//
// Used by:
//   - [AVAsset.LoadValuesAsynchronouslyForKeysCompletionHandler]
//   - [AVAssetExportSession.ExportAsynchronouslyWithCompletionHandler]
//   - [AVAssetTrack.LoadValuesAsynchronouslyForKeysCompletionHandler]
//   - [AVAssetWriter.FinishWritingWithCompletionHandler]
//   - [AVAssetWriterInput.RequestMediaDataWhenReadyOnQueueUsingBlock]
//   - [AVAsynchronousKeyValueLoading.LoadValuesAsynchronouslyForKeysCompletionHandler]
//   - [AVComposition.LoadValuesAsynchronouslyForKeysCompletionHandler]
//   - [AVCompositionTrack.LoadValuesAsynchronouslyForKeysCompletionHandler]
//   - [AVFragmentedAsset.LoadValuesAsynchronouslyForKeysCompletionHandler]
//   - [AVFragmentedAssetTrack.LoadValuesAsynchronouslyForKeysCompletionHandler]
//   - [AVFragmentedMovie.LoadValuesAsynchronouslyForKeysCompletionHandler]
//   - [AVFragmentedMovieTrack.LoadValuesAsynchronouslyForKeysCompletionHandler]
//   - [AVMetadataItem.LoadValuesAsynchronouslyForKeysCompletionHandler]
//   - [AVMovie.LoadValuesAsynchronouslyForKeysCompletionHandler]
//   - [AVMovieTrack.LoadValuesAsynchronouslyForKeysCompletionHandler]
//   - [AVMutableComposition.LoadValuesAsynchronouslyForKeysCompletionHandler]
//   - [AVMutableCompositionTrack.LoadValuesAsynchronouslyForKeysCompletionHandler]
//   - [AVMutableMetadataItem.LoadValuesAsynchronouslyForKeysCompletionHandler]
//   - [AVMutableMovie.LoadValuesAsynchronouslyForKeysCompletionHandler]
//   - [AVMutableMovieTrack.LoadValuesAsynchronouslyForKeysCompletionHandler]
//   - [AVPlaybackCoordinatorPlaybackControlDelegate.PlaybackCoordinatorDidIssueBufferingCommandCompletionHandler]
//   - [AVPlaybackCoordinatorPlaybackControlDelegate.PlaybackCoordinatorDidIssuePauseCommandCompletionHandler]
//   - [AVPlaybackCoordinatorPlaybackControlDelegate.PlaybackCoordinatorDidIssuePlayCommandCompletionHandler]
//   - [AVPlaybackCoordinatorPlaybackControlDelegate.PlaybackCoordinatorDidIssueSeekCommandCompletionHandler]
//   - [AVPlayer.AddBoundaryTimeObserverForTimesQueueUsingBlock]
//   - [AVPlayerItem.RequestContentAuthorizationAsynchronouslyWithTimeoutIntervalCompletionHandler]
//   - [AVQueuedSampleBufferRendering.RequestMediaDataWhenReadyOnQueueUsingBlock]
//   - [AVSampleBufferAudioRenderer.RequestMediaDataWhenReadyOnQueueUsingBlock]
//   - [AVSampleBufferDisplayLayer.RequestMediaDataWhenReadyOnQueueUsingBlock]
//   - [AVSampleBufferRenderSynchronizer.AddBoundaryTimeObserverForTimesQueueUsingBlock]
//   - [AVSampleBufferVideoRenderer.FlushWithRemovalOfDisplayedImageCompletionHandler]
//   - [AVSampleBufferVideoRenderer.RequestMediaDataWhenReadyOnQueueUsingBlock]
//   - [AVURLAsset.LoadValuesAsynchronouslyForKeysCompletionHandler]
func NewVoidBlock(handler VoidHandler) (objc.ID, func()) {
	if handler == nil {
		return 0, func() {}
	}
	block := objc.NewBlock(func(b objc.Block) {
		handler()
	})
	return objc.ID(block), func() { block.Release() }
}

// int64_tErrorHandler handles A callback the system invokes when it finishes its estimation.
// The error can be type-asserted to *foundation.NSError for Domain, Code, and UserInfo.
//
// Used by:
//   - [AVAssetExportSession.EstimateOutputFileLengthWithCompletionHandler]
type int64_tErrorHandler = func(int64, error)

// Newint64_tErrorBlock wraps a Go [int64_tErrorHandler] as an Objective-C block.
// The caller must defer the returned cleanup function.
//
// Used by:
//   - [AVAssetExportSession.EstimateOutputFileLengthWithCompletionHandler]
func Newint64_tErrorBlock(handler int64_tErrorHandler) (objc.ID, func()) {
	if handler == nil {
		return 0, func() {}
	}
	block := objc.NewBlock(func(b objc.Block, primitiveVal int64, errID objc.ID) {
		handler(primitiveVal, foundation.SafeErrorFrom(errID))
	})
	return objc.ID(block), func() { block.Release() }
}

// stringArrayHandler handles A callback the system passes an array of AVFileType structures when it determines the compatible file types.
//
// Used by:
//   - [AVAssetExportSession.DetermineCompatibleFileTypesWithCompletionHandler]
//   - [AVAssetPlaybackAssistant.LoadPlaybackConfigurationOptionsWithCompletionHandler]
type stringArrayHandler = func(*[]string)

// NewstringArrayBlock wraps a Go [stringArrayHandler] as an Objective-C block.
// The caller must defer the returned cleanup function.
//
// Used by:
//   - [AVAssetExportSession.DetermineCompatibleFileTypesWithCompletionHandler]
//   - [AVAssetPlaybackAssistant.LoadPlaybackConfigurationOptionsWithCompletionHandler]
func NewstringArrayBlock(handler stringArrayHandler) (objc.ID, func()) {
	if handler == nil {
		return 0, func() {}
	}
	block := objc.NewBlock(func(b objc.Block, resultID objc.ID) {
		var result *[]string
		if resultID != 0 {
			objc.Send[objc.ID](resultID, objc.Sel("retain"))
			obj := foundation.NSArrayFromID(resultID)
			count := obj.Count()
			res := make([]string, count)
			for i := uint(0); i < count; i++ {
				item := obj.ObjectAtIndex(i)
				res[i] = objc.IDToString(item.GetID())
			}
			result = &res
		}
		handler(result)
	})
	return objc.ID(block), func() { block.Release() }
}
