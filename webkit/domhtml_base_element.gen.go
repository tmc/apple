// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
)

// The class instance for the [DOMHTMLBaseElement] class.
var (
	_DOMHTMLBaseElementClass     DOMHTMLBaseElementClass
	_DOMHTMLBaseElementClassOnce sync.Once
)

func getDOMHTMLBaseElementClass() DOMHTMLBaseElementClass {
	_DOMHTMLBaseElementClassOnce.Do(func() {
		_DOMHTMLBaseElementClass = DOMHTMLBaseElementClass{class: objc.GetClass("DOMHTMLBaseElement")}
	})
	return _DOMHTMLBaseElementClass
}

// GetDOMHTMLBaseElementClass returns the class object for DOMHTMLBaseElement.
func GetDOMHTMLBaseElementClass() DOMHTMLBaseElementClass {
	return getDOMHTMLBaseElementClass()
}

type DOMHTMLBaseElementClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DOMHTMLBaseElementClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DOMHTMLBaseElementClass) Alloc() DOMHTMLBaseElement {
	rv := objc.Send[DOMHTMLBaseElement](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Instance Properties
//
//   - [DOMHTMLBaseElement.Href]
//   - [DOMHTMLBaseElement.SetHref]
//   - [DOMHTMLBaseElement.Target]
//   - [DOMHTMLBaseElement.SetTarget]
//
// See: https://developer.apple.com/documentation/WebKit/DOMHTMLBaseElement
type DOMHTMLBaseElement struct {
	DOMHTMLElement
}

// DOMHTMLBaseElementFromID constructs a [DOMHTMLBaseElement] from an objc.ID.
func DOMHTMLBaseElementFromID(id objc.ID) DOMHTMLBaseElement {
	return DOMHTMLBaseElement{DOMHTMLElement: DOMHTMLElementFromID(id)}
}

// NOTE: DOMHTMLBaseElement adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [DOMHTMLBaseElement] class.
//
// # Instance Properties
//
//   - [IDOMHTMLBaseElement.Href]
//   - [IDOMHTMLBaseElement.SetHref]
//   - [IDOMHTMLBaseElement.Target]
//   - [IDOMHTMLBaseElement.SetTarget]
//
// See: https://developer.apple.com/documentation/WebKit/DOMHTMLBaseElement
type IDOMHTMLBaseElement interface {
	IDOMHTMLElement

	// Topic: Instance Properties

	Href() string
	SetHref(value string)
	Target() string
	SetTarget(value string)
}

// Init initializes the instance.
func (d DOMHTMLBaseElement) Init() DOMHTMLBaseElement {
	rv := objc.Send[DOMHTMLBaseElement](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DOMHTMLBaseElement) Autorelease() DOMHTMLBaseElement {
	rv := objc.Send[DOMHTMLBaseElement](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDOMHTMLBaseElement creates a new DOMHTMLBaseElement instance.
func NewDOMHTMLBaseElement() DOMHTMLBaseElement {
	class := getDOMHTMLBaseElementClass()
	rv := objc.Send[DOMHTMLBaseElement](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLBaseElement/href
func (d DOMHTMLBaseElement) Href() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("href"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLBaseElement) SetHref(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setHref:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLBaseElement/target
func (d DOMHTMLBaseElement) Target() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("target"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLBaseElement) SetTarget(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setTarget:"), objc.String(value))
}
