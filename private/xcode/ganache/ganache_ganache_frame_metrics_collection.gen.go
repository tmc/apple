// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheGanacheFrameMetricsCollection] class.
var (
	_GanacheGanacheFrameMetricsCollectionClass     GanacheGanacheFrameMetricsCollectionClass
	_GanacheGanacheFrameMetricsCollectionClassOnce sync.Once
)

func getGanacheGanacheFrameMetricsCollectionClass() GanacheGanacheFrameMetricsCollectionClass {
	_GanacheGanacheFrameMetricsCollectionClassOnce.Do(func() {
		_GanacheGanacheFrameMetricsCollectionClass = GanacheGanacheFrameMetricsCollectionClass{class: objc.GetClass("Ganache.GanacheFrameMetricsCollection")}
	})
	return _GanacheGanacheFrameMetricsCollectionClass
}

// GetGanacheGanacheFrameMetricsCollectionClass returns the class object for Ganache.GanacheFrameMetricsCollection.
func GetGanacheGanacheFrameMetricsCollectionClass() GanacheGanacheFrameMetricsCollectionClass {
	return getGanacheGanacheFrameMetricsCollectionClass()
}

type GanacheGanacheFrameMetricsCollectionClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheGanacheFrameMetricsCollectionClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheGanacheFrameMetricsCollectionClass) Alloc() GanacheGanacheFrameMetricsCollection {
	rv := objc.SendIfResponds[GanacheGanacheFrameMetricsCollection](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheGanacheFrameMetricsCollection struct {
	objectivec.Object
}

// GanacheGanacheFrameMetricsCollectionFromID constructs a [GanacheGanacheFrameMetricsCollection] from an objc.ID.
func GanacheGanacheFrameMetricsCollectionFromID(id objc.ID) GanacheGanacheFrameMetricsCollection {
	return GanacheGanacheFrameMetricsCollection{objectivec.Object{ID: id}}
}

// Ensure GanacheGanacheFrameMetricsCollection implements IGanacheGanacheFrameMetricsCollection.
var _ IGanacheGanacheFrameMetricsCollection = GanacheGanacheFrameMetricsCollection{}

// An interface definition for the [GanacheGanacheFrameMetricsCollection] class.
type IGanacheGanacheFrameMetricsCollection interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheGanacheFrameMetricsCollection) Autorelease() GanacheGanacheFrameMetricsCollection {
	rv := objc.SendIfResponds[GanacheGanacheFrameMetricsCollection](g.ID, objc.Sel("autorelease"))
	return rv
}
