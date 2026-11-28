// Code generated from Apple documentation for ganacheimageviewer. DO NOT EDIT.

package ganacheimageviewer

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
)

// The class instance for the [GanacheImageViewerGanacheImageUpdateTask] class.
var (
	_GanacheImageViewerGanacheImageUpdateTaskClass     GanacheImageViewerGanacheImageUpdateTaskClass
	_GanacheImageViewerGanacheImageUpdateTaskClassOnce sync.Once
)

func getGanacheImageViewerGanacheImageUpdateTaskClass() GanacheImageViewerGanacheImageUpdateTaskClass {
	_GanacheImageViewerGanacheImageUpdateTaskClassOnce.Do(func() {
		_GanacheImageViewerGanacheImageUpdateTaskClass = GanacheImageViewerGanacheImageUpdateTaskClass{class: objc.GetClass("GanacheImageViewer.GanacheImageUpdateTask")}
	})
	return _GanacheImageViewerGanacheImageUpdateTaskClass
}

// GetGanacheImageViewerGanacheImageUpdateTaskClass returns the class object for GanacheImageViewer.GanacheImageUpdateTask.
func GetGanacheImageViewerGanacheImageUpdateTaskClass() GanacheImageViewerGanacheImageUpdateTaskClass {
	return getGanacheImageViewerGanacheImageUpdateTaskClass()
}

type GanacheImageViewerGanacheImageUpdateTaskClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheImageViewerGanacheImageUpdateTaskClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheImageViewerGanacheImageUpdateTaskClass) Alloc() GanacheImageViewerGanacheImageUpdateTask {
	rv := objc.SendIfResponds[GanacheImageViewerGanacheImageUpdateTask](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheImageViewerGanacheImageUpdateTask struct {
	foundation.Operation
}

// GanacheImageViewerGanacheImageUpdateTaskFromID constructs a [GanacheImageViewerGanacheImageUpdateTask] from an objc.ID.
func GanacheImageViewerGanacheImageUpdateTaskFromID(id objc.ID) GanacheImageViewerGanacheImageUpdateTask {
	return GanacheImageViewerGanacheImageUpdateTask{Operation: foundation.OperationFromID(id)}
}

// Ensure GanacheImageViewerGanacheImageUpdateTask implements IGanacheImageViewerGanacheImageUpdateTask.
var _ IGanacheImageViewerGanacheImageUpdateTask = GanacheImageViewerGanacheImageUpdateTask{}

// An interface definition for the [GanacheImageViewerGanacheImageUpdateTask] class.
type IGanacheImageViewerGanacheImageUpdateTask interface {
	foundation.IOperation
}

// Init initializes the instance.
func (g GanacheImageViewerGanacheImageUpdateTask) Init() GanacheImageViewerGanacheImageUpdateTask {
	rv := objc.SendIfResponds[GanacheImageViewerGanacheImageUpdateTask](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheImageViewerGanacheImageUpdateTask) Autorelease() GanacheImageViewerGanacheImageUpdateTask {
	rv := objc.SendIfResponds[GanacheImageViewerGanacheImageUpdateTask](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanacheImageViewerGanacheImageUpdateTask creates a new GanacheImageViewerGanacheImageUpdateTask instance.
func NewGanacheImageViewerGanacheImageUpdateTask() GanacheImageViewerGanacheImageUpdateTask {
	class := getGanacheImageViewerGanacheImageUpdateTaskClass()
	rv := objc.SendIfResponds[GanacheImageViewerGanacheImageUpdateTask](objc.ID(class.class), objc.Sel("new"))
	return rv
}
