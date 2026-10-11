// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [GanacheColorPreviewElement] class.
var (
	_GanacheColorPreviewElementClass     GanacheColorPreviewElementClass
	_GanacheColorPreviewElementClassOnce sync.Once
)

func getGanacheColorPreviewElementClass() GanacheColorPreviewElementClass {
	_GanacheColorPreviewElementClassOnce.Do(func() {
		_GanacheColorPreviewElementClass = GanacheColorPreviewElementClass{class: objc.GetClass("_TtC7Ganache26GanacheColorPreviewElement")}
	})
	return _GanacheColorPreviewElementClass
}

// GetGanacheColorPreviewElementClass returns the class object for _TtC7Ganache26GanacheColorPreviewElement.
func GetGanacheColorPreviewElementClass() GanacheColorPreviewElementClass {
	return getGanacheColorPreviewElementClass()
}

type GanacheColorPreviewElementClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheColorPreviewElementClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheColorPreviewElementClass) Alloc() GanacheColorPreviewElement {
	rv := objc.SendIfResponds[GanacheColorPreviewElement](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheColorPreviewElement struct {
	GanacheElement
}

// GanacheColorPreviewElementFromID constructs a [GanacheColorPreviewElement] from an objc.ID.
func GanacheColorPreviewElementFromID(id objc.ID) GanacheColorPreviewElement {
	return GanacheColorPreviewElement{GanacheElement: GanacheElementFromID(id)}
}

// Ensure GanacheColorPreviewElement implements IGanacheColorPreviewElement.
var _ IGanacheColorPreviewElement = GanacheColorPreviewElement{}

// An interface definition for the [GanacheColorPreviewElement] class.
type IGanacheColorPreviewElement interface {
	IGanacheElement
}

// Init initializes the instance.
func (g GanacheColorPreviewElement) Init() GanacheColorPreviewElement {
	rv := objc.SendIfResponds[GanacheColorPreviewElement](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheColorPreviewElement) Autorelease() GanacheColorPreviewElement {
	rv := objc.SendIfResponds[GanacheColorPreviewElement](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanacheColorPreviewElement creates a new GanacheColorPreviewElement instance.
func NewGanacheColorPreviewElement() GanacheColorPreviewElement {
	class := getGanacheColorPreviewElementClass()
	rv := objc.SendIfResponds[GanacheColorPreviewElement](objc.ID(class.class), objc.Sel("new"))
	return rv
}
