// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
)

// The class instance for the [DOMHTMLOptGroupElement] class.
var (
	_DOMHTMLOptGroupElementClass     DOMHTMLOptGroupElementClass
	_DOMHTMLOptGroupElementClassOnce sync.Once
)

func getDOMHTMLOptGroupElementClass() DOMHTMLOptGroupElementClass {
	_DOMHTMLOptGroupElementClassOnce.Do(func() {
		_DOMHTMLOptGroupElementClass = DOMHTMLOptGroupElementClass{class: objc.GetClass("DOMHTMLOptGroupElement")}
	})
	return _DOMHTMLOptGroupElementClass
}

// GetDOMHTMLOptGroupElementClass returns the class object for DOMHTMLOptGroupElement.
func GetDOMHTMLOptGroupElementClass() DOMHTMLOptGroupElementClass {
	return getDOMHTMLOptGroupElementClass()
}

type DOMHTMLOptGroupElementClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DOMHTMLOptGroupElementClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DOMHTMLOptGroupElementClass) Alloc() DOMHTMLOptGroupElement {
	rv := objc.Send[DOMHTMLOptGroupElement](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Instance Properties
//
//   - [DOMHTMLOptGroupElement.Disabled]
//   - [DOMHTMLOptGroupElement.SetDisabled]
//   - [DOMHTMLOptGroupElement.Label]
//   - [DOMHTMLOptGroupElement.SetLabel]
//
// See: https://developer.apple.com/documentation/WebKit/DOMHTMLOptGroupElement
type DOMHTMLOptGroupElement struct {
	DOMHTMLElement
}

// DOMHTMLOptGroupElementFromID constructs a [DOMHTMLOptGroupElement] from an objc.ID.
func DOMHTMLOptGroupElementFromID(id objc.ID) DOMHTMLOptGroupElement {
	return DOMHTMLOptGroupElement{DOMHTMLElement: DOMHTMLElementFromID(id)}
}

// NOTE: DOMHTMLOptGroupElement adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [DOMHTMLOptGroupElement] class.
//
// # Instance Properties
//
//   - [IDOMHTMLOptGroupElement.Disabled]
//   - [IDOMHTMLOptGroupElement.SetDisabled]
//   - [IDOMHTMLOptGroupElement.Label]
//   - [IDOMHTMLOptGroupElement.SetLabel]
//
// See: https://developer.apple.com/documentation/WebKit/DOMHTMLOptGroupElement
type IDOMHTMLOptGroupElement interface {
	IDOMHTMLElement

	// Topic: Instance Properties

	Disabled() bool
	SetDisabled(value bool)
	Label() string
	SetLabel(value string)
}

// Init initializes the instance.
func (d DOMHTMLOptGroupElement) Init() DOMHTMLOptGroupElement {
	rv := objc.Send[DOMHTMLOptGroupElement](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DOMHTMLOptGroupElement) Autorelease() DOMHTMLOptGroupElement {
	rv := objc.Send[DOMHTMLOptGroupElement](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDOMHTMLOptGroupElement creates a new DOMHTMLOptGroupElement instance.
func NewDOMHTMLOptGroupElement() DOMHTMLOptGroupElement {
	class := getDOMHTMLOptGroupElementClass()
	rv := objc.Send[DOMHTMLOptGroupElement](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLOptGroupElement/disabled
func (d DOMHTMLOptGroupElement) Disabled() bool {
	rv := objc.Send[bool](d.ID, objc.Sel("disabled"))
	return rv
}
func (d DOMHTMLOptGroupElement) SetDisabled(value bool) {
	objc.Send[struct{}](d.ID, objc.Sel("setDisabled:"), value)
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLOptGroupElement/label
func (d DOMHTMLOptGroupElement) Label() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("label"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLOptGroupElement) SetLabel(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setLabel:"), objc.String(value))
}
