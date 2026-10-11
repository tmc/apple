// Code generated from Apple documentation for ganachetensorviewer. DO NOT EDIT.

package ganachetensorviewer

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// GanacheBufferViewerSingleFieldDataSource protocol.
type GanacheBufferViewerSingleFieldDataSource interface {
	objectivec.IObject

	// ValueForFieldAtIndexRowTypeDataRowDataComponentError protocol.
	ValueForFieldAtIndexRowTypeDataRowDataComponentError(index uint64, row uint64, type_ uint64, row2 uint64, component uint64, error_ []objectivec.IObject) objectivec.IObject
}

// GanacheBufferViewerSingleFieldDataSourceObject wraps an existing Objective-C object that conforms to the GanacheBufferViewerSingleFieldDataSource protocol.
type GanacheBufferViewerSingleFieldDataSourceObject struct {
	objectivec.Object
}

func (o GanacheBufferViewerSingleFieldDataSourceObject) BaseObject() objectivec.Object {
	return o.Object
}

// GanacheBufferViewerSingleFieldDataSourceObjectFromID constructs a [GanacheBufferViewerSingleFieldDataSourceObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func GanacheBufferViewerSingleFieldDataSourceObjectFromID(id objc.ID) GanacheBufferViewerSingleFieldDataSourceObject {
	return GanacheBufferViewerSingleFieldDataSourceObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o GanacheBufferViewerSingleFieldDataSourceObject) ValueForFieldAtIndexRowTypeDataRowDataComponentError(index uint64, row uint64, type_ uint64, row2 uint64, component uint64, error_ []objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("valueForFieldAtIndex:row:type:dataRow:dataComponent:error:"), index, row, type_, row2, component, objectivec.IObjectSliceToNSArray(error_))
	return objectivec.Object{ID: rv}
}
