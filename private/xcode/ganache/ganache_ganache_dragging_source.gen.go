// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheGanacheDraggingSource] class.
var (
	_GanacheGanacheDraggingSourceClass     GanacheGanacheDraggingSourceClass
	_GanacheGanacheDraggingSourceClassOnce sync.Once
)

func getGanacheGanacheDraggingSourceClass() GanacheGanacheDraggingSourceClass {
	_GanacheGanacheDraggingSourceClassOnce.Do(func() {
		_GanacheGanacheDraggingSourceClass = GanacheGanacheDraggingSourceClass{class: objc.GetClass("Ganache.GanacheDraggingSource")}
	})
	return _GanacheGanacheDraggingSourceClass
}

// GetGanacheGanacheDraggingSourceClass returns the class object for Ganache.GanacheDraggingSource.
func GetGanacheGanacheDraggingSourceClass() GanacheGanacheDraggingSourceClass {
	return getGanacheGanacheDraggingSourceClass()
}

type GanacheGanacheDraggingSourceClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheGanacheDraggingSourceClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheGanacheDraggingSourceClass) Alloc() GanacheGanacheDraggingSource {
	rv := objc.SendIfResponds[GanacheGanacheDraggingSource](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheGanacheDraggingSource struct {
	objectivec.Object
}

// GanacheGanacheDraggingSourceFromID constructs a [GanacheGanacheDraggingSource] from an objc.ID.
func GanacheGanacheDraggingSourceFromID(id objc.ID) GanacheGanacheDraggingSource {
	return GanacheGanacheDraggingSource{objectivec.Object{ID: id}}
}

// Ensure GanacheGanacheDraggingSource implements IGanacheGanacheDraggingSource.
var _ IGanacheGanacheDraggingSource = GanacheGanacheDraggingSource{}

// An interface definition for the [GanacheGanacheDraggingSource] class.
type IGanacheGanacheDraggingSource interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheGanacheDraggingSource) Autorelease() GanacheGanacheDraggingSource {
	rv := objc.SendIfResponds[GanacheGanacheDraggingSource](g.ID, objc.Sel("autorelease"))
	return rv
}
