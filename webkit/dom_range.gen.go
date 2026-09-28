// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
)

// The class instance for the [DOMRange] class.
var (
	_DOMRangeClass     DOMRangeClass
	_DOMRangeClassOnce sync.Once
)

func getDOMRangeClass() DOMRangeClass {
	_DOMRangeClassOnce.Do(func() {
		_DOMRangeClass = DOMRangeClass{class: objc.GetClass("DOMRange")}
	})
	return _DOMRangeClass
}

// GetDOMRangeClass returns the class object for DOMRange.
func GetDOMRangeClass() DOMRangeClass {
	return getDOMRangeClass()
}

type DOMRangeClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DOMRangeClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DOMRangeClass) Alloc() DOMRange {
	rv := objc.Send[DOMRange](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Instance Properties
//
//   - [DOMRange.Collapsed]
//   - [DOMRange.CommonAncestorContainer]
//   - [DOMRange.EndContainer]
//   - [DOMRange.EndOffset]
//   - [DOMRange.MarkupString]: A string in markup format corresponding to the content in the range.
//   - [DOMRange.StartContainer]
//   - [DOMRange.StartOffset]
//   - [DOMRange.Text]
//   - [DOMRange.WebArchive]: A web archive of the content in the range.
//
// See: https://developer.apple.com/documentation/WebKit/DOMRange
type DOMRange struct {
	DOMObject
}

// DOMRangeFromID constructs a [DOMRange] from an objc.ID.
func DOMRangeFromID(id objc.ID) DOMRange {
	return DOMRange{DOMObject: DOMObjectFromID(id)}
}

// NOTE: DOMRange adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [DOMRange] class.
//
// # Instance Properties
//
//   - [IDOMRange.Collapsed]
//   - [IDOMRange.CommonAncestorContainer]
//   - [IDOMRange.EndContainer]
//   - [IDOMRange.EndOffset]
//   - [IDOMRange.MarkupString]: A string in markup format corresponding to the content in the range.
//   - [IDOMRange.StartContainer]
//   - [IDOMRange.StartOffset]
//   - [IDOMRange.Text]
//   - [IDOMRange.WebArchive]: A web archive of the content in the range.
//
// See: https://developer.apple.com/documentation/WebKit/DOMRange
type IDOMRange interface {
	IDOMObject

	// Topic: Instance Properties

	Collapsed() bool
	CommonAncestorContainer() IDOMNode
	EndContainer() IDOMNode
	EndOffset() int32
	// A string in markup format corresponding to the content in the range.
	MarkupString() string
	StartContainer() IDOMNode
	StartOffset() int32
	Text() string
	// A web archive of the content in the range.
	WebArchive() IWebArchive
}

// Init initializes the instance.
func (d DOMRange) Init() DOMRange {
	rv := objc.Send[DOMRange](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DOMRange) Autorelease() DOMRange {
	rv := objc.Send[DOMRange](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDOMRange creates a new DOMRange instance.
func NewDOMRange() DOMRange {
	class := getDOMRangeClass()
	rv := objc.Send[DOMRange](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMRange/collapsed
func (d DOMRange) Collapsed() bool {
	rv := objc.Send[bool](d.ID, objc.Sel("collapsed"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMRange/commonAncestorContainer
func (d DOMRange) CommonAncestorContainer() IDOMNode {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("commonAncestorContainer"))
	return DOMNodeFromID(objc.ID(rv))
}

// See: https://developer.apple.com/documentation/WebKit/DOMRange/endContainer
func (d DOMRange) EndContainer() IDOMNode {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("endContainer"))
	return DOMNodeFromID(objc.ID(rv))
}

// See: https://developer.apple.com/documentation/WebKit/DOMRange/endOffset
func (d DOMRange) EndOffset() int32 {
	rv := objc.Send[int32](d.ID, objc.Sel("endOffset"))
	return rv
}

// A string in markup format corresponding to the content in the range.
//
// See: https://developer.apple.com/documentation/WebKit/DOMRange/markupString
func (d DOMRange) MarkupString() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("markupString"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMRange/startContainer
func (d DOMRange) StartContainer() IDOMNode {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("startContainer"))
	return DOMNodeFromID(objc.ID(rv))
}

// See: https://developer.apple.com/documentation/WebKit/DOMRange/startOffset
func (d DOMRange) StartOffset() int32 {
	rv := objc.Send[int32](d.ID, objc.Sel("startOffset"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMRange/text
func (d DOMRange) Text() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("text"))
	return foundation.NSStringFromID(rv).String()
}

// A web archive of the content in the range.
//
// # Discussion
//
// Falls within the specified DOM range.
//
// See: https://developer.apple.com/documentation/WebKit/DOMRange/webArchive
func (d DOMRange) WebArchive() IWebArchive {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("webArchive"))
	return WebArchiveFromID(objc.ID(rv))
}
