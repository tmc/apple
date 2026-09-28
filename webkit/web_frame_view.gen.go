// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"sync"

	"github.com/tmc/apple/appkit"
	"github.com/tmc/apple/objc"
)

// The class instance for the [WebFrameView] class.
var (
	_WebFrameViewClass     WebFrameViewClass
	_WebFrameViewClassOnce sync.Once
)

func getWebFrameViewClass() WebFrameViewClass {
	_WebFrameViewClassOnce.Do(func() {
		_WebFrameViewClass = WebFrameViewClass{class: objc.GetClass("WebFrameView")}
	})
	return _WebFrameViewClass
}

// GetWebFrameViewClass returns the class object for WebFrameView.
func GetWebFrameViewClass() WebFrameViewClass {
	return getWebFrameViewClass()
}

type WebFrameViewClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (wc WebFrameViewClass) Class() objc.Class {
	return wc.class
}

// Alloc allocates memory for a new instance of the class.
func (wc WebFrameViewClass) Alloc() WebFrameView {
	rv := objc.Send[WebFrameView](objc.ID(wc.class), objc.Sel("alloc"))
	return rv
}

// [WebFrameView] objects and their subviews display the web content contained
// in a frame. You never create instances of [WebFrameView]
// directly—[WebView] objects create and manage a hierarchy of
// [WebFrameView] objects, one for each frame. [WebFrameView] objects use a
// scroll view whose document view conforms to the [WebDocumentView] protocol.
//
// # Getting the Web Frame
//
//   - [WebFrameView.WebFrame]: The web frame.
//
// # Getting Subviews
//
//   - [WebFrameView.DocumentView]: The subview that displays the web content.
//
// # Setting Scrolling Behavior
//
//   - [WebFrameView.AllowsScrolling]: A Boolean that indicates whether the frame view should allow users to scroll.
//   - [WebFrameView.SetAllowsScrolling]
//
// # Printing Views
//
//   - [WebFrameView.CanPrintHeadersAndFooters]: A Boolean value indicating whether the receiver can print headers and footers.
//   - [WebFrameView.DocumentViewShouldHandlePrint]: A Boolean value indicating whether the document view should handle a print operation.
//
// See: https://developer.apple.com/documentation/WebKit/WebFrameView
type WebFrameView struct {
	appkit.NSView
}

// WebFrameViewFromID constructs a [WebFrameView] from an objc.ID.
//
// [WebFrameView] objects and their subviews display the web content contained
// in a frame. You never create instances of [WebFrameView]
// directly—[WebView] objects create and manage a hierarchy of
// [WebFrameView] objects, one for each frame. [WebFrameView] objects use a
// scroll view whose document view conforms to the [WebDocumentView] protocol.
func WebFrameViewFromID(id objc.ID) WebFrameView {
	return WebFrameView{NSView: appkit.NSViewFromID(id)}
}

// NOTE: WebFrameView adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [WebFrameView] class.
//
// # Getting the Web Frame
//
//   - [IWebFrameView.WebFrame]: The web frame.
//
// # Getting Subviews
//
//   - [IWebFrameView.DocumentView]: The subview that displays the web content.
//
// # Setting Scrolling Behavior
//
//   - [IWebFrameView.AllowsScrolling]: A Boolean that indicates whether the frame view should allow users to scroll.
//   - [IWebFrameView.SetAllowsScrolling]
//
// # Printing Views
//
//   - [IWebFrameView.CanPrintHeadersAndFooters]: A Boolean value indicating whether the receiver can print headers and footers.
//   - [IWebFrameView.DocumentViewShouldHandlePrint]: A Boolean value indicating whether the document view should handle a print operation.
//
// See: https://developer.apple.com/documentation/WebKit/WebFrameView
type IWebFrameView interface {
	appkit.INSView

	// Topic: Getting the Web Frame

	// The web frame.
	WebFrame() IWebFrame

	// Topic: Getting Subviews

	// The subview that displays the web content.
	DocumentView() appkit.NSView

	// Topic: Setting Scrolling Behavior

	// A Boolean that indicates whether the frame view should allow users to scroll.
	AllowsScrolling() bool
	SetAllowsScrolling(value bool)

	// Topic: Printing Views

	// A Boolean value indicating whether the receiver can print headers and footers.
	CanPrintHeadersAndFooters() bool
	// A Boolean value indicating whether the document view should handle a print operation.
	DocumentViewShouldHandlePrint() bool
}

// Init initializes the instance.
func (w WebFrameView) Init() WebFrameView {
	rv := objc.Send[WebFrameView](w.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (w WebFrameView) Autorelease() WebFrameView {
	rv := objc.Send[WebFrameView](w.ID, objc.Sel("autorelease"))
	return rv
}

// NewWebFrameView creates a new WebFrameView instance.
func NewWebFrameView() WebFrameView {
	class := getWebFrameViewClass()
	rv := objc.Send[WebFrameView](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// The web frame.
//
// See: https://developer.apple.com/documentation/WebKit/WebFrameView/webFrame
func (w WebFrameView) WebFrame() IWebFrame {
	rv := objc.Send[objc.ID](w.ID, objc.Sel("webFrame"))
	return WebFrameFromID(objc.ID(rv))
}

// The subview that displays the web content.
//
// # Discussion
//
// Use [WebFrameView.AllowsScrolling] to enable scrolling of this view.
//
// See: https://developer.apple.com/documentation/WebKit/WebFrameView/documentView
func (w WebFrameView) DocumentView() appkit.NSView {
	rv := objc.Send[objc.ID](w.ID, objc.Sel("documentView"))
	return appkit.NSViewFromID(objc.ID(rv))
}

// A Boolean that indicates whether the frame view should allow users to
// scroll.
//
// # Discussion
//
// If true, scrolling is allowed; if false, it is not. If the frame contains a
// scrolling element, then that value is used as the default; otherwise, the
// default is true.
//
// See: https://developer.apple.com/documentation/WebKit/WebFrameView/allowsScrolling
func (w WebFrameView) AllowsScrolling() bool {
	rv := objc.Send[bool](w.ID, objc.Sel("allowsScrolling"))
	return rv
}
func (w WebFrameView) SetAllowsScrolling(value bool) {
	objc.Send[struct{}](w.ID, objc.Sel("setAllowsScrolling:"), value)
}

// A Boolean value indicating whether the receiver can print headers and
// footers.
//
// # Discussion
//
// true if the receiver can print headers and footers; otherwise, false.
//
// See: https://developer.apple.com/documentation/WebKit/WebFrameView/canPrintHeadersAndFooters
func (w WebFrameView) CanPrintHeadersAndFooters() bool {
	rv := objc.Send[bool](w.ID, objc.Sel("canPrintHeadersAndFooters"))
	return rv
}

// A Boolean value indicating whether the document view should handle a print
// operation.
//
// # Discussion
//
// If this method returns false, the application terminates its print
// operation and sends [printDocumentView()] to the web frame view.
//
// See: https://developer.apple.com/documentation/WebKit/WebFrameView/documentViewShouldHandlePrint
//
// [printDocumentView()]: https://developer.apple.com/documentation/WebKit/WebFrameView/printDocumentView()
func (w WebFrameView) DocumentViewShouldHandlePrint() bool {
	rv := objc.Send[bool](w.ID, objc.Sel("documentViewShouldHandlePrint"))
	return rv
}
