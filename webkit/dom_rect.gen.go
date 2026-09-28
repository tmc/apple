// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [DOMRect] class.
var (
	_DOMRectClass     DOMRectClass
	_DOMRectClassOnce sync.Once
)

func getDOMRectClass() DOMRectClass {
	_DOMRectClassOnce.Do(func() {
		_DOMRectClass = DOMRectClass{class: objc.GetClass("DOMRect")}
	})
	return _DOMRectClass
}

// GetDOMRectClass returns the class object for DOMRect.
func GetDOMRectClass() DOMRectClass {
	return getDOMRectClass()
}

type DOMRectClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DOMRectClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DOMRectClass) Alloc() DOMRect {
	rv := objc.Send[DOMRect](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Instance Properties
//
//   - [DOMRect.Bottom]
//   - [DOMRect.Left]
//   - [DOMRect.Right]
//   - [DOMRect.Top]
//
// See: https://developer.apple.com/documentation/WebKit/DOMRect
type DOMRect struct {
	DOMObject
}

// DOMRectFromID constructs a [DOMRect] from an objc.ID.
func DOMRectFromID(id objc.ID) DOMRect {
	return DOMRect{DOMObject: DOMObjectFromID(id)}
}

// NOTE: DOMRect adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [DOMRect] class.
//
// # Instance Properties
//
//   - [IDOMRect.Bottom]
//   - [IDOMRect.Left]
//   - [IDOMRect.Right]
//   - [IDOMRect.Top]
//
// See: https://developer.apple.com/documentation/WebKit/DOMRect
type IDOMRect interface {
	IDOMObject

	// Topic: Instance Properties

	Bottom() IDOMCSSPrimitiveValue
	Left() IDOMCSSPrimitiveValue
	Right() IDOMCSSPrimitiveValue
	Top() IDOMCSSPrimitiveValue
}

// Init initializes the instance.
func (d DOMRect) Init() DOMRect {
	rv := objc.Send[DOMRect](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DOMRect) Autorelease() DOMRect {
	rv := objc.Send[DOMRect](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDOMRect creates a new DOMRect instance.
func NewDOMRect() DOMRect {
	class := getDOMRectClass()
	rv := objc.Send[DOMRect](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMRect/bottom
func (d DOMRect) Bottom() IDOMCSSPrimitiveValue {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("bottom"))
	return DOMCSSPrimitiveValueFromID(objc.ID(rv))
}

// See: https://developer.apple.com/documentation/WebKit/DOMRect/left
func (d DOMRect) Left() IDOMCSSPrimitiveValue {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("left"))
	return DOMCSSPrimitiveValueFromID(objc.ID(rv))
}

// See: https://developer.apple.com/documentation/WebKit/DOMRect/right
func (d DOMRect) Right() IDOMCSSPrimitiveValue {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("right"))
	return DOMCSSPrimitiveValueFromID(objc.ID(rv))
}

// See: https://developer.apple.com/documentation/WebKit/DOMRect/top
func (d DOMRect) Top() IDOMCSSPrimitiveValue {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("top"))
	return DOMCSSPrimitiveValueFromID(objc.ID(rv))
}
