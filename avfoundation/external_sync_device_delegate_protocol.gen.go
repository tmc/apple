// Code generated from Apple documentation for AVFoundation. DO NOT EDIT.

package avfoundation

import (
	"fmt"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

var _ = fmt.Sprintf

// Defines an interface for delegates of [AVCaptureDeviceInput](<https://developer.apple.com/documentation/AVFoundation/AVCaptureDeviceInput>) to respond to events that occur when connecting, calibrating, and disconnecting external sync devices.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVExternalSyncDeviceDelegate
type AVExternalSyncDeviceDelegate interface {
	objectivec.IObject
}

// AVExternalSyncDeviceDelegateObject wraps an existing Objective-C object that conforms to the AVExternalSyncDeviceDelegate protocol.
type AVExternalSyncDeviceDelegateObject struct {
	objectivec.Object
}

func (o AVExternalSyncDeviceDelegateObject) BaseObject() objectivec.Object {
	return o.Object
}

// AVExternalSyncDeviceDelegateObjectFromID constructs a [AVExternalSyncDeviceDelegateObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func AVExternalSyncDeviceDelegateObjectFromID(id objc.ID) AVExternalSyncDeviceDelegateObject {
	return AVExternalSyncDeviceDelegateObject{
		Object: objectivec.ObjectFromID(id),
	}
}

// See: https://developer.apple.com/documentation/AVFoundation/AVExternalSyncDeviceDelegate/externalSyncDevice(_:failedWithError:)
func (o AVExternalSyncDeviceDelegateObject) ExternalSyncDeviceFailedWithError(device IAVExternalSyncDevice, error_ foundation.NSError) {
	objc.Send[struct{}](o.ID, objc.Sel("externalSyncDevice:failedWithError:"), device, error_)
}

// Informs your delegate when the external sync device status has changed.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVExternalSyncDeviceDelegate/externalSyncDeviceStatusDidChange(_:)
func (o AVExternalSyncDeviceDelegateObject) ExternalSyncDeviceStatusDidChange(device IAVExternalSyncDevice) {
	objc.Send[struct{}](o.ID, objc.Sel("externalSyncDeviceStatusDidChange:"), device)
}

// AVExternalSyncDeviceDelegateConfig holds optional typed callbacks for [AVExternalSyncDeviceDelegate] methods.
// Set non-nil fields to register the corresponding Objective-C delegate method.
// Methods with nil callbacks are not registered, so [NSObject.RespondsToSelector]
// returns false for them — matching the Objective-C delegate pattern exactly.
//
// See [Apple Documentation] for protocol details.
//
// [Apple Documentation]: https://developer.apple.com/documentation/avfoundation/avexternalsyncdevicedelegate
type AVExternalSyncDeviceDelegateConfig struct {

	// Responding to device events
	ExternalSyncDeviceFailedWithError func(device AVExternalSyncDevice, error_ foundation.NSError)
	// ExternalSyncDeviceStatusDidChange — Informs your delegate when the external sync device status has changed.
	ExternalSyncDeviceStatusDidChange func(device AVExternalSyncDevice)
}

// NewAVExternalSyncDeviceDelegate creates an Objective-C object implementing the [AVExternalSyncDeviceDelegate] protocol.
//
// The object implements only the methods set in config, so
// [NSObject.RespondsToSelector] reports optional delegate methods
// accurately. Objects with the same set of methods share one Objective-C
// class, registered on first use, so creating many of them costs no
// class or callback registration. The caller owns the returned object;
// config is dropped when it deallocates.
//
// The returned [AVExternalSyncDeviceDelegateObject] satisfies the [AVExternalSyncDeviceDelegate] interface
// and can be passed directly to SetDelegate and similar methods.
//
// See [Apple Documentation] for protocol details.
//
// [Apple Documentation]: https://developer.apple.com/documentation/avfoundation/avexternalsyncdevicedelegate
func NewAVExternalSyncDeviceDelegate(config AVExternalSyncDeviceDelegateConfig) AVExternalSyncDeviceDelegateObject {
	instance, err := delegateClassAVExternalSyncDeviceDelegate.New(&config, []bool{
		config.ExternalSyncDeviceFailedWithError != nil,
		config.ExternalSyncDeviceStatusDidChange != nil,
	})
	if err != nil {
		panic(fmt.Sprintf("NewAVExternalSyncDeviceDelegate: %v", err))
	}
	return AVExternalSyncDeviceDelegateObjectFromID(instance)
}

// delegateClassAVExternalSyncDeviceDelegate holds the Objective-C classes behind
// [NewAVExternalSyncDeviceDelegate]. Its methods are shared by every object and find the
// object's [AVExternalSyncDeviceDelegateConfig] with [objc.DelegateConfig].
var delegateClassAVExternalSyncDeviceDelegate = objc.NewDelegateClass("AVExternalSyncDeviceDelegate",
	objc.DelegateMethod{
		Selector: "externalSyncDevice:failedWithError:",
		Fn: func(self objc.ID, _cmd objc.SEL, deviceID objc.ID, error_ID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*AVExternalSyncDeviceDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.ExternalSyncDeviceFailedWithError == nil {
				return
			}
			fn := _delegateConfig.ExternalSyncDeviceFailedWithError
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("AVExternalSyncDeviceDelegate", "externalSyncDevice:failedWithError:")
				}
			}()
			device := AVExternalSyncDeviceFromID(deviceID)
			error_ := foundation.NSErrorFromID(error_ID)
			fn(device, error_)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "externalSyncDeviceStatusDidChange:",
		Fn: func(self objc.ID, _cmd objc.SEL, deviceID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*AVExternalSyncDeviceDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.ExternalSyncDeviceStatusDidChange == nil {
				return
			}
			fn := _delegateConfig.ExternalSyncDeviceStatusDidChange
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("AVExternalSyncDeviceDelegate", "externalSyncDeviceStatusDidChange:")
				}
			}()
			device := AVExternalSyncDeviceFromID(deviceID)
			fn(device)
			_delegateDone = true
		},
	},
)
