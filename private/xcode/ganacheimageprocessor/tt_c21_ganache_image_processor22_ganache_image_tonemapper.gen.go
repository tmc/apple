// Code generated from Apple documentation for ganacheimageprocessor. DO NOT EDIT.

package ganacheimageprocessor

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheImageTonemapper] class.
var (
	_GanacheImageTonemapperClass     GanacheImageTonemapperClass
	_GanacheImageTonemapperClassOnce sync.Once
)

func getGanacheImageTonemapperClass() GanacheImageTonemapperClass {
	_GanacheImageTonemapperClassOnce.Do(func() {
		_GanacheImageTonemapperClass = GanacheImageTonemapperClass{class: objc.GetClass("_TtC21GanacheImageProcessor22GanacheImageTonemapper")}
	})
	return _GanacheImageTonemapperClass
}

// GetGanacheImageTonemapperClass returns the class object for _TtC21GanacheImageProcessor22GanacheImageTonemapper.
func GetGanacheImageTonemapperClass() GanacheImageTonemapperClass {
	return getGanacheImageTonemapperClass()
}

type GanacheImageTonemapperClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheImageTonemapperClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheImageTonemapperClass) Alloc() GanacheImageTonemapper {
	rv := objc.SendIfResponds[GanacheImageTonemapper](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheImageTonemapper struct {
	objectivec.Object
}

// GanacheImageTonemapperFromID constructs a [GanacheImageTonemapper] from an objc.ID.
func GanacheImageTonemapperFromID(id objc.ID) GanacheImageTonemapper {
	return GanacheImageTonemapper{objectivec.Object{ID: id}}
}

// NOTE: GanacheImageTonemapper struct embeds objectivec.Object (parent type unavailable) but
// IGanacheImageTonemapper embeds the parent interface; skip compile-time assertion.

// An interface definition for the [GanacheImageTonemapper] class.
type IGanacheImageTonemapper interface {
	objectivec.IObject
}

// Init initializes the instance.
func (g GanacheImageTonemapper) Init() GanacheImageTonemapper {
	rv := objc.SendIfResponds[GanacheImageTonemapper](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheImageTonemapper) Autorelease() GanacheImageTonemapper {
	rv := objc.SendIfResponds[GanacheImageTonemapper](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanacheImageTonemapper creates a new GanacheImageTonemapper instance.
func NewGanacheImageTonemapper() GanacheImageTonemapper {
	class := getGanacheImageTonemapperClass()
	rv := objc.SendIfResponds[GanacheImageTonemapper](objc.ID(class.class), objc.Sel("new"))
	return rv
}
