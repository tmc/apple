// Code generated from Apple documentation for ganachetensorviewer. DO NOT EDIT.

package ganachetensorviewer

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheTensorViewerController] class.
var (
	_GanacheTensorViewerControllerClass     GanacheTensorViewerControllerClass
	_GanacheTensorViewerControllerClassOnce sync.Once
)

func getGanacheTensorViewerControllerClass() GanacheTensorViewerControllerClass {
	_GanacheTensorViewerControllerClassOnce.Do(func() {
		_GanacheTensorViewerControllerClass = GanacheTensorViewerControllerClass{class: objc.GetClass("_TtC19GanacheTensorViewer29GanacheTensorViewerController")}
	})
	return _GanacheTensorViewerControllerClass
}

// GetGanacheTensorViewerControllerClass returns the class object for _TtC19GanacheTensorViewer29GanacheTensorViewerController.
func GetGanacheTensorViewerControllerClass() GanacheTensorViewerControllerClass {
	return getGanacheTensorViewerControllerClass()
}

type GanacheTensorViewerControllerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheTensorViewerControllerClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheTensorViewerControllerClass) Alloc() GanacheTensorViewerController {
	rv := objc.SendIfResponds[GanacheTensorViewerController](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheTensorViewerController struct {
	objectivec.Object
}

// GanacheTensorViewerControllerFromID constructs a [GanacheTensorViewerController] from an objc.ID.
func GanacheTensorViewerControllerFromID(id objc.ID) GanacheTensorViewerController {
	return GanacheTensorViewerController{objectivec.Object{ID: id}}
}

// NOTE: GanacheTensorViewerController struct embeds objectivec.Object (parent type unavailable) but
// IGanacheTensorViewerController embeds the parent interface; skip compile-time assertion.

// An interface definition for the [GanacheTensorViewerController] class.
type IGanacheTensorViewerController interface {
	objectivec.IObject
}

// Init initializes the instance.
func (g GanacheTensorViewerController) Init() GanacheTensorViewerController {
	rv := objc.SendIfResponds[GanacheTensorViewerController](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheTensorViewerController) Autorelease() GanacheTensorViewerController {
	rv := objc.SendIfResponds[GanacheTensorViewerController](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanacheTensorViewerController creates a new GanacheTensorViewerController instance.
func NewGanacheTensorViewerController() GanacheTensorViewerController {
	class := getGanacheTensorViewerControllerClass()
	rv := objc.SendIfResponds[GanacheTensorViewerController](objc.ID(class.class), objc.Sel("new"))
	return rv
}
