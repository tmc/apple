// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [GanacheGanacheCocoaHostingElement] class.
var (
	_GanacheGanacheCocoaHostingElementClass     GanacheGanacheCocoaHostingElementClass
	_GanacheGanacheCocoaHostingElementClassOnce sync.Once
)

func getGanacheGanacheCocoaHostingElementClass() GanacheGanacheCocoaHostingElementClass {
	_GanacheGanacheCocoaHostingElementClassOnce.Do(func() {
		_GanacheGanacheCocoaHostingElementClass = GanacheGanacheCocoaHostingElementClass{class: objc.GetClass("Ganache.GanacheCocoaHostingElement")}
	})
	return _GanacheGanacheCocoaHostingElementClass
}

// GetGanacheGanacheCocoaHostingElementClass returns the class object for Ganache.GanacheCocoaHostingElement.
func GetGanacheGanacheCocoaHostingElementClass() GanacheGanacheCocoaHostingElementClass {
	return getGanacheGanacheCocoaHostingElementClass()
}

type GanacheGanacheCocoaHostingElementClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheGanacheCocoaHostingElementClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheGanacheCocoaHostingElementClass) Alloc() GanacheGanacheCocoaHostingElement {
	rv := objc.SendIfResponds[GanacheGanacheCocoaHostingElement](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheGanacheCocoaHostingElement struct {
	GanacheGanacheElement
}

// GanacheGanacheCocoaHostingElementFromID constructs a [GanacheGanacheCocoaHostingElement] from an objc.ID.
func GanacheGanacheCocoaHostingElementFromID(id objc.ID) GanacheGanacheCocoaHostingElement {
	return GanacheGanacheCocoaHostingElement{GanacheGanacheElement: GanacheGanacheElementFromID(id)}
}

// Ensure GanacheGanacheCocoaHostingElement implements IGanacheGanacheCocoaHostingElement.
var _ IGanacheGanacheCocoaHostingElement = GanacheGanacheCocoaHostingElement{}

// An interface definition for the [GanacheGanacheCocoaHostingElement] class.
type IGanacheGanacheCocoaHostingElement interface {
	IGanacheGanacheElement
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheGanacheCocoaHostingElement) Autorelease() GanacheGanacheCocoaHostingElement {
	rv := objc.SendIfResponds[GanacheGanacheCocoaHostingElement](g.ID, objc.Sel("autorelease"))
	return rv
}
