// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
)

// The class instance for the [DOMHTMLFrameElement] class.
var (
	_DOMHTMLFrameElementClass     DOMHTMLFrameElementClass
	_DOMHTMLFrameElementClassOnce sync.Once
)

func getDOMHTMLFrameElementClass() DOMHTMLFrameElementClass {
	_DOMHTMLFrameElementClassOnce.Do(func() {
		_DOMHTMLFrameElementClass = DOMHTMLFrameElementClass{class: objc.GetClass("DOMHTMLFrameElement")}
	})
	return _DOMHTMLFrameElementClass
}

// GetDOMHTMLFrameElementClass returns the class object for DOMHTMLFrameElement.
func GetDOMHTMLFrameElementClass() DOMHTMLFrameElementClass {
	return getDOMHTMLFrameElementClass()
}

type DOMHTMLFrameElementClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DOMHTMLFrameElementClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DOMHTMLFrameElementClass) Alloc() DOMHTMLFrameElement {
	rv := objc.Send[DOMHTMLFrameElement](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Instance Properties
//
//   - [DOMHTMLFrameElement.ContentDocument]
//   - [DOMHTMLFrameElement.ContentFrame]: The content frame of the element.
//   - [DOMHTMLFrameElement.ContentWindow]
//   - [DOMHTMLFrameElement.FrameBorder]
//   - [DOMHTMLFrameElement.SetFrameBorder]
//   - [DOMHTMLFrameElement.Height]
//   - [DOMHTMLFrameElement.Location]
//   - [DOMHTMLFrameElement.SetLocation]
//   - [DOMHTMLFrameElement.LongDesc]
//   - [DOMHTMLFrameElement.SetLongDesc]
//   - [DOMHTMLFrameElement.MarginHeight]
//   - [DOMHTMLFrameElement.SetMarginHeight]
//   - [DOMHTMLFrameElement.MarginWidth]
//   - [DOMHTMLFrameElement.SetMarginWidth]
//   - [DOMHTMLFrameElement.Name]
//   - [DOMHTMLFrameElement.SetName]
//   - [DOMHTMLFrameElement.NoResize]
//   - [DOMHTMLFrameElement.SetNoResize]
//   - [DOMHTMLFrameElement.Scrolling]
//   - [DOMHTMLFrameElement.SetScrolling]
//   - [DOMHTMLFrameElement.Src]
//   - [DOMHTMLFrameElement.SetSrc]
//   - [DOMHTMLFrameElement.Width]
//
// See: https://developer.apple.com/documentation/WebKit/DOMHTMLFrameElement
type DOMHTMLFrameElement struct {
	DOMHTMLElement
}

// DOMHTMLFrameElementFromID constructs a [DOMHTMLFrameElement] from an objc.ID.
func DOMHTMLFrameElementFromID(id objc.ID) DOMHTMLFrameElement {
	return DOMHTMLFrameElement{DOMHTMLElement: DOMHTMLElementFromID(id)}
}

// NOTE: DOMHTMLFrameElement adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [DOMHTMLFrameElement] class.
//
// # Instance Properties
//
//   - [IDOMHTMLFrameElement.ContentDocument]
//   - [IDOMHTMLFrameElement.ContentFrame]: The content frame of the element.
//   - [IDOMHTMLFrameElement.ContentWindow]
//   - [IDOMHTMLFrameElement.FrameBorder]
//   - [IDOMHTMLFrameElement.SetFrameBorder]
//   - [IDOMHTMLFrameElement.Height]
//   - [IDOMHTMLFrameElement.Location]
//   - [IDOMHTMLFrameElement.SetLocation]
//   - [IDOMHTMLFrameElement.LongDesc]
//   - [IDOMHTMLFrameElement.SetLongDesc]
//   - [IDOMHTMLFrameElement.MarginHeight]
//   - [IDOMHTMLFrameElement.SetMarginHeight]
//   - [IDOMHTMLFrameElement.MarginWidth]
//   - [IDOMHTMLFrameElement.SetMarginWidth]
//   - [IDOMHTMLFrameElement.Name]
//   - [IDOMHTMLFrameElement.SetName]
//   - [IDOMHTMLFrameElement.NoResize]
//   - [IDOMHTMLFrameElement.SetNoResize]
//   - [IDOMHTMLFrameElement.Scrolling]
//   - [IDOMHTMLFrameElement.SetScrolling]
//   - [IDOMHTMLFrameElement.Src]
//   - [IDOMHTMLFrameElement.SetSrc]
//   - [IDOMHTMLFrameElement.Width]
//
// See: https://developer.apple.com/documentation/WebKit/DOMHTMLFrameElement
type IDOMHTMLFrameElement interface {
	IDOMHTMLElement

	// Topic: Instance Properties

	ContentDocument() IDOMDocument
	// The content frame of the element.
	ContentFrame() IWebFrame
	ContentWindow() IDOMAbstractView
	FrameBorder() string
	SetFrameBorder(value string)
	Height() int32
	Location() string
	SetLocation(value string)
	LongDesc() string
	SetLongDesc(value string)
	MarginHeight() string
	SetMarginHeight(value string)
	MarginWidth() string
	SetMarginWidth(value string)
	Name() string
	SetName(value string)
	NoResize() bool
	SetNoResize(value bool)
	Scrolling() string
	SetScrolling(value string)
	Src() string
	SetSrc(value string)
	Width() int32
}

// Init initializes the instance.
func (d DOMHTMLFrameElement) Init() DOMHTMLFrameElement {
	rv := objc.Send[DOMHTMLFrameElement](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DOMHTMLFrameElement) Autorelease() DOMHTMLFrameElement {
	rv := objc.Send[DOMHTMLFrameElement](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDOMHTMLFrameElement creates a new DOMHTMLFrameElement instance.
func NewDOMHTMLFrameElement() DOMHTMLFrameElement {
	class := getDOMHTMLFrameElementClass()
	rv := objc.Send[DOMHTMLFrameElement](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLFrameElement/contentDocument
func (d DOMHTMLFrameElement) ContentDocument() IDOMDocument {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("contentDocument"))
	return DOMDocumentFromID(objc.ID(rv))
}

// The content frame of the element.
//
// See: https://developer.apple.com/documentation/WebKit/DOMHTMLFrameElement/contentFrame
func (d DOMHTMLFrameElement) ContentFrame() IWebFrame {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("contentFrame"))
	return WebFrameFromID(objc.ID(rv))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLFrameElement/contentWindow
func (d DOMHTMLFrameElement) ContentWindow() IDOMAbstractView {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("contentWindow"))
	return DOMAbstractViewFromID(objc.ID(rv))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLFrameElement/frameBorder
func (d DOMHTMLFrameElement) FrameBorder() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("frameBorder"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLFrameElement) SetFrameBorder(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setFrameBorder:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLFrameElement/height
func (d DOMHTMLFrameElement) Height() int32 {
	rv := objc.Send[int32](d.ID, objc.Sel("height"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLFrameElement/location
func (d DOMHTMLFrameElement) Location() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("location"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLFrameElement) SetLocation(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setLocation:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLFrameElement/longDesc
func (d DOMHTMLFrameElement) LongDesc() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("longDesc"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLFrameElement) SetLongDesc(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setLongDesc:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLFrameElement/marginHeight
func (d DOMHTMLFrameElement) MarginHeight() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("marginHeight"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLFrameElement) SetMarginHeight(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setMarginHeight:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLFrameElement/marginWidth
func (d DOMHTMLFrameElement) MarginWidth() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("marginWidth"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLFrameElement) SetMarginWidth(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setMarginWidth:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLFrameElement/name
func (d DOMHTMLFrameElement) Name() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("name"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLFrameElement) SetName(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setName:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLFrameElement/noResize
func (d DOMHTMLFrameElement) NoResize() bool {
	rv := objc.Send[bool](d.ID, objc.Sel("noResize"))
	return rv
}
func (d DOMHTMLFrameElement) SetNoResize(value bool) {
	objc.Send[struct{}](d.ID, objc.Sel("setNoResize:"), value)
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLFrameElement/scrolling
func (d DOMHTMLFrameElement) Scrolling() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("scrolling"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLFrameElement) SetScrolling(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setScrolling:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLFrameElement/src
func (d DOMHTMLFrameElement) Src() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("src"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLFrameElement) SetSrc(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setSrc:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLFrameElement/width
func (d DOMHTMLFrameElement) Width() int32 {
	rv := objc.Send[int32](d.ID, objc.Sel("width"))
	return rv
}
