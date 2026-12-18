// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// GTMTLCaptureService protocol.
type GTMTLCaptureService interface {
	objectivec.IObject

	// NextRequestID protocol.
	NextRequestID() uint64

	// Query protocol.
	Query(query objectivec.IObject) objectivec.IObject

	// StartWithDescriptorCompletionHandler protocol.
	StartWithDescriptorCompletionHandler(descriptor objectivec.IObject, handler GTCaptureCompletionStateHandler) objectivec.IObject

	// Stop protocol.
	Stop()

	// Update protocol.
	Update(update objectivec.IObject) objectivec.IObject
}

// GTMTLCaptureServiceObject wraps an existing Objective-C object that conforms to the GTMTLCaptureService protocol.
type GTMTLCaptureServiceObject struct {
	objectivec.Object
}

func (o GTMTLCaptureServiceObject) BaseObject() objectivec.Object {
	return o.Object
}

// GTMTLCaptureServiceObjectFromID constructs a [GTMTLCaptureServiceObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func GTMTLCaptureServiceObjectFromID(id objc.ID) GTMTLCaptureServiceObject {
	return GTMTLCaptureServiceObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o GTMTLCaptureServiceObject) NextRequestID() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("nextRequestID"))
	return rv
}
func (o GTMTLCaptureServiceObject) Query(query objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("query:"), query)
	return objectivec.Object{ID: rv}
}
func (o GTMTLCaptureServiceObject) StartWithDescriptorCompletionHandler(descriptor objectivec.IObject, handler GTCaptureCompletionStateHandler) objectivec.IObject {
	_block1, _cleanup1 := NewGTCaptureCompletionStateBlock(handler)
	defer _cleanup1()
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("startWithDescriptor:completionHandler:"), descriptor, _block1)
	return objectivec.Object{ID: rv}
}
func (o GTMTLCaptureServiceObject) Stop() {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("stop"))
}
func (o GTMTLCaptureServiceObject) Update(update objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("update:"), update)
	return objectivec.Object{ID: rv}
}
