// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
)

// The class instance for the [DOMHTMLObjectElement] class.
var (
	_DOMHTMLObjectElementClass     DOMHTMLObjectElementClass
	_DOMHTMLObjectElementClassOnce sync.Once
)

func getDOMHTMLObjectElementClass() DOMHTMLObjectElementClass {
	_DOMHTMLObjectElementClassOnce.Do(func() {
		_DOMHTMLObjectElementClass = DOMHTMLObjectElementClass{class: objc.GetClass("DOMHTMLObjectElement")}
	})
	return _DOMHTMLObjectElementClass
}

// GetDOMHTMLObjectElementClass returns the class object for DOMHTMLObjectElement.
func GetDOMHTMLObjectElementClass() DOMHTMLObjectElementClass {
	return getDOMHTMLObjectElementClass()
}

type DOMHTMLObjectElementClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DOMHTMLObjectElementClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DOMHTMLObjectElementClass) Alloc() DOMHTMLObjectElement {
	rv := objc.Send[DOMHTMLObjectElement](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Instance Properties
//
//   - [DOMHTMLObjectElement.AbsoluteImageURL]
//   - [DOMHTMLObjectElement.Align]
//   - [DOMHTMLObjectElement.SetAlign]
//   - [DOMHTMLObjectElement.Archive]
//   - [DOMHTMLObjectElement.SetArchive]
//   - [DOMHTMLObjectElement.Border]
//   - [DOMHTMLObjectElement.SetBorder]
//   - [DOMHTMLObjectElement.Code]
//   - [DOMHTMLObjectElement.SetCode]
//   - [DOMHTMLObjectElement.CodeBase]
//   - [DOMHTMLObjectElement.SetCodeBase]
//   - [DOMHTMLObjectElement.CodeType]
//   - [DOMHTMLObjectElement.SetCodeType]
//   - [DOMHTMLObjectElement.ContentDocument]
//   - [DOMHTMLObjectElement.ContentFrame]: The content frame of the element.
//   - [DOMHTMLObjectElement.Data]
//   - [DOMHTMLObjectElement.SetData]
//   - [DOMHTMLObjectElement.Declare]
//   - [DOMHTMLObjectElement.SetDeclare]
//   - [DOMHTMLObjectElement.Form]
//   - [DOMHTMLObjectElement.Height]
//   - [DOMHTMLObjectElement.SetHeight]
//   - [DOMHTMLObjectElement.Hspace]
//   - [DOMHTMLObjectElement.SetHspace]
//   - [DOMHTMLObjectElement.Name]
//   - [DOMHTMLObjectElement.SetName]
//   - [DOMHTMLObjectElement.Standby]
//   - [DOMHTMLObjectElement.SetStandby]
//   - [DOMHTMLObjectElement.Type]
//   - [DOMHTMLObjectElement.SetType]
//   - [DOMHTMLObjectElement.UseMap]
//   - [DOMHTMLObjectElement.SetUseMap]
//   - [DOMHTMLObjectElement.Vspace]
//   - [DOMHTMLObjectElement.SetVspace]
//   - [DOMHTMLObjectElement.Width]
//   - [DOMHTMLObjectElement.SetWidth]
//
// See: https://developer.apple.com/documentation/WebKit/DOMHTMLObjectElement
type DOMHTMLObjectElement struct {
	DOMHTMLElement
}

// DOMHTMLObjectElementFromID constructs a [DOMHTMLObjectElement] from an objc.ID.
func DOMHTMLObjectElementFromID(id objc.ID) DOMHTMLObjectElement {
	return DOMHTMLObjectElement{DOMHTMLElement: DOMHTMLElementFromID(id)}
}

// NOTE: DOMHTMLObjectElement adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [DOMHTMLObjectElement] class.
//
// # Instance Properties
//
//   - [IDOMHTMLObjectElement.AbsoluteImageURL]
//   - [IDOMHTMLObjectElement.Align]
//   - [IDOMHTMLObjectElement.SetAlign]
//   - [IDOMHTMLObjectElement.Archive]
//   - [IDOMHTMLObjectElement.SetArchive]
//   - [IDOMHTMLObjectElement.Border]
//   - [IDOMHTMLObjectElement.SetBorder]
//   - [IDOMHTMLObjectElement.Code]
//   - [IDOMHTMLObjectElement.SetCode]
//   - [IDOMHTMLObjectElement.CodeBase]
//   - [IDOMHTMLObjectElement.SetCodeBase]
//   - [IDOMHTMLObjectElement.CodeType]
//   - [IDOMHTMLObjectElement.SetCodeType]
//   - [IDOMHTMLObjectElement.ContentDocument]
//   - [IDOMHTMLObjectElement.ContentFrame]: The content frame of the element.
//   - [IDOMHTMLObjectElement.Data]
//   - [IDOMHTMLObjectElement.SetData]
//   - [IDOMHTMLObjectElement.Declare]
//   - [IDOMHTMLObjectElement.SetDeclare]
//   - [IDOMHTMLObjectElement.Form]
//   - [IDOMHTMLObjectElement.Height]
//   - [IDOMHTMLObjectElement.SetHeight]
//   - [IDOMHTMLObjectElement.Hspace]
//   - [IDOMHTMLObjectElement.SetHspace]
//   - [IDOMHTMLObjectElement.Name]
//   - [IDOMHTMLObjectElement.SetName]
//   - [IDOMHTMLObjectElement.Standby]
//   - [IDOMHTMLObjectElement.SetStandby]
//   - [IDOMHTMLObjectElement.Type]
//   - [IDOMHTMLObjectElement.SetType]
//   - [IDOMHTMLObjectElement.UseMap]
//   - [IDOMHTMLObjectElement.SetUseMap]
//   - [IDOMHTMLObjectElement.Vspace]
//   - [IDOMHTMLObjectElement.SetVspace]
//   - [IDOMHTMLObjectElement.Width]
//   - [IDOMHTMLObjectElement.SetWidth]
//
// See: https://developer.apple.com/documentation/WebKit/DOMHTMLObjectElement
type IDOMHTMLObjectElement interface {
	IDOMHTMLElement

	// Topic: Instance Properties

	AbsoluteImageURL() foundation.NSURL
	Align() string
	SetAlign(value string)
	Archive() string
	SetArchive(value string)
	Border() string
	SetBorder(value string)
	Code() string
	SetCode(value string)
	CodeBase() string
	SetCodeBase(value string)
	CodeType() string
	SetCodeType(value string)
	ContentDocument() IDOMDocument
	// The content frame of the element.
	ContentFrame() IWebFrame
	Data() string
	SetData(value string)
	Declare() bool
	SetDeclare(value bool)
	Form() IDOMHTMLFormElement
	Height() string
	SetHeight(value string)
	Hspace() int32
	SetHspace(value int32)
	Name() string
	SetName(value string)
	Standby() string
	SetStandby(value string)
	Type() string
	SetType(value string)
	UseMap() string
	SetUseMap(value string)
	Vspace() int32
	SetVspace(value int32)
	Width() string
	SetWidth(value string)
}

// Init initializes the instance.
func (d DOMHTMLObjectElement) Init() DOMHTMLObjectElement {
	rv := objc.Send[DOMHTMLObjectElement](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DOMHTMLObjectElement) Autorelease() DOMHTMLObjectElement {
	rv := objc.Send[DOMHTMLObjectElement](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDOMHTMLObjectElement creates a new DOMHTMLObjectElement instance.
func NewDOMHTMLObjectElement() DOMHTMLObjectElement {
	class := getDOMHTMLObjectElementClass()
	rv := objc.Send[DOMHTMLObjectElement](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLObjectElement/absoluteImageURL
func (d DOMHTMLObjectElement) AbsoluteImageURL() foundation.NSURL {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("absoluteImageURL"))
	return foundation.NSURLFromID(objc.ID(rv))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLObjectElement/align
func (d DOMHTMLObjectElement) Align() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("align"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLObjectElement) SetAlign(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setAlign:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLObjectElement/archive
func (d DOMHTMLObjectElement) Archive() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("archive"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLObjectElement) SetArchive(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setArchive:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLObjectElement/border
func (d DOMHTMLObjectElement) Border() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("border"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLObjectElement) SetBorder(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setBorder:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLObjectElement/code
func (d DOMHTMLObjectElement) Code() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("code"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLObjectElement) SetCode(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setCode:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLObjectElement/codeBase
func (d DOMHTMLObjectElement) CodeBase() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("codeBase"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLObjectElement) SetCodeBase(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setCodeBase:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLObjectElement/codeType
func (d DOMHTMLObjectElement) CodeType() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("codeType"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLObjectElement) SetCodeType(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setCodeType:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLObjectElement/contentDocument
func (d DOMHTMLObjectElement) ContentDocument() IDOMDocument {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("contentDocument"))
	return DOMDocumentFromID(objc.ID(rv))
}

// The content frame of the element.
//
// See: https://developer.apple.com/documentation/WebKit/DOMHTMLObjectElement/contentFrame
func (d DOMHTMLObjectElement) ContentFrame() IWebFrame {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("contentFrame"))
	return WebFrameFromID(objc.ID(rv))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLObjectElement/data
func (d DOMHTMLObjectElement) Data() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("data"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLObjectElement) SetData(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setData:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLObjectElement/declare
func (d DOMHTMLObjectElement) Declare() bool {
	rv := objc.Send[bool](d.ID, objc.Sel("declare"))
	return rv
}
func (d DOMHTMLObjectElement) SetDeclare(value bool) {
	objc.Send[struct{}](d.ID, objc.Sel("setDeclare:"), value)
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLObjectElement/form
func (d DOMHTMLObjectElement) Form() IDOMHTMLFormElement {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("form"))
	return DOMHTMLFormElementFromID(objc.ID(rv))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLObjectElement/height
func (d DOMHTMLObjectElement) Height() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("height"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLObjectElement) SetHeight(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setHeight:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLObjectElement/hspace
func (d DOMHTMLObjectElement) Hspace() int32 {
	rv := objc.Send[int32](d.ID, objc.Sel("hspace"))
	return rv
}
func (d DOMHTMLObjectElement) SetHspace(value int32) {
	objc.Send[struct{}](d.ID, objc.Sel("setHspace:"), value)
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLObjectElement/name
func (d DOMHTMLObjectElement) Name() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("name"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLObjectElement) SetName(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setName:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLObjectElement/standby
func (d DOMHTMLObjectElement) Standby() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("standby"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLObjectElement) SetStandby(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setStandby:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLObjectElement/type
func (d DOMHTMLObjectElement) Type() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("type"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLObjectElement) SetType(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setType:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLObjectElement/useMap
func (d DOMHTMLObjectElement) UseMap() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("useMap"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLObjectElement) SetUseMap(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setUseMap:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLObjectElement/vspace
func (d DOMHTMLObjectElement) Vspace() int32 {
	rv := objc.Send[int32](d.ID, objc.Sel("vspace"))
	return rv
}
func (d DOMHTMLObjectElement) SetVspace(value int32) {
	objc.Send[struct{}](d.ID, objc.Sel("setVspace:"), value)
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLObjectElement/width
func (d DOMHTMLObjectElement) Width() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("width"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLObjectElement) SetWidth(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setWidth:"), objc.String(value))
}
