// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
)

// The class instance for the [DOMHTMLAppletElement] class.
var (
	_DOMHTMLAppletElementClass     DOMHTMLAppletElementClass
	_DOMHTMLAppletElementClassOnce sync.Once
)

func getDOMHTMLAppletElementClass() DOMHTMLAppletElementClass {
	_DOMHTMLAppletElementClassOnce.Do(func() {
		_DOMHTMLAppletElementClass = DOMHTMLAppletElementClass{class: objc.GetClass("DOMHTMLAppletElement")}
	})
	return _DOMHTMLAppletElementClass
}

// GetDOMHTMLAppletElementClass returns the class object for DOMHTMLAppletElement.
func GetDOMHTMLAppletElementClass() DOMHTMLAppletElementClass {
	return getDOMHTMLAppletElementClass()
}

type DOMHTMLAppletElementClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DOMHTMLAppletElementClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DOMHTMLAppletElementClass) Alloc() DOMHTMLAppletElement {
	rv := objc.Send[DOMHTMLAppletElement](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Instance Properties
//
//   - [DOMHTMLAppletElement.Align]
//   - [DOMHTMLAppletElement.SetAlign]
//   - [DOMHTMLAppletElement.Alt]
//   - [DOMHTMLAppletElement.SetAlt]
//   - [DOMHTMLAppletElement.Archive]
//   - [DOMHTMLAppletElement.SetArchive]
//   - [DOMHTMLAppletElement.Code]
//   - [DOMHTMLAppletElement.SetCode]
//   - [DOMHTMLAppletElement.CodeBase]
//   - [DOMHTMLAppletElement.SetCodeBase]
//   - [DOMHTMLAppletElement.Height]
//   - [DOMHTMLAppletElement.SetHeight]
//   - [DOMHTMLAppletElement.Hspace]
//   - [DOMHTMLAppletElement.SetHspace]
//   - [DOMHTMLAppletElement.Name]
//   - [DOMHTMLAppletElement.SetName]
//   - [DOMHTMLAppletElement.GetObject]
//   - [DOMHTMLAppletElement.SetGetObject]
//   - [DOMHTMLAppletElement.Vspace]
//   - [DOMHTMLAppletElement.SetVspace]
//   - [DOMHTMLAppletElement.Width]
//   - [DOMHTMLAppletElement.SetWidth]
//
// See: https://developer.apple.com/documentation/WebKit/DOMHTMLAppletElement
type DOMHTMLAppletElement struct {
	DOMHTMLElement
}

// DOMHTMLAppletElementFromID constructs a [DOMHTMLAppletElement] from an objc.ID.
func DOMHTMLAppletElementFromID(id objc.ID) DOMHTMLAppletElement {
	return DOMHTMLAppletElement{DOMHTMLElement: DOMHTMLElementFromID(id)}
}

// NOTE: DOMHTMLAppletElement adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [DOMHTMLAppletElement] class.
//
// # Instance Properties
//
//   - [IDOMHTMLAppletElement.Align]
//   - [IDOMHTMLAppletElement.SetAlign]
//   - [IDOMHTMLAppletElement.Alt]
//   - [IDOMHTMLAppletElement.SetAlt]
//   - [IDOMHTMLAppletElement.Archive]
//   - [IDOMHTMLAppletElement.SetArchive]
//   - [IDOMHTMLAppletElement.Code]
//   - [IDOMHTMLAppletElement.SetCode]
//   - [IDOMHTMLAppletElement.CodeBase]
//   - [IDOMHTMLAppletElement.SetCodeBase]
//   - [IDOMHTMLAppletElement.Height]
//   - [IDOMHTMLAppletElement.SetHeight]
//   - [IDOMHTMLAppletElement.Hspace]
//   - [IDOMHTMLAppletElement.SetHspace]
//   - [IDOMHTMLAppletElement.Name]
//   - [IDOMHTMLAppletElement.SetName]
//   - [IDOMHTMLAppletElement.GetObject]
//   - [IDOMHTMLAppletElement.SetGetObject]
//   - [IDOMHTMLAppletElement.Vspace]
//   - [IDOMHTMLAppletElement.SetVspace]
//   - [IDOMHTMLAppletElement.Width]
//   - [IDOMHTMLAppletElement.SetWidth]
//
// See: https://developer.apple.com/documentation/WebKit/DOMHTMLAppletElement
type IDOMHTMLAppletElement interface {
	IDOMHTMLElement

	// Topic: Instance Properties

	Align() string
	SetAlign(value string)
	Alt() string
	SetAlt(value string)
	Archive() string
	SetArchive(value string)
	Code() string
	SetCode(value string)
	CodeBase() string
	SetCodeBase(value string)
	Height() string
	SetHeight(value string)
	Hspace() int32
	SetHspace(value int32)
	Name() string
	SetName(value string)
	GetObject() string
	SetGetObject(value string)
	Vspace() int32
	SetVspace(value int32)
	Width() string
	SetWidth(value string)
}

// Init initializes the instance.
func (d DOMHTMLAppletElement) Init() DOMHTMLAppletElement {
	rv := objc.Send[DOMHTMLAppletElement](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DOMHTMLAppletElement) Autorelease() DOMHTMLAppletElement {
	rv := objc.Send[DOMHTMLAppletElement](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDOMHTMLAppletElement creates a new DOMHTMLAppletElement instance.
func NewDOMHTMLAppletElement() DOMHTMLAppletElement {
	class := getDOMHTMLAppletElementClass()
	rv := objc.Send[DOMHTMLAppletElement](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLAppletElement/align
func (d DOMHTMLAppletElement) Align() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("align"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLAppletElement) SetAlign(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setAlign:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLAppletElement/alt
func (d DOMHTMLAppletElement) Alt() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("alt"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLAppletElement) SetAlt(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setAlt:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLAppletElement/archive
func (d DOMHTMLAppletElement) Archive() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("archive"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLAppletElement) SetArchive(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setArchive:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLAppletElement/code
func (d DOMHTMLAppletElement) Code() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("code"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLAppletElement) SetCode(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setCode:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLAppletElement/codeBase
func (d DOMHTMLAppletElement) CodeBase() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("codeBase"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLAppletElement) SetCodeBase(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setCodeBase:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLAppletElement/height
func (d DOMHTMLAppletElement) Height() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("height"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLAppletElement) SetHeight(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setHeight:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLAppletElement/hspace
func (d DOMHTMLAppletElement) Hspace() int32 {
	rv := objc.Send[int32](d.ID, objc.Sel("hspace"))
	return rv
}
func (d DOMHTMLAppletElement) SetHspace(value int32) {
	objc.Send[struct{}](d.ID, objc.Sel("setHspace:"), value)
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLAppletElement/name
func (d DOMHTMLAppletElement) Name() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("name"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLAppletElement) SetName(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setName:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLAppletElement/object
func (d DOMHTMLAppletElement) GetObject() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("object"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLAppletElement) SetGetObject(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setObject:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLAppletElement/vspace
func (d DOMHTMLAppletElement) Vspace() int32 {
	rv := objc.Send[int32](d.ID, objc.Sel("vspace"))
	return rv
}
func (d DOMHTMLAppletElement) SetVspace(value int32) {
	objc.Send[struct{}](d.ID, objc.Sel("setVspace:"), value)
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLAppletElement/width
func (d DOMHTMLAppletElement) Width() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("width"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLAppletElement) SetWidth(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setWidth:"), objc.String(value))
}
