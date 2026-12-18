// Code generated from Apple documentation. DO NOT EDIT.

package imageio

import (
	"github.com/ebitengine/purego"
	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/objc"
)

var (
	// KCFErrorDomainCGImageMetadata is the domain for metadata-related errors that originate in the Image I/O framework.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCFErrorDomainCGImageMetadata
	KCFErrorDomainCGImageMetadata string
	// KCFErrorDomainCGImageMetadataRef is the borrowed native CFStringRef for [KCFErrorDomainCGImageMetadata].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCFErrorDomainCGImageMetadataRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGComputeHDRStats
	KCGComputeHDRStats string
	// KCGComputeHDRStatsRef is the borrowed native CFStringRef for [KCGComputeHDRStats].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGComputeHDRStatsRef corefoundation.CFStringRef
	// KCGImageAnimationDelayTime is the number of seconds to wait before displaying the next image in an animated sequence.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImageAnimationDelayTime
	KCGImageAnimationDelayTime string
	// KCGImageAnimationDelayTimeRef is the borrowed native CFStringRef for [KCGImageAnimationDelayTime].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImageAnimationDelayTimeRef corefoundation.CFStringRef
	// KCGImageAnimationLoopCount is the number of times to repeat the animated sequence.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImageAnimationLoopCount
	KCGImageAnimationLoopCount string
	// KCGImageAnimationLoopCountRef is the borrowed native CFStringRef for [KCGImageAnimationLoopCount].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImageAnimationLoopCountRef corefoundation.CFStringRef
	// KCGImageAnimationStartIndex is a property that specifies the index of the first frame of an animation.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImageAnimationStartIndex
	KCGImageAnimationStartIndex string
	// KCGImageAnimationStartIndexRef is the borrowed native CFStringRef for [KCGImageAnimationStartIndex].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImageAnimationStartIndexRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImageAuxiliaryDataInfoColorSpace
	KCGImageAuxiliaryDataInfoColorSpace string
	// KCGImageAuxiliaryDataInfoColorSpaceRef is the borrowed native CFStringRef for [KCGImageAuxiliaryDataInfoColorSpace].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImageAuxiliaryDataInfoColorSpaceRef corefoundation.CFStringRef
	// KCGImageAuxiliaryDataInfoData is the auxiliary data for the image.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImageAuxiliaryDataInfoData
	KCGImageAuxiliaryDataInfoData string
	// KCGImageAuxiliaryDataInfoDataRef is the borrowed native CFStringRef for [KCGImageAuxiliaryDataInfoData].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImageAuxiliaryDataInfoDataRef corefoundation.CFStringRef
	// KCGImageAuxiliaryDataInfoDataDescription is a dictionary of keys that describe the auxiliary data.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImageAuxiliaryDataInfoDataDescription
	KCGImageAuxiliaryDataInfoDataDescription string
	// KCGImageAuxiliaryDataInfoDataDescriptionRef is the borrowed native CFStringRef for [KCGImageAuxiliaryDataInfoDataDescription].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImageAuxiliaryDataInfoDataDescriptionRef corefoundation.CFStringRef
	// KCGImageAuxiliaryDataInfoMetadata is the metadata for any auxiliary data.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImageAuxiliaryDataInfoMetadata
	KCGImageAuxiliaryDataInfoMetadata string
	// KCGImageAuxiliaryDataInfoMetadataRef is the borrowed native CFStringRef for [KCGImageAuxiliaryDataInfoMetadata].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImageAuxiliaryDataInfoMetadataRef corefoundation.CFStringRef
	// KCGImageAuxiliaryDataTypeDepth is the type for depth map information.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImageAuxiliaryDataTypeDepth
	KCGImageAuxiliaryDataTypeDepth string
	// KCGImageAuxiliaryDataTypeDepthRef is the borrowed native CFStringRef for [KCGImageAuxiliaryDataTypeDepth].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImageAuxiliaryDataTypeDepthRef corefoundation.CFStringRef
	// KCGImageAuxiliaryDataTypeDisparity is the type for image disparity information.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImageAuxiliaryDataTypeDisparity
	KCGImageAuxiliaryDataTypeDisparity string
	// KCGImageAuxiliaryDataTypeDisparityRef is the borrowed native CFStringRef for [KCGImageAuxiliaryDataTypeDisparity].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImageAuxiliaryDataTypeDisparityRef corefoundation.CFStringRef
	// KCGImageAuxiliaryDataTypeHDRGainMap is the type for High Dynamic Range (HDR) gain map information.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImageAuxiliaryDataTypeHDRGainMap
	KCGImageAuxiliaryDataTypeHDRGainMap string
	// KCGImageAuxiliaryDataTypeHDRGainMapRef is the borrowed native CFStringRef for [KCGImageAuxiliaryDataTypeHDRGainMap].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImageAuxiliaryDataTypeHDRGainMapRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImageAuxiliaryDataTypeISOGainMap
	KCGImageAuxiliaryDataTypeISOGainMap string
	// KCGImageAuxiliaryDataTypeISOGainMapRef is the borrowed native CFStringRef for [KCGImageAuxiliaryDataTypeISOGainMap].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImageAuxiliaryDataTypeISOGainMapRef corefoundation.CFStringRef
	// KCGImageAuxiliaryDataTypePortraitEffectsMatte is the type for portrait effects matte information.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImageAuxiliaryDataTypePortraitEffectsMatte
	KCGImageAuxiliaryDataTypePortraitEffectsMatte string
	// KCGImageAuxiliaryDataTypePortraitEffectsMatteRef is the borrowed native CFStringRef for [KCGImageAuxiliaryDataTypePortraitEffectsMatte].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImageAuxiliaryDataTypePortraitEffectsMatteRef corefoundation.CFStringRef
	// KCGImageAuxiliaryDataTypeSemanticSegmentationGlassesMatte is the type for glasses matte informaton.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImageAuxiliaryDataTypeSemanticSegmentationGlassesMatte
	KCGImageAuxiliaryDataTypeSemanticSegmentationGlassesMatte string
	// KCGImageAuxiliaryDataTypeSemanticSegmentationGlassesMatteRef is the borrowed native CFStringRef for [KCGImageAuxiliaryDataTypeSemanticSegmentationGlassesMatte].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImageAuxiliaryDataTypeSemanticSegmentationGlassesMatteRef corefoundation.CFStringRef
	// KCGImageAuxiliaryDataTypeSemanticSegmentationHairMatte is the type for hair matte information.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImageAuxiliaryDataTypeSemanticSegmentationHairMatte
	KCGImageAuxiliaryDataTypeSemanticSegmentationHairMatte string
	// KCGImageAuxiliaryDataTypeSemanticSegmentationHairMatteRef is the borrowed native CFStringRef for [KCGImageAuxiliaryDataTypeSemanticSegmentationHairMatte].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImageAuxiliaryDataTypeSemanticSegmentationHairMatteRef corefoundation.CFStringRef
	// KCGImageAuxiliaryDataTypeSemanticSegmentationSkinMatte is the type for skin matte informaton.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImageAuxiliaryDataTypeSemanticSegmentationSkinMatte
	KCGImageAuxiliaryDataTypeSemanticSegmentationSkinMatte string
	// KCGImageAuxiliaryDataTypeSemanticSegmentationSkinMatteRef is the borrowed native CFStringRef for [KCGImageAuxiliaryDataTypeSemanticSegmentationSkinMatte].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImageAuxiliaryDataTypeSemanticSegmentationSkinMatteRef corefoundation.CFStringRef
	// KCGImageAuxiliaryDataTypeSemanticSegmentationSkyMatte is the type for sky matte information.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImageAuxiliaryDataTypeSemanticSegmentationSkyMatte
	KCGImageAuxiliaryDataTypeSemanticSegmentationSkyMatte string
	// KCGImageAuxiliaryDataTypeSemanticSegmentationSkyMatteRef is the borrowed native CFStringRef for [KCGImageAuxiliaryDataTypeSemanticSegmentationSkyMatte].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImageAuxiliaryDataTypeSemanticSegmentationSkyMatteRef corefoundation.CFStringRef
	// KCGImageAuxiliaryDataTypeSemanticSegmentationTeethMatte is the type for teeth matte information.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImageAuxiliaryDataTypeSemanticSegmentationTeethMatte
	KCGImageAuxiliaryDataTypeSemanticSegmentationTeethMatte string
	// KCGImageAuxiliaryDataTypeSemanticSegmentationTeethMatteRef is the borrowed native CFStringRef for [KCGImageAuxiliaryDataTypeSemanticSegmentationTeethMatte].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImageAuxiliaryDataTypeSemanticSegmentationTeethMatteRef corefoundation.CFStringRef
	// KCGImageDestinationBackgroundColor is the background color to use when the image has an alpha component, but the destination format doesn’t support alpha.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImageDestinationBackgroundColor
	KCGImageDestinationBackgroundColor string
	// KCGImageDestinationBackgroundColorRef is the borrowed native CFStringRef for [KCGImageDestinationBackgroundColor].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImageDestinationBackgroundColorRef corefoundation.CFStringRef
	// KCGImageDestinationDateTime is the date and time information to associate with the image.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImageDestinationDateTime
	KCGImageDestinationDateTime string
	// KCGImageDestinationDateTimeRef is the borrowed native CFStringRef for [KCGImageDestinationDateTime].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImageDestinationDateTimeRef corefoundation.CFStringRef
	// KCGImageDestinationEmbedThumbnail is a Boolean value that indicates whether to embed a thumbnail for JPEG and HEIF images.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImageDestinationEmbedThumbnail
	KCGImageDestinationEmbedThumbnail string
	// KCGImageDestinationEmbedThumbnailRef is the borrowed native CFStringRef for [KCGImageDestinationEmbedThumbnail].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImageDestinationEmbedThumbnailRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImageDestinationEncodeAlternateColorSpace
	KCGImageDestinationEncodeAlternateColorSpace string
	// KCGImageDestinationEncodeAlternateColorSpaceRef is the borrowed native CFStringRef for [KCGImageDestinationEncodeAlternateColorSpace].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImageDestinationEncodeAlternateColorSpaceRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImageDestinationEncodeBaseColorSpace
	KCGImageDestinationEncodeBaseColorSpace string
	// KCGImageDestinationEncodeBaseColorSpaceRef is the borrowed native CFStringRef for [KCGImageDestinationEncodeBaseColorSpace].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImageDestinationEncodeBaseColorSpaceRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImageDestinationEncodeBaseIsSDR
	KCGImageDestinationEncodeBaseIsSDR string
	// KCGImageDestinationEncodeBaseIsSDRRef is the borrowed native CFStringRef for [KCGImageDestinationEncodeBaseIsSDR].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImageDestinationEncodeBaseIsSDRRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImageDestinationEncodeBasePixelFormatRequest
	KCGImageDestinationEncodeBasePixelFormatRequest string
	// KCGImageDestinationEncodeBasePixelFormatRequestRef is the borrowed native CFStringRef for [KCGImageDestinationEncodeBasePixelFormatRequest].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImageDestinationEncodeBasePixelFormatRequestRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImageDestinationEncodeGainMapPixelFormatRequest
	KCGImageDestinationEncodeGainMapPixelFormatRequest string
	// KCGImageDestinationEncodeGainMapPixelFormatRequestRef is the borrowed native CFStringRef for [KCGImageDestinationEncodeGainMapPixelFormatRequest].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImageDestinationEncodeGainMapPixelFormatRequestRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImageDestinationEncodeGainMapSubsampleFactor
	KCGImageDestinationEncodeGainMapSubsampleFactor string
	// KCGImageDestinationEncodeGainMapSubsampleFactorRef is the borrowed native CFStringRef for [KCGImageDestinationEncodeGainMapSubsampleFactor].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImageDestinationEncodeGainMapSubsampleFactorRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImageDestinationEncodeGenerateGainMapWithBaseImage
	KCGImageDestinationEncodeGenerateGainMapWithBaseImage string
	// KCGImageDestinationEncodeGenerateGainMapWithBaseImageRef is the borrowed native CFStringRef for [KCGImageDestinationEncodeGenerateGainMapWithBaseImage].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImageDestinationEncodeGenerateGainMapWithBaseImageRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImageDestinationEncodeIsBaseImage
	KCGImageDestinationEncodeIsBaseImage string
	// KCGImageDestinationEncodeIsBaseImageRef is the borrowed native CFStringRef for [KCGImageDestinationEncodeIsBaseImage].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImageDestinationEncodeIsBaseImageRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImageDestinationEncodeRequest
	KCGImageDestinationEncodeRequest string
	// KCGImageDestinationEncodeRequestRef is the borrowed native CFStringRef for [KCGImageDestinationEncodeRequest].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImageDestinationEncodeRequestRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImageDestinationEncodeRequestOptions
	KCGImageDestinationEncodeRequestOptions string
	// KCGImageDestinationEncodeRequestOptionsRef is the borrowed native CFStringRef for [KCGImageDestinationEncodeRequestOptions].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImageDestinationEncodeRequestOptionsRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImageDestinationEncodeToISOGainmap
	KCGImageDestinationEncodeToISOGainmap string
	// KCGImageDestinationEncodeToISOGainmapRef is the borrowed native CFStringRef for [KCGImageDestinationEncodeToISOGainmap].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImageDestinationEncodeToISOGainmapRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImageDestinationEncodeToISOHDR
	KCGImageDestinationEncodeToISOHDR string
	// KCGImageDestinationEncodeToISOHDRRef is the borrowed native CFStringRef for [KCGImageDestinationEncodeToISOHDR].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImageDestinationEncodeToISOHDRRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImageDestinationEncodeToSDR
	KCGImageDestinationEncodeToSDR string
	// KCGImageDestinationEncodeToSDRRef is the borrowed native CFStringRef for [KCGImageDestinationEncodeToSDR].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImageDestinationEncodeToSDRRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImageDestinationEncodeTonemapMode
	KCGImageDestinationEncodeTonemapMode string
	// KCGImageDestinationEncodeTonemapModeRef is the borrowed native CFStringRef for [KCGImageDestinationEncodeTonemapMode].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImageDestinationEncodeTonemapModeRef corefoundation.CFStringRef
	// KCGImageDestinationImageMaxPixelSize is the maximum width and height of the image, in pixels.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImageDestinationImageMaxPixelSize
	KCGImageDestinationImageMaxPixelSize string
	// KCGImageDestinationImageMaxPixelSizeRef is the borrowed native CFStringRef for [KCGImageDestinationImageMaxPixelSize].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImageDestinationImageMaxPixelSizeRef corefoundation.CFStringRef
	// KCGImageDestinationLossyCompressionQuality is the desired compression quality to use when writing the image data.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImageDestinationLossyCompressionQuality
	KCGImageDestinationLossyCompressionQuality string
	// KCGImageDestinationLossyCompressionQualityRef is the borrowed native CFStringRef for [KCGImageDestinationLossyCompressionQuality].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImageDestinationLossyCompressionQualityRef corefoundation.CFStringRef
	// KCGImageDestinationMergeMetadata is a Boolean value that indicates whether to merge new metadata with the image’s existing metadata.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImageDestinationMergeMetadata
	KCGImageDestinationMergeMetadata string
	// KCGImageDestinationMergeMetadataRef is the borrowed native CFStringRef for [KCGImageDestinationMergeMetadata].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImageDestinationMergeMetadataRef corefoundation.CFStringRef
	// KCGImageDestinationMetadata is the metadata tags to include with the image.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImageDestinationMetadata
	KCGImageDestinationMetadata string
	// KCGImageDestinationMetadataRef is the borrowed native CFStringRef for [KCGImageDestinationMetadata].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImageDestinationMetadataRef corefoundation.CFStringRef
	// KCGImageDestinationOptimizeColorForSharing is a Boolean value that indicates whether to create the image using a colorspace.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImageDestinationOptimizeColorForSharing
	KCGImageDestinationOptimizeColorForSharing string
	// KCGImageDestinationOptimizeColorForSharingRef is the borrowed native CFStringRef for [KCGImageDestinationOptimizeColorForSharing].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImageDestinationOptimizeColorForSharingRef corefoundation.CFStringRef
	// KCGImageDestinationOrientation is the orientation of the image, specified as an EXIF value in the range 1 to 8.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImageDestinationOrientation
	KCGImageDestinationOrientation string
	// KCGImageDestinationOrientationRef is the borrowed native CFStringRef for [KCGImageDestinationOrientation].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImageDestinationOrientationRef corefoundation.CFStringRef
	// KCGImageDestinationPreserveGainMap is a Boolean value that indicates whether to include a HEIF-embedded gain map in the image data.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImageDestinationPreserveGainMap
	KCGImageDestinationPreserveGainMap string
	// KCGImageDestinationPreserveGainMapRef is the borrowed native CFStringRef for [KCGImageDestinationPreserveGainMap].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImageDestinationPreserveGainMapRef corefoundation.CFStringRef
	// KCGImageMetadataEnumerateRecursively is an option to enumerate recursively through a set of metadata tags.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImageMetadataEnumerateRecursively
	KCGImageMetadataEnumerateRecursively string
	// KCGImageMetadataEnumerateRecursivelyRef is the borrowed native CFStringRef for [KCGImageMetadataEnumerateRecursively].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImageMetadataEnumerateRecursivelyRef corefoundation.CFStringRef
	// KCGImageMetadataNamespaceDublinCore is the namespace for the Dublin Core Metadata Element Set.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImageMetadataNamespaceDublinCore
	KCGImageMetadataNamespaceDublinCore string
	// KCGImageMetadataNamespaceDublinCoreRef is the borrowed native CFStringRef for [KCGImageMetadataNamespaceDublinCore].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImageMetadataNamespaceDublinCoreRef corefoundation.CFStringRef
	// KCGImageMetadataNamespaceExif is the namespace for the Exchangeable Image File (EXIF) format.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImageMetadataNamespaceExif
	KCGImageMetadataNamespaceExif string
	// KCGImageMetadataNamespaceExifRef is the borrowed native CFStringRef for [KCGImageMetadataNamespaceExif].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImageMetadataNamespaceExifRef corefoundation.CFStringRef
	// KCGImageMetadataNamespaceExifAux is the namespace for EXIF auxiliary keys.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImageMetadataNamespaceExifAux
	KCGImageMetadataNamespaceExifAux string
	// KCGImageMetadataNamespaceExifAuxRef is the borrowed native CFStringRef for [KCGImageMetadataNamespaceExifAux].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImageMetadataNamespaceExifAuxRef corefoundation.CFStringRef
	// KCGImageMetadataNamespaceExifEX is the namespace for the exifEX format.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImageMetadataNamespaceExifEX
	KCGImageMetadataNamespaceExifEX string
	// KCGImageMetadataNamespaceExifEXRef is the borrowed native CFStringRef for [KCGImageMetadataNamespaceExifEX].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImageMetadataNamespaceExifEXRef corefoundation.CFStringRef
	// KCGImageMetadataNamespaceIPTCCore is the namespace for the IPTC format.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImageMetadataNamespaceIPTCCore
	KCGImageMetadataNamespaceIPTCCore string
	// KCGImageMetadataNamespaceIPTCCoreRef is the borrowed native CFStringRef for [KCGImageMetadataNamespaceIPTCCore].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImageMetadataNamespaceIPTCCoreRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImageMetadataNamespaceIPTCExtension
	KCGImageMetadataNamespaceIPTCExtension string
	// KCGImageMetadataNamespaceIPTCExtensionRef is the borrowed native CFStringRef for [KCGImageMetadataNamespaceIPTCExtension].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImageMetadataNamespaceIPTCExtensionRef corefoundation.CFStringRef
	// KCGImageMetadataNamespacePhotoshop is the namespace for Photoshop image metadata.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImageMetadataNamespacePhotoshop
	KCGImageMetadataNamespacePhotoshop string
	// KCGImageMetadataNamespacePhotoshopRef is the borrowed native CFStringRef for [KCGImageMetadataNamespacePhotoshop].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImageMetadataNamespacePhotoshopRef corefoundation.CFStringRef
	// KCGImageMetadataNamespaceTIFF is the namespace for TIFF image metadata.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImageMetadataNamespaceTIFF
	KCGImageMetadataNamespaceTIFF string
	// KCGImageMetadataNamespaceTIFFRef is the borrowed native CFStringRef for [KCGImageMetadataNamespaceTIFF].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImageMetadataNamespaceTIFFRef corefoundation.CFStringRef
	// KCGImageMetadataNamespaceXMPBasic is the namespace for the Extensible Metadata Platform (XMP) format.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImageMetadataNamespaceXMPBasic
	KCGImageMetadataNamespaceXMPBasic string
	// KCGImageMetadataNamespaceXMPBasicRef is the borrowed native CFStringRef for [KCGImageMetadataNamespaceXMPBasic].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImageMetadataNamespaceXMPBasicRef corefoundation.CFStringRef
	// KCGImageMetadataNamespaceXMPRights is the namespace for XMP metadata that conveys legal restrictions associated with a resource.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImageMetadataNamespaceXMPRights
	KCGImageMetadataNamespaceXMPRights string
	// KCGImageMetadataNamespaceXMPRightsRef is the borrowed native CFStringRef for [KCGImageMetadataNamespaceXMPRights].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImageMetadataNamespaceXMPRightsRef corefoundation.CFStringRef
	// KCGImageMetadataPrefixDublinCore is the prefix string for tags in the Dublin Core Metadata Element Set.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImageMetadataPrefixDublinCore
	KCGImageMetadataPrefixDublinCore string
	// KCGImageMetadataPrefixDublinCoreRef is the borrowed native CFStringRef for [KCGImageMetadataPrefixDublinCore].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImageMetadataPrefixDublinCoreRef corefoundation.CFStringRef
	// KCGImageMetadataPrefixExif is the prefix string for tags in the Exchangeable Image File (EXIF) metadata.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImageMetadataPrefixExif
	KCGImageMetadataPrefixExif string
	// KCGImageMetadataPrefixExifRef is the borrowed native CFStringRef for [KCGImageMetadataPrefixExif].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImageMetadataPrefixExifRef corefoundation.CFStringRef
	// KCGImageMetadataPrefixExifAux is the prefix string for tags in the EXIF auxiliary metadata collection.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImageMetadataPrefixExifAux
	KCGImageMetadataPrefixExifAux string
	// KCGImageMetadataPrefixExifAuxRef is the borrowed native CFStringRef for [KCGImageMetadataPrefixExifAux].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImageMetadataPrefixExifAuxRef corefoundation.CFStringRef
	// KCGImageMetadataPrefixExifEX is the prefix string for tags in the exifEX metadata.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImageMetadataPrefixExifEX
	KCGImageMetadataPrefixExifEX string
	// KCGImageMetadataPrefixExifEXRef is the borrowed native CFStringRef for [KCGImageMetadataPrefixExifEX].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImageMetadataPrefixExifEXRef corefoundation.CFStringRef
	// KCGImageMetadataPrefixIPTCCore is the prefix string for tags in the IPTC metadata.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImageMetadataPrefixIPTCCore
	KCGImageMetadataPrefixIPTCCore string
	// KCGImageMetadataPrefixIPTCCoreRef is the borrowed native CFStringRef for [KCGImageMetadataPrefixIPTCCore].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImageMetadataPrefixIPTCCoreRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImageMetadataPrefixIPTCExtension
	KCGImageMetadataPrefixIPTCExtension string
	// KCGImageMetadataPrefixIPTCExtensionRef is the borrowed native CFStringRef for [KCGImageMetadataPrefixIPTCExtension].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImageMetadataPrefixIPTCExtensionRef corefoundation.CFStringRef
	// KCGImageMetadataPrefixPhotoshop is the prefix string for tags in the Photoshop image metadata.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImageMetadataPrefixPhotoshop
	KCGImageMetadataPrefixPhotoshop string
	// KCGImageMetadataPrefixPhotoshopRef is the borrowed native CFStringRef for [KCGImageMetadataPrefixPhotoshop].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImageMetadataPrefixPhotoshopRef corefoundation.CFStringRef
	// KCGImageMetadataPrefixTIFF is the prefix string for tags in the TIFF image metadata.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImageMetadataPrefixTIFF
	KCGImageMetadataPrefixTIFF string
	// KCGImageMetadataPrefixTIFFRef is the borrowed native CFStringRef for [KCGImageMetadataPrefixTIFF].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImageMetadataPrefixTIFFRef corefoundation.CFStringRef
	// KCGImageMetadataPrefixXMPBasic is the prefix string for tags in the XMP metadata.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImageMetadataPrefixXMPBasic
	KCGImageMetadataPrefixXMPBasic string
	// KCGImageMetadataPrefixXMPBasicRef is the borrowed native CFStringRef for [KCGImageMetadataPrefixXMPBasic].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImageMetadataPrefixXMPBasicRef corefoundation.CFStringRef
	// KCGImageMetadataPrefixXMPRights is the prefix string for tags in the XMP metadata that convey legal restrictions for the resource.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImageMetadataPrefixXMPRights
	KCGImageMetadataPrefixXMPRights string
	// KCGImageMetadataPrefixXMPRightsRef is the borrowed native CFStringRef for [KCGImageMetadataPrefixXMPRights].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImageMetadataPrefixXMPRightsRef corefoundation.CFStringRef
	// KCGImageMetadataShouldExcludeGPS is a Boolean value that indicates whether to exclude GPS metadata from EXIF data or the corresponding XMP tags.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImageMetadataShouldExcludeGPS
	KCGImageMetadataShouldExcludeGPS string
	// KCGImageMetadataShouldExcludeGPSRef is the borrowed native CFStringRef for [KCGImageMetadataShouldExcludeGPS].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImageMetadataShouldExcludeGPSRef corefoundation.CFStringRef
	// KCGImageMetadataShouldExcludeXMP is a Boolean value that indicates whether to exclude XMP data from the destination.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImageMetadataShouldExcludeXMP
	KCGImageMetadataShouldExcludeXMP string
	// KCGImageMetadataShouldExcludeXMPRef is the borrowed native CFStringRef for [KCGImageMetadataShouldExcludeXMP].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImageMetadataShouldExcludeXMPRef corefoundation.CFStringRef
	// KCGImageProperty8BIMDictionary is a dictionary of key-value pairs for an Adobe Photoshop image.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImageProperty8BIMDictionary
	KCGImageProperty8BIMDictionary string
	// KCGImageProperty8BIMDictionaryRef is the borrowed native CFStringRef for [KCGImageProperty8BIMDictionary].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImageProperty8BIMDictionaryRef corefoundation.CFStringRef
	// KCGImageProperty8BIMLayerNames is the layer names for an Adobe Photoshop file.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImageProperty8BIMLayerNames
	KCGImageProperty8BIMLayerNames string
	// KCGImageProperty8BIMLayerNamesRef is the borrowed native CFStringRef for [KCGImageProperty8BIMLayerNames].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImageProperty8BIMLayerNamesRef corefoundation.CFStringRef
	// KCGImageProperty8BIMVersion is the Adobe Photoshop file version.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImageProperty8BIMVersion
	KCGImageProperty8BIMVersion string
	// KCGImageProperty8BIMVersionRef is the borrowed native CFStringRef for [KCGImageProperty8BIMVersion].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImageProperty8BIMVersionRef corefoundation.CFStringRef
	// KCGImagePropertyAPNGCanvasPixelHeight is the height of the main image, in pixels.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyAPNGCanvasPixelHeight
	KCGImagePropertyAPNGCanvasPixelHeight string
	// KCGImagePropertyAPNGCanvasPixelHeightRef is the borrowed native CFStringRef for [KCGImagePropertyAPNGCanvasPixelHeight].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyAPNGCanvasPixelHeightRef corefoundation.CFStringRef
	// KCGImagePropertyAPNGCanvasPixelWidth is the width of the main image, in pixels.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyAPNGCanvasPixelWidth
	KCGImagePropertyAPNGCanvasPixelWidth string
	// KCGImagePropertyAPNGCanvasPixelWidthRef is the borrowed native CFStringRef for [KCGImagePropertyAPNGCanvasPixelWidth].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyAPNGCanvasPixelWidthRef corefoundation.CFStringRef
	// KCGImagePropertyAPNGDelayTime is the number of seconds to wait before displaying the next image in an animated sequence.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyAPNGDelayTime
	KCGImagePropertyAPNGDelayTime string
	// KCGImagePropertyAPNGDelayTimeRef is the borrowed native CFStringRef for [KCGImagePropertyAPNGDelayTime].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyAPNGDelayTimeRef corefoundation.CFStringRef
	// KCGImagePropertyAPNGFrameInfoArray is an array of dictionaries that contain timing information for the image sequence.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyAPNGFrameInfoArray
	KCGImagePropertyAPNGFrameInfoArray string
	// KCGImagePropertyAPNGFrameInfoArrayRef is the borrowed native CFStringRef for [KCGImagePropertyAPNGFrameInfoArray].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyAPNGFrameInfoArrayRef corefoundation.CFStringRef
	// KCGImagePropertyAPNGLoopCount is the number of times that an animated PNG should play through its frames before stopping.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyAPNGLoopCount
	KCGImagePropertyAPNGLoopCount string
	// KCGImagePropertyAPNGLoopCountRef is the borrowed native CFStringRef for [KCGImagePropertyAPNGLoopCount].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyAPNGLoopCountRef corefoundation.CFStringRef
	// KCGImagePropertyAPNGUnclampedDelayTime is the number of seconds to wait before displaying the next image in an animated sequence.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyAPNGUnclampedDelayTime
	KCGImagePropertyAPNGUnclampedDelayTime string
	// KCGImagePropertyAPNGUnclampedDelayTimeRef is the borrowed native CFStringRef for [KCGImagePropertyAPNGUnclampedDelayTime].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyAPNGUnclampedDelayTimeRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyASTCBlockSize
	KCGImagePropertyASTCBlockSize string
	// KCGImagePropertyASTCBlockSizeRef is the borrowed native CFStringRef for [KCGImagePropertyASTCBlockSize].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyASTCBlockSizeRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyASTCBlockSize4x4
	KCGImagePropertyASTCBlockSize4x4 string
	// KCGImagePropertyASTCBlockSize4x4Ref is the borrowed native CFStringRef for [KCGImagePropertyASTCBlockSize4x4].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyASTCBlockSize4x4Ref corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyASTCBlockSize8x8
	KCGImagePropertyASTCBlockSize8x8 string
	// KCGImagePropertyASTCBlockSize8x8Ref is the borrowed native CFStringRef for [KCGImagePropertyASTCBlockSize8x8].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyASTCBlockSize8x8Ref corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyASTCEncoder
	KCGImagePropertyASTCEncoder string
	// KCGImagePropertyASTCEncoderRef is the borrowed native CFStringRef for [KCGImagePropertyASTCEncoder].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyASTCEncoderRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyAVISDictionary
	KCGImagePropertyAVISDictionary string
	// KCGImagePropertyAVISDictionaryRef is the borrowed native CFStringRef for [KCGImagePropertyAVISDictionary].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyAVISDictionaryRef corefoundation.CFStringRef
	// KCGImagePropertyAuxiliaryData is an array of dictionaries that contain auxiliary data for the images.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyAuxiliaryData
	KCGImagePropertyAuxiliaryData string
	// KCGImagePropertyAuxiliaryDataRef is the borrowed native CFStringRef for [KCGImagePropertyAuxiliaryData].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyAuxiliaryDataRef corefoundation.CFStringRef
	// KCGImagePropertyAuxiliaryDataType is the type of the auxiliary data.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyAuxiliaryDataType
	KCGImagePropertyAuxiliaryDataType string
	// KCGImagePropertyAuxiliaryDataTypeRef is the borrowed native CFStringRef for [KCGImagePropertyAuxiliaryDataType].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyAuxiliaryDataTypeRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyBCEncoder
	KCGImagePropertyBCEncoder string
	// KCGImagePropertyBCEncoderRef is the borrowed native CFStringRef for [KCGImagePropertyBCEncoder].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyBCEncoderRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyBCFormat
	KCGImagePropertyBCFormat string
	// KCGImagePropertyBCFormatRef is the borrowed native CFStringRef for [KCGImagePropertyBCFormat].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyBCFormatRef corefoundation.CFStringRef
	// KCGImagePropertyBytesPerRow is the total number of bytes in each row of the image.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyBytesPerRow
	KCGImagePropertyBytesPerRow string
	// KCGImagePropertyBytesPerRowRef is the borrowed native CFStringRef for [KCGImagePropertyBytesPerRow].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyBytesPerRowRef corefoundation.CFStringRef
	// KCGImagePropertyCIFFCameraSerialNumber is the camera serial number.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyCIFFCameraSerialNumber
	KCGImagePropertyCIFFCameraSerialNumber string
	// KCGImagePropertyCIFFCameraSerialNumberRef is the borrowed native CFStringRef for [KCGImagePropertyCIFFCameraSerialNumber].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyCIFFCameraSerialNumberRef corefoundation.CFStringRef
	// KCGImagePropertyCIFFContinuousDrive is the continuous drive mode.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyCIFFContinuousDrive
	KCGImagePropertyCIFFContinuousDrive string
	// KCGImagePropertyCIFFContinuousDriveRef is the borrowed native CFStringRef for [KCGImagePropertyCIFFContinuousDrive].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyCIFFContinuousDriveRef corefoundation.CFStringRef
	// KCGImagePropertyCIFFDescription is the camera description.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyCIFFDescription
	KCGImagePropertyCIFFDescription string
	// KCGImagePropertyCIFFDescriptionRef is the borrowed native CFStringRef for [KCGImagePropertyCIFFDescription].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyCIFFDescriptionRef corefoundation.CFStringRef
	// KCGImagePropertyCIFFDictionary is a dictionary of key-value pairs for an image that uses Camera Image File Format (CIFF).
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyCIFFDictionary
	KCGImagePropertyCIFFDictionary string
	// KCGImagePropertyCIFFDictionaryRef is the borrowed native CFStringRef for [KCGImagePropertyCIFFDictionary].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyCIFFDictionaryRef corefoundation.CFStringRef
	// KCGImagePropertyCIFFFirmware is the firmware version of the camera.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyCIFFFirmware
	KCGImagePropertyCIFFFirmware string
	// KCGImagePropertyCIFFFirmwareRef is the borrowed native CFStringRef for [KCGImagePropertyCIFFFirmware].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyCIFFFirmwareRef corefoundation.CFStringRef
	// KCGImagePropertyCIFFFlashExposureComp is the flash exposure compensation.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyCIFFFlashExposureComp
	KCGImagePropertyCIFFFlashExposureComp string
	// KCGImagePropertyCIFFFlashExposureCompRef is the borrowed native CFStringRef for [KCGImagePropertyCIFFFlashExposureComp].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyCIFFFlashExposureCompRef corefoundation.CFStringRef
	// KCGImagePropertyCIFFFocusMode is the focus mode.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyCIFFFocusMode
	KCGImagePropertyCIFFFocusMode string
	// KCGImagePropertyCIFFFocusModeRef is the borrowed native CFStringRef for [KCGImagePropertyCIFFFocusMode].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyCIFFFocusModeRef corefoundation.CFStringRef
	// KCGImagePropertyCIFFImageFileName is the image file name.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyCIFFImageFileName
	KCGImagePropertyCIFFImageFileName string
	// KCGImagePropertyCIFFImageFileNameRef is the borrowed native CFStringRef for [KCGImagePropertyCIFFImageFileName].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyCIFFImageFileNameRef corefoundation.CFStringRef
	// KCGImagePropertyCIFFImageName is the image name.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyCIFFImageName
	KCGImagePropertyCIFFImageName string
	// KCGImagePropertyCIFFImageNameRef is the borrowed native CFStringRef for [KCGImagePropertyCIFFImageName].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyCIFFImageNameRef corefoundation.CFStringRef
	// KCGImagePropertyCIFFImageSerialNumber is the image serial number.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyCIFFImageSerialNumber
	KCGImagePropertyCIFFImageSerialNumber string
	// KCGImagePropertyCIFFImageSerialNumberRef is the borrowed native CFStringRef for [KCGImagePropertyCIFFImageSerialNumber].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyCIFFImageSerialNumberRef corefoundation.CFStringRef
	// KCGImagePropertyCIFFLensMaxMM is the maximum lens length in millimeters.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyCIFFLensMaxMM
	KCGImagePropertyCIFFLensMaxMM string
	// KCGImagePropertyCIFFLensMaxMMRef is the borrowed native CFStringRef for [KCGImagePropertyCIFFLensMaxMM].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyCIFFLensMaxMMRef corefoundation.CFStringRef
	// KCGImagePropertyCIFFLensMinMM is the minimum lens length in millimeters.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyCIFFLensMinMM
	KCGImagePropertyCIFFLensMinMM string
	// KCGImagePropertyCIFFLensMinMMRef is the borrowed native CFStringRef for [KCGImagePropertyCIFFLensMinMM].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyCIFFLensMinMMRef corefoundation.CFStringRef
	// KCGImagePropertyCIFFLensModel is the lens model.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyCIFFLensModel
	KCGImagePropertyCIFFLensModel string
	// KCGImagePropertyCIFFLensModelRef is the borrowed native CFStringRef for [KCGImagePropertyCIFFLensModel].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyCIFFLensModelRef corefoundation.CFStringRef
	// KCGImagePropertyCIFFMeasuredEV is the measured exposure value.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyCIFFMeasuredEV
	KCGImagePropertyCIFFMeasuredEV string
	// KCGImagePropertyCIFFMeasuredEVRef is the borrowed native CFStringRef for [KCGImagePropertyCIFFMeasuredEV].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyCIFFMeasuredEVRef corefoundation.CFStringRef
	// KCGImagePropertyCIFFMeteringMode is the metering mode.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyCIFFMeteringMode
	KCGImagePropertyCIFFMeteringMode string
	// KCGImagePropertyCIFFMeteringModeRef is the borrowed native CFStringRef for [KCGImagePropertyCIFFMeteringMode].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyCIFFMeteringModeRef corefoundation.CFStringRef
	// KCGImagePropertyCIFFOwnerName is the name of the camera’s owner.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyCIFFOwnerName
	KCGImagePropertyCIFFOwnerName string
	// KCGImagePropertyCIFFOwnerNameRef is the borrowed native CFStringRef for [KCGImagePropertyCIFFOwnerName].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyCIFFOwnerNameRef corefoundation.CFStringRef
	// KCGImagePropertyCIFFRecordID is the number of images taken since the camera shipped.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyCIFFRecordID
	KCGImagePropertyCIFFRecordID string
	// KCGImagePropertyCIFFRecordIDRef is the borrowed native CFStringRef for [KCGImagePropertyCIFFRecordID].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyCIFFRecordIDRef corefoundation.CFStringRef
	// KCGImagePropertyCIFFReleaseMethod is the method of shutter release—single-shot or continuous.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyCIFFReleaseMethod
	KCGImagePropertyCIFFReleaseMethod string
	// KCGImagePropertyCIFFReleaseMethodRef is the borrowed native CFStringRef for [KCGImagePropertyCIFFReleaseMethod].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyCIFFReleaseMethodRef corefoundation.CFStringRef
	// KCGImagePropertyCIFFReleaseTiming is the priority for shutter release timing—shutter or focus.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyCIFFReleaseTiming
	KCGImagePropertyCIFFReleaseTiming string
	// KCGImagePropertyCIFFReleaseTimingRef is the borrowed native CFStringRef for [KCGImagePropertyCIFFReleaseTiming].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyCIFFReleaseTimingRef corefoundation.CFStringRef
	// KCGImagePropertyCIFFSelfTimingTime is the time in milliseconds until shutter release when using the self-timer.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyCIFFSelfTimingTime
	KCGImagePropertyCIFFSelfTimingTime string
	// KCGImagePropertyCIFFSelfTimingTimeRef is the borrowed native CFStringRef for [KCGImagePropertyCIFFSelfTimingTime].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyCIFFSelfTimingTimeRef corefoundation.CFStringRef
	// KCGImagePropertyCIFFShootingMode is the shooting mode.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyCIFFShootingMode
	KCGImagePropertyCIFFShootingMode string
	// KCGImagePropertyCIFFShootingModeRef is the borrowed native CFStringRef for [KCGImagePropertyCIFFShootingMode].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyCIFFShootingModeRef corefoundation.CFStringRef
	// KCGImagePropertyCIFFWhiteBalanceIndex is the white balance index.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyCIFFWhiteBalanceIndex
	KCGImagePropertyCIFFWhiteBalanceIndex string
	// KCGImagePropertyCIFFWhiteBalanceIndexRef is the borrowed native CFStringRef for [KCGImagePropertyCIFFWhiteBalanceIndex].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyCIFFWhiteBalanceIndexRef corefoundation.CFStringRef
	// KCGImagePropertyColorModel is the color model of the image, such as RGB, CMYK, grayscale, or Lab.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyColorModel
	KCGImagePropertyColorModel string
	// KCGImagePropertyColorModelRef is the borrowed native CFStringRef for [KCGImagePropertyColorModel].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyColorModelRef corefoundation.CFStringRef
	// KCGImagePropertyColorModelCMYK is a Cyan Magenta Yellow Black (CMYK) color model.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyColorModelCMYK
	KCGImagePropertyColorModelCMYK string
	// KCGImagePropertyColorModelCMYKRef is the borrowed native CFStringRef for [KCGImagePropertyColorModelCMYK].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyColorModelCMYKRef corefoundation.CFStringRef
	// KCGImagePropertyColorModelGray is a grayscale color model.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyColorModelGray
	KCGImagePropertyColorModelGray string
	// KCGImagePropertyColorModelGrayRef is the borrowed native CFStringRef for [KCGImagePropertyColorModelGray].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyColorModelGrayRef corefoundation.CFStringRef
	// KCGImagePropertyColorModelLab is a Lab color model, where color values contain the amount of light and the amounts of four human-perceivable colors.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyColorModelLab
	KCGImagePropertyColorModelLab string
	// KCGImagePropertyColorModelLabRef is the borrowed native CFStringRef for [KCGImagePropertyColorModelLab].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyColorModelLabRef corefoundation.CFStringRef
	// KCGImagePropertyColorModelRGB is a Red Green Blue (RGB) color model.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyColorModelRGB
	KCGImagePropertyColorModelRGB string
	// KCGImagePropertyColorModelRGBRef is the borrowed native CFStringRef for [KCGImagePropertyColorModelRGB].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyColorModelRGBRef corefoundation.CFStringRef
	// KCGImagePropertyDNGActiveArea is the rectangle that defines the non-masked pixels of the sensor.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyDNGActiveArea
	KCGImagePropertyDNGActiveArea string
	// KCGImagePropertyDNGActiveAreaRef is the borrowed native CFStringRef for [KCGImagePropertyDNGActiveArea].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyDNGActiveAreaRef corefoundation.CFStringRef
	// KCGImagePropertyDNGAnalogBalance is the analog or digital gain that applies to the stored raw values.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyDNGAnalogBalance
	KCGImagePropertyDNGAnalogBalance string
	// KCGImagePropertyDNGAnalogBalanceRef is the borrowed native CFStringRef for [KCGImagePropertyDNGAnalogBalance].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyDNGAnalogBalanceRef corefoundation.CFStringRef
	// KCGImagePropertyDNGAntiAliasStrength is a hint to the DNG reader about how strong the camera’s antialias filter is.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyDNGAntiAliasStrength
	KCGImagePropertyDNGAntiAliasStrength string
	// KCGImagePropertyDNGAntiAliasStrengthRef is the borrowed native CFStringRef for [KCGImagePropertyDNGAntiAliasStrength].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyDNGAntiAliasStrengthRef corefoundation.CFStringRef
	// KCGImagePropertyDNGAsShotICCProfile is a profile that specifies default color rendering from camera color-space coordinates into the ICC profile space.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyDNGAsShotICCProfile
	KCGImagePropertyDNGAsShotICCProfile string
	// KCGImagePropertyDNGAsShotICCProfileRef is the borrowed native CFStringRef for [KCGImagePropertyDNGAsShotICCProfile].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyDNGAsShotICCProfileRef corefoundation.CFStringRef
	// KCGImagePropertyDNGAsShotNeutral is the selected white balance at the time of capture, encoded as the coordinates of a neutral color in linear reference space values.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyDNGAsShotNeutral
	KCGImagePropertyDNGAsShotNeutral string
	// KCGImagePropertyDNGAsShotNeutralRef is the borrowed native CFStringRef for [KCGImagePropertyDNGAsShotNeutral].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyDNGAsShotNeutralRef corefoundation.CFStringRef
	// KCGImagePropertyDNGAsShotPreProfileMatrix is a matrix to apply to the camera color-space coordinates before processing values through the ICC profile.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyDNGAsShotPreProfileMatrix
	KCGImagePropertyDNGAsShotPreProfileMatrix string
	// KCGImagePropertyDNGAsShotPreProfileMatrixRef is the borrowed native CFStringRef for [KCGImagePropertyDNGAsShotPreProfileMatrix].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyDNGAsShotPreProfileMatrixRef corefoundation.CFStringRef
	// KCGImagePropertyDNGAsShotProfileName is a string containing the name of the “as shot” camera profile, if any.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyDNGAsShotProfileName
	KCGImagePropertyDNGAsShotProfileName string
	// KCGImagePropertyDNGAsShotProfileNameRef is the borrowed native CFStringRef for [KCGImagePropertyDNGAsShotProfileName].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyDNGAsShotProfileNameRef corefoundation.CFStringRef
	// KCGImagePropertyDNGAsShotWhiteXY is the selected white balance at the time of capture, encoded as x-y chromaticity coordinates.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyDNGAsShotWhiteXY
	KCGImagePropertyDNGAsShotWhiteXY string
	// KCGImagePropertyDNGAsShotWhiteXYRef is the borrowed native CFStringRef for [KCGImagePropertyDNGAsShotWhiteXY].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyDNGAsShotWhiteXYRef corefoundation.CFStringRef
	// KCGImagePropertyDNGBackwardVersion is the oldest version for which a file is compatible.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyDNGBackwardVersion
	KCGImagePropertyDNGBackwardVersion string
	// KCGImagePropertyDNGBackwardVersionRef is the borrowed native CFStringRef for [KCGImagePropertyDNGBackwardVersion].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyDNGBackwardVersionRef corefoundation.CFStringRef
	// KCGImagePropertyDNGBaselineExposure is the amount by which to adjust the zero point of the exposure, specified in EV units.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyDNGBaselineExposure
	KCGImagePropertyDNGBaselineExposure string
	// KCGImagePropertyDNGBaselineExposureRef is the borrowed native CFStringRef for [KCGImagePropertyDNGBaselineExposure].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyDNGBaselineExposureRef corefoundation.CFStringRef
	// KCGImagePropertyDNGBaselineExposureOffset is the amount of EV units to add to the baseline exposure during image rendering.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyDNGBaselineExposureOffset
	KCGImagePropertyDNGBaselineExposureOffset string
	// KCGImagePropertyDNGBaselineExposureOffsetRef is the borrowed native CFStringRef for [KCGImagePropertyDNGBaselineExposureOffset].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyDNGBaselineExposureOffsetRef corefoundation.CFStringRef
	// KCGImagePropertyDNGBaselineNoise is the relative noise level of the camera model at an ISO of 100.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyDNGBaselineNoise
	KCGImagePropertyDNGBaselineNoise string
	// KCGImagePropertyDNGBaselineNoiseRef is the borrowed native CFStringRef for [KCGImagePropertyDNGBaselineNoise].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyDNGBaselineNoiseRef corefoundation.CFStringRef
	// KCGImagePropertyDNGBaselineSharpness is the amount of sharpening required for this camera model.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyDNGBaselineSharpness
	KCGImagePropertyDNGBaselineSharpness string
	// KCGImagePropertyDNGBaselineSharpnessRef is the borrowed native CFStringRef for [KCGImagePropertyDNGBaselineSharpness].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyDNGBaselineSharpnessRef corefoundation.CFStringRef
	// KCGImagePropertyDNGBayerGreenSplit is a value that specifies how closely green pixels in the blue/green rows track the green pixels in red/green rows.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyDNGBayerGreenSplit
	KCGImagePropertyDNGBayerGreenSplit string
	// KCGImagePropertyDNGBayerGreenSplitRef is the borrowed native CFStringRef for [KCGImagePropertyDNGBayerGreenSplit].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyDNGBayerGreenSplitRef corefoundation.CFStringRef
	// KCGImagePropertyDNGBestQualityScale is the scale factor to apply to the default scale to achieve the best quality image size.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyDNGBestQualityScale
	KCGImagePropertyDNGBestQualityScale string
	// KCGImagePropertyDNGBestQualityScaleRef is the borrowed native CFStringRef for [KCGImagePropertyDNGBestQualityScale].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyDNGBestQualityScaleRef corefoundation.CFStringRef
	// KCGImagePropertyDNGBlackLevel is the zero light encoding level, specified as a repeating pattern.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyDNGBlackLevel
	KCGImagePropertyDNGBlackLevel string
	// KCGImagePropertyDNGBlackLevelRef is the borrowed native CFStringRef for [KCGImagePropertyDNGBlackLevel].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyDNGBlackLevelRef corefoundation.CFStringRef
	// KCGImagePropertyDNGBlackLevelDeltaH is the difference between the zero-light encoding level for each column and the baseline zero-light encoding level.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyDNGBlackLevelDeltaH
	KCGImagePropertyDNGBlackLevelDeltaH string
	// KCGImagePropertyDNGBlackLevelDeltaHRef is the borrowed native CFStringRef for [KCGImagePropertyDNGBlackLevelDeltaH].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyDNGBlackLevelDeltaHRef corefoundation.CFStringRef
	// KCGImagePropertyDNGBlackLevelDeltaV is the difference between the zero-light encodoing level for each row and the baseline zero-light encoding level.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyDNGBlackLevelDeltaV
	KCGImagePropertyDNGBlackLevelDeltaV string
	// KCGImagePropertyDNGBlackLevelDeltaVRef is the borrowed native CFStringRef for [KCGImagePropertyDNGBlackLevelDeltaV].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyDNGBlackLevelDeltaVRef corefoundation.CFStringRef
	// KCGImagePropertyDNGBlackLevelRepeatDim is the repeat pattern size for the black level tag.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyDNGBlackLevelRepeatDim
	KCGImagePropertyDNGBlackLevelRepeatDim string
	// KCGImagePropertyDNGBlackLevelRepeatDimRef is the borrowed native CFStringRef for [KCGImagePropertyDNGBlackLevelRepeatDim].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyDNGBlackLevelRepeatDimRef corefoundation.CFStringRef
	// KCGImagePropertyDNGCFALayout is the spatial layout of the CFA.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyDNGCFALayout
	KCGImagePropertyDNGCFALayout string
	// KCGImagePropertyDNGCFALayoutRef is the borrowed native CFStringRef for [KCGImagePropertyDNGCFALayout].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyDNGCFALayoutRef corefoundation.CFStringRef
	// KCGImagePropertyDNGCFAPlaneColor is a mapping between the values in the CFA pattern tag and the plane numbers in linear raw space.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyDNGCFAPlaneColor
	KCGImagePropertyDNGCFAPlaneColor string
	// KCGImagePropertyDNGCFAPlaneColorRef is the borrowed native CFStringRef for [KCGImagePropertyDNGCFAPlaneColor].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyDNGCFAPlaneColorRef corefoundation.CFStringRef
	// KCGImagePropertyDNGCalibrationIlluminant1 is the illuminant for the first set of color calibration tags.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyDNGCalibrationIlluminant1
	KCGImagePropertyDNGCalibrationIlluminant1 string
	// KCGImagePropertyDNGCalibrationIlluminant1Ref is the borrowed native CFStringRef for [KCGImagePropertyDNGCalibrationIlluminant1].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyDNGCalibrationIlluminant1Ref corefoundation.CFStringRef
	// KCGImagePropertyDNGCalibrationIlluminant2 is the illuminant for an optional second set of color calibration tags.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyDNGCalibrationIlluminant2
	KCGImagePropertyDNGCalibrationIlluminant2 string
	// KCGImagePropertyDNGCalibrationIlluminant2Ref is the borrowed native CFStringRef for [KCGImagePropertyDNGCalibrationIlluminant2].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyDNGCalibrationIlluminant2Ref corefoundation.CFStringRef
	// KCGImagePropertyDNGCameraCalibration1 is a matrix that transforms reference camera native space values to camera-native space values under the first calibration illuminant.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyDNGCameraCalibration1
	KCGImagePropertyDNGCameraCalibration1 string
	// KCGImagePropertyDNGCameraCalibration1Ref is the borrowed native CFStringRef for [KCGImagePropertyDNGCameraCalibration1].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyDNGCameraCalibration1Ref corefoundation.CFStringRef
	// KCGImagePropertyDNGCameraCalibration2 is a matrix that transforms reference camera native space values to camera-native space values under the second calibration illuminant.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyDNGCameraCalibration2
	KCGImagePropertyDNGCameraCalibration2 string
	// KCGImagePropertyDNGCameraCalibration2Ref is the borrowed native CFStringRef for [KCGImagePropertyDNGCameraCalibration2].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyDNGCameraCalibration2Ref corefoundation.CFStringRef
	// KCGImagePropertyDNGCameraCalibrationSignature is a string to match against the profile calibration signature for the selected camera profile.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyDNGCameraCalibrationSignature
	KCGImagePropertyDNGCameraCalibrationSignature string
	// KCGImagePropertyDNGCameraCalibrationSignatureRef is the borrowed native CFStringRef for [KCGImagePropertyDNGCameraCalibrationSignature].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyDNGCameraCalibrationSignatureRef corefoundation.CFStringRef
	// KCGImagePropertyDNGCameraSerialNumber is the camera serial number.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyDNGCameraSerialNumber
	KCGImagePropertyDNGCameraSerialNumber string
	// KCGImagePropertyDNGCameraSerialNumberRef is the borrowed native CFStringRef for [KCGImagePropertyDNGCameraSerialNumber].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyDNGCameraSerialNumberRef corefoundation.CFStringRef
	// KCGImagePropertyDNGChromaBlurRadius is a hint to the DNG reader about how much chroma blur to apply to the image.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyDNGChromaBlurRadius
	KCGImagePropertyDNGChromaBlurRadius string
	// KCGImagePropertyDNGChromaBlurRadiusRef is the borrowed native CFStringRef for [KCGImagePropertyDNGChromaBlurRadius].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyDNGChromaBlurRadiusRef corefoundation.CFStringRef
	// KCGImagePropertyDNGColorMatrix1 is a transformation matrix that converts XYZ values to reference camera native color spaces, under the first calibration illuminant.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyDNGColorMatrix1
	KCGImagePropertyDNGColorMatrix1 string
	// KCGImagePropertyDNGColorMatrix1Ref is the borrowed native CFStringRef for [KCGImagePropertyDNGColorMatrix1].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyDNGColorMatrix1Ref corefoundation.CFStringRef
	// KCGImagePropertyDNGColorMatrix2 is a transformation matrix that converts XYZ values to reference camera native color spaces, under the second calibration illuminant.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyDNGColorMatrix2
	KCGImagePropertyDNGColorMatrix2 string
	// KCGImagePropertyDNGColorMatrix2Ref is the borrowed native CFStringRef for [KCGImagePropertyDNGColorMatrix2].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyDNGColorMatrix2Ref corefoundation.CFStringRef
	// KCGImagePropertyDNGColorimetricReference is the colorimetric reference for the CIE XYZ values.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyDNGColorimetricReference
	KCGImagePropertyDNGColorimetricReference string
	// KCGImagePropertyDNGColorimetricReferenceRef is the borrowed native CFStringRef for [KCGImagePropertyDNGColorimetricReference].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyDNGColorimetricReferenceRef corefoundation.CFStringRef
	// KCGImagePropertyDNGCurrentICCProfile is a profile that specifies default color rendering from camera color-space coordinates into the ICC profile space.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyDNGCurrentICCProfile
	KCGImagePropertyDNGCurrentICCProfile string
	// KCGImagePropertyDNGCurrentICCProfileRef is the borrowed native CFStringRef for [KCGImagePropertyDNGCurrentICCProfile].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyDNGCurrentICCProfileRef corefoundation.CFStringRef
	// KCGImagePropertyDNGCurrentPreProfileMatrix is a matrix to apply to the current camera color-space coordinates before processing values through the ICC profile.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyDNGCurrentPreProfileMatrix
	KCGImagePropertyDNGCurrentPreProfileMatrix string
	// KCGImagePropertyDNGCurrentPreProfileMatrixRef is the borrowed native CFStringRef for [KCGImagePropertyDNGCurrentPreProfileMatrix].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyDNGCurrentPreProfileMatrixRef corefoundation.CFStringRef
	// KCGImagePropertyDNGDefaultBlackRender is a hint to the raw converter about how to handle the black point during rendering.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyDNGDefaultBlackRender
	KCGImagePropertyDNGDefaultBlackRender string
	// KCGImagePropertyDNGDefaultBlackRenderRef is the borrowed native CFStringRef for [KCGImagePropertyDNGDefaultBlackRender].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyDNGDefaultBlackRenderRef corefoundation.CFStringRef
	// KCGImagePropertyDNGDefaultCropOrigin is the origin of the final image area, relative to the top-left corner of the active area rectangle.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyDNGDefaultCropOrigin
	KCGImagePropertyDNGDefaultCropOrigin string
	// KCGImagePropertyDNGDefaultCropOriginRef is the borrowed native CFStringRef for [KCGImagePropertyDNGDefaultCropOrigin].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyDNGDefaultCropOriginRef corefoundation.CFStringRef
	// KCGImagePropertyDNGDefaultCropSize is the size of the final image area, in raw image coordinates.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyDNGDefaultCropSize
	KCGImagePropertyDNGDefaultCropSize string
	// KCGImagePropertyDNGDefaultCropSizeRef is the borrowed native CFStringRef for [KCGImagePropertyDNGDefaultCropSize].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyDNGDefaultCropSizeRef corefoundation.CFStringRef
	// KCGImagePropertyDNGDefaultScale is the default scale factors for each direction to convert the image to square pixels.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyDNGDefaultScale
	KCGImagePropertyDNGDefaultScale string
	// KCGImagePropertyDNGDefaultScaleRef is the borrowed native CFStringRef for [KCGImagePropertyDNGDefaultScale].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyDNGDefaultScaleRef corefoundation.CFStringRef
	// KCGImagePropertyDNGDefaultUserCrop is a default user-crop rectangle in relative coordinates.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyDNGDefaultUserCrop
	KCGImagePropertyDNGDefaultUserCrop string
	// KCGImagePropertyDNGDefaultUserCropRef is the borrowed native CFStringRef for [KCGImagePropertyDNGDefaultUserCrop].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyDNGDefaultUserCropRef corefoundation.CFStringRef
	// KCGImagePropertyDNGDictionary is a dictionary of key-value pairs for an image that uses the Digital Negative (DNG) archival format.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyDNGDictionary
	KCGImagePropertyDNGDictionary string
	// KCGImagePropertyDNGDictionaryRef is the borrowed native CFStringRef for [KCGImagePropertyDNGDictionary].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyDNGDictionaryRef corefoundation.CFStringRef
	// KCGImagePropertyDNGExtraCameraProfiles is a list of file offsets to extra camera profiles.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyDNGExtraCameraProfiles
	KCGImagePropertyDNGExtraCameraProfiles string
	// KCGImagePropertyDNGExtraCameraProfilesRef is the borrowed native CFStringRef for [KCGImagePropertyDNGExtraCameraProfiles].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyDNGExtraCameraProfilesRef corefoundation.CFStringRef
	// KCGImagePropertyDNGFixVignetteRadial is an opcode to apply a gain function to an image to correct vignetting.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyDNGFixVignetteRadial
	KCGImagePropertyDNGFixVignetteRadial string
	// KCGImagePropertyDNGFixVignetteRadialRef is the borrowed native CFStringRef for [KCGImagePropertyDNGFixVignetteRadial].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyDNGFixVignetteRadialRef corefoundation.CFStringRef
	// KCGImagePropertyDNGForwardMatrix1 is a matrix that maps white balanced camera colors to XYZ D50 colors.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyDNGForwardMatrix1
	KCGImagePropertyDNGForwardMatrix1 string
	// KCGImagePropertyDNGForwardMatrix1Ref is the borrowed native CFStringRef for [KCGImagePropertyDNGForwardMatrix1].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyDNGForwardMatrix1Ref corefoundation.CFStringRef
	// KCGImagePropertyDNGForwardMatrix2 is a matrix that maps white balanced camera colors to XYZ D50 colors.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyDNGForwardMatrix2
	KCGImagePropertyDNGForwardMatrix2 string
	// KCGImagePropertyDNGForwardMatrix2Ref is the borrowed native CFStringRef for [KCGImagePropertyDNGForwardMatrix2].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyDNGForwardMatrix2Ref corefoundation.CFStringRef
	// KCGImagePropertyDNGLensInfo is information about the lens used for the image.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyDNGLensInfo
	KCGImagePropertyDNGLensInfo string
	// KCGImagePropertyDNGLensInfoRef is the borrowed native CFStringRef for [KCGImagePropertyDNGLensInfo].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyDNGLensInfoRef corefoundation.CFStringRef
	// KCGImagePropertyDNGLinearResponseLimit is the fraction of the encoding range, above which the response may become significantly non-linear.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyDNGLinearResponseLimit
	KCGImagePropertyDNGLinearResponseLimit string
	// KCGImagePropertyDNGLinearResponseLimitRef is the borrowed native CFStringRef for [KCGImagePropertyDNGLinearResponseLimit].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyDNGLinearResponseLimitRef corefoundation.CFStringRef
	// KCGImagePropertyDNGLinearizationTable is a lookup table that maps stored values into linear values.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyDNGLinearizationTable
	KCGImagePropertyDNGLinearizationTable string
	// KCGImagePropertyDNGLinearizationTableRef is the borrowed native CFStringRef for [KCGImagePropertyDNGLinearizationTable].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyDNGLinearizationTableRef corefoundation.CFStringRef
	// KCGImagePropertyDNGLocalizedCameraModel is the localized camera model name.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyDNGLocalizedCameraModel
	KCGImagePropertyDNGLocalizedCameraModel string
	// KCGImagePropertyDNGLocalizedCameraModelRef is the borrowed native CFStringRef for [KCGImagePropertyDNGLocalizedCameraModel].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyDNGLocalizedCameraModelRef corefoundation.CFStringRef
	// KCGImagePropertyDNGMakerNoteSafety is a Boolean value that tells the DNG reader whether the EXIF MakerNote tag is safe to preserve.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyDNGMakerNoteSafety
	KCGImagePropertyDNGMakerNoteSafety string
	// KCGImagePropertyDNGMakerNoteSafetyRef is the borrowed native CFStringRef for [KCGImagePropertyDNGMakerNoteSafety].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyDNGMakerNoteSafetyRef corefoundation.CFStringRef
	// KCGImagePropertyDNGMaskedAreas is a list of non-overlapping rectangles that contain fully masked pixels in the image.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyDNGMaskedAreas
	KCGImagePropertyDNGMaskedAreas string
	// KCGImagePropertyDNGMaskedAreasRef is the borrowed native CFStringRef for [KCGImagePropertyDNGMaskedAreas].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyDNGMaskedAreasRef corefoundation.CFStringRef
	// KCGImagePropertyDNGNewRawImageDigest is an MD5 digest of the raw image data.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyDNGNewRawImageDigest
	KCGImagePropertyDNGNewRawImageDigest string
	// KCGImagePropertyDNGNewRawImageDigestRef is the borrowed native CFStringRef for [KCGImagePropertyDNGNewRawImageDigest].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyDNGNewRawImageDigestRef corefoundation.CFStringRef
	// KCGImagePropertyDNGNoiseProfile is the amount of noise in the raw image.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyDNGNoiseProfile
	KCGImagePropertyDNGNoiseProfile string
	// KCGImagePropertyDNGNoiseProfileRef is the borrowed native CFStringRef for [KCGImagePropertyDNGNoiseProfile].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyDNGNoiseProfileRef corefoundation.CFStringRef
	// KCGImagePropertyDNGNoiseReductionApplied is the amount of noise reduction applied to the raw data on a scale of 0.0 to 1.0.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyDNGNoiseReductionApplied
	KCGImagePropertyDNGNoiseReductionApplied string
	// KCGImagePropertyDNGNoiseReductionAppliedRef is the borrowed native CFStringRef for [KCGImagePropertyDNGNoiseReductionApplied].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyDNGNoiseReductionAppliedRef corefoundation.CFStringRef
	// KCGImagePropertyDNGOpcodeList1 is the list of opcodes to apply to the raw image, as read directly from the file.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyDNGOpcodeList1
	KCGImagePropertyDNGOpcodeList1 string
	// KCGImagePropertyDNGOpcodeList1Ref is the borrowed native CFStringRef for [KCGImagePropertyDNGOpcodeList1].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyDNGOpcodeList1Ref corefoundation.CFStringRef
	// KCGImagePropertyDNGOpcodeList2 is tHe list of opcodes to apply to the raw image, after mapping it to linear reference values.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyDNGOpcodeList2
	KCGImagePropertyDNGOpcodeList2 string
	// KCGImagePropertyDNGOpcodeList2Ref is the borrowed native CFStringRef for [KCGImagePropertyDNGOpcodeList2].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyDNGOpcodeList2Ref corefoundation.CFStringRef
	// KCGImagePropertyDNGOpcodeList3 is the list of opcodes to apply to the raw image, after demosaicing it.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyDNGOpcodeList3
	KCGImagePropertyDNGOpcodeList3 string
	// KCGImagePropertyDNGOpcodeList3Ref is the borrowed native CFStringRef for [KCGImagePropertyDNGOpcodeList3].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyDNGOpcodeList3Ref corefoundation.CFStringRef
	// KCGImagePropertyDNGOriginalBestQualityFinalSize is the best-quality final size of the larger original file that was the source of this proxy.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyDNGOriginalBestQualityFinalSize
	KCGImagePropertyDNGOriginalBestQualityFinalSize string
	// KCGImagePropertyDNGOriginalBestQualityFinalSizeRef is the borrowed native CFStringRef for [KCGImagePropertyDNGOriginalBestQualityFinalSize].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyDNGOriginalBestQualityFinalSizeRef corefoundation.CFStringRef
	// KCGImagePropertyDNGOriginalDefaultCropSize is the default crop size of the larger original file that was the source of this proxy.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyDNGOriginalDefaultCropSize
	KCGImagePropertyDNGOriginalDefaultCropSize string
	// KCGImagePropertyDNGOriginalDefaultCropSizeRef is the borrowed native CFStringRef for [KCGImagePropertyDNGOriginalDefaultCropSize].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyDNGOriginalDefaultCropSizeRef corefoundation.CFStringRef
	// KCGImagePropertyDNGOriginalDefaultFinalSize is tHe default final size of the larger original file that was the source of this proxy.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyDNGOriginalDefaultFinalSize
	KCGImagePropertyDNGOriginalDefaultFinalSize string
	// KCGImagePropertyDNGOriginalDefaultFinalSizeRef is the borrowed native CFStringRef for [KCGImagePropertyDNGOriginalDefaultFinalSize].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyDNGOriginalDefaultFinalSizeRef corefoundation.CFStringRef
	// KCGImagePropertyDNGOriginalRawFileData is the compressed contents of the original raw file.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyDNGOriginalRawFileData
	KCGImagePropertyDNGOriginalRawFileData string
	// KCGImagePropertyDNGOriginalRawFileDataRef is the borrowed native CFStringRef for [KCGImagePropertyDNGOriginalRawFileData].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyDNGOriginalRawFileDataRef corefoundation.CFStringRef
	// KCGImagePropertyDNGOriginalRawFileDigest is an MD5 digest of the data stored for the original raw file data.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyDNGOriginalRawFileDigest
	KCGImagePropertyDNGOriginalRawFileDigest string
	// KCGImagePropertyDNGOriginalRawFileDigestRef is the borrowed native CFStringRef for [KCGImagePropertyDNGOriginalRawFileDigest].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyDNGOriginalRawFileDigestRef corefoundation.CFStringRef
	// KCGImagePropertyDNGOriginalRawFileName is the file name of the original raw file.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyDNGOriginalRawFileName
	KCGImagePropertyDNGOriginalRawFileName string
	// KCGImagePropertyDNGOriginalRawFileNameRef is the borrowed native CFStringRef for [KCGImagePropertyDNGOriginalRawFileName].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyDNGOriginalRawFileNameRef corefoundation.CFStringRef
	// KCGImagePropertyDNGPreviewApplicationName is the name of the app that created the preview stored in the IFD.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyDNGPreviewApplicationName
	KCGImagePropertyDNGPreviewApplicationName string
	// KCGImagePropertyDNGPreviewApplicationNameRef is the borrowed native CFStringRef for [KCGImagePropertyDNGPreviewApplicationName].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyDNGPreviewApplicationNameRef corefoundation.CFStringRef
	// KCGImagePropertyDNGPreviewApplicationVersion is the version number of the app that created the preview stored in the IFD.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyDNGPreviewApplicationVersion
	KCGImagePropertyDNGPreviewApplicationVersion string
	// KCGImagePropertyDNGPreviewApplicationVersionRef is the borrowed native CFStringRef for [KCGImagePropertyDNGPreviewApplicationVersion].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyDNGPreviewApplicationVersionRef corefoundation.CFStringRef
	// KCGImagePropertyDNGPreviewColorSpace is the color space associated with the rendered preview.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyDNGPreviewColorSpace
	KCGImagePropertyDNGPreviewColorSpace string
	// KCGImagePropertyDNGPreviewColorSpaceRef is the borrowed native CFStringRef for [KCGImagePropertyDNGPreviewColorSpace].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyDNGPreviewColorSpaceRef corefoundation.CFStringRef
	// KCGImagePropertyDNGPreviewDateTime is the date and time for the render of the preview.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyDNGPreviewDateTime
	KCGImagePropertyDNGPreviewDateTime string
	// KCGImagePropertyDNGPreviewDateTimeRef is the borrowed native CFStringRef for [KCGImagePropertyDNGPreviewDateTime].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyDNGPreviewDateTimeRef corefoundation.CFStringRef
	// KCGImagePropertyDNGPreviewSettingsDigest is a unique ID of the conversion settings used to render the preview.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyDNGPreviewSettingsDigest
	KCGImagePropertyDNGPreviewSettingsDigest string
	// KCGImagePropertyDNGPreviewSettingsDigestRef is the borrowed native CFStringRef for [KCGImagePropertyDNGPreviewSettingsDigest].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyDNGPreviewSettingsDigestRef corefoundation.CFStringRef
	// KCGImagePropertyDNGPreviewSettingsName is the name of the conversion settings for the preview.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyDNGPreviewSettingsName
	KCGImagePropertyDNGPreviewSettingsName string
	// KCGImagePropertyDNGPreviewSettingsNameRef is the borrowed native CFStringRef for [KCGImagePropertyDNGPreviewSettingsName].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyDNGPreviewSettingsNameRef corefoundation.CFStringRef
	// KCGImagePropertyDNGPrivateData is private data that manufacturers may store with an image and use in their own converters.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyDNGPrivateData
	KCGImagePropertyDNGPrivateData string
	// KCGImagePropertyDNGPrivateDataRef is the borrowed native CFStringRef for [KCGImagePropertyDNGPrivateData].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyDNGPrivateDataRef corefoundation.CFStringRef
	// KCGImagePropertyDNGProfileCalibrationSignature is a string that describes the calibration for the current profile.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyDNGProfileCalibrationSignature
	KCGImagePropertyDNGProfileCalibrationSignature string
	// KCGImagePropertyDNGProfileCalibrationSignatureRef is the borrowed native CFStringRef for [KCGImagePropertyDNGProfileCalibrationSignature].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyDNGProfileCalibrationSignatureRef corefoundation.CFStringRef
	// KCGImagePropertyDNGProfileCopyright is the copyright information for the camera profile.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyDNGProfileCopyright
	KCGImagePropertyDNGProfileCopyright string
	// KCGImagePropertyDNGProfileCopyrightRef is the borrowed native CFStringRef for [KCGImagePropertyDNGProfileCopyright].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyDNGProfileCopyrightRef corefoundation.CFStringRef
	// KCGImagePropertyDNGProfileEmbedPolicy is the usage rules for the camera profile.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyDNGProfileEmbedPolicy
	KCGImagePropertyDNGProfileEmbedPolicy string
	// KCGImagePropertyDNGProfileEmbedPolicyRef is the borrowed native CFStringRef for [KCGImagePropertyDNGProfileEmbedPolicy].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyDNGProfileEmbedPolicyRef corefoundation.CFStringRef
	// KCGImagePropertyDNGProfileHueSatMapData1 is the data for the first hue/saturation/value mapping table.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyDNGProfileHueSatMapData1
	KCGImagePropertyDNGProfileHueSatMapData1 string
	// KCGImagePropertyDNGProfileHueSatMapData1Ref is the borrowed native CFStringRef for [KCGImagePropertyDNGProfileHueSatMapData1].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyDNGProfileHueSatMapData1Ref corefoundation.CFStringRef
	// KCGImagePropertyDNGProfileHueSatMapData2 is the data for the second hue/saturation/value mapping table.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyDNGProfileHueSatMapData2
	KCGImagePropertyDNGProfileHueSatMapData2 string
	// KCGImagePropertyDNGProfileHueSatMapData2Ref is the borrowed native CFStringRef for [KCGImagePropertyDNGProfileHueSatMapData2].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyDNGProfileHueSatMapData2Ref corefoundation.CFStringRef
	// KCGImagePropertyDNGProfileHueSatMapDims is the number of input samples in each dimension of the hue/saturation/value mapping tables.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyDNGProfileHueSatMapDims
	KCGImagePropertyDNGProfileHueSatMapDims string
	// KCGImagePropertyDNGProfileHueSatMapDimsRef is the borrowed native CFStringRef for [KCGImagePropertyDNGProfileHueSatMapDims].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyDNGProfileHueSatMapDimsRef corefoundation.CFStringRef
	// KCGImagePropertyDNGProfileHueSatMapEncoding is the encoding option to use when indexing into a 3D look table during raw conversion.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyDNGProfileHueSatMapEncoding
	KCGImagePropertyDNGProfileHueSatMapEncoding string
	// KCGImagePropertyDNGProfileHueSatMapEncodingRef is the borrowed native CFStringRef for [KCGImagePropertyDNGProfileHueSatMapEncoding].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyDNGProfileHueSatMapEncodingRef corefoundation.CFStringRef
	// KCGImagePropertyDNGProfileLookTableData is the default “look” table to apply when processing the image as a starting point for user adjustment.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyDNGProfileLookTableData
	KCGImagePropertyDNGProfileLookTableData string
	// KCGImagePropertyDNGProfileLookTableDataRef is the borrowed native CFStringRef for [KCGImagePropertyDNGProfileLookTableData].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyDNGProfileLookTableDataRef corefoundation.CFStringRef
	// KCGImagePropertyDNGProfileLookTableDims is the number of input samples in each dimentsion of a default “look” table.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyDNGProfileLookTableDims
	KCGImagePropertyDNGProfileLookTableDims string
	// KCGImagePropertyDNGProfileLookTableDimsRef is the borrowed native CFStringRef for [KCGImagePropertyDNGProfileLookTableDims].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyDNGProfileLookTableDimsRef corefoundation.CFStringRef
	// KCGImagePropertyDNGProfileLookTableEncoding is the encoding option to use when indexing into a 3D look table during raw conversion.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyDNGProfileLookTableEncoding
	KCGImagePropertyDNGProfileLookTableEncoding string
	// KCGImagePropertyDNGProfileLookTableEncodingRef is the borrowed native CFStringRef for [KCGImagePropertyDNGProfileLookTableEncoding].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyDNGProfileLookTableEncodingRef corefoundation.CFStringRef
	// KCGImagePropertyDNGProfileName is a string containing the name of the camera profile.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyDNGProfileName
	KCGImagePropertyDNGProfileName string
	// KCGImagePropertyDNGProfileNameRef is the borrowed native CFStringRef for [KCGImagePropertyDNGProfileName].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyDNGProfileNameRef corefoundation.CFStringRef
	// KCGImagePropertyDNGProfileToneCurve is the default tone curve to apply when processing the image as a starting point for user adjustments.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyDNGProfileToneCurve
	KCGImagePropertyDNGProfileToneCurve string
	// KCGImagePropertyDNGProfileToneCurveRef is the borrowed native CFStringRef for [KCGImagePropertyDNGProfileToneCurve].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyDNGProfileToneCurveRef corefoundation.CFStringRef
	// KCGImagePropertyDNGRawDataUniqueID is a 16-byte unique identifier for the raw image data.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyDNGRawDataUniqueID
	KCGImagePropertyDNGRawDataUniqueID string
	// KCGImagePropertyDNGRawDataUniqueIDRef is the borrowed native CFStringRef for [KCGImagePropertyDNGRawDataUniqueID].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyDNGRawDataUniqueIDRef corefoundation.CFStringRef
	// KCGImagePropertyDNGRawImageDigest is a modified MD5 digest of the raw image data.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyDNGRawImageDigest
	KCGImagePropertyDNGRawImageDigest string
	// KCGImagePropertyDNGRawImageDigestRef is the borrowed native CFStringRef for [KCGImagePropertyDNGRawImageDigest].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyDNGRawImageDigestRef corefoundation.CFStringRef
	// KCGImagePropertyDNGRawToPreviewGain is the gain between the main raw IFD and the preview IFD that contains this tag.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyDNGRawToPreviewGain
	KCGImagePropertyDNGRawToPreviewGain string
	// KCGImagePropertyDNGRawToPreviewGainRef is the borrowed native CFStringRef for [KCGImagePropertyDNGRawToPreviewGain].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyDNGRawToPreviewGainRef corefoundation.CFStringRef
	// KCGImagePropertyDNGReductionMatrix1 is a reduction matrix that converts color camera-native space values to XYZ values, under the first calibration illuminant.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyDNGReductionMatrix1
	KCGImagePropertyDNGReductionMatrix1 string
	// KCGImagePropertyDNGReductionMatrix1Ref is the borrowed native CFStringRef for [KCGImagePropertyDNGReductionMatrix1].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyDNGReductionMatrix1Ref corefoundation.CFStringRef
	// KCGImagePropertyDNGReductionMatrix2 is a reduction matrix that converts color camera-native space values to XYZ values, under the second calibration illuminant.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyDNGReductionMatrix2
	KCGImagePropertyDNGReductionMatrix2 string
	// KCGImagePropertyDNGReductionMatrix2Ref is the borrowed native CFStringRef for [KCGImagePropertyDNGReductionMatrix2].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyDNGReductionMatrix2Ref corefoundation.CFStringRef
	// KCGImagePropertyDNGRowInterleaveFactor is the number of interleaved fields for the rows of the image.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyDNGRowInterleaveFactor
	KCGImagePropertyDNGRowInterleaveFactor string
	// KCGImagePropertyDNGRowInterleaveFactorRef is the borrowed native CFStringRef for [KCGImagePropertyDNGRowInterleaveFactor].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyDNGRowInterleaveFactorRef corefoundation.CFStringRef
	// KCGImagePropertyDNGShadowScale is a tag that Adobe Camera Raw uses to control the sensitivity of its Shadows slider.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyDNGShadowScale
	KCGImagePropertyDNGShadowScale string
	// KCGImagePropertyDNGShadowScaleRef is the borrowed native CFStringRef for [KCGImagePropertyDNGShadowScale].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyDNGShadowScaleRef corefoundation.CFStringRef
	// KCGImagePropertyDNGSubTileBlockSize is the size of rectangular blocks that tiles use to group pixels.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyDNGSubTileBlockSize
	KCGImagePropertyDNGSubTileBlockSize string
	// KCGImagePropertyDNGSubTileBlockSizeRef is the borrowed native CFStringRef for [KCGImagePropertyDNGSubTileBlockSize].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyDNGSubTileBlockSizeRef corefoundation.CFStringRef
	// KCGImagePropertyDNGUniqueCameraModel is a unique, nonlocalized name for the camera model.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyDNGUniqueCameraModel
	KCGImagePropertyDNGUniqueCameraModel string
	// KCGImagePropertyDNGUniqueCameraModelRef is the borrowed native CFStringRef for [KCGImagePropertyDNGUniqueCameraModel].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyDNGUniqueCameraModelRef corefoundation.CFStringRef
	// KCGImagePropertyDNGVersion is an encoding of the four-tier version number.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyDNGVersion
	KCGImagePropertyDNGVersion string
	// KCGImagePropertyDNGVersionRef is the borrowed native CFStringRef for [KCGImagePropertyDNGVersion].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyDNGVersionRef corefoundation.CFStringRef
	// KCGImagePropertyDNGWarpFisheye is an opcode to unwrap an image captued with a fisheye lens and map it to a perspective projection.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyDNGWarpFisheye
	KCGImagePropertyDNGWarpFisheye string
	// KCGImagePropertyDNGWarpFisheyeRef is the borrowed native CFStringRef for [KCGImagePropertyDNGWarpFisheye].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyDNGWarpFisheyeRef corefoundation.CFStringRef
	// KCGImagePropertyDNGWarpRectilinear is an opcode to apply a warp to an image to correct for geometric distortion and lateral chromatic aberration for rectilinear lenses.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyDNGWarpRectilinear
	KCGImagePropertyDNGWarpRectilinear string
	// KCGImagePropertyDNGWarpRectilinearRef is the borrowed native CFStringRef for [KCGImagePropertyDNGWarpRectilinear].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyDNGWarpRectilinearRef corefoundation.CFStringRef
	// KCGImagePropertyDNGWhiteLevel is the saturated encoding level for the raw sample values.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyDNGWhiteLevel
	KCGImagePropertyDNGWhiteLevel string
	// KCGImagePropertyDNGWhiteLevelRef is the borrowed native CFStringRef for [KCGImagePropertyDNGWhiteLevel].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyDNGWhiteLevelRef corefoundation.CFStringRef
	// KCGImagePropertyDPIHeight is the resolution, in dots per inch, in the y dimension.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyDPIHeight
	KCGImagePropertyDPIHeight string
	// KCGImagePropertyDPIHeightRef is the borrowed native CFStringRef for [KCGImagePropertyDPIHeight].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyDPIHeightRef corefoundation.CFStringRef
	// KCGImagePropertyDPIWidth is the resolution, in dots per inch, in the x dimension.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyDPIWidth
	KCGImagePropertyDPIWidth string
	// KCGImagePropertyDPIWidthRef is the borrowed native CFStringRef for [KCGImagePropertyDPIWidth].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyDPIWidthRef corefoundation.CFStringRef
	// KCGImagePropertyDepth is the number of bits in the color sample of a pixel.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyDepth
	KCGImagePropertyDepth string
	// KCGImagePropertyDepthRef is the borrowed native CFStringRef for [KCGImagePropertyDepth].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyDepthRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyEncoder
	KCGImagePropertyEncoder string
	// KCGImagePropertyEncoderRef is the borrowed native CFStringRef for [KCGImagePropertyEncoder].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyEncoderRef corefoundation.CFStringRef
	// KCGImagePropertyExifApertureValue is the aperture value.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyExifApertureValue
	KCGImagePropertyExifApertureValue string
	// KCGImagePropertyExifApertureValueRef is the borrowed native CFStringRef for [KCGImagePropertyExifApertureValue].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyExifApertureValueRef corefoundation.CFStringRef
	// KCGImagePropertyExifAuxDictionary is an auxiliary dictionary of key-value pairs for an image that uses Exchangeable Image File Format (EXIF).
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyExifAuxDictionary
	KCGImagePropertyExifAuxDictionary string
	// KCGImagePropertyExifAuxDictionaryRef is the borrowed native CFStringRef for [KCGImagePropertyExifAuxDictionary].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyExifAuxDictionaryRef corefoundation.CFStringRef
	// KCGImagePropertyExifAuxFirmware is firmware information.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyExifAuxFirmware
	KCGImagePropertyExifAuxFirmware string
	// KCGImagePropertyExifAuxFirmwareRef is the borrowed native CFStringRef for [KCGImagePropertyExifAuxFirmware].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyExifAuxFirmwareRef corefoundation.CFStringRef
	// KCGImagePropertyExifAuxFlashCompensation is flash compensation.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyExifAuxFlashCompensation
	KCGImagePropertyExifAuxFlashCompensation string
	// KCGImagePropertyExifAuxFlashCompensationRef is the borrowed native CFStringRef for [KCGImagePropertyExifAuxFlashCompensation].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyExifAuxFlashCompensationRef corefoundation.CFStringRef
	// KCGImagePropertyExifAuxImageNumber is the image number.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyExifAuxImageNumber
	KCGImagePropertyExifAuxImageNumber string
	// KCGImagePropertyExifAuxImageNumberRef is the borrowed native CFStringRef for [KCGImagePropertyExifAuxImageNumber].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyExifAuxImageNumberRef corefoundation.CFStringRef
	// KCGImagePropertyExifAuxLensID is the lens ID.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyExifAuxLensID
	KCGImagePropertyExifAuxLensID string
	// KCGImagePropertyExifAuxLensIDRef is the borrowed native CFStringRef for [KCGImagePropertyExifAuxLensID].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyExifAuxLensIDRef corefoundation.CFStringRef
	// KCGImagePropertyExifAuxLensInfo is lens information.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyExifAuxLensInfo
	KCGImagePropertyExifAuxLensInfo string
	// KCGImagePropertyExifAuxLensInfoRef is the borrowed native CFStringRef for [KCGImagePropertyExifAuxLensInfo].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyExifAuxLensInfoRef corefoundation.CFStringRef
	// KCGImagePropertyExifAuxLensModel is the lens model.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyExifAuxLensModel
	KCGImagePropertyExifAuxLensModel string
	// KCGImagePropertyExifAuxLensModelRef is the borrowed native CFStringRef for [KCGImagePropertyExifAuxLensModel].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyExifAuxLensModelRef corefoundation.CFStringRef
	// KCGImagePropertyExifAuxLensSerialNumber is the lens serial number.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyExifAuxLensSerialNumber
	KCGImagePropertyExifAuxLensSerialNumber string
	// KCGImagePropertyExifAuxLensSerialNumberRef is the borrowed native CFStringRef for [KCGImagePropertyExifAuxLensSerialNumber].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyExifAuxLensSerialNumberRef corefoundation.CFStringRef
	// KCGImagePropertyExifAuxOwnerName is the owner name.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyExifAuxOwnerName
	KCGImagePropertyExifAuxOwnerName string
	// KCGImagePropertyExifAuxOwnerNameRef is the borrowed native CFStringRef for [KCGImagePropertyExifAuxOwnerName].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyExifAuxOwnerNameRef corefoundation.CFStringRef
	// KCGImagePropertyExifAuxSerialNumber is the serial number.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyExifAuxSerialNumber
	KCGImagePropertyExifAuxSerialNumber string
	// KCGImagePropertyExifAuxSerialNumberRef is the borrowed native CFStringRef for [KCGImagePropertyExifAuxSerialNumber].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyExifAuxSerialNumberRef corefoundation.CFStringRef
	// KCGImagePropertyExifBodySerialNumber is a string with the serial number of the camera.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyExifBodySerialNumber
	KCGImagePropertyExifBodySerialNumber string
	// KCGImagePropertyExifBodySerialNumberRef is the borrowed native CFStringRef for [KCGImagePropertyExifBodySerialNumber].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyExifBodySerialNumberRef corefoundation.CFStringRef
	// KCGImagePropertyExifBrightnessValue is the brightness value.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyExifBrightnessValue
	KCGImagePropertyExifBrightnessValue string
	// KCGImagePropertyExifBrightnessValueRef is the borrowed native CFStringRef for [KCGImagePropertyExifBrightnessValue].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyExifBrightnessValueRef corefoundation.CFStringRef
	// KCGImagePropertyExifCFAPattern is the color filter array (CFA) pattern, which is the geometric pattern of the image sensor for a 1-chip color sensor area.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyExifCFAPattern
	KCGImagePropertyExifCFAPattern string
	// KCGImagePropertyExifCFAPatternRef is the borrowed native CFStringRef for [KCGImagePropertyExifCFAPattern].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyExifCFAPatternRef corefoundation.CFStringRef
	// KCGImagePropertyExifCameraOwnerName is a string with the name of the camera’s owner.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyExifCameraOwnerName
	KCGImagePropertyExifCameraOwnerName string
	// KCGImagePropertyExifCameraOwnerNameRef is the borrowed native CFStringRef for [KCGImagePropertyExifCameraOwnerName].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyExifCameraOwnerNameRef corefoundation.CFStringRef
	// KCGImagePropertyExifColorSpace is the color space.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyExifColorSpace
	KCGImagePropertyExifColorSpace string
	// KCGImagePropertyExifColorSpaceRef is the borrowed native CFStringRef for [KCGImagePropertyExifColorSpace].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyExifColorSpaceRef corefoundation.CFStringRef
	// KCGImagePropertyExifComponentsConfiguration is the components configuration for compressed data.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyExifComponentsConfiguration
	KCGImagePropertyExifComponentsConfiguration string
	// KCGImagePropertyExifComponentsConfigurationRef is the borrowed native CFStringRef for [KCGImagePropertyExifComponentsConfiguration].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyExifComponentsConfigurationRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyExifCompositeImage
	KCGImagePropertyExifCompositeImage string
	// KCGImagePropertyExifCompositeImageRef is the borrowed native CFStringRef for [KCGImagePropertyExifCompositeImage].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyExifCompositeImageRef corefoundation.CFStringRef
	// KCGImagePropertyExifCompressedBitsPerPixel is the bits per pixel of the compression mode.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyExifCompressedBitsPerPixel
	KCGImagePropertyExifCompressedBitsPerPixel string
	// KCGImagePropertyExifCompressedBitsPerPixelRef is the borrowed native CFStringRef for [KCGImagePropertyExifCompressedBitsPerPixel].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyExifCompressedBitsPerPixelRef corefoundation.CFStringRef
	// KCGImagePropertyExifContrast is the contrast setting.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyExifContrast
	KCGImagePropertyExifContrast string
	// KCGImagePropertyExifContrastRef is the borrowed native CFStringRef for [KCGImagePropertyExifContrast].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyExifContrastRef corefoundation.CFStringRef
	// KCGImagePropertyExifCustomRendered is special rendering performed on the image data.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyExifCustomRendered
	KCGImagePropertyExifCustomRendered string
	// KCGImagePropertyExifCustomRenderedRef is the borrowed native CFStringRef for [KCGImagePropertyExifCustomRendered].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyExifCustomRenderedRef corefoundation.CFStringRef
	// KCGImagePropertyExifDateTimeDigitized is the digitized date and time.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyExifDateTimeDigitized
	KCGImagePropertyExifDateTimeDigitized string
	// KCGImagePropertyExifDateTimeDigitizedRef is the borrowed native CFStringRef for [KCGImagePropertyExifDateTimeDigitized].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyExifDateTimeDigitizedRef corefoundation.CFStringRef
	// KCGImagePropertyExifDateTimeOriginal is the original date and time.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyExifDateTimeOriginal
	KCGImagePropertyExifDateTimeOriginal string
	// KCGImagePropertyExifDateTimeOriginalRef is the borrowed native CFStringRef for [KCGImagePropertyExifDateTimeOriginal].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyExifDateTimeOriginalRef corefoundation.CFStringRef
	// KCGImagePropertyExifDeviceSettingDescription is for a particular camera mode, indicates the conditions for taking the picture.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyExifDeviceSettingDescription
	KCGImagePropertyExifDeviceSettingDescription string
	// KCGImagePropertyExifDeviceSettingDescriptionRef is the borrowed native CFStringRef for [KCGImagePropertyExifDeviceSettingDescription].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyExifDeviceSettingDescriptionRef corefoundation.CFStringRef
	// KCGImagePropertyExifDictionary is a dictionary of key-value pairs for an image that uses Exchangeable Image File Format (EXIF).
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyExifDictionary
	KCGImagePropertyExifDictionary string
	// KCGImagePropertyExifDictionaryRef is the borrowed native CFStringRef for [KCGImagePropertyExifDictionary].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyExifDictionaryRef corefoundation.CFStringRef
	// KCGImagePropertyExifDigitalZoomRatio is the digital zoom ratio.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyExifDigitalZoomRatio
	KCGImagePropertyExifDigitalZoomRatio string
	// KCGImagePropertyExifDigitalZoomRatioRef is the borrowed native CFStringRef for [KCGImagePropertyExifDigitalZoomRatio].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyExifDigitalZoomRatioRef corefoundation.CFStringRef
	// KCGImagePropertyExifExposureBiasValue is the exposure bias value.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyExifExposureBiasValue
	KCGImagePropertyExifExposureBiasValue string
	// KCGImagePropertyExifExposureBiasValueRef is the borrowed native CFStringRef for [KCGImagePropertyExifExposureBiasValue].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyExifExposureBiasValueRef corefoundation.CFStringRef
	// KCGImagePropertyExifExposureIndex is the selected exposure index.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyExifExposureIndex
	KCGImagePropertyExifExposureIndex string
	// KCGImagePropertyExifExposureIndexRef is the borrowed native CFStringRef for [KCGImagePropertyExifExposureIndex].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyExifExposureIndexRef corefoundation.CFStringRef
	// KCGImagePropertyExifExposureMode is the exposure mode setting.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyExifExposureMode
	KCGImagePropertyExifExposureMode string
	// KCGImagePropertyExifExposureModeRef is the borrowed native CFStringRef for [KCGImagePropertyExifExposureMode].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyExifExposureModeRef corefoundation.CFStringRef
	// KCGImagePropertyExifExposureProgram is the exposure program.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyExifExposureProgram
	KCGImagePropertyExifExposureProgram string
	// KCGImagePropertyExifExposureProgramRef is the borrowed native CFStringRef for [KCGImagePropertyExifExposureProgram].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyExifExposureProgramRef corefoundation.CFStringRef
	// KCGImagePropertyExifExposureTime is the exposure time.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyExifExposureTime
	KCGImagePropertyExifExposureTime string
	// KCGImagePropertyExifExposureTimeRef is the borrowed native CFStringRef for [KCGImagePropertyExifExposureTime].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyExifExposureTimeRef corefoundation.CFStringRef
	// KCGImagePropertyExifFNumber is the F-number.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyExifFNumber
	KCGImagePropertyExifFNumber string
	// KCGImagePropertyExifFNumberRef is the borrowed native CFStringRef for [KCGImagePropertyExifFNumber].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyExifFNumberRef corefoundation.CFStringRef
	// KCGImagePropertyExifFileSource is the image source.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyExifFileSource
	KCGImagePropertyExifFileSource string
	// KCGImagePropertyExifFileSourceRef is the borrowed native CFStringRef for [KCGImagePropertyExifFileSource].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyExifFileSourceRef corefoundation.CFStringRef
	// KCGImagePropertyExifFlash is the flash status when the image was shot.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyExifFlash
	KCGImagePropertyExifFlash string
	// KCGImagePropertyExifFlashRef is the borrowed native CFStringRef for [KCGImagePropertyExifFlash].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyExifFlashRef corefoundation.CFStringRef
	// KCGImagePropertyExifFlashEnergy is the strobe energy when the image was captured, in beam candle power seconds.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyExifFlashEnergy
	KCGImagePropertyExifFlashEnergy string
	// KCGImagePropertyExifFlashEnergyRef is the borrowed native CFStringRef for [KCGImagePropertyExifFlashEnergy].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyExifFlashEnergyRef corefoundation.CFStringRef
	// KCGImagePropertyExifFlashPixVersion is the FlashPix version supported by an FPXR file.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyExifFlashPixVersion
	KCGImagePropertyExifFlashPixVersion string
	// KCGImagePropertyExifFlashPixVersionRef is the borrowed native CFStringRef for [KCGImagePropertyExifFlashPixVersion].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyExifFlashPixVersionRef corefoundation.CFStringRef
	// KCGImagePropertyExifFocalLenIn35mmFilm is the equivalent focal length in 35 mm film.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyExifFocalLenIn35mmFilm
	KCGImagePropertyExifFocalLenIn35mmFilm string
	// KCGImagePropertyExifFocalLenIn35mmFilmRef is the borrowed native CFStringRef for [KCGImagePropertyExifFocalLenIn35mmFilm].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyExifFocalLenIn35mmFilmRef corefoundation.CFStringRef
	// KCGImagePropertyExifFocalLength is the focal length.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyExifFocalLength
	KCGImagePropertyExifFocalLength string
	// KCGImagePropertyExifFocalLengthRef is the borrowed native CFStringRef for [KCGImagePropertyExifFocalLength].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyExifFocalLengthRef corefoundation.CFStringRef
	// KCGImagePropertyExifFocalPlaneResolutionUnit is the unit of measurement for the focal plane x and y resolutions.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyExifFocalPlaneResolutionUnit
	KCGImagePropertyExifFocalPlaneResolutionUnit string
	// KCGImagePropertyExifFocalPlaneResolutionUnitRef is the borrowed native CFStringRef for [KCGImagePropertyExifFocalPlaneResolutionUnit].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyExifFocalPlaneResolutionUnitRef corefoundation.CFStringRef
	// KCGImagePropertyExifFocalPlaneXResolution is the number of image-width pixels (x-axis) per focal plane resolution unit.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyExifFocalPlaneXResolution
	KCGImagePropertyExifFocalPlaneXResolution string
	// KCGImagePropertyExifFocalPlaneXResolutionRef is the borrowed native CFStringRef for [KCGImagePropertyExifFocalPlaneXResolution].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyExifFocalPlaneXResolutionRef corefoundation.CFStringRef
	// KCGImagePropertyExifFocalPlaneYResolution is the number of image-height pixels (y-axis) per focal plane resolution unit.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyExifFocalPlaneYResolution
	KCGImagePropertyExifFocalPlaneYResolution string
	// KCGImagePropertyExifFocalPlaneYResolutionRef is the borrowed native CFStringRef for [KCGImagePropertyExifFocalPlaneYResolution].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyExifFocalPlaneYResolutionRef corefoundation.CFStringRef
	// KCGImagePropertyExifGainControl is the gain adjustment setting.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyExifGainControl
	KCGImagePropertyExifGainControl string
	// KCGImagePropertyExifGainControlRef is the borrowed native CFStringRef for [KCGImagePropertyExifGainControl].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyExifGainControlRef corefoundation.CFStringRef
	// KCGImagePropertyExifGamma is the gamma setting.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyExifGamma
	KCGImagePropertyExifGamma string
	// KCGImagePropertyExifGammaRef is the borrowed native CFStringRef for [KCGImagePropertyExifGamma].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyExifGammaRef corefoundation.CFStringRef
	// KCGImagePropertyExifISOSpeed is the ISO speed setting used to capture the image.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyExifISOSpeed
	KCGImagePropertyExifISOSpeed string
	// KCGImagePropertyExifISOSpeedRef is the borrowed native CFStringRef for [KCGImagePropertyExifISOSpeed].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyExifISOSpeedRef corefoundation.CFStringRef
	// KCGImagePropertyExifISOSpeedLatitudeyyy is the ISO speed latitude yyy value.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyExifISOSpeedLatitudeyyy
	KCGImagePropertyExifISOSpeedLatitudeyyy string
	// KCGImagePropertyExifISOSpeedLatitudeyyyRef is the borrowed native CFStringRef for [KCGImagePropertyExifISOSpeedLatitudeyyy].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyExifISOSpeedLatitudeyyyRef corefoundation.CFStringRef
	// KCGImagePropertyExifISOSpeedLatitudezzz is the ISO speed latitude zzz value.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyExifISOSpeedLatitudezzz
	KCGImagePropertyExifISOSpeedLatitudezzz string
	// KCGImagePropertyExifISOSpeedLatitudezzzRef is the borrowed native CFStringRef for [KCGImagePropertyExifISOSpeedLatitudezzz].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyExifISOSpeedLatitudezzzRef corefoundation.CFStringRef
	// KCGImagePropertyExifISOSpeedRatings is the ISO speed ratings.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyExifISOSpeedRatings
	KCGImagePropertyExifISOSpeedRatings string
	// KCGImagePropertyExifISOSpeedRatingsRef is the borrowed native CFStringRef for [KCGImagePropertyExifISOSpeedRatings].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyExifISOSpeedRatingsRef corefoundation.CFStringRef
	// KCGImagePropertyExifImageUniqueID is the unique ID of the image.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyExifImageUniqueID
	KCGImagePropertyExifImageUniqueID string
	// KCGImagePropertyExifImageUniqueIDRef is the borrowed native CFStringRef for [KCGImagePropertyExifImageUniqueID].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyExifImageUniqueIDRef corefoundation.CFStringRef
	// KCGImagePropertyExifLensMake is a string with the name of the lens manufacturer.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyExifLensMake
	KCGImagePropertyExifLensMake string
	// KCGImagePropertyExifLensMakeRef is the borrowed native CFStringRef for [KCGImagePropertyExifLensMake].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyExifLensMakeRef corefoundation.CFStringRef
	// KCGImagePropertyExifLensModel is a string with the lens model information.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyExifLensModel
	KCGImagePropertyExifLensModel string
	// KCGImagePropertyExifLensModelRef is the borrowed native CFStringRef for [KCGImagePropertyExifLensModel].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyExifLensModelRef corefoundation.CFStringRef
	// KCGImagePropertyExifLensSerialNumber is a string with the lens’s serial number.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyExifLensSerialNumber
	KCGImagePropertyExifLensSerialNumber string
	// KCGImagePropertyExifLensSerialNumberRef is the borrowed native CFStringRef for [KCGImagePropertyExifLensSerialNumber].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyExifLensSerialNumberRef corefoundation.CFStringRef
	// KCGImagePropertyExifLensSpecification is the specification information for the camera lens.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyExifLensSpecification
	KCGImagePropertyExifLensSpecification string
	// KCGImagePropertyExifLensSpecificationRef is the borrowed native CFStringRef for [KCGImagePropertyExifLensSpecification].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyExifLensSpecificationRef corefoundation.CFStringRef
	// KCGImagePropertyExifLightSource is the light source.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyExifLightSource
	KCGImagePropertyExifLightSource string
	// KCGImagePropertyExifLightSourceRef is the borrowed native CFStringRef for [KCGImagePropertyExifLightSource].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyExifLightSourceRef corefoundation.CFStringRef
	// KCGImagePropertyExifMakerNote is information specified by the camera manufacturer.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyExifMakerNote
	KCGImagePropertyExifMakerNote string
	// KCGImagePropertyExifMakerNoteRef is the borrowed native CFStringRef for [KCGImagePropertyExifMakerNote].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyExifMakerNoteRef corefoundation.CFStringRef
	// KCGImagePropertyExifMaxApertureValue is the maximum aperture value.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyExifMaxApertureValue
	KCGImagePropertyExifMaxApertureValue string
	// KCGImagePropertyExifMaxApertureValueRef is the borrowed native CFStringRef for [KCGImagePropertyExifMaxApertureValue].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyExifMaxApertureValueRef corefoundation.CFStringRef
	// KCGImagePropertyExifMeteringMode is the metering mode.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyExifMeteringMode
	KCGImagePropertyExifMeteringMode string
	// KCGImagePropertyExifMeteringModeRef is the borrowed native CFStringRef for [KCGImagePropertyExifMeteringMode].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyExifMeteringModeRef corefoundation.CFStringRef
	// KCGImagePropertyExifOECF is the opto-electric conversion function (OECF) that defines the relationship between the optical input of the camera and the resulting image.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyExifOECF
	KCGImagePropertyExifOECF string
	// KCGImagePropertyExifOECFRef is the borrowed native CFStringRef for [KCGImagePropertyExifOECF].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyExifOECFRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyExifOffsetTime
	KCGImagePropertyExifOffsetTime string
	// KCGImagePropertyExifOffsetTimeRef is the borrowed native CFStringRef for [KCGImagePropertyExifOffsetTime].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyExifOffsetTimeRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyExifOffsetTimeDigitized
	KCGImagePropertyExifOffsetTimeDigitized string
	// KCGImagePropertyExifOffsetTimeDigitizedRef is the borrowed native CFStringRef for [KCGImagePropertyExifOffsetTimeDigitized].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyExifOffsetTimeDigitizedRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyExifOffsetTimeOriginal
	KCGImagePropertyExifOffsetTimeOriginal string
	// KCGImagePropertyExifOffsetTimeOriginalRef is the borrowed native CFStringRef for [KCGImagePropertyExifOffsetTimeOriginal].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyExifOffsetTimeOriginalRef corefoundation.CFStringRef
	// KCGImagePropertyExifPixelXDimension is the x dimension of a pixel.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyExifPixelXDimension
	KCGImagePropertyExifPixelXDimension string
	// KCGImagePropertyExifPixelXDimensionRef is the borrowed native CFStringRef for [KCGImagePropertyExifPixelXDimension].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyExifPixelXDimensionRef corefoundation.CFStringRef
	// KCGImagePropertyExifPixelYDimension is the y dimension of a pixel.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyExifPixelYDimension
	KCGImagePropertyExifPixelYDimension string
	// KCGImagePropertyExifPixelYDimensionRef is the borrowed native CFStringRef for [KCGImagePropertyExifPixelYDimension].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyExifPixelYDimensionRef corefoundation.CFStringRef
	// KCGImagePropertyExifRecommendedExposureIndex is the recommended exposure index.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyExifRecommendedExposureIndex
	KCGImagePropertyExifRecommendedExposureIndex string
	// KCGImagePropertyExifRecommendedExposureIndexRef is the borrowed native CFStringRef for [KCGImagePropertyExifRecommendedExposureIndex].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyExifRecommendedExposureIndexRef corefoundation.CFStringRef
	// KCGImagePropertyExifRelatedSoundFile is a sound file related to the image.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyExifRelatedSoundFile
	KCGImagePropertyExifRelatedSoundFile string
	// KCGImagePropertyExifRelatedSoundFileRef is the borrowed native CFStringRef for [KCGImagePropertyExifRelatedSoundFile].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyExifRelatedSoundFileRef corefoundation.CFStringRef
	// KCGImagePropertyExifSaturation is the saturation setting.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyExifSaturation
	KCGImagePropertyExifSaturation string
	// KCGImagePropertyExifSaturationRef is the borrowed native CFStringRef for [KCGImagePropertyExifSaturation].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyExifSaturationRef corefoundation.CFStringRef
	// KCGImagePropertyExifSceneCaptureType is the scene capture type; for example, standard, landscape, portrait, or night.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyExifSceneCaptureType
	KCGImagePropertyExifSceneCaptureType string
	// KCGImagePropertyExifSceneCaptureTypeRef is the borrowed native CFStringRef for [KCGImagePropertyExifSceneCaptureType].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyExifSceneCaptureTypeRef corefoundation.CFStringRef
	// KCGImagePropertyExifSceneType is the scene type.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyExifSceneType
	KCGImagePropertyExifSceneType string
	// KCGImagePropertyExifSceneTypeRef is the borrowed native CFStringRef for [KCGImagePropertyExifSceneType].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyExifSceneTypeRef corefoundation.CFStringRef
	// KCGImagePropertyExifSensingMethod is the sensor type of the camera or input device.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyExifSensingMethod
	KCGImagePropertyExifSensingMethod string
	// KCGImagePropertyExifSensingMethodRef is the borrowed native CFStringRef for [KCGImagePropertyExifSensingMethod].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyExifSensingMethodRef corefoundation.CFStringRef
	// KCGImagePropertyExifSensitivityType is the type of sensitivity data stored for the image.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyExifSensitivityType
	KCGImagePropertyExifSensitivityType string
	// KCGImagePropertyExifSensitivityTypeRef is the borrowed native CFStringRef for [KCGImagePropertyExifSensitivityType].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyExifSensitivityTypeRef corefoundation.CFStringRef
	// KCGImagePropertyExifSharpness is the sharpness setting.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyExifSharpness
	KCGImagePropertyExifSharpness string
	// KCGImagePropertyExifSharpnessRef is the borrowed native CFStringRef for [KCGImagePropertyExifSharpness].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyExifSharpnessRef corefoundation.CFStringRef
	// KCGImagePropertyExifShutterSpeedValue is the shutter speed value.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyExifShutterSpeedValue
	KCGImagePropertyExifShutterSpeedValue string
	// KCGImagePropertyExifShutterSpeedValueRef is the borrowed native CFStringRef for [KCGImagePropertyExifShutterSpeedValue].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyExifShutterSpeedValueRef corefoundation.CFStringRef
	// KCGImagePropertyExifSourceExposureTimesOfCompositeImage is the exposure times for composite images.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyExifSourceExposureTimesOfCompositeImage
	KCGImagePropertyExifSourceExposureTimesOfCompositeImage string
	// KCGImagePropertyExifSourceExposureTimesOfCompositeImageRef is the borrowed native CFStringRef for [KCGImagePropertyExifSourceExposureTimesOfCompositeImage].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyExifSourceExposureTimesOfCompositeImageRef corefoundation.CFStringRef
	// KCGImagePropertyExifSourceImageNumberOfCompositeImage is the number of images that make up a composite image.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyExifSourceImageNumberOfCompositeImage
	KCGImagePropertyExifSourceImageNumberOfCompositeImage string
	// KCGImagePropertyExifSourceImageNumberOfCompositeImageRef is the borrowed native CFStringRef for [KCGImagePropertyExifSourceImageNumberOfCompositeImage].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyExifSourceImageNumberOfCompositeImageRef corefoundation.CFStringRef
	// KCGImagePropertyExifSpatialFrequencyResponse is the spatial frequency table and spatial frequency response values in the width, height, and diagonal directions.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyExifSpatialFrequencyResponse
	KCGImagePropertyExifSpatialFrequencyResponse string
	// KCGImagePropertyExifSpatialFrequencyResponseRef is the borrowed native CFStringRef for [KCGImagePropertyExifSpatialFrequencyResponse].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyExifSpatialFrequencyResponseRef corefoundation.CFStringRef
	// KCGImagePropertyExifSpectralSensitivity is the spectral sensitivity of each channel.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyExifSpectralSensitivity
	KCGImagePropertyExifSpectralSensitivity string
	// KCGImagePropertyExifSpectralSensitivityRef is the borrowed native CFStringRef for [KCGImagePropertyExifSpectralSensitivity].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyExifSpectralSensitivityRef corefoundation.CFStringRef
	// KCGImagePropertyExifStandardOutputSensitivity is the sensitivity data for the image.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyExifStandardOutputSensitivity
	KCGImagePropertyExifStandardOutputSensitivity string
	// KCGImagePropertyExifStandardOutputSensitivityRef is the borrowed native CFStringRef for [KCGImagePropertyExifStandardOutputSensitivity].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyExifStandardOutputSensitivityRef corefoundation.CFStringRef
	// KCGImagePropertyExifSubjectArea is the subject area.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyExifSubjectArea
	KCGImagePropertyExifSubjectArea string
	// KCGImagePropertyExifSubjectAreaRef is the borrowed native CFStringRef for [KCGImagePropertyExifSubjectArea].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyExifSubjectAreaRef corefoundation.CFStringRef
	// KCGImagePropertyExifSubjectDistRange is the distance to the subject.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyExifSubjectDistRange
	KCGImagePropertyExifSubjectDistRange string
	// KCGImagePropertyExifSubjectDistRangeRef is the borrowed native CFStringRef for [KCGImagePropertyExifSubjectDistRange].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyExifSubjectDistRangeRef corefoundation.CFStringRef
	// KCGImagePropertyExifSubjectDistance is the distance to the subject, in meters.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyExifSubjectDistance
	KCGImagePropertyExifSubjectDistance string
	// KCGImagePropertyExifSubjectDistanceRef is the borrowed native CFStringRef for [KCGImagePropertyExifSubjectDistance].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyExifSubjectDistanceRef corefoundation.CFStringRef
	// KCGImagePropertyExifSubjectLocation is the location of the image’s primary subject.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyExifSubjectLocation
	KCGImagePropertyExifSubjectLocation string
	// KCGImagePropertyExifSubjectLocationRef is the borrowed native CFStringRef for [KCGImagePropertyExifSubjectLocation].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyExifSubjectLocationRef corefoundation.CFStringRef
	// KCGImagePropertyExifSubsecTime is the fraction of seconds for the date and time tag.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyExifSubsecTime
	KCGImagePropertyExifSubsecTime string
	// KCGImagePropertyExifSubsecTimeRef is the borrowed native CFStringRef for [KCGImagePropertyExifSubsecTime].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyExifSubsecTimeRef corefoundation.CFStringRef
	// KCGImagePropertyExifSubsecTimeDigitized is the fraction of seconds for the digitized date and time tag.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyExifSubsecTimeDigitized
	KCGImagePropertyExifSubsecTimeDigitized string
	// KCGImagePropertyExifSubsecTimeDigitizedRef is the borrowed native CFStringRef for [KCGImagePropertyExifSubsecTimeDigitized].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyExifSubsecTimeDigitizedRef corefoundation.CFStringRef
	// KCGImagePropertyExifSubsecTimeOrginal is the fraction of seconds for the original date and time tag.
	//
	// Deprecated: Deprecated since macOS 10.11. No longer supported
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyExifSubsecTimeOrginal
	KCGImagePropertyExifSubsecTimeOrginal string
	// KCGImagePropertyExifSubsecTimeOrginalRef is the borrowed native CFStringRef for [KCGImagePropertyExifSubsecTimeOrginal].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyExifSubsecTimeOrginalRef corefoundation.CFStringRef
	// KCGImagePropertyExifSubsecTimeOriginal is the fraction of seconds for the original date and time tag.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyExifSubsecTimeOriginal
	KCGImagePropertyExifSubsecTimeOriginal string
	// KCGImagePropertyExifSubsecTimeOriginalRef is the borrowed native CFStringRef for [KCGImagePropertyExifSubsecTimeOriginal].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyExifSubsecTimeOriginalRef corefoundation.CFStringRef
	// KCGImagePropertyExifUserComment is a user comment.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyExifUserComment
	KCGImagePropertyExifUserComment string
	// KCGImagePropertyExifUserCommentRef is the borrowed native CFStringRef for [KCGImagePropertyExifUserComment].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyExifUserCommentRef corefoundation.CFStringRef
	// KCGImagePropertyExifVersion is the EXIF version.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyExifVersion
	KCGImagePropertyExifVersion string
	// KCGImagePropertyExifVersionRef is the borrowed native CFStringRef for [KCGImagePropertyExifVersion].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyExifVersionRef corefoundation.CFStringRef
	// KCGImagePropertyExifWhiteBalance is the white balance mode.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyExifWhiteBalance
	KCGImagePropertyExifWhiteBalance string
	// KCGImagePropertyExifWhiteBalanceRef is the borrowed native CFStringRef for [KCGImagePropertyExifWhiteBalance].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyExifWhiteBalanceRef corefoundation.CFStringRef
	// KCGImagePropertyFileContentsDictionary is a dictionary of properties related to the image’s on-disk file.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyFileContentsDictionary
	KCGImagePropertyFileContentsDictionary string
	// KCGImagePropertyFileContentsDictionaryRef is the borrowed native CFStringRef for [KCGImagePropertyFileContentsDictionary].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyFileContentsDictionaryRef corefoundation.CFStringRef
	// KCGImagePropertyFileSize is the size of the image file in bytes, if known.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyFileSize
	KCGImagePropertyFileSize string
	// KCGImagePropertyFileSizeRef is the borrowed native CFStringRef for [KCGImagePropertyFileSize].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyFileSizeRef corefoundation.CFStringRef
	// KCGImagePropertyGIFCanvasPixelHeight is the height of the main image, in pixels.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyGIFCanvasPixelHeight
	KCGImagePropertyGIFCanvasPixelHeight string
	// KCGImagePropertyGIFCanvasPixelHeightRef is the borrowed native CFStringRef for [KCGImagePropertyGIFCanvasPixelHeight].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyGIFCanvasPixelHeightRef corefoundation.CFStringRef
	// KCGImagePropertyGIFCanvasPixelWidth is the width of the main image, in pixels.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyGIFCanvasPixelWidth
	KCGImagePropertyGIFCanvasPixelWidth string
	// KCGImagePropertyGIFCanvasPixelWidthRef is the borrowed native CFStringRef for [KCGImagePropertyGIFCanvasPixelWidth].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyGIFCanvasPixelWidthRef corefoundation.CFStringRef
	// KCGImagePropertyGIFDelayTime is the number of seconds to wait before displaying the next image in an animated sequence, clamped to a minimum of 100 milliseconds.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyGIFDelayTime
	KCGImagePropertyGIFDelayTime string
	// KCGImagePropertyGIFDelayTimeRef is the borrowed native CFStringRef for [KCGImagePropertyGIFDelayTime].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyGIFDelayTimeRef corefoundation.CFStringRef
	// KCGImagePropertyGIFDictionary is a dictionary of key-value pairs for an image that uses Graphics Interchange Format (GIF).
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyGIFDictionary
	KCGImagePropertyGIFDictionary string
	// KCGImagePropertyGIFDictionaryRef is the borrowed native CFStringRef for [KCGImagePropertyGIFDictionary].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyGIFDictionaryRef corefoundation.CFStringRef
	// KCGImagePropertyGIFFrameInfoArray is an array of dictionaries that contain timing information for the image sequence.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyGIFFrameInfoArray
	KCGImagePropertyGIFFrameInfoArray string
	// KCGImagePropertyGIFFrameInfoArrayRef is the borrowed native CFStringRef for [KCGImagePropertyGIFFrameInfoArray].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyGIFFrameInfoArrayRef corefoundation.CFStringRef
	// KCGImagePropertyGIFHasGlobalColorMap is a Boolean value that indicates whether the GIF has a global color map.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyGIFHasGlobalColorMap
	KCGImagePropertyGIFHasGlobalColorMap string
	// KCGImagePropertyGIFHasGlobalColorMapRef is the borrowed native CFStringRef for [KCGImagePropertyGIFHasGlobalColorMap].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyGIFHasGlobalColorMapRef corefoundation.CFStringRef
	// KCGImagePropertyGIFImageColorMap is the image color map.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyGIFImageColorMap
	KCGImagePropertyGIFImageColorMap string
	// KCGImagePropertyGIFImageColorMapRef is the borrowed native CFStringRef for [KCGImagePropertyGIFImageColorMap].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyGIFImageColorMapRef corefoundation.CFStringRef
	// KCGImagePropertyGIFLoopCount is the number of times to repeat an animated sequence.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyGIFLoopCount
	KCGImagePropertyGIFLoopCount string
	// KCGImagePropertyGIFLoopCountRef is the borrowed native CFStringRef for [KCGImagePropertyGIFLoopCount].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyGIFLoopCountRef corefoundation.CFStringRef
	// KCGImagePropertyGIFUnclampedDelayTime is the number of seconds to wait before displaying the next image in an animated sequence.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyGIFUnclampedDelayTime
	KCGImagePropertyGIFUnclampedDelayTime string
	// KCGImagePropertyGIFUnclampedDelayTimeRef is the borrowed native CFStringRef for [KCGImagePropertyGIFUnclampedDelayTime].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyGIFUnclampedDelayTimeRef corefoundation.CFStringRef
	// KCGImagePropertyGPSAltitude is the altitude.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyGPSAltitude
	KCGImagePropertyGPSAltitude string
	// KCGImagePropertyGPSAltitudeRef is the altitude point of reference.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyGPSAltitudeRef
	KCGImagePropertyGPSAltitudeRef string
	// KCGImagePropertyGPSAltitudeRefRef is the borrowed native CFStringRef for [KCGImagePropertyGPSAltitudeRef].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyGPSAltitudeRefRef corefoundation.CFStringRef
	// KCGImagePropertyGPSAreaInformation is the name of the GPS area.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyGPSAreaInformation
	KCGImagePropertyGPSAreaInformation string
	// KCGImagePropertyGPSAreaInformationRef is the borrowed native CFStringRef for [KCGImagePropertyGPSAreaInformation].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyGPSAreaInformationRef corefoundation.CFStringRef
	// KCGImagePropertyGPSDOP is the degree of precision (DOP) of the data.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyGPSDOP
	KCGImagePropertyGPSDOP string
	// KCGImagePropertyGPSDOPRef is the borrowed native CFStringRef for [KCGImagePropertyGPSDOP].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyGPSDOPRef corefoundation.CFStringRef
	// KCGImagePropertyGPSDateStamp is the date and time information relative to Coordinated Universal Time (UTC).
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyGPSDateStamp
	KCGImagePropertyGPSDateStamp string
	// KCGImagePropertyGPSDateStampRef is the borrowed native CFStringRef for [KCGImagePropertyGPSDateStamp].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyGPSDateStampRef corefoundation.CFStringRef
	// KCGImagePropertyGPSDestBearing is the bearing to the destination point.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyGPSDestBearing
	KCGImagePropertyGPSDestBearing string
	// KCGImagePropertyGPSDestBearingRef is the reference for giving the bearing to the destination point.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyGPSDestBearingRef
	KCGImagePropertyGPSDestBearingRef string
	// KCGImagePropertyGPSDestBearingRefRef is the borrowed native CFStringRef for [KCGImagePropertyGPSDestBearingRef].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyGPSDestBearingRefRef corefoundation.CFStringRef
	// KCGImagePropertyGPSDestDistance is the distance to the destination point.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyGPSDestDistance
	KCGImagePropertyGPSDestDistance string
	// KCGImagePropertyGPSDestDistanceRef is the units for expressing the distance to the destination point.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyGPSDestDistanceRef
	KCGImagePropertyGPSDestDistanceRef string
	// KCGImagePropertyGPSDestDistanceRefRef is the borrowed native CFStringRef for [KCGImagePropertyGPSDestDistanceRef].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyGPSDestDistanceRefRef corefoundation.CFStringRef
	// KCGImagePropertyGPSDestLatitude is the latitude of the destination point.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyGPSDestLatitude
	KCGImagePropertyGPSDestLatitude string
	// KCGImagePropertyGPSDestLatitudeRef is an indication of whether the latitude of the destination point is northern or southern.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyGPSDestLatitudeRef
	KCGImagePropertyGPSDestLatitudeRef string
	// KCGImagePropertyGPSDestLatitudeRefRef is the borrowed native CFStringRef for [KCGImagePropertyGPSDestLatitudeRef].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyGPSDestLatitudeRefRef corefoundation.CFStringRef
	// KCGImagePropertyGPSDestLongitude is the longitude of the destination point.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyGPSDestLongitude
	KCGImagePropertyGPSDestLongitude string
	// KCGImagePropertyGPSDestLongitudeRef is an indication of whether the longitude of the destination point is east or west.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyGPSDestLongitudeRef
	KCGImagePropertyGPSDestLongitudeRef string
	// KCGImagePropertyGPSDestLongitudeRefRef is the borrowed native CFStringRef for [KCGImagePropertyGPSDestLongitudeRef].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyGPSDestLongitudeRefRef corefoundation.CFStringRef
	// KCGImagePropertyGPSDictionary is a dictionary of key-value pairs for an image that has Global Positioning System (GPS) information.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyGPSDictionary
	KCGImagePropertyGPSDictionary string
	// KCGImagePropertyGPSDictionaryRef is the borrowed native CFStringRef for [KCGImagePropertyGPSDictionary].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyGPSDictionaryRef corefoundation.CFStringRef
	// KCGImagePropertyGPSDifferental is an indication of whether differential correction is applied to the GPS receiver.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyGPSDifferental
	KCGImagePropertyGPSDifferental string
	// KCGImagePropertyGPSDifferentalRef is the borrowed native CFStringRef for [KCGImagePropertyGPSDifferental].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyGPSDifferentalRef corefoundation.CFStringRef
	// KCGImagePropertyGPSHPositioningError is the horizontal error in the GPS position.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyGPSHPositioningError
	KCGImagePropertyGPSHPositioningError string
	// KCGImagePropertyGPSHPositioningErrorRef is the borrowed native CFStringRef for [KCGImagePropertyGPSHPositioningError].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyGPSHPositioningErrorRef corefoundation.CFStringRef
	// KCGImagePropertyGPSImgDirection is the direction of the image.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyGPSImgDirection
	KCGImagePropertyGPSImgDirection string
	// KCGImagePropertyGPSImgDirectionRef is the reference for the direction of the image.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyGPSImgDirectionRef
	KCGImagePropertyGPSImgDirectionRef string
	// KCGImagePropertyGPSImgDirectionRefRef is the borrowed native CFStringRef for [KCGImagePropertyGPSImgDirectionRef].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyGPSImgDirectionRefRef corefoundation.CFStringRef
	// KCGImagePropertyGPSLatitude is the latitude.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyGPSLatitude
	KCGImagePropertyGPSLatitude string
	// KCGImagePropertyGPSLatitudeRef is an indication of whether the latitude is north or south.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyGPSLatitudeRef
	KCGImagePropertyGPSLatitudeRef string
	// KCGImagePropertyGPSLatitudeRefRef is the borrowed native CFStringRef for [KCGImagePropertyGPSLatitudeRef].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyGPSLatitudeRefRef corefoundation.CFStringRef
	// KCGImagePropertyGPSLongitude is the longitude.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyGPSLongitude
	KCGImagePropertyGPSLongitude string
	// KCGImagePropertyGPSLongitudeRef is an indication of whether the longitude is east or west.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyGPSLongitudeRef
	KCGImagePropertyGPSLongitudeRef string
	// KCGImagePropertyGPSLongitudeRefRef is the borrowed native CFStringRef for [KCGImagePropertyGPSLongitudeRef].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyGPSLongitudeRefRef corefoundation.CFStringRef
	// KCGImagePropertyGPSMapDatum is the geodetic survey data used by the GPS receiver.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyGPSMapDatum
	KCGImagePropertyGPSMapDatum string
	// KCGImagePropertyGPSMapDatumRef is the borrowed native CFStringRef for [KCGImagePropertyGPSMapDatum].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyGPSMapDatumRef corefoundation.CFStringRef
	// KCGImagePropertyGPSMeasureMode is the measurement mode.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyGPSMeasureMode
	KCGImagePropertyGPSMeasureMode string
	// KCGImagePropertyGPSMeasureModeRef is the borrowed native CFStringRef for [KCGImagePropertyGPSMeasureMode].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyGPSMeasureModeRef corefoundation.CFStringRef
	// KCGImagePropertyGPSProcessingMethod is the name of the method used to find a location.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyGPSProcessingMethod
	KCGImagePropertyGPSProcessingMethod string
	// KCGImagePropertyGPSProcessingMethodRef is the borrowed native CFStringRef for [KCGImagePropertyGPSProcessingMethod].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyGPSProcessingMethodRef corefoundation.CFStringRef
	// KCGImagePropertyGPSSatellites is the satellites used for GPS measurements.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyGPSSatellites
	KCGImagePropertyGPSSatellites string
	// KCGImagePropertyGPSSatellitesRef is the borrowed native CFStringRef for [KCGImagePropertyGPSSatellites].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyGPSSatellitesRef corefoundation.CFStringRef
	// KCGImagePropertyGPSSpeed is the GPS receiver’s speed of movement.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyGPSSpeed
	KCGImagePropertyGPSSpeed string
	// KCGImagePropertyGPSSpeedRef is the unit for expressing the GPS receiver’s speed of movement.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyGPSSpeedRef
	KCGImagePropertyGPSSpeedRef string
	// KCGImagePropertyGPSSpeedRefRef is the borrowed native CFStringRef for [KCGImagePropertyGPSSpeedRef].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyGPSSpeedRefRef corefoundation.CFStringRef
	// KCGImagePropertyGPSStatus is the status of the GPS receiver.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyGPSStatus
	KCGImagePropertyGPSStatus string
	// KCGImagePropertyGPSStatusRef is the borrowed native CFStringRef for [KCGImagePropertyGPSStatus].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyGPSStatusRef corefoundation.CFStringRef
	// KCGImagePropertyGPSTimeStamp is the time in UTC (Coordinated Universal Time).
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyGPSTimeStamp
	KCGImagePropertyGPSTimeStamp string
	// KCGImagePropertyGPSTimeStampRef is the borrowed native CFStringRef for [KCGImagePropertyGPSTimeStamp].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyGPSTimeStampRef corefoundation.CFStringRef
	// KCGImagePropertyGPSTrack is the direction of GPS receiver’s movement.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyGPSTrack
	KCGImagePropertyGPSTrack string
	// KCGImagePropertyGPSTrackRef is the reference for the direction of GPS receiver’s movement.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyGPSTrackRef
	KCGImagePropertyGPSTrackRef string
	// KCGImagePropertyGPSTrackRefRef is the borrowed native CFStringRef for [KCGImagePropertyGPSTrackRef].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyGPSTrackRefRef corefoundation.CFStringRef
	// KCGImagePropertyGPSVersion is the GPS version information.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyGPSVersion
	KCGImagePropertyGPSVersion string
	// KCGImagePropertyGPSVersionRef is the borrowed native CFStringRef for [KCGImagePropertyGPSVersion].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyGPSVersionRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyGroupImageBaseline
	KCGImagePropertyGroupImageBaseline string
	// KCGImagePropertyGroupImageBaselineRef is the borrowed native CFStringRef for [KCGImagePropertyGroupImageBaseline].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyGroupImageBaselineRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyGroupImageDisparityAdjustment
	KCGImagePropertyGroupImageDisparityAdjustment string
	// KCGImagePropertyGroupImageDisparityAdjustmentRef is the borrowed native CFStringRef for [KCGImagePropertyGroupImageDisparityAdjustment].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyGroupImageDisparityAdjustmentRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyGroupImageIndexLeft
	KCGImagePropertyGroupImageIndexLeft string
	// KCGImagePropertyGroupImageIndexLeftRef is the borrowed native CFStringRef for [KCGImagePropertyGroupImageIndexLeft].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyGroupImageIndexLeftRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyGroupImageIndexMonoscopic
	KCGImagePropertyGroupImageIndexMonoscopic string
	// KCGImagePropertyGroupImageIndexMonoscopicRef is the borrowed native CFStringRef for [KCGImagePropertyGroupImageIndexMonoscopic].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyGroupImageIndexMonoscopicRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyGroupImageIndexRight
	KCGImagePropertyGroupImageIndexRight string
	// KCGImagePropertyGroupImageIndexRightRef is the borrowed native CFStringRef for [KCGImagePropertyGroupImageIndexRight].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyGroupImageIndexRightRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyGroupImageIsAlternateImage
	KCGImagePropertyGroupImageIsAlternateImage string
	// KCGImagePropertyGroupImageIsAlternateImageRef is the borrowed native CFStringRef for [KCGImagePropertyGroupImageIsAlternateImage].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyGroupImageIsAlternateImageRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyGroupImageIsLeftImage
	KCGImagePropertyGroupImageIsLeftImage string
	// KCGImagePropertyGroupImageIsLeftImageRef is the borrowed native CFStringRef for [KCGImagePropertyGroupImageIsLeftImage].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyGroupImageIsLeftImageRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyGroupImageIsMonoscopicImage
	KCGImagePropertyGroupImageIsMonoscopicImage string
	// KCGImagePropertyGroupImageIsMonoscopicImageRef is the borrowed native CFStringRef for [KCGImagePropertyGroupImageIsMonoscopicImage].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyGroupImageIsMonoscopicImageRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyGroupImageIsRightImage
	KCGImagePropertyGroupImageIsRightImage string
	// KCGImagePropertyGroupImageIsRightImageRef is the borrowed native CFStringRef for [KCGImagePropertyGroupImageIsRightImage].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyGroupImageIsRightImageRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyGroupImageStereoAggressors
	KCGImagePropertyGroupImageStereoAggressors string
	// KCGImagePropertyGroupImageStereoAggressorsRef is the borrowed native CFStringRef for [KCGImagePropertyGroupImageStereoAggressors].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyGroupImageStereoAggressorsRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyGroupImagesAlternate
	KCGImagePropertyGroupImagesAlternate string
	// KCGImagePropertyGroupImagesAlternateRef is the borrowed native CFStringRef for [KCGImagePropertyGroupImagesAlternate].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyGroupImagesAlternateRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyGroupIndex
	KCGImagePropertyGroupIndex string
	// KCGImagePropertyGroupIndexRef is the borrowed native CFStringRef for [KCGImagePropertyGroupIndex].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyGroupIndexRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyGroupMonoscopicImageLocation
	KCGImagePropertyGroupMonoscopicImageLocation string
	// KCGImagePropertyGroupMonoscopicImageLocationRef is the borrowed native CFStringRef for [KCGImagePropertyGroupMonoscopicImageLocation].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyGroupMonoscopicImageLocationRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyGroupType
	KCGImagePropertyGroupType string
	// KCGImagePropertyGroupTypeRef is the borrowed native CFStringRef for [KCGImagePropertyGroupType].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyGroupTypeRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyGroupTypeAlternate
	KCGImagePropertyGroupTypeAlternate string
	// KCGImagePropertyGroupTypeAlternateRef is the borrowed native CFStringRef for [KCGImagePropertyGroupTypeAlternate].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyGroupTypeAlternateRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyGroupTypeStereoPair
	KCGImagePropertyGroupTypeStereoPair string
	// KCGImagePropertyGroupTypeStereoPairRef is the borrowed native CFStringRef for [KCGImagePropertyGroupTypeStereoPair].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyGroupTypeStereoPairRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyGroups
	KCGImagePropertyGroups string
	// KCGImagePropertyGroupsRef is the borrowed native CFStringRef for [KCGImagePropertyGroups].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyGroupsRef corefoundation.CFStringRef
	// KCGImagePropertyHEICSCanvasPixelHeight is the height of the main image, in pixels.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyHEICSCanvasPixelHeight
	KCGImagePropertyHEICSCanvasPixelHeight string
	// KCGImagePropertyHEICSCanvasPixelHeightRef is the borrowed native CFStringRef for [KCGImagePropertyHEICSCanvasPixelHeight].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyHEICSCanvasPixelHeightRef corefoundation.CFStringRef
	// KCGImagePropertyHEICSCanvasPixelWidth is the width of the main image, in pixels.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyHEICSCanvasPixelWidth
	KCGImagePropertyHEICSCanvasPixelWidth string
	// KCGImagePropertyHEICSCanvasPixelWidthRef is the borrowed native CFStringRef for [KCGImagePropertyHEICSCanvasPixelWidth].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyHEICSCanvasPixelWidthRef corefoundation.CFStringRef
	// KCGImagePropertyHEICSDelayTime is the number of seconds to wait before displaying the next image in the sequence, clamped to a minimum of `0.1` seconds.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyHEICSDelayTime
	KCGImagePropertyHEICSDelayTime string
	// KCGImagePropertyHEICSDelayTimeRef is the borrowed native CFStringRef for [KCGImagePropertyHEICSDelayTime].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyHEICSDelayTimeRef corefoundation.CFStringRef
	// KCGImagePropertyHEICSDictionary is a dictionary of properties related to an HEIC container.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyHEICSDictionary
	KCGImagePropertyHEICSDictionary string
	// KCGImagePropertyHEICSDictionaryRef is the borrowed native CFStringRef for [KCGImagePropertyHEICSDictionary].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyHEICSDictionaryRef corefoundation.CFStringRef
	// KCGImagePropertyHEICSFrameInfoArray is an array of dictionaries that contain timing information for the image sequence.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyHEICSFrameInfoArray
	KCGImagePropertyHEICSFrameInfoArray string
	// KCGImagePropertyHEICSFrameInfoArrayRef is the borrowed native CFStringRef for [KCGImagePropertyHEICSFrameInfoArray].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyHEICSFrameInfoArrayRef corefoundation.CFStringRef
	// KCGImagePropertyHEICSLoopCount is the number of times to play the sequence.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyHEICSLoopCount
	KCGImagePropertyHEICSLoopCount string
	// KCGImagePropertyHEICSLoopCountRef is the borrowed native CFStringRef for [KCGImagePropertyHEICSLoopCount].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyHEICSLoopCountRef corefoundation.CFStringRef
	// KCGImagePropertyHEICSUnclampedDelayTime is the unclamped number of seconds to wait before displaying the next image in the sequence.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyHEICSUnclampedDelayTime
	KCGImagePropertyHEICSUnclampedDelayTime string
	// KCGImagePropertyHEICSUnclampedDelayTimeRef is the borrowed native CFStringRef for [KCGImagePropertyHEICSUnclampedDelayTime].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyHEICSUnclampedDelayTimeRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyHEIFDictionary
	KCGImagePropertyHEIFDictionary string
	// KCGImagePropertyHEIFDictionaryRef is the borrowed native CFStringRef for [KCGImagePropertyHEIFDictionary].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyHEIFDictionaryRef corefoundation.CFStringRef
	// KCGImagePropertyHasAlpha is a Boolean value that indicates whether the image has an alpha channel.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyHasAlpha
	KCGImagePropertyHasAlpha string
	// KCGImagePropertyHasAlphaRef is the borrowed native CFStringRef for [KCGImagePropertyHasAlpha].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyHasAlphaRef corefoundation.CFStringRef
	// KCGImagePropertyHeight is the height of the image, in the image’s coordinate space.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyHeight
	KCGImagePropertyHeight string
	// KCGImagePropertyHeightRef is the borrowed native CFStringRef for [KCGImagePropertyHeight].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyHeightRef corefoundation.CFStringRef
	// KCGImagePropertyIPTCActionAdvised is the advised action.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCActionAdvised
	KCGImagePropertyIPTCActionAdvised string
	// KCGImagePropertyIPTCActionAdvisedRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCActionAdvised].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCActionAdvisedRef corefoundation.CFStringRef
	// KCGImagePropertyIPTCByline is the name of the person who created the image.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCByline
	KCGImagePropertyIPTCByline string
	// KCGImagePropertyIPTCBylineRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCByline].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCBylineRef corefoundation.CFStringRef
	// KCGImagePropertyIPTCBylineTitle is the title of the person who created the image.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCBylineTitle
	KCGImagePropertyIPTCBylineTitle string
	// KCGImagePropertyIPTCBylineTitleRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCBylineTitle].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCBylineTitleRef corefoundation.CFStringRef
	// KCGImagePropertyIPTCCaptionAbstract is the description of the image.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCCaptionAbstract
	KCGImagePropertyIPTCCaptionAbstract string
	// KCGImagePropertyIPTCCaptionAbstractRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCCaptionAbstract].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCCaptionAbstractRef corefoundation.CFStringRef
	// KCGImagePropertyIPTCCategory is the category.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCCategory
	KCGImagePropertyIPTCCategory string
	// KCGImagePropertyIPTCCategoryRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCCategory].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCCategoryRef corefoundation.CFStringRef
	// KCGImagePropertyIPTCCity is the city where the image was created.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCCity
	KCGImagePropertyIPTCCity string
	// KCGImagePropertyIPTCCityRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCCity].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCCityRef corefoundation.CFStringRef
	// KCGImagePropertyIPTCContact is the contact information for getting details about the image.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCContact
	KCGImagePropertyIPTCContact string
	// KCGImagePropertyIPTCContactRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCContact].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCContactRef corefoundation.CFStringRef
	// KCGImagePropertyIPTCContactInfoAddress is the address portion of the contact information.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCContactInfoAddress
	KCGImagePropertyIPTCContactInfoAddress string
	// KCGImagePropertyIPTCContactInfoAddressRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCContactInfoAddress].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCContactInfoAddressRef corefoundation.CFStringRef
	// KCGImagePropertyIPTCContactInfoCity is the city portion of the contact information.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCContactInfoCity
	KCGImagePropertyIPTCContactInfoCity string
	// KCGImagePropertyIPTCContactInfoCityRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCContactInfoCity].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCContactInfoCityRef corefoundation.CFStringRef
	// KCGImagePropertyIPTCContactInfoCountry is the country or region portion of the contact information.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCContactInfoCountry
	KCGImagePropertyIPTCContactInfoCountry string
	// KCGImagePropertyIPTCContactInfoCountryRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCContactInfoCountry].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCContactInfoCountryRef corefoundation.CFStringRef
	// KCGImagePropertyIPTCContactInfoEmails is email addresses for the contact.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCContactInfoEmails
	KCGImagePropertyIPTCContactInfoEmails string
	// KCGImagePropertyIPTCContactInfoEmailsRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCContactInfoEmails].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCContactInfoEmailsRef corefoundation.CFStringRef
	// KCGImagePropertyIPTCContactInfoPhones is phone numbers for the contact.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCContactInfoPhones
	KCGImagePropertyIPTCContactInfoPhones string
	// KCGImagePropertyIPTCContactInfoPhonesRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCContactInfoPhones].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCContactInfoPhonesRef corefoundation.CFStringRef
	// KCGImagePropertyIPTCContactInfoPostalCode is the postal code portion of the contact.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCContactInfoPostalCode
	KCGImagePropertyIPTCContactInfoPostalCode string
	// KCGImagePropertyIPTCContactInfoPostalCodeRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCContactInfoPostalCode].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCContactInfoPostalCodeRef corefoundation.CFStringRef
	// KCGImagePropertyIPTCContactInfoStateProvince is the state or province of the contact.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCContactInfoStateProvince
	KCGImagePropertyIPTCContactInfoStateProvince string
	// KCGImagePropertyIPTCContactInfoStateProvinceRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCContactInfoStateProvince].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCContactInfoStateProvinceRef corefoundation.CFStringRef
	// KCGImagePropertyIPTCContactInfoWebURLs is web addresses for the contact.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCContactInfoWebURLs
	KCGImagePropertyIPTCContactInfoWebURLs string
	// KCGImagePropertyIPTCContactInfoWebURLsRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCContactInfoWebURLs].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCContactInfoWebURLsRef corefoundation.CFStringRef
	// KCGImagePropertyIPTCContentLocationCode is the content location code.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCContentLocationCode
	KCGImagePropertyIPTCContentLocationCode string
	// KCGImagePropertyIPTCContentLocationCodeRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCContentLocationCode].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCContentLocationCodeRef corefoundation.CFStringRef
	// KCGImagePropertyIPTCContentLocationName is the content location name.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCContentLocationName
	KCGImagePropertyIPTCContentLocationName string
	// KCGImagePropertyIPTCContentLocationNameRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCContentLocationName].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCContentLocationNameRef corefoundation.CFStringRef
	// KCGImagePropertyIPTCCopyrightNotice is the copyright notice.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCCopyrightNotice
	KCGImagePropertyIPTCCopyrightNotice string
	// KCGImagePropertyIPTCCopyrightNoticeRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCCopyrightNotice].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCCopyrightNoticeRef corefoundation.CFStringRef
	// KCGImagePropertyIPTCCountryPrimaryLocationCode is the primary country code, a three-letter code defined by ISO 3166-1.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCCountryPrimaryLocationCode
	KCGImagePropertyIPTCCountryPrimaryLocationCode string
	// KCGImagePropertyIPTCCountryPrimaryLocationCodeRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCCountryPrimaryLocationCode].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCCountryPrimaryLocationCodeRef corefoundation.CFStringRef
	// KCGImagePropertyIPTCCountryPrimaryLocationName is the primary country name.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCCountryPrimaryLocationName
	KCGImagePropertyIPTCCountryPrimaryLocationName string
	// KCGImagePropertyIPTCCountryPrimaryLocationNameRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCCountryPrimaryLocationName].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCCountryPrimaryLocationNameRef corefoundation.CFStringRef
	// KCGImagePropertyIPTCCreatorContactInfo is the creator’s contact info.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCCreatorContactInfo
	KCGImagePropertyIPTCCreatorContactInfo string
	// KCGImagePropertyIPTCCreatorContactInfoRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCCreatorContactInfo].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCCreatorContactInfoRef corefoundation.CFStringRef
	// KCGImagePropertyIPTCCredit is the name of the service that provided the image.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCCredit
	KCGImagePropertyIPTCCredit string
	// KCGImagePropertyIPTCCreditRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCCredit].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCCreditRef corefoundation.CFStringRef
	// KCGImagePropertyIPTCDateCreated is the creation date.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCDateCreated
	KCGImagePropertyIPTCDateCreated string
	// KCGImagePropertyIPTCDateCreatedRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCDateCreated].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCDateCreatedRef corefoundation.CFStringRef
	// KCGImagePropertyIPTCDictionary is a dictionary of key-value pairs for an image that uses International Press Telecommunications Council (IPTC) metadata.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCDictionary
	KCGImagePropertyIPTCDictionary string
	// KCGImagePropertyIPTCDictionaryRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCDictionary].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCDictionaryRef corefoundation.CFStringRef
	// KCGImagePropertyIPTCDigitalCreationDate is the digital creation date.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCDigitalCreationDate
	KCGImagePropertyIPTCDigitalCreationDate string
	// KCGImagePropertyIPTCDigitalCreationDateRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCDigitalCreationDate].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCDigitalCreationDateRef corefoundation.CFStringRef
	// KCGImagePropertyIPTCDigitalCreationTime is the digital creation time.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCDigitalCreationTime
	KCGImagePropertyIPTCDigitalCreationTime string
	// KCGImagePropertyIPTCDigitalCreationTimeRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCDigitalCreationTime].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCDigitalCreationTimeRef corefoundation.CFStringRef
	// KCGImagePropertyIPTCEditStatus is the edit status.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCEditStatus
	KCGImagePropertyIPTCEditStatus string
	// KCGImagePropertyIPTCEditStatusRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCEditStatus].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCEditStatusRef corefoundation.CFStringRef
	// KCGImagePropertyIPTCEditorialUpdate is an editorial update.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCEditorialUpdate
	KCGImagePropertyIPTCEditorialUpdate string
	// KCGImagePropertyIPTCEditorialUpdateRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCEditorialUpdate].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCEditorialUpdateRef corefoundation.CFStringRef
	// KCGImagePropertyIPTCExpirationDate is the latest date you can use the image, in the form CCYYMMDD.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExpirationDate
	KCGImagePropertyIPTCExpirationDate string
	// KCGImagePropertyIPTCExpirationDateRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExpirationDate].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExpirationDateRef corefoundation.CFStringRef
	// KCGImagePropertyIPTCExpirationTime is the latest time on the expiration date you can use the image, in the form HHMMSS.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExpirationTime
	KCGImagePropertyIPTCExpirationTime string
	// KCGImagePropertyIPTCExpirationTimeRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExpirationTime].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExpirationTimeRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtAboutCvTerm
	KCGImagePropertyIPTCExtAboutCvTerm string
	// KCGImagePropertyIPTCExtAboutCvTermRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtAboutCvTerm].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtAboutCvTermRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtAboutCvTermCvId
	KCGImagePropertyIPTCExtAboutCvTermCvId string
	// KCGImagePropertyIPTCExtAboutCvTermCvIdRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtAboutCvTermCvId].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtAboutCvTermCvIdRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtAboutCvTermId
	KCGImagePropertyIPTCExtAboutCvTermId string
	// KCGImagePropertyIPTCExtAboutCvTermIdRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtAboutCvTermId].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtAboutCvTermIdRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtAboutCvTermName
	KCGImagePropertyIPTCExtAboutCvTermName string
	// KCGImagePropertyIPTCExtAboutCvTermNameRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtAboutCvTermName].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtAboutCvTermNameRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtAboutCvTermRefinedAbout
	KCGImagePropertyIPTCExtAboutCvTermRefinedAbout string
	// KCGImagePropertyIPTCExtAboutCvTermRefinedAboutRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtAboutCvTermRefinedAbout].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtAboutCvTermRefinedAboutRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtAddlModelInfo
	KCGImagePropertyIPTCExtAddlModelInfo string
	// KCGImagePropertyIPTCExtAddlModelInfoRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtAddlModelInfo].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtAddlModelInfoRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtArtworkCircaDateCreated
	KCGImagePropertyIPTCExtArtworkCircaDateCreated string
	// KCGImagePropertyIPTCExtArtworkCircaDateCreatedRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtArtworkCircaDateCreated].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtArtworkCircaDateCreatedRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtArtworkContentDescription
	KCGImagePropertyIPTCExtArtworkContentDescription string
	// KCGImagePropertyIPTCExtArtworkContentDescriptionRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtArtworkContentDescription].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtArtworkContentDescriptionRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtArtworkContributionDescription
	KCGImagePropertyIPTCExtArtworkContributionDescription string
	// KCGImagePropertyIPTCExtArtworkContributionDescriptionRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtArtworkContributionDescription].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtArtworkContributionDescriptionRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtArtworkCopyrightNotice
	KCGImagePropertyIPTCExtArtworkCopyrightNotice string
	// KCGImagePropertyIPTCExtArtworkCopyrightNoticeRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtArtworkCopyrightNotice].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtArtworkCopyrightNoticeRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtArtworkCopyrightOwnerID
	KCGImagePropertyIPTCExtArtworkCopyrightOwnerID string
	// KCGImagePropertyIPTCExtArtworkCopyrightOwnerIDRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtArtworkCopyrightOwnerID].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtArtworkCopyrightOwnerIDRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtArtworkCopyrightOwnerName
	KCGImagePropertyIPTCExtArtworkCopyrightOwnerName string
	// KCGImagePropertyIPTCExtArtworkCopyrightOwnerNameRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtArtworkCopyrightOwnerName].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtArtworkCopyrightOwnerNameRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtArtworkCreator
	KCGImagePropertyIPTCExtArtworkCreator string
	// KCGImagePropertyIPTCExtArtworkCreatorRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtArtworkCreator].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtArtworkCreatorRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtArtworkCreatorID
	KCGImagePropertyIPTCExtArtworkCreatorID string
	// KCGImagePropertyIPTCExtArtworkCreatorIDRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtArtworkCreatorID].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtArtworkCreatorIDRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtArtworkDateCreated
	KCGImagePropertyIPTCExtArtworkDateCreated string
	// KCGImagePropertyIPTCExtArtworkDateCreatedRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtArtworkDateCreated].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtArtworkDateCreatedRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtArtworkLicensorID
	KCGImagePropertyIPTCExtArtworkLicensorID string
	// KCGImagePropertyIPTCExtArtworkLicensorIDRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtArtworkLicensorID].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtArtworkLicensorIDRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtArtworkLicensorName
	KCGImagePropertyIPTCExtArtworkLicensorName string
	// KCGImagePropertyIPTCExtArtworkLicensorNameRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtArtworkLicensorName].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtArtworkLicensorNameRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtArtworkOrObject
	KCGImagePropertyIPTCExtArtworkOrObject string
	// KCGImagePropertyIPTCExtArtworkOrObjectRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtArtworkOrObject].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtArtworkOrObjectRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtArtworkPhysicalDescription
	KCGImagePropertyIPTCExtArtworkPhysicalDescription string
	// KCGImagePropertyIPTCExtArtworkPhysicalDescriptionRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtArtworkPhysicalDescription].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtArtworkPhysicalDescriptionRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtArtworkSource
	KCGImagePropertyIPTCExtArtworkSource string
	// KCGImagePropertyIPTCExtArtworkSourceRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtArtworkSource].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtArtworkSourceRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtArtworkSourceInvURL
	KCGImagePropertyIPTCExtArtworkSourceInvURL string
	// KCGImagePropertyIPTCExtArtworkSourceInvURLRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtArtworkSourceInvURL].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtArtworkSourceInvURLRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtArtworkSourceInventoryNo
	KCGImagePropertyIPTCExtArtworkSourceInventoryNo string
	// KCGImagePropertyIPTCExtArtworkSourceInventoryNoRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtArtworkSourceInventoryNo].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtArtworkSourceInventoryNoRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtArtworkStylePeriod
	KCGImagePropertyIPTCExtArtworkStylePeriod string
	// KCGImagePropertyIPTCExtArtworkStylePeriodRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtArtworkStylePeriod].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtArtworkStylePeriodRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtArtworkTitle
	KCGImagePropertyIPTCExtArtworkTitle string
	// KCGImagePropertyIPTCExtArtworkTitleRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtArtworkTitle].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtArtworkTitleRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtAudioBitrate
	KCGImagePropertyIPTCExtAudioBitrate string
	// KCGImagePropertyIPTCExtAudioBitrateRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtAudioBitrate].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtAudioBitrateRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtAudioBitrateMode
	KCGImagePropertyIPTCExtAudioBitrateMode string
	// KCGImagePropertyIPTCExtAudioBitrateModeRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtAudioBitrateMode].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtAudioBitrateModeRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtAudioChannelCount
	KCGImagePropertyIPTCExtAudioChannelCount string
	// KCGImagePropertyIPTCExtAudioChannelCountRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtAudioChannelCount].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtAudioChannelCountRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtCircaDateCreated
	KCGImagePropertyIPTCExtCircaDateCreated string
	// KCGImagePropertyIPTCExtCircaDateCreatedRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtCircaDateCreated].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtCircaDateCreatedRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtContainerFormat
	KCGImagePropertyIPTCExtContainerFormat string
	// KCGImagePropertyIPTCExtContainerFormatRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtContainerFormat].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtContainerFormatRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtContainerFormatIdentifier
	KCGImagePropertyIPTCExtContainerFormatIdentifier string
	// KCGImagePropertyIPTCExtContainerFormatIdentifierRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtContainerFormatIdentifier].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtContainerFormatIdentifierRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtContainerFormatName
	KCGImagePropertyIPTCExtContainerFormatName string
	// KCGImagePropertyIPTCExtContainerFormatNameRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtContainerFormatName].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtContainerFormatNameRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtContributor
	KCGImagePropertyIPTCExtContributor string
	// KCGImagePropertyIPTCExtContributorRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtContributor].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtContributorRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtContributorIdentifier
	KCGImagePropertyIPTCExtContributorIdentifier string
	// KCGImagePropertyIPTCExtContributorIdentifierRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtContributorIdentifier].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtContributorIdentifierRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtContributorName
	KCGImagePropertyIPTCExtContributorName string
	// KCGImagePropertyIPTCExtContributorNameRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtContributorName].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtContributorNameRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtContributorRole
	KCGImagePropertyIPTCExtContributorRole string
	// KCGImagePropertyIPTCExtContributorRoleRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtContributorRole].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtContributorRoleRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtControlledVocabularyTerm
	KCGImagePropertyIPTCExtControlledVocabularyTerm string
	// KCGImagePropertyIPTCExtControlledVocabularyTermRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtControlledVocabularyTerm].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtControlledVocabularyTermRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtCopyrightYear
	KCGImagePropertyIPTCExtCopyrightYear string
	// KCGImagePropertyIPTCExtCopyrightYearRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtCopyrightYear].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtCopyrightYearRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtCreator
	KCGImagePropertyIPTCExtCreator string
	// KCGImagePropertyIPTCExtCreatorRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtCreator].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtCreatorRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtCreatorIdentifier
	KCGImagePropertyIPTCExtCreatorIdentifier string
	// KCGImagePropertyIPTCExtCreatorIdentifierRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtCreatorIdentifier].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtCreatorIdentifierRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtCreatorName
	KCGImagePropertyIPTCExtCreatorName string
	// KCGImagePropertyIPTCExtCreatorNameRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtCreatorName].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtCreatorNameRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtCreatorRole
	KCGImagePropertyIPTCExtCreatorRole string
	// KCGImagePropertyIPTCExtCreatorRoleRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtCreatorRole].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtCreatorRoleRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtDataOnScreen
	KCGImagePropertyIPTCExtDataOnScreen string
	// KCGImagePropertyIPTCExtDataOnScreenRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtDataOnScreen].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtDataOnScreenRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtDataOnScreenRegion
	KCGImagePropertyIPTCExtDataOnScreenRegion string
	// KCGImagePropertyIPTCExtDataOnScreenRegionRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtDataOnScreenRegion].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtDataOnScreenRegionRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtDataOnScreenRegionD
	KCGImagePropertyIPTCExtDataOnScreenRegionD string
	// KCGImagePropertyIPTCExtDataOnScreenRegionDRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtDataOnScreenRegionD].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtDataOnScreenRegionDRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtDataOnScreenRegionH
	KCGImagePropertyIPTCExtDataOnScreenRegionH string
	// KCGImagePropertyIPTCExtDataOnScreenRegionHRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtDataOnScreenRegionH].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtDataOnScreenRegionHRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtDataOnScreenRegionText
	KCGImagePropertyIPTCExtDataOnScreenRegionText string
	// KCGImagePropertyIPTCExtDataOnScreenRegionTextRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtDataOnScreenRegionText].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtDataOnScreenRegionTextRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtDataOnScreenRegionUnit
	KCGImagePropertyIPTCExtDataOnScreenRegionUnit string
	// KCGImagePropertyIPTCExtDataOnScreenRegionUnitRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtDataOnScreenRegionUnit].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtDataOnScreenRegionUnitRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtDataOnScreenRegionW
	KCGImagePropertyIPTCExtDataOnScreenRegionW string
	// KCGImagePropertyIPTCExtDataOnScreenRegionWRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtDataOnScreenRegionW].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtDataOnScreenRegionWRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtDataOnScreenRegionX
	KCGImagePropertyIPTCExtDataOnScreenRegionX string
	// KCGImagePropertyIPTCExtDataOnScreenRegionXRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtDataOnScreenRegionX].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtDataOnScreenRegionXRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtDataOnScreenRegionY
	KCGImagePropertyIPTCExtDataOnScreenRegionY string
	// KCGImagePropertyIPTCExtDataOnScreenRegionYRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtDataOnScreenRegionY].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtDataOnScreenRegionYRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtDigitalImageGUID
	KCGImagePropertyIPTCExtDigitalImageGUID string
	// KCGImagePropertyIPTCExtDigitalImageGUIDRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtDigitalImageGUID].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtDigitalImageGUIDRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtDigitalSourceFileType
	KCGImagePropertyIPTCExtDigitalSourceFileType string
	// KCGImagePropertyIPTCExtDigitalSourceFileTypeRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtDigitalSourceFileType].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtDigitalSourceFileTypeRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtDigitalSourceType
	KCGImagePropertyIPTCExtDigitalSourceType string
	// KCGImagePropertyIPTCExtDigitalSourceTypeRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtDigitalSourceType].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtDigitalSourceTypeRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtDopesheet
	KCGImagePropertyIPTCExtDopesheet string
	// KCGImagePropertyIPTCExtDopesheetRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtDopesheet].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtDopesheetRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtDopesheetLink
	KCGImagePropertyIPTCExtDopesheetLink string
	// KCGImagePropertyIPTCExtDopesheetLinkRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtDopesheetLink].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtDopesheetLinkRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtDopesheetLinkLink
	KCGImagePropertyIPTCExtDopesheetLinkLink string
	// KCGImagePropertyIPTCExtDopesheetLinkLinkRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtDopesheetLinkLink].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtDopesheetLinkLinkRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtDopesheetLinkLinkQualifier
	KCGImagePropertyIPTCExtDopesheetLinkLinkQualifier string
	// KCGImagePropertyIPTCExtDopesheetLinkLinkQualifierRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtDopesheetLinkLinkQualifier].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtDopesheetLinkLinkQualifierRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtEmbdEncRightsExpr
	KCGImagePropertyIPTCExtEmbdEncRightsExpr string
	// KCGImagePropertyIPTCExtEmbdEncRightsExprRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtEmbdEncRightsExpr].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtEmbdEncRightsExprRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtEmbeddedEncodedRightsExpr
	KCGImagePropertyIPTCExtEmbeddedEncodedRightsExpr string
	// KCGImagePropertyIPTCExtEmbeddedEncodedRightsExprRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtEmbeddedEncodedRightsExpr].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtEmbeddedEncodedRightsExprRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtEmbeddedEncodedRightsExprLangID
	KCGImagePropertyIPTCExtEmbeddedEncodedRightsExprLangID string
	// KCGImagePropertyIPTCExtEmbeddedEncodedRightsExprLangIDRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtEmbeddedEncodedRightsExprLangID].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtEmbeddedEncodedRightsExprLangIDRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtEmbeddedEncodedRightsExprType
	KCGImagePropertyIPTCExtEmbeddedEncodedRightsExprType string
	// KCGImagePropertyIPTCExtEmbeddedEncodedRightsExprTypeRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtEmbeddedEncodedRightsExprType].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtEmbeddedEncodedRightsExprTypeRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtEpisode
	KCGImagePropertyIPTCExtEpisode string
	// KCGImagePropertyIPTCExtEpisodeRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtEpisode].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtEpisodeRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtEpisodeIdentifier
	KCGImagePropertyIPTCExtEpisodeIdentifier string
	// KCGImagePropertyIPTCExtEpisodeIdentifierRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtEpisodeIdentifier].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtEpisodeIdentifierRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtEpisodeName
	KCGImagePropertyIPTCExtEpisodeName string
	// KCGImagePropertyIPTCExtEpisodeNameRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtEpisodeName].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtEpisodeNameRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtEpisodeNumber
	KCGImagePropertyIPTCExtEpisodeNumber string
	// KCGImagePropertyIPTCExtEpisodeNumberRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtEpisodeNumber].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtEpisodeNumberRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtEvent
	KCGImagePropertyIPTCExtEvent string
	// KCGImagePropertyIPTCExtEventRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtEvent].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtEventRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtExternalMetadataLink
	KCGImagePropertyIPTCExtExternalMetadataLink string
	// KCGImagePropertyIPTCExtExternalMetadataLinkRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtExternalMetadataLink].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtExternalMetadataLinkRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtFeedIdentifier
	KCGImagePropertyIPTCExtFeedIdentifier string
	// KCGImagePropertyIPTCExtFeedIdentifierRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtFeedIdentifier].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtFeedIdentifierRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtGenre
	KCGImagePropertyIPTCExtGenre string
	// KCGImagePropertyIPTCExtGenreRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtGenre].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtGenreRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtGenreCvId
	KCGImagePropertyIPTCExtGenreCvId string
	// KCGImagePropertyIPTCExtGenreCvIdRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtGenreCvId].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtGenreCvIdRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtGenreCvTermId
	KCGImagePropertyIPTCExtGenreCvTermId string
	// KCGImagePropertyIPTCExtGenreCvTermIdRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtGenreCvTermId].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtGenreCvTermIdRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtGenreCvTermName
	KCGImagePropertyIPTCExtGenreCvTermName string
	// KCGImagePropertyIPTCExtGenreCvTermNameRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtGenreCvTermName].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtGenreCvTermNameRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtGenreCvTermRefinedAbout
	KCGImagePropertyIPTCExtGenreCvTermRefinedAbout string
	// KCGImagePropertyIPTCExtGenreCvTermRefinedAboutRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtGenreCvTermRefinedAbout].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtGenreCvTermRefinedAboutRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtHeadline
	KCGImagePropertyIPTCExtHeadline string
	// KCGImagePropertyIPTCExtHeadlineRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtHeadline].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtHeadlineRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtIPTCLastEdited
	KCGImagePropertyIPTCExtIPTCLastEdited string
	// KCGImagePropertyIPTCExtIPTCLastEditedRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtIPTCLastEdited].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtIPTCLastEditedRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtLinkedEncRightsExpr
	KCGImagePropertyIPTCExtLinkedEncRightsExpr string
	// KCGImagePropertyIPTCExtLinkedEncRightsExprRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtLinkedEncRightsExpr].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtLinkedEncRightsExprRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtLinkedEncodedRightsExpr
	KCGImagePropertyIPTCExtLinkedEncodedRightsExpr string
	// KCGImagePropertyIPTCExtLinkedEncodedRightsExprRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtLinkedEncodedRightsExpr].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtLinkedEncodedRightsExprRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtLinkedEncodedRightsExprLangID
	KCGImagePropertyIPTCExtLinkedEncodedRightsExprLangID string
	// KCGImagePropertyIPTCExtLinkedEncodedRightsExprLangIDRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtLinkedEncodedRightsExprLangID].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtLinkedEncodedRightsExprLangIDRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtLinkedEncodedRightsExprType
	KCGImagePropertyIPTCExtLinkedEncodedRightsExprType string
	// KCGImagePropertyIPTCExtLinkedEncodedRightsExprTypeRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtLinkedEncodedRightsExprType].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtLinkedEncodedRightsExprTypeRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtLocationCity
	KCGImagePropertyIPTCExtLocationCity string
	// KCGImagePropertyIPTCExtLocationCityRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtLocationCity].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtLocationCityRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtLocationCountryCode
	KCGImagePropertyIPTCExtLocationCountryCode string
	// KCGImagePropertyIPTCExtLocationCountryCodeRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtLocationCountryCode].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtLocationCountryCodeRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtLocationCountryName
	KCGImagePropertyIPTCExtLocationCountryName string
	// KCGImagePropertyIPTCExtLocationCountryNameRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtLocationCountryName].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtLocationCountryNameRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtLocationCreated
	KCGImagePropertyIPTCExtLocationCreated string
	// KCGImagePropertyIPTCExtLocationCreatedRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtLocationCreated].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtLocationCreatedRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtLocationGPSAltitude
	KCGImagePropertyIPTCExtLocationGPSAltitude string
	// KCGImagePropertyIPTCExtLocationGPSAltitudeRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtLocationGPSAltitude].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtLocationGPSAltitudeRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtLocationGPSLatitude
	KCGImagePropertyIPTCExtLocationGPSLatitude string
	// KCGImagePropertyIPTCExtLocationGPSLatitudeRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtLocationGPSLatitude].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtLocationGPSLatitudeRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtLocationGPSLongitude
	KCGImagePropertyIPTCExtLocationGPSLongitude string
	// KCGImagePropertyIPTCExtLocationGPSLongitudeRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtLocationGPSLongitude].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtLocationGPSLongitudeRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtLocationIdentifier
	KCGImagePropertyIPTCExtLocationIdentifier string
	// KCGImagePropertyIPTCExtLocationIdentifierRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtLocationIdentifier].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtLocationIdentifierRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtLocationLocationId
	KCGImagePropertyIPTCExtLocationLocationId string
	// KCGImagePropertyIPTCExtLocationLocationIdRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtLocationLocationId].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtLocationLocationIdRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtLocationLocationName
	KCGImagePropertyIPTCExtLocationLocationName string
	// KCGImagePropertyIPTCExtLocationLocationNameRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtLocationLocationName].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtLocationLocationNameRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtLocationProvinceState
	KCGImagePropertyIPTCExtLocationProvinceState string
	// KCGImagePropertyIPTCExtLocationProvinceStateRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtLocationProvinceState].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtLocationProvinceStateRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtLocationShown
	KCGImagePropertyIPTCExtLocationShown string
	// KCGImagePropertyIPTCExtLocationShownRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtLocationShown].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtLocationShownRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtLocationSublocation
	KCGImagePropertyIPTCExtLocationSublocation string
	// KCGImagePropertyIPTCExtLocationSublocationRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtLocationSublocation].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtLocationSublocationRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtLocationWorldRegion
	KCGImagePropertyIPTCExtLocationWorldRegion string
	// KCGImagePropertyIPTCExtLocationWorldRegionRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtLocationWorldRegion].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtLocationWorldRegionRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtMaxAvailHeight
	KCGImagePropertyIPTCExtMaxAvailHeight string
	// KCGImagePropertyIPTCExtMaxAvailHeightRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtMaxAvailHeight].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtMaxAvailHeightRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtMaxAvailWidth
	KCGImagePropertyIPTCExtMaxAvailWidth string
	// KCGImagePropertyIPTCExtMaxAvailWidthRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtMaxAvailWidth].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtMaxAvailWidthRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtModelAge
	KCGImagePropertyIPTCExtModelAge string
	// KCGImagePropertyIPTCExtModelAgeRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtModelAge].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtModelAgeRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtOrganisationInImageCode
	KCGImagePropertyIPTCExtOrganisationInImageCode string
	// KCGImagePropertyIPTCExtOrganisationInImageCodeRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtOrganisationInImageCode].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtOrganisationInImageCodeRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtOrganisationInImageName
	KCGImagePropertyIPTCExtOrganisationInImageName string
	// KCGImagePropertyIPTCExtOrganisationInImageNameRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtOrganisationInImageName].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtOrganisationInImageNameRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtPersonHeard
	KCGImagePropertyIPTCExtPersonHeard string
	// KCGImagePropertyIPTCExtPersonHeardRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtPersonHeard].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtPersonHeardRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtPersonHeardIdentifier
	KCGImagePropertyIPTCExtPersonHeardIdentifier string
	// KCGImagePropertyIPTCExtPersonHeardIdentifierRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtPersonHeardIdentifier].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtPersonHeardIdentifierRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtPersonHeardName
	KCGImagePropertyIPTCExtPersonHeardName string
	// KCGImagePropertyIPTCExtPersonHeardNameRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtPersonHeardName].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtPersonHeardNameRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtPersonInImage
	KCGImagePropertyIPTCExtPersonInImage string
	// KCGImagePropertyIPTCExtPersonInImageRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtPersonInImage].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtPersonInImageRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtPersonInImageCharacteristic
	KCGImagePropertyIPTCExtPersonInImageCharacteristic string
	// KCGImagePropertyIPTCExtPersonInImageCharacteristicRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtPersonInImageCharacteristic].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtPersonInImageCharacteristicRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtPersonInImageCvTermCvId
	KCGImagePropertyIPTCExtPersonInImageCvTermCvId string
	// KCGImagePropertyIPTCExtPersonInImageCvTermCvIdRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtPersonInImageCvTermCvId].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtPersonInImageCvTermCvIdRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtPersonInImageCvTermId
	KCGImagePropertyIPTCExtPersonInImageCvTermId string
	// KCGImagePropertyIPTCExtPersonInImageCvTermIdRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtPersonInImageCvTermId].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtPersonInImageCvTermIdRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtPersonInImageCvTermName
	KCGImagePropertyIPTCExtPersonInImageCvTermName string
	// KCGImagePropertyIPTCExtPersonInImageCvTermNameRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtPersonInImageCvTermName].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtPersonInImageCvTermNameRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtPersonInImageCvTermRefinedAbout
	KCGImagePropertyIPTCExtPersonInImageCvTermRefinedAbout string
	// KCGImagePropertyIPTCExtPersonInImageCvTermRefinedAboutRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtPersonInImageCvTermRefinedAbout].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtPersonInImageCvTermRefinedAboutRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtPersonInImageDescription
	KCGImagePropertyIPTCExtPersonInImageDescription string
	// KCGImagePropertyIPTCExtPersonInImageDescriptionRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtPersonInImageDescription].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtPersonInImageDescriptionRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtPersonInImageId
	KCGImagePropertyIPTCExtPersonInImageId string
	// KCGImagePropertyIPTCExtPersonInImageIdRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtPersonInImageId].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtPersonInImageIdRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtPersonInImageName
	KCGImagePropertyIPTCExtPersonInImageName string
	// KCGImagePropertyIPTCExtPersonInImageNameRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtPersonInImageName].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtPersonInImageNameRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtPersonInImageWDetails
	KCGImagePropertyIPTCExtPersonInImageWDetails string
	// KCGImagePropertyIPTCExtPersonInImageWDetailsRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtPersonInImageWDetails].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtPersonInImageWDetailsRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtProductInImage
	KCGImagePropertyIPTCExtProductInImage string
	// KCGImagePropertyIPTCExtProductInImageRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtProductInImage].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtProductInImageRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtProductInImageDescription
	KCGImagePropertyIPTCExtProductInImageDescription string
	// KCGImagePropertyIPTCExtProductInImageDescriptionRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtProductInImageDescription].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtProductInImageDescriptionRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtProductInImageGTIN
	KCGImagePropertyIPTCExtProductInImageGTIN string
	// KCGImagePropertyIPTCExtProductInImageGTINRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtProductInImageGTIN].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtProductInImageGTINRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtProductInImageName
	KCGImagePropertyIPTCExtProductInImageName string
	// KCGImagePropertyIPTCExtProductInImageNameRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtProductInImageName].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtProductInImageNameRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtPublicationEvent
	KCGImagePropertyIPTCExtPublicationEvent string
	// KCGImagePropertyIPTCExtPublicationEventRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtPublicationEvent].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtPublicationEventRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtPublicationEventDate
	KCGImagePropertyIPTCExtPublicationEventDate string
	// KCGImagePropertyIPTCExtPublicationEventDateRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtPublicationEventDate].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtPublicationEventDateRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtPublicationEventIdentifier
	KCGImagePropertyIPTCExtPublicationEventIdentifier string
	// KCGImagePropertyIPTCExtPublicationEventIdentifierRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtPublicationEventIdentifier].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtPublicationEventIdentifierRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtPublicationEventName
	KCGImagePropertyIPTCExtPublicationEventName string
	// KCGImagePropertyIPTCExtPublicationEventNameRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtPublicationEventName].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtPublicationEventNameRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtRating
	KCGImagePropertyIPTCExtRating string
	// KCGImagePropertyIPTCExtRatingRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtRating].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtRatingRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtRatingRatingRegion
	KCGImagePropertyIPTCExtRatingRatingRegion string
	// KCGImagePropertyIPTCExtRatingRatingRegionRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtRatingRatingRegion].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtRatingRatingRegionRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtRatingRegionCity
	KCGImagePropertyIPTCExtRatingRegionCity string
	// KCGImagePropertyIPTCExtRatingRegionCityRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtRatingRegionCity].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtRatingRegionCityRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtRatingRegionCountryCode
	KCGImagePropertyIPTCExtRatingRegionCountryCode string
	// KCGImagePropertyIPTCExtRatingRegionCountryCodeRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtRatingRegionCountryCode].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtRatingRegionCountryCodeRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtRatingRegionCountryName
	KCGImagePropertyIPTCExtRatingRegionCountryName string
	// KCGImagePropertyIPTCExtRatingRegionCountryNameRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtRatingRegionCountryName].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtRatingRegionCountryNameRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtRatingRegionGPSAltitude
	KCGImagePropertyIPTCExtRatingRegionGPSAltitude string
	// KCGImagePropertyIPTCExtRatingRegionGPSAltitudeRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtRatingRegionGPSAltitude].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtRatingRegionGPSAltitudeRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtRatingRegionGPSLatitude
	KCGImagePropertyIPTCExtRatingRegionGPSLatitude string
	// KCGImagePropertyIPTCExtRatingRegionGPSLatitudeRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtRatingRegionGPSLatitude].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtRatingRegionGPSLatitudeRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtRatingRegionGPSLongitude
	KCGImagePropertyIPTCExtRatingRegionGPSLongitude string
	// KCGImagePropertyIPTCExtRatingRegionGPSLongitudeRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtRatingRegionGPSLongitude].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtRatingRegionGPSLongitudeRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtRatingRegionIdentifier
	KCGImagePropertyIPTCExtRatingRegionIdentifier string
	// KCGImagePropertyIPTCExtRatingRegionIdentifierRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtRatingRegionIdentifier].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtRatingRegionIdentifierRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtRatingRegionLocationId
	KCGImagePropertyIPTCExtRatingRegionLocationId string
	// KCGImagePropertyIPTCExtRatingRegionLocationIdRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtRatingRegionLocationId].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtRatingRegionLocationIdRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtRatingRegionLocationName
	KCGImagePropertyIPTCExtRatingRegionLocationName string
	// KCGImagePropertyIPTCExtRatingRegionLocationNameRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtRatingRegionLocationName].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtRatingRegionLocationNameRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtRatingRegionProvinceState
	KCGImagePropertyIPTCExtRatingRegionProvinceState string
	// KCGImagePropertyIPTCExtRatingRegionProvinceStateRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtRatingRegionProvinceState].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtRatingRegionProvinceStateRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtRatingRegionSublocation
	KCGImagePropertyIPTCExtRatingRegionSublocation string
	// KCGImagePropertyIPTCExtRatingRegionSublocationRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtRatingRegionSublocation].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtRatingRegionSublocationRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtRatingRegionWorldRegion
	KCGImagePropertyIPTCExtRatingRegionWorldRegion string
	// KCGImagePropertyIPTCExtRatingRegionWorldRegionRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtRatingRegionWorldRegion].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtRatingRegionWorldRegionRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtRatingScaleMaxValue
	KCGImagePropertyIPTCExtRatingScaleMaxValue string
	// KCGImagePropertyIPTCExtRatingScaleMaxValueRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtRatingScaleMaxValue].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtRatingScaleMaxValueRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtRatingScaleMinValue
	KCGImagePropertyIPTCExtRatingScaleMinValue string
	// KCGImagePropertyIPTCExtRatingScaleMinValueRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtRatingScaleMinValue].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtRatingScaleMinValueRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtRatingSourceLink
	KCGImagePropertyIPTCExtRatingSourceLink string
	// KCGImagePropertyIPTCExtRatingSourceLinkRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtRatingSourceLink].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtRatingSourceLinkRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtRatingValue
	KCGImagePropertyIPTCExtRatingValue string
	// KCGImagePropertyIPTCExtRatingValueRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtRatingValue].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtRatingValueRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtRatingValueLogoLink
	KCGImagePropertyIPTCExtRatingValueLogoLink string
	// KCGImagePropertyIPTCExtRatingValueLogoLinkRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtRatingValueLogoLink].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtRatingValueLogoLinkRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtRegistryEntryRole
	KCGImagePropertyIPTCExtRegistryEntryRole string
	// KCGImagePropertyIPTCExtRegistryEntryRoleRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtRegistryEntryRole].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtRegistryEntryRoleRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtRegistryID
	KCGImagePropertyIPTCExtRegistryID string
	// KCGImagePropertyIPTCExtRegistryIDRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtRegistryID].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtRegistryIDRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtRegistryItemID
	KCGImagePropertyIPTCExtRegistryItemID string
	// KCGImagePropertyIPTCExtRegistryItemIDRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtRegistryItemID].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtRegistryItemIDRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtRegistryOrganisationID
	KCGImagePropertyIPTCExtRegistryOrganisationID string
	// KCGImagePropertyIPTCExtRegistryOrganisationIDRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtRegistryOrganisationID].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtRegistryOrganisationIDRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtReleaseReady
	KCGImagePropertyIPTCExtReleaseReady string
	// KCGImagePropertyIPTCExtReleaseReadyRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtReleaseReady].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtReleaseReadyRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtSeason
	KCGImagePropertyIPTCExtSeason string
	// KCGImagePropertyIPTCExtSeasonRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtSeason].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtSeasonRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtSeasonIdentifier
	KCGImagePropertyIPTCExtSeasonIdentifier string
	// KCGImagePropertyIPTCExtSeasonIdentifierRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtSeasonIdentifier].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtSeasonIdentifierRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtSeasonName
	KCGImagePropertyIPTCExtSeasonName string
	// KCGImagePropertyIPTCExtSeasonNameRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtSeasonName].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtSeasonNameRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtSeasonNumber
	KCGImagePropertyIPTCExtSeasonNumber string
	// KCGImagePropertyIPTCExtSeasonNumberRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtSeasonNumber].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtSeasonNumberRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtSeries
	KCGImagePropertyIPTCExtSeries string
	// KCGImagePropertyIPTCExtSeriesRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtSeries].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtSeriesRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtSeriesIdentifier
	KCGImagePropertyIPTCExtSeriesIdentifier string
	// KCGImagePropertyIPTCExtSeriesIdentifierRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtSeriesIdentifier].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtSeriesIdentifierRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtSeriesName
	KCGImagePropertyIPTCExtSeriesName string
	// KCGImagePropertyIPTCExtSeriesNameRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtSeriesName].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtSeriesNameRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtShownEvent
	KCGImagePropertyIPTCExtShownEvent string
	// KCGImagePropertyIPTCExtShownEventRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtShownEvent].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtShownEventRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtShownEventIdentifier
	KCGImagePropertyIPTCExtShownEventIdentifier string
	// KCGImagePropertyIPTCExtShownEventIdentifierRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtShownEventIdentifier].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtShownEventIdentifierRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtShownEventName
	KCGImagePropertyIPTCExtShownEventName string
	// KCGImagePropertyIPTCExtShownEventNameRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtShownEventName].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtShownEventNameRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtStorylineIdentifier
	KCGImagePropertyIPTCExtStorylineIdentifier string
	// KCGImagePropertyIPTCExtStorylineIdentifierRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtStorylineIdentifier].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtStorylineIdentifierRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtStreamReady
	KCGImagePropertyIPTCExtStreamReady string
	// KCGImagePropertyIPTCExtStreamReadyRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtStreamReady].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtStreamReadyRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtStylePeriod
	KCGImagePropertyIPTCExtStylePeriod string
	// KCGImagePropertyIPTCExtStylePeriodRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtStylePeriod].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtStylePeriodRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtSupplyChainSource
	KCGImagePropertyIPTCExtSupplyChainSource string
	// KCGImagePropertyIPTCExtSupplyChainSourceRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtSupplyChainSource].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtSupplyChainSourceRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtSupplyChainSourceIdentifier
	KCGImagePropertyIPTCExtSupplyChainSourceIdentifier string
	// KCGImagePropertyIPTCExtSupplyChainSourceIdentifierRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtSupplyChainSourceIdentifier].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtSupplyChainSourceIdentifierRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtSupplyChainSourceName
	KCGImagePropertyIPTCExtSupplyChainSourceName string
	// KCGImagePropertyIPTCExtSupplyChainSourceNameRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtSupplyChainSourceName].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtSupplyChainSourceNameRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtTemporalCoverage
	KCGImagePropertyIPTCExtTemporalCoverage string
	// KCGImagePropertyIPTCExtTemporalCoverageRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtTemporalCoverage].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtTemporalCoverageRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtTemporalCoverageFrom
	KCGImagePropertyIPTCExtTemporalCoverageFrom string
	// KCGImagePropertyIPTCExtTemporalCoverageFromRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtTemporalCoverageFrom].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtTemporalCoverageFromRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtTemporalCoverageTo
	KCGImagePropertyIPTCExtTemporalCoverageTo string
	// KCGImagePropertyIPTCExtTemporalCoverageToRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtTemporalCoverageTo].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtTemporalCoverageToRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtTranscript
	KCGImagePropertyIPTCExtTranscript string
	// KCGImagePropertyIPTCExtTranscriptRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtTranscript].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtTranscriptRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtTranscriptLink
	KCGImagePropertyIPTCExtTranscriptLink string
	// KCGImagePropertyIPTCExtTranscriptLinkRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtTranscriptLink].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtTranscriptLinkRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtTranscriptLinkLink
	KCGImagePropertyIPTCExtTranscriptLinkLink string
	// KCGImagePropertyIPTCExtTranscriptLinkLinkRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtTranscriptLinkLink].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtTranscriptLinkLinkRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtTranscriptLinkLinkQualifier
	KCGImagePropertyIPTCExtTranscriptLinkLinkQualifier string
	// KCGImagePropertyIPTCExtTranscriptLinkLinkQualifierRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtTranscriptLinkLinkQualifier].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtTranscriptLinkLinkQualifierRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtVideoBitrate
	KCGImagePropertyIPTCExtVideoBitrate string
	// KCGImagePropertyIPTCExtVideoBitrateRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtVideoBitrate].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtVideoBitrateRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtVideoBitrateMode
	KCGImagePropertyIPTCExtVideoBitrateMode string
	// KCGImagePropertyIPTCExtVideoBitrateModeRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtVideoBitrateMode].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtVideoBitrateModeRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtVideoDisplayAspectRatio
	KCGImagePropertyIPTCExtVideoDisplayAspectRatio string
	// KCGImagePropertyIPTCExtVideoDisplayAspectRatioRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtVideoDisplayAspectRatio].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtVideoDisplayAspectRatioRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtVideoEncodingProfile
	KCGImagePropertyIPTCExtVideoEncodingProfile string
	// KCGImagePropertyIPTCExtVideoEncodingProfileRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtVideoEncodingProfile].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtVideoEncodingProfileRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtVideoShotType
	KCGImagePropertyIPTCExtVideoShotType string
	// KCGImagePropertyIPTCExtVideoShotTypeRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtVideoShotType].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtVideoShotTypeRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtVideoShotTypeIdentifier
	KCGImagePropertyIPTCExtVideoShotTypeIdentifier string
	// KCGImagePropertyIPTCExtVideoShotTypeIdentifierRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtVideoShotTypeIdentifier].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtVideoShotTypeIdentifierRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtVideoShotTypeName
	KCGImagePropertyIPTCExtVideoShotTypeName string
	// KCGImagePropertyIPTCExtVideoShotTypeNameRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtVideoShotTypeName].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtVideoShotTypeNameRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtVideoStreamsCount
	KCGImagePropertyIPTCExtVideoStreamsCount string
	// KCGImagePropertyIPTCExtVideoStreamsCountRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtVideoStreamsCount].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtVideoStreamsCountRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtVisualColor
	KCGImagePropertyIPTCExtVisualColor string
	// KCGImagePropertyIPTCExtVisualColorRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtVisualColor].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtVisualColorRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtWorkflowTag
	KCGImagePropertyIPTCExtWorkflowTag string
	// KCGImagePropertyIPTCExtWorkflowTagRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtWorkflowTag].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtWorkflowTagRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtWorkflowTagCvId
	KCGImagePropertyIPTCExtWorkflowTagCvId string
	// KCGImagePropertyIPTCExtWorkflowTagCvIdRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtWorkflowTagCvId].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtWorkflowTagCvIdRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtWorkflowTagCvTermId
	KCGImagePropertyIPTCExtWorkflowTagCvTermId string
	// KCGImagePropertyIPTCExtWorkflowTagCvTermIdRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtWorkflowTagCvTermId].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtWorkflowTagCvTermIdRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtWorkflowTagCvTermName
	KCGImagePropertyIPTCExtWorkflowTagCvTermName string
	// KCGImagePropertyIPTCExtWorkflowTagCvTermNameRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtWorkflowTagCvTermName].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtWorkflowTagCvTermNameRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCExtWorkflowTagCvTermRefinedAbout
	KCGImagePropertyIPTCExtWorkflowTagCvTermRefinedAbout string
	// KCGImagePropertyIPTCExtWorkflowTagCvTermRefinedAboutRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCExtWorkflowTagCvTermRefinedAbout].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCExtWorkflowTagCvTermRefinedAboutRef corefoundation.CFStringRef
	// KCGImagePropertyIPTCFixtureIdentifier is a fixture identifier.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCFixtureIdentifier
	KCGImagePropertyIPTCFixtureIdentifier string
	// KCGImagePropertyIPTCFixtureIdentifierRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCFixtureIdentifier].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCFixtureIdentifierRef corefoundation.CFStringRef
	// KCGImagePropertyIPTCHeadline is a summary of the contents of the image.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCHeadline
	KCGImagePropertyIPTCHeadline string
	// KCGImagePropertyIPTCHeadlineRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCHeadline].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCHeadlineRef corefoundation.CFStringRef
	// KCGImagePropertyIPTCImageOrientation is the image orientation (portrait, landscape, or square).
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCImageOrientation
	KCGImagePropertyIPTCImageOrientation string
	// KCGImagePropertyIPTCImageOrientationRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCImageOrientation].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCImageOrientationRef corefoundation.CFStringRef
	// KCGImagePropertyIPTCImageType is the image type.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCImageType
	KCGImagePropertyIPTCImageType string
	// KCGImagePropertyIPTCImageTypeRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCImageType].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCImageTypeRef corefoundation.CFStringRef
	// KCGImagePropertyIPTCKeywords is keywords relevant to the image.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCKeywords
	KCGImagePropertyIPTCKeywords string
	// KCGImagePropertyIPTCKeywordsRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCKeywords].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCKeywordsRef corefoundation.CFStringRef
	// KCGImagePropertyIPTCLanguageIdentifier is the language identifier, a two-letter code defined by ISO 639:1988.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCLanguageIdentifier
	KCGImagePropertyIPTCLanguageIdentifier string
	// KCGImagePropertyIPTCLanguageIdentifierRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCLanguageIdentifier].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCLanguageIdentifierRef corefoundation.CFStringRef
	// KCGImagePropertyIPTCObjectAttributeReference is the object attribute.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCObjectAttributeReference
	KCGImagePropertyIPTCObjectAttributeReference string
	// KCGImagePropertyIPTCObjectAttributeReferenceRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCObjectAttributeReference].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCObjectAttributeReferenceRef corefoundation.CFStringRef
	// KCGImagePropertyIPTCObjectCycle is the editorial cycle (morning, evening, or both) of the image.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCObjectCycle
	KCGImagePropertyIPTCObjectCycle string
	// KCGImagePropertyIPTCObjectCycleRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCObjectCycle].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCObjectCycleRef corefoundation.CFStringRef
	// KCGImagePropertyIPTCObjectName is the object name.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCObjectName
	KCGImagePropertyIPTCObjectName string
	// KCGImagePropertyIPTCObjectNameRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCObjectName].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCObjectNameRef corefoundation.CFStringRef
	// KCGImagePropertyIPTCObjectTypeReference is the object type.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCObjectTypeReference
	KCGImagePropertyIPTCObjectTypeReference string
	// KCGImagePropertyIPTCObjectTypeReferenceRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCObjectTypeReference].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCObjectTypeReferenceRef corefoundation.CFStringRef
	// KCGImagePropertyIPTCOriginalTransmissionReference is the call letter or number combination associated with the originating point of an image.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCOriginalTransmissionReference
	KCGImagePropertyIPTCOriginalTransmissionReference string
	// KCGImagePropertyIPTCOriginalTransmissionReferenceRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCOriginalTransmissionReference].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCOriginalTransmissionReferenceRef corefoundation.CFStringRef
	// KCGImagePropertyIPTCOriginatingProgram is the originating application.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCOriginatingProgram
	KCGImagePropertyIPTCOriginatingProgram string
	// KCGImagePropertyIPTCOriginatingProgramRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCOriginatingProgram].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCOriginatingProgramRef corefoundation.CFStringRef
	// KCGImagePropertyIPTCProgramVersion is the application version.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCProgramVersion
	KCGImagePropertyIPTCProgramVersion string
	// KCGImagePropertyIPTCProgramVersionRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCProgramVersion].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCProgramVersionRef corefoundation.CFStringRef
	// KCGImagePropertyIPTCProvinceState is the province or state.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCProvinceState
	KCGImagePropertyIPTCProvinceState string
	// KCGImagePropertyIPTCProvinceStateRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCProvinceState].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCProvinceStateRef corefoundation.CFStringRef
	// KCGImagePropertyIPTCReferenceDate is the reference date.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCReferenceDate
	KCGImagePropertyIPTCReferenceDate string
	// KCGImagePropertyIPTCReferenceDateRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCReferenceDate].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCReferenceDateRef corefoundation.CFStringRef
	// KCGImagePropertyIPTCReferenceNumber is the reference number.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCReferenceNumber
	KCGImagePropertyIPTCReferenceNumber string
	// KCGImagePropertyIPTCReferenceNumberRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCReferenceNumber].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCReferenceNumberRef corefoundation.CFStringRef
	// KCGImagePropertyIPTCReferenceService is the reference service.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCReferenceService
	KCGImagePropertyIPTCReferenceService string
	// KCGImagePropertyIPTCReferenceServiceRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCReferenceService].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCReferenceServiceRef corefoundation.CFStringRef
	// KCGImagePropertyIPTCReleaseDate is the earliest day on which you can use the image, in the form CCYYMMDD.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCReleaseDate
	KCGImagePropertyIPTCReleaseDate string
	// KCGImagePropertyIPTCReleaseDateRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCReleaseDate].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCReleaseDateRef corefoundation.CFStringRef
	// KCGImagePropertyIPTCReleaseTime is the earliest time at which you can use the image, in the form HHMMSS.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCReleaseTime
	KCGImagePropertyIPTCReleaseTime string
	// KCGImagePropertyIPTCReleaseTimeRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCReleaseTime].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCReleaseTimeRef corefoundation.CFStringRef
	// KCGImagePropertyIPTCRightsUsageTerms is the usage rights for the image.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCRightsUsageTerms
	KCGImagePropertyIPTCRightsUsageTerms string
	// KCGImagePropertyIPTCRightsUsageTermsRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCRightsUsageTerms].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCRightsUsageTermsRef corefoundation.CFStringRef
	// KCGImagePropertyIPTCScene is the scene codes for the image; a scene code is a six-digit string.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCScene
	KCGImagePropertyIPTCScene string
	// KCGImagePropertyIPTCSceneRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCScene].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCSceneRef corefoundation.CFStringRef
	// KCGImagePropertyIPTCSource is the original owner of the image.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCSource
	KCGImagePropertyIPTCSource string
	// KCGImagePropertyIPTCSourceRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCSource].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCSourceRef corefoundation.CFStringRef
	// KCGImagePropertyIPTCSpecialInstructions is special instructions about the use of the image.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCSpecialInstructions
	KCGImagePropertyIPTCSpecialInstructions string
	// KCGImagePropertyIPTCSpecialInstructionsRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCSpecialInstructions].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCSpecialInstructionsRef corefoundation.CFStringRef
	// KCGImagePropertyIPTCStarRating is the star rating.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCStarRating
	KCGImagePropertyIPTCStarRating string
	// KCGImagePropertyIPTCStarRatingRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCStarRating].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCStarRatingRef corefoundation.CFStringRef
	// KCGImagePropertyIPTCSubLocation is the location within the city where the image was created.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCSubLocation
	KCGImagePropertyIPTCSubLocation string
	// KCGImagePropertyIPTCSubLocationRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCSubLocation].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCSubLocationRef corefoundation.CFStringRef
	// KCGImagePropertyIPTCSubjectReference is the subject.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCSubjectReference
	KCGImagePropertyIPTCSubjectReference string
	// KCGImagePropertyIPTCSubjectReferenceRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCSubjectReference].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCSubjectReferenceRef corefoundation.CFStringRef
	// KCGImagePropertyIPTCSupplementalCategory is a supplemental category.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCSupplementalCategory
	KCGImagePropertyIPTCSupplementalCategory string
	// KCGImagePropertyIPTCSupplementalCategoryRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCSupplementalCategory].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCSupplementalCategoryRef corefoundation.CFStringRef
	// KCGImagePropertyIPTCTimeCreated is the creation time.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCTimeCreated
	KCGImagePropertyIPTCTimeCreated string
	// KCGImagePropertyIPTCTimeCreatedRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCTimeCreated].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCTimeCreatedRef corefoundation.CFStringRef
	// KCGImagePropertyIPTCUrgency is the urgency level.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCUrgency
	KCGImagePropertyIPTCUrgency string
	// KCGImagePropertyIPTCUrgencyRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCUrgency].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCUrgencyRef corefoundation.CFStringRef
	// KCGImagePropertyIPTCWriterEditor is the name of the person who wrote or edited the description of the image.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIPTCWriterEditor
	KCGImagePropertyIPTCWriterEditor string
	// KCGImagePropertyIPTCWriterEditorRef is the borrowed native CFStringRef for [KCGImagePropertyIPTCWriterEditor].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIPTCWriterEditorRef corefoundation.CFStringRef
	// KCGImagePropertyImageCount is the number of images in the file.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyImageCount
	KCGImagePropertyImageCount string
	// KCGImagePropertyImageCountRef is the borrowed native CFStringRef for [KCGImagePropertyImageCount].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyImageCountRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyImageIndex
	KCGImagePropertyImageIndex string
	// KCGImagePropertyImageIndexRef is the borrowed native CFStringRef for [KCGImagePropertyImageIndex].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyImageIndexRef corefoundation.CFStringRef
	// KCGImagePropertyImages is an array of dictionaries, each of which contains metadata for one of the images in the file.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyImages
	KCGImagePropertyImages string
	// KCGImagePropertyImagesRef is the borrowed native CFStringRef for [KCGImagePropertyImages].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyImagesRef corefoundation.CFStringRef
	// KCGImagePropertyIsFloat is a Boolean value that indicates whether the image contains floating-point pixel samples.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIsFloat
	KCGImagePropertyIsFloat string
	// KCGImagePropertyIsFloatRef is the borrowed native CFStringRef for [KCGImagePropertyIsFloat].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIsFloatRef corefoundation.CFStringRef
	// KCGImagePropertyIsIndexed is a Boolean value that indicates whether the image contains indexed pixel samples.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyIsIndexed
	KCGImagePropertyIsIndexed string
	// KCGImagePropertyIsIndexedRef is the borrowed native CFStringRef for [KCGImagePropertyIsIndexed].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyIsIndexedRef corefoundation.CFStringRef
	// KCGImagePropertyJFIFDensityUnit is the units for the x and y density fields.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyJFIFDensityUnit
	KCGImagePropertyJFIFDensityUnit string
	// KCGImagePropertyJFIFDensityUnitRef is the borrowed native CFStringRef for [KCGImagePropertyJFIFDensityUnit].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyJFIFDensityUnitRef corefoundation.CFStringRef
	// KCGImagePropertyJFIFDictionary is a dictionary of key-value pairs for an image that uses JPEG File Interchange Format (JFIF).
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyJFIFDictionary
	KCGImagePropertyJFIFDictionary string
	// KCGImagePropertyJFIFDictionaryRef is the borrowed native CFStringRef for [KCGImagePropertyJFIFDictionary].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyJFIFDictionaryRef corefoundation.CFStringRef
	// KCGImagePropertyJFIFIsProgressive is whether there are versions of the image of increasing quality.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyJFIFIsProgressive
	KCGImagePropertyJFIFIsProgressive string
	// KCGImagePropertyJFIFIsProgressiveRef is the borrowed native CFStringRef for [KCGImagePropertyJFIFIsProgressive].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyJFIFIsProgressiveRef corefoundation.CFStringRef
	// KCGImagePropertyJFIFVersion is the version of JFIF.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyJFIFVersion
	KCGImagePropertyJFIFVersion string
	// KCGImagePropertyJFIFVersionRef is the borrowed native CFStringRef for [KCGImagePropertyJFIFVersion].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyJFIFVersionRef corefoundation.CFStringRef
	// KCGImagePropertyJFIFXDensity is the x pixel density.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyJFIFXDensity
	KCGImagePropertyJFIFXDensity string
	// KCGImagePropertyJFIFXDensityRef is the borrowed native CFStringRef for [KCGImagePropertyJFIFXDensity].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyJFIFXDensityRef corefoundation.CFStringRef
	// KCGImagePropertyJFIFYDensity is the y pixel density.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyJFIFYDensity
	KCGImagePropertyJFIFYDensity string
	// KCGImagePropertyJFIFYDensityRef is the borrowed native CFStringRef for [KCGImagePropertyJFIFYDensity].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyJFIFYDensityRef corefoundation.CFStringRef
	// KCGImagePropertyMakerAppleDictionary is a dictionary of key-value pairs for an image from an Apple camera.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyMakerAppleDictionary
	KCGImagePropertyMakerAppleDictionary string
	// KCGImagePropertyMakerAppleDictionaryRef is the borrowed native CFStringRef for [KCGImagePropertyMakerAppleDictionary].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyMakerAppleDictionaryRef corefoundation.CFStringRef
	// KCGImagePropertyMakerCanonAspectRatioInfo is the image aspect ratio.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyMakerCanonAspectRatioInfo
	KCGImagePropertyMakerCanonAspectRatioInfo string
	// KCGImagePropertyMakerCanonAspectRatioInfoRef is the borrowed native CFStringRef for [KCGImagePropertyMakerCanonAspectRatioInfo].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyMakerCanonAspectRatioInfoRef corefoundation.CFStringRef
	// KCGImagePropertyMakerCanonCameraSerialNumber is the camera serial number.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyMakerCanonCameraSerialNumber
	KCGImagePropertyMakerCanonCameraSerialNumber string
	// KCGImagePropertyMakerCanonCameraSerialNumberRef is the borrowed native CFStringRef for [KCGImagePropertyMakerCanonCameraSerialNumber].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyMakerCanonCameraSerialNumberRef corefoundation.CFStringRef
	// KCGImagePropertyMakerCanonContinuousDrive is the presence of a continuous drive.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyMakerCanonContinuousDrive
	KCGImagePropertyMakerCanonContinuousDrive string
	// KCGImagePropertyMakerCanonContinuousDriveRef is the borrowed native CFStringRef for [KCGImagePropertyMakerCanonContinuousDrive].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyMakerCanonContinuousDriveRef corefoundation.CFStringRef
	// KCGImagePropertyMakerCanonDictionary is a dictionary of key-value pairs for an image from a Canon camera.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyMakerCanonDictionary
	KCGImagePropertyMakerCanonDictionary string
	// KCGImagePropertyMakerCanonDictionaryRef is the borrowed native CFStringRef for [KCGImagePropertyMakerCanonDictionary].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyMakerCanonDictionaryRef corefoundation.CFStringRef
	// KCGImagePropertyMakerCanonFirmware is the firmware version.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyMakerCanonFirmware
	KCGImagePropertyMakerCanonFirmware string
	// KCGImagePropertyMakerCanonFirmwareRef is the borrowed native CFStringRef for [KCGImagePropertyMakerCanonFirmware].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyMakerCanonFirmwareRef corefoundation.CFStringRef
	// KCGImagePropertyMakerCanonFlashExposureComp is the flash exposure compensation setting.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyMakerCanonFlashExposureComp
	KCGImagePropertyMakerCanonFlashExposureComp string
	// KCGImagePropertyMakerCanonFlashExposureCompRef is the borrowed native CFStringRef for [KCGImagePropertyMakerCanonFlashExposureComp].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyMakerCanonFlashExposureCompRef corefoundation.CFStringRef
	// KCGImagePropertyMakerCanonImageSerialNumber is the image serial number.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyMakerCanonImageSerialNumber
	KCGImagePropertyMakerCanonImageSerialNumber string
	// KCGImagePropertyMakerCanonImageSerialNumberRef is the borrowed native CFStringRef for [KCGImagePropertyMakerCanonImageSerialNumber].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyMakerCanonImageSerialNumberRef corefoundation.CFStringRef
	// KCGImagePropertyMakerCanonLensModel is the lens model.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyMakerCanonLensModel
	KCGImagePropertyMakerCanonLensModel string
	// KCGImagePropertyMakerCanonLensModelRef is the borrowed native CFStringRef for [KCGImagePropertyMakerCanonLensModel].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyMakerCanonLensModelRef corefoundation.CFStringRef
	// KCGImagePropertyMakerCanonOwnerName is the name of the camera’s owner.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyMakerCanonOwnerName
	KCGImagePropertyMakerCanonOwnerName string
	// KCGImagePropertyMakerCanonOwnerNameRef is the borrowed native CFStringRef for [KCGImagePropertyMakerCanonOwnerName].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyMakerCanonOwnerNameRef corefoundation.CFStringRef
	// KCGImagePropertyMakerFujiDictionary is a dictionary of key-value pairs for an image from a Fuji camera.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyMakerFujiDictionary
	KCGImagePropertyMakerFujiDictionary string
	// KCGImagePropertyMakerFujiDictionaryRef is the borrowed native CFStringRef for [KCGImagePropertyMakerFujiDictionary].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyMakerFujiDictionaryRef corefoundation.CFStringRef
	// KCGImagePropertyMakerMinoltaDictionary is a dictionary of key-value pairs for an image from a Minolta camera.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyMakerMinoltaDictionary
	KCGImagePropertyMakerMinoltaDictionary string
	// KCGImagePropertyMakerMinoltaDictionaryRef is the borrowed native CFStringRef for [KCGImagePropertyMakerMinoltaDictionary].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyMakerMinoltaDictionaryRef corefoundation.CFStringRef
	// KCGImagePropertyMakerNikonCameraSerialNumber is the camera serial number.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyMakerNikonCameraSerialNumber
	KCGImagePropertyMakerNikonCameraSerialNumber string
	// KCGImagePropertyMakerNikonCameraSerialNumberRef is the borrowed native CFStringRef for [KCGImagePropertyMakerNikonCameraSerialNumber].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyMakerNikonCameraSerialNumberRef corefoundation.CFStringRef
	// KCGImagePropertyMakerNikonColorMode is the color mode.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyMakerNikonColorMode
	KCGImagePropertyMakerNikonColorMode string
	// KCGImagePropertyMakerNikonColorModeRef is the borrowed native CFStringRef for [KCGImagePropertyMakerNikonColorMode].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyMakerNikonColorModeRef corefoundation.CFStringRef
	// KCGImagePropertyMakerNikonDictionary is a dictionary of key-value pairs for an image from a Nikon camera.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyMakerNikonDictionary
	KCGImagePropertyMakerNikonDictionary string
	// KCGImagePropertyMakerNikonDictionaryRef is the borrowed native CFStringRef for [KCGImagePropertyMakerNikonDictionary].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyMakerNikonDictionaryRef corefoundation.CFStringRef
	// KCGImagePropertyMakerNikonDigitalZoom is the digital zoom setting.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyMakerNikonDigitalZoom
	KCGImagePropertyMakerNikonDigitalZoom string
	// KCGImagePropertyMakerNikonDigitalZoomRef is the borrowed native CFStringRef for [KCGImagePropertyMakerNikonDigitalZoom].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyMakerNikonDigitalZoomRef corefoundation.CFStringRef
	// KCGImagePropertyMakerNikonFlashExposureComp is the flash exposure compensation.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyMakerNikonFlashExposureComp
	KCGImagePropertyMakerNikonFlashExposureComp string
	// KCGImagePropertyMakerNikonFlashExposureCompRef is the borrowed native CFStringRef for [KCGImagePropertyMakerNikonFlashExposureComp].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyMakerNikonFlashExposureCompRef corefoundation.CFStringRef
	// KCGImagePropertyMakerNikonFlashSetting is the flash setting.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyMakerNikonFlashSetting
	KCGImagePropertyMakerNikonFlashSetting string
	// KCGImagePropertyMakerNikonFlashSettingRef is the borrowed native CFStringRef for [KCGImagePropertyMakerNikonFlashSetting].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyMakerNikonFlashSettingRef corefoundation.CFStringRef
	// KCGImagePropertyMakerNikonFocusDistance is the focus distance.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyMakerNikonFocusDistance
	KCGImagePropertyMakerNikonFocusDistance string
	// KCGImagePropertyMakerNikonFocusDistanceRef is the borrowed native CFStringRef for [KCGImagePropertyMakerNikonFocusDistance].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyMakerNikonFocusDistanceRef corefoundation.CFStringRef
	// KCGImagePropertyMakerNikonFocusMode is the focus mode.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyMakerNikonFocusMode
	KCGImagePropertyMakerNikonFocusMode string
	// KCGImagePropertyMakerNikonFocusModeRef is the borrowed native CFStringRef for [KCGImagePropertyMakerNikonFocusMode].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyMakerNikonFocusModeRef corefoundation.CFStringRef
	// KCGImagePropertyMakerNikonISOSelection is the ISO selection.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyMakerNikonISOSelection
	KCGImagePropertyMakerNikonISOSelection string
	// KCGImagePropertyMakerNikonISOSelectionRef is the borrowed native CFStringRef for [KCGImagePropertyMakerNikonISOSelection].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyMakerNikonISOSelectionRef corefoundation.CFStringRef
	// KCGImagePropertyMakerNikonISOSetting is the ISO setting.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyMakerNikonISOSetting
	KCGImagePropertyMakerNikonISOSetting string
	// KCGImagePropertyMakerNikonISOSettingRef is the borrowed native CFStringRef for [KCGImagePropertyMakerNikonISOSetting].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyMakerNikonISOSettingRef corefoundation.CFStringRef
	// KCGImagePropertyMakerNikonImageAdjustment is the image adjustment setting.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyMakerNikonImageAdjustment
	KCGImagePropertyMakerNikonImageAdjustment string
	// KCGImagePropertyMakerNikonImageAdjustmentRef is the borrowed native CFStringRef for [KCGImagePropertyMakerNikonImageAdjustment].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyMakerNikonImageAdjustmentRef corefoundation.CFStringRef
	// KCGImagePropertyMakerNikonLensAdapter is the lens adapter.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyMakerNikonLensAdapter
	KCGImagePropertyMakerNikonLensAdapter string
	// KCGImagePropertyMakerNikonLensAdapterRef is the borrowed native CFStringRef for [KCGImagePropertyMakerNikonLensAdapter].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyMakerNikonLensAdapterRef corefoundation.CFStringRef
	// KCGImagePropertyMakerNikonLensInfo is lens information.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyMakerNikonLensInfo
	KCGImagePropertyMakerNikonLensInfo string
	// KCGImagePropertyMakerNikonLensInfoRef is the borrowed native CFStringRef for [KCGImagePropertyMakerNikonLensInfo].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyMakerNikonLensInfoRef corefoundation.CFStringRef
	// KCGImagePropertyMakerNikonLensType is the lens type.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyMakerNikonLensType
	KCGImagePropertyMakerNikonLensType string
	// KCGImagePropertyMakerNikonLensTypeRef is the borrowed native CFStringRef for [KCGImagePropertyMakerNikonLensType].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyMakerNikonLensTypeRef corefoundation.CFStringRef
	// KCGImagePropertyMakerNikonQuality is the quality setting.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyMakerNikonQuality
	KCGImagePropertyMakerNikonQuality string
	// KCGImagePropertyMakerNikonQualityRef is the borrowed native CFStringRef for [KCGImagePropertyMakerNikonQuality].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyMakerNikonQualityRef corefoundation.CFStringRef
	// KCGImagePropertyMakerNikonSharpenMode is the sharpening mode.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyMakerNikonSharpenMode
	KCGImagePropertyMakerNikonSharpenMode string
	// KCGImagePropertyMakerNikonSharpenModeRef is the borrowed native CFStringRef for [KCGImagePropertyMakerNikonSharpenMode].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyMakerNikonSharpenModeRef corefoundation.CFStringRef
	// KCGImagePropertyMakerNikonShootingMode is the shooting mode.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyMakerNikonShootingMode
	KCGImagePropertyMakerNikonShootingMode string
	// KCGImagePropertyMakerNikonShootingModeRef is the borrowed native CFStringRef for [KCGImagePropertyMakerNikonShootingMode].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyMakerNikonShootingModeRef corefoundation.CFStringRef
	// KCGImagePropertyMakerNikonShutterCount is the number of times the shutter has been actuated.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyMakerNikonShutterCount
	KCGImagePropertyMakerNikonShutterCount string
	// KCGImagePropertyMakerNikonShutterCountRef is the borrowed native CFStringRef for [KCGImagePropertyMakerNikonShutterCount].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyMakerNikonShutterCountRef corefoundation.CFStringRef
	// KCGImagePropertyMakerNikonWhiteBalanceMode is the white balance mode.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyMakerNikonWhiteBalanceMode
	KCGImagePropertyMakerNikonWhiteBalanceMode string
	// KCGImagePropertyMakerNikonWhiteBalanceModeRef is the borrowed native CFStringRef for [KCGImagePropertyMakerNikonWhiteBalanceMode].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyMakerNikonWhiteBalanceModeRef corefoundation.CFStringRef
	// KCGImagePropertyMakerOlympusDictionary is a dictionary of key-value pairs for an image from a Olympus camera.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyMakerOlympusDictionary
	KCGImagePropertyMakerOlympusDictionary string
	// KCGImagePropertyMakerOlympusDictionaryRef is the borrowed native CFStringRef for [KCGImagePropertyMakerOlympusDictionary].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyMakerOlympusDictionaryRef corefoundation.CFStringRef
	// KCGImagePropertyMakerPentaxDictionary is a dictionary of key-value pairs for an image from a Pentax camera.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyMakerPentaxDictionary
	KCGImagePropertyMakerPentaxDictionary string
	// KCGImagePropertyMakerPentaxDictionaryRef is the borrowed native CFStringRef for [KCGImagePropertyMakerPentaxDictionary].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyMakerPentaxDictionaryRef corefoundation.CFStringRef
	// KCGImagePropertyNamedColorSpace is the name of the image’s color space.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyNamedColorSpace
	KCGImagePropertyNamedColorSpace string
	// KCGImagePropertyNamedColorSpaceRef is the borrowed native CFStringRef for [KCGImagePropertyNamedColorSpace].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyNamedColorSpaceRef corefoundation.CFStringRef
	// KCGImagePropertyOpenEXRAspectRatio is the aspect ratio of the image.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyOpenEXRAspectRatio
	KCGImagePropertyOpenEXRAspectRatio string
	// KCGImagePropertyOpenEXRAspectRatioRef is the borrowed native CFStringRef for [KCGImagePropertyOpenEXRAspectRatio].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyOpenEXRAspectRatioRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyOpenEXRCompression
	KCGImagePropertyOpenEXRCompression string
	// KCGImagePropertyOpenEXRCompressionRef is the borrowed native CFStringRef for [KCGImagePropertyOpenEXRCompression].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyOpenEXRCompressionRef corefoundation.CFStringRef
	// KCGImagePropertyOpenEXRDictionary is a dictionary of properties specific to the OpenEXR metadata standard.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyOpenEXRDictionary
	KCGImagePropertyOpenEXRDictionary string
	// KCGImagePropertyOpenEXRDictionaryRef is the borrowed native CFStringRef for [KCGImagePropertyOpenEXRDictionary].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyOpenEXRDictionaryRef corefoundation.CFStringRef
	// KCGImagePropertyOrientation is the intended display orientation of the image.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyOrientation
	KCGImagePropertyOrientation string
	// KCGImagePropertyOrientationRef is the borrowed native CFStringRef for [KCGImagePropertyOrientation].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyOrientationRef corefoundation.CFStringRef
	// KCGImagePropertyPNGAuthor is a string that identifies the author of the image.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyPNGAuthor
	KCGImagePropertyPNGAuthor string
	// KCGImagePropertyPNGAuthorRef is the borrowed native CFStringRef for [KCGImagePropertyPNGAuthor].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyPNGAuthorRef corefoundation.CFStringRef
	// KCGImagePropertyPNGChromaticities is the chromaticities.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyPNGChromaticities
	KCGImagePropertyPNGChromaticities string
	// KCGImagePropertyPNGChromaticitiesRef is the borrowed native CFStringRef for [KCGImagePropertyPNGChromaticities].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyPNGChromaticitiesRef corefoundation.CFStringRef
	// KCGImagePropertyPNGComment is a string that contains image comments.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyPNGComment
	KCGImagePropertyPNGComment string
	// KCGImagePropertyPNGCommentRef is the borrowed native CFStringRef for [KCGImagePropertyPNGComment].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyPNGCommentRef corefoundation.CFStringRef
	// KCGImagePropertyPNGCompressionFilter is the PNG filter to apply prior to compression.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyPNGCompressionFilter
	KCGImagePropertyPNGCompressionFilter string
	// KCGImagePropertyPNGCompressionFilterRef is the borrowed native CFStringRef for [KCGImagePropertyPNGCompressionFilter].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyPNGCompressionFilterRef corefoundation.CFStringRef
	// KCGImagePropertyPNGCopyright is a string that identifies the copyright of the image.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyPNGCopyright
	KCGImagePropertyPNGCopyright string
	// KCGImagePropertyPNGCopyrightRef is the borrowed native CFStringRef for [KCGImagePropertyPNGCopyright].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyPNGCopyrightRef corefoundation.CFStringRef
	// KCGImagePropertyPNGCreationTime is a string that identifies the date and time the image was created.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyPNGCreationTime
	KCGImagePropertyPNGCreationTime string
	// KCGImagePropertyPNGCreationTimeRef is the borrowed native CFStringRef for [KCGImagePropertyPNGCreationTime].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyPNGCreationTimeRef corefoundation.CFStringRef
	// KCGImagePropertyPNGDescription is a string that describes the image.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyPNGDescription
	KCGImagePropertyPNGDescription string
	// KCGImagePropertyPNGDescriptionRef is the borrowed native CFStringRef for [KCGImagePropertyPNGDescription].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyPNGDescriptionRef corefoundation.CFStringRef
	// KCGImagePropertyPNGDictionary is a dictionary of key-value pairs for an image that uses Portable Network Graphics (PNG) format.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyPNGDictionary
	KCGImagePropertyPNGDictionary string
	// KCGImagePropertyPNGDictionaryRef is the borrowed native CFStringRef for [KCGImagePropertyPNGDictionary].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyPNGDictionaryRef corefoundation.CFStringRef
	// KCGImagePropertyPNGDisclaimer is a disclaimer string.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyPNGDisclaimer
	KCGImagePropertyPNGDisclaimer string
	// KCGImagePropertyPNGDisclaimerRef is the borrowed native CFStringRef for [KCGImagePropertyPNGDisclaimer].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyPNGDisclaimerRef corefoundation.CFStringRef
	// KCGImagePropertyPNGGamma is the gamma value.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyPNGGamma
	KCGImagePropertyPNGGamma string
	// KCGImagePropertyPNGGammaRef is the borrowed native CFStringRef for [KCGImagePropertyPNGGamma].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyPNGGammaRef corefoundation.CFStringRef
	// KCGImagePropertyPNGInterlaceType is the interlace type.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyPNGInterlaceType
	KCGImagePropertyPNGInterlaceType string
	// KCGImagePropertyPNGInterlaceTypeRef is the borrowed native CFStringRef for [KCGImagePropertyPNGInterlaceType].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyPNGInterlaceTypeRef corefoundation.CFStringRef
	// KCGImagePropertyPNGModificationTime is a string that identifies the last date and time the image was modified.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyPNGModificationTime
	KCGImagePropertyPNGModificationTime string
	// KCGImagePropertyPNGModificationTimeRef is the borrowed native CFStringRef for [KCGImagePropertyPNGModificationTime].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyPNGModificationTimeRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyPNGPixelsAspectRatio
	KCGImagePropertyPNGPixelsAspectRatio string
	// KCGImagePropertyPNGPixelsAspectRatioRef is the borrowed native CFStringRef for [KCGImagePropertyPNGPixelsAspectRatio].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyPNGPixelsAspectRatioRef corefoundation.CFStringRef
	// KCGImagePropertyPNGSoftware is a string that identifies the software used to create the image.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyPNGSoftware
	KCGImagePropertyPNGSoftware string
	// KCGImagePropertyPNGSoftwareRef is the borrowed native CFStringRef for [KCGImagePropertyPNGSoftware].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyPNGSoftwareRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyPNGSource
	KCGImagePropertyPNGSource string
	// KCGImagePropertyPNGSourceRef is the borrowed native CFStringRef for [KCGImagePropertyPNGSource].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyPNGSourceRef corefoundation.CFStringRef
	// KCGImagePropertyPNGTitle is a string that holds the image’s title.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyPNGTitle
	KCGImagePropertyPNGTitle string
	// KCGImagePropertyPNGTitleRef is the borrowed native CFStringRef for [KCGImagePropertyPNGTitle].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyPNGTitleRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyPNGTransparency
	KCGImagePropertyPNGTransparency string
	// KCGImagePropertyPNGTransparencyRef is the borrowed native CFStringRef for [KCGImagePropertyPNGTransparency].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyPNGTransparencyRef corefoundation.CFStringRef
	// KCGImagePropertyPNGWarning is a warning string.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyPNGWarning
	KCGImagePropertyPNGWarning string
	// KCGImagePropertyPNGWarningRef is the borrowed native CFStringRef for [KCGImagePropertyPNGWarning].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyPNGWarningRef corefoundation.CFStringRef
	// KCGImagePropertyPNGXPixelsPerMeter is the number of x pixels per meter.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyPNGXPixelsPerMeter
	KCGImagePropertyPNGXPixelsPerMeter string
	// KCGImagePropertyPNGXPixelsPerMeterRef is the borrowed native CFStringRef for [KCGImagePropertyPNGXPixelsPerMeter].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyPNGXPixelsPerMeterRef corefoundation.CFStringRef
	// KCGImagePropertyPNGYPixelsPerMeter is the number of y pixels per meter.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyPNGYPixelsPerMeter
	KCGImagePropertyPNGYPixelsPerMeter string
	// KCGImagePropertyPNGYPixelsPerMeterRef is the borrowed native CFStringRef for [KCGImagePropertyPNGYPixelsPerMeter].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyPNGYPixelsPerMeterRef corefoundation.CFStringRef
	// KCGImagePropertyPNGsRGBIntent is the sRGB intent.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyPNGsRGBIntent
	KCGImagePropertyPNGsRGBIntent string
	// KCGImagePropertyPNGsRGBIntentRef is the borrowed native CFStringRef for [KCGImagePropertyPNGsRGBIntent].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyPNGsRGBIntentRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyPVREncoder
	KCGImagePropertyPVREncoder string
	// KCGImagePropertyPVREncoderRef is the borrowed native CFStringRef for [KCGImagePropertyPVREncoder].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyPVREncoderRef corefoundation.CFStringRef
	// KCGImagePropertyPixelFormat is the format of the image’s individual pixels.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyPixelFormat
	KCGImagePropertyPixelFormat string
	// KCGImagePropertyPixelFormatRef is the borrowed native CFStringRef for [KCGImagePropertyPixelFormat].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyPixelFormatRef corefoundation.CFStringRef
	// KCGImagePropertyPixelHeight is the number of pixels along the y-axis of the image.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyPixelHeight
	KCGImagePropertyPixelHeight string
	// KCGImagePropertyPixelHeightRef is the borrowed native CFStringRef for [KCGImagePropertyPixelHeight].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyPixelHeightRef corefoundation.CFStringRef
	// KCGImagePropertyPixelWidth is the number of pixels along the x-axis of the image.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyPixelWidth
	KCGImagePropertyPixelWidth string
	// KCGImagePropertyPixelWidthRef is the borrowed native CFStringRef for [KCGImagePropertyPixelWidth].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyPixelWidthRef corefoundation.CFStringRef
	// KCGImagePropertyPrimaryImage is the index of the primary image in the file.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyPrimaryImage
	KCGImagePropertyPrimaryImage string
	// KCGImagePropertyPrimaryImageRef is the borrowed native CFStringRef for [KCGImagePropertyPrimaryImage].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyPrimaryImageRef corefoundation.CFStringRef
	// KCGImagePropertyProfileName is the name of the optional International Color Consortium (ICC) profile embedded in the image, if known.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyProfileName
	KCGImagePropertyProfileName string
	// KCGImagePropertyProfileNameRef is the borrowed native CFStringRef for [KCGImagePropertyProfileName].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyProfileNameRef corefoundation.CFStringRef
	// KCGImagePropertyRawDictionary is a dictionary of key-value pairs for an image that contains minimally processed, or raw, data.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyRawDictionary
	KCGImagePropertyRawDictionary string
	// KCGImagePropertyRawDictionaryRef is the borrowed native CFStringRef for [KCGImagePropertyRawDictionary].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyRawDictionaryRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyTGACompression
	KCGImagePropertyTGACompression string
	// KCGImagePropertyTGACompressionRef is the borrowed native CFStringRef for [KCGImagePropertyTGACompression].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyTGACompressionRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyTGADictionary
	KCGImagePropertyTGADictionary string
	// KCGImagePropertyTGADictionaryRef is the borrowed native CFStringRef for [KCGImagePropertyTGADictionary].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyTGADictionaryRef corefoundation.CFStringRef
	// KCGImagePropertyTIFFArtist is the artist who created the image.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyTIFFArtist
	KCGImagePropertyTIFFArtist string
	// KCGImagePropertyTIFFArtistRef is the borrowed native CFStringRef for [KCGImagePropertyTIFFArtist].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyTIFFArtistRef corefoundation.CFStringRef
	// KCGImagePropertyTIFFCompression is the compression scheme used on the image data.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyTIFFCompression
	KCGImagePropertyTIFFCompression string
	// KCGImagePropertyTIFFCompressionRef is the borrowed native CFStringRef for [KCGImagePropertyTIFFCompression].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyTIFFCompressionRef corefoundation.CFStringRef
	// KCGImagePropertyTIFFCopyright is copyright information.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyTIFFCopyright
	KCGImagePropertyTIFFCopyright string
	// KCGImagePropertyTIFFCopyrightRef is the borrowed native CFStringRef for [KCGImagePropertyTIFFCopyright].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyTIFFCopyrightRef corefoundation.CFStringRef
	// KCGImagePropertyTIFFDateTime is the date and time that the image was created.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyTIFFDateTime
	KCGImagePropertyTIFFDateTime string
	// KCGImagePropertyTIFFDateTimeRef is the borrowed native CFStringRef for [KCGImagePropertyTIFFDateTime].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyTIFFDateTimeRef corefoundation.CFStringRef
	// KCGImagePropertyTIFFDictionary is a dictionary of key-value pairs for an image that uses Tagged Image File Format (TIFF).
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyTIFFDictionary
	KCGImagePropertyTIFFDictionary string
	// KCGImagePropertyTIFFDictionaryRef is the borrowed native CFStringRef for [KCGImagePropertyTIFFDictionary].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyTIFFDictionaryRef corefoundation.CFStringRef
	// KCGImagePropertyTIFFDocumentName is the document name.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyTIFFDocumentName
	KCGImagePropertyTIFFDocumentName string
	// KCGImagePropertyTIFFDocumentNameRef is the borrowed native CFStringRef for [KCGImagePropertyTIFFDocumentName].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyTIFFDocumentNameRef corefoundation.CFStringRef
	// KCGImagePropertyTIFFHostComputer is the computer or operating system used when the image was created.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyTIFFHostComputer
	KCGImagePropertyTIFFHostComputer string
	// KCGImagePropertyTIFFHostComputerRef is the borrowed native CFStringRef for [KCGImagePropertyTIFFHostComputer].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyTIFFHostComputerRef corefoundation.CFStringRef
	// KCGImagePropertyTIFFImageDescription is the image description.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyTIFFImageDescription
	KCGImagePropertyTIFFImageDescription string
	// KCGImagePropertyTIFFImageDescriptionRef is the borrowed native CFStringRef for [KCGImagePropertyTIFFImageDescription].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyTIFFImageDescriptionRef corefoundation.CFStringRef
	// KCGImagePropertyTIFFMake is the name of the manufacturer of the camera or input device.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyTIFFMake
	KCGImagePropertyTIFFMake string
	// KCGImagePropertyTIFFMakeRef is the borrowed native CFStringRef for [KCGImagePropertyTIFFMake].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyTIFFMakeRef corefoundation.CFStringRef
	// KCGImagePropertyTIFFModel is the camera or input device model.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyTIFFModel
	KCGImagePropertyTIFFModel string
	// KCGImagePropertyTIFFModelRef is the borrowed native CFStringRef for [KCGImagePropertyTIFFModel].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyTIFFModelRef corefoundation.CFStringRef
	// KCGImagePropertyTIFFOrientation is the image orientation.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyTIFFOrientation
	KCGImagePropertyTIFFOrientation string
	// KCGImagePropertyTIFFOrientationRef is the borrowed native CFStringRef for [KCGImagePropertyTIFFOrientation].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyTIFFOrientationRef corefoundation.CFStringRef
	// KCGImagePropertyTIFFPhotometricInterpretation is the color space of the image data.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyTIFFPhotometricInterpretation
	KCGImagePropertyTIFFPhotometricInterpretation string
	// KCGImagePropertyTIFFPhotometricInterpretationRef is the borrowed native CFStringRef for [KCGImagePropertyTIFFPhotometricInterpretation].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyTIFFPhotometricInterpretationRef corefoundation.CFStringRef
	// KCGImagePropertyTIFFPrimaryChromaticities is the chromaticities of the primaries of the image.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyTIFFPrimaryChromaticities
	KCGImagePropertyTIFFPrimaryChromaticities string
	// KCGImagePropertyTIFFPrimaryChromaticitiesRef is the borrowed native CFStringRef for [KCGImagePropertyTIFFPrimaryChromaticities].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyTIFFPrimaryChromaticitiesRef corefoundation.CFStringRef
	// KCGImagePropertyTIFFResolutionUnit is the units of resolution.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyTIFFResolutionUnit
	KCGImagePropertyTIFFResolutionUnit string
	// KCGImagePropertyTIFFResolutionUnitRef is the borrowed native CFStringRef for [KCGImagePropertyTIFFResolutionUnit].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyTIFFResolutionUnitRef corefoundation.CFStringRef
	// KCGImagePropertyTIFFSoftware is the name and version of the software used for image creation.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyTIFFSoftware
	KCGImagePropertyTIFFSoftware string
	// KCGImagePropertyTIFFSoftwareRef is the borrowed native CFStringRef for [KCGImagePropertyTIFFSoftware].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyTIFFSoftwareRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyTIFFTileLength
	KCGImagePropertyTIFFTileLength string
	// KCGImagePropertyTIFFTileLengthRef is the borrowed native CFStringRef for [KCGImagePropertyTIFFTileLength].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyTIFFTileLengthRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyTIFFTileWidth
	KCGImagePropertyTIFFTileWidth string
	// KCGImagePropertyTIFFTileWidthRef is the borrowed native CFStringRef for [KCGImagePropertyTIFFTileWidth].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyTIFFTileWidthRef corefoundation.CFStringRef
	// KCGImagePropertyTIFFTransferFunction is the transfer function, in tabular format, used to map pixel components from a nonlinear form into a linear form.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyTIFFTransferFunction
	KCGImagePropertyTIFFTransferFunction string
	// KCGImagePropertyTIFFTransferFunctionRef is the borrowed native CFStringRef for [KCGImagePropertyTIFFTransferFunction].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyTIFFTransferFunctionRef corefoundation.CFStringRef
	// KCGImagePropertyTIFFWhitePoint is the white point of the image.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyTIFFWhitePoint
	KCGImagePropertyTIFFWhitePoint string
	// KCGImagePropertyTIFFWhitePointRef is the borrowed native CFStringRef for [KCGImagePropertyTIFFWhitePoint].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyTIFFWhitePointRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyTIFFXPosition
	KCGImagePropertyTIFFXPosition string
	// KCGImagePropertyTIFFXPositionRef is the borrowed native CFStringRef for [KCGImagePropertyTIFFXPosition].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyTIFFXPositionRef corefoundation.CFStringRef
	// KCGImagePropertyTIFFXResolution is the number of pixels per resolution unit in the image width direction.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyTIFFXResolution
	KCGImagePropertyTIFFXResolution string
	// KCGImagePropertyTIFFXResolutionRef is the borrowed native CFStringRef for [KCGImagePropertyTIFFXResolution].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyTIFFXResolutionRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyTIFFYPosition
	KCGImagePropertyTIFFYPosition string
	// KCGImagePropertyTIFFYPositionRef is the borrowed native CFStringRef for [KCGImagePropertyTIFFYPosition].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyTIFFYPositionRef corefoundation.CFStringRef
	// KCGImagePropertyTIFFYResolution is the number of pixels per resolution unit in the image height direction.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyTIFFYResolution
	KCGImagePropertyTIFFYResolution string
	// KCGImagePropertyTIFFYResolutionRef is the borrowed native CFStringRef for [KCGImagePropertyTIFFYResolution].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyTIFFYResolutionRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyThumbnailImages
	KCGImagePropertyThumbnailImages string
	// KCGImagePropertyThumbnailImagesRef is the borrowed native CFStringRef for [KCGImagePropertyThumbnailImages].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyThumbnailImagesRef corefoundation.CFStringRef
	// KCGImagePropertyWebPCanvasPixelHeight is the height of the main image, in pixels.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyWebPCanvasPixelHeight
	KCGImagePropertyWebPCanvasPixelHeight string
	// KCGImagePropertyWebPCanvasPixelHeightRef is the borrowed native CFStringRef for [KCGImagePropertyWebPCanvasPixelHeight].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyWebPCanvasPixelHeightRef corefoundation.CFStringRef
	// KCGImagePropertyWebPCanvasPixelWidth is the width of the main image, in pixels.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyWebPCanvasPixelWidth
	KCGImagePropertyWebPCanvasPixelWidth string
	// KCGImagePropertyWebPCanvasPixelWidthRef is the borrowed native CFStringRef for [KCGImagePropertyWebPCanvasPixelWidth].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyWebPCanvasPixelWidthRef corefoundation.CFStringRef
	// KCGImagePropertyWebPDelayTime is the number of seconds to wait before displaying the next image in the sequence.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyWebPDelayTime
	KCGImagePropertyWebPDelayTime string
	// KCGImagePropertyWebPDelayTimeRef is the borrowed native CFStringRef for [KCGImagePropertyWebPDelayTime].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyWebPDelayTimeRef corefoundation.CFStringRef
	// KCGImagePropertyWebPDictionary is a dictionary of properties related to a WebP container.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyWebPDictionary
	KCGImagePropertyWebPDictionary string
	// KCGImagePropertyWebPDictionaryRef is the borrowed native CFStringRef for [KCGImagePropertyWebPDictionary].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyWebPDictionaryRef corefoundation.CFStringRef
	// KCGImagePropertyWebPFrameInfoArray is an array of dictionaries that contain timing information for the image sequence.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyWebPFrameInfoArray
	KCGImagePropertyWebPFrameInfoArray string
	// KCGImagePropertyWebPFrameInfoArrayRef is the borrowed native CFStringRef for [KCGImagePropertyWebPFrameInfoArray].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyWebPFrameInfoArrayRef corefoundation.CFStringRef
	// KCGImagePropertyWebPLoopCount is the number of times to play the sequence.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyWebPLoopCount
	KCGImagePropertyWebPLoopCount string
	// KCGImagePropertyWebPLoopCountRef is the borrowed native CFStringRef for [KCGImagePropertyWebPLoopCount].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyWebPLoopCountRef corefoundation.CFStringRef
	// KCGImagePropertyWebPUnclampedDelayTime is the unadjusted number of seconds to wait before displaying the next image in the sequence.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyWebPUnclampedDelayTime
	KCGImagePropertyWebPUnclampedDelayTime string
	// KCGImagePropertyWebPUnclampedDelayTimeRef is the borrowed native CFStringRef for [KCGImagePropertyWebPUnclampedDelayTime].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyWebPUnclampedDelayTimeRef corefoundation.CFStringRef
	// KCGImagePropertyWidth is the width of the image, in the image’s coordinate space.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyWidth
	KCGImagePropertyWidth string
	// KCGImagePropertyWidthRef is the borrowed native CFStringRef for [KCGImagePropertyWidth].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImagePropertyWidthRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImageProviderPreferredTileHeight
	KCGImageProviderPreferredTileHeight string
	// KCGImageProviderPreferredTileHeightRef is the borrowed native CFStringRef for [KCGImageProviderPreferredTileHeight].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImageProviderPreferredTileHeightRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImageProviderPreferredTileWidth
	KCGImageProviderPreferredTileWidth string
	// KCGImageProviderPreferredTileWidthRef is the borrowed native CFStringRef for [KCGImageProviderPreferredTileWidth].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImageProviderPreferredTileWidthRef corefoundation.CFStringRef
	// KCGImageSourceCreateThumbnailFromImageAlways is a Boolean value that indicates whether to always create a thumbnail image.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImageSourceCreateThumbnailFromImageAlways
	KCGImageSourceCreateThumbnailFromImageAlways string
	// KCGImageSourceCreateThumbnailFromImageAlwaysRef is the borrowed native CFStringRef for [KCGImageSourceCreateThumbnailFromImageAlways].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImageSourceCreateThumbnailFromImageAlwaysRef corefoundation.CFStringRef
	// KCGImageSourceCreateThumbnailFromImageIfAbsent is a Boolean value that indicates whether to create a thumbnail image automatically if the data source doesn’t contain one.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImageSourceCreateThumbnailFromImageIfAbsent
	KCGImageSourceCreateThumbnailFromImageIfAbsent string
	// KCGImageSourceCreateThumbnailFromImageIfAbsentRef is the borrowed native CFStringRef for [KCGImageSourceCreateThumbnailFromImageIfAbsent].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImageSourceCreateThumbnailFromImageIfAbsentRef corefoundation.CFStringRef
	// KCGImageSourceCreateThumbnailWithTransform is a Boolean value that indicates whether to rotate and scale the thumbnail image to match the image’s orientation and aspect ratio.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImageSourceCreateThumbnailWithTransform
	KCGImageSourceCreateThumbnailWithTransform string
	// KCGImageSourceCreateThumbnailWithTransformRef is the borrowed native CFStringRef for [KCGImageSourceCreateThumbnailWithTransform].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImageSourceCreateThumbnailWithTransformRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImageSourceDecodeRequest
	KCGImageSourceDecodeRequest string
	// KCGImageSourceDecodeRequestRef is the borrowed native CFStringRef for [KCGImageSourceDecodeRequest].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImageSourceDecodeRequestRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImageSourceDecodeRequestOptions
	KCGImageSourceDecodeRequestOptions string
	// KCGImageSourceDecodeRequestOptionsRef is the borrowed native CFStringRef for [KCGImageSourceDecodeRequestOptions].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImageSourceDecodeRequestOptionsRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImageSourceDecodeToHDR
	KCGImageSourceDecodeToHDR string
	// KCGImageSourceDecodeToHDRRef is the borrowed native CFStringRef for [KCGImageSourceDecodeToHDR].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImageSourceDecodeToHDRRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImageSourceDecodeToSDR
	KCGImageSourceDecodeToSDR string
	// KCGImageSourceDecodeToSDRRef is the borrowed native CFStringRef for [KCGImageSourceDecodeToSDR].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImageSourceDecodeToSDRRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kCGImageSourceGenerateImageSpecificLumaScaling
	KCGImageSourceGenerateImageSpecificLumaScaling string
	// KCGImageSourceGenerateImageSpecificLumaScalingRef is the borrowed native CFStringRef for [KCGImageSourceGenerateImageSpecificLumaScaling].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImageSourceGenerateImageSpecificLumaScalingRef corefoundation.CFStringRef
	// KCGImageSourceShouldAllowFloat is a Boolean that indicates whether to use floating-point values in returned images.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImageSourceShouldAllowFloat
	KCGImageSourceShouldAllowFloat string
	// KCGImageSourceShouldAllowFloatRef is the borrowed native CFStringRef for [KCGImageSourceShouldAllowFloat].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImageSourceShouldAllowFloatRef corefoundation.CFStringRef
	// KCGImageSourceShouldCache is a Boolean value that indicates whether to cache the decoded image.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImageSourceShouldCache
	KCGImageSourceShouldCache string
	// KCGImageSourceShouldCacheRef is the borrowed native CFStringRef for [KCGImageSourceShouldCache].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImageSourceShouldCacheRef corefoundation.CFStringRef
	// KCGImageSourceShouldCacheImmediately is a Boolean value that indicates whether image decoding and caching happens at image creation time.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImageSourceShouldCacheImmediately
	KCGImageSourceShouldCacheImmediately string
	// KCGImageSourceShouldCacheImmediatelyRef is the borrowed native CFStringRef for [KCGImageSourceShouldCacheImmediately].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImageSourceShouldCacheImmediatelyRef corefoundation.CFStringRef
	// KCGImageSourceSubsampleFactor is the factor by which to scale down any returned images.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImageSourceSubsampleFactor
	KCGImageSourceSubsampleFactor string
	// KCGImageSourceSubsampleFactorRef is the borrowed native CFStringRef for [KCGImageSourceSubsampleFactor].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImageSourceSubsampleFactorRef corefoundation.CFStringRef
	// KCGImageSourceThumbnailMaxPixelSize is the maximum width and height of a thumbnail image, specified in pixels.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImageSourceThumbnailMaxPixelSize
	KCGImageSourceThumbnailMaxPixelSize string
	// KCGImageSourceThumbnailMaxPixelSizeRef is the borrowed native CFStringRef for [KCGImageSourceThumbnailMaxPixelSize].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImageSourceThumbnailMaxPixelSizeRef corefoundation.CFStringRef
	// KCGImageSourceTypeIdentifierHint is the uniform type identifier that represents your best guess for the image’s type.
	//
	// See: https://developer.apple.com/documentation/ImageIO/kCGImageSourceTypeIdentifierHint
	KCGImageSourceTypeIdentifierHint string
	// KCGImageSourceTypeIdentifierHintRef is the borrowed native CFStringRef for [KCGImageSourceTypeIdentifierHint].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCGImageSourceTypeIdentifierHintRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kIIOCameraExtrinsics_CoordinateSystemID
	KIIOCameraExtrinsics_CoordinateSystemID string
	// KIIOCameraExtrinsics_CoordinateSystemIDRef is the borrowed native CFStringRef for [KIIOCameraExtrinsics_CoordinateSystemID].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KIIOCameraExtrinsics_CoordinateSystemIDRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kIIOCameraExtrinsics_Position
	KIIOCameraExtrinsics_Position string
	// KIIOCameraExtrinsics_PositionRef is the borrowed native CFStringRef for [KIIOCameraExtrinsics_Position].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KIIOCameraExtrinsics_PositionRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kIIOCameraExtrinsics_Rotation
	KIIOCameraExtrinsics_Rotation string
	// KIIOCameraExtrinsics_RotationRef is the borrowed native CFStringRef for [KIIOCameraExtrinsics_Rotation].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KIIOCameraExtrinsics_RotationRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kIIOCameraModelType_GenericPinhole
	KIIOCameraModelType_GenericPinhole string
	// KIIOCameraModelType_GenericPinholeRef is the borrowed native CFStringRef for [KIIOCameraModelType_GenericPinhole].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KIIOCameraModelType_GenericPinholeRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kIIOCameraModelType_SimplifiedPinhole
	KIIOCameraModelType_SimplifiedPinhole string
	// KIIOCameraModelType_SimplifiedPinholeRef is the borrowed native CFStringRef for [KIIOCameraModelType_SimplifiedPinhole].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KIIOCameraModelType_SimplifiedPinholeRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kIIOCameraModel_Intrinsics
	KIIOCameraModel_Intrinsics string
	// KIIOCameraModel_IntrinsicsRef is the borrowed native CFStringRef for [KIIOCameraModel_Intrinsics].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KIIOCameraModel_IntrinsicsRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kIIOCameraModel_ModelType
	KIIOCameraModel_ModelType string
	// KIIOCameraModel_ModelTypeRef is the borrowed native CFStringRef for [KIIOCameraModel_ModelType].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KIIOCameraModel_ModelTypeRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kIIOMetadata_CameraExtrinsicsKey
	KIIOMetadata_CameraExtrinsicsKey string
	// KIIOMetadata_CameraExtrinsicsKeyRef is the borrowed native CFStringRef for [KIIOMetadata_CameraExtrinsicsKey].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KIIOMetadata_CameraExtrinsicsKeyRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kIIOMetadata_CameraModelKey
	KIIOMetadata_CameraModelKey string
	// KIIOMetadata_CameraModelKeyRef is the borrowed native CFStringRef for [KIIOMetadata_CameraModelKey].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KIIOMetadata_CameraModelKeyRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kIIOMonoscopicImageLocation_Center
	KIIOMonoscopicImageLocation_Center string
	// KIIOMonoscopicImageLocation_CenterRef is the borrowed native CFStringRef for [KIIOMonoscopicImageLocation_Center].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KIIOMonoscopicImageLocation_CenterRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kIIOMonoscopicImageLocation_Left
	KIIOMonoscopicImageLocation_Left string
	// KIIOMonoscopicImageLocation_LeftRef is the borrowed native CFStringRef for [KIIOMonoscopicImageLocation_Left].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KIIOMonoscopicImageLocation_LeftRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kIIOMonoscopicImageLocation_Right
	KIIOMonoscopicImageLocation_Right string
	// KIIOMonoscopicImageLocation_RightRef is the borrowed native CFStringRef for [KIIOMonoscopicImageLocation_Right].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KIIOMonoscopicImageLocation_RightRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kIIOMonoscopicImageLocation_Unspecified
	KIIOMonoscopicImageLocation_Unspecified string
	// KIIOMonoscopicImageLocation_UnspecifiedRef is the borrowed native CFStringRef for [KIIOMonoscopicImageLocation_Unspecified].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KIIOMonoscopicImageLocation_UnspecifiedRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kIIOStereoAggressors_Severity
	KIIOStereoAggressors_Severity string
	// KIIOStereoAggressors_SeverityRef is the borrowed native CFStringRef for [KIIOStereoAggressors_Severity].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KIIOStereoAggressors_SeverityRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kIIOStereoAggressors_SubTypeURI
	KIIOStereoAggressors_SubTypeURI string
	// KIIOStereoAggressors_SubTypeURIRef is the borrowed native CFStringRef for [KIIOStereoAggressors_SubTypeURI].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KIIOStereoAggressors_SubTypeURIRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/ImageIO/kIIOStereoAggressors_Type
	KIIOStereoAggressors_Type string
	// KIIOStereoAggressors_TypeRef is the borrowed native CFStringRef for [KIIOStereoAggressors_Type].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KIIOStereoAggressors_TypeRef corefoundation.CFStringRef
)

func init() {
	if frameworkHandle == 0 {
		return
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCFErrorDomainCGImageMetadata"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCFErrorDomainCGImageMetadataRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCFErrorDomainCGImageMetadata = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGComputeHDRStats"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGComputeHDRStatsRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGComputeHDRStats = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImageAnimationDelayTime"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImageAnimationDelayTimeRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImageAnimationDelayTime = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImageAnimationLoopCount"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImageAnimationLoopCountRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImageAnimationLoopCount = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImageAnimationStartIndex"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImageAnimationStartIndexRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImageAnimationStartIndex = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImageAuxiliaryDataInfoColorSpace"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImageAuxiliaryDataInfoColorSpaceRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImageAuxiliaryDataInfoColorSpace = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImageAuxiliaryDataInfoData"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImageAuxiliaryDataInfoDataRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImageAuxiliaryDataInfoData = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImageAuxiliaryDataInfoDataDescription"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImageAuxiliaryDataInfoDataDescriptionRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImageAuxiliaryDataInfoDataDescription = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImageAuxiliaryDataInfoMetadata"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImageAuxiliaryDataInfoMetadataRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImageAuxiliaryDataInfoMetadata = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImageAuxiliaryDataTypeDepth"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImageAuxiliaryDataTypeDepthRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImageAuxiliaryDataTypeDepth = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImageAuxiliaryDataTypeDisparity"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImageAuxiliaryDataTypeDisparityRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImageAuxiliaryDataTypeDisparity = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImageAuxiliaryDataTypeHDRGainMap"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImageAuxiliaryDataTypeHDRGainMapRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImageAuxiliaryDataTypeHDRGainMap = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImageAuxiliaryDataTypeISOGainMap"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImageAuxiliaryDataTypeISOGainMapRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImageAuxiliaryDataTypeISOGainMap = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImageAuxiliaryDataTypePortraitEffectsMatte"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImageAuxiliaryDataTypePortraitEffectsMatteRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImageAuxiliaryDataTypePortraitEffectsMatte = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImageAuxiliaryDataTypeSemanticSegmentationGlassesMatte"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImageAuxiliaryDataTypeSemanticSegmentationGlassesMatteRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImageAuxiliaryDataTypeSemanticSegmentationGlassesMatte = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImageAuxiliaryDataTypeSemanticSegmentationHairMatte"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImageAuxiliaryDataTypeSemanticSegmentationHairMatteRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImageAuxiliaryDataTypeSemanticSegmentationHairMatte = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImageAuxiliaryDataTypeSemanticSegmentationSkinMatte"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImageAuxiliaryDataTypeSemanticSegmentationSkinMatteRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImageAuxiliaryDataTypeSemanticSegmentationSkinMatte = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImageAuxiliaryDataTypeSemanticSegmentationSkyMatte"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImageAuxiliaryDataTypeSemanticSegmentationSkyMatteRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImageAuxiliaryDataTypeSemanticSegmentationSkyMatte = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImageAuxiliaryDataTypeSemanticSegmentationTeethMatte"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImageAuxiliaryDataTypeSemanticSegmentationTeethMatteRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImageAuxiliaryDataTypeSemanticSegmentationTeethMatte = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImageDestinationBackgroundColor"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImageDestinationBackgroundColorRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImageDestinationBackgroundColor = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImageDestinationDateTime"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImageDestinationDateTimeRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImageDestinationDateTime = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImageDestinationEmbedThumbnail"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImageDestinationEmbedThumbnailRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImageDestinationEmbedThumbnail = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImageDestinationEncodeAlternateColorSpace"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImageDestinationEncodeAlternateColorSpaceRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImageDestinationEncodeAlternateColorSpace = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImageDestinationEncodeBaseColorSpace"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImageDestinationEncodeBaseColorSpaceRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImageDestinationEncodeBaseColorSpace = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImageDestinationEncodeBaseIsSDR"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImageDestinationEncodeBaseIsSDRRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImageDestinationEncodeBaseIsSDR = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImageDestinationEncodeBasePixelFormatRequest"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImageDestinationEncodeBasePixelFormatRequestRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImageDestinationEncodeBasePixelFormatRequest = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImageDestinationEncodeGainMapPixelFormatRequest"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImageDestinationEncodeGainMapPixelFormatRequestRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImageDestinationEncodeGainMapPixelFormatRequest = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImageDestinationEncodeGainMapSubsampleFactor"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImageDestinationEncodeGainMapSubsampleFactorRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImageDestinationEncodeGainMapSubsampleFactor = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImageDestinationEncodeGenerateGainMapWithBaseImage"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImageDestinationEncodeGenerateGainMapWithBaseImageRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImageDestinationEncodeGenerateGainMapWithBaseImage = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImageDestinationEncodeIsBaseImage"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImageDestinationEncodeIsBaseImageRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImageDestinationEncodeIsBaseImage = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImageDestinationEncodeRequest"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImageDestinationEncodeRequestRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImageDestinationEncodeRequest = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImageDestinationEncodeRequestOptions"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImageDestinationEncodeRequestOptionsRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImageDestinationEncodeRequestOptions = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImageDestinationEncodeToISOGainmap"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImageDestinationEncodeToISOGainmapRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImageDestinationEncodeToISOGainmap = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImageDestinationEncodeToISOHDR"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImageDestinationEncodeToISOHDRRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImageDestinationEncodeToISOHDR = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImageDestinationEncodeToSDR"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImageDestinationEncodeToSDRRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImageDestinationEncodeToSDR = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImageDestinationEncodeTonemapMode"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImageDestinationEncodeTonemapModeRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImageDestinationEncodeTonemapMode = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImageDestinationImageMaxPixelSize"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImageDestinationImageMaxPixelSizeRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImageDestinationImageMaxPixelSize = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImageDestinationLossyCompressionQuality"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImageDestinationLossyCompressionQualityRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImageDestinationLossyCompressionQuality = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImageDestinationMergeMetadata"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImageDestinationMergeMetadataRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImageDestinationMergeMetadata = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImageDestinationMetadata"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImageDestinationMetadataRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImageDestinationMetadata = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImageDestinationOptimizeColorForSharing"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImageDestinationOptimizeColorForSharingRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImageDestinationOptimizeColorForSharing = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImageDestinationOrientation"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImageDestinationOrientationRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImageDestinationOrientation = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImageDestinationPreserveGainMap"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImageDestinationPreserveGainMapRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImageDestinationPreserveGainMap = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImageMetadataEnumerateRecursively"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImageMetadataEnumerateRecursivelyRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImageMetadataEnumerateRecursively = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImageMetadataNamespaceDublinCore"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImageMetadataNamespaceDublinCoreRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImageMetadataNamespaceDublinCore = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImageMetadataNamespaceExif"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImageMetadataNamespaceExifRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImageMetadataNamespaceExif = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImageMetadataNamespaceExifAux"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImageMetadataNamespaceExifAuxRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImageMetadataNamespaceExifAux = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImageMetadataNamespaceExifEX"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImageMetadataNamespaceExifEXRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImageMetadataNamespaceExifEX = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImageMetadataNamespaceIPTCCore"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImageMetadataNamespaceIPTCCoreRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImageMetadataNamespaceIPTCCore = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImageMetadataNamespaceIPTCExtension"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImageMetadataNamespaceIPTCExtensionRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImageMetadataNamespaceIPTCExtension = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImageMetadataNamespacePhotoshop"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImageMetadataNamespacePhotoshopRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImageMetadataNamespacePhotoshop = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImageMetadataNamespaceTIFF"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImageMetadataNamespaceTIFFRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImageMetadataNamespaceTIFF = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImageMetadataNamespaceXMPBasic"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImageMetadataNamespaceXMPBasicRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImageMetadataNamespaceXMPBasic = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImageMetadataNamespaceXMPRights"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImageMetadataNamespaceXMPRightsRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImageMetadataNamespaceXMPRights = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImageMetadataPrefixDublinCore"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImageMetadataPrefixDublinCoreRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImageMetadataPrefixDublinCore = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImageMetadataPrefixExif"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImageMetadataPrefixExifRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImageMetadataPrefixExif = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImageMetadataPrefixExifAux"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImageMetadataPrefixExifAuxRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImageMetadataPrefixExifAux = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImageMetadataPrefixExifEX"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImageMetadataPrefixExifEXRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImageMetadataPrefixExifEX = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImageMetadataPrefixIPTCCore"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImageMetadataPrefixIPTCCoreRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImageMetadataPrefixIPTCCore = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImageMetadataPrefixIPTCExtension"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImageMetadataPrefixIPTCExtensionRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImageMetadataPrefixIPTCExtension = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImageMetadataPrefixPhotoshop"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImageMetadataPrefixPhotoshopRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImageMetadataPrefixPhotoshop = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImageMetadataPrefixTIFF"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImageMetadataPrefixTIFFRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImageMetadataPrefixTIFF = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImageMetadataPrefixXMPBasic"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImageMetadataPrefixXMPBasicRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImageMetadataPrefixXMPBasic = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImageMetadataPrefixXMPRights"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImageMetadataPrefixXMPRightsRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImageMetadataPrefixXMPRights = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImageMetadataShouldExcludeGPS"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImageMetadataShouldExcludeGPSRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImageMetadataShouldExcludeGPS = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImageMetadataShouldExcludeXMP"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImageMetadataShouldExcludeXMPRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImageMetadataShouldExcludeXMP = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImageProperty8BIMDictionary"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImageProperty8BIMDictionaryRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImageProperty8BIMDictionary = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImageProperty8BIMLayerNames"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImageProperty8BIMLayerNamesRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImageProperty8BIMLayerNames = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImageProperty8BIMVersion"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImageProperty8BIMVersionRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImageProperty8BIMVersion = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyAPNGCanvasPixelHeight"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyAPNGCanvasPixelHeightRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyAPNGCanvasPixelHeight = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyAPNGCanvasPixelWidth"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyAPNGCanvasPixelWidthRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyAPNGCanvasPixelWidth = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyAPNGDelayTime"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyAPNGDelayTimeRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyAPNGDelayTime = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyAPNGFrameInfoArray"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyAPNGFrameInfoArrayRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyAPNGFrameInfoArray = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyAPNGLoopCount"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyAPNGLoopCountRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyAPNGLoopCount = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyAPNGUnclampedDelayTime"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyAPNGUnclampedDelayTimeRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyAPNGUnclampedDelayTime = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyASTCBlockSize"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyASTCBlockSizeRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyASTCBlockSize = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyASTCBlockSize4x4"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyASTCBlockSize4x4Ref = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyASTCBlockSize4x4 = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyASTCBlockSize8x8"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyASTCBlockSize8x8Ref = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyASTCBlockSize8x8 = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyASTCEncoder"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyASTCEncoderRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyASTCEncoder = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyAVISDictionary"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyAVISDictionaryRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyAVISDictionary = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyAuxiliaryData"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyAuxiliaryDataRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyAuxiliaryData = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyAuxiliaryDataType"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyAuxiliaryDataTypeRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyAuxiliaryDataType = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyBCEncoder"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyBCEncoderRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyBCEncoder = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyBCFormat"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyBCFormatRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyBCFormat = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyBytesPerRow"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyBytesPerRowRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyBytesPerRow = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyCIFFCameraSerialNumber"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyCIFFCameraSerialNumberRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyCIFFCameraSerialNumber = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyCIFFContinuousDrive"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyCIFFContinuousDriveRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyCIFFContinuousDrive = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyCIFFDescription"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyCIFFDescriptionRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyCIFFDescription = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyCIFFDictionary"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyCIFFDictionaryRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyCIFFDictionary = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyCIFFFirmware"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyCIFFFirmwareRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyCIFFFirmware = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyCIFFFlashExposureComp"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyCIFFFlashExposureCompRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyCIFFFlashExposureComp = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyCIFFFocusMode"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyCIFFFocusModeRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyCIFFFocusMode = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyCIFFImageFileName"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyCIFFImageFileNameRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyCIFFImageFileName = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyCIFFImageName"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyCIFFImageNameRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyCIFFImageName = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyCIFFImageSerialNumber"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyCIFFImageSerialNumberRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyCIFFImageSerialNumber = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyCIFFLensMaxMM"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyCIFFLensMaxMMRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyCIFFLensMaxMM = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyCIFFLensMinMM"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyCIFFLensMinMMRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyCIFFLensMinMM = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyCIFFLensModel"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyCIFFLensModelRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyCIFFLensModel = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyCIFFMeasuredEV"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyCIFFMeasuredEVRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyCIFFMeasuredEV = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyCIFFMeteringMode"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyCIFFMeteringModeRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyCIFFMeteringMode = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyCIFFOwnerName"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyCIFFOwnerNameRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyCIFFOwnerName = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyCIFFRecordID"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyCIFFRecordIDRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyCIFFRecordID = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyCIFFReleaseMethod"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyCIFFReleaseMethodRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyCIFFReleaseMethod = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyCIFFReleaseTiming"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyCIFFReleaseTimingRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyCIFFReleaseTiming = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyCIFFSelfTimingTime"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyCIFFSelfTimingTimeRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyCIFFSelfTimingTime = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyCIFFShootingMode"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyCIFFShootingModeRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyCIFFShootingMode = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyCIFFWhiteBalanceIndex"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyCIFFWhiteBalanceIndexRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyCIFFWhiteBalanceIndex = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyColorModel"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyColorModelRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyColorModel = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyColorModelCMYK"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyColorModelCMYKRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyColorModelCMYK = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyColorModelGray"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyColorModelGrayRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyColorModelGray = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyColorModelLab"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyColorModelLabRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyColorModelLab = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyColorModelRGB"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyColorModelRGBRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyColorModelRGB = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyDNGActiveArea"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyDNGActiveAreaRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyDNGActiveArea = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyDNGAnalogBalance"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyDNGAnalogBalanceRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyDNGAnalogBalance = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyDNGAntiAliasStrength"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyDNGAntiAliasStrengthRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyDNGAntiAliasStrength = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyDNGAsShotICCProfile"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyDNGAsShotICCProfileRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyDNGAsShotICCProfile = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyDNGAsShotNeutral"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyDNGAsShotNeutralRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyDNGAsShotNeutral = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyDNGAsShotPreProfileMatrix"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyDNGAsShotPreProfileMatrixRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyDNGAsShotPreProfileMatrix = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyDNGAsShotProfileName"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyDNGAsShotProfileNameRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyDNGAsShotProfileName = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyDNGAsShotWhiteXY"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyDNGAsShotWhiteXYRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyDNGAsShotWhiteXY = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyDNGBackwardVersion"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyDNGBackwardVersionRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyDNGBackwardVersion = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyDNGBaselineExposure"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyDNGBaselineExposureRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyDNGBaselineExposure = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyDNGBaselineExposureOffset"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyDNGBaselineExposureOffsetRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyDNGBaselineExposureOffset = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyDNGBaselineNoise"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyDNGBaselineNoiseRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyDNGBaselineNoise = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyDNGBaselineSharpness"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyDNGBaselineSharpnessRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyDNGBaselineSharpness = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyDNGBayerGreenSplit"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyDNGBayerGreenSplitRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyDNGBayerGreenSplit = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyDNGBestQualityScale"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyDNGBestQualityScaleRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyDNGBestQualityScale = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyDNGBlackLevel"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyDNGBlackLevelRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyDNGBlackLevel = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyDNGBlackLevelDeltaH"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyDNGBlackLevelDeltaHRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyDNGBlackLevelDeltaH = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyDNGBlackLevelDeltaV"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyDNGBlackLevelDeltaVRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyDNGBlackLevelDeltaV = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyDNGBlackLevelRepeatDim"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyDNGBlackLevelRepeatDimRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyDNGBlackLevelRepeatDim = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyDNGCFALayout"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyDNGCFALayoutRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyDNGCFALayout = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyDNGCFAPlaneColor"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyDNGCFAPlaneColorRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyDNGCFAPlaneColor = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyDNGCalibrationIlluminant1"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyDNGCalibrationIlluminant1Ref = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyDNGCalibrationIlluminant1 = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyDNGCalibrationIlluminant2"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyDNGCalibrationIlluminant2Ref = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyDNGCalibrationIlluminant2 = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyDNGCameraCalibration1"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyDNGCameraCalibration1Ref = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyDNGCameraCalibration1 = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyDNGCameraCalibration2"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyDNGCameraCalibration2Ref = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyDNGCameraCalibration2 = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyDNGCameraCalibrationSignature"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyDNGCameraCalibrationSignatureRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyDNGCameraCalibrationSignature = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyDNGCameraSerialNumber"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyDNGCameraSerialNumberRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyDNGCameraSerialNumber = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyDNGChromaBlurRadius"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyDNGChromaBlurRadiusRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyDNGChromaBlurRadius = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyDNGColorMatrix1"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyDNGColorMatrix1Ref = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyDNGColorMatrix1 = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyDNGColorMatrix2"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyDNGColorMatrix2Ref = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyDNGColorMatrix2 = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyDNGColorimetricReference"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyDNGColorimetricReferenceRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyDNGColorimetricReference = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyDNGCurrentICCProfile"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyDNGCurrentICCProfileRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyDNGCurrentICCProfile = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyDNGCurrentPreProfileMatrix"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyDNGCurrentPreProfileMatrixRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyDNGCurrentPreProfileMatrix = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyDNGDefaultBlackRender"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyDNGDefaultBlackRenderRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyDNGDefaultBlackRender = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyDNGDefaultCropOrigin"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyDNGDefaultCropOriginRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyDNGDefaultCropOrigin = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyDNGDefaultCropSize"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyDNGDefaultCropSizeRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyDNGDefaultCropSize = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyDNGDefaultScale"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyDNGDefaultScaleRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyDNGDefaultScale = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyDNGDefaultUserCrop"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyDNGDefaultUserCropRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyDNGDefaultUserCrop = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyDNGDictionary"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyDNGDictionaryRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyDNGDictionary = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyDNGExtraCameraProfiles"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyDNGExtraCameraProfilesRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyDNGExtraCameraProfiles = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyDNGFixVignetteRadial"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyDNGFixVignetteRadialRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyDNGFixVignetteRadial = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyDNGForwardMatrix1"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyDNGForwardMatrix1Ref = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyDNGForwardMatrix1 = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyDNGForwardMatrix2"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyDNGForwardMatrix2Ref = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyDNGForwardMatrix2 = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyDNGLensInfo"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyDNGLensInfoRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyDNGLensInfo = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyDNGLinearResponseLimit"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyDNGLinearResponseLimitRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyDNGLinearResponseLimit = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyDNGLinearizationTable"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyDNGLinearizationTableRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyDNGLinearizationTable = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyDNGLocalizedCameraModel"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyDNGLocalizedCameraModelRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyDNGLocalizedCameraModel = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyDNGMakerNoteSafety"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyDNGMakerNoteSafetyRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyDNGMakerNoteSafety = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyDNGMaskedAreas"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyDNGMaskedAreasRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyDNGMaskedAreas = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyDNGNewRawImageDigest"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyDNGNewRawImageDigestRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyDNGNewRawImageDigest = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyDNGNoiseProfile"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyDNGNoiseProfileRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyDNGNoiseProfile = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyDNGNoiseReductionApplied"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyDNGNoiseReductionAppliedRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyDNGNoiseReductionApplied = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyDNGOpcodeList1"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyDNGOpcodeList1Ref = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyDNGOpcodeList1 = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyDNGOpcodeList2"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyDNGOpcodeList2Ref = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyDNGOpcodeList2 = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyDNGOpcodeList3"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyDNGOpcodeList3Ref = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyDNGOpcodeList3 = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyDNGOriginalBestQualityFinalSize"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyDNGOriginalBestQualityFinalSizeRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyDNGOriginalBestQualityFinalSize = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyDNGOriginalDefaultCropSize"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyDNGOriginalDefaultCropSizeRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyDNGOriginalDefaultCropSize = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyDNGOriginalDefaultFinalSize"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyDNGOriginalDefaultFinalSizeRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyDNGOriginalDefaultFinalSize = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyDNGOriginalRawFileData"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyDNGOriginalRawFileDataRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyDNGOriginalRawFileData = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyDNGOriginalRawFileDigest"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyDNGOriginalRawFileDigestRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyDNGOriginalRawFileDigest = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyDNGOriginalRawFileName"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyDNGOriginalRawFileNameRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyDNGOriginalRawFileName = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyDNGPreviewApplicationName"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyDNGPreviewApplicationNameRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyDNGPreviewApplicationName = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyDNGPreviewApplicationVersion"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyDNGPreviewApplicationVersionRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyDNGPreviewApplicationVersion = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyDNGPreviewColorSpace"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyDNGPreviewColorSpaceRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyDNGPreviewColorSpace = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyDNGPreviewDateTime"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyDNGPreviewDateTimeRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyDNGPreviewDateTime = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyDNGPreviewSettingsDigest"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyDNGPreviewSettingsDigestRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyDNGPreviewSettingsDigest = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyDNGPreviewSettingsName"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyDNGPreviewSettingsNameRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyDNGPreviewSettingsName = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyDNGPrivateData"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyDNGPrivateDataRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyDNGPrivateData = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyDNGProfileCalibrationSignature"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyDNGProfileCalibrationSignatureRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyDNGProfileCalibrationSignature = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyDNGProfileCopyright"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyDNGProfileCopyrightRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyDNGProfileCopyright = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyDNGProfileEmbedPolicy"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyDNGProfileEmbedPolicyRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyDNGProfileEmbedPolicy = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyDNGProfileHueSatMapData1"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyDNGProfileHueSatMapData1Ref = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyDNGProfileHueSatMapData1 = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyDNGProfileHueSatMapData2"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyDNGProfileHueSatMapData2Ref = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyDNGProfileHueSatMapData2 = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyDNGProfileHueSatMapDims"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyDNGProfileHueSatMapDimsRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyDNGProfileHueSatMapDims = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyDNGProfileHueSatMapEncoding"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyDNGProfileHueSatMapEncodingRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyDNGProfileHueSatMapEncoding = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyDNGProfileLookTableData"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyDNGProfileLookTableDataRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyDNGProfileLookTableData = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyDNGProfileLookTableDims"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyDNGProfileLookTableDimsRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyDNGProfileLookTableDims = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyDNGProfileLookTableEncoding"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyDNGProfileLookTableEncodingRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyDNGProfileLookTableEncoding = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyDNGProfileName"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyDNGProfileNameRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyDNGProfileName = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyDNGProfileToneCurve"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyDNGProfileToneCurveRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyDNGProfileToneCurve = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyDNGRawDataUniqueID"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyDNGRawDataUniqueIDRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyDNGRawDataUniqueID = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyDNGRawImageDigest"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyDNGRawImageDigestRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyDNGRawImageDigest = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyDNGRawToPreviewGain"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyDNGRawToPreviewGainRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyDNGRawToPreviewGain = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyDNGReductionMatrix1"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyDNGReductionMatrix1Ref = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyDNGReductionMatrix1 = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyDNGReductionMatrix2"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyDNGReductionMatrix2Ref = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyDNGReductionMatrix2 = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyDNGRowInterleaveFactor"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyDNGRowInterleaveFactorRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyDNGRowInterleaveFactor = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyDNGShadowScale"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyDNGShadowScaleRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyDNGShadowScale = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyDNGSubTileBlockSize"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyDNGSubTileBlockSizeRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyDNGSubTileBlockSize = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyDNGUniqueCameraModel"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyDNGUniqueCameraModelRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyDNGUniqueCameraModel = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyDNGVersion"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyDNGVersionRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyDNGVersion = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyDNGWarpFisheye"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyDNGWarpFisheyeRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyDNGWarpFisheye = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyDNGWarpRectilinear"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyDNGWarpRectilinearRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyDNGWarpRectilinear = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyDNGWhiteLevel"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyDNGWhiteLevelRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyDNGWhiteLevel = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyDPIHeight"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyDPIHeightRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyDPIHeight = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyDPIWidth"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyDPIWidthRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyDPIWidth = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyDepth"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyDepthRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyDepth = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyEncoder"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyEncoderRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyEncoder = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyExifApertureValue"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyExifApertureValueRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyExifApertureValue = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyExifAuxDictionary"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyExifAuxDictionaryRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyExifAuxDictionary = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyExifAuxFirmware"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyExifAuxFirmwareRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyExifAuxFirmware = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyExifAuxFlashCompensation"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyExifAuxFlashCompensationRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyExifAuxFlashCompensation = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyExifAuxImageNumber"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyExifAuxImageNumberRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyExifAuxImageNumber = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyExifAuxLensID"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyExifAuxLensIDRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyExifAuxLensID = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyExifAuxLensInfo"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyExifAuxLensInfoRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyExifAuxLensInfo = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyExifAuxLensModel"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyExifAuxLensModelRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyExifAuxLensModel = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyExifAuxLensSerialNumber"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyExifAuxLensSerialNumberRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyExifAuxLensSerialNumber = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyExifAuxOwnerName"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyExifAuxOwnerNameRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyExifAuxOwnerName = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyExifAuxSerialNumber"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyExifAuxSerialNumberRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyExifAuxSerialNumber = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyExifBodySerialNumber"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyExifBodySerialNumberRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyExifBodySerialNumber = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyExifBrightnessValue"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyExifBrightnessValueRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyExifBrightnessValue = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyExifCFAPattern"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyExifCFAPatternRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyExifCFAPattern = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyExifCameraOwnerName"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyExifCameraOwnerNameRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyExifCameraOwnerName = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyExifColorSpace"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyExifColorSpaceRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyExifColorSpace = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyExifComponentsConfiguration"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyExifComponentsConfigurationRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyExifComponentsConfiguration = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyExifCompositeImage"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyExifCompositeImageRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyExifCompositeImage = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyExifCompressedBitsPerPixel"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyExifCompressedBitsPerPixelRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyExifCompressedBitsPerPixel = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyExifContrast"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyExifContrastRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyExifContrast = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyExifCustomRendered"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyExifCustomRenderedRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyExifCustomRendered = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyExifDateTimeDigitized"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyExifDateTimeDigitizedRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyExifDateTimeDigitized = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyExifDateTimeOriginal"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyExifDateTimeOriginalRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyExifDateTimeOriginal = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyExifDeviceSettingDescription"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyExifDeviceSettingDescriptionRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyExifDeviceSettingDescription = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyExifDictionary"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyExifDictionaryRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyExifDictionary = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyExifDigitalZoomRatio"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyExifDigitalZoomRatioRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyExifDigitalZoomRatio = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyExifExposureBiasValue"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyExifExposureBiasValueRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyExifExposureBiasValue = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyExifExposureIndex"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyExifExposureIndexRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyExifExposureIndex = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyExifExposureMode"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyExifExposureModeRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyExifExposureMode = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyExifExposureProgram"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyExifExposureProgramRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyExifExposureProgram = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyExifExposureTime"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyExifExposureTimeRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyExifExposureTime = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyExifFNumber"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyExifFNumberRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyExifFNumber = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyExifFileSource"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyExifFileSourceRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyExifFileSource = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyExifFlash"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyExifFlashRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyExifFlash = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyExifFlashEnergy"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyExifFlashEnergyRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyExifFlashEnergy = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyExifFlashPixVersion"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyExifFlashPixVersionRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyExifFlashPixVersion = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyExifFocalLenIn35mmFilm"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyExifFocalLenIn35mmFilmRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyExifFocalLenIn35mmFilm = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyExifFocalLength"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyExifFocalLengthRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyExifFocalLength = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyExifFocalPlaneResolutionUnit"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyExifFocalPlaneResolutionUnitRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyExifFocalPlaneResolutionUnit = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyExifFocalPlaneXResolution"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyExifFocalPlaneXResolutionRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyExifFocalPlaneXResolution = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyExifFocalPlaneYResolution"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyExifFocalPlaneYResolutionRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyExifFocalPlaneYResolution = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyExifGainControl"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyExifGainControlRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyExifGainControl = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyExifGamma"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyExifGammaRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyExifGamma = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyExifISOSpeed"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyExifISOSpeedRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyExifISOSpeed = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyExifISOSpeedLatitudeyyy"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyExifISOSpeedLatitudeyyyRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyExifISOSpeedLatitudeyyy = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyExifISOSpeedLatitudezzz"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyExifISOSpeedLatitudezzzRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyExifISOSpeedLatitudezzz = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyExifISOSpeedRatings"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyExifISOSpeedRatingsRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyExifISOSpeedRatings = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyExifImageUniqueID"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyExifImageUniqueIDRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyExifImageUniqueID = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyExifLensMake"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyExifLensMakeRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyExifLensMake = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyExifLensModel"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyExifLensModelRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyExifLensModel = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyExifLensSerialNumber"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyExifLensSerialNumberRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyExifLensSerialNumber = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyExifLensSpecification"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyExifLensSpecificationRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyExifLensSpecification = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyExifLightSource"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyExifLightSourceRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyExifLightSource = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyExifMakerNote"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyExifMakerNoteRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyExifMakerNote = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyExifMaxApertureValue"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyExifMaxApertureValueRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyExifMaxApertureValue = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyExifMeteringMode"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyExifMeteringModeRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyExifMeteringMode = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyExifOECF"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyExifOECFRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyExifOECF = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyExifOffsetTime"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyExifOffsetTimeRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyExifOffsetTime = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyExifOffsetTimeDigitized"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyExifOffsetTimeDigitizedRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyExifOffsetTimeDigitized = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyExifOffsetTimeOriginal"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyExifOffsetTimeOriginalRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyExifOffsetTimeOriginal = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyExifPixelXDimension"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyExifPixelXDimensionRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyExifPixelXDimension = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyExifPixelYDimension"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyExifPixelYDimensionRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyExifPixelYDimension = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyExifRecommendedExposureIndex"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyExifRecommendedExposureIndexRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyExifRecommendedExposureIndex = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyExifRelatedSoundFile"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyExifRelatedSoundFileRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyExifRelatedSoundFile = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyExifSaturation"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyExifSaturationRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyExifSaturation = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyExifSceneCaptureType"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyExifSceneCaptureTypeRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyExifSceneCaptureType = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyExifSceneType"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyExifSceneTypeRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyExifSceneType = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyExifSensingMethod"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyExifSensingMethodRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyExifSensingMethod = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyExifSensitivityType"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyExifSensitivityTypeRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyExifSensitivityType = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyExifSharpness"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyExifSharpnessRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyExifSharpness = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyExifShutterSpeedValue"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyExifShutterSpeedValueRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyExifShutterSpeedValue = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyExifSourceExposureTimesOfCompositeImage"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyExifSourceExposureTimesOfCompositeImageRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyExifSourceExposureTimesOfCompositeImage = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyExifSourceImageNumberOfCompositeImage"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyExifSourceImageNumberOfCompositeImageRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyExifSourceImageNumberOfCompositeImage = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyExifSpatialFrequencyResponse"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyExifSpatialFrequencyResponseRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyExifSpatialFrequencyResponse = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyExifSpectralSensitivity"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyExifSpectralSensitivityRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyExifSpectralSensitivity = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyExifStandardOutputSensitivity"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyExifStandardOutputSensitivityRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyExifStandardOutputSensitivity = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyExifSubjectArea"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyExifSubjectAreaRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyExifSubjectArea = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyExifSubjectDistRange"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyExifSubjectDistRangeRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyExifSubjectDistRange = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyExifSubjectDistance"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyExifSubjectDistanceRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyExifSubjectDistance = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyExifSubjectLocation"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyExifSubjectLocationRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyExifSubjectLocation = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyExifSubsecTime"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyExifSubsecTimeRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyExifSubsecTime = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyExifSubsecTimeDigitized"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyExifSubsecTimeDigitizedRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyExifSubsecTimeDigitized = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyExifSubsecTimeOrginal"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyExifSubsecTimeOrginalRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyExifSubsecTimeOrginal = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyExifSubsecTimeOriginal"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyExifSubsecTimeOriginalRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyExifSubsecTimeOriginal = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyExifUserComment"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyExifUserCommentRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyExifUserComment = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyExifVersion"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyExifVersionRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyExifVersion = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyExifWhiteBalance"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyExifWhiteBalanceRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyExifWhiteBalance = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyFileContentsDictionary"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyFileContentsDictionaryRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyFileContentsDictionary = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyFileSize"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyFileSizeRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyFileSize = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyGIFCanvasPixelHeight"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyGIFCanvasPixelHeightRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyGIFCanvasPixelHeight = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyGIFCanvasPixelWidth"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyGIFCanvasPixelWidthRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyGIFCanvasPixelWidth = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyGIFDelayTime"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyGIFDelayTimeRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyGIFDelayTime = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyGIFDictionary"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyGIFDictionaryRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyGIFDictionary = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyGIFFrameInfoArray"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyGIFFrameInfoArrayRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyGIFFrameInfoArray = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyGIFHasGlobalColorMap"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyGIFHasGlobalColorMapRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyGIFHasGlobalColorMap = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyGIFImageColorMap"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyGIFImageColorMapRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyGIFImageColorMap = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyGIFLoopCount"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyGIFLoopCountRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyGIFLoopCount = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyGIFUnclampedDelayTime"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyGIFUnclampedDelayTimeRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyGIFUnclampedDelayTime = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyGPSAltitude"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyGPSAltitude = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyGPSAltitudeRef"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyGPSAltitudeRefRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyGPSAltitudeRef = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyGPSAreaInformation"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyGPSAreaInformationRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyGPSAreaInformation = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyGPSDOP"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyGPSDOPRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyGPSDOP = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyGPSDateStamp"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyGPSDateStampRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyGPSDateStamp = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyGPSDestBearing"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyGPSDestBearing = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyGPSDestBearingRef"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyGPSDestBearingRefRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyGPSDestBearingRef = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyGPSDestDistance"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyGPSDestDistance = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyGPSDestDistanceRef"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyGPSDestDistanceRefRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyGPSDestDistanceRef = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyGPSDestLatitude"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyGPSDestLatitude = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyGPSDestLatitudeRef"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyGPSDestLatitudeRefRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyGPSDestLatitudeRef = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyGPSDestLongitude"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyGPSDestLongitude = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyGPSDestLongitudeRef"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyGPSDestLongitudeRefRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyGPSDestLongitudeRef = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyGPSDictionary"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyGPSDictionaryRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyGPSDictionary = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyGPSDifferental"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyGPSDifferentalRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyGPSDifferental = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyGPSHPositioningError"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyGPSHPositioningErrorRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyGPSHPositioningError = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyGPSImgDirection"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyGPSImgDirection = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyGPSImgDirectionRef"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyGPSImgDirectionRefRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyGPSImgDirectionRef = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyGPSLatitude"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyGPSLatitude = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyGPSLatitudeRef"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyGPSLatitudeRefRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyGPSLatitudeRef = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyGPSLongitude"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyGPSLongitude = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyGPSLongitudeRef"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyGPSLongitudeRefRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyGPSLongitudeRef = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyGPSMapDatum"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyGPSMapDatumRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyGPSMapDatum = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyGPSMeasureMode"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyGPSMeasureModeRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyGPSMeasureMode = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyGPSProcessingMethod"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyGPSProcessingMethodRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyGPSProcessingMethod = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyGPSSatellites"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyGPSSatellitesRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyGPSSatellites = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyGPSSpeed"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyGPSSpeed = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyGPSSpeedRef"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyGPSSpeedRefRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyGPSSpeedRef = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyGPSStatus"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyGPSStatusRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyGPSStatus = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyGPSTimeStamp"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyGPSTimeStampRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyGPSTimeStamp = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyGPSTrack"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyGPSTrack = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyGPSTrackRef"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyGPSTrackRefRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyGPSTrackRef = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyGPSVersion"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyGPSVersionRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyGPSVersion = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyGroupImageBaseline"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyGroupImageBaselineRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyGroupImageBaseline = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyGroupImageDisparityAdjustment"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyGroupImageDisparityAdjustmentRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyGroupImageDisparityAdjustment = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyGroupImageIndexLeft"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyGroupImageIndexLeftRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyGroupImageIndexLeft = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyGroupImageIndexMonoscopic"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyGroupImageIndexMonoscopicRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyGroupImageIndexMonoscopic = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyGroupImageIndexRight"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyGroupImageIndexRightRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyGroupImageIndexRight = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyGroupImageIsAlternateImage"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyGroupImageIsAlternateImageRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyGroupImageIsAlternateImage = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyGroupImageIsLeftImage"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyGroupImageIsLeftImageRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyGroupImageIsLeftImage = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyGroupImageIsMonoscopicImage"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyGroupImageIsMonoscopicImageRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyGroupImageIsMonoscopicImage = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyGroupImageIsRightImage"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyGroupImageIsRightImageRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyGroupImageIsRightImage = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyGroupImageStereoAggressors"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyGroupImageStereoAggressorsRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyGroupImageStereoAggressors = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyGroupImagesAlternate"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyGroupImagesAlternateRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyGroupImagesAlternate = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyGroupIndex"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyGroupIndexRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyGroupIndex = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyGroupMonoscopicImageLocation"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyGroupMonoscopicImageLocationRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyGroupMonoscopicImageLocation = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyGroupType"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyGroupTypeRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyGroupType = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyGroupTypeAlternate"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyGroupTypeAlternateRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyGroupTypeAlternate = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyGroupTypeStereoPair"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyGroupTypeStereoPairRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyGroupTypeStereoPair = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyGroups"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyGroupsRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyGroups = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyHEICSCanvasPixelHeight"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyHEICSCanvasPixelHeightRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyHEICSCanvasPixelHeight = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyHEICSCanvasPixelWidth"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyHEICSCanvasPixelWidthRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyHEICSCanvasPixelWidth = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyHEICSDelayTime"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyHEICSDelayTimeRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyHEICSDelayTime = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyHEICSDictionary"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyHEICSDictionaryRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyHEICSDictionary = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyHEICSFrameInfoArray"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyHEICSFrameInfoArrayRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyHEICSFrameInfoArray = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyHEICSLoopCount"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyHEICSLoopCountRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyHEICSLoopCount = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyHEICSUnclampedDelayTime"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyHEICSUnclampedDelayTimeRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyHEICSUnclampedDelayTime = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyHEIFDictionary"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyHEIFDictionaryRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyHEIFDictionary = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyHasAlpha"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyHasAlphaRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyHasAlpha = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyHeight"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyHeightRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyHeight = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCActionAdvised"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCActionAdvisedRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCActionAdvised = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCByline"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCBylineRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCByline = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCBylineTitle"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCBylineTitleRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCBylineTitle = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCCaptionAbstract"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCCaptionAbstractRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCCaptionAbstract = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCCategory"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCCategoryRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCCategory = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCCity"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCCityRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCCity = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCContact"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCContactRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCContact = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCContactInfoAddress"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCContactInfoAddressRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCContactInfoAddress = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCContactInfoCity"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCContactInfoCityRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCContactInfoCity = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCContactInfoCountry"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCContactInfoCountryRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCContactInfoCountry = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCContactInfoEmails"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCContactInfoEmailsRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCContactInfoEmails = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCContactInfoPhones"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCContactInfoPhonesRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCContactInfoPhones = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCContactInfoPostalCode"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCContactInfoPostalCodeRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCContactInfoPostalCode = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCContactInfoStateProvince"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCContactInfoStateProvinceRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCContactInfoStateProvince = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCContactInfoWebURLs"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCContactInfoWebURLsRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCContactInfoWebURLs = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCContentLocationCode"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCContentLocationCodeRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCContentLocationCode = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCContentLocationName"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCContentLocationNameRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCContentLocationName = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCCopyrightNotice"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCCopyrightNoticeRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCCopyrightNotice = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCCountryPrimaryLocationCode"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCCountryPrimaryLocationCodeRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCCountryPrimaryLocationCode = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCCountryPrimaryLocationName"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCCountryPrimaryLocationNameRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCCountryPrimaryLocationName = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCCreatorContactInfo"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCCreatorContactInfoRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCCreatorContactInfo = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCCredit"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCCreditRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCCredit = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCDateCreated"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCDateCreatedRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCDateCreated = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCDictionary"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCDictionaryRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCDictionary = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCDigitalCreationDate"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCDigitalCreationDateRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCDigitalCreationDate = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCDigitalCreationTime"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCDigitalCreationTimeRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCDigitalCreationTime = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCEditStatus"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCEditStatusRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCEditStatus = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCEditorialUpdate"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCEditorialUpdateRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCEditorialUpdate = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExpirationDate"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExpirationDateRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExpirationDate = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExpirationTime"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExpirationTimeRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExpirationTime = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtAboutCvTerm"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtAboutCvTermRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtAboutCvTerm = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtAboutCvTermCvId"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtAboutCvTermCvIdRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtAboutCvTermCvId = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtAboutCvTermId"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtAboutCvTermIdRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtAboutCvTermId = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtAboutCvTermName"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtAboutCvTermNameRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtAboutCvTermName = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtAboutCvTermRefinedAbout"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtAboutCvTermRefinedAboutRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtAboutCvTermRefinedAbout = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtAddlModelInfo"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtAddlModelInfoRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtAddlModelInfo = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtArtworkCircaDateCreated"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtArtworkCircaDateCreatedRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtArtworkCircaDateCreated = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtArtworkContentDescription"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtArtworkContentDescriptionRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtArtworkContentDescription = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtArtworkContributionDescription"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtArtworkContributionDescriptionRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtArtworkContributionDescription = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtArtworkCopyrightNotice"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtArtworkCopyrightNoticeRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtArtworkCopyrightNotice = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtArtworkCopyrightOwnerID"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtArtworkCopyrightOwnerIDRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtArtworkCopyrightOwnerID = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtArtworkCopyrightOwnerName"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtArtworkCopyrightOwnerNameRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtArtworkCopyrightOwnerName = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtArtworkCreator"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtArtworkCreatorRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtArtworkCreator = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtArtworkCreatorID"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtArtworkCreatorIDRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtArtworkCreatorID = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtArtworkDateCreated"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtArtworkDateCreatedRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtArtworkDateCreated = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtArtworkLicensorID"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtArtworkLicensorIDRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtArtworkLicensorID = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtArtworkLicensorName"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtArtworkLicensorNameRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtArtworkLicensorName = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtArtworkOrObject"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtArtworkOrObjectRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtArtworkOrObject = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtArtworkPhysicalDescription"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtArtworkPhysicalDescriptionRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtArtworkPhysicalDescription = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtArtworkSource"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtArtworkSourceRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtArtworkSource = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtArtworkSourceInvURL"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtArtworkSourceInvURLRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtArtworkSourceInvURL = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtArtworkSourceInventoryNo"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtArtworkSourceInventoryNoRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtArtworkSourceInventoryNo = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtArtworkStylePeriod"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtArtworkStylePeriodRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtArtworkStylePeriod = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtArtworkTitle"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtArtworkTitleRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtArtworkTitle = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtAudioBitrate"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtAudioBitrateRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtAudioBitrate = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtAudioBitrateMode"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtAudioBitrateModeRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtAudioBitrateMode = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtAudioChannelCount"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtAudioChannelCountRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtAudioChannelCount = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtCircaDateCreated"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtCircaDateCreatedRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtCircaDateCreated = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtContainerFormat"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtContainerFormatRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtContainerFormat = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtContainerFormatIdentifier"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtContainerFormatIdentifierRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtContainerFormatIdentifier = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtContainerFormatName"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtContainerFormatNameRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtContainerFormatName = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtContributor"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtContributorRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtContributor = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtContributorIdentifier"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtContributorIdentifierRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtContributorIdentifier = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtContributorName"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtContributorNameRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtContributorName = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtContributorRole"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtContributorRoleRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtContributorRole = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtControlledVocabularyTerm"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtControlledVocabularyTermRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtControlledVocabularyTerm = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtCopyrightYear"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtCopyrightYearRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtCopyrightYear = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtCreator"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtCreatorRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtCreator = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtCreatorIdentifier"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtCreatorIdentifierRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtCreatorIdentifier = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtCreatorName"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtCreatorNameRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtCreatorName = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtCreatorRole"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtCreatorRoleRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtCreatorRole = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtDataOnScreen"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtDataOnScreenRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtDataOnScreen = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtDataOnScreenRegion"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtDataOnScreenRegionRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtDataOnScreenRegion = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtDataOnScreenRegionD"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtDataOnScreenRegionDRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtDataOnScreenRegionD = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtDataOnScreenRegionH"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtDataOnScreenRegionHRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtDataOnScreenRegionH = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtDataOnScreenRegionText"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtDataOnScreenRegionTextRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtDataOnScreenRegionText = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtDataOnScreenRegionUnit"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtDataOnScreenRegionUnitRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtDataOnScreenRegionUnit = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtDataOnScreenRegionW"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtDataOnScreenRegionWRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtDataOnScreenRegionW = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtDataOnScreenRegionX"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtDataOnScreenRegionXRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtDataOnScreenRegionX = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtDataOnScreenRegionY"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtDataOnScreenRegionYRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtDataOnScreenRegionY = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtDigitalImageGUID"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtDigitalImageGUIDRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtDigitalImageGUID = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtDigitalSourceFileType"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtDigitalSourceFileTypeRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtDigitalSourceFileType = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtDigitalSourceType"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtDigitalSourceTypeRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtDigitalSourceType = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtDopesheet"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtDopesheetRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtDopesheet = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtDopesheetLink"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtDopesheetLinkRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtDopesheetLink = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtDopesheetLinkLink"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtDopesheetLinkLinkRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtDopesheetLinkLink = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtDopesheetLinkLinkQualifier"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtDopesheetLinkLinkQualifierRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtDopesheetLinkLinkQualifier = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtEmbdEncRightsExpr"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtEmbdEncRightsExprRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtEmbdEncRightsExpr = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtEmbeddedEncodedRightsExpr"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtEmbeddedEncodedRightsExprRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtEmbeddedEncodedRightsExpr = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtEmbeddedEncodedRightsExprLangID"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtEmbeddedEncodedRightsExprLangIDRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtEmbeddedEncodedRightsExprLangID = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtEmbeddedEncodedRightsExprType"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtEmbeddedEncodedRightsExprTypeRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtEmbeddedEncodedRightsExprType = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtEpisode"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtEpisodeRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtEpisode = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtEpisodeIdentifier"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtEpisodeIdentifierRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtEpisodeIdentifier = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtEpisodeName"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtEpisodeNameRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtEpisodeName = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtEpisodeNumber"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtEpisodeNumberRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtEpisodeNumber = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtEvent"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtEventRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtEvent = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtExternalMetadataLink"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtExternalMetadataLinkRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtExternalMetadataLink = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtFeedIdentifier"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtFeedIdentifierRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtFeedIdentifier = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtGenre"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtGenreRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtGenre = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtGenreCvId"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtGenreCvIdRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtGenreCvId = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtGenreCvTermId"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtGenreCvTermIdRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtGenreCvTermId = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtGenreCvTermName"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtGenreCvTermNameRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtGenreCvTermName = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtGenreCvTermRefinedAbout"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtGenreCvTermRefinedAboutRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtGenreCvTermRefinedAbout = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtHeadline"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtHeadlineRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtHeadline = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtIPTCLastEdited"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtIPTCLastEditedRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtIPTCLastEdited = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtLinkedEncRightsExpr"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtLinkedEncRightsExprRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtLinkedEncRightsExpr = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtLinkedEncodedRightsExpr"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtLinkedEncodedRightsExprRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtLinkedEncodedRightsExpr = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtLinkedEncodedRightsExprLangID"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtLinkedEncodedRightsExprLangIDRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtLinkedEncodedRightsExprLangID = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtLinkedEncodedRightsExprType"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtLinkedEncodedRightsExprTypeRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtLinkedEncodedRightsExprType = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtLocationCity"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtLocationCityRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtLocationCity = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtLocationCountryCode"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtLocationCountryCodeRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtLocationCountryCode = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtLocationCountryName"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtLocationCountryNameRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtLocationCountryName = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtLocationCreated"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtLocationCreatedRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtLocationCreated = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtLocationGPSAltitude"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtLocationGPSAltitudeRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtLocationGPSAltitude = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtLocationGPSLatitude"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtLocationGPSLatitudeRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtLocationGPSLatitude = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtLocationGPSLongitude"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtLocationGPSLongitudeRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtLocationGPSLongitude = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtLocationIdentifier"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtLocationIdentifierRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtLocationIdentifier = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtLocationLocationId"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtLocationLocationIdRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtLocationLocationId = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtLocationLocationName"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtLocationLocationNameRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtLocationLocationName = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtLocationProvinceState"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtLocationProvinceStateRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtLocationProvinceState = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtLocationShown"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtLocationShownRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtLocationShown = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtLocationSublocation"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtLocationSublocationRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtLocationSublocation = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtLocationWorldRegion"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtLocationWorldRegionRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtLocationWorldRegion = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtMaxAvailHeight"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtMaxAvailHeightRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtMaxAvailHeight = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtMaxAvailWidth"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtMaxAvailWidthRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtMaxAvailWidth = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtModelAge"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtModelAgeRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtModelAge = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtOrganisationInImageCode"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtOrganisationInImageCodeRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtOrganisationInImageCode = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtOrganisationInImageName"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtOrganisationInImageNameRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtOrganisationInImageName = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtPersonHeard"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtPersonHeardRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtPersonHeard = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtPersonHeardIdentifier"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtPersonHeardIdentifierRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtPersonHeardIdentifier = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtPersonHeardName"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtPersonHeardNameRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtPersonHeardName = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtPersonInImage"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtPersonInImageRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtPersonInImage = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtPersonInImageCharacteristic"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtPersonInImageCharacteristicRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtPersonInImageCharacteristic = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtPersonInImageCvTermCvId"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtPersonInImageCvTermCvIdRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtPersonInImageCvTermCvId = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtPersonInImageCvTermId"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtPersonInImageCvTermIdRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtPersonInImageCvTermId = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtPersonInImageCvTermName"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtPersonInImageCvTermNameRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtPersonInImageCvTermName = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtPersonInImageCvTermRefinedAbout"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtPersonInImageCvTermRefinedAboutRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtPersonInImageCvTermRefinedAbout = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtPersonInImageDescription"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtPersonInImageDescriptionRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtPersonInImageDescription = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtPersonInImageId"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtPersonInImageIdRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtPersonInImageId = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtPersonInImageName"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtPersonInImageNameRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtPersonInImageName = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtPersonInImageWDetails"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtPersonInImageWDetailsRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtPersonInImageWDetails = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtProductInImage"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtProductInImageRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtProductInImage = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtProductInImageDescription"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtProductInImageDescriptionRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtProductInImageDescription = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtProductInImageGTIN"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtProductInImageGTINRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtProductInImageGTIN = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtProductInImageName"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtProductInImageNameRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtProductInImageName = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtPublicationEvent"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtPublicationEventRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtPublicationEvent = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtPublicationEventDate"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtPublicationEventDateRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtPublicationEventDate = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtPublicationEventIdentifier"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtPublicationEventIdentifierRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtPublicationEventIdentifier = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtPublicationEventName"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtPublicationEventNameRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtPublicationEventName = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtRating"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtRatingRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtRating = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtRatingRatingRegion"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtRatingRatingRegionRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtRatingRatingRegion = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtRatingRegionCity"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtRatingRegionCityRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtRatingRegionCity = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtRatingRegionCountryCode"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtRatingRegionCountryCodeRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtRatingRegionCountryCode = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtRatingRegionCountryName"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtRatingRegionCountryNameRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtRatingRegionCountryName = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtRatingRegionGPSAltitude"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtRatingRegionGPSAltitudeRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtRatingRegionGPSAltitude = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtRatingRegionGPSLatitude"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtRatingRegionGPSLatitudeRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtRatingRegionGPSLatitude = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtRatingRegionGPSLongitude"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtRatingRegionGPSLongitudeRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtRatingRegionGPSLongitude = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtRatingRegionIdentifier"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtRatingRegionIdentifierRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtRatingRegionIdentifier = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtRatingRegionLocationId"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtRatingRegionLocationIdRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtRatingRegionLocationId = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtRatingRegionLocationName"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtRatingRegionLocationNameRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtRatingRegionLocationName = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtRatingRegionProvinceState"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtRatingRegionProvinceStateRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtRatingRegionProvinceState = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtRatingRegionSublocation"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtRatingRegionSublocationRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtRatingRegionSublocation = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtRatingRegionWorldRegion"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtRatingRegionWorldRegionRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtRatingRegionWorldRegion = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtRatingScaleMaxValue"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtRatingScaleMaxValueRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtRatingScaleMaxValue = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtRatingScaleMinValue"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtRatingScaleMinValueRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtRatingScaleMinValue = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtRatingSourceLink"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtRatingSourceLinkRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtRatingSourceLink = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtRatingValue"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtRatingValueRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtRatingValue = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtRatingValueLogoLink"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtRatingValueLogoLinkRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtRatingValueLogoLink = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtRegistryEntryRole"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtRegistryEntryRoleRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtRegistryEntryRole = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtRegistryID"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtRegistryIDRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtRegistryID = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtRegistryItemID"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtRegistryItemIDRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtRegistryItemID = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtRegistryOrganisationID"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtRegistryOrganisationIDRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtRegistryOrganisationID = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtReleaseReady"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtReleaseReadyRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtReleaseReady = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtSeason"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtSeasonRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtSeason = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtSeasonIdentifier"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtSeasonIdentifierRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtSeasonIdentifier = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtSeasonName"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtSeasonNameRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtSeasonName = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtSeasonNumber"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtSeasonNumberRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtSeasonNumber = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtSeries"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtSeriesRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtSeries = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtSeriesIdentifier"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtSeriesIdentifierRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtSeriesIdentifier = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtSeriesName"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtSeriesNameRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtSeriesName = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtShownEvent"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtShownEventRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtShownEvent = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtShownEventIdentifier"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtShownEventIdentifierRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtShownEventIdentifier = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtShownEventName"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtShownEventNameRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtShownEventName = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtStorylineIdentifier"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtStorylineIdentifierRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtStorylineIdentifier = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtStreamReady"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtStreamReadyRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtStreamReady = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtStylePeriod"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtStylePeriodRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtStylePeriod = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtSupplyChainSource"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtSupplyChainSourceRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtSupplyChainSource = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtSupplyChainSourceIdentifier"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtSupplyChainSourceIdentifierRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtSupplyChainSourceIdentifier = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtSupplyChainSourceName"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtSupplyChainSourceNameRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtSupplyChainSourceName = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtTemporalCoverage"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtTemporalCoverageRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtTemporalCoverage = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtTemporalCoverageFrom"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtTemporalCoverageFromRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtTemporalCoverageFrom = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtTemporalCoverageTo"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtTemporalCoverageToRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtTemporalCoverageTo = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtTranscript"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtTranscriptRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtTranscript = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtTranscriptLink"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtTranscriptLinkRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtTranscriptLink = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtTranscriptLinkLink"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtTranscriptLinkLinkRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtTranscriptLinkLink = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtTranscriptLinkLinkQualifier"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtTranscriptLinkLinkQualifierRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtTranscriptLinkLinkQualifier = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtVideoBitrate"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtVideoBitrateRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtVideoBitrate = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtVideoBitrateMode"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtVideoBitrateModeRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtVideoBitrateMode = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtVideoDisplayAspectRatio"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtVideoDisplayAspectRatioRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtVideoDisplayAspectRatio = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtVideoEncodingProfile"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtVideoEncodingProfileRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtVideoEncodingProfile = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtVideoShotType"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtVideoShotTypeRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtVideoShotType = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtVideoShotTypeIdentifier"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtVideoShotTypeIdentifierRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtVideoShotTypeIdentifier = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtVideoShotTypeName"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtVideoShotTypeNameRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtVideoShotTypeName = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtVideoStreamsCount"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtVideoStreamsCountRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtVideoStreamsCount = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtVisualColor"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtVisualColorRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtVisualColor = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtWorkflowTag"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtWorkflowTagRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtWorkflowTag = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtWorkflowTagCvId"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtWorkflowTagCvIdRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtWorkflowTagCvId = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtWorkflowTagCvTermId"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtWorkflowTagCvTermIdRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtWorkflowTagCvTermId = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtWorkflowTagCvTermName"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtWorkflowTagCvTermNameRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtWorkflowTagCvTermName = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCExtWorkflowTagCvTermRefinedAbout"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCExtWorkflowTagCvTermRefinedAboutRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCExtWorkflowTagCvTermRefinedAbout = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCFixtureIdentifier"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCFixtureIdentifierRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCFixtureIdentifier = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCHeadline"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCHeadlineRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCHeadline = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCImageOrientation"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCImageOrientationRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCImageOrientation = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCImageType"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCImageTypeRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCImageType = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCKeywords"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCKeywordsRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCKeywords = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCLanguageIdentifier"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCLanguageIdentifierRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCLanguageIdentifier = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCObjectAttributeReference"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCObjectAttributeReferenceRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCObjectAttributeReference = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCObjectCycle"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCObjectCycleRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCObjectCycle = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCObjectName"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCObjectNameRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCObjectName = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCObjectTypeReference"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCObjectTypeReferenceRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCObjectTypeReference = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCOriginalTransmissionReference"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCOriginalTransmissionReferenceRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCOriginalTransmissionReference = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCOriginatingProgram"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCOriginatingProgramRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCOriginatingProgram = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCProgramVersion"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCProgramVersionRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCProgramVersion = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCProvinceState"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCProvinceStateRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCProvinceState = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCReferenceDate"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCReferenceDateRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCReferenceDate = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCReferenceNumber"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCReferenceNumberRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCReferenceNumber = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCReferenceService"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCReferenceServiceRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCReferenceService = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCReleaseDate"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCReleaseDateRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCReleaseDate = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCReleaseTime"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCReleaseTimeRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCReleaseTime = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCRightsUsageTerms"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCRightsUsageTermsRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCRightsUsageTerms = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCScene"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCSceneRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCScene = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCSource"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCSourceRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCSource = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCSpecialInstructions"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCSpecialInstructionsRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCSpecialInstructions = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCStarRating"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCStarRatingRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCStarRating = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCSubLocation"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCSubLocationRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCSubLocation = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCSubjectReference"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCSubjectReferenceRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCSubjectReference = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCSupplementalCategory"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCSupplementalCategoryRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCSupplementalCategory = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCTimeCreated"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCTimeCreatedRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCTimeCreated = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCUrgency"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCUrgencyRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCUrgency = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIPTCWriterEditor"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIPTCWriterEditorRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIPTCWriterEditor = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyImageCount"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyImageCountRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyImageCount = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyImageIndex"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyImageIndexRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyImageIndex = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyImages"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyImagesRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyImages = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIsFloat"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIsFloatRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIsFloat = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyIsIndexed"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyIsIndexedRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyIsIndexed = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyJFIFDensityUnit"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyJFIFDensityUnitRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyJFIFDensityUnit = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyJFIFDictionary"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyJFIFDictionaryRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyJFIFDictionary = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyJFIFIsProgressive"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyJFIFIsProgressiveRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyJFIFIsProgressive = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyJFIFVersion"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyJFIFVersionRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyJFIFVersion = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyJFIFXDensity"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyJFIFXDensityRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyJFIFXDensity = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyJFIFYDensity"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyJFIFYDensityRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyJFIFYDensity = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyMakerAppleDictionary"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyMakerAppleDictionaryRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyMakerAppleDictionary = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyMakerCanonAspectRatioInfo"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyMakerCanonAspectRatioInfoRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyMakerCanonAspectRatioInfo = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyMakerCanonCameraSerialNumber"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyMakerCanonCameraSerialNumberRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyMakerCanonCameraSerialNumber = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyMakerCanonContinuousDrive"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyMakerCanonContinuousDriveRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyMakerCanonContinuousDrive = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyMakerCanonDictionary"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyMakerCanonDictionaryRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyMakerCanonDictionary = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyMakerCanonFirmware"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyMakerCanonFirmwareRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyMakerCanonFirmware = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyMakerCanonFlashExposureComp"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyMakerCanonFlashExposureCompRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyMakerCanonFlashExposureComp = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyMakerCanonImageSerialNumber"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyMakerCanonImageSerialNumberRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyMakerCanonImageSerialNumber = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyMakerCanonLensModel"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyMakerCanonLensModelRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyMakerCanonLensModel = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyMakerCanonOwnerName"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyMakerCanonOwnerNameRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyMakerCanonOwnerName = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyMakerFujiDictionary"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyMakerFujiDictionaryRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyMakerFujiDictionary = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyMakerMinoltaDictionary"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyMakerMinoltaDictionaryRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyMakerMinoltaDictionary = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyMakerNikonCameraSerialNumber"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyMakerNikonCameraSerialNumberRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyMakerNikonCameraSerialNumber = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyMakerNikonColorMode"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyMakerNikonColorModeRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyMakerNikonColorMode = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyMakerNikonDictionary"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyMakerNikonDictionaryRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyMakerNikonDictionary = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyMakerNikonDigitalZoom"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyMakerNikonDigitalZoomRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyMakerNikonDigitalZoom = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyMakerNikonFlashExposureComp"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyMakerNikonFlashExposureCompRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyMakerNikonFlashExposureComp = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyMakerNikonFlashSetting"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyMakerNikonFlashSettingRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyMakerNikonFlashSetting = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyMakerNikonFocusDistance"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyMakerNikonFocusDistanceRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyMakerNikonFocusDistance = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyMakerNikonFocusMode"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyMakerNikonFocusModeRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyMakerNikonFocusMode = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyMakerNikonISOSelection"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyMakerNikonISOSelectionRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyMakerNikonISOSelection = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyMakerNikonISOSetting"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyMakerNikonISOSettingRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyMakerNikonISOSetting = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyMakerNikonImageAdjustment"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyMakerNikonImageAdjustmentRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyMakerNikonImageAdjustment = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyMakerNikonLensAdapter"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyMakerNikonLensAdapterRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyMakerNikonLensAdapter = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyMakerNikonLensInfo"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyMakerNikonLensInfoRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyMakerNikonLensInfo = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyMakerNikonLensType"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyMakerNikonLensTypeRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyMakerNikonLensType = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyMakerNikonQuality"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyMakerNikonQualityRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyMakerNikonQuality = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyMakerNikonSharpenMode"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyMakerNikonSharpenModeRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyMakerNikonSharpenMode = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyMakerNikonShootingMode"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyMakerNikonShootingModeRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyMakerNikonShootingMode = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyMakerNikonShutterCount"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyMakerNikonShutterCountRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyMakerNikonShutterCount = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyMakerNikonWhiteBalanceMode"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyMakerNikonWhiteBalanceModeRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyMakerNikonWhiteBalanceMode = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyMakerOlympusDictionary"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyMakerOlympusDictionaryRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyMakerOlympusDictionary = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyMakerPentaxDictionary"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyMakerPentaxDictionaryRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyMakerPentaxDictionary = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyNamedColorSpace"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyNamedColorSpaceRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyNamedColorSpace = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyOpenEXRAspectRatio"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyOpenEXRAspectRatioRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyOpenEXRAspectRatio = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyOpenEXRCompression"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyOpenEXRCompressionRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyOpenEXRCompression = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyOpenEXRDictionary"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyOpenEXRDictionaryRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyOpenEXRDictionary = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyOrientation"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyOrientationRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyOrientation = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyPNGAuthor"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyPNGAuthorRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyPNGAuthor = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyPNGChromaticities"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyPNGChromaticitiesRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyPNGChromaticities = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyPNGComment"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyPNGCommentRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyPNGComment = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyPNGCompressionFilter"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyPNGCompressionFilterRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyPNGCompressionFilter = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyPNGCopyright"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyPNGCopyrightRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyPNGCopyright = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyPNGCreationTime"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyPNGCreationTimeRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyPNGCreationTime = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyPNGDescription"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyPNGDescriptionRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyPNGDescription = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyPNGDictionary"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyPNGDictionaryRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyPNGDictionary = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyPNGDisclaimer"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyPNGDisclaimerRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyPNGDisclaimer = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyPNGGamma"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyPNGGammaRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyPNGGamma = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyPNGInterlaceType"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyPNGInterlaceTypeRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyPNGInterlaceType = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyPNGModificationTime"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyPNGModificationTimeRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyPNGModificationTime = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyPNGPixelsAspectRatio"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyPNGPixelsAspectRatioRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyPNGPixelsAspectRatio = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyPNGSoftware"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyPNGSoftwareRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyPNGSoftware = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyPNGSource"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyPNGSourceRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyPNGSource = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyPNGTitle"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyPNGTitleRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyPNGTitle = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyPNGTransparency"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyPNGTransparencyRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyPNGTransparency = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyPNGWarning"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyPNGWarningRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyPNGWarning = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyPNGXPixelsPerMeter"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyPNGXPixelsPerMeterRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyPNGXPixelsPerMeter = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyPNGYPixelsPerMeter"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyPNGYPixelsPerMeterRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyPNGYPixelsPerMeter = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyPNGsRGBIntent"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyPNGsRGBIntentRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyPNGsRGBIntent = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyPVREncoder"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyPVREncoderRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyPVREncoder = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyPixelFormat"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyPixelFormatRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyPixelFormat = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyPixelHeight"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyPixelHeightRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyPixelHeight = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyPixelWidth"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyPixelWidthRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyPixelWidth = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyPrimaryImage"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyPrimaryImageRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyPrimaryImage = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyProfileName"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyProfileNameRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyProfileName = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyRawDictionary"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyRawDictionaryRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyRawDictionary = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyTGACompression"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyTGACompressionRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyTGACompression = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyTGADictionary"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyTGADictionaryRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyTGADictionary = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyTIFFArtist"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyTIFFArtistRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyTIFFArtist = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyTIFFCompression"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyTIFFCompressionRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyTIFFCompression = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyTIFFCopyright"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyTIFFCopyrightRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyTIFFCopyright = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyTIFFDateTime"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyTIFFDateTimeRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyTIFFDateTime = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyTIFFDictionary"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyTIFFDictionaryRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyTIFFDictionary = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyTIFFDocumentName"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyTIFFDocumentNameRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyTIFFDocumentName = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyTIFFHostComputer"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyTIFFHostComputerRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyTIFFHostComputer = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyTIFFImageDescription"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyTIFFImageDescriptionRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyTIFFImageDescription = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyTIFFMake"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyTIFFMakeRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyTIFFMake = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyTIFFModel"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyTIFFModelRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyTIFFModel = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyTIFFOrientation"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyTIFFOrientationRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyTIFFOrientation = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyTIFFPhotometricInterpretation"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyTIFFPhotometricInterpretationRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyTIFFPhotometricInterpretation = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyTIFFPrimaryChromaticities"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyTIFFPrimaryChromaticitiesRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyTIFFPrimaryChromaticities = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyTIFFResolutionUnit"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyTIFFResolutionUnitRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyTIFFResolutionUnit = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyTIFFSoftware"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyTIFFSoftwareRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyTIFFSoftware = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyTIFFTileLength"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyTIFFTileLengthRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyTIFFTileLength = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyTIFFTileWidth"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyTIFFTileWidthRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyTIFFTileWidth = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyTIFFTransferFunction"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyTIFFTransferFunctionRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyTIFFTransferFunction = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyTIFFWhitePoint"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyTIFFWhitePointRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyTIFFWhitePoint = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyTIFFXPosition"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyTIFFXPositionRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyTIFFXPosition = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyTIFFXResolution"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyTIFFXResolutionRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyTIFFXResolution = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyTIFFYPosition"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyTIFFYPositionRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyTIFFYPosition = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyTIFFYResolution"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyTIFFYResolutionRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyTIFFYResolution = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyThumbnailImages"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyThumbnailImagesRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyThumbnailImages = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyWebPCanvasPixelHeight"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyWebPCanvasPixelHeightRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyWebPCanvasPixelHeight = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyWebPCanvasPixelWidth"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyWebPCanvasPixelWidthRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyWebPCanvasPixelWidth = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyWebPDelayTime"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyWebPDelayTimeRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyWebPDelayTime = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyWebPDictionary"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyWebPDictionaryRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyWebPDictionary = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyWebPFrameInfoArray"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyWebPFrameInfoArrayRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyWebPFrameInfoArray = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyWebPLoopCount"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyWebPLoopCountRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyWebPLoopCount = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyWebPUnclampedDelayTime"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyWebPUnclampedDelayTimeRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyWebPUnclampedDelayTime = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImagePropertyWidth"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImagePropertyWidthRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImagePropertyWidth = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImageProviderPreferredTileHeight"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImageProviderPreferredTileHeightRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImageProviderPreferredTileHeight = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImageProviderPreferredTileWidth"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImageProviderPreferredTileWidthRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImageProviderPreferredTileWidth = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImageSourceCreateThumbnailFromImageAlways"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImageSourceCreateThumbnailFromImageAlwaysRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImageSourceCreateThumbnailFromImageAlways = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImageSourceCreateThumbnailFromImageIfAbsent"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImageSourceCreateThumbnailFromImageIfAbsentRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImageSourceCreateThumbnailFromImageIfAbsent = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImageSourceCreateThumbnailWithTransform"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImageSourceCreateThumbnailWithTransformRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImageSourceCreateThumbnailWithTransform = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImageSourceDecodeRequest"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImageSourceDecodeRequestRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImageSourceDecodeRequest = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImageSourceDecodeRequestOptions"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImageSourceDecodeRequestOptionsRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImageSourceDecodeRequestOptions = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImageSourceDecodeToHDR"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImageSourceDecodeToHDRRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImageSourceDecodeToHDR = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImageSourceDecodeToSDR"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImageSourceDecodeToSDRRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImageSourceDecodeToSDR = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImageSourceGenerateImageSpecificLumaScaling"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImageSourceGenerateImageSpecificLumaScalingRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImageSourceGenerateImageSpecificLumaScaling = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImageSourceShouldAllowFloat"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImageSourceShouldAllowFloatRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImageSourceShouldAllowFloat = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImageSourceShouldCache"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImageSourceShouldCacheRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImageSourceShouldCache = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImageSourceShouldCacheImmediately"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImageSourceShouldCacheImmediatelyRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImageSourceShouldCacheImmediately = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImageSourceSubsampleFactor"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImageSourceSubsampleFactorRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImageSourceSubsampleFactor = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImageSourceThumbnailMaxPixelSize"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImageSourceThumbnailMaxPixelSizeRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImageSourceThumbnailMaxPixelSize = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCGImageSourceTypeIdentifierHint"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCGImageSourceTypeIdentifierHintRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCGImageSourceTypeIdentifierHint = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kIIOCameraExtrinsics_CoordinateSystemID"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KIIOCameraExtrinsics_CoordinateSystemIDRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KIIOCameraExtrinsics_CoordinateSystemID = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kIIOCameraExtrinsics_Position"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KIIOCameraExtrinsics_PositionRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KIIOCameraExtrinsics_Position = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kIIOCameraExtrinsics_Rotation"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KIIOCameraExtrinsics_RotationRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KIIOCameraExtrinsics_Rotation = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kIIOCameraModelType_GenericPinhole"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KIIOCameraModelType_GenericPinholeRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KIIOCameraModelType_GenericPinhole = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kIIOCameraModelType_SimplifiedPinhole"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KIIOCameraModelType_SimplifiedPinholeRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KIIOCameraModelType_SimplifiedPinhole = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kIIOCameraModel_Intrinsics"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KIIOCameraModel_IntrinsicsRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KIIOCameraModel_Intrinsics = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kIIOCameraModel_ModelType"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KIIOCameraModel_ModelTypeRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KIIOCameraModel_ModelType = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kIIOMetadata_CameraExtrinsicsKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KIIOMetadata_CameraExtrinsicsKeyRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KIIOMetadata_CameraExtrinsicsKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kIIOMetadata_CameraModelKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KIIOMetadata_CameraModelKeyRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KIIOMetadata_CameraModelKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kIIOMonoscopicImageLocation_Center"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KIIOMonoscopicImageLocation_CenterRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KIIOMonoscopicImageLocation_Center = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kIIOMonoscopicImageLocation_Left"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KIIOMonoscopicImageLocation_LeftRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KIIOMonoscopicImageLocation_Left = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kIIOMonoscopicImageLocation_Right"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KIIOMonoscopicImageLocation_RightRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KIIOMonoscopicImageLocation_Right = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kIIOMonoscopicImageLocation_Unspecified"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KIIOMonoscopicImageLocation_UnspecifiedRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KIIOMonoscopicImageLocation_Unspecified = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kIIOStereoAggressors_Severity"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KIIOStereoAggressors_SeverityRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KIIOStereoAggressors_Severity = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kIIOStereoAggressors_SubTypeURI"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KIIOStereoAggressors_SubTypeURIRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KIIOStereoAggressors_SubTypeURI = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kIIOStereoAggressors_Type"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KIIOStereoAggressors_TypeRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KIIOStereoAggressors_Type = objc.GoString(cstr)
			}
		}
	}

}
