// Code generated from Apple documentation for EndpointSecurity. DO NOT EDIT.

package endpointsecurity

import (
	"fmt"
	"unsafe"

	"github.com/ebitengine/purego"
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

var _esClearCache func(client *EsClient) EsClearCacheResult
var _esClearCacheErr error

// TryEsClearCache is like [EsClearCache] but returns an error
// instead of panicking if es_clear_cache is unavailable at run time.
func TryEsClearCache(client *EsClient) (EsClearCacheResult, error) {
	if _esClearCache == nil {
		return *new(EsClearCacheResult), symbolCallError("es_clear_cache", "10.15", _esClearCacheErr)
	}
	return _esClearCache(client), nil
}

// EsClearCache clears all cached results for all clients.
//
// It panics if es_clear_cache is unavailable at run time;
// use [TryEsClearCache] to get an error instead.
//
// See: https://developer.apple.com/documentation/EndpointSecurity/es_clear_cache(_:)
func EsClearCache(client *EsClient) EsClearCacheResult {
	result, callErr := TryEsClearCache(client)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _esCopyMessage func(msg *EsMessage) *EsMessage
var _esCopyMessageErr error

// TryEsCopyMessage is like [EsCopyMessage] but returns an error
// instead of panicking if es_copy_message is unavailable at run time.
func TryEsCopyMessage(msg *EsMessage) (*EsMessage, error) {
	if _esCopyMessage == nil {
		return nil, symbolCallError("es_copy_message", "10.15", _esCopyMessageErr)
	}
	return _esCopyMessage(msg), nil
}

// EsCopyMessage copies a message, by allocating new memory.
//
// It panics if es_copy_message is unavailable at run time;
// use [TryEsCopyMessage] to get an error instead.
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

var _esDeleteClient func(client *EsClient) EsReturn
var _esDeleteClientErr error

// TryEsDeleteClient is like [EsDeleteClient] but returns an error
// instead of panicking if es_delete_client is unavailable at run time.
func TryEsDeleteClient(client *EsClient) (EsReturn, error) {
	if _esDeleteClient == nil {
		return *new(EsReturn), symbolCallError("es_delete_client", "10.15", _esDeleteClientErr)
	}
	return _esDeleteClient(client), nil
}

// EsDeleteClient destroys and disconnects a client instance from the Endpoint Security system.
//
// It panics if es_delete_client is unavailable at run time;
// use [TryEsDeleteClient] to get an error instead.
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
// See: https://developer.apple.com/documentation/EndpointSecurity/es_exec_arg(_:_:)
func EsExecArg(event *EsEventExec, index uint32) EsStringToken {
	result, callErr := TryEsExecArg(event, index)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _esExecArgCount func(event *EsEventExec) uint32
var _esExecArgCountErr error

// TryEsExecArgCount is like [EsExecArgCount] but returns an error
// instead of panicking if es_exec_arg_count is unavailable at run time.
func TryEsExecArgCount(event *EsEventExec) (uint32, error) {
	if _esExecArgCount == nil {
		return 0, symbolCallError("es_exec_arg_count", "10.15", _esExecArgCountErr)
	}
	return _esExecArgCount(event), nil
}

// EsExecArgCount gets the number of arguments from a process execution event.
//
// It panics if es_exec_arg_count is unavailable at run time;
// use [TryEsExecArgCount] to get an error instead.
//
// See: https://developer.apple.com/documentation/EndpointSecurity/es_exec_arg_count(_:)
func EsExecArgCount(event *EsEventExec) uint32 {
	result, callErr := TryEsExecArgCount(event)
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
// See: https://developer.apple.com/documentation/EndpointSecurity/es_exec_env(_:_:)
func EsExecEnv(event *EsEventExec, index uint32) EsStringToken {
	result, callErr := TryEsExecEnv(event, index)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _esExecEnvCount func(event *EsEventExec) uint32
var _esExecEnvCountErr error

// TryEsExecEnvCount is like [EsExecEnvCount] but returns an error
// instead of panicking if es_exec_env_count is unavailable at run time.
func TryEsExecEnvCount(event *EsEventExec) (uint32, error) {
	if _esExecEnvCount == nil {
		return 0, symbolCallError("es_exec_env_count", "10.15", _esExecEnvCountErr)
	}
	return _esExecEnvCount(event), nil
}

// EsExecEnvCount gets the number of environment variables from a process execution event.
//
// It panics if es_exec_env_count is unavailable at run time;
// use [TryEsExecEnvCount] to get an error instead.
//
// See: https://developer.apple.com/documentation/EndpointSecurity/es_exec_env_count(_:)
func EsExecEnvCount(event *EsEventExec) uint32 {
	result, callErr := TryEsExecEnvCount(event)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _esExecFd func(event *EsEventExec, index uint32) *EsFd
var _esExecFdErr error

// TryEsExecFd is like [EsExecFd] but returns an error
// instead of panicking if es_exec_fd is unavailable at run time.
func TryEsExecFd(event *EsEventExec, index uint32) (*EsFd, error) {
	if _esExecFd == nil {
		return nil, symbolCallError("es_exec_fd", "11.0", _esExecFdErr)
	}
	return _esExecFd(event, index), nil
}

// EsExecFd gets the file descriptor at the specified position from a process execution event.
//
// It panics if es_exec_fd is unavailable at run time;
// use [TryEsExecFd] to get an error instead.
//
// See: https://developer.apple.com/documentation/EndpointSecurity/es_exec_fd(_:_:)
func EsExecFd(event *EsEventExec, index uint32) *EsFd {
	result, callErr := TryEsExecFd(event, index)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _esExecFdCount func(event *EsEventExec) uint32
var _esExecFdCountErr error

// TryEsExecFdCount is like [EsExecFdCount] but returns an error
// instead of panicking if es_exec_fd_count is unavailable at run time.
func TryEsExecFdCount(event *EsEventExec) (uint32, error) {
	if _esExecFdCount == nil {
		return 0, symbolCallError("es_exec_fd_count", "11.0", _esExecFdCountErr)
	}
	return _esExecFdCount(event), nil
}

// EsExecFdCount gets the number of file descriptors from a process execution event.
//
// It panics if es_exec_fd_count is unavailable at run time;
// use [TryEsExecFdCount] to get an error instead.
//
// See: https://developer.apple.com/documentation/EndpointSecurity/es_exec_fd_count(_:)
func EsExecFdCount(event *EsEventExec) uint32 {
	result, callErr := TryEsExecFdCount(event)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _esFreeMessage func(msg *EsMessage)
var _esFreeMessageErr error

// TryEsFreeMessage is like [EsFreeMessage] but returns an error
// instead of panicking if es_free_message is unavailable at run time.
func TryEsFreeMessage(msg *EsMessage) error {
	if _esFreeMessage == nil {
		return symbolCallError("es_free_message", "10.15", _esFreeMessageErr)
	}
	_esFreeMessage(msg)
	return nil
}

// EsFreeMessage frees the memory allocated for the given message.
//
// It panics if es_free_message is unavailable at run time;
// use [TryEsFreeMessage] to get an error instead.
//
// Deprecated: Deprecated since macOS 11.0. Use [es_release_message(_:)](<https://developer.apple.com/documentation/EndpointSecurity/es_release_message(_:)>) to release a message.
//
// See: https://developer.apple.com/documentation/EndpointSecurity/es_free_message(_:)
func EsFreeMessage(msg *EsMessage) {
	if callErr := TryEsFreeMessage(msg); callErr != nil {
		panic(callErr)
	}
}

var _esInvertMuting func(client *EsClient, mute_type EsMuteInversionType) EsReturn
var _esInvertMutingErr error

// TryEsInvertMuting is like [EsInvertMuting] but returns an error
// instead of panicking if es_invert_muting is unavailable at run time.
func TryEsInvertMuting(client *EsClient, mute_type EsMuteInversionType) (EsReturn, error) {
	if _esInvertMuting == nil {
		return *new(EsReturn), symbolCallError("es_invert_muting", "13.0", _esInvertMutingErr)
	}
	return _esInvertMuting(client, mute_type), nil
}

// EsInvertMuting.
//
// It panics if es_invert_muting is unavailable at run time;
// use [TryEsInvertMuting] to get an error instead.
//
// See: https://developer.apple.com/documentation/EndpointSecurity/es_invert_muting(_:_:)
func EsInvertMuting(client *EsClient, mute_type EsMuteInversionType) EsReturn {
	result, callErr := TryEsInvertMuting(client, mute_type)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _esMessageSize func(msg *EsMessage) uintptr
var _esMessageSizeErr error

// TryEsMessageSize is like [EsMessageSize] but returns an error
// instead of panicking if es_message_size is unavailable at run time.
func TryEsMessageSize(msg *EsMessage) (uintptr, error) {
	if _esMessageSize == nil {
		return 0, symbolCallError("es_message_size", "10.15", _esMessageSizeErr)
	}
	return _esMessageSize(msg), nil
}

// EsMessageSize calculates the size of a message structure.
//
// It panics if es_message_size is unavailable at run time;
// use [TryEsMessageSize] to get an error instead.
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

var _esMuteProcess func(client *EsClient, audit_token *[32]byte) EsReturn
var _esMuteProcessErr error

// TryEsMuteProcess is like [EsMuteProcess] but returns an error
// instead of panicking if es_mute_process is unavailable at run time.
func TryEsMuteProcess(client *EsClient, audit_token *[32]byte) (EsReturn, error) {
	if _esMuteProcess == nil {
		return *new(EsReturn), symbolCallError("es_mute_process", "10.15", _esMuteProcessErr)
	}
	return _esMuteProcess(client, audit_token), nil
}

// EsMuteProcess suppresses events from a given process.
//
// It panics if es_mute_process is unavailable at run time;
// use [TryEsMuteProcess] to get an error instead.
//
// See: https://developer.apple.com/documentation/EndpointSecurity/es_mute_process(_:_:)
func EsMuteProcess(client *EsClient, audit_token *[32]byte) EsReturn {
	result, callErr := TryEsMuteProcess(client, audit_token)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _esMuteProcessEvents func(client *EsClient, audit_token *[32]byte, events *EsEventType, event_count uintptr) EsReturn
var _esMuteProcessEventsErr error

// TryEsMuteProcessEvents is like [EsMuteProcessEvents] but returns an error
// instead of panicking if es_mute_process_events is unavailable at run time.
func TryEsMuteProcessEvents(client *EsClient, audit_token *[32]byte, events *EsEventType, event_count uintptr) (EsReturn, error) {
	if _esMuteProcessEvents == nil {
		return *new(EsReturn), symbolCallError("es_mute_process_events", "12.0", _esMuteProcessEventsErr)
	}
	return _esMuteProcessEvents(client, audit_token, events, event_count), nil
}

// EsMuteProcessEvents suppresses a subset of events from a given process.
//
// It panics if es_mute_process_events is unavailable at run time;
// use [TryEsMuteProcessEvents] to get an error instead.
//
// See: https://developer.apple.com/documentation/EndpointSecurity/es_mute_process_events(_:_:_:_:)
func EsMuteProcessEvents(client *EsClient, audit_token *[32]byte, events *EsEventType, event_count uintptr) EsReturn {
	result, callErr := TryEsMuteProcessEvents(client, audit_token, events, event_count)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _esMutedPathsEvents func(client *EsClient, muted_paths **EsMutedPaths) EsReturn
var _esMutedPathsEventsErr error

// TryEsMutedPathsEvents is like [EsMutedPathsEvents] but returns an error
// instead of panicking if es_muted_paths_events is unavailable at run time.
func TryEsMutedPathsEvents(client *EsClient, muted_paths **EsMutedPaths) (EsReturn, error) {
	if _esMutedPathsEvents == nil {
		return *new(EsReturn), symbolCallError("es_muted_paths_events", "12.0", _esMutedPathsEventsErr)
	}
	return _esMutedPathsEvents(client, muted_paths), nil
}

// EsMutedPathsEvents retrieve a list of all muted paths.
//
// It panics if es_muted_paths_events is unavailable at run time;
// use [TryEsMutedPathsEvents] to get an error instead.
//
// See: https://developer.apple.com/documentation/EndpointSecurity/es_muted_paths_events(_:_:)
func EsMutedPathsEvents(client *EsClient, muted_paths **EsMutedPaths) EsReturn {
	result, callErr := TryEsMutedPathsEvents(client, muted_paths)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _esMutedProcessesFunc func(client *EsClient, count *uintptr, audit_tokens **[32]byte) EsReturn
var _esMutedProcessesFuncErr error

// TryEsMutedProcessesFunc is like [EsMutedProcessesFunc] but returns an error
// instead of panicking if es_muted_processes is unavailable at run time.
func TryEsMutedProcessesFunc(client *EsClient, count *uintptr, audit_tokens **[32]byte) (EsReturn, error) {
	if _esMutedProcessesFunc == nil {
		return *new(EsReturn), symbolCallError("es_muted_processes", "10.15", _esMutedProcessesFuncErr)
	}
	return _esMutedProcessesFunc(client, count, audit_tokens), nil
}

// EsMutedProcessesFunc generates a list of muted processes.
//
// It panics if es_muted_processes is unavailable at run time;
// use [TryEsMutedProcessesFunc] to get an error instead.
//
// Deprecated: Deprecated since macOS 12.0. Use [es_muted_processes_events(_:_:)](<https://developer.apple.com/documentation/EndpointSecurity/es_muted_processes_events(_:_:)>) instead.
//
// See: https://developer.apple.com/documentation/EndpointSecurity/es_muted_processes(_:_:_:)
func EsMutedProcessesFunc(client *EsClient, count *uintptr, audit_tokens **[32]byte) EsReturn {
	result, callErr := TryEsMutedProcessesFunc(client, count, audit_tokens)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _esMutedProcessesEvents func(client *EsClient, muted_processes **EsMutedProcesses) EsReturn
var _esMutedProcessesEventsErr error

// TryEsMutedProcessesEvents is like [EsMutedProcessesEvents] but returns an error
// instead of panicking if es_muted_processes_events is unavailable at run time.
func TryEsMutedProcessesEvents(client *EsClient, muted_processes **EsMutedProcesses) (EsReturn, error) {
	if _esMutedProcessesEvents == nil {
		return *new(EsReturn), symbolCallError("es_muted_processes_events", "12.0", _esMutedProcessesEventsErr)
	}
	return _esMutedProcessesEvents(client, muted_processes), nil
}

// EsMutedProcessesEvents retrieve a list of all muted processes.
//
// It panics if es_muted_processes_events is unavailable at run time;
// use [TryEsMutedProcessesEvents] to get an error instead.
//
// See: https://developer.apple.com/documentation/EndpointSecurity/es_muted_processes_events(_:_:)
func EsMutedProcessesEvents(client *EsClient, muted_processes **EsMutedProcesses) EsReturn {
	result, callErr := TryEsMutedProcessesEvents(client, muted_processes)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _esMutingInverted func(client *EsClient, mute_type EsMuteInversionType) EsMuteInvertedReturn
var _esMutingInvertedErr error

// TryEsMutingInverted is like [EsMutingInverted] but returns an error
// instead of panicking if es_muting_inverted is unavailable at run time.
func TryEsMutingInverted(client *EsClient, mute_type EsMuteInversionType) (EsMuteInvertedReturn, error) {
	if _esMutingInverted == nil {
		return *new(EsMuteInvertedReturn), symbolCallError("es_muting_inverted", "13.0", _esMutingInvertedErr)
	}
	return _esMutingInverted(client, mute_type), nil
}

// EsMutingInverted.
//
// It panics if es_muting_inverted is unavailable at run time;
// use [TryEsMutingInverted] to get an error instead.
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
// See: https://developer.apple.com/documentation/EndpointSecurity/es_new_client(_:_:)
func EsNewClient(client **Es_client_t, handler func(*Es_client_t, *Es_message_t)) EsNewClientResult {
	result, callErr := TryEsNewClient(client, handler)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _esReleaseMessage func(msg *EsMessage)
var _esReleaseMessageErr error

// TryEsReleaseMessage is like [EsReleaseMessage] but returns an error
// instead of panicking if es_release_message is unavailable at run time.
func TryEsReleaseMessage(msg *EsMessage) error {
	if _esReleaseMessage == nil {
		return symbolCallError("es_release_message", "11.0", _esReleaseMessageErr)
	}
	_esReleaseMessage(msg)
	return nil
}

// EsReleaseMessage releases a previously-retained message.
//
// It panics if es_release_message is unavailable at run time;
// use [TryEsReleaseMessage] to get an error instead.
//
// See: https://developer.apple.com/documentation/EndpointSecurity/es_release_message(_:)
func EsReleaseMessage(msg *EsMessage) {
	if callErr := TryEsReleaseMessage(msg); callErr != nil {
		panic(callErr)
	}
}

var _esReleaseMutedPaths func(muted_paths *EsMutedPaths)
var _esReleaseMutedPathsErr error

// TryEsReleaseMutedPaths is like [EsReleaseMutedPaths] but returns an error
// instead of panicking if es_release_muted_paths is unavailable at run time.
func TryEsReleaseMutedPaths(muted_paths *EsMutedPaths) error {
	if _esReleaseMutedPaths == nil {
		return symbolCallError("es_release_muted_paths", "12.0", _esReleaseMutedPathsErr)
	}
	_esReleaseMutedPaths(muted_paths)
	return nil
}

// EsReleaseMutedPaths frees resources associated with a set of previously-retrieved muted paths.
//
// It panics if es_release_muted_paths is unavailable at run time;
// use [TryEsReleaseMutedPaths] to get an error instead.
//
// See: https://developer.apple.com/documentation/EndpointSecurity/es_release_muted_paths(_:)
func EsReleaseMutedPaths(muted_paths *EsMutedPaths) {
	if callErr := TryEsReleaseMutedPaths(muted_paths); callErr != nil {
		panic(callErr)
	}
}

var _esReleaseMutedProcesses func(muted_processes *EsMutedProcesses)
var _esReleaseMutedProcessesErr error

// TryEsReleaseMutedProcesses is like [EsReleaseMutedProcesses] but returns an error
// instead of panicking if es_release_muted_processes is unavailable at run time.
func TryEsReleaseMutedProcesses(muted_processes *EsMutedProcesses) error {
	if _esReleaseMutedProcesses == nil {
		return symbolCallError("es_release_muted_processes", "12.0", _esReleaseMutedProcessesErr)
	}
	_esReleaseMutedProcesses(muted_processes)
	return nil
}

// EsReleaseMutedProcesses frees resources associated with a set of previously-retrieved muted processes.
//
// It panics if es_release_muted_processes is unavailable at run time;
// use [TryEsReleaseMutedProcesses] to get an error instead.
//
// See: https://developer.apple.com/documentation/EndpointSecurity/es_release_muted_processes(_:)
func EsReleaseMutedProcesses(muted_processes *EsMutedProcesses) {
	if callErr := TryEsReleaseMutedProcesses(muted_processes); callErr != nil {
		panic(callErr)
	}
}

var _esRespondAuthResult func(client *EsClient, message *EsMessage, result EsAuthResult, cache bool) EsRespondResult
var _esRespondAuthResultErr error

// TryEsRespondAuthResult is like [EsRespondAuthResult] but returns an error
// instead of panicking if es_respond_auth_result is unavailable at run time.
func TryEsRespondAuthResult(client *EsClient, message *EsMessage, result EsAuthResult, cache bool) (EsRespondResult, error) {
	if _esRespondAuthResult == nil {
		return *new(EsRespondResult), symbolCallError("es_respond_auth_result", "10.15", _esRespondAuthResultErr)
	}
	return _esRespondAuthResult(client, message, result, cache), nil
}

// EsRespondAuthResult responds to an event that requires an authorization response.
//
// It panics if es_respond_auth_result is unavailable at run time;
// use [TryEsRespondAuthResult] to get an error instead.
//
// See: https://developer.apple.com/documentation/EndpointSecurity/es_respond_auth_result(_:_:_:_:)
func EsRespondAuthResult(client *EsClient, message *EsMessage, result EsAuthResult, cache bool) EsRespondResult {
	result0, callErr := TryEsRespondAuthResult(client, message, result, cache)
	if callErr != nil {
		panic(callErr)
	}
	return result0
}

var _esRespondFlagsResult func(client *EsClient, message *EsMessage, authorized_flags uint32, cache bool) EsRespondResult
var _esRespondFlagsResultErr error

// TryEsRespondFlagsResult is like [EsRespondFlagsResult] but returns an error
// instead of panicking if es_respond_flags_result is unavailable at run time.
func TryEsRespondFlagsResult(client *EsClient, message *EsMessage, authorized_flags uint32, cache bool) (EsRespondResult, error) {
	if _esRespondFlagsResult == nil {
		return *new(EsRespondResult), symbolCallError("es_respond_flags_result", "10.15", _esRespondFlagsResultErr)
	}
	return _esRespondFlagsResult(client, message, authorized_flags, cache), nil
}

// EsRespondFlagsResult responds to an event that requires authorization flags as a response.
//
// It panics if es_respond_flags_result is unavailable at run time;
// use [TryEsRespondFlagsResult] to get an error instead.
//
// See: https://developer.apple.com/documentation/EndpointSecurity/es_respond_flags_result(_:_:_:_:)
func EsRespondFlagsResult(client *EsClient, message *EsMessage, authorized_flags uint32, cache bool) EsRespondResult {
	result, callErr := TryEsRespondFlagsResult(client, message, authorized_flags, cache)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _esRetainMessage func(msg *EsMessage)
var _esRetainMessageErr error

// TryEsRetainMessage is like [EsRetainMessage] but returns an error
// instead of panicking if es_retain_message is unavailable at run time.
func TryEsRetainMessage(msg *EsMessage) error {
	if _esRetainMessage == nil {
		return symbolCallError("es_retain_message", "11.0", _esRetainMessageErr)
	}
	_esRetainMessage(msg)
	return nil
}

// EsRetainMessage retains the given message, extending its lifetime until released.
//
// It panics if es_retain_message is unavailable at run time;
// use [TryEsRetainMessage] to get an error instead.
//
// See: https://developer.apple.com/documentation/EndpointSecurity/es_retain_message(_:)
func EsRetainMessage(msg *EsMessage) {
	if callErr := TryEsRetainMessage(msg); callErr != nil {
		panic(callErr)
	}
}

var _esSubscribe func(client *EsClient, events *EsEventType, event_count uint32) EsReturn
var _esSubscribeErr error

// TryEsSubscribe is like [EsSubscribe] but returns an error
// instead of panicking if es_subscribe is unavailable at run time.
func TryEsSubscribe(client *EsClient, events *EsEventType, event_count uint32) (EsReturn, error) {
	if _esSubscribe == nil {
		return *new(EsReturn), symbolCallError("es_subscribe", "10.15", _esSubscribeErr)
	}
	return _esSubscribe(client, events, event_count), nil
}

// EsSubscribe subscribes a client to a set of events.
//
// It panics if es_subscribe is unavailable at run time;
// use [TryEsSubscribe] to get an error instead.
//
// See: https://developer.apple.com/documentation/EndpointSecurity/es_subscribe(_:_:_:)
func EsSubscribe(client *EsClient, events *EsEventType, event_count uint32) EsReturn {
	result, callErr := TryEsSubscribe(client, events, event_count)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _esSubscriptions func(client *EsClient, count *uintptr, subscriptions **EsEventType) EsReturn
var _esSubscriptionsErr error

// TryEsSubscriptions is like [EsSubscriptions] but returns an error
// instead of panicking if es_subscriptions is unavailable at run time.
func TryEsSubscriptions(client *EsClient, count *uintptr, subscriptions **EsEventType) (EsReturn, error) {
	if _esSubscriptions == nil {
		return *new(EsReturn), symbolCallError("es_subscriptions", "10.15", _esSubscriptionsErr)
	}
	return _esSubscriptions(client, count, subscriptions), nil
}

// EsSubscriptions returns a list of the client’s subscriptions.
//
// It panics if es_subscriptions is unavailable at run time;
// use [TryEsSubscriptions] to get an error instead.
//
// See: https://developer.apple.com/documentation/EndpointSecurity/es_subscriptions(_:_:_:)
func EsSubscriptions(client *EsClient, count *uintptr, subscriptions **EsEventType) EsReturn {
	result, callErr := TryEsSubscriptions(client, count, subscriptions)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _esUnmuteAllPaths func(client *EsClient) EsReturn
var _esUnmuteAllPathsErr error

// TryEsUnmuteAllPaths is like [EsUnmuteAllPaths] but returns an error
// instead of panicking if es_unmute_all_paths is unavailable at run time.
func TryEsUnmuteAllPaths(client *EsClient) (EsReturn, error) {
	if _esUnmuteAllPaths == nil {
		return *new(EsReturn), symbolCallError("es_unmute_all_paths", "10.15", _esUnmuteAllPathsErr)
	}
	return _esUnmuteAllPaths(client), nil
}

// EsUnmuteAllPaths restores event delivery from previously-muted paths.
//
// It panics if es_unmute_all_paths is unavailable at run time;
// use [TryEsUnmuteAllPaths] to get an error instead.
//
// See: https://developer.apple.com/documentation/EndpointSecurity/es_unmute_all_paths(_:)
func EsUnmuteAllPaths(client *EsClient) EsReturn {
	result, callErr := TryEsUnmuteAllPaths(client)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _esUnmuteAllTargetPaths func(client *EsClient) EsReturn
var _esUnmuteAllTargetPathsErr error

// TryEsUnmuteAllTargetPaths is like [EsUnmuteAllTargetPaths] but returns an error
// instead of panicking if es_unmute_all_target_paths is unavailable at run time.
func TryEsUnmuteAllTargetPaths(client *EsClient) (EsReturn, error) {
	if _esUnmuteAllTargetPaths == nil {
		return *new(EsReturn), symbolCallError("es_unmute_all_target_paths", "13.0", _esUnmuteAllTargetPathsErr)
	}
	return _esUnmuteAllTargetPaths(client), nil
}

// EsUnmuteAllTargetPaths.
//
// It panics if es_unmute_all_target_paths is unavailable at run time;
// use [TryEsUnmuteAllTargetPaths] to get an error instead.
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
// See: https://developer.apple.com/documentation/EndpointSecurity/es_unmute_path_events(_:_:_:_:_:)
func EsUnmutePathEvents(client *EsClient, path string, type_ EsMutePathType, events *EsEventType, event_count uintptr) EsReturn {
	result, callErr := TryEsUnmutePathEvents(client, path, type_, events, event_count)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _esUnmuteProcess func(client *EsClient, audit_token *[32]byte) EsReturn
var _esUnmuteProcessErr error

// TryEsUnmuteProcess is like [EsUnmuteProcess] but returns an error
// instead of panicking if es_unmute_process is unavailable at run time.
func TryEsUnmuteProcess(client *EsClient, audit_token *[32]byte) (EsReturn, error) {
	if _esUnmuteProcess == nil {
		return *new(EsReturn), symbolCallError("es_unmute_process", "10.15", _esUnmuteProcessErr)
	}
	return _esUnmuteProcess(client, audit_token), nil
}

// EsUnmuteProcess restores event delivery from a previously-muted process.
//
// It panics if es_unmute_process is unavailable at run time;
// use [TryEsUnmuteProcess] to get an error instead.
//
// See: https://developer.apple.com/documentation/EndpointSecurity/es_unmute_process(_:_:)
func EsUnmuteProcess(client *EsClient, audit_token *[32]byte) EsReturn {
	result, callErr := TryEsUnmuteProcess(client, audit_token)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _esUnmuteProcessEvents func(client *EsClient, audit_token *[32]byte, events *EsEventType, event_count uintptr) EsReturn
var _esUnmuteProcessEventsErr error

// TryEsUnmuteProcessEvents is like [EsUnmuteProcessEvents] but returns an error
// instead of panicking if es_unmute_process_events is unavailable at run time.
func TryEsUnmuteProcessEvents(client *EsClient, audit_token *[32]byte, events *EsEventType, event_count uintptr) (EsReturn, error) {
	if _esUnmuteProcessEvents == nil {
		return *new(EsReturn), symbolCallError("es_unmute_process_events", "12.0", _esUnmuteProcessEventsErr)
	}
	return _esUnmuteProcessEvents(client, audit_token, events, event_count), nil
}

// EsUnmuteProcessEvents restores event delivery of a subset of events from a previously-muted process.
//
// It panics if es_unmute_process_events is unavailable at run time;
// use [TryEsUnmuteProcessEvents] to get an error instead.
//
// See: https://developer.apple.com/documentation/EndpointSecurity/es_unmute_process_events(_:_:_:_:)
func EsUnmuteProcessEvents(client *EsClient, audit_token *[32]byte, events *EsEventType, event_count uintptr) EsReturn {
	result, callErr := TryEsUnmuteProcessEvents(client, audit_token, events, event_count)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _esUnsubscribe func(client *EsClient, events *EsEventType, event_count uint32) EsReturn
var _esUnsubscribeErr error

// TryEsUnsubscribe is like [EsUnsubscribe] but returns an error
// instead of panicking if es_unsubscribe is unavailable at run time.
func TryEsUnsubscribe(client *EsClient, events *EsEventType, event_count uint32) (EsReturn, error) {
	if _esUnsubscribe == nil {
		return *new(EsReturn), symbolCallError("es_unsubscribe", "10.15", _esUnsubscribeErr)
	}
	return _esUnsubscribe(client, events, event_count), nil
}

// EsUnsubscribe unsubscribes the provided client from a set of events.
//
// It panics if es_unsubscribe is unavailable at run time;
// use [TryEsUnsubscribe] to get an error instead.
//
// See: https://developer.apple.com/documentation/EndpointSecurity/es_unsubscribe(_:_:_:)
func EsUnsubscribe(client *EsClient, events *EsEventType, event_count uint32) EsReturn {
	result, callErr := TryEsUnsubscribe(client, events, event_count)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _esUnsubscribeAll func(client *EsClient) EsReturn
var _esUnsubscribeAllErr error

// TryEsUnsubscribeAll is like [EsUnsubscribeAll] but returns an error
// instead of panicking if es_unsubscribe_all is unavailable at run time.
func TryEsUnsubscribeAll(client *EsClient) (EsReturn, error) {
	if _esUnsubscribeAll == nil {
		return *new(EsReturn), symbolCallError("es_unsubscribe_all", "10.15", _esUnsubscribeAllErr)
	}
	return _esUnsubscribeAll(client), nil
}

// EsUnsubscribeAll unsubscribes a client from all events.
//
// It panics if es_unsubscribe_all is unavailable at run time;
// use [TryEsUnsubscribeAll] to get an error instead.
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
	registerFunc(&_esClearCache, &_esClearCacheErr, frameworkHandle, "es_clear_cache", "10.15")
	registerFunc(&_esCopyMessage, &_esCopyMessageErr, frameworkHandle, "es_copy_message", "10.15")
	registerFunc(&_esDeleteClient, &_esDeleteClientErr, frameworkHandle, "es_delete_client", "10.15")
	registerFunc(&_esExecArg, &_esExecArgErr, frameworkHandle, "es_exec_arg", "10.15")
	registerFunc(&_esExecArgCount, &_esExecArgCountErr, frameworkHandle, "es_exec_arg_count", "10.15")
	registerFunc(&_esExecEnv, &_esExecEnvErr, frameworkHandle, "es_exec_env", "10.15")
	registerFunc(&_esExecEnvCount, &_esExecEnvCountErr, frameworkHandle, "es_exec_env_count", "10.15")
	registerFunc(&_esExecFd, &_esExecFdErr, frameworkHandle, "es_exec_fd", "11.0")
	registerFunc(&_esExecFdCount, &_esExecFdCountErr, frameworkHandle, "es_exec_fd_count", "11.0")
	registerFunc(&_esFreeMessage, &_esFreeMessageErr, frameworkHandle, "es_free_message", "10.15")
	registerFunc(&_esInvertMuting, &_esInvertMutingErr, frameworkHandle, "es_invert_muting", "13.0")
	registerFunc(&_esMessageSize, &_esMessageSizeErr, frameworkHandle, "es_message_size", "10.15")
	registerFunc(&_esMutePath, &_esMutePathErr, frameworkHandle, "es_mute_path", "12.0")
	registerFunc(&_esMutePathEvents, &_esMutePathEventsErr, frameworkHandle, "es_mute_path_events", "12.0")
	registerFunc(&_esMutePathLiteral, &_esMutePathLiteralErr, frameworkHandle, "es_mute_path_literal", "10.15")
	registerFunc(&_esMutePathPrefix, &_esMutePathPrefixErr, frameworkHandle, "es_mute_path_prefix", "10.15")
	registerFunc(&_esMuteProcess, &_esMuteProcessErr, frameworkHandle, "es_mute_process", "10.15")
	registerFunc(&_esMuteProcessEvents, &_esMuteProcessEventsErr, frameworkHandle, "es_mute_process_events", "12.0")
	registerFunc(&_esMutedPathsEvents, &_esMutedPathsEventsErr, frameworkHandle, "es_muted_paths_events", "12.0")
	registerFunc(&_esMutedProcessesFunc, &_esMutedProcessesFuncErr, frameworkHandle, "es_muted_processes", "10.15")
	registerFunc(&_esMutedProcessesEvents, &_esMutedProcessesEventsErr, frameworkHandle, "es_muted_processes_events", "12.0")
	registerFunc(&_esMutingInverted, &_esMutingInvertedErr, frameworkHandle, "es_muting_inverted", "13.0")
	registerFunc(&_esNewClient, &_esNewClientErr, frameworkHandle, "es_new_client", "10.15")
	registerFunc(&_esReleaseMessage, &_esReleaseMessageErr, frameworkHandle, "es_release_message", "11.0")
	registerFunc(&_esReleaseMutedPaths, &_esReleaseMutedPathsErr, frameworkHandle, "es_release_muted_paths", "12.0")
	registerFunc(&_esReleaseMutedProcesses, &_esReleaseMutedProcessesErr, frameworkHandle, "es_release_muted_processes", "12.0")
	registerFunc(&_esRespondAuthResult, &_esRespondAuthResultErr, frameworkHandle, "es_respond_auth_result", "10.15")
	registerFunc(&_esRespondFlagsResult, &_esRespondFlagsResultErr, frameworkHandle, "es_respond_flags_result", "10.15")
	registerFunc(&_esRetainMessage, &_esRetainMessageErr, frameworkHandle, "es_retain_message", "11.0")
	registerFunc(&_esSubscribe, &_esSubscribeErr, frameworkHandle, "es_subscribe", "10.15")
	registerFunc(&_esSubscriptions, &_esSubscriptionsErr, frameworkHandle, "es_subscriptions", "10.15")
	registerFunc(&_esUnmuteAllPaths, &_esUnmuteAllPathsErr, frameworkHandle, "es_unmute_all_paths", "10.15")
	registerFunc(&_esUnmuteAllTargetPaths, &_esUnmuteAllTargetPathsErr, frameworkHandle, "es_unmute_all_target_paths", "13.0")
	registerFunc(&_esUnmutePath, &_esUnmutePathErr, frameworkHandle, "es_unmute_path", "12.0")
	registerFunc(&_esUnmutePathEvents, &_esUnmutePathEventsErr, frameworkHandle, "es_unmute_path_events", "12.0")
	registerFunc(&_esUnmuteProcess, &_esUnmuteProcessErr, frameworkHandle, "es_unmute_process", "10.15")
	registerFunc(&_esUnmuteProcessEvents, &_esUnmuteProcessEventsErr, frameworkHandle, "es_unmute_process_events", "12.0")
	registerFunc(&_esUnsubscribe, &_esUnsubscribeErr, frameworkHandle, "es_unsubscribe", "10.15")
	registerFunc(&_esUnsubscribeAll, &_esUnsubscribeAllErr, frameworkHandle, "es_unsubscribe_all", "10.15")
}
