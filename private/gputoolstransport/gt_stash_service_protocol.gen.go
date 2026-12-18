// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// GTStashService protocol.
type GTStashService interface {
	objectivec.IObject

	// DeregisterObserver protocol.
	DeregisterObserver(observer uint64)

	// ListItemsWithError protocol.
	ListItemsWithError() (objectivec.IObject, error)

	// ListItemsWithSessionIdError protocol.
	ListItemsWithSessionIdError(id uint64) (objectivec.IObject, error)

	// RegisterObserver protocol.
	RegisterObserver(observer objectivec.IObject) uint64

	// RegisterObserverForSessionId protocol.
	RegisterObserverForSessionId(observer objectivec.IObject, id uint64) uint64

	// ReleaseItemError protocol.
	ReleaseItemError(item objectivec.IObject) (bool, error)

	// RetainItemError protocol.
	RetainItemError(item objectivec.IObject) (bool, error)
}

// GTStashServiceObject wraps an existing Objective-C object that conforms to the GTStashService protocol.
type GTStashServiceObject struct {
	objectivec.Object
}

func (o GTStashServiceObject) BaseObject() objectivec.Object {
	return o.Object
}

// GTStashServiceObjectFromID constructs a [GTStashServiceObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func GTStashServiceObjectFromID(id objc.ID) GTStashServiceObject {
	return GTStashServiceObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o GTStashServiceObject) DeregisterObserver(observer uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("deregisterObserver:"), observer)
}
func (o GTStashServiceObject) ListItemsWithError() (objectivec.IObject, error) {
	if !objc.RespondsToSelector(o.ID, objc.Sel("listItemsWithError:")) {
		return nil, &objc.UnrecognizedSelectorError{Selector: "listItemsWithError:"}
	}
	rv, err := objc.SendWithError[objc.ID](o.ID, objc.Sel("listItemsWithError:"))
	if err != nil {
		return nil, err
	}
	return objectivec.Object{ID: rv}, nil
}
func (o GTStashServiceObject) ListItemsWithSessionIdError(id uint64) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(o.ID, objc.Sel("listItemsWithSessionId:error:")) {
		return nil, &objc.UnrecognizedSelectorError{Selector: "listItemsWithSessionId:error:"}
	}
	rv, err := objc.SendWithError[objc.ID](o.ID, objc.Sel("listItemsWithSessionId:error:"), id)
	if err != nil {
		return nil, err
	}
	return objectivec.Object{ID: rv}, nil
}
func (o GTStashServiceObject) RegisterObserver(observer objectivec.IObject) uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("registerObserver:"), observer)
	return rv
}
func (o GTStashServiceObject) RegisterObserverForSessionId(observer objectivec.IObject, id uint64) uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("registerObserver:forSessionId:"), observer, id)
	return rv
}
func (o GTStashServiceObject) ReleaseItemError(item objectivec.IObject) (bool, error) {
	if !objc.RespondsToSelector(o.ID, objc.Sel("releaseItem:error:")) {
		return false, &objc.UnrecognizedSelectorError{Selector: "releaseItem:error:"}
	}
	rv, err := objc.SendWithError[bool](o.ID, objc.Sel("releaseItem:error:"), item)
	if err != nil {
		return false, err
	}
	return rv, nil
}
func (o GTStashServiceObject) RetainItemError(item objectivec.IObject) (bool, error) {
	if !objc.RespondsToSelector(o.ID, objc.Sel("retainItem:error:")) {
		return false, &objc.UnrecognizedSelectorError{Selector: "retainItem:error:"}
	}
	rv, err := objc.SendWithError[bool](o.ID, objc.Sel("retainItem:error:"), item)
	if err != nil {
		return false, err
	}
	return rv, nil
}
