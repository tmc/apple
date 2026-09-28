// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [DOMComment] class.
var (
	_DOMCommentClass     DOMCommentClass
	_DOMCommentClassOnce sync.Once
)

func getDOMCommentClass() DOMCommentClass {
	_DOMCommentClassOnce.Do(func() {
		_DOMCommentClass = DOMCommentClass{class: objc.GetClass("DOMComment")}
	})
	return _DOMCommentClass
}

// GetDOMCommentClass returns the class object for DOMComment.
func GetDOMCommentClass() DOMCommentClass {
	return getDOMCommentClass()
}

type DOMCommentClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DOMCommentClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DOMCommentClass) Alloc() DOMComment {
	rv := objc.Send[DOMComment](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMComment
type DOMComment struct {
	DOMCharacterData
}

// DOMCommentFromID constructs a [DOMComment] from an objc.ID.
func DOMCommentFromID(id objc.ID) DOMComment {
	return DOMComment{DOMCharacterData: DOMCharacterDataFromID(id)}
}

// NOTE: DOMComment adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [DOMComment] class.
//
// See: https://developer.apple.com/documentation/WebKit/DOMComment
type IDOMComment interface {
	IDOMCharacterData
}

// Init initializes the instance.
func (d DOMComment) Init() DOMComment {
	rv := objc.Send[DOMComment](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DOMComment) Autorelease() DOMComment {
	rv := objc.Send[DOMComment](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDOMComment creates a new DOMComment instance.
func NewDOMComment() DOMComment {
	class := getDOMCommentClass()
	rv := objc.Send[DOMComment](objc.ID(class.class), objc.Sel("new"))
	return rv
}
