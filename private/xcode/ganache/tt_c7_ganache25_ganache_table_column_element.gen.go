// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [GanacheTableColumnElement] class.
var (
	_GanacheTableColumnElementClass     GanacheTableColumnElementClass
	_GanacheTableColumnElementClassOnce sync.Once
)

func getGanacheTableColumnElementClass() GanacheTableColumnElementClass {
	_GanacheTableColumnElementClassOnce.Do(func() {
		_GanacheTableColumnElementClass = GanacheTableColumnElementClass{class: objc.GetClass("_TtC7Ganache25GanacheTableColumnElement")}
	})
	return _GanacheTableColumnElementClass
}

// GetGanacheTableColumnElementClass returns the class object for _TtC7Ganache25GanacheTableColumnElement.
func GetGanacheTableColumnElementClass() GanacheTableColumnElementClass {
	return getGanacheTableColumnElementClass()
}

type GanacheTableColumnElementClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheTableColumnElementClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheTableColumnElementClass) Alloc() GanacheTableColumnElement {
	rv := objc.SendIfResponds[GanacheTableColumnElement](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheTableColumnElement struct {
	GanacheElement
}

// GanacheTableColumnElementFromID constructs a [GanacheTableColumnElement] from an objc.ID.
func GanacheTableColumnElementFromID(id objc.ID) GanacheTableColumnElement {
	return GanacheTableColumnElement{GanacheElement: GanacheElementFromID(id)}
}

// Ensure GanacheTableColumnElement implements IGanacheTableColumnElement.
var _ IGanacheTableColumnElement = GanacheTableColumnElement{}

// An interface definition for the [GanacheTableColumnElement] class.
type IGanacheTableColumnElement interface {
	IGanacheElement
}

// Init initializes the instance.
func (g GanacheTableColumnElement) Init() GanacheTableColumnElement {
	rv := objc.SendIfResponds[GanacheTableColumnElement](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheTableColumnElement) Autorelease() GanacheTableColumnElement {
	rv := objc.SendIfResponds[GanacheTableColumnElement](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanacheTableColumnElement creates a new GanacheTableColumnElement instance.
func NewGanacheTableColumnElement() GanacheTableColumnElement {
	class := getGanacheTableColumnElementClass()
	rv := objc.SendIfResponds[GanacheTableColumnElement](objc.ID(class.class), objc.Sel("new"))
	return rv
}
