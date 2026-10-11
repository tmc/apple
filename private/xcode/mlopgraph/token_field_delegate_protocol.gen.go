// Code generated from Apple documentation for mlopgraph. DO NOT EDIT.

package mlopgraph

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// NSTokenFieldDelegate protocol.
type NSTokenFieldDelegate interface {
	objectivec.IObject

	// TokenFieldCompletionsForSubstringIndexOfTokenIndexOfSelectedItem protocol.
	TokenFieldCompletionsForSubstringIndexOfTokenIndexOfSelectedItem(field objectivec.IObject, substring objectivec.IObject, token int64, item *int64) objectivec.IObject

	// TokenFieldShouldAddObjectsAtIndex protocol.
	TokenFieldShouldAddObjectsAtIndex(field objectivec.IObject, objects objectivec.IObject, index uint64) objectivec.IObject

	// TokenFieldDisplayStringForRepresentedObject protocol.
	TokenFieldDisplayStringForRepresentedObject(field objectivec.IObject, object objectivec.IObject) objectivec.IObject

	// TokenFieldEditingStringForRepresentedObject protocol.
	TokenFieldEditingStringForRepresentedObject(field objectivec.IObject, object objectivec.IObject) objectivec.IObject

	// TokenFieldRepresentedObjectForEditingString protocol.
	TokenFieldRepresentedObjectForEditingString(field objectivec.IObject, string_ objectivec.IObject) objectivec.IObject

	// TokenFieldWriteRepresentedObjectsToPasteboard protocol.
	TokenFieldWriteRepresentedObjectsToPasteboard(field objectivec.IObject, objects objectivec.IObject, pasteboard objectivec.IObject) bool

	// TokenFieldReadFromPasteboard protocol.
	TokenFieldReadFromPasteboard(field objectivec.IObject, pasteboard objectivec.IObject) objectivec.IObject

	// TokenFieldMenuForRepresentedObject protocol.
	TokenFieldMenuForRepresentedObject(field objectivec.IObject, object objectivec.IObject) objectivec.IObject

	// TokenFieldHasMenuForRepresentedObject protocol.
	TokenFieldHasMenuForRepresentedObject(field objectivec.IObject, object objectivec.IObject) bool

	// TokenFieldStyleForRepresentedObject protocol.
	TokenFieldStyleForRepresentedObject(field objectivec.IObject, object objectivec.IObject) uint64
}

// NSTokenFieldDelegateObject wraps an existing Objective-C object that conforms to the NSTokenFieldDelegate protocol.
type NSTokenFieldDelegateObject struct {
	objectivec.Object
}

func (o NSTokenFieldDelegateObject) BaseObject() objectivec.Object {
	return o.Object
}

// NSTokenFieldDelegateObjectFromID constructs a [NSTokenFieldDelegateObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func NSTokenFieldDelegateObjectFromID(id objc.ID) NSTokenFieldDelegateObject {
	return NSTokenFieldDelegateObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o NSTokenFieldDelegateObject) TokenFieldCompletionsForSubstringIndexOfTokenIndexOfSelectedItem(field objectivec.IObject, substring objectivec.IObject, token int64, item *int64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("tokenField:completionsForSubstring:indexOfToken:indexOfSelectedItem:"), field, substring, token, item)
	return objectivec.Object{ID: rv}
}
func (o NSTokenFieldDelegateObject) TokenFieldShouldAddObjectsAtIndex(field objectivec.IObject, objects objectivec.IObject, index uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("tokenField:shouldAddObjects:atIndex:"), field, objects, index)
	return objectivec.Object{ID: rv}
}
func (o NSTokenFieldDelegateObject) TokenFieldDisplayStringForRepresentedObject(field objectivec.IObject, object objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("tokenField:displayStringForRepresentedObject:"), field, object)
	return objectivec.Object{ID: rv}
}
func (o NSTokenFieldDelegateObject) TokenFieldEditingStringForRepresentedObject(field objectivec.IObject, object objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("tokenField:editingStringForRepresentedObject:"), field, object)
	return objectivec.Object{ID: rv}
}
func (o NSTokenFieldDelegateObject) TokenFieldRepresentedObjectForEditingString(field objectivec.IObject, string_ objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("tokenField:representedObjectForEditingString:"), field, string_)
	return objectivec.Object{ID: rv}
}
func (o NSTokenFieldDelegateObject) TokenFieldWriteRepresentedObjectsToPasteboard(field objectivec.IObject, objects objectivec.IObject, pasteboard objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("tokenField:writeRepresentedObjects:toPasteboard:"), field, objects, pasteboard)
	return rv
}
func (o NSTokenFieldDelegateObject) TokenFieldReadFromPasteboard(field objectivec.IObject, pasteboard objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("tokenField:readFromPasteboard:"), field, pasteboard)
	return objectivec.Object{ID: rv}
}
func (o NSTokenFieldDelegateObject) TokenFieldMenuForRepresentedObject(field objectivec.IObject, object objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("tokenField:menuForRepresentedObject:"), field, object)
	return objectivec.Object{ID: rv}
}
func (o NSTokenFieldDelegateObject) TokenFieldHasMenuForRepresentedObject(field objectivec.IObject, object objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("tokenField:hasMenuForRepresentedObject:"), field, object)
	return rv
}
func (o NSTokenFieldDelegateObject) TokenFieldStyleForRepresentedObject(field objectivec.IObject, object objectivec.IObject) uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("tokenField:styleForRepresentedObject:"), field, object)
	return rv
}
