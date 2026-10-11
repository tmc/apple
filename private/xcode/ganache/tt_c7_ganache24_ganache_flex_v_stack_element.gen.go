// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [GanacheFlexVStackElement] class.
var (
	_GanacheFlexVStackElementClass     GanacheFlexVStackElementClass
	_GanacheFlexVStackElementClassOnce sync.Once
)

func getGanacheFlexVStackElementClass() GanacheFlexVStackElementClass {
	_GanacheFlexVStackElementClassOnce.Do(func() {
		_GanacheFlexVStackElementClass = GanacheFlexVStackElementClass{class: objc.GetClass("_TtC7Ganache24GanacheFlexVStackElement")}
	})
	return _GanacheFlexVStackElementClass
}

// GetGanacheFlexVStackElementClass returns the class object for _TtC7Ganache24GanacheFlexVStackElement.
func GetGanacheFlexVStackElementClass() GanacheFlexVStackElementClass {
	return getGanacheFlexVStackElementClass()
}

type GanacheFlexVStackElementClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheFlexVStackElementClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheFlexVStackElementClass) Alloc() GanacheFlexVStackElement {
	rv := objc.SendIfResponds[GanacheFlexVStackElement](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheFlexVStackElement struct {
	GanacheElement
}

// GanacheFlexVStackElementFromID constructs a [GanacheFlexVStackElement] from an objc.ID.
func GanacheFlexVStackElementFromID(id objc.ID) GanacheFlexVStackElement {
	return GanacheFlexVStackElement{GanacheElement: GanacheElementFromID(id)}
}

// Ensure GanacheFlexVStackElement implements IGanacheFlexVStackElement.
var _ IGanacheFlexVStackElement = GanacheFlexVStackElement{}

// An interface definition for the [GanacheFlexVStackElement] class.
type IGanacheFlexVStackElement interface {
	IGanacheElement
}

// Init initializes the instance.
func (g GanacheFlexVStackElement) Init() GanacheFlexVStackElement {
	rv := objc.SendIfResponds[GanacheFlexVStackElement](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheFlexVStackElement) Autorelease() GanacheFlexVStackElement {
	rv := objc.SendIfResponds[GanacheFlexVStackElement](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanacheFlexVStackElement creates a new GanacheFlexVStackElement instance.
func NewGanacheFlexVStackElement() GanacheFlexVStackElement {
	class := getGanacheFlexVStackElementClass()
	rv := objc.SendIfResponds[GanacheFlexVStackElement](objc.ID(class.class), objc.Sel("new"))
	return rv
}
