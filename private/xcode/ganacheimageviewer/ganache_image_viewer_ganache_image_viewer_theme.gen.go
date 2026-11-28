// Code generated from Apple documentation for ganacheimageviewer. DO NOT EDIT.

package ganacheimageviewer

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheImageViewerGanacheImageViewerTheme] class.
var (
	_GanacheImageViewerGanacheImageViewerThemeClass     GanacheImageViewerGanacheImageViewerThemeClass
	_GanacheImageViewerGanacheImageViewerThemeClassOnce sync.Once
)

func getGanacheImageViewerGanacheImageViewerThemeClass() GanacheImageViewerGanacheImageViewerThemeClass {
	_GanacheImageViewerGanacheImageViewerThemeClassOnce.Do(func() {
		_GanacheImageViewerGanacheImageViewerThemeClass = GanacheImageViewerGanacheImageViewerThemeClass{class: objc.GetClass("GanacheImageViewer.GanacheImageViewerTheme")}
	})
	return _GanacheImageViewerGanacheImageViewerThemeClass
}

// GetGanacheImageViewerGanacheImageViewerThemeClass returns the class object for GanacheImageViewer.GanacheImageViewerTheme.
func GetGanacheImageViewerGanacheImageViewerThemeClass() GanacheImageViewerGanacheImageViewerThemeClass {
	return getGanacheImageViewerGanacheImageViewerThemeClass()
}

type GanacheImageViewerGanacheImageViewerThemeClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheImageViewerGanacheImageViewerThemeClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheImageViewerGanacheImageViewerThemeClass) Alloc() GanacheImageViewerGanacheImageViewerTheme {
	rv := objc.SendIfResponds[GanacheImageViewerGanacheImageViewerTheme](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheImageViewerGanacheImageViewerTheme struct {
	objectivec.Object
}

// GanacheImageViewerGanacheImageViewerThemeFromID constructs a [GanacheImageViewerGanacheImageViewerTheme] from an objc.ID.
func GanacheImageViewerGanacheImageViewerThemeFromID(id objc.ID) GanacheImageViewerGanacheImageViewerTheme {
	return GanacheImageViewerGanacheImageViewerTheme{objectivec.Object{ID: id}}
}

// Ensure GanacheImageViewerGanacheImageViewerTheme implements IGanacheImageViewerGanacheImageViewerTheme.
var _ IGanacheImageViewerGanacheImageViewerTheme = GanacheImageViewerGanacheImageViewerTheme{}

// An interface definition for the [GanacheImageViewerGanacheImageViewerTheme] class.
type IGanacheImageViewerGanacheImageViewerTheme interface {
	objectivec.IObject
}

// Init initializes the instance.
func (g GanacheImageViewerGanacheImageViewerTheme) Init() GanacheImageViewerGanacheImageViewerTheme {
	rv := objc.SendIfResponds[GanacheImageViewerGanacheImageViewerTheme](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheImageViewerGanacheImageViewerTheme) Autorelease() GanacheImageViewerGanacheImageViewerTheme {
	rv := objc.SendIfResponds[GanacheImageViewerGanacheImageViewerTheme](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanacheImageViewerGanacheImageViewerTheme creates a new GanacheImageViewerGanacheImageViewerTheme instance.
func NewGanacheImageViewerGanacheImageViewerTheme() GanacheImageViewerGanacheImageViewerTheme {
	class := getGanacheImageViewerGanacheImageViewerThemeClass()
	rv := objc.SendIfResponds[GanacheImageViewerGanacheImageViewerTheme](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (_GanacheImageViewerGanacheImageViewerThemeClass GanacheImageViewerGanacheImageViewerThemeClass) SetShared(shared objectivec.IObject) {
	objc.SendIfResponds[struct{}](objc.ID(_GanacheImageViewerGanacheImageViewerThemeClass.class), objc.Sel("setShared:"), shared)
}
