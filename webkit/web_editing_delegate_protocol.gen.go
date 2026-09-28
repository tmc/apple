// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"fmt"

	"github.com/tmc/apple/appkit"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

var _ = fmt.Sprintf

// WebEditingDelegate protocol.
//
// See: https://developer.apple.com/documentation/WebKit/WebEditingDelegate
type WebEditingDelegate interface {
	objectivec.IObject
}

// WebEditingDelegateObject wraps an existing Objective-C object that conforms to the WebEditingDelegate protocol.
type WebEditingDelegateObject struct {
	objectivec.Object
}

func (o WebEditingDelegateObject) BaseObject() objectivec.Object {
	return o.Object
}

// WebEditingDelegateObjectFromID constructs a [WebEditingDelegateObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func WebEditingDelegateObjectFromID(id objc.ID) WebEditingDelegateObject {
	return WebEditingDelegateObject{
		Object: objectivec.ObjectFromID(id),
	}
}

// Returns the undo manager to be used by a web view.
//
// webView: The web view that the user is editing.
//
// # Return Value
//
// The undo manager.
//
// See: https://developer.apple.com/documentation/WebKit/WebEditingDelegate/undoManager(for:)
func (o WebEditingDelegateObject) UndoManagerForWebView(webView IWebView) foundation.UndoManager {
	rv := objc.Send[objc.ID](o.ID, objc.Sel("undoManagerForWebView:"), webView)
	return foundation.NSUndoManagerFromID(rv)
}

// Returns whether the receiver performs a command instead of the web view.
//
// webView: The web view that the user is editing.
//
// selector: The command to perform.
//
// # Return Value
//
// true if the receiver will perform `command`; otherwise, false.
//
// # Discussion
//
// Implement this method if you want to perform `command` instead of letting
// the web view perform `command`.
//
// See: https://developer.apple.com/documentation/WebKit/WebEditingDelegate/webView(_:doCommandBy:)
func (o WebEditingDelegateObject) WebViewDoCommandBySelector(webView IWebView, selector objc.SEL) bool {
	rv := objc.Send[bool](o.ID, objc.Sel("webView:doCommandBySelector:"), webView, selector)
	return rv
}

// Returns whether the user should be allowed to apply a style to a range of
// content.
//
// webView: The web view that the user is editing.
//
// style: The style to apply.
//
// range: The range of the content.
//
// # Return Value
//
// true if the user should be allowed to apply the style to the content range;
// otherwise, false.
//
// See: https://developer.apple.com/documentation/WebKit/WebEditingDelegate/webView(_:shouldApplyStyle:toElementsIn:)
func (o WebEditingDelegateObject) WebViewShouldApplyStyleToElementsInDOMRange(webView IWebView, style IDOMCSSStyleDeclaration, range_ IDOMRange) bool {
	rv := objc.Send[bool](o.ID, objc.Sel("webView:shouldApplyStyle:toElementsInDOMRange:"), webView, style, range_)
	return rv
}

// Returns whether the user is allowed to edit a range of content in a web
// view.
//
// webView: The web view that the user is editing.
//
// range: The section of the begin-editing request; used to determine if editing is
// allowed. Typically, `range` is not the current selection but may becomes
// the current selection if this method returns true.
//
// # Return Value
//
// true if the user is allowed to edit `webView`; otherwise, false.
//
// # Discussion
//
// This method is invoked when a web view attempts to become the first
// responder or when the user drops an object on it.
//
// See: https://developer.apple.com/documentation/WebKit/WebEditingDelegate/webView(_:shouldBeginEditingIn:)
func (o WebEditingDelegateObject) WebViewShouldBeginEditingInDOMRange(webView IWebView, range_ IDOMRange) bool {
	rv := objc.Send[bool](o.ID, objc.Sel("webView:shouldBeginEditingInDOMRange:"), webView, range_)
	return rv
}

// Returns whether the user should be allowed to change the selected range.
//
// webView: The web view that the user is editing.
//
// currentRange: The old range the user wants to change.
//
// proposedRange: The new range the user wants to select.
//
// selectionAffinity: The direction of the selection.
//
// flag: true if the user is still selecting; otherwise, false.
//
// # Return Value
//
// true if the user is allowed to change the selected range; otherwise, false.
//
// See: https://developer.apple.com/documentation/WebKit/WebEditingDelegate/webView(_:shouldChangeSelectedDOMRange:to:affinity:stillSelecting:)
func (o WebEditingDelegateObject) WebViewShouldChangeSelectedDOMRangeToDOMRangeAffinityStillSelecting(webView IWebView, currentRange IDOMRange, proposedRange IDOMRange, selectionAffinity appkit.NSSelectionAffinity, flag bool) bool {
	rv := objc.Send[bool](o.ID, objc.Sel("webView:shouldChangeSelectedDOMRange:toDOMRange:affinity:stillSelecting:"), webView, currentRange, proposedRange, selectionAffinity, flag)
	return rv
}

// Returns whether the user should be allowed to change the typing style in a
// web view.
//
// webView: The web view that the user is editing.
//
// currentStyle: The old style the user wants to change.
//
// proposedStyle: The new style the user wants to set.
//
// # Return Value
//
// true if the user should be allowed to change the typing style in `webView`
// to `proposedStyle`; otherwise, false.
//
// # Discussion
//
// You can implement this method to take some other action—for example, set
// the typing style to a different style—and return false .
//
// See: https://developer.apple.com/documentation/WebKit/WebEditingDelegate/webView(_:shouldChangeTypingStyle:toStyle:)
func (o WebEditingDelegateObject) WebViewShouldChangeTypingStyleToStyle(webView IWebView, currentStyle IDOMCSSStyleDeclaration, proposedStyle IDOMCSSStyleDeclaration) bool {
	rv := objc.Send[bool](o.ID, objc.Sel("webView:shouldChangeTypingStyle:toStyle:"), webView, currentStyle, proposedStyle)
	return rv
}

// Returns whether the user should be allowed to delete a range of content.
//
// webView: The web view that the user is editing.
//
// range: The range of the content to delete.
//
// # Return Value
//
// true if the user should be allowed to delete the content specified by
// `range`; otherwise, false.
//
// # Discussion
//
// This method may perform an alternate action—for example, delete a
// different range—and return false.
//
// See: https://developer.apple.com/documentation/WebKit/WebEditingDelegate/webView(_:shouldDelete:)
func (o WebEditingDelegateObject) WebViewShouldDeleteDOMRange(webView IWebView, range_ IDOMRange) bool {
	rv := objc.Send[bool](o.ID, objc.Sel("webView:shouldDeleteDOMRange:"), webView, range_)
	return rv
}

// Returns whether the user should be allowed to end editing.
//
// webView: The web view that the user is editing.
//
// range: Typically, the current selection, although it might not be. Use the `range`
// parameter to help determine whether the user can end editing.
//
// # Return Value
//
// true if the user should be allowed to end editing `webView`; otherwise,
// false. If this method returnstrue, `webView` ends editing and resigns as
// the first responder.
//
// # Discussion
//
// This method is invoked when a web view attempts to resign as the first
// responder.
//
// See: https://developer.apple.com/documentation/WebKit/WebEditingDelegate/webView(_:shouldEndEditingIn:)
func (o WebEditingDelegateObject) WebViewShouldEndEditingInDOMRange(webView IWebView, range_ IDOMRange) bool {
	rv := objc.Send[bool](o.ID, objc.Sel("webView:shouldEndEditingInDOMRange:"), webView, range_)
	return rv
}

// Returns whether the user should be allowed to insert a node in place of a
// range of content.
//
// webView: The web view that the user is editing.
//
// node: The content to insert.
//
// range: The portion of the content that is replaced with `node`.
//
// action: Indicates the type of user action that initiated the insertion.
//
// # Return Value
//
// true if the user should be allowed to insert `node` in `webView`;
// otherwise, false.
//
// # Discussion
//
// This method may perform an alternate action—for example, insert a
// different node—and return false.
//
// See: https://developer.apple.com/documentation/WebKit/WebEditingDelegate/webView(_:shouldInsert:replacing:given:)
func (o WebEditingDelegateObject) WebViewShouldInsertNodeReplacingDOMRangeGivenAction(webView IWebView, node IDOMNode, range_ IDOMRange, action WebViewInsertAction) bool {
	rv := objc.Send[bool](o.ID, objc.Sel("webView:shouldInsertNode:replacingDOMRange:givenAction:"), webView, node, range_, action)
	return rv
}

// Returns whether a user should be allowed to insert text in place of a range
// of content.
//
// webView: The web view that the user is editing.
//
// text: The text to insert.
//
// range: The portion of the document that will be replaced with `text`.
//
// action: Indicates the type of user action that initiated the insertion.
//
// # Return Value
//
// true if the user should be allowed to insert `text` in `webView`;
// otherwise, false.
//
// # Discussion
//
// This method may perform an alternate action—for example, insert different
// text—and return false.
//
// See: https://developer.apple.com/documentation/WebKit/WebEditingDelegate/webView(_:shouldInsertText:replacing:given:)
func (o WebEditingDelegateObject) WebViewShouldInsertTextReplacingDOMRangeGivenAction(webView IWebView, text string, range_ IDOMRange, action WebViewInsertAction) bool {
	rv := objc.Send[bool](o.ID, objc.Sel("webView:shouldInsertText:replacingDOMRange:givenAction:"), webView, objc.String(text), range_, action)
	return rv
}

// Sent by the default notification center when the user begins editing the
// web view.
//
// notification: Always set to [WebViewDidBeginEditingNotification]. You can retrieve the
// [WebView] object by sending `object` to `notification`.
//
// See: https://developer.apple.com/documentation/WebKit/WebEditingDelegate/webViewDidBeginEditing(_:)
//
// [WebViewDidBeginEditingNotification]: https://developer.apple.com/documentation/WebKit/WebViewDidBeginEditingNotification
func (o WebEditingDelegateObject) WebViewDidBeginEditing(notification foundation.NSNotification) {
	objc.Send[struct{}](o.ID, objc.Sel("webViewDidBeginEditing:"), notification)
}

// Sent by the default notification center when the user changes content in
// the web view.
//
// notification: Always set to [WebViewDidChangeNotification]. You can retrieve the
// [WebView] object by sending `object` to `notification`.
//
// See: https://developer.apple.com/documentation/WebKit/WebEditingDelegate/webViewDidChange(_:)
//
// [WebViewDidChangeNotification]: https://developer.apple.com/documentation/WebKit/WebViewDidChangeNotification
func (o WebEditingDelegateObject) WebViewDidChange(notification foundation.NSNotification) {
	objc.Send[struct{}](o.ID, objc.Sel("webViewDidChange:"), notification)
}

// Sent by the default notification center when the user changes the selection
// in the web view.
//
// notification: Always set to [WebViewDidChangeSelectionNotification]. You can retrieve the
// [WebView] object by sending `object` to `notification`.
//
// See: https://developer.apple.com/documentation/WebKit/WebEditingDelegate/webViewDidChangeSelection(_:)
//
// [WebViewDidChangeSelectionNotification]: https://developer.apple.com/documentation/WebKit/WebViewDidChangeSelectionNotification
func (o WebEditingDelegateObject) WebViewDidChangeSelection(notification foundation.NSNotification) {
	objc.Send[struct{}](o.ID, objc.Sel("webViewDidChangeSelection:"), notification)
}

// Sent by the default notification center when the user changes the typing
// style in the web view.
//
// notification: Always set to [WebViewDidChangeTypingStyleNotification]. You can retrieve
// the [WebView] object by sending `object` to `notification`.
//
// See: https://developer.apple.com/documentation/WebKit/WebEditingDelegate/webViewDidChangeTypingStyle(_:)
//
// [WebViewDidChangeTypingStyleNotification]: https://developer.apple.com/documentation/WebKit/WebViewDidChangeTypingStyleNotification
func (o WebEditingDelegateObject) WebViewDidChangeTypingStyle(notification foundation.NSNotification) {
	objc.Send[struct{}](o.ID, objc.Sel("webViewDidChangeTypingStyle:"), notification)
}

// Sent by the default notification center when the user stops editing the web
// view.
//
// notification: Always set to [WebViewDidEndEditingNotification]. You can retrieve the
// [WebView] object by sending `object` to `notification`.
//
// See: https://developer.apple.com/documentation/WebKit/WebEditingDelegate/webViewDidEndEditing(_:)
//
// [WebViewDidEndEditingNotification]: https://developer.apple.com/documentation/WebKit/WebViewDidEndEditingNotification
func (o WebEditingDelegateObject) WebViewDidEndEditing(notification foundation.NSNotification) {
	objc.Send[struct{}](o.ID, objc.Sel("webViewDidEndEditing:"), notification)
}

// WebEditingDelegateConfig holds optional typed callbacks for [WebEditingDelegate] methods.
// Set non-nil fields to register the corresponding Objective-C delegate method.
// Methods with nil callbacks are not registered, so [NSObject.RespondsToSelector]
// returns false for them — matching the Objective-C delegate pattern exactly.
//
// See [Apple Documentation] for protocol details.
//
// [Apple Documentation]: https://developer.apple.com/documentation/webkit/webeditingdelegate
type WebEditingDelegateConfig struct {

	// Instance Methods
	// WebViewShouldChangeTypingStyleToStyle — Returns whether the user should be allowed to change the typing style in a web view.
	WebViewShouldChangeTypingStyleToStyle func(webView WebView, currentStyle DOMCSSStyleDeclaration, proposedStyle DOMCSSStyleDeclaration) bool
	// WebViewDidBeginEditing — Sent by the default notification center when the user begins editing the web view.
	WebViewDidBeginEditing func(notification foundation.NSNotification)
	// WebViewDidChange — Sent by the default notification center when the user changes content in the web view.
	WebViewDidChange func(notification foundation.NSNotification)
	// WebViewDidChangeSelection — Sent by the default notification center when the user changes the selection in the web view.
	WebViewDidChangeSelection func(notification foundation.NSNotification)
	// WebViewDidChangeTypingStyle — Sent by the default notification center when the user changes the typing style in the web view.
	WebViewDidChangeTypingStyle func(notification foundation.NSNotification)
	// WebViewDidEndEditing — Sent by the default notification center when the user stops editing the web view.
	WebViewDidEndEditing func(notification foundation.NSNotification)

	// Other Methods
	// UndoManagerForWebView — Returns the undo manager to be used by a web view.
	UndoManagerForWebView func(webView WebView) foundation.NSUndoManager
	// WebViewShouldApplyStyleToElementsInDOMRange — Returns whether the user should be allowed to apply a style to a range of content.
	WebViewShouldApplyStyleToElementsInDOMRange func(webView WebView, style DOMCSSStyleDeclaration, range_ DOMRange) bool
	// WebViewShouldBeginEditingInDOMRange — Returns whether the user is allowed to edit a range of content in a web view.
	WebViewShouldBeginEditingInDOMRange func(webView WebView, range_ DOMRange) bool
	// WebViewShouldChangeSelectedDOMRangeToDOMRangeAffinityStillSelecting — Returns whether the user should be allowed to change the selected range.
	WebViewShouldChangeSelectedDOMRangeToDOMRangeAffinityStillSelecting func(webView WebView, currentRange DOMRange, proposedRange DOMRange, selectionAffinity appkit.NSSelectionAffinity, flag bool) bool
	// WebViewShouldDeleteDOMRange — Returns whether the user should be allowed to delete a range of content.
	WebViewShouldDeleteDOMRange func(webView WebView, range_ DOMRange) bool
	// WebViewShouldEndEditingInDOMRange — Returns whether the user should be allowed to end editing.
	WebViewShouldEndEditingInDOMRange func(webView WebView, range_ DOMRange) bool
	// WebViewShouldInsertNodeReplacingDOMRangeGivenAction — Returns whether the user should be allowed to insert a node in place of a range of content.
	WebViewShouldInsertNodeReplacingDOMRangeGivenAction func(webView WebView, node DOMNode, range_ DOMRange, action WebViewInsertAction) bool
}

// NewWebEditingDelegate creates an Objective-C object implementing the [WebEditingDelegate] protocol.
//
// The object implements only the methods set in config, so
// [NSObject.RespondsToSelector] reports optional delegate methods
// accurately. Objects with the same set of methods share one Objective-C
// class, registered on first use, so creating many of them costs no
// class or callback registration. The caller owns the returned object;
// config is dropped when it deallocates.
//
// The returned [WebEditingDelegateObject] satisfies the [WebEditingDelegate] interface
// and can be passed directly to SetDelegate and similar methods.
//
// See [Apple Documentation] for protocol details.
//
// [Apple Documentation]: https://developer.apple.com/documentation/webkit/webeditingdelegate
func NewWebEditingDelegate(config WebEditingDelegateConfig) WebEditingDelegateObject {
	instance, err := delegateClassWebEditingDelegate.New(&config, []bool{
		config.UndoManagerForWebView != nil,
		config.WebViewShouldApplyStyleToElementsInDOMRange != nil,
		config.WebViewShouldBeginEditingInDOMRange != nil,
		config.WebViewShouldChangeSelectedDOMRangeToDOMRangeAffinityStillSelecting != nil,
		config.WebViewShouldChangeTypingStyleToStyle != nil,
		config.WebViewShouldDeleteDOMRange != nil,
		config.WebViewShouldEndEditingInDOMRange != nil,
		config.WebViewShouldInsertNodeReplacingDOMRangeGivenAction != nil,
		config.WebViewDidBeginEditing != nil,
		config.WebViewDidChange != nil,
		config.WebViewDidChangeSelection != nil,
		config.WebViewDidChangeTypingStyle != nil,
		config.WebViewDidEndEditing != nil,
	})
	if err != nil {
		panic(fmt.Sprintf("NewWebEditingDelegate: %v", err))
	}
	return WebEditingDelegateObjectFromID(instance)
}

// delegateClassWebEditingDelegate holds the Objective-C classes behind
// [NewWebEditingDelegate]. Its methods are shared by every object and find the
// object's [WebEditingDelegateConfig] with [objc.DelegateConfig].
var delegateClassWebEditingDelegate = objc.NewDelegateClass("WebEditingDelegate",
	objc.DelegateMethod{
		Selector: "undoManagerForWebView:",
		Fn: func(self objc.ID, _cmd objc.SEL, webViewID objc.ID) (_delegateResult objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*WebEditingDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.UndoManagerForWebView == nil {
				return
			}
			fn := _delegateConfig.UndoManagerForWebView
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("WebEditingDelegate", "undoManagerForWebView:")
				}
			}()
			webView := WebViewFromID(webViewID)
			_delegateResult = fn(webView).GetID()
			_delegateDone = true
			return _delegateResult
		},
	},
	objc.DelegateMethod{
		Selector: "webView:shouldApplyStyle:toElementsInDOMRange:",
		Fn: func(self objc.ID, _cmd objc.SEL, webViewID objc.ID, styleID objc.ID, range_ID objc.ID) (_delegateResult bool) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*WebEditingDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.WebViewShouldApplyStyleToElementsInDOMRange == nil {
				return
			}
			fn := _delegateConfig.WebViewShouldApplyStyleToElementsInDOMRange
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("WebEditingDelegate", "webView:shouldApplyStyle:toElementsInDOMRange:")
				}
			}()
			webView := WebViewFromID(webViewID)
			style := DOMCSSStyleDeclarationFromID(styleID)
			range_ := DOMRangeFromID(range_ID)
			_delegateResult = fn(webView, style, range_)
			_delegateDone = true
			return _delegateResult
		},
	},
	objc.DelegateMethod{
		Selector: "webView:shouldBeginEditingInDOMRange:",
		Fn: func(self objc.ID, _cmd objc.SEL, webViewID objc.ID, range_ID objc.ID) (_delegateResult bool) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*WebEditingDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.WebViewShouldBeginEditingInDOMRange == nil {
				return
			}
			fn := _delegateConfig.WebViewShouldBeginEditingInDOMRange
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("WebEditingDelegate", "webView:shouldBeginEditingInDOMRange:")
				}
			}()
			webView := WebViewFromID(webViewID)
			range_ := DOMRangeFromID(range_ID)
			_delegateResult = fn(webView, range_)
			_delegateDone = true
			return _delegateResult
		},
	},
	objc.DelegateMethod{
		Selector: "webView:shouldChangeSelectedDOMRange:toDOMRange:affinity:stillSelecting:",
		Fn: func(self objc.ID, _cmd objc.SEL, webViewID objc.ID, currentRangeID objc.ID, proposedRangeID objc.ID, selectionAffinity appkit.NSSelectionAffinity, flag bool) (_delegateResult bool) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*WebEditingDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.WebViewShouldChangeSelectedDOMRangeToDOMRangeAffinityStillSelecting == nil {
				return
			}
			fn := _delegateConfig.WebViewShouldChangeSelectedDOMRangeToDOMRangeAffinityStillSelecting
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("WebEditingDelegate", "webView:shouldChangeSelectedDOMRange:toDOMRange:affinity:stillSelecting:")
				}
			}()
			webView := WebViewFromID(webViewID)
			currentRange := DOMRangeFromID(currentRangeID)
			proposedRange := DOMRangeFromID(proposedRangeID)
			_delegateResult = fn(webView, currentRange, proposedRange, selectionAffinity, flag)
			_delegateDone = true
			return _delegateResult
		},
	},
	objc.DelegateMethod{
		Selector: "webView:shouldChangeTypingStyle:toStyle:",
		Fn: func(self objc.ID, _cmd objc.SEL, webViewID objc.ID, currentStyleID objc.ID, proposedStyleID objc.ID) (_delegateResult bool) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*WebEditingDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.WebViewShouldChangeTypingStyleToStyle == nil {
				return
			}
			fn := _delegateConfig.WebViewShouldChangeTypingStyleToStyle
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("WebEditingDelegate", "webView:shouldChangeTypingStyle:toStyle:")
				}
			}()
			webView := WebViewFromID(webViewID)
			currentStyle := DOMCSSStyleDeclarationFromID(currentStyleID)
			proposedStyle := DOMCSSStyleDeclarationFromID(proposedStyleID)
			_delegateResult = fn(webView, currentStyle, proposedStyle)
			_delegateDone = true
			return _delegateResult
		},
	},
	objc.DelegateMethod{
		Selector: "webView:shouldDeleteDOMRange:",
		Fn: func(self objc.ID, _cmd objc.SEL, webViewID objc.ID, range_ID objc.ID) (_delegateResult bool) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*WebEditingDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.WebViewShouldDeleteDOMRange == nil {
				return
			}
			fn := _delegateConfig.WebViewShouldDeleteDOMRange
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("WebEditingDelegate", "webView:shouldDeleteDOMRange:")
				}
			}()
			webView := WebViewFromID(webViewID)
			range_ := DOMRangeFromID(range_ID)
			_delegateResult = fn(webView, range_)
			_delegateDone = true
			return _delegateResult
		},
	},
	objc.DelegateMethod{
		Selector: "webView:shouldEndEditingInDOMRange:",
		Fn: func(self objc.ID, _cmd objc.SEL, webViewID objc.ID, range_ID objc.ID) (_delegateResult bool) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*WebEditingDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.WebViewShouldEndEditingInDOMRange == nil {
				return
			}
			fn := _delegateConfig.WebViewShouldEndEditingInDOMRange
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("WebEditingDelegate", "webView:shouldEndEditingInDOMRange:")
				}
			}()
			webView := WebViewFromID(webViewID)
			range_ := DOMRangeFromID(range_ID)
			_delegateResult = fn(webView, range_)
			_delegateDone = true
			return _delegateResult
		},
	},
	objc.DelegateMethod{
		Selector: "webView:shouldInsertNode:replacingDOMRange:givenAction:",
		Fn: func(self objc.ID, _cmd objc.SEL, webViewID objc.ID, nodeID objc.ID, range_ID objc.ID, action WebViewInsertAction) (_delegateResult bool) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*WebEditingDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.WebViewShouldInsertNodeReplacingDOMRangeGivenAction == nil {
				return
			}
			fn := _delegateConfig.WebViewShouldInsertNodeReplacingDOMRangeGivenAction
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("WebEditingDelegate", "webView:shouldInsertNode:replacingDOMRange:givenAction:")
				}
			}()
			webView := WebViewFromID(webViewID)
			node := DOMNodeFromID(nodeID)
			range_ := DOMRangeFromID(range_ID)
			_delegateResult = fn(webView, node, range_, action)
			_delegateDone = true
			return _delegateResult
		},
	},
	objc.DelegateMethod{
		Selector: "webViewDidBeginEditing:",
		Fn: func(self objc.ID, _cmd objc.SEL, notificationID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*WebEditingDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.WebViewDidBeginEditing == nil {
				return
			}
			fn := _delegateConfig.WebViewDidBeginEditing
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("WebEditingDelegate", "webViewDidBeginEditing:")
				}
			}()
			notification := foundation.NSNotificationFromID(notificationID)
			fn(notification)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "webViewDidChange:",
		Fn: func(self objc.ID, _cmd objc.SEL, notificationID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*WebEditingDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.WebViewDidChange == nil {
				return
			}
			fn := _delegateConfig.WebViewDidChange
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("WebEditingDelegate", "webViewDidChange:")
				}
			}()
			notification := foundation.NSNotificationFromID(notificationID)
			fn(notification)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "webViewDidChangeSelection:",
		Fn: func(self objc.ID, _cmd objc.SEL, notificationID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*WebEditingDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.WebViewDidChangeSelection == nil {
				return
			}
			fn := _delegateConfig.WebViewDidChangeSelection
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("WebEditingDelegate", "webViewDidChangeSelection:")
				}
			}()
			notification := foundation.NSNotificationFromID(notificationID)
			fn(notification)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "webViewDidChangeTypingStyle:",
		Fn: func(self objc.ID, _cmd objc.SEL, notificationID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*WebEditingDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.WebViewDidChangeTypingStyle == nil {
				return
			}
			fn := _delegateConfig.WebViewDidChangeTypingStyle
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("WebEditingDelegate", "webViewDidChangeTypingStyle:")
				}
			}()
			notification := foundation.NSNotificationFromID(notificationID)
			fn(notification)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "webViewDidEndEditing:",
		Fn: func(self objc.ID, _cmd objc.SEL, notificationID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*WebEditingDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.WebViewDidEndEditing == nil {
				return
			}
			fn := _delegateConfig.WebViewDidEndEditing
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("WebEditingDelegate", "webViewDidEndEditing:")
				}
			}()
			notification := foundation.NSNotificationFromID(notificationID)
			fn(notification)
			_delegateDone = true
		},
	},
)
