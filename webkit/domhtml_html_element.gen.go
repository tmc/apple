// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
)

// The class instance for the [DOMHTMLHtmlElement] class.
var (
	_DOMHTMLHtmlElementClass     DOMHTMLHtmlElementClass
	_DOMHTMLHtmlElementClassOnce sync.Once
)

func getDOMHTMLHtmlElementClass() DOMHTMLHtmlElementClass {
	_DOMHTMLHtmlElementClassOnce.Do(func() {
		_DOMHTMLHtmlElementClass = DOMHTMLHtmlElementClass{class: objc.GetClass("DOMHTMLHtmlElement")}
	})
	return _DOMHTMLHtmlElementClass
}

// GetDOMHTMLHtmlElementClass returns the class object for DOMHTMLHtmlElement.
func GetDOMHTMLHtmlElementClass() DOMHTMLHtmlElementClass {
	return getDOMHTMLHtmlElementClass()
}

type DOMHTMLHtmlElementClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DOMHTMLHtmlElementClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DOMHTMLHtmlElementClass) Alloc() DOMHTMLHtmlElement {
	rv := objc.Send[DOMHTMLHtmlElement](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Instance Properties
//
//   - [DOMHTMLHtmlElement.Version]
//   - [DOMHTMLHtmlElement.SetVersion]
//
// See: https://developer.apple.com/documentation/WebKit/DOMHTMLHtmlElement
type DOMHTMLHtmlElement struct {
	DOMHTMLElement
}

// DOMHTMLHtmlElementFromID constructs a [DOMHTMLHtmlElement] from an objc.ID.
func DOMHTMLHtmlElementFromID(id objc.ID) DOMHTMLHtmlElement {
	return DOMHTMLHtmlElement{DOMHTMLElement: DOMHTMLElementFromID(id)}
}

// NOTE: DOMHTMLHtmlElement adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [DOMHTMLHtmlElement] class.
//
// # Instance Properties
//
//   - [IDOMHTMLHtmlElement.Version]
//   - [IDOMHTMLHtmlElement.SetVersion]
//
// See: https://developer.apple.com/documentation/WebKit/DOMHTMLHtmlElement
type IDOMHTMLHtmlElement interface {
	IDOMHTMLElement

	// Topic: Instance Properties

	Version() string
	SetVersion(value string)
}

// Init initializes the instance.
func (d DOMHTMLHtmlElement) Init() DOMHTMLHtmlElement {
	rv := objc.Send[DOMHTMLHtmlElement](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DOMHTMLHtmlElement) Autorelease() DOMHTMLHtmlElement {
	rv := objc.Send[DOMHTMLHtmlElement](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDOMHTMLHtmlElement creates a new DOMHTMLHtmlElement instance.
func NewDOMHTMLHtmlElement() DOMHTMLHtmlElement {
	class := getDOMHTMLHtmlElementClass()
	rv := objc.Send[DOMHTMLHtmlElement](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLHtmlElement/version
func (d DOMHTMLHtmlElement) Version() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("version"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLHtmlElement) SetVersion(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setVersion:"), objc.String(value))
}
