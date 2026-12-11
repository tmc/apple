// Code generated from Apple documentation for AppKit. DO NOT EDIT.

package appkit

import (
	"fmt"

	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

var _ = fmt.Sprintf

// A set of methods that drawer delegates implement to open, close, and resize the drawer.
//
// See: https://developer.apple.com/documentation/AppKit/NSDrawerDelegate
type NSDrawerDelegate interface {
	objectivec.IObject
}

// NSDrawerDelegateObject wraps an existing Objective-C object that conforms to the NSDrawerDelegate protocol.
type NSDrawerDelegateObject struct {
	objectivec.Object
}

func (o NSDrawerDelegateObject) BaseObject() objectivec.Object {
	return o.Object
}

// NSDrawerDelegateObjectFromID constructs a [NSDrawerDelegateObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func NSDrawerDelegateObjectFromID(id objc.ID) NSDrawerDelegateObject {
	return NSDrawerDelegateObject{
		Object: objectivec.ObjectFromID(id),
	}
}

// Asks the delegate if the specified drawer should open.
//
// sender: The drawer requesting permission to open.
//
// # Return Value
//
// true if the drawer should open; false to prevent the drawer from opening.
//
// # Discussion
//
// This method is invoked on user-initiated attempts to open a drawer by
// dragging it or when the [NSDrawerDelegate] method is called.
//
// See: https://developer.apple.com/documentation/AppKit/NSDrawerDelegate/drawerShouldOpen(_:)
func (o NSDrawerDelegateObject) DrawerShouldOpen(sender objectivec.IObject) bool {
	rv := objc.Send[bool](o.ID, objc.Sel("drawerShouldOpen:"), sender)
	return rv
}

// Notifies the delegate that the drawer will open.
//
// notification: An [NSDrawerDelegate] notification, sent by the default notification center
// immediately before the drawer is opened.
//
// See: https://developer.apple.com/documentation/AppKit/NSDrawerDelegate/drawerWillOpen(_:)
func (o NSDrawerDelegateObject) DrawerWillOpen(notification foundation.NSNotification) {
	objc.Send[struct{}](o.ID, objc.Sel("drawerWillOpen:"), notification)
}

// Notifies the delegate that the drawer has opened.
//
// notification: An [NSDrawerDelegate] notification, sent by the default notification center
// immediately after the drawer has opened.
//
// See: https://developer.apple.com/documentation/AppKit/NSDrawerDelegate/drawerDidOpen(_:)
func (o NSDrawerDelegateObject) DrawerDidOpen(notification foundation.NSNotification) {
	objc.Send[struct{}](o.ID, objc.Sel("drawerDidOpen:"), notification)
}

// Asks the delegate if the specified drawer should close.
//
// sender: The drawer being closed.
//
// # Return Value
//
// true to allow the drawer to close; false to prevent it from closing.
//
// # Discussion
//
// This method is invoked on user-initiated attempts to close a drawer by
// dragging it or when the [NSDrawerDelegate] method is called.
//
// See: https://developer.apple.com/documentation/AppKit/NSDrawerDelegate/drawerShouldClose(_:)
func (o NSDrawerDelegateObject) DrawerShouldClose(sender objectivec.IObject) bool {
	rv := objc.Send[bool](o.ID, objc.Sel("drawerShouldClose:"), sender)
	return rv
}

// Notifies the delegate the drawer will close.
//
// notification: An [NSDrawerDelegate] notification sent by the default notification center
// immediately before the drawer is closed.
//
// See: https://developer.apple.com/documentation/AppKit/NSDrawerDelegate/drawerWillClose(_:)
func (o NSDrawerDelegateObject) DrawerWillClose(notification foundation.NSNotification) {
	objc.Send[struct{}](o.ID, objc.Sel("drawerWillClose:"), notification)
}

// Notifies the delegate that the drawer has closed.
//
// notification: An [NSDrawerDelegate] notification sent by the default notification center
// immediately after the drawer has closed.
//
// See: https://developer.apple.com/documentation/AppKit/NSDrawerDelegate/drawerDidClose(_:)
func (o NSDrawerDelegateObject) DrawerDidClose(notification foundation.NSNotification) {
	objc.Send[struct{}](o.ID, objc.Sel("drawerDidClose:"), notification)
}

// Invoked when the user resizes the drawer or parent.
//
// sender: The drawer being resized.
//
// contentSize: The proposed new size of the drawer.
//
// # Return Value
//
// The size that the drawer should be resized to. To resize to a different
// size, simply return the desired size from this method; to avoid resizing,
// return the current size.
//
// # Discussion
//
// The receiver’s minimum and maximum size constraints have already been
// applied when this method is invoked. While the user is resizing an
// [NSDrawer] or its parent, the delegate is sent a series of
// `windowWillResize` messages as the [NSDrawer] or parent window is dragged.
//
// See: https://developer.apple.com/documentation/AppKit/NSDrawerDelegate/drawerWillResizeContents(_:to:)
func (o NSDrawerDelegateObject) DrawerWillResizeContentsToSize(sender objectivec.IObject, contentSize corefoundation.CGSize) corefoundation.CGSize {
	rv := objc.Send[corefoundation.CGSize](o.ID, objc.Sel("drawerWillResizeContents:toSize:"), sender, contentSize)
	return rv
}

// NSDrawerDelegateConfig holds optional typed callbacks for [NSDrawerDelegate] methods.
// Set non-nil fields to register the corresponding Objective-C delegate method.
// Methods with nil callbacks are not registered, so [NSObject.RespondsToSelector]
// returns false for them — matching the Objective-C delegate pattern exactly.
//
// See [Apple Documentation] for protocol details.
//
// [Apple Documentation]: https://developer.apple.com/documentation/appkit/nsdrawerdelegate
type NSDrawerDelegateConfig struct {

	// Opening and Closing Drawers
	// ShouldOpen — Asks the delegate if the specified drawer should open.
	ShouldOpen func(sender NSDrawer) bool
	// WillOpen — Notifies the delegate that the drawer will open.
	WillOpen func(notification foundation.NSNotification)
	// DidOpen — Notifies the delegate that the drawer has opened.
	DidOpen func(notification foundation.NSNotification)
	// ShouldClose — Asks the delegate if the specified drawer should close.
	ShouldClose func(sender NSDrawer) bool
	// WillClose — Notifies the delegate the drawer will close.
	WillClose func(notification foundation.NSNotification)
	// DidClose — Notifies the delegate that the drawer has closed.
	DidClose func(notification foundation.NSNotification)
}

// NewNSDrawerDelegate creates an Objective-C object implementing the [NSDrawerDelegate] protocol.
//
// Each call registers a unique Objective-C class containing only the methods
// set in config. This means [NSObject.RespondsToSelector] works correctly
// for optional delegate methods — only non-nil callbacks are registered.
//
// The returned [NSDrawerDelegateObject] satisfies the [NSDrawerDelegate] interface
// and can be passed directly to SetDelegate and similar methods.
//
// See [Apple Documentation] for protocol details.
//
// [Apple Documentation]: https://developer.apple.com/documentation/appkit/nsdrawerdelegate
func NewNSDrawerDelegate(config NSDrawerDelegateConfig) NSDrawerDelegateObject {
	n := delegateClassCounter.Add(1)
	className := fmt.Sprintf("GoNSDrawerDelegate_%d", n)

	var methods []objc.MethodDef

	if config.ShouldOpen != nil {
		fn := config.ShouldOpen
		methods = append(methods, objc.MethodDef{
			Cmd: objc.RegisterName("drawerShouldOpen:"),
			Fn: func(self objc.ID, _cmd objc.SEL, senderID objc.ID) bool {
				// Names which delegate was running if a panic unwinds out of
				// it. The frames between here and the Objective-C caller are
				// runtime and purego dispatch, so without this the traceback
				// never says which selector dispatched. Deliberately no
				// recover: see [objc.NoteDelegatePanic].
				_delegateDone := false
				defer func() {
					if !_delegateDone {
						objc.NoteDelegatePanic("NSDrawerDelegate", "drawerShouldOpen:")
					}
				}()
				sender := NSDrawerFromID(senderID)
				_delegateResult := fn(sender)
				_delegateDone = true
				return _delegateResult
			},
		})
	}

	if config.WillOpen != nil {
		fn := config.WillOpen
		methods = append(methods, objc.MethodDef{
			Cmd: objc.RegisterName("drawerWillOpen:"),
			Fn: func(self objc.ID, _cmd objc.SEL, notificationID objc.ID) {
				// Names which delegate was running if a panic unwinds out of
				// it. The frames between here and the Objective-C caller are
				// runtime and purego dispatch, so without this the traceback
				// never says which selector dispatched. Deliberately no
				// recover: see [objc.NoteDelegatePanic].
				_delegateDone := false
				defer func() {
					if !_delegateDone {
						objc.NoteDelegatePanic("NSDrawerDelegate", "drawerWillOpen:")
					}
				}()
				notification := foundation.NSNotificationFromID(notificationID)
				fn(notification)
				_delegateDone = true
			},
		})
	}

	if config.DidOpen != nil {
		fn := config.DidOpen
		methods = append(methods, objc.MethodDef{
			Cmd: objc.RegisterName("drawerDidOpen:"),
			Fn: func(self objc.ID, _cmd objc.SEL, notificationID objc.ID) {
				// Names which delegate was running if a panic unwinds out of
				// it. The frames between here and the Objective-C caller are
				// runtime and purego dispatch, so without this the traceback
				// never says which selector dispatched. Deliberately no
				// recover: see [objc.NoteDelegatePanic].
				_delegateDone := false
				defer func() {
					if !_delegateDone {
						objc.NoteDelegatePanic("NSDrawerDelegate", "drawerDidOpen:")
					}
				}()
				notification := foundation.NSNotificationFromID(notificationID)
				fn(notification)
				_delegateDone = true
			},
		})
	}

	if config.ShouldClose != nil {
		fn := config.ShouldClose
		methods = append(methods, objc.MethodDef{
			Cmd: objc.RegisterName("drawerShouldClose:"),
			Fn: func(self objc.ID, _cmd objc.SEL, senderID objc.ID) bool {
				// Names which delegate was running if a panic unwinds out of
				// it. The frames between here and the Objective-C caller are
				// runtime and purego dispatch, so without this the traceback
				// never says which selector dispatched. Deliberately no
				// recover: see [objc.NoteDelegatePanic].
				_delegateDone := false
				defer func() {
					if !_delegateDone {
						objc.NoteDelegatePanic("NSDrawerDelegate", "drawerShouldClose:")
					}
				}()
				sender := NSDrawerFromID(senderID)
				_delegateResult := fn(sender)
				_delegateDone = true
				return _delegateResult
			},
		})
	}

	if config.WillClose != nil {
		fn := config.WillClose
		methods = append(methods, objc.MethodDef{
			Cmd: objc.RegisterName("drawerWillClose:"),
			Fn: func(self objc.ID, _cmd objc.SEL, notificationID objc.ID) {
				// Names which delegate was running if a panic unwinds out of
				// it. The frames between here and the Objective-C caller are
				// runtime and purego dispatch, so without this the traceback
				// never says which selector dispatched. Deliberately no
				// recover: see [objc.NoteDelegatePanic].
				_delegateDone := false
				defer func() {
					if !_delegateDone {
						objc.NoteDelegatePanic("NSDrawerDelegate", "drawerWillClose:")
					}
				}()
				notification := foundation.NSNotificationFromID(notificationID)
				fn(notification)
				_delegateDone = true
			},
		})
	}

	if config.DidClose != nil {
		fn := config.DidClose
		methods = append(methods, objc.MethodDef{
			Cmd: objc.RegisterName("drawerDidClose:"),
			Fn: func(self objc.ID, _cmd objc.SEL, notificationID objc.ID) {
				// Names which delegate was running if a panic unwinds out of
				// it. The frames between here and the Objective-C caller are
				// runtime and purego dispatch, so without this the traceback
				// never says which selector dispatched. Deliberately no
				// recover: see [objc.NoteDelegatePanic].
				_delegateDone := false
				defer func() {
					if !_delegateDone {
						objc.NoteDelegatePanic("NSDrawerDelegate", "drawerDidClose:")
					}
				}()
				notification := foundation.NSNotificationFromID(notificationID)
				fn(notification)
				_delegateDone = true
			},
		})
	}

	nsObjectClass := objc.GetClass("NSObject")
	proto := objc.GetProtocol("NSDrawerDelegate")

	var protocols []*objc.Protocol
	if proto != nil {
		protocols = append(protocols, proto)
	}

	cls, err := objc.RegisterClass(className, nsObjectClass, protocols, nil, methods)
	if err != nil {
		panic(fmt.Sprintf("NewNSDrawerDelegate: RegisterClass %s: %v", className, err))
	}

	instance := objc.ID(cls).Send(objc.RegisterName("alloc")).Send(objc.RegisterName("init"))
	return NSDrawerDelegateObjectFromID(instance)
}
