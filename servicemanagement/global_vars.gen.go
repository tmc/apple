// Code generated from Apple documentation. DO NOT EDIT.

package servicemanagement

import (
	"github.com/ebitengine/purego"
	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/objc"
)

var (
	// See: https://developer.apple.com/documentation/ServiceManagement/SMAppServiceErrorDomain
	SMAppServiceErrorDomain string
)

var (
	// KSMDomainSystemLaunchd is the system-level launch domain.
	//
	// See: https://developer.apple.com/documentation/ServiceManagement/kSMDomainSystemLaunchd
	KSMDomainSystemLaunchd string
	// KSMDomainSystemLaunchdRef is the borrowed native CFStringRef for [KSMDomainSystemLaunchd].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSMDomainSystemLaunchdRef corefoundation.CFStringRef
	// KSMDomainUserLaunchd is the user-level launch domain.
	//
	// See: https://developer.apple.com/documentation/ServiceManagement/kSMDomainUserLaunchd
	KSMDomainUserLaunchd string
	// KSMDomainUserLaunchdRef is the borrowed native CFStringRef for [KSMDomainUserLaunchd].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSMDomainUserLaunchdRef corefoundation.CFStringRef
	// KSMErrorDomainFramework is a Service Management error domain.
	//
	// Deprecated: Deprecated since macOS 10.10.
	//
	// See: https://developer.apple.com/documentation/ServiceManagement/kSMErrorDomainFramework
	KSMErrorDomainFramework string
	// KSMErrorDomainFrameworkRef is the borrowed native CFStringRef for [KSMErrorDomainFramework].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSMErrorDomainFrameworkRef corefoundation.CFStringRef
	// KSMErrorDomainIPC is a Service Management IPC error domain.
	//
	// Deprecated: Deprecated since macOS 10.10.
	//
	// See: https://developer.apple.com/documentation/ServiceManagement/kSMErrorDomainIPC
	KSMErrorDomainIPC string
	// KSMErrorDomainIPCRef is the borrowed native CFStringRef for [KSMErrorDomainIPC].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSMErrorDomainIPCRef corefoundation.CFStringRef
	// KSMErrorDomainLaunchd is a Service Management `launchd` error domain.
	//
	// Deprecated: Deprecated since macOS 10.10.
	//
	// See: https://developer.apple.com/documentation/ServiceManagement/kSMErrorDomainLaunchd
	KSMErrorDomainLaunchd string
	// KSMErrorDomainLaunchdRef is the borrowed native CFStringRef for [KSMErrorDomainLaunchd].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSMErrorDomainLaunchdRef corefoundation.CFStringRef
)

func init() {
	if frameworkHandle == 0 {
		return
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "SMAppServiceErrorDomain"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				SMAppServiceErrorDomain = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSMDomainSystemLaunchd"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSMDomainSystemLaunchdRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSMDomainSystemLaunchd = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSMDomainUserLaunchd"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSMDomainUserLaunchdRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSMDomainUserLaunchd = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSMErrorDomainFramework"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSMErrorDomainFrameworkRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSMErrorDomainFramework = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSMErrorDomainIPC"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSMErrorDomainIPCRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSMErrorDomainIPC = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSMErrorDomainLaunchd"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSMErrorDomainLaunchdRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSMErrorDomainLaunchd = objc.GoString(cstr)
			}
		}
	}

}
