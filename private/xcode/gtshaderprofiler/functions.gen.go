// Code generated from Apple documentation for gtshaderprofiler. DO NOT EDIT.

package gtshaderprofiler

import (
	"fmt"
	"math"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/tmc/apple/internal/appleffi"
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
		return fmt.Sprintf("gtshaderprofiler: symbol %s unavailable on this system (introduced in macOS %s)", e.symbol, e.introduced)
	}
	return fmt.Sprintf("gtshaderprofiler: symbol %s unavailable on this system", e.symbol)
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
		return fmt.Errorf("gtshaderprofiler: symbol %s unavailable because the framework could not be loaded", name)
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
			*errDst = fmt.Errorf("gtshaderprofiler: register symbol %s: %v", name, r)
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

// SymbolAddress returns the address of name in gtshaderprofiler, whether or not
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
		return 0, fmt.Errorf("gtshaderprofiler: symbol %s unavailable because the framework could not be loaded", name)
	}
	sym, err := purego.Dlsym(frameworkHandle, name)
	if err != nil || sym == 0 {
		return 0, missingSymbolError(name, "", err)
	}
	return sym, nil
}

// SymbolAvailable reports whether the gtshaderprofiler C symbol name was resolved
// in the loaded framework at startup.
func SymbolAvailable(name string) bool {
	_, err := SymbolAddress(name)
	return err == nil
}

// SymbolError returns the error from resolving the gtshaderprofiler C symbol name,
// or nil if the symbol is available.
func SymbolError(name string) error {
	_, err := SymbolAddress(name)
	return err
}

// BindFunc binds the gtshaderprofiler symbol name into fptr, which must be a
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
			err = fmt.Errorf("gtshaderprofiler: bind symbol %s: %v", name, r)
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

var _agxpsApsCliqueInstructionTraceGetExecutionEventsSymbol uintptr
var _agxpsApsCliqueInstructionTraceGetExecutionEventsErr error

func tryAgxpsApsCliqueInstructionTraceGetExecutionEvents(trace AGXPSCliqueInstructionTraceRef, position uint64, out unsafe.Pointer, first uint64, count uint64) (bool, error) {
	if _agxpsApsCliqueInstructionTraceGetExecutionEventsSymbol == 0 {
		return false, symbolCallError("agxps_aps_clique_instruction_trace_get_execution_events", "", _agxpsApsCliqueInstructionTraceGetExecutionEventsErr)
	}
	_r1 := appleffi.Call5(_agxpsApsCliqueInstructionTraceGetExecutionEventsSymbol, uintptr(trace), uintptr(position), uintptr(out), uintptr(first), uintptr(count))
	return byte(_r1) != 0, nil
}

// AgxpsApsCliqueInstructionTraceGetExecutionEvents signature unverified against the installed image; recorded from another build: otool -arch arm64 -tvV of GTShaderProfiler UUID 9806CB17-3254-3EBA-9AC0-1695C4816808 (Xcode 26.6), read by hand: 0x506164 null-checks x0 and x2 and reads x1 as a position; the copy reads x3 as the first index and x4 as the count (mov x20,x4; add x1,x3,x8).
func AgxpsApsCliqueInstructionTraceGetExecutionEvents(trace AGXPSCliqueInstructionTraceRef, position uint64, out unsafe.Pointer, first uint64, count uint64) (bool, error) {
	return tryAgxpsApsCliqueInstructionTraceGetExecutionEvents(trace, position, out, first, count)
}

var _agxpsApsCliqueInstructionTraceGetExecutionEventsNumSymbol uintptr
var _agxpsApsCliqueInstructionTraceGetExecutionEventsNumErr error

func tryAgxpsApsCliqueInstructionTraceGetExecutionEventsNum(trace AGXPSCliqueInstructionTraceRef, position uint64) (uint64, error) {
	if _agxpsApsCliqueInstructionTraceGetExecutionEventsNumSymbol == 0 {
		return 0, symbolCallError("agxps_aps_clique_instruction_trace_get_execution_events_num", "", _agxpsApsCliqueInstructionTraceGetExecutionEventsNumErr)
	}
	_r1 := appleffi.Call2(_agxpsApsCliqueInstructionTraceGetExecutionEventsNumSymbol, uintptr(trace), uintptr(position))
	return uint64(_r1), nil
}

// AgxpsApsCliqueInstructionTraceGetExecutionEventsNum signature unverified against the installed image; recorded from another build: otool -arch arm64 -tvV of GTShaderProfiler UUID 9806CB17-3254-3EBA-9AC0-1695C4816808 (Xcode 26.6), read by hand: 0x506198 splits x1 into a low-byte index and x1>>8 (and x8,x1,#0xff; lsr x1,x1,#8) before a tail branch.
func AgxpsApsCliqueInstructionTraceGetExecutionEventsNum(trace AGXPSCliqueInstructionTraceRef, position uint64) (uint64, error) {
	return tryAgxpsApsCliqueInstructionTraceGetExecutionEventsNum(trace, position)
}

var _agxpsApsCliqueInstructionTraceGetPCAdvancesSymbol uintptr
var _agxpsApsCliqueInstructionTraceGetPCAdvancesErr error

func tryAgxpsApsCliqueInstructionTraceGetPCAdvances(trace AGXPSCliqueInstructionTraceRef, position uint64, out unsafe.Pointer, first uint64, count uint64) (bool, error) {
	if _agxpsApsCliqueInstructionTraceGetPCAdvancesSymbol == 0 {
		return false, symbolCallError("agxps_aps_clique_instruction_trace_get_pc_advances", "", _agxpsApsCliqueInstructionTraceGetPCAdvancesErr)
	}
	_r1 := appleffi.Call5(_agxpsApsCliqueInstructionTraceGetPCAdvancesSymbol, uintptr(trace), uintptr(position), uintptr(out), uintptr(first), uintptr(count))
	return byte(_r1) != 0, nil
}

// AgxpsApsCliqueInstructionTraceGetPCAdvances signature unverified against the installed image; recorded from another build: otool -arch arm64 -tvV of GTShaderProfiler UUID 9806CB17-3254-3EBA-9AC0-1695C4816808 (Xcode 26.6), read by hand: 0x505d50 null-checks x0 and x2 and reads x1 as a position; the copy reads x3 as the first index and x4 as the count (mov x20,x4; add x1,x3,x8).
func AgxpsApsCliqueInstructionTraceGetPCAdvances(trace AGXPSCliqueInstructionTraceRef, position uint64, out unsafe.Pointer, first uint64, count uint64) (bool, error) {
	return tryAgxpsApsCliqueInstructionTraceGetPCAdvances(trace, position, out, first, count)
}

var _agxpsApsCliqueInstructionTraceGetPCAdvancesNumSymbol uintptr
var _agxpsApsCliqueInstructionTraceGetPCAdvancesNumErr error

func tryAgxpsApsCliqueInstructionTraceGetPCAdvancesNum(trace AGXPSCliqueInstructionTraceRef, position uint64) (uint64, error) {
	if _agxpsApsCliqueInstructionTraceGetPCAdvancesNumSymbol == 0 {
		return 0, symbolCallError("agxps_aps_clique_instruction_trace_get_pc_advances_num", "", _agxpsApsCliqueInstructionTraceGetPCAdvancesNumErr)
	}
	_r1 := appleffi.Call2(_agxpsApsCliqueInstructionTraceGetPCAdvancesNumSymbol, uintptr(trace), uintptr(position))
	return uint64(_r1), nil
}

// AgxpsApsCliqueInstructionTraceGetPCAdvancesNum signature unverified against the installed image; recorded from another build: otool -arch arm64 -tvV of GTShaderProfiler UUID 9806CB17-3254-3EBA-9AC0-1695C4816808 (Xcode 26.6), read by hand: 0x505e94 splits x1 into a low-byte index and x1>>8 (and x8,x1,#0xff; lsr x1,x1,#8) before a tail branch.
func AgxpsApsCliqueInstructionTraceGetPCAdvancesNum(trace AGXPSCliqueInstructionTraceRef, position uint64) (uint64, error) {
	return tryAgxpsApsCliqueInstructionTraceGetPCAdvancesNum(trace, position)
}

var _agxpsApsCliqueInstructionTraceGetTimestampReferencesSymbol uintptr
var _agxpsApsCliqueInstructionTraceGetTimestampReferencesErr error

func tryAgxpsApsCliqueInstructionTraceGetTimestampReferences(trace AGXPSCliqueInstructionTraceRef, position uint64, out unsafe.Pointer, first uint64, count uint64) (bool, error) {
	if _agxpsApsCliqueInstructionTraceGetTimestampReferencesSymbol == 0 {
		return false, symbolCallError("agxps_aps_clique_instruction_trace_get_timestamp_references", "", _agxpsApsCliqueInstructionTraceGetTimestampReferencesErr)
	}
	_r1 := appleffi.Call5(_agxpsApsCliqueInstructionTraceGetTimestampReferencesSymbol, uintptr(trace), uintptr(position), uintptr(out), uintptr(first), uintptr(count))
	return byte(_r1) != 0, nil
}

// AgxpsApsCliqueInstructionTraceGetTimestampReferences signature unverified against the installed image; recorded from another build: otool -arch arm64 -tvV of GTShaderProfiler UUID 9806CB17-3254-3EBA-9AC0-1695C4816808 (Xcode 26.6), read by hand: 0x506100 null-checks x0 and x2 and reads x1 as a position; the copy reads x3 as the first index and x4 as the count (mov x20,x4; add x1,x3,x8).
func AgxpsApsCliqueInstructionTraceGetTimestampReferences(trace AGXPSCliqueInstructionTraceRef, position uint64, out unsafe.Pointer, first uint64, count uint64) (bool, error) {
	return tryAgxpsApsCliqueInstructionTraceGetTimestampReferences(trace, position, out, first, count)
}

var _agxpsApsCliqueInstructionTraceGetTimestampReferencesNumSymbol uintptr
var _agxpsApsCliqueInstructionTraceGetTimestampReferencesNumErr error

func tryAgxpsApsCliqueInstructionTraceGetTimestampReferencesNum(trace AGXPSCliqueInstructionTraceRef, position uint64) (uint64, error) {
	if _agxpsApsCliqueInstructionTraceGetTimestampReferencesNumSymbol == 0 {
		return 0, symbolCallError("agxps_aps_clique_instruction_trace_get_timestamp_references_num", "", _agxpsApsCliqueInstructionTraceGetTimestampReferencesNumErr)
	}
	_r1 := appleffi.Call2(_agxpsApsCliqueInstructionTraceGetTimestampReferencesNumSymbol, uintptr(trace), uintptr(position))
	return uint64(_r1), nil
}

// AgxpsApsCliqueInstructionTraceGetTimestampReferencesNum signature unverified against the installed image; recorded from another build: otool -arch arm64 -tvV of GTShaderProfiler UUID 9806CB17-3254-3EBA-9AC0-1695C4816808 (Xcode 26.6), read by hand: 0x506134 splits x1 into a low-byte index and x1>>8 (and x8,x1,#0xff; lsr x1,x1,#8) before a tail branch.
func AgxpsApsCliqueInstructionTraceGetTimestampReferencesNum(trace AGXPSCliqueInstructionTraceRef, position uint64) (uint64, error) {
	return tryAgxpsApsCliqueInstructionTraceGetTimestampReferencesNum(trace, position)
}

var _agxpsApsGPUIsSupportedSymbol uintptr
var _agxpsApsGPUIsSupportedErr error

func tryAgxpsApsGPUIsSupported(gen uint32, variant uint32, rev uint32) (bool, error) {
	if _agxpsApsGPUIsSupportedSymbol == 0 {
		return false, symbolCallError("agxps_aps_gpu_is_supported", "", _agxpsApsGPUIsSupportedErr)
	}
	_r1 := appleffi.Call3(_agxpsApsGPUIsSupportedSymbol, uintptr(gen), uintptr(variant), uintptr(rev))
	return byte(_r1) != 0, nil
}

// AgxpsApsGPUIsSupported signature unverified against the installed image; recorded from another build: otool -arch arm64 -tvV of GTShaderProfiler UUID 9806CB17-3254-3EBA-9AC0-1695C4816808 (Xcode 26.6), read by hand: 0x502e8c reads w0, w1 and w2 (mov w8,w0; orr x8,x8,x1,lsl #32; str w2) and returns cset w0,ne.
func AgxpsApsGPUIsSupported(gen uint32, variant uint32, rev uint32) (bool, error) {
	return tryAgxpsApsGPUIsSupported(gen, variant, rev)
}

var _agxpsApsParserCreateSymbol uintptr
var _agxpsApsParserCreateErr error

func tryAgxpsApsParserCreate(descriptor AGXPSDescriptorRef) (AGXPSParserHandle, error) {
	if _agxpsApsParserCreateSymbol == 0 {
		return *new(AGXPSParserHandle), symbolCallError("agxps_aps_parser_create", "", _agxpsApsParserCreateErr)
	}
	_r1 := appleffi.Call1(_agxpsApsParserCreateSymbol, uintptr(descriptor))
	return AGXPSParserHandle(_r1), nil
}

// AgxpsApsParserCreate signature evidence: none recorded; the argument count, order, and types are unverified and may all be wrong.
func AgxpsApsParserCreate(descriptor AGXPSDescriptorRef) (AGXPSParserHandle, error) {
	return tryAgxpsApsParserCreate(descriptor)
}

var _agxpsApsParserDestroySymbol uintptr
var _agxpsApsParserDestroyErr error

func tryAgxpsApsParserDestroy(parser AGXPSParserHandle) error {
	if _agxpsApsParserDestroySymbol == 0 {
		return symbolCallError("agxps_aps_parser_destroy", "", _agxpsApsParserDestroyErr)
	}
	appleffi.Call1(_agxpsApsParserDestroySymbol, uintptr(parser))
	return nil
}

// AgxpsApsParserDestroy signature evidence: none recorded; the argument count, order, and types are unverified and may all be wrong.
func AgxpsApsParserDestroy(parser AGXPSParserHandle) error {
	return tryAgxpsApsParserDestroy(parser)
}

var _agxpsApsParserIsValidSymbol uintptr
var _agxpsApsParserIsValidErr error

func tryAgxpsApsParserIsValid(parser AGXPSParserHandle) (bool, error) {
	if _agxpsApsParserIsValidSymbol == 0 {
		return false, symbolCallError("agxps_aps_parser_is_valid", "", _agxpsApsParserIsValidErr)
	}
	_r1 := appleffi.Call1(_agxpsApsParserIsValidSymbol, uintptr(parser))
	return byte(_r1) != 0, nil
}

// AgxpsApsParserIsValid signature evidence: none recorded; the argument count, order, and types are unverified and may all be wrong.
func AgxpsApsParserIsValid(parser AGXPSParserHandle) (bool, error) {
	return tryAgxpsApsParserIsValid(parser)
}

var _agxpsApsParserParseSymbol uintptr
var _agxpsApsParserParseErr error

func tryAgxpsApsParserParse(parser AGXPSParserHandle, data unsafe.Pointer, size uint64, flags uint32, parseErrorOut *uint32) (AGXPSProfileData, error) {
	if _agxpsApsParserParseSymbol == 0 {
		return *new(AGXPSProfileData), symbolCallError("agxps_aps_parser_parse", "", _agxpsApsParserParseErr)
	}
	_r1 := appleffi.Call5(_agxpsApsParserParseSymbol, uintptr(parser), uintptr(data), uintptr(size), uintptr(flags), uintptr(unsafe.Pointer(parseErrorOut)))
	return AGXPSProfileData(_r1), nil
}

// AgxpsApsParserParse signature unverified against the installed image; recorded from another build: otool -arch arm64 -tvV GTShaderProfiler at 0x4ea634 (Xcode 26.4): tail call preserves x0..x4, null branch stores error through x4; gputrace decoded all 40 Counters_f_*.raw shards of parity-asymmetric-perfdata.gputrace with this shape.
func AgxpsApsParserParse(parser AGXPSParserHandle, data unsafe.Pointer, size uint64, flags uint32, parseErrorOut *uint32) (AGXPSProfileData, error) {
	return tryAgxpsApsParserParse(parser, data, size, flags, parseErrorOut)
}

var _agxpsApsProfileDataDestroySymbol uintptr
var _agxpsApsProfileDataDestroyErr error

func tryAgxpsApsProfileDataDestroy(profileData AGXPSProfileData) error {
	if _agxpsApsProfileDataDestroySymbol == 0 {
		return symbolCallError("agxps_aps_profile_data_destroy", "", _agxpsApsProfileDataDestroyErr)
	}
	appleffi.Call1(_agxpsApsProfileDataDestroySymbol, uintptr(profileData))
	return nil
}

// AgxpsApsProfileDataDestroy signature evidence: none recorded; the argument count, order, and types are unverified and may all be wrong.
func AgxpsApsProfileDataDestroy(profileData AGXPSProfileData) error {
	return tryAgxpsApsProfileDataDestroy(profileData)
}

var _agxpsApsProfileDataGetCounterGroupID func(profileData AGXPSProfileData, out *byte, first uint64, count uint64) bool
var _agxpsApsProfileDataGetCounterGroupIDErr error

func tryAgxpsApsProfileDataGetCounterGroupID(profileData AGXPSProfileData, out []byte, first uint64, count uint64) (bool, error) {
	if _agxpsApsProfileDataGetCounterGroupID == nil {
		return false, symbolCallError("agxps_aps_profile_data_get_counter_group_id", "", _agxpsApsProfileDataGetCounterGroupIDErr)
	}
	return _agxpsApsProfileDataGetCounterGroupID(profileData, unsafe.SliceData(out), first, count), nil
}

// AgxpsApsProfileDataGetCounterGroupID signature evidence: gputrace internal/agxps/counterprobe_manual_test.go, live capture.
func AgxpsApsProfileDataGetCounterGroupID(profileData AGXPSProfileData, out []byte, first uint64, count uint64) (bool, error) {
	return tryAgxpsApsProfileDataGetCounterGroupID(profileData, out, first, count)
}

var _agxpsApsProfileDataGetCounterGroupMetadataSymbol uintptr
var _agxpsApsProfileDataGetCounterGroupMetadataErr error

func tryAgxpsApsProfileDataGetCounterGroupMetadata(profileData AGXPSProfileData, out *uint64, first uint64, count uint64) (bool, error) {
	if _agxpsApsProfileDataGetCounterGroupMetadataSymbol == 0 {
		return false, symbolCallError("agxps_aps_profile_data_get_counter_group_metadata", "", _agxpsApsProfileDataGetCounterGroupMetadataErr)
	}
	_r1 := appleffi.Call4(_agxpsApsProfileDataGetCounterGroupMetadataSymbol, uintptr(profileData), uintptr(unsafe.Pointer(out)), uintptr(first), uintptr(count))
	return byte(_r1) != 0, nil
}

// AgxpsApsProfileDataGetCounterGroupMetadata signature evidence: gputrace internal/agxps/counterprobe_manual_test.go, live capture.
func AgxpsApsProfileDataGetCounterGroupMetadata(profileData AGXPSProfileData, out *uint64, first uint64, count uint64) (bool, error) {
	return tryAgxpsApsProfileDataGetCounterGroupMetadata(profileData, out, first, count)
}

var _agxpsApsProfileDataGetCounterNamesSymbol uintptr
var _agxpsApsProfileDataGetCounterNamesErr error

func tryAgxpsApsProfileDataGetCounterNames(profileData AGXPSProfileData, out *uint64, first uint64, count uint64) (bool, error) {
	if _agxpsApsProfileDataGetCounterNamesSymbol == 0 {
		return false, symbolCallError("agxps_aps_profile_data_get_counter_names", "", _agxpsApsProfileDataGetCounterNamesErr)
	}
	_r1 := appleffi.Call4(_agxpsApsProfileDataGetCounterNamesSymbol, uintptr(profileData), uintptr(unsafe.Pointer(out)), uintptr(first), uintptr(count))
	return byte(_r1) != 0, nil
}

// AgxpsApsProfileDataGetCounterNames signature evidence: gputrace internal/agxps/counterprobe_manual_test.go, live capture.
func AgxpsApsProfileDataGetCounterNames(profileData AGXPSProfileData, out *uint64, first uint64, count uint64) (bool, error) {
	return tryAgxpsApsProfileDataGetCounterNames(profileData, out, first, count)
}

var _agxpsApsProfileDataGetCounterNumSymbol uintptr
var _agxpsApsProfileDataGetCounterNumErr error

func tryAgxpsApsProfileDataGetCounterNum(profileData AGXPSProfileData) (uint64, error) {
	if _agxpsApsProfileDataGetCounterNumSymbol == 0 {
		return 0, symbolCallError("agxps_aps_profile_data_get_counter_num", "", _agxpsApsProfileDataGetCounterNumErr)
	}
	_r1 := appleffi.Call1(_agxpsApsProfileDataGetCounterNumSymbol, uintptr(profileData))
	return uint64(_r1), nil
}

// AgxpsApsProfileDataGetCounterNum signature unverified against the installed image; recorded from another build: otool -arch arm64 -tvV GTShaderProfiler at 0x4ed7b4 (Xcode 26.4): (end-begin)>>3 over the counter-ID vector at +0x371b8/+0x371c0.
func AgxpsApsProfileDataGetCounterNum(profileData AGXPSProfileData) (uint64, error) {
	return tryAgxpsApsProfileDataGetCounterNum(profileData)
}

var _agxpsApsProfileDataGetCounterValuesSymbol uintptr
var _agxpsApsProfileDataGetCounterValuesErr error

func tryAgxpsApsProfileDataGetCounterValues(profileData AGXPSProfileData, beginPointersOut *uint64, first uint64, count uint64) (bool, error) {
	if _agxpsApsProfileDataGetCounterValuesSymbol == 0 {
		return false, symbolCallError("agxps_aps_profile_data_get_counter_values", "", _agxpsApsProfileDataGetCounterValuesErr)
	}
	_r1 := appleffi.Call4(_agxpsApsProfileDataGetCounterValuesSymbol, uintptr(profileData), uintptr(unsafe.Pointer(beginPointersOut)), uintptr(first), uintptr(count))
	return byte(_r1) != 0, nil
}

// AgxpsApsProfileDataGetCounterValues signature unverified against the installed image; recorded from another build: otool -arch arm64 -tvV GTShaderProfiler at 0x4edce4 (Xcode 26.4): stores one begin() pointer per counter from the 24-byte record table at +0x30f48; get_counter_values_num stores (end-begin)>>3 from the same record.
func AgxpsApsProfileDataGetCounterValues(profileData AGXPSProfileData, beginPointersOut *uint64, first uint64, count uint64) (bool, error) {
	return tryAgxpsApsProfileDataGetCounterValues(profileData, beginPointersOut, first, count)
}

var _agxpsApsProfileDataGetCounterValuesNumSymbol uintptr
var _agxpsApsProfileDataGetCounterValuesNumErr error

func tryAgxpsApsProfileDataGetCounterValuesNum(profileData AGXPSProfileData, out *uint64, first uint64, count uint64) (bool, error) {
	if _agxpsApsProfileDataGetCounterValuesNumSymbol == 0 {
		return false, symbolCallError("agxps_aps_profile_data_get_counter_values_num", "", _agxpsApsProfileDataGetCounterValuesNumErr)
	}
	_r1 := appleffi.Call4(_agxpsApsProfileDataGetCounterValuesNumSymbol, uintptr(profileData), uintptr(unsafe.Pointer(out)), uintptr(first), uintptr(count))
	return byte(_r1) != 0, nil
}

// AgxpsApsProfileDataGetCounterValuesNum signature evidence: gputrace internal/agxps/counterprobe_manual_test.go, live capture.
func AgxpsApsProfileDataGetCounterValuesNum(profileData AGXPSProfileData, out *uint64, first uint64, count uint64) (bool, error) {
	return tryAgxpsApsProfileDataGetCounterValuesNum(profileData, out, first, count)
}

var _agxpsApsProfileDataGetEslCliqueCliqueID func(profileData AGXPSProfileData, out *byte, first uint64, count uint64) bool
var _agxpsApsProfileDataGetEslCliqueCliqueIDErr error

func tryAgxpsApsProfileDataGetEslCliqueCliqueID(profileData AGXPSProfileData, out []byte, first uint64, count uint64) (bool, error) {
	if _agxpsApsProfileDataGetEslCliqueCliqueID == nil {
		return false, symbolCallError("agxps_aps_profile_data_get_esl_clique_clique_id", "", _agxpsApsProfileDataGetEslCliqueCliqueIDErr)
	}
	return _agxpsApsProfileDataGetEslCliqueCliqueID(profileData, unsafe.SliceData(out), first, count), nil
}

// AgxpsApsProfileDataGetEslCliqueCliqueID signature unverified against the installed image; recorded from another build: IPSW disassembly, GTShaderProfiler arm64 UUID 4115D609-CBAF-3394-8F8E-564F03F8588E: 0x4ecba0 ldr x10, 0x4ecba4 strb w10,[x1],#1 -- 1-byte store.
func AgxpsApsProfileDataGetEslCliqueCliqueID(profileData AGXPSProfileData, out []byte, first uint64, count uint64) (bool, error) {
	return tryAgxpsApsProfileDataGetEslCliqueCliqueID(profileData, out, first, count)
}

var _agxpsApsProfileDataGetEslCliqueEndSymbol uintptr
var _agxpsApsProfileDataGetEslCliqueEndErr error

func tryAgxpsApsProfileDataGetEslCliqueEnd(profileData AGXPSProfileData, out *uint64, first uint64, count uint64) (bool, error) {
	if _agxpsApsProfileDataGetEslCliqueEndSymbol == 0 {
		return false, symbolCallError("agxps_aps_profile_data_get_esl_clique_end", "", _agxpsApsProfileDataGetEslCliqueEndErr)
	}
	_r1 := appleffi.Call4(_agxpsApsProfileDataGetEslCliqueEndSymbol, uintptr(profileData), uintptr(unsafe.Pointer(out)), uintptr(first), uintptr(count))
	return byte(_r1) != 0, nil
}

// AgxpsApsProfileDataGetEslCliqueEnd signature evidence: gputrace internal/agxps/rawprobe_manual_test.go, live capture; bulk range shape confirmed.
func AgxpsApsProfileDataGetEslCliqueEnd(profileData AGXPSProfileData, out *uint64, first uint64, count uint64) (bool, error) {
	return tryAgxpsApsProfileDataGetEslCliqueEnd(profileData, out, first, count)
}

var _agxpsApsProfileDataGetEslCliqueEslIDSymbol uintptr
var _agxpsApsProfileDataGetEslCliqueEslIDErr error

func tryAgxpsApsProfileDataGetEslCliqueEslID(profileData AGXPSProfileData, out *uint64, first uint64, count uint64) (bool, error) {
	if _agxpsApsProfileDataGetEslCliqueEslIDSymbol == 0 {
		return false, symbolCallError("agxps_aps_profile_data_get_esl_clique_esl_id", "", _agxpsApsProfileDataGetEslCliqueEslIDErr)
	}
	_r1 := appleffi.Call4(_agxpsApsProfileDataGetEslCliqueEslIDSymbol, uintptr(profileData), uintptr(unsafe.Pointer(out)), uintptr(first), uintptr(count))
	return byte(_r1) != 0, nil
}

// AgxpsApsProfileDataGetEslCliqueEslID signature unverified against the installed image; recorded from another build: IPSW disassembly, GTShaderProfiler arm64 UUID 4115D609-CBAF-3394-8F8E-564F03F8588E: 0x4ec9bc ldr x12, 0x4ec9c8 str x12,[x1],#8.
func AgxpsApsProfileDataGetEslCliqueEslID(profileData AGXPSProfileData, out *uint64, first uint64, count uint64) (bool, error) {
	return tryAgxpsApsProfileDataGetEslCliqueEslID(profileData, out, first, count)
}

var _agxpsApsProfileDataGetEslCliqueInstructionTraceSymbol uintptr
var _agxpsApsProfileDataGetEslCliqueInstructionTraceErr error

func tryAgxpsApsProfileDataGetEslCliqueInstructionTrace(profileData AGXPSProfileData, out *uint64, first uint64, count uint64) (bool, error) {
	if _agxpsApsProfileDataGetEslCliqueInstructionTraceSymbol == 0 {
		return false, symbolCallError("agxps_aps_profile_data_get_esl_clique_instruction_trace", "", _agxpsApsProfileDataGetEslCliqueInstructionTraceErr)
	}
	_r1 := appleffi.Call4(_agxpsApsProfileDataGetEslCliqueInstructionTraceSymbol, uintptr(profileData), uintptr(unsafe.Pointer(out)), uintptr(first), uintptr(count))
	return byte(_r1) != 0, nil
}

// AgxpsApsProfileDataGetEslCliqueInstructionTrace signature evidence: gputrace internal/agxps/rawprobe_manual_test.go, live capture; bulk range shape confirmed.
func AgxpsApsProfileDataGetEslCliqueInstructionTrace(profileData AGXPSProfileData, out *uint64, first uint64, count uint64) (bool, error) {
	return tryAgxpsApsProfileDataGetEslCliqueInstructionTrace(profileData, out, first, count)
}

var _agxpsApsProfileDataGetEslCliqueKickIDSymbol uintptr
var _agxpsApsProfileDataGetEslCliqueKickIDErr error

func tryAgxpsApsProfileDataGetEslCliqueKickID(profileData AGXPSProfileData, out *uint32, first uint64, count uint64) (bool, error) {
	if _agxpsApsProfileDataGetEslCliqueKickIDSymbol == 0 {
		return false, symbolCallError("agxps_aps_profile_data_get_esl_clique_kick_id", "", _agxpsApsProfileDataGetEslCliqueKickIDErr)
	}
	_r1 := appleffi.Call4(_agxpsApsProfileDataGetEslCliqueKickIDSymbol, uintptr(profileData), uintptr(unsafe.Pointer(out)), uintptr(first), uintptr(count))
	return byte(_r1) != 0, nil
}

// AgxpsApsProfileDataGetEslCliqueKickID signature unverified against the installed image; recorded from another build: IPSW disassembly, GTShaderProfiler arm64 UUID 4115D609-CBAF-3394-8F8E-564F03F8588E: 0x4eca74 ldr w12, 0x4eca80 str w12,[x1],#4 -- 4-byte store.
func AgxpsApsProfileDataGetEslCliqueKickID(profileData AGXPSProfileData, out *uint32, first uint64, count uint64) (bool, error) {
	return tryAgxpsApsProfileDataGetEslCliqueKickID(profileData, out, first, count)
}

var _agxpsApsProfileDataGetEslCliqueMissingEnd func(profileData AGXPSProfileData, out *byte, first uint64, count uint64) bool
var _agxpsApsProfileDataGetEslCliqueMissingEndErr error

func tryAgxpsApsProfileDataGetEslCliqueMissingEnd(profileData AGXPSProfileData, out []byte, first uint64, count uint64) (bool, error) {
	if _agxpsApsProfileDataGetEslCliqueMissingEnd == nil {
		return false, symbolCallError("agxps_aps_profile_data_get_esl_clique_missing_end", "", _agxpsApsProfileDataGetEslCliqueMissingEndErr)
	}
	return _agxpsApsProfileDataGetEslCliqueMissingEnd(profileData, unsafe.SliceData(out), first, count), nil
}

// AgxpsApsProfileDataGetEslCliqueMissingEnd signature unverified against the installed image; recorded from another build: IPSW disassembly, GTShaderProfiler arm64 UUID 4115D609-CBAF-3394-8F8E-564F03F8588E: 0x4ecb24 computes bit, 0x4ecb30 strb w12,[x1],#1.
func AgxpsApsProfileDataGetEslCliqueMissingEnd(profileData AGXPSProfileData, out []byte, first uint64, count uint64) (bool, error) {
	return tryAgxpsApsProfileDataGetEslCliqueMissingEnd(profileData, out, first, count)
}

var _agxpsApsProfileDataGetEslCliqueStartSymbol uintptr
var _agxpsApsProfileDataGetEslCliqueStartErr error

func tryAgxpsApsProfileDataGetEslCliqueStart(profileData AGXPSProfileData, out *uint64, first uint64, count uint64) (bool, error) {
	if _agxpsApsProfileDataGetEslCliqueStartSymbol == 0 {
		return false, symbolCallError("agxps_aps_profile_data_get_esl_clique_start", "", _agxpsApsProfileDataGetEslCliqueStartErr)
	}
	_r1 := appleffi.Call4(_agxpsApsProfileDataGetEslCliqueStartSymbol, uintptr(profileData), uintptr(unsafe.Pointer(out)), uintptr(first), uintptr(count))
	return byte(_r1) != 0, nil
}

// AgxpsApsProfileDataGetEslCliqueStart signature evidence: gputrace internal/agxps/rawprobe_manual_test.go, live capture; bulk range shape confirmed.
func AgxpsApsProfileDataGetEslCliqueStart(profileData AGXPSProfileData, out *uint64, first uint64, count uint64) (bool, error) {
	return tryAgxpsApsProfileDataGetEslCliqueStart(profileData, out, first, count)
}

var _agxpsApsProfileDataGetEslCliquesNumSymbol uintptr
var _agxpsApsProfileDataGetEslCliquesNumErr error

func tryAgxpsApsProfileDataGetEslCliquesNum(profileData AGXPSProfileData) (uint64, error) {
	if _agxpsApsProfileDataGetEslCliquesNumSymbol == 0 {
		return 0, symbolCallError("agxps_aps_profile_data_get_esl_cliques_num", "", _agxpsApsProfileDataGetEslCliquesNumErr)
	}
	_r1 := appleffi.Call1(_agxpsApsProfileDataGetEslCliquesNumSymbol, uintptr(profileData))
	return uint64(_r1), nil
}

// AgxpsApsProfileDataGetEslCliquesNum signature evidence: none recorded; the argument count, order, and types are unverified and may all be wrong.
func AgxpsApsProfileDataGetEslCliquesNum(profileData AGXPSProfileData) (uint64, error) {
	return tryAgxpsApsProfileDataGetEslCliquesNum(profileData)
}

var _agxpsApsProfileDataGetKickEndSymbol uintptr
var _agxpsApsProfileDataGetKickEndErr error

func tryAgxpsApsProfileDataGetKickEnd(profileData AGXPSProfileData, out *uint64, first uint64, count uint64) (bool, error) {
	if _agxpsApsProfileDataGetKickEndSymbol == 0 {
		return false, symbolCallError("agxps_aps_profile_data_get_kick_end", "", _agxpsApsProfileDataGetKickEndErr)
	}
	_r1 := appleffi.Call4(_agxpsApsProfileDataGetKickEndSymbol, uintptr(profileData), uintptr(unsafe.Pointer(out)), uintptr(first), uintptr(count))
	return byte(_r1) != 0, nil
}

// AgxpsApsProfileDataGetKickEnd signature evidence: gputrace internal/agxps/rawprobe_manual_test.go, live capture; bulk range shape confirmed.
func AgxpsApsProfileDataGetKickEnd(profileData AGXPSProfileData, out *uint64, first uint64, count uint64) (bool, error) {
	return tryAgxpsApsProfileDataGetKickEnd(profileData, out, first, count)
}

var _agxpsApsProfileDataGetKickIDSymbol uintptr
var _agxpsApsProfileDataGetKickIDErr error

func tryAgxpsApsProfileDataGetKickID(profileData AGXPSProfileData, out *uint32, first uint64, count uint64) (bool, error) {
	if _agxpsApsProfileDataGetKickIDSymbol == 0 {
		return false, symbolCallError("agxps_aps_profile_data_get_kick_id", "", _agxpsApsProfileDataGetKickIDErr)
	}
	_r1 := appleffi.Call4(_agxpsApsProfileDataGetKickIDSymbol, uintptr(profileData), uintptr(unsafe.Pointer(out)), uintptr(first), uintptr(count))
	return byte(_r1) != 0, nil
}

// AgxpsApsProfileDataGetKickID signature evidence: gputrace poisoned-buffer probe on Counters_f_0.raw: nk=3792, first unwritten index 1896 = nk/2, so 4 bytes/element; gputrace docs/research/agxps-signatures.yaml bytes:4 verified:runtime.
func AgxpsApsProfileDataGetKickID(profileData AGXPSProfileData, out *uint32, first uint64, count uint64) (bool, error) {
	return tryAgxpsApsProfileDataGetKickID(profileData, out, first, count)
}

var _agxpsApsProfileDataGetKickKickSlotSymbol uintptr
var _agxpsApsProfileDataGetKickKickSlotErr error

func tryAgxpsApsProfileDataGetKickKickSlot(profileData AGXPSProfileData, out *uint16, first uint64, count uint64) (bool, error) {
	if _agxpsApsProfileDataGetKickKickSlotSymbol == 0 {
		return false, symbolCallError("agxps_aps_profile_data_get_kick_kick_slot", "", _agxpsApsProfileDataGetKickKickSlotErr)
	}
	_r1 := appleffi.Call4(_agxpsApsProfileDataGetKickKickSlotSymbol, uintptr(profileData), uintptr(unsafe.Pointer(out)), uintptr(first), uintptr(count))
	return byte(_r1) != 0, nil
}

// AgxpsApsProfileDataGetKickKickSlot signature evidence: gputrace internal/agxps/counterprobe_manual_test.go, live capture.
func AgxpsApsProfileDataGetKickKickSlot(profileData AGXPSProfileData, out *uint16, first uint64, count uint64) (bool, error) {
	return tryAgxpsApsProfileDataGetKickKickSlot(profileData, out, first, count)
}

var _agxpsApsProfileDataGetKickSoftwareIDSymbol uintptr
var _agxpsApsProfileDataGetKickSoftwareIDErr error

func tryAgxpsApsProfileDataGetKickSoftwareID(profileData AGXPSProfileData, out *uint64, first uint64, count uint64) (bool, error) {
	if _agxpsApsProfileDataGetKickSoftwareIDSymbol == 0 {
		return false, symbolCallError("agxps_aps_profile_data_get_kick_software_id", "", _agxpsApsProfileDataGetKickSoftwareIDErr)
	}
	_r1 := appleffi.Call4(_agxpsApsProfileDataGetKickSoftwareIDSymbol, uintptr(profileData), uintptr(unsafe.Pointer(out)), uintptr(first), uintptr(count))
	return byte(_r1) != 0, nil
}

// AgxpsApsProfileDataGetKickSoftwareID signature evidence: gputrace internal/agxps/counterprobe_manual_test.go, live capture.
func AgxpsApsProfileDataGetKickSoftwareID(profileData AGXPSProfileData, out *uint64, first uint64, count uint64) (bool, error) {
	return tryAgxpsApsProfileDataGetKickSoftwareID(profileData, out, first, count)
}

var _agxpsApsProfileDataGetKickStartSymbol uintptr
var _agxpsApsProfileDataGetKickStartErr error

func tryAgxpsApsProfileDataGetKickStart(profileData AGXPSProfileData, out *uint64, first uint64, count uint64) (bool, error) {
	if _agxpsApsProfileDataGetKickStartSymbol == 0 {
		return false, symbolCallError("agxps_aps_profile_data_get_kick_start", "", _agxpsApsProfileDataGetKickStartErr)
	}
	_r1 := appleffi.Call4(_agxpsApsProfileDataGetKickStartSymbol, uintptr(profileData), uintptr(unsafe.Pointer(out)), uintptr(first), uintptr(count))
	return byte(_r1) != 0, nil
}

// AgxpsApsProfileDataGetKickStart signature evidence: gputrace internal/agxps/rawprobe_manual_test.go, live capture; bulk range shape confirmed.
func AgxpsApsProfileDataGetKickStart(profileData AGXPSProfileData, out *uint64, first uint64, count uint64) (bool, error) {
	return tryAgxpsApsProfileDataGetKickStart(profileData, out, first, count)
}

var _agxpsApsProfileDataGetKicksNumSymbol uintptr
var _agxpsApsProfileDataGetKicksNumErr error

func tryAgxpsApsProfileDataGetKicksNum(profileData AGXPSProfileData) (uint64, error) {
	if _agxpsApsProfileDataGetKicksNumSymbol == 0 {
		return 0, symbolCallError("agxps_aps_profile_data_get_kicks_num", "", _agxpsApsProfileDataGetKicksNumErr)
	}
	_r1 := appleffi.Call1(_agxpsApsProfileDataGetKicksNumSymbol, uintptr(profileData))
	return uint64(_r1), nil
}

// AgxpsApsProfileDataGetKicksNum signature evidence: none recorded; the argument count, order, and types are unverified and may all be wrong.
func AgxpsApsProfileDataGetKicksNum(profileData AGXPSProfileData) (uint64, error) {
	return tryAgxpsApsProfileDataGetKicksNum(profileData)
}

var _agxpsApsProfileDataGetSystemTimestampsSymbol uintptr
var _agxpsApsProfileDataGetSystemTimestampsErr error

func tryAgxpsApsProfileDataGetSystemTimestamps(profileData AGXPSProfileData, out *uint64, first uint64, count uint64) (bool, error) {
	if _agxpsApsProfileDataGetSystemTimestampsSymbol == 0 {
		return false, symbolCallError("agxps_aps_profile_data_get_system_timestamps", "", _agxpsApsProfileDataGetSystemTimestampsErr)
	}
	_r1 := appleffi.Call4(_agxpsApsProfileDataGetSystemTimestampsSymbol, uintptr(profileData), uintptr(unsafe.Pointer(out)), uintptr(first), uintptr(count))
	return byte(_r1) != 0, nil
}

// AgxpsApsProfileDataGetSystemTimestamps signature evidence: gputrace internal/agxps/counterprobe_manual_test.go, live capture.
func AgxpsApsProfileDataGetSystemTimestamps(profileData AGXPSProfileData, out *uint64, first uint64, count uint64) (bool, error) {
	return tryAgxpsApsProfileDataGetSystemTimestamps(profileData, out, first, count)
}

var _agxpsApsProfileDataGetWorkCliqueEndSymbol uintptr
var _agxpsApsProfileDataGetWorkCliqueEndErr error

func tryAgxpsApsProfileDataGetWorkCliqueEnd(profileData AGXPSProfileData, out *uint64, first uint64, count uint64) (bool, error) {
	if _agxpsApsProfileDataGetWorkCliqueEndSymbol == 0 {
		return false, symbolCallError("agxps_aps_profile_data_get_work_clique_end", "", _agxpsApsProfileDataGetWorkCliqueEndErr)
	}
	_r1 := appleffi.Call4(_agxpsApsProfileDataGetWorkCliqueEndSymbol, uintptr(profileData), uintptr(unsafe.Pointer(out)), uintptr(first), uintptr(count))
	return byte(_r1) != 0, nil
}

// AgxpsApsProfileDataGetWorkCliqueEnd signature unverified against the installed image; recorded from another build: IPSW disassembly, GTShaderProfiler arm64 UUID 4115D609-CBAF-3394-8F8E-564F03F8588E: 0x4ec204 ldr x12, 0x4ec210 str x12,[x1],#8.
func AgxpsApsProfileDataGetWorkCliqueEnd(profileData AGXPSProfileData, out *uint64, first uint64, count uint64) (bool, error) {
	return tryAgxpsApsProfileDataGetWorkCliqueEnd(profileData, out, first, count)
}

var _agxpsApsProfileDataGetWorkCliqueInstructionTraceSymbol uintptr
var _agxpsApsProfileDataGetWorkCliqueInstructionTraceErr error

func tryAgxpsApsProfileDataGetWorkCliqueInstructionTrace(profileData AGXPSProfileData, out *uint64, first uint64, count uint64) (bool, error) {
	if _agxpsApsProfileDataGetWorkCliqueInstructionTraceSymbol == 0 {
		return false, symbolCallError("agxps_aps_profile_data_get_work_clique_instruction_trace", "", _agxpsApsProfileDataGetWorkCliqueInstructionTraceErr)
	}
	_r1 := appleffi.Call4(_agxpsApsProfileDataGetWorkCliqueInstructionTraceSymbol, uintptr(profileData), uintptr(unsafe.Pointer(out)), uintptr(first), uintptr(count))
	return byte(_r1) != 0, nil
}

// AgxpsApsProfileDataGetWorkCliqueInstructionTrace signature unverified against the installed image; recorded from another build: IPSW disassembly, GTShaderProfiler arm64 UUID 4115D609-CBAF-3394-8F8E-564F03F8588E: 0x4ec6d0 ldr x10, 0x4ec6d4 str x10,[x1],#8.
func AgxpsApsProfileDataGetWorkCliqueInstructionTrace(profileData AGXPSProfileData, out *uint64, first uint64, count uint64) (bool, error) {
	return tryAgxpsApsProfileDataGetWorkCliqueInstructionTrace(profileData, out, first, count)
}

var _agxpsApsProfileDataGetWorkCliqueStartSymbol uintptr
var _agxpsApsProfileDataGetWorkCliqueStartErr error

func tryAgxpsApsProfileDataGetWorkCliqueStart(profileData AGXPSProfileData, out *uint64, first uint64, count uint64) (bool, error) {
	if _agxpsApsProfileDataGetWorkCliqueStartSymbol == 0 {
		return false, symbolCallError("agxps_aps_profile_data_get_work_clique_start", "", _agxpsApsProfileDataGetWorkCliqueStartErr)
	}
	_r1 := appleffi.Call4(_agxpsApsProfileDataGetWorkCliqueStartSymbol, uintptr(profileData), uintptr(unsafe.Pointer(out)), uintptr(first), uintptr(count))
	return byte(_r1) != 0, nil
}

// AgxpsApsProfileDataGetWorkCliqueStart signature unverified against the installed image; recorded from another build: IPSW disassembly, GTShaderProfiler arm64 UUID 4115D609-CBAF-3394-8F8E-564F03F8588E: 0x4ec14c ldr x12, 0x4ec158 str x12,[x1],#8.
func AgxpsApsProfileDataGetWorkCliqueStart(profileData AGXPSProfileData, out *uint64, first uint64, count uint64) (bool, error) {
	return tryAgxpsApsProfileDataGetWorkCliqueStart(profileData, out, first, count)
}

var _agxpsApsProfileDataGetWorkCliquesNumSymbol uintptr
var _agxpsApsProfileDataGetWorkCliquesNumErr error

func tryAgxpsApsProfileDataGetWorkCliquesNum(profileData AGXPSProfileData) (uint64, error) {
	if _agxpsApsProfileDataGetWorkCliquesNumSymbol == 0 {
		return 0, symbolCallError("agxps_aps_profile_data_get_work_cliques_num", "", _agxpsApsProfileDataGetWorkCliquesNumErr)
	}
	_r1 := appleffi.Call1(_agxpsApsProfileDataGetWorkCliquesNumSymbol, uintptr(profileData))
	return uint64(_r1), nil
}

// AgxpsApsProfileDataGetWorkCliquesNum signature evidence: none recorded; the argument count, order, and types are unverified and may all be wrong.
func AgxpsApsProfileDataGetWorkCliquesNum(profileData AGXPSProfileData) (uint64, error) {
	return tryAgxpsApsProfileDataGetWorkCliquesNum(profileData)
}

var _agxpsApsProfileDataIsValidSymbol uintptr
var _agxpsApsProfileDataIsValidErr error

func tryAgxpsApsProfileDataIsValid(profileData AGXPSProfileData) (bool, error) {
	if _agxpsApsProfileDataIsValidSymbol == 0 {
		return false, symbolCallError("agxps_aps_profile_data_is_valid", "", _agxpsApsProfileDataIsValidErr)
	}
	_r1 := appleffi.Call1(_agxpsApsProfileDataIsValidSymbol, uintptr(profileData))
	return byte(_r1) != 0, nil
}

// AgxpsApsProfileDataIsValid signature evidence: none recorded; the argument count, order, and types are unverified and may all be wrong.
func AgxpsApsProfileDataIsValid(profileData AGXPSProfileData) (bool, error) {
	return tryAgxpsApsProfileDataIsValid(profileData)
}

var _agxpsApsSystemTimestampToNanosecondsSymbol uintptr
var _agxpsApsSystemTimestampToNanosecondsErr error

func tryAgxpsApsSystemTimestampToNanoseconds(timestamp uint64) (float64, error) {
	if _agxpsApsSystemTimestampToNanosecondsSymbol == 0 {
		return 0.0, symbolCallError("agxps_aps_system_timestamp_to_nanoseconds", "", _agxpsApsSystemTimestampToNanosecondsErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(timestamp)
	_, _rf1 := appleffi.CallFloat(_agxpsApsSystemTimestampToNanosecondsSymbol, 1, &_args, 0)
	return math.Float64frombits(uint64(_rf1)), nil
}

// AgxpsApsSystemTimestampToNanoseconds signature evidence: IPSW disassembly 0x4ee29c, floating-point return; gputrace internal/agxps/counterprobe_manual_test.go, live capture.
func AgxpsApsSystemTimestampToNanoseconds(timestamp uint64) (float64, error) {
	return tryAgxpsApsSystemTimestampToNanoseconds(timestamp)
}

var _agxpsApsTimingAnalyzerGetNumCommandsSymbol uintptr
var _agxpsApsTimingAnalyzerGetNumCommandsErr error

func tryAgxpsApsTimingAnalyzerGetNumCommands(analyzer uintptr, kind uint32) (uint64, error) {
	if _agxpsApsTimingAnalyzerGetNumCommandsSymbol == 0 {
		return 0, symbolCallError("agxps_aps_timing_analyzer_get_num_commands", "", _agxpsApsTimingAnalyzerGetNumCommandsErr)
	}
	_r1 := appleffi.Call2(_agxpsApsTimingAnalyzerGetNumCommandsSymbol, analyzer, uintptr(kind))
	return uint64(_r1), nil
}

// AgxpsApsTimingAnalyzerGetNumCommands signature unverified against the installed image; recorded from another build: otool -arch arm64 -tvV of GTShaderProfiler UUID 9806CB17-3254-3EBA-9AC0-1695C4816808 (Xcode 26.6), read by hand: 0x4f6268 reads w1 (sub w9,w1,#1; cmp w1,#1) and returns a 64-bit product in x0.
func AgxpsApsTimingAnalyzerGetNumCommands(analyzer uintptr, kind uint32) (uint64, error) {
	return tryAgxpsApsTimingAnalyzerGetNumCommands(analyzer, kind)
}

var _agxpsApsTimingAnalyzerGetNumWorkCliquesSymbol uintptr
var _agxpsApsTimingAnalyzerGetNumWorkCliquesErr error

func tryAgxpsApsTimingAnalyzerGetNumWorkCliques(analyzer uintptr, kind uint32, out unsafe.Pointer, first uint64, count uint64) (bool, error) {
	if _agxpsApsTimingAnalyzerGetNumWorkCliquesSymbol == 0 {
		return false, symbolCallError("agxps_aps_timing_analyzer_get_num_work_cliques", "", _agxpsApsTimingAnalyzerGetNumWorkCliquesErr)
	}
	_r1 := appleffi.Call5(_agxpsApsTimingAnalyzerGetNumWorkCliquesSymbol, analyzer, uintptr(kind), uintptr(out), uintptr(first), uintptr(count))
	return byte(_r1) != 0, nil
}

// AgxpsApsTimingAnalyzerGetNumWorkCliques signature unverified against the installed image; recorded from another build: otool -arch arm64 -tvV of GTShaderProfiler UUID 9806CB17-3254-3EBA-9AC0-1695C4816808 (Xcode 26.6), read by hand: 0x4f6724 reads w1, null-checks x2, copies field +0x48 of each record from index x3 for x4 records with a 64-bit store (str x10,[x2],#8), and returns and w0,w8,#1.
func AgxpsApsTimingAnalyzerGetNumWorkCliques(analyzer uintptr, kind uint32, out unsafe.Pointer, first uint64, count uint64) (bool, error) {
	return tryAgxpsApsTimingAnalyzerGetNumWorkCliques(analyzer, kind, out, first, count)
}

var _agxpsApsTimingAnalyzerGetWorkCliquesAverageDurationSymbol uintptr
var _agxpsApsTimingAnalyzerGetWorkCliquesAverageDurationErr error

func tryAgxpsApsTimingAnalyzerGetWorkCliquesAverageDuration(analyzer uintptr, kind uint32, out unsafe.Pointer, first uint64, count uint64) (bool, error) {
	if _agxpsApsTimingAnalyzerGetWorkCliquesAverageDurationSymbol == 0 {
		return false, symbolCallError("agxps_aps_timing_analyzer_get_work_cliques_average_duration", "", _agxpsApsTimingAnalyzerGetWorkCliquesAverageDurationErr)
	}
	_r1 := appleffi.Call5(_agxpsApsTimingAnalyzerGetWorkCliquesAverageDurationSymbol, analyzer, uintptr(kind), uintptr(out), uintptr(first), uintptr(count))
	return byte(_r1) != 0, nil
}

// AgxpsApsTimingAnalyzerGetWorkCliquesAverageDuration signature unverified against the installed image; recorded from another build: otool -arch arm64 -tvV of GTShaderProfiler UUID 9806CB17-3254-3EBA-9AC0-1695C4816808 (Xcode 26.6), read by hand: 0x4f6524 reads w1, null-checks x2, copies field +0x28 of each record from index x3 for x4 records with a 64-bit store (str x10,[x2],#8), and returns and w0,w8,#1.
func AgxpsApsTimingAnalyzerGetWorkCliquesAverageDuration(analyzer uintptr, kind uint32, out unsafe.Pointer, first uint64, count uint64) (bool, error) {
	return tryAgxpsApsTimingAnalyzerGetWorkCliquesAverageDuration(analyzer, kind, out, first, count)
}

var _agxpsApsTimingAnalyzerGetWorkCliquesMaxDurationSymbol uintptr
var _agxpsApsTimingAnalyzerGetWorkCliquesMaxDurationErr error

func tryAgxpsApsTimingAnalyzerGetWorkCliquesMaxDuration(analyzer uintptr, kind uint32, out unsafe.Pointer, first uint64, count uint64) (bool, error) {
	if _agxpsApsTimingAnalyzerGetWorkCliquesMaxDurationSymbol == 0 {
		return false, symbolCallError("agxps_aps_timing_analyzer_get_work_cliques_max_duration", "", _agxpsApsTimingAnalyzerGetWorkCliquesMaxDurationErr)
	}
	_r1 := appleffi.Call5(_agxpsApsTimingAnalyzerGetWorkCliquesMaxDurationSymbol, analyzer, uintptr(kind), uintptr(out), uintptr(first), uintptr(count))
	return byte(_r1) != 0, nil
}

// AgxpsApsTimingAnalyzerGetWorkCliquesMaxDuration signature unverified against the installed image; recorded from another build: otool -arch arm64 -tvV of GTShaderProfiler UUID 9806CB17-3254-3EBA-9AC0-1695C4816808 (Xcode 26.6), read by hand: 0x4f6624 reads w1, null-checks x2, copies field +0x40 of each record from index x3 for x4 records with a 64-bit store (str x10,[x2],#8), and returns and w0,w8,#1.
func AgxpsApsTimingAnalyzerGetWorkCliquesMaxDuration(analyzer uintptr, kind uint32, out unsafe.Pointer, first uint64, count uint64) (bool, error) {
	return tryAgxpsApsTimingAnalyzerGetWorkCliquesMaxDuration(analyzer, kind, out, first, count)
}

var _agxpsApsTimingAnalyzerGetWorkCliquesMinDurationSymbol uintptr
var _agxpsApsTimingAnalyzerGetWorkCliquesMinDurationErr error

func tryAgxpsApsTimingAnalyzerGetWorkCliquesMinDuration(analyzer uintptr, kind uint32, out unsafe.Pointer, first uint64, count uint64) (bool, error) {
	if _agxpsApsTimingAnalyzerGetWorkCliquesMinDurationSymbol == 0 {
		return false, symbolCallError("agxps_aps_timing_analyzer_get_work_cliques_min_duration", "", _agxpsApsTimingAnalyzerGetWorkCliquesMinDurationErr)
	}
	_r1 := appleffi.Call5(_agxpsApsTimingAnalyzerGetWorkCliquesMinDurationSymbol, analyzer, uintptr(kind), uintptr(out), uintptr(first), uintptr(count))
	return byte(_r1) != 0, nil
}

// AgxpsApsTimingAnalyzerGetWorkCliquesMinDuration signature unverified against the installed image; recorded from another build: otool -arch arm64 -tvV of GTShaderProfiler UUID 9806CB17-3254-3EBA-9AC0-1695C4816808 (Xcode 26.6), read by hand: 0x4f65a4 reads w1, null-checks x2, copies field +0x38 of each record from index x3 for x4 records with a 64-bit store (str x10,[x2],#8), and returns and w0,w8,#1.
func AgxpsApsTimingAnalyzerGetWorkCliquesMinDuration(analyzer uintptr, kind uint32, out unsafe.Pointer, first uint64, count uint64) (bool, error) {
	return tryAgxpsApsTimingAnalyzerGetWorkCliquesMinDuration(analyzer, kind, out, first, count)
}

var _agxpsCounterComputeDerivedCounters func(gpu AGXPSGPU, desc unsafe.Pointer, rawInput unsafe.Pointer, rawCount uint32, constants unsafe.Pointer, constCount uint32, output *float64, outCount uint32) int32
var _agxpsCounterComputeDerivedCountersErr error

func tryAgxpsCounterComputeDerivedCounters(gpu AGXPSGPU, desc unsafe.Pointer, rawInput unsafe.Pointer, rawCount uint32, constants unsafe.Pointer, constCount uint32, output []float64, outCount uint32) (int32, error) {
	if _agxpsCounterComputeDerivedCounters == nil {
		return 0, symbolCallError("agxps_counter_compute_derived_counters", "", _agxpsCounterComputeDerivedCountersErr)
	}
	return _agxpsCounterComputeDerivedCounters(gpu, desc, rawInput, rawCount, constants, constCount, unsafe.SliceData(output), outCount), nil
}

// AgxpsCounterComputeDerivedCounters signature evidence: GTShaderProfiler.framework symbol @ 0x558f6c; evaluates 174 derived limiters from raw counters and constants.
func AgxpsCounterComputeDerivedCounters(gpu AGXPSGPU, desc unsafe.Pointer, rawInput unsafe.Pointer, rawCount uint32, constants unsafe.Pointer, constCount uint32, output []float64, outCount uint32) (int32, error) {
	return tryAgxpsCounterComputeDerivedCounters(gpu, desc, rawInput, rawCount, constants, constCount, output, outCount)
}

var _agxpsCounterObfuscatedName func(name string) *byte
var _agxpsCounterObfuscatedNameErr error

func tryAgxpsCounterObfuscatedName(name string) (*byte, error) {
	if _agxpsCounterObfuscatedName == nil {
		return nil, symbolCallError("agxps_counter_obfuscated_name", "", _agxpsCounterObfuscatedNameErr)
	}
	return _agxpsCounterObfuscatedName(name), nil
}

// AgxpsCounterObfuscatedName signature unverified against the installed image; recorded from another build: otool -arch arm64 -tvV GTShaderProfiler (Xcode 26.4): 0x4adcd8 null-checks x0 and hands it straight to the std::string(const char *) constructor, so the argument is a name string and not a counter ident.
func AgxpsCounterObfuscatedName(name string) (*byte, error) {
	return tryAgxpsCounterObfuscatedName(name)
}

var _agxpsGPUCreateSymbol uintptr
var _agxpsGPUCreateErr error

func tryAgxpsGPUCreate(gen uint32, variant uint32, rev uint32, exact bool) (AGXPSGPU, error) {
	if _agxpsGPUCreateSymbol == 0 {
		return *new(AGXPSGPU), symbolCallError("agxps_gpu_create", "", _agxpsGPUCreateErr)
	}
	_r1 := appleffi.Call4(_agxpsGPUCreateSymbol, uintptr(gen), uintptr(variant), uintptr(rev), ffiBoolToUintptr(exact))
	return AGXPSGPU(_r1), nil
}

// AgxpsGPUCreate signature unverified against the installed image; recorded from another build: otool -arch arm64 -tvV GTShaderProfiler (Xcode 26.4): 0x49b528 "mov x23, x3" reads a fourth argument and 0x49b5a8 "tbnz w23, #0x0" tests only its bit 0, so it is a bool gating the revision fallback.
func AgxpsGPUCreate(gen uint32, variant uint32, rev uint32, exact bool) (AGXPSGPU, error) {
	return tryAgxpsGPUCreate(gen, variant, rev, exact)
}

var _agxpsGPUDestroySymbol uintptr
var _agxpsGPUDestroyErr error

func tryAgxpsGPUDestroy(gpu AGXPSGPU) error {
	if _agxpsGPUDestroySymbol == 0 {
		return symbolCallError("agxps_gpu_destroy", "", _agxpsGPUDestroyErr)
	}
	appleffi.Call1(_agxpsGPUDestroySymbol, uintptr(gpu))
	return nil
}

// AgxpsGPUDestroy signature evidence: none recorded; the argument count, order, and types are unverified and may all be wrong.
func AgxpsGPUDestroy(gpu AGXPSGPU) error {
	return tryAgxpsGPUDestroy(gpu)
}

var _agxpsGPUFormatNameSymbol uintptr
var _agxpsGPUFormatNameErr error

func tryAgxpsGPUFormatName(gpu AGXPSGPU, buf *byte, size uint64) (int32, error) {
	if _agxpsGPUFormatNameSymbol == 0 {
		return 0, symbolCallError("agxps_gpu_format_name", "", _agxpsGPUFormatNameErr)
	}
	_r1 := appleffi.Call3(_agxpsGPUFormatNameSymbol, uintptr(gpu), uintptr(unsafe.Pointer(buf)), uintptr(size))
	return int32(_r1), nil
}

// AgxpsGPUFormatName signature evidence: none recorded; the argument count, order, and types are unverified and may all be wrong.
func AgxpsGPUFormatName(gpu AGXPSGPU, buf *byte, size uint64) (int32, error) {
	return tryAgxpsGPUFormatName(gpu, buf, size)
}

var _agxpsGPUGetGenSymbol uintptr
var _agxpsGPUGetGenErr error

func tryAgxpsGPUGetGen(gpu AGXPSGPU) (uint32, error) {
	if _agxpsGPUGetGenSymbol == 0 {
		return 0, symbolCallError("agxps_gpu_get_gen", "", _agxpsGPUGetGenErr)
	}
	_r1 := appleffi.Call1(_agxpsGPUGetGenSymbol, uintptr(gpu))
	return uint32(_r1), nil
}

// AgxpsGPUGetGen signature evidence: none recorded; the argument count, order, and types are unverified and may all be wrong.
func AgxpsGPUGetGen(gpu AGXPSGPU) (uint32, error) {
	return tryAgxpsGPUGetGen(gpu)
}

var _agxpsGPUGetRevSymbol uintptr
var _agxpsGPUGetRevErr error

func tryAgxpsGPUGetRev(gpu AGXPSGPU) (uint32, error) {
	if _agxpsGPUGetRevSymbol == 0 {
		return 0, symbolCallError("agxps_gpu_get_rev", "", _agxpsGPUGetRevErr)
	}
	_r1 := appleffi.Call1(_agxpsGPUGetRevSymbol, uintptr(gpu))
	return uint32(_r1), nil
}

// AgxpsGPUGetRev signature evidence: none recorded; the argument count, order, and types are unverified and may all be wrong.
func AgxpsGPUGetRev(gpu AGXPSGPU) (uint32, error) {
	return tryAgxpsGPUGetRev(gpu)
}

var _agxpsGPUGetVariantSymbol uintptr
var _agxpsGPUGetVariantErr error

func tryAgxpsGPUGetVariant(gpu AGXPSGPU) (uint32, error) {
	if _agxpsGPUGetVariantSymbol == 0 {
		return 0, symbolCallError("agxps_gpu_get_variant", "", _agxpsGPUGetVariantErr)
	}
	_r1 := appleffi.Call1(_agxpsGPUGetVariantSymbol, uintptr(gpu))
	return uint32(_r1), nil
}

// AgxpsGPUGetVariant signature evidence: none recorded; the argument count, order, and types are unverified and may all be wrong.
func AgxpsGPUGetVariant(gpu AGXPSGPU) (uint32, error) {
	return tryAgxpsGPUGetVariant(gpu)
}

var _agxpsGPUIsValidSymbol uintptr
var _agxpsGPUIsValidErr error

func tryAgxpsGPUIsValid(gpu AGXPSGPU) (bool, error) {
	if _agxpsGPUIsValidSymbol == 0 {
		return false, symbolCallError("agxps_gpu_is_valid", "", _agxpsGPUIsValidErr)
	}
	_r1 := appleffi.Call1(_agxpsGPUIsValidSymbol, uintptr(gpu))
	return byte(_r1) != 0, nil
}

// AgxpsGPUIsValid signature evidence: none recorded; the argument count, order, and types are unverified and may all be wrong.
func AgxpsGPUIsValid(gpu AGXPSGPU) (bool, error) {
	return tryAgxpsGPUIsValid(gpu)
}

var _agxpsInitializeSymbol uintptr
var _agxpsInitializeErr error

func tryAgxpsInitialize(a unsafe.Pointer, na uint64, b unsafe.Pointer, nb uint64) (bool, error) {
	if _agxpsInitializeSymbol == 0 {
		return false, symbolCallError("agxps_initialize", "", _agxpsInitializeErr)
	}
	_r1 := appleffi.Call4(_agxpsInitializeSymbol, uintptr(a), uintptr(na), uintptr(b), uintptr(nb))
	return byte(_r1) != 0, nil
}

// AgxpsInitialize signature unverified against the installed image; recorded from another build: otool -arch arm64 -tvV of GTShaderProfiler UUID 9806CB17-3254-3EBA-9AC0-1695C4816808 (Xcode 26.6), read by hand: 0x4c45a0 saves x0..x3 (stp x3,x0; mov x22,x2; str x1) before any call, and 0x4c48f4 returns the byte ldurb w0,[x29,#-0x61].
func AgxpsInitialize(a unsafe.Pointer, na uint64, b unsafe.Pointer, nb uint64) (bool, error) {
	return tryAgxpsInitialize(a, na, b, nb)
}

func init() {
	if frameworkHandle == 0 {
		return
	}
	registerSymbol(&_agxpsApsCliqueInstructionTraceGetExecutionEventsSymbol, &_agxpsApsCliqueInstructionTraceGetExecutionEventsErr, frameworkHandle, "agxps_aps_clique_instruction_trace_get_execution_events", "")
	registerSymbol(&_agxpsApsCliqueInstructionTraceGetExecutionEventsNumSymbol, &_agxpsApsCliqueInstructionTraceGetExecutionEventsNumErr, frameworkHandle, "agxps_aps_clique_instruction_trace_get_execution_events_num", "")
	registerSymbol(&_agxpsApsCliqueInstructionTraceGetPCAdvancesSymbol, &_agxpsApsCliqueInstructionTraceGetPCAdvancesErr, frameworkHandle, "agxps_aps_clique_instruction_trace_get_pc_advances", "")
	registerSymbol(&_agxpsApsCliqueInstructionTraceGetPCAdvancesNumSymbol, &_agxpsApsCliqueInstructionTraceGetPCAdvancesNumErr, frameworkHandle, "agxps_aps_clique_instruction_trace_get_pc_advances_num", "")
	registerSymbol(&_agxpsApsCliqueInstructionTraceGetTimestampReferencesSymbol, &_agxpsApsCliqueInstructionTraceGetTimestampReferencesErr, frameworkHandle, "agxps_aps_clique_instruction_trace_get_timestamp_references", "")
	registerSymbol(&_agxpsApsCliqueInstructionTraceGetTimestampReferencesNumSymbol, &_agxpsApsCliqueInstructionTraceGetTimestampReferencesNumErr, frameworkHandle, "agxps_aps_clique_instruction_trace_get_timestamp_references_num", "")
	registerSymbol(&_agxpsApsGPUIsSupportedSymbol, &_agxpsApsGPUIsSupportedErr, frameworkHandle, "agxps_aps_gpu_is_supported", "")
	registerSymbol(&_agxpsApsParserCreateSymbol, &_agxpsApsParserCreateErr, frameworkHandle, "agxps_aps_parser_create", "")
	registerSymbol(&_agxpsApsParserDestroySymbol, &_agxpsApsParserDestroyErr, frameworkHandle, "agxps_aps_parser_destroy", "")
	registerSymbol(&_agxpsApsParserIsValidSymbol, &_agxpsApsParserIsValidErr, frameworkHandle, "agxps_aps_parser_is_valid", "")
	registerSymbol(&_agxpsApsParserParseSymbol, &_agxpsApsParserParseErr, frameworkHandle, "agxps_aps_parser_parse", "")
	registerSymbol(&_agxpsApsProfileDataDestroySymbol, &_agxpsApsProfileDataDestroyErr, frameworkHandle, "agxps_aps_profile_data_destroy", "")
	registerFunc(&_agxpsApsProfileDataGetCounterGroupID, &_agxpsApsProfileDataGetCounterGroupIDErr, frameworkHandle, "agxps_aps_profile_data_get_counter_group_id", "")
	registerSymbol(&_agxpsApsProfileDataGetCounterGroupMetadataSymbol, &_agxpsApsProfileDataGetCounterGroupMetadataErr, frameworkHandle, "agxps_aps_profile_data_get_counter_group_metadata", "")
	registerSymbol(&_agxpsApsProfileDataGetCounterNamesSymbol, &_agxpsApsProfileDataGetCounterNamesErr, frameworkHandle, "agxps_aps_profile_data_get_counter_names", "")
	registerSymbol(&_agxpsApsProfileDataGetCounterNumSymbol, &_agxpsApsProfileDataGetCounterNumErr, frameworkHandle, "agxps_aps_profile_data_get_counter_num", "")
	registerSymbol(&_agxpsApsProfileDataGetCounterValuesSymbol, &_agxpsApsProfileDataGetCounterValuesErr, frameworkHandle, "agxps_aps_profile_data_get_counter_values", "")
	registerSymbol(&_agxpsApsProfileDataGetCounterValuesNumSymbol, &_agxpsApsProfileDataGetCounterValuesNumErr, frameworkHandle, "agxps_aps_profile_data_get_counter_values_num", "")
	registerFunc(&_agxpsApsProfileDataGetEslCliqueCliqueID, &_agxpsApsProfileDataGetEslCliqueCliqueIDErr, frameworkHandle, "agxps_aps_profile_data_get_esl_clique_clique_id", "")
	registerSymbol(&_agxpsApsProfileDataGetEslCliqueEndSymbol, &_agxpsApsProfileDataGetEslCliqueEndErr, frameworkHandle, "agxps_aps_profile_data_get_esl_clique_end", "")
	registerSymbol(&_agxpsApsProfileDataGetEslCliqueEslIDSymbol, &_agxpsApsProfileDataGetEslCliqueEslIDErr, frameworkHandle, "agxps_aps_profile_data_get_esl_clique_esl_id", "")
	registerSymbol(&_agxpsApsProfileDataGetEslCliqueInstructionTraceSymbol, &_agxpsApsProfileDataGetEslCliqueInstructionTraceErr, frameworkHandle, "agxps_aps_profile_data_get_esl_clique_instruction_trace", "")
	registerSymbol(&_agxpsApsProfileDataGetEslCliqueKickIDSymbol, &_agxpsApsProfileDataGetEslCliqueKickIDErr, frameworkHandle, "agxps_aps_profile_data_get_esl_clique_kick_id", "")
	registerFunc(&_agxpsApsProfileDataGetEslCliqueMissingEnd, &_agxpsApsProfileDataGetEslCliqueMissingEndErr, frameworkHandle, "agxps_aps_profile_data_get_esl_clique_missing_end", "")
	registerSymbol(&_agxpsApsProfileDataGetEslCliqueStartSymbol, &_agxpsApsProfileDataGetEslCliqueStartErr, frameworkHandle, "agxps_aps_profile_data_get_esl_clique_start", "")
	registerSymbol(&_agxpsApsProfileDataGetEslCliquesNumSymbol, &_agxpsApsProfileDataGetEslCliquesNumErr, frameworkHandle, "agxps_aps_profile_data_get_esl_cliques_num", "")
	registerSymbol(&_agxpsApsProfileDataGetKickEndSymbol, &_agxpsApsProfileDataGetKickEndErr, frameworkHandle, "agxps_aps_profile_data_get_kick_end", "")
	registerSymbol(&_agxpsApsProfileDataGetKickIDSymbol, &_agxpsApsProfileDataGetKickIDErr, frameworkHandle, "agxps_aps_profile_data_get_kick_id", "")
	registerSymbol(&_agxpsApsProfileDataGetKickKickSlotSymbol, &_agxpsApsProfileDataGetKickKickSlotErr, frameworkHandle, "agxps_aps_profile_data_get_kick_kick_slot", "")
	registerSymbol(&_agxpsApsProfileDataGetKickSoftwareIDSymbol, &_agxpsApsProfileDataGetKickSoftwareIDErr, frameworkHandle, "agxps_aps_profile_data_get_kick_software_id", "")
	registerSymbol(&_agxpsApsProfileDataGetKickStartSymbol, &_agxpsApsProfileDataGetKickStartErr, frameworkHandle, "agxps_aps_profile_data_get_kick_start", "")
	registerSymbol(&_agxpsApsProfileDataGetKicksNumSymbol, &_agxpsApsProfileDataGetKicksNumErr, frameworkHandle, "agxps_aps_profile_data_get_kicks_num", "")
	registerSymbol(&_agxpsApsProfileDataGetSystemTimestampsSymbol, &_agxpsApsProfileDataGetSystemTimestampsErr, frameworkHandle, "agxps_aps_profile_data_get_system_timestamps", "")
	registerSymbol(&_agxpsApsProfileDataGetWorkCliqueEndSymbol, &_agxpsApsProfileDataGetWorkCliqueEndErr, frameworkHandle, "agxps_aps_profile_data_get_work_clique_end", "")
	registerSymbol(&_agxpsApsProfileDataGetWorkCliqueInstructionTraceSymbol, &_agxpsApsProfileDataGetWorkCliqueInstructionTraceErr, frameworkHandle, "agxps_aps_profile_data_get_work_clique_instruction_trace", "")
	registerSymbol(&_agxpsApsProfileDataGetWorkCliqueStartSymbol, &_agxpsApsProfileDataGetWorkCliqueStartErr, frameworkHandle, "agxps_aps_profile_data_get_work_clique_start", "")
	registerSymbol(&_agxpsApsProfileDataGetWorkCliquesNumSymbol, &_agxpsApsProfileDataGetWorkCliquesNumErr, frameworkHandle, "agxps_aps_profile_data_get_work_cliques_num", "")
	registerSymbol(&_agxpsApsProfileDataIsValidSymbol, &_agxpsApsProfileDataIsValidErr, frameworkHandle, "agxps_aps_profile_data_is_valid", "")
	registerSymbol(&_agxpsApsSystemTimestampToNanosecondsSymbol, &_agxpsApsSystemTimestampToNanosecondsErr, frameworkHandle, "agxps_aps_system_timestamp_to_nanoseconds", "")
	registerSymbol(&_agxpsApsTimingAnalyzerGetNumCommandsSymbol, &_agxpsApsTimingAnalyzerGetNumCommandsErr, frameworkHandle, "agxps_aps_timing_analyzer_get_num_commands", "")
	registerSymbol(&_agxpsApsTimingAnalyzerGetNumWorkCliquesSymbol, &_agxpsApsTimingAnalyzerGetNumWorkCliquesErr, frameworkHandle, "agxps_aps_timing_analyzer_get_num_work_cliques", "")
	registerSymbol(&_agxpsApsTimingAnalyzerGetWorkCliquesAverageDurationSymbol, &_agxpsApsTimingAnalyzerGetWorkCliquesAverageDurationErr, frameworkHandle, "agxps_aps_timing_analyzer_get_work_cliques_average_duration", "")
	registerSymbol(&_agxpsApsTimingAnalyzerGetWorkCliquesMaxDurationSymbol, &_agxpsApsTimingAnalyzerGetWorkCliquesMaxDurationErr, frameworkHandle, "agxps_aps_timing_analyzer_get_work_cliques_max_duration", "")
	registerSymbol(&_agxpsApsTimingAnalyzerGetWorkCliquesMinDurationSymbol, &_agxpsApsTimingAnalyzerGetWorkCliquesMinDurationErr, frameworkHandle, "agxps_aps_timing_analyzer_get_work_cliques_min_duration", "")
	registerFunc(&_agxpsCounterComputeDerivedCounters, &_agxpsCounterComputeDerivedCountersErr, frameworkHandle, "agxps_counter_compute_derived_counters", "")
	registerFunc(&_agxpsCounterObfuscatedName, &_agxpsCounterObfuscatedNameErr, frameworkHandle, "agxps_counter_obfuscated_name", "")
	registerSymbol(&_agxpsGPUCreateSymbol, &_agxpsGPUCreateErr, frameworkHandle, "agxps_gpu_create", "")
	registerSymbol(&_agxpsGPUDestroySymbol, &_agxpsGPUDestroyErr, frameworkHandle, "agxps_gpu_destroy", "")
	registerSymbol(&_agxpsGPUFormatNameSymbol, &_agxpsGPUFormatNameErr, frameworkHandle, "agxps_gpu_format_name", "")
	registerSymbol(&_agxpsGPUGetGenSymbol, &_agxpsGPUGetGenErr, frameworkHandle, "agxps_gpu_get_gen", "")
	registerSymbol(&_agxpsGPUGetRevSymbol, &_agxpsGPUGetRevErr, frameworkHandle, "agxps_gpu_get_rev", "")
	registerSymbol(&_agxpsGPUGetVariantSymbol, &_agxpsGPUGetVariantErr, frameworkHandle, "agxps_gpu_get_variant", "")
	registerSymbol(&_agxpsGPUIsValidSymbol, &_agxpsGPUIsValidErr, frameworkHandle, "agxps_gpu_is_valid", "")
	registerSymbol(&_agxpsInitializeSymbol, &_agxpsInitializeErr, frameworkHandle, "agxps_initialize", "")
}
