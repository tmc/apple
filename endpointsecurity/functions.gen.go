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

// EsClearCache clears all cached results for all clients.
//
// Introduced in macOS 10.15.
//
// See: https://developer.apple.com/documentation/EndpointSecurity/es_clear_cache(_:)
func EsClearCache(client *EsClient) EsClearCacheResult {
	if _esClearCacheSymbol == 0 {
		return EsClearCacheResultErrInternal
	}
	_r1 := appleffi.Call1(_esClearCacheSymbol, uintptr(unsafe.Pointer(client)))
	return EsClearCacheResult(_r1)
}

var _esCopyMessageSymbol uintptr
var _esCopyMessageErr error

// EsCopyMessage copies a message, by allocating new memory.
//
// Introduced in macOS 10.15.
//
// Deprecated: Deprecated since macOS 11.0. Use [es_retain_message(_:)](<https://developer.apple.com/documentation/EndpointSecurity/es_retain_message(_:)>) to retain a message.
//
// See: https://developer.apple.com/documentation/EndpointSecurity/es_copy_message(_:)
func EsCopyMessage(msg *EsMessage) *EsMessage {
	if _esCopyMessageSymbol == 0 {
		panic(symbolCallError("es_copy_message", "10.15", _esCopyMessageErr))
	}
	_r1 := appleffi.Call1(_esCopyMessageSymbol, uintptr(unsafe.Pointer(msg)))
	return *(*(*EsMessage))(unsafe.Pointer(&_r1))
}

var _esDeleteClientSymbol uintptr
var _esDeleteClientErr error

// EsDeleteClient destroys and disconnects a client instance from the Endpoint Security system.
//
// Introduced in macOS 10.15.
//
// See: https://developer.apple.com/documentation/EndpointSecurity/es_delete_client(_:)
func EsDeleteClient(client *EsClient) EsReturn {
	if _esDeleteClientSymbol == 0 {
		return EsReturnError
	}
	_r1 := appleffi.Call1(_esDeleteClientSymbol, uintptr(unsafe.Pointer(client)))
	return EsReturn(_r1)
}

var _esExecArg func(event *EsEventExec, index uint32) EsStringToken
var _esExecArgErr error

// EsExecArg gets the argument at the specified position from a process execution event.
//
// Introduced in macOS 10.15.
//
// See: https://developer.apple.com/documentation/EndpointSecurity/es_exec_arg(_:_:)
func EsExecArg(event *EsEventExec, index uint32) EsStringToken {
	if _esExecArg == nil {
		panic(symbolCallError("es_exec_arg", "10.15", _esExecArgErr))
	}
	return _esExecArg(event, index)
}

var _esExecArgCountSymbol uintptr
var _esExecArgCountErr error

// EsExecArgCount gets the number of arguments from a process execution event.
//
// Introduced in macOS 10.15.
//
// See: https://developer.apple.com/documentation/EndpointSecurity/es_exec_arg_count(_:)
func EsExecArgCount(event *EsEventExec) uint32 {
	if _esExecArgCountSymbol == 0 {
		panic(symbolCallError("es_exec_arg_count", "10.15", _esExecArgCountErr))
	}
	_r1 := appleffi.Call1(_esExecArgCountSymbol, uintptr(unsafe.Pointer(event)))
	return uint32(_r1)
}

var _esExecEntitlementsSymbol uintptr
var _esExecEntitlementsErr error

// EsExecEntitlements.
//
// Introduced in macOS 27.0.
func EsExecEntitlements(exec *EsEventExec) unsafe.Pointer {
	if _esExecEntitlementsSymbol == 0 {
		return nil
	}
	_r1 := appleffi.Call1(_esExecEntitlementsSymbol, uintptr(unsafe.Pointer(exec)))
	return *(*unsafe.Pointer)(unsafe.Pointer(&_r1))
}

var _esExecEnv func(event *EsEventExec, index uint32) EsStringToken
var _esExecEnvErr error

// EsExecEnv gets the environment variable at the specified position from a process execution event.
//
// Introduced in macOS 10.15.
//
// See: https://developer.apple.com/documentation/EndpointSecurity/es_exec_env(_:_:)
func EsExecEnv(event *EsEventExec, index uint32) EsStringToken {
	if _esExecEnv == nil {
		panic(symbolCallError("es_exec_env", "10.15", _esExecEnvErr))
	}
	return _esExecEnv(event, index)
}

var _esExecEnvCountSymbol uintptr
var _esExecEnvCountErr error

// EsExecEnvCount gets the number of environment variables from a process execution event.
//
// Introduced in macOS 10.15.
//
// See: https://developer.apple.com/documentation/EndpointSecurity/es_exec_env_count(_:)
func EsExecEnvCount(event *EsEventExec) uint32 {
	if _esExecEnvCountSymbol == 0 {
		panic(symbolCallError("es_exec_env_count", "10.15", _esExecEnvCountErr))
	}
	_r1 := appleffi.Call1(_esExecEnvCountSymbol, uintptr(unsafe.Pointer(event)))
	return uint32(_r1)
}

var _esExecFdSymbol uintptr
var _esExecFdErr error

// EsExecFd gets the file descriptor at the specified position from a process execution event.
//
// Introduced in macOS 11.0.
//
// See: https://developer.apple.com/documentation/EndpointSecurity/es_exec_fd(_:_:)
func EsExecFd(event *EsEventExec, index uint32) *EsFd {
	if _esExecFdSymbol == 0 {
		panic(symbolCallError("es_exec_fd", "11.0", _esExecFdErr))
	}
	_r1 := appleffi.Call2(_esExecFdSymbol, uintptr(unsafe.Pointer(event)), uintptr(index))
	return *(*(*EsFd))(unsafe.Pointer(&_r1))
}

var _esExecFdCountSymbol uintptr
var _esExecFdCountErr error

// EsExecFdCount gets the number of file descriptors from a process execution event.
//
// Introduced in macOS 11.0.
//
// See: https://developer.apple.com/documentation/EndpointSecurity/es_exec_fd_count(_:)
func EsExecFdCount(event *EsEventExec) uint32 {
	if _esExecFdCountSymbol == 0 {
		panic(symbolCallError("es_exec_fd_count", "11.0", _esExecFdCountErr))
	}
	_r1 := appleffi.Call1(_esExecFdCountSymbol, uintptr(unsafe.Pointer(event)))
	return uint32(_r1)
}

var _esFreeMessageSymbol uintptr
var _esFreeMessageErr error

// EsFreeMessage frees the memory allocated for the given message.
//
// Introduced in macOS 10.15.
//
// Deprecated: Deprecated since macOS 11.0. Use [es_release_message(_:)](<https://developer.apple.com/documentation/EndpointSecurity/es_release_message(_:)>) to release a message.
//
// See: https://developer.apple.com/documentation/EndpointSecurity/es_free_message(_:)
func EsFreeMessage(msg *EsMessage) {
	if _esFreeMessageSymbol == 0 {
		panic(symbolCallError("es_free_message", "10.15", _esFreeMessageErr))
	}
	appleffi.Call1(_esFreeMessageSymbol, uintptr(unsafe.Pointer(msg)))
}

var _esGetDeadlineMaxMillisecondsSymbol uintptr
var _esGetDeadlineMaxMillisecondsErr error

// EsGetDeadlineMaxMilliseconds.
//
// Introduced in macOS 27.0.
func EsGetDeadlineMaxMilliseconds(client *EsClient, event EsEventType, milliseconds *uint32) EsReturn {
	if _esGetDeadlineMaxMillisecondsSymbol == 0 {
		return EsReturnError
	}
	_r1 := appleffi.Call3(_esGetDeadlineMaxMillisecondsSymbol, uintptr(unsafe.Pointer(client)), uintptr(event), uintptr(unsafe.Pointer(milliseconds)))
	return EsReturn(_r1)
}

var _esGetDeadlineMinMillisecondsSymbol uintptr
var _esGetDeadlineMinMillisecondsErr error

// EsGetDeadlineMinMilliseconds.
//
// Introduced in macOS 27.0.
func EsGetDeadlineMinMilliseconds(client *EsClient, event EsEventType, milliseconds *uint32) EsReturn {
	if _esGetDeadlineMinMillisecondsSymbol == 0 {
		return EsReturnError
	}
	_r1 := appleffi.Call3(_esGetDeadlineMinMillisecondsSymbol, uintptr(unsafe.Pointer(client)), uintptr(event), uintptr(unsafe.Pointer(milliseconds)))
	return EsReturn(_r1)
}

var _esGetDeadlineMissModeSymbol uintptr
var _esGetDeadlineMissModeErr error

// EsGetDeadlineMissMode.
//
// Introduced in macOS 27.0.
func EsGetDeadlineMissMode(client *EsClient, mode unsafe.Pointer) EsReturn {
	if _esGetDeadlineMissModeSymbol == 0 {
		return EsReturnError
	}
	_r1 := appleffi.Call2(_esGetDeadlineMissModeSymbol, uintptr(unsafe.Pointer(client)), uintptr(mode))
	return EsReturn(_r1)
}

var _esInvertMutingSymbol uintptr
var _esInvertMutingErr error

// EsInvertMuting.
//
// Introduced in macOS 13.0.
//
// See: https://developer.apple.com/documentation/EndpointSecurity/es_invert_muting(_:_:)
func EsInvertMuting(client *EsClient, mute_type EsMuteInversionType) EsReturn {
	if _esInvertMutingSymbol == 0 {
		return EsReturnError
	}
	_r1 := appleffi.Call2(_esInvertMutingSymbol, uintptr(unsafe.Pointer(client)), uintptr(mute_type))
	return EsReturn(_r1)
}

var _esMessageSizeSymbol uintptr
var _esMessageSizeErr error

// EsMessageSize calculates the size of a message structure.
//
// Introduced in macOS 10.15.
//
// Deprecated: Deprecated since macOS 11.0. Use [es_retain_message(_:)](<https://developer.apple.com/documentation/EndpointSecurity/es_retain_message(_:)>) to retain a message. Don’t use [es_message_size(_:)](<https://developer.apple.com/documentation/EndpointSecurity/es_message_size(_:)>) in conjunction with attempting to copy a message; doing so will result in use-after-free bugs.
//
// See: https://developer.apple.com/documentation/EndpointSecurity/es_message_size(_:)
func EsMessageSize(msg *EsMessage) uintptr {
	if _esMessageSizeSymbol == 0 {
		panic(symbolCallError("es_message_size", "10.15", _esMessageSizeErr))
	}
	_r1 := appleffi.Call1(_esMessageSizeSymbol, uintptr(unsafe.Pointer(msg)))
	return _r1
}

var _esMutePath func(client *EsClient, path string, type_ EsMutePathType) EsReturn
var _esMutePathErr error

// EsMutePath suppresses events from executables that match a given path.
//
// Introduced in macOS 12.0.
//
// See: https://developer.apple.com/documentation/EndpointSecurity/es_mute_path(_:_:_:)
func EsMutePath(client *EsClient, path string, type_ EsMutePathType) EsReturn {
	if _esMutePath == nil {
		return EsReturnError
	}
	return _esMutePath(client, path, type_)
}

var _esMutePathEvents func(client *EsClient, path string, type_ EsMutePathType, events *EsEventType, event_count uintptr) EsReturn
var _esMutePathEventsErr error

// EsMutePathEvents suppresses a subset of events from executables that match a given path.
//
// Introduced in macOS 12.0.
//
// See: https://developer.apple.com/documentation/EndpointSecurity/es_mute_path_events(_:_:_:_:_:)
func EsMutePathEvents(client *EsClient, path string, type_ EsMutePathType, events *EsEventType, event_count uintptr) EsReturn {
	if _esMutePathEvents == nil {
		return EsReturnError
	}
	return _esMutePathEvents(client, path, type_, events, event_count)
}

var _esMutePathLiteral func(client *EsClient, path_literal string) EsReturn
var _esMutePathLiteralErr error

// EsMutePathLiteral suppresses events from executables matching a path literal.
//
// Introduced in macOS 10.15.
//
// Deprecated: Deprecated since macOS 12.0. Use [es_mute_path(_:_:_:)](<https://developer.apple.com/documentation/EndpointSecurity/es_mute_path(_:_:_:)>) or [es_mute_path_events(_:_:_:_:_:)](<https://developer.apple.com/documentation/EndpointSecurity/es_mute_path_events(_:_:_:_:_:)>) instead.
//
// See: https://developer.apple.com/documentation/EndpointSecurity/es_mute_path_literal(_:_:)
func EsMutePathLiteral(client *EsClient, path_literal string) EsReturn {
	if _esMutePathLiteral == nil {
		return EsReturnError
	}
	return _esMutePathLiteral(client, path_literal)
}

var _esMutePathPrefix func(client *EsClient, path_prefix string) EsReturn
var _esMutePathPrefixErr error

// EsMutePathPrefix suppresses events from executables matching a path prefix.
//
// Introduced in macOS 10.15.
//
// Deprecated: Deprecated since macOS 12.0. Use [es_mute_path(_:_:_:)](<https://developer.apple.com/documentation/EndpointSecurity/es_mute_path(_:_:_:)>) or [es_mute_path_events(_:_:_:_:_:)](<https://developer.apple.com/documentation/EndpointSecurity/es_mute_path_events(_:_:_:_:_:)>) instead.
//
// See: https://developer.apple.com/documentation/EndpointSecurity/es_mute_path_prefix(_:_:)
func EsMutePathPrefix(client *EsClient, path_prefix string) EsReturn {
	if _esMutePathPrefix == nil {
		return EsReturnError
	}
	return _esMutePathPrefix(client, path_prefix)
}

var _esMuteProcessSymbol uintptr
var _esMuteProcessErr error

// EsMuteProcess suppresses events from a given process.
//
// Introduced in macOS 10.15.
//
// See: https://developer.apple.com/documentation/EndpointSecurity/es_mute_process(_:_:)
func EsMuteProcess(client *EsClient, audit_token *struct{ Val [8]uint32 }) EsReturn {
	if _esMuteProcessSymbol == 0 {
		return EsReturnError
	}
	_r1 := appleffi.Call2(_esMuteProcessSymbol, uintptr(unsafe.Pointer(client)), uintptr(unsafe.Pointer(audit_token)))
	return EsReturn(_r1)
}

var _esMuteProcessEventsSymbol uintptr
var _esMuteProcessEventsErr error

// EsMuteProcessEvents suppresses a subset of events from a given process.
//
// Introduced in macOS 12.0.
//
// See: https://developer.apple.com/documentation/EndpointSecurity/es_mute_process_events(_:_:_:_:)
func EsMuteProcessEvents(client *EsClient, audit_token *struct{ Val [8]uint32 }, events *EsEventType, event_count uintptr) EsReturn {
	if _esMuteProcessEventsSymbol == 0 {
		return EsReturnError
	}
	_r1 := appleffi.Call4(_esMuteProcessEventsSymbol, uintptr(unsafe.Pointer(client)), uintptr(unsafe.Pointer(audit_token)), uintptr(unsafe.Pointer(events)), event_count)
	return EsReturn(_r1)
}

var _esMutedPathsEventsSymbol uintptr
var _esMutedPathsEventsErr error

// EsMutedPathsEvents retrieve a list of all muted paths.
//
// Introduced in macOS 12.0.
//
// See: https://developer.apple.com/documentation/EndpointSecurity/es_muted_paths_events(_:_:)
func EsMutedPathsEvents(client *EsClient, muted_paths **EsMutedPaths) EsReturn {
	if _esMutedPathsEventsSymbol == 0 {
		return EsReturnError
	}
	_r1 := appleffi.Call2(_esMutedPathsEventsSymbol, uintptr(unsafe.Pointer(client)), uintptr(unsafe.Pointer(muted_paths)))
	return EsReturn(_r1)
}

var _esMutedProcessesFuncSymbol uintptr
var _esMutedProcessesFuncErr error

// EsMutedProcessesFunc generates a list of muted processes.
//
// Introduced in macOS 10.15.
//
// Deprecated: Deprecated since macOS 12.0. Use [es_muted_processes_events(_:_:)](<https://developer.apple.com/documentation/EndpointSecurity/es_muted_processes_events(_:_:)>) instead.
//
// See: https://developer.apple.com/documentation/EndpointSecurity/es_muted_processes(_:_:_:)
func EsMutedProcessesFunc(client *EsClient, count *uintptr, audit_tokens **struct{ Val [8]uint32 }) EsReturn {
	if _esMutedProcessesFuncSymbol == 0 {
		return EsReturnError
	}
	_r1 := appleffi.Call3(_esMutedProcessesFuncSymbol, uintptr(unsafe.Pointer(client)), uintptr(unsafe.Pointer(count)), uintptr(unsafe.Pointer(audit_tokens)))
	return EsReturn(_r1)
}

var _esMutedProcessesEventsSymbol uintptr
var _esMutedProcessesEventsErr error

// EsMutedProcessesEvents retrieve a list of all muted processes.
//
// Introduced in macOS 12.0.
//
// See: https://developer.apple.com/documentation/EndpointSecurity/es_muted_processes_events(_:_:)
func EsMutedProcessesEvents(client *EsClient, muted_processes **EsMutedProcesses) EsReturn {
	if _esMutedProcessesEventsSymbol == 0 {
		return EsReturnError
	}
	_r1 := appleffi.Call2(_esMutedProcessesEventsSymbol, uintptr(unsafe.Pointer(client)), uintptr(unsafe.Pointer(muted_processes)))
	return EsReturn(_r1)
}

var _esMutingInvertedSymbol uintptr
var _esMutingInvertedErr error

// EsMutingInverted.
//
// Introduced in macOS 13.0.
//
// See: https://developer.apple.com/documentation/EndpointSecurity/es_muting_inverted(_:_:)
func EsMutingInverted(client *EsClient, mute_type EsMuteInversionType) EsMuteInvertedReturn {
	if _esMutingInvertedSymbol == 0 {
		panic(symbolCallError("es_muting_inverted", "13.0", _esMutingInvertedErr))
	}
	_r1 := appleffi.Call2(_esMutingInvertedSymbol, uintptr(unsafe.Pointer(client)), uintptr(mute_type))
	return EsMuteInvertedReturn(_r1)
}

var _esNewClient func(client **Es_client_t, handler unsafe.Pointer) EsNewClientResult
var _esNewClientErr error

// EsNewClient creates a new client instance and connects it to the Endpoint Security system.
//
// Introduced in macOS 10.15.
//
// See: https://developer.apple.com/documentation/EndpointSecurity/es_new_client(_:_:)
func EsNewClient(client **Es_client_t, handler func(*Es_client_t, *Es_message_t)) EsNewClientResult {
	if _esNewClient == nil {
		return EsNewClientResultErrInternal
	}
	_block0Value := objc.NewBlock(func(_ objc.Block, blockArg0 *Es_client_t, blockArg1 *Es_message_t) { handler(blockArg0, blockArg1) })
	defer _block0Value.Release()
	_block0 := *(*unsafe.Pointer)(unsafe.Pointer(&_block0Value))
	return _esNewClient(client, _block0)
}

var _esNewDescendantsClient func(client **EsClient, handler unsafe.Pointer) EsNewClientResult
var _esNewDescendantsClientErr error

// EsNewDescendantsClient.
//
// Introduced in macOS 27.0.
func EsNewDescendantsClient(client **EsClient, handler func(*Es_client_t, *Es_message_t)) EsNewClientResult {
	if _esNewDescendantsClient == nil {
		return EsNewClientResultErrInternal
	}
	_block0Value := objc.NewBlock(func(_ objc.Block, blockArg0 *Es_client_t, blockArg1 *Es_message_t) { handler(blockArg0, blockArg1) })
	defer _block0Value.Release()
	_block0 := *(*unsafe.Pointer)(unsafe.Pointer(&_block0Value))
	return _esNewDescendantsClient(client, _block0)
}

var _esReleaseMessageSymbol uintptr
var _esReleaseMessageErr error

// EsReleaseMessage releases a previously-retained message.
//
// Introduced in macOS 11.0.
//
// See: https://developer.apple.com/documentation/EndpointSecurity/es_release_message(_:)
func EsReleaseMessage(msg *EsMessage) {
	if _esReleaseMessageSymbol == 0 {
		panic(symbolCallError("es_release_message", "11.0", _esReleaseMessageErr))
	}
	appleffi.Call1(_esReleaseMessageSymbol, uintptr(unsafe.Pointer(msg)))
}

var _esReleaseMutedPathsSymbol uintptr
var _esReleaseMutedPathsErr error

// EsReleaseMutedPaths frees resources associated with a set of previously-retrieved muted paths.
//
// Introduced in macOS 12.0.
//
// See: https://developer.apple.com/documentation/EndpointSecurity/es_release_muted_paths(_:)
func EsReleaseMutedPaths(muted_paths *EsMutedPaths) {
	if _esReleaseMutedPathsSymbol == 0 {
		panic(symbolCallError("es_release_muted_paths", "12.0", _esReleaseMutedPathsErr))
	}
	appleffi.Call1(_esReleaseMutedPathsSymbol, uintptr(unsafe.Pointer(muted_paths)))
}

var _esReleaseMutedProcessesSymbol uintptr
var _esReleaseMutedProcessesErr error

// EsReleaseMutedProcesses frees resources associated with a set of previously-retrieved muted processes.
//
// Introduced in macOS 12.0.
//
// See: https://developer.apple.com/documentation/EndpointSecurity/es_release_muted_processes(_:)
func EsReleaseMutedProcesses(muted_processes *EsMutedProcesses) {
	if _esReleaseMutedProcessesSymbol == 0 {
		panic(symbolCallError("es_release_muted_processes", "12.0", _esReleaseMutedProcessesErr))
	}
	appleffi.Call1(_esReleaseMutedProcessesSymbol, uintptr(unsafe.Pointer(muted_processes)))
}

var _esRespondAuthResultSymbol uintptr
var _esRespondAuthResultErr error

// EsRespondAuthResult responds to an event that requires an authorization response.
//
// Introduced in macOS 10.15.
//
// See: https://developer.apple.com/documentation/EndpointSecurity/es_respond_auth_result(_:_:_:_:)
func EsRespondAuthResult(client *EsClient, message *EsMessage, result EsAuthResult, cache bool) EsRespondResult {
	if _esRespondAuthResultSymbol == 0 {
		return EsRespondResultErrInternal
	}
	_r1 := appleffi.Call4(_esRespondAuthResultSymbol, uintptr(unsafe.Pointer(client)), uintptr(unsafe.Pointer(message)), uintptr(result), ffiBoolToUintptr(cache))
	return EsRespondResult(_r1)
}

var _esRespondFlagsResultSymbol uintptr
var _esRespondFlagsResultErr error

// EsRespondFlagsResult responds to an event that requires authorization flags as a response.
//
// Introduced in macOS 10.15.
//
// See: https://developer.apple.com/documentation/EndpointSecurity/es_respond_flags_result(_:_:_:_:)
func EsRespondFlagsResult(client *EsClient, message *EsMessage, authorized_flags uint32, cache bool) EsRespondResult {
	if _esRespondFlagsResultSymbol == 0 {
		return EsRespondResultErrInternal
	}
	_r1 := appleffi.Call4(_esRespondFlagsResultSymbol, uintptr(unsafe.Pointer(client)), uintptr(unsafe.Pointer(message)), uintptr(authorized_flags), ffiBoolToUintptr(cache))
	return EsRespondResult(_r1)
}

var _esRetainMessageSymbol uintptr
var _esRetainMessageErr error

// EsRetainMessage retains the given message, extending its lifetime until released.
//
// Introduced in macOS 11.0.
//
// See: https://developer.apple.com/documentation/EndpointSecurity/es_retain_message(_:)
func EsRetainMessage(msg *EsMessage) {
	if _esRetainMessageSymbol == 0 {
		panic(symbolCallError("es_retain_message", "11.0", _esRetainMessageErr))
	}
	appleffi.Call1(_esRetainMessageSymbol, uintptr(unsafe.Pointer(msg)))
}

var _esSetDeadlineMaxMillisecondsSymbol uintptr
var _esSetDeadlineMaxMillisecondsErr error

// EsSetDeadlineMaxMilliseconds.
//
// Introduced in macOS 27.0.
func EsSetDeadlineMaxMilliseconds(client *EsClient, events *EsEventType, event_count uint32, milliseconds uint32) EsReturn {
	if _esSetDeadlineMaxMillisecondsSymbol == 0 {
		return EsReturnError
	}
	_r1 := appleffi.Call4(_esSetDeadlineMaxMillisecondsSymbol, uintptr(unsafe.Pointer(client)), uintptr(unsafe.Pointer(events)), uintptr(event_count), uintptr(milliseconds))
	return EsReturn(_r1)
}

var _esSetDeadlineMinMillisecondsSymbol uintptr
var _esSetDeadlineMinMillisecondsErr error

// EsSetDeadlineMinMilliseconds.
//
// Introduced in macOS 27.0.
func EsSetDeadlineMinMilliseconds(client *EsClient, events *EsEventType, event_count uint32, milliseconds uint32) EsReturn {
	if _esSetDeadlineMinMillisecondsSymbol == 0 {
		return EsReturnError
	}
	_r1 := appleffi.Call4(_esSetDeadlineMinMillisecondsSymbol, uintptr(unsafe.Pointer(client)), uintptr(unsafe.Pointer(events)), uintptr(event_count), uintptr(milliseconds))
	return EsReturn(_r1)
}

var _esSetDeadlineMissModeSymbol uintptr
var _esSetDeadlineMissModeErr error

// EsSetDeadlineMissMode.
//
// Introduced in macOS 27.0.
func EsSetDeadlineMissMode(client *EsClient, mode unsafe.Pointer) EsReturn {
	if _esSetDeadlineMissModeSymbol == 0 {
		return EsReturnError
	}
	_r1 := appleffi.Call2(_esSetDeadlineMissModeSymbol, uintptr(unsafe.Pointer(client)), uintptr(mode))
	return EsReturn(_r1)
}

var _esSubscribeSymbol uintptr
var _esSubscribeErr error

// EsSubscribe subscribes a client to a set of events.
//
// Introduced in macOS 10.15.
//
// See: https://developer.apple.com/documentation/EndpointSecurity/es_subscribe(_:_:_:)
func EsSubscribe(client *EsClient, events *EsEventType, event_count uint32) EsReturn {
	if _esSubscribeSymbol == 0 {
		return EsReturnError
	}
	_r1 := appleffi.Call3(_esSubscribeSymbol, uintptr(unsafe.Pointer(client)), uintptr(unsafe.Pointer(events)), uintptr(event_count))
	return EsReturn(_r1)
}

var _esSubscriptionsSymbol uintptr
var _esSubscriptionsErr error

// EsSubscriptions returns a list of the client’s subscriptions.
//
// Introduced in macOS 10.15.
//
// See: https://developer.apple.com/documentation/EndpointSecurity/es_subscriptions(_:_:_:)
func EsSubscriptions(client *EsClient, count *uintptr, subscriptions **EsEventType) EsReturn {
	if _esSubscriptionsSymbol == 0 {
		return EsReturnError
	}
	_r1 := appleffi.Call3(_esSubscriptionsSymbol, uintptr(unsafe.Pointer(client)), uintptr(unsafe.Pointer(count)), uintptr(unsafe.Pointer(subscriptions)))
	return EsReturn(_r1)
}

var _esSyncClient func(client *EsClient, block func()) EsReturn
var _esSyncClientErr error

// EsSyncClient.
//
// Introduced in macOS 27.0.
func EsSyncClient(client *EsClient, block func()) EsReturn {
	if _esSyncClient == nil {
		return EsReturnError
	}
	return _esSyncClient(client, block)
}

var _esUnmuteAllPathsSymbol uintptr
var _esUnmuteAllPathsErr error

// EsUnmuteAllPaths restores event delivery from previously-muted paths.
//
// Introduced in macOS 10.15.
//
// See: https://developer.apple.com/documentation/EndpointSecurity/es_unmute_all_paths(_:)
func EsUnmuteAllPaths(client *EsClient) EsReturn {
	if _esUnmuteAllPathsSymbol == 0 {
		return EsReturnError
	}
	_r1 := appleffi.Call1(_esUnmuteAllPathsSymbol, uintptr(unsafe.Pointer(client)))
	return EsReturn(_r1)
}

var _esUnmuteAllTargetPathsSymbol uintptr
var _esUnmuteAllTargetPathsErr error

// EsUnmuteAllTargetPaths.
//
// Introduced in macOS 13.0.
//
// See: https://developer.apple.com/documentation/EndpointSecurity/es_unmute_all_target_paths(_:)
func EsUnmuteAllTargetPaths(client *EsClient) EsReturn {
	if _esUnmuteAllTargetPathsSymbol == 0 {
		return EsReturnError
	}
	_r1 := appleffi.Call1(_esUnmuteAllTargetPathsSymbol, uintptr(unsafe.Pointer(client)))
	return EsReturn(_r1)
}

var _esUnmutePath func(client *EsClient, path string, type_ EsMutePathType) EsReturn
var _esUnmutePathErr error

// EsUnmutePath restores event delivery from a previously-muted path.
//
// Introduced in macOS 12.0.
//
// See: https://developer.apple.com/documentation/EndpointSecurity/es_unmute_path(_:_:_:)
func EsUnmutePath(client *EsClient, path string, type_ EsMutePathType) EsReturn {
	if _esUnmutePath == nil {
		return EsReturnError
	}
	return _esUnmutePath(client, path, type_)
}

var _esUnmutePathEvents func(client *EsClient, path string, type_ EsMutePathType, events *EsEventType, event_count uintptr) EsReturn
var _esUnmutePathEventsErr error

// EsUnmutePathEvents restores event delivery of a subset of events from a previously-muted path.
//
// Introduced in macOS 12.0.
//
// See: https://developer.apple.com/documentation/EndpointSecurity/es_unmute_path_events(_:_:_:_:_:)
func EsUnmutePathEvents(client *EsClient, path string, type_ EsMutePathType, events *EsEventType, event_count uintptr) EsReturn {
	if _esUnmutePathEvents == nil {
		return EsReturnError
	}
	return _esUnmutePathEvents(client, path, type_, events, event_count)
}

var _esUnmuteProcessSymbol uintptr
var _esUnmuteProcessErr error

// EsUnmuteProcess restores event delivery from a previously-muted process.
//
// Introduced in macOS 10.15.
//
// See: https://developer.apple.com/documentation/EndpointSecurity/es_unmute_process(_:_:)
func EsUnmuteProcess(client *EsClient, audit_token *struct{ Val [8]uint32 }) EsReturn {
	if _esUnmuteProcessSymbol == 0 {
		return EsReturnError
	}
	_r1 := appleffi.Call2(_esUnmuteProcessSymbol, uintptr(unsafe.Pointer(client)), uintptr(unsafe.Pointer(audit_token)))
	return EsReturn(_r1)
}

var _esUnmuteProcessEventsSymbol uintptr
var _esUnmuteProcessEventsErr error

// EsUnmuteProcessEvents restores event delivery of a subset of events from a previously-muted process.
//
// Introduced in macOS 12.0.
//
// See: https://developer.apple.com/documentation/EndpointSecurity/es_unmute_process_events(_:_:_:_:)
func EsUnmuteProcessEvents(client *EsClient, audit_token *struct{ Val [8]uint32 }, events *EsEventType, event_count uintptr) EsReturn {
	if _esUnmuteProcessEventsSymbol == 0 {
		return EsReturnError
	}
	_r1 := appleffi.Call4(_esUnmuteProcessEventsSymbol, uintptr(unsafe.Pointer(client)), uintptr(unsafe.Pointer(audit_token)), uintptr(unsafe.Pointer(events)), event_count)
	return EsReturn(_r1)
}

var _esUnsubscribeSymbol uintptr
var _esUnsubscribeErr error

// EsUnsubscribe unsubscribes the provided client from a set of events.
//
// Introduced in macOS 10.15.
//
// See: https://developer.apple.com/documentation/EndpointSecurity/es_unsubscribe(_:_:_:)
func EsUnsubscribe(client *EsClient, events *EsEventType, event_count uint32) EsReturn {
	if _esUnsubscribeSymbol == 0 {
		return EsReturnError
	}
	_r1 := appleffi.Call3(_esUnsubscribeSymbol, uintptr(unsafe.Pointer(client)), uintptr(unsafe.Pointer(events)), uintptr(event_count))
	return EsReturn(_r1)
}

var _esUnsubscribeAllSymbol uintptr
var _esUnsubscribeAllErr error

// EsUnsubscribeAll unsubscribes a client from all events.
//
// Introduced in macOS 10.15.
//
// See: https://developer.apple.com/documentation/EndpointSecurity/es_unsubscribe_all(_:)
func EsUnsubscribeAll(client *EsClient) EsReturn {
	if _esUnsubscribeAllSymbol == 0 {
		return EsReturnError
	}
	_r1 := appleffi.Call1(_esUnsubscribeAllSymbol, uintptr(unsafe.Pointer(client)))
	return EsReturn(_r1)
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
