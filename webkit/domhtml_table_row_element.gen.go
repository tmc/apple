// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
)

// The class instance for the [DOMHTMLTableRowElement] class.
var (
	_DOMHTMLTableRowElementClass     DOMHTMLTableRowElementClass
	_DOMHTMLTableRowElementClassOnce sync.Once
)

func getDOMHTMLTableRowElementClass() DOMHTMLTableRowElementClass {
	_DOMHTMLTableRowElementClassOnce.Do(func() {
		_DOMHTMLTableRowElementClass = DOMHTMLTableRowElementClass{class: objc.GetClass("DOMHTMLTableRowElement")}
	})
	return _DOMHTMLTableRowElementClass
}

// GetDOMHTMLTableRowElementClass returns the class object for DOMHTMLTableRowElement.
func GetDOMHTMLTableRowElementClass() DOMHTMLTableRowElementClass {
	return getDOMHTMLTableRowElementClass()
}

type DOMHTMLTableRowElementClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DOMHTMLTableRowElementClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DOMHTMLTableRowElementClass) Alloc() DOMHTMLTableRowElement {
	rv := objc.Send[DOMHTMLTableRowElement](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Instance Properties
//
//   - [DOMHTMLTableRowElement.Align]
//   - [DOMHTMLTableRowElement.SetAlign]
//   - [DOMHTMLTableRowElement.BgColor]
//   - [DOMHTMLTableRowElement.SetBgColor]
//   - [DOMHTMLTableRowElement.Cells]
//   - [DOMHTMLTableRowElement.Ch]
//   - [DOMHTMLTableRowElement.SetCh]
//   - [DOMHTMLTableRowElement.ChOff]
//   - [DOMHTMLTableRowElement.SetChOff]
//   - [DOMHTMLTableRowElement.RowIndex]
//   - [DOMHTMLTableRowElement.SectionRowIndex]
//   - [DOMHTMLTableRowElement.VAlign]
//   - [DOMHTMLTableRowElement.SetVAlign]
//
// See: https://developer.apple.com/documentation/WebKit/DOMHTMLTableRowElement
type DOMHTMLTableRowElement struct {
	DOMHTMLElement
}

// DOMHTMLTableRowElementFromID constructs a [DOMHTMLTableRowElement] from an objc.ID.
func DOMHTMLTableRowElementFromID(id objc.ID) DOMHTMLTableRowElement {
	return DOMHTMLTableRowElement{DOMHTMLElement: DOMHTMLElementFromID(id)}
}

// NOTE: DOMHTMLTableRowElement adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [DOMHTMLTableRowElement] class.
//
// # Instance Properties
//
//   - [IDOMHTMLTableRowElement.Align]
//   - [IDOMHTMLTableRowElement.SetAlign]
//   - [IDOMHTMLTableRowElement.BgColor]
//   - [IDOMHTMLTableRowElement.SetBgColor]
//   - [IDOMHTMLTableRowElement.Cells]
//   - [IDOMHTMLTableRowElement.Ch]
//   - [IDOMHTMLTableRowElement.SetCh]
//   - [IDOMHTMLTableRowElement.ChOff]
//   - [IDOMHTMLTableRowElement.SetChOff]
//   - [IDOMHTMLTableRowElement.RowIndex]
//   - [IDOMHTMLTableRowElement.SectionRowIndex]
//   - [IDOMHTMLTableRowElement.VAlign]
//   - [IDOMHTMLTableRowElement.SetVAlign]
//
// See: https://developer.apple.com/documentation/WebKit/DOMHTMLTableRowElement
type IDOMHTMLTableRowElement interface {
	IDOMHTMLElement

	// Topic: Instance Properties

	Align() string
	SetAlign(value string)
	BgColor() string
	SetBgColor(value string)
	Cells() IDOMHTMLCollection
	Ch() string
	SetCh(value string)
	ChOff() string
	SetChOff(value string)
	RowIndex() int32
	SectionRowIndex() int32
	VAlign() string
	SetVAlign(value string)
}

// Init initializes the instance.
func (d DOMHTMLTableRowElement) Init() DOMHTMLTableRowElement {
	rv := objc.Send[DOMHTMLTableRowElement](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DOMHTMLTableRowElement) Autorelease() DOMHTMLTableRowElement {
	rv := objc.Send[DOMHTMLTableRowElement](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDOMHTMLTableRowElement creates a new DOMHTMLTableRowElement instance.
func NewDOMHTMLTableRowElement() DOMHTMLTableRowElement {
	class := getDOMHTMLTableRowElementClass()
	rv := objc.Send[DOMHTMLTableRowElement](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLTableRowElement/align
func (d DOMHTMLTableRowElement) Align() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("align"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLTableRowElement) SetAlign(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setAlign:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLTableRowElement/bgColor
func (d DOMHTMLTableRowElement) BgColor() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("bgColor"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLTableRowElement) SetBgColor(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setBgColor:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLTableRowElement/cells
func (d DOMHTMLTableRowElement) Cells() IDOMHTMLCollection {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("cells"))
	return DOMHTMLCollectionFromID(objc.ID(rv))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLTableRowElement/ch
func (d DOMHTMLTableRowElement) Ch() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("ch"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLTableRowElement) SetCh(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setCh:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLTableRowElement/chOff
func (d DOMHTMLTableRowElement) ChOff() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("chOff"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLTableRowElement) SetChOff(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setChOff:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLTableRowElement/rowIndex
func (d DOMHTMLTableRowElement) RowIndex() int32 {
	rv := objc.Send[int32](d.ID, objc.Sel("rowIndex"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLTableRowElement/sectionRowIndex
func (d DOMHTMLTableRowElement) SectionRowIndex() int32 {
	rv := objc.Send[int32](d.ID, objc.Sel("sectionRowIndex"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLTableRowElement/vAlign
func (d DOMHTMLTableRowElement) VAlign() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("vAlign"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLTableRowElement) SetVAlign(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setVAlign:"), objc.String(value))
}
