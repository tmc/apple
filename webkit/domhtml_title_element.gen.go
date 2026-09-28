// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
)

// The class instance for the [DOMHTMLTitleElement] class.
var (
	_DOMHTMLTitleElementClass     DOMHTMLTitleElementClass
	_DOMHTMLTitleElementClassOnce sync.Once
)

func getDOMHTMLTitleElementClass() DOMHTMLTitleElementClass {
	_DOMHTMLTitleElementClassOnce.Do(func() {
		_DOMHTMLTitleElementClass = DOMHTMLTitleElementClass{class: objc.GetClass("DOMHTMLTitleElement")}
	})
	return _DOMHTMLTitleElementClass
}

// GetDOMHTMLTitleElementClass returns the class object for DOMHTMLTitleElement.
func GetDOMHTMLTitleElementClass() DOMHTMLTitleElementClass {
	return getDOMHTMLTitleElementClass()
}

type DOMHTMLTitleElementClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DOMHTMLTitleElementClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DOMHTMLTitleElementClass) Alloc() DOMHTMLTitleElement {
	rv := objc.Send[DOMHTMLTitleElement](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Instance Properties
//
//   - [DOMHTMLTitleElement.Text]
//   - [DOMHTMLTitleElement.SetText]
//
// See: https://developer.apple.com/documentation/WebKit/DOMHTMLTitleElement
type DOMHTMLTitleElement struct {
	DOMHTMLElement
}

// DOMHTMLTitleElementFromID constructs a [DOMHTMLTitleElement] from an objc.ID.
func DOMHTMLTitleElementFromID(id objc.ID) DOMHTMLTitleElement {
	return DOMHTMLTitleElement{DOMHTMLElement: DOMHTMLElementFromID(id)}
}

// NOTE: DOMHTMLTitleElement adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [DOMHTMLTitleElement] class.
//
// # Instance Properties
//
//   - [IDOMHTMLTitleElement.Text]
//   - [IDOMHTMLTitleElement.SetText]
//
// See: https://developer.apple.com/documentation/WebKit/DOMHTMLTitleElement
type IDOMHTMLTitleElement interface {
	IDOMHTMLElement

	// Topic: Instance Properties

	Text() string
	SetText(value string)
}

// Init initializes the instance.
func (d DOMHTMLTitleElement) Init() DOMHTMLTitleElement {
	rv := objc.Send[DOMHTMLTitleElement](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DOMHTMLTitleElement) Autorelease() DOMHTMLTitleElement {
	rv := objc.Send[DOMHTMLTitleElement](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDOMHTMLTitleElement creates a new DOMHTMLTitleElement instance.
func NewDOMHTMLTitleElement() DOMHTMLTitleElement {
	class := getDOMHTMLTitleElementClass()
	rv := objc.Send[DOMHTMLTitleElement](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLTitleElement/text
func (d DOMHTMLTitleElement) Text() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("text"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLTitleElement) SetText(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setText:"), objc.String(value))
}
