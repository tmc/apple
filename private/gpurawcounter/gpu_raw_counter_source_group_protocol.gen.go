// Code generated from Apple documentation for gpurawcounter. DO NOT EDIT.

package gpurawcounter

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// GPURawCounterSourceGroup protocol.
type GPURawCounterSourceGroupProtocol interface {
	objectivec.IObject

	// StopSampling protocol.
	StopSampling() bool

	// StartSampling protocol.
	StartSampling() bool

	// StartSamplingWithError protocol.
	StartSamplingWithError() (bool, error)

	// StopSamplingWithError protocol.
	StopSamplingWithError() (bool, error)

	// SubDivideCounterListWithOptions protocol.
	SubDivideCounterListWithOptions(list objectivec.IObject, options objectivec.IObject) objectivec.IObject
}

// GPURawCounterSourceGroupProtocolObject wraps an existing Objective-C object that conforms to the GPURawCounterSourceGroupProtocol protocol.
type GPURawCounterSourceGroupProtocolObject struct {
	objectivec.Object
}

func (o GPURawCounterSourceGroupProtocolObject) BaseObject() objectivec.Object {
	return o.Object
}

// GPURawCounterSourceGroupProtocolObjectFromID constructs a [GPURawCounterSourceGroupProtocolObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func GPURawCounterSourceGroupProtocolObjectFromID(id objc.ID) GPURawCounterSourceGroupProtocolObject {
	return GPURawCounterSourceGroupProtocolObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o GPURawCounterSourceGroupProtocolObject) StopSampling() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("stopSampling"))
	return rv
}
func (o GPURawCounterSourceGroupProtocolObject) StartSampling() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("startSampling"))
	return rv
}
func (o GPURawCounterSourceGroupProtocolObject) StartSamplingWithError() (bool, error) {
	rv, err := objc.SendWithError[bool](o.ID, objc.Sel("startSamplingWithError:"))
	if err != nil {
		return false, err
	}
	return rv, nil
}
func (o GPURawCounterSourceGroupProtocolObject) StopSamplingWithError() (bool, error) {
	rv, err := objc.SendWithError[bool](o.ID, objc.Sel("stopSamplingWithError:"))
	if err != nil {
		return false, err
	}
	return rv, nil
}
func (o GPURawCounterSourceGroupProtocolObject) SubDivideCounterListWithOptions(list objectivec.IObject, options objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("subDivideCounterList:withOptions:"), list, options)
	return objectivec.Object{ID: rv}
}
