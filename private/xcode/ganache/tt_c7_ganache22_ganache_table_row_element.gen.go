// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [GanacheTableRowElement] class.
var (
	_GanacheTableRowElementClass     GanacheTableRowElementClass
	_GanacheTableRowElementClassOnce sync.Once
)

func getGanacheTableRowElementClass() GanacheTableRowElementClass {
	_GanacheTableRowElementClassOnce.Do(func() {
		_GanacheTableRowElementClass = GanacheTableRowElementClass{class: objc.GetClass("_TtC7Ganache22GanacheTableRowElement")}
	})
	return _GanacheTableRowElementClass
}

// GetGanacheTableRowElementClass returns the class object for _TtC7Ganache22GanacheTableRowElement.
func GetGanacheTableRowElementClass() GanacheTableRowElementClass {
	return getGanacheTableRowElementClass()
}

type GanacheTableRowElementClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheTableRowElementClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheTableRowElementClass) Alloc() GanacheTableRowElement {
	rv := objc.SendIfResponds[GanacheTableRowElement](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheTableRowElement struct {
	GanacheElement
}

// GanacheTableRowElementFromID constructs a [GanacheTableRowElement] from an objc.ID.
func GanacheTableRowElementFromID(id objc.ID) GanacheTableRowElement {
	return GanacheTableRowElement{GanacheElement: GanacheElementFromID(id)}
}

// Ensure GanacheTableRowElement implements IGanacheTableRowElement.
var _ IGanacheTableRowElement = GanacheTableRowElement{}

// An interface definition for the [GanacheTableRowElement] class.
type IGanacheTableRowElement interface {
	IGanacheElement
}

// Init initializes the instance.
func (g GanacheTableRowElement) Init() GanacheTableRowElement {
	rv := objc.SendIfResponds[GanacheTableRowElement](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheTableRowElement) Autorelease() GanacheTableRowElement {
	rv := objc.SendIfResponds[GanacheTableRowElement](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanacheTableRowElement creates a new GanacheTableRowElement instance.
func NewGanacheTableRowElement() GanacheTableRowElement {
	class := getGanacheTableRowElementClass()
	rv := objc.SendIfResponds[GanacheTableRowElement](objc.ID(class.class), objc.Sel("new"))
	return rv
}
