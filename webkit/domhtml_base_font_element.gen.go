// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
)

// The class instance for the [DOMHTMLBaseFontElement] class.
var (
	_DOMHTMLBaseFontElementClass     DOMHTMLBaseFontElementClass
	_DOMHTMLBaseFontElementClassOnce sync.Once
)

func getDOMHTMLBaseFontElementClass() DOMHTMLBaseFontElementClass {
	_DOMHTMLBaseFontElementClassOnce.Do(func() {
		_DOMHTMLBaseFontElementClass = DOMHTMLBaseFontElementClass{class: objc.GetClass("DOMHTMLBaseFontElement")}
	})
	return _DOMHTMLBaseFontElementClass
}

// GetDOMHTMLBaseFontElementClass returns the class object for DOMHTMLBaseFontElement.
func GetDOMHTMLBaseFontElementClass() DOMHTMLBaseFontElementClass {
	return getDOMHTMLBaseFontElementClass()
}

type DOMHTMLBaseFontElementClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DOMHTMLBaseFontElementClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DOMHTMLBaseFontElementClass) Alloc() DOMHTMLBaseFontElement {
	rv := objc.Send[DOMHTMLBaseFontElement](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Instance Properties
//
//   - [DOMHTMLBaseFontElement.Color]
//   - [DOMHTMLBaseFontElement.SetColor]
//   - [DOMHTMLBaseFontElement.Face]
//   - [DOMHTMLBaseFontElement.SetFace]
//   - [DOMHTMLBaseFontElement.Size]
//   - [DOMHTMLBaseFontElement.SetSize]
//
// See: https://developer.apple.com/documentation/WebKit/DOMHTMLBaseFontElement
type DOMHTMLBaseFontElement struct {
	DOMHTMLElement
}

// DOMHTMLBaseFontElementFromID constructs a [DOMHTMLBaseFontElement] from an objc.ID.
func DOMHTMLBaseFontElementFromID(id objc.ID) DOMHTMLBaseFontElement {
	return DOMHTMLBaseFontElement{DOMHTMLElement: DOMHTMLElementFromID(id)}
}

// NOTE: DOMHTMLBaseFontElement adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [DOMHTMLBaseFontElement] class.
//
// # Instance Properties
//
//   - [IDOMHTMLBaseFontElement.Color]
//   - [IDOMHTMLBaseFontElement.SetColor]
//   - [IDOMHTMLBaseFontElement.Face]
//   - [IDOMHTMLBaseFontElement.SetFace]
//   - [IDOMHTMLBaseFontElement.Size]
//   - [IDOMHTMLBaseFontElement.SetSize]
//
// See: https://developer.apple.com/documentation/WebKit/DOMHTMLBaseFontElement
type IDOMHTMLBaseFontElement interface {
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
func (d DOMHTMLBaseFontElement) Init() DOMHTMLBaseFontElement {
	rv := objc.Send[DOMHTMLBaseFontElement](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DOMHTMLBaseFontElement) Autorelease() DOMHTMLBaseFontElement {
	rv := objc.Send[DOMHTMLBaseFontElement](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDOMHTMLBaseFontElement creates a new DOMHTMLBaseFontElement instance.
func NewDOMHTMLBaseFontElement() DOMHTMLBaseFontElement {
	class := getDOMHTMLBaseFontElementClass()
	rv := objc.Send[DOMHTMLBaseFontElement](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLBaseFontElement/color
func (d DOMHTMLBaseFontElement) Color() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("color"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLBaseFontElement) SetColor(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setColor:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLBaseFontElement/face
func (d DOMHTMLBaseFontElement) Face() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("face"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLBaseFontElement) SetFace(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setFace:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLBaseFontElement/size
func (d DOMHTMLBaseFontElement) Size() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("size"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLBaseFontElement) SetSize(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setSize:"), objc.String(value))
}
