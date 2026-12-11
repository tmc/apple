// Code generated from Apple documentation for os. DO NOT EDIT.

package os

import (
	"fmt"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/tmc/apple/internal/appleffi"
	"github.com/tmc/apple/kernel"
	"github.com/tmc/apple/objc"
)

type unavailableSymbolError struct {
	symbol     string
	introduced string
	cause      error
}

func (e *unavailableSymbolError) Error() string {
	if e == nil {
		return ""
	}
	if e.introduced != "" {
		return fmt.Sprintf("os: symbol %s unavailable on this system (introduced in macOS %s)", e.symbol, e.introduced)
	}
	return fmt.Sprintf("os: symbol %s unavailable on this system", e.symbol)
}

func (e *unavailableSymbolError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.cause
}

func missingSymbolError(name, introduced string, cause error) error {
	return &unavailableSymbolError{
		symbol:     name,
		introduced: introduced,
		cause:      cause,
	}
}

func symbolCallError(name, introduced string, err error) error {
	if err != nil {
		return err
	}
	if frameworkHandle == 0 {
		return fmt.Errorf("os: symbol %s unavailable because the framework could not be loaded", name)
	}
	return missingSymbolError(name, introduced, nil)
}

// registerFunc resolves a framework symbol and registers it as a Go function.
func registerFunc(fptr any, errDst *error, handle uintptr, name, introduced string) {
	sym, err := purego.Dlsym(handle, name)
	if err != nil || sym == 0 {
		*errDst = missingSymbolError(name, introduced, err)
		return
	}
	defer func() {
		if r := recover(); r != nil {
			*errDst = fmt.Errorf("os: register symbol %s: %v", name, r)
		}
	}()
	purego.RegisterFunc(fptr, sym)
	*errDst = nil
}

// registerSymbol resolves a framework symbol and stores its raw address.
func registerSymbol(dst *uintptr, errDst *error, handle uintptr, name, introduced string) {
	sym, err := purego.Dlsym(handle, name)
	if err != nil || sym == 0 {
		*errDst = missingSymbolError(name, introduced, err)
		return
	}
	*dst = sym
	*errDst = nil
}

// SymbolAddress returns the address of name in os, whether or not
// this package generated a binding for it.
//
// What is generated is bounded by what is documented, and for a private
// framework that is whatever a manifest happened to enumerate. The dylib
// usually exports far more. Without this, a symbol nobody wrote down is
// unreachable from a package that has already loaded the image holding it, and
// the generated surface becomes a ceiling instead of a floor.
//
// The lookup is scoped to this framework's handle, not RTLD_DEFAULT, so a
// symbol some other loaded image exports is not reported as this one's.
func SymbolAddress(name string) (uintptr, error) {
	if frameworkHandle == 0 {
		return 0, fmt.Errorf("os: symbol %s unavailable because the framework could not be loaded", name)
	}
	sym, err := purego.Dlsym(frameworkHandle, name)
	if err != nil || sym == 0 {
		return 0, missingSymbolError(name, "", err)
	}
	return sym, nil
}

// SymbolAvailable reports whether the os C symbol name was resolved
// in the loaded framework at startup.
func SymbolAvailable(name string) bool {
	_, err := SymbolAddress(name)
	return err == nil
}

// SymbolError returns the error from resolving the os C symbol name,
// or nil if the symbol is available.
func SymbolError(name string) error {
	_, err := SymbolAddress(name)
	return err
}

// BindFunc binds the os symbol name into fptr, which must be a
// pointer to a func variable.
//
// The caller supplies the signature, and nothing checks it. A dylib records no
// argument count or types for a C symbol, so a wrong signature here is not a
// type error: it is the wrong number of machine words moved on a live stack,
// and the failure surfaces somewhere else entirely. Prefer a generated binding,
// whose signature carries recorded evidence, and reach for this only for a
// symbol that has none.
// purego.RegisterFunc panics on a signature it cannot lower; that is recovered
// and returned, because an escape hatch that takes down the process on a
// mistyped experiment is not one anybody can experiment with.
func BindFunc(fptr any, name string) (err error) {
	sym, err := SymbolAddress(name)
	if err != nil {
		return err
	}
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("os: bind symbol %s: %v", name, r)
		}
	}()
	purego.RegisterFunc(fptr, sym)
	return nil
}

var _oSActivityApply func(activity OSActivity, block unsafe.Pointer)
var _oSActivityApplyErr error

// TryOSActivityApply is like [OSActivityApply] but returns an error
// instead of panicking if os_activity_apply is unavailable at run time.
func TryOSActivityApply(activity OSActivity, block OSBlock) error {
	if _oSActivityApply == nil {
		return symbolCallError("os_activity_apply", "10.12", _oSActivityApplyErr)
	}
	_block0Value := objc.NewBlock(func(_ objc.Block) { block() })
	defer _block0Value.Release()
	_block0 := unsafe.Pointer(_block0Value)
	_oSActivityApply(activity, _block0)
	return nil
}

// OSActivityApply execute a block using a given activity object.
//
// It panics if os_activity_apply is unavailable at run time;
// use [TryOSActivityApply] to get an error instead.
//
// Introduced in macOS 10.12.
//
// See: https://developer.apple.com/documentation/os/os_activity_apply
func OSActivityApply(activity OSActivity, block OSBlock) {
	if callErr := TryOSActivityApply(activity, block); callErr != nil {
		panic(callErr)
	}
}

var _oSActivityApplyF func(activity OSActivity, context unsafe.Pointer, function OSFunction)
var _oSActivityApplyFErr error

// TryOSActivityApplyF is like [OSActivityApplyF] but returns an error
// instead of panicking if os_activity_apply_f is unavailable at run time.
func TryOSActivityApplyF(activity OSActivity, context unsafe.Pointer, function OSFunction) error {
	if _oSActivityApplyF == nil {
		return symbolCallError("os_activity_apply_f", "10.12", _oSActivityApplyFErr)
	}
	_oSActivityApplyF(activity, context, function)
	return nil
}

// OSActivityApplyF execute a function using a given activity object.
//
// It panics if os_activity_apply_f is unavailable at run time;
// use [TryOSActivityApplyF] to get an error instead.
//
// Introduced in macOS 10.12.
//
// See: https://developer.apple.com/documentation/os/os_activity_apply_f
func OSActivityApplyF(activity OSActivity, context unsafe.Pointer, function OSFunction) {
	if callErr := TryOSActivityApplyF(activity, context, function); callErr != nil {
		panic(callErr)
	}
}

var _oSActivityEnd func(activity OSActivity)
var _oSActivityEndErr error

// TryOSActivityEnd is like [OSActivityEnd] but returns an error
// instead of panicking if os_activity_end is unavailable at run time.
func TryOSActivityEnd(activity OSActivity) error {
	if _oSActivityEnd == nil {
		return symbolCallError("os_activity_end", "10.10", _oSActivityEndErr)
	}
	_oSActivityEnd(activity)
	return nil
}

// OSActivityEnd ends the specified activity on the current thread.
//
// It panics if os_activity_end is unavailable at run time;
// use [TryOSActivityEnd] to get an error instead.
//
// Introduced in macOS 10.10.
//
// Deprecated: Deprecated since macOS 10.12. Use [os_activity_create](<https://developer.apple.com/documentation/os/os_activity_create>) and [os_activity_apply](<https://developer.apple.com/documentation/os/os_activity_apply>) instead.
//
// See: https://developer.apple.com/documentation/os/os_activity_end
func OSActivityEnd(activity OSActivity) {
	if callErr := TryOSActivityEnd(activity); callErr != nil {
		panic(callErr)
	}
}

var _oSActivityGetActiveSymbol uintptr
var _oSActivityGetActiveErr error

// TryOSActivityGetActive is like [OSActivityGetActive] but returns an error
// instead of panicking if os_activity_get_active is unavailable at run time.
func TryOSActivityGetActive(entries *OSActivityID, count *uint32) (uint32, error) {
	if _oSActivityGetActiveSymbol == 0 {
		return 0, symbolCallError("os_activity_get_active", "10.10", _oSActivityGetActiveErr)
	}
	_r1 := appleffi.Call2(_oSActivityGetActiveSymbol, uintptr(unsafe.Pointer(entries)), uintptr(unsafe.Pointer(count)))
	return uint32(_r1), nil
}

// OSActivityGetActive returns the stack of nested activities associated with the current thread.
//
// It panics if os_activity_get_active is unavailable at run time;
// use [TryOSActivityGetActive] to get an error instead.
//
// Introduced in macOS 10.10.
//
// Deprecated: Deprecated since macOS 10.12. This function is no longer supported, and there is no replacement.
//
// See: https://developer.apple.com/documentation/os/os_activity_get_active
func OSActivityGetActive(entries *OSActivityID, count *uint32) uint32 {
	result, callErr := TryOSActivityGetActive(entries, count)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oSActivityGetIdentifier func(activity OSActivity, parent_id *OSActivityID) OSActivityID
var _oSActivityGetIdentifierErr error

// TryOSActivityGetIdentifier is like [OSActivityGetIdentifier] but returns an error
// instead of panicking if os_activity_get_identifier is unavailable at run time.
func TryOSActivityGetIdentifier(activity OSActivity, parent_id *OSActivityID) (OSActivityID, error) {
	if _oSActivityGetIdentifier == nil {
		return *new(OSActivityID), symbolCallError("os_activity_get_identifier", "10.12", _oSActivityGetIdentifierErr)
	}
	return _oSActivityGetIdentifier(activity, parent_id), nil
}

// OSActivityGetIdentifier retrieves the identifier for a given activity object.
//
// It panics if os_activity_get_identifier is unavailable at run time;
// use [TryOSActivityGetIdentifier] to get an error instead.
//
// Introduced in macOS 10.12.
//
// See: https://developer.apple.com/documentation/os/os_activity_get_identifier
func OSActivityGetIdentifier(activity OSActivity, parent_id *OSActivityID) OSActivityID {
	result, callErr := TryOSActivityGetIdentifier(activity, parent_id)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oSActivityScopeEnter func(activity OSActivity, state OSActivityScopeState)
var _oSActivityScopeEnterErr error

// TryOSActivityScopeEnter is like [OSActivityScopeEnter] but returns an error
// instead of panicking if os_activity_scope_enter is unavailable at run time.
func TryOSActivityScopeEnter(activity OSActivity, state OSActivityScopeState) error {
	if _oSActivityScopeEnter == nil {
		return symbolCallError("os_activity_scope_enter", "10.12", _oSActivityScopeEnterErr)
	}
	_oSActivityScopeEnter(activity, state)
	return nil
}

// OSActivityScopeEnter switches the current activity, saving the existing execution context.
//
// It panics if os_activity_scope_enter is unavailable at run time;
// use [TryOSActivityScopeEnter] to get an error instead.
//
// Introduced in macOS 10.12.
//
// See: https://developer.apple.com/documentation/os/os_activity_scope_enter
func OSActivityScopeEnter(activity OSActivity, state OSActivityScopeState) {
	if callErr := TryOSActivityScopeEnter(activity, state); callErr != nil {
		panic(callErr)
	}
}

var _oSActivityScopeLeaveSymbol uintptr
var _oSActivityScopeLeaveErr error

// TryOSActivityScopeLeave is like [OSActivityScopeLeave] but returns an error
// instead of panicking if os_activity_scope_leave is unavailable at run time.
func TryOSActivityScopeLeave(state OSActivityScopeState) error {
	if _oSActivityScopeLeaveSymbol == 0 {
		return symbolCallError("os_activity_scope_leave", "10.12", _oSActivityScopeLeaveErr)
	}
	appleffi.Call1(_oSActivityScopeLeaveSymbol, uintptr(state))
	return nil
}

// OSActivityScopeLeave restores the current activity to a previously saved state.
//
// It panics if os_activity_scope_leave is unavailable at run time;
// use [TryOSActivityScopeLeave] to get an error instead.
//
// Introduced in macOS 10.12.
//
// See: https://developer.apple.com/documentation/os/os_activity_scope_leave
func OSActivityScopeLeave(state OSActivityScopeState) {
	if callErr := TryOSActivityScopeLeave(state); callErr != nil {
		panic(callErr)
	}
}

var _oSLockdownModeEnabledSymbol uintptr
var _oSLockdownModeEnabledErr error

// TryOSLockdownModeEnabled is like [OSLockdownModeEnabled] but returns an error
// instead of panicking if os_lockdown_mode_enabled is unavailable at run time.
func TryOSLockdownModeEnabled() (bool, error) {
	if _oSLockdownModeEnabledSymbol == 0 {
		return false, symbolCallError("os_lockdown_mode_enabled", "27.0", _oSLockdownModeEnabledErr)
	}
	_r1 := appleffi.Call0(_oSLockdownModeEnabledSymbol)
	return byte(_r1) != 0, nil
}

// OSLockdownModeEnabled.
//
// It panics if os_lockdown_mode_enabled is unavailable at run time;
// use [TryOSLockdownModeEnabled] to get an error instead.
//
// Introduced in macOS 27.0.
//
// See: https://developer.apple.com/documentation/os/os_lockdown_mode_enabled
func OSLockdownModeEnabled() bool {
	result, callErr := TryOSLockdownModeEnabled()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oSLogCreate func(subsystem string, category string) kernel.Os_log_t
var _oSLogCreateErr error

// TryOSLogCreate is like [OSLogCreate] but returns an error
// instead of panicking if os_log_create is unavailable at run time.
func TryOSLogCreate(subsystem string, category string) (kernel.Os_log_t, error) {
	if _oSLogCreate == nil {
		return *new(kernel.Os_log_t), symbolCallError("os_log_create", "10.12", _oSLogCreateErr)
	}
	return _oSLogCreate(subsystem, category), nil
}

// OSLogCreate creates a custom log object.
//
// It panics if os_log_create is unavailable at run time;
// use [TryOSLogCreate] to get an error instead.
//
// Introduced in macOS 10.12.
//
// See: https://developer.apple.com/documentation/os/os_log_create
func OSLogCreate(subsystem string, category string) kernel.Os_log_t {
	result, callErr := TryOSLogCreate(subsystem, category)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oSLogIsDebugEnabled func(log kernel.Os_log_t) bool
var _oSLogIsDebugEnabledErr error

// TryOSLogIsDebugEnabled is like [OSLogIsDebugEnabled] but returns an error
// instead of panicking if os_log_is_debug_enabled is unavailable at run time.
func TryOSLogIsDebugEnabled(log kernel.Os_log_t) (bool, error) {
	if _oSLogIsDebugEnabled == nil {
		return false, symbolCallError("os_log_is_debug_enabled", "10.11", _oSLogIsDebugEnabledErr)
	}
	return _oSLogIsDebugEnabled(log), nil
}

// OSLogIsDebugEnabled.
//
// It panics if os_log_is_debug_enabled is unavailable at run time;
// use [TryOSLogIsDebugEnabled] to get an error instead.
//
// Introduced in macOS 10.11.
//
// Deprecated: Deprecated since macOS 10.12. Use [os_log_debug_enabled](<https://developer.apple.com/documentation/os/os_log_debug_enabled>) instead.
//
// See: https://developer.apple.com/documentation/os/os_log_is_debug_enabled
func OSLogIsDebugEnabled(log kernel.Os_log_t) bool {
	result, callErr := TryOSLogIsDebugEnabled(log)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oSLogIsEnabled func(log kernel.Os_log_t) bool
var _oSLogIsEnabledErr error

// TryOSLogIsEnabled is like [OSLogIsEnabled] but returns an error
// instead of panicking if os_log_is_enabled is unavailable at run time.
func TryOSLogIsEnabled(log kernel.Os_log_t) (bool, error) {
	if _oSLogIsEnabled == nil {
		return false, symbolCallError("os_log_is_enabled", "10.11", _oSLogIsEnabledErr)
	}
	return _oSLogIsEnabled(log), nil
}

// OSLogIsEnabled.
//
// It panics if os_log_is_enabled is unavailable at run time;
// use [TryOSLogIsEnabled] to get an error instead.
//
// Introduced in macOS 10.11.
//
// Deprecated: Deprecated since macOS 10.12. This function always returns [true](<https://developer.apple.com/documentation/Swift/true>). Use [isEnabled(type:)](<https://developer.apple.com/documentation/os/OSLog/isEnabled(type:)>) instead.
//
// See: https://developer.apple.com/documentation/os/os_log_is_enabled
func OSLogIsEnabled(log kernel.Os_log_t) bool {
	result, callErr := TryOSLogIsEnabled(log)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oSLogTypeEnabled func(oslog kernel.Os_log_t, type_ OSLogType) bool
var _oSLogTypeEnabledErr error

// TryOSLogTypeEnabled is like [OSLogTypeEnabled] but returns an error
// instead of panicking if os_log_type_enabled is unavailable at run time.
func TryOSLogTypeEnabled(oslog kernel.Os_log_t, type_ OSLogType) (bool, error) {
	if _oSLogTypeEnabled == nil {
		return false, symbolCallError("os_log_type_enabled", "10.12", _oSLogTypeEnabledErr)
	}
	return _oSLogTypeEnabled(oslog, type_), nil
}

// OSLogTypeEnabled returns a Boolean value that indicates whether the log can write messages with the specified log type.
//
// It panics if os_log_type_enabled is unavailable at run time;
// use [TryOSLogTypeEnabled] to get an error instead.
//
// Introduced in macOS 10.12.
//
// See: https://developer.apple.com/documentation/os/OSLog/isEnabled(type:)
func OSLogTypeEnabled(oslog kernel.Os_log_t, type_ OSLogType) bool {
	result, callErr := TryOSLogTypeEnabled(oslog, type_)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oSReleaseSymbol uintptr
var _oSReleaseErr error

// TryOSRelease is like [OSRelease] but returns an error
// instead of panicking if os_release is unavailable at run time.
func TryOSRelease(object unsafe.Pointer) error {
	if _oSReleaseSymbol == 0 {
		return symbolCallError("os_release", "10.10", _oSReleaseErr)
	}
	appleffi.Call1(_oSReleaseSymbol, uintptr(object))
	return nil
}

// OSRelease.
//
// It panics if os_release is unavailable at run time;
// use [TryOSRelease] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/os/os_release-c.func
func OSRelease(object unsafe.Pointer) {
	if callErr := TryOSRelease(object); callErr != nil {
		panic(callErr)
	}
}

var _oSRetainSymbol uintptr
var _oSRetainErr error

// TryOSRetain is like [OSRetain] but returns an error
// instead of panicking if os_retain is unavailable at run time.
func TryOSRetain(object unsafe.Pointer) (unsafe.Pointer, error) {
	if _oSRetainSymbol == 0 {
		return nil, symbolCallError("os_retain", "10.10", _oSRetainErr)
	}
	_r1 := appleffi.Call1(_oSRetainSymbol, uintptr(object))
	return *(*unsafe.Pointer)(unsafe.Pointer(&_r1)), nil
}

// OSRetain.
//
// It panics if os_retain is unavailable at run time;
// use [TryOSRetain] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/os/os_retain-c.func
func OSRetain(object unsafe.Pointer) unsafe.Pointer {
	result, callErr := TryOSRetain(object)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oSSecurityConfigGetSymbol uintptr
var _oSSecurityConfigGetErr error

// TryOSSecurityConfigGet is like [OSSecurityConfigGet] but returns an error
// instead of panicking if os_security_config_get is unavailable at run time.
func TryOSSecurityConfigGet() (OSSecurityConfig, error) {
	if _oSSecurityConfigGetSymbol == 0 {
		return *new(OSSecurityConfig), symbolCallError("os_security_config_get", "26.0", _oSSecurityConfigGetErr)
	}
	_r1 := appleffi.Call0(_oSSecurityConfigGetSymbol)
	return OSSecurityConfig(_r1), nil
}

// OSSecurityConfigGet.
//
// It panics if os_security_config_get is unavailable at run time;
// use [TryOSSecurityConfigGet] to get an error instead.
//
// Introduced in macOS 26.0.
//
// See: https://developer.apple.com/documentation/os/os_security_config_get
func OSSecurityConfigGet() OSSecurityConfig {
	result, callErr := TryOSSecurityConfigGet()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oSSecurityConfigGetForProcSymbol uintptr
var _oSSecurityConfigGetForProcErr error

// TryOSSecurityConfigGetForProc is like [OSSecurityConfigGetForProc] but returns an error
// instead of panicking if os_security_config_get_for_proc is unavailable at run time.
func TryOSSecurityConfigGetForProc(pid int32, config *OSSecurityConfig) (int32, error) {
	if _oSSecurityConfigGetForProcSymbol == 0 {
		return 0, symbolCallError("os_security_config_get_for_proc", "26.0", _oSSecurityConfigGetForProcErr)
	}
	_r1 := appleffi.Call2(_oSSecurityConfigGetForProcSymbol, uintptr(pid), uintptr(unsafe.Pointer(config)))
	return int32(_r1), nil
}

// OSSecurityConfigGetForProc.
//
// It panics if os_security_config_get_for_proc is unavailable at run time;
// use [TryOSSecurityConfigGetForProc] to get an error instead.
//
// Introduced in macOS 26.0.
//
// See: https://developer.apple.com/documentation/os/os_security_config_get_for_proc
func OSSecurityConfigGetForProc(pid int32, config *OSSecurityConfig) int32 {
	result, callErr := TryOSSecurityConfigGetForProc(pid, config)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oSSecurityConfigGetForTaskSymbol uintptr
var _oSSecurityConfigGetForTaskErr error

// TryOSSecurityConfigGetForTask is like [OSSecurityConfigGetForTask] but returns an error
// instead of panicking if os_security_config_get_for_task is unavailable at run time.
func TryOSSecurityConfigGetForTask(task uint32, config *OSSecurityConfig) (int32, error) {
	if _oSSecurityConfigGetForTaskSymbol == 0 {
		return 0, symbolCallError("os_security_config_get_for_task", "26.0", _oSSecurityConfigGetForTaskErr)
	}
	_r1 := appleffi.Call2(_oSSecurityConfigGetForTaskSymbol, uintptr(task), uintptr(unsafe.Pointer(config)))
	return int32(_r1), nil
}

// OSSecurityConfigGetForTask.
//
// It panics if os_security_config_get_for_task is unavailable at run time;
// use [TryOSSecurityConfigGetForTask] to get an error instead.
//
// Introduced in macOS 26.0.
//
// See: https://developer.apple.com/documentation/os/os_security_config_get_for_task
func OSSecurityConfigGetForTask(task uint32, config *OSSecurityConfig) int32 {
	result, callErr := TryOSSecurityConfigGetForTask(task, config)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oSSignpostEnabled func(log kernel.Os_log_t) bool
var _oSSignpostEnabledErr error

// TryOSSignpostEnabled is like [OSSignpostEnabled] but returns an error
// instead of panicking if os_signpost_enabled is unavailable at run time.
func TryOSSignpostEnabled(log kernel.Os_log_t) (bool, error) {
	if _oSSignpostEnabled == nil {
		return false, symbolCallError("os_signpost_enabled", "10.14", _oSSignpostEnabledErr)
	}
	return _oSSignpostEnabled(log), nil
}

// OSSignpostEnabled returns a Boolean value that indicates whether signposts are in an enabled state for the specified log.
//
// It panics if os_signpost_enabled is unavailable at run time;
// use [TryOSSignpostEnabled] to get an error instead.
//
// Introduced in macOS 10.14.
//
// See: https://developer.apple.com/documentation/os/os_signpost_enabled
func OSSignpostEnabled(log kernel.Os_log_t) bool {
	result, callErr := TryOSSignpostEnabled(log)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oSSignpostIDGenerate func(log kernel.Os_log_t) OSSignpostID
var _oSSignpostIDGenerateErr error

// TryOSSignpostIDGenerate is like [OSSignpostIDGenerate] but returns an error
// instead of panicking if os_signpost_id_generate is unavailable at run time.
func TryOSSignpostIDGenerate(log kernel.Os_log_t) (OSSignpostID, error) {
	if _oSSignpostIDGenerate == nil {
		return *new(OSSignpostID), symbolCallError("os_signpost_id_generate", "10.14", _oSSignpostIDGenerateErr)
	}
	return _oSSignpostIDGenerate(log), nil
}

// OSSignpostIDGenerate creates a signpost identifier that’s unique among signposts logged to a specified log.
//
// It panics if os_signpost_id_generate is unavailable at run time;
// use [TryOSSignpostIDGenerate] to get an error instead.
//
// Introduced in macOS 10.14.
//
// See: https://developer.apple.com/documentation/os/os_signpost_id_generate
func OSSignpostIDGenerate(log kernel.Os_log_t) OSSignpostID {
	result, callErr := TryOSSignpostIDGenerate(log)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oSSignpostIDMakeWithPointer func(log kernel.Os_log_t, ptr unsafe.Pointer) OSSignpostID
var _oSSignpostIDMakeWithPointerErr error

// TryOSSignpostIDMakeWithPointer is like [OSSignpostIDMakeWithPointer] but returns an error
// instead of panicking if os_signpost_id_make_with_pointer is unavailable at run time.
func TryOSSignpostIDMakeWithPointer(log kernel.Os_log_t, ptr unsafe.Pointer) (OSSignpostID, error) {
	if _oSSignpostIDMakeWithPointer == nil {
		return *new(OSSignpostID), symbolCallError("os_signpost_id_make_with_pointer", "10.14", _oSSignpostIDMakeWithPointerErr)
	}
	return _oSSignpostIDMakeWithPointer(log, ptr), nil
}

// OSSignpostIDMakeWithPointer creates a signpost identifier that’s unique among signposts logging to the specified log, using a pointer value to generate the unique value.
//
// It panics if os_signpost_id_make_with_pointer is unavailable at run time;
// use [TryOSSignpostIDMakeWithPointer] to get an error instead.
//
// Introduced in macOS 10.14.
//
// See: https://developer.apple.com/documentation/os/os_signpost_id_make_with_pointer
func OSSignpostIDMakeWithPointer(log kernel.Os_log_t, ptr unsafe.Pointer) OSSignpostID {
	result, callErr := TryOSSignpostIDMakeWithPointer(log, ptr)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oSSyncWaitOnAddressSymbol uintptr
var _oSSyncWaitOnAddressErr error

// TryOSSyncWaitOnAddress is like [OSSyncWaitOnAddress] but returns an error
// instead of panicking if os_sync_wait_on_address is unavailable at run time.
func TryOSSyncWaitOnAddress(addr unsafe.Pointer, value uint64, size uintptr, flags OSSyncWaitOnAddressFlags) (int32, error) {
	if _oSSyncWaitOnAddressSymbol == 0 {
		return 0, symbolCallError("os_sync_wait_on_address", "14.4", _oSSyncWaitOnAddressErr)
	}
	_r1 := appleffi.Call4(_oSSyncWaitOnAddressSymbol, uintptr(addr), uintptr(value), size, uintptr(flags))
	return int32(_r1), nil
}

// OSSyncWaitOnAddress an atomic compare-and-wait operation, used to implement higher-level synchronization primitives.
//
// It panics if os_sync_wait_on_address is unavailable at run time;
// use [TryOSSyncWaitOnAddress] to get an error instead.
//
// Introduced in macOS 14.4.
//
// See: https://developer.apple.com/documentation/os/os_sync_wait_on_address
func OSSyncWaitOnAddress(addr unsafe.Pointer, value uint64, size uintptr, flags OSSyncWaitOnAddressFlags) int32 {
	result, callErr := TryOSSyncWaitOnAddress(addr, value, size, flags)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oSSyncWaitOnAddressWithDeadlineSymbol uintptr
var _oSSyncWaitOnAddressWithDeadlineErr error

// TryOSSyncWaitOnAddressWithDeadline is like [OSSyncWaitOnAddressWithDeadline] but returns an error
// instead of panicking if os_sync_wait_on_address_with_deadline is unavailable at run time.
func TryOSSyncWaitOnAddressWithDeadline(addr unsafe.Pointer, value uint64, size uintptr, flags OSSyncWaitOnAddressFlags, clockid OSClockid, deadline uint64) (int32, error) {
	if _oSSyncWaitOnAddressWithDeadlineSymbol == 0 {
		return 0, symbolCallError("os_sync_wait_on_address_with_deadline", "14.4", _oSSyncWaitOnAddressWithDeadlineErr)
	}
	_r1 := appleffi.Call6(_oSSyncWaitOnAddressWithDeadlineSymbol, uintptr(addr), uintptr(value), size, uintptr(flags), uintptr(clockid), uintptr(deadline))
	return int32(_r1), nil
}

// OSSyncWaitOnAddressWithDeadline an atomic compare-and-wait operation with a deadline, used to implement higher-level synchronization primitives.
//
// It panics if os_sync_wait_on_address_with_deadline is unavailable at run time;
// use [TryOSSyncWaitOnAddressWithDeadline] to get an error instead.
//
// Introduced in macOS 14.4.
//
// See: https://developer.apple.com/documentation/os/os_sync_wait_on_address_with_deadline
func OSSyncWaitOnAddressWithDeadline(addr unsafe.Pointer, value uint64, size uintptr, flags OSSyncWaitOnAddressFlags, clockid OSClockid, deadline uint64) int32 {
	result, callErr := TryOSSyncWaitOnAddressWithDeadline(addr, value, size, flags, clockid, deadline)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oSSyncWaitOnAddressWithTimeoutSymbol uintptr
var _oSSyncWaitOnAddressWithTimeoutErr error

// TryOSSyncWaitOnAddressWithTimeout is like [OSSyncWaitOnAddressWithTimeout] but returns an error
// instead of panicking if os_sync_wait_on_address_with_timeout is unavailable at run time.
func TryOSSyncWaitOnAddressWithTimeout(addr unsafe.Pointer, value uint64, size uintptr, flags OSSyncWaitOnAddressFlags, clockid OSClockid, timeout_ns uint64) (int32, error) {
	if _oSSyncWaitOnAddressWithTimeoutSymbol == 0 {
		return 0, symbolCallError("os_sync_wait_on_address_with_timeout", "14.4", _oSSyncWaitOnAddressWithTimeoutErr)
	}
	_r1 := appleffi.Call6(_oSSyncWaitOnAddressWithTimeoutSymbol, uintptr(addr), uintptr(value), size, uintptr(flags), uintptr(clockid), uintptr(timeout_ns))
	return int32(_r1), nil
}

// OSSyncWaitOnAddressWithTimeout an atomic compare-and-wait operation with a timeout, used to implement higher-level synchronization primitives.
//
// It panics if os_sync_wait_on_address_with_timeout is unavailable at run time;
// use [TryOSSyncWaitOnAddressWithTimeout] to get an error instead.
//
// Introduced in macOS 14.4.
//
// See: https://developer.apple.com/documentation/os/os_sync_wait_on_address_with_timeout
func OSSyncWaitOnAddressWithTimeout(addr unsafe.Pointer, value uint64, size uintptr, flags OSSyncWaitOnAddressFlags, clockid OSClockid, timeout_ns uint64) int32 {
	result, callErr := TryOSSyncWaitOnAddressWithTimeout(addr, value, size, flags, clockid, timeout_ns)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oSSyncWakeByAddressAllSymbol uintptr
var _oSSyncWakeByAddressAllErr error

// TryOSSyncWakeByAddressAll is like [OSSyncWakeByAddressAll] but returns an error
// instead of panicking if os_sync_wake_by_address_all is unavailable at run time.
func TryOSSyncWakeByAddressAll(addr unsafe.Pointer, size uintptr, flags OSSyncWakeByAddressFlags) (int32, error) {
	if _oSSyncWakeByAddressAllSymbol == 0 {
		return 0, symbolCallError("os_sync_wake_by_address_all", "14.4", _oSSyncWakeByAddressAllErr)
	}
	_r1 := appleffi.Call3(_oSSyncWakeByAddressAllSymbol, uintptr(addr), size, uintptr(flags))
	return int32(_r1), nil
}

// OSSyncWakeByAddressAll an atomic operation that wakes all threads blocked on a futex wait, used to implement higher-level synchronization primitives.
//
// It panics if os_sync_wake_by_address_all is unavailable at run time;
// use [TryOSSyncWakeByAddressAll] to get an error instead.
//
// Introduced in macOS 14.4.
//
// See: https://developer.apple.com/documentation/os/os_sync_wake_by_address_all
func OSSyncWakeByAddressAll(addr unsafe.Pointer, size uintptr, flags OSSyncWakeByAddressFlags) int32 {
	result, callErr := TryOSSyncWakeByAddressAll(addr, size, flags)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oSSyncWakeByAddressAnySymbol uintptr
var _oSSyncWakeByAddressAnyErr error

// TryOSSyncWakeByAddressAny is like [OSSyncWakeByAddressAny] but returns an error
// instead of panicking if os_sync_wake_by_address_any is unavailable at run time.
func TryOSSyncWakeByAddressAny(addr unsafe.Pointer, size uintptr, flags OSSyncWakeByAddressFlags) (int32, error) {
	if _oSSyncWakeByAddressAnySymbol == 0 {
		return 0, symbolCallError("os_sync_wake_by_address_any", "14.4", _oSSyncWakeByAddressAnyErr)
	}
	_r1 := appleffi.Call3(_oSSyncWakeByAddressAnySymbol, uintptr(addr), size, uintptr(flags))
	return int32(_r1), nil
}

// OSSyncWakeByAddressAny an atomic operation that wakes one thread blocked on a futex wait, used to implement higher-level synchronization primitives.
//
// It panics if os_sync_wake_by_address_any is unavailable at run time;
// use [TryOSSyncWakeByAddressAny] to get an error instead.
//
// Introduced in macOS 14.4.
//
// See: https://developer.apple.com/documentation/os/os_sync_wake_by_address_any
func OSSyncWakeByAddressAny(addr unsafe.Pointer, size uintptr, flags OSSyncWakeByAddressFlags) int32 {
	result, callErr := TryOSSyncWakeByAddressAny(addr, size, flags)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oSTraceDebugEnabledSymbol uintptr
var _oSTraceDebugEnabledErr error

// TryOSTraceDebugEnabled is like [OSTraceDebugEnabled] but returns an error
// instead of panicking if os_trace_debug_enabled is unavailable at run time.
func TryOSTraceDebugEnabled() (bool, error) {
	if _oSTraceDebugEnabledSymbol == 0 {
		return false, symbolCallError("os_trace_debug_enabled", "10.10", _oSTraceDebugEnabledErr)
	}
	_r1 := appleffi.Call0(_oSTraceDebugEnabledSymbol)
	return byte(_r1) != 0, nil
}

// OSTraceDebugEnabled returns whether debug level trace information is enabled.
//
// It panics if os_trace_debug_enabled is unavailable at run time;
// use [TryOSTraceDebugEnabled] to get an error instead.
//
// Introduced in macOS 10.10.
//
// Deprecated: Deprecated since macOS 10.13. Use [os_log_debug_enabled](<https://developer.apple.com/documentation/os/os_log_debug_enabled>) instead.
//
// See: https://developer.apple.com/documentation/os/os_trace_debug_enabled()
func OSTraceDebugEnabled() bool {
	result, callErr := TryOSTraceDebugEnabled()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oSTraceInfoEnabledSymbol uintptr
var _oSTraceInfoEnabledErr error

// TryOSTraceInfoEnabled is like [OSTraceInfoEnabled] but returns an error
// instead of panicking if os_trace_info_enabled is unavailable at run time.
func TryOSTraceInfoEnabled() (bool, error) {
	if _oSTraceInfoEnabledSymbol == 0 {
		return false, symbolCallError("os_trace_info_enabled", "10.12", _oSTraceInfoEnabledErr)
	}
	_r1 := appleffi.Call0(_oSTraceInfoEnabledSymbol)
	return byte(_r1) != 0, nil
}

// OSTraceInfoEnabled returns whether info level trace information is enabled.
//
// It panics if os_trace_info_enabled is unavailable at run time;
// use [TryOSTraceInfoEnabled] to get an error instead.
//
// Introduced in macOS 10.12.
//
// Deprecated: Deprecated since macOS 10.13. Use [os_log_info_enabled](<https://developer.apple.com/documentation/os/os_log_info_enabled>) instead.
//
// See: https://developer.apple.com/documentation/os/os_trace_info_enabled()
func OSTraceInfoEnabled() bool {
	result, callErr := TryOSTraceInfoEnabled()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oSUnfairLockAssertNotOwnerSymbol uintptr
var _oSUnfairLockAssertNotOwnerErr error

// TryOSUnfairLockAssertNotOwner is like [OSUnfairLockAssertNotOwner] but returns an error
// instead of panicking if os_unfair_lock_assert_not_owner is unavailable at run time.
func TryOSUnfairLockAssertNotOwner(lock *[4]byte) error {
	if _oSUnfairLockAssertNotOwnerSymbol == 0 {
		return symbolCallError("os_unfair_lock_assert_not_owner", "10.12", _oSUnfairLockAssertNotOwnerErr)
	}
	appleffi.Call1(_oSUnfairLockAssertNotOwnerSymbol, uintptr(unsafe.Pointer(lock)))
	return nil
}

// OSUnfairLockAssertNotOwner triggers an assertion if the calling thread owns the specified unfair lock.
//
// It panics if os_unfair_lock_assert_not_owner is unavailable at run time;
// use [TryOSUnfairLockAssertNotOwner] to get an error instead.
//
// Introduced in macOS 10.12.
//
// See: https://developer.apple.com/documentation/os/os_unfair_lock_assert_not_owner
func OSUnfairLockAssertNotOwner(lock *[4]byte) {
	if callErr := TryOSUnfairLockAssertNotOwner(lock); callErr != nil {
		panic(callErr)
	}
}

var _oSUnfairLockAssertOwnerSymbol uintptr
var _oSUnfairLockAssertOwnerErr error

// TryOSUnfairLockAssertOwner is like [OSUnfairLockAssertOwner] but returns an error
// instead of panicking if os_unfair_lock_assert_owner is unavailable at run time.
func TryOSUnfairLockAssertOwner(lock *[4]byte) error {
	if _oSUnfairLockAssertOwnerSymbol == 0 {
		return symbolCallError("os_unfair_lock_assert_owner", "10.12", _oSUnfairLockAssertOwnerErr)
	}
	appleffi.Call1(_oSUnfairLockAssertOwnerSymbol, uintptr(unsafe.Pointer(lock)))
	return nil
}

// OSUnfairLockAssertOwner triggers an assertion if the calling thread doesn’t own the specified unfair lock.
//
// It panics if os_unfair_lock_assert_owner is unavailable at run time;
// use [TryOSUnfairLockAssertOwner] to get an error instead.
//
// Introduced in macOS 10.12.
//
// See: https://developer.apple.com/documentation/os/os_unfair_lock_assert_owner
func OSUnfairLockAssertOwner(lock *[4]byte) {
	if callErr := TryOSUnfairLockAssertOwner(lock); callErr != nil {
		panic(callErr)
	}
}

var _oSUnfairLockLockSymbol uintptr
var _oSUnfairLockLockErr error

// TryOSUnfairLockLock is like [OSUnfairLockLock] but returns an error
// instead of panicking if os_unfair_lock_lock is unavailable at run time.
func TryOSUnfairLockLock(lock unsafe.Pointer) error {
	if _oSUnfairLockLockSymbol == 0 {
		return symbolCallError("os_unfair_lock_lock", "10.12", _oSUnfairLockLockErr)
	}
	appleffi.Call1(_oSUnfairLockLockSymbol, uintptr(lock))
	return nil
}

// OSUnfairLockLock a low-level lock that allows waiters to block efficiently on contention.
//
// It panics if os_unfair_lock_lock is unavailable at run time;
// use [TryOSUnfairLockLock] to get an error instead.
//
// Introduced in macOS 10.12.
//
// See: https://developer.apple.com/documentation/os/os_unfair_lock_lock
func OSUnfairLockLock(lock unsafe.Pointer) {
	if callErr := TryOSUnfairLockLock(lock); callErr != nil {
		panic(callErr)
	}
}

var _oSUnfairLockLockWithFlagsSymbol uintptr
var _oSUnfairLockLockWithFlagsErr error

// TryOSUnfairLockLockWithFlags is like [OSUnfairLockLockWithFlags] but returns an error
// instead of panicking if os_unfair_lock_lock_with_flags is unavailable at run time.
func TryOSUnfairLockLockWithFlags(lock unsafe.Pointer, flags OSUnfairLockFlags) error {
	if _oSUnfairLockLockWithFlagsSymbol == 0 {
		return symbolCallError("os_unfair_lock_lock_with_flags", "15.0", _oSUnfairLockLockWithFlagsErr)
	}
	appleffi.Call2(_oSUnfairLockLockWithFlagsSymbol, uintptr(lock), uintptr(flags))
	return nil
}

// OSUnfairLockLockWithFlags.
//
// It panics if os_unfair_lock_lock_with_flags is unavailable at run time;
// use [TryOSUnfairLockLockWithFlags] to get an error instead.
//
// Introduced in macOS 15.0.
//
// See: https://developer.apple.com/documentation/os/os_unfair_lock_lock_with_flags
func OSUnfairLockLockWithFlags(lock unsafe.Pointer, flags OSUnfairLockFlags) {
	if callErr := TryOSUnfairLockLockWithFlags(lock, flags); callErr != nil {
		panic(callErr)
	}
}

var _oSUnfairLockTrylockSymbol uintptr
var _oSUnfairLockTrylockErr error

// TryOSUnfairLockTrylock is like [OSUnfairLockTrylock] but returns an error
// instead of panicking if os_unfair_lock_trylock is unavailable at run time.
func TryOSUnfairLockTrylock(lock unsafe.Pointer) (bool, error) {
	if _oSUnfairLockTrylockSymbol == 0 {
		return false, symbolCallError("os_unfair_lock_trylock", "10.12", _oSUnfairLockTrylockErr)
	}
	_r1 := appleffi.Call1(_oSUnfairLockTrylockSymbol, uintptr(lock))
	return byte(_r1) != 0, nil
}

// OSUnfairLockTrylock locks an unfair lock if it is not already locked.
//
// It panics if os_unfair_lock_trylock is unavailable at run time;
// use [TryOSUnfairLockTrylock] to get an error instead.
//
// Introduced in macOS 10.12.
//
// See: https://developer.apple.com/documentation/os/os_unfair_lock_trylock
func OSUnfairLockTrylock(lock unsafe.Pointer) bool {
	result, callErr := TryOSUnfairLockTrylock(lock)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oSUnfairLockUnlockSymbol uintptr
var _oSUnfairLockUnlockErr error

// TryOSUnfairLockUnlock is like [OSUnfairLockUnlock] but returns an error
// instead of panicking if os_unfair_lock_unlock is unavailable at run time.
func TryOSUnfairLockUnlock(lock unsafe.Pointer) error {
	if _oSUnfairLockUnlockSymbol == 0 {
		return symbolCallError("os_unfair_lock_unlock", "10.12", _oSUnfairLockUnlockErr)
	}
	appleffi.Call1(_oSUnfairLockUnlockSymbol, uintptr(lock))
	return nil
}

// OSUnfairLockUnlock unlocks an unfair lock.
//
// It panics if os_unfair_lock_unlock is unavailable at run time;
// use [TryOSUnfairLockUnlock] to get an error instead.
//
// Introduced in macOS 10.12.
//
// See: https://developer.apple.com/documentation/os/os_unfair_lock_unlock
func OSUnfairLockUnlock(lock unsafe.Pointer) {
	if callErr := TryOSUnfairLockUnlock(lock); callErr != nil {
		panic(callErr)
	}
}

var _oSWorkgroupCancel func(wg OSWorkgroup)
var _oSWorkgroupCancelErr error

// TryOSWorkgroupCancel is like [OSWorkgroupCancel] but returns an error
// instead of panicking if os_workgroup_cancel is unavailable at run time.
func TryOSWorkgroupCancel(wg OSWorkgroup) error {
	if _oSWorkgroupCancel == nil {
		return symbolCallError("os_workgroup_cancel", "11.0", _oSWorkgroupCancelErr)
	}
	_oSWorkgroupCancel(wg)
	return nil
}

// OSWorkgroupCancel cancels and invalidates the specified workgroup.
//
// It panics if os_workgroup_cancel is unavailable at run time;
// use [TryOSWorkgroupCancel] to get an error instead.
//
// Introduced in macOS 11.0.
//
// See: https://developer.apple.com/documentation/os/os_workgroup_cancel
func OSWorkgroupCancel(wg OSWorkgroup) {
	if callErr := TryOSWorkgroupCancel(wg); callErr != nil {
		panic(callErr)
	}
}

var _oSWorkgroupCopyPort func(wg OSWorkgroup, mach_port_out *uint32) int32
var _oSWorkgroupCopyPortErr error

// TryOSWorkgroupCopyPort is like [OSWorkgroupCopyPort] but returns an error
// instead of panicking if os_workgroup_copy_port is unavailable at run time.
func TryOSWorkgroupCopyPort(wg OSWorkgroup, mach_port_out *uint32) (int32, error) {
	if _oSWorkgroupCopyPort == nil {
		return 0, symbolCallError("os_workgroup_copy_port", "11.0", _oSWorkgroupCopyPortErr)
	}
	return _oSWorkgroupCopyPort(wg, mach_port_out), nil
}

// OSWorkgroupCopyPort returns the Mach port associated with the workgroup.
//
// It panics if os_workgroup_copy_port is unavailable at run time;
// use [TryOSWorkgroupCopyPort] to get an error instead.
//
// Introduced in macOS 11.0.
//
// See: https://developer.apple.com/documentation/os/os_workgroup_copy_port
func OSWorkgroupCopyPort(wg OSWorkgroup, mach_port_out *uint32) int32 {
	result, callErr := TryOSWorkgroupCopyPort(wg, mach_port_out)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oSWorkgroupCreateWithPort func(name string, mach_port uint32) OSWorkgroup
var _oSWorkgroupCreateWithPortErr error

// TryOSWorkgroupCreateWithPort is like [OSWorkgroupCreateWithPort] but returns an error
// instead of panicking if os_workgroup_create_with_port is unavailable at run time.
func TryOSWorkgroupCreateWithPort(name string, mach_port uint32) (OSWorkgroup, error) {
	if _oSWorkgroupCreateWithPort == nil {
		return *new(OSWorkgroup), symbolCallError("os_workgroup_create_with_port", "11.0", _oSWorkgroupCreateWithPortErr)
	}
	return _oSWorkgroupCreateWithPort(name, mach_port), nil
}

// OSWorkgroupCreateWithPort creates a new workgroup that is bound to the workgroup with the specified Mach port.
//
// It panics if os_workgroup_create_with_port is unavailable at run time;
// use [TryOSWorkgroupCreateWithPort] to get an error instead.
//
// Introduced in macOS 11.0.
//
// See: https://developer.apple.com/documentation/os/os_workgroup_create_with_port
func OSWorkgroupCreateWithPort(name string, mach_port uint32) OSWorkgroup {
	result, callErr := TryOSWorkgroupCreateWithPort(name, mach_port)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oSWorkgroupCreateWithWorkgroup func(name string, wg OSWorkgroup) OSWorkgroup
var _oSWorkgroupCreateWithWorkgroupErr error

// TryOSWorkgroupCreateWithWorkgroup is like [OSWorkgroupCreateWithWorkgroup] but returns an error
// instead of panicking if os_workgroup_create_with_workgroup is unavailable at run time.
func TryOSWorkgroupCreateWithWorkgroup(name string, wg OSWorkgroup) (OSWorkgroup, error) {
	if _oSWorkgroupCreateWithWorkgroup == nil {
		return *new(OSWorkgroup), symbolCallError("os_workgroup_create_with_workgroup", "11.0", _oSWorkgroupCreateWithWorkgroupErr)
	}
	return _oSWorkgroupCreateWithWorkgroup(name, wg), nil
}

// OSWorkgroupCreateWithWorkgroup create a new workgroup that is bound to the specified workgroup.
//
// It panics if os_workgroup_create_with_workgroup is unavailable at run time;
// use [TryOSWorkgroupCreateWithWorkgroup] to get an error instead.
//
// Introduced in macOS 11.0.
//
// See: https://developer.apple.com/documentation/os/os_workgroup_create_with_workgroup
func OSWorkgroupCreateWithWorkgroup(name string, wg OSWorkgroup) OSWorkgroup {
	result, callErr := TryOSWorkgroupCreateWithWorkgroup(name, wg)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oSWorkgroupGetWorkingArena func(wg OSWorkgroup, index_out *OSWorkgroupIndex) unsafe.Pointer
var _oSWorkgroupGetWorkingArenaErr error

// TryOSWorkgroupGetWorkingArena is like [OSWorkgroupGetWorkingArena] but returns an error
// instead of panicking if os_workgroup_get_working_arena is unavailable at run time.
func TryOSWorkgroupGetWorkingArena(wg OSWorkgroup, index_out *OSWorkgroupIndex) (unsafe.Pointer, error) {
	if _oSWorkgroupGetWorkingArena == nil {
		return nil, symbolCallError("os_workgroup_get_working_arena", "11.0", _oSWorkgroupGetWorkingArenaErr)
	}
	return _oSWorkgroupGetWorkingArena(wg, index_out), nil
}

// OSWorkgroupGetWorkingArena retrieves the workgroup’s shared data, and the thread-specific index into that data.
//
// It panics if os_workgroup_get_working_arena is unavailable at run time;
// use [TryOSWorkgroupGetWorkingArena] to get an error instead.
//
// Introduced in macOS 11.0.
//
// See: https://developer.apple.com/documentation/os/os_workgroup_get_working_arena
func OSWorkgroupGetWorkingArena(wg OSWorkgroup, index_out *OSWorkgroupIndex) unsafe.Pointer {
	result, callErr := TryOSWorkgroupGetWorkingArena(wg, index_out)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oSWorkgroupIntervalFinish func(wg OSWorkgroupInterval, data OSWorkgroupIntervalData) int32
var _oSWorkgroupIntervalFinishErr error

// TryOSWorkgroupIntervalFinish is like [OSWorkgroupIntervalFinish] but returns an error
// instead of panicking if os_workgroup_interval_finish is unavailable at run time.
func TryOSWorkgroupIntervalFinish(wg OSWorkgroupInterval, data OSWorkgroupIntervalData) (int32, error) {
	if _oSWorkgroupIntervalFinish == nil {
		return 0, symbolCallError("os_workgroup_interval_finish", "11.0", _oSWorkgroupIntervalFinishErr)
	}
	return _oSWorkgroupIntervalFinish(wg, data), nil
}

// OSWorkgroupIntervalFinish stops the current interval-based execution of the workgroup’s threads.
//
// It panics if os_workgroup_interval_finish is unavailable at run time;
// use [TryOSWorkgroupIntervalFinish] to get an error instead.
//
// Introduced in macOS 11.0.
//
// See: https://developer.apple.com/documentation/os/os_workgroup_interval_finish
func OSWorkgroupIntervalFinish(wg OSWorkgroupInterval, data OSWorkgroupIntervalData) int32 {
	result, callErr := TryOSWorkgroupIntervalFinish(wg, data)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oSWorkgroupIntervalStart func(wg OSWorkgroupInterval, start uint64, deadline uint64, data OSWorkgroupIntervalData) int32
var _oSWorkgroupIntervalStartErr error

// TryOSWorkgroupIntervalStart is like [OSWorkgroupIntervalStart] but returns an error
// instead of panicking if os_workgroup_interval_start is unavailable at run time.
func TryOSWorkgroupIntervalStart(wg OSWorkgroupInterval, start uint64, deadline uint64, data OSWorkgroupIntervalData) (int32, error) {
	if _oSWorkgroupIntervalStart == nil {
		return 0, symbolCallError("os_workgroup_interval_start", "11.0", _oSWorkgroupIntervalStartErr)
	}
	return _oSWorkgroupIntervalStart(wg, start, deadline, data), nil
}

// OSWorkgroupIntervalStart starts the regular execution of the workgroup’s threads at the specified time.
//
// It panics if os_workgroup_interval_start is unavailable at run time;
// use [TryOSWorkgroupIntervalStart] to get an error instead.
//
// Introduced in macOS 11.0.
//
// See: https://developer.apple.com/documentation/os/os_workgroup_interval_start
func OSWorkgroupIntervalStart(wg OSWorkgroupInterval, start uint64, deadline uint64, data OSWorkgroupIntervalData) int32 {
	result, callErr := TryOSWorkgroupIntervalStart(wg, start, deadline, data)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oSWorkgroupIntervalUpdate func(wg OSWorkgroupInterval, deadline uint64, data OSWorkgroupIntervalData) int32
var _oSWorkgroupIntervalUpdateErr error

// TryOSWorkgroupIntervalUpdate is like [OSWorkgroupIntervalUpdate] but returns an error
// instead of panicking if os_workgroup_interval_update is unavailable at run time.
func TryOSWorkgroupIntervalUpdate(wg OSWorkgroupInterval, deadline uint64, data OSWorkgroupIntervalData) (int32, error) {
	if _oSWorkgroupIntervalUpdate == nil {
		return 0, symbolCallError("os_workgroup_interval_update", "11.0", _oSWorkgroupIntervalUpdateErr)
	}
	return _oSWorkgroupIntervalUpdate(wg, deadline, data), nil
}

// OSWorkgroupIntervalUpdate schedules a new deadline for workgroup threads that run at regular intervals.
//
// It panics if os_workgroup_interval_update is unavailable at run time;
// use [TryOSWorkgroupIntervalUpdate] to get an error instead.
//
// Introduced in macOS 11.0.
//
// See: https://developer.apple.com/documentation/os/os_workgroup_interval_update
func OSWorkgroupIntervalUpdate(wg OSWorkgroupInterval, deadline uint64, data OSWorkgroupIntervalData) int32 {
	result, callErr := TryOSWorkgroupIntervalUpdate(wg, deadline, data)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oSWorkgroupJoin func(wg OSWorkgroup, token_out OSWorkgroupJoinToken) int32
var _oSWorkgroupJoinErr error

// TryOSWorkgroupJoin is like [OSWorkgroupJoin] but returns an error
// instead of panicking if os_workgroup_join is unavailable at run time.
func TryOSWorkgroupJoin(wg OSWorkgroup, token_out OSWorkgroupJoinToken) (int32, error) {
	if _oSWorkgroupJoin == nil {
		return 0, symbolCallError("os_workgroup_join", "11.0", _oSWorkgroupJoinErr)
	}
	return _oSWorkgroupJoin(wg, token_out), nil
}

// OSWorkgroupJoin adds the current thread to the specified workgroup.
//
// It panics if os_workgroup_join is unavailable at run time;
// use [TryOSWorkgroupJoin] to get an error instead.
//
// Introduced in macOS 11.0.
//
// See: https://developer.apple.com/documentation/os/os_workgroup_join
func OSWorkgroupJoin(wg OSWorkgroup, token_out OSWorkgroupJoinToken) int32 {
	result, callErr := TryOSWorkgroupJoin(wg, token_out)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oSWorkgroupLeave func(wg OSWorkgroup, token OSWorkgroupJoinToken)
var _oSWorkgroupLeaveErr error

// TryOSWorkgroupLeave is like [OSWorkgroupLeave] but returns an error
// instead of panicking if os_workgroup_leave is unavailable at run time.
func TryOSWorkgroupLeave(wg OSWorkgroup, token OSWorkgroupJoinToken) error {
	if _oSWorkgroupLeave == nil {
		return symbolCallError("os_workgroup_leave", "11.0", _oSWorkgroupLeaveErr)
	}
	_oSWorkgroupLeave(wg, token)
	return nil
}

// OSWorkgroupLeave removes the current thread from the workgroup it previously joined.
//
// It panics if os_workgroup_leave is unavailable at run time;
// use [TryOSWorkgroupLeave] to get an error instead.
//
// Introduced in macOS 11.0.
//
// See: https://developer.apple.com/documentation/os/os_workgroup_leave
func OSWorkgroupLeave(wg OSWorkgroup, token OSWorkgroupJoinToken) {
	if callErr := TryOSWorkgroupLeave(wg, token); callErr != nil {
		panic(callErr)
	}
}

var _oSWorkgroupMaxParallelThreads func(wg OSWorkgroup, attr OSWorkgroupMptAttr) int32
var _oSWorkgroupMaxParallelThreadsErr error

// TryOSWorkgroupMaxParallelThreads is like [OSWorkgroupMaxParallelThreads] but returns an error
// instead of panicking if os_workgroup_max_parallel_threads is unavailable at run time.
func TryOSWorkgroupMaxParallelThreads(wg OSWorkgroup, attr OSWorkgroupMptAttr) (int32, error) {
	if _oSWorkgroupMaxParallelThreads == nil {
		return 0, symbolCallError("os_workgroup_max_parallel_threads", "11.0", _oSWorkgroupMaxParallelThreadsErr)
	}
	return _oSWorkgroupMaxParallelThreads(wg, attr), nil
}

// OSWorkgroupMaxParallelThreads returns the maximum number of threads that the system recommends you add to the specified workgroup.
//
// It panics if os_workgroup_max_parallel_threads is unavailable at run time;
// use [TryOSWorkgroupMaxParallelThreads] to get an error instead.
//
// Introduced in macOS 11.0.
//
// See: https://developer.apple.com/documentation/os/os_workgroup_max_parallel_threads
func OSWorkgroupMaxParallelThreads(wg OSWorkgroup, attr OSWorkgroupMptAttr) int32 {
	result, callErr := TryOSWorkgroupMaxParallelThreads(wg, attr)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oSWorkgroupParallelCreate func(name string, attr OSWorkgroupAttr) OSWorkgroupParallel
var _oSWorkgroupParallelCreateErr error

// TryOSWorkgroupParallelCreate is like [OSWorkgroupParallelCreate] but returns an error
// instead of panicking if os_workgroup_parallel_create is unavailable at run time.
func TryOSWorkgroupParallelCreate(name string, attr OSWorkgroupAttr) (OSWorkgroupParallel, error) {
	if _oSWorkgroupParallelCreate == nil {
		return *new(OSWorkgroupParallel), symbolCallError("os_workgroup_parallel_create", "11.0", _oSWorkgroupParallelCreateErr)
	}
	return _oSWorkgroupParallelCreate(name, attr), nil
}

// OSWorkgroupParallelCreate creates a new workgroup that manges threads working on a single task in parallel.
//
// It panics if os_workgroup_parallel_create is unavailable at run time;
// use [TryOSWorkgroupParallelCreate] to get an error instead.
//
// Introduced in macOS 11.0.
//
// See: https://developer.apple.com/documentation/os/os_workgroup_parallel_create
func OSWorkgroupParallelCreate(name string, attr OSWorkgroupAttr) OSWorkgroupParallel {
	result, callErr := TryOSWorkgroupParallelCreate(name, attr)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oSWorkgroupSetWorkingArena func(wg OSWorkgroup, arena unsafe.Pointer, max_workers uint32, destructor OSWorkgroupWorkingArenaDestructor) int32
var _oSWorkgroupSetWorkingArenaErr error

// TryOSWorkgroupSetWorkingArena is like [OSWorkgroupSetWorkingArena] but returns an error
// instead of panicking if os_workgroup_set_working_arena is unavailable at run time.
func TryOSWorkgroupSetWorkingArena(wg OSWorkgroup, arena unsafe.Pointer, max_workers uint32, destructor OSWorkgroupWorkingArenaDestructor) (int32, error) {
	if _oSWorkgroupSetWorkingArena == nil {
		return 0, symbolCallError("os_workgroup_set_working_arena", "11.0", _oSWorkgroupSetWorkingArenaErr)
	}
	return _oSWorkgroupSetWorkingArena(wg, arena, max_workers, destructor), nil
}

// OSWorkgroupSetWorkingArena distributes a block of managed memory to the threads of a workgroup.
//
// It panics if os_workgroup_set_working_arena is unavailable at run time;
// use [TryOSWorkgroupSetWorkingArena] to get an error instead.
//
// Introduced in macOS 11.0.
//
// See: https://developer.apple.com/documentation/os/os_workgroup_set_working_arena
func OSWorkgroupSetWorkingArena(wg OSWorkgroup, arena unsafe.Pointer, max_workers uint32, destructor OSWorkgroupWorkingArenaDestructor) int32 {
	result, callErr := TryOSWorkgroupSetWorkingArena(wg, arena, max_workers, destructor)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oSWorkgroupTestcancel func(wg OSWorkgroup) bool
var _oSWorkgroupTestcancelErr error

// TryOSWorkgroupTestcancel is like [OSWorkgroupTestcancel] but returns an error
// instead of panicking if os_workgroup_testcancel is unavailable at run time.
func TryOSWorkgroupTestcancel(wg OSWorkgroup) (bool, error) {
	if _oSWorkgroupTestcancel == nil {
		return false, symbolCallError("os_workgroup_testcancel", "11.0", _oSWorkgroupTestcancelErr)
	}
	return _oSWorkgroupTestcancel(wg), nil
}

// OSWorkgroupTestcancel returns a Boolean value that indicates whether the workgroup is canceled.
//
// It panics if os_workgroup_testcancel is unavailable at run time;
// use [TryOSWorkgroupTestcancel] to get an error instead.
//
// Introduced in macOS 11.0.
//
// See: https://developer.apple.com/documentation/os/os_workgroup_testcancel
func OSWorkgroupTestcancel(wg OSWorkgroup) bool {
	result, callErr := TryOSWorkgroupTestcancel(wg)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

func init() {
	if frameworkHandle == 0 {
		return
	}
	registerFunc(&_oSActivityApply, &_oSActivityApplyErr, frameworkHandle, "os_activity_apply", "10.12")
	registerFunc(&_oSActivityApplyF, &_oSActivityApplyFErr, frameworkHandle, "os_activity_apply_f", "10.12")
	registerFunc(&_oSActivityEnd, &_oSActivityEndErr, frameworkHandle, "os_activity_end", "10.10")
	registerSymbol(&_oSActivityGetActiveSymbol, &_oSActivityGetActiveErr, frameworkHandle, "os_activity_get_active", "10.10")
	registerFunc(&_oSActivityGetIdentifier, &_oSActivityGetIdentifierErr, frameworkHandle, "os_activity_get_identifier", "10.12")
	registerFunc(&_oSActivityScopeEnter, &_oSActivityScopeEnterErr, frameworkHandle, "os_activity_scope_enter", "10.12")
	registerSymbol(&_oSActivityScopeLeaveSymbol, &_oSActivityScopeLeaveErr, frameworkHandle, "os_activity_scope_leave", "10.12")
	registerSymbol(&_oSLockdownModeEnabledSymbol, &_oSLockdownModeEnabledErr, frameworkHandle, "os_lockdown_mode_enabled", "27.0")
	registerFunc(&_oSLogCreate, &_oSLogCreateErr, frameworkHandle, "os_log_create", "10.12")
	registerFunc(&_oSLogIsDebugEnabled, &_oSLogIsDebugEnabledErr, frameworkHandle, "os_log_is_debug_enabled", "10.11")
	registerFunc(&_oSLogIsEnabled, &_oSLogIsEnabledErr, frameworkHandle, "os_log_is_enabled", "10.11")
	registerFunc(&_oSLogTypeEnabled, &_oSLogTypeEnabledErr, frameworkHandle, "os_log_type_enabled", "10.12")
	registerSymbol(&_oSReleaseSymbol, &_oSReleaseErr, frameworkHandle, "os_release", "10.10")
	registerSymbol(&_oSRetainSymbol, &_oSRetainErr, frameworkHandle, "os_retain", "10.10")
	registerSymbol(&_oSSecurityConfigGetSymbol, &_oSSecurityConfigGetErr, frameworkHandle, "os_security_config_get", "26.0")
	registerSymbol(&_oSSecurityConfigGetForProcSymbol, &_oSSecurityConfigGetForProcErr, frameworkHandle, "os_security_config_get_for_proc", "26.0")
	registerSymbol(&_oSSecurityConfigGetForTaskSymbol, &_oSSecurityConfigGetForTaskErr, frameworkHandle, "os_security_config_get_for_task", "26.0")
	registerFunc(&_oSSignpostEnabled, &_oSSignpostEnabledErr, frameworkHandle, "os_signpost_enabled", "10.14")
	registerFunc(&_oSSignpostIDGenerate, &_oSSignpostIDGenerateErr, frameworkHandle, "os_signpost_id_generate", "10.14")
	registerFunc(&_oSSignpostIDMakeWithPointer, &_oSSignpostIDMakeWithPointerErr, frameworkHandle, "os_signpost_id_make_with_pointer", "10.14")
	registerSymbol(&_oSSyncWaitOnAddressSymbol, &_oSSyncWaitOnAddressErr, frameworkHandle, "os_sync_wait_on_address", "14.4")
	registerSymbol(&_oSSyncWaitOnAddressWithDeadlineSymbol, &_oSSyncWaitOnAddressWithDeadlineErr, frameworkHandle, "os_sync_wait_on_address_with_deadline", "14.4")
	registerSymbol(&_oSSyncWaitOnAddressWithTimeoutSymbol, &_oSSyncWaitOnAddressWithTimeoutErr, frameworkHandle, "os_sync_wait_on_address_with_timeout", "14.4")
	registerSymbol(&_oSSyncWakeByAddressAllSymbol, &_oSSyncWakeByAddressAllErr, frameworkHandle, "os_sync_wake_by_address_all", "14.4")
	registerSymbol(&_oSSyncWakeByAddressAnySymbol, &_oSSyncWakeByAddressAnyErr, frameworkHandle, "os_sync_wake_by_address_any", "14.4")
	registerSymbol(&_oSTraceDebugEnabledSymbol, &_oSTraceDebugEnabledErr, frameworkHandle, "os_trace_debug_enabled", "10.10")
	registerSymbol(&_oSTraceInfoEnabledSymbol, &_oSTraceInfoEnabledErr, frameworkHandle, "os_trace_info_enabled", "10.12")
	registerSymbol(&_oSUnfairLockAssertNotOwnerSymbol, &_oSUnfairLockAssertNotOwnerErr, frameworkHandle, "os_unfair_lock_assert_not_owner", "10.12")
	registerSymbol(&_oSUnfairLockAssertOwnerSymbol, &_oSUnfairLockAssertOwnerErr, frameworkHandle, "os_unfair_lock_assert_owner", "10.12")
	registerSymbol(&_oSUnfairLockLockSymbol, &_oSUnfairLockLockErr, frameworkHandle, "os_unfair_lock_lock", "10.12")
	registerSymbol(&_oSUnfairLockLockWithFlagsSymbol, &_oSUnfairLockLockWithFlagsErr, frameworkHandle, "os_unfair_lock_lock_with_flags", "15.0")
	registerSymbol(&_oSUnfairLockTrylockSymbol, &_oSUnfairLockTrylockErr, frameworkHandle, "os_unfair_lock_trylock", "10.12")
	registerSymbol(&_oSUnfairLockUnlockSymbol, &_oSUnfairLockUnlockErr, frameworkHandle, "os_unfair_lock_unlock", "10.12")
	registerFunc(&_oSWorkgroupCancel, &_oSWorkgroupCancelErr, frameworkHandle, "os_workgroup_cancel", "11.0")
	registerFunc(&_oSWorkgroupCopyPort, &_oSWorkgroupCopyPortErr, frameworkHandle, "os_workgroup_copy_port", "11.0")
	registerFunc(&_oSWorkgroupCreateWithPort, &_oSWorkgroupCreateWithPortErr, frameworkHandle, "os_workgroup_create_with_port", "11.0")
	registerFunc(&_oSWorkgroupCreateWithWorkgroup, &_oSWorkgroupCreateWithWorkgroupErr, frameworkHandle, "os_workgroup_create_with_workgroup", "11.0")
	registerFunc(&_oSWorkgroupGetWorkingArena, &_oSWorkgroupGetWorkingArenaErr, frameworkHandle, "os_workgroup_get_working_arena", "11.0")
	registerFunc(&_oSWorkgroupIntervalFinish, &_oSWorkgroupIntervalFinishErr, frameworkHandle, "os_workgroup_interval_finish", "11.0")
	registerFunc(&_oSWorkgroupIntervalStart, &_oSWorkgroupIntervalStartErr, frameworkHandle, "os_workgroup_interval_start", "11.0")
	registerFunc(&_oSWorkgroupIntervalUpdate, &_oSWorkgroupIntervalUpdateErr, frameworkHandle, "os_workgroup_interval_update", "11.0")
	registerFunc(&_oSWorkgroupJoin, &_oSWorkgroupJoinErr, frameworkHandle, "os_workgroup_join", "11.0")
	registerFunc(&_oSWorkgroupLeave, &_oSWorkgroupLeaveErr, frameworkHandle, "os_workgroup_leave", "11.0")
	registerFunc(&_oSWorkgroupMaxParallelThreads, &_oSWorkgroupMaxParallelThreadsErr, frameworkHandle, "os_workgroup_max_parallel_threads", "11.0")
	registerFunc(&_oSWorkgroupParallelCreate, &_oSWorkgroupParallelCreateErr, frameworkHandle, "os_workgroup_parallel_create", "11.0")
	registerFunc(&_oSWorkgroupSetWorkingArena, &_oSWorkgroupSetWorkingArenaErr, frameworkHandle, "os_workgroup_set_working_arena", "11.0")
	registerFunc(&_oSWorkgroupTestcancel, &_oSWorkgroupTestcancelErr, frameworkHandle, "os_workgroup_testcancel", "11.0")
}
