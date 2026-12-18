// Code generated from Apple documentation for AVFAudio. DO NOT EDIT.

package avfaudio

import (
	"context"

	publicapi "github.com/tmc/apple/avfaudio"
	"github.com/tmc/apple/internal/objcresult"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// SPI: undocumented; may change or disappear between OS releases.
//
// AVAudioUnitComponent extends [publicapi.AVAudioUnitComponent] with undocumented selectors.
// Documented methods are promoted from the embedded value.
// Widen a documented value with a keyed literal:
//
//	v := privavfaudio.AVAudioUnitComponent{AVAudioUnitComponent: x}
//
// # Methods
//
//   - [AVAudioUnitComponent.GetTypeName]
//   - [AVAudioUnitComponent.LocaleChanged]
//   - [AVAudioUnitComponent.ValidateWithResultsInCompletionHandler]
//   - [AVAudioUnitComponent.ValidateWithResultsIn]
type AVAudioUnitComponent struct {
	publicapi.AVAudioUnitComponent
}

var _ publicapi.IAVAudioUnitComponent = AVAudioUnitComponent{}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioUnitComponent) GetTypeName(name uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](a.ID, objc.Sel("GetTypeName:"), name)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioUnitComponent) LocaleChanged() {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("localeChanged"))
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioUnitComponent) ValidateWithResultsInCompletionHandler(results objectivec.IObject, handler ErrorHandler) bool {
	_block1, _cleanup1 := NewErrorBlock(handler)
	defer _cleanup1()
	rv := objc.SendIfResponds[bool](a.ID, objc.Sel("validateWithResults:inCompletionHandler:"), results, _block1)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// ValidateWithResultsIn is a synchronous wrapper around [AVAudioUnitComponent.ValidateWithResultsInCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (a AVAudioUnitComponent) ValidateWithResultsIn(ctx context.Context, results objectivec.IObject) (bool, error) {
	done := objcresult.New(func(errp *error) {
		if *errp != nil {
			if rel, ok := (*errp).(interface{ Release() }); ok {
				rel.Release()
			}
		}
	})
	rv := a.ValidateWithResultsInCompletionHandler(results, func(err error) {
		done.Deliver(&err)
	})
	_errp, _err := done.Wait(ctx, nil)
	if _err != nil {
		return rv, _err
	}
	return rv, *_errp
}
