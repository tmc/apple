// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [DOMCSSRuleList] class.
var (
	_DOMCSSRuleListClass     DOMCSSRuleListClass
	_DOMCSSRuleListClassOnce sync.Once
)

func getDOMCSSRuleListClass() DOMCSSRuleListClass {
	_DOMCSSRuleListClassOnce.Do(func() {
		_DOMCSSRuleListClass = DOMCSSRuleListClass{class: objc.GetClass("DOMCSSRuleList")}
	})
	return _DOMCSSRuleListClass
}

// GetDOMCSSRuleListClass returns the class object for DOMCSSRuleList.
func GetDOMCSSRuleListClass() DOMCSSRuleListClass {
	return getDOMCSSRuleListClass()
}

type DOMCSSRuleListClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DOMCSSRuleListClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DOMCSSRuleListClass) Alloc() DOMCSSRuleList {
	rv := objc.Send[DOMCSSRuleList](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Instance Properties
//
//   - [DOMCSSRuleList.Length]
//
// See: https://developer.apple.com/documentation/WebKit/DOMCSSRuleList
type DOMCSSRuleList struct {
	DOMObject
}

// DOMCSSRuleListFromID constructs a [DOMCSSRuleList] from an objc.ID.
func DOMCSSRuleListFromID(id objc.ID) DOMCSSRuleList {
	return DOMCSSRuleList{DOMObject: DOMObjectFromID(id)}
}

// NOTE: DOMCSSRuleList adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [DOMCSSRuleList] class.
//
// # Instance Properties
//
//   - [IDOMCSSRuleList.Length]
//
// See: https://developer.apple.com/documentation/WebKit/DOMCSSRuleList
type IDOMCSSRuleList interface {
	IDOMObject

	// Topic: Instance Properties

	Length() uint32
}

// Init initializes the instance.
func (d DOMCSSRuleList) Init() DOMCSSRuleList {
	rv := objc.Send[DOMCSSRuleList](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DOMCSSRuleList) Autorelease() DOMCSSRuleList {
	rv := objc.Send[DOMCSSRuleList](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDOMCSSRuleList creates a new DOMCSSRuleList instance.
func NewDOMCSSRuleList() DOMCSSRuleList {
	class := getDOMCSSRuleListClass()
	rv := objc.Send[DOMCSSRuleList](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSRuleList/length
func (d DOMCSSRuleList) Length() uint32 {
	rv := objc.Send[uint32](d.ID, objc.Sel("length"))
	return rv
}
