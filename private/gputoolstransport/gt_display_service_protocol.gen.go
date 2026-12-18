// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// GTDisplayService protocol.
type GTDisplayService interface {
	objectivec.IObject

	// ShowCompletionHandler protocol.
	ShowCompletionHandler(show objectivec.IObject, handler GTDisplayResponseHandler) objectivec.IObject

	// TerminateProcess protocol.
	TerminateProcess()

	// UpdateCompletionHandler protocol.
	UpdateCompletionHandler(update objectivec.IObject, handler GTDisplayResponseHandler) objectivec.IObject
}

// GTDisplayServiceObject wraps an existing Objective-C object that conforms to the GTDisplayService protocol.
type GTDisplayServiceObject struct {
	objectivec.Object
}

func (o GTDisplayServiceObject) BaseObject() objectivec.Object {
	return o.Object
}

// GTDisplayServiceObjectFromID constructs a [GTDisplayServiceObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func GTDisplayServiceObjectFromID(id objc.ID) GTDisplayServiceObject {
	return GTDisplayServiceObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o GTDisplayServiceObject) ShowCompletionHandler(show objectivec.IObject, handler GTDisplayResponseHandler) objectivec.IObject {
	_block1, _cleanup1 := NewGTDisplayResponseBlock(handler)
	defer _cleanup1()
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("show:completionHandler:"), show, _block1)
	return objectivec.Object{ID: rv}
}
func (o GTDisplayServiceObject) TerminateProcess() {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("terminateProcess"))
}
func (o GTDisplayServiceObject) UpdateCompletionHandler(update objectivec.IObject, handler GTDisplayResponseHandler) objectivec.IObject {
	_block1, _cleanup1 := NewGTDisplayResponseBlock(handler)
	defer _cleanup1()
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("update:completionHandler:"), update, _block1)
	return objectivec.Object{ID: rv}
}
