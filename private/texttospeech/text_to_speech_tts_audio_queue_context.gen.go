// Code generated from Apple documentation for texttospeech. DO NOT EDIT.

package texttospeech

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [TextToSpeechTTSAudioQueueContext] class.
var (
	_TextToSpeechTTSAudioQueueContextClass     TextToSpeechTTSAudioQueueContextClass
	_TextToSpeechTTSAudioQueueContextClassOnce sync.Once
)

func getTextToSpeechTTSAudioQueueContextClass() TextToSpeechTTSAudioQueueContextClass {
	_TextToSpeechTTSAudioQueueContextClassOnce.Do(func() {
		_TextToSpeechTTSAudioQueueContextClass = TextToSpeechTTSAudioQueueContextClass{class: objc.GetClass("TextToSpeech.TTSAudioQueueContext")}
	})
	return _TextToSpeechTTSAudioQueueContextClass
}

// GetTextToSpeechTTSAudioQueueContextClass returns the class object for TextToSpeech.TTSAudioQueueContext.
func GetTextToSpeechTTSAudioQueueContextClass() TextToSpeechTTSAudioQueueContextClass {
	return getTextToSpeechTTSAudioQueueContextClass()
}

type TextToSpeechTTSAudioQueueContextClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (tc TextToSpeechTTSAudioQueueContextClass) Class() objc.Class {
	return tc.class
}

// Alloc allocates memory for a new instance of the class.
func (tc TextToSpeechTTSAudioQueueContextClass) Alloc() TextToSpeechTTSAudioQueueContext {
	rv := objc.SendIfResponds[TextToSpeechTTSAudioQueueContext](objc.ID(tc.class), objc.Sel("alloc"))
	return rv
}

type TextToSpeechTTSAudioQueueContext struct {
	objectivec.Object
}

// TextToSpeechTTSAudioQueueContextFromID constructs a [TextToSpeechTTSAudioQueueContext] from an objc.ID.
func TextToSpeechTTSAudioQueueContextFromID(id objc.ID) TextToSpeechTTSAudioQueueContext {
	return TextToSpeechTTSAudioQueueContext{objectivec.Object{ID: id}}
}

// Ensure TextToSpeechTTSAudioQueueContext implements ITextToSpeechTTSAudioQueueContext.
var _ ITextToSpeechTTSAudioQueueContext = TextToSpeechTTSAudioQueueContext{}

// An interface definition for the [TextToSpeechTTSAudioQueueContext] class.
type ITextToSpeechTTSAudioQueueContext interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (t TextToSpeechTTSAudioQueueContext) Autorelease() TextToSpeechTTSAudioQueueContext {
	rv := objc.SendIfResponds[TextToSpeechTTSAudioQueueContext](t.ID, objc.Sel("autorelease"))
	return rv
}
