// Code generated from Apple documentation for ganacheimageviewer. DO NOT EDIT.

package ganacheimageviewer

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
)

// The class instance for the [GanacheImageUpdateTask] class.
var (
	_GanacheImageUpdateTaskClass     GanacheImageUpdateTaskClass
	_GanacheImageUpdateTaskClassOnce sync.Once
)

func getGanacheImageUpdateTaskClass() GanacheImageUpdateTaskClass {
	_GanacheImageUpdateTaskClassOnce.Do(func() {
		_GanacheImageUpdateTaskClass = GanacheImageUpdateTaskClass{class: objc.GetClass("_TtC18GanacheImageViewer22GanacheImageUpdateTask")}
	})
	return _GanacheImageUpdateTaskClass
}

// GetGanacheImageUpdateTaskClass returns the class object for _TtC18GanacheImageViewer22GanacheImageUpdateTask.
func GetGanacheImageUpdateTaskClass() GanacheImageUpdateTaskClass {
	return getGanacheImageUpdateTaskClass()
}

type GanacheImageUpdateTaskClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheImageUpdateTaskClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheImageUpdateTaskClass) Alloc() GanacheImageUpdateTask {
	rv := objc.SendIfResponds[GanacheImageUpdateTask](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GanacheImageUpdateTask.Asynchronous]
//   - [GanacheImageUpdateTask.Executing]
//   - [GanacheImageUpdateTask.Finished]
type GanacheImageUpdateTask struct {
	foundation.NSOperation
}

// GanacheImageUpdateTaskFromID constructs a [GanacheImageUpdateTask] from an objc.ID.
func GanacheImageUpdateTaskFromID(id objc.ID) GanacheImageUpdateTask {
	return GanacheImageUpdateTask{NSOperation: foundation.NSOperationFromID(id)}
}

// Ensure GanacheImageUpdateTask implements IGanacheImageUpdateTask.
var _ IGanacheImageUpdateTask = GanacheImageUpdateTask{}

// An interface definition for the [GanacheImageUpdateTask] class.
//
// # Methods
//
//   - [IGanacheImageUpdateTask.Asynchronous]
//   - [IGanacheImageUpdateTask.Executing]
//   - [IGanacheImageUpdateTask.Finished]
type IGanacheImageUpdateTask interface {
	foundation.INSOperation

	// Topic: Methods

	Asynchronous() bool
	Executing() bool
	Finished() bool
}

// Init initializes the instance.
func (g GanacheImageUpdateTask) Init() GanacheImageUpdateTask {
	rv := objc.SendIfResponds[GanacheImageUpdateTask](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheImageUpdateTask) Autorelease() GanacheImageUpdateTask {
	rv := objc.SendIfResponds[GanacheImageUpdateTask](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanacheImageUpdateTask creates a new GanacheImageUpdateTask instance.
func NewGanacheImageUpdateTask() GanacheImageUpdateTask {
	class := getGanacheImageUpdateTaskClass()
	rv := objc.SendIfResponds[GanacheImageUpdateTask](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (g GanacheImageUpdateTask) Asynchronous() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("asynchronous"))
	return rv
}
func (g GanacheImageUpdateTask) Executing() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("executing"))
	return rv
}
func (g GanacheImageUpdateTask) Finished() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("finished"))
	return rv
}
