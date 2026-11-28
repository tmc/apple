// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/appkit"
	"github.com/tmc/apple/objc"
)

// The class instance for the [GanacheGanachePlatformAccessibilityElement] class.
var (
	_GanacheGanachePlatformAccessibilityElementClass     GanacheGanachePlatformAccessibilityElementClass
	_GanacheGanachePlatformAccessibilityElementClassOnce sync.Once
)

func getGanacheGanachePlatformAccessibilityElementClass() GanacheGanachePlatformAccessibilityElementClass {
	_GanacheGanachePlatformAccessibilityElementClassOnce.Do(func() {
		_GanacheGanachePlatformAccessibilityElementClass = GanacheGanachePlatformAccessibilityElementClass{class: objc.GetClass("Ganache.GanachePlatformAccessibilityElement")}
	})
	return _GanacheGanachePlatformAccessibilityElementClass
}

// GetGanacheGanachePlatformAccessibilityElementClass returns the class object for Ganache.GanachePlatformAccessibilityElement.
func GetGanacheGanachePlatformAccessibilityElementClass() GanacheGanachePlatformAccessibilityElementClass {
	return getGanacheGanachePlatformAccessibilityElementClass()
}

type GanacheGanachePlatformAccessibilityElementClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheGanachePlatformAccessibilityElementClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheGanachePlatformAccessibilityElementClass) Alloc() GanacheGanachePlatformAccessibilityElement {
	rv := objc.SendIfResponds[GanacheGanachePlatformAccessibilityElement](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheGanachePlatformAccessibilityElement struct {
	appkit.NSAccessibilityElement
}

// GanacheGanachePlatformAccessibilityElementFromID constructs a [GanacheGanachePlatformAccessibilityElement] from an objc.ID.
func GanacheGanachePlatformAccessibilityElementFromID(id objc.ID) GanacheGanachePlatformAccessibilityElement {
	return GanacheGanachePlatformAccessibilityElement{NSAccessibilityElement: appkit.NSAccessibilityElementFromID(id)}
}

// Ensure GanacheGanachePlatformAccessibilityElement implements IGanacheGanachePlatformAccessibilityElement.
var _ IGanacheGanachePlatformAccessibilityElement = GanacheGanachePlatformAccessibilityElement{}

// An interface definition for the [GanacheGanachePlatformAccessibilityElement] class.
type IGanacheGanachePlatformAccessibilityElement interface {
	appkit.INSAccessibilityElement
}

// Init initializes the instance.
func (g GanacheGanachePlatformAccessibilityElement) Init() GanacheGanachePlatformAccessibilityElement {
	rv := objc.SendIfResponds[GanacheGanachePlatformAccessibilityElement](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheGanachePlatformAccessibilityElement) Autorelease() GanacheGanachePlatformAccessibilityElement {
	rv := objc.SendIfResponds[GanacheGanachePlatformAccessibilityElement](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanacheGanachePlatformAccessibilityElement creates a new GanacheGanachePlatformAccessibilityElement instance.
func NewGanacheGanachePlatformAccessibilityElement() GanacheGanachePlatformAccessibilityElement {
	class := getGanacheGanachePlatformAccessibilityElementClass()
	rv := objc.SendIfResponds[GanacheGanachePlatformAccessibilityElement](objc.ID(class.class), objc.Sel("new"))
	return rv
}
