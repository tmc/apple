// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [DOMFileList] class.
var (
	_DOMFileListClass     DOMFileListClass
	_DOMFileListClassOnce sync.Once
)

func getDOMFileListClass() DOMFileListClass {
	_DOMFileListClassOnce.Do(func() {
		_DOMFileListClass = DOMFileListClass{class: objc.GetClass("DOMFileList")}
	})
	return _DOMFileListClass
}

// GetDOMFileListClass returns the class object for DOMFileList.
func GetDOMFileListClass() DOMFileListClass {
	return getDOMFileListClass()
}

type DOMFileListClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DOMFileListClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DOMFileListClass) Alloc() DOMFileList {
	rv := objc.Send[DOMFileList](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Instance Properties
//
//   - [DOMFileList.Length]
//
// See: https://developer.apple.com/documentation/WebKit/DOMFileList
type DOMFileList struct {
	DOMObject
}

// DOMFileListFromID constructs a [DOMFileList] from an objc.ID.
func DOMFileListFromID(id objc.ID) DOMFileList {
	return DOMFileList{DOMObject: DOMObjectFromID(id)}
}

// NOTE: DOMFileList adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [DOMFileList] class.
//
// # Instance Properties
//
//   - [IDOMFileList.Length]
//
// See: https://developer.apple.com/documentation/WebKit/DOMFileList
type IDOMFileList interface {
	IDOMObject

	// Topic: Instance Properties

	Length() uint32
}

// Init initializes the instance.
func (d DOMFileList) Init() DOMFileList {
	rv := objc.Send[DOMFileList](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DOMFileList) Autorelease() DOMFileList {
	rv := objc.Send[DOMFileList](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDOMFileList creates a new DOMFileList instance.
func NewDOMFileList() DOMFileList {
	class := getDOMFileListClass()
	rv := objc.Send[DOMFileList](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMFileList/length
func (d DOMFileList) Length() uint32 {
	rv := objc.Send[uint32](d.ID, objc.Sel("length"))
	return rv
}
