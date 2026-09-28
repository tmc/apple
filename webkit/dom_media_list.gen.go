// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
)

// The class instance for the [DOMMediaList] class.
var (
	_DOMMediaListClass     DOMMediaListClass
	_DOMMediaListClassOnce sync.Once
)

func getDOMMediaListClass() DOMMediaListClass {
	_DOMMediaListClassOnce.Do(func() {
		_DOMMediaListClass = DOMMediaListClass{class: objc.GetClass("DOMMediaList")}
	})
	return _DOMMediaListClass
}

// GetDOMMediaListClass returns the class object for DOMMediaList.
func GetDOMMediaListClass() DOMMediaListClass {
	return getDOMMediaListClass()
}

type DOMMediaListClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DOMMediaListClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DOMMediaListClass) Alloc() DOMMediaList {
	rv := objc.Send[DOMMediaList](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Instance Properties
//
//   - [DOMMediaList.Length]
//   - [DOMMediaList.MediaText]
//   - [DOMMediaList.SetMediaText]
//
// See: https://developer.apple.com/documentation/WebKit/DOMMediaList
type DOMMediaList struct {
	DOMObject
}

// DOMMediaListFromID constructs a [DOMMediaList] from an objc.ID.
func DOMMediaListFromID(id objc.ID) DOMMediaList {
	return DOMMediaList{DOMObject: DOMObjectFromID(id)}
}

// NOTE: DOMMediaList adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [DOMMediaList] class.
//
// # Instance Properties
//
//   - [IDOMMediaList.Length]
//   - [IDOMMediaList.MediaText]
//   - [IDOMMediaList.SetMediaText]
//
// See: https://developer.apple.com/documentation/WebKit/DOMMediaList
type IDOMMediaList interface {
	IDOMObject

	// Topic: Instance Properties

	Length() uint32
	MediaText() string
	SetMediaText(value string)
}

// Init initializes the instance.
func (d DOMMediaList) Init() DOMMediaList {
	rv := objc.Send[DOMMediaList](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DOMMediaList) Autorelease() DOMMediaList {
	rv := objc.Send[DOMMediaList](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDOMMediaList creates a new DOMMediaList instance.
func NewDOMMediaList() DOMMediaList {
	class := getDOMMediaListClass()
	rv := objc.Send[DOMMediaList](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMMediaList/length
func (d DOMMediaList) Length() uint32 {
	rv := objc.Send[uint32](d.ID, objc.Sel("length"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMMediaList/mediaText
func (d DOMMediaList) MediaText() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("mediaText"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMMediaList) SetMediaText(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setMediaText:"), objc.String(value))
}
