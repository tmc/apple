// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheFrameMetricsCollection] class.
var (
	_GanacheFrameMetricsCollectionClass     GanacheFrameMetricsCollectionClass
	_GanacheFrameMetricsCollectionClassOnce sync.Once
)

func getGanacheFrameMetricsCollectionClass() GanacheFrameMetricsCollectionClass {
	_GanacheFrameMetricsCollectionClassOnce.Do(func() {
		_GanacheFrameMetricsCollectionClass = GanacheFrameMetricsCollectionClass{class: objc.GetClass("_TtC7Ganache29GanacheFrameMetricsCollection")}
	})
	return _GanacheFrameMetricsCollectionClass
}

// GetGanacheFrameMetricsCollectionClass returns the class object for _TtC7Ganache29GanacheFrameMetricsCollection.
func GetGanacheFrameMetricsCollectionClass() GanacheFrameMetricsCollectionClass {
	return getGanacheFrameMetricsCollectionClass()
}

type GanacheFrameMetricsCollectionClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheFrameMetricsCollectionClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheFrameMetricsCollectionClass) Alloc() GanacheFrameMetricsCollection {
	rv := objc.SendIfResponds[GanacheFrameMetricsCollection](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheFrameMetricsCollection struct {
	objectivec.Object
}

// GanacheFrameMetricsCollectionFromID constructs a [GanacheFrameMetricsCollection] from an objc.ID.
func GanacheFrameMetricsCollectionFromID(id objc.ID) GanacheFrameMetricsCollection {
	return GanacheFrameMetricsCollection{objectivec.Object{ID: id}}
}

// NOTE: GanacheFrameMetricsCollection struct embeds objectivec.Object (parent type unavailable) but
// IGanacheFrameMetricsCollection embeds the parent interface; skip compile-time assertion.

// An interface definition for the [GanacheFrameMetricsCollection] class.
type IGanacheFrameMetricsCollection interface {
	objectivec.IObject
}

// Init initializes the instance.
func (g GanacheFrameMetricsCollection) Init() GanacheFrameMetricsCollection {
	rv := objc.SendIfResponds[GanacheFrameMetricsCollection](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheFrameMetricsCollection) Autorelease() GanacheFrameMetricsCollection {
	rv := objc.SendIfResponds[GanacheFrameMetricsCollection](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanacheFrameMetricsCollection creates a new GanacheFrameMetricsCollection instance.
func NewGanacheFrameMetricsCollection() GanacheFrameMetricsCollection {
	class := getGanacheFrameMetricsCollectionClass()
	rv := objc.SendIfResponds[GanacheFrameMetricsCollection](objc.ID(class.class), objc.Sel("new"))
	return rv
}
