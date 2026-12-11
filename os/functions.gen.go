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
	registerFunc(&_oSLogCreate, &_oSLogCreateErr, frameworkHandle, "os_log_create", "10.12")
	registerFunc(&_oSLogIsDebugEnabled, &_oSLogIsDebugEnabledErr, frameworkHandle, "os_log_is_debug_enabled", "10.11")
	registerFunc(&_oSLogIsEnabled, &_oSLogIsEnabledErr, frameworkHandle, "os_log_is_enabled", "10.11")
	registerFunc(&_oSLogTypeEnabled, &_oSLogTypeEnabledErr, frameworkHandle, "os_log_type_enabled", "10.12")
	registerFunc(&_oSSignpostEnabled, &_oSSignpostEnabledErr, frameworkHandle, "os_signpost_enabled", "10.14")
	registerFunc(&_oSSignpostIDGenerate, &_oSSignpostIDGenerateErr, frameworkHandle, "os_signpost_id_generate", "10.14")
	registerFunc(&_oSSignpostIDMakeWithPointer, &_oSSignpostIDMakeWithPointerErr, frameworkHandle, "os_signpost_id_make_with_pointer", "10.14")
	registerSymbol(&_oSTraceDebugEnabledSymbol, &_oSTraceDebugEnabledErr, frameworkHandle, "os_trace_debug_enabled", "10.10")
	registerSymbol(&_oSTraceInfoEnabledSymbol, &_oSTraceInfoEnabledErr, frameworkHandle, "os_trace_info_enabled", "10.12")
}
