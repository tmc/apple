// Code generated from Apple documentation for Foundation. DO NOT EDIT.

package foundation

import (
	"fmt"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/internal/appleffi"
	"github.com/tmc/apple/kernel"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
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
		return fmt.Sprintf("Foundation: symbol %s unavailable on this system (introduced in macOS %s)", e.symbol, e.introduced)
	}
	return fmt.Sprintf("Foundation: symbol %s unavailable on this system", e.symbol)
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
		return fmt.Errorf("Foundation: symbol %s unavailable because the framework could not be loaded", name)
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
			*errDst = fmt.Errorf("Foundation: register symbol %s: %v", name, r)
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

// SymbolAddress returns the address of name in Foundation, whether or not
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
		return 0, fmt.Errorf("Foundation: symbol %s unavailable because the framework could not be loaded", name)
	}
	sym, err := purego.Dlsym(frameworkHandle, name)
	if err != nil || sym == 0 {
		return 0, missingSymbolError(name, "", err)
	}
	return sym, nil
}

// SymbolAvailable reports whether the Foundation C symbol name was resolved
// in the loaded framework at startup.
func SymbolAvailable(name string) bool {
	_, err := SymbolAddress(name)
	return err == nil
}

// SymbolError returns the error from resolving the Foundation C symbol name,
// or nil if the symbol is available.
func SymbolError(name string) error {
	_, err := SymbolAddress(name)
	return err
}

// BindFunc binds the Foundation symbol name into fptr, which must be a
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
			err = fmt.Errorf("Foundation: bind symbol %s: %v", name, r)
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

var _nSAllHashTableObjects func(table NSHashTable) NSArray
var _nSAllHashTableObjectsErr error

// TryNSAllHashTableObjects is like [NSAllHashTableObjects] but returns an error
// instead of panicking if NSAllHashTableObjects is unavailable at run time.
func TryNSAllHashTableObjects(table NSHashTable) (NSArray, error) {
	if _nSAllHashTableObjects == nil {
		return NSArray{}, symbolCallError("NSAllHashTableObjects", "10.0", _nSAllHashTableObjectsErr)
	}
	return _nSAllHashTableObjects(table), nil
}

// NSAllHashTableObjects returns all of the elements in the specified hash table.
//
// It panics if NSAllHashTableObjects is unavailable at run time;
// use [TryNSAllHashTableObjects] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/Foundation/NSAllHashTableObjects(_:)
func NSAllHashTableObjects(table NSHashTable) NSArray {
	result, callErr := TryNSAllHashTableObjects(table)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nSAllMapTableKeys func(table NSMapTable) NSArray
var _nSAllMapTableKeysErr error

// TryNSAllMapTableKeys is like [NSAllMapTableKeys] but returns an error
// instead of panicking if NSAllMapTableKeys is unavailable at run time.
func TryNSAllMapTableKeys(table NSMapTable) (NSArray, error) {
	if _nSAllMapTableKeys == nil {
		return NSArray{}, symbolCallError("NSAllMapTableKeys", "10.0", _nSAllMapTableKeysErr)
	}
	return _nSAllMapTableKeys(table), nil
}

// NSAllMapTableKeys returns all of the keys in the specified map table.
//
// It panics if NSAllMapTableKeys is unavailable at run time;
// use [TryNSAllMapTableKeys] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/Foundation/NSAllMapTableKeys(_:)
func NSAllMapTableKeys(table NSMapTable) NSArray {
	result, callErr := TryNSAllMapTableKeys(table)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nSAllMapTableValues func(table NSMapTable) NSArray
var _nSAllMapTableValuesErr error

// TryNSAllMapTableValues is like [NSAllMapTableValues] but returns an error
// instead of panicking if NSAllMapTableValues is unavailable at run time.
func TryNSAllMapTableValues(table NSMapTable) (NSArray, error) {
	if _nSAllMapTableValues == nil {
		return NSArray{}, symbolCallError("NSAllMapTableValues", "10.0", _nSAllMapTableValuesErr)
	}
	return _nSAllMapTableValues(table), nil
}

// NSAllMapTableValues returns all of the values in the specified table.
//
// It panics if NSAllMapTableValues is unavailable at run time;
// use [TryNSAllMapTableValues] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/Foundation/NSAllMapTableValues(_:)
func NSAllMapTableValues(table NSMapTable) NSArray {
	result, callErr := TryNSAllMapTableValues(table)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nSAllocateCollectableSymbol uintptr
var _nSAllocateCollectableErr error

// TryNSAllocateCollectable is like [NSAllocateCollectable] but returns an error
// instead of panicking if NSAllocateCollectable is unavailable at run time.
func TryNSAllocateCollectable(size uint, options uint) (unsafe.Pointer, error) {
	if _nSAllocateCollectableSymbol == 0 {
		return nil, symbolCallError("NSAllocateCollectable", "10.0", _nSAllocateCollectableErr)
	}
	_r1 := appleffi.Call2(_nSAllocateCollectableSymbol, uintptr(size), uintptr(options))
	return *(*unsafe.Pointer)(unsafe.Pointer(&_r1)), nil
}

// NSAllocateCollectable allocates collectable memory.
//
// It panics if NSAllocateCollectable is unavailable at run time;
// use [TryNSAllocateCollectable] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Garbage collection is deprecated in OS X v10.8; instead,you should use AutomaticReference Counting—see [Transitioning to ARC Release Notes](<https://developer.apple.com/library/archive/releasenotes/ObjectiveC/RN-TransitioningToARC/Introduction/Introduction.html#//apple_ref/doc/uid/TP40011226>).
//
// See: https://developer.apple.com/documentation/Foundation/NSAllocateCollectable
func NSAllocateCollectable(size uint, options uint) unsafe.Pointer {
	result, callErr := TryNSAllocateCollectable(size, options)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nSAllocateMemoryPagesSymbol uintptr
var _nSAllocateMemoryPagesErr error

// TryNSAllocateMemoryPages is like [NSAllocateMemoryPages] but returns an error
// instead of panicking if NSAllocateMemoryPages is unavailable at run time.
func TryNSAllocateMemoryPages(bytes uint) (unsafe.Pointer, error) {
	if _nSAllocateMemoryPagesSymbol == 0 {
		return nil, symbolCallError("NSAllocateMemoryPages", "10.0", _nSAllocateMemoryPagesErr)
	}
	_r1 := appleffi.Call1(_nSAllocateMemoryPagesSymbol, uintptr(bytes))
	return *(*unsafe.Pointer)(unsafe.Pointer(&_r1)), nil
}

// NSAllocateMemoryPages allocates a new block of memory.
//
// It panics if NSAllocateMemoryPages is unavailable at run time;
// use [TryNSAllocateMemoryPages] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/Foundation/NSAllocateMemoryPages(_:)
func NSAllocateMemoryPages(bytes uint) unsafe.Pointer {
	result, callErr := TryNSAllocateMemoryPages(bytes)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nSAllocateObject func(aClass objc.Class, extraBytes uint, zone *NSZone) objectivec.Object
var _nSAllocateObjectErr error

// TryNSAllocateObject is like [NSAllocateObject] but returns an error
// instead of panicking if NSAllocateObject is unavailable at run time.
func TryNSAllocateObject(aClass objc.Class, extraBytes uint, zone *NSZone) (objectivec.Object, error) {
	if _nSAllocateObject == nil {
		return objectivec.Object{}, symbolCallError("NSAllocateObject", "10.0", _nSAllocateObjectErr)
	}
	return _nSAllocateObject(aClass, extraBytes, zone), nil
}

// NSAllocateObject creates and returns a new instance of a given class.
//
// It panics if NSAllocateObject is unavailable at run time;
// use [TryNSAllocateObject] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/Foundation/NSAllocateObject
func NSAllocateObject(aClass objc.Class, extraBytes uint, zone *NSZone) objectivec.Object {
	result, callErr := TryNSAllocateObject(aClass, extraBytes, zone)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nSClassFromString func(aClassName NSString) objc.Class
var _nSClassFromStringErr error

// TryNSClassFromString is like [NSClassFromString] but returns an error
// instead of panicking if NSClassFromString is unavailable at run time.
func TryNSClassFromString(aClassName NSString) (objc.Class, error) {
	if _nSClassFromString == nil {
		return 0, symbolCallError("NSClassFromString", "10.0", _nSClassFromStringErr)
	}
	return _nSClassFromString(aClassName), nil
}

// NSClassFromString obtains a class by name.
//
// It panics if NSClassFromString is unavailable at run time;
// use [TryNSClassFromString] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/Foundation/NSClassFromString(_:)
func NSClassFromString(aClassName NSString) objc.Class {
	result, callErr := TryNSClassFromString(aClassName)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nSCompareHashTables func(table1 NSHashTable, table2 NSHashTable) bool
var _nSCompareHashTablesErr error

// TryNSCompareHashTables is like [NSCompareHashTables] but returns an error
// instead of panicking if NSCompareHashTables is unavailable at run time.
func TryNSCompareHashTables(table1 NSHashTable, table2 NSHashTable) (bool, error) {
	if _nSCompareHashTables == nil {
		return false, symbolCallError("NSCompareHashTables", "10.0", _nSCompareHashTablesErr)
	}
	return _nSCompareHashTables(table1, table2), nil
}

// NSCompareHashTables returns a Boolean value that indicates whether the elements of two hash tables are equal.
//
// It panics if NSCompareHashTables is unavailable at run time;
// use [TryNSCompareHashTables] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/Foundation/NSCompareHashTables(_:_:)
func NSCompareHashTables(table1 NSHashTable, table2 NSHashTable) bool {
	result, callErr := TryNSCompareHashTables(table1, table2)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nSCompareMapTables func(table1 NSMapTable, table2 NSMapTable) bool
var _nSCompareMapTablesErr error

// TryNSCompareMapTables is like [NSCompareMapTables] but returns an error
// instead of panicking if NSCompareMapTables is unavailable at run time.
func TryNSCompareMapTables(table1 NSMapTable, table2 NSMapTable) (bool, error) {
	if _nSCompareMapTables == nil {
		return false, symbolCallError("NSCompareMapTables", "10.0", _nSCompareMapTablesErr)
	}
	return _nSCompareMapTables(table1, table2), nil
}

// NSCompareMapTables compares the elements of two map tables for equality.
//
// It panics if NSCompareMapTables is unavailable at run time;
// use [TryNSCompareMapTables] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/Foundation/NSCompareMapTables(_:_:)
func NSCompareMapTables(table1 NSMapTable, table2 NSMapTable) bool {
	result, callErr := TryNSCompareMapTables(table1, table2)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

// NSContainsRect returns a Boolean value that indicates whether one rectangle completely encloses another.
//
// See: https://developer.apple.com/documentation/Foundation/NSContainsRect(_:_:)
func NSContainsRect(aRect corefoundation.CGRect, bRect corefoundation.CGRect) bool {
	return nsContainsRect(aRect, bRect)
}

var _nSCopyHashTableWithZone func(table NSHashTable, zone *NSZone) NSHashTable
var _nSCopyHashTableWithZoneErr error

// TryNSCopyHashTableWithZone is like [NSCopyHashTableWithZone] but returns an error
// instead of panicking if NSCopyHashTableWithZone is unavailable at run time.
func TryNSCopyHashTableWithZone(table NSHashTable, zone *NSZone) (NSHashTable, error) {
	if _nSCopyHashTableWithZone == nil {
		return NSHashTable{}, symbolCallError("NSCopyHashTableWithZone", "10.0", _nSCopyHashTableWithZoneErr)
	}
	return _nSCopyHashTableWithZone(table, zone), nil
}

// NSCopyHashTableWithZone performs a shallow copy of the specified hash table.
//
// It panics if NSCopyHashTableWithZone is unavailable at run time;
// use [TryNSCopyHashTableWithZone] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/Foundation/NSCopyHashTableWithZone(_:_:)
func NSCopyHashTableWithZone(table NSHashTable, zone *NSZone) NSHashTable {
	result, callErr := TryNSCopyHashTableWithZone(table, zone)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nSCopyMapTableWithZone func(table NSMapTable, zone *NSZone) NSMapTable
var _nSCopyMapTableWithZoneErr error

// TryNSCopyMapTableWithZone is like [NSCopyMapTableWithZone] but returns an error
// instead of panicking if NSCopyMapTableWithZone is unavailable at run time.
func TryNSCopyMapTableWithZone(table NSMapTable, zone *NSZone) (NSMapTable, error) {
	if _nSCopyMapTableWithZone == nil {
		return NSMapTable{}, symbolCallError("NSCopyMapTableWithZone", "10.0", _nSCopyMapTableWithZoneErr)
	}
	return _nSCopyMapTableWithZone(table, zone), nil
}

// NSCopyMapTableWithZone performs a shallow copy of the specified map table.
//
// It panics if NSCopyMapTableWithZone is unavailable at run time;
// use [TryNSCopyMapTableWithZone] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/Foundation/NSCopyMapTableWithZone(_:_:)
func NSCopyMapTableWithZone(table NSMapTable, zone *NSZone) NSMapTable {
	result, callErr := TryNSCopyMapTableWithZone(table, zone)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nSCopyMemoryPagesSymbol uintptr
var _nSCopyMemoryPagesErr error

// TryNSCopyMemoryPages is like [NSCopyMemoryPages] but returns an error
// instead of panicking if NSCopyMemoryPages is unavailable at run time.
func TryNSCopyMemoryPages(source unsafe.Pointer, dest unsafe.Pointer, bytes uint) error {
	if _nSCopyMemoryPagesSymbol == 0 {
		return symbolCallError("NSCopyMemoryPages", "10.0", _nSCopyMemoryPagesErr)
	}
	appleffi.Call3(_nSCopyMemoryPagesSymbol, uintptr(source), uintptr(dest), uintptr(bytes))
	return nil
}

// NSCopyMemoryPages copies a block of memory.
//
// It panics if NSCopyMemoryPages is unavailable at run time;
// use [TryNSCopyMemoryPages] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/Foundation/NSCopyMemoryPages(_:_:_:)
func NSCopyMemoryPages(source unsafe.Pointer, dest unsafe.Pointer, bytes uint) {
	if callErr := TryNSCopyMemoryPages(source, dest, bytes); callErr != nil {
		panic(callErr)
	}
}

var _nSCopyObject func(object objectivec.Object, extraBytes uint, zone *NSZone) objectivec.Object
var _nSCopyObjectErr error

// TryNSCopyObject is like [NSCopyObject] but returns an error
// instead of panicking if NSCopyObject is unavailable at run time.
func TryNSCopyObject(object objectivec.Object, extraBytes uint, zone *NSZone) (objectivec.Object, error) {
	if _nSCopyObject == nil {
		return objectivec.Object{}, symbolCallError("NSCopyObject", "10.0", _nSCopyObjectErr)
	}
	return _nSCopyObject(object, extraBytes, zone), nil
}

// NSCopyObject creates an exact copy of an object.
//
// It panics if NSCopyObject is unavailable at run time;
// use [TryNSCopyObject] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.8.
//
// See: https://developer.apple.com/documentation/Foundation/NSCopyObject
func NSCopyObject(object objectivec.Object, extraBytes uint, zone *NSZone) objectivec.Object {
	result, callErr := TryNSCopyObject(object, extraBytes, zone)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nSCountFramesSymbol uintptr
var _nSCountFramesErr error

// TryNSCountFrames is like [NSCountFrames] but returns an error
// instead of panicking if NSCountFrames is unavailable at run time.
func TryNSCountFrames() (uint, error) {
	if _nSCountFramesSymbol == 0 {
		return 0, symbolCallError("NSCountFrames", "10.0", _nSCountFramesErr)
	}
	_r1 := appleffi.Call0(_nSCountFramesSymbol)
	return uint(_r1), nil
}

// NSCountFrames returns the number of call frames on the stack.
//
// It panics if NSCountFrames is unavailable at run time;
// use [TryNSCountFrames] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/Foundation/NSCountFrames
func NSCountFrames() uint {
	result, callErr := TryNSCountFrames()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nSCountHashTable func(table NSHashTable) uint
var _nSCountHashTableErr error

// TryNSCountHashTable is like [NSCountHashTable] but returns an error
// instead of panicking if NSCountHashTable is unavailable at run time.
func TryNSCountHashTable(table NSHashTable) (uint, error) {
	if _nSCountHashTable == nil {
		return 0, symbolCallError("NSCountHashTable", "10.0", _nSCountHashTableErr)
	}
	return _nSCountHashTable(table), nil
}

// NSCountHashTable returns the number of elements in a hash table.
//
// It panics if NSCountHashTable is unavailable at run time;
// use [TryNSCountHashTable] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/Foundation/NSCountHashTable(_:)
func NSCountHashTable(table NSHashTable) uint {
	result, callErr := TryNSCountHashTable(table)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nSCountMapTable func(table NSMapTable) uint
var _nSCountMapTableErr error

// TryNSCountMapTable is like [NSCountMapTable] but returns an error
// instead of panicking if NSCountMapTable is unavailable at run time.
func TryNSCountMapTable(table NSMapTable) (uint, error) {
	if _nSCountMapTable == nil {
		return 0, symbolCallError("NSCountMapTable", "10.0", _nSCountMapTableErr)
	}
	return _nSCountMapTable(table), nil
}

// NSCountMapTable returns the number of elements in a map table.
//
// It panics if NSCountMapTable is unavailable at run time;
// use [TryNSCountMapTable] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/Foundation/NSCountMapTable(_:)
func NSCountMapTable(table NSMapTable) uint {
	result, callErr := TryNSCountMapTable(table)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nSCreateHashTable func(callBacks NSHashTableCallBacks, capacity uint) NSHashTable
var _nSCreateHashTableErr error

// TryNSCreateHashTable is like [NSCreateHashTable] but returns an error
// instead of panicking if NSCreateHashTable is unavailable at run time.
func TryNSCreateHashTable(callBacks NSHashTableCallBacks, capacity uint) (NSHashTable, error) {
	if _nSCreateHashTable == nil {
		return NSHashTable{}, symbolCallError("NSCreateHashTable", "10.0", _nSCreateHashTableErr)
	}
	return _nSCreateHashTable(callBacks, capacity), nil
}

// NSCreateHashTable creates and returns a new hash table.
//
// It panics if NSCreateHashTable is unavailable at run time;
// use [TryNSCreateHashTable] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/Foundation/NSCreateHashTable(_:_:)
func NSCreateHashTable(callBacks NSHashTableCallBacks, capacity uint) NSHashTable {
	result, callErr := TryNSCreateHashTable(callBacks, capacity)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nSCreateHashTableWithZone func(callBacks NSHashTableCallBacks, capacity uint, zone *NSZone) NSHashTable
var _nSCreateHashTableWithZoneErr error

// TryNSCreateHashTableWithZone is like [NSCreateHashTableWithZone] but returns an error
// instead of panicking if NSCreateHashTableWithZone is unavailable at run time.
func TryNSCreateHashTableWithZone(callBacks NSHashTableCallBacks, capacity uint, zone *NSZone) (NSHashTable, error) {
	if _nSCreateHashTableWithZone == nil {
		return NSHashTable{}, symbolCallError("NSCreateHashTableWithZone", "10.0", _nSCreateHashTableWithZoneErr)
	}
	return _nSCreateHashTableWithZone(callBacks, capacity, zone), nil
}

// NSCreateHashTableWithZone creates a new hash table in a given zone.
//
// It panics if NSCreateHashTableWithZone is unavailable at run time;
// use [TryNSCreateHashTableWithZone] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/Foundation/NSCreateHashTableWithZone(_:_:_:)
func NSCreateHashTableWithZone(callBacks NSHashTableCallBacks, capacity uint, zone *NSZone) NSHashTable {
	result, callErr := TryNSCreateHashTableWithZone(callBacks, capacity, zone)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nSCreateMapTable func(keyCallBacks NSMapTableKeyCallBacks, valueCallBacks NSMapTableValueCallBacks, capacity uint) NSMapTable
var _nSCreateMapTableErr error

// TryNSCreateMapTable is like [NSCreateMapTable] but returns an error
// instead of panicking if NSCreateMapTable is unavailable at run time.
func TryNSCreateMapTable(keyCallBacks NSMapTableKeyCallBacks, valueCallBacks NSMapTableValueCallBacks, capacity uint) (NSMapTable, error) {
	if _nSCreateMapTable == nil {
		return NSMapTable{}, symbolCallError("NSCreateMapTable", "10.0", _nSCreateMapTableErr)
	}
	return _nSCreateMapTable(keyCallBacks, valueCallBacks, capacity), nil
}

// NSCreateMapTable creates a new map table in the default zone.
//
// It panics if NSCreateMapTable is unavailable at run time;
// use [TryNSCreateMapTable] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/Foundation/NSCreateMapTable(_:_:_:)
func NSCreateMapTable(keyCallBacks NSMapTableKeyCallBacks, valueCallBacks NSMapTableValueCallBacks, capacity uint) NSMapTable {
	result, callErr := TryNSCreateMapTable(keyCallBacks, valueCallBacks, capacity)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nSCreateMapTableWithZone func(keyCallBacks NSMapTableKeyCallBacks, valueCallBacks NSMapTableValueCallBacks, capacity uint, zone *NSZone) NSMapTable
var _nSCreateMapTableWithZoneErr error

// TryNSCreateMapTableWithZone is like [NSCreateMapTableWithZone] but returns an error
// instead of panicking if NSCreateMapTableWithZone is unavailable at run time.
func TryNSCreateMapTableWithZone(keyCallBacks NSMapTableKeyCallBacks, valueCallBacks NSMapTableValueCallBacks, capacity uint, zone *NSZone) (NSMapTable, error) {
	if _nSCreateMapTableWithZone == nil {
		return NSMapTable{}, symbolCallError("NSCreateMapTableWithZone", "10.0", _nSCreateMapTableWithZoneErr)
	}
	return _nSCreateMapTableWithZone(keyCallBacks, valueCallBacks, capacity, zone), nil
}

// NSCreateMapTableWithZone creates a new map table in the specified zone.
//
// It panics if NSCreateMapTableWithZone is unavailable at run time;
// use [TryNSCreateMapTableWithZone] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/Foundation/NSCreateMapTableWithZone(_:_:_:_:)
func NSCreateMapTableWithZone(keyCallBacks NSMapTableKeyCallBacks, valueCallBacks NSMapTableValueCallBacks, capacity uint, zone *NSZone) NSMapTable {
	result, callErr := TryNSCreateMapTableWithZone(keyCallBacks, valueCallBacks, capacity, zone)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nSCreateZoneSymbol uintptr
var _nSCreateZoneErr error

// TryNSCreateZone is like [NSCreateZone] but returns an error
// instead of panicking if NSCreateZone is unavailable at run time.
func TryNSCreateZone(startSize uint, granularity uint, canFree bool) (*NSZone, error) {
	if _nSCreateZoneSymbol == 0 {
		return nil, symbolCallError("NSCreateZone", "10.0", _nSCreateZoneErr)
	}
	_r1 := appleffi.Call3(_nSCreateZoneSymbol, uintptr(startSize), uintptr(granularity), ffiBoolToUintptr(canFree))
	return *(*(*NSZone))(unsafe.Pointer(&_r1)), nil
}

// NSCreateZone creates a new zone.
//
// It panics if NSCreateZone is unavailable at run time;
// use [TryNSCreateZone] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Zones are ignored on iOS and 64-bit runtime in macOS. You should not use zones in current development.
//
// See: https://developer.apple.com/documentation/Foundation/NSCreateZone
func NSCreateZone(startSize uint, granularity uint, canFree bool) *NSZone {
	result, callErr := TryNSCreateZone(startSize, granularity, canFree)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nSDeallocateMemoryPagesSymbol uintptr
var _nSDeallocateMemoryPagesErr error

// TryNSDeallocateMemoryPages is like [NSDeallocateMemoryPages] but returns an error
// instead of panicking if NSDeallocateMemoryPages is unavailable at run time.
func TryNSDeallocateMemoryPages(ptr unsafe.Pointer, bytes uint) error {
	if _nSDeallocateMemoryPagesSymbol == 0 {
		return symbolCallError("NSDeallocateMemoryPages", "10.0", _nSDeallocateMemoryPagesErr)
	}
	appleffi.Call2(_nSDeallocateMemoryPagesSymbol, uintptr(ptr), uintptr(bytes))
	return nil
}

// NSDeallocateMemoryPages deallocates the specified block of memory.
//
// It panics if NSDeallocateMemoryPages is unavailable at run time;
// use [TryNSDeallocateMemoryPages] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/Foundation/NSDeallocateMemoryPages(_:_:)
func NSDeallocateMemoryPages(ptr unsafe.Pointer, bytes uint) {
	if callErr := TryNSDeallocateMemoryPages(ptr, bytes); callErr != nil {
		panic(callErr)
	}
}

var _nSDeallocateObject func(object objectivec.Object)
var _nSDeallocateObjectErr error

// TryNSDeallocateObject is like [NSDeallocateObject] but returns an error
// instead of panicking if NSDeallocateObject is unavailable at run time.
func TryNSDeallocateObject(object objectivec.Object) error {
	if _nSDeallocateObject == nil {
		return symbolCallError("NSDeallocateObject", "10.0", _nSDeallocateObjectErr)
	}
	_nSDeallocateObject(object)
	return nil
}

// NSDeallocateObject destroys an existing object.
//
// It panics if NSDeallocateObject is unavailable at run time;
// use [TryNSDeallocateObject] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/Foundation/NSDeallocateObject
func NSDeallocateObject(object objectivec.Object) {
	if callErr := TryNSDeallocateObject(object); callErr != nil {
		panic(callErr)
	}
}

var _nSDecimalAddSymbol uintptr
var _nSDecimalAddErr error

// TryNSDecimalAdd is like [NSDecimalAdd] but returns an error
// instead of panicking if NSDecimalAdd is unavailable at run time.
func TryNSDecimalAdd(result *NSDecimal, leftOperand *NSDecimal, rightOperand *NSDecimal, roundingMode NSRoundingMode) (NSCalculationError, error) {
	if _nSDecimalAddSymbol == 0 {
		return *new(NSCalculationError), symbolCallError("NSDecimalAdd", "10.0", _nSDecimalAddErr)
	}
	_r1 := appleffi.Call4(_nSDecimalAddSymbol, uintptr(unsafe.Pointer(result)), uintptr(unsafe.Pointer(leftOperand)), uintptr(unsafe.Pointer(rightOperand)), uintptr(roundingMode))
	return NSCalculationError(_r1), nil
}

// NSDecimalAdd adds two decimal values.
//
// It panics if NSDecimalAdd is unavailable at run time;
// use [TryNSDecimalAdd] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/Foundation/NSDecimalAdd(_:_:_:_:)
func NSDecimalAdd(result *NSDecimal, leftOperand *NSDecimal, rightOperand *NSDecimal, roundingMode NSRoundingMode) NSCalculationError {
	result0, callErr := TryNSDecimalAdd(result, leftOperand, rightOperand, roundingMode)
	if callErr != nil {
		panic(callErr)
	}
	return result0
}

var _nSDecimalCompactSymbol uintptr
var _nSDecimalCompactErr error

// TryNSDecimalCompact is like [NSDecimalCompact] but returns an error
// instead of panicking if NSDecimalCompact is unavailable at run time.
func TryNSDecimalCompact(number *NSDecimal) error {
	if _nSDecimalCompactSymbol == 0 {
		return symbolCallError("NSDecimalCompact", "10.0", _nSDecimalCompactErr)
	}
	appleffi.Call1(_nSDecimalCompactSymbol, uintptr(unsafe.Pointer(number)))
	return nil
}

// NSDecimalCompact compacts the decimal structure for efficiency.
//
// It panics if NSDecimalCompact is unavailable at run time;
// use [TryNSDecimalCompact] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/Foundation/NSDecimalCompact(_:)
func NSDecimalCompact(number *NSDecimal) {
	if callErr := TryNSDecimalCompact(number); callErr != nil {
		panic(callErr)
	}
}

var _nSDecimalCompareSymbol uintptr
var _nSDecimalCompareErr error

// TryNSDecimalCompare is like [NSDecimalCompare] but returns an error
// instead of panicking if NSDecimalCompare is unavailable at run time.
func TryNSDecimalCompare(leftOperand *NSDecimal, rightOperand *NSDecimal) (NSComparisonResult, error) {
	if _nSDecimalCompareSymbol == 0 {
		return *new(NSComparisonResult), symbolCallError("NSDecimalCompare", "10.0", _nSDecimalCompareErr)
	}
	_r1 := appleffi.Call2(_nSDecimalCompareSymbol, uintptr(unsafe.Pointer(leftOperand)), uintptr(unsafe.Pointer(rightOperand)))
	return NSComparisonResult(_r1), nil
}

// NSDecimalCompare compares two decimal values.
//
// It panics if NSDecimalCompare is unavailable at run time;
// use [TryNSDecimalCompare] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/Foundation/NSDecimalCompare(_:_:)
func NSDecimalCompare(leftOperand *NSDecimal, rightOperand *NSDecimal) NSComparisonResult {
	result, callErr := TryNSDecimalCompare(leftOperand, rightOperand)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nSDecimalCopySymbol uintptr
var _nSDecimalCopyErr error

// TryNSDecimalCopy is like [NSDecimalCopy] but returns an error
// instead of panicking if NSDecimalCopy is unavailable at run time.
func TryNSDecimalCopy(destination *NSDecimal, source *NSDecimal) error {
	if _nSDecimalCopySymbol == 0 {
		return symbolCallError("NSDecimalCopy", "10.0", _nSDecimalCopyErr)
	}
	appleffi.Call2(_nSDecimalCopySymbol, uintptr(unsafe.Pointer(destination)), uintptr(unsafe.Pointer(source)))
	return nil
}

// NSDecimalCopy copies the value of a decimal number.
//
// It panics if NSDecimalCopy is unavailable at run time;
// use [TryNSDecimalCopy] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/Foundation/NSDecimalCopy(_:_:)
func NSDecimalCopy(destination *NSDecimal, source *NSDecimal) {
	if callErr := TryNSDecimalCopy(destination, source); callErr != nil {
		panic(callErr)
	}
}

var _nSDecimalDivideSymbol uintptr
var _nSDecimalDivideErr error

// TryNSDecimalDivide is like [NSDecimalDivide] but returns an error
// instead of panicking if NSDecimalDivide is unavailable at run time.
func TryNSDecimalDivide(result *NSDecimal, leftOperand *NSDecimal, rightOperand *NSDecimal, roundingMode NSRoundingMode) (NSCalculationError, error) {
	if _nSDecimalDivideSymbol == 0 {
		return *new(NSCalculationError), symbolCallError("NSDecimalDivide", "10.0", _nSDecimalDivideErr)
	}
	_r1 := appleffi.Call4(_nSDecimalDivideSymbol, uintptr(unsafe.Pointer(result)), uintptr(unsafe.Pointer(leftOperand)), uintptr(unsafe.Pointer(rightOperand)), uintptr(roundingMode))
	return NSCalculationError(_r1), nil
}

// NSDecimalDivide divides one decimal value by another.
//
// It panics if NSDecimalDivide is unavailable at run time;
// use [TryNSDecimalDivide] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/Foundation/NSDecimalDivide(_:_:_:_:)
func NSDecimalDivide(result *NSDecimal, leftOperand *NSDecimal, rightOperand *NSDecimal, roundingMode NSRoundingMode) NSCalculationError {
	result0, callErr := TryNSDecimalDivide(result, leftOperand, rightOperand, roundingMode)
	if callErr != nil {
		panic(callErr)
	}
	return result0
}

var _nSDecimalMultiplySymbol uintptr
var _nSDecimalMultiplyErr error

// TryNSDecimalMultiply is like [NSDecimalMultiply] but returns an error
// instead of panicking if NSDecimalMultiply is unavailable at run time.
func TryNSDecimalMultiply(result *NSDecimal, leftOperand *NSDecimal, rightOperand *NSDecimal, roundingMode NSRoundingMode) (NSCalculationError, error) {
	if _nSDecimalMultiplySymbol == 0 {
		return *new(NSCalculationError), symbolCallError("NSDecimalMultiply", "10.0", _nSDecimalMultiplyErr)
	}
	_r1 := appleffi.Call4(_nSDecimalMultiplySymbol, uintptr(unsafe.Pointer(result)), uintptr(unsafe.Pointer(leftOperand)), uintptr(unsafe.Pointer(rightOperand)), uintptr(roundingMode))
	return NSCalculationError(_r1), nil
}

// NSDecimalMultiply multiplies two decimal numbers together.
//
// It panics if NSDecimalMultiply is unavailable at run time;
// use [TryNSDecimalMultiply] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/Foundation/NSDecimalMultiply(_:_:_:_:)
func NSDecimalMultiply(result *NSDecimal, leftOperand *NSDecimal, rightOperand *NSDecimal, roundingMode NSRoundingMode) NSCalculationError {
	result0, callErr := TryNSDecimalMultiply(result, leftOperand, rightOperand, roundingMode)
	if callErr != nil {
		panic(callErr)
	}
	return result0
}

var _nSDecimalMultiplyByPowerOf10Symbol uintptr
var _nSDecimalMultiplyByPowerOf10Err error

// TryNSDecimalMultiplyByPowerOf10 is like [NSDecimalMultiplyByPowerOf10] but returns an error
// instead of panicking if NSDecimalMultiplyByPowerOf10 is unavailable at run time.
func TryNSDecimalMultiplyByPowerOf10(result *NSDecimal, number *NSDecimal, power int16, roundingMode NSRoundingMode) (NSCalculationError, error) {
	if _nSDecimalMultiplyByPowerOf10Symbol == 0 {
		return *new(NSCalculationError), symbolCallError("NSDecimalMultiplyByPowerOf10", "10.0", _nSDecimalMultiplyByPowerOf10Err)
	}
	_r1 := appleffi.Call4(_nSDecimalMultiplyByPowerOf10Symbol, uintptr(unsafe.Pointer(result)), uintptr(unsafe.Pointer(number)), uintptr(power), uintptr(roundingMode))
	return NSCalculationError(_r1), nil
}

// NSDecimalMultiplyByPowerOf10 multiplies a decimal by the specified power of 10.
//
// It panics if NSDecimalMultiplyByPowerOf10 is unavailable at run time;
// use [TryNSDecimalMultiplyByPowerOf10] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/Foundation/NSDecimalMultiplyByPowerOf10(_:_:_:_:)
func NSDecimalMultiplyByPowerOf10(result *NSDecimal, number *NSDecimal, power int16, roundingMode NSRoundingMode) NSCalculationError {
	result0, callErr := TryNSDecimalMultiplyByPowerOf10(result, number, power, roundingMode)
	if callErr != nil {
		panic(callErr)
	}
	return result0
}

var _nSDecimalNormalizeSymbol uintptr
var _nSDecimalNormalizeErr error

// TryNSDecimalNormalize is like [NSDecimalNormalize] but returns an error
// instead of panicking if NSDecimalNormalize is unavailable at run time.
func TryNSDecimalNormalize(number1 *NSDecimal, number2 *NSDecimal, roundingMode NSRoundingMode) (NSCalculationError, error) {
	if _nSDecimalNormalizeSymbol == 0 {
		return *new(NSCalculationError), symbolCallError("NSDecimalNormalize", "10.0", _nSDecimalNormalizeErr)
	}
	_r1 := appleffi.Call3(_nSDecimalNormalizeSymbol, uintptr(unsafe.Pointer(number1)), uintptr(unsafe.Pointer(number2)), uintptr(roundingMode))
	return NSCalculationError(_r1), nil
}

// NSDecimalNormalize normalizes the internal format of two decimal numbers to simplify later operations.
//
// It panics if NSDecimalNormalize is unavailable at run time;
// use [TryNSDecimalNormalize] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/Foundation/NSDecimalNormalize(_:_:_:)
func NSDecimalNormalize(number1 *NSDecimal, number2 *NSDecimal, roundingMode NSRoundingMode) NSCalculationError {
	result, callErr := TryNSDecimalNormalize(number1, number2, roundingMode)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nSDecimalPowerSymbol uintptr
var _nSDecimalPowerErr error

// TryNSDecimalPower is like [NSDecimalPower] but returns an error
// instead of panicking if NSDecimalPower is unavailable at run time.
func TryNSDecimalPower(result *NSDecimal, number *NSDecimal, power uint, roundingMode NSRoundingMode) (NSCalculationError, error) {
	if _nSDecimalPowerSymbol == 0 {
		return *new(NSCalculationError), symbolCallError("NSDecimalPower", "10.0", _nSDecimalPowerErr)
	}
	_r1 := appleffi.Call4(_nSDecimalPowerSymbol, uintptr(unsafe.Pointer(result)), uintptr(unsafe.Pointer(number)), uintptr(power), uintptr(roundingMode))
	return NSCalculationError(_r1), nil
}

// NSDecimalPower raises the decimal value to the specified power.
//
// It panics if NSDecimalPower is unavailable at run time;
// use [TryNSDecimalPower] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/Foundation/NSDecimalPower(_:_:_:_:)
func NSDecimalPower(result *NSDecimal, number *NSDecimal, power uint, roundingMode NSRoundingMode) NSCalculationError {
	result0, callErr := TryNSDecimalPower(result, number, power, roundingMode)
	if callErr != nil {
		panic(callErr)
	}
	return result0
}

var _nSDecimalRoundSymbol uintptr
var _nSDecimalRoundErr error

// TryNSDecimalRound is like [NSDecimalRound] but returns an error
// instead of panicking if NSDecimalRound is unavailable at run time.
func TryNSDecimalRound(result *NSDecimal, number *NSDecimal, scale int, roundingMode NSRoundingMode) error {
	if _nSDecimalRoundSymbol == 0 {
		return symbolCallError("NSDecimalRound", "10.0", _nSDecimalRoundErr)
	}
	appleffi.Call4(_nSDecimalRoundSymbol, uintptr(unsafe.Pointer(result)), uintptr(unsafe.Pointer(number)), uintptr(scale), uintptr(roundingMode))
	return nil
}

// NSDecimalRound rounds off the decimal value.
//
// It panics if NSDecimalRound is unavailable at run time;
// use [TryNSDecimalRound] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/Foundation/NSDecimalRound(_:_:_:_:)
func NSDecimalRound(result *NSDecimal, number *NSDecimal, scale int, roundingMode NSRoundingMode) {
	if callErr := TryNSDecimalRound(result, number, scale, roundingMode); callErr != nil {
		panic(callErr)
	}
}

var _nSDecimalString func(dcm *NSDecimal, locale objectivec.Object) NSString
var _nSDecimalStringErr error

// TryNSDecimalString is like [NSDecimalString] but returns an error
// instead of panicking if NSDecimalString is unavailable at run time.
func TryNSDecimalString(dcm *NSDecimal, locale objectivec.Object) (NSString, error) {
	if _nSDecimalString == nil {
		return NSString{}, symbolCallError("NSDecimalString", "10.0", _nSDecimalStringErr)
	}
	return _nSDecimalString(dcm, locale), nil
}

// NSDecimalString returns a string representation of the decimal value appropriate for the specified locale.
//
// It panics if NSDecimalString is unavailable at run time;
// use [TryNSDecimalString] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/Foundation/NSDecimalString(_:_:)
func NSDecimalString(dcm *NSDecimal, locale objectivec.Object) NSString {
	result, callErr := TryNSDecimalString(dcm, locale)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nSDecimalSubtractSymbol uintptr
var _nSDecimalSubtractErr error

// TryNSDecimalSubtract is like [NSDecimalSubtract] but returns an error
// instead of panicking if NSDecimalSubtract is unavailable at run time.
func TryNSDecimalSubtract(result *NSDecimal, leftOperand *NSDecimal, rightOperand *NSDecimal, roundingMode NSRoundingMode) (NSCalculationError, error) {
	if _nSDecimalSubtractSymbol == 0 {
		return *new(NSCalculationError), symbolCallError("NSDecimalSubtract", "10.0", _nSDecimalSubtractErr)
	}
	_r1 := appleffi.Call4(_nSDecimalSubtractSymbol, uintptr(unsafe.Pointer(result)), uintptr(unsafe.Pointer(leftOperand)), uintptr(unsafe.Pointer(rightOperand)), uintptr(roundingMode))
	return NSCalculationError(_r1), nil
}

// NSDecimalSubtract subtracts one decimal value from another.
//
// It panics if NSDecimalSubtract is unavailable at run time;
// use [TryNSDecimalSubtract] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/Foundation/NSDecimalSubtract(_:_:_:_:)
func NSDecimalSubtract(result *NSDecimal, leftOperand *NSDecimal, rightOperand *NSDecimal, roundingMode NSRoundingMode) NSCalculationError {
	result0, callErr := TryNSDecimalSubtract(result, leftOperand, rightOperand, roundingMode)
	if callErr != nil {
		panic(callErr)
	}
	return result0
}

var _nSDecrementExtraRefCountWasZero func(object objectivec.Object) bool
var _nSDecrementExtraRefCountWasZeroErr error

// TryNSDecrementExtraRefCountWasZero is like [NSDecrementExtraRefCountWasZero] but returns an error
// instead of panicking if NSDecrementExtraRefCountWasZero is unavailable at run time.
func TryNSDecrementExtraRefCountWasZero(object objectivec.Object) (bool, error) {
	if _nSDecrementExtraRefCountWasZero == nil {
		return false, symbolCallError("NSDecrementExtraRefCountWasZero", "10.0", _nSDecrementExtraRefCountWasZeroErr)
	}
	return _nSDecrementExtraRefCountWasZero(object), nil
}

// NSDecrementExtraRefCountWasZero decrements the specified object’s reference count.
//
// It panics if NSDecrementExtraRefCountWasZero is unavailable at run time;
// use [TryNSDecrementExtraRefCountWasZero] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/Foundation/NSDecrementExtraRefCountWasZero
func NSDecrementExtraRefCountWasZero(object objectivec.Object) bool {
	result, callErr := TryNSDecrementExtraRefCountWasZero(object)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nSDefaultMallocZoneSymbol uintptr
var _nSDefaultMallocZoneErr error

// TryNSDefaultMallocZone is like [NSDefaultMallocZone] but returns an error
// instead of panicking if NSDefaultMallocZone is unavailable at run time.
func TryNSDefaultMallocZone() (*NSZone, error) {
	if _nSDefaultMallocZoneSymbol == 0 {
		return nil, symbolCallError("NSDefaultMallocZone", "10.0", _nSDefaultMallocZoneErr)
	}
	_r1 := appleffi.Call0(_nSDefaultMallocZoneSymbol)
	return *(*(*NSZone))(unsafe.Pointer(&_r1)), nil
}

// NSDefaultMallocZone returns the default zone.
//
// It panics if NSDefaultMallocZone is unavailable at run time;
// use [TryNSDefaultMallocZone] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Zones are ignored on iOS and 64-bit runtime in macOS. You should not use zones in current development.
//
// See: https://developer.apple.com/documentation/Foundation/NSDefaultMallocZone
func NSDefaultMallocZone() *NSZone {
	result, callErr := TryNSDefaultMallocZone()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

// NSDivideRect divides a rectangle into two new rectangles.
//
// See: https://developer.apple.com/documentation/Foundation/NSDivideRect(_:_:_:_:_:)
func NSDivideRect(inRect corefoundation.CGRect, slice *corefoundation.CGRect, rem *corefoundation.CGRect, amount float64, edge NSRectEdge) {
	nsDivideRect(inRect, slice, rem, amount, edge)
}

// NSEdgeInsetsEqual returns a Boolean value that indicates whether two edge insets structures are equal.
//
// See: https://developer.apple.com/documentation/Foundation/NSEdgeInsetsEqual(_:_:)
func NSEdgeInsetsEqual(aInsets NSEdgeInsets, bInsets NSEdgeInsets) bool {
	return nsEdgeInsetsEqual(aInsets, bInsets)
}

var _nSEndHashTableEnumerationSymbol uintptr
var _nSEndHashTableEnumerationErr error

// TryNSEndHashTableEnumeration is like [NSEndHashTableEnumeration] but returns an error
// instead of panicking if NSEndHashTableEnumeration is unavailable at run time.
func TryNSEndHashTableEnumeration(enumerator *NSHashEnumerator) error {
	if _nSEndHashTableEnumerationSymbol == 0 {
		return symbolCallError("NSEndHashTableEnumeration", "10.0", _nSEndHashTableEnumerationErr)
	}
	appleffi.Call1(_nSEndHashTableEnumerationSymbol, uintptr(unsafe.Pointer(enumerator)))
	return nil
}

// NSEndHashTableEnumeration used when finished with an enumerator.
//
// It panics if NSEndHashTableEnumeration is unavailable at run time;
// use [TryNSEndHashTableEnumeration] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/Foundation/NSEndHashTableEnumeration(_:)
func NSEndHashTableEnumeration(enumerator *NSHashEnumerator) {
	if callErr := TryNSEndHashTableEnumeration(enumerator); callErr != nil {
		panic(callErr)
	}
}

var _nSEndMapTableEnumerationSymbol uintptr
var _nSEndMapTableEnumerationErr error

// TryNSEndMapTableEnumeration is like [NSEndMapTableEnumeration] but returns an error
// instead of panicking if NSEndMapTableEnumeration is unavailable at run time.
func TryNSEndMapTableEnumeration(enumerator *NSMapEnumerator) error {
	if _nSEndMapTableEnumerationSymbol == 0 {
		return symbolCallError("NSEndMapTableEnumeration", "10.0", _nSEndMapTableEnumerationErr)
	}
	appleffi.Call1(_nSEndMapTableEnumerationSymbol, uintptr(unsafe.Pointer(enumerator)))
	return nil
}

// NSEndMapTableEnumeration used when finished with an enumerator.
//
// It panics if NSEndMapTableEnumeration is unavailable at run time;
// use [TryNSEndMapTableEnumeration] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/Foundation/NSEndMapTableEnumeration(_:)
func NSEndMapTableEnumeration(enumerator *NSMapEnumerator) {
	if callErr := TryNSEndMapTableEnumeration(enumerator); callErr != nil {
		panic(callErr)
	}
}

var _nSEnumerateHashTable func(table NSHashTable) NSHashEnumerator
var _nSEnumerateHashTableErr error

// TryNSEnumerateHashTable is like [NSEnumerateHashTable] but returns an error
// instead of panicking if NSEnumerateHashTable is unavailable at run time.
func TryNSEnumerateHashTable(table NSHashTable) (NSHashEnumerator, error) {
	if _nSEnumerateHashTable == nil {
		return NSHashEnumerator{}, symbolCallError("NSEnumerateHashTable", "10.0", _nSEnumerateHashTableErr)
	}
	return _nSEnumerateHashTable(table), nil
}

// NSEnumerateHashTable creates an enumerator for the specified hash table.
//
// It panics if NSEnumerateHashTable is unavailable at run time;
// use [TryNSEnumerateHashTable] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/Foundation/NSEnumerateHashTable(_:)
func NSEnumerateHashTable(table NSHashTable) NSHashEnumerator {
	result, callErr := TryNSEnumerateHashTable(table)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nSEnumerateMapTable func(table NSMapTable) NSMapEnumerator
var _nSEnumerateMapTableErr error

// TryNSEnumerateMapTable is like [NSEnumerateMapTable] but returns an error
// instead of panicking if NSEnumerateMapTable is unavailable at run time.
func TryNSEnumerateMapTable(table NSMapTable) (NSMapEnumerator, error) {
	if _nSEnumerateMapTable == nil {
		return NSMapEnumerator{}, symbolCallError("NSEnumerateMapTable", "10.0", _nSEnumerateMapTableErr)
	}
	return _nSEnumerateMapTable(table), nil
}

// NSEnumerateMapTable creates an enumerator for the specified map table.
//
// It panics if NSEnumerateMapTable is unavailable at run time;
// use [TryNSEnumerateMapTable] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/Foundation/NSEnumerateMapTable(_:)
func NSEnumerateMapTable(table NSMapTable) NSMapEnumerator {
	result, callErr := TryNSEnumerateMapTable(table)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

// NSEqualPoints returns a Boolean value that indicates whether two points are equal.
//
// See: https://developer.apple.com/documentation/Foundation/NSEqualPoints(_:_:)
func NSEqualPoints(aPoint corefoundation.CGPoint, bPoint corefoundation.CGPoint) bool {
	return nsEqualPoints(aPoint, bPoint)
}

// NSEqualRects returns a Boolean value that indicates whether the two rectangles are equal.
//
// See: https://developer.apple.com/documentation/Foundation/NSEqualRects(_:_:)
func NSEqualRects(aRect corefoundation.CGRect, bRect corefoundation.CGRect) bool {
	return nsEqualRects(aRect, bRect)
}

// NSEqualSizes returns a Boolean that indicates whether two size values are equal.
//
// See: https://developer.apple.com/documentation/Foundation/NSEqualSizes(_:_:)
func NSEqualSizes(aSize corefoundation.CGSize, bSize corefoundation.CGSize) bool {
	return nsEqualSizes(aSize, bSize)
}

var _nSExtraRefCount func(object objectivec.Object) uint
var _nSExtraRefCountErr error

// TryNSExtraRefCount is like [NSExtraRefCount] but returns an error
// instead of panicking if NSExtraRefCount is unavailable at run time.
func TryNSExtraRefCount(object objectivec.Object) (uint, error) {
	if _nSExtraRefCount == nil {
		return 0, symbolCallError("NSExtraRefCount", "10.0", _nSExtraRefCountErr)
	}
	return _nSExtraRefCount(object), nil
}

// NSExtraRefCount returns the specified object’s reference count.
//
// It panics if NSExtraRefCount is unavailable at run time;
// use [TryNSExtraRefCount] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/Foundation/NSExtraRefCount
func NSExtraRefCount(object objectivec.Object) uint {
	result, callErr := TryNSExtraRefCount(object)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nSFileTypeForHFSTypeCode func(hfsFileTypeCode uint32) NSString
var _nSFileTypeForHFSTypeCodeErr error

// TryNSFileTypeForHFSTypeCode is like [NSFileTypeForHFSTypeCode] but returns an error
// instead of panicking if NSFileTypeForHFSTypeCode is unavailable at run time.
func TryNSFileTypeForHFSTypeCode(hfsFileTypeCode uint32) (NSString, error) {
	if _nSFileTypeForHFSTypeCode == nil {
		return NSString{}, symbolCallError("NSFileTypeForHFSTypeCode", "10.0", _nSFileTypeForHFSTypeCodeErr)
	}
	return _nSFileTypeForHFSTypeCode(hfsFileTypeCode), nil
}

// NSFileTypeForHFSTypeCode returns a string encoding a file type code.
//
// It panics if NSFileTypeForHFSTypeCode is unavailable at run time;
// use [TryNSFileTypeForHFSTypeCode] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/Foundation/NSFileTypeForHFSTypeCode(_:)
func NSFileTypeForHFSTypeCode(hfsFileTypeCode uint32) NSString {
	result, callErr := TryNSFileTypeForHFSTypeCode(hfsFileTypeCode)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nSFrameAddressSymbol uintptr
var _nSFrameAddressErr error

// TryNSFrameAddress is like [NSFrameAddress] but returns an error
// instead of panicking if NSFrameAddress is unavailable at run time.
func TryNSFrameAddress(frame uint) (unsafe.Pointer, error) {
	if _nSFrameAddressSymbol == 0 {
		return nil, symbolCallError("NSFrameAddress", "10.0", _nSFrameAddressErr)
	}
	_r1 := appleffi.Call1(_nSFrameAddressSymbol, uintptr(frame))
	return *(*unsafe.Pointer)(unsafe.Pointer(&_r1)), nil
}

// NSFrameAddress returns the value of the frame pointer of the specified frame.
//
// It panics if NSFrameAddress is unavailable at run time;
// use [TryNSFrameAddress] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/Foundation/NSFrameAddress
func NSFrameAddress(frame uint) unsafe.Pointer {
	result, callErr := TryNSFrameAddress(frame)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nSFreeHashTable func(table NSHashTable)
var _nSFreeHashTableErr error

// TryNSFreeHashTable is like [NSFreeHashTable] but returns an error
// instead of panicking if NSFreeHashTable is unavailable at run time.
func TryNSFreeHashTable(table NSHashTable) error {
	if _nSFreeHashTable == nil {
		return symbolCallError("NSFreeHashTable", "10.0", _nSFreeHashTableErr)
	}
	_nSFreeHashTable(table)
	return nil
}

// NSFreeHashTable deletes the specified hash table.
//
// It panics if NSFreeHashTable is unavailable at run time;
// use [TryNSFreeHashTable] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/Foundation/NSFreeHashTable(_:)
func NSFreeHashTable(table NSHashTable) {
	if callErr := TryNSFreeHashTable(table); callErr != nil {
		panic(callErr)
	}
}

var _nSFreeMapTable func(table NSMapTable)
var _nSFreeMapTableErr error

// TryNSFreeMapTable is like [NSFreeMapTable] but returns an error
// instead of panicking if NSFreeMapTable is unavailable at run time.
func TryNSFreeMapTable(table NSMapTable) error {
	if _nSFreeMapTable == nil {
		return symbolCallError("NSFreeMapTable", "10.0", _nSFreeMapTableErr)
	}
	_nSFreeMapTable(table)
	return nil
}

// NSFreeMapTable deletes the specified map table.
//
// It panics if NSFreeMapTable is unavailable at run time;
// use [TryNSFreeMapTable] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/Foundation/NSFreeMapTable(_:)
func NSFreeMapTable(table NSMapTable) {
	if callErr := TryNSFreeMapTable(table); callErr != nil {
		panic(callErr)
	}
}

var _nSFullUserName func() NSString
var _nSFullUserNameErr error

// TryNSFullUserName is like [NSFullUserName] but returns an error
// instead of panicking if NSFullUserName is unavailable at run time.
func TryNSFullUserName() (NSString, error) {
	if _nSFullUserName == nil {
		return NSString{}, symbolCallError("NSFullUserName", "10.0", _nSFullUserNameErr)
	}
	return _nSFullUserName(), nil
}

// NSFullUserName returns a string containing the full name of the current user.
//
// It panics if NSFullUserName is unavailable at run time;
// use [TryNSFullUserName] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/Foundation/NSFullUserName()
func NSFullUserName() NSString {
	result, callErr := TryNSFullUserName()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nSGetSizeAndAlignment func(typePtr string, sizep *uint, alignp *uint) *byte
var _nSGetSizeAndAlignmentErr error

// TryNSGetSizeAndAlignment is like [NSGetSizeAndAlignment] but returns an error
// instead of panicking if NSGetSizeAndAlignment is unavailable at run time.
func TryNSGetSizeAndAlignment(typePtr string, sizep *uint, alignp *uint) (*byte, error) {
	if _nSGetSizeAndAlignment == nil {
		return nil, symbolCallError("NSGetSizeAndAlignment", "10.0", _nSGetSizeAndAlignmentErr)
	}
	return _nSGetSizeAndAlignment(typePtr, sizep, alignp), nil
}

// NSGetSizeAndAlignment obtains the actual size and the aligned size of an encoded type.
//
// It panics if NSGetSizeAndAlignment is unavailable at run time;
// use [TryNSGetSizeAndAlignment] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/Foundation/NSGetSizeAndAlignment(_:_:_:)
func NSGetSizeAndAlignment(typePtr string, sizep *uint, alignp *uint) *byte {
	result, callErr := TryNSGetSizeAndAlignment(typePtr, sizep, alignp)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nSGetUncaughtExceptionHandlerSymbol uintptr
var _nSGetUncaughtExceptionHandlerErr error

// TryNSGetUncaughtExceptionHandler is like [NSGetUncaughtExceptionHandler] but returns an error
// instead of panicking if NSGetUncaughtExceptionHandler is unavailable at run time.
func TryNSGetUncaughtExceptionHandler() (*objc.ID, error) {
	if _nSGetUncaughtExceptionHandlerSymbol == 0 {
		return nil, symbolCallError("NSGetUncaughtExceptionHandler", "10.0", _nSGetUncaughtExceptionHandlerErr)
	}
	_r1 := appleffi.Call0(_nSGetUncaughtExceptionHandlerSymbol)
	return *(*(*objc.ID))(unsafe.Pointer(&_r1)), nil
}

// NSGetUncaughtExceptionHandler returns the top-level error handler.
//
// It panics if NSGetUncaughtExceptionHandler is unavailable at run time;
// use [TryNSGetUncaughtExceptionHandler] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/Foundation/NSGetUncaughtExceptionHandler()
func NSGetUncaughtExceptionHandler() *objc.ID {
	result, callErr := TryNSGetUncaughtExceptionHandler()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nSHFSTypeCodeFromFileType func(fileTypeString NSString) uint32
var _nSHFSTypeCodeFromFileTypeErr error

// TryNSHFSTypeCodeFromFileType is like [NSHFSTypeCodeFromFileType] but returns an error
// instead of panicking if NSHFSTypeCodeFromFileType is unavailable at run time.
func TryNSHFSTypeCodeFromFileType(fileTypeString NSString) (uint32, error) {
	if _nSHFSTypeCodeFromFileType == nil {
		return 0, symbolCallError("NSHFSTypeCodeFromFileType", "10.0", _nSHFSTypeCodeFromFileTypeErr)
	}
	return _nSHFSTypeCodeFromFileType(fileTypeString), nil
}

// NSHFSTypeCodeFromFileType returns a file type code.
//
// It panics if NSHFSTypeCodeFromFileType is unavailable at run time;
// use [TryNSHFSTypeCodeFromFileType] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/Foundation/NSHFSTypeCodeFromFileType(_:)
func NSHFSTypeCodeFromFileType(fileTypeString NSString) uint32 {
	result, callErr := TryNSHFSTypeCodeFromFileType(fileTypeString)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nSHFSTypeOfFile func(fullFilePath NSString) NSString
var _nSHFSTypeOfFileErr error

// TryNSHFSTypeOfFile is like [NSHFSTypeOfFile] but returns an error
// instead of panicking if NSHFSTypeOfFile is unavailable at run time.
func TryNSHFSTypeOfFile(fullFilePath NSString) (NSString, error) {
	if _nSHFSTypeOfFile == nil {
		return NSString{}, symbolCallError("NSHFSTypeOfFile", "10.0", _nSHFSTypeOfFileErr)
	}
	return _nSHFSTypeOfFile(fullFilePath), nil
}

// NSHFSTypeOfFile returns a string encoding a file type.
//
// It panics if NSHFSTypeOfFile is unavailable at run time;
// use [TryNSHFSTypeOfFile] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/Foundation/NSHFSTypeOfFile(_:)
func NSHFSTypeOfFile(fullFilePath NSString) NSString {
	result, callErr := TryNSHFSTypeOfFile(fullFilePath)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nSHashGet func(table NSHashTable, pointer unsafe.Pointer) unsafe.Pointer
var _nSHashGetErr error

// TryNSHashGet is like [NSHashGet] but returns an error
// instead of panicking if NSHashGet is unavailable at run time.
func TryNSHashGet(table NSHashTable, pointer unsafe.Pointer) (unsafe.Pointer, error) {
	if _nSHashGet == nil {
		return nil, symbolCallError("NSHashGet", "10.0", _nSHashGetErr)
	}
	return _nSHashGet(table, pointer), nil
}

// NSHashGet returns an element of the hash table.
//
// It panics if NSHashGet is unavailable at run time;
// use [TryNSHashGet] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/Foundation/NSHashGet(_:_:)
func NSHashGet(table NSHashTable, pointer unsafe.Pointer) unsafe.Pointer {
	result, callErr := TryNSHashGet(table, pointer)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nSHashInsert func(table NSHashTable, pointer unsafe.Pointer)
var _nSHashInsertErr error

// TryNSHashInsert is like [NSHashInsert] but returns an error
// instead of panicking if NSHashInsert is unavailable at run time.
func TryNSHashInsert(table NSHashTable, pointer unsafe.Pointer) error {
	if _nSHashInsert == nil {
		return symbolCallError("NSHashInsert", "10.0", _nSHashInsertErr)
	}
	_nSHashInsert(table, pointer)
	return nil
}

// NSHashInsert adds an element to the specified hash table.
//
// It panics if NSHashInsert is unavailable at run time;
// use [TryNSHashInsert] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/Foundation/NSHashInsert(_:_:)
func NSHashInsert(table NSHashTable, pointer unsafe.Pointer) {
	if callErr := TryNSHashInsert(table, pointer); callErr != nil {
		panic(callErr)
	}
}

var _nSHashInsertIfAbsent func(table NSHashTable, pointer unsafe.Pointer) unsafe.Pointer
var _nSHashInsertIfAbsentErr error

// TryNSHashInsertIfAbsent is like [NSHashInsertIfAbsent] but returns an error
// instead of panicking if NSHashInsertIfAbsent is unavailable at run time.
func TryNSHashInsertIfAbsent(table NSHashTable, pointer unsafe.Pointer) (unsafe.Pointer, error) {
	if _nSHashInsertIfAbsent == nil {
		return nil, symbolCallError("NSHashInsertIfAbsent", "10.0", _nSHashInsertIfAbsentErr)
	}
	return _nSHashInsertIfAbsent(table, pointer), nil
}

// NSHashInsertIfAbsent adds an element to the specified hash table only if the table does not already contain the element.
//
// It panics if NSHashInsertIfAbsent is unavailable at run time;
// use [TryNSHashInsertIfAbsent] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/Foundation/NSHashInsertIfAbsent(_:_:)
func NSHashInsertIfAbsent(table NSHashTable, pointer unsafe.Pointer) unsafe.Pointer {
	result, callErr := TryNSHashInsertIfAbsent(table, pointer)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nSHashInsertKnownAbsent func(table NSHashTable, pointer unsafe.Pointer)
var _nSHashInsertKnownAbsentErr error

// TryNSHashInsertKnownAbsent is like [NSHashInsertKnownAbsent] but returns an error
// instead of panicking if NSHashInsertKnownAbsent is unavailable at run time.
func TryNSHashInsertKnownAbsent(table NSHashTable, pointer unsafe.Pointer) error {
	if _nSHashInsertKnownAbsent == nil {
		return symbolCallError("NSHashInsertKnownAbsent", "10.0", _nSHashInsertKnownAbsentErr)
	}
	_nSHashInsertKnownAbsent(table, pointer)
	return nil
}

// NSHashInsertKnownAbsent adds an element to the specified hash table.
//
// It panics if NSHashInsertKnownAbsent is unavailable at run time;
// use [TryNSHashInsertKnownAbsent] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/Foundation/NSHashInsertKnownAbsent(_:_:)
func NSHashInsertKnownAbsent(table NSHashTable, pointer unsafe.Pointer) {
	if callErr := TryNSHashInsertKnownAbsent(table, pointer); callErr != nil {
		panic(callErr)
	}
}

var _nSHashRemove func(table NSHashTable, pointer unsafe.Pointer)
var _nSHashRemoveErr error

// TryNSHashRemove is like [NSHashRemove] but returns an error
// instead of panicking if NSHashRemove is unavailable at run time.
func TryNSHashRemove(table NSHashTable, pointer unsafe.Pointer) error {
	if _nSHashRemove == nil {
		return symbolCallError("NSHashRemove", "10.0", _nSHashRemoveErr)
	}
	_nSHashRemove(table, pointer)
	return nil
}

// NSHashRemove removes an element from the specified hash table.
//
// It panics if NSHashRemove is unavailable at run time;
// use [TryNSHashRemove] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/Foundation/NSHashRemove(_:_:)
func NSHashRemove(table NSHashTable, pointer unsafe.Pointer) {
	if callErr := TryNSHashRemove(table, pointer); callErr != nil {
		panic(callErr)
	}
}

var _nSHomeDirectory func() NSString
var _nSHomeDirectoryErr error

// TryNSHomeDirectory is like [NSHomeDirectory] but returns an error
// instead of panicking if NSHomeDirectory is unavailable at run time.
func TryNSHomeDirectory() (NSString, error) {
	if _nSHomeDirectory == nil {
		return NSString{}, symbolCallError("NSHomeDirectory", "10.0", _nSHomeDirectoryErr)
	}
	return _nSHomeDirectory(), nil
}

// NSHomeDirectory returns the path to either the user’s or application’s home directory, depending on the platform.
//
// It panics if NSHomeDirectory is unavailable at run time;
// use [TryNSHomeDirectory] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/Foundation/NSHomeDirectory()
func NSHomeDirectory() NSString {
	result, callErr := TryNSHomeDirectory()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nSHomeDirectoryForUser func(userName NSString) NSString
var _nSHomeDirectoryForUserErr error

// TryNSHomeDirectoryForUser is like [NSHomeDirectoryForUser] but returns an error
// instead of panicking if NSHomeDirectoryForUser is unavailable at run time.
func TryNSHomeDirectoryForUser(userName NSString) (NSString, error) {
	if _nSHomeDirectoryForUser == nil {
		return NSString{}, symbolCallError("NSHomeDirectoryForUser", "10.0", _nSHomeDirectoryForUserErr)
	}
	return _nSHomeDirectoryForUser(userName), nil
}

// NSHomeDirectoryForUser returns the path to a given user’s home directory.
//
// It panics if NSHomeDirectoryForUser is unavailable at run time;
// use [TryNSHomeDirectoryForUser] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/Foundation/NSHomeDirectoryForUser(_:)
func NSHomeDirectoryForUser(userName NSString) NSString {
	result, callErr := TryNSHomeDirectoryForUser(userName)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nSIncrementExtraRefCount func(object objectivec.Object)
var _nSIncrementExtraRefCountErr error

// TryNSIncrementExtraRefCount is like [NSIncrementExtraRefCount] but returns an error
// instead of panicking if NSIncrementExtraRefCount is unavailable at run time.
func TryNSIncrementExtraRefCount(object objectivec.Object) error {
	if _nSIncrementExtraRefCount == nil {
		return symbolCallError("NSIncrementExtraRefCount", "10.0", _nSIncrementExtraRefCountErr)
	}
	_nSIncrementExtraRefCount(object)
	return nil
}

// NSIncrementExtraRefCount increments the specified object’s reference count.
//
// It panics if NSIncrementExtraRefCount is unavailable at run time;
// use [TryNSIncrementExtraRefCount] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/Foundation/NSIncrementExtraRefCount
func NSIncrementExtraRefCount(object objectivec.Object) {
	if callErr := TryNSIncrementExtraRefCount(object); callErr != nil {
		panic(callErr)
	}
}

// NSInsetRect insets a rectangle by a specified amount.
//
// See: https://developer.apple.com/documentation/Foundation/NSInsetRect(_:_:_:)
func NSInsetRect(aRect corefoundation.CGRect, dX float64, dY float64) corefoundation.CGRect {
	return nsInsetRect(aRect, dX, dY)
}

// NSIntegralRect adjusts the sides of a rectangle to integer values.
//
// See: https://developer.apple.com/documentation/Foundation/NSIntegralRect(_:)
func NSIntegralRect(aRect corefoundation.CGRect) corefoundation.CGRect {
	return nsIntegralRect(aRect)
}

// NSIntegralRectWithOptions adjusts the sides of a rectangle to integral values using the specified options.
//
// See: https://developer.apple.com/documentation/Foundation/NSIntegralRectWithOptions(_:_:)
func NSIntegralRectWithOptions(aRect corefoundation.CGRect, opts NSAlignmentOptions) corefoundation.CGRect {
	return nsIntegralRectWithOptions(aRect, opts)
}

// NSIntersectionRange returns the intersection of the specified ranges.
//
// See: https://developer.apple.com/documentation/Foundation/NSIntersectionRange(_:_:)
func NSIntersectionRange(range1 NSRange, range2 NSRange) NSRange {
	return nsIntersectionRange(range1, range2)
}

// NSIntersectionRect calculates the intersection of two rectangles.
//
// See: https://developer.apple.com/documentation/Foundation/NSIntersectionRect(_:_:)
func NSIntersectionRect(aRect corefoundation.CGRect, bRect corefoundation.CGRect) corefoundation.CGRect {
	return nsIntersectionRect(aRect, bRect)
}

// NSIntersectsRect returns a Boolean value that indicates whether two rectangles intersect.
//
// See: https://developer.apple.com/documentation/Foundation/NSIntersectsRect(_:_:)
func NSIntersectsRect(aRect corefoundation.CGRect, bRect corefoundation.CGRect) bool {
	return nsIntersectsRect(aRect, bRect)
}

// NSIsEmptyRect returns a Boolean value that indicates whether a given rectangle is empty.
//
// See: https://developer.apple.com/documentation/Foundation/NSIsEmptyRect(_:)
func NSIsEmptyRect(aRect corefoundation.CGRect) bool {
	return nsIsEmptyRect(aRect)
}

var _nSIsFreedObject func(anObject objectivec.Object) bool
var _nSIsFreedObjectErr error

// TryNSIsFreedObject is like [NSIsFreedObject] but returns an error
// instead of panicking if NSIsFreedObject is unavailable at run time.
func TryNSIsFreedObject(anObject objectivec.Object) (bool, error) {
	if _nSIsFreedObject == nil {
		return false, symbolCallError("NSIsFreedObject", "10.0", _nSIsFreedObjectErr)
	}
	return _nSIsFreedObject(anObject), nil
}

// NSIsFreedObject returns a Boolean indicating whether the specified object has been freed.
//
// It panics if NSIsFreedObject is unavailable at run time;
// use [TryNSIsFreedObject] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/Foundation/NSIsFreedObject
func NSIsFreedObject(anObject objectivec.Object) bool {
	result, callErr := TryNSIsFreedObject(anObject)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nSLogPageSizeSymbol uintptr
var _nSLogPageSizeErr error

// TryNSLogPageSize is like [NSLogPageSize] but returns an error
// instead of panicking if NSLogPageSize is unavailable at run time.
func TryNSLogPageSize() (uint, error) {
	if _nSLogPageSizeSymbol == 0 {
		return 0, symbolCallError("NSLogPageSize", "10.0", _nSLogPageSizeErr)
	}
	_r1 := appleffi.Call0(_nSLogPageSizeSymbol)
	return uint(_r1), nil
}

// NSLogPageSize returns the binary log of the page size.
//
// It panics if NSLogPageSize is unavailable at run time;
// use [TryNSLogPageSize] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/Foundation/NSLogPageSize()
func NSLogPageSize() uint {
	result, callErr := TryNSLogPageSize()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nSLogv func(format NSString, args kernel.Va_list)
var _nSLogvErr error

// TryNSLogv is like [NSLogv] but returns an error
// instead of panicking if NSLogv is unavailable at run time.
func TryNSLogv(format NSString, args kernel.Va_list) error {
	if _nSLogv == nil {
		return symbolCallError("NSLogv", "10.0", _nSLogvErr)
	}
	_nSLogv(format, args)
	return nil
}

// NSLogv logs an error message to the Apple System Log facility.
//
// It panics if NSLogv is unavailable at run time;
// use [TryNSLogv] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/Foundation/NSLogv(_:_:)
func NSLogv(format NSString, args kernel.Va_list) {
	if callErr := TryNSLogv(format, args); callErr != nil {
		panic(callErr)
	}
}

var _nSMapGet func(table NSMapTable, key unsafe.Pointer) unsafe.Pointer
var _nSMapGetErr error

// TryNSMapGet is like [NSMapGet] but returns an error
// instead of panicking if NSMapGet is unavailable at run time.
func TryNSMapGet(table NSMapTable, key unsafe.Pointer) (unsafe.Pointer, error) {
	if _nSMapGet == nil {
		return nil, symbolCallError("NSMapGet", "10.0", _nSMapGetErr)
	}
	return _nSMapGet(table, key), nil
}

// NSMapGet returns a map table value for the specified key.
//
// It panics if NSMapGet is unavailable at run time;
// use [TryNSMapGet] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/Foundation/NSMapGet(_:_:)
func NSMapGet(table NSMapTable, key unsafe.Pointer) unsafe.Pointer {
	result, callErr := TryNSMapGet(table, key)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nSMapInsert func(table NSMapTable, key unsafe.Pointer, value unsafe.Pointer)
var _nSMapInsertErr error

// TryNSMapInsert is like [NSMapInsert] but returns an error
// instead of panicking if NSMapInsert is unavailable at run time.
func TryNSMapInsert(table NSMapTable, key unsafe.Pointer, value unsafe.Pointer) error {
	if _nSMapInsert == nil {
		return symbolCallError("NSMapInsert", "10.0", _nSMapInsertErr)
	}
	_nSMapInsert(table, key, value)
	return nil
}

// NSMapInsert inserts a key-value pair into the specified table.
//
// It panics if NSMapInsert is unavailable at run time;
// use [TryNSMapInsert] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/Foundation/NSMapInsert(_:_:_:)
func NSMapInsert(table NSMapTable, key unsafe.Pointer, value unsafe.Pointer) {
	if callErr := TryNSMapInsert(table, key, value); callErr != nil {
		panic(callErr)
	}
}

var _nSMapInsertIfAbsent func(table NSMapTable, key unsafe.Pointer, value unsafe.Pointer) unsafe.Pointer
var _nSMapInsertIfAbsentErr error

// TryNSMapInsertIfAbsent is like [NSMapInsertIfAbsent] but returns an error
// instead of panicking if NSMapInsertIfAbsent is unavailable at run time.
func TryNSMapInsertIfAbsent(table NSMapTable, key unsafe.Pointer, value unsafe.Pointer) (unsafe.Pointer, error) {
	if _nSMapInsertIfAbsent == nil {
		return nil, symbolCallError("NSMapInsertIfAbsent", "10.0", _nSMapInsertIfAbsentErr)
	}
	return _nSMapInsertIfAbsent(table, key, value), nil
}

// NSMapInsertIfAbsent inserts a key-value pair into the specified table.
//
// It panics if NSMapInsertIfAbsent is unavailable at run time;
// use [TryNSMapInsertIfAbsent] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/Foundation/NSMapInsertIfAbsent(_:_:_:)
func NSMapInsertIfAbsent(table NSMapTable, key unsafe.Pointer, value unsafe.Pointer) unsafe.Pointer {
	result, callErr := TryNSMapInsertIfAbsent(table, key, value)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nSMapInsertKnownAbsent func(table NSMapTable, key unsafe.Pointer, value unsafe.Pointer)
var _nSMapInsertKnownAbsentErr error

// TryNSMapInsertKnownAbsent is like [NSMapInsertKnownAbsent] but returns an error
// instead of panicking if NSMapInsertKnownAbsent is unavailable at run time.
func TryNSMapInsertKnownAbsent(table NSMapTable, key unsafe.Pointer, value unsafe.Pointer) error {
	if _nSMapInsertKnownAbsent == nil {
		return symbolCallError("NSMapInsertKnownAbsent", "10.0", _nSMapInsertKnownAbsentErr)
	}
	_nSMapInsertKnownAbsent(table, key, value)
	return nil
}

// NSMapInsertKnownAbsent inserts a key-value pair into the specified table if the pair had not been previously added.
//
// It panics if NSMapInsertKnownAbsent is unavailable at run time;
// use [TryNSMapInsertKnownAbsent] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/Foundation/NSMapInsertKnownAbsent(_:_:_:)
func NSMapInsertKnownAbsent(table NSMapTable, key unsafe.Pointer, value unsafe.Pointer) {
	if callErr := TryNSMapInsertKnownAbsent(table, key, value); callErr != nil {
		panic(callErr)
	}
}

var _nSMapMember func(table NSMapTable, key unsafe.Pointer, originalKey unsafe.Pointer, value unsafe.Pointer) bool
var _nSMapMemberErr error

// TryNSMapMember is like [NSMapMember] but returns an error
// instead of panicking if NSMapMember is unavailable at run time.
func TryNSMapMember(table NSMapTable, key unsafe.Pointer, originalKey unsafe.Pointer, value unsafe.Pointer) (bool, error) {
	if _nSMapMember == nil {
		return false, symbolCallError("NSMapMember", "10.0", _nSMapMemberErr)
	}
	return _nSMapMember(table, key, originalKey, value), nil
}

// NSMapMember indicates whether a given table contains a given key.
//
// It panics if NSMapMember is unavailable at run time;
// use [TryNSMapMember] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/Foundation/NSMapMember(_:_:_:_:)
func NSMapMember(table NSMapTable, key unsafe.Pointer, originalKey unsafe.Pointer, value unsafe.Pointer) bool {
	result, callErr := TryNSMapMember(table, key, originalKey, value)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nSMapRemove func(table NSMapTable, key unsafe.Pointer)
var _nSMapRemoveErr error

// TryNSMapRemove is like [NSMapRemove] but returns an error
// instead of panicking if NSMapRemove is unavailable at run time.
func TryNSMapRemove(table NSMapTable, key unsafe.Pointer) error {
	if _nSMapRemove == nil {
		return symbolCallError("NSMapRemove", "10.0", _nSMapRemoveErr)
	}
	_nSMapRemove(table, key)
	return nil
}

// NSMapRemove removes a key and corresponding value from the specified table.
//
// It panics if NSMapRemove is unavailable at run time;
// use [TryNSMapRemove] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/Foundation/NSMapRemove(_:_:)
func NSMapRemove(table NSMapTable, key unsafe.Pointer) {
	if callErr := TryNSMapRemove(table, key); callErr != nil {
		panic(callErr)
	}
}

// NSMouseInRect returns a Boolean value that indicates whether the point is in the specified rectangle.
//
// See: https://developer.apple.com/documentation/Foundation/NSMouseInRect(_:_:_:)
func NSMouseInRect(aPoint corefoundation.CGPoint, aRect corefoundation.CGRect, flipped bool) bool {
	return nsMouseInRect(aPoint, aRect, flipped)
}

var _nSNextHashEnumeratorItemSymbol uintptr
var _nSNextHashEnumeratorItemErr error

// TryNSNextHashEnumeratorItem is like [NSNextHashEnumeratorItem] but returns an error
// instead of panicking if NSNextHashEnumeratorItem is unavailable at run time.
func TryNSNextHashEnumeratorItem(enumerator *NSHashEnumerator) (unsafe.Pointer, error) {
	if _nSNextHashEnumeratorItemSymbol == 0 {
		return nil, symbolCallError("NSNextHashEnumeratorItem", "10.0", _nSNextHashEnumeratorItemErr)
	}
	_r1 := appleffi.Call1(_nSNextHashEnumeratorItemSymbol, uintptr(unsafe.Pointer(enumerator)))
	return *(*unsafe.Pointer)(unsafe.Pointer(&_r1)), nil
}

// NSNextHashEnumeratorItem returns the next hash-table element in the enumeration.
//
// It panics if NSNextHashEnumeratorItem is unavailable at run time;
// use [TryNSNextHashEnumeratorItem] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/Foundation/NSNextHashEnumeratorItem(_:)
func NSNextHashEnumeratorItem(enumerator *NSHashEnumerator) unsafe.Pointer {
	result, callErr := TryNSNextHashEnumeratorItem(enumerator)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nSNextMapEnumeratorPairSymbol uintptr
var _nSNextMapEnumeratorPairErr error

// TryNSNextMapEnumeratorPair is like [NSNextMapEnumeratorPair] but returns an error
// instead of panicking if NSNextMapEnumeratorPair is unavailable at run time.
func TryNSNextMapEnumeratorPair(enumerator *NSMapEnumerator, key unsafe.Pointer, value unsafe.Pointer) (bool, error) {
	if _nSNextMapEnumeratorPairSymbol == 0 {
		return false, symbolCallError("NSNextMapEnumeratorPair", "10.0", _nSNextMapEnumeratorPairErr)
	}
	_r1 := appleffi.Call3(_nSNextMapEnumeratorPairSymbol, uintptr(unsafe.Pointer(enumerator)), uintptr(key), uintptr(value))
	return byte(_r1) != 0, nil
}

// NSNextMapEnumeratorPair returns a Boolean value that indicates whether the next map-table pair in the enumeration are set.
//
// It panics if NSNextMapEnumeratorPair is unavailable at run time;
// use [TryNSNextMapEnumeratorPair] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/Foundation/NSNextMapEnumeratorPair(_:_:_:)
func NSNextMapEnumeratorPair(enumerator *NSMapEnumerator, key unsafe.Pointer, value unsafe.Pointer) bool {
	result, callErr := TryNSNextMapEnumeratorPair(enumerator, key, value)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

// NSOffsetRect offsets the rectangle by the specified amount.
//
// See: https://developer.apple.com/documentation/Foundation/NSOffsetRect(_:_:_:)
func NSOffsetRect(aRect corefoundation.CGRect, dX float64, dY float64) corefoundation.CGRect {
	return nsOffsetRect(aRect, dX, dY)
}

var _nSOpenStepRootDirectory func() NSString
var _nSOpenStepRootDirectoryErr error

// TryNSOpenStepRootDirectory is like [NSOpenStepRootDirectory] but returns an error
// instead of panicking if NSOpenStepRootDirectory is unavailable at run time.
func TryNSOpenStepRootDirectory() (NSString, error) {
	if _nSOpenStepRootDirectory == nil {
		return NSString{}, symbolCallError("NSOpenStepRootDirectory", "10.0", _nSOpenStepRootDirectoryErr)
	}
	return _nSOpenStepRootDirectory(), nil
}

// NSOpenStepRootDirectory returns the root directory of the user’s system.
//
// It panics if NSOpenStepRootDirectory is unavailable at run time;
// use [TryNSOpenStepRootDirectory] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/Foundation/NSOpenStepRootDirectory()
func NSOpenStepRootDirectory() NSString {
	result, callErr := TryNSOpenStepRootDirectory()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nSPageSizeSymbol uintptr
var _nSPageSizeErr error

// TryNSPageSize is like [NSPageSize] but returns an error
// instead of panicking if NSPageSize is unavailable at run time.
func TryNSPageSize() (uint, error) {
	if _nSPageSizeSymbol == 0 {
		return 0, symbolCallError("NSPageSize", "10.0", _nSPageSizeErr)
	}
	_r1 := appleffi.Call0(_nSPageSizeSymbol)
	return uint(_r1), nil
}

// NSPageSize returns the number of bytes in a page.
//
// It panics if NSPageSize is unavailable at run time;
// use [TryNSPageSize] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/Foundation/NSPageSize()
func NSPageSize() uint {
	result, callErr := TryNSPageSize()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nSPointFromString func(aString NSString) corefoundation.CGPoint
var _nSPointFromStringErr error

// TryNSPointFromString is like [NSPointFromString] but returns an error
// instead of panicking if NSPointFromString is unavailable at run time.
func TryNSPointFromString(aString NSString) (corefoundation.CGPoint, error) {
	if _nSPointFromString == nil {
		return corefoundation.CGPoint{}, symbolCallError("NSPointFromString", "10.0", _nSPointFromStringErr)
	}
	return _nSPointFromString(aString), nil
}

// NSPointFromString returns a point from a text-based representation.
//
// It panics if NSPointFromString is unavailable at run time;
// use [TryNSPointFromString] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/Foundation/NSPointFromString(_:)
func NSPointFromString(aString NSString) corefoundation.CGPoint {
	result, callErr := TryNSPointFromString(aString)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

// NSPointInRect returns a Boolean value that indicates whether a given point is in a given rectangle.
//
// See: https://developer.apple.com/documentation/Foundation/NSPointInRect(_:_:)
func NSPointInRect(aPoint corefoundation.CGPoint, aRect corefoundation.CGRect) bool {
	return nsPointInRect(aPoint, aRect)
}

var _nSProtocolFromString func(namestr NSString) *objectivec.Protocol
var _nSProtocolFromStringErr error

// TryNSProtocolFromString is like [NSProtocolFromString] but returns an error
// instead of panicking if NSProtocolFromString is unavailable at run time.
func TryNSProtocolFromString(namestr NSString) (*objectivec.Protocol, error) {
	if _nSProtocolFromString == nil {
		return nil, symbolCallError("NSProtocolFromString", "10.5", _nSProtocolFromStringErr)
	}
	return _nSProtocolFromString(namestr), nil
}

// NSProtocolFromString returns a the protocol with a given name.
//
// It panics if NSProtocolFromString is unavailable at run time;
// use [TryNSProtocolFromString] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/Foundation/NSProtocolFromString(_:)
func NSProtocolFromString(namestr NSString) *objectivec.Protocol {
	result, callErr := TryNSProtocolFromString(namestr)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nSRangeFromString func(aString NSString) NSRange
var _nSRangeFromStringErr error

// TryNSRangeFromString is like [NSRangeFromString] but returns an error
// instead of panicking if NSRangeFromString is unavailable at run time.
func TryNSRangeFromString(aString NSString) (NSRange, error) {
	if _nSRangeFromString == nil {
		return NSRange{}, symbolCallError("NSRangeFromString", "10.0", _nSRangeFromStringErr)
	}
	return _nSRangeFromString(aString), nil
}

// NSRangeFromString returns a range from a textual representation.
//
// It panics if NSRangeFromString is unavailable at run time;
// use [TryNSRangeFromString] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/Foundation/NSRangeFromString(_:)
func NSRangeFromString(aString NSString) NSRange {
	result, callErr := TryNSRangeFromString(aString)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nSReallocateCollectableSymbol uintptr
var _nSReallocateCollectableErr error

// TryNSReallocateCollectable is like [NSReallocateCollectable] but returns an error
// instead of panicking if NSReallocateCollectable is unavailable at run time.
func TryNSReallocateCollectable(ptr unsafe.Pointer, size uint, options uint) (unsafe.Pointer, error) {
	if _nSReallocateCollectableSymbol == 0 {
		return nil, symbolCallError("NSReallocateCollectable", "10.0", _nSReallocateCollectableErr)
	}
	_r1 := appleffi.Call3(_nSReallocateCollectableSymbol, uintptr(ptr), uintptr(size), uintptr(options))
	return *(*unsafe.Pointer)(unsafe.Pointer(&_r1)), nil
}

// NSReallocateCollectable reallocates collectable memory.
//
// It panics if NSReallocateCollectable is unavailable at run time;
// use [TryNSReallocateCollectable] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Garbage collection is deprecated in OS X v10.8; instead,you should use AutomaticReference Counting—see [Transitioning to ARC Release Notes](<https://developer.apple.com/library/archive/releasenotes/ObjectiveC/RN-TransitioningToARC/Introduction/Introduction.html#//apple_ref/doc/uid/TP40011226>).
//
// See: https://developer.apple.com/documentation/Foundation/NSReallocateCollectable
func NSReallocateCollectable(ptr unsafe.Pointer, size uint, options uint) unsafe.Pointer {
	result, callErr := TryNSReallocateCollectable(ptr, size, options)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nSRecordAllocationEvent func(eventType int32, object objectivec.Object)
var _nSRecordAllocationEventErr error

// TryNSRecordAllocationEvent is like [NSRecordAllocationEvent] but returns an error
// instead of panicking if NSRecordAllocationEvent is unavailable at run time.
func TryNSRecordAllocationEvent(eventType int32, object objectivec.Object) error {
	if _nSRecordAllocationEvent == nil {
		return symbolCallError("NSRecordAllocationEvent", "10.0", _nSRecordAllocationEventErr)
	}
	_nSRecordAllocationEvent(eventType, object)
	return nil
}

// NSRecordAllocationEvent notes an object or zone allocation event and various other statistics, such as the time and current thread.
//
// It panics if NSRecordAllocationEvent is unavailable at run time;
// use [TryNSRecordAllocationEvent] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/Foundation/NSRecordAllocationEvent
func NSRecordAllocationEvent(eventType int32, object objectivec.Object) {
	if callErr := TryNSRecordAllocationEvent(eventType, object); callErr != nil {
		panic(callErr)
	}
}

var _nSRectFromString func(aString NSString) corefoundation.CGRect
var _nSRectFromStringErr error

// TryNSRectFromString is like [NSRectFromString] but returns an error
// instead of panicking if NSRectFromString is unavailable at run time.
func TryNSRectFromString(aString NSString) (corefoundation.CGRect, error) {
	if _nSRectFromString == nil {
		return corefoundation.CGRect{}, symbolCallError("NSRectFromString", "10.0", _nSRectFromStringErr)
	}
	return _nSRectFromString(aString), nil
}

// NSRectFromString returns a rectangle from a text-based representation.
//
// It panics if NSRectFromString is unavailable at run time;
// use [TryNSRectFromString] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/Foundation/NSRectFromString(_:)
func NSRectFromString(aString NSString) corefoundation.CGRect {
	result, callErr := TryNSRectFromString(aString)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nSRecycleZoneSymbol uintptr
var _nSRecycleZoneErr error

// TryNSRecycleZone is like [NSRecycleZone] but returns an error
// instead of panicking if NSRecycleZone is unavailable at run time.
func TryNSRecycleZone(zone *NSZone) error {
	if _nSRecycleZoneSymbol == 0 {
		return symbolCallError("NSRecycleZone", "10.0", _nSRecycleZoneErr)
	}
	appleffi.Call1(_nSRecycleZoneSymbol, uintptr(unsafe.Pointer(zone)))
	return nil
}

// NSRecycleZone frees memory in a zone.
//
// It panics if NSRecycleZone is unavailable at run time;
// use [TryNSRecycleZone] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Zones are ignored on iOS and 64-bit runtime in macOS. You should not use zones in current development.
//
// See: https://developer.apple.com/documentation/Foundation/NSRecycleZone
func NSRecycleZone(zone *NSZone) {
	if callErr := TryNSRecycleZone(zone); callErr != nil {
		panic(callErr)
	}
}

var _nSResetHashTable func(table NSHashTable)
var _nSResetHashTableErr error

// TryNSResetHashTable is like [NSResetHashTable] but returns an error
// instead of panicking if NSResetHashTable is unavailable at run time.
func TryNSResetHashTable(table NSHashTable) error {
	if _nSResetHashTable == nil {
		return symbolCallError("NSResetHashTable", "10.0", _nSResetHashTableErr)
	}
	_nSResetHashTable(table)
	return nil
}

// NSResetHashTable deletes the elements of the specified hash table.
//
// It panics if NSResetHashTable is unavailable at run time;
// use [TryNSResetHashTable] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/Foundation/NSResetHashTable(_:)
func NSResetHashTable(table NSHashTable) {
	if callErr := TryNSResetHashTable(table); callErr != nil {
		panic(callErr)
	}
}

var _nSResetMapTable func(table NSMapTable)
var _nSResetMapTableErr error

// TryNSResetMapTable is like [NSResetMapTable] but returns an error
// instead of panicking if NSResetMapTable is unavailable at run time.
func TryNSResetMapTable(table NSMapTable) error {
	if _nSResetMapTable == nil {
		return symbolCallError("NSResetMapTable", "10.0", _nSResetMapTableErr)
	}
	_nSResetMapTable(table)
	return nil
}

// NSResetMapTable deletes the elements of the specified map table.
//
// It panics if NSResetMapTable is unavailable at run time;
// use [TryNSResetMapTable] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/Foundation/NSResetMapTable(_:)
func NSResetMapTable(table NSMapTable) {
	if callErr := TryNSResetMapTable(table); callErr != nil {
		panic(callErr)
	}
}

var _nSReturnAddressSymbol uintptr
var _nSReturnAddressErr error

// TryNSReturnAddress is like [NSReturnAddress] but returns an error
// instead of panicking if NSReturnAddress is unavailable at run time.
func TryNSReturnAddress(frame uint) (unsafe.Pointer, error) {
	if _nSReturnAddressSymbol == 0 {
		return nil, symbolCallError("NSReturnAddress", "10.0", _nSReturnAddressErr)
	}
	_r1 := appleffi.Call1(_nSReturnAddressSymbol, uintptr(frame))
	return *(*unsafe.Pointer)(unsafe.Pointer(&_r1)), nil
}

// NSReturnAddress returns the value of the return address of the specified frame.
//
// It panics if NSReturnAddress is unavailable at run time;
// use [TryNSReturnAddress] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/Foundation/NSReturnAddress
func NSReturnAddress(frame uint) unsafe.Pointer {
	result, callErr := TryNSReturnAddress(frame)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nSRoundDownToMultipleOfPageSizeSymbol uintptr
var _nSRoundDownToMultipleOfPageSizeErr error

// TryNSRoundDownToMultipleOfPageSize is like [NSRoundDownToMultipleOfPageSize] but returns an error
// instead of panicking if NSRoundDownToMultipleOfPageSize is unavailable at run time.
func TryNSRoundDownToMultipleOfPageSize(bytes uint) (uint, error) {
	if _nSRoundDownToMultipleOfPageSizeSymbol == 0 {
		return 0, symbolCallError("NSRoundDownToMultipleOfPageSize", "10.0", _nSRoundDownToMultipleOfPageSizeErr)
	}
	_r1 := appleffi.Call1(_nSRoundDownToMultipleOfPageSizeSymbol, uintptr(bytes))
	return uint(_r1), nil
}

// NSRoundDownToMultipleOfPageSize returns the specified number of bytes rounded down to a multiple of the page size.
//
// It panics if NSRoundDownToMultipleOfPageSize is unavailable at run time;
// use [TryNSRoundDownToMultipleOfPageSize] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/Foundation/NSRoundDownToMultipleOfPageSize(_:)
func NSRoundDownToMultipleOfPageSize(bytes uint) uint {
	result, callErr := TryNSRoundDownToMultipleOfPageSize(bytes)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nSRoundUpToMultipleOfPageSizeSymbol uintptr
var _nSRoundUpToMultipleOfPageSizeErr error

// TryNSRoundUpToMultipleOfPageSize is like [NSRoundUpToMultipleOfPageSize] but returns an error
// instead of panicking if NSRoundUpToMultipleOfPageSize is unavailable at run time.
func TryNSRoundUpToMultipleOfPageSize(bytes uint) (uint, error) {
	if _nSRoundUpToMultipleOfPageSizeSymbol == 0 {
		return 0, symbolCallError("NSRoundUpToMultipleOfPageSize", "10.0", _nSRoundUpToMultipleOfPageSizeErr)
	}
	_r1 := appleffi.Call1(_nSRoundUpToMultipleOfPageSizeSymbol, uintptr(bytes))
	return uint(_r1), nil
}

// NSRoundUpToMultipleOfPageSize returns the specified number of bytes rounded up to a multiple of the page size.
//
// It panics if NSRoundUpToMultipleOfPageSize is unavailable at run time;
// use [TryNSRoundUpToMultipleOfPageSize] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/Foundation/NSRoundUpToMultipleOfPageSize(_:)
func NSRoundUpToMultipleOfPageSize(bytes uint) uint {
	result, callErr := TryNSRoundUpToMultipleOfPageSize(bytes)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nSSelectorFromString func(aSelectorName NSString) objc.SEL
var _nSSelectorFromStringErr error

// TryNSSelectorFromString is like [NSSelectorFromString] but returns an error
// instead of panicking if NSSelectorFromString is unavailable at run time.
func TryNSSelectorFromString(aSelectorName NSString) (objc.SEL, error) {
	if _nSSelectorFromString == nil {
		return 0, symbolCallError("NSSelectorFromString", "10.0", _nSSelectorFromStringErr)
	}
	return _nSSelectorFromString(aSelectorName), nil
}

// NSSelectorFromString returns the selector with a given name.
//
// It panics if NSSelectorFromString is unavailable at run time;
// use [TryNSSelectorFromString] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/Foundation/NSSelectorFromString(_:)
func NSSelectorFromString(aSelectorName NSString) objc.SEL {
	result, callErr := TryNSSelectorFromString(aSelectorName)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nSSetUncaughtExceptionHandler func(arg0 func(*NSException))
var _nSSetUncaughtExceptionHandlerErr error

// TryNSSetUncaughtExceptionHandler is like [NSSetUncaughtExceptionHandler] but returns an error
// instead of panicking if NSSetUncaughtExceptionHandler is unavailable at run time.
func TryNSSetUncaughtExceptionHandler(arg0 func(*NSException)) error {
	if _nSSetUncaughtExceptionHandler == nil {
		return symbolCallError("NSSetUncaughtExceptionHandler", "10.0", _nSSetUncaughtExceptionHandlerErr)
	}
	_nSSetUncaughtExceptionHandler(arg0)
	return nil
}

// NSSetUncaughtExceptionHandler changes the top-level error handler.
//
// It panics if NSSetUncaughtExceptionHandler is unavailable at run time;
// use [TryNSSetUncaughtExceptionHandler] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/Foundation/NSSetUncaughtExceptionHandler(_:)
func NSSetUncaughtExceptionHandler(arg0 func(*NSException)) {
	if callErr := TryNSSetUncaughtExceptionHandler(arg0); callErr != nil {
		panic(callErr)
	}
}

var _nSSetZoneName func(zone *NSZone, name NSString)
var _nSSetZoneNameErr error

// TryNSSetZoneName is like [NSSetZoneName] but returns an error
// instead of panicking if NSSetZoneName is unavailable at run time.
func TryNSSetZoneName(zone *NSZone, name NSString) error {
	if _nSSetZoneName == nil {
		return symbolCallError("NSSetZoneName", "10.0", _nSSetZoneNameErr)
	}
	_nSSetZoneName(zone, name)
	return nil
}

// NSSetZoneName sets the name of the specified zone.
//
// It panics if NSSetZoneName is unavailable at run time;
// use [TryNSSetZoneName] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Zones are ignored on iOS and 64-bit runtime in macOS. You should not use zones in current development.
//
// See: https://developer.apple.com/documentation/Foundation/NSSetZoneName
func NSSetZoneName(zone *NSZone, name NSString) {
	if callErr := TryNSSetZoneName(zone, name); callErr != nil {
		panic(callErr)
	}
}

var _nSShouldRetainWithZone func(anObject objectivec.Object, requestedZone *NSZone) bool
var _nSShouldRetainWithZoneErr error

// TryNSShouldRetainWithZone is like [NSShouldRetainWithZone] but returns an error
// instead of panicking if NSShouldRetainWithZone is unavailable at run time.
func TryNSShouldRetainWithZone(anObject objectivec.Object, requestedZone *NSZone) (bool, error) {
	if _nSShouldRetainWithZone == nil {
		return false, symbolCallError("NSShouldRetainWithZone", "10.0", _nSShouldRetainWithZoneErr)
	}
	return _nSShouldRetainWithZone(anObject, requestedZone), nil
}

// NSShouldRetainWithZone indicates whether an object should be retained.
//
// It panics if NSShouldRetainWithZone is unavailable at run time;
// use [TryNSShouldRetainWithZone] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/Foundation/NSShouldRetainWithZone
func NSShouldRetainWithZone(anObject objectivec.Object, requestedZone *NSZone) bool {
	result, callErr := TryNSShouldRetainWithZone(anObject, requestedZone)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nSSizeFromString func(aString NSString) corefoundation.CGSize
var _nSSizeFromStringErr error

// TryNSSizeFromString is like [NSSizeFromString] but returns an error
// instead of panicking if NSSizeFromString is unavailable at run time.
func TryNSSizeFromString(aString NSString) (corefoundation.CGSize, error) {
	if _nSSizeFromString == nil {
		return corefoundation.CGSize{}, symbolCallError("NSSizeFromString", "10.0", _nSSizeFromStringErr)
	}
	return _nSSizeFromString(aString), nil
}

// NSSizeFromString returns an [NSSize] from a text-based representation.
//
// It panics if NSSizeFromString is unavailable at run time;
// use [TryNSSizeFromString] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/Foundation/NSSizeFromString(_:)
func NSSizeFromString(aString NSString) corefoundation.CGSize {
	result, callErr := TryNSSizeFromString(aString)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nSStringFromClass func(aClass objc.Class) NSString
var _nSStringFromClassErr error

// TryNSStringFromClass is like [NSStringFromClass] but returns an error
// instead of panicking if NSStringFromClass is unavailable at run time.
func TryNSStringFromClass(aClass objc.Class) (NSString, error) {
	if _nSStringFromClass == nil {
		return NSString{}, symbolCallError("NSStringFromClass", "10.0", _nSStringFromClassErr)
	}
	return _nSStringFromClass(aClass), nil
}

// NSStringFromClass returns the name of a class as a string.
//
// It panics if NSStringFromClass is unavailable at run time;
// use [TryNSStringFromClass] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/Foundation/NSStringFromClass(_:)
func NSStringFromClass(aClass objc.Class) NSString {
	result, callErr := TryNSStringFromClass(aClass)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nSStringFromHashTable func(table NSHashTable) NSString
var _nSStringFromHashTableErr error

// TryNSStringFromHashTable is like [NSStringFromHashTable] but returns an error
// instead of panicking if NSStringFromHashTable is unavailable at run time.
func TryNSStringFromHashTable(table NSHashTable) (NSString, error) {
	if _nSStringFromHashTable == nil {
		return NSString{}, symbolCallError("NSStringFromHashTable", "10.0", _nSStringFromHashTableErr)
	}
	return _nSStringFromHashTable(table), nil
}

// NSStringFromHashTable returns a string describing the hash table’s contents.
//
// It panics if NSStringFromHashTable is unavailable at run time;
// use [TryNSStringFromHashTable] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/Foundation/NSStringFromHashTable(_:)
func NSStringFromHashTable(table NSHashTable) NSString {
	result, callErr := TryNSStringFromHashTable(table)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nSStringFromMapTable func(table NSMapTable) NSString
var _nSStringFromMapTableErr error

// TryNSStringFromMapTable is like [NSStringFromMapTable] but returns an error
// instead of panicking if NSStringFromMapTable is unavailable at run time.
func TryNSStringFromMapTable(table NSMapTable) (NSString, error) {
	if _nSStringFromMapTable == nil {
		return NSString{}, symbolCallError("NSStringFromMapTable", "10.0", _nSStringFromMapTableErr)
	}
	return _nSStringFromMapTable(table), nil
}

// NSStringFromMapTable returns a string describing the map table’s contents.
//
// It panics if NSStringFromMapTable is unavailable at run time;
// use [TryNSStringFromMapTable] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/Foundation/NSStringFromMapTable(_:)
func NSStringFromMapTable(table NSMapTable) NSString {
	result, callErr := TryNSStringFromMapTable(table)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nSStringFromPoint func(aPoint corefoundation.CGPoint) NSString
var _nSStringFromPointErr error

// TryNSStringFromPoint is like [NSStringFromPoint] but returns an error
// instead of panicking if NSStringFromPoint is unavailable at run time.
func TryNSStringFromPoint(aPoint corefoundation.CGPoint) (NSString, error) {
	if _nSStringFromPoint == nil {
		return NSString{}, symbolCallError("NSStringFromPoint", "10.0", _nSStringFromPointErr)
	}
	return _nSStringFromPoint(aPoint), nil
}

// NSStringFromPoint returns a string representation of a point.
//
// It panics if NSStringFromPoint is unavailable at run time;
// use [TryNSStringFromPoint] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/Foundation/NSStringFromPoint(_:)
func NSStringFromPoint(aPoint corefoundation.CGPoint) NSString {
	result, callErr := TryNSStringFromPoint(aPoint)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nSStringFromProtocol func(proto *objectivec.Protocol) NSString
var _nSStringFromProtocolErr error

// TryNSStringFromProtocol is like [NSStringFromProtocol] but returns an error
// instead of panicking if NSStringFromProtocol is unavailable at run time.
func TryNSStringFromProtocol(proto *objectivec.Protocol) (NSString, error) {
	if _nSStringFromProtocol == nil {
		return NSString{}, symbolCallError("NSStringFromProtocol", "10.5", _nSStringFromProtocolErr)
	}
	return _nSStringFromProtocol(proto), nil
}

// NSStringFromProtocol returns the name of a protocol as a string.
//
// It panics if NSStringFromProtocol is unavailable at run time;
// use [TryNSStringFromProtocol] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/Foundation/NSStringFromProtocol(_:)
func NSStringFromProtocol(proto *objectivec.Protocol) NSString {
	result, callErr := TryNSStringFromProtocol(proto)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nSStringFromRange func(range_ NSRange) NSString
var _nSStringFromRangeErr error

// TryNSStringFromRange is like [NSStringFromRange] but returns an error
// instead of panicking if NSStringFromRange is unavailable at run time.
func TryNSStringFromRange(range_ NSRange) (NSString, error) {
	if _nSStringFromRange == nil {
		return NSString{}, symbolCallError("NSStringFromRange", "10.0", _nSStringFromRangeErr)
	}
	return _nSStringFromRange(range_), nil
}

// NSStringFromRange returns a string representation of a range.
//
// It panics if NSStringFromRange is unavailable at run time;
// use [TryNSStringFromRange] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/Foundation/NSStringFromRange(_:)
func NSStringFromRange(range_ NSRange) NSString {
	result, callErr := TryNSStringFromRange(range_)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nSStringFromRect func(aRect corefoundation.CGRect) NSString
var _nSStringFromRectErr error

// TryNSStringFromRect is like [NSStringFromRect] but returns an error
// instead of panicking if NSStringFromRect is unavailable at run time.
func TryNSStringFromRect(aRect corefoundation.CGRect) (NSString, error) {
	if _nSStringFromRect == nil {
		return NSString{}, symbolCallError("NSStringFromRect", "10.0", _nSStringFromRectErr)
	}
	return _nSStringFromRect(aRect), nil
}

// NSStringFromRect returns a string representation of a rectangle.
//
// It panics if NSStringFromRect is unavailable at run time;
// use [TryNSStringFromRect] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/Foundation/NSStringFromRect(_:)
func NSStringFromRect(aRect corefoundation.CGRect) NSString {
	result, callErr := TryNSStringFromRect(aRect)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nSStringFromSelector func(aSelector objc.SEL) NSString
var _nSStringFromSelectorErr error

// TryNSStringFromSelector is like [NSStringFromSelector] but returns an error
// instead of panicking if NSStringFromSelector is unavailable at run time.
func TryNSStringFromSelector(aSelector objc.SEL) (NSString, error) {
	if _nSStringFromSelector == nil {
		return NSString{}, symbolCallError("NSStringFromSelector", "10.0", _nSStringFromSelectorErr)
	}
	return _nSStringFromSelector(aSelector), nil
}

// NSStringFromSelector returns a string representation of a given selector.
//
// It panics if NSStringFromSelector is unavailable at run time;
// use [TryNSStringFromSelector] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/Foundation/NSStringFromSelector(_:)
func NSStringFromSelector(aSelector objc.SEL) NSString {
	result, callErr := TryNSStringFromSelector(aSelector)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nSStringFromSize func(aSize corefoundation.CGSize) NSString
var _nSStringFromSizeErr error

// TryNSStringFromSize is like [NSStringFromSize] but returns an error
// instead of panicking if NSStringFromSize is unavailable at run time.
func TryNSStringFromSize(aSize corefoundation.CGSize) (NSString, error) {
	if _nSStringFromSize == nil {
		return NSString{}, symbolCallError("NSStringFromSize", "10.0", _nSStringFromSizeErr)
	}
	return _nSStringFromSize(aSize), nil
}

// NSStringFromSize returns a string representation of a size.
//
// It panics if NSStringFromSize is unavailable at run time;
// use [TryNSStringFromSize] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/Foundation/NSStringFromSize(_:)
func NSStringFromSize(aSize corefoundation.CGSize) NSString {
	result, callErr := TryNSStringFromSize(aSize)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nSTemporaryDirectory func() NSString
var _nSTemporaryDirectoryErr error

// TryNSTemporaryDirectory is like [NSTemporaryDirectory] but returns an error
// instead of panicking if NSTemporaryDirectory is unavailable at run time.
func TryNSTemporaryDirectory() (NSString, error) {
	if _nSTemporaryDirectory == nil {
		return NSString{}, symbolCallError("NSTemporaryDirectory", "10.0", _nSTemporaryDirectoryErr)
	}
	return _nSTemporaryDirectory(), nil
}

// NSTemporaryDirectory returns the path of the temporary directory for the current user.
//
// It panics if NSTemporaryDirectory is unavailable at run time;
// use [TryNSTemporaryDirectory] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/Foundation/NSTemporaryDirectory()
func NSTemporaryDirectory() NSString {
	result, callErr := TryNSTemporaryDirectory()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

// NSUnionRange returns the union of the specified ranges.
//
// See: https://developer.apple.com/documentation/Foundation/NSUnionRange(_:_:)
func NSUnionRange(range1 NSRange, range2 NSRange) NSRange {
	return nsUnionRange(range1, range2)
}

// NSUnionRect calculates the union of two rectangles.
//
// See: https://developer.apple.com/documentation/Foundation/NSUnionRect(_:_:)
func NSUnionRect(aRect corefoundation.CGRect, bRect corefoundation.CGRect) corefoundation.CGRect {
	return nsUnionRect(aRect, bRect)
}

var _nSUserName func() NSString
var _nSUserNameErr error

// TryNSUserName is like [NSUserName] but returns an error
// instead of panicking if NSUserName is unavailable at run time.
func TryNSUserName() (NSString, error) {
	if _nSUserName == nil {
		return NSString{}, symbolCallError("NSUserName", "10.0", _nSUserNameErr)
	}
	return _nSUserName(), nil
}

// NSUserName returns the logon name of the current user.
//
// It panics if NSUserName is unavailable at run time;
// use [TryNSUserName] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/Foundation/NSUserName()
func NSUserName() NSString {
	result, callErr := TryNSUserName()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nSZoneCallocSymbol uintptr
var _nSZoneCallocErr error

// TryNSZoneCalloc is like [NSZoneCalloc] but returns an error
// instead of panicking if NSZoneCalloc is unavailable at run time.
func TryNSZoneCalloc(zone *NSZone, numElems uint, byteSize uint) (unsafe.Pointer, error) {
	if _nSZoneCallocSymbol == 0 {
		return nil, symbolCallError("NSZoneCalloc", "10.0", _nSZoneCallocErr)
	}
	_r1 := appleffi.Call3(_nSZoneCallocSymbol, uintptr(unsafe.Pointer(zone)), uintptr(numElems), uintptr(byteSize))
	return *(*unsafe.Pointer)(unsafe.Pointer(&_r1)), nil
}

// NSZoneCalloc allocates memory in a zone.
//
// It panics if NSZoneCalloc is unavailable at run time;
// use [TryNSZoneCalloc] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Zones are ignored on iOS and 64-bit runtime in macOS. You should not use zones in current development.
//
// See: https://developer.apple.com/documentation/Foundation/NSZoneCalloc
func NSZoneCalloc(zone *NSZone, numElems uint, byteSize uint) unsafe.Pointer {
	result, callErr := TryNSZoneCalloc(zone, numElems, byteSize)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nSZoneFreeSymbol uintptr
var _nSZoneFreeErr error

// TryNSZoneFree is like [NSZoneFree] but returns an error
// instead of panicking if NSZoneFree is unavailable at run time.
func TryNSZoneFree(zone *NSZone, ptr unsafe.Pointer) error {
	if _nSZoneFreeSymbol == 0 {
		return symbolCallError("NSZoneFree", "10.0", _nSZoneFreeErr)
	}
	appleffi.Call2(_nSZoneFreeSymbol, uintptr(unsafe.Pointer(zone)), uintptr(ptr))
	return nil
}

// NSZoneFree deallocates a block of memory in the specified zone.
//
// It panics if NSZoneFree is unavailable at run time;
// use [TryNSZoneFree] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Zones are ignored on iOS and 64-bit runtime in macOS. You should not use zones in current development.
//
// See: https://developer.apple.com/documentation/Foundation/NSZoneFree
func NSZoneFree(zone *NSZone, ptr unsafe.Pointer) {
	if callErr := TryNSZoneFree(zone, ptr); callErr != nil {
		panic(callErr)
	}
}

var _nSZoneFromPointerSymbol uintptr
var _nSZoneFromPointerErr error

// TryNSZoneFromPointer is like [NSZoneFromPointer] but returns an error
// instead of panicking if NSZoneFromPointer is unavailable at run time.
func TryNSZoneFromPointer(ptr unsafe.Pointer) (*NSZone, error) {
	if _nSZoneFromPointerSymbol == 0 {
		return nil, symbolCallError("NSZoneFromPointer", "10.0", _nSZoneFromPointerErr)
	}
	_r1 := appleffi.Call1(_nSZoneFromPointerSymbol, uintptr(ptr))
	return *(*(*NSZone))(unsafe.Pointer(&_r1)), nil
}

// NSZoneFromPointer gets the zone for a given block of memory.
//
// It panics if NSZoneFromPointer is unavailable at run time;
// use [TryNSZoneFromPointer] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Zones are ignored on iOS and 64-bit runtime in macOS. You should not use zones in current development.
//
// See: https://developer.apple.com/documentation/Foundation/NSZoneFromPointer
func NSZoneFromPointer(ptr unsafe.Pointer) *NSZone {
	result, callErr := TryNSZoneFromPointer(ptr)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nSZoneMallocSymbol uintptr
var _nSZoneMallocErr error

// TryNSZoneMalloc is like [NSZoneMalloc] but returns an error
// instead of panicking if NSZoneMalloc is unavailable at run time.
func TryNSZoneMalloc(zone *NSZone, size uint) (unsafe.Pointer, error) {
	if _nSZoneMallocSymbol == 0 {
		return nil, symbolCallError("NSZoneMalloc", "10.0", _nSZoneMallocErr)
	}
	_r1 := appleffi.Call2(_nSZoneMallocSymbol, uintptr(unsafe.Pointer(zone)), uintptr(size))
	return *(*unsafe.Pointer)(unsafe.Pointer(&_r1)), nil
}

// NSZoneMalloc allocates memory in a zone.
//
// It panics if NSZoneMalloc is unavailable at run time;
// use [TryNSZoneMalloc] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Zones are ignored on iOS and 64-bit runtime in macOS. You should not use zones in current development.
//
// See: https://developer.apple.com/documentation/Foundation/NSZoneMalloc
func NSZoneMalloc(zone *NSZone, size uint) unsafe.Pointer {
	result, callErr := TryNSZoneMalloc(zone, size)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nSZoneName func(zone *NSZone) NSString
var _nSZoneNameErr error

// TryNSZoneName is like [NSZoneName] but returns an error
// instead of panicking if NSZoneName is unavailable at run time.
func TryNSZoneName(zone *NSZone) (NSString, error) {
	if _nSZoneName == nil {
		return NSString{}, symbolCallError("NSZoneName", "10.0", _nSZoneNameErr)
	}
	return _nSZoneName(zone), nil
}

// NSZoneName returns the name of the specified zone.
//
// It panics if NSZoneName is unavailable at run time;
// use [TryNSZoneName] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Zones are ignored on iOS and 64-bit runtime in macOS. You should not use zones in current development.
//
// See: https://developer.apple.com/documentation/Foundation/NSZoneName
func NSZoneName(zone *NSZone) NSString {
	result, callErr := TryNSZoneName(zone)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nSZoneReallocSymbol uintptr
var _nSZoneReallocErr error

// TryNSZoneRealloc is like [NSZoneRealloc] but returns an error
// instead of panicking if NSZoneRealloc is unavailable at run time.
func TryNSZoneRealloc(zone *NSZone, ptr unsafe.Pointer, size uint) (unsafe.Pointer, error) {
	if _nSZoneReallocSymbol == 0 {
		return nil, symbolCallError("NSZoneRealloc", "10.0", _nSZoneReallocErr)
	}
	_r1 := appleffi.Call3(_nSZoneReallocSymbol, uintptr(unsafe.Pointer(zone)), uintptr(ptr), uintptr(size))
	return *(*unsafe.Pointer)(unsafe.Pointer(&_r1)), nil
}

// NSZoneRealloc allocates memory in a zone.
//
// It panics if NSZoneRealloc is unavailable at run time;
// use [TryNSZoneRealloc] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Zones are ignored on iOS and 64-bit runtime in macOS. You should not use zones in current development.
//
// See: https://developer.apple.com/documentation/Foundation/NSZoneRealloc
func NSZoneRealloc(zone *NSZone, ptr unsafe.Pointer, size uint) unsafe.Pointer {
	result, callErr := TryNSZoneRealloc(zone, ptr, size)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nXReadNSObjectFromCoder func(decoder NSCoder) objectivec.Object
var _nXReadNSObjectFromCoderErr error

// TryNXReadNSObjectFromCoder is like [NXReadNSObjectFromCoder] but returns an error
// instead of panicking if NXReadNSObjectFromCoder is unavailable at run time.
func TryNXReadNSObjectFromCoder(decoder NSCoder) (objectivec.Object, error) {
	if _nXReadNSObjectFromCoder == nil {
		return objectivec.Object{}, symbolCallError("NXReadNSObjectFromCoder", "10.0", _nXReadNSObjectFromCoderErr)
	}
	return _nXReadNSObjectFromCoder(decoder), nil
}

// NXReadNSObjectFromCoder returns the next object from the coder.
//
// It panics if NXReadNSObjectFromCoder is unavailable at run time;
// use [TryNXReadNSObjectFromCoder] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.5.
//
// See: https://developer.apple.com/documentation/Foundation/NXReadNSObjectFromCoder
func NXReadNSObjectFromCoder(decoder NSCoder) objectivec.Object {
	result, callErr := TryNXReadNSObjectFromCoder(decoder)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

func init() {
	if frameworkHandle == 0 {
		return
	}
	registerFunc(&_nSAllHashTableObjects, &_nSAllHashTableObjectsErr, frameworkHandle, "NSAllHashTableObjects", "10.0")
	registerFunc(&_nSAllMapTableKeys, &_nSAllMapTableKeysErr, frameworkHandle, "NSAllMapTableKeys", "10.0")
	registerFunc(&_nSAllMapTableValues, &_nSAllMapTableValuesErr, frameworkHandle, "NSAllMapTableValues", "10.0")
	registerSymbol(&_nSAllocateCollectableSymbol, &_nSAllocateCollectableErr, frameworkHandle, "NSAllocateCollectable", "10.0")
	registerSymbol(&_nSAllocateMemoryPagesSymbol, &_nSAllocateMemoryPagesErr, frameworkHandle, "NSAllocateMemoryPages", "10.0")
	registerFunc(&_nSAllocateObject, &_nSAllocateObjectErr, frameworkHandle, "NSAllocateObject", "10.0")
	registerFunc(&_nSClassFromString, &_nSClassFromStringErr, frameworkHandle, "NSClassFromString", "10.0")
	registerFunc(&_nSCompareHashTables, &_nSCompareHashTablesErr, frameworkHandle, "NSCompareHashTables", "10.0")
	registerFunc(&_nSCompareMapTables, &_nSCompareMapTablesErr, frameworkHandle, "NSCompareMapTables", "10.0")
	registerFunc(&_nSCopyHashTableWithZone, &_nSCopyHashTableWithZoneErr, frameworkHandle, "NSCopyHashTableWithZone", "10.0")
	registerFunc(&_nSCopyMapTableWithZone, &_nSCopyMapTableWithZoneErr, frameworkHandle, "NSCopyMapTableWithZone", "10.0")
	registerSymbol(&_nSCopyMemoryPagesSymbol, &_nSCopyMemoryPagesErr, frameworkHandle, "NSCopyMemoryPages", "10.0")
	registerFunc(&_nSCopyObject, &_nSCopyObjectErr, frameworkHandle, "NSCopyObject", "10.0")
	registerSymbol(&_nSCountFramesSymbol, &_nSCountFramesErr, frameworkHandle, "NSCountFrames", "10.0")
	registerFunc(&_nSCountHashTable, &_nSCountHashTableErr, frameworkHandle, "NSCountHashTable", "10.0")
	registerFunc(&_nSCountMapTable, &_nSCountMapTableErr, frameworkHandle, "NSCountMapTable", "10.0")
	registerFunc(&_nSCreateHashTable, &_nSCreateHashTableErr, frameworkHandle, "NSCreateHashTable", "10.0")
	registerFunc(&_nSCreateHashTableWithZone, &_nSCreateHashTableWithZoneErr, frameworkHandle, "NSCreateHashTableWithZone", "10.0")
	registerFunc(&_nSCreateMapTable, &_nSCreateMapTableErr, frameworkHandle, "NSCreateMapTable", "10.0")
	registerFunc(&_nSCreateMapTableWithZone, &_nSCreateMapTableWithZoneErr, frameworkHandle, "NSCreateMapTableWithZone", "10.0")
	registerSymbol(&_nSCreateZoneSymbol, &_nSCreateZoneErr, frameworkHandle, "NSCreateZone", "10.0")
	registerSymbol(&_nSDeallocateMemoryPagesSymbol, &_nSDeallocateMemoryPagesErr, frameworkHandle, "NSDeallocateMemoryPages", "10.0")
	registerFunc(&_nSDeallocateObject, &_nSDeallocateObjectErr, frameworkHandle, "NSDeallocateObject", "10.0")
	registerSymbol(&_nSDecimalAddSymbol, &_nSDecimalAddErr, frameworkHandle, "NSDecimalAdd", "10.0")
	registerSymbol(&_nSDecimalCompactSymbol, &_nSDecimalCompactErr, frameworkHandle, "NSDecimalCompact", "10.0")
	registerSymbol(&_nSDecimalCompareSymbol, &_nSDecimalCompareErr, frameworkHandle, "NSDecimalCompare", "10.0")
	registerSymbol(&_nSDecimalCopySymbol, &_nSDecimalCopyErr, frameworkHandle, "NSDecimalCopy", "10.0")
	registerSymbol(&_nSDecimalDivideSymbol, &_nSDecimalDivideErr, frameworkHandle, "NSDecimalDivide", "10.0")
	registerSymbol(&_nSDecimalMultiplySymbol, &_nSDecimalMultiplyErr, frameworkHandle, "NSDecimalMultiply", "10.0")
	registerSymbol(&_nSDecimalMultiplyByPowerOf10Symbol, &_nSDecimalMultiplyByPowerOf10Err, frameworkHandle, "NSDecimalMultiplyByPowerOf10", "10.0")
	registerSymbol(&_nSDecimalNormalizeSymbol, &_nSDecimalNormalizeErr, frameworkHandle, "NSDecimalNormalize", "10.0")
	registerSymbol(&_nSDecimalPowerSymbol, &_nSDecimalPowerErr, frameworkHandle, "NSDecimalPower", "10.0")
	registerSymbol(&_nSDecimalRoundSymbol, &_nSDecimalRoundErr, frameworkHandle, "NSDecimalRound", "10.0")
	registerFunc(&_nSDecimalString, &_nSDecimalStringErr, frameworkHandle, "NSDecimalString", "10.0")
	registerSymbol(&_nSDecimalSubtractSymbol, &_nSDecimalSubtractErr, frameworkHandle, "NSDecimalSubtract", "10.0")
	registerFunc(&_nSDecrementExtraRefCountWasZero, &_nSDecrementExtraRefCountWasZeroErr, frameworkHandle, "NSDecrementExtraRefCountWasZero", "10.0")
	registerSymbol(&_nSDefaultMallocZoneSymbol, &_nSDefaultMallocZoneErr, frameworkHandle, "NSDefaultMallocZone", "10.0")
	registerSymbol(&_nSEndHashTableEnumerationSymbol, &_nSEndHashTableEnumerationErr, frameworkHandle, "NSEndHashTableEnumeration", "10.0")
	registerSymbol(&_nSEndMapTableEnumerationSymbol, &_nSEndMapTableEnumerationErr, frameworkHandle, "NSEndMapTableEnumeration", "10.0")
	registerFunc(&_nSEnumerateHashTable, &_nSEnumerateHashTableErr, frameworkHandle, "NSEnumerateHashTable", "10.0")
	registerFunc(&_nSEnumerateMapTable, &_nSEnumerateMapTableErr, frameworkHandle, "NSEnumerateMapTable", "10.0")
	registerFunc(&_nSExtraRefCount, &_nSExtraRefCountErr, frameworkHandle, "NSExtraRefCount", "10.0")
	registerFunc(&_nSFileTypeForHFSTypeCode, &_nSFileTypeForHFSTypeCodeErr, frameworkHandle, "NSFileTypeForHFSTypeCode", "10.0")
	registerSymbol(&_nSFrameAddressSymbol, &_nSFrameAddressErr, frameworkHandle, "NSFrameAddress", "10.0")
	registerFunc(&_nSFreeHashTable, &_nSFreeHashTableErr, frameworkHandle, "NSFreeHashTable", "10.0")
	registerFunc(&_nSFreeMapTable, &_nSFreeMapTableErr, frameworkHandle, "NSFreeMapTable", "10.0")
	registerFunc(&_nSFullUserName, &_nSFullUserNameErr, frameworkHandle, "NSFullUserName", "10.0")
	registerFunc(&_nSGetSizeAndAlignment, &_nSGetSizeAndAlignmentErr, frameworkHandle, "NSGetSizeAndAlignment", "10.0")
	registerSymbol(&_nSGetUncaughtExceptionHandlerSymbol, &_nSGetUncaughtExceptionHandlerErr, frameworkHandle, "NSGetUncaughtExceptionHandler", "10.0")
	registerFunc(&_nSHFSTypeCodeFromFileType, &_nSHFSTypeCodeFromFileTypeErr, frameworkHandle, "NSHFSTypeCodeFromFileType", "10.0")
	registerFunc(&_nSHFSTypeOfFile, &_nSHFSTypeOfFileErr, frameworkHandle, "NSHFSTypeOfFile", "10.0")
	registerFunc(&_nSHashGet, &_nSHashGetErr, frameworkHandle, "NSHashGet", "10.0")
	registerFunc(&_nSHashInsert, &_nSHashInsertErr, frameworkHandle, "NSHashInsert", "10.0")
	registerFunc(&_nSHashInsertIfAbsent, &_nSHashInsertIfAbsentErr, frameworkHandle, "NSHashInsertIfAbsent", "10.0")
	registerFunc(&_nSHashInsertKnownAbsent, &_nSHashInsertKnownAbsentErr, frameworkHandle, "NSHashInsertKnownAbsent", "10.0")
	registerFunc(&_nSHashRemove, &_nSHashRemoveErr, frameworkHandle, "NSHashRemove", "10.0")
	registerFunc(&_nSHomeDirectory, &_nSHomeDirectoryErr, frameworkHandle, "NSHomeDirectory", "10.0")
	registerFunc(&_nSHomeDirectoryForUser, &_nSHomeDirectoryForUserErr, frameworkHandle, "NSHomeDirectoryForUser", "10.0")
	registerFunc(&_nSIncrementExtraRefCount, &_nSIncrementExtraRefCountErr, frameworkHandle, "NSIncrementExtraRefCount", "10.0")
	registerFunc(&_nSIsFreedObject, &_nSIsFreedObjectErr, frameworkHandle, "NSIsFreedObject", "10.0")
	registerSymbol(&_nSLogPageSizeSymbol, &_nSLogPageSizeErr, frameworkHandle, "NSLogPageSize", "10.0")
	registerFunc(&_nSLogv, &_nSLogvErr, frameworkHandle, "NSLogv", "10.0")
	registerFunc(&_nSMapGet, &_nSMapGetErr, frameworkHandle, "NSMapGet", "10.0")
	registerFunc(&_nSMapInsert, &_nSMapInsertErr, frameworkHandle, "NSMapInsert", "10.0")
	registerFunc(&_nSMapInsertIfAbsent, &_nSMapInsertIfAbsentErr, frameworkHandle, "NSMapInsertIfAbsent", "10.0")
	registerFunc(&_nSMapInsertKnownAbsent, &_nSMapInsertKnownAbsentErr, frameworkHandle, "NSMapInsertKnownAbsent", "10.0")
	registerFunc(&_nSMapMember, &_nSMapMemberErr, frameworkHandle, "NSMapMember", "10.0")
	registerFunc(&_nSMapRemove, &_nSMapRemoveErr, frameworkHandle, "NSMapRemove", "10.0")
	registerSymbol(&_nSNextHashEnumeratorItemSymbol, &_nSNextHashEnumeratorItemErr, frameworkHandle, "NSNextHashEnumeratorItem", "10.0")
	registerSymbol(&_nSNextMapEnumeratorPairSymbol, &_nSNextMapEnumeratorPairErr, frameworkHandle, "NSNextMapEnumeratorPair", "10.0")
	registerFunc(&_nSOpenStepRootDirectory, &_nSOpenStepRootDirectoryErr, frameworkHandle, "NSOpenStepRootDirectory", "10.0")
	registerSymbol(&_nSPageSizeSymbol, &_nSPageSizeErr, frameworkHandle, "NSPageSize", "10.0")
	registerFunc(&_nSPointFromString, &_nSPointFromStringErr, frameworkHandle, "NSPointFromString", "10.0")
	registerFunc(&_nSProtocolFromString, &_nSProtocolFromStringErr, frameworkHandle, "NSProtocolFromString", "10.5")
	registerFunc(&_nSRangeFromString, &_nSRangeFromStringErr, frameworkHandle, "NSRangeFromString", "10.0")
	registerSymbol(&_nSReallocateCollectableSymbol, &_nSReallocateCollectableErr, frameworkHandle, "NSReallocateCollectable", "10.0")
	registerFunc(&_nSRecordAllocationEvent, &_nSRecordAllocationEventErr, frameworkHandle, "NSRecordAllocationEvent", "10.0")
	registerFunc(&_nSRectFromString, &_nSRectFromStringErr, frameworkHandle, "NSRectFromString", "10.0")
	registerSymbol(&_nSRecycleZoneSymbol, &_nSRecycleZoneErr, frameworkHandle, "NSRecycleZone", "10.0")
	registerFunc(&_nSResetHashTable, &_nSResetHashTableErr, frameworkHandle, "NSResetHashTable", "10.0")
	registerFunc(&_nSResetMapTable, &_nSResetMapTableErr, frameworkHandle, "NSResetMapTable", "10.0")
	registerSymbol(&_nSReturnAddressSymbol, &_nSReturnAddressErr, frameworkHandle, "NSReturnAddress", "10.0")
	registerSymbol(&_nSRoundDownToMultipleOfPageSizeSymbol, &_nSRoundDownToMultipleOfPageSizeErr, frameworkHandle, "NSRoundDownToMultipleOfPageSize", "10.0")
	registerSymbol(&_nSRoundUpToMultipleOfPageSizeSymbol, &_nSRoundUpToMultipleOfPageSizeErr, frameworkHandle, "NSRoundUpToMultipleOfPageSize", "10.0")
	registerFunc(&_nSSelectorFromString, &_nSSelectorFromStringErr, frameworkHandle, "NSSelectorFromString", "10.0")
	registerFunc(&_nSSetUncaughtExceptionHandler, &_nSSetUncaughtExceptionHandlerErr, frameworkHandle, "NSSetUncaughtExceptionHandler", "10.0")
	registerFunc(&_nSSetZoneName, &_nSSetZoneNameErr, frameworkHandle, "NSSetZoneName", "10.0")
	registerFunc(&_nSShouldRetainWithZone, &_nSShouldRetainWithZoneErr, frameworkHandle, "NSShouldRetainWithZone", "10.0")
	registerFunc(&_nSSizeFromString, &_nSSizeFromStringErr, frameworkHandle, "NSSizeFromString", "10.0")
	registerFunc(&_nSStringFromClass, &_nSStringFromClassErr, frameworkHandle, "NSStringFromClass", "10.0")
	registerFunc(&_nSStringFromHashTable, &_nSStringFromHashTableErr, frameworkHandle, "NSStringFromHashTable", "10.0")
	registerFunc(&_nSStringFromMapTable, &_nSStringFromMapTableErr, frameworkHandle, "NSStringFromMapTable", "10.0")
	registerFunc(&_nSStringFromPoint, &_nSStringFromPointErr, frameworkHandle, "NSStringFromPoint", "10.0")
	registerFunc(&_nSStringFromProtocol, &_nSStringFromProtocolErr, frameworkHandle, "NSStringFromProtocol", "10.5")
	registerFunc(&_nSStringFromRange, &_nSStringFromRangeErr, frameworkHandle, "NSStringFromRange", "10.0")
	registerFunc(&_nSStringFromRect, &_nSStringFromRectErr, frameworkHandle, "NSStringFromRect", "10.0")
	registerFunc(&_nSStringFromSelector, &_nSStringFromSelectorErr, frameworkHandle, "NSStringFromSelector", "10.0")
	registerFunc(&_nSStringFromSize, &_nSStringFromSizeErr, frameworkHandle, "NSStringFromSize", "10.0")
	registerFunc(&_nSTemporaryDirectory, &_nSTemporaryDirectoryErr, frameworkHandle, "NSTemporaryDirectory", "10.0")
	registerFunc(&_nSUserName, &_nSUserNameErr, frameworkHandle, "NSUserName", "10.0")
	registerSymbol(&_nSZoneCallocSymbol, &_nSZoneCallocErr, frameworkHandle, "NSZoneCalloc", "10.0")
	registerSymbol(&_nSZoneFreeSymbol, &_nSZoneFreeErr, frameworkHandle, "NSZoneFree", "10.0")
	registerSymbol(&_nSZoneFromPointerSymbol, &_nSZoneFromPointerErr, frameworkHandle, "NSZoneFromPointer", "10.0")
	registerSymbol(&_nSZoneMallocSymbol, &_nSZoneMallocErr, frameworkHandle, "NSZoneMalloc", "10.0")
	registerFunc(&_nSZoneName, &_nSZoneNameErr, frameworkHandle, "NSZoneName", "10.0")
	registerSymbol(&_nSZoneReallocSymbol, &_nSZoneReallocErr, frameworkHandle, "NSZoneRealloc", "10.0")
	registerFunc(&_nXReadNSObjectFromCoder, &_nXReadNSObjectFromCoderErr, frameworkHandle, "NXReadNSObjectFromCoder", "10.0")
}
