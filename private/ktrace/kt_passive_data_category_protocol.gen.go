// Code generated from Apple documentation for ktrace. DO NOT EDIT.

package ktrace

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// KTPassiveDataCategory protocol.
type KTPassiveDataCategory interface {
	objectivec.IObject

	// IsAvailable protocol.
	IsAvailable() bool

	// DataCategoryName protocol.
	DataCategoryName() objectivec.IObject
}

// KTPassiveDataCategoryObject wraps an existing Objective-C object that conforms to the KTPassiveDataCategory protocol.
type KTPassiveDataCategoryObject struct {
	objectivec.Object
}

func (o KTPassiveDataCategoryObject) BaseObject() objectivec.Object {
	return o.Object
}

// KTPassiveDataCategoryObjectFromID constructs a [KTPassiveDataCategoryObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func KTPassiveDataCategoryObjectFromID(id objc.ID) KTPassiveDataCategoryObject {
	return KTPassiveDataCategoryObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o KTPassiveDataCategoryObject) IsAvailable() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("isAvailable"))
	return rv
}
func (o KTPassiveDataCategoryObject) DataCategoryName() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("dataCategoryName"))
	return objectivec.Object{ID: rv}
}
