// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [GanacheVStackElement] class.
var (
	_GanacheVStackElementClass     GanacheVStackElementClass
	_GanacheVStackElementClassOnce sync.Once
)

func getGanacheVStackElementClass() GanacheVStackElementClass {
	_GanacheVStackElementClassOnce.Do(func() {
		_GanacheVStackElementClass = GanacheVStackElementClass{class: objc.GetClass("_TtC7Ganache20GanacheVStackElement")}
	})
	return _GanacheVStackElementClass
}

// GetGanacheVStackElementClass returns the class object for _TtC7Ganache20GanacheVStackElement.
func GetGanacheVStackElementClass() GanacheVStackElementClass {
	return getGanacheVStackElementClass()
}

type GanacheVStackElementClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheVStackElementClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheVStackElementClass) Alloc() GanacheVStackElement {
	rv := objc.SendIfResponds[GanacheVStackElement](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheVStackElement struct {
	GanacheElement
}

// GanacheVStackElementFromID constructs a [GanacheVStackElement] from an objc.ID.
func GanacheVStackElementFromID(id objc.ID) GanacheVStackElement {
	return GanacheVStackElement{GanacheElement: GanacheElementFromID(id)}
}

// Ensure GanacheVStackElement implements IGanacheVStackElement.
var _ IGanacheVStackElement = GanacheVStackElement{}

// An interface definition for the [GanacheVStackElement] class.
type IGanacheVStackElement interface {
	IGanacheElement
}

// Init initializes the instance.
func (g GanacheVStackElement) Init() GanacheVStackElement {
	rv := objc.SendIfResponds[GanacheVStackElement](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheVStackElement) Autorelease() GanacheVStackElement {
	rv := objc.SendIfResponds[GanacheVStackElement](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanacheVStackElement creates a new GanacheVStackElement instance.
func NewGanacheVStackElement() GanacheVStackElement {
	class := getGanacheVStackElementClass()
	rv := objc.SendIfResponds[GanacheVStackElement](objc.ID(class.class), objc.Sel("new"))
	return rv
}
