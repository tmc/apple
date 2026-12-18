// Code generated from Apple documentation for ganachetensorviewer. DO NOT EDIT.

package ganachetensorviewer

import (
	"sync"

	"github.com/tmc/apple/appkit"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheTensorViewerGanacheTensorViewerBufferStyle] class.
var (
	_GanacheTensorViewerGanacheTensorViewerBufferStyleClass     GanacheTensorViewerGanacheTensorViewerBufferStyleClass
	_GanacheTensorViewerGanacheTensorViewerBufferStyleClassOnce sync.Once
)

func getGanacheTensorViewerGanacheTensorViewerBufferStyleClass() GanacheTensorViewerGanacheTensorViewerBufferStyleClass {
	_GanacheTensorViewerGanacheTensorViewerBufferStyleClassOnce.Do(func() {
		_GanacheTensorViewerGanacheTensorViewerBufferStyleClass = GanacheTensorViewerGanacheTensorViewerBufferStyleClass{class: objc.GetClass("GanacheTensorViewer.GanacheTensorViewerBufferStyle")}
	})
	return _GanacheTensorViewerGanacheTensorViewerBufferStyleClass
}

// GetGanacheTensorViewerGanacheTensorViewerBufferStyleClass returns the class object for GanacheTensorViewer.GanacheTensorViewerBufferStyle.
func GetGanacheTensorViewerGanacheTensorViewerBufferStyleClass() GanacheTensorViewerGanacheTensorViewerBufferStyleClass {
	return getGanacheTensorViewerGanacheTensorViewerBufferStyleClass()
}

type GanacheTensorViewerGanacheTensorViewerBufferStyleClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheTensorViewerGanacheTensorViewerBufferStyleClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheTensorViewerGanacheTensorViewerBufferStyleClass) Alloc() GanacheTensorViewerGanacheTensorViewerBufferStyle {
	rv := objc.SendIfResponds[GanacheTensorViewerGanacheTensorViewerBufferStyle](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GanacheTensorViewerGanacheTensorViewerBufferStyle.DefaultCellSelection]
//   - [GanacheTensorViewerGanacheTensorViewerBufferStyle.HeaderHeight]
//   - [GanacheTensorViewerGanacheTensorViewerBufferStyle.RowPinned]
//   - [GanacheTensorViewerGanacheTensorViewerBufferStyle.SubtitleFont]
//   - [GanacheTensorViewerGanacheTensorViewerBufferStyle.TitleFont]
type GanacheTensorViewerGanacheTensorViewerBufferStyle struct {
	objectivec.Object
}

// GanacheTensorViewerGanacheTensorViewerBufferStyleFromID constructs a [GanacheTensorViewerGanacheTensorViewerBufferStyle] from an objc.ID.
func GanacheTensorViewerGanacheTensorViewerBufferStyleFromID(id objc.ID) GanacheTensorViewerGanacheTensorViewerBufferStyle {
	return GanacheTensorViewerGanacheTensorViewerBufferStyle{objectivec.Object{ID: id}}
}

// NOTE: GanacheTensorViewerGanacheTensorViewerBufferStyle embeds objectivec.Object because the parent type is
// unavailable, but IGanacheTensorViewerGanacheTensorViewerBufferStyle embeds IGanacheBufferViewerStyle, which that fallback
// cannot satisfy; skip compile-time assertion.

// An interface definition for the [GanacheTensorViewerGanacheTensorViewerBufferStyle] class.
//
// # Methods
//
//   - [IGanacheTensorViewerGanacheTensorViewerBufferStyle.DefaultCellSelection]
//   - [IGanacheTensorViewerGanacheTensorViewerBufferStyle.HeaderHeight]
//   - [IGanacheTensorViewerGanacheTensorViewerBufferStyle.RowPinned]
//   - [IGanacheTensorViewerGanacheTensorViewerBufferStyle.SubtitleFont]
//   - [IGanacheTensorViewerGanacheTensorViewerBufferStyle.TitleFont]
type IGanacheTensorViewerGanacheTensorViewerBufferStyle interface {
	IGanacheBufferViewerStyle

	// Topic: Methods

	DefaultCellSelection() bool
	HeaderHeight() int64
	RowPinned() bool
	SubtitleFont() appkit.NSFont
	TitleFont() appkit.NSFont
}

// Init initializes the instance.
func (g GanacheTensorViewerGanacheTensorViewerBufferStyle) Init() GanacheTensorViewerGanacheTensorViewerBufferStyle {
	rv := objc.SendIfResponds[GanacheTensorViewerGanacheTensorViewerBufferStyle](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheTensorViewerGanacheTensorViewerBufferStyle) Autorelease() GanacheTensorViewerGanacheTensorViewerBufferStyle {
	rv := objc.SendIfResponds[GanacheTensorViewerGanacheTensorViewerBufferStyle](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanacheTensorViewerGanacheTensorViewerBufferStyle creates a new GanacheTensorViewerGanacheTensorViewerBufferStyle instance.
func NewGanacheTensorViewerGanacheTensorViewerBufferStyle() GanacheTensorViewerGanacheTensorViewerBufferStyle {
	class := getGanacheTensorViewerGanacheTensorViewerBufferStyleClass()
	rv := objc.SendIfResponds[GanacheTensorViewerGanacheTensorViewerBufferStyle](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (_GanacheTensorViewerGanacheTensorViewerBufferStyleClass GanacheTensorViewerGanacheTensorViewerBufferStyleClass) DisplayNameForTypeDecorative(type_ uint64, decorative bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_GanacheTensorViewerGanacheTensorViewerBufferStyleClass.class), objc.Sel("displayNameForType:decorative:"), type_, decorative)
	return objectivec.Object{ID: rv}
}

func (g GanacheTensorViewerGanacheTensorViewerBufferStyle) DefaultCellSelection() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("defaultCellSelection"))
	return rv
}
func (g GanacheTensorViewerGanacheTensorViewerBufferStyle) HeaderHeight() int64 {
	rv := objc.SendIfResponds[int64](g.ID, objc.Sel("headerHeight"))
	return rv
}
func (g GanacheTensorViewerGanacheTensorViewerBufferStyle) RowPinned() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("rowPinned"))
	return rv
}
func (g GanacheTensorViewerGanacheTensorViewerBufferStyle) SubtitleFont() appkit.NSFont {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("subtitleFont"))
	return appkit.NSFontFromID(objc.ID(rv))
}
func (g GanacheTensorViewerGanacheTensorViewerBufferStyle) TitleFont() appkit.NSFont {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("titleFont"))
	return appkit.NSFontFromID(objc.ID(rv))
}
