// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [GanacheTableItemElement] class.
var (
	_GanacheTableItemElementClass     GanacheTableItemElementClass
	_GanacheTableItemElementClassOnce sync.Once
)

func getGanacheTableItemElementClass() GanacheTableItemElementClass {
	_GanacheTableItemElementClassOnce.Do(func() {
		_GanacheTableItemElementClass = GanacheTableItemElementClass{class: objc.GetClass("_TtC7Ganache23GanacheTableItemElement")}
	})
	return _GanacheTableItemElementClass
}

// GetGanacheTableItemElementClass returns the class object for _TtC7Ganache23GanacheTableItemElement.
func GetGanacheTableItemElementClass() GanacheTableItemElementClass {
	return getGanacheTableItemElementClass()
}

type GanacheTableItemElementClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheTableItemElementClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheTableItemElementClass) Alloc() GanacheTableItemElement {
	rv := objc.SendIfResponds[GanacheTableItemElement](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheTableItemElement struct {
	GanacheElement
}

// GanacheTableItemElementFromID constructs a [GanacheTableItemElement] from an objc.ID.
func GanacheTableItemElementFromID(id objc.ID) GanacheTableItemElement {
	return GanacheTableItemElement{GanacheElement: GanacheElementFromID(id)}
}

// Ensure GanacheTableItemElement implements IGanacheTableItemElement.
var _ IGanacheTableItemElement = GanacheTableItemElement{}

// An interface definition for the [GanacheTableItemElement] class.
type IGanacheTableItemElement interface {
	IGanacheElement
}

// Init initializes the instance.
func (g GanacheTableItemElement) Init() GanacheTableItemElement {
	rv := objc.SendIfResponds[GanacheTableItemElement](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheTableItemElement) Autorelease() GanacheTableItemElement {
	rv := objc.SendIfResponds[GanacheTableItemElement](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanacheTableItemElement creates a new GanacheTableItemElement instance.
func NewGanacheTableItemElement() GanacheTableItemElement {
	class := getGanacheTableItemElementClass()
	rv := objc.SendIfResponds[GanacheTableItemElement](objc.ID(class.class), objc.Sel("new"))
	return rv
}
