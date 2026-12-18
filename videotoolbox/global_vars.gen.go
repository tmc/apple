// Code generated from Apple documentation. DO NOT EDIT.

package videotoolbox

import (
	"github.com/ebitengine/purego"
	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
)

var (
	// VTFrameProcessorErrorDomain is the error domain of Video Toolbox errors.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/VTFrameProcessorErrorDomain
	VTFrameProcessorErrorDomain foundation.NSErrorDomain
)

var (
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTAlphaChannelMode_PremultipliedAlpha
	KVTAlphaChannelMode_PremultipliedAlpha string
	// KVTAlphaChannelMode_PremultipliedAlphaRef is the borrowed native CFStringRef for [KVTAlphaChannelMode_PremultipliedAlpha].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTAlphaChannelMode_PremultipliedAlphaRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTAlphaChannelMode_StraightAlpha
	KVTAlphaChannelMode_StraightAlpha string
	// KVTAlphaChannelMode_StraightAlphaRef is the borrowed native CFStringRef for [KVTAlphaChannelMode_StraightAlpha].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTAlphaChannelMode_StraightAlphaRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTCameraCalibrationExtrinsicOriginSource_StereoCameraSystemBaseline
	KVTCameraCalibrationExtrinsicOriginSource_StereoCameraSystemBaseline string
	// KVTCameraCalibrationExtrinsicOriginSource_StereoCameraSystemBaselineRef is the borrowed native CFStringRef for [KVTCameraCalibrationExtrinsicOriginSource_StereoCameraSystemBaseline].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTCameraCalibrationExtrinsicOriginSource_StereoCameraSystemBaselineRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTCameraCalibrationLensAlgorithmKind_ParametricLens
	KVTCameraCalibrationLensAlgorithmKind_ParametricLens string
	// KVTCameraCalibrationLensAlgorithmKind_ParametricLensRef is the borrowed native CFStringRef for [KVTCameraCalibrationLensAlgorithmKind_ParametricLens].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTCameraCalibrationLensAlgorithmKind_ParametricLensRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTCameraCalibrationLensDomain_Color
	KVTCameraCalibrationLensDomain_Color string
	// KVTCameraCalibrationLensDomain_ColorRef is the borrowed native CFStringRef for [KVTCameraCalibrationLensDomain_Color].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTCameraCalibrationLensDomain_ColorRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTCameraCalibrationLensRole_Left
	KVTCameraCalibrationLensRole_Left string
	// KVTCameraCalibrationLensRole_LeftRef is the borrowed native CFStringRef for [KVTCameraCalibrationLensRole_Left].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTCameraCalibrationLensRole_LeftRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTCameraCalibrationLensRole_Mono
	KVTCameraCalibrationLensRole_Mono string
	// KVTCameraCalibrationLensRole_MonoRef is the borrowed native CFStringRef for [KVTCameraCalibrationLensRole_Mono].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTCameraCalibrationLensRole_MonoRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTCameraCalibrationLensRole_Right
	KVTCameraCalibrationLensRole_Right string
	// KVTCameraCalibrationLensRole_RightRef is the borrowed native CFStringRef for [KVTCameraCalibrationLensRole_Right].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTCameraCalibrationLensRole_RightRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTCompressionPreset_Balanced
	KVTCompressionPreset_Balanced string
	// KVTCompressionPreset_BalancedRef is the borrowed native CFStringRef for [KVTCompressionPreset_Balanced].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTCompressionPreset_BalancedRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTCompressionPreset_ConsistentQuality
	KVTCompressionPreset_ConsistentQuality string
	// KVTCompressionPreset_ConsistentQualityRef is the borrowed native CFStringRef for [KVTCompressionPreset_ConsistentQuality].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTCompressionPreset_ConsistentQualityRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTCompressionPreset_HighQuality
	KVTCompressionPreset_HighQuality string
	// KVTCompressionPreset_HighQualityRef is the borrowed native CFStringRef for [KVTCompressionPreset_HighQuality].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTCompressionPreset_HighQualityRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTCompressionPreset_HighSpeed
	KVTCompressionPreset_HighSpeed string
	// KVTCompressionPreset_HighSpeedRef is the borrowed native CFStringRef for [KVTCompressionPreset_HighSpeed].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTCompressionPreset_HighSpeedRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTCompressionPreset_VideoConferencing
	KVTCompressionPreset_VideoConferencing string
	// KVTCompressionPreset_VideoConferencingRef is the borrowed native CFStringRef for [KVTCompressionPreset_VideoConferencing].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTCompressionPreset_VideoConferencingRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTCompressionPropertyCameraCalibrationKey_ExtrinsicOrientationQuaternion
	KVTCompressionPropertyCameraCalibrationKey_ExtrinsicOrientationQuaternion string
	// KVTCompressionPropertyCameraCalibrationKey_ExtrinsicOrientationQuaternionRef is the borrowed native CFStringRef for [KVTCompressionPropertyCameraCalibrationKey_ExtrinsicOrientationQuaternion].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTCompressionPropertyCameraCalibrationKey_ExtrinsicOrientationQuaternionRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTCompressionPropertyCameraCalibrationKey_ExtrinsicOriginSource
	KVTCompressionPropertyCameraCalibrationKey_ExtrinsicOriginSource string
	// KVTCompressionPropertyCameraCalibrationKey_ExtrinsicOriginSourceRef is the borrowed native CFStringRef for [KVTCompressionPropertyCameraCalibrationKey_ExtrinsicOriginSource].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTCompressionPropertyCameraCalibrationKey_ExtrinsicOriginSourceRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTCompressionPropertyCameraCalibrationKey_IntrinsicMatrix
	KVTCompressionPropertyCameraCalibrationKey_IntrinsicMatrix string
	// KVTCompressionPropertyCameraCalibrationKey_IntrinsicMatrixRef is the borrowed native CFStringRef for [KVTCompressionPropertyCameraCalibrationKey_IntrinsicMatrix].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTCompressionPropertyCameraCalibrationKey_IntrinsicMatrixRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTCompressionPropertyCameraCalibrationKey_IntrinsicMatrixProjectionOffset
	KVTCompressionPropertyCameraCalibrationKey_IntrinsicMatrixProjectionOffset string
	// KVTCompressionPropertyCameraCalibrationKey_IntrinsicMatrixProjectionOffsetRef is the borrowed native CFStringRef for [KVTCompressionPropertyCameraCalibrationKey_IntrinsicMatrixProjectionOffset].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTCompressionPropertyCameraCalibrationKey_IntrinsicMatrixProjectionOffsetRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTCompressionPropertyCameraCalibrationKey_IntrinsicMatrixReferenceDimensions
	KVTCompressionPropertyCameraCalibrationKey_IntrinsicMatrixReferenceDimensions string
	// KVTCompressionPropertyCameraCalibrationKey_IntrinsicMatrixReferenceDimensionsRef is the borrowed native CFStringRef for [KVTCompressionPropertyCameraCalibrationKey_IntrinsicMatrixReferenceDimensions].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTCompressionPropertyCameraCalibrationKey_IntrinsicMatrixReferenceDimensionsRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTCompressionPropertyCameraCalibrationKey_LensAlgorithmKind
	KVTCompressionPropertyCameraCalibrationKey_LensAlgorithmKind string
	// KVTCompressionPropertyCameraCalibrationKey_LensAlgorithmKindRef is the borrowed native CFStringRef for [KVTCompressionPropertyCameraCalibrationKey_LensAlgorithmKind].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTCompressionPropertyCameraCalibrationKey_LensAlgorithmKindRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTCompressionPropertyCameraCalibrationKey_LensDistortions
	KVTCompressionPropertyCameraCalibrationKey_LensDistortions string
	// KVTCompressionPropertyCameraCalibrationKey_LensDistortionsRef is the borrowed native CFStringRef for [KVTCompressionPropertyCameraCalibrationKey_LensDistortions].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTCompressionPropertyCameraCalibrationKey_LensDistortionsRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTCompressionPropertyCameraCalibrationKey_LensDomain
	KVTCompressionPropertyCameraCalibrationKey_LensDomain string
	// KVTCompressionPropertyCameraCalibrationKey_LensDomainRef is the borrowed native CFStringRef for [KVTCompressionPropertyCameraCalibrationKey_LensDomain].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTCompressionPropertyCameraCalibrationKey_LensDomainRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTCompressionPropertyCameraCalibrationKey_LensFrameAdjustmentsPolynomialX
	KVTCompressionPropertyCameraCalibrationKey_LensFrameAdjustmentsPolynomialX string
	// KVTCompressionPropertyCameraCalibrationKey_LensFrameAdjustmentsPolynomialXRef is the borrowed native CFStringRef for [KVTCompressionPropertyCameraCalibrationKey_LensFrameAdjustmentsPolynomialX].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTCompressionPropertyCameraCalibrationKey_LensFrameAdjustmentsPolynomialXRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTCompressionPropertyCameraCalibrationKey_LensFrameAdjustmentsPolynomialY
	KVTCompressionPropertyCameraCalibrationKey_LensFrameAdjustmentsPolynomialY string
	// KVTCompressionPropertyCameraCalibrationKey_LensFrameAdjustmentsPolynomialYRef is the borrowed native CFStringRef for [KVTCompressionPropertyCameraCalibrationKey_LensFrameAdjustmentsPolynomialY].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTCompressionPropertyCameraCalibrationKey_LensFrameAdjustmentsPolynomialYRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTCompressionPropertyCameraCalibrationKey_LensIdentifier
	KVTCompressionPropertyCameraCalibrationKey_LensIdentifier string
	// KVTCompressionPropertyCameraCalibrationKey_LensIdentifierRef is the borrowed native CFStringRef for [KVTCompressionPropertyCameraCalibrationKey_LensIdentifier].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTCompressionPropertyCameraCalibrationKey_LensIdentifierRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTCompressionPropertyCameraCalibrationKey_LensRole
	KVTCompressionPropertyCameraCalibrationKey_LensRole string
	// KVTCompressionPropertyCameraCalibrationKey_LensRoleRef is the borrowed native CFStringRef for [KVTCompressionPropertyCameraCalibrationKey_LensRole].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTCompressionPropertyCameraCalibrationKey_LensRoleRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTCompressionPropertyCameraCalibrationKey_RadialAngleLimit
	KVTCompressionPropertyCameraCalibrationKey_RadialAngleLimit string
	// KVTCompressionPropertyCameraCalibrationKey_RadialAngleLimitRef is the borrowed native CFStringRef for [KVTCompressionPropertyCameraCalibrationKey_RadialAngleLimit].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTCompressionPropertyCameraCalibrationKey_RadialAngleLimitRef corefoundation.CFStringRef
	// KVTCompressionPropertyKey_AllowFrameReordering is a Boolean value that indicates whether frame reordering is enabled.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTCompressionPropertyKey_AllowFrameReordering
	KVTCompressionPropertyKey_AllowFrameReordering string
	// KVTCompressionPropertyKey_AllowFrameReorderingRef is the borrowed native CFStringRef for [KVTCompressionPropertyKey_AllowFrameReordering].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTCompressionPropertyKey_AllowFrameReorderingRef corefoundation.CFStringRef
	// KVTCompressionPropertyKey_AllowOpenGOP is enables Open GOP (Group Of Pictures) encoding.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTCompressionPropertyKey_AllowOpenGOP
	KVTCompressionPropertyKey_AllowOpenGOP string
	// KVTCompressionPropertyKey_AllowOpenGOPRef is the borrowed native CFStringRef for [KVTCompressionPropertyKey_AllowOpenGOP].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTCompressionPropertyKey_AllowOpenGOPRef corefoundation.CFStringRef
	// KVTCompressionPropertyKey_AllowTemporalCompression is a Boolean value indicating whether temporal compression is enabled.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTCompressionPropertyKey_AllowTemporalCompression
	KVTCompressionPropertyKey_AllowTemporalCompression string
	// KVTCompressionPropertyKey_AllowTemporalCompressionRef is the borrowed native CFStringRef for [KVTCompressionPropertyKey_AllowTemporalCompression].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTCompressionPropertyKey_AllowTemporalCompressionRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTCompressionPropertyKey_AlphaChannelMode
	KVTCompressionPropertyKey_AlphaChannelMode string
	// KVTCompressionPropertyKey_AlphaChannelModeRef is the borrowed native CFStringRef for [KVTCompressionPropertyKey_AlphaChannelMode].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTCompressionPropertyKey_AlphaChannelModeRef corefoundation.CFStringRef
	// KVTCompressionPropertyKey_AspectRatio16x9 is a Boolean value indicating whether the DV video stream should have the 16x9 flag set.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTCompressionPropertyKey_AspectRatio16x9
	KVTCompressionPropertyKey_AspectRatio16x9 string
	// KVTCompressionPropertyKey_AspectRatio16x9Ref is the borrowed native CFStringRef for [KVTCompressionPropertyKey_AspectRatio16x9].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTCompressionPropertyKey_AspectRatio16x9Ref corefoundation.CFStringRef
	// KVTCompressionPropertyKey_AverageBitRate is the long-term desired average bit rate in bits per second.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTCompressionPropertyKey_AverageBitRate
	KVTCompressionPropertyKey_AverageBitRate string
	// KVTCompressionPropertyKey_AverageBitRateRef is the borrowed native CFStringRef for [KVTCompressionPropertyKey_AverageBitRate].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTCompressionPropertyKey_AverageBitRateRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTCompressionPropertyKey_BaseLayerBitRateFraction
	KVTCompressionPropertyKey_BaseLayerBitRateFraction string
	// KVTCompressionPropertyKey_BaseLayerBitRateFractionRef is the borrowed native CFStringRef for [KVTCompressionPropertyKey_BaseLayerBitRateFraction].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTCompressionPropertyKey_BaseLayerBitRateFractionRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTCompressionPropertyKey_BaseLayerFrameRate
	KVTCompressionPropertyKey_BaseLayerFrameRate string
	// KVTCompressionPropertyKey_BaseLayerFrameRateRef is the borrowed native CFStringRef for [KVTCompressionPropertyKey_BaseLayerFrameRate].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTCompressionPropertyKey_BaseLayerFrameRateRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTCompressionPropertyKey_BaseLayerFrameRateFraction
	KVTCompressionPropertyKey_BaseLayerFrameRateFraction string
	// KVTCompressionPropertyKey_BaseLayerFrameRateFractionRef is the borrowed native CFStringRef for [KVTCompressionPropertyKey_BaseLayerFrameRateFraction].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTCompressionPropertyKey_BaseLayerFrameRateFractionRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTCompressionPropertyKey_CalculateMeanSquaredError
	KVTCompressionPropertyKey_CalculateMeanSquaredError string
	// KVTCompressionPropertyKey_CalculateMeanSquaredErrorRef is the borrowed native CFStringRef for [KVTCompressionPropertyKey_CalculateMeanSquaredError].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTCompressionPropertyKey_CalculateMeanSquaredErrorRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTCompressionPropertyKey_CameraCalibrationDataLensCollection
	KVTCompressionPropertyKey_CameraCalibrationDataLensCollection string
	// KVTCompressionPropertyKey_CameraCalibrationDataLensCollectionRef is the borrowed native CFStringRef for [KVTCompressionPropertyKey_CameraCalibrationDataLensCollection].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTCompressionPropertyKey_CameraCalibrationDataLensCollectionRef corefoundation.CFStringRef
	// KVTCompressionPropertyKey_CleanAperture is the clean aperture for encoded frames.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTCompressionPropertyKey_CleanAperture
	KVTCompressionPropertyKey_CleanAperture string
	// KVTCompressionPropertyKey_CleanApertureRef is the borrowed native CFStringRef for [KVTCompressionPropertyKey_CleanAperture].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTCompressionPropertyKey_CleanApertureRef corefoundation.CFStringRef
	// KVTCompressionPropertyKey_ColorPrimaries is the color primaries for compressed content.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTCompressionPropertyKey_ColorPrimaries
	KVTCompressionPropertyKey_ColorPrimaries string
	// KVTCompressionPropertyKey_ColorPrimariesRef is the borrowed native CFStringRef for [KVTCompressionPropertyKey_ColorPrimaries].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTCompressionPropertyKey_ColorPrimariesRef corefoundation.CFStringRef
	// KVTCompressionPropertyKey_ConstantBitRate is requires that the encoder use a Constant Bit Rate algorithm.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTCompressionPropertyKey_ConstantBitRate
	KVTCompressionPropertyKey_ConstantBitRate string
	// KVTCompressionPropertyKey_ConstantBitRateRef is the borrowed native CFStringRef for [KVTCompressionPropertyKey_ConstantBitRate].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTCompressionPropertyKey_ConstantBitRateRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTCompressionPropertyKey_ConstantQualityFactor
	KVTCompressionPropertyKey_ConstantQualityFactor string
	// KVTCompressionPropertyKey_ConstantQualityFactorRef is the borrowed native CFStringRef for [KVTCompressionPropertyKey_ConstantQualityFactor].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTCompressionPropertyKey_ConstantQualityFactorRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTCompressionPropertyKey_ContentLightLevelInfo
	KVTCompressionPropertyKey_ContentLightLevelInfo string
	// KVTCompressionPropertyKey_ContentLightLevelInfoRef is the borrowed native CFStringRef for [KVTCompressionPropertyKey_ContentLightLevelInfo].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTCompressionPropertyKey_ContentLightLevelInfoRef corefoundation.CFStringRef
	// KVTCompressionPropertyKey_DataRateLimits is zero, one, or two hard limits on data rate.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTCompressionPropertyKey_DataRateLimits
	KVTCompressionPropertyKey_DataRateLimits string
	// KVTCompressionPropertyKey_DataRateLimitsRef is the borrowed native CFStringRef for [KVTCompressionPropertyKey_DataRateLimits].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTCompressionPropertyKey_DataRateLimitsRef corefoundation.CFStringRef
	// KVTCompressionPropertyKey_Depth is the pixel depth of the encoded video.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTCompressionPropertyKey_Depth
	KVTCompressionPropertyKey_Depth string
	// KVTCompressionPropertyKey_DepthRef is the borrowed native CFStringRef for [KVTCompressionPropertyKey_Depth].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTCompressionPropertyKey_DepthRef corefoundation.CFStringRef
	// KVTCompressionPropertyKey_EnableLTR is enables Long Term Reference (LTR) frames during encoding.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTCompressionPropertyKey_EnableLTR
	KVTCompressionPropertyKey_EnableLTR string
	// KVTCompressionPropertyKey_EnableLTRRef is the borrowed native CFStringRef for [KVTCompressionPropertyKey_EnableLTR].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTCompressionPropertyKey_EnableLTRRef corefoundation.CFStringRef
	// KVTCompressionPropertyKey_EncoderID is specifies a particular video encoder by its ID string.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTCompressionPropertyKey_EncoderID
	KVTCompressionPropertyKey_EncoderID string
	// KVTCompressionPropertyKey_EncoderIDRef is the borrowed native CFStringRef for [KVTCompressionPropertyKey_EncoderID].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTCompressionPropertyKey_EncoderIDRef corefoundation.CFStringRef
	// KVTCompressionPropertyKey_EstimatedAverageBytesPerFrame is an estimate of the expected size in bytes of a single encoded frame based on the current configuration.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTCompressionPropertyKey_EstimatedAverageBytesPerFrame
	KVTCompressionPropertyKey_EstimatedAverageBytesPerFrame string
	// KVTCompressionPropertyKey_EstimatedAverageBytesPerFrameRef is the borrowed native CFStringRef for [KVTCompressionPropertyKey_EstimatedAverageBytesPerFrame].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTCompressionPropertyKey_EstimatedAverageBytesPerFrameRef corefoundation.CFStringRef
	// KVTCompressionPropertyKey_ExpectedDuration is the expected total duration of the compression session, if known.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTCompressionPropertyKey_ExpectedDuration
	KVTCompressionPropertyKey_ExpectedDuration string
	// KVTCompressionPropertyKey_ExpectedDurationRef is the borrowed native CFStringRef for [KVTCompressionPropertyKey_ExpectedDuration].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTCompressionPropertyKey_ExpectedDurationRef corefoundation.CFStringRef
	// KVTCompressionPropertyKey_ExpectedFrameRate is the expected frame rate, if known.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTCompressionPropertyKey_ExpectedFrameRate
	KVTCompressionPropertyKey_ExpectedFrameRate string
	// KVTCompressionPropertyKey_ExpectedFrameRateRef is the borrowed native CFStringRef for [KVTCompressionPropertyKey_ExpectedFrameRate].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTCompressionPropertyKey_ExpectedFrameRateRef corefoundation.CFStringRef
	// KVTCompressionPropertyKey_FieldCount is the field count indicating whether the frames should be encoded progressive (1) or interlaced (2).
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTCompressionPropertyKey_FieldCount
	KVTCompressionPropertyKey_FieldCount string
	// KVTCompressionPropertyKey_FieldCountRef is the borrowed native CFStringRef for [KVTCompressionPropertyKey_FieldCount].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTCompressionPropertyKey_FieldCountRef corefoundation.CFStringRef
	// KVTCompressionPropertyKey_FieldDetail is field ordering for encoded interlaced frames.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTCompressionPropertyKey_FieldDetail
	KVTCompressionPropertyKey_FieldDetail string
	// KVTCompressionPropertyKey_FieldDetailRef is the borrowed native CFStringRef for [KVTCompressionPropertyKey_FieldDetail].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTCompressionPropertyKey_FieldDetailRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTCompressionPropertyKey_GammaLevel
	KVTCompressionPropertyKey_GammaLevel string
	// KVTCompressionPropertyKey_GammaLevelRef is the borrowed native CFStringRef for [KVTCompressionPropertyKey_GammaLevel].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTCompressionPropertyKey_GammaLevelRef corefoundation.CFStringRef
	// KVTCompressionPropertyKey_H264EntropyMode is the entropy encoding mode for H.264 compression.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTCompressionPropertyKey_H264EntropyMode
	KVTCompressionPropertyKey_H264EntropyMode string
	// KVTCompressionPropertyKey_H264EntropyModeRef is the borrowed native CFStringRef for [KVTCompressionPropertyKey_H264EntropyMode].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTCompressionPropertyKey_H264EntropyModeRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTCompressionPropertyKey_HDRMetadataInsertionMode
	KVTCompressionPropertyKey_HDRMetadataInsertionMode string
	// KVTCompressionPropertyKey_HDRMetadataInsertionModeRef is the borrowed native CFStringRef for [KVTCompressionPropertyKey_HDRMetadataInsertionMode].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTCompressionPropertyKey_HDRMetadataInsertionModeRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTCompressionPropertyKey_HasLeftStereoEyeView
	KVTCompressionPropertyKey_HasLeftStereoEyeView string
	// KVTCompressionPropertyKey_HasLeftStereoEyeViewRef is the borrowed native CFStringRef for [KVTCompressionPropertyKey_HasLeftStereoEyeView].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTCompressionPropertyKey_HasLeftStereoEyeViewRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTCompressionPropertyKey_HasRightStereoEyeView
	KVTCompressionPropertyKey_HasRightStereoEyeView string
	// KVTCompressionPropertyKey_HasRightStereoEyeViewRef is the borrowed native CFStringRef for [KVTCompressionPropertyKey_HasRightStereoEyeView].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTCompressionPropertyKey_HasRightStereoEyeViewRef corefoundation.CFStringRef
	// KVTCompressionPropertyKey_HeroEye is a value that indicates which eye is the primary eye when rendering in 2D.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTCompressionPropertyKey_HeroEye
	KVTCompressionPropertyKey_HeroEye string
	// KVTCompressionPropertyKey_HeroEyeRef is the borrowed native CFStringRef for [KVTCompressionPropertyKey_HeroEye].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTCompressionPropertyKey_HeroEyeRef corefoundation.CFStringRef
	// KVTCompressionPropertyKey_HorizontalDisparityAdjustment is a value that indicates a relative shift of the left and right images, which changes the zero parallax plane.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTCompressionPropertyKey_HorizontalDisparityAdjustment
	KVTCompressionPropertyKey_HorizontalDisparityAdjustment string
	// KVTCompressionPropertyKey_HorizontalDisparityAdjustmentRef is the borrowed native CFStringRef for [KVTCompressionPropertyKey_HorizontalDisparityAdjustment].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTCompressionPropertyKey_HorizontalDisparityAdjustmentRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTCompressionPropertyKey_HorizontalFieldOfView
	KVTCompressionPropertyKey_HorizontalFieldOfView string
	// KVTCompressionPropertyKey_HorizontalFieldOfViewRef is the borrowed native CFStringRef for [KVTCompressionPropertyKey_HorizontalFieldOfView].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTCompressionPropertyKey_HorizontalFieldOfViewRef corefoundation.CFStringRef
	// KVTCompressionPropertyKey_ICCProfile is the ICC profile for compressed content.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTCompressionPropertyKey_ICCProfile
	KVTCompressionPropertyKey_ICCProfile string
	// KVTCompressionPropertyKey_ICCProfileRef is the borrowed native CFStringRef for [KVTCompressionPropertyKey_ICCProfile].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTCompressionPropertyKey_ICCProfileRef corefoundation.CFStringRef
	// KVTCompressionPropertyKey_LogTransferFunction is indicates that the transfer function or gamma of the content is a log format and identifies the specific log curve. Log curve identifiers include `kCVImageBufferLogTransferFunction_AppleLog` (“com.apple.rec2020.apple-log”) and `kCVImageBufferLogTransferFunction_AppleLog2` (“com.apple.apple-wide-gamut.apple-log”). When the LogTransferFunction is specified for a VTCompressionSession, if source image buffers do not have exactly that LogTransferFunction, encoding will fail.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTCompressionPropertyKey_LogTransferFunction
	KVTCompressionPropertyKey_LogTransferFunction string
	// KVTCompressionPropertyKey_LogTransferFunctionRef is the borrowed native CFStringRef for [KVTCompressionPropertyKey_LogTransferFunction].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTCompressionPropertyKey_LogTransferFunctionRef corefoundation.CFStringRef
	// KVTCompressionPropertyKey_MVHEVCLeftAndRightViewIDs is specifies which view identifier corresponds to the left eye and right eye.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTCompressionPropertyKey_MVHEVCLeftAndRightViewIDs
	KVTCompressionPropertyKey_MVHEVCLeftAndRightViewIDs string
	// KVTCompressionPropertyKey_MVHEVCLeftAndRightViewIDsRef is the borrowed native CFStringRef for [KVTCompressionPropertyKey_MVHEVCLeftAndRightViewIDs].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTCompressionPropertyKey_MVHEVCLeftAndRightViewIDsRef corefoundation.CFStringRef
	// KVTCompressionPropertyKey_MVHEVCVideoLayerIDs is the identifiers of the video layers to encode in a multiview encoding operation.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTCompressionPropertyKey_MVHEVCVideoLayerIDs
	KVTCompressionPropertyKey_MVHEVCVideoLayerIDs string
	// KVTCompressionPropertyKey_MVHEVCVideoLayerIDsRef is the borrowed native CFStringRef for [KVTCompressionPropertyKey_MVHEVCVideoLayerIDs].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTCompressionPropertyKey_MVHEVCVideoLayerIDsRef corefoundation.CFStringRef
	// KVTCompressionPropertyKey_MVHEVCViewIDs is the identifiers of the views corresponding to the video layers in a multiview encoding operation.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTCompressionPropertyKey_MVHEVCViewIDs
	KVTCompressionPropertyKey_MVHEVCViewIDs string
	// KVTCompressionPropertyKey_MVHEVCViewIDsRef is the borrowed native CFStringRef for [KVTCompressionPropertyKey_MVHEVCViewIDs].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTCompressionPropertyKey_MVHEVCViewIDsRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTCompressionPropertyKey_MasteringDisplayColorVolume
	KVTCompressionPropertyKey_MasteringDisplayColorVolume string
	// KVTCompressionPropertyKey_MasteringDisplayColorVolumeRef is the borrowed native CFStringRef for [KVTCompressionPropertyKey_MasteringDisplayColorVolume].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTCompressionPropertyKey_MasteringDisplayColorVolumeRef corefoundation.CFStringRef
	// KVTCompressionPropertyKey_MaxAllowedFrameQP is the maximum allowed encoded frame QP (Quantization Parameter).
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTCompressionPropertyKey_MaxAllowedFrameQP
	KVTCompressionPropertyKey_MaxAllowedFrameQP string
	// KVTCompressionPropertyKey_MaxAllowedFrameQPRef is the borrowed native CFStringRef for [KVTCompressionPropertyKey_MaxAllowedFrameQP].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTCompressionPropertyKey_MaxAllowedFrameQPRef corefoundation.CFStringRef
	// KVTCompressionPropertyKey_MaxFrameDelayCount is the maximum number of frames that a compressor is allowed to hold before it must output a compressed frame.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTCompressionPropertyKey_MaxFrameDelayCount
	KVTCompressionPropertyKey_MaxFrameDelayCount string
	// KVTCompressionPropertyKey_MaxFrameDelayCountRef is the borrowed native CFStringRef for [KVTCompressionPropertyKey_MaxFrameDelayCount].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTCompressionPropertyKey_MaxFrameDelayCountRef corefoundation.CFStringRef
	// KVTCompressionPropertyKey_MaxH264SliceBytes is the maximum slice size for H.264 encoding.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTCompressionPropertyKey_MaxH264SliceBytes
	KVTCompressionPropertyKey_MaxH264SliceBytes string
	// KVTCompressionPropertyKey_MaxH264SliceBytesRef is the borrowed native CFStringRef for [KVTCompressionPropertyKey_MaxH264SliceBytes].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTCompressionPropertyKey_MaxH264SliceBytesRef corefoundation.CFStringRef
	// KVTCompressionPropertyKey_MaxKeyFrameInterval is the maximum interval between key frames, also known as the key frame rate.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTCompressionPropertyKey_MaxKeyFrameInterval
	KVTCompressionPropertyKey_MaxKeyFrameInterval string
	// KVTCompressionPropertyKey_MaxKeyFrameIntervalRef is the borrowed native CFStringRef for [KVTCompressionPropertyKey_MaxKeyFrameInterval].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTCompressionPropertyKey_MaxKeyFrameIntervalRef corefoundation.CFStringRef
	// KVTCompressionPropertyKey_MaxKeyFrameIntervalDuration is the maximum duration from one key frame to the next in seconds.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTCompressionPropertyKey_MaxKeyFrameIntervalDuration
	KVTCompressionPropertyKey_MaxKeyFrameIntervalDuration string
	// KVTCompressionPropertyKey_MaxKeyFrameIntervalDurationRef is the borrowed native CFStringRef for [KVTCompressionPropertyKey_MaxKeyFrameIntervalDuration].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTCompressionPropertyKey_MaxKeyFrameIntervalDurationRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTCompressionPropertyKey_MaximizePowerEfficiency
	KVTCompressionPropertyKey_MaximizePowerEfficiency string
	// KVTCompressionPropertyKey_MaximizePowerEfficiencyRef is the borrowed native CFStringRef for [KVTCompressionPropertyKey_MaximizePowerEfficiency].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTCompressionPropertyKey_MaximizePowerEfficiencyRef corefoundation.CFStringRef
	// KVTCompressionPropertyKey_MaximumRealTimeFrameRate is a value that specifies the maximum real time rate at which frames can be submitted to a compression session.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTCompressionPropertyKey_MaximumRealTimeFrameRate
	KVTCompressionPropertyKey_MaximumRealTimeFrameRate string
	// KVTCompressionPropertyKey_MaximumRealTimeFrameRateRef is the borrowed native CFStringRef for [KVTCompressionPropertyKey_MaximumRealTimeFrameRate].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTCompressionPropertyKey_MaximumRealTimeFrameRateRef corefoundation.CFStringRef
	// KVTCompressionPropertyKey_MinAllowedFrameQP is the minimum allowed encoded frame QP (Quantization Parameter).
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTCompressionPropertyKey_MinAllowedFrameQP
	KVTCompressionPropertyKey_MinAllowedFrameQP string
	// KVTCompressionPropertyKey_MinAllowedFrameQPRef is the borrowed native CFStringRef for [KVTCompressionPropertyKey_MinAllowedFrameQP].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTCompressionPropertyKey_MinAllowedFrameQPRef corefoundation.CFStringRef
	// KVTCompressionPropertyKey_MoreFramesAfterEnd is a Boolean value indicating whether and how a compression session concatenates frames with other compressed frames to form a longer series.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTCompressionPropertyKey_MoreFramesAfterEnd
	KVTCompressionPropertyKey_MoreFramesAfterEnd string
	// KVTCompressionPropertyKey_MoreFramesAfterEndRef is the borrowed native CFStringRef for [KVTCompressionPropertyKey_MoreFramesAfterEnd].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTCompressionPropertyKey_MoreFramesAfterEndRef corefoundation.CFStringRef
	// KVTCompressionPropertyKey_MoreFramesBeforeStart is a Boolean value that indicates whether and how a compression session concatenates frames with other compressed frames to form a longer series.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTCompressionPropertyKey_MoreFramesBeforeStart
	KVTCompressionPropertyKey_MoreFramesBeforeStart string
	// KVTCompressionPropertyKey_MoreFramesBeforeStartRef is the borrowed native CFStringRef for [KVTCompressionPropertyKey_MoreFramesBeforeStart].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTCompressionPropertyKey_MoreFramesBeforeStartRef corefoundation.CFStringRef
	// KVTCompressionPropertyKey_MultiPassStorage is a property key that enables multipass compression and provides storage for encoder private data.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTCompressionPropertyKey_MultiPassStorage
	KVTCompressionPropertyKey_MultiPassStorage string
	// KVTCompressionPropertyKey_MultiPassStorageRef is the borrowed native CFStringRef for [KVTCompressionPropertyKey_MultiPassStorage].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTCompressionPropertyKey_MultiPassStorageRef corefoundation.CFStringRef
	// KVTCompressionPropertyKey_NumberOfPendingFrames is the number of pending frames in the compression session.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTCompressionPropertyKey_NumberOfPendingFrames
	KVTCompressionPropertyKey_NumberOfPendingFrames string
	// KVTCompressionPropertyKey_NumberOfPendingFramesRef is the borrowed native CFStringRef for [KVTCompressionPropertyKey_NumberOfPendingFrames].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTCompressionPropertyKey_NumberOfPendingFramesRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTCompressionPropertyKey_OutputBitDepth
	KVTCompressionPropertyKey_OutputBitDepth string
	// KVTCompressionPropertyKey_OutputBitDepthRef is the borrowed native CFStringRef for [KVTCompressionPropertyKey_OutputBitDepth].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTCompressionPropertyKey_OutputBitDepthRef corefoundation.CFStringRef
	// KVTCompressionPropertyKey_PixelAspectRatio is the pixel aspect ratio for encoded frames.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTCompressionPropertyKey_PixelAspectRatio
	KVTCompressionPropertyKey_PixelAspectRatio string
	// KVTCompressionPropertyKey_PixelAspectRatioRef is the borrowed native CFStringRef for [KVTCompressionPropertyKey_PixelAspectRatio].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTCompressionPropertyKey_PixelAspectRatioRef corefoundation.CFStringRef
	// KVTCompressionPropertyKey_PixelBufferPoolIsShared is a Boolean value indicating whether the common pixel buffer pool is shared between the video encoder and the session client.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTCompressionPropertyKey_PixelBufferPoolIsShared
	KVTCompressionPropertyKey_PixelBufferPoolIsShared string
	// KVTCompressionPropertyKey_PixelBufferPoolIsSharedRef is the borrowed native CFStringRef for [KVTCompressionPropertyKey_PixelBufferPoolIsShared].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTCompressionPropertyKey_PixelBufferPoolIsSharedRef corefoundation.CFStringRef
	// KVTCompressionPropertyKey_PixelTransferProperties is properties for configuring a pixel transfer session.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTCompressionPropertyKey_PixelTransferProperties
	KVTCompressionPropertyKey_PixelTransferProperties string
	// KVTCompressionPropertyKey_PixelTransferPropertiesRef is the borrowed native CFStringRef for [KVTCompressionPropertyKey_PixelTransferProperties].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTCompressionPropertyKey_PixelTransferPropertiesRef corefoundation.CFStringRef
	// KVTCompressionPropertyKey_PreserveAlphaChannel is a key that specifies whether to encode the alpha channel of input video frames.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTCompressionPropertyKey_PreserveAlphaChannel
	KVTCompressionPropertyKey_PreserveAlphaChannel string
	// KVTCompressionPropertyKey_PreserveAlphaChannelRef is the borrowed native CFStringRef for [KVTCompressionPropertyKey_PreserveAlphaChannel].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTCompressionPropertyKey_PreserveAlphaChannelRef corefoundation.CFStringRef
	// KVTCompressionPropertyKey_PreserveDynamicHDRMetadata is specifies whether to preserve dynamic HDR metadata on the input pixel buffer.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTCompressionPropertyKey_PreserveDynamicHDRMetadata
	KVTCompressionPropertyKey_PreserveDynamicHDRMetadata string
	// KVTCompressionPropertyKey_PreserveDynamicHDRMetadataRef is the borrowed native CFStringRef for [KVTCompressionPropertyKey_PreserveDynamicHDRMetadata].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTCompressionPropertyKey_PreserveDynamicHDRMetadataRef corefoundation.CFStringRef
	// KVTCompressionPropertyKey_PrioritizeEncodingSpeedOverQuality is a hint for the video encoder to maximize its speed during encoding, sacrificing quality if needed.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTCompressionPropertyKey_PrioritizeEncodingSpeedOverQuality
	KVTCompressionPropertyKey_PrioritizeEncodingSpeedOverQuality string
	// KVTCompressionPropertyKey_PrioritizeEncodingSpeedOverQualityRef is the borrowed native CFStringRef for [KVTCompressionPropertyKey_PrioritizeEncodingSpeedOverQuality].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTCompressionPropertyKey_PrioritizeEncodingSpeedOverQualityRef corefoundation.CFStringRef
	// KVTCompressionPropertyKey_ProfileLevel is the profile and level for the encoded bitstream.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTCompressionPropertyKey_ProfileLevel
	KVTCompressionPropertyKey_ProfileLevel string
	// KVTCompressionPropertyKey_ProfileLevelRef is the borrowed native CFStringRef for [KVTCompressionPropertyKey_ProfileLevel].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTCompressionPropertyKey_ProfileLevelRef corefoundation.CFStringRef
	// KVTCompressionPropertyKey_ProgressiveScan is a Boolean value indicating whether the DV video stream should have the progressive flag set.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTCompressionPropertyKey_ProgressiveScan
	KVTCompressionPropertyKey_ProgressiveScan string
	// KVTCompressionPropertyKey_ProgressiveScanRef is the borrowed native CFStringRef for [KVTCompressionPropertyKey_ProgressiveScan].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTCompressionPropertyKey_ProgressiveScanRef corefoundation.CFStringRef
	// KVTCompressionPropertyKey_ProjectionKind is a value that indicates the projection kind.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTCompressionPropertyKey_ProjectionKind
	KVTCompressionPropertyKey_ProjectionKind string
	// KVTCompressionPropertyKey_ProjectionKindRef is the borrowed native CFStringRef for [KVTCompressionPropertyKey_ProjectionKind].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTCompressionPropertyKey_ProjectionKindRef corefoundation.CFStringRef
	// KVTCompressionPropertyKey_Quality is the desired compression quality.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTCompressionPropertyKey_Quality
	KVTCompressionPropertyKey_Quality string
	// KVTCompressionPropertyKey_QualityRef is the borrowed native CFStringRef for [KVTCompressionPropertyKey_Quality].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTCompressionPropertyKey_QualityRef corefoundation.CFStringRef
	// KVTCompressionPropertyKey_RealTime is a Boolean value indicating whether it’s recommended that the video encoder perform compression in real time.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTCompressionPropertyKey_RealTime
	KVTCompressionPropertyKey_RealTime string
	// KVTCompressionPropertyKey_RealTimeRef is the borrowed native CFStringRef for [KVTCompressionPropertyKey_RealTime].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTCompressionPropertyKey_RealTimeRef corefoundation.CFStringRef
	// KVTCompressionPropertyKey_RecommendedParallelizationLimit is the recommended number of compression sessions to instantiate in a parallel encoding configuration.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTCompressionPropertyKey_RecommendedParallelizationLimit
	KVTCompressionPropertyKey_RecommendedParallelizationLimit string
	// KVTCompressionPropertyKey_RecommendedParallelizationLimitRef is the borrowed native CFStringRef for [KVTCompressionPropertyKey_RecommendedParallelizationLimit].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTCompressionPropertyKey_RecommendedParallelizationLimitRef corefoundation.CFStringRef
	// KVTCompressionPropertyKey_RecommendedParallelizedSubdivisionMinimumDuration is the recommended minimum duration for a given subdivision in a parallel encoding configuration.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTCompressionPropertyKey_RecommendedParallelizedSubdivisionMinimumDuration
	KVTCompressionPropertyKey_RecommendedParallelizedSubdivisionMinimumDuration string
	// KVTCompressionPropertyKey_RecommendedParallelizedSubdivisionMinimumDurationRef is the borrowed native CFStringRef for [KVTCompressionPropertyKey_RecommendedParallelizedSubdivisionMinimumDuration].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTCompressionPropertyKey_RecommendedParallelizedSubdivisionMinimumDurationRef corefoundation.CFStringRef
	// KVTCompressionPropertyKey_RecommendedParallelizedSubdivisionMinimumFrameCount is the recommended minimum number of video frames for a given subdivision in a parallel encoding configuration.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTCompressionPropertyKey_RecommendedParallelizedSubdivisionMinimumFrameCount
	KVTCompressionPropertyKey_RecommendedParallelizedSubdivisionMinimumFrameCount string
	// KVTCompressionPropertyKey_RecommendedParallelizedSubdivisionMinimumFrameCountRef is the borrowed native CFStringRef for [KVTCompressionPropertyKey_RecommendedParallelizedSubdivisionMinimumFrameCount].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTCompressionPropertyKey_RecommendedParallelizedSubdivisionMinimumFrameCountRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTCompressionPropertyKey_ReferenceBufferCount
	KVTCompressionPropertyKey_ReferenceBufferCount string
	// KVTCompressionPropertyKey_ReferenceBufferCountRef is the borrowed native CFStringRef for [KVTCompressionPropertyKey_ReferenceBufferCount].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTCompressionPropertyKey_ReferenceBufferCountRef corefoundation.CFStringRef
	// KVTCompressionPropertyKey_SourceFrameCount is the number of source frames, if known.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTCompressionPropertyKey_SourceFrameCount
	KVTCompressionPropertyKey_SourceFrameCount string
	// KVTCompressionPropertyKey_SourceFrameCountRef is the borrowed native CFStringRef for [KVTCompressionPropertyKey_SourceFrameCount].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTCompressionPropertyKey_SourceFrameCountRef corefoundation.CFStringRef
	// KVTCompressionPropertyKey_SpatialAdaptiveQPLevel is a value that controls spatial adaptation of the quantization parameter (QP) based on per-frame statistics.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTCompressionPropertyKey_SpatialAdaptiveQPLevel
	KVTCompressionPropertyKey_SpatialAdaptiveQPLevel string
	// KVTCompressionPropertyKey_SpatialAdaptiveQPLevelRef is the borrowed native CFStringRef for [KVTCompressionPropertyKey_SpatialAdaptiveQPLevel].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTCompressionPropertyKey_SpatialAdaptiveQPLevelRef corefoundation.CFStringRef
	// KVTCompressionPropertyKey_StereoCameraBaseline is a value that specifies the distance between centers of the lenses of the camera system.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTCompressionPropertyKey_StereoCameraBaseline
	KVTCompressionPropertyKey_StereoCameraBaseline string
	// KVTCompressionPropertyKey_StereoCameraBaselineRef is the borrowed native CFStringRef for [KVTCompressionPropertyKey_StereoCameraBaseline].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTCompressionPropertyKey_StereoCameraBaselineRef corefoundation.CFStringRef
	// KVTCompressionPropertyKey_SuggestedLookAheadFrameCount is a value that requests that the encoder retain the specified number of frames during encoding.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTCompressionPropertyKey_SuggestedLookAheadFrameCount
	KVTCompressionPropertyKey_SuggestedLookAheadFrameCount string
	// KVTCompressionPropertyKey_SuggestedLookAheadFrameCountRef is the borrowed native CFStringRef for [KVTCompressionPropertyKey_SuggestedLookAheadFrameCount].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTCompressionPropertyKey_SuggestedLookAheadFrameCountRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTCompressionPropertyKey_SupportedPresetDictionaries
	KVTCompressionPropertyKey_SupportedPresetDictionaries string
	// KVTCompressionPropertyKey_SupportedPresetDictionariesRef is the borrowed native CFStringRef for [KVTCompressionPropertyKey_SupportedPresetDictionaries].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTCompressionPropertyKey_SupportedPresetDictionariesRef corefoundation.CFStringRef
	// KVTCompressionPropertyKey_SupportsBaseFrameQP is a value that indicates whether the encoder supports base frame QP requests.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTCompressionPropertyKey_SupportsBaseFrameQP
	KVTCompressionPropertyKey_SupportsBaseFrameQP string
	// KVTCompressionPropertyKey_SupportsBaseFrameQPRef is the borrowed native CFStringRef for [KVTCompressionPropertyKey_SupportsBaseFrameQP].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTCompressionPropertyKey_SupportsBaseFrameQPRef corefoundation.CFStringRef
	// KVTCompressionPropertyKey_TargetQualityForAlpha is the target quality to use for encoding the alpha channel.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTCompressionPropertyKey_TargetQualityForAlpha
	KVTCompressionPropertyKey_TargetQualityForAlpha string
	// KVTCompressionPropertyKey_TargetQualityForAlphaRef is the borrowed native CFStringRef for [KVTCompressionPropertyKey_TargetQualityForAlpha].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTCompressionPropertyKey_TargetQualityForAlphaRef corefoundation.CFStringRef
	// KVTCompressionPropertyKey_TransferFunction is the transfer function for compressed content.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTCompressionPropertyKey_TransferFunction
	KVTCompressionPropertyKey_TransferFunction string
	// KVTCompressionPropertyKey_TransferFunctionRef is the borrowed native CFStringRef for [KVTCompressionPropertyKey_TransferFunction].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTCompressionPropertyKey_TransferFunctionRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTCompressionPropertyKey_UsingGPURegistryID
	KVTCompressionPropertyKey_UsingGPURegistryID string
	// KVTCompressionPropertyKey_UsingGPURegistryIDRef is the borrowed native CFStringRef for [KVTCompressionPropertyKey_UsingGPURegistryID].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTCompressionPropertyKey_UsingGPURegistryIDRef corefoundation.CFStringRef
	// KVTCompressionPropertyKey_UsingHardwareAcceleratedVideoEncoder is a Boolean value indicating whether a hardware-accelerated video encoder is used.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTCompressionPropertyKey_UsingHardwareAcceleratedVideoEncoder
	KVTCompressionPropertyKey_UsingHardwareAcceleratedVideoEncoder string
	// KVTCompressionPropertyKey_UsingHardwareAcceleratedVideoEncoderRef is the borrowed native CFStringRef for [KVTCompressionPropertyKey_UsingHardwareAcceleratedVideoEncoder].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTCompressionPropertyKey_UsingHardwareAcceleratedVideoEncoderRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTCompressionPropertyKey_VBVBufferDuration
	KVTCompressionPropertyKey_VBVBufferDuration string
	// KVTCompressionPropertyKey_VBVBufferDurationRef is the borrowed native CFStringRef for [KVTCompressionPropertyKey_VBVBufferDuration].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTCompressionPropertyKey_VBVBufferDurationRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTCompressionPropertyKey_VBVInitialDelayPercentage
	KVTCompressionPropertyKey_VBVInitialDelayPercentage string
	// KVTCompressionPropertyKey_VBVInitialDelayPercentageRef is the borrowed native CFStringRef for [KVTCompressionPropertyKey_VBVInitialDelayPercentage].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTCompressionPropertyKey_VBVInitialDelayPercentageRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTCompressionPropertyKey_VBVMaxBitRate
	KVTCompressionPropertyKey_VBVMaxBitRate string
	// KVTCompressionPropertyKey_VBVMaxBitRateRef is the borrowed native CFStringRef for [KVTCompressionPropertyKey_VBVMaxBitRate].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTCompressionPropertyKey_VBVMaxBitRateRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTCompressionPropertyKey_VariableBitRate
	KVTCompressionPropertyKey_VariableBitRate string
	// KVTCompressionPropertyKey_VariableBitRateRef is the borrowed native CFStringRef for [KVTCompressionPropertyKey_VariableBitRate].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTCompressionPropertyKey_VariableBitRateRef corefoundation.CFStringRef
	// KVTCompressionPropertyKey_VideoEncoderPixelBufferAttributes is the video encoder’s pixel buffer attributes for the compression session.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTCompressionPropertyKey_VideoEncoderPixelBufferAttributes
	KVTCompressionPropertyKey_VideoEncoderPixelBufferAttributes string
	// KVTCompressionPropertyKey_VideoEncoderPixelBufferAttributesRef is the borrowed native CFStringRef for [KVTCompressionPropertyKey_VideoEncoderPixelBufferAttributes].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTCompressionPropertyKey_VideoEncoderPixelBufferAttributesRef corefoundation.CFStringRef
	// KVTCompressionPropertyKey_ViewPackingKind is a value that indicates the view packing kind.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTCompressionPropertyKey_ViewPackingKind
	KVTCompressionPropertyKey_ViewPackingKind string
	// KVTCompressionPropertyKey_ViewPackingKindRef is the borrowed native CFStringRef for [KVTCompressionPropertyKey_ViewPackingKind].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTCompressionPropertyKey_ViewPackingKindRef corefoundation.CFStringRef
	// KVTCompressionPropertyKey_YCbCrMatrix is the YCbCr matrix for compressed content.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTCompressionPropertyKey_YCbCrMatrix
	KVTCompressionPropertyKey_YCbCrMatrix string
	// KVTCompressionPropertyKey_YCbCrMatrixRef is the borrowed native CFStringRef for [KVTCompressionPropertyKey_YCbCrMatrix].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTCompressionPropertyKey_YCbCrMatrixRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTDecodeFrameOptionKey_ContentAnalyzerCropRectangle
	KVTDecodeFrameOptionKey_ContentAnalyzerCropRectangle string
	// KVTDecodeFrameOptionKey_ContentAnalyzerCropRectangleRef is the borrowed native CFStringRef for [KVTDecodeFrameOptionKey_ContentAnalyzerCropRectangle].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTDecodeFrameOptionKey_ContentAnalyzerCropRectangleRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTDecodeFrameOptionKey_ContentAnalyzerRotation
	KVTDecodeFrameOptionKey_ContentAnalyzerRotation string
	// KVTDecodeFrameOptionKey_ContentAnalyzerRotationRef is the borrowed native CFStringRef for [KVTDecodeFrameOptionKey_ContentAnalyzerRotation].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTDecodeFrameOptionKey_ContentAnalyzerRotationRef corefoundation.CFStringRef
	// KVTDecompressionPropertyKey_AllowBitstreamToChangeFrameDimensions is a Boolean value that indicates whether a decoder is allowed to output buffers matching reduced frame dimensions in the bitstream rather than under-filling them.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTDecompressionPropertyKey_AllowBitstreamToChangeFrameDimensions
	KVTDecompressionPropertyKey_AllowBitstreamToChangeFrameDimensions string
	// KVTDecompressionPropertyKey_AllowBitstreamToChangeFrameDimensionsRef is the borrowed native CFStringRef for [KVTDecompressionPropertyKey_AllowBitstreamToChangeFrameDimensions].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTDecompressionPropertyKey_AllowBitstreamToChangeFrameDimensionsRef corefoundation.CFStringRef
	// KVTDecompressionPropertyKey_ContentHasInterframeDependencies is an optional Boolean property indicating if the content being decoded has interframe dependencies, if the decoder knows.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTDecompressionPropertyKey_ContentHasInterframeDependencies
	KVTDecompressionPropertyKey_ContentHasInterframeDependencies string
	// KVTDecompressionPropertyKey_ContentHasInterframeDependenciesRef is the borrowed native CFStringRef for [KVTDecompressionPropertyKey_ContentHasInterframeDependencies].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTDecompressionPropertyKey_ContentHasInterframeDependenciesRef corefoundation.CFStringRef
	// KVTDecompressionPropertyKey_DecoderProducesRAWOutput is a value that indicates whether the decoder can produce RAW output requiring a RAW processing session for post-decode processing.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTDecompressionPropertyKey_DecoderProducesRAWOutput
	KVTDecompressionPropertyKey_DecoderProducesRAWOutput string
	// KVTDecompressionPropertyKey_DecoderProducesRAWOutputRef is the borrowed native CFStringRef for [KVTDecompressionPropertyKey_DecoderProducesRAWOutput].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTDecompressionPropertyKey_DecoderProducesRAWOutputRef corefoundation.CFStringRef
	// KVTDecompressionPropertyKey_DeinterlaceMode is modes for requesting a specific deinterlacing technique.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTDecompressionPropertyKey_DeinterlaceMode
	KVTDecompressionPropertyKey_DeinterlaceMode string
	// KVTDecompressionPropertyKey_DeinterlaceModeRef is the borrowed native CFStringRef for [KVTDecompressionPropertyKey_DeinterlaceMode].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTDecompressionPropertyKey_DeinterlaceModeRef corefoundation.CFStringRef
	// KVTDecompressionPropertyKey_FieldMode is modes for special handling of interlaced content (optional).
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTDecompressionPropertyKey_FieldMode
	KVTDecompressionPropertyKey_FieldMode string
	// KVTDecompressionPropertyKey_FieldModeRef is the borrowed native CFStringRef for [KVTDecompressionPropertyKey_FieldMode].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTDecompressionPropertyKey_FieldModeRef corefoundation.CFStringRef
	// KVTDecompressionPropertyKey_GeneratePerFrameHDRDisplayMetadata is a key that indicates to generate per frame HDR Metadata and attach it to the resulting decoded pixel buffers.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTDecompressionPropertyKey_GeneratePerFrameHDRDisplayMetadata
	KVTDecompressionPropertyKey_GeneratePerFrameHDRDisplayMetadata string
	// KVTDecompressionPropertyKey_GeneratePerFrameHDRDisplayMetadataRef is the borrowed native CFStringRef for [KVTDecompressionPropertyKey_GeneratePerFrameHDRDisplayMetadata].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTDecompressionPropertyKey_GeneratePerFrameHDRDisplayMetadataRef corefoundation.CFStringRef
	// KVTDecompressionPropertyKey_MaxOutputPresentationTimeStampOfFramesBeingDecoded is the maximum output presentation timestamp of the frames currently being decoded.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTDecompressionPropertyKey_MaxOutputPresentationTimeStampOfFramesBeingDecoded
	KVTDecompressionPropertyKey_MaxOutputPresentationTimeStampOfFramesBeingDecoded string
	// KVTDecompressionPropertyKey_MaxOutputPresentationTimeStampOfFramesBeingDecodedRef is the borrowed native CFStringRef for [KVTDecompressionPropertyKey_MaxOutputPresentationTimeStampOfFramesBeingDecoded].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTDecompressionPropertyKey_MaxOutputPresentationTimeStampOfFramesBeingDecodedRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTDecompressionPropertyKey_MaximizePowerEfficiency
	KVTDecompressionPropertyKey_MaximizePowerEfficiency string
	// KVTDecompressionPropertyKey_MaximizePowerEfficiencyRef is the borrowed native CFStringRef for [KVTDecompressionPropertyKey_MaximizePowerEfficiency].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTDecompressionPropertyKey_MaximizePowerEfficiencyRef corefoundation.CFStringRef
	// KVTDecompressionPropertyKey_MinOutputPresentationTimeStampOfFramesBeingDecoded is the minimum output presentation timestamp of the frames currently being decoded.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTDecompressionPropertyKey_MinOutputPresentationTimeStampOfFramesBeingDecoded
	KVTDecompressionPropertyKey_MinOutputPresentationTimeStampOfFramesBeingDecoded string
	// KVTDecompressionPropertyKey_MinOutputPresentationTimeStampOfFramesBeingDecodedRef is the borrowed native CFStringRef for [KVTDecompressionPropertyKey_MinOutputPresentationTimeStampOfFramesBeingDecoded].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTDecompressionPropertyKey_MinOutputPresentationTimeStampOfFramesBeingDecodedRef corefoundation.CFStringRef
	// KVTDecompressionPropertyKey_NumberOfFramesBeingDecoded is returns the number of frames currently being decoded.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTDecompressionPropertyKey_NumberOfFramesBeingDecoded
	KVTDecompressionPropertyKey_NumberOfFramesBeingDecoded string
	// KVTDecompressionPropertyKey_NumberOfFramesBeingDecodedRef is the borrowed native CFStringRef for [KVTDecompressionPropertyKey_NumberOfFramesBeingDecoded].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTDecompressionPropertyKey_NumberOfFramesBeingDecodedRef corefoundation.CFStringRef
	// KVTDecompressionPropertyKey_OnlyTheseFrames is requests that frames be filtered by type.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTDecompressionPropertyKey_OnlyTheseFrames
	KVTDecompressionPropertyKey_OnlyTheseFrames string
	// KVTDecompressionPropertyKey_OnlyTheseFramesRef is the borrowed native CFStringRef for [KVTDecompressionPropertyKey_OnlyTheseFrames].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTDecompressionPropertyKey_OnlyTheseFramesRef corefoundation.CFStringRef
	// KVTDecompressionPropertyKey_OutputPoolRequestedMinimumBufferCount is the requested minimum buffer count that a decompression session should use for its output pixel buffer pool, without releasing buffers while the number in use is below this level.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTDecompressionPropertyKey_OutputPoolRequestedMinimumBufferCount
	KVTDecompressionPropertyKey_OutputPoolRequestedMinimumBufferCount string
	// KVTDecompressionPropertyKey_OutputPoolRequestedMinimumBufferCountRef is the borrowed native CFStringRef for [KVTDecompressionPropertyKey_OutputPoolRequestedMinimumBufferCount].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTDecompressionPropertyKey_OutputPoolRequestedMinimumBufferCountRef corefoundation.CFStringRef
	// KVTDecompressionPropertyKey_PixelBufferPool is a pixel buffer pool for pixel buffers being output by the decompression session.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTDecompressionPropertyKey_PixelBufferPool
	KVTDecompressionPropertyKey_PixelBufferPool string
	// KVTDecompressionPropertyKey_PixelBufferPoolRef is the borrowed native CFStringRef for [KVTDecompressionPropertyKey_PixelBufferPool].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTDecompressionPropertyKey_PixelBufferPoolRef corefoundation.CFStringRef
	// KVTDecompressionPropertyKey_PixelBufferPoolIsShared is a Boolean value indicating whether a common pixel buffer pool is shared between the video decoder and the session client.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTDecompressionPropertyKey_PixelBufferPoolIsShared
	KVTDecompressionPropertyKey_PixelBufferPoolIsShared string
	// KVTDecompressionPropertyKey_PixelBufferPoolIsSharedRef is the borrowed native CFStringRef for [KVTDecompressionPropertyKey_PixelBufferPoolIsShared].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTDecompressionPropertyKey_PixelBufferPoolIsSharedRef corefoundation.CFStringRef
	// KVTDecompressionPropertyKey_PixelFormatsWithReducedResolutionSupport is pixel formats that support reduced-resolution decoding (optional).
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTDecompressionPropertyKey_PixelFormatsWithReducedResolutionSupport
	KVTDecompressionPropertyKey_PixelFormatsWithReducedResolutionSupport string
	// KVTDecompressionPropertyKey_PixelFormatsWithReducedResolutionSupportRef is the borrowed native CFStringRef for [KVTDecompressionPropertyKey_PixelFormatsWithReducedResolutionSupport].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTDecompressionPropertyKey_PixelFormatsWithReducedResolutionSupportRef corefoundation.CFStringRef
	// KVTDecompressionPropertyKey_PixelTransferProperties is specific pixel transfer features to be used during decompression.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTDecompressionPropertyKey_PixelTransferProperties
	KVTDecompressionPropertyKey_PixelTransferProperties string
	// KVTDecompressionPropertyKey_PixelTransferPropertiesRef is the borrowed native CFStringRef for [KVTDecompressionPropertyKey_PixelTransferProperties].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTDecompressionPropertyKey_PixelTransferPropertiesRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTDecompressionPropertyKey_PropagatePerFrameHDRDisplayMetadata
	KVTDecompressionPropertyKey_PropagatePerFrameHDRDisplayMetadata string
	// KVTDecompressionPropertyKey_PropagatePerFrameHDRDisplayMetadataRef is the borrowed native CFStringRef for [KVTDecompressionPropertyKey_PropagatePerFrameHDRDisplayMetadata].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTDecompressionPropertyKey_PropagatePerFrameHDRDisplayMetadataRef corefoundation.CFStringRef
	// KVTDecompressionPropertyKey_RealTime is a Boolean value indicating whether it’s recommended that the video decoder perform decompression in real time.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTDecompressionPropertyKey_RealTime
	KVTDecompressionPropertyKey_RealTime string
	// KVTDecompressionPropertyKey_RealTimeRef is the borrowed native CFStringRef for [KVTDecompressionPropertyKey_RealTime].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTDecompressionPropertyKey_RealTimeRef corefoundation.CFStringRef
	// KVTDecompressionPropertyKey_ReducedCoefficientDecode is requests approximation during decoding.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTDecompressionPropertyKey_ReducedCoefficientDecode
	KVTDecompressionPropertyKey_ReducedCoefficientDecode string
	// KVTDecompressionPropertyKey_ReducedCoefficientDecodeRef is the borrowed native CFStringRef for [KVTDecompressionPropertyKey_ReducedCoefficientDecode].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTDecompressionPropertyKey_ReducedCoefficientDecodeRef corefoundation.CFStringRef
	// KVTDecompressionPropertyKey_ReducedFrameDelivery is the proportion of frames that should be delivered, indicating that the rest may be dropped.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTDecompressionPropertyKey_ReducedFrameDelivery
	KVTDecompressionPropertyKey_ReducedFrameDelivery string
	// KVTDecompressionPropertyKey_ReducedFrameDeliveryRef is the borrowed native CFStringRef for [KVTDecompressionPropertyKey_ReducedFrameDelivery].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTDecompressionPropertyKey_ReducedFrameDeliveryRef corefoundation.CFStringRef
	// KVTDecompressionPropertyKey_ReducedResolutionDecode is request decoding at smaller resolutions than full-size (optional).
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTDecompressionPropertyKey_ReducedResolutionDecode
	KVTDecompressionPropertyKey_ReducedResolutionDecode string
	// KVTDecompressionPropertyKey_ReducedResolutionDecodeRef is the borrowed native CFStringRef for [KVTDecompressionPropertyKey_ReducedResolutionDecode].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTDecompressionPropertyKey_ReducedResolutionDecodeRef corefoundation.CFStringRef
	// KVTDecompressionPropertyKey_RequestRAWOutput is for decoders that produce RAW output, this property requests that the decompression session provides unprocessed output.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTDecompressionPropertyKey_RequestRAWOutput
	KVTDecompressionPropertyKey_RequestRAWOutput string
	// KVTDecompressionPropertyKey_RequestRAWOutputRef is the borrowed native CFStringRef for [KVTDecompressionPropertyKey_RequestRAWOutput].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTDecompressionPropertyKey_RequestRAWOutputRef corefoundation.CFStringRef
	// KVTDecompressionPropertyKey_RequestedMVHEVCVideoLayerIDs is requests multi-image decoding of specific MV-HEVC video layers.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTDecompressionPropertyKey_RequestedMVHEVCVideoLayerIDs
	KVTDecompressionPropertyKey_RequestedMVHEVCVideoLayerIDs string
	// KVTDecompressionPropertyKey_RequestedMVHEVCVideoLayerIDsRef is the borrowed native CFStringRef for [KVTDecompressionPropertyKey_RequestedMVHEVCVideoLayerIDs].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTDecompressionPropertyKey_RequestedMVHEVCVideoLayerIDsRef corefoundation.CFStringRef
	// KVTDecompressionPropertyKey_SuggestedQualityOfServiceTiers is an array of dictionaries that describe decreasing quality-of-service levels that clients can use to maintain realtime playback (optional).
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTDecompressionPropertyKey_SuggestedQualityOfServiceTiers
	KVTDecompressionPropertyKey_SuggestedQualityOfServiceTiers string
	// KVTDecompressionPropertyKey_SuggestedQualityOfServiceTiersRef is the borrowed native CFStringRef for [KVTDecompressionPropertyKey_SuggestedQualityOfServiceTiers].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTDecompressionPropertyKey_SuggestedQualityOfServiceTiersRef corefoundation.CFStringRef
	// KVTDecompressionPropertyKey_SupportedPixelFormatsOrderedByPerformance is an array indicating speed tradeoffs between pixel formats (optional).
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTDecompressionPropertyKey_SupportedPixelFormatsOrderedByPerformance
	KVTDecompressionPropertyKey_SupportedPixelFormatsOrderedByPerformance string
	// KVTDecompressionPropertyKey_SupportedPixelFormatsOrderedByPerformanceRef is the borrowed native CFStringRef for [KVTDecompressionPropertyKey_SupportedPixelFormatsOrderedByPerformance].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTDecompressionPropertyKey_SupportedPixelFormatsOrderedByPerformanceRef corefoundation.CFStringRef
	// KVTDecompressionPropertyKey_SupportedPixelFormatsOrderedByQuality is an array indicating quality levels among pixel formats.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTDecompressionPropertyKey_SupportedPixelFormatsOrderedByQuality
	KVTDecompressionPropertyKey_SupportedPixelFormatsOrderedByQuality string
	// KVTDecompressionPropertyKey_SupportedPixelFormatsOrderedByQualityRef is the borrowed native CFStringRef for [KVTDecompressionPropertyKey_SupportedPixelFormatsOrderedByQuality].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTDecompressionPropertyKey_SupportedPixelFormatsOrderedByQualityRef corefoundation.CFStringRef
	// KVTDecompressionPropertyKey_ThreadCount is the number of threads used by a codec or the suggested number of threads to use (optional).
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTDecompressionPropertyKey_ThreadCount
	KVTDecompressionPropertyKey_ThreadCount string
	// KVTDecompressionPropertyKey_ThreadCountRef is the borrowed native CFStringRef for [KVTDecompressionPropertyKey_ThreadCount].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTDecompressionPropertyKey_ThreadCountRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTDecompressionPropertyKey_UsingGPURegistryID
	KVTDecompressionPropertyKey_UsingGPURegistryID string
	// KVTDecompressionPropertyKey_UsingGPURegistryIDRef is the borrowed native CFStringRef for [KVTDecompressionPropertyKey_UsingGPURegistryID].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTDecompressionPropertyKey_UsingGPURegistryIDRef corefoundation.CFStringRef
	// KVTDecompressionPropertyKey_UsingHardwareAcceleratedVideoDecoder is indicates if a hardware-accelerated video decoder is being used.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTDecompressionPropertyKey_UsingHardwareAcceleratedVideoDecoder
	KVTDecompressionPropertyKey_UsingHardwareAcceleratedVideoDecoder string
	// KVTDecompressionPropertyKey_UsingHardwareAcceleratedVideoDecoderRef is the borrowed native CFStringRef for [KVTDecompressionPropertyKey_UsingHardwareAcceleratedVideoDecoder].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTDecompressionPropertyKey_UsingHardwareAcceleratedVideoDecoderRef corefoundation.CFStringRef
	// KVTDecompressionProperty_DeinterlaceMode_Temporal is a temporal deinterlace mode.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTDecompressionProperty_DeinterlaceMode_Temporal
	KVTDecompressionProperty_DeinterlaceMode_Temporal string
	// KVTDecompressionProperty_DeinterlaceMode_TemporalRef is the borrowed native CFStringRef for [KVTDecompressionProperty_DeinterlaceMode_Temporal].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTDecompressionProperty_DeinterlaceMode_TemporalRef corefoundation.CFStringRef
	// KVTDecompressionProperty_DeinterlaceMode_VerticalFilter is a vertical filter deinterlace mode.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTDecompressionProperty_DeinterlaceMode_VerticalFilter
	KVTDecompressionProperty_DeinterlaceMode_VerticalFilter string
	// KVTDecompressionProperty_DeinterlaceMode_VerticalFilterRef is the borrowed native CFStringRef for [KVTDecompressionProperty_DeinterlaceMode_VerticalFilter].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTDecompressionProperty_DeinterlaceMode_VerticalFilterRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTDecompressionProperty_FieldMode_BothFields
	KVTDecompressionProperty_FieldMode_BothFields string
	// KVTDecompressionProperty_FieldMode_BothFieldsRef is the borrowed native CFStringRef for [KVTDecompressionProperty_FieldMode_BothFields].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTDecompressionProperty_FieldMode_BothFieldsRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTDecompressionProperty_FieldMode_BottomFieldOnly
	KVTDecompressionProperty_FieldMode_BottomFieldOnly string
	// KVTDecompressionProperty_FieldMode_BottomFieldOnlyRef is the borrowed native CFStringRef for [KVTDecompressionProperty_FieldMode_BottomFieldOnly].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTDecompressionProperty_FieldMode_BottomFieldOnlyRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTDecompressionProperty_FieldMode_DeinterlaceFields
	KVTDecompressionProperty_FieldMode_DeinterlaceFields string
	// KVTDecompressionProperty_FieldMode_DeinterlaceFieldsRef is the borrowed native CFStringRef for [KVTDecompressionProperty_FieldMode_DeinterlaceFields].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTDecompressionProperty_FieldMode_DeinterlaceFieldsRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTDecompressionProperty_FieldMode_SingleField
	KVTDecompressionProperty_FieldMode_SingleField string
	// KVTDecompressionProperty_FieldMode_SingleFieldRef is the borrowed native CFStringRef for [KVTDecompressionProperty_FieldMode_SingleField].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTDecompressionProperty_FieldMode_SingleFieldRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTDecompressionProperty_FieldMode_TopFieldOnly
	KVTDecompressionProperty_FieldMode_TopFieldOnly string
	// KVTDecompressionProperty_FieldMode_TopFieldOnlyRef is the borrowed native CFStringRef for [KVTDecompressionProperty_FieldMode_TopFieldOnly].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTDecompressionProperty_FieldMode_TopFieldOnlyRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTDecompressionProperty_OnlyTheseFrames_AllFrames
	KVTDecompressionProperty_OnlyTheseFrames_AllFrames string
	// KVTDecompressionProperty_OnlyTheseFrames_AllFramesRef is the borrowed native CFStringRef for [KVTDecompressionProperty_OnlyTheseFrames_AllFrames].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTDecompressionProperty_OnlyTheseFrames_AllFramesRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTDecompressionProperty_OnlyTheseFrames_IFrames
	KVTDecompressionProperty_OnlyTheseFrames_IFrames string
	// KVTDecompressionProperty_OnlyTheseFrames_IFramesRef is the borrowed native CFStringRef for [KVTDecompressionProperty_OnlyTheseFrames_IFrames].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTDecompressionProperty_OnlyTheseFrames_IFramesRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTDecompressionProperty_OnlyTheseFrames_KeyFrames
	KVTDecompressionProperty_OnlyTheseFrames_KeyFrames string
	// KVTDecompressionProperty_OnlyTheseFrames_KeyFramesRef is the borrowed native CFStringRef for [KVTDecompressionProperty_OnlyTheseFrames_KeyFrames].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTDecompressionProperty_OnlyTheseFrames_KeyFramesRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTDecompressionProperty_OnlyTheseFrames_NonDroppableFrames
	KVTDecompressionProperty_OnlyTheseFrames_NonDroppableFrames string
	// KVTDecompressionProperty_OnlyTheseFrames_NonDroppableFramesRef is the borrowed native CFStringRef for [KVTDecompressionProperty_OnlyTheseFrames_NonDroppableFrames].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTDecompressionProperty_OnlyTheseFrames_NonDroppableFramesRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTDecompressionProperty_TemporalLevelLimit
	KVTDecompressionProperty_TemporalLevelLimit string
	// KVTDecompressionProperty_TemporalLevelLimitRef is the borrowed native CFStringRef for [KVTDecompressionProperty_TemporalLevelLimit].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTDecompressionProperty_TemporalLevelLimitRef corefoundation.CFStringRef
	// KVTDecompressionResolutionKey_Height is a key to specify the resolution height.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTDecompressionResolutionKey_Height
	KVTDecompressionResolutionKey_Height string
	// KVTDecompressionResolutionKey_HeightRef is the borrowed native CFStringRef for [KVTDecompressionResolutionKey_Height].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTDecompressionResolutionKey_HeightRef corefoundation.CFStringRef
	// KVTDecompressionResolutionKey_Width is a key to specify the resolution width.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTDecompressionResolutionKey_Width
	KVTDecompressionResolutionKey_Width string
	// KVTDecompressionResolutionKey_WidthRef is the borrowed native CFStringRef for [KVTDecompressionResolutionKey_Width].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTDecompressionResolutionKey_WidthRef corefoundation.CFStringRef
	// KVTDownsamplingMode_Average is average missing samples (default center).
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTDownsamplingMode_Average
	KVTDownsamplingMode_Average string
	// KVTDownsamplingMode_AverageRef is the borrowed native CFStringRef for [KVTDownsamplingMode_Average].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTDownsamplingMode_AverageRef corefoundation.CFStringRef
	// KVTDownsamplingMode_Decimate is default, decimate extra samples.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTDownsamplingMode_Decimate
	KVTDownsamplingMode_Decimate string
	// KVTDownsamplingMode_DecimateRef is the borrowed native CFStringRef for [KVTDownsamplingMode_Decimate].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTDownsamplingMode_DecimateRef corefoundation.CFStringRef
	// KVTEncodeFrameOptionKey_AcknowledgedLTRTokens is enable Long Term Reference (LTR) frames during encoding.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTEncodeFrameOptionKey_AcknowledgedLTRTokens
	KVTEncodeFrameOptionKey_AcknowledgedLTRTokens string
	// KVTEncodeFrameOptionKey_AcknowledgedLTRTokensRef is the borrowed native CFStringRef for [KVTEncodeFrameOptionKey_AcknowledgedLTRTokens].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTEncodeFrameOptionKey_AcknowledgedLTRTokensRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTEncodeFrameOptionKey_BaseFrameQP
	KVTEncodeFrameOptionKey_BaseFrameQP string
	// KVTEncodeFrameOptionKey_BaseFrameQPRef is the borrowed native CFStringRef for [KVTEncodeFrameOptionKey_BaseFrameQP].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTEncodeFrameOptionKey_BaseFrameQPRef corefoundation.CFStringRef
	// KVTEncodeFrameOptionKey_ForceKeyFrame is boolean value indicating whether the current frame is forced to be a key frame.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTEncodeFrameOptionKey_ForceKeyFrame
	KVTEncodeFrameOptionKey_ForceKeyFrame string
	// KVTEncodeFrameOptionKey_ForceKeyFrameRef is the borrowed native CFStringRef for [KVTEncodeFrameOptionKey_ForceKeyFrame].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTEncodeFrameOptionKey_ForceKeyFrameRef corefoundation.CFStringRef
	// KVTEncodeFrameOptionKey_ForceLTRRefresh is a Boolean value that indicates whether to force Long Term Reference (LTR).
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTEncodeFrameOptionKey_ForceLTRRefresh
	KVTEncodeFrameOptionKey_ForceLTRRefresh string
	// KVTEncodeFrameOptionKey_ForceLTRRefreshRef is the borrowed native CFStringRef for [KVTEncodeFrameOptionKey_ForceLTRRefresh].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTEncodeFrameOptionKey_ForceLTRRefreshRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTH264EntropyMode_CABAC
	KVTH264EntropyMode_CABAC string
	// KVTH264EntropyMode_CABACRef is the borrowed native CFStringRef for [KVTH264EntropyMode_CABAC].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTH264EntropyMode_CABACRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTH264EntropyMode_CAVLC
	KVTH264EntropyMode_CAVLC string
	// KVTH264EntropyMode_CAVLCRef is the borrowed native CFStringRef for [KVTH264EntropyMode_CAVLC].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTH264EntropyMode_CAVLCRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTHDRMetadataInsertionMode_Auto
	KVTHDRMetadataInsertionMode_Auto string
	// KVTHDRMetadataInsertionMode_AutoRef is the borrowed native CFStringRef for [KVTHDRMetadataInsertionMode_Auto].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTHDRMetadataInsertionMode_AutoRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTHDRMetadataInsertionMode_None
	KVTHDRMetadataInsertionMode_None string
	// KVTHDRMetadataInsertionMode_NoneRef is the borrowed native CFStringRef for [KVTHDRMetadataInsertionMode_None].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTHDRMetadataInsertionMode_NoneRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTHDRMetadataInsertionMode_RequestSDRRangePreservation
	KVTHDRMetadataInsertionMode_RequestSDRRangePreservation string
	// KVTHDRMetadataInsertionMode_RequestSDRRangePreservationRef is the borrowed native CFStringRef for [KVTHDRMetadataInsertionMode_RequestSDRRangePreservation].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTHDRMetadataInsertionMode_RequestSDRRangePreservationRef corefoundation.CFStringRef
	// KVTHDRPerFrameMetadataGenerationOptionsKey_HDRFormats is specifies an array of HDR formats to generate.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTHDRPerFrameMetadataGenerationOptionsKey_HDRFormats
	KVTHDRPerFrameMetadataGenerationOptionsKey_HDRFormats string
	// KVTHDRPerFrameMetadataGenerationOptionsKey_HDRFormatsRef is the borrowed native CFStringRef for [KVTHDRPerFrameMetadataGenerationOptionsKey_HDRFormats].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTHDRPerFrameMetadataGenerationOptionsKey_HDRFormatsRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTHeroEye_Left
	KVTHeroEye_Left string
	// KVTHeroEye_LeftRef is the borrowed native CFStringRef for [KVTHeroEye_Left].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTHeroEye_LeftRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTHeroEye_Right
	KVTHeroEye_Right string
	// KVTHeroEye_RightRef is the borrowed native CFStringRef for [KVTHeroEye_Right].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTHeroEye_RightRef corefoundation.CFStringRef
	// KVTMotionEstimationSessionCreationOption_DetectTrueMotion is enable multi pass true motion detection.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTMotionEstimationSessionCreationOption_DetectTrueMotion
	KVTMotionEstimationSessionCreationOption_DetectTrueMotion string
	// KVTMotionEstimationSessionCreationOption_DetectTrueMotionRef is the borrowed native CFStringRef for [KVTMotionEstimationSessionCreationOption_DetectTrueMotion].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTMotionEstimationSessionCreationOption_DetectTrueMotionRef corefoundation.CFStringRef
	// KVTMotionEstimationSessionCreationOption_Label is a label you use to log and track resources.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTMotionEstimationSessionCreationOption_Label
	KVTMotionEstimationSessionCreationOption_Label string
	// KVTMotionEstimationSessionCreationOption_LabelRef is the borrowed native CFStringRef for [KVTMotionEstimationSessionCreationOption_Label].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTMotionEstimationSessionCreationOption_LabelRef corefoundation.CFStringRef
	// KVTMotionEstimationSessionCreationOption_MotionVectorSize is the size of the search blocks that motion estimation session uses.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTMotionEstimationSessionCreationOption_MotionVectorSize
	KVTMotionEstimationSessionCreationOption_MotionVectorSize string
	// KVTMotionEstimationSessionCreationOption_MotionVectorSizeRef is the borrowed native CFStringRef for [KVTMotionEstimationSessionCreationOption_MotionVectorSize].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTMotionEstimationSessionCreationOption_MotionVectorSizeRef corefoundation.CFStringRef
	// KVTMotionEstimationSessionCreationOption_UseMultiPassSearch is an option to use for higher quality motion estimation.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTMotionEstimationSessionCreationOption_UseMultiPassSearch
	KVTMotionEstimationSessionCreationOption_UseMultiPassSearch string
	// KVTMotionEstimationSessionCreationOption_UseMultiPassSearchRef is the borrowed native CFStringRef for [KVTMotionEstimationSessionCreationOption_UseMultiPassSearch].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTMotionEstimationSessionCreationOption_UseMultiPassSearchRef corefoundation.CFStringRef
	// KVTMultiPassStorageCreationOption_DoNotDelete is indicates that the multipass storage object’s backing store should not be deleted when finalized.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTMultiPassStorageCreationOption_DoNotDelete
	KVTMultiPassStorageCreationOption_DoNotDelete string
	// KVTMultiPassStorageCreationOption_DoNotDeleteRef is the borrowed native CFStringRef for [KVTMultiPassStorageCreationOption_DoNotDelete].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTMultiPassStorageCreationOption_DoNotDeleteRef corefoundation.CFStringRef
	// KVTPixelRotationPropertyKey_FlipHorizontalOrientation is a key that specifies a horizontal flip.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTPixelRotationPropertyKey_FlipHorizontalOrientation
	KVTPixelRotationPropertyKey_FlipHorizontalOrientation string
	// KVTPixelRotationPropertyKey_FlipHorizontalOrientationRef is the borrowed native CFStringRef for [KVTPixelRotationPropertyKey_FlipHorizontalOrientation].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTPixelRotationPropertyKey_FlipHorizontalOrientationRef corefoundation.CFStringRef
	// KVTPixelRotationPropertyKey_FlipVerticalOrientation is a key that specifies a vertical flip.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTPixelRotationPropertyKey_FlipVerticalOrientation
	KVTPixelRotationPropertyKey_FlipVerticalOrientation string
	// KVTPixelRotationPropertyKey_FlipVerticalOrientationRef is the borrowed native CFStringRef for [KVTPixelRotationPropertyKey_FlipVerticalOrientation].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTPixelRotationPropertyKey_FlipVerticalOrientationRef corefoundation.CFStringRef
	// KVTPixelRotationPropertyKey_Rotation is a key that specifies the amount of rotation in degrees.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTPixelRotationPropertyKey_Rotation
	KVTPixelRotationPropertyKey_Rotation string
	// KVTPixelRotationPropertyKey_RotationRef is the borrowed native CFStringRef for [KVTPixelRotationPropertyKey_Rotation].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTPixelRotationPropertyKey_RotationRef corefoundation.CFStringRef
	// KVTPixelTransferPropertyKey_DestinationCleanAperture is the clean aperture for destination image buffers.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTPixelTransferPropertyKey_DestinationCleanAperture
	KVTPixelTransferPropertyKey_DestinationCleanAperture string
	// KVTPixelTransferPropertyKey_DestinationCleanApertureRef is the borrowed native CFStringRef for [KVTPixelTransferPropertyKey_DestinationCleanAperture].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTPixelTransferPropertyKey_DestinationCleanApertureRef corefoundation.CFStringRef
	// KVTPixelTransferPropertyKey_DestinationColorPrimaries is the color primaries to be used for destination image buffers.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTPixelTransferPropertyKey_DestinationColorPrimaries
	KVTPixelTransferPropertyKey_DestinationColorPrimaries string
	// KVTPixelTransferPropertyKey_DestinationColorPrimariesRef is the borrowed native CFStringRef for [KVTPixelTransferPropertyKey_DestinationColorPrimaries].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTPixelTransferPropertyKey_DestinationColorPrimariesRef corefoundation.CFStringRef
	// KVTPixelTransferPropertyKey_DestinationICCProfile is the International Color Consortium (ICC) profile for destination image buffers.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTPixelTransferPropertyKey_DestinationICCProfile
	KVTPixelTransferPropertyKey_DestinationICCProfile string
	// KVTPixelTransferPropertyKey_DestinationICCProfileRef is the borrowed native CFStringRef for [KVTPixelTransferPropertyKey_DestinationICCProfile].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTPixelTransferPropertyKey_DestinationICCProfileRef corefoundation.CFStringRef
	// KVTPixelTransferPropertyKey_DestinationPixelAspectRatio is the pixel aspect ratio for destination image buffers.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTPixelTransferPropertyKey_DestinationPixelAspectRatio
	KVTPixelTransferPropertyKey_DestinationPixelAspectRatio string
	// KVTPixelTransferPropertyKey_DestinationPixelAspectRatioRef is the borrowed native CFStringRef for [KVTPixelTransferPropertyKey_DestinationPixelAspectRatio].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTPixelTransferPropertyKey_DestinationPixelAspectRatioRef corefoundation.CFStringRef
	// KVTPixelTransferPropertyKey_DestinationTransferFunction is the color transfer function to be used for destination image buffers.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTPixelTransferPropertyKey_DestinationTransferFunction
	KVTPixelTransferPropertyKey_DestinationTransferFunction string
	// KVTPixelTransferPropertyKey_DestinationTransferFunctionRef is the borrowed native CFStringRef for [KVTPixelTransferPropertyKey_DestinationTransferFunction].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTPixelTransferPropertyKey_DestinationTransferFunctionRef corefoundation.CFStringRef
	// KVTPixelTransferPropertyKey_DestinationYCbCrMatrix is the color matrix to be used for YCbCr to RGB conversions involving the destination image buffers.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTPixelTransferPropertyKey_DestinationYCbCrMatrix
	KVTPixelTransferPropertyKey_DestinationYCbCrMatrix string
	// KVTPixelTransferPropertyKey_DestinationYCbCrMatrixRef is the borrowed native CFStringRef for [KVTPixelTransferPropertyKey_DestinationYCbCrMatrix].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTPixelTransferPropertyKey_DestinationYCbCrMatrixRef corefoundation.CFStringRef
	// KVTPixelTransferPropertyKey_DownsamplingMode is the specific chroma downsampling technique to be used.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTPixelTransferPropertyKey_DownsamplingMode
	KVTPixelTransferPropertyKey_DownsamplingMode string
	// KVTPixelTransferPropertyKey_DownsamplingModeRef is the borrowed native CFStringRef for [KVTPixelTransferPropertyKey_DownsamplingMode].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTPixelTransferPropertyKey_DownsamplingModeRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTPixelTransferPropertyKey_RealTime
	KVTPixelTransferPropertyKey_RealTime string
	// KVTPixelTransferPropertyKey_RealTimeRef is the borrowed native CFStringRef for [KVTPixelTransferPropertyKey_RealTime].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTPixelTransferPropertyKey_RealTimeRef corefoundation.CFStringRef
	// KVTPixelTransferPropertyKey_ScalingMode is scaling mode for images during transfer between source and destination buffers.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTPixelTransferPropertyKey_ScalingMode
	KVTPixelTransferPropertyKey_ScalingMode string
	// KVTPixelTransferPropertyKey_ScalingModeRef is the borrowed native CFStringRef for [KVTPixelTransferPropertyKey_ScalingMode].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTPixelTransferPropertyKey_ScalingModeRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTProfileLevel_H263_Profile0_Level10
	KVTProfileLevel_H263_Profile0_Level10 string
	// KVTProfileLevel_H263_Profile0_Level10Ref is the borrowed native CFStringRef for [KVTProfileLevel_H263_Profile0_Level10].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTProfileLevel_H263_Profile0_Level10Ref corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTProfileLevel_H263_Profile0_Level45
	KVTProfileLevel_H263_Profile0_Level45 string
	// KVTProfileLevel_H263_Profile0_Level45Ref is the borrowed native CFStringRef for [KVTProfileLevel_H263_Profile0_Level45].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTProfileLevel_H263_Profile0_Level45Ref corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTProfileLevel_H263_Profile3_Level45
	KVTProfileLevel_H263_Profile3_Level45 string
	// KVTProfileLevel_H263_Profile3_Level45Ref is the borrowed native CFStringRef for [KVTProfileLevel_H263_Profile3_Level45].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTProfileLevel_H263_Profile3_Level45Ref corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTProfileLevel_H264_Baseline_1_3
	KVTProfileLevel_H264_Baseline_1_3 string
	// KVTProfileLevel_H264_Baseline_1_3Ref is the borrowed native CFStringRef for [KVTProfileLevel_H264_Baseline_1_3].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTProfileLevel_H264_Baseline_1_3Ref corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTProfileLevel_H264_Baseline_3_0
	KVTProfileLevel_H264_Baseline_3_0 string
	// KVTProfileLevel_H264_Baseline_3_0Ref is the borrowed native CFStringRef for [KVTProfileLevel_H264_Baseline_3_0].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTProfileLevel_H264_Baseline_3_0Ref corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTProfileLevel_H264_Baseline_3_1
	KVTProfileLevel_H264_Baseline_3_1 string
	// KVTProfileLevel_H264_Baseline_3_1Ref is the borrowed native CFStringRef for [KVTProfileLevel_H264_Baseline_3_1].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTProfileLevel_H264_Baseline_3_1Ref corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTProfileLevel_H264_Baseline_3_2
	KVTProfileLevel_H264_Baseline_3_2 string
	// KVTProfileLevel_H264_Baseline_3_2Ref is the borrowed native CFStringRef for [KVTProfileLevel_H264_Baseline_3_2].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTProfileLevel_H264_Baseline_3_2Ref corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTProfileLevel_H264_Baseline_4_0
	KVTProfileLevel_H264_Baseline_4_0 string
	// KVTProfileLevel_H264_Baseline_4_0Ref is the borrowed native CFStringRef for [KVTProfileLevel_H264_Baseline_4_0].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTProfileLevel_H264_Baseline_4_0Ref corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTProfileLevel_H264_Baseline_4_1
	KVTProfileLevel_H264_Baseline_4_1 string
	// KVTProfileLevel_H264_Baseline_4_1Ref is the borrowed native CFStringRef for [KVTProfileLevel_H264_Baseline_4_1].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTProfileLevel_H264_Baseline_4_1Ref corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTProfileLevel_H264_Baseline_4_2
	KVTProfileLevel_H264_Baseline_4_2 string
	// KVTProfileLevel_H264_Baseline_4_2Ref is the borrowed native CFStringRef for [KVTProfileLevel_H264_Baseline_4_2].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTProfileLevel_H264_Baseline_4_2Ref corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTProfileLevel_H264_Baseline_5_0
	KVTProfileLevel_H264_Baseline_5_0 string
	// KVTProfileLevel_H264_Baseline_5_0Ref is the borrowed native CFStringRef for [KVTProfileLevel_H264_Baseline_5_0].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTProfileLevel_H264_Baseline_5_0Ref corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTProfileLevel_H264_Baseline_5_1
	KVTProfileLevel_H264_Baseline_5_1 string
	// KVTProfileLevel_H264_Baseline_5_1Ref is the borrowed native CFStringRef for [KVTProfileLevel_H264_Baseline_5_1].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTProfileLevel_H264_Baseline_5_1Ref corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTProfileLevel_H264_Baseline_5_2
	KVTProfileLevel_H264_Baseline_5_2 string
	// KVTProfileLevel_H264_Baseline_5_2Ref is the borrowed native CFStringRef for [KVTProfileLevel_H264_Baseline_5_2].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTProfileLevel_H264_Baseline_5_2Ref corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTProfileLevel_H264_Baseline_AutoLevel
	KVTProfileLevel_H264_Baseline_AutoLevel string
	// KVTProfileLevel_H264_Baseline_AutoLevelRef is the borrowed native CFStringRef for [KVTProfileLevel_H264_Baseline_AutoLevel].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTProfileLevel_H264_Baseline_AutoLevelRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTProfileLevel_H264_ConstrainedBaseline_AutoLevel
	KVTProfileLevel_H264_ConstrainedBaseline_AutoLevel string
	// KVTProfileLevel_H264_ConstrainedBaseline_AutoLevelRef is the borrowed native CFStringRef for [KVTProfileLevel_H264_ConstrainedBaseline_AutoLevel].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTProfileLevel_H264_ConstrainedBaseline_AutoLevelRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTProfileLevel_H264_ConstrainedHigh_AutoLevel
	KVTProfileLevel_H264_ConstrainedHigh_AutoLevel string
	// KVTProfileLevel_H264_ConstrainedHigh_AutoLevelRef is the borrowed native CFStringRef for [KVTProfileLevel_H264_ConstrainedHigh_AutoLevel].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTProfileLevel_H264_ConstrainedHigh_AutoLevelRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTProfileLevel_H264_Extended_5_0
	KVTProfileLevel_H264_Extended_5_0 string
	// KVTProfileLevel_H264_Extended_5_0Ref is the borrowed native CFStringRef for [KVTProfileLevel_H264_Extended_5_0].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTProfileLevel_H264_Extended_5_0Ref corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTProfileLevel_H264_Extended_AutoLevel
	KVTProfileLevel_H264_Extended_AutoLevel string
	// KVTProfileLevel_H264_Extended_AutoLevelRef is the borrowed native CFStringRef for [KVTProfileLevel_H264_Extended_AutoLevel].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTProfileLevel_H264_Extended_AutoLevelRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTProfileLevel_H264_High_3_0
	KVTProfileLevel_H264_High_3_0 string
	// KVTProfileLevel_H264_High_3_0Ref is the borrowed native CFStringRef for [KVTProfileLevel_H264_High_3_0].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTProfileLevel_H264_High_3_0Ref corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTProfileLevel_H264_High_3_1
	KVTProfileLevel_H264_High_3_1 string
	// KVTProfileLevel_H264_High_3_1Ref is the borrowed native CFStringRef for [KVTProfileLevel_H264_High_3_1].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTProfileLevel_H264_High_3_1Ref corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTProfileLevel_H264_High_3_2
	KVTProfileLevel_H264_High_3_2 string
	// KVTProfileLevel_H264_High_3_2Ref is the borrowed native CFStringRef for [KVTProfileLevel_H264_High_3_2].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTProfileLevel_H264_High_3_2Ref corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTProfileLevel_H264_High_4_0
	KVTProfileLevel_H264_High_4_0 string
	// KVTProfileLevel_H264_High_4_0Ref is the borrowed native CFStringRef for [KVTProfileLevel_H264_High_4_0].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTProfileLevel_H264_High_4_0Ref corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTProfileLevel_H264_High_4_1
	KVTProfileLevel_H264_High_4_1 string
	// KVTProfileLevel_H264_High_4_1Ref is the borrowed native CFStringRef for [KVTProfileLevel_H264_High_4_1].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTProfileLevel_H264_High_4_1Ref corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTProfileLevel_H264_High_4_2
	KVTProfileLevel_H264_High_4_2 string
	// KVTProfileLevel_H264_High_4_2Ref is the borrowed native CFStringRef for [KVTProfileLevel_H264_High_4_2].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTProfileLevel_H264_High_4_2Ref corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTProfileLevel_H264_High_5_0
	KVTProfileLevel_H264_High_5_0 string
	// KVTProfileLevel_H264_High_5_0Ref is the borrowed native CFStringRef for [KVTProfileLevel_H264_High_5_0].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTProfileLevel_H264_High_5_0Ref corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTProfileLevel_H264_High_5_1
	KVTProfileLevel_H264_High_5_1 string
	// KVTProfileLevel_H264_High_5_1Ref is the borrowed native CFStringRef for [KVTProfileLevel_H264_High_5_1].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTProfileLevel_H264_High_5_1Ref corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTProfileLevel_H264_High_5_2
	KVTProfileLevel_H264_High_5_2 string
	// KVTProfileLevel_H264_High_5_2Ref is the borrowed native CFStringRef for [KVTProfileLevel_H264_High_5_2].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTProfileLevel_H264_High_5_2Ref corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTProfileLevel_H264_High_AutoLevel
	KVTProfileLevel_H264_High_AutoLevel string
	// KVTProfileLevel_H264_High_AutoLevelRef is the borrowed native CFStringRef for [KVTProfileLevel_H264_High_AutoLevel].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTProfileLevel_H264_High_AutoLevelRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTProfileLevel_H264_Main_3_0
	KVTProfileLevel_H264_Main_3_0 string
	// KVTProfileLevel_H264_Main_3_0Ref is the borrowed native CFStringRef for [KVTProfileLevel_H264_Main_3_0].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTProfileLevel_H264_Main_3_0Ref corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTProfileLevel_H264_Main_3_1
	KVTProfileLevel_H264_Main_3_1 string
	// KVTProfileLevel_H264_Main_3_1Ref is the borrowed native CFStringRef for [KVTProfileLevel_H264_Main_3_1].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTProfileLevel_H264_Main_3_1Ref corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTProfileLevel_H264_Main_3_2
	KVTProfileLevel_H264_Main_3_2 string
	// KVTProfileLevel_H264_Main_3_2Ref is the borrowed native CFStringRef for [KVTProfileLevel_H264_Main_3_2].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTProfileLevel_H264_Main_3_2Ref corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTProfileLevel_H264_Main_4_0
	KVTProfileLevel_H264_Main_4_0 string
	// KVTProfileLevel_H264_Main_4_0Ref is the borrowed native CFStringRef for [KVTProfileLevel_H264_Main_4_0].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTProfileLevel_H264_Main_4_0Ref corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTProfileLevel_H264_Main_4_1
	KVTProfileLevel_H264_Main_4_1 string
	// KVTProfileLevel_H264_Main_4_1Ref is the borrowed native CFStringRef for [KVTProfileLevel_H264_Main_4_1].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTProfileLevel_H264_Main_4_1Ref corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTProfileLevel_H264_Main_4_2
	KVTProfileLevel_H264_Main_4_2 string
	// KVTProfileLevel_H264_Main_4_2Ref is the borrowed native CFStringRef for [KVTProfileLevel_H264_Main_4_2].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTProfileLevel_H264_Main_4_2Ref corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTProfileLevel_H264_Main_5_0
	KVTProfileLevel_H264_Main_5_0 string
	// KVTProfileLevel_H264_Main_5_0Ref is the borrowed native CFStringRef for [KVTProfileLevel_H264_Main_5_0].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTProfileLevel_H264_Main_5_0Ref corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTProfileLevel_H264_Main_5_1
	KVTProfileLevel_H264_Main_5_1 string
	// KVTProfileLevel_H264_Main_5_1Ref is the borrowed native CFStringRef for [KVTProfileLevel_H264_Main_5_1].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTProfileLevel_H264_Main_5_1Ref corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTProfileLevel_H264_Main_5_2
	KVTProfileLevel_H264_Main_5_2 string
	// KVTProfileLevel_H264_Main_5_2Ref is the borrowed native CFStringRef for [KVTProfileLevel_H264_Main_5_2].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTProfileLevel_H264_Main_5_2Ref corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTProfileLevel_H264_Main_AutoLevel
	KVTProfileLevel_H264_Main_AutoLevel string
	// KVTProfileLevel_H264_Main_AutoLevelRef is the borrowed native CFStringRef for [KVTProfileLevel_H264_Main_AutoLevel].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTProfileLevel_H264_Main_AutoLevelRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTProfileLevel_HEVC_Main10_AutoLevel
	KVTProfileLevel_HEVC_Main10_AutoLevel string
	// KVTProfileLevel_HEVC_Main10_AutoLevelRef is the borrowed native CFStringRef for [KVTProfileLevel_HEVC_Main10_AutoLevel].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTProfileLevel_HEVC_Main10_AutoLevelRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTProfileLevel_HEVC_Main42210_AutoLevel
	KVTProfileLevel_HEVC_Main42210_AutoLevel string
	// KVTProfileLevel_HEVC_Main42210_AutoLevelRef is the borrowed native CFStringRef for [KVTProfileLevel_HEVC_Main42210_AutoLevel].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTProfileLevel_HEVC_Main42210_AutoLevelRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTProfileLevel_HEVC_Main_AutoLevel
	KVTProfileLevel_HEVC_Main_AutoLevel string
	// KVTProfileLevel_HEVC_Main_AutoLevelRef is the borrowed native CFStringRef for [KVTProfileLevel_HEVC_Main_AutoLevel].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTProfileLevel_HEVC_Main_AutoLevelRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTProfileLevel_HEVC_Monochrome10_AutoLevel
	KVTProfileLevel_HEVC_Monochrome10_AutoLevel string
	// KVTProfileLevel_HEVC_Monochrome10_AutoLevelRef is the borrowed native CFStringRef for [KVTProfileLevel_HEVC_Monochrome10_AutoLevel].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTProfileLevel_HEVC_Monochrome10_AutoLevelRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTProfileLevel_HEVC_Monochrome_AutoLevel
	KVTProfileLevel_HEVC_Monochrome_AutoLevel string
	// KVTProfileLevel_HEVC_Monochrome_AutoLevelRef is the borrowed native CFStringRef for [KVTProfileLevel_HEVC_Monochrome_AutoLevel].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTProfileLevel_HEVC_Monochrome_AutoLevelRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTProfileLevel_MP4V_AdvancedSimple_L0
	KVTProfileLevel_MP4V_AdvancedSimple_L0 string
	// KVTProfileLevel_MP4V_AdvancedSimple_L0Ref is the borrowed native CFStringRef for [KVTProfileLevel_MP4V_AdvancedSimple_L0].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTProfileLevel_MP4V_AdvancedSimple_L0Ref corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTProfileLevel_MP4V_AdvancedSimple_L1
	KVTProfileLevel_MP4V_AdvancedSimple_L1 string
	// KVTProfileLevel_MP4V_AdvancedSimple_L1Ref is the borrowed native CFStringRef for [KVTProfileLevel_MP4V_AdvancedSimple_L1].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTProfileLevel_MP4V_AdvancedSimple_L1Ref corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTProfileLevel_MP4V_AdvancedSimple_L2
	KVTProfileLevel_MP4V_AdvancedSimple_L2 string
	// KVTProfileLevel_MP4V_AdvancedSimple_L2Ref is the borrowed native CFStringRef for [KVTProfileLevel_MP4V_AdvancedSimple_L2].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTProfileLevel_MP4V_AdvancedSimple_L2Ref corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTProfileLevel_MP4V_AdvancedSimple_L3
	KVTProfileLevel_MP4V_AdvancedSimple_L3 string
	// KVTProfileLevel_MP4V_AdvancedSimple_L3Ref is the borrowed native CFStringRef for [KVTProfileLevel_MP4V_AdvancedSimple_L3].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTProfileLevel_MP4V_AdvancedSimple_L3Ref corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTProfileLevel_MP4V_AdvancedSimple_L4
	KVTProfileLevel_MP4V_AdvancedSimple_L4 string
	// KVTProfileLevel_MP4V_AdvancedSimple_L4Ref is the borrowed native CFStringRef for [KVTProfileLevel_MP4V_AdvancedSimple_L4].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTProfileLevel_MP4V_AdvancedSimple_L4Ref corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTProfileLevel_MP4V_Main_L2
	KVTProfileLevel_MP4V_Main_L2 string
	// KVTProfileLevel_MP4V_Main_L2Ref is the borrowed native CFStringRef for [KVTProfileLevel_MP4V_Main_L2].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTProfileLevel_MP4V_Main_L2Ref corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTProfileLevel_MP4V_Main_L3
	KVTProfileLevel_MP4V_Main_L3 string
	// KVTProfileLevel_MP4V_Main_L3Ref is the borrowed native CFStringRef for [KVTProfileLevel_MP4V_Main_L3].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTProfileLevel_MP4V_Main_L3Ref corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTProfileLevel_MP4V_Main_L4
	KVTProfileLevel_MP4V_Main_L4 string
	// KVTProfileLevel_MP4V_Main_L4Ref is the borrowed native CFStringRef for [KVTProfileLevel_MP4V_Main_L4].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTProfileLevel_MP4V_Main_L4Ref corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTProfileLevel_MP4V_Simple_L0
	KVTProfileLevel_MP4V_Simple_L0 string
	// KVTProfileLevel_MP4V_Simple_L0Ref is the borrowed native CFStringRef for [KVTProfileLevel_MP4V_Simple_L0].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTProfileLevel_MP4V_Simple_L0Ref corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTProfileLevel_MP4V_Simple_L1
	KVTProfileLevel_MP4V_Simple_L1 string
	// KVTProfileLevel_MP4V_Simple_L1Ref is the borrowed native CFStringRef for [KVTProfileLevel_MP4V_Simple_L1].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTProfileLevel_MP4V_Simple_L1Ref corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTProfileLevel_MP4V_Simple_L2
	KVTProfileLevel_MP4V_Simple_L2 string
	// KVTProfileLevel_MP4V_Simple_L2Ref is the borrowed native CFStringRef for [KVTProfileLevel_MP4V_Simple_L2].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTProfileLevel_MP4V_Simple_L2Ref corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTProfileLevel_MP4V_Simple_L3
	KVTProfileLevel_MP4V_Simple_L3 string
	// KVTProfileLevel_MP4V_Simple_L3Ref is the borrowed native CFStringRef for [KVTProfileLevel_MP4V_Simple_L3].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTProfileLevel_MP4V_Simple_L3Ref corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTProjectionKind_AppleImmersiveVideo
	KVTProjectionKind_AppleImmersiveVideo string
	// KVTProjectionKind_AppleImmersiveVideoRef is the borrowed native CFStringRef for [KVTProjectionKind_AppleImmersiveVideo].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTProjectionKind_AppleImmersiveVideoRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTProjectionKind_Equirectangular
	KVTProjectionKind_Equirectangular string
	// KVTProjectionKind_EquirectangularRef is the borrowed native CFStringRef for [KVTProjectionKind_Equirectangular].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTProjectionKind_EquirectangularRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTProjectionKind_HalfEquirectangular
	KVTProjectionKind_HalfEquirectangular string
	// KVTProjectionKind_HalfEquirectangularRef is the borrowed native CFStringRef for [KVTProjectionKind_HalfEquirectangular].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTProjectionKind_HalfEquirectangularRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTProjectionKind_ParametricImmersive
	KVTProjectionKind_ParametricImmersive string
	// KVTProjectionKind_ParametricImmersiveRef is the borrowed native CFStringRef for [KVTProjectionKind_ParametricImmersive].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTProjectionKind_ParametricImmersiveRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTProjectionKind_Rectilinear
	KVTProjectionKind_Rectilinear string
	// KVTProjectionKind_RectilinearRef is the borrowed native CFStringRef for [KVTProjectionKind_Rectilinear].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTProjectionKind_RectilinearRef corefoundation.CFStringRef
	// KVTPropertyDocumentationKey is dictionary key to access any documentation intended for developers only.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTPropertyDocumentationKey
	KVTPropertyDocumentationKey string
	// KVTPropertyDocumentationKeyRef is the borrowed native CFStringRef for [KVTPropertyDocumentationKey].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTPropertyDocumentationKeyRef corefoundation.CFStringRef
	// KVTPropertyReadWriteStatusKey is dictionary key to access the read/write status of a property.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTPropertyReadWriteStatusKey
	KVTPropertyReadWriteStatusKey string
	// KVTPropertyReadWriteStatusKeyRef is the borrowed native CFStringRef for [KVTPropertyReadWriteStatusKey].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTPropertyReadWriteStatusKeyRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTPropertyReadWriteStatus_ReadOnly
	KVTPropertyReadWriteStatus_ReadOnly string
	// KVTPropertyReadWriteStatus_ReadOnlyRef is the borrowed native CFStringRef for [KVTPropertyReadWriteStatus_ReadOnly].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTPropertyReadWriteStatus_ReadOnlyRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTPropertyReadWriteStatus_ReadWrite
	KVTPropertyReadWriteStatus_ReadWrite string
	// KVTPropertyReadWriteStatus_ReadWriteRef is the borrowed native CFStringRef for [KVTPropertyReadWriteStatus_ReadWrite].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTPropertyReadWriteStatus_ReadWriteRef corefoundation.CFStringRef
	// KVTPropertyShouldBeSerializedKey is dictionary key to access the serializable status of a property.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTPropertyShouldBeSerializedKey
	KVTPropertyShouldBeSerializedKey string
	// KVTPropertyShouldBeSerializedKeyRef is the borrowed native CFStringRef for [KVTPropertyShouldBeSerializedKey].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTPropertyShouldBeSerializedKeyRef corefoundation.CFStringRef
	// KVTPropertySupportedValueListKey is dictionary key to access the array of of supported values.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTPropertySupportedValueListKey
	KVTPropertySupportedValueListKey string
	// KVTPropertySupportedValueListKeyRef is the borrowed native CFStringRef for [KVTPropertySupportedValueListKey].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTPropertySupportedValueListKeyRef corefoundation.CFStringRef
	// KVTPropertySupportedValueMaximumKey is dictionary key to access the maximum value of a property.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTPropertySupportedValueMaximumKey
	KVTPropertySupportedValueMaximumKey string
	// KVTPropertySupportedValueMaximumKeyRef is the borrowed native CFStringRef for [KVTPropertySupportedValueMaximumKey].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTPropertySupportedValueMaximumKeyRef corefoundation.CFStringRef
	// KVTPropertySupportedValueMinimumKey is dictionary key to access the minimum value of a property.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTPropertySupportedValueMinimumKey
	KVTPropertySupportedValueMinimumKey string
	// KVTPropertySupportedValueMinimumKeyRef is the borrowed native CFStringRef for [KVTPropertySupportedValueMinimumKey].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTPropertySupportedValueMinimumKeyRef corefoundation.CFStringRef
	// KVTPropertyTypeKey is dictionary key used to access the property type.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTPropertyTypeKey
	KVTPropertyTypeKey string
	// KVTPropertyTypeKeyRef is the borrowed native CFStringRef for [KVTPropertyTypeKey].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTPropertyTypeKeyRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTPropertyType_Boolean
	KVTPropertyType_Boolean string
	// KVTPropertyType_BooleanRef is the borrowed native CFStringRef for [KVTPropertyType_Boolean].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTPropertyType_BooleanRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTPropertyType_Enumeration
	KVTPropertyType_Enumeration string
	// KVTPropertyType_EnumerationRef is the borrowed native CFStringRef for [KVTPropertyType_Enumeration].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTPropertyType_EnumerationRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTPropertyType_Number
	KVTPropertyType_Number string
	// KVTPropertyType_NumberRef is the borrowed native CFStringRef for [KVTPropertyType_Number].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTPropertyType_NumberRef corefoundation.CFStringRef
	// KVTRAWProcessingParameterListElement_Description is the value corresponding to this key is a human-readable description for the element, suitable for displaying in a tooltip or other descriptive UI.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTRAWProcessingParameterListElement_Description
	KVTRAWProcessingParameterListElement_Description string
	// KVTRAWProcessingParameterListElement_DescriptionRef is the borrowed native CFStringRef for [KVTRAWProcessingParameterListElement_Description].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTRAWProcessingParameterListElement_DescriptionRef corefoundation.CFStringRef
	// KVTRAWProcessingParameterListElement_Label is the value corresponding to this key is a human-readable label for the element, suitable for displaying in a list of options.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTRAWProcessingParameterListElement_Label
	KVTRAWProcessingParameterListElement_Label string
	// KVTRAWProcessingParameterListElement_LabelRef is the borrowed native CFStringRef for [KVTRAWProcessingParameterListElement_Label].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTRAWProcessingParameterListElement_LabelRef corefoundation.CFStringRef
	// KVTRAWProcessingParameterListElement_ListElementID is the value corresponding to this key is a number indicating the index of a list element parameter in a list in the processing parameters dictionary.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTRAWProcessingParameterListElement_ListElementID
	KVTRAWProcessingParameterListElement_ListElementID string
	// KVTRAWProcessingParameterListElement_ListElementIDRef is the borrowed native CFStringRef for [KVTRAWProcessingParameterListElement_ListElementID].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTRAWProcessingParameterListElement_ListElementIDRef corefoundation.CFStringRef
	// KVTRAWProcessingParameterValueType_Boolean is the value corresponding to this key is a string that indicates a Boolean parameter type.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTRAWProcessingParameterValueType_Boolean
	KVTRAWProcessingParameterValueType_Boolean string
	// KVTRAWProcessingParameterValueType_BooleanRef is the borrowed native CFStringRef for [KVTRAWProcessingParameterValueType_Boolean].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTRAWProcessingParameterValueType_BooleanRef corefoundation.CFStringRef
	// KVTRAWProcessingParameterValueType_Float is the value corresponding to this key is a string that indicates a floating-point parameter type.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTRAWProcessingParameterValueType_Float
	KVTRAWProcessingParameterValueType_Float string
	// KVTRAWProcessingParameterValueType_FloatRef is the borrowed native CFStringRef for [KVTRAWProcessingParameterValueType_Float].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTRAWProcessingParameterValueType_FloatRef corefoundation.CFStringRef
	// KVTRAWProcessingParameterValueType_Integer is the value corresponding to this key is a string that indicates an integer parameter type.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTRAWProcessingParameterValueType_Integer
	KVTRAWProcessingParameterValueType_Integer string
	// KVTRAWProcessingParameterValueType_IntegerRef is the borrowed native CFStringRef for [KVTRAWProcessingParameterValueType_Integer].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTRAWProcessingParameterValueType_IntegerRef corefoundation.CFStringRef
	// KVTRAWProcessingParameterValueType_List is the value corresponding to this key is a string that indicates a list parameter type.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTRAWProcessingParameterValueType_List
	KVTRAWProcessingParameterValueType_List string
	// KVTRAWProcessingParameterValueType_ListRef is the borrowed native CFStringRef for [KVTRAWProcessingParameterValueType_List].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTRAWProcessingParameterValueType_ListRef corefoundation.CFStringRef
	// KVTRAWProcessingParameterValueType_SubGroup is the value corresponding to this key is a string that indicates a subgroup parameter type.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTRAWProcessingParameterValueType_SubGroup
	KVTRAWProcessingParameterValueType_SubGroup string
	// KVTRAWProcessingParameterValueType_SubGroupRef is the borrowed native CFStringRef for [KVTRAWProcessingParameterValueType_SubGroup].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTRAWProcessingParameterValueType_SubGroupRef corefoundation.CFStringRef
	// KVTRAWProcessingParameter_CameraValue is the value corresponding to this key is the “As Shot” value for this parameter as originally captured by the camera.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTRAWProcessingParameter_CameraValue
	KVTRAWProcessingParameter_CameraValue string
	// KVTRAWProcessingParameter_CameraValueRef is the borrowed native CFStringRef for [KVTRAWProcessingParameter_CameraValue].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTRAWProcessingParameter_CameraValueRef corefoundation.CFStringRef
	// KVTRAWProcessingParameter_CurrentValue is the value corresponding to this key is the currently configured value for this parameter.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTRAWProcessingParameter_CurrentValue
	KVTRAWProcessingParameter_CurrentValue string
	// KVTRAWProcessingParameter_CurrentValueRef is the borrowed native CFStringRef for [KVTRAWProcessingParameter_CurrentValue].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTRAWProcessingParameter_CurrentValueRef corefoundation.CFStringRef
	// KVTRAWProcessingParameter_Description is the value corresponding to this key is a localized string with a description of the parameter suitable for display in a tooltip or other descriptive UI.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTRAWProcessingParameter_Description
	KVTRAWProcessingParameter_Description string
	// KVTRAWProcessingParameter_DescriptionRef is the borrowed native CFStringRef for [KVTRAWProcessingParameter_Description].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTRAWProcessingParameter_DescriptionRef corefoundation.CFStringRef
	// KVTRAWProcessingParameter_Enabled is the value corresponding to this key is Boolean indicating whether the parameter is enabled and can be modified.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTRAWProcessingParameter_Enabled
	KVTRAWProcessingParameter_Enabled string
	// KVTRAWProcessingParameter_EnabledRef is the borrowed native CFStringRef for [KVTRAWProcessingParameter_Enabled].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTRAWProcessingParameter_EnabledRef corefoundation.CFStringRef
	// KVTRAWProcessingParameter_InitialValue is the value corresponding to this key is the initial value for this parameter as defined by the container and metadata provided at creation time.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTRAWProcessingParameter_InitialValue
	KVTRAWProcessingParameter_InitialValue string
	// KVTRAWProcessingParameter_InitialValueRef is the borrowed native CFStringRef for [KVTRAWProcessingParameter_InitialValue].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTRAWProcessingParameter_InitialValueRef corefoundation.CFStringRef
	// KVTRAWProcessingParameter_Key is the value corresponding to this key must match the identifier for one of the permitted processing parameters.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTRAWProcessingParameter_Key
	KVTRAWProcessingParameter_Key string
	// KVTRAWProcessingParameter_KeyRef is the borrowed native CFStringRef for [KVTRAWProcessingParameter_Key].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTRAWProcessingParameter_KeyRef corefoundation.CFStringRef
	// KVTRAWProcessingParameter_ListArray is the value corresponding to this key is an array of dictionaries describing each element in the list.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTRAWProcessingParameter_ListArray
	KVTRAWProcessingParameter_ListArray string
	// KVTRAWProcessingParameter_ListArrayRef is the borrowed native CFStringRef for [KVTRAWProcessingParameter_ListArray].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTRAWProcessingParameter_ListArrayRef corefoundation.CFStringRef
	// KVTRAWProcessingParameter_MaximumValue is the value corresponding to this key is the maximum value allowed for this parameter.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTRAWProcessingParameter_MaximumValue
	KVTRAWProcessingParameter_MaximumValue string
	// KVTRAWProcessingParameter_MaximumValueRef is the borrowed native CFStringRef for [KVTRAWProcessingParameter_MaximumValue].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTRAWProcessingParameter_MaximumValueRef corefoundation.CFStringRef
	// KVTRAWProcessingParameter_MinimumValue is the value corresponding to this key is the minimum value allowed for this parameter.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTRAWProcessingParameter_MinimumValue
	KVTRAWProcessingParameter_MinimumValue string
	// KVTRAWProcessingParameter_MinimumValueRef is the borrowed native CFStringRef for [KVTRAWProcessingParameter_MinimumValue].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTRAWProcessingParameter_MinimumValueRef corefoundation.CFStringRef
	// KVTRAWProcessingParameter_Name is the value corresponding to this key is a localized string which can be displayed in UI representing this parameter.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTRAWProcessingParameter_Name
	KVTRAWProcessingParameter_Name string
	// KVTRAWProcessingParameter_NameRef is the borrowed native CFStringRef for [KVTRAWProcessingParameter_Name].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTRAWProcessingParameter_NameRef corefoundation.CFStringRef
	// KVTRAWProcessingParameter_NeutralValue is the value corresponding to this key is a neutral setting for the processor.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTRAWProcessingParameter_NeutralValue
	KVTRAWProcessingParameter_NeutralValue string
	// KVTRAWProcessingParameter_NeutralValueRef is the borrowed native CFStringRef for [KVTRAWProcessingParameter_NeutralValue].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTRAWProcessingParameter_NeutralValueRef corefoundation.CFStringRef
	// KVTRAWProcessingParameter_SubGroup is the value corresponding to this key is an array of dictionaries representing the individual sub-parameters in this group.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTRAWProcessingParameter_SubGroup
	KVTRAWProcessingParameter_SubGroup string
	// KVTRAWProcessingParameter_SubGroupRef is the borrowed native CFStringRef for [KVTRAWProcessingParameter_SubGroup].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTRAWProcessingParameter_SubGroupRef corefoundation.CFStringRef
	// KVTRAWProcessingParameter_ValueType is the value corresponding to this key is the type of the parameter.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTRAWProcessingParameter_ValueType
	KVTRAWProcessingParameter_ValueType string
	// KVTRAWProcessingParameter_ValueTypeRef is the borrowed native CFStringRef for [KVTRAWProcessingParameter_ValueType].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTRAWProcessingParameter_ValueTypeRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTRAWProcessingPropertyKey_MetadataForSidecarFile
	KVTRAWProcessingPropertyKey_MetadataForSidecarFile string
	// KVTRAWProcessingPropertyKey_MetadataForSidecarFileRef is the borrowed native CFStringRef for [KVTRAWProcessingPropertyKey_MetadataForSidecarFile].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTRAWProcessingPropertyKey_MetadataForSidecarFileRef corefoundation.CFStringRef
	// KVTRAWProcessingPropertyKey_MetalDeviceRegistryID is this property requests that the Metal device corresponding to the specified registryID be used for any Metal related processing.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTRAWProcessingPropertyKey_MetalDeviceRegistryID
	KVTRAWProcessingPropertyKey_MetalDeviceRegistryID string
	// KVTRAWProcessingPropertyKey_MetalDeviceRegistryIDRef is the borrowed native CFStringRef for [KVTRAWProcessingPropertyKey_MetalDeviceRegistryID].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTRAWProcessingPropertyKey_MetalDeviceRegistryIDRef corefoundation.CFStringRef
	// KVTRAWProcessingPropertyKey_OutputColorAttachments is the color-related image buffer keys and values that will be attachments to the returned pixel buffers.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTRAWProcessingPropertyKey_OutputColorAttachments
	KVTRAWProcessingPropertyKey_OutputColorAttachments string
	// KVTRAWProcessingPropertyKey_OutputColorAttachmentsRef is the borrowed native CFStringRef for [KVTRAWProcessingPropertyKey_OutputColorAttachments].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTRAWProcessingPropertyKey_OutputColorAttachmentsRef corefoundation.CFStringRef
	// KVTRotation_0 is a constant that indicates a rotation of 0 degrees.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTRotation_0
	KVTRotation_0 string
	// KVTRotation_0Ref is the borrowed native CFStringRef for [KVTRotation_0].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTRotation_0Ref corefoundation.CFStringRef
	// KVTRotation_180 is a constant that indicates a rotation of 180 degrees.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTRotation_180
	KVTRotation_180 string
	// KVTRotation_180Ref is the borrowed native CFStringRef for [KVTRotation_180].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTRotation_180Ref corefoundation.CFStringRef
	// KVTRotation_CCW90 is a constant that indicates a counterclockwise rotation of 90 degrees.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTRotation_CCW90
	KVTRotation_CCW90 string
	// KVTRotation_CCW90Ref is the borrowed native CFStringRef for [KVTRotation_CCW90].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTRotation_CCW90Ref corefoundation.CFStringRef
	// KVTRotation_CW90 is a constant that indicates a clockwise rotation of 90 degrees.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTRotation_CW90
	KVTRotation_CW90 string
	// KVTRotation_CW90Ref is the borrowed native CFStringRef for [KVTRotation_CW90].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTRotation_CW90Ref corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTSampleAttachmentKey_QualityMetrics
	KVTSampleAttachmentKey_QualityMetrics string
	// KVTSampleAttachmentKey_QualityMetricsRef is the borrowed native CFStringRef for [KVTSampleAttachmentKey_QualityMetrics].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTSampleAttachmentKey_QualityMetricsRef corefoundation.CFStringRef
	// KVTSampleAttachmentKey_RequireLTRAcknowledgementToken is a number value that contains a unique token for this Long Term Reference (LTR).
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTSampleAttachmentKey_RequireLTRAcknowledgementToken
	KVTSampleAttachmentKey_RequireLTRAcknowledgementToken string
	// KVTSampleAttachmentKey_RequireLTRAcknowledgementTokenRef is the borrowed native CFStringRef for [KVTSampleAttachmentKey_RequireLTRAcknowledgementToken].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTSampleAttachmentKey_RequireLTRAcknowledgementTokenRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTSampleAttachmentQualityMetricsKey_ChromaBlueMeanSquaredError
	KVTSampleAttachmentQualityMetricsKey_ChromaBlueMeanSquaredError string
	// KVTSampleAttachmentQualityMetricsKey_ChromaBlueMeanSquaredErrorRef is the borrowed native CFStringRef for [KVTSampleAttachmentQualityMetricsKey_ChromaBlueMeanSquaredError].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTSampleAttachmentQualityMetricsKey_ChromaBlueMeanSquaredErrorRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTSampleAttachmentQualityMetricsKey_ChromaRedMeanSquaredError
	KVTSampleAttachmentQualityMetricsKey_ChromaRedMeanSquaredError string
	// KVTSampleAttachmentQualityMetricsKey_ChromaRedMeanSquaredErrorRef is the borrowed native CFStringRef for [KVTSampleAttachmentQualityMetricsKey_ChromaRedMeanSquaredError].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTSampleAttachmentQualityMetricsKey_ChromaRedMeanSquaredErrorRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTSampleAttachmentQualityMetricsKey_LumaMeanSquaredError
	KVTSampleAttachmentQualityMetricsKey_LumaMeanSquaredError string
	// KVTSampleAttachmentQualityMetricsKey_LumaMeanSquaredErrorRef is the borrowed native CFStringRef for [KVTSampleAttachmentQualityMetricsKey_LumaMeanSquaredError].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTSampleAttachmentQualityMetricsKey_LumaMeanSquaredErrorRef corefoundation.CFStringRef
	// KVTScalingMode_CropSourceToCleanAperture is the source image buffer’s clean aperture is scaled to the destination clean aperture.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTScalingMode_CropSourceToCleanAperture
	KVTScalingMode_CropSourceToCleanAperture string
	// KVTScalingMode_CropSourceToCleanApertureRef is the borrowed native CFStringRef for [KVTScalingMode_CropSourceToCleanAperture].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTScalingMode_CropSourceToCleanApertureRef corefoundation.CFStringRef
	// KVTScalingMode_Letterbox is the source image buffer’s clean aperture is scaled to a rectangle fitted inside the destination clean aperture that preserves the source picture aspect ratio.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTScalingMode_Letterbox
	KVTScalingMode_Letterbox string
	// KVTScalingMode_LetterboxRef is the borrowed native CFStringRef for [KVTScalingMode_Letterbox].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTScalingMode_LetterboxRef corefoundation.CFStringRef
	// KVTScalingMode_Normal is the full width and height of the source image buffer is stretched to the full width and height of the destination image buffer.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTScalingMode_Normal
	KVTScalingMode_Normal string
	// KVTScalingMode_NormalRef is the borrowed native CFStringRef for [KVTScalingMode_Normal].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTScalingMode_NormalRef corefoundation.CFStringRef
	// KVTScalingMode_Trim is the source image buffer’s clean aperture is scaled to a rectangle that completely fills the destination clean aperture and preserves the source picture aspect ratio.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTScalingMode_Trim
	KVTScalingMode_Trim string
	// KVTScalingMode_TrimRef is the borrowed native CFStringRef for [KVTScalingMode_Trim].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTScalingMode_TrimRef corefoundation.CFStringRef
	// KVTVideoDecoderSpecification_EnableHardwareAcceleratedVideoDecoder is a Boolean value indicating whether VideoToolbox uses a hardware-accelerated video decoder, if available.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTVideoDecoderSpecification_EnableHardwareAcceleratedVideoDecoder
	KVTVideoDecoderSpecification_EnableHardwareAcceleratedVideoDecoder string
	// KVTVideoDecoderSpecification_EnableHardwareAcceleratedVideoDecoderRef is the borrowed native CFStringRef for [KVTVideoDecoderSpecification_EnableHardwareAcceleratedVideoDecoder].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTVideoDecoderSpecification_EnableHardwareAcceleratedVideoDecoderRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTVideoDecoderSpecification_PreferredDecoderGPURegistryID
	KVTVideoDecoderSpecification_PreferredDecoderGPURegistryID string
	// KVTVideoDecoderSpecification_PreferredDecoderGPURegistryIDRef is the borrowed native CFStringRef for [KVTVideoDecoderSpecification_PreferredDecoderGPURegistryID].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTVideoDecoderSpecification_PreferredDecoderGPURegistryIDRef corefoundation.CFStringRef
	// KVTVideoDecoderSpecification_RequireHardwareAcceleratedVideoDecoder is a Boolean value indicating whether to require hardware-accelerated decoding.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTVideoDecoderSpecification_RequireHardwareAcceleratedVideoDecoder
	KVTVideoDecoderSpecification_RequireHardwareAcceleratedVideoDecoder string
	// KVTVideoDecoderSpecification_RequireHardwareAcceleratedVideoDecoderRef is the borrowed native CFStringRef for [KVTVideoDecoderSpecification_RequireHardwareAcceleratedVideoDecoder].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTVideoDecoderSpecification_RequireHardwareAcceleratedVideoDecoderRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTVideoDecoderSpecification_RequiredDecoderGPURegistryID
	KVTVideoDecoderSpecification_RequiredDecoderGPURegistryID string
	// KVTVideoDecoderSpecification_RequiredDecoderGPURegistryIDRef is the borrowed native CFStringRef for [KVTVideoDecoderSpecification_RequiredDecoderGPURegistryID].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTVideoDecoderSpecification_RequiredDecoderGPURegistryIDRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTVideoEncoderListOption_IncludeStandardDefinitionDVEncoders
	KVTVideoEncoderListOption_IncludeStandardDefinitionDVEncoders string
	// KVTVideoEncoderListOption_IncludeStandardDefinitionDVEncodersRef is the borrowed native CFStringRef for [KVTVideoEncoderListOption_IncludeStandardDefinitionDVEncoders].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTVideoEncoderListOption_IncludeStandardDefinitionDVEncodersRef corefoundation.CFStringRef
	// KVTVideoEncoderList_CodecName is the encoder’s codec name key.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTVideoEncoderList_CodecName
	KVTVideoEncoderList_CodecName string
	// KVTVideoEncoderList_CodecNameRef is the borrowed native CFStringRef for [KVTVideoEncoderList_CodecName].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTVideoEncoderList_CodecNameRef corefoundation.CFStringRef
	// KVTVideoEncoderList_CodecType is the encoder’s codec type key.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTVideoEncoderList_CodecType
	KVTVideoEncoderList_CodecType string
	// KVTVideoEncoderList_CodecTypeRef is the borrowed native CFStringRef for [KVTVideoEncoderList_CodecType].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTVideoEncoderList_CodecTypeRef corefoundation.CFStringRef
	// KVTVideoEncoderList_DisplayName is the encoder’s display name key.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTVideoEncoderList_DisplayName
	KVTVideoEncoderList_DisplayName string
	// KVTVideoEncoderList_DisplayNameRef is the borrowed native CFStringRef for [KVTVideoEncoderList_DisplayName].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTVideoEncoderList_DisplayNameRef corefoundation.CFStringRef
	// KVTVideoEncoderList_EncoderID is a key that identifies the encoder ID.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTVideoEncoderList_EncoderID
	KVTVideoEncoderList_EncoderID string
	// KVTVideoEncoderList_EncoderIDRef is the borrowed native CFStringRef for [KVTVideoEncoderList_EncoderID].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTVideoEncoderList_EncoderIDRef corefoundation.CFStringRef
	// KVTVideoEncoderList_EncoderName is a key for the encoder’s name.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTVideoEncoderList_EncoderName
	KVTVideoEncoderList_EncoderName string
	// KVTVideoEncoderList_EncoderNameRef is the borrowed native CFStringRef for [KVTVideoEncoderList_EncoderName].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTVideoEncoderList_EncoderNameRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTVideoEncoderList_GPURegistryID
	KVTVideoEncoderList_GPURegistryID string
	// KVTVideoEncoderList_GPURegistryIDRef is the borrowed native CFStringRef for [KVTVideoEncoderList_GPURegistryID].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTVideoEncoderList_GPURegistryIDRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTVideoEncoderList_InstanceLimit
	KVTVideoEncoderList_InstanceLimit string
	// KVTVideoEncoderList_InstanceLimitRef is the borrowed native CFStringRef for [KVTVideoEncoderList_InstanceLimit].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTVideoEncoderList_InstanceLimitRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTVideoEncoderList_IsHardwareAccelerated
	KVTVideoEncoderList_IsHardwareAccelerated string
	// KVTVideoEncoderList_IsHardwareAcceleratedRef is the borrowed native CFStringRef for [KVTVideoEncoderList_IsHardwareAccelerated].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTVideoEncoderList_IsHardwareAcceleratedRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTVideoEncoderList_PerformanceRating
	KVTVideoEncoderList_PerformanceRating string
	// KVTVideoEncoderList_PerformanceRatingRef is the borrowed native CFStringRef for [KVTVideoEncoderList_PerformanceRating].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTVideoEncoderList_PerformanceRatingRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTVideoEncoderList_QualityRating
	KVTVideoEncoderList_QualityRating string
	// KVTVideoEncoderList_QualityRatingRef is the borrowed native CFStringRef for [KVTVideoEncoderList_QualityRating].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTVideoEncoderList_QualityRatingRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTVideoEncoderList_SupportedSelectionProperties
	KVTVideoEncoderList_SupportedSelectionProperties string
	// KVTVideoEncoderList_SupportedSelectionPropertiesRef is the borrowed native CFStringRef for [KVTVideoEncoderList_SupportedSelectionProperties].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTVideoEncoderList_SupportedSelectionPropertiesRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTVideoEncoderList_SupportsFrameReordering
	KVTVideoEncoderList_SupportsFrameReordering string
	// KVTVideoEncoderList_SupportsFrameReorderingRef is the borrowed native CFStringRef for [KVTVideoEncoderList_SupportsFrameReordering].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTVideoEncoderList_SupportsFrameReorderingRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTVideoEncoderList_SupportsMultiPass
	KVTVideoEncoderList_SupportsMultiPass string
	// KVTVideoEncoderList_SupportsMultiPassRef is the borrowed native CFStringRef for [KVTVideoEncoderList_SupportsMultiPass].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTVideoEncoderList_SupportsMultiPassRef corefoundation.CFStringRef
	// KVTVideoEncoderSpecification_EnableHardwareAcceleratedVideoEncoder is a Boolean value indicating whether hardware-accelerated video encoding is allowed, if available.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTVideoEncoderSpecification_EnableHardwareAcceleratedVideoEncoder
	KVTVideoEncoderSpecification_EnableHardwareAcceleratedVideoEncoder string
	// KVTVideoEncoderSpecification_EnableHardwareAcceleratedVideoEncoderRef is the borrowed native CFStringRef for [KVTVideoEncoderSpecification_EnableHardwareAcceleratedVideoEncoder].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTVideoEncoderSpecification_EnableHardwareAcceleratedVideoEncoderRef corefoundation.CFStringRef
	// KVTVideoEncoderSpecification_EnableLowLatencyRateControl is specifies to select an encoder that supports low-latency operation and enables low-latency mode.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTVideoEncoderSpecification_EnableLowLatencyRateControl
	KVTVideoEncoderSpecification_EnableLowLatencyRateControl string
	// KVTVideoEncoderSpecification_EnableLowLatencyRateControlRef is the borrowed native CFStringRef for [KVTVideoEncoderSpecification_EnableLowLatencyRateControl].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTVideoEncoderSpecification_EnableLowLatencyRateControlRef corefoundation.CFStringRef
	// KVTVideoEncoderSpecification_EncoderID is a key that indicates a particular video encoder to use.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTVideoEncoderSpecification_EncoderID
	KVTVideoEncoderSpecification_EncoderID string
	// KVTVideoEncoderSpecification_EncoderIDRef is the borrowed native CFStringRef for [KVTVideoEncoderSpecification_EncoderID].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTVideoEncoderSpecification_EncoderIDRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTVideoEncoderSpecification_PreferredEncoderGPURegistryID
	KVTVideoEncoderSpecification_PreferredEncoderGPURegistryID string
	// KVTVideoEncoderSpecification_PreferredEncoderGPURegistryIDRef is the borrowed native CFStringRef for [KVTVideoEncoderSpecification_PreferredEncoderGPURegistryID].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTVideoEncoderSpecification_PreferredEncoderGPURegistryIDRef corefoundation.CFStringRef
	// KVTVideoEncoderSpecification_RequireHardwareAcceleratedVideoEncoder is a Boolean value indicating whether hardware-accelerated encoding is required.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTVideoEncoderSpecification_RequireHardwareAcceleratedVideoEncoder
	KVTVideoEncoderSpecification_RequireHardwareAcceleratedVideoEncoder string
	// KVTVideoEncoderSpecification_RequireHardwareAcceleratedVideoEncoderRef is the borrowed native CFStringRef for [KVTVideoEncoderSpecification_RequireHardwareAcceleratedVideoEncoder].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTVideoEncoderSpecification_RequireHardwareAcceleratedVideoEncoderRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTVideoEncoderSpecification_RequiredEncoderGPURegistryID
	KVTVideoEncoderSpecification_RequiredEncoderGPURegistryID string
	// KVTVideoEncoderSpecification_RequiredEncoderGPURegistryIDRef is the borrowed native CFStringRef for [KVTVideoEncoderSpecification_RequiredEncoderGPURegistryID].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTVideoEncoderSpecification_RequiredEncoderGPURegistryIDRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTViewPackingKind_OverUnder
	KVTViewPackingKind_OverUnder string
	// KVTViewPackingKind_OverUnderRef is the borrowed native CFStringRef for [KVTViewPackingKind_OverUnder].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTViewPackingKind_OverUnderRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTViewPackingKind_SideBySide
	KVTViewPackingKind_SideBySide string
	// KVTViewPackingKind_SideBySideRef is the borrowed native CFStringRef for [KVTViewPackingKind_SideBySide].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KVTViewPackingKind_SideBySideRef corefoundation.CFStringRef
)

var (
	// KVTExtensionProperties_CodecNameKey is a dictionary key for the user readable name string of the codec.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTExtensionProperties_CodecNameKey
	KVTExtensionProperties_CodecNameKey VTExtensionPropertiesKey
	// KVTExtensionProperties_ContainingBundleNameKey is a dictionary key for the extension host application localized name.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/VTExtensionPropertiesKey/containingBundleName
	KVTExtensionProperties_ContainingBundleNameKey VTExtensionPropertiesKey
	// KVTExtensionProperties_ContainingBundleURLKey is a dictionary key for the URL of the extension host application.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/VTExtensionPropertiesKey/containingBundleURL
	KVTExtensionProperties_ContainingBundleURLKey VTExtensionPropertiesKey
	// KVTExtensionProperties_ExtensionIdentifierKey is a dictionary key for the video decoder extension identifier.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/VTExtensionPropertiesKey/extensionIdentifier
	KVTExtensionProperties_ExtensionIdentifierKey VTExtensionPropertiesKey
	// KVTExtensionProperties_ExtensionNameKey is a dictionary key for the localized extension name.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/VTExtensionPropertiesKey/extensionName
	KVTExtensionProperties_ExtensionNameKey VTExtensionPropertiesKey
	// KVTExtensionProperties_ExtensionURLKey is a dictionary key for the URL of the extension.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/VTExtensionPropertiesKey/extensionURL
	KVTExtensionProperties_ExtensionURLKey VTExtensionPropertiesKey
)

var (
	// KVTHDRPerFrameMetadataGenerationHDRFormatType_DolbyVision is specifies that DolbyVision data should be generated and attached for each pixel buffer.
	//
	// See: https://developer.apple.com/documentation/VideoToolbox/kVTHDRPerFrameMetadataGenerationHDRFormatType_DolbyVision
	KVTHDRPerFrameMetadataGenerationHDRFormatType_DolbyVision VTHDRPerFrameMetadataGenerationHDRFormatType
)

func init() {
	if frameworkHandle == 0 {
		return
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VTFrameProcessorErrorDomain"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				VTFrameProcessorErrorDomain = foundation.NSErrorDomain(objc.GoString(cstr))
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTAlphaChannelMode_PremultipliedAlpha"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTAlphaChannelMode_PremultipliedAlphaRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTAlphaChannelMode_PremultipliedAlpha = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTAlphaChannelMode_StraightAlpha"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTAlphaChannelMode_StraightAlphaRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTAlphaChannelMode_StraightAlpha = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTCameraCalibrationExtrinsicOriginSource_StereoCameraSystemBaseline"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTCameraCalibrationExtrinsicOriginSource_StereoCameraSystemBaselineRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTCameraCalibrationExtrinsicOriginSource_StereoCameraSystemBaseline = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTCameraCalibrationLensAlgorithmKind_ParametricLens"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTCameraCalibrationLensAlgorithmKind_ParametricLensRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTCameraCalibrationLensAlgorithmKind_ParametricLens = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTCameraCalibrationLensDomain_Color"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTCameraCalibrationLensDomain_ColorRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTCameraCalibrationLensDomain_Color = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTCameraCalibrationLensRole_Left"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTCameraCalibrationLensRole_LeftRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTCameraCalibrationLensRole_Left = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTCameraCalibrationLensRole_Mono"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTCameraCalibrationLensRole_MonoRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTCameraCalibrationLensRole_Mono = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTCameraCalibrationLensRole_Right"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTCameraCalibrationLensRole_RightRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTCameraCalibrationLensRole_Right = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTCompressionPreset_Balanced"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTCompressionPreset_BalancedRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTCompressionPreset_Balanced = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTCompressionPreset_ConsistentQuality"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTCompressionPreset_ConsistentQualityRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTCompressionPreset_ConsistentQuality = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTCompressionPreset_HighQuality"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTCompressionPreset_HighQualityRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTCompressionPreset_HighQuality = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTCompressionPreset_HighSpeed"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTCompressionPreset_HighSpeedRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTCompressionPreset_HighSpeed = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTCompressionPreset_VideoConferencing"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTCompressionPreset_VideoConferencingRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTCompressionPreset_VideoConferencing = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTCompressionPropertyCameraCalibrationKey_ExtrinsicOrientationQuaternion"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTCompressionPropertyCameraCalibrationKey_ExtrinsicOrientationQuaternionRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTCompressionPropertyCameraCalibrationKey_ExtrinsicOrientationQuaternion = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTCompressionPropertyCameraCalibrationKey_ExtrinsicOriginSource"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTCompressionPropertyCameraCalibrationKey_ExtrinsicOriginSourceRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTCompressionPropertyCameraCalibrationKey_ExtrinsicOriginSource = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTCompressionPropertyCameraCalibrationKey_IntrinsicMatrix"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTCompressionPropertyCameraCalibrationKey_IntrinsicMatrixRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTCompressionPropertyCameraCalibrationKey_IntrinsicMatrix = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTCompressionPropertyCameraCalibrationKey_IntrinsicMatrixProjectionOffset"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTCompressionPropertyCameraCalibrationKey_IntrinsicMatrixProjectionOffsetRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTCompressionPropertyCameraCalibrationKey_IntrinsicMatrixProjectionOffset = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTCompressionPropertyCameraCalibrationKey_IntrinsicMatrixReferenceDimensions"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTCompressionPropertyCameraCalibrationKey_IntrinsicMatrixReferenceDimensionsRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTCompressionPropertyCameraCalibrationKey_IntrinsicMatrixReferenceDimensions = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTCompressionPropertyCameraCalibrationKey_LensAlgorithmKind"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTCompressionPropertyCameraCalibrationKey_LensAlgorithmKindRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTCompressionPropertyCameraCalibrationKey_LensAlgorithmKind = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTCompressionPropertyCameraCalibrationKey_LensDistortions"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTCompressionPropertyCameraCalibrationKey_LensDistortionsRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTCompressionPropertyCameraCalibrationKey_LensDistortions = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTCompressionPropertyCameraCalibrationKey_LensDomain"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTCompressionPropertyCameraCalibrationKey_LensDomainRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTCompressionPropertyCameraCalibrationKey_LensDomain = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTCompressionPropertyCameraCalibrationKey_LensFrameAdjustmentsPolynomialX"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTCompressionPropertyCameraCalibrationKey_LensFrameAdjustmentsPolynomialXRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTCompressionPropertyCameraCalibrationKey_LensFrameAdjustmentsPolynomialX = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTCompressionPropertyCameraCalibrationKey_LensFrameAdjustmentsPolynomialY"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTCompressionPropertyCameraCalibrationKey_LensFrameAdjustmentsPolynomialYRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTCompressionPropertyCameraCalibrationKey_LensFrameAdjustmentsPolynomialY = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTCompressionPropertyCameraCalibrationKey_LensIdentifier"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTCompressionPropertyCameraCalibrationKey_LensIdentifierRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTCompressionPropertyCameraCalibrationKey_LensIdentifier = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTCompressionPropertyCameraCalibrationKey_LensRole"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTCompressionPropertyCameraCalibrationKey_LensRoleRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTCompressionPropertyCameraCalibrationKey_LensRole = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTCompressionPropertyCameraCalibrationKey_RadialAngleLimit"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTCompressionPropertyCameraCalibrationKey_RadialAngleLimitRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTCompressionPropertyCameraCalibrationKey_RadialAngleLimit = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTCompressionPropertyKey_AllowFrameReordering"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTCompressionPropertyKey_AllowFrameReorderingRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTCompressionPropertyKey_AllowFrameReordering = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTCompressionPropertyKey_AllowOpenGOP"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTCompressionPropertyKey_AllowOpenGOPRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTCompressionPropertyKey_AllowOpenGOP = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTCompressionPropertyKey_AllowTemporalCompression"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTCompressionPropertyKey_AllowTemporalCompressionRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTCompressionPropertyKey_AllowTemporalCompression = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTCompressionPropertyKey_AlphaChannelMode"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTCompressionPropertyKey_AlphaChannelModeRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTCompressionPropertyKey_AlphaChannelMode = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTCompressionPropertyKey_AspectRatio16x9"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTCompressionPropertyKey_AspectRatio16x9Ref = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTCompressionPropertyKey_AspectRatio16x9 = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTCompressionPropertyKey_AverageBitRate"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTCompressionPropertyKey_AverageBitRateRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTCompressionPropertyKey_AverageBitRate = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTCompressionPropertyKey_BaseLayerBitRateFraction"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTCompressionPropertyKey_BaseLayerBitRateFractionRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTCompressionPropertyKey_BaseLayerBitRateFraction = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTCompressionPropertyKey_BaseLayerFrameRate"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTCompressionPropertyKey_BaseLayerFrameRateRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTCompressionPropertyKey_BaseLayerFrameRate = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTCompressionPropertyKey_BaseLayerFrameRateFraction"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTCompressionPropertyKey_BaseLayerFrameRateFractionRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTCompressionPropertyKey_BaseLayerFrameRateFraction = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTCompressionPropertyKey_CalculateMeanSquaredError"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTCompressionPropertyKey_CalculateMeanSquaredErrorRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTCompressionPropertyKey_CalculateMeanSquaredError = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTCompressionPropertyKey_CameraCalibrationDataLensCollection"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTCompressionPropertyKey_CameraCalibrationDataLensCollectionRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTCompressionPropertyKey_CameraCalibrationDataLensCollection = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTCompressionPropertyKey_CleanAperture"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTCompressionPropertyKey_CleanApertureRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTCompressionPropertyKey_CleanAperture = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTCompressionPropertyKey_ColorPrimaries"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTCompressionPropertyKey_ColorPrimariesRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTCompressionPropertyKey_ColorPrimaries = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTCompressionPropertyKey_ConstantBitRate"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTCompressionPropertyKey_ConstantBitRateRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTCompressionPropertyKey_ConstantBitRate = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTCompressionPropertyKey_ConstantQualityFactor"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTCompressionPropertyKey_ConstantQualityFactorRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTCompressionPropertyKey_ConstantQualityFactor = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTCompressionPropertyKey_ContentLightLevelInfo"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTCompressionPropertyKey_ContentLightLevelInfoRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTCompressionPropertyKey_ContentLightLevelInfo = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTCompressionPropertyKey_DataRateLimits"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTCompressionPropertyKey_DataRateLimitsRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTCompressionPropertyKey_DataRateLimits = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTCompressionPropertyKey_Depth"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTCompressionPropertyKey_DepthRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTCompressionPropertyKey_Depth = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTCompressionPropertyKey_EnableLTR"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTCompressionPropertyKey_EnableLTRRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTCompressionPropertyKey_EnableLTR = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTCompressionPropertyKey_EncoderID"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTCompressionPropertyKey_EncoderIDRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTCompressionPropertyKey_EncoderID = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTCompressionPropertyKey_EstimatedAverageBytesPerFrame"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTCompressionPropertyKey_EstimatedAverageBytesPerFrameRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTCompressionPropertyKey_EstimatedAverageBytesPerFrame = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTCompressionPropertyKey_ExpectedDuration"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTCompressionPropertyKey_ExpectedDurationRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTCompressionPropertyKey_ExpectedDuration = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTCompressionPropertyKey_ExpectedFrameRate"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTCompressionPropertyKey_ExpectedFrameRateRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTCompressionPropertyKey_ExpectedFrameRate = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTCompressionPropertyKey_FieldCount"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTCompressionPropertyKey_FieldCountRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTCompressionPropertyKey_FieldCount = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTCompressionPropertyKey_FieldDetail"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTCompressionPropertyKey_FieldDetailRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTCompressionPropertyKey_FieldDetail = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTCompressionPropertyKey_GammaLevel"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTCompressionPropertyKey_GammaLevelRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTCompressionPropertyKey_GammaLevel = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTCompressionPropertyKey_H264EntropyMode"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTCompressionPropertyKey_H264EntropyModeRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTCompressionPropertyKey_H264EntropyMode = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTCompressionPropertyKey_HDRMetadataInsertionMode"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTCompressionPropertyKey_HDRMetadataInsertionModeRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTCompressionPropertyKey_HDRMetadataInsertionMode = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTCompressionPropertyKey_HasLeftStereoEyeView"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTCompressionPropertyKey_HasLeftStereoEyeViewRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTCompressionPropertyKey_HasLeftStereoEyeView = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTCompressionPropertyKey_HasRightStereoEyeView"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTCompressionPropertyKey_HasRightStereoEyeViewRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTCompressionPropertyKey_HasRightStereoEyeView = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTCompressionPropertyKey_HeroEye"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTCompressionPropertyKey_HeroEyeRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTCompressionPropertyKey_HeroEye = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTCompressionPropertyKey_HorizontalDisparityAdjustment"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTCompressionPropertyKey_HorizontalDisparityAdjustmentRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTCompressionPropertyKey_HorizontalDisparityAdjustment = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTCompressionPropertyKey_HorizontalFieldOfView"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTCompressionPropertyKey_HorizontalFieldOfViewRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTCompressionPropertyKey_HorizontalFieldOfView = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTCompressionPropertyKey_ICCProfile"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTCompressionPropertyKey_ICCProfileRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTCompressionPropertyKey_ICCProfile = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTCompressionPropertyKey_LogTransferFunction"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTCompressionPropertyKey_LogTransferFunctionRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTCompressionPropertyKey_LogTransferFunction = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTCompressionPropertyKey_MVHEVCLeftAndRightViewIDs"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTCompressionPropertyKey_MVHEVCLeftAndRightViewIDsRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTCompressionPropertyKey_MVHEVCLeftAndRightViewIDs = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTCompressionPropertyKey_MVHEVCVideoLayerIDs"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTCompressionPropertyKey_MVHEVCVideoLayerIDsRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTCompressionPropertyKey_MVHEVCVideoLayerIDs = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTCompressionPropertyKey_MVHEVCViewIDs"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTCompressionPropertyKey_MVHEVCViewIDsRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTCompressionPropertyKey_MVHEVCViewIDs = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTCompressionPropertyKey_MasteringDisplayColorVolume"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTCompressionPropertyKey_MasteringDisplayColorVolumeRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTCompressionPropertyKey_MasteringDisplayColorVolume = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTCompressionPropertyKey_MaxAllowedFrameQP"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTCompressionPropertyKey_MaxAllowedFrameQPRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTCompressionPropertyKey_MaxAllowedFrameQP = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTCompressionPropertyKey_MaxFrameDelayCount"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTCompressionPropertyKey_MaxFrameDelayCountRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTCompressionPropertyKey_MaxFrameDelayCount = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTCompressionPropertyKey_MaxH264SliceBytes"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTCompressionPropertyKey_MaxH264SliceBytesRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTCompressionPropertyKey_MaxH264SliceBytes = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTCompressionPropertyKey_MaxKeyFrameInterval"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTCompressionPropertyKey_MaxKeyFrameIntervalRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTCompressionPropertyKey_MaxKeyFrameInterval = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTCompressionPropertyKey_MaxKeyFrameIntervalDuration"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTCompressionPropertyKey_MaxKeyFrameIntervalDurationRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTCompressionPropertyKey_MaxKeyFrameIntervalDuration = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTCompressionPropertyKey_MaximizePowerEfficiency"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTCompressionPropertyKey_MaximizePowerEfficiencyRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTCompressionPropertyKey_MaximizePowerEfficiency = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTCompressionPropertyKey_MaximumRealTimeFrameRate"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTCompressionPropertyKey_MaximumRealTimeFrameRateRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTCompressionPropertyKey_MaximumRealTimeFrameRate = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTCompressionPropertyKey_MinAllowedFrameQP"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTCompressionPropertyKey_MinAllowedFrameQPRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTCompressionPropertyKey_MinAllowedFrameQP = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTCompressionPropertyKey_MoreFramesAfterEnd"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTCompressionPropertyKey_MoreFramesAfterEndRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTCompressionPropertyKey_MoreFramesAfterEnd = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTCompressionPropertyKey_MoreFramesBeforeStart"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTCompressionPropertyKey_MoreFramesBeforeStartRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTCompressionPropertyKey_MoreFramesBeforeStart = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTCompressionPropertyKey_MultiPassStorage"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTCompressionPropertyKey_MultiPassStorageRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTCompressionPropertyKey_MultiPassStorage = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTCompressionPropertyKey_NumberOfPendingFrames"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTCompressionPropertyKey_NumberOfPendingFramesRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTCompressionPropertyKey_NumberOfPendingFrames = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTCompressionPropertyKey_OutputBitDepth"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTCompressionPropertyKey_OutputBitDepthRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTCompressionPropertyKey_OutputBitDepth = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTCompressionPropertyKey_PixelAspectRatio"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTCompressionPropertyKey_PixelAspectRatioRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTCompressionPropertyKey_PixelAspectRatio = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTCompressionPropertyKey_PixelBufferPoolIsShared"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTCompressionPropertyKey_PixelBufferPoolIsSharedRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTCompressionPropertyKey_PixelBufferPoolIsShared = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTCompressionPropertyKey_PixelTransferProperties"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTCompressionPropertyKey_PixelTransferPropertiesRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTCompressionPropertyKey_PixelTransferProperties = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTCompressionPropertyKey_PreserveAlphaChannel"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTCompressionPropertyKey_PreserveAlphaChannelRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTCompressionPropertyKey_PreserveAlphaChannel = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTCompressionPropertyKey_PreserveDynamicHDRMetadata"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTCompressionPropertyKey_PreserveDynamicHDRMetadataRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTCompressionPropertyKey_PreserveDynamicHDRMetadata = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTCompressionPropertyKey_PrioritizeEncodingSpeedOverQuality"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTCompressionPropertyKey_PrioritizeEncodingSpeedOverQualityRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTCompressionPropertyKey_PrioritizeEncodingSpeedOverQuality = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTCompressionPropertyKey_ProfileLevel"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTCompressionPropertyKey_ProfileLevelRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTCompressionPropertyKey_ProfileLevel = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTCompressionPropertyKey_ProgressiveScan"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTCompressionPropertyKey_ProgressiveScanRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTCompressionPropertyKey_ProgressiveScan = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTCompressionPropertyKey_ProjectionKind"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTCompressionPropertyKey_ProjectionKindRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTCompressionPropertyKey_ProjectionKind = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTCompressionPropertyKey_Quality"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTCompressionPropertyKey_QualityRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTCompressionPropertyKey_Quality = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTCompressionPropertyKey_RealTime"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTCompressionPropertyKey_RealTimeRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTCompressionPropertyKey_RealTime = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTCompressionPropertyKey_RecommendedParallelizationLimit"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTCompressionPropertyKey_RecommendedParallelizationLimitRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTCompressionPropertyKey_RecommendedParallelizationLimit = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTCompressionPropertyKey_RecommendedParallelizedSubdivisionMinimumDuration"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTCompressionPropertyKey_RecommendedParallelizedSubdivisionMinimumDurationRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTCompressionPropertyKey_RecommendedParallelizedSubdivisionMinimumDuration = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTCompressionPropertyKey_RecommendedParallelizedSubdivisionMinimumFrameCount"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTCompressionPropertyKey_RecommendedParallelizedSubdivisionMinimumFrameCountRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTCompressionPropertyKey_RecommendedParallelizedSubdivisionMinimumFrameCount = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTCompressionPropertyKey_ReferenceBufferCount"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTCompressionPropertyKey_ReferenceBufferCountRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTCompressionPropertyKey_ReferenceBufferCount = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTCompressionPropertyKey_SourceFrameCount"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTCompressionPropertyKey_SourceFrameCountRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTCompressionPropertyKey_SourceFrameCount = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTCompressionPropertyKey_SpatialAdaptiveQPLevel"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTCompressionPropertyKey_SpatialAdaptiveQPLevelRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTCompressionPropertyKey_SpatialAdaptiveQPLevel = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTCompressionPropertyKey_StereoCameraBaseline"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTCompressionPropertyKey_StereoCameraBaselineRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTCompressionPropertyKey_StereoCameraBaseline = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTCompressionPropertyKey_SuggestedLookAheadFrameCount"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTCompressionPropertyKey_SuggestedLookAheadFrameCountRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTCompressionPropertyKey_SuggestedLookAheadFrameCount = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTCompressionPropertyKey_SupportedPresetDictionaries"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTCompressionPropertyKey_SupportedPresetDictionariesRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTCompressionPropertyKey_SupportedPresetDictionaries = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTCompressionPropertyKey_SupportsBaseFrameQP"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTCompressionPropertyKey_SupportsBaseFrameQPRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTCompressionPropertyKey_SupportsBaseFrameQP = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTCompressionPropertyKey_TargetQualityForAlpha"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTCompressionPropertyKey_TargetQualityForAlphaRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTCompressionPropertyKey_TargetQualityForAlpha = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTCompressionPropertyKey_TransferFunction"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTCompressionPropertyKey_TransferFunctionRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTCompressionPropertyKey_TransferFunction = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTCompressionPropertyKey_UsingGPURegistryID"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTCompressionPropertyKey_UsingGPURegistryIDRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTCompressionPropertyKey_UsingGPURegistryID = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTCompressionPropertyKey_UsingHardwareAcceleratedVideoEncoder"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTCompressionPropertyKey_UsingHardwareAcceleratedVideoEncoderRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTCompressionPropertyKey_UsingHardwareAcceleratedVideoEncoder = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTCompressionPropertyKey_VBVBufferDuration"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTCompressionPropertyKey_VBVBufferDurationRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTCompressionPropertyKey_VBVBufferDuration = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTCompressionPropertyKey_VBVInitialDelayPercentage"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTCompressionPropertyKey_VBVInitialDelayPercentageRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTCompressionPropertyKey_VBVInitialDelayPercentage = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTCompressionPropertyKey_VBVMaxBitRate"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTCompressionPropertyKey_VBVMaxBitRateRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTCompressionPropertyKey_VBVMaxBitRate = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTCompressionPropertyKey_VariableBitRate"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTCompressionPropertyKey_VariableBitRateRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTCompressionPropertyKey_VariableBitRate = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTCompressionPropertyKey_VideoEncoderPixelBufferAttributes"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTCompressionPropertyKey_VideoEncoderPixelBufferAttributesRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTCompressionPropertyKey_VideoEncoderPixelBufferAttributes = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTCompressionPropertyKey_ViewPackingKind"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTCompressionPropertyKey_ViewPackingKindRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTCompressionPropertyKey_ViewPackingKind = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTCompressionPropertyKey_YCbCrMatrix"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTCompressionPropertyKey_YCbCrMatrixRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTCompressionPropertyKey_YCbCrMatrix = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTDecodeFrameOptionKey_ContentAnalyzerCropRectangle"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTDecodeFrameOptionKey_ContentAnalyzerCropRectangleRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTDecodeFrameOptionKey_ContentAnalyzerCropRectangle = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTDecodeFrameOptionKey_ContentAnalyzerRotation"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTDecodeFrameOptionKey_ContentAnalyzerRotationRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTDecodeFrameOptionKey_ContentAnalyzerRotation = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTDecompressionPropertyKey_AllowBitstreamToChangeFrameDimensions"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTDecompressionPropertyKey_AllowBitstreamToChangeFrameDimensionsRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTDecompressionPropertyKey_AllowBitstreamToChangeFrameDimensions = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTDecompressionPropertyKey_ContentHasInterframeDependencies"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTDecompressionPropertyKey_ContentHasInterframeDependenciesRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTDecompressionPropertyKey_ContentHasInterframeDependencies = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTDecompressionPropertyKey_DecoderProducesRAWOutput"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTDecompressionPropertyKey_DecoderProducesRAWOutputRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTDecompressionPropertyKey_DecoderProducesRAWOutput = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTDecompressionPropertyKey_DeinterlaceMode"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTDecompressionPropertyKey_DeinterlaceModeRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTDecompressionPropertyKey_DeinterlaceMode = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTDecompressionPropertyKey_FieldMode"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTDecompressionPropertyKey_FieldModeRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTDecompressionPropertyKey_FieldMode = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTDecompressionPropertyKey_GeneratePerFrameHDRDisplayMetadata"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTDecompressionPropertyKey_GeneratePerFrameHDRDisplayMetadataRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTDecompressionPropertyKey_GeneratePerFrameHDRDisplayMetadata = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTDecompressionPropertyKey_MaxOutputPresentationTimeStampOfFramesBeingDecoded"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTDecompressionPropertyKey_MaxOutputPresentationTimeStampOfFramesBeingDecodedRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTDecompressionPropertyKey_MaxOutputPresentationTimeStampOfFramesBeingDecoded = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTDecompressionPropertyKey_MaximizePowerEfficiency"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTDecompressionPropertyKey_MaximizePowerEfficiencyRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTDecompressionPropertyKey_MaximizePowerEfficiency = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTDecompressionPropertyKey_MinOutputPresentationTimeStampOfFramesBeingDecoded"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTDecompressionPropertyKey_MinOutputPresentationTimeStampOfFramesBeingDecodedRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTDecompressionPropertyKey_MinOutputPresentationTimeStampOfFramesBeingDecoded = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTDecompressionPropertyKey_NumberOfFramesBeingDecoded"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTDecompressionPropertyKey_NumberOfFramesBeingDecodedRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTDecompressionPropertyKey_NumberOfFramesBeingDecoded = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTDecompressionPropertyKey_OnlyTheseFrames"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTDecompressionPropertyKey_OnlyTheseFramesRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTDecompressionPropertyKey_OnlyTheseFrames = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTDecompressionPropertyKey_OutputPoolRequestedMinimumBufferCount"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTDecompressionPropertyKey_OutputPoolRequestedMinimumBufferCountRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTDecompressionPropertyKey_OutputPoolRequestedMinimumBufferCount = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTDecompressionPropertyKey_PixelBufferPool"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTDecompressionPropertyKey_PixelBufferPoolRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTDecompressionPropertyKey_PixelBufferPool = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTDecompressionPropertyKey_PixelBufferPoolIsShared"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTDecompressionPropertyKey_PixelBufferPoolIsSharedRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTDecompressionPropertyKey_PixelBufferPoolIsShared = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTDecompressionPropertyKey_PixelFormatsWithReducedResolutionSupport"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTDecompressionPropertyKey_PixelFormatsWithReducedResolutionSupportRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTDecompressionPropertyKey_PixelFormatsWithReducedResolutionSupport = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTDecompressionPropertyKey_PixelTransferProperties"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTDecompressionPropertyKey_PixelTransferPropertiesRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTDecompressionPropertyKey_PixelTransferProperties = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTDecompressionPropertyKey_PropagatePerFrameHDRDisplayMetadata"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTDecompressionPropertyKey_PropagatePerFrameHDRDisplayMetadataRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTDecompressionPropertyKey_PropagatePerFrameHDRDisplayMetadata = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTDecompressionPropertyKey_RealTime"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTDecompressionPropertyKey_RealTimeRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTDecompressionPropertyKey_RealTime = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTDecompressionPropertyKey_ReducedCoefficientDecode"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTDecompressionPropertyKey_ReducedCoefficientDecodeRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTDecompressionPropertyKey_ReducedCoefficientDecode = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTDecompressionPropertyKey_ReducedFrameDelivery"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTDecompressionPropertyKey_ReducedFrameDeliveryRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTDecompressionPropertyKey_ReducedFrameDelivery = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTDecompressionPropertyKey_ReducedResolutionDecode"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTDecompressionPropertyKey_ReducedResolutionDecodeRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTDecompressionPropertyKey_ReducedResolutionDecode = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTDecompressionPropertyKey_RequestRAWOutput"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTDecompressionPropertyKey_RequestRAWOutputRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTDecompressionPropertyKey_RequestRAWOutput = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTDecompressionPropertyKey_RequestedMVHEVCVideoLayerIDs"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTDecompressionPropertyKey_RequestedMVHEVCVideoLayerIDsRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTDecompressionPropertyKey_RequestedMVHEVCVideoLayerIDs = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTDecompressionPropertyKey_SuggestedQualityOfServiceTiers"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTDecompressionPropertyKey_SuggestedQualityOfServiceTiersRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTDecompressionPropertyKey_SuggestedQualityOfServiceTiers = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTDecompressionPropertyKey_SupportedPixelFormatsOrderedByPerformance"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTDecompressionPropertyKey_SupportedPixelFormatsOrderedByPerformanceRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTDecompressionPropertyKey_SupportedPixelFormatsOrderedByPerformance = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTDecompressionPropertyKey_SupportedPixelFormatsOrderedByQuality"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTDecompressionPropertyKey_SupportedPixelFormatsOrderedByQualityRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTDecompressionPropertyKey_SupportedPixelFormatsOrderedByQuality = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTDecompressionPropertyKey_ThreadCount"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTDecompressionPropertyKey_ThreadCountRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTDecompressionPropertyKey_ThreadCount = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTDecompressionPropertyKey_UsingGPURegistryID"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTDecompressionPropertyKey_UsingGPURegistryIDRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTDecompressionPropertyKey_UsingGPURegistryID = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTDecompressionPropertyKey_UsingHardwareAcceleratedVideoDecoder"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTDecompressionPropertyKey_UsingHardwareAcceleratedVideoDecoderRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTDecompressionPropertyKey_UsingHardwareAcceleratedVideoDecoder = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTDecompressionProperty_DeinterlaceMode_Temporal"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTDecompressionProperty_DeinterlaceMode_TemporalRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTDecompressionProperty_DeinterlaceMode_Temporal = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTDecompressionProperty_DeinterlaceMode_VerticalFilter"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTDecompressionProperty_DeinterlaceMode_VerticalFilterRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTDecompressionProperty_DeinterlaceMode_VerticalFilter = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTDecompressionProperty_FieldMode_BothFields"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTDecompressionProperty_FieldMode_BothFieldsRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTDecompressionProperty_FieldMode_BothFields = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTDecompressionProperty_FieldMode_BottomFieldOnly"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTDecompressionProperty_FieldMode_BottomFieldOnlyRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTDecompressionProperty_FieldMode_BottomFieldOnly = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTDecompressionProperty_FieldMode_DeinterlaceFields"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTDecompressionProperty_FieldMode_DeinterlaceFieldsRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTDecompressionProperty_FieldMode_DeinterlaceFields = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTDecompressionProperty_FieldMode_SingleField"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTDecompressionProperty_FieldMode_SingleFieldRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTDecompressionProperty_FieldMode_SingleField = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTDecompressionProperty_FieldMode_TopFieldOnly"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTDecompressionProperty_FieldMode_TopFieldOnlyRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTDecompressionProperty_FieldMode_TopFieldOnly = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTDecompressionProperty_OnlyTheseFrames_AllFrames"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTDecompressionProperty_OnlyTheseFrames_AllFramesRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTDecompressionProperty_OnlyTheseFrames_AllFrames = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTDecompressionProperty_OnlyTheseFrames_IFrames"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTDecompressionProperty_OnlyTheseFrames_IFramesRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTDecompressionProperty_OnlyTheseFrames_IFrames = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTDecompressionProperty_OnlyTheseFrames_KeyFrames"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTDecompressionProperty_OnlyTheseFrames_KeyFramesRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTDecompressionProperty_OnlyTheseFrames_KeyFrames = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTDecompressionProperty_OnlyTheseFrames_NonDroppableFrames"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTDecompressionProperty_OnlyTheseFrames_NonDroppableFramesRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTDecompressionProperty_OnlyTheseFrames_NonDroppableFrames = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTDecompressionProperty_TemporalLevelLimit"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTDecompressionProperty_TemporalLevelLimitRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTDecompressionProperty_TemporalLevelLimit = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTDecompressionResolutionKey_Height"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTDecompressionResolutionKey_HeightRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTDecompressionResolutionKey_Height = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTDecompressionResolutionKey_Width"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTDecompressionResolutionKey_WidthRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTDecompressionResolutionKey_Width = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTDownsamplingMode_Average"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTDownsamplingMode_AverageRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTDownsamplingMode_Average = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTDownsamplingMode_Decimate"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTDownsamplingMode_DecimateRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTDownsamplingMode_Decimate = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTEncodeFrameOptionKey_AcknowledgedLTRTokens"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTEncodeFrameOptionKey_AcknowledgedLTRTokensRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTEncodeFrameOptionKey_AcknowledgedLTRTokens = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTEncodeFrameOptionKey_BaseFrameQP"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTEncodeFrameOptionKey_BaseFrameQPRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTEncodeFrameOptionKey_BaseFrameQP = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTEncodeFrameOptionKey_ForceKeyFrame"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTEncodeFrameOptionKey_ForceKeyFrameRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTEncodeFrameOptionKey_ForceKeyFrame = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTEncodeFrameOptionKey_ForceLTRRefresh"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTEncodeFrameOptionKey_ForceLTRRefreshRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTEncodeFrameOptionKey_ForceLTRRefresh = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTExtensionProperties_CodecNameKey"); err == nil && ptr != 0 {
		KVTExtensionProperties_CodecNameKey = objc.ValueAt[VTExtensionPropertiesKey](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTExtensionProperties_ContainingBundleNameKey"); err == nil && ptr != 0 {
		KVTExtensionProperties_ContainingBundleNameKey = objc.ValueAt[VTExtensionPropertiesKey](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTExtensionProperties_ContainingBundleURLKey"); err == nil && ptr != 0 {
		KVTExtensionProperties_ContainingBundleURLKey = objc.ValueAt[VTExtensionPropertiesKey](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTExtensionProperties_ExtensionIdentifierKey"); err == nil && ptr != 0 {
		KVTExtensionProperties_ExtensionIdentifierKey = objc.ValueAt[VTExtensionPropertiesKey](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTExtensionProperties_ExtensionNameKey"); err == nil && ptr != 0 {
		KVTExtensionProperties_ExtensionNameKey = objc.ValueAt[VTExtensionPropertiesKey](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTExtensionProperties_ExtensionURLKey"); err == nil && ptr != 0 {
		KVTExtensionProperties_ExtensionURLKey = objc.ValueAt[VTExtensionPropertiesKey](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTH264EntropyMode_CABAC"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTH264EntropyMode_CABACRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTH264EntropyMode_CABAC = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTH264EntropyMode_CAVLC"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTH264EntropyMode_CAVLCRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTH264EntropyMode_CAVLC = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTHDRMetadataInsertionMode_Auto"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTHDRMetadataInsertionMode_AutoRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTHDRMetadataInsertionMode_Auto = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTHDRMetadataInsertionMode_None"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTHDRMetadataInsertionMode_NoneRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTHDRMetadataInsertionMode_None = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTHDRMetadataInsertionMode_RequestSDRRangePreservation"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTHDRMetadataInsertionMode_RequestSDRRangePreservationRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTHDRMetadataInsertionMode_RequestSDRRangePreservation = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTHDRPerFrameMetadataGenerationHDRFormatType_DolbyVision"); err == nil && ptr != 0 {
		KVTHDRPerFrameMetadataGenerationHDRFormatType_DolbyVision = objc.ValueAt[VTHDRPerFrameMetadataGenerationHDRFormatType](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTHDRPerFrameMetadataGenerationOptionsKey_HDRFormats"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTHDRPerFrameMetadataGenerationOptionsKey_HDRFormatsRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTHDRPerFrameMetadataGenerationOptionsKey_HDRFormats = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTHeroEye_Left"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTHeroEye_LeftRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTHeroEye_Left = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTHeroEye_Right"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTHeroEye_RightRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTHeroEye_Right = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTMotionEstimationSessionCreationOption_DetectTrueMotion"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTMotionEstimationSessionCreationOption_DetectTrueMotionRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTMotionEstimationSessionCreationOption_DetectTrueMotion = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTMotionEstimationSessionCreationOption_Label"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTMotionEstimationSessionCreationOption_LabelRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTMotionEstimationSessionCreationOption_Label = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTMotionEstimationSessionCreationOption_MotionVectorSize"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTMotionEstimationSessionCreationOption_MotionVectorSizeRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTMotionEstimationSessionCreationOption_MotionVectorSize = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTMotionEstimationSessionCreationOption_UseMultiPassSearch"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTMotionEstimationSessionCreationOption_UseMultiPassSearchRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTMotionEstimationSessionCreationOption_UseMultiPassSearch = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTMultiPassStorageCreationOption_DoNotDelete"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTMultiPassStorageCreationOption_DoNotDeleteRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTMultiPassStorageCreationOption_DoNotDelete = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTPixelRotationPropertyKey_FlipHorizontalOrientation"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTPixelRotationPropertyKey_FlipHorizontalOrientationRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTPixelRotationPropertyKey_FlipHorizontalOrientation = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTPixelRotationPropertyKey_FlipVerticalOrientation"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTPixelRotationPropertyKey_FlipVerticalOrientationRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTPixelRotationPropertyKey_FlipVerticalOrientation = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTPixelRotationPropertyKey_Rotation"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTPixelRotationPropertyKey_RotationRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTPixelRotationPropertyKey_Rotation = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTPixelTransferPropertyKey_DestinationCleanAperture"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTPixelTransferPropertyKey_DestinationCleanApertureRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTPixelTransferPropertyKey_DestinationCleanAperture = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTPixelTransferPropertyKey_DestinationColorPrimaries"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTPixelTransferPropertyKey_DestinationColorPrimariesRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTPixelTransferPropertyKey_DestinationColorPrimaries = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTPixelTransferPropertyKey_DestinationICCProfile"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTPixelTransferPropertyKey_DestinationICCProfileRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTPixelTransferPropertyKey_DestinationICCProfile = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTPixelTransferPropertyKey_DestinationPixelAspectRatio"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTPixelTransferPropertyKey_DestinationPixelAspectRatioRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTPixelTransferPropertyKey_DestinationPixelAspectRatio = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTPixelTransferPropertyKey_DestinationTransferFunction"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTPixelTransferPropertyKey_DestinationTransferFunctionRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTPixelTransferPropertyKey_DestinationTransferFunction = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTPixelTransferPropertyKey_DestinationYCbCrMatrix"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTPixelTransferPropertyKey_DestinationYCbCrMatrixRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTPixelTransferPropertyKey_DestinationYCbCrMatrix = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTPixelTransferPropertyKey_DownsamplingMode"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTPixelTransferPropertyKey_DownsamplingModeRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTPixelTransferPropertyKey_DownsamplingMode = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTPixelTransferPropertyKey_RealTime"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTPixelTransferPropertyKey_RealTimeRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTPixelTransferPropertyKey_RealTime = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTPixelTransferPropertyKey_ScalingMode"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTPixelTransferPropertyKey_ScalingModeRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTPixelTransferPropertyKey_ScalingMode = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTProfileLevel_H263_Profile0_Level10"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTProfileLevel_H263_Profile0_Level10Ref = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTProfileLevel_H263_Profile0_Level10 = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTProfileLevel_H263_Profile0_Level45"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTProfileLevel_H263_Profile0_Level45Ref = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTProfileLevel_H263_Profile0_Level45 = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTProfileLevel_H263_Profile3_Level45"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTProfileLevel_H263_Profile3_Level45Ref = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTProfileLevel_H263_Profile3_Level45 = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTProfileLevel_H264_Baseline_1_3"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTProfileLevel_H264_Baseline_1_3Ref = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTProfileLevel_H264_Baseline_1_3 = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTProfileLevel_H264_Baseline_3_0"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTProfileLevel_H264_Baseline_3_0Ref = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTProfileLevel_H264_Baseline_3_0 = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTProfileLevel_H264_Baseline_3_1"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTProfileLevel_H264_Baseline_3_1Ref = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTProfileLevel_H264_Baseline_3_1 = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTProfileLevel_H264_Baseline_3_2"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTProfileLevel_H264_Baseline_3_2Ref = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTProfileLevel_H264_Baseline_3_2 = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTProfileLevel_H264_Baseline_4_0"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTProfileLevel_H264_Baseline_4_0Ref = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTProfileLevel_H264_Baseline_4_0 = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTProfileLevel_H264_Baseline_4_1"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTProfileLevel_H264_Baseline_4_1Ref = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTProfileLevel_H264_Baseline_4_1 = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTProfileLevel_H264_Baseline_4_2"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTProfileLevel_H264_Baseline_4_2Ref = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTProfileLevel_H264_Baseline_4_2 = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTProfileLevel_H264_Baseline_5_0"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTProfileLevel_H264_Baseline_5_0Ref = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTProfileLevel_H264_Baseline_5_0 = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTProfileLevel_H264_Baseline_5_1"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTProfileLevel_H264_Baseline_5_1Ref = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTProfileLevel_H264_Baseline_5_1 = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTProfileLevel_H264_Baseline_5_2"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTProfileLevel_H264_Baseline_5_2Ref = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTProfileLevel_H264_Baseline_5_2 = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTProfileLevel_H264_Baseline_AutoLevel"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTProfileLevel_H264_Baseline_AutoLevelRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTProfileLevel_H264_Baseline_AutoLevel = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTProfileLevel_H264_ConstrainedBaseline_AutoLevel"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTProfileLevel_H264_ConstrainedBaseline_AutoLevelRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTProfileLevel_H264_ConstrainedBaseline_AutoLevel = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTProfileLevel_H264_ConstrainedHigh_AutoLevel"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTProfileLevel_H264_ConstrainedHigh_AutoLevelRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTProfileLevel_H264_ConstrainedHigh_AutoLevel = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTProfileLevel_H264_Extended_5_0"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTProfileLevel_H264_Extended_5_0Ref = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTProfileLevel_H264_Extended_5_0 = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTProfileLevel_H264_Extended_AutoLevel"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTProfileLevel_H264_Extended_AutoLevelRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTProfileLevel_H264_Extended_AutoLevel = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTProfileLevel_H264_High_3_0"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTProfileLevel_H264_High_3_0Ref = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTProfileLevel_H264_High_3_0 = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTProfileLevel_H264_High_3_1"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTProfileLevel_H264_High_3_1Ref = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTProfileLevel_H264_High_3_1 = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTProfileLevel_H264_High_3_2"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTProfileLevel_H264_High_3_2Ref = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTProfileLevel_H264_High_3_2 = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTProfileLevel_H264_High_4_0"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTProfileLevel_H264_High_4_0Ref = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTProfileLevel_H264_High_4_0 = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTProfileLevel_H264_High_4_1"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTProfileLevel_H264_High_4_1Ref = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTProfileLevel_H264_High_4_1 = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTProfileLevel_H264_High_4_2"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTProfileLevel_H264_High_4_2Ref = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTProfileLevel_H264_High_4_2 = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTProfileLevel_H264_High_5_0"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTProfileLevel_H264_High_5_0Ref = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTProfileLevel_H264_High_5_0 = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTProfileLevel_H264_High_5_1"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTProfileLevel_H264_High_5_1Ref = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTProfileLevel_H264_High_5_1 = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTProfileLevel_H264_High_5_2"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTProfileLevel_H264_High_5_2Ref = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTProfileLevel_H264_High_5_2 = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTProfileLevel_H264_High_AutoLevel"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTProfileLevel_H264_High_AutoLevelRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTProfileLevel_H264_High_AutoLevel = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTProfileLevel_H264_Main_3_0"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTProfileLevel_H264_Main_3_0Ref = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTProfileLevel_H264_Main_3_0 = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTProfileLevel_H264_Main_3_1"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTProfileLevel_H264_Main_3_1Ref = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTProfileLevel_H264_Main_3_1 = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTProfileLevel_H264_Main_3_2"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTProfileLevel_H264_Main_3_2Ref = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTProfileLevel_H264_Main_3_2 = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTProfileLevel_H264_Main_4_0"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTProfileLevel_H264_Main_4_0Ref = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTProfileLevel_H264_Main_4_0 = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTProfileLevel_H264_Main_4_1"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTProfileLevel_H264_Main_4_1Ref = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTProfileLevel_H264_Main_4_1 = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTProfileLevel_H264_Main_4_2"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTProfileLevel_H264_Main_4_2Ref = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTProfileLevel_H264_Main_4_2 = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTProfileLevel_H264_Main_5_0"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTProfileLevel_H264_Main_5_0Ref = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTProfileLevel_H264_Main_5_0 = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTProfileLevel_H264_Main_5_1"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTProfileLevel_H264_Main_5_1Ref = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTProfileLevel_H264_Main_5_1 = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTProfileLevel_H264_Main_5_2"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTProfileLevel_H264_Main_5_2Ref = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTProfileLevel_H264_Main_5_2 = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTProfileLevel_H264_Main_AutoLevel"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTProfileLevel_H264_Main_AutoLevelRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTProfileLevel_H264_Main_AutoLevel = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTProfileLevel_HEVC_Main10_AutoLevel"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTProfileLevel_HEVC_Main10_AutoLevelRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTProfileLevel_HEVC_Main10_AutoLevel = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTProfileLevel_HEVC_Main42210_AutoLevel"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTProfileLevel_HEVC_Main42210_AutoLevelRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTProfileLevel_HEVC_Main42210_AutoLevel = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTProfileLevel_HEVC_Main_AutoLevel"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTProfileLevel_HEVC_Main_AutoLevelRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTProfileLevel_HEVC_Main_AutoLevel = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTProfileLevel_HEVC_Monochrome10_AutoLevel"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTProfileLevel_HEVC_Monochrome10_AutoLevelRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTProfileLevel_HEVC_Monochrome10_AutoLevel = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTProfileLevel_HEVC_Monochrome_AutoLevel"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTProfileLevel_HEVC_Monochrome_AutoLevelRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTProfileLevel_HEVC_Monochrome_AutoLevel = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTProfileLevel_MP4V_AdvancedSimple_L0"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTProfileLevel_MP4V_AdvancedSimple_L0Ref = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTProfileLevel_MP4V_AdvancedSimple_L0 = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTProfileLevel_MP4V_AdvancedSimple_L1"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTProfileLevel_MP4V_AdvancedSimple_L1Ref = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTProfileLevel_MP4V_AdvancedSimple_L1 = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTProfileLevel_MP4V_AdvancedSimple_L2"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTProfileLevel_MP4V_AdvancedSimple_L2Ref = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTProfileLevel_MP4V_AdvancedSimple_L2 = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTProfileLevel_MP4V_AdvancedSimple_L3"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTProfileLevel_MP4V_AdvancedSimple_L3Ref = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTProfileLevel_MP4V_AdvancedSimple_L3 = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTProfileLevel_MP4V_AdvancedSimple_L4"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTProfileLevel_MP4V_AdvancedSimple_L4Ref = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTProfileLevel_MP4V_AdvancedSimple_L4 = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTProfileLevel_MP4V_Main_L2"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTProfileLevel_MP4V_Main_L2Ref = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTProfileLevel_MP4V_Main_L2 = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTProfileLevel_MP4V_Main_L3"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTProfileLevel_MP4V_Main_L3Ref = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTProfileLevel_MP4V_Main_L3 = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTProfileLevel_MP4V_Main_L4"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTProfileLevel_MP4V_Main_L4Ref = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTProfileLevel_MP4V_Main_L4 = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTProfileLevel_MP4V_Simple_L0"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTProfileLevel_MP4V_Simple_L0Ref = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTProfileLevel_MP4V_Simple_L0 = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTProfileLevel_MP4V_Simple_L1"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTProfileLevel_MP4V_Simple_L1Ref = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTProfileLevel_MP4V_Simple_L1 = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTProfileLevel_MP4V_Simple_L2"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTProfileLevel_MP4V_Simple_L2Ref = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTProfileLevel_MP4V_Simple_L2 = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTProfileLevel_MP4V_Simple_L3"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTProfileLevel_MP4V_Simple_L3Ref = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTProfileLevel_MP4V_Simple_L3 = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTProjectionKind_AppleImmersiveVideo"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTProjectionKind_AppleImmersiveVideoRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTProjectionKind_AppleImmersiveVideo = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTProjectionKind_Equirectangular"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTProjectionKind_EquirectangularRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTProjectionKind_Equirectangular = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTProjectionKind_HalfEquirectangular"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTProjectionKind_HalfEquirectangularRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTProjectionKind_HalfEquirectangular = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTProjectionKind_ParametricImmersive"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTProjectionKind_ParametricImmersiveRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTProjectionKind_ParametricImmersive = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTProjectionKind_Rectilinear"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTProjectionKind_RectilinearRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTProjectionKind_Rectilinear = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTPropertyDocumentationKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTPropertyDocumentationKeyRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTPropertyDocumentationKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTPropertyReadWriteStatusKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTPropertyReadWriteStatusKeyRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTPropertyReadWriteStatusKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTPropertyReadWriteStatus_ReadOnly"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTPropertyReadWriteStatus_ReadOnlyRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTPropertyReadWriteStatus_ReadOnly = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTPropertyReadWriteStatus_ReadWrite"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTPropertyReadWriteStatus_ReadWriteRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTPropertyReadWriteStatus_ReadWrite = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTPropertyShouldBeSerializedKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTPropertyShouldBeSerializedKeyRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTPropertyShouldBeSerializedKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTPropertySupportedValueListKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTPropertySupportedValueListKeyRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTPropertySupportedValueListKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTPropertySupportedValueMaximumKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTPropertySupportedValueMaximumKeyRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTPropertySupportedValueMaximumKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTPropertySupportedValueMinimumKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTPropertySupportedValueMinimumKeyRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTPropertySupportedValueMinimumKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTPropertyTypeKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTPropertyTypeKeyRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTPropertyTypeKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTPropertyType_Boolean"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTPropertyType_BooleanRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTPropertyType_Boolean = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTPropertyType_Enumeration"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTPropertyType_EnumerationRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTPropertyType_Enumeration = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTPropertyType_Number"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTPropertyType_NumberRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTPropertyType_Number = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTRAWProcessingParameterListElement_Description"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTRAWProcessingParameterListElement_DescriptionRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTRAWProcessingParameterListElement_Description = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTRAWProcessingParameterListElement_Label"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTRAWProcessingParameterListElement_LabelRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTRAWProcessingParameterListElement_Label = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTRAWProcessingParameterListElement_ListElementID"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTRAWProcessingParameterListElement_ListElementIDRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTRAWProcessingParameterListElement_ListElementID = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTRAWProcessingParameterValueType_Boolean"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTRAWProcessingParameterValueType_BooleanRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTRAWProcessingParameterValueType_Boolean = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTRAWProcessingParameterValueType_Float"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTRAWProcessingParameterValueType_FloatRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTRAWProcessingParameterValueType_Float = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTRAWProcessingParameterValueType_Integer"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTRAWProcessingParameterValueType_IntegerRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTRAWProcessingParameterValueType_Integer = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTRAWProcessingParameterValueType_List"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTRAWProcessingParameterValueType_ListRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTRAWProcessingParameterValueType_List = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTRAWProcessingParameterValueType_SubGroup"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTRAWProcessingParameterValueType_SubGroupRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTRAWProcessingParameterValueType_SubGroup = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTRAWProcessingParameter_CameraValue"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTRAWProcessingParameter_CameraValueRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTRAWProcessingParameter_CameraValue = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTRAWProcessingParameter_CurrentValue"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTRAWProcessingParameter_CurrentValueRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTRAWProcessingParameter_CurrentValue = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTRAWProcessingParameter_Description"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTRAWProcessingParameter_DescriptionRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTRAWProcessingParameter_Description = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTRAWProcessingParameter_Enabled"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTRAWProcessingParameter_EnabledRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTRAWProcessingParameter_Enabled = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTRAWProcessingParameter_InitialValue"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTRAWProcessingParameter_InitialValueRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTRAWProcessingParameter_InitialValue = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTRAWProcessingParameter_Key"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTRAWProcessingParameter_KeyRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTRAWProcessingParameter_Key = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTRAWProcessingParameter_ListArray"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTRAWProcessingParameter_ListArrayRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTRAWProcessingParameter_ListArray = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTRAWProcessingParameter_MaximumValue"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTRAWProcessingParameter_MaximumValueRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTRAWProcessingParameter_MaximumValue = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTRAWProcessingParameter_MinimumValue"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTRAWProcessingParameter_MinimumValueRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTRAWProcessingParameter_MinimumValue = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTRAWProcessingParameter_Name"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTRAWProcessingParameter_NameRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTRAWProcessingParameter_Name = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTRAWProcessingParameter_NeutralValue"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTRAWProcessingParameter_NeutralValueRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTRAWProcessingParameter_NeutralValue = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTRAWProcessingParameter_SubGroup"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTRAWProcessingParameter_SubGroupRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTRAWProcessingParameter_SubGroup = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTRAWProcessingParameter_ValueType"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTRAWProcessingParameter_ValueTypeRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTRAWProcessingParameter_ValueType = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTRAWProcessingPropertyKey_MetadataForSidecarFile"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTRAWProcessingPropertyKey_MetadataForSidecarFileRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTRAWProcessingPropertyKey_MetadataForSidecarFile = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTRAWProcessingPropertyKey_MetalDeviceRegistryID"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTRAWProcessingPropertyKey_MetalDeviceRegistryIDRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTRAWProcessingPropertyKey_MetalDeviceRegistryID = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTRAWProcessingPropertyKey_OutputColorAttachments"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTRAWProcessingPropertyKey_OutputColorAttachmentsRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTRAWProcessingPropertyKey_OutputColorAttachments = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTRotation_0"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTRotation_0Ref = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTRotation_0 = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTRotation_180"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTRotation_180Ref = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTRotation_180 = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTRotation_CCW90"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTRotation_CCW90Ref = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTRotation_CCW90 = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTRotation_CW90"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTRotation_CW90Ref = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTRotation_CW90 = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTSampleAttachmentKey_QualityMetrics"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTSampleAttachmentKey_QualityMetricsRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTSampleAttachmentKey_QualityMetrics = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTSampleAttachmentKey_RequireLTRAcknowledgementToken"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTSampleAttachmentKey_RequireLTRAcknowledgementTokenRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTSampleAttachmentKey_RequireLTRAcknowledgementToken = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTSampleAttachmentQualityMetricsKey_ChromaBlueMeanSquaredError"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTSampleAttachmentQualityMetricsKey_ChromaBlueMeanSquaredErrorRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTSampleAttachmentQualityMetricsKey_ChromaBlueMeanSquaredError = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTSampleAttachmentQualityMetricsKey_ChromaRedMeanSquaredError"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTSampleAttachmentQualityMetricsKey_ChromaRedMeanSquaredErrorRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTSampleAttachmentQualityMetricsKey_ChromaRedMeanSquaredError = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTSampleAttachmentQualityMetricsKey_LumaMeanSquaredError"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTSampleAttachmentQualityMetricsKey_LumaMeanSquaredErrorRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTSampleAttachmentQualityMetricsKey_LumaMeanSquaredError = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTScalingMode_CropSourceToCleanAperture"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTScalingMode_CropSourceToCleanApertureRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTScalingMode_CropSourceToCleanAperture = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTScalingMode_Letterbox"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTScalingMode_LetterboxRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTScalingMode_Letterbox = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTScalingMode_Normal"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTScalingMode_NormalRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTScalingMode_Normal = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTScalingMode_Trim"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTScalingMode_TrimRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTScalingMode_Trim = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTVideoDecoderSpecification_EnableHardwareAcceleratedVideoDecoder"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTVideoDecoderSpecification_EnableHardwareAcceleratedVideoDecoderRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTVideoDecoderSpecification_EnableHardwareAcceleratedVideoDecoder = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTVideoDecoderSpecification_PreferredDecoderGPURegistryID"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTVideoDecoderSpecification_PreferredDecoderGPURegistryIDRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTVideoDecoderSpecification_PreferredDecoderGPURegistryID = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTVideoDecoderSpecification_RequireHardwareAcceleratedVideoDecoder"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTVideoDecoderSpecification_RequireHardwareAcceleratedVideoDecoderRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTVideoDecoderSpecification_RequireHardwareAcceleratedVideoDecoder = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTVideoDecoderSpecification_RequiredDecoderGPURegistryID"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTVideoDecoderSpecification_RequiredDecoderGPURegistryIDRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTVideoDecoderSpecification_RequiredDecoderGPURegistryID = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTVideoEncoderListOption_IncludeStandardDefinitionDVEncoders"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTVideoEncoderListOption_IncludeStandardDefinitionDVEncodersRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTVideoEncoderListOption_IncludeStandardDefinitionDVEncoders = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTVideoEncoderList_CodecName"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTVideoEncoderList_CodecNameRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTVideoEncoderList_CodecName = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTVideoEncoderList_CodecType"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTVideoEncoderList_CodecTypeRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTVideoEncoderList_CodecType = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTVideoEncoderList_DisplayName"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTVideoEncoderList_DisplayNameRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTVideoEncoderList_DisplayName = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTVideoEncoderList_EncoderID"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTVideoEncoderList_EncoderIDRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTVideoEncoderList_EncoderID = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTVideoEncoderList_EncoderName"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTVideoEncoderList_EncoderNameRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTVideoEncoderList_EncoderName = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTVideoEncoderList_GPURegistryID"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTVideoEncoderList_GPURegistryIDRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTVideoEncoderList_GPURegistryID = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTVideoEncoderList_InstanceLimit"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTVideoEncoderList_InstanceLimitRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTVideoEncoderList_InstanceLimit = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTVideoEncoderList_IsHardwareAccelerated"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTVideoEncoderList_IsHardwareAcceleratedRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTVideoEncoderList_IsHardwareAccelerated = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTVideoEncoderList_PerformanceRating"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTVideoEncoderList_PerformanceRatingRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTVideoEncoderList_PerformanceRating = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTVideoEncoderList_QualityRating"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTVideoEncoderList_QualityRatingRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTVideoEncoderList_QualityRating = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTVideoEncoderList_SupportedSelectionProperties"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTVideoEncoderList_SupportedSelectionPropertiesRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTVideoEncoderList_SupportedSelectionProperties = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTVideoEncoderList_SupportsFrameReordering"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTVideoEncoderList_SupportsFrameReorderingRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTVideoEncoderList_SupportsFrameReordering = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTVideoEncoderList_SupportsMultiPass"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTVideoEncoderList_SupportsMultiPassRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTVideoEncoderList_SupportsMultiPass = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTVideoEncoderSpecification_EnableHardwareAcceleratedVideoEncoder"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTVideoEncoderSpecification_EnableHardwareAcceleratedVideoEncoderRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTVideoEncoderSpecification_EnableHardwareAcceleratedVideoEncoder = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTVideoEncoderSpecification_EnableLowLatencyRateControl"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTVideoEncoderSpecification_EnableLowLatencyRateControlRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTVideoEncoderSpecification_EnableLowLatencyRateControl = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTVideoEncoderSpecification_EncoderID"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTVideoEncoderSpecification_EncoderIDRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTVideoEncoderSpecification_EncoderID = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTVideoEncoderSpecification_PreferredEncoderGPURegistryID"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTVideoEncoderSpecification_PreferredEncoderGPURegistryIDRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTVideoEncoderSpecification_PreferredEncoderGPURegistryID = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTVideoEncoderSpecification_RequireHardwareAcceleratedVideoEncoder"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTVideoEncoderSpecification_RequireHardwareAcceleratedVideoEncoderRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTVideoEncoderSpecification_RequireHardwareAcceleratedVideoEncoder = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTVideoEncoderSpecification_RequiredEncoderGPURegistryID"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTVideoEncoderSpecification_RequiredEncoderGPURegistryIDRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTVideoEncoderSpecification_RequiredEncoderGPURegistryID = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTViewPackingKind_OverUnder"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTViewPackingKind_OverUnderRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTViewPackingKind_OverUnder = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kVTViewPackingKind_SideBySide"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KVTViewPackingKind_SideBySideRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KVTViewPackingKind_SideBySide = objc.GoString(cstr)
			}
		}
	}

}
