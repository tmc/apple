// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// GTMTLReplayServiceObserver protocol.
type GTMTLReplayServiceObserver interface {
	objectivec.IObject

	// NotifyError protocol.
	NotifyError(error_ objectivec.IObject)
}

// GTMTLReplayServiceObserverObject wraps an existing Objective-C object that conforms to the GTMTLReplayServiceObserver protocol.
type GTMTLReplayServiceObserverObject struct {
	objectivec.Object
}

func (o GTMTLReplayServiceObserverObject) BaseObject() objectivec.Object {
	return o.Object
}

// GTMTLReplayServiceObserverObjectFromID constructs a [GTMTLReplayServiceObserverObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func GTMTLReplayServiceObserverObjectFromID(id objc.ID) GTMTLReplayServiceObserverObject {
	return GTMTLReplayServiceObserverObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o GTMTLReplayServiceObserverObject) NotifyError(error_ objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("notifyError:"), error_)
}
