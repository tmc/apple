// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [GanacheSquircleElement] class.
var (
	_GanacheSquircleElementClass     GanacheSquircleElementClass
	_GanacheSquircleElementClassOnce sync.Once
)

func getGanacheSquircleElementClass() GanacheSquircleElementClass {
	_GanacheSquircleElementClassOnce.Do(func() {
		_GanacheSquircleElementClass = GanacheSquircleElementClass{class: objc.GetClass("_TtC7Ganache22GanacheSquircleElement")}
	})
	return _GanacheSquircleElementClass
}

// GetGanacheSquircleElementClass returns the class object for _TtC7Ganache22GanacheSquircleElement.
func GetGanacheSquircleElementClass() GanacheSquircleElementClass {
	return getGanacheSquircleElementClass()
}

type GanacheSquircleElementClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheSquircleElementClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheSquircleElementClass) Alloc() GanacheSquircleElement {
	rv := objc.SendIfResponds[GanacheSquircleElement](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheSquircleElement struct {
	GanacheElement
}

// GanacheSquircleElementFromID constructs a [GanacheSquircleElement] from an objc.ID.
func GanacheSquircleElementFromID(id objc.ID) GanacheSquircleElement {
	return GanacheSquircleElement{GanacheElement: GanacheElementFromID(id)}
}

// Ensure GanacheSquircleElement implements IGanacheSquircleElement.
var _ IGanacheSquircleElement = GanacheSquircleElement{}

// An interface definition for the [GanacheSquircleElement] class.
type IGanacheSquircleElement interface {
	IGanacheElement
}

// Init initializes the instance.
func (g GanacheSquircleElement) Init() GanacheSquircleElement {
	rv := objc.SendIfResponds[GanacheSquircleElement](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheSquircleElement) Autorelease() GanacheSquircleElement {
	rv := objc.SendIfResponds[GanacheSquircleElement](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanacheSquircleElement creates a new GanacheSquircleElement instance.
func NewGanacheSquircleElement() GanacheSquircleElement {
	class := getGanacheSquircleElementClass()
	rv := objc.SendIfResponds[GanacheSquircleElement](objc.ID(class.class), objc.Sel("new"))
	return rv
}
