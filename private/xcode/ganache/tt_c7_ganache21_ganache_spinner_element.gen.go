// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [GanacheSpinnerElement] class.
var (
	_GanacheSpinnerElementClass     GanacheSpinnerElementClass
	_GanacheSpinnerElementClassOnce sync.Once
)

func getGanacheSpinnerElementClass() GanacheSpinnerElementClass {
	_GanacheSpinnerElementClassOnce.Do(func() {
		_GanacheSpinnerElementClass = GanacheSpinnerElementClass{class: objc.GetClass("_TtC7Ganache21GanacheSpinnerElement")}
	})
	return _GanacheSpinnerElementClass
}

// GetGanacheSpinnerElementClass returns the class object for _TtC7Ganache21GanacheSpinnerElement.
func GetGanacheSpinnerElementClass() GanacheSpinnerElementClass {
	return getGanacheSpinnerElementClass()
}

type GanacheSpinnerElementClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheSpinnerElementClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheSpinnerElementClass) Alloc() GanacheSpinnerElement {
	rv := objc.SendIfResponds[GanacheSpinnerElement](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheSpinnerElement struct {
	GanacheElement
}

// GanacheSpinnerElementFromID constructs a [GanacheSpinnerElement] from an objc.ID.
func GanacheSpinnerElementFromID(id objc.ID) GanacheSpinnerElement {
	return GanacheSpinnerElement{GanacheElement: GanacheElementFromID(id)}
}

// Ensure GanacheSpinnerElement implements IGanacheSpinnerElement.
var _ IGanacheSpinnerElement = GanacheSpinnerElement{}

// An interface definition for the [GanacheSpinnerElement] class.
type IGanacheSpinnerElement interface {
	IGanacheElement
}

// Init initializes the instance.
func (g GanacheSpinnerElement) Init() GanacheSpinnerElement {
	rv := objc.SendIfResponds[GanacheSpinnerElement](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheSpinnerElement) Autorelease() GanacheSpinnerElement {
	rv := objc.SendIfResponds[GanacheSpinnerElement](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanacheSpinnerElement creates a new GanacheSpinnerElement instance.
func NewGanacheSpinnerElement() GanacheSpinnerElement {
	class := getGanacheSpinnerElementClass()
	rv := objc.SendIfResponds[GanacheSpinnerElement](objc.ID(class.class), objc.Sel("new"))
	return rv
}
