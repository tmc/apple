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

// A set of optional methods that a window’s delegate can implement to respond to events, such as window resizing, moving, exposing, and minimizing.
//
// See: https://developer.apple.com/documentation/AppKit/NSWindowDelegate
type NSWindowDelegate interface {
	objectivec.IObject
}

// NSWindowDelegateObject wraps an existing Objective-C object that conforms to the NSWindowDelegate protocol.
type NSWindowDelegateObject struct {
	objectivec.Object
}

func (o NSWindowDelegateObject) BaseObject() objectivec.Object {
	return o.Object
}

// NSWindowDelegateObjectFromID constructs a [NSWindowDelegateObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func NSWindowDelegateObjectFromID(id objc.ID) NSWindowDelegateObject {
	return NSWindowDelegateObject{
		Object: objectivec.ObjectFromID(id),
	}
}

// Tells the delegate that the window is about to show a sheet at the
// specified location, giving it the opportunity to return a custom location
// for the attachment of the sheet to the window.
//
// window: The window containing the sheet to be animated.
//
// sheet: The sheet to be shown.
//
// rect: The default sheet location, just under the title bar of the window, aligned
// with the left and right edges of the window.
//
// # Return Value
//
// The custom location specified.
//
// # Discussion
//
// This method is also called whenever the user resizes `window` while `sheet`
// is attached.
//
// This method is useful in many situations. If your window has a toolbar, for
// example, you can specify a location for the sheet that is just below it. If
// you want the sheet associated with a certain control or view, you could
// position the sheet so that it appears to originate from the object (through
// animation) or is positioned next to it.
//
// Neither the `rect` parameter nor the returned [NSRect] value define the
// boundary of the sheet. They indicate where the top-left edge of the sheet
// is attached to the window. The origin is expressed in window coordinates;
// the default `origin.Y()` value is the height of the content view and the
// default `origin.X()` value is 0. The `size.Width()` value indicates the
// width and behavior of the initial animation; if `size.Width()` is narrower
// than the sheet, the sheet genies out from the specified location, and if
// `size.Width()` is wider than the sheet, the sheet slides out. You cannot
// affect the size of the sheet through the `size.Width()` and `size.Height()`
// fields. It is recommended that you specify zero for the `size.Height()`
// value as this field may have additional meaning in a future release.
//
// See: https://developer.apple.com/documentation/AppKit/NSWindowDelegate/window(_:willPositionSheet:using:)
func (o NSWindowDelegateObject) WindowWillPositionSheetUsingRect(window INSWindow, sheet INSWindow, rect corefoundation.CGRect) corefoundation.CGRect {
	rv := objc.Send[corefoundation.CGRect](o.ID, objc.Sel("window:willPositionSheet:usingRect:"), window, sheet, rect)
	return rv
}

// Notifies the delegate that the window is about to open a sheet.
//
// notification: A notification named [willBeginSheetNotification].
//
// # Discussion
//
// You can retrieve the window object in question by sending [object] to
// `notification`.
//
// See: https://developer.apple.com/documentation/AppKit/NSWindowDelegate/windowWillBeginSheet(_:)
//
// [willBeginSheetNotification]: https://developer.apple.com/documentation/AppKit/NSWindow/willBeginSheetNotification
// [object]: https://developer.apple.com/documentation/Foundation/NSNotification/object
func (o NSWindowDelegateObject) WindowWillBeginSheet(notification foundation.NSNotification) {
	objc.Send[struct{}](o.ID, objc.Sel("windowWillBeginSheet:"), notification)
}

// Tells the delegate that the window has closed a sheet.
//
// notification: A notification named [didEndSheetNotification].
//
// # Discussion
//
// You can retrieve the window object in question by sending [object] to
// `notification`.
//
// See: https://developer.apple.com/documentation/AppKit/NSWindowDelegate/windowDidEndSheet(_:)
//
// [didEndSheetNotification]: https://developer.apple.com/documentation/AppKit/NSWindow/didEndSheetNotification
// [object]: https://developer.apple.com/documentation/Foundation/NSNotification/object
func (o NSWindowDelegateObject) WindowDidEndSheet(notification foundation.NSNotification) {
	objc.Send[struct{}](o.ID, objc.Sel("windowDidEndSheet:"), notification)
}

// Tells the delegate that the window is being resized (whether by the user or
// through one of the `setFrame...` methods other than
// [NSWindow.SetFrameDisplay]).
//
// sender: The window being resized.
//
// frameSize: The size to which the specified window is being resized.
//
// # Return Value
//
// A custom size to which the specified window will be resized.
//
// # Discussion
//
// The `frameSize` contains the size (in screen coordinates) `sender` will be
// resized to. To resize to a different size, simply return the desired size
// from this method; to avoid resizing, return the current size. `sender`’s
// minimum and maximum size constraints have already been applied when this
// method is called.
//
// While the user is resizing a window, the delegate is sent a series of
// [WindowWillResizeToSize] messages as the window’s frame continues to
// change size.
//
// See: https://developer.apple.com/documentation/AppKit/NSWindowDelegate/windowWillResize(_:to:)
func (o NSWindowDelegateObject) WindowWillResizeToSize(sender INSWindow, frameSize corefoundation.CGSize) corefoundation.CGSize {
	rv := objc.Send[corefoundation.CGSize](o.ID, objc.Sel("windowWillResize:toSize:"), sender, frameSize)
	return rv
}

// Tells the delegate that the window has been resized.
//
// notification: A notification named [didResizeNotification].
//
// # Discussion
//
// You can retrieve the window object in question by sending [object] to
// `notification`.
//
// See: https://developer.apple.com/documentation/AppKit/NSWindowDelegate/windowDidResize(_:)
//
// [didResizeNotification]: https://developer.apple.com/documentation/AppKit/NSWindow/didResizeNotification
// [object]: https://developer.apple.com/documentation/Foundation/NSNotification/object
func (o NSWindowDelegateObject) WindowDidResize(notification foundation.NSNotification) {
	objc.Send[struct{}](o.ID, objc.Sel("windowDidResize:"), notification)
}

// Tells the delegate that the window is about to be live resized.
//
// notification: A notification named [willStartLiveResizeNotification].
//
// # Discussion
//
// You can retrieve the window object in question by sending [object] to
// `notification`.
//
// See: https://developer.apple.com/documentation/AppKit/NSWindowDelegate/windowWillStartLiveResize(_:)
//
// [willStartLiveResizeNotification]: https://developer.apple.com/documentation/AppKit/NSWindow/willStartLiveResizeNotification
// [object]: https://developer.apple.com/documentation/Foundation/NSNotification/object
func (o NSWindowDelegateObject) WindowWillStartLiveResize(notification foundation.NSNotification) {
	objc.Send[struct{}](o.ID, objc.Sel("windowWillStartLiveResize:"), notification)
}

// Tells the delegate that a live resize operation on the window has ended.
//
// notification: A notification named [didEndLiveResizeNotification].
//
// # Discussion
//
// You can retrieve the window object in question by sending [object] to
// `notification`.
//
// See: https://developer.apple.com/documentation/AppKit/NSWindowDelegate/windowDidEndLiveResize(_:)
//
// [didEndLiveResizeNotification]: https://developer.apple.com/documentation/AppKit/NSWindow/didEndLiveResizeNotification
// [object]: https://developer.apple.com/documentation/Foundation/NSNotification/object
func (o NSWindowDelegateObject) WindowDidEndLiveResize(notification foundation.NSNotification) {
	objc.Send[struct{}](o.ID, objc.Sel("windowDidEndLiveResize:"), notification)
}

// Tells the delegate that the window is about to be minimized.
//
// notification: A notification named [willMiniaturizeNotification].
//
// # Discussion
//
// You can retrieve the [NSWindow] object in question by sending [object] to
// `notification`.
//
// See: https://developer.apple.com/documentation/AppKit/NSWindowDelegate/windowWillMiniaturize(_:)
//
// [willMiniaturizeNotification]: https://developer.apple.com/documentation/AppKit/NSWindow/willMiniaturizeNotification
// [object]: https://developer.apple.com/documentation/Foundation/NSNotification/object
func (o NSWindowDelegateObject) WindowWillMiniaturize(notification foundation.NSNotification) {
	objc.Send[struct{}](o.ID, objc.Sel("windowWillMiniaturize:"), notification)
}

// Tells the delegate that the window has been minimized.
//
// notification: A notification named [didMiniaturizeNotification].
//
// # Discussion
//
// You can retrieve the [NSWindow] object in question by sending [object] to
// `notification`.
//
// See: https://developer.apple.com/documentation/AppKit/NSWindowDelegate/windowDidMiniaturize(_:)
//
// [didMiniaturizeNotification]: https://developer.apple.com/documentation/AppKit/NSWindow/didMiniaturizeNotification
// [object]: https://developer.apple.com/documentation/Foundation/NSNotification/object
func (o NSWindowDelegateObject) WindowDidMiniaturize(notification foundation.NSNotification) {
	objc.Send[struct{}](o.ID, objc.Sel("windowDidMiniaturize:"), notification)
}

// Tells the delegate that the window has been deminimized.
//
// notification: A notification named [didDeminiaturizeNotification]
//
// # Discussion
//
// You can retrieve the [NSWindow] object in question by sending [object] to
// `notification`.
//
// See: https://developer.apple.com/documentation/AppKit/NSWindowDelegate/windowDidDeminiaturize(_:)
//
// [didDeminiaturizeNotification]: https://developer.apple.com/documentation/AppKit/NSWindow/didDeminiaturizeNotification
// [object]: https://developer.apple.com/documentation/Foundation/NSNotification/object
func (o NSWindowDelegateObject) WindowDidDeminiaturize(notification foundation.NSNotification) {
	objc.Send[struct{}](o.ID, objc.Sel("windowDidDeminiaturize:"), notification)
}

// Called by [NSWindow]’s [NSWindow.Zoom] method while determining the frame
// a window may be zoomed to.
//
// window: The window whose frame size is being determined.
//
// newFrame: The size of the current screen, which is the screen containing the largest
// part of the window’s current frame, possibly reduced on the top, bottom,
// left, or right, depending on the current interface style. The frame is
// reduced on the top to leave room for the menu bar.
//
// # Return Value
//
// The specified window’s standard frame.
//
// # Discussion
//
// The standard frame for a window should supply the size and location that
// are “best” for the type of information shown in the window, taking into
// account the available display or displays. For example, the best width for
// a window that displays a word-processing document is the width of a page or
// the width of the display, whichever is smaller. The best height can be
// determined similarly. On return from this method, the [NSWindow.Zoom]
// method modifies the returned standard frame, if necessary, to fit on the
// current screen.
//
// See: https://developer.apple.com/documentation/AppKit/NSWindowDelegate/windowWillUseStandardFrame(_:defaultFrame:)
func (o NSWindowDelegateObject) WindowWillUseStandardFrameDefaultFrame(window INSWindow, newFrame corefoundation.CGRect) corefoundation.CGRect {
	rv := objc.Send[corefoundation.CGRect](o.ID, objc.Sel("windowWillUseStandardFrame:defaultFrame:"), window, newFrame)
	return rv
}

// Asks the delegate whether the specified window should zoom to the specified
// frame.
//
// window: The window being zoomed.
//
// newFrame: The rectangle to which the specified window is being zoomed.
//
// # Return Value
//
// true to allow `window`’s frame to become `newFrame`; otherwise, false.
//
// See: https://developer.apple.com/documentation/AppKit/NSWindowDelegate/windowShouldZoom(_:toFrame:)
func (o NSWindowDelegateObject) WindowShouldZoomToFrame(window INSWindow, newFrame corefoundation.CGRect) bool {
	rv := objc.Send[bool](o.ID, objc.Sel("windowShouldZoom:toFrame:"), window, newFrame)
	return rv
}

// Called to allow the delegate to modify the full-screen content size.
//
// window: The window to enter to full-screen mode.
//
// proposedSize: The proposed window size.
//
// # Return Value
//
// The window size to use when displaying content size.
//
// See: https://developer.apple.com/documentation/AppKit/NSWindowDelegate/window(_:willUseFullScreenContentSize:)
func (o NSWindowDelegateObject) WindowWillUseFullScreenContentSize(window INSWindow, proposedSize corefoundation.CGSize) corefoundation.CGSize {
	rv := objc.Send[corefoundation.CGSize](o.ID, objc.Sel("window:willUseFullScreenContentSize:"), window, proposedSize)
	return rv
}

// Returns the presentation options the window uses when transitioning to
// full-screen mode.
//
// window: The window to enter to full-screen mode.
//
// proposedOptions: The proposed options. See [NSApplication.PresentationOptions] for the
// possible values.
//
// # Return Value
//
// The options the window should use when transitioning to full-screen mode.
// These may be the same as the `proposedOptions` or may be modified.
//
// See: https://developer.apple.com/documentation/AppKit/NSWindowDelegate/window(_:willUseFullScreenPresentationOptions:)
//
// [NSApplication.PresentationOptions]: https://developer.apple.com/documentation/AppKit/NSApplication/PresentationOptions-swift.struct
func (o NSWindowDelegateObject) WindowWillUseFullScreenPresentationOptions(window INSWindow, proposedOptions NSApplicationPresentationOptions) NSApplicationPresentationOptions {
	rv := objc.Send[NSApplicationPresentationOptions](o.ID, objc.Sel("window:willUseFullScreenPresentationOptions:"), window, proposedOptions)
	return rv
}

// The window is about to enter full-screen mode.
//
// notification: A notification named [willEnterFullScreenNotification].
//
// See: https://developer.apple.com/documentation/AppKit/NSWindowDelegate/windowWillEnterFullScreen(_:)
//
// [willEnterFullScreenNotification]: https://developer.apple.com/documentation/AppKit/NSWindow/willEnterFullScreenNotification
func (o NSWindowDelegateObject) WindowWillEnterFullScreen(notification foundation.NSNotification) {
	objc.Send[struct{}](o.ID, objc.Sel("windowWillEnterFullScreen:"), notification)
}

// The window has entered full-screen mode.
//
// notification: A notification named [didEnterFullScreenNotification].
//
// See: https://developer.apple.com/documentation/AppKit/NSWindowDelegate/windowDidEnterFullScreen(_:)
//
// [didEnterFullScreenNotification]: https://developer.apple.com/documentation/AppKit/NSWindow/didEnterFullScreenNotification
func (o NSWindowDelegateObject) WindowDidEnterFullScreen(notification foundation.NSNotification) {
	objc.Send[struct{}](o.ID, objc.Sel("windowDidEnterFullScreen:"), notification)
}

// The window is about to exit full-screen mode.
//
// notification: A notification named [willExitFullScreenNotification].
//
// See: https://developer.apple.com/documentation/AppKit/NSWindowDelegate/windowWillExitFullScreen(_:)
//
// [willExitFullScreenNotification]: https://developer.apple.com/documentation/AppKit/NSWindow/willExitFullScreenNotification
func (o NSWindowDelegateObject) WindowWillExitFullScreen(notification foundation.NSNotification) {
	objc.Send[struct{}](o.ID, objc.Sel("windowWillExitFullScreen:"), notification)
}

// The window has left full-screen mode.
//
// notification: A notification named [didExitFullScreenNotification].
//
// See: https://developer.apple.com/documentation/AppKit/NSWindowDelegate/windowDidExitFullScreen(_:)
//
// [didExitFullScreenNotification]: https://developer.apple.com/documentation/AppKit/NSWindow/didExitFullScreenNotification
func (o NSWindowDelegateObject) WindowDidExitFullScreen(notification foundation.NSNotification) {
	objc.Send[struct{}](o.ID, objc.Sel("windowDidExitFullScreen:"), notification)
}

// Called when the window is about to enter full-screen mode.
//
// window: The window to enter full-screen mode.
//
// # Return Value
//
// An array of windows to use for the animation to full-screen mode for
// `window`; otherwise `nil`.
//
// # Discussion
//
// This method lets a window delegate customize the animation when the window
// is about to enter full-screen mode by providing a custom window or windows
// containing layers or other effects. If you don’t want to perform custom
// animation, you can omit the implementation of this method, or it can return
// `nil`.
//
// See: https://developer.apple.com/documentation/AppKit/NSWindowDelegate/customWindowsToEnterFullScreen(for:)
func (o NSWindowDelegateObject) CustomWindowsToEnterFullScreenForWindow(window INSWindow) []NSWindow {
	rv := objc.Send[[]objc.ID](o.ID, objc.Sel("customWindowsToEnterFullScreenForWindow:"), window)
	return objc.ConvertSlice(rv, func(id objc.ID) NSWindow {
		return NSWindowFromID(id)
	})
}

// Called when the window is about to enter full-screen mode.
//
// window: The window to enter full-screen mode.
//
// screen: The display screen on which the window will enter full-screen mode.
//
// # Return Value
//
// An array of windows to use for the animation to full-screen mode for
// `window`; otherwise `nil`.
//
// # Discussion
//
// This method lets a window delegate customize the animation when the window
// is about to enter full-screen mode by providing a custom window or windows
// containing layers or other effects. If you don’t want to perform custom
// animation, you can omit the implementation of this method, or it can return
// `nil`.
//
// # Special Considerations
//
// If this method and [CustomWindowsToEnterFullScreenForWindow] are both
// implemented, this method is called.
//
// See: https://developer.apple.com/documentation/AppKit/NSWindowDelegate/customWindowsToEnterFullScreen(for:on:)
func (o NSWindowDelegateObject) CustomWindowsToEnterFullScreenForWindowOnScreen(window INSWindow, screen INSScreen) []NSWindow {
	rv := objc.Send[[]objc.ID](o.ID, objc.Sel("customWindowsToEnterFullScreenForWindow:onScreen:"), window, screen)
	return objc.ConvertSlice(rv, func(id objc.ID) NSWindow {
		return NSWindowFromID(id)
	})
}

// This method is called to start the window animation into full-screen mode,
// including transitioning to a new space.
//
// window: The window to enter full-screen mode.
//
// duration: The duration of the presentation change.
//
// # Discussion
//
// You can implement this method to perform custom animation with the given
// duration to be in sync with the system animation.
//
// # Special Considerations
//
// This method is called only if [CustomWindowsToEnterFullScreenForWindow]
// returns non-`nil`.
//
// See: https://developer.apple.com/documentation/AppKit/NSWindowDelegate/window(_:startCustomAnimationToEnterFullScreenWithDuration:)
func (o NSWindowDelegateObject) WindowStartCustomAnimationToEnterFullScreenWithDuration(window INSWindow, duration foundation.NSTimeInterval) {
	objc.Send[struct{}](o.ID, objc.Sel("window:startCustomAnimationToEnterFullScreenWithDuration:"), window, duration)
}

// This method is called to start the window animation into full-screen mode,
// including transitioning to a new space.
//
// window: The window to enter full-screen mode.
//
// screen: The display screen on which the window will enter full-screen mode.
//
// duration: The duration of the presentation change.
//
// # Discussion
//
// You can implement this method to perform custom animation with the given
// duration to be in sync with the system animation.
//
// # Special Considerations
//
// This method is called only if [CustomWindowsToEnterFullScreenForWindow]
// returns non-`nil`. If
// [WindowStartCustomAnimationToEnterFullScreenWithDuration] and this method
// are both implemented, this method is called.
//
// See: https://developer.apple.com/documentation/AppKit/NSWindowDelegate/window(_:startCustomAnimationToEnterFullScreenOn:withDuration:)
func (o NSWindowDelegateObject) WindowStartCustomAnimationToEnterFullScreenOnScreenWithDuration(window INSWindow, screen INSScreen, duration foundation.NSTimeInterval) {
	objc.Send[struct{}](o.ID, objc.Sel("window:startCustomAnimationToEnterFullScreenOnScreen:withDuration:"), window, screen, duration)
}

// Called if the window failed to enter full-screen mode.
//
// window: The window that failed to enter to full-screen mode.
//
// # Discussion
//
// In some cases, the transition to enter full-screen mode can fail, due to
// being in the midst of handling some other animation or user gesture. This
// method indicates that there was an error, and you should clean up any work
// you may have done to prepare to enter full-screen mode.
//
// This message is sent whether or not the delegate indicated a custom
// animation by returning non-`nil` from
// [CustomWindowsToEnterFullScreenForWindow].
//
// See: https://developer.apple.com/documentation/AppKit/NSWindowDelegate/windowDidFailToEnterFullScreen(_:)
func (o NSWindowDelegateObject) WindowDidFailToEnterFullScreen(window INSWindow) {
	objc.Send[struct{}](o.ID, objc.Sel("windowDidFailToEnterFullScreen:"), window)
}

// Called when the window is about to exit full-screen mode.
//
// window: The window to exit full-screen mode.
//
// # Return Value
//
// An array of windows involved in the animation out of full-screen mode for
// `window`; otherwise `nil`.
//
// # Discussion
//
// This method lets the window delegate customize the animation when the
// window is about to exit full-screen mode by providing a custom window or
// windows containing layers or other effects. If an you do not want to
// perform custom animation, you can omit the implementation of this method,
// or it can return `nil`.
//
// See: https://developer.apple.com/documentation/AppKit/NSWindowDelegate/customWindowsToExitFullScreen(for:)
func (o NSWindowDelegateObject) CustomWindowsToExitFullScreenForWindow(window INSWindow) []NSWindow {
	rv := objc.Send[[]objc.ID](o.ID, objc.Sel("customWindowsToExitFullScreenForWindow:"), window)
	return objc.ConvertSlice(rv, func(id objc.ID) NSWindow {
		return NSWindowFromID(id)
	})
}

// This method is called to start the window animation out of full-screen
// mode, including transitioning back to the desktop space.
//
// window: The window to exit to full-screen mode.
//
// duration: The duration of the presentation change.
//
// # Discussion
//
// You can implement this method to perform custom animation with the given
// duration to be in sync with the system animation.
//
// # Special Considerations
//
// This method is called only if [CustomWindowsToExitFullScreenForWindow]
// returns non-`nil`.
//
// See: https://developer.apple.com/documentation/AppKit/NSWindowDelegate/window(_:startCustomAnimationToExitFullScreenWithDuration:)
func (o NSWindowDelegateObject) WindowStartCustomAnimationToExitFullScreenWithDuration(window INSWindow, duration foundation.NSTimeInterval) {
	objc.Send[struct{}](o.ID, objc.Sel("window:startCustomAnimationToExitFullScreenWithDuration:"), window, duration)
}

// Called if the window failed to exit full-screen mode.
//
// window: The window that failed to exit to full-screen mode.
//
// # Discussion
//
// In some cases, the transition to exit full-screen mode can fail, due to
// being in the midst of handling some other animation or user gesture. This
// method indicates that there was an error, and you should clean up any work
// you may have done to prepare to exit full-screen mode.
//
// This message is sent whether or not the delegate indicated a custom
// animation by returning non-`nil` from
// [CustomWindowsToExitFullScreenForWindow].
//
// See: https://developer.apple.com/documentation/AppKit/NSWindowDelegate/windowDidFailToExitFullScreen(_:)
func (o NSWindowDelegateObject) WindowDidFailToExitFullScreen(window INSWindow) {
	objc.Send[struct{}](o.ID, objc.Sel("windowDidFailToExitFullScreen:"), window)
}

// Tells the delegate that the window is about to move.
//
// notification: A notification named [willMoveNotification].
//
// # Discussion
//
// You can retrieve the [NSWindow] object in question by sending [object] to
// `notification`.
//
// See: https://developer.apple.com/documentation/AppKit/NSWindowDelegate/windowWillMove(_:)
//
// [willMoveNotification]: https://developer.apple.com/documentation/AppKit/NSWindow/willMoveNotification
// [object]: https://developer.apple.com/documentation/Foundation/NSNotification/object
func (o NSWindowDelegateObject) WindowWillMove(notification foundation.NSNotification) {
	objc.Send[struct{}](o.ID, objc.Sel("windowWillMove:"), notification)
}

// Tells the delegate that the window has moved.
//
// notification: A notification named [didMoveNotification].
//
// # Discussion
//
// You can retrieve the [NSWindow] object in question by sending [object] to
// `notification`.
//
// See: https://developer.apple.com/documentation/AppKit/NSWindowDelegate/windowDidMove(_:)
//
// [didMoveNotification]: https://developer.apple.com/documentation/AppKit/NSWindow/didMoveNotification
// [object]: https://developer.apple.com/documentation/Foundation/NSNotification/object
func (o NSWindowDelegateObject) WindowDidMove(notification foundation.NSNotification) {
	objc.Send[struct{}](o.ID, objc.Sel("windowDidMove:"), notification)
}

// Tells the delegate that the window has changed screens.
//
// notification: A notification named [didChangeScreenNotification].
//
// # Discussion
//
// You can retrieve the [NSWindow] object in question by sending [object] to
// `notification`.
//
// See: https://developer.apple.com/documentation/AppKit/NSWindowDelegate/windowDidChangeScreen(_:)
//
// [didChangeScreenNotification]: https://developer.apple.com/documentation/AppKit/NSWindow/didChangeScreenNotification
// [object]: https://developer.apple.com/documentation/Foundation/NSNotification/object
func (o NSWindowDelegateObject) WindowDidChangeScreen(notification foundation.NSNotification) {
	objc.Send[struct{}](o.ID, objc.Sel("windowDidChangeScreen:"), notification)
}

// Tells the delegate that the window has changed screen display profiles.
//
// notification: A notification named [didChangeScreenProfileNotification].
//
// # Discussion
//
// You can retrieve the [NSWindow] object in question by sending [object] to
// `notification`.
//
// If your app runs in macOS 10.7.3 or later, you should instead watch for the
// notification [NSWindowDidChangeBackingPropertiesNotification].
//
// See: https://developer.apple.com/documentation/AppKit/NSWindowDelegate/windowDidChangeScreenProfile(_:)
//
// [didChangeScreenProfileNotification]: https://developer.apple.com/documentation/AppKit/NSWindow/didChangeScreenProfileNotification
// [object]: https://developer.apple.com/documentation/Foundation/NSNotification/object
func (o NSWindowDelegateObject) WindowDidChangeScreenProfile(notification foundation.NSNotification) {
	objc.Send[struct{}](o.ID, objc.Sel("windowDidChangeScreenProfile:"), notification)
}

// Tells the delegate that the window backing properties changed.
//
// notification: A notification named [NSWindowDidChangeBackingPropertiesNotification].
//
// # Discussion
//
// You can retrieve the [NSWindow] object in question by sending [object] to
// `notification`.
//
// The notification [NSWindowDidChangeBackingPropertiesNotification] is posted
// in macOS 10.7.3 or later when a window’s backing scale factor or its
// color space changes. You should watch for this notification instead of
// [NSWindowDidChangeScreenProfileNotification] if your app runs on a system
// version on which the backing properties notification is available.
//
// Many apps won’t have the need to watch for this notification, but those
// that perform sophisticated color handling or manually manage their own
// cache of window-resolution or color-space-appropriate bitmapped images will
// find this notification useful as a prompt to invalidate caches or schedule
// other reassessment for the new resolution or color space. The
// notification’s `userInfo` dictionary specifies the window’s previous
// backing scale factor (retrieved with the
// key[NSBackingPropertyOldScaleFactorKey]) and color space (retrieved with
// the key [NSBackingPropertyOldColorSpaceKey]). You can compare these with
// the window’s new previous backing scale factor and color space at the
// time of the notification to determine which properties changed.
//
// See: https://developer.apple.com/documentation/AppKit/NSWindowDelegate/windowDidChangeBackingProperties(_:)
//
// [object]: https://developer.apple.com/documentation/Foundation/NSNotification/object
func (o NSWindowDelegateObject) WindowDidChangeBackingProperties(notification foundation.NSNotification) {
	objc.Send[struct{}](o.ID, objc.Sel("windowDidChangeBackingProperties:"), notification)
}

// Tells the delegate that the user has attempted to close a window or the
// window has received a [NSWindow.PerformClose] message.
//
// sender: The window being closed.
//
// # Return Value
//
// true to allow `sender` to be closed; otherwise, false.
//
// # Discussion
//
// This method may not always be called during window closing. Specifically,
// this method is not called when a user quits an application.
//
// See: https://developer.apple.com/documentation/AppKit/NSWindowDelegate/windowShouldClose(_:)
func (o NSWindowDelegateObject) WindowShouldClose(sender INSWindow) bool {
	rv := objc.Send[bool](o.ID, objc.Sel("windowShouldClose:"), sender)
	return rv
}

// Tells the delegate that the window is about to close.
//
// notification: A notification named [willCloseNotification].
//
// # Discussion
//
// You can retrieve the [NSWindow] object in question by sending [object] to
// `notification`.
//
// See: https://developer.apple.com/documentation/AppKit/NSWindowDelegate/windowWillClose(_:)
//
// [willCloseNotification]: https://developer.apple.com/documentation/AppKit/NSWindow/willCloseNotification
// [object]: https://developer.apple.com/documentation/Foundation/NSNotification/object
func (o NSWindowDelegateObject) WindowWillClose(notification foundation.NSNotification) {
	objc.Send[struct{}](o.ID, objc.Sel("windowWillClose:"), notification)
}

// Tells the delegate that the window has become the key window.
//
// notification: A notification named [didBecomeKeyNotification].
//
// # Discussion
//
// You can retrieve the window object in question by sending [object] to
// `notification`.
//
// See: https://developer.apple.com/documentation/AppKit/NSWindowDelegate/windowDidBecomeKey(_:)
//
// [didBecomeKeyNotification]: https://developer.apple.com/documentation/AppKit/NSWindow/didBecomeKeyNotification
// [object]: https://developer.apple.com/documentation/Foundation/NSNotification/object
func (o NSWindowDelegateObject) WindowDidBecomeKey(notification foundation.NSNotification) {
	objc.Send[struct{}](o.ID, objc.Sel("windowDidBecomeKey:"), notification)
}

// Tells the delegate that the window has resigned key window status.
//
// notification: A notification named [didResignKeyNotification].
//
// # Discussion
//
// You can retrieve the window object in question by sending [object] to
// `notification`.
//
// See: https://developer.apple.com/documentation/AppKit/NSWindowDelegate/windowDidResignKey(_:)
//
// [didResignKeyNotification]: https://developer.apple.com/documentation/AppKit/NSWindow/didResignKeyNotification
// [object]: https://developer.apple.com/documentation/Foundation/NSNotification/object
func (o NSWindowDelegateObject) WindowDidResignKey(notification foundation.NSNotification) {
	objc.Send[struct{}](o.ID, objc.Sel("windowDidResignKey:"), notification)
}

// Tells the delegate that the window has become main.
//
// notification: A notification named [didBecomeMainNotification].
//
// # Discussion
//
// You can retrieve the window object in question by sending [object] to
// `notification`.
//
// See: https://developer.apple.com/documentation/AppKit/NSWindowDelegate/windowDidBecomeMain(_:)
//
// [didBecomeMainNotification]: https://developer.apple.com/documentation/AppKit/NSWindow/didBecomeMainNotification
// [object]: https://developer.apple.com/documentation/Foundation/NSNotification/object
func (o NSWindowDelegateObject) WindowDidBecomeMain(notification foundation.NSNotification) {
	objc.Send[struct{}](o.ID, objc.Sel("windowDidBecomeMain:"), notification)
}

// Tells the delegate that the window has resigned main window status.
//
// notification: A notification named [didResignMainNotification].
//
// # Discussion
//
// You can retrieve the window object in question by sending [object] to
// `notification`.
//
// See: https://developer.apple.com/documentation/AppKit/NSWindowDelegate/windowDidResignMain(_:)
//
// [didResignMainNotification]: https://developer.apple.com/documentation/AppKit/NSWindow/didResignMainNotification
// [object]: https://developer.apple.com/documentation/Foundation/NSNotification/object
func (o NSWindowDelegateObject) WindowDidResignMain(notification foundation.NSNotification) {
	objc.Send[struct{}](o.ID, objc.Sel("windowDidResignMain:"), notification)
}

// Tells the delegate that the field editor for a text-displaying object has
// been requested.
//
// sender: The window requesting the field editor from the delegate.
//
// client: A text-displaying object to be associated with the field editor. If `nil`,
// the requested field editor is the default.
//
// # Return Value
//
// The field editor for `client`; returns `nil` when the delegate has no field
// editor to assign.
//
// See: https://developer.apple.com/documentation/AppKit/NSWindowDelegate/windowWillReturnFieldEditor(_:to:)
func (o NSWindowDelegateObject) WindowWillReturnFieldEditorToObject(sender INSWindow, client objectivec.IObject) objectivec.IObject {
	rv := objc.Send[objc.ID](o.ID, objc.Sel("windowWillReturnFieldEditor:toObject:"), sender, client)
	return objectivec.Object{ID: rv}
}

// Tells the delegate that the window received an [NSWindow.Update] message.
//
// notification: A notification named [didUpdateNotification]
//
// # Discussion
//
// You can retrieve the window object in question by sending [object] to
// `notification`.
//
// See: https://developer.apple.com/documentation/AppKit/NSWindowDelegate/windowDidUpdate(_:)
//
// [didUpdateNotification]: https://developer.apple.com/documentation/AppKit/NSWindow/didUpdateNotification
// [object]: https://developer.apple.com/documentation/Foundation/NSNotification/object
func (o NSWindowDelegateObject) WindowDidUpdate(notification foundation.NSNotification) {
	objc.Send[struct{}](o.ID, objc.Sel("windowDidUpdate:"), notification)
}

// Tells the delegate that the window has been exposed.
//
// notification: A notification named [didExposeNotification].
//
// # Discussion
//
// You can retrieve the window object in question by sending [object] to
// `notification`.
//
// See: https://developer.apple.com/documentation/AppKit/NSWindowDelegate/windowDidExpose(_:)
//
// [didExposeNotification]: https://developer.apple.com/documentation/AppKit/NSWindow/didExposeNotification
// [object]: https://developer.apple.com/documentation/Foundation/NSNotification/object
func (o NSWindowDelegateObject) WindowDidExpose(notification foundation.NSNotification) {
	objc.Send[struct{}](o.ID, objc.Sel("windowDidExpose:"), notification)
}

// Tells the delegate that the window changed its occlusion state.
//
// notification: An [didChangeOcclusionStateNotification] notification.
//
// See: https://developer.apple.com/documentation/AppKit/NSWindowDelegate/windowDidChangeOcclusionState(_:)
//
// [didChangeOcclusionStateNotification]: https://developer.apple.com/documentation/AppKit/NSWindow/didChangeOcclusionStateNotification
func (o NSWindowDelegateObject) WindowDidChangeOcclusionState(notification foundation.NSNotification) {
	objc.Send[struct{}](o.ID, objc.Sel("windowDidChangeOcclusionState:"), notification)
}

// Asks the delegate whether a user can drag the document icon from the
// window’s title bar.
//
// window: The window containing the document icon the user wants to drag.
//
// event: The left-mouse down event that triggered the dragging operation.
//
// dragImageLocation: The location of the origin of the document icon, in window coordinates,
// when the user started the dragging operation.
//
// pasteboard: The pasteboard containing the contents of the document, which the delegate
// can modify.
//
// # Return Value
//
// true to allow the drag to proceed; false to prevent it. Before turning no
// the delegate can implement its own dragging behavior as described below.
//
// # Discussion
//
// Implementing this method enables an application to customize the process of
// dragging the window’s document icon. The delegate can prohibit the drag
// by returning false. Before returning false, the delegate can implement its
// own dragging behavior using
// [drag(_:at:offset:event:pasteboard:source:slideBack:)].
//
// Alternatively, the delegate can enable a drag by returning true, for
// example, to override the default [NSWindow] behavior of prohibiting the
// drag of an edited document. In addition, the delegate can customize the
// pasteboard contents before returning true.
//
// See: https://developer.apple.com/documentation/AppKit/NSWindowDelegate/window(_:shouldDragDocumentWith:from:with:)
//
// [drag(_:at:offset:event:pasteboard:source:slideBack:)]: https://developer.apple.com/documentation/AppKit/NSWindow/drag(_:at:offset:event:pasteboard:source:slideBack:)
func (o NSWindowDelegateObject) WindowShouldDragDocumentWithEventFromWithPasteboard(window INSWindow, event INSEvent, dragImageLocation corefoundation.CGPoint, pasteboard INSPasteboard) bool {
	rv := objc.Send[bool](o.ID, objc.Sel("window:shouldDragDocumentWithEvent:from:withPasteboard:"), window, event, dragImageLocation, pasteboard)
	return rv
}

// Tells the delegate that the window’s undo manager has been requested.
// Returns the appropriate undo manager for the window.
//
// window: The window whose undo manager is being requested.
//
// # Return Value
//
// The appropriate undo manager for the specified window.
//
// # Discussion
//
// If this method is not implemented by the delegate, the window creates
// an[UndoManager] for `window`. Further, after a window creates its own undo
// manager, this method is never again called on the delegate.
//
// See: https://developer.apple.com/documentation/AppKit/NSWindowDelegate/windowWillReturnUndoManager(_:)
//
// [UndoManager]: https://developer.apple.com/documentation/Foundation/UndoManager
func (o NSWindowDelegateObject) WindowWillReturnUndoManager(window INSWindow) foundation.UndoManager {
	rv := objc.Send[objc.ID](o.ID, objc.Sel("windowWillReturnUndoManager:"), window)
	return foundation.NSUndoManagerFromID(rv)
}

// Asks the delegate whether the window displays the title pop-up menu in
// response to a Command-click or Control-click on its title.
//
// window: The window whose title the user Command-clicked or Control-clicked.
//
// menu: The menu the window will display, if allowed. By default, its items are the
// path components of the file represented by `window`.
//
// # Return Value
//
// true to allow the display of the title pop-up menu; false to prevent it.
//
// See: https://developer.apple.com/documentation/AppKit/NSWindowDelegate/window(_:shouldPopUpDocumentPathMenu:)
func (o NSWindowDelegateObject) WindowShouldPopUpDocumentPathMenu(window INSWindow, menu INSMenu) bool {
	rv := objc.Send[bool](o.ID, objc.Sel("window:shouldPopUpDocumentPathMenu:"), window, menu)
	return rv
}

// Tells the delegate the window is about to add its restorable state to a
// given archiver.
//
// window: The window adding its restorable state to an archive.
//
// state: The coder creating the archive.
//
// # Discussion
//
// This method is called during the window’s
// [NSResponder.EncodeRestorableStateWithCoder] method.
//
// See: https://developer.apple.com/documentation/AppKit/NSWindowDelegate/window(_:willEncodeRestorableState:)
func (o NSWindowDelegateObject) WindowWillEncodeRestorableState(window INSWindow, state foundation.INSCoder) {
	objc.Send[struct{}](o.ID, objc.Sel("window:willEncodeRestorableState:"), window, state)
}

// Tells the delegate the window is has extracted its restorable state from a
// given archiver.
//
// window: The window extracting its restorable state from an archive.
//
// state: The coder extracting the archive.
//
// # Discussion
//
// This method is called during the window’s
// [NSResponder.RestoreStateWithCoder] method.
//
// See: https://developer.apple.com/documentation/AppKit/NSWindowDelegate/window(_:didDecodeRestorableState:)
func (o NSWindowDelegateObject) WindowDidDecodeRestorableState(window INSWindow, state foundation.INSCoder) {
	objc.Send[struct{}](o.ID, objc.Sel("window:didDecodeRestorableState:"), window, state)
}

// Tells the delegate the window will resize for presentation during version
// browsing.
//
// window: The window being presented in a version browser.
//
// maxPreferredFrameSize: The maximum size the version browser would prefer the window to be.
//
// maxAllowedFrameSize: The maximum allowed size for the window (the full-screen frame minus the
// margins required to ensure the Versions controls are still visible).
//
// # Return Value
//
// The size that the window should be.
//
// # Discussion
//
// Windows entering the version browser will be resized to the size returned
// by this method. If either dimension of the returned size is larger than the
// `maxPreferredFrameSize`, the window will also be scaled down to ensure it
// fits properly in the version browser.
//
// If this method is not implemented, the version browser will use
// [WindowWillUseStandardFrameDefaultFrame] to determine the resulting window
// frame size.
//
// See: https://developer.apple.com/documentation/AppKit/NSWindowDelegate/window(_:willResizeForVersionBrowserWithMaxPreferredSize:maxAllowedSize:)
func (o NSWindowDelegateObject) WindowWillResizeForVersionBrowserWithMaxPreferredSizeMaxAllowedSize(window INSWindow, maxPreferredFrameSize corefoundation.CGSize, maxAllowedFrameSize corefoundation.CGSize) corefoundation.CGSize {
	rv := objc.Send[corefoundation.CGSize](o.ID, objc.Sel("window:willResizeForVersionBrowserWithMaxPreferredSize:maxAllowedSize:"), window, maxPreferredFrameSize, maxAllowedFrameSize)
	return rv
}

// Tells the delegate the window is about to enter version browsing.
//
// notification: An [willEnterVersionBrowserNotification] notification.
//
// See: https://developer.apple.com/documentation/AppKit/NSWindowDelegate/windowWillEnterVersionBrowser(_:)
//
// [willEnterVersionBrowserNotification]: https://developer.apple.com/documentation/AppKit/NSWindow/willEnterVersionBrowserNotification
func (o NSWindowDelegateObject) WindowWillEnterVersionBrowser(notification foundation.NSNotification) {
	objc.Send[struct{}](o.ID, objc.Sel("windowWillEnterVersionBrowser:"), notification)
}

// Tells the delegate that the window has entered version browsing.
//
// notification: An [didEnterVersionBrowserNotification] notification.
//
// See: https://developer.apple.com/documentation/AppKit/NSWindowDelegate/windowDidEnterVersionBrowser(_:)
//
// [didEnterVersionBrowserNotification]: https://developer.apple.com/documentation/AppKit/NSWindow/didEnterVersionBrowserNotification
func (o NSWindowDelegateObject) WindowDidEnterVersionBrowser(notification foundation.NSNotification) {
	objc.Send[struct{}](o.ID, objc.Sel("windowDidEnterVersionBrowser:"), notification)
}

// Tells the delegate that the window is about to leave version browsing.
//
// notification: An [willExitVersionBrowserNotification] notification.
//
// See: https://developer.apple.com/documentation/AppKit/NSWindowDelegate/windowWillExitVersionBrowser(_:)
//
// [willExitVersionBrowserNotification]: https://developer.apple.com/documentation/AppKit/NSWindow/willExitVersionBrowserNotification
func (o NSWindowDelegateObject) WindowWillExitVersionBrowser(notification foundation.NSNotification) {
	objc.Send[struct{}](o.ID, objc.Sel("windowWillExitVersionBrowser:"), notification)
}

// Tells the delegate that the window has left version browsing.
//
// notification: An [didExitVersionBrowserNotification] notification.
//
// See: https://developer.apple.com/documentation/AppKit/NSWindowDelegate/windowDidExitVersionBrowser(_:)
//
// [didExitVersionBrowserNotification]: https://developer.apple.com/documentation/AppKit/NSWindow/didExitVersionBrowserNotification
func (o NSWindowDelegateObject) WindowDidExitVersionBrowser(notification foundation.NSNotification) {
	objc.Send[struct{}](o.ID, objc.Sel("windowDidExitVersionBrowser:"), notification)
}

// A collection of Preview-representable activity items, used for sharing and
// collaboration.
//
// See: https://developer.apple.com/documentation/AppKit/NSWindowDelegate/previewRepresentableActivityItems(for:)
func (o NSWindowDelegateObject) PreviewRepresentableActivityItemsForWindow(window INSWindow) []objectivec.IObject {
	rv := objc.Send[[]objc.ID](o.ID, objc.Sel("previewRepresentableActivityItemsForWindow:"), window)
	return objc.ConvertSlice(rv, func(id objc.ID) objectivec.IObject {
		return objectivec.Object{ID: id}
	})
}

// Method called to get the window to share once sharing is confirmed, after a
// request is initiated by
// requestSharingOfWindowUsingPreview:title:completionHandler:. Implement this
// on the delegate of the requesting window
//
// See: https://developer.apple.com/documentation/AppKit/NSWindowDelegate/windowForSharingRequest(from:)
func (o NSWindowDelegateObject) WindowForSharingRequestFromWindow(window INSWindow) INSWindow {
	rv := objc.Send[objc.ID](o.ID, objc.Sel("windowForSharingRequestFromWindow:"), window)
	return NSWindowFromID(rv)
}

// NSWindowDelegateConfig holds optional typed callbacks for [NSWindowDelegate] methods.
// Set non-nil fields to register the corresponding Objective-C delegate method.
// Methods with nil callbacks are not registered, so [NSObject.RespondsToSelector]
// returns false for them — matching the Objective-C delegate pattern exactly.
//
// See [Apple Documentation] for protocol details.
//
// [Apple Documentation]: https://developer.apple.com/documentation/appkit/nswindowdelegate
type NSWindowDelegateConfig struct {

	// Managing Sheets
	// WillBeginSheet — Notifies the delegate that the window is about to open a sheet.
	WillBeginSheet func(notification foundation.NSNotification)
	// DidEndSheet — Tells the delegate that the window has closed a sheet.
	DidEndSheet func(notification foundation.NSNotification)

	// Sizing Windows
	// DidResize — Tells the delegate that the window has been resized.
	DidResize func(notification foundation.NSNotification)
	// WillStartLiveResize — Tells the delegate that the window is about to be live resized.
	WillStartLiveResize func(notification foundation.NSNotification)
	// DidEndLiveResize — Tells the delegate that a live resize operation on the window has ended.
	DidEndLiveResize func(notification foundation.NSNotification)

	// Minimizing Windows
	// WillMiniaturize — Tells the delegate that the window is about to be minimized.
	WillMiniaturize func(notification foundation.NSNotification)
	// DidMiniaturize — Tells the delegate that the window has been minimized.
	DidMiniaturize func(notification foundation.NSNotification)
	// DidDeminiaturize — Tells the delegate that the window has been deminimized.
	DidDeminiaturize func(notification foundation.NSNotification)

	// Managing Full-Screen Presentation
	// WillUseFullScreenPresentationOptions — Returns the presentation options the window uses when transitioning to full-screen mode.
	WillUseFullScreenPresentationOptions func(window NSWindow, proposedOptions NSApplicationPresentationOptions) NSApplicationPresentationOptions
	// WillEnterFullScreen — The window is about to enter full-screen mode.
	WillEnterFullScreen func(notification foundation.NSNotification)
	// DidEnterFullScreen — The window has entered full-screen mode.
	DidEnterFullScreen func(notification foundation.NSNotification)
	// WillExitFullScreen — The window is about to exit full-screen mode.
	WillExitFullScreen func(notification foundation.NSNotification)
	// DidExitFullScreen — The window has left full-screen mode.
	DidExitFullScreen func(notification foundation.NSNotification)

	// Custom Full-Screen Presentation Animations
	// StartCustomAnimationToEnterFullScreenWithDuration — This method is called to start the window animation into full-screen mode, including transitioning to a new space.
	StartCustomAnimationToEnterFullScreenWithDuration func(window NSWindow, duration foundation.NSTimeInterval)
	// DidFailToEnterFullScreen — Called if the window failed to enter full-screen mode.
	DidFailToEnterFullScreen func(window NSWindow)
	// StartCustomAnimationToExitFullScreenWithDuration — This method is called to start the window animation out of full-screen mode, including transitioning back to the desktop space.
	StartCustomAnimationToExitFullScreenWithDuration func(window NSWindow, duration foundation.NSTimeInterval)
	// DidFailToExitFullScreen — Called if the window failed to exit full-screen mode.
	DidFailToExitFullScreen func(window NSWindow)

	// Moving Windows
	// WillMove — Tells the delegate that the window is about to move.
	WillMove func(notification foundation.NSNotification)
	// DidMove — Tells the delegate that the window has moved.
	DidMove func(notification foundation.NSNotification)
	// DidChangeScreen — Tells the delegate that the window has changed screens.
	DidChangeScreen func(notification foundation.NSNotification)
	// DidChangeScreenProfile — Tells the delegate that the window has changed screen display profiles.
	DidChangeScreenProfile func(notification foundation.NSNotification)
	// DidChangeBackingProperties — Tells the delegate that the window backing properties changed.
	DidChangeBackingProperties func(notification foundation.NSNotification)

	// Closing Windows
	// ShouldClose — Tells the delegate that the user has attempted to close a window or the window has received a [performClose(_:)](<https://developer.apple.com/documentation/AppKit/NSWindow/performClose(_:)>) message.
	ShouldClose func(sender NSWindow) bool
	// WillClose — Tells the delegate that the window is about to close.
	WillClose func(notification foundation.NSNotification)

	// Managing Key Status
	// DidBecomeKey — Tells the delegate that the window has become the key window.
	DidBecomeKey func(notification foundation.NSNotification)
	// DidResignKey — Tells the delegate that the window has resigned key window status.
	DidResignKey func(notification foundation.NSNotification)

	// Managing Main Status
	// DidBecomeMain — Tells the delegate that the window has become main.
	DidBecomeMain func(notification foundation.NSNotification)
	// DidResignMain — Tells the delegate that the window has resigned main window status.
	DidResignMain func(notification foundation.NSNotification)

	// Updating Windows
	// DidUpdate — Tells the delegate that the window received an [update()](<https://developer.apple.com/documentation/AppKit/NSWindow/update()>) message.
	DidUpdate func(notification foundation.NSNotification)

	// Exposing Windows
	// DidExpose — Tells the delegate that the window has been exposed.
	DidExpose func(notification foundation.NSNotification)

	// Managing Occlusion State
	// DidChangeOcclusionState — Tells the delegate that the window changed its occlusion state.
	DidChangeOcclusionState func(notification foundation.NSNotification)

	// Getting the Undo Manager
	// WillReturnUndoManager — Tells the delegate that the window’s undo manager has been requested. Returns the appropriate undo manager for the window.
	WillReturnUndoManager func(window NSWindow) foundation.NSUndoManager

	// Managing Titles
	// ShouldPopUpDocumentPathMenu — Asks the delegate whether the window displays the title pop-up menu in response to a Command-click or Control-click on its title.
	ShouldPopUpDocumentPathMenu func(window NSWindow, menu NSMenu) bool

	// Managing Restorable State
	// WillEncodeRestorableState — Tells the delegate the window is about to add its restorable state to a given archiver.
	WillEncodeRestorableState func(window NSWindow, state foundation.INSCoder)
	// DidDecodeRestorableState — Tells the delegate the window is has extracted its restorable state from a given archiver.
	DidDecodeRestorableState func(window NSWindow, state foundation.INSCoder)

	// Managing Presentation in Version Browsers
	// WillEnterVersionBrowser — Tells the delegate the window is about to enter version browsing.
	WillEnterVersionBrowser func(notification foundation.NSNotification)
	// DidEnterVersionBrowser — Tells the delegate that the window has entered version browsing.
	DidEnterVersionBrowser func(notification foundation.NSNotification)
	// WillExitVersionBrowser — Tells the delegate that the window is about to leave version browsing.
	WillExitVersionBrowser func(notification foundation.NSNotification)
	// DidExitVersionBrowser — Tells the delegate that the window has left version browsing.
	DidExitVersionBrowser func(notification foundation.NSNotification)

	// Other Methods
	// StartCustomAnimationToEnterFullScreenOnScreenWithDuration — This method is called to start the window animation into full-screen mode, including transitioning to a new space.
	StartCustomAnimationToEnterFullScreenOnScreenWithDuration func(window NSWindow, screen NSScreen, duration foundation.NSTimeInterval)
	// ForSharingRequestFromWindow — Method called to get the window to share once sharing is confirmed, after a request is initiated by requestSharingOfWindowUsingPreview:title:completionHandler:. Implement this on the delegate of the requesting window
	ForSharingRequestFromWindow func(window NSWindow) NSWindow
}

// NewNSWindowDelegate creates an Objective-C object implementing the [NSWindowDelegate] protocol.
//
// The object implements only the methods set in config, so
// [NSObject.RespondsToSelector] reports optional delegate methods
// accurately. Objects with the same set of methods share one Objective-C
// class, registered on first use, so creating many of them costs no
// class or callback registration. The caller owns the returned object;
// config is dropped when it deallocates.
//
// The returned [NSWindowDelegateObject] satisfies the [NSWindowDelegate] interface
// and can be passed directly to SetDelegate and similar methods.
//
// See [Apple Documentation] for protocol details.
//
// [Apple Documentation]: https://developer.apple.com/documentation/appkit/nswindowdelegate
func NewNSWindowDelegate(config NSWindowDelegateConfig) NSWindowDelegateObject {
	instance, err := delegateClassNSWindowDelegate.New(&config, []bool{
		config.WillBeginSheet != nil,
		config.DidEndSheet != nil,
		config.DidResize != nil,
		config.WillStartLiveResize != nil,
		config.DidEndLiveResize != nil,
		config.WillMiniaturize != nil,
		config.DidMiniaturize != nil,
		config.DidDeminiaturize != nil,
		config.WillUseFullScreenPresentationOptions != nil,
		config.WillEnterFullScreen != nil,
		config.DidEnterFullScreen != nil,
		config.WillExitFullScreen != nil,
		config.DidExitFullScreen != nil,
		config.StartCustomAnimationToEnterFullScreenWithDuration != nil,
		config.StartCustomAnimationToEnterFullScreenOnScreenWithDuration != nil,
		config.DidFailToEnterFullScreen != nil,
		config.StartCustomAnimationToExitFullScreenWithDuration != nil,
		config.DidFailToExitFullScreen != nil,
		config.WillMove != nil,
		config.DidMove != nil,
		config.DidChangeScreen != nil,
		config.DidChangeScreenProfile != nil,
		config.DidChangeBackingProperties != nil,
		config.ShouldClose != nil,
		config.WillClose != nil,
		config.DidBecomeKey != nil,
		config.DidResignKey != nil,
		config.DidBecomeMain != nil,
		config.DidResignMain != nil,
		config.DidUpdate != nil,
		config.DidExpose != nil,
		config.DidChangeOcclusionState != nil,
		config.WillReturnUndoManager != nil,
		config.ShouldPopUpDocumentPathMenu != nil,
		config.WillEncodeRestorableState != nil,
		config.DidDecodeRestorableState != nil,
		config.WillEnterVersionBrowser != nil,
		config.DidEnterVersionBrowser != nil,
		config.WillExitVersionBrowser != nil,
		config.DidExitVersionBrowser != nil,
		config.ForSharingRequestFromWindow != nil,
	})
	if err != nil {
		panic(fmt.Sprintf("NewNSWindowDelegate: %v", err))
	}
	return NSWindowDelegateObjectFromID(instance)
}

// delegateClassNSWindowDelegate holds the Objective-C classes behind
// [NewNSWindowDelegate]. Its methods are shared by every object and find the
// object's [NSWindowDelegateConfig] with [objc.DelegateConfig].
var delegateClassNSWindowDelegate = objc.NewDelegateClass("NSWindowDelegate",
	objc.DelegateMethod{
		Selector: "windowWillBeginSheet:",
		Fn: func(self objc.ID, _cmd objc.SEL, notificationID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSWindowDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.WillBeginSheet == nil {
				return
			}
			fn := _delegateConfig.WillBeginSheet
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSWindowDelegate", "windowWillBeginSheet:")
				}
			}()
			notification := foundation.NSNotificationFromID(notificationID)
			fn(notification)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "windowDidEndSheet:",
		Fn: func(self objc.ID, _cmd objc.SEL, notificationID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSWindowDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.DidEndSheet == nil {
				return
			}
			fn := _delegateConfig.DidEndSheet
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSWindowDelegate", "windowDidEndSheet:")
				}
			}()
			notification := foundation.NSNotificationFromID(notificationID)
			fn(notification)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "windowDidResize:",
		Fn: func(self objc.ID, _cmd objc.SEL, notificationID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSWindowDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.DidResize == nil {
				return
			}
			fn := _delegateConfig.DidResize
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSWindowDelegate", "windowDidResize:")
				}
			}()
			notification := foundation.NSNotificationFromID(notificationID)
			fn(notification)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "windowWillStartLiveResize:",
		Fn: func(self objc.ID, _cmd objc.SEL, notificationID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSWindowDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.WillStartLiveResize == nil {
				return
			}
			fn := _delegateConfig.WillStartLiveResize
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSWindowDelegate", "windowWillStartLiveResize:")
				}
			}()
			notification := foundation.NSNotificationFromID(notificationID)
			fn(notification)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "windowDidEndLiveResize:",
		Fn: func(self objc.ID, _cmd objc.SEL, notificationID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSWindowDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.DidEndLiveResize == nil {
				return
			}
			fn := _delegateConfig.DidEndLiveResize
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSWindowDelegate", "windowDidEndLiveResize:")
				}
			}()
			notification := foundation.NSNotificationFromID(notificationID)
			fn(notification)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "windowWillMiniaturize:",
		Fn: func(self objc.ID, _cmd objc.SEL, notificationID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSWindowDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.WillMiniaturize == nil {
				return
			}
			fn := _delegateConfig.WillMiniaturize
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSWindowDelegate", "windowWillMiniaturize:")
				}
			}()
			notification := foundation.NSNotificationFromID(notificationID)
			fn(notification)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "windowDidMiniaturize:",
		Fn: func(self objc.ID, _cmd objc.SEL, notificationID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSWindowDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.DidMiniaturize == nil {
				return
			}
			fn := _delegateConfig.DidMiniaturize
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSWindowDelegate", "windowDidMiniaturize:")
				}
			}()
			notification := foundation.NSNotificationFromID(notificationID)
			fn(notification)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "windowDidDeminiaturize:",
		Fn: func(self objc.ID, _cmd objc.SEL, notificationID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSWindowDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.DidDeminiaturize == nil {
				return
			}
			fn := _delegateConfig.DidDeminiaturize
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSWindowDelegate", "windowDidDeminiaturize:")
				}
			}()
			notification := foundation.NSNotificationFromID(notificationID)
			fn(notification)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "window:willUseFullScreenPresentationOptions:",
		Fn: func(self objc.ID, _cmd objc.SEL, windowID objc.ID, proposedOptions NSApplicationPresentationOptions) (_delegateResult NSApplicationPresentationOptions) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSWindowDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.WillUseFullScreenPresentationOptions == nil {
				return
			}
			fn := _delegateConfig.WillUseFullScreenPresentationOptions
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSWindowDelegate", "window:willUseFullScreenPresentationOptions:")
				}
			}()
			window := NSWindowFromID(windowID)
			_delegateResult = fn(window, proposedOptions)
			_delegateDone = true
			return _delegateResult
		},
	},
	objc.DelegateMethod{
		Selector: "windowWillEnterFullScreen:",
		Fn: func(self objc.ID, _cmd objc.SEL, notificationID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSWindowDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.WillEnterFullScreen == nil {
				return
			}
			fn := _delegateConfig.WillEnterFullScreen
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSWindowDelegate", "windowWillEnterFullScreen:")
				}
			}()
			notification := foundation.NSNotificationFromID(notificationID)
			fn(notification)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "windowDidEnterFullScreen:",
		Fn: func(self objc.ID, _cmd objc.SEL, notificationID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSWindowDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.DidEnterFullScreen == nil {
				return
			}
			fn := _delegateConfig.DidEnterFullScreen
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSWindowDelegate", "windowDidEnterFullScreen:")
				}
			}()
			notification := foundation.NSNotificationFromID(notificationID)
			fn(notification)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "windowWillExitFullScreen:",
		Fn: func(self objc.ID, _cmd objc.SEL, notificationID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSWindowDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.WillExitFullScreen == nil {
				return
			}
			fn := _delegateConfig.WillExitFullScreen
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSWindowDelegate", "windowWillExitFullScreen:")
				}
			}()
			notification := foundation.NSNotificationFromID(notificationID)
			fn(notification)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "windowDidExitFullScreen:",
		Fn: func(self objc.ID, _cmd objc.SEL, notificationID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSWindowDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.DidExitFullScreen == nil {
				return
			}
			fn := _delegateConfig.DidExitFullScreen
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSWindowDelegate", "windowDidExitFullScreen:")
				}
			}()
			notification := foundation.NSNotificationFromID(notificationID)
			fn(notification)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "window:startCustomAnimationToEnterFullScreenWithDuration:",
		Fn: func(self objc.ID, _cmd objc.SEL, windowID objc.ID, duration foundation.NSTimeInterval) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSWindowDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.StartCustomAnimationToEnterFullScreenWithDuration == nil {
				return
			}
			fn := _delegateConfig.StartCustomAnimationToEnterFullScreenWithDuration
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSWindowDelegate", "window:startCustomAnimationToEnterFullScreenWithDuration:")
				}
			}()
			window := NSWindowFromID(windowID)
			fn(window, duration)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "window:startCustomAnimationToEnterFullScreenOnScreen:withDuration:",
		Fn: func(self objc.ID, _cmd objc.SEL, windowID objc.ID, screenID objc.ID, duration foundation.NSTimeInterval) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSWindowDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.StartCustomAnimationToEnterFullScreenOnScreenWithDuration == nil {
				return
			}
			fn := _delegateConfig.StartCustomAnimationToEnterFullScreenOnScreenWithDuration
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSWindowDelegate", "window:startCustomAnimationToEnterFullScreenOnScreen:withDuration:")
				}
			}()
			window := NSWindowFromID(windowID)
			screen := NSScreenFromID(screenID)
			fn(window, screen, duration)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "windowDidFailToEnterFullScreen:",
		Fn: func(self objc.ID, _cmd objc.SEL, windowID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSWindowDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.DidFailToEnterFullScreen == nil {
				return
			}
			fn := _delegateConfig.DidFailToEnterFullScreen
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSWindowDelegate", "windowDidFailToEnterFullScreen:")
				}
			}()
			window := NSWindowFromID(windowID)
			fn(window)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "window:startCustomAnimationToExitFullScreenWithDuration:",
		Fn: func(self objc.ID, _cmd objc.SEL, windowID objc.ID, duration foundation.NSTimeInterval) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSWindowDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.StartCustomAnimationToExitFullScreenWithDuration == nil {
				return
			}
			fn := _delegateConfig.StartCustomAnimationToExitFullScreenWithDuration
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSWindowDelegate", "window:startCustomAnimationToExitFullScreenWithDuration:")
				}
			}()
			window := NSWindowFromID(windowID)
			fn(window, duration)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "windowDidFailToExitFullScreen:",
		Fn: func(self objc.ID, _cmd objc.SEL, windowID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSWindowDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.DidFailToExitFullScreen == nil {
				return
			}
			fn := _delegateConfig.DidFailToExitFullScreen
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSWindowDelegate", "windowDidFailToExitFullScreen:")
				}
			}()
			window := NSWindowFromID(windowID)
			fn(window)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "windowWillMove:",
		Fn: func(self objc.ID, _cmd objc.SEL, notificationID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSWindowDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.WillMove == nil {
				return
			}
			fn := _delegateConfig.WillMove
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSWindowDelegate", "windowWillMove:")
				}
			}()
			notification := foundation.NSNotificationFromID(notificationID)
			fn(notification)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "windowDidMove:",
		Fn: func(self objc.ID, _cmd objc.SEL, notificationID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSWindowDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.DidMove == nil {
				return
			}
			fn := _delegateConfig.DidMove
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSWindowDelegate", "windowDidMove:")
				}
			}()
			notification := foundation.NSNotificationFromID(notificationID)
			fn(notification)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "windowDidChangeScreen:",
		Fn: func(self objc.ID, _cmd objc.SEL, notificationID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSWindowDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.DidChangeScreen == nil {
				return
			}
			fn := _delegateConfig.DidChangeScreen
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSWindowDelegate", "windowDidChangeScreen:")
				}
			}()
			notification := foundation.NSNotificationFromID(notificationID)
			fn(notification)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "windowDidChangeScreenProfile:",
		Fn: func(self objc.ID, _cmd objc.SEL, notificationID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSWindowDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.DidChangeScreenProfile == nil {
				return
			}
			fn := _delegateConfig.DidChangeScreenProfile
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSWindowDelegate", "windowDidChangeScreenProfile:")
				}
			}()
			notification := foundation.NSNotificationFromID(notificationID)
			fn(notification)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "windowDidChangeBackingProperties:",
		Fn: func(self objc.ID, _cmd objc.SEL, notificationID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSWindowDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.DidChangeBackingProperties == nil {
				return
			}
			fn := _delegateConfig.DidChangeBackingProperties
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSWindowDelegate", "windowDidChangeBackingProperties:")
				}
			}()
			notification := foundation.NSNotificationFromID(notificationID)
			fn(notification)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "windowShouldClose:",
		Fn: func(self objc.ID, _cmd objc.SEL, senderID objc.ID) (_delegateResult bool) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSWindowDelegateConfig)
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
					objc.NoteDelegatePanic("NSWindowDelegate", "windowShouldClose:")
				}
			}()
			sender := NSWindowFromID(senderID)
			_delegateResult = fn(sender)
			_delegateDone = true
			return _delegateResult
		},
	},
	objc.DelegateMethod{
		Selector: "windowWillClose:",
		Fn: func(self objc.ID, _cmd objc.SEL, notificationID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSWindowDelegateConfig)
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
					objc.NoteDelegatePanic("NSWindowDelegate", "windowWillClose:")
				}
			}()
			notification := foundation.NSNotificationFromID(notificationID)
			fn(notification)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "windowDidBecomeKey:",
		Fn: func(self objc.ID, _cmd objc.SEL, notificationID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSWindowDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.DidBecomeKey == nil {
				return
			}
			fn := _delegateConfig.DidBecomeKey
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSWindowDelegate", "windowDidBecomeKey:")
				}
			}()
			notification := foundation.NSNotificationFromID(notificationID)
			fn(notification)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "windowDidResignKey:",
		Fn: func(self objc.ID, _cmd objc.SEL, notificationID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSWindowDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.DidResignKey == nil {
				return
			}
			fn := _delegateConfig.DidResignKey
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSWindowDelegate", "windowDidResignKey:")
				}
			}()
			notification := foundation.NSNotificationFromID(notificationID)
			fn(notification)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "windowDidBecomeMain:",
		Fn: func(self objc.ID, _cmd objc.SEL, notificationID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSWindowDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.DidBecomeMain == nil {
				return
			}
			fn := _delegateConfig.DidBecomeMain
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSWindowDelegate", "windowDidBecomeMain:")
				}
			}()
			notification := foundation.NSNotificationFromID(notificationID)
			fn(notification)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "windowDidResignMain:",
		Fn: func(self objc.ID, _cmd objc.SEL, notificationID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSWindowDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.DidResignMain == nil {
				return
			}
			fn := _delegateConfig.DidResignMain
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSWindowDelegate", "windowDidResignMain:")
				}
			}()
			notification := foundation.NSNotificationFromID(notificationID)
			fn(notification)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "windowDidUpdate:",
		Fn: func(self objc.ID, _cmd objc.SEL, notificationID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSWindowDelegateConfig)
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
					objc.NoteDelegatePanic("NSWindowDelegate", "windowDidUpdate:")
				}
			}()
			notification := foundation.NSNotificationFromID(notificationID)
			fn(notification)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "windowDidExpose:",
		Fn: func(self objc.ID, _cmd objc.SEL, notificationID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSWindowDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.DidExpose == nil {
				return
			}
			fn := _delegateConfig.DidExpose
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSWindowDelegate", "windowDidExpose:")
				}
			}()
			notification := foundation.NSNotificationFromID(notificationID)
			fn(notification)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "windowDidChangeOcclusionState:",
		Fn: func(self objc.ID, _cmd objc.SEL, notificationID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSWindowDelegateConfig)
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
					objc.NoteDelegatePanic("NSWindowDelegate", "windowDidChangeOcclusionState:")
				}
			}()
			notification := foundation.NSNotificationFromID(notificationID)
			fn(notification)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "windowWillReturnUndoManager:",
		Fn: func(self objc.ID, _cmd objc.SEL, windowID objc.ID) (_delegateResult objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSWindowDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.WillReturnUndoManager == nil {
				return
			}
			fn := _delegateConfig.WillReturnUndoManager
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSWindowDelegate", "windowWillReturnUndoManager:")
				}
			}()
			window := NSWindowFromID(windowID)
			_delegateResult = fn(window).GetID()
			_delegateDone = true
			return _delegateResult
		},
	},
	objc.DelegateMethod{
		Selector: "window:shouldPopUpDocumentPathMenu:",
		Fn: func(self objc.ID, _cmd objc.SEL, windowID objc.ID, menuID objc.ID) (_delegateResult bool) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSWindowDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.ShouldPopUpDocumentPathMenu == nil {
				return
			}
			fn := _delegateConfig.ShouldPopUpDocumentPathMenu
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSWindowDelegate", "window:shouldPopUpDocumentPathMenu:")
				}
			}()
			window := NSWindowFromID(windowID)
			menu := NSMenuFromID(menuID)
			_delegateResult = fn(window, menu)
			_delegateDone = true
			return _delegateResult
		},
	},
	objc.DelegateMethod{
		Selector: "window:willEncodeRestorableState:",
		Fn: func(self objc.ID, _cmd objc.SEL, windowID objc.ID, stateID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSWindowDelegateConfig)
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
					objc.NoteDelegatePanic("NSWindowDelegate", "window:willEncodeRestorableState:")
				}
			}()
			window := NSWindowFromID(windowID)
			state := foundation.NSCoderFromID(stateID)
			fn(window, state)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "window:didDecodeRestorableState:",
		Fn: func(self objc.ID, _cmd objc.SEL, windowID objc.ID, stateID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSWindowDelegateConfig)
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
					objc.NoteDelegatePanic("NSWindowDelegate", "window:didDecodeRestorableState:")
				}
			}()
			window := NSWindowFromID(windowID)
			state := foundation.NSCoderFromID(stateID)
			fn(window, state)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "windowWillEnterVersionBrowser:",
		Fn: func(self objc.ID, _cmd objc.SEL, notificationID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSWindowDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.WillEnterVersionBrowser == nil {
				return
			}
			fn := _delegateConfig.WillEnterVersionBrowser
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSWindowDelegate", "windowWillEnterVersionBrowser:")
				}
			}()
			notification := foundation.NSNotificationFromID(notificationID)
			fn(notification)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "windowDidEnterVersionBrowser:",
		Fn: func(self objc.ID, _cmd objc.SEL, notificationID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSWindowDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.DidEnterVersionBrowser == nil {
				return
			}
			fn := _delegateConfig.DidEnterVersionBrowser
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSWindowDelegate", "windowDidEnterVersionBrowser:")
				}
			}()
			notification := foundation.NSNotificationFromID(notificationID)
			fn(notification)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "windowWillExitVersionBrowser:",
		Fn: func(self objc.ID, _cmd objc.SEL, notificationID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSWindowDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.WillExitVersionBrowser == nil {
				return
			}
			fn := _delegateConfig.WillExitVersionBrowser
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSWindowDelegate", "windowWillExitVersionBrowser:")
				}
			}()
			notification := foundation.NSNotificationFromID(notificationID)
			fn(notification)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "windowDidExitVersionBrowser:",
		Fn: func(self objc.ID, _cmd objc.SEL, notificationID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSWindowDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.DidExitVersionBrowser == nil {
				return
			}
			fn := _delegateConfig.DidExitVersionBrowser
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSWindowDelegate", "windowDidExitVersionBrowser:")
				}
			}()
			notification := foundation.NSNotificationFromID(notificationID)
			fn(notification)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "windowForSharingRequestFromWindow:",
		Fn: func(self objc.ID, _cmd objc.SEL, windowID objc.ID) (_delegateResult objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSWindowDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.ForSharingRequestFromWindow == nil {
				return
			}
			fn := _delegateConfig.ForSharingRequestFromWindow
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSWindowDelegate", "windowForSharingRequestFromWindow:")
				}
			}()
			window := NSWindowFromID(windowID)
			_delegateResult = fn(window).GetID()
			_delegateDone = true
			return _delegateResult
		},
	},
)
