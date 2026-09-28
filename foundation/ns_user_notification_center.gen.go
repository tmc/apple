// Code generated from Apple documentation for Foundation. DO NOT EDIT.

package foundation

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [NSUserNotificationCenter] class.
var (
	_NSUserNotificationCenterClass     NSUserNotificationCenterClass
	_NSUserNotificationCenterClassOnce sync.Once
)

func getNSUserNotificationCenterClass() NSUserNotificationCenterClass {
	_NSUserNotificationCenterClassOnce.Do(func() {
		_NSUserNotificationCenterClass = NSUserNotificationCenterClass{class: objc.GetClass("NSUserNotificationCenter")}
	})
	return _NSUserNotificationCenterClass
}

// GetNSUserNotificationCenterClass returns the class object for NSUserNotificationCenter.
func GetNSUserNotificationCenterClass() NSUserNotificationCenterClass {
	return getNSUserNotificationCenterClass()
}

type NSUserNotificationCenterClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (nc NSUserNotificationCenterClass) Class() objc.Class {
	return nc.class
}

// Alloc allocates memory for a new instance of the class.
func (nc NSUserNotificationCenterClass) Alloc() NSUserNotificationCenter {
	rv := objc.Send[NSUserNotificationCenter](objc.ID(nc.class), objc.Sel("alloc"))
	return rv
}

// An object that delivers notifications from apps to the user.
//
// # Overview
//
// When a user notification’s delivery date has been reached, or it’s
// manually delivered, the notification center may display the notification to
// the user. The user notification center reserves the right to decide if a
// delivered user notification is presented to the user. For example, it may
// suppress the notification if the application is already frontmost (the
// delegate can override this action). The application can check the result of
// this decision by examining the [NSUserNotification.Presented] property of a
// delivered user notification.
//
// [NSUserNotification] instances the [NSUserNotificationCenter] are tracking
// will be in one of two states: scheduled or delivered. A scheduled user
// notification has a [NSUserNotification.DeliveryDate]. On that delivery
// date, the notification will move from being scheduled to being delivered.
// Note that the user notification may be displayed later than the delivery
// date depending on many factors.
//
// A delivered user notification has an
// [NSUserNotification.ActualDeliveryDate]. That’s the date when it moved
// from being scheduled to delivered, or when it was manually delivered using
// the [deliver(_:)] method.
//
// The application and the user notification center are both ultimately
// subject to the user’s preferences. If the user decides to hide all alerts
// from your application, the `presented` property will still behave as above,
// but the user won’t see any animation or hear any sound.
//
// The [NSUserNotificationCenterDelegate] provides more information about the
// delivered user notification and allows forcing the display of a user
// notification even if the application is frontmost.
//
// # Threading Information
//
// The [NSUserNotificationCenter] class and the [NSUserNotification] class are
// both thread safe.
//
// # Managing the Scheduled Notification Queue
//
//   - [NSUserNotificationCenter.ScheduledNotifications]: Specifies an array of scheduled user notifications that have not yet been delivered.
//   - [NSUserNotificationCenter.SetScheduledNotifications]
//
// # Managing the Delivered Notifications
//
//   - [NSUserNotificationCenter.DeliveredNotifications]: An array of all user notifications delivered to the notification center.
//
// # Getting and Setting the Delegate
//
//   - [NSUserNotificationCenter.Delegate]: Specifies the notification center delegate.
//   - [NSUserNotificationCenter.SetDelegate]
//
// See: https://developer.apple.com/documentation/Foundation/NSUserNotificationCenter
//
// [deliver(_:)]: https://developer.apple.com/documentation/Foundation/NSUserNotificationCenter/deliver(_:)
type NSUserNotificationCenter struct {
	objectivec.Object
}

// NSUserNotificationCenterFromID constructs a [NSUserNotificationCenter] from an objc.ID.
//
// An object that delivers notifications from apps to the user.
func NSUserNotificationCenterFromID(id objc.ID) NSUserNotificationCenter {
	return NSUserNotificationCenter{objectivec.Object{ID: id}}
}

// NOTE: NSUserNotificationCenter adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [NSUserNotificationCenter] class.
//
// # Managing the Scheduled Notification Queue
//
//   - [INSUserNotificationCenter.ScheduledNotifications]: Specifies an array of scheduled user notifications that have not yet been delivered.
//   - [INSUserNotificationCenter.SetScheduledNotifications]
//
// # Managing the Delivered Notifications
//
//   - [INSUserNotificationCenter.DeliveredNotifications]: An array of all user notifications delivered to the notification center.
//
// # Getting and Setting the Delegate
//
//   - [INSUserNotificationCenter.Delegate]: Specifies the notification center delegate.
//   - [INSUserNotificationCenter.SetDelegate]
//
// See: https://developer.apple.com/documentation/Foundation/NSUserNotificationCenter
type INSUserNotificationCenter interface {
	objectivec.IObject

	// Topic: Managing the Scheduled Notification Queue

	// Specifies an array of scheduled user notifications that have not yet been delivered.
	ScheduledNotifications() []NSUserNotification
	SetScheduledNotifications(value []NSUserNotification)

	// Topic: Managing the Delivered Notifications

	// An array of all user notifications delivered to the notification center.
	DeliveredNotifications() []NSUserNotification

	// Topic: Getting and Setting the Delegate

	// Specifies the notification center delegate.
	Delegate() NSUserNotificationCenterDelegate
	SetDelegate(value NSUserNotificationCenterDelegate)
}

// Init initializes the instance.
func (u NSUserNotificationCenter) Init() NSUserNotificationCenter {
	rv := objc.Send[NSUserNotificationCenter](u.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (u NSUserNotificationCenter) Autorelease() NSUserNotificationCenter {
	rv := objc.Send[NSUserNotificationCenter](u.ID, objc.Sel("autorelease"))
	return rv
}

// NewNSUserNotificationCenter creates a new NSUserNotificationCenter instance.
func NewNSUserNotificationCenter() NSUserNotificationCenter {
	class := getNSUserNotificationCenterClass()
	rv := objc.Send[NSUserNotificationCenter](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// Deprecated: Use [NewNSUserNotificationCenter] instead.
//
//go:fix inline
func NewUserNotificationCenter() NSUserNotificationCenter {
	return NewNSUserNotificationCenter()
}

// Specifies an array of scheduled user notifications that have not yet been
// delivered.
//
// # Discussion
//
// Newly scheduled notifications are added to the end of the array. You may
// also bulk-schedule notifications by setting this array. Bulk setting new
// scheduled notifications unschedules existing notifications.
//
// See: https://developer.apple.com/documentation/Foundation/NSUserNotificationCenter/scheduledNotifications
func (u NSUserNotificationCenter) ScheduledNotifications() []NSUserNotification {
	rv := objc.Send[[]objc.ID](u.ID, objc.Sel("scheduledNotifications"))
	return objc.ConvertSlice(rv, func(id objc.ID) NSUserNotification {
		return NSUserNotificationFromID(id)
	})
}
func (u NSUserNotificationCenter) SetScheduledNotifications(value []NSUserNotification) {
	objc.Send[struct{}](u.ID, objc.Sel("setScheduledNotifications:"), objectivec.IObjectSliceToNSArray(value))
}

// An array of all user notifications delivered to the notification center.
//
// # Discussion
//
// The number of notifications the user actually sees in the user interface
// may be less than the size of this array.
//
// Note that these may or may not have been actually presented to the user.
// See the [NSUserNotification.Presented] property in the [NSUserNotification]
// class.
//
// See: https://developer.apple.com/documentation/Foundation/NSUserNotificationCenter/deliveredNotifications
func (u NSUserNotificationCenter) DeliveredNotifications() []NSUserNotification {
	rv := objc.Send[[]objc.ID](u.ID, objc.Sel("deliveredNotifications"))
	return objc.ConvertSlice(rv, func(id objc.ID) NSUserNotification {
		return NSUserNotificationFromID(id)
	})
}

// Specifies the notification center delegate.
//
// # Discussion
//
// The delegate must conform to the [NSUserNotificationCenterDelegate]
// protocol.
//
// See: https://developer.apple.com/documentation/Foundation/NSUserNotificationCenter/delegate
func (u NSUserNotificationCenter) Delegate() NSUserNotificationCenterDelegate {
	rv := objc.Send[objc.ID](u.ID, objc.Sel("delegate"))
	return NSUserNotificationCenterDelegateObjectFromID(rv)
}
func (u NSUserNotificationCenter) SetDelegate(value NSUserNotificationCenterDelegate) {
	objc.Send[struct{}](u.ID, objc.Sel("setDelegate:"), value)
}

// Returns the default user notification center.
//
// # Return Value
//
// The default user notification object.
//
// See: https://developer.apple.com/documentation/Foundation/NSUserNotificationCenter/default
func (_NSUserNotificationCenterClass NSUserNotificationCenterClass) DefaultUserNotificationCenter() NSUserNotificationCenter {
	rv := objc.Send[objc.ID](objc.ID(_NSUserNotificationCenterClass.class), objc.Sel("defaultUserNotificationCenter"))
	return NSUserNotificationCenterFromID(objc.ID(rv))
}
