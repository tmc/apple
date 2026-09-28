// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
)

// The class instance for the [DOMHTMLLabelElement] class.
var (
	_DOMHTMLLabelElementClass     DOMHTMLLabelElementClass
	_DOMHTMLLabelElementClassOnce sync.Once
)

func getDOMHTMLLabelElementClass() DOMHTMLLabelElementClass {
	_DOMHTMLLabelElementClassOnce.Do(func() {
		_DOMHTMLLabelElementClass = DOMHTMLLabelElementClass{class: objc.GetClass("DOMHTMLLabelElement")}
	})
	return _DOMHTMLLabelElementClass
}

// GetDOMHTMLLabelElementClass returns the class object for DOMHTMLLabelElement.
func GetDOMHTMLLabelElementClass() DOMHTMLLabelElementClass {
	return getDOMHTMLLabelElementClass()
}

type DOMHTMLLabelElementClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DOMHTMLLabelElementClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DOMHTMLLabelElementClass) Alloc() DOMHTMLLabelElement {
	rv := objc.Send[DOMHTMLLabelElement](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Instance Properties
//
//   - [DOMHTMLLabelElement.Form]
//   - [DOMHTMLLabelElement.HtmlFor]
//   - [DOMHTMLLabelElement.SetHtmlFor]
//
// See: https://developer.apple.com/documentation/WebKit/DOMHTMLLabelElement
type DOMHTMLLabelElement struct {
	DOMHTMLElement
}

// DOMHTMLLabelElementFromID constructs a [DOMHTMLLabelElement] from an objc.ID.
func DOMHTMLLabelElementFromID(id objc.ID) DOMHTMLLabelElement {
	return DOMHTMLLabelElement{DOMHTMLElement: DOMHTMLElementFromID(id)}
}

// NOTE: DOMHTMLLabelElement adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [DOMHTMLLabelElement] class.
//
// # Instance Properties
//
//   - [IDOMHTMLLabelElement.Form]
//   - [IDOMHTMLLabelElement.HtmlFor]
//   - [IDOMHTMLLabelElement.SetHtmlFor]
//
// See: https://developer.apple.com/documentation/WebKit/DOMHTMLLabelElement
type IDOMHTMLLabelElement interface {
	IDOMHTMLElement

	// Topic: Instance Properties

	Form() IDOMHTMLFormElement
	HtmlFor() string
	SetHtmlFor(value string)
}

// Init initializes the instance.
func (d DOMHTMLLabelElement) Init() DOMHTMLLabelElement {
	rv := objc.Send[DOMHTMLLabelElement](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DOMHTMLLabelElement) Autorelease() DOMHTMLLabelElement {
	rv := objc.Send[DOMHTMLLabelElement](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDOMHTMLLabelElement creates a new DOMHTMLLabelElement instance.
func NewDOMHTMLLabelElement() DOMHTMLLabelElement {
	class := getDOMHTMLLabelElementClass()
	rv := objc.Send[DOMHTMLLabelElement](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLLabelElement/form
func (d DOMHTMLLabelElement) Form() IDOMHTMLFormElement {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("form"))
	return DOMHTMLFormElementFromID(objc.ID(rv))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLLabelElement/htmlFor
func (d DOMHTMLLabelElement) HtmlFor() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("htmlFor"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLLabelElement) SetHtmlFor(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setHtmlFor:"), objc.String(value))
}
