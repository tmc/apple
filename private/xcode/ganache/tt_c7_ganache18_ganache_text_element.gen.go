// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [GanacheTextElement] class.
var (
	_GanacheTextElementClass     GanacheTextElementClass
	_GanacheTextElementClassOnce sync.Once
)

func getGanacheTextElementClass() GanacheTextElementClass {
	_GanacheTextElementClassOnce.Do(func() {
		_GanacheTextElementClass = GanacheTextElementClass{class: objc.GetClass("_TtC7Ganache18GanacheTextElement")}
	})
	return _GanacheTextElementClass
}

// GetGanacheTextElementClass returns the class object for _TtC7Ganache18GanacheTextElement.
func GetGanacheTextElementClass() GanacheTextElementClass {
	return getGanacheTextElementClass()
}

type GanacheTextElementClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheTextElementClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheTextElementClass) Alloc() GanacheTextElement {
	rv := objc.SendIfResponds[GanacheTextElement](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheTextElement struct {
	GanacheElement
}

// GanacheTextElementFromID constructs a [GanacheTextElement] from an objc.ID.
func GanacheTextElementFromID(id objc.ID) GanacheTextElement {
	return GanacheTextElement{GanacheElement: GanacheElementFromID(id)}
}

// Ensure GanacheTextElement implements IGanacheTextElement.
var _ IGanacheTextElement = GanacheTextElement{}

// An interface definition for the [GanacheTextElement] class.
type IGanacheTextElement interface {
	IGanacheElement
}

// Init initializes the instance.
func (g GanacheTextElement) Init() GanacheTextElement {
	rv := objc.SendIfResponds[GanacheTextElement](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheTextElement) Autorelease() GanacheTextElement {
	rv := objc.SendIfResponds[GanacheTextElement](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanacheTextElement creates a new GanacheTextElement instance.
func NewGanacheTextElement() GanacheTextElement {
	class := getGanacheTextElementClass()
	rv := objc.SendIfResponds[GanacheTextElement](objc.ID(class.class), objc.Sel("new"))
	return rv
}
