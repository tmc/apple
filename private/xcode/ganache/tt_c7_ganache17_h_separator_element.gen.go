// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [HSeparatorElement] class.
var (
	_HSeparatorElementClass     HSeparatorElementClass
	_HSeparatorElementClassOnce sync.Once
)

func getHSeparatorElementClass() HSeparatorElementClass {
	_HSeparatorElementClassOnce.Do(func() {
		_HSeparatorElementClass = HSeparatorElementClass{class: objc.GetClass("_TtC7Ganache17HSeparatorElement")}
	})
	return _HSeparatorElementClass
}

// GetHSeparatorElementClass returns the class object for _TtC7Ganache17HSeparatorElement.
func GetHSeparatorElementClass() HSeparatorElementClass {
	return getHSeparatorElementClass()
}

type HSeparatorElementClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (hc HSeparatorElementClass) Class() objc.Class {
	return hc.class
}

// Alloc allocates memory for a new instance of the class.
func (hc HSeparatorElementClass) Alloc() HSeparatorElement {
	rv := objc.SendIfResponds[HSeparatorElement](objc.ID(hc.class), objc.Sel("alloc"))
	return rv
}

type HSeparatorElement struct {
	GanacheElement
}

// HSeparatorElementFromID constructs a [HSeparatorElement] from an objc.ID.
func HSeparatorElementFromID(id objc.ID) HSeparatorElement {
	return HSeparatorElement{GanacheElement: GanacheElementFromID(id)}
}

// Ensure HSeparatorElement implements IHSeparatorElement.
var _ IHSeparatorElement = HSeparatorElement{}

// An interface definition for the [HSeparatorElement] class.
type IHSeparatorElement interface {
	IGanacheElement
}

// Init initializes the instance.
func (h HSeparatorElement) Init() HSeparatorElement {
	rv := objc.SendIfResponds[HSeparatorElement](h.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (h HSeparatorElement) Autorelease() HSeparatorElement {
	rv := objc.SendIfResponds[HSeparatorElement](h.ID, objc.Sel("autorelease"))
	return rv
}

// NewHSeparatorElement creates a new HSeparatorElement instance.
func NewHSeparatorElement() HSeparatorElement {
	class := getHSeparatorElementClass()
	rv := objc.SendIfResponds[HSeparatorElement](objc.ID(class.class), objc.Sel("new"))
	return rv
}
