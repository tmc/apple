// Code generated from Apple documentation for texttospeech. DO NOT EDIT.

package texttospeech

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [TextToSpeechSiriVoiceLoader] class.
var (
	_TextToSpeechSiriVoiceLoaderClass     TextToSpeechSiriVoiceLoaderClass
	_TextToSpeechSiriVoiceLoaderClassOnce sync.Once
)

func getTextToSpeechSiriVoiceLoaderClass() TextToSpeechSiriVoiceLoaderClass {
	_TextToSpeechSiriVoiceLoaderClassOnce.Do(func() {
		_TextToSpeechSiriVoiceLoaderClass = TextToSpeechSiriVoiceLoaderClass{class: objc.GetClass("TextToSpeech.SiriVoiceLoader")}
	})
	return _TextToSpeechSiriVoiceLoaderClass
}

// GetTextToSpeechSiriVoiceLoaderClass returns the class object for TextToSpeech.SiriVoiceLoader.
func GetTextToSpeechSiriVoiceLoaderClass() TextToSpeechSiriVoiceLoaderClass {
	return getTextToSpeechSiriVoiceLoaderClass()
}

type TextToSpeechSiriVoiceLoaderClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (tc TextToSpeechSiriVoiceLoaderClass) Class() objc.Class {
	return tc.class
}

// Alloc allocates memory for a new instance of the class.
func (tc TextToSpeechSiriVoiceLoaderClass) Alloc() TextToSpeechSiriVoiceLoader {
	rv := objc.SendIfResponds[TextToSpeechSiriVoiceLoader](objc.ID(tc.class), objc.Sel("alloc"))
	return rv
}

type TextToSpeechSiriVoiceLoader struct {
	objectivec.Object
}

// TextToSpeechSiriVoiceLoaderFromID constructs a [TextToSpeechSiriVoiceLoader] from an objc.ID.
func TextToSpeechSiriVoiceLoaderFromID(id objc.ID) TextToSpeechSiriVoiceLoader {
	return TextToSpeechSiriVoiceLoader{objectivec.Object{ID: id}}
}

// Ensure TextToSpeechSiriVoiceLoader implements ITextToSpeechSiriVoiceLoader.
var _ ITextToSpeechSiriVoiceLoader = TextToSpeechSiriVoiceLoader{}

// An interface definition for the [TextToSpeechSiriVoiceLoader] class.
type ITextToSpeechSiriVoiceLoader interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (t TextToSpeechSiriVoiceLoader) Autorelease() TextToSpeechSiriVoiceLoader {
	rv := objc.SendIfResponds[TextToSpeechSiriVoiceLoader](t.ID, objc.Sel("autorelease"))
	return rv
}
