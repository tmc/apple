// Code generated from Apple documentation for CoreMedia. DO NOT EDIT.

package coremedia

import (
	"fmt"
)

const (
	// KCMAudioCodecType_AAC_AudibleProtected: Audible’s protected AAC.
	KCMAudioCodecType_AAC_AudibleProtected CMAudioCodecType = 'a'<<24 | 'a'<<16 | 'a'<<8 | 'c' // 'aaac'
	// KCMAudioCodecType_AAC_LCProtected: iTMS protected low-complexity AAC.
	KCMAudioCodecType_AAC_LCProtected CMAudioCodecType = 'p'<<24 | 'a'<<16 | 'a'<<8 | 'c' // 'paac'
)

const (
	// KCMAudioFormatDescriptionMask_All: A mask that represents all parts of an audio format description.
	KCMAudioFormatDescriptionMask_All CMAudioFormatDescriptionMask = 15
	// KCMAudioFormatDescriptionMask_ChannelLayout: A mask that represents the audio channel layout.
	KCMAudioFormatDescriptionMask_ChannelLayout CMAudioFormatDescriptionMask = 4
	// KCMAudioFormatDescriptionMask_Extensions: A mask that represents the format description extensions.
	KCMAudioFormatDescriptionMask_Extensions CMAudioFormatDescriptionMask = 8
	// KCMAudioFormatDescriptionMask_MagicCookie: A mask that represents the magic cookie.
	KCMAudioFormatDescriptionMask_MagicCookie CMAudioFormatDescriptionMask = 2
	// KCMAudioFormatDescriptionMask_StreamBasicDescription: A mask that represents the audio stream description.
	KCMAudioFormatDescriptionMask_StreamBasicDescription CMAudioFormatDescriptionMask = 1
)

const (
	// KCMBlockBufferAlwaysCopyDataFlag: Used with CMBlockBuffer to cause it to always produce an allocated copy of the desired data.
	KCMBlockBufferAlwaysCopyDataFlag CMBlockBufferFlags = 2
	// KCMBlockBufferAssureMemoryNowFlag: When passed to routines that accept block allocators, causes the memory block to be allocated immediately.
	KCMBlockBufferAssureMemoryNowFlag CMBlockBufferFlags = 1
	// KCMBlockBufferDontOptimizeDepthFlag: Passed to block buffers to suppress reference depth optimization.
	KCMBlockBufferDontOptimizeDepthFlag CMBlockBufferFlags = 4
	// KCMBlockBufferPermitEmptyReferenceFlag: Passed to CMBlockBuffer and CMBlockBuffer to allow references into a [CMBlockBuffer] that may not yet be populated.
	KCMBlockBufferPermitEmptyReferenceFlag CMBlockBufferFlags = 8
)

const (
	// KCMBufferQueueTrigger_WhenBufferCountBecomesGreaterThan: Trigger fires when buffer count becomes > the specified threshold number.
	KCMBufferQueueTrigger_WhenBufferCountBecomesGreaterThan CMBufferQueueTriggerCondition = 11
	// KCMBufferQueueTrigger_WhenBufferCountBecomesLessThan: Trigger fires when buffer count becomes less than the specified threshold number.
	KCMBufferQueueTrigger_WhenBufferCountBecomesLessThan CMBufferQueueTriggerCondition = 10
	// KCMBufferQueueTrigger_WhenDataBecomesReady: Trigger fires when next dequeueable buffer becomes ready (that is, CMBufferQueueDequeueIfDataReady(_:) will now succeed).
	KCMBufferQueueTrigger_WhenDataBecomesReady CMBufferQueueTriggerCondition = 7
	// KCMBufferQueueTrigger_WhenDurationBecomesGreaterThan: Trigger fires when queue duration becomes greater than the specified duration.
	KCMBufferQueueTrigger_WhenDurationBecomesGreaterThan CMBufferQueueTriggerCondition = 3
	// KCMBufferQueueTrigger_WhenDurationBecomesGreaterThanOrEqualTo: Trigger fires when queue duration becomes greater than or equal to the specified duration.
	KCMBufferQueueTrigger_WhenDurationBecomesGreaterThanOrEqualTo                                 CMBufferQueueTriggerCondition = 4
	KCMBufferQueueTrigger_WhenDurationBecomesGreaterThanOrEqualToAndBufferCountBecomesGreaterThan CMBufferQueueTriggerCondition = 12
	// KCMBufferQueueTrigger_WhenDurationBecomesLessThan: Trigger fires when queue duration becomes less than the specified duration.
	KCMBufferQueueTrigger_WhenDurationBecomesLessThan CMBufferQueueTriggerCondition = 1
	// KCMBufferQueueTrigger_WhenDurationBecomesLessThanOrEqualTo: Trigger fires when queue duration becomes less than or equal to the specified duration.
	KCMBufferQueueTrigger_WhenDurationBecomesLessThanOrEqualTo CMBufferQueueTriggerCondition = 2
	// KCMBufferQueueTrigger_WhenEndOfDataReached: Trigger fires when CMBufferQueueIsAtEndOfData’s condition becomes true.
	KCMBufferQueueTrigger_WhenEndOfDataReached CMBufferQueueTriggerCondition = 8
	// KCMBufferQueueTrigger_WhenMaxPresentationTimeStampChanges: Trigger fires when the maximum presentation timestamp changes (triggerDuration is ignored).
	KCMBufferQueueTrigger_WhenMaxPresentationTimeStampChanges CMBufferQueueTriggerCondition = 6
	// KCMBufferQueueTrigger_WhenMinPresentationTimeStampChanges: Trigger fires when the minimum presentation timestamp changes (triggerDuration is ignored).
	KCMBufferQueueTrigger_WhenMinPresentationTimeStampChanges CMBufferQueueTriggerCondition = 5
	// KCMBufferQueueTrigger_WhenReset: Trigger fires when CMBufferQueueReset called.
	KCMBufferQueueTrigger_WhenReset CMBufferQueueTriggerCondition = 9
)

const (
	// KCMClosedCaptionFormatType_ATSC: A type that describes ATSC-compliant samples.
	KCMClosedCaptionFormatType_ATSC CMClosedCaptionFormatType = 'a'<<24 | 't'<<16 | 'c'<<8 | 'c' // 'atcc'
	// KCMClosedCaptionFormatType_CEA608: A type that describes CEA 608-compliant samples.
	KCMClosedCaptionFormatType_CEA608 CMClosedCaptionFormatType = 'c'<<24 | '6'<<16 | '0'<<8 | '8' // 'c608'
	// KCMClosedCaptionFormatType_CEA708: A type that describes CEA 708-compliant samples.
	KCMClosedCaptionFormatType_CEA708 CMClosedCaptionFormatType = 'c'<<24 | '7'<<16 | '0'<<8 | '8' // 'c708'
)

const (
	// KCMMediaType_Audio: Audio media.
	KCMMediaType_Audio            CMMediaType = 's'<<24 | 'o'<<16 | 'u'<<8 | 'n' // 'soun'
	KCMMediaType_AuxiliaryPicture CMMediaType = 'a'<<24 | 'u'<<16 | 'x'<<8 | 'v' // 'auxv'
	// KCMMediaType_ClosedCaption: Closed-caption media.
	KCMMediaType_ClosedCaption CMMediaType = 'c'<<24 | 'l'<<16 | 'c'<<8 | 'p' // 'clcp'
	// KCMMediaType_Metadata: Meta data.
	KCMMediaType_Metadata CMMediaType = 'm'<<24 | 'e'<<16 | 't'<<8 | 'a' // 'meta'
	// KCMMediaType_Muxed: Muxed media.
	KCMMediaType_Muxed CMMediaType = 'm'<<24 | 'u'<<16 | 'x'<<8 | 'x' // 'muxx'
	// KCMMediaType_Subtitle: Subtitle media.
	KCMMediaType_Subtitle CMMediaType = 's'<<24 | 'b'<<16 | 't'<<8 | 'l' // 'sbtl'
	// KCMMediaType_TaggedBufferGroup: Media containing a tagged buffer group.
	KCMMediaType_TaggedBufferGroup CMMediaType = 't'<<24 | 'b'<<16 | 'g'<<8 | 'r' // 'tbgr'
	// KCMMediaType_Text: Text media.
	KCMMediaType_Text CMMediaType = 't'<<24 | 'e'<<16 | 'x'<<8 | 't' // 'text'
	// KCMMediaType_TimeCode: Time code media.
	KCMMediaType_TimeCode CMMediaType = 't'<<24 | 'm'<<16 | 'c'<<8 | 'd' // 'tmcd'
	// KCMMediaType_Video: Video media.
	KCMMediaType_Video CMMediaType = 'v'<<24 | 'i'<<16 | 'd'<<8 | 'e' // 'vide'
)

const (
	// KCMMetadataFormatType_Boxed: CoreMedia boxed format.
	KCMMetadataFormatType_Boxed CMMetadataFormatType = 'm'<<24 | 'e'<<16 | 'b'<<8 | 'x' // 'mebx'
	KCMMetadataFormatType_EMSG  CMMetadataFormatType = 'e'<<24 | 'm'<<16 | 's'<<8 | 'g' // 'emsg'
	// KCMMetadataFormatType_ICY: SHOUTCast format.
	KCMMetadataFormatType_ICY CMMetadataFormatType = 'i'<<24 | 'c'<<16 | 'y'<<8 | ' ' // 'icy '
	// KCMMetadataFormatType_ID3: ID3 format.
	KCMMetadataFormatType_ID3 CMMetadataFormatType = 'i'<<24 | 'd'<<16 | '3'<<8 | ' ' // 'id3 '
)

const (
	// KCMMuxedStreamType_DV: DV stream.
	KCMMuxedStreamType_DV                            CMMuxedStreamType = 'd'<<24 | 'v'<<16 | ' '<<8 | ' ' // 'dv  '
	KCMMuxedStreamType_EmbeddedDeviceScreenRecording CMMuxedStreamType = 'i'<<24 | 's'<<16 | 'r'<<8 | ' ' // 'isr '
	// KCMMuxedStreamType_MPEG1System: MPEG-1 System stream.
	KCMMuxedStreamType_MPEG1System CMMuxedStreamType = 'm'<<24 | 'p'<<16 | '1'<<8 | 's' // 'mp1s'
	// KCMMuxedStreamType_MPEG2Program: MPEG-2 Program stream.
	KCMMuxedStreamType_MPEG2Program CMMuxedStreamType = 'm'<<24 | 'p'<<16 | '2'<<8 | 'p' // 'mp2p'
	// KCMMuxedStreamType_MPEG2Transport: MPEG-2 Transport stream.
	KCMMuxedStreamType_MPEG2Transport CMMuxedStreamType = 'm'<<24 | 'p'<<16 | '2'<<8 | 't' // 'mp2t'
)

// See: https://developer.apple.com/documentation/CoreMedia/CMPackingType
type CMPackingType uint64

const (
	// KCMPackingType_None: Each frame contains only a single image, and isn’t frame-packed.
	KCMPackingType_None CMPackingType = 'n'<<24 | 'o'<<16 | 'n'<<8 | 'e' // 'none'
	// KCMPackingType_OverUnder: The video contains packed frames that have a left eye image on the top and right eye image on the bottom.
	KCMPackingType_OverUnder CMPackingType = 'o'<<24 | 'v'<<16 | 'e'<<8 | 'r' // 'over'
	// KCMPackingType_SideBySide: The video contains packed frames that have a left eye image on the left and right eye image on the right.
	KCMPackingType_SideBySide CMPackingType = 's'<<24 | 'i'<<16 | 'd'<<8 | 'e' // 'side'
)

func (e CMPackingType) String() string {
	switch e {
	case KCMPackingType_None:
		return "KCMPackingType_None"
	case KCMPackingType_OverUnder:
		return "KCMPackingType_OverUnder"
	case KCMPackingType_SideBySide:
		return "KCMPackingType_SideBySide"
	default:
		return fmt.Sprintf("CMPackingType(%d)", e)
	}
}

const (
	// KCMPersistentTrackID_Invalid: Indicates an invalid track ID.
	KCMPersistentTrackID_Invalid CMPersistentTrackID = 0
)

const (
	// KCMPixelFormat_16BE555: A type that describes 16-bit big-endian 5-5-5.
	KCMPixelFormat_16BE555 CMPixelFormatType = 16
	// KCMPixelFormat_16BE565: A type that describes 16-bit big-endian 5-6-5.
	KCMPixelFormat_16BE565 CMPixelFormatType = 'B'<<24 | '5'<<16 | '6'<<8 | '5' // 'B565'
	// KCMPixelFormat_16LE555: A type that describes 16-bit little-endian 5-5-5.
	KCMPixelFormat_16LE555 CMPixelFormatType = 'L'<<24 | '5'<<16 | '5'<<8 | '5' // 'L555'
	// KCMPixelFormat_16LE5551: A type that describes 16-bit little-endian 5-5-5-1.
	KCMPixelFormat_16LE5551 CMPixelFormatType = '5'<<24 | '5'<<16 | '5'<<8 | '1' // '5551'
	// KCMPixelFormat_16LE565: A type that describes 16-bit little-endian 5-6-5.
	KCMPixelFormat_16LE565 CMPixelFormatType = 'L'<<24 | '5'<<16 | '6'<<8 | '5' // 'L565'
	// KCMPixelFormat_24RGB: A type that describes 24-bit RGB.
	KCMPixelFormat_24RGB CMPixelFormatType = 24
	// KCMPixelFormat_32ARGB: A type that describes 32-bit ARGB.
	KCMPixelFormat_32ARGB CMPixelFormatType = 32
	// KCMPixelFormat_32BGRA: A type that describes 32-bit BGRA.
	KCMPixelFormat_32BGRA CMPixelFormatType = 'B'<<24 | 'G'<<16 | 'R'<<8 | 'A' // 'BGRA'
	// KCMPixelFormat_422YpCbCr10: A type that describes component Y’CbCr 10-bit 4:2:2.
	KCMPixelFormat_422YpCbCr10 CMPixelFormatType = 'v'<<24 | '2'<<16 | '1'<<8 | '0' // 'v210'
	// KCMPixelFormat_422YpCbCr16: A type that describes component Y’CbCr 10,12,14,16-bit 4:2:2.
	KCMPixelFormat_422YpCbCr16 CMPixelFormatType = 'v'<<24 | '2'<<16 | '1'<<8 | '6' // 'v216'
	// KCMPixelFormat_422YpCbCr8: A type that describes component Y’CbCr 8-bit 4:2:2 ordered Cb Y’0 Cr Y’1.
	KCMPixelFormat_422YpCbCr8 CMPixelFormatType = '2'<<24 | 'v'<<16 | 'u'<<8 | 'y' // '2vuy'
	// KCMPixelFormat_422YpCbCr8_yuvs: A type that describes component Y’CbCr 8-bit 4:2:2 ordered Y’0 Cb Y’1 Cr.
	KCMPixelFormat_422YpCbCr8_yuvs CMPixelFormatType = 'y'<<24 | 'u'<<16 | 'v'<<8 | 's' // 'yuvs'
	// KCMPixelFormat_4444YpCbCrA8: A type that describes component Y’CbCrA 8-bit 4:4:4:4.
	KCMPixelFormat_4444YpCbCrA8 CMPixelFormatType = 'v'<<24 | '4'<<16 | '0'<<8 | '8' // 'v408'
	// KCMPixelFormat_444YpCbCr10: A type that describes component Y’CbCr 10-bit 4:4:4
	KCMPixelFormat_444YpCbCr10 CMPixelFormatType = 'v'<<24 | '4'<<16 | '1'<<8 | '0' // 'v410'
	// KCMPixelFormat_444YpCbCr8: A type that describes component Y’CbCr 8-bit 4:4:4.
	KCMPixelFormat_444YpCbCr8 CMPixelFormatType = 'v'<<24 | '3'<<16 | '0'<<8 | '8' // 'v308'
	// KCMPixelFormat_8IndexedGray_WhiteIsZero: A type that describes 8-bit indexed gray, white is zero.
	KCMPixelFormat_8IndexedGray_WhiteIsZero CMPixelFormatType = 0x28
)

// See: https://developer.apple.com/documentation/CoreMedia/CMProjectionType
type CMProjectionType uint64

const (
	// KCMProjectionType_Equirectangular: Video content displays as a 360 degree equirectangular projection.
	KCMProjectionType_Equirectangular CMProjectionType = 'e'<<24 | 'q'<<16 | 'u'<<8 | 'i' // 'equi'
	// KCMProjectionType_Fisheye: Video content displays as a fisheye projection.
	KCMProjectionType_Fisheye CMProjectionType = 'f'<<24 | 'i'<<16 | 's'<<8 | 'h' // 'fish'
	// KCMProjectionType_HalfEquirectangular: Video content displays as a 180 degree equirectangular projection.
	KCMProjectionType_HalfEquirectangular CMProjectionType = 'h'<<24 | 'e'<<16 | 'q'<<8 | 'u' // 'hequ'
	KCMProjectionType_ParametricImmersive CMProjectionType = 'p'<<24 | 'r'<<16 | 'i'<<8 | 'm' // 'prim'
	// KCMProjectionType_Rectangular: Video content displays on a flat, rectangular 2D surface.
	KCMProjectionType_Rectangular CMProjectionType = 'r'<<24 | 'e'<<16 | 'c'<<8 | 't' // 'rect'
)

func (e CMProjectionType) String() string {
	switch e {
	case KCMProjectionType_Equirectangular:
		return "KCMProjectionType_Equirectangular"
	case KCMProjectionType_Fisheye:
		return "KCMProjectionType_Fisheye"
	case KCMProjectionType_HalfEquirectangular:
		return "KCMProjectionType_HalfEquirectangular"
	case KCMProjectionType_ParametricImmersive:
		return "KCMProjectionType_ParametricImmersive"
	case KCMProjectionType_Rectangular:
		return "KCMProjectionType_Rectangular"
	default:
		return fmt.Sprintf("CMProjectionType(%d)", e)
	}
}

// See: https://developer.apple.com/documentation/CoreMedia/CMStereoViewComponents
type CMStereoViewComponents uint64

const (
	// KCMStereoView_LeftEye: The stereo video track includes a left eye layer.
	KCMStereoView_LeftEye CMStereoViewComponents = 1
	// KCMStereoView_None: A constant for video metadata to have no available stereo frames.
	KCMStereoView_None CMStereoViewComponents = 0
	// KCMStereoView_RightEye: The stereo video track includes a right eye layer.
	KCMStereoView_RightEye CMStereoViewComponents = 2
)

func (e CMStereoViewComponents) String() string {
	switch e {
	case KCMStereoView_LeftEye:
		return "KCMStereoView_LeftEye"
	case KCMStereoView_None:
		return "KCMStereoView_None"
	case KCMStereoView_RightEye:
		return "KCMStereoView_RightEye"
	default:
		return fmt.Sprintf("CMStereoViewComponents(%d)", e)
	}
}

// See: https://developer.apple.com/documentation/CoreMedia/CMStereoViewInterpretationOptions
type CMStereoViewInterpretationOptions uint64

const (
	// KCMStereoViewInterpretation_AdditionalViews: A flag indicating that the video content contains additional views beyond the left or right eye.
	KCMStereoViewInterpretation_AdditionalViews CMStereoViewInterpretationOptions = 2
	// KCMStereoViewInterpretation_Default: The default options for stereo video views.
	KCMStereoViewInterpretation_Default CMStereoViewInterpretationOptions = 0
	// KCMStereoViewInterpretation_StereoOrderReversed: Changes the default ordering of eye data, switching it from left-to-right to right-to-left.
	KCMStereoViewInterpretation_StereoOrderReversed CMStereoViewInterpretationOptions = 1
)

func (e CMStereoViewInterpretationOptions) String() string {
	switch e {
	case KCMStereoViewInterpretation_AdditionalViews:
		return "KCMStereoViewInterpretation_AdditionalViews"
	case KCMStereoViewInterpretation_Default:
		return "KCMStereoViewInterpretation_Default"
	case KCMStereoViewInterpretation_StereoOrderReversed:
		return "KCMStereoViewInterpretation_StereoOrderReversed"
	default:
		return fmt.Sprintf("CMStereoViewInterpretationOptions(%d)", e)
	}
}

const (
	KCMSubtitleFormatType_3GText CMSubtitleFormatType = 't'<<24 | 'x'<<16 | '3'<<8 | 'g' // 'tx3g'
	KCMSubtitleFormatType_WebVTT CMSubtitleFormatType = 'w'<<24 | 'v'<<16 | 't'<<8 | 't' // 'wvtt'
)

// See: https://developer.apple.com/documentation/CoreMedia/CMTagCategory
type CMTagCategory uint32

const (
	// KCMTagCategory_ChannelID: A category used for tagging a channel ID.
	KCMTagCategory_ChannelID CMTagCategory = 'v'<<24 | 'c'<<16 | 'h'<<8 | 'n' // 'vchn'
	// KCMTagCategory_MediaSubType: A category used for tagging media subtype metadata.
	KCMTagCategory_MediaSubType CMTagCategory = 'm'<<24 | 's'<<16 | 'u'<<8 | 'b' // 'msub'
	// KCMTagCategory_MediaType: A category used for tagging media type metadata.
	KCMTagCategory_MediaType CMTagCategory = 'm'<<24 | 'd'<<16 | 'i'<<8 | 'a' // 'mdia'
	// KCMTagCategory_PackingType: A category used for tagging frame-packing information.
	KCMTagCategory_PackingType CMTagCategory = 'p'<<24 | 'a'<<16 | 'c'<<8 | 'k' // 'pack'
	// KCMTagCategory_PixelFormat: A category used for tagging pixel format information.
	KCMTagCategory_PixelFormat CMTagCategory = 'p'<<24 | 'i'<<16 | 'x'<<8 | 'f' // 'pixf'
	// KCMTagCategory_ProjectionType: A category used for tagging projection surface information.
	KCMTagCategory_ProjectionType CMTagCategory = 'p'<<24 | 'r'<<16 | 'o'<<8 | 'j' // 'proj'
	// KCMTagCategory_StereoView: A category used for tagging eye information for 3D video.
	KCMTagCategory_StereoView CMTagCategory = 'e'<<24 | 'y'<<16 | 'e'<<8 | 's' // 'eyes'
	// KCMTagCategory_StereoViewInterpretation: A category used for tagging how to interpret stereo view metadata.
	KCMTagCategory_StereoViewInterpretation CMTagCategory = 'e'<<24 | 'y'<<16 | 'i'<<8 | 'p' // 'eyip'
	// KCMTagCategory_TrackID: A category used for tagging a track ID.
	KCMTagCategory_TrackID CMTagCategory = 't'<<24 | 'r'<<16 | 'a'<<8 | 'k' // 'trak'
	// KCMTagCategory_Undefined: An unknown or undefined tag category.
	KCMTagCategory_Undefined CMTagCategory = 0
	// KCMTagCategory_VideoLayerID: A category used for tagging a video layer ID.
	KCMTagCategory_VideoLayerID CMTagCategory = 'v'<<24 | 'l'<<16 | 'a'<<8 | 'y' // 'vlay'
)

func (e CMTagCategory) String() string {
	switch e {
	case KCMTagCategory_ChannelID:
		return "KCMTagCategory_ChannelID"
	case KCMTagCategory_MediaSubType:
		return "KCMTagCategory_MediaSubType"
	case KCMTagCategory_MediaType:
		return "KCMTagCategory_MediaType"
	case KCMTagCategory_PackingType:
		return "KCMTagCategory_PackingType"
	case KCMTagCategory_PixelFormat:
		return "KCMTagCategory_PixelFormat"
	case KCMTagCategory_ProjectionType:
		return "KCMTagCategory_ProjectionType"
	case KCMTagCategory_StereoView:
		return "KCMTagCategory_StereoView"
	case KCMTagCategory_StereoViewInterpretation:
		return "KCMTagCategory_StereoViewInterpretation"
	case KCMTagCategory_TrackID:
		return "KCMTagCategory_TrackID"
	case KCMTagCategory_Undefined:
		return "KCMTagCategory_Undefined"
	case KCMTagCategory_VideoLayerID:
		return "KCMTagCategory_VideoLayerID"
	default:
		return fmt.Sprintf("CMTagCategory(%d)", e)
	}
}

// See: https://developer.apple.com/documentation/CoreMedia/CMTagCollectionError
type CMTagCollectionError int32

const (
	// KCMTagCollectionError_AllocationFailed: Indicates an internal allocation failed.
	KCMTagCollectionError_AllocationFailed CMTagCollectionError = -15741
	// KCMTagCollectionError_ExhaustedBufferSize: Indicates that a buffer was smaller than the number of requested tags.
	KCMTagCollectionError_ExhaustedBufferSize CMTagCollectionError = -15748
	// KCMTagCollectionError_InternalError: Indicates an error occurred inside of the Core Media framework.
	KCMTagCollectionError_InternalError CMTagCollectionError = -15742
	// KCMTagCollectionError_InvalidTag: Indicates that the collection contains an invalid tag.
	KCMTagCollectionError_InvalidTag CMTagCollectionError = -15743
	// KCMTagCollectionError_InvalidTagCollectionData: Indicates that a Core Foundation data instance failed to initialize a new tag collection.
	KCMTagCollectionError_InvalidTagCollectionData CMTagCollectionError = -15745
	// KCMTagCollectionError_InvalidTagCollectionDataVersion: Indicates that a Core Foundation data instance failed to initialize a new tag collection due to a versioning problem.
	KCMTagCollectionError_InvalidTagCollectionDataVersion CMTagCollectionError = -15747
	// KCMTagCollectionError_InvalidTagCollectionDictionary: Indicates that a Core Foundation dictionary instance failed to initialize a new tag collection.
	KCMTagCollectionError_InvalidTagCollectionDictionary CMTagCollectionError = -15744
	// KCMTagCollectionError_NotYetImplemented: Indicates a function lacks a necessary backing implementation in Core Media.
	KCMTagCollectionError_NotYetImplemented CMTagCollectionError = -15749
	// KCMTagCollectionError_ParamErr: Indicates a parameter to a function was of the wrong type or didn’t meet a necessary condition.
	KCMTagCollectionError_ParamErr CMTagCollectionError = -15740
	// KCMTagCollectionError_TagNotFound: Indicates that there was no match in a collection for a tag.
	KCMTagCollectionError_TagNotFound CMTagCollectionError = -15746
)

func (e CMTagCollectionError) String() string {
	switch e {
	case KCMTagCollectionError_AllocationFailed:
		return "KCMTagCollectionError_AllocationFailed"
	case KCMTagCollectionError_ExhaustedBufferSize:
		return "KCMTagCollectionError_ExhaustedBufferSize"
	case KCMTagCollectionError_InternalError:
		return "KCMTagCollectionError_InternalError"
	case KCMTagCollectionError_InvalidTag:
		return "KCMTagCollectionError_InvalidTag"
	case KCMTagCollectionError_InvalidTagCollectionData:
		return "KCMTagCollectionError_InvalidTagCollectionData"
	case KCMTagCollectionError_InvalidTagCollectionDataVersion:
		return "KCMTagCollectionError_InvalidTagCollectionDataVersion"
	case KCMTagCollectionError_InvalidTagCollectionDictionary:
		return "KCMTagCollectionError_InvalidTagCollectionDictionary"
	case KCMTagCollectionError_NotYetImplemented:
		return "KCMTagCollectionError_NotYetImplemented"
	case KCMTagCollectionError_ParamErr:
		return "KCMTagCollectionError_ParamErr"
	case KCMTagCollectionError_TagNotFound:
		return "KCMTagCollectionError_TagNotFound"
	default:
		return fmt.Sprintf("CMTagCollectionError(%d)", e)
	}
}

// See: https://developer.apple.com/documentation/CoreMedia/CMTagDataType
type CMTagDataType uint32

const (
	// KCMTagDataType_Flags: The tag value is a 64-bit wide bitflag field.
	KCMTagDataType_Flags CMTagDataType = 7
	// KCMTagDataType_Float64: The tag value is a 64-bit floating point number.
	KCMTagDataType_Float64 CMTagDataType = 3
	// KCMTagDataType_Invalid: The tag value isn’t associated with any known data type.
	KCMTagDataType_Invalid CMTagDataType = 0
	// KCMTagDataType_OSType: The tag value is a 64-bit identifier used by the operating system.
	KCMTagDataType_OSType CMTagDataType = 5
	// KCMTagDataType_SInt64: The tag value is a signed 64-bit integer.
	KCMTagDataType_SInt64 CMTagDataType = 2
)

func (e CMTagDataType) String() string {
	switch e {
	case KCMTagDataType_Flags:
		return "KCMTagDataType_Flags"
	case KCMTagDataType_Float64:
		return "KCMTagDataType_Float64"
	case KCMTagDataType_Invalid:
		return "KCMTagDataType_Invalid"
	case KCMTagDataType_OSType:
		return "KCMTagDataType_OSType"
	case KCMTagDataType_SInt64:
		return "KCMTagDataType_SInt64"
	default:
		return fmt.Sprintf("CMTagDataType(%d)", e)
	}
}

// See: https://developer.apple.com/documentation/CoreMedia/CMTagError
type CMTagError int32

const (
	// KCMTagError_AllocationFailed: An error where the system can’t allocate enough memory for the tag.
	KCMTagError_AllocationFailed CMTagError = -15731
	// KCMTagError_ParamErr: An error where input or output parameters didn’t match the requirements of Core Media.
	KCMTagError_ParamErr CMTagError = -15730
)

func (e CMTagError) String() string {
	switch e {
	case KCMTagError_AllocationFailed:
		return "KCMTagError_AllocationFailed"
	case KCMTagError_ParamErr:
		return "KCMTagError_ParamErr"
	default:
		return fmt.Sprintf("CMTagError(%d)", e)
	}
}

// See: https://developer.apple.com/documentation/CoreMedia/CMTaggedBufferGroupError
type CMTaggedBufferGroupError int32

const (
	// KCMTaggedBufferGroupError_AllocationFailed: Indicates an internal allocation failed.
	KCMTaggedBufferGroupError_AllocationFailed CMTaggedBufferGroupError = -15781
	// KCMTaggedBufferGroupError_InternalError: Indicates an error occurred inside of the Core Media framework.
	KCMTaggedBufferGroupError_InternalError CMTaggedBufferGroupError = -15782
	// KCMTaggedBufferGroupError_ParamErr: Indicates a parameter to a function was of the wrong type or didn’t meet a necessary condition.
	KCMTaggedBufferGroupError_ParamErr CMTaggedBufferGroupError = -15780
)

func (e CMTaggedBufferGroupError) String() string {
	switch e {
	case KCMTaggedBufferGroupError_AllocationFailed:
		return "KCMTaggedBufferGroupError_AllocationFailed"
	case KCMTaggedBufferGroupError_InternalError:
		return "KCMTaggedBufferGroupError_InternalError"
	case KCMTaggedBufferGroupError_ParamErr:
		return "KCMTaggedBufferGroupError_ParamErr"
	default:
		return fmt.Sprintf("CMTaggedBufferGroupError(%d)", e)
	}
}

const (
	KCMTaggedBufferGroupFormatType_TaggedBufferGroup CMTaggedBufferGroupFormatType = 't'<<24 | 'b'<<16 | 'g'<<8 | 'r' // 'tbgr'
)

const (
	// KCMTextDisplayFlag_allSubtitlesForced: A flag that describes treating all subtitle samples as if they contain forced subtitles.
	KCMTextDisplayFlag_allSubtitlesForced CMTextDisplayFlags = 0x80000000
	// KCMTextDisplayFlag_continuousKaraoke: A flag that describes enabling the continuous karaoke mode where the range of karaoke highlighting extends to include additional ranges rather than the highlighting moves onto the next range.
	KCMTextDisplayFlag_continuousKaraoke CMTextDisplayFlags = 0x800
	// KCMTextDisplayFlag_fillTextRegion: A flag that describes the subtitle display bounds are to be filled with the color specified by `kCMTextFormatDescriptionExtension_BackgroundColor`.
	KCMTextDisplayFlag_fillTextRegion CMTextDisplayFlags = 0x40000
	// KCMTextDisplayFlag_forcedSubtitlesPresent: A flag that describes forcing subtitles are present, for example, a subtitle which only displays during foreign language sections of the video.
	KCMTextDisplayFlag_forcedSubtitlesPresent CMTextDisplayFlags = 0x40000000
	// KCMTextDisplayFlag_obeySubtitleFormatting: A flag that describes using the subtitle display bounds to determine if the system places the subtitltes near the top or bottom of the video.
	KCMTextDisplayFlag_obeySubtitleFormatting CMTextDisplayFlags = 0x20000000
	// KCMTextDisplayFlag_scrollDirectionMask: A flag that describes the scrolling direction is set by a two-bit field, obtained from displayFlags using kCMTextDisplayFlag_scrollDirectionMask.
	KCMTextDisplayFlag_scrollDirectionMask CMTextDisplayFlags = 0x180
	// KCMTextDisplayFlag_scrollDirection_bottomToTop: A flag that describes the text is vertically scrolled up (“credits style”), entering from the bottom and leaving towards the top.
	KCMTextDisplayFlag_scrollDirection_bottomToTop CMTextDisplayFlags = 0
	// KCMTextDisplayFlag_scrollDirection_leftToRight: A flag that describes the text is horizontally scrolled, entering from the left and leaving towards the right.
	KCMTextDisplayFlag_scrollDirection_leftToRight CMTextDisplayFlags = 0x180
	// KCMTextDisplayFlag_scrollDirection_rightToLeft: A flag that describes the text is horizontally scrolled (“marquee style”), entering from the right and leaving towards the left.
	KCMTextDisplayFlag_scrollDirection_rightToLeft CMTextDisplayFlags = 0x80
	// KCMTextDisplayFlag_scrollDirection_topToBottom: A flag that describes the text is vertically scrolled down, entering from the top and leaving towards the bottom.
	KCMTextDisplayFlag_scrollDirection_topToBottom CMTextDisplayFlags = 0x100
	// KCMTextDisplayFlag_scrollIn: A flag that describes the text scrolls into the display region.
	KCMTextDisplayFlag_scrollIn CMTextDisplayFlags = 0x20
	// KCMTextDisplayFlag_scrollOut: A flag that describes the text scrolls out of the display region.
	KCMTextDisplayFlag_scrollOut CMTextDisplayFlags = 0x40
	// KCMTextDisplayFlag_writeTextVertically: A flag that describes the text renders vertically.
	KCMTextDisplayFlag_writeTextVertically CMTextDisplayFlags = 0x20000
)

const (
	// KCMTextFormatType_3GText: A type that describes 3GPP text media.
	KCMTextFormatType_3GText CMTextFormatType = 't'<<24 | 'x'<<16 | '3'<<8 | 'g' // 'tx3g'
	// KCMTextFormatType_QTText: A type that describes QuickTime text media.
	KCMTextFormatType_QTText CMTextFormatType = 't'<<24 | 'e'<<16 | 'x'<<8 | 't' // 'text'
)

const (
	// KCMTextJustification_bottom_right: A type that describes bottom justification when specified for vertical justification, right justification for horizontal justification.
	KCMTextJustification_bottom_right CMTextJustificationValue = -1
	// KCMTextJustification_centered: A type that describes center justification (both horizontal and vertical justification).
	KCMTextJustification_centered CMTextJustificationValue = 1
	// KCMTextJustification_left_top: A type that describes left justification when specified for horizontal justification, top justification for vertical justification.
	KCMTextJustification_left_top CMTextJustificationValue = 0
)

const (
	// KCMTimeCodeFormatType_Counter32: 32-bit counter-mode sample.
	KCMTimeCodeFormatType_Counter32 CMTimeCodeFormatType = 'c'<<24 | 'n'<<16 | '3'<<8 | '2' // 'cn32'
	// KCMTimeCodeFormatType_Counter64: 64-bit counter-mode sample.
	KCMTimeCodeFormatType_Counter64 CMTimeCodeFormatType = 'c'<<24 | 'n'<<16 | '6'<<8 | '4' // 'cn64'
	// KCMTimeCodeFormatType_TimeCode32: 32-bit time code sample.
	KCMTimeCodeFormatType_TimeCode32 CMTimeCodeFormatType = 't'<<24 | 'm'<<16 | 'c'<<8 | 'd' // 'tmcd'
	// KCMTimeCodeFormatType_TimeCode64: 64-bit time code sample.
	KCMTimeCodeFormatType_TimeCode64 CMTimeCodeFormatType = 't'<<24 | 'c'<<16 | '6'<<8 | '4' // 'tc64'
)

// See: https://developer.apple.com/documentation/CoreMedia/CMTimeFlags
type CMTimeFlags uint32

const (
	// KCMTimeFlags_HasBeenRounded: A flag that indicates a previous time calculation rounded the result.
	KCMTimeFlags_HasBeenRounded CMTimeFlags = 2
	// KCMTimeFlags_ImpliedValueFlagsMask: A flag that indicates the time is positive or negative infinity, or indefinite.
	KCMTimeFlags_ImpliedValueFlagsMask CMTimeFlags = 28
	// KCMTimeFlags_Indefinite: A flag that indicates the time is indefinite.
	KCMTimeFlags_Indefinite CMTimeFlags = 16
	// KCMTimeFlags_NegativeInfinity: A flag that indicates the time is negative infinity.
	KCMTimeFlags_NegativeInfinity CMTimeFlags = 8
	// KCMTimeFlags_PositiveInfinity: A flag that indicates the time is positive infinity.
	KCMTimeFlags_PositiveInfinity CMTimeFlags = 4
	// KCMTimeFlags_Valid: A flag that indicates a time is valid.
	KCMTimeFlags_Valid CMTimeFlags = 1
)

func (e CMTimeFlags) String() string {
	switch e {
	case KCMTimeFlags_HasBeenRounded:
		return "KCMTimeFlags_HasBeenRounded"
	case KCMTimeFlags_ImpliedValueFlagsMask:
		return "KCMTimeFlags_ImpliedValueFlagsMask"
	case KCMTimeFlags_Indefinite:
		return "KCMTimeFlags_Indefinite"
	case KCMTimeFlags_NegativeInfinity:
		return "KCMTimeFlags_NegativeInfinity"
	case KCMTimeFlags_PositiveInfinity:
		return "KCMTimeFlags_PositiveInfinity"
	case KCMTimeFlags_Valid:
		return "KCMTimeFlags_Valid"
	default:
		return fmt.Sprintf("CMTimeFlags(%d)", e)
	}
}

// See: https://developer.apple.com/documentation/CoreMedia/CMTimeRoundingMethod
type CMTimeRoundingMethod uint32

const (
	// KCMTimeRoundingMethod_Default: The default rounding method.
	KCMTimeRoundingMethod_Default CMTimeRoundingMethod = 1
	// KCMTimeRoundingMethod_QuickTime: Rounds using the QuickTime method.
	KCMTimeRoundingMethod_QuickTime CMTimeRoundingMethod = 4
	// KCMTimeRoundingMethod_RoundAwayFromZero: Rounds away from zero.
	KCMTimeRoundingMethod_RoundAwayFromZero CMTimeRoundingMethod = 3
	// KCMTimeRoundingMethod_RoundHalfAwayFromZero: Rounds half away from zero.
	KCMTimeRoundingMethod_RoundHalfAwayFromZero CMTimeRoundingMethod = 1
	// KCMTimeRoundingMethod_RoundTowardNegativeInfinity: Rounds toward negative infinity.
	KCMTimeRoundingMethod_RoundTowardNegativeInfinity CMTimeRoundingMethod = 6
	// KCMTimeRoundingMethod_RoundTowardPositiveInfinity: Rounds toward positive infinity.
	KCMTimeRoundingMethod_RoundTowardPositiveInfinity CMTimeRoundingMethod = 5
	// KCMTimeRoundingMethod_RoundTowardZero: Rounds toward zero.
	KCMTimeRoundingMethod_RoundTowardZero CMTimeRoundingMethod = 2
)

func (e CMTimeRoundingMethod) String() string {
	switch e {
	case KCMTimeRoundingMethod_Default:
		return "KCMTimeRoundingMethod_Default"
	case KCMTimeRoundingMethod_QuickTime:
		return "KCMTimeRoundingMethod_QuickTime"
	case KCMTimeRoundingMethod_RoundAwayFromZero:
		return "KCMTimeRoundingMethod_RoundAwayFromZero"
	case KCMTimeRoundingMethod_RoundTowardNegativeInfinity:
		return "KCMTimeRoundingMethod_RoundTowardNegativeInfinity"
	case KCMTimeRoundingMethod_RoundTowardPositiveInfinity:
		return "KCMTimeRoundingMethod_RoundTowardPositiveInfinity"
	case KCMTimeRoundingMethod_RoundTowardZero:
		return "KCMTimeRoundingMethod_RoundTowardZero"
	default:
		return fmt.Sprintf("CMTimeRoundingMethod(%d)", e)
	}
}

const (
	// KCMVideoCodecType_422YpCbCr8: A type that identifies a component with the format of Y’CbCr 8-bit 4:2:2 ordered Cb Y’0 Cr Y’1.
	KCMVideoCodecType_422YpCbCr8 CMVideoCodecType = '2'<<24 | 'v'<<16 | 'u'<<8 | 'y' // '2vuy'
	KCMVideoCodecType_AV1        CMVideoCodecType = 'a'<<24 | 'v'<<16 | '0'<<8 | '1' // 'av01'
	// KCMVideoCodecType_Animation: A type that identifies the apple animation format.
	KCMVideoCodecType_Animation CMVideoCodecType = 'r'<<24 | 'l'<<16 | 'e'<<8 | ' ' // 'rle '
	// KCMVideoCodecType_AppleProRes422: A type that identifies the Apple ProRes 422 format.
	KCMVideoCodecType_AppleProRes422 CMVideoCodecType = 'a'<<24 | 'p'<<16 | 'c'<<8 | 'n' // 'apcn'
	// KCMVideoCodecType_AppleProRes422HQ: A type that identifies the Apple ProRes 422 HQ format.
	KCMVideoCodecType_AppleProRes422HQ CMVideoCodecType = 'a'<<24 | 'p'<<16 | 'c'<<8 | 'h' // 'apch'
	// KCMVideoCodecType_AppleProRes422LT: A type that identifies the Apple ProRes 422 LT format.
	KCMVideoCodecType_AppleProRes422LT CMVideoCodecType = 'a'<<24 | 'p'<<16 | 'c'<<8 | 's' // 'apcs'
	// KCMVideoCodecType_AppleProRes422Proxy: A type that identifies the Apple ProRes 422 proxy format.
	KCMVideoCodecType_AppleProRes422Proxy CMVideoCodecType = 'a'<<24 | 'p'<<16 | 'c'<<8 | 'o' // 'apco'
	// KCMVideoCodecType_AppleProRes4444: A type that identifies the Apple ProRes 4444 format.
	KCMVideoCodecType_AppleProRes4444 CMVideoCodecType = 'a'<<24 | 'p'<<16 | '4'<<8 | 'h' // 'ap4h'
	// KCMVideoCodecType_AppleProRes4444XQ: A type that identifies the Apple ProRes 4444 XQ format.
	KCMVideoCodecType_AppleProRes4444XQ CMVideoCodecType = 'a'<<24 | 'p'<<16 | '4'<<8 | 'x' // 'ap4x'
	// KCMVideoCodecType_AppleProResRAW: A type that identifies the Apple ProRes RAW format.
	KCMVideoCodecType_AppleProResRAW CMVideoCodecType = 'a'<<24 | 'p'<<16 | 'r'<<8 | 'n' // 'aprn'
	// KCMVideoCodecType_AppleProResRAWHQ: A type that identifies the Apple ProRes RAW HQ format.
	KCMVideoCodecType_AppleProResRAWHQ CMVideoCodecType = 'a'<<24 | 'p'<<16 | 'r'<<8 | 'h' // 'aprh'
	// KCMVideoCodecType_Cinepak: A type that identifies the cinepak format.
	KCMVideoCodecType_Cinepak CMVideoCodecType = 'c'<<24 | 'v'<<16 | 'i'<<8 | 'd' // 'cvid'
	// KCMVideoCodecType_DVCNTSC: A type that identifies the DV NTSC format.
	KCMVideoCodecType_DVCNTSC CMVideoCodecType = 'd'<<24 | 'v'<<16 | 'c'<<8 | ' ' // 'dvc '
	// KCMVideoCodecType_DVCPAL: A type that identifies the DV PAL format.
	KCMVideoCodecType_DVCPAL CMVideoCodecType = 'd'<<24 | 'v'<<16 | 'c'<<8 | 'p' // 'dvcp'
	// KCMVideoCodecType_DVCPROHD1080i50: A type that identifies the Panasonic DVCPro-HD 1080i50 format.
	KCMVideoCodecType_DVCPROHD1080i50 CMVideoCodecType = 'd'<<24 | 'v'<<16 | 'h'<<8 | '5' // 'dvh5'
	// KCMVideoCodecType_DVCPROHD1080i60: A type that identifies the Panasonic DVCPro-HD 1080i60 format.
	KCMVideoCodecType_DVCPROHD1080i60 CMVideoCodecType = 'd'<<24 | 'v'<<16 | 'h'<<8 | '6' // 'dvh6'
	// KCMVideoCodecType_DVCPROHD1080p25: A type that identifies the Panasonic DVCPro-HD 1080p25 format.
	KCMVideoCodecType_DVCPROHD1080p25 CMVideoCodecType = 'd'<<24 | 'v'<<16 | 'h'<<8 | '2' // 'dvh2'
	// KCMVideoCodecType_DVCPROHD1080p30: A type that identifies the Panasonic DVCPro-HD 1080p30 format.
	KCMVideoCodecType_DVCPROHD1080p30 CMVideoCodecType = 'd'<<24 | 'v'<<16 | 'h'<<8 | '3' // 'dvh3'
	// KCMVideoCodecType_DVCPROHD720p50: A type that identifies the Panasonic DVCPro-HD 720p50 format.
	KCMVideoCodecType_DVCPROHD720p50 CMVideoCodecType = 'd'<<24 | 'v'<<16 | 'h'<<8 | 'q' // 'dvhq'
	// KCMVideoCodecType_DVCPROHD720p60: A type that identifies the Panasonic DVCPro-HD 720p60 format.
	KCMVideoCodecType_DVCPROHD720p60 CMVideoCodecType = 'd'<<24 | 'v'<<16 | 'h'<<8 | 'p' // 'dvhp'
	// KCMVideoCodecType_DVCPro50NTSC: A type that identifies the Panasonic DVCPro-50 NTSC format.
	KCMVideoCodecType_DVCPro50NTSC CMVideoCodecType = 'd'<<24 | 'v'<<16 | '5'<<8 | 'n' // 'dv5n'
	// KCMVideoCodecType_DVCPro50PAL: A type that identifies the Panasonic DVCPro-50 PAL format.
	KCMVideoCodecType_DVCPro50PAL CMVideoCodecType = 'd'<<24 | 'v'<<16 | '5'<<8 | 'p' // 'dv5p'
	// KCMVideoCodecType_DVCProPAL: A type that identifies the Panasonic DVCPro PAL format.
	KCMVideoCodecType_DVCProPAL CMVideoCodecType = 'd'<<24 | 'v'<<16 | 'p'<<8 | 'p' // 'dvpp'
	// KCMVideoCodecType_DepthHEVC: A type that identifies the depth HEVC format.
	KCMVideoCodecType_DepthHEVC CMVideoCodecType = 'd'<<24 | 'e'<<16 | 'p'<<8 | 'h' // 'deph'
	// KCMVideoCodecType_DisparityHEVC: A type that identifies the disparity HEVC format.
	KCMVideoCodecType_DisparityHEVC CMVideoCodecType = 'd'<<24 | 'i'<<16 | 's'<<8 | 'h' // 'dish'
	// KCMVideoCodecType_DolbyVisionHEVC: A type that identifies the Dolby Vision HEVC format.
	KCMVideoCodecType_DolbyVisionHEVC CMVideoCodecType = 'd'<<24 | 'v'<<16 | 'h'<<8 | '1' // 'dvh1'
	// KCMVideoCodecType_H263: A type that identifies the ITU-T H.263 format.
	KCMVideoCodecType_H263 CMVideoCodecType = 'h'<<24 | '2'<<16 | '6'<<8 | '3' // 'h263'
	// KCMVideoCodecType_H264: A type that identifies the ITU-T H.264 format.
	KCMVideoCodecType_H264 CMVideoCodecType = 'a'<<24 | 'v'<<16 | 'c'<<8 | '1' // 'avc1'
	// KCMVideoCodecType_HEVC: A type that identifies the ITU-T HEVC format.
	KCMVideoCodecType_HEVC CMVideoCodecType = 'h'<<24 | 'v'<<16 | 'c'<<8 | '1' // 'hvc1'
	// KCMVideoCodecType_HEVCWithAlpha: A type that identifies the HEVC format with alpha support.
	KCMVideoCodecType_HEVCWithAlpha CMVideoCodecType = 'm'<<24 | 'u'<<16 | 'x'<<8 | 'a' // 'muxa'
	// KCMVideoCodecType_JPEG: A type that identifies the Joint Photographic Experts Group (JPEG) format.
	KCMVideoCodecType_JPEG CMVideoCodecType = 'j'<<24 | 'p'<<16 | 'e'<<8 | 'g' // 'jpeg'
	// KCMVideoCodecType_JPEG_OpenDML: A type that identifies the JPEG format with Open-DML extensions.
	KCMVideoCodecType_JPEG_OpenDML CMVideoCodecType = 'd'<<24 | 'm'<<16 | 'b'<<8 | '1' // 'dmb1'
	KCMVideoCodecType_JPEG_XL      CMVideoCodecType = 'j'<<24 | 'x'<<16 | 'l'<<8 | 'c' // 'jxlc'
	// KCMVideoCodecType_MPEG1Video: A type that identifies the MPEG-1 video format.
	KCMVideoCodecType_MPEG1Video CMVideoCodecType = 'm'<<24 | 'p'<<16 | '1'<<8 | 'v' // 'mp1v'
	// KCMVideoCodecType_MPEG2Video: A type that identifies the MPEG-2 video format.
	KCMVideoCodecType_MPEG2Video CMVideoCodecType = 'm'<<24 | 'p'<<16 | '2'<<8 | 'v' // 'mp2v'
	// KCMVideoCodecType_MPEG4Video: A type that identifies the Moving Picture Experts Group (MPEG) MPEG-4 Part 2 video format.
	KCMVideoCodecType_MPEG4Video CMVideoCodecType = 'm'<<24 | 'p'<<16 | '4'<<8 | 'v' // 'mp4v'
	// KCMVideoCodecType_SorensonVideo: A type that identifies the sorenson video format.
	KCMVideoCodecType_SorensonVideo CMVideoCodecType = 'S'<<24 | 'V'<<16 | 'Q'<<8 | '1' // 'SVQ1'
	// KCMVideoCodecType_SorensonVideo3: A type that identifies the sorenson 3 video format.
	KCMVideoCodecType_SorensonVideo3 CMVideoCodecType = 'S'<<24 | 'V'<<16 | 'Q'<<8 | '3' // 'SVQ3'
	// KCMVideoCodecType_VP9: A type that identifies the VP9 format.
	KCMVideoCodecType_VP9 CMVideoCodecType = 'v'<<24 | 'p'<<16 | '0'<<8 | '9' // 'vp09'
)

type KCMBlockBuffer int32

const (
	// KCMBlockBufferBadCustomBlockSourceErr: An error code that indicates the custom block source is invalid.
	KCMBlockBufferBadCustomBlockSourceErr KCMBlockBuffer = -12702
	// KCMBlockBufferBadLengthParameterErr: An error code that indicates the block length is zero or doesn’t equal the size of the memory block.
	KCMBlockBufferBadLengthParameterErr KCMBlockBuffer = -12704
	// KCMBlockBufferBadOffsetParameterErr: An error code that indicates the offset doesn’t point to the location of data in the memory block.
	KCMBlockBufferBadOffsetParameterErr KCMBlockBuffer = -12703
	// KCMBlockBufferBadPointerParameterErr: An error code that indicates the block buffer reference is invalid.
	KCMBlockBufferBadPointerParameterErr KCMBlockBuffer = -12705
	// KCMBlockBufferBlockAllocationFailedErr: An error code that indicates the block allocator failed to allocate a memory block.
	KCMBlockBufferBlockAllocationFailedErr KCMBlockBuffer = -12701
	// KCMBlockBufferEmptyBBufErr: An error code that indicates the block buffer is empty.
	KCMBlockBufferEmptyBBufErr KCMBlockBuffer = -12706
	// KCMBlockBufferInsufficientSpaceErr: An error code that indicates the system failed to create a new buffer because of insufficient space at the buffer out location.
	KCMBlockBufferInsufficientSpaceErr KCMBlockBuffer = -12708
	// KCMBlockBufferNoErr: A code that indicates the system successfully created a block buffer with no errors.
	KCMBlockBufferNoErr KCMBlockBuffer = 0
	// KCMBlockBufferStructureAllocationFailedErr: An error code that indicates the structure allocator failed to allocate a block buffer.
	KCMBlockBufferStructureAllocationFailedErr KCMBlockBuffer = -12700
	// KCMBlockBufferUnallocatedBlockErr: An error code that indicates the system encountered an unallocated memory block.
	KCMBlockBufferUnallocatedBlockErr KCMBlockBuffer = -12707
)

func (e KCMBlockBuffer) String() string {
	switch e {
	case KCMBlockBufferBadCustomBlockSourceErr:
		return "KCMBlockBufferBadCustomBlockSourceErr"
	case KCMBlockBufferBadLengthParameterErr:
		return "KCMBlockBufferBadLengthParameterErr"
	case KCMBlockBufferBadOffsetParameterErr:
		return "KCMBlockBufferBadOffsetParameterErr"
	case KCMBlockBufferBadPointerParameterErr:
		return "KCMBlockBufferBadPointerParameterErr"
	case KCMBlockBufferBlockAllocationFailedErr:
		return "KCMBlockBufferBlockAllocationFailedErr"
	case KCMBlockBufferEmptyBBufErr:
		return "KCMBlockBufferEmptyBBufErr"
	case KCMBlockBufferInsufficientSpaceErr:
		return "KCMBlockBufferInsufficientSpaceErr"
	case KCMBlockBufferNoErr:
		return "KCMBlockBufferNoErr"
	case KCMBlockBufferStructureAllocationFailedErr:
		return "KCMBlockBufferStructureAllocationFailedErr"
	case KCMBlockBufferUnallocatedBlockErr:
		return "KCMBlockBufferUnallocatedBlockErr"
	default:
		return fmt.Sprintf("KCMBlockBuffer(%d)", e)
	}
}

// Error implements the error interface for [KCMBlockBuffer].
func (e KCMBlockBuffer) Error() string {
	return e.String()
}

// Err returns nil if e is [KCMBlockBufferNoErr], or e as a Go error otherwise.
func (e KCMBlockBuffer) Err() error {
	if e == KCMBlockBufferNoErr {
		return nil
	}
	return e
}

type KCMBlockBufferCustomBlockSource uint32

const (
	// KCMBlockBufferCustomBlockSourceVersion: The value is the block source version.
	KCMBlockBufferCustomBlockSourceVersion KCMBlockBufferCustomBlockSource = 0
)

func (e KCMBlockBufferCustomBlockSource) String() string {
	switch e {
	case KCMBlockBufferCustomBlockSourceVersion:
		return "KCMBlockBufferCustomBlockSourceVersion"
	default:
		return fmt.Sprintf("KCMBlockBufferCustomBlockSource(%d)", e)
	}
}

type KCMBufferQueueError int32

const (
	// KCMBufferQueueError_AllocationFailed: The system failed to allocate memory.
	KCMBufferQueueError_AllocationFailed KCMBufferQueueError = -12760
	// KCMBufferQueueError_BadTriggerDuration: You specified an invalid trigger duration.
	KCMBufferQueueError_BadTriggerDuration KCMBufferQueueError = -12765
	// KCMBufferQueueError_CannotModifyQueueFromTriggerCallback: A trigger callback attempted to modify a queue.
	KCMBufferQueueError_CannotModifyQueueFromTriggerCallback KCMBufferQueueError = -12766
	// KCMBufferQueueError_EnqueueAfterEndOfData: You attempted to enqueue a buffer on a queue that disallows it.
	KCMBufferQueueError_EnqueueAfterEndOfData KCMBufferQueueError = -12763
	// KCMBufferQueueError_InvalidBuffer: A buffer validation callback rejected the buffer.
	KCMBufferQueueError_InvalidBuffer KCMBufferQueueError = -12769
	// KCMBufferQueueError_InvalidCMBufferCallbacksStruct: The format of a callbacks structure isn’t correct.
	KCMBufferQueueError_InvalidCMBufferCallbacksStruct KCMBufferQueueError = -12762
	// KCMBufferQueueError_InvalidTriggerCondition: You specified an invalid trigger condition.
	KCMBufferQueueError_InvalidTriggerCondition KCMBufferQueueError = -12767
	// KCMBufferQueueError_InvalidTriggerToken: You specified a trigger token that isn’t a trigger currently associated with this queue.
	KCMBufferQueueError_InvalidTriggerToken KCMBufferQueueError = -12768
	// KCMBufferQueueError_QueueIsFull: You attempted to enqueue a buffer on a queue that’s full.
	KCMBufferQueueError_QueueIsFull KCMBufferQueueError = -12764
	// KCMBufferQueueError_RequiredParameterMissing: You failed to provide a valid value for a required parameter.
	KCMBufferQueueError_RequiredParameterMissing KCMBufferQueueError = -12761
)

func (e KCMBufferQueueError) String() string {
	switch e {
	case KCMBufferQueueError_AllocationFailed:
		return "KCMBufferQueueError_AllocationFailed"
	case KCMBufferQueueError_BadTriggerDuration:
		return "KCMBufferQueueError_BadTriggerDuration"
	case KCMBufferQueueError_CannotModifyQueueFromTriggerCallback:
		return "KCMBufferQueueError_CannotModifyQueueFromTriggerCallback"
	case KCMBufferQueueError_EnqueueAfterEndOfData:
		return "KCMBufferQueueError_EnqueueAfterEndOfData"
	case KCMBufferQueueError_InvalidBuffer:
		return "KCMBufferQueueError_InvalidBuffer"
	case KCMBufferQueueError_InvalidCMBufferCallbacksStruct:
		return "KCMBufferQueueError_InvalidCMBufferCallbacksStruct"
	case KCMBufferQueueError_InvalidTriggerCondition:
		return "KCMBufferQueueError_InvalidTriggerCondition"
	case KCMBufferQueueError_InvalidTriggerToken:
		return "KCMBufferQueueError_InvalidTriggerToken"
	case KCMBufferQueueError_QueueIsFull:
		return "KCMBufferQueueError_QueueIsFull"
	case KCMBufferQueueError_RequiredParameterMissing:
		return "KCMBufferQueueError_RequiredParameterMissing"
	default:
		return fmt.Sprintf("KCMBufferQueueError(%d)", e)
	}
}

type KCMClockError int32

const (
	// KCMClockError_AllocationFailed: A clock error that indicates the memory allocation fails.
	KCMClockError_AllocationFailed KCMClockError = -12747
	// KCMClockError_InvalidParameter: A clock error that indicates a parameter isn’t valid.
	KCMClockError_InvalidParameter KCMClockError = -12746
	// KCMClockError_MissingRequiredParameter: A clock error that indicates a parameter is missing.
	KCMClockError_MissingRequiredParameter KCMClockError = -12745
	// KCMClockError_UnsupportedOperation: A clock error that indicates the operation isn’t supported.
	KCMClockError_UnsupportedOperation KCMClockError = -12756
)

func (e KCMClockError) String() string {
	switch e {
	case KCMClockError_AllocationFailed:
		return "KCMClockError_AllocationFailed"
	case KCMClockError_InvalidParameter:
		return "KCMClockError_InvalidParameter"
	case KCMClockError_MissingRequiredParameter:
		return "KCMClockError_MissingRequiredParameter"
	case KCMClockError_UnsupportedOperation:
		return "KCMClockError_UnsupportedOperation"
	default:
		return fmt.Sprintf("KCMClockError(%d)", e)
	}
}

type KCMFormatDescriptionBridgeError int32

const (
	// KCMFormatDescriptionBridgeError_AllocationFailed: A bridge error that indicates when an allocation fails.
	KCMFormatDescriptionBridgeError_AllocationFailed KCMFormatDescriptionBridgeError = -12713
	// KCMFormatDescriptionBridgeError_IncompatibleFormatDescription: A bridge error that indicates the format description has an unknown format.
	KCMFormatDescriptionBridgeError_IncompatibleFormatDescription KCMFormatDescriptionBridgeError = -12716
	// KCMFormatDescriptionBridgeError_InvalidFormatDescription: A bridge error that indicates the format description isn’t valid.
	KCMFormatDescriptionBridgeError_InvalidFormatDescription KCMFormatDescriptionBridgeError = -12715
	// KCMFormatDescriptionBridgeError_InvalidParameter: A bridge error that indicates that the function recieves an empty value for a parameter it requires.
	KCMFormatDescriptionBridgeError_InvalidParameter KCMFormatDescriptionBridgeError = -12712
	// KCMFormatDescriptionBridgeError_InvalidSerializedSampleDescription: A bridge error that indicates that the sample isn’t valid.
	KCMFormatDescriptionBridgeError_InvalidSerializedSampleDescription KCMFormatDescriptionBridgeError = -12714
	// KCMFormatDescriptionBridgeError_InvalidSlice: A bridge error that indicates the slice isn’t valid.
	KCMFormatDescriptionBridgeError_InvalidSlice KCMFormatDescriptionBridgeError = -12719
	// KCMFormatDescriptionBridgeError_UnsupportedSampleDescriptionFlavor: A bridge error that indicates the sample isn’t supported for the format flavor you specify.
	KCMFormatDescriptionBridgeError_UnsupportedSampleDescriptionFlavor KCMFormatDescriptionBridgeError = -12717
)

func (e KCMFormatDescriptionBridgeError) String() string {
	switch e {
	case KCMFormatDescriptionBridgeError_AllocationFailed:
		return "KCMFormatDescriptionBridgeError_AllocationFailed"
	case KCMFormatDescriptionBridgeError_IncompatibleFormatDescription:
		return "KCMFormatDescriptionBridgeError_IncompatibleFormatDescription"
	case KCMFormatDescriptionBridgeError_InvalidFormatDescription:
		return "KCMFormatDescriptionBridgeError_InvalidFormatDescription"
	case KCMFormatDescriptionBridgeError_InvalidParameter:
		return "KCMFormatDescriptionBridgeError_InvalidParameter"
	case KCMFormatDescriptionBridgeError_InvalidSerializedSampleDescription:
		return "KCMFormatDescriptionBridgeError_InvalidSerializedSampleDescription"
	case KCMFormatDescriptionBridgeError_InvalidSlice:
		return "KCMFormatDescriptionBridgeError_InvalidSlice"
	case KCMFormatDescriptionBridgeError_UnsupportedSampleDescriptionFlavor:
		return "KCMFormatDescriptionBridgeError_UnsupportedSampleDescriptionFlavor"
	default:
		return fmt.Sprintf("KCMFormatDescriptionBridgeError(%d)", e)
	}
}

type KCMFormatDescriptionError int32

const (
	// KCMFormatDescriptionError_AllocationFailed: An error that indicates when an allocation fails.
	KCMFormatDescriptionError_AllocationFailed KCMFormatDescriptionError = -12711
	// KCMFormatDescriptionError_InvalidParameter: An error that indicates that the function recieves an empty value for a parameter it requires.
	KCMFormatDescriptionError_InvalidParameter KCMFormatDescriptionError = -12710
	// KCMFormatDescriptionError_ValueNotAvailable: An error that indicates the format description doesn’t contain the value you request.
	KCMFormatDescriptionError_ValueNotAvailable KCMFormatDescriptionError = -12718
)

func (e KCMFormatDescriptionError) String() string {
	switch e {
	case KCMFormatDescriptionError_AllocationFailed:
		return "KCMFormatDescriptionError_AllocationFailed"
	case KCMFormatDescriptionError_InvalidParameter:
		return "KCMFormatDescriptionError_InvalidParameter"
	case KCMFormatDescriptionError_ValueNotAvailable:
		return "KCMFormatDescriptionError_ValueNotAvailable"
	default:
		return fmt.Sprintf("KCMFormatDescriptionError(%d)", e)
	}
}

type KCMMPEG2VideoProfile int32

const (
	// KCMMPEG2VideoProfile_HDV_1080i50: A profile that represents the Apple Intermediate Codec HDV 1080i50 format.
	KCMMPEG2VideoProfile_HDV_1080i50 KCMMPEG2VideoProfile = 'h'<<24 | 'd'<<16 | 'v'<<8 | '3' // 'hdv3'
	// KCMMPEG2VideoProfile_HDV_1080i60: A profile that represents the Apple Intermediate Codec HDV 1080i60 format.
	KCMMPEG2VideoProfile_HDV_1080i60 KCMMPEG2VideoProfile = 'h'<<24 | 'd'<<16 | 'v'<<8 | '2' // 'hdv2'
	// KCMMPEG2VideoProfile_HDV_1080p24: A profile that represents the Apple ProRes 422 codec HDV 1080p24 format.
	KCMMPEG2VideoProfile_HDV_1080p24 KCMMPEG2VideoProfile = 'h'<<24 | 'd'<<16 | 'v'<<8 | '6' // 'hdv6'
	// KCMMPEG2VideoProfile_HDV_1080p25: A profile that represents the HDV 1080p25 format.
	KCMMPEG2VideoProfile_HDV_1080p25 KCMMPEG2VideoProfile = 'h'<<24 | 'd'<<16 | 'v'<<8 | '7' // 'hdv7'
	// KCMMPEG2VideoProfile_HDV_1080p30: A profile that represents the HDV 1080p30 format.
	KCMMPEG2VideoProfile_HDV_1080p30 KCMMPEG2VideoProfile = 'h'<<24 | 'd'<<16 | 'v'<<8 | '8' // 'hdv8'
	// KCMMPEG2VideoProfile_HDV_720p24: A profile that represents the HDV 720p24 format.
	KCMMPEG2VideoProfile_HDV_720p24 KCMMPEG2VideoProfile = 'h'<<24 | 'd'<<16 | 'v'<<8 | '4' // 'hdv4'
	// KCMMPEG2VideoProfile_HDV_720p25: A profile that represents the HDV_720p25 format.
	KCMMPEG2VideoProfile_HDV_720p25 KCMMPEG2VideoProfile = 'h'<<24 | 'd'<<16 | 'v'<<8 | '5' // 'hdv5'
	// KCMMPEG2VideoProfile_HDV_720p30: A profile that represents the Apple Intermediate Codec HDV 720p30 format.
	KCMMPEG2VideoProfile_HDV_720p30 KCMMPEG2VideoProfile = 'h'<<24 | 'd'<<16 | 'v'<<8 | '1' // 'hdv1'
	// KCMMPEG2VideoProfile_HDV_720p50: A profile that represents the HDV 720p50 format.
	KCMMPEG2VideoProfile_HDV_720p50 KCMMPEG2VideoProfile = 'h'<<24 | 'd'<<16 | 'v'<<8 | 'a' // 'hdva'
	// KCMMPEG2VideoProfile_HDV_720p60: A profile that represents the HDV 720p60 format.
	KCMMPEG2VideoProfile_HDV_720p60 KCMMPEG2VideoProfile = 'h'<<24 | 'd'<<16 | 'v'<<8 | '9' // 'hdv9'
	// KCMMPEG2VideoProfile_XDCAM_EX_1080i50_VBR35: A profile that represents the XDCAM EX 1080i50 HQ video format with HQ 35 Mbps bit rate.
	KCMMPEG2VideoProfile_XDCAM_EX_1080i50_VBR35 KCMMPEG2VideoProfile = 'x'<<24 | 'd'<<16 | 'v'<<8 | 'c' // 'xdvc'
	// KCMMPEG2VideoProfile_XDCAM_EX_1080i60_VBR35: A profile that represents the XDCAM EX 1080i60 HQ video format with 35 Mbps bit rate.
	KCMMPEG2VideoProfile_XDCAM_EX_1080i60_VBR35 KCMMPEG2VideoProfile = 'x'<<24 | 'd'<<16 | 'v'<<8 | 'b' // 'xdvb'
	// KCMMPEG2VideoProfile_XDCAM_EX_1080p24_VBR35: A profile that represents the XDCAM EX 1080p24 HQ video format with HQ 35 Mbps bit rate.
	KCMMPEG2VideoProfile_XDCAM_EX_1080p24_VBR35 KCMMPEG2VideoProfile = 'x'<<24 | 'd'<<16 | 'v'<<8 | 'd' // 'xdvd'
	// KCMMPEG2VideoProfile_XDCAM_EX_1080p25_VBR35: A profile that represents the XDCAM EX 1080p25 HQ video format with 35 Mbps bit rate.
	KCMMPEG2VideoProfile_XDCAM_EX_1080p25_VBR35 KCMMPEG2VideoProfile = 'x'<<24 | 'd'<<16 | 'v'<<8 | 'e' // 'xdve'
	// KCMMPEG2VideoProfile_XDCAM_EX_1080p30_VBR35: A profile that represents the XDCAM EX 1080p30 HQ video format with 35 Mbps bit rate.
	KCMMPEG2VideoProfile_XDCAM_EX_1080p30_VBR35 KCMMPEG2VideoProfile = 'x'<<24 | 'd'<<16 | 'v'<<8 | 'f' // 'xdvf'
	// KCMMPEG2VideoProfile_XDCAM_EX_720p24_VBR35: A profile that represents the XDCAM EX 720p24 video HQ format with 35 Mbps bit rate.
	KCMMPEG2VideoProfile_XDCAM_EX_720p24_VBR35 KCMMPEG2VideoProfile = 'x'<<24 | 'd'<<16 | 'v'<<8 | '4' // 'xdv4'
	// KCMMPEG2VideoProfile_XDCAM_EX_720p25_VBR35: A profile that represents the XDCAM EX 720p25 video HQ format with 35 Mbps bit rate.
	KCMMPEG2VideoProfile_XDCAM_EX_720p25_VBR35 KCMMPEG2VideoProfile = 'x'<<24 | 'd'<<16 | 'v'<<8 | '5' // 'xdv5'
	// KCMMPEG2VideoProfile_XDCAM_EX_720p30_VBR35: A profile that represents the XDCAM EX 720p30 video HQ format with 35 Mbps bit rate .
	KCMMPEG2VideoProfile_XDCAM_EX_720p30_VBR35 KCMMPEG2VideoProfile = 'x'<<24 | 'd'<<16 | 'v'<<8 | '1' // 'xdv1'
	// KCMMPEG2VideoProfile_XDCAM_EX_720p50_VBR35: A profile that represents the XDCAM EX 720p50 HQ video format with 35 Mbps bit rate.
	KCMMPEG2VideoProfile_XDCAM_EX_720p50_VBR35 KCMMPEG2VideoProfile = 'x'<<24 | 'd'<<16 | 'v'<<8 | 'a' // 'xdva'
	// KCMMPEG2VideoProfile_XDCAM_EX_720p60_VBR35: A profile that represents the XDCAM EX 720p60 HQ video format with 35 Mbps bit rate.
	KCMMPEG2VideoProfile_XDCAM_EX_720p60_VBR35 KCMMPEG2VideoProfile = 'x'<<24 | 'd'<<16 | 'v'<<8 | '9' // 'xdv9'
	// KCMMPEG2VideoProfile_XDCAM_HD422_1080i50_CBR50: A profile that represents the XDCAM HD422 1080i50 video format with 50 Mbps bit rate.
	KCMMPEG2VideoProfile_XDCAM_HD422_1080i50_CBR50 KCMMPEG2VideoProfile = 'x'<<24 | 'd'<<16 | '5'<<8 | 'c' // 'xd5c'
	// KCMMPEG2VideoProfile_XDCAM_HD422_1080i60_CBR50: A profile that represents the XDCAM HD422 1080i60 video format with 50 Mbps bit rate.
	KCMMPEG2VideoProfile_XDCAM_HD422_1080i60_CBR50 KCMMPEG2VideoProfile = 'x'<<24 | 'd'<<16 | '5'<<8 | 'b' // 'xd5b'
	// KCMMPEG2VideoProfile_XDCAM_HD422_1080p24_CBR50: A profile that represents the XDCAM HD422 1080p24 video format with 50 Mbps bit rate.
	KCMMPEG2VideoProfile_XDCAM_HD422_1080p24_CBR50 KCMMPEG2VideoProfile = 'x'<<24 | 'd'<<16 | '5'<<8 | 'd' // 'xd5d'
	// KCMMPEG2VideoProfile_XDCAM_HD422_1080p25_CBR50: A profile that represents the XDCAM HD422 1080p25 video format with 50 Mbps bit rate.
	KCMMPEG2VideoProfile_XDCAM_HD422_1080p25_CBR50 KCMMPEG2VideoProfile = 'x'<<24 | 'd'<<16 | '5'<<8 | 'e' // 'xd5e'
	// KCMMPEG2VideoProfile_XDCAM_HD422_1080p30_CBR50: A profile that represents the XDCAM HD422 1080p30 video format with 50 Mbps bit rate.
	KCMMPEG2VideoProfile_XDCAM_HD422_1080p30_CBR50 KCMMPEG2VideoProfile = 'x'<<24 | 'd'<<16 | '5'<<8 | 'f' // 'xd5f'
	// KCMMPEG2VideoProfile_XDCAM_HD422_540p: A profile that represents the XDCAM HD422 540 video format.
	KCMMPEG2VideoProfile_XDCAM_HD422_540p KCMMPEG2VideoProfile = 'x'<<24 | 'd'<<16 | 'h'<<8 | '2' // 'xdh2'
	// KCMMPEG2VideoProfile_XDCAM_HD422_720p24_CBR50: A profile that represents the XDCAM HD 422 720p24 video format.
	KCMMPEG2VideoProfile_XDCAM_HD422_720p24_CBR50 KCMMPEG2VideoProfile = 'x'<<24 | 'd'<<16 | '5'<<8 | '4' // 'xd54'
	// KCMMPEG2VideoProfile_XDCAM_HD422_720p25_CBR50: A profile that represents the XDCAM HD 422 720p25 video format.
	KCMMPEG2VideoProfile_XDCAM_HD422_720p25_CBR50 KCMMPEG2VideoProfile = 'x'<<24 | 'd'<<16 | '5'<<8 | '5' // 'xd55'
	// KCMMPEG2VideoProfile_XDCAM_HD422_720p30_CBR50: A profile that represents the XDCAM HD 422 720p30 video format.
	KCMMPEG2VideoProfile_XDCAM_HD422_720p30_CBR50 KCMMPEG2VideoProfile = 'x'<<24 | 'd'<<16 | '5'<<8 | '1' // 'xd51'
	// KCMMPEG2VideoProfile_XDCAM_HD422_720p50_CBR50: A profile that represents the XDCAM HD422 720p50 video format with 50 Mbps bit rate.
	KCMMPEG2VideoProfile_XDCAM_HD422_720p50_CBR50 KCMMPEG2VideoProfile = 'x'<<24 | 'd'<<16 | '5'<<8 | 'a' // 'xd5a'
	// KCMMPEG2VideoProfile_XDCAM_HD422_720p60_CBR50: A profile that represents the XDCAM HD422 720p60 video format with 50 Mbps bit rate.
	KCMMPEG2VideoProfile_XDCAM_HD422_720p60_CBR50 KCMMPEG2VideoProfile = 'x'<<24 | 'd'<<16 | '5'<<8 | '9' // 'xd59'
	// KCMMPEG2VideoProfile_XDCAM_HD_1080i50_VBR35: A profile that represents the XDCAM HD 1080i50 video HQ format with 35 Mbps bit rate.
	KCMMPEG2VideoProfile_XDCAM_HD_1080i50_VBR35 KCMMPEG2VideoProfile = 'x'<<24 | 'd'<<16 | 'v'<<8 | '3' // 'xdv3'
	// KCMMPEG2VideoProfile_XDCAM_HD_1080i60_VBR35: A profile that represents the XDCAM HD 1080i60 video HQ format with 35 Mbps bit rate.
	KCMMPEG2VideoProfile_XDCAM_HD_1080i60_VBR35 KCMMPEG2VideoProfile = 'x'<<24 | 'd'<<16 | 'v'<<8 | '2' // 'xdv2'
	// KCMMPEG2VideoProfile_XDCAM_HD_1080p24_VBR35: A profile that represents the XDCAM HD 1080p24 video HQ format with 35 Mbps bit rate.
	KCMMPEG2VideoProfile_XDCAM_HD_1080p24_VBR35 KCMMPEG2VideoProfile = 'x'<<24 | 'd'<<16 | 'v'<<8 | '6' // 'xdv6'
	// KCMMPEG2VideoProfile_XDCAM_HD_1080p25_VBR35: A profile that represents the XDCAM HD 1080p25 video HQ format with 35 Mbps bit rate.
	KCMMPEG2VideoProfile_XDCAM_HD_1080p25_VBR35 KCMMPEG2VideoProfile = 'x'<<24 | 'd'<<16 | 'v'<<8 | '7' // 'xdv7'
	// KCMMPEG2VideoProfile_XDCAM_HD_1080p30_VBR35: A profile that represents the DCAM HD 1080p30 video HQ format with 35 Mbps bit rate.
	KCMMPEG2VideoProfile_XDCAM_HD_1080p30_VBR35 KCMMPEG2VideoProfile = 'x'<<24 | 'd'<<16 | 'v'<<8 | '8' // 'xdv8'
	// KCMMPEG2VideoProfile_XDCAM_HD_540p: A profile that represents the XDCAM HD 540p video format.
	KCMMPEG2VideoProfile_XDCAM_HD_540p KCMMPEG2VideoProfile = 'x'<<24 | 'd'<<16 | 'h'<<8 | 'd' // 'xdhd'
	// KCMMPEG2VideoProfile_XF: A profile that represents the XF video format.
	KCMMPEG2VideoProfile_XF KCMMPEG2VideoProfile = 'x'<<24 | 'f'<<16 | 'z'<<8 | '1' // 'xfz1'
)

func (e KCMMPEG2VideoProfile) String() string {
	switch e {
	case KCMMPEG2VideoProfile_HDV_1080i50:
		return "KCMMPEG2VideoProfile_HDV_1080i50"
	case KCMMPEG2VideoProfile_HDV_1080i60:
		return "KCMMPEG2VideoProfile_HDV_1080i60"
	case KCMMPEG2VideoProfile_HDV_1080p24:
		return "KCMMPEG2VideoProfile_HDV_1080p24"
	case KCMMPEG2VideoProfile_HDV_1080p25:
		return "KCMMPEG2VideoProfile_HDV_1080p25"
	case KCMMPEG2VideoProfile_HDV_1080p30:
		return "KCMMPEG2VideoProfile_HDV_1080p30"
	case KCMMPEG2VideoProfile_HDV_720p24:
		return "KCMMPEG2VideoProfile_HDV_720p24"
	case KCMMPEG2VideoProfile_HDV_720p25:
		return "KCMMPEG2VideoProfile_HDV_720p25"
	case KCMMPEG2VideoProfile_HDV_720p30:
		return "KCMMPEG2VideoProfile_HDV_720p30"
	case KCMMPEG2VideoProfile_HDV_720p50:
		return "KCMMPEG2VideoProfile_HDV_720p50"
	case KCMMPEG2VideoProfile_HDV_720p60:
		return "KCMMPEG2VideoProfile_HDV_720p60"
	case KCMMPEG2VideoProfile_XDCAM_EX_1080i50_VBR35:
		return "KCMMPEG2VideoProfile_XDCAM_EX_1080i50_VBR35"
	case KCMMPEG2VideoProfile_XDCAM_EX_1080i60_VBR35:
		return "KCMMPEG2VideoProfile_XDCAM_EX_1080i60_VBR35"
	case KCMMPEG2VideoProfile_XDCAM_EX_1080p24_VBR35:
		return "KCMMPEG2VideoProfile_XDCAM_EX_1080p24_VBR35"
	case KCMMPEG2VideoProfile_XDCAM_EX_1080p25_VBR35:
		return "KCMMPEG2VideoProfile_XDCAM_EX_1080p25_VBR35"
	case KCMMPEG2VideoProfile_XDCAM_EX_1080p30_VBR35:
		return "KCMMPEG2VideoProfile_XDCAM_EX_1080p30_VBR35"
	case KCMMPEG2VideoProfile_XDCAM_EX_720p24_VBR35:
		return "KCMMPEG2VideoProfile_XDCAM_EX_720p24_VBR35"
	case KCMMPEG2VideoProfile_XDCAM_EX_720p25_VBR35:
		return "KCMMPEG2VideoProfile_XDCAM_EX_720p25_VBR35"
	case KCMMPEG2VideoProfile_XDCAM_EX_720p30_VBR35:
		return "KCMMPEG2VideoProfile_XDCAM_EX_720p30_VBR35"
	case KCMMPEG2VideoProfile_XDCAM_EX_720p50_VBR35:
		return "KCMMPEG2VideoProfile_XDCAM_EX_720p50_VBR35"
	case KCMMPEG2VideoProfile_XDCAM_EX_720p60_VBR35:
		return "KCMMPEG2VideoProfile_XDCAM_EX_720p60_VBR35"
	case KCMMPEG2VideoProfile_XDCAM_HD422_1080i50_CBR50:
		return "KCMMPEG2VideoProfile_XDCAM_HD422_1080i50_CBR50"
	case KCMMPEG2VideoProfile_XDCAM_HD422_1080i60_CBR50:
		return "KCMMPEG2VideoProfile_XDCAM_HD422_1080i60_CBR50"
	case KCMMPEG2VideoProfile_XDCAM_HD422_1080p24_CBR50:
		return "KCMMPEG2VideoProfile_XDCAM_HD422_1080p24_CBR50"
	case KCMMPEG2VideoProfile_XDCAM_HD422_1080p25_CBR50:
		return "KCMMPEG2VideoProfile_XDCAM_HD422_1080p25_CBR50"
	case KCMMPEG2VideoProfile_XDCAM_HD422_1080p30_CBR50:
		return "KCMMPEG2VideoProfile_XDCAM_HD422_1080p30_CBR50"
	case KCMMPEG2VideoProfile_XDCAM_HD422_540p:
		return "KCMMPEG2VideoProfile_XDCAM_HD422_540p"
	case KCMMPEG2VideoProfile_XDCAM_HD422_720p24_CBR50:
		return "KCMMPEG2VideoProfile_XDCAM_HD422_720p24_CBR50"
	case KCMMPEG2VideoProfile_XDCAM_HD422_720p25_CBR50:
		return "KCMMPEG2VideoProfile_XDCAM_HD422_720p25_CBR50"
	case KCMMPEG2VideoProfile_XDCAM_HD422_720p30_CBR50:
		return "KCMMPEG2VideoProfile_XDCAM_HD422_720p30_CBR50"
	case KCMMPEG2VideoProfile_XDCAM_HD422_720p50_CBR50:
		return "KCMMPEG2VideoProfile_XDCAM_HD422_720p50_CBR50"
	case KCMMPEG2VideoProfile_XDCAM_HD422_720p60_CBR50:
		return "KCMMPEG2VideoProfile_XDCAM_HD422_720p60_CBR50"
	case KCMMPEG2VideoProfile_XDCAM_HD_1080i50_VBR35:
		return "KCMMPEG2VideoProfile_XDCAM_HD_1080i50_VBR35"
	case KCMMPEG2VideoProfile_XDCAM_HD_1080i60_VBR35:
		return "KCMMPEG2VideoProfile_XDCAM_HD_1080i60_VBR35"
	case KCMMPEG2VideoProfile_XDCAM_HD_1080p24_VBR35:
		return "KCMMPEG2VideoProfile_XDCAM_HD_1080p24_VBR35"
	case KCMMPEG2VideoProfile_XDCAM_HD_1080p25_VBR35:
		return "KCMMPEG2VideoProfile_XDCAM_HD_1080p25_VBR35"
	case KCMMPEG2VideoProfile_XDCAM_HD_1080p30_VBR35:
		return "KCMMPEG2VideoProfile_XDCAM_HD_1080p30_VBR35"
	case KCMMPEG2VideoProfile_XDCAM_HD_540p:
		return "KCMMPEG2VideoProfile_XDCAM_HD_540p"
	case KCMMPEG2VideoProfile_XF:
		return "KCMMPEG2VideoProfile_XF"
	default:
		return fmt.Sprintf("KCMMPEG2VideoProfile(%d)", e)
	}
}

type KCMMemoryPoolError int32

const (
	// KCMMemoryPoolError_AllocationFailed: An error that indicates the system failed to allocate an internal data structure.
	KCMMemoryPoolError_AllocationFailed KCMMemoryPoolError = -15490
	// KCMMemoryPoolError_InvalidParameter: An error that indicates you called an API with an invalid parameter.
	KCMMemoryPoolError_InvalidParameter KCMMemoryPoolError = -15491
)

func (e KCMMemoryPoolError) String() string {
	switch e {
	case KCMMemoryPoolError_AllocationFailed:
		return "KCMMemoryPoolError_AllocationFailed"
	case KCMMemoryPoolError_InvalidParameter:
		return "KCMMemoryPoolError_InvalidParameter"
	default:
		return fmt.Sprintf("KCMMemoryPoolError(%d)", e)
	}
}

type KCMMetadataDataTypeRegistryError int32

const (
	// KCMMetadataDataTypeRegistryError_AllocationFailed: An error that indicates the allocation fails.
	KCMMetadataDataTypeRegistryError_AllocationFailed KCMMetadataDataTypeRegistryError = -16310
	// KCMMetadataDataTypeRegistryError_BadDataTypeIdentifier: An error that indicates a bad datatype identifier.
	KCMMetadataDataTypeRegistryError_BadDataTypeIdentifier KCMMetadataDataTypeRegistryError = -16312
	// KCMMetadataDataTypeRegistryError_DataTypeAlreadyRegistered: An error that indicates the datatype is in a registered state.
	KCMMetadataDataTypeRegistryError_DataTypeAlreadyRegistered KCMMetadataDataTypeRegistryError = -16313
	// KCMMetadataDataTypeRegistryError_MultipleConformingBaseTypes: An error that indicates that type you provide has more than one base data type.
	KCMMetadataDataTypeRegistryError_MultipleConformingBaseTypes KCMMetadataDataTypeRegistryError = -16315
	// KCMMetadataDataTypeRegistryError_RequiredParameterMissing: An error that indicates a parameter the function requires is empty.
	KCMMetadataDataTypeRegistryError_RequiredParameterMissing KCMMetadataDataTypeRegistryError = -16311
	// KCMMetadataDataTypeRegistryError_RequiresConformingBaseType: An error that indicates the data type you specify requires a conforming data type that resolves to a base data type.
	KCMMetadataDataTypeRegistryError_RequiresConformingBaseType KCMMetadataDataTypeRegistryError = -16314
)

func (e KCMMetadataDataTypeRegistryError) String() string {
	switch e {
	case KCMMetadataDataTypeRegistryError_AllocationFailed:
		return "KCMMetadataDataTypeRegistryError_AllocationFailed"
	case KCMMetadataDataTypeRegistryError_BadDataTypeIdentifier:
		return "KCMMetadataDataTypeRegistryError_BadDataTypeIdentifier"
	case KCMMetadataDataTypeRegistryError_DataTypeAlreadyRegistered:
		return "KCMMetadataDataTypeRegistryError_DataTypeAlreadyRegistered"
	case KCMMetadataDataTypeRegistryError_MultipleConformingBaseTypes:
		return "KCMMetadataDataTypeRegistryError_MultipleConformingBaseTypes"
	case KCMMetadataDataTypeRegistryError_RequiredParameterMissing:
		return "KCMMetadataDataTypeRegistryError_RequiredParameterMissing"
	case KCMMetadataDataTypeRegistryError_RequiresConformingBaseType:
		return "KCMMetadataDataTypeRegistryError_RequiresConformingBaseType"
	default:
		return fmt.Sprintf("KCMMetadataDataTypeRegistryError(%d)", e)
	}
}

type KCMMetadataIdentifierError int32

const (
	// KCMMetadataIdentifierError_AllocationFailed: An error that indicates an allocation fails.
	KCMMetadataIdentifierError_AllocationFailed KCMMetadataIdentifierError = -16300
	// KCMMetadataIdentifierError_BadIdentifier: An error that indicates the identifier isn’t valid.
	KCMMetadataIdentifierError_BadIdentifier KCMMetadataIdentifierError = -16307
	// KCMMetadataIdentifierError_BadKey: An error that indicates a key isn’t valid.
	KCMMetadataIdentifierError_BadKey KCMMetadataIdentifierError = -16302
	// KCMMetadataIdentifierError_BadKeyLength: An error that indicates that a key doesn’t have the correct length.
	KCMMetadataIdentifierError_BadKeyLength KCMMetadataIdentifierError = -16303
	// KCMMetadataIdentifierError_BadKeySpace: An error that indicates the keyspace isn’t valid.
	KCMMetadataIdentifierError_BadKeySpace KCMMetadataIdentifierError = -16306
	// KCMMetadataIdentifierError_BadKeyType: An error that indicates a key has a bad type.
	KCMMetadataIdentifierError_BadKeyType KCMMetadataIdentifierError = -16304
	// KCMMetadataIdentifierError_BadNumberKey: An error that indicates the number for a key isn’t valid.
	KCMMetadataIdentifierError_BadNumberKey KCMMetadataIdentifierError = -16305
	// KCMMetadataIdentifierError_NoKeyValueAvailable: An error that indicates a request for a key value in the anonymous keyspace.
	KCMMetadataIdentifierError_NoKeyValueAvailable KCMMetadataIdentifierError = -16308
	// KCMMetadataIdentifierError_RequiredParameterMissing: An error that indicates a parameter the function requires is empty.
	KCMMetadataIdentifierError_RequiredParameterMissing KCMMetadataIdentifierError = -16301
)

func (e KCMMetadataIdentifierError) String() string {
	switch e {
	case KCMMetadataIdentifierError_AllocationFailed:
		return "KCMMetadataIdentifierError_AllocationFailed"
	case KCMMetadataIdentifierError_BadIdentifier:
		return "KCMMetadataIdentifierError_BadIdentifier"
	case KCMMetadataIdentifierError_BadKey:
		return "KCMMetadataIdentifierError_BadKey"
	case KCMMetadataIdentifierError_BadKeyLength:
		return "KCMMetadataIdentifierError_BadKeyLength"
	case KCMMetadataIdentifierError_BadKeySpace:
		return "KCMMetadataIdentifierError_BadKeySpace"
	case KCMMetadataIdentifierError_BadKeyType:
		return "KCMMetadataIdentifierError_BadKeyType"
	case KCMMetadataIdentifierError_BadNumberKey:
		return "KCMMetadataIdentifierError_BadNumberKey"
	case KCMMetadataIdentifierError_NoKeyValueAvailable:
		return "KCMMetadataIdentifierError_NoKeyValueAvailable"
	case KCMMetadataIdentifierError_RequiredParameterMissing:
		return "KCMMetadataIdentifierError_RequiredParameterMissing"
	default:
		return fmt.Sprintf("KCMMetadataIdentifierError(%d)", e)
	}
}

type KCMSampleBufferError int32

const (
	// KCMSampleBufferError_AllocationFailed: An error code that indicates the system failed to allocate memory.
	KCMSampleBufferError_AllocationFailed KCMSampleBufferError = -12730
	// KCMSampleBufferError_AlreadyHasDataBuffer: An error code that indicates an attempt to set data on a sample buffer failed because that buffer already contains media data.
	KCMSampleBufferError_AlreadyHasDataBuffer KCMSampleBufferError = -12732
	// KCMSampleBufferError_ArrayTooSmall: An error code that indicates the output array isn’t large enough to hold the requested array.
	KCMSampleBufferError_ArrayTooSmall KCMSampleBufferError = -12737
	// KCMSampleBufferError_BufferHasNoSampleSizes: An error code that indicates a request for sample sizes on a buffer failed because the buffer doesn’t provide that information.
	KCMSampleBufferError_BufferHasNoSampleSizes KCMSampleBufferError = -12735
	// KCMSampleBufferError_BufferHasNoSampleTimingInfo: An error code that indicates a request for sample timing on a buffer failed because the buffer doesn’t contain that information.
	KCMSampleBufferError_BufferHasNoSampleTimingInfo KCMSampleBufferError = -12736
	// KCMSampleBufferError_BufferNotReady: An error code that indicates the system can’t make the buffer’s data ready for use.
	KCMSampleBufferError_BufferNotReady KCMSampleBufferError = -12733
	// KCMSampleBufferError_CannotSubdivide: An error code that indicates a sample buffer doesn’t contain sample sizes.
	KCMSampleBufferError_CannotSubdivide KCMSampleBufferError = -12739
	// KCMSampleBufferError_DataCanceled: An error code that indicates a sample buffer canceled its data-loading operation.
	KCMSampleBufferError_DataCanceled KCMSampleBufferError = -16751
	// KCMSampleBufferError_DataFailed: An error code that indicates a sample buffer failed to load its data.
	KCMSampleBufferError_DataFailed KCMSampleBufferError = -16750
	// KCMSampleBufferError_InvalidEntryCount: An error code that indicates a timing or size value isn’t within the allowed range.
	KCMSampleBufferError_InvalidEntryCount KCMSampleBufferError = -12738
	// KCMSampleBufferError_InvalidMediaFormat: An error code that indicates the media format doesn’t match the sample buffer’s format description.
	KCMSampleBufferError_InvalidMediaFormat KCMSampleBufferError = -12743
	// KCMSampleBufferError_InvalidMediaTypeForOperation: An error code that indicates the media type that the format description defines isn’t a value for the requested operation.
	KCMSampleBufferError_InvalidMediaTypeForOperation KCMSampleBufferError = -12741
	// KCMSampleBufferError_InvalidSampleData: An error code that indicates the sample buffer contains bad data.
	KCMSampleBufferError_InvalidSampleData KCMSampleBufferError = -12742
	// KCMSampleBufferError_Invalidated: An error code that indicates a sample buffer invalidated its data.
	KCMSampleBufferError_Invalidated KCMSampleBufferError = -12744
	// KCMSampleBufferError_RequiredParameterMissing: An error code that indicates a required parameter’s value is invalid.
	KCMSampleBufferError_RequiredParameterMissing KCMSampleBufferError = -12731
	// KCMSampleBufferError_SampleIndexOutOfRange: An error code that indicates the sample index is outside the range of samples that the buffer contains.
	KCMSampleBufferError_SampleIndexOutOfRange KCMSampleBufferError = -12734
	// KCMSampleBufferError_SampleTimingInfoInvalid: An error code that indicates the sample buffer unexpectedly contains nonnumeric sample-timing information.
	KCMSampleBufferError_SampleTimingInfoInvalid KCMSampleBufferError = -12740
)

func (e KCMSampleBufferError) String() string {
	switch e {
	case KCMSampleBufferError_AllocationFailed:
		return "KCMSampleBufferError_AllocationFailed"
	case KCMSampleBufferError_AlreadyHasDataBuffer:
		return "KCMSampleBufferError_AlreadyHasDataBuffer"
	case KCMSampleBufferError_ArrayTooSmall:
		return "KCMSampleBufferError_ArrayTooSmall"
	case KCMSampleBufferError_BufferHasNoSampleSizes:
		return "KCMSampleBufferError_BufferHasNoSampleSizes"
	case KCMSampleBufferError_BufferHasNoSampleTimingInfo:
		return "KCMSampleBufferError_BufferHasNoSampleTimingInfo"
	case KCMSampleBufferError_BufferNotReady:
		return "KCMSampleBufferError_BufferNotReady"
	case KCMSampleBufferError_CannotSubdivide:
		return "KCMSampleBufferError_CannotSubdivide"
	case KCMSampleBufferError_DataCanceled:
		return "KCMSampleBufferError_DataCanceled"
	case KCMSampleBufferError_DataFailed:
		return "KCMSampleBufferError_DataFailed"
	case KCMSampleBufferError_InvalidEntryCount:
		return "KCMSampleBufferError_InvalidEntryCount"
	case KCMSampleBufferError_InvalidMediaFormat:
		return "KCMSampleBufferError_InvalidMediaFormat"
	case KCMSampleBufferError_InvalidMediaTypeForOperation:
		return "KCMSampleBufferError_InvalidMediaTypeForOperation"
	case KCMSampleBufferError_InvalidSampleData:
		return "KCMSampleBufferError_InvalidSampleData"
	case KCMSampleBufferError_Invalidated:
		return "KCMSampleBufferError_Invalidated"
	case KCMSampleBufferError_RequiredParameterMissing:
		return "KCMSampleBufferError_RequiredParameterMissing"
	case KCMSampleBufferError_SampleIndexOutOfRange:
		return "KCMSampleBufferError_SampleIndexOutOfRange"
	case KCMSampleBufferError_SampleTimingInfoInvalid:
		return "KCMSampleBufferError_SampleTimingInfoInvalid"
	default:
		return fmt.Sprintf("KCMSampleBufferError(%d)", e)
	}
}

type KCMSimpleQueueError int32

const (
	// KCMSimpleQueueError_AllocationFailed: The system failed to allocate memory.
	KCMSimpleQueueError_AllocationFailed KCMSimpleQueueError = -12770
	// KCMSimpleQueueError_ParameterOutOfRange: You passed a parameter to a function that’s outside the range of allowed values.
	KCMSimpleQueueError_ParameterOutOfRange KCMSimpleQueueError = -12772
	// KCMSimpleQueueError_QueueIsFull: An operation failed because the queue is full.
	KCMSimpleQueueError_QueueIsFull KCMSimpleQueueError = -12773
	// KCMSimpleQueueError_RequiredParameterMissing: You failed to pass a required parameter to a function.
	KCMSimpleQueueError_RequiredParameterMissing KCMSimpleQueueError = -12771
)

func (e KCMSimpleQueueError) String() string {
	switch e {
	case KCMSimpleQueueError_AllocationFailed:
		return "KCMSimpleQueueError_AllocationFailed"
	case KCMSimpleQueueError_ParameterOutOfRange:
		return "KCMSimpleQueueError_ParameterOutOfRange"
	case KCMSimpleQueueError_QueueIsFull:
		return "KCMSimpleQueueError_QueueIsFull"
	case KCMSimpleQueueError_RequiredParameterMissing:
		return "KCMSimpleQueueError_RequiredParameterMissing"
	default:
		return fmt.Sprintf("KCMSimpleQueueError(%d)", e)
	}
}

type KCMSyncError int32

const (
	// KCMSyncError_AllocationFailed: A sync error that indicates the memory allocation fails.
	KCMSyncError_AllocationFailed KCMSyncError = -12754
	// KCMSyncError_InvalidParameter: A sync error that indicates a parameter isn’t valid.
	KCMSyncError_InvalidParameter KCMSyncError = -12753
	// KCMSyncError_MissingRequiredParameter: A sync error that indicates a parameter is missing.
	KCMSyncError_MissingRequiredParameter KCMSyncError = -12752
	// KCMSyncError_RateMustBeNonZero: A sync error that indicates the rate is nonzero.
	KCMSyncError_RateMustBeNonZero KCMSyncError = -12755
)

func (e KCMSyncError) String() string {
	switch e {
	case KCMSyncError_AllocationFailed:
		return "KCMSyncError_AllocationFailed"
	case KCMSyncError_InvalidParameter:
		return "KCMSyncError_InvalidParameter"
	case KCMSyncError_MissingRequiredParameter:
		return "KCMSyncError_MissingRequiredParameter"
	case KCMSyncError_RateMustBeNonZero:
		return "KCMSyncError_RateMustBeNonZero"
	default:
		return fmt.Sprintf("KCMSyncError(%d)", e)
	}
}

type KCMTimeCodeFlag uint32

const (
	// KCMTimeCodeFlag_24HourMax: A type that describes timecode rolls over every 24 hours.
	KCMTimeCodeFlag_24HourMax KCMTimeCodeFlag = 2
	// KCMTimeCodeFlag_DropFrame: A type that describes timecodes are to be rendered in drop-frame format.
	KCMTimeCodeFlag_DropFrame KCMTimeCodeFlag = 1
	// KCMTimeCodeFlag_NegTimesOK: A type that describes that the track may contain negative timecodes.
	KCMTimeCodeFlag_NegTimesOK KCMTimeCodeFlag = 4
)

func (e KCMTimeCodeFlag) String() string {
	switch e {
	case KCMTimeCodeFlag_24HourMax:
		return "KCMTimeCodeFlag_24HourMax"
	case KCMTimeCodeFlag_DropFrame:
		return "KCMTimeCodeFlag_DropFrame"
	case KCMTimeCodeFlag_NegTimesOK:
		return "KCMTimeCodeFlag_NegTimesOK"
	default:
		return fmt.Sprintf("KCMTimeCodeFlag(%d)", e)
	}
}

type KCMTimebaseError int32

const (
	// KCMTimebaseError_AllocationFailed: A timebase error that indicates the memory allocation fails.
	KCMTimebaseError_AllocationFailed KCMTimebaseError = -12750
	// KCMTimebaseError_InvalidParameter: A timebase error that indicates a parameter isn’t valid.
	KCMTimebaseError_InvalidParameter KCMTimebaseError = -12749
	// KCMTimebaseError_MissingRequiredParameter: A timebase error that indicates a parameter is missing.
	KCMTimebaseError_MissingRequiredParameter KCMTimebaseError = -12748
	// KCMTimebaseError_ReadOnly: A timebase error that indicates the system attempts to modify a read-only timebase.
	KCMTimebaseError_ReadOnly KCMTimebaseError = -12757
	// KCMTimebaseError_TimerIntervalTooShort: A timebase error that indicates the time interval is too short.
	KCMTimebaseError_TimerIntervalTooShort KCMTimebaseError = -12751
)

func (e KCMTimebaseError) String() string {
	switch e {
	case KCMTimebaseError_AllocationFailed:
		return "KCMTimebaseError_AllocationFailed"
	case KCMTimebaseError_InvalidParameter:
		return "KCMTimebaseError_InvalidParameter"
	case KCMTimebaseError_MissingRequiredParameter:
		return "KCMTimebaseError_MissingRequiredParameter"
	case KCMTimebaseError_ReadOnly:
		return "KCMTimebaseError_ReadOnly"
	case KCMTimebaseError_TimerIntervalTooShort:
		return "KCMTimebaseError_TimerIntervalTooShort"
	default:
		return fmt.Sprintf("KCMTimebaseError(%d)", e)
	}
}

type KcmattachmentmodeShould uint32

const (
	// KCMAttachmentMode_ShouldNotPropagate: A mode that doesn’t propagate attachments to another object.
	KCMAttachmentMode_ShouldNotPropagate KcmattachmentmodeShould = 0
	// KCMAttachmentMode_ShouldPropagate: A mode that propagates attachments to another object.
	KCMAttachmentMode_ShouldPropagate KcmattachmentmodeShould = 1
)

func (e KcmattachmentmodeShould) String() string {
	switch e {
	case KCMAttachmentMode_ShouldNotPropagate:
		return "KCMAttachmentMode_ShouldNotPropagate"
	case KCMAttachmentMode_ShouldPropagate:
		return "KCMAttachmentMode_ShouldPropagate"
	default:
		return fmt.Sprintf("KcmattachmentmodeShould(%d)", e)
	}
}

type KcmsamplebufferflagAudiobufferlist uint32

const (
	// KCMSampleBufferFlag_AudioBufferList_Assure16ByteAlignment: Indicates that memory involved in audio buffer lists is 16-byte aligned.
	KCMSampleBufferFlag_AudioBufferList_Assure16ByteAlignment KcmsamplebufferflagAudiobufferlist = 1
)

func (e KcmsamplebufferflagAudiobufferlist) String() string {
	switch e {
	case KCMSampleBufferFlag_AudioBufferList_Assure16ByteAlignment:
		return "KCMSampleBufferFlag_AudioBufferList_Assure16ByteAlignment"
	default:
		return fmt.Sprintf("KcmsamplebufferflagAudiobufferlist(%d)", e)
	}
}
