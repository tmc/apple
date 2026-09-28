// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"github.com/tmc/apple/appkit"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// This protocol is adopted by the document view of a [WebFrameView]. You can extend WebKit to support additional MIME types by implementing your own document view and document representation classes to render data for specific MIME types. You register those classes using the WebFrame [registerClass(_:representationClass:forMIMEType:)](<https://developer.apple.com/documentation/WebKit/WebView-swift.class/registerClass(_:representationClass:forMIMEType:)>) method. Classes that adopt this protocol are expected to be subclasses of [NSView].
//
// See: https://developer.apple.com/documentation/WebKit/WebDocumentView
type WebDocumentView interface {
	objectivec.IObject

	// Invoked when the data source for this document has been changed.
	//
	// See: https://developer.apple.com/documentation/WebKit/WebDocumentView/setDataSource(_:)
	SetDataSource(dataSource IWebDataSource)

	// Invoked when additional data has been received.
	//
	// See: https://developer.apple.com/documentation/WebKit/WebDocumentView/dataSourceUpdated(_:)
	DataSourceUpdated(dataSource IWebDataSource)

	// Sets whether or not the receiver should change its layout.
	//
	// See: https://developer.apple.com/documentation/WebKit/WebDocumentView/setNeedsLayout(_:)
	SetNeedsLayout(flag bool)

	// Invoked when the receiver should change its layout immediately.
	//
	// See: https://developer.apple.com/documentation/WebKit/WebDocumentView/layout()
	Layout()

	// Invoked when a web view’s host window is set.
	//
	// See: https://developer.apple.com/documentation/WebKit/WebDocumentView/viewDidMoveToHostWindow()
	ViewDidMoveToHostWindow()

	// Invoked when a web view’s host window is about to change.
	//
	// See: https://developer.apple.com/documentation/WebKit/WebDocumentView/viewWillMove(toHostWindow:)
	ViewWillMoveToHostWindow(hostWindow appkit.NSWindow)
}

// WebDocumentViewObject wraps an existing Objective-C object that conforms to the WebDocumentView protocol.
type WebDocumentViewObject struct {
	objectivec.Object
}

func (o WebDocumentViewObject) BaseObject() objectivec.Object {
	return o.Object
}

// WebDocumentViewObjectFromID constructs a [WebDocumentViewObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func WebDocumentViewObjectFromID(id objc.ID) WebDocumentViewObject {
	return WebDocumentViewObject{
		Object: objectivec.ObjectFromID(id),
	}
}

// Invoked when the data source for this document has been changed.
//
// dataSource: The new data source for the document.
//
// See: https://developer.apple.com/documentation/WebKit/WebDocumentView/setDataSource(_:)
func (o WebDocumentViewObject) SetDataSource(dataSource IWebDataSource) {
	objc.Send[struct{}](o.ID, objc.Sel("setDataSource:"), dataSource)
}

// Invoked when additional data has been received.
//
// dataSource: The source of the new data.
//
// See: https://developer.apple.com/documentation/WebKit/WebDocumentView/dataSourceUpdated(_:)
func (o WebDocumentViewObject) DataSourceUpdated(dataSource IWebDataSource) {
	objc.Send[struct{}](o.ID, objc.Sel("dataSourceUpdated:"), dataSource)
}

// Sets whether or not the receiver should change its layout.
//
// flag: Sets whether the receiver needs to update its layout in the next call to
// its [draw(_:)] method.
//
// # Discussion
//
// A view conforming to this protocol should store the most recent value of
// this flag in an internal variable. Then, in its drawRect method, if the
// most recent value of this flag was true, it should invoke [Layout] and
// reset the internal variable before updating the contents of the view.
//
// See: https://developer.apple.com/documentation/WebKit/WebDocumentView/setNeedsLayout(_:)
//
// [draw(_:)]: https://developer.apple.com/documentation/AppKit/NSView/draw(_:)
func (o WebDocumentViewObject) SetNeedsLayout(flag bool) {
	objc.Send[struct{}](o.ID, objc.Sel("setNeedsLayout:"), flag)
}

// Invoked when the receiver should change its layout immediately.
//
// # Discussion
//
// This message is sent to the view as a hint to perform any calculations and
// update rendering information. For example, at a minimum, the receiver might
// set the frame rectangle. This method should not perform any drawing
// operations.
//
// See: https://developer.apple.com/documentation/WebKit/WebDocumentView/layout()
func (o WebDocumentViewObject) Layout() {
	objc.Send[struct{}](o.ID, objc.Sel("layout"))
}

// Invoked when a web view’s host window is set.
//
// See: https://developer.apple.com/documentation/WebKit/WebDocumentView/viewDidMoveToHostWindow()
func (o WebDocumentViewObject) ViewDidMoveToHostWindow() {
	objc.Send[struct{}](o.ID, objc.Sel("viewDidMoveToHostWindow"))
}

// Invoked when a web view’s host window is about to change.
//
// hostWindow: The new host window for the view.
//
// See: https://developer.apple.com/documentation/WebKit/WebDocumentView/viewWillMove(toHostWindow:)
func (o WebDocumentViewObject) ViewWillMoveToHostWindow(hostWindow appkit.NSWindow) {
	objc.Send[struct{}](o.ID, objc.Sel("viewWillMoveToHostWindow:"), hostWindow)
}
