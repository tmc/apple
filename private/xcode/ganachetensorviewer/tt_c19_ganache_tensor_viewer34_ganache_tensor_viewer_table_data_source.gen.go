// Code generated from Apple documentation for ganachetensorviewer. DO NOT EDIT.

package ganachetensorviewer

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheTensorViewerTableDataSource] class.
var (
	_GanacheTensorViewerTableDataSourceClass     GanacheTensorViewerTableDataSourceClass
	_GanacheTensorViewerTableDataSourceClassOnce sync.Once
)

func getGanacheTensorViewerTableDataSourceClass() GanacheTensorViewerTableDataSourceClass {
	_GanacheTensorViewerTableDataSourceClassOnce.Do(func() {
		_GanacheTensorViewerTableDataSourceClass = GanacheTensorViewerTableDataSourceClass{class: objc.GetClass("_TtC19GanacheTensorViewer34GanacheTensorViewerTableDataSource")}
	})
	return _GanacheTensorViewerTableDataSourceClass
}

// GetGanacheTensorViewerTableDataSourceClass returns the class object for _TtC19GanacheTensorViewer34GanacheTensorViewerTableDataSource.
func GetGanacheTensorViewerTableDataSourceClass() GanacheTensorViewerTableDataSourceClass {
	return getGanacheTensorViewerTableDataSourceClass()
}

type GanacheTensorViewerTableDataSourceClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheTensorViewerTableDataSourceClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheTensorViewerTableDataSourceClass) Alloc() GanacheTensorViewerTableDataSource {
	rv := objc.SendIfResponds[GanacheTensorViewerTableDataSource](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GanacheTensorViewerTableDataSource.RowColumnValueAtRow]
//   - [GanacheTensorViewerTableDataSource.RowDisplayValueAtRow]
//   - [GanacheTensorViewerTableDataSource.OffsetDisplayValueAtRow]
//   - [GanacheTensorViewerTableDataSource.RowAtOffset]
//   - [GanacheTensorViewerTableDataSource.ValueForFieldAtIndexRowTypeDataRowDataComponentError]
//   - [GanacheTensorViewerTableDataSource.OpenResource]
//   - [GanacheTensorViewerTableDataSource.NumberOfFields]
//   - [GanacheTensorViewerTableDataSource.NumberOfRows]
//   - [GanacheTensorViewerTableDataSource.Field]
//   - [GanacheTensorViewerTableDataSource.Markers]
//   - [GanacheTensorViewerTableDataSource.TitleForRowColumn]
//   - [GanacheTensorViewerTableDataSource.SupportsOffset]
//   - [GanacheTensorViewerTableDataSource.Offset]
//   - [GanacheTensorViewerTableDataSource.SetOffset]
type GanacheTensorViewerTableDataSource struct {
	objectivec.Object
}

// GanacheTensorViewerTableDataSourceFromID constructs a [GanacheTensorViewerTableDataSource] from an objc.ID.
func GanacheTensorViewerTableDataSourceFromID(id objc.ID) GanacheTensorViewerTableDataSource {
	return GanacheTensorViewerTableDataSource{objectivec.Object{ID: id}}
}

// Ensure GanacheTensorViewerTableDataSource implements IGanacheTensorViewerTableDataSource.
var _ IGanacheTensorViewerTableDataSource = GanacheTensorViewerTableDataSource{}

// An interface definition for the [GanacheTensorViewerTableDataSource] class.
//
// # Methods
//
//   - [IGanacheTensorViewerTableDataSource.RowColumnValueAtRow]
//   - [IGanacheTensorViewerTableDataSource.RowDisplayValueAtRow]
//   - [IGanacheTensorViewerTableDataSource.OffsetDisplayValueAtRow]
//   - [IGanacheTensorViewerTableDataSource.RowAtOffset]
//   - [IGanacheTensorViewerTableDataSource.ValueForFieldAtIndexRowTypeDataRowDataComponentError]
//   - [IGanacheTensorViewerTableDataSource.OpenResource]
//   - [IGanacheTensorViewerTableDataSource.NumberOfFields]
//   - [IGanacheTensorViewerTableDataSource.NumberOfRows]
//   - [IGanacheTensorViewerTableDataSource.Field]
//   - [IGanacheTensorViewerTableDataSource.Markers]
//   - [IGanacheTensorViewerTableDataSource.TitleForRowColumn]
//   - [IGanacheTensorViewerTableDataSource.SupportsOffset]
//   - [IGanacheTensorViewerTableDataSource.Offset]
//   - [IGanacheTensorViewerTableDataSource.SetOffset]
type IGanacheTensorViewerTableDataSource interface {
	objectivec.IObject

	// Topic: Methods

	RowColumnValueAtRow(row uint64) int64
	RowDisplayValueAtRow(row uint64) int64
	OffsetDisplayValueAtRow(row uint64) uint64
	RowAtOffset(offset uint64) uint64
	ValueForFieldAtIndexRowTypeDataRowDataComponentError(index uint64, row uint64, type_ uint64, row2 uint64, component uint64) (objectivec.IObject, error)
	OpenResource(resource objectivec.IObject)
	NumberOfFields() uint64
	NumberOfRows() uint64
	Field() unsafe.Pointer
	Markers() foundation.INSArray
	TitleForRowColumn() string
	SupportsOffset() bool
	Offset() uint64
	SetOffset(value uint64)
}

// Init initializes the instance.
func (g GanacheTensorViewerTableDataSource) Init() GanacheTensorViewerTableDataSource {
	rv := objc.SendIfResponds[GanacheTensorViewerTableDataSource](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheTensorViewerTableDataSource) Autorelease() GanacheTensorViewerTableDataSource {
	rv := objc.SendIfResponds[GanacheTensorViewerTableDataSource](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanacheTensorViewerTableDataSource creates a new GanacheTensorViewerTableDataSource instance.
func NewGanacheTensorViewerTableDataSource() GanacheTensorViewerTableDataSource {
	class := getGanacheTensorViewerTableDataSourceClass()
	rv := objc.SendIfResponds[GanacheTensorViewerTableDataSource](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (g GanacheTensorViewerTableDataSource) RowColumnValueAtRow(row uint64) int64 {
	rv := objc.SendIfResponds[int64](g.ID, objc.Sel("rowColumnValueAtRow:"), row)
	return rv
}
func (g GanacheTensorViewerTableDataSource) RowDisplayValueAtRow(row uint64) int64 {
	rv := objc.SendIfResponds[int64](g.ID, objc.Sel("rowDisplayValueAtRow:"), row)
	return rv
}
func (g GanacheTensorViewerTableDataSource) OffsetDisplayValueAtRow(row uint64) uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("offsetDisplayValueAtRow:"), row)
	return rv
}
func (g GanacheTensorViewerTableDataSource) RowAtOffset(offset uint64) uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("rowAtOffset:"), offset)
	return rv
}
func (g GanacheTensorViewerTableDataSource) ValueForFieldAtIndexRowTypeDataRowDataComponentError(index uint64, row uint64, type_ uint64, row2 uint64, component uint64) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.Send[objc.ID](g.ID, objc.Sel("valueForFieldAtIndex:row:type:dataRow:dataComponent:error:"), index, row, type_, row2, component, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (g GanacheTensorViewerTableDataSource) OpenResource(resource objectivec.IObject) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("openResource:"), resource)
}

func (g GanacheTensorViewerTableDataSource) NumberOfFields() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("numberOfFields"))
	return rv
}
func (g GanacheTensorViewerTableDataSource) NumberOfRows() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("numberOfRows"))
	return rv
}
func (g GanacheTensorViewerTableDataSource) Field() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("field"))
	return rv
}
func (g GanacheTensorViewerTableDataSource) Markers() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("markers"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (g GanacheTensorViewerTableDataSource) TitleForRowColumn() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("titleForRowColumn"))
	return foundation.NSStringFromID(rv).String()
}
func (g GanacheTensorViewerTableDataSource) SupportsOffset() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("supportsOffset"))
	return rv
}
func (g GanacheTensorViewerTableDataSource) Offset() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("offset"))
	return rv
}
func (g GanacheTensorViewerTableDataSource) SetOffset(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setOffset:"), value)
}
