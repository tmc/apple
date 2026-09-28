// Code generated from Apple documentation for IOBluetooth. DO NOT EDIT.

package iobluetooth

import (
	"fmt"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

var _ = fmt.Sprintf

// A set of optional methods for receiving information about status changes for a connected Bluetooth hands-free phone or headset.
//
// See: https://developer.apple.com/documentation/IOBluetooth/IOBluetoothHandsFreeAudioGatewayDelegate
type IOBluetoothHandsFreeAudioGatewayDelegate interface {
	objectivec.IObject
}

// IOBluetoothHandsFreeAudioGatewayDelegateObject wraps an existing Objective-C object that conforms to the IOBluetoothHandsFreeAudioGatewayDelegate protocol.
type IOBluetoothHandsFreeAudioGatewayDelegateObject struct {
	objectivec.Object
}

func (o IOBluetoothHandsFreeAudioGatewayDelegateObject) BaseObject() objectivec.Object {
	return o.Object
}

// IOBluetoothHandsFreeAudioGatewayDelegateObjectFromID constructs a [IOBluetoothHandsFreeAudioGatewayDelegateObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func IOBluetoothHandsFreeAudioGatewayDelegateObjectFromID(id objc.ID) IOBluetoothHandsFreeAudioGatewayDelegateObject {
	return IOBluetoothHandsFreeAudioGatewayDelegateObject{
		Object: objectivec.ObjectFromID(id),
	}
}

// Tells the delegate the connected Bluetooth hands-free phone or headset is
// sending a hang-up signal.
//
// device: The remote hands-free Bluetooth device that’s sending a hang-up signal.
//
// hangup: A number that indicates whether the device is sending a hang-up signal.
// This value is always set to 1.
//
// See: https://developer.apple.com/documentation/IOBluetooth/IOBluetoothHandsFreeAudioGatewayDelegate/handsFree(_:hangup:)
func (o IOBluetoothHandsFreeAudioGatewayDelegateObject) HandsFreeHangup(device IIOBluetoothHandsFreeAudioGateway, hangup foundation.NSNumber) {
	objc.Send[struct{}](o.ID, objc.Sel("handsFree:hangup:"), device, hangup)
}

// Tells the delegate the connected Bluetooth hands-free phone or headset is
// redialing the last phone number.
//
// device: The audio gateway for the remote hands-free Bluetooth device.
//
// redial: A number that indicates whether the device is attempting to redial. This
// value is always set to 1.
//
// See: https://developer.apple.com/documentation/IOBluetooth/IOBluetoothHandsFreeAudioGatewayDelegate/handsFree(_:redial:)
func (o IOBluetoothHandsFreeAudioGatewayDelegateObject) HandsFreeRedial(device IIOBluetoothHandsFreeAudioGateway, redial foundation.NSNumber) {
	objc.Send[struct{}](o.ID, objc.Sel("handsFree:redial:"), device, redial)
}

// IOBluetoothHandsFreeAudioGatewayDelegateConfig holds optional typed callbacks for [IOBluetoothHandsFreeAudioGatewayDelegate] methods.
// Set non-nil fields to register the corresponding Objective-C delegate method.
// Methods with nil callbacks are not registered, so [NSObject.RespondsToSelector]
// returns false for them — matching the Objective-C delegate pattern exactly.
//
// See [Apple Documentation] for protocol details.
//
// [Apple Documentation]: https://developer.apple.com/documentation/iobluetooth/iobluetoothhandsfreeaudiogatewaydelegate
type IOBluetoothHandsFreeAudioGatewayDelegateConfig struct {

	// Receiving Status Change Information
	// HandsFreeHangup — Tells the delegate the connected Bluetooth hands-free phone or headset is sending a hang-up signal.
	HandsFreeHangup func(device IOBluetoothHandsFreeAudioGateway, hangup foundation.NSNumber)
	// HandsFreeRedial — Tells the delegate the connected Bluetooth hands-free phone or headset is redialing the last phone number.
	HandsFreeRedial func(device IOBluetoothHandsFreeAudioGateway, redial foundation.NSNumber)
}

// NewIOBluetoothHandsFreeAudioGatewayDelegate creates an Objective-C object implementing the [IOBluetoothHandsFreeAudioGatewayDelegate] protocol.
//
// The object implements only the methods set in config, so
// [NSObject.RespondsToSelector] reports optional delegate methods
// accurately. Objects with the same set of methods share one Objective-C
// class, registered on first use, so creating many of them costs no
// class or callback registration. The caller owns the returned object;
// config is dropped when it deallocates.
//
// The returned [IOBluetoothHandsFreeAudioGatewayDelegateObject] satisfies the [IOBluetoothHandsFreeAudioGatewayDelegate] interface
// and can be passed directly to SetDelegate and similar methods.
//
// See [Apple Documentation] for protocol details.
//
// [Apple Documentation]: https://developer.apple.com/documentation/iobluetooth/iobluetoothhandsfreeaudiogatewaydelegate
func NewIOBluetoothHandsFreeAudioGatewayDelegate(config IOBluetoothHandsFreeAudioGatewayDelegateConfig) IOBluetoothHandsFreeAudioGatewayDelegateObject {
	instance, err := delegateClassIOBluetoothHandsFreeAudioGatewayDelegate.New(&config, []bool{
		config.HandsFreeHangup != nil,
		config.HandsFreeRedial != nil,
	})
	if err != nil {
		panic(fmt.Sprintf("NewIOBluetoothHandsFreeAudioGatewayDelegate: %v", err))
	}
	return IOBluetoothHandsFreeAudioGatewayDelegateObjectFromID(instance)
}

// delegateClassIOBluetoothHandsFreeAudioGatewayDelegate holds the Objective-C classes behind
// [NewIOBluetoothHandsFreeAudioGatewayDelegate]. Its methods are shared by every object and find the
// object's [IOBluetoothHandsFreeAudioGatewayDelegateConfig] with [objc.DelegateConfig].
var delegateClassIOBluetoothHandsFreeAudioGatewayDelegate = objc.NewDelegateClass("IOBluetoothHandsFreeAudioGatewayDelegate",
	objc.DelegateMethod{
		Selector: "handsFree:hangup:",
		Fn: func(self objc.ID, _cmd objc.SEL, deviceID objc.ID, hangupID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*IOBluetoothHandsFreeAudioGatewayDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.HandsFreeHangup == nil {
				return
			}
			fn := _delegateConfig.HandsFreeHangup
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("IOBluetoothHandsFreeAudioGatewayDelegate", "handsFree:hangup:")
				}
			}()
			device := IOBluetoothHandsFreeAudioGatewayFromID(deviceID)
			hangup := foundation.NSNumberFromID(hangupID)
			fn(device, hangup)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "handsFree:redial:",
		Fn: func(self objc.ID, _cmd objc.SEL, deviceID objc.ID, redialID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*IOBluetoothHandsFreeAudioGatewayDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.HandsFreeRedial == nil {
				return
			}
			fn := _delegateConfig.HandsFreeRedial
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("IOBluetoothHandsFreeAudioGatewayDelegate", "handsFree:redial:")
				}
			}()
			device := IOBluetoothHandsFreeAudioGatewayFromID(deviceID)
			redial := foundation.NSNumberFromID(redialID)
			fn(device, redial)
			_delegateDone = true
		},
	},
)
