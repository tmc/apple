// Code generated from Apple documentation for ganacheimageprocessor. DO NOT EDIT.

package ganacheimageprocessor

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheImageProcessorGanacheImageTonemapper] class.
var (
	_GanacheImageProcessorGanacheImageTonemapperClass     GanacheImageProcessorGanacheImageTonemapperClass
	_GanacheImageProcessorGanacheImageTonemapperClassOnce sync.Once
)

func getGanacheImageProcessorGanacheImageTonemapperClass() GanacheImageProcessorGanacheImageTonemapperClass {
	_GanacheImageProcessorGanacheImageTonemapperClassOnce.Do(func() {
		_GanacheImageProcessorGanacheImageTonemapperClass = GanacheImageProcessorGanacheImageTonemapperClass{class: objc.GetClass("GanacheImageProcessor.GanacheImageTonemapper")}
	})
	return _GanacheImageProcessorGanacheImageTonemapperClass
}

// GetGanacheImageProcessorGanacheImageTonemapperClass returns the class object for GanacheImageProcessor.GanacheImageTonemapper.
func GetGanacheImageProcessorGanacheImageTonemapperClass() GanacheImageProcessorGanacheImageTonemapperClass {
	return getGanacheImageProcessorGanacheImageTonemapperClass()
}

type GanacheImageProcessorGanacheImageTonemapperClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheImageProcessorGanacheImageTonemapperClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheImageProcessorGanacheImageTonemapperClass) Alloc() GanacheImageProcessorGanacheImageTonemapper {
	rv := objc.SendIfResponds[GanacheImageProcessorGanacheImageTonemapper](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheImageProcessorGanacheImageTonemapper struct {
	objectivec.Object
}

// GanacheImageProcessorGanacheImageTonemapperFromID constructs a [GanacheImageProcessorGanacheImageTonemapper] from an objc.ID.
func GanacheImageProcessorGanacheImageTonemapperFromID(id objc.ID) GanacheImageProcessorGanacheImageTonemapper {
	return GanacheImageProcessorGanacheImageTonemapper{objectivec.Object{ID: id}}
}

// Ensure GanacheImageProcessorGanacheImageTonemapper implements IGanacheImageProcessorGanacheImageTonemapper.
var _ IGanacheImageProcessorGanacheImageTonemapper = GanacheImageProcessorGanacheImageTonemapper{}

// An interface definition for the [GanacheImageProcessorGanacheImageTonemapper] class.
type IGanacheImageProcessorGanacheImageTonemapper interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheImageProcessorGanacheImageTonemapper) Autorelease() GanacheImageProcessorGanacheImageTonemapper {
	rv := objc.SendIfResponds[GanacheImageProcessorGanacheImageTonemapper](g.ID, objc.Sel("autorelease"))
	return rv
}
