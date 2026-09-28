// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
)

// The class instance for the [DOMHTMLTableCellElement] class.
var (
	_DOMHTMLTableCellElementClass     DOMHTMLTableCellElementClass
	_DOMHTMLTableCellElementClassOnce sync.Once
)

func getDOMHTMLTableCellElementClass() DOMHTMLTableCellElementClass {
	_DOMHTMLTableCellElementClassOnce.Do(func() {
		_DOMHTMLTableCellElementClass = DOMHTMLTableCellElementClass{class: objc.GetClass("DOMHTMLTableCellElement")}
	})
	return _DOMHTMLTableCellElementClass
}

// GetDOMHTMLTableCellElementClass returns the class object for DOMHTMLTableCellElement.
func GetDOMHTMLTableCellElementClass() DOMHTMLTableCellElementClass {
	return getDOMHTMLTableCellElementClass()
}

type DOMHTMLTableCellElementClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DOMHTMLTableCellElementClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DOMHTMLTableCellElementClass) Alloc() DOMHTMLTableCellElement {
	rv := objc.Send[DOMHTMLTableCellElement](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Instance Properties
//
//   - [DOMHTMLTableCellElement.Abbr]
//   - [DOMHTMLTableCellElement.SetAbbr]
//   - [DOMHTMLTableCellElement.Align]
//   - [DOMHTMLTableCellElement.SetAlign]
//   - [DOMHTMLTableCellElement.Axis]
//   - [DOMHTMLTableCellElement.SetAxis]
//   - [DOMHTMLTableCellElement.BgColor]
//   - [DOMHTMLTableCellElement.SetBgColor]
//   - [DOMHTMLTableCellElement.CellIndex]
//   - [DOMHTMLTableCellElement.Ch]
//   - [DOMHTMLTableCellElement.SetCh]
//   - [DOMHTMLTableCellElement.ChOff]
//   - [DOMHTMLTableCellElement.SetChOff]
//   - [DOMHTMLTableCellElement.ColSpan]
//   - [DOMHTMLTableCellElement.SetColSpan]
//   - [DOMHTMLTableCellElement.Headers]
//   - [DOMHTMLTableCellElement.SetHeaders]
//   - [DOMHTMLTableCellElement.Height]
//   - [DOMHTMLTableCellElement.SetHeight]
//   - [DOMHTMLTableCellElement.NoWrap]
//   - [DOMHTMLTableCellElement.SetNoWrap]
//   - [DOMHTMLTableCellElement.RowSpan]
//   - [DOMHTMLTableCellElement.SetRowSpan]
//   - [DOMHTMLTableCellElement.Scope]
//   - [DOMHTMLTableCellElement.SetScope]
//   - [DOMHTMLTableCellElement.VAlign]
//   - [DOMHTMLTableCellElement.SetVAlign]
//   - [DOMHTMLTableCellElement.Width]
//   - [DOMHTMLTableCellElement.SetWidth]
//
// See: https://developer.apple.com/documentation/WebKit/DOMHTMLTableCellElement
type DOMHTMLTableCellElement struct {
	DOMHTMLElement
}

// DOMHTMLTableCellElementFromID constructs a [DOMHTMLTableCellElement] from an objc.ID.
func DOMHTMLTableCellElementFromID(id objc.ID) DOMHTMLTableCellElement {
	return DOMHTMLTableCellElement{DOMHTMLElement: DOMHTMLElementFromID(id)}
}

// NOTE: DOMHTMLTableCellElement adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [DOMHTMLTableCellElement] class.
//
// # Instance Properties
//
//   - [IDOMHTMLTableCellElement.Abbr]
//   - [IDOMHTMLTableCellElement.SetAbbr]
//   - [IDOMHTMLTableCellElement.Align]
//   - [IDOMHTMLTableCellElement.SetAlign]
//   - [IDOMHTMLTableCellElement.Axis]
//   - [IDOMHTMLTableCellElement.SetAxis]
//   - [IDOMHTMLTableCellElement.BgColor]
//   - [IDOMHTMLTableCellElement.SetBgColor]
//   - [IDOMHTMLTableCellElement.CellIndex]
//   - [IDOMHTMLTableCellElement.Ch]
//   - [IDOMHTMLTableCellElement.SetCh]
//   - [IDOMHTMLTableCellElement.ChOff]
//   - [IDOMHTMLTableCellElement.SetChOff]
//   - [IDOMHTMLTableCellElement.ColSpan]
//   - [IDOMHTMLTableCellElement.SetColSpan]
//   - [IDOMHTMLTableCellElement.Headers]
//   - [IDOMHTMLTableCellElement.SetHeaders]
//   - [IDOMHTMLTableCellElement.Height]
//   - [IDOMHTMLTableCellElement.SetHeight]
//   - [IDOMHTMLTableCellElement.NoWrap]
//   - [IDOMHTMLTableCellElement.SetNoWrap]
//   - [IDOMHTMLTableCellElement.RowSpan]
//   - [IDOMHTMLTableCellElement.SetRowSpan]
//   - [IDOMHTMLTableCellElement.Scope]
//   - [IDOMHTMLTableCellElement.SetScope]
//   - [IDOMHTMLTableCellElement.VAlign]
//   - [IDOMHTMLTableCellElement.SetVAlign]
//   - [IDOMHTMLTableCellElement.Width]
//   - [IDOMHTMLTableCellElement.SetWidth]
//
// See: https://developer.apple.com/documentation/WebKit/DOMHTMLTableCellElement
type IDOMHTMLTableCellElement interface {
	IDOMHTMLElement

	// Topic: Instance Properties

	Abbr() string
	SetAbbr(value string)
	Align() string
	SetAlign(value string)
	Axis() string
	SetAxis(value string)
	BgColor() string
	SetBgColor(value string)
	CellIndex() int32
	Ch() string
	SetCh(value string)
	ChOff() string
	SetChOff(value string)
	ColSpan() int32
	SetColSpan(value int32)
	Headers() string
	SetHeaders(value string)
	Height() string
	SetHeight(value string)
	NoWrap() bool
	SetNoWrap(value bool)
	RowSpan() int32
	SetRowSpan(value int32)
	Scope() string
	SetScope(value string)
	VAlign() string
	SetVAlign(value string)
	Width() string
	SetWidth(value string)
}

// Init initializes the instance.
func (d DOMHTMLTableCellElement) Init() DOMHTMLTableCellElement {
	rv := objc.Send[DOMHTMLTableCellElement](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DOMHTMLTableCellElement) Autorelease() DOMHTMLTableCellElement {
	rv := objc.Send[DOMHTMLTableCellElement](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDOMHTMLTableCellElement creates a new DOMHTMLTableCellElement instance.
func NewDOMHTMLTableCellElement() DOMHTMLTableCellElement {
	class := getDOMHTMLTableCellElementClass()
	rv := objc.Send[DOMHTMLTableCellElement](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLTableCellElement/abbr
func (d DOMHTMLTableCellElement) Abbr() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("abbr"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLTableCellElement) SetAbbr(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setAbbr:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLTableCellElement/align
func (d DOMHTMLTableCellElement) Align() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("align"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLTableCellElement) SetAlign(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setAlign:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLTableCellElement/axis
func (d DOMHTMLTableCellElement) Axis() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("axis"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLTableCellElement) SetAxis(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setAxis:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLTableCellElement/bgColor
func (d DOMHTMLTableCellElement) BgColor() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("bgColor"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLTableCellElement) SetBgColor(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setBgColor:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLTableCellElement/cellIndex
func (d DOMHTMLTableCellElement) CellIndex() int32 {
	rv := objc.Send[int32](d.ID, objc.Sel("cellIndex"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLTableCellElement/ch
func (d DOMHTMLTableCellElement) Ch() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("ch"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLTableCellElement) SetCh(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setCh:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLTableCellElement/chOff
func (d DOMHTMLTableCellElement) ChOff() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("chOff"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLTableCellElement) SetChOff(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setChOff:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLTableCellElement/colSpan
func (d DOMHTMLTableCellElement) ColSpan() int32 {
	rv := objc.Send[int32](d.ID, objc.Sel("colSpan"))
	return rv
}
func (d DOMHTMLTableCellElement) SetColSpan(value int32) {
	objc.Send[struct{}](d.ID, objc.Sel("setColSpan:"), value)
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLTableCellElement/headers
func (d DOMHTMLTableCellElement) Headers() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("headers"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLTableCellElement) SetHeaders(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setHeaders:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLTableCellElement/height
func (d DOMHTMLTableCellElement) Height() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("height"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLTableCellElement) SetHeight(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setHeight:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLTableCellElement/noWrap
func (d DOMHTMLTableCellElement) NoWrap() bool {
	rv := objc.Send[bool](d.ID, objc.Sel("noWrap"))
	return rv
}
func (d DOMHTMLTableCellElement) SetNoWrap(value bool) {
	objc.Send[struct{}](d.ID, objc.Sel("setNoWrap:"), value)
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLTableCellElement/rowSpan
func (d DOMHTMLTableCellElement) RowSpan() int32 {
	rv := objc.Send[int32](d.ID, objc.Sel("rowSpan"))
	return rv
}
func (d DOMHTMLTableCellElement) SetRowSpan(value int32) {
	objc.Send[struct{}](d.ID, objc.Sel("setRowSpan:"), value)
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLTableCellElement/scope
func (d DOMHTMLTableCellElement) Scope() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("scope"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLTableCellElement) SetScope(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setScope:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLTableCellElement/vAlign
func (d DOMHTMLTableCellElement) VAlign() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("vAlign"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLTableCellElement) SetVAlign(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setVAlign:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLTableCellElement/width
func (d DOMHTMLTableCellElement) Width() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("width"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLTableCellElement) SetWidth(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setWidth:"), objc.String(value))
}
