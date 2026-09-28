// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"fmt"

	"github.com/tmc/apple/appkit"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/javascriptcore"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

var _ = fmt.Sprintf

// WebFrameLoadDelegate protocol.
//
// See: https://developer.apple.com/documentation/WebKit/WebFrameLoadDelegate
type WebFrameLoadDelegate interface {
	objectivec.IObject

	// Called when a frame’s scripting object for a page is available. Use the [webView(_:didClearWindowObject:for:)](<https://developer.apple.com/documentation/WebKit/WebFrameLoadDelegate/webView(_:didClearWindowObject:for:)>) method instead.
	//
	// See: https://developer.apple.com/documentation/WebKit/WebFrameLoadDelegate/webView:windowScriptObjectAvailable:
	WebViewWindowScriptObjectAvailable(webView IWebView, windowScriptObject IWebScriptObject)
}

// WebFrameLoadDelegateObject wraps an existing Objective-C object that conforms to the WebFrameLoadDelegate protocol.
type WebFrameLoadDelegateObject struct {
	objectivec.Object
}

func (o WebFrameLoadDelegateObject) BaseObject() objectivec.Object {
	return o.Object
}

// WebFrameLoadDelegateObjectFromID constructs a [WebFrameLoadDelegateObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func WebFrameLoadDelegateObjectFromID(id objc.ID) WebFrameLoadDelegateObject {
	return WebFrameLoadDelegateObject{
		Object: objectivec.ObjectFromID(id),
	}
}

// Called when a frame’s scripting object for a page is available. Use the
// [WebViewDidClearWindowObjectForFrame] method instead.
//
// webView: The web view containing the frame.
//
// windowScriptObject: The window object in the scripting environment.
//
// # Discussion
//
// This method is invoked before the page is actually loaded.
//
// See: https://developer.apple.com/documentation/WebKit/WebFrameLoadDelegate/webView:windowScriptObjectAvailable:
func (o WebFrameLoadDelegateObject) WebViewWindowScriptObjectAvailable(webView IWebView, windowScriptObject IWebScriptObject) {
	objc.Send[struct{}](o.ID, objc.Sel("webView:windowScriptObjectAvailable:"), webView, windowScriptObject)
}

// Called when a client redirect is cancelled.
//
// sender: The web view containing the frame.
//
// frame: The frame being loaded.
//
// # Discussion
//
// This might happen if a frame changes locations before a pending client
// redirect is fired. The client redirect occurred in `frame`.
//
// See: https://developer.apple.com/documentation/WebKit/WebFrameLoadDelegate/webView(_:didCancelClientRedirectFor:)
func (o WebFrameLoadDelegateObject) WebViewDidCancelClientRedirectForFrame(sender IWebView, frame IWebFrame) {
	objc.Send[struct{}](o.ID, objc.Sel("webView:didCancelClientRedirectForFrame:"), sender, frame)
}

// Called when the scroll position within a frame changes.
//
// sender: The web view containing the frame.
//
// frame: The frame being loaded.
//
// # Discussion
//
// Typically invoked when the user clicks on an anchor within a page.
// Additional information about the request can be obtained from the data
// source of `frame`.
//
// See: https://developer.apple.com/documentation/WebKit/WebFrameLoadDelegate/webView(_:didChangeLocationWithinPageFor:)
func (o WebFrameLoadDelegateObject) WebViewDidChangeLocationWithinPageForFrame(sender IWebView, frame IWebFrame) {
	objc.Send[struct{}](o.ID, objc.Sel("webView:didChangeLocationWithinPageForFrame:"), sender, frame)
}

// Called when the JavaScript window object in a frame is ready for loading.
//
// webView: The web view sending this message.
//
// windowObject: The cleared JavaScript window object.
//
// frame: The frame containing the JavaScript window object.
//
// # Discussion
//
// Use this method to set custom properties on the window object before the
// page is actually loaded. Every time a frame loads or is reloaded all DOM
// properties are cleared from the window object so the new page has a fresh
// window object to use. If the page you are loading depends on specific
// window object properties to exist, they should be added at this point
// before any scripts are executed.
//
// See: https://developer.apple.com/documentation/WebKit/WebFrameLoadDelegate/webView(_:didClearWindowObject:for:)
func (o WebFrameLoadDelegateObject) WebViewDidClearWindowObjectForFrame(webView IWebView, windowObject IWebScriptObject, frame IWebFrame) {
	objc.Send[struct{}](o.ID, objc.Sel("webView:didClearWindowObject:forFrame:"), webView, windowObject, frame)
}

// Called when content starts arriving for a page load.
//
// sender: The web view containing the frame.
//
// frame: The frame being loaded.
//
// # Discussion
//
// This method is invoked when a data source transitions from a provisional to
// committed state—that is, once the data source of `frame` has received one
// byte or more of data. This method is invoked after a
// [WebViewDidStartProvisionalLoadForFrame] message but before a “ message is
// sent to the delegate.
//
// In some cases, a single frame load may be committed more than once. This
// happens in the case of multipart/x-mixed-replace, also known as a “server
// push.” In this case, a single frame load results in multiple documents
// loaded in sequence. This method is invoked once for each document that is
// successfully loaded.
//
// See: https://developer.apple.com/documentation/WebKit/WebFrameLoadDelegate/webView(_:didCommitLoadFor:)
func (o WebFrameLoadDelegateObject) WebViewDidCommitLoadForFrame(sender IWebView, frame IWebFrame) {
	objc.Send[struct{}](o.ID, objc.Sel("webView:didCommitLoadForFrame:"), sender, frame)
}

// Notifies the delegate that a new JavaScript context has been created.
//
// webView: The view sending the message.
//
// context: The [JSContext] representing the frame’s JavaScript window object.
//
// frame: The [WebFrame] to which the context belongs.
//
// # Discussion
//
// If a delegate implements this method along with either
// [WebViewDidClearWindowObjectForFrame] or
// [WebViewWindowScriptObjectAvailable], only “ will be invoked. This lets
// the delegate implement multiple versions to maintain backwards
// compatibility with older versions of WebKit.
//
// See: https://developer.apple.com/documentation/WebKit/WebFrameLoadDelegate/webView(_:didCreateJavaScriptContext:for:)
//
// [JSContext]: https://developer.apple.com/documentation/JavaScriptCore/JSContext
func (o WebFrameLoadDelegateObject) WebViewDidCreateJavaScriptContextForFrame(webView IWebView, context *javascriptcore.JSContext, frame IWebFrame) {
	objc.Send[struct{}](o.ID, objc.Sel("webView:didCreateJavaScriptContext:forFrame:"), webView, context.ID, frame)
}

// Called when an error occurs loading a committed data source.
//
// sender: The web view containing the frame.
//
// error: The type of error that occurred during the load.
//
// frame: The frame being loaded.
//
// # Discussion
//
// This method is called after the data source has been committed but resulted
// in an error.
//
// See: https://developer.apple.com/documentation/WebKit/WebFrameLoadDelegate/webView(_:didFailLoadWithError:for:)
func (o WebFrameLoadDelegateObject) WebViewDidFailLoadWithErrorForFrame(sender IWebView, error_ foundation.NSError, frame IWebFrame) {
	objc.Send[struct{}](o.ID, objc.Sel("webView:didFailLoadWithError:forFrame:"), sender, error_, frame)
}

// Called if an error occurs when starting to load data for a page.
//
// sender: The web view containing the frame.
//
// error: Specifies the type of error that occurred during the load.
//
// frame: The frame being loaded.
//
// # Discussion
//
// The frame continues to display the committed data source if there is one.
//
// See: https://developer.apple.com/documentation/WebKit/WebFrameLoadDelegate/webView(_:didFailProvisionalLoadWithError:for:)
func (o WebFrameLoadDelegateObject) WebViewDidFailProvisionalLoadWithErrorForFrame(sender IWebView, error_ foundation.NSError, frame IWebFrame) {
	objc.Send[struct{}](o.ID, objc.Sel("webView:didFailProvisionalLoadWithError:forFrame:"), sender, error_, frame)
}

// Called when a page load completes.
//
// sender: The web view containing the frame.
//
// frame: The frame being loaded.
//
// # Discussion
//
// This method is invoked when a location request for `frame` has completed;
// that is, when all the resources are done loading. Additional information
// about the request can be obtained from the data source of `frame`.
//
// See: https://developer.apple.com/documentation/WebKit/WebFrameLoadDelegate/webView(_:didFinishLoadFor:)
func (o WebFrameLoadDelegateObject) WebViewDidFinishLoadForFrame(sender IWebView, frame IWebFrame) {
	objc.Send[struct{}](o.ID, objc.Sel("webView:didFinishLoadForFrame:"), sender, frame)
}

// Called when a page icon changes.
//
// sender: The web view containing the frame.
//
// image: The page icon for a data source.
//
// frame: The frame being loaded.
//
// # Discussion
//
// This method may be invoked multiple times before all resources for `frame`
// are completely loaded. Sometimes a page uses a default icon or stored image
// that changes when the actual images is loaded.
//
// See: https://developer.apple.com/documentation/WebKit/WebFrameLoadDelegate/webView(_:didReceiveIcon:for:)
func (o WebFrameLoadDelegateObject) WebViewDidReceiveIconForFrame(sender IWebView, image appkit.NSImage, frame IWebFrame) {
	objc.Send[struct{}](o.ID, objc.Sel("webView:didReceiveIcon:forFrame:"), sender, image, frame)
}

// Called when a provisional data source for a frame receives a server
// redirect.
//
// sender: The web view containing the frame.
//
// frame: The frame being loaded.
//
// # Discussion
//
// A server redirect is when one URL location is redirected to another.
// Additional information about the new request can be obtained from the data
// source of `frame`.
//
// See: https://developer.apple.com/documentation/WebKit/WebFrameLoadDelegate/webView(_:didReceiveServerRedirectForProvisionalLoadFor:)
func (o WebFrameLoadDelegateObject) WebViewDidReceiveServerRedirectForProvisionalLoadForFrame(sender IWebView, frame IWebFrame) {
	objc.Send[struct{}](o.ID, objc.Sel("webView:didReceiveServerRedirectForProvisionalLoadForFrame:"), sender, frame)
}

// Called when the page title of a frame loads or changes.
//
// sender: The web view containing the frame.
//
// title: The newly loaded title.
//
// frame: The frame being loaded.
//
// # Discussion
//
// This method may be invoked multiple times before all resources for `frame`
// are completely loaded. Delegates can implement this message to display the
// page title to the user.
//
// See: https://developer.apple.com/documentation/WebKit/WebFrameLoadDelegate/webView(_:didReceiveTitle:for:)
func (o WebFrameLoadDelegateObject) WebViewDidReceiveTitleForFrame(sender IWebView, title string, frame IWebFrame) {
	objc.Send[struct{}](o.ID, objc.Sel("webView:didReceiveTitle:forFrame:"), sender, objc.String(title), frame)
}

// Called when a page load is in progress in a given frame.
//
// sender: The web view containing the frame.
//
// frame: The frame being loaded.
//
// # Discussion
//
// This method is invoked when a new client request is made by `sender` to
// load a provisional data source for `frame`. This method may be invoked
// after sending [load(_:)] to a [WebFrame] object or as a consequence of the
// user clicking a link displayed in a web frame view. Delegates might
// implement this method to notify the user that a request is in progress.
// Additional information about the request can be obtained from the data
// source of `frame`.
//
// See: https://developer.apple.com/documentation/WebKit/WebFrameLoadDelegate/webView(_:didStartProvisionalLoadFor:)
//
// [load(_:)]: https://developer.apple.com/documentation/WebKit/WebFrame/load(_:)-47p2s
func (o WebFrameLoadDelegateObject) WebViewDidStartProvisionalLoadForFrame(sender IWebView, frame IWebFrame) {
	objc.Send[struct{}](o.ID, objc.Sel("webView:didStartProvisionalLoadForFrame:"), sender, frame)
}

// Called when a frame will be closed.
//
// sender: The web view containing the frame.
//
// frame: The frame being loaded.
//
// # Discussion
//
// Called right before WebKit is done with `frame` and the objects it owns.
//
// See: https://developer.apple.com/documentation/WebKit/WebFrameLoadDelegate/webView(_:willClose:)
func (o WebFrameLoadDelegateObject) WebViewWillCloseFrame(sender IWebView, frame IWebFrame) {
	objc.Send[struct{}](o.ID, objc.Sel("webView:willCloseFrame:"), sender, frame)
}

// Called when a frame receives a client redirect and before it is fired.
//
// sender: The web view containing the frame.
//
// URL: The redirect location.
//
// seconds: The number of seconds from `date` before the redirect will be fired.
//
// date: The date and time to call the redirect.
//
// frame: The frame where the redirect occurred.
//
// # Discussion
//
// Delegates might implement this method to display progress while a client
// redirect is pending. If a client redirect is cancelled the
// [WebViewDidCancelClientRedirectForFrame] delegate method is invoked.
//
// See: https://developer.apple.com/documentation/WebKit/WebFrameLoadDelegate/webView(_:willPerformClientRedirectTo:delay:fire:for:)
func (o WebFrameLoadDelegateObject) WebViewWillPerformClientRedirectToURLDelayFireDateForFrame(sender IWebView, URL foundation.NSURL, seconds foundation.NSTimeInterval, date foundation.NSDate, frame IWebFrame) {
	objc.Send[struct{}](o.ID, objc.Sel("webView:willPerformClientRedirectToURL:delay:fireDate:forFrame:"), sender, URL, seconds, date, frame)
}

// WebFrameLoadDelegateConfig holds optional typed callbacks for [WebFrameLoadDelegate] methods.
// Set non-nil fields to register the corresponding Objective-C delegate method.
// Methods with nil callbacks are not registered, so [NSObject.RespondsToSelector]
// returns false for them — matching the Objective-C delegate pattern exactly.
//
// See [Apple Documentation] for protocol details.
//
// [Apple Documentation]: https://developer.apple.com/documentation/webkit/webframeloaddelegate
type WebFrameLoadDelegateConfig struct {

	// Other Methods
	// WebViewWindowScriptObjectAvailable — Called when a frame’s scripting object for a page is available. Use the [webView(_:didClearWindowObject:for:)](<https://developer.apple.com/documentation/WebKit/WebFrameLoadDelegate/webView(_:didClearWindowObject:for:)>) method instead.
	WebViewWindowScriptObjectAvailable func(webView WebView, windowScriptObject WebScriptObject)
	// WebViewDidCancelClientRedirectForFrame — Called when a client redirect is cancelled.
	WebViewDidCancelClientRedirectForFrame func(sender WebView, frame WebFrame)
	// WebViewDidChangeLocationWithinPageForFrame — Called when the scroll position within a frame changes.
	WebViewDidChangeLocationWithinPageForFrame func(sender WebView, frame WebFrame)
	// WebViewDidClearWindowObjectForFrame — Called when the JavaScript window object in a frame is ready for loading.
	WebViewDidClearWindowObjectForFrame func(webView WebView, windowObject WebScriptObject, frame WebFrame)
	// WebViewDidCommitLoadForFrame — Called when content starts arriving for a page load.
	WebViewDidCommitLoadForFrame func(sender WebView, frame WebFrame)
	// WebViewDidCreateJavaScriptContextForFrame — Notifies the delegate that a new JavaScript context has been created.
	WebViewDidCreateJavaScriptContextForFrame func(webView WebView, context *javascriptcore.JSContext, frame WebFrame)
	// WebViewDidFailLoadWithErrorForFrame — Called when an error occurs loading a committed data source.
	WebViewDidFailLoadWithErrorForFrame func(sender WebView, error_ foundation.NSError, frame WebFrame)
	// WebViewDidFailProvisionalLoadWithErrorForFrame — Called if an error occurs when starting to load data for a page.
	WebViewDidFailProvisionalLoadWithErrorForFrame func(sender WebView, error_ foundation.NSError, frame WebFrame)
	// WebViewDidFinishLoadForFrame — Called when a page load completes.
	WebViewDidFinishLoadForFrame func(sender WebView, frame WebFrame)
	// WebViewDidReceiveIconForFrame — Called when a page icon changes.
	WebViewDidReceiveIconForFrame func(sender WebView, image appkit.NSImage, frame WebFrame)
	// WebViewDidReceiveServerRedirectForProvisionalLoadForFrame — Called when a provisional data source for a frame receives a server redirect.
	WebViewDidReceiveServerRedirectForProvisionalLoadForFrame func(sender WebView, frame WebFrame)
	// WebViewDidStartProvisionalLoadForFrame — Called when a page load is in progress in a given frame.
	WebViewDidStartProvisionalLoadForFrame func(sender WebView, frame WebFrame)
	// WebViewWillCloseFrame — Called when a frame will be closed.
	WebViewWillCloseFrame func(sender WebView, frame WebFrame)
	// WebViewWillPerformClientRedirectToURLDelayFireDateForFrame — Called when a frame receives a client redirect and before it is fired.
	WebViewWillPerformClientRedirectToURLDelayFireDateForFrame func(sender WebView, URL foundation.NSURL, seconds foundation.NSTimeInterval, date foundation.NSDate, frame WebFrame)
}

// NewWebFrameLoadDelegate creates an Objective-C object implementing the [WebFrameLoadDelegate] protocol.
//
// The object implements only the methods set in config, so
// [NSObject.RespondsToSelector] reports optional delegate methods
// accurately. Objects with the same set of methods share one Objective-C
// class, registered on first use, so creating many of them costs no
// class or callback registration. The caller owns the returned object;
// config is dropped when it deallocates.
//
// The returned [WebFrameLoadDelegateObject] satisfies the [WebFrameLoadDelegate] interface
// and can be passed directly to SetDelegate and similar methods.
//
// See [Apple Documentation] for protocol details.
//
// [Apple Documentation]: https://developer.apple.com/documentation/webkit/webframeloaddelegate
func NewWebFrameLoadDelegate(config WebFrameLoadDelegateConfig) WebFrameLoadDelegateObject {
	instance, err := delegateClassWebFrameLoadDelegate.New(&config, []bool{
		config.WebViewWindowScriptObjectAvailable != nil,
		config.WebViewDidCancelClientRedirectForFrame != nil,
		config.WebViewDidChangeLocationWithinPageForFrame != nil,
		config.WebViewDidClearWindowObjectForFrame != nil,
		config.WebViewDidCommitLoadForFrame != nil,
		config.WebViewDidCreateJavaScriptContextForFrame != nil,
		config.WebViewDidFailLoadWithErrorForFrame != nil,
		config.WebViewDidFailProvisionalLoadWithErrorForFrame != nil,
		config.WebViewDidFinishLoadForFrame != nil,
		config.WebViewDidReceiveIconForFrame != nil,
		config.WebViewDidReceiveServerRedirectForProvisionalLoadForFrame != nil,
		config.WebViewDidStartProvisionalLoadForFrame != nil,
		config.WebViewWillCloseFrame != nil,
		config.WebViewWillPerformClientRedirectToURLDelayFireDateForFrame != nil,
	})
	if err != nil {
		panic(fmt.Sprintf("NewWebFrameLoadDelegate: %v", err))
	}
	return WebFrameLoadDelegateObjectFromID(instance)
}

// delegateClassWebFrameLoadDelegate holds the Objective-C classes behind
// [NewWebFrameLoadDelegate]. Its methods are shared by every object and find the
// object's [WebFrameLoadDelegateConfig] with [objc.DelegateConfig].
var delegateClassWebFrameLoadDelegate = objc.NewDelegateClass("WebFrameLoadDelegate",
	objc.DelegateMethod{
		Selector: "webView:windowScriptObjectAvailable:",
		Fn: func(self objc.ID, _cmd objc.SEL, webViewID objc.ID, windowScriptObjectID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*WebFrameLoadDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.WebViewWindowScriptObjectAvailable == nil {
				return
			}
			fn := _delegateConfig.WebViewWindowScriptObjectAvailable
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("WebFrameLoadDelegate", "webView:windowScriptObjectAvailable:")
				}
			}()
			webView := WebViewFromID(webViewID)
			windowScriptObject := WebScriptObjectFromID(windowScriptObjectID)
			fn(webView, windowScriptObject)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "webView:didCancelClientRedirectForFrame:",
		Fn: func(self objc.ID, _cmd objc.SEL, senderID objc.ID, frameID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*WebFrameLoadDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.WebViewDidCancelClientRedirectForFrame == nil {
				return
			}
			fn := _delegateConfig.WebViewDidCancelClientRedirectForFrame
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("WebFrameLoadDelegate", "webView:didCancelClientRedirectForFrame:")
				}
			}()
			sender := WebViewFromID(senderID)
			frame := WebFrameFromID(frameID)
			fn(sender, frame)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "webView:didChangeLocationWithinPageForFrame:",
		Fn: func(self objc.ID, _cmd objc.SEL, senderID objc.ID, frameID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*WebFrameLoadDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.WebViewDidChangeLocationWithinPageForFrame == nil {
				return
			}
			fn := _delegateConfig.WebViewDidChangeLocationWithinPageForFrame
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("WebFrameLoadDelegate", "webView:didChangeLocationWithinPageForFrame:")
				}
			}()
			sender := WebViewFromID(senderID)
			frame := WebFrameFromID(frameID)
			fn(sender, frame)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "webView:didClearWindowObject:forFrame:",
		Fn: func(self objc.ID, _cmd objc.SEL, webViewID objc.ID, windowObjectID objc.ID, frameID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*WebFrameLoadDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.WebViewDidClearWindowObjectForFrame == nil {
				return
			}
			fn := _delegateConfig.WebViewDidClearWindowObjectForFrame
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("WebFrameLoadDelegate", "webView:didClearWindowObject:forFrame:")
				}
			}()
			webView := WebViewFromID(webViewID)
			windowObject := WebScriptObjectFromID(windowObjectID)
			frame := WebFrameFromID(frameID)
			fn(webView, windowObject, frame)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "webView:didCommitLoadForFrame:",
		Fn: func(self objc.ID, _cmd objc.SEL, senderID objc.ID, frameID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*WebFrameLoadDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.WebViewDidCommitLoadForFrame == nil {
				return
			}
			fn := _delegateConfig.WebViewDidCommitLoadForFrame
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("WebFrameLoadDelegate", "webView:didCommitLoadForFrame:")
				}
			}()
			sender := WebViewFromID(senderID)
			frame := WebFrameFromID(frameID)
			fn(sender, frame)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "webView:didCreateJavaScriptContext:forFrame:",
		Fn: func(self objc.ID, _cmd objc.SEL, webViewID objc.ID, contextID objc.ID, frameID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*WebFrameLoadDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.WebViewDidCreateJavaScriptContextForFrame == nil {
				return
			}
			fn := _delegateConfig.WebViewDidCreateJavaScriptContextForFrame
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("WebFrameLoadDelegate", "webView:didCreateJavaScriptContext:forFrame:")
				}
			}()
			webView := WebViewFromID(webViewID)
			contextValue := javascriptcore.JSContextFromID(contextID)
			context := &contextValue
			frame := WebFrameFromID(frameID)
			fn(webView, context, frame)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "webView:didFailLoadWithError:forFrame:",
		Fn: func(self objc.ID, _cmd objc.SEL, senderID objc.ID, error_ID objc.ID, frameID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*WebFrameLoadDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.WebViewDidFailLoadWithErrorForFrame == nil {
				return
			}
			fn := _delegateConfig.WebViewDidFailLoadWithErrorForFrame
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("WebFrameLoadDelegate", "webView:didFailLoadWithError:forFrame:")
				}
			}()
			sender := WebViewFromID(senderID)
			error_ := foundation.NSErrorFromID(error_ID)
			frame := WebFrameFromID(frameID)
			fn(sender, error_, frame)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "webView:didFailProvisionalLoadWithError:forFrame:",
		Fn: func(self objc.ID, _cmd objc.SEL, senderID objc.ID, error_ID objc.ID, frameID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*WebFrameLoadDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.WebViewDidFailProvisionalLoadWithErrorForFrame == nil {
				return
			}
			fn := _delegateConfig.WebViewDidFailProvisionalLoadWithErrorForFrame
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("WebFrameLoadDelegate", "webView:didFailProvisionalLoadWithError:forFrame:")
				}
			}()
			sender := WebViewFromID(senderID)
			error_ := foundation.NSErrorFromID(error_ID)
			frame := WebFrameFromID(frameID)
			fn(sender, error_, frame)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "webView:didFinishLoadForFrame:",
		Fn: func(self objc.ID, _cmd objc.SEL, senderID objc.ID, frameID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*WebFrameLoadDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.WebViewDidFinishLoadForFrame == nil {
				return
			}
			fn := _delegateConfig.WebViewDidFinishLoadForFrame
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("WebFrameLoadDelegate", "webView:didFinishLoadForFrame:")
				}
			}()
			sender := WebViewFromID(senderID)
			frame := WebFrameFromID(frameID)
			fn(sender, frame)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "webView:didReceiveIcon:forFrame:",
		Fn: func(self objc.ID, _cmd objc.SEL, senderID objc.ID, imageID objc.ID, frameID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*WebFrameLoadDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.WebViewDidReceiveIconForFrame == nil {
				return
			}
			fn := _delegateConfig.WebViewDidReceiveIconForFrame
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("WebFrameLoadDelegate", "webView:didReceiveIcon:forFrame:")
				}
			}()
			sender := WebViewFromID(senderID)
			image := appkit.NSImageFromID(imageID)
			frame := WebFrameFromID(frameID)
			fn(sender, image, frame)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "webView:didReceiveServerRedirectForProvisionalLoadForFrame:",
		Fn: func(self objc.ID, _cmd objc.SEL, senderID objc.ID, frameID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*WebFrameLoadDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.WebViewDidReceiveServerRedirectForProvisionalLoadForFrame == nil {
				return
			}
			fn := _delegateConfig.WebViewDidReceiveServerRedirectForProvisionalLoadForFrame
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("WebFrameLoadDelegate", "webView:didReceiveServerRedirectForProvisionalLoadForFrame:")
				}
			}()
			sender := WebViewFromID(senderID)
			frame := WebFrameFromID(frameID)
			fn(sender, frame)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "webView:didStartProvisionalLoadForFrame:",
		Fn: func(self objc.ID, _cmd objc.SEL, senderID objc.ID, frameID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*WebFrameLoadDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.WebViewDidStartProvisionalLoadForFrame == nil {
				return
			}
			fn := _delegateConfig.WebViewDidStartProvisionalLoadForFrame
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("WebFrameLoadDelegate", "webView:didStartProvisionalLoadForFrame:")
				}
			}()
			sender := WebViewFromID(senderID)
			frame := WebFrameFromID(frameID)
			fn(sender, frame)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "webView:willCloseFrame:",
		Fn: func(self objc.ID, _cmd objc.SEL, senderID objc.ID, frameID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*WebFrameLoadDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.WebViewWillCloseFrame == nil {
				return
			}
			fn := _delegateConfig.WebViewWillCloseFrame
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("WebFrameLoadDelegate", "webView:willCloseFrame:")
				}
			}()
			sender := WebViewFromID(senderID)
			frame := WebFrameFromID(frameID)
			fn(sender, frame)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "webView:willPerformClientRedirectToURL:delay:fireDate:forFrame:",
		Fn: func(self objc.ID, _cmd objc.SEL, senderID objc.ID, URLID objc.ID, seconds foundation.NSTimeInterval, dateID objc.ID, frameID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*WebFrameLoadDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.WebViewWillPerformClientRedirectToURLDelayFireDateForFrame == nil {
				return
			}
			fn := _delegateConfig.WebViewWillPerformClientRedirectToURLDelayFireDateForFrame
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("WebFrameLoadDelegate", "webView:willPerformClientRedirectToURL:delay:fireDate:forFrame:")
				}
			}()
			sender := WebViewFromID(senderID)
			URL := foundation.NSURLFromID(URLID)
			date := foundation.NSDateFromID(dateID)
			frame := WebFrameFromID(frameID)
			fn(sender, URL, seconds, date, frame)
			_delegateDone = true
		},
	},
)
