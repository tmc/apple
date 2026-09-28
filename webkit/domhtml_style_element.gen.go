// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
)

// The class instance for the [DOMHTMLStyleElement] class.
var (
	_DOMHTMLStyleElementClass     DOMHTMLStyleElementClass
	_DOMHTMLStyleElementClassOnce sync.Once
)

func getDOMHTMLStyleElementClass() DOMHTMLStyleElementClass {
	_DOMHTMLStyleElementClassOnce.Do(func() {
		_DOMHTMLStyleElementClass = DOMHTMLStyleElementClass{class: objc.GetClass("DOMHTMLStyleElement")}
	})
	return _DOMHTMLStyleElementClass
}

// GetDOMHTMLStyleElementClass returns the class object for DOMHTMLStyleElement.
func GetDOMHTMLStyleElementClass() DOMHTMLStyleElementClass {
	return getDOMHTMLStyleElementClass()
}

type DOMHTMLStyleElementClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DOMHTMLStyleElementClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DOMHTMLStyleElementClass) Alloc() DOMHTMLStyleElement {
	rv := objc.Send[DOMHTMLStyleElement](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Instance Properties
//
//   - [DOMHTMLStyleElement.Disabled]
//   - [DOMHTMLStyleElement.SetDisabled]
//   - [DOMHTMLStyleElement.Media]
//   - [DOMHTMLStyleElement.SetMedia]
//   - [DOMHTMLStyleElement.Type]
//   - [DOMHTMLStyleElement.SetType]
//
// See: https://developer.apple.com/documentation/WebKit/DOMHTMLStyleElement
type DOMHTMLStyleElement struct {
	DOMHTMLElement
}

// DOMHTMLStyleElementFromID constructs a [DOMHTMLStyleElement] from an objc.ID.
func DOMHTMLStyleElementFromID(id objc.ID) DOMHTMLStyleElement {
	return DOMHTMLStyleElement{DOMHTMLElement: DOMHTMLElementFromID(id)}
}

// NOTE: DOMHTMLStyleElement adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [DOMHTMLStyleElement] class.
//
// # Instance Properties
//
//   - [IDOMHTMLStyleElement.Disabled]
//   - [IDOMHTMLStyleElement.SetDisabled]
//   - [IDOMHTMLStyleElement.Media]
//   - [IDOMHTMLStyleElement.SetMedia]
//   - [IDOMHTMLStyleElement.Type]
//   - [IDOMHTMLStyleElement.SetType]
//
// See: https://developer.apple.com/documentation/WebKit/DOMHTMLStyleElement
type IDOMHTMLStyleElement interface {
	IDOMHTMLElement

	// Topic: Instance Properties

	Disabled() bool
	SetDisabled(value bool)
	Media() string
	SetMedia(value string)
	Type() string
	SetType(value string)
}

// Init initializes the instance.
func (d DOMHTMLStyleElement) Init() DOMHTMLStyleElement {
	rv := objc.Send[DOMHTMLStyleElement](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DOMHTMLStyleElement) Autorelease() DOMHTMLStyleElement {
	rv := objc.Send[DOMHTMLStyleElement](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDOMHTMLStyleElement creates a new DOMHTMLStyleElement instance.
func NewDOMHTMLStyleElement() DOMHTMLStyleElement {
	class := getDOMHTMLStyleElementClass()
	rv := objc.Send[DOMHTMLStyleElement](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLStyleElement/disabled
func (d DOMHTMLStyleElement) Disabled() bool {
	rv := objc.Send[bool](d.ID, objc.Sel("disabled"))
	return rv
}
func (d DOMHTMLStyleElement) SetDisabled(value bool) {
	objc.Send[struct{}](d.ID, objc.Sel("setDisabled:"), value)
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLStyleElement/media
func (d DOMHTMLStyleElement) Media() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("media"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLStyleElement) SetMedia(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setMedia:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLStyleElement/type
func (d DOMHTMLStyleElement) Type() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("type"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLStyleElement) SetType(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setType:"), objc.String(value))
}
