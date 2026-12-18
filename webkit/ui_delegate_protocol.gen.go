// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"fmt"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

var _ = fmt.Sprintf

// The methods for presenting native user interface elements on behalf of a webpage.
//
// See: https://developer.apple.com/documentation/WebKit/WKUIDelegate
type WKUIDelegate interface {
	objectivec.IObject
}

// WKUIDelegateObject wraps an existing Objective-C object that conforms to the WKUIDelegate protocol.
type WKUIDelegateObject struct {
	objectivec.Object
}

func (o WKUIDelegateObject) BaseObject() objectivec.Object {
	return o.Object
}

// WKUIDelegateObjectFromID constructs a [WKUIDelegateObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func WKUIDelegateObjectFromID(id objc.ID) WKUIDelegateObject {
	return WKUIDelegateObject{
		Object: objectivec.ObjectFromID(id),
	}
}

// Creates a new web view.
//
// webView: The web view invoking the delegate method.
//
// configuration: The configuration to use when creating the new web view.
//
// navigationAction: The navigation action causing the new web view to be created.
//
// windowFeatures: Window features requested by the webpage.
//
// # Return Value
//
// A new web view or `nil`.
//
// # Discussion
//
// The web view returned must be created with the specified configuration.
// WebKit loads the request in the returned web view.
//
// See: https://developer.apple.com/documentation/WebKit/WKUIDelegate/webView(_:createWebViewWith:for:windowFeatures:)
func (o WKUIDelegateObject) WebViewCreateWebViewWithConfigurationForNavigationActionWindowFeatures(webView IWKWebView, configuration IWKWebViewConfiguration, navigationAction IWKNavigationAction, windowFeatures IWKWindowFeatures) IWKWebView {
	rv := objc.Send[objc.ID](o.ID, objc.Sel("webView:createWebViewWithConfiguration:forNavigationAction:windowFeatures:"), webView, configuration, navigationAction, windowFeatures)
	return WKWebViewFromID(rv)
}

// Notifies your app that the DOM window closed successfully.
//
// webView: The web view invoking the delegate method.
//
// # Discussion
//
// Your app should remove the web view from the view hierarchy and update the
// UI as needed, for instance by closing the containing browser tab or window.
//
// See: https://developer.apple.com/documentation/WebKit/WKUIDelegate/webViewDidClose(_:)
func (o WKUIDelegateObject) WebViewDidClose(webView IWKWebView) {
	objc.Send[struct{}](o.ID, objc.Sel("webViewDidClose:"), webView)
}

// Displays a JavaScript alert panel.
//
// webView: The web view invoking the delegate method.
//
// message: The message to be displayed.
//
// frame: Information about the frame whose JavaScript process initiated this call.
//
// completionHandler: The completion handler to call after the alert panel has been dismissed.
//
// # Discussion
//
// For user security, implementations of this method should call attention to
// the fact that a specific website controls the content in this panel. A
// simple formula for identifying the controlling website is
// `frame.Request().URL.Host()`. The panel should have a single OK button.
//
// See: https://developer.apple.com/documentation/WebKit/WKUIDelegate/webView(_:runJavaScriptAlertPanelWithMessage:initiatedByFrame:completionHandler:)
func (o WKUIDelegateObject) WebViewRunJavaScriptAlertPanelWithMessageInitiatedByFrameCompletionHandler(webView IWKWebView, message string, frame IWKFrameInfo, completionHandler VoidHandler) {
	_block3, _cleanup3 := NewVoidBlock(completionHandler)
	defer _cleanup3()
	objc.Send[struct{}](o.ID, objc.Sel("webView:runJavaScriptAlertPanelWithMessage:initiatedByFrame:completionHandler:"), webView, objc.String(message), frame, _block3)
}

// Displays a JavaScript confirm panel.
//
// webView: The web view invoking the delegate method.
//
// message: The message to be displayed.
//
// frame: Information about the frame whose JavaScript process initiated this call.
//
// completionHandler: The completion handler to call after the confirm panel has been dismissed.
// Pass true if the user chose OK, and pass false if the user chose Cancel.
//
// # Discussion
//
// For user security, implementations of this method should call attention to
// the fact that a specific website controls the content in this panel. A
// simple formula for identifying the controlling website is
// `frame.Request().URL.Host()`. The panel should have two buttons, typically
// OK and Cancel.
//
// See: https://developer.apple.com/documentation/WebKit/WKUIDelegate/webView(_:runJavaScriptConfirmPanelWithMessage:initiatedByFrame:completionHandler:)
func (o WKUIDelegateObject) WebViewRunJavaScriptConfirmPanelWithMessageInitiatedByFrameCompletionHandler(webView IWKWebView, message string, frame IWKFrameInfo, completionHandler BoolHandler) {
	_block3, _cleanup3 := NewBoolBlock(completionHandler)
	defer _cleanup3()
	objc.Send[struct{}](o.ID, objc.Sel("webView:runJavaScriptConfirmPanelWithMessage:initiatedByFrame:completionHandler:"), webView, objc.String(message), frame, _block3)
}

// Displays a JavaScript text input panel.
//
// webView: The web view invoking the delegate method.
//
// prompt: The message to be displayed.
//
// defaultText: The initial text to display in the text entry field.
//
// frame: Information about the frame whose JavaScript process initiated this call.
//
// completionHandler: The completion handler to call after the text input panel has been
// dismissed. Pass the entered text if the user chose OK, otherwise `nil`.
//
// # Discussion
//
// For user security, implementations of this method should call attention to
// the fact that a specific website controls the content in this panel. A
// simple formula for identifying the controlling website is
// `frame.Request().URL.Host()`. The panel should have two buttons (typically
// OK and Cancel) and a field in which to enter text.
//
// See: https://developer.apple.com/documentation/WebKit/WKUIDelegate/webView(_:runJavaScriptTextInputPanelWithPrompt:defaultText:initiatedByFrame:completionHandler:)
func (o WKUIDelegateObject) WebViewRunJavaScriptTextInputPanelWithPromptDefaultTextInitiatedByFrameCompletionHandler(webView IWKWebView, prompt string, defaultText string, frame IWKFrameInfo, completionHandler StringHandler) {
	_block4, _cleanup4 := NewStringBlock(completionHandler)
	defer _cleanup4()
	objc.Send[struct{}](o.ID, objc.Sel("webView:runJavaScriptTextInputPanelWithPrompt:defaultText:initiatedByFrame:completionHandler:"), webView, objc.String(prompt), objc.String(defaultText), frame, _block4)
}

// Displays a custom Lockdown Mode first use message.
//
// webView: The web view that is requesting to display the Lockdown Mode first use
// dialog.
//
// message: The message for the web view to display if the delegate does not display
// the first use dialog.
//
// completionHandler: A block you must invoke to resume after the web view displays the first use
// dialog. The block does not return a value, and accepts the following
// parameter:
//
// dialogResult: A display result case that indicates how the method handled
// the display request.
//
// # Discussion
//
// Implement this method to display a custom Lockdown Mode message, or to
// suppress the message. Return, or call the completion handler, with a
// [WKDialogResult] case that indicates how your method handled the display
// request. For more information about Lockdown Mode, see [About Lockdown
// Mode].
//
// If you don’t implement this method, the web view displays the default
// message.
//
// See: https://developer.apple.com/documentation/WebKit/WKUIDelegate/webView(_:showLockdownModeFirstUseMessage:completionHandler:)
//
// [About Lockdown Mode]: https://support.apple.com/en-us/HT212650
// [WKDialogResult]: https://developer.apple.com/documentation/WebKit/WKDialogResult
func (o WKUIDelegateObject) WebViewShowLockdownModeFirstUseMessageCompletionHandler(webView IWKWebView, message string, completionHandler WKDialogResultHandler) {
	_block2, _cleanup2 := NewWKDialogResultBlock(completionHandler)
	defer _cleanup2()
	objc.Send[struct{}](o.ID, objc.Sel("webView:showLockdownModeFirstUseMessage:completionHandler:"), webView, objc.String(message), _block2)
}

// Displays a file upload panel.
//
// webView: The web view that invokes the delegate method.
//
// parameters: The parameters that describe the file upload control.
//
// frame: The frame with the file upload control that initiates the call.
//
// completionHandler: The completion handler the system calls after a person dismisses the open
// panel. Pass the selected URLs if the person selects “OK”, otherwise
// pass `nil`.
//
// # Discussion
//
// Implement this method to customize the upload panel. To disable file
// uploads, implement this method to return `nil`.
//
// - By default on macOS, file uploads are disabled if you don’t implement
// this method. - By default on iOS, file uploads are enabled if you don’t
// implement this method.
//
// See: https://developer.apple.com/documentation/WebKit/WKUIDelegate/webView(_:runOpenPanelWith:initiatedByFrame:completionHandler:)
func (o WKUIDelegateObject) WebViewRunOpenPanelWithParametersInitiatedByFrameCompletionHandler(webView IWKWebView, parameters IWKOpenPanelParameters, frame IWKFrameInfo, completionHandler NSURLArrayHandler) {
	_block3, _cleanup3 := NewNSURLArrayBlock(completionHandler)
	defer _cleanup3()
	objc.Send[struct{}](o.ID, objc.Sel("webView:runOpenPanelWithParameters:initiatedByFrame:completionHandler:"), webView, parameters, frame, _block3)
}

// Tells the delegate that a contextual menu interaction began.
//
// webView: The web view in which the interaction occurred.
//
// elementInfo: An object that contains information about the element involved in the
// interaction.
//
// completionHandler: The completion handler for you to call with information about how you want
// to handle the interaction. This handler block has no return value and takes
// the following parameter:
//
// configuration: The [UIContextMenuConfiguration] object that contains the
// details of how you want to handle the interaction. Specify `nil` for this
// parameter if you don’t want to show a contextual menu.
//
// See: https://developer.apple.com/documentation/WebKit/WKUIDelegate/webView(_:contextMenuConfigurationForElement:completionHandler:)
//
// [UIContextMenuConfiguration]: https://developer.apple.com/documentation/UIKit/UIContextMenuConfiguration
func (o WKUIDelegateObject) WebViewContextMenuConfigurationForElementCompletionHandler(webView IWKWebView, elementInfo *uintptr, completionHandler UIContextMenuConfigurationHandler) {
	_block2, _cleanup2 := NewUIContextMenuConfigurationBlock(completionHandler)
	defer _cleanup2()
	objc.Send[struct{}](o.ID, objc.Sel("webView:contextMenuConfigurationForElement:completionHandler:"), webView, elementInfo, _block2)
}

// Provides the delegate with the animator object that the web view uses to
// display the contextual menu.
//
// webView: The web view in which the interaction occurred.
//
// elementInfo: An object that contains information about the element involved in the
// interaction.
//
// animator: The animator object to use to commit additional animations related to the
// appearance of the contextual menu.
//
// See: https://developer.apple.com/documentation/WebKit/WKUIDelegate/webView(_:contextMenuForElement:willCommitWithAnimator:)
func (o WKUIDelegateObject) WebViewContextMenuForElementWillCommitWithAnimator(webView IWKWebView, elementInfo *uintptr, animator objectivec.IObject) {
	objc.Send[struct{}](o.ID, objc.Sel("webView:contextMenuForElement:willCommitWithAnimator:"), webView, elementInfo, animator)
}

// Tells the delegate that the web view is about to present the contextual
// menu for the specified element.
//
// webView: The web view in which the interaction occurred.
//
// elementInfo: An object that contains information about the element involved in the
// interaction.
//
// See: https://developer.apple.com/documentation/WebKit/WKUIDelegate/webView(_:contextMenuWillPresentForElement:)
func (o WKUIDelegateObject) WebViewContextMenuWillPresentForElement(webView IWKWebView, elementInfo *uintptr) {
	objc.Send[struct{}](o.ID, objc.Sel("webView:contextMenuWillPresentForElement:"), webView, elementInfo)
}

// Tells the delegate that the web view dismissed the contextual menu for the
// specified element.
//
// webView: The web view in which the interaction occurred.
//
// elementInfo: An object that contains information about the element involved in the
// interaction.
//
// See: https://developer.apple.com/documentation/WebKit/WKUIDelegate/webView(_:contextMenuDidEndForElement:)
func (o WKUIDelegateObject) WebViewContextMenuDidEndForElement(webView IWKWebView, elementInfo *uintptr) {
	objc.Send[struct{}](o.ID, objc.Sel("webView:contextMenuDidEndForElement:"), webView, elementInfo)
}

// Tells the delegate that the web view is about to dismiss an edit menu.
//
// See: https://developer.apple.com/documentation/WebKit/WKUIDelegate/webView(_:willDismissEditMenuWithAnimator:)
func (o WKUIDelegateObject) WebViewWillDismissEditMenuWithAnimator(webView IWKWebView, animator objectivec.IObject) {
	objc.Send[struct{}](o.ID, objc.Sel("webView:willDismissEditMenuWithAnimator:"), webView, animator)
}

// Tells the delegate that the web view is about to present an edit menu.
//
// See: https://developer.apple.com/documentation/WebKit/WKUIDelegate/webView(_:willPresentEditMenuWithAnimator:)
func (o WKUIDelegateObject) WebViewWillPresentEditMenuWithAnimator(webView IWKWebView, animator objectivec.IObject) {
	objc.Send[struct{}](o.ID, objc.Sel("webView:willPresentEditMenuWithAnimator:"), webView, animator)
}

// Determines whether a web resource, which the security origin object
// describes, can access the device’s orientation and motion.
//
// webView: The web view requesting permission for orientation and motion information.
//
// origin: An object that identifies the host name, protocol, and port number for a
// web resource.
//
// frame: The frame that initiates the request in the web view.
//
// decisionHandler: A closure that you call from your delegate method. Pass the permission
// decision you determine to the closure.
//
// # Discussion
//
// If you don’t implement this method in your delegate, the system returns
// [WKPermissionDecisionPrompt].
//
// See: https://developer.apple.com/documentation/WebKit/WKUIDelegate/webView(_:requestDeviceOrientationAndMotionPermissionFor:initiatedByFrame:decisionHandler:)
func (o WKUIDelegateObject) WebViewRequestDeviceOrientationAndMotionPermissionForOriginInitiatedByFrameDecisionHandler(webView IWKWebView, origin IWKSecurityOrigin, frame IWKFrameInfo, decisionHandler WKPermissionDecisionHandler) {
	_block3, _cleanup3 := NewWKPermissionDecisionBlock(decisionHandler)
	defer _cleanup3()
	objc.Send[struct{}](o.ID, objc.Sel("webView:requestDeviceOrientationAndMotionPermissionForOrigin:initiatedByFrame:decisionHandler:"), webView, origin, frame, _block3)
}

// Determines whether a web resource, which the security origin object
// describes, can access to the device’s microphone audio and camera video.
//
// webView: The web view requesting permission for microphone audio and camera video.
//
// origin: An object that identifies the host name, protocol, and port number for a
// web resource.
//
// frame: The frame that initiates the request in the web view.
//
// type: An enumeration case representing a type of media capture device, like a
// microphone or camera.
//
// decisionHandler: A closure that you call from your delegate method. Pass the permission
// decision you determine to the closure.
//
// # Discussion
//
// If you don’t implement this method in your delegate, the system returns
// [WKPermissionDecisionPrompt].
//
// See: https://developer.apple.com/documentation/WebKit/WKUIDelegate/webView(_:requestMediaCapturePermissionFor:initiatedByFrame:type:decisionHandler:)
func (o WKUIDelegateObject) WebViewRequestMediaCapturePermissionForOriginInitiatedByFrameTypeDecisionHandler(webView IWKWebView, origin IWKSecurityOrigin, frame IWKFrameInfo, type_ WKMediaCaptureType, decisionHandler WKPermissionDecisionHandler) {
	_block4, _cleanup4 := NewWKPermissionDecisionBlock(decisionHandler)
	defer _cleanup4()
	objc.Send[struct{}](o.ID, objc.Sel("webView:requestMediaCapturePermissionForOrigin:initiatedByFrame:type:decisionHandler:"), webView, origin, frame, type_, _block4)
}

// Called when the user performs a pop action on the preview.
//
// webView: The web view invoking the delegate method.
//
// previewingViewController: The view controller that is popped.
//
// # Discussion
//
// You must display the previewed view controller inside of your app.
//
// See: https://developer.apple.com/documentation/WebKit/WKUIDelegate/webView(_:commitPreviewingViewController:)
func (o WKUIDelegateObject) WebViewCommitPreviewingViewController(webView IWKWebView, previewingViewController objectivec.IObject) {
	objc.Send[struct{}](o.ID, objc.Sel("webView:commitPreviewingViewController:"), webView, previewingViewController)
}

// Called when the user performs a peek action.
//
// webView: The web view invoking the delegate method.
//
// elementInfo: The information associated with the element.
//
// previewActions: An array of default actions used by the element.
//
// # Return Value
//
// Return `nil` to use Webkit’s default preview behavior. Returning a view
// controller allows [WebViewCommitPreviewingViewController] to be invoked
// when the user performs a pop action.
//
// # Discussion
//
// To use the default actions, your app must return the actions to be run in
// your view controller’s implementation of [previewActionItems].
//
// See: https://developer.apple.com/documentation/WebKit/WKUIDelegate/webView(_:previewingViewControllerForElement:defaultActions:)
//
// [previewActionItems]: https://developer.apple.com/documentation/UIKit/UIViewController/previewActionItems
func (o WKUIDelegateObject) WebViewPreviewingViewControllerForElementDefaultActions(webView IWKWebView, elementInfo *uintptr, previewActions []objectivec.IObject) objc.ID {
	rv := objc.Send[objc.ID](o.ID, objc.Sel("webView:previewingViewControllerForElement:defaultActions:"), webView, elementInfo, objectivec.IObjectSliceToNSArray(previewActions))
	return rv
}

// Determines whether the given element should show a preview.
//
// webView: The web view invoking the delegate method.
//
// elementInfo: The information associated with the element.
//
// # Return Value
//
// Return [NO] to disable previews for the given element.
//
// # Discussion
//
// This method is only invoked for elements that have a default preview in
// WebKit.
//
// See: https://developer.apple.com/documentation/WebKit/WKUIDelegate/webView(_:shouldPreviewElement:)
func (o WKUIDelegateObject) WebViewShouldPreviewElement(webView IWKWebView, elementInfo *uintptr) bool {
	rv := objc.Send[bool](o.ID, objc.Sel("webView:shouldPreviewElement:"), webView, elementInfo)
	return rv
}

// WKUIDelegateConfig holds optional typed callbacks for [WKUIDelegate] methods.
// Set non-nil fields to register the corresponding Objective-C delegate method.
// Methods with nil callbacks are not registered, so [NSObject.RespondsToSelector]
// returns false for them — matching the Objective-C delegate pattern exactly.
//
// See [Apple Documentation] for protocol details.
//
// [Apple Documentation]: https://developer.apple.com/documentation/webkit/wkuidelegate
type WKUIDelegateConfig struct {

	// Creating and closing the web view
	// WebViewDidClose — Notifies your app that the DOM window closed successfully.
	WebViewDidClose func(webView WKWebView)

	// Other Methods
	// WebViewCreateWebViewWithConfigurationForNavigationActionWindowFeatures — Creates a new web view.
	WebViewCreateWebViewWithConfigurationForNavigationActionWindowFeatures func(webView WKWebView, configuration WKWebViewConfiguration, navigationAction WKNavigationAction, windowFeatures WKWindowFeatures) WKWebView
}

// NewWKUIDelegate creates an Objective-C object implementing the [WKUIDelegate] protocol.
//
// The object implements only the methods set in config, so
// [NSObject.RespondsToSelector] reports optional delegate methods
// accurately. Objects with the same set of methods share one Objective-C
// class, registered on first use, so creating many of them costs no
// class or callback registration. The caller owns the returned object;
// config is dropped when it deallocates.
//
// The returned [WKUIDelegateObject] satisfies the [WKUIDelegate] interface
// and can be passed directly to SetDelegate and similar methods.
//
// See [Apple Documentation] for protocol details.
//
// [Apple Documentation]: https://developer.apple.com/documentation/webkit/wkuidelegate
func NewWKUIDelegate(config WKUIDelegateConfig) WKUIDelegateObject {
	instance, err := delegateClassWKUIDelegate.New(&config, []bool{
		config.WebViewCreateWebViewWithConfigurationForNavigationActionWindowFeatures != nil,
		config.WebViewDidClose != nil,
	})
	if err != nil {
		panic(fmt.Sprintf("NewWKUIDelegate: %v", err))
	}
	return WKUIDelegateObjectFromID(instance)
}

// delegateClassWKUIDelegate holds the Objective-C classes behind
// [NewWKUIDelegate]. Its methods are shared by every object and find the
// object's [WKUIDelegateConfig] with [objc.DelegateConfig].
var delegateClassWKUIDelegate = objc.NewDelegateClass("WKUIDelegate",
	objc.DelegateMethod{
		Selector: "webView:createWebViewWithConfiguration:forNavigationAction:windowFeatures:",
		Fn: func(self objc.ID, _cmd objc.SEL, webViewID objc.ID, configurationID objc.ID, navigationActionID objc.ID, windowFeaturesID objc.ID) (_delegateResult objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*WKUIDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.WebViewCreateWebViewWithConfigurationForNavigationActionWindowFeatures == nil {
				return
			}
			fn := _delegateConfig.WebViewCreateWebViewWithConfigurationForNavigationActionWindowFeatures
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("WKUIDelegate", "webView:createWebViewWithConfiguration:forNavigationAction:windowFeatures:")
				}
			}()
			webView := WKWebViewFromID(webViewID)
			configuration := WKWebViewConfigurationFromID(configurationID)
			navigationAction := WKNavigationActionFromID(navigationActionID)
			windowFeatures := WKWindowFeaturesFromID(windowFeaturesID)
			_delegateResult = fn(webView, configuration, navigationAction, windowFeatures).GetID()
			_delegateDone = true
			return _delegateResult
		},
	},
	objc.DelegateMethod{
		Selector: "webViewDidClose:",
		Fn: func(self objc.ID, _cmd objc.SEL, webViewID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*WKUIDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.WebViewDidClose == nil {
				return
			}
			fn := _delegateConfig.WebViewDidClose
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("WKUIDelegate", "webViewDidClose:")
				}
			}()
			webView := WKWebViewFromID(webViewID)
			fn(webView)
			_delegateDone = true
		},
	},
)
