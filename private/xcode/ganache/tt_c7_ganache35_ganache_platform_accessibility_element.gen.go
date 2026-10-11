// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/appkit"
	"github.com/tmc/apple/objc"
)

// The class instance for the [GanachePlatformAccessibilityElement] class.
var (
	_GanachePlatformAccessibilityElementClass     GanachePlatformAccessibilityElementClass
	_GanachePlatformAccessibilityElementClassOnce sync.Once
)

func getGanachePlatformAccessibilityElementClass() GanachePlatformAccessibilityElementClass {
	_GanachePlatformAccessibilityElementClassOnce.Do(func() {
		_GanachePlatformAccessibilityElementClass = GanachePlatformAccessibilityElementClass{class: objc.GetClass("_TtC7Ganache35GanachePlatformAccessibilityElement")}
	})
	return _GanachePlatformAccessibilityElementClass
}

// GetGanachePlatformAccessibilityElementClass returns the class object for _TtC7Ganache35GanachePlatformAccessibilityElement.
func GetGanachePlatformAccessibilityElementClass() GanachePlatformAccessibilityElementClass {
	return getGanachePlatformAccessibilityElementClass()
}

type GanachePlatformAccessibilityElementClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanachePlatformAccessibilityElementClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanachePlatformAccessibilityElementClass) Alloc() GanachePlatformAccessibilityElement {
	rv := objc.SendIfResponds[GanachePlatformAccessibilityElement](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanachePlatformAccessibilityElement struct {
	appkit.NSAccessibilityElement
}

// GanachePlatformAccessibilityElementFromID constructs a [GanachePlatformAccessibilityElement] from an objc.ID.
func GanachePlatformAccessibilityElementFromID(id objc.ID) GanachePlatformAccessibilityElement {
	return GanachePlatformAccessibilityElement{NSAccessibilityElement: appkit.NSAccessibilityElementFromID(id)}
}

// Ensure GanachePlatformAccessibilityElement implements IGanachePlatformAccessibilityElement.
var _ IGanachePlatformAccessibilityElement = GanachePlatformAccessibilityElement{}

// An interface definition for the [GanachePlatformAccessibilityElement] class.
type IGanachePlatformAccessibilityElement interface {
	appkit.INSAccessibilityElement
}

// Init initializes the instance.
func (g GanachePlatformAccessibilityElement) Init() GanachePlatformAccessibilityElement {
	rv := objc.SendIfResponds[GanachePlatformAccessibilityElement](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanachePlatformAccessibilityElement) Autorelease() GanachePlatformAccessibilityElement {
	rv := objc.SendIfResponds[GanachePlatformAccessibilityElement](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanachePlatformAccessibilityElement creates a new GanachePlatformAccessibilityElement instance.
func NewGanachePlatformAccessibilityElement() GanachePlatformAccessibilityElement {
	class := getGanachePlatformAccessibilityElementClass()
	rv := objc.SendIfResponds[GanachePlatformAccessibilityElement](objc.ID(class.class), objc.Sel("new"))
	return rv
}
