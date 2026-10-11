// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [GanacheHStackElement] class.
var (
	_GanacheHStackElementClass     GanacheHStackElementClass
	_GanacheHStackElementClassOnce sync.Once
)

func getGanacheHStackElementClass() GanacheHStackElementClass {
	_GanacheHStackElementClassOnce.Do(func() {
		_GanacheHStackElementClass = GanacheHStackElementClass{class: objc.GetClass("_TtC7Ganache20GanacheHStackElement")}
	})
	return _GanacheHStackElementClass
}

// GetGanacheHStackElementClass returns the class object for _TtC7Ganache20GanacheHStackElement.
func GetGanacheHStackElementClass() GanacheHStackElementClass {
	return getGanacheHStackElementClass()
}

type GanacheHStackElementClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheHStackElementClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheHStackElementClass) Alloc() GanacheHStackElement {
	rv := objc.SendIfResponds[GanacheHStackElement](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheHStackElement struct {
	GanacheElement
}

// GanacheHStackElementFromID constructs a [GanacheHStackElement] from an objc.ID.
func GanacheHStackElementFromID(id objc.ID) GanacheHStackElement {
	return GanacheHStackElement{GanacheElement: GanacheElementFromID(id)}
}

// Ensure GanacheHStackElement implements IGanacheHStackElement.
var _ IGanacheHStackElement = GanacheHStackElement{}

// An interface definition for the [GanacheHStackElement] class.
type IGanacheHStackElement interface {
	IGanacheElement
}

// Init initializes the instance.
func (g GanacheHStackElement) Init() GanacheHStackElement {
	rv := objc.SendIfResponds[GanacheHStackElement](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheHStackElement) Autorelease() GanacheHStackElement {
	rv := objc.SendIfResponds[GanacheHStackElement](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanacheHStackElement creates a new GanacheHStackElement instance.
func NewGanacheHStackElement() GanacheHStackElement {
	class := getGanacheHStackElementClass()
	rv := objc.SendIfResponds[GanacheHStackElement](objc.ID(class.class), objc.Sel("new"))
	return rv
}
