// Code generated from Apple documentation for ganacheimageviewer. DO NOT EDIT.

package ganacheimageviewer

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheImageViewerTheme] class.
var (
	_GanacheImageViewerThemeClass     GanacheImageViewerThemeClass
	_GanacheImageViewerThemeClassOnce sync.Once
)

func getGanacheImageViewerThemeClass() GanacheImageViewerThemeClass {
	_GanacheImageViewerThemeClassOnce.Do(func() {
		_GanacheImageViewerThemeClass = GanacheImageViewerThemeClass{class: objc.GetClass("_TtC18GanacheImageViewer23GanacheImageViewerTheme")}
	})
	return _GanacheImageViewerThemeClass
}

// GetGanacheImageViewerThemeClass returns the class object for _TtC18GanacheImageViewer23GanacheImageViewerTheme.
func GetGanacheImageViewerThemeClass() GanacheImageViewerThemeClass {
	return getGanacheImageViewerThemeClass()
}

type GanacheImageViewerThemeClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheImageViewerThemeClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheImageViewerThemeClass) Alloc() GanacheImageViewerTheme {
	rv := objc.SendIfResponds[GanacheImageViewerTheme](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheImageViewerTheme struct {
	objectivec.Object
}

// GanacheImageViewerThemeFromID constructs a [GanacheImageViewerTheme] from an objc.ID.
func GanacheImageViewerThemeFromID(id objc.ID) GanacheImageViewerTheme {
	return GanacheImageViewerTheme{objectivec.Object{ID: id}}
}

// Ensure GanacheImageViewerTheme implements IGanacheImageViewerTheme.
var _ IGanacheImageViewerTheme = GanacheImageViewerTheme{}

// An interface definition for the [GanacheImageViewerTheme] class.
type IGanacheImageViewerTheme interface {
	objectivec.IObject
}

// Init initializes the instance.
func (g GanacheImageViewerTheme) Init() GanacheImageViewerTheme {
	rv := objc.SendIfResponds[GanacheImageViewerTheme](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheImageViewerTheme) Autorelease() GanacheImageViewerTheme {
	rv := objc.SendIfResponds[GanacheImageViewerTheme](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanacheImageViewerTheme creates a new GanacheImageViewerTheme instance.
func NewGanacheImageViewerTheme() GanacheImageViewerTheme {
	class := getGanacheImageViewerThemeClass()
	rv := objc.SendIfResponds[GanacheImageViewerTheme](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (_GanacheImageViewerThemeClass GanacheImageViewerThemeClass) Shared() GanacheImageViewerTheme {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_GanacheImageViewerThemeClass.class), objc.Sel("shared"))
	return GanacheImageViewerThemeFromID(rv)
}
func (_GanacheImageViewerThemeClass GanacheImageViewerThemeClass) SetShared(shared objectivec.IObject) {
	objc.SendIfResponds[objc.ID](objc.ID(_GanacheImageViewerThemeClass.class), objc.Sel("setShared:"), shared)
}
