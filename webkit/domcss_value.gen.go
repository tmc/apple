// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
)

// The class instance for the [DOMCSSValue] class.
var (
	_DOMCSSValueClass     DOMCSSValueClass
	_DOMCSSValueClassOnce sync.Once
)

func getDOMCSSValueClass() DOMCSSValueClass {
	_DOMCSSValueClassOnce.Do(func() {
		_DOMCSSValueClass = DOMCSSValueClass{class: objc.GetClass("DOMCSSValue")}
	})
	return _DOMCSSValueClass
}

// GetDOMCSSValueClass returns the class object for DOMCSSValue.
func GetDOMCSSValueClass() DOMCSSValueClass {
	return getDOMCSSValueClass()
}

type DOMCSSValueClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DOMCSSValueClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DOMCSSValueClass) Alloc() DOMCSSValue {
	rv := objc.Send[DOMCSSValue](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Instance Properties
//
//   - [DOMCSSValue.CssText]
//   - [DOMCSSValue.SetCssText]
//   - [DOMCSSValue.CssValueType]
//
// See: https://developer.apple.com/documentation/WebKit/DOMCSSValue
type DOMCSSValue struct {
	DOMObject
}

// DOMCSSValueFromID constructs a [DOMCSSValue] from an objc.ID.
func DOMCSSValueFromID(id objc.ID) DOMCSSValue {
	return DOMCSSValue{DOMObject: DOMObjectFromID(id)}
}

// NOTE: DOMCSSValue adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [DOMCSSValue] class.
//
// # Instance Properties
//
//   - [IDOMCSSValue.CssText]
//   - [IDOMCSSValue.SetCssText]
//   - [IDOMCSSValue.CssValueType]
//
// See: https://developer.apple.com/documentation/WebKit/DOMCSSValue
type IDOMCSSValue interface {
	IDOMObject

	// Topic: Instance Properties

	CssText() string
	SetCssText(value string)
	CssValueType() uint16
}

// Init initializes the instance.
func (d DOMCSSValue) Init() DOMCSSValue {
	rv := objc.Send[DOMCSSValue](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DOMCSSValue) Autorelease() DOMCSSValue {
	rv := objc.Send[DOMCSSValue](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDOMCSSValue creates a new DOMCSSValue instance.
func NewDOMCSSValue() DOMCSSValue {
	class := getDOMCSSValueClass()
	rv := objc.Send[DOMCSSValue](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSValue/cssText
func (d DOMCSSValue) CssText() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("cssText"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMCSSValue) SetCssText(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setCssText:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSValue/cssValueType
func (d DOMCSSValue) CssValueType() uint16 {
	rv := objc.Send[uint16](d.ID, objc.Sel("cssValueType"))
	return rv
}
