// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// DTGPUAGXCounterSourceProtocol protocol.
type DTGPUAGXCounterSourceProtocol interface {
	objectivec.IObject

	// RequestVendorFeatures protocol.
	RequestVendorFeatures(request uint64, features objectivec.IObject) bool

	// Resume protocol.
	Resume()

	// SampleAPS protocol.
	SampleAPS(aps StringUint64Uint64Uint32Uint32Handler)

	// SampleCountersCallback protocol.
	SampleCountersCallback(counters uint64, callback Uint64Uint64Uint64Uint64Uint32Uint32Handler)

	// Stop protocol.
	Stop()
}

// DTGPUAGXCounterSourceProtocolObject wraps an existing Objective-C object that conforms to the DTGPUAGXCounterSourceProtocol protocol.
type DTGPUAGXCounterSourceProtocolObject struct {
	objectivec.Object
}

func (o DTGPUAGXCounterSourceProtocolObject) BaseObject() objectivec.Object {
	return o.Object
}

// DTGPUAGXCounterSourceProtocolObjectFromID constructs a [DTGPUAGXCounterSourceProtocolObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func DTGPUAGXCounterSourceProtocolObjectFromID(id objc.ID) DTGPUAGXCounterSourceProtocolObject {
	return DTGPUAGXCounterSourceProtocolObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o DTGPUAGXCounterSourceProtocolObject) RequestVendorFeatures(request uint64, features objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("request:vendorFeatures:"), request, features)
	return rv
}
func (o DTGPUAGXCounterSourceProtocolObject) Resume() {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("resume"))
}
func (o DTGPUAGXCounterSourceProtocolObject) SampleAPS(aps StringUint64Uint64Uint32Uint32Handler) {
	_block0, _cleanup0 := NewStringUint64Uint64Uint32Uint32Block(aps)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("sampleAPS:"), objc.ID(_block0))
}
func (o DTGPUAGXCounterSourceProtocolObject) SampleCountersCallback(counters uint64, callback Uint64Uint64Uint64Uint64Uint32Uint32Handler) {
	_block1, _cleanup1 := NewUint64Uint64Uint64Uint64Uint32Uint32Block(callback)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("sampleCounters:callback:"), counters, objc.ID(_block1))
}
func (o DTGPUAGXCounterSourceProtocolObject) Stop() {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("stop"))
}
