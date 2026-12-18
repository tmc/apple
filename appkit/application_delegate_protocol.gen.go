// Code generated from Apple documentation for AppKit. DO NOT EDIT.

package appkit

import (
	"fmt"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

var _ = fmt.Sprintf

// A set of methods that manage your app’s life cycle and its interaction with common system services.
//
// See: https://developer.apple.com/documentation/AppKit/NSApplicationDelegate
type NSApplicationDelegate interface {
	objectivec.IObject
}

// NSApplicationDelegateObject wraps an existing Objective-C object that conforms to the NSApplicationDelegate protocol.
type NSApplicationDelegateObject struct {
	objectivec.Object
}

func (o NSApplicationDelegateObject) BaseObject() objectivec.Object {
	return o.Object
}

// NSApplicationDelegateObjectFromID constructs a [NSApplicationDelegateObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func NSApplicationDelegateObjectFromID(id objc.ID) NSApplicationDelegateObject {
	return NSApplicationDelegateObject{
		Object: objectivec.ObjectFromID(id),
	}
}

// Tells the delegate that the app’s initialization is about to complete.
//
// notification: A notification named [willFinishLaunchingNotification]. Calling the
// [object] method of this notification returns the [NSApplication] object
// itself.
//
// See: https://developer.apple.com/documentation/AppKit/NSApplicationDelegate/applicationWillFinishLaunching(_:)
//
// [object]: https://developer.apple.com/documentation/Foundation/NSNotification/object
// [willFinishLaunchingNotification]: https://developer.apple.com/documentation/AppKit/NSApplication/willFinishLaunchingNotification
func (o NSApplicationDelegateObject) ApplicationWillFinishLaunching(notification foundation.NSNotification) {
	objc.Send[struct{}](o.ID, objc.Sel("applicationWillFinishLaunching:"), notification)
}

// Tells the delegate that the app’s initialization is complete but it
// hasn’t received its first event.
//
// notification: A notification named [didFinishLaunchingNotification]. Calling the [object]
// method of this notification returns the [NSApplication] object itself.
//
// # Discussion
//
// Delegates can implement this method to perform further initialization. This
// method is called after the application’s main run loop has been started
// but before it has processed any events. If the application was launched by
// the user opening a file, the delegate’s [ApplicationOpenFile] method is
// called before this method. If you want to perform initialization before any
// files are opened, implement the [ApplicationWillFinishLaunching] method in
// your delegate, which is called before [ApplicationOpenFile].)
//
// See: https://developer.apple.com/documentation/AppKit/NSApplicationDelegate/applicationDidFinishLaunching(_:)
//
// [didFinishLaunchingNotification]: https://developer.apple.com/documentation/AppKit/NSApplication/didFinishLaunchingNotification
// [object]: https://developer.apple.com/documentation/Foundation/NSNotification/object
func (o NSApplicationDelegateObject) ApplicationDidFinishLaunching(notification foundation.NSNotification) {
	objc.Send[struct{}](o.ID, objc.Sel("applicationDidFinishLaunching:"), notification)
}

// Tells the delegate that the app is about to become active.
//
// notification: A notification named [willBecomeActiveNotification]. Calling the [object]
// method of this notification returns the [NSApplication] object itself.
//
// See: https://developer.apple.com/documentation/AppKit/NSApplicationDelegate/applicationWillBecomeActive(_:)
//
// [object]: https://developer.apple.com/documentation/Foundation/NSNotification/object
// [willBecomeActiveNotification]: https://developer.apple.com/documentation/AppKit/NSApplication/willBecomeActiveNotification
func (o NSApplicationDelegateObject) ApplicationWillBecomeActive(notification foundation.NSNotification) {
	objc.Send[struct{}](o.ID, objc.Sel("applicationWillBecomeActive:"), notification)
}

// Tells the delegate that the app is now active.
//
// notification: A notification named [didBecomeActiveNotification]. Calling the [object]
// method of this notification returns the [NSApplication] object itself.
//
// See: https://developer.apple.com/documentation/AppKit/NSApplicationDelegate/applicationDidBecomeActive(_:)
//
// [didBecomeActiveNotification]: https://developer.apple.com/documentation/AppKit/NSApplication/didBecomeActiveNotification
// [object]: https://developer.apple.com/documentation/Foundation/NSNotification/object
func (o NSApplicationDelegateObject) ApplicationDidBecomeActive(notification foundation.NSNotification) {
	objc.Send[struct{}](o.ID, objc.Sel("applicationDidBecomeActive:"), notification)
}

// Tells the delegate that the app is about to become inactive and will lose
// focus.
//
// notification: A notification named [willResignActiveNotification]. Calling the [object]
// method of this notification returns the [NSApplication] object itself.
//
// See: https://developer.apple.com/documentation/AppKit/NSApplicationDelegate/applicationWillResignActive(_:)
//
// [object]: https://developer.apple.com/documentation/Foundation/NSNotification/object
// [willResignActiveNotification]: https://developer.apple.com/documentation/AppKit/NSApplication/willResignActiveNotification
func (o NSApplicationDelegateObject) ApplicationWillResignActive(notification foundation.NSNotification) {
	objc.Send[struct{}](o.ID, objc.Sel("applicationWillResignActive:"), notification)
}

// Tells the delegate that the app is no longer active and doesn’t have
// focus.
//
// notification: A notification named [didResignActiveNotification]. Calling the [object]
// method of this notification returns the [NSApplication] object itself.
//
// See: https://developer.apple.com/documentation/AppKit/NSApplicationDelegate/applicationDidResignActive(_:)
//
// [didResignActiveNotification]: https://developer.apple.com/documentation/AppKit/NSApplication/didResignActiveNotification
// [object]: https://developer.apple.com/documentation/Foundation/NSNotification/object
func (o NSApplicationDelegateObject) ApplicationDidResignActive(notification foundation.NSNotification) {
	objc.Send[struct{}](o.ID, objc.Sel("applicationDidResignActive:"), notification)
}

// Returns a value that indicates if the app should terminate.
//
// sender: The application object that is about to be terminated.
//
// # Return Value
//
// One of the values defined in [NSApplication.TerminateReply] constants
// indicating whether the application should terminate. For compatibility
// reasons, a return value of false is equivalent to [NSTerminateCancel], and
// a return value of true is equivalent to [NSTerminateNow].
//
// # Discussion
//
// This method is called after the application’s Quit menu item has been
// selected, or after the [NSApplication.Terminate] method has been called.
// Generally, you should return [NSTerminateNow] to allow the termination to
// complete, but you can cancel the termination process or delay it somewhat
// as needed. For example, you might delay termination to finish processing
// some critical data but then terminate the application as soon as you are
// done by calling the [NSApplication.ReplyToApplicationShouldTerminate]
// method.
//
// See: https://developer.apple.com/documentation/AppKit/NSApplicationDelegate/applicationShouldTerminate(_:)
//
// [NSApplication.TerminateReply]: https://developer.apple.com/documentation/AppKit/NSApplication/TerminateReply
func (o NSApplicationDelegateObject) ApplicationShouldTerminate(sender INSApplication) NSApplicationTerminateReply {
	rv := objc.Send[NSApplicationTerminateReply](o.ID, objc.Sel("applicationShouldTerminate:"), sender)
	return rv
}

// Returns a Boolean value that indicates if the app terminates once the last
// window closes.
//
// sender: The application object whose last window was closed.
//
// # Return Value
//
// false if the application should not be terminated when its last window is
// closed; otherwise, true to terminate the application.
//
// # Discussion
//
// The application sends this message to your delegate when the
// application’s last window is closed. It sends this message regardless of
// whether there are still panels open. (A panel in this case is defined as
// being an instance of [NSPanel] or one of its subclasses.)
//
// If your implementation returns false, control returns to the main event
// loop and the application is not terminated. If you return true, your
// delegate’s [ApplicationShouldTerminate] method is subsequently invoked to
// confirm that the application should be terminated.
//
// See: https://developer.apple.com/documentation/AppKit/NSApplicationDelegate/applicationShouldTerminateAfterLastWindowClosed(_:)
func (o NSApplicationDelegateObject) ApplicationShouldTerminateAfterLastWindowClosed(sender INSApplication) bool {
	rv := objc.Send[bool](o.ID, objc.Sel("applicationShouldTerminateAfterLastWindowClosed:"), sender)
	return rv
}

// Tells the delegate that the app is about to terminate.
//
// notification: A notification named [willTerminateNotification]. Calling the [object]
// method of this notification returns the [NSApplication] object itself.
//
// # Discussion
//
// Your delegate can use this method to perform any final cleanup before the
// app terminates. The app will terminate after this method returns.
//
// See: https://developer.apple.com/documentation/AppKit/NSApplicationDelegate/applicationWillTerminate(_:)
//
// [object]: https://developer.apple.com/documentation/Foundation/NSNotification/object
// [willTerminateNotification]: https://developer.apple.com/documentation/AppKit/NSApplication/willTerminateNotification
func (o NSApplicationDelegateObject) ApplicationWillTerminate(notification foundation.NSNotification) {
	objc.Send[struct{}](o.ID, objc.Sel("applicationWillTerminate:"), notification)
}

// Tells the delegate that the app is about to be hidden.
//
// notification: A notification named [willHideNotification]. Calling the [object] method of
// this notification returns the [NSApplication] object itself.
//
// See: https://developer.apple.com/documentation/AppKit/NSApplicationDelegate/applicationWillHide(_:)
//
// [object]: https://developer.apple.com/documentation/Foundation/NSNotification/object
// [willHideNotification]: https://developer.apple.com/documentation/AppKit/NSApplication/willHideNotification
func (o NSApplicationDelegateObject) ApplicationWillHide(notification foundation.NSNotification) {
	objc.Send[struct{}](o.ID, objc.Sel("applicationWillHide:"), notification)
}

// Tells the delegate that the app is now hidden.
//
// notification: A notification named [didHideNotification]. Calling the [object] method of
// this notification returns the [NSApplication] object itself.
//
// See: https://developer.apple.com/documentation/AppKit/NSApplicationDelegate/applicationDidHide(_:)
//
// [didHideNotification]: https://developer.apple.com/documentation/AppKit/NSApplication/didHideNotification
// [object]: https://developer.apple.com/documentation/Foundation/NSNotification/object
func (o NSApplicationDelegateObject) ApplicationDidHide(notification foundation.NSNotification) {
	objc.Send[struct{}](o.ID, objc.Sel("applicationDidHide:"), notification)
}

// Tells the delegate that the app is about to become visible.
//
// notification: A notification named [willUnhideNotification]. Calling the [object] method
// of this notification returns the [NSApplication] object itself.
//
// See: https://developer.apple.com/documentation/AppKit/NSApplicationDelegate/applicationWillUnhide(_:)
//
// [object]: https://developer.apple.com/documentation/Foundation/NSNotification/object
// [willUnhideNotification]: https://developer.apple.com/documentation/AppKit/NSApplication/willUnhideNotification
func (o NSApplicationDelegateObject) ApplicationWillUnhide(notification foundation.NSNotification) {
	objc.Send[struct{}](o.ID, objc.Sel("applicationWillUnhide:"), notification)
}

// Tells the delegate that the app is now visible.
//
// notification: A notification named [didUnhideNotification]. Calling the [object] method
// of this notification returns the [NSApplication] object itself.
//
// See: https://developer.apple.com/documentation/AppKit/NSApplicationDelegate/applicationDidUnhide(_:)
//
// [didUnhideNotification]: https://developer.apple.com/documentation/AppKit/NSApplication/didUnhideNotification
// [object]: https://developer.apple.com/documentation/Foundation/NSNotification/object
func (o NSApplicationDelegateObject) ApplicationDidUnhide(notification foundation.NSNotification) {
	objc.Send[struct{}](o.ID, objc.Sel("applicationDidUnhide:"), notification)
}

// Tells the delegate that the app is about to update its windows.
//
// notification: A notification named [willUpdateNotification]. Calling the [object] method
// of this notification returns the [NSApplication] object itself.
//
// See: https://developer.apple.com/documentation/AppKit/NSApplicationDelegate/applicationWillUpdate(_:)
//
// [object]: https://developer.apple.com/documentation/Foundation/NSNotification/object
// [willUpdateNotification]: https://developer.apple.com/documentation/AppKit/NSApplication/willUpdateNotification
func (o NSApplicationDelegateObject) ApplicationWillUpdate(notification foundation.NSNotification) {
	objc.Send[struct{}](o.ID, objc.Sel("applicationWillUpdate:"), notification)
}

// Tells the delegate that the app’s windows did update.
//
// notification: A notification named [didUpdateNotification]. Calling the [object] method
// of this notification returns the [NSApplication] object itself.
//
// See: https://developer.apple.com/documentation/AppKit/NSApplicationDelegate/applicationDidUpdate(_:)
//
// [didUpdateNotification]: https://developer.apple.com/documentation/AppKit/NSApplication/didUpdateNotification
// [object]: https://developer.apple.com/documentation/Foundation/NSNotification/object
func (o NSApplicationDelegateObject) ApplicationDidUpdate(notification foundation.NSNotification) {
	objc.Send[struct{}](o.ID, objc.Sel("applicationDidUpdate:"), notification)
}

// Returns a Boolean value that indicates if the app responds to reopen
// AppleEvents.
//
// sender: The application object.
//
// hasVisibleWindows: Indicates whether the [NSApplication] object found any visible windows in
// your application. You can use this value as an indication of whether the
// application would do anything if you return true.
//
// # Return Value
//
// true if you want the application to perform its normal tasks or false if
// you want the application to do nothing.
//
// # Discussion
//
// These events are sent whenever the Finder reactivates an already running
// application because someone double-clicked it again or used the dock to
// activate it.
//
// By default the Application Kit will handle this event by checking whether
// there are any visible [NSWindow] (not [NSPanel]) objects, and, if there are
// none, it goes through the standard untitled document creation (the same as
// it does if `theApplication` is launched without any document to open). For
// most document-based applications, an untitled document will be created.
//
// The application delegate will also get a chance to respond to the normal
// untitled document delegate methods. If you implement this method in your
// application delegate, it will be called before any of the default behavior
// happens. If you return true, then [NSApplication] will proceed as normal.
// If you return false, then [NSApplication] will do nothing. So, you can
// either implement this method with a version that does nothing, and return
// false if you do not want anything to happen at all (not recommended), or
// you can implement this method, handle the event yourself in some custom
// way, and return false.
//
// Miniaturized windows, windows in the Dock, are considered visible by this
// method, and cause `flag` to return true, despite the fact that miniaturized
// windows return false when sent an [NSWindow.Visible] message.
//
// See: https://developer.apple.com/documentation/AppKit/NSApplicationDelegate/applicationShouldHandleReopen(_:hasVisibleWindows:)
func (o NSApplicationDelegateObject) ApplicationShouldHandleReopenHasVisibleWindows(sender INSApplication, hasVisibleWindows bool) bool {
	rv := objc.Send[bool](o.ID, objc.Sel("applicationShouldHandleReopen:hasVisibleWindows:"), sender, hasVisibleWindows)
	return rv
}

// Returns the app’s dock menu.
//
// sender: The application object associated with the delegate.
//
// # Return Value
//
// The menu to display in the dock.
//
// # Discussion
//
// You can also connect a menu in Interface Builder to the `dockMenu` outlet.
// A third way for your application to specify a dock menu is to provide an
// [NSMenu] in a nib.
//
// If this method returns a menu, this menu takes precedence over the
// `dockMenu` in the nib.
//
// The target and action for each menu item are passed to the dock. On
// selection of the menu item the dock messages your application, which should
// invoke `[NSApp selector target nil]`.
//
// To specify an [NSMenu] in a nib, you add the nib name to the
// `info.Plist()`, using the key [AppleDockMenu]. The nib name is specified
// without an extension. You then create a connection from the file’s owner
// object (which by default is [NSApplication]) to the menu. Connect the menu
// to the `dockMenu` outlet of [NSApplication]. The menu is in its own nib
// file so it can be loaded lazily when the `dockMenu` is requested, rather
// than at launch time.
//
// See: https://developer.apple.com/documentation/AppKit/NSApplicationDelegate/applicationDockMenu(_:)
func (o NSApplicationDelegateObject) ApplicationDockMenu(sender INSApplication) INSMenu {
	rv := objc.Send[objc.ID](o.ID, objc.Sel("applicationDockMenu:"), sender)
	return NSMenuFromID(rv)
}

// Returns a Boolean value that tells the system whether to remap menu
// shortcuts to support localized keyboards.
//
// application: The app object associated with the delegate.
//
// # Return Value
//
// true to enable automatic shortcut localization for all app-specific menus,
// or false to handle shortcut localization yourself.
//
// # Discussion
//
// A keyboard shortcut you specify in one language might be difficult or
// impossible to reproduce on a keyboard with a different character set or
// layout. Localized keyboards sometimes rearrange punctuation marks or
// replace them altogether to make room for a language’s required
// characters. The new locations of those keys might make it difficult to use
// your current shortcuts. To ensure your shortcuts are always usable, the
// system can automatically remap shortcuts, as needed, to accommodate the
// connected keyboard.
//
// If you don’t implement this method, or if you implement it and return
// true, the system automatically remaps all app-specific menu shortcuts that
// are unreachable on the current keyboard. The system doesn’t remap
// shortcuts when the input keys have identical positions on both keyboards,
// or when a shortcut is still easily reachable on the current keyboard. The
// remapping is transparent to your app.
//
// If you already localize your app’s shortcuts for different languages, or
// if you allow someone to customize your app’s shortcuts, you can return
// false to disable the automatic remapping behavior. When you return false,
// the system doesn’t change your app’s shortcuts. Instead, you are
// responsible to make any required changes to support localized keyboards.
//
// During the final activation of your app at launch time, the app object’s
// [NSApplication.FinishLaunching] method calls this method once to record
// your app’s response.
//
// See: https://developer.apple.com/documentation/AppKit/NSApplicationDelegate/applicationShouldAutomaticallyLocalizeKeyEquivalents(_:)
func (o NSApplicationDelegateObject) ApplicationShouldAutomaticallyLocalizeKeyEquivalents(application INSApplication) bool {
	rv := objc.Send[bool](o.ID, objc.Sel("applicationShouldAutomaticallyLocalizeKeyEquivalents:"), application)
	return rv
}

// Returns an error for the app to display to the user.
//
// application: The application object associated with the delegate.
//
// error: The error object that is used to construct the error message. Your
// implementation of this method can return a new [NSError] object or the same
// one in this parameter.
//
// # Return Value
//
// The error object to display.
//
// # Discussion
//
// You can implement this delegate method to customize the presentation of any
// error presented by your application, as long as no code in your application
// overrides either of the [NSResponder] methods “ or “ in a way that
// prevents errors from being passed down the responder chain to the
// application object.
//
// Your implementation of this delegate method can examine `error` and, if its
// localized description or recovery information is unhelpfully generic,
// return an error object with specific localized text that is more suitable
// for presentation in alert sheets and dialogs. If you do this, always use
// the domain and error code of the [NSError] object to distinguish between
// errors whose presentation you want to customize and those you do not.
// Don’t make decisions based on the localized description, recovery
// suggestion, or recovery options because parsing localized text is
// problematic. If you decide not to customize the error presentation, just
// return the passed-in error object.
//
// See: https://developer.apple.com/documentation/AppKit/NSApplicationDelegate/application(_:willPresentError:)
func (o NSApplicationDelegateObject) ApplicationWillPresentError(application INSApplication, error_ foundation.NSError) foundation.NSError {
	rv := objc.Send[objc.ID](o.ID, objc.Sel("application:willPresentError:"), application, error_)
	return foundation.NSErrorFromID(rv)
}

// Tells the delegate about changes to the configuration of any attached
// displays.
//
// notification: A notification named [didChangeScreenParametersNotification]. Calling the
// [object] method of this notification returns the [NSApplication] object
// itself.
//
// See: https://developer.apple.com/documentation/AppKit/NSApplicationDelegate/applicationDidChangeScreenParameters(_:)
//
// [didChangeScreenParametersNotification]: https://developer.apple.com/documentation/AppKit/NSApplication/didChangeScreenParametersNotification
// [object]: https://developer.apple.com/documentation/Foundation/NSNotification/object
func (o NSApplicationDelegateObject) ApplicationDidChangeScreenParameters(notification foundation.NSNotification) {
	objc.Send[struct{}](o.ID, objc.Sel("applicationDidChangeScreenParameters:"), notification)
}

// Returns a Boolean value that indicates if the app can continue the
// specified activity.
//
// application: The app continuing the user activity.
//
// userActivityType: The type of activity to be continued.
//
// # Return Value
//
// true if you notify the user that your app is about to continue the activity
// or false if you want AppKit to notify the user.
//
// # Discussion
//
// Use this method to provide immediate feedback to the user that an activity
// is about to continue on this device. The app calls this method as soon as
// the user confirms that an activity should be continued but possibly before
// the data associated with that activity is available.
//
// This method is called on the main thread as soon as the user indicates they
// want to continue an activity in your app. The [NSUserActivity] object may
// not be available instantly, so use this as an opportunity to show the user
// that an activity will be continued shortly and return true. If you leave
// this method unimplemented or return false, AppKit displays a default
// indication.
//
// For each invocation of this method, the app delegate is guaranteed to get
// exactly one invocation of
// [ApplicationContinueUserActivityRestorationHandler] on success, or
// [ApplicationDidFailToContinueUserActivityWithTypeError] if an error was
// encountered.
//
// See: https://developer.apple.com/documentation/AppKit/NSApplicationDelegate/application(_:willContinueUserActivityWithType:)
func (o NSApplicationDelegateObject) ApplicationWillContinueUserActivityWithType(application INSApplication, userActivityType string) bool {
	rv := objc.Send[bool](o.ID, objc.Sel("application:willContinueUserActivityWithType:"), application, objc.String(userActivityType))
	return rv
}

// Returns a Boolean value that indicates if the app successfully recreates
// the specified activity.
//
// application: The app continuing the user activity.
//
// userActivity: The activity object containing the data associated with the task the user
// was performing. Use the data in this object to recreate what the user was
// doing.
//
// restorationHandler: A block to execute if your app creates or fetches objects to perform the
// task. Calling this block is optional and is only needed when specific
// objects are capable of continuing the activity. You can copy this block and
// call it at a later time. When calling a saved copy of the block, you must
// call it from the app’s main thread. This block has no return value and
// takes the following parameter:
//
// `restorableObjects`: An array of [NSResponder] or [NSDocument] objects that
// you created or fetched in order to perform the operation. The system calls
// the [RestoreUserActivityState] method of each object in the array to
// perform the operation.
//
// # Return Value
//
// true if this method handled continuing the activity; false to have AppKit
// attempt to continue the activity.
//
// # Discussion
//
// The app calls this method when it receives the data associated with the
// user activity. Use the data stored in the [NSUserActivity] object to
// re-create the user’s activity. This method is your opportunity to update
// your app so that it can perform the associated task.
//
// If this user activity object was created automatically by having
// [NSUbiquitousDocumentUserActivityType] in a [CFBundleDocumentTypes] entry,
// AppKit can automatically restore the [NSUserActivity] in macOS if this
// method returns false, or if it is unimplemented. It does this by creating a
// document of the appropriate type using the URL stored in the [userInfo]
// dictionary under the [NSUserActivityDocumentURLKey]. The system calls the
// [NSDocument] method [RestoreUserActivityState] on the document.
//
// See: https://developer.apple.com/documentation/AppKit/NSApplicationDelegate/application(_:continue:restorationHandler:)
//
// [NSUserActivity]: https://developer.apple.com/documentation/Foundation/NSUserActivity
// [userInfo]: https://developer.apple.com/documentation/Foundation/NSUserActivity/userInfo
func (o NSApplicationDelegateObject) ApplicationContinueUserActivityRestorationHandler(application INSApplication, userActivity foundation.NSUserActivity, restorationHandler VoidHandler) bool {
	_block2, _cleanup2 := NewVoidBlock(restorationHandler)
	defer _cleanup2()
	rv := objc.Send[bool](o.ID, objc.Sel("application:continueUserActivity:restorationHandler:"), application, userActivity, _block2)
	return rv
}

// Tells the delegate that the app couldn’t continue the specified activity.
//
// application: The app that attempted to continue the activity.
//
// userActivityType: The activity type that was attempted.
//
// error: An error object indicating the reason for the failure.
//
// # Discussion
//
// Use this method to let the user know that the specified activity could not
// be continued. If you do not implement this method, AppKit displays an error
// to the user with an appropriate message about the reason for the failure.
//
// See: https://developer.apple.com/documentation/AppKit/NSApplicationDelegate/application(_:didFailToContinueUserActivityWithType:error:)
func (o NSApplicationDelegateObject) ApplicationDidFailToContinueUserActivityWithTypeError(application INSApplication, userActivityType string, error_ foundation.NSError) {
	objc.Send[struct{}](o.ID, objc.Sel("application:didFailToContinueUserActivityWithType:error:"), application, objc.String(userActivityType), error_)
}

// Tells the delegate that there are changes to the specified activity.
//
// application: The shared app object.
//
// userActivity: The user activity object that was updated.
//
// # Discussion
//
// This method is called when any user activity managed by AppKit has been
// updated. Use this as a last chance to add additional data to the user
// activity object.
//
// See: https://developer.apple.com/documentation/AppKit/NSApplicationDelegate/application(_:didUpdate:)
func (o NSApplicationDelegateObject) ApplicationDidUpdateUserActivity(application INSApplication, userActivity foundation.NSUserActivity) {
	objc.Send[struct{}](o.ID, objc.Sel("application:didUpdateUserActivity:"), application, userActivity)
}

// Tells the delegate that the app registered for Apple Push Services.
//
// application: The application that initiated the remote-notification registration
// process.
//
// deviceToken: A token that identifies the device to Apple Push Notification Service
// (APNS). The token is an opaque data type because that is the form that the
// provider needs to submit to the APNS servers when it sends a notification
// to a device. The APNS servers require a binary format for performance
// reasons.
//
// The size of a device token is 32 bytes.
//
// # Discussion
//
// The delegate receives this message after the
// [NSApplication.RegisterForRemoteNotificationTypes]method of [NSApplication]
// is invoked and there is no error in the registration process. After
// receiving the device token, the application should connect with its
// provider and give the token to it. APNS only pushes notifications to the
// application’s computer that are accompanied with this token.
//
// For more information about how to implement push notifications in your
// application, see [Local and Remote Notification Programming Guide].
//
// See: https://developer.apple.com/documentation/AppKit/NSApplicationDelegate/application(_:didRegisterForRemoteNotificationsWithDeviceToken:)
//
// [Local and Remote Notification Programming Guide]: https://developer.apple.com/library/archive/documentation/NetworkingInternet/Conceptual/RemoteNotificationsPG/index.html#//apple_ref/doc/uid/TP40008194
func (o NSApplicationDelegateObject) ApplicationDidRegisterForRemoteNotificationsWithDeviceToken(application INSApplication, deviceToken foundation.NSData) {
	objc.Send[struct{}](o.ID, objc.Sel("application:didRegisterForRemoteNotificationsWithDeviceToken:"), application, deviceToken)
}

// Tells the delegate that the app was unable to register for Apple Push
// Services.
//
// application: The application that initiated the remote-notification registration
// process.
//
// error: An NSError object that encapsulates information why registration did not
// succeed. The application can display this information to the user.
//
// # Discussion
//
// The delegate receives this message after the
// [NSApplication.RegisterForRemoteNotificationTypes] method of
// [NSApplication] is invoked and there is an error in the registration
// process.
//
// For more information about how to implement push notifications in your
// application, see [Local and Remote Notification Programming Guide].
//
// See: https://developer.apple.com/documentation/AppKit/NSApplicationDelegate/application(_:didFailToRegisterForRemoteNotificationsWithError:)
//
// [Local and Remote Notification Programming Guide]: https://developer.apple.com/library/archive/documentation/NetworkingInternet/Conceptual/RemoteNotificationsPG/index.html#//apple_ref/doc/uid/TP40008194
func (o NSApplicationDelegateObject) ApplicationDidFailToRegisterForRemoteNotificationsWithError(application INSApplication, error_ foundation.NSError) {
	objc.Send[struct{}](o.ID, objc.Sel("application:didFailToRegisterForRemoteNotificationsWithError:"), application, error_)
}

// Tells the delegate when the app receives a remote notification.
//
// application: The application that received the remote notification.
//
// userInfo: A dictionary that contains information related to the remote notification,
// specifically a badge number for the application icon, a notification
// identifier, and possibly custom data. The provider originates it as a
// JSON-defined dictionary that AppKit converts to an [NSDictionary] object;
// the dictionary may contain only property-list objects plus [NSNull].
//
// # Discussion
//
// The delegate receives this message when the application is running and a
// remote notification arrives for it. In response, the application typically
// connects with its provider and downloads the data waiting for it. It may
// also process the notification in any other way it deems useful.
//
// The `userInfo` dictionary contains another dictionary that you can obtain
// using the `aps` key. You can access the contents of the `aps` dictionary
// using the following keys:
//
// - `badge`—A number indicating the quantity of data items to obtain from
// the provider. This number is to be displayed on the application icon. The
// absence of a `badge` property indicates that any number currently badging
// the icon should be removed.
//
// Icon badging is the only notification type supported for non-running
// applications.
//
// - `alert`—The value may either be a string for the alert message or a
// dictionary with two keys: `body` and `show-view`. The value of the former
// is the alert message and the latter is a Boolean (`false` or `true`). You
// may ignore the second key. - `sound`—The name of a sound file in the
// application bundle to play as an alert sound. If “default” is
// specified, the default sound should be played.
//
// The `userInfo` dictionary may also have custom data defined by the provider
// according to the JSON schema. The properties for custom data should be
// specified at the same level as the `aps` dictionary. However,
// custom-defined properties should not be used for mass data transport
// because there is a strict size limit per notification (256 bytes) and
// delivery is not guaranteed.
//
// If you implement [ApplicationDidFinishLaunching] and a push notification
// for the application has recently arrived, this method is not invoked for
// that push notification. In this case, you can access the JSON data in the
// [userInfo] dictionary of the passed-in [NSNotification] object.
//
// For more information about how to implement push notifications in your
// application, see [Local and Remote Notification Programming Guide].
//
// See: https://developer.apple.com/documentation/AppKit/NSApplicationDelegate/application(_:didReceiveRemoteNotification:)
//
// [NSDictionary]: https://developer.apple.com/documentation/Foundation/NSDictionary
// [NSNull]: https://developer.apple.com/documentation/Foundation/NSNull
// [Local and Remote Notification Programming Guide]: https://developer.apple.com/library/archive/documentation/NetworkingInternet/Conceptual/RemoteNotificationsPG/index.html#//apple_ref/doc/uid/TP40008194
// [NSNotification]: https://developer.apple.com/documentation/Foundation/NSNotification
// [userInfo]: https://developer.apple.com/documentation/Foundation/NSNotification/userInfo
func (o NSApplicationDelegateObject) ApplicationDidReceiveRemoteNotification(application INSApplication, userInfo foundation.INSDictionary) {
	objc.Send[struct{}](o.ID, objc.Sel("application:didReceiveRemoteNotification:"), application, userInfo)
}

// Tells the delegate when the user accepts a CloudKit sharing invitation.
//
// application: The shared app object.
//
// metadata: The metadata associated with the invitation. Use the URL of the
// metadata’s [CKShare] object and the [containerIdentifier] property to
// schedule a [CKAcceptSharesOperation] object.
//
// # Discussion
//
// Use the provided metadata to begin sharing the specified content with the
// current user. For more information, see [CloudKit].
//
// See: https://developer.apple.com/documentation/AppKit/NSApplicationDelegate/application(_:userDidAcceptCloudKitShareWith:)
//
// [CKAcceptSharesOperation]: https://developer.apple.com/documentation/CloudKit/CKAcceptSharesOperation
// [CKShare]: https://developer.apple.com/documentation/CloudKit/CKShare
// [containerIdentifier]: https://developer.apple.com/documentation/CloudKit/CKShare/Metadata/containerIdentifier
// [CloudKit]: https://developer.apple.com/documentation/CloudKit
func (o NSApplicationDelegateObject) ApplicationUserDidAcceptCloudKitShareWithMetadata(application INSApplication, metadata objectivec.IObject) {
	objc.Send[struct{}](o.ID, objc.Sel("application:userDidAcceptCloudKitShareWithMetadata:"), application, metadata)
}

// Returns an intent handler that’s capable of handling the specified
// intent.
//
// application: The shared app object.
//
// intent: The intent object that represents the request coming from the system.
//
// # Return Value
//
// An instance of a type capable of handling the specified intent, or `nil` if
// your app doesn’t handle the intent. Return an instance of a type that
// conforms to the protocol for handling intents of the same type as the
// provided `intent`.
//
// # Discussion
//
// Siri invokes this method on the main queue when it wants to process one of
// your app’s supported intents. To indicate the intents that your app
// supports, populate the [INIntentsSupported] array in your app target’s
// `Info.Plist()` file.
//
// In your delegate’s implementation of this method, check the `intent`
// parameter’s type and return a custom object that adopts the corresponding
// handling protocol. For example, if `intent` is an instance of
// [INPlayMediaIntent], return an object that adopts
// [INPlayMediaIntentHandling]. Only use the provided intent to determine
// which handler to return; don’t use it to initialize the handler and
// don’t store a reference to it. SiriKit updates the intent throughout the
// request to incorporate information the user provides. For more information,
// see [Dispatching intents to handlers].
//
// For information about handling intents, see [Resolving and Handling
// Intents].
//
// See: https://developer.apple.com/documentation/AppKit/NSApplicationDelegate/application(_:handlerFor:)
//
// [Dispatching intents to handlers]: https://developer.apple.com/documentation/SiriKit/dispatching-intents-to-handlers
// [INIntentsSupported]: https://developer.apple.com/documentation/BundleResources/Information-Property-List/INIntentsSupported
// [INPlayMediaIntentHandling]: https://developer.apple.com/documentation/Intents/INPlayMediaIntentHandling
// [INPlayMediaIntent]: https://developer.apple.com/documentation/Intents/INPlayMediaIntent
// [Resolving and Handling Intents]: https://developer.apple.com/documentation/SiriKit/resolving-and-handling-intents
func (o NSApplicationDelegateObject) ApplicationHandlerForIntent(application INSApplication, intent objectivec.IObject) objectivec.IObject {
	rv := objc.Send[objc.ID](o.ID, objc.Sel("application:handlerForIntent:"), application, intent)
	return objectivec.Object{ID: rv}
}

// Tells the delegate to open the resource at the specified URL.
//
// application: Your singleton app object.
//
// urls: An array of URLs to open. The list does not include URLs for which your app
// has a defined document type.
//
// # Discussion
//
// AppKit calls this method when your app is asked to open one or more
// URL-based resources. You must declare the URL types that your app supports
// in your `Info.Plist()` file using the [CFBundleURLTypes] key. The list can
// also include URLs for documents for which your app does not have an
// associated [NSDocument] class. You configure document types using Xcode, or
// by adding the [CFBundleDocumentTypes] key to your `Info.Plist()` file.
//
// If your delegate implements this method, AppKit does not call the
// [ApplicationOpenFile] or [ApplicationOpenFiles] methods.
//
// See: https://developer.apple.com/documentation/AppKit/NSApplicationDelegate/application(_:open:)
func (o NSApplicationDelegateObject) ApplicationOpenURLs(application INSApplication, urls []foundation.NSURL) {
	objc.Send[struct{}](o.ID, objc.Sel("application:openURLs:"), application, objectivec.IObjectSliceToNSArray(urls))
}

// Returns a Boolean value that indicates if the app opens the specified file.
//
// sender: The application object associated with the delegate.
//
// filename: The name of the file to open.
//
// # Return Value
//
// true if the file was successfully opened or false if it was not.
//
// # Discussion
//
// Sent directly by `theApplication` to the delegate. The method should open
// the file `filename`, returning true if the file is successfully opened, and
// false otherwise. If the user started up the application by double-clicking
// a file, the delegate receives the [ApplicationOpenFile] message before
// receiving [ApplicationDidFinishLaunching].
// ([ApplicationWillFinishLaunching] is sent before [ApplicationOpenFile].)
//
// See: https://developer.apple.com/documentation/AppKit/NSApplicationDelegate/application(_:openFile:)
func (o NSApplicationDelegateObject) ApplicationOpenFile(sender INSApplication, filename string) bool {
	rv := objc.Send[bool](o.ID, objc.Sel("application:openFile:"), sender, objc.String(filename))
	return rv
}

// Returns a Boolean value that indicates if the app opens the specified file
// without showing its user interface.
//
// sender: The object that sent the command.
//
// filename: The name of the file to open.
//
// # Return Value
//
// true if the file was successfully opened or false if it was not.
//
// # Discussion
//
// Sent directly by `sender` to the delegate to request that the file
// `filename` be opened as a linked file. The method should open the file
// without bringing up its application’s user interface—that is, work with
// the file is under programmatic control of `sender`, rather than under
// keyboard control of the user.
//
// See: https://developer.apple.com/documentation/AppKit/NSApplicationDelegate/application(_:openFileWithoutUI:)
func (o NSApplicationDelegateObject) ApplicationOpenFileWithoutUI(sender objectivec.IObject, filename string) bool {
	rv := objc.Send[bool](o.ID, objc.Sel("application:openFileWithoutUI:"), sender, objc.String(filename))
	return rv
}

// Returns a Boolean value that indicates if the app opens the specified
// temporary file.
//
// sender: The application object associated with the delegate.
//
// filename: The name of the temporary file to open.
//
// # Return Value
//
// true if the file was successfully opened or false if it was not.
//
// # Discussion
//
// Sent directly by `theApplication` to the delegate. The method should
// attempt to open the file `filename`, returning true if the file is
// successfully opened, and false otherwise.
//
// By design, a file opened through this method is assumed to be
// temporary—it’s the application’s responsibility to remove the file at
// the appropriate time.
//
// See: https://developer.apple.com/documentation/AppKit/NSApplicationDelegate/application(_:openTempFile:)
func (o NSApplicationDelegateObject) ApplicationOpenTempFile(sender INSApplication, filename string) bool {
	rv := objc.Send[bool](o.ID, objc.Sel("application:openTempFile:"), sender, objc.String(filename))
	return rv
}

// Tells the delegate to open the specified files.
//
// sender: The application object associated with the delegate.
//
// filenames: An array of [NSString] objects containing the names of the files to open..
//
// # Discussion
//
// Identical to [ApplicationOpenFile] except that the receiver opens multiple
// files corresponding to the file names in the `filenames` array. Delegates
// should invoke the [NSApplication.ReplyToOpenOrPrint] method upon success or
// failure, or when the user cancels the operation.
//
// See: https://developer.apple.com/documentation/AppKit/NSApplicationDelegate/application(_:openFiles:)
func (o NSApplicationDelegateObject) ApplicationOpenFiles(sender INSApplication, filenames []string) {
	objc.Send[struct{}](o.ID, objc.Sel("application:openFiles:"), sender, objectivec.StringSliceToNSArray(filenames))
}

// Returns a Boolean value that indicates if the app can open an untitled
// file.
//
// sender: The application object associated with the delegate.
//
// # Return Value
//
// true if the application should open a new untitled file or false if it
// should not.
//
// # Discussion
//
// Use this method to decide whether the application should open a new,
// untitled file. Note that [ApplicationOpenUntitledFile] is invoked if this
// method returns true.
//
// See: https://developer.apple.com/documentation/AppKit/NSApplicationDelegate/applicationShouldOpenUntitledFile(_:)
func (o NSApplicationDelegateObject) ApplicationShouldOpenUntitledFile(sender INSApplication) bool {
	rv := objc.Send[bool](o.ID, objc.Sel("applicationShouldOpenUntitledFile:"), sender)
	return rv
}

// Returns a Boolean value that indicates if the app opens an untitled file.
//
// sender: The application object associated with the delegate.
//
// # Return Value
//
// true if the file was successfully opened or false if it was not.
//
// # Discussion
//
// Sent directly by `theApplication` to the delegate to request that a new,
// untitled file be opened.
//
// See: https://developer.apple.com/documentation/AppKit/NSApplicationDelegate/applicationOpenUntitledFile(_:)
func (o NSApplicationDelegateObject) ApplicationOpenUntitledFile(sender INSApplication) bool {
	rv := objc.Send[bool](o.ID, objc.Sel("applicationOpenUntitledFile:"), sender)
	return rv
}

// Returns a Boolean value that indicates if the app prints the specified file
// in its entirety.
//
// sender: The application object that is handling the printing.
//
// filename: The name of the file to print.
//
// # Return Value
//
// true if the file was successfully printed or false if it was not.
//
// # Discussion
//
// This message is sent directly by `theApplication` to the delegate. The
// application terminates (using the [NSApplication.Terminate] method) after
// this method returns.
//
// If at all possible, this method should print the file without displaying
// the user interface. For example, if you pass the `-NSPrint` option to the
// TextEdit application, TextEdit assumes you want to print the entire
// contents of the specified file. However, if the application opens more
// complex documents, you may want to display a panel that lets the user
// choose exactly what they want to print.
//
// See: https://developer.apple.com/documentation/AppKit/NSApplicationDelegate/application(_:printFile:)
func (o NSApplicationDelegateObject) ApplicationPrintFile(sender INSApplication, filename string) bool {
	rv := objc.Send[bool](o.ID, objc.Sel("application:printFile:"), sender, objc.String(filename))
	return rv
}

// Returns a value that indicates if the app prints the specified files.
//
// application: The application object that is handling the printing.
//
// fileNames: An array of [NSString] objects, each of which contains the name of a file
// to print.
//
// printSettings: A dictionary containing [NSPrintInfo]-compatible print job attributes.
//
// showPrintPanels: A Boolean that specifies whether the print panel should be displayed for
// each file printed. Print progress indicators will be presented even if this
// value is false.
//
// # Return Value
//
// A constant indicating whether printing was successful. For a list of
// possible values, see [NSApplication.PrintReply].
//
// # Discussion
//
// Return [NSPrintingReplyLater] if the result of printing cannot be returned
// immediately, for example, if printing will cause the presentation of a
// sheet. If your method returns [NSPrintingReplyLater] it must always invoke
// the [NSApplication] method [NSApplication.ReplyToOpenOrPrint]] when the
// entire print operation has been completed, successfully or not.
//
// This delegate method replaces “, which is now deprecated. If your
// application delegate only implements the deprecated method, it is still
// invoked, and [NSApplication] uses private functionality to arrange for the
// print settings to take effect.
//
// See: https://developer.apple.com/documentation/AppKit/NSApplicationDelegate/application(_:printFiles:withSettings:showPrintPanels:)
//
// [NSString]: https://developer.apple.com/documentation/Foundation/NSString
// [NSApplication.PrintReply]: https://developer.apple.com/documentation/AppKit/NSApplication/PrintReply
func (o NSApplicationDelegateObject) ApplicationPrintFilesWithSettingsShowPrintPanels(application INSApplication, fileNames []string, printSettings foundation.INSDictionary, showPrintPanels bool) NSApplicationPrintReply {
	rv := objc.Send[NSApplicationPrintReply](o.ID, objc.Sel("application:printFiles:withSettings:showPrintPanels:"), application, objectivec.StringSliceToNSArray(fileNames), printSettings, showPrintPanels)
	return rv
}

// Returns a Boolean value that indicates if the app supports secure state
// restoration.
//
// app: The app object associated with the delegate.
//
// # Return Value
//
// `true` when the app supports secure state restoration; otherwise, `false`.
//
// See: https://developer.apple.com/documentation/AppKit/NSApplicationDelegate/applicationSupportsSecureRestorableState(_:)
func (o NSApplicationDelegateObject) ApplicationSupportsSecureRestorableState(app INSApplication) bool {
	rv := objc.Send[bool](o.ID, objc.Sel("applicationSupportsSecureRestorableState:"), app)
	return rv
}

// Tells the delegate that protected data is now available.
//
// See: https://developer.apple.com/documentation/AppKit/NSApplicationDelegate/applicationProtectedDataDidBecomeAvailable(_:)
func (o NSApplicationDelegateObject) ApplicationProtectedDataDidBecomeAvailable(notification foundation.NSNotification) {
	objc.Send[struct{}](o.ID, objc.Sel("applicationProtectedDataDidBecomeAvailable:"), notification)
}

// Tells the delegate that protected data is about to become unavailable.
//
// See: https://developer.apple.com/documentation/AppKit/NSApplicationDelegate/applicationProtectedDataWillBecomeUnavailable(_:)
func (o NSApplicationDelegateObject) ApplicationProtectedDataWillBecomeUnavailable(notification foundation.NSNotification) {
	objc.Send[struct{}](o.ID, objc.Sel("applicationProtectedDataWillBecomeUnavailable:"), notification)
}

// Tells the delegate that the app is about to encode its restorable state.
//
// app: The application.
//
// coder: The coder extracting the archive.
//
// See: https://developer.apple.com/documentation/AppKit/NSApplicationDelegate/application(_:willEncodeRestorableState:)
func (o NSApplicationDelegateObject) ApplicationWillEncodeRestorableState(app INSApplication, coder foundation.INSCoder) {
	objc.Send[struct{}](o.ID, objc.Sel("application:willEncodeRestorableState:"), app, coder)
}

// Tells the delegate when the app finished decoding its restorable state.
//
// app: The application.
//
// coder: The coder extracting the archive.
//
// See: https://developer.apple.com/documentation/AppKit/NSApplicationDelegate/application(_:didDecodeRestorableState:)
func (o NSApplicationDelegateObject) ApplicationDidDecodeRestorableState(app INSApplication, coder foundation.INSCoder) {
	objc.Send[struct{}](o.ID, objc.Sel("application:didDecodeRestorableState:"), app, coder)
}

// Tells the delegate about changes to the app’s occlusion state.
//
// notification: A notification named [didChangeOcclusionStateNotification]. Calling the
// [object] method of this notification returns the [NSApplication] object
// itself.
//
// # Discussion
//
// Upon receiving this method, you can query the application for its occlusion
// state. Note that this only notifies about changes in the state of the
// occlusion, not when the occlusion region changes. You can use this method
// to increase responsiveness and save power by halting any expensive
// calculations that the user can not see.
//
// See: https://developer.apple.com/documentation/AppKit/NSApplicationDelegate/applicationDidChangeOcclusionState(_:)
//
// [didChangeOcclusionStateNotification]: https://developer.apple.com/documentation/AppKit/NSApplication/didChangeOcclusionStateNotification
// [object]: https://developer.apple.com/documentation/Foundation/NSNotification/object
func (o NSApplicationDelegateObject) ApplicationDidChangeOcclusionState(notification foundation.NSNotification) {
	objc.Send[struct{}](o.ID, objc.Sel("applicationDidChangeOcclusionState:"), notification)
}

// Returns a Boolean value that indicates if the app supports the specified
// scripting key.
//
// sender: The app object associated with the delegate.
//
// key: The key to be handled.
//
// # Return Value
//
// true if your delegate handles the key or false if it does not.
//
// # Discussion
//
// Implement this method and return true if your delegate handles the
// specified `key`, Your delegate must be able get or set the scriptable
// property or element that corresponds to that key. You need to handle only
// your app’s custom commands. The app already implements methods for each
// of the keys that it handles, where the method name matches the key.
//
// For example, a scriptable app that doesn’t use Cocoa’s document-based
// app architecture can implement this method to supply its own document
// ordering. You want to do this because the standard app delegate expects to
// work with a document-based app. The TextEdit app (whose source is
// distributed with macOS developer tools) provides the following
// implementation:
//
// TextEdit then implements the `orderedDocuments` method in its controller
// class to return an ordered list of documents. An app with its own window
// ordering might add a test for the key `orderedWindows` so that its delegate
// can provide its own version of `orderedWindows`.
//
// See: https://developer.apple.com/documentation/AppKit/NSApplicationDelegate/application(_:delegateHandlesKey:)
func (o NSApplicationDelegateObject) ApplicationDelegateHandlesKey(sender INSApplication, key string) bool {
	rv := objc.Send[bool](o.ID, objc.Sel("application:delegateHandlesKey:"), sender, objc.String(key))
	return rv
}

// NSApplicationDelegateConfig holds optional typed callbacks for [NSApplicationDelegate] methods.
// Set non-nil fields to register the corresponding Objective-C delegate method.
// Methods with nil callbacks are not registered, so [NSObject.RespondsToSelector]
// returns false for them — matching the Objective-C delegate pattern exactly.
//
// See [Apple Documentation] for protocol details.
//
// [Apple Documentation]: https://developer.apple.com/documentation/appkit/nsapplicationdelegate
type NSApplicationDelegateConfig struct {

	// Launching Applications
	// WillFinishLaunching — Tells the delegate that the app’s initialization is about to complete.
	WillFinishLaunching func(notification foundation.NSNotification)
	// DidFinishLaunching — Tells the delegate that the app’s initialization is complete but it hasn’t received its first event.
	DidFinishLaunching func(notification foundation.NSNotification)

	// Managing Active Status
	// WillBecomeActive — Tells the delegate that the app is about to become active.
	WillBecomeActive func(notification foundation.NSNotification)
	// DidBecomeActive — Tells the delegate that the app is now active.
	DidBecomeActive func(notification foundation.NSNotification)
	// WillResignActive — Tells the delegate that the app is about to become inactive and will lose focus.
	WillResignActive func(notification foundation.NSNotification)
	// DidResignActive — Tells the delegate that the app is no longer active and doesn’t have focus.
	DidResignActive func(notification foundation.NSNotification)

	// Terminating Applications
	// ShouldTerminate — Returns a value that indicates if the app should terminate.
	ShouldTerminate func(sender NSApplication) NSApplicationTerminateReply
	// ShouldTerminateAfterLastWindowClosed — Returns a Boolean value that indicates if the app terminates once the last window closes.
	ShouldTerminateAfterLastWindowClosed func(sender NSApplication) bool
	// WillTerminate — Tells the delegate that the app is about to terminate.
	WillTerminate func(notification foundation.NSNotification)

	// Hiding Applications
	// WillHide — Tells the delegate that the app is about to be hidden.
	WillHide func(notification foundation.NSNotification)
	// DidHide — Tells the delegate that the app is now hidden.
	DidHide func(notification foundation.NSNotification)
	// WillUnhide — Tells the delegate that the app is about to become visible.
	WillUnhide func(notification foundation.NSNotification)
	// DidUnhide — Tells the delegate that the app is now visible.
	DidUnhide func(notification foundation.NSNotification)

	// Managing Windows
	// WillUpdate — Tells the delegate that the app is about to update its windows.
	WillUpdate func(notification foundation.NSNotification)
	// DidUpdate — Tells the delegate that the app’s windows did update.
	DidUpdate func(notification foundation.NSNotification)
	// ShouldHandleReopenHasVisibleWindows — Returns a Boolean value that indicates if the app responds to reopen AppleEvents.
	ShouldHandleReopenHasVisibleWindows func(sender NSApplication, hasVisibleWindows bool) bool

	// Managing the Dock Menu
	// DockMenu — Returns the app’s dock menu.
	DockMenu func(sender NSApplication) NSMenu

	// Localizing Keyboard Shortcuts
	// ShouldAutomaticallyLocalizeKeyEquivalents — Returns a Boolean value that tells the system whether to remap menu shortcuts to support localized keyboards.
	ShouldAutomaticallyLocalizeKeyEquivalents func(application NSApplication) bool

	// Displaying Errors
	// WillPresentError — Returns an error for the app to display to the user.
	WillPresentError func(application NSApplication, error_ foundation.NSError) foundation.NSError

	// Managing the Screen
	// DidChangeScreenParameters — Tells the delegate about changes to the configuration of any attached displays.
	DidChangeScreenParameters func(notification foundation.NSNotification)

	// Handling Push Notifications
	// DidRegisterForRemoteNotificationsWithDeviceToken — Tells the delegate that the app registered for Apple Push Services.
	DidRegisterForRemoteNotificationsWithDeviceToken func(application NSApplication, deviceToken foundation.NSData)
	// DidFailToRegisterForRemoteNotificationsWithError — Tells the delegate that the app was unable to register for Apple Push Services.
	DidFailToRegisterForRemoteNotificationsWithError func(application NSApplication, error_ foundation.NSError)
	// DidReceiveRemoteNotification — Tells the delegate when the app receives a remote notification.
	DidReceiveRemoteNotification func(application NSApplication, userInfo foundation.INSDictionary)

	// Opening Files
	// ShouldOpenUntitledFile — Returns a Boolean value that indicates if the app can open an untitled file.
	ShouldOpenUntitledFile func(sender NSApplication) bool
	// OpenUntitledFile — Returns a Boolean value that indicates if the app opens an untitled file.
	OpenUntitledFile func(sender NSApplication) bool

	// Restoring Application State
	// SupportsSecureRestorableState — Returns a Boolean value that indicates if the app supports secure state restoration.
	SupportsSecureRestorableState func(app NSApplication) bool
	// ProtectedDataDidBecomeAvailable — Tells the delegate that protected data is now available.
	ProtectedDataDidBecomeAvailable func(notification foundation.NSNotification)
	// ProtectedDataWillBecomeUnavailable — Tells the delegate that protected data is about to become unavailable.
	ProtectedDataWillBecomeUnavailable func(notification foundation.NSNotification)
	// WillEncodeRestorableState — Tells the delegate that the app is about to encode its restorable state.
	WillEncodeRestorableState func(app NSApplication, coder foundation.INSCoder)
	// DidDecodeRestorableState — Tells the delegate when the app finished decoding its restorable state.
	DidDecodeRestorableState func(app NSApplication, coder foundation.INSCoder)

	// Handling Changes to the Occlusion State
	// DidChangeOcclusionState — Tells the delegate about changes to the app’s occlusion state.
	DidChangeOcclusionState func(notification foundation.NSNotification)

	// Other Methods
	// DidUpdateUserActivity — Tells the delegate that there are changes to the specified activity.
	DidUpdateUserActivity func(application NSApplication, userActivity foundation.NSUserActivity)
}

// NewNSApplicationDelegate creates an Objective-C object implementing the [NSApplicationDelegate] protocol.
//
// The object implements only the methods set in config, so
// [NSObject.RespondsToSelector] reports optional delegate methods
// accurately. Objects with the same set of methods share one Objective-C
// class, registered on first use, so creating many of them costs no
// class or callback registration. The caller owns the returned object;
// config is dropped when it deallocates.
//
// The returned [NSApplicationDelegateObject] satisfies the [NSApplicationDelegate] interface
// and can be passed directly to SetDelegate and similar methods.
//
// See [Apple Documentation] for protocol details.
//
// [Apple Documentation]: https://developer.apple.com/documentation/appkit/nsapplicationdelegate
func NewNSApplicationDelegate(config NSApplicationDelegateConfig) NSApplicationDelegateObject {
	instance, err := delegateClassNSApplicationDelegate.New(&config, []bool{
		config.WillFinishLaunching != nil,
		config.DidFinishLaunching != nil,
		config.WillBecomeActive != nil,
		config.DidBecomeActive != nil,
		config.WillResignActive != nil,
		config.DidResignActive != nil,
		config.ShouldTerminate != nil,
		config.ShouldTerminateAfterLastWindowClosed != nil,
		config.WillTerminate != nil,
		config.WillHide != nil,
		config.DidHide != nil,
		config.WillUnhide != nil,
		config.DidUnhide != nil,
		config.WillUpdate != nil,
		config.DidUpdate != nil,
		config.ShouldHandleReopenHasVisibleWindows != nil,
		config.DockMenu != nil,
		config.ShouldAutomaticallyLocalizeKeyEquivalents != nil,
		config.WillPresentError != nil,
		config.DidChangeScreenParameters != nil,
		config.DidUpdateUserActivity != nil,
		config.DidRegisterForRemoteNotificationsWithDeviceToken != nil,
		config.DidFailToRegisterForRemoteNotificationsWithError != nil,
		config.DidReceiveRemoteNotification != nil,
		config.ShouldOpenUntitledFile != nil,
		config.OpenUntitledFile != nil,
		config.SupportsSecureRestorableState != nil,
		config.ProtectedDataDidBecomeAvailable != nil,
		config.ProtectedDataWillBecomeUnavailable != nil,
		config.WillEncodeRestorableState != nil,
		config.DidDecodeRestorableState != nil,
		config.DidChangeOcclusionState != nil,
	})
	if err != nil {
		panic(fmt.Sprintf("NewNSApplicationDelegate: %v", err))
	}
	return NSApplicationDelegateObjectFromID(instance)
}

// delegateClassNSApplicationDelegate holds the Objective-C classes behind
// [NewNSApplicationDelegate]. Its methods are shared by every object and find the
// object's [NSApplicationDelegateConfig] with [objc.DelegateConfig].
var delegateClassNSApplicationDelegate = objc.NewDelegateClass("NSApplicationDelegate",
	objc.DelegateMethod{
		Selector: "applicationWillFinishLaunching:",
		Fn: func(self objc.ID, _cmd objc.SEL, notificationID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSApplicationDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.WillFinishLaunching == nil {
				return
			}
			fn := _delegateConfig.WillFinishLaunching
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSApplicationDelegate", "applicationWillFinishLaunching:")
				}
			}()
			notification := foundation.NSNotificationFromID(notificationID)
			fn(notification)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "applicationDidFinishLaunching:",
		Fn: func(self objc.ID, _cmd objc.SEL, notificationID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSApplicationDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.DidFinishLaunching == nil {
				return
			}
			fn := _delegateConfig.DidFinishLaunching
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSApplicationDelegate", "applicationDidFinishLaunching:")
				}
			}()
			notification := foundation.NSNotificationFromID(notificationID)
			fn(notification)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "applicationWillBecomeActive:",
		Fn: func(self objc.ID, _cmd objc.SEL, notificationID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSApplicationDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.WillBecomeActive == nil {
				return
			}
			fn := _delegateConfig.WillBecomeActive
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSApplicationDelegate", "applicationWillBecomeActive:")
				}
			}()
			notification := foundation.NSNotificationFromID(notificationID)
			fn(notification)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "applicationDidBecomeActive:",
		Fn: func(self objc.ID, _cmd objc.SEL, notificationID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSApplicationDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.DidBecomeActive == nil {
				return
			}
			fn := _delegateConfig.DidBecomeActive
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSApplicationDelegate", "applicationDidBecomeActive:")
				}
			}()
			notification := foundation.NSNotificationFromID(notificationID)
			fn(notification)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "applicationWillResignActive:",
		Fn: func(self objc.ID, _cmd objc.SEL, notificationID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSApplicationDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.WillResignActive == nil {
				return
			}
			fn := _delegateConfig.WillResignActive
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSApplicationDelegate", "applicationWillResignActive:")
				}
			}()
			notification := foundation.NSNotificationFromID(notificationID)
			fn(notification)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "applicationDidResignActive:",
		Fn: func(self objc.ID, _cmd objc.SEL, notificationID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSApplicationDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.DidResignActive == nil {
				return
			}
			fn := _delegateConfig.DidResignActive
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSApplicationDelegate", "applicationDidResignActive:")
				}
			}()
			notification := foundation.NSNotificationFromID(notificationID)
			fn(notification)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "applicationShouldTerminate:",
		Fn: func(self objc.ID, _cmd objc.SEL, senderID objc.ID) (_delegateResult NSApplicationTerminateReply) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSApplicationDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.ShouldTerminate == nil {
				return
			}
			fn := _delegateConfig.ShouldTerminate
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSApplicationDelegate", "applicationShouldTerminate:")
				}
			}()
			sender := NSApplicationFromID(senderID)
			_delegateResult = fn(sender)
			_delegateDone = true
			return _delegateResult
		},
	},
	objc.DelegateMethod{
		Selector: "applicationShouldTerminateAfterLastWindowClosed:",
		Fn: func(self objc.ID, _cmd objc.SEL, senderID objc.ID) (_delegateResult bool) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSApplicationDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.ShouldTerminateAfterLastWindowClosed == nil {
				return
			}
			fn := _delegateConfig.ShouldTerminateAfterLastWindowClosed
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSApplicationDelegate", "applicationShouldTerminateAfterLastWindowClosed:")
				}
			}()
			sender := NSApplicationFromID(senderID)
			_delegateResult = fn(sender)
			_delegateDone = true
			return _delegateResult
		},
	},
	objc.DelegateMethod{
		Selector: "applicationWillTerminate:",
		Fn: func(self objc.ID, _cmd objc.SEL, notificationID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSApplicationDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.WillTerminate == nil {
				return
			}
			fn := _delegateConfig.WillTerminate
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSApplicationDelegate", "applicationWillTerminate:")
				}
			}()
			notification := foundation.NSNotificationFromID(notificationID)
			fn(notification)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "applicationWillHide:",
		Fn: func(self objc.ID, _cmd objc.SEL, notificationID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSApplicationDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.WillHide == nil {
				return
			}
			fn := _delegateConfig.WillHide
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSApplicationDelegate", "applicationWillHide:")
				}
			}()
			notification := foundation.NSNotificationFromID(notificationID)
			fn(notification)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "applicationDidHide:",
		Fn: func(self objc.ID, _cmd objc.SEL, notificationID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSApplicationDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.DidHide == nil {
				return
			}
			fn := _delegateConfig.DidHide
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSApplicationDelegate", "applicationDidHide:")
				}
			}()
			notification := foundation.NSNotificationFromID(notificationID)
			fn(notification)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "applicationWillUnhide:",
		Fn: func(self objc.ID, _cmd objc.SEL, notificationID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSApplicationDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.WillUnhide == nil {
				return
			}
			fn := _delegateConfig.WillUnhide
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSApplicationDelegate", "applicationWillUnhide:")
				}
			}()
			notification := foundation.NSNotificationFromID(notificationID)
			fn(notification)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "applicationDidUnhide:",
		Fn: func(self objc.ID, _cmd objc.SEL, notificationID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSApplicationDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.DidUnhide == nil {
				return
			}
			fn := _delegateConfig.DidUnhide
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSApplicationDelegate", "applicationDidUnhide:")
				}
			}()
			notification := foundation.NSNotificationFromID(notificationID)
			fn(notification)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "applicationWillUpdate:",
		Fn: func(self objc.ID, _cmd objc.SEL, notificationID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSApplicationDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.WillUpdate == nil {
				return
			}
			fn := _delegateConfig.WillUpdate
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSApplicationDelegate", "applicationWillUpdate:")
				}
			}()
			notification := foundation.NSNotificationFromID(notificationID)
			fn(notification)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "applicationDidUpdate:",
		Fn: func(self objc.ID, _cmd objc.SEL, notificationID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSApplicationDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.DidUpdate == nil {
				return
			}
			fn := _delegateConfig.DidUpdate
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSApplicationDelegate", "applicationDidUpdate:")
				}
			}()
			notification := foundation.NSNotificationFromID(notificationID)
			fn(notification)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "applicationShouldHandleReopen:hasVisibleWindows:",
		Fn: func(self objc.ID, _cmd objc.SEL, senderID objc.ID, hasVisibleWindows bool) (_delegateResult bool) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSApplicationDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.ShouldHandleReopenHasVisibleWindows == nil {
				return
			}
			fn := _delegateConfig.ShouldHandleReopenHasVisibleWindows
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSApplicationDelegate", "applicationShouldHandleReopen:hasVisibleWindows:")
				}
			}()
			sender := NSApplicationFromID(senderID)
			_delegateResult = fn(sender, hasVisibleWindows)
			_delegateDone = true
			return _delegateResult
		},
	},
	objc.DelegateMethod{
		Selector: "applicationDockMenu:",
		Fn: func(self objc.ID, _cmd objc.SEL, senderID objc.ID) (_delegateResult objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSApplicationDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.DockMenu == nil {
				return
			}
			fn := _delegateConfig.DockMenu
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSApplicationDelegate", "applicationDockMenu:")
				}
			}()
			sender := NSApplicationFromID(senderID)
			_delegateResult = fn(sender).GetID()
			_delegateDone = true
			return _delegateResult
		},
	},
	objc.DelegateMethod{
		Selector: "applicationShouldAutomaticallyLocalizeKeyEquivalents:",
		Fn: func(self objc.ID, _cmd objc.SEL, applicationID objc.ID) (_delegateResult bool) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSApplicationDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.ShouldAutomaticallyLocalizeKeyEquivalents == nil {
				return
			}
			fn := _delegateConfig.ShouldAutomaticallyLocalizeKeyEquivalents
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSApplicationDelegate", "applicationShouldAutomaticallyLocalizeKeyEquivalents:")
				}
			}()
			application := NSApplicationFromID(applicationID)
			_delegateResult = fn(application)
			_delegateDone = true
			return _delegateResult
		},
	},
	objc.DelegateMethod{
		Selector: "application:willPresentError:",
		Fn: func(self objc.ID, _cmd objc.SEL, applicationID objc.ID, error_ID objc.ID) (_delegateResult objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSApplicationDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.WillPresentError == nil {
				return
			}
			fn := _delegateConfig.WillPresentError
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSApplicationDelegate", "application:willPresentError:")
				}
			}()
			application := NSApplicationFromID(applicationID)
			error_ := foundation.NSErrorFromID(error_ID)
			_delegateResult = fn(application, error_).GetID()
			_delegateDone = true
			return _delegateResult
		},
	},
	objc.DelegateMethod{
		Selector: "applicationDidChangeScreenParameters:",
		Fn: func(self objc.ID, _cmd objc.SEL, notificationID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSApplicationDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.DidChangeScreenParameters == nil {
				return
			}
			fn := _delegateConfig.DidChangeScreenParameters
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSApplicationDelegate", "applicationDidChangeScreenParameters:")
				}
			}()
			notification := foundation.NSNotificationFromID(notificationID)
			fn(notification)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "application:didUpdateUserActivity:",
		Fn: func(self objc.ID, _cmd objc.SEL, applicationID objc.ID, userActivityID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSApplicationDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.DidUpdateUserActivity == nil {
				return
			}
			fn := _delegateConfig.DidUpdateUserActivity
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSApplicationDelegate", "application:didUpdateUserActivity:")
				}
			}()
			application := NSApplicationFromID(applicationID)
			userActivity := foundation.NSUserActivityFromID(userActivityID)
			fn(application, userActivity)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "application:didRegisterForRemoteNotificationsWithDeviceToken:",
		Fn: func(self objc.ID, _cmd objc.SEL, applicationID objc.ID, deviceTokenID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSApplicationDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.DidRegisterForRemoteNotificationsWithDeviceToken == nil {
				return
			}
			fn := _delegateConfig.DidRegisterForRemoteNotificationsWithDeviceToken
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSApplicationDelegate", "application:didRegisterForRemoteNotificationsWithDeviceToken:")
				}
			}()
			application := NSApplicationFromID(applicationID)
			deviceToken := foundation.NSDataFromID(deviceTokenID)
			fn(application, deviceToken)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "application:didFailToRegisterForRemoteNotificationsWithError:",
		Fn: func(self objc.ID, _cmd objc.SEL, applicationID objc.ID, error_ID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSApplicationDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.DidFailToRegisterForRemoteNotificationsWithError == nil {
				return
			}
			fn := _delegateConfig.DidFailToRegisterForRemoteNotificationsWithError
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSApplicationDelegate", "application:didFailToRegisterForRemoteNotificationsWithError:")
				}
			}()
			application := NSApplicationFromID(applicationID)
			error_ := foundation.NSErrorFromID(error_ID)
			fn(application, error_)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "application:didReceiveRemoteNotification:",
		Fn: func(self objc.ID, _cmd objc.SEL, applicationID objc.ID, userInfoID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSApplicationDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.DidReceiveRemoteNotification == nil {
				return
			}
			fn := _delegateConfig.DidReceiveRemoteNotification
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSApplicationDelegate", "application:didReceiveRemoteNotification:")
				}
			}()
			application := NSApplicationFromID(applicationID)
			userInfo := foundation.NSDictionaryFromID(userInfoID)
			fn(application, userInfo)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "applicationShouldOpenUntitledFile:",
		Fn: func(self objc.ID, _cmd objc.SEL, senderID objc.ID) (_delegateResult bool) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSApplicationDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.ShouldOpenUntitledFile == nil {
				return
			}
			fn := _delegateConfig.ShouldOpenUntitledFile
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSApplicationDelegate", "applicationShouldOpenUntitledFile:")
				}
			}()
			sender := NSApplicationFromID(senderID)
			_delegateResult = fn(sender)
			_delegateDone = true
			return _delegateResult
		},
	},
	objc.DelegateMethod{
		Selector: "applicationOpenUntitledFile:",
		Fn: func(self objc.ID, _cmd objc.SEL, senderID objc.ID) (_delegateResult bool) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSApplicationDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.OpenUntitledFile == nil {
				return
			}
			fn := _delegateConfig.OpenUntitledFile
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSApplicationDelegate", "applicationOpenUntitledFile:")
				}
			}()
			sender := NSApplicationFromID(senderID)
			_delegateResult = fn(sender)
			_delegateDone = true
			return _delegateResult
		},
	},
	objc.DelegateMethod{
		Selector: "applicationSupportsSecureRestorableState:",
		Fn: func(self objc.ID, _cmd objc.SEL, appID objc.ID) (_delegateResult bool) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSApplicationDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.SupportsSecureRestorableState == nil {
				return
			}
			fn := _delegateConfig.SupportsSecureRestorableState
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSApplicationDelegate", "applicationSupportsSecureRestorableState:")
				}
			}()
			app := NSApplicationFromID(appID)
			_delegateResult = fn(app)
			_delegateDone = true
			return _delegateResult
		},
	},
	objc.DelegateMethod{
		Selector: "applicationProtectedDataDidBecomeAvailable:",
		Fn: func(self objc.ID, _cmd objc.SEL, notificationID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSApplicationDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.ProtectedDataDidBecomeAvailable == nil {
				return
			}
			fn := _delegateConfig.ProtectedDataDidBecomeAvailable
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSApplicationDelegate", "applicationProtectedDataDidBecomeAvailable:")
				}
			}()
			notification := foundation.NSNotificationFromID(notificationID)
			fn(notification)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "applicationProtectedDataWillBecomeUnavailable:",
		Fn: func(self objc.ID, _cmd objc.SEL, notificationID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSApplicationDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.ProtectedDataWillBecomeUnavailable == nil {
				return
			}
			fn := _delegateConfig.ProtectedDataWillBecomeUnavailable
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSApplicationDelegate", "applicationProtectedDataWillBecomeUnavailable:")
				}
			}()
			notification := foundation.NSNotificationFromID(notificationID)
			fn(notification)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "application:willEncodeRestorableState:",
		Fn: func(self objc.ID, _cmd objc.SEL, appID objc.ID, coderID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSApplicationDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.WillEncodeRestorableState == nil {
				return
			}
			fn := _delegateConfig.WillEncodeRestorableState
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSApplicationDelegate", "application:willEncodeRestorableState:")
				}
			}()
			app := NSApplicationFromID(appID)
			coder := foundation.NSCoderFromID(coderID)
			fn(app, coder)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "application:didDecodeRestorableState:",
		Fn: func(self objc.ID, _cmd objc.SEL, appID objc.ID, coderID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSApplicationDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.DidDecodeRestorableState == nil {
				return
			}
			fn := _delegateConfig.DidDecodeRestorableState
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSApplicationDelegate", "application:didDecodeRestorableState:")
				}
			}()
			app := NSApplicationFromID(appID)
			coder := foundation.NSCoderFromID(coderID)
			fn(app, coder)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "applicationDidChangeOcclusionState:",
		Fn: func(self objc.ID, _cmd objc.SEL, notificationID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSApplicationDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.DidChangeOcclusionState == nil {
				return
			}
			fn := _delegateConfig.DidChangeOcclusionState
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSApplicationDelegate", "applicationDidChangeOcclusionState:")
				}
			}()
			notification := foundation.NSNotificationFromID(notificationID)
			fn(notification)
			_delegateDone = true
		},
	},
)
