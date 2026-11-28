// Code generated from Apple documentation for ganachetensorviewer. DO NOT EDIT.

package ganachetensorviewer

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheTensorViewerGanacheTensorViewerTableStyle] class.
var (
	_GanacheTensorViewerGanacheTensorViewerTableStyleClass     GanacheTensorViewerGanacheTensorViewerTableStyleClass
	_GanacheTensorViewerGanacheTensorViewerTableStyleClassOnce sync.Once
)

func getGanacheTensorViewerGanacheTensorViewerTableStyleClass() GanacheTensorViewerGanacheTensorViewerTableStyleClass {
	_GanacheTensorViewerGanacheTensorViewerTableStyleClassOnce.Do(func() {
		_GanacheTensorViewerGanacheTensorViewerTableStyleClass = GanacheTensorViewerGanacheTensorViewerTableStyleClass{class: objc.GetClass("GanacheTensorViewer.GanacheTensorViewerTableStyle")}
	})
	return _GanacheTensorViewerGanacheTensorViewerTableStyleClass
}

// GetGanacheTensorViewerGanacheTensorViewerTableStyleClass returns the class object for GanacheTensorViewer.GanacheTensorViewerTableStyle.
func GetGanacheTensorViewerGanacheTensorViewerTableStyleClass() GanacheTensorViewerGanacheTensorViewerTableStyleClass {
	return getGanacheTensorViewerGanacheTensorViewerTableStyleClass()
}

type GanacheTensorViewerGanacheTensorViewerTableStyleClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheTensorViewerGanacheTensorViewerTableStyleClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheTensorViewerGanacheTensorViewerTableStyleClass) Alloc() GanacheTensorViewerGanacheTensorViewerTableStyle {
	rv := objc.SendIfResponds[GanacheTensorViewerGanacheTensorViewerTableStyle](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GanacheTensorViewerGanacheTensorViewerTableStyle.DefaultCellSelection]
//   - [GanacheTensorViewerGanacheTensorViewerTableStyle.HeaderHeight]
//   - [GanacheTensorViewerGanacheTensorViewerTableStyle.RowPinned]
type GanacheTensorViewerGanacheTensorViewerTableStyle struct {
	objectivec.Object
}

// GanacheTensorViewerGanacheTensorViewerTableStyleFromID constructs a [GanacheTensorViewerGanacheTensorViewerTableStyle] from an objc.ID.
func GanacheTensorViewerGanacheTensorViewerTableStyleFromID(id objc.ID) GanacheTensorViewerGanacheTensorViewerTableStyle {
	return GanacheTensorViewerGanacheTensorViewerTableStyle{objectivec.Object{ID: id}}
}

// NOTE: GanacheTensorViewerGanacheTensorViewerTableStyle embeds objectivec.Object because the parent type is
// unavailable, but IGanacheTensorViewerGanacheTensorViewerTableStyle embeds IGanacheBufferViewerStyle, which that fallback
// cannot satisfy; skip compile-time assertion.

// An interface definition for the [GanacheTensorViewerGanacheTensorViewerTableStyle] class.
//
// # Methods
//
//   - [IGanacheTensorViewerGanacheTensorViewerTableStyle.DefaultCellSelection]
//   - [IGanacheTensorViewerGanacheTensorViewerTableStyle.HeaderHeight]
//   - [IGanacheTensorViewerGanacheTensorViewerTableStyle.RowPinned]
type IGanacheTensorViewerGanacheTensorViewerTableStyle interface {
	IGanacheBufferViewerStyle

	// Topic: Methods

	DefaultCellSelection() bool
	HeaderHeight() int64
	RowPinned() bool
}

// Init initializes the instance.
func (g GanacheTensorViewerGanacheTensorViewerTableStyle) Init() GanacheTensorViewerGanacheTensorViewerTableStyle {
	rv := objc.SendIfResponds[GanacheTensorViewerGanacheTensorViewerTableStyle](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheTensorViewerGanacheTensorViewerTableStyle) Autorelease() GanacheTensorViewerGanacheTensorViewerTableStyle {
	rv := objc.SendIfResponds[GanacheTensorViewerGanacheTensorViewerTableStyle](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanacheTensorViewerGanacheTensorViewerTableStyle creates a new GanacheTensorViewerGanacheTensorViewerTableStyle instance.
func NewGanacheTensorViewerGanacheTensorViewerTableStyle() GanacheTensorViewerGanacheTensorViewerTableStyle {
	class := getGanacheTensorViewerGanacheTensorViewerTableStyleClass()
	rv := objc.SendIfResponds[GanacheTensorViewerGanacheTensorViewerTableStyle](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (g GanacheTensorViewerGanacheTensorViewerTableStyle) DefaultCellSelection() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("defaultCellSelection"))
	return rv
}
func (g GanacheTensorViewerGanacheTensorViewerTableStyle) HeaderHeight() int64 {
	rv := objc.SendIfResponds[int64](g.ID, objc.Sel("headerHeight"))
	return rv
}
func (g GanacheTensorViewerGanacheTensorViewerTableStyle) RowPinned() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("rowPinned"))
	return rv
}
