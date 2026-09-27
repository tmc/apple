// Copyright 2026 The apple Authors. All rights reserved.

// Deprecated names retained for compatibility with v0.6.19 and earlier.
// Anonymous enums used to be named after their first member, which forced
// that member to be renamed with a "Value" suffix. They are now named after
// the typedef the headers declare them with. Run "go fix ./..." to rewrite
// callers to the current names.

package coreaudiotypes

// KAudioChannelLabel is the pre-v0.7.0 name of AudioChannelLabel.
//
// Deprecated: use AudioChannelLabel.
//
//go:fix inline
type KAudioChannelLabel = AudioChannelLabel

// KAudioChannelLayoutTag is the pre-v0.7.0 name of AudioChannelLayoutTag.
//
// Deprecated: use AudioChannelLayoutTag.
//
//go:fix inline
type KAudioChannelLayoutTag = AudioChannelLayoutTag

// KAudioFormatFlags is the pre-v0.7.0 name of AudioFormatFlags.
//
// Deprecated: use AudioFormatFlags.
//
//go:fix inline
type KAudioFormatFlags = AudioFormatFlags

// KaudioNoerror is the pre-v0.7.0 name of KAudio.
//
// Deprecated: use KAudio.
//
//go:fix inline
type KaudioNoerror = KAudio

// KAudioFormatFlagIsFloatValue is the pre-v0.7.0 name of KAudioFormatFlagIsFloat.
//
// Deprecated: use KAudioFormatFlagIsFloat.
//
//go:fix inline
const KAudioFormatFlagIsFloatValue = KAudioFormatFlagIsFloat

// KAudioFormatLinearPCMValue is the pre-v0.7.0 name of KAudioFormatLinearPCM.
//
// Deprecated: use KAudioFormatLinearPCM.
//
//go:fix inline
const KAudioFormatLinearPCMValue = KAudioFormatLinearPCM
