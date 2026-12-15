// Code generated from Apple documentation for AppKit. DO NOT EDIT.

package appkit

import (
	"github.com/ebitengine/purego"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
)

var (
	// NSApplicationDidChangeSafeVisibleFrameNotification is posted when the
	// application's safe visible frame (accounting for notch, menu bar, or Dock)
	// changes. Introduced in macOS 26. Empty on earlier macOS releases.
	NSApplicationDidChangeSafeVisibleFrameNotification foundation.NSNotificationName
	// ApplicationDidChangeSafeVisibleFrameNotification is an alias for
	// [NSApplicationDidChangeSafeVisibleFrameNotification] matching the
	// stripped-prefix naming of other notification globals in this package.
	ApplicationDidChangeSafeVisibleFrameNotification foundation.NSNotificationName
)

func init() {
	handle := frameworkHandle
	if handle == 0 {
		h, err := purego.Dlopen("/System/Library/Frameworks/AppKit.framework/AppKit", purego.RTLD_LAZY|purego.RTLD_GLOBAL)
		if err != nil || h == 0 {
			return
		}
		handle = h
	}
	if ptr, err := purego.Dlsym(handle, "NSApplicationDidChangeSafeVisibleFrameNotification"); err == nil && ptr != 0 {
		if nsStringID := objc.IDValueAt(ptr); nsStringID != 0 {
			if cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String")); cstr != nil {
				name := foundation.NSNotificationName(objc.GoString(cstr))
				NSApplicationDidChangeSafeVisibleFrameNotification = name
				ApplicationDidChangeSafeVisibleFrameNotification = name
			}
		}
	}
}
