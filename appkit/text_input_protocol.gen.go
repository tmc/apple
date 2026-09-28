// Code generated from Apple documentation for AppKit. DO NOT EDIT.

package appkit

import (
	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// A set of methods that text views need to implement to interact properly with the text input management system.
//
// See: https://developer.apple.com/documentation/AppKit/NSTextInput
type NSTextInput interface {
	objectivec.IObject

	// Returns an attributed string derived from the given range in the receiver’s text storage.
	//
	// See: https://developer.apple.com/documentation/AppKit/NSTextInput/attributedSubstringFromRange:
	AttributedSubstringFromRange(range_ foundation.NSRange) foundation.NSAttributedString

	// Returns the index of the character whose frame rectangle includes the given point.
	//
	// See: https://developer.apple.com/documentation/AppKit/NSTextInput/characterIndexForPoint:
	CharacterIndexForPoint(point corefoundation.CGPoint) uint

	// Returns a number used to identify the receiver’s context to the input server.
	//
	// See: https://developer.apple.com/documentation/AppKit/NSTextInput/conversationIdentifier
	ConversationIdentifier() int

	// Invokes the given selector if possible.
	//
	// See: https://developer.apple.com/documentation/AppKit/NSTextInput/doCommandBySelector:
	DoCommandBySelector(selector objc.SEL)

	// Returns the first frame rectangle for characters in the given range, in screen coordinates.
	//
	// See: https://developer.apple.com/documentation/AppKit/NSTextInput/firstRectForCharacterRange:
	FirstRectForCharacterRange(range_ foundation.NSRange) corefoundation.CGRect

	// Returns a Boolean value indicating whether or not the receiver has marked text.
	//
	// See: https://developer.apple.com/documentation/AppKit/NSTextInput/hasMarkedText
	HasMarkedText() bool

	// Inserts the given string into the receiver’s text storage.
	//
	// See: https://developer.apple.com/documentation/AppKit/NSTextInput/insertText:
	InsertText(string_ objectivec.IObject)

	// Returns the range of the marked text.
	//
	// See: https://developer.apple.com/documentation/AppKit/NSTextInput/markedRange
	MarkedRange() foundation.Range

	// Returns the range of selected text.
	//
	// See: https://developer.apple.com/documentation/AppKit/NSTextInput/selectedRange
	SelectedRange() foundation.Range

	// Replaces currently marked text in the receiver’s text storage with the given string and sets the selection to the given range, computed from the beginning of the marked text.
	//
	// See: https://developer.apple.com/documentation/AppKit/NSTextInput/setMarkedText:selectedRange:
	SetMarkedTextSelectedRange(string_ objectivec.IObject, selRange foundation.NSRange)

	// Removes any marking from pending input text and disposes of the marked text as it wishes. The text view should accept the marked text as if it had been inserted normally.
	//
	// See: https://developer.apple.com/documentation/AppKit/NSTextInput/unmarkText
	UnmarkText()

	// Returns an array of names for the attributes supported by the receiver.
	//
	// See: https://developer.apple.com/documentation/AppKit/NSTextInput/validAttributesForMarkedText
	ValidAttributesForMarkedText() foundation.INSArray
}

// NSTextInputObject wraps an existing Objective-C object that conforms to the NSTextInput protocol.
type NSTextInputObject struct {
	objectivec.Object
}

func (o NSTextInputObject) BaseObject() objectivec.Object {
	return o.Object
}

// NSTextInputObjectFromID constructs a [NSTextInputObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func NSTextInputObjectFromID(id objc.ID) NSTextInputObject {
	return NSTextInputObject{
		Object: objectivec.ObjectFromID(id),
	}
}

// Returns an attributed string derived from the given range in the
// receiver’s text storage.
//
// range: The range in the text storage from which to create the returned string.
//
// # Return Value
//
// The string created from the given range.
//
// # Discussion
//
// This method allows input mangers to query any range in text storage.
//
// An implementation of this method should be prepared for `theRange` to be
// out-of-bounds. For example, the InkWell text input service can ask for the
// contents of the text input client that extends beyond the document’s
// range. In this case, you should return the intersection of the document’s
// range and `theRange`. If the location of `theRange` is completely outside
// of the document’s range, return `nil`.
//
// See: https://developer.apple.com/documentation/AppKit/NSTextInput/attributedSubstringFromRange:
func (o NSTextInputObject) AttributedSubstringFromRange(range_ foundation.NSRange) foundation.NSAttributedString {
	rv := objc.Send[objc.ID](o.ID, objc.Sel("attributedSubstringFromRange:"), range_)
	return foundation.NSAttributedStringFromID(rv)
}

// Returns the index of the character whose frame rectangle includes the given
// point.
//
// point: A point, in screen coordinates.
//
// # Return Value
//
// The character index, measured from the start of the receiver’s text
// storage, of the character containing the given point. Returns [NSNotFound]
// if the cursor is not within a character.
//
// See: https://developer.apple.com/documentation/AppKit/NSTextInput/characterIndexForPoint:
func (o NSTextInputObject) CharacterIndexForPoint(point corefoundation.CGPoint) uint {
	rv := objc.Send[uint](o.ID, objc.Sel("characterIndexForPoint:"), point)
	return rv
}

// Returns a number used to identify the receiver’s context to the input
// server.
//
// # Return Value
//
// The identifying number of the receiver.
//
// # Discussion
//
// Each text view within an application should return a unique identifier
// (typically its address). However, multiple text views sharing the same text
// storage must all return the same identifier.
//
// See: https://developer.apple.com/documentation/AppKit/NSTextInput/conversationIdentifier
func (o NSTextInputObject) ConversationIdentifier() int {
	rv := objc.Send[int](o.ID, objc.Sel("conversationIdentifier"))
	return rv
}

// Invokes the given selector if possible.
//
// selector: The selector to be invoked.
//
// # Discussion
//
// If `selector` cannot be invoked, then [DoCommandBySelector] should not pass
// this message up the responder chain. [NSResponder] also implements this
// method, and it does forward uninvokable commands up the responder chain,
// but a text view should not. A text view implementing the [NSTextInput]
// protocol inherits from [NSView], which inherits from [NSResponder], so your
// implementation of this method will override the one in [NSResponder]. It
// should not call `super`.
//
// See: https://developer.apple.com/documentation/AppKit/NSTextInput/doCommandBySelector:
func (o NSTextInputObject) DoCommandBySelector(selector objc.SEL) {
	objc.Send[struct{}](o.ID, objc.Sel("doCommandBySelector:"), selector)
}

// Returns the first frame rectangle for characters in the given range, in
// screen coordinates.
//
// range: The character range whose frame is returned.
//
// # Return Value
//
// The frame rectangle for the given range of characters.
//
// # Discussion
//
// If `theRange` spans multiple lines of text in the text view, the rectangle
// returned is the one for the characters in the first line. If the length of
// `theRange` is 0 (as it would be if there is nothing selected at the
// insertion point), the rectangle coincides with the insertion point, and its
// width is 0.
//
// See: https://developer.apple.com/documentation/AppKit/NSTextInput/firstRectForCharacterRange:
func (o NSTextInputObject) FirstRectForCharacterRange(range_ foundation.NSRange) corefoundation.CGRect {
	rv := objc.Send[corefoundation.CGRect](o.ID, objc.Sel("firstRectForCharacterRange:"), range_)
	return rv
}

// Returns a Boolean value indicating whether or not the receiver has marked
// text.
//
// # Return Value
//
// true if the receiver has marked text, false if it doesn’t.
//
// # Discussion
//
// Unlike other methods in this protocol, this one is not called by an input
// server. The text view itself may call this method to determine whether
// there currently is marked text. [NSTextView], for example, disables the
// Edit > Copy menu item when this method returns true.
//
// See: https://developer.apple.com/documentation/AppKit/NSTextInput/hasMarkedText
func (o NSTextInputObject) HasMarkedText() bool {
	rv := objc.Send[bool](o.ID, objc.Sel("hasMarkedText"))
	return rv
}

// Inserts the given string into the receiver’s text storage.
//
// string: Either an [NSString] or an [NSAttributedString] object.
//
// # Discussion
//
// This method is the entry point for inserting text typed by the user and is
// generally not suitable for other purposes. Programmatic modification of the
// text is best done by operating on the text storage directly. Because this
// method pertains to the actions of the user, the text view must be editable
// for the insertion to work.
//
// See: https://developer.apple.com/documentation/AppKit/NSTextInput/insertText:
func (o NSTextInputObject) InsertText(string_ objectivec.IObject) {
	objc.Send[struct{}](o.ID, objc.Sel("insertText:"), string_)
}

// Returns the range of the marked text.
//
// # Return Value
//
// The range of marked text.
//
// # Discussion
//
// The returned range measures from the start of the receiver’s text
// storage. The return value’s `location` is [NSNotFound], and its `length`
// is 0 if and only if [HasMarkedText] returns false.
//
// See: https://developer.apple.com/documentation/AppKit/NSTextInput/markedRange
func (o NSTextInputObject) MarkedRange() foundation.Range {
	rv := objc.Send[foundation.NSRange](o.ID, objc.Sel("markedRange"))
	return foundation.Range(rv)
}

// Returns the range of selected text.
//
// # Return Value
//
// The range of selected text.
//
// # Discussion
//
// The returned range measures from the start of the receiver’s text
// storage. If there is no selection, the return value’s `location` is
// [NSNotFound], and its `length` is 0.
//
// See: https://developer.apple.com/documentation/AppKit/NSTextInput/selectedRange
func (o NSTextInputObject) SelectedRange() foundation.Range {
	rv := objc.Send[foundation.NSRange](o.ID, objc.Sel("selectedRange"))
	return foundation.Range(rv)
}

// Replaces currently marked text in the receiver’s text storage with the
// given string and sets the selection to the given range, computed from the
// beginning of the marked text.
//
// string: Either an [NSString] or an [NSAttributedString] object; must not be `nil`.
//
// selRange: The range within `aString` to set as the selection.
//
// # Discussion
//
// If there is no marked text, the current selection is replaced. If there is
// no selection, the string is inserted at the insertion point.
//
// See: https://developer.apple.com/documentation/AppKit/NSTextInput/setMarkedText:selectedRange:
func (o NSTextInputObject) SetMarkedTextSelectedRange(string_ objectivec.IObject, selRange foundation.NSRange) {
	objc.Send[struct{}](o.ID, objc.Sel("setMarkedText:selectedRange:"), string_, selRange)
}

// Removes any marking from pending input text and disposes of the marked text
// as it wishes. The text view should accept the marked text as if it had been
// inserted normally.
//
// See: https://developer.apple.com/documentation/AppKit/NSTextInput/unmarkText
func (o NSTextInputObject) UnmarkText() {
	objc.Send[struct{}](o.ID, objc.Sel("unmarkText"))
}

// Returns an array of names for the attributes supported by the receiver.
//
// # Return Value
//
// An array of [NSString] objects representing names for the supported
// attributes.
//
// # Discussion
//
// The input server may choose to use some of these attributes in the text it
// inserts or in marked text. Returns an empty array if no attributes are
// supported. See NSAttributedString Additions for the set of string constants
// that you could return in the array.
//
// See: https://developer.apple.com/documentation/AppKit/NSTextInput/validAttributesForMarkedText
func (o NSTextInputObject) ValidAttributesForMarkedText() foundation.INSArray {
	rv := objc.Send[objc.ID](o.ID, objc.Sel("validAttributesForMarkedText"))
	return foundation.NSArrayFromID(rv)
}
