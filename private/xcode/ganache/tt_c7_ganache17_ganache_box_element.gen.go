// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [GanacheBoxElement] class.
var (
	_GanacheBoxElementClass     GanacheBoxElementClass
	_GanacheBoxElementClassOnce sync.Once
)

func getGanacheBoxElementClass() GanacheBoxElementClass {
	_GanacheBoxElementClassOnce.Do(func() {
		_GanacheBoxElementClass = GanacheBoxElementClass{class: objc.GetClass("_TtC7Ganache17GanacheBoxElement")}
	})
	return _GanacheBoxElementClass
}

// GetGanacheBoxElementClass returns the class object for _TtC7Ganache17GanacheBoxElement.
func GetGanacheBoxElementClass() GanacheBoxElementClass {
	return getGanacheBoxElementClass()
}

type GanacheBoxElementClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheBoxElementClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheBoxElementClass) Alloc() GanacheBoxElement {
	rv := objc.SendIfResponds[GanacheBoxElement](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheBoxElement struct {
	GanacheElement
}

// GanacheBoxElementFromID constructs a [GanacheBoxElement] from an objc.ID.
func GanacheBoxElementFromID(id objc.ID) GanacheBoxElement {
	return GanacheBoxElement{GanacheElement: GanacheElementFromID(id)}
}

// Ensure GanacheBoxElement implements IGanacheBoxElement.
var _ IGanacheBoxElement = GanacheBoxElement{}

// An interface definition for the [GanacheBoxElement] class.
type IGanacheBoxElement interface {
	IGanacheElement
}

// Init initializes the instance.
func (g GanacheBoxElement) Init() GanacheBoxElement {
	rv := objc.SendIfResponds[GanacheBoxElement](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheBoxElement) Autorelease() GanacheBoxElement {
	rv := objc.SendIfResponds[GanacheBoxElement](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanacheBoxElement creates a new GanacheBoxElement instance.
func NewGanacheBoxElement() GanacheBoxElement {
	class := getGanacheBoxElementClass()
	rv := objc.SendIfResponds[GanacheBoxElement](objc.ID(class.class), objc.Sel("new"))
	return rv
}
