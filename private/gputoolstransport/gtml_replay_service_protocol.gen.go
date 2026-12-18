// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// GTMLReplayService protocol.
type GTMLReplayService interface {
	objectivec.IObject

	// FetchInputs protocol.
	FetchInputs(inputs objectivec.IObject) objectivec.IObject

	// LoadInference protocol.
	LoadInference(inference objectivec.IObject) objectivec.IObject

	// TerminateProcess protocol.
	TerminateProcess()
}

// GTMLReplayServiceObject wraps an existing Objective-C object that conforms to the GTMLReplayService protocol.
type GTMLReplayServiceObject struct {
	objectivec.Object
}

func (o GTMLReplayServiceObject) BaseObject() objectivec.Object {
	return o.Object
}

// GTMLReplayServiceObjectFromID constructs a [GTMLReplayServiceObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func GTMLReplayServiceObjectFromID(id objc.ID) GTMLReplayServiceObject {
	return GTMLReplayServiceObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o GTMLReplayServiceObject) FetchInputs(inputs objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("fetchInputs:"), inputs)
	return objectivec.Object{ID: rv}
}
func (o GTMLReplayServiceObject) LoadInference(inference objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("loadInference:"), inference)
	return objectivec.Object{ID: rv}
}
func (o GTMLReplayServiceObject) TerminateProcess() {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("terminateProcess"))
}
