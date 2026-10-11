// Code generated from Apple documentation for gputoolsreplay. DO NOT EDIT.

package gputoolsreplay

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// GTReplayerTextureViewPoolEntry protocol.
type GTReplayerTextureViewPoolEntry interface {
	objectivec.IObject

	// MaterializeTextureView protocol.
	MaterializeTextureView() objectivec.IObject
}

// GTReplayerTextureViewPoolEntryObject wraps an existing Objective-C object that conforms to the GTReplayerTextureViewPoolEntry protocol.
type GTReplayerTextureViewPoolEntryObject struct {
	objectivec.Object
}

func (o GTReplayerTextureViewPoolEntryObject) BaseObject() objectivec.Object {
	return o.Object
}

// GTReplayerTextureViewPoolEntryObjectFromID constructs a [GTReplayerTextureViewPoolEntryObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func GTReplayerTextureViewPoolEntryObjectFromID(id objc.ID) GTReplayerTextureViewPoolEntryObject {
	return GTReplayerTextureViewPoolEntryObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o GTReplayerTextureViewPoolEntryObject) MaterializeTextureView() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("materializeTextureView"))
	return objectivec.Object{ID: rv}
}
