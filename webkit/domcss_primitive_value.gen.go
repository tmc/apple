// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [DOMCSSPrimitiveValue] class.
var (
	_DOMCSSPrimitiveValueClass     DOMCSSPrimitiveValueClass
	_DOMCSSPrimitiveValueClassOnce sync.Once
)

func getDOMCSSPrimitiveValueClass() DOMCSSPrimitiveValueClass {
	_DOMCSSPrimitiveValueClassOnce.Do(func() {
		_DOMCSSPrimitiveValueClass = DOMCSSPrimitiveValueClass{class: objc.GetClass("DOMCSSPrimitiveValue")}
	})
	return _DOMCSSPrimitiveValueClass
}

// GetDOMCSSPrimitiveValueClass returns the class object for DOMCSSPrimitiveValue.
func GetDOMCSSPrimitiveValueClass() DOMCSSPrimitiveValueClass {
	return getDOMCSSPrimitiveValueClass()
}

type DOMCSSPrimitiveValueClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DOMCSSPrimitiveValueClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DOMCSSPrimitiveValueClass) Alloc() DOMCSSPrimitiveValue {
	rv := objc.Send[DOMCSSPrimitiveValue](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Instance Properties
//
//   - [DOMCSSPrimitiveValue.PrimitiveType]
//
// See: https://developer.apple.com/documentation/WebKit/DOMCSSPrimitiveValue
type DOMCSSPrimitiveValue struct {
	DOMCSSValue
}

// DOMCSSPrimitiveValueFromID constructs a [DOMCSSPrimitiveValue] from an objc.ID.
func DOMCSSPrimitiveValueFromID(id objc.ID) DOMCSSPrimitiveValue {
	return DOMCSSPrimitiveValue{DOMCSSValue: DOMCSSValueFromID(id)}
}

// NOTE: DOMCSSPrimitiveValue adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [DOMCSSPrimitiveValue] class.
//
// # Instance Properties
//
//   - [IDOMCSSPrimitiveValue.PrimitiveType]
//
// See: https://developer.apple.com/documentation/WebKit/DOMCSSPrimitiveValue
type IDOMCSSPrimitiveValue interface {
	IDOMCSSValue

	// Topic: Instance Properties

	PrimitiveType() uint16
}

// Init initializes the instance.
func (d DOMCSSPrimitiveValue) Init() DOMCSSPrimitiveValue {
	rv := objc.Send[DOMCSSPrimitiveValue](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DOMCSSPrimitiveValue) Autorelease() DOMCSSPrimitiveValue {
	rv := objc.Send[DOMCSSPrimitiveValue](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDOMCSSPrimitiveValue creates a new DOMCSSPrimitiveValue instance.
func NewDOMCSSPrimitiveValue() DOMCSSPrimitiveValue {
	class := getDOMCSSPrimitiveValueClass()
	rv := objc.Send[DOMCSSPrimitiveValue](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSPrimitiveValue/primitiveType
func (d DOMCSSPrimitiveValue) PrimitiveType() uint16 {
	rv := objc.Send[uint16](d.ID, objc.Sel("primitiveType"))
	return rv
}
