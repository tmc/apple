// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
)

// The class instance for the [DOMHTMLModElement] class.
var (
	_DOMHTMLModElementClass     DOMHTMLModElementClass
	_DOMHTMLModElementClassOnce sync.Once
)

func getDOMHTMLModElementClass() DOMHTMLModElementClass {
	_DOMHTMLModElementClassOnce.Do(func() {
		_DOMHTMLModElementClass = DOMHTMLModElementClass{class: objc.GetClass("DOMHTMLModElement")}
	})
	return _DOMHTMLModElementClass
}

// GetDOMHTMLModElementClass returns the class object for DOMHTMLModElement.
func GetDOMHTMLModElementClass() DOMHTMLModElementClass {
	return getDOMHTMLModElementClass()
}

type DOMHTMLModElementClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DOMHTMLModElementClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DOMHTMLModElementClass) Alloc() DOMHTMLModElement {
	rv := objc.Send[DOMHTMLModElement](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Instance Properties
//
//   - [DOMHTMLModElement.Cite]
//   - [DOMHTMLModElement.SetCite]
//   - [DOMHTMLModElement.DateTime]
//   - [DOMHTMLModElement.SetDateTime]
//
// See: https://developer.apple.com/documentation/WebKit/DOMHTMLModElement
type DOMHTMLModElement struct {
	DOMHTMLElement
}

// DOMHTMLModElementFromID constructs a [DOMHTMLModElement] from an objc.ID.
func DOMHTMLModElementFromID(id objc.ID) DOMHTMLModElement {
	return DOMHTMLModElement{DOMHTMLElement: DOMHTMLElementFromID(id)}
}

// NOTE: DOMHTMLModElement adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [DOMHTMLModElement] class.
//
// # Instance Properties
//
//   - [IDOMHTMLModElement.Cite]
//   - [IDOMHTMLModElement.SetCite]
//   - [IDOMHTMLModElement.DateTime]
//   - [IDOMHTMLModElement.SetDateTime]
//
// See: https://developer.apple.com/documentation/WebKit/DOMHTMLModElement
type IDOMHTMLModElement interface {
	IDOMHTMLElement

	// Topic: Instance Properties

	Cite() string
	SetCite(value string)
	DateTime() string
	SetDateTime(value string)
}

// Init initializes the instance.
func (d DOMHTMLModElement) Init() DOMHTMLModElement {
	rv := objc.Send[DOMHTMLModElement](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DOMHTMLModElement) Autorelease() DOMHTMLModElement {
	rv := objc.Send[DOMHTMLModElement](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDOMHTMLModElement creates a new DOMHTMLModElement instance.
func NewDOMHTMLModElement() DOMHTMLModElement {
	class := getDOMHTMLModElementClass()
	rv := objc.Send[DOMHTMLModElement](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLModElement/cite
func (d DOMHTMLModElement) Cite() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("cite"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLModElement) SetCite(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setCite:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLModElement/dateTime
func (d DOMHTMLModElement) DateTime() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("dateTime"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLModElement) SetDateTime(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setDateTime:"), objc.String(value))
}
