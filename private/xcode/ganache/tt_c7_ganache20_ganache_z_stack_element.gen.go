// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [GanacheZStackElement] class.
var (
	_GanacheZStackElementClass     GanacheZStackElementClass
	_GanacheZStackElementClassOnce sync.Once
)

func getGanacheZStackElementClass() GanacheZStackElementClass {
	_GanacheZStackElementClassOnce.Do(func() {
		_GanacheZStackElementClass = GanacheZStackElementClass{class: objc.GetClass("_TtC7Ganache20GanacheZStackElement")}
	})
	return _GanacheZStackElementClass
}

// GetGanacheZStackElementClass returns the class object for _TtC7Ganache20GanacheZStackElement.
func GetGanacheZStackElementClass() GanacheZStackElementClass {
	return getGanacheZStackElementClass()
}

type GanacheZStackElementClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheZStackElementClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheZStackElementClass) Alloc() GanacheZStackElement {
	rv := objc.SendIfResponds[GanacheZStackElement](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheZStackElement struct {
	GanacheElement
}

// GanacheZStackElementFromID constructs a [GanacheZStackElement] from an objc.ID.
func GanacheZStackElementFromID(id objc.ID) GanacheZStackElement {
	return GanacheZStackElement{GanacheElement: GanacheElementFromID(id)}
}

// Ensure GanacheZStackElement implements IGanacheZStackElement.
var _ IGanacheZStackElement = GanacheZStackElement{}

// An interface definition for the [GanacheZStackElement] class.
type IGanacheZStackElement interface {
	IGanacheElement
}

// Init initializes the instance.
func (g GanacheZStackElement) Init() GanacheZStackElement {
	rv := objc.SendIfResponds[GanacheZStackElement](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheZStackElement) Autorelease() GanacheZStackElement {
	rv := objc.SendIfResponds[GanacheZStackElement](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanacheZStackElement creates a new GanacheZStackElement instance.
func NewGanacheZStackElement() GanacheZStackElement {
	class := getGanacheZStackElementClass()
	rv := objc.SendIfResponds[GanacheZStackElement](objc.ID(class.class), objc.Sel("new"))
	return rv
}
