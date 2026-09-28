// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// [WebView] user interface delegates that implement the webView:runOpenPanelForFileButtonWithResultListener: method use the methods defined in this protocol to communicate with the listener object. The methods allow the delegate to send a cancel message, or set the selected file name.
//
// See: https://developer.apple.com/documentation/WebKit/WebOpenPanelResultListener
type WebOpenPanelResultListener interface {
	objectivec.IObject

	// Displays a file open panel and returns the selected filename.
	//
	// See: https://developer.apple.com/documentation/WebKit/WebOpenPanelResultListener/chooseFilename(_:)
	ChooseFilename(fileName string)

	// Displays a file open panel and returns the multiple selected filenames.
	//
	// See: https://developer.apple.com/documentation/WebKit/WebOpenPanelResultListener/chooseFilenames(_:)
	ChooseFilenames(fileNames foundation.INSArray)

	// Invoked when a file open operation was cancelled.
	//
	// See: https://developer.apple.com/documentation/WebKit/WebOpenPanelResultListener/cancel()
	Cancel()
}

// WebOpenPanelResultListenerObject wraps an existing Objective-C object that conforms to the WebOpenPanelResultListener protocol.
type WebOpenPanelResultListenerObject struct {
	objectivec.Object
}

func (o WebOpenPanelResultListenerObject) BaseObject() objectivec.Object {
	return o.Object
}

// WebOpenPanelResultListenerObjectFromID constructs a [WebOpenPanelResultListenerObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func WebOpenPanelResultListenerObjectFromID(id objc.ID) WebOpenPanelResultListenerObject {
	return WebOpenPanelResultListenerObject{
		Object: objectivec.ObjectFromID(id),
	}
}

// Displays a file open panel and returns the selected filename.
//
// fileName: The selected file name.
//
// See: https://developer.apple.com/documentation/WebKit/WebOpenPanelResultListener/chooseFilename(_:)
func (o WebOpenPanelResultListenerObject) ChooseFilename(fileName string) {
	objc.Send[struct{}](o.ID, objc.Sel("chooseFilename:"), objc.String(fileName))
}

// Displays a file open panel and returns the multiple selected filenames.
//
// fileNames: An array of selected file names.
//
// See: https://developer.apple.com/documentation/WebKit/WebOpenPanelResultListener/chooseFilenames(_:)
func (o WebOpenPanelResultListenerObject) ChooseFilenames(fileNames foundation.INSArray) {
	objc.Send[struct{}](o.ID, objc.Sel("chooseFilenames:"), fileNames)
}

// Invoked when a file open operation was cancelled.
//
// See: https://developer.apple.com/documentation/WebKit/WebOpenPanelResultListener/cancel()
func (o WebOpenPanelResultListenerObject) Cancel() {
	objc.Send[struct{}](o.ID, objc.Sel("cancel"))
}
