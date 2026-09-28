// Code generated from Apple documentation for AppKit. DO NOT EDIT.

package appkit

import (
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// NSInputServiceProvider protocol.
//
// See: https://developer.apple.com/documentation/AppKit/NSInputServiceProvider
type NSInputServiceProvider interface {
	objectivec.IObject

	// ActiveConversationChangedToNewConversation protocol.
	//
	// See: https://developer.apple.com/documentation/AppKit/NSInputServiceProvider/activeConversationChanged:toNewConversation:
	ActiveConversationChangedToNewConversation(sender objectivec.IObject, newConversation int)

	// ActiveConversationWillChangeFromOldConversation protocol.
	//
	// See: https://developer.apple.com/documentation/AppKit/NSInputServiceProvider/activeConversationWillChange:fromOldConversation:
	ActiveConversationWillChangeFromOldConversation(sender objectivec.IObject, oldConversation int)

	// CanBeDisabled protocol.
	//
	// See: https://developer.apple.com/documentation/AppKit/NSInputServiceProvider/canBeDisabled
	CanBeDisabled() bool

	// DoCommandBySelectorClient protocol.
	//
	// See: https://developer.apple.com/documentation/AppKit/NSInputServiceProvider/doCommandBySelector:client:
	DoCommandBySelectorClient(selector objc.SEL, sender objectivec.IObject)

	// InputClientBecomeActive protocol.
	//
	// See: https://developer.apple.com/documentation/AppKit/NSInputServiceProvider/inputClientBecomeActive:
	InputClientBecomeActive(sender objectivec.IObject)

	// InputClientDisabled protocol.
	//
	// See: https://developer.apple.com/documentation/AppKit/NSInputServiceProvider/inputClientDisabled:
	InputClientDisabled(sender objectivec.IObject)

	// InputClientEnabled protocol.
	//
	// See: https://developer.apple.com/documentation/AppKit/NSInputServiceProvider/inputClientEnabled:
	InputClientEnabled(sender objectivec.IObject)

	// InputClientResignActive protocol.
	//
	// See: https://developer.apple.com/documentation/AppKit/NSInputServiceProvider/inputClientResignActive:
	InputClientResignActive(sender objectivec.IObject)

	// InsertTextClient protocol.
	//
	// See: https://developer.apple.com/documentation/AppKit/NSInputServiceProvider/insertText:client:
	InsertTextClient(string_ objectivec.IObject, sender objectivec.IObject)

	// MarkedTextAbandoned protocol.
	//
	// See: https://developer.apple.com/documentation/AppKit/NSInputServiceProvider/markedTextAbandoned:
	MarkedTextAbandoned(sender objectivec.IObject)

	// MarkedTextSelectionChangedClient protocol.
	//
	// See: https://developer.apple.com/documentation/AppKit/NSInputServiceProvider/markedTextSelectionChanged:client:
	MarkedTextSelectionChangedClient(newSel foundation.NSRange, sender objectivec.IObject)

	// Terminate protocol.
	//
	// See: https://developer.apple.com/documentation/AppKit/NSInputServiceProvider/terminate:
	Terminate(sender objectivec.IObject)

	// WantsToDelayTextChangeNotifications protocol.
	//
	// See: https://developer.apple.com/documentation/AppKit/NSInputServiceProvider/wantsToDelayTextChangeNotifications
	WantsToDelayTextChangeNotifications() bool

	// WantsToHandleMouseEvents protocol.
	//
	// See: https://developer.apple.com/documentation/AppKit/NSInputServiceProvider/wantsToHandleMouseEvents
	WantsToHandleMouseEvents() bool

	// WantsToInterpretAllKeystrokes protocol.
	//
	// See: https://developer.apple.com/documentation/AppKit/NSInputServiceProvider/wantsToInterpretAllKeystrokes
	WantsToInterpretAllKeystrokes() bool
}

// NSInputServiceProviderObject wraps an existing Objective-C object that conforms to the NSInputServiceProvider protocol.
type NSInputServiceProviderObject struct {
	objectivec.Object
}

func (o NSInputServiceProviderObject) BaseObject() objectivec.Object {
	return o.Object
}

// NSInputServiceProviderObjectFromID constructs a [NSInputServiceProviderObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func NSInputServiceProviderObjectFromID(id objc.ID) NSInputServiceProviderObject {
	return NSInputServiceProviderObject{
		Object: objectivec.ObjectFromID(id),
	}
}

// See: https://developer.apple.com/documentation/AppKit/NSInputServiceProvider/activeConversationChanged:toNewConversation:
func (o NSInputServiceProviderObject) ActiveConversationChangedToNewConversation(sender objectivec.IObject, newConversation int) {
	objc.Send[struct{}](o.ID, objc.Sel("activeConversationChanged:toNewConversation:"), sender, newConversation)
}

// See: https://developer.apple.com/documentation/AppKit/NSInputServiceProvider/activeConversationWillChange:fromOldConversation:
func (o NSInputServiceProviderObject) ActiveConversationWillChangeFromOldConversation(sender objectivec.IObject, oldConversation int) {
	objc.Send[struct{}](o.ID, objc.Sel("activeConversationWillChange:fromOldConversation:"), sender, oldConversation)
}

// See: https://developer.apple.com/documentation/AppKit/NSInputServiceProvider/canBeDisabled
func (o NSInputServiceProviderObject) CanBeDisabled() bool {
	rv := objc.Send[bool](o.ID, objc.Sel("canBeDisabled"))
	return rv
}

// See: https://developer.apple.com/documentation/AppKit/NSInputServiceProvider/doCommandBySelector:client:
func (o NSInputServiceProviderObject) DoCommandBySelectorClient(selector objc.SEL, sender objectivec.IObject) {
	objc.Send[struct{}](o.ID, objc.Sel("doCommandBySelector:client:"), selector, sender)
}

// See: https://developer.apple.com/documentation/AppKit/NSInputServiceProvider/inputClientBecomeActive:
func (o NSInputServiceProviderObject) InputClientBecomeActive(sender objectivec.IObject) {
	objc.Send[struct{}](o.ID, objc.Sel("inputClientBecomeActive:"), sender)
}

// See: https://developer.apple.com/documentation/AppKit/NSInputServiceProvider/inputClientDisabled:
func (o NSInputServiceProviderObject) InputClientDisabled(sender objectivec.IObject) {
	objc.Send[struct{}](o.ID, objc.Sel("inputClientDisabled:"), sender)
}

// See: https://developer.apple.com/documentation/AppKit/NSInputServiceProvider/inputClientEnabled:
func (o NSInputServiceProviderObject) InputClientEnabled(sender objectivec.IObject) {
	objc.Send[struct{}](o.ID, objc.Sel("inputClientEnabled:"), sender)
}

// See: https://developer.apple.com/documentation/AppKit/NSInputServiceProvider/inputClientResignActive:
func (o NSInputServiceProviderObject) InputClientResignActive(sender objectivec.IObject) {
	objc.Send[struct{}](o.ID, objc.Sel("inputClientResignActive:"), sender)
}

// See: https://developer.apple.com/documentation/AppKit/NSInputServiceProvider/insertText:client:
func (o NSInputServiceProviderObject) InsertTextClient(string_ objectivec.IObject, sender objectivec.IObject) {
	objc.Send[struct{}](o.ID, objc.Sel("insertText:client:"), string_, sender)
}

// See: https://developer.apple.com/documentation/AppKit/NSInputServiceProvider/markedTextAbandoned:
func (o NSInputServiceProviderObject) MarkedTextAbandoned(sender objectivec.IObject) {
	objc.Send[struct{}](o.ID, objc.Sel("markedTextAbandoned:"), sender)
}

// See: https://developer.apple.com/documentation/AppKit/NSInputServiceProvider/markedTextSelectionChanged:client:
func (o NSInputServiceProviderObject) MarkedTextSelectionChangedClient(newSel foundation.NSRange, sender objectivec.IObject) {
	objc.Send[struct{}](o.ID, objc.Sel("markedTextSelectionChanged:client:"), newSel, sender)
}

// See: https://developer.apple.com/documentation/AppKit/NSInputServiceProvider/terminate:
func (o NSInputServiceProviderObject) Terminate(sender objectivec.IObject) {
	objc.Send[struct{}](o.ID, objc.Sel("terminate:"), sender)
}

// See: https://developer.apple.com/documentation/AppKit/NSInputServiceProvider/wantsToDelayTextChangeNotifications
func (o NSInputServiceProviderObject) WantsToDelayTextChangeNotifications() bool {
	rv := objc.Send[bool](o.ID, objc.Sel("wantsToDelayTextChangeNotifications"))
	return rv
}

// See: https://developer.apple.com/documentation/AppKit/NSInputServiceProvider/wantsToHandleMouseEvents
func (o NSInputServiceProviderObject) WantsToHandleMouseEvents() bool {
	rv := objc.Send[bool](o.ID, objc.Sel("wantsToHandleMouseEvents"))
	return rv
}

// See: https://developer.apple.com/documentation/AppKit/NSInputServiceProvider/wantsToInterpretAllKeystrokes
func (o NSInputServiceProviderObject) WantsToInterpretAllKeystrokes() bool {
	rv := objc.Send[bool](o.ID, objc.Sel("wantsToInterpretAllKeystrokes"))
	return rv
}
