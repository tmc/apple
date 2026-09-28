// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
)

// The class instance for the [DOMHTMLFontElement] class.
var (
	_DOMHTMLFontElementClass     DOMHTMLFontElementClass
	_DOMHTMLFontElementClassOnce sync.Once
)

func getDOMHTMLFontElementClass() DOMHTMLFontElementClass {
	_DOMHTMLFontElementClassOnce.Do(func() {
		_DOMHTMLFontElementClass = DOMHTMLFontElementClass{class: objc.GetClass("DOMHTMLFontElement")}
	})
	return _DOMHTMLFontElementClass
}

// GetDOMHTMLFontElementClass returns the class object for DOMHTMLFontElement.
func GetDOMHTMLFontElementClass() DOMHTMLFontElementClass {
	return getDOMHTMLFontElementClass()
}

type DOMHTMLFontElementClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DOMHTMLFontElementClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DOMHTMLFontElementClass) Alloc() DOMHTMLFontElement {
	rv := objc.Send[DOMHTMLFontElement](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Instance Properties
//
//   - [DOMHTMLFontElement.Color]
//   - [DOMHTMLFontElement.SetColor]
//   - [DOMHTMLFontElement.Face]
//   - [DOMHTMLFontElement.SetFace]
//   - [DOMHTMLFontElement.Size]
//   - [DOMHTMLFontElement.SetSize]
//
// See: https://developer.apple.com/documentation/WebKit/DOMHTMLFontElement
type DOMHTMLFontElement struct {
	DOMHTMLElement
}

// DOMHTMLFontElementFromID constructs a [DOMHTMLFontElement] from an objc.ID.
func DOMHTMLFontElementFromID(id objc.ID) DOMHTMLFontElement {
	return DOMHTMLFontElement{DOMHTMLElement: DOMHTMLElementFromID(id)}
}

// NOTE: DOMHTMLFontElement adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [DOMHTMLFontElement] class.
//
// # Instance Properties
//
//   - [IDOMHTMLFontElement.Color]
//   - [IDOMHTMLFontElement.SetColor]
//   - [IDOMHTMLFontElement.Face]
//   - [IDOMHTMLFontElement.SetFace]
//   - [IDOMHTMLFontElement.Size]
//   - [IDOMHTMLFontElement.SetSize]
//
// See: https://developer.apple.com/documentation/WebKit/DOMHTMLFontElement
type IDOMHTMLFontElement interface {
	IDOMHTMLElement

	// Topic: Instance Properties

	Color() string
	SetColor(value string)
	Face() string
	SetFace(value string)
	Size() string
	SetSize(value string)
}

// Init initializes the instance.
func (d DOMHTMLFontElement) Init() DOMHTMLFontElement {
	rv := objc.Send[DOMHTMLFontElement](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DOMHTMLFontElement) Autorelease() DOMHTMLFontElement {
	rv := objc.Send[DOMHTMLFontElement](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDOMHTMLFontElement creates a new DOMHTMLFontElement instance.
func NewDOMHTMLFontElement() DOMHTMLFontElement {
	class := getDOMHTMLFontElementClass()
	rv := objc.Send[DOMHTMLFontElement](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLFontElement/color
func (d DOMHTMLFontElement) Color() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("color"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLFontElement) SetColor(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setColor:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLFontElement/face
func (d DOMHTMLFontElement) Face() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("face"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLFontElement) SetFace(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setFace:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLFontElement/size
func (d DOMHTMLFontElement) Size() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("size"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLFontElement) SetSize(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setSize:"), objc.String(value))
}
