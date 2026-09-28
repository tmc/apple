// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"fmt"

	"github.com/tmc/apple/appkit"
	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

var _ = fmt.Sprintf

// Web view user interface delegates implement this protocol to control the opening of new windows, augment the behavior of default menu items displayed when the user clicks elements, and perform other user interface–related tasks. These methods can be invoked as a result of handling JavaScript or other plug-in content. Delegates that display more than one web view per window, for example, need to implement some of these methods to handle that case. The default implementation assumes one window per web view, so non-conventional user interfaces might implement a user interface delegate.
//
// See: https://developer.apple.com/documentation/WebKit/WebUIDelegate
type WebUIDelegate interface {
	objectivec.IObject

	// Returns a web view window’s content rectangle.
	//
	// See: https://developer.apple.com/documentation/WebKit/WebUIDelegate/webViewContentRect:
	WebViewContentRect(sender IWebView) corefoundation.CGRect

	// Displays a JavaScript alert panel.
	//
	// See: https://developer.apple.com/documentation/WebKit/WebUIDelegate/webView:runJavaScriptAlertPanelWithMessage:
	WebViewRunJavaScriptAlertPanelWithMessage(sender IWebView, message string)

	// Displays a JavaScript confirm panel.
	//
	// See: https://developer.apple.com/documentation/WebKit/WebUIDelegate/webView:runJavaScriptConfirmPanelWithMessage:
	WebViewRunJavaScriptConfirmPanelWithMessage(sender IWebView, message string) bool

	// Displays a JavaScript text input panel and returns the entered text.
	//
	// See: https://developer.apple.com/documentation/WebKit/WebUIDelegate/webView:runJavaScriptTextInputPanelWithPrompt:defaultText:
	WebViewRunJavaScriptTextInputPanelWithPromptDefaultText(sender IWebView, prompt string, defaultText string) string

	// Sets the window’s content view frame to the specified content rectangle.
	//
	// See: https://developer.apple.com/documentation/WebKit/WebUIDelegate/webView:setContentRect:
	WebViewSetContentRect(sender IWebView, frame corefoundation.CGRect)
}

// WebUIDelegateObject wraps an existing Objective-C object that conforms to the WebUIDelegate protocol.
type WebUIDelegateObject struct {
	objectivec.Object
}

func (o WebUIDelegateObject) BaseObject() objectivec.Object {
	return o.Object
}

// WebUIDelegateObjectFromID constructs a [WebUIDelegateObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func WebUIDelegateObjectFromID(id objc.ID) WebUIDelegateObject {
	return WebUIDelegateObject{
		Object: objectivec.ObjectFromID(id),
	}
}

// Returns a web view window’s content rectangle.
//
// sender: The web view that sent the message.
//
// # Return Value
//
// The content rectangle of the window that contains the web view.
//
// # Discussion
//
// The content view is the highest accessible [NSView] object in the view
// hierarchy displayed in the window. A web view invokes this method instead
// of setting the content view’s frame directly, allowing delegates to alter
// the size that is returned.
//
// See: https://developer.apple.com/documentation/WebKit/WebUIDelegate/webViewContentRect:
//
// [NSView]: https://developer.apple.com/documentation/AppKit/NSView
func (o WebUIDelegateObject) WebViewContentRect(sender IWebView) corefoundation.CGRect {
	rv := objc.Send[corefoundation.CGRect](o.ID, objc.Sel("webViewContentRect:"), sender)
	return rv
}

// Displays a JavaScript alert panel.
//
// sender: The web view that sent the message.
//
// message: The message to display in the alert panel.
//
// # Discussion
//
// This method is used to display a panel when JavaScript code calls `alert`.
// Delegates should visually indicate that this panel comes from JavaScript.
// The panel should have, for example, a single OK button. No action is taken
// if you do not implement this method.
//
// See: https://developer.apple.com/documentation/WebKit/WebUIDelegate/webView:runJavaScriptAlertPanelWithMessage:
func (o WebUIDelegateObject) WebViewRunJavaScriptAlertPanelWithMessage(sender IWebView, message string) {
	objc.Send[struct{}](o.ID, objc.Sel("webView:runJavaScriptAlertPanelWithMessage:"), sender, objc.String(message))
}

// Displays a JavaScript confirm panel.
//
// sender: The web view that sent the message.
//
// message: The message to display in the confirmation panel.
//
// # Discussion
//
// This method is used to display a confirmation panel when JavaScript code
// calls `confirm`. It returns true if confirmed, false otherwise. Delegates
// should visually indicate that this panel comes from JavaScript. The panel
// should have, for example, an OK and Cancel button. No action is taken if
// you do not implement this method.
//
// See: https://developer.apple.com/documentation/WebKit/WebUIDelegate/webView:runJavaScriptConfirmPanelWithMessage:
func (o WebUIDelegateObject) WebViewRunJavaScriptConfirmPanelWithMessage(sender IWebView, message string) bool {
	rv := objc.Send[bool](o.ID, objc.Sel("webView:runJavaScriptConfirmPanelWithMessage:"), sender, objc.String(message))
	return rv
}

// Displays a JavaScript text input panel and returns the entered text.
//
// sender: The web view that sent the message.
//
// prompt: The message to display in the text input panel.
//
// defaultText: Default placeholder text to display in the text field.
//
// # Discussion
//
// This method is used to provide an alternative prompt panel when JavaScript
// code calls `prompt`. Delegates should visually indicate that this panel
// comes from JavaScript. The panel should have an OK and Cancel button, and
// an editable text field. If you do not implement this method, a JavaScript
// text input panel is displayed.
//
// See: https://developer.apple.com/documentation/WebKit/WebUIDelegate/webView:runJavaScriptTextInputPanelWithPrompt:defaultText:
func (o WebUIDelegateObject) WebViewRunJavaScriptTextInputPanelWithPromptDefaultText(sender IWebView, prompt string, defaultText string) string {
	rv := objc.Send[objc.ID](o.ID, objc.Sel("webView:runJavaScriptTextInputPanelWithPrompt:defaultText:"), sender, objc.String(prompt), objc.String(defaultText))
	return foundation.NSStringFromID(rv).String()
}

// Sets the window’s content view frame to the specified content rectangle.
//
// sender: The web view that sent the message.
//
// frame: The location and size of the window’s content area.
//
// # Discussion
//
// The content view is the highest accessible [NSView] object in the view
// hierarchy displayed in the window. A web view invokes this method instead
// of setting the content view’s frame directly, allowing delegates to
// augment the behavior by, for example, avoiding auto-saving of the size.
//
// If this method is not implemented by the delegate, then [WebViewSetFrame]
// is invoked with the rectangle returned by sending the [NSWindow] method
// [frameRect(forContentRect:styleMask:)] to the window.
//
// See: https://developer.apple.com/documentation/WebKit/WebUIDelegate/webView:setContentRect:
//
// [NSView]: https://developer.apple.com/documentation/AppKit/NSView
// [frameRect(forContentRect:styleMask:)]: https://developer.apple.com/documentation/AppKit/NSWindow/frameRect(forContentRect:styleMask:)
func (o WebUIDelegateObject) WebViewSetContentRect(sender IWebView, frame corefoundation.CGRect) {
	objc.Send[struct{}](o.ID, objc.Sel("webView:setContentRect:"), sender, frame)
}

// Creates a modal window containing a web view that loads the specified
// request.
//
// sender: The web view that sent the message.
//
// request: The request to load.
//
// # Return Value
//
// The web view that is loading the specified request.
//
// # Discussion
//
// This method is invoked when JavaScript calls `window.ShowModalDialog()`. It
// should create a new modal window containing the web view and initially hide
// the window. The [WebViewRunModal] message is sent to the delegate to
// display the web view.
//
// See: https://developer.apple.com/documentation/WebKit/WebUIDelegate/webView(_:createWebViewModalDialogWith:)
func (o WebUIDelegateObject) WebViewCreateWebViewModalDialogWithRequest(sender IWebView, request foundation.NSURLRequest) IWebView {
	rv := objc.Send[objc.ID](o.ID, objc.Sel("webView:createWebViewModalDialogWithRequest:"), sender, request)
	return WebViewFromID(rv)
}

// Displays a web view in a modal window.
//
// sender: The web view that sent the message.
//
// # Discussion
//
// This method should display and order front a modal window containing the
// specified web view. This method is invoked after the
// [WebViewCreateWebViewModalDialogWithRequest] method is used to create a new
// window.
//
// See: https://developer.apple.com/documentation/WebKit/WebUIDelegate/webViewRunModal(_:)
func (o WebUIDelegateObject) WebViewRunModal(sender IWebView) {
	objc.Send[struct{}](o.ID, objc.Sel("webViewRunModal:"), sender)
}

// Creates a window containing a web view to load the specified request.
//
// sender: The web view that sent the message.
//
// request: The request to load.
//
// # Return Value
//
// The web view that is loading the request.
//
// # Discussion
//
// This method should begin loading the content for the specified request by
// sending [load(_:)] to its main frame. The new window should initially be
// hidden. Later, a [WebViewShow] message is sent to the delegate of the new
// web view. By default, this method returns `nil`.
//
// See: https://developer.apple.com/documentation/WebKit/WebUIDelegate/webView(_:createWebViewWith:)
//
// [load(_:)]: https://developer.apple.com/documentation/WebKit/WebFrame/load(_:)-47p2s
func (o WebUIDelegateObject) WebViewCreateWebViewWithRequest(sender IWebView, request foundation.NSURLRequest) IWebView {
	rv := objc.Send[objc.ID](o.ID, objc.Sel("webView:createWebViewWithRequest:"), sender, request)
	return WebViewFromID(rv)
}

// Closes a web view in a window.
//
// sender: The web view that sent the message.
//
// # Discussion
//
// If you display multiple web views in a window then you might want to close
// only `sender` in your implementation. By default, this method sends the
// [close()] method to the [NSWindow] object that contains `sender`.
//
// See: https://developer.apple.com/documentation/WebKit/WebUIDelegate/webViewClose(_:)
//
// [NSWindow]: https://developer.apple.com/documentation/AppKit/NSWindow
// [close()]: https://developer.apple.com/documentation/AppKit/NSWindow/close()
func (o WebUIDelegateObject) WebViewClose(sender IWebView) {
	objc.Send[struct{}](o.ID, objc.Sel("webViewClose:"), sender)
}

// Returns a Boolean value indicating whether a web view’s window can be
// resized.
//
// sender: The web view that sent the message.
//
// # Return Value
//
// true if the web view’s window can be resized; otherwise, false.
//
// # Discussion
//
// If you display multiple web views in a window then your user interface
// delegate should implement this method to handle this special case.
//
// See: https://developer.apple.com/documentation/WebKit/WebUIDelegate/webViewIsResizable(_:)
func (o WebUIDelegateObject) WebViewIsResizable(sender IWebView) bool {
	rv := objc.Send[bool](o.ID, objc.Sel("webViewIsResizable:"), sender)
	return rv
}

// Sets whether a web view’s window can be resized.
//
// sender: The web view that sent the message.
//
// resizable: If true, the web view’s window can be resized; if false, the window is
// not resizable.
//
// # Discussion
//
// By default, this method sets the window containing a web view to be
// resizable. If you display multiple web views in a window then your user
// interface delegate should implement this method to handle this special
// case. If you do not implement this method, the [NSWindow] method
// [showsResizeIndicator] is sent to the window that contains `sender`.
//
// See: https://developer.apple.com/documentation/WebKit/WebUIDelegate/webView(_:setResizable:)
//
// [showsResizeIndicator]: https://developer.apple.com/documentation/AppKit/NSWindow/showsResizeIndicator
func (o WebUIDelegateObject) WebViewSetResizable(sender IWebView, resizable bool) {
	objc.Send[struct{}](o.ID, objc.Sel("webView:setResizable:"), sender, resizable)
}

// Sets the frame rectangle of a web view’s window to the specified frame
// size.
//
// sender: The web view that sent the message.
//
// frame: The frame size.
//
// # Discussion
//
// The sender invokes this method instead of setting the window’s frame
// directly, allowing delegates to augment the behavior by, for example,
// saving the original window size before resizing as a result of JavaScript
// running. If you do not implement this method, the [NSWindow] method
// [setFrame(_:display:)] is sent to the window that contains `sender`, with
// true passed as the display argument.
//
// See: https://developer.apple.com/documentation/WebKit/WebUIDelegate/webView(_:setFrame:)
//
// [setFrame(_:display:)]: https://developer.apple.com/documentation/AppKit/NSWindow/setFrame(_:display:)
func (o WebUIDelegateObject) WebViewSetFrame(sender IWebView, frame corefoundation.CGRect) {
	objc.Send[struct{}](o.ID, objc.Sel("webView:setFrame:"), sender, frame)
}

// Returns the frame rectangle of a web view’s window.
//
// sender: The web view that sent the message.
//
// # Return Value
//
// The frame rectangle of the web view’s window.
//
// See: https://developer.apple.com/documentation/WebKit/WebUIDelegate/webViewFrame(_:)
func (o WebUIDelegateObject) WebViewFrame(sender IWebView) corefoundation.CGRect {
	rv := objc.Send[corefoundation.CGRect](o.ID, objc.Sel("webViewFrame:"), sender)
	return rv
}

// Brings a web view’s window to the front and makes it the active window.
//
// sender: The web view that sent the message.
//
// # Discussion
//
// By default, this method brings a web view’s window into focus. If you
// display multiple web views in a window then you might also want to focus
// the input on `sender`, using [WebViewMakeFirstResponder].
//
// See: https://developer.apple.com/documentation/WebKit/WebUIDelegate/webViewFocus(_:)
func (o WebUIDelegateObject) WebViewFocus(sender IWebView) {
	objc.Send[struct{}](o.ID, objc.Sel("webViewFocus:"), sender)
}

// Relinquishes focus on a web view’s window.
//
// sender: The web view that sent the message.
//
// # Discussion
//
// This method releases focus for the entire window. If you display multiple
// web views in a window, you might instead want to change the input focus to
// another view, using the [WebViewMakeFirstResponder] method.
//
// See: https://developer.apple.com/documentation/WebKit/WebUIDelegate/webViewUnfocus(_:)
func (o WebUIDelegateObject) WebViewUnfocus(sender IWebView) {
	objc.Send[struct{}](o.ID, objc.Sel("webViewUnfocus:"), sender)
}

// Displays a web view’s window and moves it to the front.
//
// sender: The web view that sent the message.
//
// # Discussion
//
// This method is typically used after a call to
// [WebViewCreateWebViewWithRequest], which creates a new window. The new
// window is not ordered to the front (or even shown) unless you implement
// this method.
//
// See: https://developer.apple.com/documentation/WebKit/WebUIDelegate/webViewShow(_:)
func (o WebUIDelegateObject) WebViewShow(sender IWebView) {
	objc.Send[struct{}](o.ID, objc.Sel("webViewShow:"), sender)
}

// Returns the first responder of the web view’s window.
//
// sender: The web view that sent the message.
//
// # Return Value
//
// The view or subview that currently has the input focus. It can return `nil`
// or the default first responder if the sender is not attached to a window or
// if another view (not in the window) has the focus.
//
// See: https://developer.apple.com/documentation/WebKit/WebUIDelegate/webViewFirstResponder(_:)
func (o WebUIDelegateObject) WebViewFirstResponder(sender IWebView) appkit.NSResponder {
	rv := objc.Send[objc.ID](o.ID, objc.Sel("webViewFirstResponder:"), sender)
	return appkit.NSResponderFromID(rv)
}

// Sets the first responder of a web view’s window to the specified view.
//
// sender: The web view that sent the message.
//
// responder: A view in the web view’s hierarchy.
//
// # Discussion
//
// You can ignore this message if `sender` is not yet attached to a window.
//
// See: https://developer.apple.com/documentation/WebKit/WebUIDelegate/webView(_:makeFirstResponder:)
func (o WebUIDelegateObject) WebViewMakeFirstResponder(sender IWebView, responder appkit.NSResponder) {
	objc.Send[struct{}](o.ID, objc.Sel("webView:makeFirstResponder:"), sender, responder)
}

// Updates information about the element the user is mousing over.
//
// sender: The web view that sent the message.
//
// elementInformation: A dictionary that describes the element under the mouse, or `nil`. See
// “Constants” in [WebView] for information about the key-value pairs in
// this dictionary.
//
// modifierFlags: An integer bit field that indicates the modifier keys in effect during the
// event. See “Modifier Flags” in [NSEvent] for information about possible
// modifiers. Note that this parameter was changed from an `unsigned int` to
// an [NSUInteger] in OS X v10.5.
//
// See: https://developer.apple.com/documentation/WebKit/WebUIDelegate/webView(_:mouseDidMoveOverElement:modifierFlags:)
//
// [NSEvent]: https://developer.apple.com/documentation/AppKit/NSEvent
func (o WebUIDelegateObject) WebViewMouseDidMoveOverElementModifierFlags(sender IWebView, elementInformation foundation.INSDictionary, modifierFlags uint) {
	objc.Send[struct{}](o.ID, objc.Sel("webView:mouseDidMoveOverElement:modifierFlags:"), sender, elementInformation, modifierFlags)
}

// Returns menu items to display in an element’s contextual menu.
//
// sender: The web view that sent the message.
//
// element: A dictionary that describes the element that was clicked. See
// “Constants” in [WebView] for information about the key-value pairs in
// this dictionary.
//
// defaultMenuItems: The menu items included by default in the element’s contextual menu. See
// [Menu Item Tags] for values you can use to differentiate among specific
// menu items.
//
// # Return Value
//
// An array of menu items to display in the element’s contextual menu.
//
// # Discussion
//
// This method is invoked every time the user clicks the right mouse button,
// or control-clicks, on an element to reveal a contextual menu. The receiver
// typically returns a modified copy of the default menu items dictionary,
// adding and removing menu items as appropriate for this type of element. You
// can use this mechanism to remove items that are not appropriate for a
// particular environment or task, such as saving files to the desktop in a
// web kiosk. You do not need to set the actions and targets of the default
// items.
//
// See: https://developer.apple.com/documentation/WebKit/WebUIDelegate/webView(_:contextMenuItemsForElement:defaultMenuItems:)
//
// [Menu Item Tags]: https://developer.apple.com/documentation/WebKit/menu-item-tags
func (o WebUIDelegateObject) WebViewContextMenuItemsForElementDefaultMenuItems(sender IWebView, element foundation.INSDictionary, defaultMenuItems foundation.INSArray) foundation.INSArray {
	rv := objc.Send[objc.ID](o.ID, objc.Sel("webView:contextMenuItemsForElement:defaultMenuItems:"), sender, element, defaultMenuItems)
	return foundation.NSArrayFromID(rv)
}

// Displays a JavaScript alert panel containing the specified message.
//
// sender: The web view that sent the message.
//
// message: The message to display in the alert panel.
//
// frame: The web frame whose JavaScript initiated this call.
//
// # Discussion
//
// This method displays an alert panel when JavaScript code calls `alert`.
// Delegates should visually indicate that this panel comes from JavaScript.
// The panel should contain a single OK button. No action is taken if you do
// not implement this method.
//
// See: https://developer.apple.com/documentation/WebKit/WebUIDelegate/webView(_:runJavaScriptAlertPanelWithMessage:initiatedBy:)
func (o WebUIDelegateObject) WebViewRunJavaScriptAlertPanelWithMessageInitiatedByFrame(sender IWebView, message string, frame IWebFrame) {
	objc.Send[struct{}](o.ID, objc.Sel("webView:runJavaScriptAlertPanelWithMessage:initiatedByFrame:"), sender, objc.String(message), frame)
}

// Displays a JavaScript confirmation panel with the specified message.
//
// sender: The web view that sent the message.
//
// message: The message to display in the confirmation panel.
//
// frame: The web frame whose JavaScript initiated this call.
//
// # Return Value
//
// true if the user clicks OK; otherwise, false.
//
// # Discussion
//
// This method displays a confirmation panel when JavaScript code calls
// `confirm`. Delegates should visually indicate that this panel comes from
// JavaScript. The panel should contain an OK and a Cancel button. No action
// is taken if you do not implement this method.
//
// See: https://developer.apple.com/documentation/WebKit/WebUIDelegate/webView(_:runJavaScriptConfirmPanelWithMessage:initiatedBy:)
func (o WebUIDelegateObject) WebViewRunJavaScriptConfirmPanelWithMessageInitiatedByFrame(sender IWebView, message string, frame IWebFrame) bool {
	rv := objc.Send[bool](o.ID, objc.Sel("webView:runJavaScriptConfirmPanelWithMessage:initiatedByFrame:"), sender, objc.String(message), frame)
	return rv
}

// Displays a JavaScript text input panel and returns the entered text.
//
// sender: The web view that sent the message.
//
// prompt: The message to display in the text input panel.
//
// defaultText: Default placeholder text to display in the text field.
//
// frame: The web frame whose JavaScript initiated this call.
//
// # Return Value
//
// The text entered by the user if the user clicks OK; otherwise, `nil`.
//
// # Discussion
//
// This method is used to provide an alternate text input panel when
// JavaScript code calls `prompt`. Delegates should visually indicate that
// this panel comes from JavaScript. The panel should contain an OK and a
// Cancel button, and an editable text field. If you do not implement this
// method, a JavaScript text input panel is displayed.
//
// See: https://developer.apple.com/documentation/WebKit/WebUIDelegate/webView(_:runJavaScriptTextInputPanelWithPrompt:defaultText:initiatedBy:)
func (o WebUIDelegateObject) WebViewRunJavaScriptTextInputPanelWithPromptDefaultTextInitiatedByFrame(sender IWebView, prompt string, defaultText string, frame IWebFrame) string {
	rv := objc.Send[objc.ID](o.ID, objc.Sel("webView:runJavaScriptTextInputPanelWithPrompt:defaultText:initiatedByFrame:"), sender, objc.String(prompt), objc.String(defaultText), frame)
	return foundation.NSStringFromID(rv).String()
}

// Displays an open panel for a file input control.
//
// sender: The web view that sent the message.
//
// resultListener: See the [WebOpenPanelResultListener] protocol for how to set these values.
//
// # Discussion
//
// This method uses a listener object to set the results of the open panel,
// instead of returning the value directly. This approach allows delegates to
// implement the open panel as a modal dialog. No action is taken if you do
// not implement this method.
//
// See: https://developer.apple.com/documentation/WebKit/WebUIDelegate/webView(_:runOpenPanelForFileButtonWith:)
func (o WebUIDelegateObject) WebViewRunOpenPanelForFileButtonWithResultListener(sender IWebView, resultListener WebOpenPanelResultListener) {
	objc.Send[struct{}](o.ID, objc.Sel("webView:runOpenPanelForFileButtonWithResultListener:"), sender, resultListener)
}

// Displays an open panel for a file input control.
//
// sender: The web view that sent the message.
//
// resultListener: See the [WebOpenPanelResultListener] protocol for how to set these values.
//
// allowMultipleFiles: If true, the open panel should allow multiple files to be selected;
// otherwise, it should not.
//
// See: https://developer.apple.com/documentation/WebKit/WebUIDelegate/webView(_:runOpenPanelForFileButtonWith:allowMultipleFiles:)
func (o WebUIDelegateObject) WebViewRunOpenPanelForFileButtonWithResultListenerAllowMultipleFiles(sender IWebView, resultListener WebOpenPanelResultListener, allowMultipleFiles bool) {
	objc.Send[struct{}](o.ID, objc.Sel("webView:runOpenPanelForFileButtonWithResultListener:allowMultipleFiles:"), sender, resultListener, allowMultipleFiles)
}

// Displays a confirmation panel containing the specified message before a
// window closes.
//
// sender: The web view that sent the message.
//
// message: The message to display in the panel.
//
// frame: The web frame whose JavaScript initiated this call.
//
// # Return Value
//
// true if the user clicked the OK button; otherwise, false.
//
// # Discussion
//
// Use this method to include a message in the confirmation panel in addition
// to the message supplied by the webpage. The confirmation panel should
// contain OK and Cancel buttons.
//
// See: https://developer.apple.com/documentation/WebKit/WebUIDelegate/webView(_:runBeforeUnloadConfirmPanelWithMessage:initiatedBy:)
func (o WebUIDelegateObject) WebViewRunBeforeUnloadConfirmPanelWithMessageInitiatedByFrame(sender IWebView, message string, frame IWebFrame) bool {
	rv := objc.Send[bool](o.ID, objc.Sel("webView:runBeforeUnloadConfirmPanelWithMessage:initiatedByFrame:"), sender, objc.String(message), frame)
	return rv
}

// Sets the status message displayed by a web view’s window, if any, to the
// specified text.
//
// sender: The web view that sent the message.
//
// text: The status message to display.
//
// # Discussion
//
// The delegate receives this message when a JavaScript function in the web
// view explicitly sets the status text. No action is taken if you do not
// implement this method.
//
// See: https://developer.apple.com/documentation/WebKit/WebUIDelegate/webView(_:setStatusText:)
func (o WebUIDelegateObject) WebViewSetStatusText(sender IWebView, text string) {
	objc.Send[struct{}](o.ID, objc.Sel("webView:setStatusText:"), sender, objc.String(text))
}

// Returns the current status message from a web view’s window.
//
// sender: The web view that sent the message.
//
// # Return Value
//
// The status message displayed in the web view’s window if one has been set
// with the [WebViewSetStatusText] method; otherwise, `nil`.
//
// See: https://developer.apple.com/documentation/WebKit/WebUIDelegate/webViewStatusText(_:)
func (o WebUIDelegateObject) WebViewStatusText(sender IWebView) string {
	rv := objc.Send[objc.ID](o.ID, objc.Sel("webViewStatusText:"), sender)
	return foundation.NSStringFromID(rv).String()
}

// Returns a Boolean value indicating whether any toolbars are visible in a
// web view’s window.
//
// sender: The web view that sent the message.
//
// # Return Value
//
// true if a web view’s window has any toolbars that are currently visible
// (other than the status bar); otherwise, false.
//
// See: https://developer.apple.com/documentation/WebKit/WebUIDelegate/webViewAreToolbarsVisible(_:)
func (o WebUIDelegateObject) WebViewAreToolbarsVisible(sender IWebView) bool {
	rv := objc.Send[bool](o.ID, objc.Sel("webViewAreToolbarsVisible:"), sender)
	return rv
}

// Sets whether a web view’s toolbars should be visible.
//
// sender: The web view that sent the message.
//
// visible: If true, all toolbars (with the exception of the status bar) are shown;
// otherwise, all toolbars (with the exception of the status bar) are removed.
//
// # Discussion
//
// No action is taken if you do not implement this method.
//
// See: https://developer.apple.com/documentation/WebKit/WebUIDelegate/webView(_:setToolbarsVisible:)
func (o WebUIDelegateObject) WebViewSetToolbarsVisible(sender IWebView, visible bool) {
	objc.Send[struct{}](o.ID, objc.Sel("webView:setToolbarsVisible:"), sender, visible)
}

// Returns a Boolean value indicating whether the status bar in a web view’s
// window is visible.
//
// sender: The web view that sent the message.
//
// # Return Value
//
// true if a web view’s status bar (if any) is visible; otherwise, false.
//
// # Discussion
//
// If you do not implement this method, it returns false by default.
//
// See: https://developer.apple.com/documentation/WebKit/WebUIDelegate/webViewIsStatusBarVisible(_:)
func (o WebUIDelegateObject) WebViewIsStatusBarVisible(sender IWebView) bool {
	rv := objc.Send[bool](o.ID, objc.Sel("webViewIsStatusBarVisible:"), sender)
	return rv
}

// Sets the visibility of the status bar in a web view’s window.
//
// sender: The web view that sent the message.
//
// visible: If true, the delegate should display the status bar (if any); if false, the
// delegate should hide the status bar.
//
// # Discussion
//
// No action is taken if you do not implement this method.
//
// See: https://developer.apple.com/documentation/WebKit/WebUIDelegate/webView(_:setStatusBarVisible:)
func (o WebUIDelegateObject) WebViewSetStatusBarVisible(sender IWebView, visible bool) {
	objc.Send[struct{}](o.ID, objc.Sel("webView:setStatusBarVisible:"), sender, visible)
}

// Returns a mask indicating which drag operations are allowed by the sender.
//
// webView: The web view that sent the message.
//
// draggingInfo: The information object for the dragging operation.
//
// # Return Value
//
// A mask that indicates which drag operations are allowed when content is
// dragged over the sending web view. (Note that the return value changed from
// an `unsigned int` to an [NSUInteger] in OS X v10.5.) See
// [WebDragDestinationAction] for a list of return values.
//
// # Discussion
//
// This method can be invoked multiple times while content is dragged over the
// sending web view. When the content is dropped, the web view sends a
// notification ([WebViewWillPerformDragDestinationActionForDraggingInfo]) to
// the receiver.
//
// If you do not implement this method, it returns
// [WebDragDestinationActionAny] by default.
//
// See: https://developer.apple.com/documentation/WebKit/WebUIDelegate/webView(_:dragDestinationActionMaskFor:)
//
// [WebDragDestinationAction]: https://developer.apple.com/documentation/WebKit/WebDragDestinationAction
func (o WebUIDelegateObject) WebViewDragDestinationActionMaskForDraggingInfo(webView IWebView, draggingInfo appkit.NSDraggingInfo) uint {
	rv := objc.Send[uint](o.ID, objc.Sel("webView:dragDestinationActionMaskForDraggingInfo:"), webView, draggingInfo)
	return rv
}

// Returns a mask indicating which drag-source actions are allowed for a drag
// that begins at the specified location.
//
// webView: The web view that sent the message.
//
// point: The point at which the drag began, specified in the coordinates of the web
// view.
//
// # Return Value
//
// A mask indicating which drag-source actions are allowed. (Note that the
// return value changed from an `unsigned int` to an [NSUInteger] in OS X
// v10.5.) See [WebDragSourceAction] for a list of return values.
//
// # Discussion
//
// This method is called after the user has begun a drag from a point in a web
// view. This method can be invoked multiple times while content is dragged
// from the sending web view. When the content is dropped, the sender sends
// [WebViewWillPerformDragSourceActionFromPointWithPasteboard] to the
// receiver.
//
// If you do not implement this method, it returns `(WebDragSourceActionAny &
// ~WebDragSourceActionLink)` if the cursor is in an editable part of the web
// view; otherwise, it returns [WebDragDestinationActionAny].
//
// See: https://developer.apple.com/documentation/WebKit/WebUIDelegate/webView(_:dragSourceActionMaskFor:)
//
// [WebDragSourceAction]: https://developer.apple.com/documentation/WebKit/WebDragSourceAction
func (o WebUIDelegateObject) WebViewDragSourceActionMaskForPoint(webView IWebView, point corefoundation.CGPoint) uint {
	rv := objc.Send[uint](o.ID, objc.Sel("webView:dragSourceActionMaskForPoint:"), webView, point)
	return rv
}

// Tells the receiver that the sending web view will perform the specified
// drag-destination action.
//
// webView: The web view that sent the message.
//
// action: The drag-destination action to perform. See [WebDragDestinationAction] for
// a list of actions.
//
// draggingInfo: The information object for the dragging operation.
//
// # Discussion
//
// This method is invoked after the last invocation of the
// [WebViewDragDestinationActionMaskForDraggingInfo] method, when the dragged
// content is dropped and the sender is about to perform the destination
// action. No action is taken if you do not implement this method.
//
// See: https://developer.apple.com/documentation/WebKit/WebUIDelegate/webView(_:willPerform:for:)
//
// [WebDragDestinationAction]: https://developer.apple.com/documentation/WebKit/WebDragDestinationAction
func (o WebUIDelegateObject) WebViewWillPerformDragDestinationActionForDraggingInfo(webView IWebView, action WebDragDestinationAction, draggingInfo appkit.NSDraggingInfo) {
	objc.Send[struct{}](o.ID, objc.Sel("webView:willPerformDragDestinationAction:forDraggingInfo:"), webView, action, draggingInfo)
}

// Tells the receiver that the sending web view will perform the specified
// drag-source action.
//
// webView: The web view that sent the message.
//
// action: The drag-source action to perform. See [WebDragSourceAction] for a list of
// actions.
//
// point: The point at which the drag began, specified in the coordinates of the web
// view.
//
// pasteboard: The drag pasteboard.
//
// # Discussion
//
// This method is invoked after the last invocation of the
// [WebViewDragSourceActionMaskForPoint] method, when the dragged content is
// dropped and the sender is about to perform the drag-source action. The
// delegate has the opportunity to modify the contents of the object on the
// pasteboard before completing the drag-source action. No action is taken if
// you do not implement this method.
//
// See: https://developer.apple.com/documentation/WebKit/WebUIDelegate/webView(_:willPerform:from:with:)
//
// [WebDragSourceAction]: https://developer.apple.com/documentation/WebKit/WebDragSourceAction
func (o WebUIDelegateObject) WebViewWillPerformDragSourceActionFromPointWithPasteboard(webView IWebView, action WebDragSourceAction, point corefoundation.CGPoint, pasteboard appkit.NSPasteboard) {
	objc.Send[struct{}](o.ID, objc.Sel("webView:willPerformDragSourceAction:fromPoint:withPasteboard:"), webView, action, point, pasteboard)
}

// Returns a Boolean value that indicates whether the action sent by the
// specified object should be performed.
//
// webView: The web view that sent the message.
//
// action: The action to perform. See [WebView] for information on actions a web view
// can perform.
//
// sender: The object that sent the action.
//
// # Return Value
//
// true if the action should be performed; otherwise, false.
//
// # Discussion
//
// This method allows the delegate to control the web view’s behavior when
// action methods are invoked. For example, if the action is “, the delegate
// can return false to perform a copy in some other way than the default.
//
// See: https://developer.apple.com/documentation/WebKit/WebUIDelegate/webView(_:shouldPerformAction:fromSender:)
func (o WebUIDelegateObject) WebViewShouldPerformActionFromSender(webView IWebView, action objc.SEL, sender objectivec.IObject) bool {
	rv := objc.Send[bool](o.ID, objc.Sel("webView:shouldPerformAction:fromSender:"), webView, action, sender)
	return rv
}

// Returns a Boolean value that indicates whether the specified user interface
// item is valid.
//
// webView: The web view that sent the message.
//
// item: The user interface item being validated.
//
// defaultValidation: true if the web view believes the user interface item is valid; otherwise,
// false.
//
// # Return Value
//
// true if the specified user interface item is valid; otherwise, false.
//
// # Discussion
//
// See [NSUserInterfaceValidations] and [NSValidatedUserInterfaceItem] for
// more information about user interface validation. If you do not implement
// this method, the value of `defaultValidation` is used.
//
// See: https://developer.apple.com/documentation/WebKit/WebUIDelegate/webView(_:validate:defaultValidation:)
//
// [NSUserInterfaceValidations]: https://developer.apple.com/documentation/AppKit/NSUserInterfaceValidations
// [NSValidatedUserInterfaceItem]: https://developer.apple.com/documentation/AppKit/NSValidatedUserInterfaceItem
func (o WebUIDelegateObject) WebViewValidateUserInterfaceItemDefaultValidation(webView IWebView, item appkit.NSValidatedUserInterfaceItem, defaultValidation bool) bool {
	rv := objc.Send[bool](o.ID, objc.Sel("webView:validateUserInterfaceItem:defaultValidation:"), webView, item, defaultValidation)
	return rv
}

// Prints the contents of a web frame view.
//
// sender: The web view that sent the message.
//
// frameView: The web frame view whose contents to print.
//
// # Discussion
//
// This method is invoked when a script or a user wants to print a webpage.
// Typically, the delegate implements this method to prepare the web frame
// view content for printing. The web frame view can handle some content
// without intervention by the delegate. Send the
// [WebFrameView.DocumentViewShouldHandlePrint] message to the web frame view
// to determine if it can handle printing. If this method returns true, then
// the delegate can print the content by sending the [printDocumentView()]
// message to the web frame view. Otherwise, the delegate can use
// [printOperation(with:)] to get an [NSPrintOperation] object to print the
// web frame view.
//
// See: https://developer.apple.com/documentation/WebKit/WebUIDelegate/webView(_:print:)
//
// [NSPrintOperation]: https://developer.apple.com/documentation/AppKit/NSPrintOperation
// [printDocumentView()]: https://developer.apple.com/documentation/WebKit/WebFrameView/printDocumentView()
// [printOperation(with:)]: https://developer.apple.com/documentation/WebKit/WebFrameView/printOperation(with:)
func (o WebUIDelegateObject) WebViewPrintFrameView(sender IWebView, frameView IWebFrameView) {
	objc.Send[struct{}](o.ID, objc.Sel("webView:printFrameView:"), sender, frameView)
}

// Returns the height of the web view’s printed page header.
//
// sender: The web view that sent the message.
//
// # Return Value
//
// The height of the web view’s printed page header. Returns `0.0` if no
// space is reserved for the header.
//
// # Discussion
//
// The height returned by this method is used to calculate the rectangle
// passed to the [WebViewDrawHeaderInRect] method.
//
// See: https://developer.apple.com/documentation/WebKit/WebUIDelegate/webViewHeaderHeight(_:)
func (o WebUIDelegateObject) WebViewHeaderHeight(sender IWebView) float32 {
	rv := objc.Send[float32](o.ID, objc.Sel("webViewHeaderHeight:"), sender)
	return rv
}

// Returns the height of the web view’s printed page footer.
//
// sender: The web view that sent the message.
//
// # Return Value
//
// The height of the web view’s printed page footer. Returns `0.0` if no
// space is reserved for the footer.
//
// # Discussion
//
// The height returned by this method is used to calculate the rectangle
// passed to the [WebViewDrawFooterInRect] method.
//
// See: https://developer.apple.com/documentation/WebKit/WebUIDelegate/webViewFooterHeight(_:)
func (o WebUIDelegateObject) WebViewFooterHeight(sender IWebView) float32 {
	rv := objc.Send[float32](o.ID, objc.Sel("webViewFooterHeight:"), sender)
	return rv
}

// Draws the web view’s header in the specified rectangle.
//
// sender: The web view that sent the message.
//
// rect: The rectangle reserved for drawing the header.
//
// See: https://developer.apple.com/documentation/WebKit/WebUIDelegate/webView(_:drawHeaderIn:)
func (o WebUIDelegateObject) WebViewDrawHeaderInRect(sender IWebView, rect corefoundation.CGRect) {
	objc.Send[struct{}](o.ID, objc.Sel("webView:drawHeaderInRect:"), sender, rect)
}

// Draws the web view’s footer in the specified rectangle.
//
// sender: The web view that sent the message.
//
// rect: The rectangle reserved for drawing the footer.
//
// See: https://developer.apple.com/documentation/WebKit/WebUIDelegate/webView(_:drawFooterIn:)
func (o WebUIDelegateObject) WebViewDrawFooterInRect(sender IWebView, rect corefoundation.CGRect) {
	objc.Send[struct{}](o.ID, objc.Sel("webView:drawFooterInRect:"), sender, rect)
}

// WebUIDelegateConfig holds optional typed callbacks for [WebUIDelegate] methods.
// Set non-nil fields to register the corresponding Objective-C delegate method.
// Methods with nil callbacks are not registered, so [NSObject.RespondsToSelector]
// returns false for them — matching the Objective-C delegate pattern exactly.
//
// See [Apple Documentation] for protocol details.
//
// [Apple Documentation]: https://developer.apple.com/documentation/webkit/webuidelegate
type WebUIDelegateConfig struct {

	// Creating and Closing Windows
	// WebViewRunModal — Displays a web view in a modal window.
	WebViewRunModal func(sender WebView)
	// WebViewClose — Closes a web view in a window.
	WebViewClose func(sender WebView)

	// Moving and Resizing Windows
	// WebViewIsResizable — Returns a Boolean value indicating whether a web view’s window can be resized.
	WebViewIsResizable func(sender WebView) bool
	// WebViewSetResizable — Sets whether a web view’s window can be resized.
	WebViewSetResizable func(sender WebView, resizable bool)

	// Making Windows Key and Main
	// WebViewFocus — Brings a web view’s window to the front and makes it the active window.
	WebViewFocus func(sender WebView)
	// WebViewUnfocus — Relinquishes focus on a web view’s window.
	WebViewUnfocus func(sender WebView)

	// Ordering Windows
	// WebViewShow — Displays a web view’s window and moves it to the front.
	WebViewShow func(sender WebView)

	// Working with the Responder Chain
	// WebViewFirstResponder — Returns the first responder of the web view’s window.
	WebViewFirstResponder func(sender WebView) appkit.NSResponder
	// WebViewMakeFirstResponder — Sets the first responder of a web view’s window to the specified view.
	WebViewMakeFirstResponder func(sender WebView, responder appkit.NSResponder)

	// Handling Mouse Events
	// WebViewMouseDidMoveOverElementModifierFlags — Updates information about the element the user is mousing over.
	WebViewMouseDidMoveOverElementModifierFlags func(sender WebView, elementInformation foundation.INSDictionary, modifierFlags uint)
	// WebViewContextMenuItemsForElementDefaultMenuItems — Returns menu items to display in an element’s contextual menu.
	WebViewContextMenuItemsForElementDefaultMenuItems func(sender WebView, element foundation.INSDictionary, defaultMenuItems foundation.INSArray) foundation.INSArray

	// Managing Toolbars and the Status Bar
	// WebViewAreToolbarsVisible — Returns a Boolean value indicating whether any toolbars are visible in a web view’s window.
	WebViewAreToolbarsVisible func(sender WebView) bool
	// WebViewSetToolbarsVisible — Sets whether a web view’s toolbars should be visible.
	WebViewSetToolbarsVisible func(sender WebView, visible bool)
	// WebViewIsStatusBarVisible — Returns a Boolean value indicating whether the status bar in a web view’s window is visible.
	WebViewIsStatusBarVisible func(sender WebView) bool
	// WebViewSetStatusBarVisible — Sets the visibility of the status bar in a web view’s window.
	WebViewSetStatusBarVisible func(sender WebView, visible bool)

	// Other Methods
	// WebViewCreateWebViewModalDialogWithRequest — Creates a modal window containing a web view that loads the specified request.
	WebViewCreateWebViewModalDialogWithRequest func(sender WebView, request foundation.NSURLRequest) WebView
	// WebViewCreateWebViewWithRequest — Creates a window containing a web view to load the specified request.
	WebViewCreateWebViewWithRequest func(sender WebView, request foundation.NSURLRequest) WebView
	// WebViewDragDestinationActionMaskForDraggingInfo — Returns a mask indicating which drag operations are allowed by the sender.
	WebViewDragDestinationActionMaskForDraggingInfo func(webView WebView, draggingInfo appkit.NSDraggingInfo) uint
	// WebViewWillPerformDragDestinationActionForDraggingInfo — Tells the receiver that the sending web view will perform the specified drag-destination action.
	WebViewWillPerformDragDestinationActionForDraggingInfo func(webView WebView, action WebDragDestinationAction, draggingInfo appkit.NSDraggingInfo)
	// WebViewValidateUserInterfaceItemDefaultValidation — Returns a Boolean value that indicates whether the specified user interface item is valid.
	WebViewValidateUserInterfaceItemDefaultValidation func(webView WebView, item appkit.NSValidatedUserInterfaceItem, defaultValidation bool) bool
	// WebViewPrintFrameView — Prints the contents of a web frame view.
	WebViewPrintFrameView func(sender WebView, frameView WebFrameView)
}

// NewWebUIDelegate creates an Objective-C object implementing the [WebUIDelegate] protocol.
//
// The object implements only the methods set in config, so
// [NSObject.RespondsToSelector] reports optional delegate methods
// accurately. Objects with the same set of methods share one Objective-C
// class, registered on first use, so creating many of them costs no
// class or callback registration. The caller owns the returned object;
// config is dropped when it deallocates.
//
// The returned [WebUIDelegateObject] satisfies the [WebUIDelegate] interface
// and can be passed directly to SetDelegate and similar methods.
//
// See [Apple Documentation] for protocol details.
//
// [Apple Documentation]: https://developer.apple.com/documentation/webkit/webuidelegate
func NewWebUIDelegate(config WebUIDelegateConfig) WebUIDelegateObject {
	instance, err := delegateClassWebUIDelegate.New(&config, []bool{
		config.WebViewCreateWebViewModalDialogWithRequest != nil,
		config.WebViewRunModal != nil,
		config.WebViewCreateWebViewWithRequest != nil,
		config.WebViewClose != nil,
		config.WebViewIsResizable != nil,
		config.WebViewSetResizable != nil,
		config.WebViewFocus != nil,
		config.WebViewUnfocus != nil,
		config.WebViewShow != nil,
		config.WebViewFirstResponder != nil,
		config.WebViewMakeFirstResponder != nil,
		config.WebViewMouseDidMoveOverElementModifierFlags != nil,
		config.WebViewContextMenuItemsForElementDefaultMenuItems != nil,
		config.WebViewAreToolbarsVisible != nil,
		config.WebViewSetToolbarsVisible != nil,
		config.WebViewIsStatusBarVisible != nil,
		config.WebViewSetStatusBarVisible != nil,
		config.WebViewDragDestinationActionMaskForDraggingInfo != nil,
		config.WebViewWillPerformDragDestinationActionForDraggingInfo != nil,
		config.WebViewValidateUserInterfaceItemDefaultValidation != nil,
		config.WebViewPrintFrameView != nil,
	})
	if err != nil {
		panic(fmt.Sprintf("NewWebUIDelegate: %v", err))
	}
	return WebUIDelegateObjectFromID(instance)
}

// delegateClassWebUIDelegate holds the Objective-C classes behind
// [NewWebUIDelegate]. Its methods are shared by every object and find the
// object's [WebUIDelegateConfig] with [objc.DelegateConfig].
var delegateClassWebUIDelegate = objc.NewDelegateClass("WebUIDelegate",
	objc.DelegateMethod{
		Selector: "webView:createWebViewModalDialogWithRequest:",
		Fn: func(self objc.ID, _cmd objc.SEL, senderID objc.ID, requestID objc.ID) (_delegateResult objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*WebUIDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.WebViewCreateWebViewModalDialogWithRequest == nil {
				return
			}
			fn := _delegateConfig.WebViewCreateWebViewModalDialogWithRequest
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("WebUIDelegate", "webView:createWebViewModalDialogWithRequest:")
				}
			}()
			sender := WebViewFromID(senderID)
			request := foundation.NSURLRequestFromID(requestID)
			_delegateResult = fn(sender, request).GetID()
			_delegateDone = true
			return _delegateResult
		},
	},
	objc.DelegateMethod{
		Selector: "webViewRunModal:",
		Fn: func(self objc.ID, _cmd objc.SEL, senderID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*WebUIDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.WebViewRunModal == nil {
				return
			}
			fn := _delegateConfig.WebViewRunModal
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("WebUIDelegate", "webViewRunModal:")
				}
			}()
			sender := WebViewFromID(senderID)
			fn(sender)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "webView:createWebViewWithRequest:",
		Fn: func(self objc.ID, _cmd objc.SEL, senderID objc.ID, requestID objc.ID) (_delegateResult objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*WebUIDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.WebViewCreateWebViewWithRequest == nil {
				return
			}
			fn := _delegateConfig.WebViewCreateWebViewWithRequest
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("WebUIDelegate", "webView:createWebViewWithRequest:")
				}
			}()
			sender := WebViewFromID(senderID)
			request := foundation.NSURLRequestFromID(requestID)
			_delegateResult = fn(sender, request).GetID()
			_delegateDone = true
			return _delegateResult
		},
	},
	objc.DelegateMethod{
		Selector: "webViewClose:",
		Fn: func(self objc.ID, _cmd objc.SEL, senderID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*WebUIDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.WebViewClose == nil {
				return
			}
			fn := _delegateConfig.WebViewClose
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("WebUIDelegate", "webViewClose:")
				}
			}()
			sender := WebViewFromID(senderID)
			fn(sender)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "webViewIsResizable:",
		Fn: func(self objc.ID, _cmd objc.SEL, senderID objc.ID) (_delegateResult bool) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*WebUIDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.WebViewIsResizable == nil {
				return
			}
			fn := _delegateConfig.WebViewIsResizable
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("WebUIDelegate", "webViewIsResizable:")
				}
			}()
			sender := WebViewFromID(senderID)
			_delegateResult = fn(sender)
			_delegateDone = true
			return _delegateResult
		},
	},
	objc.DelegateMethod{
		Selector: "webView:setResizable:",
		Fn: func(self objc.ID, _cmd objc.SEL, senderID objc.ID, resizable bool) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*WebUIDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.WebViewSetResizable == nil {
				return
			}
			fn := _delegateConfig.WebViewSetResizable
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("WebUIDelegate", "webView:setResizable:")
				}
			}()
			sender := WebViewFromID(senderID)
			fn(sender, resizable)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "webViewFocus:",
		Fn: func(self objc.ID, _cmd objc.SEL, senderID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*WebUIDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.WebViewFocus == nil {
				return
			}
			fn := _delegateConfig.WebViewFocus
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("WebUIDelegate", "webViewFocus:")
				}
			}()
			sender := WebViewFromID(senderID)
			fn(sender)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "webViewUnfocus:",
		Fn: func(self objc.ID, _cmd objc.SEL, senderID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*WebUIDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.WebViewUnfocus == nil {
				return
			}
			fn := _delegateConfig.WebViewUnfocus
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("WebUIDelegate", "webViewUnfocus:")
				}
			}()
			sender := WebViewFromID(senderID)
			fn(sender)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "webViewShow:",
		Fn: func(self objc.ID, _cmd objc.SEL, senderID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*WebUIDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.WebViewShow == nil {
				return
			}
			fn := _delegateConfig.WebViewShow
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("WebUIDelegate", "webViewShow:")
				}
			}()
			sender := WebViewFromID(senderID)
			fn(sender)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "webViewFirstResponder:",
		Fn: func(self objc.ID, _cmd objc.SEL, senderID objc.ID) (_delegateResult objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*WebUIDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.WebViewFirstResponder == nil {
				return
			}
			fn := _delegateConfig.WebViewFirstResponder
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("WebUIDelegate", "webViewFirstResponder:")
				}
			}()
			sender := WebViewFromID(senderID)
			_delegateResult = fn(sender).GetID()
			_delegateDone = true
			return _delegateResult
		},
	},
	objc.DelegateMethod{
		Selector: "webView:makeFirstResponder:",
		Fn: func(self objc.ID, _cmd objc.SEL, senderID objc.ID, responderID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*WebUIDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.WebViewMakeFirstResponder == nil {
				return
			}
			fn := _delegateConfig.WebViewMakeFirstResponder
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("WebUIDelegate", "webView:makeFirstResponder:")
				}
			}()
			sender := WebViewFromID(senderID)
			responder := appkit.NSResponderFromID(responderID)
			fn(sender, responder)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "webView:mouseDidMoveOverElement:modifierFlags:",
		Fn: func(self objc.ID, _cmd objc.SEL, senderID objc.ID, elementInformationID objc.ID, modifierFlags uint) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*WebUIDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.WebViewMouseDidMoveOverElementModifierFlags == nil {
				return
			}
			fn := _delegateConfig.WebViewMouseDidMoveOverElementModifierFlags
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("WebUIDelegate", "webView:mouseDidMoveOverElement:modifierFlags:")
				}
			}()
			sender := WebViewFromID(senderID)
			elementInformation := foundation.NSDictionaryFromID(elementInformationID)
			fn(sender, elementInformation, modifierFlags)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "webView:contextMenuItemsForElement:defaultMenuItems:",
		Fn: func(self objc.ID, _cmd objc.SEL, senderID objc.ID, elementID objc.ID, defaultMenuItemsID objc.ID) (_delegateResult objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*WebUIDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.WebViewContextMenuItemsForElementDefaultMenuItems == nil {
				return
			}
			fn := _delegateConfig.WebViewContextMenuItemsForElementDefaultMenuItems
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("WebUIDelegate", "webView:contextMenuItemsForElement:defaultMenuItems:")
				}
			}()
			sender := WebViewFromID(senderID)
			element := foundation.NSDictionaryFromID(elementID)
			defaultMenuItems := foundation.NSArrayFromID(defaultMenuItemsID)
			_delegateResult = fn(sender, element, defaultMenuItems).GetID()
			_delegateDone = true
			return _delegateResult
		},
	},
	objc.DelegateMethod{
		Selector: "webViewAreToolbarsVisible:",
		Fn: func(self objc.ID, _cmd objc.SEL, senderID objc.ID) (_delegateResult bool) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*WebUIDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.WebViewAreToolbarsVisible == nil {
				return
			}
			fn := _delegateConfig.WebViewAreToolbarsVisible
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("WebUIDelegate", "webViewAreToolbarsVisible:")
				}
			}()
			sender := WebViewFromID(senderID)
			_delegateResult = fn(sender)
			_delegateDone = true
			return _delegateResult
		},
	},
	objc.DelegateMethod{
		Selector: "webView:setToolbarsVisible:",
		Fn: func(self objc.ID, _cmd objc.SEL, senderID objc.ID, visible bool) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*WebUIDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.WebViewSetToolbarsVisible == nil {
				return
			}
			fn := _delegateConfig.WebViewSetToolbarsVisible
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("WebUIDelegate", "webView:setToolbarsVisible:")
				}
			}()
			sender := WebViewFromID(senderID)
			fn(sender, visible)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "webViewIsStatusBarVisible:",
		Fn: func(self objc.ID, _cmd objc.SEL, senderID objc.ID) (_delegateResult bool) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*WebUIDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.WebViewIsStatusBarVisible == nil {
				return
			}
			fn := _delegateConfig.WebViewIsStatusBarVisible
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("WebUIDelegate", "webViewIsStatusBarVisible:")
				}
			}()
			sender := WebViewFromID(senderID)
			_delegateResult = fn(sender)
			_delegateDone = true
			return _delegateResult
		},
	},
	objc.DelegateMethod{
		Selector: "webView:setStatusBarVisible:",
		Fn: func(self objc.ID, _cmd objc.SEL, senderID objc.ID, visible bool) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*WebUIDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.WebViewSetStatusBarVisible == nil {
				return
			}
			fn := _delegateConfig.WebViewSetStatusBarVisible
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("WebUIDelegate", "webView:setStatusBarVisible:")
				}
			}()
			sender := WebViewFromID(senderID)
			fn(sender, visible)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "webView:dragDestinationActionMaskForDraggingInfo:",
		Fn: func(self objc.ID, _cmd objc.SEL, webViewID objc.ID, draggingInfoID objc.ID) (_delegateResult uint) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*WebUIDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.WebViewDragDestinationActionMaskForDraggingInfo == nil {
				return
			}
			fn := _delegateConfig.WebViewDragDestinationActionMaskForDraggingInfo
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("WebUIDelegate", "webView:dragDestinationActionMaskForDraggingInfo:")
				}
			}()
			webView := WebViewFromID(webViewID)
			draggingInfo := appkit.NSDraggingInfoObjectFromID(draggingInfoID)
			_delegateResult = fn(webView, draggingInfo)
			_delegateDone = true
			return _delegateResult
		},
	},
	objc.DelegateMethod{
		Selector: "webView:willPerformDragDestinationAction:forDraggingInfo:",
		Fn: func(self objc.ID, _cmd objc.SEL, webViewID objc.ID, action WebDragDestinationAction, draggingInfoID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*WebUIDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.WebViewWillPerformDragDestinationActionForDraggingInfo == nil {
				return
			}
			fn := _delegateConfig.WebViewWillPerformDragDestinationActionForDraggingInfo
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("WebUIDelegate", "webView:willPerformDragDestinationAction:forDraggingInfo:")
				}
			}()
			webView := WebViewFromID(webViewID)
			draggingInfo := appkit.NSDraggingInfoObjectFromID(draggingInfoID)
			fn(webView, action, draggingInfo)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "webView:validateUserInterfaceItem:defaultValidation:",
		Fn: func(self objc.ID, _cmd objc.SEL, webViewID objc.ID, itemID objc.ID, defaultValidation bool) (_delegateResult bool) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*WebUIDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.WebViewValidateUserInterfaceItemDefaultValidation == nil {
				return
			}
			fn := _delegateConfig.WebViewValidateUserInterfaceItemDefaultValidation
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("WebUIDelegate", "webView:validateUserInterfaceItem:defaultValidation:")
				}
			}()
			webView := WebViewFromID(webViewID)
			item := appkit.NSValidatedUserInterfaceItemObjectFromID(itemID)
			_delegateResult = fn(webView, item, defaultValidation)
			_delegateDone = true
			return _delegateResult
		},
	},
	objc.DelegateMethod{
		Selector: "webView:printFrameView:",
		Fn: func(self objc.ID, _cmd objc.SEL, senderID objc.ID, frameViewID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*WebUIDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.WebViewPrintFrameView == nil {
				return
			}
			fn := _delegateConfig.WebViewPrintFrameView
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("WebUIDelegate", "webView:printFrameView:")
				}
			}()
			sender := WebViewFromID(senderID)
			frameView := WebFrameViewFromID(frameViewID)
			fn(sender, frameView)
			_delegateDone = true
		},
	},
)
