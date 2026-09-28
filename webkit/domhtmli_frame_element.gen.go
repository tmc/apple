// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
)

// The class instance for the [DOMHTMLIFrameElement] class.
var (
	_DOMHTMLIFrameElementClass     DOMHTMLIFrameElementClass
	_DOMHTMLIFrameElementClassOnce sync.Once
)

func getDOMHTMLIFrameElementClass() DOMHTMLIFrameElementClass {
	_DOMHTMLIFrameElementClassOnce.Do(func() {
		_DOMHTMLIFrameElementClass = DOMHTMLIFrameElementClass{class: objc.GetClass("DOMHTMLIFrameElement")}
	})
	return _DOMHTMLIFrameElementClass
}

// GetDOMHTMLIFrameElementClass returns the class object for DOMHTMLIFrameElement.
func GetDOMHTMLIFrameElementClass() DOMHTMLIFrameElementClass {
	return getDOMHTMLIFrameElementClass()
}

type DOMHTMLIFrameElementClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DOMHTMLIFrameElementClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DOMHTMLIFrameElementClass) Alloc() DOMHTMLIFrameElement {
	rv := objc.Send[DOMHTMLIFrameElement](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Instance Properties
//
//   - [DOMHTMLIFrameElement.Align]
//   - [DOMHTMLIFrameElement.SetAlign]
//   - [DOMHTMLIFrameElement.ContentDocument]
//   - [DOMHTMLIFrameElement.ContentFrame]: The content frame of the element.
//   - [DOMHTMLIFrameElement.ContentWindow]
//   - [DOMHTMLIFrameElement.FrameBorder]
//   - [DOMHTMLIFrameElement.SetFrameBorder]
//   - [DOMHTMLIFrameElement.Height]
//   - [DOMHTMLIFrameElement.SetHeight]
//   - [DOMHTMLIFrameElement.LongDesc]
//   - [DOMHTMLIFrameElement.SetLongDesc]
//   - [DOMHTMLIFrameElement.MarginHeight]
//   - [DOMHTMLIFrameElement.SetMarginHeight]
//   - [DOMHTMLIFrameElement.MarginWidth]
//   - [DOMHTMLIFrameElement.SetMarginWidth]
//   - [DOMHTMLIFrameElement.Name]
//   - [DOMHTMLIFrameElement.SetName]
//   - [DOMHTMLIFrameElement.Scrolling]
//   - [DOMHTMLIFrameElement.SetScrolling]
//   - [DOMHTMLIFrameElement.Src]
//   - [DOMHTMLIFrameElement.SetSrc]
//   - [DOMHTMLIFrameElement.Width]
//   - [DOMHTMLIFrameElement.SetWidth]
//
// See: https://developer.apple.com/documentation/WebKit/DOMHTMLIFrameElement
type DOMHTMLIFrameElement struct {
	DOMHTMLElement
}

// DOMHTMLIFrameElementFromID constructs a [DOMHTMLIFrameElement] from an objc.ID.
func DOMHTMLIFrameElementFromID(id objc.ID) DOMHTMLIFrameElement {
	return DOMHTMLIFrameElement{DOMHTMLElement: DOMHTMLElementFromID(id)}
}

// NOTE: DOMHTMLIFrameElement adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [DOMHTMLIFrameElement] class.
//
// # Instance Properties
//
//   - [IDOMHTMLIFrameElement.Align]
//   - [IDOMHTMLIFrameElement.SetAlign]
//   - [IDOMHTMLIFrameElement.ContentDocument]
//   - [IDOMHTMLIFrameElement.ContentFrame]: The content frame of the element.
//   - [IDOMHTMLIFrameElement.ContentWindow]
//   - [IDOMHTMLIFrameElement.FrameBorder]
//   - [IDOMHTMLIFrameElement.SetFrameBorder]
//   - [IDOMHTMLIFrameElement.Height]
//   - [IDOMHTMLIFrameElement.SetHeight]
//   - [IDOMHTMLIFrameElement.LongDesc]
//   - [IDOMHTMLIFrameElement.SetLongDesc]
//   - [IDOMHTMLIFrameElement.MarginHeight]
//   - [IDOMHTMLIFrameElement.SetMarginHeight]
//   - [IDOMHTMLIFrameElement.MarginWidth]
//   - [IDOMHTMLIFrameElement.SetMarginWidth]
//   - [IDOMHTMLIFrameElement.Name]
//   - [IDOMHTMLIFrameElement.SetName]
//   - [IDOMHTMLIFrameElement.Scrolling]
//   - [IDOMHTMLIFrameElement.SetScrolling]
//   - [IDOMHTMLIFrameElement.Src]
//   - [IDOMHTMLIFrameElement.SetSrc]
//   - [IDOMHTMLIFrameElement.Width]
//   - [IDOMHTMLIFrameElement.SetWidth]
//
// See: https://developer.apple.com/documentation/WebKit/DOMHTMLIFrameElement
type IDOMHTMLIFrameElement interface {
	IDOMHTMLElement

	// Topic: Instance Properties

	Align() string
	SetAlign(value string)
	ContentDocument() IDOMDocument
	// The content frame of the element.
	ContentFrame() IWebFrame
	ContentWindow() IDOMAbstractView
	FrameBorder() string
	SetFrameBorder(value string)
	Height() string
	SetHeight(value string)
	LongDesc() string
	SetLongDesc(value string)
	MarginHeight() string
	SetMarginHeight(value string)
	MarginWidth() string
	SetMarginWidth(value string)
	Name() string
	SetName(value string)
	Scrolling() string
	SetScrolling(value string)
	Src() string
	SetSrc(value string)
	Width() string
	SetWidth(value string)
}

// Init initializes the instance.
func (d DOMHTMLIFrameElement) Init() DOMHTMLIFrameElement {
	rv := objc.Send[DOMHTMLIFrameElement](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DOMHTMLIFrameElement) Autorelease() DOMHTMLIFrameElement {
	rv := objc.Send[DOMHTMLIFrameElement](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDOMHTMLIFrameElement creates a new DOMHTMLIFrameElement instance.
func NewDOMHTMLIFrameElement() DOMHTMLIFrameElement {
	class := getDOMHTMLIFrameElementClass()
	rv := objc.Send[DOMHTMLIFrameElement](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLIFrameElement/align
func (d DOMHTMLIFrameElement) Align() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("align"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLIFrameElement) SetAlign(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setAlign:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLIFrameElement/contentDocument
func (d DOMHTMLIFrameElement) ContentDocument() IDOMDocument {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("contentDocument"))
	return DOMDocumentFromID(objc.ID(rv))
}

// The content frame of the element.
//
// See: https://developer.apple.com/documentation/WebKit/DOMHTMLIFrameElement/contentFrame
func (d DOMHTMLIFrameElement) ContentFrame() IWebFrame {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("contentFrame"))
	return WebFrameFromID(objc.ID(rv))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLIFrameElement/contentWindow
func (d DOMHTMLIFrameElement) ContentWindow() IDOMAbstractView {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("contentWindow"))
	return DOMAbstractViewFromID(objc.ID(rv))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLIFrameElement/frameBorder
func (d DOMHTMLIFrameElement) FrameBorder() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("frameBorder"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLIFrameElement) SetFrameBorder(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setFrameBorder:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLIFrameElement/height
func (d DOMHTMLIFrameElement) Height() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("height"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLIFrameElement) SetHeight(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setHeight:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLIFrameElement/longDesc
func (d DOMHTMLIFrameElement) LongDesc() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("longDesc"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLIFrameElement) SetLongDesc(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setLongDesc:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLIFrameElement/marginHeight
func (d DOMHTMLIFrameElement) MarginHeight() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("marginHeight"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLIFrameElement) SetMarginHeight(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setMarginHeight:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLIFrameElement/marginWidth
func (d DOMHTMLIFrameElement) MarginWidth() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("marginWidth"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLIFrameElement) SetMarginWidth(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setMarginWidth:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLIFrameElement/name
func (d DOMHTMLIFrameElement) Name() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("name"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLIFrameElement) SetName(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setName:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLIFrameElement/scrolling
func (d DOMHTMLIFrameElement) Scrolling() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("scrolling"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLIFrameElement) SetScrolling(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setScrolling:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLIFrameElement/src
func (d DOMHTMLIFrameElement) Src() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("src"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLIFrameElement) SetSrc(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setSrc:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLIFrameElement/width
func (d DOMHTMLIFrameElement) Width() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("width"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLIFrameElement) SetWidth(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setWidth:"), objc.String(value))
}
