// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"fmt"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

var _ = fmt.Sprintf

// Methods for accepting or rejecting navigation changes, and for tracking the progress of navigation requests.
//
// See: https://developer.apple.com/documentation/WebKit/WKNavigationDelegate
type WKNavigationDelegate interface {
	objectivec.IObject
}

// WKNavigationDelegateObject wraps an existing Objective-C object that conforms to the WKNavigationDelegate protocol.
type WKNavigationDelegateObject struct {
	objectivec.Object
}

func (o WKNavigationDelegateObject) BaseObject() objectivec.Object {
	return o.Object
}

// WKNavigationDelegateObjectFromID constructs a [WKNavigationDelegateObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func WKNavigationDelegateObjectFromID(id objc.ID) WKNavigationDelegateObject {
	return WKNavigationDelegateObject{
		Object: objectivec.ObjectFromID(id),
	}
}

// Asks the delegate for permission to navigate to new content based on the
// specified preferences and action information.
//
// webView: The web view from which the navigation request began.
//
// navigationAction: Details about the action that triggered the navigation request.
//
// preferences: The default preferences to use when displaying the new webpage. Specify the
// default preferences for pages using the
// [WKWebViewConfiguration.DefaultWebpagePreferences] property of
// [WKWebViewConfiguration] when you create your web view.
//
// decisionHandler: A completion handler block to call with the results about whether to allow
// or cancel the navigation. This handler has no return value and takes the
// following parameters:
//
// policy: A constant that indicates whether to cancel or allow the
// navigation. For a list of possible values, see [WKNavigationActionPolicy].
// preferences: The set of preferences to apply to the page if the navigation
// is allowed. You may pass the object from the `preferences` parameter or
// configure a new preferences object and pass it instead.
//
// # Discussion
//
// Use this method to allow or deny a navigation request that originated with
// the specified action. The web view calls this method after the interaction
// occurs but before it attempts to load any content. If you implement this
// method, always execute the `decisionHandler` block at some point. You may
// execute it synchronously from your delegate method’s implementation, or
// execute it asynchronously after your method returns.
//
// If your delegate object implements this method, the web view doesn’t call
// the [WebViewDecidePolicyForNavigationResponseDecisionHandler] method.
//
// See: https://developer.apple.com/documentation/WebKit/WKNavigationDelegate/webView(_:decidePolicyFor:preferences:decisionHandler:)
//
// [WKNavigationActionPolicy]: https://developer.apple.com/documentation/WebKit/WKNavigationActionPolicy
func (o WKNavigationDelegateObject) WebViewDecidePolicyForNavigationActionPreferencesDecisionHandler(webView IWKWebView, navigationAction IWKNavigationAction, preferences IWKWebpagePreferences, decisionHandler IntWKWebpagePreferencesHandler) {
	_block3, _cleanup3 := NewIntWKWebpagePreferencesBlock(decisionHandler)
	defer _cleanup3()
	objc.Send[struct{}](o.ID, objc.Sel("webView:decidePolicyForNavigationAction:preferences:decisionHandler:"), webView, navigationAction, preferences, _block3)
}

// Asks the delegate for permission to navigate to new content based on the
// specified action information.
//
// webView: The web view from which the navigation request began.
//
// navigationAction: Details about the action that triggered the navigation request.
//
// decisionHandler: A completion handler block to call with the results about whether to allow
// or cancel the navigation. This handler has no return value and takes the
// following parameter:
//
// policy: A constant that indicates whether to cancel or allow the
// navigation. For a list of possible values, see [WKNavigationActionPolicy].
//
// # Discussion
//
// Use this method to allow or deny a navigation request that originated with
// the specified action. The web view calls this method after the interaction
// occurs but before it attempts to load any content. If you implement this
// method, always execute the `decisionHandler` block at some point. You may
// execute it synchronously from your delegate method’s implementation, or
// execute it asynchronously after your method returns.
//
// If your delegate object implements the
// [WebViewDecidePolicyForNavigationActionPreferencesDecisionHandler] method,
// the web view doesn’t call this method.
//
// See: https://developer.apple.com/documentation/WebKit/WKNavigationDelegate/webView(_:decidePolicyFor:decisionHandler:)-2ni62
//
// [WKNavigationActionPolicy]: https://developer.apple.com/documentation/WebKit/WKNavigationActionPolicy
func (o WKNavigationDelegateObject) WebViewDecidePolicyForNavigationActionDecisionHandler(webView IWKWebView, navigationAction IWKNavigationAction, decisionHandler WKNavigationActionPolicyHandler) {
	_block2, _cleanup2 := NewWKNavigationActionPolicyBlock(decisionHandler)
	defer _cleanup2()
	objc.Send[struct{}](o.ID, objc.Sel("webView:decidePolicyForNavigationAction:decisionHandler:"), webView, navigationAction, _block2)
}

// Asks the delegate for permission to navigate to new content after the
// response to the navigation request is known.
//
// webView: The web view from which the navigation request began.
//
// navigationResponse: Descriptive information about the navigation response.
//
// decisionHandler: A completion handler block to call with the results about whether to allow
// or cancel the navigation. This handler has no return value and takes the
// following parameter:
//
// policy: A constant that indicates whether to cancel or allow the
// navigation. For a list of possible values, see
// [WKNavigationResponsePolicy].
//
// # Discussion
//
// Use this method to allow or deny a navigation request after the web view
// receives the response to its original URL request. The `navigationResponse`
// parameter contains the details of the response, including the type of data
// that the response contains. If you implement this method, always execute
// the `decisionHandler` block at some point. You may execute it synchronously
// from your delegate method’s implementation, or execute it asynchronously
// after your method returns.
//
// See: https://developer.apple.com/documentation/WebKit/WKNavigationDelegate/webView(_:decidePolicyFor:decisionHandler:)-19mn2
//
// [WKNavigationResponsePolicy]: https://developer.apple.com/documentation/WebKit/WKNavigationResponsePolicy
func (o WKNavigationDelegateObject) WebViewDecidePolicyForNavigationResponseDecisionHandler(webView IWKWebView, navigationResponse IWKNavigationResponse, decisionHandler WKNavigationResponsePolicyHandler) {
	_block2, _cleanup2 := NewWKNavigationResponsePolicyBlock(decisionHandler)
	defer _cleanup2()
	objc.Send[struct{}](o.ID, objc.Sel("webView:decidePolicyForNavigationResponse:decisionHandler:"), webView, navigationResponse, _block2)
}

// Tells the delegate that navigation from the main frame has started.
//
// webView: The web view that is loading the content.
//
// navigation: The navigation object associated with the load request.
//
// # Discussion
//
// The web view calls this method after it receives provisional approval to
// process a navigation request, but before it receives a response to that
// request.
//
// See: https://developer.apple.com/documentation/WebKit/WKNavigationDelegate/webView(_:didStartProvisionalNavigation:)
func (o WKNavigationDelegateObject) WebViewDidStartProvisionalNavigation(webView IWKWebView, navigation IWKNavigation) {
	objc.Send[struct{}](o.ID, objc.Sel("webView:didStartProvisionalNavigation:"), webView, navigation)
}

// Tells the delegate that the web view received a server redirect for a
// request.
//
// webView: The web view that is loading the content.
//
// navigation: The navigation object that received a server redirect.
//
// See: https://developer.apple.com/documentation/WebKit/WKNavigationDelegate/webView(_:didReceiveServerRedirectForProvisionalNavigation:)
func (o WKNavigationDelegateObject) WebViewDidReceiveServerRedirectForProvisionalNavigation(webView IWKWebView, navigation IWKNavigation) {
	objc.Send[struct{}](o.ID, objc.Sel("webView:didReceiveServerRedirectForProvisionalNavigation:"), webView, navigation)
}

// Tells the delegate that the web view has started to receive content for the
// main frame.
//
// webView: The web view that is loading the content.
//
// navigation: The navigation object that uniquely identifies the load request.
//
// # Discussion
//
// After the navigation delegate’s
// [WebViewDecidePolicyForNavigationResponseDecisionHandler] method approves
// the navigation response, the web view begins processing it. As changes
// become ready, the web view calls this method immediately before it starts
// to update the main frame.
//
// See: https://developer.apple.com/documentation/WebKit/WKNavigationDelegate/webView(_:didCommit:)
func (o WKNavigationDelegateObject) WebViewDidCommitNavigation(webView IWKWebView, navigation IWKNavigation) {
	objc.Send[struct{}](o.ID, objc.Sel("webView:didCommitNavigation:"), webView, navigation)
}

// Tells the delegate that navigation is complete.
//
// webView: The web view that loaded the content.
//
// navigation: The navigation object that finished.
//
// See: https://developer.apple.com/documentation/WebKit/WKNavigationDelegate/webView(_:didFinish:)
func (o WKNavigationDelegateObject) WebViewDidFinishNavigation(webView IWKWebView, navigation IWKNavigation) {
	objc.Send[struct{}](o.ID, objc.Sel("webView:didFinishNavigation:"), webView, navigation)
}

// Asks the delegate to respond to an authentication challenge.
//
// webView: The web view that receives the authentication challenge.
//
// challenge: The authentication challenge.
//
// completionHandler: A completion handler block to execute with the response. This handler has
// no return value and takes the following parameters:
//
// disposition: The option to use to handle the challenge. For a list of
// options, see [URLSession.AuthChallengeDisposition]. credential: The
// credential to use for authentication when the `disposition` parameter
// contains the value [URLSession.AuthChallengeDisposition.useCredential].
// Specify `nil` to continue without a credential.
//
// # Discussion
//
// If you don’t implement this method, the web view responds to the
// authentication challenge with the
// [URLSession.AuthChallengeDisposition.rejectProtectionSpace] disposition.
//
// See: https://developer.apple.com/documentation/WebKit/WKNavigationDelegate/webView(_:didReceive:completionHandler:)
//
// [URLSession.AuthChallengeDisposition.useCredential]: https://developer.apple.com/documentation/Foundation/URLSession/AuthChallengeDisposition/useCredential
// [URLSession.AuthChallengeDisposition]: https://developer.apple.com/documentation/Foundation/URLSession/AuthChallengeDisposition
// [URLSession.AuthChallengeDisposition.rejectProtectionSpace]: https://developer.apple.com/documentation/Foundation/URLSession/AuthChallengeDisposition/rejectProtectionSpace
func (o WKNavigationDelegateObject) WebViewDidReceiveAuthenticationChallengeCompletionHandler(webView IWKWebView, challenge foundation.NSURLAuthenticationChallenge, completionHandler IntURLCredentialHandler) {
	_block2, _cleanup2 := NewIntURLCredentialBlock(completionHandler)
	defer _cleanup2()
	objc.Send[struct{}](o.ID, objc.Sel("webView:didReceiveAuthenticationChallenge:completionHandler:"), webView, challenge, _block2)
}

// Asks the delegate whether to continue with a connection that uses a
// deprecated version of TLS.
//
// webView: The web view that receives the authentication challenge.
//
// challenge: The authentication challenge.
//
// decisionHandler: The completion handler block to execute with the decision. This handler has
// no return value and takes the following parameter:
//
// decision: A Boolean value that indicates whether to continue to use a
// deprecated version of TLS. Specify true to continue, or false to reject the
// connection.
//
// # Discussion
//
// If you don’t implement this method, the web view uses system settings to
// determine whether to allow the use of deprecated versions of TLS.
//
// See: https://developer.apple.com/documentation/WebKit/WKNavigationDelegate/webView(_:authenticationChallenge:shouldAllowDeprecatedTLS:)
func (o WKNavigationDelegateObject) WebViewAuthenticationChallengeShouldAllowDeprecatedTLS(webView IWKWebView, challenge foundation.NSURLAuthenticationChallenge, decisionHandler BoolHandler) {
	_block2, _cleanup2 := NewBoolBlock(decisionHandler)
	defer _cleanup2()
	objc.Send[struct{}](o.ID, objc.Sel("webView:authenticationChallenge:shouldAllowDeprecatedTLS:"), webView, challenge, _block2)
}

// Tells the delegate that an error occurred during navigation.
//
// webView: The web view that reported the error.
//
// navigation: The navigation object for the operation. This object corresponds to a
// [WKNavigation] object that WebKit returned when the load operation began.
// You use it to track the progress of that operation.
//
// error: The error that occurred.
//
// See: https://developer.apple.com/documentation/WebKit/WKNavigationDelegate/webView(_:didFail:withError:)
func (o WKNavigationDelegateObject) WebViewDidFailNavigationWithError(webView IWKWebView, navigation IWKNavigation, error_ foundation.NSError) {
	objc.Send[struct{}](o.ID, objc.Sel("webView:didFailNavigation:withError:"), webView, navigation, error_)
}

// Tells the delegate that an error occurred during the early navigation
// process.
//
// webView: The web view that called the delegate method.
//
// navigation: The navigation object for the operation. This object corresponds to a
// [WKNavigation] object that WebKit returned when the load operation began.
// You use it to track the progress of that operation.
//
// error: The error that occurred.
//
// See: https://developer.apple.com/documentation/WebKit/WKNavigationDelegate/webView(_:didFailProvisionalNavigation:withError:)
func (o WKNavigationDelegateObject) WebViewDidFailProvisionalNavigationWithError(webView IWKWebView, navigation IWKNavigation, error_ foundation.NSError) {
	objc.Send[struct{}](o.ID, objc.Sel("webView:didFailProvisionalNavigation:withError:"), webView, navigation, error_)
}

// Tells the delegate that the web view’s content process was terminated.
//
// webView: The web view whose underlying web content process was terminated.
//
// # Discussion
//
// Web views use a separate process to render and manage web content. WebKit
// calls this method when the process for the specified web view terminates
// for any reason.
//
// See: https://developer.apple.com/documentation/WebKit/WKNavigationDelegate/webViewWebContentProcessDidTerminate(_:)
func (o WKNavigationDelegateObject) WebViewWebContentProcessDidTerminate(webView IWKWebView) {
	objc.Send[struct{}](o.ID, objc.Sel("webViewWebContentProcessDidTerminate:"), webView)
}

// Tells the delegate that a navigation response became a download.
//
// webView: The web view in which the navigation response took place.
//
// navigationResponse: Descriptive information about the navigation response that turned into a
// download.
//
// download: An object that represents the download of a web resource.
//
// # Discussion
//
// Implement this method to begin tracking download progress.
//
// See: https://developer.apple.com/documentation/WebKit/WKNavigationDelegate/webView(_:navigationResponse:didBecome:)
func (o WKNavigationDelegateObject) WebViewNavigationResponseDidBecomeDownload(webView IWKWebView, navigationResponse IWKNavigationResponse, download IWKDownload) {
	objc.Send[struct{}](o.ID, objc.Sel("webView:navigationResponse:didBecomeDownload:"), webView, navigationResponse, download)
}

// Tells the delegate that a navigation action became a download.
//
// webView: The web view in which the navigation action took place.
//
// navigationAction: Descriptive information about the navigation response that turned into a
// download.
//
// download: An object that represents the download of a web resource.
//
// # Discussion
//
// Implement this method to begin tracking download progress.
//
// See: https://developer.apple.com/documentation/WebKit/WKNavigationDelegate/webView(_:navigationAction:didBecome:)
func (o WKNavigationDelegateObject) WebViewNavigationActionDidBecomeDownload(webView IWKWebView, navigationAction IWKNavigationAction, download IWKDownload) {
	objc.Send[struct{}](o.ID, objc.Sel("webView:navigationAction:didBecomeDownload:"), webView, navigationAction, download)
}

// See: https://developer.apple.com/documentation/WebKit/WKNavigationDelegate/webView(_:shouldGoTo:willUseInstantBack:completionHandler:)
func (o WKNavigationDelegateObject) WebViewShouldGoToBackForwardListItemWillUseInstantBackCompletionHandler(webView IWKWebView, backForwardListItem IWKBackForwardListItem, willUseInstantBack bool, completionHandler BoolHandler) {
	_block3, _cleanup3 := NewBoolBlock(completionHandler)
	defer _cleanup3()
	objc.Send[struct{}](o.ID, objc.Sel("webView:shouldGoToBackForwardListItem:willUseInstantBack:completionHandler:"), webView, backForwardListItem, willUseInstantBack, _block3)
}

// WKNavigationDelegateConfig holds optional typed callbacks for [WKNavigationDelegate] methods.
// Set non-nil fields to register the corresponding Objective-C delegate method.
// Methods with nil callbacks are not registered, so [NSObject.RespondsToSelector]
// returns false for them — matching the Objective-C delegate pattern exactly.
//
// See [Apple Documentation] for protocol details.
//
// [Apple Documentation]: https://developer.apple.com/documentation/webkit/wknavigationdelegate
type WKNavigationDelegateConfig struct {

	// Tracking the load progress of a request
	// WebViewDidStartProvisionalNavigation — Tells the delegate that navigation from the main frame has started.
	WebViewDidStartProvisionalNavigation func(webView WKWebView, navigation WKNavigation)
	// WebViewDidReceiveServerRedirectForProvisionalNavigation — Tells the delegate that the web view received a server redirect for a request.
	WebViewDidReceiveServerRedirectForProvisionalNavigation func(webView WKWebView, navigation WKNavigation)

	// Responding to navigation errors
	// WebViewDidFailProvisionalNavigationWithError — Tells the delegate that an error occurred during the early navigation process.
	WebViewDidFailProvisionalNavigationWithError func(webView WKWebView, navigation WKNavigation, error_ foundation.NSError)
	// WebViewWebContentProcessDidTerminate — Tells the delegate that the web view’s content process was terminated.
	WebViewWebContentProcessDidTerminate func(webView WKWebView)

	// Other Methods
	// WebViewDidCommitNavigation — Tells the delegate that the web view has started to receive content for the main frame.
	WebViewDidCommitNavigation func(webView WKWebView, navigation WKNavigation)
	// WebViewDidFinishNavigation — Tells the delegate that navigation is complete.
	WebViewDidFinishNavigation func(webView WKWebView, navigation WKNavigation)
	// WebViewDidFailNavigationWithError — Tells the delegate that an error occurred during navigation.
	WebViewDidFailNavigationWithError func(webView WKWebView, navigation WKNavigation, error_ foundation.NSError)
	// WebViewNavigationResponseDidBecomeDownload — Tells the delegate that a navigation response became a download.
	WebViewNavigationResponseDidBecomeDownload func(webView WKWebView, navigationResponse WKNavigationResponse, download WKDownload)
	// WebViewNavigationActionDidBecomeDownload — Tells the delegate that a navigation action became a download.
	WebViewNavigationActionDidBecomeDownload func(webView WKWebView, navigationAction WKNavigationAction, download WKDownload)
}

// NewWKNavigationDelegate creates an Objective-C object implementing the [WKNavigationDelegate] protocol.
//
// The object implements only the methods set in config, so
// [NSObject.RespondsToSelector] reports optional delegate methods
// accurately. Objects with the same set of methods share one Objective-C
// class, registered on first use, so creating many of them costs no
// class or callback registration. The caller owns the returned object;
// config is dropped when it deallocates.
//
// The returned [WKNavigationDelegateObject] satisfies the [WKNavigationDelegate] interface
// and can be passed directly to SetDelegate and similar methods.
//
// See [Apple Documentation] for protocol details.
//
// [Apple Documentation]: https://developer.apple.com/documentation/webkit/wknavigationdelegate
func NewWKNavigationDelegate(config WKNavigationDelegateConfig) WKNavigationDelegateObject {
	instance, err := delegateClassWKNavigationDelegate.New(&config, []bool{
		config.WebViewDidStartProvisionalNavigation != nil,
		config.WebViewDidReceiveServerRedirectForProvisionalNavigation != nil,
		config.WebViewDidCommitNavigation != nil,
		config.WebViewDidFinishNavigation != nil,
		config.WebViewDidFailNavigationWithError != nil,
		config.WebViewDidFailProvisionalNavigationWithError != nil,
		config.WebViewWebContentProcessDidTerminate != nil,
		config.WebViewNavigationResponseDidBecomeDownload != nil,
		config.WebViewNavigationActionDidBecomeDownload != nil,
	})
	if err != nil {
		panic(fmt.Sprintf("NewWKNavigationDelegate: %v", err))
	}
	return WKNavigationDelegateObjectFromID(instance)
}

// delegateClassWKNavigationDelegate holds the Objective-C classes behind
// [NewWKNavigationDelegate]. Its methods are shared by every object and find the
// object's [WKNavigationDelegateConfig] with [objc.DelegateConfig].
var delegateClassWKNavigationDelegate = objc.NewDelegateClass("WKNavigationDelegate",
	objc.DelegateMethod{
		Selector: "webView:didStartProvisionalNavigation:",
		Fn: func(self objc.ID, _cmd objc.SEL, webViewID objc.ID, navigationID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*WKNavigationDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.WebViewDidStartProvisionalNavigation == nil {
				return
			}
			fn := _delegateConfig.WebViewDidStartProvisionalNavigation
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("WKNavigationDelegate", "webView:didStartProvisionalNavigation:")
				}
			}()
			webView := WKWebViewFromID(webViewID)
			navigation := WKNavigationFromID(navigationID)
			fn(webView, navigation)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "webView:didReceiveServerRedirectForProvisionalNavigation:",
		Fn: func(self objc.ID, _cmd objc.SEL, webViewID objc.ID, navigationID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*WKNavigationDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.WebViewDidReceiveServerRedirectForProvisionalNavigation == nil {
				return
			}
			fn := _delegateConfig.WebViewDidReceiveServerRedirectForProvisionalNavigation
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("WKNavigationDelegate", "webView:didReceiveServerRedirectForProvisionalNavigation:")
				}
			}()
			webView := WKWebViewFromID(webViewID)
			navigation := WKNavigationFromID(navigationID)
			fn(webView, navigation)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "webView:didCommitNavigation:",
		Fn: func(self objc.ID, _cmd objc.SEL, webViewID objc.ID, navigationID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*WKNavigationDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.WebViewDidCommitNavigation == nil {
				return
			}
			fn := _delegateConfig.WebViewDidCommitNavigation
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("WKNavigationDelegate", "webView:didCommitNavigation:")
				}
			}()
			webView := WKWebViewFromID(webViewID)
			navigation := WKNavigationFromID(navigationID)
			fn(webView, navigation)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "webView:didFinishNavigation:",
		Fn: func(self objc.ID, _cmd objc.SEL, webViewID objc.ID, navigationID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*WKNavigationDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.WebViewDidFinishNavigation == nil {
				return
			}
			fn := _delegateConfig.WebViewDidFinishNavigation
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("WKNavigationDelegate", "webView:didFinishNavigation:")
				}
			}()
			webView := WKWebViewFromID(webViewID)
			navigation := WKNavigationFromID(navigationID)
			fn(webView, navigation)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "webView:didFailNavigation:withError:",
		Fn: func(self objc.ID, _cmd objc.SEL, webViewID objc.ID, navigationID objc.ID, error_ID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*WKNavigationDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.WebViewDidFailNavigationWithError == nil {
				return
			}
			fn := _delegateConfig.WebViewDidFailNavigationWithError
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("WKNavigationDelegate", "webView:didFailNavigation:withError:")
				}
			}()
			webView := WKWebViewFromID(webViewID)
			navigation := WKNavigationFromID(navigationID)
			error_ := foundation.NSErrorFromID(error_ID)
			fn(webView, navigation, error_)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "webView:didFailProvisionalNavigation:withError:",
		Fn: func(self objc.ID, _cmd objc.SEL, webViewID objc.ID, navigationID objc.ID, error_ID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*WKNavigationDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.WebViewDidFailProvisionalNavigationWithError == nil {
				return
			}
			fn := _delegateConfig.WebViewDidFailProvisionalNavigationWithError
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("WKNavigationDelegate", "webView:didFailProvisionalNavigation:withError:")
				}
			}()
			webView := WKWebViewFromID(webViewID)
			navigation := WKNavigationFromID(navigationID)
			error_ := foundation.NSErrorFromID(error_ID)
			fn(webView, navigation, error_)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "webViewWebContentProcessDidTerminate:",
		Fn: func(self objc.ID, _cmd objc.SEL, webViewID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*WKNavigationDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.WebViewWebContentProcessDidTerminate == nil {
				return
			}
			fn := _delegateConfig.WebViewWebContentProcessDidTerminate
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("WKNavigationDelegate", "webViewWebContentProcessDidTerminate:")
				}
			}()
			webView := WKWebViewFromID(webViewID)
			fn(webView)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "webView:navigationResponse:didBecomeDownload:",
		Fn: func(self objc.ID, _cmd objc.SEL, webViewID objc.ID, navigationResponseID objc.ID, downloadID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*WKNavigationDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.WebViewNavigationResponseDidBecomeDownload == nil {
				return
			}
			fn := _delegateConfig.WebViewNavigationResponseDidBecomeDownload
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("WKNavigationDelegate", "webView:navigationResponse:didBecomeDownload:")
				}
			}()
			webView := WKWebViewFromID(webViewID)
			navigationResponse := WKNavigationResponseFromID(navigationResponseID)
			download := WKDownloadFromID(downloadID)
			fn(webView, navigationResponse, download)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "webView:navigationAction:didBecomeDownload:",
		Fn: func(self objc.ID, _cmd objc.SEL, webViewID objc.ID, navigationActionID objc.ID, downloadID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*WKNavigationDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.WebViewNavigationActionDidBecomeDownload == nil {
				return
			}
			fn := _delegateConfig.WebViewNavigationActionDidBecomeDownload
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("WKNavigationDelegate", "webView:navigationAction:didBecomeDownload:")
				}
			}()
			webView := WKWebViewFromID(webViewID)
			navigationAction := WKNavigationActionFromID(navigationActionID)
			download := WKDownloadFromID(downloadID)
			fn(webView, navigationAction, download)
			_delegateDone = true
		},
	},
)
