// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [GanacheCocoaHostingElement] class.
var (
	_GanacheCocoaHostingElementClass     GanacheCocoaHostingElementClass
	_GanacheCocoaHostingElementClassOnce sync.Once
)

func getGanacheCocoaHostingElementClass() GanacheCocoaHostingElementClass {
	_GanacheCocoaHostingElementClassOnce.Do(func() {
		_GanacheCocoaHostingElementClass = GanacheCocoaHostingElementClass{class: objc.GetClass("_TtC7Ganache26GanacheCocoaHostingElement")}
	})
	return _GanacheCocoaHostingElementClass
}

// GetGanacheCocoaHostingElementClass returns the class object for _TtC7Ganache26GanacheCocoaHostingElement.
func GetGanacheCocoaHostingElementClass() GanacheCocoaHostingElementClass {
	return getGanacheCocoaHostingElementClass()
}

type GanacheCocoaHostingElementClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheCocoaHostingElementClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheCocoaHostingElementClass) Alloc() GanacheCocoaHostingElement {
	rv := objc.SendIfResponds[GanacheCocoaHostingElement](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheCocoaHostingElement struct {
	GanacheElement
}

// GanacheCocoaHostingElementFromID constructs a [GanacheCocoaHostingElement] from an objc.ID.
func GanacheCocoaHostingElementFromID(id objc.ID) GanacheCocoaHostingElement {
	return GanacheCocoaHostingElement{GanacheElement: GanacheElementFromID(id)}
}

// Ensure GanacheCocoaHostingElement implements IGanacheCocoaHostingElement.
var _ IGanacheCocoaHostingElement = GanacheCocoaHostingElement{}

// An interface definition for the [GanacheCocoaHostingElement] class.
type IGanacheCocoaHostingElement interface {
	IGanacheElement
}

// Init initializes the instance.
func (g GanacheCocoaHostingElement) Init() GanacheCocoaHostingElement {
	rv := objc.SendIfResponds[GanacheCocoaHostingElement](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheCocoaHostingElement) Autorelease() GanacheCocoaHostingElement {
	rv := objc.SendIfResponds[GanacheCocoaHostingElement](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanacheCocoaHostingElement creates a new GanacheCocoaHostingElement instance.
func NewGanacheCocoaHostingElement() GanacheCocoaHostingElement {
	class := getGanacheCocoaHostingElementClass()
	rv := objc.SendIfResponds[GanacheCocoaHostingElement](objc.ID(class.class), objc.Sel("new"))
	return rv
}
