// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
)

// The class instance for the [DOMHTMLTableElement] class.
var (
	_DOMHTMLTableElementClass     DOMHTMLTableElementClass
	_DOMHTMLTableElementClassOnce sync.Once
)

func getDOMHTMLTableElementClass() DOMHTMLTableElementClass {
	_DOMHTMLTableElementClassOnce.Do(func() {
		_DOMHTMLTableElementClass = DOMHTMLTableElementClass{class: objc.GetClass("DOMHTMLTableElement")}
	})
	return _DOMHTMLTableElementClass
}

// GetDOMHTMLTableElementClass returns the class object for DOMHTMLTableElement.
func GetDOMHTMLTableElementClass() DOMHTMLTableElementClass {
	return getDOMHTMLTableElementClass()
}

type DOMHTMLTableElementClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DOMHTMLTableElementClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DOMHTMLTableElementClass) Alloc() DOMHTMLTableElement {
	rv := objc.Send[DOMHTMLTableElement](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Instance Properties
//
//   - [DOMHTMLTableElement.Align]
//   - [DOMHTMLTableElement.SetAlign]
//   - [DOMHTMLTableElement.BgColor]
//   - [DOMHTMLTableElement.SetBgColor]
//   - [DOMHTMLTableElement.Border]
//   - [DOMHTMLTableElement.SetBorder]
//   - [DOMHTMLTableElement.Caption]
//   - [DOMHTMLTableElement.SetCaption]
//   - [DOMHTMLTableElement.CellPadding]
//   - [DOMHTMLTableElement.SetCellPadding]
//   - [DOMHTMLTableElement.CellSpacing]
//   - [DOMHTMLTableElement.SetCellSpacing]
//   - [DOMHTMLTableElement.FrameBorders]
//   - [DOMHTMLTableElement.SetFrameBorders]
//   - [DOMHTMLTableElement.Rows]
//   - [DOMHTMLTableElement.Rules]
//   - [DOMHTMLTableElement.SetRules]
//   - [DOMHTMLTableElement.Summary]
//   - [DOMHTMLTableElement.SetSummary]
//   - [DOMHTMLTableElement.TBodies]
//   - [DOMHTMLTableElement.TFoot]
//   - [DOMHTMLTableElement.SetTFoot]
//   - [DOMHTMLTableElement.THead]
//   - [DOMHTMLTableElement.SetTHead]
//   - [DOMHTMLTableElement.Width]
//   - [DOMHTMLTableElement.SetWidth]
//
// See: https://developer.apple.com/documentation/WebKit/DOMHTMLTableElement
type DOMHTMLTableElement struct {
	DOMHTMLElement
}

// DOMHTMLTableElementFromID constructs a [DOMHTMLTableElement] from an objc.ID.
func DOMHTMLTableElementFromID(id objc.ID) DOMHTMLTableElement {
	return DOMHTMLTableElement{DOMHTMLElement: DOMHTMLElementFromID(id)}
}

// NOTE: DOMHTMLTableElement adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [DOMHTMLTableElement] class.
//
// # Instance Properties
//
//   - [IDOMHTMLTableElement.Align]
//   - [IDOMHTMLTableElement.SetAlign]
//   - [IDOMHTMLTableElement.BgColor]
//   - [IDOMHTMLTableElement.SetBgColor]
//   - [IDOMHTMLTableElement.Border]
//   - [IDOMHTMLTableElement.SetBorder]
//   - [IDOMHTMLTableElement.Caption]
//   - [IDOMHTMLTableElement.SetCaption]
//   - [IDOMHTMLTableElement.CellPadding]
//   - [IDOMHTMLTableElement.SetCellPadding]
//   - [IDOMHTMLTableElement.CellSpacing]
//   - [IDOMHTMLTableElement.SetCellSpacing]
//   - [IDOMHTMLTableElement.FrameBorders]
//   - [IDOMHTMLTableElement.SetFrameBorders]
//   - [IDOMHTMLTableElement.Rows]
//   - [IDOMHTMLTableElement.Rules]
//   - [IDOMHTMLTableElement.SetRules]
//   - [IDOMHTMLTableElement.Summary]
//   - [IDOMHTMLTableElement.SetSummary]
//   - [IDOMHTMLTableElement.TBodies]
//   - [IDOMHTMLTableElement.TFoot]
//   - [IDOMHTMLTableElement.SetTFoot]
//   - [IDOMHTMLTableElement.THead]
//   - [IDOMHTMLTableElement.SetTHead]
//   - [IDOMHTMLTableElement.Width]
//   - [IDOMHTMLTableElement.SetWidth]
//
// See: https://developer.apple.com/documentation/WebKit/DOMHTMLTableElement
type IDOMHTMLTableElement interface {
	IDOMHTMLElement

	// Topic: Instance Properties

	Align() string
	SetAlign(value string)
	BgColor() string
	SetBgColor(value string)
	Border() string
	SetBorder(value string)
	Caption() IDOMHTMLTableCaptionElement
	SetCaption(value IDOMHTMLTableCaptionElement)
	CellPadding() string
	SetCellPadding(value string)
	CellSpacing() string
	SetCellSpacing(value string)
	FrameBorders() string
	SetFrameBorders(value string)
	Rows() IDOMHTMLCollection
	Rules() string
	SetRules(value string)
	Summary() string
	SetSummary(value string)
	TBodies() IDOMHTMLCollection
	TFoot() IDOMHTMLTableSectionElement
	SetTFoot(value IDOMHTMLTableSectionElement)
	THead() IDOMHTMLTableSectionElement
	SetTHead(value IDOMHTMLTableSectionElement)
	Width() string
	SetWidth(value string)
}

// Init initializes the instance.
func (d DOMHTMLTableElement) Init() DOMHTMLTableElement {
	rv := objc.Send[DOMHTMLTableElement](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DOMHTMLTableElement) Autorelease() DOMHTMLTableElement {
	rv := objc.Send[DOMHTMLTableElement](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDOMHTMLTableElement creates a new DOMHTMLTableElement instance.
func NewDOMHTMLTableElement() DOMHTMLTableElement {
	class := getDOMHTMLTableElementClass()
	rv := objc.Send[DOMHTMLTableElement](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLTableElement/align
func (d DOMHTMLTableElement) Align() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("align"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLTableElement) SetAlign(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setAlign:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLTableElement/bgColor
func (d DOMHTMLTableElement) BgColor() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("bgColor"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLTableElement) SetBgColor(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setBgColor:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLTableElement/border
func (d DOMHTMLTableElement) Border() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("border"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLTableElement) SetBorder(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setBorder:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLTableElement/caption
func (d DOMHTMLTableElement) Caption() IDOMHTMLTableCaptionElement {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("caption"))
	return DOMHTMLTableCaptionElementFromID(objc.ID(rv))
}
func (d DOMHTMLTableElement) SetCaption(value IDOMHTMLTableCaptionElement) {
	objc.Send[struct{}](d.ID, objc.Sel("setCaption:"), value)
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLTableElement/cellPadding
func (d DOMHTMLTableElement) CellPadding() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("cellPadding"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLTableElement) SetCellPadding(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setCellPadding:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLTableElement/cellSpacing
func (d DOMHTMLTableElement) CellSpacing() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("cellSpacing"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLTableElement) SetCellSpacing(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setCellSpacing:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLTableElement/frameBorders
func (d DOMHTMLTableElement) FrameBorders() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("frameBorders"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLTableElement) SetFrameBorders(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setFrameBorders:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLTableElement/rows
func (d DOMHTMLTableElement) Rows() IDOMHTMLCollection {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("rows"))
	return DOMHTMLCollectionFromID(objc.ID(rv))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLTableElement/rules
func (d DOMHTMLTableElement) Rules() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("rules"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLTableElement) SetRules(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setRules:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLTableElement/summary
func (d DOMHTMLTableElement) Summary() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("summary"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLTableElement) SetSummary(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setSummary:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLTableElement/tBodies
func (d DOMHTMLTableElement) TBodies() IDOMHTMLCollection {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("tBodies"))
	return DOMHTMLCollectionFromID(objc.ID(rv))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLTableElement/tFoot
func (d DOMHTMLTableElement) TFoot() IDOMHTMLTableSectionElement {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("tFoot"))
	return DOMHTMLTableSectionElementFromID(objc.ID(rv))
}
func (d DOMHTMLTableElement) SetTFoot(value IDOMHTMLTableSectionElement) {
	objc.Send[struct{}](d.ID, objc.Sel("setTFoot:"), value)
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLTableElement/tHead
func (d DOMHTMLTableElement) THead() IDOMHTMLTableSectionElement {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("tHead"))
	return DOMHTMLTableSectionElementFromID(objc.ID(rv))
}
func (d DOMHTMLTableElement) SetTHead(value IDOMHTMLTableSectionElement) {
	objc.Send[struct{}](d.ID, objc.Sel("setTHead:"), value)
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLTableElement/width
func (d DOMHTMLTableElement) Width() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("width"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLTableElement) SetWidth(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setWidth:"), objc.String(value))
}
