// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"sync"

	"github.com/tmc/apple/appkit"
	"github.com/tmc/apple/objc"
)

// The class instance for the [DOMRGBColor] class.
var (
	_DOMRGBColorClass     DOMRGBColorClass
	_DOMRGBColorClassOnce sync.Once
)

func getDOMRGBColorClass() DOMRGBColorClass {
	_DOMRGBColorClassOnce.Do(func() {
		_DOMRGBColorClass = DOMRGBColorClass{class: objc.GetClass("DOMRGBColor")}
	})
	return _DOMRGBColorClass
}

// GetDOMRGBColorClass returns the class object for DOMRGBColor.
func GetDOMRGBColorClass() DOMRGBColorClass {
	return getDOMRGBColorClass()
}

type DOMRGBColorClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DOMRGBColorClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DOMRGBColorClass) Alloc() DOMRGBColor {
	rv := objc.Send[DOMRGBColor](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Instance Properties
//
//   - [DOMRGBColor.Alpha]
//   - [DOMRGBColor.Blue]
//   - [DOMRGBColor.Color]
//   - [DOMRGBColor.Green]
//   - [DOMRGBColor.Red]
//
// See: https://developer.apple.com/documentation/WebKit/DOMRGBColor
type DOMRGBColor struct {
	DOMObject
}

// DOMRGBColorFromID constructs a [DOMRGBColor] from an objc.ID.
func DOMRGBColorFromID(id objc.ID) DOMRGBColor {
	return DOMRGBColor{DOMObject: DOMObjectFromID(id)}
}

// NOTE: DOMRGBColor adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [DOMRGBColor] class.
//
// # Instance Properties
//
//   - [IDOMRGBColor.Alpha]
//   - [IDOMRGBColor.Blue]
//   - [IDOMRGBColor.Color]
//   - [IDOMRGBColor.Green]
//   - [IDOMRGBColor.Red]
//
// See: https://developer.apple.com/documentation/WebKit/DOMRGBColor
type IDOMRGBColor interface {
	IDOMObject

	// Topic: Instance Properties

	Alpha() IDOMCSSPrimitiveValue
	Blue() IDOMCSSPrimitiveValue
	Color() appkit.NSColor
	Green() IDOMCSSPrimitiveValue
	Red() IDOMCSSPrimitiveValue
}

// Init initializes the instance.
func (d DOMRGBColor) Init() DOMRGBColor {
	rv := objc.Send[DOMRGBColor](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DOMRGBColor) Autorelease() DOMRGBColor {
	rv := objc.Send[DOMRGBColor](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDOMRGBColor creates a new DOMRGBColor instance.
func NewDOMRGBColor() DOMRGBColor {
	class := getDOMRGBColorClass()
	rv := objc.Send[DOMRGBColor](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMRGBColor/alpha
func (d DOMRGBColor) Alpha() IDOMCSSPrimitiveValue {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("alpha"))
	return DOMCSSPrimitiveValueFromID(objc.ID(rv))
}

// See: https://developer.apple.com/documentation/WebKit/DOMRGBColor/blue
func (d DOMRGBColor) Blue() IDOMCSSPrimitiveValue {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("blue"))
	return DOMCSSPrimitiveValueFromID(objc.ID(rv))
}

// See: https://developer.apple.com/documentation/WebKit/DOMRGBColor/color
func (d DOMRGBColor) Color() appkit.NSColor {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("color"))
	return appkit.NSColorFromID(objc.ID(rv))
}

// See: https://developer.apple.com/documentation/WebKit/DOMRGBColor/green
func (d DOMRGBColor) Green() IDOMCSSPrimitiveValue {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("green"))
	return DOMCSSPrimitiveValueFromID(objc.ID(rv))
}

// See: https://developer.apple.com/documentation/WebKit/DOMRGBColor/red
func (d DOMRGBColor) Red() IDOMCSSPrimitiveValue {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("red"))
	return DOMCSSPrimitiveValueFromID(objc.ID(rv))
}
