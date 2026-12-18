// Code generated from Apple documentation for Foundation. DO NOT EDIT.

package foundation

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [NSUserNotificationAction] class.
var (
	_NSUserNotificationActionClass     NSUserNotificationActionClass
	_NSUserNotificationActionClassOnce sync.Once
)

func getNSUserNotificationActionClass() NSUserNotificationActionClass {
	_NSUserNotificationActionClassOnce.Do(func() {
		_NSUserNotificationActionClass = NSUserNotificationActionClass{class: objc.GetClass("NSUserNotificationAction")}
	})
	return _NSUserNotificationActionClass
}

// GetNSUserNotificationActionClass returns the class object for NSUserNotificationAction.
func GetNSUserNotificationActionClass() NSUserNotificationActionClass {
	return getNSUserNotificationActionClass()
}

type NSUserNotificationActionClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (nc NSUserNotificationActionClass) Class() objc.Class {
	return nc.class
}

// Alloc allocates memory for a new instance of the class.
func (nc NSUserNotificationActionClass) Alloc() NSUserNotificationAction {
	rv := objc.Send[NSUserNotificationAction](objc.ID(nc.class), objc.Sel("alloc"))
	return rv
}

// An action that the user can take in response to receiving a notification.
//
// # Overview
//
// User notifications can specify one or more actions to show to the user by
// using the [NSUserNotification.AdditionalActivationAction] or
// [NSUserNotification.AdditionalActions] properties.
// [NSUserNotificationAction] objects contain the localized title shown to the
// user and an identifier used to differentiate between presented actions.
//
// # Getting the Identifier and Title
//
//   - [NSUserNotificationAction.Identifier]: The identifier for the user notification action.
//   - [NSUserNotificationAction.Title]: The localized title shown to the user.
//
// See: https://developer.apple.com/documentation/Foundation/NSUserNotificationAction
type NSUserNotificationAction struct {
	objectivec.Object
}

// NSUserNotificationActionFromID constructs a [NSUserNotificationAction] from an objc.ID.
//
// An action that the user can take in response to receiving a notification.
func NSUserNotificationActionFromID(id objc.ID) NSUserNotificationAction {
	return NSUserNotificationAction{objectivec.Object{ID: id}}
}

// NOTE: NSUserNotificationAction adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [NSUserNotificationAction] class.
//
// # Getting the Identifier and Title
//
//   - [INSUserNotificationAction.Identifier]: The identifier for the user notification action.
//   - [INSUserNotificationAction.Title]: The localized title shown to the user.
//
// See: https://developer.apple.com/documentation/Foundation/NSUserNotificationAction
type INSUserNotificationAction interface {
	objectivec.IObject

	// Topic: Getting the Identifier and Title

	// The identifier for the user notification action.
	Identifier() string
	// The localized title shown to the user.
	Title() string
}

// Init initializes the instance.
func (u NSUserNotificationAction) Init() NSUserNotificationAction {
	rv := objc.Send[NSUserNotificationAction](u.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (u NSUserNotificationAction) Autorelease() NSUserNotificationAction {
	rv := objc.Send[NSUserNotificationAction](u.ID, objc.Sel("autorelease"))
	return rv
}

// NewNSUserNotificationAction creates a new NSUserNotificationAction instance.
func NewNSUserNotificationAction() NSUserNotificationAction {
	class := getNSUserNotificationActionClass()
	rv := objc.Send[NSUserNotificationAction](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// Deprecated: Use [NewNSUserNotificationAction] instead.
//
//go:fix inline
func NewUserNotificationAction() NSUserNotificationAction {
	return NewNSUserNotificationAction()
}

// Creates a user notification action with a specified identifier and title.
//
// identifier: The identifier for the action.
//
// title: A localized string suitable for display to the user.
//
// See: https://developer.apple.com/documentation/Foundation/NSUserNotificationAction/init(identifier:title:)
func NewNSUserNotificationActionWithIdentifierTitle(identifier string, title string) NSUserNotificationAction {
	rv := objc.Send[objc.ID](objc.ID(getNSUserNotificationActionClass().class), objc.Sel("actionWithIdentifier:title:"), objc.String(identifier), objc.String(title))
	return NSUserNotificationActionFromID(rv)
}

// Deprecated: Use [NewNSUserNotificationActionWithIdentifierTitle] instead.
//
//go:fix inline
func NewUserNotificationActionWithIdentifierTitle(identifier string, title string) NSUserNotificationAction {
	return NewNSUserNotificationActionWithIdentifierTitle(identifier, title)
}

// The identifier for the user notification action.
//
// See: https://developer.apple.com/documentation/Foundation/NSUserNotificationAction/identifier
func (u NSUserNotificationAction) Identifier() string {
	rv := objc.Send[objc.ID](u.ID, objc.Sel("identifier"))
	return NSStringFromID(rv).String()
}

// The localized title shown to the user.
//
// See: https://developer.apple.com/documentation/Foundation/NSUserNotificationAction/title
func (u NSUserNotificationAction) Title() string {
	rv := objc.Send[objc.ID](u.ID, objc.Sel("title"))
	return NSStringFromID(rv).String()
}

// Protocol methods for NSCopying
