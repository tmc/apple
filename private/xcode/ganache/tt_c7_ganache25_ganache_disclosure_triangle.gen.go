// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [GanacheDisclosureTriangle] class.
var (
	_GanacheDisclosureTriangleClass     GanacheDisclosureTriangleClass
	_GanacheDisclosureTriangleClassOnce sync.Once
)

func getGanacheDisclosureTriangleClass() GanacheDisclosureTriangleClass {
	_GanacheDisclosureTriangleClassOnce.Do(func() {
		_GanacheDisclosureTriangleClass = GanacheDisclosureTriangleClass{class: objc.GetClass("_TtC7Ganache25GanacheDisclosureTriangle")}
	})
	return _GanacheDisclosureTriangleClass
}

// GetGanacheDisclosureTriangleClass returns the class object for _TtC7Ganache25GanacheDisclosureTriangle.
func GetGanacheDisclosureTriangleClass() GanacheDisclosureTriangleClass {
	return getGanacheDisclosureTriangleClass()
}

type GanacheDisclosureTriangleClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheDisclosureTriangleClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheDisclosureTriangleClass) Alloc() GanacheDisclosureTriangle {
	rv := objc.SendIfResponds[GanacheDisclosureTriangle](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheDisclosureTriangle struct {
	GanacheElement
}

// GanacheDisclosureTriangleFromID constructs a [GanacheDisclosureTriangle] from an objc.ID.
func GanacheDisclosureTriangleFromID(id objc.ID) GanacheDisclosureTriangle {
	return GanacheDisclosureTriangle{GanacheElement: GanacheElementFromID(id)}
}

// Ensure GanacheDisclosureTriangle implements IGanacheDisclosureTriangle.
var _ IGanacheDisclosureTriangle = GanacheDisclosureTriangle{}

// An interface definition for the [GanacheDisclosureTriangle] class.
type IGanacheDisclosureTriangle interface {
	IGanacheElement
}

// Init initializes the instance.
func (g GanacheDisclosureTriangle) Init() GanacheDisclosureTriangle {
	rv := objc.SendIfResponds[GanacheDisclosureTriangle](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheDisclosureTriangle) Autorelease() GanacheDisclosureTriangle {
	rv := objc.SendIfResponds[GanacheDisclosureTriangle](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanacheDisclosureTriangle creates a new GanacheDisclosureTriangle instance.
func NewGanacheDisclosureTriangle() GanacheDisclosureTriangle {
	class := getGanacheDisclosureTriangleClass()
	rv := objc.SendIfResponds[GanacheDisclosureTriangle](objc.ID(class.class), objc.Sel("new"))
	return rv
}
