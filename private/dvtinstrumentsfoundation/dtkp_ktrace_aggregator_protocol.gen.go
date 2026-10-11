// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// DTKPKtraceAggregator protocol.
type DTKPKtraceAggregator interface {
	objectivec.IObject

	// Pause protocol.
	Pause() objectivec.IObject

	// Resume protocol.
	Resume() objectivec.IObject

	// Start protocol.
	Start() objectivec.IObject

	// Stop protocol.
	Stop() objectivec.IObject

	// SwapOutCurrentDatastream protocol.
	SwapOutCurrentDatastream(datastream []objectivec.IObject) objectivec.IObject
}

// DTKPKtraceAggregatorObject wraps an existing Objective-C object that conforms to the DTKPKtraceAggregator protocol.
type DTKPKtraceAggregatorObject struct {
	objectivec.Object
}

func (o DTKPKtraceAggregatorObject) BaseObject() objectivec.Object {
	return o.Object
}

// DTKPKtraceAggregatorObjectFromID constructs a [DTKPKtraceAggregatorObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func DTKPKtraceAggregatorObjectFromID(id objc.ID) DTKPKtraceAggregatorObject {
	return DTKPKtraceAggregatorObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o DTKPKtraceAggregatorObject) Pause() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("pause"))
	return objectivec.Object{ID: rv}
}
func (o DTKPKtraceAggregatorObject) Resume() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("resume"))
	return objectivec.Object{ID: rv}
}
func (o DTKPKtraceAggregatorObject) Start() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("start"))
	return objectivec.Object{ID: rv}
}
func (o DTKPKtraceAggregatorObject) Stop() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("stop"))
	return objectivec.Object{ID: rv}
}
func (o DTKPKtraceAggregatorObject) SwapOutCurrentDatastream(datastream []objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("swapOutCurrentDatastream:"), objectivec.IObjectSliceToNSArray(datastream))
	return objectivec.Object{ID: rv}
}
