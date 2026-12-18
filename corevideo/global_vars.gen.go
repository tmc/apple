// Code generated from Apple documentation. DO NOT EDIT.

package corevideo

import (
	"github.com/ebitengine/purego"
	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/objc"
)

var (
	// KCVBufferMovieTimeKey is the movie time associated with the buffer. Generally only available for frames emitted by QuickTime (type [CFDictionary] containing the [kCVBufferTimeValueKey] and [kCVBufferTimeScaleKey] keys).
	//
	// See: https://developer.apple.com/documentation/CoreVideo/kCVBufferMovieTimeKey
	KCVBufferMovieTimeKey string
	// KCVBufferMovieTimeKeyRef is the borrowed native CFStringRef for [KCVBufferMovieTimeKey].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVBufferMovieTimeKeyRef corefoundation.CFStringRef
	// KCVBufferNonPropagatedAttachmentsKey is attachments that should not be copied when using the [CVBufferPropagateAttachments(_:_:)] function (type [CFDictionary], containing a list of attachments as key-value pairs).
	//
	// See: https://developer.apple.com/documentation/CoreVideo/kCVBufferNonPropagatedAttachmentsKey
	KCVBufferNonPropagatedAttachmentsKey string
	// KCVBufferNonPropagatedAttachmentsKeyRef is the borrowed native CFStringRef for [KCVBufferNonPropagatedAttachmentsKey].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVBufferNonPropagatedAttachmentsKeyRef corefoundation.CFStringRef
	// KCVBufferPropagatedAttachmentsKey is attachments that should be copied when using the [CVBufferPropagateAttachments(_:_:)] function (type [CFDictionary], containing a list of attachments as key-value pairs).
	//
	// See: https://developer.apple.com/documentation/CoreVideo/kCVBufferPropagatedAttachmentsKey
	KCVBufferPropagatedAttachmentsKey string
	// KCVBufferPropagatedAttachmentsKeyRef is the borrowed native CFStringRef for [KCVBufferPropagatedAttachmentsKey].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVBufferPropagatedAttachmentsKeyRef corefoundation.CFStringRef
	// KCVBufferTimeScaleKey is the time scale associated with the movie.
	//
	// See: https://developer.apple.com/documentation/CoreVideo/kCVBufferTimeScaleKey
	KCVBufferTimeScaleKey string
	// KCVBufferTimeScaleKeyRef is the borrowed native CFStringRef for [KCVBufferTimeScaleKey].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVBufferTimeScaleKeyRef corefoundation.CFStringRef
	// KCVBufferTimeValueKey is the time value associated with the movie.
	//
	// See: https://developer.apple.com/documentation/CoreVideo/kCVBufferTimeValueKey
	KCVBufferTimeValueKey string
	// KCVBufferTimeValueKeyRef is the borrowed native CFStringRef for [KCVBufferTimeValueKey].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVBufferTimeValueKeyRef corefoundation.CFStringRef
	// KCVImageBufferAlphaChannelIsOpaque is a key to indicate whether the alpha channel is fully opaque.
	//
	// See: https://developer.apple.com/documentation/CoreVideo/kCVImageBufferAlphaChannelIsOpaque
	KCVImageBufferAlphaChannelIsOpaque string
	// KCVImageBufferAlphaChannelIsOpaqueRef is the borrowed native CFStringRef for [KCVImageBufferAlphaChannelIsOpaque].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVImageBufferAlphaChannelIsOpaqueRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/CoreVideo/kCVImageBufferAlphaChannelModeKey
	KCVImageBufferAlphaChannelModeKey string
	// KCVImageBufferAlphaChannelModeKeyRef is the borrowed native CFStringRef for [KCVImageBufferAlphaChannelModeKey].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVImageBufferAlphaChannelModeKeyRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/CoreVideo/kCVImageBufferAlphaChannelMode_PremultipliedAlpha
	KCVImageBufferAlphaChannelMode_PremultipliedAlpha string
	// KCVImageBufferAlphaChannelMode_PremultipliedAlphaRef is the borrowed native CFStringRef for [KCVImageBufferAlphaChannelMode_PremultipliedAlpha].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVImageBufferAlphaChannelMode_PremultipliedAlphaRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/CoreVideo/kCVImageBufferAlphaChannelMode_StraightAlpha
	KCVImageBufferAlphaChannelMode_StraightAlpha string
	// KCVImageBufferAlphaChannelMode_StraightAlphaRef is the borrowed native CFStringRef for [KCVImageBufferAlphaChannelMode_StraightAlpha].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVImageBufferAlphaChannelMode_StraightAlphaRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/CoreVideo/kCVImageBufferAmbientViewingEnvironmentKey
	KCVImageBufferAmbientViewingEnvironmentKey string
	// KCVImageBufferAmbientViewingEnvironmentKeyRef is the borrowed native CFStringRef for [KCVImageBufferAmbientViewingEnvironmentKey].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVImageBufferAmbientViewingEnvironmentKeyRef corefoundation.CFStringRef
	// KCVImageBufferCGColorSpaceKey is a key to the color space of the image buffer.
	//
	// See: https://developer.apple.com/documentation/CoreVideo/kCVImageBufferCGColorSpaceKey
	KCVImageBufferCGColorSpaceKey string
	// KCVImageBufferCGColorSpaceKeyRef is the borrowed native CFStringRef for [KCVImageBufferCGColorSpaceKey].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVImageBufferCGColorSpaceKeyRef corefoundation.CFStringRef
	// KCVImageBufferChromaLocationBottomFieldKey is a key to the location of chroma bottom field information in the image buffer.
	//
	// See: https://developer.apple.com/documentation/CoreVideo/kCVImageBufferChromaLocationBottomFieldKey
	KCVImageBufferChromaLocationBottomFieldKey string
	// KCVImageBufferChromaLocationBottomFieldKeyRef is the borrowed native CFStringRef for [KCVImageBufferChromaLocationBottomFieldKey].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVImageBufferChromaLocationBottomFieldKeyRef corefoundation.CFStringRef
	// KCVImageBufferChromaLocationTopFieldKey is a key to the location of chroma top field information in the image buffer.
	//
	// See: https://developer.apple.com/documentation/CoreVideo/kCVImageBufferChromaLocationTopFieldKey
	KCVImageBufferChromaLocationTopFieldKey string
	// KCVImageBufferChromaLocationTopFieldKeyRef is the borrowed native CFStringRef for [KCVImageBufferChromaLocationTopFieldKey].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVImageBufferChromaLocationTopFieldKeyRef corefoundation.CFStringRef
	// KCVImageBufferChromaLocation_Bottom is a key that indicates the chroma sample is horizontally centered, but is co-sited with the bottom row of luma samples.
	//
	// See: https://developer.apple.com/documentation/CoreVideo/kCVImageBufferChromaLocation_Bottom
	KCVImageBufferChromaLocation_Bottom string
	// KCVImageBufferChromaLocation_BottomRef is the borrowed native CFStringRef for [KCVImageBufferChromaLocation_Bottom].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVImageBufferChromaLocation_BottomRef corefoundation.CFStringRef
	// KCVImageBufferChromaLocation_BottomLeft is a key that indicates the chroma sample is co-sited with the bottom-left luma sample.
	//
	// See: https://developer.apple.com/documentation/CoreVideo/kCVImageBufferChromaLocation_BottomLeft
	KCVImageBufferChromaLocation_BottomLeft string
	// KCVImageBufferChromaLocation_BottomLeftRef is the borrowed native CFStringRef for [KCVImageBufferChromaLocation_BottomLeft].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVImageBufferChromaLocation_BottomLeftRef corefoundation.CFStringRef
	// KCVImageBufferChromaLocation_Center is a key that indicates the chroma sample is fully centered.
	//
	// See: https://developer.apple.com/documentation/CoreVideo/kCVImageBufferChromaLocation_Center
	KCVImageBufferChromaLocation_Center string
	// KCVImageBufferChromaLocation_CenterRef is the borrowed native CFStringRef for [KCVImageBufferChromaLocation_Center].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVImageBufferChromaLocation_CenterRef corefoundation.CFStringRef
	// KCVImageBufferChromaLocation_DV420 is a key that indicates the Cr and Cb samples are alternatingly co-sited with the left luma samples of the same field.
	//
	// See: https://developer.apple.com/documentation/CoreVideo/kCVImageBufferChromaLocation_DV420
	KCVImageBufferChromaLocation_DV420 string
	// KCVImageBufferChromaLocation_DV420Ref is the borrowed native CFStringRef for [KCVImageBufferChromaLocation_DV420].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVImageBufferChromaLocation_DV420Ref corefoundation.CFStringRef
	// KCVImageBufferChromaLocation_Left is a key that indicates the chroma sample is horizontally co-sited with the left column of luma samples, but centered vertically.
	//
	// See: https://developer.apple.com/documentation/CoreVideo/kCVImageBufferChromaLocation_Left
	KCVImageBufferChromaLocation_Left string
	// KCVImageBufferChromaLocation_LeftRef is the borrowed native CFStringRef for [KCVImageBufferChromaLocation_Left].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVImageBufferChromaLocation_LeftRef corefoundation.CFStringRef
	// KCVImageBufferChromaLocation_Top is a key that indicates the chroma sample is horizontally centered, but is co-sited with the top row of luma samples.
	//
	// See: https://developer.apple.com/documentation/CoreVideo/kCVImageBufferChromaLocation_Top
	KCVImageBufferChromaLocation_Top string
	// KCVImageBufferChromaLocation_TopRef is the borrowed native CFStringRef for [KCVImageBufferChromaLocation_Top].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVImageBufferChromaLocation_TopRef corefoundation.CFStringRef
	// KCVImageBufferChromaLocation_TopLeft is a key that indicates the chroma sample is co-sited with the top-left luma sample.
	//
	// See: https://developer.apple.com/documentation/CoreVideo/kCVImageBufferChromaLocation_TopLeft
	KCVImageBufferChromaLocation_TopLeft string
	// KCVImageBufferChromaLocation_TopLeftRef is the borrowed native CFStringRef for [KCVImageBufferChromaLocation_TopLeft].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVImageBufferChromaLocation_TopLeftRef corefoundation.CFStringRef
	// KCVImageBufferChromaSubsamplingKey is a key to the original format of subsampled data in the image buffer.
	//
	// See: https://developer.apple.com/documentation/CoreVideo/kCVImageBufferChromaSubsamplingKey
	KCVImageBufferChromaSubsamplingKey string
	// KCVImageBufferChromaSubsamplingKeyRef is the borrowed native CFStringRef for [KCVImageBufferChromaSubsamplingKey].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVImageBufferChromaSubsamplingKeyRef corefoundation.CFStringRef
	// KCVImageBufferChromaSubsampling_411 is a key that indicates the original chroma-subsampled data used 4:1:1 formatting.
	//
	// See: https://developer.apple.com/documentation/CoreVideo/kCVImageBufferChromaSubsampling_411
	KCVImageBufferChromaSubsampling_411 string
	// KCVImageBufferChromaSubsampling_411Ref is the borrowed native CFStringRef for [KCVImageBufferChromaSubsampling_411].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVImageBufferChromaSubsampling_411Ref corefoundation.CFStringRef
	// KCVImageBufferChromaSubsampling_420 is a key that indicates the original chroma-subsampled data used 4:2:0 formatting.
	//
	// See: https://developer.apple.com/documentation/CoreVideo/kCVImageBufferChromaSubsampling_420
	KCVImageBufferChromaSubsampling_420 string
	// KCVImageBufferChromaSubsampling_420Ref is the borrowed native CFStringRef for [KCVImageBufferChromaSubsampling_420].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVImageBufferChromaSubsampling_420Ref corefoundation.CFStringRef
	// KCVImageBufferChromaSubsampling_422 is a key that indicates the original chroma-subsampled data used 4:2:2 formatting.
	//
	// See: https://developer.apple.com/documentation/CoreVideo/kCVImageBufferChromaSubsampling_422
	KCVImageBufferChromaSubsampling_422 string
	// KCVImageBufferChromaSubsampling_422Ref is the borrowed native CFStringRef for [KCVImageBufferChromaSubsampling_422].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVImageBufferChromaSubsampling_422Ref corefoundation.CFStringRef
	// KCVImageBufferCleanApertureHeightKey is a key to the clean aperture height of the image buffer.
	//
	// See: https://developer.apple.com/documentation/CoreVideo/kCVImageBufferCleanApertureHeightKey
	KCVImageBufferCleanApertureHeightKey string
	// KCVImageBufferCleanApertureHeightKeyRef is the borrowed native CFStringRef for [KCVImageBufferCleanApertureHeightKey].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVImageBufferCleanApertureHeightKeyRef corefoundation.CFStringRef
	// KCVImageBufferCleanApertureHorizontalOffsetKey is a key to the clean aperture horizontal offset value from the center of the image buffer.
	//
	// See: https://developer.apple.com/documentation/CoreVideo/kCVImageBufferCleanApertureHorizontalOffsetKey
	KCVImageBufferCleanApertureHorizontalOffsetKey string
	// KCVImageBufferCleanApertureHorizontalOffsetKeyRef is the borrowed native CFStringRef for [KCVImageBufferCleanApertureHorizontalOffsetKey].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVImageBufferCleanApertureHorizontalOffsetKeyRef corefoundation.CFStringRef
	// KCVImageBufferCleanApertureKey is a key to the dictionary describing the clean aperture for the image buffer.
	//
	// See: https://developer.apple.com/documentation/CoreVideo/kCVImageBufferCleanApertureKey
	KCVImageBufferCleanApertureKey string
	// KCVImageBufferCleanApertureKeyRef is the borrowed native CFStringRef for [KCVImageBufferCleanApertureKey].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVImageBufferCleanApertureKeyRef corefoundation.CFStringRef
	// KCVImageBufferCleanApertureVerticalOffsetKey is a key to the clean aperture vertical offset value from the center of the image buffer.
	//
	// See: https://developer.apple.com/documentation/CoreVideo/kCVImageBufferCleanApertureVerticalOffsetKey
	KCVImageBufferCleanApertureVerticalOffsetKey string
	// KCVImageBufferCleanApertureVerticalOffsetKeyRef is the borrowed native CFStringRef for [KCVImageBufferCleanApertureVerticalOffsetKey].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVImageBufferCleanApertureVerticalOffsetKeyRef corefoundation.CFStringRef
	// KCVImageBufferCleanApertureWidthKey is a key to the clean aperture width of the image buffer.
	//
	// See: https://developer.apple.com/documentation/CoreVideo/kCVImageBufferCleanApertureWidthKey
	KCVImageBufferCleanApertureWidthKey string
	// KCVImageBufferCleanApertureWidthKeyRef is the borrowed native CFStringRef for [KCVImageBufferCleanApertureWidthKey].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVImageBufferCleanApertureWidthKeyRef corefoundation.CFStringRef
	// KCVImageBufferColorPrimariesKey is a key to the color primaries gamut for the image buffer.
	//
	// See: https://developer.apple.com/documentation/CoreVideo/kCVImageBufferColorPrimariesKey
	KCVImageBufferColorPrimariesKey string
	// KCVImageBufferColorPrimariesKeyRef is the borrowed native CFStringRef for [KCVImageBufferColorPrimariesKey].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVImageBufferColorPrimariesKeyRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/CoreVideo/kCVImageBufferColorPrimaries_DCI_P3
	KCVImageBufferColorPrimaries_DCI_P3 string
	// KCVImageBufferColorPrimaries_DCI_P3Ref is the borrowed native CFStringRef for [KCVImageBufferColorPrimaries_DCI_P3].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVImageBufferColorPrimaries_DCI_P3Ref corefoundation.CFStringRef
	// KCVImageBufferColorPrimaries_EBU_3213 is a key to the color primaries gamut for PAL video.
	//
	// See: https://developer.apple.com/documentation/CoreVideo/kCVImageBufferColorPrimaries_EBU_3213
	KCVImageBufferColorPrimaries_EBU_3213 string
	// KCVImageBufferColorPrimaries_EBU_3213Ref is the borrowed native CFStringRef for [KCVImageBufferColorPrimaries_EBU_3213].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVImageBufferColorPrimaries_EBU_3213Ref corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/CoreVideo/kCVImageBufferColorPrimaries_ITU_R_2020
	KCVImageBufferColorPrimaries_ITU_R_2020 string
	// KCVImageBufferColorPrimaries_ITU_R_2020Ref is the borrowed native CFStringRef for [KCVImageBufferColorPrimaries_ITU_R_2020].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVImageBufferColorPrimaries_ITU_R_2020Ref corefoundation.CFStringRef
	// KCVImageBufferColorPrimaries_ITU_R_709_2 is a key to the color primaries gamut for HD video.
	//
	// See: https://developer.apple.com/documentation/CoreVideo/kCVImageBufferColorPrimaries_ITU_R_709_2
	KCVImageBufferColorPrimaries_ITU_R_709_2 string
	// KCVImageBufferColorPrimaries_ITU_R_709_2Ref is the borrowed native CFStringRef for [KCVImageBufferColorPrimaries_ITU_R_709_2].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVImageBufferColorPrimaries_ITU_R_709_2Ref corefoundation.CFStringRef
	// KCVImageBufferColorPrimaries_P22 is a key to the color primaries gamut for sRGB video.
	//
	// See: https://developer.apple.com/documentation/CoreVideo/kCVImageBufferColorPrimaries_P22
	KCVImageBufferColorPrimaries_P22 string
	// KCVImageBufferColorPrimaries_P22Ref is the borrowed native CFStringRef for [KCVImageBufferColorPrimaries_P22].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVImageBufferColorPrimaries_P22Ref corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/CoreVideo/kCVImageBufferColorPrimaries_P3_D65
	KCVImageBufferColorPrimaries_P3_D65 string
	// KCVImageBufferColorPrimaries_P3_D65Ref is the borrowed native CFStringRef for [KCVImageBufferColorPrimaries_P3_D65].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVImageBufferColorPrimaries_P3_D65Ref corefoundation.CFStringRef
	// KCVImageBufferColorPrimaries_SMPTE_C is a key to the color primaries gamut for standard-definition video.
	//
	// See: https://developer.apple.com/documentation/CoreVideo/kCVImageBufferColorPrimaries_SMPTE_C
	KCVImageBufferColorPrimaries_SMPTE_C string
	// KCVImageBufferColorPrimaries_SMPTE_CRef is the borrowed native CFStringRef for [KCVImageBufferColorPrimaries_SMPTE_C].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVImageBufferColorPrimaries_SMPTE_CRef corefoundation.CFStringRef
	// KCVImageBufferContentLightLevelInfoKey is a key to the content light level information.
	//
	// See: https://developer.apple.com/documentation/CoreVideo/kCVImageBufferContentLightLevelInfoKey
	KCVImageBufferContentLightLevelInfoKey string
	// KCVImageBufferContentLightLevelInfoKeyRef is the borrowed native CFStringRef for [KCVImageBufferContentLightLevelInfoKey].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVImageBufferContentLightLevelInfoKeyRef corefoundation.CFStringRef
	// KCVImageBufferDisplayDimensionsKey is a key to the dictionary describing the display dimensions for the image buffer.
	//
	// See: https://developer.apple.com/documentation/CoreVideo/kCVImageBufferDisplayDimensionsKey
	KCVImageBufferDisplayDimensionsKey string
	// KCVImageBufferDisplayDimensionsKeyRef is the borrowed native CFStringRef for [KCVImageBufferDisplayDimensionsKey].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVImageBufferDisplayDimensionsKeyRef corefoundation.CFStringRef
	// KCVImageBufferDisplayHeightKey is a key to the display height of the image buffer.
	//
	// See: https://developer.apple.com/documentation/CoreVideo/kCVImageBufferDisplayHeightKey
	KCVImageBufferDisplayHeightKey string
	// KCVImageBufferDisplayHeightKeyRef is the borrowed native CFStringRef for [KCVImageBufferDisplayHeightKey].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVImageBufferDisplayHeightKeyRef corefoundation.CFStringRef
	// KCVImageBufferDisplayMaskRectangleKey is specifies the rectangular display area within the image.
	//
	// See: https://developer.apple.com/documentation/CoreVideo/kCVImageBufferDisplayMaskRectangleKey
	KCVImageBufferDisplayMaskRectangleKey string
	// KCVImageBufferDisplayMaskRectangleKeyRef is the borrowed native CFStringRef for [KCVImageBufferDisplayMaskRectangleKey].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVImageBufferDisplayMaskRectangleKeyRef corefoundation.CFStringRef
	// KCVImageBufferDisplayMaskRectangleStereoLeftKey is specifies the rectangular display area within the left-eye view of stereo images, using the same keys as `kCVImageBufferDisplayMaskRectangleKey`.
	//
	// See: https://developer.apple.com/documentation/CoreVideo/kCVImageBufferDisplayMaskRectangleStereoLeftKey
	KCVImageBufferDisplayMaskRectangleStereoLeftKey string
	// KCVImageBufferDisplayMaskRectangleStereoLeftKeyRef is the borrowed native CFStringRef for [KCVImageBufferDisplayMaskRectangleStereoLeftKey].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVImageBufferDisplayMaskRectangleStereoLeftKeyRef corefoundation.CFStringRef
	// KCVImageBufferDisplayMaskRectangleStereoRightKey is specifies the rectangular display area within the right-eye view of stereo images, using the same keys as `kCVImageBufferDisplayMaskRectangleKey`.
	//
	// See: https://developer.apple.com/documentation/CoreVideo/kCVImageBufferDisplayMaskRectangleStereoRightKey
	KCVImageBufferDisplayMaskRectangleStereoRightKey string
	// KCVImageBufferDisplayMaskRectangleStereoRightKeyRef is the borrowed native CFStringRef for [KCVImageBufferDisplayMaskRectangleStereoRightKey].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVImageBufferDisplayMaskRectangleStereoRightKeyRef corefoundation.CFStringRef
	// KCVImageBufferDisplayMaskRectangle_LeftEdgePointsKey is specifies inset points on the left vertical edge of the rectangle.
	//
	// See: https://developer.apple.com/documentation/CoreVideo/kCVImageBufferDisplayMaskRectangle_LeftEdgePointsKey
	KCVImageBufferDisplayMaskRectangle_LeftEdgePointsKey string
	// KCVImageBufferDisplayMaskRectangle_LeftEdgePointsKeyRef is the borrowed native CFStringRef for [KCVImageBufferDisplayMaskRectangle_LeftEdgePointsKey].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVImageBufferDisplayMaskRectangle_LeftEdgePointsKeyRef corefoundation.CFStringRef
	// KCVImageBufferDisplayMaskRectangle_RectangleHeightKey is specifies the height of the rectangle starting at the rectangle’s top offset toward the rectangle’s bottom edge.
	//
	// See: https://developer.apple.com/documentation/CoreVideo/kCVImageBufferDisplayMaskRectangle_RectangleHeightKey
	KCVImageBufferDisplayMaskRectangle_RectangleHeightKey string
	// KCVImageBufferDisplayMaskRectangle_RectangleHeightKeyRef is the borrowed native CFStringRef for [KCVImageBufferDisplayMaskRectangle_RectangleHeightKey].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVImageBufferDisplayMaskRectangle_RectangleHeightKeyRef corefoundation.CFStringRef
	// KCVImageBufferDisplayMaskRectangle_RectangleLeftKey is specifies the horizontal pixel offset of the rectangle from the left of the bounding raster.
	//
	// See: https://developer.apple.com/documentation/CoreVideo/kCVImageBufferDisplayMaskRectangle_RectangleLeftKey
	KCVImageBufferDisplayMaskRectangle_RectangleLeftKey string
	// KCVImageBufferDisplayMaskRectangle_RectangleLeftKeyRef is the borrowed native CFStringRef for [KCVImageBufferDisplayMaskRectangle_RectangleLeftKey].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVImageBufferDisplayMaskRectangle_RectangleLeftKeyRef corefoundation.CFStringRef
	// KCVImageBufferDisplayMaskRectangle_RectangleTopKey is specifies the vertical pixel offset of the rectangle from the top of the bounding raster.
	//
	// See: https://developer.apple.com/documentation/CoreVideo/kCVImageBufferDisplayMaskRectangle_RectangleTopKey
	KCVImageBufferDisplayMaskRectangle_RectangleTopKey string
	// KCVImageBufferDisplayMaskRectangle_RectangleTopKeyRef is the borrowed native CFStringRef for [KCVImageBufferDisplayMaskRectangle_RectangleTopKey].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVImageBufferDisplayMaskRectangle_RectangleTopKeyRef corefoundation.CFStringRef
	// KCVImageBufferDisplayMaskRectangle_RectangleWidthKey is specifies the width of the rectangle starting at the rectangle’s left offset toward the rectangle’s right edge.
	//
	// See: https://developer.apple.com/documentation/CoreVideo/kCVImageBufferDisplayMaskRectangle_RectangleWidthKey
	KCVImageBufferDisplayMaskRectangle_RectangleWidthKey string
	// KCVImageBufferDisplayMaskRectangle_RectangleWidthKeyRef is the borrowed native CFStringRef for [KCVImageBufferDisplayMaskRectangle_RectangleWidthKey].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVImageBufferDisplayMaskRectangle_RectangleWidthKeyRef corefoundation.CFStringRef
	// KCVImageBufferDisplayMaskRectangle_ReferenceRasterHeightKey is specifies the height in pixels of the 2D coordinate system to define the rectangle.
	//
	// See: https://developer.apple.com/documentation/CoreVideo/kCVImageBufferDisplayMaskRectangle_ReferenceRasterHeightKey
	KCVImageBufferDisplayMaskRectangle_ReferenceRasterHeightKey string
	// KCVImageBufferDisplayMaskRectangle_ReferenceRasterHeightKeyRef is the borrowed native CFStringRef for [KCVImageBufferDisplayMaskRectangle_ReferenceRasterHeightKey].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVImageBufferDisplayMaskRectangle_ReferenceRasterHeightKeyRef corefoundation.CFStringRef
	// KCVImageBufferDisplayMaskRectangle_ReferenceRasterWidthKey is specifies the width in pixels of the 2D coordinate system to define the rectangle.
	//
	// See: https://developer.apple.com/documentation/CoreVideo/kCVImageBufferDisplayMaskRectangle_ReferenceRasterWidthKey
	KCVImageBufferDisplayMaskRectangle_ReferenceRasterWidthKey string
	// KCVImageBufferDisplayMaskRectangle_ReferenceRasterWidthKeyRef is the borrowed native CFStringRef for [KCVImageBufferDisplayMaskRectangle_ReferenceRasterWidthKey].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVImageBufferDisplayMaskRectangle_ReferenceRasterWidthKeyRef corefoundation.CFStringRef
	// KCVImageBufferDisplayMaskRectangle_RightEdgePointsKey is specifies inset points on the right vertical edge of the rectangle.
	//
	// See: https://developer.apple.com/documentation/CoreVideo/kCVImageBufferDisplayMaskRectangle_RightEdgePointsKey
	KCVImageBufferDisplayMaskRectangle_RightEdgePointsKey string
	// KCVImageBufferDisplayMaskRectangle_RightEdgePointsKeyRef is the borrowed native CFStringRef for [KCVImageBufferDisplayMaskRectangle_RightEdgePointsKey].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVImageBufferDisplayMaskRectangle_RightEdgePointsKeyRef corefoundation.CFStringRef
	// KCVImageBufferDisplayWidthKey is a key to the display width of the image buffer.
	//
	// See: https://developer.apple.com/documentation/CoreVideo/kCVImageBufferDisplayWidthKey
	KCVImageBufferDisplayWidthKey string
	// KCVImageBufferDisplayWidthKeyRef is the borrowed native CFStringRef for [KCVImageBufferDisplayWidthKey].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVImageBufferDisplayWidthKeyRef corefoundation.CFStringRef
	// KCVImageBufferFieldCountKey is a key to the field count for the image buffer.
	//
	// See: https://developer.apple.com/documentation/CoreVideo/kCVImageBufferFieldCountKey
	KCVImageBufferFieldCountKey string
	// KCVImageBufferFieldCountKeyRef is the borrowed native CFStringRef for [KCVImageBufferFieldCountKey].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVImageBufferFieldCountKeyRef corefoundation.CFStringRef
	// KCVImageBufferFieldDetailKey is a key to the field detail for an image buffer that indicates the order of interlaced video data in the image buffer.
	//
	// See: https://developer.apple.com/documentation/CoreVideo/kCVImageBufferFieldDetailKey
	KCVImageBufferFieldDetailKey string
	// KCVImageBufferFieldDetailKeyRef is the borrowed native CFStringRef for [KCVImageBufferFieldDetailKey].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVImageBufferFieldDetailKeyRef corefoundation.CFStringRef
	// KCVImageBufferFieldDetailSpatialFirstLineEarly is a key to the spatial first line early detail field of the image buffer.
	//
	// See: https://developer.apple.com/documentation/CoreVideo/kCVImageBufferFieldDetailSpatialFirstLineEarly
	KCVImageBufferFieldDetailSpatialFirstLineEarly string
	// KCVImageBufferFieldDetailSpatialFirstLineEarlyRef is the borrowed native CFStringRef for [KCVImageBufferFieldDetailSpatialFirstLineEarly].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVImageBufferFieldDetailSpatialFirstLineEarlyRef corefoundation.CFStringRef
	// KCVImageBufferFieldDetailSpatialFirstLineLate is a key to the spatial first line late detail field of the image buffer.
	//
	// See: https://developer.apple.com/documentation/CoreVideo/kCVImageBufferFieldDetailSpatialFirstLineLate
	KCVImageBufferFieldDetailSpatialFirstLineLate string
	// KCVImageBufferFieldDetailSpatialFirstLineLateRef is the borrowed native CFStringRef for [KCVImageBufferFieldDetailSpatialFirstLineLate].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVImageBufferFieldDetailSpatialFirstLineLateRef corefoundation.CFStringRef
	// KCVImageBufferFieldDetailTemporalBottomFirst is a key to the temporal bottom first detail field of the image buffer.
	//
	// See: https://developer.apple.com/documentation/CoreVideo/kCVImageBufferFieldDetailTemporalBottomFirst
	KCVImageBufferFieldDetailTemporalBottomFirst string
	// KCVImageBufferFieldDetailTemporalBottomFirstRef is the borrowed native CFStringRef for [KCVImageBufferFieldDetailTemporalBottomFirst].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVImageBufferFieldDetailTemporalBottomFirstRef corefoundation.CFStringRef
	// KCVImageBufferFieldDetailTemporalTopFirst is a key to the temporal top first detail field of the image buffer.
	//
	// See: https://developer.apple.com/documentation/CoreVideo/kCVImageBufferFieldDetailTemporalTopFirst
	KCVImageBufferFieldDetailTemporalTopFirst string
	// KCVImageBufferFieldDetailTemporalTopFirstRef is the borrowed native CFStringRef for [KCVImageBufferFieldDetailTemporalTopFirst].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVImageBufferFieldDetailTemporalTopFirstRef corefoundation.CFStringRef
	// KCVImageBufferGammaLevelKey is a key to the gamma level for the image buffer.
	//
	// See: https://developer.apple.com/documentation/CoreVideo/kCVImageBufferGammaLevelKey
	KCVImageBufferGammaLevelKey string
	// KCVImageBufferGammaLevelKeyRef is the borrowed native CFStringRef for [KCVImageBufferGammaLevelKey].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVImageBufferGammaLevelKeyRef corefoundation.CFStringRef
	// KCVImageBufferICCProfileKey is a key to the ICC color profile for the image buffer.
	//
	// See: https://developer.apple.com/documentation/CoreVideo/kCVImageBufferICCProfileKey
	KCVImageBufferICCProfileKey string
	// KCVImageBufferICCProfileKeyRef is the borrowed native CFStringRef for [KCVImageBufferICCProfileKey].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVImageBufferICCProfileKeyRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/CoreVideo/kCVImageBufferLogTransferFunctionKey
	KCVImageBufferLogTransferFunctionKey string
	// KCVImageBufferLogTransferFunctionKeyRef is the borrowed native CFStringRef for [KCVImageBufferLogTransferFunctionKey].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVImageBufferLogTransferFunctionKeyRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/CoreVideo/kCVImageBufferLogTransferFunction_AppleLog
	KCVImageBufferLogTransferFunction_AppleLog string
	// KCVImageBufferLogTransferFunction_AppleLogRef is the borrowed native CFStringRef for [KCVImageBufferLogTransferFunction_AppleLog].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVImageBufferLogTransferFunction_AppleLogRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/CoreVideo/kCVImageBufferLogTransferFunction_AppleLog2
	KCVImageBufferLogTransferFunction_AppleLog2 string
	// KCVImageBufferLogTransferFunction_AppleLog2Ref is the borrowed native CFStringRef for [KCVImageBufferLogTransferFunction_AppleLog2].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVImageBufferLogTransferFunction_AppleLog2Ref corefoundation.CFStringRef
	// KCVImageBufferMasteringDisplayColorVolumeKey is a key to the mastering display color volume.
	//
	// See: https://developer.apple.com/documentation/CoreVideo/kCVImageBufferMasteringDisplayColorVolumeKey
	KCVImageBufferMasteringDisplayColorVolumeKey string
	// KCVImageBufferMasteringDisplayColorVolumeKeyRef is the borrowed native CFStringRef for [KCVImageBufferMasteringDisplayColorVolumeKey].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVImageBufferMasteringDisplayColorVolumeKeyRef corefoundation.CFStringRef
	// KCVImageBufferPixelAspectRatioHorizontalSpacingKey is a key to the horizontal component of the image buffer aspect ratio.
	//
	// See: https://developer.apple.com/documentation/CoreVideo/kCVImageBufferPixelAspectRatioHorizontalSpacingKey
	KCVImageBufferPixelAspectRatioHorizontalSpacingKey string
	// KCVImageBufferPixelAspectRatioHorizontalSpacingKeyRef is the borrowed native CFStringRef for [KCVImageBufferPixelAspectRatioHorizontalSpacingKey].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVImageBufferPixelAspectRatioHorizontalSpacingKeyRef corefoundation.CFStringRef
	// KCVImageBufferPixelAspectRatioKey is a key to the dictionary describing the pixel aspect ratio for the image buffer.
	//
	// See: https://developer.apple.com/documentation/CoreVideo/kCVImageBufferPixelAspectRatioKey
	KCVImageBufferPixelAspectRatioKey string
	// KCVImageBufferPixelAspectRatioKeyRef is the borrowed native CFStringRef for [KCVImageBufferPixelAspectRatioKey].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVImageBufferPixelAspectRatioKeyRef corefoundation.CFStringRef
	// KCVImageBufferPixelAspectRatioVerticalSpacingKey is a key to the vertical component of the image buffer aspect ratio.
	//
	// See: https://developer.apple.com/documentation/CoreVideo/kCVImageBufferPixelAspectRatioVerticalSpacingKey
	KCVImageBufferPixelAspectRatioVerticalSpacingKey string
	// KCVImageBufferPixelAspectRatioVerticalSpacingKeyRef is the borrowed native CFStringRef for [KCVImageBufferPixelAspectRatioVerticalSpacingKey].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVImageBufferPixelAspectRatioVerticalSpacingKeyRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/CoreVideo/kCVImageBufferPostDecodeProcessingFrameMetadataKey
	KCVImageBufferPostDecodeProcessingFrameMetadataKey string
	// KCVImageBufferPostDecodeProcessingFrameMetadataKeyRef is the borrowed native CFStringRef for [KCVImageBufferPostDecodeProcessingFrameMetadataKey].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVImageBufferPostDecodeProcessingFrameMetadataKeyRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/CoreVideo/kCVImageBufferPostDecodeProcessingSequenceMetadataKey
	KCVImageBufferPostDecodeProcessingSequenceMetadataKey string
	// KCVImageBufferPostDecodeProcessingSequenceMetadataKeyRef is the borrowed native CFStringRef for [KCVImageBufferPostDecodeProcessingSequenceMetadataKey].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVImageBufferPostDecodeProcessingSequenceMetadataKeyRef corefoundation.CFStringRef
	// KCVImageBufferPreferredCleanApertureKey is a key to the dictionary describing the preferred clean aperture for the image buffer.
	//
	// See: https://developer.apple.com/documentation/CoreVideo/kCVImageBufferPreferredCleanApertureKey
	KCVImageBufferPreferredCleanApertureKey string
	// KCVImageBufferPreferredCleanApertureKeyRef is the borrowed native CFStringRef for [KCVImageBufferPreferredCleanApertureKey].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVImageBufferPreferredCleanApertureKeyRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/CoreVideo/kCVImageBufferRegionOfInterestKey
	KCVImageBufferRegionOfInterestKey string
	// KCVImageBufferRegionOfInterestKeyRef is the borrowed native CFStringRef for [KCVImageBufferRegionOfInterestKey].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVImageBufferRegionOfInterestKeyRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/CoreVideo/kCVImageBufferSceneIlluminationKey
	KCVImageBufferSceneIlluminationKey string
	// KCVImageBufferSceneIlluminationKeyRef is the borrowed native CFStringRef for [KCVImageBufferSceneIlluminationKey].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVImageBufferSceneIlluminationKeyRef corefoundation.CFStringRef
	// KCVImageBufferTransferFunctionKey is a key to the transfer function for the image buffer.
	//
	// See: https://developer.apple.com/documentation/CoreVideo/kCVImageBufferTransferFunctionKey
	KCVImageBufferTransferFunctionKey string
	// KCVImageBufferTransferFunctionKeyRef is the borrowed native CFStringRef for [KCVImageBufferTransferFunctionKey].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVImageBufferTransferFunctionKeyRef corefoundation.CFStringRef
	// KCVImageBufferTransferFunction_EBU_3213 is a key to the transfer function that follows the EBU 3213 standard.
	//
	// Deprecated: Deprecated since macOS 10.6. Use [kCVImageBufferTransferFunction_ITU_R_709_2](<https://developer.apple.com/documentation/CoreVideo/kCVImageBufferTransferFunction_ITU_R_709_2>) instead.
	//
	// See: https://developer.apple.com/documentation/CoreVideo/kCVImageBufferTransferFunction_EBU_3213
	KCVImageBufferTransferFunction_EBU_3213 string
	// KCVImageBufferTransferFunction_EBU_3213Ref is the borrowed native CFStringRef for [KCVImageBufferTransferFunction_EBU_3213].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVImageBufferTransferFunction_EBU_3213Ref corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/CoreVideo/kCVImageBufferTransferFunction_ITU_R_2020
	KCVImageBufferTransferFunction_ITU_R_2020 string
	// KCVImageBufferTransferFunction_ITU_R_2020Ref is the borrowed native CFStringRef for [KCVImageBufferTransferFunction_ITU_R_2020].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVImageBufferTransferFunction_ITU_R_2020Ref corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/CoreVideo/kCVImageBufferTransferFunction_ITU_R_2100_HLG
	KCVImageBufferTransferFunction_ITU_R_2100_HLG string
	// KCVImageBufferTransferFunction_ITU_R_2100_HLGRef is the borrowed native CFStringRef for [KCVImageBufferTransferFunction_ITU_R_2100_HLG].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVImageBufferTransferFunction_ITU_R_2100_HLGRef corefoundation.CFStringRef
	// KCVImageBufferTransferFunction_ITU_R_709_2 is a key to the transfer function for high-definition and standard-definition video.
	//
	// See: https://developer.apple.com/documentation/CoreVideo/kCVImageBufferTransferFunction_ITU_R_709_2
	KCVImageBufferTransferFunction_ITU_R_709_2 string
	// KCVImageBufferTransferFunction_ITU_R_709_2Ref is the borrowed native CFStringRef for [KCVImageBufferTransferFunction_ITU_R_709_2].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVImageBufferTransferFunction_ITU_R_709_2Ref corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/CoreVideo/kCVImageBufferTransferFunction_Linear
	KCVImageBufferTransferFunction_Linear string
	// KCVImageBufferTransferFunction_LinearRef is the borrowed native CFStringRef for [KCVImageBufferTransferFunction_Linear].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVImageBufferTransferFunction_LinearRef corefoundation.CFStringRef
	// KCVImageBufferTransferFunction_SMPTE_240M_1995 is a key to the transfer function for HDTV interim video.
	//
	// See: https://developer.apple.com/documentation/CoreVideo/kCVImageBufferTransferFunction_SMPTE_240M_1995
	KCVImageBufferTransferFunction_SMPTE_240M_1995 string
	// KCVImageBufferTransferFunction_SMPTE_240M_1995Ref is the borrowed native CFStringRef for [KCVImageBufferTransferFunction_SMPTE_240M_1995].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVImageBufferTransferFunction_SMPTE_240M_1995Ref corefoundation.CFStringRef
	// KCVImageBufferTransferFunction_SMPTE_C is a key to the transfer function for standard-definition video.
	//
	// Deprecated: Deprecated since macOS 10.6. Use [kCVImageBufferTransferFunction_ITU_R_709_2](<https://developer.apple.com/documentation/CoreVideo/kCVImageBufferTransferFunction_ITU_R_709_2>) instead.
	//
	// See: https://developer.apple.com/documentation/CoreVideo/kCVImageBufferTransferFunction_SMPTE_C
	KCVImageBufferTransferFunction_SMPTE_C string
	// KCVImageBufferTransferFunction_SMPTE_CRef is the borrowed native CFStringRef for [KCVImageBufferTransferFunction_SMPTE_C].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVImageBufferTransferFunction_SMPTE_CRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/CoreVideo/kCVImageBufferTransferFunction_SMPTE_ST_2084_PQ
	KCVImageBufferTransferFunction_SMPTE_ST_2084_PQ string
	// KCVImageBufferTransferFunction_SMPTE_ST_2084_PQRef is the borrowed native CFStringRef for [KCVImageBufferTransferFunction_SMPTE_ST_2084_PQ].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVImageBufferTransferFunction_SMPTE_ST_2084_PQRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/CoreVideo/kCVImageBufferTransferFunction_SMPTE_ST_428_1
	KCVImageBufferTransferFunction_SMPTE_ST_428_1 string
	// KCVImageBufferTransferFunction_SMPTE_ST_428_1Ref is the borrowed native CFStringRef for [KCVImageBufferTransferFunction_SMPTE_ST_428_1].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVImageBufferTransferFunction_SMPTE_ST_428_1Ref corefoundation.CFStringRef
	// KCVImageBufferTransferFunction_UseGamma is a key to the transfer function that’s defined by the gamma level value of the image buffer.
	//
	// See: https://developer.apple.com/documentation/CoreVideo/kCVImageBufferTransferFunction_UseGamma
	KCVImageBufferTransferFunction_UseGamma string
	// KCVImageBufferTransferFunction_UseGammaRef is the borrowed native CFStringRef for [KCVImageBufferTransferFunction_UseGamma].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVImageBufferTransferFunction_UseGammaRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/CoreVideo/kCVImageBufferTransferFunction_sRGB
	KCVImageBufferTransferFunction_sRGB string
	// KCVImageBufferTransferFunction_sRGBRef is the borrowed native CFStringRef for [KCVImageBufferTransferFunction_sRGB].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVImageBufferTransferFunction_sRGBRef corefoundation.CFStringRef
	// KCVImageBufferYCbCrMatrixKey is a key to the YCbCr to RGB color conversion matrix for the image buffer.
	//
	// See: https://developer.apple.com/documentation/CoreVideo/kCVImageBufferYCbCrMatrixKey
	KCVImageBufferYCbCrMatrixKey string
	// KCVImageBufferYCbCrMatrixKeyRef is the borrowed native CFStringRef for [KCVImageBufferYCbCrMatrixKey].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVImageBufferYCbCrMatrixKeyRef corefoundation.CFStringRef
	//
	// Deprecated: Deprecated since macOS 11.0. This value is no longer supported.
	//
	// See: https://developer.apple.com/documentation/CoreVideo/kCVImageBufferYCbCrMatrix_DCI_P3
	KCVImageBufferYCbCrMatrix_DCI_P3 string
	// KCVImageBufferYCbCrMatrix_DCI_P3Ref is the borrowed native CFStringRef for [KCVImageBufferYCbCrMatrix_DCI_P3].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVImageBufferYCbCrMatrix_DCI_P3Ref corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/CoreVideo/kCVImageBufferYCbCrMatrix_ITU_R_2020
	KCVImageBufferYCbCrMatrix_ITU_R_2020 string
	// KCVImageBufferYCbCrMatrix_ITU_R_2020Ref is the borrowed native CFStringRef for [KCVImageBufferYCbCrMatrix_ITU_R_2020].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVImageBufferYCbCrMatrix_ITU_R_2020Ref corefoundation.CFStringRef
	// KCVImageBufferYCbCrMatrix_ITU_R_601_4 is a key to the conversion matrix for standard digital television images, that follows the ITU R 601 standard.
	//
	// See: https://developer.apple.com/documentation/CoreVideo/kCVImageBufferYCbCrMatrix_ITU_R_601_4
	KCVImageBufferYCbCrMatrix_ITU_R_601_4 string
	// KCVImageBufferYCbCrMatrix_ITU_R_601_4Ref is the borrowed native CFStringRef for [KCVImageBufferYCbCrMatrix_ITU_R_601_4].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVImageBufferYCbCrMatrix_ITU_R_601_4Ref corefoundation.CFStringRef
	// KCVImageBufferYCbCrMatrix_ITU_R_709_2 is a key to the conversion matrix for HDTV digital television images, that follows the ITU R 709 standard.
	//
	// See: https://developer.apple.com/documentation/CoreVideo/kCVImageBufferYCbCrMatrix_ITU_R_709_2
	KCVImageBufferYCbCrMatrix_ITU_R_709_2 string
	// KCVImageBufferYCbCrMatrix_ITU_R_709_2Ref is the borrowed native CFStringRef for [KCVImageBufferYCbCrMatrix_ITU_R_709_2].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVImageBufferYCbCrMatrix_ITU_R_709_2Ref corefoundation.CFStringRef
	//
	// Deprecated: Deprecated since macOS 11.0. This value is no longer supported.
	//
	// See: https://developer.apple.com/documentation/CoreVideo/kCVImageBufferYCbCrMatrix_P3_D65
	KCVImageBufferYCbCrMatrix_P3_D65 string
	// KCVImageBufferYCbCrMatrix_P3_D65Ref is the borrowed native CFStringRef for [KCVImageBufferYCbCrMatrix_P3_D65].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVImageBufferYCbCrMatrix_P3_D65Ref corefoundation.CFStringRef
	// KCVImageBufferYCbCrMatrix_SMPTE_240M_1995 is a key to the conversion matrix for 1920 x 1135 HDTV images, that follows the SMPTE 240M 1995 standard.
	//
	// See: https://developer.apple.com/documentation/CoreVideo/kCVImageBufferYCbCrMatrix_SMPTE_240M_1995
	KCVImageBufferYCbCrMatrix_SMPTE_240M_1995 string
	// KCVImageBufferYCbCrMatrix_SMPTE_240M_1995Ref is the borrowed native CFStringRef for [KCVImageBufferYCbCrMatrix_SMPTE_240M_1995].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVImageBufferYCbCrMatrix_SMPTE_240M_1995Ref corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/CoreVideo/kCVMetalBufferCacheMaximumBufferAgeKey
	KCVMetalBufferCacheMaximumBufferAgeKey string
	// KCVMetalBufferCacheMaximumBufferAgeKeyRef is the borrowed native CFStringRef for [KCVMetalBufferCacheMaximumBufferAgeKey].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVMetalBufferCacheMaximumBufferAgeKeyRef corefoundation.CFStringRef
	// KCVMetalTextureCacheMaximumTextureAgeKey is the length of time, in seconds, before the cache is automatically evicted.
	//
	// See: https://developer.apple.com/documentation/CoreVideo/kCVMetalTextureCacheMaximumTextureAgeKey
	KCVMetalTextureCacheMaximumTextureAgeKey string
	// KCVMetalTextureCacheMaximumTextureAgeKeyRef is the borrowed native CFStringRef for [KCVMetalTextureCacheMaximumTextureAgeKey].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVMetalTextureCacheMaximumTextureAgeKeyRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/CoreVideo/kCVMetalTextureStorageMode
	KCVMetalTextureStorageMode string
	// KCVMetalTextureStorageModeRef is the borrowed native CFStringRef for [KCVMetalTextureStorageMode].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVMetalTextureStorageModeRef corefoundation.CFStringRef
	// KCVMetalTextureUsage is the set of options that define how you can use a texture on the GPU.
	//
	// See: https://developer.apple.com/documentation/CoreVideo/kCVMetalTextureUsage
	KCVMetalTextureUsage string
	// KCVMetalTextureUsageRef is the borrowed native CFStringRef for [KCVMetalTextureUsage].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVMetalTextureUsageRef corefoundation.CFStringRef
	// KCVOpenGLBufferHeight is the height of the buffer.
	//
	// Deprecated: Deprecated since macOS 10.14. OpenGL/OpenGLES is no longer supported. Use Metal APIs instead. (Define COREVIDEO_SILENCE_GL_DEPRECATION to silence these warnings)
	//
	// See: https://developer.apple.com/documentation/CoreVideo/kCVOpenGLBufferHeight
	KCVOpenGLBufferHeight string
	// KCVOpenGLBufferHeightRef is the borrowed native CFStringRef for [KCVOpenGLBufferHeight].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVOpenGLBufferHeightRef corefoundation.CFStringRef
	// KCVOpenGLBufferInternalFormat is the OpenGL internal format of this buffer.
	//
	// Deprecated: Deprecated since macOS 10.14. OpenGL/OpenGLES is no longer supported. Use Metal APIs instead. (Define COREVIDEO_SILENCE_GL_DEPRECATION to silence these warnings)
	//
	// See: https://developer.apple.com/documentation/CoreVideo/kCVOpenGLBufferInternalFormat
	KCVOpenGLBufferInternalFormat string
	// KCVOpenGLBufferInternalFormatRef is the borrowed native CFStringRef for [KCVOpenGLBufferInternalFormat].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVOpenGLBufferInternalFormatRef corefoundation.CFStringRef
	// KCVOpenGLBufferMaximumMipmapLevel is the maximum mipmap level for this buffer.
	//
	// Deprecated: Deprecated since macOS 10.14. OpenGL/OpenGLES is no longer supported. Use Metal APIs instead. (Define COREVIDEO_SILENCE_GL_DEPRECATION to silence these warnings)
	//
	// See: https://developer.apple.com/documentation/CoreVideo/kCVOpenGLBufferMaximumMipmapLevel
	KCVOpenGLBufferMaximumMipmapLevel string
	// KCVOpenGLBufferMaximumMipmapLevelRef is the borrowed native CFStringRef for [KCVOpenGLBufferMaximumMipmapLevel].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVOpenGLBufferMaximumMipmapLevelRef corefoundation.CFStringRef
	// KCVOpenGLBufferPoolMaximumBufferAgeKey is the maximum time that unused buffers should be kept before they are deallocated (type [CFAbsoluteTime]).
	//
	// Deprecated: Deprecated since macOS 10.14. OpenGL/OpenGLES is no longer supported. Use Metal APIs instead. (Define COREVIDEO_SILENCE_GL_DEPRECATION to silence these warnings)
	//
	// See: https://developer.apple.com/documentation/CoreVideo/kCVOpenGLBufferPoolMaximumBufferAgeKey
	KCVOpenGLBufferPoolMaximumBufferAgeKey string
	// KCVOpenGLBufferPoolMaximumBufferAgeKeyRef is the borrowed native CFStringRef for [KCVOpenGLBufferPoolMaximumBufferAgeKey].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVOpenGLBufferPoolMaximumBufferAgeKeyRef corefoundation.CFStringRef
	// KCVOpenGLBufferPoolMinimumBufferCountKey is the minimum number of buffers to be kept in the pool (type [CFNumber]).
	//
	// Deprecated: Deprecated since macOS 10.14. OpenGL/OpenGLES is no longer supported. Use Metal APIs instead. (Define COREVIDEO_SILENCE_GL_DEPRECATION to silence these warnings)
	//
	// See: https://developer.apple.com/documentation/CoreVideo/kCVOpenGLBufferPoolMinimumBufferCountKey
	KCVOpenGLBufferPoolMinimumBufferCountKey string
	// KCVOpenGLBufferPoolMinimumBufferCountKeyRef is the borrowed native CFStringRef for [KCVOpenGLBufferPoolMinimumBufferCountKey].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVOpenGLBufferPoolMinimumBufferCountKeyRef corefoundation.CFStringRef
	// KCVOpenGLBufferTarget is the OpenGL target for this buffer.
	//
	// Deprecated: Deprecated since macOS 10.14. OpenGL/OpenGLES is no longer supported. Use Metal APIs instead. (Define COREVIDEO_SILENCE_GL_DEPRECATION to silence these warnings)
	//
	// See: https://developer.apple.com/documentation/CoreVideo/kCVOpenGLBufferTarget
	KCVOpenGLBufferTarget string
	// KCVOpenGLBufferTargetRef is the borrowed native CFStringRef for [KCVOpenGLBufferTarget].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVOpenGLBufferTargetRef corefoundation.CFStringRef
	// KCVOpenGLBufferWidth is the width of the buffer.
	//
	// Deprecated: Deprecated since macOS 10.14. OpenGL/OpenGLES is no longer supported. Use Metal APIs instead. (Define COREVIDEO_SILENCE_GL_DEPRECATION to silence these warnings)
	//
	// See: https://developer.apple.com/documentation/CoreVideo/kCVOpenGLBufferWidth
	KCVOpenGLBufferWidth string
	// KCVOpenGLBufferWidthRef is the borrowed native CFStringRef for [KCVOpenGLBufferWidth].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVOpenGLBufferWidthRef corefoundation.CFStringRef
	// KCVOpenGLTextureCacheChromaSamplingModeAutomatic is the default mode if not otherwise specified.
	//
	// Deprecated: Deprecated since macOS 10.14. OpenGL/OpenGLES is no longer supported. Use Metal APIs instead. (Define COREVIDEO_SILENCE_GL_DEPRECATION to silence these warnings)
	//
	// See: https://developer.apple.com/documentation/CoreVideo/kCVOpenGLTextureCacheChromaSamplingModeAutomatic
	KCVOpenGLTextureCacheChromaSamplingModeAutomatic string
	// KCVOpenGLTextureCacheChromaSamplingModeAutomaticRef is the borrowed native CFStringRef for [KCVOpenGLTextureCacheChromaSamplingModeAutomatic].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVOpenGLTextureCacheChromaSamplingModeAutomaticRef corefoundation.CFStringRef
	// KCVOpenGLTextureCacheChromaSamplingModeBestPerformance is set the chroma sample mode to use the most performant way possible.
	//
	// Deprecated: Deprecated since macOS 10.14. OpenGL/OpenGLES is no longer supported. Use Metal APIs instead. (Define COREVIDEO_SILENCE_GL_DEPRECATION to silence these warnings)
	//
	// See: https://developer.apple.com/documentation/CoreVideo/kCVOpenGLTextureCacheChromaSamplingModeBestPerformance
	KCVOpenGLTextureCacheChromaSamplingModeBestPerformance string
	// KCVOpenGLTextureCacheChromaSamplingModeBestPerformanceRef is the borrowed native CFStringRef for [KCVOpenGLTextureCacheChromaSamplingModeBestPerformance].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVOpenGLTextureCacheChromaSamplingModeBestPerformanceRef corefoundation.CFStringRef
	// KCVOpenGLTextureCacheChromaSamplingModeHighestQuality is forces the highest quality regardless of performance impact.
	//
	// Deprecated: Deprecated since macOS 10.14. OpenGL/OpenGLES is no longer supported. Use Metal APIs instead. (Define COREVIDEO_SILENCE_GL_DEPRECATION to silence these warnings)
	//
	// See: https://developer.apple.com/documentation/CoreVideo/kCVOpenGLTextureCacheChromaSamplingModeHighestQuality
	KCVOpenGLTextureCacheChromaSamplingModeHighestQuality string
	// KCVOpenGLTextureCacheChromaSamplingModeHighestQualityRef is the borrowed native CFStringRef for [KCVOpenGLTextureCacheChromaSamplingModeHighestQuality].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVOpenGLTextureCacheChromaSamplingModeHighestQualityRef corefoundation.CFStringRef
	// KCVOpenGLTextureCacheChromaSamplingModeKey is the key used to define the cache’s requested chroma sampling mode.
	//
	// Deprecated: Deprecated since macOS 10.14. OpenGL/OpenGLES is no longer supported. Use Metal APIs instead. (Define COREVIDEO_SILENCE_GL_DEPRECATION to silence these warnings)
	//
	// See: https://developer.apple.com/documentation/CoreVideo/kCVOpenGLTextureCacheChromaSamplingModeKey
	KCVOpenGLTextureCacheChromaSamplingModeKey string
	// KCVOpenGLTextureCacheChromaSamplingModeKeyRef is the borrowed native CFStringRef for [KCVOpenGLTextureCacheChromaSamplingModeKey].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVOpenGLTextureCacheChromaSamplingModeKeyRef corefoundation.CFStringRef
	// KCVPixelBufferBytesPerRowAlignmentKey is a key to a number that specifies the alignment of number of bytes per row in the pixel buffer.
	//
	// See: https://developer.apple.com/documentation/CoreVideo/kCVPixelBufferBytesPerRowAlignmentKey
	KCVPixelBufferBytesPerRowAlignmentKey string
	// KCVPixelBufferBytesPerRowAlignmentKeyRef is the borrowed native CFStringRef for [KCVPixelBufferBytesPerRowAlignmentKey].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVPixelBufferBytesPerRowAlignmentKeyRef corefoundation.CFStringRef
	// KCVPixelBufferCGBitmapContextCompatibilityKey is a key to a Boolean value that indicates whether the pixel buffer is compatible with Core Graphics bitmap contexts.
	//
	// See: https://developer.apple.com/documentation/CoreVideo/kCVPixelBufferCGBitmapContextCompatibilityKey
	KCVPixelBufferCGBitmapContextCompatibilityKey string
	// KCVPixelBufferCGBitmapContextCompatibilityKeyRef is the borrowed native CFStringRef for [KCVPixelBufferCGBitmapContextCompatibilityKey].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVPixelBufferCGBitmapContextCompatibilityKeyRef corefoundation.CFStringRef
	// KCVPixelBufferCGImageCompatibilityKey is a key to a Boolean value that indicates whether the pixel buffer is compatible with Core Graphics bitmap image types.
	//
	// See: https://developer.apple.com/documentation/CoreVideo/kCVPixelBufferCGImageCompatibilityKey
	KCVPixelBufferCGImageCompatibilityKey string
	// KCVPixelBufferCGImageCompatibilityKeyRef is the borrowed native CFStringRef for [KCVPixelBufferCGImageCompatibilityKey].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVPixelBufferCGImageCompatibilityKeyRef corefoundation.CFStringRef
	// KCVPixelBufferExtendedPixelsBottomKey is a key to the number of pixels padding the bottom of the image.
	//
	// See: https://developer.apple.com/documentation/CoreVideo/kCVPixelBufferExtendedPixelsBottomKey
	KCVPixelBufferExtendedPixelsBottomKey string
	// KCVPixelBufferExtendedPixelsBottomKeyRef is the borrowed native CFStringRef for [KCVPixelBufferExtendedPixelsBottomKey].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVPixelBufferExtendedPixelsBottomKeyRef corefoundation.CFStringRef
	// KCVPixelBufferExtendedPixelsLeftKey is a key to the number of pixels padding the left of the image.
	//
	// See: https://developer.apple.com/documentation/CoreVideo/kCVPixelBufferExtendedPixelsLeftKey
	KCVPixelBufferExtendedPixelsLeftKey string
	// KCVPixelBufferExtendedPixelsLeftKeyRef is the borrowed native CFStringRef for [KCVPixelBufferExtendedPixelsLeftKey].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVPixelBufferExtendedPixelsLeftKeyRef corefoundation.CFStringRef
	// KCVPixelBufferExtendedPixelsRightKey is a key to the number of pixels padding the right of the image.
	//
	// See: https://developer.apple.com/documentation/CoreVideo/kCVPixelBufferExtendedPixelsRightKey
	KCVPixelBufferExtendedPixelsRightKey string
	// KCVPixelBufferExtendedPixelsRightKeyRef is the borrowed native CFStringRef for [KCVPixelBufferExtendedPixelsRightKey].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVPixelBufferExtendedPixelsRightKeyRef corefoundation.CFStringRef
	// KCVPixelBufferExtendedPixelsTopKey is a key to the number of pixels padding the top of the image.
	//
	// See: https://developer.apple.com/documentation/CoreVideo/kCVPixelBufferExtendedPixelsTopKey
	KCVPixelBufferExtendedPixelsTopKey string
	// KCVPixelBufferExtendedPixelsTopKeyRef is the borrowed native CFStringRef for [KCVPixelBufferExtendedPixelsTopKey].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVPixelBufferExtendedPixelsTopKeyRef corefoundation.CFStringRef
	// KCVPixelBufferHeightKey is a key to the height of the pixel buffer.
	//
	// See: https://developer.apple.com/documentation/CoreVideo/kCVPixelBufferHeightKey
	KCVPixelBufferHeightKey string
	// KCVPixelBufferHeightKeyRef is the borrowed native CFStringRef for [KCVPixelBufferHeightKey].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVPixelBufferHeightKeyRef corefoundation.CFStringRef
	// KCVPixelBufferIOSurfaceCoreAnimationCompatibilityKey is a key to a Boolean value that indicates whether Core Animation can display the pixel buffer.
	//
	// See: https://developer.apple.com/documentation/CoreVideo/kCVPixelBufferIOSurfaceCoreAnimationCompatibilityKey
	KCVPixelBufferIOSurfaceCoreAnimationCompatibilityKey string
	// KCVPixelBufferIOSurfaceCoreAnimationCompatibilityKeyRef is the borrowed native CFStringRef for [KCVPixelBufferIOSurfaceCoreAnimationCompatibilityKey].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVPixelBufferIOSurfaceCoreAnimationCompatibilityKeyRef corefoundation.CFStringRef
	// KCVPixelBufferIOSurfaceOpenGLFBOCompatibilityKey is a key to a Boolean value that indicates whether OpenGL can create a valid texture for use as a color buffer attachment.
	//
	// See: https://developer.apple.com/documentation/CoreVideo/kCVPixelBufferIOSurfaceOpenGLFBOCompatibilityKey
	KCVPixelBufferIOSurfaceOpenGLFBOCompatibilityKey string
	// KCVPixelBufferIOSurfaceOpenGLFBOCompatibilityKeyRef is the borrowed native CFStringRef for [KCVPixelBufferIOSurfaceOpenGLFBOCompatibilityKey].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVPixelBufferIOSurfaceOpenGLFBOCompatibilityKeyRef corefoundation.CFStringRef
	// KCVPixelBufferIOSurfaceOpenGLTextureCompatibilityKey is a key to a Boolean value that indicates whether OpenGL can create a valid texture object from the IOSurface-backed pixel buffer.
	//
	// See: https://developer.apple.com/documentation/CoreVideo/kCVPixelBufferIOSurfaceOpenGLTextureCompatibilityKey
	KCVPixelBufferIOSurfaceOpenGLTextureCompatibilityKey string
	// KCVPixelBufferIOSurfaceOpenGLTextureCompatibilityKeyRef is the borrowed native CFStringRef for [KCVPixelBufferIOSurfaceOpenGLTextureCompatibilityKey].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVPixelBufferIOSurfaceOpenGLTextureCompatibilityKeyRef corefoundation.CFStringRef
	// KCVPixelBufferIOSurfacePropertiesKey is a key to the dictionary containing optional properties for the IOSurface framework.
	//
	// See: https://developer.apple.com/documentation/CoreVideo/kCVPixelBufferIOSurfacePropertiesKey
	KCVPixelBufferIOSurfacePropertiesKey string
	// KCVPixelBufferIOSurfacePropertiesKeyRef is the borrowed native CFStringRef for [KCVPixelBufferIOSurfacePropertiesKey].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVPixelBufferIOSurfacePropertiesKeyRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/CoreVideo/kCVPixelBufferIOSurfacePurgeableKey
	KCVPixelBufferIOSurfacePurgeableKey string
	// KCVPixelBufferIOSurfacePurgeableKeyRef is the borrowed native CFStringRef for [KCVPixelBufferIOSurfacePurgeableKey].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVPixelBufferIOSurfacePurgeableKeyRef corefoundation.CFStringRef
	// KCVPixelBufferMemoryAllocatorKey is a key to the allocator that the system uses to create the pixel buffer.
	//
	// See: https://developer.apple.com/documentation/CoreVideo/kCVPixelBufferMemoryAllocatorKey
	KCVPixelBufferMemoryAllocatorKey string
	// KCVPixelBufferMemoryAllocatorKeyRef is the borrowed native CFStringRef for [KCVPixelBufferMemoryAllocatorKey].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVPixelBufferMemoryAllocatorKeyRef corefoundation.CFStringRef
	// KCVPixelBufferMetalCompatibilityKey is a key to a Boolean value that indicates whether the pixel buffer is compatible with the Metal framework.
	//
	// See: https://developer.apple.com/documentation/CoreVideo/kCVPixelBufferMetalCompatibilityKey
	KCVPixelBufferMetalCompatibilityKey string
	// KCVPixelBufferMetalCompatibilityKeyRef is the borrowed native CFStringRef for [KCVPixelBufferMetalCompatibilityKey].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVPixelBufferMetalCompatibilityKeyRef corefoundation.CFStringRef
	// KCVPixelBufferOpenGLCompatibilityKey is a key to a Boolean value that indicates whether the pixel buffer is compatible with OpenGL contexts.
	//
	// See: https://developer.apple.com/documentation/CoreVideo/kCVPixelBufferOpenGLCompatibilityKey
	KCVPixelBufferOpenGLCompatibilityKey string
	// KCVPixelBufferOpenGLCompatibilityKeyRef is the borrowed native CFStringRef for [KCVPixelBufferOpenGLCompatibilityKey].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVPixelBufferOpenGLCompatibilityKeyRef corefoundation.CFStringRef
	// KCVPixelBufferOpenGLTextureCacheCompatibilityKey is a key to a Boolean value that indicates whether OpenGL performs format conversions of the texture-cache data in a shader.
	//
	// See: https://developer.apple.com/documentation/CoreVideo/kCVPixelBufferOpenGLTextureCacheCompatibilityKey
	KCVPixelBufferOpenGLTextureCacheCompatibilityKey string
	// KCVPixelBufferOpenGLTextureCacheCompatibilityKeyRef is the borrowed native CFStringRef for [KCVPixelBufferOpenGLTextureCacheCompatibilityKey].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVPixelBufferOpenGLTextureCacheCompatibilityKeyRef corefoundation.CFStringRef
	// KCVPixelBufferPixelFormatTypeKey is a key to one or more pixel buffer format types.
	//
	// See: https://developer.apple.com/documentation/CoreVideo/kCVPixelBufferPixelFormatTypeKey
	KCVPixelBufferPixelFormatTypeKey string
	// KCVPixelBufferPixelFormatTypeKeyRef is the borrowed native CFStringRef for [KCVPixelBufferPixelFormatTypeKey].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVPixelBufferPixelFormatTypeKeyRef corefoundation.CFStringRef
	// KCVPixelBufferPlaneAlignmentKey is a key to a number that specifies the alignment of the planes in the pixel buffer.
	//
	// See: https://developer.apple.com/documentation/CoreVideo/kCVPixelBufferPlaneAlignmentKey
	KCVPixelBufferPlaneAlignmentKey string
	// KCVPixelBufferPlaneAlignmentKeyRef is the borrowed native CFStringRef for [KCVPixelBufferPlaneAlignmentKey].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVPixelBufferPlaneAlignmentKeyRef corefoundation.CFStringRef
	// KCVPixelBufferPoolAllocationThresholdKey is the key you use to set the auxiliary attributes dictionary.
	//
	// See: https://developer.apple.com/documentation/CoreVideo/kCVPixelBufferPoolAllocationThresholdKey
	KCVPixelBufferPoolAllocationThresholdKey string
	// KCVPixelBufferPoolAllocationThresholdKeyRef is the borrowed native CFStringRef for [KCVPixelBufferPoolAllocationThresholdKey].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVPixelBufferPoolAllocationThresholdKeyRef corefoundation.CFStringRef
	// KCVPixelBufferPoolFreeBufferNotification is a notification that the system posts if a buffer becomes available after it fails to create a pixel buffer with auxiliary attributes because it exceeded the threshold you specified.
	//
	// See: https://developer.apple.com/documentation/CoreVideo/kCVPixelBufferPoolFreeBufferNotification
	KCVPixelBufferPoolFreeBufferNotification string
	// KCVPixelBufferPoolFreeBufferNotificationRef is the borrowed native CFStringRef for [KCVPixelBufferPoolFreeBufferNotification].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVPixelBufferPoolFreeBufferNotificationRef corefoundation.CFStringRef
	// KCVPixelBufferPoolMaximumBufferAgeKey is the key you use to set the maximum allowable age for a buffer in the pixel buffer pool.
	//
	// See: https://developer.apple.com/documentation/CoreVideo/kCVPixelBufferPoolMaximumBufferAgeKey
	KCVPixelBufferPoolMaximumBufferAgeKey string
	// KCVPixelBufferPoolMaximumBufferAgeKeyRef is the borrowed native CFStringRef for [KCVPixelBufferPoolMaximumBufferAgeKey].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVPixelBufferPoolMaximumBufferAgeKeyRef corefoundation.CFStringRef
	// KCVPixelBufferPoolMinimumBufferCountKey is the minimum number of buffers allowed in the pixel buffer pool.
	//
	// See: https://developer.apple.com/documentation/CoreVideo/kCVPixelBufferPoolMinimumBufferCountKey
	KCVPixelBufferPoolMinimumBufferCountKey string
	// KCVPixelBufferPoolMinimumBufferCountKeyRef is the borrowed native CFStringRef for [KCVPixelBufferPoolMinimumBufferCountKey].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVPixelBufferPoolMinimumBufferCountKeyRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/CoreVideo/kCVPixelBufferProResRAWKey_BlackLevel
	KCVPixelBufferProResRAWKey_BlackLevel string
	// KCVPixelBufferProResRAWKey_BlackLevelRef is the borrowed native CFStringRef for [KCVPixelBufferProResRAWKey_BlackLevel].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVPixelBufferProResRAWKey_BlackLevelRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/CoreVideo/kCVPixelBufferProResRAWKey_ColorMatrix
	KCVPixelBufferProResRAWKey_ColorMatrix string
	// KCVPixelBufferProResRAWKey_ColorMatrixRef is the borrowed native CFStringRef for [KCVPixelBufferProResRAWKey_ColorMatrix].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVPixelBufferProResRAWKey_ColorMatrixRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/CoreVideo/kCVPixelBufferProResRAWKey_GainFactor
	KCVPixelBufferProResRAWKey_GainFactor string
	// KCVPixelBufferProResRAWKey_GainFactorRef is the borrowed native CFStringRef for [KCVPixelBufferProResRAWKey_GainFactor].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVPixelBufferProResRAWKey_GainFactorRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/CoreVideo/kCVPixelBufferProResRAWKey_MetadataExtension
	KCVPixelBufferProResRAWKey_MetadataExtension string
	// KCVPixelBufferProResRAWKey_MetadataExtensionRef is the borrowed native CFStringRef for [KCVPixelBufferProResRAWKey_MetadataExtension].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVPixelBufferProResRAWKey_MetadataExtensionRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/CoreVideo/kCVPixelBufferProResRAWKey_RecommendedCrop
	KCVPixelBufferProResRAWKey_RecommendedCrop string
	// KCVPixelBufferProResRAWKey_RecommendedCropRef is the borrowed native CFStringRef for [KCVPixelBufferProResRAWKey_RecommendedCrop].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVPixelBufferProResRAWKey_RecommendedCropRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/CoreVideo/kCVPixelBufferProResRAWKey_SenselSitingOffsets
	KCVPixelBufferProResRAWKey_SenselSitingOffsets string
	// KCVPixelBufferProResRAWKey_SenselSitingOffsetsRef is the borrowed native CFStringRef for [KCVPixelBufferProResRAWKey_SenselSitingOffsets].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVPixelBufferProResRAWKey_SenselSitingOffsetsRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/CoreVideo/kCVPixelBufferProResRAWKey_WhiteBalanceBlueFactor
	KCVPixelBufferProResRAWKey_WhiteBalanceBlueFactor string
	// KCVPixelBufferProResRAWKey_WhiteBalanceBlueFactorRef is the borrowed native CFStringRef for [KCVPixelBufferProResRAWKey_WhiteBalanceBlueFactor].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVPixelBufferProResRAWKey_WhiteBalanceBlueFactorRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/CoreVideo/kCVPixelBufferProResRAWKey_WhiteBalanceCCT
	KCVPixelBufferProResRAWKey_WhiteBalanceCCT string
	// KCVPixelBufferProResRAWKey_WhiteBalanceCCTRef is the borrowed native CFStringRef for [KCVPixelBufferProResRAWKey_WhiteBalanceCCT].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVPixelBufferProResRAWKey_WhiteBalanceCCTRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/CoreVideo/kCVPixelBufferProResRAWKey_WhiteBalanceRedFactor
	KCVPixelBufferProResRAWKey_WhiteBalanceRedFactor string
	// KCVPixelBufferProResRAWKey_WhiteBalanceRedFactorRef is the borrowed native CFStringRef for [KCVPixelBufferProResRAWKey_WhiteBalanceRedFactor].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVPixelBufferProResRAWKey_WhiteBalanceRedFactorRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/CoreVideo/kCVPixelBufferProResRAWKey_WhiteLevel
	KCVPixelBufferProResRAWKey_WhiteLevel string
	// KCVPixelBufferProResRAWKey_WhiteLevelRef is the borrowed native CFStringRef for [KCVPixelBufferProResRAWKey_WhiteLevel].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVPixelBufferProResRAWKey_WhiteLevelRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/CoreVideo/kCVPixelBufferVersatileBayerKey_BayerPattern
	KCVPixelBufferVersatileBayerKey_BayerPattern string
	// KCVPixelBufferVersatileBayerKey_BayerPatternRef is the borrowed native CFStringRef for [KCVPixelBufferVersatileBayerKey_BayerPattern].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVPixelBufferVersatileBayerKey_BayerPatternRef corefoundation.CFStringRef
	// KCVPixelBufferWidthKey is a key to the width of the pixel buffer.
	//
	// See: https://developer.apple.com/documentation/CoreVideo/kCVPixelBufferWidthKey
	KCVPixelBufferWidthKey string
	// KCVPixelBufferWidthKeyRef is the borrowed native CFStringRef for [KCVPixelBufferWidthKey].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVPixelBufferWidthKeyRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/CoreVideo/kCVPixelFormatBitsPerBlock
	KCVPixelFormatBitsPerBlock string
	// KCVPixelFormatBitsPerBlockRef is the borrowed native CFStringRef for [KCVPixelFormatBitsPerBlock].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVPixelFormatBitsPerBlockRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/CoreVideo/kCVPixelFormatBitsPerComponent
	KCVPixelFormatBitsPerComponent string
	// KCVPixelFormatBitsPerComponentRef is the borrowed native CFStringRef for [KCVPixelFormatBitsPerComponent].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVPixelFormatBitsPerComponentRef corefoundation.CFStringRef
	// KCVPixelFormatBlackBlock is the bit pattern for a block of black pixels (type [CFData]. If this key is absent, black is assumed to be all zeros. If present, this should be `bitsPerPixel` bits long; if `bitsPerPixel` is less than a byte, repeat the bit pattern for the full byte.
	//
	// See: https://developer.apple.com/documentation/CoreVideo/kCVPixelFormatBlackBlock
	KCVPixelFormatBlackBlock string
	// KCVPixelFormatBlackBlockRef is the borrowed native CFStringRef for [KCVPixelFormatBlackBlock].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVPixelFormatBlackBlockRef corefoundation.CFStringRef
	// KCVPixelFormatBlockHeight is the height, in pixels, of the smallest byte-addressable group of pixels (type [CFNumber]). Assumed to be 1 if this key is not present.
	//
	// See: https://developer.apple.com/documentation/CoreVideo/kCVPixelFormatBlockHeight
	KCVPixelFormatBlockHeight string
	// KCVPixelFormatBlockHeightRef is the borrowed native CFStringRef for [KCVPixelFormatBlockHeight].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVPixelFormatBlockHeightRef corefoundation.CFStringRef
	// KCVPixelFormatBlockHorizontalAlignment is the horizontal alignment requirements of this format (type [CFNumber]). For example,the alignment for v210 would be 8 here for the horizontal case to match the standard v210 row alignment value of 48. Assumed to be 1 if this key is not present.
	//
	// See: https://developer.apple.com/documentation/CoreVideo/kCVPixelFormatBlockHorizontalAlignment
	KCVPixelFormatBlockHorizontalAlignment string
	// KCVPixelFormatBlockHorizontalAlignmentRef is the borrowed native CFStringRef for [KCVPixelFormatBlockHorizontalAlignment].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVPixelFormatBlockHorizontalAlignmentRef corefoundation.CFStringRef
	// KCVPixelFormatBlockVerticalAlignment is the vertical alignment requirements of this format (type [CFNumber]). Assumed to be 1 if this key is not present.
	//
	// See: https://developer.apple.com/documentation/CoreVideo/kCVPixelFormatBlockVerticalAlignment
	KCVPixelFormatBlockVerticalAlignment string
	// KCVPixelFormatBlockVerticalAlignmentRef is the borrowed native CFStringRef for [KCVPixelFormatBlockVerticalAlignment].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVPixelFormatBlockVerticalAlignmentRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/CoreVideo/kCVPixelFormatBlockWidth
	KCVPixelFormatBlockWidth string
	// KCVPixelFormatBlockWidthRef is the borrowed native CFStringRef for [KCVPixelFormatBlockWidth].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVPixelFormatBlockWidthRef corefoundation.CFStringRef
	// KCVPixelFormatCGBitmapContextCompatibility is if true, this format is compatible with Core Graphics bitmap contexts(type [CFBoolean]).
	//
	// See: https://developer.apple.com/documentation/CoreVideo/kCVPixelFormatCGBitmapContextCompatibility
	KCVPixelFormatCGBitmapContextCompatibility string
	// KCVPixelFormatCGBitmapContextCompatibilityRef is the borrowed native CFStringRef for [KCVPixelFormatCGBitmapContextCompatibility].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVPixelFormatCGBitmapContextCompatibilityRef corefoundation.CFStringRef
	// KCVPixelFormatCGBitmapInfo is the Core Graphics bitmap information for this pixel format (if applicable).
	//
	// See: https://developer.apple.com/documentation/CoreVideo/kCVPixelFormatCGBitmapInfo
	KCVPixelFormatCGBitmapInfo string
	// KCVPixelFormatCGBitmapInfoRef is the borrowed native CFStringRef for [KCVPixelFormatCGBitmapInfo].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVPixelFormatCGBitmapInfoRef corefoundation.CFStringRef
	// KCVPixelFormatCGImageCompatibility is if true, this format is compatible with the [CGImage] type (type [CFBoolean]).
	//
	// See: https://developer.apple.com/documentation/CoreVideo/kCVPixelFormatCGImageCompatibility
	KCVPixelFormatCGImageCompatibility string
	// KCVPixelFormatCGImageCompatibilityRef is the borrowed native CFStringRef for [KCVPixelFormatCGImageCompatibility].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVPixelFormatCGImageCompatibilityRef corefoundation.CFStringRef
	// KCVPixelFormatCodecType is the codec type (type [CFString]). For example, `'2vuy'` or `k422YpCbCr8CodecType`.
	//
	// See: https://developer.apple.com/documentation/CoreVideo/kCVPixelFormatCodecType
	KCVPixelFormatCodecType string
	// KCVPixelFormatCodecTypeRef is the borrowed native CFStringRef for [KCVPixelFormatCodecType].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVPixelFormatCodecTypeRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/CoreVideo/kCVPixelFormatComponentRange
	KCVPixelFormatComponentRange string
	// KCVPixelFormatComponentRangeRef is the borrowed native CFStringRef for [KCVPixelFormatComponentRange].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVPixelFormatComponentRangeRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/CoreVideo/kCVPixelFormatComponentRange_FullRange
	KCVPixelFormatComponentRange_FullRange string
	// KCVPixelFormatComponentRange_FullRangeRef is the borrowed native CFStringRef for [KCVPixelFormatComponentRange_FullRange].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVPixelFormatComponentRange_FullRangeRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/CoreVideo/kCVPixelFormatComponentRange_VideoRange
	KCVPixelFormatComponentRange_VideoRange string
	// KCVPixelFormatComponentRange_VideoRangeRef is the borrowed native CFStringRef for [KCVPixelFormatComponentRange_VideoRange].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVPixelFormatComponentRange_VideoRangeRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/CoreVideo/kCVPixelFormatComponentRange_WideRange
	KCVPixelFormatComponentRange_WideRange string
	// KCVPixelFormatComponentRange_WideRangeRef is the borrowed native CFStringRef for [KCVPixelFormatComponentRange_WideRange].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVPixelFormatComponentRange_WideRangeRef corefoundation.CFStringRef
	// KCVPixelFormatConstant is the pixel format constant for QuickTime.
	//
	// See: https://developer.apple.com/documentation/CoreVideo/kCVPixelFormatConstant
	KCVPixelFormatConstant string
	// KCVPixelFormatConstantRef is the borrowed native CFStringRef for [KCVPixelFormatConstant].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVPixelFormatConstantRef corefoundation.CFStringRef
	// KCVPixelFormatContainsAlpha is a Boolean value where [kCFBooleanTrue] indicates that the format contains alpha and some images may be considered transparent; [kCFBooleanFalse] indicates that there is no alpha and images are always opaque.
	//
	// See: https://developer.apple.com/documentation/CoreVideo/kCVPixelFormatContainsAlpha
	KCVPixelFormatContainsAlpha string
	// KCVPixelFormatContainsAlphaRef is the borrowed native CFStringRef for [KCVPixelFormatContainsAlpha].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVPixelFormatContainsAlphaRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/CoreVideo/kCVPixelFormatContainsGrayscale
	KCVPixelFormatContainsGrayscale string
	// KCVPixelFormatContainsGrayscaleRef is the borrowed native CFStringRef for [KCVPixelFormatContainsGrayscale].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVPixelFormatContainsGrayscaleRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/CoreVideo/kCVPixelFormatContainsRGB
	KCVPixelFormatContainsRGB string
	// KCVPixelFormatContainsRGBRef is the borrowed native CFStringRef for [KCVPixelFormatContainsRGB].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVPixelFormatContainsRGBRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/CoreVideo/kCVPixelFormatContainsSenselArray
	KCVPixelFormatContainsSenselArray string
	// KCVPixelFormatContainsSenselArrayRef is the borrowed native CFStringRef for [KCVPixelFormatContainsSenselArray].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVPixelFormatContainsSenselArrayRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/CoreVideo/kCVPixelFormatContainsYCbCr
	KCVPixelFormatContainsYCbCr string
	// KCVPixelFormatContainsYCbCrRef is the borrowed native CFStringRef for [KCVPixelFormatContainsYCbCr].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVPixelFormatContainsYCbCrRef corefoundation.CFStringRef
	// KCVPixelFormatFillExtendedPixelsCallback is a custom extended pixel fill algorithm (type [CFData]). See [CVFillExtendedPixelsCallBack] and [CVFillExtendedPixelsCallBackData] for more information.
	//
	// See: https://developer.apple.com/documentation/CoreVideo/kCVPixelFormatFillExtendedPixelsCallback
	KCVPixelFormatFillExtendedPixelsCallback string
	// KCVPixelFormatFillExtendedPixelsCallbackRef is the borrowed native CFStringRef for [KCVPixelFormatFillExtendedPixelsCallback].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVPixelFormatFillExtendedPixelsCallbackRef corefoundation.CFStringRef
	// KCVPixelFormatFourCC is the Microsoft FourCC equivalent code for this pixel format (type [CFString]).
	//
	// See: https://developer.apple.com/documentation/CoreVideo/kCVPixelFormatFourCC
	KCVPixelFormatFourCC string
	// KCVPixelFormatFourCCRef is the borrowed native CFStringRef for [KCVPixelFormatFourCC].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVPixelFormatFourCCRef corefoundation.CFStringRef
	// KCVPixelFormatHorizontalSubsampling is horizontal subsampling information for this plane (type [CFNumber]). Assumed to be 1 if this key is not present.
	//
	// See: https://developer.apple.com/documentation/CoreVideo/kCVPixelFormatHorizontalSubsampling
	KCVPixelFormatHorizontalSubsampling string
	// KCVPixelFormatHorizontalSubsamplingRef is the borrowed native CFStringRef for [KCVPixelFormatHorizontalSubsampling].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVPixelFormatHorizontalSubsamplingRef corefoundation.CFStringRef
	// KCVPixelFormatName is the name of the pixel format (type [CFString]). This should be the same as the codec name you would use in QuickTime.
	//
	// See: https://developer.apple.com/documentation/CoreVideo/kCVPixelFormatName
	KCVPixelFormatName string
	// KCVPixelFormatNameRef is the borrowed native CFStringRef for [KCVPixelFormatName].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVPixelFormatNameRef corefoundation.CFStringRef
	// KCVPixelFormatOpenGLCompatibility is if true, this format is compatible with OpenGL (type [CFBoolean]).
	//
	// See: https://developer.apple.com/documentation/CoreVideo/kCVPixelFormatOpenGLCompatibility
	KCVPixelFormatOpenGLCompatibility string
	// KCVPixelFormatOpenGLCompatibilityRef is the borrowed native CFStringRef for [KCVPixelFormatOpenGLCompatibility].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVPixelFormatOpenGLCompatibilityRef corefoundation.CFStringRef
	// KCVPixelFormatOpenGLFormat is the OpenGL format used to describe this image plane (if applicable). See the [OpenGL specification] for possible values.
	//
	// See: https://developer.apple.com/documentation/CoreVideo/kCVPixelFormatOpenGLFormat
	KCVPixelFormatOpenGLFormat string
	// KCVPixelFormatOpenGLFormatRef is the borrowed native CFStringRef for [KCVPixelFormatOpenGLFormat].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVPixelFormatOpenGLFormatRef corefoundation.CFStringRef
	// KCVPixelFormatOpenGLInternalFormat is the OpenGL internal format for this pixel format (if applicable). See the [OpenGL specification] for possible values.
	//
	// See: https://developer.apple.com/documentation/CoreVideo/kCVPixelFormatOpenGLInternalFormat
	KCVPixelFormatOpenGLInternalFormat string
	// KCVPixelFormatOpenGLInternalFormatRef is the borrowed native CFStringRef for [KCVPixelFormatOpenGLInternalFormat].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVPixelFormatOpenGLInternalFormatRef corefoundation.CFStringRef
	// KCVPixelFormatOpenGLType is the OpenGL type to describe this image plane (if applicable). See the [OpenGL specification] for possible values.
	//
	// See: https://developer.apple.com/documentation/CoreVideo/kCVPixelFormatOpenGLType
	KCVPixelFormatOpenGLType string
	// KCVPixelFormatOpenGLTypeRef is the borrowed native CFStringRef for [KCVPixelFormatOpenGLType].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVPixelFormatOpenGLTypeRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/CoreVideo/kCVPixelFormatPlanes
	KCVPixelFormatPlanes string
	// KCVPixelFormatPlanesRef is the borrowed native CFStringRef for [KCVPixelFormatPlanes].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVPixelFormatPlanesRef corefoundation.CFStringRef
	// KCVPixelFormatQDCompatibility is if true, this format is compatible with QuickDraw (type [CFBoolean]).
	//
	// See: https://developer.apple.com/documentation/CoreVideo/kCVPixelFormatQDCompatibility
	KCVPixelFormatQDCompatibility string
	// KCVPixelFormatQDCompatibilityRef is the borrowed native CFStringRef for [KCVPixelFormatQDCompatibility].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVPixelFormatQDCompatibilityRef corefoundation.CFStringRef
	// KCVPixelFormatVerticalSubsampling is vertical subsampling information for this plane (type [CFNumber]). Assumed to be 1 if this key is not present.
	//
	// See: https://developer.apple.com/documentation/CoreVideo/kCVPixelFormatVerticalSubsampling
	KCVPixelFormatVerticalSubsampling string
	// KCVPixelFormatVerticalSubsamplingRef is the borrowed native CFStringRef for [KCVPixelFormatVerticalSubsampling].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCVPixelFormatVerticalSubsamplingRef corefoundation.CFStringRef
)

var (
	// KCVIndefiniteTime is an unknown or indefinite time. For example, [CVDisplayLinkGetNominalOutputVideoRefreshPeriod(_:)] returns `kCVIndefiniteTime` if the display link specified is not valid.
	//
	// See: https://developer.apple.com/documentation/CoreVideo/kCVIndefiniteTime
	KCVIndefiniteTime CVTime
	// KCVZeroTime is zero time or duration. For example, [CVDisplayLinkGetOutputVideoLatency(_:)] returns `kCVZeroTime` for zero video latency.
	//
	// See: https://developer.apple.com/documentation/CoreVideo/kCVZeroTime
	KCVZeroTime CVTime
)

func init() {
	if frameworkHandle == 0 {
		return
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVBufferMovieTimeKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVBufferMovieTimeKeyRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVBufferMovieTimeKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVBufferNonPropagatedAttachmentsKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVBufferNonPropagatedAttachmentsKeyRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVBufferNonPropagatedAttachmentsKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVBufferPropagatedAttachmentsKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVBufferPropagatedAttachmentsKeyRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVBufferPropagatedAttachmentsKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVBufferTimeScaleKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVBufferTimeScaleKeyRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVBufferTimeScaleKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVBufferTimeValueKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVBufferTimeValueKeyRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVBufferTimeValueKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVImageBufferAlphaChannelIsOpaque"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVImageBufferAlphaChannelIsOpaqueRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVImageBufferAlphaChannelIsOpaque = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVImageBufferAlphaChannelModeKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVImageBufferAlphaChannelModeKeyRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVImageBufferAlphaChannelModeKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVImageBufferAlphaChannelMode_PremultipliedAlpha"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVImageBufferAlphaChannelMode_PremultipliedAlphaRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVImageBufferAlphaChannelMode_PremultipliedAlpha = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVImageBufferAlphaChannelMode_StraightAlpha"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVImageBufferAlphaChannelMode_StraightAlphaRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVImageBufferAlphaChannelMode_StraightAlpha = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVImageBufferAmbientViewingEnvironmentKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVImageBufferAmbientViewingEnvironmentKeyRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVImageBufferAmbientViewingEnvironmentKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVImageBufferCGColorSpaceKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVImageBufferCGColorSpaceKeyRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVImageBufferCGColorSpaceKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVImageBufferChromaLocationBottomFieldKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVImageBufferChromaLocationBottomFieldKeyRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVImageBufferChromaLocationBottomFieldKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVImageBufferChromaLocationTopFieldKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVImageBufferChromaLocationTopFieldKeyRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVImageBufferChromaLocationTopFieldKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVImageBufferChromaLocation_Bottom"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVImageBufferChromaLocation_BottomRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVImageBufferChromaLocation_Bottom = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVImageBufferChromaLocation_BottomLeft"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVImageBufferChromaLocation_BottomLeftRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVImageBufferChromaLocation_BottomLeft = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVImageBufferChromaLocation_Center"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVImageBufferChromaLocation_CenterRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVImageBufferChromaLocation_Center = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVImageBufferChromaLocation_DV420"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVImageBufferChromaLocation_DV420Ref = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVImageBufferChromaLocation_DV420 = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVImageBufferChromaLocation_Left"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVImageBufferChromaLocation_LeftRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVImageBufferChromaLocation_Left = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVImageBufferChromaLocation_Top"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVImageBufferChromaLocation_TopRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVImageBufferChromaLocation_Top = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVImageBufferChromaLocation_TopLeft"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVImageBufferChromaLocation_TopLeftRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVImageBufferChromaLocation_TopLeft = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVImageBufferChromaSubsamplingKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVImageBufferChromaSubsamplingKeyRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVImageBufferChromaSubsamplingKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVImageBufferChromaSubsampling_411"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVImageBufferChromaSubsampling_411Ref = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVImageBufferChromaSubsampling_411 = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVImageBufferChromaSubsampling_420"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVImageBufferChromaSubsampling_420Ref = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVImageBufferChromaSubsampling_420 = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVImageBufferChromaSubsampling_422"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVImageBufferChromaSubsampling_422Ref = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVImageBufferChromaSubsampling_422 = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVImageBufferCleanApertureHeightKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVImageBufferCleanApertureHeightKeyRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVImageBufferCleanApertureHeightKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVImageBufferCleanApertureHorizontalOffsetKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVImageBufferCleanApertureHorizontalOffsetKeyRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVImageBufferCleanApertureHorizontalOffsetKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVImageBufferCleanApertureKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVImageBufferCleanApertureKeyRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVImageBufferCleanApertureKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVImageBufferCleanApertureVerticalOffsetKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVImageBufferCleanApertureVerticalOffsetKeyRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVImageBufferCleanApertureVerticalOffsetKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVImageBufferCleanApertureWidthKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVImageBufferCleanApertureWidthKeyRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVImageBufferCleanApertureWidthKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVImageBufferColorPrimariesKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVImageBufferColorPrimariesKeyRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVImageBufferColorPrimariesKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVImageBufferColorPrimaries_DCI_P3"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVImageBufferColorPrimaries_DCI_P3Ref = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVImageBufferColorPrimaries_DCI_P3 = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVImageBufferColorPrimaries_EBU_3213"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVImageBufferColorPrimaries_EBU_3213Ref = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVImageBufferColorPrimaries_EBU_3213 = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVImageBufferColorPrimaries_ITU_R_2020"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVImageBufferColorPrimaries_ITU_R_2020Ref = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVImageBufferColorPrimaries_ITU_R_2020 = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVImageBufferColorPrimaries_ITU_R_709_2"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVImageBufferColorPrimaries_ITU_R_709_2Ref = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVImageBufferColorPrimaries_ITU_R_709_2 = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVImageBufferColorPrimaries_P22"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVImageBufferColorPrimaries_P22Ref = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVImageBufferColorPrimaries_P22 = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVImageBufferColorPrimaries_P3_D65"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVImageBufferColorPrimaries_P3_D65Ref = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVImageBufferColorPrimaries_P3_D65 = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVImageBufferColorPrimaries_SMPTE_C"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVImageBufferColorPrimaries_SMPTE_CRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVImageBufferColorPrimaries_SMPTE_C = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVImageBufferContentLightLevelInfoKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVImageBufferContentLightLevelInfoKeyRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVImageBufferContentLightLevelInfoKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVImageBufferDisplayDimensionsKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVImageBufferDisplayDimensionsKeyRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVImageBufferDisplayDimensionsKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVImageBufferDisplayHeightKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVImageBufferDisplayHeightKeyRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVImageBufferDisplayHeightKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVImageBufferDisplayMaskRectangleKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVImageBufferDisplayMaskRectangleKeyRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVImageBufferDisplayMaskRectangleKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVImageBufferDisplayMaskRectangleStereoLeftKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVImageBufferDisplayMaskRectangleStereoLeftKeyRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVImageBufferDisplayMaskRectangleStereoLeftKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVImageBufferDisplayMaskRectangleStereoRightKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVImageBufferDisplayMaskRectangleStereoRightKeyRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVImageBufferDisplayMaskRectangleStereoRightKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVImageBufferDisplayMaskRectangle_LeftEdgePointsKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVImageBufferDisplayMaskRectangle_LeftEdgePointsKeyRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVImageBufferDisplayMaskRectangle_LeftEdgePointsKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVImageBufferDisplayMaskRectangle_RectangleHeightKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVImageBufferDisplayMaskRectangle_RectangleHeightKeyRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVImageBufferDisplayMaskRectangle_RectangleHeightKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVImageBufferDisplayMaskRectangle_RectangleLeftKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVImageBufferDisplayMaskRectangle_RectangleLeftKeyRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVImageBufferDisplayMaskRectangle_RectangleLeftKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVImageBufferDisplayMaskRectangle_RectangleTopKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVImageBufferDisplayMaskRectangle_RectangleTopKeyRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVImageBufferDisplayMaskRectangle_RectangleTopKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVImageBufferDisplayMaskRectangle_RectangleWidthKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVImageBufferDisplayMaskRectangle_RectangleWidthKeyRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVImageBufferDisplayMaskRectangle_RectangleWidthKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVImageBufferDisplayMaskRectangle_ReferenceRasterHeightKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVImageBufferDisplayMaskRectangle_ReferenceRasterHeightKeyRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVImageBufferDisplayMaskRectangle_ReferenceRasterHeightKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVImageBufferDisplayMaskRectangle_ReferenceRasterWidthKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVImageBufferDisplayMaskRectangle_ReferenceRasterWidthKeyRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVImageBufferDisplayMaskRectangle_ReferenceRasterWidthKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVImageBufferDisplayMaskRectangle_RightEdgePointsKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVImageBufferDisplayMaskRectangle_RightEdgePointsKeyRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVImageBufferDisplayMaskRectangle_RightEdgePointsKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVImageBufferDisplayWidthKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVImageBufferDisplayWidthKeyRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVImageBufferDisplayWidthKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVImageBufferFieldCountKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVImageBufferFieldCountKeyRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVImageBufferFieldCountKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVImageBufferFieldDetailKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVImageBufferFieldDetailKeyRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVImageBufferFieldDetailKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVImageBufferFieldDetailSpatialFirstLineEarly"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVImageBufferFieldDetailSpatialFirstLineEarlyRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVImageBufferFieldDetailSpatialFirstLineEarly = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVImageBufferFieldDetailSpatialFirstLineLate"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVImageBufferFieldDetailSpatialFirstLineLateRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVImageBufferFieldDetailSpatialFirstLineLate = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVImageBufferFieldDetailTemporalBottomFirst"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVImageBufferFieldDetailTemporalBottomFirstRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVImageBufferFieldDetailTemporalBottomFirst = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVImageBufferFieldDetailTemporalTopFirst"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVImageBufferFieldDetailTemporalTopFirstRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVImageBufferFieldDetailTemporalTopFirst = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVImageBufferGammaLevelKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVImageBufferGammaLevelKeyRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVImageBufferGammaLevelKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVImageBufferICCProfileKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVImageBufferICCProfileKeyRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVImageBufferICCProfileKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVImageBufferLogTransferFunctionKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVImageBufferLogTransferFunctionKeyRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVImageBufferLogTransferFunctionKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVImageBufferLogTransferFunction_AppleLog"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVImageBufferLogTransferFunction_AppleLogRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVImageBufferLogTransferFunction_AppleLog = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVImageBufferLogTransferFunction_AppleLog2"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVImageBufferLogTransferFunction_AppleLog2Ref = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVImageBufferLogTransferFunction_AppleLog2 = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVImageBufferMasteringDisplayColorVolumeKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVImageBufferMasteringDisplayColorVolumeKeyRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVImageBufferMasteringDisplayColorVolumeKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVImageBufferPixelAspectRatioHorizontalSpacingKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVImageBufferPixelAspectRatioHorizontalSpacingKeyRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVImageBufferPixelAspectRatioHorizontalSpacingKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVImageBufferPixelAspectRatioKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVImageBufferPixelAspectRatioKeyRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVImageBufferPixelAspectRatioKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVImageBufferPixelAspectRatioVerticalSpacingKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVImageBufferPixelAspectRatioVerticalSpacingKeyRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVImageBufferPixelAspectRatioVerticalSpacingKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVImageBufferPostDecodeProcessingFrameMetadataKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVImageBufferPostDecodeProcessingFrameMetadataKeyRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVImageBufferPostDecodeProcessingFrameMetadataKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVImageBufferPostDecodeProcessingSequenceMetadataKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVImageBufferPostDecodeProcessingSequenceMetadataKeyRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVImageBufferPostDecodeProcessingSequenceMetadataKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVImageBufferPreferredCleanApertureKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVImageBufferPreferredCleanApertureKeyRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVImageBufferPreferredCleanApertureKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVImageBufferRegionOfInterestKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVImageBufferRegionOfInterestKeyRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVImageBufferRegionOfInterestKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVImageBufferSceneIlluminationKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVImageBufferSceneIlluminationKeyRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVImageBufferSceneIlluminationKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVImageBufferTransferFunctionKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVImageBufferTransferFunctionKeyRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVImageBufferTransferFunctionKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVImageBufferTransferFunction_EBU_3213"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVImageBufferTransferFunction_EBU_3213Ref = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVImageBufferTransferFunction_EBU_3213 = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVImageBufferTransferFunction_ITU_R_2020"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVImageBufferTransferFunction_ITU_R_2020Ref = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVImageBufferTransferFunction_ITU_R_2020 = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVImageBufferTransferFunction_ITU_R_2100_HLG"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVImageBufferTransferFunction_ITU_R_2100_HLGRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVImageBufferTransferFunction_ITU_R_2100_HLG = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVImageBufferTransferFunction_ITU_R_709_2"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVImageBufferTransferFunction_ITU_R_709_2Ref = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVImageBufferTransferFunction_ITU_R_709_2 = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVImageBufferTransferFunction_Linear"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVImageBufferTransferFunction_LinearRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVImageBufferTransferFunction_Linear = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVImageBufferTransferFunction_SMPTE_240M_1995"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVImageBufferTransferFunction_SMPTE_240M_1995Ref = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVImageBufferTransferFunction_SMPTE_240M_1995 = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVImageBufferTransferFunction_SMPTE_C"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVImageBufferTransferFunction_SMPTE_CRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVImageBufferTransferFunction_SMPTE_C = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVImageBufferTransferFunction_SMPTE_ST_2084_PQ"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVImageBufferTransferFunction_SMPTE_ST_2084_PQRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVImageBufferTransferFunction_SMPTE_ST_2084_PQ = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVImageBufferTransferFunction_SMPTE_ST_428_1"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVImageBufferTransferFunction_SMPTE_ST_428_1Ref = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVImageBufferTransferFunction_SMPTE_ST_428_1 = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVImageBufferTransferFunction_UseGamma"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVImageBufferTransferFunction_UseGammaRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVImageBufferTransferFunction_UseGamma = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVImageBufferTransferFunction_sRGB"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVImageBufferTransferFunction_sRGBRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVImageBufferTransferFunction_sRGB = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVImageBufferYCbCrMatrixKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVImageBufferYCbCrMatrixKeyRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVImageBufferYCbCrMatrixKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVImageBufferYCbCrMatrix_DCI_P3"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVImageBufferYCbCrMatrix_DCI_P3Ref = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVImageBufferYCbCrMatrix_DCI_P3 = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVImageBufferYCbCrMatrix_ITU_R_2020"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVImageBufferYCbCrMatrix_ITU_R_2020Ref = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVImageBufferYCbCrMatrix_ITU_R_2020 = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVImageBufferYCbCrMatrix_ITU_R_601_4"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVImageBufferYCbCrMatrix_ITU_R_601_4Ref = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVImageBufferYCbCrMatrix_ITU_R_601_4 = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVImageBufferYCbCrMatrix_ITU_R_709_2"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVImageBufferYCbCrMatrix_ITU_R_709_2Ref = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVImageBufferYCbCrMatrix_ITU_R_709_2 = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVImageBufferYCbCrMatrix_P3_D65"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVImageBufferYCbCrMatrix_P3_D65Ref = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVImageBufferYCbCrMatrix_P3_D65 = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVImageBufferYCbCrMatrix_SMPTE_240M_1995"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVImageBufferYCbCrMatrix_SMPTE_240M_1995Ref = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVImageBufferYCbCrMatrix_SMPTE_240M_1995 = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVIndefiniteTime"); err == nil && ptr != 0 {
		KCVIndefiniteTime = objc.ValueAt[CVTime](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVMetalBufferCacheMaximumBufferAgeKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVMetalBufferCacheMaximumBufferAgeKeyRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVMetalBufferCacheMaximumBufferAgeKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVMetalTextureCacheMaximumTextureAgeKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVMetalTextureCacheMaximumTextureAgeKeyRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVMetalTextureCacheMaximumTextureAgeKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVMetalTextureStorageMode"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVMetalTextureStorageModeRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVMetalTextureStorageMode = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVMetalTextureUsage"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVMetalTextureUsageRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVMetalTextureUsage = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVOpenGLBufferHeight"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVOpenGLBufferHeightRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVOpenGLBufferHeight = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVOpenGLBufferInternalFormat"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVOpenGLBufferInternalFormatRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVOpenGLBufferInternalFormat = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVOpenGLBufferMaximumMipmapLevel"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVOpenGLBufferMaximumMipmapLevelRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVOpenGLBufferMaximumMipmapLevel = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVOpenGLBufferPoolMaximumBufferAgeKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVOpenGLBufferPoolMaximumBufferAgeKeyRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVOpenGLBufferPoolMaximumBufferAgeKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVOpenGLBufferPoolMinimumBufferCountKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVOpenGLBufferPoolMinimumBufferCountKeyRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVOpenGLBufferPoolMinimumBufferCountKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVOpenGLBufferTarget"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVOpenGLBufferTargetRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVOpenGLBufferTarget = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVOpenGLBufferWidth"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVOpenGLBufferWidthRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVOpenGLBufferWidth = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVOpenGLTextureCacheChromaSamplingModeAutomatic"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVOpenGLTextureCacheChromaSamplingModeAutomaticRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVOpenGLTextureCacheChromaSamplingModeAutomatic = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVOpenGLTextureCacheChromaSamplingModeBestPerformance"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVOpenGLTextureCacheChromaSamplingModeBestPerformanceRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVOpenGLTextureCacheChromaSamplingModeBestPerformance = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVOpenGLTextureCacheChromaSamplingModeHighestQuality"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVOpenGLTextureCacheChromaSamplingModeHighestQualityRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVOpenGLTextureCacheChromaSamplingModeHighestQuality = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVOpenGLTextureCacheChromaSamplingModeKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVOpenGLTextureCacheChromaSamplingModeKeyRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVOpenGLTextureCacheChromaSamplingModeKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVPixelBufferBytesPerRowAlignmentKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVPixelBufferBytesPerRowAlignmentKeyRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVPixelBufferBytesPerRowAlignmentKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVPixelBufferCGBitmapContextCompatibilityKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVPixelBufferCGBitmapContextCompatibilityKeyRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVPixelBufferCGBitmapContextCompatibilityKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVPixelBufferCGImageCompatibilityKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVPixelBufferCGImageCompatibilityKeyRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVPixelBufferCGImageCompatibilityKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVPixelBufferExtendedPixelsBottomKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVPixelBufferExtendedPixelsBottomKeyRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVPixelBufferExtendedPixelsBottomKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVPixelBufferExtendedPixelsLeftKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVPixelBufferExtendedPixelsLeftKeyRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVPixelBufferExtendedPixelsLeftKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVPixelBufferExtendedPixelsRightKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVPixelBufferExtendedPixelsRightKeyRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVPixelBufferExtendedPixelsRightKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVPixelBufferExtendedPixelsTopKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVPixelBufferExtendedPixelsTopKeyRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVPixelBufferExtendedPixelsTopKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVPixelBufferHeightKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVPixelBufferHeightKeyRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVPixelBufferHeightKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVPixelBufferIOSurfaceCoreAnimationCompatibilityKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVPixelBufferIOSurfaceCoreAnimationCompatibilityKeyRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVPixelBufferIOSurfaceCoreAnimationCompatibilityKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVPixelBufferIOSurfaceOpenGLFBOCompatibilityKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVPixelBufferIOSurfaceOpenGLFBOCompatibilityKeyRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVPixelBufferIOSurfaceOpenGLFBOCompatibilityKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVPixelBufferIOSurfaceOpenGLTextureCompatibilityKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVPixelBufferIOSurfaceOpenGLTextureCompatibilityKeyRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVPixelBufferIOSurfaceOpenGLTextureCompatibilityKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVPixelBufferIOSurfacePropertiesKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVPixelBufferIOSurfacePropertiesKeyRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVPixelBufferIOSurfacePropertiesKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVPixelBufferIOSurfacePurgeableKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVPixelBufferIOSurfacePurgeableKeyRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVPixelBufferIOSurfacePurgeableKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVPixelBufferMemoryAllocatorKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVPixelBufferMemoryAllocatorKeyRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVPixelBufferMemoryAllocatorKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVPixelBufferMetalCompatibilityKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVPixelBufferMetalCompatibilityKeyRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVPixelBufferMetalCompatibilityKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVPixelBufferOpenGLCompatibilityKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVPixelBufferOpenGLCompatibilityKeyRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVPixelBufferOpenGLCompatibilityKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVPixelBufferOpenGLTextureCacheCompatibilityKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVPixelBufferOpenGLTextureCacheCompatibilityKeyRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVPixelBufferOpenGLTextureCacheCompatibilityKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVPixelBufferPixelFormatTypeKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVPixelBufferPixelFormatTypeKeyRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVPixelBufferPixelFormatTypeKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVPixelBufferPlaneAlignmentKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVPixelBufferPlaneAlignmentKeyRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVPixelBufferPlaneAlignmentKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVPixelBufferPoolAllocationThresholdKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVPixelBufferPoolAllocationThresholdKeyRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVPixelBufferPoolAllocationThresholdKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVPixelBufferPoolFreeBufferNotification"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVPixelBufferPoolFreeBufferNotificationRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVPixelBufferPoolFreeBufferNotification = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVPixelBufferPoolMaximumBufferAgeKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVPixelBufferPoolMaximumBufferAgeKeyRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVPixelBufferPoolMaximumBufferAgeKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVPixelBufferPoolMinimumBufferCountKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVPixelBufferPoolMinimumBufferCountKeyRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVPixelBufferPoolMinimumBufferCountKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVPixelBufferProResRAWKey_BlackLevel"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVPixelBufferProResRAWKey_BlackLevelRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVPixelBufferProResRAWKey_BlackLevel = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVPixelBufferProResRAWKey_ColorMatrix"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVPixelBufferProResRAWKey_ColorMatrixRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVPixelBufferProResRAWKey_ColorMatrix = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVPixelBufferProResRAWKey_GainFactor"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVPixelBufferProResRAWKey_GainFactorRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVPixelBufferProResRAWKey_GainFactor = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVPixelBufferProResRAWKey_MetadataExtension"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVPixelBufferProResRAWKey_MetadataExtensionRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVPixelBufferProResRAWKey_MetadataExtension = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVPixelBufferProResRAWKey_RecommendedCrop"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVPixelBufferProResRAWKey_RecommendedCropRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVPixelBufferProResRAWKey_RecommendedCrop = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVPixelBufferProResRAWKey_SenselSitingOffsets"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVPixelBufferProResRAWKey_SenselSitingOffsetsRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVPixelBufferProResRAWKey_SenselSitingOffsets = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVPixelBufferProResRAWKey_WhiteBalanceBlueFactor"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVPixelBufferProResRAWKey_WhiteBalanceBlueFactorRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVPixelBufferProResRAWKey_WhiteBalanceBlueFactor = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVPixelBufferProResRAWKey_WhiteBalanceCCT"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVPixelBufferProResRAWKey_WhiteBalanceCCTRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVPixelBufferProResRAWKey_WhiteBalanceCCT = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVPixelBufferProResRAWKey_WhiteBalanceRedFactor"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVPixelBufferProResRAWKey_WhiteBalanceRedFactorRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVPixelBufferProResRAWKey_WhiteBalanceRedFactor = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVPixelBufferProResRAWKey_WhiteLevel"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVPixelBufferProResRAWKey_WhiteLevelRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVPixelBufferProResRAWKey_WhiteLevel = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVPixelBufferVersatileBayerKey_BayerPattern"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVPixelBufferVersatileBayerKey_BayerPatternRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVPixelBufferVersatileBayerKey_BayerPattern = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVPixelBufferWidthKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVPixelBufferWidthKeyRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVPixelBufferWidthKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVPixelFormatBitsPerBlock"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVPixelFormatBitsPerBlockRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVPixelFormatBitsPerBlock = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVPixelFormatBitsPerComponent"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVPixelFormatBitsPerComponentRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVPixelFormatBitsPerComponent = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVPixelFormatBlackBlock"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVPixelFormatBlackBlockRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVPixelFormatBlackBlock = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVPixelFormatBlockHeight"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVPixelFormatBlockHeightRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVPixelFormatBlockHeight = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVPixelFormatBlockHorizontalAlignment"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVPixelFormatBlockHorizontalAlignmentRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVPixelFormatBlockHorizontalAlignment = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVPixelFormatBlockVerticalAlignment"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVPixelFormatBlockVerticalAlignmentRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVPixelFormatBlockVerticalAlignment = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVPixelFormatBlockWidth"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVPixelFormatBlockWidthRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVPixelFormatBlockWidth = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVPixelFormatCGBitmapContextCompatibility"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVPixelFormatCGBitmapContextCompatibilityRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVPixelFormatCGBitmapContextCompatibility = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVPixelFormatCGBitmapInfo"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVPixelFormatCGBitmapInfoRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVPixelFormatCGBitmapInfo = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVPixelFormatCGImageCompatibility"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVPixelFormatCGImageCompatibilityRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVPixelFormatCGImageCompatibility = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVPixelFormatCodecType"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVPixelFormatCodecTypeRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVPixelFormatCodecType = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVPixelFormatComponentRange"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVPixelFormatComponentRangeRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVPixelFormatComponentRange = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVPixelFormatComponentRange_FullRange"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVPixelFormatComponentRange_FullRangeRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVPixelFormatComponentRange_FullRange = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVPixelFormatComponentRange_VideoRange"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVPixelFormatComponentRange_VideoRangeRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVPixelFormatComponentRange_VideoRange = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVPixelFormatComponentRange_WideRange"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVPixelFormatComponentRange_WideRangeRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVPixelFormatComponentRange_WideRange = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVPixelFormatConstant"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVPixelFormatConstantRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVPixelFormatConstant = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVPixelFormatContainsAlpha"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVPixelFormatContainsAlphaRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVPixelFormatContainsAlpha = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVPixelFormatContainsGrayscale"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVPixelFormatContainsGrayscaleRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVPixelFormatContainsGrayscale = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVPixelFormatContainsRGB"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVPixelFormatContainsRGBRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVPixelFormatContainsRGB = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVPixelFormatContainsSenselArray"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVPixelFormatContainsSenselArrayRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVPixelFormatContainsSenselArray = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVPixelFormatContainsYCbCr"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVPixelFormatContainsYCbCrRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVPixelFormatContainsYCbCr = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVPixelFormatFillExtendedPixelsCallback"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVPixelFormatFillExtendedPixelsCallbackRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVPixelFormatFillExtendedPixelsCallback = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVPixelFormatFourCC"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVPixelFormatFourCCRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVPixelFormatFourCC = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVPixelFormatHorizontalSubsampling"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVPixelFormatHorizontalSubsamplingRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVPixelFormatHorizontalSubsampling = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVPixelFormatName"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVPixelFormatNameRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVPixelFormatName = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVPixelFormatOpenGLCompatibility"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVPixelFormatOpenGLCompatibilityRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVPixelFormatOpenGLCompatibility = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVPixelFormatOpenGLFormat"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVPixelFormatOpenGLFormatRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVPixelFormatOpenGLFormat = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVPixelFormatOpenGLInternalFormat"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVPixelFormatOpenGLInternalFormatRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVPixelFormatOpenGLInternalFormat = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVPixelFormatOpenGLType"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVPixelFormatOpenGLTypeRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVPixelFormatOpenGLType = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVPixelFormatPlanes"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVPixelFormatPlanesRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVPixelFormatPlanes = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVPixelFormatQDCompatibility"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVPixelFormatQDCompatibilityRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVPixelFormatQDCompatibility = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVPixelFormatVerticalSubsampling"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCVPixelFormatVerticalSubsamplingRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCVPixelFormatVerticalSubsampling = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCVZeroTime"); err == nil && ptr != 0 {
		KCVZeroTime = objc.ValueAt[CVTime](ptr)
	}

}
