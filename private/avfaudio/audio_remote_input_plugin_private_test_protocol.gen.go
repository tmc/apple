// Code generated from Apple documentation for AVFAudio. DO NOT EDIT.

package avfaudio

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// SPI: undocumented; may change or disappear between OS releases.
//
// AVAudioRemoteInputPlugin_PrivateTest protocol.
type AVAudioRemoteInputPlugin_PrivateTest interface {
	objectivec.IObject

	// MockPluginEndpoint protocol.
	MockPluginEndpoint() objectivec.IObject
}

// SPI: undocumented; may change or disappear between OS releases.
//
// AVAudioRemoteInputPlugin_PrivateTestObject wraps an existing Objective-C object that conforms to the AVAudioRemoteInputPlugin_PrivateTest protocol.
type AVAudioRemoteInputPlugin_PrivateTestObject struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
func (o AVAudioRemoteInputPlugin_PrivateTestObject) BaseObject() objectivec.Object {
	return o.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// AVAudioRemoteInputPlugin_PrivateTestObjectFromID constructs a [AVAudioRemoteInputPlugin_PrivateTestObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func AVAudioRemoteInputPlugin_PrivateTestObjectFromID(id objc.ID) AVAudioRemoteInputPlugin_PrivateTestObject {
	return AVAudioRemoteInputPlugin_PrivateTestObject{
		Object: objectivec.ObjectFromID(id),
	}
}

// SPI: undocumented; may change or disappear between OS releases.
func (o AVAudioRemoteInputPlugin_PrivateTestObject) MockPluginEndpoint() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("mockPluginEndpoint"))
	return objectivec.Object{ID: rv}
}
