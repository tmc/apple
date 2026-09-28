// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"fmt"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

var _ = fmt.Sprintf

// WebPolicyDelegate protocol.
//
// See: https://developer.apple.com/documentation/WebKit/WebPolicyDelegate
type WebPolicyDelegate interface {
	objectivec.IObject
}

// WebPolicyDelegateObject wraps an existing Objective-C object that conforms to the WebPolicyDelegate protocol.
type WebPolicyDelegateObject struct {
	objectivec.Object
}

func (o WebPolicyDelegateObject) BaseObject() objectivec.Object {
	return o.Object
}

// WebPolicyDelegateObjectFromID constructs a [WebPolicyDelegateObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func WebPolicyDelegateObjectFromID(id objc.ID) WebPolicyDelegateObject {
	return WebPolicyDelegateObject{
		Object: objectivec.ObjectFromID(id),
	}
}

// Decides whether to display content with a given MIME type.
//
// webView: The associated web view.
//
// type: The MIME type of the content.
//
// request: The request to load the content.
//
// frame: The frame for displaying the content.
//
// listener: The object that receives the policy decision.
//
// # Discussion
//
// This method is invoked during the process of loading content for `request`
// after the “ method in the [WebFrameLoadDelegate] protocol is called by the
// [WebView] object. The web view implements a policy decision by sending one
// of the [WebPolicyDecisionListener] protocol messages to `listener`.
//
// If you do not implement this method, the default behavior is used. The
// listener is told to ignore the MIME type unless `webView` specifies it can
// handle the type in its [canShowMIMEType(_:)] method.
//
// In some rare cases, multiple responses may be received for a single
// resource. This happens in the case of multipart/x-mixed-replace, also known
// as a “server push.” In this case, this method will be invoked multiple
// times.
//
// See: https://developer.apple.com/documentation/WebKit/WebPolicyDelegate/webView(_:decidePolicyForMIMEType:request:frame:decisionListener:)
//
// [canShowMIMEType(_:)]: https://developer.apple.com/documentation/WebKit/WebView-swift.class/canShowMIMEType(_:)
func (o WebPolicyDelegateObject) WebViewDecidePolicyForMIMETypeRequestFrameDecisionListener(webView IWebView, type_ string, request foundation.NSURLRequest, frame IWebFrame, listener WebPolicyDecisionListener) {
	objc.Send[struct{}](o.ID, objc.Sel("webView:decidePolicyForMIMEType:request:frame:decisionListener:"), webView, objc.String(type_), request, frame, listener)
}

// Routes a navigation action internally or to an external viewer.
//
// webView: The [WebView] object for which this object is the policy delegate.
//
// actionInformation: A description of the action that triggered the navigation request. The
// possible key-value pairs in this dictionary are defined in `Action
// Dictionary Keys`.
//
// request: The request for which the navigation is made.
//
// frame: The [WebFrame] object in which the action occurred.
//
// listener: The [WebPolicyDecisionListener] object that receives the policy decision.
//
// # Discussion
//
// This method is invoked when a navigation decision needs to be made. The web
// view implements a policy decision by sending one of the
// [WebPolicyDecisionListener] protocol messages to `listener`. This method is
// invoked whenever a server redirect is encountered, and before loading
// starts.
//
// If you do not implement this method, the default behavior is used. The
// listener handles the navigation internally if the request is for an error
// page or if the [canHandle(_:)] method of the [NSURLConnection] class
// returns true when passed `request`. Otherwise, the listener ignores the
// navigation, and it is handled externally.
//
// See: https://developer.apple.com/documentation/WebKit/WebPolicyDelegate/webView(_:decidePolicyForNavigationAction:request:frame:decisionListener:)
//
// [canHandle(_:)]: https://developer.apple.com/documentation/Foundation/NSURLConnection/canHandle(_:)
func (o WebPolicyDelegateObject) WebViewDecidePolicyForNavigationActionRequestFrameDecisionListener(webView IWebView, actionInformation foundation.INSDictionary, request foundation.NSURLRequest, frame IWebFrame, listener WebPolicyDecisionListener) {
	objc.Send[struct{}](o.ID, objc.Sel("webView:decidePolicyForNavigationAction:request:frame:decisionListener:"), webView, actionInformation, request, frame, listener)
}

// Decides whether to allow a targeted navigation event, such as opening a
// link in a new window.
//
// webView: The [WebView] object for which this object is the policy delegate.
//
// actionInformation: A description of the action that triggered the navigation request. The
// possible key-value pairs in this dictionary are defined in `Making content
// decisions`.
//
// request: The request for which the new window action is performed.
//
// frameName: The name of the new frame that contains the content returned from the
// request.
//
// listener: The [WebPolicyDecisionListener] object that receives the policy decision.
//
// # Discussion
//
// This method is invoked when a targeted navigation decision needs to be
// made. A targeted navigation typically opens a new window to display
// content. The receiver implements a policy decision by sending one of the
// [WebPolicyDecisionListener] protocol messages to `listener`. This method
// allows delegates to modify the behavior of targeted links which normally
// open a new window. Delegates might do something else, such as download or
// present the content in a special way. If this method sends [Use] to
// `listener` then the new window will be opened, and
// [WebViewDecidePolicyForNavigationActionRequestFrameDecisionListener] will
// be invoked with a [WebNavigationTypeOther] as the value for the
// [WebActionNavigationTypeKey] key in the action dictionary.
//
// The default behavior sends [Use] to `listener`.
//
// See: https://developer.apple.com/documentation/WebKit/WebPolicyDelegate/webView(_:decidePolicyForNewWindowAction:request:newFrameName:decisionListener:)
//
// [WebActionNavigationTypeKey]: https://developer.apple.com/documentation/WebKit/WebActionNavigationTypeKey
func (o WebPolicyDelegateObject) WebViewDecidePolicyForNewWindowActionRequestNewFrameNameDecisionListener(webView IWebView, actionInformation foundation.INSDictionary, request foundation.NSURLRequest, frameName string, listener WebPolicyDecisionListener) {
	objc.Send[struct{}](o.ID, objc.Sel("webView:decidePolicyForNewWindowAction:request:newFrameName:decisionListener:"), webView, actionInformation, request, objc.String(frameName), listener)
}

// Handles or drops events that were rejected by a policy maker.
//
// webView: The [WebView] object for which this object is the policy delegate.
//
// error: The error that occurred.
//
// frame: The frame in which the error occurred.
//
// # Discussion
//
// Delegates might implement this method to display or log an error message.
// If you do not implement this method, no action is taken.
//
// See: https://developer.apple.com/documentation/WebKit/WebPolicyDelegate/webView(_:unableToImplementPolicyWithError:frame:)
func (o WebPolicyDelegateObject) WebViewUnableToImplementPolicyWithErrorFrame(webView IWebView, error_ foundation.NSError, frame IWebFrame) {
	objc.Send[struct{}](o.ID, objc.Sel("webView:unableToImplementPolicyWithError:frame:"), webView, error_, frame)
}

// WebPolicyDelegateConfig holds optional typed callbacks for [WebPolicyDelegate] methods.
// Set non-nil fields to register the corresponding Objective-C delegate method.
// Methods with nil callbacks are not registered, so [NSObject.RespondsToSelector]
// returns false for them — matching the Objective-C delegate pattern exactly.
//
// See [Apple Documentation] for protocol details.
//
// [Apple Documentation]: https://developer.apple.com/documentation/webkit/webpolicydelegate
type WebPolicyDelegateConfig struct {

	// Instance Methods
	// WebViewUnableToImplementPolicyWithErrorFrame — Handles or drops events that were rejected by a policy maker.
	WebViewUnableToImplementPolicyWithErrorFrame func(webView WebView, error_ foundation.NSError, frame WebFrame)
}

// NewWebPolicyDelegate creates an Objective-C object implementing the [WebPolicyDelegate] protocol.
//
// The object implements only the methods set in config, so
// [NSObject.RespondsToSelector] reports optional delegate methods
// accurately. Objects with the same set of methods share one Objective-C
// class, registered on first use, so creating many of them costs no
// class or callback registration. The caller owns the returned object;
// config is dropped when it deallocates.
//
// The returned [WebPolicyDelegateObject] satisfies the [WebPolicyDelegate] interface
// and can be passed directly to SetDelegate and similar methods.
//
// See [Apple Documentation] for protocol details.
//
// [Apple Documentation]: https://developer.apple.com/documentation/webkit/webpolicydelegate
func NewWebPolicyDelegate(config WebPolicyDelegateConfig) WebPolicyDelegateObject {
	instance, err := delegateClassWebPolicyDelegate.New(&config, []bool{
		config.WebViewUnableToImplementPolicyWithErrorFrame != nil,
	})
	if err != nil {
		panic(fmt.Sprintf("NewWebPolicyDelegate: %v", err))
	}
	return WebPolicyDelegateObjectFromID(instance)
}

// delegateClassWebPolicyDelegate holds the Objective-C classes behind
// [NewWebPolicyDelegate]. Its methods are shared by every object and find the
// object's [WebPolicyDelegateConfig] with [objc.DelegateConfig].
var delegateClassWebPolicyDelegate = objc.NewDelegateClass("WebPolicyDelegate",
	objc.DelegateMethod{
		Selector: "webView:unableToImplementPolicyWithError:frame:",
		Fn: func(self objc.ID, _cmd objc.SEL, webViewID objc.ID, error_ID objc.ID, frameID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*WebPolicyDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.WebViewUnableToImplementPolicyWithErrorFrame == nil {
				return
			}
			fn := _delegateConfig.WebViewUnableToImplementPolicyWithErrorFrame
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("WebPolicyDelegate", "webView:unableToImplementPolicyWithError:frame:")
				}
			}()
			webView := WebViewFromID(webViewID)
			error_ := foundation.NSErrorFromID(error_ID)
			frame := WebFrameFromID(frameID)
			fn(webView, error_, frame)
			_delegateDone = true
		},
	},
)
