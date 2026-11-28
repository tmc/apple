// Code generated from Apple documentation for ganacheimageviewer. DO NOT EDIT.

package ganacheimageviewer

import (
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// NSTextFieldDelegate protocol.
type NSTextFieldDelegate interface {
	objectivec.IObject

	// TextFieldTextViewCandidatesForSelectedRange protocol.
	TextFieldWithTextViewCandidatesForSelectedRange(field objectivec.IObject, view objectivec.IObject, candidates objectivec.IObject, range_ foundation.NSRange) objectivec.IObject

	// TextFieldTextViewCandidatesForSelectedRange protocol.
	TextFieldTextViewCandidatesForSelectedRange(field objectivec.IObject, view objectivec.IObject, range_ foundation.NSRange) objectivec.IObject

	// TextFieldTextViewShouldSelectCandidateAtIndex protocol.
	TextFieldTextViewShouldSelectCandidateAtIndex(field objectivec.IObject, view objectivec.IObject, index uint64) bool
}

// NSTextFieldDelegateObject wraps an existing Objective-C object that conforms to the NSTextFieldDelegate protocol.
type NSTextFieldDelegateObject struct {
	objectivec.Object
}

func (o NSTextFieldDelegateObject) BaseObject() objectivec.Object {
	return o.Object
}

// NSTextFieldDelegateObjectFromID constructs a [NSTextFieldDelegateObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func NSTextFieldDelegateObjectFromID(id objc.ID) NSTextFieldDelegateObject {
	return NSTextFieldDelegateObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o NSTextFieldDelegateObject) TextFieldWithTextViewCandidatesForSelectedRange(field objectivec.IObject, view objectivec.IObject, candidates objectivec.IObject, range_ foundation.NSRange) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("textField:textView:candidates:forSelectedRange:"), field, view, candidates, range_)
	return objectivec.Object{ID: rv}
}
func (o NSTextFieldDelegateObject) TextFieldTextViewCandidatesForSelectedRange(field objectivec.IObject, view objectivec.IObject, range_ foundation.NSRange) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("textField:textView:candidatesForSelectedRange:"), field, view, range_)
	return objectivec.Object{ID: rv}
}
func (o NSTextFieldDelegateObject) TextFieldTextViewShouldSelectCandidateAtIndex(field objectivec.IObject, view objectivec.IObject, index uint64) bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("textField:textView:shouldSelectCandidateAtIndex:"), field, view, index)
	return rv
}
