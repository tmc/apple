// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [DOMStyleSheetList] class.
var (
	_DOMStyleSheetListClass     DOMStyleSheetListClass
	_DOMStyleSheetListClassOnce sync.Once
)

func getDOMStyleSheetListClass() DOMStyleSheetListClass {
	_DOMStyleSheetListClassOnce.Do(func() {
		_DOMStyleSheetListClass = DOMStyleSheetListClass{class: objc.GetClass("DOMStyleSheetList")}
	})
	return _DOMStyleSheetListClass
}

// GetDOMStyleSheetListClass returns the class object for DOMStyleSheetList.
func GetDOMStyleSheetListClass() DOMStyleSheetListClass {
	return getDOMStyleSheetListClass()
}

type DOMStyleSheetListClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DOMStyleSheetListClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DOMStyleSheetListClass) Alloc() DOMStyleSheetList {
	rv := objc.Send[DOMStyleSheetList](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Instance Properties
//
//   - [DOMStyleSheetList.Length]
//
// See: https://developer.apple.com/documentation/WebKit/DOMStyleSheetList
type DOMStyleSheetList struct {
	DOMObject
}

// DOMStyleSheetListFromID constructs a [DOMStyleSheetList] from an objc.ID.
func DOMStyleSheetListFromID(id objc.ID) DOMStyleSheetList {
	return DOMStyleSheetList{DOMObject: DOMObjectFromID(id)}
}

// NOTE: DOMStyleSheetList adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [DOMStyleSheetList] class.
//
// # Instance Properties
//
//   - [IDOMStyleSheetList.Length]
//
// See: https://developer.apple.com/documentation/WebKit/DOMStyleSheetList
type IDOMStyleSheetList interface {
	IDOMObject

	// Topic: Instance Properties

	Length() uint32
}

// Init initializes the instance.
func (d DOMStyleSheetList) Init() DOMStyleSheetList {
	rv := objc.Send[DOMStyleSheetList](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DOMStyleSheetList) Autorelease() DOMStyleSheetList {
	rv := objc.Send[DOMStyleSheetList](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDOMStyleSheetList creates a new DOMStyleSheetList instance.
func NewDOMStyleSheetList() DOMStyleSheetList {
	class := getDOMStyleSheetListClass()
	rv := objc.Send[DOMStyleSheetList](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMStyleSheetList/length
func (d DOMStyleSheetList) Length() uint32 {
	rv := objc.Send[uint32](d.ID, objc.Sel("length"))
	return rv
}
