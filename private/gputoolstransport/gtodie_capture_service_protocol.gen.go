// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// GTODIECaptureService protocol.
type GTODIECaptureService interface {
	objectivec.IObject

	// DeregisterObserver protocol.
	DeregisterObserver(observer uint64)

	// RegisterObserver protocol.
	RegisterObserver(observer objectivec.IObject) uint64

	// StartCaptureWithDescriptorError protocol.
	StartCaptureWithDescriptorError(descriptor objectivec.IObject) (uint64, error)

	// StopCapture protocol.
	StopCapture()
}

// GTODIECaptureServiceObject wraps an existing Objective-C object that conforms to the GTODIECaptureService protocol.
type GTODIECaptureServiceObject struct {
	objectivec.Object
}

func (o GTODIECaptureServiceObject) BaseObject() objectivec.Object {
	return o.Object
}

// GTODIECaptureServiceObjectFromID constructs a [GTODIECaptureServiceObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func GTODIECaptureServiceObjectFromID(id objc.ID) GTODIECaptureServiceObject {
	return GTODIECaptureServiceObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o GTODIECaptureServiceObject) DeregisterObserver(observer uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("deregisterObserver:"), observer)
}
func (o GTODIECaptureServiceObject) RegisterObserver(observer objectivec.IObject) uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("registerObserver:"), observer)
	return rv
}
func (o GTODIECaptureServiceObject) StartCaptureWithDescriptorError(descriptor objectivec.IObject) (uint64, error) {
	if !objc.RespondsToSelector(o.ID, objc.Sel("startCaptureWithDescriptor:error:")) {
		return 0, &objc.UnrecognizedSelectorError{Selector: "startCaptureWithDescriptor:error:"}
	}
	rv, err := objc.SendWithError[uint64](o.ID, objc.Sel("startCaptureWithDescriptor:error:"), descriptor)
	if err != nil {
		return 0, err
	}
	return rv, nil
}
func (o GTODIECaptureServiceObject) StopCapture() {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("stopCapture"))
}
