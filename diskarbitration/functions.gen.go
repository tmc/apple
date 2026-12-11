// Code generated from Apple documentation for DiskArbitration. DO NOT EDIT.

package diskarbitration

import (
	"fmt"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/dispatch"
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
		return fmt.Sprintf("DiskArbitration: symbol %s unavailable on this system (introduced in macOS %s)", e.symbol, e.introduced)
	}
	return fmt.Sprintf("DiskArbitration: symbol %s unavailable on this system", e.symbol)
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
		return fmt.Errorf("DiskArbitration: symbol %s unavailable because the framework could not be loaded", name)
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
			*errDst = fmt.Errorf("DiskArbitration: register symbol %s: %v", name, r)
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

// SymbolAddress returns the address of name in DiskArbitration, whether or not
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
		return 0, fmt.Errorf("DiskArbitration: symbol %s unavailable because the framework could not be loaded", name)
	}
	sym, err := purego.Dlsym(frameworkHandle, name)
	if err != nil || sym == 0 {
		return 0, missingSymbolError(name, "", err)
	}
	return sym, nil
}

// SymbolAvailable reports whether the DiskArbitration C symbol name was resolved
// in the loaded framework at startup.
func SymbolAvailable(name string) bool {
	_, err := SymbolAddress(name)
	return err == nil
}

// SymbolError returns the error from resolving the DiskArbitration C symbol name,
// or nil if the symbol is available.
func SymbolError(name string) error {
	_, err := SymbolAddress(name)
	return err
}

// BindFunc binds the DiskArbitration symbol name into fptr, which must be a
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
			err = fmt.Errorf("DiskArbitration: bind symbol %s: %v", name, r)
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

var _dAApprovalSessionCreateSymbol uintptr
var _dAApprovalSessionCreateErr error

// TryDAApprovalSessionCreate is like [DAApprovalSessionCreate] but returns an error
// instead of panicking if DAApprovalSessionCreate is unavailable at run time.
func TryDAApprovalSessionCreate(allocator corefoundation.CFAllocatorRef) (DAApprovalSessionRef, error) {
	if _dAApprovalSessionCreateSymbol == 0 {
		return *new(DAApprovalSessionRef), symbolCallError("DAApprovalSessionCreate", "10.4", _dAApprovalSessionCreateErr)
	}
	_r1 := appleffi.Call1(_dAApprovalSessionCreateSymbol, uintptr(allocator))
	return DAApprovalSessionRef(_r1), nil
}

// DAApprovalSessionCreate.
//
// It panics if DAApprovalSessionCreate is unavailable at run time;
// use [TryDAApprovalSessionCreate] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/DiskArbitration/DAApprovalSessionCreate
func DAApprovalSessionCreate(allocator corefoundation.CFAllocatorRef) DAApprovalSessionRef {
	result, callErr := TryDAApprovalSessionCreate(allocator)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _dAApprovalSessionGetTypeIDSymbol uintptr
var _dAApprovalSessionGetTypeIDErr error

// TryDAApprovalSessionGetTypeID is like [DAApprovalSessionGetTypeID] but returns an error
// instead of panicking if DAApprovalSessionGetTypeID is unavailable at run time.
func TryDAApprovalSessionGetTypeID() (uint, error) {
	if _dAApprovalSessionGetTypeIDSymbol == 0 {
		return 0, symbolCallError("DAApprovalSessionGetTypeID", "10.4", _dAApprovalSessionGetTypeIDErr)
	}
	_r1 := appleffi.Call0(_dAApprovalSessionGetTypeIDSymbol)
	return uint(_r1), nil
}

// DAApprovalSessionGetTypeID.
//
// It panics if DAApprovalSessionGetTypeID is unavailable at run time;
// use [TryDAApprovalSessionGetTypeID] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/DiskArbitration/DAApprovalSessionGetTypeID
func DAApprovalSessionGetTypeID() uint {
	result, callErr := TryDAApprovalSessionGetTypeID()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _dAApprovalSessionScheduleWithRunLoopSymbol uintptr
var _dAApprovalSessionScheduleWithRunLoopErr error

// TryDAApprovalSessionScheduleWithRunLoop is like [DAApprovalSessionScheduleWithRunLoop] but returns an error
// instead of panicking if DAApprovalSessionScheduleWithRunLoop is unavailable at run time.
func TryDAApprovalSessionScheduleWithRunLoop(session DAApprovalSessionRef, runLoop corefoundation.CFRunLoopRef, runLoopMode corefoundation.CFStringRef) error {
	if _dAApprovalSessionScheduleWithRunLoopSymbol == 0 {
		return symbolCallError("DAApprovalSessionScheduleWithRunLoop", "10.4", _dAApprovalSessionScheduleWithRunLoopErr)
	}
	appleffi.Call3(_dAApprovalSessionScheduleWithRunLoopSymbol, uintptr(session), uintptr(runLoop), uintptr(runLoopMode))
	return nil
}

// DAApprovalSessionScheduleWithRunLoop.
//
// It panics if DAApprovalSessionScheduleWithRunLoop is unavailable at run time;
// use [TryDAApprovalSessionScheduleWithRunLoop] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/DiskArbitration/DAApprovalSessionScheduleWithRunLoop
func DAApprovalSessionScheduleWithRunLoop(session DAApprovalSessionRef, runLoop corefoundation.CFRunLoopRef, runLoopMode corefoundation.CFStringRef) {
	if callErr := TryDAApprovalSessionScheduleWithRunLoop(session, runLoop, runLoopMode); callErr != nil {
		panic(callErr)
	}
}

var _dAApprovalSessionUnscheduleFromRunLoopSymbol uintptr
var _dAApprovalSessionUnscheduleFromRunLoopErr error

// TryDAApprovalSessionUnscheduleFromRunLoop is like [DAApprovalSessionUnscheduleFromRunLoop] but returns an error
// instead of panicking if DAApprovalSessionUnscheduleFromRunLoop is unavailable at run time.
func TryDAApprovalSessionUnscheduleFromRunLoop(session DAApprovalSessionRef, runLoop corefoundation.CFRunLoopRef, runLoopMode corefoundation.CFStringRef) error {
	if _dAApprovalSessionUnscheduleFromRunLoopSymbol == 0 {
		return symbolCallError("DAApprovalSessionUnscheduleFromRunLoop", "10.4", _dAApprovalSessionUnscheduleFromRunLoopErr)
	}
	appleffi.Call3(_dAApprovalSessionUnscheduleFromRunLoopSymbol, uintptr(session), uintptr(runLoop), uintptr(runLoopMode))
	return nil
}

// DAApprovalSessionUnscheduleFromRunLoop.
//
// It panics if DAApprovalSessionUnscheduleFromRunLoop is unavailable at run time;
// use [TryDAApprovalSessionUnscheduleFromRunLoop] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/DiskArbitration/DAApprovalSessionUnscheduleFromRunLoop
func DAApprovalSessionUnscheduleFromRunLoop(session DAApprovalSessionRef, runLoop corefoundation.CFRunLoopRef, runLoopMode corefoundation.CFStringRef) {
	if callErr := TryDAApprovalSessionUnscheduleFromRunLoop(session, runLoop, runLoopMode); callErr != nil {
		panic(callErr)
	}
}

var _dADiskClaim func(disk DADiskRef, options DADiskClaimOptions, release DADiskClaimReleaseCallback, releaseContext unsafe.Pointer, callback DADiskClaimCallback, callbackContext unsafe.Pointer)
var _dADiskClaimErr error

// TryDADiskClaim is like [DADiskClaim] but returns an error
// instead of panicking if DADiskClaim is unavailable at run time.
func TryDADiskClaim(disk DADiskRef, options DADiskClaimOptions, release DADiskClaimReleaseCallback, releaseContext unsafe.Pointer, callback DADiskClaimCallback, callbackContext unsafe.Pointer) error {
	if _dADiskClaim == nil {
		return symbolCallError("DADiskClaim", "10.4", _dADiskClaimErr)
	}
	_dADiskClaim(disk, options, release, releaseContext, callback, callbackContext)
	return nil
}

// DADiskClaim claims the specified disk object for exclusive use.
//
// It panics if DADiskClaim is unavailable at run time;
// use [TryDADiskClaim] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/DiskArbitration/DADiskClaim(_:_:_:_:_:_:)
func DADiskClaim(disk DADiskRef, options DADiskClaimOptions, release DADiskClaimReleaseCallback, releaseContext unsafe.Pointer, callback DADiskClaimCallback, callbackContext unsafe.Pointer) {
	if callErr := TryDADiskClaim(disk, options, release, releaseContext, callback, callbackContext); callErr != nil {
		panic(callErr)
	}
}

var _dADiskCopyDescriptionSymbol uintptr
var _dADiskCopyDescriptionErr error

// TryDADiskCopyDescription is like [DADiskCopyDescription] but returns an error
// instead of panicking if DADiskCopyDescription is unavailable at run time.
func TryDADiskCopyDescription(disk DADiskRef) (corefoundation.CFDictionaryRef, error) {
	if _dADiskCopyDescriptionSymbol == 0 {
		return *new(corefoundation.CFDictionaryRef), symbolCallError("DADiskCopyDescription", "10.4", _dADiskCopyDescriptionErr)
	}
	_r1 := appleffi.Call1(_dADiskCopyDescriptionSymbol, uintptr(disk))
	return corefoundation.CFDictionaryRef(_r1), nil
}

// DADiskCopyDescription obtains the Disk Arbitration description of the specified disk.
//
// It panics if DADiskCopyDescription is unavailable at run time;
// use [TryDADiskCopyDescription] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/DiskArbitration/DADiskCopyDescription(_:)
func DADiskCopyDescription(disk DADiskRef) corefoundation.CFDictionaryRef {
	result, callErr := TryDADiskCopyDescription(disk)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _dADiskCopyIOMediaSymbol uintptr
var _dADiskCopyIOMediaErr error

// TryDADiskCopyIOMedia is like [DADiskCopyIOMedia] but returns an error
// instead of panicking if DADiskCopyIOMedia is unavailable at run time.
func TryDADiskCopyIOMedia(disk DADiskRef) (uint32, error) {
	if _dADiskCopyIOMediaSymbol == 0 {
		return 0, symbolCallError("DADiskCopyIOMedia", "10.4", _dADiskCopyIOMediaErr)
	}
	_r1 := appleffi.Call1(_dADiskCopyIOMediaSymbol, uintptr(disk))
	return uint32(_r1), nil
}

// DADiskCopyIOMedia obtains the I/O Kit media object for the specified disk.
//
// It panics if DADiskCopyIOMedia is unavailable at run time;
// use [TryDADiskCopyIOMedia] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/DiskArbitration/DADiskCopyIOMedia(_:)
func DADiskCopyIOMedia(disk DADiskRef) uint32 {
	result, callErr := TryDADiskCopyIOMedia(disk)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _dADiskCopyWholeDiskSymbol uintptr
var _dADiskCopyWholeDiskErr error

// TryDADiskCopyWholeDisk is like [DADiskCopyWholeDisk] but returns an error
// instead of panicking if DADiskCopyWholeDisk is unavailable at run time.
func TryDADiskCopyWholeDisk(disk DADiskRef) (DADiskRef, error) {
	if _dADiskCopyWholeDiskSymbol == 0 {
		return *new(DADiskRef), symbolCallError("DADiskCopyWholeDisk", "10.4", _dADiskCopyWholeDiskErr)
	}
	_r1 := appleffi.Call1(_dADiskCopyWholeDiskSymbol, uintptr(disk))
	return DADiskRef(_r1), nil
}

// DADiskCopyWholeDisk obtain the associated whole disk object for the specified disk.
//
// It panics if DADiskCopyWholeDisk is unavailable at run time;
// use [TryDADiskCopyWholeDisk] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/DiskArbitration/DADiskCopyWholeDisk(_:)
func DADiskCopyWholeDisk(disk DADiskRef) DADiskRef {
	result, callErr := TryDADiskCopyWholeDisk(disk)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _dADiskCreateFromBSDName func(allocator corefoundation.CFAllocatorRef, session DASessionRef, name string) DADiskRef
var _dADiskCreateFromBSDNameErr error

// TryDADiskCreateFromBSDName is like [DADiskCreateFromBSDName] but returns an error
// instead of panicking if DADiskCreateFromBSDName is unavailable at run time.
func TryDADiskCreateFromBSDName(allocator corefoundation.CFAllocatorRef, session DASessionRef, name string) (DADiskRef, error) {
	if _dADiskCreateFromBSDName == nil {
		return *new(DADiskRef), symbolCallError("DADiskCreateFromBSDName", "10.4", _dADiskCreateFromBSDNameErr)
	}
	return _dADiskCreateFromBSDName(allocator, session, name), nil
}

// DADiskCreateFromBSDName creates a new disk object.
//
// It panics if DADiskCreateFromBSDName is unavailable at run time;
// use [TryDADiskCreateFromBSDName] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/DiskArbitration/DADiskCreateFromBSDName(_:_:_:)
func DADiskCreateFromBSDName(allocator corefoundation.CFAllocatorRef, session DASessionRef, name string) DADiskRef {
	result, callErr := TryDADiskCreateFromBSDName(allocator, session, name)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _dADiskCreateFromIOMediaSymbol uintptr
var _dADiskCreateFromIOMediaErr error

// TryDADiskCreateFromIOMedia is like [DADiskCreateFromIOMedia] but returns an error
// instead of panicking if DADiskCreateFromIOMedia is unavailable at run time.
func TryDADiskCreateFromIOMedia(allocator corefoundation.CFAllocatorRef, session DASessionRef, media uint32) (DADiskRef, error) {
	if _dADiskCreateFromIOMediaSymbol == 0 {
		return *new(DADiskRef), symbolCallError("DADiskCreateFromIOMedia", "10.4", _dADiskCreateFromIOMediaErr)
	}
	_r1 := appleffi.Call3(_dADiskCreateFromIOMediaSymbol, uintptr(allocator), uintptr(session), uintptr(media))
	return DADiskRef(_r1), nil
}

// DADiskCreateFromIOMedia creates a new disk object.
//
// It panics if DADiskCreateFromIOMedia is unavailable at run time;
// use [TryDADiskCreateFromIOMedia] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/DiskArbitration/DADiskCreateFromIOMedia(_:_:_:)
func DADiskCreateFromIOMedia(allocator corefoundation.CFAllocatorRef, session DASessionRef, media uint32) DADiskRef {
	result, callErr := TryDADiskCreateFromIOMedia(allocator, session, media)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _dADiskCreateFromVolumePathSymbol uintptr
var _dADiskCreateFromVolumePathErr error

// TryDADiskCreateFromVolumePath is like [DADiskCreateFromVolumePath] but returns an error
// instead of panicking if DADiskCreateFromVolumePath is unavailable at run time.
func TryDADiskCreateFromVolumePath(allocator corefoundation.CFAllocatorRef, session DASessionRef, path corefoundation.CFURLRef) (DADiskRef, error) {
	if _dADiskCreateFromVolumePathSymbol == 0 {
		return *new(DADiskRef), symbolCallError("DADiskCreateFromVolumePath", "10.7", _dADiskCreateFromVolumePathErr)
	}
	_r1 := appleffi.Call3(_dADiskCreateFromVolumePathSymbol, uintptr(allocator), uintptr(session), uintptr(path))
	return DADiskRef(_r1), nil
}

// DADiskCreateFromVolumePath creates a new disk object.
//
// It panics if DADiskCreateFromVolumePath is unavailable at run time;
// use [TryDADiskCreateFromVolumePath] to get an error instead.
//
// Introduced in macOS 10.7.
//
// See: https://developer.apple.com/documentation/DiskArbitration/DADiskCreateFromVolumePath(_:_:_:)
func DADiskCreateFromVolumePath(allocator corefoundation.CFAllocatorRef, session DASessionRef, path corefoundation.CFURLRef) DADiskRef {
	result, callErr := TryDADiskCreateFromVolumePath(allocator, session, path)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _dADiskEject func(disk DADiskRef, options DADiskEjectOptions, callback DADiskEjectCallback, context unsafe.Pointer)
var _dADiskEjectErr error

// TryDADiskEject is like [DADiskEject] but returns an error
// instead of panicking if DADiskEject is unavailable at run time.
func TryDADiskEject(disk DADiskRef, options DADiskEjectOptions, callback DADiskEjectCallback, context unsafe.Pointer) error {
	if _dADiskEject == nil {
		return symbolCallError("DADiskEject", "10.4", _dADiskEjectErr)
	}
	_dADiskEject(disk, options, callback, context)
	return nil
}

// DADiskEject ejects the specified disk object.
//
// It panics if DADiskEject is unavailable at run time;
// use [TryDADiskEject] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/DiskArbitration/DADiskEject(_:_:_:_:)
func DADiskEject(disk DADiskRef, options DADiskEjectOptions, callback DADiskEjectCallback, context unsafe.Pointer) {
	if callErr := TryDADiskEject(disk, options, callback, context); callErr != nil {
		panic(callErr)
	}
}

var _dADiskGetBSDNameSymbol uintptr
var _dADiskGetBSDNameErr error

// TryDADiskGetBSDName is like [DADiskGetBSDName] but returns an error
// instead of panicking if DADiskGetBSDName is unavailable at run time.
func TryDADiskGetBSDName(disk DADiskRef) (*byte, error) {
	if _dADiskGetBSDNameSymbol == 0 {
		return nil, symbolCallError("DADiskGetBSDName", "10.4", _dADiskGetBSDNameErr)
	}
	_r1 := appleffi.Call1(_dADiskGetBSDNameSymbol, uintptr(disk))
	return *(*(*byte))(unsafe.Pointer(&_r1)), nil
}

// DADiskGetBSDName obtains the BSD device name for the specified disk.
//
// It panics if DADiskGetBSDName is unavailable at run time;
// use [TryDADiskGetBSDName] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/DiskArbitration/DADiskGetBSDName(_:)
func DADiskGetBSDName(disk DADiskRef) *byte {
	result, callErr := TryDADiskGetBSDName(disk)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _dADiskGetOptionsSymbol uintptr
var _dADiskGetOptionsErr error

// TryDADiskGetOptions is like [DADiskGetOptions] but returns an error
// instead of panicking if DADiskGetOptions is unavailable at run time.
func TryDADiskGetOptions(disk DADiskRef) (DADiskOptions, error) {
	if _dADiskGetOptionsSymbol == 0 {
		return *new(DADiskOptions), symbolCallError("DADiskGetOptions", "10.4", _dADiskGetOptionsErr)
	}
	_r1 := appleffi.Call1(_dADiskGetOptionsSymbol, uintptr(disk))
	return DADiskOptions(_r1), nil
}

// DADiskGetOptions obtains the options for the specified disk.
//
// It panics if DADiskGetOptions is unavailable at run time;
// use [TryDADiskGetOptions] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/DiskArbitration/DADiskGetOptions(_:)
func DADiskGetOptions(disk DADiskRef) DADiskOptions {
	result, callErr := TryDADiskGetOptions(disk)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _dADiskGetTypeIDSymbol uintptr
var _dADiskGetTypeIDErr error

// TryDADiskGetTypeID is like [DADiskGetTypeID] but returns an error
// instead of panicking if DADiskGetTypeID is unavailable at run time.
func TryDADiskGetTypeID() (uint, error) {
	if _dADiskGetTypeIDSymbol == 0 {
		return 0, symbolCallError("DADiskGetTypeID", "10.4", _dADiskGetTypeIDErr)
	}
	_r1 := appleffi.Call0(_dADiskGetTypeIDSymbol)
	return uint(_r1), nil
}

// DADiskGetTypeID returns the type identifier of all DADisk instances.
//
// It panics if DADiskGetTypeID is unavailable at run time;
// use [TryDADiskGetTypeID] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/DiskArbitration/DADiskGetTypeID()
func DADiskGetTypeID() uint {
	result, callErr := TryDADiskGetTypeID()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _dADiskIsClaimedSymbol uintptr
var _dADiskIsClaimedErr error

// TryDADiskIsClaimed is like [DADiskIsClaimed] but returns an error
// instead of panicking if DADiskIsClaimed is unavailable at run time.
func TryDADiskIsClaimed(disk DADiskRef) (bool, error) {
	if _dADiskIsClaimedSymbol == 0 {
		return false, symbolCallError("DADiskIsClaimed", "10.4", _dADiskIsClaimedErr)
	}
	_r1 := appleffi.Call1(_dADiskIsClaimedSymbol, uintptr(disk))
	return byte(_r1) != 0, nil
}

// DADiskIsClaimed reports whether or not the disk is claimed.
//
// It panics if DADiskIsClaimed is unavailable at run time;
// use [TryDADiskIsClaimed] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/DiskArbitration/DADiskIsClaimed(_:)
func DADiskIsClaimed(disk DADiskRef) bool {
	result, callErr := TryDADiskIsClaimed(disk)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _dADiskMount func(disk DADiskRef, path corefoundation.CFURLRef, options DADiskMountOptions, callback DADiskMountCallback, context unsafe.Pointer)
var _dADiskMountErr error

// TryDADiskMount is like [DADiskMount] but returns an error
// instead of panicking if DADiskMount is unavailable at run time.
func TryDADiskMount(disk DADiskRef, path corefoundation.CFURLRef, options DADiskMountOptions, callback DADiskMountCallback, context unsafe.Pointer) error {
	if _dADiskMount == nil {
		return symbolCallError("DADiskMount", "10.4", _dADiskMountErr)
	}
	_dADiskMount(disk, path, options, callback, context)
	return nil
}

// DADiskMount mounts the volume at the specified disk object.
//
// It panics if DADiskMount is unavailable at run time;
// use [TryDADiskMount] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/DiskArbitration/DADiskMount(_:_:_:_:_:)
func DADiskMount(disk DADiskRef, path corefoundation.CFURLRef, options DADiskMountOptions, callback DADiskMountCallback, context unsafe.Pointer) {
	if callErr := TryDADiskMount(disk, path, options, callback, context); callErr != nil {
		panic(callErr)
	}
}

var _dADiskMountWithArguments func(disk DADiskRef, path corefoundation.CFURLRef, options DADiskMountOptions, callback DADiskMountCallback, context unsafe.Pointer, arguments *corefoundation.CFStringRef)
var _dADiskMountWithArgumentsErr error

// TryDADiskMountWithArguments is like [DADiskMountWithArguments] but returns an error
// instead of panicking if DADiskMountWithArguments is unavailable at run time.
func TryDADiskMountWithArguments(disk DADiskRef, path corefoundation.CFURLRef, options DADiskMountOptions, callback DADiskMountCallback, context unsafe.Pointer, arguments *corefoundation.CFStringRef) error {
	if _dADiskMountWithArguments == nil {
		return symbolCallError("DADiskMountWithArguments", "10.4", _dADiskMountWithArgumentsErr)
	}
	_dADiskMountWithArguments(disk, path, options, callback, context, arguments)
	return nil
}

// DADiskMountWithArguments mounts the volume at the specified disk object, with the specified mount options.
//
// It panics if DADiskMountWithArguments is unavailable at run time;
// use [TryDADiskMountWithArguments] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/DiskArbitration/DADiskMountWithArguments(_:_:_:_:_:_:)
func DADiskMountWithArguments(disk DADiskRef, path corefoundation.CFURLRef, options DADiskMountOptions, callback DADiskMountCallback, context unsafe.Pointer, arguments *corefoundation.CFStringRef) {
	if callErr := TryDADiskMountWithArguments(disk, path, options, callback, context, arguments); callErr != nil {
		panic(callErr)
	}
}

var _dADiskRename func(disk DADiskRef, name corefoundation.CFStringRef, options DADiskRenameOptions, callback DADiskRenameCallback, context unsafe.Pointer)
var _dADiskRenameErr error

// TryDADiskRename is like [DADiskRename] but returns an error
// instead of panicking if DADiskRename is unavailable at run time.
func TryDADiskRename(disk DADiskRef, name corefoundation.CFStringRef, options DADiskRenameOptions, callback DADiskRenameCallback, context unsafe.Pointer) error {
	if _dADiskRename == nil {
		return symbolCallError("DADiskRename", "10.4", _dADiskRenameErr)
	}
	_dADiskRename(disk, name, options, callback, context)
	return nil
}

// DADiskRename renames the volume at the specified disk object.
//
// It panics if DADiskRename is unavailable at run time;
// use [TryDADiskRename] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/DiskArbitration/DADiskRename(_:_:_:_:_:)
func DADiskRename(disk DADiskRef, name corefoundation.CFStringRef, options DADiskRenameOptions, callback DADiskRenameCallback, context unsafe.Pointer) {
	if callErr := TryDADiskRename(disk, name, options, callback, context); callErr != nil {
		panic(callErr)
	}
}

var _dADiskSetOptionsSymbol uintptr
var _dADiskSetOptionsErr error

// TryDADiskSetOptions is like [DADiskSetOptions] but returns an error
// instead of panicking if DADiskSetOptions is unavailable at run time.
func TryDADiskSetOptions(disk DADiskRef, options DADiskOptions, value bool) (DAReturn, error) {
	if _dADiskSetOptionsSymbol == 0 {
		return *new(DAReturn), symbolCallError("DADiskSetOptions", "10.4", _dADiskSetOptionsErr)
	}
	_r1 := appleffi.Call3(_dADiskSetOptionsSymbol, uintptr(disk), uintptr(options), ffiBoolToUintptr(value))
	return DAReturn(_r1), nil
}

// DADiskSetOptions sets the options for the specified disk.
//
// It panics if DADiskSetOptions is unavailable at run time;
// use [TryDADiskSetOptions] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/DiskArbitration/DADiskSetOptions(_:_:_:)
func DADiskSetOptions(disk DADiskRef, options DADiskOptions, value bool) DAReturn {
	result, callErr := TryDADiskSetOptions(disk, options, value)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _dADiskUnclaimSymbol uintptr
var _dADiskUnclaimErr error

// TryDADiskUnclaim is like [DADiskUnclaim] but returns an error
// instead of panicking if DADiskUnclaim is unavailable at run time.
func TryDADiskUnclaim(disk DADiskRef) error {
	if _dADiskUnclaimSymbol == 0 {
		return symbolCallError("DADiskUnclaim", "10.4", _dADiskUnclaimErr)
	}
	appleffi.Call1(_dADiskUnclaimSymbol, uintptr(disk))
	return nil
}

// DADiskUnclaim unclaims the specified disk object.
//
// It panics if DADiskUnclaim is unavailable at run time;
// use [TryDADiskUnclaim] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/DiskArbitration/DADiskUnclaim(_:)
func DADiskUnclaim(disk DADiskRef) {
	if callErr := TryDADiskUnclaim(disk); callErr != nil {
		panic(callErr)
	}
}

var _dADiskUnmount func(disk DADiskRef, options DADiskUnmountOptions, callback DADiskUnmountCallback, context unsafe.Pointer)
var _dADiskUnmountErr error

// TryDADiskUnmount is like [DADiskUnmount] but returns an error
// instead of panicking if DADiskUnmount is unavailable at run time.
func TryDADiskUnmount(disk DADiskRef, options DADiskUnmountOptions, callback DADiskUnmountCallback, context unsafe.Pointer) error {
	if _dADiskUnmount == nil {
		return symbolCallError("DADiskUnmount", "10.4", _dADiskUnmountErr)
	}
	_dADiskUnmount(disk, options, callback, context)
	return nil
}

// DADiskUnmount unmounts the volume at the specified disk object.
//
// It panics if DADiskUnmount is unavailable at run time;
// use [TryDADiskUnmount] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/DiskArbitration/DADiskUnmount(_:_:_:_:)
func DADiskUnmount(disk DADiskRef, options DADiskUnmountOptions, callback DADiskUnmountCallback, context unsafe.Pointer) {
	if callErr := TryDADiskUnmount(disk, options, callback, context); callErr != nil {
		panic(callErr)
	}
}

var _dADissenterCreateSymbol uintptr
var _dADissenterCreateErr error

// TryDADissenterCreate is like [DADissenterCreate] but returns an error
// instead of panicking if DADissenterCreate is unavailable at run time.
func TryDADissenterCreate(allocator corefoundation.CFAllocatorRef, status DAReturn, string_ corefoundation.CFStringRef) (DADissenterRef, error) {
	if _dADissenterCreateSymbol == 0 {
		return *new(DADissenterRef), symbolCallError("DADissenterCreate", "10.4", _dADissenterCreateErr)
	}
	_r1 := appleffi.Call3(_dADissenterCreateSymbol, uintptr(allocator), uintptr(status), uintptr(string_))
	return DADissenterRef(_r1), nil
}

// DADissenterCreate creates a new dissenter object.
//
// It panics if DADissenterCreate is unavailable at run time;
// use [TryDADissenterCreate] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/DiskArbitration/DADissenterCreate(_:_:_:)
func DADissenterCreate(allocator corefoundation.CFAllocatorRef, status DAReturn, string_ corefoundation.CFStringRef) DADissenterRef {
	result, callErr := TryDADissenterCreate(allocator, status, string_)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _dADissenterGetStatusSymbol uintptr
var _dADissenterGetStatusErr error

// TryDADissenterGetStatus is like [DADissenterGetStatus] but returns an error
// instead of panicking if DADissenterGetStatus is unavailable at run time.
func TryDADissenterGetStatus(dissenter DADissenterRef) (DAReturn, error) {
	if _dADissenterGetStatusSymbol == 0 {
		return *new(DAReturn), symbolCallError("DADissenterGetStatus", "10.4", _dADissenterGetStatusErr)
	}
	_r1 := appleffi.Call1(_dADissenterGetStatusSymbol, uintptr(dissenter))
	return DAReturn(_r1), nil
}

// DADissenterGetStatus obtains the return code.
//
// It panics if DADissenterGetStatus is unavailable at run time;
// use [TryDADissenterGetStatus] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/DiskArbitration/DADissenterGetStatus(_:)
func DADissenterGetStatus(dissenter DADissenterRef) DAReturn {
	result, callErr := TryDADissenterGetStatus(dissenter)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _dADissenterGetStatusStringSymbol uintptr
var _dADissenterGetStatusStringErr error

// TryDADissenterGetStatusString is like [DADissenterGetStatusString] but returns an error
// instead of panicking if DADissenterGetStatusString is unavailable at run time.
func TryDADissenterGetStatusString(dissenter DADissenterRef) (corefoundation.CFStringRef, error) {
	if _dADissenterGetStatusStringSymbol == 0 {
		return *new(corefoundation.CFStringRef), symbolCallError("DADissenterGetStatusString", "10.4", _dADissenterGetStatusStringErr)
	}
	_r1 := appleffi.Call1(_dADissenterGetStatusStringSymbol, uintptr(dissenter))
	return corefoundation.CFStringRef(_r1), nil
}

// DADissenterGetStatusString obtains the return code string.
//
// It panics if DADissenterGetStatusString is unavailable at run time;
// use [TryDADissenterGetStatusString] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/DiskArbitration/DADissenterGetStatusString(_:)
func DADissenterGetStatusString(dissenter DADissenterRef) corefoundation.CFStringRef {
	result, callErr := TryDADissenterGetStatusString(dissenter)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _dARegisterDiskAppearedCallback func(session DASessionRef, match corefoundation.CFDictionaryRef, callback DADiskAppearedCallback, context unsafe.Pointer)
var _dARegisterDiskAppearedCallbackErr error

// TryDARegisterDiskAppearedCallback is like [DARegisterDiskAppearedCallback] but returns an error
// instead of panicking if DARegisterDiskAppearedCallback is unavailable at run time.
func TryDARegisterDiskAppearedCallback(session DASessionRef, match corefoundation.CFDictionaryRef, callback DADiskAppearedCallback, context unsafe.Pointer) error {
	if _dARegisterDiskAppearedCallback == nil {
		return symbolCallError("DARegisterDiskAppearedCallback", "10.4", _dARegisterDiskAppearedCallbackErr)
	}
	_dARegisterDiskAppearedCallback(session, match, callback, context)
	return nil
}

// DARegisterDiskAppearedCallback registers a callback function to be called whenever a disk has appeared.
//
// It panics if DARegisterDiskAppearedCallback is unavailable at run time;
// use [TryDARegisterDiskAppearedCallback] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/DiskArbitration/DARegisterDiskAppearedCallback(_:_:_:_:)
func DARegisterDiskAppearedCallback(session DASessionRef, match corefoundation.CFDictionaryRef, callback DADiskAppearedCallback, context unsafe.Pointer) {
	if callErr := TryDARegisterDiskAppearedCallback(session, match, callback, context); callErr != nil {
		panic(callErr)
	}
}

var _dARegisterDiskDescriptionChangedCallback func(session DASessionRef, match corefoundation.CFDictionaryRef, watch corefoundation.CFArrayRef, callback DADiskDescriptionChangedCallback, context unsafe.Pointer)
var _dARegisterDiskDescriptionChangedCallbackErr error

// TryDARegisterDiskDescriptionChangedCallback is like [DARegisterDiskDescriptionChangedCallback] but returns an error
// instead of panicking if DARegisterDiskDescriptionChangedCallback is unavailable at run time.
func TryDARegisterDiskDescriptionChangedCallback(session DASessionRef, match corefoundation.CFDictionaryRef, watch corefoundation.CFArrayRef, callback DADiskDescriptionChangedCallback, context unsafe.Pointer) error {
	if _dARegisterDiskDescriptionChangedCallback == nil {
		return symbolCallError("DARegisterDiskDescriptionChangedCallback", "10.4", _dARegisterDiskDescriptionChangedCallbackErr)
	}
	_dARegisterDiskDescriptionChangedCallback(session, match, watch, callback, context)
	return nil
}

// DARegisterDiskDescriptionChangedCallback registers a callback function to be called whenever a disk description has changed.
//
// It panics if DARegisterDiskDescriptionChangedCallback is unavailable at run time;
// use [TryDARegisterDiskDescriptionChangedCallback] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/DiskArbitration/DARegisterDiskDescriptionChangedCallback(_:_:_:_:_:)
func DARegisterDiskDescriptionChangedCallback(session DASessionRef, match corefoundation.CFDictionaryRef, watch corefoundation.CFArrayRef, callback DADiskDescriptionChangedCallback, context unsafe.Pointer) {
	if callErr := TryDARegisterDiskDescriptionChangedCallback(session, match, watch, callback, context); callErr != nil {
		panic(callErr)
	}
}

var _dARegisterDiskDisappearedCallback func(session DASessionRef, match corefoundation.CFDictionaryRef, callback DADiskDisappearedCallback, context unsafe.Pointer)
var _dARegisterDiskDisappearedCallbackErr error

// TryDARegisterDiskDisappearedCallback is like [DARegisterDiskDisappearedCallback] but returns an error
// instead of panicking if DARegisterDiskDisappearedCallback is unavailable at run time.
func TryDARegisterDiskDisappearedCallback(session DASessionRef, match corefoundation.CFDictionaryRef, callback DADiskDisappearedCallback, context unsafe.Pointer) error {
	if _dARegisterDiskDisappearedCallback == nil {
		return symbolCallError("DARegisterDiskDisappearedCallback", "10.4", _dARegisterDiskDisappearedCallbackErr)
	}
	_dARegisterDiskDisappearedCallback(session, match, callback, context)
	return nil
}

// DARegisterDiskDisappearedCallback registers a callback function to be called whenever a disk has disappeared.
//
// It panics if DARegisterDiskDisappearedCallback is unavailable at run time;
// use [TryDARegisterDiskDisappearedCallback] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/DiskArbitration/DARegisterDiskDisappearedCallback(_:_:_:_:)
func DARegisterDiskDisappearedCallback(session DASessionRef, match corefoundation.CFDictionaryRef, callback DADiskDisappearedCallback, context unsafe.Pointer) {
	if callErr := TryDARegisterDiskDisappearedCallback(session, match, callback, context); callErr != nil {
		panic(callErr)
	}
}

var _dARegisterDiskEjectApprovalCallback func(session DASessionRef, match corefoundation.CFDictionaryRef, callback DADiskEjectApprovalCallback, context unsafe.Pointer)
var _dARegisterDiskEjectApprovalCallbackErr error

// TryDARegisterDiskEjectApprovalCallback is like [DARegisterDiskEjectApprovalCallback] but returns an error
// instead of panicking if DARegisterDiskEjectApprovalCallback is unavailable at run time.
func TryDARegisterDiskEjectApprovalCallback(session DASessionRef, match corefoundation.CFDictionaryRef, callback DADiskEjectApprovalCallback, context unsafe.Pointer) error {
	if _dARegisterDiskEjectApprovalCallback == nil {
		return symbolCallError("DARegisterDiskEjectApprovalCallback", "10.4", _dARegisterDiskEjectApprovalCallbackErr)
	}
	_dARegisterDiskEjectApprovalCallback(session, match, callback, context)
	return nil
}

// DARegisterDiskEjectApprovalCallback registers a callback function to be called whenever a volume is to be ejected.
//
// It panics if DARegisterDiskEjectApprovalCallback is unavailable at run time;
// use [TryDARegisterDiskEjectApprovalCallback] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/DiskArbitration/DARegisterDiskEjectApprovalCallback(_:_:_:_:)
func DARegisterDiskEjectApprovalCallback(session DASessionRef, match corefoundation.CFDictionaryRef, callback DADiskEjectApprovalCallback, context unsafe.Pointer) {
	if callErr := TryDARegisterDiskEjectApprovalCallback(session, match, callback, context); callErr != nil {
		panic(callErr)
	}
}

var _dARegisterDiskMountApprovalCallback func(session DASessionRef, match corefoundation.CFDictionaryRef, callback DADiskMountApprovalCallback, context unsafe.Pointer)
var _dARegisterDiskMountApprovalCallbackErr error

// TryDARegisterDiskMountApprovalCallback is like [DARegisterDiskMountApprovalCallback] but returns an error
// instead of panicking if DARegisterDiskMountApprovalCallback is unavailable at run time.
func TryDARegisterDiskMountApprovalCallback(session DASessionRef, match corefoundation.CFDictionaryRef, callback DADiskMountApprovalCallback, context unsafe.Pointer) error {
	if _dARegisterDiskMountApprovalCallback == nil {
		return symbolCallError("DARegisterDiskMountApprovalCallback", "10.4", _dARegisterDiskMountApprovalCallbackErr)
	}
	_dARegisterDiskMountApprovalCallback(session, match, callback, context)
	return nil
}

// DARegisterDiskMountApprovalCallback registers a callback function to be called whenever a volume is to be mounted.
//
// It panics if DARegisterDiskMountApprovalCallback is unavailable at run time;
// use [TryDARegisterDiskMountApprovalCallback] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/DiskArbitration/DARegisterDiskMountApprovalCallback(_:_:_:_:)
func DARegisterDiskMountApprovalCallback(session DASessionRef, match corefoundation.CFDictionaryRef, callback DADiskMountApprovalCallback, context unsafe.Pointer) {
	if callErr := TryDARegisterDiskMountApprovalCallback(session, match, callback, context); callErr != nil {
		panic(callErr)
	}
}

var _dARegisterDiskPeekCallback func(session DASessionRef, match corefoundation.CFDictionaryRef, order int, callback DADiskPeekCallback, context unsafe.Pointer)
var _dARegisterDiskPeekCallbackErr error

// TryDARegisterDiskPeekCallback is like [DARegisterDiskPeekCallback] but returns an error
// instead of panicking if DARegisterDiskPeekCallback is unavailable at run time.
func TryDARegisterDiskPeekCallback(session DASessionRef, match corefoundation.CFDictionaryRef, order int, callback DADiskPeekCallback, context unsafe.Pointer) error {
	if _dARegisterDiskPeekCallback == nil {
		return symbolCallError("DARegisterDiskPeekCallback", "10.4", _dARegisterDiskPeekCallbackErr)
	}
	_dARegisterDiskPeekCallback(session, match, order, callback, context)
	return nil
}

// DARegisterDiskPeekCallback registers a callback function to be called whenever a disk has been probed.
//
// It panics if DARegisterDiskPeekCallback is unavailable at run time;
// use [TryDARegisterDiskPeekCallback] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/DiskArbitration/DARegisterDiskPeekCallback(_:_:_:_:_:)
func DARegisterDiskPeekCallback(session DASessionRef, match corefoundation.CFDictionaryRef, order int, callback DADiskPeekCallback, context unsafe.Pointer) {
	if callErr := TryDARegisterDiskPeekCallback(session, match, order, callback, context); callErr != nil {
		panic(callErr)
	}
}

var _dARegisterDiskUnmountApprovalCallback func(session DASessionRef, match corefoundation.CFDictionaryRef, callback DADiskUnmountApprovalCallback, context unsafe.Pointer)
var _dARegisterDiskUnmountApprovalCallbackErr error

// TryDARegisterDiskUnmountApprovalCallback is like [DARegisterDiskUnmountApprovalCallback] but returns an error
// instead of panicking if DARegisterDiskUnmountApprovalCallback is unavailable at run time.
func TryDARegisterDiskUnmountApprovalCallback(session DASessionRef, match corefoundation.CFDictionaryRef, callback DADiskUnmountApprovalCallback, context unsafe.Pointer) error {
	if _dARegisterDiskUnmountApprovalCallback == nil {
		return symbolCallError("DARegisterDiskUnmountApprovalCallback", "10.4", _dARegisterDiskUnmountApprovalCallbackErr)
	}
	_dARegisterDiskUnmountApprovalCallback(session, match, callback, context)
	return nil
}

// DARegisterDiskUnmountApprovalCallback registers a callback function to be called whenever a volume is to be unmounted.
//
// It panics if DARegisterDiskUnmountApprovalCallback is unavailable at run time;
// use [TryDARegisterDiskUnmountApprovalCallback] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/DiskArbitration/DARegisterDiskUnmountApprovalCallback(_:_:_:_:)
func DARegisterDiskUnmountApprovalCallback(session DASessionRef, match corefoundation.CFDictionaryRef, callback DADiskUnmountApprovalCallback, context unsafe.Pointer) {
	if callErr := TryDARegisterDiskUnmountApprovalCallback(session, match, callback, context); callErr != nil {
		panic(callErr)
	}
}

var _dASessionCreateSymbol uintptr
var _dASessionCreateErr error

// TryDASessionCreate is like [DASessionCreate] but returns an error
// instead of panicking if DASessionCreate is unavailable at run time.
func TryDASessionCreate(allocator corefoundation.CFAllocatorRef) (DASessionRef, error) {
	if _dASessionCreateSymbol == 0 {
		return *new(DASessionRef), symbolCallError("DASessionCreate", "10.4", _dASessionCreateErr)
	}
	_r1 := appleffi.Call1(_dASessionCreateSymbol, uintptr(allocator))
	return DASessionRef(_r1), nil
}

// DASessionCreate creates a new session.
//
// It panics if DASessionCreate is unavailable at run time;
// use [TryDASessionCreate] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/DiskArbitration/DASessionCreate(_:)
func DASessionCreate(allocator corefoundation.CFAllocatorRef) DASessionRef {
	result, callErr := TryDASessionCreate(allocator)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _dASessionGetTypeIDSymbol uintptr
var _dASessionGetTypeIDErr error

// TryDASessionGetTypeID is like [DASessionGetTypeID] but returns an error
// instead of panicking if DASessionGetTypeID is unavailable at run time.
func TryDASessionGetTypeID() (uint, error) {
	if _dASessionGetTypeIDSymbol == 0 {
		return 0, symbolCallError("DASessionGetTypeID", "10.4", _dASessionGetTypeIDErr)
	}
	_r1 := appleffi.Call0(_dASessionGetTypeIDSymbol)
	return uint(_r1), nil
}

// DASessionGetTypeID returns the type identifier of all DASession instances.
//
// It panics if DASessionGetTypeID is unavailable at run time;
// use [TryDASessionGetTypeID] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/DiskArbitration/DASessionGetTypeID()
func DASessionGetTypeID() uint {
	result, callErr := TryDASessionGetTypeID()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _dASessionScheduleWithRunLoopSymbol uintptr
var _dASessionScheduleWithRunLoopErr error

// TryDASessionScheduleWithRunLoop is like [DASessionScheduleWithRunLoop] but returns an error
// instead of panicking if DASessionScheduleWithRunLoop is unavailable at run time.
func TryDASessionScheduleWithRunLoop(session DASessionRef, runLoop corefoundation.CFRunLoopRef, runLoopMode corefoundation.CFStringRef) error {
	if _dASessionScheduleWithRunLoopSymbol == 0 {
		return symbolCallError("DASessionScheduleWithRunLoop", "10.4", _dASessionScheduleWithRunLoopErr)
	}
	appleffi.Call3(_dASessionScheduleWithRunLoopSymbol, uintptr(session), uintptr(runLoop), uintptr(runLoopMode))
	return nil
}

// DASessionScheduleWithRunLoop schedules the session on a run loop.
//
// It panics if DASessionScheduleWithRunLoop is unavailable at run time;
// use [TryDASessionScheduleWithRunLoop] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/DiskArbitration/DASessionScheduleWithRunLoop(_:_:_:)
func DASessionScheduleWithRunLoop(session DASessionRef, runLoop corefoundation.CFRunLoopRef, runLoopMode corefoundation.CFStringRef) {
	if callErr := TryDASessionScheduleWithRunLoop(session, runLoop, runLoopMode); callErr != nil {
		panic(callErr)
	}
}

var _dASessionSetDispatchQueue func(session DASessionRef, queue uintptr)
var _dASessionSetDispatchQueueErr error

// TryDASessionSetDispatchQueue is like [DASessionSetDispatchQueue] but returns an error
// instead of panicking if DASessionSetDispatchQueue is unavailable at run time.
func TryDASessionSetDispatchQueue(session DASessionRef, queue dispatch.Queue) error {
	if _dASessionSetDispatchQueue == nil {
		return symbolCallError("DASessionSetDispatchQueue", "10.7", _dASessionSetDispatchQueueErr)
	}
	_dASessionSetDispatchQueue(session, uintptr(queue.Handle()))
	return nil
}

// DASessionSetDispatchQueue schedules the session on a dispatch queue.
//
// It panics if DASessionSetDispatchQueue is unavailable at run time;
// use [TryDASessionSetDispatchQueue] to get an error instead.
//
// Introduced in macOS 10.7.
//
// See: https://developer.apple.com/documentation/DiskArbitration/DASessionSetDispatchQueue(_:_:)
func DASessionSetDispatchQueue(session DASessionRef, queue dispatch.Queue) {
	if callErr := TryDASessionSetDispatchQueue(session, queue); callErr != nil {
		panic(callErr)
	}
}

var _dASessionUnscheduleFromRunLoopSymbol uintptr
var _dASessionUnscheduleFromRunLoopErr error

// TryDASessionUnscheduleFromRunLoop is like [DASessionUnscheduleFromRunLoop] but returns an error
// instead of panicking if DASessionUnscheduleFromRunLoop is unavailable at run time.
func TryDASessionUnscheduleFromRunLoop(session DASessionRef, runLoop corefoundation.CFRunLoopRef, runLoopMode corefoundation.CFStringRef) error {
	if _dASessionUnscheduleFromRunLoopSymbol == 0 {
		return symbolCallError("DASessionUnscheduleFromRunLoop", "10.4", _dASessionUnscheduleFromRunLoopErr)
	}
	appleffi.Call3(_dASessionUnscheduleFromRunLoopSymbol, uintptr(session), uintptr(runLoop), uintptr(runLoopMode))
	return nil
}

// DASessionUnscheduleFromRunLoop unschedules the session from a run loop.
//
// It panics if DASessionUnscheduleFromRunLoop is unavailable at run time;
// use [TryDASessionUnscheduleFromRunLoop] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/DiskArbitration/DASessionUnscheduleFromRunLoop(_:_:_:)
func DASessionUnscheduleFromRunLoop(session DASessionRef, runLoop corefoundation.CFRunLoopRef, runLoopMode corefoundation.CFStringRef) {
	if callErr := TryDASessionUnscheduleFromRunLoop(session, runLoop, runLoopMode); callErr != nil {
		panic(callErr)
	}
}

var _dAUnregisterApprovalCallbackSymbol uintptr
var _dAUnregisterApprovalCallbackErr error

// TryDAUnregisterApprovalCallback is like [DAUnregisterApprovalCallback] but returns an error
// instead of panicking if DAUnregisterApprovalCallback is unavailable at run time.
func TryDAUnregisterApprovalCallback(session DASessionRef, callback unsafe.Pointer, context unsafe.Pointer) error {
	if _dAUnregisterApprovalCallbackSymbol == 0 {
		return symbolCallError("DAUnregisterApprovalCallback", "10.4", _dAUnregisterApprovalCallbackErr)
	}
	appleffi.Call3(_dAUnregisterApprovalCallbackSymbol, uintptr(session), uintptr(callback), uintptr(context))
	return nil
}

// DAUnregisterApprovalCallback unregisters a registered callback function.
//
// It panics if DAUnregisterApprovalCallback is unavailable at run time;
// use [TryDAUnregisterApprovalCallback] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/DiskArbitration/DAUnregisterApprovalCallback
func DAUnregisterApprovalCallback(session DASessionRef, callback unsafe.Pointer, context unsafe.Pointer) {
	if callErr := TryDAUnregisterApprovalCallback(session, callback, context); callErr != nil {
		panic(callErr)
	}
}

var _dAUnregisterCallbackSymbol uintptr
var _dAUnregisterCallbackErr error

// TryDAUnregisterCallback is like [DAUnregisterCallback] but returns an error
// instead of panicking if DAUnregisterCallback is unavailable at run time.
func TryDAUnregisterCallback(session DASessionRef, callback unsafe.Pointer, context unsafe.Pointer) error {
	if _dAUnregisterCallbackSymbol == 0 {
		return symbolCallError("DAUnregisterCallback", "10.4", _dAUnregisterCallbackErr)
	}
	appleffi.Call3(_dAUnregisterCallbackSymbol, uintptr(session), uintptr(callback), uintptr(context))
	return nil
}

// DAUnregisterCallback unregisters a registered callback function.
//
// It panics if DAUnregisterCallback is unavailable at run time;
// use [TryDAUnregisterCallback] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/DiskArbitration/DAUnregisterCallback(_:_:_:)
func DAUnregisterCallback(session DASessionRef, callback unsafe.Pointer, context unsafe.Pointer) {
	if callErr := TryDAUnregisterCallback(session, callback, context); callErr != nil {
		panic(callErr)
	}
}

func init() {
	if frameworkHandle == 0 {
		return
	}
	registerSymbol(&_dAApprovalSessionCreateSymbol, &_dAApprovalSessionCreateErr, frameworkHandle, "DAApprovalSessionCreate", "10.4")
	registerSymbol(&_dAApprovalSessionGetTypeIDSymbol, &_dAApprovalSessionGetTypeIDErr, frameworkHandle, "DAApprovalSessionGetTypeID", "10.4")
	registerSymbol(&_dAApprovalSessionScheduleWithRunLoopSymbol, &_dAApprovalSessionScheduleWithRunLoopErr, frameworkHandle, "DAApprovalSessionScheduleWithRunLoop", "10.4")
	registerSymbol(&_dAApprovalSessionUnscheduleFromRunLoopSymbol, &_dAApprovalSessionUnscheduleFromRunLoopErr, frameworkHandle, "DAApprovalSessionUnscheduleFromRunLoop", "10.4")
	registerFunc(&_dADiskClaim, &_dADiskClaimErr, frameworkHandle, "DADiskClaim", "10.4")
	registerSymbol(&_dADiskCopyDescriptionSymbol, &_dADiskCopyDescriptionErr, frameworkHandle, "DADiskCopyDescription", "10.4")
	registerSymbol(&_dADiskCopyIOMediaSymbol, &_dADiskCopyIOMediaErr, frameworkHandle, "DADiskCopyIOMedia", "10.4")
	registerSymbol(&_dADiskCopyWholeDiskSymbol, &_dADiskCopyWholeDiskErr, frameworkHandle, "DADiskCopyWholeDisk", "10.4")
	registerFunc(&_dADiskCreateFromBSDName, &_dADiskCreateFromBSDNameErr, frameworkHandle, "DADiskCreateFromBSDName", "10.4")
	registerSymbol(&_dADiskCreateFromIOMediaSymbol, &_dADiskCreateFromIOMediaErr, frameworkHandle, "DADiskCreateFromIOMedia", "10.4")
	registerSymbol(&_dADiskCreateFromVolumePathSymbol, &_dADiskCreateFromVolumePathErr, frameworkHandle, "DADiskCreateFromVolumePath", "10.7")
	registerFunc(&_dADiskEject, &_dADiskEjectErr, frameworkHandle, "DADiskEject", "10.4")
	registerSymbol(&_dADiskGetBSDNameSymbol, &_dADiskGetBSDNameErr, frameworkHandle, "DADiskGetBSDName", "10.4")
	registerSymbol(&_dADiskGetOptionsSymbol, &_dADiskGetOptionsErr, frameworkHandle, "DADiskGetOptions", "10.4")
	registerSymbol(&_dADiskGetTypeIDSymbol, &_dADiskGetTypeIDErr, frameworkHandle, "DADiskGetTypeID", "10.4")
	registerSymbol(&_dADiskIsClaimedSymbol, &_dADiskIsClaimedErr, frameworkHandle, "DADiskIsClaimed", "10.4")
	registerFunc(&_dADiskMount, &_dADiskMountErr, frameworkHandle, "DADiskMount", "10.4")
	registerFunc(&_dADiskMountWithArguments, &_dADiskMountWithArgumentsErr, frameworkHandle, "DADiskMountWithArguments", "10.4")
	registerFunc(&_dADiskRename, &_dADiskRenameErr, frameworkHandle, "DADiskRename", "10.4")
	registerSymbol(&_dADiskSetOptionsSymbol, &_dADiskSetOptionsErr, frameworkHandle, "DADiskSetOptions", "10.4")
	registerSymbol(&_dADiskUnclaimSymbol, &_dADiskUnclaimErr, frameworkHandle, "DADiskUnclaim", "10.4")
	registerFunc(&_dADiskUnmount, &_dADiskUnmountErr, frameworkHandle, "DADiskUnmount", "10.4")
	registerSymbol(&_dADissenterCreateSymbol, &_dADissenterCreateErr, frameworkHandle, "DADissenterCreate", "10.4")
	registerSymbol(&_dADissenterGetStatusSymbol, &_dADissenterGetStatusErr, frameworkHandle, "DADissenterGetStatus", "10.4")
	registerSymbol(&_dADissenterGetStatusStringSymbol, &_dADissenterGetStatusStringErr, frameworkHandle, "DADissenterGetStatusString", "10.4")
	registerFunc(&_dARegisterDiskAppearedCallback, &_dARegisterDiskAppearedCallbackErr, frameworkHandle, "DARegisterDiskAppearedCallback", "10.4")
	registerFunc(&_dARegisterDiskDescriptionChangedCallback, &_dARegisterDiskDescriptionChangedCallbackErr, frameworkHandle, "DARegisterDiskDescriptionChangedCallback", "10.4")
	registerFunc(&_dARegisterDiskDisappearedCallback, &_dARegisterDiskDisappearedCallbackErr, frameworkHandle, "DARegisterDiskDisappearedCallback", "10.4")
	registerFunc(&_dARegisterDiskEjectApprovalCallback, &_dARegisterDiskEjectApprovalCallbackErr, frameworkHandle, "DARegisterDiskEjectApprovalCallback", "10.4")
	registerFunc(&_dARegisterDiskMountApprovalCallback, &_dARegisterDiskMountApprovalCallbackErr, frameworkHandle, "DARegisterDiskMountApprovalCallback", "10.4")
	registerFunc(&_dARegisterDiskPeekCallback, &_dARegisterDiskPeekCallbackErr, frameworkHandle, "DARegisterDiskPeekCallback", "10.4")
	registerFunc(&_dARegisterDiskUnmountApprovalCallback, &_dARegisterDiskUnmountApprovalCallbackErr, frameworkHandle, "DARegisterDiskUnmountApprovalCallback", "10.4")
	registerSymbol(&_dASessionCreateSymbol, &_dASessionCreateErr, frameworkHandle, "DASessionCreate", "10.4")
	registerSymbol(&_dASessionGetTypeIDSymbol, &_dASessionGetTypeIDErr, frameworkHandle, "DASessionGetTypeID", "10.4")
	registerSymbol(&_dASessionScheduleWithRunLoopSymbol, &_dASessionScheduleWithRunLoopErr, frameworkHandle, "DASessionScheduleWithRunLoop", "10.4")
	registerFunc(&_dASessionSetDispatchQueue, &_dASessionSetDispatchQueueErr, frameworkHandle, "DASessionSetDispatchQueue", "10.7")
	registerSymbol(&_dASessionUnscheduleFromRunLoopSymbol, &_dASessionUnscheduleFromRunLoopErr, frameworkHandle, "DASessionUnscheduleFromRunLoop", "10.4")
	registerSymbol(&_dAUnregisterApprovalCallbackSymbol, &_dAUnregisterApprovalCallbackErr, frameworkHandle, "DAUnregisterApprovalCallback", "10.4")
	registerSymbol(&_dAUnregisterCallbackSymbol, &_dAUnregisterCallbackErr, frameworkHandle, "DAUnregisterCallback", "10.4")
}
