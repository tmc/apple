// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [GanacheGanacheDisclosureTriangle] class.
var (
	_GanacheGanacheDisclosureTriangleClass     GanacheGanacheDisclosureTriangleClass
	_GanacheGanacheDisclosureTriangleClassOnce sync.Once
)

func getGanacheGanacheDisclosureTriangleClass() GanacheGanacheDisclosureTriangleClass {
	_GanacheGanacheDisclosureTriangleClassOnce.Do(func() {
		_GanacheGanacheDisclosureTriangleClass = GanacheGanacheDisclosureTriangleClass{class: objc.GetClass("Ganache.GanacheDisclosureTriangle")}
	})
	return _GanacheGanacheDisclosureTriangleClass
}

// GetGanacheGanacheDisclosureTriangleClass returns the class object for Ganache.GanacheDisclosureTriangle.
func GetGanacheGanacheDisclosureTriangleClass() GanacheGanacheDisclosureTriangleClass {
	return getGanacheGanacheDisclosureTriangleClass()
}

type GanacheGanacheDisclosureTriangleClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheGanacheDisclosureTriangleClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheGanacheDisclosureTriangleClass) Alloc() GanacheGanacheDisclosureTriangle {
	rv := objc.SendIfResponds[GanacheGanacheDisclosureTriangle](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheGanacheDisclosureTriangle struct {
	GanacheGanacheElement
}

// GanacheGanacheDisclosureTriangleFromID constructs a [GanacheGanacheDisclosureTriangle] from an objc.ID.
func GanacheGanacheDisclosureTriangleFromID(id objc.ID) GanacheGanacheDisclosureTriangle {
	return GanacheGanacheDisclosureTriangle{GanacheGanacheElement: GanacheGanacheElementFromID(id)}
}

// Ensure GanacheGanacheDisclosureTriangle implements IGanacheGanacheDisclosureTriangle.
var _ IGanacheGanacheDisclosureTriangle = GanacheGanacheDisclosureTriangle{}

// An interface definition for the [GanacheGanacheDisclosureTriangle] class.
type IGanacheGanacheDisclosureTriangle interface {
	IGanacheGanacheElement
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheGanacheDisclosureTriangle) Autorelease() GanacheGanacheDisclosureTriangle {
	rv := objc.SendIfResponds[GanacheGanacheDisclosureTriangle](g.ID, objc.Sel("autorelease"))
	return rv
}
