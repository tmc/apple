// Code generated from Apple documentation for ApplicationServices. DO NOT EDIT.

package applicationservices

import (
	"github.com/ebitengine/purego"
	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/objc"
)

var (
	// KAXTrustedCheckOptionPrompt is the dictionary key for [AXIsProcessTrustedWithOptions]
	// indicating whether the user will be informed if the current process is untrusted.
	// Defined in HIServices/AXUIElement.h (macOS 10.9+).
	KAXTrustedCheckOptionPrompt string
	// KAXTrustedCheckOptionPromptRef is the borrowed native CFStringRef backing
	// [KAXTrustedCheckOptionPrompt] (do not release). Zero when unavailable.
	KAXTrustedCheckOptionPromptRef corefoundation.CFStringRef

	// KAXTrustedCheckOptionTargetBundleIdentifier is the dictionary key for
	// [AXIsProcessTrustedWithOptions] specifying a target bundle identifier for
	// per-target Accessibility trust checks (macOS 26+).
	KAXTrustedCheckOptionTargetBundleIdentifier string
	// KAXTrustedCheckOptionTargetBundleIdentifierRef is the borrowed native CFStringRef
	// backing [KAXTrustedCheckOptionTargetBundleIdentifier] (do not release).
	// Zero when unavailable on older macOS releases.
	KAXTrustedCheckOptionTargetBundleIdentifierRef corefoundation.CFStringRef
)

func init() {
	handle := frameworkHandle
	if handle == 0 {
		h, err := purego.Dlopen("/System/Library/Frameworks/ApplicationServices.framework/ApplicationServices", purego.RTLD_LAZY|purego.RTLD_GLOBAL)
		if err == nil && h != 0 {
			handle = h
		}
	}
	if handle != 0 {
		if ptr, err := purego.Dlsym(handle, "kAXTrustedCheckOptionPrompt"); err == nil && ptr != 0 {
			if id := objc.IDValueAt(ptr); id != 0 {
				KAXTrustedCheckOptionPromptRef = corefoundation.CFStringRef(id)
				if cstr := objc.Send[*byte](id, objc.Sel("UTF8String")); cstr != nil {
					KAXTrustedCheckOptionPrompt = objc.GoString(cstr)
				}
			}
		}
		if ptr, err := purego.Dlsym(handle, "kAXTrustedCheckOptionTargetBundleIdentifier"); err == nil && ptr != 0 {
			if id := objc.IDValueAt(ptr); id != 0 {
				KAXTrustedCheckOptionTargetBundleIdentifierRef = corefoundation.CFStringRef(id)
				if cstr := objc.Send[*byte](id, objc.Sel("UTF8String")); cstr != nil {
					KAXTrustedCheckOptionTargetBundleIdentifier = objc.GoString(cstr)
				}
			}
		}
	}
	if KAXTrustedCheckOptionTargetBundleIdentifier == "" {
		KAXTrustedCheckOptionTargetBundleIdentifier = "AXTrustedCheckOptionTargetBundleIdentifier"
	}
}
