// Code generated from Apple documentation for AVFAudio. DO NOT EDIT.

package avfaudio

import (
	"context"
	"errors"
	"unsafe"

	publicapi "github.com/tmc/apple/avfaudio"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/internal/objcresult"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// SPI: undocumented; may change or disappear between OS releases.
//
// AVAudioRoutingArbiter extends [publicapi.AVAudioRoutingArbiter] with undocumented selectors.
// Documented methods are promoted from the embedded value.
// Widen a documented value with a keyed literal:
//
//	v := privavfaudio.AVAudioRoutingArbiter{AVAudioRoutingArbiter: x}
//
// # Methods
//
//   - [AVAudioRoutingArbiter.BeginArbitrationWithAudioSessionCategoryModeOptionsCompletionHandler]
//   - [AVAudioRoutingArbiter.BeginArbitrationWithAudioSessionCategoryModeOptionsError]
//   - [AVAudioRoutingArbiter.BeginArbitrationWithBTSessionCategoryModeFlagsCompletionHandler]
//   - [AVAudioRoutingArbiter.CreateBTSessionWithCategoryModeFlags]
//   - [AVAudioRoutingArbiter.DispatchQueue]
//   - [AVAudioRoutingArbiter.SetDispatchQueue]
//   - [AVAudioRoutingArbiter.BeginArbitrationWithAudioSessionCategoryModeOptions]
//   - [AVAudioRoutingArbiter.BeginArbitrationWithBTSessionCategoryModeFlags]
type AVAudioRoutingArbiter struct {
	publicapi.AVAudioRoutingArbiter
}

var _ publicapi.IAVAudioRoutingArbiter = AVAudioRoutingArbiter{}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioRoutingArbiter) BeginArbitrationWithAudioSessionCategoryModeOptionsCompletionHandler(category objectivec.IObject, mode objectivec.IObject, options uint64, handler ErrorHandler) {
	_block3, _cleanup3 := NewErrorBlock(handler)
	defer _cleanup3()
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("beginArbitrationWithAudioSessionCategory:mode:options:completionHandler:"), category, mode, options, _block3)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioRoutingArbiter) BeginArbitrationWithAudioSessionCategoryModeOptionsError(category objectivec.IObject, mode objectivec.IObject, options uint64) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](a.ID, objc.Sel("beginArbitrationWithAudioSessionCategory:mode:options:error:"), category, mode, options, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("beginArbitrationWithAudioSessionCategory:mode:options:error: returned NO with nil NSError")
	}
	return rv, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioRoutingArbiter) BeginArbitrationWithBTSessionCategoryModeFlagsCompletionHandler(category int32, mode int32, flags uint32, handler ErrorHandler) {
	_block3, _cleanup3 := NewErrorBlock(handler)
	defer _cleanup3()
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("beginArbitrationWithBTSessionCategory:mode:flags:completionHandler:"), category, mode, flags, _block3)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioRoutingArbiter) CreateBTSessionWithCategoryModeFlags(category int32, mode int32, flags uint32) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("createBTSessionWithCategory:mode:flags:"), category, mode, flags)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioRoutingArbiter) DispatchQueue() objectivec.Object {
	rv := objc.SendIfResponds[objc.ID](a.ID, objc.Sel("dispatchQueue"))
	return objectivec.ObjectFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioRoutingArbiter) SetDispatchQueue(value objectivec.Object) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("setDispatchQueue:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// BeginArbitrationWithAudioSessionCategoryModeOptions is a synchronous wrapper around [AVAudioRoutingArbiter.BeginArbitrationWithAudioSessionCategoryModeOptionsCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (a AVAudioRoutingArbiter) BeginArbitrationWithAudioSessionCategoryModeOptions(ctx context.Context, category objectivec.IObject, mode objectivec.IObject, options uint64) error {
	done := objcresult.New(func(errp *error) {
		if *errp != nil {
			if rel, ok := (*errp).(interface{ Release() }); ok {
				rel.Release()
			}
		}
	})
	a.BeginArbitrationWithAudioSessionCategoryModeOptionsCompletionHandler(category, mode, options, func(err error) {
		done.Deliver(&err)
	})
	_errp, _err := done.Wait(ctx, nil)
	if _err != nil {
		return _err
	}
	return *_errp
}

// SPI: undocumented; may change or disappear between OS releases.
//
// BeginArbitrationWithBTSessionCategoryModeFlags is a synchronous wrapper around [AVAudioRoutingArbiter.BeginArbitrationWithBTSessionCategoryModeFlagsCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (a AVAudioRoutingArbiter) BeginArbitrationWithBTSessionCategoryModeFlags(ctx context.Context, category int32, mode int32, flags uint32) error {
	done := objcresult.New(func(errp *error) {
		if *errp != nil {
			if rel, ok := (*errp).(interface{ Release() }); ok {
				rel.Release()
			}
		}
	})
	a.BeginArbitrationWithBTSessionCategoryModeFlagsCompletionHandler(category, mode, flags, func(err error) {
		done.Deliver(&err)
	})
	_errp, _err := done.Wait(ctx, nil)
	if _err != nil {
		return _err
	}
	return *_errp
}
