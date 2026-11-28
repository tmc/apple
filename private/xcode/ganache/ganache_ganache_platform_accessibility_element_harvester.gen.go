// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [GanacheGanachePlatformAccessibilityElementHarvester] class.
var (
	_GanacheGanachePlatformAccessibilityElementHarvesterClass     GanacheGanachePlatformAccessibilityElementHarvesterClass
	_GanacheGanachePlatformAccessibilityElementHarvesterClassOnce sync.Once
)

func getGanacheGanachePlatformAccessibilityElementHarvesterClass() GanacheGanachePlatformAccessibilityElementHarvesterClass {
	_GanacheGanachePlatformAccessibilityElementHarvesterClassOnce.Do(func() {
		_GanacheGanachePlatformAccessibilityElementHarvesterClass = GanacheGanachePlatformAccessibilityElementHarvesterClass{class: objc.GetClass("Ganache.GanachePlatformAccessibilityElementHarvester")}
	})
	return _GanacheGanachePlatformAccessibilityElementHarvesterClass
}

// GetGanacheGanachePlatformAccessibilityElementHarvesterClass returns the class object for Ganache.GanachePlatformAccessibilityElementHarvester.
func GetGanacheGanachePlatformAccessibilityElementHarvesterClass() GanacheGanachePlatformAccessibilityElementHarvesterClass {
	return getGanacheGanachePlatformAccessibilityElementHarvesterClass()
}

type GanacheGanachePlatformAccessibilityElementHarvesterClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheGanachePlatformAccessibilityElementHarvesterClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheGanachePlatformAccessibilityElementHarvesterClass) Alloc() GanacheGanachePlatformAccessibilityElementHarvester {
	rv := objc.SendIfResponds[GanacheGanachePlatformAccessibilityElementHarvester](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheGanachePlatformAccessibilityElementHarvester struct {
	GanacheGanachePlatformAccessibilityElement
}

// GanacheGanachePlatformAccessibilityElementHarvesterFromID constructs a [GanacheGanachePlatformAccessibilityElementHarvester] from an objc.ID.
func GanacheGanachePlatformAccessibilityElementHarvesterFromID(id objc.ID) GanacheGanachePlatformAccessibilityElementHarvester {
	return GanacheGanachePlatformAccessibilityElementHarvester{GanacheGanachePlatformAccessibilityElement: GanacheGanachePlatformAccessibilityElementFromID(id)}
}

// Ensure GanacheGanachePlatformAccessibilityElementHarvester implements IGanacheGanachePlatformAccessibilityElementHarvester.
var _ IGanacheGanachePlatformAccessibilityElementHarvester = GanacheGanachePlatformAccessibilityElementHarvester{}

// An interface definition for the [GanacheGanachePlatformAccessibilityElementHarvester] class.
type IGanacheGanachePlatformAccessibilityElementHarvester interface {
	IGanacheGanachePlatformAccessibilityElement
}

// Init initializes the instance.
func (g GanacheGanachePlatformAccessibilityElementHarvester) Init() GanacheGanachePlatformAccessibilityElementHarvester {
	rv := objc.SendIfResponds[GanacheGanachePlatformAccessibilityElementHarvester](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheGanachePlatformAccessibilityElementHarvester) Autorelease() GanacheGanachePlatformAccessibilityElementHarvester {
	rv := objc.SendIfResponds[GanacheGanachePlatformAccessibilityElementHarvester](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanacheGanachePlatformAccessibilityElementHarvester creates a new GanacheGanachePlatformAccessibilityElementHarvester instance.
func NewGanacheGanachePlatformAccessibilityElementHarvester() GanacheGanachePlatformAccessibilityElementHarvester {
	class := getGanacheGanachePlatformAccessibilityElementHarvesterClass()
	rv := objc.SendIfResponds[GanacheGanachePlatformAccessibilityElementHarvester](objc.ID(class.class), objc.Sel("new"))
	return rv
}
