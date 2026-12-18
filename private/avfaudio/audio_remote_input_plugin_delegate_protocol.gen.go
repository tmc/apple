// Code generated from Apple documentation for AVFAudio. DO NOT EDIT.

package avfaudio

import (
	"fmt"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

var _ = fmt.Sprintf

// SPI: undocumented; may change or disappear between OS releases.
//
// AVAudioRemoteInputPluginDelegate protocol.
type AVAudioRemoteInputPluginDelegate interface {
	objectivec.IObject

	// InputPluginDidPublishDevice protocol.
	InputPluginDidPublishDevice(plugin objectivec.IObject, device objectivec.IObject)

	// InputPluginDidUnpublishDevice protocol.
	InputPluginDidUnpublishDevice(plugin objectivec.IObject, device objectivec.IObject)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// AVAudioRemoteInputPluginDelegateObject wraps an existing Objective-C object that conforms to the AVAudioRemoteInputPluginDelegate protocol.
type AVAudioRemoteInputPluginDelegateObject struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
func (o AVAudioRemoteInputPluginDelegateObject) BaseObject() objectivec.Object {
	return o.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// AVAudioRemoteInputPluginDelegateObjectFromID constructs a [AVAudioRemoteInputPluginDelegateObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func AVAudioRemoteInputPluginDelegateObjectFromID(id objc.ID) AVAudioRemoteInputPluginDelegateObject {
	return AVAudioRemoteInputPluginDelegateObject{
		Object: objectivec.ObjectFromID(id),
	}
}

// SPI: undocumented; may change or disappear between OS releases.
func (o AVAudioRemoteInputPluginDelegateObject) InputPluginDidPublishDevice(plugin objectivec.IObject, device objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("inputPlugin:didPublishDevice:"), plugin, device)
}

// SPI: undocumented; may change or disappear between OS releases.
func (o AVAudioRemoteInputPluginDelegateObject) InputPluginDidUnpublishDevice(plugin objectivec.IObject, device objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("inputPlugin:didUnpublishDevice:"), plugin, device)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// AVAudioRemoteInputPluginDelegateConfig holds optional typed callbacks for [AVAudioRemoteInputPluginDelegate] methods.
// Set non-nil fields to register the corresponding Objective-C delegate method.
// Methods with nil callbacks are not registered, so [NSObject.RespondsToSelector]
// returns false for them — matching the Objective-C delegate pattern exactly.
type AVAudioRemoteInputPluginDelegateConfig struct {

	// Other Methods
	InputPluginDidPublishDevice   func(plugin objectivec.IObject, device objectivec.IObject)
	InputPluginDidUnpublishDevice func(plugin objectivec.IObject, device objectivec.IObject)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewAVAudioRemoteInputPluginDelegate creates an Objective-C object implementing the [AVAudioRemoteInputPluginDelegate] protocol.
//
// The object implements only the methods set in config, so
// [NSObject.RespondsToSelector] reports optional delegate methods
// accurately. Objects with the same set of methods share one Objective-C
// class, registered on first use, so creating many of them costs no
// class or callback registration. The caller owns the returned object;
// config is dropped when it deallocates.
//
// The returned [AVAudioRemoteInputPluginDelegateObject] satisfies the [AVAudioRemoteInputPluginDelegate] interface
// and can be passed directly to SetDelegate and similar methods.
func NewAVAudioRemoteInputPluginDelegate(config AVAudioRemoteInputPluginDelegateConfig) AVAudioRemoteInputPluginDelegateObject {
	instance, err := delegateClassAVAudioRemoteInputPluginDelegate.New(&config, []bool{
		config.InputPluginDidPublishDevice != nil,
		config.InputPluginDidUnpublishDevice != nil,
	})
	if err != nil {
		panic(fmt.Sprintf("NewAVAudioRemoteInputPluginDelegate: %v", err))
	}
	return AVAudioRemoteInputPluginDelegateObjectFromID(instance)
}

// delegateClassAVAudioRemoteInputPluginDelegate holds the Objective-C classes behind
// [NewAVAudioRemoteInputPluginDelegate]. Its methods are shared by every object and find the
// object's [AVAudioRemoteInputPluginDelegateConfig] with [objc.DelegateConfig].
var delegateClassAVAudioRemoteInputPluginDelegate = objc.NewDelegateClass("AVAudioRemoteInputPluginDelegate",
	objc.DelegateMethod{
		Selector: "inputPlugin:didPublishDevice:",
		Fn: func(self objc.ID, _cmd objc.SEL, pluginID objc.ID, deviceID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*AVAudioRemoteInputPluginDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.InputPluginDidPublishDevice == nil {
				return
			}
			fn := _delegateConfig.InputPluginDidPublishDevice
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("AVAudioRemoteInputPluginDelegate", "inputPlugin:didPublishDevice:")
				}
			}()
			plugin := objectivec.ObjectFromID(pluginID)
			device := objectivec.ObjectFromID(deviceID)
			fn(plugin, device)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "inputPlugin:didUnpublishDevice:",
		Fn: func(self objc.ID, _cmd objc.SEL, pluginID objc.ID, deviceID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*AVAudioRemoteInputPluginDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.InputPluginDidUnpublishDevice == nil {
				return
			}
			fn := _delegateConfig.InputPluginDidUnpublishDevice
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("AVAudioRemoteInputPluginDelegate", "inputPlugin:didUnpublishDevice:")
				}
			}()
			plugin := objectivec.ObjectFromID(pluginID)
			device := objectivec.ObjectFromID(deviceID)
			fn(plugin, device)
			_delegateDone = true
		},
	},
)
