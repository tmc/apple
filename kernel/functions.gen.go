// Code generated from Apple documentation for kernel. DO NOT EDIT.

package kernel

import (
	"fmt"
	"math"
	"runtime"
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
		return fmt.Sprintf("kernel: symbol %s unavailable on this system (introduced in macOS %s)", e.symbol, e.introduced)
	}
	return fmt.Sprintf("kernel: symbol %s unavailable on this system", e.symbol)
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
		return fmt.Errorf("kernel: symbol %s unavailable because the framework could not be loaded", name)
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
			*errDst = fmt.Errorf("kernel: register symbol %s: %v", name, r)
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

// SymbolAddress returns the address of name in kernel, whether or not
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
		return 0, fmt.Errorf("kernel: symbol %s unavailable because the framework could not be loaded", name)
	}
	sym, err := purego.Dlsym(frameworkHandle, name)
	if err != nil || sym == 0 {
		return 0, missingSymbolError(name, "", err)
	}
	return sym, nil
}

// SymbolAvailable reports whether the kernel C symbol name was resolved
// in the loaded framework at startup.
func SymbolAvailable(name string) bool {
	_, err := SymbolAddress(name)
	return err == nil
}

// SymbolError returns the error from resolving the kernel C symbol name,
// or nil if the symbol is available.
func SymbolError(name string) error {
	_, err := SymbolAddress(name)
	return err
}

// BindFunc binds the kernel symbol name into fptr, which must be a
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
			err = fmt.Errorf("kernel: bind symbol %s: %v", name, r)
		}
	}()
	purego.RegisterFunc(fptr, sym)
	return nil
}

var _mD5Final func(arg0 *byte, arg1 *MD5_CTX)
var _mD5FinalErr error

// TryMD5Final is like [MD5Final] but returns an error
// instead of panicking if MD5Final is unavailable at run time.
func TryMD5Final(arg0 []byte, arg1 *MD5_CTX) error {
	if _mD5Final == nil {
		return symbolCallError("MD5Final", "10.0", _mD5FinalErr)
	}
	_mD5Final(unsafe.SliceData(arg0), arg1)
	return nil
}

// MD5Final.
//
// It panics if MD5Final is unavailable at run time;
// use [TryMD5Final] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1537348-md5final
func MD5Final(arg0 []byte, arg1 *MD5_CTX) {
	if callErr := TryMD5Final(arg0, arg1); callErr != nil {
		panic(callErr)
	}
}

var _acosSymbol uintptr
var _acosErr error

// TryAcos is like [Acos] but returns an error
// instead of panicking if acos is unavailable at run time.
func TryAcos(arg0 float64) (float64, error) {
	if _acosSymbol == 0 {
		return 0.0, symbolCallError("acos", "10.10", _acosErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float64bits(arg0))
	_, _rf1 := appleffi.CallFloat(_acosSymbol, 1, &_args, 0x1)
	return math.Float64frombits(uint64(_rf1)), nil
}

// Acos.
//
// It panics if acos is unavailable at run time;
// use [TryAcos] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557251-acos
func Acos(arg0 float64) float64 {
	result, callErr := TryAcos(arg0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _acosfSymbol uintptr
var _acosfErr error

// TryAcosf is like [Acosf] but returns an error
// instead of panicking if acosf is unavailable at run time.
func TryAcosf(arg0 float32) (float32, error) {
	if _acosfSymbol == 0 {
		return 0.0, symbolCallError("acosf", "10.10", _acosfErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float32bits(arg0))
	_, _rf1 := appleffi.CallFloat(_acosfSymbol, 1, &_args, 0x1)
	return math.Float32frombits(uint32(_rf1)), nil
}

// Acosf.
//
// It panics if acosf is unavailable at run time;
// use [TryAcosf] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557163-acosf
func Acosf(arg0 float32) float32 {
	result, callErr := TryAcosf(arg0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _acoshSymbol uintptr
var _acoshErr error

// TryAcosh is like [Acosh] but returns an error
// instead of panicking if acosh is unavailable at run time.
func TryAcosh(arg0 float64) (float64, error) {
	if _acoshSymbol == 0 {
		return 0.0, symbolCallError("acosh", "10.10", _acoshErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float64bits(arg0))
	_, _rf1 := appleffi.CallFloat(_acoshSymbol, 1, &_args, 0x1)
	return math.Float64frombits(uint64(_rf1)), nil
}

// Acosh.
//
// It panics if acosh is unavailable at run time;
// use [TryAcosh] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557170-acosh
func Acosh(arg0 float64) float64 {
	result, callErr := TryAcosh(arg0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _acoshfSymbol uintptr
var _acoshfErr error

// TryAcoshf is like [Acoshf] but returns an error
// instead of panicking if acoshf is unavailable at run time.
func TryAcoshf(arg0 float32) (float32, error) {
	if _acoshfSymbol == 0 {
		return 0.0, symbolCallError("acoshf", "10.10", _acoshfErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float32bits(arg0))
	_, _rf1 := appleffi.CallFloat(_acoshfSymbol, 1, &_args, 0x1)
	return math.Float32frombits(uint32(_rf1)), nil
}

// Acoshf.
//
// It panics if acoshf is unavailable at run time;
// use [TryAcoshf] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557276-acoshf
func Acoshf(arg0 float32) float32 {
	result, callErr := TryAcoshf(arg0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _acoshlSymbol uintptr
var _acoshlErr error

// TryAcoshl is like [Acoshl] but returns an error
// instead of panicking if acoshl is unavailable at run time.
func TryAcoshl(arg0 float64) (float64, error) {
	if _acoshlSymbol == 0 {
		return 0.0, symbolCallError("acoshl", "10.10", _acoshlErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float64bits(arg0))
	_, _rf1 := appleffi.CallFloat(_acoshlSymbol, 1, &_args, 0x1)
	return math.Float64frombits(uint64(_rf1)), nil
}

// Acoshl.
//
// It panics if acoshl is unavailable at run time;
// use [TryAcoshl] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557266-acoshl
func Acoshl(arg0 float64) float64 {
	result, callErr := TryAcoshl(arg0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _acoslSymbol uintptr
var _acoslErr error

// TryAcosl is like [Acosl] but returns an error
// instead of panicking if acosl is unavailable at run time.
func TryAcosl(arg0 float64) (float64, error) {
	if _acoslSymbol == 0 {
		return 0.0, symbolCallError("acosl", "10.10", _acoslErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float64bits(arg0))
	_, _rf1 := appleffi.CallFloat(_acoslSymbol, 1, &_args, 0x1)
	return math.Float64frombits(uint64(_rf1)), nil
}

// Acosl.
//
// It panics if acosl is unavailable at run time;
// use [TryAcosl] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557197-acosl
func Acosl(arg0 float64) float64 {
	result, callErr := TryAcosl(arg0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _act_get_stateSymbol uintptr
var _act_get_stateErr error

// TryAct_get_state is like [Act_get_state] but returns an error
// instead of panicking if act_get_state is unavailable at run time.
func TryAct_get_state(target_act Thread_read_t, flavor int32, old_state Thread_state_t, old_stateCnt *Mach_msg_type_number_t) (Kern_return_t, error) {
	if _act_get_stateSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("act_get_state", "10.0", _act_get_stateErr)
	}
	_r1 := appleffi.Call4(_act_get_stateSymbol, uintptr(target_act), uintptr(flavor), uintptr(unsafe.Pointer(old_state)), uintptr(unsafe.Pointer(old_stateCnt)))
	return Kern_return_t(_r1), nil
}

// Act_get_state.
//
// It panics if act_get_state is unavailable at run time;
// use [TryAct_get_state] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1418936-act_get_state
func Act_get_state(target_act Thread_read_t, flavor int32, old_state Thread_state_t, old_stateCnt *Mach_msg_type_number_t) Kern_return_t {
	result, callErr := TryAct_get_state(target_act, flavor, old_state, old_stateCnt)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _act_set_stateSymbol uintptr
var _act_set_stateErr error

// TryAct_set_state is like [Act_set_state] but returns an error
// instead of panicking if act_set_state is unavailable at run time.
func TryAct_set_state(target_act Thread_act_t, flavor int32, new_state Thread_state_t, new_stateCnt Mach_msg_type_number_t) (Kern_return_t, error) {
	if _act_set_stateSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("act_set_state", "10.0", _act_set_stateErr)
	}
	_r1 := appleffi.Call4(_act_set_stateSymbol, uintptr(target_act), uintptr(flavor), uintptr(unsafe.Pointer(new_state)), uintptr(new_stateCnt))
	return Kern_return_t(_r1), nil
}

// Act_set_state.
//
// It panics if act_set_state is unavailable at run time;
// use [TryAct_set_state] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1418961-act_set_state
func Act_set_state(target_act Thread_act_t, flavor int32, new_state Thread_state_t, new_stateCnt Mach_msg_type_number_t) Kern_return_t {
	result, callErr := TryAct_set_state(target_act, flavor, new_state, new_stateCnt)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _asinSymbol uintptr
var _asinErr error

// TryAsin is like [Asin] but returns an error
// instead of panicking if asin is unavailable at run time.
func TryAsin(arg0 float64) (float64, error) {
	if _asinSymbol == 0 {
		return 0.0, symbolCallError("asin", "10.10", _asinErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float64bits(arg0))
	_, _rf1 := appleffi.CallFloat(_asinSymbol, 1, &_args, 0x1)
	return math.Float64frombits(uint64(_rf1)), nil
}

// Asin.
//
// It panics if asin is unavailable at run time;
// use [TryAsin] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557225-asin
func Asin(arg0 float64) float64 {
	result, callErr := TryAsin(arg0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _asinfSymbol uintptr
var _asinfErr error

// TryAsinf is like [Asinf] but returns an error
// instead of panicking if asinf is unavailable at run time.
func TryAsinf(arg0 float32) (float32, error) {
	if _asinfSymbol == 0 {
		return 0.0, symbolCallError("asinf", "10.10", _asinfErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float32bits(arg0))
	_, _rf1 := appleffi.CallFloat(_asinfSymbol, 1, &_args, 0x1)
	return math.Float32frombits(uint32(_rf1)), nil
}

// Asinf.
//
// It panics if asinf is unavailable at run time;
// use [TryAsinf] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557356-asinf
func Asinf(arg0 float32) float32 {
	result, callErr := TryAsinf(arg0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _asinhSymbol uintptr
var _asinhErr error

// TryAsinh is like [Asinh] but returns an error
// instead of panicking if asinh is unavailable at run time.
func TryAsinh(arg0 float64) (float64, error) {
	if _asinhSymbol == 0 {
		return 0.0, symbolCallError("asinh", "10.10", _asinhErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float64bits(arg0))
	_, _rf1 := appleffi.CallFloat(_asinhSymbol, 1, &_args, 0x1)
	return math.Float64frombits(uint64(_rf1)), nil
}

// Asinh.
//
// It panics if asinh is unavailable at run time;
// use [TryAsinh] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557211-asinh
func Asinh(arg0 float64) float64 {
	result, callErr := TryAsinh(arg0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _asinhfSymbol uintptr
var _asinhfErr error

// TryAsinhf is like [Asinhf] but returns an error
// instead of panicking if asinhf is unavailable at run time.
func TryAsinhf(arg0 float32) (float32, error) {
	if _asinhfSymbol == 0 {
		return 0.0, symbolCallError("asinhf", "10.10", _asinhfErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float32bits(arg0))
	_, _rf1 := appleffi.CallFloat(_asinhfSymbol, 1, &_args, 0x1)
	return math.Float32frombits(uint32(_rf1)), nil
}

// Asinhf.
//
// It panics if asinhf is unavailable at run time;
// use [TryAsinhf] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557278-asinhf
func Asinhf(arg0 float32) float32 {
	result, callErr := TryAsinhf(arg0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _asinhlSymbol uintptr
var _asinhlErr error

// TryAsinhl is like [Asinhl] but returns an error
// instead of panicking if asinhl is unavailable at run time.
func TryAsinhl(arg0 float64) (float64, error) {
	if _asinhlSymbol == 0 {
		return 0.0, symbolCallError("asinhl", "10.10", _asinhlErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float64bits(arg0))
	_, _rf1 := appleffi.CallFloat(_asinhlSymbol, 1, &_args, 0x1)
	return math.Float64frombits(uint64(_rf1)), nil
}

// Asinhl.
//
// It panics if asinhl is unavailable at run time;
// use [TryAsinhl] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557157-asinhl
func Asinhl(arg0 float64) float64 {
	result, callErr := TryAsinhl(arg0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _asinlSymbol uintptr
var _asinlErr error

// TryAsinl is like [Asinl] but returns an error
// instead of panicking if asinl is unavailable at run time.
func TryAsinl(arg0 float64) (float64, error) {
	if _asinlSymbol == 0 {
		return 0.0, symbolCallError("asinl", "10.10", _asinlErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float64bits(arg0))
	_, _rf1 := appleffi.CallFloat(_asinlSymbol, 1, &_args, 0x1)
	return math.Float64frombits(uint64(_rf1)), nil
}

// Asinl.
//
// It panics if asinl is unavailable at run time;
// use [TryAsinl] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557222-asinl
func Asinl(arg0 float64) float64 {
	result, callErr := TryAsinl(arg0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _atanSymbol uintptr
var _atanErr error

// TryAtan is like [Atan] but returns an error
// instead of panicking if atan is unavailable at run time.
func TryAtan(arg0 float64) (float64, error) {
	if _atanSymbol == 0 {
		return 0.0, symbolCallError("atan", "10.10", _atanErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float64bits(arg0))
	_, _rf1 := appleffi.CallFloat(_atanSymbol, 1, &_args, 0x1)
	return math.Float64frombits(uint64(_rf1)), nil
}

// Atan.
//
// It panics if atan is unavailable at run time;
// use [TryAtan] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557165-atan
func Atan(arg0 float64) float64 {
	result, callErr := TryAtan(arg0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _atan2Symbol uintptr
var _atan2Err error

// TryAtan2 is like [Atan2] but returns an error
// instead of panicking if atan2 is unavailable at run time.
func TryAtan2(arg0 float64, arg1 float64) (float64, error) {
	if _atan2Symbol == 0 {
		return 0.0, symbolCallError("atan2", "10.10", _atan2Err)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float64bits(arg0))
	_args[1] = uintptr(math.Float64bits(arg1))
	_, _rf1 := appleffi.CallFloat(_atan2Symbol, 2, &_args, 0x3)
	return math.Float64frombits(uint64(_rf1)), nil
}

// Atan2.
//
// It panics if atan2 is unavailable at run time;
// use [TryAtan2] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557368-atan2
func Atan2(arg0 float64, arg1 float64) float64 {
	result, callErr := TryAtan2(arg0, arg1)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _atan2fSymbol uintptr
var _atan2fErr error

// TryAtan2f is like [Atan2f] but returns an error
// instead of panicking if atan2f is unavailable at run time.
func TryAtan2f(arg0 float32, arg1 float32) (float32, error) {
	if _atan2fSymbol == 0 {
		return 0.0, symbolCallError("atan2f", "10.10", _atan2fErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float32bits(arg0))
	_args[1] = uintptr(math.Float32bits(arg1))
	_, _rf1 := appleffi.CallFloat(_atan2fSymbol, 2, &_args, 0x3)
	return math.Float32frombits(uint32(_rf1)), nil
}

// Atan2f.
//
// It panics if atan2f is unavailable at run time;
// use [TryAtan2f] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557144-atan2f
func Atan2f(arg0 float32, arg1 float32) float32 {
	result, callErr := TryAtan2f(arg0, arg1)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _atan2lSymbol uintptr
var _atan2lErr error

// TryAtan2l is like [Atan2l] but returns an error
// instead of panicking if atan2l is unavailable at run time.
func TryAtan2l(arg0 float64, arg1 float64) (float64, error) {
	if _atan2lSymbol == 0 {
		return 0.0, symbolCallError("atan2l", "10.10", _atan2lErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float64bits(arg0))
	_args[1] = uintptr(math.Float64bits(arg1))
	_, _rf1 := appleffi.CallFloat(_atan2lSymbol, 2, &_args, 0x3)
	return math.Float64frombits(uint64(_rf1)), nil
}

// Atan2l.
//
// It panics if atan2l is unavailable at run time;
// use [TryAtan2l] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557326-atan2l
func Atan2l(arg0 float64, arg1 float64) float64 {
	result, callErr := TryAtan2l(arg0, arg1)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _atanfSymbol uintptr
var _atanfErr error

// TryAtanf is like [Atanf] but returns an error
// instead of panicking if atanf is unavailable at run time.
func TryAtanf(arg0 float32) (float32, error) {
	if _atanfSymbol == 0 {
		return 0.0, symbolCallError("atanf", "10.10", _atanfErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float32bits(arg0))
	_, _rf1 := appleffi.CallFloat(_atanfSymbol, 1, &_args, 0x1)
	return math.Float32frombits(uint32(_rf1)), nil
}

// Atanf.
//
// It panics if atanf is unavailable at run time;
// use [TryAtanf] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557247-atanf
func Atanf(arg0 float32) float32 {
	result, callErr := TryAtanf(arg0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _atanhSymbol uintptr
var _atanhErr error

// TryAtanh is like [Atanh] but returns an error
// instead of panicking if atanh is unavailable at run time.
func TryAtanh(arg0 float64) (float64, error) {
	if _atanhSymbol == 0 {
		return 0.0, symbolCallError("atanh", "10.10", _atanhErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float64bits(arg0))
	_, _rf1 := appleffi.CallFloat(_atanhSymbol, 1, &_args, 0x1)
	return math.Float64frombits(uint64(_rf1)), nil
}

// Atanh.
//
// It panics if atanh is unavailable at run time;
// use [TryAtanh] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557372-atanh
func Atanh(arg0 float64) float64 {
	result, callErr := TryAtanh(arg0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _atanhfSymbol uintptr
var _atanhfErr error

// TryAtanhf is like [Atanhf] but returns an error
// instead of panicking if atanhf is unavailable at run time.
func TryAtanhf(arg0 float32) (float32, error) {
	if _atanhfSymbol == 0 {
		return 0.0, symbolCallError("atanhf", "10.10", _atanhfErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float32bits(arg0))
	_, _rf1 := appleffi.CallFloat(_atanhfSymbol, 1, &_args, 0x1)
	return math.Float32frombits(uint32(_rf1)), nil
}

// Atanhf.
//
// It panics if atanhf is unavailable at run time;
// use [TryAtanhf] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557262-atanhf
func Atanhf(arg0 float32) float32 {
	result, callErr := TryAtanhf(arg0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _atanhlSymbol uintptr
var _atanhlErr error

// TryAtanhl is like [Atanhl] but returns an error
// instead of panicking if atanhl is unavailable at run time.
func TryAtanhl(arg0 float64) (float64, error) {
	if _atanhlSymbol == 0 {
		return 0.0, symbolCallError("atanhl", "10.10", _atanhlErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float64bits(arg0))
	_, _rf1 := appleffi.CallFloat(_atanhlSymbol, 1, &_args, 0x1)
	return math.Float64frombits(uint64(_rf1)), nil
}

// Atanhl.
//
// It panics if atanhl is unavailable at run time;
// use [TryAtanhl] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557230-atanhl
func Atanhl(arg0 float64) float64 {
	result, callErr := TryAtanhl(arg0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _atanlSymbol uintptr
var _atanlErr error

// TryAtanl is like [Atanl] but returns an error
// instead of panicking if atanl is unavailable at run time.
func TryAtanl(arg0 float64) (float64, error) {
	if _atanlSymbol == 0 {
		return 0.0, symbolCallError("atanl", "10.10", _atanlErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float64bits(arg0))
	_, _rf1 := appleffi.CallFloat(_atanlSymbol, 1, &_args, 0x1)
	return math.Float64frombits(uint64(_rf1)), nil
}

// Atanl.
//
// It panics if atanl is unavailable at run time;
// use [TryAtanl] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557198-atanl
func Atanl(arg0 float64) float64 {
	result, callErr := TryAtanl(arg0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _backtraceSymbol uintptr
var _backtraceErr error

// TryBacktrace is like [Backtrace] but returns an error
// instead of panicking if backtrace is unavailable at run time.
func TryBacktrace(bt *uintptr, btlen uint32, ctl *Backtrace_control, info_out *Backtrace_info_t) (uint32, error) {
	if _backtraceSymbol == 0 {
		return 0, symbolCallError("backtrace", "10.12", _backtraceErr)
	}
	_r1 := appleffi.Call4(_backtraceSymbol, uintptr(unsafe.Pointer(bt)), uintptr(btlen), uintptr(unsafe.Pointer(ctl)), uintptr(unsafe.Pointer(info_out)))
	return uint32(_r1), nil
}

// Backtrace.
//
// It panics if backtrace is unavailable at run time;
// use [TryBacktrace] to get an error instead.
//
// Introduced in macOS 10.12.
//
// See: https://developer.apple.com/documentation/kernel/1644760-backtrace
func Backtrace(bt *uintptr, btlen uint32, ctl *Backtrace_control, info_out *Backtrace_info_t) uint32 {
	result, callErr := TryBacktrace(bt, btlen, ctl, info_out)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _bcmpSymbol uintptr
var _bcmpErr error

// TryBcmp is like [Bcmp] but returns an error
// instead of panicking if bcmp is unavailable at run time.
func TryBcmp(s1 unsafe.Pointer, s2 unsafe.Pointer, n uintptr) (int32, error) {
	if _bcmpSymbol == 0 {
		return 0, symbolCallError("bcmp", "10.0", _bcmpErr)
	}
	_r1 := appleffi.Call3(_bcmpSymbol, uintptr(s1), uintptr(s2), n)
	return int32(_r1), nil
}

// Bcmp.
//
// It panics if bcmp is unavailable at run time;
// use [TryBcmp] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1579330-bcmp
func Bcmp(s1 unsafe.Pointer, s2 unsafe.Pointer, n uintptr) int32 {
	result, callErr := TryBcmp(s1, s2, n)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _bcopySymbol uintptr
var _bcopyErr error

// TryBcopy is like [Bcopy] but returns an error
// instead of panicking if bcopy is unavailable at run time.
func TryBcopy(src unsafe.Pointer, dst unsafe.Pointer, n uintptr) error {
	if _bcopySymbol == 0 {
		return symbolCallError("bcopy", "10.0", _bcopyErr)
	}
	appleffi.Call3(_bcopySymbol, uintptr(src), uintptr(dst), n)
	return nil
}

// Bcopy.
//
// It panics if bcopy is unavailable at run time;
// use [TryBcopy] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1579339-bcopy
func Bcopy(src unsafe.Pointer, dst unsafe.Pointer, n uintptr) {
	if callErr := TryBcopy(src, dst, n); callErr != nil {
		panic(callErr)
	}
}

var _bzeroSymbol uintptr
var _bzeroErr error

// TryBzero is like [Bzero] but returns an error
// instead of panicking if bzero is unavailable at run time.
func TryBzero(s unsafe.Pointer, n uintptr) error {
	if _bzeroSymbol == 0 {
		return symbolCallError("bzero", "10.0", _bzeroErr)
	}
	appleffi.Call2(_bzeroSymbol, uintptr(s), n)
	return nil
}

// Bzero.
//
// It panics if bzero is unavailable at run time;
// use [TryBzero] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1579350-bzero
func Bzero(s unsafe.Pointer, n uintptr) {
	if callErr := TryBzero(s, n); callErr != nil {
		panic(callErr)
	}
}

var _cbrtSymbol uintptr
var _cbrtErr error

// TryCbrt is like [Cbrt] but returns an error
// instead of panicking if cbrt is unavailable at run time.
func TryCbrt(arg0 float64) (float64, error) {
	if _cbrtSymbol == 0 {
		return 0.0, symbolCallError("cbrt", "10.10", _cbrtErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float64bits(arg0))
	_, _rf1 := appleffi.CallFloat(_cbrtSymbol, 1, &_args, 0x1)
	return math.Float64frombits(uint64(_rf1)), nil
}

// Cbrt.
//
// It panics if cbrt is unavailable at run time;
// use [TryCbrt] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557257-cbrt
func Cbrt(arg0 float64) float64 {
	result, callErr := TryCbrt(arg0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cbrtfSymbol uintptr
var _cbrtfErr error

// TryCbrtf is like [Cbrtf] but returns an error
// instead of panicking if cbrtf is unavailable at run time.
func TryCbrtf(arg0 float32) (float32, error) {
	if _cbrtfSymbol == 0 {
		return 0.0, symbolCallError("cbrtf", "10.10", _cbrtfErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float32bits(arg0))
	_, _rf1 := appleffi.CallFloat(_cbrtfSymbol, 1, &_args, 0x1)
	return math.Float32frombits(uint32(_rf1)), nil
}

// Cbrtf.
//
// It panics if cbrtf is unavailable at run time;
// use [TryCbrtf] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557327-cbrtf
func Cbrtf(arg0 float32) float32 {
	result, callErr := TryCbrtf(arg0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cbrtlSymbol uintptr
var _cbrtlErr error

// TryCbrtl is like [Cbrtl] but returns an error
// instead of panicking if cbrtl is unavailable at run time.
func TryCbrtl(arg0 float64) (float64, error) {
	if _cbrtlSymbol == 0 {
		return 0.0, symbolCallError("cbrtl", "10.10", _cbrtlErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float64bits(arg0))
	_, _rf1 := appleffi.CallFloat(_cbrtlSymbol, 1, &_args, 0x1)
	return math.Float64frombits(uint64(_rf1)), nil
}

// Cbrtl.
//
// It panics if cbrtl is unavailable at run time;
// use [TryCbrtl] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557373-cbrtl
func Cbrtl(arg0 float64) float64 {
	result, callErr := TryCbrtl(arg0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _ceilSymbol uintptr
var _ceilErr error

// TryCeil is like [Ceil] but returns an error
// instead of panicking if ceil is unavailable at run time.
func TryCeil(arg0 float64) (float64, error) {
	if _ceilSymbol == 0 {
		return 0.0, symbolCallError("ceil", "10.10", _ceilErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float64bits(arg0))
	_, _rf1 := appleffi.CallFloat(_ceilSymbol, 1, &_args, 0x1)
	return math.Float64frombits(uint64(_rf1)), nil
}

// Ceil.
//
// It panics if ceil is unavailable at run time;
// use [TryCeil] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557272-ceil
func Ceil(arg0 float64) float64 {
	result, callErr := TryCeil(arg0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _ceilfSymbol uintptr
var _ceilfErr error

// TryCeilf is like [Ceilf] but returns an error
// instead of panicking if ceilf is unavailable at run time.
func TryCeilf(arg0 float32) (float32, error) {
	if _ceilfSymbol == 0 {
		return 0.0, symbolCallError("ceilf", "10.10", _ceilfErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float32bits(arg0))
	_, _rf1 := appleffi.CallFloat(_ceilfSymbol, 1, &_args, 0x1)
	return math.Float32frombits(uint32(_rf1)), nil
}

// Ceilf.
//
// It panics if ceilf is unavailable at run time;
// use [TryCeilf] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557263-ceilf
func Ceilf(arg0 float32) float32 {
	result, callErr := TryCeilf(arg0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _ceillSymbol uintptr
var _ceillErr error

// TryCeill is like [Ceill] but returns an error
// instead of panicking if ceill is unavailable at run time.
func TryCeill(arg0 float64) (float64, error) {
	if _ceillSymbol == 0 {
		return 0.0, symbolCallError("ceill", "10.10", _ceillErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float64bits(arg0))
	_, _rf1 := appleffi.CallFloat(_ceillSymbol, 1, &_args, 0x1)
	return math.Float64frombits(uint64(_rf1)), nil
}

// Ceill.
//
// It panics if ceill is unavailable at run time;
// use [TryCeill] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557207-ceill
func Ceill(arg0 float64) float64 {
	result, callErr := TryCeill(arg0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _clock_alarm func(clock_serv Clock_serv_t, alarm_type Alarm_type_t, alarm_time struct{ Value Mach_timespec_t }, alarm_port Clock_reply_t) Kern_return_t
var _clock_alarmErr error

// TryClock_alarm is like [Clock_alarm] but returns an error
// instead of panicking if clock_alarm is unavailable at run time.
func TryClock_alarm(clock_serv Clock_serv_t, alarm_type Alarm_type_t, alarm_time Mach_timespec_t, alarm_port Clock_reply_t) (Kern_return_t, error) {
	if _clock_alarm == nil {
		return *new(Kern_return_t), symbolCallError("clock_alarm", "10.0", _clock_alarmErr)
	}
	return _clock_alarm(clock_serv, alarm_type, struct{ Value Mach_timespec_t }{alarm_time}, alarm_port), nil
}

// Clock_alarm.
//
// It panics if clock_alarm is unavailable at run time;
// use [TryClock_alarm] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1420037-clock_alarm
func Clock_alarm(clock_serv Clock_serv_t, alarm_type Alarm_type_t, alarm_time Mach_timespec_t, alarm_port Clock_reply_t) Kern_return_t {
	result, callErr := TryClock_alarm(clock_serv, alarm_type, alarm_time, alarm_port)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _clock_alarm_reply func(alarm_port Clock_reply_t, alarm_code Kern_return_t, alarm_type Alarm_type_t, alarm_time struct{ Value Mach_timespec_t }) Kern_return_t
var _clock_alarm_replyErr error

// TryClock_alarm_reply is like [Clock_alarm_reply] but returns an error
// instead of panicking if clock_alarm_reply is unavailable at run time.
func TryClock_alarm_reply(alarm_port Clock_reply_t, alarm_code Kern_return_t, alarm_type Alarm_type_t, alarm_time Mach_timespec_t) (Kern_return_t, error) {
	if _clock_alarm_reply == nil {
		return *new(Kern_return_t), symbolCallError("clock_alarm_reply", "10.0", _clock_alarm_replyErr)
	}
	return _clock_alarm_reply(alarm_port, alarm_code, alarm_type, struct{ Value Mach_timespec_t }{alarm_time}), nil
}

// Clock_alarm_reply.
//
// It panics if clock_alarm_reply is unavailable at run time;
// use [TryClock_alarm_reply] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1390972-clock_alarm_reply
func Clock_alarm_reply(alarm_port Clock_reply_t, alarm_code Kern_return_t, alarm_type Alarm_type_t, alarm_time Mach_timespec_t) Kern_return_t {
	result, callErr := TryClock_alarm_reply(alarm_port, alarm_code, alarm_type, alarm_time)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _clock_get_attributesSymbol uintptr
var _clock_get_attributesErr error

// TryClock_get_attributes is like [Clock_get_attributes] but returns an error
// instead of panicking if clock_get_attributes is unavailable at run time.
func TryClock_get_attributes(clock_serv Clock_serv_t, flavor Clock_flavor_t, clock_attr Clock_attr_t, clock_attrCnt *Mach_msg_type_number_t) (Kern_return_t, error) {
	if _clock_get_attributesSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("clock_get_attributes", "10.0", _clock_get_attributesErr)
	}
	_r1 := appleffi.Call4(_clock_get_attributesSymbol, uintptr(clock_serv), uintptr(flavor), uintptr(unsafe.Pointer(clock_attr)), uintptr(unsafe.Pointer(clock_attrCnt)))
	return Kern_return_t(_r1), nil
}

// Clock_get_attributes.
//
// It panics if clock_get_attributes is unavailable at run time;
// use [TryClock_get_attributes] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1420071-clock_get_attributes
func Clock_get_attributes(clock_serv Clock_serv_t, flavor Clock_flavor_t, clock_attr Clock_attr_t, clock_attrCnt *Mach_msg_type_number_t) Kern_return_t {
	result, callErr := TryClock_get_attributes(clock_serv, flavor, clock_attr, clock_attrCnt)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _clock_get_timeSymbol uintptr
var _clock_get_timeErr error

// TryClock_get_time is like [Clock_get_time] but returns an error
// instead of panicking if clock_get_time is unavailable at run time.
func TryClock_get_time(clock_serv Clock_serv_t, cur_time *Mach_timespec_t) (Kern_return_t, error) {
	if _clock_get_timeSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("clock_get_time", "10.0", _clock_get_timeErr)
	}
	_r1 := appleffi.Call2(_clock_get_timeSymbol, uintptr(clock_serv), uintptr(unsafe.Pointer(cur_time)))
	return Kern_return_t(_r1), nil
}

// Clock_get_time.
//
// It panics if clock_get_time is unavailable at run time;
// use [TryClock_get_time] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1420035-clock_get_time
func Clock_get_time(clock_serv Clock_serv_t, cur_time *Mach_timespec_t) Kern_return_t {
	result, callErr := TryClock_get_time(clock_serv, cur_time)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _clock_set_attributesSymbol uintptr
var _clock_set_attributesErr error

// TryClock_set_attributes is like [Clock_set_attributes] but returns an error
// instead of panicking if clock_set_attributes is unavailable at run time.
func TryClock_set_attributes(clock_ctrl Clock_ctrl_t, flavor Clock_flavor_t, clock_attr Clock_attr_t, clock_attrCnt Mach_msg_type_number_t) (Kern_return_t, error) {
	if _clock_set_attributesSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("clock_set_attributes", "10.0", _clock_set_attributesErr)
	}
	_r1 := appleffi.Call4(_clock_set_attributesSymbol, uintptr(clock_ctrl), uintptr(flavor), uintptr(unsafe.Pointer(clock_attr)), uintptr(clock_attrCnt))
	return Kern_return_t(_r1), nil
}

// Clock_set_attributes.
//
// It panics if clock_set_attributes is unavailable at run time;
// use [TryClock_set_attributes] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1551054-clock_set_attributes
func Clock_set_attributes(clock_ctrl Clock_ctrl_t, flavor Clock_flavor_t, clock_attr Clock_attr_t, clock_attrCnt Mach_msg_type_number_t) Kern_return_t {
	result, callErr := TryClock_set_attributes(clock_ctrl, flavor, clock_attr, clock_attrCnt)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _clock_set_time func(clock_ctrl Clock_ctrl_t, new_time struct{ Value Mach_timespec_t }) Kern_return_t
var _clock_set_timeErr error

// TryClock_set_time is like [Clock_set_time] but returns an error
// instead of panicking if clock_set_time is unavailable at run time.
func TryClock_set_time(clock_ctrl Clock_ctrl_t, new_time Mach_timespec_t) (Kern_return_t, error) {
	if _clock_set_time == nil {
		return *new(Kern_return_t), symbolCallError("clock_set_time", "10.0", _clock_set_timeErr)
	}
	return _clock_set_time(clock_ctrl, struct{ Value Mach_timespec_t }{new_time}), nil
}

// Clock_set_time.
//
// It panics if clock_set_time is unavailable at run time;
// use [TryClock_set_time] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1551049-clock_set_time
func Clock_set_time(clock_ctrl Clock_ctrl_t, new_time Mach_timespec_t) Kern_return_t {
	result, callErr := TryClock_set_time(clock_ctrl, new_time)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _clock_sleep_trapSymbol uintptr
var _clock_sleep_trapErr error

// TryClock_sleep_trap is like [Clock_sleep_trap] but returns an error
// instead of panicking if clock_sleep_trap is unavailable at run time.
func TryClock_sleep_trap(clock_name Mach_port_name_t, sleep_type Sleep_type_t, sleep_sec int32, sleep_nsec int32, wakeup_time *Mach_timespec_t) (Kern_return_t, error) {
	if _clock_sleep_trapSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("clock_sleep_trap", "", _clock_sleep_trapErr)
	}
	_r1 := appleffi.Call5(_clock_sleep_trapSymbol, uintptr(clock_name), uintptr(sleep_type), uintptr(sleep_sec), uintptr(sleep_nsec), uintptr(unsafe.Pointer(wakeup_time)))
	return Kern_return_t(_r1), nil
}

// Clock_sleep_trap.
//
// It panics if clock_sleep_trap is unavailable at run time;
// use [TryClock_sleep_trap] to get an error instead.
func Clock_sleep_trap(clock_name Mach_port_name_t, sleep_type Sleep_type_t, sleep_sec int32, sleep_nsec int32, wakeup_time *Mach_timespec_t) Kern_return_t {
	result, callErr := TryClock_sleep_trap(clock_name, sleep_type, sleep_sec, sleep_nsec, wakeup_time)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _copysignSymbol uintptr
var _copysignErr error

// TryCopysign is like [Copysign] but returns an error
// instead of panicking if copysign is unavailable at run time.
func TryCopysign(arg0 float64, arg1 float64) (float64, error) {
	if _copysignSymbol == 0 {
		return 0.0, symbolCallError("copysign", "10.10", _copysignErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float64bits(arg0))
	_args[1] = uintptr(math.Float64bits(arg1))
	_, _rf1 := appleffi.CallFloat(_copysignSymbol, 2, &_args, 0x3)
	return math.Float64frombits(uint64(_rf1)), nil
}

// Copysign.
//
// It panics if copysign is unavailable at run time;
// use [TryCopysign] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557306-copysign
func Copysign(arg0 float64, arg1 float64) float64 {
	result, callErr := TryCopysign(arg0, arg1)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _copysignfSymbol uintptr
var _copysignfErr error

// TryCopysignf is like [Copysignf] but returns an error
// instead of panicking if copysignf is unavailable at run time.
func TryCopysignf(arg0 float32, arg1 float32) (float32, error) {
	if _copysignfSymbol == 0 {
		return 0.0, symbolCallError("copysignf", "10.10", _copysignfErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float32bits(arg0))
	_args[1] = uintptr(math.Float32bits(arg1))
	_, _rf1 := appleffi.CallFloat(_copysignfSymbol, 2, &_args, 0x3)
	return math.Float32frombits(uint32(_rf1)), nil
}

// Copysignf.
//
// It panics if copysignf is unavailable at run time;
// use [TryCopysignf] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557234-copysignf
func Copysignf(arg0 float32, arg1 float32) float32 {
	result, callErr := TryCopysignf(arg0, arg1)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _copysignlSymbol uintptr
var _copysignlErr error

// TryCopysignl is like [Copysignl] but returns an error
// instead of panicking if copysignl is unavailable at run time.
func TryCopysignl(arg0 float64, arg1 float64) (float64, error) {
	if _copysignlSymbol == 0 {
		return 0.0, symbolCallError("copysignl", "10.10", _copysignlErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float64bits(arg0))
	_args[1] = uintptr(math.Float64bits(arg1))
	_, _rf1 := appleffi.CallFloat(_copysignlSymbol, 2, &_args, 0x3)
	return math.Float64frombits(uint64(_rf1)), nil
}

// Copysignl.
//
// It panics if copysignl is unavailable at run time;
// use [TryCopysignl] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557294-copysignl
func Copysignl(arg0 float64, arg1 float64) float64 {
	result, callErr := TryCopysignl(arg0, arg1)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cosSymbol uintptr
var _cosErr error

// TryCos is like [Cos] but returns an error
// instead of panicking if cos is unavailable at run time.
func TryCos(arg0 float64) (float64, error) {
	if _cosSymbol == 0 {
		return 0.0, symbolCallError("cos", "10.10", _cosErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float64bits(arg0))
	_, _rf1 := appleffi.CallFloat(_cosSymbol, 1, &_args, 0x1)
	return math.Float64frombits(uint64(_rf1)), nil
}

// Cos.
//
// It panics if cos is unavailable at run time;
// use [TryCos] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557361-cos
func Cos(arg0 float64) float64 {
	result, callErr := TryCos(arg0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cosfSymbol uintptr
var _cosfErr error

// TryCosf is like [Cosf] but returns an error
// instead of panicking if cosf is unavailable at run time.
func TryCosf(arg0 float32) (float32, error) {
	if _cosfSymbol == 0 {
		return 0.0, symbolCallError("cosf", "10.10", _cosfErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float32bits(arg0))
	_, _rf1 := appleffi.CallFloat(_cosfSymbol, 1, &_args, 0x1)
	return math.Float32frombits(uint32(_rf1)), nil
}

// Cosf.
//
// It panics if cosf is unavailable at run time;
// use [TryCosf] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1532192-cosf
func Cosf(arg0 float32) float32 {
	result, callErr := TryCosf(arg0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _coshSymbol uintptr
var _coshErr error

// TryCosh is like [Cosh] but returns an error
// instead of panicking if cosh is unavailable at run time.
func TryCosh(arg0 float64) (float64, error) {
	if _coshSymbol == 0 {
		return 0.0, symbolCallError("cosh", "10.10", _coshErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float64bits(arg0))
	_, _rf1 := appleffi.CallFloat(_coshSymbol, 1, &_args, 0x1)
	return math.Float64frombits(uint64(_rf1)), nil
}

// Cosh.
//
// It panics if cosh is unavailable at run time;
// use [TryCosh] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557145-cosh
func Cosh(arg0 float64) float64 {
	result, callErr := TryCosh(arg0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _coshfSymbol uintptr
var _coshfErr error

// TryCoshf is like [Coshf] but returns an error
// instead of panicking if coshf is unavailable at run time.
func TryCoshf(arg0 float32) (float32, error) {
	if _coshfSymbol == 0 {
		return 0.0, symbolCallError("coshf", "10.10", _coshfErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float32bits(arg0))
	_, _rf1 := appleffi.CallFloat(_coshfSymbol, 1, &_args, 0x1)
	return math.Float32frombits(uint32(_rf1)), nil
}

// Coshf.
//
// It panics if coshf is unavailable at run time;
// use [TryCoshf] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557149-coshf
func Coshf(arg0 float32) float32 {
	result, callErr := TryCoshf(arg0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _coshlSymbol uintptr
var _coshlErr error

// TryCoshl is like [Coshl] but returns an error
// instead of panicking if coshl is unavailable at run time.
func TryCoshl(arg0 float64) (float64, error) {
	if _coshlSymbol == 0 {
		return 0.0, symbolCallError("coshl", "10.10", _coshlErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float64bits(arg0))
	_, _rf1 := appleffi.CallFloat(_coshlSymbol, 1, &_args, 0x1)
	return math.Float64frombits(uint64(_rf1)), nil
}

// Coshl.
//
// It panics if coshl is unavailable at run time;
// use [TryCoshl] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557214-coshl
func Coshl(arg0 float64) float64 {
	result, callErr := TryCoshl(arg0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _coslSymbol uintptr
var _coslErr error

// TryCosl is like [Cosl] but returns an error
// instead of panicking if cosl is unavailable at run time.
func TryCosl(arg0 float64) (float64, error) {
	if _coslSymbol == 0 {
		return 0.0, symbolCallError("cosl", "10.10", _coslErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float64bits(arg0))
	_, _rf1 := appleffi.CallFloat(_coslSymbol, 1, &_args, 0x1)
	return math.Float64frombits(uint64(_rf1)), nil
}

// Cosl.
//
// It panics if cosl is unavailable at run time;
// use [TryCosl] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557255-cosl
func Cosl(arg0 float64) float64 {
	result, callErr := TryCosl(arg0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _debug_control_port_for_pidSymbol uintptr
var _debug_control_port_for_pidErr error

// TryDebug_control_port_for_pid is like [Debug_control_port_for_pid] but returns an error
// instead of panicking if debug_control_port_for_pid is unavailable at run time.
func TryDebug_control_port_for_pid(target_tport Mach_port_name_t, pid int32, t *Mach_port_name_t) (Kern_return_t, error) {
	if _debug_control_port_for_pidSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("debug_control_port_for_pid", "", _debug_control_port_for_pidErr)
	}
	_r1 := appleffi.Call3(_debug_control_port_for_pidSymbol, uintptr(target_tport), uintptr(pid), uintptr(unsafe.Pointer(t)))
	return Kern_return_t(_r1), nil
}

// Debug_control_port_for_pid.
//
// It panics if debug_control_port_for_pid is unavailable at run time;
// use [TryDebug_control_port_for_pid] to get an error instead.
func Debug_control_port_for_pid(target_tport Mach_port_name_t, pid int32, t *Mach_port_name_t) Kern_return_t {
	result, callErr := TryDebug_control_port_for_pid(target_tport, pid, t)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _erfSymbol uintptr
var _erfErr error

// TryErf is like [Erf] but returns an error
// instead of panicking if erf is unavailable at run time.
func TryErf(arg0 float64) (float64, error) {
	if _erfSymbol == 0 {
		return 0.0, symbolCallError("erf", "10.10", _erfErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float64bits(arg0))
	_, _rf1 := appleffi.CallFloat(_erfSymbol, 1, &_args, 0x1)
	return math.Float64frombits(uint64(_rf1)), nil
}

// Erf.
//
// It panics if erf is unavailable at run time;
// use [TryErf] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557352-erf
func Erf(arg0 float64) float64 {
	result, callErr := TryErf(arg0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _erfcSymbol uintptr
var _erfcErr error

// TryErfc is like [Erfc] but returns an error
// instead of panicking if erfc is unavailable at run time.
func TryErfc(arg0 float64) (float64, error) {
	if _erfcSymbol == 0 {
		return 0.0, symbolCallError("erfc", "10.10", _erfcErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float64bits(arg0))
	_, _rf1 := appleffi.CallFloat(_erfcSymbol, 1, &_args, 0x1)
	return math.Float64frombits(uint64(_rf1)), nil
}

// Erfc.
//
// It panics if erfc is unavailable at run time;
// use [TryErfc] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557322-erfc
func Erfc(arg0 float64) float64 {
	result, callErr := TryErfc(arg0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _erfcfSymbol uintptr
var _erfcfErr error

// TryErfcf is like [Erfcf] but returns an error
// instead of panicking if erfcf is unavailable at run time.
func TryErfcf(arg0 float32) (float32, error) {
	if _erfcfSymbol == 0 {
		return 0.0, symbolCallError("erfcf", "10.10", _erfcfErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float32bits(arg0))
	_, _rf1 := appleffi.CallFloat(_erfcfSymbol, 1, &_args, 0x1)
	return math.Float32frombits(uint32(_rf1)), nil
}

// Erfcf.
//
// It panics if erfcf is unavailable at run time;
// use [TryErfcf] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557244-erfcf
func Erfcf(arg0 float32) float32 {
	result, callErr := TryErfcf(arg0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _erfclSymbol uintptr
var _erfclErr error

// TryErfcl is like [Erfcl] but returns an error
// instead of panicking if erfcl is unavailable at run time.
func TryErfcl(arg0 float64) (float64, error) {
	if _erfclSymbol == 0 {
		return 0.0, symbolCallError("erfcl", "10.10", _erfclErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float64bits(arg0))
	_, _rf1 := appleffi.CallFloat(_erfclSymbol, 1, &_args, 0x1)
	return math.Float64frombits(uint64(_rf1)), nil
}

// Erfcl.
//
// It panics if erfcl is unavailable at run time;
// use [TryErfcl] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557164-erfcl
func Erfcl(arg0 float64) float64 {
	result, callErr := TryErfcl(arg0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _erffSymbol uintptr
var _erffErr error

// TryErff is like [Erff] but returns an error
// instead of panicking if erff is unavailable at run time.
func TryErff(arg0 float32) (float32, error) {
	if _erffSymbol == 0 {
		return 0.0, symbolCallError("erff", "10.10", _erffErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float32bits(arg0))
	_, _rf1 := appleffi.CallFloat(_erffSymbol, 1, &_args, 0x1)
	return math.Float32frombits(uint32(_rf1)), nil
}

// Erff.
//
// It panics if erff is unavailable at run time;
// use [TryErff] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557366-erff
func Erff(arg0 float32) float32 {
	result, callErr := TryErff(arg0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _erflSymbol uintptr
var _erflErr error

// TryErfl is like [Erfl] but returns an error
// instead of panicking if erfl is unavailable at run time.
func TryErfl(arg0 float64) (float64, error) {
	if _erflSymbol == 0 {
		return 0.0, symbolCallError("erfl", "10.10", _erflErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float64bits(arg0))
	_, _rf1 := appleffi.CallFloat(_erflSymbol, 1, &_args, 0x1)
	return math.Float64frombits(uint64(_rf1)), nil
}

// Erfl.
//
// It panics if erfl is unavailable at run time;
// use [TryErfl] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557285-erfl
func Erfl(arg0 float64) float64 {
	result, callErr := TryErfl(arg0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _etap_trace_threadSymbol uintptr
var _etap_trace_threadErr error

// TryEtap_trace_thread is like [Etap_trace_thread] but returns an error
// instead of panicking if etap_trace_thread is unavailable at run time.
func TryEtap_trace_thread(target_act Thread_act_t, trace_status Boolean_t) (Kern_return_t, error) {
	if _etap_trace_threadSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("etap_trace_thread", "10.0", _etap_trace_threadErr)
	}
	_r1 := appleffi.Call2(_etap_trace_threadSymbol, uintptr(target_act), uintptr(trace_status))
	return Kern_return_t(_r1), nil
}

// Etap_trace_thread.
//
// It panics if etap_trace_thread is unavailable at run time;
// use [TryEtap_trace_thread] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1418858-etap_trace_thread
func Etap_trace_thread(target_act Thread_act_t, trace_status Boolean_t) Kern_return_t {
	result, callErr := TryEtap_trace_thread(target_act, trace_status)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _exc_serverSymbol uintptr
var _exc_serverErr error

// TryExc_server is like [Exc_server] but returns an error
// instead of panicking if exc_server is unavailable at run time.
func TryExc_server(InHeadP unsafe.Pointer, OutHeadP unsafe.Pointer) (Boolean_t, error) {
	if _exc_serverSymbol == 0 {
		return *new(Boolean_t), symbolCallError("exc_server", "10.0", _exc_serverErr)
	}
	_r1 := appleffi.Call2(_exc_serverSymbol, uintptr(InHeadP), uintptr(OutHeadP))
	return Boolean_t(_r1), nil
}

// Exc_server.
//
// It panics if exc_server is unavailable at run time;
// use [TryExc_server] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1537285-exc_server
func Exc_server(InHeadP unsafe.Pointer, OutHeadP unsafe.Pointer) Boolean_t {
	result, callErr := TryExc_server(InHeadP, OutHeadP)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _exc_server_routineSymbol uintptr
var _exc_server_routineErr error

// TryExc_server_routine is like [Exc_server_routine] but returns an error
// instead of panicking if exc_server_routine is unavailable at run time.
func TryExc_server_routine(InHeadP unsafe.Pointer) (Mig_routine_t, error) {
	if _exc_server_routineSymbol == 0 {
		return *new(Mig_routine_t), symbolCallError("exc_server_routine", "10.0", _exc_server_routineErr)
	}
	_r1 := appleffi.Call1(_exc_server_routineSymbol, uintptr(InHeadP))
	return Mig_routine_t(_r1), nil
}

// Exc_server_routine.
//
// It panics if exc_server_routine is unavailable at run time;
// use [TryExc_server_routine] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1537232-exc_server_routine
func Exc_server_routine(InHeadP unsafe.Pointer) Mig_routine_t {
	result, callErr := TryExc_server_routine(InHeadP)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _expSymbol uintptr
var _expErr error

// TryExp is like [Exp] but returns an error
// instead of panicking if exp is unavailable at run time.
func TryExp(arg0 float64) (float64, error) {
	if _expSymbol == 0 {
		return 0.0, symbolCallError("exp", "10.10", _expErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float64bits(arg0))
	_, _rf1 := appleffi.CallFloat(_expSymbol, 1, &_args, 0x1)
	return math.Float64frombits(uint64(_rf1)), nil
}

// Exp.
//
// It panics if exp is unavailable at run time;
// use [TryExp] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557217-exp
func Exp(arg0 float64) float64 {
	result, callErr := TryExp(arg0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _exp2Symbol uintptr
var _exp2Err error

// TryExp2 is like [Exp2] but returns an error
// instead of panicking if exp2 is unavailable at run time.
func TryExp2(arg0 float64) (float64, error) {
	if _exp2Symbol == 0 {
		return 0.0, symbolCallError("exp2", "10.10", _exp2Err)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float64bits(arg0))
	_, _rf1 := appleffi.CallFloat(_exp2Symbol, 1, &_args, 0x1)
	return math.Float64frombits(uint64(_rf1)), nil
}

// Exp2.
//
// It panics if exp2 is unavailable at run time;
// use [TryExp2] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557304-exp2
func Exp2(arg0 float64) float64 {
	result, callErr := TryExp2(arg0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _exp2fSymbol uintptr
var _exp2fErr error

// TryExp2f is like [Exp2f] but returns an error
// instead of panicking if exp2f is unavailable at run time.
func TryExp2f(arg0 float32) (float32, error) {
	if _exp2fSymbol == 0 {
		return 0.0, symbolCallError("exp2f", "10.10", _exp2fErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float32bits(arg0))
	_, _rf1 := appleffi.CallFloat(_exp2fSymbol, 1, &_args, 0x1)
	return math.Float32frombits(uint32(_rf1)), nil
}

// Exp2f.
//
// It panics if exp2f is unavailable at run time;
// use [TryExp2f] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557192-exp2f
func Exp2f(arg0 float32) float32 {
	result, callErr := TryExp2f(arg0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _exp2lSymbol uintptr
var _exp2lErr error

// TryExp2l is like [Exp2l] but returns an error
// instead of panicking if exp2l is unavailable at run time.
func TryExp2l(arg0 float64) (float64, error) {
	if _exp2lSymbol == 0 {
		return 0.0, symbolCallError("exp2l", "10.10", _exp2lErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float64bits(arg0))
	_, _rf1 := appleffi.CallFloat(_exp2lSymbol, 1, &_args, 0x1)
	return math.Float64frombits(uint64(_rf1)), nil
}

// Exp2l.
//
// It panics if exp2l is unavailable at run time;
// use [TryExp2l] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557194-exp2l
func Exp2l(arg0 float64) float64 {
	result, callErr := TryExp2l(arg0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _expfSymbol uintptr
var _expfErr error

// TryExpf is like [Expf] but returns an error
// instead of panicking if expf is unavailable at run time.
func TryExpf(arg0 float32) (float32, error) {
	if _expfSymbol == 0 {
		return 0.0, symbolCallError("expf", "10.9", _expfErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float32bits(arg0))
	_, _rf1 := appleffi.CallFloat(_expfSymbol, 1, &_args, 0x1)
	return math.Float32frombits(uint32(_rf1)), nil
}

// Expf.
//
// It panics if expf is unavailable at run time;
// use [TryExpf] to get an error instead.
//
// Introduced in macOS 10.9.
//
// See: https://developer.apple.com/documentation/kernel/1532210-expf
func Expf(arg0 float32) float32 {
	result, callErr := TryExpf(arg0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _explSymbol uintptr
var _explErr error

// TryExpl is like [Expl] but returns an error
// instead of panicking if expl is unavailable at run time.
func TryExpl(arg0 float64) (float64, error) {
	if _explSymbol == 0 {
		return 0.0, symbolCallError("expl", "10.10", _explErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float64bits(arg0))
	_, _rf1 := appleffi.CallFloat(_explSymbol, 1, &_args, 0x1)
	return math.Float64frombits(uint64(_rf1)), nil
}

// Expl.
//
// It panics if expl is unavailable at run time;
// use [TryExpl] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557224-expl
func Expl(arg0 float64) float64 {
	result, callErr := TryExpl(arg0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _expm1Symbol uintptr
var _expm1Err error

// TryExpm1 is like [Expm1] but returns an error
// instead of panicking if expm1 is unavailable at run time.
func TryExpm1(arg0 float64) (float64, error) {
	if _expm1Symbol == 0 {
		return 0.0, symbolCallError("expm1", "10.10", _expm1Err)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float64bits(arg0))
	_, _rf1 := appleffi.CallFloat(_expm1Symbol, 1, &_args, 0x1)
	return math.Float64frombits(uint64(_rf1)), nil
}

// Expm1.
//
// It panics if expm1 is unavailable at run time;
// use [TryExpm1] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557227-expm1
func Expm1(arg0 float64) float64 {
	result, callErr := TryExpm1(arg0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _expm1fSymbol uintptr
var _expm1fErr error

// TryExpm1f is like [Expm1f] but returns an error
// instead of panicking if expm1f is unavailable at run time.
func TryExpm1f(arg0 float32) (float32, error) {
	if _expm1fSymbol == 0 {
		return 0.0, symbolCallError("expm1f", "10.10", _expm1fErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float32bits(arg0))
	_, _rf1 := appleffi.CallFloat(_expm1fSymbol, 1, &_args, 0x1)
	return math.Float32frombits(uint32(_rf1)), nil
}

// Expm1f.
//
// It panics if expm1f is unavailable at run time;
// use [TryExpm1f] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557179-expm1f
func Expm1f(arg0 float32) float32 {
	result, callErr := TryExpm1f(arg0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _expm1lSymbol uintptr
var _expm1lErr error

// TryExpm1l is like [Expm1l] but returns an error
// instead of panicking if expm1l is unavailable at run time.
func TryExpm1l(arg0 float64) (float64, error) {
	if _expm1lSymbol == 0 {
		return 0.0, symbolCallError("expm1l", "10.10", _expm1lErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float64bits(arg0))
	_, _rf1 := appleffi.CallFloat(_expm1lSymbol, 1, &_args, 0x1)
	return math.Float64frombits(uint64(_rf1)), nil
}

// Expm1l.
//
// It panics if expm1l is unavailable at run time;
// use [TryExpm1l] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557178-expm1l
func Expm1l(arg0 float64) float64 {
	result, callErr := TryExpm1l(arg0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _fabsSymbol uintptr
var _fabsErr error

// TryFabs is like [Fabs] but returns an error
// instead of panicking if fabs is unavailable at run time.
func TryFabs(arg0 float64) (float64, error) {
	if _fabsSymbol == 0 {
		return 0.0, symbolCallError("fabs", "10.10", _fabsErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float64bits(arg0))
	_, _rf1 := appleffi.CallFloat(_fabsSymbol, 1, &_args, 0x1)
	return math.Float64frombits(uint64(_rf1)), nil
}

// Fabs.
//
// It panics if fabs is unavailable at run time;
// use [TryFabs] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557277-fabs
func Fabs(arg0 float64) float64 {
	result, callErr := TryFabs(arg0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _fabsfSymbol uintptr
var _fabsfErr error

// TryFabsf is like [Fabsf] but returns an error
// instead of panicking if fabsf is unavailable at run time.
func TryFabsf(arg0 float32) (float32, error) {
	if _fabsfSymbol == 0 {
		return 0.0, symbolCallError("fabsf", "10.10", _fabsfErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float32bits(arg0))
	_, _rf1 := appleffi.CallFloat(_fabsfSymbol, 1, &_args, 0x1)
	return math.Float32frombits(uint32(_rf1)), nil
}

// Fabsf.
//
// It panics if fabsf is unavailable at run time;
// use [TryFabsf] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557291-fabsf
func Fabsf(arg0 float32) float32 {
	result, callErr := TryFabsf(arg0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _fabslSymbol uintptr
var _fabslErr error

// TryFabsl is like [Fabsl] but returns an error
// instead of panicking if fabsl is unavailable at run time.
func TryFabsl(arg0 float64) (float64, error) {
	if _fabslSymbol == 0 {
		return 0.0, symbolCallError("fabsl", "10.10", _fabslErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float64bits(arg0))
	_, _rf1 := appleffi.CallFloat(_fabslSymbol, 1, &_args, 0x1)
	return math.Float64frombits(uint64(_rf1)), nil
}

// Fabsl.
//
// It panics if fabsl is unavailable at run time;
// use [TryFabsl] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557341-fabsl
func Fabsl(arg0 float64) float64 {
	result, callErr := TryFabsl(arg0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _fdimSymbol uintptr
var _fdimErr error

// TryFdim is like [Fdim] but returns an error
// instead of panicking if fdim is unavailable at run time.
func TryFdim(arg0 float64, arg1 float64) (float64, error) {
	if _fdimSymbol == 0 {
		return 0.0, symbolCallError("fdim", "10.10", _fdimErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float64bits(arg0))
	_args[1] = uintptr(math.Float64bits(arg1))
	_, _rf1 := appleffi.CallFloat(_fdimSymbol, 2, &_args, 0x3)
	return math.Float64frombits(uint64(_rf1)), nil
}

// Fdim.
//
// It panics if fdim is unavailable at run time;
// use [TryFdim] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557355-fdim
func Fdim(arg0 float64, arg1 float64) float64 {
	result, callErr := TryFdim(arg0, arg1)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _fdimfSymbol uintptr
var _fdimfErr error

// TryFdimf is like [Fdimf] but returns an error
// instead of panicking if fdimf is unavailable at run time.
func TryFdimf(arg0 float32, arg1 float32) (float32, error) {
	if _fdimfSymbol == 0 {
		return 0.0, symbolCallError("fdimf", "10.10", _fdimfErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float32bits(arg0))
	_args[1] = uintptr(math.Float32bits(arg1))
	_, _rf1 := appleffi.CallFloat(_fdimfSymbol, 2, &_args, 0x3)
	return math.Float32frombits(uint32(_rf1)), nil
}

// Fdimf.
//
// It panics if fdimf is unavailable at run time;
// use [TryFdimf] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557210-fdimf
func Fdimf(arg0 float32, arg1 float32) float32 {
	result, callErr := TryFdimf(arg0, arg1)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _fdimlSymbol uintptr
var _fdimlErr error

// TryFdiml is like [Fdiml] but returns an error
// instead of panicking if fdiml is unavailable at run time.
func TryFdiml(arg0 float64, arg1 float64) (float64, error) {
	if _fdimlSymbol == 0 {
		return 0.0, symbolCallError("fdiml", "10.10", _fdimlErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float64bits(arg0))
	_args[1] = uintptr(math.Float64bits(arg1))
	_, _rf1 := appleffi.CallFloat(_fdimlSymbol, 2, &_args, 0x3)
	return math.Float64frombits(uint64(_rf1)), nil
}

// Fdiml.
//
// It panics if fdiml is unavailable at run time;
// use [TryFdiml] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557241-fdiml
func Fdiml(arg0 float64, arg1 float64) float64 {
	result, callErr := TryFdiml(arg0, arg1)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _ffsSymbol uintptr
var _ffsErr error

// TryFfs is like [Ffs] but returns an error
// instead of panicking if ffs is unavailable at run time.
func TryFfs(arg0 int32) (int32, error) {
	if _ffsSymbol == 0 {
		return 0, symbolCallError("ffs", "10.0", _ffsErr)
	}
	_r1 := appleffi.Call1(_ffsSymbol, uintptr(arg0))
	return int32(_r1), nil
}

// Ffs.
//
// It panics if ffs is unavailable at run time;
// use [TryFfs] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1441046-ffs
func Ffs(arg0 int32) int32 {
	result, callErr := TryFfs(arg0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _ffsllSymbol uintptr
var _ffsllErr error

// TryFfsll is like [Ffsll] but returns an error
// instead of panicking if ffsll is unavailable at run time.
func TryFfsll(arg0 int64) (int32, error) {
	if _ffsllSymbol == 0 {
		return 0, symbolCallError("ffsll", "10.13", _ffsllErr)
	}
	_r1 := appleffi.Call1(_ffsllSymbol, uintptr(arg0))
	return int32(_r1), nil
}

// Ffsll.
//
// It panics if ffsll is unavailable at run time;
// use [TryFfsll] to get an error instead.
//
// Introduced in macOS 10.13.
//
// See: https://developer.apple.com/documentation/kernel/2869615-ffsll
func Ffsll(arg0 int64) int32 {
	result, callErr := TryFfsll(arg0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _floorSymbol uintptr
var _floorErr error

// TryFloor is like [Floor] but returns an error
// instead of panicking if floor is unavailable at run time.
func TryFloor(arg0 float64) (float64, error) {
	if _floorSymbol == 0 {
		return 0.0, symbolCallError("floor", "10.10", _floorErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float64bits(arg0))
	_, _rf1 := appleffi.CallFloat(_floorSymbol, 1, &_args, 0x1)
	return math.Float64frombits(uint64(_rf1)), nil
}

// Floor.
//
// It panics if floor is unavailable at run time;
// use [TryFloor] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557338-floor
func Floor(arg0 float64) float64 {
	result, callErr := TryFloor(arg0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _floorfSymbol uintptr
var _floorfErr error

// TryFloorf is like [Floorf] but returns an error
// instead of panicking if floorf is unavailable at run time.
func TryFloorf(arg0 float32) (float32, error) {
	if _floorfSymbol == 0 {
		return 0.0, symbolCallError("floorf", "10.10", _floorfErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float32bits(arg0))
	_, _rf1 := appleffi.CallFloat(_floorfSymbol, 1, &_args, 0x1)
	return math.Float32frombits(uint32(_rf1)), nil
}

// Floorf.
//
// It panics if floorf is unavailable at run time;
// use [TryFloorf] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557176-floorf
func Floorf(arg0 float32) float32 {
	result, callErr := TryFloorf(arg0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _floorlSymbol uintptr
var _floorlErr error

// TryFloorl is like [Floorl] but returns an error
// instead of panicking if floorl is unavailable at run time.
func TryFloorl(arg0 float64) (float64, error) {
	if _floorlSymbol == 0 {
		return 0.0, symbolCallError("floorl", "10.10", _floorlErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float64bits(arg0))
	_, _rf1 := appleffi.CallFloat(_floorlSymbol, 1, &_args, 0x1)
	return math.Float64frombits(uint64(_rf1)), nil
}

// Floorl.
//
// It panics if floorl is unavailable at run time;
// use [TryFloorl] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557330-floorl
func Floorl(arg0 float64) float64 {
	result, callErr := TryFloorl(arg0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _flsSymbol uintptr
var _flsErr error

// TryFls is like [Fls] but returns an error
// instead of panicking if fls is unavailable at run time.
func TryFls(arg0 int32) (int32, error) {
	if _flsSymbol == 0 {
		return 0, symbolCallError("fls", "10.13", _flsErr)
	}
	_r1 := appleffi.Call1(_flsSymbol, uintptr(arg0))
	return int32(_r1), nil
}

// Fls.
//
// It panics if fls is unavailable at run time;
// use [TryFls] to get an error instead.
//
// Introduced in macOS 10.13.
//
// See: https://developer.apple.com/documentation/kernel/2869617-fls
func Fls(arg0 int32) int32 {
	result, callErr := TryFls(arg0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _flsllSymbol uintptr
var _flsllErr error

// TryFlsll is like [Flsll] but returns an error
// instead of panicking if flsll is unavailable at run time.
func TryFlsll(arg0 int64) (int32, error) {
	if _flsllSymbol == 0 {
		return 0, symbolCallError("flsll", "10.13", _flsllErr)
	}
	_r1 := appleffi.Call1(_flsllSymbol, uintptr(arg0))
	return int32(_r1), nil
}

// Flsll.
//
// It panics if flsll is unavailable at run time;
// use [TryFlsll] to get an error instead.
//
// Introduced in macOS 10.13.
//
// See: https://developer.apple.com/documentation/kernel/2869614-flsll
func Flsll(arg0 int64) int32 {
	result, callErr := TryFlsll(arg0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _fmaSymbol uintptr
var _fmaErr error

// TryFma is like [Fma] but returns an error
// instead of panicking if fma is unavailable at run time.
func TryFma(arg0 float64, arg1 float64, arg2 float64) (float64, error) {
	if _fmaSymbol == 0 {
		return 0.0, symbolCallError("fma", "10.10", _fmaErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float64bits(arg0))
	_args[1] = uintptr(math.Float64bits(arg1))
	_args[2] = uintptr(math.Float64bits(arg2))
	_, _rf1 := appleffi.CallFloat(_fmaSymbol, 3, &_args, 0x7)
	return math.Float64frombits(uint64(_rf1)), nil
}

// Fma.
//
// It panics if fma is unavailable at run time;
// use [TryFma] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557233-fma
func Fma(arg0 float64, arg1 float64, arg2 float64) float64 {
	result, callErr := TryFma(arg0, arg1, arg2)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _fmafSymbol uintptr
var _fmafErr error

// TryFmaf is like [Fmaf] but returns an error
// instead of panicking if fmaf is unavailable at run time.
func TryFmaf(arg0 float32, arg1 float32, arg2 float32) (float32, error) {
	if _fmafSymbol == 0 {
		return 0.0, symbolCallError("fmaf", "10.10", _fmafErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float32bits(arg0))
	_args[1] = uintptr(math.Float32bits(arg1))
	_args[2] = uintptr(math.Float32bits(arg2))
	_, _rf1 := appleffi.CallFloat(_fmafSymbol, 3, &_args, 0x7)
	return math.Float32frombits(uint32(_rf1)), nil
}

// Fmaf.
//
// It panics if fmaf is unavailable at run time;
// use [TryFmaf] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557358-fmaf
func Fmaf(arg0 float32, arg1 float32, arg2 float32) float32 {
	result, callErr := TryFmaf(arg0, arg1, arg2)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _fmalSymbol uintptr
var _fmalErr error

// TryFmal is like [Fmal] but returns an error
// instead of panicking if fmal is unavailable at run time.
func TryFmal(arg0 float64, arg1 float64, arg2 float64) (float64, error) {
	if _fmalSymbol == 0 {
		return 0.0, symbolCallError("fmal", "10.10", _fmalErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float64bits(arg0))
	_args[1] = uintptr(math.Float64bits(arg1))
	_args[2] = uintptr(math.Float64bits(arg2))
	_, _rf1 := appleffi.CallFloat(_fmalSymbol, 3, &_args, 0x7)
	return math.Float64frombits(uint64(_rf1)), nil
}

// Fmal.
//
// It panics if fmal is unavailable at run time;
// use [TryFmal] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557206-fmal
func Fmal(arg0 float64, arg1 float64, arg2 float64) float64 {
	result, callErr := TryFmal(arg0, arg1, arg2)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _fmaxSymbol uintptr
var _fmaxErr error

// TryFmax is like [Fmax] but returns an error
// instead of panicking if fmax is unavailable at run time.
func TryFmax(arg0 float64, arg1 float64) (float64, error) {
	if _fmaxSymbol == 0 {
		return 0.0, symbolCallError("fmax", "10.10", _fmaxErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float64bits(arg0))
	_args[1] = uintptr(math.Float64bits(arg1))
	_, _rf1 := appleffi.CallFloat(_fmaxSymbol, 2, &_args, 0x3)
	return math.Float64frombits(uint64(_rf1)), nil
}

// Fmax.
//
// It panics if fmax is unavailable at run time;
// use [TryFmax] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557201-fmax
func Fmax(arg0 float64, arg1 float64) float64 {
	result, callErr := TryFmax(arg0, arg1)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _fmaxfSymbol uintptr
var _fmaxfErr error

// TryFmaxf is like [Fmaxf] but returns an error
// instead of panicking if fmaxf is unavailable at run time.
func TryFmaxf(arg0 float32, arg1 float32) (float32, error) {
	if _fmaxfSymbol == 0 {
		return 0.0, symbolCallError("fmaxf", "10.10", _fmaxfErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float32bits(arg0))
	_args[1] = uintptr(math.Float32bits(arg1))
	_, _rf1 := appleffi.CallFloat(_fmaxfSymbol, 2, &_args, 0x3)
	return math.Float32frombits(uint32(_rf1)), nil
}

// Fmaxf.
//
// It panics if fmaxf is unavailable at run time;
// use [TryFmaxf] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557268-fmaxf
func Fmaxf(arg0 float32, arg1 float32) float32 {
	result, callErr := TryFmaxf(arg0, arg1)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _fmaxlSymbol uintptr
var _fmaxlErr error

// TryFmaxl is like [Fmaxl] but returns an error
// instead of panicking if fmaxl is unavailable at run time.
func TryFmaxl(arg0 float64, arg1 float64) (float64, error) {
	if _fmaxlSymbol == 0 {
		return 0.0, symbolCallError("fmaxl", "10.10", _fmaxlErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float64bits(arg0))
	_args[1] = uintptr(math.Float64bits(arg1))
	_, _rf1 := appleffi.CallFloat(_fmaxlSymbol, 2, &_args, 0x3)
	return math.Float64frombits(uint64(_rf1)), nil
}

// Fmaxl.
//
// It panics if fmaxl is unavailable at run time;
// use [TryFmaxl] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557200-fmaxl
func Fmaxl(arg0 float64, arg1 float64) float64 {
	result, callErr := TryFmaxl(arg0, arg1)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _fminSymbol uintptr
var _fminErr error

// TryFmin is like [Fmin] but returns an error
// instead of panicking if fmin is unavailable at run time.
func TryFmin(arg0 float64, arg1 float64) (float64, error) {
	if _fminSymbol == 0 {
		return 0.0, symbolCallError("fmin", "10.10", _fminErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float64bits(arg0))
	_args[1] = uintptr(math.Float64bits(arg1))
	_, _rf1 := appleffi.CallFloat(_fminSymbol, 2, &_args, 0x3)
	return math.Float64frombits(uint64(_rf1)), nil
}

// Fmin.
//
// It panics if fmin is unavailable at run time;
// use [TryFmin] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557189-fmin
func Fmin(arg0 float64, arg1 float64) float64 {
	result, callErr := TryFmin(arg0, arg1)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _fminfSymbol uintptr
var _fminfErr error

// TryFminf is like [Fminf] but returns an error
// instead of panicking if fminf is unavailable at run time.
func TryFminf(arg0 float32, arg1 float32) (float32, error) {
	if _fminfSymbol == 0 {
		return 0.0, symbolCallError("fminf", "10.10", _fminfErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float32bits(arg0))
	_args[1] = uintptr(math.Float32bits(arg1))
	_, _rf1 := appleffi.CallFloat(_fminfSymbol, 2, &_args, 0x3)
	return math.Float32frombits(uint32(_rf1)), nil
}

// Fminf.
//
// It panics if fminf is unavailable at run time;
// use [TryFminf] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557340-fminf
func Fminf(arg0 float32, arg1 float32) float32 {
	result, callErr := TryFminf(arg0, arg1)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _fminlSymbol uintptr
var _fminlErr error

// TryFminl is like [Fminl] but returns an error
// instead of panicking if fminl is unavailable at run time.
func TryFminl(arg0 float64, arg1 float64) (float64, error) {
	if _fminlSymbol == 0 {
		return 0.0, symbolCallError("fminl", "10.10", _fminlErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float64bits(arg0))
	_args[1] = uintptr(math.Float64bits(arg1))
	_, _rf1 := appleffi.CallFloat(_fminlSymbol, 2, &_args, 0x3)
	return math.Float64frombits(uint64(_rf1)), nil
}

// Fminl.
//
// It panics if fminl is unavailable at run time;
// use [TryFminl] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557215-fminl
func Fminl(arg0 float64, arg1 float64) float64 {
	result, callErr := TryFminl(arg0, arg1)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _fmodSymbol uintptr
var _fmodErr error

// TryFmod is like [Fmod] but returns an error
// instead of panicking if fmod is unavailable at run time.
func TryFmod(arg0 float64, arg1 float64) (float64, error) {
	if _fmodSymbol == 0 {
		return 0.0, symbolCallError("fmod", "10.10", _fmodErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float64bits(arg0))
	_args[1] = uintptr(math.Float64bits(arg1))
	_, _rf1 := appleffi.CallFloat(_fmodSymbol, 2, &_args, 0x3)
	return math.Float64frombits(uint64(_rf1)), nil
}

// Fmod.
//
// It panics if fmod is unavailable at run time;
// use [TryFmod] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557253-fmod
func Fmod(arg0 float64, arg1 float64) float64 {
	result, callErr := TryFmod(arg0, arg1)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _fmodfSymbol uintptr
var _fmodfErr error

// TryFmodf is like [Fmodf] but returns an error
// instead of panicking if fmodf is unavailable at run time.
func TryFmodf(arg0 float32, arg1 float32) (float32, error) {
	if _fmodfSymbol == 0 {
		return 0.0, symbolCallError("fmodf", "10.10", _fmodfErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float32bits(arg0))
	_args[1] = uintptr(math.Float32bits(arg1))
	_, _rf1 := appleffi.CallFloat(_fmodfSymbol, 2, &_args, 0x3)
	return math.Float32frombits(uint32(_rf1)), nil
}

// Fmodf.
//
// It panics if fmodf is unavailable at run time;
// use [TryFmodf] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557354-fmodf
func Fmodf(arg0 float32, arg1 float32) float32 {
	result, callErr := TryFmodf(arg0, arg1)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _fmodlSymbol uintptr
var _fmodlErr error

// TryFmodl is like [Fmodl] but returns an error
// instead of panicking if fmodl is unavailable at run time.
func TryFmodl(arg0 float64, arg1 float64) (float64, error) {
	if _fmodlSymbol == 0 {
		return 0.0, symbolCallError("fmodl", "10.10", _fmodlErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float64bits(arg0))
	_args[1] = uintptr(math.Float64bits(arg1))
	_, _rf1 := appleffi.CallFloat(_fmodlSymbol, 2, &_args, 0x3)
	return math.Float64frombits(uint64(_rf1)), nil
}

// Fmodl.
//
// It panics if fmodl is unavailable at run time;
// use [TryFmodl] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557237-fmodl
func Fmodl(arg0 float64, arg1 float64) float64 {
	result, callErr := TryFmodl(arg0, arg1)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _frexpSymbol uintptr
var _frexpErr error

// TryFrexp is like [Frexp] but returns an error
// instead of panicking if frexp is unavailable at run time.
func TryFrexp(arg0 float64, arg1 *int32) (float64, error) {
	if _frexpSymbol == 0 {
		return 0.0, symbolCallError("frexp", "10.10", _frexpErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	var _pinner runtime.Pinner
	defer _pinner.Unpin()
	if arg1 != nil {
		_pinner.Pin(arg1)
	}
	_args[0] = uintptr(math.Float64bits(arg0))
	_args[1] = uintptr(unsafe.Pointer(arg1))
	_, _rf1 := appleffi.CallFloat(_frexpSymbol, 2, &_args, 0x1)
	return math.Float64frombits(uint64(_rf1)), nil
}

// Frexp.
//
// It panics if frexp is unavailable at run time;
// use [TryFrexp] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557221-frexp
func Frexp(arg0 float64, arg1 *int32) float64 {
	result, callErr := TryFrexp(arg0, arg1)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _frexpfSymbol uintptr
var _frexpfErr error

// TryFrexpf is like [Frexpf] but returns an error
// instead of panicking if frexpf is unavailable at run time.
func TryFrexpf(arg0 float32, arg1 *int32) (float32, error) {
	if _frexpfSymbol == 0 {
		return 0.0, symbolCallError("frexpf", "10.10", _frexpfErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	var _pinner runtime.Pinner
	defer _pinner.Unpin()
	if arg1 != nil {
		_pinner.Pin(arg1)
	}
	_args[0] = uintptr(math.Float32bits(arg0))
	_args[1] = uintptr(unsafe.Pointer(arg1))
	_, _rf1 := appleffi.CallFloat(_frexpfSymbol, 2, &_args, 0x1)
	return math.Float32frombits(uint32(_rf1)), nil
}

// Frexpf.
//
// It panics if frexpf is unavailable at run time;
// use [TryFrexpf] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557321-frexpf
func Frexpf(arg0 float32, arg1 *int32) float32 {
	result, callErr := TryFrexpf(arg0, arg1)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _frexplSymbol uintptr
var _frexplErr error

// TryFrexpl is like [Frexpl] but returns an error
// instead of panicking if frexpl is unavailable at run time.
func TryFrexpl(arg0 float64, arg1 *int32) (float64, error) {
	if _frexplSymbol == 0 {
		return 0.0, symbolCallError("frexpl", "10.10", _frexplErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	var _pinner runtime.Pinner
	defer _pinner.Unpin()
	if arg1 != nil {
		_pinner.Pin(arg1)
	}
	_args[0] = uintptr(math.Float64bits(arg0))
	_args[1] = uintptr(unsafe.Pointer(arg1))
	_, _rf1 := appleffi.CallFloat(_frexplSymbol, 2, &_args, 0x1)
	return math.Float64frombits(uint64(_rf1)), nil
}

// Frexpl.
//
// It panics if frexpl is unavailable at run time;
// use [TryFrexpl] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557175-frexpl
func Frexpl(arg0 float64, arg1 *int32) float64 {
	result, callErr := TryFrexpl(arg0, arg1)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _host_create_mach_voucher func(host Host_t, recipes Mach_voucher_attr_raw_recipe_array_t, recipesCnt Mach_msg_type_number_t, voucher *Ipc_voucher_t) Kern_return_t
var _host_create_mach_voucherErr error

// TryHost_create_mach_voucher is like [Host_create_mach_voucher] but returns an error
// instead of panicking if host_create_mach_voucher is unavailable at run time.
func TryHost_create_mach_voucher(host Host_t, recipes Mach_voucher_attr_raw_recipe_array_t, recipesCnt Mach_msg_type_number_t, voucher *Ipc_voucher_t) (Kern_return_t, error) {
	if _host_create_mach_voucher == nil {
		return *new(Kern_return_t), symbolCallError("host_create_mach_voucher", "10.10", _host_create_mach_voucherErr)
	}
	return _host_create_mach_voucher(host, recipes, recipesCnt, voucher), nil
}

// Host_create_mach_voucher.
//
// It panics if host_create_mach_voucher is unavailable at run time;
// use [TryHost_create_mach_voucher] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1502476-host_create_mach_voucher
func Host_create_mach_voucher(host Host_t, recipes Mach_voucher_attr_raw_recipe_array_t, recipesCnt Mach_msg_type_number_t, voucher *Ipc_voucher_t) Kern_return_t {
	result, callErr := TryHost_create_mach_voucher(host, recipes, recipesCnt, voucher)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _host_create_mach_voucher_trap func(host Mach_port_name_t, recipes Mach_voucher_attr_raw_recipe_array_t, recipes_size int32, voucher *Mach_port_name_t) Kern_return_t
var _host_create_mach_voucher_trapErr error

// TryHost_create_mach_voucher_trap is like [Host_create_mach_voucher_trap] but returns an error
// instead of panicking if host_create_mach_voucher_trap is unavailable at run time.
func TryHost_create_mach_voucher_trap(host Mach_port_name_t, recipes Mach_voucher_attr_raw_recipe_array_t, recipes_size int32, voucher *Mach_port_name_t) (Kern_return_t, error) {
	if _host_create_mach_voucher_trap == nil {
		return *new(Kern_return_t), symbolCallError("host_create_mach_voucher_trap", "", _host_create_mach_voucher_trapErr)
	}
	return _host_create_mach_voucher_trap(host, recipes, recipes_size, voucher), nil
}

// Host_create_mach_voucher_trap.
//
// It panics if host_create_mach_voucher_trap is unavailable at run time;
// use [TryHost_create_mach_voucher_trap] to get an error instead.
func Host_create_mach_voucher_trap(host Mach_port_name_t, recipes Mach_voucher_attr_raw_recipe_array_t, recipes_size int32, voucher *Mach_port_name_t) Kern_return_t {
	result, callErr := TryHost_create_mach_voucher_trap(host, recipes, recipes_size, voucher)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _host_default_memory_managerSymbol uintptr
var _host_default_memory_managerErr error

// TryHost_default_memory_manager is like [Host_default_memory_manager] but returns an error
// instead of panicking if host_default_memory_manager is unavailable at run time.
func TryHost_default_memory_manager(host_priv Host_priv_t, default_manager *Memory_object_default_t, cluster_size Memory_object_cluster_size_t) (Kern_return_t, error) {
	if _host_default_memory_managerSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("host_default_memory_manager", "10.0", _host_default_memory_managerErr)
	}
	_r1 := appleffi.Call3(_host_default_memory_managerSymbol, uintptr(host_priv), uintptr(unsafe.Pointer(default_manager)), uintptr(cluster_size))
	return Kern_return_t(_r1), nil
}

// Host_default_memory_manager.
//
// It panics if host_default_memory_manager is unavailable at run time;
// use [TryHost_default_memory_manager] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1588899-host_default_memory_manager
func Host_default_memory_manager(host_priv Host_priv_t, default_manager *Memory_object_default_t, cluster_size Memory_object_cluster_size_t) Kern_return_t {
	result, callErr := TryHost_default_memory_manager(host_priv, default_manager, cluster_size)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _host_get_UNDServerSymbol uintptr
var _host_get_UNDServerErr error

// TryHost_get_UNDServer is like [Host_get_UNDServer] but returns an error
// instead of panicking if host_get_UNDServer is unavailable at run time.
func TryHost_get_UNDServer(host Host_priv_t, server *UNDServerRef) (Kern_return_t, error) {
	if _host_get_UNDServerSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("host_get_UNDServer", "10.0", _host_get_UNDServerErr)
	}
	_r1 := appleffi.Call2(_host_get_UNDServerSymbol, uintptr(host), uintptr(unsafe.Pointer(server)))
	return Kern_return_t(_r1), nil
}

// Host_get_UNDServer.
//
// It panics if host_get_UNDServer is unavailable at run time;
// use [TryHost_get_UNDServer] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1588902-host_get_undserver
func Host_get_UNDServer(host Host_priv_t, server *UNDServerRef) Kern_return_t {
	result, callErr := TryHost_get_UNDServer(host, server)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _host_get_boot_infoSymbol uintptr
var _host_get_boot_infoErr error

// TryHost_get_boot_info is like [Host_get_boot_info] but returns an error
// instead of panicking if host_get_boot_info is unavailable at run time.
func TryHost_get_boot_info(host_priv Host_priv_t, boot_info uintptr) (Kern_return_t, error) {
	if _host_get_boot_infoSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("host_get_boot_info", "10.0", _host_get_boot_infoErr)
	}
	_r1 := appleffi.Call2(_host_get_boot_infoSymbol, uintptr(host_priv), boot_info)
	return Kern_return_t(_r1), nil
}

// Host_get_boot_info.
//
// It panics if host_get_boot_info is unavailable at run time;
// use [TryHost_get_boot_info] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1588870-host_get_boot_info
func Host_get_boot_info(host_priv Host_priv_t, boot_info uintptr) Kern_return_t {
	result, callErr := TryHost_get_boot_info(host_priv, boot_info)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _host_get_clock_controlSymbol uintptr
var _host_get_clock_controlErr error

// TryHost_get_clock_control is like [Host_get_clock_control] but returns an error
// instead of panicking if host_get_clock_control is unavailable at run time.
func TryHost_get_clock_control(host_priv Host_priv_t, clock_id Clock_id_t, clock_ctrl *Clock_ctrl_t) (Kern_return_t, error) {
	if _host_get_clock_controlSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("host_get_clock_control", "10.0", _host_get_clock_controlErr)
	}
	_r1 := appleffi.Call3(_host_get_clock_controlSymbol, uintptr(host_priv), uintptr(clock_id), uintptr(unsafe.Pointer(clock_ctrl)))
	return Kern_return_t(_r1), nil
}

// Host_get_clock_control.
//
// It panics if host_get_clock_control is unavailable at run time;
// use [TryHost_get_clock_control] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1588791-host_get_clock_control
func Host_get_clock_control(host_priv Host_priv_t, clock_id Clock_id_t, clock_ctrl *Clock_ctrl_t) Kern_return_t {
	result, callErr := TryHost_get_clock_control(host_priv, clock_id, clock_ctrl)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _host_get_clock_serviceSymbol uintptr
var _host_get_clock_serviceErr error

// TryHost_get_clock_service is like [Host_get_clock_service] but returns an error
// instead of panicking if host_get_clock_service is unavailable at run time.
func TryHost_get_clock_service(host Host_t, clock_id Clock_id_t, clock_serv *Clock_serv_t) (Kern_return_t, error) {
	if _host_get_clock_serviceSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("host_get_clock_service", "10.0", _host_get_clock_serviceErr)
	}
	_r1 := appleffi.Call3(_host_get_clock_serviceSymbol, uintptr(host), uintptr(clock_id), uintptr(unsafe.Pointer(clock_serv)))
	return Kern_return_t(_r1), nil
}

// Host_get_clock_service.
//
// It panics if host_get_clock_service is unavailable at run time;
// use [TryHost_get_clock_service] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1502796-host_get_clock_service
func Host_get_clock_service(host Host_t, clock_id Clock_id_t, clock_serv *Clock_serv_t) Kern_return_t {
	result, callErr := TryHost_get_clock_service(host, clock_id, clock_serv)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _host_get_exception_portsSymbol uintptr
var _host_get_exception_portsErr error

// TryHost_get_exception_ports is like [Host_get_exception_ports] but returns an error
// instead of panicking if host_get_exception_ports is unavailable at run time.
func TryHost_get_exception_ports(host_priv Host_priv_t, exception_mask Exception_mask_t, masks Exception_mask_array_t, masksCnt *Mach_msg_type_number_t, old_handlers Exception_handler_array_t, old_behaviors Exception_behavior_array_t, old_flavors Exception_flavor_array_t) (Kern_return_t, error) {
	if _host_get_exception_portsSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("host_get_exception_ports", "10.0", _host_get_exception_portsErr)
	}
	_r1 := appleffi.Call7(_host_get_exception_portsSymbol, uintptr(host_priv), uintptr(exception_mask), uintptr(unsafe.Pointer(masks)), uintptr(unsafe.Pointer(masksCnt)), uintptr(unsafe.Pointer(old_handlers)), uintptr(unsafe.Pointer(old_behaviors)), uintptr(unsafe.Pointer(old_flavors)))
	return Kern_return_t(_r1), nil
}

// Host_get_exception_ports.
//
// It panics if host_get_exception_ports is unavailable at run time;
// use [TryHost_get_exception_ports] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1588769-host_get_exception_ports
func Host_get_exception_ports(host_priv Host_priv_t, exception_mask Exception_mask_t, masks Exception_mask_array_t, masksCnt *Mach_msg_type_number_t, old_handlers Exception_handler_array_t, old_behaviors Exception_behavior_array_t, old_flavors Exception_flavor_array_t) Kern_return_t {
	result, callErr := TryHost_get_exception_ports(host_priv, exception_mask, masks, masksCnt, old_handlers, old_behaviors, old_flavors)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _host_get_io_mainSymbol uintptr
var _host_get_io_mainErr error

// TryHost_get_io_main is like [Host_get_io_main] but returns an error
// instead of panicking if host_get_io_main is unavailable at run time.
func TryHost_get_io_main(host Host_t, io_main *Io_main_t) (Kern_return_t, error) {
	if _host_get_io_mainSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("host_get_io_main", "13.0", _host_get_io_mainErr)
	}
	_r1 := appleffi.Call2(_host_get_io_mainSymbol, uintptr(host), uintptr(unsafe.Pointer(io_main)))
	return Kern_return_t(_r1), nil
}

// Host_get_io_main.
//
// It panics if host_get_io_main is unavailable at run time;
// use [TryHost_get_io_main] to get an error instead.
//
// Introduced in macOS 13.0.
//
// See: https://developer.apple.com/documentation/kernel/4013522-host_get_io_main
func Host_get_io_main(host Host_t, io_main *Io_main_t) Kern_return_t {
	result, callErr := TryHost_get_io_main(host, io_main)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _host_get_special_portSymbol uintptr
var _host_get_special_portErr error

// TryHost_get_special_port is like [Host_get_special_port] but returns an error
// instead of panicking if host_get_special_port is unavailable at run time.
func TryHost_get_special_port(host_priv Host_priv_t, node int32, which int32, port *uint32) (Kern_return_t, error) {
	if _host_get_special_portSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("host_get_special_port", "10.0", _host_get_special_portErr)
	}
	_r1 := appleffi.Call4(_host_get_special_portSymbol, uintptr(host_priv), uintptr(node), uintptr(which), uintptr(unsafe.Pointer(port)))
	return Kern_return_t(_r1), nil
}

// Host_get_special_port.
//
// It panics if host_get_special_port is unavailable at run time;
// use [TryHost_get_special_port] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1589013-host_get_special_port
func Host_get_special_port(host_priv Host_priv_t, node int32, which int32, port *uint32) Kern_return_t {
	result, callErr := TryHost_get_special_port(host_priv, node, which, port)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _host_infoSymbol uintptr
var _host_infoErr error

// TryHost_info is like [Host_info] but returns an error
// instead of panicking if host_info is unavailable at run time.
func TryHost_info(host Host_t, flavor Host_flavor_t, host_info_out Host_info_t, host_info_outCnt *Mach_msg_type_number_t) (Kern_return_t, error) {
	if _host_infoSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("host_info", "10.0", _host_infoErr)
	}
	_r1 := appleffi.Call4(_host_infoSymbol, uintptr(host), uintptr(flavor), uintptr(unsafe.Pointer(host_info_out)), uintptr(unsafe.Pointer(host_info_outCnt)))
	return Kern_return_t(_r1), nil
}

// Host_info.
//
// It panics if host_info is unavailable at run time;
// use [TryHost_info] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1502514-host_info
func Host_info(host Host_t, flavor Host_flavor_t, host_info_out Host_info_t, host_info_outCnt *Mach_msg_type_number_t) Kern_return_t {
	result, callErr := TryHost_info(host, flavor, host_info_out, host_info_outCnt)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _host_kernel_versionSymbol uintptr
var _host_kernel_versionErr error

// TryHost_kernel_version is like [Host_kernel_version] but returns an error
// instead of panicking if host_kernel_version is unavailable at run time.
func TryHost_kernel_version(host Host_t, kernel_version uintptr) (Kern_return_t, error) {
	if _host_kernel_versionSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("host_kernel_version", "10.0", _host_kernel_versionErr)
	}
	_r1 := appleffi.Call2(_host_kernel_versionSymbol, uintptr(host), kernel_version)
	return Kern_return_t(_r1), nil
}

// Host_kernel_version.
//
// It panics if host_kernel_version is unavailable at run time;
// use [TryHost_kernel_version] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1502557-host_kernel_version
func Host_kernel_version(host Host_t, kernel_version uintptr) Kern_return_t {
	result, callErr := TryHost_kernel_version(host, kernel_version)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _host_lockgroup_infoSymbol uintptr
var _host_lockgroup_infoErr error

// TryHost_lockgroup_info is like [Host_lockgroup_info] but returns an error
// instead of panicking if host_lockgroup_info is unavailable at run time.
func TryHost_lockgroup_info(host Host_t, lockgroup_info *Lockgroup_info_array_t, lockgroup_infoCnt *Mach_msg_type_number_t) (Kern_return_t, error) {
	if _host_lockgroup_infoSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("host_lockgroup_info", "10.4", _host_lockgroup_infoErr)
	}
	_r1 := appleffi.Call3(_host_lockgroup_infoSymbol, uintptr(host), uintptr(unsafe.Pointer(lockgroup_info)), uintptr(unsafe.Pointer(lockgroup_infoCnt)))
	return Kern_return_t(_r1), nil
}

// Host_lockgroup_info.
//
// It panics if host_lockgroup_info is unavailable at run time;
// use [TryHost_lockgroup_info] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/kernel/1502519-host_lockgroup_info
func Host_lockgroup_info(host Host_t, lockgroup_info *Lockgroup_info_array_t, lockgroup_infoCnt *Mach_msg_type_number_t) Kern_return_t {
	result, callErr := TryHost_lockgroup_info(host, lockgroup_info, lockgroup_infoCnt)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _host_page_sizeSymbol uintptr
var _host_page_sizeErr error

// TryHost_page_size is like [Host_page_size] but returns an error
// instead of panicking if host_page_size is unavailable at run time.
func TryHost_page_size(host Host_t, out_page_size *Vm_size_t) (Kern_return_t, error) {
	if _host_page_sizeSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("host_page_size", "10.0", _host_page_sizeErr)
	}
	if out_page_size == nil {
		_r1 := appleffi.Call2(_host_page_sizeSymbol, uintptr(host), 0)
		return Kern_return_t(_r1), nil
	}
	_r1, _out := appleffi.CallOut2(_host_page_sizeSymbol, uintptr(host))
	if _r1 == 0 || _out != 0 {
		*out_page_size = Vm_size_t(_out)
	}
	return Kern_return_t(_r1), nil
}

// Host_page_size.
//
// It panics if host_page_size is unavailable at run time;
// use [TryHost_page_size] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1502512-host_page_size
func Host_page_size(host Host_t, out_page_size *Vm_size_t) Kern_return_t {
	result, callErr := TryHost_page_size(host, out_page_size)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _host_priv_statisticsSymbol uintptr
var _host_priv_statisticsErr error

// TryHost_priv_statistics is like [Host_priv_statistics] but returns an error
// instead of panicking if host_priv_statistics is unavailable at run time.
func TryHost_priv_statistics(host_priv Host_priv_t, flavor Host_flavor_t, host_info_out Host_info_t, host_info_outCnt *Mach_msg_type_number_t) (Kern_return_t, error) {
	if _host_priv_statisticsSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("host_priv_statistics", "10.0", _host_priv_statisticsErr)
	}
	_r1 := appleffi.Call4(_host_priv_statisticsSymbol, uintptr(host_priv), uintptr(flavor), uintptr(unsafe.Pointer(host_info_out)), uintptr(unsafe.Pointer(host_info_outCnt)))
	return Kern_return_t(_r1), nil
}

// Host_priv_statistics.
//
// It panics if host_priv_statistics is unavailable at run time;
// use [TryHost_priv_statistics] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1588923-host_priv_statistics
func Host_priv_statistics(host_priv Host_priv_t, flavor Host_flavor_t, host_info_out Host_info_t, host_info_outCnt *Mach_msg_type_number_t) Kern_return_t {
	result, callErr := TryHost_priv_statistics(host_priv, flavor, host_info_out, host_info_outCnt)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _host_processor_infoSymbol uintptr
var _host_processor_infoErr error

// TryHost_processor_info is like [Host_processor_info] but returns an error
// instead of panicking if host_processor_info is unavailable at run time.
func TryHost_processor_info(host Host_t, flavor Processor_flavor_t, out_processor_count *Natural_t, out_processor_info *Processor_info_array_t, out_processor_infoCnt *Mach_msg_type_number_t) (Kern_return_t, error) {
	if _host_processor_infoSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("host_processor_info", "10.0", _host_processor_infoErr)
	}
	_r1 := appleffi.Call5(_host_processor_infoSymbol, uintptr(host), uintptr(flavor), uintptr(unsafe.Pointer(out_processor_count)), uintptr(unsafe.Pointer(out_processor_info)), uintptr(unsafe.Pointer(out_processor_infoCnt)))
	return Kern_return_t(_r1), nil
}

// Host_processor_info.
//
// It panics if host_processor_info is unavailable at run time;
// use [TryHost_processor_info] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1502854-host_processor_info
func Host_processor_info(host Host_t, flavor Processor_flavor_t, out_processor_count *Natural_t, out_processor_info *Processor_info_array_t, out_processor_infoCnt *Mach_msg_type_number_t) Kern_return_t {
	result, callErr := TryHost_processor_info(host, flavor, out_processor_count, out_processor_info, out_processor_infoCnt)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _host_processor_set_privSymbol uintptr
var _host_processor_set_privErr error

// TryHost_processor_set_priv is like [Host_processor_set_priv] but returns an error
// instead of panicking if host_processor_set_priv is unavailable at run time.
func TryHost_processor_set_priv(host_priv Host_priv_t, set_name Processor_set_name_t, set *Processor_set_t) (Kern_return_t, error) {
	if _host_processor_set_privSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("host_processor_set_priv", "10.0", _host_processor_set_privErr)
	}
	_r1 := appleffi.Call3(_host_processor_set_privSymbol, uintptr(host_priv), uintptr(set_name), uintptr(unsafe.Pointer(set)))
	return Kern_return_t(_r1), nil
}

// Host_processor_set_priv.
//
// It panics if host_processor_set_priv is unavailable at run time;
// use [TryHost_processor_set_priv] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1588828-host_processor_set_priv
func Host_processor_set_priv(host_priv Host_priv_t, set_name Processor_set_name_t, set *Processor_set_t) Kern_return_t {
	result, callErr := TryHost_processor_set_priv(host_priv, set_name, set)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _host_processor_setsSymbol uintptr
var _host_processor_setsErr error

// TryHost_processor_sets is like [Host_processor_sets] but returns an error
// instead of panicking if host_processor_sets is unavailable at run time.
func TryHost_processor_sets(host_priv Host_priv_t, processor_sets *Processor_set_name_array_t, processor_setsCnt *Mach_msg_type_number_t) (Kern_return_t, error) {
	if _host_processor_setsSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("host_processor_sets", "10.0", _host_processor_setsErr)
	}
	_r1 := appleffi.Call3(_host_processor_setsSymbol, uintptr(host_priv), uintptr(unsafe.Pointer(processor_sets)), uintptr(unsafe.Pointer(processor_setsCnt)))
	return Kern_return_t(_r1), nil
}

// Host_processor_sets.
//
// It panics if host_processor_sets is unavailable at run time;
// use [TryHost_processor_sets] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1588954-host_processor_sets
func Host_processor_sets(host_priv Host_priv_t, processor_sets *Processor_set_name_array_t, processor_setsCnt *Mach_msg_type_number_t) Kern_return_t {
	result, callErr := TryHost_processor_sets(host_priv, processor_sets, processor_setsCnt)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _host_processorsSymbol uintptr
var _host_processorsErr error

// TryHost_processors is like [Host_processors] but returns an error
// instead of panicking if host_processors is unavailable at run time.
func TryHost_processors(host_priv Host_priv_t, out_processor_list *Processor_array_t, out_processor_listCnt *Mach_msg_type_number_t) (Kern_return_t, error) {
	if _host_processorsSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("host_processors", "10.0", _host_processorsErr)
	}
	_r1 := appleffi.Call3(_host_processorsSymbol, uintptr(host_priv), uintptr(unsafe.Pointer(out_processor_list)), uintptr(unsafe.Pointer(out_processor_listCnt)))
	return Kern_return_t(_r1), nil
}

// Host_processors.
//
// It panics if host_processors is unavailable at run time;
// use [TryHost_processors] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1588774-host_processors
func Host_processors(host_priv Host_priv_t, out_processor_list *Processor_array_t, out_processor_listCnt *Mach_msg_type_number_t) Kern_return_t {
	result, callErr := TryHost_processors(host_priv, out_processor_list, out_processor_listCnt)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _host_rebootSymbol uintptr
var _host_rebootErr error

// TryHost_reboot is like [Host_reboot] but returns an error
// instead of panicking if host_reboot is unavailable at run time.
func TryHost_reboot(host_priv Host_priv_t, options int32) (Kern_return_t, error) {
	if _host_rebootSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("host_reboot", "10.0", _host_rebootErr)
	}
	_r1 := appleffi.Call2(_host_rebootSymbol, uintptr(host_priv), uintptr(options))
	return Kern_return_t(_r1), nil
}

// Host_reboot.
//
// It panics if host_reboot is unavailable at run time;
// use [TryHost_reboot] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1588900-host_reboot
func Host_reboot(host_priv Host_priv_t, options int32) Kern_return_t {
	result, callErr := TryHost_reboot(host_priv, options)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _host_register_mach_voucher_attr_managerSymbol uintptr
var _host_register_mach_voucher_attr_managerErr error

// TryHost_register_mach_voucher_attr_manager is like [Host_register_mach_voucher_attr_manager] but returns an error
// instead of panicking if host_register_mach_voucher_attr_manager is unavailable at run time.
func TryHost_register_mach_voucher_attr_manager(host Host_t, attr_manager Mach_voucher_attr_manager_t, default_value Mach_voucher_attr_value_handle_t, new_key *Mach_voucher_attr_key_t, new_attr_control *Ipc_voucher_attr_control_t) (Kern_return_t, error) {
	if _host_register_mach_voucher_attr_managerSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("host_register_mach_voucher_attr_manager", "10.10", _host_register_mach_voucher_attr_managerErr)
	}
	_r1 := appleffi.Call5(_host_register_mach_voucher_attr_managerSymbol, uintptr(host), uintptr(attr_manager), uintptr(default_value), uintptr(unsafe.Pointer(new_key)), uintptr(unsafe.Pointer(new_attr_control)))
	return Kern_return_t(_r1), nil
}

// Host_register_mach_voucher_attr_manager.
//
// It panics if host_register_mach_voucher_attr_manager is unavailable at run time;
// use [TryHost_register_mach_voucher_attr_manager] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1502592-host_register_mach_voucher_attr_
func Host_register_mach_voucher_attr_manager(host Host_t, attr_manager Mach_voucher_attr_manager_t, default_value Mach_voucher_attr_value_handle_t, new_key *Mach_voucher_attr_key_t, new_attr_control *Ipc_voucher_attr_control_t) Kern_return_t {
	result, callErr := TryHost_register_mach_voucher_attr_manager(host, attr_manager, default_value, new_key, new_attr_control)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _host_register_well_known_mach_voucher_attr_managerSymbol uintptr
var _host_register_well_known_mach_voucher_attr_managerErr error

// TryHost_register_well_known_mach_voucher_attr_manager is like [Host_register_well_known_mach_voucher_attr_manager] but returns an error
// instead of panicking if host_register_well_known_mach_voucher_attr_manager is unavailable at run time.
func TryHost_register_well_known_mach_voucher_attr_manager(host Host_t, attr_manager Mach_voucher_attr_manager_t, default_value Mach_voucher_attr_value_handle_t, key Mach_voucher_attr_key_t, new_attr_control *Ipc_voucher_attr_control_t) (Kern_return_t, error) {
	if _host_register_well_known_mach_voucher_attr_managerSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("host_register_well_known_mach_voucher_attr_manager", "10.10", _host_register_well_known_mach_voucher_attr_managerErr)
	}
	_r1 := appleffi.Call5(_host_register_well_known_mach_voucher_attr_managerSymbol, uintptr(host), uintptr(attr_manager), uintptr(default_value), uintptr(key), uintptr(unsafe.Pointer(new_attr_control)))
	return Kern_return_t(_r1), nil
}

// Host_register_well_known_mach_voucher_attr_manager.
//
// It panics if host_register_well_known_mach_voucher_attr_manager is unavailable at run time;
// use [TryHost_register_well_known_mach_voucher_attr_manager] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1502856-host_register_well_known_mach_vo
func Host_register_well_known_mach_voucher_attr_manager(host Host_t, attr_manager Mach_voucher_attr_manager_t, default_value Mach_voucher_attr_value_handle_t, key Mach_voucher_attr_key_t, new_attr_control *Ipc_voucher_attr_control_t) Kern_return_t {
	result, callErr := TryHost_register_well_known_mach_voucher_attr_manager(host, attr_manager, default_value, key, new_attr_control)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _host_request_notificationSymbol uintptr
var _host_request_notificationErr error

// TryHost_request_notification is like [Host_request_notification] but returns an error
// instead of panicking if host_request_notification is unavailable at run time.
func TryHost_request_notification(host Host_t, notify_type Host_flavor_t, notify_port uint32) (Kern_return_t, error) {
	if _host_request_notificationSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("host_request_notification", "10.3", _host_request_notificationErr)
	}
	_r1 := appleffi.Call3(_host_request_notificationSymbol, uintptr(host), uintptr(notify_type), uintptr(notify_port))
	return Kern_return_t(_r1), nil
}

// Host_request_notification.
//
// It panics if host_request_notification is unavailable at run time;
// use [TryHost_request_notification] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/kernel/1502649-host_request_notification
func Host_request_notification(host Host_t, notify_type Host_flavor_t, notify_port uint32) Kern_return_t {
	result, callErr := TryHost_request_notification(host, notify_type, notify_port)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _host_security_create_task_token func(host_security Host_security_t, parent_task Task_t, sec_token struct{ Value Security_token_t }, audit_token struct{ Val [8]uint32 }, host Host_t, ledgers Ledger_array_t, ledgersCnt Mach_msg_type_number_t, inherit_memory Boolean_t, child_task *Task_t) Kern_return_t
var _host_security_create_task_tokenErr error

// TryHost_security_create_task_token is like [Host_security_create_task_token] but returns an error
// instead of panicking if host_security_create_task_token is unavailable at run time.
func TryHost_security_create_task_token(host_security Host_security_t, parent_task Task_t, sec_token Security_token_t, audit_token struct{ Val [8]uint32 }, host Host_t, ledgers Ledger_array_t, ledgersCnt Mach_msg_type_number_t, inherit_memory Boolean_t, child_task *Task_t) (Kern_return_t, error) {
	if _host_security_create_task_token == nil {
		return *new(Kern_return_t), symbolCallError("host_security_create_task_token", "10.0", _host_security_create_task_tokenErr)
	}
	return _host_security_create_task_token(host_security, parent_task, struct{ Value Security_token_t }{sec_token}, audit_token, host, ledgers, ledgersCnt, inherit_memory, child_task), nil
}

// Host_security_create_task_token.
//
// It panics if host_security_create_task_token is unavailable at run time;
// use [TryHost_security_create_task_token] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1437156-host_security_create_task_token
func Host_security_create_task_token(host_security Host_security_t, parent_task Task_t, sec_token Security_token_t, audit_token struct{ Val [8]uint32 }, host Host_t, ledgers Ledger_array_t, ledgersCnt Mach_msg_type_number_t, inherit_memory Boolean_t, child_task *Task_t) Kern_return_t {
	result, callErr := TryHost_security_create_task_token(host_security, parent_task, sec_token, audit_token, host, ledgers, ledgersCnt, inherit_memory, child_task)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _host_security_set_task_token func(host_security Host_security_t, target_task Task_t, sec_token struct{ Value Security_token_t }, audit_token struct{ Val [8]uint32 }, host Host_t) Kern_return_t
var _host_security_set_task_tokenErr error

// TryHost_security_set_task_token is like [Host_security_set_task_token] but returns an error
// instead of panicking if host_security_set_task_token is unavailable at run time.
func TryHost_security_set_task_token(host_security Host_security_t, target_task Task_t, sec_token Security_token_t, audit_token struct{ Val [8]uint32 }, host Host_t) (Kern_return_t, error) {
	if _host_security_set_task_token == nil {
		return *new(Kern_return_t), symbolCallError("host_security_set_task_token", "10.0", _host_security_set_task_tokenErr)
	}
	return _host_security_set_task_token(host_security, target_task, struct{ Value Security_token_t }{sec_token}, audit_token, host), nil
}

// Host_security_set_task_token.
//
// It panics if host_security_set_task_token is unavailable at run time;
// use [TryHost_security_set_task_token] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1437135-host_security_set_task_token
func Host_security_set_task_token(host_security Host_security_t, target_task Task_t, sec_token Security_token_t, audit_token struct{ Val [8]uint32 }, host Host_t) Kern_return_t {
	result, callErr := TryHost_security_set_task_token(host_security, target_task, sec_token, audit_token, host)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _host_selfSymbol uintptr
var _host_selfErr error

// TryHost_self is like [Host_self] but returns an error
// instead of panicking if host_self is unavailable at run time.
func TryHost_self() (Host_t, error) {
	if _host_selfSymbol == 0 {
		return *new(Host_t), symbolCallError("host_self", "10.0", _host_selfErr)
	}
	_r1 := appleffi.Call0(_host_selfSymbol)
	return Host_t(_r1), nil
}

// Host_self.
//
// It panics if host_self is unavailable at run time;
// use [TryHost_self] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1580828-host_self
func Host_self() Host_t {
	result, callErr := TryHost_self()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _host_set_UNDServerSymbol uintptr
var _host_set_UNDServerErr error

// TryHost_set_UNDServer is like [Host_set_UNDServer] but returns an error
// instead of panicking if host_set_UNDServer is unavailable at run time.
func TryHost_set_UNDServer(host Host_priv_t, server UNDServerRef) (Kern_return_t, error) {
	if _host_set_UNDServerSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("host_set_UNDServer", "10.0", _host_set_UNDServerErr)
	}
	_r1 := appleffi.Call2(_host_set_UNDServerSymbol, uintptr(host), uintptr(server))
	return Kern_return_t(_r1), nil
}

// Host_set_UNDServer.
//
// It panics if host_set_UNDServer is unavailable at run time;
// use [TryHost_set_UNDServer] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1588841-host_set_undserver
func Host_set_UNDServer(host Host_priv_t, server UNDServerRef) Kern_return_t {
	result, callErr := TryHost_set_UNDServer(host, server)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _host_set_atm_diagnostic_flagSymbol uintptr
var _host_set_atm_diagnostic_flagErr error

// TryHost_set_atm_diagnostic_flag is like [Host_set_atm_diagnostic_flag] but returns an error
// instead of panicking if host_set_atm_diagnostic_flag is unavailable at run time.
func TryHost_set_atm_diagnostic_flag(host Host_t, diagnostic_flag uint32) (Kern_return_t, error) {
	if _host_set_atm_diagnostic_flagSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("host_set_atm_diagnostic_flag", "10.11", _host_set_atm_diagnostic_flagErr)
	}
	_r1 := appleffi.Call2(_host_set_atm_diagnostic_flagSymbol, uintptr(host), uintptr(diagnostic_flag))
	return Kern_return_t(_r1), nil
}

// Host_set_atm_diagnostic_flag.
//
// It panics if host_set_atm_diagnostic_flag is unavailable at run time;
// use [TryHost_set_atm_diagnostic_flag] to get an error instead.
//
// Introduced in macOS 10.11.
//
// See: https://developer.apple.com/documentation/kernel/1502446-host_set_atm_diagnostic_flag
func Host_set_atm_diagnostic_flag(host Host_t, diagnostic_flag uint32) Kern_return_t {
	result, callErr := TryHost_set_atm_diagnostic_flag(host, diagnostic_flag)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _host_set_exception_portsSymbol uintptr
var _host_set_exception_portsErr error

// TryHost_set_exception_ports is like [Host_set_exception_ports] but returns an error
// instead of panicking if host_set_exception_ports is unavailable at run time.
func TryHost_set_exception_ports(host_priv Host_priv_t, exception_mask Exception_mask_t, new_port uint32, behavior Exception_behavior_t, new_flavor Thread_state_flavor_t) (Kern_return_t, error) {
	if _host_set_exception_portsSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("host_set_exception_ports", "10.0", _host_set_exception_portsErr)
	}
	_r1 := appleffi.Call5(_host_set_exception_portsSymbol, uintptr(host_priv), uintptr(exception_mask), uintptr(new_port), uintptr(behavior), uintptr(new_flavor))
	return Kern_return_t(_r1), nil
}

// Host_set_exception_ports.
//
// It panics if host_set_exception_ports is unavailable at run time;
// use [TryHost_set_exception_ports] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1588834-host_set_exception_ports
func Host_set_exception_ports(host_priv Host_priv_t, exception_mask Exception_mask_t, new_port uint32, behavior Exception_behavior_t, new_flavor Thread_state_flavor_t) Kern_return_t {
	result, callErr := TryHost_set_exception_ports(host_priv, exception_mask, new_port, behavior, new_flavor)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _host_set_multiuser_config_flagsSymbol uintptr
var _host_set_multiuser_config_flagsErr error

// TryHost_set_multiuser_config_flags is like [Host_set_multiuser_config_flags] but returns an error
// instead of panicking if host_set_multiuser_config_flags is unavailable at run time.
func TryHost_set_multiuser_config_flags(host_priv Host_priv_t, multiuser_flags uint32) (Kern_return_t, error) {
	if _host_set_multiuser_config_flagsSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("host_set_multiuser_config_flags", "10.11.4", _host_set_multiuser_config_flagsErr)
	}
	_r1 := appleffi.Call2(_host_set_multiuser_config_flagsSymbol, uintptr(host_priv), uintptr(multiuser_flags))
	return Kern_return_t(_r1), nil
}

// Host_set_multiuser_config_flags.
//
// It panics if host_set_multiuser_config_flags is unavailable at run time;
// use [TryHost_set_multiuser_config_flags] to get an error instead.
//
// Introduced in macOS 10.11.4.
//
// See: https://developer.apple.com/documentation/kernel/1502470-host_set_multiuser_config_flags
func Host_set_multiuser_config_flags(host_priv Host_priv_t, multiuser_flags uint32) Kern_return_t {
	result, callErr := TryHost_set_multiuser_config_flags(host_priv, multiuser_flags)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _host_set_special_portSymbol uintptr
var _host_set_special_portErr error

// TryHost_set_special_port is like [Host_set_special_port] but returns an error
// instead of panicking if host_set_special_port is unavailable at run time.
func TryHost_set_special_port(host_priv Host_priv_t, which int32, port uint32) (Kern_return_t, error) {
	if _host_set_special_portSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("host_set_special_port", "10.0", _host_set_special_portErr)
	}
	_r1 := appleffi.Call3(_host_set_special_portSymbol, uintptr(host_priv), uintptr(which), uintptr(port))
	return Kern_return_t(_r1), nil
}

// Host_set_special_port.
//
// It panics if host_set_special_port is unavailable at run time;
// use [TryHost_set_special_port] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1588941-host_set_special_port
func Host_set_special_port(host_priv Host_priv_t, which int32, port uint32) Kern_return_t {
	result, callErr := TryHost_set_special_port(host_priv, which, port)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _host_statisticsSymbol uintptr
var _host_statisticsErr error

// TryHost_statistics is like [Host_statistics] but returns an error
// instead of panicking if host_statistics is unavailable at run time.
func TryHost_statistics(host_priv Host_t, flavor Host_flavor_t, host_info_out Host_info_t, host_info_outCnt *Mach_msg_type_number_t) (Kern_return_t, error) {
	if _host_statisticsSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("host_statistics", "10.0", _host_statisticsErr)
	}
	_r1 := appleffi.Call4(_host_statisticsSymbol, uintptr(host_priv), uintptr(flavor), uintptr(unsafe.Pointer(host_info_out)), uintptr(unsafe.Pointer(host_info_outCnt)))
	return Kern_return_t(_r1), nil
}

// Host_statistics.
//
// It panics if host_statistics is unavailable at run time;
// use [TryHost_statistics] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1502546-host_statistics
func Host_statistics(host_priv Host_t, flavor Host_flavor_t, host_info_out Host_info_t, host_info_outCnt *Mach_msg_type_number_t) Kern_return_t {
	result, callErr := TryHost_statistics(host_priv, flavor, host_info_out, host_info_outCnt)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _host_statistics64Symbol uintptr
var _host_statistics64Err error

// TryHost_statistics64 is like [Host_statistics64] but returns an error
// instead of panicking if host_statistics64 is unavailable at run time.
func TryHost_statistics64(host_priv Host_t, flavor Host_flavor_t, host_info64_out Host_info64_t, host_info64_outCnt *Mach_msg_type_number_t) (Kern_return_t, error) {
	if _host_statistics64Symbol == 0 {
		return *new(Kern_return_t), symbolCallError("host_statistics64", "10.6", _host_statistics64Err)
	}
	_r1 := appleffi.Call4(_host_statistics64Symbol, uintptr(host_priv), uintptr(flavor), uintptr(unsafe.Pointer(host_info64_out)), uintptr(unsafe.Pointer(host_info64_outCnt)))
	return Kern_return_t(_r1), nil
}

// Host_statistics64.
//
// It panics if host_statistics64 is unavailable at run time;
// use [TryHost_statistics64] to get an error instead.
//
// Introduced in macOS 10.6.
//
// See: https://developer.apple.com/documentation/kernel/1502863-host_statistics64
func Host_statistics64(host_priv Host_t, flavor Host_flavor_t, host_info64_out Host_info64_t, host_info64_outCnt *Mach_msg_type_number_t) Kern_return_t {
	result, callErr := TryHost_statistics64(host_priv, flavor, host_info64_out, host_info64_outCnt)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _host_swap_exception_portsSymbol uintptr
var _host_swap_exception_portsErr error

// TryHost_swap_exception_ports is like [Host_swap_exception_ports] but returns an error
// instead of panicking if host_swap_exception_ports is unavailable at run time.
func TryHost_swap_exception_ports(host_priv Host_priv_t, exception_mask Exception_mask_t, new_port uint32, behavior Exception_behavior_t, new_flavor Thread_state_flavor_t, masks Exception_mask_array_t, masksCnt *Mach_msg_type_number_t, old_handlerss Exception_handler_array_t, old_behaviors Exception_behavior_array_t, old_flavors Exception_flavor_array_t) (Kern_return_t, error) {
	if _host_swap_exception_portsSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("host_swap_exception_ports", "10.0", _host_swap_exception_portsErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	var _pinner runtime.Pinner
	defer _pinner.Unpin()
	if masks != nil {
		_pinner.Pin(masks)
	}
	if masksCnt != nil {
		_pinner.Pin(masksCnt)
	}
	if old_handlerss != nil {
		_pinner.Pin(old_handlerss)
	}
	if old_behaviors != nil {
		_pinner.Pin(old_behaviors)
	}
	if old_flavors != nil {
		_pinner.Pin(old_flavors)
	}
	_args[0] = uintptr(host_priv)
	_args[1] = uintptr(exception_mask)
	_args[2] = uintptr(new_port)
	_args[3] = uintptr(behavior)
	_args[4] = uintptr(new_flavor)
	_args[5] = uintptr(unsafe.Pointer(masks))
	_args[6] = uintptr(unsafe.Pointer(masksCnt))
	_args[7] = uintptr(unsafe.Pointer(old_handlerss))
	_args[8] = uintptr(unsafe.Pointer(old_behaviors))
	_args[9] = uintptr(unsafe.Pointer(old_flavors))
	_r1, _, _ := appleffi.Call(_host_swap_exception_portsSymbol, 10, &_args, 0)
	return Kern_return_t(_r1), nil
}

// Host_swap_exception_ports.
//
// It panics if host_swap_exception_ports is unavailable at run time;
// use [TryHost_swap_exception_ports] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1588836-host_swap_exception_ports
func Host_swap_exception_ports(host_priv Host_priv_t, exception_mask Exception_mask_t, new_port uint32, behavior Exception_behavior_t, new_flavor Thread_state_flavor_t, masks Exception_mask_array_t, masksCnt *Mach_msg_type_number_t, old_handlerss Exception_handler_array_t, old_behaviors Exception_behavior_array_t, old_flavors Exception_flavor_array_t) Kern_return_t {
	result, callErr := TryHost_swap_exception_ports(host_priv, exception_mask, new_port, behavior, new_flavor, masks, masksCnt, old_handlerss, old_behaviors, old_flavors)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _host_virtual_physical_table_infoSymbol uintptr
var _host_virtual_physical_table_infoErr error

// TryHost_virtual_physical_table_info is like [Host_virtual_physical_table_info] but returns an error
// instead of panicking if host_virtual_physical_table_info is unavailable at run time.
func TryHost_virtual_physical_table_info(host Host_t, info *Hash_info_bucket_array_t, infoCnt *Mach_msg_type_number_t) (Kern_return_t, error) {
	if _host_virtual_physical_table_infoSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("host_virtual_physical_table_info", "10.0", _host_virtual_physical_table_infoErr)
	}
	_r1 := appleffi.Call3(_host_virtual_physical_table_infoSymbol, uintptr(host), uintptr(unsafe.Pointer(info)), uintptr(unsafe.Pointer(infoCnt)))
	return Kern_return_t(_r1), nil
}

// Host_virtual_physical_table_info.
//
// It panics if host_virtual_physical_table_info is unavailable at run time;
// use [TryHost_virtual_physical_table_info] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1502774-host_virtual_physical_table_info
func Host_virtual_physical_table_info(host Host_t, info *Hash_info_bucket_array_t, infoCnt *Mach_msg_type_number_t) Kern_return_t {
	result, callErr := TryHost_virtual_physical_table_info(host, info, infoCnt)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _hypotSymbol uintptr
var _hypotErr error

// TryHypot is like [Hypot] but returns an error
// instead of panicking if hypot is unavailable at run time.
func TryHypot(arg0 float64, arg1 float64) (float64, error) {
	if _hypotSymbol == 0 {
		return 0.0, symbolCallError("hypot", "10.10", _hypotErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float64bits(arg0))
	_args[1] = uintptr(math.Float64bits(arg1))
	_, _rf1 := appleffi.CallFloat(_hypotSymbol, 2, &_args, 0x3)
	return math.Float64frombits(uint64(_rf1)), nil
}

// Hypot.
//
// It panics if hypot is unavailable at run time;
// use [TryHypot] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557147-hypot
func Hypot(arg0 float64, arg1 float64) float64 {
	result, callErr := TryHypot(arg0, arg1)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _hypotfSymbol uintptr
var _hypotfErr error

// TryHypotf is like [Hypotf] but returns an error
// instead of panicking if hypotf is unavailable at run time.
func TryHypotf(arg0 float32, arg1 float32) (float32, error) {
	if _hypotfSymbol == 0 {
		return 0.0, symbolCallError("hypotf", "10.10", _hypotfErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float32bits(arg0))
	_args[1] = uintptr(math.Float32bits(arg1))
	_, _rf1 := appleffi.CallFloat(_hypotfSymbol, 2, &_args, 0x3)
	return math.Float32frombits(uint32(_rf1)), nil
}

// Hypotf.
//
// It panics if hypotf is unavailable at run time;
// use [TryHypotf] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557254-hypotf
func Hypotf(arg0 float32, arg1 float32) float32 {
	result, callErr := TryHypotf(arg0, arg1)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _hypotlSymbol uintptr
var _hypotlErr error

// TryHypotl is like [Hypotl] but returns an error
// instead of panicking if hypotl is unavailable at run time.
func TryHypotl(arg0 float64, arg1 float64) (float64, error) {
	if _hypotlSymbol == 0 {
		return 0.0, symbolCallError("hypotl", "10.10", _hypotlErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float64bits(arg0))
	_args[1] = uintptr(math.Float64bits(arg1))
	_, _rf1 := appleffi.CallFloat(_hypotlSymbol, 2, &_args, 0x3)
	return math.Float64frombits(uint64(_rf1)), nil
}

// Hypotl.
//
// It panics if hypotl is unavailable at run time;
// use [TryHypotl] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557299-hypotl
func Hypotl(arg0 float64, arg1 float64) float64 {
	result, callErr := TryHypotl(arg0, arg1)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _ilogbSymbol uintptr
var _ilogbErr error

// TryIlogb is like [Ilogb] but returns an error
// instead of panicking if ilogb is unavailable at run time.
func TryIlogb(arg0 float64) (int32, error) {
	if _ilogbSymbol == 0 {
		return 0, symbolCallError("ilogb", "10.10", _ilogbErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float64bits(arg0))
	_r1, _, _ := appleffi.Call(_ilogbSymbol, 1, &_args, 0x1)
	return int32(_r1), nil
}

// Ilogb.
//
// It panics if ilogb is unavailable at run time;
// use [TryIlogb] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557252-ilogb
func Ilogb(arg0 float64) int32 {
	result, callErr := TryIlogb(arg0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _ilogbfSymbol uintptr
var _ilogbfErr error

// TryIlogbf is like [Ilogbf] but returns an error
// instead of panicking if ilogbf is unavailable at run time.
func TryIlogbf(arg0 float32) (int32, error) {
	if _ilogbfSymbol == 0 {
		return 0, symbolCallError("ilogbf", "10.10", _ilogbfErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float32bits(arg0))
	_r1, _, _ := appleffi.Call(_ilogbfSymbol, 1, &_args, 0x1)
	return int32(_r1), nil
}

// Ilogbf.
//
// It panics if ilogbf is unavailable at run time;
// use [TryIlogbf] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557293-ilogbf
func Ilogbf(arg0 float32) int32 {
	result, callErr := TryIlogbf(arg0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _ilogblSymbol uintptr
var _ilogblErr error

// TryIlogbl is like [Ilogbl] but returns an error
// instead of panicking if ilogbl is unavailable at run time.
func TryIlogbl(arg0 float64) (int32, error) {
	if _ilogblSymbol == 0 {
		return 0, symbolCallError("ilogbl", "10.10", _ilogblErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float64bits(arg0))
	_r1, _, _ := appleffi.Call(_ilogblSymbol, 1, &_args, 0x1)
	return int32(_r1), nil
}

// Ilogbl.
//
// It panics if ilogbl is unavailable at run time;
// use [TryIlogbl] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557245-ilogbl
func Ilogbl(arg0 float64) int32 {
	result, callErr := TryIlogbl(arg0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _inet_aton func(arg0 string, arg1 *In_addr) int32
var _inet_atonErr error

// TryInet_aton is like [Inet_aton] but returns an error
// instead of panicking if inet_aton is unavailable at run time.
func TryInet_aton(arg0 string, arg1 *In_addr) (int32, error) {
	if _inet_aton == nil {
		return 0, symbolCallError("inet_aton", "10.9", _inet_atonErr)
	}
	return _inet_aton(arg0, arg1), nil
}

// Inet_aton.
//
// It panics if inet_aton is unavailable at run time;
// use [TryInet_aton] to get an error instead.
//
// Introduced in macOS 10.9.
//
// See: https://developer.apple.com/documentation/kernel/1475455-inet_aton
func Inet_aton(arg0 string, arg1 *In_addr) int32 {
	result, callErr := TryInet_aton(arg0, arg1)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _inet_ntopSymbol uintptr
var _inet_ntopErr error

// TryInet_ntop is like [Inet_ntop] but returns an error
// instead of panicking if inet_ntop is unavailable at run time.
func TryInet_ntop(arg0 int32, arg1 unsafe.Pointer, arg2 *byte, arg3 uint32) (*byte, error) {
	if _inet_ntopSymbol == 0 {
		return nil, symbolCallError("inet_ntop", "10.4", _inet_ntopErr)
	}
	_r1 := appleffi.Call4(_inet_ntopSymbol, uintptr(arg0), uintptr(arg1), uintptr(unsafe.Pointer(arg2)), uintptr(arg3))
	return *(*(*byte))(unsafe.Pointer(&_r1)), nil
}

// Inet_ntop.
//
// It panics if inet_ntop is unavailable at run time;
// use [TryInet_ntop] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/kernel/1475706-inet_ntop
func Inet_ntop(arg0 int32, arg1 unsafe.Pointer, arg2 *byte, arg3 uint32) *byte {
	result, callErr := TryInet_ntop(arg0, arg1, arg2, arg3)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _insqueSymbol uintptr
var _insqueErr error

// TryInsque is like [Insque] but returns an error
// instead of panicking if insque is unavailable at run time.
func TryInsque(entry unsafe.Pointer, pred unsafe.Pointer) error {
	if _insqueSymbol == 0 {
		return symbolCallError("insque", "10.0", _insqueErr)
	}
	appleffi.Call2(_insqueSymbol, uintptr(entry), uintptr(pred))
	return nil
}

// Insque.
//
// It panics if insque is unavailable at run time;
// use [TryInsque] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1567113-insque
func Insque(entry unsafe.Pointer, pred unsafe.Pointer) {
	if callErr := TryInsque(entry, pred); callErr != nil {
		panic(callErr)
	}
}

var _j0Symbol uintptr
var _j0Err error

// TryJ0 is like [J0] but returns an error
// instead of panicking if j0 is unavailable at run time.
func TryJ0(arg0 float64) (float64, error) {
	if _j0Symbol == 0 {
		return 0.0, symbolCallError("j0", "10.0", _j0Err)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float64bits(arg0))
	_, _rf1 := appleffi.CallFloat(_j0Symbol, 1, &_args, 0x1)
	return math.Float64frombits(uint64(_rf1)), nil
}

// J0.
//
// It panics if j0 is unavailable at run time;
// use [TryJ0] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1557261-j0
func J0(arg0 float64) float64 {
	result, callErr := TryJ0(arg0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _j1Symbol uintptr
var _j1Err error

// TryJ1 is like [J1] but returns an error
// instead of panicking if j1 is unavailable at run time.
func TryJ1(arg0 float64) (float64, error) {
	if _j1Symbol == 0 {
		return 0.0, symbolCallError("j1", "10.0", _j1Err)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float64bits(arg0))
	_, _rf1 := appleffi.CallFloat(_j1Symbol, 1, &_args, 0x1)
	return math.Float64frombits(uint64(_rf1)), nil
}

// J1.
//
// It panics if j1 is unavailable at run time;
// use [TryJ1] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1557280-j1
func J1(arg0 float64) float64 {
	result, callErr := TryJ1(arg0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _jnSymbol uintptr
var _jnErr error

// TryJn is like [Jn] but returns an error
// instead of panicking if jn is unavailable at run time.
func TryJn(arg0 int32, arg1 float64) (float64, error) {
	if _jnSymbol == 0 {
		return 0.0, symbolCallError("jn", "10.0", _jnErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(arg0)
	_args[1] = uintptr(math.Float64bits(arg1))
	_, _rf1 := appleffi.CallFloat(_jnSymbol, 2, &_args, 0x2)
	return math.Float64frombits(uint64(_rf1)), nil
}

// Jn.
//
// It panics if jn is unavailable at run time;
// use [TryJn] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1557154-jn
func Jn(arg0 int32, arg1 float64) float64 {
	result, callErr := TryJn(arg0, arg1)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _kdebug_timestampSymbol uintptr
var _kdebug_timestampErr error

// TryKdebug_timestamp is like [Kdebug_timestamp] but returns an error
// instead of panicking if kdebug_timestamp is unavailable at run time.
func TryKdebug_timestamp() (uint64, error) {
	if _kdebug_timestampSymbol == 0 {
		return 0, symbolCallError("kdebug_timestamp", "12.0", _kdebug_timestampErr)
	}
	_r1 := appleffi.Call0(_kdebug_timestampSymbol)
	return uint64(_r1), nil
}

// Kdebug_timestamp.
//
// It panics if kdebug_timestamp is unavailable at run time;
// use [TryKdebug_timestamp] to get an error instead.
//
// Introduced in macOS 12.0.
//
// See: https://developer.apple.com/documentation/kernel/3755391-kdebug_timestamp
func Kdebug_timestamp() uint64 {
	result, callErr := TryKdebug_timestamp()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _kdebug_timestamp_from_absoluteSymbol uintptr
var _kdebug_timestamp_from_absoluteErr error

// TryKdebug_timestamp_from_absolute is like [Kdebug_timestamp_from_absolute] but returns an error
// instead of panicking if kdebug_timestamp_from_absolute is unavailable at run time.
func TryKdebug_timestamp_from_absolute(abstime uint64) (uint64, error) {
	if _kdebug_timestamp_from_absoluteSymbol == 0 {
		return 0, symbolCallError("kdebug_timestamp_from_absolute", "12.0", _kdebug_timestamp_from_absoluteErr)
	}
	_r1 := appleffi.Call1(_kdebug_timestamp_from_absoluteSymbol, uintptr(abstime))
	return uint64(_r1), nil
}

// Kdebug_timestamp_from_absolute.
//
// It panics if kdebug_timestamp_from_absolute is unavailable at run time;
// use [TryKdebug_timestamp_from_absolute] to get an error instead.
//
// Introduced in macOS 12.0.
//
// See: https://developer.apple.com/documentation/kernel/3755392-kdebug_timestamp_from_absolute
func Kdebug_timestamp_from_absolute(abstime uint64) uint64 {
	result, callErr := TryKdebug_timestamp_from_absolute(abstime)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _kdebug_timestamp_from_continuousSymbol uintptr
var _kdebug_timestamp_from_continuousErr error

// TryKdebug_timestamp_from_continuous is like [Kdebug_timestamp_from_continuous] but returns an error
// instead of panicking if kdebug_timestamp_from_continuous is unavailable at run time.
func TryKdebug_timestamp_from_continuous(conttime uint64) (uint64, error) {
	if _kdebug_timestamp_from_continuousSymbol == 0 {
		return 0, symbolCallError("kdebug_timestamp_from_continuous", "12.0", _kdebug_timestamp_from_continuousErr)
	}
	_r1 := appleffi.Call1(_kdebug_timestamp_from_continuousSymbol, uintptr(conttime))
	return uint64(_r1), nil
}

// Kdebug_timestamp_from_continuous.
//
// It panics if kdebug_timestamp_from_continuous is unavailable at run time;
// use [TryKdebug_timestamp_from_continuous] to get an error instead.
//
// Introduced in macOS 12.0.
//
// See: https://developer.apple.com/documentation/kernel/3755393-kdebug_timestamp_from_continuous
func Kdebug_timestamp_from_continuous(conttime uint64) uint64 {
	result, callErr := TryKdebug_timestamp_from_continuous(conttime)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _kdebug_using_continuous_timeSymbol uintptr
var _kdebug_using_continuous_timeErr error

// TryKdebug_using_continuous_time is like [Kdebug_using_continuous_time] but returns an error
// instead of panicking if kdebug_using_continuous_time is unavailable at run time.
func TryKdebug_using_continuous_time() (bool, error) {
	if _kdebug_using_continuous_timeSymbol == 0 {
		return false, symbolCallError("kdebug_using_continuous_time", "10.15", _kdebug_using_continuous_timeErr)
	}
	_r1 := appleffi.Call0(_kdebug_using_continuous_timeSymbol)
	return byte(_r1) != 0, nil
}

// Kdebug_using_continuous_time.
//
// It panics if kdebug_using_continuous_time is unavailable at run time;
// use [TryKdebug_using_continuous_time] to get an error instead.
//
// Introduced in macOS 10.15.
//
// See: https://developer.apple.com/documentation/kernel/3242843-kdebug_using_continuous_time
func Kdebug_using_continuous_time() bool {
	result, callErr := TryKdebug_using_continuous_time()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _keventFuncSymbol uintptr
var _keventFuncErr error

// TryKeventFunc is like [KeventFunc] but returns an error
// instead of panicking if kevent is unavailable at run time.
func TryKeventFunc(kq int32, changelist uintptr, nchanges int32, eventlist uintptr, nevents int32, timeout uintptr) (int32, error) {
	if _keventFuncSymbol == 0 {
		return 0, symbolCallError("kevent", "", _keventFuncErr)
	}
	_r1 := appleffi.Call6(_keventFuncSymbol, uintptr(kq), changelist, uintptr(nchanges), eventlist, uintptr(nevents), timeout)
	return int32(_r1), nil
}

// KeventFunc.
//
// It panics if kevent is unavailable at run time;
// use [TryKeventFunc] to get an error instead.
func KeventFunc(kq int32, changelist uintptr, nchanges int32, eventlist uintptr, nevents int32, timeout uintptr) int32 {
	result, callErr := TryKeventFunc(kq, changelist, nchanges, eventlist, nevents, timeout)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _kevent64Symbol uintptr
var _kevent64Err error

// TryKevent64 is like [Kevent64] but returns an error
// instead of panicking if kevent64 is unavailable at run time.
func TryKevent64(kq int32, changelist uintptr, nchanges int32, eventlist uintptr, nevents int32, flags uint32, timeout uintptr) (int32, error) {
	if _kevent64Symbol == 0 {
		return 0, symbolCallError("kevent64", "", _kevent64Err)
	}
	_r1 := appleffi.Call7(_kevent64Symbol, uintptr(kq), changelist, uintptr(nchanges), eventlist, uintptr(nevents), uintptr(flags), timeout)
	return int32(_r1), nil
}

// Kevent64.
//
// It panics if kevent64 is unavailable at run time;
// use [TryKevent64] to get an error instead.
func Kevent64(kq int32, changelist uintptr, nchanges int32, eventlist uintptr, nevents int32, flags uint32, timeout uintptr) int32 {
	result, callErr := TryKevent64(kq, changelist, nchanges, eventlist, nevents, flags, timeout)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _kext_requestSymbol uintptr
var _kext_requestErr error

// TryKext_request is like [Kext_request] but returns an error
// instead of panicking if kext_request is unavailable at run time.
func TryKext_request(host_priv Host_priv_t, user_log_flags uint32, request_data Vm_offset_t, request_dataCnt Mach_msg_type_number_t, response_data *Vm_offset_t, response_dataCnt *Mach_msg_type_number_t, log_data *Vm_offset_t, log_dataCnt *Mach_msg_type_number_t, op_result *Kern_return_t) (Kern_return_t, error) {
	if _kext_requestSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("kext_request", "10.6", _kext_requestErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	var _pinner runtime.Pinner
	defer _pinner.Unpin()
	if response_data != nil {
		_pinner.Pin(response_data)
	}
	if response_dataCnt != nil {
		_pinner.Pin(response_dataCnt)
	}
	if log_data != nil {
		_pinner.Pin(log_data)
	}
	if log_dataCnt != nil {
		_pinner.Pin(log_dataCnt)
	}
	if op_result != nil {
		_pinner.Pin(op_result)
	}
	_args[0] = uintptr(host_priv)
	_args[1] = uintptr(user_log_flags)
	_args[2] = uintptr(request_data)
	_args[3] = uintptr(request_dataCnt)
	_args[4] = uintptr(unsafe.Pointer(response_data))
	_args[5] = uintptr(unsafe.Pointer(response_dataCnt))
	_args[6] = uintptr(unsafe.Pointer(log_data))
	_args[7] = uintptr(unsafe.Pointer(log_dataCnt))
	_args[8] = uintptr(unsafe.Pointer(op_result))
	_r1, _, _ := appleffi.Call(_kext_requestSymbol, 9, &_args, 0)
	return Kern_return_t(_r1), nil
}

// Kext_request.
//
// It panics if kext_request is unavailable at run time;
// use [TryKext_request] to get an error instead.
//
// Introduced in macOS 10.6.
//
// See: https://developer.apple.com/documentation/kernel/1588829-kext_request
func Kext_request(host_priv Host_priv_t, user_log_flags uint32, request_data Vm_offset_t, request_dataCnt Mach_msg_type_number_t, response_data *Vm_offset_t, response_dataCnt *Mach_msg_type_number_t, log_data *Vm_offset_t, log_dataCnt *Mach_msg_type_number_t, op_result *Kern_return_t) Kern_return_t {
	result, callErr := TryKext_request(host_priv, user_log_flags, request_data, request_dataCnt, response_data, response_dataCnt, log_data, log_dataCnt, op_result)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _kmod_controlSymbol uintptr
var _kmod_controlErr error

// TryKmod_control is like [Kmod_control] but returns an error
// instead of panicking if kmod_control is unavailable at run time.
func TryKmod_control(host_priv Host_priv_t, module Kmod_t, flavor Kmod_control_flavor_t, data *Kmod_args_t, dataCnt *Mach_msg_type_number_t) (Kern_return_t, error) {
	if _kmod_controlSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("kmod_control", "10.0", _kmod_controlErr)
	}
	_r1 := appleffi.Call5(_kmod_controlSymbol, uintptr(host_priv), uintptr(module), uintptr(flavor), uintptr(unsafe.Pointer(data)), uintptr(unsafe.Pointer(dataCnt)))
	return Kern_return_t(_r1), nil
}

// Kmod_control.
//
// It panics if kmod_control is unavailable at run time;
// use [TryKmod_control] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1588743-kmod_control
func Kmod_control(host_priv Host_priv_t, module Kmod_t, flavor Kmod_control_flavor_t, data *Kmod_args_t, dataCnt *Mach_msg_type_number_t) Kern_return_t {
	result, callErr := TryKmod_control(host_priv, module, flavor, data, dataCnt)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _kmod_createSymbol uintptr
var _kmod_createErr error

// TryKmod_create is like [Kmod_create] but returns an error
// instead of panicking if kmod_create is unavailable at run time.
func TryKmod_create(host_priv Host_priv_t, info Vm_address_t, module *Kmod_t) (Kern_return_t, error) {
	if _kmod_createSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("kmod_create", "10.0", _kmod_createErr)
	}
	_r1 := appleffi.Call3(_kmod_createSymbol, uintptr(host_priv), uintptr(info), uintptr(unsafe.Pointer(module)))
	return Kern_return_t(_r1), nil
}

// Kmod_create.
//
// It panics if kmod_create is unavailable at run time;
// use [TryKmod_create] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1588848-kmod_create
func Kmod_create(host_priv Host_priv_t, info Vm_address_t, module *Kmod_t) Kern_return_t {
	result, callErr := TryKmod_create(host_priv, info, module)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _kmod_destroySymbol uintptr
var _kmod_destroyErr error

// TryKmod_destroy is like [Kmod_destroy] but returns an error
// instead of panicking if kmod_destroy is unavailable at run time.
func TryKmod_destroy(host_priv Host_priv_t, module Kmod_t) (Kern_return_t, error) {
	if _kmod_destroySymbol == 0 {
		return *new(Kern_return_t), symbolCallError("kmod_destroy", "10.0", _kmod_destroyErr)
	}
	_r1 := appleffi.Call2(_kmod_destroySymbol, uintptr(host_priv), uintptr(module))
	return Kern_return_t(_r1), nil
}

// Kmod_destroy.
//
// It panics if kmod_destroy is unavailable at run time;
// use [TryKmod_destroy] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1588961-kmod_destroy
func Kmod_destroy(host_priv Host_priv_t, module Kmod_t) Kern_return_t {
	result, callErr := TryKmod_destroy(host_priv, module)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _kmod_get_infoSymbol uintptr
var _kmod_get_infoErr error

// TryKmod_get_info is like [Kmod_get_info] but returns an error
// instead of panicking if kmod_get_info is unavailable at run time.
func TryKmod_get_info(host Host_t, modules *Kmod_args_t, modulesCnt *Mach_msg_type_number_t) (Kern_return_t, error) {
	if _kmod_get_infoSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("kmod_get_info", "10.0", _kmod_get_infoErr)
	}
	_r1 := appleffi.Call3(_kmod_get_infoSymbol, uintptr(host), uintptr(unsafe.Pointer(modules)), uintptr(unsafe.Pointer(modulesCnt)))
	return Kern_return_t(_r1), nil
}

// Kmod_get_info.
//
// It panics if kmod_get_info is unavailable at run time;
// use [TryKmod_get_info] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1502847-kmod_get_info
func Kmod_get_info(host Host_t, modules *Kmod_args_t, modulesCnt *Mach_msg_type_number_t) Kern_return_t {
	result, callErr := TryKmod_get_info(host, modules, modulesCnt)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _kqueueSymbol uintptr
var _kqueueErr error

// TryKqueue is like [Kqueue] but returns an error
// instead of panicking if kqueue is unavailable at run time.
func TryKqueue() (int32, error) {
	if _kqueueSymbol == 0 {
		return 0, symbolCallError("kqueue", "", _kqueueErr)
	}
	_r1 := appleffi.Call0(_kqueueSymbol)
	return int32(_r1), nil
}

// Kqueue.
//
// It panics if kqueue is unavailable at run time;
// use [TryKqueue] to get an error instead.
func Kqueue() int32 {
	result, callErr := TryKqueue()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _ldexpSymbol uintptr
var _ldexpErr error

// TryLdexp is like [Ldexp] but returns an error
// instead of panicking if ldexp is unavailable at run time.
func TryLdexp(arg0 float64, arg1 int32) (float64, error) {
	if _ldexpSymbol == 0 {
		return 0.0, symbolCallError("ldexp", "10.10", _ldexpErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float64bits(arg0))
	_args[1] = uintptr(arg1)
	_, _rf1 := appleffi.CallFloat(_ldexpSymbol, 2, &_args, 0x1)
	return math.Float64frombits(uint64(_rf1)), nil
}

// Ldexp.
//
// It panics if ldexp is unavailable at run time;
// use [TryLdexp] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557152-ldexp
func Ldexp(arg0 float64, arg1 int32) float64 {
	result, callErr := TryLdexp(arg0, arg1)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _ldexpfSymbol uintptr
var _ldexpfErr error

// TryLdexpf is like [Ldexpf] but returns an error
// instead of panicking if ldexpf is unavailable at run time.
func TryLdexpf(arg0 float32, arg1 int32) (float32, error) {
	if _ldexpfSymbol == 0 {
		return 0.0, symbolCallError("ldexpf", "10.10", _ldexpfErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float32bits(arg0))
	_args[1] = uintptr(arg1)
	_, _rf1 := appleffi.CallFloat(_ldexpfSymbol, 2, &_args, 0x1)
	return math.Float32frombits(uint32(_rf1)), nil
}

// Ldexpf.
//
// It panics if ldexpf is unavailable at run time;
// use [TryLdexpf] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557190-ldexpf
func Ldexpf(arg0 float32, arg1 int32) float32 {
	result, callErr := TryLdexpf(arg0, arg1)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _ldexplSymbol uintptr
var _ldexplErr error

// TryLdexpl is like [Ldexpl] but returns an error
// instead of panicking if ldexpl is unavailable at run time.
func TryLdexpl(arg0 float64, arg1 int32) (float64, error) {
	if _ldexplSymbol == 0 {
		return 0.0, symbolCallError("ldexpl", "10.10", _ldexplErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float64bits(arg0))
	_args[1] = uintptr(arg1)
	_, _rf1 := appleffi.CallFloat(_ldexplSymbol, 2, &_args, 0x1)
	return math.Float64frombits(uint64(_rf1)), nil
}

// Ldexpl.
//
// It panics if ldexpl is unavailable at run time;
// use [TryLdexpl] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557365-ldexpl
func Ldexpl(arg0 float64, arg1 int32) float64 {
	result, callErr := TryLdexpl(arg0, arg1)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _lgammaSymbol uintptr
var _lgammaErr error

// TryLgamma is like [Lgamma] but returns an error
// instead of panicking if lgamma is unavailable at run time.
func TryLgamma(arg0 float64) (float64, error) {
	if _lgammaSymbol == 0 {
		return 0.0, symbolCallError("lgamma", "10.10", _lgammaErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float64bits(arg0))
	_, _rf1 := appleffi.CallFloat(_lgammaSymbol, 1, &_args, 0x1)
	return math.Float64frombits(uint64(_rf1)), nil
}

// Lgamma.
//
// It panics if lgamma is unavailable at run time;
// use [TryLgamma] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557344-lgamma
func Lgamma(arg0 float64) float64 {
	result, callErr := TryLgamma(arg0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _lgammafSymbol uintptr
var _lgammafErr error

// TryLgammaf is like [Lgammaf] but returns an error
// instead of panicking if lgammaf is unavailable at run time.
func TryLgammaf(arg0 float32) (float32, error) {
	if _lgammafSymbol == 0 {
		return 0.0, symbolCallError("lgammaf", "10.10", _lgammafErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float32bits(arg0))
	_, _rf1 := appleffi.CallFloat(_lgammafSymbol, 1, &_args, 0x1)
	return math.Float32frombits(uint32(_rf1)), nil
}

// Lgammaf.
//
// It panics if lgammaf is unavailable at run time;
// use [TryLgammaf] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557160-lgammaf
func Lgammaf(arg0 float32) float32 {
	result, callErr := TryLgammaf(arg0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _lgammalSymbol uintptr
var _lgammalErr error

// TryLgammal is like [Lgammal] but returns an error
// instead of panicking if lgammal is unavailable at run time.
func TryLgammal(arg0 float64) (float64, error) {
	if _lgammalSymbol == 0 {
		return 0.0, symbolCallError("lgammal", "10.10", _lgammalErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float64bits(arg0))
	_, _rf1 := appleffi.CallFloat(_lgammalSymbol, 1, &_args, 0x1)
	return math.Float64frombits(uint64(_rf1)), nil
}

// Lgammal.
//
// It panics if lgammal is unavailable at run time;
// use [TryLgammal] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557282-lgammal
func Lgammal(arg0 float64) float64 {
	result, callErr := TryLgammal(arg0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _llrintSymbol uintptr
var _llrintErr error

// TryLlrint is like [Llrint] but returns an error
// instead of panicking if llrint is unavailable at run time.
func TryLlrint(arg0 float64) (int64, error) {
	if _llrintSymbol == 0 {
		return 0, symbolCallError("llrint", "10.10", _llrintErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float64bits(arg0))
	_r1, _, _ := appleffi.Call(_llrintSymbol, 1, &_args, 0x1)
	return int64(_r1), nil
}

// Llrint.
//
// It panics if llrint is unavailable at run time;
// use [TryLlrint] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557360-llrint
func Llrint(arg0 float64) int64 {
	result, callErr := TryLlrint(arg0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _llrintfSymbol uintptr
var _llrintfErr error

// TryLlrintf is like [Llrintf] but returns an error
// instead of panicking if llrintf is unavailable at run time.
func TryLlrintf(arg0 float32) (int64, error) {
	if _llrintfSymbol == 0 {
		return 0, symbolCallError("llrintf", "10.10", _llrintfErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float32bits(arg0))
	_r1, _, _ := appleffi.Call(_llrintfSymbol, 1, &_args, 0x1)
	return int64(_r1), nil
}

// Llrintf.
//
// It panics if llrintf is unavailable at run time;
// use [TryLlrintf] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557166-llrintf
func Llrintf(arg0 float32) int64 {
	result, callErr := TryLlrintf(arg0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _llrintlSymbol uintptr
var _llrintlErr error

// TryLlrintl is like [Llrintl] but returns an error
// instead of panicking if llrintl is unavailable at run time.
func TryLlrintl(arg0 float64) (int64, error) {
	if _llrintlSymbol == 0 {
		return 0, symbolCallError("llrintl", "10.10", _llrintlErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float64bits(arg0))
	_r1, _, _ := appleffi.Call(_llrintlSymbol, 1, &_args, 0x1)
	return int64(_r1), nil
}

// Llrintl.
//
// It panics if llrintl is unavailable at run time;
// use [TryLlrintl] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557320-llrintl
func Llrintl(arg0 float64) int64 {
	result, callErr := TryLlrintl(arg0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _llroundSymbol uintptr
var _llroundErr error

// TryLlround is like [Llround] but returns an error
// instead of panicking if llround is unavailable at run time.
func TryLlround(arg0 float64) (int64, error) {
	if _llroundSymbol == 0 {
		return 0, symbolCallError("llround", "10.10", _llroundErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float64bits(arg0))
	_r1, _, _ := appleffi.Call(_llroundSymbol, 1, &_args, 0x1)
	return int64(_r1), nil
}

// Llround.
//
// It panics if llround is unavailable at run time;
// use [TryLlround] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557265-llround
func Llround(arg0 float64) int64 {
	result, callErr := TryLlround(arg0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _llroundfSymbol uintptr
var _llroundfErr error

// TryLlroundf is like [Llroundf] but returns an error
// instead of panicking if llroundf is unavailable at run time.
func TryLlroundf(arg0 float32) (int64, error) {
	if _llroundfSymbol == 0 {
		return 0, symbolCallError("llroundf", "10.10", _llroundfErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float32bits(arg0))
	_r1, _, _ := appleffi.Call(_llroundfSymbol, 1, &_args, 0x1)
	return int64(_r1), nil
}

// Llroundf.
//
// It panics if llroundf is unavailable at run time;
// use [TryLlroundf] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557367-llroundf
func Llroundf(arg0 float32) int64 {
	result, callErr := TryLlroundf(arg0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _llroundlSymbol uintptr
var _llroundlErr error

// TryLlroundl is like [Llroundl] but returns an error
// instead of panicking if llroundl is unavailable at run time.
func TryLlroundl(arg0 float64) (int64, error) {
	if _llroundlSymbol == 0 {
		return 0, symbolCallError("llroundl", "10.10", _llroundlErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float64bits(arg0))
	_r1, _, _ := appleffi.Call(_llroundlSymbol, 1, &_args, 0x1)
	return int64(_r1), nil
}

// Llroundl.
//
// It panics if llroundl is unavailable at run time;
// use [TryLlroundl] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557335-llroundl
func Llroundl(arg0 float64) int64 {
	result, callErr := TryLlroundl(arg0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _lock_set_createSymbol uintptr
var _lock_set_createErr error

// TryLock_set_create is like [Lock_set_create] but returns an error
// instead of panicking if lock_set_create is unavailable at run time.
func TryLock_set_create(task Task_t, new_lock_set *Lock_set_t, n_ulocks int32, policy int32) (Kern_return_t, error) {
	if _lock_set_createSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("lock_set_create", "10.0", _lock_set_createErr)
	}
	_r1 := appleffi.Call4(_lock_set_createSymbol, uintptr(task), uintptr(unsafe.Pointer(new_lock_set)), uintptr(n_ulocks), uintptr(policy))
	return Kern_return_t(_r1), nil
}

// Lock_set_create.
//
// It panics if lock_set_create is unavailable at run time;
// use [TryLock_set_create] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1537690-lock_set_create
func Lock_set_create(task Task_t, new_lock_set *Lock_set_t, n_ulocks int32, policy int32) Kern_return_t {
	result, callErr := TryLock_set_create(task, new_lock_set, n_ulocks, policy)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _lock_set_destroySymbol uintptr
var _lock_set_destroyErr error

// TryLock_set_destroy is like [Lock_set_destroy] but returns an error
// instead of panicking if lock_set_destroy is unavailable at run time.
func TryLock_set_destroy(task Task_t, lock_set Lock_set_t) (Kern_return_t, error) {
	if _lock_set_destroySymbol == 0 {
		return *new(Kern_return_t), symbolCallError("lock_set_destroy", "10.0", _lock_set_destroyErr)
	}
	_r1 := appleffi.Call2(_lock_set_destroySymbol, uintptr(task), uintptr(lock_set))
	return Kern_return_t(_r1), nil
}

// Lock_set_destroy.
//
// It panics if lock_set_destroy is unavailable at run time;
// use [TryLock_set_destroy] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1537941-lock_set_destroy
func Lock_set_destroy(task Task_t, lock_set Lock_set_t) Kern_return_t {
	result, callErr := TryLock_set_destroy(task, lock_set)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _log10Symbol uintptr
var _log10Err error

// TryLog10 is like [Log10] but returns an error
// instead of panicking if log10 is unavailable at run time.
func TryLog10(arg0 float64) (float64, error) {
	if _log10Symbol == 0 {
		return 0.0, symbolCallError("log10", "10.10", _log10Err)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float64bits(arg0))
	_, _rf1 := appleffi.CallFloat(_log10Symbol, 1, &_args, 0x1)
	return math.Float64frombits(uint64(_rf1)), nil
}

// Log10.
//
// It panics if log10 is unavailable at run time;
// use [TryLog10] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557202-log10
func Log10(arg0 float64) float64 {
	result, callErr := TryLog10(arg0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _log10fSymbol uintptr
var _log10fErr error

// TryLog10f is like [Log10f] but returns an error
// instead of panicking if log10f is unavailable at run time.
func TryLog10f(arg0 float32) (float32, error) {
	if _log10fSymbol == 0 {
		return 0.0, symbolCallError("log10f", "10.9", _log10fErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float32bits(arg0))
	_, _rf1 := appleffi.CallFloat(_log10fSymbol, 1, &_args, 0x1)
	return math.Float32frombits(uint32(_rf1)), nil
}

// Log10f.
//
// It panics if log10f is unavailable at run time;
// use [TryLog10f] to get an error instead.
//
// Introduced in macOS 10.9.
//
// See: https://developer.apple.com/documentation/kernel/1532188-log10f
func Log10f(arg0 float32) float32 {
	result, callErr := TryLog10f(arg0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _log10lSymbol uintptr
var _log10lErr error

// TryLog10l is like [Log10l] but returns an error
// instead of panicking if log10l is unavailable at run time.
func TryLog10l(arg0 float64) (float64, error) {
	if _log10lSymbol == 0 {
		return 0.0, symbolCallError("log10l", "10.10", _log10lErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float64bits(arg0))
	_, _rf1 := appleffi.CallFloat(_log10lSymbol, 1, &_args, 0x1)
	return math.Float64frombits(uint64(_rf1)), nil
}

// Log10l.
//
// It panics if log10l is unavailable at run time;
// use [TryLog10l] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557363-log10l
func Log10l(arg0 float64) float64 {
	result, callErr := TryLog10l(arg0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _log1pSymbol uintptr
var _log1pErr error

// TryLog1p is like [Log1p] but returns an error
// instead of panicking if log1p is unavailable at run time.
func TryLog1p(arg0 float64) (float64, error) {
	if _log1pSymbol == 0 {
		return 0.0, symbolCallError("log1p", "10.10", _log1pErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float64bits(arg0))
	_, _rf1 := appleffi.CallFloat(_log1pSymbol, 1, &_args, 0x1)
	return math.Float64frombits(uint64(_rf1)), nil
}

// Log1p.
//
// It panics if log1p is unavailable at run time;
// use [TryLog1p] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557187-log1p
func Log1p(arg0 float64) float64 {
	result, callErr := TryLog1p(arg0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _log1pfSymbol uintptr
var _log1pfErr error

// TryLog1pf is like [Log1pf] but returns an error
// instead of panicking if log1pf is unavailable at run time.
func TryLog1pf(arg0 float32) (float32, error) {
	if _log1pfSymbol == 0 {
		return 0.0, symbolCallError("log1pf", "10.10", _log1pfErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float32bits(arg0))
	_, _rf1 := appleffi.CallFloat(_log1pfSymbol, 1, &_args, 0x1)
	return math.Float32frombits(uint32(_rf1)), nil
}

// Log1pf.
//
// It panics if log1pf is unavailable at run time;
// use [TryLog1pf] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557337-log1pf
func Log1pf(arg0 float32) float32 {
	result, callErr := TryLog1pf(arg0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _log1plSymbol uintptr
var _log1plErr error

// TryLog1pl is like [Log1pl] but returns an error
// instead of panicking if log1pl is unavailable at run time.
func TryLog1pl(arg0 float64) (float64, error) {
	if _log1plSymbol == 0 {
		return 0.0, symbolCallError("log1pl", "10.10", _log1plErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float64bits(arg0))
	_, _rf1 := appleffi.CallFloat(_log1plSymbol, 1, &_args, 0x1)
	return math.Float64frombits(uint64(_rf1)), nil
}

// Log1pl.
//
// It panics if log1pl is unavailable at run time;
// use [TryLog1pl] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557274-log1pl
func Log1pl(arg0 float64) float64 {
	result, callErr := TryLog1pl(arg0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _log2Symbol uintptr
var _log2Err error

// TryLog2 is like [Log2] but returns an error
// instead of panicking if log2 is unavailable at run time.
func TryLog2(arg0 float64) (float64, error) {
	if _log2Symbol == 0 {
		return 0.0, symbolCallError("log2", "10.10", _log2Err)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float64bits(arg0))
	_, _rf1 := appleffi.CallFloat(_log2Symbol, 1, &_args, 0x1)
	return math.Float64frombits(uint64(_rf1)), nil
}

// Log2.
//
// It panics if log2 is unavailable at run time;
// use [TryLog2] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557246-log2
func Log2(arg0 float64) float64 {
	result, callErr := TryLog2(arg0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _log2fSymbol uintptr
var _log2fErr error

// TryLog2f is like [Log2f] but returns an error
// instead of panicking if log2f is unavailable at run time.
func TryLog2f(arg0 float32) (float32, error) {
	if _log2fSymbol == 0 {
		return 0.0, symbolCallError("log2f", "10.10", _log2fErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float32bits(arg0))
	_, _rf1 := appleffi.CallFloat(_log2fSymbol, 1, &_args, 0x1)
	return math.Float32frombits(uint32(_rf1)), nil
}

// Log2f.
//
// It panics if log2f is unavailable at run time;
// use [TryLog2f] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557332-log2f
func Log2f(arg0 float32) float32 {
	result, callErr := TryLog2f(arg0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _log2lSymbol uintptr
var _log2lErr error

// TryLog2l is like [Log2l] but returns an error
// instead of panicking if log2l is unavailable at run time.
func TryLog2l(arg0 float64) (float64, error) {
	if _log2lSymbol == 0 {
		return 0.0, symbolCallError("log2l", "10.10", _log2lErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float64bits(arg0))
	_, _rf1 := appleffi.CallFloat(_log2lSymbol, 1, &_args, 0x1)
	return math.Float64frombits(uint64(_rf1)), nil
}

// Log2l.
//
// It panics if log2l is unavailable at run time;
// use [TryLog2l] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557169-log2l
func Log2l(arg0 float64) float64 {
	result, callErr := TryLog2l(arg0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _logbSymbol uintptr
var _logbErr error

// TryLogb is like [Logb] but returns an error
// instead of panicking if logb is unavailable at run time.
func TryLogb(arg0 float64) (float64, error) {
	if _logbSymbol == 0 {
		return 0.0, symbolCallError("logb", "10.10", _logbErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float64bits(arg0))
	_, _rf1 := appleffi.CallFloat(_logbSymbol, 1, &_args, 0x1)
	return math.Float64frombits(uint64(_rf1)), nil
}

// Logb.
//
// It panics if logb is unavailable at run time;
// use [TryLogb] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557235-logb
func Logb(arg0 float64) float64 {
	result, callErr := TryLogb(arg0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _logbfSymbol uintptr
var _logbfErr error

// TryLogbf is like [Logbf] but returns an error
// instead of panicking if logbf is unavailable at run time.
func TryLogbf(arg0 float32) (float32, error) {
	if _logbfSymbol == 0 {
		return 0.0, symbolCallError("logbf", "10.10", _logbfErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float32bits(arg0))
	_, _rf1 := appleffi.CallFloat(_logbfSymbol, 1, &_args, 0x1)
	return math.Float32frombits(uint32(_rf1)), nil
}

// Logbf.
//
// It panics if logbf is unavailable at run time;
// use [TryLogbf] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557288-logbf
func Logbf(arg0 float32) float32 {
	result, callErr := TryLogbf(arg0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _logblSymbol uintptr
var _logblErr error

// TryLogbl is like [Logbl] but returns an error
// instead of panicking if logbl is unavailable at run time.
func TryLogbl(arg0 float64) (float64, error) {
	if _logblSymbol == 0 {
		return 0.0, symbolCallError("logbl", "10.10", _logblErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float64bits(arg0))
	_, _rf1 := appleffi.CallFloat(_logblSymbol, 1, &_args, 0x1)
	return math.Float64frombits(uint64(_rf1)), nil
}

// Logbl.
//
// It panics if logbl is unavailable at run time;
// use [TryLogbl] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557168-logbl
func Logbl(arg0 float64) float64 {
	result, callErr := TryLogbl(arg0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _logfSymbol uintptr
var _logfErr error

// TryLogf is like [Logf] but returns an error
// instead of panicking if logf is unavailable at run time.
func TryLogf(arg0 float32) (float32, error) {
	if _logfSymbol == 0 {
		return 0.0, symbolCallError("logf", "10.9", _logfErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float32bits(arg0))
	_, _rf1 := appleffi.CallFloat(_logfSymbol, 1, &_args, 0x1)
	return math.Float32frombits(uint32(_rf1)), nil
}

// Logf.
//
// It panics if logf is unavailable at run time;
// use [TryLogf] to get an error instead.
//
// Introduced in macOS 10.9.
//
// See: https://developer.apple.com/documentation/kernel/1532186-logf
func Logf(arg0 float32) float32 {
	result, callErr := TryLogf(arg0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _loglSymbol uintptr
var _loglErr error

// TryLogl is like [Logl] but returns an error
// instead of panicking if logl is unavailable at run time.
func TryLogl(arg0 float64) (float64, error) {
	if _loglSymbol == 0 {
		return 0.0, symbolCallError("logl", "10.10", _loglErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float64bits(arg0))
	_, _rf1 := appleffi.CallFloat(_loglSymbol, 1, &_args, 0x1)
	return math.Float64frombits(uint64(_rf1)), nil
}

// Logl.
//
// It panics if logl is unavailable at run time;
// use [TryLogl] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557184-logl
func Logl(arg0 float64) float64 {
	result, callErr := TryLogl(arg0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _lrintSymbol uintptr
var _lrintErr error

// TryLrint is like [Lrint] but returns an error
// instead of panicking if lrint is unavailable at run time.
func TryLrint(arg0 float64) (int, error) {
	if _lrintSymbol == 0 {
		return 0, symbolCallError("lrint", "10.10", _lrintErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float64bits(arg0))
	_r1, _, _ := appleffi.Call(_lrintSymbol, 1, &_args, 0x1)
	return int(_r1), nil
}

// Lrint.
//
// It panics if lrint is unavailable at run time;
// use [TryLrint] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557305-lrint
func Lrint(arg0 float64) int {
	result, callErr := TryLrint(arg0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _lrintfSymbol uintptr
var _lrintfErr error

// TryLrintf is like [Lrintf] but returns an error
// instead of panicking if lrintf is unavailable at run time.
func TryLrintf(arg0 float32) (int, error) {
	if _lrintfSymbol == 0 {
		return 0, symbolCallError("lrintf", "10.10", _lrintfErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float32bits(arg0))
	_r1, _, _ := appleffi.Call(_lrintfSymbol, 1, &_args, 0x1)
	return int(_r1), nil
}

// Lrintf.
//
// It panics if lrintf is unavailable at run time;
// use [TryLrintf] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557142-lrintf
func Lrintf(arg0 float32) int {
	result, callErr := TryLrintf(arg0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _lrintlSymbol uintptr
var _lrintlErr error

// TryLrintl is like [Lrintl] but returns an error
// instead of panicking if lrintl is unavailable at run time.
func TryLrintl(arg0 float64) (int, error) {
	if _lrintlSymbol == 0 {
		return 0, symbolCallError("lrintl", "10.10", _lrintlErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float64bits(arg0))
	_r1, _, _ := appleffi.Call(_lrintlSymbol, 1, &_args, 0x1)
	return int(_r1), nil
}

// Lrintl.
//
// It panics if lrintl is unavailable at run time;
// use [TryLrintl] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557180-lrintl
func Lrintl(arg0 float64) int {
	result, callErr := TryLrintl(arg0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _lroundSymbol uintptr
var _lroundErr error

// TryLround is like [Lround] but returns an error
// instead of panicking if lround is unavailable at run time.
func TryLround(arg0 float64) (int, error) {
	if _lroundSymbol == 0 {
		return 0, symbolCallError("lround", "10.10", _lroundErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float64bits(arg0))
	_r1, _, _ := appleffi.Call(_lroundSymbol, 1, &_args, 0x1)
	return int(_r1), nil
}

// Lround.
//
// It panics if lround is unavailable at run time;
// use [TryLround] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557329-lround
func Lround(arg0 float64) int {
	result, callErr := TryLround(arg0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _lroundfSymbol uintptr
var _lroundfErr error

// TryLroundf is like [Lroundf] but returns an error
// instead of panicking if lroundf is unavailable at run time.
func TryLroundf(arg0 float32) (int, error) {
	if _lroundfSymbol == 0 {
		return 0, symbolCallError("lroundf", "10.10", _lroundfErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float32bits(arg0))
	_r1, _, _ := appleffi.Call(_lroundfSymbol, 1, &_args, 0x1)
	return int(_r1), nil
}

// Lroundf.
//
// It panics if lroundf is unavailable at run time;
// use [TryLroundf] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557186-lroundf
func Lroundf(arg0 float32) int {
	result, callErr := TryLroundf(arg0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _lroundlSymbol uintptr
var _lroundlErr error

// TryLroundl is like [Lroundl] but returns an error
// instead of panicking if lroundl is unavailable at run time.
func TryLroundl(arg0 float64) (int, error) {
	if _lroundlSymbol == 0 {
		return 0, symbolCallError("lroundl", "10.10", _lroundlErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float64bits(arg0))
	_r1, _, _ := appleffi.Call(_lroundlSymbol, 1, &_args, 0x1)
	return int(_r1), nil
}

// Lroundl.
//
// It panics if lroundl is unavailable at run time;
// use [TryLroundl] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557342-lroundl
func Lroundl(arg0 float64) int {
	result, callErr := TryLroundl(arg0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mach_absolute_timeSymbol uintptr
var _mach_absolute_timeErr error

// TryMach_absolute_time is like [Mach_absolute_time] but returns an error
// instead of panicking if mach_absolute_time is unavailable at run time.
func TryMach_absolute_time() (uint64, error) {
	if _mach_absolute_timeSymbol == 0 {
		return 0, symbolCallError("mach_absolute_time", "10.0", _mach_absolute_timeErr)
	}
	_r1 := appleffi.Call0(_mach_absolute_timeSymbol)
	return uint64(_r1), nil
}

// Mach_absolute_time returns current value of a clock that increments monotonically in tick units (starting at an arbitrary point), this clock does not increment while the system is asleep.
//
// It panics if mach_absolute_time is unavailable at run time;
// use [TryMach_absolute_time] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1462446-mach_absolute_time
func Mach_absolute_time() uint64 {
	result, callErr := TryMach_absolute_time()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mach_approximate_timeSymbol uintptr
var _mach_approximate_timeErr error

// TryMach_approximate_time is like [Mach_approximate_time] but returns an error
// instead of panicking if mach_approximate_time is unavailable at run time.
func TryMach_approximate_time() (uint64, error) {
	if _mach_approximate_timeSymbol == 0 {
		return 0, symbolCallError("mach_approximate_time", "10.10", _mach_approximate_timeErr)
	}
	_r1 := appleffi.Call0(_mach_approximate_timeSymbol)
	return uint64(_r1), nil
}

// Mach_approximate_time.
//
// It panics if mach_approximate_time is unavailable at run time;
// use [TryMach_approximate_time] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1462443-mach_approximate_time
func Mach_approximate_time() uint64 {
	result, callErr := TryMach_approximate_time()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mach_continuous_approximate_timeSymbol uintptr
var _mach_continuous_approximate_timeErr error

// TryMach_continuous_approximate_time is like [Mach_continuous_approximate_time] but returns an error
// instead of panicking if mach_continuous_approximate_time is unavailable at run time.
func TryMach_continuous_approximate_time() (uint64, error) {
	if _mach_continuous_approximate_timeSymbol == 0 {
		return 0, symbolCallError("mach_continuous_approximate_time", "10.12", _mach_continuous_approximate_timeErr)
	}
	_r1 := appleffi.Call0(_mach_continuous_approximate_timeSymbol)
	return uint64(_r1), nil
}

// Mach_continuous_approximate_time.
//
// It panics if mach_continuous_approximate_time is unavailable at run time;
// use [TryMach_continuous_approximate_time] to get an error instead.
//
// Introduced in macOS 10.12.
//
// See: https://developer.apple.com/documentation/kernel/1646198-mach_continuous_approximate_time
func Mach_continuous_approximate_time() uint64 {
	result, callErr := TryMach_continuous_approximate_time()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mach_continuous_timeSymbol uintptr
var _mach_continuous_timeErr error

// TryMach_continuous_time is like [Mach_continuous_time] but returns an error
// instead of panicking if mach_continuous_time is unavailable at run time.
func TryMach_continuous_time() (uint64, error) {
	if _mach_continuous_timeSymbol == 0 {
		return 0, symbolCallError("mach_continuous_time", "10.12", _mach_continuous_timeErr)
	}
	_r1 := appleffi.Call0(_mach_continuous_timeSymbol)
	return uint64(_r1), nil
}

// Mach_continuous_time returns current value of a clock that increments monotonically in tick units (starting at an arbitrary point), including while the system is asleep.
//
// It panics if mach_continuous_time is unavailable at run time;
// use [TryMach_continuous_time] to get an error instead.
//
// Introduced in macOS 10.12.
//
// See: https://developer.apple.com/documentation/kernel/1646199-mach_continuous_time
func Mach_continuous_time() uint64 {
	result, callErr := TryMach_continuous_time()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mach_generate_activity_idSymbol uintptr
var _mach_generate_activity_idErr error

// TryMach_generate_activity_id is like [Mach_generate_activity_id] but returns an error
// instead of panicking if mach_generate_activity_id is unavailable at run time.
func TryMach_generate_activity_id(target Mach_port_name_t, count int32, activity_id *uint64) (Kern_return_t, error) {
	if _mach_generate_activity_idSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("mach_generate_activity_id", "", _mach_generate_activity_idErr)
	}
	_r1 := appleffi.Call3(_mach_generate_activity_idSymbol, uintptr(target), uintptr(count), uintptr(unsafe.Pointer(activity_id)))
	return Kern_return_t(_r1), nil
}

// Mach_generate_activity_id.
//
// It panics if mach_generate_activity_id is unavailable at run time;
// use [TryMach_generate_activity_id] to get an error instead.
func Mach_generate_activity_id(target Mach_port_name_t, count int32, activity_id *uint64) Kern_return_t {
	result, callErr := TryMach_generate_activity_id(target, count, activity_id)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mach_host_selfSymbol uintptr
var _mach_host_selfErr error

// TryMach_host_self is like [Mach_host_self] but returns an error
// instead of panicking if mach_host_self is unavailable at run time.
func TryMach_host_self() (uint32, error) {
	if _mach_host_selfSymbol == 0 {
		return 0, symbolCallError("mach_host_self", "", _mach_host_selfErr)
	}
	_r1 := appleffi.Call0(_mach_host_selfSymbol)
	return uint32(_r1), nil
}

// Mach_host_self.
//
// It panics if mach_host_self is unavailable at run time;
// use [TryMach_host_self] to get an error instead.
func Mach_host_self() uint32 {
	result, callErr := TryMach_host_self()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mach_make_memory_entrySymbol uintptr
var _mach_make_memory_entryErr error

// TryMach_make_memory_entry is like [Mach_make_memory_entry] but returns an error
// instead of panicking if mach_make_memory_entry is unavailable at run time.
func TryMach_make_memory_entry(target_task uint32, size *Vm_size_t, offset Vm_offset_t, permission Vm_prot_t, object_handle *Mem_entry_name_port_t, parent_entry Mem_entry_name_port_t) (Kern_return_t, error) {
	if _mach_make_memory_entrySymbol == 0 {
		return *new(Kern_return_t), symbolCallError("mach_make_memory_entry", "10.0", _mach_make_memory_entryErr)
	}
	_r1 := appleffi.Call6(_mach_make_memory_entrySymbol, uintptr(target_task), uintptr(unsafe.Pointer(size)), uintptr(offset), uintptr(permission), uintptr(unsafe.Pointer(object_handle)), uintptr(parent_entry))
	return Kern_return_t(_r1), nil
}

// Mach_make_memory_entry.
//
// It panics if mach_make_memory_entry is unavailable at run time;
// use [TryMach_make_memory_entry] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1585446-mach_make_memory_entry
func Mach_make_memory_entry(target_task uint32, size *Vm_size_t, offset Vm_offset_t, permission Vm_prot_t, object_handle *Mem_entry_name_port_t, parent_entry Mem_entry_name_port_t) Kern_return_t {
	result, callErr := TryMach_make_memory_entry(target_task, size, offset, permission, object_handle, parent_entry)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mach_make_memory_entry_64Symbol uintptr
var _mach_make_memory_entry_64Err error

// TryMach_make_memory_entry_64 is like [Mach_make_memory_entry_64] but returns an error
// instead of panicking if mach_make_memory_entry_64 is unavailable at run time.
func TryMach_make_memory_entry_64(target_task uint32, size *Memory_object_size_t, offset Memory_object_offset_t, permission Vm_prot_t, object_handle *uint32, parent_entry Mem_entry_name_port_t) (Kern_return_t, error) {
	if _mach_make_memory_entry_64Symbol == 0 {
		return *new(Kern_return_t), symbolCallError("mach_make_memory_entry_64", "10.0", _mach_make_memory_entry_64Err)
	}
	_r1 := appleffi.Call6(_mach_make_memory_entry_64Symbol, uintptr(target_task), uintptr(unsafe.Pointer(size)), uintptr(offset), uintptr(permission), uintptr(unsafe.Pointer(object_handle)), uintptr(parent_entry))
	return Kern_return_t(_r1), nil
}

// Mach_make_memory_entry_64.
//
// It panics if mach_make_memory_entry_64 is unavailable at run time;
// use [TryMach_make_memory_entry_64] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1585405-mach_make_memory_entry_64
func Mach_make_memory_entry_64(target_task uint32, size *Memory_object_size_t, offset Memory_object_offset_t, permission Vm_prot_t, object_handle *uint32, parent_entry Mem_entry_name_port_t) Kern_return_t {
	result, callErr := TryMach_make_memory_entry_64(target_task, size, offset, permission, object_handle, parent_entry)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mach_memory_entry_access_trackingSymbol uintptr
var _mach_memory_entry_access_trackingErr error

// TryMach_memory_entry_access_tracking is like [Mach_memory_entry_access_tracking] but returns an error
// instead of panicking if mach_memory_entry_access_tracking is unavailable at run time.
func TryMach_memory_entry_access_tracking(mem_entry Mem_entry_name_port_t, access_tracking *int32, access_tracking_reads *uint32, access_tracking_writes *uint32) (Kern_return_t, error) {
	if _mach_memory_entry_access_trackingSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("mach_memory_entry_access_tracking", "10.14", _mach_memory_entry_access_trackingErr)
	}
	_r1 := appleffi.Call4(_mach_memory_entry_access_trackingSymbol, uintptr(mem_entry), uintptr(unsafe.Pointer(access_tracking)), uintptr(unsafe.Pointer(access_tracking_reads)), uintptr(unsafe.Pointer(access_tracking_writes)))
	return Kern_return_t(_r1), nil
}

// Mach_memory_entry_access_tracking.
//
// It panics if mach_memory_entry_access_tracking is unavailable at run time;
// use [TryMach_memory_entry_access_tracking] to get an error instead.
//
// Introduced in macOS 10.14.
//
// See: https://developer.apple.com/documentation/kernel/2967371-mach_memory_entry_access_trackin
func Mach_memory_entry_access_tracking(mem_entry Mem_entry_name_port_t, access_tracking *int32, access_tracking_reads *uint32, access_tracking_writes *uint32) Kern_return_t {
	result, callErr := TryMach_memory_entry_access_tracking(mem_entry, access_tracking, access_tracking_reads, access_tracking_writes)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mach_memory_entry_ownershipSymbol uintptr
var _mach_memory_entry_ownershipErr error

// TryMach_memory_entry_ownership is like [Mach_memory_entry_ownership] but returns an error
// instead of panicking if mach_memory_entry_ownership is unavailable at run time.
func TryMach_memory_entry_ownership(mem_entry Mem_entry_name_port_t, owner Task_t, ledger_tag int32, ledger_flags int32) (Kern_return_t, error) {
	if _mach_memory_entry_ownershipSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("mach_memory_entry_ownership", "10.15", _mach_memory_entry_ownershipErr)
	}
	_r1 := appleffi.Call4(_mach_memory_entry_ownershipSymbol, uintptr(mem_entry), uintptr(owner), uintptr(ledger_tag), uintptr(ledger_flags))
	return Kern_return_t(_r1), nil
}

// Mach_memory_entry_ownership.
//
// It panics if mach_memory_entry_ownership is unavailable at run time;
// use [TryMach_memory_entry_ownership] to get an error instead.
//
// Introduced in macOS 10.15.
//
// See: https://developer.apple.com/documentation/kernel/3143277-mach_memory_entry_ownership
func Mach_memory_entry_ownership(mem_entry Mem_entry_name_port_t, owner Task_t, ledger_tag int32, ledger_flags int32) Kern_return_t {
	result, callErr := TryMach_memory_entry_ownership(mem_entry, owner, ledger_tag, ledger_flags)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mach_memory_entry_purgable_controlSymbol uintptr
var _mach_memory_entry_purgable_controlErr error

// TryMach_memory_entry_purgable_control is like [Mach_memory_entry_purgable_control] but returns an error
// instead of panicking if mach_memory_entry_purgable_control is unavailable at run time.
func TryMach_memory_entry_purgable_control(mem_entry Mem_entry_name_port_t, control Vm_purgable_t, state *int32) (Kern_return_t, error) {
	if _mach_memory_entry_purgable_controlSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("mach_memory_entry_purgable_control", "10.14", _mach_memory_entry_purgable_controlErr)
	}
	_r1 := appleffi.Call3(_mach_memory_entry_purgable_controlSymbol, uintptr(mem_entry), uintptr(control), uintptr(unsafe.Pointer(state)))
	return Kern_return_t(_r1), nil
}

// Mach_memory_entry_purgable_control.
//
// It panics if mach_memory_entry_purgable_control is unavailable at run time;
// use [TryMach_memory_entry_purgable_control] to get an error instead.
//
// Introduced in macOS 10.14.
//
// See: https://developer.apple.com/documentation/kernel/2967372-mach_memory_entry_purgable_contr
func Mach_memory_entry_purgable_control(mem_entry Mem_entry_name_port_t, control Vm_purgable_t, state *int32) Kern_return_t {
	result, callErr := TryMach_memory_entry_purgable_control(mem_entry, control, state)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mach_memory_infoSymbol uintptr
var _mach_memory_infoErr error

// TryMach_memory_info is like [Mach_memory_info] but returns an error
// instead of panicking if mach_memory_info is unavailable at run time.
func TryMach_memory_info(host uint32, names *Mach_zone_name_array_t, namesCnt *Mach_msg_type_number_t, info *Mach_zone_info_array_t, infoCnt *Mach_msg_type_number_t, memory_info *Mach_memory_info_array_t, memory_infoCnt *Mach_msg_type_number_t) (Kern_return_t, error) {
	if _mach_memory_infoSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("mach_memory_info", "10.11", _mach_memory_infoErr)
	}
	_r1 := appleffi.Call7(_mach_memory_infoSymbol, uintptr(host), uintptr(unsafe.Pointer(names)), uintptr(unsafe.Pointer(namesCnt)), uintptr(unsafe.Pointer(info)), uintptr(unsafe.Pointer(infoCnt)), uintptr(unsafe.Pointer(memory_info)), uintptr(unsafe.Pointer(memory_infoCnt)))
	return Kern_return_t(_r1), nil
}

// Mach_memory_info.
//
// It panics if mach_memory_info is unavailable at run time;
// use [TryMach_memory_info] to get an error instead.
//
// Introduced in macOS 10.11.
//
// See: https://developer.apple.com/documentation/kernel/1502832-mach_memory_info
func Mach_memory_info(host uint32, names *Mach_zone_name_array_t, namesCnt *Mach_msg_type_number_t, info *Mach_zone_info_array_t, infoCnt *Mach_msg_type_number_t, memory_info *Mach_memory_info_array_t, memory_infoCnt *Mach_msg_type_number_t) Kern_return_t {
	result, callErr := TryMach_memory_info(host, names, namesCnt, info, infoCnt, memory_info, memory_infoCnt)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mach_memory_object_memory_entrySymbol uintptr
var _mach_memory_object_memory_entryErr error

// TryMach_memory_object_memory_entry is like [Mach_memory_object_memory_entry] but returns an error
// instead of panicking if mach_memory_object_memory_entry is unavailable at run time.
func TryMach_memory_object_memory_entry(host Host_t, internal Boolean_t, size Vm_size_t, permission Vm_prot_t, pager Memory_object_t, entry_handle *uint32) (Kern_return_t, error) {
	if _mach_memory_object_memory_entrySymbol == 0 {
		return *new(Kern_return_t), symbolCallError("mach_memory_object_memory_entry", "10.0", _mach_memory_object_memory_entryErr)
	}
	_r1 := appleffi.Call6(_mach_memory_object_memory_entrySymbol, uintptr(host), uintptr(internal), uintptr(size), uintptr(permission), uintptr(pager), uintptr(unsafe.Pointer(entry_handle)))
	return Kern_return_t(_r1), nil
}

// Mach_memory_object_memory_entry.
//
// It panics if mach_memory_object_memory_entry is unavailable at run time;
// use [TryMach_memory_object_memory_entry] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1502680-mach_memory_object_memory_entry
func Mach_memory_object_memory_entry(host Host_t, internal Boolean_t, size Vm_size_t, permission Vm_prot_t, pager Memory_object_t, entry_handle *uint32) Kern_return_t {
	result, callErr := TryMach_memory_object_memory_entry(host, internal, size, permission, pager, entry_handle)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mach_memory_object_memory_entry_64Symbol uintptr
var _mach_memory_object_memory_entry_64Err error

// TryMach_memory_object_memory_entry_64 is like [Mach_memory_object_memory_entry_64] but returns an error
// instead of panicking if mach_memory_object_memory_entry_64 is unavailable at run time.
func TryMach_memory_object_memory_entry_64(host Host_t, internal Boolean_t, size Memory_object_size_t, permission Vm_prot_t, pager Memory_object_t, entry_handle *uint32) (Kern_return_t, error) {
	if _mach_memory_object_memory_entry_64Symbol == 0 {
		return *new(Kern_return_t), symbolCallError("mach_memory_object_memory_entry_64", "10.0", _mach_memory_object_memory_entry_64Err)
	}
	_r1 := appleffi.Call6(_mach_memory_object_memory_entry_64Symbol, uintptr(host), uintptr(internal), uintptr(size), uintptr(permission), uintptr(pager), uintptr(unsafe.Pointer(entry_handle)))
	return Kern_return_t(_r1), nil
}

// Mach_memory_object_memory_entry_64.
//
// It panics if mach_memory_object_memory_entry_64 is unavailable at run time;
// use [TryMach_memory_object_memory_entry_64] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1502560-mach_memory_object_memory_entry_
func Mach_memory_object_memory_entry_64(host Host_t, internal Boolean_t, size Memory_object_size_t, permission Vm_prot_t, pager Memory_object_t, entry_handle *uint32) Kern_return_t {
	result, callErr := TryMach_memory_object_memory_entry_64(host, internal, size, permission, pager, entry_handle)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mach_msgSymbol uintptr
var _mach_msgErr error

// TryMach_msg is like [Mach_msg] but returns an error
// instead of panicking if mach_msg is unavailable at run time.
func TryMach_msg(msg unsafe.Pointer, option Mach_msg_option_t, send_size Mach_msg_size_t, rcv_size Mach_msg_size_t, rcv_name Mach_port_name_t, timeout Mach_msg_timeout_t, notify Mach_port_name_t) (Mach_msg_return_t, error) {
	if _mach_msgSymbol == 0 {
		return *new(Mach_msg_return_t), symbolCallError("mach_msg", "", _mach_msgErr)
	}
	_r1 := appleffi.Call7(_mach_msgSymbol, uintptr(msg), uintptr(option), uintptr(send_size), uintptr(rcv_size), uintptr(rcv_name), uintptr(timeout), uintptr(notify))
	return Mach_msg_return_t(_r1), nil
}

// Mach_msg.
//
// It panics if mach_msg is unavailable at run time;
// use [TryMach_msg] to get an error instead.
func Mach_msg(msg unsafe.Pointer, option Mach_msg_option_t, send_size Mach_msg_size_t, rcv_size Mach_msg_size_t, rcv_name Mach_port_name_t, timeout Mach_msg_timeout_t, notify Mach_port_name_t) Mach_msg_return_t {
	result, callErr := TryMach_msg(msg, option, send_size, rcv_size, rcv_name, timeout, notify)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mach_msg_overwriteSymbol uintptr
var _mach_msg_overwriteErr error

// TryMach_msg_overwrite is like [Mach_msg_overwrite] but returns an error
// instead of panicking if mach_msg_overwrite is unavailable at run time.
func TryMach_msg_overwrite(msg unsafe.Pointer, option Mach_msg_option_t, send_size Mach_msg_size_t, rcv_size Mach_msg_size_t, rcv_name Mach_port_name_t, timeout Mach_msg_timeout_t, notify Mach_port_name_t, rcv_msg unsafe.Pointer, rcv_limit Mach_msg_size_t) (Mach_msg_return_t, error) {
	if _mach_msg_overwriteSymbol == 0 {
		return *new(Mach_msg_return_t), symbolCallError("mach_msg_overwrite", "10.0", _mach_msg_overwriteErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	var _pinner runtime.Pinner
	defer _pinner.Unpin()
	if msg != nil {
		_pinner.Pin(msg)
	}
	if rcv_msg != nil {
		_pinner.Pin(rcv_msg)
	}
	_args[0] = uintptr(msg)
	_args[1] = uintptr(option)
	_args[2] = uintptr(send_size)
	_args[3] = uintptr(rcv_size)
	_args[4] = uintptr(rcv_name)
	_args[5] = uintptr(timeout)
	_args[6] = uintptr(notify)
	_args[7] = uintptr(rcv_msg)
	_args[8] = uintptr(rcv_limit)
	_r1, _, _ := appleffi.CallWidths(_mach_msg_overwriteSymbol, 9, &_args, 0, 0x33ffc)
	return Mach_msg_return_t(_r1), nil
}

// Mach_msg_overwrite.
//
// It panics if mach_msg_overwrite is unavailable at run time;
// use [TryMach_msg_overwrite] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1528967-mach_msg_overwrite
func Mach_msg_overwrite(msg unsafe.Pointer, option Mach_msg_option_t, send_size Mach_msg_size_t, rcv_size Mach_msg_size_t, rcv_name Mach_port_name_t, timeout Mach_msg_timeout_t, notify Mach_port_name_t, rcv_msg unsafe.Pointer, rcv_limit Mach_msg_size_t) Mach_msg_return_t {
	result, callErr := TryMach_msg_overwrite(msg, option, send_size, rcv_size, rcv_name, timeout, notify, rcv_msg, rcv_limit)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mach_port_allocateSymbol uintptr
var _mach_port_allocateErr error

// TryMach_port_allocate is like [Mach_port_allocate] but returns an error
// instead of panicking if mach_port_allocate is unavailable at run time.
func TryMach_port_allocate(task Ipc_space_t, right Mach_port_right_t, name *Mach_port_name_t) (Kern_return_t, error) {
	if _mach_port_allocateSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("mach_port_allocate", "10.0", _mach_port_allocateErr)
	}
	if name == nil {
		_r1 := appleffi.Call3(_mach_port_allocateSymbol, uintptr(task), uintptr(right), 0)
		return Kern_return_t(_r1), nil
	}
	_r1, _out := appleffi.CallOut3(_mach_port_allocateSymbol, uintptr(task), uintptr(right))
	if _r1 == 0 || _out != 0 {
		*name = Mach_port_name_t(uint32(_out))
	}
	return Kern_return_t(_r1), nil
}

// Mach_port_allocate.
//
// It panics if mach_port_allocate is unavailable at run time;
// use [TryMach_port_allocate] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1578704-mach_port_allocate
func Mach_port_allocate(task Ipc_space_t, right Mach_port_right_t, name *Mach_port_name_t) Kern_return_t {
	result, callErr := TryMach_port_allocate(task, right, name)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mach_port_allocate_fullSymbol uintptr
var _mach_port_allocate_fullErr error

// TryMach_port_allocate_full is like [Mach_port_allocate_full] but returns an error
// instead of panicking if mach_port_allocate_full is unavailable at run time.
func TryMach_port_allocate_full(task Ipc_space_t, right Mach_port_right_t, proto uint32, qos *Mach_port_qos_t, name *Mach_port_name_t) (Kern_return_t, error) {
	if _mach_port_allocate_fullSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("mach_port_allocate_full", "10.0", _mach_port_allocate_fullErr)
	}
	_r1 := appleffi.Call5(_mach_port_allocate_fullSymbol, uintptr(task), uintptr(right), uintptr(proto), uintptr(unsafe.Pointer(qos)), uintptr(unsafe.Pointer(name)))
	return Kern_return_t(_r1), nil
}

// Mach_port_allocate_full.
//
// It panics if mach_port_allocate_full is unavailable at run time;
// use [TryMach_port_allocate_full] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1578763-mach_port_allocate_full
func Mach_port_allocate_full(task Ipc_space_t, right Mach_port_right_t, proto uint32, qos *Mach_port_qos_t, name *Mach_port_name_t) Kern_return_t {
	result, callErr := TryMach_port_allocate_full(task, right, proto, qos, name)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mach_port_allocate_nameSymbol uintptr
var _mach_port_allocate_nameErr error

// TryMach_port_allocate_name is like [Mach_port_allocate_name] but returns an error
// instead of panicking if mach_port_allocate_name is unavailable at run time.
func TryMach_port_allocate_name(task Ipc_space_t, right Mach_port_right_t, name Mach_port_name_t) (Kern_return_t, error) {
	if _mach_port_allocate_nameSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("mach_port_allocate_name", "10.0", _mach_port_allocate_nameErr)
	}
	_r1 := appleffi.Call3(_mach_port_allocate_nameSymbol, uintptr(task), uintptr(right), uintptr(name))
	return Kern_return_t(_r1), nil
}

// Mach_port_allocate_name.
//
// It panics if mach_port_allocate_name is unavailable at run time;
// use [TryMach_port_allocate_name] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1578657-mach_port_allocate_name
func Mach_port_allocate_name(task Ipc_space_t, right Mach_port_right_t, name Mach_port_name_t) Kern_return_t {
	result, callErr := TryMach_port_allocate_name(task, right, name)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mach_port_allocate_qosSymbol uintptr
var _mach_port_allocate_qosErr error

// TryMach_port_allocate_qos is like [Mach_port_allocate_qos] but returns an error
// instead of panicking if mach_port_allocate_qos is unavailable at run time.
func TryMach_port_allocate_qos(task Ipc_space_t, right Mach_port_right_t, qos *Mach_port_qos_t, name *Mach_port_name_t) (Kern_return_t, error) {
	if _mach_port_allocate_qosSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("mach_port_allocate_qos", "10.0", _mach_port_allocate_qosErr)
	}
	_r1 := appleffi.Call4(_mach_port_allocate_qosSymbol, uintptr(task), uintptr(right), uintptr(unsafe.Pointer(qos)), uintptr(unsafe.Pointer(name)))
	return Kern_return_t(_r1), nil
}

// Mach_port_allocate_qos.
//
// It panics if mach_port_allocate_qos is unavailable at run time;
// use [TryMach_port_allocate_qos] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1578746-mach_port_allocate_qos
func Mach_port_allocate_qos(task Ipc_space_t, right Mach_port_right_t, qos *Mach_port_qos_t, name *Mach_port_name_t) Kern_return_t {
	result, callErr := TryMach_port_allocate_qos(task, right, qos, name)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mach_port_assert_attributesSymbol uintptr
var _mach_port_assert_attributesErr error

// TryMach_port_assert_attributes is like [Mach_port_assert_attributes] but returns an error
// instead of panicking if mach_port_assert_attributes is unavailable at run time.
func TryMach_port_assert_attributes(task Ipc_space_t, name Mach_port_name_t, flavor Mach_port_flavor_t, info Mach_port_info_t, infoCnt Mach_msg_type_number_t) (Kern_return_t, error) {
	if _mach_port_assert_attributesSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("mach_port_assert_attributes", "12.0", _mach_port_assert_attributesErr)
	}
	_r1 := appleffi.Call5(_mach_port_assert_attributesSymbol, uintptr(task), uintptr(name), uintptr(flavor), uintptr(unsafe.Pointer(info)), uintptr(infoCnt))
	return Kern_return_t(_r1), nil
}

// Mach_port_assert_attributes.
//
// It panics if mach_port_assert_attributes is unavailable at run time;
// use [TryMach_port_assert_attributes] to get an error instead.
//
// Introduced in macOS 12.0.
//
// See: https://developer.apple.com/documentation/kernel/3786107-mach_port_assert_attributes
func Mach_port_assert_attributes(task Ipc_space_t, name Mach_port_name_t, flavor Mach_port_flavor_t, info Mach_port_info_t, infoCnt Mach_msg_type_number_t) Kern_return_t {
	result, callErr := TryMach_port_assert_attributes(task, name, flavor, info, infoCnt)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mach_port_constructSymbol uintptr
var _mach_port_constructErr error

// TryMach_port_construct is like [Mach_port_construct] but returns an error
// instead of panicking if mach_port_construct is unavailable at run time.
func TryMach_port_construct(task Ipc_space_t, options Mach_port_options_ptr_t, context uint64, name *Mach_port_name_t) (Kern_return_t, error) {
	if _mach_port_constructSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("mach_port_construct", "10.9", _mach_port_constructErr)
	}
	_r1 := appleffi.Call4(_mach_port_constructSymbol, uintptr(task), uintptr(unsafe.Pointer(options)), uintptr(context), uintptr(unsafe.Pointer(name)))
	return Kern_return_t(_r1), nil
}

// Mach_port_construct.
//
// It panics if mach_port_construct is unavailable at run time;
// use [TryMach_port_construct] to get an error instead.
//
// Introduced in macOS 10.9.
//
// See: https://developer.apple.com/documentation/kernel/1578687-mach_port_construct
func Mach_port_construct(task Ipc_space_t, options Mach_port_options_ptr_t, context uint64, name *Mach_port_name_t) Kern_return_t {
	result, callErr := TryMach_port_construct(task, options, context, name)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mach_port_deallocateSymbol uintptr
var _mach_port_deallocateErr error

// TryMach_port_deallocate is like [Mach_port_deallocate] but returns an error
// instead of panicking if mach_port_deallocate is unavailable at run time.
func TryMach_port_deallocate(task Ipc_space_t, name Mach_port_name_t) (Kern_return_t, error) {
	if _mach_port_deallocateSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("mach_port_deallocate", "10.0", _mach_port_deallocateErr)
	}
	_r1 := appleffi.Call2(_mach_port_deallocateSymbol, uintptr(task), uintptr(name))
	return Kern_return_t(_r1), nil
}

// Mach_port_deallocate.
//
// It panics if mach_port_deallocate is unavailable at run time;
// use [TryMach_port_deallocate] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1578777-mach_port_deallocate
func Mach_port_deallocate(task Ipc_space_t, name Mach_port_name_t) Kern_return_t {
	result, callErr := TryMach_port_deallocate(task, name)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mach_port_destroySymbol uintptr
var _mach_port_destroyErr error

// TryMach_port_destroy is like [Mach_port_destroy] but returns an error
// instead of panicking if mach_port_destroy is unavailable at run time.
func TryMach_port_destroy(task Ipc_space_t, name Mach_port_name_t) (Kern_return_t, error) {
	if _mach_port_destroySymbol == 0 {
		return *new(Kern_return_t), symbolCallError("mach_port_destroy", "10.0", _mach_port_destroyErr)
	}
	_r1 := appleffi.Call2(_mach_port_destroySymbol, uintptr(task), uintptr(name))
	return Kern_return_t(_r1), nil
}

// Mach_port_destroy.
//
// It panics if mach_port_destroy is unavailable at run time;
// use [TryMach_port_destroy] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1578817-mach_port_destroy
func Mach_port_destroy(task Ipc_space_t, name Mach_port_name_t) Kern_return_t {
	result, callErr := TryMach_port_destroy(task, name)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mach_port_destructSymbol uintptr
var _mach_port_destructErr error

// TryMach_port_destruct is like [Mach_port_destruct] but returns an error
// instead of panicking if mach_port_destruct is unavailable at run time.
func TryMach_port_destruct(task Ipc_space_t, name Mach_port_name_t, srdelta Mach_port_delta_t, guard uint64) (Kern_return_t, error) {
	if _mach_port_destructSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("mach_port_destruct", "10.9", _mach_port_destructErr)
	}
	_r1 := appleffi.Call4(_mach_port_destructSymbol, uintptr(task), uintptr(name), uintptr(srdelta), uintptr(guard))
	return Kern_return_t(_r1), nil
}

// Mach_port_destruct.
//
// It panics if mach_port_destruct is unavailable at run time;
// use [TryMach_port_destruct] to get an error instead.
//
// Introduced in macOS 10.9.
//
// See: https://developer.apple.com/documentation/kernel/1578881-mach_port_destruct
func Mach_port_destruct(task Ipc_space_t, name Mach_port_name_t, srdelta Mach_port_delta_t, guard uint64) Kern_return_t {
	result, callErr := TryMach_port_destruct(task, name, srdelta, guard)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mach_port_dnrequest_infoSymbol uintptr
var _mach_port_dnrequest_infoErr error

// TryMach_port_dnrequest_info is like [Mach_port_dnrequest_info] but returns an error
// instead of panicking if mach_port_dnrequest_info is unavailable at run time.
func TryMach_port_dnrequest_info(task Ipc_space_t, name Mach_port_name_t, dnr_total *uint32, dnr_used *uint32) (Kern_return_t, error) {
	if _mach_port_dnrequest_infoSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("mach_port_dnrequest_info", "10.0", _mach_port_dnrequest_infoErr)
	}
	_r1 := appleffi.Call4(_mach_port_dnrequest_infoSymbol, uintptr(task), uintptr(name), uintptr(unsafe.Pointer(dnr_total)), uintptr(unsafe.Pointer(dnr_used)))
	return Kern_return_t(_r1), nil
}

// Mach_port_dnrequest_info.
//
// It panics if mach_port_dnrequest_info is unavailable at run time;
// use [TryMach_port_dnrequest_info] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1578613-mach_port_dnrequest_info
func Mach_port_dnrequest_info(task Ipc_space_t, name Mach_port_name_t, dnr_total *uint32, dnr_used *uint32) Kern_return_t {
	result, callErr := TryMach_port_dnrequest_info(task, name, dnr_total, dnr_used)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mach_port_extract_memberSymbol uintptr
var _mach_port_extract_memberErr error

// TryMach_port_extract_member is like [Mach_port_extract_member] but returns an error
// instead of panicking if mach_port_extract_member is unavailable at run time.
func TryMach_port_extract_member(task Ipc_space_t, name Mach_port_name_t, pset Mach_port_name_t) (Kern_return_t, error) {
	if _mach_port_extract_memberSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("mach_port_extract_member", "10.0", _mach_port_extract_memberErr)
	}
	_r1 := appleffi.Call3(_mach_port_extract_memberSymbol, uintptr(task), uintptr(name), uintptr(pset))
	return Kern_return_t(_r1), nil
}

// Mach_port_extract_member.
//
// It panics if mach_port_extract_member is unavailable at run time;
// use [TryMach_port_extract_member] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1578633-mach_port_extract_member
func Mach_port_extract_member(task Ipc_space_t, name Mach_port_name_t, pset Mach_port_name_t) Kern_return_t {
	result, callErr := TryMach_port_extract_member(task, name, pset)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mach_port_extract_rightSymbol uintptr
var _mach_port_extract_rightErr error

// TryMach_port_extract_right is like [Mach_port_extract_right] but returns an error
// instead of panicking if mach_port_extract_right is unavailable at run time.
func TryMach_port_extract_right(task Ipc_space_t, name Mach_port_name_t, msgt_name Mach_msg_type_name_t, poly *uint32, polyPoly *Mach_msg_type_name_t) (Kern_return_t, error) {
	if _mach_port_extract_rightSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("mach_port_extract_right", "10.0", _mach_port_extract_rightErr)
	}
	_r1 := appleffi.Call5(_mach_port_extract_rightSymbol, uintptr(task), uintptr(name), uintptr(msgt_name), uintptr(unsafe.Pointer(poly)), uintptr(unsafe.Pointer(polyPoly)))
	return Kern_return_t(_r1), nil
}

// Mach_port_extract_right.
//
// It panics if mach_port_extract_right is unavailable at run time;
// use [TryMach_port_extract_right] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1578688-mach_port_extract_right
func Mach_port_extract_right(task Ipc_space_t, name Mach_port_name_t, msgt_name Mach_msg_type_name_t, poly *uint32, polyPoly *Mach_msg_type_name_t) Kern_return_t {
	result, callErr := TryMach_port_extract_right(task, name, msgt_name, poly, polyPoly)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mach_port_get_attributesSymbol uintptr
var _mach_port_get_attributesErr error

// TryMach_port_get_attributes is like [Mach_port_get_attributes] but returns an error
// instead of panicking if mach_port_get_attributes is unavailable at run time.
func TryMach_port_get_attributes(task Ipc_space_read_t, name Mach_port_name_t, flavor Mach_port_flavor_t, port_info_out Mach_port_info_t, port_info_outCnt *Mach_msg_type_number_t) (Kern_return_t, error) {
	if _mach_port_get_attributesSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("mach_port_get_attributes", "10.0", _mach_port_get_attributesErr)
	}
	_r1 := appleffi.Call5(_mach_port_get_attributesSymbol, uintptr(task), uintptr(name), uintptr(flavor), uintptr(unsafe.Pointer(port_info_out)), uintptr(unsafe.Pointer(port_info_outCnt)))
	return Kern_return_t(_r1), nil
}

// Mach_port_get_attributes.
//
// It panics if mach_port_get_attributes is unavailable at run time;
// use [TryMach_port_get_attributes] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1578800-mach_port_get_attributes
func Mach_port_get_attributes(task Ipc_space_read_t, name Mach_port_name_t, flavor Mach_port_flavor_t, port_info_out Mach_port_info_t, port_info_outCnt *Mach_msg_type_number_t) Kern_return_t {
	result, callErr := TryMach_port_get_attributes(task, name, flavor, port_info_out, port_info_outCnt)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mach_port_get_contextSymbol uintptr
var _mach_port_get_contextErr error

// TryMach_port_get_context is like [Mach_port_get_context] but returns an error
// instead of panicking if mach_port_get_context is unavailable at run time.
func TryMach_port_get_context(task Ipc_space_read_t, name Mach_port_name_t, context *Mach_vm_address_t) (Kern_return_t, error) {
	if _mach_port_get_contextSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("mach_port_get_context", "10.6", _mach_port_get_contextErr)
	}
	if context == nil {
		_r1 := appleffi.Call3(_mach_port_get_contextSymbol, uintptr(task), uintptr(name), 0)
		return Kern_return_t(_r1), nil
	}
	_r1, _out := appleffi.CallOut3(_mach_port_get_contextSymbol, uintptr(task), uintptr(name))
	if _r1 == 0 || _out != 0 {
		*context = Mach_vm_address_t(_out)
	}
	return Kern_return_t(_r1), nil
}

// Mach_port_get_context.
//
// It panics if mach_port_get_context is unavailable at run time;
// use [TryMach_port_get_context] to get an error instead.
//
// Introduced in macOS 10.6.
//
// See: https://developer.apple.com/documentation/kernel/1578930-mach_port_get_context
func Mach_port_get_context(task Ipc_space_read_t, name Mach_port_name_t, context *Mach_vm_address_t) Kern_return_t {
	result, callErr := TryMach_port_get_context(task, name, context)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mach_port_get_refsSymbol uintptr
var _mach_port_get_refsErr error

// TryMach_port_get_refs is like [Mach_port_get_refs] but returns an error
// instead of panicking if mach_port_get_refs is unavailable at run time.
func TryMach_port_get_refs(task Ipc_space_t, name Mach_port_name_t, right Mach_port_right_t, refs *Mach_port_urefs_t) (Kern_return_t, error) {
	if _mach_port_get_refsSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("mach_port_get_refs", "10.0", _mach_port_get_refsErr)
	}
	if refs == nil {
		_r1 := appleffi.Call4(_mach_port_get_refsSymbol, uintptr(task), uintptr(name), uintptr(right), 0)
		return Kern_return_t(_r1), nil
	}
	_r1, _out := appleffi.CallOut4(_mach_port_get_refsSymbol, uintptr(task), uintptr(name), uintptr(right))
	if _r1 == 0 || _out != 0 {
		*refs = Mach_port_urefs_t(uint32(_out))
	}
	return Kern_return_t(_r1), nil
}

// Mach_port_get_refs.
//
// It panics if mach_port_get_refs is unavailable at run time;
// use [TryMach_port_get_refs] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1578946-mach_port_get_refs
func Mach_port_get_refs(task Ipc_space_t, name Mach_port_name_t, right Mach_port_right_t, refs *Mach_port_urefs_t) Kern_return_t {
	result, callErr := TryMach_port_get_refs(task, name, right, refs)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mach_port_get_service_port_infoSymbol uintptr
var _mach_port_get_service_port_infoErr error

// TryMach_port_get_service_port_info is like [Mach_port_get_service_port_info] but returns an error
// instead of panicking if mach_port_get_service_port_info is unavailable at run time.
func TryMach_port_get_service_port_info(task Ipc_space_read_t, name Mach_port_name_t, sp_info_out *Mach_service_port_info_data_t) (Kern_return_t, error) {
	if _mach_port_get_service_port_infoSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("mach_port_get_service_port_info", "12.0", _mach_port_get_service_port_infoErr)
	}
	_r1 := appleffi.Call3(_mach_port_get_service_port_infoSymbol, uintptr(task), uintptr(name), uintptr(unsafe.Pointer(sp_info_out)))
	return Kern_return_t(_r1), nil
}

// Mach_port_get_service_port_info.
//
// It panics if mach_port_get_service_port_info is unavailable at run time;
// use [TryMach_port_get_service_port_info] to get an error instead.
//
// Introduced in macOS 12.0.
//
// See: https://developer.apple.com/documentation/kernel/3753657-mach_port_get_service_port_info
func Mach_port_get_service_port_info(task Ipc_space_read_t, name Mach_port_name_t, sp_info_out *Mach_service_port_info_data_t) Kern_return_t {
	result, callErr := TryMach_port_get_service_port_info(task, name, sp_info_out)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mach_port_get_set_statusSymbol uintptr
var _mach_port_get_set_statusErr error

// TryMach_port_get_set_status is like [Mach_port_get_set_status] but returns an error
// instead of panicking if mach_port_get_set_status is unavailable at run time.
func TryMach_port_get_set_status(task Ipc_space_read_t, name Mach_port_name_t, members *Mach_port_name_array_t, membersCnt *Mach_msg_type_number_t) (Kern_return_t, error) {
	if _mach_port_get_set_statusSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("mach_port_get_set_status", "10.0", _mach_port_get_set_statusErr)
	}
	_r1 := appleffi.Call4(_mach_port_get_set_statusSymbol, uintptr(task), uintptr(name), uintptr(unsafe.Pointer(members)), uintptr(unsafe.Pointer(membersCnt)))
	return Kern_return_t(_r1), nil
}

// Mach_port_get_set_status.
//
// It panics if mach_port_get_set_status is unavailable at run time;
// use [TryMach_port_get_set_status] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1578936-mach_port_get_set_status
func Mach_port_get_set_status(task Ipc_space_read_t, name Mach_port_name_t, members *Mach_port_name_array_t, membersCnt *Mach_msg_type_number_t) Kern_return_t {
	result, callErr := TryMach_port_get_set_status(task, name, members, membersCnt)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mach_port_get_srightsSymbol uintptr
var _mach_port_get_srightsErr error

// TryMach_port_get_srights is like [Mach_port_get_srights] but returns an error
// instead of panicking if mach_port_get_srights is unavailable at run time.
func TryMach_port_get_srights(task Ipc_space_t, name Mach_port_name_t, srights *Mach_port_rights_t) (Kern_return_t, error) {
	if _mach_port_get_srightsSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("mach_port_get_srights", "10.0", _mach_port_get_srightsErr)
	}
	_r1 := appleffi.Call3(_mach_port_get_srightsSymbol, uintptr(task), uintptr(name), uintptr(unsafe.Pointer(srights)))
	return Kern_return_t(_r1), nil
}

// Mach_port_get_srights.
//
// It panics if mach_port_get_srights is unavailable at run time;
// use [TryMach_port_get_srights] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1578818-mach_port_get_srights
func Mach_port_get_srights(task Ipc_space_t, name Mach_port_name_t, srights *Mach_port_rights_t) Kern_return_t {
	result, callErr := TryMach_port_get_srights(task, name, srights)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mach_port_guardSymbol uintptr
var _mach_port_guardErr error

// TryMach_port_guard is like [Mach_port_guard] but returns an error
// instead of panicking if mach_port_guard is unavailable at run time.
func TryMach_port_guard(task Ipc_space_t, name Mach_port_name_t, guard uint64, strict Boolean_t) (Kern_return_t, error) {
	if _mach_port_guardSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("mach_port_guard", "10.9", _mach_port_guardErr)
	}
	_r1 := appleffi.Call4(_mach_port_guardSymbol, uintptr(task), uintptr(name), uintptr(guard), uintptr(strict))
	return Kern_return_t(_r1), nil
}

// Mach_port_guard.
//
// It panics if mach_port_guard is unavailable at run time;
// use [TryMach_port_guard] to get an error instead.
//
// Introduced in macOS 10.9.
//
// See: https://developer.apple.com/documentation/kernel/1578772-mach_port_guard
func Mach_port_guard(task Ipc_space_t, name Mach_port_name_t, guard uint64, strict Boolean_t) Kern_return_t {
	result, callErr := TryMach_port_guard(task, name, guard, strict)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mach_port_guard_with_flagsSymbol uintptr
var _mach_port_guard_with_flagsErr error

// TryMach_port_guard_with_flags is like [Mach_port_guard_with_flags] but returns an error
// instead of panicking if mach_port_guard_with_flags is unavailable at run time.
func TryMach_port_guard_with_flags(task Ipc_space_t, name Mach_port_name_t, guard uint64, flags uint64) (Kern_return_t, error) {
	if _mach_port_guard_with_flagsSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("mach_port_guard_with_flags", "10.15", _mach_port_guard_with_flagsErr)
	}
	_r1 := appleffi.Call4(_mach_port_guard_with_flagsSymbol, uintptr(task), uintptr(name), uintptr(guard), uintptr(flags))
	return Kern_return_t(_r1), nil
}

// Mach_port_guard_with_flags.
//
// It panics if mach_port_guard_with_flags is unavailable at run time;
// use [TryMach_port_guard_with_flags] to get an error instead.
//
// Introduced in macOS 10.15.
//
// See: https://developer.apple.com/documentation/kernel/3181823-mach_port_guard_with_flags
func Mach_port_guard_with_flags(task Ipc_space_t, name Mach_port_name_t, guard uint64, flags uint64) Kern_return_t {
	result, callErr := TryMach_port_guard_with_flags(task, name, guard, flags)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mach_port_insert_memberSymbol uintptr
var _mach_port_insert_memberErr error

// TryMach_port_insert_member is like [Mach_port_insert_member] but returns an error
// instead of panicking if mach_port_insert_member is unavailable at run time.
func TryMach_port_insert_member(task Ipc_space_t, name Mach_port_name_t, pset Mach_port_name_t) (Kern_return_t, error) {
	if _mach_port_insert_memberSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("mach_port_insert_member", "10.0", _mach_port_insert_memberErr)
	}
	_r1 := appleffi.Call3(_mach_port_insert_memberSymbol, uintptr(task), uintptr(name), uintptr(pset))
	return Kern_return_t(_r1), nil
}

// Mach_port_insert_member.
//
// It panics if mach_port_insert_member is unavailable at run time;
// use [TryMach_port_insert_member] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1578885-mach_port_insert_member
func Mach_port_insert_member(task Ipc_space_t, name Mach_port_name_t, pset Mach_port_name_t) Kern_return_t {
	result, callErr := TryMach_port_insert_member(task, name, pset)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mach_port_insert_rightSymbol uintptr
var _mach_port_insert_rightErr error

// TryMach_port_insert_right is like [Mach_port_insert_right] but returns an error
// instead of panicking if mach_port_insert_right is unavailable at run time.
func TryMach_port_insert_right(task Ipc_space_t, name Mach_port_name_t, poly uint32, polyPoly Mach_msg_type_name_t) (Kern_return_t, error) {
	if _mach_port_insert_rightSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("mach_port_insert_right", "10.0", _mach_port_insert_rightErr)
	}
	_r1 := appleffi.Call4(_mach_port_insert_rightSymbol, uintptr(task), uintptr(name), uintptr(poly), uintptr(polyPoly))
	return Kern_return_t(_r1), nil
}

// Mach_port_insert_right.
//
// It panics if mach_port_insert_right is unavailable at run time;
// use [TryMach_port_insert_right] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1578739-mach_port_insert_right
func Mach_port_insert_right(task Ipc_space_t, name Mach_port_name_t, poly uint32, polyPoly Mach_msg_type_name_t) Kern_return_t {
	result, callErr := TryMach_port_insert_right(task, name, poly, polyPoly)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mach_port_is_connection_for_serviceSymbol uintptr
var _mach_port_is_connection_for_serviceErr error

// TryMach_port_is_connection_for_service is like [Mach_port_is_connection_for_service] but returns an error
// instead of panicking if mach_port_is_connection_for_service is unavailable at run time.
func TryMach_port_is_connection_for_service(task Ipc_space_t, connection_port Mach_port_name_t, service_port Mach_port_name_t, filter_policy_id *uint64) (Kern_return_t, error) {
	if _mach_port_is_connection_for_serviceSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("mach_port_is_connection_for_service", "12.0", _mach_port_is_connection_for_serviceErr)
	}
	_r1 := appleffi.Call4(_mach_port_is_connection_for_serviceSymbol, uintptr(task), uintptr(connection_port), uintptr(service_port), uintptr(unsafe.Pointer(filter_policy_id)))
	return Kern_return_t(_r1), nil
}

// Mach_port_is_connection_for_service.
//
// It panics if mach_port_is_connection_for_service is unavailable at run time;
// use [TryMach_port_is_connection_for_service] to get an error instead.
//
// Introduced in macOS 12.0.
//
// See: https://developer.apple.com/documentation/kernel/3753658-mach_port_is_connection_for_serv
func Mach_port_is_connection_for_service(task Ipc_space_t, connection_port Mach_port_name_t, service_port Mach_port_name_t, filter_policy_id *uint64) Kern_return_t {
	result, callErr := TryMach_port_is_connection_for_service(task, connection_port, service_port, filter_policy_id)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mach_port_kernel_objectSymbol uintptr
var _mach_port_kernel_objectErr error

// TryMach_port_kernel_object is like [Mach_port_kernel_object] but returns an error
// instead of panicking if mach_port_kernel_object is unavailable at run time.
func TryMach_port_kernel_object(task Ipc_space_read_t, name Mach_port_name_t, object_type *uint32, object_addr *uint32) (Kern_return_t, error) {
	if _mach_port_kernel_objectSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("mach_port_kernel_object", "10.0", _mach_port_kernel_objectErr)
	}
	_r1 := appleffi.Call4(_mach_port_kernel_objectSymbol, uintptr(task), uintptr(name), uintptr(unsafe.Pointer(object_type)), uintptr(unsafe.Pointer(object_addr)))
	return Kern_return_t(_r1), nil
}

// Mach_port_kernel_object.
//
// It panics if mach_port_kernel_object is unavailable at run time;
// use [TryMach_port_kernel_object] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1578723-mach_port_kernel_object
func Mach_port_kernel_object(task Ipc_space_read_t, name Mach_port_name_t, object_type *uint32, object_addr *uint32) Kern_return_t {
	result, callErr := TryMach_port_kernel_object(task, name, object_type, object_addr)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mach_port_kobjectSymbol uintptr
var _mach_port_kobjectErr error

// TryMach_port_kobject is like [Mach_port_kobject] but returns an error
// instead of panicking if mach_port_kobject is unavailable at run time.
func TryMach_port_kobject(task Ipc_space_read_t, name Mach_port_name_t, object_type *Natural_t, object_addr *Mach_vm_address_t) (Kern_return_t, error) {
	if _mach_port_kobjectSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("mach_port_kobject", "10.6", _mach_port_kobjectErr)
	}
	_r1 := appleffi.Call4(_mach_port_kobjectSymbol, uintptr(task), uintptr(name), uintptr(unsafe.Pointer(object_type)), uintptr(unsafe.Pointer(object_addr)))
	return Kern_return_t(_r1), nil
}

// Mach_port_kobject.
//
// It panics if mach_port_kobject is unavailable at run time;
// use [TryMach_port_kobject] to get an error instead.
//
// Introduced in macOS 10.6.
//
// See: https://developer.apple.com/documentation/kernel/1578702-mach_port_kobject
func Mach_port_kobject(task Ipc_space_read_t, name Mach_port_name_t, object_type *Natural_t, object_addr *Mach_vm_address_t) Kern_return_t {
	result, callErr := TryMach_port_kobject(task, name, object_type, object_addr)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mach_port_kobject_descriptionSymbol uintptr
var _mach_port_kobject_descriptionErr error

// TryMach_port_kobject_description is like [Mach_port_kobject_description] but returns an error
// instead of panicking if mach_port_kobject_description is unavailable at run time.
func TryMach_port_kobject_description(task Ipc_space_read_t, name Mach_port_name_t, object_type *Natural_t, object_addr *Mach_vm_address_t, description uintptr) (Kern_return_t, error) {
	if _mach_port_kobject_descriptionSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("mach_port_kobject_description", "10.15.4", _mach_port_kobject_descriptionErr)
	}
	_r1 := appleffi.Call5(_mach_port_kobject_descriptionSymbol, uintptr(task), uintptr(name), uintptr(unsafe.Pointer(object_type)), uintptr(unsafe.Pointer(object_addr)), description)
	return Kern_return_t(_r1), nil
}

// Mach_port_kobject_description.
//
// It panics if mach_port_kobject_description is unavailable at run time;
// use [TryMach_port_kobject_description] to get an error instead.
//
// Introduced in macOS 10.15.4.
//
// See: https://developer.apple.com/documentation/kernel/3516847-mach_port_kobject_description
func Mach_port_kobject_description(task Ipc_space_read_t, name Mach_port_name_t, object_type *Natural_t, object_addr *Mach_vm_address_t, description uintptr) Kern_return_t {
	result, callErr := TryMach_port_kobject_description(task, name, object_type, object_addr, description)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mach_port_mod_refsSymbol uintptr
var _mach_port_mod_refsErr error

// TryMach_port_mod_refs is like [Mach_port_mod_refs] but returns an error
// instead of panicking if mach_port_mod_refs is unavailable at run time.
func TryMach_port_mod_refs(task Ipc_space_t, name Mach_port_name_t, right Mach_port_right_t, delta Mach_port_delta_t) (Kern_return_t, error) {
	if _mach_port_mod_refsSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("mach_port_mod_refs", "10.0", _mach_port_mod_refsErr)
	}
	_r1 := appleffi.Call4(_mach_port_mod_refsSymbol, uintptr(task), uintptr(name), uintptr(right), uintptr(delta))
	return Kern_return_t(_r1), nil
}

// Mach_port_mod_refs.
//
// It panics if mach_port_mod_refs is unavailable at run time;
// use [TryMach_port_mod_refs] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1578894-mach_port_mod_refs
func Mach_port_mod_refs(task Ipc_space_t, name Mach_port_name_t, right Mach_port_right_t, delta Mach_port_delta_t) Kern_return_t {
	result, callErr := TryMach_port_mod_refs(task, name, right, delta)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mach_port_move_memberSymbol uintptr
var _mach_port_move_memberErr error

// TryMach_port_move_member is like [Mach_port_move_member] but returns an error
// instead of panicking if mach_port_move_member is unavailable at run time.
func TryMach_port_move_member(task Ipc_space_t, member Mach_port_name_t, after Mach_port_name_t) (Kern_return_t, error) {
	if _mach_port_move_memberSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("mach_port_move_member", "10.0", _mach_port_move_memberErr)
	}
	_r1 := appleffi.Call3(_mach_port_move_memberSymbol, uintptr(task), uintptr(member), uintptr(after))
	return Kern_return_t(_r1), nil
}

// Mach_port_move_member.
//
// It panics if mach_port_move_member is unavailable at run time;
// use [TryMach_port_move_member] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1578673-mach_port_move_member
func Mach_port_move_member(task Ipc_space_t, member Mach_port_name_t, after Mach_port_name_t) Kern_return_t {
	result, callErr := TryMach_port_move_member(task, member, after)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mach_port_namesSymbol uintptr
var _mach_port_namesErr error

// TryMach_port_names is like [Mach_port_names] but returns an error
// instead of panicking if mach_port_names is unavailable at run time.
func TryMach_port_names(task Ipc_space_t, names *Mach_port_name_array_t, namesCnt *Mach_msg_type_number_t, types *Mach_port_type_array_t, typesCnt *Mach_msg_type_number_t) (Kern_return_t, error) {
	if _mach_port_namesSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("mach_port_names", "10.0", _mach_port_namesErr)
	}
	_r1 := appleffi.Call5(_mach_port_namesSymbol, uintptr(task), uintptr(unsafe.Pointer(names)), uintptr(unsafe.Pointer(namesCnt)), uintptr(unsafe.Pointer(types)), uintptr(unsafe.Pointer(typesCnt)))
	return Kern_return_t(_r1), nil
}

// Mach_port_names.
//
// It panics if mach_port_names is unavailable at run time;
// use [TryMach_port_names] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1578814-mach_port_names
func Mach_port_names(task Ipc_space_t, names *Mach_port_name_array_t, namesCnt *Mach_msg_type_number_t, types *Mach_port_type_array_t, typesCnt *Mach_msg_type_number_t) Kern_return_t {
	result, callErr := TryMach_port_names(task, names, namesCnt, types, typesCnt)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mach_port_peekSymbol uintptr
var _mach_port_peekErr error

// TryMach_port_peek is like [Mach_port_peek] but returns an error
// instead of panicking if mach_port_peek is unavailable at run time.
func TryMach_port_peek(task Ipc_space_t, name Mach_port_name_t, trailer_type Mach_msg_trailer_type_t, request_seqnop *Mach_port_seqno_t, msg_sizep *Mach_msg_size_t, msg_idp *Mach_msg_id_t, trailer_infop Mach_msg_trailer_info_t, trailer_infopCnt *Mach_msg_type_number_t) (Kern_return_t, error) {
	if _mach_port_peekSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("mach_port_peek", "10.9", _mach_port_peekErr)
	}
	_r1 := appleffi.Call8(_mach_port_peekSymbol, uintptr(task), uintptr(name), uintptr(trailer_type), uintptr(unsafe.Pointer(request_seqnop)), uintptr(unsafe.Pointer(msg_sizep)), uintptr(unsafe.Pointer(msg_idp)), uintptr(unsafe.Pointer(trailer_infop)), uintptr(unsafe.Pointer(trailer_infopCnt)))
	return Kern_return_t(_r1), nil
}

// Mach_port_peek.
//
// It panics if mach_port_peek is unavailable at run time;
// use [TryMach_port_peek] to get an error instead.
//
// Introduced in macOS 10.9.
//
// See: https://developer.apple.com/documentation/kernel/1578839-mach_port_peek
func Mach_port_peek(task Ipc_space_t, name Mach_port_name_t, trailer_type Mach_msg_trailer_type_t, request_seqnop *Mach_port_seqno_t, msg_sizep *Mach_msg_size_t, msg_idp *Mach_msg_id_t, trailer_infop Mach_msg_trailer_info_t, trailer_infopCnt *Mach_msg_type_number_t) Kern_return_t {
	result, callErr := TryMach_port_peek(task, name, trailer_type, request_seqnop, msg_sizep, msg_idp, trailer_infop, trailer_infopCnt)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mach_port_renameSymbol uintptr
var _mach_port_renameErr error

// TryMach_port_rename is like [Mach_port_rename] but returns an error
// instead of panicking if mach_port_rename is unavailable at run time.
func TryMach_port_rename(task Ipc_space_t, old_name Mach_port_name_t, new_name Mach_port_name_t) (Kern_return_t, error) {
	if _mach_port_renameSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("mach_port_rename", "10.0", _mach_port_renameErr)
	}
	_r1 := appleffi.Call3(_mach_port_renameSymbol, uintptr(task), uintptr(old_name), uintptr(new_name))
	return Kern_return_t(_r1), nil
}

// Mach_port_rename.
//
// It panics if mach_port_rename is unavailable at run time;
// use [TryMach_port_rename] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1578909-mach_port_rename
func Mach_port_rename(task Ipc_space_t, old_name Mach_port_name_t, new_name Mach_port_name_t) Kern_return_t {
	result, callErr := TryMach_port_rename(task, old_name, new_name)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mach_port_request_notificationSymbol uintptr
var _mach_port_request_notificationErr error

// TryMach_port_request_notification is like [Mach_port_request_notification] but returns an error
// instead of panicking if mach_port_request_notification is unavailable at run time.
func TryMach_port_request_notification(task Ipc_space_t, name Mach_port_name_t, msgid Mach_msg_id_t, sync Mach_port_mscount_t, notify uint32, notifyPoly Mach_msg_type_name_t, previous *uint32) (Kern_return_t, error) {
	if _mach_port_request_notificationSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("mach_port_request_notification", "10.0", _mach_port_request_notificationErr)
	}
	_r1 := appleffi.Call7(_mach_port_request_notificationSymbol, uintptr(task), uintptr(name), uintptr(msgid), uintptr(sync), uintptr(notify), uintptr(notifyPoly), uintptr(unsafe.Pointer(previous)))
	return Kern_return_t(_r1), nil
}

// Mach_port_request_notification.
//
// It panics if mach_port_request_notification is unavailable at run time;
// use [TryMach_port_request_notification] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1578734-mach_port_request_notification
func Mach_port_request_notification(task Ipc_space_t, name Mach_port_name_t, msgid Mach_msg_id_t, sync Mach_port_mscount_t, notify uint32, notifyPoly Mach_msg_type_name_t, previous *uint32) Kern_return_t {
	result, callErr := TryMach_port_request_notification(task, name, msgid, sync, notify, notifyPoly, previous)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mach_port_set_attributesSymbol uintptr
var _mach_port_set_attributesErr error

// TryMach_port_set_attributes is like [Mach_port_set_attributes] but returns an error
// instead of panicking if mach_port_set_attributes is unavailable at run time.
func TryMach_port_set_attributes(task Ipc_space_t, name Mach_port_name_t, flavor Mach_port_flavor_t, port_info Mach_port_info_t, port_infoCnt Mach_msg_type_number_t) (Kern_return_t, error) {
	if _mach_port_set_attributesSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("mach_port_set_attributes", "10.0", _mach_port_set_attributesErr)
	}
	_r1 := appleffi.Call5(_mach_port_set_attributesSymbol, uintptr(task), uintptr(name), uintptr(flavor), uintptr(unsafe.Pointer(port_info)), uintptr(port_infoCnt))
	return Kern_return_t(_r1), nil
}

// Mach_port_set_attributes.
//
// It panics if mach_port_set_attributes is unavailable at run time;
// use [TryMach_port_set_attributes] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1578964-mach_port_set_attributes
func Mach_port_set_attributes(task Ipc_space_t, name Mach_port_name_t, flavor Mach_port_flavor_t, port_info Mach_port_info_t, port_infoCnt Mach_msg_type_number_t) Kern_return_t {
	result, callErr := TryMach_port_set_attributes(task, name, flavor, port_info, port_infoCnt)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mach_port_set_contextSymbol uintptr
var _mach_port_set_contextErr error

// TryMach_port_set_context is like [Mach_port_set_context] but returns an error
// instead of panicking if mach_port_set_context is unavailable at run time.
func TryMach_port_set_context(task Ipc_space_t, name Mach_port_name_t, context Mach_vm_address_t) (Kern_return_t, error) {
	if _mach_port_set_contextSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("mach_port_set_context", "10.6", _mach_port_set_contextErr)
	}
	_r1 := appleffi.Call3(_mach_port_set_contextSymbol, uintptr(task), uintptr(name), uintptr(context))
	return Kern_return_t(_r1), nil
}

// Mach_port_set_context.
//
// It panics if mach_port_set_context is unavailable at run time;
// use [TryMach_port_set_context] to get an error instead.
//
// Introduced in macOS 10.6.
//
// See: https://developer.apple.com/documentation/kernel/1578733-mach_port_set_context
func Mach_port_set_context(task Ipc_space_t, name Mach_port_name_t, context Mach_vm_address_t) Kern_return_t {
	result, callErr := TryMach_port_set_context(task, name, context)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mach_port_set_mscountSymbol uintptr
var _mach_port_set_mscountErr error

// TryMach_port_set_mscount is like [Mach_port_set_mscount] but returns an error
// instead of panicking if mach_port_set_mscount is unavailable at run time.
func TryMach_port_set_mscount(task Ipc_space_t, name Mach_port_name_t, mscount Mach_port_mscount_t) (Kern_return_t, error) {
	if _mach_port_set_mscountSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("mach_port_set_mscount", "10.0", _mach_port_set_mscountErr)
	}
	_r1 := appleffi.Call3(_mach_port_set_mscountSymbol, uintptr(task), uintptr(name), uintptr(mscount))
	return Kern_return_t(_r1), nil
}

// Mach_port_set_mscount.
//
// It panics if mach_port_set_mscount is unavailable at run time;
// use [TryMach_port_set_mscount] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1578719-mach_port_set_mscount
func Mach_port_set_mscount(task Ipc_space_t, name Mach_port_name_t, mscount Mach_port_mscount_t) Kern_return_t {
	result, callErr := TryMach_port_set_mscount(task, name, mscount)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mach_port_set_seqnoSymbol uintptr
var _mach_port_set_seqnoErr error

// TryMach_port_set_seqno is like [Mach_port_set_seqno] but returns an error
// instead of panicking if mach_port_set_seqno is unavailable at run time.
func TryMach_port_set_seqno(task Ipc_space_t, name Mach_port_name_t, seqno Mach_port_seqno_t) (Kern_return_t, error) {
	if _mach_port_set_seqnoSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("mach_port_set_seqno", "10.0", _mach_port_set_seqnoErr)
	}
	_r1 := appleffi.Call3(_mach_port_set_seqnoSymbol, uintptr(task), uintptr(name), uintptr(seqno))
	return Kern_return_t(_r1), nil
}

// Mach_port_set_seqno.
//
// It panics if mach_port_set_seqno is unavailable at run time;
// use [TryMach_port_set_seqno] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1578744-mach_port_set_seqno
func Mach_port_set_seqno(task Ipc_space_t, name Mach_port_name_t, seqno Mach_port_seqno_t) Kern_return_t {
	result, callErr := TryMach_port_set_seqno(task, name, seqno)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mach_port_space_basic_infoSymbol uintptr
var _mach_port_space_basic_infoErr error

// TryMach_port_space_basic_info is like [Mach_port_space_basic_info] but returns an error
// instead of panicking if mach_port_space_basic_info is unavailable at run time.
func TryMach_port_space_basic_info(task Ipc_space_inspect_t, basic_info *Ipc_info_space_basic_t) (Kern_return_t, error) {
	if _mach_port_space_basic_infoSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("mach_port_space_basic_info", "10.10", _mach_port_space_basic_infoErr)
	}
	_r1 := appleffi.Call2(_mach_port_space_basic_infoSymbol, uintptr(task), uintptr(unsafe.Pointer(basic_info)))
	return Kern_return_t(_r1), nil
}

// Mach_port_space_basic_info.
//
// It panics if mach_port_space_basic_info is unavailable at run time;
// use [TryMach_port_space_basic_info] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1578841-mach_port_space_basic_info
func Mach_port_space_basic_info(task Ipc_space_inspect_t, basic_info *Ipc_info_space_basic_t) Kern_return_t {
	result, callErr := TryMach_port_space_basic_info(task, basic_info)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mach_port_space_infoSymbol uintptr
var _mach_port_space_infoErr error

// TryMach_port_space_info is like [Mach_port_space_info] but returns an error
// instead of panicking if mach_port_space_info is unavailable at run time.
func TryMach_port_space_info(space Ipc_space_read_t, space_info *Ipc_info_space_t, table_info *Ipc_info_name_array_t, table_infoCnt *Mach_msg_type_number_t, tree_info *Ipc_info_tree_name_array_t, tree_infoCnt *Mach_msg_type_number_t) (Kern_return_t, error) {
	if _mach_port_space_infoSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("mach_port_space_info", "10.0", _mach_port_space_infoErr)
	}
	_r1 := appleffi.Call6(_mach_port_space_infoSymbol, uintptr(space), uintptr(unsafe.Pointer(space_info)), uintptr(unsafe.Pointer(table_info)), uintptr(unsafe.Pointer(table_infoCnt)), uintptr(unsafe.Pointer(tree_info)), uintptr(unsafe.Pointer(tree_infoCnt)))
	return Kern_return_t(_r1), nil
}

// Mach_port_space_info.
//
// It panics if mach_port_space_info is unavailable at run time;
// use [TryMach_port_space_info] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1578884-mach_port_space_info
func Mach_port_space_info(space Ipc_space_read_t, space_info *Ipc_info_space_t, table_info *Ipc_info_name_array_t, table_infoCnt *Mach_msg_type_number_t, tree_info *Ipc_info_tree_name_array_t, tree_infoCnt *Mach_msg_type_number_t) Kern_return_t {
	result, callErr := TryMach_port_space_info(space, space_info, table_info, table_infoCnt, tree_info, tree_infoCnt)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mach_port_swap_guardSymbol uintptr
var _mach_port_swap_guardErr error

// TryMach_port_swap_guard is like [Mach_port_swap_guard] but returns an error
// instead of panicking if mach_port_swap_guard is unavailable at run time.
func TryMach_port_swap_guard(task Ipc_space_t, name Mach_port_name_t, old_guard uint64, new_guard uint64) (Kern_return_t, error) {
	if _mach_port_swap_guardSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("mach_port_swap_guard", "10.15", _mach_port_swap_guardErr)
	}
	_r1 := appleffi.Call4(_mach_port_swap_guardSymbol, uintptr(task), uintptr(name), uintptr(old_guard), uintptr(new_guard))
	return Kern_return_t(_r1), nil
}

// Mach_port_swap_guard.
//
// It panics if mach_port_swap_guard is unavailable at run time;
// use [TryMach_port_swap_guard] to get an error instead.
//
// Introduced in macOS 10.15.
//
// See: https://developer.apple.com/documentation/kernel/3181824-mach_port_swap_guard
func Mach_port_swap_guard(task Ipc_space_t, name Mach_port_name_t, old_guard uint64, new_guard uint64) Kern_return_t {
	result, callErr := TryMach_port_swap_guard(task, name, old_guard, new_guard)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mach_port_typeSymbol uintptr
var _mach_port_typeErr error

// TryMach_port_type is like [Mach_port_type] but returns an error
// instead of panicking if mach_port_type is unavailable at run time.
func TryMach_port_type(task Ipc_space_t, name Mach_port_name_t, ptype *Mach_port_type_t) (Kern_return_t, error) {
	if _mach_port_typeSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("mach_port_type", "10.0", _mach_port_typeErr)
	}
	if ptype == nil {
		_r1 := appleffi.Call3(_mach_port_typeSymbol, uintptr(task), uintptr(name), 0)
		return Kern_return_t(_r1), nil
	}
	_r1, _out := appleffi.CallOut3(_mach_port_typeSymbol, uintptr(task), uintptr(name))
	if _r1 == 0 || _out != 0 {
		*ptype = Mach_port_type_t(uint32(_out))
	}
	return Kern_return_t(_r1), nil
}

// Mach_port_type.
//
// It panics if mach_port_type is unavailable at run time;
// use [TryMach_port_type] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1578714-mach_port_type
func Mach_port_type(task Ipc_space_t, name Mach_port_name_t, ptype *Mach_port_type_t) Kern_return_t {
	result, callErr := TryMach_port_type(task, name, ptype)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mach_port_unguardSymbol uintptr
var _mach_port_unguardErr error

// TryMach_port_unguard is like [Mach_port_unguard] but returns an error
// instead of panicking if mach_port_unguard is unavailable at run time.
func TryMach_port_unguard(task Ipc_space_t, name Mach_port_name_t, guard uint64) (Kern_return_t, error) {
	if _mach_port_unguardSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("mach_port_unguard", "10.9", _mach_port_unguardErr)
	}
	_r1 := appleffi.Call3(_mach_port_unguardSymbol, uintptr(task), uintptr(name), uintptr(guard))
	return Kern_return_t(_r1), nil
}

// Mach_port_unguard.
//
// It panics if mach_port_unguard is unavailable at run time;
// use [TryMach_port_unguard] to get an error instead.
//
// Introduced in macOS 10.9.
//
// See: https://developer.apple.com/documentation/kernel/1578951-mach_port_unguard
func Mach_port_unguard(task Ipc_space_t, name Mach_port_name_t, guard uint64) Kern_return_t {
	result, callErr := TryMach_port_unguard(task, name, guard)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mach_task_is_selfSymbol uintptr
var _mach_task_is_selfErr error

// TryMach_task_is_self is like [Mach_task_is_self] but returns an error
// instead of panicking if mach_task_is_self is unavailable at run time.
func TryMach_task_is_self(task Task_name_t) (Boolean_t, error) {
	if _mach_task_is_selfSymbol == 0 {
		return *new(Boolean_t), symbolCallError("mach_task_is_self", "11.3", _mach_task_is_selfErr)
	}
	_r1 := appleffi.Call1(_mach_task_is_selfSymbol, uintptr(task))
	return Boolean_t(_r1), nil
}

// Mach_task_is_self.
//
// It panics if mach_task_is_self is unavailable at run time;
// use [TryMach_task_is_self] to get an error instead.
//
// Introduced in macOS 11.3.
//
// See: https://developer.apple.com/documentation/kernel/3727993-mach_task_is_self
func Mach_task_is_self(task Task_name_t) Boolean_t {
	result, callErr := TryMach_task_is_self(task)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mach_task_selfSymbol uintptr
var _mach_task_selfErr error

// TryMach_task_self is like [Mach_task_self] but returns an error
// instead of panicking if mach_task_self is unavailable at run time.
func TryMach_task_self() (uint32, error) {
	if _mach_task_selfSymbol == 0 {
		return 0, symbolCallError("mach_task_self", "", _mach_task_selfErr)
	}
	_r1 := appleffi.Call0(_mach_task_selfSymbol)
	return uint32(_r1), nil
}

// Mach_task_self returns a send right to the calling task's kernel port.
//
// It panics if mach_task_self is unavailable at run time;
// use [TryMach_task_self] to get an error instead.
func Mach_task_self() uint32 {
	result, callErr := TryMach_task_self()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mach_thread_selfSymbol uintptr
var _mach_thread_selfErr error

// TryMach_thread_self is like [Mach_thread_self] but returns an error
// instead of panicking if mach_thread_self is unavailable at run time.
func TryMach_thread_self() (uint32, error) {
	if _mach_thread_selfSymbol == 0 {
		return 0, symbolCallError("mach_thread_self", "", _mach_thread_selfErr)
	}
	_r1 := appleffi.Call0(_mach_thread_selfSymbol)
	return uint32(_r1), nil
}

// Mach_thread_self.
//
// It panics if mach_thread_self is unavailable at run time;
// use [TryMach_thread_self] to get an error instead.
func Mach_thread_self() uint32 {
	result, callErr := TryMach_thread_self()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mach_vm_allocateSymbol uintptr
var _mach_vm_allocateErr error

// TryMach_vm_allocate is like [Mach_vm_allocate] but returns an error
// instead of panicking if mach_vm_allocate is unavailable at run time.
func TryMach_vm_allocate(target uint32, address *Mach_vm_address_t, size Mach_vm_size_t, flags int32) (Kern_return_t, error) {
	if _mach_vm_allocateSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("mach_vm_allocate", "10.4", _mach_vm_allocateErr)
	}
	_r1 := appleffi.Call4(_mach_vm_allocateSymbol, uintptr(target), uintptr(unsafe.Pointer(address)), uintptr(size), uintptr(flags))
	return Kern_return_t(_r1), nil
}

// Mach_vm_allocate.
//
// It panics if mach_vm_allocate is unavailable at run time;
// use [TryMach_vm_allocate] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/kernel/1402376-mach_vm_allocate
func Mach_vm_allocate(target uint32, address *Mach_vm_address_t, size Mach_vm_size_t, flags int32) Kern_return_t {
	result, callErr := TryMach_vm_allocate(target, address, size, flags)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mach_vm_behavior_setSymbol uintptr
var _mach_vm_behavior_setErr error

// TryMach_vm_behavior_set is like [Mach_vm_behavior_set] but returns an error
// instead of panicking if mach_vm_behavior_set is unavailable at run time.
func TryMach_vm_behavior_set(target_task uint32, address Mach_vm_address_t, size Mach_vm_size_t, new_behavior Vm_behavior_t) (Kern_return_t, error) {
	if _mach_vm_behavior_setSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("mach_vm_behavior_set", "10.4", _mach_vm_behavior_setErr)
	}
	_r1 := appleffi.Call4(_mach_vm_behavior_setSymbol, uintptr(target_task), uintptr(address), uintptr(size), uintptr(new_behavior))
	return Kern_return_t(_r1), nil
}

// Mach_vm_behavior_set.
//
// It panics if mach_vm_behavior_set is unavailable at run time;
// use [TryMach_vm_behavior_set] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/kernel/1402468-mach_vm_behavior_set
func Mach_vm_behavior_set(target_task uint32, address Mach_vm_address_t, size Mach_vm_size_t, new_behavior Vm_behavior_t) Kern_return_t {
	result, callErr := TryMach_vm_behavior_set(target_task, address, size, new_behavior)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mach_vm_copySymbol uintptr
var _mach_vm_copyErr error

// TryMach_vm_copy is like [Mach_vm_copy] but returns an error
// instead of panicking if mach_vm_copy is unavailable at run time.
func TryMach_vm_copy(target_task uint32, source_address Mach_vm_address_t, size Mach_vm_size_t, dest_address Mach_vm_address_t) (Kern_return_t, error) {
	if _mach_vm_copySymbol == 0 {
		return *new(Kern_return_t), symbolCallError("mach_vm_copy", "10.4", _mach_vm_copyErr)
	}
	_r1 := appleffi.Call4(_mach_vm_copySymbol, uintptr(target_task), uintptr(source_address), uintptr(size), uintptr(dest_address))
	return Kern_return_t(_r1), nil
}

// Mach_vm_copy.
//
// It panics if mach_vm_copy is unavailable at run time;
// use [TryMach_vm_copy] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/kernel/1402342-mach_vm_copy
func Mach_vm_copy(target_task uint32, source_address Mach_vm_address_t, size Mach_vm_size_t, dest_address Mach_vm_address_t) Kern_return_t {
	result, callErr := TryMach_vm_copy(target_task, source_address, size, dest_address)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mach_vm_deallocateSymbol uintptr
var _mach_vm_deallocateErr error

// TryMach_vm_deallocate is like [Mach_vm_deallocate] but returns an error
// instead of panicking if mach_vm_deallocate is unavailable at run time.
func TryMach_vm_deallocate(target uint32, address Mach_vm_address_t, size Mach_vm_size_t) (Kern_return_t, error) {
	if _mach_vm_deallocateSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("mach_vm_deallocate", "10.4", _mach_vm_deallocateErr)
	}
	_r1 := appleffi.Call3(_mach_vm_deallocateSymbol, uintptr(target), uintptr(address), uintptr(size))
	return Kern_return_t(_r1), nil
}

// Mach_vm_deallocate.
//
// It panics if mach_vm_deallocate is unavailable at run time;
// use [TryMach_vm_deallocate] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/kernel/1402285-mach_vm_deallocate
func Mach_vm_deallocate(target uint32, address Mach_vm_address_t, size Mach_vm_size_t) Kern_return_t {
	result, callErr := TryMach_vm_deallocate(target, address, size)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mach_vm_deferred_reclamation_buffer_allocateSymbol uintptr
var _mach_vm_deferred_reclamation_buffer_allocateErr error

// TryMach_vm_deferred_reclamation_buffer_allocate is like [Mach_vm_deferred_reclamation_buffer_allocate] but returns an error
// instead of panicking if mach_vm_deferred_reclamation_buffer_allocate is unavailable at run time.
func TryMach_vm_deferred_reclamation_buffer_allocate(target_task Task_t, address *Mach_vm_address_t, len_ uint32, max_len uint32) (Kern_return_t, error) {
	if _mach_vm_deferred_reclamation_buffer_allocateSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("mach_vm_deferred_reclamation_buffer_allocate", "15.4", _mach_vm_deferred_reclamation_buffer_allocateErr)
	}
	_r1 := appleffi.Call4(_mach_vm_deferred_reclamation_buffer_allocateSymbol, uintptr(target_task), uintptr(unsafe.Pointer(address)), uintptr(len_), uintptr(max_len))
	return Kern_return_t(_r1), nil
}

// Mach_vm_deferred_reclamation_buffer_allocate.
//
// It panics if mach_vm_deferred_reclamation_buffer_allocate is unavailable at run time;
// use [TryMach_vm_deferred_reclamation_buffer_allocate] to get an error instead.
//
// Introduced in macOS 15.4.
//
// See: https://developer.apple.com/documentation/kernel/4540746-mach_vm_deferred_reclamation_buf
func Mach_vm_deferred_reclamation_buffer_allocate(target_task Task_t, address *Mach_vm_address_t, len_ uint32, max_len uint32) Kern_return_t {
	result, callErr := TryMach_vm_deferred_reclamation_buffer_allocate(target_task, address, len_, max_len)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mach_vm_deferred_reclamation_buffer_flushSymbol uintptr
var _mach_vm_deferred_reclamation_buffer_flushErr error

// TryMach_vm_deferred_reclamation_buffer_flush is like [Mach_vm_deferred_reclamation_buffer_flush] but returns an error
// instead of panicking if mach_vm_deferred_reclamation_buffer_flush is unavailable at run time.
func TryMach_vm_deferred_reclamation_buffer_flush(target_task Task_t, num_entries_to_reclaim uint32) (Kern_return_t, error) {
	if _mach_vm_deferred_reclamation_buffer_flushSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("mach_vm_deferred_reclamation_buffer_flush", "15.4", _mach_vm_deferred_reclamation_buffer_flushErr)
	}
	_r1 := appleffi.Call2(_mach_vm_deferred_reclamation_buffer_flushSymbol, uintptr(target_task), uintptr(num_entries_to_reclaim))
	return Kern_return_t(_r1), nil
}

// Mach_vm_deferred_reclamation_buffer_flush.
//
// It panics if mach_vm_deferred_reclamation_buffer_flush is unavailable at run time;
// use [TryMach_vm_deferred_reclamation_buffer_flush] to get an error instead.
//
// Introduced in macOS 15.4.
//
// See: https://developer.apple.com/documentation/kernel/4540747-mach_vm_deferred_reclamation_buf
func Mach_vm_deferred_reclamation_buffer_flush(target_task Task_t, num_entries_to_reclaim uint32) Kern_return_t {
	result, callErr := TryMach_vm_deferred_reclamation_buffer_flush(target_task, num_entries_to_reclaim)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mach_vm_deferred_reclamation_buffer_resizeSymbol uintptr
var _mach_vm_deferred_reclamation_buffer_resizeErr error

// TryMach_vm_deferred_reclamation_buffer_resize is like [Mach_vm_deferred_reclamation_buffer_resize] but returns an error
// instead of panicking if mach_vm_deferred_reclamation_buffer_resize is unavailable at run time.
func TryMach_vm_deferred_reclamation_buffer_resize(target_task Task_t, size uint32) (Kern_return_t, error) {
	if _mach_vm_deferred_reclamation_buffer_resizeSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("mach_vm_deferred_reclamation_buffer_resize", "15.4", _mach_vm_deferred_reclamation_buffer_resizeErr)
	}
	_r1 := appleffi.Call2(_mach_vm_deferred_reclamation_buffer_resizeSymbol, uintptr(target_task), uintptr(size))
	return Kern_return_t(_r1), nil
}

// Mach_vm_deferred_reclamation_buffer_resize.
//
// It panics if mach_vm_deferred_reclamation_buffer_resize is unavailable at run time;
// use [TryMach_vm_deferred_reclamation_buffer_resize] to get an error instead.
//
// Introduced in macOS 15.4.
//
// See: https://developer.apple.com/documentation/kernel/4540748-mach_vm_deferred_reclamation_buf
func Mach_vm_deferred_reclamation_buffer_resize(target_task Task_t, size uint32) Kern_return_t {
	result, callErr := TryMach_vm_deferred_reclamation_buffer_resize(target_task, size)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mach_vm_inheritSymbol uintptr
var _mach_vm_inheritErr error

// TryMach_vm_inherit is like [Mach_vm_inherit] but returns an error
// instead of panicking if mach_vm_inherit is unavailable at run time.
func TryMach_vm_inherit(target_task uint32, address Mach_vm_address_t, size Mach_vm_size_t, new_inheritance Vm_inherit_t) (Kern_return_t, error) {
	if _mach_vm_inheritSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("mach_vm_inherit", "10.4", _mach_vm_inheritErr)
	}
	_r1 := appleffi.Call4(_mach_vm_inheritSymbol, uintptr(target_task), uintptr(address), uintptr(size), uintptr(new_inheritance))
	return Kern_return_t(_r1), nil
}

// Mach_vm_inherit.
//
// It panics if mach_vm_inherit is unavailable at run time;
// use [TryMach_vm_inherit] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/kernel/1402141-mach_vm_inherit
func Mach_vm_inherit(target_task uint32, address Mach_vm_address_t, size Mach_vm_size_t, new_inheritance Vm_inherit_t) Kern_return_t {
	result, callErr := TryMach_vm_inherit(target_task, address, size, new_inheritance)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mach_vm_machine_attributeSymbol uintptr
var _mach_vm_machine_attributeErr error

// TryMach_vm_machine_attribute is like [Mach_vm_machine_attribute] but returns an error
// instead of panicking if mach_vm_machine_attribute is unavailable at run time.
func TryMach_vm_machine_attribute(target_task uint32, address Mach_vm_address_t, size Mach_vm_size_t, attribute Vm_machine_attribute_t, value *Vm_machine_attribute_val_t) (Kern_return_t, error) {
	if _mach_vm_machine_attributeSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("mach_vm_machine_attribute", "10.4", _mach_vm_machine_attributeErr)
	}
	_r1 := appleffi.Call5(_mach_vm_machine_attributeSymbol, uintptr(target_task), uintptr(address), uintptr(size), uintptr(attribute), uintptr(unsafe.Pointer(value)))
	return Kern_return_t(_r1), nil
}

// Mach_vm_machine_attribute.
//
// It panics if mach_vm_machine_attribute is unavailable at run time;
// use [TryMach_vm_machine_attribute] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/kernel/1402429-mach_vm_machine_attribute
func Mach_vm_machine_attribute(target_task uint32, address Mach_vm_address_t, size Mach_vm_size_t, attribute Vm_machine_attribute_t, value *Vm_machine_attribute_val_t) Kern_return_t {
	result, callErr := TryMach_vm_machine_attribute(target_task, address, size, attribute, value)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mach_vm_mapSymbol uintptr
var _mach_vm_mapErr error

// TryMach_vm_map is like [Mach_vm_map] but returns an error
// instead of panicking if mach_vm_map is unavailable at run time.
func TryMach_vm_map(target_task uint32, address *Mach_vm_address_t, size Mach_vm_size_t, mask Mach_vm_offset_t, flags int32, object Mem_entry_name_port_t, offset Memory_object_offset_t, copy_ Boolean_t, cur_protection Vm_prot_t, max_protection Vm_prot_t, inheritance Vm_inherit_t) (Kern_return_t, error) {
	if _mach_vm_mapSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("mach_vm_map", "10.4", _mach_vm_mapErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	var _pinner runtime.Pinner
	defer _pinner.Unpin()
	if address != nil {
		_pinner.Pin(address)
	}
	_args[0] = uintptr(target_task)
	_args[1] = uintptr(unsafe.Pointer(address))
	_args[2] = uintptr(size)
	_args[3] = uintptr(mask)
	_args[4] = uintptr(flags)
	_args[5] = uintptr(object)
	_args[6] = uintptr(offset)
	_args[7] = uintptr(copy_)
	_args[8] = uintptr(cur_protection)
	_args[9] = uintptr(max_protection)
	_args[10] = uintptr(inheritance)
	_r1, _, _ := appleffi.CallWidths(_mach_vm_mapSymbol, 11, &_args, 0, 0x3fcf03)
	return Kern_return_t(_r1), nil
}

// Mach_vm_map.
//
// It panics if mach_vm_map is unavailable at run time;
// use [TryMach_vm_map] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/kernel/1402481-mach_vm_map
func Mach_vm_map(target_task uint32, address *Mach_vm_address_t, size Mach_vm_size_t, mask Mach_vm_offset_t, flags int32, object Mem_entry_name_port_t, offset Memory_object_offset_t, copy_ Boolean_t, cur_protection Vm_prot_t, max_protection Vm_prot_t, inheritance Vm_inherit_t) Kern_return_t {
	result, callErr := TryMach_vm_map(target_task, address, size, mask, flags, object, offset, copy_, cur_protection, max_protection, inheritance)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mach_vm_msyncSymbol uintptr
var _mach_vm_msyncErr error

// TryMach_vm_msync is like [Mach_vm_msync] but returns an error
// instead of panicking if mach_vm_msync is unavailable at run time.
func TryMach_vm_msync(target_task uint32, address Mach_vm_address_t, size Mach_vm_size_t, sync_flags Vm_sync_t) (Kern_return_t, error) {
	if _mach_vm_msyncSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("mach_vm_msync", "10.4", _mach_vm_msyncErr)
	}
	_r1 := appleffi.Call4(_mach_vm_msyncSymbol, uintptr(target_task), uintptr(address), uintptr(size), uintptr(sync_flags))
	return Kern_return_t(_r1), nil
}

// Mach_vm_msync.
//
// It panics if mach_vm_msync is unavailable at run time;
// use [TryMach_vm_msync] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/kernel/1402328-mach_vm_msync
func Mach_vm_msync(target_task uint32, address Mach_vm_address_t, size Mach_vm_size_t, sync_flags Vm_sync_t) Kern_return_t {
	result, callErr := TryMach_vm_msync(target_task, address, size, sync_flags)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mach_vm_page_infoSymbol uintptr
var _mach_vm_page_infoErr error

// TryMach_vm_page_info is like [Mach_vm_page_info] but returns an error
// instead of panicking if mach_vm_page_info is unavailable at run time.
func TryMach_vm_page_info(target_task Vm_map_read_t, address Mach_vm_address_t, flavor Vm_page_info_flavor_t, info Vm_page_info_t, infoCnt *Mach_msg_type_number_t) (Kern_return_t, error) {
	if _mach_vm_page_infoSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("mach_vm_page_info", "10.6", _mach_vm_page_infoErr)
	}
	_r1 := appleffi.Call5(_mach_vm_page_infoSymbol, uintptr(target_task), uintptr(address), uintptr(flavor), uintptr(unsafe.Pointer(info)), uintptr(unsafe.Pointer(infoCnt)))
	return Kern_return_t(_r1), nil
}

// Mach_vm_page_info.
//
// It panics if mach_vm_page_info is unavailable at run time;
// use [TryMach_vm_page_info] to get an error instead.
//
// Introduced in macOS 10.6.
//
// See: https://developer.apple.com/documentation/kernel/1402504-mach_vm_page_info
func Mach_vm_page_info(target_task Vm_map_read_t, address Mach_vm_address_t, flavor Vm_page_info_flavor_t, info Vm_page_info_t, infoCnt *Mach_msg_type_number_t) Kern_return_t {
	result, callErr := TryMach_vm_page_info(target_task, address, flavor, info, infoCnt)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mach_vm_page_querySymbol uintptr
var _mach_vm_page_queryErr error

// TryMach_vm_page_query is like [Mach_vm_page_query] but returns an error
// instead of panicking if mach_vm_page_query is unavailable at run time.
func TryMach_vm_page_query(target_map Vm_map_read_t, offset Mach_vm_offset_t, disposition *Integer_t, ref_count *Integer_t) (Kern_return_t, error) {
	if _mach_vm_page_querySymbol == 0 {
		return *new(Kern_return_t), symbolCallError("mach_vm_page_query", "10.4", _mach_vm_page_queryErr)
	}
	_r1 := appleffi.Call4(_mach_vm_page_querySymbol, uintptr(target_map), uintptr(offset), uintptr(unsafe.Pointer(disposition)), uintptr(unsafe.Pointer(ref_count)))
	return Kern_return_t(_r1), nil
}

// Mach_vm_page_query.
//
// It panics if mach_vm_page_query is unavailable at run time;
// use [TryMach_vm_page_query] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/kernel/1402261-mach_vm_page_query
func Mach_vm_page_query(target_map Vm_map_read_t, offset Mach_vm_offset_t, disposition *Integer_t, ref_count *Integer_t) Kern_return_t {
	result, callErr := TryMach_vm_page_query(target_map, offset, disposition, ref_count)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mach_vm_page_range_querySymbol uintptr
var _mach_vm_page_range_queryErr error

// TryMach_vm_page_range_query is like [Mach_vm_page_range_query] but returns an error
// instead of panicking if mach_vm_page_range_query is unavailable at run time.
func TryMach_vm_page_range_query(target_map Vm_map_read_t, address Mach_vm_offset_t, size Mach_vm_size_t, dispositions Mach_vm_address_t, dispositions_count *Mach_vm_size_t) (Kern_return_t, error) {
	if _mach_vm_page_range_querySymbol == 0 {
		return *new(Kern_return_t), symbolCallError("mach_vm_page_range_query", "10.13", _mach_vm_page_range_queryErr)
	}
	_r1 := appleffi.Call5(_mach_vm_page_range_querySymbol, uintptr(target_map), uintptr(address), uintptr(size), uintptr(dispositions), uintptr(unsafe.Pointer(dispositions_count)))
	return Kern_return_t(_r1), nil
}

// Mach_vm_page_range_query.
//
// It panics if mach_vm_page_range_query is unavailable at run time;
// use [TryMach_vm_page_range_query] to get an error instead.
//
// Introduced in macOS 10.13.
//
// See: https://developer.apple.com/documentation/kernel/2890784-mach_vm_page_range_query
func Mach_vm_page_range_query(target_map Vm_map_read_t, address Mach_vm_offset_t, size Mach_vm_size_t, dispositions Mach_vm_address_t, dispositions_count *Mach_vm_size_t) Kern_return_t {
	result, callErr := TryMach_vm_page_range_query(target_map, address, size, dispositions, dispositions_count)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mach_vm_protectSymbol uintptr
var _mach_vm_protectErr error

// TryMach_vm_protect is like [Mach_vm_protect] but returns an error
// instead of panicking if mach_vm_protect is unavailable at run time.
func TryMach_vm_protect(target_task uint32, address Mach_vm_address_t, size Mach_vm_size_t, set_maximum Boolean_t, new_protection Vm_prot_t) (Kern_return_t, error) {
	if _mach_vm_protectSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("mach_vm_protect", "10.4", _mach_vm_protectErr)
	}
	_r1 := appleffi.Call5(_mach_vm_protectSymbol, uintptr(target_task), uintptr(address), uintptr(size), uintptr(set_maximum), uintptr(new_protection))
	return Kern_return_t(_r1), nil
}

// Mach_vm_protect.
//
// It panics if mach_vm_protect is unavailable at run time;
// use [TryMach_vm_protect] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/kernel/1402291-mach_vm_protect
func Mach_vm_protect(target_task uint32, address Mach_vm_address_t, size Mach_vm_size_t, set_maximum Boolean_t, new_protection Vm_prot_t) Kern_return_t {
	result, callErr := TryMach_vm_protect(target_task, address, size, set_maximum, new_protection)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mach_vm_purgable_controlSymbol uintptr
var _mach_vm_purgable_controlErr error

// TryMach_vm_purgable_control is like [Mach_vm_purgable_control] but returns an error
// instead of panicking if mach_vm_purgable_control is unavailable at run time.
func TryMach_vm_purgable_control(target_task uint32, address Mach_vm_address_t, control Vm_purgable_t, state *int32) (Kern_return_t, error) {
	if _mach_vm_purgable_controlSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("mach_vm_purgable_control", "10.5", _mach_vm_purgable_controlErr)
	}
	_r1 := appleffi.Call4(_mach_vm_purgable_controlSymbol, uintptr(target_task), uintptr(address), uintptr(control), uintptr(unsafe.Pointer(state)))
	return Kern_return_t(_r1), nil
}

// Mach_vm_purgable_control.
//
// It panics if mach_vm_purgable_control is unavailable at run time;
// use [TryMach_vm_purgable_control] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/kernel/1402224-mach_vm_purgable_control
func Mach_vm_purgable_control(target_task uint32, address Mach_vm_address_t, control Vm_purgable_t, state *int32) Kern_return_t {
	result, callErr := TryMach_vm_purgable_control(target_task, address, control, state)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mach_vm_range_createSymbol uintptr
var _mach_vm_range_createErr error

// TryMach_vm_range_create is like [Mach_vm_range_create] but returns an error
// instead of panicking if mach_vm_range_create is unavailable at run time.
func TryMach_vm_range_create(target_task uint32, flavor Mach_vm_range_flavor_t, recipes Mach_vm_range_recipes_raw_t, recipesCnt Mach_msg_type_number_t) (Kern_return_t, error) {
	if _mach_vm_range_createSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("mach_vm_range_create", "14.0", _mach_vm_range_createErr)
	}
	_r1 := appleffi.Call4(_mach_vm_range_createSymbol, uintptr(target_task), uintptr(flavor), uintptr(unsafe.Pointer(recipes)), uintptr(recipesCnt))
	return Kern_return_t(_r1), nil
}

// Mach_vm_range_create.
//
// It panics if mach_vm_range_create is unavailable at run time;
// use [TryMach_vm_range_create] to get an error instead.
//
// Introduced in macOS 14.0.
//
// See: https://developer.apple.com/documentation/kernel/4168415-mach_vm_range_create
func Mach_vm_range_create(target_task uint32, flavor Mach_vm_range_flavor_t, recipes Mach_vm_range_recipes_raw_t, recipesCnt Mach_msg_type_number_t) Kern_return_t {
	result, callErr := TryMach_vm_range_create(target_task, flavor, recipes, recipesCnt)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mach_vm_readSymbol uintptr
var _mach_vm_readErr error

// TryMach_vm_read is like [Mach_vm_read] but returns an error
// instead of panicking if mach_vm_read is unavailable at run time.
func TryMach_vm_read(target_task Vm_map_read_t, address Mach_vm_address_t, size Mach_vm_size_t, data *Vm_offset_t, dataCnt *Mach_msg_type_number_t) (Kern_return_t, error) {
	if _mach_vm_readSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("mach_vm_read", "10.4", _mach_vm_readErr)
	}
	_r1 := appleffi.Call5(_mach_vm_readSymbol, uintptr(target_task), uintptr(address), uintptr(size), uintptr(unsafe.Pointer(data)), uintptr(unsafe.Pointer(dataCnt)))
	return Kern_return_t(_r1), nil
}

// Mach_vm_read.
//
// It panics if mach_vm_read is unavailable at run time;
// use [TryMach_vm_read] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/kernel/1402405-mach_vm_read
func Mach_vm_read(target_task Vm_map_read_t, address Mach_vm_address_t, size Mach_vm_size_t, data *Vm_offset_t, dataCnt *Mach_msg_type_number_t) Kern_return_t {
	result, callErr := TryMach_vm_read(target_task, address, size, data, dataCnt)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mach_vm_read_listSymbol uintptr
var _mach_vm_read_listErr error

// TryMach_vm_read_list is like [Mach_vm_read_list] but returns an error
// instead of panicking if mach_vm_read_list is unavailable at run time.
func TryMach_vm_read_list(target_task Vm_map_read_t, data_list *Mach_vm_read_entry_t, count Natural_t) (Kern_return_t, error) {
	if _mach_vm_read_listSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("mach_vm_read_list", "10.4", _mach_vm_read_listErr)
	}
	_r1 := appleffi.Call3(_mach_vm_read_listSymbol, uintptr(target_task), uintptr(unsafe.Pointer(data_list)), uintptr(count))
	return Kern_return_t(_r1), nil
}

// Mach_vm_read_list.
//
// It panics if mach_vm_read_list is unavailable at run time;
// use [TryMach_vm_read_list] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/kernel/1402084-mach_vm_read_list
func Mach_vm_read_list(target_task Vm_map_read_t, data_list *Mach_vm_read_entry_t, count Natural_t) Kern_return_t {
	result, callErr := TryMach_vm_read_list(target_task, data_list, count)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mach_vm_read_overwriteSymbol uintptr
var _mach_vm_read_overwriteErr error

// TryMach_vm_read_overwrite is like [Mach_vm_read_overwrite] but returns an error
// instead of panicking if mach_vm_read_overwrite is unavailable at run time.
func TryMach_vm_read_overwrite(target_task Vm_map_read_t, address Mach_vm_address_t, size Mach_vm_size_t, data Mach_vm_address_t, outsize *Mach_vm_size_t) (Kern_return_t, error) {
	if _mach_vm_read_overwriteSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("mach_vm_read_overwrite", "10.4", _mach_vm_read_overwriteErr)
	}
	_r1 := appleffi.Call5(_mach_vm_read_overwriteSymbol, uintptr(target_task), uintptr(address), uintptr(size), uintptr(data), uintptr(unsafe.Pointer(outsize)))
	return Kern_return_t(_r1), nil
}

// Mach_vm_read_overwrite.
//
// It panics if mach_vm_read_overwrite is unavailable at run time;
// use [TryMach_vm_read_overwrite] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/kernel/1402127-mach_vm_read_overwrite
func Mach_vm_read_overwrite(target_task Vm_map_read_t, address Mach_vm_address_t, size Mach_vm_size_t, data Mach_vm_address_t, outsize *Mach_vm_size_t) Kern_return_t {
	result, callErr := TryMach_vm_read_overwrite(target_task, address, size, data, outsize)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mach_vm_reclaim_update_kernel_accounting_trapSymbol uintptr
var _mach_vm_reclaim_update_kernel_accounting_trapErr error

// TryMach_vm_reclaim_update_kernel_accounting_trap is like [Mach_vm_reclaim_update_kernel_accounting_trap] but returns an error
// instead of panicking if mach_vm_reclaim_update_kernel_accounting_trap is unavailable at run time.
func TryMach_vm_reclaim_update_kernel_accounting_trap(target_tport Mach_port_name_t, bytes_reclaimed *uint64, next_deadline *uint64) (Mach_error_t, error) {
	if _mach_vm_reclaim_update_kernel_accounting_trapSymbol == 0 {
		return *new(Mach_error_t), symbolCallError("mach_vm_reclaim_update_kernel_accounting_trap", "", _mach_vm_reclaim_update_kernel_accounting_trapErr)
	}
	_r1 := appleffi.Call3(_mach_vm_reclaim_update_kernel_accounting_trapSymbol, uintptr(target_tport), uintptr(unsafe.Pointer(bytes_reclaimed)), uintptr(unsafe.Pointer(next_deadline)))
	return Mach_error_t(_r1), nil
}

// Mach_vm_reclaim_update_kernel_accounting_trap.
//
// It panics if mach_vm_reclaim_update_kernel_accounting_trap is unavailable at run time;
// use [TryMach_vm_reclaim_update_kernel_accounting_trap] to get an error instead.
func Mach_vm_reclaim_update_kernel_accounting_trap(target_tport Mach_port_name_t, bytes_reclaimed *uint64, next_deadline *uint64) Mach_error_t {
	result, callErr := TryMach_vm_reclaim_update_kernel_accounting_trap(target_tport, bytes_reclaimed, next_deadline)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mach_vm_regionSymbol uintptr
var _mach_vm_regionErr error

// TryMach_vm_region is like [Mach_vm_region] but returns an error
// instead of panicking if mach_vm_region is unavailable at run time.
func TryMach_vm_region(target_task Vm_map_read_t, address *Mach_vm_address_t, size *Mach_vm_size_t, flavor Vm_region_flavor_t, info Vm_region_info_t, infoCnt *Mach_msg_type_number_t, object_name *uint32) (Kern_return_t, error) {
	if _mach_vm_regionSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("mach_vm_region", "10.4", _mach_vm_regionErr)
	}
	_r1 := appleffi.Call7(_mach_vm_regionSymbol, uintptr(target_task), uintptr(unsafe.Pointer(address)), uintptr(unsafe.Pointer(size)), uintptr(flavor), uintptr(unsafe.Pointer(info)), uintptr(unsafe.Pointer(infoCnt)), uintptr(unsafe.Pointer(object_name)))
	return Kern_return_t(_r1), nil
}

// Mach_vm_region.
//
// It panics if mach_vm_region is unavailable at run time;
// use [TryMach_vm_region] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/kernel/1402149-mach_vm_region
func Mach_vm_region(target_task Vm_map_read_t, address *Mach_vm_address_t, size *Mach_vm_size_t, flavor Vm_region_flavor_t, info Vm_region_info_t, infoCnt *Mach_msg_type_number_t, object_name *uint32) Kern_return_t {
	result, callErr := TryMach_vm_region(target_task, address, size, flavor, info, infoCnt, object_name)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mach_vm_region_recurseSymbol uintptr
var _mach_vm_region_recurseErr error

// TryMach_vm_region_recurse is like [Mach_vm_region_recurse] but returns an error
// instead of panicking if mach_vm_region_recurse is unavailable at run time.
func TryMach_vm_region_recurse(target_task Vm_map_read_t, address *Mach_vm_address_t, size *Mach_vm_size_t, nesting_depth *Natural_t, info Vm_region_recurse_info_t, infoCnt *Mach_msg_type_number_t) (Kern_return_t, error) {
	if _mach_vm_region_recurseSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("mach_vm_region_recurse", "10.4", _mach_vm_region_recurseErr)
	}
	_r1 := appleffi.Call6(_mach_vm_region_recurseSymbol, uintptr(target_task), uintptr(unsafe.Pointer(address)), uintptr(unsafe.Pointer(size)), uintptr(unsafe.Pointer(nesting_depth)), uintptr(unsafe.Pointer(info)), uintptr(unsafe.Pointer(infoCnt)))
	return Kern_return_t(_r1), nil
}

// Mach_vm_region_recurse.
//
// It panics if mach_vm_region_recurse is unavailable at run time;
// use [TryMach_vm_region_recurse] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/kernel/1402114-mach_vm_region_recurse
func Mach_vm_region_recurse(target_task Vm_map_read_t, address *Mach_vm_address_t, size *Mach_vm_size_t, nesting_depth *Natural_t, info Vm_region_recurse_info_t, infoCnt *Mach_msg_type_number_t) Kern_return_t {
	result, callErr := TryMach_vm_region_recurse(target_task, address, size, nesting_depth, info, infoCnt)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mach_vm_remapSymbol uintptr
var _mach_vm_remapErr error

// TryMach_vm_remap is like [Mach_vm_remap] but returns an error
// instead of panicking if mach_vm_remap is unavailable at run time.
func TryMach_vm_remap(target_task uint32, target_address *Mach_vm_address_t, size Mach_vm_size_t, mask Mach_vm_offset_t, flags int32, src_task uint32, src_address Mach_vm_address_t, copy_ Boolean_t, cur_protection *Vm_prot_t, max_protection *Vm_prot_t, inheritance Vm_inherit_t) (Kern_return_t, error) {
	if _mach_vm_remapSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("mach_vm_remap", "10.4", _mach_vm_remapErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	var _pinner runtime.Pinner
	defer _pinner.Unpin()
	if target_address != nil {
		_pinner.Pin(target_address)
	}
	if cur_protection != nil {
		_pinner.Pin(cur_protection)
	}
	if max_protection != nil {
		_pinner.Pin(max_protection)
	}
	_args[0] = uintptr(target_task)
	_args[1] = uintptr(unsafe.Pointer(target_address))
	_args[2] = uintptr(size)
	_args[3] = uintptr(mask)
	_args[4] = uintptr(flags)
	_args[5] = uintptr(src_task)
	_args[6] = uintptr(src_address)
	_args[7] = uintptr(copy_)
	_args[8] = uintptr(unsafe.Pointer(cur_protection))
	_args[9] = uintptr(unsafe.Pointer(max_protection))
	_args[10] = uintptr(inheritance)
	_r1, _, _ := appleffi.CallWidths(_mach_vm_remapSymbol, 11, &_args, 0, 0x30cf03)
	return Kern_return_t(_r1), nil
}

// Mach_vm_remap.
//
// It panics if mach_vm_remap is unavailable at run time;
// use [TryMach_vm_remap] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/kernel/1402218-mach_vm_remap
func Mach_vm_remap(target_task uint32, target_address *Mach_vm_address_t, size Mach_vm_size_t, mask Mach_vm_offset_t, flags int32, src_task uint32, src_address Mach_vm_address_t, copy_ Boolean_t, cur_protection *Vm_prot_t, max_protection *Vm_prot_t, inheritance Vm_inherit_t) Kern_return_t {
	result, callErr := TryMach_vm_remap(target_task, target_address, size, mask, flags, src_task, src_address, copy_, cur_protection, max_protection, inheritance)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mach_vm_remap_newSymbol uintptr
var _mach_vm_remap_newErr error

// TryMach_vm_remap_new is like [Mach_vm_remap_new] but returns an error
// instead of panicking if mach_vm_remap_new is unavailable at run time.
func TryMach_vm_remap_new(target_task uint32, target_address *Mach_vm_address_t, size Mach_vm_size_t, mask Mach_vm_offset_t, flags int32, src_task Vm_map_read_t, src_address Mach_vm_address_t, copy_ Boolean_t, cur_protection *Vm_prot_t, max_protection *Vm_prot_t, inheritance Vm_inherit_t) (Kern_return_t, error) {
	if _mach_vm_remap_newSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("mach_vm_remap_new", "11.3", _mach_vm_remap_newErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	var _pinner runtime.Pinner
	defer _pinner.Unpin()
	if target_address != nil {
		_pinner.Pin(target_address)
	}
	if cur_protection != nil {
		_pinner.Pin(cur_protection)
	}
	if max_protection != nil {
		_pinner.Pin(max_protection)
	}
	_args[0] = uintptr(target_task)
	_args[1] = uintptr(unsafe.Pointer(target_address))
	_args[2] = uintptr(size)
	_args[3] = uintptr(mask)
	_args[4] = uintptr(flags)
	_args[5] = uintptr(src_task)
	_args[6] = uintptr(src_address)
	_args[7] = uintptr(copy_)
	_args[8] = uintptr(unsafe.Pointer(cur_protection))
	_args[9] = uintptr(unsafe.Pointer(max_protection))
	_args[10] = uintptr(inheritance)
	_r1, _, _ := appleffi.CallWidths(_mach_vm_remap_newSymbol, 11, &_args, 0, 0x30cf03)
	return Kern_return_t(_r1), nil
}

// Mach_vm_remap_new.
//
// It panics if mach_vm_remap_new is unavailable at run time;
// use [TryMach_vm_remap_new] to get an error instead.
//
// Introduced in macOS 11.3.
//
// See: https://developer.apple.com/documentation/kernel/3727986-mach_vm_remap_new
func Mach_vm_remap_new(target_task uint32, target_address *Mach_vm_address_t, size Mach_vm_size_t, mask Mach_vm_offset_t, flags int32, src_task Vm_map_read_t, src_address Mach_vm_address_t, copy_ Boolean_t, cur_protection *Vm_prot_t, max_protection *Vm_prot_t, inheritance Vm_inherit_t) Kern_return_t {
	result, callErr := TryMach_vm_remap_new(target_task, target_address, size, mask, flags, src_task, src_address, copy_, cur_protection, max_protection, inheritance)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mach_vm_wireSymbol uintptr
var _mach_vm_wireErr error

// TryMach_vm_wire is like [Mach_vm_wire] but returns an error
// instead of panicking if mach_vm_wire is unavailable at run time.
func TryMach_vm_wire(host_priv Host_priv_t, task uint32, address Mach_vm_address_t, size Mach_vm_size_t, desired_access Vm_prot_t) (Kern_return_t, error) {
	if _mach_vm_wireSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("mach_vm_wire", "10.4", _mach_vm_wireErr)
	}
	_r1 := appleffi.Call5(_mach_vm_wireSymbol, uintptr(host_priv), uintptr(task), uintptr(address), uintptr(size), uintptr(desired_access))
	return Kern_return_t(_r1), nil
}

// Mach_vm_wire.
//
// It panics if mach_vm_wire is unavailable at run time;
// use [TryMach_vm_wire] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/kernel/1588962-mach_vm_wire
func Mach_vm_wire(host_priv Host_priv_t, task uint32, address Mach_vm_address_t, size Mach_vm_size_t, desired_access Vm_prot_t) Kern_return_t {
	result, callErr := TryMach_vm_wire(host_priv, task, address, size, desired_access)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mach_vm_writeSymbol uintptr
var _mach_vm_writeErr error

// TryMach_vm_write is like [Mach_vm_write] but returns an error
// instead of panicking if mach_vm_write is unavailable at run time.
func TryMach_vm_write(target_task uint32, address Mach_vm_address_t, data Vm_offset_t, dataCnt Mach_msg_type_number_t) (Kern_return_t, error) {
	if _mach_vm_writeSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("mach_vm_write", "10.4", _mach_vm_writeErr)
	}
	_r1 := appleffi.Call4(_mach_vm_writeSymbol, uintptr(target_task), uintptr(address), uintptr(data), uintptr(dataCnt))
	return Kern_return_t(_r1), nil
}

// Mach_vm_write.
//
// It panics if mach_vm_write is unavailable at run time;
// use [TryMach_vm_write] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/kernel/1402070-mach_vm_write
func Mach_vm_write(target_task uint32, address Mach_vm_address_t, data Vm_offset_t, dataCnt Mach_msg_type_number_t) Kern_return_t {
	result, callErr := TryMach_vm_write(target_task, address, data, dataCnt)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mach_voucher_attr_commandSymbol uintptr
var _mach_voucher_attr_commandErr error

// TryMach_voucher_attr_command is like [Mach_voucher_attr_command] but returns an error
// instead of panicking if mach_voucher_attr_command is unavailable at run time.
func TryMach_voucher_attr_command(voucher Ipc_voucher_t, key Mach_voucher_attr_key_t, command Mach_voucher_attr_command_t, in_content Mach_voucher_attr_content_t, in_contentCnt Mach_msg_type_number_t, out_content Mach_voucher_attr_content_t, out_contentCnt *Mach_msg_type_number_t) (Kern_return_t, error) {
	if _mach_voucher_attr_commandSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("mach_voucher_attr_command", "10.10", _mach_voucher_attr_commandErr)
	}
	_r1 := appleffi.Call7(_mach_voucher_attr_commandSymbol, uintptr(voucher), uintptr(key), uintptr(command), uintptr(unsafe.Pointer(in_content)), uintptr(in_contentCnt), uintptr(unsafe.Pointer(out_content)), uintptr(unsafe.Pointer(out_contentCnt)))
	return Kern_return_t(_r1), nil
}

// Mach_voucher_attr_command.
//
// It panics if mach_voucher_attr_command is unavailable at run time;
// use [TryMach_voucher_attr_command] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1410145-mach_voucher_attr_command
func Mach_voucher_attr_command(voucher Ipc_voucher_t, key Mach_voucher_attr_key_t, command Mach_voucher_attr_command_t, in_content Mach_voucher_attr_content_t, in_contentCnt Mach_msg_type_number_t, out_content Mach_voucher_attr_content_t, out_contentCnt *Mach_msg_type_number_t) Kern_return_t {
	result, callErr := TryMach_voucher_attr_command(voucher, key, command, in_content, in_contentCnt, out_content, out_contentCnt)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mach_voucher_deallocateSymbol uintptr
var _mach_voucher_deallocateErr error

// TryMach_voucher_deallocate is like [Mach_voucher_deallocate] but returns an error
// instead of panicking if mach_voucher_deallocate is unavailable at run time.
func TryMach_voucher_deallocate(voucher Mach_port_name_t) (Kern_return_t, error) {
	if _mach_voucher_deallocateSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("mach_voucher_deallocate", "", _mach_voucher_deallocateErr)
	}
	_r1 := appleffi.Call1(_mach_voucher_deallocateSymbol, uintptr(voucher))
	return Kern_return_t(_r1), nil
}

// Mach_voucher_deallocate.
//
// It panics if mach_voucher_deallocate is unavailable at run time;
// use [TryMach_voucher_deallocate] to get an error instead.
func Mach_voucher_deallocate(voucher Mach_port_name_t) Kern_return_t {
	result, callErr := TryMach_voucher_deallocate(voucher)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mach_voucher_debug_info func(task Ipc_space_read_t, voucher_name Mach_port_name_t, recipes Mach_voucher_attr_raw_recipe_array_t, recipesCnt *Mach_msg_type_number_t) Kern_return_t
var _mach_voucher_debug_infoErr error

// TryMach_voucher_debug_info is like [Mach_voucher_debug_info] but returns an error
// instead of panicking if mach_voucher_debug_info is unavailable at run time.
func TryMach_voucher_debug_info(task Ipc_space_read_t, voucher_name Mach_port_name_t, recipes Mach_voucher_attr_raw_recipe_array_t, recipesCnt *Mach_msg_type_number_t) (Kern_return_t, error) {
	if _mach_voucher_debug_info == nil {
		return *new(Kern_return_t), symbolCallError("mach_voucher_debug_info", "10.10", _mach_voucher_debug_infoErr)
	}
	return _mach_voucher_debug_info(task, voucher_name, recipes, recipesCnt), nil
}

// Mach_voucher_debug_info.
//
// It panics if mach_voucher_debug_info is unavailable at run time;
// use [TryMach_voucher_debug_info] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1410149-mach_voucher_debug_info
func Mach_voucher_debug_info(task Ipc_space_read_t, voucher_name Mach_port_name_t, recipes Mach_voucher_attr_raw_recipe_array_t, recipesCnt *Mach_msg_type_number_t) Kern_return_t {
	result, callErr := TryMach_voucher_debug_info(task, voucher_name, recipes, recipesCnt)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mach_voucher_extract_all_attr_recipes func(voucher Ipc_voucher_t, recipes Mach_voucher_attr_raw_recipe_array_t, recipesCnt *Mach_msg_type_number_t) Kern_return_t
var _mach_voucher_extract_all_attr_recipesErr error

// TryMach_voucher_extract_all_attr_recipes is like [Mach_voucher_extract_all_attr_recipes] but returns an error
// instead of panicking if mach_voucher_extract_all_attr_recipes is unavailable at run time.
func TryMach_voucher_extract_all_attr_recipes(voucher Ipc_voucher_t, recipes Mach_voucher_attr_raw_recipe_array_t, recipesCnt *Mach_msg_type_number_t) (Kern_return_t, error) {
	if _mach_voucher_extract_all_attr_recipes == nil {
		return *new(Kern_return_t), symbolCallError("mach_voucher_extract_all_attr_recipes", "10.10", _mach_voucher_extract_all_attr_recipesErr)
	}
	return _mach_voucher_extract_all_attr_recipes(voucher, recipes, recipesCnt), nil
}

// Mach_voucher_extract_all_attr_recipes.
//
// It panics if mach_voucher_extract_all_attr_recipes is unavailable at run time;
// use [TryMach_voucher_extract_all_attr_recipes] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1410119-mach_voucher_extract_all_attr_re
func Mach_voucher_extract_all_attr_recipes(voucher Ipc_voucher_t, recipes Mach_voucher_attr_raw_recipe_array_t, recipesCnt *Mach_msg_type_number_t) Kern_return_t {
	result, callErr := TryMach_voucher_extract_all_attr_recipes(voucher, recipes, recipesCnt)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mach_voucher_extract_attr_contentSymbol uintptr
var _mach_voucher_extract_attr_contentErr error

// TryMach_voucher_extract_attr_content is like [Mach_voucher_extract_attr_content] but returns an error
// instead of panicking if mach_voucher_extract_attr_content is unavailable at run time.
func TryMach_voucher_extract_attr_content(voucher Ipc_voucher_t, key Mach_voucher_attr_key_t, content Mach_voucher_attr_content_t, contentCnt *Mach_msg_type_number_t) (Kern_return_t, error) {
	if _mach_voucher_extract_attr_contentSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("mach_voucher_extract_attr_content", "10.10", _mach_voucher_extract_attr_contentErr)
	}
	_r1 := appleffi.Call4(_mach_voucher_extract_attr_contentSymbol, uintptr(voucher), uintptr(key), uintptr(unsafe.Pointer(content)), uintptr(unsafe.Pointer(contentCnt)))
	return Kern_return_t(_r1), nil
}

// Mach_voucher_extract_attr_content.
//
// It panics if mach_voucher_extract_attr_content is unavailable at run time;
// use [TryMach_voucher_extract_attr_content] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1410080-mach_voucher_extract_attr_conten
func Mach_voucher_extract_attr_content(voucher Ipc_voucher_t, key Mach_voucher_attr_key_t, content Mach_voucher_attr_content_t, contentCnt *Mach_msg_type_number_t) Kern_return_t {
	result, callErr := TryMach_voucher_extract_attr_content(voucher, key, content, contentCnt)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mach_voucher_extract_attr_recipeSymbol uintptr
var _mach_voucher_extract_attr_recipeErr error

// TryMach_voucher_extract_attr_recipe is like [Mach_voucher_extract_attr_recipe] but returns an error
// instead of panicking if mach_voucher_extract_attr_recipe is unavailable at run time.
func TryMach_voucher_extract_attr_recipe(voucher Ipc_voucher_t, key Mach_voucher_attr_key_t, recipe Mach_voucher_attr_raw_recipe_t, recipeCnt *Mach_msg_type_number_t) (Kern_return_t, error) {
	if _mach_voucher_extract_attr_recipeSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("mach_voucher_extract_attr_recipe", "10.10", _mach_voucher_extract_attr_recipeErr)
	}
	_r1 := appleffi.Call4(_mach_voucher_extract_attr_recipeSymbol, uintptr(voucher), uintptr(key), uintptr(unsafe.Pointer(recipe)), uintptr(unsafe.Pointer(recipeCnt)))
	return Kern_return_t(_r1), nil
}

// Mach_voucher_extract_attr_recipe.
//
// It panics if mach_voucher_extract_attr_recipe is unavailable at run time;
// use [TryMach_voucher_extract_attr_recipe] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1410137-mach_voucher_extract_attr_recipe
func Mach_voucher_extract_attr_recipe(voucher Ipc_voucher_t, key Mach_voucher_attr_key_t, recipe Mach_voucher_attr_raw_recipe_t, recipeCnt *Mach_msg_type_number_t) Kern_return_t {
	result, callErr := TryMach_voucher_extract_attr_recipe(voucher, key, recipe, recipeCnt)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mach_voucher_extract_attr_recipe_trapSymbol uintptr
var _mach_voucher_extract_attr_recipe_trapErr error

// TryMach_voucher_extract_attr_recipe_trap is like [Mach_voucher_extract_attr_recipe_trap] but returns an error
// instead of panicking if mach_voucher_extract_attr_recipe_trap is unavailable at run time.
func TryMach_voucher_extract_attr_recipe_trap(voucher_name Mach_port_name_t, key Mach_voucher_attr_key_t, recipe Mach_voucher_attr_raw_recipe_t, recipe_size *Mach_msg_type_number_t) (Kern_return_t, error) {
	if _mach_voucher_extract_attr_recipe_trapSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("mach_voucher_extract_attr_recipe_trap", "", _mach_voucher_extract_attr_recipe_trapErr)
	}
	_r1 := appleffi.Call4(_mach_voucher_extract_attr_recipe_trapSymbol, uintptr(voucher_name), uintptr(key), uintptr(unsafe.Pointer(recipe)), uintptr(unsafe.Pointer(recipe_size)))
	return Kern_return_t(_r1), nil
}

// Mach_voucher_extract_attr_recipe_trap.
//
// It panics if mach_voucher_extract_attr_recipe_trap is unavailable at run time;
// use [TryMach_voucher_extract_attr_recipe_trap] to get an error instead.
func Mach_voucher_extract_attr_recipe_trap(voucher_name Mach_port_name_t, key Mach_voucher_attr_key_t, recipe Mach_voucher_attr_raw_recipe_t, recipe_size *Mach_msg_type_number_t) Kern_return_t {
	result, callErr := TryMach_voucher_extract_attr_recipe_trap(voucher_name, key, recipe, recipe_size)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mach_zone_force_gcSymbol uintptr
var _mach_zone_force_gcErr error

// TryMach_zone_force_gc is like [Mach_zone_force_gc] but returns an error
// instead of panicking if mach_zone_force_gc is unavailable at run time.
func TryMach_zone_force_gc(host Host_t) (Kern_return_t, error) {
	if _mach_zone_force_gcSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("mach_zone_force_gc", "10.8", _mach_zone_force_gcErr)
	}
	_r1 := appleffi.Call1(_mach_zone_force_gcSymbol, uintptr(host))
	return Kern_return_t(_r1), nil
}

// Mach_zone_force_gc.
//
// It panics if mach_zone_force_gc is unavailable at run time;
// use [TryMach_zone_force_gc] to get an error instead.
//
// Introduced in macOS 10.8.
//
// See: https://developer.apple.com/documentation/kernel/1502550-mach_zone_force_gc
func Mach_zone_force_gc(host Host_t) Kern_return_t {
	result, callErr := TryMach_zone_force_gc(host)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mach_zone_get_btlog_records func(host Host_priv_t, name struct{ Value Mach_zone_name_t }, recs *Zone_btrecord_array_t, recsCnt *Mach_msg_type_number_t) Kern_return_t
var _mach_zone_get_btlog_recordsErr error

// TryMach_zone_get_btlog_records is like [Mach_zone_get_btlog_records] but returns an error
// instead of panicking if mach_zone_get_btlog_records is unavailable at run time.
func TryMach_zone_get_btlog_records(host Host_priv_t, name Mach_zone_name_t, recs *Zone_btrecord_array_t, recsCnt *Mach_msg_type_number_t) (Kern_return_t, error) {
	if _mach_zone_get_btlog_records == nil {
		return *new(Kern_return_t), symbolCallError("mach_zone_get_btlog_records", "10.14", _mach_zone_get_btlog_recordsErr)
	}
	return _mach_zone_get_btlog_records(host, struct{ Value Mach_zone_name_t }{name}, recs, recsCnt), nil
}

// Mach_zone_get_btlog_records.
//
// It panics if mach_zone_get_btlog_records is unavailable at run time;
// use [TryMach_zone_get_btlog_records] to get an error instead.
//
// Introduced in macOS 10.14.
//
// See: https://developer.apple.com/documentation/kernel/2977296-mach_zone_get_btlog_records
func Mach_zone_get_btlog_records(host Host_priv_t, name Mach_zone_name_t, recs *Zone_btrecord_array_t, recsCnt *Mach_msg_type_number_t) Kern_return_t {
	result, callErr := TryMach_zone_get_btlog_records(host, name, recs, recsCnt)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mach_zone_get_zlog_zonesSymbol uintptr
var _mach_zone_get_zlog_zonesErr error

// TryMach_zone_get_zlog_zones is like [Mach_zone_get_zlog_zones] but returns an error
// instead of panicking if mach_zone_get_zlog_zones is unavailable at run time.
func TryMach_zone_get_zlog_zones(host Host_priv_t, names *Mach_zone_name_array_t, namesCnt *Mach_msg_type_number_t) (Kern_return_t, error) {
	if _mach_zone_get_zlog_zonesSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("mach_zone_get_zlog_zones", "10.14", _mach_zone_get_zlog_zonesErr)
	}
	_r1 := appleffi.Call3(_mach_zone_get_zlog_zonesSymbol, uintptr(host), uintptr(unsafe.Pointer(names)), uintptr(unsafe.Pointer(namesCnt)))
	return Kern_return_t(_r1), nil
}

// Mach_zone_get_zlog_zones.
//
// It panics if mach_zone_get_zlog_zones is unavailable at run time;
// use [TryMach_zone_get_zlog_zones] to get an error instead.
//
// Introduced in macOS 10.14.
//
// See: https://developer.apple.com/documentation/kernel/2977297-mach_zone_get_zlog_zones
func Mach_zone_get_zlog_zones(host Host_priv_t, names *Mach_zone_name_array_t, namesCnt *Mach_msg_type_number_t) Kern_return_t {
	result, callErr := TryMach_zone_get_zlog_zones(host, names, namesCnt)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mach_zone_infoSymbol uintptr
var _mach_zone_infoErr error

// TryMach_zone_info is like [Mach_zone_info] but returns an error
// instead of panicking if mach_zone_info is unavailable at run time.
func TryMach_zone_info(host uint32, names *Mach_zone_name_array_t, namesCnt *Mach_msg_type_number_t, info *Mach_zone_info_array_t, infoCnt *Mach_msg_type_number_t) (Kern_return_t, error) {
	if _mach_zone_infoSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("mach_zone_info", "10.7", _mach_zone_infoErr)
	}
	_r1 := appleffi.Call5(_mach_zone_infoSymbol, uintptr(host), uintptr(unsafe.Pointer(names)), uintptr(unsafe.Pointer(namesCnt)), uintptr(unsafe.Pointer(info)), uintptr(unsafe.Pointer(infoCnt)))
	return Kern_return_t(_r1), nil
}

// Mach_zone_info.
//
// It panics if mach_zone_info is unavailable at run time;
// use [TryMach_zone_info] to get an error instead.
//
// Introduced in macOS 10.7.
//
// See: https://developer.apple.com/documentation/kernel/1502472-mach_zone_info
func Mach_zone_info(host uint32, names *Mach_zone_name_array_t, namesCnt *Mach_msg_type_number_t, info *Mach_zone_info_array_t, infoCnt *Mach_msg_type_number_t) Kern_return_t {
	result, callErr := TryMach_zone_info(host, names, namesCnt, info, infoCnt)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mach_zone_info_for_largest_zoneSymbol uintptr
var _mach_zone_info_for_largest_zoneErr error

// TryMach_zone_info_for_largest_zone is like [Mach_zone_info_for_largest_zone] but returns an error
// instead of panicking if mach_zone_info_for_largest_zone is unavailable at run time.
func TryMach_zone_info_for_largest_zone(host Host_priv_t, name *Mach_zone_name_t, info *Mach_zone_info_t) (Kern_return_t, error) {
	if _mach_zone_info_for_largest_zoneSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("mach_zone_info_for_largest_zone", "10.13.4", _mach_zone_info_for_largest_zoneErr)
	}
	_r1 := appleffi.Call3(_mach_zone_info_for_largest_zoneSymbol, uintptr(host), uintptr(unsafe.Pointer(name)), uintptr(unsafe.Pointer(info)))
	return Kern_return_t(_r1), nil
}

// Mach_zone_info_for_largest_zone.
//
// It panics if mach_zone_info_for_largest_zone is unavailable at run time;
// use [TryMach_zone_info_for_largest_zone] to get an error instead.
//
// Introduced in macOS 10.13.4.
//
// See: https://developer.apple.com/documentation/kernel/2937923-mach_zone_info_for_largest_zone
func Mach_zone_info_for_largest_zone(host Host_priv_t, name *Mach_zone_name_t, info *Mach_zone_info_t) Kern_return_t {
	result, callErr := TryMach_zone_info_for_largest_zone(host, name, info)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mach_zone_info_for_zone func(host Host_priv_t, name struct{ Value Mach_zone_name_t }, info *Mach_zone_info_t) Kern_return_t
var _mach_zone_info_for_zoneErr error

// TryMach_zone_info_for_zone is like [Mach_zone_info_for_zone] but returns an error
// instead of panicking if mach_zone_info_for_zone is unavailable at run time.
func TryMach_zone_info_for_zone(host Host_priv_t, name Mach_zone_name_t, info *Mach_zone_info_t) (Kern_return_t, error) {
	if _mach_zone_info_for_zone == nil {
		return *new(Kern_return_t), symbolCallError("mach_zone_info_for_zone", "10.13.4", _mach_zone_info_for_zoneErr)
	}
	return _mach_zone_info_for_zone(host, struct{ Value Mach_zone_name_t }{name}, info), nil
}

// Mach_zone_info_for_zone.
//
// It panics if mach_zone_info_for_zone is unavailable at run time;
// use [TryMach_zone_info_for_zone] to get an error instead.
//
// Introduced in macOS 10.13.4.
//
// See: https://developer.apple.com/documentation/kernel/2937922-mach_zone_info_for_zone
func Mach_zone_info_for_zone(host Host_priv_t, name Mach_zone_name_t, info *Mach_zone_info_t) Kern_return_t {
	result, callErr := TryMach_zone_info_for_zone(host, name, info)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _macx_backing_store_recoverySymbol uintptr
var _macx_backing_store_recoveryErr error

// TryMacx_backing_store_recovery is like [Macx_backing_store_recovery] but returns an error
// instead of panicking if macx_backing_store_recovery is unavailable at run time.
func TryMacx_backing_store_recovery(pid int32) (Kern_return_t, error) {
	if _macx_backing_store_recoverySymbol == 0 {
		return *new(Kern_return_t), symbolCallError("macx_backing_store_recovery", "", _macx_backing_store_recoveryErr)
	}
	_r1 := appleffi.Call1(_macx_backing_store_recoverySymbol, uintptr(pid))
	return Kern_return_t(_r1), nil
}

// Macx_backing_store_recovery.
//
// It panics if macx_backing_store_recovery is unavailable at run time;
// use [TryMacx_backing_store_recovery] to get an error instead.
func Macx_backing_store_recovery(pid int32) Kern_return_t {
	result, callErr := TryMacx_backing_store_recovery(pid)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _macx_backing_store_suspendSymbol uintptr
var _macx_backing_store_suspendErr error

// TryMacx_backing_store_suspend is like [Macx_backing_store_suspend] but returns an error
// instead of panicking if macx_backing_store_suspend is unavailable at run time.
func TryMacx_backing_store_suspend(suspend Boolean_t) (Kern_return_t, error) {
	if _macx_backing_store_suspendSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("macx_backing_store_suspend", "", _macx_backing_store_suspendErr)
	}
	_r1 := appleffi.Call1(_macx_backing_store_suspendSymbol, uintptr(suspend))
	return Kern_return_t(_r1), nil
}

// Macx_backing_store_suspend.
//
// It panics if macx_backing_store_suspend is unavailable at run time;
// use [TryMacx_backing_store_suspend] to get an error instead.
func Macx_backing_store_suspend(suspend Boolean_t) Kern_return_t {
	result, callErr := TryMacx_backing_store_suspend(suspend)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _macx_swapoffSymbol uintptr
var _macx_swapoffErr error

// TryMacx_swapoff is like [Macx_swapoff] but returns an error
// instead of panicking if macx_swapoff is unavailable at run time.
func TryMacx_swapoff(filename uint64, flags int32) (Kern_return_t, error) {
	if _macx_swapoffSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("macx_swapoff", "", _macx_swapoffErr)
	}
	_r1 := appleffi.Call2(_macx_swapoffSymbol, uintptr(filename), uintptr(flags))
	return Kern_return_t(_r1), nil
}

// Macx_swapoff.
//
// It panics if macx_swapoff is unavailable at run time;
// use [TryMacx_swapoff] to get an error instead.
func Macx_swapoff(filename uint64, flags int32) Kern_return_t {
	result, callErr := TryMacx_swapoff(filename, flags)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _macx_swaponSymbol uintptr
var _macx_swaponErr error

// TryMacx_swapon is like [Macx_swapon] but returns an error
// instead of panicking if macx_swapon is unavailable at run time.
func TryMacx_swapon(filename uint64, flags int32, size int32, priority int32) (Kern_return_t, error) {
	if _macx_swaponSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("macx_swapon", "", _macx_swaponErr)
	}
	_r1 := appleffi.Call4(_macx_swaponSymbol, uintptr(filename), uintptr(flags), uintptr(size), uintptr(priority))
	return Kern_return_t(_r1), nil
}

// Macx_swapon.
//
// It panics if macx_swapon is unavailable at run time;
// use [TryMacx_swapon] to get an error instead.
func Macx_swapon(filename uint64, flags int32, size int32, priority int32) Kern_return_t {
	result, callErr := TryMacx_swapon(filename, flags, size, priority)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _macx_triggersSymbol uintptr
var _macx_triggersErr error

// TryMacx_triggers is like [Macx_triggers] but returns an error
// instead of panicking if macx_triggers is unavailable at run time.
func TryMacx_triggers(hi_water int32, low_water int32, flags int32, alert_port uint32) (Kern_return_t, error) {
	if _macx_triggersSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("macx_triggers", "", _macx_triggersErr)
	}
	_r1 := appleffi.Call4(_macx_triggersSymbol, uintptr(hi_water), uintptr(low_water), uintptr(flags), uintptr(alert_port))
	return Kern_return_t(_r1), nil
}

// Macx_triggers.
//
// It panics if macx_triggers is unavailable at run time;
// use [TryMacx_triggers] to get an error instead.
func Macx_triggers(hi_water int32, low_water int32, flags int32, alert_port uint32) Kern_return_t {
	result, callErr := TryMacx_triggers(hi_water, low_water, flags, alert_port)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _memchrSymbol uintptr
var _memchrErr error

// TryMemchr is like [Memchr] but returns an error
// instead of panicking if memchr is unavailable at run time.
func TryMemchr(arg0 unsafe.Pointer, arg1 int32, arg2 uintptr) (unsafe.Pointer, error) {
	if _memchrSymbol == 0 {
		return nil, symbolCallError("memchr", "10.9", _memchrErr)
	}
	_r1 := appleffi.Call3(_memchrSymbol, uintptr(arg0), uintptr(arg1), arg2)
	return *(*unsafe.Pointer)(unsafe.Pointer(&_r1)), nil
}

// Memchr.
//
// It panics if memchr is unavailable at run time;
// use [TryMemchr] to get an error instead.
//
// Introduced in macOS 10.9.
//
// See: https://developer.apple.com/documentation/kernel/1441105-memchr
func Memchr(arg0 unsafe.Pointer, arg1 int32, arg2 uintptr) unsafe.Pointer {
	result, callErr := TryMemchr(arg0, arg1, arg2)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _memcmpSymbol uintptr
var _memcmpErr error

// TryMemcmp is like [Memcmp] but returns an error
// instead of panicking if memcmp is unavailable at run time.
func TryMemcmp(s1 unsafe.Pointer, s2 unsafe.Pointer, n uintptr) (int32, error) {
	if _memcmpSymbol == 0 {
		return 0, symbolCallError("memcmp", "10.0", _memcmpErr)
	}
	_r1 := appleffi.Call3(_memcmpSymbol, uintptr(s1), uintptr(s2), n)
	return int32(_r1), nil
}

// Memcmp.
//
// It panics if memcmp is unavailable at run time;
// use [TryMemcmp] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1579327-memcmp
func Memcmp(s1 unsafe.Pointer, s2 unsafe.Pointer, n uintptr) int32 {
	result, callErr := TryMemcmp(s1, s2, n)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _memcpySymbol uintptr
var _memcpyErr error

// TryMemcpy is like [Memcpy] but returns an error
// instead of panicking if memcpy is unavailable at run time.
func TryMemcpy(dst unsafe.Pointer, src unsafe.Pointer, n uintptr) (unsafe.Pointer, error) {
	if _memcpySymbol == 0 {
		return nil, symbolCallError("memcpy", "10.0", _memcpyErr)
	}
	_r1 := appleffi.Call3(_memcpySymbol, uintptr(dst), uintptr(src), n)
	return *(*unsafe.Pointer)(unsafe.Pointer(&_r1)), nil
}

// Memcpy.
//
// It panics if memcpy is unavailable at run time;
// use [TryMemcpy] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1579338-memcpy
func Memcpy(dst unsafe.Pointer, src unsafe.Pointer, n uintptr) unsafe.Pointer {
	result, callErr := TryMemcpy(dst, src, n)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _memmoveSymbol uintptr
var _memmoveErr error

// TryMemmove is like [Memmove] but returns an error
// instead of panicking if memmove is unavailable at run time.
func TryMemmove(dst unsafe.Pointer, src unsafe.Pointer, n uintptr) (unsafe.Pointer, error) {
	if _memmoveSymbol == 0 {
		return nil, symbolCallError("memmove", "10.0", _memmoveErr)
	}
	_r1 := appleffi.Call3(_memmoveSymbol, uintptr(dst), uintptr(src), n)
	return *(*unsafe.Pointer)(unsafe.Pointer(&_r1)), nil
}

// Memmove.
//
// It panics if memmove is unavailable at run time;
// use [TryMemmove] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1579336-memmove
func Memmove(dst unsafe.Pointer, src unsafe.Pointer, n uintptr) unsafe.Pointer {
	result, callErr := TryMemmove(dst, src, n)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _memsetSymbol uintptr
var _memsetErr error

// TryMemset is like [Memset] but returns an error
// instead of panicking if memset is unavailable at run time.
func TryMemset(s unsafe.Pointer, c int32, n uintptr) (unsafe.Pointer, error) {
	if _memsetSymbol == 0 {
		return nil, symbolCallError("memset", "10.0", _memsetErr)
	}
	_r1 := appleffi.Call3(_memsetSymbol, uintptr(s), uintptr(c), n)
	return *(*unsafe.Pointer)(unsafe.Pointer(&_r1)), nil
}

// Memset.
//
// It panics if memset is unavailable at run time;
// use [TryMemset] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1579332-memset
func Memset(s unsafe.Pointer, c int32, n uintptr) unsafe.Pointer {
	result, callErr := TryMemset(s, c, n)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _memset_sSymbol uintptr
var _memset_sErr error

// TryMemset_s is like [Memset_s] but returns an error
// instead of panicking if memset_s is unavailable at run time.
func TryMemset_s(s unsafe.Pointer, smax uintptr, c int32, n uintptr) (Errno_t, error) {
	if _memset_sSymbol == 0 {
		return *new(Errno_t), symbolCallError("memset_s", "10.13", _memset_sErr)
	}
	_r1 := appleffi.Call4(_memset_sSymbol, uintptr(s), smax, uintptr(c), n)
	return Errno_t(_r1), nil
}

// Memset_s.
//
// It panics if memset_s is unavailable at run time;
// use [TryMemset_s] to get an error instead.
//
// Introduced in macOS 10.13.
//
// See: https://developer.apple.com/documentation/kernel/2876438-memset_s
func Memset_s(s unsafe.Pointer, smax uintptr, c int32, n uintptr) Errno_t {
	result, callErr := TryMemset_s(s, smax, c, n)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mig_allocateSymbol uintptr
var _mig_allocateErr error

// TryMig_allocate is like [Mig_allocate] but returns an error
// instead of panicking if mig_allocate is unavailable at run time.
func TryMig_allocate(arg0 *Vm_address_t, arg1 Vm_size_t) error {
	if _mig_allocateSymbol == 0 {
		return symbolCallError("mig_allocate", "10.4", _mig_allocateErr)
	}
	appleffi.Call2(_mig_allocateSymbol, uintptr(unsafe.Pointer(arg0)), uintptr(arg1))
	return nil
}

// Mig_allocate.
//
// It panics if mig_allocate is unavailable at run time;
// use [TryMig_allocate] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/kernel/1558649-mig_allocate
func Mig_allocate(arg0 *Vm_address_t, arg1 Vm_size_t) {
	if callErr := TryMig_allocate(arg0, arg1); callErr != nil {
		panic(callErr)
	}
}

var _mig_dealloc_reply_portSymbol uintptr
var _mig_dealloc_reply_portErr error

// TryMig_dealloc_reply_port is like [Mig_dealloc_reply_port] but returns an error
// instead of panicking if mig_dealloc_reply_port is unavailable at run time.
func TryMig_dealloc_reply_port(reply_port uint32) error {
	if _mig_dealloc_reply_portSymbol == 0 {
		return symbolCallError("mig_dealloc_reply_port", "10.0", _mig_dealloc_reply_portErr)
	}
	appleffi.Call1(_mig_dealloc_reply_portSymbol, uintptr(reply_port))
	return nil
}

// Mig_dealloc_reply_port.
//
// It panics if mig_dealloc_reply_port is unavailable at run time;
// use [TryMig_dealloc_reply_port] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1558668-mig_dealloc_reply_port
func Mig_dealloc_reply_port(reply_port uint32) {
	if callErr := TryMig_dealloc_reply_port(reply_port); callErr != nil {
		panic(callErr)
	}
}

var _mig_deallocateSymbol uintptr
var _mig_deallocateErr error

// TryMig_deallocate is like [Mig_deallocate] but returns an error
// instead of panicking if mig_deallocate is unavailable at run time.
func TryMig_deallocate(arg0 Vm_address_t, arg1 Vm_size_t) error {
	if _mig_deallocateSymbol == 0 {
		return symbolCallError("mig_deallocate", "10.4", _mig_deallocateErr)
	}
	appleffi.Call2(_mig_deallocateSymbol, uintptr(arg0), uintptr(arg1))
	return nil
}

// Mig_deallocate.
//
// It panics if mig_deallocate is unavailable at run time;
// use [TryMig_deallocate] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/kernel/1558654-mig_deallocate
func Mig_deallocate(arg0 Vm_address_t, arg1 Vm_size_t) {
	if callErr := TryMig_deallocate(arg0, arg1); callErr != nil {
		panic(callErr)
	}
}

var _mig_get_reply_portSymbol uintptr
var _mig_get_reply_portErr error

// TryMig_get_reply_port is like [Mig_get_reply_port] but returns an error
// instead of panicking if mig_get_reply_port is unavailable at run time.
func TryMig_get_reply_port() (uint32, error) {
	if _mig_get_reply_portSymbol == 0 {
		return 0, symbolCallError("mig_get_reply_port", "10.0", _mig_get_reply_portErr)
	}
	_r1 := appleffi.Call0(_mig_get_reply_portSymbol)
	return uint32(_r1), nil
}

// Mig_get_reply_port.
//
// It panics if mig_get_reply_port is unavailable at run time;
// use [TryMig_get_reply_port] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1558662-mig_get_reply_port
func Mig_get_reply_port() uint32 {
	result, callErr := TryMig_get_reply_port()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mig_put_reply_portSymbol uintptr
var _mig_put_reply_portErr error

// TryMig_put_reply_port is like [Mig_put_reply_port] but returns an error
// instead of panicking if mig_put_reply_port is unavailable at run time.
func TryMig_put_reply_port(reply_port uint32) error {
	if _mig_put_reply_portSymbol == 0 {
		return symbolCallError("mig_put_reply_port", "10.0", _mig_put_reply_portErr)
	}
	appleffi.Call1(_mig_put_reply_portSymbol, uintptr(reply_port))
	return nil
}

// Mig_put_reply_port.
//
// It panics if mig_put_reply_port is unavailable at run time;
// use [TryMig_put_reply_port] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1558665-mig_put_reply_port
func Mig_put_reply_port(reply_port uint32) {
	if callErr := TryMig_put_reply_port(reply_port); callErr != nil {
		panic(callErr)
	}
}

var _mig_strncpy func(dest *byte, src string, len_ int32) int32
var _mig_strncpyErr error

// TryMig_strncpy is like [Mig_strncpy] but returns an error
// instead of panicking if mig_strncpy is unavailable at run time.
func TryMig_strncpy(dest *byte, src string, len_ int32) (int32, error) {
	if _mig_strncpy == nil {
		return 0, symbolCallError("mig_strncpy", "10.0", _mig_strncpyErr)
	}
	return _mig_strncpy(dest, src, len_), nil
}

// Mig_strncpy.
//
// It panics if mig_strncpy is unavailable at run time;
// use [TryMig_strncpy] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1558639-mig_strncpy
func Mig_strncpy(dest *byte, src string, len_ int32) int32 {
	result, callErr := TryMig_strncpy(dest, src, len_)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mig_strncpy_zerofill func(dest *byte, src string, len_ int32) int32
var _mig_strncpy_zerofillErr error

// TryMig_strncpy_zerofill is like [Mig_strncpy_zerofill] but returns an error
// instead of panicking if mig_strncpy_zerofill is unavailable at run time.
func TryMig_strncpy_zerofill(dest *byte, src string, len_ int32) (int32, error) {
	if _mig_strncpy_zerofill == nil {
		return 0, symbolCallError("mig_strncpy_zerofill", "10.12", _mig_strncpy_zerofillErr)
	}
	return _mig_strncpy_zerofill(dest, src, len_), nil
}

// Mig_strncpy_zerofill.
//
// It panics if mig_strncpy_zerofill is unavailable at run time;
// use [TryMig_strncpy_zerofill] to get an error instead.
//
// Introduced in macOS 10.12.
//
// See: https://developer.apple.com/documentation/kernel/1645207-mig_strncpy_zerofill
func Mig_strncpy_zerofill(dest *byte, src string, len_ int32) int32 {
	result, callErr := TryMig_strncpy_zerofill(dest, src, len_)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _modf func(arg0 float64, arg1 *float64) float64
var _modfErr error

// TryModf is like [Modf] but returns an error
// instead of panicking if modf is unavailable at run time.
func TryModf(arg0 float64, arg1 []float64) (float64, error) {
	if _modf == nil {
		return 0.0, symbolCallError("modf", "10.10", _modfErr)
	}
	return _modf(arg0, unsafe.SliceData(arg1)), nil
}

// Modf.
//
// It panics if modf is unavailable at run time;
// use [TryModf] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557173-modf
func Modf(arg0 float64, arg1 []float64) float64 {
	result, callErr := TryModf(arg0, arg1)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _modff func(arg0 float32, arg1 *float32) float32
var _modffErr error

// TryModff is like [Modff] but returns an error
// instead of panicking if modff is unavailable at run time.
func TryModff(arg0 float32, arg1 []float32) (float32, error) {
	if _modff == nil {
		return 0.0, symbolCallError("modff", "10.10", _modffErr)
	}
	return _modff(arg0, unsafe.SliceData(arg1)), nil
}

// Modff.
//
// It panics if modff is unavailable at run time;
// use [TryModff] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557317-modff
func Modff(arg0 float32, arg1 []float32) float32 {
	result, callErr := TryModff(arg0, arg1)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _modfl func(arg0 float64, arg1 *float64) float64
var _modflErr error

// TryModfl is like [Modfl] but returns an error
// instead of panicking if modfl is unavailable at run time.
func TryModfl(arg0 float64, arg1 []float64) (float64, error) {
	if _modfl == nil {
		return 0.0, symbolCallError("modfl", "10.10", _modflErr)
	}
	return _modfl(arg0, unsafe.SliceData(arg1)), nil
}

// Modfl.
//
// It panics if modfl is unavailable at run time;
// use [TryModfl] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557161-modfl
func Modfl(arg0 float64, arg1 []float64) float64 {
	result, callErr := TryModfl(arg0, arg1)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nan func(arg0 string) float64
var _nanErr error

// TryNan is like [Nan] but returns an error
// instead of panicking if nan is unavailable at run time.
func TryNan(arg0 string) (float64, error) {
	if _nan == nil {
		return 0.0, symbolCallError("nan", "10.10", _nanErr)
	}
	return _nan(arg0), nil
}

// Nan.
//
// It panics if nan is unavailable at run time;
// use [TryNan] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557310-nan
func Nan(arg0 string) float64 {
	result, callErr := TryNan(arg0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nanf func(arg0 string) float32
var _nanfErr error

// TryNanf is like [Nanf] but returns an error
// instead of panicking if nanf is unavailable at run time.
func TryNanf(arg0 string) (float32, error) {
	if _nanf == nil {
		return 0.0, symbolCallError("nanf", "10.10", _nanfErr)
	}
	return _nanf(arg0), nil
}

// Nanf.
//
// It panics if nanf is unavailable at run time;
// use [TryNanf] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557309-nanf
func Nanf(arg0 string) float32 {
	result, callErr := TryNanf(arg0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nanl func(arg0 string) float64
var _nanlErr error

// TryNanl is like [Nanl] but returns an error
// instead of panicking if nanl is unavailable at run time.
func TryNanl(arg0 string) (float64, error) {
	if _nanl == nil {
		return 0.0, symbolCallError("nanl", "10.10", _nanlErr)
	}
	return _nanl(arg0), nil
}

// Nanl.
//
// It panics if nanl is unavailable at run time;
// use [TryNanl] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557311-nanl
func Nanl(arg0 string) float64 {
	result, callErr := TryNanl(arg0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nearbyintSymbol uintptr
var _nearbyintErr error

// TryNearbyint is like [Nearbyint] but returns an error
// instead of panicking if nearbyint is unavailable at run time.
func TryNearbyint(arg0 float64) (float64, error) {
	if _nearbyintSymbol == 0 {
		return 0.0, symbolCallError("nearbyint", "10.10", _nearbyintErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float64bits(arg0))
	_, _rf1 := appleffi.CallFloat(_nearbyintSymbol, 1, &_args, 0x1)
	return math.Float64frombits(uint64(_rf1)), nil
}

// Nearbyint.
//
// It panics if nearbyint is unavailable at run time;
// use [TryNearbyint] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557212-nearbyint
func Nearbyint(arg0 float64) float64 {
	result, callErr := TryNearbyint(arg0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nearbyintfSymbol uintptr
var _nearbyintfErr error

// TryNearbyintf is like [Nearbyintf] but returns an error
// instead of panicking if nearbyintf is unavailable at run time.
func TryNearbyintf(arg0 float32) (float32, error) {
	if _nearbyintfSymbol == 0 {
		return 0.0, symbolCallError("nearbyintf", "10.10", _nearbyintfErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float32bits(arg0))
	_, _rf1 := appleffi.CallFloat(_nearbyintfSymbol, 1, &_args, 0x1)
	return math.Float32frombits(uint32(_rf1)), nil
}

// Nearbyintf.
//
// It panics if nearbyintf is unavailable at run time;
// use [TryNearbyintf] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557346-nearbyintf
func Nearbyintf(arg0 float32) float32 {
	result, callErr := TryNearbyintf(arg0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nearbyintlSymbol uintptr
var _nearbyintlErr error

// TryNearbyintl is like [Nearbyintl] but returns an error
// instead of panicking if nearbyintl is unavailable at run time.
func TryNearbyintl(arg0 float64) (float64, error) {
	if _nearbyintlSymbol == 0 {
		return 0.0, symbolCallError("nearbyintl", "10.10", _nearbyintlErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float64bits(arg0))
	_, _rf1 := appleffi.CallFloat(_nearbyintlSymbol, 1, &_args, 0x1)
	return math.Float64frombits(uint64(_rf1)), nil
}

// Nearbyintl.
//
// It panics if nearbyintl is unavailable at run time;
// use [TryNearbyintl] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557159-nearbyintl
func Nearbyintl(arg0 float64) float64 {
	result, callErr := TryNearbyintl(arg0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nextafterSymbol uintptr
var _nextafterErr error

// TryNextafter is like [Nextafter] but returns an error
// instead of panicking if nextafter is unavailable at run time.
func TryNextafter(arg0 float64, arg1 float64) (float64, error) {
	if _nextafterSymbol == 0 {
		return 0.0, symbolCallError("nextafter", "10.10", _nextafterErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float64bits(arg0))
	_args[1] = uintptr(math.Float64bits(arg1))
	_, _rf1 := appleffi.CallFloat(_nextafterSymbol, 2, &_args, 0x3)
	return math.Float64frombits(uint64(_rf1)), nil
}

// Nextafter.
//
// It panics if nextafter is unavailable at run time;
// use [TryNextafter] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557351-nextafter
func Nextafter(arg0 float64, arg1 float64) float64 {
	result, callErr := TryNextafter(arg0, arg1)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nextafterfSymbol uintptr
var _nextafterfErr error

// TryNextafterf is like [Nextafterf] but returns an error
// instead of panicking if nextafterf is unavailable at run time.
func TryNextafterf(arg0 float32, arg1 float32) (float32, error) {
	if _nextafterfSymbol == 0 {
		return 0.0, symbolCallError("nextafterf", "10.10", _nextafterfErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float32bits(arg0))
	_args[1] = uintptr(math.Float32bits(arg1))
	_, _rf1 := appleffi.CallFloat(_nextafterfSymbol, 2, &_args, 0x3)
	return math.Float32frombits(uint32(_rf1)), nil
}

// Nextafterf.
//
// It panics if nextafterf is unavailable at run time;
// use [TryNextafterf] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557315-nextafterf
func Nextafterf(arg0 float32, arg1 float32) float32 {
	result, callErr := TryNextafterf(arg0, arg1)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nextafterlSymbol uintptr
var _nextafterlErr error

// TryNextafterl is like [Nextafterl] but returns an error
// instead of panicking if nextafterl is unavailable at run time.
func TryNextafterl(arg0 float64, arg1 float64) (float64, error) {
	if _nextafterlSymbol == 0 {
		return 0.0, symbolCallError("nextafterl", "10.10", _nextafterlErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float64bits(arg0))
	_args[1] = uintptr(math.Float64bits(arg1))
	_, _rf1 := appleffi.CallFloat(_nextafterlSymbol, 2, &_args, 0x3)
	return math.Float64frombits(uint64(_rf1)), nil
}

// Nextafterl.
//
// It panics if nextafterl is unavailable at run time;
// use [TryNextafterl] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557308-nextafterl
func Nextafterl(arg0 float64, arg1 float64) float64 {
	result, callErr := TryNextafterl(arg0, arg1)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nexttowardSymbol uintptr
var _nexttowardErr error

// TryNexttoward is like [Nexttoward] but returns an error
// instead of panicking if nexttoward is unavailable at run time.
func TryNexttoward(arg0 float64, arg1 float64) (float64, error) {
	if _nexttowardSymbol == 0 {
		return 0.0, symbolCallError("nexttoward", "10.10", _nexttowardErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float64bits(arg0))
	_args[1] = uintptr(math.Float64bits(arg1))
	_, _rf1 := appleffi.CallFloat(_nexttowardSymbol, 2, &_args, 0x3)
	return math.Float64frombits(uint64(_rf1)), nil
}

// Nexttoward.
//
// It panics if nexttoward is unavailable at run time;
// use [TryNexttoward] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557273-nexttoward
func Nexttoward(arg0 float64, arg1 float64) float64 {
	result, callErr := TryNexttoward(arg0, arg1)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nexttowardfSymbol uintptr
var _nexttowardfErr error

// TryNexttowardf is like [Nexttowardf] but returns an error
// instead of panicking if nexttowardf is unavailable at run time.
func TryNexttowardf(arg0 float32, arg1 float64) (float32, error) {
	if _nexttowardfSymbol == 0 {
		return 0.0, symbolCallError("nexttowardf", "10.10", _nexttowardfErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float32bits(arg0))
	_args[1] = uintptr(math.Float64bits(arg1))
	_, _rf1 := appleffi.CallFloat(_nexttowardfSymbol, 2, &_args, 0x3)
	return math.Float32frombits(uint32(_rf1)), nil
}

// Nexttowardf.
//
// It panics if nexttowardf is unavailable at run time;
// use [TryNexttowardf] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557290-nexttowardf
func Nexttowardf(arg0 float32, arg1 float64) float32 {
	result, callErr := TryNexttowardf(arg0, arg1)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nexttowardlSymbol uintptr
var _nexttowardlErr error

// TryNexttowardl is like [Nexttowardl] but returns an error
// instead of panicking if nexttowardl is unavailable at run time.
func TryNexttowardl(arg0 float64, arg1 float64) (float64, error) {
	if _nexttowardlSymbol == 0 {
		return 0.0, symbolCallError("nexttowardl", "10.10", _nexttowardlErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float64bits(arg0))
	_args[1] = uintptr(math.Float64bits(arg1))
	_, _rf1 := appleffi.CallFloat(_nexttowardlSymbol, 2, &_args, 0x3)
	return math.Float64frombits(uint64(_rf1)), nil
}

// Nexttowardl.
//
// It panics if nexttowardl is unavailable at run time;
// use [TryNexttowardl] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557238-nexttowardl
func Nexttowardl(arg0 float64, arg1 float64) float64 {
	result, callErr := TryNexttowardl(arg0, arg1)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nfsclntSymbol uintptr
var _nfsclntErr error

// TryNfsclnt is like [Nfsclnt] but returns an error
// instead of panicking if nfsclnt is unavailable at run time.
func TryNfsclnt(request uint, argstructp unsafe.Pointer) (int32, error) {
	if _nfsclntSymbol == 0 {
		return 0, symbolCallError("nfsclnt", "13.0", _nfsclntErr)
	}
	_r1 := appleffi.Call2(_nfsclntSymbol, uintptr(request), uintptr(argstructp))
	return int32(_r1), nil
}

// Nfsclnt.
//
// It panics if nfsclnt is unavailable at run time;
// use [TryNfsclnt] to get an error instead.
//
// Introduced in macOS 13.0.
//
// See: https://developer.apple.com/documentation/kernel/3964948-nfsclnt
func Nfsclnt(request uint, argstructp unsafe.Pointer) int32 {
	result, callErr := TryNfsclnt(request, argstructp)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _os_log_create func(subsystem string, category string) Os_log_t
var _os_log_createErr error

// TryOs_log_create is like [Os_log_create] but returns an error
// instead of panicking if os_log_create is unavailable at run time.
func TryOs_log_create(subsystem string, category string) (Os_log_t, error) {
	if _os_log_create == nil {
		return *new(Os_log_t), symbolCallError("os_log_create", "10.12", _os_log_createErr)
	}
	return _os_log_create(subsystem, category), nil
}

// Os_log_create creates a custom log object, to be passed to logging functions for sending messages to the logging system.
//
// It panics if os_log_create is unavailable at run time;
// use [TryOs_log_create] to get an error instead.
//
// Introduced in macOS 10.12.
//
// See: https://developer.apple.com/documentation/kernel/1643798-os_log_create
func Os_log_create(subsystem string, category string) Os_log_t {
	result, callErr := TryOs_log_create(subsystem, category)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _os_releaseSymbol uintptr
var _os_releaseErr error

// TryOs_release is like [Os_release] but returns an error
// instead of panicking if os_release is unavailable at run time.
func TryOs_release(object unsafe.Pointer) error {
	if _os_releaseSymbol == 0 {
		return symbolCallError("os_release", "10.12", _os_releaseErr)
	}
	appleffi.Call1(_os_releaseSymbol, uintptr(object))
	return nil
}

// Os_release.
//
// It panics if os_release is unavailable at run time;
// use [TryOs_release] to get an error instead.
//
// Introduced in macOS 10.12.
//
// See: https://developer.apple.com/documentation/kernel/1646596-os_release
func Os_release(object unsafe.Pointer) {
	if callErr := TryOs_release(object); callErr != nil {
		panic(callErr)
	}
}

var _os_retainSymbol uintptr
var _os_retainErr error

// TryOs_retain is like [Os_retain] but returns an error
// instead of panicking if os_retain is unavailable at run time.
func TryOs_retain(object unsafe.Pointer) (unsafe.Pointer, error) {
	if _os_retainSymbol == 0 {
		return nil, symbolCallError("os_retain", "10.12", _os_retainErr)
	}
	_r1 := appleffi.Call1(_os_retainSymbol, uintptr(object))
	return *(*unsafe.Pointer)(unsafe.Pointer(&_r1)), nil
}

// Os_retain.
//
// It panics if os_retain is unavailable at run time;
// use [TryOs_retain] to get an error instead.
//
// Introduced in macOS 10.12.
//
// See: https://developer.apple.com/documentation/kernel/1646602-os_retain
func Os_retain(object unsafe.Pointer) unsafe.Pointer {
	result, callErr := TryOs_retain(object)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _pid_for_taskSymbol uintptr
var _pid_for_taskErr error

// TryPid_for_task is like [Pid_for_task] but returns an error
// instead of panicking if pid_for_task is unavailable at run time.
func TryPid_for_task(t Mach_port_name_t, x *int32) (Kern_return_t, error) {
	if _pid_for_taskSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("pid_for_task", "", _pid_for_taskErr)
	}
	_r1 := appleffi.Call2(_pid_for_taskSymbol, uintptr(t), uintptr(unsafe.Pointer(x)))
	return Kern_return_t(_r1), nil
}

// Pid_for_task.
//
// It panics if pid_for_task is unavailable at run time;
// use [TryPid_for_task] to get an error instead.
func Pid_for_task(t Mach_port_name_t, x *int32) Kern_return_t {
	result, callErr := TryPid_for_task(t, x)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _powSymbol uintptr
var _powErr error

// TryPow is like [Pow] but returns an error
// instead of panicking if pow is unavailable at run time.
func TryPow(arg0 float64, arg1 float64) (float64, error) {
	if _powSymbol == 0 {
		return 0.0, symbolCallError("pow", "10.10", _powErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float64bits(arg0))
	_args[1] = uintptr(math.Float64bits(arg1))
	_, _rf1 := appleffi.CallFloat(_powSymbol, 2, &_args, 0x3)
	return math.Float64frombits(uint64(_rf1)), nil
}

// Pow.
//
// It panics if pow is unavailable at run time;
// use [TryPow] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557302-pow
func Pow(arg0 float64, arg1 float64) float64 {
	result, callErr := TryPow(arg0, arg1)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _powfSymbol uintptr
var _powfErr error

// TryPowf is like [Powf] but returns an error
// instead of panicking if powf is unavailable at run time.
func TryPowf(arg0 float32, arg1 float32) (float32, error) {
	if _powfSymbol == 0 {
		return 0.0, symbolCallError("powf", "10.10", _powfErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float32bits(arg0))
	_args[1] = uintptr(math.Float32bits(arg1))
	_, _rf1 := appleffi.CallFloat(_powfSymbol, 2, &_args, 0x3)
	return math.Float32frombits(uint32(_rf1)), nil
}

// Powf.
//
// It panics if powf is unavailable at run time;
// use [TryPowf] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557297-powf
func Powf(arg0 float32, arg1 float32) float32 {
	result, callErr := TryPowf(arg0, arg1)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _powlSymbol uintptr
var _powlErr error

// TryPowl is like [Powl] but returns an error
// instead of panicking if powl is unavailable at run time.
func TryPowl(arg0 float64, arg1 float64) (float64, error) {
	if _powlSymbol == 0 {
		return 0.0, symbolCallError("powl", "10.10", _powlErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float64bits(arg0))
	_args[1] = uintptr(math.Float64bits(arg1))
	_, _rf1 := appleffi.CallFloat(_powlSymbol, 2, &_args, 0x3)
	return math.Float64frombits(uint64(_rf1)), nil
}

// Powl.
//
// It panics if powl is unavailable at run time;
// use [TryPowl] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557343-powl
func Powl(arg0 float64, arg1 float64) float64 {
	result, callErr := TryPowl(arg0, arg1)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _proc_nameSymbol uintptr
var _proc_nameErr error

// TryProc_name is like [Proc_name] but returns an error
// instead of panicking if proc_name is unavailable at run time.
func TryProc_name(pid int32, buf *byte, size int32) error {
	if _proc_nameSymbol == 0 {
		return symbolCallError("proc_name", "10.4", _proc_nameErr)
	}
	appleffi.Call3(_proc_nameSymbol, uintptr(pid), uintptr(unsafe.Pointer(buf)), uintptr(size))
	return nil
}

// Proc_name.
//
// It panics if proc_name is unavailable at run time;
// use [TryProc_name] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/kernel/1488959-proc_name
func Proc_name(pid int32, buf *byte, size int32) {
	if callErr := TryProc_name(pid, buf, size); callErr != nil {
		panic(callErr)
	}
}

var _processor_assignSymbol uintptr
var _processor_assignErr error

// TryProcessor_assign is like [Processor_assign] but returns an error
// instead of panicking if processor_assign is unavailable at run time.
func TryProcessor_assign(processor Processor_t, new_set Processor_set_t, wait Boolean_t) (Kern_return_t, error) {
	if _processor_assignSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("processor_assign", "10.0", _processor_assignErr)
	}
	_r1 := appleffi.Call3(_processor_assignSymbol, uintptr(processor), uintptr(new_set), uintptr(wait))
	return Kern_return_t(_r1), nil
}

// Processor_assign.
//
// It panics if processor_assign is unavailable at run time;
// use [TryProcessor_assign] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1409351-processor_assign
func Processor_assign(processor Processor_t, new_set Processor_set_t, wait Boolean_t) Kern_return_t {
	result, callErr := TryProcessor_assign(processor, new_set, wait)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _processor_controlSymbol uintptr
var _processor_controlErr error

// TryProcessor_control is like [Processor_control] but returns an error
// instead of panicking if processor_control is unavailable at run time.
func TryProcessor_control(processor Processor_t, processor_cmd Processor_info_t, processor_cmdCnt Mach_msg_type_number_t) (Kern_return_t, error) {
	if _processor_controlSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("processor_control", "10.0", _processor_controlErr)
	}
	_r1 := appleffi.Call3(_processor_controlSymbol, uintptr(processor), uintptr(unsafe.Pointer(processor_cmd)), uintptr(processor_cmdCnt))
	return Kern_return_t(_r1), nil
}

// Processor_control.
//
// It panics if processor_control is unavailable at run time;
// use [TryProcessor_control] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1409386-processor_control
func Processor_control(processor Processor_t, processor_cmd Processor_info_t, processor_cmdCnt Mach_msg_type_number_t) Kern_return_t {
	result, callErr := TryProcessor_control(processor, processor_cmd, processor_cmdCnt)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _processor_exitSymbol uintptr
var _processor_exitErr error

// TryProcessor_exit is like [Processor_exit] but returns an error
// instead of panicking if processor_exit is unavailable at run time.
func TryProcessor_exit(processor Processor_t) (Kern_return_t, error) {
	if _processor_exitSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("processor_exit", "10.0", _processor_exitErr)
	}
	_r1 := appleffi.Call1(_processor_exitSymbol, uintptr(processor))
	return Kern_return_t(_r1), nil
}

// Processor_exit.
//
// It panics if processor_exit is unavailable at run time;
// use [TryProcessor_exit] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1409353-processor_exit
func Processor_exit(processor Processor_t) Kern_return_t {
	result, callErr := TryProcessor_exit(processor)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _processor_get_assignmentSymbol uintptr
var _processor_get_assignmentErr error

// TryProcessor_get_assignment is like [Processor_get_assignment] but returns an error
// instead of panicking if processor_get_assignment is unavailable at run time.
func TryProcessor_get_assignment(processor Processor_t, assigned_set *Processor_set_name_t) (Kern_return_t, error) {
	if _processor_get_assignmentSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("processor_get_assignment", "10.0", _processor_get_assignmentErr)
	}
	_r1 := appleffi.Call2(_processor_get_assignmentSymbol, uintptr(processor), uintptr(unsafe.Pointer(assigned_set)))
	return Kern_return_t(_r1), nil
}

// Processor_get_assignment.
//
// It panics if processor_get_assignment is unavailable at run time;
// use [TryProcessor_get_assignment] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1409365-processor_get_assignment
func Processor_get_assignment(processor Processor_t, assigned_set *Processor_set_name_t) Kern_return_t {
	result, callErr := TryProcessor_get_assignment(processor, assigned_set)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _processor_infoSymbol uintptr
var _processor_infoErr error

// TryProcessor_info is like [Processor_info] but returns an error
// instead of panicking if processor_info is unavailable at run time.
func TryProcessor_info(processor Processor_t, flavor Processor_flavor_t, host *Host_t, processor_info_out Processor_info_t, processor_info_outCnt *Mach_msg_type_number_t) (Kern_return_t, error) {
	if _processor_infoSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("processor_info", "10.0", _processor_infoErr)
	}
	_r1 := appleffi.Call5(_processor_infoSymbol, uintptr(processor), uintptr(flavor), uintptr(unsafe.Pointer(host)), uintptr(unsafe.Pointer(processor_info_out)), uintptr(unsafe.Pointer(processor_info_outCnt)))
	return Kern_return_t(_r1), nil
}

// Processor_info.
//
// It panics if processor_info is unavailable at run time;
// use [TryProcessor_info] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1409385-processor_info
func Processor_info(processor Processor_t, flavor Processor_flavor_t, host *Host_t, processor_info_out Processor_info_t, processor_info_outCnt *Mach_msg_type_number_t) Kern_return_t {
	result, callErr := TryProcessor_info(processor, flavor, host, processor_info_out, processor_info_outCnt)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _processor_set_createSymbol uintptr
var _processor_set_createErr error

// TryProcessor_set_create is like [Processor_set_create] but returns an error
// instead of panicking if processor_set_create is unavailable at run time.
func TryProcessor_set_create(host Host_t, new_set *Processor_set_t, new_name *Processor_set_name_t) (Kern_return_t, error) {
	if _processor_set_createSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("processor_set_create", "10.0", _processor_set_createErr)
	}
	_r1 := appleffi.Call3(_processor_set_createSymbol, uintptr(host), uintptr(unsafe.Pointer(new_set)), uintptr(unsafe.Pointer(new_name)))
	return Kern_return_t(_r1), nil
}

// Processor_set_create.
//
// It panics if processor_set_create is unavailable at run time;
// use [TryProcessor_set_create] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1502809-processor_set_create
func Processor_set_create(host Host_t, new_set *Processor_set_t, new_name *Processor_set_name_t) Kern_return_t {
	result, callErr := TryProcessor_set_create(host, new_set, new_name)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _processor_set_defaultSymbol uintptr
var _processor_set_defaultErr error

// TryProcessor_set_default is like [Processor_set_default] but returns an error
// instead of panicking if processor_set_default is unavailable at run time.
func TryProcessor_set_default(host Host_t, default_set *Processor_set_name_t) (Kern_return_t, error) {
	if _processor_set_defaultSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("processor_set_default", "10.0", _processor_set_defaultErr)
	}
	_r1 := appleffi.Call2(_processor_set_defaultSymbol, uintptr(host), uintptr(unsafe.Pointer(default_set)))
	return Kern_return_t(_r1), nil
}

// Processor_set_default.
//
// It panics if processor_set_default is unavailable at run time;
// use [TryProcessor_set_default] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1502766-processor_set_default
func Processor_set_default(host Host_t, default_set *Processor_set_name_t) Kern_return_t {
	result, callErr := TryProcessor_set_default(host, default_set)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _processor_set_destroySymbol uintptr
var _processor_set_destroyErr error

// TryProcessor_set_destroy is like [Processor_set_destroy] but returns an error
// instead of panicking if processor_set_destroy is unavailable at run time.
func TryProcessor_set_destroy(set Processor_set_t) (Kern_return_t, error) {
	if _processor_set_destroySymbol == 0 {
		return *new(Kern_return_t), symbolCallError("processor_set_destroy", "10.0", _processor_set_destroyErr)
	}
	_r1 := appleffi.Call1(_processor_set_destroySymbol, uintptr(set))
	return Kern_return_t(_r1), nil
}

// Processor_set_destroy.
//
// It panics if processor_set_destroy is unavailable at run time;
// use [TryProcessor_set_destroy] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1503645-processor_set_destroy
func Processor_set_destroy(set Processor_set_t) Kern_return_t {
	result, callErr := TryProcessor_set_destroy(set)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _processor_set_infoSymbol uintptr
var _processor_set_infoErr error

// TryProcessor_set_info is like [Processor_set_info] but returns an error
// instead of panicking if processor_set_info is unavailable at run time.
func TryProcessor_set_info(set_name Processor_set_name_t, flavor int32, host *Host_t, info_out Processor_set_info_t, info_outCnt *Mach_msg_type_number_t) (Kern_return_t, error) {
	if _processor_set_infoSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("processor_set_info", "10.0", _processor_set_infoErr)
	}
	_r1 := appleffi.Call5(_processor_set_infoSymbol, uintptr(set_name), uintptr(flavor), uintptr(unsafe.Pointer(host)), uintptr(unsafe.Pointer(info_out)), uintptr(unsafe.Pointer(info_outCnt)))
	return Kern_return_t(_r1), nil
}

// Processor_set_info.
//
// It panics if processor_set_info is unavailable at run time;
// use [TryProcessor_set_info] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1503679-processor_set_info
func Processor_set_info(set_name Processor_set_name_t, flavor int32, host *Host_t, info_out Processor_set_info_t, info_outCnt *Mach_msg_type_number_t) Kern_return_t {
	result, callErr := TryProcessor_set_info(set_name, flavor, host, info_out, info_outCnt)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _processor_set_max_prioritySymbol uintptr
var _processor_set_max_priorityErr error

// TryProcessor_set_max_priority is like [Processor_set_max_priority] but returns an error
// instead of panicking if processor_set_max_priority is unavailable at run time.
func TryProcessor_set_max_priority(processor_set Processor_set_t, max_priority int32, change_threads Boolean_t) (Kern_return_t, error) {
	if _processor_set_max_prioritySymbol == 0 {
		return *new(Kern_return_t), symbolCallError("processor_set_max_priority", "10.0", _processor_set_max_priorityErr)
	}
	_r1 := appleffi.Call3(_processor_set_max_prioritySymbol, uintptr(processor_set), uintptr(max_priority), uintptr(change_threads))
	return Kern_return_t(_r1), nil
}

// Processor_set_max_priority.
//
// It panics if processor_set_max_priority is unavailable at run time;
// use [TryProcessor_set_max_priority] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1503640-processor_set_max_priority
func Processor_set_max_priority(processor_set Processor_set_t, max_priority int32, change_threads Boolean_t) Kern_return_t {
	result, callErr := TryProcessor_set_max_priority(processor_set, max_priority, change_threads)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _processor_set_policy_controlSymbol uintptr
var _processor_set_policy_controlErr error

// TryProcessor_set_policy_control is like [Processor_set_policy_control] but returns an error
// instead of panicking if processor_set_policy_control is unavailable at run time.
func TryProcessor_set_policy_control(pset Processor_set_t, flavor Processor_set_flavor_t, policy_info Processor_set_info_t, policy_infoCnt Mach_msg_type_number_t, change Boolean_t) (Kern_return_t, error) {
	if _processor_set_policy_controlSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("processor_set_policy_control", "10.0", _processor_set_policy_controlErr)
	}
	_r1 := appleffi.Call5(_processor_set_policy_controlSymbol, uintptr(pset), uintptr(flavor), uintptr(unsafe.Pointer(policy_info)), uintptr(policy_infoCnt), uintptr(change))
	return Kern_return_t(_r1), nil
}

// Processor_set_policy_control.
//
// It panics if processor_set_policy_control is unavailable at run time;
// use [TryProcessor_set_policy_control] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1503688-processor_set_policy_control
func Processor_set_policy_control(pset Processor_set_t, flavor Processor_set_flavor_t, policy_info Processor_set_info_t, policy_infoCnt Mach_msg_type_number_t, change Boolean_t) Kern_return_t {
	result, callErr := TryProcessor_set_policy_control(pset, flavor, policy_info, policy_infoCnt, change)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _processor_set_policy_disableSymbol uintptr
var _processor_set_policy_disableErr error

// TryProcessor_set_policy_disable is like [Processor_set_policy_disable] but returns an error
// instead of panicking if processor_set_policy_disable is unavailable at run time.
func TryProcessor_set_policy_disable(processor_set Processor_set_t, policy int32, change_threads Boolean_t) (Kern_return_t, error) {
	if _processor_set_policy_disableSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("processor_set_policy_disable", "10.0", _processor_set_policy_disableErr)
	}
	_r1 := appleffi.Call3(_processor_set_policy_disableSymbol, uintptr(processor_set), uintptr(policy), uintptr(change_threads))
	return Kern_return_t(_r1), nil
}

// Processor_set_policy_disable.
//
// It panics if processor_set_policy_disable is unavailable at run time;
// use [TryProcessor_set_policy_disable] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1503665-processor_set_policy_disable
func Processor_set_policy_disable(processor_set Processor_set_t, policy int32, change_threads Boolean_t) Kern_return_t {
	result, callErr := TryProcessor_set_policy_disable(processor_set, policy, change_threads)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _processor_set_policy_enableSymbol uintptr
var _processor_set_policy_enableErr error

// TryProcessor_set_policy_enable is like [Processor_set_policy_enable] but returns an error
// instead of panicking if processor_set_policy_enable is unavailable at run time.
func TryProcessor_set_policy_enable(processor_set Processor_set_t, policy int32) (Kern_return_t, error) {
	if _processor_set_policy_enableSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("processor_set_policy_enable", "10.0", _processor_set_policy_enableErr)
	}
	_r1 := appleffi.Call2(_processor_set_policy_enableSymbol, uintptr(processor_set), uintptr(policy))
	return Kern_return_t(_r1), nil
}

// Processor_set_policy_enable.
//
// It panics if processor_set_policy_enable is unavailable at run time;
// use [TryProcessor_set_policy_enable] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1503657-processor_set_policy_enable
func Processor_set_policy_enable(processor_set Processor_set_t, policy int32) Kern_return_t {
	result, callErr := TryProcessor_set_policy_enable(processor_set, policy)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _processor_set_stack_usageSymbol uintptr
var _processor_set_stack_usageErr error

// TryProcessor_set_stack_usage is like [Processor_set_stack_usage] but returns an error
// instead of panicking if processor_set_stack_usage is unavailable at run time.
func TryProcessor_set_stack_usage(pset Processor_set_t, ltotal *uint32, space *Vm_size_t, resident *Vm_size_t, maxusage *Vm_size_t, maxstack *Vm_offset_t) (Kern_return_t, error) {
	if _processor_set_stack_usageSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("processor_set_stack_usage", "10.0", _processor_set_stack_usageErr)
	}
	_r1 := appleffi.Call6(_processor_set_stack_usageSymbol, uintptr(pset), uintptr(unsafe.Pointer(ltotal)), uintptr(unsafe.Pointer(space)), uintptr(unsafe.Pointer(resident)), uintptr(unsafe.Pointer(maxusage)), uintptr(unsafe.Pointer(maxstack)))
	return Kern_return_t(_r1), nil
}

// Processor_set_stack_usage.
//
// It panics if processor_set_stack_usage is unavailable at run time;
// use [TryProcessor_set_stack_usage] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1503624-processor_set_stack_usage
func Processor_set_stack_usage(pset Processor_set_t, ltotal *uint32, space *Vm_size_t, resident *Vm_size_t, maxusage *Vm_size_t, maxstack *Vm_offset_t) Kern_return_t {
	result, callErr := TryProcessor_set_stack_usage(pset, ltotal, space, resident, maxusage, maxstack)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _processor_set_statisticsSymbol uintptr
var _processor_set_statisticsErr error

// TryProcessor_set_statistics is like [Processor_set_statistics] but returns an error
// instead of panicking if processor_set_statistics is unavailable at run time.
func TryProcessor_set_statistics(pset Processor_set_name_t, flavor Processor_set_flavor_t, info_out Processor_set_info_t, info_outCnt *Mach_msg_type_number_t) (Kern_return_t, error) {
	if _processor_set_statisticsSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("processor_set_statistics", "10.0", _processor_set_statisticsErr)
	}
	_r1 := appleffi.Call4(_processor_set_statisticsSymbol, uintptr(pset), uintptr(flavor), uintptr(unsafe.Pointer(info_out)), uintptr(unsafe.Pointer(info_outCnt)))
	return Kern_return_t(_r1), nil
}

// Processor_set_statistics.
//
// It panics if processor_set_statistics is unavailable at run time;
// use [TryProcessor_set_statistics] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1503608-processor_set_statistics
func Processor_set_statistics(pset Processor_set_name_t, flavor Processor_set_flavor_t, info_out Processor_set_info_t, info_outCnt *Mach_msg_type_number_t) Kern_return_t {
	result, callErr := TryProcessor_set_statistics(pset, flavor, info_out, info_outCnt)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _processor_set_tasksSymbol uintptr
var _processor_set_tasksErr error

// TryProcessor_set_tasks is like [Processor_set_tasks] but returns an error
// instead of panicking if processor_set_tasks is unavailable at run time.
func TryProcessor_set_tasks(processor_set Processor_set_t, task_list *Task_array_t, task_listCnt *Mach_msg_type_number_t) (Kern_return_t, error) {
	if _processor_set_tasksSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("processor_set_tasks", "10.0", _processor_set_tasksErr)
	}
	_r1 := appleffi.Call3(_processor_set_tasksSymbol, uintptr(processor_set), uintptr(unsafe.Pointer(task_list)), uintptr(unsafe.Pointer(task_listCnt)))
	return Kern_return_t(_r1), nil
}

// Processor_set_tasks.
//
// It panics if processor_set_tasks is unavailable at run time;
// use [TryProcessor_set_tasks] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1503628-processor_set_tasks
func Processor_set_tasks(processor_set Processor_set_t, task_list *Task_array_t, task_listCnt *Mach_msg_type_number_t) Kern_return_t {
	result, callErr := TryProcessor_set_tasks(processor_set, task_list, task_listCnt)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _processor_set_tasks_with_flavorSymbol uintptr
var _processor_set_tasks_with_flavorErr error

// TryProcessor_set_tasks_with_flavor is like [Processor_set_tasks_with_flavor] but returns an error
// instead of panicking if processor_set_tasks_with_flavor is unavailable at run time.
func TryProcessor_set_tasks_with_flavor(processor_set Processor_set_t, flavor Mach_task_flavor_t, task_list *Task_array_t, task_listCnt *Mach_msg_type_number_t) (Kern_return_t, error) {
	if _processor_set_tasks_with_flavorSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("processor_set_tasks_with_flavor", "11.0", _processor_set_tasks_with_flavorErr)
	}
	_r1 := appleffi.Call4(_processor_set_tasks_with_flavorSymbol, uintptr(processor_set), uintptr(flavor), uintptr(unsafe.Pointer(task_list)), uintptr(unsafe.Pointer(task_listCnt)))
	return Kern_return_t(_r1), nil
}

// Processor_set_tasks_with_flavor.
//
// It panics if processor_set_tasks_with_flavor is unavailable at run time;
// use [TryProcessor_set_tasks_with_flavor] to get an error instead.
//
// Introduced in macOS 11.0.
//
// See: https://developer.apple.com/documentation/kernel/3553717-processor_set_tasks_with_flavor
func Processor_set_tasks_with_flavor(processor_set Processor_set_t, flavor Mach_task_flavor_t, task_list *Task_array_t, task_listCnt *Mach_msg_type_number_t) Kern_return_t {
	result, callErr := TryProcessor_set_tasks_with_flavor(processor_set, flavor, task_list, task_listCnt)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _processor_set_threadsSymbol uintptr
var _processor_set_threadsErr error

// TryProcessor_set_threads is like [Processor_set_threads] but returns an error
// instead of panicking if processor_set_threads is unavailable at run time.
func TryProcessor_set_threads(processor_set Processor_set_t, thread_list *Thread_act_array_t, thread_listCnt *Mach_msg_type_number_t) (Kern_return_t, error) {
	if _processor_set_threadsSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("processor_set_threads", "10.0", _processor_set_threadsErr)
	}
	_r1 := appleffi.Call3(_processor_set_threadsSymbol, uintptr(processor_set), uintptr(unsafe.Pointer(thread_list)), uintptr(unsafe.Pointer(thread_listCnt)))
	return Kern_return_t(_r1), nil
}

// Processor_set_threads.
//
// It panics if processor_set_threads is unavailable at run time;
// use [TryProcessor_set_threads] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1503576-processor_set_threads
func Processor_set_threads(processor_set Processor_set_t, thread_list *Thread_act_array_t, thread_listCnt *Mach_msg_type_number_t) Kern_return_t {
	result, callErr := TryProcessor_set_threads(processor_set, thread_list, thread_listCnt)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _processor_startSymbol uintptr
var _processor_startErr error

// TryProcessor_start is like [Processor_start] but returns an error
// instead of panicking if processor_start is unavailable at run time.
func TryProcessor_start(processor Processor_t) (Kern_return_t, error) {
	if _processor_startSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("processor_start", "10.0", _processor_startErr)
	}
	_r1 := appleffi.Call1(_processor_startSymbol, uintptr(processor))
	return Kern_return_t(_r1), nil
}

// Processor_start.
//
// It panics if processor_start is unavailable at run time;
// use [TryProcessor_start] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1409392-processor_start
func Processor_start(processor Processor_t) Kern_return_t {
	result, callErr := TryProcessor_start(processor)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _randomSymbol uintptr
var _randomErr error

// TryRandom is like [Random] but returns an error
// instead of panicking if random is unavailable at run time.
func TryRandom() (int, error) {
	if _randomSymbol == 0 {
		return 0, symbolCallError("random", "10.0", _randomErr)
	}
	_r1 := appleffi.Call0(_randomSymbol)
	return int(_r1), nil
}

// Random.
//
// It panics if random is unavailable at run time;
// use [TryRandom] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1441069-random
func Random() int {
	result, callErr := TryRandom()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _remainderSymbol uintptr
var _remainderErr error

// TryRemainder is like [Remainder] but returns an error
// instead of panicking if remainder is unavailable at run time.
func TryRemainder(arg0 float64, arg1 float64) (float64, error) {
	if _remainderSymbol == 0 {
		return 0.0, symbolCallError("remainder", "10.10", _remainderErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float64bits(arg0))
	_args[1] = uintptr(math.Float64bits(arg1))
	_, _rf1 := appleffi.CallFloat(_remainderSymbol, 2, &_args, 0x3)
	return math.Float64frombits(uint64(_rf1)), nil
}

// Remainder.
//
// It panics if remainder is unavailable at run time;
// use [TryRemainder] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557314-remainder
func Remainder(arg0 float64, arg1 float64) float64 {
	result, callErr := TryRemainder(arg0, arg1)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _remainderfSymbol uintptr
var _remainderfErr error

// TryRemainderf is like [Remainderf] but returns an error
// instead of panicking if remainderf is unavailable at run time.
func TryRemainderf(arg0 float32, arg1 float32) (float32, error) {
	if _remainderfSymbol == 0 {
		return 0.0, symbolCallError("remainderf", "10.10", _remainderfErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float32bits(arg0))
	_args[1] = uintptr(math.Float32bits(arg1))
	_, _rf1 := appleffi.CallFloat(_remainderfSymbol, 2, &_args, 0x3)
	return math.Float32frombits(uint32(_rf1)), nil
}

// Remainderf.
//
// It panics if remainderf is unavailable at run time;
// use [TryRemainderf] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557334-remainderf
func Remainderf(arg0 float32, arg1 float32) float32 {
	result, callErr := TryRemainderf(arg0, arg1)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _remainderlSymbol uintptr
var _remainderlErr error

// TryRemainderl is like [Remainderl] but returns an error
// instead of panicking if remainderl is unavailable at run time.
func TryRemainderl(arg0 float64, arg1 float64) (float64, error) {
	if _remainderlSymbol == 0 {
		return 0.0, symbolCallError("remainderl", "10.10", _remainderlErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float64bits(arg0))
	_args[1] = uintptr(math.Float64bits(arg1))
	_, _rf1 := appleffi.CallFloat(_remainderlSymbol, 2, &_args, 0x3)
	return math.Float64frombits(uint64(_rf1)), nil
}

// Remainderl.
//
// It panics if remainderl is unavailable at run time;
// use [TryRemainderl] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557193-remainderl
func Remainderl(arg0 float64, arg1 float64) float64 {
	result, callErr := TryRemainderl(arg0, arg1)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _remqueSymbol uintptr
var _remqueErr error

// TryRemque is like [Remque] but returns an error
// instead of panicking if remque is unavailable at run time.
func TryRemque(elt unsafe.Pointer) error {
	if _remqueSymbol == 0 {
		return symbolCallError("remque", "10.0", _remqueErr)
	}
	appleffi.Call1(_remqueSymbol, uintptr(elt))
	return nil
}

// Remque.
//
// It panics if remque is unavailable at run time;
// use [TryRemque] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1567112-remque
func Remque(elt unsafe.Pointer) {
	if callErr := TryRemque(elt); callErr != nil {
		panic(callErr)
	}
}

var _remquoSymbol uintptr
var _remquoErr error

// TryRemquo is like [Remquo] but returns an error
// instead of panicking if remquo is unavailable at run time.
func TryRemquo(arg0 float64, arg1 float64, arg2 *int32) (float64, error) {
	if _remquoSymbol == 0 {
		return 0.0, symbolCallError("remquo", "10.10", _remquoErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	var _pinner runtime.Pinner
	defer _pinner.Unpin()
	if arg2 != nil {
		_pinner.Pin(arg2)
	}
	_args[0] = uintptr(math.Float64bits(arg0))
	_args[1] = uintptr(math.Float64bits(arg1))
	_args[2] = uintptr(unsafe.Pointer(arg2))
	_, _rf1 := appleffi.CallFloat(_remquoSymbol, 3, &_args, 0x3)
	return math.Float64frombits(uint64(_rf1)), nil
}

// Remquo.
//
// It panics if remquo is unavailable at run time;
// use [TryRemquo] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557171-remquo
func Remquo(arg0 float64, arg1 float64, arg2 *int32) float64 {
	result, callErr := TryRemquo(arg0, arg1, arg2)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _remquofSymbol uintptr
var _remquofErr error

// TryRemquof is like [Remquof] but returns an error
// instead of panicking if remquof is unavailable at run time.
func TryRemquof(arg0 float32, arg1 float32, arg2 *int32) (float32, error) {
	if _remquofSymbol == 0 {
		return 0.0, symbolCallError("remquof", "10.10", _remquofErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	var _pinner runtime.Pinner
	defer _pinner.Unpin()
	if arg2 != nil {
		_pinner.Pin(arg2)
	}
	_args[0] = uintptr(math.Float32bits(arg0))
	_args[1] = uintptr(math.Float32bits(arg1))
	_args[2] = uintptr(unsafe.Pointer(arg2))
	_, _rf1 := appleffi.CallFloat(_remquofSymbol, 3, &_args, 0x3)
	return math.Float32frombits(uint32(_rf1)), nil
}

// Remquof.
//
// It panics if remquof is unavailable at run time;
// use [TryRemquof] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557226-remquof
func Remquof(arg0 float32, arg1 float32, arg2 *int32) float32 {
	result, callErr := TryRemquof(arg0, arg1, arg2)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _remquolSymbol uintptr
var _remquolErr error

// TryRemquol is like [Remquol] but returns an error
// instead of panicking if remquol is unavailable at run time.
func TryRemquol(arg0 float64, arg1 float64, arg2 *int32) (float64, error) {
	if _remquolSymbol == 0 {
		return 0.0, symbolCallError("remquol", "10.10", _remquolErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	var _pinner runtime.Pinner
	defer _pinner.Unpin()
	if arg2 != nil {
		_pinner.Pin(arg2)
	}
	_args[0] = uintptr(math.Float64bits(arg0))
	_args[1] = uintptr(math.Float64bits(arg1))
	_args[2] = uintptr(unsafe.Pointer(arg2))
	_, _rf1 := appleffi.CallFloat(_remquolSymbol, 3, &_args, 0x3)
	return math.Float64frombits(uint64(_rf1)), nil
}

// Remquol.
//
// It panics if remquol is unavailable at run time;
// use [TryRemquol] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557307-remquol
func Remquol(arg0 float64, arg1 float64, arg2 *int32) float64 {
	result, callErr := TryRemquol(arg0, arg1, arg2)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _rintSymbol uintptr
var _rintErr error

// TryRint is like [Rint] but returns an error
// instead of panicking if rint is unavailable at run time.
func TryRint(arg0 float64) (float64, error) {
	if _rintSymbol == 0 {
		return 0.0, symbolCallError("rint", "10.10", _rintErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float64bits(arg0))
	_, _rf1 := appleffi.CallFloat(_rintSymbol, 1, &_args, 0x1)
	return math.Float64frombits(uint64(_rf1)), nil
}

// Rint.
//
// It panics if rint is unavailable at run time;
// use [TryRint] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557284-rint
func Rint(arg0 float64) float64 {
	result, callErr := TryRint(arg0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _rintfSymbol uintptr
var _rintfErr error

// TryRintf is like [Rintf] but returns an error
// instead of panicking if rintf is unavailable at run time.
func TryRintf(arg0 float32) (float32, error) {
	if _rintfSymbol == 0 {
		return 0.0, symbolCallError("rintf", "10.10", _rintfErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float32bits(arg0))
	_, _rf1 := appleffi.CallFloat(_rintfSymbol, 1, &_args, 0x1)
	return math.Float32frombits(uint32(_rf1)), nil
}

// Rintf.
//
// It panics if rintf is unavailable at run time;
// use [TryRintf] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557348-rintf
func Rintf(arg0 float32) float32 {
	result, callErr := TryRintf(arg0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _rintlSymbol uintptr
var _rintlErr error

// TryRintl is like [Rintl] but returns an error
// instead of panicking if rintl is unavailable at run time.
func TryRintl(arg0 float64) (float64, error) {
	if _rintlSymbol == 0 {
		return 0.0, symbolCallError("rintl", "10.10", _rintlErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float64bits(arg0))
	_, _rf1 := appleffi.CallFloat(_rintlSymbol, 1, &_args, 0x1)
	return math.Float64frombits(uint64(_rf1)), nil
}

// Rintl.
//
// It panics if rintl is unavailable at run time;
// use [TryRintl] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557349-rintl
func Rintl(arg0 float64) float64 {
	result, callErr := TryRintl(arg0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _roundSymbol uintptr
var _roundErr error

// TryRound is like [Round] but returns an error
// instead of panicking if round is unavailable at run time.
func TryRound(arg0 float64) (float64, error) {
	if _roundSymbol == 0 {
		return 0.0, symbolCallError("round", "10.10", _roundErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float64bits(arg0))
	_, _rf1 := appleffi.CallFloat(_roundSymbol, 1, &_args, 0x1)
	return math.Float64frombits(uint64(_rf1)), nil
}

// Round.
//
// It panics if round is unavailable at run time;
// use [TryRound] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557369-round
func Round(arg0 float64) float64 {
	result, callErr := TryRound(arg0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _roundfSymbol uintptr
var _roundfErr error

// TryRoundf is like [Roundf] but returns an error
// instead of panicking if roundf is unavailable at run time.
func TryRoundf(arg0 float32) (float32, error) {
	if _roundfSymbol == 0 {
		return 0.0, symbolCallError("roundf", "10.10", _roundfErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float32bits(arg0))
	_, _rf1 := appleffi.CallFloat(_roundfSymbol, 1, &_args, 0x1)
	return math.Float32frombits(uint32(_rf1)), nil
}

// Roundf.
//
// It panics if roundf is unavailable at run time;
// use [TryRoundf] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557316-roundf
func Roundf(arg0 float32) float32 {
	result, callErr := TryRoundf(arg0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _roundlSymbol uintptr
var _roundlErr error

// TryRoundl is like [Roundl] but returns an error
// instead of panicking if roundl is unavailable at run time.
func TryRoundl(arg0 float64) (float64, error) {
	if _roundlSymbol == 0 {
		return 0.0, symbolCallError("roundl", "10.10", _roundlErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float64bits(arg0))
	_, _rf1 := appleffi.CallFloat(_roundlSymbol, 1, &_args, 0x1)
	return math.Float64frombits(uint64(_rf1)), nil
}

// Roundl.
//
// It panics if roundl is unavailable at run time;
// use [TryRoundl] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557143-roundl
func Roundl(arg0 float64) float64 {
	result, callErr := TryRoundl(arg0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _scalbSymbol uintptr
var _scalbErr error

// TryScalb is like [Scalb] but returns an error
// instead of panicking if scalb is unavailable at run time.
func TryScalb(arg0 float64, arg1 float64) (float64, error) {
	if _scalbSymbol == 0 {
		return 0.0, symbolCallError("scalb", "10.10", _scalbErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float64bits(arg0))
	_args[1] = uintptr(math.Float64bits(arg1))
	_, _rf1 := appleffi.CallFloat(_scalbSymbol, 2, &_args, 0x3)
	return math.Float64frombits(uint64(_rf1)), nil
}

// Scalb.
//
// It panics if scalb is unavailable at run time;
// use [TryScalb] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557195-scalb
func Scalb(arg0 float64, arg1 float64) float64 {
	result, callErr := TryScalb(arg0, arg1)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _scalblnSymbol uintptr
var _scalblnErr error

// TryScalbln is like [Scalbln] but returns an error
// instead of panicking if scalbln is unavailable at run time.
func TryScalbln(arg0 float64, arg1 int) (float64, error) {
	if _scalblnSymbol == 0 {
		return 0.0, symbolCallError("scalbln", "10.10", _scalblnErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float64bits(arg0))
	_args[1] = uintptr(arg1)
	_, _rf1 := appleffi.CallFloat(_scalblnSymbol, 2, &_args, 0x1)
	return math.Float64frombits(uint64(_rf1)), nil
}

// Scalbln.
//
// It panics if scalbln is unavailable at run time;
// use [TryScalbln] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557236-scalbln
func Scalbln(arg0 float64, arg1 int) float64 {
	result, callErr := TryScalbln(arg0, arg1)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _scalblnfSymbol uintptr
var _scalblnfErr error

// TryScalblnf is like [Scalblnf] but returns an error
// instead of panicking if scalblnf is unavailable at run time.
func TryScalblnf(arg0 float32, arg1 int) (float32, error) {
	if _scalblnfSymbol == 0 {
		return 0.0, symbolCallError("scalblnf", "10.10", _scalblnfErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float32bits(arg0))
	_args[1] = uintptr(arg1)
	_, _rf1 := appleffi.CallFloat(_scalblnfSymbol, 2, &_args, 0x1)
	return math.Float32frombits(uint32(_rf1)), nil
}

// Scalblnf.
//
// It panics if scalblnf is unavailable at run time;
// use [TryScalblnf] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557182-scalblnf
func Scalblnf(arg0 float32, arg1 int) float32 {
	result, callErr := TryScalblnf(arg0, arg1)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _scalblnlSymbol uintptr
var _scalblnlErr error

// TryScalblnl is like [Scalblnl] but returns an error
// instead of panicking if scalblnl is unavailable at run time.
func TryScalblnl(arg0 float64, arg1 int) (float64, error) {
	if _scalblnlSymbol == 0 {
		return 0.0, symbolCallError("scalblnl", "10.10", _scalblnlErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float64bits(arg0))
	_args[1] = uintptr(arg1)
	_, _rf1 := appleffi.CallFloat(_scalblnlSymbol, 2, &_args, 0x1)
	return math.Float64frombits(uint64(_rf1)), nil
}

// Scalblnl.
//
// It panics if scalblnl is unavailable at run time;
// use [TryScalblnl] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557371-scalblnl
func Scalblnl(arg0 float64, arg1 int) float64 {
	result, callErr := TryScalblnl(arg0, arg1)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _scalbnSymbol uintptr
var _scalbnErr error

// TryScalbn is like [Scalbn] but returns an error
// instead of panicking if scalbn is unavailable at run time.
func TryScalbn(arg0 float64, arg1 int32) (float64, error) {
	if _scalbnSymbol == 0 {
		return 0.0, symbolCallError("scalbn", "10.10", _scalbnErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float64bits(arg0))
	_args[1] = uintptr(arg1)
	_, _rf1 := appleffi.CallFloat(_scalbnSymbol, 2, &_args, 0x1)
	return math.Float64frombits(uint64(_rf1)), nil
}

// Scalbn.
//
// It panics if scalbn is unavailable at run time;
// use [TryScalbn] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557301-scalbn
func Scalbn(arg0 float64, arg1 int32) float64 {
	result, callErr := TryScalbn(arg0, arg1)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _scalbnfSymbol uintptr
var _scalbnfErr error

// TryScalbnf is like [Scalbnf] but returns an error
// instead of panicking if scalbnf is unavailable at run time.
func TryScalbnf(arg0 float32, arg1 int32) (float32, error) {
	if _scalbnfSymbol == 0 {
		return 0.0, symbolCallError("scalbnf", "10.10", _scalbnfErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float32bits(arg0))
	_args[1] = uintptr(arg1)
	_, _rf1 := appleffi.CallFloat(_scalbnfSymbol, 2, &_args, 0x1)
	return math.Float32frombits(uint32(_rf1)), nil
}

// Scalbnf.
//
// It panics if scalbnf is unavailable at run time;
// use [TryScalbnf] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557209-scalbnf
func Scalbnf(arg0 float32, arg1 int32) float32 {
	result, callErr := TryScalbnf(arg0, arg1)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _scalbnlSymbol uintptr
var _scalbnlErr error

// TryScalbnl is like [Scalbnl] but returns an error
// instead of panicking if scalbnl is unavailable at run time.
func TryScalbnl(arg0 float64, arg1 int32) (float64, error) {
	if _scalbnlSymbol == 0 {
		return 0.0, symbolCallError("scalbnl", "10.10", _scalbnlErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float64bits(arg0))
	_args[1] = uintptr(arg1)
	_, _rf1 := appleffi.CallFloat(_scalbnlSymbol, 2, &_args, 0x1)
	return math.Float64frombits(uint64(_rf1)), nil
}

// Scalbnl.
//
// It panics if scalbnl is unavailable at run time;
// use [TryScalbnl] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557350-scalbnl
func Scalbnl(arg0 float64, arg1 int32) float64 {
	result, callErr := TryScalbnl(arg0, arg1)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _selectFuncSymbol uintptr
var _selectFuncErr error

// TrySelectFunc is like [SelectFunc] but returns an error
// instead of panicking if select is unavailable at run time.
func TrySelectFunc(arg0 int32, arg1 *Fd_set, arg2 *Fd_set, arg3 *Fd_set, arg4 uintptr) (int32, error) {
	if _selectFuncSymbol == 0 {
		return 0, symbolCallError("select", "11.0", _selectFuncErr)
	}
	_r1 := appleffi.Call5(_selectFuncSymbol, uintptr(arg0), uintptr(unsafe.Pointer(arg1)), uintptr(unsafe.Pointer(arg2)), uintptr(unsafe.Pointer(arg3)), arg4)
	return int32(_r1), nil
}

// SelectFunc.
//
// It panics if select is unavailable at run time;
// use [TrySelectFunc] to get an error instead.
//
// Introduced in macOS 11.0.
//
// See: https://developer.apple.com/documentation/kernel/3589483-select
func SelectFunc(arg0 int32, arg1 *Fd_set, arg2 *Fd_set, arg3 *Fd_set, arg4 uintptr) int32 {
	result, callErr := TrySelectFunc(arg0, arg1, arg2, arg3, arg4)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _semaphore_createSymbol uintptr
var _semaphore_createErr error

// TrySemaphore_create is like [Semaphore_create] but returns an error
// instead of panicking if semaphore_create is unavailable at run time.
func TrySemaphore_create(task Task_t, semaphore *Semaphore_t, policy int32, value int32) (Kern_return_t, error) {
	if _semaphore_createSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("semaphore_create", "10.0", _semaphore_createErr)
	}
	_r1 := appleffi.Call4(_semaphore_createSymbol, uintptr(task), uintptr(unsafe.Pointer(semaphore)), uintptr(policy), uintptr(value))
	return Kern_return_t(_r1), nil
}

// Semaphore_create.
//
// It panics if semaphore_create is unavailable at run time;
// use [TrySemaphore_create] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1538205-semaphore_create
func Semaphore_create(task Task_t, semaphore *Semaphore_t, policy int32, value int32) Kern_return_t {
	result, callErr := TrySemaphore_create(task, semaphore, policy, value)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _semaphore_destroySymbol uintptr
var _semaphore_destroyErr error

// TrySemaphore_destroy is like [Semaphore_destroy] but returns an error
// instead of panicking if semaphore_destroy is unavailable at run time.
func TrySemaphore_destroy(task Task_t, semaphore Semaphore_t) (Kern_return_t, error) {
	if _semaphore_destroySymbol == 0 {
		return *new(Kern_return_t), symbolCallError("semaphore_destroy", "10.0", _semaphore_destroyErr)
	}
	_r1 := appleffi.Call2(_semaphore_destroySymbol, uintptr(task), uintptr(semaphore))
	return Kern_return_t(_r1), nil
}

// Semaphore_destroy.
//
// It panics if semaphore_destroy is unavailable at run time;
// use [TrySemaphore_destroy] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1537823-semaphore_destroy
func Semaphore_destroy(task Task_t, semaphore Semaphore_t) Kern_return_t {
	result, callErr := TrySemaphore_destroy(task, semaphore)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _semaphore_signalSymbol uintptr
var _semaphore_signalErr error

// TrySemaphore_signal is like [Semaphore_signal] but returns an error
// instead of panicking if semaphore_signal is unavailable at run time.
func TrySemaphore_signal(semaphore Semaphore_t) (Kern_return_t, error) {
	if _semaphore_signalSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("semaphore_signal", "10.0", _semaphore_signalErr)
	}
	_r1 := appleffi.Call1(_semaphore_signalSymbol, uintptr(semaphore))
	return Kern_return_t(_r1), nil
}

// Semaphore_signal.
//
// It panics if semaphore_signal is unavailable at run time;
// use [TrySemaphore_signal] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1585827-semaphore_signal
func Semaphore_signal(semaphore Semaphore_t) Kern_return_t {
	result, callErr := TrySemaphore_signal(semaphore)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _semaphore_signal_allSymbol uintptr
var _semaphore_signal_allErr error

// TrySemaphore_signal_all is like [Semaphore_signal_all] but returns an error
// instead of panicking if semaphore_signal_all is unavailable at run time.
func TrySemaphore_signal_all(semaphore Semaphore_t) (Kern_return_t, error) {
	if _semaphore_signal_allSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("semaphore_signal_all", "10.0", _semaphore_signal_allErr)
	}
	_r1 := appleffi.Call1(_semaphore_signal_allSymbol, uintptr(semaphore))
	return Kern_return_t(_r1), nil
}

// Semaphore_signal_all.
//
// It panics if semaphore_signal_all is unavailable at run time;
// use [TrySemaphore_signal_all] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1585830-semaphore_signal_all
func Semaphore_signal_all(semaphore Semaphore_t) Kern_return_t {
	result, callErr := TrySemaphore_signal_all(semaphore)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _semaphore_waitSymbol uintptr
var _semaphore_waitErr error

// TrySemaphore_wait is like [Semaphore_wait] but returns an error
// instead of panicking if semaphore_wait is unavailable at run time.
func TrySemaphore_wait(semaphore Semaphore_t) (Kern_return_t, error) {
	if _semaphore_waitSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("semaphore_wait", "10.0", _semaphore_waitErr)
	}
	_r1 := appleffi.Call1(_semaphore_waitSymbol, uintptr(semaphore))
	return Kern_return_t(_r1), nil
}

// Semaphore_wait.
//
// It panics if semaphore_wait is unavailable at run time;
// use [TrySemaphore_wait] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1585828-semaphore_wait
func Semaphore_wait(semaphore Semaphore_t) Kern_return_t {
	result, callErr := TrySemaphore_wait(semaphore)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _signal func(arg0 int32, arg1 func(int32)) uintptr
var _signalErr error

// TrySignal is like [Signal] but returns an error
// instead of panicking if signal is unavailable at run time.
func TrySignal(arg0 int32, arg1 func(int32)) (uintptr, error) {
	if _signal == nil {
		return 0, symbolCallError("signal", "10.0", _signalErr)
	}
	return _signal(arg0, arg1), nil
}

// Signal.
//
// It panics if signal is unavailable at run time;
// use [TrySignal] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1591562-signal
func Signal(arg0 int32, arg1 func(int32)) uintptr {
	result, callErr := TrySignal(arg0, arg1)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sinSymbol uintptr
var _sinErr error

// TrySin is like [Sin] but returns an error
// instead of panicking if sin is unavailable at run time.
func TrySin(arg0 float64) (float64, error) {
	if _sinSymbol == 0 {
		return 0.0, symbolCallError("sin", "10.10", _sinErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float64bits(arg0))
	_, _rf1 := appleffi.CallFloat(_sinSymbol, 1, &_args, 0x1)
	return math.Float64frombits(uint64(_rf1)), nil
}

// Sin.
//
// It panics if sin is unavailable at run time;
// use [TrySin] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557267-sin
func Sin(arg0 float64) float64 {
	result, callErr := TrySin(arg0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sinfSymbol uintptr
var _sinfErr error

// TrySinf is like [Sinf] but returns an error
// instead of panicking if sinf is unavailable at run time.
func TrySinf(arg0 float32) (float32, error) {
	if _sinfSymbol == 0 {
		return 0.0, symbolCallError("sinf", "10.10", _sinfErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float32bits(arg0))
	_, _rf1 := appleffi.CallFloat(_sinfSymbol, 1, &_args, 0x1)
	return math.Float32frombits(uint32(_rf1)), nil
}

// Sinf.
//
// It panics if sinf is unavailable at run time;
// use [TrySinf] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1532196-sinf
func Sinf(arg0 float32) float32 {
	result, callErr := TrySinf(arg0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sinhSymbol uintptr
var _sinhErr error

// TrySinh is like [Sinh] but returns an error
// instead of panicking if sinh is unavailable at run time.
func TrySinh(arg0 float64) (float64, error) {
	if _sinhSymbol == 0 {
		return 0.0, symbolCallError("sinh", "10.10", _sinhErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float64bits(arg0))
	_, _rf1 := appleffi.CallFloat(_sinhSymbol, 1, &_args, 0x1)
	return math.Float64frombits(uint64(_rf1)), nil
}

// Sinh.
//
// It panics if sinh is unavailable at run time;
// use [TrySinh] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557279-sinh
func Sinh(arg0 float64) float64 {
	result, callErr := TrySinh(arg0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sinhfSymbol uintptr
var _sinhfErr error

// TrySinhf is like [Sinhf] but returns an error
// instead of panicking if sinhf is unavailable at run time.
func TrySinhf(arg0 float32) (float32, error) {
	if _sinhfSymbol == 0 {
		return 0.0, symbolCallError("sinhf", "10.10", _sinhfErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float32bits(arg0))
	_, _rf1 := appleffi.CallFloat(_sinhfSymbol, 1, &_args, 0x1)
	return math.Float32frombits(uint32(_rf1)), nil
}

// Sinhf.
//
// It panics if sinhf is unavailable at run time;
// use [TrySinhf] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557250-sinhf
func Sinhf(arg0 float32) float32 {
	result, callErr := TrySinhf(arg0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sinhlSymbol uintptr
var _sinhlErr error

// TrySinhl is like [Sinhl] but returns an error
// instead of panicking if sinhl is unavailable at run time.
func TrySinhl(arg0 float64) (float64, error) {
	if _sinhlSymbol == 0 {
		return 0.0, symbolCallError("sinhl", "10.10", _sinhlErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float64bits(arg0))
	_, _rf1 := appleffi.CallFloat(_sinhlSymbol, 1, &_args, 0x1)
	return math.Float64frombits(uint64(_rf1)), nil
}

// Sinhl.
//
// It panics if sinhl is unavailable at run time;
// use [TrySinhl] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557240-sinhl
func Sinhl(arg0 float64) float64 {
	result, callErr := TrySinhl(arg0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sinlSymbol uintptr
var _sinlErr error

// TrySinl is like [Sinl] but returns an error
// instead of panicking if sinl is unavailable at run time.
func TrySinl(arg0 float64) (float64, error) {
	if _sinlSymbol == 0 {
		return 0.0, symbolCallError("sinl", "10.10", _sinlErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float64bits(arg0))
	_, _rf1 := appleffi.CallFloat(_sinlSymbol, 1, &_args, 0x1)
	return math.Float64frombits(uint64(_rf1)), nil
}

// Sinl.
//
// It panics if sinl is unavailable at run time;
// use [TrySinl] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557325-sinl
func Sinl(arg0 float64) float64 {
	result, callErr := TrySinl(arg0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sqrtSymbol uintptr
var _sqrtErr error

// TrySqrt is like [Sqrt] but returns an error
// instead of panicking if sqrt is unavailable at run time.
func TrySqrt(arg0 float64) (float64, error) {
	if _sqrtSymbol == 0 {
		return 0.0, symbolCallError("sqrt", "10.10", _sqrtErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float64bits(arg0))
	_, _rf1 := appleffi.CallFloat(_sqrtSymbol, 1, &_args, 0x1)
	return math.Float64frombits(uint64(_rf1)), nil
}

// Sqrt.
//
// It panics if sqrt is unavailable at run time;
// use [TrySqrt] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557357-sqrt
func Sqrt(arg0 float64) float64 {
	result, callErr := TrySqrt(arg0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sqrtfSymbol uintptr
var _sqrtfErr error

// TrySqrtf is like [Sqrtf] but returns an error
// instead of panicking if sqrtf is unavailable at run time.
func TrySqrtf(arg0 float32) (float32, error) {
	if _sqrtfSymbol == 0 {
		return 0.0, symbolCallError("sqrtf", "10.9", _sqrtfErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float32bits(arg0))
	_, _rf1 := appleffi.CallFloat(_sqrtfSymbol, 1, &_args, 0x1)
	return math.Float32frombits(uint32(_rf1)), nil
}

// Sqrtf.
//
// It panics if sqrtf is unavailable at run time;
// use [TrySqrtf] to get an error instead.
//
// Introduced in macOS 10.9.
//
// See: https://developer.apple.com/documentation/kernel/1532170-sqrtf
func Sqrtf(arg0 float32) float32 {
	result, callErr := TrySqrtf(arg0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sqrtlSymbol uintptr
var _sqrtlErr error

// TrySqrtl is like [Sqrtl] but returns an error
// instead of panicking if sqrtl is unavailable at run time.
func TrySqrtl(arg0 float64) (float64, error) {
	if _sqrtlSymbol == 0 {
		return 0.0, symbolCallError("sqrtl", "10.10", _sqrtlErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float64bits(arg0))
	_, _rf1 := appleffi.CallFloat(_sqrtlSymbol, 1, &_args, 0x1)
	return math.Float64frombits(uint64(_rf1)), nil
}

// Sqrtl.
//
// It panics if sqrtl is unavailable at run time;
// use [TrySqrtl] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557199-sqrtl
func Sqrtl(arg0 float64) float64 {
	result, callErr := TrySqrtl(arg0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _strcasecmp func(s1 string, s2 string) int32
var _strcasecmpErr error

// TryStrcasecmp is like [Strcasecmp] but returns an error
// instead of panicking if strcasecmp is unavailable at run time.
func TryStrcasecmp(s1 string, s2 string) (int32, error) {
	if _strcasecmp == nil {
		return 0, symbolCallError("strcasecmp", "10.4", _strcasecmpErr)
	}
	return _strcasecmp(s1, s2), nil
}

// Strcasecmp.
//
// It panics if strcasecmp is unavailable at run time;
// use [TryStrcasecmp] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/kernel/1579333-strcasecmp
func Strcasecmp(s1 string, s2 string) int32 {
	result, callErr := TryStrcasecmp(s1, s2)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _strcat func(dst *byte, src string) *byte
var _strcatErr error

// TryStrcat is like [Strcat] but returns an error
// instead of panicking if strcat is unavailable at run time.
func TryStrcat(dst *byte, src string) (*byte, error) {
	if _strcat == nil {
		return nil, symbolCallError("strcat", "10.0", _strcatErr)
	}
	return _strcat(dst, src), nil
}

// Strcat.
//
// It panics if strcat is unavailable at run time;
// use [TryStrcat] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/kernel/1579328-strcat
func Strcat(dst *byte, src string) *byte {
	result, callErr := TryStrcat(dst, src)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _strchr func(s string, c int32) *byte
var _strchrErr error

// TryStrchr is like [Strchr] but returns an error
// instead of panicking if strchr is unavailable at run time.
func TryStrchr(s string, c int32) (*byte, error) {
	if _strchr == nil {
		return nil, symbolCallError("strchr", "10.0", _strchrErr)
	}
	return _strchr(s, c), nil
}

// Strchr.
//
// It panics if strchr is unavailable at run time;
// use [TryStrchr] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1579345-strchr
func Strchr(s string, c int32) *byte {
	result, callErr := TryStrchr(s, c)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _strcmp func(s1 string, s2 string) int32
var _strcmpErr error

// TryStrcmp is like [Strcmp] but returns an error
// instead of panicking if strcmp is unavailable at run time.
func TryStrcmp(s1 string, s2 string) (int32, error) {
	if _strcmp == nil {
		return 0, symbolCallError("strcmp", "10.0", _strcmpErr)
	}
	return _strcmp(s1, s2), nil
}

// Strcmp.
//
// It panics if strcmp is unavailable at run time;
// use [TryStrcmp] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1579329-strcmp
func Strcmp(s1 string, s2 string) int32 {
	result, callErr := TryStrcmp(s1, s2)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _strcpy func(arg0 *byte, arg1 string) *byte
var _strcpyErr error

// TryStrcpy is like [Strcpy] but returns an error
// instead of panicking if strcpy is unavailable at run time.
func TryStrcpy(arg0 *byte, arg1 string) (*byte, error) {
	if _strcpy == nil {
		return nil, symbolCallError("strcpy", "10.0", _strcpyErr)
	}
	return _strcpy(arg0, arg1), nil
}

// Strcpy.
//
// It panics if strcpy is unavailable at run time;
// use [TryStrcpy] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/kernel/1579337-strcpy
func Strcpy(arg0 *byte, arg1 string) *byte {
	result, callErr := TryStrcpy(arg0, arg1)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _strlcat func(dst *byte, src string, n uintptr) uint
var _strlcatErr error

// TryStrlcat is like [Strlcat] but returns an error
// instead of panicking if strlcat is unavailable at run time.
func TryStrlcat(dst *byte, src string, n uintptr) (uint, error) {
	if _strlcat == nil {
		return 0, symbolCallError("strlcat", "10.5", _strlcatErr)
	}
	return _strlcat(dst, src, n), nil
}

// Strlcat.
//
// It panics if strlcat is unavailable at run time;
// use [TryStrlcat] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/kernel/1579344-strlcat
func Strlcat(dst *byte, src string, n uintptr) uint {
	result, callErr := TryStrlcat(dst, src, n)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _strlcpy func(dst *byte, src string, n uintptr) uint
var _strlcpyErr error

// TryStrlcpy is like [Strlcpy] but returns an error
// instead of panicking if strlcpy is unavailable at run time.
func TryStrlcpy(dst *byte, src string, n uintptr) (uint, error) {
	if _strlcpy == nil {
		return 0, symbolCallError("strlcpy", "10.5", _strlcpyErr)
	}
	return _strlcpy(dst, src, n), nil
}

// Strlcpy.
//
// It panics if strlcpy is unavailable at run time;
// use [TryStrlcpy] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/kernel/1579349-strlcpy
func Strlcpy(dst *byte, src string, n uintptr) uint {
	result, callErr := TryStrlcpy(dst, src, n)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _strlen func(s string) uint
var _strlenErr error

// TryStrlen is like [Strlen] but returns an error
// instead of panicking if strlen is unavailable at run time.
func TryStrlen(s string) (uint, error) {
	if _strlen == nil {
		return 0, symbolCallError("strlen", "10.0", _strlenErr)
	}
	return _strlen(s), nil
}

// Strlen.
//
// It panics if strlen is unavailable at run time;
// use [TryStrlen] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1579342-strlen
func Strlen(s string) uint {
	result, callErr := TryStrlen(s)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _strncasecmp func(s1 string, s2 string, n uintptr) int32
var _strncasecmpErr error

// TryStrncasecmp is like [Strncasecmp] but returns an error
// instead of panicking if strncasecmp is unavailable at run time.
func TryStrncasecmp(s1 string, s2 string, n uintptr) (int32, error) {
	if _strncasecmp == nil {
		return 0, symbolCallError("strncasecmp", "10.4", _strncasecmpErr)
	}
	return _strncasecmp(s1, s2, n), nil
}

// Strncasecmp.
//
// It panics if strncasecmp is unavailable at run time;
// use [TryStrncasecmp] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/kernel/1579347-strncasecmp
func Strncasecmp(s1 string, s2 string, n uintptr) int32 {
	result, callErr := TryStrncasecmp(s1, s2, n)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _strncat func(dst *byte, src string, n uintptr) *byte
var _strncatErr error

// TryStrncat is like [Strncat] but returns an error
// instead of panicking if strncat is unavailable at run time.
func TryStrncat(dst *byte, src string, n uintptr) (*byte, error) {
	if _strncat == nil {
		return nil, symbolCallError("strncat", "10.0", _strncatErr)
	}
	return _strncat(dst, src, n), nil
}

// Strncat.
//
// It panics if strncat is unavailable at run time;
// use [TryStrncat] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 11.0.
//
// See: https://developer.apple.com/documentation/kernel/1579343-strncat
func Strncat(dst *byte, src string, n uintptr) *byte {
	result, callErr := TryStrncat(dst, src, n)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _strncmp func(s1 string, s2 string, n uintptr) int32
var _strncmpErr error

// TryStrncmp is like [Strncmp] but returns an error
// instead of panicking if strncmp is unavailable at run time.
func TryStrncmp(s1 string, s2 string, n uintptr) (int32, error) {
	if _strncmp == nil {
		return 0, symbolCallError("strncmp", "10.0", _strncmpErr)
	}
	return _strncmp(s1, s2, n), nil
}

// Strncmp.
//
// It panics if strncmp is unavailable at run time;
// use [TryStrncmp] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1579335-strncmp
func Strncmp(s1 string, s2 string, n uintptr) int32 {
	result, callErr := TryStrncmp(s1, s2, n)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _strncpy func(dst *byte, src string, n uintptr) *byte
var _strncpyErr error

// TryStrncpy is like [Strncpy] but returns an error
// instead of panicking if strncpy is unavailable at run time.
func TryStrncpy(dst *byte, src string, n uintptr) (*byte, error) {
	if _strncpy == nil {
		return nil, symbolCallError("strncpy", "10.0", _strncpyErr)
	}
	return _strncpy(dst, src, n), nil
}

// Strncpy.
//
// It panics if strncpy is unavailable at run time;
// use [TryStrncpy] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 11.0.
//
// See: https://developer.apple.com/documentation/kernel/1579331-strncpy
func Strncpy(dst *byte, src string, n uintptr) *byte {
	result, callErr := TryStrncpy(dst, src, n)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _strnlen func(s string, n uintptr) uintptr
var _strnlenErr error

// TryStrnlen is like [Strnlen] but returns an error
// instead of panicking if strnlen is unavailable at run time.
func TryStrnlen(s string, n uintptr) (uintptr, error) {
	if _strnlen == nil {
		return 0, symbolCallError("strnlen", "10.5", _strnlenErr)
	}
	return _strnlen(s, n), nil
}

// Strnlen.
//
// It panics if strnlen is unavailable at run time;
// use [TryStrnlen] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/kernel/1579340-strnlen
func Strnlen(s string, n uintptr) uintptr {
	result, callErr := TryStrnlen(s, n)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _strnstr func(s string, find string, slen uintptr) *byte
var _strnstrErr error

// TryStrnstr is like [Strnstr] but returns an error
// instead of panicking if strnstr is unavailable at run time.
func TryStrnstr(s string, find string, slen uintptr) (*byte, error) {
	if _strnstr == nil {
		return nil, symbolCallError("strnstr", "10.9", _strnstrErr)
	}
	return _strnstr(s, find, slen), nil
}

// Strnstr.
//
// It panics if strnstr is unavailable at run time;
// use [TryStrnstr] to get an error instead.
//
// Introduced in macOS 10.9.
//
// See: https://developer.apple.com/documentation/kernel/1579346-strnstr
func Strnstr(s string, find string, slen uintptr) *byte {
	result, callErr := TryStrnstr(s, find, slen)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _strsep func(arg0 **byte, arg1 string) *byte
var _strsepErr error

// TryStrsep is like [Strsep] but returns an error
// instead of panicking if strsep is unavailable at run time.
func TryStrsep(arg0 **byte, arg1 string) (*byte, error) {
	if _strsep == nil {
		return nil, symbolCallError("strsep", "10.5", _strsepErr)
	}
	return _strsep(arg0, arg1), nil
}

// Strsep.
//
// It panics if strsep is unavailable at run time;
// use [TryStrsep] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/kernel/1441093-strsep
func Strsep(arg0 **byte, arg1 string) *byte {
	result, callErr := TryStrsep(arg0, arg1)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _strtol func(arg0 string, arg1 **byte, arg2 int32) int
var _strtolErr error

// TryStrtol is like [Strtol] but returns an error
// instead of panicking if strtol is unavailable at run time.
func TryStrtol(arg0 string, arg1 **byte, arg2 int32) (int, error) {
	if _strtol == nil {
		return 0, symbolCallError("strtol", "10.0", _strtolErr)
	}
	return _strtol(arg0, arg1, arg2), nil
}

// Strtol.
//
// It panics if strtol is unavailable at run time;
// use [TryStrtol] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1441045-strtol
func Strtol(arg0 string, arg1 **byte, arg2 int32) int {
	result, callErr := TryStrtol(arg0, arg1, arg2)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _strtoq func(arg0 string, arg1 **byte, arg2 int32) int64
var _strtoqErr error

// TryStrtoq is like [Strtoq] but returns an error
// instead of panicking if strtoq is unavailable at run time.
func TryStrtoq(arg0 string, arg1 **byte, arg2 int32) (int64, error) {
	if _strtoq == nil {
		return 0, symbolCallError("strtoq", "10.1", _strtoqErr)
	}
	return _strtoq(arg0, arg1, arg2), nil
}

// Strtoq.
//
// It panics if strtoq is unavailable at run time;
// use [TryStrtoq] to get an error instead.
//
// Introduced in macOS 10.1.
//
// See: https://developer.apple.com/documentation/kernel/1441090-strtoq
func Strtoq(arg0 string, arg1 **byte, arg2 int32) int64 {
	result, callErr := TryStrtoq(arg0, arg1, arg2)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _strtoul func(arg0 string, arg1 **byte, arg2 int32) uint
var _strtoulErr error

// TryStrtoul is like [Strtoul] but returns an error
// instead of panicking if strtoul is unavailable at run time.
func TryStrtoul(arg0 string, arg1 **byte, arg2 int32) (uint, error) {
	if _strtoul == nil {
		return 0, symbolCallError("strtoul", "10.0", _strtoulErr)
	}
	return _strtoul(arg0, arg1, arg2), nil
}

// Strtoul.
//
// It panics if strtoul is unavailable at run time;
// use [TryStrtoul] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1441100-strtoul
func Strtoul(arg0 string, arg1 **byte, arg2 int32) uint {
	result, callErr := TryStrtoul(arg0, arg1, arg2)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _strtouq func(arg0 string, arg1 **byte, arg2 int32) uint64
var _strtouqErr error

// TryStrtouq is like [Strtouq] but returns an error
// instead of panicking if strtouq is unavailable at run time.
func TryStrtouq(arg0 string, arg1 **byte, arg2 int32) (uint64, error) {
	if _strtouq == nil {
		return 0, symbolCallError("strtouq", "10.1", _strtouqErr)
	}
	return _strtouq(arg0, arg1, arg2), nil
}

// Strtouq.
//
// It panics if strtouq is unavailable at run time;
// use [TryStrtouq] to get an error instead.
//
// Introduced in macOS 10.1.
//
// See: https://developer.apple.com/documentation/kernel/1441084-strtouq
func Strtouq(arg0 string, arg1 **byte, arg2 int32) uint64 {
	result, callErr := TryStrtouq(arg0, arg1, arg2)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _swtchSymbol uintptr
var _swtchErr error

// TrySwtch is like [Swtch] but returns an error
// instead of panicking if swtch is unavailable at run time.
func TrySwtch() (Boolean_t, error) {
	if _swtchSymbol == 0 {
		return *new(Boolean_t), symbolCallError("swtch", "", _swtchErr)
	}
	_r1 := appleffi.Call0(_swtchSymbol)
	return Boolean_t(_r1), nil
}

// Swtch.
//
// It panics if swtch is unavailable at run time;
// use [TrySwtch] to get an error instead.
func Swtch() Boolean_t {
	result, callErr := TrySwtch()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _swtch_priSymbol uintptr
var _swtch_priErr error

// TrySwtch_pri is like [Swtch_pri] but returns an error
// instead of panicking if swtch_pri is unavailable at run time.
func TrySwtch_pri(pri int32) (Boolean_t, error) {
	if _swtch_priSymbol == 0 {
		return *new(Boolean_t), symbolCallError("swtch_pri", "", _swtch_priErr)
	}
	_r1 := appleffi.Call1(_swtch_priSymbol, uintptr(pri))
	return Boolean_t(_r1), nil
}

// Swtch_pri.
//
// It panics if swtch_pri is unavailable at run time;
// use [TrySwtch_pri] to get an error instead.
func Swtch_pri(pri int32) Boolean_t {
	result, callErr := TrySwtch_pri(pri)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sysctlbyname func(arg0 string, arg1 unsafe.Pointer, arg2 *uintptr, arg3 unsafe.Pointer, arg4 uintptr) int32
var _sysctlbynameErr error

// TrySysctlbyname is like [Sysctlbyname] but returns an error
// instead of panicking if sysctlbyname is unavailable at run time.
func TrySysctlbyname(arg0 string, arg1 unsafe.Pointer, arg2 *uintptr, arg3 unsafe.Pointer, arg4 uintptr) (int32, error) {
	if _sysctlbyname == nil {
		return 0, symbolCallError("sysctlbyname", "10.0", _sysctlbynameErr)
	}
	return _sysctlbyname(arg0, arg1, arg2, arg3, arg4), nil
}

// Sysctlbyname gets or sets information about the system and environment.
//
// It panics if sysctlbyname is unavailable at run time;
// use [TrySysctlbyname] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1387446-sysctlbyname
func Sysctlbyname(arg0 string, arg1 unsafe.Pointer, arg2 *uintptr, arg3 unsafe.Pointer, arg4 uintptr) int32 {
	result, callErr := TrySysctlbyname(arg0, arg1, arg2, arg3, arg4)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _tanSymbol uintptr
var _tanErr error

// TryTan is like [Tan] but returns an error
// instead of panicking if tan is unavailable at run time.
func TryTan(arg0 float64) (float64, error) {
	if _tanSymbol == 0 {
		return 0.0, symbolCallError("tan", "10.10", _tanErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float64bits(arg0))
	_, _rf1 := appleffi.CallFloat(_tanSymbol, 1, &_args, 0x1)
	return math.Float64frombits(uint64(_rf1)), nil
}

// Tan.
//
// It panics if tan is unavailable at run time;
// use [TryTan] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557150-tan
func Tan(arg0 float64) float64 {
	result, callErr := TryTan(arg0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _tanfSymbol uintptr
var _tanfErr error

// TryTanf is like [Tanf] but returns an error
// instead of panicking if tanf is unavailable at run time.
func TryTanf(arg0 float32) (float32, error) {
	if _tanfSymbol == 0 {
		return 0.0, symbolCallError("tanf", "10.10", _tanfErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float32bits(arg0))
	_, _rf1 := appleffi.CallFloat(_tanfSymbol, 1, &_args, 0x1)
	return math.Float32frombits(uint32(_rf1)), nil
}

// Tanf.
//
// It panics if tanf is unavailable at run time;
// use [TryTanf] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557258-tanf
func Tanf(arg0 float32) float32 {
	result, callErr := TryTanf(arg0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _tanhSymbol uintptr
var _tanhErr error

// TryTanh is like [Tanh] but returns an error
// instead of panicking if tanh is unavailable at run time.
func TryTanh(arg0 float64) (float64, error) {
	if _tanhSymbol == 0 {
		return 0.0, symbolCallError("tanh", "10.10", _tanhErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float64bits(arg0))
	_, _rf1 := appleffi.CallFloat(_tanhSymbol, 1, &_args, 0x1)
	return math.Float64frombits(uint64(_rf1)), nil
}

// Tanh.
//
// It panics if tanh is unavailable at run time;
// use [TryTanh] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557370-tanh
func Tanh(arg0 float64) float64 {
	result, callErr := TryTanh(arg0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _tanhfSymbol uintptr
var _tanhfErr error

// TryTanhf is like [Tanhf] but returns an error
// instead of panicking if tanhf is unavailable at run time.
func TryTanhf(arg0 float32) (float32, error) {
	if _tanhfSymbol == 0 {
		return 0.0, symbolCallError("tanhf", "10.10", _tanhfErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float32bits(arg0))
	_, _rf1 := appleffi.CallFloat(_tanhfSymbol, 1, &_args, 0x1)
	return math.Float32frombits(uint32(_rf1)), nil
}

// Tanhf.
//
// It panics if tanhf is unavailable at run time;
// use [TryTanhf] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557286-tanhf
func Tanhf(arg0 float32) float32 {
	result, callErr := TryTanhf(arg0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _tanhlSymbol uintptr
var _tanhlErr error

// TryTanhl is like [Tanhl] but returns an error
// instead of panicking if tanhl is unavailable at run time.
func TryTanhl(arg0 float64) (float64, error) {
	if _tanhlSymbol == 0 {
		return 0.0, symbolCallError("tanhl", "10.10", _tanhlErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float64bits(arg0))
	_, _rf1 := appleffi.CallFloat(_tanhlSymbol, 1, &_args, 0x1)
	return math.Float64frombits(uint64(_rf1)), nil
}

// Tanhl.
//
// It panics if tanhl is unavailable at run time;
// use [TryTanhl] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557188-tanhl
func Tanhl(arg0 float64) float64 {
	result, callErr := TryTanhl(arg0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _tanlSymbol uintptr
var _tanlErr error

// TryTanl is like [Tanl] but returns an error
// instead of panicking if tanl is unavailable at run time.
func TryTanl(arg0 float64) (float64, error) {
	if _tanlSymbol == 0 {
		return 0.0, symbolCallError("tanl", "10.10", _tanlErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float64bits(arg0))
	_, _rf1 := appleffi.CallFloat(_tanlSymbol, 1, &_args, 0x1)
	return math.Float64frombits(uint64(_rf1)), nil
}

// Tanl.
//
// It panics if tanl is unavailable at run time;
// use [TryTanl] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557239-tanl
func Tanl(arg0 float64) float64 {
	result, callErr := TryTanl(arg0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _task_assignSymbol uintptr
var _task_assignErr error

// TryTask_assign is like [Task_assign] but returns an error
// instead of panicking if task_assign is unavailable at run time.
func TryTask_assign(task Task_t, new_set Processor_set_t, assign_threads Boolean_t) (Kern_return_t, error) {
	if _task_assignSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("task_assign", "10.0", _task_assignErr)
	}
	_r1 := appleffi.Call3(_task_assignSymbol, uintptr(task), uintptr(new_set), uintptr(assign_threads))
	return Kern_return_t(_r1), nil
}

// Task_assign.
//
// It panics if task_assign is unavailable at run time;
// use [TryTask_assign] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1537803-task_assign
func Task_assign(task Task_t, new_set Processor_set_t, assign_threads Boolean_t) Kern_return_t {
	result, callErr := TryTask_assign(task, new_set, assign_threads)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _task_assign_defaultSymbol uintptr
var _task_assign_defaultErr error

// TryTask_assign_default is like [Task_assign_default] but returns an error
// instead of panicking if task_assign_default is unavailable at run time.
func TryTask_assign_default(task Task_t, assign_threads Boolean_t) (Kern_return_t, error) {
	if _task_assign_defaultSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("task_assign_default", "10.0", _task_assign_defaultErr)
	}
	_r1 := appleffi.Call2(_task_assign_defaultSymbol, uintptr(task), uintptr(assign_threads))
	return Kern_return_t(_r1), nil
}

// Task_assign_default.
//
// It panics if task_assign_default is unavailable at run time;
// use [TryTask_assign_default] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1537916-task_assign_default
func Task_assign_default(task Task_t, assign_threads Boolean_t) Kern_return_t {
	result, callErr := TryTask_assign_default(task, assign_threads)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _task_createSymbol uintptr
var _task_createErr error

// TryTask_create is like [Task_create] but returns an error
// instead of panicking if task_create is unavailable at run time.
func TryTask_create(target_task Task_t, ledgers Ledger_array_t, ledgersCnt Mach_msg_type_number_t, inherit_memory Boolean_t, child_task *Task_t) (Kern_return_t, error) {
	if _task_createSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("task_create", "10.0", _task_createErr)
	}
	_r1 := appleffi.Call5(_task_createSymbol, uintptr(target_task), uintptr(unsafe.Pointer(ledgers)), uintptr(ledgersCnt), uintptr(inherit_memory), uintptr(unsafe.Pointer(child_task)))
	return Kern_return_t(_r1), nil
}

// Task_create.
//
// It panics if task_create is unavailable at run time;
// use [TryTask_create] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1538088-task_create
func Task_create(target_task Task_t, ledgers Ledger_array_t, ledgersCnt Mach_msg_type_number_t, inherit_memory Boolean_t, child_task *Task_t) Kern_return_t {
	result, callErr := TryTask_create(target_task, ledgers, ledgersCnt, inherit_memory, child_task)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _task_create_identity_tokenSymbol uintptr
var _task_create_identity_tokenErr error

// TryTask_create_identity_token is like [Task_create_identity_token] but returns an error
// instead of panicking if task_create_identity_token is unavailable at run time.
func TryTask_create_identity_token(task Task_t, token *Task_id_token_t) (Kern_return_t, error) {
	if _task_create_identity_tokenSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("task_create_identity_token", "11.3", _task_create_identity_tokenErr)
	}
	_r1 := appleffi.Call2(_task_create_identity_tokenSymbol, uintptr(task), uintptr(unsafe.Pointer(token)))
	return Kern_return_t(_r1), nil
}

// Task_create_identity_token.
//
// It panics if task_create_identity_token is unavailable at run time;
// use [TryTask_create_identity_token] to get an error instead.
//
// Introduced in macOS 11.3.
//
// See: https://developer.apple.com/documentation/kernel/3727994-task_create_identity_token
func Task_create_identity_token(task Task_t, token *Task_id_token_t) Kern_return_t {
	result, callErr := TryTask_create_identity_token(task, token)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _task_dyld_process_info_notify_deregisterSymbol uintptr
var _task_dyld_process_info_notify_deregisterErr error

// TryTask_dyld_process_info_notify_deregister is like [Task_dyld_process_info_notify_deregister] but returns an error
// instead of panicking if task_dyld_process_info_notify_deregister is unavailable at run time.
func TryTask_dyld_process_info_notify_deregister(target_task Task_read_t, notify Mach_port_name_t) (Kern_return_t, error) {
	if _task_dyld_process_info_notify_deregisterSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("task_dyld_process_info_notify_deregister", "11.3", _task_dyld_process_info_notify_deregisterErr)
	}
	_r1 := appleffi.Call2(_task_dyld_process_info_notify_deregisterSymbol, uintptr(target_task), uintptr(notify))
	return Kern_return_t(_r1), nil
}

// Task_dyld_process_info_notify_deregister.
//
// It panics if task_dyld_process_info_notify_deregister is unavailable at run time;
// use [TryTask_dyld_process_info_notify_deregister] to get an error instead.
//
// Introduced in macOS 11.3.
//
// See: https://developer.apple.com/documentation/kernel/3727995-task_dyld_process_info_notify_de
func Task_dyld_process_info_notify_deregister(target_task Task_read_t, notify Mach_port_name_t) Kern_return_t {
	result, callErr := TryTask_dyld_process_info_notify_deregister(target_task, notify)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _task_dyld_process_info_notify_getSymbol uintptr
var _task_dyld_process_info_notify_getErr error

// TryTask_dyld_process_info_notify_get is like [Task_dyld_process_info_notify_get] but returns an error
// instead of panicking if task_dyld_process_info_notify_get is unavailable at run time.
func TryTask_dyld_process_info_notify_get(names_addr Mach_port_name_array_t, names_count_addr *Natural_t) (Kern_return_t, error) {
	if _task_dyld_process_info_notify_getSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("task_dyld_process_info_notify_get", "", _task_dyld_process_info_notify_getErr)
	}
	_r1 := appleffi.Call2(_task_dyld_process_info_notify_getSymbol, uintptr(unsafe.Pointer(names_addr)), uintptr(unsafe.Pointer(names_count_addr)))
	return Kern_return_t(_r1), nil
}

// Task_dyld_process_info_notify_get.
//
// It panics if task_dyld_process_info_notify_get is unavailable at run time;
// use [TryTask_dyld_process_info_notify_get] to get an error instead.
func Task_dyld_process_info_notify_get(names_addr Mach_port_name_array_t, names_count_addr *Natural_t) Kern_return_t {
	result, callErr := TryTask_dyld_process_info_notify_get(names_addr, names_count_addr)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _task_dyld_process_info_notify_registerSymbol uintptr
var _task_dyld_process_info_notify_registerErr error

// TryTask_dyld_process_info_notify_register is like [Task_dyld_process_info_notify_register] but returns an error
// instead of panicking if task_dyld_process_info_notify_register is unavailable at run time.
func TryTask_dyld_process_info_notify_register(target_task Task_read_t, notify uint32) (Kern_return_t, error) {
	if _task_dyld_process_info_notify_registerSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("task_dyld_process_info_notify_register", "11.3", _task_dyld_process_info_notify_registerErr)
	}
	_r1 := appleffi.Call2(_task_dyld_process_info_notify_registerSymbol, uintptr(target_task), uintptr(notify))
	return Kern_return_t(_r1), nil
}

// Task_dyld_process_info_notify_register.
//
// It panics if task_dyld_process_info_notify_register is unavailable at run time;
// use [TryTask_dyld_process_info_notify_register] to get an error instead.
//
// Introduced in macOS 11.3.
//
// See: https://developer.apple.com/documentation/kernel/3727996-task_dyld_process_info_notify_re
func Task_dyld_process_info_notify_register(target_task Task_read_t, notify uint32) Kern_return_t {
	result, callErr := TryTask_dyld_process_info_notify_register(target_task, notify)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _task_for_pidSymbol uintptr
var _task_for_pidErr error

// TryTask_for_pid is like [Task_for_pid] but returns an error
// instead of panicking if task_for_pid is unavailable at run time.
func TryTask_for_pid(target_tport Mach_port_name_t, pid int32, t *Mach_port_name_t) (Kern_return_t, error) {
	if _task_for_pidSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("task_for_pid", "", _task_for_pidErr)
	}
	_r1 := appleffi.Call3(_task_for_pidSymbol, uintptr(target_tport), uintptr(pid), uintptr(unsafe.Pointer(t)))
	return Kern_return_t(_r1), nil
}

// Task_for_pid.
//
// It panics if task_for_pid is unavailable at run time;
// use [TryTask_for_pid] to get an error instead.
func Task_for_pid(target_tport Mach_port_name_t, pid int32, t *Mach_port_name_t) Kern_return_t {
	result, callErr := TryTask_for_pid(target_tport, pid, t)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _task_generate_corpseSymbol uintptr
var _task_generate_corpseErr error

// TryTask_generate_corpse is like [Task_generate_corpse] but returns an error
// instead of panicking if task_generate_corpse is unavailable at run time.
func TryTask_generate_corpse(task Task_read_t, corpse_task_port *uint32) (Kern_return_t, error) {
	if _task_generate_corpseSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("task_generate_corpse", "10.12", _task_generate_corpseErr)
	}
	_r1 := appleffi.Call2(_task_generate_corpseSymbol, uintptr(task), uintptr(unsafe.Pointer(corpse_task_port)))
	return Kern_return_t(_r1), nil
}

// Task_generate_corpse.
//
// It panics if task_generate_corpse is unavailable at run time;
// use [TryTask_generate_corpse] to get an error instead.
//
// Introduced in macOS 10.12.
//
// See: https://developer.apple.com/documentation/kernel/1646547-task_generate_corpse
func Task_generate_corpse(task Task_read_t, corpse_task_port *uint32) Kern_return_t {
	result, callErr := TryTask_generate_corpse(task, corpse_task_port)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _task_get_assignmentSymbol uintptr
var _task_get_assignmentErr error

// TryTask_get_assignment is like [Task_get_assignment] but returns an error
// instead of panicking if task_get_assignment is unavailable at run time.
func TryTask_get_assignment(task Task_inspect_t, assigned_set *Processor_set_name_t) (Kern_return_t, error) {
	if _task_get_assignmentSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("task_get_assignment", "10.0", _task_get_assignmentErr)
	}
	_r1 := appleffi.Call2(_task_get_assignmentSymbol, uintptr(task), uintptr(unsafe.Pointer(assigned_set)))
	return Kern_return_t(_r1), nil
}

// Task_get_assignment.
//
// It panics if task_get_assignment is unavailable at run time;
// use [TryTask_get_assignment] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1537882-task_get_assignment
func Task_get_assignment(task Task_inspect_t, assigned_set *Processor_set_name_t) Kern_return_t {
	result, callErr := TryTask_get_assignment(task, assigned_set)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _task_get_dyld_image_infosSymbol uintptr
var _task_get_dyld_image_infosErr error

// TryTask_get_dyld_image_infos is like [Task_get_dyld_image_infos] but returns an error
// instead of panicking if task_get_dyld_image_infos is unavailable at run time.
func TryTask_get_dyld_image_infos(task Task_read_t, dyld_images *Dyld_kernel_image_info_array_t, dyld_imagesCnt *Mach_msg_type_number_t) (Kern_return_t, error) {
	if _task_get_dyld_image_infosSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("task_get_dyld_image_infos", "10.12", _task_get_dyld_image_infosErr)
	}
	_r1 := appleffi.Call3(_task_get_dyld_image_infosSymbol, uintptr(task), uintptr(unsafe.Pointer(dyld_images)), uintptr(unsafe.Pointer(dyld_imagesCnt)))
	return Kern_return_t(_r1), nil
}

// Task_get_dyld_image_infos.
//
// It panics if task_get_dyld_image_infos is unavailable at run time;
// use [TryTask_get_dyld_image_infos] to get an error instead.
//
// Introduced in macOS 10.12.
//
// See: https://developer.apple.com/documentation/kernel/1646553-task_get_dyld_image_infos
func Task_get_dyld_image_infos(task Task_read_t, dyld_images *Dyld_kernel_image_info_array_t, dyld_imagesCnt *Mach_msg_type_number_t) Kern_return_t {
	result, callErr := TryTask_get_dyld_image_infos(task, dyld_images, dyld_imagesCnt)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _task_get_emulation_vectorSymbol uintptr
var _task_get_emulation_vectorErr error

// TryTask_get_emulation_vector is like [Task_get_emulation_vector] but returns an error
// instead of panicking if task_get_emulation_vector is unavailable at run time.
func TryTask_get_emulation_vector(task Task_t, vector_start *int32, emulation_vector *Emulation_vector_t, emulation_vectorCnt *Mach_msg_type_number_t) (Kern_return_t, error) {
	if _task_get_emulation_vectorSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("task_get_emulation_vector", "10.0", _task_get_emulation_vectorErr)
	}
	_r1 := appleffi.Call4(_task_get_emulation_vectorSymbol, uintptr(task), uintptr(unsafe.Pointer(vector_start)), uintptr(unsafe.Pointer(emulation_vector)), uintptr(unsafe.Pointer(emulation_vectorCnt)))
	return Kern_return_t(_r1), nil
}

// Task_get_emulation_vector.
//
// It panics if task_get_emulation_vector is unavailable at run time;
// use [TryTask_get_emulation_vector] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1537831-task_get_emulation_vector
func Task_get_emulation_vector(task Task_t, vector_start *int32, emulation_vector *Emulation_vector_t, emulation_vectorCnt *Mach_msg_type_number_t) Kern_return_t {
	result, callErr := TryTask_get_emulation_vector(task, vector_start, emulation_vector, emulation_vectorCnt)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _task_get_exc_guard_behaviorSymbol uintptr
var _task_get_exc_guard_behaviorErr error

// TryTask_get_exc_guard_behavior is like [Task_get_exc_guard_behavior] but returns an error
// instead of panicking if task_get_exc_guard_behavior is unavailable at run time.
func TryTask_get_exc_guard_behavior(task Task_inspect_t, behavior *Task_exc_guard_behavior_t) (Kern_return_t, error) {
	if _task_get_exc_guard_behaviorSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("task_get_exc_guard_behavior", "10.15", _task_get_exc_guard_behaviorErr)
	}
	_r1 := appleffi.Call2(_task_get_exc_guard_behaviorSymbol, uintptr(task), uintptr(unsafe.Pointer(behavior)))
	return Kern_return_t(_r1), nil
}

// Task_get_exc_guard_behavior.
//
// It panics if task_get_exc_guard_behavior is unavailable at run time;
// use [TryTask_get_exc_guard_behavior] to get an error instead.
//
// Introduced in macOS 10.15.
//
// See: https://developer.apple.com/documentation/kernel/3197704-task_get_exc_guard_behavior
func Task_get_exc_guard_behavior(task Task_inspect_t, behavior *Task_exc_guard_behavior_t) Kern_return_t {
	result, callErr := TryTask_get_exc_guard_behavior(task, behavior)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _task_get_exception_portsSymbol uintptr
var _task_get_exception_portsErr error

// TryTask_get_exception_ports is like [Task_get_exception_ports] but returns an error
// instead of panicking if task_get_exception_ports is unavailable at run time.
func TryTask_get_exception_ports(task Task_t, exception_mask Exception_mask_t, masks Exception_mask_array_t, masksCnt *Mach_msg_type_number_t, old_handlers Exception_handler_array_t, old_behaviors Exception_behavior_array_t, old_flavors Exception_flavor_array_t) (Kern_return_t, error) {
	if _task_get_exception_portsSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("task_get_exception_ports", "10.0", _task_get_exception_portsErr)
	}
	_r1 := appleffi.Call7(_task_get_exception_portsSymbol, uintptr(task), uintptr(exception_mask), uintptr(unsafe.Pointer(masks)), uintptr(unsafe.Pointer(masksCnt)), uintptr(unsafe.Pointer(old_handlers)), uintptr(unsafe.Pointer(old_behaviors)), uintptr(unsafe.Pointer(old_flavors)))
	return Kern_return_t(_r1), nil
}

// Task_get_exception_ports.
//
// It panics if task_get_exception_ports is unavailable at run time;
// use [TryTask_get_exception_ports] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1537860-task_get_exception_ports
func Task_get_exception_ports(task Task_t, exception_mask Exception_mask_t, masks Exception_mask_array_t, masksCnt *Mach_msg_type_number_t, old_handlers Exception_handler_array_t, old_behaviors Exception_behavior_array_t, old_flavors Exception_flavor_array_t) Kern_return_t {
	result, callErr := TryTask_get_exception_ports(task, exception_mask, masks, masksCnt, old_handlers, old_behaviors, old_flavors)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _task_get_exception_ports_infoSymbol uintptr
var _task_get_exception_ports_infoErr error

// TryTask_get_exception_ports_info is like [Task_get_exception_ports_info] but returns an error
// instead of panicking if task_get_exception_ports_info is unavailable at run time.
func TryTask_get_exception_ports_info(port uint32, exception_mask Exception_mask_t, masks Exception_mask_array_t, masksCnt *Mach_msg_type_number_t, old_handlers_info Exception_handler_info_array_t, old_behaviors Exception_behavior_array_t, old_flavors Exception_flavor_array_t) (Kern_return_t, error) {
	if _task_get_exception_ports_infoSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("task_get_exception_ports_info", "11.3", _task_get_exception_ports_infoErr)
	}
	_r1 := appleffi.Call7(_task_get_exception_ports_infoSymbol, uintptr(port), uintptr(exception_mask), uintptr(unsafe.Pointer(masks)), uintptr(unsafe.Pointer(masksCnt)), uintptr(unsafe.Pointer(old_handlers_info)), uintptr(unsafe.Pointer(old_behaviors)), uintptr(unsafe.Pointer(old_flavors)))
	return Kern_return_t(_r1), nil
}

// Task_get_exception_ports_info.
//
// It panics if task_get_exception_ports_info is unavailable at run time;
// use [TryTask_get_exception_ports_info] to get an error instead.
//
// Introduced in macOS 11.3.
//
// See: https://developer.apple.com/documentation/kernel/3727997-task_get_exception_ports_info
func Task_get_exception_ports_info(port uint32, exception_mask Exception_mask_t, masks Exception_mask_array_t, masksCnt *Mach_msg_type_number_t, old_handlers_info Exception_handler_info_array_t, old_behaviors Exception_behavior_array_t, old_flavors Exception_flavor_array_t) Kern_return_t {
	result, callErr := TryTask_get_exception_ports_info(port, exception_mask, masks, masksCnt, old_handlers_info, old_behaviors, old_flavors)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _task_get_mach_voucherSymbol uintptr
var _task_get_mach_voucherErr error

// TryTask_get_mach_voucher is like [Task_get_mach_voucher] but returns an error
// instead of panicking if task_get_mach_voucher is unavailable at run time.
func TryTask_get_mach_voucher(task Task_read_t, which Mach_voucher_selector_t, voucher *Ipc_voucher_t) (Kern_return_t, error) {
	if _task_get_mach_voucherSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("task_get_mach_voucher", "10.10", _task_get_mach_voucherErr)
	}
	_r1 := appleffi.Call3(_task_get_mach_voucherSymbol, uintptr(task), uintptr(which), uintptr(unsafe.Pointer(voucher)))
	return Kern_return_t(_r1), nil
}

// Task_get_mach_voucher.
//
// It panics if task_get_mach_voucher is unavailable at run time;
// use [TryTask_get_mach_voucher] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1537867-task_get_mach_voucher
func Task_get_mach_voucher(task Task_read_t, which Mach_voucher_selector_t, voucher *Ipc_voucher_t) Kern_return_t {
	result, callErr := TryTask_get_mach_voucher(task, which, voucher)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _task_get_special_portSymbol uintptr
var _task_get_special_portErr error

// TryTask_get_special_port is like [Task_get_special_port] but returns an error
// instead of panicking if task_get_special_port is unavailable at run time.
func TryTask_get_special_port(task Task_inspect_t, which_port int32, special_port *uint32) (Kern_return_t, error) {
	if _task_get_special_portSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("task_get_special_port", "10.0", _task_get_special_portErr)
	}
	_r1 := appleffi.Call3(_task_get_special_portSymbol, uintptr(task), uintptr(which_port), uintptr(unsafe.Pointer(special_port)))
	return Kern_return_t(_r1), nil
}

// Task_get_special_port.
//
// It panics if task_get_special_port is unavailable at run time;
// use [TryTask_get_special_port] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1537682-task_get_special_port
func Task_get_special_port(task Task_inspect_t, which_port int32, special_port *uint32) Kern_return_t {
	result, callErr := TryTask_get_special_port(task, which_port, special_port)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _task_get_stateSymbol uintptr
var _task_get_stateErr error

// TryTask_get_state is like [Task_get_state] but returns an error
// instead of panicking if task_get_state is unavailable at run time.
func TryTask_get_state(task Task_read_t, flavor Thread_state_flavor_t, old_state Thread_state_t, old_stateCnt *Mach_msg_type_number_t) (Kern_return_t, error) {
	if _task_get_stateSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("task_get_state", "10.6", _task_get_stateErr)
	}
	_r1 := appleffi.Call4(_task_get_stateSymbol, uintptr(task), uintptr(flavor), uintptr(unsafe.Pointer(old_state)), uintptr(unsafe.Pointer(old_stateCnt)))
	return Kern_return_t(_r1), nil
}

// Task_get_state.
//
// It panics if task_get_state is unavailable at run time;
// use [TryTask_get_state] to get an error instead.
//
// Introduced in macOS 10.6.
//
// See: https://developer.apple.com/documentation/kernel/1537707-task_get_state
func Task_get_state(task Task_read_t, flavor Thread_state_flavor_t, old_state Thread_state_t, old_stateCnt *Mach_msg_type_number_t) Kern_return_t {
	result, callErr := TryTask_get_state(task, flavor, old_state, old_stateCnt)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _task_identity_token_get_task_portSymbol uintptr
var _task_identity_token_get_task_portErr error

// TryTask_identity_token_get_task_port is like [Task_identity_token_get_task_port] but returns an error
// instead of panicking if task_identity_token_get_task_port is unavailable at run time.
func TryTask_identity_token_get_task_port(token Task_id_token_t, flavor Task_flavor_t, task_port *uint32) (Kern_return_t, error) {
	if _task_identity_token_get_task_portSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("task_identity_token_get_task_port", "11.3", _task_identity_token_get_task_portErr)
	}
	_r1 := appleffi.Call3(_task_identity_token_get_task_portSymbol, uintptr(token), uintptr(flavor), uintptr(unsafe.Pointer(task_port)))
	return Kern_return_t(_r1), nil
}

// Task_identity_token_get_task_port.
//
// It panics if task_identity_token_get_task_port is unavailable at run time;
// use [TryTask_identity_token_get_task_port] to get an error instead.
//
// Introduced in macOS 11.3.
//
// See: https://developer.apple.com/documentation/kernel/3727998-task_identity_token_get_task_por
func Task_identity_token_get_task_port(token Task_id_token_t, flavor Task_flavor_t, task_port *uint32) Kern_return_t {
	result, callErr := TryTask_identity_token_get_task_port(token, flavor, task_port)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _task_infoSymbol uintptr
var _task_infoErr error

// TryTask_info is like [Task_info] but returns an error
// instead of panicking if task_info is unavailable at run time.
func TryTask_info(target_task Task_name_t, flavor Task_flavor_t, task_info_out Task_info_t, task_info_outCnt *Mach_msg_type_number_t) (Kern_return_t, error) {
	if _task_infoSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("task_info", "10.0", _task_infoErr)
	}
	_r1 := appleffi.Call4(_task_infoSymbol, uintptr(target_task), uintptr(flavor), uintptr(unsafe.Pointer(task_info_out)), uintptr(unsafe.Pointer(task_info_outCnt)))
	return Kern_return_t(_r1), nil
}

// Task_info.
//
// It panics if task_info is unavailable at run time;
// use [TryTask_info] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1537934-task_info
func Task_info(target_task Task_name_t, flavor Task_flavor_t, task_info_out Task_info_t, task_info_outCnt *Mach_msg_type_number_t) Kern_return_t {
	result, callErr := TryTask_info(target_task, flavor, task_info_out, task_info_outCnt)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _task_inspectSymbol uintptr
var _task_inspectErr error

// TryTask_inspect is like [Task_inspect] but returns an error
// instead of panicking if task_inspect is unavailable at run time.
func TryTask_inspect(task Task_inspect_t, flavor Task_inspect_flavor_t, info_out Task_inspect_info_t, info_outCnt *Mach_msg_type_number_t) (Kern_return_t, error) {
	if _task_inspectSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("task_inspect", "10.13", _task_inspectErr)
	}
	_r1 := appleffi.Call4(_task_inspectSymbol, uintptr(task), uintptr(flavor), uintptr(unsafe.Pointer(info_out)), uintptr(unsafe.Pointer(info_outCnt)))
	return Kern_return_t(_r1), nil
}

// Task_inspect.
//
// It panics if task_inspect is unavailable at run time;
// use [TryTask_inspect] to get an error instead.
//
// Introduced in macOS 10.13.
//
// See: https://developer.apple.com/documentation/kernel/2876476-task_inspect
func Task_inspect(task Task_inspect_t, flavor Task_inspect_flavor_t, info_out Task_inspect_info_t, info_outCnt *Mach_msg_type_number_t) Kern_return_t {
	result, callErr := TryTask_inspect(task, flavor, info_out, info_outCnt)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _task_map_corpse_infoSymbol uintptr
var _task_map_corpse_infoErr error

// TryTask_map_corpse_info is like [Task_map_corpse_info] but returns an error
// instead of panicking if task_map_corpse_info is unavailable at run time.
func TryTask_map_corpse_info(task Task_t, corspe_task Task_read_t, kcd_addr_begin *Vm_address_t, kcd_size *uint32) (Kern_return_t, error) {
	if _task_map_corpse_infoSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("task_map_corpse_info", "10.12", _task_map_corpse_infoErr)
	}
	_r1 := appleffi.Call4(_task_map_corpse_infoSymbol, uintptr(task), uintptr(corspe_task), uintptr(unsafe.Pointer(kcd_addr_begin)), uintptr(unsafe.Pointer(kcd_size)))
	return Kern_return_t(_r1), nil
}

// Task_map_corpse_info.
//
// It panics if task_map_corpse_info is unavailable at run time;
// use [TryTask_map_corpse_info] to get an error instead.
//
// Introduced in macOS 10.12.
//
// See: https://developer.apple.com/documentation/kernel/1646533-task_map_corpse_info
func Task_map_corpse_info(task Task_t, corspe_task Task_read_t, kcd_addr_begin *Vm_address_t, kcd_size *uint32) Kern_return_t {
	result, callErr := TryTask_map_corpse_info(task, corspe_task, kcd_addr_begin, kcd_size)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _task_map_corpse_info_64Symbol uintptr
var _task_map_corpse_info_64Err error

// TryTask_map_corpse_info_64 is like [Task_map_corpse_info_64] but returns an error
// instead of panicking if task_map_corpse_info_64 is unavailable at run time.
func TryTask_map_corpse_info_64(task Task_t, corspe_task Task_read_t, kcd_addr_begin *Mach_vm_address_t, kcd_size *Mach_vm_size_t) (Kern_return_t, error) {
	if _task_map_corpse_info_64Symbol == 0 {
		return *new(Kern_return_t), symbolCallError("task_map_corpse_info_64", "10.12", _task_map_corpse_info_64Err)
	}
	_r1 := appleffi.Call4(_task_map_corpse_info_64Symbol, uintptr(task), uintptr(corspe_task), uintptr(unsafe.Pointer(kcd_addr_begin)), uintptr(unsafe.Pointer(kcd_size)))
	return Kern_return_t(_r1), nil
}

// Task_map_corpse_info_64.
//
// It panics if task_map_corpse_info_64 is unavailable at run time;
// use [TryTask_map_corpse_info_64] to get an error instead.
//
// Introduced in macOS 10.12.
//
// See: https://developer.apple.com/documentation/kernel/1911639-task_map_corpse_info_64
func Task_map_corpse_info_64(task Task_t, corspe_task Task_read_t, kcd_addr_begin *Mach_vm_address_t, kcd_size *Mach_vm_size_t) Kern_return_t {
	result, callErr := TryTask_map_corpse_info_64(task, corspe_task, kcd_addr_begin, kcd_size)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _task_map_kcdata_object_64Symbol uintptr
var _task_map_kcdata_object_64Err error

// TryTask_map_kcdata_object_64 is like [Task_map_kcdata_object_64] but returns an error
// instead of panicking if task_map_kcdata_object_64 is unavailable at run time.
func TryTask_map_kcdata_object_64(task Task_t, kcdata_object Kcdata_object_t, kcd_addr_begin *Mach_vm_address_t, kcd_size *Mach_vm_size_t) (Kern_return_t, error) {
	if _task_map_kcdata_object_64Symbol == 0 {
		return *new(Kern_return_t), symbolCallError("task_map_kcdata_object_64", "13.0", _task_map_kcdata_object_64Err)
	}
	_r1 := appleffi.Call4(_task_map_kcdata_object_64Symbol, uintptr(task), uintptr(kcdata_object), uintptr(unsafe.Pointer(kcd_addr_begin)), uintptr(unsafe.Pointer(kcd_size)))
	return Kern_return_t(_r1), nil
}

// Task_map_kcdata_object_64.
//
// It panics if task_map_kcdata_object_64 is unavailable at run time;
// use [TryTask_map_kcdata_object_64] to get an error instead.
//
// Introduced in macOS 13.0.
//
// See: https://developer.apple.com/documentation/kernel/3943647-task_map_kcdata_object_64
func Task_map_kcdata_object_64(task Task_t, kcdata_object Kcdata_object_t, kcd_addr_begin *Mach_vm_address_t, kcd_size *Mach_vm_size_t) Kern_return_t {
	result, callErr := TryTask_map_kcdata_object_64(task, kcdata_object, kcd_addr_begin, kcd_size)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _task_name_for_pidSymbol uintptr
var _task_name_for_pidErr error

// TryTask_name_for_pid is like [Task_name_for_pid] but returns an error
// instead of panicking if task_name_for_pid is unavailable at run time.
func TryTask_name_for_pid(target_tport Mach_port_name_t, pid int32, tn *Mach_port_name_t) (Kern_return_t, error) {
	if _task_name_for_pidSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("task_name_for_pid", "", _task_name_for_pidErr)
	}
	_r1 := appleffi.Call3(_task_name_for_pidSymbol, uintptr(target_tport), uintptr(pid), uintptr(unsafe.Pointer(tn)))
	return Kern_return_t(_r1), nil
}

// Task_name_for_pid.
//
// It panics if task_name_for_pid is unavailable at run time;
// use [TryTask_name_for_pid] to get an error instead.
func Task_name_for_pid(target_tport Mach_port_name_t, pid int32, tn *Mach_port_name_t) Kern_return_t {
	result, callErr := TryTask_name_for_pid(target_tport, pid, tn)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _task_policySymbol uintptr
var _task_policyErr error

// TryTask_policy is like [Task_policy] but returns an error
// instead of panicking if task_policy is unavailable at run time.
func TryTask_policy(task Task_t, policy Policy_t, base Policy_base_t, baseCnt Mach_msg_type_number_t, set_limit Boolean_t, change Boolean_t) (Kern_return_t, error) {
	if _task_policySymbol == 0 {
		return *new(Kern_return_t), symbolCallError("task_policy", "10.0", _task_policyErr)
	}
	_r1 := appleffi.Call6(_task_policySymbol, uintptr(task), uintptr(policy), uintptr(unsafe.Pointer(base)), uintptr(baseCnt), uintptr(set_limit), uintptr(change))
	return Kern_return_t(_r1), nil
}

// Task_policy.
//
// It panics if task_policy is unavailable at run time;
// use [TryTask_policy] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1537990-task_policy
func Task_policy(task Task_t, policy Policy_t, base Policy_base_t, baseCnt Mach_msg_type_number_t, set_limit Boolean_t, change Boolean_t) Kern_return_t {
	result, callErr := TryTask_policy(task, policy, base, baseCnt, set_limit, change)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _task_policy_getSymbol uintptr
var _task_policy_getErr error

// TryTask_policy_get is like [Task_policy_get] but returns an error
// instead of panicking if task_policy_get is unavailable at run time.
func TryTask_policy_get(task Task_policy_get_t, flavor Task_policy_flavor_t, policy_info Task_policy_t, policy_infoCnt *Mach_msg_type_number_t, get_default *Boolean_t) (Kern_return_t, error) {
	if _task_policy_getSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("task_policy_get", "10.0", _task_policy_getErr)
	}
	_r1 := appleffi.Call5(_task_policy_getSymbol, uintptr(task), uintptr(flavor), uintptr(unsafe.Pointer(policy_info)), uintptr(unsafe.Pointer(policy_infoCnt)), uintptr(unsafe.Pointer(get_default)))
	return Kern_return_t(_r1), nil
}

// Task_policy_get.
//
// It panics if task_policy_get is unavailable at run time;
// use [TryTask_policy_get] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1537778-task_policy_get
func Task_policy_get(task Task_policy_get_t, flavor Task_policy_flavor_t, policy_info Task_policy_t, policy_infoCnt *Mach_msg_type_number_t, get_default *Boolean_t) Kern_return_t {
	result, callErr := TryTask_policy_get(task, flavor, policy_info, policy_infoCnt, get_default)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _task_policy_setSymbol uintptr
var _task_policy_setErr error

// TryTask_policy_set is like [Task_policy_set] but returns an error
// instead of panicking if task_policy_set is unavailable at run time.
func TryTask_policy_set(task Task_policy_set_t, flavor Task_policy_flavor_t, policy_info Task_policy_t, policy_infoCnt Mach_msg_type_number_t) (Kern_return_t, error) {
	if _task_policy_setSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("task_policy_set", "10.0", _task_policy_setErr)
	}
	_r1 := appleffi.Call4(_task_policy_setSymbol, uintptr(task), uintptr(flavor), uintptr(unsafe.Pointer(policy_info)), uintptr(policy_infoCnt))
	return Kern_return_t(_r1), nil
}

// Task_policy_set.
//
// It panics if task_policy_set is unavailable at run time;
// use [TryTask_policy_set] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1537790-task_policy_set
func Task_policy_set(task Task_policy_set_t, flavor Task_policy_flavor_t, policy_info Task_policy_t, policy_infoCnt Mach_msg_type_number_t) Kern_return_t {
	result, callErr := TryTask_policy_set(task, flavor, policy_info, policy_infoCnt)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _task_purgable_infoSymbol uintptr
var _task_purgable_infoErr error

// TryTask_purgable_info is like [Task_purgable_info] but returns an error
// instead of panicking if task_purgable_info is unavailable at run time.
func TryTask_purgable_info(task Task_inspect_t, stats *Task_purgable_info_t) (Kern_return_t, error) {
	if _task_purgable_infoSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("task_purgable_info", "10.9", _task_purgable_infoErr)
	}
	_r1 := appleffi.Call2(_task_purgable_infoSymbol, uintptr(task), uintptr(unsafe.Pointer(stats)))
	return Kern_return_t(_r1), nil
}

// Task_purgable_info.
//
// It panics if task_purgable_info is unavailable at run time;
// use [TryTask_purgable_info] to get an error instead.
//
// Introduced in macOS 10.9.
//
// See: https://developer.apple.com/documentation/kernel/1538155-task_purgable_info
func Task_purgable_info(task Task_inspect_t, stats *Task_purgable_info_t) Kern_return_t {
	result, callErr := TryTask_purgable_info(task, stats)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _task_register_dyld_get_process_stateSymbol uintptr
var _task_register_dyld_get_process_stateErr error

// TryTask_register_dyld_get_process_state is like [Task_register_dyld_get_process_state] but returns an error
// instead of panicking if task_register_dyld_get_process_state is unavailable at run time.
func TryTask_register_dyld_get_process_state(task Task_t, dyld_process_state *Dyld_kernel_process_info_t) (Kern_return_t, error) {
	if _task_register_dyld_get_process_stateSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("task_register_dyld_get_process_state", "10.12", _task_register_dyld_get_process_stateErr)
	}
	_r1 := appleffi.Call2(_task_register_dyld_get_process_stateSymbol, uintptr(task), uintptr(unsafe.Pointer(dyld_process_state)))
	return Kern_return_t(_r1), nil
}

// Task_register_dyld_get_process_state.
//
// It panics if task_register_dyld_get_process_state is unavailable at run time;
// use [TryTask_register_dyld_get_process_state] to get an error instead.
//
// Introduced in macOS 10.12.
//
// See: https://developer.apple.com/documentation/kernel/1646549-task_register_dyld_get_process_s
func Task_register_dyld_get_process_state(task Task_t, dyld_process_state *Dyld_kernel_process_info_t) Kern_return_t {
	result, callErr := TryTask_register_dyld_get_process_state(task, dyld_process_state)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _task_register_dyld_image_infosSymbol uintptr
var _task_register_dyld_image_infosErr error

// TryTask_register_dyld_image_infos is like [Task_register_dyld_image_infos] but returns an error
// instead of panicking if task_register_dyld_image_infos is unavailable at run time.
func TryTask_register_dyld_image_infos(task Task_t, dyld_images Dyld_kernel_image_info_array_t, dyld_imagesCnt Mach_msg_type_number_t) (Kern_return_t, error) {
	if _task_register_dyld_image_infosSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("task_register_dyld_image_infos", "10.12", _task_register_dyld_image_infosErr)
	}
	_r1 := appleffi.Call3(_task_register_dyld_image_infosSymbol, uintptr(task), uintptr(unsafe.Pointer(dyld_images)), uintptr(dyld_imagesCnt))
	return Kern_return_t(_r1), nil
}

// Task_register_dyld_image_infos.
//
// It panics if task_register_dyld_image_infos is unavailable at run time;
// use [TryTask_register_dyld_image_infos] to get an error instead.
//
// Introduced in macOS 10.12.
//
// See: https://developer.apple.com/documentation/kernel/1646550-task_register_dyld_image_infos
func Task_register_dyld_image_infos(task Task_t, dyld_images Dyld_kernel_image_info_array_t, dyld_imagesCnt Mach_msg_type_number_t) Kern_return_t {
	result, callErr := TryTask_register_dyld_image_infos(task, dyld_images, dyld_imagesCnt)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _task_register_dyld_set_dyld_stateSymbol uintptr
var _task_register_dyld_set_dyld_stateErr error

// TryTask_register_dyld_set_dyld_state is like [Task_register_dyld_set_dyld_state] but returns an error
// instead of panicking if task_register_dyld_set_dyld_state is unavailable at run time.
func TryTask_register_dyld_set_dyld_state(task Task_t, dyld_state uint8) (Kern_return_t, error) {
	if _task_register_dyld_set_dyld_stateSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("task_register_dyld_set_dyld_state", "10.12", _task_register_dyld_set_dyld_stateErr)
	}
	_r1 := appleffi.Call2(_task_register_dyld_set_dyld_stateSymbol, uintptr(task), uintptr(dyld_state))
	return Kern_return_t(_r1), nil
}

// Task_register_dyld_set_dyld_state.
//
// It panics if task_register_dyld_set_dyld_state is unavailable at run time;
// use [TryTask_register_dyld_set_dyld_state] to get an error instead.
//
// Introduced in macOS 10.12.
//
// See: https://developer.apple.com/documentation/kernel/1646572-task_register_dyld_set_dyld_stat
func Task_register_dyld_set_dyld_state(task Task_t, dyld_state uint8) Kern_return_t {
	result, callErr := TryTask_register_dyld_set_dyld_state(task, dyld_state)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _task_register_dyld_shared_cache_image_info func(task Task_t, dyld_cache_image struct{ Value Dyld_kernel_image_info_t }, no_cache Boolean_t, private_cache Boolean_t) Kern_return_t
var _task_register_dyld_shared_cache_image_infoErr error

// TryTask_register_dyld_shared_cache_image_info is like [Task_register_dyld_shared_cache_image_info] but returns an error
// instead of panicking if task_register_dyld_shared_cache_image_info is unavailable at run time.
func TryTask_register_dyld_shared_cache_image_info(task Task_t, dyld_cache_image Dyld_kernel_image_info_t, no_cache Boolean_t, private_cache Boolean_t) (Kern_return_t, error) {
	if _task_register_dyld_shared_cache_image_info == nil {
		return *new(Kern_return_t), symbolCallError("task_register_dyld_shared_cache_image_info", "10.12", _task_register_dyld_shared_cache_image_infoErr)
	}
	return _task_register_dyld_shared_cache_image_info(task, struct{ Value Dyld_kernel_image_info_t }{dyld_cache_image}, no_cache, private_cache), nil
}

// Task_register_dyld_shared_cache_image_info.
//
// It panics if task_register_dyld_shared_cache_image_info is unavailable at run time;
// use [TryTask_register_dyld_shared_cache_image_info] to get an error instead.
//
// Introduced in macOS 10.12.
//
// See: https://developer.apple.com/documentation/kernel/1646581-task_register_dyld_shared_cache_
func Task_register_dyld_shared_cache_image_info(task Task_t, dyld_cache_image Dyld_kernel_image_info_t, no_cache Boolean_t, private_cache Boolean_t) Kern_return_t {
	result, callErr := TryTask_register_dyld_shared_cache_image_info(task, dyld_cache_image, no_cache, private_cache)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _task_register_hardened_exception_handlerSymbol uintptr
var _task_register_hardened_exception_handlerErr error

// TryTask_register_hardened_exception_handler is like [Task_register_hardened_exception_handler] but returns an error
// instead of panicking if task_register_hardened_exception_handler is unavailable at run time.
func TryTask_register_hardened_exception_handler(task Task_t, signed_pc_key uint32, exceptions_allowed Exception_mask_t, behaviors_allowed Exception_behavior_t, flavors_allowed Thread_state_flavor_t, new_exception_port uint32) (Kern_return_t, error) {
	if _task_register_hardened_exception_handlerSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("task_register_hardened_exception_handler", "15.0", _task_register_hardened_exception_handlerErr)
	}
	_r1 := appleffi.Call6(_task_register_hardened_exception_handlerSymbol, uintptr(task), uintptr(signed_pc_key), uintptr(exceptions_allowed), uintptr(behaviors_allowed), uintptr(flavors_allowed), uintptr(new_exception_port))
	return Kern_return_t(_r1), nil
}

// Task_register_hardened_exception_handler.
//
// It panics if task_register_hardened_exception_handler is unavailable at run time;
// use [TryTask_register_hardened_exception_handler] to get an error instead.
//
// Introduced in macOS 15.0.
//
// See: https://developer.apple.com/documentation/kernel/4360028-task_register_hardened_exception
func Task_register_hardened_exception_handler(task Task_t, signed_pc_key uint32, exceptions_allowed Exception_mask_t, behaviors_allowed Exception_behavior_t, flavors_allowed Thread_state_flavor_t, new_exception_port uint32) Kern_return_t {
	result, callErr := TryTask_register_hardened_exception_handler(task, signed_pc_key, exceptions_allowed, behaviors_allowed, flavors_allowed, new_exception_port)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _task_restartable_ranges_registerSymbol uintptr
var _task_restartable_ranges_registerErr error

// TryTask_restartable_ranges_register is like [Task_restartable_ranges_register] but returns an error
// instead of panicking if task_restartable_ranges_register is unavailable at run time.
func TryTask_restartable_ranges_register(task Task_t, ranges Task_restartable_range_array_t, count Mach_msg_type_number_t) (Kern_return_t, error) {
	if _task_restartable_ranges_registerSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("task_restartable_ranges_register", "10.15", _task_restartable_ranges_registerErr)
	}
	_r1 := appleffi.Call3(_task_restartable_ranges_registerSymbol, uintptr(task), uintptr(unsafe.Pointer(ranges)), uintptr(count))
	return Kern_return_t(_r1), nil
}

// Task_restartable_ranges_register.
//
// It panics if task_restartable_ranges_register is unavailable at run time;
// use [TryTask_restartable_ranges_register] to get an error instead.
//
// Introduced in macOS 10.15.
//
// See: https://developer.apple.com/documentation/kernel/3143268-task_restartable_ranges_register
func Task_restartable_ranges_register(task Task_t, ranges Task_restartable_range_array_t, count Mach_msg_type_number_t) Kern_return_t {
	result, callErr := TryTask_restartable_ranges_register(task, ranges, count)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _task_restartable_ranges_synchronizeSymbol uintptr
var _task_restartable_ranges_synchronizeErr error

// TryTask_restartable_ranges_synchronize is like [Task_restartable_ranges_synchronize] but returns an error
// instead of panicking if task_restartable_ranges_synchronize is unavailable at run time.
func TryTask_restartable_ranges_synchronize(task Task_t) (Kern_return_t, error) {
	if _task_restartable_ranges_synchronizeSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("task_restartable_ranges_synchronize", "10.15", _task_restartable_ranges_synchronizeErr)
	}
	_r1 := appleffi.Call1(_task_restartable_ranges_synchronizeSymbol, uintptr(task))
	return Kern_return_t(_r1), nil
}

// Task_restartable_ranges_synchronize.
//
// It panics if task_restartable_ranges_synchronize is unavailable at run time;
// use [TryTask_restartable_ranges_synchronize] to get an error instead.
//
// Introduced in macOS 10.15.
//
// See: https://developer.apple.com/documentation/kernel/3143269-task_restartable_ranges_synchron
func Task_restartable_ranges_synchronize(task Task_t) Kern_return_t {
	result, callErr := TryTask_restartable_ranges_synchronize(task)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _task_resumeSymbol uintptr
var _task_resumeErr error

// TryTask_resume is like [Task_resume] but returns an error
// instead of panicking if task_resume is unavailable at run time.
func TryTask_resume(target_task Task_read_t) (Kern_return_t, error) {
	if _task_resumeSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("task_resume", "10.0", _task_resumeErr)
	}
	_r1 := appleffi.Call1(_task_resumeSymbol, uintptr(target_task))
	return Kern_return_t(_r1), nil
}

// Task_resume.
//
// It panics if task_resume is unavailable at run time;
// use [TryTask_resume] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1537977-task_resume
func Task_resume(target_task Task_read_t) Kern_return_t {
	result, callErr := TryTask_resume(target_task)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _task_resume2Symbol uintptr
var _task_resume2Err error

// TryTask_resume2 is like [Task_resume2] but returns an error
// instead of panicking if task_resume2 is unavailable at run time.
func TryTask_resume2(suspend_token Task_suspension_token_t) (Kern_return_t, error) {
	if _task_resume2Symbol == 0 {
		return *new(Kern_return_t), symbolCallError("task_resume2", "10.9", _task_resume2Err)
	}
	_r1 := appleffi.Call1(_task_resume2Symbol, uintptr(suspend_token))
	return Kern_return_t(_r1), nil
}

// Task_resume2.
//
// It panics if task_resume2 is unavailable at run time;
// use [TryTask_resume2] to get an error instead.
//
// Introduced in macOS 10.9.
//
// See: https://developer.apple.com/documentation/kernel/1537653-task_resume2
func Task_resume2(suspend_token Task_suspension_token_t) Kern_return_t {
	result, callErr := TryTask_resume2(suspend_token)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _task_sampleSymbol uintptr
var _task_sampleErr error

// TryTask_sample is like [Task_sample] but returns an error
// instead of panicking if task_sample is unavailable at run time.
func TryTask_sample(task Task_t, reply uint32) (Kern_return_t, error) {
	if _task_sampleSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("task_sample", "10.0", _task_sampleErr)
	}
	_r1 := appleffi.Call2(_task_sampleSymbol, uintptr(task), uintptr(reply))
	return Kern_return_t(_r1), nil
}

// Task_sample.
//
// It panics if task_sample is unavailable at run time;
// use [TryTask_sample] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1537655-task_sample
func Task_sample(task Task_t, reply uint32) Kern_return_t {
	result, callErr := TryTask_sample(task, reply)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _task_self_trapSymbol uintptr
var _task_self_trapErr error

// TryTask_self_trap is like [Task_self_trap] but returns an error
// instead of panicking if task_self_trap is unavailable at run time.
func TryTask_self_trap() (Mach_port_name_t, error) {
	if _task_self_trapSymbol == 0 {
		return *new(Mach_port_name_t), symbolCallError("task_self_trap", "", _task_self_trapErr)
	}
	_r1 := appleffi.Call0(_task_self_trapSymbol)
	return Mach_port_name_t(_r1), nil
}

// Task_self_trap.
//
// It panics if task_self_trap is unavailable at run time;
// use [TryTask_self_trap] to get an error instead.
func Task_self_trap() Mach_port_name_t {
	result, callErr := TryTask_self_trap()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _task_set_corpse_forking_behaviorSymbol uintptr
var _task_set_corpse_forking_behaviorErr error

// TryTask_set_corpse_forking_behavior is like [Task_set_corpse_forking_behavior] but returns an error
// instead of panicking if task_set_corpse_forking_behavior is unavailable at run time.
func TryTask_set_corpse_forking_behavior(task Task_t, behavior Task_corpse_forking_behavior_t) (Kern_return_t, error) {
	if _task_set_corpse_forking_behaviorSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("task_set_corpse_forking_behavior", "12.0", _task_set_corpse_forking_behaviorErr)
	}
	_r1 := appleffi.Call2(_task_set_corpse_forking_behaviorSymbol, uintptr(task), uintptr(behavior))
	return Kern_return_t(_r1), nil
}

// Task_set_corpse_forking_behavior.
//
// It panics if task_set_corpse_forking_behavior is unavailable at run time;
// use [TryTask_set_corpse_forking_behavior] to get an error instead.
//
// Introduced in macOS 12.0.
//
// See: https://developer.apple.com/documentation/kernel/3852602-task_set_corpse_forking_behavior
func Task_set_corpse_forking_behavior(task Task_t, behavior Task_corpse_forking_behavior_t) Kern_return_t {
	result, callErr := TryTask_set_corpse_forking_behavior(task, behavior)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _task_set_emulationSymbol uintptr
var _task_set_emulationErr error

// TryTask_set_emulation is like [Task_set_emulation] but returns an error
// instead of panicking if task_set_emulation is unavailable at run time.
func TryTask_set_emulation(target_port Task_t, routine_entry_pt Vm_address_t, routine_number int32) (Kern_return_t, error) {
	if _task_set_emulationSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("task_set_emulation", "10.0", _task_set_emulationErr)
	}
	_r1 := appleffi.Call3(_task_set_emulationSymbol, uintptr(target_port), uintptr(routine_entry_pt), uintptr(routine_number))
	return Kern_return_t(_r1), nil
}

// Task_set_emulation.
//
// It panics if task_set_emulation is unavailable at run time;
// use [TryTask_set_emulation] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1537794-task_set_emulation
func Task_set_emulation(target_port Task_t, routine_entry_pt Vm_address_t, routine_number int32) Kern_return_t {
	result, callErr := TryTask_set_emulation(target_port, routine_entry_pt, routine_number)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _task_set_emulation_vectorSymbol uintptr
var _task_set_emulation_vectorErr error

// TryTask_set_emulation_vector is like [Task_set_emulation_vector] but returns an error
// instead of panicking if task_set_emulation_vector is unavailable at run time.
func TryTask_set_emulation_vector(task Task_t, vector_start int32, emulation_vector Emulation_vector_t, emulation_vectorCnt Mach_msg_type_number_t) (Kern_return_t, error) {
	if _task_set_emulation_vectorSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("task_set_emulation_vector", "10.0", _task_set_emulation_vectorErr)
	}
	_r1 := appleffi.Call4(_task_set_emulation_vectorSymbol, uintptr(task), uintptr(vector_start), uintptr(unsafe.Pointer(emulation_vector)), uintptr(emulation_vectorCnt))
	return Kern_return_t(_r1), nil
}

// Task_set_emulation_vector.
//
// It panics if task_set_emulation_vector is unavailable at run time;
// use [TryTask_set_emulation_vector] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1537907-task_set_emulation_vector
func Task_set_emulation_vector(task Task_t, vector_start int32, emulation_vector Emulation_vector_t, emulation_vectorCnt Mach_msg_type_number_t) Kern_return_t {
	result, callErr := TryTask_set_emulation_vector(task, vector_start, emulation_vector, emulation_vectorCnt)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _task_set_exc_guard_behaviorSymbol uintptr
var _task_set_exc_guard_behaviorErr error

// TryTask_set_exc_guard_behavior is like [Task_set_exc_guard_behavior] but returns an error
// instead of panicking if task_set_exc_guard_behavior is unavailable at run time.
func TryTask_set_exc_guard_behavior(task Task_t, behavior Task_exc_guard_behavior_t) (Kern_return_t, error) {
	if _task_set_exc_guard_behaviorSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("task_set_exc_guard_behavior", "10.15", _task_set_exc_guard_behaviorErr)
	}
	_r1 := appleffi.Call2(_task_set_exc_guard_behaviorSymbol, uintptr(task), uintptr(behavior))
	return Kern_return_t(_r1), nil
}

// Task_set_exc_guard_behavior.
//
// It panics if task_set_exc_guard_behavior is unavailable at run time;
// use [TryTask_set_exc_guard_behavior] to get an error instead.
//
// Introduced in macOS 10.15.
//
// See: https://developer.apple.com/documentation/kernel/3197705-task_set_exc_guard_behavior
func Task_set_exc_guard_behavior(task Task_t, behavior Task_exc_guard_behavior_t) Kern_return_t {
	result, callErr := TryTask_set_exc_guard_behavior(task, behavior)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _task_set_exception_portsSymbol uintptr
var _task_set_exception_portsErr error

// TryTask_set_exception_ports is like [Task_set_exception_ports] but returns an error
// instead of panicking if task_set_exception_ports is unavailable at run time.
func TryTask_set_exception_ports(task Task_t, exception_mask Exception_mask_t, new_port uint32, behavior Exception_behavior_t, new_flavor Thread_state_flavor_t) (Kern_return_t, error) {
	if _task_set_exception_portsSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("task_set_exception_ports", "10.0", _task_set_exception_portsErr)
	}
	_r1 := appleffi.Call5(_task_set_exception_portsSymbol, uintptr(task), uintptr(exception_mask), uintptr(new_port), uintptr(behavior), uintptr(new_flavor))
	return Kern_return_t(_r1), nil
}

// Task_set_exception_ports.
//
// It panics if task_set_exception_ports is unavailable at run time;
// use [TryTask_set_exception_ports] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1538049-task_set_exception_ports
func Task_set_exception_ports(task Task_t, exception_mask Exception_mask_t, new_port uint32, behavior Exception_behavior_t, new_flavor Thread_state_flavor_t) Kern_return_t {
	result, callErr := TryTask_set_exception_ports(task, exception_mask, new_port, behavior, new_flavor)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _task_set_infoSymbol uintptr
var _task_set_infoErr error

// TryTask_set_info is like [Task_set_info] but returns an error
// instead of panicking if task_set_info is unavailable at run time.
func TryTask_set_info(target_task Task_t, flavor Task_flavor_t, task_info_in Task_info_t, task_info_inCnt Mach_msg_type_number_t) (Kern_return_t, error) {
	if _task_set_infoSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("task_set_info", "10.0", _task_set_infoErr)
	}
	_r1 := appleffi.Call4(_task_set_infoSymbol, uintptr(target_task), uintptr(flavor), uintptr(unsafe.Pointer(task_info_in)), uintptr(task_info_inCnt))
	return Kern_return_t(_r1), nil
}

// Task_set_info.
//
// It panics if task_set_info is unavailable at run time;
// use [TryTask_set_info] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1537704-task_set_info
func Task_set_info(target_task Task_t, flavor Task_flavor_t, task_info_in Task_info_t, task_info_inCnt Mach_msg_type_number_t) Kern_return_t {
	result, callErr := TryTask_set_info(target_task, flavor, task_info_in, task_info_inCnt)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _task_set_mach_voucherSymbol uintptr
var _task_set_mach_voucherErr error

// TryTask_set_mach_voucher is like [Task_set_mach_voucher] but returns an error
// instead of panicking if task_set_mach_voucher is unavailable at run time.
func TryTask_set_mach_voucher(task Task_t, voucher Ipc_voucher_t) (Kern_return_t, error) {
	if _task_set_mach_voucherSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("task_set_mach_voucher", "10.10", _task_set_mach_voucherErr)
	}
	_r1 := appleffi.Call2(_task_set_mach_voucherSymbol, uintptr(task), uintptr(voucher))
	return Kern_return_t(_r1), nil
}

// Task_set_mach_voucher.
//
// It panics if task_set_mach_voucher is unavailable at run time;
// use [TryTask_set_mach_voucher] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1538121-task_set_mach_voucher
func Task_set_mach_voucher(task Task_t, voucher Ipc_voucher_t) Kern_return_t {
	result, callErr := TryTask_set_mach_voucher(task, voucher)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _task_set_phys_footprint_limitSymbol uintptr
var _task_set_phys_footprint_limitErr error

// TryTask_set_phys_footprint_limit is like [Task_set_phys_footprint_limit] but returns an error
// instead of panicking if task_set_phys_footprint_limit is unavailable at run time.
func TryTask_set_phys_footprint_limit(task Task_t, new_limit int32, old_limit *int32) (Kern_return_t, error) {
	if _task_set_phys_footprint_limitSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("task_set_phys_footprint_limit", "10.9", _task_set_phys_footprint_limitErr)
	}
	_r1 := appleffi.Call3(_task_set_phys_footprint_limitSymbol, uintptr(task), uintptr(new_limit), uintptr(unsafe.Pointer(old_limit)))
	return Kern_return_t(_r1), nil
}

// Task_set_phys_footprint_limit.
//
// It panics if task_set_phys_footprint_limit is unavailable at run time;
// use [TryTask_set_phys_footprint_limit] to get an error instead.
//
// Introduced in macOS 10.9.
//
// See: https://developer.apple.com/documentation/kernel/1538131-task_set_phys_footprint_limit
func Task_set_phys_footprint_limit(task Task_t, new_limit int32, old_limit *int32) Kern_return_t {
	result, callErr := TryTask_set_phys_footprint_limit(task, new_limit, old_limit)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _task_set_policySymbol uintptr
var _task_set_policyErr error

// TryTask_set_policy is like [Task_set_policy] but returns an error
// instead of panicking if task_set_policy is unavailable at run time.
func TryTask_set_policy(task Task_t, pset Processor_set_t, policy Policy_t, base Policy_base_t, baseCnt Mach_msg_type_number_t, limit Policy_limit_t, limitCnt Mach_msg_type_number_t, change Boolean_t) (Kern_return_t, error) {
	if _task_set_policySymbol == 0 {
		return *new(Kern_return_t), symbolCallError("task_set_policy", "10.0", _task_set_policyErr)
	}
	_r1 := appleffi.Call8(_task_set_policySymbol, uintptr(task), uintptr(pset), uintptr(policy), uintptr(unsafe.Pointer(base)), uintptr(baseCnt), uintptr(unsafe.Pointer(limit)), uintptr(limitCnt), uintptr(change))
	return Kern_return_t(_r1), nil
}

// Task_set_policy.
//
// It panics if task_set_policy is unavailable at run time;
// use [TryTask_set_policy] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1537717-task_set_policy
func Task_set_policy(task Task_t, pset Processor_set_t, policy Policy_t, base Policy_base_t, baseCnt Mach_msg_type_number_t, limit Policy_limit_t, limitCnt Mach_msg_type_number_t, change Boolean_t) Kern_return_t {
	result, callErr := TryTask_set_policy(task, pset, policy, base, baseCnt, limit, limitCnt, change)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _task_set_port_spaceSymbol uintptr
var _task_set_port_spaceErr error

// TryTask_set_port_space is like [Task_set_port_space] but returns an error
// instead of panicking if task_set_port_space is unavailable at run time.
func TryTask_set_port_space(task Ipc_space_t, table_entries int32) (Kern_return_t, error) {
	if _task_set_port_spaceSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("task_set_port_space", "10.0", _task_set_port_spaceErr)
	}
	_r1 := appleffi.Call2(_task_set_port_spaceSymbol, uintptr(task), uintptr(table_entries))
	return Kern_return_t(_r1), nil
}

// Task_set_port_space.
//
// It panics if task_set_port_space is unavailable at run time;
// use [TryTask_set_port_space] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1578836-task_set_port_space
func Task_set_port_space(task Ipc_space_t, table_entries int32) Kern_return_t {
	result, callErr := TryTask_set_port_space(task, table_entries)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _task_set_ras_pcSymbol uintptr
var _task_set_ras_pcErr error

// TryTask_set_ras_pc is like [Task_set_ras_pc] but returns an error
// instead of panicking if task_set_ras_pc is unavailable at run time.
func TryTask_set_ras_pc(target_task Task_t, basepc Vm_address_t, boundspc Vm_address_t) (Kern_return_t, error) {
	if _task_set_ras_pcSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("task_set_ras_pc", "10.0", _task_set_ras_pcErr)
	}
	_r1 := appleffi.Call3(_task_set_ras_pcSymbol, uintptr(target_task), uintptr(basepc), uintptr(boundspc))
	return Kern_return_t(_r1), nil
}

// Task_set_ras_pc.
//
// It panics if task_set_ras_pc is unavailable at run time;
// use [TryTask_set_ras_pc] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1537742-task_set_ras_pc
func Task_set_ras_pc(target_task Task_t, basepc Vm_address_t, boundspc Vm_address_t) Kern_return_t {
	result, callErr := TryTask_set_ras_pc(target_task, basepc, boundspc)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _task_set_special_portSymbol uintptr
var _task_set_special_portErr error

// TryTask_set_special_port is like [Task_set_special_port] but returns an error
// instead of panicking if task_set_special_port is unavailable at run time.
func TryTask_set_special_port(task Task_t, which_port int32, special_port uint32) (Kern_return_t, error) {
	if _task_set_special_portSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("task_set_special_port", "10.0", _task_set_special_portErr)
	}
	_r1 := appleffi.Call3(_task_set_special_portSymbol, uintptr(task), uintptr(which_port), uintptr(special_port))
	return Kern_return_t(_r1), nil
}

// Task_set_special_port.
//
// It panics if task_set_special_port is unavailable at run time;
// use [TryTask_set_special_port] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1537676-task_set_special_port
func Task_set_special_port(task Task_t, which_port int32, special_port uint32) Kern_return_t {
	result, callErr := TryTask_set_special_port(task, which_port, special_port)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _task_set_stateSymbol uintptr
var _task_set_stateErr error

// TryTask_set_state is like [Task_set_state] but returns an error
// instead of panicking if task_set_state is unavailable at run time.
func TryTask_set_state(task Task_t, flavor Thread_state_flavor_t, new_state Thread_state_t, new_stateCnt Mach_msg_type_number_t) (Kern_return_t, error) {
	if _task_set_stateSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("task_set_state", "10.6", _task_set_stateErr)
	}
	_r1 := appleffi.Call4(_task_set_stateSymbol, uintptr(task), uintptr(flavor), uintptr(unsafe.Pointer(new_state)), uintptr(new_stateCnt))
	return Kern_return_t(_r1), nil
}

// Task_set_state.
//
// It panics if task_set_state is unavailable at run time;
// use [TryTask_set_state] to get an error instead.
//
// Introduced in macOS 10.6.
//
// See: https://developer.apple.com/documentation/kernel/1537962-task_set_state
func Task_set_state(task Task_t, flavor Thread_state_flavor_t, new_state Thread_state_t, new_stateCnt Mach_msg_type_number_t) Kern_return_t {
	result, callErr := TryTask_set_state(task, flavor, new_state, new_stateCnt)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _task_suspendSymbol uintptr
var _task_suspendErr error

// TryTask_suspend is like [Task_suspend] but returns an error
// instead of panicking if task_suspend is unavailable at run time.
func TryTask_suspend(target_task Task_read_t) (Kern_return_t, error) {
	if _task_suspendSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("task_suspend", "10.0", _task_suspendErr)
	}
	_r1 := appleffi.Call1(_task_suspendSymbol, uintptr(target_task))
	return Kern_return_t(_r1), nil
}

// Task_suspend.
//
// It panics if task_suspend is unavailable at run time;
// use [TryTask_suspend] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1538100-task_suspend
func Task_suspend(target_task Task_read_t) Kern_return_t {
	result, callErr := TryTask_suspend(target_task)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _task_suspend2Symbol uintptr
var _task_suspend2Err error

// TryTask_suspend2 is like [Task_suspend2] but returns an error
// instead of panicking if task_suspend2 is unavailable at run time.
func TryTask_suspend2(target_task Task_read_t, suspend_token *Task_suspension_token_t) (Kern_return_t, error) {
	if _task_suspend2Symbol == 0 {
		return *new(Kern_return_t), symbolCallError("task_suspend2", "10.9", _task_suspend2Err)
	}
	_r1 := appleffi.Call2(_task_suspend2Symbol, uintptr(target_task), uintptr(unsafe.Pointer(suspend_token)))
	return Kern_return_t(_r1), nil
}

// Task_suspend2.
//
// It panics if task_suspend2 is unavailable at run time;
// use [TryTask_suspend2] to get an error instead.
//
// Introduced in macOS 10.9.
//
// See: https://developer.apple.com/documentation/kernel/1538207-task_suspend2
func Task_suspend2(target_task Task_read_t, suspend_token *Task_suspension_token_t) Kern_return_t {
	result, callErr := TryTask_suspend2(target_task, suspend_token)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _task_swap_exception_portsSymbol uintptr
var _task_swap_exception_portsErr error

// TryTask_swap_exception_ports is like [Task_swap_exception_ports] but returns an error
// instead of panicking if task_swap_exception_ports is unavailable at run time.
func TryTask_swap_exception_ports(task Task_t, exception_mask Exception_mask_t, new_port uint32, behavior Exception_behavior_t, new_flavor Thread_state_flavor_t, masks Exception_mask_array_t, masksCnt *Mach_msg_type_number_t, old_handlers Exception_handler_array_t, old_behaviors Exception_behavior_array_t, old_flavors Exception_flavor_array_t) (Kern_return_t, error) {
	if _task_swap_exception_portsSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("task_swap_exception_ports", "10.0", _task_swap_exception_portsErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	var _pinner runtime.Pinner
	defer _pinner.Unpin()
	if masks != nil {
		_pinner.Pin(masks)
	}
	if masksCnt != nil {
		_pinner.Pin(masksCnt)
	}
	if old_handlers != nil {
		_pinner.Pin(old_handlers)
	}
	if old_behaviors != nil {
		_pinner.Pin(old_behaviors)
	}
	if old_flavors != nil {
		_pinner.Pin(old_flavors)
	}
	_args[0] = uintptr(task)
	_args[1] = uintptr(exception_mask)
	_args[2] = uintptr(new_port)
	_args[3] = uintptr(behavior)
	_args[4] = uintptr(new_flavor)
	_args[5] = uintptr(unsafe.Pointer(masks))
	_args[6] = uintptr(unsafe.Pointer(masksCnt))
	_args[7] = uintptr(unsafe.Pointer(old_handlers))
	_args[8] = uintptr(unsafe.Pointer(old_behaviors))
	_args[9] = uintptr(unsafe.Pointer(old_flavors))
	_r1, _, _ := appleffi.Call(_task_swap_exception_portsSymbol, 10, &_args, 0)
	return Kern_return_t(_r1), nil
}

// Task_swap_exception_ports.
//
// It panics if task_swap_exception_ports is unavailable at run time;
// use [TryTask_swap_exception_ports] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1537854-task_swap_exception_ports
func Task_swap_exception_ports(task Task_t, exception_mask Exception_mask_t, new_port uint32, behavior Exception_behavior_t, new_flavor Thread_state_flavor_t, masks Exception_mask_array_t, masksCnt *Mach_msg_type_number_t, old_handlers Exception_handler_array_t, old_behaviors Exception_behavior_array_t, old_flavors Exception_flavor_array_t) Kern_return_t {
	result, callErr := TryTask_swap_exception_ports(task, exception_mask, new_port, behavior, new_flavor, masks, masksCnt, old_handlers, old_behaviors, old_flavors)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _task_swap_mach_voucherSymbol uintptr
var _task_swap_mach_voucherErr error

// TryTask_swap_mach_voucher is like [Task_swap_mach_voucher] but returns an error
// instead of panicking if task_swap_mach_voucher is unavailable at run time.
func TryTask_swap_mach_voucher(task Task_t, new_voucher Ipc_voucher_t, old_voucher *Ipc_voucher_t) (Kern_return_t, error) {
	if _task_swap_mach_voucherSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("task_swap_mach_voucher", "10.10", _task_swap_mach_voucherErr)
	}
	_r1 := appleffi.Call3(_task_swap_mach_voucherSymbol, uintptr(task), uintptr(new_voucher), uintptr(unsafe.Pointer(old_voucher)))
	return Kern_return_t(_r1), nil
}

// Task_swap_mach_voucher.
//
// It panics if task_swap_mach_voucher is unavailable at run time;
// use [TryTask_swap_mach_voucher] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1537722-task_swap_mach_voucher
func Task_swap_mach_voucher(task Task_t, new_voucher Ipc_voucher_t, old_voucher *Ipc_voucher_t) Kern_return_t {
	result, callErr := TryTask_swap_mach_voucher(task, new_voucher, old_voucher)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _task_terminateSymbol uintptr
var _task_terminateErr error

// TryTask_terminate is like [Task_terminate] but returns an error
// instead of panicking if task_terminate is unavailable at run time.
func TryTask_terminate(target_task Task_t) (Kern_return_t, error) {
	if _task_terminateSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("task_terminate", "10.0", _task_terminateErr)
	}
	_r1 := appleffi.Call1(_task_terminateSymbol, uintptr(target_task))
	return Kern_return_t(_r1), nil
}

// Task_terminate.
//
// It panics if task_terminate is unavailable at run time;
// use [TryTask_terminate] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1537817-task_terminate
func Task_terminate(target_task Task_t) Kern_return_t {
	result, callErr := TryTask_terminate(target_task)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _task_test_async_upcall_propagationSymbol uintptr
var _task_test_async_upcall_propagationErr error

// TryTask_test_async_upcall_propagation is like [Task_test_async_upcall_propagation] but returns an error
// instead of panicking if task_test_async_upcall_propagation is unavailable at run time.
func TryTask_test_async_upcall_propagation(task Task_t, port uint32, qos int32, iotier int32) (Kern_return_t, error) {
	if _task_test_async_upcall_propagationSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("task_test_async_upcall_propagation", "12.3", _task_test_async_upcall_propagationErr)
	}
	_r1 := appleffi.Call4(_task_test_async_upcall_propagationSymbol, uintptr(task), uintptr(port), uintptr(qos), uintptr(iotier))
	return Kern_return_t(_r1), nil
}

// Task_test_async_upcall_propagation.
//
// It panics if task_test_async_upcall_propagation is unavailable at run time;
// use [TryTask_test_async_upcall_propagation] to get an error instead.
//
// Introduced in macOS 12.3.
//
// See: https://developer.apple.com/documentation/kernel/3917694-task_test_async_upcall_propagati
func Task_test_async_upcall_propagation(task Task_t, port uint32, qos int32, iotier int32) Kern_return_t {
	result, callErr := TryTask_test_async_upcall_propagation(task, port, qos, iotier)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _task_test_sync_upcallSymbol uintptr
var _task_test_sync_upcallErr error

// TryTask_test_sync_upcall is like [Task_test_sync_upcall] but returns an error
// instead of panicking if task_test_sync_upcall is unavailable at run time.
func TryTask_test_sync_upcall(task Task_t, port uint32) (Kern_return_t, error) {
	if _task_test_sync_upcallSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("task_test_sync_upcall", "12.0", _task_test_sync_upcallErr)
	}
	_r1 := appleffi.Call2(_task_test_sync_upcallSymbol, uintptr(task), uintptr(port))
	return Kern_return_t(_r1), nil
}

// Task_test_sync_upcall.
//
// It panics if task_test_sync_upcall is unavailable at run time;
// use [TryTask_test_sync_upcall] to get an error instead.
//
// Introduced in macOS 12.0.
//
// See: https://developer.apple.com/documentation/kernel/3753679-task_test_sync_upcall
func Task_test_sync_upcall(task Task_t, port uint32) Kern_return_t {
	result, callErr := TryTask_test_sync_upcall(task, port)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _task_threadsSymbol uintptr
var _task_threadsErr error

// TryTask_threads is like [Task_threads] but returns an error
// instead of panicking if task_threads is unavailable at run time.
func TryTask_threads(target_task Task_inspect_t, act_list *Thread_act_array_t, act_listCnt *Mach_msg_type_number_t) (Kern_return_t, error) {
	if _task_threadsSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("task_threads", "10.0", _task_threadsErr)
	}
	_r1 := appleffi.Call3(_task_threadsSymbol, uintptr(target_task), uintptr(unsafe.Pointer(act_list)), uintptr(unsafe.Pointer(act_listCnt)))
	return Kern_return_t(_r1), nil
}

// Task_threads.
//
// It panics if task_threads is unavailable at run time;
// use [TryTask_threads] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1537751-task_threads
func Task_threads(target_task Task_inspect_t, act_list *Thread_act_array_t, act_listCnt *Mach_msg_type_number_t) Kern_return_t {
	result, callErr := TryTask_threads(target_task, act_list, act_listCnt)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _task_unregister_dyld_image_infosSymbol uintptr
var _task_unregister_dyld_image_infosErr error

// TryTask_unregister_dyld_image_infos is like [Task_unregister_dyld_image_infos] but returns an error
// instead of panicking if task_unregister_dyld_image_infos is unavailable at run time.
func TryTask_unregister_dyld_image_infos(task Task_t, dyld_images Dyld_kernel_image_info_array_t, dyld_imagesCnt Mach_msg_type_number_t) (Kern_return_t, error) {
	if _task_unregister_dyld_image_infosSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("task_unregister_dyld_image_infos", "10.12", _task_unregister_dyld_image_infosErr)
	}
	_r1 := appleffi.Call3(_task_unregister_dyld_image_infosSymbol, uintptr(task), uintptr(unsafe.Pointer(dyld_images)), uintptr(dyld_imagesCnt))
	return Kern_return_t(_r1), nil
}

// Task_unregister_dyld_image_infos.
//
// It panics if task_unregister_dyld_image_infos is unavailable at run time;
// use [TryTask_unregister_dyld_image_infos] to get an error instead.
//
// Introduced in macOS 10.12.
//
// See: https://developer.apple.com/documentation/kernel/1646587-task_unregister_dyld_image_infos
func Task_unregister_dyld_image_infos(task Task_t, dyld_images Dyld_kernel_image_info_array_t, dyld_imagesCnt Mach_msg_type_number_t) Kern_return_t {
	result, callErr := TryTask_unregister_dyld_image_infos(task, dyld_images, dyld_imagesCnt)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _task_zone_infoSymbol uintptr
var _task_zone_infoErr error

// TryTask_zone_info is like [Task_zone_info] but returns an error
// instead of panicking if task_zone_info is unavailable at run time.
func TryTask_zone_info(target_task Task_inspect_t, names *Mach_zone_name_array_t, namesCnt *Mach_msg_type_number_t, info *Task_zone_info_array_t, infoCnt *Mach_msg_type_number_t) (Kern_return_t, error) {
	if _task_zone_infoSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("task_zone_info", "10.7", _task_zone_infoErr)
	}
	_r1 := appleffi.Call5(_task_zone_infoSymbol, uintptr(target_task), uintptr(unsafe.Pointer(names)), uintptr(unsafe.Pointer(namesCnt)), uintptr(unsafe.Pointer(info)), uintptr(unsafe.Pointer(infoCnt)))
	return Kern_return_t(_r1), nil
}

// Task_zone_info.
//
// It panics if task_zone_info is unavailable at run time;
// use [TryTask_zone_info] to get an error instead.
//
// Introduced in macOS 10.7.
//
// See: https://developer.apple.com/documentation/kernel/1537645-task_zone_info
func Task_zone_info(target_task Task_inspect_t, names *Mach_zone_name_array_t, namesCnt *Mach_msg_type_number_t, info *Task_zone_info_array_t, infoCnt *Mach_msg_type_number_t) Kern_return_t {
	result, callErr := TryTask_zone_info(target_task, names, namesCnt, info, infoCnt)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _tgammaSymbol uintptr
var _tgammaErr error

// TryTgamma is like [Tgamma] but returns an error
// instead of panicking if tgamma is unavailable at run time.
func TryTgamma(arg0 float64) (float64, error) {
	if _tgammaSymbol == 0 {
		return 0.0, symbolCallError("tgamma", "10.10", _tgammaErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float64bits(arg0))
	_, _rf1 := appleffi.CallFloat(_tgammaSymbol, 1, &_args, 0x1)
	return math.Float64frombits(uint64(_rf1)), nil
}

// Tgamma.
//
// It panics if tgamma is unavailable at run time;
// use [TryTgamma] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557229-tgamma
func Tgamma(arg0 float64) float64 {
	result, callErr := TryTgamma(arg0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _tgammafSymbol uintptr
var _tgammafErr error

// TryTgammaf is like [Tgammaf] but returns an error
// instead of panicking if tgammaf is unavailable at run time.
func TryTgammaf(arg0 float32) (float32, error) {
	if _tgammafSymbol == 0 {
		return 0.0, symbolCallError("tgammaf", "10.10", _tgammafErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float32bits(arg0))
	_, _rf1 := appleffi.CallFloat(_tgammafSymbol, 1, &_args, 0x1)
	return math.Float32frombits(uint32(_rf1)), nil
}

// Tgammaf.
//
// It panics if tgammaf is unavailable at run time;
// use [TryTgammaf] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557191-tgammaf
func Tgammaf(arg0 float32) float32 {
	result, callErr := TryTgammaf(arg0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _tgammalSymbol uintptr
var _tgammalErr error

// TryTgammal is like [Tgammal] but returns an error
// instead of panicking if tgammal is unavailable at run time.
func TryTgammal(arg0 float64) (float64, error) {
	if _tgammalSymbol == 0 {
		return 0.0, symbolCallError("tgammal", "10.10", _tgammalErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float64bits(arg0))
	_, _rf1 := appleffi.CallFloat(_tgammalSymbol, 1, &_args, 0x1)
	return math.Float64frombits(uint64(_rf1)), nil
}

// Tgammal.
//
// It panics if tgammal is unavailable at run time;
// use [TryTgammal] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557205-tgammal
func Tgammal(arg0 float64) float64 {
	result, callErr := TryTgammal(arg0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _thread_abortSymbol uintptr
var _thread_abortErr error

// TryThread_abort is like [Thread_abort] but returns an error
// instead of panicking if thread_abort is unavailable at run time.
func TryThread_abort(target_act Thread_act_t) (Kern_return_t, error) {
	if _thread_abortSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("thread_abort", "10.0", _thread_abortErr)
	}
	_r1 := appleffi.Call1(_thread_abortSymbol, uintptr(target_act))
	return Kern_return_t(_r1), nil
}

// Thread_abort.
//
// It panics if thread_abort is unavailable at run time;
// use [TryThread_abort] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1418578-thread_abort
func Thread_abort(target_act Thread_act_t) Kern_return_t {
	result, callErr := TryThread_abort(target_act)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _thread_abort_safelySymbol uintptr
var _thread_abort_safelyErr error

// TryThread_abort_safely is like [Thread_abort_safely] but returns an error
// instead of panicking if thread_abort_safely is unavailable at run time.
func TryThread_abort_safely(target_act Thread_act_t) (Kern_return_t, error) {
	if _thread_abort_safelySymbol == 0 {
		return *new(Kern_return_t), symbolCallError("thread_abort_safely", "10.0", _thread_abort_safelyErr)
	}
	_r1 := appleffi.Call1(_thread_abort_safelySymbol, uintptr(target_act))
	return Kern_return_t(_r1), nil
}

// Thread_abort_safely.
//
// It panics if thread_abort_safely is unavailable at run time;
// use [TryThread_abort_safely] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1418913-thread_abort_safely
func Thread_abort_safely(target_act Thread_act_t) Kern_return_t {
	result, callErr := TryThread_abort_safely(target_act)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _thread_adopt_exception_handlerSymbol uintptr
var _thread_adopt_exception_handlerErr error

// TryThread_adopt_exception_handler is like [Thread_adopt_exception_handler] but returns an error
// instead of panicking if thread_adopt_exception_handler is unavailable at run time.
func TryThread_adopt_exception_handler(thread Thread_t, exc_port uint32, exc_mask Exception_mask_t, behavior_mask Exception_behavior_t, flavor_mask Thread_state_flavor_t) (Kern_return_t, error) {
	if _thread_adopt_exception_handlerSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("thread_adopt_exception_handler", "15.0", _thread_adopt_exception_handlerErr)
	}
	_r1 := appleffi.Call5(_thread_adopt_exception_handlerSymbol, uintptr(thread), uintptr(exc_port), uintptr(exc_mask), uintptr(behavior_mask), uintptr(flavor_mask))
	return Kern_return_t(_r1), nil
}

// Thread_adopt_exception_handler.
//
// It panics if thread_adopt_exception_handler is unavailable at run time;
// use [TryThread_adopt_exception_handler] to get an error instead.
//
// Introduced in macOS 15.0.
//
// See: https://developer.apple.com/documentation/kernel/4360032-thread_adopt_exception_handler
func Thread_adopt_exception_handler(thread Thread_t, exc_port uint32, exc_mask Exception_mask_t, behavior_mask Exception_behavior_t, flavor_mask Thread_state_flavor_t) Kern_return_t {
	result, callErr := TryThread_adopt_exception_handler(thread, exc_port, exc_mask, behavior_mask, flavor_mask)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _thread_assignSymbol uintptr
var _thread_assignErr error

// TryThread_assign is like [Thread_assign] but returns an error
// instead of panicking if thread_assign is unavailable at run time.
func TryThread_assign(thread Thread_act_t, new_set Processor_set_t) (Kern_return_t, error) {
	if _thread_assignSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("thread_assign", "10.0", _thread_assignErr)
	}
	_r1 := appleffi.Call2(_thread_assignSymbol, uintptr(thread), uintptr(new_set))
	return Kern_return_t(_r1), nil
}

// Thread_assign.
//
// It panics if thread_assign is unavailable at run time;
// use [TryThread_assign] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1418581-thread_assign
func Thread_assign(thread Thread_act_t, new_set Processor_set_t) Kern_return_t {
	result, callErr := TryThread_assign(thread, new_set)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _thread_assign_defaultSymbol uintptr
var _thread_assign_defaultErr error

// TryThread_assign_default is like [Thread_assign_default] but returns an error
// instead of panicking if thread_assign_default is unavailable at run time.
func TryThread_assign_default(thread Thread_act_t) (Kern_return_t, error) {
	if _thread_assign_defaultSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("thread_assign_default", "10.0", _thread_assign_defaultErr)
	}
	_r1 := appleffi.Call1(_thread_assign_defaultSymbol, uintptr(thread))
	return Kern_return_t(_r1), nil
}

// Thread_assign_default.
//
// It panics if thread_assign_default is unavailable at run time;
// use [TryThread_assign_default] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1418700-thread_assign_default
func Thread_assign_default(thread Thread_act_t) Kern_return_t {
	result, callErr := TryThread_assign_default(thread)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _thread_convert_thread_stateSymbol uintptr
var _thread_convert_thread_stateErr error

// TryThread_convert_thread_state is like [Thread_convert_thread_state] but returns an error
// instead of panicking if thread_convert_thread_state is unavailable at run time.
func TryThread_convert_thread_state(thread Thread_act_t, direction int32, flavor Thread_state_flavor_t, in_state Thread_state_t, in_stateCnt Mach_msg_type_number_t, out_state Thread_state_t, out_stateCnt *Mach_msg_type_number_t) (Kern_return_t, error) {
	if _thread_convert_thread_stateSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("thread_convert_thread_state", "11.0", _thread_convert_thread_stateErr)
	}
	_r1 := appleffi.Call7(_thread_convert_thread_stateSymbol, uintptr(thread), uintptr(direction), uintptr(flavor), uintptr(unsafe.Pointer(in_state)), uintptr(in_stateCnt), uintptr(unsafe.Pointer(out_state)), uintptr(unsafe.Pointer(out_stateCnt)))
	return Kern_return_t(_r1), nil
}

// Thread_convert_thread_state.
//
// It panics if thread_convert_thread_state is unavailable at run time;
// use [TryThread_convert_thread_state] to get an error instead.
//
// Introduced in macOS 11.0.
//
// See: https://developer.apple.com/documentation/kernel/3553733-thread_convert_thread_state
func Thread_convert_thread_state(thread Thread_act_t, direction int32, flavor Thread_state_flavor_t, in_state Thread_state_t, in_stateCnt Mach_msg_type_number_t, out_state Thread_state_t, out_stateCnt *Mach_msg_type_number_t) Kern_return_t {
	result, callErr := TryThread_convert_thread_state(thread, direction, flavor, in_state, in_stateCnt, out_state, out_stateCnt)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _thread_createSymbol uintptr
var _thread_createErr error

// TryThread_create is like [Thread_create] but returns an error
// instead of panicking if thread_create is unavailable at run time.
func TryThread_create(parent_task Task_t, child_act *Thread_act_t) (Kern_return_t, error) {
	if _thread_createSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("thread_create", "10.0", _thread_createErr)
	}
	_r1 := appleffi.Call2(_thread_createSymbol, uintptr(parent_task), uintptr(unsafe.Pointer(child_act)))
	return Kern_return_t(_r1), nil
}

// Thread_create.
//
// It panics if thread_create is unavailable at run time;
// use [TryThread_create] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1538152-thread_create
func Thread_create(parent_task Task_t, child_act *Thread_act_t) Kern_return_t {
	result, callErr := TryThread_create(parent_task, child_act)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _thread_create_runningSymbol uintptr
var _thread_create_runningErr error

// TryThread_create_running is like [Thread_create_running] but returns an error
// instead of panicking if thread_create_running is unavailable at run time.
func TryThread_create_running(parent_task Task_t, flavor Thread_state_flavor_t, new_state Thread_state_t, new_stateCnt Mach_msg_type_number_t, child_act *Thread_act_t) (Kern_return_t, error) {
	if _thread_create_runningSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("thread_create_running", "10.0", _thread_create_runningErr)
	}
	_r1 := appleffi.Call5(_thread_create_runningSymbol, uintptr(parent_task), uintptr(flavor), uintptr(unsafe.Pointer(new_state)), uintptr(new_stateCnt), uintptr(unsafe.Pointer(child_act)))
	return Kern_return_t(_r1), nil
}

// Thread_create_running.
//
// It panics if thread_create_running is unavailable at run time;
// use [TryThread_create_running] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1537886-thread_create_running
func Thread_create_running(parent_task Task_t, flavor Thread_state_flavor_t, new_state Thread_state_t, new_stateCnt Mach_msg_type_number_t, child_act *Thread_act_t) Kern_return_t {
	result, callErr := TryThread_create_running(parent_task, flavor, new_state, new_stateCnt, child_act)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _thread_depress_abortSymbol uintptr
var _thread_depress_abortErr error

// TryThread_depress_abort is like [Thread_depress_abort] but returns an error
// instead of panicking if thread_depress_abort is unavailable at run time.
func TryThread_depress_abort(thread Thread_act_t) (Kern_return_t, error) {
	if _thread_depress_abortSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("thread_depress_abort", "10.0", _thread_depress_abortErr)
	}
	_r1 := appleffi.Call1(_thread_depress_abortSymbol, uintptr(thread))
	return Kern_return_t(_r1), nil
}

// Thread_depress_abort.
//
// It panics if thread_depress_abort is unavailable at run time;
// use [TryThread_depress_abort] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1418712-thread_depress_abort
func Thread_depress_abort(thread Thread_act_t) Kern_return_t {
	result, callErr := TryThread_depress_abort(thread)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _thread_get_assignmentSymbol uintptr
var _thread_get_assignmentErr error

// TryThread_get_assignment is like [Thread_get_assignment] but returns an error
// instead of panicking if thread_get_assignment is unavailable at run time.
func TryThread_get_assignment(thread Thread_inspect_t, assigned_set *Processor_set_name_t) (Kern_return_t, error) {
	if _thread_get_assignmentSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("thread_get_assignment", "10.0", _thread_get_assignmentErr)
	}
	_r1 := appleffi.Call2(_thread_get_assignmentSymbol, uintptr(thread), uintptr(unsafe.Pointer(assigned_set)))
	return Kern_return_t(_r1), nil
}

// Thread_get_assignment.
//
// It panics if thread_get_assignment is unavailable at run time;
// use [TryThread_get_assignment] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1418698-thread_get_assignment
func Thread_get_assignment(thread Thread_inspect_t, assigned_set *Processor_set_name_t) Kern_return_t {
	result, callErr := TryThread_get_assignment(thread, assigned_set)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _thread_get_exception_portsSymbol uintptr
var _thread_get_exception_portsErr error

// TryThread_get_exception_ports is like [Thread_get_exception_ports] but returns an error
// instead of panicking if thread_get_exception_ports is unavailable at run time.
func TryThread_get_exception_ports(thread Thread_act_t, exception_mask Exception_mask_t, masks Exception_mask_array_t, masksCnt *Mach_msg_type_number_t, old_handlers Exception_handler_array_t, old_behaviors Exception_behavior_array_t, old_flavors Exception_flavor_array_t) (Kern_return_t, error) {
	if _thread_get_exception_portsSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("thread_get_exception_ports", "10.0", _thread_get_exception_portsErr)
	}
	_r1 := appleffi.Call7(_thread_get_exception_portsSymbol, uintptr(thread), uintptr(exception_mask), uintptr(unsafe.Pointer(masks)), uintptr(unsafe.Pointer(masksCnt)), uintptr(unsafe.Pointer(old_handlers)), uintptr(unsafe.Pointer(old_behaviors)), uintptr(unsafe.Pointer(old_flavors)))
	return Kern_return_t(_r1), nil
}

// Thread_get_exception_ports.
//
// It panics if thread_get_exception_ports is unavailable at run time;
// use [TryThread_get_exception_ports] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1418945-thread_get_exception_ports
func Thread_get_exception_ports(thread Thread_act_t, exception_mask Exception_mask_t, masks Exception_mask_array_t, masksCnt *Mach_msg_type_number_t, old_handlers Exception_handler_array_t, old_behaviors Exception_behavior_array_t, old_flavors Exception_flavor_array_t) Kern_return_t {
	result, callErr := TryThread_get_exception_ports(thread, exception_mask, masks, masksCnt, old_handlers, old_behaviors, old_flavors)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _thread_get_exception_ports_infoSymbol uintptr
var _thread_get_exception_ports_infoErr error

// TryThread_get_exception_ports_info is like [Thread_get_exception_ports_info] but returns an error
// instead of panicking if thread_get_exception_ports_info is unavailable at run time.
func TryThread_get_exception_ports_info(port uint32, exception_mask Exception_mask_t, masks Exception_mask_array_t, masksCnt *Mach_msg_type_number_t, old_handlers_info Exception_handler_info_array_t, old_behaviors Exception_behavior_array_t, old_flavors Exception_flavor_array_t) (Kern_return_t, error) {
	if _thread_get_exception_ports_infoSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("thread_get_exception_ports_info", "11.3", _thread_get_exception_ports_infoErr)
	}
	_r1 := appleffi.Call7(_thread_get_exception_ports_infoSymbol, uintptr(port), uintptr(exception_mask), uintptr(unsafe.Pointer(masks)), uintptr(unsafe.Pointer(masksCnt)), uintptr(unsafe.Pointer(old_handlers_info)), uintptr(unsafe.Pointer(old_behaviors)), uintptr(unsafe.Pointer(old_flavors)))
	return Kern_return_t(_r1), nil
}

// Thread_get_exception_ports_info.
//
// It panics if thread_get_exception_ports_info is unavailable at run time;
// use [TryThread_get_exception_ports_info] to get an error instead.
//
// Introduced in macOS 11.3.
//
// See: https://developer.apple.com/documentation/kernel/3727999-thread_get_exception_ports_info
func Thread_get_exception_ports_info(port uint32, exception_mask Exception_mask_t, masks Exception_mask_array_t, masksCnt *Mach_msg_type_number_t, old_handlers_info Exception_handler_info_array_t, old_behaviors Exception_behavior_array_t, old_flavors Exception_flavor_array_t) Kern_return_t {
	result, callErr := TryThread_get_exception_ports_info(port, exception_mask, masks, masksCnt, old_handlers_info, old_behaviors, old_flavors)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _thread_get_mach_voucherSymbol uintptr
var _thread_get_mach_voucherErr error

// TryThread_get_mach_voucher is like [Thread_get_mach_voucher] but returns an error
// instead of panicking if thread_get_mach_voucher is unavailable at run time.
func TryThread_get_mach_voucher(thr_act Thread_read_t, which Mach_voucher_selector_t, voucher *Ipc_voucher_t) (Kern_return_t, error) {
	if _thread_get_mach_voucherSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("thread_get_mach_voucher", "10.10", _thread_get_mach_voucherErr)
	}
	_r1 := appleffi.Call3(_thread_get_mach_voucherSymbol, uintptr(thr_act), uintptr(which), uintptr(unsafe.Pointer(voucher)))
	return Kern_return_t(_r1), nil
}

// Thread_get_mach_voucher.
//
// It panics if thread_get_mach_voucher is unavailable at run time;
// use [TryThread_get_mach_voucher] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1418540-thread_get_mach_voucher
func Thread_get_mach_voucher(thr_act Thread_read_t, which Mach_voucher_selector_t, voucher *Ipc_voucher_t) Kern_return_t {
	result, callErr := TryThread_get_mach_voucher(thr_act, which, voucher)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _thread_get_special_portSymbol uintptr
var _thread_get_special_portErr error

// TryThread_get_special_port is like [Thread_get_special_port] but returns an error
// instead of panicking if thread_get_special_port is unavailable at run time.
func TryThread_get_special_port(thr_act Thread_inspect_t, which_port int32, special_port *uint32) (Kern_return_t, error) {
	if _thread_get_special_portSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("thread_get_special_port", "10.0", _thread_get_special_portErr)
	}
	_r1 := appleffi.Call3(_thread_get_special_portSymbol, uintptr(thr_act), uintptr(which_port), uintptr(unsafe.Pointer(special_port)))
	return Kern_return_t(_r1), nil
}

// Thread_get_special_port.
//
// It panics if thread_get_special_port is unavailable at run time;
// use [TryThread_get_special_port] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1418728-thread_get_special_port
func Thread_get_special_port(thr_act Thread_inspect_t, which_port int32, special_port *uint32) Kern_return_t {
	result, callErr := TryThread_get_special_port(thr_act, which_port, special_port)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _thread_get_stateSymbol uintptr
var _thread_get_stateErr error

// TryThread_get_state is like [Thread_get_state] but returns an error
// instead of panicking if thread_get_state is unavailable at run time.
func TryThread_get_state(target_act Thread_read_t, flavor Thread_state_flavor_t, old_state Thread_state_t, old_stateCnt *Mach_msg_type_number_t) (Kern_return_t, error) {
	if _thread_get_stateSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("thread_get_state", "10.0", _thread_get_stateErr)
	}
	_r1 := appleffi.Call4(_thread_get_stateSymbol, uintptr(target_act), uintptr(flavor), uintptr(unsafe.Pointer(old_state)), uintptr(unsafe.Pointer(old_stateCnt)))
	return Kern_return_t(_r1), nil
}

// Thread_get_state.
//
// It panics if thread_get_state is unavailable at run time;
// use [TryThread_get_state] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1418576-thread_get_state
func Thread_get_state(target_act Thread_read_t, flavor Thread_state_flavor_t, old_state Thread_state_t, old_stateCnt *Mach_msg_type_number_t) Kern_return_t {
	result, callErr := TryThread_get_state(target_act, flavor, old_state, old_stateCnt)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _thread_infoSymbol uintptr
var _thread_infoErr error

// TryThread_info is like [Thread_info] but returns an error
// instead of panicking if thread_info is unavailable at run time.
func TryThread_info(target_act Thread_inspect_t, flavor Thread_flavor_t, thread_info_out Thread_info_t, thread_info_outCnt *Mach_msg_type_number_t) (Kern_return_t, error) {
	if _thread_infoSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("thread_info", "10.0", _thread_infoErr)
	}
	_r1 := appleffi.Call4(_thread_infoSymbol, uintptr(target_act), uintptr(flavor), uintptr(unsafe.Pointer(thread_info_out)), uintptr(unsafe.Pointer(thread_info_outCnt)))
	return Kern_return_t(_r1), nil
}

// Thread_info.
//
// It panics if thread_info is unavailable at run time;
// use [TryThread_info] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1418630-thread_info
func Thread_info(target_act Thread_inspect_t, flavor Thread_flavor_t, thread_info_out Thread_info_t, thread_info_outCnt *Mach_msg_type_number_t) Kern_return_t {
	result, callErr := TryThread_info(target_act, flavor, thread_info_out, thread_info_outCnt)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _thread_policySymbol uintptr
var _thread_policyErr error

// TryThread_policy is like [Thread_policy] but returns an error
// instead of panicking if thread_policy is unavailable at run time.
func TryThread_policy(thr_act Thread_act_t, policy Policy_t, base Policy_base_t, baseCnt Mach_msg_type_number_t, set_limit Boolean_t) (Kern_return_t, error) {
	if _thread_policySymbol == 0 {
		return *new(Kern_return_t), symbolCallError("thread_policy", "10.0", _thread_policyErr)
	}
	_r1 := appleffi.Call5(_thread_policySymbol, uintptr(thr_act), uintptr(policy), uintptr(unsafe.Pointer(base)), uintptr(baseCnt), uintptr(set_limit))
	return Kern_return_t(_r1), nil
}

// Thread_policy.
//
// It panics if thread_policy is unavailable at run time;
// use [TryThread_policy] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1418640-thread_policy
func Thread_policy(thr_act Thread_act_t, policy Policy_t, base Policy_base_t, baseCnt Mach_msg_type_number_t, set_limit Boolean_t) Kern_return_t {
	result, callErr := TryThread_policy(thr_act, policy, base, baseCnt, set_limit)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _thread_policy_getSymbol uintptr
var _thread_policy_getErr error

// TryThread_policy_get is like [Thread_policy_get] but returns an error
// instead of panicking if thread_policy_get is unavailable at run time.
func TryThread_policy_get(thread Thread_inspect_t, flavor Thread_policy_flavor_t, policy_info Thread_policy_t, policy_infoCnt *Mach_msg_type_number_t, get_default *Boolean_t) (Kern_return_t, error) {
	if _thread_policy_getSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("thread_policy_get", "10.0", _thread_policy_getErr)
	}
	_r1 := appleffi.Call5(_thread_policy_getSymbol, uintptr(thread), uintptr(flavor), uintptr(unsafe.Pointer(policy_info)), uintptr(unsafe.Pointer(policy_infoCnt)), uintptr(unsafe.Pointer(get_default)))
	return Kern_return_t(_r1), nil
}

// Thread_policy_get.
//
// It panics if thread_policy_get is unavailable at run time;
// use [TryThread_policy_get] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1418518-thread_policy_get
func Thread_policy_get(thread Thread_inspect_t, flavor Thread_policy_flavor_t, policy_info Thread_policy_t, policy_infoCnt *Mach_msg_type_number_t, get_default *Boolean_t) Kern_return_t {
	result, callErr := TryThread_policy_get(thread, flavor, policy_info, policy_infoCnt, get_default)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _thread_policy_setSymbol uintptr
var _thread_policy_setErr error

// TryThread_policy_set is like [Thread_policy_set] but returns an error
// instead of panicking if thread_policy_set is unavailable at run time.
func TryThread_policy_set(thread Thread_act_t, flavor Thread_policy_flavor_t, policy_info Thread_policy_t, policy_infoCnt Mach_msg_type_number_t) (Kern_return_t, error) {
	if _thread_policy_setSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("thread_policy_set", "10.0", _thread_policy_setErr)
	}
	_r1 := appleffi.Call4(_thread_policy_setSymbol, uintptr(thread), uintptr(flavor), uintptr(unsafe.Pointer(policy_info)), uintptr(policy_infoCnt))
	return Kern_return_t(_r1), nil
}

// Thread_policy_set.
//
// It panics if thread_policy_set is unavailable at run time;
// use [TryThread_policy_set] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1418892-thread_policy_set
func Thread_policy_set(thread Thread_act_t, flavor Thread_policy_flavor_t, policy_info Thread_policy_t, policy_infoCnt Mach_msg_type_number_t) Kern_return_t {
	result, callErr := TryThread_policy_set(thread, flavor, policy_info, policy_infoCnt)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _thread_resumeSymbol uintptr
var _thread_resumeErr error

// TryThread_resume is like [Thread_resume] but returns an error
// instead of panicking if thread_resume is unavailable at run time.
func TryThread_resume(target_act Thread_read_t) (Kern_return_t, error) {
	if _thread_resumeSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("thread_resume", "10.0", _thread_resumeErr)
	}
	_r1 := appleffi.Call1(_thread_resumeSymbol, uintptr(target_act))
	return Kern_return_t(_r1), nil
}

// Thread_resume.
//
// It panics if thread_resume is unavailable at run time;
// use [TryThread_resume] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1418926-thread_resume
func Thread_resume(target_act Thread_read_t) Kern_return_t {
	result, callErr := TryThread_resume(target_act)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _thread_sampleSymbol uintptr
var _thread_sampleErr error

// TryThread_sample is like [Thread_sample] but returns an error
// instead of panicking if thread_sample is unavailable at run time.
func TryThread_sample(thread Thread_act_t, reply uint32) (Kern_return_t, error) {
	if _thread_sampleSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("thread_sample", "10.0", _thread_sampleErr)
	}
	_r1 := appleffi.Call2(_thread_sampleSymbol, uintptr(thread), uintptr(reply))
	return Kern_return_t(_r1), nil
}

// Thread_sample.
//
// It panics if thread_sample is unavailable at run time;
// use [TryThread_sample] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1418814-thread_sample
func Thread_sample(thread Thread_act_t, reply uint32) Kern_return_t {
	result, callErr := TryThread_sample(thread, reply)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _thread_set_exception_portsSymbol uintptr
var _thread_set_exception_portsErr error

// TryThread_set_exception_ports is like [Thread_set_exception_ports] but returns an error
// instead of panicking if thread_set_exception_ports is unavailable at run time.
func TryThread_set_exception_ports(thread Thread_act_t, exception_mask Exception_mask_t, new_port uint32, behavior Exception_behavior_t, new_flavor Thread_state_flavor_t) (Kern_return_t, error) {
	if _thread_set_exception_portsSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("thread_set_exception_ports", "10.0", _thread_set_exception_portsErr)
	}
	_r1 := appleffi.Call5(_thread_set_exception_portsSymbol, uintptr(thread), uintptr(exception_mask), uintptr(new_port), uintptr(behavior), uintptr(new_flavor))
	return Kern_return_t(_r1), nil
}

// Thread_set_exception_ports.
//
// It panics if thread_set_exception_ports is unavailable at run time;
// use [TryThread_set_exception_ports] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1418619-thread_set_exception_ports
func Thread_set_exception_ports(thread Thread_act_t, exception_mask Exception_mask_t, new_port uint32, behavior Exception_behavior_t, new_flavor Thread_state_flavor_t) Kern_return_t {
	result, callErr := TryThread_set_exception_ports(thread, exception_mask, new_port, behavior, new_flavor)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _thread_set_mach_voucherSymbol uintptr
var _thread_set_mach_voucherErr error

// TryThread_set_mach_voucher is like [Thread_set_mach_voucher] but returns an error
// instead of panicking if thread_set_mach_voucher is unavailable at run time.
func TryThread_set_mach_voucher(thr_act Thread_act_t, voucher Ipc_voucher_t) (Kern_return_t, error) {
	if _thread_set_mach_voucherSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("thread_set_mach_voucher", "10.10", _thread_set_mach_voucherErr)
	}
	_r1 := appleffi.Call2(_thread_set_mach_voucherSymbol, uintptr(thr_act), uintptr(voucher))
	return Kern_return_t(_r1), nil
}

// Thread_set_mach_voucher.
//
// It panics if thread_set_mach_voucher is unavailable at run time;
// use [TryThread_set_mach_voucher] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1418834-thread_set_mach_voucher
func Thread_set_mach_voucher(thr_act Thread_act_t, voucher Ipc_voucher_t) Kern_return_t {
	result, callErr := TryThread_set_mach_voucher(thr_act, voucher)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _thread_set_policySymbol uintptr
var _thread_set_policyErr error

// TryThread_set_policy is like [Thread_set_policy] but returns an error
// instead of panicking if thread_set_policy is unavailable at run time.
func TryThread_set_policy(thr_act Thread_act_t, pset Processor_set_t, policy Policy_t, base Policy_base_t, baseCnt Mach_msg_type_number_t, limit Policy_limit_t, limitCnt Mach_msg_type_number_t) (Kern_return_t, error) {
	if _thread_set_policySymbol == 0 {
		return *new(Kern_return_t), symbolCallError("thread_set_policy", "10.0", _thread_set_policyErr)
	}
	_r1 := appleffi.Call7(_thread_set_policySymbol, uintptr(thr_act), uintptr(pset), uintptr(policy), uintptr(unsafe.Pointer(base)), uintptr(baseCnt), uintptr(unsafe.Pointer(limit)), uintptr(limitCnt))
	return Kern_return_t(_r1), nil
}

// Thread_set_policy.
//
// It panics if thread_set_policy is unavailable at run time;
// use [TryThread_set_policy] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1418608-thread_set_policy
func Thread_set_policy(thr_act Thread_act_t, pset Processor_set_t, policy Policy_t, base Policy_base_t, baseCnt Mach_msg_type_number_t, limit Policy_limit_t, limitCnt Mach_msg_type_number_t) Kern_return_t {
	result, callErr := TryThread_set_policy(thr_act, pset, policy, base, baseCnt, limit, limitCnt)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _thread_set_special_portSymbol uintptr
var _thread_set_special_portErr error

// TryThread_set_special_port is like [Thread_set_special_port] but returns an error
// instead of panicking if thread_set_special_port is unavailable at run time.
func TryThread_set_special_port(thr_act Thread_act_t, which_port int32, special_port uint32) (Kern_return_t, error) {
	if _thread_set_special_portSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("thread_set_special_port", "10.0", _thread_set_special_portErr)
	}
	_r1 := appleffi.Call3(_thread_set_special_portSymbol, uintptr(thr_act), uintptr(which_port), uintptr(special_port))
	return Kern_return_t(_r1), nil
}

// Thread_set_special_port.
//
// It panics if thread_set_special_port is unavailable at run time;
// use [TryThread_set_special_port] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1418995-thread_set_special_port
func Thread_set_special_port(thr_act Thread_act_t, which_port int32, special_port uint32) Kern_return_t {
	result, callErr := TryThread_set_special_port(thr_act, which_port, special_port)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _thread_set_stateSymbol uintptr
var _thread_set_stateErr error

// TryThread_set_state is like [Thread_set_state] but returns an error
// instead of panicking if thread_set_state is unavailable at run time.
func TryThread_set_state(target_act Thread_act_t, flavor Thread_state_flavor_t, new_state Thread_state_t, new_stateCnt Mach_msg_type_number_t) (Kern_return_t, error) {
	if _thread_set_stateSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("thread_set_state", "10.0", _thread_set_stateErr)
	}
	_r1 := appleffi.Call4(_thread_set_stateSymbol, uintptr(target_act), uintptr(flavor), uintptr(unsafe.Pointer(new_state)), uintptr(new_stateCnt))
	return Kern_return_t(_r1), nil
}

// Thread_set_state.
//
// It panics if thread_set_state is unavailable at run time;
// use [TryThread_set_state] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1418827-thread_set_state
func Thread_set_state(target_act Thread_act_t, flavor Thread_state_flavor_t, new_state Thread_state_t, new_stateCnt Mach_msg_type_number_t) Kern_return_t {
	result, callErr := TryThread_set_state(target_act, flavor, new_state, new_stateCnt)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _thread_set_x86_64_compatSymbol uintptr
var _thread_set_x86_64_compatErr error

// TryThread_set_x86_64_compat is like [Thread_set_x86_64_compat] but returns an error
// instead of panicking if thread_set_x86_64_compat is unavailable at run time.
func TryThread_set_x86_64_compat(enable uint32) (Kern_return_t, error) {
	if _thread_set_x86_64_compatSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("thread_set_x86_64_compat", "", _thread_set_x86_64_compatErr)
	}
	_r1 := appleffi.Call1(_thread_set_x86_64_compatSymbol, uintptr(enable))
	return Kern_return_t(_r1), nil
}

// Thread_set_x86_64_compat.
//
// It panics if thread_set_x86_64_compat is unavailable at run time;
// use [TryThread_set_x86_64_compat] to get an error instead.
func Thread_set_x86_64_compat(enable uint32) Kern_return_t {
	result, callErr := TryThread_set_x86_64_compat(enable)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _thread_suspendSymbol uintptr
var _thread_suspendErr error

// TryThread_suspend is like [Thread_suspend] but returns an error
// instead of panicking if thread_suspend is unavailable at run time.
func TryThread_suspend(target_act Thread_read_t) (Kern_return_t, error) {
	if _thread_suspendSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("thread_suspend", "10.0", _thread_suspendErr)
	}
	_r1 := appleffi.Call1(_thread_suspendSymbol, uintptr(target_act))
	return Kern_return_t(_r1), nil
}

// Thread_suspend.
//
// It panics if thread_suspend is unavailable at run time;
// use [TryThread_suspend] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1418833-thread_suspend
func Thread_suspend(target_act Thread_read_t) Kern_return_t {
	result, callErr := TryThread_suspend(target_act)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _thread_swap_exception_portsSymbol uintptr
var _thread_swap_exception_portsErr error

// TryThread_swap_exception_ports is like [Thread_swap_exception_ports] but returns an error
// instead of panicking if thread_swap_exception_ports is unavailable at run time.
func TryThread_swap_exception_ports(thread Thread_act_t, exception_mask Exception_mask_t, new_port uint32, behavior Exception_behavior_t, new_flavor Thread_state_flavor_t, masks Exception_mask_array_t, masksCnt *Mach_msg_type_number_t, old_handlers Exception_handler_array_t, old_behaviors Exception_behavior_array_t, old_flavors Exception_flavor_array_t) (Kern_return_t, error) {
	if _thread_swap_exception_portsSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("thread_swap_exception_ports", "10.0", _thread_swap_exception_portsErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	var _pinner runtime.Pinner
	defer _pinner.Unpin()
	if masks != nil {
		_pinner.Pin(masks)
	}
	if masksCnt != nil {
		_pinner.Pin(masksCnt)
	}
	if old_handlers != nil {
		_pinner.Pin(old_handlers)
	}
	if old_behaviors != nil {
		_pinner.Pin(old_behaviors)
	}
	if old_flavors != nil {
		_pinner.Pin(old_flavors)
	}
	_args[0] = uintptr(thread)
	_args[1] = uintptr(exception_mask)
	_args[2] = uintptr(new_port)
	_args[3] = uintptr(behavior)
	_args[4] = uintptr(new_flavor)
	_args[5] = uintptr(unsafe.Pointer(masks))
	_args[6] = uintptr(unsafe.Pointer(masksCnt))
	_args[7] = uintptr(unsafe.Pointer(old_handlers))
	_args[8] = uintptr(unsafe.Pointer(old_behaviors))
	_args[9] = uintptr(unsafe.Pointer(old_flavors))
	_r1, _, _ := appleffi.Call(_thread_swap_exception_portsSymbol, 10, &_args, 0)
	return Kern_return_t(_r1), nil
}

// Thread_swap_exception_ports.
//
// It panics if thread_swap_exception_ports is unavailable at run time;
// use [TryThread_swap_exception_ports] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1418969-thread_swap_exception_ports
func Thread_swap_exception_ports(thread Thread_act_t, exception_mask Exception_mask_t, new_port uint32, behavior Exception_behavior_t, new_flavor Thread_state_flavor_t, masks Exception_mask_array_t, masksCnt *Mach_msg_type_number_t, old_handlers Exception_handler_array_t, old_behaviors Exception_behavior_array_t, old_flavors Exception_flavor_array_t) Kern_return_t {
	result, callErr := TryThread_swap_exception_ports(thread, exception_mask, new_port, behavior, new_flavor, masks, masksCnt, old_handlers, old_behaviors, old_flavors)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _thread_swap_mach_voucherSymbol uintptr
var _thread_swap_mach_voucherErr error

// TryThread_swap_mach_voucher is like [Thread_swap_mach_voucher] but returns an error
// instead of panicking if thread_swap_mach_voucher is unavailable at run time.
func TryThread_swap_mach_voucher(thr_act Thread_act_t, new_voucher Ipc_voucher_t, old_voucher *Ipc_voucher_t) (Kern_return_t, error) {
	if _thread_swap_mach_voucherSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("thread_swap_mach_voucher", "10.10", _thread_swap_mach_voucherErr)
	}
	_r1 := appleffi.Call3(_thread_swap_mach_voucherSymbol, uintptr(thr_act), uintptr(new_voucher), uintptr(unsafe.Pointer(old_voucher)))
	return Kern_return_t(_r1), nil
}

// Thread_swap_mach_voucher.
//
// It panics if thread_swap_mach_voucher is unavailable at run time;
// use [TryThread_swap_mach_voucher] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1418678-thread_swap_mach_voucher
func Thread_swap_mach_voucher(thr_act Thread_act_t, new_voucher Ipc_voucher_t, old_voucher *Ipc_voucher_t) Kern_return_t {
	result, callErr := TryThread_swap_mach_voucher(thr_act, new_voucher, old_voucher)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _thread_switchSymbol uintptr
var _thread_switchErr error

// TryThread_switch is like [Thread_switch] but returns an error
// instead of panicking if thread_switch is unavailable at run time.
func TryThread_switch(thread_name Mach_port_name_t, option int32, option_time Mach_msg_timeout_t) (Kern_return_t, error) {
	if _thread_switchSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("thread_switch", "", _thread_switchErr)
	}
	_r1 := appleffi.Call3(_thread_switchSymbol, uintptr(thread_name), uintptr(option), uintptr(option_time))
	return Kern_return_t(_r1), nil
}

// Thread_switch.
//
// It panics if thread_switch is unavailable at run time;
// use [TryThread_switch] to get an error instead.
func Thread_switch(thread_name Mach_port_name_t, option int32, option_time Mach_msg_timeout_t) Kern_return_t {
	result, callErr := TryThread_switch(thread_name, option, option_time)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _thread_terminateSymbol uintptr
var _thread_terminateErr error

// TryThread_terminate is like [Thread_terminate] but returns an error
// instead of panicking if thread_terminate is unavailable at run time.
func TryThread_terminate(target_act Thread_act_t) (Kern_return_t, error) {
	if _thread_terminateSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("thread_terminate", "10.0", _thread_terminateErr)
	}
	_r1 := appleffi.Call1(_thread_terminateSymbol, uintptr(target_act))
	return Kern_return_t(_r1), nil
}

// Thread_terminate.
//
// It panics if thread_terminate is unavailable at run time;
// use [TryThread_terminate] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1418708-thread_terminate
func Thread_terminate(target_act Thread_act_t) Kern_return_t {
	result, callErr := TryThread_terminate(target_act)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _thread_wireSymbol uintptr
var _thread_wireErr error

// TryThread_wire is like [Thread_wire] but returns an error
// instead of panicking if thread_wire is unavailable at run time.
func TryThread_wire(host_priv Host_priv_t, thread Thread_act_t, wired Boolean_t) (Kern_return_t, error) {
	if _thread_wireSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("thread_wire", "10.0", _thread_wireErr)
	}
	_r1 := appleffi.Call3(_thread_wireSymbol, uintptr(host_priv), uintptr(thread), uintptr(wired))
	return Kern_return_t(_r1), nil
}

// Thread_wire.
//
// It panics if thread_wire is unavailable at run time;
// use [TryThread_wire] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1588756-thread_wire
func Thread_wire(host_priv Host_priv_t, thread Thread_act_t, wired Boolean_t) Kern_return_t {
	result, callErr := TryThread_wire(host_priv, thread, wired)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _timingsafe_bcmpSymbol uintptr
var _timingsafe_bcmpErr error

// TryTimingsafe_bcmp is like [Timingsafe_bcmp] but returns an error
// instead of panicking if timingsafe_bcmp is unavailable at run time.
func TryTimingsafe_bcmp(b1 unsafe.Pointer, b2 unsafe.Pointer, n uintptr) (int32, error) {
	if _timingsafe_bcmpSymbol == 0 {
		return 0, symbolCallError("timingsafe_bcmp", "10.15", _timingsafe_bcmpErr)
	}
	_r1 := appleffi.Call3(_timingsafe_bcmpSymbol, uintptr(b1), uintptr(b2), n)
	return int32(_r1), nil
}

// Timingsafe_bcmp.
//
// It panics if timingsafe_bcmp is unavailable at run time;
// use [TryTimingsafe_bcmp] to get an error instead.
//
// Introduced in macOS 10.15.
//
// See: https://developer.apple.com/documentation/kernel/3197718-timingsafe_bcmp
func Timingsafe_bcmp(b1 unsafe.Pointer, b2 unsafe.Pointer, n uintptr) int32 {
	result, callErr := TryTimingsafe_bcmp(b1, b2, n)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _truncSymbol uintptr
var _truncErr error

// TryTrunc is like [Trunc] but returns an error
// instead of panicking if trunc is unavailable at run time.
func TryTrunc(arg0 float64) (float64, error) {
	if _truncSymbol == 0 {
		return 0.0, symbolCallError("trunc", "10.10", _truncErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float64bits(arg0))
	_, _rf1 := appleffi.CallFloat(_truncSymbol, 1, &_args, 0x1)
	return math.Float64frombits(uint64(_rf1)), nil
}

// Trunc.
//
// It panics if trunc is unavailable at run time;
// use [TryTrunc] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557333-trunc
func Trunc(arg0 float64) float64 {
	result, callErr := TryTrunc(arg0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _truncfSymbol uintptr
var _truncfErr error

// TryTruncf is like [Truncf] but returns an error
// instead of panicking if truncf is unavailable at run time.
func TryTruncf(arg0 float32) (float32, error) {
	if _truncfSymbol == 0 {
		return 0.0, symbolCallError("truncf", "10.10", _truncfErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float32bits(arg0))
	_, _rf1 := appleffi.CallFloat(_truncfSymbol, 1, &_args, 0x1)
	return math.Float32frombits(uint32(_rf1)), nil
}

// Truncf.
//
// It panics if truncf is unavailable at run time;
// use [TryTruncf] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557223-truncf
func Truncf(arg0 float32) float32 {
	result, callErr := TryTruncf(arg0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _trunclSymbol uintptr
var _trunclErr error

// TryTruncl is like [Truncl] but returns an error
// instead of panicking if truncl is unavailable at run time.
func TryTruncl(arg0 float64) (float64, error) {
	if _trunclSymbol == 0 {
		return 0.0, symbolCallError("truncl", "10.10", _trunclErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float64bits(arg0))
	_, _rf1 := appleffi.CallFloat(_trunclSymbol, 1, &_args, 0x1)
	return math.Float64frombits(uint64(_rf1)), nil
}

// Truncl.
//
// It panics if truncl is unavailable at run time;
// use [TryTruncl] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/kernel/1557153-truncl
func Truncl(arg0 float64) float64 {
	result, callErr := TryTruncl(arg0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _uuid_clearSymbol uintptr
var _uuid_clearErr error

// TryUuid_clear is like [Uuid_clear] but returns an error
// instead of panicking if uuid_clear is unavailable at run time.
func TryUuid_clear(uu *[16]byte) error {
	if _uuid_clearSymbol == 0 {
		return symbolCallError("uuid_clear", "10.4", _uuid_clearErr)
	}
	appleffi.Call1(_uuid_clearSymbol, uintptr(unsafe.Pointer(uu)))
	return nil
}

// Uuid_clear.
//
// It panics if uuid_clear is unavailable at run time;
// use [TryUuid_clear] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/kernel/1470606-uuid_clear
func Uuid_clear(uu *[16]byte) {
	if callErr := TryUuid_clear(uu); callErr != nil {
		panic(callErr)
	}
}

var _uuid_compareSymbol uintptr
var _uuid_compareErr error

// TryUuid_compare is like [Uuid_compare] but returns an error
// instead of panicking if uuid_compare is unavailable at run time.
func TryUuid_compare(uu1 [16]byte, uu2 [16]byte) (int32, error) {
	if _uuid_compareSymbol == 0 {
		return 0, symbolCallError("uuid_compare", "10.4", _uuid_compareErr)
	}
	_r1 := appleffi.Call2(_uuid_compareSymbol, uintptr(unsafe.Pointer(&uu1)), uintptr(unsafe.Pointer(&uu2)))
	return int32(_r1), nil
}

// Uuid_compare.
//
// It panics if uuid_compare is unavailable at run time;
// use [TryUuid_compare] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/kernel/1470610-uuid_compare
func Uuid_compare(uu1 [16]byte, uu2 [16]byte) int32 {
	result, callErr := TryUuid_compare(uu1, uu2)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _uuid_copySymbol uintptr
var _uuid_copyErr error

// TryUuid_copy is like [Uuid_copy] but returns an error
// instead of panicking if uuid_copy is unavailable at run time.
func TryUuid_copy(dst *[16]byte, src [16]byte) error {
	if _uuid_copySymbol == 0 {
		return symbolCallError("uuid_copy", "10.4", _uuid_copyErr)
	}
	appleffi.Call2(_uuid_copySymbol, uintptr(unsafe.Pointer(dst)), uintptr(unsafe.Pointer(&src)))
	return nil
}

// Uuid_copy.
//
// It panics if uuid_copy is unavailable at run time;
// use [TryUuid_copy] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/kernel/1470608-uuid_copy
func Uuid_copy(dst *[16]byte, src [16]byte) {
	if callErr := TryUuid_copy(dst, src); callErr != nil {
		panic(callErr)
	}
}

var _uuid_generateSymbol uintptr
var _uuid_generateErr error

// TryUuid_generate is like [Uuid_generate] but returns an error
// instead of panicking if uuid_generate is unavailable at run time.
func TryUuid_generate(out *[16]byte) error {
	if _uuid_generateSymbol == 0 {
		return symbolCallError("uuid_generate", "10.4", _uuid_generateErr)
	}
	appleffi.Call1(_uuid_generateSymbol, uintptr(unsafe.Pointer(out)))
	return nil
}

// Uuid_generate.
//
// It panics if uuid_generate is unavailable at run time;
// use [TryUuid_generate] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/kernel/1470614-uuid_generate
func Uuid_generate(out *[16]byte) {
	if callErr := TryUuid_generate(out); callErr != nil {
		panic(callErr)
	}
}

var _uuid_generate_randomSymbol uintptr
var _uuid_generate_randomErr error

// TryUuid_generate_random is like [Uuid_generate_random] but returns an error
// instead of panicking if uuid_generate_random is unavailable at run time.
func TryUuid_generate_random(out *[16]byte) error {
	if _uuid_generate_randomSymbol == 0 {
		return symbolCallError("uuid_generate_random", "10.4", _uuid_generate_randomErr)
	}
	appleffi.Call1(_uuid_generate_randomSymbol, uintptr(unsafe.Pointer(out)))
	return nil
}

// Uuid_generate_random.
//
// It panics if uuid_generate_random is unavailable at run time;
// use [TryUuid_generate_random] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/kernel/1470612-uuid_generate_random
func Uuid_generate_random(out *[16]byte) {
	if callErr := TryUuid_generate_random(out); callErr != nil {
		panic(callErr)
	}
}

var _uuid_generate_timeSymbol uintptr
var _uuid_generate_timeErr error

// TryUuid_generate_time is like [Uuid_generate_time] but returns an error
// instead of panicking if uuid_generate_time is unavailable at run time.
func TryUuid_generate_time(out *[16]byte) error {
	if _uuid_generate_timeSymbol == 0 {
		return symbolCallError("uuid_generate_time", "10.4", _uuid_generate_timeErr)
	}
	appleffi.Call1(_uuid_generate_timeSymbol, uintptr(unsafe.Pointer(out)))
	return nil
}

// Uuid_generate_time.
//
// It panics if uuid_generate_time is unavailable at run time;
// use [TryUuid_generate_time] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/kernel/1470625-uuid_generate_time
func Uuid_generate_time(out *[16]byte) {
	if callErr := TryUuid_generate_time(out); callErr != nil {
		panic(callErr)
	}
}

var _uuid_is_nullSymbol uintptr
var _uuid_is_nullErr error

// TryUuid_is_null is like [Uuid_is_null] but returns an error
// instead of panicking if uuid_is_null is unavailable at run time.
func TryUuid_is_null(uu [16]byte) (int32, error) {
	if _uuid_is_nullSymbol == 0 {
		return 0, symbolCallError("uuid_is_null", "10.4", _uuid_is_nullErr)
	}
	_r1 := appleffi.Call1(_uuid_is_nullSymbol, uintptr(unsafe.Pointer(&uu)))
	return int32(_r1), nil
}

// Uuid_is_null.
//
// It panics if uuid_is_null is unavailable at run time;
// use [TryUuid_is_null] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/kernel/1470616-uuid_is_null
func Uuid_is_null(uu [16]byte) int32 {
	result, callErr := TryUuid_is_null(uu)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _uuid_parseSymbol uintptr
var _uuid_parseErr error

// TryUuid_parse is like [Uuid_parse] but returns an error
// instead of panicking if uuid_parse is unavailable at run time.
func TryUuid_parse(in Uuid_string_t, uu *[16]byte) (int32, error) {
	if _uuid_parseSymbol == 0 {
		return 0, symbolCallError("uuid_parse", "10.4", _uuid_parseErr)
	}
	_r1 := appleffi.Call2(_uuid_parseSymbol, uintptr(unsafe.Pointer(&in)), uintptr(unsafe.Pointer(uu)))
	return int32(_r1), nil
}

// Uuid_parse.
//
// It panics if uuid_parse is unavailable at run time;
// use [TryUuid_parse] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/kernel/1470624-uuid_parse
func Uuid_parse(in Uuid_string_t, uu *[16]byte) int32 {
	result, callErr := TryUuid_parse(in, uu)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _uuid_unparseSymbol uintptr
var _uuid_unparseErr error

// TryUuid_unparse is like [Uuid_unparse] but returns an error
// instead of panicking if uuid_unparse is unavailable at run time.
func TryUuid_unparse(uu [16]byte, out *Uuid_string_t) error {
	if _uuid_unparseSymbol == 0 {
		return symbolCallError("uuid_unparse", "10.4", _uuid_unparseErr)
	}
	appleffi.Call2(_uuid_unparseSymbol, uintptr(unsafe.Pointer(&uu)), uintptr(unsafe.Pointer(out)))
	return nil
}

// Uuid_unparse.
//
// It panics if uuid_unparse is unavailable at run time;
// use [TryUuid_unparse] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/kernel/1470620-uuid_unparse
func Uuid_unparse(uu [16]byte, out *Uuid_string_t) {
	if callErr := TryUuid_unparse(uu, out); callErr != nil {
		panic(callErr)
	}
}

var _uuid_unparse_lowerSymbol uintptr
var _uuid_unparse_lowerErr error

// TryUuid_unparse_lower is like [Uuid_unparse_lower] but returns an error
// instead of panicking if uuid_unparse_lower is unavailable at run time.
func TryUuid_unparse_lower(uu [16]byte, out *Uuid_string_t) error {
	if _uuid_unparse_lowerSymbol == 0 {
		return symbolCallError("uuid_unparse_lower", "10.4", _uuid_unparse_lowerErr)
	}
	appleffi.Call2(_uuid_unparse_lowerSymbol, uintptr(unsafe.Pointer(&uu)), uintptr(unsafe.Pointer(out)))
	return nil
}

// Uuid_unparse_lower.
//
// It panics if uuid_unparse_lower is unavailable at run time;
// use [TryUuid_unparse_lower] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/kernel/1470622-uuid_unparse_lower
func Uuid_unparse_lower(uu [16]byte, out *Uuid_string_t) {
	if callErr := TryUuid_unparse_lower(uu, out); callErr != nil {
		panic(callErr)
	}
}

var _uuid_unparse_upperSymbol uintptr
var _uuid_unparse_upperErr error

// TryUuid_unparse_upper is like [Uuid_unparse_upper] but returns an error
// instead of panicking if uuid_unparse_upper is unavailable at run time.
func TryUuid_unparse_upper(uu [16]byte, out *Uuid_string_t) error {
	if _uuid_unparse_upperSymbol == 0 {
		return symbolCallError("uuid_unparse_upper", "10.4", _uuid_unparse_upperErr)
	}
	appleffi.Call2(_uuid_unparse_upperSymbol, uintptr(unsafe.Pointer(&uu)), uintptr(unsafe.Pointer(out)))
	return nil
}

// Uuid_unparse_upper.
//
// It panics if uuid_unparse_upper is unavailable at run time;
// use [TryUuid_unparse_upper] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/kernel/1470618-uuid_unparse_upper
func Uuid_unparse_upper(uu [16]byte, out *Uuid_string_t) {
	if callErr := TryUuid_unparse_upper(uu, out); callErr != nil {
		panic(callErr)
	}
}

var _vm_allocateSymbol uintptr
var _vm_allocateErr error

// TryVm_allocate is like [Vm_allocate] but returns an error
// instead of panicking if vm_allocate is unavailable at run time.
func TryVm_allocate(target_task uint32, address *Vm_address_t, size Vm_size_t, flags int32) (Kern_return_t, error) {
	if _vm_allocateSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("vm_allocate", "10.0", _vm_allocateErr)
	}
	_r1 := appleffi.Call4(_vm_allocateSymbol, uintptr(target_task), uintptr(unsafe.Pointer(address)), uintptr(size), uintptr(flags))
	return Kern_return_t(_r1), nil
}

// Vm_allocate.
//
// It panics if vm_allocate is unavailable at run time;
// use [TryVm_allocate] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1585381-vm_allocate
func Vm_allocate(target_task uint32, address *Vm_address_t, size Vm_size_t, flags int32) Kern_return_t {
	result, callErr := TryVm_allocate(target_task, address, size, flags)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _vm_allocate_cpmSymbol uintptr
var _vm_allocate_cpmErr error

// TryVm_allocate_cpm is like [Vm_allocate_cpm] but returns an error
// instead of panicking if vm_allocate_cpm is unavailable at run time.
func TryVm_allocate_cpm(host_priv Host_priv_t, task uint32, address *Vm_address_t, size Vm_size_t, flags int32) (Kern_return_t, error) {
	if _vm_allocate_cpmSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("vm_allocate_cpm", "10.0", _vm_allocate_cpmErr)
	}
	_r1 := appleffi.Call5(_vm_allocate_cpmSymbol, uintptr(host_priv), uintptr(task), uintptr(unsafe.Pointer(address)), uintptr(size), uintptr(flags))
	return Kern_return_t(_r1), nil
}

// Vm_allocate_cpm.
//
// It panics if vm_allocate_cpm is unavailable at run time;
// use [TryVm_allocate_cpm] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1588863-vm_allocate_cpm
func Vm_allocate_cpm(host_priv Host_priv_t, task uint32, address *Vm_address_t, size Vm_size_t, flags int32) Kern_return_t {
	result, callErr := TryVm_allocate_cpm(host_priv, task, address, size, flags)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _vm_behavior_setSymbol uintptr
var _vm_behavior_setErr error

// TryVm_behavior_set is like [Vm_behavior_set] but returns an error
// instead of panicking if vm_behavior_set is unavailable at run time.
func TryVm_behavior_set(target_task uint32, address Vm_address_t, size Vm_size_t, new_behavior Vm_behavior_t) (Kern_return_t, error) {
	if _vm_behavior_setSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("vm_behavior_set", "10.0", _vm_behavior_setErr)
	}
	_r1 := appleffi.Call4(_vm_behavior_setSymbol, uintptr(target_task), uintptr(address), uintptr(size), uintptr(new_behavior))
	return Kern_return_t(_r1), nil
}

// Vm_behavior_set.
//
// It panics if vm_behavior_set is unavailable at run time;
// use [TryVm_behavior_set] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1585236-vm_behavior_set
func Vm_behavior_set(target_task uint32, address Vm_address_t, size Vm_size_t, new_behavior Vm_behavior_t) Kern_return_t {
	result, callErr := TryVm_behavior_set(target_task, address, size, new_behavior)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _vm_copySymbol uintptr
var _vm_copyErr error

// TryVm_copy is like [Vm_copy] but returns an error
// instead of panicking if vm_copy is unavailable at run time.
func TryVm_copy(target_task uint32, source_address Vm_address_t, size Vm_size_t, dest_address Vm_address_t) (Kern_return_t, error) {
	if _vm_copySymbol == 0 {
		return *new(Kern_return_t), symbolCallError("vm_copy", "10.0", _vm_copyErr)
	}
	_r1 := appleffi.Call4(_vm_copySymbol, uintptr(target_task), uintptr(source_address), uintptr(size), uintptr(dest_address))
	return Kern_return_t(_r1), nil
}

// Vm_copy.
//
// It panics if vm_copy is unavailable at run time;
// use [TryVm_copy] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1585277-vm_copy
func Vm_copy(target_task uint32, source_address Vm_address_t, size Vm_size_t, dest_address Vm_address_t) Kern_return_t {
	result, callErr := TryVm_copy(target_task, source_address, size, dest_address)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _vm_deallocateSymbol uintptr
var _vm_deallocateErr error

// TryVm_deallocate is like [Vm_deallocate] but returns an error
// instead of panicking if vm_deallocate is unavailable at run time.
func TryVm_deallocate(target_task uint32, address Vm_address_t, size Vm_size_t) (Kern_return_t, error) {
	if _vm_deallocateSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("vm_deallocate", "10.0", _vm_deallocateErr)
	}
	_r1 := appleffi.Call3(_vm_deallocateSymbol, uintptr(target_task), uintptr(address), uintptr(size))
	return Kern_return_t(_r1), nil
}

// Vm_deallocate.
//
// It panics if vm_deallocate is unavailable at run time;
// use [TryVm_deallocate] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1585284-vm_deallocate
func Vm_deallocate(target_task uint32, address Vm_address_t, size Vm_size_t) Kern_return_t {
	result, callErr := TryVm_deallocate(target_task, address, size)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _vm_inheritSymbol uintptr
var _vm_inheritErr error

// TryVm_inherit is like [Vm_inherit] but returns an error
// instead of panicking if vm_inherit is unavailable at run time.
func TryVm_inherit(target_task uint32, address Vm_address_t, size Vm_size_t, new_inheritance Vm_inherit_t) (Kern_return_t, error) {
	if _vm_inheritSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("vm_inherit", "10.0", _vm_inheritErr)
	}
	_r1 := appleffi.Call4(_vm_inheritSymbol, uintptr(target_task), uintptr(address), uintptr(size), uintptr(new_inheritance))
	return Kern_return_t(_r1), nil
}

// Vm_inherit.
//
// It panics if vm_inherit is unavailable at run time;
// use [TryVm_inherit] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1585275-vm_inherit
func Vm_inherit(target_task uint32, address Vm_address_t, size Vm_size_t, new_inheritance Vm_inherit_t) Kern_return_t {
	result, callErr := TryVm_inherit(target_task, address, size, new_inheritance)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _vm_machine_attributeSymbol uintptr
var _vm_machine_attributeErr error

// TryVm_machine_attribute is like [Vm_machine_attribute] but returns an error
// instead of panicking if vm_machine_attribute is unavailable at run time.
func TryVm_machine_attribute(target_task uint32, address Vm_address_t, size Vm_size_t, attribute Vm_machine_attribute_t, value *Vm_machine_attribute_val_t) (Kern_return_t, error) {
	if _vm_machine_attributeSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("vm_machine_attribute", "10.0", _vm_machine_attributeErr)
	}
	_r1 := appleffi.Call5(_vm_machine_attributeSymbol, uintptr(target_task), uintptr(address), uintptr(size), uintptr(attribute), uintptr(unsafe.Pointer(value)))
	return Kern_return_t(_r1), nil
}

// Vm_machine_attribute.
//
// It panics if vm_machine_attribute is unavailable at run time;
// use [TryVm_machine_attribute] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1585354-vm_machine_attribute
func Vm_machine_attribute(target_task uint32, address Vm_address_t, size Vm_size_t, attribute Vm_machine_attribute_t, value *Vm_machine_attribute_val_t) Kern_return_t {
	result, callErr := TryVm_machine_attribute(target_task, address, size, attribute, value)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _vm_mapSymbol uintptr
var _vm_mapErr error

// TryVm_map is like [Vm_map] but returns an error
// instead of panicking if vm_map is unavailable at run time.
func TryVm_map(target_task uint32, address *Vm_address_t, size Vm_size_t, mask Vm_address_t, flags int32, object Mem_entry_name_port_t, offset Vm_offset_t, copy_ Boolean_t, cur_protection Vm_prot_t, max_protection Vm_prot_t, inheritance Vm_inherit_t) (Kern_return_t, error) {
	if _vm_mapSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("vm_map", "10.0", _vm_mapErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	var _pinner runtime.Pinner
	defer _pinner.Unpin()
	if address != nil {
		_pinner.Pin(address)
	}
	_args[0] = uintptr(target_task)
	_args[1] = uintptr(unsafe.Pointer(address))
	_args[2] = uintptr(size)
	_args[3] = uintptr(mask)
	_args[4] = uintptr(flags)
	_args[5] = uintptr(object)
	_args[6] = uintptr(offset)
	_args[7] = uintptr(copy_)
	_args[8] = uintptr(cur_protection)
	_args[9] = uintptr(max_protection)
	_args[10] = uintptr(inheritance)
	_r1, _, _ := appleffi.CallWidths(_vm_mapSymbol, 11, &_args, 0, 0x3fcf03)
	return Kern_return_t(_r1), nil
}

// Vm_map.
//
// It panics if vm_map is unavailable at run time;
// use [TryVm_map] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1585510-vm_map
func Vm_map(target_task uint32, address *Vm_address_t, size Vm_size_t, mask Vm_address_t, flags int32, object Mem_entry_name_port_t, offset Vm_offset_t, copy_ Boolean_t, cur_protection Vm_prot_t, max_protection Vm_prot_t, inheritance Vm_inherit_t) Kern_return_t {
	result, callErr := TryVm_map(target_task, address, size, mask, flags, object, offset, copy_, cur_protection, max_protection, inheritance)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _vm_map_page_querySymbol uintptr
var _vm_map_page_queryErr error

// TryVm_map_page_query is like [Vm_map_page_query] but returns an error
// instead of panicking if vm_map_page_query is unavailable at run time.
func TryVm_map_page_query(target_map Vm_map_read_t, offset Vm_offset_t, disposition *Integer_t, ref_count *Integer_t) (Kern_return_t, error) {
	if _vm_map_page_querySymbol == 0 {
		return *new(Kern_return_t), symbolCallError("vm_map_page_query", "10.0", _vm_map_page_queryErr)
	}
	_r1 := appleffi.Call4(_vm_map_page_querySymbol, uintptr(target_map), uintptr(offset), uintptr(unsafe.Pointer(disposition)), uintptr(unsafe.Pointer(ref_count)))
	return Kern_return_t(_r1), nil
}

// Vm_map_page_query.
//
// It panics if vm_map_page_query is unavailable at run time;
// use [TryVm_map_page_query] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1585356-vm_map_page_query
func Vm_map_page_query(target_map Vm_map_read_t, offset Vm_offset_t, disposition *Integer_t, ref_count *Integer_t) Kern_return_t {
	result, callErr := TryVm_map_page_query(target_map, offset, disposition, ref_count)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _vm_msyncSymbol uintptr
var _vm_msyncErr error

// TryVm_msync is like [Vm_msync] but returns an error
// instead of panicking if vm_msync is unavailable at run time.
func TryVm_msync(target_task uint32, address Vm_address_t, size Vm_size_t, sync_flags Vm_sync_t) (Kern_return_t, error) {
	if _vm_msyncSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("vm_msync", "10.0", _vm_msyncErr)
	}
	_r1 := appleffi.Call4(_vm_msyncSymbol, uintptr(target_task), uintptr(address), uintptr(size), uintptr(sync_flags))
	return Kern_return_t(_r1), nil
}

// Vm_msync.
//
// It panics if vm_msync is unavailable at run time;
// use [TryVm_msync] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1585201-vm_msync
func Vm_msync(target_task uint32, address Vm_address_t, size Vm_size_t, sync_flags Vm_sync_t) Kern_return_t {
	result, callErr := TryVm_msync(target_task, address, size, sync_flags)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _vm_protectSymbol uintptr
var _vm_protectErr error

// TryVm_protect is like [Vm_protect] but returns an error
// instead of panicking if vm_protect is unavailable at run time.
func TryVm_protect(target_task uint32, address Vm_address_t, size Vm_size_t, set_maximum Boolean_t, new_protection Vm_prot_t) (Kern_return_t, error) {
	if _vm_protectSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("vm_protect", "10.0", _vm_protectErr)
	}
	_r1 := appleffi.Call5(_vm_protectSymbol, uintptr(target_task), uintptr(address), uintptr(size), uintptr(set_maximum), uintptr(new_protection))
	return Kern_return_t(_r1), nil
}

// Vm_protect.
//
// It panics if vm_protect is unavailable at run time;
// use [TryVm_protect] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1585294-vm_protect
func Vm_protect(target_task uint32, address Vm_address_t, size Vm_size_t, set_maximum Boolean_t, new_protection Vm_prot_t) Kern_return_t {
	result, callErr := TryVm_protect(target_task, address, size, set_maximum, new_protection)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _vm_purgable_controlSymbol uintptr
var _vm_purgable_controlErr error

// TryVm_purgable_control is like [Vm_purgable_control] but returns an error
// instead of panicking if vm_purgable_control is unavailable at run time.
func TryVm_purgable_control(target_task uint32, address Vm_address_t, control Vm_purgable_t, state *int32) (Kern_return_t, error) {
	if _vm_purgable_controlSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("vm_purgable_control", "10.4", _vm_purgable_controlErr)
	}
	_r1 := appleffi.Call4(_vm_purgable_controlSymbol, uintptr(target_task), uintptr(address), uintptr(control), uintptr(unsafe.Pointer(state)))
	return Kern_return_t(_r1), nil
}

// Vm_purgable_control.
//
// It panics if vm_purgable_control is unavailable at run time;
// use [TryVm_purgable_control] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/kernel/1585267-vm_purgable_control
func Vm_purgable_control(target_task uint32, address Vm_address_t, control Vm_purgable_t, state *int32) Kern_return_t {
	result, callErr := TryVm_purgable_control(target_task, address, control, state)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _vm_readSymbol uintptr
var _vm_readErr error

// TryVm_read is like [Vm_read] but returns an error
// instead of panicking if vm_read is unavailable at run time.
func TryVm_read(target_task Vm_map_read_t, address Vm_address_t, size Vm_size_t, data *Vm_offset_t, dataCnt *Mach_msg_type_number_t) (Kern_return_t, error) {
	if _vm_readSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("vm_read", "10.0", _vm_readErr)
	}
	_r1 := appleffi.Call5(_vm_readSymbol, uintptr(target_task), uintptr(address), uintptr(size), uintptr(unsafe.Pointer(data)), uintptr(unsafe.Pointer(dataCnt)))
	return Kern_return_t(_r1), nil
}

// Vm_read.
//
// It panics if vm_read is unavailable at run time;
// use [TryVm_read] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1585350-vm_read
func Vm_read(target_task Vm_map_read_t, address Vm_address_t, size Vm_size_t, data *Vm_offset_t, dataCnt *Mach_msg_type_number_t) Kern_return_t {
	result, callErr := TryVm_read(target_task, address, size, data, dataCnt)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _vm_read_listSymbol uintptr
var _vm_read_listErr error

// TryVm_read_list is like [Vm_read_list] but returns an error
// instead of panicking if vm_read_list is unavailable at run time.
func TryVm_read_list(target_task Vm_map_read_t, data_list *Vm_read_entry_t, count Natural_t) (Kern_return_t, error) {
	if _vm_read_listSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("vm_read_list", "10.0", _vm_read_listErr)
	}
	_r1 := appleffi.Call3(_vm_read_listSymbol, uintptr(target_task), uintptr(unsafe.Pointer(data_list)), uintptr(count))
	return Kern_return_t(_r1), nil
}

// Vm_read_list.
//
// It panics if vm_read_list is unavailable at run time;
// use [TryVm_read_list] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1585516-vm_read_list
func Vm_read_list(target_task Vm_map_read_t, data_list *Vm_read_entry_t, count Natural_t) Kern_return_t {
	result, callErr := TryVm_read_list(target_task, data_list, count)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _vm_read_overwriteSymbol uintptr
var _vm_read_overwriteErr error

// TryVm_read_overwrite is like [Vm_read_overwrite] but returns an error
// instead of panicking if vm_read_overwrite is unavailable at run time.
func TryVm_read_overwrite(target_task Vm_map_read_t, address Vm_address_t, size Vm_size_t, data Vm_address_t, outsize *Vm_size_t) (Kern_return_t, error) {
	if _vm_read_overwriteSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("vm_read_overwrite", "10.0", _vm_read_overwriteErr)
	}
	_r1 := appleffi.Call5(_vm_read_overwriteSymbol, uintptr(target_task), uintptr(address), uintptr(size), uintptr(data), uintptr(unsafe.Pointer(outsize)))
	return Kern_return_t(_r1), nil
}

// Vm_read_overwrite.
//
// It panics if vm_read_overwrite is unavailable at run time;
// use [TryVm_read_overwrite] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1585371-vm_read_overwrite
func Vm_read_overwrite(target_task Vm_map_read_t, address Vm_address_t, size Vm_size_t, data Vm_address_t, outsize *Vm_size_t) Kern_return_t {
	result, callErr := TryVm_read_overwrite(target_task, address, size, data, outsize)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _vm_region_64Symbol uintptr
var _vm_region_64Err error

// TryVm_region_64 is like [Vm_region_64] but returns an error
// instead of panicking if vm_region_64 is unavailable at run time.
func TryVm_region_64(target_task Vm_map_read_t, address *Vm_address_t, size *Vm_size_t, flavor Vm_region_flavor_t, info Vm_region_info_t, infoCnt *Mach_msg_type_number_t, object_name *uint32) (Kern_return_t, error) {
	if _vm_region_64Symbol == 0 {
		return *new(Kern_return_t), symbolCallError("vm_region_64", "10.0", _vm_region_64Err)
	}
	_r1 := appleffi.Call7(_vm_region_64Symbol, uintptr(target_task), uintptr(unsafe.Pointer(address)), uintptr(unsafe.Pointer(size)), uintptr(flavor), uintptr(unsafe.Pointer(info)), uintptr(unsafe.Pointer(infoCnt)), uintptr(unsafe.Pointer(object_name)))
	return Kern_return_t(_r1), nil
}

// Vm_region_64.
//
// It panics if vm_region_64 is unavailable at run time;
// use [TryVm_region_64] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1585386-vm_region_64
func Vm_region_64(target_task Vm_map_read_t, address *Vm_address_t, size *Vm_size_t, flavor Vm_region_flavor_t, info Vm_region_info_t, infoCnt *Mach_msg_type_number_t, object_name *uint32) Kern_return_t {
	result, callErr := TryVm_region_64(target_task, address, size, flavor, info, infoCnt, object_name)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _vm_region_recurse_64Symbol uintptr
var _vm_region_recurse_64Err error

// TryVm_region_recurse_64 is like [Vm_region_recurse_64] but returns an error
// instead of panicking if vm_region_recurse_64 is unavailable at run time.
func TryVm_region_recurse_64(target_task Vm_map_read_t, address *Vm_address_t, size *Vm_size_t, nesting_depth *Natural_t, info Vm_region_recurse_info_t, infoCnt *Mach_msg_type_number_t) (Kern_return_t, error) {
	if _vm_region_recurse_64Symbol == 0 {
		return *new(Kern_return_t), symbolCallError("vm_region_recurse_64", "10.0", _vm_region_recurse_64Err)
	}
	_r1 := appleffi.Call6(_vm_region_recurse_64Symbol, uintptr(target_task), uintptr(unsafe.Pointer(address)), uintptr(unsafe.Pointer(size)), uintptr(unsafe.Pointer(nesting_depth)), uintptr(unsafe.Pointer(info)), uintptr(unsafe.Pointer(infoCnt)))
	return Kern_return_t(_r1), nil
}

// Vm_region_recurse_64.
//
// It panics if vm_region_recurse_64 is unavailable at run time;
// use [TryVm_region_recurse_64] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1585424-vm_region_recurse_64
func Vm_region_recurse_64(target_task Vm_map_read_t, address *Vm_address_t, size *Vm_size_t, nesting_depth *Natural_t, info Vm_region_recurse_info_t, infoCnt *Mach_msg_type_number_t) Kern_return_t {
	result, callErr := TryVm_region_recurse_64(target_task, address, size, nesting_depth, info, infoCnt)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _vm_remapSymbol uintptr
var _vm_remapErr error

// TryVm_remap is like [Vm_remap] but returns an error
// instead of panicking if vm_remap is unavailable at run time.
func TryVm_remap(target_task uint32, target_address *Vm_address_t, size Vm_size_t, mask Vm_address_t, flags int32, src_task uint32, src_address Vm_address_t, copy_ Boolean_t, cur_protection *Vm_prot_t, max_protection *Vm_prot_t, inheritance Vm_inherit_t) (Kern_return_t, error) {
	if _vm_remapSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("vm_remap", "10.0", _vm_remapErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	var _pinner runtime.Pinner
	defer _pinner.Unpin()
	if target_address != nil {
		_pinner.Pin(target_address)
	}
	if cur_protection != nil {
		_pinner.Pin(cur_protection)
	}
	if max_protection != nil {
		_pinner.Pin(max_protection)
	}
	_args[0] = uintptr(target_task)
	_args[1] = uintptr(unsafe.Pointer(target_address))
	_args[2] = uintptr(size)
	_args[3] = uintptr(mask)
	_args[4] = uintptr(flags)
	_args[5] = uintptr(src_task)
	_args[6] = uintptr(src_address)
	_args[7] = uintptr(copy_)
	_args[8] = uintptr(unsafe.Pointer(cur_protection))
	_args[9] = uintptr(unsafe.Pointer(max_protection))
	_args[10] = uintptr(inheritance)
	_r1, _, _ := appleffi.CallWidths(_vm_remapSymbol, 11, &_args, 0, 0x30cf03)
	return Kern_return_t(_r1), nil
}

// Vm_remap.
//
// It panics if vm_remap is unavailable at run time;
// use [TryVm_remap] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1585336-vm_remap
func Vm_remap(target_task uint32, target_address *Vm_address_t, size Vm_size_t, mask Vm_address_t, flags int32, src_task uint32, src_address Vm_address_t, copy_ Boolean_t, cur_protection *Vm_prot_t, max_protection *Vm_prot_t, inheritance Vm_inherit_t) Kern_return_t {
	result, callErr := TryVm_remap(target_task, target_address, size, mask, flags, src_task, src_address, copy_, cur_protection, max_protection, inheritance)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _vm_remap_newSymbol uintptr
var _vm_remap_newErr error

// TryVm_remap_new is like [Vm_remap_new] but returns an error
// instead of panicking if vm_remap_new is unavailable at run time.
func TryVm_remap_new(target_task uint32, target_address *Vm_address_t, size Vm_size_t, mask Vm_address_t, flags int32, src_task Vm_map_read_t, src_address Vm_address_t, copy_ Boolean_t, cur_protection *Vm_prot_t, max_protection *Vm_prot_t, inheritance Vm_inherit_t) (Kern_return_t, error) {
	if _vm_remap_newSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("vm_remap_new", "11.3", _vm_remap_newErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	var _pinner runtime.Pinner
	defer _pinner.Unpin()
	if target_address != nil {
		_pinner.Pin(target_address)
	}
	if cur_protection != nil {
		_pinner.Pin(cur_protection)
	}
	if max_protection != nil {
		_pinner.Pin(max_protection)
	}
	_args[0] = uintptr(target_task)
	_args[1] = uintptr(unsafe.Pointer(target_address))
	_args[2] = uintptr(size)
	_args[3] = uintptr(mask)
	_args[4] = uintptr(flags)
	_args[5] = uintptr(src_task)
	_args[6] = uintptr(src_address)
	_args[7] = uintptr(copy_)
	_args[8] = uintptr(unsafe.Pointer(cur_protection))
	_args[9] = uintptr(unsafe.Pointer(max_protection))
	_args[10] = uintptr(inheritance)
	_r1, _, _ := appleffi.CallWidths(_vm_remap_newSymbol, 11, &_args, 0, 0x30cf03)
	return Kern_return_t(_r1), nil
}

// Vm_remap_new.
//
// It panics if vm_remap_new is unavailable at run time;
// use [TryVm_remap_new] to get an error instead.
//
// Introduced in macOS 11.3.
//
// See: https://developer.apple.com/documentation/kernel/3728001-vm_remap_new
func Vm_remap_new(target_task uint32, target_address *Vm_address_t, size Vm_size_t, mask Vm_address_t, flags int32, src_task Vm_map_read_t, src_address Vm_address_t, copy_ Boolean_t, cur_protection *Vm_prot_t, max_protection *Vm_prot_t, inheritance Vm_inherit_t) Kern_return_t {
	result, callErr := TryVm_remap_new(target_task, target_address, size, mask, flags, src_task, src_address, copy_, cur_protection, max_protection, inheritance)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _vm_wireSymbol uintptr
var _vm_wireErr error

// TryVm_wire is like [Vm_wire] but returns an error
// instead of panicking if vm_wire is unavailable at run time.
func TryVm_wire(host_priv Host_priv_t, task uint32, address Vm_address_t, size Vm_size_t, desired_access Vm_prot_t) (Kern_return_t, error) {
	if _vm_wireSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("vm_wire", "10.0", _vm_wireErr)
	}
	_r1 := appleffi.Call5(_vm_wireSymbol, uintptr(host_priv), uintptr(task), uintptr(address), uintptr(size), uintptr(desired_access))
	return Kern_return_t(_r1), nil
}

// Vm_wire.
//
// It panics if vm_wire is unavailable at run time;
// use [TryVm_wire] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1588985-vm_wire
func Vm_wire(host_priv Host_priv_t, task uint32, address Vm_address_t, size Vm_size_t, desired_access Vm_prot_t) Kern_return_t {
	result, callErr := TryVm_wire(host_priv, task, address, size, desired_access)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _vm_writeSymbol uintptr
var _vm_writeErr error

// TryVm_write is like [Vm_write] but returns an error
// instead of panicking if vm_write is unavailable at run time.
func TryVm_write(target_task uint32, address Vm_address_t, data Vm_offset_t, dataCnt Mach_msg_type_number_t) (Kern_return_t, error) {
	if _vm_writeSymbol == 0 {
		return *new(Kern_return_t), symbolCallError("vm_write", "10.0", _vm_writeErr)
	}
	_r1 := appleffi.Call4(_vm_writeSymbol, uintptr(target_task), uintptr(address), uintptr(data), uintptr(dataCnt))
	return Kern_return_t(_r1), nil
}

// Vm_write.
//
// It panics if vm_write is unavailable at run time;
// use [TryVm_write] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1585462-vm_write
func Vm_write(target_task uint32, address Vm_address_t, data Vm_offset_t, dataCnt Mach_msg_type_number_t) Kern_return_t {
	result, callErr := TryVm_write(target_task, address, data, dataCnt)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _vprintf func(arg0 string, arg1 uintptr) int32
var _vprintfErr error

// TryVprintf is like [Vprintf] but returns an error
// instead of panicking if vprintf is unavailable at run time.
func TryVprintf(arg0 string, arg1 uintptr) (int32, error) {
	if _vprintf == nil {
		return 0, symbolCallError("vprintf", "10.5", _vprintfErr)
	}
	return _vprintf(arg0, arg1), nil
}

// Vprintf.
//
// It panics if vprintf is unavailable at run time;
// use [TryVprintf] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/kernel/1441075-vprintf
func Vprintf(arg0 string, arg1 uintptr) int32 {
	result, callErr := TryVprintf(arg0, arg1)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _vsnprintf func(arg0 *byte, arg1 uintptr, arg2 string, arg3 uintptr) int32
var _vsnprintfErr error

// TryVsnprintf is like [Vsnprintf] but returns an error
// instead of panicking if vsnprintf is unavailable at run time.
func TryVsnprintf(arg0 *byte, arg1 uintptr, arg2 string, arg3 uintptr) (int32, error) {
	if _vsnprintf == nil {
		return 0, symbolCallError("vsnprintf", "10.0", _vsnprintfErr)
	}
	return _vsnprintf(arg0, arg1, arg2, arg3), nil
}

// Vsnprintf.
//
// It panics if vsnprintf is unavailable at run time;
// use [TryVsnprintf] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1441056-vsnprintf
func Vsnprintf(arg0 *byte, arg1 uintptr, arg2 string, arg3 uintptr) int32 {
	result, callErr := TryVsnprintf(arg0, arg1, arg2, arg3)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _vsprintf func(bufp *byte, arg1 string, arg2 uintptr) int32
var _vsprintfErr error

// TryVsprintf is like [Vsprintf] but returns an error
// instead of panicking if vsprintf is unavailable at run time.
func TryVsprintf(bufp *byte, arg1 string, arg2 uintptr) (int32, error) {
	if _vsprintf == nil {
		return 0, symbolCallError("vsprintf", "10.0", _vsprintfErr)
	}
	return _vsprintf(bufp, arg1, arg2), nil
}

// Vsprintf.
//
// It panics if vsprintf is unavailable at run time;
// use [TryVsprintf] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/kernel/1441062-vsprintf
func Vsprintf(bufp *byte, arg1 string, arg2 uintptr) int32 {
	result, callErr := TryVsprintf(bufp, arg1, arg2)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _vsscanf func(arg0 string, arg1 string, arg2 uintptr) int32
var _vsscanfErr error

// TryVsscanf is like [Vsscanf] but returns an error
// instead of panicking if vsscanf is unavailable at run time.
func TryVsscanf(arg0 string, arg1 string, arg2 uintptr) (int32, error) {
	if _vsscanf == nil {
		return 0, symbolCallError("vsscanf", "10.4", _vsscanfErr)
	}
	return _vsscanf(arg0, arg1, arg2), nil
}

// Vsscanf.
//
// It panics if vsscanf is unavailable at run time;
// use [TryVsscanf] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/kernel/1441086-vsscanf
func Vsscanf(arg0 string, arg1 string, arg2 uintptr) int32 {
	result, callErr := TryVsscanf(arg0, arg1, arg2)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _y0Symbol uintptr
var _y0Err error

// TryY0 is like [Y0] but returns an error
// instead of panicking if y0 is unavailable at run time.
func TryY0(arg0 float64) (float64, error) {
	if _y0Symbol == 0 {
		return 0.0, symbolCallError("y0", "10.0", _y0Err)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float64bits(arg0))
	_, _rf1 := appleffi.CallFloat(_y0Symbol, 1, &_args, 0x1)
	return math.Float64frombits(uint64(_rf1)), nil
}

// Y0.
//
// It panics if y0 is unavailable at run time;
// use [TryY0] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1557220-y0
func Y0(arg0 float64) float64 {
	result, callErr := TryY0(arg0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _y1Symbol uintptr
var _y1Err error

// TryY1 is like [Y1] but returns an error
// instead of panicking if y1 is unavailable at run time.
func TryY1(arg0 float64) (float64, error) {
	if _y1Symbol == 0 {
		return 0.0, symbolCallError("y1", "10.0", _y1Err)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float64bits(arg0))
	_, _rf1 := appleffi.CallFloat(_y1Symbol, 1, &_args, 0x1)
	return math.Float64frombits(uint64(_rf1)), nil
}

// Y1.
//
// It panics if y1 is unavailable at run time;
// use [TryY1] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1557331-y1
func Y1(arg0 float64) float64 {
	result, callErr := TryY1(arg0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _ynSymbol uintptr
var _ynErr error

// TryYn is like [Yn] but returns an error
// instead of panicking if yn is unavailable at run time.
func TryYn(arg0 int32, arg1 float64) (float64, error) {
	if _ynSymbol == 0 {
		return 0.0, symbolCallError("yn", "10.0", _ynErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(arg0)
	_args[1] = uintptr(math.Float64bits(arg1))
	_, _rf1 := appleffi.CallFloat(_ynSymbol, 2, &_args, 0x2)
	return math.Float64frombits(uint64(_rf1)), nil
}

// Yn.
//
// It panics if yn is unavailable at run time;
// use [TryYn] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/kernel/1557339-yn
func Yn(arg0 int32, arg1 float64) float64 {
	result, callErr := TryYn(arg0, arg1)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

func init() {
	if frameworkHandle == 0 {
		return
	}
	registerFunc(&_mD5Final, &_mD5FinalErr, frameworkHandle, "MD5Final", "10.0")
	registerSymbol(&_acosSymbol, &_acosErr, frameworkHandle, "acos", "10.10")
	registerSymbol(&_acosfSymbol, &_acosfErr, frameworkHandle, "acosf", "10.10")
	registerSymbol(&_acoshSymbol, &_acoshErr, frameworkHandle, "acosh", "10.10")
	registerSymbol(&_acoshfSymbol, &_acoshfErr, frameworkHandle, "acoshf", "10.10")
	if runtime.GOARCH == "amd64" {
		_acoshlErr = fmt.Errorf("kernel: acoshl requires unsupported x86 long double ABI")
	} else {
		registerSymbol(&_acoshlSymbol, &_acoshlErr, frameworkHandle, "acoshl", "10.10")
	}
	if runtime.GOARCH == "amd64" {
		_acoslErr = fmt.Errorf("kernel: acosl requires unsupported x86 long double ABI")
	} else {
		registerSymbol(&_acoslSymbol, &_acoslErr, frameworkHandle, "acosl", "10.10")
	}
	registerSymbol(&_act_get_stateSymbol, &_act_get_stateErr, frameworkHandle, "act_get_state", "10.0")
	registerSymbol(&_act_set_stateSymbol, &_act_set_stateErr, frameworkHandle, "act_set_state", "10.0")
	registerSymbol(&_asinSymbol, &_asinErr, frameworkHandle, "asin", "10.10")
	registerSymbol(&_asinfSymbol, &_asinfErr, frameworkHandle, "asinf", "10.10")
	registerSymbol(&_asinhSymbol, &_asinhErr, frameworkHandle, "asinh", "10.10")
	registerSymbol(&_asinhfSymbol, &_asinhfErr, frameworkHandle, "asinhf", "10.10")
	if runtime.GOARCH == "amd64" {
		_asinhlErr = fmt.Errorf("kernel: asinhl requires unsupported x86 long double ABI")
	} else {
		registerSymbol(&_asinhlSymbol, &_asinhlErr, frameworkHandle, "asinhl", "10.10")
	}
	if runtime.GOARCH == "amd64" {
		_asinlErr = fmt.Errorf("kernel: asinl requires unsupported x86 long double ABI")
	} else {
		registerSymbol(&_asinlSymbol, &_asinlErr, frameworkHandle, "asinl", "10.10")
	}
	registerSymbol(&_atanSymbol, &_atanErr, frameworkHandle, "atan", "10.10")
	registerSymbol(&_atan2Symbol, &_atan2Err, frameworkHandle, "atan2", "10.10")
	registerSymbol(&_atan2fSymbol, &_atan2fErr, frameworkHandle, "atan2f", "10.10")
	if runtime.GOARCH == "amd64" {
		_atan2lErr = fmt.Errorf("kernel: atan2l requires unsupported x86 long double ABI")
	} else {
		registerSymbol(&_atan2lSymbol, &_atan2lErr, frameworkHandle, "atan2l", "10.10")
	}
	registerSymbol(&_atanfSymbol, &_atanfErr, frameworkHandle, "atanf", "10.10")
	registerSymbol(&_atanhSymbol, &_atanhErr, frameworkHandle, "atanh", "10.10")
	registerSymbol(&_atanhfSymbol, &_atanhfErr, frameworkHandle, "atanhf", "10.10")
	if runtime.GOARCH == "amd64" {
		_atanhlErr = fmt.Errorf("kernel: atanhl requires unsupported x86 long double ABI")
	} else {
		registerSymbol(&_atanhlSymbol, &_atanhlErr, frameworkHandle, "atanhl", "10.10")
	}
	if runtime.GOARCH == "amd64" {
		_atanlErr = fmt.Errorf("kernel: atanl requires unsupported x86 long double ABI")
	} else {
		registerSymbol(&_atanlSymbol, &_atanlErr, frameworkHandle, "atanl", "10.10")
	}
	registerSymbol(&_backtraceSymbol, &_backtraceErr, frameworkHandle, "backtrace", "10.12")
	registerSymbol(&_bcmpSymbol, &_bcmpErr, frameworkHandle, "bcmp", "10.0")
	registerSymbol(&_bcopySymbol, &_bcopyErr, frameworkHandle, "bcopy", "10.0")
	registerSymbol(&_bzeroSymbol, &_bzeroErr, frameworkHandle, "bzero", "10.0")
	registerSymbol(&_cbrtSymbol, &_cbrtErr, frameworkHandle, "cbrt", "10.10")
	registerSymbol(&_cbrtfSymbol, &_cbrtfErr, frameworkHandle, "cbrtf", "10.10")
	if runtime.GOARCH == "amd64" {
		_cbrtlErr = fmt.Errorf("kernel: cbrtl requires unsupported x86 long double ABI")
	} else {
		registerSymbol(&_cbrtlSymbol, &_cbrtlErr, frameworkHandle, "cbrtl", "10.10")
	}
	registerSymbol(&_ceilSymbol, &_ceilErr, frameworkHandle, "ceil", "10.10")
	registerSymbol(&_ceilfSymbol, &_ceilfErr, frameworkHandle, "ceilf", "10.10")
	if runtime.GOARCH == "amd64" {
		_ceillErr = fmt.Errorf("kernel: ceill requires unsupported x86 long double ABI")
	} else {
		registerSymbol(&_ceillSymbol, &_ceillErr, frameworkHandle, "ceill", "10.10")
	}
	registerFunc(&_clock_alarm, &_clock_alarmErr, frameworkHandle, "clock_alarm", "10.0")
	registerFunc(&_clock_alarm_reply, &_clock_alarm_replyErr, frameworkHandle, "clock_alarm_reply", "10.0")
	registerSymbol(&_clock_get_attributesSymbol, &_clock_get_attributesErr, frameworkHandle, "clock_get_attributes", "10.0")
	registerSymbol(&_clock_get_timeSymbol, &_clock_get_timeErr, frameworkHandle, "clock_get_time", "10.0")
	registerSymbol(&_clock_set_attributesSymbol, &_clock_set_attributesErr, frameworkHandle, "clock_set_attributes", "10.0")
	registerFunc(&_clock_set_time, &_clock_set_timeErr, frameworkHandle, "clock_set_time", "10.0")
	registerSymbol(&_clock_sleep_trapSymbol, &_clock_sleep_trapErr, frameworkHandle, "clock_sleep_trap", "")
	registerSymbol(&_copysignSymbol, &_copysignErr, frameworkHandle, "copysign", "10.10")
	registerSymbol(&_copysignfSymbol, &_copysignfErr, frameworkHandle, "copysignf", "10.10")
	if runtime.GOARCH == "amd64" {
		_copysignlErr = fmt.Errorf("kernel: copysignl requires unsupported x86 long double ABI")
	} else {
		registerSymbol(&_copysignlSymbol, &_copysignlErr, frameworkHandle, "copysignl", "10.10")
	}
	registerSymbol(&_cosSymbol, &_cosErr, frameworkHandle, "cos", "10.10")
	registerSymbol(&_cosfSymbol, &_cosfErr, frameworkHandle, "cosf", "10.10")
	registerSymbol(&_coshSymbol, &_coshErr, frameworkHandle, "cosh", "10.10")
	registerSymbol(&_coshfSymbol, &_coshfErr, frameworkHandle, "coshf", "10.10")
	if runtime.GOARCH == "amd64" {
		_coshlErr = fmt.Errorf("kernel: coshl requires unsupported x86 long double ABI")
	} else {
		registerSymbol(&_coshlSymbol, &_coshlErr, frameworkHandle, "coshl", "10.10")
	}
	if runtime.GOARCH == "amd64" {
		_coslErr = fmt.Errorf("kernel: cosl requires unsupported x86 long double ABI")
	} else {
		registerSymbol(&_coslSymbol, &_coslErr, frameworkHandle, "cosl", "10.10")
	}
	registerSymbol(&_debug_control_port_for_pidSymbol, &_debug_control_port_for_pidErr, frameworkHandle, "debug_control_port_for_pid", "")
	registerSymbol(&_erfSymbol, &_erfErr, frameworkHandle, "erf", "10.10")
	registerSymbol(&_erfcSymbol, &_erfcErr, frameworkHandle, "erfc", "10.10")
	registerSymbol(&_erfcfSymbol, &_erfcfErr, frameworkHandle, "erfcf", "10.10")
	if runtime.GOARCH == "amd64" {
		_erfclErr = fmt.Errorf("kernel: erfcl requires unsupported x86 long double ABI")
	} else {
		registerSymbol(&_erfclSymbol, &_erfclErr, frameworkHandle, "erfcl", "10.10")
	}
	registerSymbol(&_erffSymbol, &_erffErr, frameworkHandle, "erff", "10.10")
	if runtime.GOARCH == "amd64" {
		_erflErr = fmt.Errorf("kernel: erfl requires unsupported x86 long double ABI")
	} else {
		registerSymbol(&_erflSymbol, &_erflErr, frameworkHandle, "erfl", "10.10")
	}
	registerSymbol(&_etap_trace_threadSymbol, &_etap_trace_threadErr, frameworkHandle, "etap_trace_thread", "10.0")
	registerSymbol(&_exc_serverSymbol, &_exc_serverErr, frameworkHandle, "exc_server", "10.0")
	registerSymbol(&_exc_server_routineSymbol, &_exc_server_routineErr, frameworkHandle, "exc_server_routine", "10.0")
	registerSymbol(&_expSymbol, &_expErr, frameworkHandle, "exp", "10.10")
	registerSymbol(&_exp2Symbol, &_exp2Err, frameworkHandle, "exp2", "10.10")
	registerSymbol(&_exp2fSymbol, &_exp2fErr, frameworkHandle, "exp2f", "10.10")
	if runtime.GOARCH == "amd64" {
		_exp2lErr = fmt.Errorf("kernel: exp2l requires unsupported x86 long double ABI")
	} else {
		registerSymbol(&_exp2lSymbol, &_exp2lErr, frameworkHandle, "exp2l", "10.10")
	}
	registerSymbol(&_expfSymbol, &_expfErr, frameworkHandle, "expf", "10.9")
	if runtime.GOARCH == "amd64" {
		_explErr = fmt.Errorf("kernel: expl requires unsupported x86 long double ABI")
	} else {
		registerSymbol(&_explSymbol, &_explErr, frameworkHandle, "expl", "10.10")
	}
	registerSymbol(&_expm1Symbol, &_expm1Err, frameworkHandle, "expm1", "10.10")
	registerSymbol(&_expm1fSymbol, &_expm1fErr, frameworkHandle, "expm1f", "10.10")
	if runtime.GOARCH == "amd64" {
		_expm1lErr = fmt.Errorf("kernel: expm1l requires unsupported x86 long double ABI")
	} else {
		registerSymbol(&_expm1lSymbol, &_expm1lErr, frameworkHandle, "expm1l", "10.10")
	}
	registerSymbol(&_fabsSymbol, &_fabsErr, frameworkHandle, "fabs", "10.10")
	registerSymbol(&_fabsfSymbol, &_fabsfErr, frameworkHandle, "fabsf", "10.10")
	if runtime.GOARCH == "amd64" {
		_fabslErr = fmt.Errorf("kernel: fabsl requires unsupported x86 long double ABI")
	} else {
		registerSymbol(&_fabslSymbol, &_fabslErr, frameworkHandle, "fabsl", "10.10")
	}
	registerSymbol(&_fdimSymbol, &_fdimErr, frameworkHandle, "fdim", "10.10")
	registerSymbol(&_fdimfSymbol, &_fdimfErr, frameworkHandle, "fdimf", "10.10")
	if runtime.GOARCH == "amd64" {
		_fdimlErr = fmt.Errorf("kernel: fdiml requires unsupported x86 long double ABI")
	} else {
		registerSymbol(&_fdimlSymbol, &_fdimlErr, frameworkHandle, "fdiml", "10.10")
	}
	registerSymbol(&_ffsSymbol, &_ffsErr, frameworkHandle, "ffs", "10.0")
	registerSymbol(&_ffsllSymbol, &_ffsllErr, frameworkHandle, "ffsll", "10.13")
	registerSymbol(&_floorSymbol, &_floorErr, frameworkHandle, "floor", "10.10")
	registerSymbol(&_floorfSymbol, &_floorfErr, frameworkHandle, "floorf", "10.10")
	if runtime.GOARCH == "amd64" {
		_floorlErr = fmt.Errorf("kernel: floorl requires unsupported x86 long double ABI")
	} else {
		registerSymbol(&_floorlSymbol, &_floorlErr, frameworkHandle, "floorl", "10.10")
	}
	registerSymbol(&_flsSymbol, &_flsErr, frameworkHandle, "fls", "10.13")
	registerSymbol(&_flsllSymbol, &_flsllErr, frameworkHandle, "flsll", "10.13")
	registerSymbol(&_fmaSymbol, &_fmaErr, frameworkHandle, "fma", "10.10")
	registerSymbol(&_fmafSymbol, &_fmafErr, frameworkHandle, "fmaf", "10.10")
	if runtime.GOARCH == "amd64" {
		_fmalErr = fmt.Errorf("kernel: fmal requires unsupported x86 long double ABI")
	} else {
		registerSymbol(&_fmalSymbol, &_fmalErr, frameworkHandle, "fmal", "10.10")
	}
	registerSymbol(&_fmaxSymbol, &_fmaxErr, frameworkHandle, "fmax", "10.10")
	registerSymbol(&_fmaxfSymbol, &_fmaxfErr, frameworkHandle, "fmaxf", "10.10")
	if runtime.GOARCH == "amd64" {
		_fmaxlErr = fmt.Errorf("kernel: fmaxl requires unsupported x86 long double ABI")
	} else {
		registerSymbol(&_fmaxlSymbol, &_fmaxlErr, frameworkHandle, "fmaxl", "10.10")
	}
	registerSymbol(&_fminSymbol, &_fminErr, frameworkHandle, "fmin", "10.10")
	registerSymbol(&_fminfSymbol, &_fminfErr, frameworkHandle, "fminf", "10.10")
	if runtime.GOARCH == "amd64" {
		_fminlErr = fmt.Errorf("kernel: fminl requires unsupported x86 long double ABI")
	} else {
		registerSymbol(&_fminlSymbol, &_fminlErr, frameworkHandle, "fminl", "10.10")
	}
	registerSymbol(&_fmodSymbol, &_fmodErr, frameworkHandle, "fmod", "10.10")
	registerSymbol(&_fmodfSymbol, &_fmodfErr, frameworkHandle, "fmodf", "10.10")
	if runtime.GOARCH == "amd64" {
		_fmodlErr = fmt.Errorf("kernel: fmodl requires unsupported x86 long double ABI")
	} else {
		registerSymbol(&_fmodlSymbol, &_fmodlErr, frameworkHandle, "fmodl", "10.10")
	}
	registerSymbol(&_frexpSymbol, &_frexpErr, frameworkHandle, "frexp", "10.10")
	registerSymbol(&_frexpfSymbol, &_frexpfErr, frameworkHandle, "frexpf", "10.10")
	if runtime.GOARCH == "amd64" {
		_frexplErr = fmt.Errorf("kernel: frexpl requires unsupported x86 long double ABI")
	} else {
		registerSymbol(&_frexplSymbol, &_frexplErr, frameworkHandle, "frexpl", "10.10")
	}
	registerFunc(&_host_create_mach_voucher, &_host_create_mach_voucherErr, frameworkHandle, "host_create_mach_voucher", "10.10")
	registerFunc(&_host_create_mach_voucher_trap, &_host_create_mach_voucher_trapErr, frameworkHandle, "host_create_mach_voucher_trap", "")
	registerSymbol(&_host_default_memory_managerSymbol, &_host_default_memory_managerErr, frameworkHandle, "host_default_memory_manager", "10.0")
	registerSymbol(&_host_get_UNDServerSymbol, &_host_get_UNDServerErr, frameworkHandle, "host_get_UNDServer", "10.0")
	registerSymbol(&_host_get_boot_infoSymbol, &_host_get_boot_infoErr, frameworkHandle, "host_get_boot_info", "10.0")
	registerSymbol(&_host_get_clock_controlSymbol, &_host_get_clock_controlErr, frameworkHandle, "host_get_clock_control", "10.0")
	registerSymbol(&_host_get_clock_serviceSymbol, &_host_get_clock_serviceErr, frameworkHandle, "host_get_clock_service", "10.0")
	registerSymbol(&_host_get_exception_portsSymbol, &_host_get_exception_portsErr, frameworkHandle, "host_get_exception_ports", "10.0")
	registerSymbol(&_host_get_io_mainSymbol, &_host_get_io_mainErr, frameworkHandle, "host_get_io_main", "13.0")
	registerSymbol(&_host_get_special_portSymbol, &_host_get_special_portErr, frameworkHandle, "host_get_special_port", "10.0")
	registerSymbol(&_host_infoSymbol, &_host_infoErr, frameworkHandle, "host_info", "10.0")
	registerSymbol(&_host_kernel_versionSymbol, &_host_kernel_versionErr, frameworkHandle, "host_kernel_version", "10.0")
	registerSymbol(&_host_lockgroup_infoSymbol, &_host_lockgroup_infoErr, frameworkHandle, "host_lockgroup_info", "10.4")
	registerSymbol(&_host_page_sizeSymbol, &_host_page_sizeErr, frameworkHandle, "host_page_size", "10.0")
	registerSymbol(&_host_priv_statisticsSymbol, &_host_priv_statisticsErr, frameworkHandle, "host_priv_statistics", "10.0")
	registerSymbol(&_host_processor_infoSymbol, &_host_processor_infoErr, frameworkHandle, "host_processor_info", "10.0")
	registerSymbol(&_host_processor_set_privSymbol, &_host_processor_set_privErr, frameworkHandle, "host_processor_set_priv", "10.0")
	registerSymbol(&_host_processor_setsSymbol, &_host_processor_setsErr, frameworkHandle, "host_processor_sets", "10.0")
	registerSymbol(&_host_processorsSymbol, &_host_processorsErr, frameworkHandle, "host_processors", "10.0")
	registerSymbol(&_host_rebootSymbol, &_host_rebootErr, frameworkHandle, "host_reboot", "10.0")
	registerSymbol(&_host_register_mach_voucher_attr_managerSymbol, &_host_register_mach_voucher_attr_managerErr, frameworkHandle, "host_register_mach_voucher_attr_manager", "10.10")
	registerSymbol(&_host_register_well_known_mach_voucher_attr_managerSymbol, &_host_register_well_known_mach_voucher_attr_managerErr, frameworkHandle, "host_register_well_known_mach_voucher_attr_manager", "10.10")
	registerSymbol(&_host_request_notificationSymbol, &_host_request_notificationErr, frameworkHandle, "host_request_notification", "10.3")
	registerFunc(&_host_security_create_task_token, &_host_security_create_task_tokenErr, frameworkHandle, "host_security_create_task_token", "10.0")
	registerFunc(&_host_security_set_task_token, &_host_security_set_task_tokenErr, frameworkHandle, "host_security_set_task_token", "10.0")
	registerSymbol(&_host_selfSymbol, &_host_selfErr, frameworkHandle, "host_self", "10.0")
	registerSymbol(&_host_set_UNDServerSymbol, &_host_set_UNDServerErr, frameworkHandle, "host_set_UNDServer", "10.0")
	registerSymbol(&_host_set_atm_diagnostic_flagSymbol, &_host_set_atm_diagnostic_flagErr, frameworkHandle, "host_set_atm_diagnostic_flag", "10.11")
	registerSymbol(&_host_set_exception_portsSymbol, &_host_set_exception_portsErr, frameworkHandle, "host_set_exception_ports", "10.0")
	registerSymbol(&_host_set_multiuser_config_flagsSymbol, &_host_set_multiuser_config_flagsErr, frameworkHandle, "host_set_multiuser_config_flags", "10.11.4")
	registerSymbol(&_host_set_special_portSymbol, &_host_set_special_portErr, frameworkHandle, "host_set_special_port", "10.0")
	registerSymbol(&_host_statisticsSymbol, &_host_statisticsErr, frameworkHandle, "host_statistics", "10.0")
	registerSymbol(&_host_statistics64Symbol, &_host_statistics64Err, frameworkHandle, "host_statistics64", "10.6")
	registerSymbol(&_host_swap_exception_portsSymbol, &_host_swap_exception_portsErr, frameworkHandle, "host_swap_exception_ports", "10.0")
	registerSymbol(&_host_virtual_physical_table_infoSymbol, &_host_virtual_physical_table_infoErr, frameworkHandle, "host_virtual_physical_table_info", "10.0")
	registerSymbol(&_hypotSymbol, &_hypotErr, frameworkHandle, "hypot", "10.10")
	registerSymbol(&_hypotfSymbol, &_hypotfErr, frameworkHandle, "hypotf", "10.10")
	if runtime.GOARCH == "amd64" {
		_hypotlErr = fmt.Errorf("kernel: hypotl requires unsupported x86 long double ABI")
	} else {
		registerSymbol(&_hypotlSymbol, &_hypotlErr, frameworkHandle, "hypotl", "10.10")
	}
	registerSymbol(&_ilogbSymbol, &_ilogbErr, frameworkHandle, "ilogb", "10.10")
	registerSymbol(&_ilogbfSymbol, &_ilogbfErr, frameworkHandle, "ilogbf", "10.10")
	if runtime.GOARCH == "amd64" {
		_ilogblErr = fmt.Errorf("kernel: ilogbl requires unsupported x86 long double ABI")
	} else {
		registerSymbol(&_ilogblSymbol, &_ilogblErr, frameworkHandle, "ilogbl", "10.10")
	}
	registerFunc(&_inet_aton, &_inet_atonErr, frameworkHandle, "inet_aton", "10.9")
	registerSymbol(&_inet_ntopSymbol, &_inet_ntopErr, frameworkHandle, "inet_ntop", "10.4")
	registerSymbol(&_insqueSymbol, &_insqueErr, frameworkHandle, "insque", "10.0")
	registerSymbol(&_j0Symbol, &_j0Err, frameworkHandle, "j0", "10.0")
	registerSymbol(&_j1Symbol, &_j1Err, frameworkHandle, "j1", "10.0")
	registerSymbol(&_jnSymbol, &_jnErr, frameworkHandle, "jn", "10.0")
	registerSymbol(&_kdebug_timestampSymbol, &_kdebug_timestampErr, frameworkHandle, "kdebug_timestamp", "12.0")
	registerSymbol(&_kdebug_timestamp_from_absoluteSymbol, &_kdebug_timestamp_from_absoluteErr, frameworkHandle, "kdebug_timestamp_from_absolute", "12.0")
	registerSymbol(&_kdebug_timestamp_from_continuousSymbol, &_kdebug_timestamp_from_continuousErr, frameworkHandle, "kdebug_timestamp_from_continuous", "12.0")
	registerSymbol(&_kdebug_using_continuous_timeSymbol, &_kdebug_using_continuous_timeErr, frameworkHandle, "kdebug_using_continuous_time", "10.15")
	registerSymbol(&_keventFuncSymbol, &_keventFuncErr, frameworkHandle, "kevent", "")
	registerSymbol(&_kevent64Symbol, &_kevent64Err, frameworkHandle, "kevent64", "")
	registerSymbol(&_kext_requestSymbol, &_kext_requestErr, frameworkHandle, "kext_request", "10.6")
	registerSymbol(&_kmod_controlSymbol, &_kmod_controlErr, frameworkHandle, "kmod_control", "10.0")
	registerSymbol(&_kmod_createSymbol, &_kmod_createErr, frameworkHandle, "kmod_create", "10.0")
	registerSymbol(&_kmod_destroySymbol, &_kmod_destroyErr, frameworkHandle, "kmod_destroy", "10.0")
	registerSymbol(&_kmod_get_infoSymbol, &_kmod_get_infoErr, frameworkHandle, "kmod_get_info", "10.0")
	registerSymbol(&_kqueueSymbol, &_kqueueErr, frameworkHandle, "kqueue", "")
	registerSymbol(&_ldexpSymbol, &_ldexpErr, frameworkHandle, "ldexp", "10.10")
	registerSymbol(&_ldexpfSymbol, &_ldexpfErr, frameworkHandle, "ldexpf", "10.10")
	if runtime.GOARCH == "amd64" {
		_ldexplErr = fmt.Errorf("kernel: ldexpl requires unsupported x86 long double ABI")
	} else {
		registerSymbol(&_ldexplSymbol, &_ldexplErr, frameworkHandle, "ldexpl", "10.10")
	}
	registerSymbol(&_lgammaSymbol, &_lgammaErr, frameworkHandle, "lgamma", "10.10")
	registerSymbol(&_lgammafSymbol, &_lgammafErr, frameworkHandle, "lgammaf", "10.10")
	if runtime.GOARCH == "amd64" {
		_lgammalErr = fmt.Errorf("kernel: lgammal requires unsupported x86 long double ABI")
	} else {
		registerSymbol(&_lgammalSymbol, &_lgammalErr, frameworkHandle, "lgammal", "10.10")
	}
	registerSymbol(&_llrintSymbol, &_llrintErr, frameworkHandle, "llrint", "10.10")
	registerSymbol(&_llrintfSymbol, &_llrintfErr, frameworkHandle, "llrintf", "10.10")
	if runtime.GOARCH == "amd64" {
		_llrintlErr = fmt.Errorf("kernel: llrintl requires unsupported x86 long double ABI")
	} else {
		registerSymbol(&_llrintlSymbol, &_llrintlErr, frameworkHandle, "llrintl", "10.10")
	}
	registerSymbol(&_llroundSymbol, &_llroundErr, frameworkHandle, "llround", "10.10")
	registerSymbol(&_llroundfSymbol, &_llroundfErr, frameworkHandle, "llroundf", "10.10")
	if runtime.GOARCH == "amd64" {
		_llroundlErr = fmt.Errorf("kernel: llroundl requires unsupported x86 long double ABI")
	} else {
		registerSymbol(&_llroundlSymbol, &_llroundlErr, frameworkHandle, "llroundl", "10.10")
	}
	registerSymbol(&_lock_set_createSymbol, &_lock_set_createErr, frameworkHandle, "lock_set_create", "10.0")
	registerSymbol(&_lock_set_destroySymbol, &_lock_set_destroyErr, frameworkHandle, "lock_set_destroy", "10.0")
	registerSymbol(&_log10Symbol, &_log10Err, frameworkHandle, "log10", "10.10")
	registerSymbol(&_log10fSymbol, &_log10fErr, frameworkHandle, "log10f", "10.9")
	if runtime.GOARCH == "amd64" {
		_log10lErr = fmt.Errorf("kernel: log10l requires unsupported x86 long double ABI")
	} else {
		registerSymbol(&_log10lSymbol, &_log10lErr, frameworkHandle, "log10l", "10.10")
	}
	registerSymbol(&_log1pSymbol, &_log1pErr, frameworkHandle, "log1p", "10.10")
	registerSymbol(&_log1pfSymbol, &_log1pfErr, frameworkHandle, "log1pf", "10.10")
	if runtime.GOARCH == "amd64" {
		_log1plErr = fmt.Errorf("kernel: log1pl requires unsupported x86 long double ABI")
	} else {
		registerSymbol(&_log1plSymbol, &_log1plErr, frameworkHandle, "log1pl", "10.10")
	}
	registerSymbol(&_log2Symbol, &_log2Err, frameworkHandle, "log2", "10.10")
	registerSymbol(&_log2fSymbol, &_log2fErr, frameworkHandle, "log2f", "10.10")
	if runtime.GOARCH == "amd64" {
		_log2lErr = fmt.Errorf("kernel: log2l requires unsupported x86 long double ABI")
	} else {
		registerSymbol(&_log2lSymbol, &_log2lErr, frameworkHandle, "log2l", "10.10")
	}
	registerSymbol(&_logbSymbol, &_logbErr, frameworkHandle, "logb", "10.10")
	registerSymbol(&_logbfSymbol, &_logbfErr, frameworkHandle, "logbf", "10.10")
	if runtime.GOARCH == "amd64" {
		_logblErr = fmt.Errorf("kernel: logbl requires unsupported x86 long double ABI")
	} else {
		registerSymbol(&_logblSymbol, &_logblErr, frameworkHandle, "logbl", "10.10")
	}
	registerSymbol(&_logfSymbol, &_logfErr, frameworkHandle, "logf", "10.9")
	if runtime.GOARCH == "amd64" {
		_loglErr = fmt.Errorf("kernel: logl requires unsupported x86 long double ABI")
	} else {
		registerSymbol(&_loglSymbol, &_loglErr, frameworkHandle, "logl", "10.10")
	}
	registerSymbol(&_lrintSymbol, &_lrintErr, frameworkHandle, "lrint", "10.10")
	registerSymbol(&_lrintfSymbol, &_lrintfErr, frameworkHandle, "lrintf", "10.10")
	if runtime.GOARCH == "amd64" {
		_lrintlErr = fmt.Errorf("kernel: lrintl requires unsupported x86 long double ABI")
	} else {
		registerSymbol(&_lrintlSymbol, &_lrintlErr, frameworkHandle, "lrintl", "10.10")
	}
	registerSymbol(&_lroundSymbol, &_lroundErr, frameworkHandle, "lround", "10.10")
	registerSymbol(&_lroundfSymbol, &_lroundfErr, frameworkHandle, "lroundf", "10.10")
	if runtime.GOARCH == "amd64" {
		_lroundlErr = fmt.Errorf("kernel: lroundl requires unsupported x86 long double ABI")
	} else {
		registerSymbol(&_lroundlSymbol, &_lroundlErr, frameworkHandle, "lroundl", "10.10")
	}
	registerSymbol(&_mach_absolute_timeSymbol, &_mach_absolute_timeErr, frameworkHandle, "mach_absolute_time", "10.0")
	registerSymbol(&_mach_approximate_timeSymbol, &_mach_approximate_timeErr, frameworkHandle, "mach_approximate_time", "10.10")
	registerSymbol(&_mach_continuous_approximate_timeSymbol, &_mach_continuous_approximate_timeErr, frameworkHandle, "mach_continuous_approximate_time", "10.12")
	registerSymbol(&_mach_continuous_timeSymbol, &_mach_continuous_timeErr, frameworkHandle, "mach_continuous_time", "10.12")
	registerSymbol(&_mach_generate_activity_idSymbol, &_mach_generate_activity_idErr, frameworkHandle, "mach_generate_activity_id", "")
	registerSymbol(&_mach_host_selfSymbol, &_mach_host_selfErr, frameworkHandle, "mach_host_self", "")
	registerSymbol(&_mach_make_memory_entrySymbol, &_mach_make_memory_entryErr, frameworkHandle, "mach_make_memory_entry", "10.0")
	registerSymbol(&_mach_make_memory_entry_64Symbol, &_mach_make_memory_entry_64Err, frameworkHandle, "mach_make_memory_entry_64", "10.0")
	registerSymbol(&_mach_memory_entry_access_trackingSymbol, &_mach_memory_entry_access_trackingErr, frameworkHandle, "mach_memory_entry_access_tracking", "10.14")
	registerSymbol(&_mach_memory_entry_ownershipSymbol, &_mach_memory_entry_ownershipErr, frameworkHandle, "mach_memory_entry_ownership", "10.15")
	registerSymbol(&_mach_memory_entry_purgable_controlSymbol, &_mach_memory_entry_purgable_controlErr, frameworkHandle, "mach_memory_entry_purgable_control", "10.14")
	registerSymbol(&_mach_memory_infoSymbol, &_mach_memory_infoErr, frameworkHandle, "mach_memory_info", "10.11")
	registerSymbol(&_mach_memory_object_memory_entrySymbol, &_mach_memory_object_memory_entryErr, frameworkHandle, "mach_memory_object_memory_entry", "10.0")
	registerSymbol(&_mach_memory_object_memory_entry_64Symbol, &_mach_memory_object_memory_entry_64Err, frameworkHandle, "mach_memory_object_memory_entry_64", "10.0")
	registerSymbol(&_mach_msgSymbol, &_mach_msgErr, frameworkHandle, "mach_msg", "")
	registerSymbol(&_mach_msg_overwriteSymbol, &_mach_msg_overwriteErr, frameworkHandle, "mach_msg_overwrite", "10.0")
	registerSymbol(&_mach_port_allocateSymbol, &_mach_port_allocateErr, frameworkHandle, "mach_port_allocate", "10.0")
	registerSymbol(&_mach_port_allocate_fullSymbol, &_mach_port_allocate_fullErr, frameworkHandle, "mach_port_allocate_full", "10.0")
	registerSymbol(&_mach_port_allocate_nameSymbol, &_mach_port_allocate_nameErr, frameworkHandle, "mach_port_allocate_name", "10.0")
	registerSymbol(&_mach_port_allocate_qosSymbol, &_mach_port_allocate_qosErr, frameworkHandle, "mach_port_allocate_qos", "10.0")
	registerSymbol(&_mach_port_assert_attributesSymbol, &_mach_port_assert_attributesErr, frameworkHandle, "mach_port_assert_attributes", "12.0")
	registerSymbol(&_mach_port_constructSymbol, &_mach_port_constructErr, frameworkHandle, "mach_port_construct", "10.9")
	registerSymbol(&_mach_port_deallocateSymbol, &_mach_port_deallocateErr, frameworkHandle, "mach_port_deallocate", "10.0")
	registerSymbol(&_mach_port_destroySymbol, &_mach_port_destroyErr, frameworkHandle, "mach_port_destroy", "10.0")
	registerSymbol(&_mach_port_destructSymbol, &_mach_port_destructErr, frameworkHandle, "mach_port_destruct", "10.9")
	registerSymbol(&_mach_port_dnrequest_infoSymbol, &_mach_port_dnrequest_infoErr, frameworkHandle, "mach_port_dnrequest_info", "10.0")
	registerSymbol(&_mach_port_extract_memberSymbol, &_mach_port_extract_memberErr, frameworkHandle, "mach_port_extract_member", "10.0")
	registerSymbol(&_mach_port_extract_rightSymbol, &_mach_port_extract_rightErr, frameworkHandle, "mach_port_extract_right", "10.0")
	registerSymbol(&_mach_port_get_attributesSymbol, &_mach_port_get_attributesErr, frameworkHandle, "mach_port_get_attributes", "10.0")
	registerSymbol(&_mach_port_get_contextSymbol, &_mach_port_get_contextErr, frameworkHandle, "mach_port_get_context", "10.6")
	registerSymbol(&_mach_port_get_refsSymbol, &_mach_port_get_refsErr, frameworkHandle, "mach_port_get_refs", "10.0")
	registerSymbol(&_mach_port_get_service_port_infoSymbol, &_mach_port_get_service_port_infoErr, frameworkHandle, "mach_port_get_service_port_info", "12.0")
	registerSymbol(&_mach_port_get_set_statusSymbol, &_mach_port_get_set_statusErr, frameworkHandle, "mach_port_get_set_status", "10.0")
	registerSymbol(&_mach_port_get_srightsSymbol, &_mach_port_get_srightsErr, frameworkHandle, "mach_port_get_srights", "10.0")
	registerSymbol(&_mach_port_guardSymbol, &_mach_port_guardErr, frameworkHandle, "mach_port_guard", "10.9")
	registerSymbol(&_mach_port_guard_with_flagsSymbol, &_mach_port_guard_with_flagsErr, frameworkHandle, "mach_port_guard_with_flags", "10.15")
	registerSymbol(&_mach_port_insert_memberSymbol, &_mach_port_insert_memberErr, frameworkHandle, "mach_port_insert_member", "10.0")
	registerSymbol(&_mach_port_insert_rightSymbol, &_mach_port_insert_rightErr, frameworkHandle, "mach_port_insert_right", "10.0")
	registerSymbol(&_mach_port_is_connection_for_serviceSymbol, &_mach_port_is_connection_for_serviceErr, frameworkHandle, "mach_port_is_connection_for_service", "12.0")
	registerSymbol(&_mach_port_kernel_objectSymbol, &_mach_port_kernel_objectErr, frameworkHandle, "mach_port_kernel_object", "10.0")
	registerSymbol(&_mach_port_kobjectSymbol, &_mach_port_kobjectErr, frameworkHandle, "mach_port_kobject", "10.6")
	registerSymbol(&_mach_port_kobject_descriptionSymbol, &_mach_port_kobject_descriptionErr, frameworkHandle, "mach_port_kobject_description", "10.15.4")
	registerSymbol(&_mach_port_mod_refsSymbol, &_mach_port_mod_refsErr, frameworkHandle, "mach_port_mod_refs", "10.0")
	registerSymbol(&_mach_port_move_memberSymbol, &_mach_port_move_memberErr, frameworkHandle, "mach_port_move_member", "10.0")
	registerSymbol(&_mach_port_namesSymbol, &_mach_port_namesErr, frameworkHandle, "mach_port_names", "10.0")
	registerSymbol(&_mach_port_peekSymbol, &_mach_port_peekErr, frameworkHandle, "mach_port_peek", "10.9")
	registerSymbol(&_mach_port_renameSymbol, &_mach_port_renameErr, frameworkHandle, "mach_port_rename", "10.0")
	registerSymbol(&_mach_port_request_notificationSymbol, &_mach_port_request_notificationErr, frameworkHandle, "mach_port_request_notification", "10.0")
	registerSymbol(&_mach_port_set_attributesSymbol, &_mach_port_set_attributesErr, frameworkHandle, "mach_port_set_attributes", "10.0")
	registerSymbol(&_mach_port_set_contextSymbol, &_mach_port_set_contextErr, frameworkHandle, "mach_port_set_context", "10.6")
	registerSymbol(&_mach_port_set_mscountSymbol, &_mach_port_set_mscountErr, frameworkHandle, "mach_port_set_mscount", "10.0")
	registerSymbol(&_mach_port_set_seqnoSymbol, &_mach_port_set_seqnoErr, frameworkHandle, "mach_port_set_seqno", "10.0")
	registerSymbol(&_mach_port_space_basic_infoSymbol, &_mach_port_space_basic_infoErr, frameworkHandle, "mach_port_space_basic_info", "10.10")
	registerSymbol(&_mach_port_space_infoSymbol, &_mach_port_space_infoErr, frameworkHandle, "mach_port_space_info", "10.0")
	registerSymbol(&_mach_port_swap_guardSymbol, &_mach_port_swap_guardErr, frameworkHandle, "mach_port_swap_guard", "10.15")
	registerSymbol(&_mach_port_typeSymbol, &_mach_port_typeErr, frameworkHandle, "mach_port_type", "10.0")
	registerSymbol(&_mach_port_unguardSymbol, &_mach_port_unguardErr, frameworkHandle, "mach_port_unguard", "10.9")
	registerSymbol(&_mach_task_is_selfSymbol, &_mach_task_is_selfErr, frameworkHandle, "mach_task_is_self", "11.3")
	registerSymbol(&_mach_task_selfSymbol, &_mach_task_selfErr, frameworkHandle, "mach_task_self", "")
	registerSymbol(&_mach_thread_selfSymbol, &_mach_thread_selfErr, frameworkHandle, "mach_thread_self", "")
	registerSymbol(&_mach_vm_allocateSymbol, &_mach_vm_allocateErr, frameworkHandle, "mach_vm_allocate", "10.4")
	registerSymbol(&_mach_vm_behavior_setSymbol, &_mach_vm_behavior_setErr, frameworkHandle, "mach_vm_behavior_set", "10.4")
	registerSymbol(&_mach_vm_copySymbol, &_mach_vm_copyErr, frameworkHandle, "mach_vm_copy", "10.4")
	registerSymbol(&_mach_vm_deallocateSymbol, &_mach_vm_deallocateErr, frameworkHandle, "mach_vm_deallocate", "10.4")
	registerSymbol(&_mach_vm_deferred_reclamation_buffer_allocateSymbol, &_mach_vm_deferred_reclamation_buffer_allocateErr, frameworkHandle, "mach_vm_deferred_reclamation_buffer_allocate", "15.4")
	registerSymbol(&_mach_vm_deferred_reclamation_buffer_flushSymbol, &_mach_vm_deferred_reclamation_buffer_flushErr, frameworkHandle, "mach_vm_deferred_reclamation_buffer_flush", "15.4")
	registerSymbol(&_mach_vm_deferred_reclamation_buffer_resizeSymbol, &_mach_vm_deferred_reclamation_buffer_resizeErr, frameworkHandle, "mach_vm_deferred_reclamation_buffer_resize", "15.4")
	registerSymbol(&_mach_vm_inheritSymbol, &_mach_vm_inheritErr, frameworkHandle, "mach_vm_inherit", "10.4")
	registerSymbol(&_mach_vm_machine_attributeSymbol, &_mach_vm_machine_attributeErr, frameworkHandle, "mach_vm_machine_attribute", "10.4")
	registerSymbol(&_mach_vm_mapSymbol, &_mach_vm_mapErr, frameworkHandle, "mach_vm_map", "10.4")
	registerSymbol(&_mach_vm_msyncSymbol, &_mach_vm_msyncErr, frameworkHandle, "mach_vm_msync", "10.4")
	registerSymbol(&_mach_vm_page_infoSymbol, &_mach_vm_page_infoErr, frameworkHandle, "mach_vm_page_info", "10.6")
	registerSymbol(&_mach_vm_page_querySymbol, &_mach_vm_page_queryErr, frameworkHandle, "mach_vm_page_query", "10.4")
	registerSymbol(&_mach_vm_page_range_querySymbol, &_mach_vm_page_range_queryErr, frameworkHandle, "mach_vm_page_range_query", "10.13")
	registerSymbol(&_mach_vm_protectSymbol, &_mach_vm_protectErr, frameworkHandle, "mach_vm_protect", "10.4")
	registerSymbol(&_mach_vm_purgable_controlSymbol, &_mach_vm_purgable_controlErr, frameworkHandle, "mach_vm_purgable_control", "10.5")
	registerSymbol(&_mach_vm_range_createSymbol, &_mach_vm_range_createErr, frameworkHandle, "mach_vm_range_create", "14.0")
	registerSymbol(&_mach_vm_readSymbol, &_mach_vm_readErr, frameworkHandle, "mach_vm_read", "10.4")
	registerSymbol(&_mach_vm_read_listSymbol, &_mach_vm_read_listErr, frameworkHandle, "mach_vm_read_list", "10.4")
	registerSymbol(&_mach_vm_read_overwriteSymbol, &_mach_vm_read_overwriteErr, frameworkHandle, "mach_vm_read_overwrite", "10.4")
	registerSymbol(&_mach_vm_reclaim_update_kernel_accounting_trapSymbol, &_mach_vm_reclaim_update_kernel_accounting_trapErr, frameworkHandle, "mach_vm_reclaim_update_kernel_accounting_trap", "")
	registerSymbol(&_mach_vm_regionSymbol, &_mach_vm_regionErr, frameworkHandle, "mach_vm_region", "10.4")
	registerSymbol(&_mach_vm_region_recurseSymbol, &_mach_vm_region_recurseErr, frameworkHandle, "mach_vm_region_recurse", "10.4")
	registerSymbol(&_mach_vm_remapSymbol, &_mach_vm_remapErr, frameworkHandle, "mach_vm_remap", "10.4")
	registerSymbol(&_mach_vm_remap_newSymbol, &_mach_vm_remap_newErr, frameworkHandle, "mach_vm_remap_new", "11.3")
	registerSymbol(&_mach_vm_wireSymbol, &_mach_vm_wireErr, frameworkHandle, "mach_vm_wire", "10.4")
	registerSymbol(&_mach_vm_writeSymbol, &_mach_vm_writeErr, frameworkHandle, "mach_vm_write", "10.4")
	registerSymbol(&_mach_voucher_attr_commandSymbol, &_mach_voucher_attr_commandErr, frameworkHandle, "mach_voucher_attr_command", "10.10")
	registerSymbol(&_mach_voucher_deallocateSymbol, &_mach_voucher_deallocateErr, frameworkHandle, "mach_voucher_deallocate", "")
	registerFunc(&_mach_voucher_debug_info, &_mach_voucher_debug_infoErr, frameworkHandle, "mach_voucher_debug_info", "10.10")
	registerFunc(&_mach_voucher_extract_all_attr_recipes, &_mach_voucher_extract_all_attr_recipesErr, frameworkHandle, "mach_voucher_extract_all_attr_recipes", "10.10")
	registerSymbol(&_mach_voucher_extract_attr_contentSymbol, &_mach_voucher_extract_attr_contentErr, frameworkHandle, "mach_voucher_extract_attr_content", "10.10")
	registerSymbol(&_mach_voucher_extract_attr_recipeSymbol, &_mach_voucher_extract_attr_recipeErr, frameworkHandle, "mach_voucher_extract_attr_recipe", "10.10")
	registerSymbol(&_mach_voucher_extract_attr_recipe_trapSymbol, &_mach_voucher_extract_attr_recipe_trapErr, frameworkHandle, "mach_voucher_extract_attr_recipe_trap", "")
	registerSymbol(&_mach_zone_force_gcSymbol, &_mach_zone_force_gcErr, frameworkHandle, "mach_zone_force_gc", "10.8")
	registerFunc(&_mach_zone_get_btlog_records, &_mach_zone_get_btlog_recordsErr, frameworkHandle, "mach_zone_get_btlog_records", "10.14")
	registerSymbol(&_mach_zone_get_zlog_zonesSymbol, &_mach_zone_get_zlog_zonesErr, frameworkHandle, "mach_zone_get_zlog_zones", "10.14")
	registerSymbol(&_mach_zone_infoSymbol, &_mach_zone_infoErr, frameworkHandle, "mach_zone_info", "10.7")
	registerSymbol(&_mach_zone_info_for_largest_zoneSymbol, &_mach_zone_info_for_largest_zoneErr, frameworkHandle, "mach_zone_info_for_largest_zone", "10.13.4")
	registerFunc(&_mach_zone_info_for_zone, &_mach_zone_info_for_zoneErr, frameworkHandle, "mach_zone_info_for_zone", "10.13.4")
	registerSymbol(&_macx_backing_store_recoverySymbol, &_macx_backing_store_recoveryErr, frameworkHandle, "macx_backing_store_recovery", "")
	registerSymbol(&_macx_backing_store_suspendSymbol, &_macx_backing_store_suspendErr, frameworkHandle, "macx_backing_store_suspend", "")
	registerSymbol(&_macx_swapoffSymbol, &_macx_swapoffErr, frameworkHandle, "macx_swapoff", "")
	registerSymbol(&_macx_swaponSymbol, &_macx_swaponErr, frameworkHandle, "macx_swapon", "")
	registerSymbol(&_macx_triggersSymbol, &_macx_triggersErr, frameworkHandle, "macx_triggers", "")
	registerSymbol(&_memchrSymbol, &_memchrErr, frameworkHandle, "memchr", "10.9")
	registerSymbol(&_memcmpSymbol, &_memcmpErr, frameworkHandle, "memcmp", "10.0")
	registerSymbol(&_memcpySymbol, &_memcpyErr, frameworkHandle, "memcpy", "10.0")
	registerSymbol(&_memmoveSymbol, &_memmoveErr, frameworkHandle, "memmove", "10.0")
	registerSymbol(&_memsetSymbol, &_memsetErr, frameworkHandle, "memset", "10.0")
	registerSymbol(&_memset_sSymbol, &_memset_sErr, frameworkHandle, "memset_s", "10.13")
	registerSymbol(&_mig_allocateSymbol, &_mig_allocateErr, frameworkHandle, "mig_allocate", "10.4")
	registerSymbol(&_mig_dealloc_reply_portSymbol, &_mig_dealloc_reply_portErr, frameworkHandle, "mig_dealloc_reply_port", "10.0")
	registerSymbol(&_mig_deallocateSymbol, &_mig_deallocateErr, frameworkHandle, "mig_deallocate", "10.4")
	registerSymbol(&_mig_get_reply_portSymbol, &_mig_get_reply_portErr, frameworkHandle, "mig_get_reply_port", "10.0")
	registerSymbol(&_mig_put_reply_portSymbol, &_mig_put_reply_portErr, frameworkHandle, "mig_put_reply_port", "10.0")
	registerFunc(&_mig_strncpy, &_mig_strncpyErr, frameworkHandle, "mig_strncpy", "10.0")
	registerFunc(&_mig_strncpy_zerofill, &_mig_strncpy_zerofillErr, frameworkHandle, "mig_strncpy_zerofill", "10.12")
	registerFunc(&_modf, &_modfErr, frameworkHandle, "modf", "10.10")
	registerFunc(&_modff, &_modffErr, frameworkHandle, "modff", "10.10")
	if runtime.GOARCH == "amd64" {
		_modflErr = fmt.Errorf("kernel: modfl requires unsupported x86 long double ABI")
	} else {
		registerFunc(&_modfl, &_modflErr, frameworkHandle, "modfl", "10.10")
	}
	registerFunc(&_nan, &_nanErr, frameworkHandle, "nan", "10.10")
	registerFunc(&_nanf, &_nanfErr, frameworkHandle, "nanf", "10.10")
	if runtime.GOARCH == "amd64" {
		_nanlErr = fmt.Errorf("kernel: nanl requires unsupported x86 long double ABI")
	} else {
		registerFunc(&_nanl, &_nanlErr, frameworkHandle, "nanl", "10.10")
	}
	registerSymbol(&_nearbyintSymbol, &_nearbyintErr, frameworkHandle, "nearbyint", "10.10")
	registerSymbol(&_nearbyintfSymbol, &_nearbyintfErr, frameworkHandle, "nearbyintf", "10.10")
	if runtime.GOARCH == "amd64" {
		_nearbyintlErr = fmt.Errorf("kernel: nearbyintl requires unsupported x86 long double ABI")
	} else {
		registerSymbol(&_nearbyintlSymbol, &_nearbyintlErr, frameworkHandle, "nearbyintl", "10.10")
	}
	registerSymbol(&_nextafterSymbol, &_nextafterErr, frameworkHandle, "nextafter", "10.10")
	registerSymbol(&_nextafterfSymbol, &_nextafterfErr, frameworkHandle, "nextafterf", "10.10")
	if runtime.GOARCH == "amd64" {
		_nextafterlErr = fmt.Errorf("kernel: nextafterl requires unsupported x86 long double ABI")
	} else {
		registerSymbol(&_nextafterlSymbol, &_nextafterlErr, frameworkHandle, "nextafterl", "10.10")
	}
	if runtime.GOARCH == "amd64" {
		_nexttowardErr = fmt.Errorf("kernel: nexttoward requires unsupported x86 long double ABI")
	} else {
		registerSymbol(&_nexttowardSymbol, &_nexttowardErr, frameworkHandle, "nexttoward", "10.10")
	}
	if runtime.GOARCH == "amd64" {
		_nexttowardfErr = fmt.Errorf("kernel: nexttowardf requires unsupported x86 long double ABI")
	} else {
		registerSymbol(&_nexttowardfSymbol, &_nexttowardfErr, frameworkHandle, "nexttowardf", "10.10")
	}
	if runtime.GOARCH == "amd64" {
		_nexttowardlErr = fmt.Errorf("kernel: nexttowardl requires unsupported x86 long double ABI")
	} else {
		registerSymbol(&_nexttowardlSymbol, &_nexttowardlErr, frameworkHandle, "nexttowardl", "10.10")
	}
	registerSymbol(&_nfsclntSymbol, &_nfsclntErr, frameworkHandle, "nfsclnt", "13.0")
	registerFunc(&_os_log_create, &_os_log_createErr, frameworkHandle, "os_log_create", "10.12")
	registerSymbol(&_os_releaseSymbol, &_os_releaseErr, frameworkHandle, "os_release", "10.12")
	registerSymbol(&_os_retainSymbol, &_os_retainErr, frameworkHandle, "os_retain", "10.12")
	registerSymbol(&_pid_for_taskSymbol, &_pid_for_taskErr, frameworkHandle, "pid_for_task", "")
	registerSymbol(&_powSymbol, &_powErr, frameworkHandle, "pow", "10.10")
	registerSymbol(&_powfSymbol, &_powfErr, frameworkHandle, "powf", "10.10")
	if runtime.GOARCH == "amd64" {
		_powlErr = fmt.Errorf("kernel: powl requires unsupported x86 long double ABI")
	} else {
		registerSymbol(&_powlSymbol, &_powlErr, frameworkHandle, "powl", "10.10")
	}
	registerSymbol(&_proc_nameSymbol, &_proc_nameErr, frameworkHandle, "proc_name", "10.4")
	registerSymbol(&_processor_assignSymbol, &_processor_assignErr, frameworkHandle, "processor_assign", "10.0")
	registerSymbol(&_processor_controlSymbol, &_processor_controlErr, frameworkHandle, "processor_control", "10.0")
	registerSymbol(&_processor_exitSymbol, &_processor_exitErr, frameworkHandle, "processor_exit", "10.0")
	registerSymbol(&_processor_get_assignmentSymbol, &_processor_get_assignmentErr, frameworkHandle, "processor_get_assignment", "10.0")
	registerSymbol(&_processor_infoSymbol, &_processor_infoErr, frameworkHandle, "processor_info", "10.0")
	registerSymbol(&_processor_set_createSymbol, &_processor_set_createErr, frameworkHandle, "processor_set_create", "10.0")
	registerSymbol(&_processor_set_defaultSymbol, &_processor_set_defaultErr, frameworkHandle, "processor_set_default", "10.0")
	registerSymbol(&_processor_set_destroySymbol, &_processor_set_destroyErr, frameworkHandle, "processor_set_destroy", "10.0")
	registerSymbol(&_processor_set_infoSymbol, &_processor_set_infoErr, frameworkHandle, "processor_set_info", "10.0")
	registerSymbol(&_processor_set_max_prioritySymbol, &_processor_set_max_priorityErr, frameworkHandle, "processor_set_max_priority", "10.0")
	registerSymbol(&_processor_set_policy_controlSymbol, &_processor_set_policy_controlErr, frameworkHandle, "processor_set_policy_control", "10.0")
	registerSymbol(&_processor_set_policy_disableSymbol, &_processor_set_policy_disableErr, frameworkHandle, "processor_set_policy_disable", "10.0")
	registerSymbol(&_processor_set_policy_enableSymbol, &_processor_set_policy_enableErr, frameworkHandle, "processor_set_policy_enable", "10.0")
	registerSymbol(&_processor_set_stack_usageSymbol, &_processor_set_stack_usageErr, frameworkHandle, "processor_set_stack_usage", "10.0")
	registerSymbol(&_processor_set_statisticsSymbol, &_processor_set_statisticsErr, frameworkHandle, "processor_set_statistics", "10.0")
	registerSymbol(&_processor_set_tasksSymbol, &_processor_set_tasksErr, frameworkHandle, "processor_set_tasks", "10.0")
	registerSymbol(&_processor_set_tasks_with_flavorSymbol, &_processor_set_tasks_with_flavorErr, frameworkHandle, "processor_set_tasks_with_flavor", "11.0")
	registerSymbol(&_processor_set_threadsSymbol, &_processor_set_threadsErr, frameworkHandle, "processor_set_threads", "10.0")
	registerSymbol(&_processor_startSymbol, &_processor_startErr, frameworkHandle, "processor_start", "10.0")
	registerSymbol(&_randomSymbol, &_randomErr, frameworkHandle, "random", "10.0")
	registerSymbol(&_remainderSymbol, &_remainderErr, frameworkHandle, "remainder", "10.10")
	registerSymbol(&_remainderfSymbol, &_remainderfErr, frameworkHandle, "remainderf", "10.10")
	if runtime.GOARCH == "amd64" {
		_remainderlErr = fmt.Errorf("kernel: remainderl requires unsupported x86 long double ABI")
	} else {
		registerSymbol(&_remainderlSymbol, &_remainderlErr, frameworkHandle, "remainderl", "10.10")
	}
	registerSymbol(&_remqueSymbol, &_remqueErr, frameworkHandle, "remque", "10.0")
	registerSymbol(&_remquoSymbol, &_remquoErr, frameworkHandle, "remquo", "10.10")
	registerSymbol(&_remquofSymbol, &_remquofErr, frameworkHandle, "remquof", "10.10")
	if runtime.GOARCH == "amd64" {
		_remquolErr = fmt.Errorf("kernel: remquol requires unsupported x86 long double ABI")
	} else {
		registerSymbol(&_remquolSymbol, &_remquolErr, frameworkHandle, "remquol", "10.10")
	}
	registerSymbol(&_rintSymbol, &_rintErr, frameworkHandle, "rint", "10.10")
	registerSymbol(&_rintfSymbol, &_rintfErr, frameworkHandle, "rintf", "10.10")
	if runtime.GOARCH == "amd64" {
		_rintlErr = fmt.Errorf("kernel: rintl requires unsupported x86 long double ABI")
	} else {
		registerSymbol(&_rintlSymbol, &_rintlErr, frameworkHandle, "rintl", "10.10")
	}
	registerSymbol(&_roundSymbol, &_roundErr, frameworkHandle, "round", "10.10")
	registerSymbol(&_roundfSymbol, &_roundfErr, frameworkHandle, "roundf", "10.10")
	if runtime.GOARCH == "amd64" {
		_roundlErr = fmt.Errorf("kernel: roundl requires unsupported x86 long double ABI")
	} else {
		registerSymbol(&_roundlSymbol, &_roundlErr, frameworkHandle, "roundl", "10.10")
	}
	registerSymbol(&_scalbSymbol, &_scalbErr, frameworkHandle, "scalb", "10.10")
	registerSymbol(&_scalblnSymbol, &_scalblnErr, frameworkHandle, "scalbln", "10.10")
	registerSymbol(&_scalblnfSymbol, &_scalblnfErr, frameworkHandle, "scalblnf", "10.10")
	if runtime.GOARCH == "amd64" {
		_scalblnlErr = fmt.Errorf("kernel: scalblnl requires unsupported x86 long double ABI")
	} else {
		registerSymbol(&_scalblnlSymbol, &_scalblnlErr, frameworkHandle, "scalblnl", "10.10")
	}
	registerSymbol(&_scalbnSymbol, &_scalbnErr, frameworkHandle, "scalbn", "10.10")
	registerSymbol(&_scalbnfSymbol, &_scalbnfErr, frameworkHandle, "scalbnf", "10.10")
	if runtime.GOARCH == "amd64" {
		_scalbnlErr = fmt.Errorf("kernel: scalbnl requires unsupported x86 long double ABI")
	} else {
		registerSymbol(&_scalbnlSymbol, &_scalbnlErr, frameworkHandle, "scalbnl", "10.10")
	}
	registerSymbol(&_selectFuncSymbol, &_selectFuncErr, frameworkHandle, "select", "11.0")
	registerSymbol(&_semaphore_createSymbol, &_semaphore_createErr, frameworkHandle, "semaphore_create", "10.0")
	registerSymbol(&_semaphore_destroySymbol, &_semaphore_destroyErr, frameworkHandle, "semaphore_destroy", "10.0")
	registerSymbol(&_semaphore_signalSymbol, &_semaphore_signalErr, frameworkHandle, "semaphore_signal", "10.0")
	registerSymbol(&_semaphore_signal_allSymbol, &_semaphore_signal_allErr, frameworkHandle, "semaphore_signal_all", "10.0")
	registerSymbol(&_semaphore_waitSymbol, &_semaphore_waitErr, frameworkHandle, "semaphore_wait", "10.0")
	registerFunc(&_signal, &_signalErr, frameworkHandle, "signal", "10.0")
	registerSymbol(&_sinSymbol, &_sinErr, frameworkHandle, "sin", "10.10")
	registerSymbol(&_sinfSymbol, &_sinfErr, frameworkHandle, "sinf", "10.10")
	registerSymbol(&_sinhSymbol, &_sinhErr, frameworkHandle, "sinh", "10.10")
	registerSymbol(&_sinhfSymbol, &_sinhfErr, frameworkHandle, "sinhf", "10.10")
	if runtime.GOARCH == "amd64" {
		_sinhlErr = fmt.Errorf("kernel: sinhl requires unsupported x86 long double ABI")
	} else {
		registerSymbol(&_sinhlSymbol, &_sinhlErr, frameworkHandle, "sinhl", "10.10")
	}
	if runtime.GOARCH == "amd64" {
		_sinlErr = fmt.Errorf("kernel: sinl requires unsupported x86 long double ABI")
	} else {
		registerSymbol(&_sinlSymbol, &_sinlErr, frameworkHandle, "sinl", "10.10")
	}
	registerSymbol(&_sqrtSymbol, &_sqrtErr, frameworkHandle, "sqrt", "10.10")
	registerSymbol(&_sqrtfSymbol, &_sqrtfErr, frameworkHandle, "sqrtf", "10.9")
	if runtime.GOARCH == "amd64" {
		_sqrtlErr = fmt.Errorf("kernel: sqrtl requires unsupported x86 long double ABI")
	} else {
		registerSymbol(&_sqrtlSymbol, &_sqrtlErr, frameworkHandle, "sqrtl", "10.10")
	}
	registerFunc(&_strcasecmp, &_strcasecmpErr, frameworkHandle, "strcasecmp", "10.4")
	registerFunc(&_strcat, &_strcatErr, frameworkHandle, "strcat", "10.0")
	registerFunc(&_strchr, &_strchrErr, frameworkHandle, "strchr", "10.0")
	registerFunc(&_strcmp, &_strcmpErr, frameworkHandle, "strcmp", "10.0")
	registerFunc(&_strcpy, &_strcpyErr, frameworkHandle, "strcpy", "10.0")
	registerFunc(&_strlcat, &_strlcatErr, frameworkHandle, "strlcat", "10.5")
	registerFunc(&_strlcpy, &_strlcpyErr, frameworkHandle, "strlcpy", "10.5")
	registerFunc(&_strlen, &_strlenErr, frameworkHandle, "strlen", "10.0")
	registerFunc(&_strncasecmp, &_strncasecmpErr, frameworkHandle, "strncasecmp", "10.4")
	registerFunc(&_strncat, &_strncatErr, frameworkHandle, "strncat", "10.0")
	registerFunc(&_strncmp, &_strncmpErr, frameworkHandle, "strncmp", "10.0")
	registerFunc(&_strncpy, &_strncpyErr, frameworkHandle, "strncpy", "10.0")
	registerFunc(&_strnlen, &_strnlenErr, frameworkHandle, "strnlen", "10.5")
	registerFunc(&_strnstr, &_strnstrErr, frameworkHandle, "strnstr", "10.9")
	registerFunc(&_strsep, &_strsepErr, frameworkHandle, "strsep", "10.5")
	registerFunc(&_strtol, &_strtolErr, frameworkHandle, "strtol", "10.0")
	registerFunc(&_strtoq, &_strtoqErr, frameworkHandle, "strtoq", "10.1")
	registerFunc(&_strtoul, &_strtoulErr, frameworkHandle, "strtoul", "10.0")
	registerFunc(&_strtouq, &_strtouqErr, frameworkHandle, "strtouq", "10.1")
	registerSymbol(&_swtchSymbol, &_swtchErr, frameworkHandle, "swtch", "")
	registerSymbol(&_swtch_priSymbol, &_swtch_priErr, frameworkHandle, "swtch_pri", "")
	registerFunc(&_sysctlbyname, &_sysctlbynameErr, frameworkHandle, "sysctlbyname", "10.0")
	registerSymbol(&_tanSymbol, &_tanErr, frameworkHandle, "tan", "10.10")
	registerSymbol(&_tanfSymbol, &_tanfErr, frameworkHandle, "tanf", "10.10")
	registerSymbol(&_tanhSymbol, &_tanhErr, frameworkHandle, "tanh", "10.10")
	registerSymbol(&_tanhfSymbol, &_tanhfErr, frameworkHandle, "tanhf", "10.10")
	if runtime.GOARCH == "amd64" {
		_tanhlErr = fmt.Errorf("kernel: tanhl requires unsupported x86 long double ABI")
	} else {
		registerSymbol(&_tanhlSymbol, &_tanhlErr, frameworkHandle, "tanhl", "10.10")
	}
	if runtime.GOARCH == "amd64" {
		_tanlErr = fmt.Errorf("kernel: tanl requires unsupported x86 long double ABI")
	} else {
		registerSymbol(&_tanlSymbol, &_tanlErr, frameworkHandle, "tanl", "10.10")
	}
	registerSymbol(&_task_assignSymbol, &_task_assignErr, frameworkHandle, "task_assign", "10.0")
	registerSymbol(&_task_assign_defaultSymbol, &_task_assign_defaultErr, frameworkHandle, "task_assign_default", "10.0")
	registerSymbol(&_task_createSymbol, &_task_createErr, frameworkHandle, "task_create", "10.0")
	registerSymbol(&_task_create_identity_tokenSymbol, &_task_create_identity_tokenErr, frameworkHandle, "task_create_identity_token", "11.3")
	registerSymbol(&_task_dyld_process_info_notify_deregisterSymbol, &_task_dyld_process_info_notify_deregisterErr, frameworkHandle, "task_dyld_process_info_notify_deregister", "11.3")
	registerSymbol(&_task_dyld_process_info_notify_getSymbol, &_task_dyld_process_info_notify_getErr, frameworkHandle, "task_dyld_process_info_notify_get", "")
	registerSymbol(&_task_dyld_process_info_notify_registerSymbol, &_task_dyld_process_info_notify_registerErr, frameworkHandle, "task_dyld_process_info_notify_register", "11.3")
	registerSymbol(&_task_for_pidSymbol, &_task_for_pidErr, frameworkHandle, "task_for_pid", "")
	registerSymbol(&_task_generate_corpseSymbol, &_task_generate_corpseErr, frameworkHandle, "task_generate_corpse", "10.12")
	registerSymbol(&_task_get_assignmentSymbol, &_task_get_assignmentErr, frameworkHandle, "task_get_assignment", "10.0")
	registerSymbol(&_task_get_dyld_image_infosSymbol, &_task_get_dyld_image_infosErr, frameworkHandle, "task_get_dyld_image_infos", "10.12")
	registerSymbol(&_task_get_emulation_vectorSymbol, &_task_get_emulation_vectorErr, frameworkHandle, "task_get_emulation_vector", "10.0")
	registerSymbol(&_task_get_exc_guard_behaviorSymbol, &_task_get_exc_guard_behaviorErr, frameworkHandle, "task_get_exc_guard_behavior", "10.15")
	registerSymbol(&_task_get_exception_portsSymbol, &_task_get_exception_portsErr, frameworkHandle, "task_get_exception_ports", "10.0")
	registerSymbol(&_task_get_exception_ports_infoSymbol, &_task_get_exception_ports_infoErr, frameworkHandle, "task_get_exception_ports_info", "11.3")
	registerSymbol(&_task_get_mach_voucherSymbol, &_task_get_mach_voucherErr, frameworkHandle, "task_get_mach_voucher", "10.10")
	registerSymbol(&_task_get_special_portSymbol, &_task_get_special_portErr, frameworkHandle, "task_get_special_port", "10.0")
	registerSymbol(&_task_get_stateSymbol, &_task_get_stateErr, frameworkHandle, "task_get_state", "10.6")
	registerSymbol(&_task_identity_token_get_task_portSymbol, &_task_identity_token_get_task_portErr, frameworkHandle, "task_identity_token_get_task_port", "11.3")
	registerSymbol(&_task_infoSymbol, &_task_infoErr, frameworkHandle, "task_info", "10.0")
	registerSymbol(&_task_inspectSymbol, &_task_inspectErr, frameworkHandle, "task_inspect", "10.13")
	registerSymbol(&_task_map_corpse_infoSymbol, &_task_map_corpse_infoErr, frameworkHandle, "task_map_corpse_info", "10.12")
	registerSymbol(&_task_map_corpse_info_64Symbol, &_task_map_corpse_info_64Err, frameworkHandle, "task_map_corpse_info_64", "10.12")
	registerSymbol(&_task_map_kcdata_object_64Symbol, &_task_map_kcdata_object_64Err, frameworkHandle, "task_map_kcdata_object_64", "13.0")
	registerSymbol(&_task_name_for_pidSymbol, &_task_name_for_pidErr, frameworkHandle, "task_name_for_pid", "")
	registerSymbol(&_task_policySymbol, &_task_policyErr, frameworkHandle, "task_policy", "10.0")
	registerSymbol(&_task_policy_getSymbol, &_task_policy_getErr, frameworkHandle, "task_policy_get", "10.0")
	registerSymbol(&_task_policy_setSymbol, &_task_policy_setErr, frameworkHandle, "task_policy_set", "10.0")
	registerSymbol(&_task_purgable_infoSymbol, &_task_purgable_infoErr, frameworkHandle, "task_purgable_info", "10.9")
	registerSymbol(&_task_register_dyld_get_process_stateSymbol, &_task_register_dyld_get_process_stateErr, frameworkHandle, "task_register_dyld_get_process_state", "10.12")
	registerSymbol(&_task_register_dyld_image_infosSymbol, &_task_register_dyld_image_infosErr, frameworkHandle, "task_register_dyld_image_infos", "10.12")
	registerSymbol(&_task_register_dyld_set_dyld_stateSymbol, &_task_register_dyld_set_dyld_stateErr, frameworkHandle, "task_register_dyld_set_dyld_state", "10.12")
	registerFunc(&_task_register_dyld_shared_cache_image_info, &_task_register_dyld_shared_cache_image_infoErr, frameworkHandle, "task_register_dyld_shared_cache_image_info", "10.12")
	registerSymbol(&_task_register_hardened_exception_handlerSymbol, &_task_register_hardened_exception_handlerErr, frameworkHandle, "task_register_hardened_exception_handler", "15.0")
	registerSymbol(&_task_restartable_ranges_registerSymbol, &_task_restartable_ranges_registerErr, frameworkHandle, "task_restartable_ranges_register", "10.15")
	registerSymbol(&_task_restartable_ranges_synchronizeSymbol, &_task_restartable_ranges_synchronizeErr, frameworkHandle, "task_restartable_ranges_synchronize", "10.15")
	registerSymbol(&_task_resumeSymbol, &_task_resumeErr, frameworkHandle, "task_resume", "10.0")
	registerSymbol(&_task_resume2Symbol, &_task_resume2Err, frameworkHandle, "task_resume2", "10.9")
	registerSymbol(&_task_sampleSymbol, &_task_sampleErr, frameworkHandle, "task_sample", "10.0")
	registerSymbol(&_task_self_trapSymbol, &_task_self_trapErr, frameworkHandle, "task_self_trap", "")
	registerSymbol(&_task_set_corpse_forking_behaviorSymbol, &_task_set_corpse_forking_behaviorErr, frameworkHandle, "task_set_corpse_forking_behavior", "12.0")
	registerSymbol(&_task_set_emulationSymbol, &_task_set_emulationErr, frameworkHandle, "task_set_emulation", "10.0")
	registerSymbol(&_task_set_emulation_vectorSymbol, &_task_set_emulation_vectorErr, frameworkHandle, "task_set_emulation_vector", "10.0")
	registerSymbol(&_task_set_exc_guard_behaviorSymbol, &_task_set_exc_guard_behaviorErr, frameworkHandle, "task_set_exc_guard_behavior", "10.15")
	registerSymbol(&_task_set_exception_portsSymbol, &_task_set_exception_portsErr, frameworkHandle, "task_set_exception_ports", "10.0")
	registerSymbol(&_task_set_infoSymbol, &_task_set_infoErr, frameworkHandle, "task_set_info", "10.0")
	registerSymbol(&_task_set_mach_voucherSymbol, &_task_set_mach_voucherErr, frameworkHandle, "task_set_mach_voucher", "10.10")
	registerSymbol(&_task_set_phys_footprint_limitSymbol, &_task_set_phys_footprint_limitErr, frameworkHandle, "task_set_phys_footprint_limit", "10.9")
	registerSymbol(&_task_set_policySymbol, &_task_set_policyErr, frameworkHandle, "task_set_policy", "10.0")
	registerSymbol(&_task_set_port_spaceSymbol, &_task_set_port_spaceErr, frameworkHandle, "task_set_port_space", "10.0")
	registerSymbol(&_task_set_ras_pcSymbol, &_task_set_ras_pcErr, frameworkHandle, "task_set_ras_pc", "10.0")
	registerSymbol(&_task_set_special_portSymbol, &_task_set_special_portErr, frameworkHandle, "task_set_special_port", "10.0")
	registerSymbol(&_task_set_stateSymbol, &_task_set_stateErr, frameworkHandle, "task_set_state", "10.6")
	registerSymbol(&_task_suspendSymbol, &_task_suspendErr, frameworkHandle, "task_suspend", "10.0")
	registerSymbol(&_task_suspend2Symbol, &_task_suspend2Err, frameworkHandle, "task_suspend2", "10.9")
	registerSymbol(&_task_swap_exception_portsSymbol, &_task_swap_exception_portsErr, frameworkHandle, "task_swap_exception_ports", "10.0")
	registerSymbol(&_task_swap_mach_voucherSymbol, &_task_swap_mach_voucherErr, frameworkHandle, "task_swap_mach_voucher", "10.10")
	registerSymbol(&_task_terminateSymbol, &_task_terminateErr, frameworkHandle, "task_terminate", "10.0")
	registerSymbol(&_task_test_async_upcall_propagationSymbol, &_task_test_async_upcall_propagationErr, frameworkHandle, "task_test_async_upcall_propagation", "12.3")
	registerSymbol(&_task_test_sync_upcallSymbol, &_task_test_sync_upcallErr, frameworkHandle, "task_test_sync_upcall", "12.0")
	registerSymbol(&_task_threadsSymbol, &_task_threadsErr, frameworkHandle, "task_threads", "10.0")
	registerSymbol(&_task_unregister_dyld_image_infosSymbol, &_task_unregister_dyld_image_infosErr, frameworkHandle, "task_unregister_dyld_image_infos", "10.12")
	registerSymbol(&_task_zone_infoSymbol, &_task_zone_infoErr, frameworkHandle, "task_zone_info", "10.7")
	registerSymbol(&_tgammaSymbol, &_tgammaErr, frameworkHandle, "tgamma", "10.10")
	registerSymbol(&_tgammafSymbol, &_tgammafErr, frameworkHandle, "tgammaf", "10.10")
	if runtime.GOARCH == "amd64" {
		_tgammalErr = fmt.Errorf("kernel: tgammal requires unsupported x86 long double ABI")
	} else {
		registerSymbol(&_tgammalSymbol, &_tgammalErr, frameworkHandle, "tgammal", "10.10")
	}
	registerSymbol(&_thread_abortSymbol, &_thread_abortErr, frameworkHandle, "thread_abort", "10.0")
	registerSymbol(&_thread_abort_safelySymbol, &_thread_abort_safelyErr, frameworkHandle, "thread_abort_safely", "10.0")
	registerSymbol(&_thread_adopt_exception_handlerSymbol, &_thread_adopt_exception_handlerErr, frameworkHandle, "thread_adopt_exception_handler", "15.0")
	registerSymbol(&_thread_assignSymbol, &_thread_assignErr, frameworkHandle, "thread_assign", "10.0")
	registerSymbol(&_thread_assign_defaultSymbol, &_thread_assign_defaultErr, frameworkHandle, "thread_assign_default", "10.0")
	registerSymbol(&_thread_convert_thread_stateSymbol, &_thread_convert_thread_stateErr, frameworkHandle, "thread_convert_thread_state", "11.0")
	registerSymbol(&_thread_createSymbol, &_thread_createErr, frameworkHandle, "thread_create", "10.0")
	registerSymbol(&_thread_create_runningSymbol, &_thread_create_runningErr, frameworkHandle, "thread_create_running", "10.0")
	registerSymbol(&_thread_depress_abortSymbol, &_thread_depress_abortErr, frameworkHandle, "thread_depress_abort", "10.0")
	registerSymbol(&_thread_get_assignmentSymbol, &_thread_get_assignmentErr, frameworkHandle, "thread_get_assignment", "10.0")
	registerSymbol(&_thread_get_exception_portsSymbol, &_thread_get_exception_portsErr, frameworkHandle, "thread_get_exception_ports", "10.0")
	registerSymbol(&_thread_get_exception_ports_infoSymbol, &_thread_get_exception_ports_infoErr, frameworkHandle, "thread_get_exception_ports_info", "11.3")
	registerSymbol(&_thread_get_mach_voucherSymbol, &_thread_get_mach_voucherErr, frameworkHandle, "thread_get_mach_voucher", "10.10")
	registerSymbol(&_thread_get_special_portSymbol, &_thread_get_special_portErr, frameworkHandle, "thread_get_special_port", "10.0")
	registerSymbol(&_thread_get_stateSymbol, &_thread_get_stateErr, frameworkHandle, "thread_get_state", "10.0")
	registerSymbol(&_thread_infoSymbol, &_thread_infoErr, frameworkHandle, "thread_info", "10.0")
	registerSymbol(&_thread_policySymbol, &_thread_policyErr, frameworkHandle, "thread_policy", "10.0")
	registerSymbol(&_thread_policy_getSymbol, &_thread_policy_getErr, frameworkHandle, "thread_policy_get", "10.0")
	registerSymbol(&_thread_policy_setSymbol, &_thread_policy_setErr, frameworkHandle, "thread_policy_set", "10.0")
	registerSymbol(&_thread_resumeSymbol, &_thread_resumeErr, frameworkHandle, "thread_resume", "10.0")
	registerSymbol(&_thread_sampleSymbol, &_thread_sampleErr, frameworkHandle, "thread_sample", "10.0")
	registerSymbol(&_thread_set_exception_portsSymbol, &_thread_set_exception_portsErr, frameworkHandle, "thread_set_exception_ports", "10.0")
	registerSymbol(&_thread_set_mach_voucherSymbol, &_thread_set_mach_voucherErr, frameworkHandle, "thread_set_mach_voucher", "10.10")
	registerSymbol(&_thread_set_policySymbol, &_thread_set_policyErr, frameworkHandle, "thread_set_policy", "10.0")
	registerSymbol(&_thread_set_special_portSymbol, &_thread_set_special_portErr, frameworkHandle, "thread_set_special_port", "10.0")
	registerSymbol(&_thread_set_stateSymbol, &_thread_set_stateErr, frameworkHandle, "thread_set_state", "10.0")
	registerSymbol(&_thread_set_x86_64_compatSymbol, &_thread_set_x86_64_compatErr, frameworkHandle, "thread_set_x86_64_compat", "")
	registerSymbol(&_thread_suspendSymbol, &_thread_suspendErr, frameworkHandle, "thread_suspend", "10.0")
	registerSymbol(&_thread_swap_exception_portsSymbol, &_thread_swap_exception_portsErr, frameworkHandle, "thread_swap_exception_ports", "10.0")
	registerSymbol(&_thread_swap_mach_voucherSymbol, &_thread_swap_mach_voucherErr, frameworkHandle, "thread_swap_mach_voucher", "10.10")
	registerSymbol(&_thread_switchSymbol, &_thread_switchErr, frameworkHandle, "thread_switch", "")
	registerSymbol(&_thread_terminateSymbol, &_thread_terminateErr, frameworkHandle, "thread_terminate", "10.0")
	registerSymbol(&_thread_wireSymbol, &_thread_wireErr, frameworkHandle, "thread_wire", "10.0")
	registerSymbol(&_timingsafe_bcmpSymbol, &_timingsafe_bcmpErr, frameworkHandle, "timingsafe_bcmp", "10.15")
	registerSymbol(&_truncSymbol, &_truncErr, frameworkHandle, "trunc", "10.10")
	registerSymbol(&_truncfSymbol, &_truncfErr, frameworkHandle, "truncf", "10.10")
	if runtime.GOARCH == "amd64" {
		_trunclErr = fmt.Errorf("kernel: truncl requires unsupported x86 long double ABI")
	} else {
		registerSymbol(&_trunclSymbol, &_trunclErr, frameworkHandle, "truncl", "10.10")
	}
	registerSymbol(&_uuid_clearSymbol, &_uuid_clearErr, frameworkHandle, "uuid_clear", "10.4")
	registerSymbol(&_uuid_compareSymbol, &_uuid_compareErr, frameworkHandle, "uuid_compare", "10.4")
	registerSymbol(&_uuid_copySymbol, &_uuid_copyErr, frameworkHandle, "uuid_copy", "10.4")
	registerSymbol(&_uuid_generateSymbol, &_uuid_generateErr, frameworkHandle, "uuid_generate", "10.4")
	registerSymbol(&_uuid_generate_randomSymbol, &_uuid_generate_randomErr, frameworkHandle, "uuid_generate_random", "10.4")
	registerSymbol(&_uuid_generate_timeSymbol, &_uuid_generate_timeErr, frameworkHandle, "uuid_generate_time", "10.4")
	registerSymbol(&_uuid_is_nullSymbol, &_uuid_is_nullErr, frameworkHandle, "uuid_is_null", "10.4")
	registerSymbol(&_uuid_parseSymbol, &_uuid_parseErr, frameworkHandle, "uuid_parse", "10.4")
	registerSymbol(&_uuid_unparseSymbol, &_uuid_unparseErr, frameworkHandle, "uuid_unparse", "10.4")
	registerSymbol(&_uuid_unparse_lowerSymbol, &_uuid_unparse_lowerErr, frameworkHandle, "uuid_unparse_lower", "10.4")
	registerSymbol(&_uuid_unparse_upperSymbol, &_uuid_unparse_upperErr, frameworkHandle, "uuid_unparse_upper", "10.4")
	registerSymbol(&_vm_allocateSymbol, &_vm_allocateErr, frameworkHandle, "vm_allocate", "10.0")
	registerSymbol(&_vm_allocate_cpmSymbol, &_vm_allocate_cpmErr, frameworkHandle, "vm_allocate_cpm", "10.0")
	registerSymbol(&_vm_behavior_setSymbol, &_vm_behavior_setErr, frameworkHandle, "vm_behavior_set", "10.0")
	registerSymbol(&_vm_copySymbol, &_vm_copyErr, frameworkHandle, "vm_copy", "10.0")
	registerSymbol(&_vm_deallocateSymbol, &_vm_deallocateErr, frameworkHandle, "vm_deallocate", "10.0")
	registerSymbol(&_vm_inheritSymbol, &_vm_inheritErr, frameworkHandle, "vm_inherit", "10.0")
	registerSymbol(&_vm_machine_attributeSymbol, &_vm_machine_attributeErr, frameworkHandle, "vm_machine_attribute", "10.0")
	registerSymbol(&_vm_mapSymbol, &_vm_mapErr, frameworkHandle, "vm_map", "10.0")
	registerSymbol(&_vm_map_page_querySymbol, &_vm_map_page_queryErr, frameworkHandle, "vm_map_page_query", "10.0")
	registerSymbol(&_vm_msyncSymbol, &_vm_msyncErr, frameworkHandle, "vm_msync", "10.0")
	registerSymbol(&_vm_protectSymbol, &_vm_protectErr, frameworkHandle, "vm_protect", "10.0")
	registerSymbol(&_vm_purgable_controlSymbol, &_vm_purgable_controlErr, frameworkHandle, "vm_purgable_control", "10.4")
	registerSymbol(&_vm_readSymbol, &_vm_readErr, frameworkHandle, "vm_read", "10.0")
	registerSymbol(&_vm_read_listSymbol, &_vm_read_listErr, frameworkHandle, "vm_read_list", "10.0")
	registerSymbol(&_vm_read_overwriteSymbol, &_vm_read_overwriteErr, frameworkHandle, "vm_read_overwrite", "10.0")
	registerSymbol(&_vm_region_64Symbol, &_vm_region_64Err, frameworkHandle, "vm_region_64", "10.0")
	registerSymbol(&_vm_region_recurse_64Symbol, &_vm_region_recurse_64Err, frameworkHandle, "vm_region_recurse_64", "10.0")
	registerSymbol(&_vm_remapSymbol, &_vm_remapErr, frameworkHandle, "vm_remap", "10.0")
	registerSymbol(&_vm_remap_newSymbol, &_vm_remap_newErr, frameworkHandle, "vm_remap_new", "11.3")
	registerSymbol(&_vm_wireSymbol, &_vm_wireErr, frameworkHandle, "vm_wire", "10.0")
	registerSymbol(&_vm_writeSymbol, &_vm_writeErr, frameworkHandle, "vm_write", "10.0")
	registerFunc(&_vprintf, &_vprintfErr, frameworkHandle, "vprintf", "10.5")
	registerFunc(&_vsnprintf, &_vsnprintfErr, frameworkHandle, "vsnprintf", "10.0")
	registerFunc(&_vsprintf, &_vsprintfErr, frameworkHandle, "vsprintf", "10.0")
	registerFunc(&_vsscanf, &_vsscanfErr, frameworkHandle, "vsscanf", "10.4")
	registerSymbol(&_y0Symbol, &_y0Err, frameworkHandle, "y0", "10.0")
	registerSymbol(&_y1Symbol, &_y1Err, frameworkHandle, "y1", "10.0")
	registerSymbol(&_ynSymbol, &_ynErr, frameworkHandle, "yn", "10.0")
}
