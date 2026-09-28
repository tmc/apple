// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
)

// The class instance for the [DOMHTMLScriptElement] class.
var (
	_DOMHTMLScriptElementClass     DOMHTMLScriptElementClass
	_DOMHTMLScriptElementClassOnce sync.Once
)

func getDOMHTMLScriptElementClass() DOMHTMLScriptElementClass {
	_DOMHTMLScriptElementClassOnce.Do(func() {
		_DOMHTMLScriptElementClass = DOMHTMLScriptElementClass{class: objc.GetClass("DOMHTMLScriptElement")}
	})
	return _DOMHTMLScriptElementClass
}

// GetDOMHTMLScriptElementClass returns the class object for DOMHTMLScriptElement.
func GetDOMHTMLScriptElementClass() DOMHTMLScriptElementClass {
	return getDOMHTMLScriptElementClass()
}

type DOMHTMLScriptElementClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DOMHTMLScriptElementClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DOMHTMLScriptElementClass) Alloc() DOMHTMLScriptElement {
	rv := objc.Send[DOMHTMLScriptElement](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Instance Properties
//
//   - [DOMHTMLScriptElement.Charset]
//   - [DOMHTMLScriptElement.SetCharset]
//   - [DOMHTMLScriptElement.Defer]
//   - [DOMHTMLScriptElement.SetDefer]
//   - [DOMHTMLScriptElement.Event]
//   - [DOMHTMLScriptElement.SetEvent]
//   - [DOMHTMLScriptElement.HtmlFor]
//   - [DOMHTMLScriptElement.SetHtmlFor]
//   - [DOMHTMLScriptElement.Src]
//   - [DOMHTMLScriptElement.SetSrc]
//   - [DOMHTMLScriptElement.Text]
//   - [DOMHTMLScriptElement.SetText]
//   - [DOMHTMLScriptElement.Type]
//   - [DOMHTMLScriptElement.SetType]
//
// See: https://developer.apple.com/documentation/WebKit/DOMHTMLScriptElement
type DOMHTMLScriptElement struct {
	DOMHTMLElement
}

// DOMHTMLScriptElementFromID constructs a [DOMHTMLScriptElement] from an objc.ID.
func DOMHTMLScriptElementFromID(id objc.ID) DOMHTMLScriptElement {
	return DOMHTMLScriptElement{DOMHTMLElement: DOMHTMLElementFromID(id)}
}

// NOTE: DOMHTMLScriptElement adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [DOMHTMLScriptElement] class.
//
// # Instance Properties
//
//   - [IDOMHTMLScriptElement.Charset]
//   - [IDOMHTMLScriptElement.SetCharset]
//   - [IDOMHTMLScriptElement.Defer]
//   - [IDOMHTMLScriptElement.SetDefer]
//   - [IDOMHTMLScriptElement.Event]
//   - [IDOMHTMLScriptElement.SetEvent]
//   - [IDOMHTMLScriptElement.HtmlFor]
//   - [IDOMHTMLScriptElement.SetHtmlFor]
//   - [IDOMHTMLScriptElement.Src]
//   - [IDOMHTMLScriptElement.SetSrc]
//   - [IDOMHTMLScriptElement.Text]
//   - [IDOMHTMLScriptElement.SetText]
//   - [IDOMHTMLScriptElement.Type]
//   - [IDOMHTMLScriptElement.SetType]
//
// See: https://developer.apple.com/documentation/WebKit/DOMHTMLScriptElement
type IDOMHTMLScriptElement interface {
	IDOMHTMLElement

	// Topic: Instance Properties

	Charset() string
	SetCharset(value string)
	Defer() bool
	SetDefer(value bool)
	Event() string
	SetEvent(value string)
	HtmlFor() string
	SetHtmlFor(value string)
	Src() string
	SetSrc(value string)
	Text() string
	SetText(value string)
	Type() string
	SetType(value string)
}

// Init initializes the instance.
func (d DOMHTMLScriptElement) Init() DOMHTMLScriptElement {
	rv := objc.Send[DOMHTMLScriptElement](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DOMHTMLScriptElement) Autorelease() DOMHTMLScriptElement {
	rv := objc.Send[DOMHTMLScriptElement](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDOMHTMLScriptElement creates a new DOMHTMLScriptElement instance.
func NewDOMHTMLScriptElement() DOMHTMLScriptElement {
	class := getDOMHTMLScriptElementClass()
	rv := objc.Send[DOMHTMLScriptElement](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLScriptElement/charset
func (d DOMHTMLScriptElement) Charset() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("charset"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLScriptElement) SetCharset(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setCharset:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLScriptElement/defer
func (d DOMHTMLScriptElement) Defer() bool {
	rv := objc.Send[bool](d.ID, objc.Sel("defer"))
	return rv
}
func (d DOMHTMLScriptElement) SetDefer(value bool) {
	objc.Send[struct{}](d.ID, objc.Sel("setDefer:"), value)
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLScriptElement/event
func (d DOMHTMLScriptElement) Event() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("event"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLScriptElement) SetEvent(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setEvent:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLScriptElement/htmlFor
func (d DOMHTMLScriptElement) HtmlFor() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("htmlFor"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLScriptElement) SetHtmlFor(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setHtmlFor:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLScriptElement/src
func (d DOMHTMLScriptElement) Src() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("src"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLScriptElement) SetSrc(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setSrc:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLScriptElement/text
func (d DOMHTMLScriptElement) Text() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("text"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLScriptElement) SetText(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setText:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLScriptElement/type
func (d DOMHTMLScriptElement) Type() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("type"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLScriptElement) SetType(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setType:"), objc.String(value))
}
