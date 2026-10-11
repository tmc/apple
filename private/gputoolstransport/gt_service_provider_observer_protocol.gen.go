// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// GTServiceProviderObserver protocol.
type GTServiceProviderObserver interface {
	objectivec.IObject

	// NotifyServiceListChanged protocol.
	NotifyServiceListChanged(changed objectivec.IObject)
}

// GTServiceProviderObserverObject wraps an existing Objective-C object that conforms to the GTServiceProviderObserver protocol.
type GTServiceProviderObserverObject struct {
	objectivec.Object
}

func (o GTServiceProviderObserverObject) BaseObject() objectivec.Object {
	return o.Object
}

// GTServiceProviderObserverObjectFromID constructs a [GTServiceProviderObserverObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func GTServiceProviderObserverObjectFromID(id objc.ID) GTServiceProviderObserverObject {
	return GTServiceProviderObserverObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o GTServiceProviderObserverObject) NotifyServiceListChanged(changed objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("notifyServiceListChanged:"), changed)
}
