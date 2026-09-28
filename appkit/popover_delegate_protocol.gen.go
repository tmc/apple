// Code generated from Apple documentation for AppKit. DO NOT EDIT.

package appkit

import (
	"fmt"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

var _ = fmt.Sprintf

// A set of optional methods that a popover delegate can implement to provide additional or custom functionality.
//
// See: https://developer.apple.com/documentation/AppKit/NSPopoverDelegate
type NSPopoverDelegate interface {
	objectivec.IObject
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

// Detaches the popover creating a window containing the content.
//
// popover: The popover.
//
// # Return Value
//
// Returns a window instance to which the popover should be detached.
//
// # Discussion
//
// You should not remove the popover’s content view as part of your
// implementation of this method.
//
// The popover and the detachable window may be shown at the same time and
// therefore cannot share a content view or content view controller.
//
// If the popover and the detachable window should have the same content, you
// should define the content in a separate nib file and use a view controller
// to instantiate separate copies of the content for the popover and the
// detachable window.
//
// The popover will animate to appear as though it morphs into the detachable
// window (unless the popover’s [NSPopover.Animates] property is set to
// false). The exact animation used is not guaranteed.
//
// If there is no delegate, the delegate does not implement this method, or
// the delegate returns nil, the popup will not be displayed detached.
//
// See: https://developer.apple.com/documentation/AppKit/NSPopoverDelegate/detachableWindow(for:)
func (o NSPopoverDelegateObject) DetachableWindowForPopover(popover INSPopover) INSWindow {
	rv := objc.Send[objc.ID](o.ID, objc.Sel("detachableWindowForPopover:"), popover)
	return NSWindowFromID(rv)
}

// Allows a delegate to override a close request.
//
// popover: The popover.
//
// # Return Value
//
// true if the popover should close, false otherwise.
//
// # Discussion
//
// The popover invokes this method on its delegate whenever it is about to
// close. This gives the delegate a chance to override the close.
//
// If there is no delegate or the delegate does not implement this method the
// default behavior is that the popover will close.
//
// See: https://developer.apple.com/documentation/AppKit/NSPopoverDelegate/popoverShouldClose(_:)
func (o NSPopoverDelegateObject) PopoverShouldClose(popover INSPopover) bool {
	rv := objc.Send[bool](o.ID, objc.Sel("popoverShouldClose:"), popover)
	return rv
}

// Invoked when the popover will show.
//
// # Discussion
//
// Invoked on the delegate when the [willShowNotification] notification is
// sent.
//
// This method will also be invoked on the delegate’s popover, if the method
// has been implemented.
//
// See: https://developer.apple.com/documentation/AppKit/NSPopoverDelegate/popoverWillShow(_:)
//
// [willShowNotification]: https://developer.apple.com/documentation/AppKit/NSPopover/willShowNotification
func (o NSPopoverDelegateObject) PopoverWillShow(notification foundation.NSNotification) {
	objc.Send[struct{}](o.ID, objc.Sel("popoverWillShow:"), notification)
}

// Invoked when the popover has been shown.
//
// # Discussion
//
// Invoked on the delegate when the [didShowNotification] notification is
// sent.
//
// This method will also be invoked on the delegate’s popover, if the method
// has been implemented.
//
// See: https://developer.apple.com/documentation/AppKit/NSPopoverDelegate/popoverDidShow(_:)
//
// [didShowNotification]: https://developer.apple.com/documentation/AppKit/NSPopover/didShowNotification
func (o NSPopoverDelegateObject) PopoverDidShow(notification foundation.NSNotification) {
	objc.Send[struct{}](o.ID, objc.Sel("popoverDidShow:"), notification)
}

// Invoked when the popover is about to close.
//
// # Discussion
//
// Invoked on the delegate when the [willCloseNotification] notification is
// sent.
//
// This method will also be invoked on the delegate’s popover, if the method
// has been implemented.
//
// See: https://developer.apple.com/documentation/AppKit/NSPopoverDelegate/popoverWillClose(_:)
//
// [willCloseNotification]: https://developer.apple.com/documentation/AppKit/NSPopover/willCloseNotification
func (o NSPopoverDelegateObject) PopoverWillClose(notification foundation.NSNotification) {
	objc.Send[struct{}](o.ID, objc.Sel("popoverWillClose:"), notification)
}

// Invoked when the popover did close.
//
// # Discussion
//
// Invoked on the delegate when the [didCloseNotification] notification is
// sent.
//
// This method will also be invoked on the delegate’s popover, if the method
// has been implemented.
//
// See: https://developer.apple.com/documentation/AppKit/NSPopoverDelegate/popoverDidClose(_:)
//
// [didCloseNotification]: https://developer.apple.com/documentation/AppKit/NSPopover/didCloseNotification
func (o NSPopoverDelegateObject) PopoverDidClose(notification foundation.NSNotification) {
	objc.Send[struct{}](o.ID, objc.Sel("popoverDidClose:"), notification)
}

// Indicates that a popover has been released while it’s in an implicitly
// detached state.
//
// popover: The popover that detached from its anchor view and is not closing.
//
// # Discussion
//
// This method is not called when the popover’s detached window is returned
// by [DetachableWindowForPopover].
//
// See: https://developer.apple.com/documentation/AppKit/NSPopoverDelegate/popoverDidDetach(_:)
func (o NSPopoverDelegateObject) PopoverDidDetach(popover INSPopover) {
	objc.Send[struct{}](o.ID, objc.Sel("popoverDidDetach:"), popover)
}

// Returns a Boolean value that indicates whether a popover should detach from
// its positioning view and become a separate window.
//
// popover: The popover that may be detached.
//
// # Discussion
//
// If you don’t implement this method, it returns false by default. If you
// return true from this method, but you don’t implement
// [DetachableWindowForPopover] or you implement it to return `nil`, a
// detachable window is created with the popover’s
// [NSPopover.ContentViewController].
//
// An automatically created window has the same appearance as the detached
// popover. For example, if the popover’s [NSPopover.ContentViewController]
// has a title, it will be bound to and displayed as the title of the detached
// window. When a popover is released in a detached state, it calls
// [PopoverDidDetach] on the delegate. When a detached popover is closed,
// calls to [PopoverShouldClose], [PopoverWillClose], and [PopoverDidClose],
// in addition to the related notifications, specify the reason [standard].
//
// See: https://developer.apple.com/documentation/AppKit/NSPopoverDelegate/popoverShouldDetach(_:)
//
// [standard]: https://developer.apple.com/documentation/AppKit/NSPopover/CloseReason/standard
func (o NSPopoverDelegateObject) PopoverShouldDetach(popover INSPopover) bool {
	rv := objc.Send[bool](o.ID, objc.Sel("popoverShouldDetach:"), popover)
	return rv
}

// NSPopoverDelegateConfig holds optional typed callbacks for [NSPopoverDelegate] methods.
// Set non-nil fields to register the corresponding Objective-C delegate method.
// Methods with nil callbacks are not registered, so [NSObject.RespondsToSelector]
// returns false for them — matching the Objective-C delegate pattern exactly.
//
// See [Apple Documentation] for protocol details.
//
// [Apple Documentation]: https://developer.apple.com/documentation/appkit/nspopoverdelegate
type NSPopoverDelegateConfig struct {

	// Popover Visibility
	// ShouldClose — Allows a delegate to override a close request.
	ShouldClose func(popover NSPopover) bool
	// WillShow — Invoked when the popover will show.
	WillShow func(notification foundation.NSNotification)
	// DidShow — Invoked when the popover has been shown.
	DidShow func(notification foundation.NSNotification)
	// WillClose — Invoked when the popover is about to close.
	WillClose func(notification foundation.NSNotification)
	// DidClose — Invoked when the popover did close.
	DidClose func(notification foundation.NSNotification)
	// DidDetach — Indicates that a popover has been released while it’s in an implicitly detached state.
	DidDetach func(popover NSPopover)
	// ShouldDetach — Returns a Boolean value that indicates whether a popover should detach from its positioning view and become a separate window.
	ShouldDetach func(popover NSPopover) bool

	// Other Methods
	// DetachableWindowForPopover — Detaches the popover creating a window containing the content.
	DetachableWindowForPopover func(popover NSPopover) NSWindow
}

// NewNSPopoverDelegate creates an Objective-C object implementing the [NSPopoverDelegate] protocol.
//
// The object implements only the methods set in config, so
// [NSObject.RespondsToSelector] reports optional delegate methods
// accurately. Objects with the same set of methods share one Objective-C
// class, registered on first use, so creating many of them costs no
// class or callback registration. The caller owns the returned object;
// config is dropped when it deallocates.
//
// The returned [NSPopoverDelegateObject] satisfies the [NSPopoverDelegate] interface
// and can be passed directly to SetDelegate and similar methods.
//
// See [Apple Documentation] for protocol details.
//
// [Apple Documentation]: https://developer.apple.com/documentation/appkit/nspopoverdelegate
func NewNSPopoverDelegate(config NSPopoverDelegateConfig) NSPopoverDelegateObject {
	instance, err := delegateClassNSPopoverDelegate.New(&config, []bool{
		config.DetachableWindowForPopover != nil,
		config.ShouldClose != nil,
		config.WillShow != nil,
		config.DidShow != nil,
		config.WillClose != nil,
		config.DidClose != nil,
		config.DidDetach != nil,
		config.ShouldDetach != nil,
	})
	if err != nil {
		panic(fmt.Sprintf("NewNSPopoverDelegate: %v", err))
	}
	return NSPopoverDelegateObjectFromID(instance)
}

// delegateClassNSPopoverDelegate holds the Objective-C classes behind
// [NewNSPopoverDelegate]. Its methods are shared by every object and find the
// object's [NSPopoverDelegateConfig] with [objc.DelegateConfig].
var delegateClassNSPopoverDelegate = objc.NewDelegateClass("NSPopoverDelegate",
	objc.DelegateMethod{
		Selector: "detachableWindowForPopover:",
		Fn: func(self objc.ID, _cmd objc.SEL, popoverID objc.ID) (_delegateResult objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSPopoverDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.DetachableWindowForPopover == nil {
				return
			}
			fn := _delegateConfig.DetachableWindowForPopover
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSPopoverDelegate", "detachableWindowForPopover:")
				}
			}()
			popover := NSPopoverFromID(popoverID)
			_delegateResult = fn(popover).GetID()
			_delegateDone = true
			return _delegateResult
		},
	},
	objc.DelegateMethod{
		Selector: "popoverShouldClose:",
		Fn: func(self objc.ID, _cmd objc.SEL, popoverID objc.ID) (_delegateResult bool) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSPopoverDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.ShouldClose == nil {
				return
			}
			fn := _delegateConfig.ShouldClose
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSPopoverDelegate", "popoverShouldClose:")
				}
			}()
			popover := NSPopoverFromID(popoverID)
			_delegateResult = fn(popover)
			_delegateDone = true
			return _delegateResult
		},
	},
	objc.DelegateMethod{
		Selector: "popoverWillShow:",
		Fn: func(self objc.ID, _cmd objc.SEL, notificationID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSPopoverDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.WillShow == nil {
				return
			}
			fn := _delegateConfig.WillShow
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSPopoverDelegate", "popoverWillShow:")
				}
			}()
			notification := foundation.NSNotificationFromID(notificationID)
			fn(notification)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "popoverDidShow:",
		Fn: func(self objc.ID, _cmd objc.SEL, notificationID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSPopoverDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.DidShow == nil {
				return
			}
			fn := _delegateConfig.DidShow
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSPopoverDelegate", "popoverDidShow:")
				}
			}()
			notification := foundation.NSNotificationFromID(notificationID)
			fn(notification)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "popoverWillClose:",
		Fn: func(self objc.ID, _cmd objc.SEL, notificationID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSPopoverDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.WillClose == nil {
				return
			}
			fn := _delegateConfig.WillClose
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSPopoverDelegate", "popoverWillClose:")
				}
			}()
			notification := foundation.NSNotificationFromID(notificationID)
			fn(notification)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "popoverDidClose:",
		Fn: func(self objc.ID, _cmd objc.SEL, notificationID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSPopoverDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.DidClose == nil {
				return
			}
			fn := _delegateConfig.DidClose
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSPopoverDelegate", "popoverDidClose:")
				}
			}()
			notification := foundation.NSNotificationFromID(notificationID)
			fn(notification)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "popoverDidDetach:",
		Fn: func(self objc.ID, _cmd objc.SEL, popoverID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSPopoverDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.DidDetach == nil {
				return
			}
			fn := _delegateConfig.DidDetach
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSPopoverDelegate", "popoverDidDetach:")
				}
			}()
			popover := NSPopoverFromID(popoverID)
			fn(popover)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "popoverShouldDetach:",
		Fn: func(self objc.ID, _cmd objc.SEL, popoverID objc.ID) (_delegateResult bool) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSPopoverDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.ShouldDetach == nil {
				return
			}
			fn := _delegateConfig.ShouldDetach
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSPopoverDelegate", "popoverShouldDetach:")
				}
			}()
			popover := NSPopoverFromID(popoverID)
			_delegateResult = fn(popover)
			_delegateDone = true
			return _delegateResult
		},
	},
)
