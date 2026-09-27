// Copyright 2026 The apple Authors. All rights reserved.

// Deprecated names retained for compatibility with v0.6.19 and earlier.
// Anonymous enums used to be named after their first member, which forced
// that member to be renamed with a "Value" suffix. They are now named after
// the typedef the headers declare them with. Run "go fix ./..." to rewrite
// callers to the current names.

package coremedia

// KcmaudiocodectypeAac is the pre-v0.7.0 name of CMAudioCodecType.
//
// Deprecated: use CMAudioCodecType.
//
//go:fix inline
type KcmaudiocodectypeAac = CMAudioCodecType

// KCMAudioFormatDescriptionMask is the pre-v0.7.0 name of CMAudioFormatDescriptionMask.
//
// Deprecated: use CMAudioFormatDescriptionMask.
//
//go:fix inline
type KCMAudioFormatDescriptionMask = CMAudioFormatDescriptionMask

// KcmbufferqueuetriggerWhen is the pre-v0.7.0 name of CMBufferQueueTriggerCondition.
//
// Deprecated: use CMBufferQueueTriggerCondition.
//
//go:fix inline
type KcmbufferqueuetriggerWhen = CMBufferQueueTriggerCondition

// KCMClosedCaptionFormatType is the pre-v0.7.0 name of CMClosedCaptionFormatType.
//
// Deprecated: use CMClosedCaptionFormatType.
//
//go:fix inline
type KCMClosedCaptionFormatType = CMClosedCaptionFormatType

// KcmmediatypeAuxiliarypicture is the pre-v0.7.0 name of CMMediaType.
//
// Deprecated: use CMMediaType.
//
//go:fix inline
type KcmmediatypeAuxiliarypicture = CMMediaType

// KcmmediatypeVideo is the pre-v0.7.0 name of CMMediaType.
//
// Deprecated: use CMMediaType.
//
//go:fix inline
type KcmmediatypeVideo = CMMediaType

// KCMMetadataFormatType is the pre-v0.7.0 name of CMMetadataFormatType.
//
// Deprecated: use CMMetadataFormatType.
//
//go:fix inline
type KCMMetadataFormatType = CMMetadataFormatType

// KCMMuxedStreamType is the pre-v0.7.0 name of CMMuxedStreamType.
//
// Deprecated: use CMMuxedStreamType.
//
//go:fix inline
type KCMMuxedStreamType = CMMuxedStreamType

// KCMPersistentTrackID is the pre-v0.7.0 name of CMPersistentTrackID.
//
// Deprecated: use CMPersistentTrackID.
//
//go:fix inline
type KCMPersistentTrackID = CMPersistentTrackID

// KCMPixelFormat is the pre-v0.7.0 name of CMPixelFormatType.
//
// Deprecated: use CMPixelFormatType.
//
//go:fix inline
type KCMPixelFormat = CMPixelFormatType

// KCMSubtitleFormatType is the pre-v0.7.0 name of CMSubtitleFormatType.
//
// Deprecated: use CMSubtitleFormatType.
//
//go:fix inline
type KCMSubtitleFormatType = CMSubtitleFormatType

// KCMTaggedBufferGroupFormatType is the pre-v0.7.0 name of CMTaggedBufferGroupFormatType.
//
// Deprecated: use CMTaggedBufferGroupFormatType.
//
//go:fix inline
type KCMTaggedBufferGroupFormatType = CMTaggedBufferGroupFormatType

// KCMTextDisplayFlag is the pre-v0.7.0 name of CMTextDisplayFlags.
//
// Deprecated: use CMTextDisplayFlags.
//
//go:fix inline
type KCMTextDisplayFlag = CMTextDisplayFlags

// KCMTextFormatType is the pre-v0.7.0 name of CMTextFormatType.
//
// Deprecated: use CMTextFormatType.
//
//go:fix inline
type KCMTextFormatType = CMTextFormatType

// KCMTextJustification is the pre-v0.7.0 name of CMTextJustificationValue.
//
// Deprecated: use CMTextJustificationValue.
//
//go:fix inline
type KCMTextJustification = CMTextJustificationValue

// KCMTimeCodeFormatType is the pre-v0.7.0 name of CMTimeCodeFormatType.
//
// Deprecated: use CMTimeCodeFormatType.
//
//go:fix inline
type KCMTimeCodeFormatType = CMTimeCodeFormatType

// KCMVideoCodecType is the pre-v0.7.0 name of CMVideoCodecType.
//
// Deprecated: use CMVideoCodecType.
//
//go:fix inline
type KCMVideoCodecType = CMVideoCodecType

// KCMBlockBufferAssureMemoryNowFlagValue is the pre-v0.7.0 name of KCMBlockBufferAssureMemoryNowFlag.
//
// Deprecated: use KCMBlockBufferAssureMemoryNowFlag.
//
//go:fix inline
const KCMBlockBufferAssureMemoryNowFlagValue = KCMBlockBufferAssureMemoryNowFlag

// KCMBlockBufferNoErrValue is the pre-v0.7.0 name of KCMBlockBufferNoErr.
//
// Deprecated: use KCMBlockBufferNoErr.
//
//go:fix inline
const KCMBlockBufferNoErrValue = KCMBlockBufferNoErr
