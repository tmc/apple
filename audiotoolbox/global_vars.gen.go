// Code generated from Apple documentation. DO NOT EDIT.

package audiotoolbox

import (
	"github.com/ebitengine/purego"
	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/objc"
)

var (
	// See: https://developer.apple.com/documentation/AudioToolbox/kAudioComponentInstanceInvalidationNotification
	KAudioComponentInstanceInvalidationNotification string
	// KAudioComponentInstanceInvalidationNotificationRef is the borrowed native CFStringRef for [KAudioComponentInstanceInvalidationNotification].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KAudioComponentInstanceInvalidationNotificationRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/AudioToolbox/kAudioComponentRegistrationsChangedNotification
	KAudioComponentRegistrationsChangedNotification string
	// KAudioComponentRegistrationsChangedNotificationRef is the borrowed native CFStringRef for [KAudioComponentRegistrationsChangedNotification].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KAudioComponentRegistrationsChangedNotificationRef corefoundation.CFStringRef
)

func init() {
	if frameworkHandle == 0 {
		return
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kAudioComponentInstanceInvalidationNotification"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KAudioComponentInstanceInvalidationNotificationRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KAudioComponentInstanceInvalidationNotification = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kAudioComponentRegistrationsChangedNotification"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KAudioComponentRegistrationsChangedNotificationRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KAudioComponentRegistrationsChangedNotification = objc.GoString(cstr)
			}
		}
	}

}
