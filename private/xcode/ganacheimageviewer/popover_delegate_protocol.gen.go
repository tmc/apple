// Code generated from Apple documentation for ganacheimageviewer. DO NOT EDIT.

package ganacheimageviewer

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// NSPopoverDelegate protocol.
type NSPopoverDelegate interface {
	objectivec.IObject

	// DetachableWindowForPopover protocol.
	DetachableWindowForPopover(popover objectivec.IObject) objectivec.IObject

	// PopoverDidClose protocol.
	PopoverDidClose(close_ objectivec.IObject)

	// PopoverDidDetach protocol.
	PopoverDidDetach(detach objectivec.IObject)

	// PopoverDidShow protocol.
	PopoverDidShow(show objectivec.IObject)

	// PopoverShouldClose protocol.
	PopoverShouldClose(close_ objectivec.IObject) bool

	// PopoverShouldDetach protocol.
	PopoverShouldDetach(detach objectivec.IObject) bool

	// PopoverWillClose protocol.
	PopoverWillClose(close_ objectivec.IObject)

	// PopoverWillShow protocol.
	PopoverWillShow(show objectivec.IObject)
}

// NSPopoverDelegateObject wraps an existing Objective-C object that conforms to the NSPopoverDelegate protocol.
type NSPopoverDelegateObject struct {
	objectivec.Object
}

func (o NSPopoverDelegateObject) BaseObject() objectivec.Object {
	return o.Object
}

// NSPopoverDelegateObjectFromID constructs a [NSPopoverDelegateObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func NSPopoverDelegateObjectFromID(id objc.ID) NSPopoverDelegateObject {
	return NSPopoverDelegateObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o NSPopoverDelegateObject) DetachableWindowForPopover(popover objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("detachableWindowForPopover:"), popover)
	return objectivec.Object{ID: rv}
}
func (o NSPopoverDelegateObject) PopoverDidClose(close_ objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("popoverDidClose:"), close_)
}
func (o NSPopoverDelegateObject) PopoverDidDetach(detach objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("popoverDidDetach:"), detach)
}
func (o NSPopoverDelegateObject) PopoverDidShow(show objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("popoverDidShow:"), show)
}
func (o NSPopoverDelegateObject) PopoverShouldClose(close_ objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("popoverShouldClose:"), close_)
	return rv
}
func (o NSPopoverDelegateObject) PopoverShouldDetach(detach objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("popoverShouldDetach:"), detach)
	return rv
}
func (o NSPopoverDelegateObject) PopoverWillClose(close_ objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("popoverWillClose:"), close_)
}
func (o NSPopoverDelegateObject) PopoverWillShow(show objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("popoverWillShow:"), show)
}
