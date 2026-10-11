// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheTableElement] class.
var (
	_GanacheTableElementClass     GanacheTableElementClass
	_GanacheTableElementClassOnce sync.Once
)

func getGanacheTableElementClass() GanacheTableElementClass {
	_GanacheTableElementClassOnce.Do(func() {
		_GanacheTableElementClass = GanacheTableElementClass{class: objc.GetClass("_TtC7Ganache19GanacheTableElement")}
	})
	return _GanacheTableElementClass
}

// GetGanacheTableElementClass returns the class object for _TtC7Ganache19GanacheTableElement.
func GetGanacheTableElementClass() GanacheTableElementClass {
	return getGanacheTableElementClass()
}

type GanacheTableElementClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheTableElementClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheTableElementClass) Alloc() GanacheTableElement {
	rv := objc.SendIfResponds[GanacheTableElement](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GanacheTableElement.ScrollViewBoundsDidChange]
type GanacheTableElement struct {
	GanacheElement
}

// GanacheTableElementFromID constructs a [GanacheTableElement] from an objc.ID.
func GanacheTableElementFromID(id objc.ID) GanacheTableElement {
	return GanacheTableElement{GanacheElement: GanacheElementFromID(id)}
}

// Ensure GanacheTableElement implements IGanacheTableElement.
var _ IGanacheTableElement = GanacheTableElement{}

// An interface definition for the [GanacheTableElement] class.
//
// # Methods
//
//   - [IGanacheTableElement.ScrollViewBoundsDidChange]
type IGanacheTableElement interface {
	IGanacheElement

	// Topic: Methods

	ScrollViewBoundsDidChange(change objectivec.IObject)
}

// Init initializes the instance.
func (g GanacheTableElement) Init() GanacheTableElement {
	rv := objc.SendIfResponds[GanacheTableElement](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheTableElement) Autorelease() GanacheTableElement {
	rv := objc.SendIfResponds[GanacheTableElement](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanacheTableElement creates a new GanacheTableElement instance.
func NewGanacheTableElement() GanacheTableElement {
	class := getGanacheTableElementClass()
	rv := objc.SendIfResponds[GanacheTableElement](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (g GanacheTableElement) ScrollViewBoundsDidChange(change objectivec.IObject) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("scrollViewBoundsDidChange:"), change)
}
