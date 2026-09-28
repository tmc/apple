// Code generated from Apple documentation. DO NOT EDIT.

package servicemanagement

import (
	"github.com/ebitengine/purego"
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
	// KSMDomainUserLaunchd is the user-level launch domain.
	//
	// See: https://developer.apple.com/documentation/ServiceManagement/kSMDomainUserLaunchd
	KSMDomainUserLaunchd string
	// KSMErrorDomainFramework is a Service Management error domain.
	//
	// Deprecated: Deprecated since macOS 10.10.
	//
	// See: https://developer.apple.com/documentation/ServiceManagement/kSMErrorDomainFramework
	KSMErrorDomainFramework string
	// KSMErrorDomainIPC is a Service Management IPC error domain.
	//
	// Deprecated: Deprecated since macOS 10.10.
	//
	// See: https://developer.apple.com/documentation/ServiceManagement/kSMErrorDomainIPC
	KSMErrorDomainIPC string
	// KSMErrorDomainLaunchd is a Service Management `launchd` error domain.
	//
	// Deprecated: Deprecated since macOS 10.10.
	//
	// See: https://developer.apple.com/documentation/ServiceManagement/kSMErrorDomainLaunchd
	KSMErrorDomainLaunchd string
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
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSMDomainSystemLaunchd = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSMDomainUserLaunchd"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSMDomainUserLaunchd = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSMErrorDomainFramework"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSMErrorDomainFramework = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSMErrorDomainIPC"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSMErrorDomainIPC = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSMErrorDomainLaunchd"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSMErrorDomainLaunchd = objc.GoString(cstr)
			}
		}
	}

}
