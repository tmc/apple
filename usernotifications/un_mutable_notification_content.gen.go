// Code generated from Apple documentation for UserNotifications. DO NOT EDIT.

package usernotifications

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [UNMutableNotificationContent] class.
var (
	_UNMutableNotificationContentClass     UNMutableNotificationContentClass
	_UNMutableNotificationContentClassOnce sync.Once
)

func getUNMutableNotificationContentClass() UNMutableNotificationContentClass {
	_UNMutableNotificationContentClassOnce.Do(func() {
		_UNMutableNotificationContentClass = UNMutableNotificationContentClass{class: objc.GetClass("UNMutableNotificationContent")}
	})
	return _UNMutableNotificationContentClass
}

// GetUNMutableNotificationContentClass returns the class object for UNMutableNotificationContent.
func GetUNMutableNotificationContentClass() UNMutableNotificationContentClass {
	return getUNMutableNotificationContentClass()
}

type UNMutableNotificationContentClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (uc UNMutableNotificationContentClass) Class() objc.Class {
	return uc.class
}

// Alloc allocates memory for a new instance of the class.
func (uc UNMutableNotificationContentClass) Alloc() UNMutableNotificationContent {
	rv := objc.Send[UNMutableNotificationContent](objc.ID(uc.class), objc.Sel("alloc"))
	return rv
}

// The editable content for a notification.
//
// # Overview
//
// Create a [UNMutableNotificationContent] object when you want to specify the
// payload for a local notification. Specifically, use this object to specify
// the title and message for an alert, the sound to play, or the value to
// assign to your app’s badge. You might also provide details about how the
// system handles the notification. For example, you can specify a custom
// launch image and a thread identifier for visually grouping related
// notifications.
//
// After creating your content object, assign it to a [UNNotificationRequest]
// object, add a trigger condition, and schedule your notification. The
// trigger condition defines when the system delivers the notification to the
// user. Listing 1 shows the scheduling of a local notification that displays
// an alert and plays a sound after a delay of five seconds. Store the strings
// for the alert’s title and body in the app’s `Localizable.Strings()`
// file.
//
// Listing 1. Creating the content for a local notification
//
// # Localizing the Alert Strings
//
// Localize the strings you display in a notification alert for the current
// user. Although you can use the [NSLocalizedString] macros to load strings
// from your app’s resource files, a better option is to specify your string
// using the [localizedUserNotificationString(forKey:arguments:)] method of
// [NSString]. The [localizedUserNotificationString(forKey:arguments:)] method
// delays the loading of the localized string until the system delivers the
// notification. If the user changes the language setting before the system
// delivers a notification, the system updates the alert text to the user’s
// current language instead of the language in use when the system scheduled
// the notification.
//
// # Providing the primary content
//
//   - [UNMutableNotificationContent.SetTitle]: The localized text that provides the notification’s primary description.
//   - [UNMutableNotificationContent.SetSubtitle]: The localized text that provides the notification’s secondary description.
//   - [UNMutableNotificationContent.SetBody]: The localized text that provides the notification’s main content.
//
// # Providing supplementary content
//
//   - [UNMutableNotificationContent.SetAttachments]: The visual and audio attachments to display alongside the notification’s main content.
//   - [UNMutableNotificationContent.SetUserInfo]: The custom data to associate with the notification.
//
// # Configuring app behavior
//
//   - [UNMutableNotificationContent.SetBadge]: The number that your app’s icon displays.
//   - [UNMutableNotificationContent.SetTargetContentIdentifier]: The value your app uses to determine which scene to display to handle the notification.
//
// # Integrating with the system
//
//   - [UNMutableNotificationContent.SetSound]: The sound that plays when the system delivers the notification.
//   - [UNMutableNotificationContent.SetInterruptionLevel]: The notification’s importance and required delivery timing.
//   - [UNMutableNotificationContent.SetRelevanceScore]: The score the system uses to determine if the notification is the summary’s featured notification.
//   - [UNMutableNotificationContent.SetFilterCriteria]: The criteria the system evaluates to determine if it displays the notification in the current Focus.
//
// # Grouping notifications
//
//   - [UNMutableNotificationContent.SetThreadIdentifier]: The identifier that groups related notifications.
//   - [UNMutableNotificationContent.SetCategoryIdentifier]: The identifier of the notification’s category.
//   - [UNMutableNotificationContent.SetSummaryArgument]: The text the system adds to the notification summary to provide additional context.
//   - [UNMutableNotificationContent.SetSummaryArgumentCount]: The number the system adds to the notification summary when the notification represents multiple items.
//
// See: https://developer.apple.com/documentation/UserNotifications/UNMutableNotificationContent
//
// [NSLocalizedString]: https://developer.apple.com/documentation/Foundation/NSLocalizedString
// [NSString]: https://developer.apple.com/documentation/Foundation/NSString
// [localizedUserNotificationString(forKey:arguments:)]: https://developer.apple.com/documentation/Foundation/NSString/localizedUserNotificationString(forKey:arguments:)
type UNMutableNotificationContent struct {
	UNNotificationContent
}

// UNMutableNotificationContentFromID constructs a [UNMutableNotificationContent] from an objc.ID.
//
// The editable content for a notification.
func UNMutableNotificationContentFromID(id objc.ID) UNMutableNotificationContent {
	return UNMutableNotificationContent{UNNotificationContent: UNNotificationContentFromID(id)}
}

// NOTE: UNMutableNotificationContent adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [UNMutableNotificationContent] class.
//
// # Providing the primary content
//
//   - [IUNMutableNotificationContent.SetTitle]: The localized text that provides the notification’s primary description.
//   - [IUNMutableNotificationContent.SetSubtitle]: The localized text that provides the notification’s secondary description.
//   - [IUNMutableNotificationContent.SetBody]: The localized text that provides the notification’s main content.
//
// # Providing supplementary content
//
//   - [IUNMutableNotificationContent.SetAttachments]: The visual and audio attachments to display alongside the notification’s main content.
//   - [IUNMutableNotificationContent.SetUserInfo]: The custom data to associate with the notification.
//
// # Configuring app behavior
//
//   - [IUNMutableNotificationContent.SetBadge]: The number that your app’s icon displays.
//   - [IUNMutableNotificationContent.SetTargetContentIdentifier]: The value your app uses to determine which scene to display to handle the notification.
//
// # Integrating with the system
//
//   - [IUNMutableNotificationContent.SetSound]: The sound that plays when the system delivers the notification.
//   - [IUNMutableNotificationContent.SetInterruptionLevel]: The notification’s importance and required delivery timing.
//   - [IUNMutableNotificationContent.SetRelevanceScore]: The score the system uses to determine if the notification is the summary’s featured notification.
//   - [IUNMutableNotificationContent.SetFilterCriteria]: The criteria the system evaluates to determine if it displays the notification in the current Focus.
//
// # Grouping notifications
//
//   - [IUNMutableNotificationContent.SetThreadIdentifier]: The identifier that groups related notifications.
//   - [IUNMutableNotificationContent.SetCategoryIdentifier]: The identifier of the notification’s category.
//   - [IUNMutableNotificationContent.SetSummaryArgument]: The text the system adds to the notification summary to provide additional context.
//   - [IUNMutableNotificationContent.SetSummaryArgumentCount]: The number the system adds to the notification summary when the notification represents multiple items.
//
// See: https://developer.apple.com/documentation/UserNotifications/UNMutableNotificationContent
type IUNMutableNotificationContent interface {
	IUNNotificationContent

	// Topic: Providing the primary content

	// The localized text that provides the notification’s primary description.
	SetTitle(value string)
	// The localized text that provides the notification’s secondary description.
	SetSubtitle(value string)
	// The localized text that provides the notification’s main content.
	SetBody(value string)

	// Topic: Providing supplementary content

	// The visual and audio attachments to display alongside the notification’s main content.
	SetAttachments(value []UNNotificationAttachment)
	// The custom data to associate with the notification.
	SetUserInfo(value foundation.INSDictionary)

	// Topic: Configuring app behavior

	// The number that your app’s icon displays.
	SetBadge(value foundation.NSNumber)
	// The value your app uses to determine which scene to display to handle the notification.
	SetTargetContentIdentifier(value string)

	// Topic: Integrating with the system

	// The sound that plays when the system delivers the notification.
	SetSound(value IUNNotificationSound)
	// The notification’s importance and required delivery timing.
	SetInterruptionLevel(value UNNotificationInterruptionLevel)
	// The score the system uses to determine if the notification is the summary’s featured notification.
	SetRelevanceScore(value float64)
	// The criteria the system evaluates to determine if it displays the notification in the current Focus.
	SetFilterCriteria(value string)

	// Topic: Grouping notifications

	// The identifier that groups related notifications.
	SetThreadIdentifier(value string)
	// The identifier of the notification’s category.
	SetCategoryIdentifier(value string)
	// The text the system adds to the notification summary to provide additional context.
	SetSummaryArgument(value string)
	// The number the system adds to the notification summary when the notification represents multiple items.
	SetSummaryArgumentCount(value uint)
}

// Init initializes the instance.
func (u UNMutableNotificationContent) Init() UNMutableNotificationContent {
	rv := objc.Send[UNMutableNotificationContent](u.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (u UNMutableNotificationContent) Autorelease() UNMutableNotificationContent {
	rv := objc.Send[UNMutableNotificationContent](u.ID, objc.Sel("autorelease"))
	return rv
}

// NewUNMutableNotificationContent creates a new UNMutableNotificationContent instance.
func NewUNMutableNotificationContent() UNMutableNotificationContent {
	class := getUNMutableNotificationContentClass()
	rv := objc.Send[UNMutableNotificationContent](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// See: https://developer.apple.com/documentation/UserNotifications/UNNotificationContent/init(coder:)
func NewUNMutableNotificationContentWithCoder(coder foundation.INSCoder) UNMutableNotificationContent {
	instance := getUNMutableNotificationContentClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return UNMutableNotificationContentFromID(rv)
}

// SetTitle sets the title property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/UserNotifications/UNMutableNotificationContent/title
func (u UNMutableNotificationContent) SetTitle(value string) {
	objc.Send[struct{}](u.ID, objc.Sel("setTitle:"), objc.String(value))
}

// SetSubtitle sets the subtitle property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/UserNotifications/UNMutableNotificationContent/subtitle
func (u UNMutableNotificationContent) SetSubtitle(value string) {
	objc.Send[struct{}](u.ID, objc.Sel("setSubtitle:"), objc.String(value))
}

// SetBody sets the body property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/UserNotifications/UNMutableNotificationContent/body
func (u UNMutableNotificationContent) SetBody(value string) {
	objc.Send[struct{}](u.ID, objc.Sel("setBody:"), objc.String(value))
}

// SetAttachments sets the attachments property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/UserNotifications/UNMutableNotificationContent/attachments
func (u UNMutableNotificationContent) SetAttachments(value []UNNotificationAttachment) {
	objc.Send[struct{}](u.ID, objc.Sel("setAttachments:"), objectivec.IObjectSliceToNSArray(value))
}

// SetUserInfo sets the userInfo property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/UserNotifications/UNMutableNotificationContent/userInfo
func (u UNMutableNotificationContent) SetUserInfo(value foundation.INSDictionary) {
	objc.Send[struct{}](u.ID, objc.Sel("setUserInfo:"), value)
}

// SetBadge sets the badge property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/UserNotifications/UNMutableNotificationContent/badge
func (u UNMutableNotificationContent) SetBadge(value foundation.NSNumber) {
	objc.Send[struct{}](u.ID, objc.Sel("setBadge:"), value)
}

// SetTargetContentIdentifier sets the targetContentIdentifier property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/UserNotifications/UNMutableNotificationContent/targetContentIdentifier
func (u UNMutableNotificationContent) SetTargetContentIdentifier(value string) {
	objc.Send[struct{}](u.ID, objc.Sel("setTargetContentIdentifier:"), objc.String(value))
}

// SetSound sets the sound property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/UserNotifications/UNMutableNotificationContent/sound
func (u UNMutableNotificationContent) SetSound(value IUNNotificationSound) {
	objc.Send[struct{}](u.ID, objc.Sel("setSound:"), value)
}

// SetInterruptionLevel sets the interruptionLevel property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/UserNotifications/UNMutableNotificationContent/interruptionLevel
func (u UNMutableNotificationContent) SetInterruptionLevel(value UNNotificationInterruptionLevel) {
	objc.Send[struct{}](u.ID, objc.Sel("setInterruptionLevel:"), value)
}

// SetRelevanceScore sets the relevanceScore property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/UserNotifications/UNMutableNotificationContent/relevanceScore
func (u UNMutableNotificationContent) SetRelevanceScore(value float64) {
	objc.Send[struct{}](u.ID, objc.Sel("setRelevanceScore:"), value)
}

// SetFilterCriteria sets the filterCriteria property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/UserNotifications/UNMutableNotificationContent/filterCriteria
func (u UNMutableNotificationContent) SetFilterCriteria(value string) {
	objc.Send[struct{}](u.ID, objc.Sel("setFilterCriteria:"), objc.String(value))
}

// SetThreadIdentifier sets the threadIdentifier property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/UserNotifications/UNMutableNotificationContent/threadIdentifier
func (u UNMutableNotificationContent) SetThreadIdentifier(value string) {
	objc.Send[struct{}](u.ID, objc.Sel("setThreadIdentifier:"), objc.String(value))
}

// SetCategoryIdentifier sets the categoryIdentifier property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/UserNotifications/UNMutableNotificationContent/categoryIdentifier
func (u UNMutableNotificationContent) SetCategoryIdentifier(value string) {
	objc.Send[struct{}](u.ID, objc.Sel("setCategoryIdentifier:"), objc.String(value))
}

// SetSummaryArgument sets the summaryArgument property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/UserNotifications/UNMutableNotificationContent/summaryArgument
func (u UNMutableNotificationContent) SetSummaryArgument(value string) {
	objc.Send[struct{}](u.ID, objc.Sel("setSummaryArgument:"), objc.String(value))
}

// SetSummaryArgumentCount sets the summaryArgumentCount property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/UserNotifications/UNMutableNotificationContent/summaryArgumentCount
func (u UNMutableNotificationContent) SetSummaryArgumentCount(value uint) {
	objc.Send[struct{}](u.ID, objc.Sel("setSummaryArgumentCount:"), value)
}
