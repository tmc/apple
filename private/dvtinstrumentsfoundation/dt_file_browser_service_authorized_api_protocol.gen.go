// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// DTFileBrowserServiceAuthorizedAPI protocol.
type DTFileBrowserServiceAuthorizedAPI interface {
	objectivec.IObject

	// ContentsOfDirectoryAtPath protocol.
	ContentsOfDirectoryAtPath(path objectivec.IObject) objectivec.IObject

	// DataFromFileAtPath protocol.
	DataFromFileAtPath(path objectivec.IObject) objectivec.IObject

	// EntriesAtPath protocol.
	EntriesAtPath(path objectivec.IObject) objectivec.IObject

	// EntriesInPathsArray protocol.
	EntriesInPathsArray(array objectivec.IObject) objectivec.IObject

	// FileExistsAtPath protocol.
	FileExistsAtPath(path objectivec.IObject) objectivec.IObject

	// UpdateAttributesForItem protocol.
	UpdateAttributesForItem(item objectivec.IObject) objectivec.IObject
}

// DTFileBrowserServiceAuthorizedAPIObject wraps an existing Objective-C object that conforms to the DTFileBrowserServiceAuthorizedAPI protocol.
type DTFileBrowserServiceAuthorizedAPIObject struct {
	objectivec.Object
}

func (o DTFileBrowserServiceAuthorizedAPIObject) BaseObject() objectivec.Object {
	return o.Object
}

// DTFileBrowserServiceAuthorizedAPIObjectFromID constructs a [DTFileBrowserServiceAuthorizedAPIObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func DTFileBrowserServiceAuthorizedAPIObjectFromID(id objc.ID) DTFileBrowserServiceAuthorizedAPIObject {
	return DTFileBrowserServiceAuthorizedAPIObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o DTFileBrowserServiceAuthorizedAPIObject) ContentsOfDirectoryAtPath(path objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("contentsOfDirectoryAtPath:"), path)
	return objectivec.Object{ID: rv}
}
func (o DTFileBrowserServiceAuthorizedAPIObject) DataFromFileAtPath(path objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("dataFromFileAtPath:"), path)
	return objectivec.Object{ID: rv}
}
func (o DTFileBrowserServiceAuthorizedAPIObject) EntriesAtPath(path objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("entriesAtPath:"), path)
	return objectivec.Object{ID: rv}
}
func (o DTFileBrowserServiceAuthorizedAPIObject) EntriesInPathsArray(array objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("entriesInPathsArray:"), array)
	return objectivec.Object{ID: rv}
}
func (o DTFileBrowserServiceAuthorizedAPIObject) FileExistsAtPath(path objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("fileExistsAtPath:"), path)
	return objectivec.Object{ID: rv}
}
func (o DTFileBrowserServiceAuthorizedAPIObject) UpdateAttributesForItem(item objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("updateAttributesForItem:"), item)
	return objectivec.Object{ID: rv}
}
