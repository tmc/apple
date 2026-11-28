// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// MTLCounterSampleBuffer protocol.
type MTLCounterSampleBuffer interface {
	objectivec.IObject

	// Device protocol.
	Device() objectivec.IObject

	// Label protocol.
	Label() objectivec.IObject

	// ResolveCounterRange protocol.
	ResolveCounterRange(range_ foundation.NSRange) objectivec.IObject

	// SampleCount protocol.
	SampleCount() uint64
}

// MTLCounterSampleBufferObject wraps an existing Objective-C object that conforms to the MTLCounterSampleBuffer protocol.
type MTLCounterSampleBufferObject struct {
	objectivec.Object
}

func (o MTLCounterSampleBufferObject) BaseObject() objectivec.Object {
	return o.Object
}

// MTLCounterSampleBufferObjectFromID constructs a [MTLCounterSampleBufferObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func MTLCounterSampleBufferObjectFromID(id objc.ID) MTLCounterSampleBufferObject {
	return MTLCounterSampleBufferObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o MTLCounterSampleBufferObject) Device() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("device"))
	return objectivec.Object{ID: rv}
}
func (o MTLCounterSampleBufferObject) Label() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("label"))
	return objectivec.Object{ID: rv}
}
func (o MTLCounterSampleBufferObject) ResolveCounterRange(range_ foundation.NSRange) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("resolveCounterRange:"), range_)
	return objectivec.Object{ID: rv}
}
func (o MTLCounterSampleBufferObject) SampleCount() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("sampleCount"))
	return rv
}
