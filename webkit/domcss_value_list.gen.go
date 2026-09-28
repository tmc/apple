// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [DOMCSSValueList] class.
var (
	_DOMCSSValueListClass     DOMCSSValueListClass
	_DOMCSSValueListClassOnce sync.Once
)

func getDOMCSSValueListClass() DOMCSSValueListClass {
	_DOMCSSValueListClassOnce.Do(func() {
		_DOMCSSValueListClass = DOMCSSValueListClass{class: objc.GetClass("DOMCSSValueList")}
	})
	return _DOMCSSValueListClass
}

// GetDOMCSSValueListClass returns the class object for DOMCSSValueList.
func GetDOMCSSValueListClass() DOMCSSValueListClass {
	return getDOMCSSValueListClass()
}

type DOMCSSValueListClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DOMCSSValueListClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DOMCSSValueListClass) Alloc() DOMCSSValueList {
	rv := objc.Send[DOMCSSValueList](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Instance Properties
//
//   - [DOMCSSValueList.Length]
//
// See: https://developer.apple.com/documentation/WebKit/DOMCSSValueList
type DOMCSSValueList struct {
	DOMCSSValue
}

// DOMCSSValueListFromID constructs a [DOMCSSValueList] from an objc.ID.
func DOMCSSValueListFromID(id objc.ID) DOMCSSValueList {
	return DOMCSSValueList{DOMCSSValue: DOMCSSValueFromID(id)}
}

// NOTE: DOMCSSValueList adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [DOMCSSValueList] class.
//
// # Instance Properties
//
//   - [IDOMCSSValueList.Length]
//
// See: https://developer.apple.com/documentation/WebKit/DOMCSSValueList
type IDOMCSSValueList interface {
	IDOMCSSValue

	// Topic: Instance Properties

	Length() uint32
}

// Init initializes the instance.
func (d DOMCSSValueList) Init() DOMCSSValueList {
	rv := objc.Send[DOMCSSValueList](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DOMCSSValueList) Autorelease() DOMCSSValueList {
	rv := objc.Send[DOMCSSValueList](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDOMCSSValueList creates a new DOMCSSValueList instance.
func NewDOMCSSValueList() DOMCSSValueList {
	class := getDOMCSSValueListClass()
	rv := objc.Send[DOMCSSValueList](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSValueList/length
func (d DOMCSSValueList) Length() uint32 {
	rv := objc.Send[uint32](d.ID, objc.Sel("length"))
	return rv
}
