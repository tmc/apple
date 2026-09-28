// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
)

// The class instance for the [DOMHTMLHeadingElement] class.
var (
	_DOMHTMLHeadingElementClass     DOMHTMLHeadingElementClass
	_DOMHTMLHeadingElementClassOnce sync.Once
)

func getDOMHTMLHeadingElementClass() DOMHTMLHeadingElementClass {
	_DOMHTMLHeadingElementClassOnce.Do(func() {
		_DOMHTMLHeadingElementClass = DOMHTMLHeadingElementClass{class: objc.GetClass("DOMHTMLHeadingElement")}
	})
	return _DOMHTMLHeadingElementClass
}

// GetDOMHTMLHeadingElementClass returns the class object for DOMHTMLHeadingElement.
func GetDOMHTMLHeadingElementClass() DOMHTMLHeadingElementClass {
	return getDOMHTMLHeadingElementClass()
}

type DOMHTMLHeadingElementClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DOMHTMLHeadingElementClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DOMHTMLHeadingElementClass) Alloc() DOMHTMLHeadingElement {
	rv := objc.Send[DOMHTMLHeadingElement](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Instance Properties
//
//   - [DOMHTMLHeadingElement.Align]
//   - [DOMHTMLHeadingElement.SetAlign]
//
// See: https://developer.apple.com/documentation/WebKit/DOMHTMLHeadingElement
type DOMHTMLHeadingElement struct {
	DOMHTMLElement
}

// DOMHTMLHeadingElementFromID constructs a [DOMHTMLHeadingElement] from an objc.ID.
func DOMHTMLHeadingElementFromID(id objc.ID) DOMHTMLHeadingElement {
	return DOMHTMLHeadingElement{DOMHTMLElement: DOMHTMLElementFromID(id)}
}

// NOTE: DOMHTMLHeadingElement adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [DOMHTMLHeadingElement] class.
//
// # Instance Properties
//
//   - [IDOMHTMLHeadingElement.Align]
//   - [IDOMHTMLHeadingElement.SetAlign]
//
// See: https://developer.apple.com/documentation/WebKit/DOMHTMLHeadingElement
type IDOMHTMLHeadingElement interface {
	IDOMHTMLElement

	// Topic: Instance Properties

	Align() string
	SetAlign(value string)
}

// Init initializes the instance.
func (d DOMHTMLHeadingElement) Init() DOMHTMLHeadingElement {
	rv := objc.Send[DOMHTMLHeadingElement](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DOMHTMLHeadingElement) Autorelease() DOMHTMLHeadingElement {
	rv := objc.Send[DOMHTMLHeadingElement](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDOMHTMLHeadingElement creates a new DOMHTMLHeadingElement instance.
func NewDOMHTMLHeadingElement() DOMHTMLHeadingElement {
	class := getDOMHTMLHeadingElementClass()
	rv := objc.Send[DOMHTMLHeadingElement](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLHeadingElement/align
func (d DOMHTMLHeadingElement) Align() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("align"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLHeadingElement) SetAlign(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setAlign:"), objc.String(value))
}
