// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [DOMHTMLFieldSetElement] class.
var (
	_DOMHTMLFieldSetElementClass     DOMHTMLFieldSetElementClass
	_DOMHTMLFieldSetElementClassOnce sync.Once
)

func getDOMHTMLFieldSetElementClass() DOMHTMLFieldSetElementClass {
	_DOMHTMLFieldSetElementClassOnce.Do(func() {
		_DOMHTMLFieldSetElementClass = DOMHTMLFieldSetElementClass{class: objc.GetClass("DOMHTMLFieldSetElement")}
	})
	return _DOMHTMLFieldSetElementClass
}

// GetDOMHTMLFieldSetElementClass returns the class object for DOMHTMLFieldSetElement.
func GetDOMHTMLFieldSetElementClass() DOMHTMLFieldSetElementClass {
	return getDOMHTMLFieldSetElementClass()
}

type DOMHTMLFieldSetElementClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DOMHTMLFieldSetElementClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DOMHTMLFieldSetElementClass) Alloc() DOMHTMLFieldSetElement {
	rv := objc.Send[DOMHTMLFieldSetElement](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Instance Properties
//
//   - [DOMHTMLFieldSetElement.Form]
//
// See: https://developer.apple.com/documentation/WebKit/DOMHTMLFieldSetElement
type DOMHTMLFieldSetElement struct {
	DOMHTMLElement
}

// DOMHTMLFieldSetElementFromID constructs a [DOMHTMLFieldSetElement] from an objc.ID.
func DOMHTMLFieldSetElementFromID(id objc.ID) DOMHTMLFieldSetElement {
	return DOMHTMLFieldSetElement{DOMHTMLElement: DOMHTMLElementFromID(id)}
}

// NOTE: DOMHTMLFieldSetElement adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [DOMHTMLFieldSetElement] class.
//
// # Instance Properties
//
//   - [IDOMHTMLFieldSetElement.Form]
//
// See: https://developer.apple.com/documentation/WebKit/DOMHTMLFieldSetElement
type IDOMHTMLFieldSetElement interface {
	IDOMHTMLElement

	// Topic: Instance Properties

	Form() IDOMHTMLFormElement
}

// Init initializes the instance.
func (d DOMHTMLFieldSetElement) Init() DOMHTMLFieldSetElement {
	rv := objc.Send[DOMHTMLFieldSetElement](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DOMHTMLFieldSetElement) Autorelease() DOMHTMLFieldSetElement {
	rv := objc.Send[DOMHTMLFieldSetElement](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDOMHTMLFieldSetElement creates a new DOMHTMLFieldSetElement instance.
func NewDOMHTMLFieldSetElement() DOMHTMLFieldSetElement {
	class := getDOMHTMLFieldSetElementClass()
	rv := objc.Send[DOMHTMLFieldSetElement](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLFieldSetElement/form
func (d DOMHTMLFieldSetElement) Form() IDOMHTMLFormElement {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("form"))
	return DOMHTMLFormElementFromID(objc.ID(rv))
}
