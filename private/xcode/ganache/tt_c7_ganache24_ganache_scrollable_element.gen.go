// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheScrollableElement] class.
var (
	_GanacheScrollableElementClass     GanacheScrollableElementClass
	_GanacheScrollableElementClassOnce sync.Once
)

func getGanacheScrollableElementClass() GanacheScrollableElementClass {
	_GanacheScrollableElementClassOnce.Do(func() {
		_GanacheScrollableElementClass = GanacheScrollableElementClass{class: objc.GetClass("_TtC7Ganache24GanacheScrollableElement")}
	})
	return _GanacheScrollableElementClass
}

// GetGanacheScrollableElementClass returns the class object for _TtC7Ganache24GanacheScrollableElement.
func GetGanacheScrollableElementClass() GanacheScrollableElementClass {
	return getGanacheScrollableElementClass()
}

type GanacheScrollableElementClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheScrollableElementClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheScrollableElementClass) Alloc() GanacheScrollableElement {
	rv := objc.SendIfResponds[GanacheScrollableElement](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GanacheScrollableElement.ScrollViewBoundsDidChange]
type GanacheScrollableElement struct {
	GanacheElement
}

// GanacheScrollableElementFromID constructs a [GanacheScrollableElement] from an objc.ID.
func GanacheScrollableElementFromID(id objc.ID) GanacheScrollableElement {
	return GanacheScrollableElement{GanacheElement: GanacheElementFromID(id)}
}

// Ensure GanacheScrollableElement implements IGanacheScrollableElement.
var _ IGanacheScrollableElement = GanacheScrollableElement{}

// An interface definition for the [GanacheScrollableElement] class.
//
// # Methods
//
//   - [IGanacheScrollableElement.ScrollViewBoundsDidChange]
type IGanacheScrollableElement interface {
	IGanacheElement

	// Topic: Methods

	ScrollViewBoundsDidChange(change objectivec.IObject)
}

// Init initializes the instance.
func (g GanacheScrollableElement) Init() GanacheScrollableElement {
	rv := objc.SendIfResponds[GanacheScrollableElement](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheScrollableElement) Autorelease() GanacheScrollableElement {
	rv := objc.SendIfResponds[GanacheScrollableElement](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanacheScrollableElement creates a new GanacheScrollableElement instance.
func NewGanacheScrollableElement() GanacheScrollableElement {
	class := getGanacheScrollableElementClass()
	rv := objc.SendIfResponds[GanacheScrollableElement](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (g GanacheScrollableElement) ScrollViewBoundsDidChange(change objectivec.IObject) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("scrollViewBoundsDidChange:"), change)
}
