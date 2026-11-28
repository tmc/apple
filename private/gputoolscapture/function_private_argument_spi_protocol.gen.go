// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// MTLFunctionPrivateArgumentSPI protocol.
type MTLFunctionPrivateArgumentSPI interface {
	objectivec.IObject

	// Name protocol.
	Name() objectivec.IObject

	// Qualifier protocol.
	Qualifier() objectivec.IObject

	// TypeName protocol.
	TypeName() objectivec.IObject
}

// MTLFunctionPrivateArgumentSPIObject wraps an existing Objective-C object that conforms to the MTLFunctionPrivateArgumentSPI protocol.
type MTLFunctionPrivateArgumentSPIObject struct {
	objectivec.Object
}

func (o MTLFunctionPrivateArgumentSPIObject) BaseObject() objectivec.Object {
	return o.Object
}

// MTLFunctionPrivateArgumentSPIObjectFromID constructs a [MTLFunctionPrivateArgumentSPIObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func MTLFunctionPrivateArgumentSPIObjectFromID(id objc.ID) MTLFunctionPrivateArgumentSPIObject {
	return MTLFunctionPrivateArgumentSPIObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o MTLFunctionPrivateArgumentSPIObject) Name() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("name"))
	return objectivec.Object{ID: rv}
}
func (o MTLFunctionPrivateArgumentSPIObject) Qualifier() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("qualifier"))
	return objectivec.Object{ID: rv}
}
func (o MTLFunctionPrivateArgumentSPIObject) TypeName() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("typeName"))
	return objectivec.Object{ID: rv}
}
