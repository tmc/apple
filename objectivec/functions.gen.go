// Code generated from Apple documentation for ObjectiveC. DO NOT EDIT.

package objectivec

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
		return fmt.Sprintf("ObjectiveC: symbol %s unavailable on this system (introduced in macOS %s)", e.symbol, e.introduced)
	}
	return fmt.Sprintf("ObjectiveC: symbol %s unavailable on this system", e.symbol)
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
		return fmt.Errorf("ObjectiveC: symbol %s unavailable because the framework could not be loaded", name)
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
			*errDst = fmt.Errorf("ObjectiveC: register symbol %s: %v", name, r)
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

// SymbolAddress returns the address of name in ObjectiveC, whether or not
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
		return 0, fmt.Errorf("ObjectiveC: symbol %s unavailable because the framework could not be loaded", name)
	}
	sym, err := purego.Dlsym(frameworkHandle, name)
	if err != nil || sym == 0 {
		return 0, missingSymbolError(name, "", err)
	}
	return sym, nil
}

// SymbolAvailable reports whether the ObjectiveC C symbol name was resolved
// in the loaded framework at startup.
func SymbolAvailable(name string) bool {
	_, err := SymbolAddress(name)
	return err == nil
}

// SymbolError returns the error from resolving the ObjectiveC C symbol name,
// or nil if the symbol is available.
func SymbolError(name string) error {
	_, err := SymbolAddress(name)
	return err
}

// BindFunc binds the ObjectiveC symbol name into fptr, which must be a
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
			err = fmt.Errorf("ObjectiveC: bind symbol %s: %v", name, r)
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

var _nXCompareHashTablesSymbol uintptr
var _nXCompareHashTablesErr error

// TryNXCompareHashTables is like [NXCompareHashTables] but returns an error
// instead of panicking if NXCompareHashTables is unavailable at run time.
func TryNXCompareHashTables(table1 *NXHashTable, table2 *NXHashTable) (bool, error) {
	if _nXCompareHashTablesSymbol == 0 {
		return false, symbolCallError("NXCompareHashTables", "10.0", _nXCompareHashTablesErr)
	}
	_r1 := appleffi.Call2(_nXCompareHashTablesSymbol, uintptr(unsafe.Pointer(table1)), uintptr(unsafe.Pointer(table2)))
	return byte(_r1) != 0, nil
}

// NXCompareHashTables.
//
// It panics if NXCompareHashTables is unavailable at run time;
// use [TryNXCompareHashTables] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.1.
//
// See: https://developer.apple.com/documentation/ObjectiveC/NXCompareHashTables
func NXCompareHashTables(table1 *NXHashTable, table2 *NXHashTable) bool {
	result, callErr := TryNXCompareHashTables(table1, table2)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nXCopyHashTableSymbol uintptr
var _nXCopyHashTableErr error

// TryNXCopyHashTable is like [NXCopyHashTable] but returns an error
// instead of panicking if NXCopyHashTable is unavailable at run time.
func TryNXCopyHashTable(table *NXHashTable) (*NXHashTable, error) {
	if _nXCopyHashTableSymbol == 0 {
		return nil, symbolCallError("NXCopyHashTable", "10.0", _nXCopyHashTableErr)
	}
	_r1 := appleffi.Call1(_nXCopyHashTableSymbol, uintptr(unsafe.Pointer(table)))
	return *(*(*NXHashTable))(unsafe.Pointer(&_r1)), nil
}

// NXCopyHashTable.
//
// It panics if NXCopyHashTable is unavailable at run time;
// use [TryNXCopyHashTable] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.1.
//
// See: https://developer.apple.com/documentation/ObjectiveC/NXCopyHashTable
func NXCopyHashTable(table *NXHashTable) *NXHashTable {
	result, callErr := TryNXCopyHashTable(table)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nXCountHashTableSymbol uintptr
var _nXCountHashTableErr error

// TryNXCountHashTable is like [NXCountHashTable] but returns an error
// instead of panicking if NXCountHashTable is unavailable at run time.
func TryNXCountHashTable(table *NXHashTable) (uint32, error) {
	if _nXCountHashTableSymbol == 0 {
		return 0, symbolCallError("NXCountHashTable", "10.0", _nXCountHashTableErr)
	}
	_r1 := appleffi.Call1(_nXCountHashTableSymbol, uintptr(unsafe.Pointer(table)))
	return uint32(_r1), nil
}

// NXCountHashTable.
//
// It panics if NXCountHashTable is unavailable at run time;
// use [TryNXCountHashTable] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.1.
//
// See: https://developer.apple.com/documentation/ObjectiveC/NXCountHashTable
func NXCountHashTable(table *NXHashTable) uint32 {
	result, callErr := TryNXCountHashTable(table)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nXCreateHashTable func(prototype NXHashTablePrototype, capacity uint32, info unsafe.Pointer) *NXHashTable
var _nXCreateHashTableErr error

// TryNXCreateHashTable is like [NXCreateHashTable] but returns an error
// instead of panicking if NXCreateHashTable is unavailable at run time.
func TryNXCreateHashTable(prototype NXHashTablePrototype, capacity uint32, info unsafe.Pointer) (*NXHashTable, error) {
	if _nXCreateHashTable == nil {
		return nil, symbolCallError("NXCreateHashTable", "10.0", _nXCreateHashTableErr)
	}
	return _nXCreateHashTable(prototype, capacity, info), nil
}

// NXCreateHashTable.
//
// It panics if NXCreateHashTable is unavailable at run time;
// use [TryNXCreateHashTable] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.1.
//
// See: https://developer.apple.com/documentation/ObjectiveC/NXCreateHashTable
func NXCreateHashTable(prototype NXHashTablePrototype, capacity uint32, info unsafe.Pointer) *NXHashTable {
	result, callErr := TryNXCreateHashTable(prototype, capacity, info)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nXCreateHashTableFromZone func(prototype NXHashTablePrototype, capacity uint32, info unsafe.Pointer, zone unsafe.Pointer) *NXHashTable
var _nXCreateHashTableFromZoneErr error

// TryNXCreateHashTableFromZone is like [NXCreateHashTableFromZone] but returns an error
// instead of panicking if NXCreateHashTableFromZone is unavailable at run time.
func TryNXCreateHashTableFromZone(prototype NXHashTablePrototype, capacity uint32, info unsafe.Pointer, zone unsafe.Pointer) (*NXHashTable, error) {
	if _nXCreateHashTableFromZone == nil {
		return nil, symbolCallError("NXCreateHashTableFromZone", "10.0", _nXCreateHashTableFromZoneErr)
	}
	return _nXCreateHashTableFromZone(prototype, capacity, info, zone), nil
}

// NXCreateHashTableFromZone.
//
// It panics if NXCreateHashTableFromZone is unavailable at run time;
// use [TryNXCreateHashTableFromZone] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.1.
//
// See: https://developer.apple.com/documentation/ObjectiveC/NXCreateHashTableFromZone
func NXCreateHashTableFromZone(prototype NXHashTablePrototype, capacity uint32, info unsafe.Pointer, zone unsafe.Pointer) *NXHashTable {
	result, callErr := TryNXCreateHashTableFromZone(prototype, capacity, info, zone)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nXEmptyHashTableSymbol uintptr
var _nXEmptyHashTableErr error

// TryNXEmptyHashTable is like [NXEmptyHashTable] but returns an error
// instead of panicking if NXEmptyHashTable is unavailable at run time.
func TryNXEmptyHashTable(table *NXHashTable) error {
	if _nXEmptyHashTableSymbol == 0 {
		return symbolCallError("NXEmptyHashTable", "10.0", _nXEmptyHashTableErr)
	}
	appleffi.Call1(_nXEmptyHashTableSymbol, uintptr(unsafe.Pointer(table)))
	return nil
}

// NXEmptyHashTable.
//
// It panics if NXEmptyHashTable is unavailable at run time;
// use [TryNXEmptyHashTable] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.1.
//
// See: https://developer.apple.com/documentation/ObjectiveC/NXEmptyHashTable
func NXEmptyHashTable(table *NXHashTable) {
	if callErr := TryNXEmptyHashTable(table); callErr != nil {
		panic(callErr)
	}
}

var _nXFreeHashTableSymbol uintptr
var _nXFreeHashTableErr error

// TryNXFreeHashTable is like [NXFreeHashTable] but returns an error
// instead of panicking if NXFreeHashTable is unavailable at run time.
func TryNXFreeHashTable(table *NXHashTable) error {
	if _nXFreeHashTableSymbol == 0 {
		return symbolCallError("NXFreeHashTable", "10.0", _nXFreeHashTableErr)
	}
	appleffi.Call1(_nXFreeHashTableSymbol, uintptr(unsafe.Pointer(table)))
	return nil
}

// NXFreeHashTable.
//
// It panics if NXFreeHashTable is unavailable at run time;
// use [TryNXFreeHashTable] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.1.
//
// See: https://developer.apple.com/documentation/ObjectiveC/NXFreeHashTable
func NXFreeHashTable(table *NXHashTable) {
	if callErr := TryNXFreeHashTable(table); callErr != nil {
		panic(callErr)
	}
}

var _nXHashGetSymbol uintptr
var _nXHashGetErr error

// TryNXHashGet is like [NXHashGet] but returns an error
// instead of panicking if NXHashGet is unavailable at run time.
func TryNXHashGet(table *NXHashTable, data unsafe.Pointer) (unsafe.Pointer, error) {
	if _nXHashGetSymbol == 0 {
		return nil, symbolCallError("NXHashGet", "10.0", _nXHashGetErr)
	}
	_r1 := appleffi.Call2(_nXHashGetSymbol, uintptr(unsafe.Pointer(table)), uintptr(data))
	return *(*unsafe.Pointer)(unsafe.Pointer(&_r1)), nil
}

// NXHashGet.
//
// It panics if NXHashGet is unavailable at run time;
// use [TryNXHashGet] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.1.
//
// See: https://developer.apple.com/documentation/ObjectiveC/NXHashGet
func NXHashGet(table *NXHashTable, data unsafe.Pointer) unsafe.Pointer {
	result, callErr := TryNXHashGet(table, data)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nXHashInsertSymbol uintptr
var _nXHashInsertErr error

// TryNXHashInsert is like [NXHashInsert] but returns an error
// instead of panicking if NXHashInsert is unavailable at run time.
func TryNXHashInsert(table *NXHashTable, data unsafe.Pointer) (unsafe.Pointer, error) {
	if _nXHashInsertSymbol == 0 {
		return nil, symbolCallError("NXHashInsert", "10.0", _nXHashInsertErr)
	}
	_r1 := appleffi.Call2(_nXHashInsertSymbol, uintptr(unsafe.Pointer(table)), uintptr(data))
	return *(*unsafe.Pointer)(unsafe.Pointer(&_r1)), nil
}

// NXHashInsert.
//
// It panics if NXHashInsert is unavailable at run time;
// use [TryNXHashInsert] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.1.
//
// See: https://developer.apple.com/documentation/ObjectiveC/NXHashInsert
func NXHashInsert(table *NXHashTable, data unsafe.Pointer) unsafe.Pointer {
	result, callErr := TryNXHashInsert(table, data)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nXHashInsertIfAbsentSymbol uintptr
var _nXHashInsertIfAbsentErr error

// TryNXHashInsertIfAbsent is like [NXHashInsertIfAbsent] but returns an error
// instead of panicking if NXHashInsertIfAbsent is unavailable at run time.
func TryNXHashInsertIfAbsent(table *NXHashTable, data unsafe.Pointer) (unsafe.Pointer, error) {
	if _nXHashInsertIfAbsentSymbol == 0 {
		return nil, symbolCallError("NXHashInsertIfAbsent", "10.0", _nXHashInsertIfAbsentErr)
	}
	_r1 := appleffi.Call2(_nXHashInsertIfAbsentSymbol, uintptr(unsafe.Pointer(table)), uintptr(data))
	return *(*unsafe.Pointer)(unsafe.Pointer(&_r1)), nil
}

// NXHashInsertIfAbsent.
//
// It panics if NXHashInsertIfAbsent is unavailable at run time;
// use [TryNXHashInsertIfAbsent] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.1.
//
// See: https://developer.apple.com/documentation/ObjectiveC/NXHashInsertIfAbsent
func NXHashInsertIfAbsent(table *NXHashTable, data unsafe.Pointer) unsafe.Pointer {
	result, callErr := TryNXHashInsertIfAbsent(table, data)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nXHashMemberSymbol uintptr
var _nXHashMemberErr error

// TryNXHashMember is like [NXHashMember] but returns an error
// instead of panicking if NXHashMember is unavailable at run time.
func TryNXHashMember(table *NXHashTable, data unsafe.Pointer) (int32, error) {
	if _nXHashMemberSymbol == 0 {
		return 0, symbolCallError("NXHashMember", "10.0", _nXHashMemberErr)
	}
	_r1 := appleffi.Call2(_nXHashMemberSymbol, uintptr(unsafe.Pointer(table)), uintptr(data))
	return int32(_r1), nil
}

// NXHashMember.
//
// It panics if NXHashMember is unavailable at run time;
// use [TryNXHashMember] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.1.
//
// See: https://developer.apple.com/documentation/ObjectiveC/NXHashMember
func NXHashMember(table *NXHashTable, data unsafe.Pointer) int32 {
	result, callErr := TryNXHashMember(table, data)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nXHashRemoveSymbol uintptr
var _nXHashRemoveErr error

// TryNXHashRemove is like [NXHashRemove] but returns an error
// instead of panicking if NXHashRemove is unavailable at run time.
func TryNXHashRemove(table *NXHashTable, data unsafe.Pointer) (unsafe.Pointer, error) {
	if _nXHashRemoveSymbol == 0 {
		return nil, symbolCallError("NXHashRemove", "10.0", _nXHashRemoveErr)
	}
	_r1 := appleffi.Call2(_nXHashRemoveSymbol, uintptr(unsafe.Pointer(table)), uintptr(data))
	return *(*unsafe.Pointer)(unsafe.Pointer(&_r1)), nil
}

// NXHashRemove.
//
// It panics if NXHashRemove is unavailable at run time;
// use [TryNXHashRemove] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.1.
//
// See: https://developer.apple.com/documentation/ObjectiveC/NXHashRemove
func NXHashRemove(table *NXHashTable, data unsafe.Pointer) unsafe.Pointer {
	result, callErr := TryNXHashRemove(table, data)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nXInitHashState func(table *NXHashTable) NXHashState
var _nXInitHashStateErr error

// TryNXInitHashState is like [NXInitHashState] but returns an error
// instead of panicking if NXInitHashState is unavailable at run time.
func TryNXInitHashState(table *NXHashTable) (NXHashState, error) {
	if _nXInitHashState == nil {
		return NXHashState{}, symbolCallError("NXInitHashState", "10.0", _nXInitHashStateErr)
	}
	return _nXInitHashState(table), nil
}

// NXInitHashState.
//
// It panics if NXInitHashState is unavailable at run time;
// use [TryNXInitHashState] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.1.
//
// See: https://developer.apple.com/documentation/ObjectiveC/NXInitHashState
func NXInitHashState(table *NXHashTable) NXHashState {
	result, callErr := TryNXInitHashState(table)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nXNextHashStateSymbol uintptr
var _nXNextHashStateErr error

// TryNXNextHashState is like [NXNextHashState] but returns an error
// instead of panicking if NXNextHashState is unavailable at run time.
func TryNXNextHashState(table *NXHashTable, state *NXHashState, data unsafe.Pointer) (int32, error) {
	if _nXNextHashStateSymbol == 0 {
		return 0, symbolCallError("NXNextHashState", "10.0", _nXNextHashStateErr)
	}
	_r1 := appleffi.Call3(_nXNextHashStateSymbol, uintptr(unsafe.Pointer(table)), uintptr(unsafe.Pointer(state)), uintptr(data))
	return int32(_r1), nil
}

// NXNextHashState.
//
// It panics if NXNextHashState is unavailable at run time;
// use [TryNXNextHashState] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.1.
//
// See: https://developer.apple.com/documentation/ObjectiveC/NXNextHashState
func NXNextHashState(table *NXHashTable, state *NXHashState, data unsafe.Pointer) int32 {
	result, callErr := TryNXNextHashState(table, state, data)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nXNoEffectFreeSymbol uintptr
var _nXNoEffectFreeErr error

// TryNXNoEffectFree is like [NXNoEffectFree] but returns an error
// instead of panicking if NXNoEffectFree is unavailable at run time.
func TryNXNoEffectFree(info unsafe.Pointer, data unsafe.Pointer) error {
	if _nXNoEffectFreeSymbol == 0 {
		return symbolCallError("NXNoEffectFree", "10.0", _nXNoEffectFreeErr)
	}
	appleffi.Call2(_nXNoEffectFreeSymbol, uintptr(info), uintptr(data))
	return nil
}

// NXNoEffectFree.
//
// It panics if NXNoEffectFree is unavailable at run time;
// use [TryNXNoEffectFree] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.1.
//
// See: https://developer.apple.com/documentation/ObjectiveC/NXNoEffectFree
func NXNoEffectFree(info unsafe.Pointer, data unsafe.Pointer) {
	if callErr := TryNXNoEffectFree(info, data); callErr != nil {
		panic(callErr)
	}
}

var _nXPtrHashSymbol uintptr
var _nXPtrHashErr error

// TryNXPtrHash is like [NXPtrHash] but returns an error
// instead of panicking if NXPtrHash is unavailable at run time.
func TryNXPtrHash(info unsafe.Pointer, data unsafe.Pointer) (uintptr, error) {
	if _nXPtrHashSymbol == 0 {
		return 0, symbolCallError("NXPtrHash", "10.0", _nXPtrHashErr)
	}
	_r1 := appleffi.Call2(_nXPtrHashSymbol, uintptr(info), uintptr(data))
	return _r1, nil
}

// NXPtrHash.
//
// It panics if NXPtrHash is unavailable at run time;
// use [TryNXPtrHash] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.1.
//
// See: https://developer.apple.com/documentation/ObjectiveC/NXPtrHash
func NXPtrHash(info unsafe.Pointer, data unsafe.Pointer) uintptr {
	result, callErr := TryNXPtrHash(info, data)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nXPtrIsEqualSymbol uintptr
var _nXPtrIsEqualErr error

// TryNXPtrIsEqual is like [NXPtrIsEqual] but returns an error
// instead of panicking if NXPtrIsEqual is unavailable at run time.
func TryNXPtrIsEqual(info unsafe.Pointer, data1 unsafe.Pointer, data2 unsafe.Pointer) (int32, error) {
	if _nXPtrIsEqualSymbol == 0 {
		return 0, symbolCallError("NXPtrIsEqual", "10.0", _nXPtrIsEqualErr)
	}
	_r1 := appleffi.Call3(_nXPtrIsEqualSymbol, uintptr(info), uintptr(data1), uintptr(data2))
	return int32(_r1), nil
}

// NXPtrIsEqual.
//
// It panics if NXPtrIsEqual is unavailable at run time;
// use [TryNXPtrIsEqual] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.1.
//
// See: https://developer.apple.com/documentation/ObjectiveC/NXPtrIsEqual
func NXPtrIsEqual(info unsafe.Pointer, data1 unsafe.Pointer, data2 unsafe.Pointer) int32 {
	result, callErr := TryNXPtrIsEqual(info, data1, data2)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nXReallyFreeSymbol uintptr
var _nXReallyFreeErr error

// TryNXReallyFree is like [NXReallyFree] but returns an error
// instead of panicking if NXReallyFree is unavailable at run time.
func TryNXReallyFree(info unsafe.Pointer, data unsafe.Pointer) error {
	if _nXReallyFreeSymbol == 0 {
		return symbolCallError("NXReallyFree", "10.0", _nXReallyFreeErr)
	}
	appleffi.Call2(_nXReallyFreeSymbol, uintptr(info), uintptr(data))
	return nil
}

// NXReallyFree.
//
// It panics if NXReallyFree is unavailable at run time;
// use [TryNXReallyFree] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.1.
//
// See: https://developer.apple.com/documentation/ObjectiveC/NXReallyFree
func NXReallyFree(info unsafe.Pointer, data unsafe.Pointer) {
	if callErr := TryNXReallyFree(info, data); callErr != nil {
		panic(callErr)
	}
}

var _nXResetHashTableSymbol uintptr
var _nXResetHashTableErr error

// TryNXResetHashTable is like [NXResetHashTable] but returns an error
// instead of panicking if NXResetHashTable is unavailable at run time.
func TryNXResetHashTable(table *NXHashTable) error {
	if _nXResetHashTableSymbol == 0 {
		return symbolCallError("NXResetHashTable", "10.0", _nXResetHashTableErr)
	}
	appleffi.Call1(_nXResetHashTableSymbol, uintptr(unsafe.Pointer(table)))
	return nil
}

// NXResetHashTable.
//
// It panics if NXResetHashTable is unavailable at run time;
// use [TryNXResetHashTable] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.1.
//
// See: https://developer.apple.com/documentation/ObjectiveC/NXResetHashTable
func NXResetHashTable(table *NXHashTable) {
	if callErr := TryNXResetHashTable(table); callErr != nil {
		panic(callErr)
	}
}

var _nXStrHashSymbol uintptr
var _nXStrHashErr error

// TryNXStrHash is like [NXStrHash] but returns an error
// instead of panicking if NXStrHash is unavailable at run time.
func TryNXStrHash(info unsafe.Pointer, data unsafe.Pointer) (uintptr, error) {
	if _nXStrHashSymbol == 0 {
		return 0, symbolCallError("NXStrHash", "10.0", _nXStrHashErr)
	}
	_r1 := appleffi.Call2(_nXStrHashSymbol, uintptr(info), uintptr(data))
	return _r1, nil
}

// NXStrHash.
//
// It panics if NXStrHash is unavailable at run time;
// use [TryNXStrHash] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.1.
//
// See: https://developer.apple.com/documentation/ObjectiveC/NXStrHash
func NXStrHash(info unsafe.Pointer, data unsafe.Pointer) uintptr {
	result, callErr := TryNXStrHash(info, data)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nXStrIsEqualSymbol uintptr
var _nXStrIsEqualErr error

// TryNXStrIsEqual is like [NXStrIsEqual] but returns an error
// instead of panicking if NXStrIsEqual is unavailable at run time.
func TryNXStrIsEqual(info unsafe.Pointer, data1 unsafe.Pointer, data2 unsafe.Pointer) (int32, error) {
	if _nXStrIsEqualSymbol == 0 {
		return 0, symbolCallError("NXStrIsEqual", "10.0", _nXStrIsEqualErr)
	}
	_r1 := appleffi.Call3(_nXStrIsEqualSymbol, uintptr(info), uintptr(data1), uintptr(data2))
	return int32(_r1), nil
}

// NXStrIsEqual.
//
// It panics if NXStrIsEqual is unavailable at run time;
// use [TryNXStrIsEqual] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.1.
//
// See: https://developer.apple.com/documentation/ObjectiveC/NXStrIsEqual
func NXStrIsEqual(info unsafe.Pointer, data1 unsafe.Pointer, data2 unsafe.Pointer) int32 {
	result, callErr := TryNXStrIsEqual(info, data1, data2)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _class_addIvar func(cls objc.Class, name string, size uintptr, alignment uint8, types string) bool
var _class_addIvarErr error

// TryClass_addIvar is like [Class_addIvar] but returns an error
// instead of panicking if class_addIvar is unavailable at run time.
func TryClass_addIvar(cls objc.Class, name string, size uintptr, alignment uint8, types string) (bool, error) {
	if _class_addIvar == nil {
		return false, symbolCallError("class_addIvar", "10.5", _class_addIvarErr)
	}
	return _class_addIvar(cls, name, size, alignment, types), nil
}

// Class_addIvar adds a new instance variable to a class.
//
// It panics if class_addIvar is unavailable at run time;
// use [TryClass_addIvar] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/ObjectiveC/class_addIvar(_:_:_:_:_:)
func Class_addIvar(cls objc.Class, name string, size uintptr, alignment uint8, types string) bool {
	result, callErr := TryClass_addIvar(cls, name, size, alignment, types)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _class_addMethod func(cls objc.Class, name SEL, imp IMP, types string) bool
var _class_addMethodErr error

// TryClass_addMethod is like [Class_addMethod] but returns an error
// instead of panicking if class_addMethod is unavailable at run time.
func TryClass_addMethod(cls objc.Class, name SEL, imp IMP, types string) (bool, error) {
	if _class_addMethod == nil {
		return false, symbolCallError("class_addMethod", "10.5", _class_addMethodErr)
	}
	return _class_addMethod(cls, name, imp, types), nil
}

// Class_addMethod adds a new method to a class with a given name and implementation.
//
// It panics if class_addMethod is unavailable at run time;
// use [TryClass_addMethod] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/ObjectiveC/class_addMethod(_:_:_:_:)
func Class_addMethod(cls objc.Class, name SEL, imp IMP, types string) bool {
	result, callErr := TryClass_addMethod(cls, name, imp, types)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _class_addProperty func(cls objc.Class, name string, attributes *Objc_property_attribute_t, attributeCount uint32) bool
var _class_addPropertyErr error

// TryClass_addProperty is like [Class_addProperty] but returns an error
// instead of panicking if class_addProperty is unavailable at run time.
func TryClass_addProperty(cls objc.Class, name string, attributes *Objc_property_attribute_t, attributeCount uint32) (bool, error) {
	if _class_addProperty == nil {
		return false, symbolCallError("class_addProperty", "10.7", _class_addPropertyErr)
	}
	return _class_addProperty(cls, name, attributes, attributeCount), nil
}

// Class_addProperty adds a property to a class.
//
// It panics if class_addProperty is unavailable at run time;
// use [TryClass_addProperty] to get an error instead.
//
// Introduced in macOS 10.7.
//
// See: https://developer.apple.com/documentation/ObjectiveC/class_addProperty(_:_:_:_:)
func Class_addProperty(cls objc.Class, name string, attributes *Objc_property_attribute_t, attributeCount uint32) bool {
	result, callErr := TryClass_addProperty(cls, name, attributes, attributeCount)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _class_addProtocolSymbol uintptr
var _class_addProtocolErr error

// TryClass_addProtocol is like [Class_addProtocol] but returns an error
// instead of panicking if class_addProtocol is unavailable at run time.
func TryClass_addProtocol(cls objc.Class, protocol_ *Protocol) (bool, error) {
	if _class_addProtocolSymbol == 0 {
		return false, symbolCallError("class_addProtocol", "10.5", _class_addProtocolErr)
	}
	_r1 := appleffi.Call2(_class_addProtocolSymbol, uintptr(cls), uintptr(unsafe.Pointer(protocol_)))
	return byte(_r1) != 0, nil
}

// Class_addProtocol adds a protocol to a class.
//
// It panics if class_addProtocol is unavailable at run time;
// use [TryClass_addProtocol] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/ObjectiveC/class_addProtocol(_:_:)
func Class_addProtocol(cls objc.Class, protocol_ *Protocol) bool {
	result, callErr := TryClass_addProtocol(cls, protocol_)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _class_conformsToProtocolSymbol uintptr
var _class_conformsToProtocolErr error

// TryClass_conformsToProtocol is like [Class_conformsToProtocol] but returns an error
// instead of panicking if class_conformsToProtocol is unavailable at run time.
func TryClass_conformsToProtocol(cls objc.Class, protocol_ *Protocol) (bool, error) {
	if _class_conformsToProtocolSymbol == 0 {
		return false, symbolCallError("class_conformsToProtocol", "10.5", _class_conformsToProtocolErr)
	}
	_r1 := appleffi.Call2(_class_conformsToProtocolSymbol, uintptr(cls), uintptr(unsafe.Pointer(protocol_)))
	return byte(_r1) != 0, nil
}

// Class_conformsToProtocol returns a Boolean value that indicates whether a class conforms to a given protocol.
//
// It panics if class_conformsToProtocol is unavailable at run time;
// use [TryClass_conformsToProtocol] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/ObjectiveC/class_conformsToProtocol(_:_:)
func Class_conformsToProtocol(cls objc.Class, protocol_ *Protocol) bool {
	result, callErr := TryClass_conformsToProtocol(cls, protocol_)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _class_copyIvarListSymbol uintptr
var _class_copyIvarListErr error

// TryClass_copyIvarList is like [Class_copyIvarList] but returns an error
// instead of panicking if class_copyIvarList is unavailable at run time.
func TryClass_copyIvarList(cls objc.Class, outCount *uint32) (Ivar, error) {
	if _class_copyIvarListSymbol == 0 {
		return *new(Ivar), symbolCallError("class_copyIvarList", "10.5", _class_copyIvarListErr)
	}
	_r1 := appleffi.Call2(_class_copyIvarListSymbol, uintptr(cls), uintptr(unsafe.Pointer(outCount)))
	return Ivar(_r1), nil
}

// Class_copyIvarList describes the instance variables declared by a class.
//
// It panics if class_copyIvarList is unavailable at run time;
// use [TryClass_copyIvarList] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/ObjectiveC/class_copyIvarList(_:_:)
func Class_copyIvarList(cls objc.Class, outCount *uint32) Ivar {
	result, callErr := TryClass_copyIvarList(cls, outCount)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _class_copyMethodListSymbol uintptr
var _class_copyMethodListErr error

// TryClass_copyMethodList is like [Class_copyMethodList] but returns an error
// instead of panicking if class_copyMethodList is unavailable at run time.
func TryClass_copyMethodList(cls objc.Class, outCount *uint32) (Method, error) {
	if _class_copyMethodListSymbol == 0 {
		return *new(Method), symbolCallError("class_copyMethodList", "10.5", _class_copyMethodListErr)
	}
	_r1 := appleffi.Call2(_class_copyMethodListSymbol, uintptr(cls), uintptr(unsafe.Pointer(outCount)))
	return Method(_r1), nil
}

// Class_copyMethodList describes the instance methods implemented by a class.
//
// It panics if class_copyMethodList is unavailable at run time;
// use [TryClass_copyMethodList] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/ObjectiveC/class_copyMethodList(_:_:)
func Class_copyMethodList(cls objc.Class, outCount *uint32) Method {
	result, callErr := TryClass_copyMethodList(cls, outCount)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _class_copyPropertyListSymbol uintptr
var _class_copyPropertyListErr error

// TryClass_copyPropertyList is like [Class_copyPropertyList] but returns an error
// instead of panicking if class_copyPropertyList is unavailable at run time.
func TryClass_copyPropertyList(cls objc.Class, outCount *uint32) (*Objc_property_t, error) {
	if _class_copyPropertyListSymbol == 0 {
		return nil, symbolCallError("class_copyPropertyList", "10.5", _class_copyPropertyListErr)
	}
	_r1 := appleffi.Call2(_class_copyPropertyListSymbol, uintptr(cls), uintptr(unsafe.Pointer(outCount)))
	return *(*(*Objc_property_t))(unsafe.Pointer(&_r1)), nil
}

// Class_copyPropertyList describes the properties declared by a class.
//
// It panics if class_copyPropertyList is unavailable at run time;
// use [TryClass_copyPropertyList] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/ObjectiveC/class_copyPropertyList(_:_:)
func Class_copyPropertyList(cls objc.Class, outCount *uint32) *Objc_property_t {
	result, callErr := TryClass_copyPropertyList(cls, outCount)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _class_copyProtocolListSymbol uintptr
var _class_copyProtocolListErr error

// TryClass_copyProtocolList is like [Class_copyProtocolList] but returns an error
// instead of panicking if class_copyProtocolList is unavailable at run time.
func TryClass_copyProtocolList(cls objc.Class, outCount *uint32) (**Protocol, error) {
	if _class_copyProtocolListSymbol == 0 {
		return nil, symbolCallError("class_copyProtocolList", "10.5", _class_copyProtocolListErr)
	}
	_r1 := appleffi.Call2(_class_copyProtocolListSymbol, uintptr(cls), uintptr(unsafe.Pointer(outCount)))
	return *(*(**Protocol))(unsafe.Pointer(&_r1)), nil
}

// Class_copyProtocolList describes the protocols adopted by a class.
//
// It panics if class_copyProtocolList is unavailable at run time;
// use [TryClass_copyProtocolList] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/ObjectiveC/class_copyProtocolList(_:_:)
func Class_copyProtocolList(cls objc.Class, outCount *uint32) **Protocol {
	result, callErr := TryClass_copyProtocolList(cls, outCount)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _class_createInstance func(cls objc.Class, extraBytes uintptr) Object
var _class_createInstanceErr error

// TryClass_createInstance is like [Class_createInstance] but returns an error
// instead of panicking if class_createInstance is unavailable at run time.
func TryClass_createInstance(cls objc.Class, extraBytes uintptr) (Object, error) {
	if _class_createInstance == nil {
		return *new(Object), symbolCallError("class_createInstance", "10.0", _class_createInstanceErr)
	}
	return _class_createInstance(cls, extraBytes), nil
}

// Class_createInstance creates an instance of a class, allocating memory for the class in the default malloc memory zone.
//
// It panics if class_createInstance is unavailable at run time;
// use [TryClass_createInstance] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/ObjectiveC/class_createInstance(_:_:)
func Class_createInstance(cls objc.Class, extraBytes uintptr) Object {
	result, callErr := TryClass_createInstance(cls, extraBytes)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _class_createInstanceFromZone func(arg0 objc.Class, idxIvars uintptr, zone unsafe.Pointer) Object
var _class_createInstanceFromZoneErr error

// TryClass_createInstanceFromZone is like [Class_createInstanceFromZone] but returns an error
// instead of panicking if class_createInstanceFromZone is unavailable at run time.
func TryClass_createInstanceFromZone(arg0 objc.Class, idxIvars uintptr, zone unsafe.Pointer) (Object, error) {
	if _class_createInstanceFromZone == nil {
		return *new(Object), symbolCallError("class_createInstanceFromZone", "10.0", _class_createInstanceFromZoneErr)
	}
	return _class_createInstanceFromZone(arg0, idxIvars, zone), nil
}

// Class_createInstanceFromZone.
//
// It panics if class_createInstanceFromZone is unavailable at run time;
// use [TryClass_createInstanceFromZone] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.5.
//
// See: https://developer.apple.com/documentation/ObjectiveC/class_createInstanceFromZone
func Class_createInstanceFromZone(arg0 objc.Class, idxIvars uintptr, zone unsafe.Pointer) Object {
	result, callErr := TryClass_createInstanceFromZone(arg0, idxIvars, zone)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _class_getClassMethodSymbol uintptr
var _class_getClassMethodErr error

// TryClass_getClassMethod is like [Class_getClassMethod] but returns an error
// instead of panicking if class_getClassMethod is unavailable at run time.
func TryClass_getClassMethod(cls objc.Class, name SEL) (Method, error) {
	if _class_getClassMethodSymbol == 0 {
		return *new(Method), symbolCallError("class_getClassMethod", "10.0", _class_getClassMethodErr)
	}
	_r1 := appleffi.Call2(_class_getClassMethodSymbol, uintptr(cls), uintptr(name))
	return Method(_r1), nil
}

// Class_getClassMethod returns a pointer to the data structure describing a given class method for a given class.
//
// It panics if class_getClassMethod is unavailable at run time;
// use [TryClass_getClassMethod] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/ObjectiveC/class_getClassMethod(_:_:)
func Class_getClassMethod(cls objc.Class, name SEL) Method {
	result, callErr := TryClass_getClassMethod(cls, name)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _class_getClassVariable func(cls objc.Class, name string) uintptr
var _class_getClassVariableErr error

// TryClass_getClassVariable is like [Class_getClassVariable] but returns an error
// instead of panicking if class_getClassVariable is unavailable at run time.
func TryClass_getClassVariable(cls objc.Class, name string) (uintptr, error) {
	if _class_getClassVariable == nil {
		return 0, symbolCallError("class_getClassVariable", "10.5", _class_getClassVariableErr)
	}
	return _class_getClassVariable(cls, name), nil
}

// Class_getClassVariable returns the [Ivar] for a specified class variable of a given class.
//
// It panics if class_getClassVariable is unavailable at run time;
// use [TryClass_getClassVariable] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/ObjectiveC/class_getClassVariable(_:_:)
func Class_getClassVariable(cls objc.Class, name string) uintptr {
	result, callErr := TryClass_getClassVariable(cls, name)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _class_getImageNameSymbol uintptr
var _class_getImageNameErr error

// TryClass_getImageName is like [Class_getImageName] but returns an error
// instead of panicking if class_getImageName is unavailable at run time.
func TryClass_getImageName(cls objc.Class) (*byte, error) {
	if _class_getImageNameSymbol == 0 {
		return nil, symbolCallError("class_getImageName", "10.5", _class_getImageNameErr)
	}
	_r1 := appleffi.Call1(_class_getImageNameSymbol, uintptr(cls))
	return *(*(*byte))(unsafe.Pointer(&_r1)), nil
}

// Class_getImageName returns the name of the dynamic library a class originated from.
//
// It panics if class_getImageName is unavailable at run time;
// use [TryClass_getImageName] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/ObjectiveC/class_getImageName(_:)
func Class_getImageName(cls objc.Class) *byte {
	result, callErr := TryClass_getImageName(cls)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _class_getInstanceMethodSymbol uintptr
var _class_getInstanceMethodErr error

// TryClass_getInstanceMethod is like [Class_getInstanceMethod] but returns an error
// instead of panicking if class_getInstanceMethod is unavailable at run time.
func TryClass_getInstanceMethod(cls objc.Class, name SEL) (Method, error) {
	if _class_getInstanceMethodSymbol == 0 {
		return *new(Method), symbolCallError("class_getInstanceMethod", "10.0", _class_getInstanceMethodErr)
	}
	_r1 := appleffi.Call2(_class_getInstanceMethodSymbol, uintptr(cls), uintptr(name))
	return Method(_r1), nil
}

// Class_getInstanceMethod returns a specified instance method for a given class.
//
// It panics if class_getInstanceMethod is unavailable at run time;
// use [TryClass_getInstanceMethod] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/ObjectiveC/class_getInstanceMethod(_:_:)
func Class_getInstanceMethod(cls objc.Class, name SEL) Method {
	result, callErr := TryClass_getInstanceMethod(cls, name)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _class_getInstanceSizeSymbol uintptr
var _class_getInstanceSizeErr error

// TryClass_getInstanceSize is like [Class_getInstanceSize] but returns an error
// instead of panicking if class_getInstanceSize is unavailable at run time.
func TryClass_getInstanceSize(cls objc.Class) (uintptr, error) {
	if _class_getInstanceSizeSymbol == 0 {
		return 0, symbolCallError("class_getInstanceSize", "10.5", _class_getInstanceSizeErr)
	}
	_r1 := appleffi.Call1(_class_getInstanceSizeSymbol, uintptr(cls))
	return _r1, nil
}

// Class_getInstanceSize returns the size of instances of a class.
//
// It panics if class_getInstanceSize is unavailable at run time;
// use [TryClass_getInstanceSize] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/ObjectiveC/class_getInstanceSize(_:)
func Class_getInstanceSize(cls objc.Class) uintptr {
	result, callErr := TryClass_getInstanceSize(cls)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _class_getInstanceVariable func(cls objc.Class, name string) uintptr
var _class_getInstanceVariableErr error

// TryClass_getInstanceVariable is like [Class_getInstanceVariable] but returns an error
// instead of panicking if class_getInstanceVariable is unavailable at run time.
func TryClass_getInstanceVariable(cls objc.Class, name string) (uintptr, error) {
	if _class_getInstanceVariable == nil {
		return 0, symbolCallError("class_getInstanceVariable", "10.0", _class_getInstanceVariableErr)
	}
	return _class_getInstanceVariable(cls, name), nil
}

// Class_getInstanceVariable returns the [Ivar] for a specified instance variable of a given class.
//
// It panics if class_getInstanceVariable is unavailable at run time;
// use [TryClass_getInstanceVariable] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/ObjectiveC/class_getInstanceVariable(_:_:)
func Class_getInstanceVariable(cls objc.Class, name string) uintptr {
	result, callErr := TryClass_getInstanceVariable(cls, name)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _class_getIvarLayoutSymbol uintptr
var _class_getIvarLayoutErr error

// TryClass_getIvarLayout is like [Class_getIvarLayout] but returns an error
// instead of panicking if class_getIvarLayout is unavailable at run time.
func TryClass_getIvarLayout(cls objc.Class) (*uint8, error) {
	if _class_getIvarLayoutSymbol == 0 {
		return nil, symbolCallError("class_getIvarLayout", "10.5", _class_getIvarLayoutErr)
	}
	_r1 := appleffi.Call1(_class_getIvarLayoutSymbol, uintptr(cls))
	return *(*(*uint8))(unsafe.Pointer(&_r1)), nil
}

// Class_getIvarLayout returns a description of the [Ivar] layout for a given class.
//
// It panics if class_getIvarLayout is unavailable at run time;
// use [TryClass_getIvarLayout] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/ObjectiveC/class_getIvarLayout(_:)
func Class_getIvarLayout(cls objc.Class) *uint8 {
	result, callErr := TryClass_getIvarLayout(cls)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _class_getMethodImplementation func(cls objc.Class, name SEL) IMP
var _class_getMethodImplementationErr error

// TryClass_getMethodImplementation is like [Class_getMethodImplementation] but returns an error
// instead of panicking if class_getMethodImplementation is unavailable at run time.
func TryClass_getMethodImplementation(cls objc.Class, name SEL) (IMP, error) {
	if _class_getMethodImplementation == nil {
		return nil, symbolCallError("class_getMethodImplementation", "10.5", _class_getMethodImplementationErr)
	}
	return _class_getMethodImplementation(cls, name), nil
}

// Class_getMethodImplementation returns the function pointer that would be called if a particular message were sent to an instance of a class.
//
// It panics if class_getMethodImplementation is unavailable at run time;
// use [TryClass_getMethodImplementation] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/ObjectiveC/class_getMethodImplementation(_:_:)
func Class_getMethodImplementation(cls objc.Class, name SEL) IMP {
	result, callErr := TryClass_getMethodImplementation(cls, name)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _class_getNameSymbol uintptr
var _class_getNameErr error

// TryClass_getName is like [Class_getName] but returns an error
// instead of panicking if class_getName is unavailable at run time.
func TryClass_getName(cls objc.Class) (*byte, error) {
	if _class_getNameSymbol == 0 {
		return nil, symbolCallError("class_getName", "10.5", _class_getNameErr)
	}
	_r1 := appleffi.Call1(_class_getNameSymbol, uintptr(cls))
	return *(*(*byte))(unsafe.Pointer(&_r1)), nil
}

// Class_getName returns the name of a class.
//
// It panics if class_getName is unavailable at run time;
// use [TryClass_getName] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/ObjectiveC/class_getName(_:)
func Class_getName(cls objc.Class) *byte {
	result, callErr := TryClass_getName(cls)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _class_getProperty func(cls objc.Class, name string) unsafe.Pointer
var _class_getPropertyErr error

// TryClass_getProperty is like [Class_getProperty] but returns an error
// instead of panicking if class_getProperty is unavailable at run time.
func TryClass_getProperty(cls objc.Class, name string) (unsafe.Pointer, error) {
	if _class_getProperty == nil {
		return nil, symbolCallError("class_getProperty", "10.5", _class_getPropertyErr)
	}
	return _class_getProperty(cls, name), nil
}

// Class_getProperty returns a property with a given name of a given class.
//
// It panics if class_getProperty is unavailable at run time;
// use [TryClass_getProperty] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/ObjectiveC/class_getProperty(_:_:)
func Class_getProperty(cls objc.Class, name string) unsafe.Pointer {
	result, callErr := TryClass_getProperty(cls, name)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _class_getSuperclassSymbol uintptr
var _class_getSuperclassErr error

// TryClass_getSuperclass is like [Class_getSuperclass] but returns an error
// instead of panicking if class_getSuperclass is unavailable at run time.
func TryClass_getSuperclass(cls objc.Class) (objc.Class, error) {
	if _class_getSuperclassSymbol == 0 {
		return 0, symbolCallError("class_getSuperclass", "10.5", _class_getSuperclassErr)
	}
	_r1 := appleffi.Call1(_class_getSuperclassSymbol, uintptr(cls))
	return objc.Class(_r1), nil
}

// Class_getSuperclass returns the superclass of a class.
//
// It panics if class_getSuperclass is unavailable at run time;
// use [TryClass_getSuperclass] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/ObjectiveC/class_getSuperclass(_:)
func Class_getSuperclass(cls objc.Class) objc.Class {
	result, callErr := TryClass_getSuperclass(cls)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _class_getVersionSymbol uintptr
var _class_getVersionErr error

// TryClass_getVersion is like [Class_getVersion] but returns an error
// instead of panicking if class_getVersion is unavailable at run time.
func TryClass_getVersion(cls objc.Class) (int32, error) {
	if _class_getVersionSymbol == 0 {
		return 0, symbolCallError("class_getVersion", "10.0", _class_getVersionErr)
	}
	_r1 := appleffi.Call1(_class_getVersionSymbol, uintptr(cls))
	return int32(_r1), nil
}

// Class_getVersion returns the version number of a class definition.
//
// It panics if class_getVersion is unavailable at run time;
// use [TryClass_getVersion] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/ObjectiveC/class_getVersion(_:)
func Class_getVersion(cls objc.Class) int32 {
	result, callErr := TryClass_getVersion(cls)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _class_getWeakIvarLayoutSymbol uintptr
var _class_getWeakIvarLayoutErr error

// TryClass_getWeakIvarLayout is like [Class_getWeakIvarLayout] but returns an error
// instead of panicking if class_getWeakIvarLayout is unavailable at run time.
func TryClass_getWeakIvarLayout(cls objc.Class) (*uint8, error) {
	if _class_getWeakIvarLayoutSymbol == 0 {
		return nil, symbolCallError("class_getWeakIvarLayout", "10.5", _class_getWeakIvarLayoutErr)
	}
	_r1 := appleffi.Call1(_class_getWeakIvarLayoutSymbol, uintptr(cls))
	return *(*(*uint8))(unsafe.Pointer(&_r1)), nil
}

// Class_getWeakIvarLayout returns a description of the layout of weak [Ivar]s for a given class.
//
// It panics if class_getWeakIvarLayout is unavailable at run time;
// use [TryClass_getWeakIvarLayout] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/ObjectiveC/class_getWeakIvarLayout(_:)
func Class_getWeakIvarLayout(cls objc.Class) *uint8 {
	result, callErr := TryClass_getWeakIvarLayout(cls)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _class_isMetaClassSymbol uintptr
var _class_isMetaClassErr error

// TryClass_isMetaClass is like [Class_isMetaClass] but returns an error
// instead of panicking if class_isMetaClass is unavailable at run time.
func TryClass_isMetaClass(cls objc.Class) (bool, error) {
	if _class_isMetaClassSymbol == 0 {
		return false, symbolCallError("class_isMetaClass", "10.5", _class_isMetaClassErr)
	}
	_r1 := appleffi.Call1(_class_isMetaClassSymbol, uintptr(cls))
	return byte(_r1) != 0, nil
}

// Class_isMetaClass returns a Boolean value that indicates whether a class object is a metaclass.
//
// It panics if class_isMetaClass is unavailable at run time;
// use [TryClass_isMetaClass] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/ObjectiveC/class_isMetaClass(_:)
func Class_isMetaClass(cls objc.Class) bool {
	result, callErr := TryClass_isMetaClass(cls)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _class_replaceMethod func(cls objc.Class, name SEL, imp IMP, types string) IMP
var _class_replaceMethodErr error

// TryClass_replaceMethod is like [Class_replaceMethod] but returns an error
// instead of panicking if class_replaceMethod is unavailable at run time.
func TryClass_replaceMethod(cls objc.Class, name SEL, imp IMP, types string) (IMP, error) {
	if _class_replaceMethod == nil {
		return nil, symbolCallError("class_replaceMethod", "10.5", _class_replaceMethodErr)
	}
	return _class_replaceMethod(cls, name, imp, types), nil
}

// Class_replaceMethod replaces the implementation of a method for a given class.
//
// It panics if class_replaceMethod is unavailable at run time;
// use [TryClass_replaceMethod] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/ObjectiveC/class_replaceMethod(_:_:_:_:)
func Class_replaceMethod(cls objc.Class, name SEL, imp IMP, types string) IMP {
	result, callErr := TryClass_replaceMethod(cls, name, imp, types)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _class_replaceProperty func(cls objc.Class, name string, attributes *Objc_property_attribute_t, attributeCount uint32)
var _class_replacePropertyErr error

// TryClass_replaceProperty is like [Class_replaceProperty] but returns an error
// instead of panicking if class_replaceProperty is unavailable at run time.
func TryClass_replaceProperty(cls objc.Class, name string, attributes *Objc_property_attribute_t, attributeCount uint32) error {
	if _class_replaceProperty == nil {
		return symbolCallError("class_replaceProperty", "10.7", _class_replacePropertyErr)
	}
	_class_replaceProperty(cls, name, attributes, attributeCount)
	return nil
}

// Class_replaceProperty replace a property of a class.
//
// It panics if class_replaceProperty is unavailable at run time;
// use [TryClass_replaceProperty] to get an error instead.
//
// Introduced in macOS 10.7.
//
// See: https://developer.apple.com/documentation/ObjectiveC/class_replaceProperty(_:_:_:_:)
func Class_replaceProperty(cls objc.Class, name string, attributes *Objc_property_attribute_t, attributeCount uint32) {
	if callErr := TryClass_replaceProperty(cls, name, attributes, attributeCount); callErr != nil {
		panic(callErr)
	}
}

var _class_respondsToSelectorSymbol uintptr
var _class_respondsToSelectorErr error

// TryClass_respondsToSelector is like [Class_respondsToSelector] but returns an error
// instead of panicking if class_respondsToSelector is unavailable at run time.
func TryClass_respondsToSelector(cls objc.Class, sel SEL) (bool, error) {
	if _class_respondsToSelectorSymbol == 0 {
		return false, symbolCallError("class_respondsToSelector", "10.5", _class_respondsToSelectorErr)
	}
	_r1 := appleffi.Call2(_class_respondsToSelectorSymbol, uintptr(cls), uintptr(sel))
	return byte(_r1) != 0, nil
}

// Class_respondsToSelector returns a Boolean value that indicates whether instances of a class respond to a particular selector.
//
// It panics if class_respondsToSelector is unavailable at run time;
// use [TryClass_respondsToSelector] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/ObjectiveC/class_respondsToSelector(_:_:)
func Class_respondsToSelector(cls objc.Class, sel SEL) bool {
	result, callErr := TryClass_respondsToSelector(cls, sel)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _class_setIvarLayout func(cls objc.Class, layout *byte)
var _class_setIvarLayoutErr error

// TryClass_setIvarLayout is like [Class_setIvarLayout] but returns an error
// instead of panicking if class_setIvarLayout is unavailable at run time.
func TryClass_setIvarLayout(cls objc.Class, layout []byte) error {
	if _class_setIvarLayout == nil {
		return symbolCallError("class_setIvarLayout", "10.5", _class_setIvarLayoutErr)
	}
	_class_setIvarLayout(cls, unsafe.SliceData(layout))
	return nil
}

// Class_setIvarLayout sets the [Ivar] layout for a given class.
//
// It panics if class_setIvarLayout is unavailable at run time;
// use [TryClass_setIvarLayout] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/ObjectiveC/class_setIvarLayout(_:_:)
func Class_setIvarLayout(cls objc.Class, layout []byte) {
	if callErr := TryClass_setIvarLayout(cls, layout); callErr != nil {
		panic(callErr)
	}
}

var _class_setVersionSymbol uintptr
var _class_setVersionErr error

// TryClass_setVersion is like [Class_setVersion] but returns an error
// instead of panicking if class_setVersion is unavailable at run time.
func TryClass_setVersion(cls objc.Class, version int32) error {
	if _class_setVersionSymbol == 0 {
		return symbolCallError("class_setVersion", "10.0", _class_setVersionErr)
	}
	appleffi.Call2(_class_setVersionSymbol, uintptr(cls), uintptr(version))
	return nil
}

// Class_setVersion sets the version number of a class definition.
//
// It panics if class_setVersion is unavailable at run time;
// use [TryClass_setVersion] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/ObjectiveC/class_setVersion(_:_:)
func Class_setVersion(cls objc.Class, version int32) {
	if callErr := TryClass_setVersion(cls, version); callErr != nil {
		panic(callErr)
	}
}

var _class_setWeakIvarLayout func(cls objc.Class, layout *byte)
var _class_setWeakIvarLayoutErr error

// TryClass_setWeakIvarLayout is like [Class_setWeakIvarLayout] but returns an error
// instead of panicking if class_setWeakIvarLayout is unavailable at run time.
func TryClass_setWeakIvarLayout(cls objc.Class, layout []byte) error {
	if _class_setWeakIvarLayout == nil {
		return symbolCallError("class_setWeakIvarLayout", "10.5", _class_setWeakIvarLayoutErr)
	}
	_class_setWeakIvarLayout(cls, unsafe.SliceData(layout))
	return nil
}

// Class_setWeakIvarLayout sets the layout for weak [Ivar]s for a given class.
//
// It panics if class_setWeakIvarLayout is unavailable at run time;
// use [TryClass_setWeakIvarLayout] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/ObjectiveC/class_setWeakIvarLayout(_:_:)
func Class_setWeakIvarLayout(cls objc.Class, layout []byte) {
	if callErr := TryClass_setWeakIvarLayout(cls, layout); callErr != nil {
		panic(callErr)
	}
}

var _imp_getBlock func(anImp IMP) Object
var _imp_getBlockErr error

// TryImp_getBlock is like [Imp_getBlock] but returns an error
// instead of panicking if imp_getBlock is unavailable at run time.
func TryImp_getBlock(anImp IMP) (Object, error) {
	if _imp_getBlock == nil {
		return *new(Object), symbolCallError("imp_getBlock", "10.7", _imp_getBlockErr)
	}
	return _imp_getBlock(anImp), nil
}

// Imp_getBlock returns the block associated with an [IMP] that was created using imp_implementationWithBlock(_:).
//
// It panics if imp_getBlock is unavailable at run time;
// use [TryImp_getBlock] to get an error instead.
//
// Introduced in macOS 10.7.
//
// See: https://developer.apple.com/documentation/ObjectiveC/imp_getBlock(_:)
func Imp_getBlock(anImp IMP) Object {
	result, callErr := TryImp_getBlock(anImp)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _imp_implementationWithBlock func(block Object) IMP
var _imp_implementationWithBlockErr error

// TryImp_implementationWithBlock is like [Imp_implementationWithBlock] but returns an error
// instead of panicking if imp_implementationWithBlock is unavailable at run time.
func TryImp_implementationWithBlock(block Object) (IMP, error) {
	if _imp_implementationWithBlock == nil {
		return nil, symbolCallError("imp_implementationWithBlock", "10.7", _imp_implementationWithBlockErr)
	}
	return _imp_implementationWithBlock(block), nil
}

// Imp_implementationWithBlock creates a pointer to a function that calls the specified block when the method is called.
//
// It panics if imp_implementationWithBlock is unavailable at run time;
// use [TryImp_implementationWithBlock] to get an error instead.
//
// Introduced in macOS 10.7.
//
// See: https://developer.apple.com/documentation/ObjectiveC/imp_implementationWithBlock(_:)
func Imp_implementationWithBlock(block Object) IMP {
	result, callErr := TryImp_implementationWithBlock(block)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _imp_removeBlock func(anImp IMP) bool
var _imp_removeBlockErr error

// TryImp_removeBlock is like [Imp_removeBlock] but returns an error
// instead of panicking if imp_removeBlock is unavailable at run time.
func TryImp_removeBlock(anImp IMP) (bool, error) {
	if _imp_removeBlock == nil {
		return false, symbolCallError("imp_removeBlock", "10.7", _imp_removeBlockErr)
	}
	return _imp_removeBlock(anImp), nil
}

// Imp_removeBlock disassociates a block from an [IMP] that was created using imp_implementationWithBlock(_:), and releases the copy of the block that was created.
//
// It panics if imp_removeBlock is unavailable at run time;
// use [TryImp_removeBlock] to get an error instead.
//
// Introduced in macOS 10.7.
//
// See: https://developer.apple.com/documentation/ObjectiveC/imp_removeBlock(_:)
func Imp_removeBlock(anImp IMP) bool {
	result, callErr := TryImp_removeBlock(anImp)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _ivar_getNameSymbol uintptr
var _ivar_getNameErr error

// TryIvar_getName is like [Ivar_getName] but returns an error
// instead of panicking if ivar_getName is unavailable at run time.
func TryIvar_getName(v uintptr) (*byte, error) {
	if _ivar_getNameSymbol == 0 {
		return nil, symbolCallError("ivar_getName", "10.5", _ivar_getNameErr)
	}
	_r1 := appleffi.Call1(_ivar_getNameSymbol, v)
	return *(*(*byte))(unsafe.Pointer(&_r1)), nil
}

// Ivar_getName returns the name of an instance variable.
//
// It panics if ivar_getName is unavailable at run time;
// use [TryIvar_getName] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/ObjectiveC/ivar_getName(_:)
func Ivar_getName(v uintptr) *byte {
	result, callErr := TryIvar_getName(v)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _ivar_getOffsetSymbol uintptr
var _ivar_getOffsetErr error

// TryIvar_getOffset is like [Ivar_getOffset] but returns an error
// instead of panicking if ivar_getOffset is unavailable at run time.
func TryIvar_getOffset(v uintptr) (int, error) {
	if _ivar_getOffsetSymbol == 0 {
		return 0, symbolCallError("ivar_getOffset", "10.5", _ivar_getOffsetErr)
	}
	_r1 := appleffi.Call1(_ivar_getOffsetSymbol, v)
	return int(_r1), nil
}

// Ivar_getOffset returns the offset of an instance variable.
//
// It panics if ivar_getOffset is unavailable at run time;
// use [TryIvar_getOffset] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/ObjectiveC/ivar_getOffset(_:)
func Ivar_getOffset(v uintptr) int {
	result, callErr := TryIvar_getOffset(v)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _ivar_getTypeEncodingSymbol uintptr
var _ivar_getTypeEncodingErr error

// TryIvar_getTypeEncoding is like [Ivar_getTypeEncoding] but returns an error
// instead of panicking if ivar_getTypeEncoding is unavailable at run time.
func TryIvar_getTypeEncoding(v uintptr) (*byte, error) {
	if _ivar_getTypeEncodingSymbol == 0 {
		return nil, symbolCallError("ivar_getTypeEncoding", "10.5", _ivar_getTypeEncodingErr)
	}
	_r1 := appleffi.Call1(_ivar_getTypeEncodingSymbol, v)
	return *(*(*byte))(unsafe.Pointer(&_r1)), nil
}

// Ivar_getTypeEncoding returns the type string of an instance variable.
//
// It panics if ivar_getTypeEncoding is unavailable at run time;
// use [TryIvar_getTypeEncoding] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/ObjectiveC/ivar_getTypeEncoding(_:)
func Ivar_getTypeEncoding(v uintptr) *byte {
	result, callErr := TryIvar_getTypeEncoding(v)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _method_copyArgumentTypeSymbol uintptr
var _method_copyArgumentTypeErr error

// TryMethod_copyArgumentType is like [Method_copyArgumentType] but returns an error
// instead of panicking if method_copyArgumentType is unavailable at run time.
func TryMethod_copyArgumentType(m Method, index uint32) (*byte, error) {
	if _method_copyArgumentTypeSymbol == 0 {
		return nil, symbolCallError("method_copyArgumentType", "10.5", _method_copyArgumentTypeErr)
	}
	_r1 := appleffi.Call2(_method_copyArgumentTypeSymbol, uintptr(m), uintptr(index))
	return *(*(*byte))(unsafe.Pointer(&_r1)), nil
}

// Method_copyArgumentType returns a string describing a single parameter type of a method.
//
// It panics if method_copyArgumentType is unavailable at run time;
// use [TryMethod_copyArgumentType] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/ObjectiveC/method_copyArgumentType(_:_:)
func Method_copyArgumentType(m Method, index uint32) *byte {
	result, callErr := TryMethod_copyArgumentType(m, index)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _method_copyReturnTypeSymbol uintptr
var _method_copyReturnTypeErr error

// TryMethod_copyReturnType is like [Method_copyReturnType] but returns an error
// instead of panicking if method_copyReturnType is unavailable at run time.
func TryMethod_copyReturnType(m Method) (*byte, error) {
	if _method_copyReturnTypeSymbol == 0 {
		return nil, symbolCallError("method_copyReturnType", "10.5", _method_copyReturnTypeErr)
	}
	_r1 := appleffi.Call1(_method_copyReturnTypeSymbol, uintptr(m))
	return *(*(*byte))(unsafe.Pointer(&_r1)), nil
}

// Method_copyReturnType returns a string describing a method’s return type.
//
// It panics if method_copyReturnType is unavailable at run time;
// use [TryMethod_copyReturnType] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/ObjectiveC/method_copyReturnType(_:)
func Method_copyReturnType(m Method) *byte {
	result, callErr := TryMethod_copyReturnType(m)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _method_exchangeImplementationsSymbol uintptr
var _method_exchangeImplementationsErr error

// TryMethod_exchangeImplementations is like [Method_exchangeImplementations] but returns an error
// instead of panicking if method_exchangeImplementations is unavailable at run time.
func TryMethod_exchangeImplementations(m1 Method, m2 Method) error {
	if _method_exchangeImplementationsSymbol == 0 {
		return symbolCallError("method_exchangeImplementations", "10.5", _method_exchangeImplementationsErr)
	}
	appleffi.Call2(_method_exchangeImplementationsSymbol, uintptr(m1), uintptr(m2))
	return nil
}

// Method_exchangeImplementations exchanges the implementations of two methods.
//
// It panics if method_exchangeImplementations is unavailable at run time;
// use [TryMethod_exchangeImplementations] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/ObjectiveC/method_exchangeImplementations(_:_:)
func Method_exchangeImplementations(m1 Method, m2 Method) {
	if callErr := TryMethod_exchangeImplementations(m1, m2); callErr != nil {
		panic(callErr)
	}
}

var _method_getArgumentTypeSymbol uintptr
var _method_getArgumentTypeErr error

// TryMethod_getArgumentType is like [Method_getArgumentType] but returns an error
// instead of panicking if method_getArgumentType is unavailable at run time.
func TryMethod_getArgumentType(m Method, index uint32, dst *byte, dst_len uintptr) error {
	if _method_getArgumentTypeSymbol == 0 {
		return symbolCallError("method_getArgumentType", "10.5", _method_getArgumentTypeErr)
	}
	appleffi.Call4(_method_getArgumentTypeSymbol, uintptr(m), uintptr(index), uintptr(unsafe.Pointer(dst)), dst_len)
	return nil
}

// Method_getArgumentType returns by reference a string describing a single parameter type of a method.
//
// It panics if method_getArgumentType is unavailable at run time;
// use [TryMethod_getArgumentType] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/ObjectiveC/method_getArgumentType(_:_:_:_:)
func Method_getArgumentType(m Method, index uint32, dst *byte, dst_len uintptr) {
	if callErr := TryMethod_getArgumentType(m, index, dst, dst_len); callErr != nil {
		panic(callErr)
	}
}

var _method_getDescriptionSymbol uintptr
var _method_getDescriptionErr error

// TryMethod_getDescription is like [Method_getDescription] but returns an error
// instead of panicking if method_getDescription is unavailable at run time.
func TryMethod_getDescription(m Method) (*Objc_method_description, error) {
	if _method_getDescriptionSymbol == 0 {
		return nil, symbolCallError("method_getDescription", "10.5", _method_getDescriptionErr)
	}
	_r1 := appleffi.Call1(_method_getDescriptionSymbol, uintptr(m))
	return *(*(*Objc_method_description))(unsafe.Pointer(&_r1)), nil
}

// Method_getDescription returns a method description structure for a specified method.
//
// It panics if method_getDescription is unavailable at run time;
// use [TryMethod_getDescription] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/ObjectiveC/method_getDescription(_:)
func Method_getDescription(m Method) *Objc_method_description {
	result, callErr := TryMethod_getDescription(m)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _method_getImplementation func(m Method) IMP
var _method_getImplementationErr error

// TryMethod_getImplementation is like [Method_getImplementation] but returns an error
// instead of panicking if method_getImplementation is unavailable at run time.
func TryMethod_getImplementation(m Method) (IMP, error) {
	if _method_getImplementation == nil {
		return nil, symbolCallError("method_getImplementation", "10.5", _method_getImplementationErr)
	}
	return _method_getImplementation(m), nil
}

// Method_getImplementation returns the implementation of a method.
//
// It panics if method_getImplementation is unavailable at run time;
// use [TryMethod_getImplementation] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/ObjectiveC/method_getImplementation(_:)
func Method_getImplementation(m Method) IMP {
	result, callErr := TryMethod_getImplementation(m)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _method_getNameSymbol uintptr
var _method_getNameErr error

// TryMethod_getName is like [Method_getName] but returns an error
// instead of panicking if method_getName is unavailable at run time.
func TryMethod_getName(m Method) (SEL, error) {
	if _method_getNameSymbol == 0 {
		return *new(SEL), symbolCallError("method_getName", "10.5", _method_getNameErr)
	}
	_r1 := appleffi.Call1(_method_getNameSymbol, uintptr(m))
	return SEL(_r1), nil
}

// Method_getName returns the name of a method.
//
// It panics if method_getName is unavailable at run time;
// use [TryMethod_getName] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/ObjectiveC/method_getName(_:)
func Method_getName(m Method) SEL {
	result, callErr := TryMethod_getName(m)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _method_getNumberOfArgumentsSymbol uintptr
var _method_getNumberOfArgumentsErr error

// TryMethod_getNumberOfArguments is like [Method_getNumberOfArguments] but returns an error
// instead of panicking if method_getNumberOfArguments is unavailable at run time.
func TryMethod_getNumberOfArguments(m Method) (uint32, error) {
	if _method_getNumberOfArgumentsSymbol == 0 {
		return 0, symbolCallError("method_getNumberOfArguments", "10.0", _method_getNumberOfArgumentsErr)
	}
	_r1 := appleffi.Call1(_method_getNumberOfArgumentsSymbol, uintptr(m))
	return uint32(_r1), nil
}

// Method_getNumberOfArguments returns the number of arguments accepted by a method.
//
// It panics if method_getNumberOfArguments is unavailable at run time;
// use [TryMethod_getNumberOfArguments] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/ObjectiveC/method_getNumberOfArguments(_:)
func Method_getNumberOfArguments(m Method) uint32 {
	result, callErr := TryMethod_getNumberOfArguments(m)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _method_getReturnTypeSymbol uintptr
var _method_getReturnTypeErr error

// TryMethod_getReturnType is like [Method_getReturnType] but returns an error
// instead of panicking if method_getReturnType is unavailable at run time.
func TryMethod_getReturnType(m Method, dst *byte, dst_len uintptr) error {
	if _method_getReturnTypeSymbol == 0 {
		return symbolCallError("method_getReturnType", "10.5", _method_getReturnTypeErr)
	}
	appleffi.Call3(_method_getReturnTypeSymbol, uintptr(m), uintptr(unsafe.Pointer(dst)), dst_len)
	return nil
}

// Method_getReturnType returns by reference a string describing a method’s return type.
//
// It panics if method_getReturnType is unavailable at run time;
// use [TryMethod_getReturnType] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/ObjectiveC/method_getReturnType(_:_:_:)
func Method_getReturnType(m Method, dst *byte, dst_len uintptr) {
	if callErr := TryMethod_getReturnType(m, dst, dst_len); callErr != nil {
		panic(callErr)
	}
}

var _method_getTypeEncodingSymbol uintptr
var _method_getTypeEncodingErr error

// TryMethod_getTypeEncoding is like [Method_getTypeEncoding] but returns an error
// instead of panicking if method_getTypeEncoding is unavailable at run time.
func TryMethod_getTypeEncoding(m Method) (*byte, error) {
	if _method_getTypeEncodingSymbol == 0 {
		return nil, symbolCallError("method_getTypeEncoding", "10.5", _method_getTypeEncodingErr)
	}
	_r1 := appleffi.Call1(_method_getTypeEncodingSymbol, uintptr(m))
	return *(*(*byte))(unsafe.Pointer(&_r1)), nil
}

// Method_getTypeEncoding returns a string describing a method’s parameter and return types.
//
// It panics if method_getTypeEncoding is unavailable at run time;
// use [TryMethod_getTypeEncoding] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/ObjectiveC/method_getTypeEncoding(_:)
func Method_getTypeEncoding(m Method) *byte {
	result, callErr := TryMethod_getTypeEncoding(m)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _method_setImplementation func(m Method, imp IMP) IMP
var _method_setImplementationErr error

// TryMethod_setImplementation is like [Method_setImplementation] but returns an error
// instead of panicking if method_setImplementation is unavailable at run time.
func TryMethod_setImplementation(m Method, imp IMP) (IMP, error) {
	if _method_setImplementation == nil {
		return nil, symbolCallError("method_setImplementation", "10.5", _method_setImplementationErr)
	}
	return _method_setImplementation(m, imp), nil
}

// Method_setImplementation sets the implementation of a method.
//
// It panics if method_setImplementation is unavailable at run time;
// use [TryMethod_setImplementation] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/ObjectiveC/method_setImplementation(_:_:)
func Method_setImplementation(m Method, imp IMP) IMP {
	result, callErr := TryMethod_setImplementation(m, imp)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _objc_addExceptionHandlerSymbol uintptr
var _objc_addExceptionHandlerErr error

// TryObjc_addExceptionHandler is like [Objc_addExceptionHandler] but returns an error
// instead of panicking if objc_addExceptionHandler is unavailable at run time.
func TryObjc_addExceptionHandler(fn unsafe.Pointer, context unsafe.Pointer) (uintptr, error) {
	if _objc_addExceptionHandlerSymbol == 0 {
		return 0, symbolCallError("objc_addExceptionHandler", "10.5", _objc_addExceptionHandlerErr)
	}
	_r1 := appleffi.Call2(_objc_addExceptionHandlerSymbol, uintptr(fn), uintptr(context))
	return _r1, nil
}

// Objc_addExceptionHandler.
//
// It panics if objc_addExceptionHandler is unavailable at run time;
// use [TryObjc_addExceptionHandler] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/ObjectiveC/objc_addExceptionHandler(_:_:)
func Objc_addExceptionHandler(fn unsafe.Pointer, context unsafe.Pointer) uintptr {
	result, callErr := TryObjc_addExceptionHandler(fn, context)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _objc_addLoadImageFuncSymbol uintptr
var _objc_addLoadImageFuncErr error

// TryObjc_addLoadImageFunc is like [Objc_addLoadImageFunc] but returns an error
// instead of panicking if objc_addLoadImageFunc is unavailable at run time.
func TryObjc_addLoadImageFunc(func_ unsafe.Pointer) error {
	if _objc_addLoadImageFuncSymbol == 0 {
		return symbolCallError("objc_addLoadImageFunc", "10.15", _objc_addLoadImageFuncErr)
	}
	appleffi.Call1(_objc_addLoadImageFuncSymbol, uintptr(func_))
	return nil
}

// Objc_addLoadImageFunc.
//
// It panics if objc_addLoadImageFunc is unavailable at run time;
// use [TryObjc_addLoadImageFunc] to get an error instead.
//
// Introduced in macOS 10.15.
//
// See: https://developer.apple.com/documentation/ObjectiveC/objc_addLoadImageFunc(_:)
func Objc_addLoadImageFunc(func_ unsafe.Pointer) {
	if callErr := TryObjc_addLoadImageFunc(func_); callErr != nil {
		panic(callErr)
	}
}

var _objc_allocateClassPair func(superclass objc.Class, name string, extraBytes uintptr) objc.Class
var _objc_allocateClassPairErr error

// TryObjc_allocateClassPair is like [Objc_allocateClassPair] but returns an error
// instead of panicking if objc_allocateClassPair is unavailable at run time.
func TryObjc_allocateClassPair(superclass objc.Class, name string, extraBytes uintptr) (objc.Class, error) {
	if _objc_allocateClassPair == nil {
		return 0, symbolCallError("objc_allocateClassPair", "10.5", _objc_allocateClassPairErr)
	}
	return _objc_allocateClassPair(superclass, name, extraBytes), nil
}

// Objc_allocateClassPair creates a new class and metaclass.
//
// It panics if objc_allocateClassPair is unavailable at run time;
// use [TryObjc_allocateClassPair] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/ObjectiveC/objc_allocateClassPair(_:_:_:)
func Objc_allocateClassPair(superclass objc.Class, name string, extraBytes uintptr) objc.Class {
	result, callErr := TryObjc_allocateClassPair(superclass, name, extraBytes)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _objc_allocateProtocol func(name string) *Protocol
var _objc_allocateProtocolErr error

// TryObjc_allocateProtocol is like [Objc_allocateProtocol] but returns an error
// instead of panicking if objc_allocateProtocol is unavailable at run time.
func TryObjc_allocateProtocol(name string) (*Protocol, error) {
	if _objc_allocateProtocol == nil {
		return nil, symbolCallError("objc_allocateProtocol", "10.7", _objc_allocateProtocolErr)
	}
	return _objc_allocateProtocol(name), nil
}

// Objc_allocateProtocol creates a new protocol instance.
//
// It panics if objc_allocateProtocol is unavailable at run time;
// use [TryObjc_allocateProtocol] to get an error instead.
//
// Introduced in macOS 10.7.
//
// See: https://developer.apple.com/documentation/ObjectiveC/objc_allocateProtocol(_:)
func Objc_allocateProtocol(name string) *Protocol {
	result, callErr := TryObjc_allocateProtocol(name)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _objc_begin_catch func(exc_buf unsafe.Pointer) Object
var _objc_begin_catchErr error

// TryObjc_begin_catch is like [Objc_begin_catch] but returns an error
// instead of panicking if objc_begin_catch is unavailable at run time.
func TryObjc_begin_catch(exc_buf unsafe.Pointer) (Object, error) {
	if _objc_begin_catch == nil {
		return *new(Object), symbolCallError("objc_begin_catch", "10.5", _objc_begin_catchErr)
	}
	return _objc_begin_catch(exc_buf), nil
}

// Objc_begin_catch.
//
// It panics if objc_begin_catch is unavailable at run time;
// use [TryObjc_begin_catch] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/ObjectiveC/objc_begin_catch(_:)
func Objc_begin_catch(exc_buf unsafe.Pointer) Object {
	result, callErr := TryObjc_begin_catch(exc_buf)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _objc_constructInstance func(cls objc.Class, bytes unsafe.Pointer) Object
var _objc_constructInstanceErr error

// TryObjc_constructInstance is like [Objc_constructInstance] but returns an error
// instead of panicking if objc_constructInstance is unavailable at run time.
func TryObjc_constructInstance(cls objc.Class, bytes unsafe.Pointer) (Object, error) {
	if _objc_constructInstance == nil {
		return *new(Object), symbolCallError("objc_constructInstance", "10.6", _objc_constructInstanceErr)
	}
	return _objc_constructInstance(cls, bytes), nil
}

// Objc_constructInstance creates an instance of a class at the specified location.
//
// It panics if objc_constructInstance is unavailable at run time;
// use [TryObjc_constructInstance] to get an error instead.
//
// Introduced in macOS 10.6.
//
// See: https://developer.apple.com/documentation/ObjectiveC/objc_constructInstance
func Objc_constructInstance(cls objc.Class, bytes unsafe.Pointer) Object {
	result, callErr := TryObjc_constructInstance(cls, bytes)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _objc_copyClassListSymbol uintptr
var _objc_copyClassListErr error

// TryObjc_copyClassList is like [Objc_copyClassList] but returns an error
// instead of panicking if objc_copyClassList is unavailable at run time.
func TryObjc_copyClassList(outCount *uint32) (objc.Class, error) {
	if _objc_copyClassListSymbol == 0 {
		return 0, symbolCallError("objc_copyClassList", "10.7", _objc_copyClassListErr)
	}
	_r1 := appleffi.Call1(_objc_copyClassListSymbol, uintptr(unsafe.Pointer(outCount)))
	return objc.Class(_r1), nil
}

// Objc_copyClassList creates and returns a list of pointers to all registered class definitions.
//
// It panics if objc_copyClassList is unavailable at run time;
// use [TryObjc_copyClassList] to get an error instead.
//
// Introduced in macOS 10.7.
//
// See: https://developer.apple.com/documentation/ObjectiveC/objc_copyClassList(_:)
func Objc_copyClassList(outCount *uint32) objc.Class {
	result, callErr := TryObjc_copyClassList(outCount)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _objc_copyClassNamesForImage func(image string, outCount *uint32) **byte
var _objc_copyClassNamesForImageErr error

// TryObjc_copyClassNamesForImage is like [Objc_copyClassNamesForImage] but returns an error
// instead of panicking if objc_copyClassNamesForImage is unavailable at run time.
func TryObjc_copyClassNamesForImage(image string, outCount *uint32) (**byte, error) {
	if _objc_copyClassNamesForImage == nil {
		return nil, symbolCallError("objc_copyClassNamesForImage", "10.5", _objc_copyClassNamesForImageErr)
	}
	return _objc_copyClassNamesForImage(image, outCount), nil
}

// Objc_copyClassNamesForImage returns the names of all the classes within a specified library or framework.
//
// It panics if objc_copyClassNamesForImage is unavailable at run time;
// use [TryObjc_copyClassNamesForImage] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/ObjectiveC/objc_copyClassNamesForImage(_:_:)
func Objc_copyClassNamesForImage(image string, outCount *uint32) **byte {
	result, callErr := TryObjc_copyClassNamesForImage(image, outCount)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _objc_copyImageNamesSymbol uintptr
var _objc_copyImageNamesErr error

// TryObjc_copyImageNames is like [Objc_copyImageNames] but returns an error
// instead of panicking if objc_copyImageNames is unavailable at run time.
func TryObjc_copyImageNames(outCount *uint32) (**byte, error) {
	if _objc_copyImageNamesSymbol == 0 {
		return nil, symbolCallError("objc_copyImageNames", "10.5", _objc_copyImageNamesErr)
	}
	_r1 := appleffi.Call1(_objc_copyImageNamesSymbol, uintptr(unsafe.Pointer(outCount)))
	return *(*(**byte))(unsafe.Pointer(&_r1)), nil
}

// Objc_copyImageNames returns the names of all the loaded Objective-C frameworks and dynamic libraries.
//
// It panics if objc_copyImageNames is unavailable at run time;
// use [TryObjc_copyImageNames] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/ObjectiveC/objc_copyImageNames(_:)
func Objc_copyImageNames(outCount *uint32) **byte {
	result, callErr := TryObjc_copyImageNames(outCount)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _objc_copyProtocolListSymbol uintptr
var _objc_copyProtocolListErr error

// TryObjc_copyProtocolList is like [Objc_copyProtocolList] but returns an error
// instead of panicking if objc_copyProtocolList is unavailable at run time.
func TryObjc_copyProtocolList(outCount *uint32) (**Protocol, error) {
	if _objc_copyProtocolListSymbol == 0 {
		return nil, symbolCallError("objc_copyProtocolList", "10.5", _objc_copyProtocolListErr)
	}
	_r1 := appleffi.Call1(_objc_copyProtocolListSymbol, uintptr(unsafe.Pointer(outCount)))
	return *(*(**Protocol))(unsafe.Pointer(&_r1)), nil
}

// Objc_copyProtocolList returns an array of all the protocols known to the runtime.
//
// It panics if objc_copyProtocolList is unavailable at run time;
// use [TryObjc_copyProtocolList] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/ObjectiveC/objc_copyProtocolList(_:)
func Objc_copyProtocolList(outCount *uint32) **Protocol {
	result, callErr := TryObjc_copyProtocolList(outCount)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _objc_destructInstance func(obj Object) unsafe.Pointer
var _objc_destructInstanceErr error

// TryObjc_destructInstance is like [Objc_destructInstance] but returns an error
// instead of panicking if objc_destructInstance is unavailable at run time.
func TryObjc_destructInstance(obj Object) (unsafe.Pointer, error) {
	if _objc_destructInstance == nil {
		return nil, symbolCallError("objc_destructInstance", "10.6", _objc_destructInstanceErr)
	}
	return _objc_destructInstance(obj), nil
}

// Objc_destructInstance destroys an instance of a class without freeing memory and removes any of its associated references.
//
// It panics if objc_destructInstance is unavailable at run time;
// use [TryObjc_destructInstance] to get an error instead.
//
// Introduced in macOS 10.6.
//
// See: https://developer.apple.com/documentation/ObjectiveC/objc_destructInstance
func Objc_destructInstance(obj Object) unsafe.Pointer {
	result, callErr := TryObjc_destructInstance(obj)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _objc_disposeClassPairSymbol uintptr
var _objc_disposeClassPairErr error

// TryObjc_disposeClassPair is like [Objc_disposeClassPair] but returns an error
// instead of panicking if objc_disposeClassPair is unavailable at run time.
func TryObjc_disposeClassPair(cls objc.Class) error {
	if _objc_disposeClassPairSymbol == 0 {
		return symbolCallError("objc_disposeClassPair", "10.5", _objc_disposeClassPairErr)
	}
	appleffi.Call1(_objc_disposeClassPairSymbol, uintptr(cls))
	return nil
}

// Objc_disposeClassPair destroys a class and its associated metaclass.
//
// It panics if objc_disposeClassPair is unavailable at run time;
// use [TryObjc_disposeClassPair] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/ObjectiveC/objc_disposeClassPair(_:)
func Objc_disposeClassPair(cls objc.Class) {
	if callErr := TryObjc_disposeClassPair(cls); callErr != nil {
		panic(callErr)
	}
}

var _objc_duplicateClass func(original objc.Class, name string, extraBytes uintptr) objc.Class
var _objc_duplicateClassErr error

// TryObjc_duplicateClass is like [Objc_duplicateClass] but returns an error
// instead of panicking if objc_duplicateClass is unavailable at run time.
func TryObjc_duplicateClass(original objc.Class, name string, extraBytes uintptr) (objc.Class, error) {
	if _objc_duplicateClass == nil {
		return 0, symbolCallError("objc_duplicateClass", "10.5", _objc_duplicateClassErr)
	}
	return _objc_duplicateClass(original, name, extraBytes), nil
}

// Objc_duplicateClass used by Foundation’s Key-Value Observing.
//
// It panics if objc_duplicateClass is unavailable at run time;
// use [TryObjc_duplicateClass] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/ObjectiveC/objc_duplicateClass(_:_:_:)
func Objc_duplicateClass(original objc.Class, name string, extraBytes uintptr) objc.Class {
	result, callErr := TryObjc_duplicateClass(original, name, extraBytes)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _objc_end_catchSymbol uintptr
var _objc_end_catchErr error

// TryObjc_end_catch is like [Objc_end_catch] but returns an error
// instead of panicking if objc_end_catch is unavailable at run time.
func TryObjc_end_catch() error {
	if _objc_end_catchSymbol == 0 {
		return symbolCallError("objc_end_catch", "10.5", _objc_end_catchErr)
	}
	appleffi.Call0(_objc_end_catchSymbol)
	return nil
}

// Objc_end_catch.
//
// It panics if objc_end_catch is unavailable at run time;
// use [TryObjc_end_catch] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/ObjectiveC/objc_end_catch()
func Objc_end_catch() {
	if callErr := TryObjc_end_catch(); callErr != nil {
		panic(callErr)
	}
}

var _objc_enumerateClasses func(image unsafe.Pointer, namePrefix string, conformingTo *Protocol, subclassing objc.Class, block func(uintptr, *bool))
var _objc_enumerateClassesErr error

// TryObjc_enumerateClasses is like [Objc_enumerateClasses] but returns an error
// instead of panicking if objc_enumerateClasses is unavailable at run time.
func TryObjc_enumerateClasses(image unsafe.Pointer, namePrefix string, conformingTo *Protocol, subclassing objc.Class, block func(uintptr, *bool)) error {
	if _objc_enumerateClasses == nil {
		return symbolCallError("objc_enumerateClasses", "13.0", _objc_enumerateClassesErr)
	}
	_objc_enumerateClasses(image, namePrefix, conformingTo, subclassing, block)
	return nil
}

// Objc_enumerateClasses.
//
// It panics if objc_enumerateClasses is unavailable at run time;
// use [TryObjc_enumerateClasses] to get an error instead.
//
// Introduced in macOS 13.0.
//
// See: https://developer.apple.com/documentation/ObjectiveC/objc_enumerateClasses
func Objc_enumerateClasses(image unsafe.Pointer, namePrefix string, conformingTo *Protocol, subclassing objc.Class, block func(uintptr, *bool)) {
	if callErr := TryObjc_enumerateClasses(image, namePrefix, conformingTo, subclassing, block); callErr != nil {
		panic(callErr)
	}
}

var _objc_enumerationMutation func(obj Object)
var _objc_enumerationMutationErr error

// TryObjc_enumerationMutation is like [Objc_enumerationMutation] but returns an error
// instead of panicking if objc_enumerationMutation is unavailable at run time.
func TryObjc_enumerationMutation(obj Object) error {
	if _objc_enumerationMutation == nil {
		return symbolCallError("objc_enumerationMutation", "10.5", _objc_enumerationMutationErr)
	}
	_objc_enumerationMutation(obj)
	return nil
}

// Objc_enumerationMutation inserted by the compiler when a mutation is detected during a foreach iteration.
//
// It panics if objc_enumerationMutation is unavailable at run time;
// use [TryObjc_enumerationMutation] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/ObjectiveC/objc_enumerationMutation(_:)
func Objc_enumerationMutation(obj Object) {
	if callErr := TryObjc_enumerationMutation(obj); callErr != nil {
		panic(callErr)
	}
}

var _objc_exception_rethrowSymbol uintptr
var _objc_exception_rethrowErr error

// TryObjc_exception_rethrow is like [Objc_exception_rethrow] but returns an error
// instead of panicking if objc_exception_rethrow is unavailable at run time.
func TryObjc_exception_rethrow() error {
	if _objc_exception_rethrowSymbol == 0 {
		return symbolCallError("objc_exception_rethrow", "10.5", _objc_exception_rethrowErr)
	}
	appleffi.Call0(_objc_exception_rethrowSymbol)
	return nil
}

// Objc_exception_rethrow.
//
// It panics if objc_exception_rethrow is unavailable at run time;
// use [TryObjc_exception_rethrow] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/ObjectiveC/objc_exception_rethrow()
func Objc_exception_rethrow() {
	if callErr := TryObjc_exception_rethrow(); callErr != nil {
		panic(callErr)
	}
}

var _objc_exception_throw func(exception Object)
var _objc_exception_throwErr error

// TryObjc_exception_throw is like [Objc_exception_throw] but returns an error
// instead of panicking if objc_exception_throw is unavailable at run time.
func TryObjc_exception_throw(exception Object) error {
	if _objc_exception_throw == nil {
		return symbolCallError("objc_exception_throw", "10.5", _objc_exception_throwErr)
	}
	_objc_exception_throw(exception)
	return nil
}

// Objc_exception_throw throw a runtime exception.
//
// It panics if objc_exception_throw is unavailable at run time;
// use [TryObjc_exception_throw] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/ObjectiveC/objc_exception_throw(_:)
func Objc_exception_throw(exception Object) {
	if callErr := TryObjc_exception_throw(exception); callErr != nil {
		panic(callErr)
	}
}

var _objc_getAssociatedObject func(object Object, key unsafe.Pointer) Object
var _objc_getAssociatedObjectErr error

// TryObjc_getAssociatedObject is like [Objc_getAssociatedObject] but returns an error
// instead of panicking if objc_getAssociatedObject is unavailable at run time.
func TryObjc_getAssociatedObject(object Object, key unsafe.Pointer) (Object, error) {
	if _objc_getAssociatedObject == nil {
		return *new(Object), symbolCallError("objc_getAssociatedObject", "10.6", _objc_getAssociatedObjectErr)
	}
	return _objc_getAssociatedObject(object, key), nil
}

// Objc_getAssociatedObject returns the value associated with a given object for a given key.
//
// It panics if objc_getAssociatedObject is unavailable at run time;
// use [TryObjc_getAssociatedObject] to get an error instead.
//
// Introduced in macOS 10.6.
//
// See: https://developer.apple.com/documentation/ObjectiveC/objc_getAssociatedObject(_:_:)
func Objc_getAssociatedObject(object Object, key unsafe.Pointer) Object {
	result, callErr := TryObjc_getAssociatedObject(object, key)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _objc_getClass func(name string) Object
var _objc_getClassErr error

// TryObjc_getClass is like [Objc_getClass] but returns an error
// instead of panicking if objc_getClass is unavailable at run time.
func TryObjc_getClass(name string) (Object, error) {
	if _objc_getClass == nil {
		return *new(Object), symbolCallError("objc_getClass", "10.0", _objc_getClassErr)
	}
	return _objc_getClass(name), nil
}

// Objc_getClass returns the class definition of a specified class.
//
// It panics if objc_getClass is unavailable at run time;
// use [TryObjc_getClass] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/ObjectiveC/objc_getClass(_:)
func Objc_getClass(name string) Object {
	result, callErr := TryObjc_getClass(name)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _objc_getClassListSymbol uintptr
var _objc_getClassListErr error

// TryObjc_getClassList is like [Objc_getClassList] but returns an error
// instead of panicking if objc_getClassList is unavailable at run time.
func TryObjc_getClassList(buffer objc.Class, bufferCount int32) (int32, error) {
	if _objc_getClassListSymbol == 0 {
		return 0, symbolCallError("objc_getClassList", "10.0", _objc_getClassListErr)
	}
	_r1 := appleffi.Call2(_objc_getClassListSymbol, uintptr(buffer), uintptr(bufferCount))
	return int32(_r1), nil
}

// Objc_getClassList obtains the list of registered class definitions.
//
// It panics if objc_getClassList is unavailable at run time;
// use [TryObjc_getClassList] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/ObjectiveC/objc_getClassList(_:_:)
func Objc_getClassList(buffer objc.Class, bufferCount int32) int32 {
	result, callErr := TryObjc_getClassList(buffer, bufferCount)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _objc_getFutureClass func(name string) objc.Class
var _objc_getFutureClassErr error

// TryObjc_getFutureClass is like [Objc_getFutureClass] but returns an error
// instead of panicking if objc_getFutureClass is unavailable at run time.
func TryObjc_getFutureClass(name string) (objc.Class, error) {
	if _objc_getFutureClass == nil {
		return 0, symbolCallError("objc_getFutureClass", "10.5", _objc_getFutureClassErr)
	}
	return _objc_getFutureClass(name), nil
}

// Objc_getFutureClass used by CoreFoundation’s toll-free bridging.
//
// It panics if objc_getFutureClass is unavailable at run time;
// use [TryObjc_getFutureClass] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/ObjectiveC/objc_getFutureClass
func Objc_getFutureClass(name string) objc.Class {
	result, callErr := TryObjc_getFutureClass(name)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _objc_getMetaClass func(name string) Object
var _objc_getMetaClassErr error

// TryObjc_getMetaClass is like [Objc_getMetaClass] but returns an error
// instead of panicking if objc_getMetaClass is unavailable at run time.
func TryObjc_getMetaClass(name string) (Object, error) {
	if _objc_getMetaClass == nil {
		return *new(Object), symbolCallError("objc_getMetaClass", "10.0", _objc_getMetaClassErr)
	}
	return _objc_getMetaClass(name), nil
}

// Objc_getMetaClass returns the metaclass definition of a specified class.
//
// It panics if objc_getMetaClass is unavailable at run time;
// use [TryObjc_getMetaClass] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/ObjectiveC/objc_getMetaClass(_:)
func Objc_getMetaClass(name string) Object {
	result, callErr := TryObjc_getMetaClass(name)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _objc_getProtocol func(name string) *Protocol
var _objc_getProtocolErr error

// TryObjc_getProtocol is like [Objc_getProtocol] but returns an error
// instead of panicking if objc_getProtocol is unavailable at run time.
func TryObjc_getProtocol(name string) (*Protocol, error) {
	if _objc_getProtocol == nil {
		return nil, symbolCallError("objc_getProtocol", "10.5", _objc_getProtocolErr)
	}
	return _objc_getProtocol(name), nil
}

// Objc_getProtocol returns a specified protocol.
//
// It panics if objc_getProtocol is unavailable at run time;
// use [TryObjc_getProtocol] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/ObjectiveC/objc_getProtocol(_:)
func Objc_getProtocol(name string) *Protocol {
	result, callErr := TryObjc_getProtocol(name)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _objc_getRequiredClass func(name string) objc.Class
var _objc_getRequiredClassErr error

// TryObjc_getRequiredClass is like [Objc_getRequiredClass] but returns an error
// instead of panicking if objc_getRequiredClass is unavailable at run time.
func TryObjc_getRequiredClass(name string) (objc.Class, error) {
	if _objc_getRequiredClass == nil {
		return 0, symbolCallError("objc_getRequiredClass", "10.0", _objc_getRequiredClassErr)
	}
	return _objc_getRequiredClass(name), nil
}

// Objc_getRequiredClass returns the class definition of a specified class.
//
// It panics if objc_getRequiredClass is unavailable at run time;
// use [TryObjc_getRequiredClass] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/ObjectiveC/objc_getRequiredClass(_:)
func Objc_getRequiredClass(name string) objc.Class {
	result, callErr := TryObjc_getRequiredClass(name)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _objc_loadWeak func(location objc.ID) Object
var _objc_loadWeakErr error

// TryObjc_loadWeak is like [Objc_loadWeak] but returns an error
// instead of panicking if objc_loadWeak is unavailable at run time.
func TryObjc_loadWeak(location objc.ID) (Object, error) {
	if _objc_loadWeak == nil {
		return *new(Object), symbolCallError("objc_loadWeak", "10.7", _objc_loadWeakErr)
	}
	return _objc_loadWeak(location), nil
}

// Objc_loadWeak loads the object referenced by a weak pointer and returns it.
//
// It panics if objc_loadWeak is unavailable at run time;
// use [TryObjc_loadWeak] to get an error instead.
//
// Introduced in macOS 10.7.
//
// See: https://developer.apple.com/documentation/ObjectiveC/objc_loadWeak(_:)
func Objc_loadWeak(location objc.ID) Object {
	result, callErr := TryObjc_loadWeak(location)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _objc_lookUpClass func(name string) objc.Class
var _objc_lookUpClassErr error

// TryObjc_lookUpClass is like [Objc_lookUpClass] but returns an error
// instead of panicking if objc_lookUpClass is unavailable at run time.
func TryObjc_lookUpClass(name string) (objc.Class, error) {
	if _objc_lookUpClass == nil {
		return 0, symbolCallError("objc_lookUpClass", "10.0", _objc_lookUpClassErr)
	}
	return _objc_lookUpClass(name), nil
}

// Objc_lookUpClass returns the class definition of a specified class.
//
// It panics if objc_lookUpClass is unavailable at run time;
// use [TryObjc_lookUpClass] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/ObjectiveC/objc_lookUpClass(_:)
func Objc_lookUpClass(name string) objc.Class {
	result, callErr := TryObjc_lookUpClass(name)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _objc_registerClassPairSymbol uintptr
var _objc_registerClassPairErr error

// TryObjc_registerClassPair is like [Objc_registerClassPair] but returns an error
// instead of panicking if objc_registerClassPair is unavailable at run time.
func TryObjc_registerClassPair(cls objc.Class) error {
	if _objc_registerClassPairSymbol == 0 {
		return symbolCallError("objc_registerClassPair", "10.5", _objc_registerClassPairErr)
	}
	appleffi.Call1(_objc_registerClassPairSymbol, uintptr(cls))
	return nil
}

// Objc_registerClassPair registers a class that was allocated using objc_allocateClassPair(_:_:_:).
//
// It panics if objc_registerClassPair is unavailable at run time;
// use [TryObjc_registerClassPair] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/ObjectiveC/objc_registerClassPair(_:)
func Objc_registerClassPair(cls objc.Class) {
	if callErr := TryObjc_registerClassPair(cls); callErr != nil {
		panic(callErr)
	}
}

var _objc_registerProtocolSymbol uintptr
var _objc_registerProtocolErr error

// TryObjc_registerProtocol is like [Objc_registerProtocol] but returns an error
// instead of panicking if objc_registerProtocol is unavailable at run time.
func TryObjc_registerProtocol(proto *Protocol) error {
	if _objc_registerProtocolSymbol == 0 {
		return symbolCallError("objc_registerProtocol", "10.7", _objc_registerProtocolErr)
	}
	appleffi.Call1(_objc_registerProtocolSymbol, uintptr(unsafe.Pointer(proto)))
	return nil
}

// Objc_registerProtocol registers a newly created protocol with the Objective-C runtime.
//
// It panics if objc_registerProtocol is unavailable at run time;
// use [TryObjc_registerProtocol] to get an error instead.
//
// Introduced in macOS 10.7.
//
// See: https://developer.apple.com/documentation/ObjectiveC/objc_registerProtocol(_:)
func Objc_registerProtocol(proto *Protocol) {
	if callErr := TryObjc_registerProtocol(proto); callErr != nil {
		panic(callErr)
	}
}

var _objc_removeAssociatedObjects func(object Object)
var _objc_removeAssociatedObjectsErr error

// TryObjc_removeAssociatedObjects is like [Objc_removeAssociatedObjects] but returns an error
// instead of panicking if objc_removeAssociatedObjects is unavailable at run time.
func TryObjc_removeAssociatedObjects(object Object) error {
	if _objc_removeAssociatedObjects == nil {
		return symbolCallError("objc_removeAssociatedObjects", "10.6", _objc_removeAssociatedObjectsErr)
	}
	_objc_removeAssociatedObjects(object)
	return nil
}

// Objc_removeAssociatedObjects removes all associations for a given object.
//
// It panics if objc_removeAssociatedObjects is unavailable at run time;
// use [TryObjc_removeAssociatedObjects] to get an error instead.
//
// Introduced in macOS 10.6.
//
// See: https://developer.apple.com/documentation/ObjectiveC/objc_removeAssociatedObjects(_:)
func Objc_removeAssociatedObjects(object Object) {
	if callErr := TryObjc_removeAssociatedObjects(object); callErr != nil {
		panic(callErr)
	}
}

var _objc_removeExceptionHandlerSymbol uintptr
var _objc_removeExceptionHandlerErr error

// TryObjc_removeExceptionHandler is like [Objc_removeExceptionHandler] but returns an error
// instead of panicking if objc_removeExceptionHandler is unavailable at run time.
func TryObjc_removeExceptionHandler(token uintptr) error {
	if _objc_removeExceptionHandlerSymbol == 0 {
		return symbolCallError("objc_removeExceptionHandler", "10.5", _objc_removeExceptionHandlerErr)
	}
	appleffi.Call1(_objc_removeExceptionHandlerSymbol, token)
	return nil
}

// Objc_removeExceptionHandler.
//
// It panics if objc_removeExceptionHandler is unavailable at run time;
// use [TryObjc_removeExceptionHandler] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/ObjectiveC/objc_removeExceptionHandler(_:)
func Objc_removeExceptionHandler(token uintptr) {
	if callErr := TryObjc_removeExceptionHandler(token); callErr != nil {
		panic(callErr)
	}
}

var _objc_setAssociatedObject func(object Object, key unsafe.Pointer, value Object, policy Objc_AssociationPolicy)
var _objc_setAssociatedObjectErr error

// TryObjc_setAssociatedObject is like [Objc_setAssociatedObject] but returns an error
// instead of panicking if objc_setAssociatedObject is unavailable at run time.
func TryObjc_setAssociatedObject(object Object, key unsafe.Pointer, value Object, policy Objc_AssociationPolicy) error {
	if _objc_setAssociatedObject == nil {
		return symbolCallError("objc_setAssociatedObject", "10.6", _objc_setAssociatedObjectErr)
	}
	_objc_setAssociatedObject(object, key, value, policy)
	return nil
}

// Objc_setAssociatedObject sets an associated value for a given object using a given key and association policy.
//
// It panics if objc_setAssociatedObject is unavailable at run time;
// use [TryObjc_setAssociatedObject] to get an error instead.
//
// Introduced in macOS 10.6.
//
// See: https://developer.apple.com/documentation/ObjectiveC/objc_setAssociatedObject(_:_:_:_:)
func Objc_setAssociatedObject(object Object, key unsafe.Pointer, value Object, policy Objc_AssociationPolicy) {
	if callErr := TryObjc_setAssociatedObject(object, key, value, policy); callErr != nil {
		panic(callErr)
	}
}

var _objc_setEnumerationMutationHandler func(handler func(Object))
var _objc_setEnumerationMutationHandlerErr error

// TryObjc_setEnumerationMutationHandler is like [Objc_setEnumerationMutationHandler] but returns an error
// instead of panicking if objc_setEnumerationMutationHandler is unavailable at run time.
func TryObjc_setEnumerationMutationHandler(handler func(Object)) error {
	if _objc_setEnumerationMutationHandler == nil {
		return symbolCallError("objc_setEnumerationMutationHandler", "10.5", _objc_setEnumerationMutationHandlerErr)
	}
	_objc_setEnumerationMutationHandler(handler)
	return nil
}

// Objc_setEnumerationMutationHandler sets the current mutation handler.
//
// It panics if objc_setEnumerationMutationHandler is unavailable at run time;
// use [TryObjc_setEnumerationMutationHandler] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/ObjectiveC/objc_setEnumerationMutationHandler(_:)
func Objc_setEnumerationMutationHandler(handler func(Object)) {
	if callErr := TryObjc_setEnumerationMutationHandler(handler); callErr != nil {
		panic(callErr)
	}
}

var _objc_setExceptionMatcherSymbol uintptr
var _objc_setExceptionMatcherErr error

// TryObjc_setExceptionMatcher is like [Objc_setExceptionMatcher] but returns an error
// instead of panicking if objc_setExceptionMatcher is unavailable at run time.
func TryObjc_setExceptionMatcher(fn unsafe.Pointer) (unsafe.Pointer, error) {
	if _objc_setExceptionMatcherSymbol == 0 {
		return nil, symbolCallError("objc_setExceptionMatcher", "10.5", _objc_setExceptionMatcherErr)
	}
	_r1 := appleffi.Call1(_objc_setExceptionMatcherSymbol, uintptr(fn))
	return *(*unsafe.Pointer)(unsafe.Pointer(&_r1)), nil
}

// Objc_setExceptionMatcher.
//
// It panics if objc_setExceptionMatcher is unavailable at run time;
// use [TryObjc_setExceptionMatcher] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/ObjectiveC/objc_setExceptionMatcher(_:)
func Objc_setExceptionMatcher(fn unsafe.Pointer) unsafe.Pointer {
	result, callErr := TryObjc_setExceptionMatcher(fn)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _objc_setExceptionPreprocessorSymbol uintptr
var _objc_setExceptionPreprocessorErr error

// TryObjc_setExceptionPreprocessor is like [Objc_setExceptionPreprocessor] but returns an error
// instead of panicking if objc_setExceptionPreprocessor is unavailable at run time.
func TryObjc_setExceptionPreprocessor(fn unsafe.Pointer) (unsafe.Pointer, error) {
	if _objc_setExceptionPreprocessorSymbol == 0 {
		return nil, symbolCallError("objc_setExceptionPreprocessor", "10.5", _objc_setExceptionPreprocessorErr)
	}
	_r1 := appleffi.Call1(_objc_setExceptionPreprocessorSymbol, uintptr(fn))
	return *(*unsafe.Pointer)(unsafe.Pointer(&_r1)), nil
}

// Objc_setExceptionPreprocessor.
//
// It panics if objc_setExceptionPreprocessor is unavailable at run time;
// use [TryObjc_setExceptionPreprocessor] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/ObjectiveC/objc_setExceptionPreprocessor(_:)
func Objc_setExceptionPreprocessor(fn unsafe.Pointer) unsafe.Pointer {
	result, callErr := TryObjc_setExceptionPreprocessor(fn)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _objc_setForwardHandlerSymbol uintptr
var _objc_setForwardHandlerErr error

// TryObjc_setForwardHandler is like [Objc_setForwardHandler] but returns an error
// instead of panicking if objc_setForwardHandler is unavailable at run time.
func TryObjc_setForwardHandler(fwd unsafe.Pointer, fwd_stret unsafe.Pointer) error {
	if _objc_setForwardHandlerSymbol == 0 {
		return symbolCallError("objc_setForwardHandler", "10.5", _objc_setForwardHandlerErr)
	}
	appleffi.Call2(_objc_setForwardHandlerSymbol, uintptr(fwd), uintptr(fwd_stret))
	return nil
}

// Objc_setForwardHandler set the function to be called by objc_msgForward.
//
// It panics if objc_setForwardHandler is unavailable at run time;
// use [TryObjc_setForwardHandler] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/ObjectiveC/objc_setForwardHandler(_:_:)
func Objc_setForwardHandler(fwd unsafe.Pointer, fwd_stret unsafe.Pointer) {
	if callErr := TryObjc_setForwardHandler(fwd, fwd_stret); callErr != nil {
		panic(callErr)
	}
}

var _objc_setHook_getClassSymbol uintptr
var _objc_setHook_getClassErr error

// TryObjc_setHook_getClass is like [Objc_setHook_getClass] but returns an error
// instead of panicking if objc_setHook_getClass is unavailable at run time.
func TryObjc_setHook_getClass(newValue unsafe.Pointer, outOldValue *Objc_hook_getClass) error {
	if _objc_setHook_getClassSymbol == 0 {
		return symbolCallError("objc_setHook_getClass", "10.14.4", _objc_setHook_getClassErr)
	}
	appleffi.Call2(_objc_setHook_getClassSymbol, uintptr(newValue), uintptr(unsafe.Pointer(outOldValue)))
	return nil
}

// Objc_setHook_getClass.
//
// It panics if objc_setHook_getClass is unavailable at run time;
// use [TryObjc_setHook_getClass] to get an error instead.
//
// Introduced in macOS 10.14.4.
//
// See: https://developer.apple.com/documentation/ObjectiveC/objc_setHook_getClass(_:_:)
func Objc_setHook_getClass(newValue unsafe.Pointer, outOldValue *Objc_hook_getClass) {
	if callErr := TryObjc_setHook_getClass(newValue, outOldValue); callErr != nil {
		panic(callErr)
	}
}

var _objc_setHook_getImageNameSymbol uintptr
var _objc_setHook_getImageNameErr error

// TryObjc_setHook_getImageName is like [Objc_setHook_getImageName] but returns an error
// instead of panicking if objc_setHook_getImageName is unavailable at run time.
func TryObjc_setHook_getImageName(newValue unsafe.Pointer, outOldValue *Objc_hook_getImageName) error {
	if _objc_setHook_getImageNameSymbol == 0 {
		return symbolCallError("objc_setHook_getImageName", "10.14", _objc_setHook_getImageNameErr)
	}
	appleffi.Call2(_objc_setHook_getImageNameSymbol, uintptr(newValue), uintptr(unsafe.Pointer(outOldValue)))
	return nil
}

// Objc_setHook_getImageName.
//
// It panics if objc_setHook_getImageName is unavailable at run time;
// use [TryObjc_setHook_getImageName] to get an error instead.
//
// Introduced in macOS 10.14.
//
// See: https://developer.apple.com/documentation/ObjectiveC/objc_setHook_getImageName(_:_:)
func Objc_setHook_getImageName(newValue unsafe.Pointer, outOldValue *Objc_hook_getImageName) {
	if callErr := TryObjc_setHook_getImageName(newValue, outOldValue); callErr != nil {
		panic(callErr)
	}
}

var _objc_setHook_lazyClassNamerSymbol uintptr
var _objc_setHook_lazyClassNamerErr error

// TryObjc_setHook_lazyClassNamer is like [Objc_setHook_lazyClassNamer] but returns an error
// instead of panicking if objc_setHook_lazyClassNamer is unavailable at run time.
func TryObjc_setHook_lazyClassNamer(newValue unsafe.Pointer, oldOutValue *Objc_hook_lazyClassNamer) error {
	if _objc_setHook_lazyClassNamerSymbol == 0 {
		return symbolCallError("objc_setHook_lazyClassNamer", "11.0", _objc_setHook_lazyClassNamerErr)
	}
	appleffi.Call2(_objc_setHook_lazyClassNamerSymbol, uintptr(newValue), uintptr(unsafe.Pointer(oldOutValue)))
	return nil
}

// Objc_setHook_lazyClassNamer.
//
// It panics if objc_setHook_lazyClassNamer is unavailable at run time;
// use [TryObjc_setHook_lazyClassNamer] to get an error instead.
//
// Introduced in macOS 11.0.
//
// See: https://developer.apple.com/documentation/ObjectiveC/objc_setHook_lazyClassNamer(_:_:)
func Objc_setHook_lazyClassNamer(newValue unsafe.Pointer, oldOutValue *Objc_hook_lazyClassNamer) {
	if callErr := TryObjc_setHook_lazyClassNamer(newValue, oldOutValue); callErr != nil {
		panic(callErr)
	}
}

var _objc_setUncaughtExceptionHandlerSymbol uintptr
var _objc_setUncaughtExceptionHandlerErr error

// TryObjc_setUncaughtExceptionHandler is like [Objc_setUncaughtExceptionHandler] but returns an error
// instead of panicking if objc_setUncaughtExceptionHandler is unavailable at run time.
func TryObjc_setUncaughtExceptionHandler(fn unsafe.Pointer) (unsafe.Pointer, error) {
	if _objc_setUncaughtExceptionHandlerSymbol == 0 {
		return nil, symbolCallError("objc_setUncaughtExceptionHandler", "10.5", _objc_setUncaughtExceptionHandlerErr)
	}
	_r1 := appleffi.Call1(_objc_setUncaughtExceptionHandlerSymbol, uintptr(fn))
	return *(*unsafe.Pointer)(unsafe.Pointer(&_r1)), nil
}

// Objc_setUncaughtExceptionHandler.
//
// It panics if objc_setUncaughtExceptionHandler is unavailable at run time;
// use [TryObjc_setUncaughtExceptionHandler] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/ObjectiveC/objc_setUncaughtExceptionHandler(_:)
func Objc_setUncaughtExceptionHandler(fn unsafe.Pointer) unsafe.Pointer {
	result, callErr := TryObjc_setUncaughtExceptionHandler(fn)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _objc_storeWeak func(location objc.ID, obj Object) Object
var _objc_storeWeakErr error

// TryObjc_storeWeak is like [Objc_storeWeak] but returns an error
// instead of panicking if objc_storeWeak is unavailable at run time.
func TryObjc_storeWeak(location objc.ID, obj Object) (Object, error) {
	if _objc_storeWeak == nil {
		return *new(Object), symbolCallError("objc_storeWeak", "10.7", _objc_storeWeakErr)
	}
	return _objc_storeWeak(location, obj), nil
}

// Objc_storeWeak stores a new value in a `__weak` variable.
//
// It panics if objc_storeWeak is unavailable at run time;
// use [TryObjc_storeWeak] to get an error instead.
//
// Introduced in macOS 10.7.
//
// See: https://developer.apple.com/documentation/ObjectiveC/objc_storeWeak(_:_:)
func Objc_storeWeak(location objc.ID, obj Object) Object {
	result, callErr := TryObjc_storeWeak(location, obj)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _objc_sync_enter func(obj Object) int32
var _objc_sync_enterErr error

// TryObjc_sync_enter is like [Objc_sync_enter] but returns an error
// instead of panicking if objc_sync_enter is unavailable at run time.
func TryObjc_sync_enter(obj Object) (int32, error) {
	if _objc_sync_enter == nil {
		return 0, symbolCallError("objc_sync_enter", "10.3", _objc_sync_enterErr)
	}
	return _objc_sync_enter(obj), nil
}

// Objc_sync_enter begin synchronizing on ‘obj’.
//
// It panics if objc_sync_enter is unavailable at run time;
// use [TryObjc_sync_enter] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/ObjectiveC/objc_sync_enter
func Objc_sync_enter(obj Object) int32 {
	result, callErr := TryObjc_sync_enter(obj)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _objc_sync_exit func(obj Object) int32
var _objc_sync_exitErr error

// TryObjc_sync_exit is like [Objc_sync_exit] but returns an error
// instead of panicking if objc_sync_exit is unavailable at run time.
func TryObjc_sync_exit(obj Object) (int32, error) {
	if _objc_sync_exit == nil {
		return 0, symbolCallError("objc_sync_exit", "10.3", _objc_sync_exitErr)
	}
	return _objc_sync_exit(obj), nil
}

// Objc_sync_exit end synchronizing on ‘obj’.
//
// It panics if objc_sync_exit is unavailable at run time;
// use [TryObjc_sync_exit] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/ObjectiveC/objc_sync_exit
func Objc_sync_exit(obj Object) int32 {
	result, callErr := TryObjc_sync_exit(obj)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _objc_terminateSymbol uintptr
var _objc_terminateErr error

// TryObjc_terminate is like [Objc_terminate] but returns an error
// instead of panicking if objc_terminate is unavailable at run time.
func TryObjc_terminate() error {
	if _objc_terminateSymbol == 0 {
		return symbolCallError("objc_terminate", "10.8", _objc_terminateErr)
	}
	appleffi.Call0(_objc_terminateSymbol)
	return nil
}

// Objc_terminate.
//
// It panics if objc_terminate is unavailable at run time;
// use [TryObjc_terminate] to get an error instead.
//
// Introduced in macOS 10.8.
//
// See: https://developer.apple.com/documentation/ObjectiveC/objc_terminate()
func Objc_terminate() {
	if callErr := TryObjc_terminate(); callErr != nil {
		panic(callErr)
	}
}

var _object_copy func(obj Object, size uintptr) Object
var _object_copyErr error

// TryObject_copy is like [Object_copy] but returns an error
// instead of panicking if object_copy is unavailable at run time.
func TryObject_copy(obj Object, size uintptr) (Object, error) {
	if _object_copy == nil {
		return *new(Object), symbolCallError("object_copy", "10.0", _object_copyErr)
	}
	return _object_copy(obj, size), nil
}

// Object_copy returns a copy of a given object.
//
// It panics if object_copy is unavailable at run time;
// use [TryObject_copy] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/ObjectiveC/object_copy
func Object_copy(obj Object, size uintptr) Object {
	result, callErr := TryObject_copy(obj, size)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _object_copyFromZone func(anObject Object, nBytes uintptr, zone unsafe.Pointer) Object
var _object_copyFromZoneErr error

// TryObject_copyFromZone is like [Object_copyFromZone] but returns an error
// instead of panicking if object_copyFromZone is unavailable at run time.
func TryObject_copyFromZone(anObject Object, nBytes uintptr, zone unsafe.Pointer) (Object, error) {
	if _object_copyFromZone == nil {
		return *new(Object), symbolCallError("object_copyFromZone", "10.0", _object_copyFromZoneErr)
	}
	return _object_copyFromZone(anObject, nBytes, zone), nil
}

// Object_copyFromZone.
//
// It panics if object_copyFromZone is unavailable at run time;
// use [TryObject_copyFromZone] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.5.
//
// See: https://developer.apple.com/documentation/ObjectiveC/object_copyFromZone
func Object_copyFromZone(anObject Object, nBytes uintptr, zone unsafe.Pointer) Object {
	result, callErr := TryObject_copyFromZone(anObject, nBytes, zone)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _object_dispose func(obj Object) Object
var _object_disposeErr error

// TryObject_dispose is like [Object_dispose] but returns an error
// instead of panicking if object_dispose is unavailable at run time.
func TryObject_dispose(obj Object) (Object, error) {
	if _object_dispose == nil {
		return *new(Object), symbolCallError("object_dispose", "10.0", _object_disposeErr)
	}
	return _object_dispose(obj), nil
}

// Object_dispose frees the memory occupied by a given object.
//
// It panics if object_dispose is unavailable at run time;
// use [TryObject_dispose] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/ObjectiveC/object_dispose
func Object_dispose(obj Object) Object {
	result, callErr := TryObject_dispose(obj)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _object_getClass func(obj Object) objc.Class
var _object_getClassErr error

// TryObject_getClass is like [Object_getClass] but returns an error
// instead of panicking if object_getClass is unavailable at run time.
func TryObject_getClass(obj Object) (objc.Class, error) {
	if _object_getClass == nil {
		return 0, symbolCallError("object_getClass", "10.5", _object_getClassErr)
	}
	return _object_getClass(obj), nil
}

// Object_getClass returns the class of an object.
//
// It panics if object_getClass is unavailable at run time;
// use [TryObject_getClass] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/ObjectiveC/object_getClass(_:)
func Object_getClass(obj Object) objc.Class {
	result, callErr := TryObject_getClass(obj)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _object_getClassName func(obj Object) *byte
var _object_getClassNameErr error

// TryObject_getClassName is like [Object_getClassName] but returns an error
// instead of panicking if object_getClassName is unavailable at run time.
func TryObject_getClassName(obj Object) (*byte, error) {
	if _object_getClassName == nil {
		return nil, symbolCallError("object_getClassName", "10.0", _object_getClassNameErr)
	}
	return _object_getClassName(obj), nil
}

// Object_getClassName returns the class name of a given object.
//
// It panics if object_getClassName is unavailable at run time;
// use [TryObject_getClassName] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/ObjectiveC/object_getClassName(_:)
func Object_getClassName(obj Object) *byte {
	result, callErr := TryObject_getClassName(obj)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _object_getIndexedIvars func(obj Object) unsafe.Pointer
var _object_getIndexedIvarsErr error

// TryObject_getIndexedIvars is like [Object_getIndexedIvars] but returns an error
// instead of panicking if object_getIndexedIvars is unavailable at run time.
func TryObject_getIndexedIvars(obj Object) (unsafe.Pointer, error) {
	if _object_getIndexedIvars == nil {
		return nil, symbolCallError("object_getIndexedIvars", "10.0", _object_getIndexedIvarsErr)
	}
	return _object_getIndexedIvars(obj), nil
}

// Object_getIndexedIvars returns a pointer to any extra bytes allocated with a instance given object.
//
// It panics if object_getIndexedIvars is unavailable at run time;
// use [TryObject_getIndexedIvars] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/ObjectiveC/object_getIndexedIvars(_:)
func Object_getIndexedIvars(obj Object) unsafe.Pointer {
	result, callErr := TryObject_getIndexedIvars(obj)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _object_getInstanceVariable func(obj Object, name string, outValue unsafe.Pointer) uintptr
var _object_getInstanceVariableErr error

// TryObject_getInstanceVariable is like [Object_getInstanceVariable] but returns an error
// instead of panicking if object_getInstanceVariable is unavailable at run time.
func TryObject_getInstanceVariable(obj Object, name string, outValue unsafe.Pointer) (uintptr, error) {
	if _object_getInstanceVariable == nil {
		return 0, symbolCallError("object_getInstanceVariable", "10.0", _object_getInstanceVariableErr)
	}
	return _object_getInstanceVariable(obj, name, outValue), nil
}

// Object_getInstanceVariable obtains the value of an instance variable of a class instance.
//
// It panics if object_getInstanceVariable is unavailable at run time;
// use [TryObject_getInstanceVariable] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/ObjectiveC/object_getInstanceVariable
func Object_getInstanceVariable(obj Object, name string, outValue unsafe.Pointer) uintptr {
	result, callErr := TryObject_getInstanceVariable(obj, name, outValue)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _object_getIvar func(obj Object, ivar uintptr) Object
var _object_getIvarErr error

// TryObject_getIvar is like [Object_getIvar] but returns an error
// instead of panicking if object_getIvar is unavailable at run time.
func TryObject_getIvar(obj Object, ivar uintptr) (Object, error) {
	if _object_getIvar == nil {
		return *new(Object), symbolCallError("object_getIvar", "10.5", _object_getIvarErr)
	}
	return _object_getIvar(obj, ivar), nil
}

// Object_getIvar reads the value of an instance variable in an object.
//
// It panics if object_getIvar is unavailable at run time;
// use [TryObject_getIvar] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/ObjectiveC/object_getIvar(_:_:)
func Object_getIvar(obj Object, ivar uintptr) Object {
	result, callErr := TryObject_getIvar(obj, ivar)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _object_isClass func(obj Object) bool
var _object_isClassErr error

// TryObject_isClass is like [Object_isClass] but returns an error
// instead of panicking if object_isClass is unavailable at run time.
func TryObject_isClass(obj Object) (bool, error) {
	if _object_isClass == nil {
		return false, symbolCallError("object_isClass", "10.10", _object_isClassErr)
	}
	return _object_isClass(obj), nil
}

// Object_isClass.
//
// It panics if object_isClass is unavailable at run time;
// use [TryObject_isClass] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/ObjectiveC/object_isClass(_:)
func Object_isClass(obj Object) bool {
	result, callErr := TryObject_isClass(obj)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _object_setClass func(obj Object, cls objc.Class) objc.Class
var _object_setClassErr error

// TryObject_setClass is like [Object_setClass] but returns an error
// instead of panicking if object_setClass is unavailable at run time.
func TryObject_setClass(obj Object, cls objc.Class) (objc.Class, error) {
	if _object_setClass == nil {
		return 0, symbolCallError("object_setClass", "10.5", _object_setClassErr)
	}
	return _object_setClass(obj, cls), nil
}

// Object_setClass sets the class of an object.
//
// It panics if object_setClass is unavailable at run time;
// use [TryObject_setClass] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/ObjectiveC/object_setClass(_:_:)
func Object_setClass(obj Object, cls objc.Class) objc.Class {
	result, callErr := TryObject_setClass(obj, cls)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _object_setInstanceVariable func(obj Object, name string, value unsafe.Pointer) uintptr
var _object_setInstanceVariableErr error

// TryObject_setInstanceVariable is like [Object_setInstanceVariable] but returns an error
// instead of panicking if object_setInstanceVariable is unavailable at run time.
func TryObject_setInstanceVariable(obj Object, name string, value unsafe.Pointer) (uintptr, error) {
	if _object_setInstanceVariable == nil {
		return 0, symbolCallError("object_setInstanceVariable", "10.0", _object_setInstanceVariableErr)
	}
	return _object_setInstanceVariable(obj, name, value), nil
}

// Object_setInstanceVariable changes the value of an instance variable of a class instance.
//
// It panics if object_setInstanceVariable is unavailable at run time;
// use [TryObject_setInstanceVariable] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/ObjectiveC/object_setInstanceVariable
func Object_setInstanceVariable(obj Object, name string, value unsafe.Pointer) uintptr {
	result, callErr := TryObject_setInstanceVariable(obj, name, value)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _object_setInstanceVariableWithStrongDefault func(obj Object, name string, value unsafe.Pointer) uintptr
var _object_setInstanceVariableWithStrongDefaultErr error

// TryObject_setInstanceVariableWithStrongDefault is like [Object_setInstanceVariableWithStrongDefault] but returns an error
// instead of panicking if object_setInstanceVariableWithStrongDefault is unavailable at run time.
func TryObject_setInstanceVariableWithStrongDefault(obj Object, name string, value unsafe.Pointer) (uintptr, error) {
	if _object_setInstanceVariableWithStrongDefault == nil {
		return 0, symbolCallError("object_setInstanceVariableWithStrongDefault", "10.12", _object_setInstanceVariableWithStrongDefaultErr)
	}
	return _object_setInstanceVariableWithStrongDefault(obj, name, value), nil
}

// Object_setInstanceVariableWithStrongDefault.
//
// It panics if object_setInstanceVariableWithStrongDefault is unavailable at run time;
// use [TryObject_setInstanceVariableWithStrongDefault] to get an error instead.
//
// Introduced in macOS 10.12.
//
// See: https://developer.apple.com/documentation/ObjectiveC/object_setInstanceVariableWithStrongDefault
func Object_setInstanceVariableWithStrongDefault(obj Object, name string, value unsafe.Pointer) uintptr {
	result, callErr := TryObject_setInstanceVariableWithStrongDefault(obj, name, value)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _object_setIvar func(obj Object, ivar uintptr, value Object)
var _object_setIvarErr error

// TryObject_setIvar is like [Object_setIvar] but returns an error
// instead of panicking if object_setIvar is unavailable at run time.
func TryObject_setIvar(obj Object, ivar uintptr, value Object) error {
	if _object_setIvar == nil {
		return symbolCallError("object_setIvar", "10.5", _object_setIvarErr)
	}
	_object_setIvar(obj, ivar, value)
	return nil
}

// Object_setIvar sets the value of an instance variable in an object.
//
// It panics if object_setIvar is unavailable at run time;
// use [TryObject_setIvar] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/ObjectiveC/object_setIvar(_:_:_:)
func Object_setIvar(obj Object, ivar uintptr, value Object) {
	if callErr := TryObject_setIvar(obj, ivar, value); callErr != nil {
		panic(callErr)
	}
}

var _object_setIvarWithStrongDefault func(obj Object, ivar uintptr, value Object)
var _object_setIvarWithStrongDefaultErr error

// TryObject_setIvarWithStrongDefault is like [Object_setIvarWithStrongDefault] but returns an error
// instead of panicking if object_setIvarWithStrongDefault is unavailable at run time.
func TryObject_setIvarWithStrongDefault(obj Object, ivar uintptr, value Object) error {
	if _object_setIvarWithStrongDefault == nil {
		return symbolCallError("object_setIvarWithStrongDefault", "10.12", _object_setIvarWithStrongDefaultErr)
	}
	_object_setIvarWithStrongDefault(obj, ivar, value)
	return nil
}

// Object_setIvarWithStrongDefault.
//
// It panics if object_setIvarWithStrongDefault is unavailable at run time;
// use [TryObject_setIvarWithStrongDefault] to get an error instead.
//
// Introduced in macOS 10.12.
//
// See: https://developer.apple.com/documentation/ObjectiveC/object_setIvarWithStrongDefault(_:_:_:)
func Object_setIvarWithStrongDefault(obj Object, ivar uintptr, value Object) {
	if callErr := TryObject_setIvarWithStrongDefault(obj, ivar, value); callErr != nil {
		panic(callErr)
	}
}

var _property_copyAttributeListSymbol uintptr
var _property_copyAttributeListErr error

// TryProperty_copyAttributeList is like [Property_copyAttributeList] but returns an error
// instead of panicking if property_copyAttributeList is unavailable at run time.
func TryProperty_copyAttributeList(property unsafe.Pointer, outCount *uint32) (*Objc_property_attribute_t, error) {
	if _property_copyAttributeListSymbol == 0 {
		return nil, symbolCallError("property_copyAttributeList", "10.7", _property_copyAttributeListErr)
	}
	_r1 := appleffi.Call2(_property_copyAttributeListSymbol, uintptr(property), uintptr(unsafe.Pointer(outCount)))
	return *(*(*Objc_property_attribute_t))(unsafe.Pointer(&_r1)), nil
}

// Property_copyAttributeList returns an array of property attributes for a given property.
//
// It panics if property_copyAttributeList is unavailable at run time;
// use [TryProperty_copyAttributeList] to get an error instead.
//
// Introduced in macOS 10.7.
//
// See: https://developer.apple.com/documentation/ObjectiveC/property_copyAttributeList(_:_:)
func Property_copyAttributeList(property unsafe.Pointer, outCount *uint32) *Objc_property_attribute_t {
	result, callErr := TryProperty_copyAttributeList(property, outCount)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _property_copyAttributeValue func(property unsafe.Pointer, attributeName string) *byte
var _property_copyAttributeValueErr error

// TryProperty_copyAttributeValue is like [Property_copyAttributeValue] but returns an error
// instead of panicking if property_copyAttributeValue is unavailable at run time.
func TryProperty_copyAttributeValue(property unsafe.Pointer, attributeName string) (*byte, error) {
	if _property_copyAttributeValue == nil {
		return nil, symbolCallError("property_copyAttributeValue", "10.7", _property_copyAttributeValueErr)
	}
	return _property_copyAttributeValue(property, attributeName), nil
}

// Property_copyAttributeValue returns the value of a property attribute given the attribute name.
//
// It panics if property_copyAttributeValue is unavailable at run time;
// use [TryProperty_copyAttributeValue] to get an error instead.
//
// Introduced in macOS 10.7.
//
// See: https://developer.apple.com/documentation/ObjectiveC/property_copyAttributeValue(_:_:)
func Property_copyAttributeValue(property unsafe.Pointer, attributeName string) *byte {
	result, callErr := TryProperty_copyAttributeValue(property, attributeName)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _property_getAttributesSymbol uintptr
var _property_getAttributesErr error

// TryProperty_getAttributes is like [Property_getAttributes] but returns an error
// instead of panicking if property_getAttributes is unavailable at run time.
func TryProperty_getAttributes(property unsafe.Pointer) (*byte, error) {
	if _property_getAttributesSymbol == 0 {
		return nil, symbolCallError("property_getAttributes", "10.5", _property_getAttributesErr)
	}
	_r1 := appleffi.Call1(_property_getAttributesSymbol, uintptr(property))
	return *(*(*byte))(unsafe.Pointer(&_r1)), nil
}

// Property_getAttributes returns the attribute string of a property.
//
// It panics if property_getAttributes is unavailable at run time;
// use [TryProperty_getAttributes] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/ObjectiveC/property_getAttributes(_:)
func Property_getAttributes(property unsafe.Pointer) *byte {
	result, callErr := TryProperty_getAttributes(property)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _property_getNameSymbol uintptr
var _property_getNameErr error

// TryProperty_getName is like [Property_getName] but returns an error
// instead of panicking if property_getName is unavailable at run time.
func TryProperty_getName(property unsafe.Pointer) (*byte, error) {
	if _property_getNameSymbol == 0 {
		return nil, symbolCallError("property_getName", "10.5", _property_getNameErr)
	}
	_r1 := appleffi.Call1(_property_getNameSymbol, uintptr(property))
	return *(*(*byte))(unsafe.Pointer(&_r1)), nil
}

// Property_getName returns the name of a property.
//
// It panics if property_getName is unavailable at run time;
// use [TryProperty_getName] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/ObjectiveC/property_getName(_:)
func Property_getName(property unsafe.Pointer) *byte {
	result, callErr := TryProperty_getName(property)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _protocol_addMethodDescription func(proto *Protocol, name SEL, types string, isRequiredMethod bool, isInstanceMethod bool)
var _protocol_addMethodDescriptionErr error

// TryProtocol_addMethodDescription is like [Protocol_addMethodDescription] but returns an error
// instead of panicking if protocol_addMethodDescription is unavailable at run time.
func TryProtocol_addMethodDescription(proto *Protocol, name SEL, types string, isRequiredMethod bool, isInstanceMethod bool) error {
	if _protocol_addMethodDescription == nil {
		return symbolCallError("protocol_addMethodDescription", "10.7", _protocol_addMethodDescriptionErr)
	}
	_protocol_addMethodDescription(proto, name, types, isRequiredMethod, isInstanceMethod)
	return nil
}

// Protocol_addMethodDescription adds a method to a protocol.
//
// It panics if protocol_addMethodDescription is unavailable at run time;
// use [TryProtocol_addMethodDescription] to get an error instead.
//
// Introduced in macOS 10.7.
//
// See: https://developer.apple.com/documentation/ObjectiveC/protocol_addMethodDescription(_:_:_:_:_:)
func Protocol_addMethodDescription(proto *Protocol, name SEL, types string, isRequiredMethod bool, isInstanceMethod bool) {
	if callErr := TryProtocol_addMethodDescription(proto, name, types, isRequiredMethod, isInstanceMethod); callErr != nil {
		panic(callErr)
	}
}

var _protocol_addProperty func(proto *Protocol, name string, attributes *Objc_property_attribute_t, attributeCount uint32, isRequiredProperty bool, isInstanceProperty bool)
var _protocol_addPropertyErr error

// TryProtocol_addProperty is like [Protocol_addProperty] but returns an error
// instead of panicking if protocol_addProperty is unavailable at run time.
func TryProtocol_addProperty(proto *Protocol, name string, attributes *Objc_property_attribute_t, attributeCount uint32, isRequiredProperty bool, isInstanceProperty bool) error {
	if _protocol_addProperty == nil {
		return symbolCallError("protocol_addProperty", "10.7", _protocol_addPropertyErr)
	}
	_protocol_addProperty(proto, name, attributes, attributeCount, isRequiredProperty, isInstanceProperty)
	return nil
}

// Protocol_addProperty adds a property to a protocol that is under construction.
//
// It panics if protocol_addProperty is unavailable at run time;
// use [TryProtocol_addProperty] to get an error instead.
//
// Introduced in macOS 10.7.
//
// See: https://developer.apple.com/documentation/ObjectiveC/protocol_addProperty(_:_:_:_:_:_:)
func Protocol_addProperty(proto *Protocol, name string, attributes *Objc_property_attribute_t, attributeCount uint32, isRequiredProperty bool, isInstanceProperty bool) {
	if callErr := TryProtocol_addProperty(proto, name, attributes, attributeCount, isRequiredProperty, isInstanceProperty); callErr != nil {
		panic(callErr)
	}
}

var _protocol_addProtocolSymbol uintptr
var _protocol_addProtocolErr error

// TryProtocol_addProtocol is like [Protocol_addProtocol] but returns an error
// instead of panicking if protocol_addProtocol is unavailable at run time.
func TryProtocol_addProtocol(proto *Protocol, addition *Protocol) error {
	if _protocol_addProtocolSymbol == 0 {
		return symbolCallError("protocol_addProtocol", "10.7", _protocol_addProtocolErr)
	}
	appleffi.Call2(_protocol_addProtocolSymbol, uintptr(unsafe.Pointer(proto)), uintptr(unsafe.Pointer(addition)))
	return nil
}

// Protocol_addProtocol adds a registered protocol to another protocol that is under construction.
//
// It panics if protocol_addProtocol is unavailable at run time;
// use [TryProtocol_addProtocol] to get an error instead.
//
// Introduced in macOS 10.7.
//
// See: https://developer.apple.com/documentation/ObjectiveC/protocol_addProtocol(_:_:)
func Protocol_addProtocol(proto *Protocol, addition *Protocol) {
	if callErr := TryProtocol_addProtocol(proto, addition); callErr != nil {
		panic(callErr)
	}
}

var _protocol_conformsToProtocolSymbol uintptr
var _protocol_conformsToProtocolErr error

// TryProtocol_conformsToProtocol is like [Protocol_conformsToProtocol] but returns an error
// instead of panicking if protocol_conformsToProtocol is unavailable at run time.
func TryProtocol_conformsToProtocol(proto *Protocol, other *Protocol) (bool, error) {
	if _protocol_conformsToProtocolSymbol == 0 {
		return false, symbolCallError("protocol_conformsToProtocol", "10.5", _protocol_conformsToProtocolErr)
	}
	_r1 := appleffi.Call2(_protocol_conformsToProtocolSymbol, uintptr(unsafe.Pointer(proto)), uintptr(unsafe.Pointer(other)))
	return byte(_r1) != 0, nil
}

// Protocol_conformsToProtocol returns a Boolean value that indicates whether one protocol conforms to another protocol.
//
// It panics if protocol_conformsToProtocol is unavailable at run time;
// use [TryProtocol_conformsToProtocol] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/ObjectiveC/protocol_conformsToProtocol(_:_:)
func Protocol_conformsToProtocol(proto *Protocol, other *Protocol) bool {
	result, callErr := TryProtocol_conformsToProtocol(proto, other)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _protocol_copyMethodDescriptionListSymbol uintptr
var _protocol_copyMethodDescriptionListErr error

// TryProtocol_copyMethodDescriptionList is like [Protocol_copyMethodDescriptionList] but returns an error
// instead of panicking if protocol_copyMethodDescriptionList is unavailable at run time.
func TryProtocol_copyMethodDescriptionList(proto *Protocol, isRequiredMethod bool, isInstanceMethod bool, outCount *uint32) (*Objc_method_description, error) {
	if _protocol_copyMethodDescriptionListSymbol == 0 {
		return nil, symbolCallError("protocol_copyMethodDescriptionList", "10.5", _protocol_copyMethodDescriptionListErr)
	}
	_r1 := appleffi.Call4(_protocol_copyMethodDescriptionListSymbol, uintptr(unsafe.Pointer(proto)), ffiBoolToUintptr(isRequiredMethod), ffiBoolToUintptr(isInstanceMethod), uintptr(unsafe.Pointer(outCount)))
	return *(*(*Objc_method_description))(unsafe.Pointer(&_r1)), nil
}

// Protocol_copyMethodDescriptionList returns an array of method descriptions of methods meeting a given specification for a given protocol.
//
// It panics if protocol_copyMethodDescriptionList is unavailable at run time;
// use [TryProtocol_copyMethodDescriptionList] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/ObjectiveC/protocol_copyMethodDescriptionList(_:_:_:_:)
func Protocol_copyMethodDescriptionList(proto *Protocol, isRequiredMethod bool, isInstanceMethod bool, outCount *uint32) *Objc_method_description {
	result, callErr := TryProtocol_copyMethodDescriptionList(proto, isRequiredMethod, isInstanceMethod, outCount)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _protocol_copyPropertyListSymbol uintptr
var _protocol_copyPropertyListErr error

// TryProtocol_copyPropertyList is like [Protocol_copyPropertyList] but returns an error
// instead of panicking if protocol_copyPropertyList is unavailable at run time.
func TryProtocol_copyPropertyList(proto *Protocol, outCount *uint32) (*Objc_property_t, error) {
	if _protocol_copyPropertyListSymbol == 0 {
		return nil, symbolCallError("protocol_copyPropertyList", "10.5", _protocol_copyPropertyListErr)
	}
	_r1 := appleffi.Call2(_protocol_copyPropertyListSymbol, uintptr(unsafe.Pointer(proto)), uintptr(unsafe.Pointer(outCount)))
	return *(*(*Objc_property_t))(unsafe.Pointer(&_r1)), nil
}

// Protocol_copyPropertyList returns an array of the properties declared by a protocol.
//
// It panics if protocol_copyPropertyList is unavailable at run time;
// use [TryProtocol_copyPropertyList] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/ObjectiveC/protocol_copyPropertyList(_:_:)
func Protocol_copyPropertyList(proto *Protocol, outCount *uint32) *Objc_property_t {
	result, callErr := TryProtocol_copyPropertyList(proto, outCount)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _protocol_copyPropertyList2Symbol uintptr
var _protocol_copyPropertyList2Err error

// TryProtocol_copyPropertyList2 is like [Protocol_copyPropertyList2] but returns an error
// instead of panicking if protocol_copyPropertyList2 is unavailable at run time.
func TryProtocol_copyPropertyList2(proto *Protocol, outCount *uint32, isRequiredProperty bool, isInstanceProperty bool) (*Objc_property_t, error) {
	if _protocol_copyPropertyList2Symbol == 0 {
		return nil, symbolCallError("protocol_copyPropertyList2", "10.12", _protocol_copyPropertyList2Err)
	}
	_r1 := appleffi.Call4(_protocol_copyPropertyList2Symbol, uintptr(unsafe.Pointer(proto)), uintptr(unsafe.Pointer(outCount)), ffiBoolToUintptr(isRequiredProperty), ffiBoolToUintptr(isInstanceProperty))
	return *(*(*Objc_property_t))(unsafe.Pointer(&_r1)), nil
}

// Protocol_copyPropertyList2.
//
// It panics if protocol_copyPropertyList2 is unavailable at run time;
// use [TryProtocol_copyPropertyList2] to get an error instead.
//
// Introduced in macOS 10.12.
//
// See: https://developer.apple.com/documentation/ObjectiveC/protocol_copyPropertyList2(_:_:_:_:)
func Protocol_copyPropertyList2(proto *Protocol, outCount *uint32, isRequiredProperty bool, isInstanceProperty bool) *Objc_property_t {
	result, callErr := TryProtocol_copyPropertyList2(proto, outCount, isRequiredProperty, isInstanceProperty)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _protocol_copyProtocolListSymbol uintptr
var _protocol_copyProtocolListErr error

// TryProtocol_copyProtocolList is like [Protocol_copyProtocolList] but returns an error
// instead of panicking if protocol_copyProtocolList is unavailable at run time.
func TryProtocol_copyProtocolList(proto *Protocol, outCount *uint32) (**Protocol, error) {
	if _protocol_copyProtocolListSymbol == 0 {
		return nil, symbolCallError("protocol_copyProtocolList", "10.5", _protocol_copyProtocolListErr)
	}
	_r1 := appleffi.Call2(_protocol_copyProtocolListSymbol, uintptr(unsafe.Pointer(proto)), uintptr(unsafe.Pointer(outCount)))
	return *(*(**Protocol))(unsafe.Pointer(&_r1)), nil
}

// Protocol_copyProtocolList returns an array of the protocols adopted by a protocol.
//
// It panics if protocol_copyProtocolList is unavailable at run time;
// use [TryProtocol_copyProtocolList] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/ObjectiveC/protocol_copyProtocolList(_:_:)
func Protocol_copyProtocolList(proto *Protocol, outCount *uint32) **Protocol {
	result, callErr := TryProtocol_copyProtocolList(proto, outCount)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _protocol_getMethodDescription func(proto *Protocol, aSel SEL, isRequiredMethod bool, isInstanceMethod bool) Objc_method_description
var _protocol_getMethodDescriptionErr error

// TryProtocol_getMethodDescription is like [Protocol_getMethodDescription] but returns an error
// instead of panicking if protocol_getMethodDescription is unavailable at run time.
func TryProtocol_getMethodDescription(proto *Protocol, aSel SEL, isRequiredMethod bool, isInstanceMethod bool) (Objc_method_description, error) {
	if _protocol_getMethodDescription == nil {
		return *new(Objc_method_description), symbolCallError("protocol_getMethodDescription", "10.5", _protocol_getMethodDescriptionErr)
	}
	return _protocol_getMethodDescription(proto, aSel, isRequiredMethod, isInstanceMethod), nil
}

// Protocol_getMethodDescription returns a method description structure for a specified method of a given protocol.
//
// It panics if protocol_getMethodDescription is unavailable at run time;
// use [TryProtocol_getMethodDescription] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/ObjectiveC/protocol_getMethodDescription(_:_:_:_:)
func Protocol_getMethodDescription(proto *Protocol, aSel SEL, isRequiredMethod bool, isInstanceMethod bool) Objc_method_description {
	result, callErr := TryProtocol_getMethodDescription(proto, aSel, isRequiredMethod, isInstanceMethod)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _protocol_getNameSymbol uintptr
var _protocol_getNameErr error

// TryProtocol_getName is like [Protocol_getName] but returns an error
// instead of panicking if protocol_getName is unavailable at run time.
func TryProtocol_getName(proto *Protocol) (*byte, error) {
	if _protocol_getNameSymbol == 0 {
		return nil, symbolCallError("protocol_getName", "10.5", _protocol_getNameErr)
	}
	_r1 := appleffi.Call1(_protocol_getNameSymbol, uintptr(unsafe.Pointer(proto)))
	return *(*(*byte))(unsafe.Pointer(&_r1)), nil
}

// Protocol_getName returns the name of a protocol.
//
// It panics if protocol_getName is unavailable at run time;
// use [TryProtocol_getName] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/ObjectiveC/protocol_getName(_:)
func Protocol_getName(proto *Protocol) *byte {
	result, callErr := TryProtocol_getName(proto)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _protocol_getProperty func(proto *Protocol, name string, isRequiredProperty bool, isInstanceProperty bool) unsafe.Pointer
var _protocol_getPropertyErr error

// TryProtocol_getProperty is like [Protocol_getProperty] but returns an error
// instead of panicking if protocol_getProperty is unavailable at run time.
func TryProtocol_getProperty(proto *Protocol, name string, isRequiredProperty bool, isInstanceProperty bool) (unsafe.Pointer, error) {
	if _protocol_getProperty == nil {
		return nil, symbolCallError("protocol_getProperty", "10.5", _protocol_getPropertyErr)
	}
	return _protocol_getProperty(proto, name, isRequiredProperty, isInstanceProperty), nil
}

// Protocol_getProperty returns the specified property of a given protocol.
//
// It panics if protocol_getProperty is unavailable at run time;
// use [TryProtocol_getProperty] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/ObjectiveC/protocol_getProperty(_:_:_:_:)
func Protocol_getProperty(proto *Protocol, name string, isRequiredProperty bool, isInstanceProperty bool) unsafe.Pointer {
	result, callErr := TryProtocol_getProperty(proto, name, isRequiredProperty, isInstanceProperty)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _protocol_isEqualSymbol uintptr
var _protocol_isEqualErr error

// TryProtocol_isEqual is like [Protocol_isEqual] but returns an error
// instead of panicking if protocol_isEqual is unavailable at run time.
func TryProtocol_isEqual(proto *Protocol, other *Protocol) (bool, error) {
	if _protocol_isEqualSymbol == 0 {
		return false, symbolCallError("protocol_isEqual", "10.5", _protocol_isEqualErr)
	}
	_r1 := appleffi.Call2(_protocol_isEqualSymbol, uintptr(unsafe.Pointer(proto)), uintptr(unsafe.Pointer(other)))
	return byte(_r1) != 0, nil
}

// Protocol_isEqual returns a Boolean value that indicates whether two protocols are equal.
//
// It panics if protocol_isEqual is unavailable at run time;
// use [TryProtocol_isEqual] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/ObjectiveC/protocol_isEqual(_:_:)
func Protocol_isEqual(proto *Protocol, other *Protocol) bool {
	result, callErr := TryProtocol_isEqual(proto, other)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sel_getNameSymbol uintptr
var _sel_getNameErr error

// TrySel_getName is like [Sel_getName] but returns an error
// instead of panicking if sel_getName is unavailable at run time.
func TrySel_getName(sel SEL) (*byte, error) {
	if _sel_getNameSymbol == 0 {
		return nil, symbolCallError("sel_getName", "10.0", _sel_getNameErr)
	}
	_r1 := appleffi.Call1(_sel_getNameSymbol, uintptr(sel))
	return *(*(*byte))(unsafe.Pointer(&_r1)), nil
}

// Sel_getName returns the name of the method specified by a given selector.
//
// It panics if sel_getName is unavailable at run time;
// use [TrySel_getName] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/ObjectiveC/sel_getName(_:)
func Sel_getName(sel SEL) *byte {
	result, callErr := TrySel_getName(sel)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sel_getUid func(str string) SEL
var _sel_getUidErr error

// TrySel_getUid is like [Sel_getUid] but returns an error
// instead of panicking if sel_getUid is unavailable at run time.
func TrySel_getUid(str string) (SEL, error) {
	if _sel_getUid == nil {
		return *new(SEL), symbolCallError("sel_getUid", "10.0", _sel_getUidErr)
	}
	return _sel_getUid(str), nil
}

// Sel_getUid registers a method name with the Objective-C runtime system.
//
// It panics if sel_getUid is unavailable at run time;
// use [TrySel_getUid] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/ObjectiveC/sel_getUid(_:)
func Sel_getUid(str string) SEL {
	result, callErr := TrySel_getUid(str)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sel_isEqualSymbol uintptr
var _sel_isEqualErr error

// TrySel_isEqual is like [Sel_isEqual] but returns an error
// instead of panicking if sel_isEqual is unavailable at run time.
func TrySel_isEqual(lhs SEL, rhs SEL) (bool, error) {
	if _sel_isEqualSymbol == 0 {
		return false, symbolCallError("sel_isEqual", "10.5", _sel_isEqualErr)
	}
	_r1 := appleffi.Call2(_sel_isEqualSymbol, uintptr(lhs), uintptr(rhs))
	return byte(_r1) != 0, nil
}

// Sel_isEqual returns a Boolean value that indicates whether two selectors are equal.
//
// It panics if sel_isEqual is unavailable at run time;
// use [TrySel_isEqual] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/ObjectiveC/sel_isEqual(_:_:)
func Sel_isEqual(lhs SEL, rhs SEL) bool {
	result, callErr := TrySel_isEqual(lhs, rhs)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sel_isMappedSymbol uintptr
var _sel_isMappedErr error

// TrySel_isMapped is like [Sel_isMapped] but returns an error
// instead of panicking if sel_isMapped is unavailable at run time.
func TrySel_isMapped(sel SEL) (bool, error) {
	if _sel_isMappedSymbol == 0 {
		return false, symbolCallError("sel_isMapped", "10.0", _sel_isMappedErr)
	}
	_r1 := appleffi.Call1(_sel_isMappedSymbol, uintptr(sel))
	return byte(_r1) != 0, nil
}

// Sel_isMapped identifies a selector as being valid or invalid.
//
// It panics if sel_isMapped is unavailable at run time;
// use [TrySel_isMapped] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/ObjectiveC/sel_isMapped(_:)
func Sel_isMapped(sel SEL) bool {
	result, callErr := TrySel_isMapped(sel)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sel_registerName func(str string) SEL
var _sel_registerNameErr error

// TrySel_registerName is like [Sel_registerName] but returns an error
// instead of panicking if sel_registerName is unavailable at run time.
func TrySel_registerName(str string) (SEL, error) {
	if _sel_registerName == nil {
		return *new(SEL), symbolCallError("sel_registerName", "10.0", _sel_registerNameErr)
	}
	return _sel_registerName(str), nil
}

// Sel_registerName registers a method with the Objective-C runtime system, maps the method name to a selector, and returns the selector value.
//
// It panics if sel_registerName is unavailable at run time;
// use [TrySel_registerName] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/ObjectiveC/sel_registerName(_:)
func Sel_registerName(str string) SEL {
	result, callErr := TrySel_registerName(str)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

func init() {
	if frameworkHandle == 0 {
		return
	}
	registerSymbol(&_nXCompareHashTablesSymbol, &_nXCompareHashTablesErr, frameworkHandle, "NXCompareHashTables", "10.0")
	registerSymbol(&_nXCopyHashTableSymbol, &_nXCopyHashTableErr, frameworkHandle, "NXCopyHashTable", "10.0")
	registerSymbol(&_nXCountHashTableSymbol, &_nXCountHashTableErr, frameworkHandle, "NXCountHashTable", "10.0")
	registerFunc(&_nXCreateHashTable, &_nXCreateHashTableErr, frameworkHandle, "NXCreateHashTable", "10.0")
	registerFunc(&_nXCreateHashTableFromZone, &_nXCreateHashTableFromZoneErr, frameworkHandle, "NXCreateHashTableFromZone", "10.0")
	registerSymbol(&_nXEmptyHashTableSymbol, &_nXEmptyHashTableErr, frameworkHandle, "NXEmptyHashTable", "10.0")
	registerSymbol(&_nXFreeHashTableSymbol, &_nXFreeHashTableErr, frameworkHandle, "NXFreeHashTable", "10.0")
	registerSymbol(&_nXHashGetSymbol, &_nXHashGetErr, frameworkHandle, "NXHashGet", "10.0")
	registerSymbol(&_nXHashInsertSymbol, &_nXHashInsertErr, frameworkHandle, "NXHashInsert", "10.0")
	registerSymbol(&_nXHashInsertIfAbsentSymbol, &_nXHashInsertIfAbsentErr, frameworkHandle, "NXHashInsertIfAbsent", "10.0")
	registerSymbol(&_nXHashMemberSymbol, &_nXHashMemberErr, frameworkHandle, "NXHashMember", "10.0")
	registerSymbol(&_nXHashRemoveSymbol, &_nXHashRemoveErr, frameworkHandle, "NXHashRemove", "10.0")
	registerFunc(&_nXInitHashState, &_nXInitHashStateErr, frameworkHandle, "NXInitHashState", "10.0")
	registerSymbol(&_nXNextHashStateSymbol, &_nXNextHashStateErr, frameworkHandle, "NXNextHashState", "10.0")
	registerSymbol(&_nXNoEffectFreeSymbol, &_nXNoEffectFreeErr, frameworkHandle, "NXNoEffectFree", "10.0")
	registerSymbol(&_nXPtrHashSymbol, &_nXPtrHashErr, frameworkHandle, "NXPtrHash", "10.0")
	registerSymbol(&_nXPtrIsEqualSymbol, &_nXPtrIsEqualErr, frameworkHandle, "NXPtrIsEqual", "10.0")
	registerSymbol(&_nXReallyFreeSymbol, &_nXReallyFreeErr, frameworkHandle, "NXReallyFree", "10.0")
	registerSymbol(&_nXResetHashTableSymbol, &_nXResetHashTableErr, frameworkHandle, "NXResetHashTable", "10.0")
	registerSymbol(&_nXStrHashSymbol, &_nXStrHashErr, frameworkHandle, "NXStrHash", "10.0")
	registerSymbol(&_nXStrIsEqualSymbol, &_nXStrIsEqualErr, frameworkHandle, "NXStrIsEqual", "10.0")
	registerFunc(&_class_addIvar, &_class_addIvarErr, frameworkHandle, "class_addIvar", "10.5")
	registerFunc(&_class_addMethod, &_class_addMethodErr, frameworkHandle, "class_addMethod", "10.5")
	registerFunc(&_class_addProperty, &_class_addPropertyErr, frameworkHandle, "class_addProperty", "10.7")
	registerSymbol(&_class_addProtocolSymbol, &_class_addProtocolErr, frameworkHandle, "class_addProtocol", "10.5")
	registerSymbol(&_class_conformsToProtocolSymbol, &_class_conformsToProtocolErr, frameworkHandle, "class_conformsToProtocol", "10.5")
	registerSymbol(&_class_copyIvarListSymbol, &_class_copyIvarListErr, frameworkHandle, "class_copyIvarList", "10.5")
	registerSymbol(&_class_copyMethodListSymbol, &_class_copyMethodListErr, frameworkHandle, "class_copyMethodList", "10.5")
	registerSymbol(&_class_copyPropertyListSymbol, &_class_copyPropertyListErr, frameworkHandle, "class_copyPropertyList", "10.5")
	registerSymbol(&_class_copyProtocolListSymbol, &_class_copyProtocolListErr, frameworkHandle, "class_copyProtocolList", "10.5")
	registerFunc(&_class_createInstance, &_class_createInstanceErr, frameworkHandle, "class_createInstance", "10.0")
	registerFunc(&_class_createInstanceFromZone, &_class_createInstanceFromZoneErr, frameworkHandle, "class_createInstanceFromZone", "10.0")
	registerSymbol(&_class_getClassMethodSymbol, &_class_getClassMethodErr, frameworkHandle, "class_getClassMethod", "10.0")
	registerFunc(&_class_getClassVariable, &_class_getClassVariableErr, frameworkHandle, "class_getClassVariable", "10.5")
	registerSymbol(&_class_getImageNameSymbol, &_class_getImageNameErr, frameworkHandle, "class_getImageName", "10.5")
	registerSymbol(&_class_getInstanceMethodSymbol, &_class_getInstanceMethodErr, frameworkHandle, "class_getInstanceMethod", "10.0")
	registerSymbol(&_class_getInstanceSizeSymbol, &_class_getInstanceSizeErr, frameworkHandle, "class_getInstanceSize", "10.5")
	registerFunc(&_class_getInstanceVariable, &_class_getInstanceVariableErr, frameworkHandle, "class_getInstanceVariable", "10.0")
	registerSymbol(&_class_getIvarLayoutSymbol, &_class_getIvarLayoutErr, frameworkHandle, "class_getIvarLayout", "10.5")
	registerFunc(&_class_getMethodImplementation, &_class_getMethodImplementationErr, frameworkHandle, "class_getMethodImplementation", "10.5")
	registerSymbol(&_class_getNameSymbol, &_class_getNameErr, frameworkHandle, "class_getName", "10.5")
	registerFunc(&_class_getProperty, &_class_getPropertyErr, frameworkHandle, "class_getProperty", "10.5")
	registerSymbol(&_class_getSuperclassSymbol, &_class_getSuperclassErr, frameworkHandle, "class_getSuperclass", "10.5")
	registerSymbol(&_class_getVersionSymbol, &_class_getVersionErr, frameworkHandle, "class_getVersion", "10.0")
	registerSymbol(&_class_getWeakIvarLayoutSymbol, &_class_getWeakIvarLayoutErr, frameworkHandle, "class_getWeakIvarLayout", "10.5")
	registerSymbol(&_class_isMetaClassSymbol, &_class_isMetaClassErr, frameworkHandle, "class_isMetaClass", "10.5")
	registerFunc(&_class_replaceMethod, &_class_replaceMethodErr, frameworkHandle, "class_replaceMethod", "10.5")
	registerFunc(&_class_replaceProperty, &_class_replacePropertyErr, frameworkHandle, "class_replaceProperty", "10.7")
	registerSymbol(&_class_respondsToSelectorSymbol, &_class_respondsToSelectorErr, frameworkHandle, "class_respondsToSelector", "10.5")
	registerFunc(&_class_setIvarLayout, &_class_setIvarLayoutErr, frameworkHandle, "class_setIvarLayout", "10.5")
	registerSymbol(&_class_setVersionSymbol, &_class_setVersionErr, frameworkHandle, "class_setVersion", "10.0")
	registerFunc(&_class_setWeakIvarLayout, &_class_setWeakIvarLayoutErr, frameworkHandle, "class_setWeakIvarLayout", "10.5")
	registerFunc(&_imp_getBlock, &_imp_getBlockErr, frameworkHandle, "imp_getBlock", "10.7")
	registerFunc(&_imp_implementationWithBlock, &_imp_implementationWithBlockErr, frameworkHandle, "imp_implementationWithBlock", "10.7")
	registerFunc(&_imp_removeBlock, &_imp_removeBlockErr, frameworkHandle, "imp_removeBlock", "10.7")
	registerSymbol(&_ivar_getNameSymbol, &_ivar_getNameErr, frameworkHandle, "ivar_getName", "10.5")
	registerSymbol(&_ivar_getOffsetSymbol, &_ivar_getOffsetErr, frameworkHandle, "ivar_getOffset", "10.5")
	registerSymbol(&_ivar_getTypeEncodingSymbol, &_ivar_getTypeEncodingErr, frameworkHandle, "ivar_getTypeEncoding", "10.5")
	registerSymbol(&_method_copyArgumentTypeSymbol, &_method_copyArgumentTypeErr, frameworkHandle, "method_copyArgumentType", "10.5")
	registerSymbol(&_method_copyReturnTypeSymbol, &_method_copyReturnTypeErr, frameworkHandle, "method_copyReturnType", "10.5")
	registerSymbol(&_method_exchangeImplementationsSymbol, &_method_exchangeImplementationsErr, frameworkHandle, "method_exchangeImplementations", "10.5")
	registerSymbol(&_method_getArgumentTypeSymbol, &_method_getArgumentTypeErr, frameworkHandle, "method_getArgumentType", "10.5")
	registerSymbol(&_method_getDescriptionSymbol, &_method_getDescriptionErr, frameworkHandle, "method_getDescription", "10.5")
	registerFunc(&_method_getImplementation, &_method_getImplementationErr, frameworkHandle, "method_getImplementation", "10.5")
	registerSymbol(&_method_getNameSymbol, &_method_getNameErr, frameworkHandle, "method_getName", "10.5")
	registerSymbol(&_method_getNumberOfArgumentsSymbol, &_method_getNumberOfArgumentsErr, frameworkHandle, "method_getNumberOfArguments", "10.0")
	registerSymbol(&_method_getReturnTypeSymbol, &_method_getReturnTypeErr, frameworkHandle, "method_getReturnType", "10.5")
	registerSymbol(&_method_getTypeEncodingSymbol, &_method_getTypeEncodingErr, frameworkHandle, "method_getTypeEncoding", "10.5")
	registerFunc(&_method_setImplementation, &_method_setImplementationErr, frameworkHandle, "method_setImplementation", "10.5")
	registerSymbol(&_objc_addExceptionHandlerSymbol, &_objc_addExceptionHandlerErr, frameworkHandle, "objc_addExceptionHandler", "10.5")
	registerSymbol(&_objc_addLoadImageFuncSymbol, &_objc_addLoadImageFuncErr, frameworkHandle, "objc_addLoadImageFunc", "10.15")
	registerFunc(&_objc_allocateClassPair, &_objc_allocateClassPairErr, frameworkHandle, "objc_allocateClassPair", "10.5")
	registerFunc(&_objc_allocateProtocol, &_objc_allocateProtocolErr, frameworkHandle, "objc_allocateProtocol", "10.7")
	registerFunc(&_objc_begin_catch, &_objc_begin_catchErr, frameworkHandle, "objc_begin_catch", "10.5")
	registerFunc(&_objc_constructInstance, &_objc_constructInstanceErr, frameworkHandle, "objc_constructInstance", "10.6")
	registerSymbol(&_objc_copyClassListSymbol, &_objc_copyClassListErr, frameworkHandle, "objc_copyClassList", "10.7")
	registerFunc(&_objc_copyClassNamesForImage, &_objc_copyClassNamesForImageErr, frameworkHandle, "objc_copyClassNamesForImage", "10.5")
	registerSymbol(&_objc_copyImageNamesSymbol, &_objc_copyImageNamesErr, frameworkHandle, "objc_copyImageNames", "10.5")
	registerSymbol(&_objc_copyProtocolListSymbol, &_objc_copyProtocolListErr, frameworkHandle, "objc_copyProtocolList", "10.5")
	registerFunc(&_objc_destructInstance, &_objc_destructInstanceErr, frameworkHandle, "objc_destructInstance", "10.6")
	registerSymbol(&_objc_disposeClassPairSymbol, &_objc_disposeClassPairErr, frameworkHandle, "objc_disposeClassPair", "10.5")
	registerFunc(&_objc_duplicateClass, &_objc_duplicateClassErr, frameworkHandle, "objc_duplicateClass", "10.5")
	registerSymbol(&_objc_end_catchSymbol, &_objc_end_catchErr, frameworkHandle, "objc_end_catch", "10.5")
	registerFunc(&_objc_enumerateClasses, &_objc_enumerateClassesErr, frameworkHandle, "objc_enumerateClasses", "13.0")
	registerFunc(&_objc_enumerationMutation, &_objc_enumerationMutationErr, frameworkHandle, "objc_enumerationMutation", "10.5")
	registerSymbol(&_objc_exception_rethrowSymbol, &_objc_exception_rethrowErr, frameworkHandle, "objc_exception_rethrow", "10.5")
	registerFunc(&_objc_exception_throw, &_objc_exception_throwErr, frameworkHandle, "objc_exception_throw", "10.5")
	registerFunc(&_objc_getAssociatedObject, &_objc_getAssociatedObjectErr, frameworkHandle, "objc_getAssociatedObject", "10.6")
	registerFunc(&_objc_getClass, &_objc_getClassErr, frameworkHandle, "objc_getClass", "10.0")
	registerSymbol(&_objc_getClassListSymbol, &_objc_getClassListErr, frameworkHandle, "objc_getClassList", "10.0")
	registerFunc(&_objc_getFutureClass, &_objc_getFutureClassErr, frameworkHandle, "objc_getFutureClass", "10.5")
	registerFunc(&_objc_getMetaClass, &_objc_getMetaClassErr, frameworkHandle, "objc_getMetaClass", "10.0")
	registerFunc(&_objc_getProtocol, &_objc_getProtocolErr, frameworkHandle, "objc_getProtocol", "10.5")
	registerFunc(&_objc_getRequiredClass, &_objc_getRequiredClassErr, frameworkHandle, "objc_getRequiredClass", "10.0")
	registerFunc(&_objc_loadWeak, &_objc_loadWeakErr, frameworkHandle, "objc_loadWeak", "10.7")
	registerFunc(&_objc_lookUpClass, &_objc_lookUpClassErr, frameworkHandle, "objc_lookUpClass", "10.0")
	registerSymbol(&_objc_registerClassPairSymbol, &_objc_registerClassPairErr, frameworkHandle, "objc_registerClassPair", "10.5")
	registerSymbol(&_objc_registerProtocolSymbol, &_objc_registerProtocolErr, frameworkHandle, "objc_registerProtocol", "10.7")
	registerFunc(&_objc_removeAssociatedObjects, &_objc_removeAssociatedObjectsErr, frameworkHandle, "objc_removeAssociatedObjects", "10.6")
	registerSymbol(&_objc_removeExceptionHandlerSymbol, &_objc_removeExceptionHandlerErr, frameworkHandle, "objc_removeExceptionHandler", "10.5")
	registerFunc(&_objc_setAssociatedObject, &_objc_setAssociatedObjectErr, frameworkHandle, "objc_setAssociatedObject", "10.6")
	registerFunc(&_objc_setEnumerationMutationHandler, &_objc_setEnumerationMutationHandlerErr, frameworkHandle, "objc_setEnumerationMutationHandler", "10.5")
	registerSymbol(&_objc_setExceptionMatcherSymbol, &_objc_setExceptionMatcherErr, frameworkHandle, "objc_setExceptionMatcher", "10.5")
	registerSymbol(&_objc_setExceptionPreprocessorSymbol, &_objc_setExceptionPreprocessorErr, frameworkHandle, "objc_setExceptionPreprocessor", "10.5")
	registerSymbol(&_objc_setForwardHandlerSymbol, &_objc_setForwardHandlerErr, frameworkHandle, "objc_setForwardHandler", "10.5")
	registerSymbol(&_objc_setHook_getClassSymbol, &_objc_setHook_getClassErr, frameworkHandle, "objc_setHook_getClass", "10.14.4")
	registerSymbol(&_objc_setHook_getImageNameSymbol, &_objc_setHook_getImageNameErr, frameworkHandle, "objc_setHook_getImageName", "10.14")
	registerSymbol(&_objc_setHook_lazyClassNamerSymbol, &_objc_setHook_lazyClassNamerErr, frameworkHandle, "objc_setHook_lazyClassNamer", "11.0")
	registerSymbol(&_objc_setUncaughtExceptionHandlerSymbol, &_objc_setUncaughtExceptionHandlerErr, frameworkHandle, "objc_setUncaughtExceptionHandler", "10.5")
	registerFunc(&_objc_storeWeak, &_objc_storeWeakErr, frameworkHandle, "objc_storeWeak", "10.7")
	registerFunc(&_objc_sync_enter, &_objc_sync_enterErr, frameworkHandle, "objc_sync_enter", "10.3")
	registerFunc(&_objc_sync_exit, &_objc_sync_exitErr, frameworkHandle, "objc_sync_exit", "10.3")
	registerSymbol(&_objc_terminateSymbol, &_objc_terminateErr, frameworkHandle, "objc_terminate", "10.8")
	registerFunc(&_object_copy, &_object_copyErr, frameworkHandle, "object_copy", "10.0")
	registerFunc(&_object_copyFromZone, &_object_copyFromZoneErr, frameworkHandle, "object_copyFromZone", "10.0")
	registerFunc(&_object_dispose, &_object_disposeErr, frameworkHandle, "object_dispose", "10.0")
	registerFunc(&_object_getClass, &_object_getClassErr, frameworkHandle, "object_getClass", "10.5")
	registerFunc(&_object_getClassName, &_object_getClassNameErr, frameworkHandle, "object_getClassName", "10.0")
	registerFunc(&_object_getIndexedIvars, &_object_getIndexedIvarsErr, frameworkHandle, "object_getIndexedIvars", "10.0")
	registerFunc(&_object_getInstanceVariable, &_object_getInstanceVariableErr, frameworkHandle, "object_getInstanceVariable", "10.0")
	registerFunc(&_object_getIvar, &_object_getIvarErr, frameworkHandle, "object_getIvar", "10.5")
	registerFunc(&_object_isClass, &_object_isClassErr, frameworkHandle, "object_isClass", "10.10")
	registerFunc(&_object_setClass, &_object_setClassErr, frameworkHandle, "object_setClass", "10.5")
	registerFunc(&_object_setInstanceVariable, &_object_setInstanceVariableErr, frameworkHandle, "object_setInstanceVariable", "10.0")
	registerFunc(&_object_setInstanceVariableWithStrongDefault, &_object_setInstanceVariableWithStrongDefaultErr, frameworkHandle, "object_setInstanceVariableWithStrongDefault", "10.12")
	registerFunc(&_object_setIvar, &_object_setIvarErr, frameworkHandle, "object_setIvar", "10.5")
	registerFunc(&_object_setIvarWithStrongDefault, &_object_setIvarWithStrongDefaultErr, frameworkHandle, "object_setIvarWithStrongDefault", "10.12")
	registerSymbol(&_property_copyAttributeListSymbol, &_property_copyAttributeListErr, frameworkHandle, "property_copyAttributeList", "10.7")
	registerFunc(&_property_copyAttributeValue, &_property_copyAttributeValueErr, frameworkHandle, "property_copyAttributeValue", "10.7")
	registerSymbol(&_property_getAttributesSymbol, &_property_getAttributesErr, frameworkHandle, "property_getAttributes", "10.5")
	registerSymbol(&_property_getNameSymbol, &_property_getNameErr, frameworkHandle, "property_getName", "10.5")
	registerFunc(&_protocol_addMethodDescription, &_protocol_addMethodDescriptionErr, frameworkHandle, "protocol_addMethodDescription", "10.7")
	registerFunc(&_protocol_addProperty, &_protocol_addPropertyErr, frameworkHandle, "protocol_addProperty", "10.7")
	registerSymbol(&_protocol_addProtocolSymbol, &_protocol_addProtocolErr, frameworkHandle, "protocol_addProtocol", "10.7")
	registerSymbol(&_protocol_conformsToProtocolSymbol, &_protocol_conformsToProtocolErr, frameworkHandle, "protocol_conformsToProtocol", "10.5")
	registerSymbol(&_protocol_copyMethodDescriptionListSymbol, &_protocol_copyMethodDescriptionListErr, frameworkHandle, "protocol_copyMethodDescriptionList", "10.5")
	registerSymbol(&_protocol_copyPropertyListSymbol, &_protocol_copyPropertyListErr, frameworkHandle, "protocol_copyPropertyList", "10.5")
	registerSymbol(&_protocol_copyPropertyList2Symbol, &_protocol_copyPropertyList2Err, frameworkHandle, "protocol_copyPropertyList2", "10.12")
	registerSymbol(&_protocol_copyProtocolListSymbol, &_protocol_copyProtocolListErr, frameworkHandle, "protocol_copyProtocolList", "10.5")
	registerFunc(&_protocol_getMethodDescription, &_protocol_getMethodDescriptionErr, frameworkHandle, "protocol_getMethodDescription", "10.5")
	registerSymbol(&_protocol_getNameSymbol, &_protocol_getNameErr, frameworkHandle, "protocol_getName", "10.5")
	registerFunc(&_protocol_getProperty, &_protocol_getPropertyErr, frameworkHandle, "protocol_getProperty", "10.5")
	registerSymbol(&_protocol_isEqualSymbol, &_protocol_isEqualErr, frameworkHandle, "protocol_isEqual", "10.5")
	registerSymbol(&_sel_getNameSymbol, &_sel_getNameErr, frameworkHandle, "sel_getName", "10.0")
	registerFunc(&_sel_getUid, &_sel_getUidErr, frameworkHandle, "sel_getUid", "10.0")
	registerSymbol(&_sel_isEqualSymbol, &_sel_isEqualErr, frameworkHandle, "sel_isEqual", "10.5")
	registerSymbol(&_sel_isMappedSymbol, &_sel_isMappedErr, frameworkHandle, "sel_isMapped", "10.0")
	registerFunc(&_sel_registerName, &_sel_registerNameErr, frameworkHandle, "sel_registerName", "10.0")
}
