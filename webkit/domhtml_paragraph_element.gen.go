// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
)

// The class instance for the [DOMHTMLParagraphElement] class.
var (
	_DOMHTMLParagraphElementClass     DOMHTMLParagraphElementClass
	_DOMHTMLParagraphElementClassOnce sync.Once
)

func getDOMHTMLParagraphElementClass() DOMHTMLParagraphElementClass {
	_DOMHTMLParagraphElementClassOnce.Do(func() {
		_DOMHTMLParagraphElementClass = DOMHTMLParagraphElementClass{class: objc.GetClass("DOMHTMLParagraphElement")}
	})
	return _DOMHTMLParagraphElementClass
}

// GetDOMHTMLParagraphElementClass returns the class object for DOMHTMLParagraphElement.
func GetDOMHTMLParagraphElementClass() DOMHTMLParagraphElementClass {
	return getDOMHTMLParagraphElementClass()
}

type DOMHTMLParagraphElementClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DOMHTMLParagraphElementClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DOMHTMLParagraphElementClass) Alloc() DOMHTMLParagraphElement {
	rv := objc.Send[DOMHTMLParagraphElement](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Instance Properties
//
//   - [DOMHTMLParagraphElement.Align]
//   - [DOMHTMLParagraphElement.SetAlign]
//
// See: https://developer.apple.com/documentation/WebKit/DOMHTMLParagraphElement
type DOMHTMLParagraphElement struct {
	DOMHTMLElement
}

// DOMHTMLParagraphElementFromID constructs a [DOMHTMLParagraphElement] from an objc.ID.
func DOMHTMLParagraphElementFromID(id objc.ID) DOMHTMLParagraphElement {
	return DOMHTMLParagraphElement{DOMHTMLElement: DOMHTMLElementFromID(id)}
}

// NOTE: DOMHTMLParagraphElement adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [DOMHTMLParagraphElement] class.
//
// # Instance Properties
//
//   - [IDOMHTMLParagraphElement.Align]
//   - [IDOMHTMLParagraphElement.SetAlign]
//
// See: https://developer.apple.com/documentation/WebKit/DOMHTMLParagraphElement
type IDOMHTMLParagraphElement interface {
	IDOMHTMLElement

	// Topic: Instance Properties

	Align() string
	SetAlign(value string)
}

// Init initializes the instance.
func (d DOMHTMLParagraphElement) Init() DOMHTMLParagraphElement {
	rv := objc.Send[DOMHTMLParagraphElement](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DOMHTMLParagraphElement) Autorelease() DOMHTMLParagraphElement {
	rv := objc.Send[DOMHTMLParagraphElement](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDOMHTMLParagraphElement creates a new DOMHTMLParagraphElement instance.
func NewDOMHTMLParagraphElement() DOMHTMLParagraphElement {
	class := getDOMHTMLParagraphElementClass()
	rv := objc.Send[DOMHTMLParagraphElement](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLParagraphElement/align
func (d DOMHTMLParagraphElement) Align() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("align"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLParagraphElement) SetAlign(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setAlign:"), objc.String(value))
}
