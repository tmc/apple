// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
)

// The class instance for the [DOMHTMLTableCaptionElement] class.
var (
	_DOMHTMLTableCaptionElementClass     DOMHTMLTableCaptionElementClass
	_DOMHTMLTableCaptionElementClassOnce sync.Once
)

func getDOMHTMLTableCaptionElementClass() DOMHTMLTableCaptionElementClass {
	_DOMHTMLTableCaptionElementClassOnce.Do(func() {
		_DOMHTMLTableCaptionElementClass = DOMHTMLTableCaptionElementClass{class: objc.GetClass("DOMHTMLTableCaptionElement")}
	})
	return _DOMHTMLTableCaptionElementClass
}

// GetDOMHTMLTableCaptionElementClass returns the class object for DOMHTMLTableCaptionElement.
func GetDOMHTMLTableCaptionElementClass() DOMHTMLTableCaptionElementClass {
	return getDOMHTMLTableCaptionElementClass()
}

type DOMHTMLTableCaptionElementClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DOMHTMLTableCaptionElementClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DOMHTMLTableCaptionElementClass) Alloc() DOMHTMLTableCaptionElement {
	rv := objc.Send[DOMHTMLTableCaptionElement](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Instance Properties
//
//   - [DOMHTMLTableCaptionElement.Align]
//   - [DOMHTMLTableCaptionElement.SetAlign]
//
// See: https://developer.apple.com/documentation/WebKit/DOMHTMLTableCaptionElement
type DOMHTMLTableCaptionElement struct {
	DOMHTMLElement
}

// DOMHTMLTableCaptionElementFromID constructs a [DOMHTMLTableCaptionElement] from an objc.ID.
func DOMHTMLTableCaptionElementFromID(id objc.ID) DOMHTMLTableCaptionElement {
	return DOMHTMLTableCaptionElement{DOMHTMLElement: DOMHTMLElementFromID(id)}
}

// NOTE: DOMHTMLTableCaptionElement adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [DOMHTMLTableCaptionElement] class.
//
// # Instance Properties
//
//   - [IDOMHTMLTableCaptionElement.Align]
//   - [IDOMHTMLTableCaptionElement.SetAlign]
//
// See: https://developer.apple.com/documentation/WebKit/DOMHTMLTableCaptionElement
type IDOMHTMLTableCaptionElement interface {
	IDOMHTMLElement

	// Topic: Instance Properties

	Align() string
	SetAlign(value string)
}

// Init initializes the instance.
func (d DOMHTMLTableCaptionElement) Init() DOMHTMLTableCaptionElement {
	rv := objc.Send[DOMHTMLTableCaptionElement](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DOMHTMLTableCaptionElement) Autorelease() DOMHTMLTableCaptionElement {
	rv := objc.Send[DOMHTMLTableCaptionElement](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDOMHTMLTableCaptionElement creates a new DOMHTMLTableCaptionElement instance.
func NewDOMHTMLTableCaptionElement() DOMHTMLTableCaptionElement {
	class := getDOMHTMLTableCaptionElementClass()
	rv := objc.Send[DOMHTMLTableCaptionElement](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLTableCaptionElement/align
func (d DOMHTMLTableCaptionElement) Align() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("align"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLTableCaptionElement) SetAlign(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setAlign:"), objc.String(value))
}
