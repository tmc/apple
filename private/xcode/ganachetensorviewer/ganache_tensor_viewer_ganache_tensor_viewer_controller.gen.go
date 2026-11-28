// Code generated from Apple documentation for ganachetensorviewer. DO NOT EDIT.

package ganachetensorviewer

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheTensorViewerGanacheTensorViewerController] class.
var (
	_GanacheTensorViewerGanacheTensorViewerControllerClass     GanacheTensorViewerGanacheTensorViewerControllerClass
	_GanacheTensorViewerGanacheTensorViewerControllerClassOnce sync.Once
)

func getGanacheTensorViewerGanacheTensorViewerControllerClass() GanacheTensorViewerGanacheTensorViewerControllerClass {
	_GanacheTensorViewerGanacheTensorViewerControllerClassOnce.Do(func() {
		_GanacheTensorViewerGanacheTensorViewerControllerClass = GanacheTensorViewerGanacheTensorViewerControllerClass{class: objc.GetClass("GanacheTensorViewer.GanacheTensorViewerController")}
	})
	return _GanacheTensorViewerGanacheTensorViewerControllerClass
}

// GetGanacheTensorViewerGanacheTensorViewerControllerClass returns the class object for GanacheTensorViewer.GanacheTensorViewerController.
func GetGanacheTensorViewerGanacheTensorViewerControllerClass() GanacheTensorViewerGanacheTensorViewerControllerClass {
	return getGanacheTensorViewerGanacheTensorViewerControllerClass()
}

type GanacheTensorViewerGanacheTensorViewerControllerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheTensorViewerGanacheTensorViewerControllerClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheTensorViewerGanacheTensorViewerControllerClass) Alloc() GanacheTensorViewerGanacheTensorViewerController {
	rv := objc.SendIfResponds[GanacheTensorViewerGanacheTensorViewerController](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheTensorViewerGanacheTensorViewerController struct {
	objectivec.Object
}

// GanacheTensorViewerGanacheTensorViewerControllerFromID constructs a [GanacheTensorViewerGanacheTensorViewerController] from an objc.ID.
func GanacheTensorViewerGanacheTensorViewerControllerFromID(id objc.ID) GanacheTensorViewerGanacheTensorViewerController {
	return GanacheTensorViewerGanacheTensorViewerController{objectivec.Object{ID: id}}
}

// Ensure GanacheTensorViewerGanacheTensorViewerController implements IGanacheTensorViewerGanacheTensorViewerController.
var _ IGanacheTensorViewerGanacheTensorViewerController = GanacheTensorViewerGanacheTensorViewerController{}

// An interface definition for the [GanacheTensorViewerGanacheTensorViewerController] class.
type IGanacheTensorViewerGanacheTensorViewerController interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheTensorViewerGanacheTensorViewerController) Autorelease() GanacheTensorViewerGanacheTensorViewerController {
	rv := objc.SendIfResponds[GanacheTensorViewerGanacheTensorViewerController](g.ID, objc.Sel("autorelease"))
	return rv
}
