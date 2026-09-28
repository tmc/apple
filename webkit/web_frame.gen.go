// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/javascriptcore"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [WebFrame] class.
var (
	_WebFrameClass     WebFrameClass
	_WebFrameClassOnce sync.Once
)

func getWebFrameClass() WebFrameClass {
	_WebFrameClassOnce.Do(func() {
		_WebFrameClass = WebFrameClass{class: objc.GetClass("WebFrame")}
	})
	return _WebFrameClass
}

// GetWebFrameClass returns the class object for WebFrame.
func GetWebFrameClass() WebFrameClass {
	return getWebFrameClass()
}

type WebFrameClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (wc WebFrameClass) Class() objc.Class {
	return wc.class
}

// Alloc allocates memory for a new instance of the class.
func (wc WebFrameClass) Alloc() WebFrame {
	rv := objc.Send[WebFrame](objc.ID(wc.class), objc.Sel("alloc"))
	return rv
}

// A [WebFrame] object encapsulates the data displayed in a [WebFrameView]
// object. There is one [WebFrame] object per frame displayed in a [WebView].
// An entire webpage is represented by a hierarchy of [WebFrame] objects in
// which the root object is called the main frame.
//
// # Overview
//
// Each [WebFrame] also has a [WebDataSource] object that manages the loading
// of frame content. You use the [load(_:)] method to initiate an asynchronous
// client request which will create a provisional data source. The provisional
// data source will transition to a committed data source once any data has
// been received.
//
// There are some special, predefined, frame names that you can use when
// referring to or finding a [WebFrame]. Some of the predefined frame names
// are: “_self”, “_current”, “_parent”, and “_top.” See
// [findNamed(_:)] for a description of their meaning. Frame names may also be
// specified in the HTML source, or set by clients.
//
// However, the group name is an arbitrary identifier used to group related
// frames. For example, JavaScript running in a frame can access any other
// frame in the same group. It’s up to the application how it chooses to
// scope related frames.
//
// # Getting the Data Source
//
//   - [WebFrame.DataSource]: The committed data source.
//   - [WebFrame.ProvisionalDataSource]: The provisional data source, or `nil` if either a load request is not in progress or a load request has completed.
//
// # Getting Related Frames and Views
//
//   - [WebFrame.ParentFrame]: The web frame’s parent web frame.
//   - [WebFrame.ChildFrames]: The frames of the web frame’s immediate children.
//   - [WebFrame.FrameView]: The web frame’s view object.
//   - [WebFrame.WebView]: The view object that manages the web frame.
//
// # Finding Frames
//
//   - [WebFrame.Name]: The web frame’s name.
//
// # Getting DOM Objects
//
//   - [WebFrame.DOMDocument]: The web frame’s DOM document.
//   - [WebFrame.FrameElement]: The web view’s DOM frame element.
//   - [WebFrame.GlobalContext]: The global JavaScript execution context for bridging between the WebKit and JavaScriptCore C API.
//   - [WebFrame.JavaScriptContext]: The frame’s global JavaScript execution context.
//   - [WebFrame.WindowObject]: The JavaScript window object.
//
// See: https://developer.apple.com/documentation/WebKit/WebFrame
//
// [findNamed(_:)]: https://developer.apple.com/documentation/WebKit/WebFrame/findNamed(_:)
// [load(_:)]: https://developer.apple.com/documentation/WebKit/WebFrame/load(_:)-47p2s
type WebFrame struct {
	objectivec.Object
}

// WebFrameFromID constructs a [WebFrame] from an objc.ID.
//
// A [WebFrame] object encapsulates the data displayed in a [WebFrameView]
// object. There is one [WebFrame] object per frame displayed in a [WebView].
// An entire webpage is represented by a hierarchy of [WebFrame] objects in
// which the root object is called the main frame.
func WebFrameFromID(id objc.ID) WebFrame {
	return WebFrame{objectivec.Object{ID: id}}
}

// NOTE: WebFrame adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [WebFrame] class.
//
// # Getting the Data Source
//
//   - [IWebFrame.DataSource]: The committed data source.
//   - [IWebFrame.ProvisionalDataSource]: The provisional data source, or `nil` if either a load request is not in progress or a load request has completed.
//
// # Getting Related Frames and Views
//
//   - [IWebFrame.ParentFrame]: The web frame’s parent web frame.
//   - [IWebFrame.ChildFrames]: The frames of the web frame’s immediate children.
//   - [IWebFrame.FrameView]: The web frame’s view object.
//   - [IWebFrame.WebView]: The view object that manages the web frame.
//
// # Finding Frames
//
//   - [IWebFrame.Name]: The web frame’s name.
//
// # Getting DOM Objects
//
//   - [IWebFrame.DOMDocument]: The web frame’s DOM document.
//   - [IWebFrame.FrameElement]: The web view’s DOM frame element.
//   - [IWebFrame.GlobalContext]: The global JavaScript execution context for bridging between the WebKit and JavaScriptCore C API.
//   - [IWebFrame.JavaScriptContext]: The frame’s global JavaScript execution context.
//   - [IWebFrame.WindowObject]: The JavaScript window object.
//
// See: https://developer.apple.com/documentation/WebKit/WebFrame
type IWebFrame interface {
	objectivec.IObject

	// Topic: Getting the Data Source

	// The committed data source.
	DataSource() IWebDataSource
	// The provisional data source, or `nil` if either a load request is not in progress or a load request has completed.
	ProvisionalDataSource() IWebDataSource

	// Topic: Getting Related Frames and Views

	// The web frame’s parent web frame.
	ParentFrame() IWebFrame
	// The frames of the web frame’s immediate children.
	ChildFrames() foundation.INSArray
	// The web frame’s view object.
	FrameView() IWebFrameView
	// The view object that manages the web frame.
	WebView() IWebView

	// Topic: Finding Frames

	// The web frame’s name.
	Name() string

	// Topic: Getting DOM Objects

	// The web frame’s DOM document.
	DOMDocument() IDOMDocument
	// The web view’s DOM frame element.
	FrameElement() IDOMHTMLElement
	// The global JavaScript execution context for bridging between the WebKit and JavaScriptCore C API.
	GlobalContext() javascriptcore.JSGlobalContextRef
	// The frame’s global JavaScript execution context.
	JavaScriptContext() javascriptcore.JSContext
	// The JavaScript window object.
	WindowObject() IWebScriptObject
}

// Init initializes the instance.
func (w WebFrame) Init() WebFrame {
	rv := objc.Send[WebFrame](w.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (w WebFrame) Autorelease() WebFrame {
	rv := objc.Send[WebFrame](w.ID, objc.Sel("autorelease"))
	return rv
}

// NewWebFrame creates a new WebFrame instance.
func NewWebFrame() WebFrame {
	class := getWebFrameClass()
	rv := objc.Send[WebFrame](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// Initializes the receiver with a frame name, web frame view, and controlling
// web view.
//
// name: The frame name. Typically a custom name or `nil` (if none is specified). It
// would be inappropriate to use one of the predefined frame names described
// in [findNamed(_:)] as they have special meanings.
//
// view: The view that displays this web frame—the view associated with the
// receiver.
//
// webView: The parent view that manages the main frame and its children.
//
// # Return Value
//
// An initialized web frame.
//
// # Discussion
//
// Normally, you do not invoke this method directly. [WebView] objects
// automatically create the main frame and subsequent children when new
// content is loaded. Send a [load(_:)] message to the main frame of a
// [WebView] to load web content.
//
// This method is the designated initializer for the [WebFrame] class.
//
// See: https://developer.apple.com/documentation/WebKit/WebFrame/init(name:webFrameView:webView:)
//
// [findNamed(_:)]: https://developer.apple.com/documentation/WebKit/WebFrame/findNamed(_:)
// [load(_:)]: https://developer.apple.com/documentation/WebKit/WebFrame/load(_:)-47p2s
func NewWebFrameWithNameWebFrameViewWebView(name string, view IWebFrameView, webView IWebView) WebFrame {
	instance := getWebFrameClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithName:webFrameView:webView:"), objc.String(name), view, webView)
	return WebFrameFromID(rv)
}

// The committed data source.
//
// # Discussion
//
// `nil` if the provisional data source is not done loading.
//
// See: https://developer.apple.com/documentation/WebKit/WebFrame/dataSource
func (w WebFrame) DataSource() IWebDataSource {
	rv := objc.Send[objc.ID](w.ID, objc.Sel("dataSource"))
	return WebDataSourceFromID(objc.ID(rv))
}

// The provisional data source, or `nil` if either a load request is not in
// progress or a load request has completed.
//
// # Discussion
//
// Use the [load(_:)] method to initiate an asynchronous client request, which
// creates a provisional data source. The provisional data source transitions
// to a committed data source once any data is received.
//
// See: https://developer.apple.com/documentation/WebKit/WebFrame/provisionalDataSource
//
// [load(_:)]: https://developer.apple.com/documentation/WebKit/WebFrame/load(_:)-47p2s
func (w WebFrame) ProvisionalDataSource() IWebDataSource {
	rv := objc.Send[objc.ID](w.ID, objc.Sel("provisionalDataSource"))
	return WebDataSourceFromID(objc.ID(rv))
}

// The web frame’s parent web frame.
//
// See: https://developer.apple.com/documentation/WebKit/WebFrame/parent
func (w WebFrame) ParentFrame() IWebFrame {
	rv := objc.Send[objc.ID](w.ID, objc.Sel("parentFrame"))
	return WebFrameFromID(objc.ID(rv))
}

// The frames of the web frame’s immediate children.
//
// # Discussion
//
// Each child web frame is an instance of [WebFrame] and corresponds to an
// HTML frameset or `iframe` element.
//
// See: https://developer.apple.com/documentation/WebKit/WebFrame/childFrames
func (w WebFrame) ChildFrames() foundation.INSArray {
	rv := objc.Send[objc.ID](w.ID, objc.Sel("childFrames"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// The web frame’s view object.
//
// See: https://developer.apple.com/documentation/WebKit/WebFrame/frameView
func (w WebFrame) FrameView() IWebFrameView {
	rv := objc.Send[objc.ID](w.ID, objc.Sel("frameView"))
	return WebFrameViewFromID(objc.ID(rv))
}

// The view object that manages the web frame.
//
// See: https://developer.apple.com/documentation/WebKit/WebFrame/webView
func (w WebFrame) WebView() IWebView {
	rv := objc.Send[objc.ID](w.ID, objc.Sel("webView"))
	return WebViewFromID(objc.ID(rv))
}

// The web frame’s name.
//
// See: https://developer.apple.com/documentation/WebKit/WebFrame/name
func (w WebFrame) Name() string {
	rv := objc.Send[objc.ID](w.ID, objc.Sel("name"))
	return foundation.NSStringFromID(rv).String()
}

// The web frame’s DOM document.
//
// # Discussion
//
// `nil` if the receiver doesn’t have a DOM document; for example, if it’s
// a standalone image.
//
// See: https://developer.apple.com/documentation/WebKit/WebFrame/domDocument
func (w WebFrame) DOMDocument() IDOMDocument {
	rv := objc.Send[objc.ID](w.ID, objc.Sel("DOMDocument"))
	return DOMDocumentFromID(objc.ID(rv))
}

// The web view’s DOM frame element.
//
// See: https://developer.apple.com/documentation/WebKit/WebFrame/frameElement
func (w WebFrame) FrameElement() IDOMHTMLElement {
	rv := objc.Send[objc.ID](w.ID, objc.Sel("frameElement"))
	return DOMHTMLElementFromID(objc.ID(rv))
}

// The global JavaScript execution context for bridging between the WebKit and
// JavaScriptCore C API.
//
// See: https://developer.apple.com/documentation/WebKit/WebFrame/globalContext
func (w WebFrame) GlobalContext() javascriptcore.JSGlobalContextRef {
	rv := objc.Send[javascriptcore.JSGlobalContextRef](w.ID, objc.Sel("globalContext"))
	return javascriptcore.JSGlobalContextRef(rv)
}

// The frame’s global JavaScript execution context.
//
// # Discussion
//
// Use this method to bridge between the WebKit and Objective-C JavaScriptCore
// API.
//
// See: https://developer.apple.com/documentation/WebKit/WebFrame/javaScriptContext
func (w WebFrame) JavaScriptContext() javascriptcore.JSContext {
	rv := objc.Send[objc.ID](w.ID, objc.Sel("javaScriptContext"))
	return javascriptcore.JSContextFromID(objc.ID(rv))
}

// The JavaScript window object.
//
// See: https://developer.apple.com/documentation/WebKit/WebFrame/windowObject
func (w WebFrame) WindowObject() IWebScriptObject {
	rv := objc.Send[objc.ID](w.ID, objc.Sel("windowObject"))
	return WebScriptObjectFromID(objc.ID(rv))
}
