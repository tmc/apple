// Code generated from Apple documentation for EndpointSecurity. DO NOT EDIT.

package endpointsecurity

import (
	"fmt"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/tmc/apple/internal/appleffi"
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
		return fmt.Sprintf("EndpointSecurity: symbol %s unavailable on this system (introduced in macOS %s)", e.symbol, e.introduced)
	}
	return fmt.Sprintf("EndpointSecurity: symbol %s unavailable on this system", e.symbol)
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
		return fmt.Errorf("EndpointSecurity: symbol %s unavailable because the framework could not be loaded", name)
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
			*errDst = fmt.Errorf("EndpointSecurity: register symbol %s: %v", name, r)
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

// SymbolAddress returns the address of name in EndpointSecurity, whether or not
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
		return 0, fmt.Errorf("EndpointSecurity: symbol %s unavailable because the framework could not be loaded", name)
	}
	sym, err := purego.Dlsym(frameworkHandle, name)
	if err != nil || sym == 0 {
		return 0, missingSymbolError(name, "", err)
	}
	return sym, nil
}

// SymbolAvailable reports whether the EndpointSecurity C symbol name was resolved
// in the loaded framework at startup.
func SymbolAvailable(name string) bool {
	_, err := SymbolAddress(name)
	return err == nil
}

// SymbolError returns the error from resolving the EndpointSecurity C symbol name,
// or nil if the symbol is available.
func SymbolError(name string) error {
	_, err := SymbolAddress(name)
	return err
}

// BindFunc binds the EndpointSecurity symbol name into fptr, which must be a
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
			err = fmt.Errorf("EndpointSecurity: bind symbol %s: %v", name, r)
		}
	}()
	purego.RegisterFunc(fptr, sym)
	return nil
}

func ffiBoolToUintptr(b bool) uintptr {
	if b {
		return 1
	}
	return 0
}

var _esClearCacheSymbol uintptr
var _esClearCacheErr error

// TryEsClearCache is like [EsClearCache] but returns an error
// instead of panicking if es_clear_cache is unavailable at run time.
func TryEsClearCache(client *EsClient) (EsClearCacheResult, error) {
	if _esClearCacheSymbol == 0 {
		return *new(EsClearCacheResult), symbolCallError("es_clear_cache", "10.15", _esClearCacheErr)
	}
	_r1 := appleffi.Call1(_esClearCacheSymbol, uintptr(unsafe.Pointer(client)))
	return EsClearCacheResult(_r1), nil
}

// EsClearCache clears all cached results for all clients.
//
// It panics if es_clear_cache is unavailable at run time;
// use [TryEsClearCache] to get an error instead.
//
// Introduced in macOS 10.15.
//
// See: https://developer.apple.com/documentation/EndpointSecurity/es_clear_cache(_:)
func EsClearCache(client *EsClient) EsClearCacheResult {
	result, callErr := TryEsClearCache(client)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _esCopyMessageSymbol uintptr
var _esCopyMessageErr error

// TryEsCopyMessage is like [EsCopyMessage] but returns an error
// instead of panicking if es_copy_message is unavailable at run time.
func TryEsCopyMessage(msg *EsMessage) (*EsMessage, error) {
	if _esCopyMessageSymbol == 0 {
		return nil, symbolCallError("es_copy_message", "10.15", _esCopyMessageErr)
	}
	_r1 := appleffi.Call1(_esCopyMessageSymbol, uintptr(unsafe.Pointer(msg)))
	return *(*(*EsMessage))(unsafe.Pointer(&_r1)), nil
}

// EsCopyMessage copies a message, by allocating new memory.
//
// It panics if es_copy_message is unavailable at run time;
// use [TryEsCopyMessage] to get an error instead.
//
// Introduced in macOS 10.15.
//
// Deprecated: Deprecated since macOS 11.0. Use [es_retain_message(_:)](<https://developer.apple.com/documentation/EndpointSecurity/es_retain_message(_:)>) to retain a message.
//
// See: https://developer.apple.com/documentation/EndpointSecurity/es_copy_message(_:)
func EsCopyMessage(msg *EsMessage) *EsMessage {
	result, callErr := TryEsCopyMessage(msg)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _esDeleteClientSymbol uintptr
var _esDeleteClientErr error

// TryEsDeleteClient is like [EsDeleteClient] but returns an error
// instead of panicking if es_delete_client is unavailable at run time.
func TryEsDeleteClient(client *EsClient) (EsReturn, error) {
	if _esDeleteClientSymbol == 0 {
		return *new(EsReturn), symbolCallError("es_delete_client", "10.15", _esDeleteClientErr)
	}
	_r1 := appleffi.Call1(_esDeleteClientSymbol, uintptr(unsafe.Pointer(client)))
	return EsReturn(_r1), nil
}

// EsDeleteClient destroys and disconnects a client instance from the Endpoint Security system.
//
// It panics if es_delete_client is unavailable at run time;
// use [TryEsDeleteClient] to get an error instead.
//
// Introduced in macOS 10.15.
//
// See: https://developer.apple.com/documentation/EndpointSecurity/es_delete_client(_:)
func EsDeleteClient(client *EsClient) EsReturn {
	result, callErr := TryEsDeleteClient(client)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _esExecArg func(event *EsEventExec, index uint32) EsStringToken
var _esExecArgErr error

// TryEsExecArg is like [EsExecArg] but returns an error
// instead of panicking if es_exec_arg is unavailable at run time.
func TryEsExecArg(event *EsEventExec, index uint32) (EsStringToken, error) {
	if _esExecArg == nil {
		return *new(EsStringToken), symbolCallError("es_exec_arg", "10.15", _esExecArgErr)
	}
	return _esExecArg(event, index), nil
}

// EsExecArg gets the argument at the specified position from a process execution event.
//
// It panics if es_exec_arg is unavailable at run time;
// use [TryEsExecArg] to get an error instead.
//
// Introduced in macOS 10.15.
//
// See: https://developer.apple.com/documentation/EndpointSecurity/es_exec_arg(_:_:)
func EsExecArg(event *EsEventExec, index uint32) EsStringToken {
	result, callErr := TryEsExecArg(event, index)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _esExecArgCountSymbol uintptr
var _esExecArgCountErr error

// TryEsExecArgCount is like [EsExecArgCount] but returns an error
// instead of panicking if es_exec_arg_count is unavailable at run time.
func TryEsExecArgCount(event *EsEventExec) (uint32, error) {
	if _esExecArgCountSymbol == 0 {
		return 0, symbolCallError("es_exec_arg_count", "10.15", _esExecArgCountErr)
	}
	_r1 := appleffi.Call1(_esExecArgCountSymbol, uintptr(unsafe.Pointer(event)))
	return uint32(_r1), nil
}

// EsExecArgCount gets the number of arguments from a process execution event.
//
// It panics if es_exec_arg_count is unavailable at run time;
// use [TryEsExecArgCount] to get an error instead.
//
// Introduced in macOS 10.15.
//
// See: https://developer.apple.com/documentation/EndpointSecurity/es_exec_arg_count(_:)
func EsExecArgCount(event *EsEventExec) uint32 {
	result, callErr := TryEsExecArgCount(event)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _esExecEntitlementsSymbol uintptr
var _esExecEntitlementsErr error

// TryEsExecEntitlements is like [EsExecEntitlements] but returns an error
// instead of panicking if es_exec_entitlements is unavailable at run time.
func TryEsExecEntitlements(exec *EsEventExec) (unsafe.Pointer, error) {
	if _esExecEntitlementsSymbol == 0 {
		return nil, symbolCallError("es_exec_entitlements", "27.0", _esExecEntitlementsErr)
	}
	_r1 := appleffi.Call1(_esExecEntitlementsSymbol, uintptr(unsafe.Pointer(exec)))
	return *(*unsafe.Pointer)(unsafe.Pointer(&_r1)), nil
}

// EsExecEntitlements.
//
// It panics if es_exec_entitlements is unavailable at run time;
// use [TryEsExecEntitlements] to get an error instead.
//
// Introduced in macOS 27.0.
func EsExecEntitlements(exec *EsEventExec) unsafe.Pointer {
	result, callErr := TryEsExecEntitlements(exec)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _esExecEnv func(event *EsEventExec, index uint32) EsStringToken
var _esExecEnvErr error

// TryEsExecEnv is like [EsExecEnv] but returns an error
// instead of panicking if es_exec_env is unavailable at run time.
func TryEsExecEnv(event *EsEventExec, index uint32) (EsStringToken, error) {
	if _esExecEnv == nil {
		return *new(EsStringToken), symbolCallError("es_exec_env", "10.15", _esExecEnvErr)
	}
	return _esExecEnv(event, index), nil
}

// EsExecEnv gets the environment variable at the specified position from a process execution event.
//
// It panics if es_exec_env is unavailable at run time;
// use [TryEsExecEnv] to get an error instead.
//
// Introduced in macOS 10.15.
//
// See: https://developer.apple.com/documentation/EndpointSecurity/es_exec_env(_:_:)
func EsExecEnv(event *EsEventExec, index uint32) EsStringToken {
	result, callErr := TryEsExecEnv(event, index)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _esExecEnvCountSymbol uintptr
var _esExecEnvCountErr error

// TryEsExecEnvCount is like [EsExecEnvCount] but returns an error
// instead of panicking if es_exec_env_count is unavailable at run time.
func TryEsExecEnvCount(event *EsEventExec) (uint32, error) {
	if _esExecEnvCountSymbol == 0 {
		return 0, symbolCallError("es_exec_env_count", "10.15", _esExecEnvCountErr)
	}
	_r1 := appleffi.Call1(_esExecEnvCountSymbol, uintptr(unsafe.Pointer(event)))
	return uint32(_r1), nil
}

// EsExecEnvCount gets the number of environment variables from a process execution event.
//
// It panics if es_exec_env_count is unavailable at run time;
// use [TryEsExecEnvCount] to get an error instead.
//
// Introduced in macOS 10.15.
//
// See: https://developer.apple.com/documentation/EndpointSecurity/es_exec_env_count(_:)
func EsExecEnvCount(event *EsEventExec) uint32 {
	result, callErr := TryEsExecEnvCount(event)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _esExecFdSymbol uintptr
var _esExecFdErr error

// TryEsExecFd is like [EsExecFd] but returns an error
// instead of panicking if es_exec_fd is unavailable at run time.
func TryEsExecFd(event *EsEventExec, index uint32) (*EsFd, error) {
	if _esExecFdSymbol == 0 {
		return nil, symbolCallError("es_exec_fd", "11.0", _esExecFdErr)
	}
	_r1 := appleffi.Call2(_esExecFdSymbol, uintptr(unsafe.Pointer(event)), uintptr(index))
	return *(*(*EsFd))(unsafe.Pointer(&_r1)), nil
}

// EsExecFd gets the file descriptor at the specified position from a process execution event.
//
// It panics if es_exec_fd is unavailable at run time;
// use [TryEsExecFd] to get an error instead.
//
// Introduced in macOS 11.0.
//
// See: https://developer.apple.com/documentation/EndpointSecurity/es_exec_fd(_:_:)
func EsExecFd(event *EsEventExec, index uint32) *EsFd {
	result, callErr := TryEsExecFd(event, index)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _esExecFdCountSymbol uintptr
var _esExecFdCountErr error

// TryEsExecFdCount is like [EsExecFdCount] but returns an error
// instead of panicking if es_exec_fd_count is unavailable at run time.
func TryEsExecFdCount(event *EsEventExec) (uint32, error) {
	if _esExecFdCountSymbol == 0 {
		return 0, symbolCallError("es_exec_fd_count", "11.0", _esExecFdCountErr)
	}
	_r1 := appleffi.Call1(_esExecFdCountSymbol, uintptr(unsafe.Pointer(event)))
	return uint32(_r1), nil
}

// EsExecFdCount gets the number of file descriptors from a process execution event.
//
// It panics if es_exec_fd_count is unavailable at run time;
// use [TryEsExecFdCount] to get an error instead.
//
// Introduced in macOS 11.0.
//
// See: https://developer.apple.com/documentation/EndpointSecurity/es_exec_fd_count(_:)
func EsExecFdCount(event *EsEventExec) uint32 {
	result, callErr := TryEsExecFdCount(event)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _esFreeMessageSymbol uintptr
var _esFreeMessageErr error

// TryEsFreeMessage is like [EsFreeMessage] but returns an error
// instead of panicking if es_free_message is unavailable at run time.
func TryEsFreeMessage(msg *EsMessage) error {
	if _esFreeMessageSymbol == 0 {
		return symbolCallError("es_free_message", "10.15", _esFreeMessageErr)
	}
	appleffi.Call1(_esFreeMessageSymbol, uintptr(unsafe.Pointer(msg)))
	return nil
}

// EsFreeMessage frees the memory allocated for the given message.
//
// It panics if es_free_message is unavailable at run time;
// use [TryEsFreeMessage] to get an error instead.
//
// Introduced in macOS 10.15.
//
// Deprecated: Deprecated since macOS 11.0. Use [es_release_message(_:)](<https://developer.apple.com/documentation/EndpointSecurity/es_release_message(_:)>) to release a message.
//
// See: https://developer.apple.com/documentation/EndpointSecurity/es_free_message(_:)
func EsFreeMessage(msg *EsMessage) {
	if callErr := TryEsFreeMessage(msg); callErr != nil {
		panic(callErr)
	}
}

var _esGetDeadlineMaxMillisecondsSymbol uintptr
var _esGetDeadlineMaxMillisecondsErr error

// TryEsGetDeadlineMaxMilliseconds is like [EsGetDeadlineMaxMilliseconds] but returns an error
// instead of panicking if es_get_deadline_max_milliseconds is unavailable at run time.
func TryEsGetDeadlineMaxMilliseconds(client *EsClient, event EsEventType, milliseconds *uint32) (EsReturn, error) {
	if _esGetDeadlineMaxMillisecondsSymbol == 0 {
		return *new(EsReturn), symbolCallError("es_get_deadline_max_milliseconds", "27.0", _esGetDeadlineMaxMillisecondsErr)
	}
	_r1 := appleffi.Call3(_esGetDeadlineMaxMillisecondsSymbol, uintptr(unsafe.Pointer(client)), uintptr(event), uintptr(unsafe.Pointer(milliseconds)))
	return EsReturn(_r1), nil
}

// EsGetDeadlineMaxMilliseconds.
//
// It panics if es_get_deadline_max_milliseconds is unavailable at run time;
// use [TryEsGetDeadlineMaxMilliseconds] to get an error instead.
//
// Introduced in macOS 27.0.
func EsGetDeadlineMaxMilliseconds(client *EsClient, event EsEventType, milliseconds *uint32) EsReturn {
	result, callErr := TryEsGetDeadlineMaxMilliseconds(client, event, milliseconds)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _esGetDeadlineMinMillisecondsSymbol uintptr
var _esGetDeadlineMinMillisecondsErr error

// TryEsGetDeadlineMinMilliseconds is like [EsGetDeadlineMinMilliseconds] but returns an error
// instead of panicking if es_get_deadline_min_milliseconds is unavailable at run time.
func TryEsGetDeadlineMinMilliseconds(client *EsClient, event EsEventType, milliseconds *uint32) (EsReturn, error) {
	if _esGetDeadlineMinMillisecondsSymbol == 0 {
		return *new(EsReturn), symbolCallError("es_get_deadline_min_milliseconds", "27.0", _esGetDeadlineMinMillisecondsErr)
	}
	_r1 := appleffi.Call3(_esGetDeadlineMinMillisecondsSymbol, uintptr(unsafe.Pointer(client)), uintptr(event), uintptr(unsafe.Pointer(milliseconds)))
	return EsReturn(_r1), nil
}

// EsGetDeadlineMinMilliseconds.
//
// It panics if es_get_deadline_min_milliseconds is unavailable at run time;
// use [TryEsGetDeadlineMinMilliseconds] to get an error instead.
//
// Introduced in macOS 27.0.
func EsGetDeadlineMinMilliseconds(client *EsClient, event EsEventType, milliseconds *uint32) EsReturn {
	result, callErr := TryEsGetDeadlineMinMilliseconds(client, event, milliseconds)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _esGetDeadlineMissModeSymbol uintptr
var _esGetDeadlineMissModeErr error

// TryEsGetDeadlineMissMode is like [EsGetDeadlineMissMode] but returns an error
// instead of panicking if es_get_deadline_miss_mode is unavailable at run time.
func TryEsGetDeadlineMissMode(client *EsClient, mode unsafe.Pointer) (EsReturn, error) {
	if _esGetDeadlineMissModeSymbol == 0 {
		return *new(EsReturn), symbolCallError("es_get_deadline_miss_mode", "27.0", _esGetDeadlineMissModeErr)
	}
	_r1 := appleffi.Call2(_esGetDeadlineMissModeSymbol, uintptr(unsafe.Pointer(client)), uintptr(mode))
	return EsReturn(_r1), nil
}

// EsGetDeadlineMissMode.
//
// It panics if es_get_deadline_miss_mode is unavailable at run time;
// use [TryEsGetDeadlineMissMode] to get an error instead.
//
// Introduced in macOS 27.0.
func EsGetDeadlineMissMode(client *EsClient, mode unsafe.Pointer) EsReturn {
	result, callErr := TryEsGetDeadlineMissMode(client, mode)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _esInvertMutingSymbol uintptr
var _esInvertMutingErr error

// TryEsInvertMuting is like [EsInvertMuting] but returns an error
// instead of panicking if es_invert_muting is unavailable at run time.
func TryEsInvertMuting(client *EsClient, mute_type EsMuteInversionType) (EsReturn, error) {
	if _esInvertMutingSymbol == 0 {
		return *new(EsReturn), symbolCallError("es_invert_muting", "13.0", _esInvertMutingErr)
	}
	_r1 := appleffi.Call2(_esInvertMutingSymbol, uintptr(unsafe.Pointer(client)), uintptr(mute_type))
	return EsReturn(_r1), nil
}

// EsInvertMuting.
//
// It panics if es_invert_muting is unavailable at run time;
// use [TryEsInvertMuting] to get an error instead.
//
// Introduced in macOS 13.0.
//
// See: https://developer.apple.com/documentation/EndpointSecurity/es_invert_muting(_:_:)
func EsInvertMuting(client *EsClient, mute_type EsMuteInversionType) EsReturn {
	result, callErr := TryEsInvertMuting(client, mute_type)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _esMessageSizeSymbol uintptr
var _esMessageSizeErr error

// TryEsMessageSize is like [EsMessageSize] but returns an error
// instead of panicking if es_message_size is unavailable at run time.
func TryEsMessageSize(msg *EsMessage) (uintptr, error) {
	if _esMessageSizeSymbol == 0 {
		return 0, symbolCallError("es_message_size", "10.15", _esMessageSizeErr)
	}
	_r1 := appleffi.Call1(_esMessageSizeSymbol, uintptr(unsafe.Pointer(msg)))
	return _r1, nil
}

// EsMessageSize calculates the size of a message structure.
//
// It panics if es_message_size is unavailable at run time;
// use [TryEsMessageSize] to get an error instead.
//
// Introduced in macOS 10.15.
//
// Deprecated: Deprecated since macOS 11.0. Use [es_retain_message(_:)](<https://developer.apple.com/documentation/EndpointSecurity/es_retain_message(_:)>) to retain a message. Don’t use [es_message_size(_:)](<https://developer.apple.com/documentation/EndpointSecurity/es_message_size(_:)>) in conjunction with attempting to copy a message; doing so will result in use-after-free bugs.
//
// See: https://developer.apple.com/documentation/EndpointSecurity/es_message_size(_:)
func EsMessageSize(msg *EsMessage) uintptr {
	result, callErr := TryEsMessageSize(msg)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _esMutePath func(client *EsClient, path string, type_ EsMutePathType) EsReturn
var _esMutePathErr error

// TryEsMutePath is like [EsMutePath] but returns an error
// instead of panicking if es_mute_path is unavailable at run time.
func TryEsMutePath(client *EsClient, path string, type_ EsMutePathType) (EsReturn, error) {
	if _esMutePath == nil {
		return *new(EsReturn), symbolCallError("es_mute_path", "12.0", _esMutePathErr)
	}
	return _esMutePath(client, path, type_), nil
}

// EsMutePath suppresses events from executables that match a given path.
//
// It panics if es_mute_path is unavailable at run time;
// use [TryEsMutePath] to get an error instead.
//
// Introduced in macOS 12.0.
//
// See: https://developer.apple.com/documentation/EndpointSecurity/es_mute_path(_:_:_:)
func EsMutePath(client *EsClient, path string, type_ EsMutePathType) EsReturn {
	result, callErr := TryEsMutePath(client, path, type_)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _esMutePathEvents func(client *EsClient, path string, type_ EsMutePathType, events *EsEventType, event_count uintptr) EsReturn
var _esMutePathEventsErr error

// TryEsMutePathEvents is like [EsMutePathEvents] but returns an error
// instead of panicking if es_mute_path_events is unavailable at run time.
func TryEsMutePathEvents(client *EsClient, path string, type_ EsMutePathType, events *EsEventType, event_count uintptr) (EsReturn, error) {
	if _esMutePathEvents == nil {
		return *new(EsReturn), symbolCallError("es_mute_path_events", "12.0", _esMutePathEventsErr)
	}
	return _esMutePathEvents(client, path, type_, events, event_count), nil
}

// EsMutePathEvents suppresses a subset of events from executables that match a given path.
//
// It panics if es_mute_path_events is unavailable at run time;
// use [TryEsMutePathEvents] to get an error instead.
//
// Introduced in macOS 12.0.
//
// See: https://developer.apple.com/documentation/EndpointSecurity/es_mute_path_events(_:_:_:_:_:)
func EsMutePathEvents(client *EsClient, path string, type_ EsMutePathType, events *EsEventType, event_count uintptr) EsReturn {
	result, callErr := TryEsMutePathEvents(client, path, type_, events, event_count)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _esMutePathLiteral func(client *EsClient, path_literal string) EsReturn
var _esMutePathLiteralErr error

// TryEsMutePathLiteral is like [EsMutePathLiteral] but returns an error
// instead of panicking if es_mute_path_literal is unavailable at run time.
func TryEsMutePathLiteral(client *EsClient, path_literal string) (EsReturn, error) {
	if _esMutePathLiteral == nil {
		return *new(EsReturn), symbolCallError("es_mute_path_literal", "10.15", _esMutePathLiteralErr)
	}
	return _esMutePathLiteral(client, path_literal), nil
}

// EsMutePathLiteral suppresses events from executables matching a path literal.
//
// It panics if es_mute_path_literal is unavailable at run time;
// use [TryEsMutePathLiteral] to get an error instead.
//
// Introduced in macOS 10.15.
//
// Deprecated: Deprecated since macOS 12.0. Use [es_mute_path(_:_:_:)](<https://developer.apple.com/documentation/EndpointSecurity/es_mute_path(_:_:_:)>) or [es_mute_path_events(_:_:_:_:_:)](<https://developer.apple.com/documentation/EndpointSecurity/es_mute_path_events(_:_:_:_:_:)>) instead.
//
// See: https://developer.apple.com/documentation/EndpointSecurity/es_mute_path_literal(_:_:)
func EsMutePathLiteral(client *EsClient, path_literal string) EsReturn {
	result, callErr := TryEsMutePathLiteral(client, path_literal)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _esMutePathPrefix func(client *EsClient, path_prefix string) EsReturn
var _esMutePathPrefixErr error

// TryEsMutePathPrefix is like [EsMutePathPrefix] but returns an error
// instead of panicking if es_mute_path_prefix is unavailable at run time.
func TryEsMutePathPrefix(client *EsClient, path_prefix string) (EsReturn, error) {
	if _esMutePathPrefix == nil {
		return *new(EsReturn), symbolCallError("es_mute_path_prefix", "10.15", _esMutePathPrefixErr)
	}
	return _esMutePathPrefix(client, path_prefix), nil
}

// EsMutePathPrefix suppresses events from executables matching a path prefix.
//
// It panics if es_mute_path_prefix is unavailable at run time;
// use [TryEsMutePathPrefix] to get an error instead.
//
// Introduced in macOS 10.15.
//
// Deprecated: Deprecated since macOS 12.0. Use [es_mute_path(_:_:_:)](<https://developer.apple.com/documentation/EndpointSecurity/es_mute_path(_:_:_:)>) or [es_mute_path_events(_:_:_:_:_:)](<https://developer.apple.com/documentation/EndpointSecurity/es_mute_path_events(_:_:_:_:_:)>) instead.
//
// See: https://developer.apple.com/documentation/EndpointSecurity/es_mute_path_prefix(_:_:)
func EsMutePathPrefix(client *EsClient, path_prefix string) EsReturn {
	result, callErr := TryEsMutePathPrefix(client, path_prefix)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _esMuteProcessSymbol uintptr
var _esMuteProcessErr error

// TryEsMuteProcess is like [EsMuteProcess] but returns an error
// instead of panicking if es_mute_process is unavailable at run time.
func TryEsMuteProcess(client *EsClient, audit_token *struct{ Val [8]uint32 }) (EsReturn, error) {
	if _esMuteProcessSymbol == 0 {
		return *new(EsReturn), symbolCallError("es_mute_process", "10.15", _esMuteProcessErr)
	}
	_r1 := appleffi.Call2(_esMuteProcessSymbol, uintptr(unsafe.Pointer(client)), uintptr(unsafe.Pointer(audit_token)))
	return EsReturn(_r1), nil
}

// EsMuteProcess suppresses events from a given process.
//
// It panics if es_mute_process is unavailable at run time;
// use [TryEsMuteProcess] to get an error instead.
//
// Introduced in macOS 10.15.
//
// See: https://developer.apple.com/documentation/EndpointSecurity/es_mute_process(_:_:)
func EsMuteProcess(client *EsClient, audit_token *struct{ Val [8]uint32 }) EsReturn {
	result, callErr := TryEsMuteProcess(client, audit_token)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _esMuteProcessEventsSymbol uintptr
var _esMuteProcessEventsErr error

// TryEsMuteProcessEvents is like [EsMuteProcessEvents] but returns an error
// instead of panicking if es_mute_process_events is unavailable at run time.
func TryEsMuteProcessEvents(client *EsClient, audit_token *struct{ Val [8]uint32 }, events *EsEventType, event_count uintptr) (EsReturn, error) {
	if _esMuteProcessEventsSymbol == 0 {
		return *new(EsReturn), symbolCallError("es_mute_process_events", "12.0", _esMuteProcessEventsErr)
	}
	_r1 := appleffi.Call4(_esMuteProcessEventsSymbol, uintptr(unsafe.Pointer(client)), uintptr(unsafe.Pointer(audit_token)), uintptr(unsafe.Pointer(events)), event_count)
	return EsReturn(_r1), nil
}

// EsMuteProcessEvents suppresses a subset of events from a given process.
//
// It panics if es_mute_process_events is unavailable at run time;
// use [TryEsMuteProcessEvents] to get an error instead.
//
// Introduced in macOS 12.0.
//
// See: https://developer.apple.com/documentation/EndpointSecurity/es_mute_process_events(_:_:_:_:)
func EsMuteProcessEvents(client *EsClient, audit_token *struct{ Val [8]uint32 }, events *EsEventType, event_count uintptr) EsReturn {
	result, callErr := TryEsMuteProcessEvents(client, audit_token, events, event_count)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _esMutedPathsEventsSymbol uintptr
var _esMutedPathsEventsErr error

// TryEsMutedPathsEvents is like [EsMutedPathsEvents] but returns an error
// instead of panicking if es_muted_paths_events is unavailable at run time.
func TryEsMutedPathsEvents(client *EsClient, muted_paths **EsMutedPaths) (EsReturn, error) {
	if _esMutedPathsEventsSymbol == 0 {
		return *new(EsReturn), symbolCallError("es_muted_paths_events", "12.0", _esMutedPathsEventsErr)
	}
	_r1 := appleffi.Call2(_esMutedPathsEventsSymbol, uintptr(unsafe.Pointer(client)), uintptr(unsafe.Pointer(muted_paths)))
	return EsReturn(_r1), nil
}

// EsMutedPathsEvents retrieve a list of all muted paths.
//
// It panics if es_muted_paths_events is unavailable at run time;
// use [TryEsMutedPathsEvents] to get an error instead.
//
// Introduced in macOS 12.0.
//
// See: https://developer.apple.com/documentation/EndpointSecurity/es_muted_paths_events(_:_:)
func EsMutedPathsEvents(client *EsClient, muted_paths **EsMutedPaths) EsReturn {
	result, callErr := TryEsMutedPathsEvents(client, muted_paths)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _esMutedProcessesFuncSymbol uintptr
var _esMutedProcessesFuncErr error

// TryEsMutedProcessesFunc is like [EsMutedProcessesFunc] but returns an error
// instead of panicking if es_muted_processes is unavailable at run time.
func TryEsMutedProcessesFunc(client *EsClient, count *uintptr, audit_tokens **struct{ Val [8]uint32 }) (EsReturn, error) {
	if _esMutedProcessesFuncSymbol == 0 {
		return *new(EsReturn), symbolCallError("es_muted_processes", "10.15", _esMutedProcessesFuncErr)
	}
	_r1 := appleffi.Call3(_esMutedProcessesFuncSymbol, uintptr(unsafe.Pointer(client)), uintptr(unsafe.Pointer(count)), uintptr(unsafe.Pointer(audit_tokens)))
	return EsReturn(_r1), nil
}

// EsMutedProcessesFunc generates a list of muted processes.
//
// It panics if es_muted_processes is unavailable at run time;
// use [TryEsMutedProcessesFunc] to get an error instead.
//
// Introduced in macOS 10.15.
//
// Deprecated: Deprecated since macOS 12.0. Use [es_muted_processes_events(_:_:)](<https://developer.apple.com/documentation/EndpointSecurity/es_muted_processes_events(_:_:)>) instead.
//
// See: https://developer.apple.com/documentation/EndpointSecurity/es_muted_processes(_:_:_:)
func EsMutedProcessesFunc(client *EsClient, count *uintptr, audit_tokens **struct{ Val [8]uint32 }) EsReturn {
	result, callErr := TryEsMutedProcessesFunc(client, count, audit_tokens)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _esMutedProcessesEventsSymbol uintptr
var _esMutedProcessesEventsErr error

// TryEsMutedProcessesEvents is like [EsMutedProcessesEvents] but returns an error
// instead of panicking if es_muted_processes_events is unavailable at run time.
func TryEsMutedProcessesEvents(client *EsClient, muted_processes **EsMutedProcesses) (EsReturn, error) {
	if _esMutedProcessesEventsSymbol == 0 {
		return *new(EsReturn), symbolCallError("es_muted_processes_events", "12.0", _esMutedProcessesEventsErr)
	}
	_r1 := appleffi.Call2(_esMutedProcessesEventsSymbol, uintptr(unsafe.Pointer(client)), uintptr(unsafe.Pointer(muted_processes)))
	return EsReturn(_r1), nil
}

// EsMutedProcessesEvents retrieve a list of all muted processes.
//
// It panics if es_muted_processes_events is unavailable at run time;
// use [TryEsMutedProcessesEvents] to get an error instead.
//
// Introduced in macOS 12.0.
//
// See: https://developer.apple.com/documentation/EndpointSecurity/es_muted_processes_events(_:_:)
func EsMutedProcessesEvents(client *EsClient, muted_processes **EsMutedProcesses) EsReturn {
	result, callErr := TryEsMutedProcessesEvents(client, muted_processes)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _esMutingInvertedSymbol uintptr
var _esMutingInvertedErr error

// TryEsMutingInverted is like [EsMutingInverted] but returns an error
// instead of panicking if es_muting_inverted is unavailable at run time.
func TryEsMutingInverted(client *EsClient, mute_type EsMuteInversionType) (EsMuteInvertedReturn, error) {
	if _esMutingInvertedSymbol == 0 {
		return *new(EsMuteInvertedReturn), symbolCallError("es_muting_inverted", "13.0", _esMutingInvertedErr)
	}
	_r1 := appleffi.Call2(_esMutingInvertedSymbol, uintptr(unsafe.Pointer(client)), uintptr(mute_type))
	return EsMuteInvertedReturn(_r1), nil
}

// EsMutingInverted.
//
// It panics if es_muting_inverted is unavailable at run time;
// use [TryEsMutingInverted] to get an error instead.
//
// Introduced in macOS 13.0.
//
// See: https://developer.apple.com/documentation/EndpointSecurity/es_muting_inverted(_:_:)
func EsMutingInverted(client *EsClient, mute_type EsMuteInversionType) EsMuteInvertedReturn {
	result, callErr := TryEsMutingInverted(client, mute_type)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _esNewClient func(client **Es_client_t, handler unsafe.Pointer) EsNewClientResult
var _esNewClientErr error

// TryEsNewClient is like [EsNewClient] but returns an error
// instead of panicking if es_new_client is unavailable at run time.
func TryEsNewClient(client **Es_client_t, handler func(*Es_client_t, *Es_message_t)) (EsNewClientResult, error) {
	if _esNewClient == nil {
		return *new(EsNewClientResult), symbolCallError("es_new_client", "10.15", _esNewClientErr)
	}
	_block0Value := objc.NewBlock(func(_ objc.Block, blockArg0 *Es_client_t, blockArg1 *Es_message_t) { handler(blockArg0, blockArg1) })
	defer _block0Value.Release()
	_block0 := unsafe.Pointer(_block0Value)
	return _esNewClient(client, _block0), nil
}

// EsNewClient creates a new client instance and connects it to the Endpoint Security system.
//
// It panics if es_new_client is unavailable at run time;
// use [TryEsNewClient] to get an error instead.
//
// Introduced in macOS 10.15.
//
// See: https://developer.apple.com/documentation/EndpointSecurity/es_new_client(_:_:)
func EsNewClient(client **Es_client_t, handler func(*Es_client_t, *Es_message_t)) EsNewClientResult {
	result, callErr := TryEsNewClient(client, handler)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _esNewDescendantsClient func(client **EsClient, handler unsafe.Pointer) EsNewClientResult
var _esNewDescendantsClientErr error

// TryEsNewDescendantsClient is like [EsNewDescendantsClient] but returns an error
// instead of panicking if es_new_descendants_client is unavailable at run time.
func TryEsNewDescendantsClient(client **EsClient, handler func(*Es_client_t, *Es_message_t)) (EsNewClientResult, error) {
	if _esNewDescendantsClient == nil {
		return *new(EsNewClientResult), symbolCallError("es_new_descendants_client", "27.0", _esNewDescendantsClientErr)
	}
	_block0Value := objc.NewBlock(func(_ objc.Block, blockArg0 *Es_client_t, blockArg1 *Es_message_t) { handler(blockArg0, blockArg1) })
	defer _block0Value.Release()
	_block0 := unsafe.Pointer(_block0Value)
	return _esNewDescendantsClient(client, _block0), nil
}

// EsNewDescendantsClient.
//
// It panics if es_new_descendants_client is unavailable at run time;
// use [TryEsNewDescendantsClient] to get an error instead.
//
// Introduced in macOS 27.0.
func EsNewDescendantsClient(client **EsClient, handler func(*Es_client_t, *Es_message_t)) EsNewClientResult {
	result, callErr := TryEsNewDescendantsClient(client, handler)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _esReleaseMessageSymbol uintptr
var _esReleaseMessageErr error

// TryEsReleaseMessage is like [EsReleaseMessage] but returns an error
// instead of panicking if es_release_message is unavailable at run time.
func TryEsReleaseMessage(msg *EsMessage) error {
	if _esReleaseMessageSymbol == 0 {
		return symbolCallError("es_release_message", "11.0", _esReleaseMessageErr)
	}
	appleffi.Call1(_esReleaseMessageSymbol, uintptr(unsafe.Pointer(msg)))
	return nil
}

// EsReleaseMessage releases a previously-retained message.
//
// It panics if es_release_message is unavailable at run time;
// use [TryEsReleaseMessage] to get an error instead.
//
// Introduced in macOS 11.0.
//
// See: https://developer.apple.com/documentation/EndpointSecurity/es_release_message(_:)
func EsReleaseMessage(msg *EsMessage) {
	if callErr := TryEsReleaseMessage(msg); callErr != nil {
		panic(callErr)
	}
}

var _esReleaseMutedPathsSymbol uintptr
var _esReleaseMutedPathsErr error

// TryEsReleaseMutedPaths is like [EsReleaseMutedPaths] but returns an error
// instead of panicking if es_release_muted_paths is unavailable at run time.
func TryEsReleaseMutedPaths(muted_paths *EsMutedPaths) error {
	if _esReleaseMutedPathsSymbol == 0 {
		return symbolCallError("es_release_muted_paths", "12.0", _esReleaseMutedPathsErr)
	}
	appleffi.Call1(_esReleaseMutedPathsSymbol, uintptr(unsafe.Pointer(muted_paths)))
	return nil
}

// EsReleaseMutedPaths frees resources associated with a set of previously-retrieved muted paths.
//
// It panics if es_release_muted_paths is unavailable at run time;
// use [TryEsReleaseMutedPaths] to get an error instead.
//
// Introduced in macOS 12.0.
//
// See: https://developer.apple.com/documentation/EndpointSecurity/es_release_muted_paths(_:)
func EsReleaseMutedPaths(muted_paths *EsMutedPaths) {
	if callErr := TryEsReleaseMutedPaths(muted_paths); callErr != nil {
		panic(callErr)
	}
}

var _esReleaseMutedProcessesSymbol uintptr
var _esReleaseMutedProcessesErr error

// TryEsReleaseMutedProcesses is like [EsReleaseMutedProcesses] but returns an error
// instead of panicking if es_release_muted_processes is unavailable at run time.
func TryEsReleaseMutedProcesses(muted_processes *EsMutedProcesses) error {
	if _esReleaseMutedProcessesSymbol == 0 {
		return symbolCallError("es_release_muted_processes", "12.0", _esReleaseMutedProcessesErr)
	}
	appleffi.Call1(_esReleaseMutedProcessesSymbol, uintptr(unsafe.Pointer(muted_processes)))
	return nil
}

// EsReleaseMutedProcesses frees resources associated with a set of previously-retrieved muted processes.
//
// It panics if es_release_muted_processes is unavailable at run time;
// use [TryEsReleaseMutedProcesses] to get an error instead.
//
// Introduced in macOS 12.0.
//
// See: https://developer.apple.com/documentation/EndpointSecurity/es_release_muted_processes(_:)
func EsReleaseMutedProcesses(muted_processes *EsMutedProcesses) {
	if callErr := TryEsReleaseMutedProcesses(muted_processes); callErr != nil {
		panic(callErr)
	}
}

var _esRespondAuthResultSymbol uintptr
var _esRespondAuthResultErr error

// TryEsRespondAuthResult is like [EsRespondAuthResult] but returns an error
// instead of panicking if es_respond_auth_result is unavailable at run time.
func TryEsRespondAuthResult(client *EsClient, message *EsMessage, result EsAuthResult, cache bool) (EsRespondResult, error) {
	if _esRespondAuthResultSymbol == 0 {
		return *new(EsRespondResult), symbolCallError("es_respond_auth_result", "10.15", _esRespondAuthResultErr)
	}
	_r1 := appleffi.Call4(_esRespondAuthResultSymbol, uintptr(unsafe.Pointer(client)), uintptr(unsafe.Pointer(message)), uintptr(result), ffiBoolToUintptr(cache))
	return EsRespondResult(_r1), nil
}

// EsRespondAuthResult responds to an event that requires an authorization response.
//
// It panics if es_respond_auth_result is unavailable at run time;
// use [TryEsRespondAuthResult] to get an error instead.
//
// Introduced in macOS 10.15.
//
// See: https://developer.apple.com/documentation/EndpointSecurity/es_respond_auth_result(_:_:_:_:)
func EsRespondAuthResult(client *EsClient, message *EsMessage, result EsAuthResult, cache bool) EsRespondResult {
	result0, callErr := TryEsRespondAuthResult(client, message, result, cache)
	if callErr != nil {
		panic(callErr)
	}
	return result0
}

var _esRespondFlagsResultSymbol uintptr
var _esRespondFlagsResultErr error

// TryEsRespondFlagsResult is like [EsRespondFlagsResult] but returns an error
// instead of panicking if es_respond_flags_result is unavailable at run time.
func TryEsRespondFlagsResult(client *EsClient, message *EsMessage, authorized_flags uint32, cache bool) (EsRespondResult, error) {
	if _esRespondFlagsResultSymbol == 0 {
		return *new(EsRespondResult), symbolCallError("es_respond_flags_result", "10.15", _esRespondFlagsResultErr)
	}
	_r1 := appleffi.Call4(_esRespondFlagsResultSymbol, uintptr(unsafe.Pointer(client)), uintptr(unsafe.Pointer(message)), uintptr(authorized_flags), ffiBoolToUintptr(cache))
	return EsRespondResult(_r1), nil
}

// EsRespondFlagsResult responds to an event that requires authorization flags as a response.
//
// It panics if es_respond_flags_result is unavailable at run time;
// use [TryEsRespondFlagsResult] to get an error instead.
//
// Introduced in macOS 10.15.
//
// See: https://developer.apple.com/documentation/EndpointSecurity/es_respond_flags_result(_:_:_:_:)
func EsRespondFlagsResult(client *EsClient, message *EsMessage, authorized_flags uint32, cache bool) EsRespondResult {
	result, callErr := TryEsRespondFlagsResult(client, message, authorized_flags, cache)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _esRetainMessageSymbol uintptr
var _esRetainMessageErr error

// TryEsRetainMessage is like [EsRetainMessage] but returns an error
// instead of panicking if es_retain_message is unavailable at run time.
func TryEsRetainMessage(msg *EsMessage) error {
	if _esRetainMessageSymbol == 0 {
		return symbolCallError("es_retain_message", "11.0", _esRetainMessageErr)
	}
	appleffi.Call1(_esRetainMessageSymbol, uintptr(unsafe.Pointer(msg)))
	return nil
}

// EsRetainMessage retains the given message, extending its lifetime until released.
//
// It panics if es_retain_message is unavailable at run time;
// use [TryEsRetainMessage] to get an error instead.
//
// Introduced in macOS 11.0.
//
// See: https://developer.apple.com/documentation/EndpointSecurity/es_retain_message(_:)
func EsRetainMessage(msg *EsMessage) {
	if callErr := TryEsRetainMessage(msg); callErr != nil {
		panic(callErr)
	}
}

var _esSetDeadlineMaxMillisecondsSymbol uintptr
var _esSetDeadlineMaxMillisecondsErr error

// TryEsSetDeadlineMaxMilliseconds is like [EsSetDeadlineMaxMilliseconds] but returns an error
// instead of panicking if es_set_deadline_max_milliseconds is unavailable at run time.
func TryEsSetDeadlineMaxMilliseconds(client *EsClient, events *EsEventType, event_count uint32, milliseconds uint32) (EsReturn, error) {
	if _esSetDeadlineMaxMillisecondsSymbol == 0 {
		return *new(EsReturn), symbolCallError("es_set_deadline_max_milliseconds", "27.0", _esSetDeadlineMaxMillisecondsErr)
	}
	_r1 := appleffi.Call4(_esSetDeadlineMaxMillisecondsSymbol, uintptr(unsafe.Pointer(client)), uintptr(unsafe.Pointer(events)), uintptr(event_count), uintptr(milliseconds))
	return EsReturn(_r1), nil
}

// EsSetDeadlineMaxMilliseconds.
//
// It panics if es_set_deadline_max_milliseconds is unavailable at run time;
// use [TryEsSetDeadlineMaxMilliseconds] to get an error instead.
//
// Introduced in macOS 27.0.
func EsSetDeadlineMaxMilliseconds(client *EsClient, events *EsEventType, event_count uint32, milliseconds uint32) EsReturn {
	result, callErr := TryEsSetDeadlineMaxMilliseconds(client, events, event_count, milliseconds)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _esSetDeadlineMinMillisecondsSymbol uintptr
var _esSetDeadlineMinMillisecondsErr error

// TryEsSetDeadlineMinMilliseconds is like [EsSetDeadlineMinMilliseconds] but returns an error
// instead of panicking if es_set_deadline_min_milliseconds is unavailable at run time.
func TryEsSetDeadlineMinMilliseconds(client *EsClient, events *EsEventType, event_count uint32, milliseconds uint32) (EsReturn, error) {
	if _esSetDeadlineMinMillisecondsSymbol == 0 {
		return *new(EsReturn), symbolCallError("es_set_deadline_min_milliseconds", "27.0", _esSetDeadlineMinMillisecondsErr)
	}
	_r1 := appleffi.Call4(_esSetDeadlineMinMillisecondsSymbol, uintptr(unsafe.Pointer(client)), uintptr(unsafe.Pointer(events)), uintptr(event_count), uintptr(milliseconds))
	return EsReturn(_r1), nil
}

// EsSetDeadlineMinMilliseconds.
//
// It panics if es_set_deadline_min_milliseconds is unavailable at run time;
// use [TryEsSetDeadlineMinMilliseconds] to get an error instead.
//
// Introduced in macOS 27.0.
func EsSetDeadlineMinMilliseconds(client *EsClient, events *EsEventType, event_count uint32, milliseconds uint32) EsReturn {
	result, callErr := TryEsSetDeadlineMinMilliseconds(client, events, event_count, milliseconds)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _esSetDeadlineMissModeSymbol uintptr
var _esSetDeadlineMissModeErr error

// TryEsSetDeadlineMissMode is like [EsSetDeadlineMissMode] but returns an error
// instead of panicking if es_set_deadline_miss_mode is unavailable at run time.
func TryEsSetDeadlineMissMode(client *EsClient, mode unsafe.Pointer) (EsReturn, error) {
	if _esSetDeadlineMissModeSymbol == 0 {
		return *new(EsReturn), symbolCallError("es_set_deadline_miss_mode", "27.0", _esSetDeadlineMissModeErr)
	}
	_r1 := appleffi.Call2(_esSetDeadlineMissModeSymbol, uintptr(unsafe.Pointer(client)), uintptr(mode))
	return EsReturn(_r1), nil
}

// EsSetDeadlineMissMode.
//
// It panics if es_set_deadline_miss_mode is unavailable at run time;
// use [TryEsSetDeadlineMissMode] to get an error instead.
//
// Introduced in macOS 27.0.
func EsSetDeadlineMissMode(client *EsClient, mode unsafe.Pointer) EsReturn {
	result, callErr := TryEsSetDeadlineMissMode(client, mode)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _esSubscribeSymbol uintptr
var _esSubscribeErr error

// TryEsSubscribe is like [EsSubscribe] but returns an error
// instead of panicking if es_subscribe is unavailable at run time.
func TryEsSubscribe(client *EsClient, events *EsEventType, event_count uint32) (EsReturn, error) {
	if _esSubscribeSymbol == 0 {
		return *new(EsReturn), symbolCallError("es_subscribe", "10.15", _esSubscribeErr)
	}
	_r1 := appleffi.Call3(_esSubscribeSymbol, uintptr(unsafe.Pointer(client)), uintptr(unsafe.Pointer(events)), uintptr(event_count))
	return EsReturn(_r1), nil
}

// EsSubscribe subscribes a client to a set of events.
//
// It panics if es_subscribe is unavailable at run time;
// use [TryEsSubscribe] to get an error instead.
//
// Introduced in macOS 10.15.
//
// See: https://developer.apple.com/documentation/EndpointSecurity/es_subscribe(_:_:_:)
func EsSubscribe(client *EsClient, events *EsEventType, event_count uint32) EsReturn {
	result, callErr := TryEsSubscribe(client, events, event_count)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _esSubscriptionsSymbol uintptr
var _esSubscriptionsErr error

// TryEsSubscriptions is like [EsSubscriptions] but returns an error
// instead of panicking if es_subscriptions is unavailable at run time.
func TryEsSubscriptions(client *EsClient, count *uintptr, subscriptions **EsEventType) (EsReturn, error) {
	if _esSubscriptionsSymbol == 0 {
		return *new(EsReturn), symbolCallError("es_subscriptions", "10.15", _esSubscriptionsErr)
	}
	_r1 := appleffi.Call3(_esSubscriptionsSymbol, uintptr(unsafe.Pointer(client)), uintptr(unsafe.Pointer(count)), uintptr(unsafe.Pointer(subscriptions)))
	return EsReturn(_r1), nil
}

// EsSubscriptions returns a list of the client’s subscriptions.
//
// It panics if es_subscriptions is unavailable at run time;
// use [TryEsSubscriptions] to get an error instead.
//
// Introduced in macOS 10.15.
//
// See: https://developer.apple.com/documentation/EndpointSecurity/es_subscriptions(_:_:_:)
func EsSubscriptions(client *EsClient, count *uintptr, subscriptions **EsEventType) EsReturn {
	result, callErr := TryEsSubscriptions(client, count, subscriptions)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _esSyncClient func(client *EsClient, block func()) EsReturn
var _esSyncClientErr error

// TryEsSyncClient is like [EsSyncClient] but returns an error
// instead of panicking if es_sync_client is unavailable at run time.
func TryEsSyncClient(client *EsClient, block func()) (EsReturn, error) {
	if _esSyncClient == nil {
		return *new(EsReturn), symbolCallError("es_sync_client", "27.0", _esSyncClientErr)
	}
	return _esSyncClient(client, block), nil
}

// EsSyncClient.
//
// It panics if es_sync_client is unavailable at run time;
// use [TryEsSyncClient] to get an error instead.
//
// Introduced in macOS 27.0.
func EsSyncClient(client *EsClient, block func()) EsReturn {
	result, callErr := TryEsSyncClient(client, block)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _esUnmuteAllPathsSymbol uintptr
var _esUnmuteAllPathsErr error

// TryEsUnmuteAllPaths is like [EsUnmuteAllPaths] but returns an error
// instead of panicking if es_unmute_all_paths is unavailable at run time.
func TryEsUnmuteAllPaths(client *EsClient) (EsReturn, error) {
	if _esUnmuteAllPathsSymbol == 0 {
		return *new(EsReturn), symbolCallError("es_unmute_all_paths", "10.15", _esUnmuteAllPathsErr)
	}
	_r1 := appleffi.Call1(_esUnmuteAllPathsSymbol, uintptr(unsafe.Pointer(client)))
	return EsReturn(_r1), nil
}

// EsUnmuteAllPaths restores event delivery from previously-muted paths.
//
// It panics if es_unmute_all_paths is unavailable at run time;
// use [TryEsUnmuteAllPaths] to get an error instead.
//
// Introduced in macOS 10.15.
//
// See: https://developer.apple.com/documentation/EndpointSecurity/es_unmute_all_paths(_:)
func EsUnmuteAllPaths(client *EsClient) EsReturn {
	result, callErr := TryEsUnmuteAllPaths(client)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _esUnmuteAllTargetPathsSymbol uintptr
var _esUnmuteAllTargetPathsErr error

// TryEsUnmuteAllTargetPaths is like [EsUnmuteAllTargetPaths] but returns an error
// instead of panicking if es_unmute_all_target_paths is unavailable at run time.
func TryEsUnmuteAllTargetPaths(client *EsClient) (EsReturn, error) {
	if _esUnmuteAllTargetPathsSymbol == 0 {
		return *new(EsReturn), symbolCallError("es_unmute_all_target_paths", "13.0", _esUnmuteAllTargetPathsErr)
	}
	_r1 := appleffi.Call1(_esUnmuteAllTargetPathsSymbol, uintptr(unsafe.Pointer(client)))
	return EsReturn(_r1), nil
}

// EsUnmuteAllTargetPaths.
//
// It panics if es_unmute_all_target_paths is unavailable at run time;
// use [TryEsUnmuteAllTargetPaths] to get an error instead.
//
// Introduced in macOS 13.0.
//
// See: https://developer.apple.com/documentation/EndpointSecurity/es_unmute_all_target_paths(_:)
func EsUnmuteAllTargetPaths(client *EsClient) EsReturn {
	result, callErr := TryEsUnmuteAllTargetPaths(client)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _esUnmutePath func(client *EsClient, path string, type_ EsMutePathType) EsReturn
var _esUnmutePathErr error

// TryEsUnmutePath is like [EsUnmutePath] but returns an error
// instead of panicking if es_unmute_path is unavailable at run time.
func TryEsUnmutePath(client *EsClient, path string, type_ EsMutePathType) (EsReturn, error) {
	if _esUnmutePath == nil {
		return *new(EsReturn), symbolCallError("es_unmute_path", "12.0", _esUnmutePathErr)
	}
	return _esUnmutePath(client, path, type_), nil
}

// EsUnmutePath restores event delivery from a previously-muted path.
//
// It panics if es_unmute_path is unavailable at run time;
// use [TryEsUnmutePath] to get an error instead.
//
// Introduced in macOS 12.0.
//
// See: https://developer.apple.com/documentation/EndpointSecurity/es_unmute_path(_:_:_:)
func EsUnmutePath(client *EsClient, path string, type_ EsMutePathType) EsReturn {
	result, callErr := TryEsUnmutePath(client, path, type_)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _esUnmutePathEvents func(client *EsClient, path string, type_ EsMutePathType, events *EsEventType, event_count uintptr) EsReturn
var _esUnmutePathEventsErr error

// TryEsUnmutePathEvents is like [EsUnmutePathEvents] but returns an error
// instead of panicking if es_unmute_path_events is unavailable at run time.
func TryEsUnmutePathEvents(client *EsClient, path string, type_ EsMutePathType, events *EsEventType, event_count uintptr) (EsReturn, error) {
	if _esUnmutePathEvents == nil {
		return *new(EsReturn), symbolCallError("es_unmute_path_events", "12.0", _esUnmutePathEventsErr)
	}
	return _esUnmutePathEvents(client, path, type_, events, event_count), nil
}

// EsUnmutePathEvents restores event delivery of a subset of events from a previously-muted path.
//
// It panics if es_unmute_path_events is unavailable at run time;
// use [TryEsUnmutePathEvents] to get an error instead.
//
// Introduced in macOS 12.0.
//
// See: https://developer.apple.com/documentation/EndpointSecurity/es_unmute_path_events(_:_:_:_:_:)
func EsUnmutePathEvents(client *EsClient, path string, type_ EsMutePathType, events *EsEventType, event_count uintptr) EsReturn {
	result, callErr := TryEsUnmutePathEvents(client, path, type_, events, event_count)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _esUnmuteProcessSymbol uintptr
var _esUnmuteProcessErr error

// TryEsUnmuteProcess is like [EsUnmuteProcess] but returns an error
// instead of panicking if es_unmute_process is unavailable at run time.
func TryEsUnmuteProcess(client *EsClient, audit_token *struct{ Val [8]uint32 }) (EsReturn, error) {
	if _esUnmuteProcessSymbol == 0 {
		return *new(EsReturn), symbolCallError("es_unmute_process", "10.15", _esUnmuteProcessErr)
	}
	_r1 := appleffi.Call2(_esUnmuteProcessSymbol, uintptr(unsafe.Pointer(client)), uintptr(unsafe.Pointer(audit_token)))
	return EsReturn(_r1), nil
}

// EsUnmuteProcess restores event delivery from a previously-muted process.
//
// It panics if es_unmute_process is unavailable at run time;
// use [TryEsUnmuteProcess] to get an error instead.
//
// Introduced in macOS 10.15.
//
// See: https://developer.apple.com/documentation/EndpointSecurity/es_unmute_process(_:_:)
func EsUnmuteProcess(client *EsClient, audit_token *struct{ Val [8]uint32 }) EsReturn {
	result, callErr := TryEsUnmuteProcess(client, audit_token)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _esUnmuteProcessEventsSymbol uintptr
var _esUnmuteProcessEventsErr error

// TryEsUnmuteProcessEvents is like [EsUnmuteProcessEvents] but returns an error
// instead of panicking if es_unmute_process_events is unavailable at run time.
func TryEsUnmuteProcessEvents(client *EsClient, audit_token *struct{ Val [8]uint32 }, events *EsEventType, event_count uintptr) (EsReturn, error) {
	if _esUnmuteProcessEventsSymbol == 0 {
		return *new(EsReturn), symbolCallError("es_unmute_process_events", "12.0", _esUnmuteProcessEventsErr)
	}
	_r1 := appleffi.Call4(_esUnmuteProcessEventsSymbol, uintptr(unsafe.Pointer(client)), uintptr(unsafe.Pointer(audit_token)), uintptr(unsafe.Pointer(events)), event_count)
	return EsReturn(_r1), nil
}

// EsUnmuteProcessEvents restores event delivery of a subset of events from a previously-muted process.
//
// It panics if es_unmute_process_events is unavailable at run time;
// use [TryEsUnmuteProcessEvents] to get an error instead.
//
// Introduced in macOS 12.0.
//
// See: https://developer.apple.com/documentation/EndpointSecurity/es_unmute_process_events(_:_:_:_:)
func EsUnmuteProcessEvents(client *EsClient, audit_token *struct{ Val [8]uint32 }, events *EsEventType, event_count uintptr) EsReturn {
	result, callErr := TryEsUnmuteProcessEvents(client, audit_token, events, event_count)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _esUnsubscribeSymbol uintptr
var _esUnsubscribeErr error

// TryEsUnsubscribe is like [EsUnsubscribe] but returns an error
// instead of panicking if es_unsubscribe is unavailable at run time.
func TryEsUnsubscribe(client *EsClient, events *EsEventType, event_count uint32) (EsReturn, error) {
	if _esUnsubscribeSymbol == 0 {
		return *new(EsReturn), symbolCallError("es_unsubscribe", "10.15", _esUnsubscribeErr)
	}
	_r1 := appleffi.Call3(_esUnsubscribeSymbol, uintptr(unsafe.Pointer(client)), uintptr(unsafe.Pointer(events)), uintptr(event_count))
	return EsReturn(_r1), nil
}

// EsUnsubscribe unsubscribes the provided client from a set of events.
//
// It panics if es_unsubscribe is unavailable at run time;
// use [TryEsUnsubscribe] to get an error instead.
//
// Introduced in macOS 10.15.
//
// See: https://developer.apple.com/documentation/EndpointSecurity/es_unsubscribe(_:_:_:)
func EsUnsubscribe(client *EsClient, events *EsEventType, event_count uint32) EsReturn {
	result, callErr := TryEsUnsubscribe(client, events, event_count)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _esUnsubscribeAllSymbol uintptr
var _esUnsubscribeAllErr error

// TryEsUnsubscribeAll is like [EsUnsubscribeAll] but returns an error
// instead of panicking if es_unsubscribe_all is unavailable at run time.
func TryEsUnsubscribeAll(client *EsClient) (EsReturn, error) {
	if _esUnsubscribeAllSymbol == 0 {
		return *new(EsReturn), symbolCallError("es_unsubscribe_all", "10.15", _esUnsubscribeAllErr)
	}
	_r1 := appleffi.Call1(_esUnsubscribeAllSymbol, uintptr(unsafe.Pointer(client)))
	return EsReturn(_r1), nil
}

// EsUnsubscribeAll unsubscribes a client from all events.
//
// It panics if es_unsubscribe_all is unavailable at run time;
// use [TryEsUnsubscribeAll] to get an error instead.
//
// Introduced in macOS 10.15.
//
// See: https://developer.apple.com/documentation/EndpointSecurity/es_unsubscribe_all(_:)
func EsUnsubscribeAll(client *EsClient) EsReturn {
	result, callErr := TryEsUnsubscribeAll(client)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

func init() {
	if frameworkHandle == 0 {
		return
	}
	registerSymbol(&_esClearCacheSymbol, &_esClearCacheErr, frameworkHandle, "es_clear_cache", "10.15")
	registerSymbol(&_esCopyMessageSymbol, &_esCopyMessageErr, frameworkHandle, "es_copy_message", "10.15")
	registerSymbol(&_esDeleteClientSymbol, &_esDeleteClientErr, frameworkHandle, "es_delete_client", "10.15")
	registerFunc(&_esExecArg, &_esExecArgErr, frameworkHandle, "es_exec_arg", "10.15")
	registerSymbol(&_esExecArgCountSymbol, &_esExecArgCountErr, frameworkHandle, "es_exec_arg_count", "10.15")
	registerSymbol(&_esExecEntitlementsSymbol, &_esExecEntitlementsErr, frameworkHandle, "es_exec_entitlements", "27.0")
	registerFunc(&_esExecEnv, &_esExecEnvErr, frameworkHandle, "es_exec_env", "10.15")
	registerSymbol(&_esExecEnvCountSymbol, &_esExecEnvCountErr, frameworkHandle, "es_exec_env_count", "10.15")
	registerSymbol(&_esExecFdSymbol, &_esExecFdErr, frameworkHandle, "es_exec_fd", "11.0")
	registerSymbol(&_esExecFdCountSymbol, &_esExecFdCountErr, frameworkHandle, "es_exec_fd_count", "11.0")
	registerSymbol(&_esFreeMessageSymbol, &_esFreeMessageErr, frameworkHandle, "es_free_message", "10.15")
	registerSymbol(&_esGetDeadlineMaxMillisecondsSymbol, &_esGetDeadlineMaxMillisecondsErr, frameworkHandle, "es_get_deadline_max_milliseconds", "27.0")
	registerSymbol(&_esGetDeadlineMinMillisecondsSymbol, &_esGetDeadlineMinMillisecondsErr, frameworkHandle, "es_get_deadline_min_milliseconds", "27.0")
	registerSymbol(&_esGetDeadlineMissModeSymbol, &_esGetDeadlineMissModeErr, frameworkHandle, "es_get_deadline_miss_mode", "27.0")
	registerSymbol(&_esInvertMutingSymbol, &_esInvertMutingErr, frameworkHandle, "es_invert_muting", "13.0")
	registerSymbol(&_esMessageSizeSymbol, &_esMessageSizeErr, frameworkHandle, "es_message_size", "10.15")
	registerFunc(&_esMutePath, &_esMutePathErr, frameworkHandle, "es_mute_path", "12.0")
	registerFunc(&_esMutePathEvents, &_esMutePathEventsErr, frameworkHandle, "es_mute_path_events", "12.0")
	registerFunc(&_esMutePathLiteral, &_esMutePathLiteralErr, frameworkHandle, "es_mute_path_literal", "10.15")
	registerFunc(&_esMutePathPrefix, &_esMutePathPrefixErr, frameworkHandle, "es_mute_path_prefix", "10.15")
	registerSymbol(&_esMuteProcessSymbol, &_esMuteProcessErr, frameworkHandle, "es_mute_process", "10.15")
	registerSymbol(&_esMuteProcessEventsSymbol, &_esMuteProcessEventsErr, frameworkHandle, "es_mute_process_events", "12.0")
	registerSymbol(&_esMutedPathsEventsSymbol, &_esMutedPathsEventsErr, frameworkHandle, "es_muted_paths_events", "12.0")
	registerSymbol(&_esMutedProcessesFuncSymbol, &_esMutedProcessesFuncErr, frameworkHandle, "es_muted_processes", "10.15")
	registerSymbol(&_esMutedProcessesEventsSymbol, &_esMutedProcessesEventsErr, frameworkHandle, "es_muted_processes_events", "12.0")
	registerSymbol(&_esMutingInvertedSymbol, &_esMutingInvertedErr, frameworkHandle, "es_muting_inverted", "13.0")
	registerFunc(&_esNewClient, &_esNewClientErr, frameworkHandle, "es_new_client", "10.15")
	registerFunc(&_esNewDescendantsClient, &_esNewDescendantsClientErr, frameworkHandle, "es_new_descendants_client", "27.0")
	registerSymbol(&_esReleaseMessageSymbol, &_esReleaseMessageErr, frameworkHandle, "es_release_message", "11.0")
	registerSymbol(&_esReleaseMutedPathsSymbol, &_esReleaseMutedPathsErr, frameworkHandle, "es_release_muted_paths", "12.0")
	registerSymbol(&_esReleaseMutedProcessesSymbol, &_esReleaseMutedProcessesErr, frameworkHandle, "es_release_muted_processes", "12.0")
	registerSymbol(&_esRespondAuthResultSymbol, &_esRespondAuthResultErr, frameworkHandle, "es_respond_auth_result", "10.15")
	registerSymbol(&_esRespondFlagsResultSymbol, &_esRespondFlagsResultErr, frameworkHandle, "es_respond_flags_result", "10.15")
	registerSymbol(&_esRetainMessageSymbol, &_esRetainMessageErr, frameworkHandle, "es_retain_message", "11.0")
	registerSymbol(&_esSetDeadlineMaxMillisecondsSymbol, &_esSetDeadlineMaxMillisecondsErr, frameworkHandle, "es_set_deadline_max_milliseconds", "27.0")
	registerSymbol(&_esSetDeadlineMinMillisecondsSymbol, &_esSetDeadlineMinMillisecondsErr, frameworkHandle, "es_set_deadline_min_milliseconds", "27.0")
	registerSymbol(&_esSetDeadlineMissModeSymbol, &_esSetDeadlineMissModeErr, frameworkHandle, "es_set_deadline_miss_mode", "27.0")
	registerSymbol(&_esSubscribeSymbol, &_esSubscribeErr, frameworkHandle, "es_subscribe", "10.15")
	registerSymbol(&_esSubscriptionsSymbol, &_esSubscriptionsErr, frameworkHandle, "es_subscriptions", "10.15")
	registerFunc(&_esSyncClient, &_esSyncClientErr, frameworkHandle, "es_sync_client", "27.0")
	registerSymbol(&_esUnmuteAllPathsSymbol, &_esUnmuteAllPathsErr, frameworkHandle, "es_unmute_all_paths", "10.15")
	registerSymbol(&_esUnmuteAllTargetPathsSymbol, &_esUnmuteAllTargetPathsErr, frameworkHandle, "es_unmute_all_target_paths", "13.0")
	registerFunc(&_esUnmutePath, &_esUnmutePathErr, frameworkHandle, "es_unmute_path", "12.0")
	registerFunc(&_esUnmutePathEvents, &_esUnmutePathEventsErr, frameworkHandle, "es_unmute_path_events", "12.0")
	registerSymbol(&_esUnmuteProcessSymbol, &_esUnmuteProcessErr, frameworkHandle, "es_unmute_process", "10.15")
	registerSymbol(&_esUnmuteProcessEventsSymbol, &_esUnmuteProcessEventsErr, frameworkHandle, "es_unmute_process_events", "12.0")
	registerSymbol(&_esUnsubscribeSymbol, &_esUnsubscribeErr, frameworkHandle, "es_unsubscribe", "10.15")
	registerSymbol(&_esUnsubscribeAllSymbol, &_esUnsubscribeAllErr, frameworkHandle, "es_unsubscribe_all", "10.15")
}
