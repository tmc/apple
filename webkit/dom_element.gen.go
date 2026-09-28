// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"sync"

	"github.com/tmc/apple/appkit"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
)

// The class instance for the [DOMElement] class.
var (
	_DOMElementClass     DOMElementClass
	_DOMElementClassOnce sync.Once
)

func getDOMElementClass() DOMElementClass {
	_DOMElementClassOnce.Do(func() {
		_DOMElementClass = DOMElementClass{class: objc.GetClass("DOMElement")}
	})
	return _DOMElementClass
}

// GetDOMElementClass returns the class object for DOMElement.
func GetDOMElementClass() DOMElementClass {
	return getDOMElementClass()
}

type DOMElementClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DOMElementClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DOMElementClass) Alloc() DOMElement {
	rv := objc.Send[DOMElement](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Instance Properties
//
//   - [DOMElement.ChildElementCount]
//   - [DOMElement.ClassName]
//   - [DOMElement.SetClassName]
//   - [DOMElement.ClientHeight]
//   - [DOMElement.ClientLeft]
//   - [DOMElement.ClientTop]
//   - [DOMElement.ClientWidth]
//   - [DOMElement.FirstElementChild]
//   - [DOMElement.InnerHTML]
//   - [DOMElement.SetInnerHTML]
//   - [DOMElement.InnerText]
//   - [DOMElement.LastElementChild]
//   - [DOMElement.NextElementSibling]
//   - [DOMElement.OffsetHeight]
//   - [DOMElement.OffsetLeft]
//   - [DOMElement.OffsetParent]
//   - [DOMElement.OffsetTop]
//   - [DOMElement.OffsetWidth]
//   - [DOMElement.OuterHTML]
//   - [DOMElement.SetOuterHTML]
//   - [DOMElement.PreviousElementSibling]
//   - [DOMElement.ScrollHeight]
//   - [DOMElement.ScrollLeft]
//   - [DOMElement.SetScrollLeft]
//   - [DOMElement.ScrollTop]
//   - [DOMElement.SetScrollTop]
//   - [DOMElement.ScrollWidth]
//   - [DOMElement.Style]
//   - [DOMElement.TagName]
//
// # Instance Methods
//
//   - [DOMElement.Image]: Returns an image associated with the receiver.
//
// See: https://developer.apple.com/documentation/WebKit/DOMElement
type DOMElement struct {
	DOMNode
}

// DOMElementFromID constructs a [DOMElement] from an objc.ID.
func DOMElementFromID(id objc.ID) DOMElement {
	return DOMElement{DOMNode: DOMNodeFromID(id)}
}

// NOTE: DOMElement adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [DOMElement] class.
//
// # Instance Properties
//
//   - [IDOMElement.ChildElementCount]
//   - [IDOMElement.ClassName]
//   - [IDOMElement.SetClassName]
//   - [IDOMElement.ClientHeight]
//   - [IDOMElement.ClientLeft]
//   - [IDOMElement.ClientTop]
//   - [IDOMElement.ClientWidth]
//   - [IDOMElement.FirstElementChild]
//   - [IDOMElement.InnerHTML]
//   - [IDOMElement.SetInnerHTML]
//   - [IDOMElement.InnerText]
//   - [IDOMElement.LastElementChild]
//   - [IDOMElement.NextElementSibling]
//   - [IDOMElement.OffsetHeight]
//   - [IDOMElement.OffsetLeft]
//   - [IDOMElement.OffsetParent]
//   - [IDOMElement.OffsetTop]
//   - [IDOMElement.OffsetWidth]
//   - [IDOMElement.OuterHTML]
//   - [IDOMElement.SetOuterHTML]
//   - [IDOMElement.PreviousElementSibling]
//   - [IDOMElement.ScrollHeight]
//   - [IDOMElement.ScrollLeft]
//   - [IDOMElement.SetScrollLeft]
//   - [IDOMElement.ScrollTop]
//   - [IDOMElement.SetScrollTop]
//   - [IDOMElement.ScrollWidth]
//   - [IDOMElement.Style]
//   - [IDOMElement.TagName]
//
// # Instance Methods
//
//   - [IDOMElement.Image]: Returns an image associated with the receiver.
//
// See: https://developer.apple.com/documentation/WebKit/DOMElement
type IDOMElement interface {
	IDOMNode

	// Topic: Instance Properties

	ChildElementCount() uint32
	ClassName() string
	SetClassName(value string)
	ClientHeight() int32
	ClientLeft() int32
	ClientTop() int32
	ClientWidth() int32
	FirstElementChild() IDOMElement
	InnerHTML() string
	SetInnerHTML(value string)
	InnerText() string
	LastElementChild() IDOMElement
	NextElementSibling() IDOMElement
	OffsetHeight() int32
	OffsetLeft() int32
	OffsetParent() IDOMElement
	OffsetTop() int32
	OffsetWidth() int32
	OuterHTML() string
	SetOuterHTML(value string)
	PreviousElementSibling() IDOMElement
	ScrollHeight() int32
	ScrollLeft() int32
	SetScrollLeft(value int32)
	ScrollTop() int32
	SetScrollTop(value int32)
	ScrollWidth() int32
	Style() IDOMCSSStyleDeclaration
	TagName() string

	// Topic: Instance Methods

	// Returns an image associated with the receiver.
	Image() appkit.NSImage
}

// Init initializes the instance.
func (d DOMElement) Init() DOMElement {
	rv := objc.Send[DOMElement](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DOMElement) Autorelease() DOMElement {
	rv := objc.Send[DOMElement](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDOMElement creates a new DOMElement instance.
func NewDOMElement() DOMElement {
	class := getDOMElementClass()
	rv := objc.Send[DOMElement](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// Returns an image associated with the receiver.
//
// # Discussion
//
// Returns an [NSImage] for the receiver if it is a [DOMHTMLImageElement]
// object—a [DOMHTMLObjectElement] object with an image loaded or a
// [DOMHTMLInputElement] object of type image. Returns `nil` if there is an
// error loading the image or the element does not contain an image.
//
// See: https://developer.apple.com/documentation/WebKit/DOMElement/image()
func (d DOMElement) Image() appkit.NSImage {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("image"))
	return appkit.NSImageFromID(rv)
}

// See: https://developer.apple.com/documentation/WebKit/DOMElement/childElementCount
func (d DOMElement) ChildElementCount() uint32 {
	rv := objc.Send[uint32](d.ID, objc.Sel("childElementCount"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMElement/className
func (d DOMElement) ClassName() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("className"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMElement) SetClassName(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setClassName:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMElement/clientHeight
func (d DOMElement) ClientHeight() int32 {
	rv := objc.Send[int32](d.ID, objc.Sel("clientHeight"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMElement/clientLeft
func (d DOMElement) ClientLeft() int32 {
	rv := objc.Send[int32](d.ID, objc.Sel("clientLeft"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMElement/clientTop
func (d DOMElement) ClientTop() int32 {
	rv := objc.Send[int32](d.ID, objc.Sel("clientTop"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMElement/clientWidth
func (d DOMElement) ClientWidth() int32 {
	rv := objc.Send[int32](d.ID, objc.Sel("clientWidth"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMElement/firstElementChild
func (d DOMElement) FirstElementChild() IDOMElement {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("firstElementChild"))
	return DOMElementFromID(objc.ID(rv))
}

// See: https://developer.apple.com/documentation/WebKit/DOMElement/innerHTML
func (d DOMElement) InnerHTML() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("innerHTML"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMElement) SetInnerHTML(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setInnerHTML:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMElement/innerText
func (d DOMElement) InnerText() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("innerText"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMElement/lastElementChild
func (d DOMElement) LastElementChild() IDOMElement {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("lastElementChild"))
	return DOMElementFromID(objc.ID(rv))
}

// See: https://developer.apple.com/documentation/WebKit/DOMElement/nextElementSibling
func (d DOMElement) NextElementSibling() IDOMElement {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("nextElementSibling"))
	return DOMElementFromID(objc.ID(rv))
}

// See: https://developer.apple.com/documentation/WebKit/DOMElement/offsetHeight
func (d DOMElement) OffsetHeight() int32 {
	rv := objc.Send[int32](d.ID, objc.Sel("offsetHeight"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMElement/offsetLeft
func (d DOMElement) OffsetLeft() int32 {
	rv := objc.Send[int32](d.ID, objc.Sel("offsetLeft"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMElement/offsetParent
func (d DOMElement) OffsetParent() IDOMElement {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("offsetParent"))
	return DOMElementFromID(objc.ID(rv))
}

// See: https://developer.apple.com/documentation/WebKit/DOMElement/offsetTop
func (d DOMElement) OffsetTop() int32 {
	rv := objc.Send[int32](d.ID, objc.Sel("offsetTop"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMElement/offsetWidth
func (d DOMElement) OffsetWidth() int32 {
	rv := objc.Send[int32](d.ID, objc.Sel("offsetWidth"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMElement/outerHTML
func (d DOMElement) OuterHTML() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("outerHTML"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMElement) SetOuterHTML(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setOuterHTML:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMElement/previousElementSibling
func (d DOMElement) PreviousElementSibling() IDOMElement {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("previousElementSibling"))
	return DOMElementFromID(objc.ID(rv))
}

// See: https://developer.apple.com/documentation/WebKit/DOMElement/scrollHeight
func (d DOMElement) ScrollHeight() int32 {
	rv := objc.Send[int32](d.ID, objc.Sel("scrollHeight"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMElement/scrollLeft
func (d DOMElement) ScrollLeft() int32 {
	rv := objc.Send[int32](d.ID, objc.Sel("scrollLeft"))
	return rv
}
func (d DOMElement) SetScrollLeft(value int32) {
	objc.Send[struct{}](d.ID, objc.Sel("setScrollLeft:"), value)
}

// See: https://developer.apple.com/documentation/WebKit/DOMElement/scrollTop
func (d DOMElement) ScrollTop() int32 {
	rv := objc.Send[int32](d.ID, objc.Sel("scrollTop"))
	return rv
}
func (d DOMElement) SetScrollTop(value int32) {
	objc.Send[struct{}](d.ID, objc.Sel("setScrollTop:"), value)
}

// See: https://developer.apple.com/documentation/WebKit/DOMElement/scrollWidth
func (d DOMElement) ScrollWidth() int32 {
	rv := objc.Send[int32](d.ID, objc.Sel("scrollWidth"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMElement/style
func (d DOMElement) Style() IDOMCSSStyleDeclaration {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("style"))
	return DOMCSSStyleDeclarationFromID(objc.ID(rv))
}

// See: https://developer.apple.com/documentation/WebKit/DOMElement/tagName
func (d DOMElement) TagName() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("tagName"))
	return foundation.NSStringFromID(rv).String()
}
