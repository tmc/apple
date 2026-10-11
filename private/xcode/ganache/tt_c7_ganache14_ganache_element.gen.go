// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheElement] class.
var (
	_GanacheElementClass     GanacheElementClass
	_GanacheElementClassOnce sync.Once
)

func getGanacheElementClass() GanacheElementClass {
	_GanacheElementClassOnce.Do(func() {
		_GanacheElementClass = GanacheElementClass{class: objc.GetClass("_TtC7Ganache14GanacheElement")}
	})
	return _GanacheElementClass
}

// GetGanacheElementClass returns the class object for _TtC7Ganache14GanacheElement.
func GetGanacheElementClass() GanacheElementClass {
	return getGanacheElementClass()
}

type GanacheElementClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheElementClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheElementClass) Alloc() GanacheElement {
	rv := objc.SendIfResponds[GanacheElement](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheElement struct {
	objectivec.Object
}

// GanacheElementFromID constructs a [GanacheElement] from an objc.ID.
func GanacheElementFromID(id objc.ID) GanacheElement {
	return GanacheElement{objectivec.Object{ID: id}}
}

// NOTE: GanacheElement struct embeds objectivec.Object (parent type unavailable) but
// IGanacheElement embeds the parent interface; skip compile-time assertion.

// An interface definition for the [GanacheElement] class.
type IGanacheElement interface {
	objectivec.IObject
}

// Init initializes the instance.
func (g GanacheElement) Init() GanacheElement {
	rv := objc.SendIfResponds[GanacheElement](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheElement) Autorelease() GanacheElement {
	rv := objc.SendIfResponds[GanacheElement](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanacheElement creates a new GanacheElement instance.
func NewGanacheElement() GanacheElement {
	class := getGanacheElementClass()
	rv := objc.SendIfResponds[GanacheElement](objc.ID(class.class), objc.Sel("new"))
	return rv
}
