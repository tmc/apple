// Code generated from Apple documentation for ganacheimageviewer. DO NOT EDIT.

package ganacheimageviewer

import (
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// NSControlTextEditingDelegate protocol.
type NSControlTextEditingDelegate interface {
	objectivec.IObject

	// ControlDidFailToFormatStringErrorDescription protocol.
	ControlDidFailToFormatStringErrorDescription(control objectivec.IObject, string_ objectivec.IObject, description objectivec.IObject) bool

	// ControlDidFailToValidatePartialStringErrorDescription protocol.
	ControlDidFailToValidatePartialStringErrorDescription(control objectivec.IObject, string_ objectivec.IObject, description objectivec.IObject)

	// ControlIsValidObject protocol.
	ControlIsValidObject(control objectivec.IObject, object objectivec.IObject) bool

	// ControlTextShouldBeginEditing protocol.
	ControlTextShouldBeginEditing(control objectivec.IObject, editing objectivec.IObject) bool

	// ControlTextShouldEndEditing protocol.
	ControlTextShouldEndEditing(control objectivec.IObject, editing objectivec.IObject) bool

	// ControlTextViewCompletionsForPartialWordRangeIndexOfSelectedItem protocol.
	ControlTextViewCompletionsForPartialWordRangeIndexOfSelectedItem(control objectivec.IObject, view objectivec.IObject, completions objectivec.IObject, range_ foundation.NSRange, item *int64) objectivec.IObject

	// ControlTextViewDoCommandBySelector protocol.
	ControlTextViewDoCommandBySelector(control objectivec.IObject, view objectivec.IObject, selector objc.SEL) bool

	// ControlTextDidBeginEditing protocol.
	ControlTextDidBeginEditing(editing objectivec.IObject)

	// ControlTextDidChange protocol.
	ControlTextDidChange(change objectivec.IObject)

	// ControlTextDidEndEditing protocol.
	ControlTextDidEndEditing(editing objectivec.IObject)
}

// NSControlTextEditingDelegateObject wraps an existing Objective-C object that conforms to the NSControlTextEditingDelegate protocol.
type NSControlTextEditingDelegateObject struct {
	objectivec.Object
}

func (o NSControlTextEditingDelegateObject) BaseObject() objectivec.Object {
	return o.Object
}

// NSControlTextEditingDelegateObjectFromID constructs a [NSControlTextEditingDelegateObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func NSControlTextEditingDelegateObjectFromID(id objc.ID) NSControlTextEditingDelegateObject {
	return NSControlTextEditingDelegateObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o NSControlTextEditingDelegateObject) ControlDidFailToFormatStringErrorDescription(control objectivec.IObject, string_ objectivec.IObject, description objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("control:didFailToFormatString:errorDescription:"), control, string_, description)
	return rv
}
func (o NSControlTextEditingDelegateObject) ControlDidFailToValidatePartialStringErrorDescription(control objectivec.IObject, string_ objectivec.IObject, description objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("control:didFailToValidatePartialString:errorDescription:"), control, string_, description)
}
func (o NSControlTextEditingDelegateObject) ControlIsValidObject(control objectivec.IObject, object objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("control:isValidObject:"), control, object)
	return rv
}
func (o NSControlTextEditingDelegateObject) ControlTextShouldBeginEditing(control objectivec.IObject, editing objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("control:textShouldBeginEditing:"), control, editing)
	return rv
}
func (o NSControlTextEditingDelegateObject) ControlTextShouldEndEditing(control objectivec.IObject, editing objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("control:textShouldEndEditing:"), control, editing)
	return rv
}
func (o NSControlTextEditingDelegateObject) ControlTextViewCompletionsForPartialWordRangeIndexOfSelectedItem(control objectivec.IObject, view objectivec.IObject, completions objectivec.IObject, range_ foundation.NSRange, item *int64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("control:textView:completions:forPartialWordRange:indexOfSelectedItem:"), control, view, completions, range_, item)
	return objectivec.Object{ID: rv}
}
func (o NSControlTextEditingDelegateObject) ControlTextViewDoCommandBySelector(control objectivec.IObject, view objectivec.IObject, selector objc.SEL) bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("control:textView:doCommandBySelector:"), control, view, selector)
	return rv
}
func (o NSControlTextEditingDelegateObject) ControlTextDidBeginEditing(editing objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("controlTextDidBeginEditing:"), editing)
}
func (o NSControlTextEditingDelegateObject) ControlTextDidChange(change objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("controlTextDidChange:"), change)
}
func (o NSControlTextEditingDelegateObject) ControlTextDidEndEditing(editing objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("controlTextDidEndEditing:"), editing)
}
