// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
)

// The class instance for the [DOMHTMLTableSectionElement] class.
var (
	_DOMHTMLTableSectionElementClass     DOMHTMLTableSectionElementClass
	_DOMHTMLTableSectionElementClassOnce sync.Once
)

func getDOMHTMLTableSectionElementClass() DOMHTMLTableSectionElementClass {
	_DOMHTMLTableSectionElementClassOnce.Do(func() {
		_DOMHTMLTableSectionElementClass = DOMHTMLTableSectionElementClass{class: objc.GetClass("DOMHTMLTableSectionElement")}
	})
	return _DOMHTMLTableSectionElementClass
}

// GetDOMHTMLTableSectionElementClass returns the class object for DOMHTMLTableSectionElement.
func GetDOMHTMLTableSectionElementClass() DOMHTMLTableSectionElementClass {
	return getDOMHTMLTableSectionElementClass()
}

type DOMHTMLTableSectionElementClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DOMHTMLTableSectionElementClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DOMHTMLTableSectionElementClass) Alloc() DOMHTMLTableSectionElement {
	rv := objc.Send[DOMHTMLTableSectionElement](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Instance Properties
//
//   - [DOMHTMLTableSectionElement.Align]
//   - [DOMHTMLTableSectionElement.SetAlign]
//   - [DOMHTMLTableSectionElement.Ch]
//   - [DOMHTMLTableSectionElement.SetCh]
//   - [DOMHTMLTableSectionElement.ChOff]
//   - [DOMHTMLTableSectionElement.SetChOff]
//   - [DOMHTMLTableSectionElement.Rows]
//   - [DOMHTMLTableSectionElement.VAlign]
//   - [DOMHTMLTableSectionElement.SetVAlign]
//
// See: https://developer.apple.com/documentation/WebKit/DOMHTMLTableSectionElement
type DOMHTMLTableSectionElement struct {
	DOMHTMLElement
}

// DOMHTMLTableSectionElementFromID constructs a [DOMHTMLTableSectionElement] from an objc.ID.
func DOMHTMLTableSectionElementFromID(id objc.ID) DOMHTMLTableSectionElement {
	return DOMHTMLTableSectionElement{DOMHTMLElement: DOMHTMLElementFromID(id)}
}

// NOTE: DOMHTMLTableSectionElement adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [DOMHTMLTableSectionElement] class.
//
// # Instance Properties
//
//   - [IDOMHTMLTableSectionElement.Align]
//   - [IDOMHTMLTableSectionElement.SetAlign]
//   - [IDOMHTMLTableSectionElement.Ch]
//   - [IDOMHTMLTableSectionElement.SetCh]
//   - [IDOMHTMLTableSectionElement.ChOff]
//   - [IDOMHTMLTableSectionElement.SetChOff]
//   - [IDOMHTMLTableSectionElement.Rows]
//   - [IDOMHTMLTableSectionElement.VAlign]
//   - [IDOMHTMLTableSectionElement.SetVAlign]
//
// See: https://developer.apple.com/documentation/WebKit/DOMHTMLTableSectionElement
type IDOMHTMLTableSectionElement interface {
	IDOMHTMLElement

	// Topic: Instance Properties

	Align() string
	SetAlign(value string)
	Ch() string
	SetCh(value string)
	ChOff() string
	SetChOff(value string)
	Rows() IDOMHTMLCollection
	VAlign() string
	SetVAlign(value string)
}

// Init initializes the instance.
func (d DOMHTMLTableSectionElement) Init() DOMHTMLTableSectionElement {
	rv := objc.Send[DOMHTMLTableSectionElement](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DOMHTMLTableSectionElement) Autorelease() DOMHTMLTableSectionElement {
	rv := objc.Send[DOMHTMLTableSectionElement](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDOMHTMLTableSectionElement creates a new DOMHTMLTableSectionElement instance.
func NewDOMHTMLTableSectionElement() DOMHTMLTableSectionElement {
	class := getDOMHTMLTableSectionElementClass()
	rv := objc.Send[DOMHTMLTableSectionElement](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLTableSectionElement/align
func (d DOMHTMLTableSectionElement) Align() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("align"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLTableSectionElement) SetAlign(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setAlign:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLTableSectionElement/ch
func (d DOMHTMLTableSectionElement) Ch() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("ch"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLTableSectionElement) SetCh(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setCh:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLTableSectionElement/chOff
func (d DOMHTMLTableSectionElement) ChOff() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("chOff"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLTableSectionElement) SetChOff(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setChOff:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLTableSectionElement/rows
func (d DOMHTMLTableSectionElement) Rows() IDOMHTMLCollection {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("rows"))
	return DOMHTMLCollectionFromID(objc.ID(rv))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLTableSectionElement/vAlign
func (d DOMHTMLTableSectionElement) VAlign() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("vAlign"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLTableSectionElement) SetVAlign(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setVAlign:"), objc.String(value))
}
