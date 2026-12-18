// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// GTStashServicePrivate protocol.
type GTStashServicePrivate interface {
	objectivec.IObject

	// AddItemPathError protocol.
	AddItemPathError(item objectivec.IObject, path objectivec.IObject) (bool, error)

	// ClearStash protocol.
	ClearStash(stash *objc.ID) bool

	// StartSessionWithDescriptorError protocol.
	StartSessionWithDescriptorError(descriptor objectivec.IObject) (objectivec.IObject, error)

	// StopSessionWithSessionIdError protocol.
	StopSessionWithSessionIdError(id uint64) (bool, error)

	// UrlForItemError protocol.
	UrlForItemError(item objectivec.IObject) (objectivec.IObject, error)
}

// GTStashServicePrivateObject wraps an existing Objective-C object that conforms to the GTStashServicePrivate protocol.
type GTStashServicePrivateObject struct {
	objectivec.Object
}

func (o GTStashServicePrivateObject) BaseObject() objectivec.Object {
	return o.Object
}

// GTStashServicePrivateObjectFromID constructs a [GTStashServicePrivateObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func GTStashServicePrivateObjectFromID(id objc.ID) GTStashServicePrivateObject {
	return GTStashServicePrivateObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o GTStashServicePrivateObject) AddItemPathError(item objectivec.IObject, path objectivec.IObject) (bool, error) {
	if !objc.RespondsToSelector(o.ID, objc.Sel("addItem:path:error:")) {
		return false, &objc.UnrecognizedSelectorError{Selector: "addItem:path:error:"}
	}
	rv, err := objc.SendWithError[bool](o.ID, objc.Sel("addItem:path:error:"), item, path)
	if err != nil {
		return false, err
	}
	return rv, nil
}
func (o GTStashServicePrivateObject) ClearStash(stash *objc.ID) bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("clearStash:"), unsafe.Pointer(stash))
	return rv
}
func (o GTStashServicePrivateObject) StartSessionWithDescriptorError(descriptor objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(o.ID, objc.Sel("startSessionWithDescriptor:error:")) {
		return nil, &objc.UnrecognizedSelectorError{Selector: "startSessionWithDescriptor:error:"}
	}
	rv, err := objc.SendWithError[objc.ID](o.ID, objc.Sel("startSessionWithDescriptor:error:"), descriptor)
	if err != nil {
		return nil, err
	}
	return objectivec.Object{ID: rv}, nil
}
func (o GTStashServicePrivateObject) StopSessionWithSessionIdError(id uint64) (bool, error) {
	if !objc.RespondsToSelector(o.ID, objc.Sel("stopSessionWithSessionId:error:")) {
		return false, &objc.UnrecognizedSelectorError{Selector: "stopSessionWithSessionId:error:"}
	}
	rv, err := objc.SendWithError[bool](o.ID, objc.Sel("stopSessionWithSessionId:error:"), id)
	if err != nil {
		return false, err
	}
	return rv, nil
}
func (o GTStashServicePrivateObject) UrlForItemError(item objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(o.ID, objc.Sel("urlForItem:error:")) {
		return nil, &objc.UnrecognizedSelectorError{Selector: "urlForItem:error:"}
	}
	rv, err := objc.SendWithError[objc.ID](o.ID, objc.Sel("urlForItem:error:"), item)
	if err != nil {
		return nil, err
	}
	return objectivec.Object{ID: rv}, nil
}
