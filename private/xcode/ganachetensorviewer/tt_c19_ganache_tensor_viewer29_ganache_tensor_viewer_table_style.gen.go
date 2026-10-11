// Code generated from Apple documentation for ganachetensorviewer. DO NOT EDIT.

package ganachetensorviewer

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheTensorViewerTableStyle] class.
var (
	_GanacheTensorViewerTableStyleClass     GanacheTensorViewerTableStyleClass
	_GanacheTensorViewerTableStyleClassOnce sync.Once
)

func getGanacheTensorViewerTableStyleClass() GanacheTensorViewerTableStyleClass {
	_GanacheTensorViewerTableStyleClassOnce.Do(func() {
		_GanacheTensorViewerTableStyleClass = GanacheTensorViewerTableStyleClass{class: objc.GetClass("_TtC19GanacheTensorViewer29GanacheTensorViewerTableStyle")}
	})
	return _GanacheTensorViewerTableStyleClass
}

// GetGanacheTensorViewerTableStyleClass returns the class object for _TtC19GanacheTensorViewer29GanacheTensorViewerTableStyle.
func GetGanacheTensorViewerTableStyleClass() GanacheTensorViewerTableStyleClass {
	return getGanacheTensorViewerTableStyleClass()
}

type GanacheTensorViewerTableStyleClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheTensorViewerTableStyleClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheTensorViewerTableStyleClass) Alloc() GanacheTensorViewerTableStyle {
	rv := objc.SendIfResponds[GanacheTensorViewerTableStyle](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheTensorViewerTableStyle struct {
	objectivec.Object
}

// GanacheTensorViewerTableStyleFromID constructs a [GanacheTensorViewerTableStyle] from an objc.ID.
func GanacheTensorViewerTableStyleFromID(id objc.ID) GanacheTensorViewerTableStyle {
	return GanacheTensorViewerTableStyle{objectivec.Object{ID: id}}
}

// NOTE: GanacheTensorViewerTableStyle struct embeds objectivec.Object (parent type unavailable) but
// IGanacheTensorViewerTableStyle embeds the parent interface; skip compile-time assertion.

// An interface definition for the [GanacheTensorViewerTableStyle] class.
type IGanacheTensorViewerTableStyle interface {
	objectivec.IObject
}

// Init initializes the instance.
func (g GanacheTensorViewerTableStyle) Init() GanacheTensorViewerTableStyle {
	rv := objc.SendIfResponds[GanacheTensorViewerTableStyle](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheTensorViewerTableStyle) Autorelease() GanacheTensorViewerTableStyle {
	rv := objc.SendIfResponds[GanacheTensorViewerTableStyle](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanacheTensorViewerTableStyle creates a new GanacheTensorViewerTableStyle instance.
func NewGanacheTensorViewerTableStyle() GanacheTensorViewerTableStyle {
	class := getGanacheTensorViewerTableStyleClass()
	rv := objc.SendIfResponds[GanacheTensorViewerTableStyle](objc.ID(class.class), objc.Sel("new"))
	return rv
}
