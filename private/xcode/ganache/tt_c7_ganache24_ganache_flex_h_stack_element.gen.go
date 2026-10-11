// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [GanacheFlexHStackElement] class.
var (
	_GanacheFlexHStackElementClass     GanacheFlexHStackElementClass
	_GanacheFlexHStackElementClassOnce sync.Once
)

func getGanacheFlexHStackElementClass() GanacheFlexHStackElementClass {
	_GanacheFlexHStackElementClassOnce.Do(func() {
		_GanacheFlexHStackElementClass = GanacheFlexHStackElementClass{class: objc.GetClass("_TtC7Ganache24GanacheFlexHStackElement")}
	})
	return _GanacheFlexHStackElementClass
}

// GetGanacheFlexHStackElementClass returns the class object for _TtC7Ganache24GanacheFlexHStackElement.
func GetGanacheFlexHStackElementClass() GanacheFlexHStackElementClass {
	return getGanacheFlexHStackElementClass()
}

type GanacheFlexHStackElementClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheFlexHStackElementClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheFlexHStackElementClass) Alloc() GanacheFlexHStackElement {
	rv := objc.SendIfResponds[GanacheFlexHStackElement](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheFlexHStackElement struct {
	GanacheElement
}

// GanacheFlexHStackElementFromID constructs a [GanacheFlexHStackElement] from an objc.ID.
func GanacheFlexHStackElementFromID(id objc.ID) GanacheFlexHStackElement {
	return GanacheFlexHStackElement{GanacheElement: GanacheElementFromID(id)}
}

// Ensure GanacheFlexHStackElement implements IGanacheFlexHStackElement.
var _ IGanacheFlexHStackElement = GanacheFlexHStackElement{}

// An interface definition for the [GanacheFlexHStackElement] class.
type IGanacheFlexHStackElement interface {
	IGanacheElement
}

// Init initializes the instance.
func (g GanacheFlexHStackElement) Init() GanacheFlexHStackElement {
	rv := objc.SendIfResponds[GanacheFlexHStackElement](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheFlexHStackElement) Autorelease() GanacheFlexHStackElement {
	rv := objc.SendIfResponds[GanacheFlexHStackElement](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanacheFlexHStackElement creates a new GanacheFlexHStackElement instance.
func NewGanacheFlexHStackElement() GanacheFlexHStackElement {
	class := getGanacheFlexHStackElementClass()
	rv := objc.SendIfResponds[GanacheFlexHStackElement](objc.ID(class.class), objc.Sel("new"))
	return rv
}
