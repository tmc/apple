// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [GanacheImageElement] class.
var (
	_GanacheImageElementClass     GanacheImageElementClass
	_GanacheImageElementClassOnce sync.Once
)

func getGanacheImageElementClass() GanacheImageElementClass {
	_GanacheImageElementClassOnce.Do(func() {
		_GanacheImageElementClass = GanacheImageElementClass{class: objc.GetClass("_TtC7Ganache19GanacheImageElement")}
	})
	return _GanacheImageElementClass
}

// GetGanacheImageElementClass returns the class object for _TtC7Ganache19GanacheImageElement.
func GetGanacheImageElementClass() GanacheImageElementClass {
	return getGanacheImageElementClass()
}

type GanacheImageElementClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheImageElementClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheImageElementClass) Alloc() GanacheImageElement {
	rv := objc.SendIfResponds[GanacheImageElement](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheImageElement struct {
	GanacheElement
}

// GanacheImageElementFromID constructs a [GanacheImageElement] from an objc.ID.
func GanacheImageElementFromID(id objc.ID) GanacheImageElement {
	return GanacheImageElement{GanacheElement: GanacheElementFromID(id)}
}

// Ensure GanacheImageElement implements IGanacheImageElement.
var _ IGanacheImageElement = GanacheImageElement{}

// An interface definition for the [GanacheImageElement] class.
type IGanacheImageElement interface {
	IGanacheElement
}

// Init initializes the instance.
func (g GanacheImageElement) Init() GanacheImageElement {
	rv := objc.SendIfResponds[GanacheImageElement](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheImageElement) Autorelease() GanacheImageElement {
	rv := objc.SendIfResponds[GanacheImageElement](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanacheImageElement creates a new GanacheImageElement instance.
func NewGanacheImageElement() GanacheImageElement {
	class := getGanacheImageElementClass()
	rv := objc.SendIfResponds[GanacheImageElement](objc.ID(class.class), objc.Sel("new"))
	return rv
}
