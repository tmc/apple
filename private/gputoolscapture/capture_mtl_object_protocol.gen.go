// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// CaptureMTLObject protocol.
type CaptureMTLObject interface {
	objectivec.IObject

	// BaseObject protocol.
	GetBaseObject() objectivec.IObject

	// StreamReference protocol.
	StreamReference() uint64

	// Touch protocol.
	Touch()

	// TraceContext protocol.
	TraceContext() GTTraceContextRef

	// TraceStream protocol.
	TraceStream() GTTraceStreamRef
}

// CaptureMTLObjectObject wraps an existing Objective-C object that conforms to the CaptureMTLObject protocol.
type CaptureMTLObjectObject struct {
	objectivec.Object
}

func (o CaptureMTLObjectObject) BaseObject() objectivec.Object {
	return o.Object
}

// CaptureMTLObjectObjectFromID constructs a [CaptureMTLObjectObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func CaptureMTLObjectObjectFromID(id objc.ID) CaptureMTLObjectObject {
	return CaptureMTLObjectObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o CaptureMTLObjectObject) GetBaseObject() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("baseObject"))
	return objectivec.Object{ID: rv}
}
func (o CaptureMTLObjectObject) StreamReference() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("streamReference"))
	return rv
}
func (o CaptureMTLObjectObject) Touch() {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("touch"))
}
func (o CaptureMTLObjectObject) TraceContext() GTTraceContextRef {
	rv := objc.SendIfResponds[GTTraceContextRef](o.ID, objc.Sel("traceContext"))
	return rv
}
func (o CaptureMTLObjectObject) TraceStream() GTTraceStreamRef {
	rv := objc.SendIfResponds[GTTraceStreamRef](o.ID, objc.Sel("traceStream"))
	return rv
}
