// Code generated from Apple documentation for symbolicationdt. DO NOT EDIT.

package symbolicationdt

import (
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// NSObject protocol.
type NSObject interface {
	objectivec.IObject

	// IsEqual protocol.
	IsEqual(equal objectivec.IObject) bool

	// Class protocol.
	Class() objectivec.Class

	// Self protocol.
	Self() objectivec.IObject

	// PerformSelector protocol.
	PerformSelector(selector objc.SEL) objectivec.IObject

	// PerformSelectorWithObject protocol.
	PerformSelectorWithObject(selector objc.SEL, object objectivec.IObject) objectivec.IObject

	// PerformSelectorWithObjectWithObject protocol.
	PerformSelectorWithObjectWithObject(selector objc.SEL, object objectivec.IObject, object2 objectivec.IObject) objectivec.IObject

	// IsProxy protocol.
	IsProxy() bool

	// IsKindOfClass protocol.
	IsKindOfClass(_class objectivec.Class) bool

	// IsMemberOfClass protocol.
	IsMemberOfClass(_class objectivec.Class) bool

	// ConformsToProtocol protocol.
	ConformsToProtocol(protocol_ objectivec.IObject) bool

	// RespondsToSelector protocol.
	RespondsToSelector(selector objc.SEL) bool

	// Retain protocol.
	Retain() objectivec.IObject

	// Release protocol.
	Release() unsafe.Pointer

	// RetainCount protocol.
	RetainCount() uint64
}

// NSObjectObject wraps an existing Objective-C object that conforms to the NSObject protocol.
type NSObjectObject struct {
	objectivec.Object
}

func (o NSObjectObject) BaseObject() objectivec.Object {
	return o.Object
}

// NSObjectObjectFromID constructs a [NSObjectObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func NSObjectObjectFromID(id objc.ID) NSObjectObject {
	return NSObjectObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o NSObjectObject) IsEqual(equal objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("isEqual:"), equal)
	return rv
}
func (o NSObjectObject) Class() objectivec.Class {
	rv := objc.SendIfResponds[objectivec.Class](o.ID, objc.Sel("class"))
	return rv
}
func (o NSObjectObject) Self() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("self"))
	return objectivec.Object{ID: rv}
}
func (o NSObjectObject) PerformSelector(selector objc.SEL) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("performSelector:"), selector)
	return objectivec.Object{ID: rv}
}
func (o NSObjectObject) PerformSelectorWithObject(selector objc.SEL, object objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("performSelector:withObject:"), selector, object)
	return objectivec.Object{ID: rv}
}
func (o NSObjectObject) PerformSelectorWithObjectWithObject(selector objc.SEL, object objectivec.IObject, object2 objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("performSelector:withObject:withObject:"), selector, object, object2)
	return objectivec.Object{ID: rv}
}
func (o NSObjectObject) IsProxy() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("isProxy"))
	return rv
}
func (o NSObjectObject) IsKindOfClass(_class objectivec.Class) bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("isKindOfClass:"), _class)
	return rv
}
func (o NSObjectObject) IsMemberOfClass(_class objectivec.Class) bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("isMemberOfClass:"), _class)
	return rv
}
func (o NSObjectObject) ConformsToProtocol(protocol_ objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("conformsToProtocol:"), protocol_)
	return rv
}
func (o NSObjectObject) RespondsToSelector(selector objc.SEL) bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("respondsToSelector:"), selector)
	return rv
}
func (o NSObjectObject) Retain() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("retain"))
	return objectivec.Object{ID: rv}
}
func (o NSObjectObject) Release() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](o.ID, objc.Sel("release"))
	return rv
}
func (o NSObjectObject) RetainCount() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("retainCount"))
	return rv
}
