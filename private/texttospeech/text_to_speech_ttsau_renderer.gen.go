// Code generated from Apple documentation for texttospeech. DO NOT EDIT.

package texttospeech

import (
	"context"
	"sync"

	"github.com/tmc/apple/avfaudio"
	"github.com/tmc/apple/internal/objcresult"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [TextToSpeechTTSAURenderer] class.
var (
	_TextToSpeechTTSAURendererClass     TextToSpeechTTSAURendererClass
	_TextToSpeechTTSAURendererClassOnce sync.Once
)

func getTextToSpeechTTSAURendererClass() TextToSpeechTTSAURendererClass {
	_TextToSpeechTTSAURendererClassOnce.Do(func() {
		_TextToSpeechTTSAURendererClass = TextToSpeechTTSAURendererClass{class: objc.GetClass("TextToSpeech.TTSAURenderer")}
	})
	return _TextToSpeechTTSAURendererClass
}

// GetTextToSpeechTTSAURendererClass returns the class object for TextToSpeech.TTSAURenderer.
func GetTextToSpeechTTSAURendererClass() TextToSpeechTTSAURendererClass {
	return getTextToSpeechTTSAURendererClass()
}

type TextToSpeechTTSAURendererClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (tc TextToSpeechTTSAURendererClass) Class() objc.Class {
	return tc.class
}

// Alloc allocates memory for a new instance of the class.
func (tc TextToSpeechTTSAURendererClass) Alloc() TextToSpeechTTSAURenderer {
	rv := objc.SendIfResponds[TextToSpeechTTSAURenderer](objc.ID(tc.class), objc.Sel("alloc"))
	return rv
}

type TextToSpeechTTSAURenderer struct {
	objectivec.Object
}

// TextToSpeechTTSAURendererFromID constructs a [TextToSpeechTTSAURenderer] from an objc.ID.
func TextToSpeechTTSAURendererFromID(id objc.ID) TextToSpeechTTSAURenderer {
	return TextToSpeechTTSAURenderer{objectivec.Object{ID: id}}
}

// NOTE: TextToSpeechTTSAURenderer embeds objectivec.Object because the parent type is
// unavailable, but ITextToSpeechTTSAURenderer embeds ISwiftNativeNSObject, which that fallback
// cannot satisfy; skip compile-time assertion.

// An interface definition for the [TextToSpeechTTSAURenderer] class.
type ITextToSpeechTTSAURenderer interface {
	ISwiftNativeNSObject
}

// Init initializes the instance.
func (t TextToSpeechTTSAURenderer) Init() TextToSpeechTTSAURenderer {
	rv := objc.SendIfResponds[TextToSpeechTTSAURenderer](t.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (t TextToSpeechTTSAURenderer) Autorelease() TextToSpeechTTSAURenderer {
	rv := objc.SendIfResponds[TextToSpeechTTSAURenderer](t.ID, objc.Sel("autorelease"))
	return rv
}

// NewTextToSpeechTTSAURenderer creates a new TextToSpeechTTSAURenderer instance.
func NewTextToSpeechTTSAURenderer() TextToSpeechTTSAURenderer {
	class := getTextToSpeechTTSAURendererClass()
	rv := objc.SendIfResponds[TextToSpeechTTSAURenderer](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (_TextToSpeechTTSAURendererClass TextToSpeechTTSAURendererClass) FormatForVoiceCompletionHandler(voice avfaudio.AVSpeechSynthesisProviderVoice, handler ErrorHandler) {
	_block1, _cleanup1 := NewErrorBlock(handler)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](objc.ID(_TextToSpeechTTSAURendererClass.class), objc.Sel("formatForVoice:completionHandler:"), voice, _block1)
}

// FormatForVoice is a synchronous wrapper around [TextToSpeechTTSAURenderer.FormatForVoiceCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (tc TextToSpeechTTSAURendererClass) FormatForVoice(ctx context.Context, voice avfaudio.AVSpeechSynthesisProviderVoice) error {
	done := objcresult.New(func(errp *error) {
		if *errp != nil {
			if rel, ok := (*errp).(interface{ Release() }); ok {
				rel.Release()
			}
		}
	})
	tc.FormatForVoiceCompletionHandler(voice, func(err error) {
		done.Deliver(&err)
	})
	_errp, _err := done.Wait(ctx, nil)
	if _err != nil {
		return _err
	}
	return *_errp
}
