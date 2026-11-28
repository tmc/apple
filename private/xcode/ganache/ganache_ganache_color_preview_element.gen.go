// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [GanacheGanacheColorPreviewElement] class.
var (
	_GanacheGanacheColorPreviewElementClass     GanacheGanacheColorPreviewElementClass
	_GanacheGanacheColorPreviewElementClassOnce sync.Once
)

func getGanacheGanacheColorPreviewElementClass() GanacheGanacheColorPreviewElementClass {
	_GanacheGanacheColorPreviewElementClassOnce.Do(func() {
		_GanacheGanacheColorPreviewElementClass = GanacheGanacheColorPreviewElementClass{class: objc.GetClass("Ganache.GanacheColorPreviewElement")}
	})
	return _GanacheGanacheColorPreviewElementClass
}

// GetGanacheGanacheColorPreviewElementClass returns the class object for Ganache.GanacheColorPreviewElement.
func GetGanacheGanacheColorPreviewElementClass() GanacheGanacheColorPreviewElementClass {
	return getGanacheGanacheColorPreviewElementClass()
}

type GanacheGanacheColorPreviewElementClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheGanacheColorPreviewElementClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheGanacheColorPreviewElementClass) Alloc() GanacheGanacheColorPreviewElement {
	rv := objc.SendIfResponds[GanacheGanacheColorPreviewElement](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheGanacheColorPreviewElement struct {
	GanacheGanacheElement
}

// GanacheGanacheColorPreviewElementFromID constructs a [GanacheGanacheColorPreviewElement] from an objc.ID.
func GanacheGanacheColorPreviewElementFromID(id objc.ID) GanacheGanacheColorPreviewElement {
	return GanacheGanacheColorPreviewElement{GanacheGanacheElement: GanacheGanacheElementFromID(id)}
}

// Ensure GanacheGanacheColorPreviewElement implements IGanacheGanacheColorPreviewElement.
var _ IGanacheGanacheColorPreviewElement = GanacheGanacheColorPreviewElement{}

// An interface definition for the [GanacheGanacheColorPreviewElement] class.
type IGanacheGanacheColorPreviewElement interface {
	IGanacheGanacheElement
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheGanacheColorPreviewElement) Autorelease() GanacheGanacheColorPreviewElement {
	rv := objc.SendIfResponds[GanacheGanacheColorPreviewElement](g.ID, objc.Sel("autorelease"))
	return rv
}
