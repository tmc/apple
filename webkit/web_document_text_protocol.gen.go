// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// [WebDocumentText] is an optional protocol for document view objects that display text. This protocol defines methods for accessing document content as strings, and methods for text selection. Classes that adopt this protocol should also adopt [WebDocumentView](<https://developer.apple.com/documentation/WebKit/WebDocumentView>) and inherit from [NSView].
//
// See: https://developer.apple.com/documentation/WebKit/WebDocumentText
type WebDocumentText interface {
	objectivec.IObject

	// Returns the entire content of the web document as a string.
	//
	// See: https://developer.apple.com/documentation/WebKit/WebDocumentText/string()
	String() string

	// Returns the entire content of the web document as an attributed string.
	//
	// See: https://developer.apple.com/documentation/WebKit/WebDocumentText/attributedString()
	AttributedString() foundation.NSAttributedString

	// Selects all the text in the web document.
	//
	// See: https://developer.apple.com/documentation/WebKit/WebDocumentText/selectAll()
	SelectAll()

	// Deselects the currently selected text in the web document.
	//
	// See: https://developer.apple.com/documentation/WebKit/WebDocumentText/deselectAll()
	DeselectAll()

	// Returns the currently selected text in the web document as a string.
	//
	// See: https://developer.apple.com/documentation/WebKit/WebDocumentText/selectedString()
	SelectedString() string

	// Returns the currently selected text in the web document as an attributed string.
	//
	// See: https://developer.apple.com/documentation/WebKit/WebDocumentText/selectedAttributedString()
	SelectedAttributedString() foundation.NSAttributedString

	// Returns a Boolean value that indicates whether the web document supports text encoding.
	//
	// See: https://developer.apple.com/documentation/WebKit/WebDocumentText/supportsTextEncoding()
	SupportsTextEncoding() bool
}

// WebDocumentTextObject wraps an existing Objective-C object that conforms to the WebDocumentText protocol.
type WebDocumentTextObject struct {
	objectivec.Object
}

func (o WebDocumentTextObject) BaseObject() objectivec.Object {
	return o.Object
}

// WebDocumentTextObjectFromID constructs a [WebDocumentTextObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func WebDocumentTextObjectFromID(id objc.ID) WebDocumentTextObject {
	return WebDocumentTextObject{
		Object: objectivec.ObjectFromID(id),
	}
}

// Returns the entire content of the web document as a string.
//
// # Return Value
//
// The entire content of the web document.
//
// See: https://developer.apple.com/documentation/WebKit/WebDocumentText/string()
func (o WebDocumentTextObject) String() string {
	rv := objc.Send[objc.ID](o.ID, objc.Sel("string"))
	return foundation.NSStringFromID(rv).String()
}

// Returns the entire content of the web document as an attributed string.
//
// # Return Value
//
// An attributed string containing the entire content of the web document.
//
// See: https://developer.apple.com/documentation/WebKit/WebDocumentText/attributedString()
func (o WebDocumentTextObject) AttributedString() foundation.NSAttributedString {
	rv := objc.Send[objc.ID](o.ID, objc.Sel("attributedString"))
	return foundation.NSAttributedStringFromID(rv)
}

// Selects all the text in the web document.
//
// See: https://developer.apple.com/documentation/WebKit/WebDocumentText/selectAll()
func (o WebDocumentTextObject) SelectAll() {
	objc.Send[struct{}](o.ID, objc.Sel("selectAll"))
}

// Deselects the currently selected text in the web document.
//
// See: https://developer.apple.com/documentation/WebKit/WebDocumentText/deselectAll()
func (o WebDocumentTextObject) DeselectAll() {
	objc.Send[struct{}](o.ID, objc.Sel("deselectAll"))
}

// Returns the currently selected text in the web document as a string.
//
// # Return Value
//
// The currently selected text in the web document.
//
// See: https://developer.apple.com/documentation/WebKit/WebDocumentText/selectedString()
func (o WebDocumentTextObject) SelectedString() string {
	rv := objc.Send[objc.ID](o.ID, objc.Sel("selectedString"))
	return foundation.NSStringFromID(rv).String()
}

// Returns the currently selected text in the web document as an attributed
// string.
//
// # Return Value
//
// An attributed string containing the currently selected text in the web
// document.
//
// See: https://developer.apple.com/documentation/WebKit/WebDocumentText/selectedAttributedString()
func (o WebDocumentTextObject) SelectedAttributedString() foundation.NSAttributedString {
	rv := objc.Send[objc.ID](o.ID, objc.Sel("selectedAttributedString"))
	return foundation.NSAttributedStringFromID(rv)
}

// Returns a Boolean value that indicates whether the web document supports
// text encoding.
//
// # Return Value
//
// true if the web document supports text encoding; otherwise, false.
//
// See: https://developer.apple.com/documentation/WebKit/WebDocumentText/supportsTextEncoding()
func (o WebDocumentTextObject) SupportsTextEncoding() bool {
	rv := objc.Send[bool](o.ID, objc.Sel("supportsTextEncoding"))
	return rv
}
