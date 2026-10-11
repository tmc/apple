// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [GanacheSplitElement] class.
var (
	_GanacheSplitElementClass     GanacheSplitElementClass
	_GanacheSplitElementClassOnce sync.Once
)

func getGanacheSplitElementClass() GanacheSplitElementClass {
	_GanacheSplitElementClassOnce.Do(func() {
		_GanacheSplitElementClass = GanacheSplitElementClass{class: objc.GetClass("_TtC7Ganache19GanacheSplitElement")}
	})
	return _GanacheSplitElementClass
}

// GetGanacheSplitElementClass returns the class object for _TtC7Ganache19GanacheSplitElement.
func GetGanacheSplitElementClass() GanacheSplitElementClass {
	return getGanacheSplitElementClass()
}

type GanacheSplitElementClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheSplitElementClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheSplitElementClass) Alloc() GanacheSplitElement {
	rv := objc.SendIfResponds[GanacheSplitElement](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheSplitElement struct {
	GanacheElement
}

// GanacheSplitElementFromID constructs a [GanacheSplitElement] from an objc.ID.
func GanacheSplitElementFromID(id objc.ID) GanacheSplitElement {
	return GanacheSplitElement{GanacheElement: GanacheElementFromID(id)}
}

// Ensure GanacheSplitElement implements IGanacheSplitElement.
var _ IGanacheSplitElement = GanacheSplitElement{}

// An interface definition for the [GanacheSplitElement] class.
type IGanacheSplitElement interface {
	IGanacheElement
}

// Init initializes the instance.
func (g GanacheSplitElement) Init() GanacheSplitElement {
	rv := objc.SendIfResponds[GanacheSplitElement](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheSplitElement) Autorelease() GanacheSplitElement {
	rv := objc.SendIfResponds[GanacheSplitElement](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanacheSplitElement creates a new GanacheSplitElement instance.
func NewGanacheSplitElement() GanacheSplitElement {
	class := getGanacheSplitElementClass()
	rv := objc.SendIfResponds[GanacheSplitElement](objc.ID(class.class), objc.Sel("new"))
	return rv
}
