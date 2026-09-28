// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"fmt"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

var _ = fmt.Sprintf

// Web view resource load delegates implement this protocol to be notified on the progress of loading individual resources. Note that there can be hundreds of resources, such as images and other media, per page. So, if you just want to get page loading status see the WebFrameLoadDelegate protocol.
//
// See: https://developer.apple.com/documentation/WebKit/WebResourceLoadDelegate
type WebResourceLoadDelegate interface {
	objectivec.IObject
}

// WebResourceLoadDelegateObject wraps an existing Objective-C object that conforms to the WebResourceLoadDelegate protocol.
type WebResourceLoadDelegateObject struct {
	objectivec.Object
}

func (o WebResourceLoadDelegateObject) BaseObject() objectivec.Object {
	return o.Object
}

// WebResourceLoadDelegateObjectFromID constructs a [WebResourceLoadDelegateObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func WebResourceLoadDelegateObjectFromID(id objc.ID) WebResourceLoadDelegateObject {
	return WebResourceLoadDelegateObject{
		Object: objectivec.ObjectFromID(id),
	}
}

// Returns an identifier object used to track the progress of loading a single
// resource.
//
// sender: The web view that sent this message.
//
// request: The request that initiated this load for `dataSource`.
//
// dataSource: The data source for this web view.
//
// # Return Value
//
// An identifier object that is retained by `sender` and passed as a parameter
// to all other delegate messages pertaining to this resource.
//
// # Discussion
//
// Delegates might implement this method to begin tracking the progress of
// loading an individual resource. Note that this method is invoked once per
// load where as the
// [WebViewResourceWillSendRequestRedirectResponseFromDataSource] method may
// be invoked multiple times.
//
// See: https://developer.apple.com/documentation/WebKit/WebResourceLoadDelegate/webView(_:identifierForInitialRequest:from:)
func (o WebResourceLoadDelegateObject) WebViewIdentifierForInitialRequestFromDataSource(sender IWebView, request foundation.NSURLRequest, dataSource IWebDataSource) objectivec.IObject {
	rv := objc.Send[objc.ID](o.ID, objc.Sel("webView:identifierForInitialRequest:fromDataSource:"), sender, request, dataSource)
	return objectivec.Object{ID: rv}
}

// Invoked before a request is initiated for a resource and returns a possibly
// modified request.
//
// sender: The web view that sent this message.
//
// identifier: An identifier object used to track the resource being loaded by
// `dataSource`.
//
// request: The request that is sent.
//
// redirectResponse: The redirect server response. If `nil`, there is no redirect in progress.
//
// dataSource: The data source for this web view.
//
// # Return Value
//
// A possibly modified request.
//
// # Discussion
//
// Delegates might implement this method to modify resource requests before
// they are sent. Note that this method might be invoked multiple times per
// load (as a result of a server redirect) where as the
// [WebViewIdentifierForInitialRequestFromDataSource] method is invoked once.
//
// See: https://developer.apple.com/documentation/WebKit/WebResourceLoadDelegate/webView(_:resource:willSend:redirectResponse:from:)
func (o WebResourceLoadDelegateObject) WebViewResourceWillSendRequestRedirectResponseFromDataSource(sender IWebView, identifier objectivec.IObject, request foundation.NSURLRequest, redirectResponse foundation.NSURLResponse, dataSource IWebDataSource) foundation.NSURLRequest {
	rv := objc.Send[objc.ID](o.ID, objc.Sel("webView:resource:willSendRequest:redirectResponse:fromDataSource:"), sender, identifier, request, redirectResponse, dataSource)
	return foundation.NSURLRequestFromID(rv)
}

// Invoked when all of the data for a given resource is loaded.
//
// sender: The web view that sent this message.
//
// identifier: An identifier object used to track the resource being loaded by
// `dataSource`.
//
// dataSource: The data source for this web view.
//
// # Discussion
//
// The `identifier` parameter is used to track the resource being loaded by
// `dataSource`. Delegates might implement this method to update the load
// status of an individual resource.
//
// See: https://developer.apple.com/documentation/WebKit/WebResourceLoadDelegate/webView(_:resource:didFinishLoadingFrom:)
func (o WebResourceLoadDelegateObject) WebViewResourceDidFinishLoadingFromDataSource(sender IWebView, identifier objectivec.IObject, dataSource IWebDataSource) {
	objc.Send[struct{}](o.ID, objc.Sel("webView:resource:didFinishLoadingFromDataSource:"), sender, identifier, dataSource)
}

// Invoked after a resource has been loaded.
//
// sender: The web view that sent this message.
//
// identifier: An identifier object used to track the resource being loaded by
// `dataSource`.
//
// response: The reply that was received.
//
// dataSource: The data source for this web view.
//
// # Discussion
//
// In some rare cases, multiple responses may be received for a single
// resource. This happens in the case of multipart/x-mixed-replace, also known
// as a server push. In this case, delegates should assume that the progress
// of loading this resource restarts, and the expected content length may
// change.
//
// See: https://developer.apple.com/documentation/WebKit/WebResourceLoadDelegate/webView(_:resource:didReceive:from:)-22bdg
func (o WebResourceLoadDelegateObject) WebViewResourceDidReceiveResponseFromDataSource(sender IWebView, identifier objectivec.IObject, response foundation.NSURLResponse, dataSource IWebDataSource) {
	objc.Send[struct{}](o.ID, objc.Sel("webView:resource:didReceiveResponse:fromDataSource:"), sender, identifier, response, dataSource)
}

// Invoked when some of the data for a given resource has arrived.
//
// sender: The web view that sent this message.
//
// identifier: An identifier object used to track the resource being loaded by
// `dataSource`.
//
// length: The amount of incremental data received for this resource—the amount of
// data loaded since the last time this method was invoked for this resource,
// not the total amount received for this resource.
//
// The `length` parameter type was changed from type `unsigned int` to type
// [NSUInteger] in OS X v10.5.
//
// dataSource: The data source for this web view.
//
// # Discussion
//
// Delegates might implement this method to update the load status of an
// individual resource.
//
// See: https://developer.apple.com/documentation/WebKit/WebResourceLoadDelegate/webView(_:resource:didReceiveContentLength:from:)
func (o WebResourceLoadDelegateObject) WebViewResourceDidReceiveContentLengthFromDataSource(sender IWebView, identifier objectivec.IObject, length int, dataSource IWebDataSource) {
	objc.Send[struct{}](o.ID, objc.Sel("webView:resource:didReceiveContentLength:fromDataSource:"), sender, identifier, length, dataSource)
}

// Invoked when a resource failed to load.
//
// sender: The web view that sent this message.
//
// identifier: An identifier object used to track the resource being loaded by
// `dataSource`.
//
// error: The error that occurred loading that resource.
//
// dataSource: The data source for this web view.
//
// # Discussion
//
// Delegates might implement this method to display or log a detailed error
// message.
//
// See: https://developer.apple.com/documentation/WebKit/WebResourceLoadDelegate/webView(_:resource:didFailLoadingWithError:from:)
func (o WebResourceLoadDelegateObject) WebViewResourceDidFailLoadingWithErrorFromDataSource(sender IWebView, identifier objectivec.IObject, error_ foundation.NSError, dataSource IWebDataSource) {
	objc.Send[struct{}](o.ID, objc.Sel("webView:resource:didFailLoadingWithError:fromDataSource:"), sender, identifier, error_, dataSource)
}

// Invoked when a plug-in fails to load.
//
// sender: The web view that sent this message.
//
// error: The error that occurred during the process of loading that resource.
//
// The `userInfo` dictionary of `error` may contain additional information
// about the failure. If the `userInfo` dictionary is not `nil`, it may
// contain some or all of these key-value pairs. The value of the
// [NSErrorFailingURLKey] key is a URL string of the [SRC] attribute. The
// value of the [WebKitErrorPlugInNameKey] key is a string containing the
// plug-in’s name. The value for the [WebKitErrorPlugInPageURLStringKey] key
// is a URL string of the [PLUGINSPAGE] attribute. The value of the
// [WebKitErrorMIMETypeKey] key is a string of the [TYPE] attribute.
//
// dataSource: The data source for this web view.
//
// # Discussion
//
// This method might be invoked if a plug-in is not found, fails to load, or
// is not available for some reason. Delegates might implement this method to
// display or log a detailed error message. If you do not implement this
// method, no action is taken.
//
// See: https://developer.apple.com/documentation/WebKit/WebResourceLoadDelegate/webView(_:plugInFailedWithError:dataSource:)
//
// [WebKitErrorMIMETypeKey]: https://developer.apple.com/documentation/WebKit/WebKitErrorMIMETypeKey
// [WebKitErrorPlugInNameKey]: https://developer.apple.com/documentation/WebKit/WebKitErrorPlugInNameKey
// [WebKitErrorPlugInPageURLStringKey]: https://developer.apple.com/documentation/WebKit/WebKitErrorPlugInPageURLStringKey
func (o WebResourceLoadDelegateObject) WebViewPlugInFailedWithErrorDataSource(sender IWebView, error_ foundation.NSError, dataSource IWebDataSource) {
	objc.Send[struct{}](o.ID, objc.Sel("webView:plugInFailedWithError:dataSource:"), sender, error_, dataSource)
}

// Invoked when an authentication challenge has been received for a resource.
//
// sender: The web view that sent this message.
//
// identifier: An identifier object used to track the resource being loaded by
// `dataSource`.
//
// challenge: The authentication challenge that was received.
//
// dataSource: The data source for this web view.
//
// See: https://developer.apple.com/documentation/WebKit/WebResourceLoadDelegate/webView(_:resource:didReceive:from:)-54xbd
func (o WebResourceLoadDelegateObject) WebViewResourceDidReceiveAuthenticationChallengeFromDataSource(sender IWebView, identifier objectivec.IObject, challenge foundation.NSURLAuthenticationChallenge, dataSource IWebDataSource) {
	objc.Send[struct{}](o.ID, objc.Sel("webView:resource:didReceiveAuthenticationChallenge:fromDataSource:"), sender, identifier, challenge, dataSource)
}

// Invoked when an authentication challenge for a resource was canceled.
//
// sender: The web view that sent this message.
//
// identifier: An identifier object used to track the resource being loaded by
// `dataSource`.
//
// challenge: The authentication challenge that was canceled.
//
// dataSource: The data source for this web view.
//
// See: https://developer.apple.com/documentation/WebKit/WebResourceLoadDelegate/webView(_:resource:didCancel:from:)
func (o WebResourceLoadDelegateObject) WebViewResourceDidCancelAuthenticationChallengeFromDataSource(sender IWebView, identifier objectivec.IObject, challenge foundation.NSURLAuthenticationChallenge, dataSource IWebDataSource) {
	objc.Send[struct{}](o.ID, objc.Sel("webView:resource:didCancelAuthenticationChallenge:fromDataSource:"), sender, identifier, challenge, dataSource)
}

// WebResourceLoadDelegateConfig holds optional typed callbacks for [WebResourceLoadDelegate] methods.
// Set non-nil fields to register the corresponding Objective-C delegate method.
// Methods with nil callbacks are not registered, so [NSObject.RespondsToSelector]
// returns false for them — matching the Objective-C delegate pattern exactly.
//
// See [Apple Documentation] for protocol details.
//
// [Apple Documentation]: https://developer.apple.com/documentation/webkit/webresourceloaddelegate
type WebResourceLoadDelegateConfig struct {

	// Loading Content
	// WebViewPlugInFailedWithErrorDataSource — Invoked when a plug-in fails to load.
	WebViewPlugInFailedWithErrorDataSource func(sender WebView, error_ foundation.NSError, dataSource WebDataSource)
}

// NewWebResourceLoadDelegate creates an Objective-C object implementing the [WebResourceLoadDelegate] protocol.
//
// The object implements only the methods set in config, so
// [NSObject.RespondsToSelector] reports optional delegate methods
// accurately. Objects with the same set of methods share one Objective-C
// class, registered on first use, so creating many of them costs no
// class or callback registration. The caller owns the returned object;
// config is dropped when it deallocates.
//
// The returned [WebResourceLoadDelegateObject] satisfies the [WebResourceLoadDelegate] interface
// and can be passed directly to SetDelegate and similar methods.
//
// See [Apple Documentation] for protocol details.
//
// [Apple Documentation]: https://developer.apple.com/documentation/webkit/webresourceloaddelegate
func NewWebResourceLoadDelegate(config WebResourceLoadDelegateConfig) WebResourceLoadDelegateObject {
	instance, err := delegateClassWebResourceLoadDelegate.New(&config, []bool{
		config.WebViewPlugInFailedWithErrorDataSource != nil,
	})
	if err != nil {
		panic(fmt.Sprintf("NewWebResourceLoadDelegate: %v", err))
	}
	return WebResourceLoadDelegateObjectFromID(instance)
}

// delegateClassWebResourceLoadDelegate holds the Objective-C classes behind
// [NewWebResourceLoadDelegate]. Its methods are shared by every object and find the
// object's [WebResourceLoadDelegateConfig] with [objc.DelegateConfig].
var delegateClassWebResourceLoadDelegate = objc.NewDelegateClass("WebResourceLoadDelegate",
	objc.DelegateMethod{
		Selector: "webView:plugInFailedWithError:dataSource:",
		Fn: func(self objc.ID, _cmd objc.SEL, senderID objc.ID, error_ID objc.ID, dataSourceID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*WebResourceLoadDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.WebViewPlugInFailedWithErrorDataSource == nil {
				return
			}
			fn := _delegateConfig.WebViewPlugInFailedWithErrorDataSource
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("WebResourceLoadDelegate", "webView:plugInFailedWithError:dataSource:")
				}
			}()
			sender := WebViewFromID(senderID)
			error_ := foundation.NSErrorFromID(error_ID)
			dataSource := WebDataSourceFromID(dataSourceID)
			fn(sender, error_, dataSource)
			_delegateDone = true
		},
	},
)
