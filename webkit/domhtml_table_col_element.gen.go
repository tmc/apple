// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
)

// The class instance for the [DOMHTMLTableColElement] class.
var (
	_DOMHTMLTableColElementClass     DOMHTMLTableColElementClass
	_DOMHTMLTableColElementClassOnce sync.Once
)

func getDOMHTMLTableColElementClass() DOMHTMLTableColElementClass {
	_DOMHTMLTableColElementClassOnce.Do(func() {
		_DOMHTMLTableColElementClass = DOMHTMLTableColElementClass{class: objc.GetClass("DOMHTMLTableColElement")}
	})
	return _DOMHTMLTableColElementClass
}

// GetDOMHTMLTableColElementClass returns the class object for DOMHTMLTableColElement.
func GetDOMHTMLTableColElementClass() DOMHTMLTableColElementClass {
	return getDOMHTMLTableColElementClass()
}

type DOMHTMLTableColElementClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DOMHTMLTableColElementClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DOMHTMLTableColElementClass) Alloc() DOMHTMLTableColElement {
	rv := objc.Send[DOMHTMLTableColElement](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Instance Properties
//
//   - [DOMHTMLTableColElement.Align]
//   - [DOMHTMLTableColElement.SetAlign]
//   - [DOMHTMLTableColElement.Ch]
//   - [DOMHTMLTableColElement.SetCh]
//   - [DOMHTMLTableColElement.ChOff]
//   - [DOMHTMLTableColElement.SetChOff]
//   - [DOMHTMLTableColElement.Span]
//   - [DOMHTMLTableColElement.SetSpan]
//   - [DOMHTMLTableColElement.VAlign]
//   - [DOMHTMLTableColElement.SetVAlign]
//   - [DOMHTMLTableColElement.Width]
//   - [DOMHTMLTableColElement.SetWidth]
//
// See: https://developer.apple.com/documentation/WebKit/DOMHTMLTableColElement
type DOMHTMLTableColElement struct {
	DOMHTMLElement
}

// DOMHTMLTableColElementFromID constructs a [DOMHTMLTableColElement] from an objc.ID.
func DOMHTMLTableColElementFromID(id objc.ID) DOMHTMLTableColElement {
	return DOMHTMLTableColElement{DOMHTMLElement: DOMHTMLElementFromID(id)}
}

// NOTE: DOMHTMLTableColElement adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [DOMHTMLTableColElement] class.
//
// # Instance Properties
//
//   - [IDOMHTMLTableColElement.Align]
//   - [IDOMHTMLTableColElement.SetAlign]
//   - [IDOMHTMLTableColElement.Ch]
//   - [IDOMHTMLTableColElement.SetCh]
//   - [IDOMHTMLTableColElement.ChOff]
//   - [IDOMHTMLTableColElement.SetChOff]
//   - [IDOMHTMLTableColElement.Span]
//   - [IDOMHTMLTableColElement.SetSpan]
//   - [IDOMHTMLTableColElement.VAlign]
//   - [IDOMHTMLTableColElement.SetVAlign]
//   - [IDOMHTMLTableColElement.Width]
//   - [IDOMHTMLTableColElement.SetWidth]
//
// See: https://developer.apple.com/documentation/WebKit/DOMHTMLTableColElement
type IDOMHTMLTableColElement interface {
	IDOMHTMLElement

	// Topic: Instance Properties

	Align() string
	SetAlign(value string)
	Ch() string
	SetCh(value string)
	ChOff() string
	SetChOff(value string)
	Span() int32
	SetSpan(value int32)
	VAlign() string
	SetVAlign(value string)
	Width() string
	SetWidth(value string)
}

// Init initializes the instance.
func (d DOMHTMLTableColElement) Init() DOMHTMLTableColElement {
	rv := objc.Send[DOMHTMLTableColElement](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DOMHTMLTableColElement) Autorelease() DOMHTMLTableColElement {
	rv := objc.Send[DOMHTMLTableColElement](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDOMHTMLTableColElement creates a new DOMHTMLTableColElement instance.
func NewDOMHTMLTableColElement() DOMHTMLTableColElement {
	class := getDOMHTMLTableColElementClass()
	rv := objc.Send[DOMHTMLTableColElement](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLTableColElement/align
func (d DOMHTMLTableColElement) Align() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("align"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLTableColElement) SetAlign(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setAlign:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLTableColElement/ch
func (d DOMHTMLTableColElement) Ch() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("ch"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLTableColElement) SetCh(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setCh:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLTableColElement/chOff
func (d DOMHTMLTableColElement) ChOff() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("chOff"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLTableColElement) SetChOff(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setChOff:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLTableColElement/span
func (d DOMHTMLTableColElement) Span() int32 {
	rv := objc.Send[int32](d.ID, objc.Sel("span"))
	return rv
}
func (d DOMHTMLTableColElement) SetSpan(value int32) {
	objc.Send[struct{}](d.ID, objc.Sel("setSpan:"), value)
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLTableColElement/vAlign
func (d DOMHTMLTableColElement) VAlign() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("vAlign"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLTableColElement) SetVAlign(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setVAlign:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLTableColElement/width
func (d DOMHTMLTableColElement) Width() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("width"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLTableColElement) SetWidth(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setWidth:"), objc.String(value))
}
