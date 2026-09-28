// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
)

// The class instance for the [DOMHTMLBodyElement] class.
var (
	_DOMHTMLBodyElementClass     DOMHTMLBodyElementClass
	_DOMHTMLBodyElementClassOnce sync.Once
)

func getDOMHTMLBodyElementClass() DOMHTMLBodyElementClass {
	_DOMHTMLBodyElementClassOnce.Do(func() {
		_DOMHTMLBodyElementClass = DOMHTMLBodyElementClass{class: objc.GetClass("DOMHTMLBodyElement")}
	})
	return _DOMHTMLBodyElementClass
}

// GetDOMHTMLBodyElementClass returns the class object for DOMHTMLBodyElement.
func GetDOMHTMLBodyElementClass() DOMHTMLBodyElementClass {
	return getDOMHTMLBodyElementClass()
}

type DOMHTMLBodyElementClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DOMHTMLBodyElementClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DOMHTMLBodyElementClass) Alloc() DOMHTMLBodyElement {
	rv := objc.Send[DOMHTMLBodyElement](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Instance Properties
//
//   - [DOMHTMLBodyElement.ALink]
//   - [DOMHTMLBodyElement.SetALink]
//   - [DOMHTMLBodyElement.Background]
//   - [DOMHTMLBodyElement.SetBackground]
//   - [DOMHTMLBodyElement.BgColor]
//   - [DOMHTMLBodyElement.SetBgColor]
//   - [DOMHTMLBodyElement.Link]
//   - [DOMHTMLBodyElement.SetLink]
//   - [DOMHTMLBodyElement.Text]
//   - [DOMHTMLBodyElement.SetText]
//   - [DOMHTMLBodyElement.VLink]
//   - [DOMHTMLBodyElement.SetVLink]
//
// See: https://developer.apple.com/documentation/WebKit/DOMHTMLBodyElement
type DOMHTMLBodyElement struct {
	DOMHTMLElement
}

// DOMHTMLBodyElementFromID constructs a [DOMHTMLBodyElement] from an objc.ID.
func DOMHTMLBodyElementFromID(id objc.ID) DOMHTMLBodyElement {
	return DOMHTMLBodyElement{DOMHTMLElement: DOMHTMLElementFromID(id)}
}

// NOTE: DOMHTMLBodyElement adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [DOMHTMLBodyElement] class.
//
// # Instance Properties
//
//   - [IDOMHTMLBodyElement.ALink]
//   - [IDOMHTMLBodyElement.SetALink]
//   - [IDOMHTMLBodyElement.Background]
//   - [IDOMHTMLBodyElement.SetBackground]
//   - [IDOMHTMLBodyElement.BgColor]
//   - [IDOMHTMLBodyElement.SetBgColor]
//   - [IDOMHTMLBodyElement.Link]
//   - [IDOMHTMLBodyElement.SetLink]
//   - [IDOMHTMLBodyElement.Text]
//   - [IDOMHTMLBodyElement.SetText]
//   - [IDOMHTMLBodyElement.VLink]
//   - [IDOMHTMLBodyElement.SetVLink]
//
// See: https://developer.apple.com/documentation/WebKit/DOMHTMLBodyElement
type IDOMHTMLBodyElement interface {
	IDOMHTMLElement

	// Topic: Instance Properties

	ALink() string
	SetALink(value string)
	Background() string
	SetBackground(value string)
	BgColor() string
	SetBgColor(value string)
	Link() string
	SetLink(value string)
	Text() string
	SetText(value string)
	VLink() string
	SetVLink(value string)
}

// Init initializes the instance.
func (d DOMHTMLBodyElement) Init() DOMHTMLBodyElement {
	rv := objc.Send[DOMHTMLBodyElement](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DOMHTMLBodyElement) Autorelease() DOMHTMLBodyElement {
	rv := objc.Send[DOMHTMLBodyElement](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDOMHTMLBodyElement creates a new DOMHTMLBodyElement instance.
func NewDOMHTMLBodyElement() DOMHTMLBodyElement {
	class := getDOMHTMLBodyElementClass()
	rv := objc.Send[DOMHTMLBodyElement](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLBodyElement/aLink
func (d DOMHTMLBodyElement) ALink() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("aLink"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLBodyElement) SetALink(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setALink:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLBodyElement/background
func (d DOMHTMLBodyElement) Background() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("background"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLBodyElement) SetBackground(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setBackground:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLBodyElement/bgColor
func (d DOMHTMLBodyElement) BgColor() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("bgColor"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLBodyElement) SetBgColor(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setBgColor:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLBodyElement/link
func (d DOMHTMLBodyElement) Link() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("link"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLBodyElement) SetLink(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setLink:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLBodyElement/text
func (d DOMHTMLBodyElement) Text() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("text"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLBodyElement) SetText(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setText:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLBodyElement/vLink
func (d DOMHTMLBodyElement) VLink() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("vLink"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLBodyElement) SetVLink(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setVLink:"), objc.String(value))
}
