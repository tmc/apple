// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [GanachePlatformAccessibilityElementHarvester] class.
var (
	_GanachePlatformAccessibilityElementHarvesterClass     GanachePlatformAccessibilityElementHarvesterClass
	_GanachePlatformAccessibilityElementHarvesterClassOnce sync.Once
)

func getGanachePlatformAccessibilityElementHarvesterClass() GanachePlatformAccessibilityElementHarvesterClass {
	_GanachePlatformAccessibilityElementHarvesterClassOnce.Do(func() {
		_GanachePlatformAccessibilityElementHarvesterClass = GanachePlatformAccessibilityElementHarvesterClass{class: objc.GetClass("_TtC7Ganache44GanachePlatformAccessibilityElementHarvester")}
	})
	return _GanachePlatformAccessibilityElementHarvesterClass
}

// GetGanachePlatformAccessibilityElementHarvesterClass returns the class object for _TtC7Ganache44GanachePlatformAccessibilityElementHarvester.
func GetGanachePlatformAccessibilityElementHarvesterClass() GanachePlatformAccessibilityElementHarvesterClass {
	return getGanachePlatformAccessibilityElementHarvesterClass()
}

type GanachePlatformAccessibilityElementHarvesterClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanachePlatformAccessibilityElementHarvesterClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanachePlatformAccessibilityElementHarvesterClass) Alloc() GanachePlatformAccessibilityElementHarvester {
	rv := objc.SendIfResponds[GanachePlatformAccessibilityElementHarvester](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanachePlatformAccessibilityElementHarvester struct {
	GanachePlatformAccessibilityElement
}

// GanachePlatformAccessibilityElementHarvesterFromID constructs a [GanachePlatformAccessibilityElementHarvester] from an objc.ID.
func GanachePlatformAccessibilityElementHarvesterFromID(id objc.ID) GanachePlatformAccessibilityElementHarvester {
	return GanachePlatformAccessibilityElementHarvester{GanachePlatformAccessibilityElement: GanachePlatformAccessibilityElementFromID(id)}
}

// Ensure GanachePlatformAccessibilityElementHarvester implements IGanachePlatformAccessibilityElementHarvester.
var _ IGanachePlatformAccessibilityElementHarvester = GanachePlatformAccessibilityElementHarvester{}

// An interface definition for the [GanachePlatformAccessibilityElementHarvester] class.
type IGanachePlatformAccessibilityElementHarvester interface {
	IGanachePlatformAccessibilityElement
}

// Init initializes the instance.
func (g GanachePlatformAccessibilityElementHarvester) Init() GanachePlatformAccessibilityElementHarvester {
	rv := objc.SendIfResponds[GanachePlatformAccessibilityElementHarvester](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanachePlatformAccessibilityElementHarvester) Autorelease() GanachePlatformAccessibilityElementHarvester {
	rv := objc.SendIfResponds[GanachePlatformAccessibilityElementHarvester](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanachePlatformAccessibilityElementHarvester creates a new GanachePlatformAccessibilityElementHarvester instance.
func NewGanachePlatformAccessibilityElementHarvester() GanachePlatformAccessibilityElementHarvester {
	class := getGanachePlatformAccessibilityElementHarvesterClass()
	rv := objc.SendIfResponds[GanachePlatformAccessibilityElementHarvester](objc.ID(class.class), objc.Sel("new"))
	return rv
}
