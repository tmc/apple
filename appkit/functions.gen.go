// Code generated from Apple documentation for AppKit. DO NOT EDIT.

package appkit

import (
	"fmt"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/internal/appleffi"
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
		return fmt.Sprintf("AppKit: symbol %s unavailable on this system (introduced in macOS %s)", e.symbol, e.introduced)
	}
	return fmt.Sprintf("AppKit: symbol %s unavailable on this system", e.symbol)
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
		return fmt.Errorf("AppKit: symbol %s unavailable because the framework could not be loaded", name)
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
			*errDst = fmt.Errorf("AppKit: register symbol %s: %v", name, r)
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

// SymbolAddress returns the address of name in AppKit, whether or not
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
		return 0, fmt.Errorf("AppKit: symbol %s unavailable because the framework could not be loaded", name)
	}
	sym, err := purego.Dlsym(frameworkHandle, name)
	if err != nil || sym == 0 {
		return 0, missingSymbolError(name, "", err)
	}
	return sym, nil
}

// SymbolAvailable reports whether the AppKit C symbol name was resolved
// in the loaded framework at startup.
func SymbolAvailable(name string) bool {
	_, err := SymbolAddress(name)
	return err == nil
}

// SymbolError returns the error from resolving the AppKit C symbol name,
// or nil if the symbol is available.
func SymbolError(name string) error {
	_, err := SymbolAddress(name)
	return err
}

// BindFunc binds the AppKit symbol name into fptr, which must be a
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
			err = fmt.Errorf("AppKit: bind symbol %s: %v", name, r)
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

var _nSAccessibilityActionDescription func(action NSAccessibilityActionName) *foundation.NSString
var _nSAccessibilityActionDescriptionErr error

// TryNSAccessibilityActionDescription is like [NSAccessibilityActionDescription] but returns an error
// instead of panicking if NSAccessibilityActionDescription is unavailable at run time.
func TryNSAccessibilityActionDescription(action NSAccessibilityActionName) (*foundation.NSString, error) {
	if _nSAccessibilityActionDescription == nil {
		return nil, symbolCallError("NSAccessibilityActionDescription", "", _nSAccessibilityActionDescriptionErr)
	}
	return _nSAccessibilityActionDescription(action), nil
}

// NSAccessibilityActionDescription returns a standard description for an action.
//
// It panics if NSAccessibilityActionDescription is unavailable at run time;
// use [TryNSAccessibilityActionDescription] to get an error instead.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibility-swift.struct/Action/description
func NSAccessibilityActionDescription(action NSAccessibilityActionName) *foundation.NSString {
	result, callErr := TryNSAccessibilityActionDescription(action)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nSAccessibilityFrameInView func(parentView NSView, frame corefoundation.CGRect) corefoundation.CGRect
var _nSAccessibilityFrameInViewErr error

// TryNSAccessibilityFrameInView is like [NSAccessibilityFrameInView] but returns an error
// instead of panicking if NSAccessibilityFrameInView is unavailable at run time.
func TryNSAccessibilityFrameInView(parentView NSView, frame corefoundation.CGRect) (corefoundation.CGRect, error) {
	if _nSAccessibilityFrameInView == nil {
		return corefoundation.CGRect{}, symbolCallError("NSAccessibilityFrameInView", "10.10", _nSAccessibilityFrameInViewErr)
	}
	return _nSAccessibilityFrameInView(parentView, frame), nil
}

// NSAccessibilityFrameInView returns the frame in screen coordinates.
//
// It panics if NSAccessibilityFrameInView is unavailable at run time;
// use [TryNSAccessibilityFrameInView] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibility-swift.struct/screenRect(fromView:rect:)
func NSAccessibilityFrameInView(parentView NSView, frame corefoundation.CGRect) corefoundation.CGRect {
	result, callErr := TryNSAccessibilityFrameInView(parentView, frame)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nSAccessibilityPointInView func(parentView NSView, point corefoundation.CGPoint) corefoundation.CGPoint
var _nSAccessibilityPointInViewErr error

// TryNSAccessibilityPointInView is like [NSAccessibilityPointInView] but returns an error
// instead of panicking if NSAccessibilityPointInView is unavailable at run time.
func TryNSAccessibilityPointInView(parentView NSView, point corefoundation.CGPoint) (corefoundation.CGPoint, error) {
	if _nSAccessibilityPointInView == nil {
		return corefoundation.CGPoint{}, symbolCallError("NSAccessibilityPointInView", "10.10", _nSAccessibilityPointInViewErr)
	}
	return _nSAccessibilityPointInView(parentView, point), nil
}

// NSAccessibilityPointInView returns the point in screen coordinates.
//
// It panics if NSAccessibilityPointInView is unavailable at run time;
// use [TryNSAccessibilityPointInView] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibility-swift.struct/screenPoint(fromView:point:)
func NSAccessibilityPointInView(parentView NSView, point corefoundation.CGPoint) corefoundation.CGPoint {
	result, callErr := TryNSAccessibilityPointInView(parentView, point)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nSAccessibilityPostNotification func(element objectivec.Object, notification NSAccessibilityNotificationName)
var _nSAccessibilityPostNotificationErr error

// TryNSAccessibilityPostNotification is like [NSAccessibilityPostNotification] but returns an error
// instead of panicking if NSAccessibilityPostNotification is unavailable at run time.
func TryNSAccessibilityPostNotification(element objectivec.Object, notification NSAccessibilityNotificationName) error {
	if _nSAccessibilityPostNotification == nil {
		return symbolCallError("NSAccessibilityPostNotification", "", _nSAccessibilityPostNotificationErr)
	}
	_nSAccessibilityPostNotification(element, notification)
	return nil
}

// NSAccessibilityPostNotification sends a notification to any observing assistive apps.
//
// It panics if NSAccessibilityPostNotification is unavailable at run time;
// use [TryNSAccessibilityPostNotification] to get an error instead.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibility-swift.struct/post(element:notification:)
func NSAccessibilityPostNotification(element objectivec.Object, notification NSAccessibilityNotificationName) {
	if callErr := TryNSAccessibilityPostNotification(element, notification); callErr != nil {
		panic(callErr)
	}
}

var _nSAccessibilityPostNotificationWithUserInfo func(element objectivec.Object, notification NSAccessibilityNotificationName, userInfo foundation.INSDictionary)
var _nSAccessibilityPostNotificationWithUserInfoErr error

// TryNSAccessibilityPostNotificationWithUserInfo is like [NSAccessibilityPostNotificationWithUserInfo] but returns an error
// instead of panicking if NSAccessibilityPostNotificationWithUserInfo is unavailable at run time.
func TryNSAccessibilityPostNotificationWithUserInfo(element objectivec.Object, notification NSAccessibilityNotificationName, userInfo foundation.INSDictionary) error {
	if _nSAccessibilityPostNotificationWithUserInfo == nil {
		return symbolCallError("NSAccessibilityPostNotificationWithUserInfo", "10.7", _nSAccessibilityPostNotificationWithUserInfoErr)
	}
	_nSAccessibilityPostNotificationWithUserInfo(element, notification, userInfo)
	return nil
}

// NSAccessibilityPostNotificationWithUserInfo sends a notification and an optional user info dictionary to any observing assistive apps.
//
// It panics if NSAccessibilityPostNotificationWithUserInfo is unavailable at run time;
// use [TryNSAccessibilityPostNotificationWithUserInfo] to get an error instead.
//
// Introduced in macOS 10.7.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibility-swift.struct/post(element:notification:userInfo:)
func NSAccessibilityPostNotificationWithUserInfo(element objectivec.Object, notification NSAccessibilityNotificationName, userInfo foundation.INSDictionary) {
	if callErr := TryNSAccessibilityPostNotificationWithUserInfo(element, notification, userInfo); callErr != nil {
		panic(callErr)
	}
}

var _nSAccessibilityRaiseBadArgumentException func(element objectivec.Object, attribute string, value objectivec.Object)
var _nSAccessibilityRaiseBadArgumentExceptionErr error

// TryNSAccessibilityRaiseBadArgumentException is like [NSAccessibilityRaiseBadArgumentException] but returns an error
// instead of panicking if NSAccessibilityRaiseBadArgumentException is unavailable at run time.
func TryNSAccessibilityRaiseBadArgumentException(element objectivec.Object, attribute string, value objectivec.Object) error {
	if _nSAccessibilityRaiseBadArgumentException == nil {
		return symbolCallError("NSAccessibilityRaiseBadArgumentException", "10.1", _nSAccessibilityRaiseBadArgumentExceptionErr)
	}
	_nSAccessibilityRaiseBadArgumentException(element, attribute, value)
	return nil
}

// NSAccessibilityRaiseBadArgumentException raises an error if the parameter is the wrong type or has an illegal value
//
// It panics if NSAccessibilityRaiseBadArgumentException is unavailable at run time;
// use [TryNSAccessibilityRaiseBadArgumentException] to get an error instead.
//
// Introduced in macOS 10.1.
//
// Deprecated: Deprecated since macOS 10.11. Exceptions are no longer appropriate for indicating errors in accessibility API. Unexpected values should be handled through appropriate type checking.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibility-swift.struct/raiseBadArgumentException(_:_:_:)
func NSAccessibilityRaiseBadArgumentException(element objectivec.Object, attribute string, value objectivec.Object) {
	if callErr := TryNSAccessibilityRaiseBadArgumentException(element, attribute, value); callErr != nil {
		panic(callErr)
	}
}

var _nSAccessibilityRoleDescription func(role NSAccessibilityRole, subrole NSAccessibilitySubrole) *foundation.NSString
var _nSAccessibilityRoleDescriptionErr error

// TryNSAccessibilityRoleDescription is like [NSAccessibilityRoleDescription] but returns an error
// instead of panicking if NSAccessibilityRoleDescription is unavailable at run time.
func TryNSAccessibilityRoleDescription(role NSAccessibilityRole, subrole NSAccessibilitySubrole) (*foundation.NSString, error) {
	if _nSAccessibilityRoleDescription == nil {
		return nil, symbolCallError("NSAccessibilityRoleDescription", "", _nSAccessibilityRoleDescriptionErr)
	}
	return _nSAccessibilityRoleDescription(role, subrole), nil
}

// NSAccessibilityRoleDescription returns a standard description for a role and subrole.
//
// It panics if NSAccessibilityRoleDescription is unavailable at run time;
// use [TryNSAccessibilityRoleDescription] to get an error instead.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibility-swift.struct/Role/description(with:)
func NSAccessibilityRoleDescription(role NSAccessibilityRole, subrole NSAccessibilitySubrole) *foundation.NSString {
	result, callErr := TryNSAccessibilityRoleDescription(role, subrole)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nSAccessibilityRoleDescriptionForUIElement func(element objectivec.Object) *foundation.NSString
var _nSAccessibilityRoleDescriptionForUIElementErr error

// TryNSAccessibilityRoleDescriptionForUIElement is like [NSAccessibilityRoleDescriptionForUIElement] but returns an error
// instead of panicking if NSAccessibilityRoleDescriptionForUIElement is unavailable at run time.
func TryNSAccessibilityRoleDescriptionForUIElement(element objectivec.Object) (*foundation.NSString, error) {
	if _nSAccessibilityRoleDescriptionForUIElement == nil {
		return nil, symbolCallError("NSAccessibilityRoleDescriptionForUIElement", "", _nSAccessibilityRoleDescriptionForUIElementErr)
	}
	return _nSAccessibilityRoleDescriptionForUIElement(element), nil
}

// NSAccessibilityRoleDescriptionForUIElement returns a standard role description for a user interface element.
//
// It panics if NSAccessibilityRoleDescriptionForUIElement is unavailable at run time;
// use [TryNSAccessibilityRoleDescriptionForUIElement] to get an error instead.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibility-swift.struct/Role/description(for:)
func NSAccessibilityRoleDescriptionForUIElement(element objectivec.Object) *foundation.NSString {
	result, callErr := TryNSAccessibilityRoleDescriptionForUIElement(element)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nSAccessibilitySetMayContainProtectedContentSymbol uintptr
var _nSAccessibilitySetMayContainProtectedContentErr error

// TryNSAccessibilitySetMayContainProtectedContent is like [NSAccessibilitySetMayContainProtectedContent] but returns an error
// instead of panicking if NSAccessibilitySetMayContainProtectedContent is unavailable at run time.
func TryNSAccessibilitySetMayContainProtectedContent(flag bool) (bool, error) {
	if _nSAccessibilitySetMayContainProtectedContentSymbol == 0 {
		return false, symbolCallError("NSAccessibilitySetMayContainProtectedContent", "", _nSAccessibilitySetMayContainProtectedContentErr)
	}
	_r1 := appleffi.Call1(_nSAccessibilitySetMayContainProtectedContentSymbol, ffiBoolToUintptr(flag))
	return byte(_r1) != 0, nil
}

// NSAccessibilitySetMayContainProtectedContent sets whether the app may have protected content.
//
// It panics if NSAccessibilitySetMayContainProtectedContent is unavailable at run time;
// use [TryNSAccessibilitySetMayContainProtectedContent] to get an error instead.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibility-swift.struct/setMayContainProtectedContent(_:)
func NSAccessibilitySetMayContainProtectedContent(flag bool) bool {
	result, callErr := TryNSAccessibilitySetMayContainProtectedContent(flag)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nSAccessibilityUnignoredAncestor func(element objectivec.Object) objectivec.Object
var _nSAccessibilityUnignoredAncestorErr error

// TryNSAccessibilityUnignoredAncestor is like [NSAccessibilityUnignoredAncestor] but returns an error
// instead of panicking if NSAccessibilityUnignoredAncestor is unavailable at run time.
func TryNSAccessibilityUnignoredAncestor(element objectivec.Object) (objectivec.Object, error) {
	if _nSAccessibilityUnignoredAncestor == nil {
		return objectivec.Object{}, symbolCallError("NSAccessibilityUnignoredAncestor", "", _nSAccessibilityUnignoredAncestorErr)
	}
	return _nSAccessibilityUnignoredAncestor(element), nil
}

// NSAccessibilityUnignoredAncestor returns an unignored accessibility object, ascending the hierarchy, if necessary.
//
// It panics if NSAccessibilityUnignoredAncestor is unavailable at run time;
// use [TryNSAccessibilityUnignoredAncestor] to get an error instead.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibility-swift.struct/unignoredAncestor(of:)
func NSAccessibilityUnignoredAncestor(element objectivec.Object) objectivec.Object {
	result, callErr := TryNSAccessibilityUnignoredAncestor(element)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nSAccessibilityUnignoredChildrenSymbol uintptr
var _nSAccessibilityUnignoredChildrenErr error

// TryNSAccessibilityUnignoredChildren is like [NSAccessibilityUnignoredChildren] but returns an error
// instead of panicking if NSAccessibilityUnignoredChildren is unavailable at run time.
func TryNSAccessibilityUnignoredChildren(originalChildren *foundation.NSArray) (*foundation.NSArray, error) {
	if _nSAccessibilityUnignoredChildrenSymbol == 0 {
		return nil, symbolCallError("NSAccessibilityUnignoredChildren", "", _nSAccessibilityUnignoredChildrenErr)
	}
	_r1 := appleffi.Call1(_nSAccessibilityUnignoredChildrenSymbol, uintptr(unsafe.Pointer(originalChildren)))
	return *(*(*foundation.NSArray))(unsafe.Pointer(&_r1)), nil
}

// NSAccessibilityUnignoredChildren returns a list of unignored accessibility objects, descending the hierarchy, if necessary.
//
// It panics if NSAccessibilityUnignoredChildren is unavailable at run time;
// use [TryNSAccessibilityUnignoredChildren] to get an error instead.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibility-swift.struct/unignoredChildren(from:)
func NSAccessibilityUnignoredChildren(originalChildren *foundation.NSArray) *foundation.NSArray {
	result, callErr := TryNSAccessibilityUnignoredChildren(originalChildren)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nSAccessibilityUnignoredChildrenForOnlyChild func(originalChild objectivec.Object) *foundation.NSArray
var _nSAccessibilityUnignoredChildrenForOnlyChildErr error

// TryNSAccessibilityUnignoredChildrenForOnlyChild is like [NSAccessibilityUnignoredChildrenForOnlyChild] but returns an error
// instead of panicking if NSAccessibilityUnignoredChildrenForOnlyChild is unavailable at run time.
func TryNSAccessibilityUnignoredChildrenForOnlyChild(originalChild objectivec.Object) (*foundation.NSArray, error) {
	if _nSAccessibilityUnignoredChildrenForOnlyChild == nil {
		return nil, symbolCallError("NSAccessibilityUnignoredChildrenForOnlyChild", "", _nSAccessibilityUnignoredChildrenForOnlyChildErr)
	}
	return _nSAccessibilityUnignoredChildrenForOnlyChild(originalChild), nil
}

// NSAccessibilityUnignoredChildrenForOnlyChild returns a list of unignored accessibility objects, descending the hierarchy, if necessary.
//
// It panics if NSAccessibilityUnignoredChildrenForOnlyChild is unavailable at run time;
// use [TryNSAccessibilityUnignoredChildrenForOnlyChild] to get an error instead.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibility-swift.struct/unignoredChildrenForOnlyChild(from:)
func NSAccessibilityUnignoredChildrenForOnlyChild(originalChild objectivec.Object) *foundation.NSArray {
	result, callErr := TryNSAccessibilityUnignoredChildrenForOnlyChild(originalChild)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nSAccessibilityUnignoredDescendant func(element objectivec.Object) objectivec.Object
var _nSAccessibilityUnignoredDescendantErr error

// TryNSAccessibilityUnignoredDescendant is like [NSAccessibilityUnignoredDescendant] but returns an error
// instead of panicking if NSAccessibilityUnignoredDescendant is unavailable at run time.
func TryNSAccessibilityUnignoredDescendant(element objectivec.Object) (objectivec.Object, error) {
	if _nSAccessibilityUnignoredDescendant == nil {
		return objectivec.Object{}, symbolCallError("NSAccessibilityUnignoredDescendant", "", _nSAccessibilityUnignoredDescendantErr)
	}
	return _nSAccessibilityUnignoredDescendant(element), nil
}

// NSAccessibilityUnignoredDescendant returns an unignored accessibility object, descending the hierarchy, if necessary.
//
// It panics if NSAccessibilityUnignoredDescendant is unavailable at run time;
// use [TryNSAccessibilityUnignoredDescendant] to get an error instead.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibility-swift.struct/unignoredDescendant(of:)
func NSAccessibilityUnignoredDescendant(element objectivec.Object) objectivec.Object {
	result, callErr := TryNSAccessibilityUnignoredDescendant(element)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nSApplicationLoadSymbol uintptr
var _nSApplicationLoadErr error

// TryNSApplicationLoad is like [NSApplicationLoad] but returns an error
// instead of panicking if NSApplicationLoad is unavailable at run time.
func TryNSApplicationLoad() (bool, error) {
	if _nSApplicationLoadSymbol == 0 {
		return false, symbolCallError("NSApplicationLoad", "", _nSApplicationLoadErr)
	}
	_r1 := appleffi.Call0(_nSApplicationLoadSymbol)
	return byte(_r1) != 0, nil
}

// NSApplicationLoad startup function to call when running Cocoa code from a Carbon application.
//
// It panics if NSApplicationLoad is unavailable at run time;
// use [TryNSApplicationLoad] to get an error instead.
//
// See: https://developer.apple.com/documentation/AppKit/NSApplicationLoad
func NSApplicationLoad() bool {
	result, callErr := TryNSApplicationLoad()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nSApplicationMainSymbol uintptr
var _nSApplicationMainErr error

// TryNSApplicationMain is like [NSApplicationMain] but returns an error
// instead of panicking if NSApplicationMain is unavailable at run time.
func TryNSApplicationMain(argc int32, argv **byte) (int32, error) {
	if _nSApplicationMainSymbol == 0 {
		return 0, symbolCallError("NSApplicationMain", "", _nSApplicationMainErr)
	}
	_r1 := appleffi.Call2(_nSApplicationMainSymbol, uintptr(argc), uintptr(unsafe.Pointer(argv)))
	return int32(_r1), nil
}

// NSApplicationMain called by the main function to create and run the application.
//
// It panics if NSApplicationMain is unavailable at run time;
// use [TryNSApplicationMain] to get an error instead.
//
// See: https://developer.apple.com/documentation/AppKit/NSApplicationMain
func NSApplicationMain(argc int32, argv **byte) int32 {
	result, callErr := TryNSApplicationMain(argc, argv)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nSAvailableWindowDepthsSymbol uintptr
var _nSAvailableWindowDepthsErr error

// TryNSAvailableWindowDepths is like [NSAvailableWindowDepths] but returns an error
// instead of panicking if NSAvailableWindowDepths is unavailable at run time.
func TryNSAvailableWindowDepths() (*NSWindowDepth, error) {
	if _nSAvailableWindowDepthsSymbol == 0 {
		return nil, symbolCallError("NSAvailableWindowDepths", "", _nSAvailableWindowDepthsErr)
	}
	_r1 := appleffi.Call0(_nSAvailableWindowDepthsSymbol)
	return *(*(*NSWindowDepth))(unsafe.Pointer(&_r1)), nil
}

// NSAvailableWindowDepths returns the available window depth values.
//
// It panics if NSAvailableWindowDepths is unavailable at run time;
// use [TryNSAvailableWindowDepths] to get an error instead.
//
// See: https://developer.apple.com/documentation/AppKit/NSAvailableWindowDepths
func NSAvailableWindowDepths() *NSWindowDepth {
	result, callErr := TryNSAvailableWindowDepths()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nSBeepSymbol uintptr
var _nSBeepErr error

// TryNSBeep is like [NSBeep] but returns an error
// instead of panicking if NSBeep is unavailable at run time.
func TryNSBeep() error {
	if _nSBeepSymbol == 0 {
		return symbolCallError("NSBeep", "", _nSBeepErr)
	}
	appleffi.Call0(_nSBeepSymbol)
	return nil
}

// NSBeep plays the system beep.
//
// It panics if NSBeep is unavailable at run time;
// use [TryNSBeep] to get an error instead.
//
// See: https://developer.apple.com/documentation/AppKit/NSBeep
func NSBeep() {
	if callErr := TryNSBeep(); callErr != nil {
		panic(callErr)
	}
}

var _nSBeginAlertSheet func(title *foundation.NSString, defaultButton *foundation.NSString, alternateButton *foundation.NSString, otherButton *foundation.NSString, docWindow NSWindow, modalDelegate objectivec.Object, didEndSelector objc.SEL, didDismissSelector objc.SEL, contextInfo uintptr, msgFormat *foundation.NSString)
var _nSBeginAlertSheetErr error

// TryNSBeginAlertSheet is like [NSBeginAlertSheet] but returns an error
// instead of panicking if NSBeginAlertSheet is unavailable at run time.
func TryNSBeginAlertSheet(title *foundation.NSString, defaultButton *foundation.NSString, alternateButton *foundation.NSString, otherButton *foundation.NSString, docWindow NSWindow, modalDelegate objectivec.Object, didEndSelector objc.SEL, didDismissSelector objc.SEL, contextInfo uintptr, msgFormat *foundation.NSString) error {
	if _nSBeginAlertSheet == nil {
		return symbolCallError("NSBeginAlertSheet", "10.0", _nSBeginAlertSheetErr)
	}
	_nSBeginAlertSheet(title, defaultButton, alternateButton, otherButton, docWindow, modalDelegate, didEndSelector, didDismissSelector, contextInfo, msgFormat)
	return nil
}

// NSBeginAlertSheet creates and runs an alert sheet.
//
// It panics if NSBeginAlertSheet is unavailable at run time;
// use [TryNSBeginAlertSheet] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.10. Use [NSAlert](<https://developer.apple.com/documentation/AppKit/NSAlert>) instead.
//
// See: https://developer.apple.com/documentation/AppKit/NSBeginAlertSheet
func NSBeginAlertSheet(title *foundation.NSString, defaultButton *foundation.NSString, alternateButton *foundation.NSString, otherButton *foundation.NSString, docWindow NSWindow, modalDelegate objectivec.Object, didEndSelector objc.SEL, didDismissSelector objc.SEL, contextInfo uintptr, msgFormat *foundation.NSString) {
	if callErr := TryNSBeginAlertSheet(title, defaultButton, alternateButton, otherButton, docWindow, modalDelegate, didEndSelector, didDismissSelector, contextInfo, msgFormat); callErr != nil {
		panic(callErr)
	}
}

var _nSBeginCriticalAlertSheet func(title *foundation.NSString, defaultButton *foundation.NSString, alternateButton *foundation.NSString, otherButton *foundation.NSString, docWindow NSWindow, modalDelegate objectivec.Object, didEndSelector objc.SEL, didDismissSelector objc.SEL, contextInfo uintptr, msgFormat *foundation.NSString)
var _nSBeginCriticalAlertSheetErr error

// TryNSBeginCriticalAlertSheet is like [NSBeginCriticalAlertSheet] but returns an error
// instead of panicking if NSBeginCriticalAlertSheet is unavailable at run time.
func TryNSBeginCriticalAlertSheet(title *foundation.NSString, defaultButton *foundation.NSString, alternateButton *foundation.NSString, otherButton *foundation.NSString, docWindow NSWindow, modalDelegate objectivec.Object, didEndSelector objc.SEL, didDismissSelector objc.SEL, contextInfo uintptr, msgFormat *foundation.NSString) error {
	if _nSBeginCriticalAlertSheet == nil {
		return symbolCallError("NSBeginCriticalAlertSheet", "10.0", _nSBeginCriticalAlertSheetErr)
	}
	_nSBeginCriticalAlertSheet(title, defaultButton, alternateButton, otherButton, docWindow, modalDelegate, didEndSelector, didDismissSelector, contextInfo, msgFormat)
	return nil
}

// NSBeginCriticalAlertSheet creates and runs a critical alert sheet.
//
// It panics if NSBeginCriticalAlertSheet is unavailable at run time;
// use [TryNSBeginCriticalAlertSheet] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.10. Use [NSAlert](<https://developer.apple.com/documentation/AppKit/NSAlert>) instead.
//
// See: https://developer.apple.com/documentation/AppKit/NSBeginCriticalAlertSheet
func NSBeginCriticalAlertSheet(title *foundation.NSString, defaultButton *foundation.NSString, alternateButton *foundation.NSString, otherButton *foundation.NSString, docWindow NSWindow, modalDelegate objectivec.Object, didEndSelector objc.SEL, didDismissSelector objc.SEL, contextInfo uintptr, msgFormat *foundation.NSString) {
	if callErr := TryNSBeginCriticalAlertSheet(title, defaultButton, alternateButton, otherButton, docWindow, modalDelegate, didEndSelector, didDismissSelector, contextInfo, msgFormat); callErr != nil {
		panic(callErr)
	}
}

var _nSBeginInformationalAlertSheet func(title *foundation.NSString, defaultButton *foundation.NSString, alternateButton *foundation.NSString, otherButton *foundation.NSString, docWindow NSWindow, modalDelegate objectivec.Object, didEndSelector objc.SEL, didDismissSelector objc.SEL, contextInfo uintptr, msgFormat *foundation.NSString)
var _nSBeginInformationalAlertSheetErr error

// TryNSBeginInformationalAlertSheet is like [NSBeginInformationalAlertSheet] but returns an error
// instead of panicking if NSBeginInformationalAlertSheet is unavailable at run time.
func TryNSBeginInformationalAlertSheet(title *foundation.NSString, defaultButton *foundation.NSString, alternateButton *foundation.NSString, otherButton *foundation.NSString, docWindow NSWindow, modalDelegate objectivec.Object, didEndSelector objc.SEL, didDismissSelector objc.SEL, contextInfo uintptr, msgFormat *foundation.NSString) error {
	if _nSBeginInformationalAlertSheet == nil {
		return symbolCallError("NSBeginInformationalAlertSheet", "10.0", _nSBeginInformationalAlertSheetErr)
	}
	_nSBeginInformationalAlertSheet(title, defaultButton, alternateButton, otherButton, docWindow, modalDelegate, didEndSelector, didDismissSelector, contextInfo, msgFormat)
	return nil
}

// NSBeginInformationalAlertSheet creates and runs an informational alert sheet.
//
// It panics if NSBeginInformationalAlertSheet is unavailable at run time;
// use [TryNSBeginInformationalAlertSheet] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.10. Use [NSAlert](<https://developer.apple.com/documentation/AppKit/NSAlert>) instead.
//
// See: https://developer.apple.com/documentation/AppKit/NSBeginInformationalAlertSheet
func NSBeginInformationalAlertSheet(title *foundation.NSString, defaultButton *foundation.NSString, alternateButton *foundation.NSString, otherButton *foundation.NSString, docWindow NSWindow, modalDelegate objectivec.Object, didEndSelector objc.SEL, didDismissSelector objc.SEL, contextInfo uintptr, msgFormat *foundation.NSString) {
	if callErr := TryNSBeginInformationalAlertSheet(title, defaultButton, alternateButton, otherButton, docWindow, modalDelegate, didEndSelector, didDismissSelector, contextInfo, msgFormat); callErr != nil {
		panic(callErr)
	}
}

var _nSBestDepth func(colorSpace NSColorSpaceName, bps int, bpp int, planar bool, exactMatch *bool) NSWindowDepth
var _nSBestDepthErr error

// TryNSBestDepth is like [NSBestDepth] but returns an error
// instead of panicking if NSBestDepth is unavailable at run time.
func TryNSBestDepth(colorSpace NSColorSpaceName, bps int, bpp int, planar bool, exactMatch *bool) (NSWindowDepth, error) {
	if _nSBestDepth == nil {
		return *new(NSWindowDepth), symbolCallError("NSBestDepth", "", _nSBestDepthErr)
	}
	return _nSBestDepth(colorSpace, bps, bpp, planar, exactMatch), nil
}

// NSBestDepth attempts to return a window depth adequate for the specified parameters.
//
// It panics if NSBestDepth is unavailable at run time;
// use [TryNSBestDepth] to get an error instead.
//
// See: https://developer.apple.com/documentation/AppKit/NSBestDepth
func NSBestDepth(colorSpace NSColorSpaceName, bps int, bpp int, planar bool, exactMatch *bool) NSWindowDepth {
	result, callErr := TryNSBestDepth(colorSpace, bps, bpp, planar, exactMatch)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nSBitsPerPixelFromDepthSymbol uintptr
var _nSBitsPerPixelFromDepthErr error

// TryNSBitsPerPixelFromDepth is like [NSBitsPerPixelFromDepth] but returns an error
// instead of panicking if NSBitsPerPixelFromDepth is unavailable at run time.
func TryNSBitsPerPixelFromDepth(depth NSWindowDepth) (int, error) {
	if _nSBitsPerPixelFromDepthSymbol == 0 {
		return 0, symbolCallError("NSBitsPerPixelFromDepth", "", _nSBitsPerPixelFromDepthErr)
	}
	_r1 := appleffi.Call1(_nSBitsPerPixelFromDepthSymbol, uintptr(depth))
	return int(_r1), nil
}

// NSBitsPerPixelFromDepth returns the bits per pixel for the specified window depth.
//
// It panics if NSBitsPerPixelFromDepth is unavailable at run time;
// use [TryNSBitsPerPixelFromDepth] to get an error instead.
//
// See: https://developer.apple.com/documentation/AppKit/NSWindow/Depth/bitsPerPixel
func NSBitsPerPixelFromDepth(depth NSWindowDepth) int {
	result, callErr := TryNSBitsPerPixelFromDepth(depth)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nSBitsPerSampleFromDepthSymbol uintptr
var _nSBitsPerSampleFromDepthErr error

// TryNSBitsPerSampleFromDepth is like [NSBitsPerSampleFromDepth] but returns an error
// instead of panicking if NSBitsPerSampleFromDepth is unavailable at run time.
func TryNSBitsPerSampleFromDepth(depth NSWindowDepth) (int, error) {
	if _nSBitsPerSampleFromDepthSymbol == 0 {
		return 0, symbolCallError("NSBitsPerSampleFromDepth", "", _nSBitsPerSampleFromDepthErr)
	}
	_r1 := appleffi.Call1(_nSBitsPerSampleFromDepthSymbol, uintptr(depth))
	return int(_r1), nil
}

// NSBitsPerSampleFromDepth returns the bits per sample for the specified window depth.
//
// It panics if NSBitsPerSampleFromDepth is unavailable at run time;
// use [TryNSBitsPerSampleFromDepth] to get an error instead.
//
// See: https://developer.apple.com/documentation/AppKit/NSWindow/Depth/bitsPerSample
func NSBitsPerSampleFromDepth(depth NSWindowDepth) int {
	result, callErr := TryNSBitsPerSampleFromDepth(depth)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nSColorSpaceFromDepth func(depth NSWindowDepth) NSColorSpaceName
var _nSColorSpaceFromDepthErr error

// TryNSColorSpaceFromDepth is like [NSColorSpaceFromDepth] but returns an error
// instead of panicking if NSColorSpaceFromDepth is unavailable at run time.
func TryNSColorSpaceFromDepth(depth NSWindowDepth) (NSColorSpaceName, error) {
	if _nSColorSpaceFromDepth == nil {
		return *new(NSColorSpaceName), symbolCallError("NSColorSpaceFromDepth", "", _nSColorSpaceFromDepthErr)
	}
	return _nSColorSpaceFromDepth(depth), nil
}

// NSColorSpaceFromDepth returns the name of the color space corresponding to the passed window depth.
//
// It panics if NSColorSpaceFromDepth is unavailable at run time;
// use [TryNSColorSpaceFromDepth] to get an error instead.
//
// See: https://developer.apple.com/documentation/AppKit/NSWindow/Depth/colorSpaceName
func NSColorSpaceFromDepth(depth NSWindowDepth) NSColorSpaceName {
	result, callErr := TryNSColorSpaceFromDepth(depth)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nSConvertGlyphsToPackedGlyphs func(glBuf *NSGlyph, count int, packing NSMultibyteGlyphPacking, packedGlyphs string) int
var _nSConvertGlyphsToPackedGlyphsErr error

// TryNSConvertGlyphsToPackedGlyphs is like [NSConvertGlyphsToPackedGlyphs] but returns an error
// instead of panicking if NSConvertGlyphsToPackedGlyphs is unavailable at run time.
func TryNSConvertGlyphsToPackedGlyphs(glBuf *NSGlyph, count int, packing NSMultibyteGlyphPacking, packedGlyphs string) (int, error) {
	if _nSConvertGlyphsToPackedGlyphs == nil {
		return 0, symbolCallError("NSConvertGlyphsToPackedGlyphs", "10.0", _nSConvertGlyphsToPackedGlyphsErr)
	}
	return _nSConvertGlyphsToPackedGlyphs(glBuf, count, packing, packedGlyphs), nil
}

// NSConvertGlyphsToPackedGlyphs prepares a set of glyphs for processing by character-based routines.
//
// It panics if NSConvertGlyphsToPackedGlyphs is unavailable at run time;
// use [TryNSConvertGlyphsToPackedGlyphs] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.13.
//
// See: https://developer.apple.com/documentation/AppKit/NSConvertGlyphsToPackedGlyphs(_:_:_:_:)
func NSConvertGlyphsToPackedGlyphs(glBuf *NSGlyph, count int, packing NSMultibyteGlyphPacking, packedGlyphs string) int {
	result, callErr := TryNSConvertGlyphsToPackedGlyphs(glBuf, count, packing, packedGlyphs)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nSCopyBits func(srcGState int, srcRect corefoundation.CGRect, destPoint corefoundation.CGPoint)
var _nSCopyBitsErr error

// TryNSCopyBits is like [NSCopyBits] but returns an error
// instead of panicking if NSCopyBits is unavailable at run time.
func TryNSCopyBits(srcGState int, srcRect corefoundation.CGRect, destPoint corefoundation.CGPoint) error {
	if _nSCopyBits == nil {
		return symbolCallError("NSCopyBits", "10.0", _nSCopyBitsErr)
	}
	_nSCopyBits(srcGState, srcRect, destPoint)
	return nil
}

// NSCopyBits copies a bitmap image to the location specified by a destination point.
//
// It panics if NSCopyBits is unavailable at run time;
// use [TryNSCopyBits] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.10.
//
// See: https://developer.apple.com/documentation/AppKit/NSCopyBits(_:_:_:)
func NSCopyBits(srcGState int, srcRect corefoundation.CGRect, destPoint corefoundation.CGPoint) {
	if callErr := TryNSCopyBits(srcGState, srcRect, destPoint); callErr != nil {
		panic(callErr)
	}
}

var _nSCountWindowsSymbol uintptr
var _nSCountWindowsErr error

// TryNSCountWindows is like [NSCountWindows] but returns an error
// instead of panicking if NSCountWindows is unavailable at run time.
func TryNSCountWindows(count *int) error {
	if _nSCountWindowsSymbol == 0 {
		return symbolCallError("NSCountWindows", "10.0", _nSCountWindowsErr)
	}
	appleffi.Call1(_nSCountWindowsSymbol, uintptr(unsafe.Pointer(count)))
	return nil
}

// NSCountWindows counts the number of onscreen windows.
//
// It panics if NSCountWindows is unavailable at run time;
// use [TryNSCountWindows] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/AppKit/NSCountWindows
func NSCountWindows(count *int) {
	if callErr := TryNSCountWindows(count); callErr != nil {
		panic(callErr)
	}
}

var _nSCountWindowsForContextSymbol uintptr
var _nSCountWindowsForContextErr error

// TryNSCountWindowsForContext is like [NSCountWindowsForContext] but returns an error
// instead of panicking if NSCountWindowsForContext is unavailable at run time.
func TryNSCountWindowsForContext(context int, count *int) error {
	if _nSCountWindowsForContextSymbol == 0 {
		return symbolCallError("NSCountWindowsForContext", "10.0", _nSCountWindowsForContextErr)
	}
	appleffi.Call2(_nSCountWindowsForContextSymbol, uintptr(context), uintptr(unsafe.Pointer(count)))
	return nil
}

// NSCountWindowsForContext counts the number of onscreen windows belonging to a particular application.
//
// It panics if NSCountWindowsForContext is unavailable at run time;
// use [TryNSCountWindowsForContext] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/AppKit/NSCountWindowsForContext
func NSCountWindowsForContext(context int, count *int) {
	if callErr := TryNSCountWindowsForContext(context, count); callErr != nil {
		panic(callErr)
	}
}

var _nSCreateFileContentsPboardType func(fileType *foundation.NSString) NSPasteboardType
var _nSCreateFileContentsPboardTypeErr error

// TryNSCreateFileContentsPboardType is like [NSCreateFileContentsPboardType] but returns an error
// instead of panicking if NSCreateFileContentsPboardType is unavailable at run time.
func TryNSCreateFileContentsPboardType(fileType *foundation.NSString) (NSPasteboardType, error) {
	if _nSCreateFileContentsPboardType == nil {
		return *new(NSPasteboardType), symbolCallError("NSCreateFileContentsPboardType", "", _nSCreateFileContentsPboardTypeErr)
	}
	return _nSCreateFileContentsPboardType(fileType), nil
}

// NSCreateFileContentsPboardType returns a pasteboard type based on the passed file type.
//
// It panics if NSCreateFileContentsPboardType is unavailable at run time;
// use [TryNSCreateFileContentsPboardType] to get an error instead.
//
// Deprecated: The file contents pboard type allowed you to synthesize a pboard type for a file’s contents based on the file’s extension. Using the UTI of a file to represent its contents now replaces this functionality.
//
// See: https://developer.apple.com/documentation/AppKit/NSPasteboard/PasteboardType/fileContentsType(forPathExtension:)
func NSCreateFileContentsPboardType(fileType *foundation.NSString) NSPasteboardType {
	result, callErr := TryNSCreateFileContentsPboardType(fileType)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nSCreateFilenamePboardType func(fileType *foundation.NSString) NSPasteboardType
var _nSCreateFilenamePboardTypeErr error

// TryNSCreateFilenamePboardType is like [NSCreateFilenamePboardType] but returns an error
// instead of panicking if NSCreateFilenamePboardType is unavailable at run time.
func TryNSCreateFilenamePboardType(fileType *foundation.NSString) (NSPasteboardType, error) {
	if _nSCreateFilenamePboardType == nil {
		return *new(NSPasteboardType), symbolCallError("NSCreateFilenamePboardType", "", _nSCreateFilenamePboardTypeErr)
	}
	return _nSCreateFilenamePboardType(fileType), nil
}

// NSCreateFilenamePboardType returns a pasteboard type based on the passed file type.
//
// It panics if NSCreateFilenamePboardType is unavailable at run time;
// use [TryNSCreateFilenamePboardType] to get an error instead.
//
// Deprecated: The file contents pboard type allowed you to synthesize a pboard type for a file’s contents based on the file’s extension. Using the UTI of a file to represent its contents now replaces this functionality.
//
// See: https://developer.apple.com/documentation/AppKit/NSPasteboard/PasteboardType/fileNameType(forPathExtension:)
func NSCreateFilenamePboardType(fileType *foundation.NSString) NSPasteboardType {
	result, callErr := TryNSCreateFilenamePboardType(fileType)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nSDisableScreenUpdatesSymbol uintptr
var _nSDisableScreenUpdatesErr error

// TryNSDisableScreenUpdates is like [NSDisableScreenUpdates] but returns an error
// instead of panicking if NSDisableScreenUpdates is unavailable at run time.
func TryNSDisableScreenUpdates() error {
	if _nSDisableScreenUpdatesSymbol == 0 {
		return symbolCallError("NSDisableScreenUpdates", "10.0", _nSDisableScreenUpdatesErr)
	}
	appleffi.Call0(_nSDisableScreenUpdatesSymbol)
	return nil
}

// NSDisableScreenUpdates disables screen updates.
//
// It panics if NSDisableScreenUpdates is unavailable at run time;
// use [TryNSDisableScreenUpdates] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.11. As of 10.11 it is not generally necessary to take explicit action to achieve visual atomicity. +[NSAnimationContext runAnimationGroup:] and other similar methods can be used when a stronger than normal need for visual atomicity is required. The NSAnimationContext methods do not suffer from the same performance problems as NSDisableScreenUpdates.
//
// See: https://developer.apple.com/documentation/AppKit/NSDisableScreenUpdates()
func NSDisableScreenUpdates() {
	if callErr := TryNSDisableScreenUpdates(); callErr != nil {
		panic(callErr)
	}
}

var _nSDottedFrameRect func(rect corefoundation.CGRect)
var _nSDottedFrameRectErr error

// TryNSDottedFrameRect is like [NSDottedFrameRect] but returns an error
// instead of panicking if NSDottedFrameRect is unavailable at run time.
func TryNSDottedFrameRect(rect corefoundation.CGRect) error {
	if _nSDottedFrameRect == nil {
		return symbolCallError("NSDottedFrameRect", "", _nSDottedFrameRectErr)
	}
	_nSDottedFrameRect(rect)
	return nil
}

// NSDottedFrameRect draws a bordered rectangle.
//
// It panics if NSDottedFrameRect is unavailable at run time;
// use [TryNSDottedFrameRect] to get an error instead.
//
// See: https://developer.apple.com/documentation/AppKit/NSDottedFrameRect(_:)
func NSDottedFrameRect(rect corefoundation.CGRect) {
	if callErr := TryNSDottedFrameRect(rect); callErr != nil {
		panic(callErr)
	}
}

var _nSDrawBitmap func(rect corefoundation.CGRect, width int, height int, bps int, spp int, bpp int, bpr int, isPlanar bool, hasAlpha bool, colorSpaceName NSColorSpaceName, data **byte)
var _nSDrawBitmapErr error

// TryNSDrawBitmap is like [NSDrawBitmap] but returns an error
// instead of panicking if NSDrawBitmap is unavailable at run time.
func TryNSDrawBitmap(rect corefoundation.CGRect, width int, height int, bps int, spp int, bpp int, bpr int, isPlanar bool, hasAlpha bool, colorSpaceName NSColorSpaceName, data **byte) error {
	if _nSDrawBitmap == nil {
		return symbolCallError("NSDrawBitmap", "", _nSDrawBitmapErr)
	}
	_nSDrawBitmap(rect, width, height, bps, spp, bpp, bpr, isPlanar, hasAlpha, colorSpaceName, data)
	return nil
}

// NSDrawBitmap draws a bitmap image.
//
// It panics if NSDrawBitmap is unavailable at run time;
// use [TryNSDrawBitmap] to get an error instead.
//
// See: https://developer.apple.com/documentation/AppKit/NSDrawBitmap(_:_:_:_:_:_:_:_:_:_:_:)
func NSDrawBitmap(rect corefoundation.CGRect, width int, height int, bps int, spp int, bpp int, bpr int, isPlanar bool, hasAlpha bool, colorSpaceName NSColorSpaceName, data **byte) {
	if callErr := TryNSDrawBitmap(rect, width, height, bps, spp, bpp, bpr, isPlanar, hasAlpha, colorSpaceName, data); callErr != nil {
		panic(callErr)
	}
}

var _nSDrawButton func(rect corefoundation.CGRect, clipRect corefoundation.CGRect)
var _nSDrawButtonErr error

// TryNSDrawButton is like [NSDrawButton] but returns an error
// instead of panicking if NSDrawButton is unavailable at run time.
func TryNSDrawButton(rect corefoundation.CGRect, clipRect corefoundation.CGRect) error {
	if _nSDrawButton == nil {
		return symbolCallError("NSDrawButton", "", _nSDrawButtonErr)
	}
	_nSDrawButton(rect, clipRect)
	return nil
}

// NSDrawButton draws a gray-filled rectangle representing a user-interface button.
//
// It panics if NSDrawButton is unavailable at run time;
// use [TryNSDrawButton] to get an error instead.
//
// See: https://developer.apple.com/documentation/AppKit/NSDrawButton(_:_:)
func NSDrawButton(rect corefoundation.CGRect, clipRect corefoundation.CGRect) {
	if callErr := TryNSDrawButton(rect, clipRect); callErr != nil {
		panic(callErr)
	}
}

var _nSDrawColorTiledRects func(boundsRect corefoundation.CGRect, clipRect corefoundation.CGRect, sides *foundation.NSRectEdge, colors *NSColor, count int) corefoundation.CGRect
var _nSDrawColorTiledRectsErr error

// TryNSDrawColorTiledRects is like [NSDrawColorTiledRects] but returns an error
// instead of panicking if NSDrawColorTiledRects is unavailable at run time.
func TryNSDrawColorTiledRects(boundsRect corefoundation.CGRect, clipRect corefoundation.CGRect, sides *foundation.NSRectEdge, colors *NSColor, count int) (corefoundation.CGRect, error) {
	if _nSDrawColorTiledRects == nil {
		return corefoundation.CGRect{}, symbolCallError("NSDrawColorTiledRects", "", _nSDrawColorTiledRectsErr)
	}
	return _nSDrawColorTiledRects(boundsRect, clipRect, sides, colors, count), nil
}

// NSDrawColorTiledRects draws a single-color, bordered rectangle.
//
// It panics if NSDrawColorTiledRects is unavailable at run time;
// use [TryNSDrawColorTiledRects] to get an error instead.
//
// See: https://developer.apple.com/documentation/AppKit/NSDrawColorTiledRects(_:_:_:_:_:)
func NSDrawColorTiledRects(boundsRect corefoundation.CGRect, clipRect corefoundation.CGRect, sides *foundation.NSRectEdge, colors *NSColor, count int) corefoundation.CGRect {
	result, callErr := TryNSDrawColorTiledRects(boundsRect, clipRect, sides, colors, count)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nSDrawDarkBezel func(rect corefoundation.CGRect, clipRect corefoundation.CGRect)
var _nSDrawDarkBezelErr error

// TryNSDrawDarkBezel is like [NSDrawDarkBezel] but returns an error
// instead of panicking if NSDrawDarkBezel is unavailable at run time.
func TryNSDrawDarkBezel(rect corefoundation.CGRect, clipRect corefoundation.CGRect) error {
	if _nSDrawDarkBezel == nil {
		return symbolCallError("NSDrawDarkBezel", "", _nSDrawDarkBezelErr)
	}
	_nSDrawDarkBezel(rect, clipRect)
	return nil
}

// NSDrawDarkBezel draws a dark gray-filled rectangle with a bezel border.
//
// It panics if NSDrawDarkBezel is unavailable at run time;
// use [TryNSDrawDarkBezel] to get an error instead.
//
// See: https://developer.apple.com/documentation/AppKit/NSDrawDarkBezel(_:_:)
func NSDrawDarkBezel(rect corefoundation.CGRect, clipRect corefoundation.CGRect) {
	if callErr := TryNSDrawDarkBezel(rect, clipRect); callErr != nil {
		panic(callErr)
	}
}

var _nSDrawGrayBezel func(rect corefoundation.CGRect, clipRect corefoundation.CGRect)
var _nSDrawGrayBezelErr error

// TryNSDrawGrayBezel is like [NSDrawGrayBezel] but returns an error
// instead of panicking if NSDrawGrayBezel is unavailable at run time.
func TryNSDrawGrayBezel(rect corefoundation.CGRect, clipRect corefoundation.CGRect) error {
	if _nSDrawGrayBezel == nil {
		return symbolCallError("NSDrawGrayBezel", "", _nSDrawGrayBezelErr)
	}
	_nSDrawGrayBezel(rect, clipRect)
	return nil
}

// NSDrawGrayBezel draws a gray-filled rectangle with a bezel border.
//
// It panics if NSDrawGrayBezel is unavailable at run time;
// use [TryNSDrawGrayBezel] to get an error instead.
//
// See: https://developer.apple.com/documentation/AppKit/NSDrawGrayBezel(_:_:)
func NSDrawGrayBezel(rect corefoundation.CGRect, clipRect corefoundation.CGRect) {
	if callErr := TryNSDrawGrayBezel(rect, clipRect); callErr != nil {
		panic(callErr)
	}
}

var _nSDrawGroove func(rect corefoundation.CGRect, clipRect corefoundation.CGRect)
var _nSDrawGrooveErr error

// TryNSDrawGroove is like [NSDrawGroove] but returns an error
// instead of panicking if NSDrawGroove is unavailable at run time.
func TryNSDrawGroove(rect corefoundation.CGRect, clipRect corefoundation.CGRect) error {
	if _nSDrawGroove == nil {
		return symbolCallError("NSDrawGroove", "", _nSDrawGrooveErr)
	}
	_nSDrawGroove(rect, clipRect)
	return nil
}

// NSDrawGroove draws a gray-filled rectangle with a groove border.
//
// It panics if NSDrawGroove is unavailable at run time;
// use [TryNSDrawGroove] to get an error instead.
//
// See: https://developer.apple.com/documentation/AppKit/NSDrawGroove(_:_:)
func NSDrawGroove(rect corefoundation.CGRect, clipRect corefoundation.CGRect) {
	if callErr := TryNSDrawGroove(rect, clipRect); callErr != nil {
		panic(callErr)
	}
}

var _nSDrawLightBezel func(rect corefoundation.CGRect, clipRect corefoundation.CGRect)
var _nSDrawLightBezelErr error

// TryNSDrawLightBezel is like [NSDrawLightBezel] but returns an error
// instead of panicking if NSDrawLightBezel is unavailable at run time.
func TryNSDrawLightBezel(rect corefoundation.CGRect, clipRect corefoundation.CGRect) error {
	if _nSDrawLightBezel == nil {
		return symbolCallError("NSDrawLightBezel", "", _nSDrawLightBezelErr)
	}
	_nSDrawLightBezel(rect, clipRect)
	return nil
}

// NSDrawLightBezel draws a white-filled rectangle with a bezel border.
//
// It panics if NSDrawLightBezel is unavailable at run time;
// use [TryNSDrawLightBezel] to get an error instead.
//
// See: https://developer.apple.com/documentation/AppKit/NSDrawLightBezel(_:_:)
func NSDrawLightBezel(rect corefoundation.CGRect, clipRect corefoundation.CGRect) {
	if callErr := TryNSDrawLightBezel(rect, clipRect); callErr != nil {
		panic(callErr)
	}
}

var _nSDrawNinePartImage func(frame corefoundation.CGRect, topLeftCorner NSImage, topEdgeFill NSImage, topRightCorner NSImage, leftEdgeFill NSImage, centerFill NSImage, rightEdgeFill NSImage, bottomLeftCorner NSImage, bottomEdgeFill NSImage, bottomRightCorner NSImage, op NSCompositingOperation, alphaFraction float64, flipped bool)
var _nSDrawNinePartImageErr error

// TryNSDrawNinePartImage is like [NSDrawNinePartImage] but returns an error
// instead of panicking if NSDrawNinePartImage is unavailable at run time.
func TryNSDrawNinePartImage(frame corefoundation.CGRect, topLeftCorner NSImage, topEdgeFill NSImage, topRightCorner NSImage, leftEdgeFill NSImage, centerFill NSImage, rightEdgeFill NSImage, bottomLeftCorner NSImage, bottomEdgeFill NSImage, bottomRightCorner NSImage, op NSCompositingOperation, alphaFraction float64, flipped bool) error {
	if _nSDrawNinePartImage == nil {
		return symbolCallError("NSDrawNinePartImage", "10.5", _nSDrawNinePartImageErr)
	}
	_nSDrawNinePartImage(frame, topLeftCorner, topEdgeFill, topRightCorner, leftEdgeFill, centerFill, rightEdgeFill, bottomLeftCorner, bottomEdgeFill, bottomRightCorner, op, alphaFraction, flipped)
	return nil
}

// NSDrawNinePartImage draws a nine-part tiled image.
//
// It panics if NSDrawNinePartImage is unavailable at run time;
// use [TryNSDrawNinePartImage] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/AppKit/NSDrawNinePartImage(_:_:_:_:_:_:_:_:_:_:_:_:_:)
func NSDrawNinePartImage(frame corefoundation.CGRect, topLeftCorner NSImage, topEdgeFill NSImage, topRightCorner NSImage, leftEdgeFill NSImage, centerFill NSImage, rightEdgeFill NSImage, bottomLeftCorner NSImage, bottomEdgeFill NSImage, bottomRightCorner NSImage, op NSCompositingOperation, alphaFraction float64, flipped bool) {
	if callErr := TryNSDrawNinePartImage(frame, topLeftCorner, topEdgeFill, topRightCorner, leftEdgeFill, centerFill, rightEdgeFill, bottomLeftCorner, bottomEdgeFill, bottomRightCorner, op, alphaFraction, flipped); callErr != nil {
		panic(callErr)
	}
}

var _nSDrawThreePartImage func(frame corefoundation.CGRect, startCap NSImage, centerFill NSImage, endCap NSImage, vertical bool, op NSCompositingOperation, alphaFraction float64, flipped bool)
var _nSDrawThreePartImageErr error

// TryNSDrawThreePartImage is like [NSDrawThreePartImage] but returns an error
// instead of panicking if NSDrawThreePartImage is unavailable at run time.
func TryNSDrawThreePartImage(frame corefoundation.CGRect, startCap NSImage, centerFill NSImage, endCap NSImage, vertical bool, op NSCompositingOperation, alphaFraction float64, flipped bool) error {
	if _nSDrawThreePartImage == nil {
		return symbolCallError("NSDrawThreePartImage", "10.5", _nSDrawThreePartImageErr)
	}
	_nSDrawThreePartImage(frame, startCap, centerFill, endCap, vertical, op, alphaFraction, flipped)
	return nil
}

// NSDrawThreePartImage draws a three-part tiled image.
//
// It panics if NSDrawThreePartImage is unavailable at run time;
// use [TryNSDrawThreePartImage] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/AppKit/NSDrawThreePartImage(_:_:_:_:_:_:_:_:)
func NSDrawThreePartImage(frame corefoundation.CGRect, startCap NSImage, centerFill NSImage, endCap NSImage, vertical bool, op NSCompositingOperation, alphaFraction float64, flipped bool) {
	if callErr := TryNSDrawThreePartImage(frame, startCap, centerFill, endCap, vertical, op, alphaFraction, flipped); callErr != nil {
		panic(callErr)
	}
}

var _nSDrawTiledRects func(boundsRect corefoundation.CGRect, clipRect corefoundation.CGRect, sides *foundation.NSRectEdge, grays *float64, count int) corefoundation.CGRect
var _nSDrawTiledRectsErr error

// TryNSDrawTiledRects is like [NSDrawTiledRects] but returns an error
// instead of panicking if NSDrawTiledRects is unavailable at run time.
func TryNSDrawTiledRects(boundsRect corefoundation.CGRect, clipRect corefoundation.CGRect, sides *foundation.NSRectEdge, grays *float64, count int) (corefoundation.CGRect, error) {
	if _nSDrawTiledRects == nil {
		return corefoundation.CGRect{}, symbolCallError("NSDrawTiledRects", "", _nSDrawTiledRectsErr)
	}
	return _nSDrawTiledRects(boundsRect, clipRect, sides, grays, count), nil
}

// NSDrawTiledRects draws rectangles with borders.
//
// It panics if NSDrawTiledRects is unavailable at run time;
// use [TryNSDrawTiledRects] to get an error instead.
//
// See: https://developer.apple.com/documentation/AppKit/NSDrawTiledRects(_:_:_:_:_:)
func NSDrawTiledRects(boundsRect corefoundation.CGRect, clipRect corefoundation.CGRect, sides *foundation.NSRectEdge, grays *float64, count int) corefoundation.CGRect {
	result, callErr := TryNSDrawTiledRects(boundsRect, clipRect, sides, grays, count)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nSDrawWhiteBezel func(rect corefoundation.CGRect, clipRect corefoundation.CGRect)
var _nSDrawWhiteBezelErr error

// TryNSDrawWhiteBezel is like [NSDrawWhiteBezel] but returns an error
// instead of panicking if NSDrawWhiteBezel is unavailable at run time.
func TryNSDrawWhiteBezel(rect corefoundation.CGRect, clipRect corefoundation.CGRect) error {
	if _nSDrawWhiteBezel == nil {
		return symbolCallError("NSDrawWhiteBezel", "", _nSDrawWhiteBezelErr)
	}
	_nSDrawWhiteBezel(rect, clipRect)
	return nil
}

// NSDrawWhiteBezel draws a white-filled rectangle with a bezel border.
//
// It panics if NSDrawWhiteBezel is unavailable at run time;
// use [TryNSDrawWhiteBezel] to get an error instead.
//
// See: https://developer.apple.com/documentation/AppKit/NSDrawWhiteBezel(_:_:)
func NSDrawWhiteBezel(rect corefoundation.CGRect, clipRect corefoundation.CGRect) {
	if callErr := TryNSDrawWhiteBezel(rect, clipRect); callErr != nil {
		panic(callErr)
	}
}

var _nSDrawWindowBackground func(rect corefoundation.CGRect)
var _nSDrawWindowBackgroundErr error

// TryNSDrawWindowBackground is like [NSDrawWindowBackground] but returns an error
// instead of panicking if NSDrawWindowBackground is unavailable at run time.
func TryNSDrawWindowBackground(rect corefoundation.CGRect) error {
	if _nSDrawWindowBackground == nil {
		return symbolCallError("NSDrawWindowBackground", "", _nSDrawWindowBackgroundErr)
	}
	_nSDrawWindowBackground(rect)
	return nil
}

// NSDrawWindowBackground draws the window’s default background pattern into the specified rectangle of the currently focused view.
//
// It panics if NSDrawWindowBackground is unavailable at run time;
// use [TryNSDrawWindowBackground] to get an error instead.
//
// See: https://developer.apple.com/documentation/AppKit/NSDrawWindowBackground(_:)
func NSDrawWindowBackground(rect corefoundation.CGRect) {
	if callErr := TryNSDrawWindowBackground(rect); callErr != nil {
		panic(callErr)
	}
}

var _nSEnableScreenUpdatesSymbol uintptr
var _nSEnableScreenUpdatesErr error

// TryNSEnableScreenUpdates is like [NSEnableScreenUpdates] but returns an error
// instead of panicking if NSEnableScreenUpdates is unavailable at run time.
func TryNSEnableScreenUpdates() error {
	if _nSEnableScreenUpdatesSymbol == 0 {
		return symbolCallError("NSEnableScreenUpdates", "10.0", _nSEnableScreenUpdatesErr)
	}
	appleffi.Call0(_nSEnableScreenUpdatesSymbol)
	return nil
}

// NSEnableScreenUpdates enables screen updates.
//
// It panics if NSEnableScreenUpdates is unavailable at run time;
// use [TryNSEnableScreenUpdates] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.11. As of 10.11 it is not generally necessary to take explicit action to achieve visual atomicity. +[NSAnimationContext runAnimationGroup:] and other similar methods can be used when a stronger than normal need for visual atomicity is required. The NSAnimationContext methods do not suffer from the same performance problems as NSEnableScreenUpdates.
//
// See: https://developer.apple.com/documentation/AppKit/NSEnableScreenUpdates()
func NSEnableScreenUpdates() {
	if callErr := TryNSEnableScreenUpdates(); callErr != nil {
		panic(callErr)
	}
}

var _nSEraseRect func(rect corefoundation.CGRect)
var _nSEraseRectErr error

// TryNSEraseRect is like [NSEraseRect] but returns an error
// instead of panicking if NSEraseRect is unavailable at run time.
func TryNSEraseRect(rect corefoundation.CGRect) error {
	if _nSEraseRect == nil {
		return symbolCallError("NSEraseRect", "", _nSEraseRectErr)
	}
	_nSEraseRect(rect)
	return nil
}

// NSEraseRect erases the specified rect by filling it with white.
//
// It panics if NSEraseRect is unavailable at run time;
// use [TryNSEraseRect] to get an error instead.
//
// See: https://developer.apple.com/documentation/AppKit/NSEraseRect(_:)
func NSEraseRect(rect corefoundation.CGRect) {
	if callErr := TryNSEraseRect(rect); callErr != nil {
		panic(callErr)
	}
}

var _nSFrameRect func(rect corefoundation.CGRect)
var _nSFrameRectErr error

// TryNSFrameRect is like [NSFrameRect] but returns an error
// instead of panicking if NSFrameRect is unavailable at run time.
func TryNSFrameRect(rect corefoundation.CGRect) error {
	if _nSFrameRect == nil {
		return symbolCallError("NSFrameRect", "", _nSFrameRectErr)
	}
	_nSFrameRect(rect)
	return nil
}

// NSFrameRect draws a bordered rectangle.
//
// It panics if NSFrameRect is unavailable at run time;
// use [TryNSFrameRect] to get an error instead.
//
// See: https://developer.apple.com/documentation/AppKit/NSFrameRect
func NSFrameRect(rect corefoundation.CGRect) {
	if callErr := TryNSFrameRect(rect); callErr != nil {
		panic(callErr)
	}
}

var _nSFrameRectWithWidth func(rect corefoundation.CGRect, frameWidth float64)
var _nSFrameRectWithWidthErr error

// TryNSFrameRectWithWidth is like [NSFrameRectWithWidth] but returns an error
// instead of panicking if NSFrameRectWithWidth is unavailable at run time.
func TryNSFrameRectWithWidth(rect corefoundation.CGRect, frameWidth float64) error {
	if _nSFrameRectWithWidth == nil {
		return symbolCallError("NSFrameRectWithWidth", "", _nSFrameRectWithWidthErr)
	}
	_nSFrameRectWithWidth(rect, frameWidth)
	return nil
}

// NSFrameRectWithWidth draws a bordered rectangle.
//
// It panics if NSFrameRectWithWidth is unavailable at run time;
// use [TryNSFrameRectWithWidth] to get an error instead.
//
// See: https://developer.apple.com/documentation/AppKit/NSFrameRectWithWidth
func NSFrameRectWithWidth(rect corefoundation.CGRect, frameWidth float64) {
	if callErr := TryNSFrameRectWithWidth(rect, frameWidth); callErr != nil {
		panic(callErr)
	}
}

var _nSFrameRectWithWidthUsingOperation func(rect corefoundation.CGRect, frameWidth float64, op NSCompositingOperation)
var _nSFrameRectWithWidthUsingOperationErr error

// TryNSFrameRectWithWidthUsingOperation is like [NSFrameRectWithWidthUsingOperation] but returns an error
// instead of panicking if NSFrameRectWithWidthUsingOperation is unavailable at run time.
func TryNSFrameRectWithWidthUsingOperation(rect corefoundation.CGRect, frameWidth float64, op NSCompositingOperation) error {
	if _nSFrameRectWithWidthUsingOperation == nil {
		return symbolCallError("NSFrameRectWithWidthUsingOperation", "", _nSFrameRectWithWidthUsingOperationErr)
	}
	_nSFrameRectWithWidthUsingOperation(rect, frameWidth, op)
	return nil
}

// NSFrameRectWithWidthUsingOperation draws a bordered rectangle using the specified compositing operation.
//
// It panics if NSFrameRectWithWidthUsingOperation is unavailable at run time;
// use [TryNSFrameRectWithWidthUsingOperation] to get an error instead.
//
// See: https://developer.apple.com/documentation/AppKit/NSFrameRectWithWidthUsingOperation
func NSFrameRectWithWidthUsingOperation(rect corefoundation.CGRect, frameWidth float64, op NSCompositingOperation) {
	if callErr := TryNSFrameRectWithWidthUsingOperation(rect, frameWidth, op); callErr != nil {
		panic(callErr)
	}
}

var _nSGetAlertPanel func(title *foundation.NSString, msgFormat *foundation.NSString, defaultButton *foundation.NSString, alternateButton *foundation.NSString, otherButton *foundation.NSString) objectivec.Object
var _nSGetAlertPanelErr error

// TryNSGetAlertPanel is like [NSGetAlertPanel] but returns an error
// instead of panicking if NSGetAlertPanel is unavailable at run time.
func TryNSGetAlertPanel(title *foundation.NSString, msgFormat *foundation.NSString, defaultButton *foundation.NSString, alternateButton *foundation.NSString, otherButton *foundation.NSString) (objectivec.Object, error) {
	if _nSGetAlertPanel == nil {
		return objectivec.Object{}, symbolCallError("NSGetAlertPanel", "10.0", _nSGetAlertPanelErr)
	}
	return _nSGetAlertPanel(title, msgFormat, defaultButton, alternateButton, otherButton), nil
}

// NSGetAlertPanel returns an alert panel.
//
// It panics if NSGetAlertPanel is unavailable at run time;
// use [TryNSGetAlertPanel] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.10. Use [NSAlert](<https://developer.apple.com/documentation/AppKit/NSAlert>) instead.
//
// See: https://developer.apple.com/documentation/AppKit/NSGetAlertPanel
func NSGetAlertPanel(title *foundation.NSString, msgFormat *foundation.NSString, defaultButton *foundation.NSString, alternateButton *foundation.NSString, otherButton *foundation.NSString) objectivec.Object {
	result, callErr := TryNSGetAlertPanel(title, msgFormat, defaultButton, alternateButton, otherButton)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nSGetCriticalAlertPanel func(title *foundation.NSString, msgFormat *foundation.NSString, defaultButton *foundation.NSString, alternateButton *foundation.NSString, otherButton *foundation.NSString) objectivec.Object
var _nSGetCriticalAlertPanelErr error

// TryNSGetCriticalAlertPanel is like [NSGetCriticalAlertPanel] but returns an error
// instead of panicking if NSGetCriticalAlertPanel is unavailable at run time.
func TryNSGetCriticalAlertPanel(title *foundation.NSString, msgFormat *foundation.NSString, defaultButton *foundation.NSString, alternateButton *foundation.NSString, otherButton *foundation.NSString) (objectivec.Object, error) {
	if _nSGetCriticalAlertPanel == nil {
		return objectivec.Object{}, symbolCallError("NSGetCriticalAlertPanel", "10.0", _nSGetCriticalAlertPanelErr)
	}
	return _nSGetCriticalAlertPanel(title, msgFormat, defaultButton, alternateButton, otherButton), nil
}

// NSGetCriticalAlertPanel returns an alert panel to display a critical message.
//
// It panics if NSGetCriticalAlertPanel is unavailable at run time;
// use [TryNSGetCriticalAlertPanel] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.10. Use [NSAlert](<https://developer.apple.com/documentation/AppKit/NSAlert>) instead.
//
// See: https://developer.apple.com/documentation/AppKit/NSGetCriticalAlertPanel
func NSGetCriticalAlertPanel(title *foundation.NSString, msgFormat *foundation.NSString, defaultButton *foundation.NSString, alternateButton *foundation.NSString, otherButton *foundation.NSString) objectivec.Object {
	result, callErr := TryNSGetCriticalAlertPanel(title, msgFormat, defaultButton, alternateButton, otherButton)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nSGetFileType func(pboardType NSPasteboardType) *foundation.NSString
var _nSGetFileTypeErr error

// TryNSGetFileType is like [NSGetFileType] but returns an error
// instead of panicking if NSGetFileType is unavailable at run time.
func TryNSGetFileType(pboardType NSPasteboardType) (*foundation.NSString, error) {
	if _nSGetFileType == nil {
		return nil, symbolCallError("NSGetFileType", "", _nSGetFileTypeErr)
	}
	return _nSGetFileType(pboardType), nil
}

// NSGetFileType a file type based on the passed pasteboard type.
//
// It panics if NSGetFileType is unavailable at run time;
// use [TryNSGetFileType] to get an error instead.
//
// Deprecated: The file contents pboard type allowed you to synthesize a pboard type for a file’s contents based on the file’s extension. Using the UTI of a file to represent its contents now replaces this functionality.
//
// See: https://developer.apple.com/documentation/AppKit/NSPasteboard/PasteboardType/representedPathExtension
func NSGetFileType(pboardType NSPasteboardType) *foundation.NSString {
	result, callErr := TryNSGetFileType(pboardType)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nSGetFileTypes func(pboardTypes **foundation.NSString) []*foundation.NSString
var _nSGetFileTypesErr error

// TryNSGetFileTypes is like [NSGetFileTypes] but returns an error
// instead of panicking if NSGetFileTypes is unavailable at run time.
func TryNSGetFileTypes(pboardTypes []*foundation.NSString) ([]*foundation.NSString, error) {
	if _nSGetFileTypes == nil {
		return nil, symbolCallError("NSGetFileTypes", "", _nSGetFileTypesErr)
	}
	return _nSGetFileTypes(unsafe.SliceData(pboardTypes)), nil
}

// NSGetFileTypes returns an array of file types based on the passed pasteboard types.
//
// It panics if NSGetFileTypes is unavailable at run time;
// use [TryNSGetFileTypes] to get an error instead.
//
// Deprecated: The file contents pboard type allowed you to synthesize a pboard type for a file’s contents based on the file’s extension. Using the UTI of a file to represent its contents now replaces this functionality.
//
// See: https://developer.apple.com/documentation/AppKit/NSPasteboard/PasteboardType/representedPathExtensions(from:)
func NSGetFileTypes(pboardTypes []*foundation.NSString) []*foundation.NSString {
	result, callErr := TryNSGetFileTypes(pboardTypes)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nSGetInformationalAlertPanel func(title *foundation.NSString, msgFormat *foundation.NSString, defaultButton *foundation.NSString, alternateButton *foundation.NSString, otherButton *foundation.NSString) objectivec.Object
var _nSGetInformationalAlertPanelErr error

// TryNSGetInformationalAlertPanel is like [NSGetInformationalAlertPanel] but returns an error
// instead of panicking if NSGetInformationalAlertPanel is unavailable at run time.
func TryNSGetInformationalAlertPanel(title *foundation.NSString, msgFormat *foundation.NSString, defaultButton *foundation.NSString, alternateButton *foundation.NSString, otherButton *foundation.NSString) (objectivec.Object, error) {
	if _nSGetInformationalAlertPanel == nil {
		return objectivec.Object{}, symbolCallError("NSGetInformationalAlertPanel", "10.0", _nSGetInformationalAlertPanelErr)
	}
	return _nSGetInformationalAlertPanel(title, msgFormat, defaultButton, alternateButton, otherButton), nil
}

// NSGetInformationalAlertPanel returns an alert panel to display an informational message.
//
// It panics if NSGetInformationalAlertPanel is unavailable at run time;
// use [TryNSGetInformationalAlertPanel] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.10. Use [NSAlert](<https://developer.apple.com/documentation/AppKit/NSAlert>) instead.
//
// See: https://developer.apple.com/documentation/AppKit/NSGetInformationalAlertPanel
func NSGetInformationalAlertPanel(title *foundation.NSString, msgFormat *foundation.NSString, defaultButton *foundation.NSString, alternateButton *foundation.NSString, otherButton *foundation.NSString) objectivec.Object {
	result, callErr := TryNSGetInformationalAlertPanel(title, msgFormat, defaultButton, alternateButton, otherButton)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nSGetWindowServerMemory func(context int, virtualMemory *int, windowBackingMemory *int, windowDumpString foundation.NSString) int
var _nSGetWindowServerMemoryErr error

// TryNSGetWindowServerMemory is like [NSGetWindowServerMemory] but returns an error
// instead of panicking if NSGetWindowServerMemory is unavailable at run time.
func TryNSGetWindowServerMemory(context int, virtualMemory *int, windowBackingMemory *int, windowDumpString foundation.NSString) (int, error) {
	if _nSGetWindowServerMemory == nil {
		return 0, symbolCallError("NSGetWindowServerMemory", "10.0", _nSGetWindowServerMemoryErr)
	}
	return _nSGetWindowServerMemory(context, virtualMemory, windowBackingMemory, windowDumpString), nil
}

// NSGetWindowServerMemory returns the amount of memory being used by a context.
//
// It panics if NSGetWindowServerMemory is unavailable at run time;
// use [TryNSGetWindowServerMemory] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.14. Doesn't return anything useful since 10.0
//
// See: https://developer.apple.com/documentation/AppKit/NSGetWindowServerMemory(_:_:_:_:)
func NSGetWindowServerMemory(context int, virtualMemory *int, windowBackingMemory *int, windowDumpString foundation.NSString) int {
	result, callErr := TryNSGetWindowServerMemory(context, virtualMemory, windowBackingMemory, windowDumpString)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nSHighlightRect func(rect corefoundation.CGRect)
var _nSHighlightRectErr error

// TryNSHighlightRect is like [NSHighlightRect] but returns an error
// instead of panicking if NSHighlightRect is unavailable at run time.
func TryNSHighlightRect(rect corefoundation.CGRect) error {
	if _nSHighlightRect == nil {
		return symbolCallError("NSHighlightRect", "10.0", _nSHighlightRectErr)
	}
	_nSHighlightRect(rect)
	return nil
}

// NSHighlightRect highlights the specified rect by filling it with white.
//
// It panics if NSHighlightRect is unavailable at run time;
// use [TryNSHighlightRect] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.0.
//
// See: https://developer.apple.com/documentation/AppKit/NSHighlightRect
func NSHighlightRect(rect corefoundation.CGRect) {
	if callErr := TryNSHighlightRect(rect); callErr != nil {
		panic(callErr)
	}
}

var _nSInterfaceStyleForKey func(key *foundation.NSString, responder NSResponder) NSInterfaceStyle
var _nSInterfaceStyleForKeyErr error

// TryNSInterfaceStyleForKey is like [NSInterfaceStyleForKey] but returns an error
// instead of panicking if NSInterfaceStyleForKey is unavailable at run time.
func TryNSInterfaceStyleForKey(key *foundation.NSString, responder NSResponder) (NSInterfaceStyle, error) {
	if _nSInterfaceStyleForKey == nil {
		return *new(NSInterfaceStyle), symbolCallError("NSInterfaceStyleForKey", "10.0", _nSInterfaceStyleForKeyErr)
	}
	return _nSInterfaceStyleForKey(key, responder), nil
}

// NSInterfaceStyleForKey returns an interface style value for the specified key and responder.
//
// It panics if NSInterfaceStyleForKey is unavailable at run time;
// use [TryNSInterfaceStyleForKey] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.8.
//
// See: https://developer.apple.com/documentation/AppKit/NSInterfaceStyleForKey
func NSInterfaceStyleForKey(key *foundation.NSString, responder NSResponder) NSInterfaceStyle {
	result, callErr := TryNSInterfaceStyleForKey(key, responder)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nSIsControllerMarker func(object objectivec.Object) bool
var _nSIsControllerMarkerErr error

// TryNSIsControllerMarker is like [NSIsControllerMarker] but returns an error
// instead of panicking if NSIsControllerMarker is unavailable at run time.
func TryNSIsControllerMarker(object objectivec.Object) (bool, error) {
	if _nSIsControllerMarker == nil {
		return false, symbolCallError("NSIsControllerMarker", "", _nSIsControllerMarkerErr)
	}
	return _nSIsControllerMarker(object), nil
}

// NSIsControllerMarker tests whether a given object is special marker object used for indicating the state of a selection in relation to a key.
//
// It panics if NSIsControllerMarker is unavailable at run time;
// use [TryNSIsControllerMarker] to get an error instead.
//
// See: https://developer.apple.com/documentation/AppKit/NSIsControllerMarker(_:)
func NSIsControllerMarker(object objectivec.Object) bool {
	result, callErr := TryNSIsControllerMarker(object)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nSNumberOfColorComponents func(colorSpaceName NSColorSpaceName) int
var _nSNumberOfColorComponentsErr error

// TryNSNumberOfColorComponents is like [NSNumberOfColorComponents] but returns an error
// instead of panicking if NSNumberOfColorComponents is unavailable at run time.
func TryNSNumberOfColorComponents(colorSpaceName NSColorSpaceName) (int, error) {
	if _nSNumberOfColorComponents == nil {
		return 0, symbolCallError("NSNumberOfColorComponents", "", _nSNumberOfColorComponentsErr)
	}
	return _nSNumberOfColorComponents(colorSpaceName), nil
}

// NSNumberOfColorComponents returns the number of color components in the specified color space.
//
// It panics if NSNumberOfColorComponents is unavailable at run time;
// use [TryNSNumberOfColorComponents] to get an error instead.
//
// See: https://developer.apple.com/documentation/AppKit/NSColorSpaceName/numberOfColorComponents
func NSNumberOfColorComponents(colorSpaceName NSColorSpaceName) int {
	result, callErr := TryNSNumberOfColorComponents(colorSpaceName)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nSOpenGLGetOptionSymbol uintptr
var _nSOpenGLGetOptionErr error

// TryNSOpenGLGetOption is like [NSOpenGLGetOption] but returns an error
// instead of panicking if NSOpenGLGetOption is unavailable at run time.
func TryNSOpenGLGetOption(pname NSOpenGLGlobalOption, param int32) error {
	if _nSOpenGLGetOptionSymbol == 0 {
		return symbolCallError("NSOpenGLGetOption", "10.0", _nSOpenGLGetOptionErr)
	}
	appleffi.Call2(_nSOpenGLGetOptionSymbol, uintptr(pname), uintptr(param))
	return nil
}

// NSOpenGLGetOption returns global OpenGL options.
//
// It panics if NSOpenGLGetOption is unavailable at run time;
// use [TryNSOpenGLGetOption] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.14. The OpenGL API is deprecated. Use [Metal](<https://developer.apple.com/documentation/Metal>) and [MetalKit](<https://developer.apple.com/documentation/MetalKit>) instead.
//
// See: https://developer.apple.com/documentation/AppKit/NSOpenGLGetOption
func NSOpenGLGetOption(pname NSOpenGLGlobalOption, param int32) {
	if callErr := TryNSOpenGLGetOption(pname, param); callErr != nil {
		panic(callErr)
	}
}

var _nSOpenGLGetVersionSymbol uintptr
var _nSOpenGLGetVersionErr error

// TryNSOpenGLGetVersion is like [NSOpenGLGetVersion] but returns an error
// instead of panicking if NSOpenGLGetVersion is unavailable at run time.
func TryNSOpenGLGetVersion(major int32, minor int32) error {
	if _nSOpenGLGetVersionSymbol == 0 {
		return symbolCallError("NSOpenGLGetVersion", "10.0", _nSOpenGLGetVersionErr)
	}
	appleffi.Call2(_nSOpenGLGetVersionSymbol, uintptr(major), uintptr(minor))
	return nil
}

// NSOpenGLGetVersion returns the NSOpenGL version numbers.
//
// It panics if NSOpenGLGetVersion is unavailable at run time;
// use [TryNSOpenGLGetVersion] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.14. The OpenGL API is deprecated. Use [Metal](<https://developer.apple.com/documentation/Metal>) and [MetalKit](<https://developer.apple.com/documentation/MetalKit>) instead.
//
// See: https://developer.apple.com/documentation/AppKit/NSOpenGLGetVersion
func NSOpenGLGetVersion(major int32, minor int32) {
	if callErr := TryNSOpenGLGetVersion(major, minor); callErr != nil {
		panic(callErr)
	}
}

var _nSOpenGLSetOptionSymbol uintptr
var _nSOpenGLSetOptionErr error

// TryNSOpenGLSetOption is like [NSOpenGLSetOption] but returns an error
// instead of panicking if NSOpenGLSetOption is unavailable at run time.
func TryNSOpenGLSetOption(pname NSOpenGLGlobalOption, param int32) error {
	if _nSOpenGLSetOptionSymbol == 0 {
		return symbolCallError("NSOpenGLSetOption", "10.0", _nSOpenGLSetOptionErr)
	}
	appleffi.Call2(_nSOpenGLSetOptionSymbol, uintptr(pname), uintptr(param))
	return nil
}

// NSOpenGLSetOption sets global OpenGL options.
//
// It panics if NSOpenGLSetOption is unavailable at run time;
// use [TryNSOpenGLSetOption] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.14. The OpenGL API is deprecated. Use [Metal](<https://developer.apple.com/documentation/Metal>) and [MetalKit](<https://developer.apple.com/documentation/MetalKit>) instead.
//
// See: https://developer.apple.com/documentation/AppKit/NSOpenGLSetOption
func NSOpenGLSetOption(pname NSOpenGLGlobalOption, param int32) {
	if callErr := TryNSOpenGLSetOption(pname, param); callErr != nil {
		panic(callErr)
	}
}

var _nSPerformService func(itemName *foundation.NSString, pboard NSPasteboard) bool
var _nSPerformServiceErr error

// TryNSPerformService is like [NSPerformService] but returns an error
// instead of panicking if NSPerformService is unavailable at run time.
func TryNSPerformService(itemName *foundation.NSString, pboard NSPasteboard) (bool, error) {
	if _nSPerformService == nil {
		return false, symbolCallError("NSPerformService", "", _nSPerformServiceErr)
	}
	return _nSPerformService(itemName, pboard), nil
}

// NSPerformService programmatically invokes a Services menu service.
//
// It panics if NSPerformService is unavailable at run time;
// use [TryNSPerformService] to get an error instead.
//
// See: https://developer.apple.com/documentation/AppKit/NSPerformService(_:_:)
func NSPerformService(itemName *foundation.NSString, pboard NSPasteboard) bool {
	result, callErr := TryNSPerformService(itemName, pboard)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nSPlanarFromDepthSymbol uintptr
var _nSPlanarFromDepthErr error

// TryNSPlanarFromDepth is like [NSPlanarFromDepth] but returns an error
// instead of panicking if NSPlanarFromDepth is unavailable at run time.
func TryNSPlanarFromDepth(depth NSWindowDepth) (bool, error) {
	if _nSPlanarFromDepthSymbol == 0 {
		return false, symbolCallError("NSPlanarFromDepth", "", _nSPlanarFromDepthErr)
	}
	_r1 := appleffi.Call1(_nSPlanarFromDepthSymbol, uintptr(depth))
	return byte(_r1) != 0, nil
}

// NSPlanarFromDepth returns whether the specified window depth is planar.
//
// It panics if NSPlanarFromDepth is unavailable at run time;
// use [TryNSPlanarFromDepth] to get an error instead.
//
// See: https://developer.apple.com/documentation/AppKit/NSWindow/Depth/isPlanar
func NSPlanarFromDepth(depth NSWindowDepth) bool {
	result, callErr := TryNSPlanarFromDepth(depth)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nSReadPixel func(passedPoint corefoundation.CGPoint) NSColor
var _nSReadPixelErr error

// TryNSReadPixel is like [NSReadPixel] but returns an error
// instead of panicking if NSReadPixel is unavailable at run time.
func TryNSReadPixel(passedPoint corefoundation.CGPoint) (NSColor, error) {
	if _nSReadPixel == nil {
		return NSColor{}, symbolCallError("NSReadPixel", "10.0", _nSReadPixelErr)
	}
	return _nSReadPixel(passedPoint), nil
}

// NSReadPixel reads the color of the pixel at the specified location.
//
// It panics if NSReadPixel is unavailable at run time;
// use [TryNSReadPixel] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.14. Use -[NSBitmapImageRep colorAtX:y:] to interrogate pixel values. If necessary, use -[NSView cacheDisplayInRect:toBitmapImageRep:] to snapshot a view hierarchy into an NSBitmapImageRep.
//
// See: https://developer.apple.com/documentation/AppKit/NSReadPixel(_:)
func NSReadPixel(passedPoint corefoundation.CGPoint) NSColor {
	result, callErr := TryNSReadPixel(passedPoint)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nSRectClip func(rect corefoundation.CGRect)
var _nSRectClipErr error

// TryNSRectClip is like [NSRectClip] but returns an error
// instead of panicking if NSRectClip is unavailable at run time.
func TryNSRectClip(rect corefoundation.CGRect) error {
	if _nSRectClip == nil {
		return symbolCallError("NSRectClip", "", _nSRectClipErr)
	}
	_nSRectClip(rect)
	return nil
}

// NSRectClip modifies the current clipping path by intersecting it with the passed rect.
//
// It panics if NSRectClip is unavailable at run time;
// use [TryNSRectClip] to get an error instead.
//
// See: https://developer.apple.com/documentation/AppKit/NSRectClip
func NSRectClip(rect corefoundation.CGRect) {
	if callErr := TryNSRectClip(rect); callErr != nil {
		panic(callErr)
	}
}

var _nSRectClipListSymbol uintptr
var _nSRectClipListErr error

// TryNSRectClipList is like [NSRectClipList] but returns an error
// instead of panicking if NSRectClipList is unavailable at run time.
func TryNSRectClipList(rects *corefoundation.CGRect, count int) error {
	if _nSRectClipListSymbol == 0 {
		return symbolCallError("NSRectClipList", "", _nSRectClipListErr)
	}
	appleffi.Call2(_nSRectClipListSymbol, uintptr(unsafe.Pointer(rects)), uintptr(count))
	return nil
}

// NSRectClipList modifies the current clipping path by intersecting it with the passed rect.
//
// It panics if NSRectClipList is unavailable at run time;
// use [TryNSRectClipList] to get an error instead.
//
// See: https://developer.apple.com/documentation/AppKit/NSRectClipList
func NSRectClipList(rects *corefoundation.CGRect, count int) {
	if callErr := TryNSRectClipList(rects, count); callErr != nil {
		panic(callErr)
	}
}

var _nSRectFill func(rect corefoundation.CGRect)
var _nSRectFillErr error

// TryNSRectFill is like [NSRectFill] but returns an error
// instead of panicking if NSRectFill is unavailable at run time.
func TryNSRectFill(rect corefoundation.CGRect) error {
	if _nSRectFill == nil {
		return symbolCallError("NSRectFill", "", _nSRectFillErr)
	}
	_nSRectFill(rect)
	return nil
}

// NSRectFill fills the passed rectangle with the current color.
//
// It panics if NSRectFill is unavailable at run time;
// use [TryNSRectFill] to get an error instead.
//
// See: https://developer.apple.com/documentation/AppKit/NSRectFill
func NSRectFill(rect corefoundation.CGRect) {
	if callErr := TryNSRectFill(rect); callErr != nil {
		panic(callErr)
	}
}

var _nSRectFillListSymbol uintptr
var _nSRectFillListErr error

// TryNSRectFillList is like [NSRectFillList] but returns an error
// instead of panicking if NSRectFillList is unavailable at run time.
func TryNSRectFillList(rects *corefoundation.CGRect, count int) error {
	if _nSRectFillListSymbol == 0 {
		return symbolCallError("NSRectFillList", "", _nSRectFillListErr)
	}
	appleffi.Call2(_nSRectFillListSymbol, uintptr(unsafe.Pointer(rects)), uintptr(count))
	return nil
}

// NSRectFillList fills the rectangles in the passed list with the current fill color.
//
// It panics if NSRectFillList is unavailable at run time;
// use [TryNSRectFillList] to get an error instead.
//
// See: https://developer.apple.com/documentation/AppKit/NSRectFillList
func NSRectFillList(rects *corefoundation.CGRect, count int) {
	if callErr := TryNSRectFillList(rects, count); callErr != nil {
		panic(callErr)
	}
}

var _nSRectFillListUsingOperationSymbol uintptr
var _nSRectFillListUsingOperationErr error

// TryNSRectFillListUsingOperation is like [NSRectFillListUsingOperation] but returns an error
// instead of panicking if NSRectFillListUsingOperation is unavailable at run time.
func TryNSRectFillListUsingOperation(rects *corefoundation.CGRect, count int, op NSCompositingOperation) error {
	if _nSRectFillListUsingOperationSymbol == 0 {
		return symbolCallError("NSRectFillListUsingOperation", "", _nSRectFillListUsingOperationErr)
	}
	appleffi.Call3(_nSRectFillListUsingOperationSymbol, uintptr(unsafe.Pointer(rects)), uintptr(count), uintptr(op))
	return nil
}

// NSRectFillListUsingOperation fills the rectangles in a list using the current fill color and specified compositing operation.
//
// It panics if NSRectFillListUsingOperation is unavailable at run time;
// use [TryNSRectFillListUsingOperation] to get an error instead.
//
// See: https://developer.apple.com/documentation/AppKit/NSRectFillListUsingOperation
func NSRectFillListUsingOperation(rects *corefoundation.CGRect, count int, op NSCompositingOperation) {
	if callErr := TryNSRectFillListUsingOperation(rects, count, op); callErr != nil {
		panic(callErr)
	}
}

var _nSRectFillListWithColors func(rects *corefoundation.CGRect, colors NSColor, num int)
var _nSRectFillListWithColorsErr error

// TryNSRectFillListWithColors is like [NSRectFillListWithColors] but returns an error
// instead of panicking if NSRectFillListWithColors is unavailable at run time.
func TryNSRectFillListWithColors(rects *corefoundation.CGRect, colors NSColor, num int) error {
	if _nSRectFillListWithColors == nil {
		return symbolCallError("NSRectFillListWithColors", "", _nSRectFillListWithColorsErr)
	}
	_nSRectFillListWithColors(rects, colors, num)
	return nil
}

// NSRectFillListWithColors fills the rectangles in the passed list with the passed list of colors.
//
// It panics if NSRectFillListWithColors is unavailable at run time;
// use [TryNSRectFillListWithColors] to get an error instead.
//
// See: https://developer.apple.com/documentation/AppKit/NSRectFillListWithColors
func NSRectFillListWithColors(rects *corefoundation.CGRect, colors NSColor, num int) {
	if callErr := TryNSRectFillListWithColors(rects, colors, num); callErr != nil {
		panic(callErr)
	}
}

var _nSRectFillListWithColorsUsingOperation func(rects *corefoundation.CGRect, colors NSColor, num int, op NSCompositingOperation)
var _nSRectFillListWithColorsUsingOperationErr error

// TryNSRectFillListWithColorsUsingOperation is like [NSRectFillListWithColorsUsingOperation] but returns an error
// instead of panicking if NSRectFillListWithColorsUsingOperation is unavailable at run time.
func TryNSRectFillListWithColorsUsingOperation(rects *corefoundation.CGRect, colors NSColor, num int, op NSCompositingOperation) error {
	if _nSRectFillListWithColorsUsingOperation == nil {
		return symbolCallError("NSRectFillListWithColorsUsingOperation", "", _nSRectFillListWithColorsUsingOperationErr)
	}
	_nSRectFillListWithColorsUsingOperation(rects, colors, num, op)
	return nil
}

// NSRectFillListWithColorsUsingOperation fills the rectangles in a list using the specified colors and compositing operation.
//
// It panics if NSRectFillListWithColorsUsingOperation is unavailable at run time;
// use [TryNSRectFillListWithColorsUsingOperation] to get an error instead.
//
// See: https://developer.apple.com/documentation/AppKit/NSRectFillListWithColorsUsingOperation
func NSRectFillListWithColorsUsingOperation(rects *corefoundation.CGRect, colors NSColor, num int, op NSCompositingOperation) {
	if callErr := TryNSRectFillListWithColorsUsingOperation(rects, colors, num, op); callErr != nil {
		panic(callErr)
	}
}

var _nSRectFillListWithGraysSymbol uintptr
var _nSRectFillListWithGraysErr error

// TryNSRectFillListWithGrays is like [NSRectFillListWithGrays] but returns an error
// instead of panicking if NSRectFillListWithGrays is unavailable at run time.
func TryNSRectFillListWithGrays(rects *corefoundation.CGRect, grays *float64, num int) error {
	if _nSRectFillListWithGraysSymbol == 0 {
		return symbolCallError("NSRectFillListWithGrays", "", _nSRectFillListWithGraysErr)
	}
	appleffi.Call3(_nSRectFillListWithGraysSymbol, uintptr(unsafe.Pointer(rects)), uintptr(unsafe.Pointer(grays)), uintptr(num))
	return nil
}

// NSRectFillListWithGrays fills the rectangles in the passed list with the passed list of grays.
//
// It panics if NSRectFillListWithGrays is unavailable at run time;
// use [TryNSRectFillListWithGrays] to get an error instead.
//
// See: https://developer.apple.com/documentation/AppKit/NSRectFillListWithGrays
func NSRectFillListWithGrays(rects *corefoundation.CGRect, grays *float64, num int) {
	if callErr := TryNSRectFillListWithGrays(rects, grays, num); callErr != nil {
		panic(callErr)
	}
}

var _nSRectFillUsingOperation func(rect corefoundation.CGRect, op NSCompositingOperation)
var _nSRectFillUsingOperationErr error

// TryNSRectFillUsingOperation is like [NSRectFillUsingOperation] but returns an error
// instead of panicking if NSRectFillUsingOperation is unavailable at run time.
func TryNSRectFillUsingOperation(rect corefoundation.CGRect, op NSCompositingOperation) error {
	if _nSRectFillUsingOperation == nil {
		return symbolCallError("NSRectFillUsingOperation", "", _nSRectFillUsingOperationErr)
	}
	_nSRectFillUsingOperation(rect, op)
	return nil
}

// NSRectFillUsingOperation fills a rectangle using the current fill color and the specified compositing operation.
//
// It panics if NSRectFillUsingOperation is unavailable at run time;
// use [TryNSRectFillUsingOperation] to get an error instead.
//
// See: https://developer.apple.com/documentation/AppKit/NSRectFillUsingOperation
func NSRectFillUsingOperation(rect corefoundation.CGRect, op NSCompositingOperation) {
	if callErr := TryNSRectFillUsingOperation(rect, op); callErr != nil {
		panic(callErr)
	}
}

var _nSRegisterServicesProvider func(provider objectivec.Object, name NSServiceProviderName)
var _nSRegisterServicesProviderErr error

// TryNSRegisterServicesProvider is like [NSRegisterServicesProvider] but returns an error
// instead of panicking if NSRegisterServicesProvider is unavailable at run time.
func TryNSRegisterServicesProvider(provider objectivec.Object, name NSServiceProviderName) error {
	if _nSRegisterServicesProvider == nil {
		return symbolCallError("NSRegisterServicesProvider", "", _nSRegisterServicesProviderErr)
	}
	_nSRegisterServicesProvider(provider, name)
	return nil
}

// NSRegisterServicesProvider registers a service provider.
//
// It panics if NSRegisterServicesProvider is unavailable at run time;
// use [TryNSRegisterServicesProvider] to get an error instead.
//
// See: https://developer.apple.com/documentation/AppKit/NSRegisterServicesProvider(_:_:)
func NSRegisterServicesProvider(provider objectivec.Object, name NSServiceProviderName) {
	if callErr := TryNSRegisterServicesProvider(provider, name); callErr != nil {
		panic(callErr)
	}
}

var _nSReleaseAlertPanel func(panel objectivec.Object)
var _nSReleaseAlertPanelErr error

// TryNSReleaseAlertPanel is like [NSReleaseAlertPanel] but returns an error
// instead of panicking if NSReleaseAlertPanel is unavailable at run time.
func TryNSReleaseAlertPanel(panel objectivec.Object) error {
	if _nSReleaseAlertPanel == nil {
		return symbolCallError("NSReleaseAlertPanel", "10.0", _nSReleaseAlertPanelErr)
	}
	_nSReleaseAlertPanel(panel)
	return nil
}

// NSReleaseAlertPanel disposes of an alert panel.
//
// It panics if NSReleaseAlertPanel is unavailable at run time;
// use [TryNSReleaseAlertPanel] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.10. Use [NSAlert](<https://developer.apple.com/documentation/AppKit/NSAlert>) instead.
//
// See: https://developer.apple.com/documentation/AppKit/NSReleaseAlertPanel(_:)
func NSReleaseAlertPanel(panel objectivec.Object) {
	if callErr := TryNSReleaseAlertPanel(panel); callErr != nil {
		panic(callErr)
	}
}

var _nSRunAlertPanelSymbol uintptr
var _nSRunAlertPanelErr error

// TryNSRunAlertPanel is like [NSRunAlertPanel] but returns an error
// instead of panicking if NSRunAlertPanel is unavailable at run time.
func TryNSRunAlertPanel(title *foundation.NSString, msgFormat *foundation.NSString, defaultButton *foundation.NSString, alternateButton *foundation.NSString, otherButton *foundation.NSString) (int, error) {
	if _nSRunAlertPanelSymbol == 0 {
		return 0, symbolCallError("NSRunAlertPanel", "10.0", _nSRunAlertPanelErr)
	}
	_r1 := appleffi.Call5(_nSRunAlertPanelSymbol, uintptr(unsafe.Pointer(title)), uintptr(unsafe.Pointer(msgFormat)), uintptr(unsafe.Pointer(defaultButton)), uintptr(unsafe.Pointer(alternateButton)), uintptr(unsafe.Pointer(otherButton)))
	return int(_r1), nil
}

// NSRunAlertPanel creates an alert panel.
//
// It panics if NSRunAlertPanel is unavailable at run time;
// use [TryNSRunAlertPanel] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.10. Use [NSAlert](<https://developer.apple.com/documentation/AppKit/NSAlert>) instead.
//
// See: https://developer.apple.com/documentation/AppKit/NSRunAlertPanel
func NSRunAlertPanel(title *foundation.NSString, msgFormat *foundation.NSString, defaultButton *foundation.NSString, alternateButton *foundation.NSString, otherButton *foundation.NSString) int {
	result, callErr := TryNSRunAlertPanel(title, msgFormat, defaultButton, alternateButton, otherButton)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nSRunAlertPanelRelativeToWindow func(title *foundation.NSString, msgFormat *foundation.NSString, defaultButton *foundation.NSString, alternateButton *foundation.NSString, otherButton *foundation.NSString, docWindow NSWindow) int
var _nSRunAlertPanelRelativeToWindowErr error

// TryNSRunAlertPanelRelativeToWindow is like [NSRunAlertPanelRelativeToWindow] but returns an error
// instead of panicking if NSRunAlertPanelRelativeToWindow is unavailable at run time.
func TryNSRunAlertPanelRelativeToWindow(title *foundation.NSString, msgFormat *foundation.NSString, defaultButton *foundation.NSString, alternateButton *foundation.NSString, otherButton *foundation.NSString, docWindow NSWindow) (int, error) {
	if _nSRunAlertPanelRelativeToWindow == nil {
		return 0, symbolCallError("NSRunAlertPanelRelativeToWindow", "10.0", _nSRunAlertPanelRelativeToWindowErr)
	}
	return _nSRunAlertPanelRelativeToWindow(title, msgFormat, defaultButton, alternateButton, otherButton, docWindow), nil
}

// NSRunAlertPanelRelativeToWindow.
//
// It panics if NSRunAlertPanelRelativeToWindow is unavailable at run time;
// use [TryNSRunAlertPanelRelativeToWindow] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.0.
//
// See: https://developer.apple.com/documentation/AppKit/NSRunAlertPanelRelativeToWindow
func NSRunAlertPanelRelativeToWindow(title *foundation.NSString, msgFormat *foundation.NSString, defaultButton *foundation.NSString, alternateButton *foundation.NSString, otherButton *foundation.NSString, docWindow NSWindow) int {
	result, callErr := TryNSRunAlertPanelRelativeToWindow(title, msgFormat, defaultButton, alternateButton, otherButton, docWindow)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nSRunCriticalAlertPanelSymbol uintptr
var _nSRunCriticalAlertPanelErr error

// TryNSRunCriticalAlertPanel is like [NSRunCriticalAlertPanel] but returns an error
// instead of panicking if NSRunCriticalAlertPanel is unavailable at run time.
func TryNSRunCriticalAlertPanel(title *foundation.NSString, msgFormat *foundation.NSString, defaultButton *foundation.NSString, alternateButton *foundation.NSString, otherButton *foundation.NSString) (int, error) {
	if _nSRunCriticalAlertPanelSymbol == 0 {
		return 0, symbolCallError("NSRunCriticalAlertPanel", "10.0", _nSRunCriticalAlertPanelErr)
	}
	_r1 := appleffi.Call5(_nSRunCriticalAlertPanelSymbol, uintptr(unsafe.Pointer(title)), uintptr(unsafe.Pointer(msgFormat)), uintptr(unsafe.Pointer(defaultButton)), uintptr(unsafe.Pointer(alternateButton)), uintptr(unsafe.Pointer(otherButton)))
	return int(_r1), nil
}

// NSRunCriticalAlertPanel creates and runs a critical alert panel.
//
// It panics if NSRunCriticalAlertPanel is unavailable at run time;
// use [TryNSRunCriticalAlertPanel] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.10. Use [NSAlert](<https://developer.apple.com/documentation/AppKit/NSAlert>) instead.
//
// See: https://developer.apple.com/documentation/AppKit/NSRunCriticalAlertPanel
func NSRunCriticalAlertPanel(title *foundation.NSString, msgFormat *foundation.NSString, defaultButton *foundation.NSString, alternateButton *foundation.NSString, otherButton *foundation.NSString) int {
	result, callErr := TryNSRunCriticalAlertPanel(title, msgFormat, defaultButton, alternateButton, otherButton)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nSRunCriticalAlertPanelRelativeToWindow func(title *foundation.NSString, msgFormat *foundation.NSString, defaultButton *foundation.NSString, alternateButton *foundation.NSString, otherButton *foundation.NSString, docWindow NSWindow) int
var _nSRunCriticalAlertPanelRelativeToWindowErr error

// TryNSRunCriticalAlertPanelRelativeToWindow is like [NSRunCriticalAlertPanelRelativeToWindow] but returns an error
// instead of panicking if NSRunCriticalAlertPanelRelativeToWindow is unavailable at run time.
func TryNSRunCriticalAlertPanelRelativeToWindow(title *foundation.NSString, msgFormat *foundation.NSString, defaultButton *foundation.NSString, alternateButton *foundation.NSString, otherButton *foundation.NSString, docWindow NSWindow) (int, error) {
	if _nSRunCriticalAlertPanelRelativeToWindow == nil {
		return 0, symbolCallError("NSRunCriticalAlertPanelRelativeToWindow", "10.0", _nSRunCriticalAlertPanelRelativeToWindowErr)
	}
	return _nSRunCriticalAlertPanelRelativeToWindow(title, msgFormat, defaultButton, alternateButton, otherButton, docWindow), nil
}

// NSRunCriticalAlertPanelRelativeToWindow.
//
// It panics if NSRunCriticalAlertPanelRelativeToWindow is unavailable at run time;
// use [TryNSRunCriticalAlertPanelRelativeToWindow] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.0.
//
// See: https://developer.apple.com/documentation/AppKit/NSRunCriticalAlertPanelRelativeToWindow
func NSRunCriticalAlertPanelRelativeToWindow(title *foundation.NSString, msgFormat *foundation.NSString, defaultButton *foundation.NSString, alternateButton *foundation.NSString, otherButton *foundation.NSString, docWindow NSWindow) int {
	result, callErr := TryNSRunCriticalAlertPanelRelativeToWindow(title, msgFormat, defaultButton, alternateButton, otherButton, docWindow)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nSRunInformationalAlertPanelSymbol uintptr
var _nSRunInformationalAlertPanelErr error

// TryNSRunInformationalAlertPanel is like [NSRunInformationalAlertPanel] but returns an error
// instead of panicking if NSRunInformationalAlertPanel is unavailable at run time.
func TryNSRunInformationalAlertPanel(title *foundation.NSString, msgFormat *foundation.NSString, defaultButton *foundation.NSString, alternateButton *foundation.NSString, otherButton *foundation.NSString) (int, error) {
	if _nSRunInformationalAlertPanelSymbol == 0 {
		return 0, symbolCallError("NSRunInformationalAlertPanel", "10.0", _nSRunInformationalAlertPanelErr)
	}
	_r1 := appleffi.Call5(_nSRunInformationalAlertPanelSymbol, uintptr(unsafe.Pointer(title)), uintptr(unsafe.Pointer(msgFormat)), uintptr(unsafe.Pointer(defaultButton)), uintptr(unsafe.Pointer(alternateButton)), uintptr(unsafe.Pointer(otherButton)))
	return int(_r1), nil
}

// NSRunInformationalAlertPanel creates and runs an informational alert panel.
//
// It panics if NSRunInformationalAlertPanel is unavailable at run time;
// use [TryNSRunInformationalAlertPanel] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.10. Use [NSAlert](<https://developer.apple.com/documentation/AppKit/NSAlert>) instead.
//
// See: https://developer.apple.com/documentation/AppKit/NSRunInformationalAlertPanel
func NSRunInformationalAlertPanel(title *foundation.NSString, msgFormat *foundation.NSString, defaultButton *foundation.NSString, alternateButton *foundation.NSString, otherButton *foundation.NSString) int {
	result, callErr := TryNSRunInformationalAlertPanel(title, msgFormat, defaultButton, alternateButton, otherButton)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nSRunInformationalAlertPanelRelativeToWindow func(title *foundation.NSString, msgFormat *foundation.NSString, defaultButton *foundation.NSString, alternateButton *foundation.NSString, otherButton *foundation.NSString, docWindow NSWindow) int
var _nSRunInformationalAlertPanelRelativeToWindowErr error

// TryNSRunInformationalAlertPanelRelativeToWindow is like [NSRunInformationalAlertPanelRelativeToWindow] but returns an error
// instead of panicking if NSRunInformationalAlertPanelRelativeToWindow is unavailable at run time.
func TryNSRunInformationalAlertPanelRelativeToWindow(title *foundation.NSString, msgFormat *foundation.NSString, defaultButton *foundation.NSString, alternateButton *foundation.NSString, otherButton *foundation.NSString, docWindow NSWindow) (int, error) {
	if _nSRunInformationalAlertPanelRelativeToWindow == nil {
		return 0, symbolCallError("NSRunInformationalAlertPanelRelativeToWindow", "10.0", _nSRunInformationalAlertPanelRelativeToWindowErr)
	}
	return _nSRunInformationalAlertPanelRelativeToWindow(title, msgFormat, defaultButton, alternateButton, otherButton, docWindow), nil
}

// NSRunInformationalAlertPanelRelativeToWindow.
//
// It panics if NSRunInformationalAlertPanelRelativeToWindow is unavailable at run time;
// use [TryNSRunInformationalAlertPanelRelativeToWindow] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.0.
//
// See: https://developer.apple.com/documentation/AppKit/NSRunInformationalAlertPanelRelativeToWindow
func NSRunInformationalAlertPanelRelativeToWindow(title *foundation.NSString, msgFormat *foundation.NSString, defaultButton *foundation.NSString, alternateButton *foundation.NSString, otherButton *foundation.NSString, docWindow NSWindow) int {
	result, callErr := TryNSRunInformationalAlertPanelRelativeToWindow(title, msgFormat, defaultButton, alternateButton, otherButton, docWindow)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nSSetFocusRingStyleSymbol uintptr
var _nSSetFocusRingStyleErr error

// TryNSSetFocusRingStyle is like [NSSetFocusRingStyle] but returns an error
// instead of panicking if NSSetFocusRingStyle is unavailable at run time.
func TryNSSetFocusRingStyle(placement NSFocusRingPlacement) error {
	if _nSSetFocusRingStyleSymbol == 0 {
		return symbolCallError("NSSetFocusRingStyle", "", _nSSetFocusRingStyleErr)
	}
	appleffi.Call1(_nSSetFocusRingStyleSymbol, uintptr(placement))
	return nil
}

// NSSetFocusRingStyle specifies how the system draws the focus ring.
//
// It panics if NSSetFocusRingStyle is unavailable at run time;
// use [TryNSSetFocusRingStyle] to get an error instead.
//
// See: https://developer.apple.com/documentation/AppKit/NSFocusRingPlacement/set()
func NSSetFocusRingStyle(placement NSFocusRingPlacement) {
	if callErr := TryNSSetFocusRingStyle(placement); callErr != nil {
		panic(callErr)
	}
}

var _nSSetShowsServicesMenuItemSymbol uintptr
var _nSSetShowsServicesMenuItemErr error

// TryNSSetShowsServicesMenuItem is like [NSSetShowsServicesMenuItem] but returns an error
// instead of panicking if NSSetShowsServicesMenuItem is unavailable at run time.
func TryNSSetShowsServicesMenuItem(itemName *foundation.NSString, enabled bool) (int, error) {
	if _nSSetShowsServicesMenuItemSymbol == 0 {
		return 0, symbolCallError("NSSetShowsServicesMenuItem", "", _nSSetShowsServicesMenuItemErr)
	}
	_r1 := appleffi.Call2(_nSSetShowsServicesMenuItemSymbol, uintptr(unsafe.Pointer(itemName)), ffiBoolToUintptr(enabled))
	return int(_r1), nil
}

// NSSetShowsServicesMenuItem specifies whether an item should be included in Services menus.
//
// It panics if NSSetShowsServicesMenuItem is unavailable at run time;
// use [TryNSSetShowsServicesMenuItem] to get an error instead.
//
// See: https://developer.apple.com/documentation/AppKit/NSSetShowsServicesMenuItem(_:_:)
func NSSetShowsServicesMenuItem(itemName *foundation.NSString, enabled bool) int {
	result, callErr := TryNSSetShowsServicesMenuItem(itemName, enabled)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nSShowAnimationEffect func(animationEffect NSAnimationEffect, centerLocation corefoundation.CGPoint, size corefoundation.CGSize, animationDelegate objectivec.Object, didEndSelector objc.SEL, contextInfo uintptr)
var _nSShowAnimationEffectErr error

// TryNSShowAnimationEffect is like [NSShowAnimationEffect] but returns an error
// instead of panicking if NSShowAnimationEffect is unavailable at run time.
func TryNSShowAnimationEffect(animationEffect NSAnimationEffect, centerLocation corefoundation.CGPoint, size corefoundation.CGSize, animationDelegate objectivec.Object, didEndSelector objc.SEL, contextInfo uintptr) error {
	if _nSShowAnimationEffect == nil {
		return symbolCallError("NSShowAnimationEffect", "10.3", _nSShowAnimationEffectErr)
	}
	_nSShowAnimationEffect(animationEffect, centerLocation, size, animationDelegate, didEndSelector, contextInfo)
	return nil
}

// NSShowAnimationEffect runs a system animation effect.
//
// It panics if NSShowAnimationEffect is unavailable at run time;
// use [TryNSShowAnimationEffect] to get an error instead.
//
// Introduced in macOS 10.3.
//
// Deprecated: Deprecated since macOS 14.0. Use [disappearingItem](<https://developer.apple.com/documentation/AppKit/NSCursor/disappearingItem>) instead.
//
// See: https://developer.apple.com/documentation/AppKit/NSShowAnimationEffect
func NSShowAnimationEffect(animationEffect NSAnimationEffect, centerLocation corefoundation.CGPoint, size corefoundation.CGSize, animationDelegate objectivec.Object, didEndSelector objc.SEL, contextInfo uintptr) {
	if callErr := TryNSShowAnimationEffect(animationEffect, centerLocation, size, animationDelegate, didEndSelector, contextInfo); callErr != nil {
		panic(callErr)
	}
}

var _nSShowsServicesMenuItemSymbol uintptr
var _nSShowsServicesMenuItemErr error

// TryNSShowsServicesMenuItem is like [NSShowsServicesMenuItem] but returns an error
// instead of panicking if NSShowsServicesMenuItem is unavailable at run time.
func TryNSShowsServicesMenuItem(itemName *foundation.NSString) (bool, error) {
	if _nSShowsServicesMenuItemSymbol == 0 {
		return false, symbolCallError("NSShowsServicesMenuItem", "", _nSShowsServicesMenuItemErr)
	}
	_r1 := appleffi.Call1(_nSShowsServicesMenuItemSymbol, uintptr(unsafe.Pointer(itemName)))
	return byte(_r1) != 0, nil
}

// NSShowsServicesMenuItem specifies whether a Services menu item is currently enabled.
//
// It panics if NSShowsServicesMenuItem is unavailable at run time;
// use [TryNSShowsServicesMenuItem] to get an error instead.
//
// See: https://developer.apple.com/documentation/AppKit/NSShowsServicesMenuItem(_:)
func NSShowsServicesMenuItem(itemName *foundation.NSString) bool {
	result, callErr := TryNSShowsServicesMenuItem(itemName)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nSUnregisterServicesProvider func(name NSServiceProviderName)
var _nSUnregisterServicesProviderErr error

// TryNSUnregisterServicesProvider is like [NSUnregisterServicesProvider] but returns an error
// instead of panicking if NSUnregisterServicesProvider is unavailable at run time.
func TryNSUnregisterServicesProvider(name NSServiceProviderName) error {
	if _nSUnregisterServicesProvider == nil {
		return symbolCallError("NSUnregisterServicesProvider", "", _nSUnregisterServicesProviderErr)
	}
	_nSUnregisterServicesProvider(name)
	return nil
}

// NSUnregisterServicesProvider unregisters a service provider.
//
// It panics if NSUnregisterServicesProvider is unavailable at run time;
// use [TryNSUnregisterServicesProvider] to get an error instead.
//
// See: https://developer.apple.com/documentation/AppKit/NSUnregisterServicesProvider(_:)
func NSUnregisterServicesProvider(name NSServiceProviderName) {
	if callErr := TryNSUnregisterServicesProvider(name); callErr != nil {
		panic(callErr)
	}
}

var _nSUpdateDynamicServicesSymbol uintptr
var _nSUpdateDynamicServicesErr error

// TryNSUpdateDynamicServices is like [NSUpdateDynamicServices] but returns an error
// instead of panicking if NSUpdateDynamicServices is unavailable at run time.
func TryNSUpdateDynamicServices() error {
	if _nSUpdateDynamicServicesSymbol == 0 {
		return symbolCallError("NSUpdateDynamicServices", "", _nSUpdateDynamicServicesErr)
	}
	appleffi.Call0(_nSUpdateDynamicServicesSymbol)
	return nil
}

// NSUpdateDynamicServices causes the services information for the system to be updated.
//
// It panics if NSUpdateDynamicServices is unavailable at run time;
// use [TryNSUpdateDynamicServices] to get an error instead.
//
// See: https://developer.apple.com/documentation/AppKit/NSUpdateDynamicServices()
func NSUpdateDynamicServices() {
	if callErr := TryNSUpdateDynamicServices(); callErr != nil {
		panic(callErr)
	}
}

var _nSWindowListSymbol uintptr
var _nSWindowListErr error

// TryNSWindowList is like [NSWindowList] but returns an error
// instead of panicking if NSWindowList is unavailable at run time.
func TryNSWindowList(size int, list *int) error {
	if _nSWindowListSymbol == 0 {
		return symbolCallError("NSWindowList", "10.0", _nSWindowListErr)
	}
	appleffi.Call2(_nSWindowListSymbol, uintptr(size), uintptr(unsafe.Pointer(list)))
	return nil
}

// NSWindowList gets information about onscreen windows.
//
// It panics if NSWindowList is unavailable at run time;
// use [TryNSWindowList] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/AppKit/NSWindowList
func NSWindowList(size int, list *int) {
	if callErr := TryNSWindowList(size, list); callErr != nil {
		panic(callErr)
	}
}

var _nSWindowListForContextSymbol uintptr
var _nSWindowListForContextErr error

// TryNSWindowListForContext is like [NSWindowListForContext] but returns an error
// instead of panicking if NSWindowListForContext is unavailable at run time.
func TryNSWindowListForContext(context int, size int, list *int) error {
	if _nSWindowListForContextSymbol == 0 {
		return symbolCallError("NSWindowListForContext", "10.0", _nSWindowListForContextErr)
	}
	appleffi.Call3(_nSWindowListForContextSymbol, uintptr(context), uintptr(size), uintptr(unsafe.Pointer(list)))
	return nil
}

// NSWindowListForContext gets information about an application’s onscreen windows.
//
// It panics if NSWindowListForContext is unavailable at run time;
// use [TryNSWindowListForContext] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/AppKit/NSWindowListForContext
func NSWindowListForContext(context int, size int, list *int) {
	if callErr := TryNSWindowListForContext(context, size, list); callErr != nil {
		panic(callErr)
	}
}

func init() {
	if frameworkHandle == 0 {
		return
	}
	registerFunc(&_nSAccessibilityActionDescription, &_nSAccessibilityActionDescriptionErr, frameworkHandle, "NSAccessibilityActionDescription", "")
	registerFunc(&_nSAccessibilityFrameInView, &_nSAccessibilityFrameInViewErr, frameworkHandle, "NSAccessibilityFrameInView", "10.10")
	registerFunc(&_nSAccessibilityPointInView, &_nSAccessibilityPointInViewErr, frameworkHandle, "NSAccessibilityPointInView", "10.10")
	registerFunc(&_nSAccessibilityPostNotification, &_nSAccessibilityPostNotificationErr, frameworkHandle, "NSAccessibilityPostNotification", "")
	registerFunc(&_nSAccessibilityPostNotificationWithUserInfo, &_nSAccessibilityPostNotificationWithUserInfoErr, frameworkHandle, "NSAccessibilityPostNotificationWithUserInfo", "10.7")
	registerFunc(&_nSAccessibilityRaiseBadArgumentException, &_nSAccessibilityRaiseBadArgumentExceptionErr, frameworkHandle, "NSAccessibilityRaiseBadArgumentException", "10.1")
	registerFunc(&_nSAccessibilityRoleDescription, &_nSAccessibilityRoleDescriptionErr, frameworkHandle, "NSAccessibilityRoleDescription", "")
	registerFunc(&_nSAccessibilityRoleDescriptionForUIElement, &_nSAccessibilityRoleDescriptionForUIElementErr, frameworkHandle, "NSAccessibilityRoleDescriptionForUIElement", "")
	registerSymbol(&_nSAccessibilitySetMayContainProtectedContentSymbol, &_nSAccessibilitySetMayContainProtectedContentErr, frameworkHandle, "NSAccessibilitySetMayContainProtectedContent", "")
	registerFunc(&_nSAccessibilityUnignoredAncestor, &_nSAccessibilityUnignoredAncestorErr, frameworkHandle, "NSAccessibilityUnignoredAncestor", "")
	registerSymbol(&_nSAccessibilityUnignoredChildrenSymbol, &_nSAccessibilityUnignoredChildrenErr, frameworkHandle, "NSAccessibilityUnignoredChildren", "")
	registerFunc(&_nSAccessibilityUnignoredChildrenForOnlyChild, &_nSAccessibilityUnignoredChildrenForOnlyChildErr, frameworkHandle, "NSAccessibilityUnignoredChildrenForOnlyChild", "")
	registerFunc(&_nSAccessibilityUnignoredDescendant, &_nSAccessibilityUnignoredDescendantErr, frameworkHandle, "NSAccessibilityUnignoredDescendant", "")
	registerSymbol(&_nSApplicationLoadSymbol, &_nSApplicationLoadErr, frameworkHandle, "NSApplicationLoad", "")
	registerSymbol(&_nSApplicationMainSymbol, &_nSApplicationMainErr, frameworkHandle, "NSApplicationMain", "")
	registerSymbol(&_nSAvailableWindowDepthsSymbol, &_nSAvailableWindowDepthsErr, frameworkHandle, "NSAvailableWindowDepths", "")
	registerSymbol(&_nSBeepSymbol, &_nSBeepErr, frameworkHandle, "NSBeep", "")
	registerFunc(&_nSBeginAlertSheet, &_nSBeginAlertSheetErr, frameworkHandle, "NSBeginAlertSheet", "10.0")
	registerFunc(&_nSBeginCriticalAlertSheet, &_nSBeginCriticalAlertSheetErr, frameworkHandle, "NSBeginCriticalAlertSheet", "10.0")
	registerFunc(&_nSBeginInformationalAlertSheet, &_nSBeginInformationalAlertSheetErr, frameworkHandle, "NSBeginInformationalAlertSheet", "10.0")
	registerFunc(&_nSBestDepth, &_nSBestDepthErr, frameworkHandle, "NSBestDepth", "")
	registerSymbol(&_nSBitsPerPixelFromDepthSymbol, &_nSBitsPerPixelFromDepthErr, frameworkHandle, "NSBitsPerPixelFromDepth", "")
	registerSymbol(&_nSBitsPerSampleFromDepthSymbol, &_nSBitsPerSampleFromDepthErr, frameworkHandle, "NSBitsPerSampleFromDepth", "")
	registerFunc(&_nSColorSpaceFromDepth, &_nSColorSpaceFromDepthErr, frameworkHandle, "NSColorSpaceFromDepth", "")
	registerFunc(&_nSConvertGlyphsToPackedGlyphs, &_nSConvertGlyphsToPackedGlyphsErr, frameworkHandle, "NSConvertGlyphsToPackedGlyphs", "10.0")
	registerFunc(&_nSCopyBits, &_nSCopyBitsErr, frameworkHandle, "NSCopyBits", "10.0")
	registerSymbol(&_nSCountWindowsSymbol, &_nSCountWindowsErr, frameworkHandle, "NSCountWindows", "10.0")
	registerSymbol(&_nSCountWindowsForContextSymbol, &_nSCountWindowsForContextErr, frameworkHandle, "NSCountWindowsForContext", "10.0")
	registerFunc(&_nSCreateFileContentsPboardType, &_nSCreateFileContentsPboardTypeErr, frameworkHandle, "NSCreateFileContentsPboardType", "")
	registerFunc(&_nSCreateFilenamePboardType, &_nSCreateFilenamePboardTypeErr, frameworkHandle, "NSCreateFilenamePboardType", "")
	registerSymbol(&_nSDisableScreenUpdatesSymbol, &_nSDisableScreenUpdatesErr, frameworkHandle, "NSDisableScreenUpdates", "10.0")
	registerFunc(&_nSDottedFrameRect, &_nSDottedFrameRectErr, frameworkHandle, "NSDottedFrameRect", "")
	registerFunc(&_nSDrawBitmap, &_nSDrawBitmapErr, frameworkHandle, "NSDrawBitmap", "")
	registerFunc(&_nSDrawButton, &_nSDrawButtonErr, frameworkHandle, "NSDrawButton", "")
	registerFunc(&_nSDrawColorTiledRects, &_nSDrawColorTiledRectsErr, frameworkHandle, "NSDrawColorTiledRects", "")
	registerFunc(&_nSDrawDarkBezel, &_nSDrawDarkBezelErr, frameworkHandle, "NSDrawDarkBezel", "")
	registerFunc(&_nSDrawGrayBezel, &_nSDrawGrayBezelErr, frameworkHandle, "NSDrawGrayBezel", "")
	registerFunc(&_nSDrawGroove, &_nSDrawGrooveErr, frameworkHandle, "NSDrawGroove", "")
	registerFunc(&_nSDrawLightBezel, &_nSDrawLightBezelErr, frameworkHandle, "NSDrawLightBezel", "")
	registerFunc(&_nSDrawNinePartImage, &_nSDrawNinePartImageErr, frameworkHandle, "NSDrawNinePartImage", "10.5")
	registerFunc(&_nSDrawThreePartImage, &_nSDrawThreePartImageErr, frameworkHandle, "NSDrawThreePartImage", "10.5")
	registerFunc(&_nSDrawTiledRects, &_nSDrawTiledRectsErr, frameworkHandle, "NSDrawTiledRects", "")
	registerFunc(&_nSDrawWhiteBezel, &_nSDrawWhiteBezelErr, frameworkHandle, "NSDrawWhiteBezel", "")
	registerFunc(&_nSDrawWindowBackground, &_nSDrawWindowBackgroundErr, frameworkHandle, "NSDrawWindowBackground", "")
	registerSymbol(&_nSEnableScreenUpdatesSymbol, &_nSEnableScreenUpdatesErr, frameworkHandle, "NSEnableScreenUpdates", "10.0")
	registerFunc(&_nSEraseRect, &_nSEraseRectErr, frameworkHandle, "NSEraseRect", "")
	registerFunc(&_nSFrameRect, &_nSFrameRectErr, frameworkHandle, "NSFrameRect", "")
	registerFunc(&_nSFrameRectWithWidth, &_nSFrameRectWithWidthErr, frameworkHandle, "NSFrameRectWithWidth", "")
	registerFunc(&_nSFrameRectWithWidthUsingOperation, &_nSFrameRectWithWidthUsingOperationErr, frameworkHandle, "NSFrameRectWithWidthUsingOperation", "")
	registerFunc(&_nSGetAlertPanel, &_nSGetAlertPanelErr, frameworkHandle, "NSGetAlertPanel", "10.0")
	registerFunc(&_nSGetCriticalAlertPanel, &_nSGetCriticalAlertPanelErr, frameworkHandle, "NSGetCriticalAlertPanel", "10.0")
	registerFunc(&_nSGetFileType, &_nSGetFileTypeErr, frameworkHandle, "NSGetFileType", "")
	registerFunc(&_nSGetFileTypes, &_nSGetFileTypesErr, frameworkHandle, "NSGetFileTypes", "")
	registerFunc(&_nSGetInformationalAlertPanel, &_nSGetInformationalAlertPanelErr, frameworkHandle, "NSGetInformationalAlertPanel", "10.0")
	registerFunc(&_nSGetWindowServerMemory, &_nSGetWindowServerMemoryErr, frameworkHandle, "NSGetWindowServerMemory", "10.0")
	registerFunc(&_nSHighlightRect, &_nSHighlightRectErr, frameworkHandle, "NSHighlightRect", "10.0")
	registerFunc(&_nSInterfaceStyleForKey, &_nSInterfaceStyleForKeyErr, frameworkHandle, "NSInterfaceStyleForKey", "10.0")
	registerFunc(&_nSIsControllerMarker, &_nSIsControllerMarkerErr, frameworkHandle, "NSIsControllerMarker", "")
	registerFunc(&_nSNumberOfColorComponents, &_nSNumberOfColorComponentsErr, frameworkHandle, "NSNumberOfColorComponents", "")
	registerSymbol(&_nSOpenGLGetOptionSymbol, &_nSOpenGLGetOptionErr, frameworkHandle, "NSOpenGLGetOption", "10.0")
	registerSymbol(&_nSOpenGLGetVersionSymbol, &_nSOpenGLGetVersionErr, frameworkHandle, "NSOpenGLGetVersion", "10.0")
	registerSymbol(&_nSOpenGLSetOptionSymbol, &_nSOpenGLSetOptionErr, frameworkHandle, "NSOpenGLSetOption", "10.0")
	registerFunc(&_nSPerformService, &_nSPerformServiceErr, frameworkHandle, "NSPerformService", "")
	registerSymbol(&_nSPlanarFromDepthSymbol, &_nSPlanarFromDepthErr, frameworkHandle, "NSPlanarFromDepth", "")
	registerFunc(&_nSReadPixel, &_nSReadPixelErr, frameworkHandle, "NSReadPixel", "10.0")
	registerFunc(&_nSRectClip, &_nSRectClipErr, frameworkHandle, "NSRectClip", "")
	registerSymbol(&_nSRectClipListSymbol, &_nSRectClipListErr, frameworkHandle, "NSRectClipList", "")
	registerFunc(&_nSRectFill, &_nSRectFillErr, frameworkHandle, "NSRectFill", "")
	registerSymbol(&_nSRectFillListSymbol, &_nSRectFillListErr, frameworkHandle, "NSRectFillList", "")
	registerSymbol(&_nSRectFillListUsingOperationSymbol, &_nSRectFillListUsingOperationErr, frameworkHandle, "NSRectFillListUsingOperation", "")
	registerFunc(&_nSRectFillListWithColors, &_nSRectFillListWithColorsErr, frameworkHandle, "NSRectFillListWithColors", "")
	registerFunc(&_nSRectFillListWithColorsUsingOperation, &_nSRectFillListWithColorsUsingOperationErr, frameworkHandle, "NSRectFillListWithColorsUsingOperation", "")
	registerSymbol(&_nSRectFillListWithGraysSymbol, &_nSRectFillListWithGraysErr, frameworkHandle, "NSRectFillListWithGrays", "")
	registerFunc(&_nSRectFillUsingOperation, &_nSRectFillUsingOperationErr, frameworkHandle, "NSRectFillUsingOperation", "")
	registerFunc(&_nSRegisterServicesProvider, &_nSRegisterServicesProviderErr, frameworkHandle, "NSRegisterServicesProvider", "")
	registerFunc(&_nSReleaseAlertPanel, &_nSReleaseAlertPanelErr, frameworkHandle, "NSReleaseAlertPanel", "10.0")
	registerSymbol(&_nSRunAlertPanelSymbol, &_nSRunAlertPanelErr, frameworkHandle, "NSRunAlertPanel", "10.0")
	registerFunc(&_nSRunAlertPanelRelativeToWindow, &_nSRunAlertPanelRelativeToWindowErr, frameworkHandle, "NSRunAlertPanelRelativeToWindow", "10.0")
	registerSymbol(&_nSRunCriticalAlertPanelSymbol, &_nSRunCriticalAlertPanelErr, frameworkHandle, "NSRunCriticalAlertPanel", "10.0")
	registerFunc(&_nSRunCriticalAlertPanelRelativeToWindow, &_nSRunCriticalAlertPanelRelativeToWindowErr, frameworkHandle, "NSRunCriticalAlertPanelRelativeToWindow", "10.0")
	registerSymbol(&_nSRunInformationalAlertPanelSymbol, &_nSRunInformationalAlertPanelErr, frameworkHandle, "NSRunInformationalAlertPanel", "10.0")
	registerFunc(&_nSRunInformationalAlertPanelRelativeToWindow, &_nSRunInformationalAlertPanelRelativeToWindowErr, frameworkHandle, "NSRunInformationalAlertPanelRelativeToWindow", "10.0")
	registerSymbol(&_nSSetFocusRingStyleSymbol, &_nSSetFocusRingStyleErr, frameworkHandle, "NSSetFocusRingStyle", "")
	registerSymbol(&_nSSetShowsServicesMenuItemSymbol, &_nSSetShowsServicesMenuItemErr, frameworkHandle, "NSSetShowsServicesMenuItem", "")
	registerFunc(&_nSShowAnimationEffect, &_nSShowAnimationEffectErr, frameworkHandle, "NSShowAnimationEffect", "10.3")
	registerSymbol(&_nSShowsServicesMenuItemSymbol, &_nSShowsServicesMenuItemErr, frameworkHandle, "NSShowsServicesMenuItem", "")
	registerFunc(&_nSUnregisterServicesProvider, &_nSUnregisterServicesProviderErr, frameworkHandle, "NSUnregisterServicesProvider", "")
	registerSymbol(&_nSUpdateDynamicServicesSymbol, &_nSUpdateDynamicServicesErr, frameworkHandle, "NSUpdateDynamicServices", "")
	registerSymbol(&_nSWindowListSymbol, &_nSWindowListErr, frameworkHandle, "NSWindowList", "10.0")
	registerSymbol(&_nSWindowListForContextSymbol, &_nSWindowListForContextErr, frameworkHandle, "NSWindowListForContext", "10.0")
}
