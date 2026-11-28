// Code generated from Apple documentation for ganachetensorviewer. DO NOT EDIT.

package ganachetensorviewer

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheTensorViewerGanacheTensorViewerTableDataSource] class.
var (
	_GanacheTensorViewerGanacheTensorViewerTableDataSourceClass     GanacheTensorViewerGanacheTensorViewerTableDataSourceClass
	_GanacheTensorViewerGanacheTensorViewerTableDataSourceClassOnce sync.Once
)

func getGanacheTensorViewerGanacheTensorViewerTableDataSourceClass() GanacheTensorViewerGanacheTensorViewerTableDataSourceClass {
	_GanacheTensorViewerGanacheTensorViewerTableDataSourceClassOnce.Do(func() {
		_GanacheTensorViewerGanacheTensorViewerTableDataSourceClass = GanacheTensorViewerGanacheTensorViewerTableDataSourceClass{class: objc.GetClass("GanacheTensorViewer.GanacheTensorViewerTableDataSource")}
	})
	return _GanacheTensorViewerGanacheTensorViewerTableDataSourceClass
}

// GetGanacheTensorViewerGanacheTensorViewerTableDataSourceClass returns the class object for GanacheTensorViewer.GanacheTensorViewerTableDataSource.
func GetGanacheTensorViewerGanacheTensorViewerTableDataSourceClass() GanacheTensorViewerGanacheTensorViewerTableDataSourceClass {
	return getGanacheTensorViewerGanacheTensorViewerTableDataSourceClass()
}

type GanacheTensorViewerGanacheTensorViewerTableDataSourceClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheTensorViewerGanacheTensorViewerTableDataSourceClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheTensorViewerGanacheTensorViewerTableDataSourceClass) Alloc() GanacheTensorViewerGanacheTensorViewerTableDataSource {
	rv := objc.SendIfResponds[GanacheTensorViewerGanacheTensorViewerTableDataSource](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GanacheTensorViewerGanacheTensorViewerTableDataSource.Field]
//   - [GanacheTensorViewerGanacheTensorViewerTableDataSource.Markers]
//   - [GanacheTensorViewerGanacheTensorViewerTableDataSource.NumberOfFields]
//   - [GanacheTensorViewerGanacheTensorViewerTableDataSource.NumberOfRows]
//   - [GanacheTensorViewerGanacheTensorViewerTableDataSource.Offset]
//   - [GanacheTensorViewerGanacheTensorViewerTableDataSource.SetOffset]
//   - [GanacheTensorViewerGanacheTensorViewerTableDataSource.OffsetDisplayValueAtRow]
//   - [GanacheTensorViewerGanacheTensorViewerTableDataSource.OpenResource]
//   - [GanacheTensorViewerGanacheTensorViewerTableDataSource.RowAtOffset]
//   - [GanacheTensorViewerGanacheTensorViewerTableDataSource.RowColumnValueAtRow]
//   - [GanacheTensorViewerGanacheTensorViewerTableDataSource.RowDisplayValueAtRow]
//   - [GanacheTensorViewerGanacheTensorViewerTableDataSource.SupportsOffset]
//   - [GanacheTensorViewerGanacheTensorViewerTableDataSource.TitleForRowColumn]
//   - [GanacheTensorViewerGanacheTensorViewerTableDataSource.ValueForFieldAtIndexRowTypeDataRowDataComponentError]
type GanacheTensorViewerGanacheTensorViewerTableDataSource struct {
	objectivec.Object
}

// GanacheTensorViewerGanacheTensorViewerTableDataSourceFromID constructs a [GanacheTensorViewerGanacheTensorViewerTableDataSource] from an objc.ID.
func GanacheTensorViewerGanacheTensorViewerTableDataSourceFromID(id objc.ID) GanacheTensorViewerGanacheTensorViewerTableDataSource {
	return GanacheTensorViewerGanacheTensorViewerTableDataSource{objectivec.Object{ID: id}}
}

// Ensure GanacheTensorViewerGanacheTensorViewerTableDataSource implements IGanacheTensorViewerGanacheTensorViewerTableDataSource.
var _ IGanacheTensorViewerGanacheTensorViewerTableDataSource = GanacheTensorViewerGanacheTensorViewerTableDataSource{}

// An interface definition for the [GanacheTensorViewerGanacheTensorViewerTableDataSource] class.
//
// # Methods
//
//   - [IGanacheTensorViewerGanacheTensorViewerTableDataSource.Field]
//   - [IGanacheTensorViewerGanacheTensorViewerTableDataSource.Markers]
//   - [IGanacheTensorViewerGanacheTensorViewerTableDataSource.NumberOfFields]
//   - [IGanacheTensorViewerGanacheTensorViewerTableDataSource.NumberOfRows]
//   - [IGanacheTensorViewerGanacheTensorViewerTableDataSource.Offset]
//   - [IGanacheTensorViewerGanacheTensorViewerTableDataSource.SetOffset]
//   - [IGanacheTensorViewerGanacheTensorViewerTableDataSource.OffsetDisplayValueAtRow]
//   - [IGanacheTensorViewerGanacheTensorViewerTableDataSource.OpenResource]
//   - [IGanacheTensorViewerGanacheTensorViewerTableDataSource.RowAtOffset]
//   - [IGanacheTensorViewerGanacheTensorViewerTableDataSource.RowColumnValueAtRow]
//   - [IGanacheTensorViewerGanacheTensorViewerTableDataSource.RowDisplayValueAtRow]
//   - [IGanacheTensorViewerGanacheTensorViewerTableDataSource.SupportsOffset]
//   - [IGanacheTensorViewerGanacheTensorViewerTableDataSource.TitleForRowColumn]
//   - [IGanacheTensorViewerGanacheTensorViewerTableDataSource.ValueForFieldAtIndexRowTypeDataRowDataComponentError]
type IGanacheTensorViewerGanacheTensorViewerTableDataSource interface {
	objectivec.IObject

	// Topic: Methods

	Field() unsafe.Pointer
	Markers() foundation.INSArray
	NumberOfFields() uint64
	NumberOfRows() uint64
	Offset() uint64
	SetOffset(value uint64)
	OffsetDisplayValueAtRow(row uint64) uint64
	OpenResource(resource objectivec.IObject)
	RowAtOffset(offset uint64) uint64
	RowColumnValueAtRow(row uint64) int64
	RowDisplayValueAtRow(row uint64) int64
	SupportsOffset() bool
	TitleForRowColumn() string
	ValueForFieldAtIndexRowTypeDataRowDataComponentError(index uint64, row uint64, type_ uint64, row2 uint64, component uint64) (objectivec.IObject, error)
}

// Init initializes the instance.
func (g GanacheTensorViewerGanacheTensorViewerTableDataSource) Init() GanacheTensorViewerGanacheTensorViewerTableDataSource {
	rv := objc.SendIfResponds[GanacheTensorViewerGanacheTensorViewerTableDataSource](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheTensorViewerGanacheTensorViewerTableDataSource) Autorelease() GanacheTensorViewerGanacheTensorViewerTableDataSource {
	rv := objc.SendIfResponds[GanacheTensorViewerGanacheTensorViewerTableDataSource](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanacheTensorViewerGanacheTensorViewerTableDataSource creates a new GanacheTensorViewerGanacheTensorViewerTableDataSource instance.
func NewGanacheTensorViewerGanacheTensorViewerTableDataSource() GanacheTensorViewerGanacheTensorViewerTableDataSource {
	class := getGanacheTensorViewerGanacheTensorViewerTableDataSourceClass()
	rv := objc.SendIfResponds[GanacheTensorViewerGanacheTensorViewerTableDataSource](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (g GanacheTensorViewerGanacheTensorViewerTableDataSource) OffsetDisplayValueAtRow(row uint64) uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("offsetDisplayValueAtRow:"), row)
	return rv
}
func (g GanacheTensorViewerGanacheTensorViewerTableDataSource) OpenResource(resource objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("openResource:"), resource)
}
func (g GanacheTensorViewerGanacheTensorViewerTableDataSource) RowAtOffset(offset uint64) uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("rowAtOffset:"), offset)
	return rv
}
func (g GanacheTensorViewerGanacheTensorViewerTableDataSource) RowColumnValueAtRow(row uint64) int64 {
	rv := objc.SendIfResponds[int64](g.ID, objc.Sel("rowColumnValueAtRow:"), row)
	return rv
}
func (g GanacheTensorViewerGanacheTensorViewerTableDataSource) RowDisplayValueAtRow(row uint64) int64 {
	rv := objc.SendIfResponds[int64](g.ID, objc.Sel("rowDisplayValueAtRow:"), row)
	return rv
}
func (g GanacheTensorViewerGanacheTensorViewerTableDataSource) ValueForFieldAtIndexRowTypeDataRowDataComponentError(index uint64, row uint64, type_ uint64, row2 uint64, component uint64) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("valueForFieldAtIndex:row:type:dataRow:dataComponent:error:"), index, row, type_, row2, component, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

func (g GanacheTensorViewerGanacheTensorViewerTableDataSource) Field() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("field"))
	return rv
}
func (g GanacheTensorViewerGanacheTensorViewerTableDataSource) Markers() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("markers"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (g GanacheTensorViewerGanacheTensorViewerTableDataSource) NumberOfFields() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("numberOfFields"))
	return rv
}
func (g GanacheTensorViewerGanacheTensorViewerTableDataSource) NumberOfRows() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("numberOfRows"))
	return rv
}
func (g GanacheTensorViewerGanacheTensorViewerTableDataSource) Offset() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("offset"))
	return rv
}
func (g GanacheTensorViewerGanacheTensorViewerTableDataSource) SetOffset(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setOffset:"), value)
}
func (g GanacheTensorViewerGanacheTensorViewerTableDataSource) SupportsOffset() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("supportsOffset"))
	return rv
}
func (g GanacheTensorViewerGanacheTensorViewerTableDataSource) TitleForRowColumn() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("titleForRowColumn"))
	return foundation.NSStringFromID(rv).String()
}
