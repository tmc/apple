// Code generated from Apple documentation for gpurawcounter. DO NOT EDIT.

package gpurawcounter

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// GPURawCounterSourceGroup protocol.
type GPURawCounterSourceGroupProtocol interface {
	objectivec.IObject

	// AcceleratorPort protocol.
	AcceleratorPort() uint32

	// Features protocol.
	Features() objectivec.IObject

	// Name protocol.
	Name() objectivec.IObject

	// Options protocol.
	Options() objectivec.IObject

	// SampleMarker protocol.
	SampleMarker() uint64

	// SetOptions protocol.
	SetOptions(options objectivec.IObject)

	// SourceList protocol.
	SourceList() objectivec.IObject

	// StartSampling protocol.
	StartSampling() bool

	// StartSamplingWithError protocol.
	StartSamplingWithError() (bool, error)

	// StopSampling protocol.
	StopSampling() bool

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

func (o GPURawCounterSourceGroupProtocolObject) AcceleratorPort() uint32 {
	rv := objc.SendIfResponds[uint32](o.ID, objc.Sel("acceleratorPort"))
	return rv
}
func (o GPURawCounterSourceGroupProtocolObject) Features() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("features"))
	return objectivec.Object{ID: rv}
}
func (o GPURawCounterSourceGroupProtocolObject) Name() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("name"))
	return objectivec.Object{ID: rv}
}
func (o GPURawCounterSourceGroupProtocolObject) Options() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("options"))
	return objectivec.Object{ID: rv}
}
func (o GPURawCounterSourceGroupProtocolObject) SampleMarker() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("sampleMarker"))
	return rv
}
func (o GPURawCounterSourceGroupProtocolObject) SetOptions(options objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setOptions:"), options)
}
func (o GPURawCounterSourceGroupProtocolObject) SourceList() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("sourceList"))
	return objectivec.Object{ID: rv}
}
func (o GPURawCounterSourceGroupProtocolObject) StartSampling() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("startSampling"))
	return rv
}
func (o GPURawCounterSourceGroupProtocolObject) StartSamplingWithError() (bool, error) {
	if !objc.RespondsToSelector(o.ID, objc.Sel("startSamplingWithError:")) {
		return false, &objc.UnrecognizedSelectorError{Selector: "startSamplingWithError:"}
	}
	rv, err := objc.SendWithError[bool](o.ID, objc.Sel("startSamplingWithError:"))
	if err != nil {
		return false, err
	}
	return rv, nil
}
func (o GPURawCounterSourceGroupProtocolObject) StopSampling() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("stopSampling"))
	return rv
}
func (o GPURawCounterSourceGroupProtocolObject) StopSamplingWithError() (bool, error) {
	if !objc.RespondsToSelector(o.ID, objc.Sel("stopSamplingWithError:")) {
		return false, &objc.UnrecognizedSelectorError{Selector: "stopSamplingWithError:"}
	}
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
