// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [GanacheTabularElement] class.
var (
	_GanacheTabularElementClass     GanacheTabularElementClass
	_GanacheTabularElementClassOnce sync.Once
)

func getGanacheTabularElementClass() GanacheTabularElementClass {
	_GanacheTabularElementClassOnce.Do(func() {
		_GanacheTabularElementClass = GanacheTabularElementClass{class: objc.GetClass("_TtC7Ganache21GanacheTabularElement")}
	})
	return _GanacheTabularElementClass
}

// GetGanacheTabularElementClass returns the class object for _TtC7Ganache21GanacheTabularElement.
func GetGanacheTabularElementClass() GanacheTabularElementClass {
	return getGanacheTabularElementClass()
}

type GanacheTabularElementClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheTabularElementClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheTabularElementClass) Alloc() GanacheTabularElement {
	rv := objc.SendIfResponds[GanacheTabularElement](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheTabularElement struct {
	GanacheElement
}

// GanacheTabularElementFromID constructs a [GanacheTabularElement] from an objc.ID.
func GanacheTabularElementFromID(id objc.ID) GanacheTabularElement {
	return GanacheTabularElement{GanacheElement: GanacheElementFromID(id)}
}

// Ensure GanacheTabularElement implements IGanacheTabularElement.
var _ IGanacheTabularElement = GanacheTabularElement{}

// An interface definition for the [GanacheTabularElement] class.
type IGanacheTabularElement interface {
	IGanacheElement
}

// Init initializes the instance.
func (g GanacheTabularElement) Init() GanacheTabularElement {
	rv := objc.SendIfResponds[GanacheTabularElement](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheTabularElement) Autorelease() GanacheTabularElement {
	rv := objc.SendIfResponds[GanacheTabularElement](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanacheTabularElement creates a new GanacheTabularElement instance.
func NewGanacheTabularElement() GanacheTabularElement {
	class := getGanacheTabularElementClass()
	rv := objc.SendIfResponds[GanacheTabularElement](objc.ID(class.class), objc.Sel("new"))
	return rv
}
