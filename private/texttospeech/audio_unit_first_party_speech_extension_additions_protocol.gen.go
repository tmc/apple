// Code generated from Apple documentation for texttospeech. DO NOT EDIT.

package texttospeech

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// AUAudioUnit_FirstPartySpeechExtensionAdditions protocol.
type AUAudioUnit_FirstPartySpeechExtensionAdditions interface {
	objectivec.IObject
}

// AUAudioUnit_FirstPartySpeechExtensionAdditionsObject wraps an existing Objective-C object that conforms to the AUAudioUnit_FirstPartySpeechExtensionAdditions protocol.
type AUAudioUnit_FirstPartySpeechExtensionAdditionsObject struct {
	objectivec.Object
}

func (o AUAudioUnit_FirstPartySpeechExtensionAdditionsObject) BaseObject() objectivec.Object {
	return o.Object
}

// AUAudioUnit_FirstPartySpeechExtensionAdditionsObjectFromID constructs a [AUAudioUnit_FirstPartySpeechExtensionAdditionsObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func AUAudioUnit_FirstPartySpeechExtensionAdditionsObjectFromID(id objc.ID) AUAudioUnit_FirstPartySpeechExtensionAdditionsObject {
	return AUAudioUnit_FirstPartySpeechExtensionAdditionsObject{
		Object: objectivec.ObjectFromID(id),
	}
}
