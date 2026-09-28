// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
)

// The class instance for the [DOMHTMLEmbedElement] class.
var (
	_DOMHTMLEmbedElementClass     DOMHTMLEmbedElementClass
	_DOMHTMLEmbedElementClassOnce sync.Once
)

func getDOMHTMLEmbedElementClass() DOMHTMLEmbedElementClass {
	_DOMHTMLEmbedElementClassOnce.Do(func() {
		_DOMHTMLEmbedElementClass = DOMHTMLEmbedElementClass{class: objc.GetClass("DOMHTMLEmbedElement")}
	})
	return _DOMHTMLEmbedElementClass
}

// GetDOMHTMLEmbedElementClass returns the class object for DOMHTMLEmbedElement.
func GetDOMHTMLEmbedElementClass() DOMHTMLEmbedElementClass {
	return getDOMHTMLEmbedElementClass()
}

type DOMHTMLEmbedElementClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DOMHTMLEmbedElementClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DOMHTMLEmbedElementClass) Alloc() DOMHTMLEmbedElement {
	rv := objc.Send[DOMHTMLEmbedElement](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Instance Properties
//
//   - [DOMHTMLEmbedElement.Align]
//   - [DOMHTMLEmbedElement.SetAlign]
//   - [DOMHTMLEmbedElement.Height]
//   - [DOMHTMLEmbedElement.SetHeight]
//   - [DOMHTMLEmbedElement.Name]
//   - [DOMHTMLEmbedElement.SetName]
//   - [DOMHTMLEmbedElement.Src]
//   - [DOMHTMLEmbedElement.SetSrc]
//   - [DOMHTMLEmbedElement.Type]
//   - [DOMHTMLEmbedElement.SetType]
//   - [DOMHTMLEmbedElement.Width]
//   - [DOMHTMLEmbedElement.SetWidth]
//
// See: https://developer.apple.com/documentation/WebKit/DOMHTMLEmbedElement
type DOMHTMLEmbedElement struct {
	DOMHTMLElement
}

// DOMHTMLEmbedElementFromID constructs a [DOMHTMLEmbedElement] from an objc.ID.
func DOMHTMLEmbedElementFromID(id objc.ID) DOMHTMLEmbedElement {
	return DOMHTMLEmbedElement{DOMHTMLElement: DOMHTMLElementFromID(id)}
}

// NOTE: DOMHTMLEmbedElement adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [DOMHTMLEmbedElement] class.
//
// # Instance Properties
//
//   - [IDOMHTMLEmbedElement.Align]
//   - [IDOMHTMLEmbedElement.SetAlign]
//   - [IDOMHTMLEmbedElement.Height]
//   - [IDOMHTMLEmbedElement.SetHeight]
//   - [IDOMHTMLEmbedElement.Name]
//   - [IDOMHTMLEmbedElement.SetName]
//   - [IDOMHTMLEmbedElement.Src]
//   - [IDOMHTMLEmbedElement.SetSrc]
//   - [IDOMHTMLEmbedElement.Type]
//   - [IDOMHTMLEmbedElement.SetType]
//   - [IDOMHTMLEmbedElement.Width]
//   - [IDOMHTMLEmbedElement.SetWidth]
//
// See: https://developer.apple.com/documentation/WebKit/DOMHTMLEmbedElement
type IDOMHTMLEmbedElement interface {
	IDOMHTMLElement

	// Topic: Instance Properties

	Align() string
	SetAlign(value string)
	Height() int32
	SetHeight(value int32)
	Name() string
	SetName(value string)
	Src() string
	SetSrc(value string)
	Type() string
	SetType(value string)
	Width() int32
	SetWidth(value int32)
}

// Init initializes the instance.
func (d DOMHTMLEmbedElement) Init() DOMHTMLEmbedElement {
	rv := objc.Send[DOMHTMLEmbedElement](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DOMHTMLEmbedElement) Autorelease() DOMHTMLEmbedElement {
	rv := objc.Send[DOMHTMLEmbedElement](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDOMHTMLEmbedElement creates a new DOMHTMLEmbedElement instance.
func NewDOMHTMLEmbedElement() DOMHTMLEmbedElement {
	class := getDOMHTMLEmbedElementClass()
	rv := objc.Send[DOMHTMLEmbedElement](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLEmbedElement/align
func (d DOMHTMLEmbedElement) Align() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("align"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLEmbedElement) SetAlign(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setAlign:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLEmbedElement/height
func (d DOMHTMLEmbedElement) Height() int32 {
	rv := objc.Send[int32](d.ID, objc.Sel("height"))
	return rv
}
func (d DOMHTMLEmbedElement) SetHeight(value int32) {
	objc.Send[struct{}](d.ID, objc.Sel("setHeight:"), value)
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLEmbedElement/name
func (d DOMHTMLEmbedElement) Name() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("name"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLEmbedElement) SetName(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setName:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLEmbedElement/src
func (d DOMHTMLEmbedElement) Src() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("src"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLEmbedElement) SetSrc(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setSrc:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLEmbedElement/type
func (d DOMHTMLEmbedElement) Type() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("type"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLEmbedElement) SetType(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setType:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLEmbedElement/width
func (d DOMHTMLEmbedElement) Width() int32 {
	rv := objc.Send[int32](d.ID, objc.Sel("width"))
	return rv
}
func (d DOMHTMLEmbedElement) SetWidth(value int32) {
	objc.Send[struct{}](d.ID, objc.Sel("setWidth:"), value)
}
