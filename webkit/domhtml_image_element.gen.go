// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
)

// The class instance for the [DOMHTMLImageElement] class.
var (
	_DOMHTMLImageElementClass     DOMHTMLImageElementClass
	_DOMHTMLImageElementClassOnce sync.Once
)

func getDOMHTMLImageElementClass() DOMHTMLImageElementClass {
	_DOMHTMLImageElementClassOnce.Do(func() {
		_DOMHTMLImageElementClass = DOMHTMLImageElementClass{class: objc.GetClass("DOMHTMLImageElement")}
	})
	return _DOMHTMLImageElementClass
}

// GetDOMHTMLImageElementClass returns the class object for DOMHTMLImageElement.
func GetDOMHTMLImageElementClass() DOMHTMLImageElementClass {
	return getDOMHTMLImageElementClass()
}

type DOMHTMLImageElementClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DOMHTMLImageElementClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DOMHTMLImageElementClass) Alloc() DOMHTMLImageElement {
	rv := objc.Send[DOMHTMLImageElement](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Instance Properties
//
//   - [DOMHTMLImageElement.AbsoluteImageURL]
//   - [DOMHTMLImageElement.Align]
//   - [DOMHTMLImageElement.SetAlign]
//   - [DOMHTMLImageElement.Alt]
//   - [DOMHTMLImageElement.SetAlt]
//   - [DOMHTMLImageElement.AltDisplayString]
//   - [DOMHTMLImageElement.Border]
//   - [DOMHTMLImageElement.SetBorder]
//   - [DOMHTMLImageElement.Complete]
//   - [DOMHTMLImageElement.Height]
//   - [DOMHTMLImageElement.SetHeight]
//   - [DOMHTMLImageElement.Hspace]
//   - [DOMHTMLImageElement.SetHspace]
//   - [DOMHTMLImageElement.IsMap]
//   - [DOMHTMLImageElement.SetIsMap]
//   - [DOMHTMLImageElement.LongDesc]
//   - [DOMHTMLImageElement.SetLongDesc]
//   - [DOMHTMLImageElement.Lowsrc]
//   - [DOMHTMLImageElement.SetLowsrc]
//   - [DOMHTMLImageElement.Name]
//   - [DOMHTMLImageElement.SetName]
//   - [DOMHTMLImageElement.NaturalHeight]
//   - [DOMHTMLImageElement.NaturalWidth]
//   - [DOMHTMLImageElement.Src]
//   - [DOMHTMLImageElement.SetSrc]
//   - [DOMHTMLImageElement.UseMap]
//   - [DOMHTMLImageElement.SetUseMap]
//   - [DOMHTMLImageElement.Vspace]
//   - [DOMHTMLImageElement.SetVspace]
//   - [DOMHTMLImageElement.Width]
//   - [DOMHTMLImageElement.SetWidth]
//   - [DOMHTMLImageElement.X]
//   - [DOMHTMLImageElement.Y]
//
// See: https://developer.apple.com/documentation/WebKit/DOMHTMLImageElement
type DOMHTMLImageElement struct {
	DOMHTMLElement
}

// DOMHTMLImageElementFromID constructs a [DOMHTMLImageElement] from an objc.ID.
func DOMHTMLImageElementFromID(id objc.ID) DOMHTMLImageElement {
	return DOMHTMLImageElement{DOMHTMLElement: DOMHTMLElementFromID(id)}
}

// NOTE: DOMHTMLImageElement adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [DOMHTMLImageElement] class.
//
// # Instance Properties
//
//   - [IDOMHTMLImageElement.AbsoluteImageURL]
//   - [IDOMHTMLImageElement.Align]
//   - [IDOMHTMLImageElement.SetAlign]
//   - [IDOMHTMLImageElement.Alt]
//   - [IDOMHTMLImageElement.SetAlt]
//   - [IDOMHTMLImageElement.AltDisplayString]
//   - [IDOMHTMLImageElement.Border]
//   - [IDOMHTMLImageElement.SetBorder]
//   - [IDOMHTMLImageElement.Complete]
//   - [IDOMHTMLImageElement.Height]
//   - [IDOMHTMLImageElement.SetHeight]
//   - [IDOMHTMLImageElement.Hspace]
//   - [IDOMHTMLImageElement.SetHspace]
//   - [IDOMHTMLImageElement.IsMap]
//   - [IDOMHTMLImageElement.SetIsMap]
//   - [IDOMHTMLImageElement.LongDesc]
//   - [IDOMHTMLImageElement.SetLongDesc]
//   - [IDOMHTMLImageElement.Lowsrc]
//   - [IDOMHTMLImageElement.SetLowsrc]
//   - [IDOMHTMLImageElement.Name]
//   - [IDOMHTMLImageElement.SetName]
//   - [IDOMHTMLImageElement.NaturalHeight]
//   - [IDOMHTMLImageElement.NaturalWidth]
//   - [IDOMHTMLImageElement.Src]
//   - [IDOMHTMLImageElement.SetSrc]
//   - [IDOMHTMLImageElement.UseMap]
//   - [IDOMHTMLImageElement.SetUseMap]
//   - [IDOMHTMLImageElement.Vspace]
//   - [IDOMHTMLImageElement.SetVspace]
//   - [IDOMHTMLImageElement.Width]
//   - [IDOMHTMLImageElement.SetWidth]
//   - [IDOMHTMLImageElement.X]
//   - [IDOMHTMLImageElement.Y]
//
// See: https://developer.apple.com/documentation/WebKit/DOMHTMLImageElement
type IDOMHTMLImageElement interface {
	IDOMHTMLElement

	// Topic: Instance Properties

	AbsoluteImageURL() foundation.NSURL
	Align() string
	SetAlign(value string)
	Alt() string
	SetAlt(value string)
	AltDisplayString() string
	Border() string
	SetBorder(value string)
	Complete() bool
	Height() int32
	SetHeight(value int32)
	Hspace() int32
	SetHspace(value int32)
	IsMap() bool
	SetIsMap(value bool)
	LongDesc() string
	SetLongDesc(value string)
	Lowsrc() string
	SetLowsrc(value string)
	Name() string
	SetName(value string)
	NaturalHeight() int32
	NaturalWidth() int32
	Src() string
	SetSrc(value string)
	UseMap() string
	SetUseMap(value string)
	Vspace() int32
	SetVspace(value int32)
	Width() int32
	SetWidth(value int32)
	X() int32
	Y() int32
}

// Init initializes the instance.
func (d DOMHTMLImageElement) Init() DOMHTMLImageElement {
	rv := objc.Send[DOMHTMLImageElement](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DOMHTMLImageElement) Autorelease() DOMHTMLImageElement {
	rv := objc.Send[DOMHTMLImageElement](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDOMHTMLImageElement creates a new DOMHTMLImageElement instance.
func NewDOMHTMLImageElement() DOMHTMLImageElement {
	class := getDOMHTMLImageElementClass()
	rv := objc.Send[DOMHTMLImageElement](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLImageElement/absoluteImageURL
func (d DOMHTMLImageElement) AbsoluteImageURL() foundation.NSURL {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("absoluteImageURL"))
	return foundation.NSURLFromID(objc.ID(rv))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLImageElement/align
func (d DOMHTMLImageElement) Align() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("align"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLImageElement) SetAlign(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setAlign:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLImageElement/alt
func (d DOMHTMLImageElement) Alt() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("alt"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLImageElement) SetAlt(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setAlt:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLImageElement/altDisplayString
func (d DOMHTMLImageElement) AltDisplayString() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("altDisplayString"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLImageElement/border
func (d DOMHTMLImageElement) Border() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("border"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLImageElement) SetBorder(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setBorder:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLImageElement/complete
func (d DOMHTMLImageElement) Complete() bool {
	rv := objc.Send[bool](d.ID, objc.Sel("complete"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLImageElement/height
func (d DOMHTMLImageElement) Height() int32 {
	rv := objc.Send[int32](d.ID, objc.Sel("height"))
	return rv
}
func (d DOMHTMLImageElement) SetHeight(value int32) {
	objc.Send[struct{}](d.ID, objc.Sel("setHeight:"), value)
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLImageElement/hspace
func (d DOMHTMLImageElement) Hspace() int32 {
	rv := objc.Send[int32](d.ID, objc.Sel("hspace"))
	return rv
}
func (d DOMHTMLImageElement) SetHspace(value int32) {
	objc.Send[struct{}](d.ID, objc.Sel("setHspace:"), value)
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLImageElement/isMap
func (d DOMHTMLImageElement) IsMap() bool {
	rv := objc.Send[bool](d.ID, objc.Sel("isMap"))
	return rv
}
func (d DOMHTMLImageElement) SetIsMap(value bool) {
	objc.Send[struct{}](d.ID, objc.Sel("setIsMap:"), value)
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLImageElement/longDesc
func (d DOMHTMLImageElement) LongDesc() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("longDesc"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLImageElement) SetLongDesc(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setLongDesc:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLImageElement/lowsrc
func (d DOMHTMLImageElement) Lowsrc() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("lowsrc"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLImageElement) SetLowsrc(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setLowsrc:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLImageElement/name
func (d DOMHTMLImageElement) Name() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("name"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLImageElement) SetName(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setName:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLImageElement/naturalHeight
func (d DOMHTMLImageElement) NaturalHeight() int32 {
	rv := objc.Send[int32](d.ID, objc.Sel("naturalHeight"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLImageElement/naturalWidth
func (d DOMHTMLImageElement) NaturalWidth() int32 {
	rv := objc.Send[int32](d.ID, objc.Sel("naturalWidth"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLImageElement/src
func (d DOMHTMLImageElement) Src() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("src"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLImageElement) SetSrc(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setSrc:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLImageElement/useMap
func (d DOMHTMLImageElement) UseMap() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("useMap"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLImageElement) SetUseMap(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setUseMap:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLImageElement/vspace
func (d DOMHTMLImageElement) Vspace() int32 {
	rv := objc.Send[int32](d.ID, objc.Sel("vspace"))
	return rv
}
func (d DOMHTMLImageElement) SetVspace(value int32) {
	objc.Send[struct{}](d.ID, objc.Sel("setVspace:"), value)
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLImageElement/width
func (d DOMHTMLImageElement) Width() int32 {
	rv := objc.Send[int32](d.ID, objc.Sel("width"))
	return rv
}
func (d DOMHTMLImageElement) SetWidth(value int32) {
	objc.Send[struct{}](d.ID, objc.Sel("setWidth:"), value)
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLImageElement/x
func (d DOMHTMLImageElement) X() int32 {
	rv := objc.Send[int32](d.ID, objc.Sel("x"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLImageElement/y
func (d DOMHTMLImageElement) Y() int32 {
	rv := objc.Send[int32](d.ID, objc.Sel("y"))
	return rv
}
