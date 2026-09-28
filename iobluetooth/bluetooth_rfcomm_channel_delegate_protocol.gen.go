// Code generated from Apple documentation for IOBluetooth. DO NOT EDIT.

package iobluetooth

import (
	"fmt"
	"unsafe"

	"github.com/tmc/apple/kernel"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

var _ = fmt.Sprintf

// IOBluetoothRFCOMMChannelDelegate protocol.
//
// See: https://developer.apple.com/documentation/IOBluetooth/IOBluetoothRFCOMMChannelDelegate
type IOBluetoothRFCOMMChannelDelegate interface {
	objectivec.IObject
}

// IOBluetoothRFCOMMChannelDelegateObject wraps an existing Objective-C object that conforms to the IOBluetoothRFCOMMChannelDelegate protocol.
type IOBluetoothRFCOMMChannelDelegateObject struct {
	objectivec.Object
}

func (o IOBluetoothRFCOMMChannelDelegateObject) BaseObject() objectivec.Object {
	return o.Object
}

// IOBluetoothRFCOMMChannelDelegateObjectFromID constructs a [IOBluetoothRFCOMMChannelDelegateObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func IOBluetoothRFCOMMChannelDelegateObjectFromID(id objc.ID) IOBluetoothRFCOMMChannelDelegateObject {
	return IOBluetoothRFCOMMChannelDelegateObject{
		Object: objectivec.ObjectFromID(id),
	}
}

// See: https://developer.apple.com/documentation/IOBluetooth/IOBluetoothRFCOMMChannelDelegate/rfcommChannelClosed(_:)
func (o IOBluetoothRFCOMMChannelDelegateObject) RfcommChannelClosed(rfcommChannel IIOBluetoothRFCOMMChannel) {
	objc.Send[struct{}](o.ID, objc.Sel("rfcommChannelClosed:"), rfcommChannel)
}

// See: https://developer.apple.com/documentation/IOBluetooth/IOBluetoothRFCOMMChannelDelegate/rfcommChannelControlSignalsChanged(_:)
func (o IOBluetoothRFCOMMChannelDelegateObject) RfcommChannelControlSignalsChanged(rfcommChannel IIOBluetoothRFCOMMChannel) {
	objc.Send[struct{}](o.ID, objc.Sel("rfcommChannelControlSignalsChanged:"), rfcommChannel)
}

// See: https://developer.apple.com/documentation/IOBluetooth/IOBluetoothRFCOMMChannelDelegate/rfcommChannelData(_:data:length:)
func (o IOBluetoothRFCOMMChannelDelegateObject) RfcommChannelDataDataLength(rfcommChannel IIOBluetoothRFCOMMChannel, dataPointer unsafe.Pointer, dataLength uintptr) {
	objc.Send[struct{}](o.ID, objc.Sel("rfcommChannelData:data:length:"), rfcommChannel, dataPointer, dataLength)
}

// See: https://developer.apple.com/documentation/IOBluetooth/IOBluetoothRFCOMMChannelDelegate/rfcommChannelFlowControlChanged(_:)
func (o IOBluetoothRFCOMMChannelDelegateObject) RfcommChannelFlowControlChanged(rfcommChannel IIOBluetoothRFCOMMChannel) {
	objc.Send[struct{}](o.ID, objc.Sel("rfcommChannelFlowControlChanged:"), rfcommChannel)
}

// See: https://developer.apple.com/documentation/IOBluetooth/IOBluetoothRFCOMMChannelDelegate/rfcommChannelOpenComplete(_:status:)
func (o IOBluetoothRFCOMMChannelDelegateObject) RfcommChannelOpenCompleteStatus(rfcommChannel IIOBluetoothRFCOMMChannel, error_ kernel.IOReturn) {
	objc.Send[struct{}](o.ID, objc.Sel("rfcommChannelOpenComplete:status:"), rfcommChannel, error_)
}

// See: https://developer.apple.com/documentation/IOBluetooth/IOBluetoothRFCOMMChannelDelegate/rfcommChannelQueueSpaceAvailable(_:)
func (o IOBluetoothRFCOMMChannelDelegateObject) RfcommChannelQueueSpaceAvailable(rfcommChannel IIOBluetoothRFCOMMChannel) {
	objc.Send[struct{}](o.ID, objc.Sel("rfcommChannelQueueSpaceAvailable:"), rfcommChannel)
}

// See: https://developer.apple.com/documentation/IOBluetooth/IOBluetoothRFCOMMChannelDelegate/rfcommChannelWriteComplete(_:refcon:status:)
func (o IOBluetoothRFCOMMChannelDelegateObject) RfcommChannelWriteCompleteRefconStatus(rfcommChannel IIOBluetoothRFCOMMChannel, refcon uintptr, error_ kernel.IOReturn) {
	objc.Send[struct{}](o.ID, objc.Sel("rfcommChannelWriteComplete:refcon:status:"), rfcommChannel, refcon, error_)
}

// See: https://developer.apple.com/documentation/IOBluetooth/IOBluetoothRFCOMMChannelDelegate/rfcommChannelWriteComplete(_:refcon:status:bytesWritten:)
func (o IOBluetoothRFCOMMChannelDelegateObject) RfcommChannelWriteCompleteRefconStatusBytesWritten(rfcommChannel IIOBluetoothRFCOMMChannel, refcon uintptr, error_ kernel.IOReturn, length uintptr) {
	objc.Send[struct{}](o.ID, objc.Sel("rfcommChannelWriteComplete:refcon:status:bytesWritten:"), rfcommChannel, refcon, error_, length)
}

// IOBluetoothRFCOMMChannelDelegateConfig holds optional typed callbacks for [IOBluetoothRFCOMMChannelDelegate] methods.
// Set non-nil fields to register the corresponding Objective-C delegate method.
// Methods with nil callbacks are not registered, so [NSObject.RespondsToSelector]
// returns false for them — matching the Objective-C delegate pattern exactly.
//
// See [Apple Documentation] for protocol details.
//
// [Apple Documentation]: https://developer.apple.com/documentation/iobluetooth/iobluetoothrfcommchanneldelegate
type IOBluetoothRFCOMMChannelDelegateConfig struct {

	// Instance Methods
	RfcommChannelClosed                func(rfcommChannel IOBluetoothRFCOMMChannel)
	RfcommChannelControlSignalsChanged func(rfcommChannel IOBluetoothRFCOMMChannel)
	RfcommChannelFlowControlChanged    func(rfcommChannel IOBluetoothRFCOMMChannel)
	RfcommChannelOpenCompleteStatus    func(rfcommChannel IOBluetoothRFCOMMChannel, error_ kernel.IOReturn)
	RfcommChannelQueueSpaceAvailable   func(rfcommChannel IOBluetoothRFCOMMChannel)
}

// NewIOBluetoothRFCOMMChannelDelegate creates an Objective-C object implementing the [IOBluetoothRFCOMMChannelDelegate] protocol.
//
// The object implements only the methods set in config, so
// [NSObject.RespondsToSelector] reports optional delegate methods
// accurately. Objects with the same set of methods share one Objective-C
// class, registered on first use, so creating many of them costs no
// class or callback registration. The caller owns the returned object;
// config is dropped when it deallocates.
//
// The returned [IOBluetoothRFCOMMChannelDelegateObject] satisfies the [IOBluetoothRFCOMMChannelDelegate] interface
// and can be passed directly to SetDelegate and similar methods.
//
// See [Apple Documentation] for protocol details.
//
// [Apple Documentation]: https://developer.apple.com/documentation/iobluetooth/iobluetoothrfcommchanneldelegate
func NewIOBluetoothRFCOMMChannelDelegate(config IOBluetoothRFCOMMChannelDelegateConfig) IOBluetoothRFCOMMChannelDelegateObject {
	instance, err := delegateClassIOBluetoothRFCOMMChannelDelegate.New(&config, []bool{
		config.RfcommChannelClosed != nil,
		config.RfcommChannelControlSignalsChanged != nil,
		config.RfcommChannelFlowControlChanged != nil,
		config.RfcommChannelOpenCompleteStatus != nil,
		config.RfcommChannelQueueSpaceAvailable != nil,
	})
	if err != nil {
		panic(fmt.Sprintf("NewIOBluetoothRFCOMMChannelDelegate: %v", err))
	}
	return IOBluetoothRFCOMMChannelDelegateObjectFromID(instance)
}

// delegateClassIOBluetoothRFCOMMChannelDelegate holds the Objective-C classes behind
// [NewIOBluetoothRFCOMMChannelDelegate]. Its methods are shared by every object and find the
// object's [IOBluetoothRFCOMMChannelDelegateConfig] with [objc.DelegateConfig].
var delegateClassIOBluetoothRFCOMMChannelDelegate = objc.NewDelegateClass("IOBluetoothRFCOMMChannelDelegate",
	objc.DelegateMethod{
		Selector: "rfcommChannelClosed:",
		Fn: func(self objc.ID, _cmd objc.SEL, rfcommChannelID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*IOBluetoothRFCOMMChannelDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.RfcommChannelClosed == nil {
				return
			}
			fn := _delegateConfig.RfcommChannelClosed
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("IOBluetoothRFCOMMChannelDelegate", "rfcommChannelClosed:")
				}
			}()
			rfcommChannel := IOBluetoothRFCOMMChannelFromID(rfcommChannelID)
			fn(rfcommChannel)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "rfcommChannelControlSignalsChanged:",
		Fn: func(self objc.ID, _cmd objc.SEL, rfcommChannelID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*IOBluetoothRFCOMMChannelDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.RfcommChannelControlSignalsChanged == nil {
				return
			}
			fn := _delegateConfig.RfcommChannelControlSignalsChanged
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("IOBluetoothRFCOMMChannelDelegate", "rfcommChannelControlSignalsChanged:")
				}
			}()
			rfcommChannel := IOBluetoothRFCOMMChannelFromID(rfcommChannelID)
			fn(rfcommChannel)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "rfcommChannelFlowControlChanged:",
		Fn: func(self objc.ID, _cmd objc.SEL, rfcommChannelID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*IOBluetoothRFCOMMChannelDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.RfcommChannelFlowControlChanged == nil {
				return
			}
			fn := _delegateConfig.RfcommChannelFlowControlChanged
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("IOBluetoothRFCOMMChannelDelegate", "rfcommChannelFlowControlChanged:")
				}
			}()
			rfcommChannel := IOBluetoothRFCOMMChannelFromID(rfcommChannelID)
			fn(rfcommChannel)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "rfcommChannelOpenComplete:status:",
		Fn: func(self objc.ID, _cmd objc.SEL, rfcommChannelID objc.ID, error_ kernel.IOReturn) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*IOBluetoothRFCOMMChannelDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.RfcommChannelOpenCompleteStatus == nil {
				return
			}
			fn := _delegateConfig.RfcommChannelOpenCompleteStatus
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("IOBluetoothRFCOMMChannelDelegate", "rfcommChannelOpenComplete:status:")
				}
			}()
			rfcommChannel := IOBluetoothRFCOMMChannelFromID(rfcommChannelID)
			fn(rfcommChannel, error_)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "rfcommChannelQueueSpaceAvailable:",
		Fn: func(self objc.ID, _cmd objc.SEL, rfcommChannelID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*IOBluetoothRFCOMMChannelDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.RfcommChannelQueueSpaceAvailable == nil {
				return
			}
			fn := _delegateConfig.RfcommChannelQueueSpaceAvailable
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("IOBluetoothRFCOMMChannelDelegate", "rfcommChannelQueueSpaceAvailable:")
				}
			}()
			rfcommChannel := IOBluetoothRFCOMMChannelFromID(rfcommChannelID)
			fn(rfcommChannel)
			_delegateDone = true
		},
	},
)
