// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [GanacheClipVStackElement] class.
var (
	_GanacheClipVStackElementClass     GanacheClipVStackElementClass
	_GanacheClipVStackElementClassOnce sync.Once
)

func getGanacheClipVStackElementClass() GanacheClipVStackElementClass {
	_GanacheClipVStackElementClassOnce.Do(func() {
		_GanacheClipVStackElementClass = GanacheClipVStackElementClass{class: objc.GetClass("_TtC7Ganache24GanacheClipVStackElement")}
	})
	return _GanacheClipVStackElementClass
}

// GetGanacheClipVStackElementClass returns the class object for _TtC7Ganache24GanacheClipVStackElement.
func GetGanacheClipVStackElementClass() GanacheClipVStackElementClass {
	return getGanacheClipVStackElementClass()
}

type GanacheClipVStackElementClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheClipVStackElementClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheClipVStackElementClass) Alloc() GanacheClipVStackElement {
	rv := objc.SendIfResponds[GanacheClipVStackElement](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheClipVStackElement struct {
	GanacheElement
}

// GanacheClipVStackElementFromID constructs a [GanacheClipVStackElement] from an objc.ID.
func GanacheClipVStackElementFromID(id objc.ID) GanacheClipVStackElement {
	return GanacheClipVStackElement{GanacheElement: GanacheElementFromID(id)}
}

// Ensure GanacheClipVStackElement implements IGanacheClipVStackElement.
var _ IGanacheClipVStackElement = GanacheClipVStackElement{}

// An interface definition for the [GanacheClipVStackElement] class.
type IGanacheClipVStackElement interface {
	IGanacheElement
}

// Init initializes the instance.
func (g GanacheClipVStackElement) Init() GanacheClipVStackElement {
	rv := objc.SendIfResponds[GanacheClipVStackElement](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheClipVStackElement) Autorelease() GanacheClipVStackElement {
	rv := objc.SendIfResponds[GanacheClipVStackElement](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanacheClipVStackElement creates a new GanacheClipVStackElement instance.
func NewGanacheClipVStackElement() GanacheClipVStackElement {
	class := getGanacheClipVStackElementClass()
	rv := objc.SendIfResponds[GanacheClipVStackElement](objc.ID(class.class), objc.Sel("new"))
	return rv
}
