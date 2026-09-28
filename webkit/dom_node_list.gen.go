// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [DOMNodeList] class.
var (
	_DOMNodeListClass     DOMNodeListClass
	_DOMNodeListClassOnce sync.Once
)

func getDOMNodeListClass() DOMNodeListClass {
	_DOMNodeListClassOnce.Do(func() {
		_DOMNodeListClass = DOMNodeListClass{class: objc.GetClass("DOMNodeList")}
	})
	return _DOMNodeListClass
}

// GetDOMNodeListClass returns the class object for DOMNodeList.
func GetDOMNodeListClass() DOMNodeListClass {
	return getDOMNodeListClass()
}

type DOMNodeListClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DOMNodeListClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DOMNodeListClass) Alloc() DOMNodeList {
	rv := objc.Send[DOMNodeList](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Instance Properties
//
//   - [DOMNodeList.Length]
//
// See: https://developer.apple.com/documentation/WebKit/DOMNodeList
type DOMNodeList struct {
	DOMObject
}

// DOMNodeListFromID constructs a [DOMNodeList] from an objc.ID.
func DOMNodeListFromID(id objc.ID) DOMNodeList {
	return DOMNodeList{DOMObject: DOMObjectFromID(id)}
}

// NOTE: DOMNodeList adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [DOMNodeList] class.
//
// # Instance Properties
//
//   - [IDOMNodeList.Length]
//
// See: https://developer.apple.com/documentation/WebKit/DOMNodeList
type IDOMNodeList interface {
	IDOMObject

	// Topic: Instance Properties

	Length() uint32
}

// Init initializes the instance.
func (d DOMNodeList) Init() DOMNodeList {
	rv := objc.Send[DOMNodeList](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DOMNodeList) Autorelease() DOMNodeList {
	rv := objc.Send[DOMNodeList](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDOMNodeList creates a new DOMNodeList instance.
func NewDOMNodeList() DOMNodeList {
	class := getDOMNodeListClass()
	rv := objc.Send[DOMNodeList](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMNodeList/length
func (d DOMNodeList) Length() uint32 {
	rv := objc.Send[uint32](d.ID, objc.Sel("length"))
	return rv
}
