// Code generated from Apple documentation for ganachebufferviewer. DO NOT EDIT.

package ganachebufferviewer

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// GanacheBufferViewerFieldsDataSource protocol.
type GanacheBufferViewerFieldsDataSource interface {
	objectivec.IObject

	// ValueForFieldRowTypeDataRowDataComponentError protocol.
	ValueForFieldRowTypeDataRowDataComponentError(field objectivec.IObject, row uint64, type_ uint64, row2 uint64, component uint64, error_ []objectivec.IObject) objectivec.IObject

	// ValueIsDimmedForFieldRow protocol.
	ValueIsDimmedForFieldRow(field objectivec.IObject, row uint64) bool
}

// GanacheBufferViewerFieldsDataSourceObject wraps an existing Objective-C object that conforms to the GanacheBufferViewerFieldsDataSource protocol.
type GanacheBufferViewerFieldsDataSourceObject struct {
	objectivec.Object
}

func (o GanacheBufferViewerFieldsDataSourceObject) BaseObject() objectivec.Object {
	return o.Object
}

// GanacheBufferViewerFieldsDataSourceObjectFromID constructs a [GanacheBufferViewerFieldsDataSourceObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func GanacheBufferViewerFieldsDataSourceObjectFromID(id objc.ID) GanacheBufferViewerFieldsDataSourceObject {
	return GanacheBufferViewerFieldsDataSourceObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o GanacheBufferViewerFieldsDataSourceObject) ValueForFieldRowTypeDataRowDataComponentError(field objectivec.IObject, row uint64, type_ uint64, row2 uint64, component uint64, error_ []objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("valueForField:row:type:dataRow:dataComponent:error:"), field, row, type_, row2, component, objectivec.IObjectSliceToNSArray(error_))
	return objectivec.Object{ID: rv}
}
func (o GanacheBufferViewerFieldsDataSourceObject) ValueIsDimmedForFieldRow(field objectivec.IObject, row uint64) bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("valueIsDimmedForField:row:"), field, row)
	return rv
}
