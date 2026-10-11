// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [GanacheMultilineTextElement] class.
var (
	_GanacheMultilineTextElementClass     GanacheMultilineTextElementClass
	_GanacheMultilineTextElementClassOnce sync.Once
)

func getGanacheMultilineTextElementClass() GanacheMultilineTextElementClass {
	_GanacheMultilineTextElementClassOnce.Do(func() {
		_GanacheMultilineTextElementClass = GanacheMultilineTextElementClass{class: objc.GetClass("_TtC7Ganache27GanacheMultilineTextElement")}
	})
	return _GanacheMultilineTextElementClass
}

// GetGanacheMultilineTextElementClass returns the class object for _TtC7Ganache27GanacheMultilineTextElement.
func GetGanacheMultilineTextElementClass() GanacheMultilineTextElementClass {
	return getGanacheMultilineTextElementClass()
}

type GanacheMultilineTextElementClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheMultilineTextElementClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheMultilineTextElementClass) Alloc() GanacheMultilineTextElement {
	rv := objc.SendIfResponds[GanacheMultilineTextElement](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheMultilineTextElement struct {
	GanacheElement
}

// GanacheMultilineTextElementFromID constructs a [GanacheMultilineTextElement] from an objc.ID.
func GanacheMultilineTextElementFromID(id objc.ID) GanacheMultilineTextElement {
	return GanacheMultilineTextElement{GanacheElement: GanacheElementFromID(id)}
}

// Ensure GanacheMultilineTextElement implements IGanacheMultilineTextElement.
var _ IGanacheMultilineTextElement = GanacheMultilineTextElement{}

// An interface definition for the [GanacheMultilineTextElement] class.
type IGanacheMultilineTextElement interface {
	IGanacheElement
}

// Init initializes the instance.
func (g GanacheMultilineTextElement) Init() GanacheMultilineTextElement {
	rv := objc.SendIfResponds[GanacheMultilineTextElement](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheMultilineTextElement) Autorelease() GanacheMultilineTextElement {
	rv := objc.SendIfResponds[GanacheMultilineTextElement](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanacheMultilineTextElement creates a new GanacheMultilineTextElement instance.
func NewGanacheMultilineTextElement() GanacheMultilineTextElement {
	class := getGanacheMultilineTextElementClass()
	rv := objc.SendIfResponds[GanacheMultilineTextElement](objc.ID(class.class), objc.Sel("new"))
	return rv
}
