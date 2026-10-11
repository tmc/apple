// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [GanacheRoundedRectElement] class.
var (
	_GanacheRoundedRectElementClass     GanacheRoundedRectElementClass
	_GanacheRoundedRectElementClassOnce sync.Once
)

func getGanacheRoundedRectElementClass() GanacheRoundedRectElementClass {
	_GanacheRoundedRectElementClassOnce.Do(func() {
		_GanacheRoundedRectElementClass = GanacheRoundedRectElementClass{class: objc.GetClass("_TtC7Ganache25GanacheRoundedRectElement")}
	})
	return _GanacheRoundedRectElementClass
}

// GetGanacheRoundedRectElementClass returns the class object for _TtC7Ganache25GanacheRoundedRectElement.
func GetGanacheRoundedRectElementClass() GanacheRoundedRectElementClass {
	return getGanacheRoundedRectElementClass()
}

type GanacheRoundedRectElementClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheRoundedRectElementClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheRoundedRectElementClass) Alloc() GanacheRoundedRectElement {
	rv := objc.SendIfResponds[GanacheRoundedRectElement](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheRoundedRectElement struct {
	GanacheElement
}

// GanacheRoundedRectElementFromID constructs a [GanacheRoundedRectElement] from an objc.ID.
func GanacheRoundedRectElementFromID(id objc.ID) GanacheRoundedRectElement {
	return GanacheRoundedRectElement{GanacheElement: GanacheElementFromID(id)}
}

// Ensure GanacheRoundedRectElement implements IGanacheRoundedRectElement.
var _ IGanacheRoundedRectElement = GanacheRoundedRectElement{}

// An interface definition for the [GanacheRoundedRectElement] class.
type IGanacheRoundedRectElement interface {
	IGanacheElement
}

// Init initializes the instance.
func (g GanacheRoundedRectElement) Init() GanacheRoundedRectElement {
	rv := objc.SendIfResponds[GanacheRoundedRectElement](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheRoundedRectElement) Autorelease() GanacheRoundedRectElement {
	rv := objc.SendIfResponds[GanacheRoundedRectElement](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanacheRoundedRectElement creates a new GanacheRoundedRectElement instance.
func NewGanacheRoundedRectElement() GanacheRoundedRectElement {
	class := getGanacheRoundedRectElementClass()
	rv := objc.SendIfResponds[GanacheRoundedRectElement](objc.ID(class.class), objc.Sel("new"))
	return rv
}
