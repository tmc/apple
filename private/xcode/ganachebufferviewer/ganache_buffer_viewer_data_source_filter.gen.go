// Code generated from Apple documentation for ganachebufferviewer. DO NOT EDIT.

package ganachebufferviewer

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheBufferViewerDataSourceFilter] class.
var (
	_GanacheBufferViewerDataSourceFilterClass     GanacheBufferViewerDataSourceFilterClass
	_GanacheBufferViewerDataSourceFilterClassOnce sync.Once
)

func getGanacheBufferViewerDataSourceFilterClass() GanacheBufferViewerDataSourceFilterClass {
	_GanacheBufferViewerDataSourceFilterClassOnce.Do(func() {
		_GanacheBufferViewerDataSourceFilterClass = GanacheBufferViewerDataSourceFilterClass{class: objc.GetClass("GanacheBufferViewerDataSourceFilter")}
	})
	return _GanacheBufferViewerDataSourceFilterClass
}

// GetGanacheBufferViewerDataSourceFilterClass returns the class object for GanacheBufferViewerDataSourceFilter.
func GetGanacheBufferViewerDataSourceFilterClass() GanacheBufferViewerDataSourceFilterClass {
	return getGanacheBufferViewerDataSourceFilterClass()
}

type GanacheBufferViewerDataSourceFilterClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheBufferViewerDataSourceFilterClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheBufferViewerDataSourceFilterClass) Alloc() GanacheBufferViewerDataSourceFilter {
	rv := objc.SendIfResponds[GanacheBufferViewerDataSourceFilter](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GanacheBufferViewerDataSourceFilter.Cancel]
//   - [GanacheBufferViewerDataSourceFilter.Count]
//   - [GanacheBufferViewerDataSourceFilter.CountColumns]
//   - [GanacheBufferViewerDataSourceFilter.FirstMatch]
//   - [GanacheBufferViewerDataSourceFilter.IndexAtRowColumn]
//   - [GanacheBufferViewerDataSourceFilter.MatchIndexAtRowColumn]
//   - [GanacheBufferViewerDataSourceFilter.NextMatch]
//   - [GanacheBufferViewerDataSourceFilter.PrevMatch]
//   - [GanacheBufferViewerDataSourceFilter.ResultMatchAtIndexRowColumn]
//   - [GanacheBufferViewerDataSourceFilter.InitWithDataSourceVisibleColumnsVisibleTypesTokenPredicateDelegate]
type GanacheBufferViewerDataSourceFilter struct {
	objectivec.Object
}

// GanacheBufferViewerDataSourceFilterFromID constructs a [GanacheBufferViewerDataSourceFilter] from an objc.ID.
func GanacheBufferViewerDataSourceFilterFromID(id objc.ID) GanacheBufferViewerDataSourceFilter {
	return GanacheBufferViewerDataSourceFilter{objectivec.Object{ID: id}}
}

// Ensure GanacheBufferViewerDataSourceFilter implements IGanacheBufferViewerDataSourceFilter.
var _ IGanacheBufferViewerDataSourceFilter = GanacheBufferViewerDataSourceFilter{}

// An interface definition for the [GanacheBufferViewerDataSourceFilter] class.
//
// # Methods
//
//   - [IGanacheBufferViewerDataSourceFilter.Cancel]
//   - [IGanacheBufferViewerDataSourceFilter.Count]
//   - [IGanacheBufferViewerDataSourceFilter.CountColumns]
//   - [IGanacheBufferViewerDataSourceFilter.FirstMatch]
//   - [IGanacheBufferViewerDataSourceFilter.IndexAtRowColumn]
//   - [IGanacheBufferViewerDataSourceFilter.MatchIndexAtRowColumn]
//   - [IGanacheBufferViewerDataSourceFilter.NextMatch]
//   - [IGanacheBufferViewerDataSourceFilter.PrevMatch]
//   - [IGanacheBufferViewerDataSourceFilter.ResultMatchAtIndexRowColumn]
//   - [IGanacheBufferViewerDataSourceFilter.InitWithDataSourceVisibleColumnsVisibleTypesTokenPredicateDelegate]
type IGanacheBufferViewerDataSourceFilter interface {
	objectivec.IObject

	// Topic: Methods

	Cancel()
	Count() int64
	CountColumns() uint64
	FirstMatch() int64
	IndexAtRowColumn(row uint64, column uint64) uint64
	MatchIndexAtRowColumn(row int64, column int64) int64
	NextMatch(match int64) int64
	PrevMatch(match int64) int64
	ResultMatchAtIndexRowColumn(index int64) (int64, int64, bool)
	InitWithDataSourceVisibleColumnsVisibleTypesTokenPredicateDelegate(source objectivec.IObject, columns objectivec.IObject, types objectivec.IObject, predicate objectivec.IObject, delegate objectivec.IObject) GanacheBufferViewerDataSourceFilter
}

// Init initializes the instance.
func (g GanacheBufferViewerDataSourceFilter) Init() GanacheBufferViewerDataSourceFilter {
	rv := objc.SendIfResponds[GanacheBufferViewerDataSourceFilter](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheBufferViewerDataSourceFilter) Autorelease() GanacheBufferViewerDataSourceFilter {
	rv := objc.SendIfResponds[GanacheBufferViewerDataSourceFilter](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanacheBufferViewerDataSourceFilter creates a new GanacheBufferViewerDataSourceFilter instance.
func NewGanacheBufferViewerDataSourceFilter() GanacheBufferViewerDataSourceFilter {
	class := getGanacheBufferViewerDataSourceFilterClass()
	rv := objc.SendIfResponds[GanacheBufferViewerDataSourceFilter](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGanacheBufferViewerDataSourceFilterWithDataSourceVisibleColumnsVisibleTypesTokenPredicateDelegate(source objectivec.IObject, columns objectivec.IObject, types objectivec.IObject, predicate objectivec.IObject, delegate objectivec.IObject) GanacheBufferViewerDataSourceFilter {
	instance := getGanacheBufferViewerDataSourceFilterClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDataSource:visibleColumns:visibleTypes:tokenPredicate:delegate:"), source, columns, types, predicate, delegate)
	return GanacheBufferViewerDataSourceFilterFromID(rv)
}

func (g GanacheBufferViewerDataSourceFilter) Cancel() {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("cancel"))
}
func (g GanacheBufferViewerDataSourceFilter) Count() int64 {
	rv := objc.SendIfResponds[int64](g.ID, objc.Sel("count"))
	return rv
}
func (g GanacheBufferViewerDataSourceFilter) CountColumns() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("countColumns"))
	return rv
}
func (g GanacheBufferViewerDataSourceFilter) FirstMatch() int64 {
	rv := objc.SendIfResponds[int64](g.ID, objc.Sel("firstMatch"))
	return rv
}
func (g GanacheBufferViewerDataSourceFilter) IndexAtRowColumn(row uint64, column uint64) uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("indexAtRow:column:"), row, column)
	return rv
}
func (g GanacheBufferViewerDataSourceFilter) MatchIndexAtRowColumn(row int64, column int64) int64 {
	rv := objc.SendIfResponds[int64](g.ID, objc.Sel("matchIndexAtRow:column:"), row, column)
	return rv
}
func (g GanacheBufferViewerDataSourceFilter) NextMatch(match int64) int64 {
	rv := objc.SendIfResponds[int64](g.ID, objc.Sel("nextMatch:"), match)
	return rv
}
func (g GanacheBufferViewerDataSourceFilter) PrevMatch(match int64) int64 {
	rv := objc.SendIfResponds[int64](g.ID, objc.Sel("prevMatch:"), match)
	return rv
}
func (g GanacheBufferViewerDataSourceFilter) ResultMatchAtIndexRowColumn(index int64) (int64, int64, bool) {
	var row int64
	var column int64
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("resultMatchAtIndex:row:column:"), index, unsafe.Pointer(&row), unsafe.Pointer(&column))
	return row, column, rv
}
func (g GanacheBufferViewerDataSourceFilter) InitWithDataSourceVisibleColumnsVisibleTypesTokenPredicateDelegate(source objectivec.IObject, columns objectivec.IObject, types objectivec.IObject, predicate objectivec.IObject, delegate objectivec.IObject) GanacheBufferViewerDataSourceFilter {
	rv := objc.SendIfResponds[GanacheBufferViewerDataSourceFilter](g.ID, objc.Sel("initWithDataSource:visibleColumns:visibleTypes:tokenPredicate:delegate:"), source, columns, types, predicate, delegate)
	return rv
}
