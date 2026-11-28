// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// GTObservableService protocol.
type GTObservableService interface {
	objectivec.IObject

	// DeregisterObserver protocol.
	DeregisterObserver(observer uint64)

	// RegisterObserver protocol.
	RegisterObserver(observer objectivec.IObject) uint64
}

// GTObservableServiceObject wraps an existing Objective-C object that conforms to the GTObservableService protocol.
type GTObservableServiceObject struct {
	objectivec.Object
}

func (o GTObservableServiceObject) BaseObject() objectivec.Object {
	return o.Object
}

// GTObservableServiceObjectFromID constructs a [GTObservableServiceObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func GTObservableServiceObjectFromID(id objc.ID) GTObservableServiceObject {
	return GTObservableServiceObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o GTObservableServiceObject) DeregisterObserver(observer uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("deregisterObserver:"), observer)
}
func (o GTObservableServiceObject) RegisterObserver(observer objectivec.IObject) uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("registerObserver:"), observer)
	return rv
}
