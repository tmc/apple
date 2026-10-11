// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheResizableListElement] class.
var (
	_GanacheResizableListElementClass     GanacheResizableListElementClass
	_GanacheResizableListElementClassOnce sync.Once
)

func getGanacheResizableListElementClass() GanacheResizableListElementClass {
	_GanacheResizableListElementClassOnce.Do(func() {
		_GanacheResizableListElementClass = GanacheResizableListElementClass{class: objc.GetClass("_TtC7Ganache27GanacheResizableListElement")}
	})
	return _GanacheResizableListElementClass
}

// GetGanacheResizableListElementClass returns the class object for _TtC7Ganache27GanacheResizableListElement.
func GetGanacheResizableListElementClass() GanacheResizableListElementClass {
	return getGanacheResizableListElementClass()
}

type GanacheResizableListElementClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheResizableListElementClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheResizableListElementClass) Alloc() GanacheResizableListElement {
	rv := objc.SendIfResponds[GanacheResizableListElement](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GanacheResizableListElement.ScrollViewBoundsDidChange]
type GanacheResizableListElement struct {
	GanacheElement
}

// GanacheResizableListElementFromID constructs a [GanacheResizableListElement] from an objc.ID.
func GanacheResizableListElementFromID(id objc.ID) GanacheResizableListElement {
	return GanacheResizableListElement{GanacheElement: GanacheElementFromID(id)}
}

// Ensure GanacheResizableListElement implements IGanacheResizableListElement.
var _ IGanacheResizableListElement = GanacheResizableListElement{}

// An interface definition for the [GanacheResizableListElement] class.
//
// # Methods
//
//   - [IGanacheResizableListElement.ScrollViewBoundsDidChange]
type IGanacheResizableListElement interface {
	IGanacheElement

	// Topic: Methods

	ScrollViewBoundsDidChange(change objectivec.IObject)
}

// Init initializes the instance.
func (g GanacheResizableListElement) Init() GanacheResizableListElement {
	rv := objc.SendIfResponds[GanacheResizableListElement](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheResizableListElement) Autorelease() GanacheResizableListElement {
	rv := objc.SendIfResponds[GanacheResizableListElement](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanacheResizableListElement creates a new GanacheResizableListElement instance.
func NewGanacheResizableListElement() GanacheResizableListElement {
	class := getGanacheResizableListElementClass()
	rv := objc.SendIfResponds[GanacheResizableListElement](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (g GanacheResizableListElement) ScrollViewBoundsDidChange(change objectivec.IObject) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("scrollViewBoundsDidChange:"), change)
}
