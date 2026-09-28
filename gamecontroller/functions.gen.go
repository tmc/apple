// Code generated from Apple documentation for GameController. DO NOT EDIT.

package gamecontroller

import (
	"fmt"

	"github.com/ebitengine/purego"
	"github.com/tmc/apple/foundation"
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
		return fmt.Sprintf("GameController: symbol %s unavailable on this system (introduced in macOS %s)", e.symbol, e.introduced)
	}
	return fmt.Sprintf("GameController: symbol %s unavailable on this system", e.symbol)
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
		return fmt.Errorf("GameController: symbol %s unavailable because the framework could not be loaded", name)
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
			*errDst = fmt.Errorf("GameController: register symbol %s: %v", name, r)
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

// SymbolAddress returns the address of name in GameController, whether or not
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
		return 0, fmt.Errorf("GameController: symbol %s unavailable because the framework could not be loaded", name)
	}
	sym, err := purego.Dlsym(frameworkHandle, name)
	if err != nil || sym == 0 {
		return 0, missingSymbolError(name, "", err)
	}
	return sym, nil
}

// BindFunc binds the GameController symbol name into fptr, which must be a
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
			err = fmt.Errorf("GameController: bind symbol %s: %v", name, r)
		}
	}()
	purego.RegisterFunc(fptr, sym)
	return nil
}

var _gCExtendedGamepadSnapShotDataV100FromNSData func(snapshotData *GCExtendedGamepadSnapShotDataV100, data *foundation.NSData) bool
var _gCExtendedGamepadSnapShotDataV100FromNSDataErr error

// TryGCExtendedGamepadSnapShotDataV100FromNSData is like [GCExtendedGamepadSnapShotDataV100FromNSData] but returns an error
// instead of panicking if GCExtendedGamepadSnapShotDataV100FromNSData is unavailable at run time.
func TryGCExtendedGamepadSnapShotDataV100FromNSData(snapshotData *GCExtendedGamepadSnapShotDataV100, data *foundation.NSData) (bool, error) {
	if _gCExtendedGamepadSnapShotDataV100FromNSData == nil {
		return false, symbolCallError("GCExtendedGamepadSnapShotDataV100FromNSData", "10.9", _gCExtendedGamepadSnapShotDataV100FromNSDataErr)
	}
	return _gCExtendedGamepadSnapShotDataV100FromNSData(snapshotData, data), nil
}

// GCExtendedGamepadSnapShotDataV100FromNSData copies the recorded data from an extended gamepad snapshot into a readable structure.
//
// It panics if GCExtendedGamepadSnapShotDataV100FromNSData is unavailable at run time;
// use [TryGCExtendedGamepadSnapShotDataV100FromNSData] to get an error instead.
//
// Deprecated: Deprecated since macOS 10.15. Use the [GCExtendedGamepad](<https://developer.apple.com/documentation/GameController/GCExtendedGamepad>) class instead.
//
// See: https://developer.apple.com/documentation/GameController/GCExtendedGamepadSnapShotDataV100FromNSData(_:_:)
func GCExtendedGamepadSnapShotDataV100FromNSData(snapshotData *GCExtendedGamepadSnapShotDataV100, data *foundation.NSData) bool {
	result, callErr := TryGCExtendedGamepadSnapShotDataV100FromNSData(snapshotData, data)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _gCExtendedGamepadSnapshotDataFromNSData func(snapshotData *GCExtendedGamepadSnapshotData, data *foundation.NSData) bool
var _gCExtendedGamepadSnapshotDataFromNSDataErr error

// TryGCExtendedGamepadSnapshotDataFromNSData is like [GCExtendedGamepadSnapshotDataFromNSData] but returns an error
// instead of panicking if GCExtendedGamepadSnapshotDataFromNSData is unavailable at run time.
func TryGCExtendedGamepadSnapshotDataFromNSData(snapshotData *GCExtendedGamepadSnapshotData, data *foundation.NSData) (bool, error) {
	if _gCExtendedGamepadSnapshotDataFromNSData == nil {
		return false, symbolCallError("GCExtendedGamepadSnapshotDataFromNSData", "10.15", _gCExtendedGamepadSnapshotDataFromNSDataErr)
	}
	return _gCExtendedGamepadSnapshotDataFromNSData(snapshotData, data), nil
}

// GCExtendedGamepadSnapshotDataFromNSData.
//
// It panics if GCExtendedGamepadSnapshotDataFromNSData is unavailable at run time;
// use [TryGCExtendedGamepadSnapshotDataFromNSData] to get an error instead.
//
// Deprecated: Deprecated since macOS 10.15. Use the [withExtendedGamepad()](<https://developer.apple.com/documentation/GameController/GCController/withExtendedGamepad()>) method instead.
//
// See: https://developer.apple.com/documentation/GameController/GCExtendedGamepadSnapshotDataFromNSData(_:_:)
func GCExtendedGamepadSnapshotDataFromNSData(snapshotData *GCExtendedGamepadSnapshotData, data *foundation.NSData) bool {
	result, callErr := TryGCExtendedGamepadSnapshotDataFromNSData(snapshotData, data)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _gCGamepadSnapShotDataV100FromNSData func(snapshotData *GCGamepadSnapShotDataV100, data *foundation.NSData) bool
var _gCGamepadSnapShotDataV100FromNSDataErr error

// TryGCGamepadSnapShotDataV100FromNSData is like [GCGamepadSnapShotDataV100FromNSData] but returns an error
// instead of panicking if GCGamepadSnapShotDataV100FromNSData is unavailable at run time.
func TryGCGamepadSnapShotDataV100FromNSData(snapshotData *GCGamepadSnapShotDataV100, data *foundation.NSData) (bool, error) {
	if _gCGamepadSnapShotDataV100FromNSData == nil {
		return false, symbolCallError("GCGamepadSnapShotDataV100FromNSData", "10.9", _gCGamepadSnapShotDataV100FromNSDataErr)
	}
	return _gCGamepadSnapShotDataV100FromNSData(snapshotData, data), nil
}

// GCGamepadSnapShotDataV100FromNSData copies the recorded data from a gamepad snapshot into a readable structure.
//
// It panics if GCGamepadSnapShotDataV100FromNSData is unavailable at run time;
// use [TryGCGamepadSnapShotDataV100FromNSData] to get an error instead.
//
// Deprecated: Deprecated since macOS 10.15. Use GCExtendedGamepad instead
//
// See: https://developer.apple.com/documentation/GameController/GCGamepadSnapShotDataV100FromNSData(_:_:)
func GCGamepadSnapShotDataV100FromNSData(snapshotData *GCGamepadSnapShotDataV100, data *foundation.NSData) bool {
	result, callErr := TryGCGamepadSnapShotDataV100FromNSData(snapshotData, data)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _gCInputArcadeButtonName func(row int, column int) GCInputButtonName
var _gCInputArcadeButtonNameErr error

// TryGCInputArcadeButtonName is like [GCInputArcadeButtonName] but returns an error
// instead of panicking if GCInputArcadeButtonName is unavailable at run time.
func TryGCInputArcadeButtonName(row int, column int) (GCInputButtonName, error) {
	if _gCInputArcadeButtonName == nil {
		return *new(GCInputButtonName), symbolCallError("GCInputArcadeButtonName", "13.0", _gCInputArcadeButtonNameErr)
	}
	return _gCInputArcadeButtonName(row, column), nil
}

// GCInputArcadeButtonName returns the name of the arcade stick button at the specified location.
//
// It panics if GCInputArcadeButtonName is unavailable at run time;
// use [TryGCInputArcadeButtonName] to get an error instead.
//
// See: https://developer.apple.com/documentation/GameController/GCInputArcadeButtonName
func GCInputArcadeButtonName(row int, column int) GCInputButtonName {
	result, callErr := TryGCInputArcadeButtonName(row, column)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _gCInputBackLeftButton func(position int) GCInputButtonName
var _gCInputBackLeftButtonErr error

// TryGCInputBackLeftButton is like [GCInputBackLeftButton] but returns an error
// instead of panicking if GCInputBackLeftButton is unavailable at run time.
func TryGCInputBackLeftButton(position int) (GCInputButtonName, error) {
	if _gCInputBackLeftButton == nil {
		return *new(GCInputButtonName), symbolCallError("GCInputBackLeftButton", "14.4", _gCInputBackLeftButtonErr)
	}
	return _gCInputBackLeftButton(position), nil
}

// GCInputBackLeftButton returns the name of the back left button at the specified location.
//
// It panics if GCInputBackLeftButton is unavailable at run time;
// use [TryGCInputBackLeftButton] to get an error instead.
//
// See: https://developer.apple.com/documentation/GameController/GCInputBackLeftButton
func GCInputBackLeftButton(position int) GCInputButtonName {
	result, callErr := TryGCInputBackLeftButton(position)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _gCInputBackRightButton func(position int) GCInputButtonName
var _gCInputBackRightButtonErr error

// TryGCInputBackRightButton is like [GCInputBackRightButton] but returns an error
// instead of panicking if GCInputBackRightButton is unavailable at run time.
func TryGCInputBackRightButton(position int) (GCInputButtonName, error) {
	if _gCInputBackRightButton == nil {
		return *new(GCInputButtonName), symbolCallError("GCInputBackRightButton", "14.4", _gCInputBackRightButtonErr)
	}
	return _gCInputBackRightButton(position), nil
}

// GCInputBackRightButton returns the name of the back right button at the specified location.
//
// It panics if GCInputBackRightButton is unavailable at run time;
// use [TryGCInputBackRightButton] to get an error instead.
//
// See: https://developer.apple.com/documentation/GameController/GCInputBackRightButton
func GCInputBackRightButton(position int) GCInputButtonName {
	result, callErr := TryGCInputBackRightButton(position)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _gCMicroGamepadSnapShotDataV100FromNSData func(snapshotData *GCMicroGamepadSnapShotDataV100, data *foundation.NSData) bool
var _gCMicroGamepadSnapShotDataV100FromNSDataErr error

// TryGCMicroGamepadSnapShotDataV100FromNSData is like [GCMicroGamepadSnapShotDataV100FromNSData] but returns an error
// instead of panicking if GCMicroGamepadSnapShotDataV100FromNSData is unavailable at run time.
func TryGCMicroGamepadSnapShotDataV100FromNSData(snapshotData *GCMicroGamepadSnapShotDataV100, data *foundation.NSData) (bool, error) {
	if _gCMicroGamepadSnapShotDataV100FromNSData == nil {
		return false, symbolCallError("GCMicroGamepadSnapShotDataV100FromNSData", "10.11", _gCMicroGamepadSnapShotDataV100FromNSDataErr)
	}
	return _gCMicroGamepadSnapShotDataV100FromNSData(snapshotData, data), nil
}

// GCMicroGamepadSnapShotDataV100FromNSData copies the recorded data from a micro gamepad snapshot into a readable structure.
//
// It panics if GCMicroGamepadSnapShotDataV100FromNSData is unavailable at run time;
// use [TryGCMicroGamepadSnapShotDataV100FromNSData] to get an error instead.
//
// Deprecated: Deprecated since macOS 10.15. Use the [withMicroGamepad()](<https://developer.apple.com/documentation/GameController/GCController/withMicroGamepad()>) method instead.
//
// See: https://developer.apple.com/documentation/GameController/GCMicroGamepadSnapShotDataV100FromNSData(_:_:)
func GCMicroGamepadSnapShotDataV100FromNSData(snapshotData *GCMicroGamepadSnapShotDataV100, data *foundation.NSData) bool {
	result, callErr := TryGCMicroGamepadSnapShotDataV100FromNSData(snapshotData, data)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _gCMicroGamepadSnapshotDataFromNSData func(snapshotData *GCMicroGamepadSnapshotData, data *foundation.NSData) bool
var _gCMicroGamepadSnapshotDataFromNSDataErr error

// TryGCMicroGamepadSnapshotDataFromNSData is like [GCMicroGamepadSnapshotDataFromNSData] but returns an error
// instead of panicking if GCMicroGamepadSnapshotDataFromNSData is unavailable at run time.
func TryGCMicroGamepadSnapshotDataFromNSData(snapshotData *GCMicroGamepadSnapshotData, data *foundation.NSData) (bool, error) {
	if _gCMicroGamepadSnapshotDataFromNSData == nil {
		return false, symbolCallError("GCMicroGamepadSnapshotDataFromNSData", "10.15", _gCMicroGamepadSnapshotDataFromNSDataErr)
	}
	return _gCMicroGamepadSnapshotDataFromNSData(snapshotData, data), nil
}

// GCMicroGamepadSnapshotDataFromNSData.
//
// It panics if GCMicroGamepadSnapshotDataFromNSData is unavailable at run time;
// use [TryGCMicroGamepadSnapshotDataFromNSData] to get an error instead.
//
// Deprecated: Deprecated since macOS 10.15. Use the [withMicroGamepad()](<https://developer.apple.com/documentation/GameController/GCController/withMicroGamepad()>) method instead.
//
// See: https://developer.apple.com/documentation/GameController/GCMicroGamepadSnapshotDataFromNSData(_:_:)
func GCMicroGamepadSnapshotDataFromNSData(snapshotData *GCMicroGamepadSnapshotData, data *foundation.NSData) bool {
	result, callErr := TryGCMicroGamepadSnapshotDataFromNSData(snapshotData, data)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nSDataFromGCExtendedGamepadSnapShotDataV100 func(snapshotData *GCExtendedGamepadSnapShotDataV100) *foundation.NSData
var _nSDataFromGCExtendedGamepadSnapShotDataV100Err error

// TryNSDataFromGCExtendedGamepadSnapShotDataV100 is like [NSDataFromGCExtendedGamepadSnapShotDataV100] but returns an error
// instead of panicking if NSDataFromGCExtendedGamepadSnapShotDataV100 is unavailable at run time.
func TryNSDataFromGCExtendedGamepadSnapShotDataV100(snapshotData *GCExtendedGamepadSnapShotDataV100) (*foundation.NSData, error) {
	if _nSDataFromGCExtendedGamepadSnapShotDataV100 == nil {
		return nil, symbolCallError("NSDataFromGCExtendedGamepadSnapShotDataV100", "10.9", _nSDataFromGCExtendedGamepadSnapShotDataV100Err)
	}
	return _nSDataFromGCExtendedGamepadSnapShotDataV100(snapshotData), nil
}

// NSDataFromGCExtendedGamepadSnapShotDataV100 encapsulates the controller data from an extended gamepad structure into a data object.
//
// It panics if NSDataFromGCExtendedGamepadSnapShotDataV100 is unavailable at run time;
// use [TryNSDataFromGCExtendedGamepadSnapShotDataV100] to get an error instead.
//
// Deprecated: Deprecated since macOS 10.15. Use the [withExtendedGamepad()](<https://developer.apple.com/documentation/GameController/GCController/withExtendedGamepad()>) method instead.
//
// See: https://developer.apple.com/documentation/GameController/NSDataFromGCExtendedGamepadSnapShotDataV100(_:)
func NSDataFromGCExtendedGamepadSnapShotDataV100(snapshotData *GCExtendedGamepadSnapShotDataV100) *foundation.NSData {
	result, callErr := TryNSDataFromGCExtendedGamepadSnapShotDataV100(snapshotData)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nSDataFromGCExtendedGamepadSnapshotData func(snapshotData *GCExtendedGamepadSnapshotData) *foundation.NSData
var _nSDataFromGCExtendedGamepadSnapshotDataErr error

// TryNSDataFromGCExtendedGamepadSnapshotData is like [NSDataFromGCExtendedGamepadSnapshotData] but returns an error
// instead of panicking if NSDataFromGCExtendedGamepadSnapshotData is unavailable at run time.
func TryNSDataFromGCExtendedGamepadSnapshotData(snapshotData *GCExtendedGamepadSnapshotData) (*foundation.NSData, error) {
	if _nSDataFromGCExtendedGamepadSnapshotData == nil {
		return nil, symbolCallError("NSDataFromGCExtendedGamepadSnapshotData", "10.15", _nSDataFromGCExtendedGamepadSnapshotDataErr)
	}
	return _nSDataFromGCExtendedGamepadSnapshotData(snapshotData), nil
}

// NSDataFromGCExtendedGamepadSnapshotData.
//
// It panics if NSDataFromGCExtendedGamepadSnapshotData is unavailable at run time;
// use [TryNSDataFromGCExtendedGamepadSnapshotData] to get an error instead.
//
// Deprecated: Deprecated since macOS 10.15. Use the [withExtendedGamepad()](<https://developer.apple.com/documentation/GameController/GCController/withExtendedGamepad()>) method instead.
//
// See: https://developer.apple.com/documentation/GameController/NSDataFromGCExtendedGamepadSnapshotData(_:)
func NSDataFromGCExtendedGamepadSnapshotData(snapshotData *GCExtendedGamepadSnapshotData) *foundation.NSData {
	result, callErr := TryNSDataFromGCExtendedGamepadSnapshotData(snapshotData)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nSDataFromGCGamepadSnapShotDataV100 func(snapshotData *GCGamepadSnapShotDataV100) *foundation.NSData
var _nSDataFromGCGamepadSnapShotDataV100Err error

// TryNSDataFromGCGamepadSnapShotDataV100 is like [NSDataFromGCGamepadSnapShotDataV100] but returns an error
// instead of panicking if NSDataFromGCGamepadSnapShotDataV100 is unavailable at run time.
func TryNSDataFromGCGamepadSnapShotDataV100(snapshotData *GCGamepadSnapShotDataV100) (*foundation.NSData, error) {
	if _nSDataFromGCGamepadSnapShotDataV100 == nil {
		return nil, symbolCallError("NSDataFromGCGamepadSnapShotDataV100", "10.9", _nSDataFromGCGamepadSnapShotDataV100Err)
	}
	return _nSDataFromGCGamepadSnapShotDataV100(snapshotData), nil
}

// NSDataFromGCGamepadSnapShotDataV100 encapsulates the controller data from a gamepad structure into a data object.
//
// It panics if NSDataFromGCGamepadSnapShotDataV100 is unavailable at run time;
// use [TryNSDataFromGCGamepadSnapShotDataV100] to get an error instead.
//
// Deprecated: Deprecated since macOS 10.15. Use the [GCExtendedGamepad](<https://developer.apple.com/documentation/GameController/GCExtendedGamepad>) class instead.
//
// See: https://developer.apple.com/documentation/GameController/NSDataFromGCGamepadSnapShotDataV100(_:)
func NSDataFromGCGamepadSnapShotDataV100(snapshotData *GCGamepadSnapShotDataV100) *foundation.NSData {
	result, callErr := TryNSDataFromGCGamepadSnapShotDataV100(snapshotData)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nSDataFromGCMicroGamepadSnapShotDataV100 func(snapshotData *GCMicroGamepadSnapShotDataV100) *foundation.NSData
var _nSDataFromGCMicroGamepadSnapShotDataV100Err error

// TryNSDataFromGCMicroGamepadSnapShotDataV100 is like [NSDataFromGCMicroGamepadSnapShotDataV100] but returns an error
// instead of panicking if NSDataFromGCMicroGamepadSnapShotDataV100 is unavailable at run time.
func TryNSDataFromGCMicroGamepadSnapShotDataV100(snapshotData *GCMicroGamepadSnapShotDataV100) (*foundation.NSData, error) {
	if _nSDataFromGCMicroGamepadSnapShotDataV100 == nil {
		return nil, symbolCallError("NSDataFromGCMicroGamepadSnapShotDataV100", "10.11", _nSDataFromGCMicroGamepadSnapShotDataV100Err)
	}
	return _nSDataFromGCMicroGamepadSnapShotDataV100(snapshotData), nil
}

// NSDataFromGCMicroGamepadSnapShotDataV100 encapsulates the controller data from a micro gamepad structure into a data object.
//
// It panics if NSDataFromGCMicroGamepadSnapShotDataV100 is unavailable at run time;
// use [TryNSDataFromGCMicroGamepadSnapShotDataV100] to get an error instead.
//
// Deprecated: Deprecated since macOS 10.15. Use the [withMicroGamepad()](<https://developer.apple.com/documentation/GameController/GCController/withMicroGamepad()>) method instead.
//
// See: https://developer.apple.com/documentation/GameController/NSDataFromGCMicroGamepadSnapShotDataV100(_:)
func NSDataFromGCMicroGamepadSnapShotDataV100(snapshotData *GCMicroGamepadSnapShotDataV100) *foundation.NSData {
	result, callErr := TryNSDataFromGCMicroGamepadSnapShotDataV100(snapshotData)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nSDataFromGCMicroGamepadSnapshotData func(snapshotData *GCMicroGamepadSnapshotData) *foundation.NSData
var _nSDataFromGCMicroGamepadSnapshotDataErr error

// TryNSDataFromGCMicroGamepadSnapshotData is like [NSDataFromGCMicroGamepadSnapshotData] but returns an error
// instead of panicking if NSDataFromGCMicroGamepadSnapshotData is unavailable at run time.
func TryNSDataFromGCMicroGamepadSnapshotData(snapshotData *GCMicroGamepadSnapshotData) (*foundation.NSData, error) {
	if _nSDataFromGCMicroGamepadSnapshotData == nil {
		return nil, symbolCallError("NSDataFromGCMicroGamepadSnapshotData", "10.15", _nSDataFromGCMicroGamepadSnapshotDataErr)
	}
	return _nSDataFromGCMicroGamepadSnapshotData(snapshotData), nil
}

// NSDataFromGCMicroGamepadSnapshotData.
//
// It panics if NSDataFromGCMicroGamepadSnapshotData is unavailable at run time;
// use [TryNSDataFromGCMicroGamepadSnapshotData] to get an error instead.
//
// Deprecated: Deprecated since macOS 10.15. Use the [withMicroGamepad()](<https://developer.apple.com/documentation/GameController/GCController/withMicroGamepad()>) method instead.
//
// See: https://developer.apple.com/documentation/GameController/NSDataFromGCMicroGamepadSnapshotData(_:)
func NSDataFromGCMicroGamepadSnapshotData(snapshotData *GCMicroGamepadSnapshotData) *foundation.NSData {
	result, callErr := TryNSDataFromGCMicroGamepadSnapshotData(snapshotData)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nSStringFromGCPoint2 func(point GCPoint2) *foundation.NSString
var _nSStringFromGCPoint2Err error

// TryNSStringFromGCPoint2 is like [NSStringFromGCPoint2] but returns an error
// instead of panicking if NSStringFromGCPoint2 is unavailable at run time.
func TryNSStringFromGCPoint2(point GCPoint2) (*foundation.NSString, error) {
	if _nSStringFromGCPoint2 == nil {
		return nil, symbolCallError("NSStringFromGCPoint2", "14.3", _nSStringFromGCPoint2Err)
	}
	return _nSStringFromGCPoint2(point), nil
}

// NSStringFromGCPoint2 returns a string representation of a point.
//
// It panics if NSStringFromGCPoint2 is unavailable at run time;
// use [TryNSStringFromGCPoint2] to get an error instead.
//
// See: https://developer.apple.com/documentation/GameController/NSStringFromGCPoint2(_:)
func NSStringFromGCPoint2(point GCPoint2) *foundation.NSString {
	result, callErr := TryNSStringFromGCPoint2(point)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

func init() {
	if frameworkHandle == 0 {
		return
	}
	registerFunc(&_gCExtendedGamepadSnapShotDataV100FromNSData, &_gCExtendedGamepadSnapShotDataV100FromNSDataErr, frameworkHandle, "GCExtendedGamepadSnapShotDataV100FromNSData", "10.9")
	registerFunc(&_gCExtendedGamepadSnapshotDataFromNSData, &_gCExtendedGamepadSnapshotDataFromNSDataErr, frameworkHandle, "GCExtendedGamepadSnapshotDataFromNSData", "10.15")
	registerFunc(&_gCGamepadSnapShotDataV100FromNSData, &_gCGamepadSnapShotDataV100FromNSDataErr, frameworkHandle, "GCGamepadSnapShotDataV100FromNSData", "10.9")
	registerFunc(&_gCInputArcadeButtonName, &_gCInputArcadeButtonNameErr, frameworkHandle, "GCInputArcadeButtonName", "13.0")
	registerFunc(&_gCInputBackLeftButton, &_gCInputBackLeftButtonErr, frameworkHandle, "GCInputBackLeftButton", "14.4")
	registerFunc(&_gCInputBackRightButton, &_gCInputBackRightButtonErr, frameworkHandle, "GCInputBackRightButton", "14.4")
	registerFunc(&_gCMicroGamepadSnapShotDataV100FromNSData, &_gCMicroGamepadSnapShotDataV100FromNSDataErr, frameworkHandle, "GCMicroGamepadSnapShotDataV100FromNSData", "10.11")
	registerFunc(&_gCMicroGamepadSnapshotDataFromNSData, &_gCMicroGamepadSnapshotDataFromNSDataErr, frameworkHandle, "GCMicroGamepadSnapshotDataFromNSData", "10.15")
	registerFunc(&_nSDataFromGCExtendedGamepadSnapShotDataV100, &_nSDataFromGCExtendedGamepadSnapShotDataV100Err, frameworkHandle, "NSDataFromGCExtendedGamepadSnapShotDataV100", "10.9")
	registerFunc(&_nSDataFromGCExtendedGamepadSnapshotData, &_nSDataFromGCExtendedGamepadSnapshotDataErr, frameworkHandle, "NSDataFromGCExtendedGamepadSnapshotData", "10.15")
	registerFunc(&_nSDataFromGCGamepadSnapShotDataV100, &_nSDataFromGCGamepadSnapShotDataV100Err, frameworkHandle, "NSDataFromGCGamepadSnapShotDataV100", "10.9")
	registerFunc(&_nSDataFromGCMicroGamepadSnapShotDataV100, &_nSDataFromGCMicroGamepadSnapShotDataV100Err, frameworkHandle, "NSDataFromGCMicroGamepadSnapShotDataV100", "10.11")
	registerFunc(&_nSDataFromGCMicroGamepadSnapshotData, &_nSDataFromGCMicroGamepadSnapshotDataErr, frameworkHandle, "NSDataFromGCMicroGamepadSnapshotData", "10.15")
	registerFunc(&_nSStringFromGCPoint2, &_nSStringFromGCPoint2Err, frameworkHandle, "NSStringFromGCPoint2", "14.3")
}
