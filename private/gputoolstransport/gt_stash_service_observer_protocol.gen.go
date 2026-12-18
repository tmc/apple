// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// GTStashServiceObserver protocol.
type GTStashServiceObserver interface {
	objectivec.IObject

	// NotifyItem protocol.
	NotifyItem(item objectivec.IObject)
}

// GTStashServiceObserverObject wraps an existing Objective-C object that conforms to the GTStashServiceObserver protocol.
type GTStashServiceObserverObject struct {
	objectivec.Object
}

func (o GTStashServiceObserverObject) BaseObject() objectivec.Object {
	return o.Object
}

// GTStashServiceObserverObjectFromID constructs a [GTStashServiceObserverObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func GTStashServiceObserverObjectFromID(id objc.ID) GTStashServiceObserverObject {
	return GTStashServiceObserverObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o GTStashServiceObserverObject) NotifyItem(item objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("notifyItem:"), item)
}
