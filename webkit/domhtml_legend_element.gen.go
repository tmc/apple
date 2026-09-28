// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
)

// The class instance for the [DOMHTMLLegendElement] class.
var (
	_DOMHTMLLegendElementClass     DOMHTMLLegendElementClass
	_DOMHTMLLegendElementClassOnce sync.Once
)

func getDOMHTMLLegendElementClass() DOMHTMLLegendElementClass {
	_DOMHTMLLegendElementClassOnce.Do(func() {
		_DOMHTMLLegendElementClass = DOMHTMLLegendElementClass{class: objc.GetClass("DOMHTMLLegendElement")}
	})
	return _DOMHTMLLegendElementClass
}

// GetDOMHTMLLegendElementClass returns the class object for DOMHTMLLegendElement.
func GetDOMHTMLLegendElementClass() DOMHTMLLegendElementClass {
	return getDOMHTMLLegendElementClass()
}

type DOMHTMLLegendElementClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DOMHTMLLegendElementClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DOMHTMLLegendElementClass) Alloc() DOMHTMLLegendElement {
	rv := objc.Send[DOMHTMLLegendElement](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Instance Properties
//
//   - [DOMHTMLLegendElement.Align]
//   - [DOMHTMLLegendElement.SetAlign]
//   - [DOMHTMLLegendElement.Form]
//
// See: https://developer.apple.com/documentation/WebKit/DOMHTMLLegendElement
type DOMHTMLLegendElement struct {
	DOMHTMLElement
}

// DOMHTMLLegendElementFromID constructs a [DOMHTMLLegendElement] from an objc.ID.
func DOMHTMLLegendElementFromID(id objc.ID) DOMHTMLLegendElement {
	return DOMHTMLLegendElement{DOMHTMLElement: DOMHTMLElementFromID(id)}
}

// NOTE: DOMHTMLLegendElement adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [DOMHTMLLegendElement] class.
//
// # Instance Properties
//
//   - [IDOMHTMLLegendElement.Align]
//   - [IDOMHTMLLegendElement.SetAlign]
//   - [IDOMHTMLLegendElement.Form]
//
// See: https://developer.apple.com/documentation/WebKit/DOMHTMLLegendElement
type IDOMHTMLLegendElement interface {
	IDOMHTMLElement

	// Topic: Instance Properties

	Align() string
	SetAlign(value string)
	Form() IDOMHTMLFormElement
}

// Init initializes the instance.
func (d DOMHTMLLegendElement) Init() DOMHTMLLegendElement {
	rv := objc.Send[DOMHTMLLegendElement](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DOMHTMLLegendElement) Autorelease() DOMHTMLLegendElement {
	rv := objc.Send[DOMHTMLLegendElement](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDOMHTMLLegendElement creates a new DOMHTMLLegendElement instance.
func NewDOMHTMLLegendElement() DOMHTMLLegendElement {
	class := getDOMHTMLLegendElementClass()
	rv := objc.Send[DOMHTMLLegendElement](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLLegendElement/align
func (d DOMHTMLLegendElement) Align() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("align"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLLegendElement) SetAlign(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setAlign:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLLegendElement/form
func (d DOMHTMLLegendElement) Form() IDOMHTMLFormElement {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("form"))
	return DOMHTMLFormElementFromID(objc.ID(rv))
}
