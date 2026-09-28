// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
)

// The class instance for the [DOMHTMLHRElement] class.
var (
	_DOMHTMLHRElementClass     DOMHTMLHRElementClass
	_DOMHTMLHRElementClassOnce sync.Once
)

func getDOMHTMLHRElementClass() DOMHTMLHRElementClass {
	_DOMHTMLHRElementClassOnce.Do(func() {
		_DOMHTMLHRElementClass = DOMHTMLHRElementClass{class: objc.GetClass("DOMHTMLHRElement")}
	})
	return _DOMHTMLHRElementClass
}

// GetDOMHTMLHRElementClass returns the class object for DOMHTMLHRElement.
func GetDOMHTMLHRElementClass() DOMHTMLHRElementClass {
	return getDOMHTMLHRElementClass()
}

type DOMHTMLHRElementClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DOMHTMLHRElementClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DOMHTMLHRElementClass) Alloc() DOMHTMLHRElement {
	rv := objc.Send[DOMHTMLHRElement](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Instance Properties
//
//   - [DOMHTMLHRElement.Align]
//   - [DOMHTMLHRElement.SetAlign]
//   - [DOMHTMLHRElement.NoShade]
//   - [DOMHTMLHRElement.SetNoShade]
//   - [DOMHTMLHRElement.Size]
//   - [DOMHTMLHRElement.SetSize]
//   - [DOMHTMLHRElement.Width]
//   - [DOMHTMLHRElement.SetWidth]
//
// See: https://developer.apple.com/documentation/WebKit/DOMHTMLHRElement
type DOMHTMLHRElement struct {
	DOMHTMLElement
}

// DOMHTMLHRElementFromID constructs a [DOMHTMLHRElement] from an objc.ID.
func DOMHTMLHRElementFromID(id objc.ID) DOMHTMLHRElement {
	return DOMHTMLHRElement{DOMHTMLElement: DOMHTMLElementFromID(id)}
}

// NOTE: DOMHTMLHRElement adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [DOMHTMLHRElement] class.
//
// # Instance Properties
//
//   - [IDOMHTMLHRElement.Align]
//   - [IDOMHTMLHRElement.SetAlign]
//   - [IDOMHTMLHRElement.NoShade]
//   - [IDOMHTMLHRElement.SetNoShade]
//   - [IDOMHTMLHRElement.Size]
//   - [IDOMHTMLHRElement.SetSize]
//   - [IDOMHTMLHRElement.Width]
//   - [IDOMHTMLHRElement.SetWidth]
//
// See: https://developer.apple.com/documentation/WebKit/DOMHTMLHRElement
type IDOMHTMLHRElement interface {
	IDOMHTMLElement

	// Topic: Instance Properties

	Align() string
	SetAlign(value string)
	NoShade() bool
	SetNoShade(value bool)
	Size() string
	SetSize(value string)
	Width() string
	SetWidth(value string)
}

// Init initializes the instance.
func (d DOMHTMLHRElement) Init() DOMHTMLHRElement {
	rv := objc.Send[DOMHTMLHRElement](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DOMHTMLHRElement) Autorelease() DOMHTMLHRElement {
	rv := objc.Send[DOMHTMLHRElement](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDOMHTMLHRElement creates a new DOMHTMLHRElement instance.
func NewDOMHTMLHRElement() DOMHTMLHRElement {
	class := getDOMHTMLHRElementClass()
	rv := objc.Send[DOMHTMLHRElement](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLHRElement/align
func (d DOMHTMLHRElement) Align() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("align"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLHRElement) SetAlign(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setAlign:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLHRElement/noShade
func (d DOMHTMLHRElement) NoShade() bool {
	rv := objc.Send[bool](d.ID, objc.Sel("noShade"))
	return rv
}
func (d DOMHTMLHRElement) SetNoShade(value bool) {
	objc.Send[struct{}](d.ID, objc.Sel("setNoShade:"), value)
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLHRElement/size
func (d DOMHTMLHRElement) Size() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("size"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLHRElement) SetSize(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setSize:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLHRElement/width
func (d DOMHTMLHRElement) Width() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("width"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLHRElement) SetWidth(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setWidth:"), objc.String(value))
}
