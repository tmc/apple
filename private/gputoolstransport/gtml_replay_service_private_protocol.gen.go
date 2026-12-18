// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// GTMLReplayServicePrivate protocol.
type GTMLReplayServicePrivate interface {
	objectivec.IObject

	// FetchDeviceCapabilities protocol.
	FetchDeviceCapabilities(capabilities objectivec.IObject) objectivec.IObject

	// FetchIntermediates protocol.
	FetchIntermediates(intermediates objectivec.IObject) objectivec.IObject

	// FetchModelInfo protocol.
	FetchModelInfo(info objectivec.IObject) objectivec.IObject

	// FetchViewerGraph protocol.
	FetchViewerGraph(graph objectivec.IObject) objectivec.IObject

	// LoadCapture protocol.
	LoadCapture(capture objectivec.IObject) objectivec.IObject

	// LoadInputs protocol.
	LoadInputs(inputs objectivec.IObject) objectivec.IObject

	// LoadModel protocol.
	LoadModel(model objectivec.IObject) objectivec.IObject
}

// GTMLReplayServicePrivateObject wraps an existing Objective-C object that conforms to the GTMLReplayServicePrivate protocol.
type GTMLReplayServicePrivateObject struct {
	objectivec.Object
}

func (o GTMLReplayServicePrivateObject) BaseObject() objectivec.Object {
	return o.Object
}

// GTMLReplayServicePrivateObjectFromID constructs a [GTMLReplayServicePrivateObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func GTMLReplayServicePrivateObjectFromID(id objc.ID) GTMLReplayServicePrivateObject {
	return GTMLReplayServicePrivateObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o GTMLReplayServicePrivateObject) FetchDeviceCapabilities(capabilities objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("fetchDeviceCapabilities:"), capabilities)
	return objectivec.Object{ID: rv}
}
func (o GTMLReplayServicePrivateObject) FetchIntermediates(intermediates objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("fetchIntermediates:"), intermediates)
	return objectivec.Object{ID: rv}
}
func (o GTMLReplayServicePrivateObject) FetchModelInfo(info objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("fetchModelInfo:"), info)
	return objectivec.Object{ID: rv}
}
func (o GTMLReplayServicePrivateObject) FetchViewerGraph(graph objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("fetchViewerGraph:"), graph)
	return objectivec.Object{ID: rv}
}
func (o GTMLReplayServicePrivateObject) LoadCapture(capture objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("loadCapture:"), capture)
	return objectivec.Object{ID: rv}
}
func (o GTMLReplayServicePrivateObject) LoadInputs(inputs objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("loadInputs:"), inputs)
	return objectivec.Object{ID: rv}
}
func (o GTMLReplayServicePrivateObject) LoadModel(model objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("loadModel:"), model)
	return objectivec.Object{ID: rv}
}
