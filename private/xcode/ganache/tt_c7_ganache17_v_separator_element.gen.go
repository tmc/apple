// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [VSeparatorElement] class.
var (
	_VSeparatorElementClass     VSeparatorElementClass
	_VSeparatorElementClassOnce sync.Once
)

func getVSeparatorElementClass() VSeparatorElementClass {
	_VSeparatorElementClassOnce.Do(func() {
		_VSeparatorElementClass = VSeparatorElementClass{class: objc.GetClass("_TtC7Ganache17VSeparatorElement")}
	})
	return _VSeparatorElementClass
}

// GetVSeparatorElementClass returns the class object for _TtC7Ganache17VSeparatorElement.
func GetVSeparatorElementClass() VSeparatorElementClass {
	return getVSeparatorElementClass()
}

type VSeparatorElementClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (vc VSeparatorElementClass) Class() objc.Class {
	return vc.class
}

// Alloc allocates memory for a new instance of the class.
func (vc VSeparatorElementClass) Alloc() VSeparatorElement {
	rv := objc.SendIfResponds[VSeparatorElement](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

type VSeparatorElement struct {
	GanacheElement
}

// VSeparatorElementFromID constructs a [VSeparatorElement] from an objc.ID.
func VSeparatorElementFromID(id objc.ID) VSeparatorElement {
	return VSeparatorElement{GanacheElement: GanacheElementFromID(id)}
}

// Ensure VSeparatorElement implements IVSeparatorElement.
var _ IVSeparatorElement = VSeparatorElement{}

// An interface definition for the [VSeparatorElement] class.
type IVSeparatorElement interface {
	IGanacheElement
}

// Init initializes the instance.
func (v VSeparatorElement) Init() VSeparatorElement {
	rv := objc.SendIfResponds[VSeparatorElement](v.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (v VSeparatorElement) Autorelease() VSeparatorElement {
	rv := objc.SendIfResponds[VSeparatorElement](v.ID, objc.Sel("autorelease"))
	return rv
}

// NewVSeparatorElement creates a new VSeparatorElement instance.
func NewVSeparatorElement() VSeparatorElement {
	class := getVSeparatorElementClass()
	rv := objc.SendIfResponds[VSeparatorElement](objc.ID(class.class), objc.Sel("new"))
	return rv
}
