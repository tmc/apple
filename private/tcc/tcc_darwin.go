//go:build darwin

package tcc

import (
	"errors"
	"fmt"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/tmc/apple/corefoundation"
)

// ErrUnsupported reports that TCC.framework or a requested symbol is
// unavailable on this macOS version.
var ErrUnsupported = errors.New("tcc: unsupported on this system")

// AuthResult is the integer result returned by [AccessPreflight] and
// [AccessPreflightWithAuditToken].
type AuthResult int32

const (
	AuthAllowed    AuthResult = 0
	AuthDenied     AuthResult = 1
	AuthUnknown    AuthResult = 2
	AuthRestricted AuthResult = 3
)

// AuditToken matches Mach audit_token_t (8 x uint32).
type AuditToken struct {
	Val [8]uint32
}

// Borrowed CFStringRef service identifiers loaded from TCC.framework.
// Callers must not CFRelease these references. Any symbol unavailable on the
// host OS remains 0.
var (
	KTCCServiceAccessibility          corefoundation.CFStringRef
	KTCCServiceAccessibilityPerTarget corefoundation.CFStringRef
	KTCCServiceScreenCapture          corefoundation.CFStringRef
	KTCCServiceSystemPolicyAllFiles   corefoundation.CFStringRef
	KTCCServiceMicrophone             corefoundation.CFStringRef
	KTCCServiceListenEvent            corefoundation.CFStringRef
	KTCCServicePostEvent              corefoundation.CFStringRef
)

var (
	loadOnce sync.Once
	loadErr  error

	fnAccessPreflight               func(service corefoundation.CFStringRef, options corefoundation.CFDictionaryRef) int32
	fnAccessRequest                 func(service corefoundation.CFStringRef, options corefoundation.CFDictionaryRef, callback uintptr)
	fnAccessReset                   func(service corefoundation.CFStringRef) bool
	fnAccessPreflightWithAuditToken func(service corefoundation.CFStringRef, token AuditToken, options corefoundation.CFDictionaryRef) int32
	fnAccessRestricted              func(service corefoundation.CFStringRef, options corefoundation.CFDictionaryRef) bool
)

func init() {
	_ = ensureLoaded()
}

func ensureLoaded() error {
	loadOnce.Do(func() {
		h, err := purego.Dlopen("/System/Library/PrivateFrameworks/TCC.framework/TCC", purego.RTLD_LAZY|purego.RTLD_GLOBAL)
		if err != nil {
			loadErr = fmt.Errorf("tcc: dlopen TCC.framework: %w", err)
			return
		}
		bind := func(fn any, name string) {
			if addr, err := purego.Dlsym(h, name); err == nil && addr != 0 {
				purego.RegisterFunc(fn, addr)
			}
		}
		bindStr := func(dst *corefoundation.CFStringRef, name string) {
			if addr, err := purego.Dlsym(h, name); err == nil && addr != 0 {
				*dst = *(*corefoundation.CFStringRef)(*(*unsafe.Pointer)(unsafe.Pointer(&addr)))
			}
		}

		bind(&fnAccessPreflight, "TCCAccessPreflight")
		bind(&fnAccessRequest, "TCCAccessRequest")
		bind(&fnAccessReset, "TCCAccessReset")
		bind(&fnAccessPreflightWithAuditToken, "TCCAccessPreflightWithAuditToken")
		bind(&fnAccessRestricted, "TCCAccessRestricted")

		bindStr(&KTCCServiceAccessibility, "kTCCServiceAccessibility")
		bindStr(&KTCCServiceAccessibilityPerTarget, "kTCCServiceAccessibilityPerTarget")
		bindStr(&KTCCServiceScreenCapture, "kTCCServiceScreenCapture")
		bindStr(&KTCCServiceSystemPolicyAllFiles, "kTCCServiceSystemPolicyAllFiles")
		bindStr(&KTCCServiceMicrophone, "kTCCServiceMicrophone")
		bindStr(&KTCCServiceListenEvent, "kTCCServiceListenEvent")
		bindStr(&KTCCServicePostEvent, "kTCCServicePostEvent")
	})
	return loadErr
}

// AccessPreflight performs a non-prompting TCC authorization check for service.
func AccessPreflight(service corefoundation.CFStringRef, options corefoundation.CFDictionaryRef) (AuthResult, error) {
	if err := ensureLoaded(); err != nil {
		return AuthUnknown, err
	}
	if fnAccessPreflight == nil || service == 0 {
		return AuthUnknown, ErrUnsupported
	}
	return AuthResult(fnAccessPreflight(service, options)), nil
}

// AccessRequest triggers a TCC permission prompt for service, invoking
// callback (an Objective-C block pointer void (^)(bool granted)) on completion.
func AccessRequest(service corefoundation.CFStringRef, options corefoundation.CFDictionaryRef, callback uintptr) error {
	if err := ensureLoaded(); err != nil {
		return err
	}
	if fnAccessRequest == nil || service == 0 {
		return ErrUnsupported
	}
	fnAccessRequest(service, options, callback)
	return nil
}

// AccessReset resets TCC authorization entries for service.
func AccessReset(service corefoundation.CFStringRef) (bool, error) {
	if err := ensureLoaded(); err != nil {
		return false, err
	}
	if fnAccessReset == nil || service == 0 {
		return false, ErrUnsupported
	}
	return fnAccessReset(service), nil
}

// AccessPreflightWithAuditToken checks TCC authorization for the process
// identified by token.
func AccessPreflightWithAuditToken(service corefoundation.CFStringRef, token AuditToken, options corefoundation.CFDictionaryRef) (AuthResult, error) {
	if err := ensureLoaded(); err != nil {
		return AuthUnknown, err
	}
	if fnAccessPreflightWithAuditToken == nil || service == 0 {
		return AuthUnknown, ErrUnsupported
	}
	return AuthResult(fnAccessPreflightWithAuditToken(service, token, options)), nil
}

// AccessRestricted reports whether service is restricted by MDM or parental controls.
func AccessRestricted(service corefoundation.CFStringRef, options corefoundation.CFDictionaryRef) (bool, error) {
	if err := ensureLoaded(); err != nil {
		return false, err
	}
	if fnAccessRestricted == nil || service == 0 {
		return false, ErrUnsupported
	}
	return fnAccessRestricted(service, options), nil
}
