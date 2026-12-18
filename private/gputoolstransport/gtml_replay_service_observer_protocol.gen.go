// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// GTMLReplayServiceObserver protocol.
type GTMLReplayServiceObserver interface {
	objectivec.IObject

	// NotifyError protocol.
	NotifyError(error_ objectivec.IObject)
}

// GTMLReplayServiceObserverObject wraps an existing Objective-C object that conforms to the GTMLReplayServiceObserver protocol.
type GTMLReplayServiceObserverObject struct {
	objectivec.Object
}

func (o GTMLReplayServiceObserverObject) BaseObject() objectivec.Object {
	return o.Object
}

// GTMLReplayServiceObserverObjectFromID constructs a [GTMLReplayServiceObserverObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func GTMLReplayServiceObserverObjectFromID(id objc.ID) GTMLReplayServiceObserverObject {
	return GTMLReplayServiceObserverObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o GTMLReplayServiceObserverObject) NotifyError(error_ objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("notifyError:"), error_)
}
