// Code generated from Apple documentation for ganachebufferviewer. DO NOT EDIT.

package ganachebufferviewer

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// GanacheBufferViewerDataSource protocol.
type GanacheBufferViewerDataSource interface {
	objectivec.IObject

	// RowColumnValueAtRow protocol.
	RowColumnValueAtRow(row uint64) int64

	// RowDisplayValueAtRow protocol.
	RowDisplayValueAtRow(row uint64) int64

	// OffsetDisplayValueAtRow protocol.
	OffsetDisplayValueAtRow(row uint64) uint64

	// RowAtOffset protocol.
	RowAtOffset(offset uint64) uint64

	// OpenResource protocol.
	OpenResource(resource objectivec.IObject)
}

// GanacheBufferViewerDataSourceObject wraps an existing Objective-C object that conforms to the GanacheBufferViewerDataSource protocol.
type GanacheBufferViewerDataSourceObject struct {
	objectivec.Object
}

func (o GanacheBufferViewerDataSourceObject) BaseObject() objectivec.Object {
	return o.Object
}

// GanacheBufferViewerDataSourceObjectFromID constructs a [GanacheBufferViewerDataSourceObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func GanacheBufferViewerDataSourceObjectFromID(id objc.ID) GanacheBufferViewerDataSourceObject {
	return GanacheBufferViewerDataSourceObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o GanacheBufferViewerDataSourceObject) RowColumnValueAtRow(row uint64) int64 {
	rv := objc.SendIfResponds[int64](o.ID, objc.Sel("rowColumnValueAtRow:"), row)
	return rv
}
func (o GanacheBufferViewerDataSourceObject) RowDisplayValueAtRow(row uint64) int64 {
	rv := objc.SendIfResponds[int64](o.ID, objc.Sel("rowDisplayValueAtRow:"), row)
	return rv
}
func (o GanacheBufferViewerDataSourceObject) OffsetDisplayValueAtRow(row uint64) uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("offsetDisplayValueAtRow:"), row)
	return rv
}
func (o GanacheBufferViewerDataSourceObject) RowAtOffset(offset uint64) uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("rowAtOffset:"), offset)
	return rv
}
func (o GanacheBufferViewerDataSourceObject) OpenResource(resource objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("openResource:"), resource)
}
