// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// This protocol enables [WebView](<https://developer.apple.com/documentation/WebKit/WebView-swift.class>) policy delegates to communicate with listener objects. A listener object conforming to this protocol is passed as one of the arguments to web view policy delegate methods.
//
// See: https://developer.apple.com/documentation/WebKit/WebPolicyDecisionListener
type WebPolicyDecisionListener interface {
	objectivec.IObject

	// Tells the listener to download the resource instead of displaying it.
	//
	// See: https://developer.apple.com/documentation/WebKit/WebPolicyDecisionListener/download()
	Download()

	// Tells the listener to ignore the resource.
	//
	// See: https://developer.apple.com/documentation/WebKit/WebPolicyDecisionListener/ignore()
	Ignore()

	// Tells the listener to use the resource.
	//
	// See: https://developer.apple.com/documentation/WebKit/WebPolicyDecisionListener/use()
	Use()
}

// WebPolicyDecisionListenerObject wraps an existing Objective-C object that conforms to the WebPolicyDecisionListener protocol.
type WebPolicyDecisionListenerObject struct {
	objectivec.Object
}

func (o WebPolicyDecisionListenerObject) BaseObject() objectivec.Object {
	return o.Object
}

// WebPolicyDecisionListenerObjectFromID constructs a [WebPolicyDecisionListenerObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func WebPolicyDecisionListenerObjectFromID(id objc.ID) WebPolicyDecisionListenerObject {
	return WebPolicyDecisionListenerObject{
		Object: objectivec.ObjectFromID(id),
	}
}

// Tells the listener to download the resource instead of displaying it.
//
// # Discussion
//
// This method converts a location change that may be in progress to a
// download operation without having to stop and restart the download. You
// might invoke this method based on the content’s MIME type.
//
// See: https://developer.apple.com/documentation/WebKit/WebPolicyDecisionListener/download()
func (o WebPolicyDecisionListenerObject) Download() {
	objc.Send[struct{}](o.ID, objc.Sel("download"))
}

// Tells the listener to ignore the resource.
//
// # Discussion
//
// You might invoke this method to handle the resource request yourself. For
// example, you might want to open a new window, open a window behind the
// current window, open a URL in an external application, or show a file URL
// location in the Finder.
//
// See: https://developer.apple.com/documentation/WebKit/WebPolicyDecisionListener/ignore()
func (o WebPolicyDecisionListenerObject) Ignore() {
	objc.Send[struct{}](o.ID, objc.Sel("ignore"))
}

// Tells the listener to use the resource.
//
// # Discussion
//
// If there are pending policy decisions, the next policy delegate method has
// the opportunity to decide what to do with the resource. This will be either
// the next navigation policy delegate (if there is a redirect), or the
// content policy delegate. If there are no pending policy decisions, the
// resource will be displayed if possible. If there is no document view
// available to display the resource, then the
// webView:unableToImplementPolicyWithError:frame: message will be sent to the
// web view policy delegate with an appropriate error. Invoking this method
// creates any new windows needed to handle the resource.
//
// See: https://developer.apple.com/documentation/WebKit/WebPolicyDecisionListener/use()
func (o WebPolicyDecisionListenerObject) Use() {
	objc.Send[struct{}](o.ID, objc.Sel("use"))
}
