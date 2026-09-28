// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
)

// The class instance for the [DOMHTMLQuoteElement] class.
var (
	_DOMHTMLQuoteElementClass     DOMHTMLQuoteElementClass
	_DOMHTMLQuoteElementClassOnce sync.Once
)

func getDOMHTMLQuoteElementClass() DOMHTMLQuoteElementClass {
	_DOMHTMLQuoteElementClassOnce.Do(func() {
		_DOMHTMLQuoteElementClass = DOMHTMLQuoteElementClass{class: objc.GetClass("DOMHTMLQuoteElement")}
	})
	return _DOMHTMLQuoteElementClass
}

// GetDOMHTMLQuoteElementClass returns the class object for DOMHTMLQuoteElement.
func GetDOMHTMLQuoteElementClass() DOMHTMLQuoteElementClass {
	return getDOMHTMLQuoteElementClass()
}

type DOMHTMLQuoteElementClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DOMHTMLQuoteElementClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DOMHTMLQuoteElementClass) Alloc() DOMHTMLQuoteElement {
	rv := objc.Send[DOMHTMLQuoteElement](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Instance Properties
//
//   - [DOMHTMLQuoteElement.Cite]
//   - [DOMHTMLQuoteElement.SetCite]
//
// See: https://developer.apple.com/documentation/WebKit/DOMHTMLQuoteElement
type DOMHTMLQuoteElement struct {
	DOMHTMLElement
}

// DOMHTMLQuoteElementFromID constructs a [DOMHTMLQuoteElement] from an objc.ID.
func DOMHTMLQuoteElementFromID(id objc.ID) DOMHTMLQuoteElement {
	return DOMHTMLQuoteElement{DOMHTMLElement: DOMHTMLElementFromID(id)}
}

// NOTE: DOMHTMLQuoteElement adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [DOMHTMLQuoteElement] class.
//
// # Instance Properties
//
//   - [IDOMHTMLQuoteElement.Cite]
//   - [IDOMHTMLQuoteElement.SetCite]
//
// See: https://developer.apple.com/documentation/WebKit/DOMHTMLQuoteElement
type IDOMHTMLQuoteElement interface {
	IDOMHTMLElement

	// Topic: Instance Properties

	Cite() string
	SetCite(value string)
}

// Init initializes the instance.
func (d DOMHTMLQuoteElement) Init() DOMHTMLQuoteElement {
	rv := objc.Send[DOMHTMLQuoteElement](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DOMHTMLQuoteElement) Autorelease() DOMHTMLQuoteElement {
	rv := objc.Send[DOMHTMLQuoteElement](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDOMHTMLQuoteElement creates a new DOMHTMLQuoteElement instance.
func NewDOMHTMLQuoteElement() DOMHTMLQuoteElement {
	class := getDOMHTMLQuoteElementClass()
	rv := objc.Send[DOMHTMLQuoteElement](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLQuoteElement/cite
func (d DOMHTMLQuoteElement) Cite() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("cite"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLQuoteElement) SetCite(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setCite:"), objc.String(value))
}
