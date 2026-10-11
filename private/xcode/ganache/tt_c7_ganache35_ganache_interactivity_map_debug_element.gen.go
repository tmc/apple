// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [GanacheInteractivityMapDebugElement] class.
var (
	_GanacheInteractivityMapDebugElementClass     GanacheInteractivityMapDebugElementClass
	_GanacheInteractivityMapDebugElementClassOnce sync.Once
)

func getGanacheInteractivityMapDebugElementClass() GanacheInteractivityMapDebugElementClass {
	_GanacheInteractivityMapDebugElementClassOnce.Do(func() {
		_GanacheInteractivityMapDebugElementClass = GanacheInteractivityMapDebugElementClass{class: objc.GetClass("_TtC7Ganache35GanacheInteractivityMapDebugElement")}
	})
	return _GanacheInteractivityMapDebugElementClass
}

// GetGanacheInteractivityMapDebugElementClass returns the class object for _TtC7Ganache35GanacheInteractivityMapDebugElement.
func GetGanacheInteractivityMapDebugElementClass() GanacheInteractivityMapDebugElementClass {
	return getGanacheInteractivityMapDebugElementClass()
}

type GanacheInteractivityMapDebugElementClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheInteractivityMapDebugElementClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheInteractivityMapDebugElementClass) Alloc() GanacheInteractivityMapDebugElement {
	rv := objc.SendIfResponds[GanacheInteractivityMapDebugElement](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheInteractivityMapDebugElement struct {
	GanacheElement
}

// GanacheInteractivityMapDebugElementFromID constructs a [GanacheInteractivityMapDebugElement] from an objc.ID.
func GanacheInteractivityMapDebugElementFromID(id objc.ID) GanacheInteractivityMapDebugElement {
	return GanacheInteractivityMapDebugElement{GanacheElement: GanacheElementFromID(id)}
}

// Ensure GanacheInteractivityMapDebugElement implements IGanacheInteractivityMapDebugElement.
var _ IGanacheInteractivityMapDebugElement = GanacheInteractivityMapDebugElement{}

// An interface definition for the [GanacheInteractivityMapDebugElement] class.
type IGanacheInteractivityMapDebugElement interface {
	IGanacheElement
}

// Init initializes the instance.
func (g GanacheInteractivityMapDebugElement) Init() GanacheInteractivityMapDebugElement {
	rv := objc.SendIfResponds[GanacheInteractivityMapDebugElement](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheInteractivityMapDebugElement) Autorelease() GanacheInteractivityMapDebugElement {
	rv := objc.SendIfResponds[GanacheInteractivityMapDebugElement](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanacheInteractivityMapDebugElement creates a new GanacheInteractivityMapDebugElement instance.
func NewGanacheInteractivityMapDebugElement() GanacheInteractivityMapDebugElement {
	class := getGanacheInteractivityMapDebugElementClass()
	rv := objc.SendIfResponds[GanacheInteractivityMapDebugElement](objc.ID(class.class), objc.Sel("new"))
	return rv
}
