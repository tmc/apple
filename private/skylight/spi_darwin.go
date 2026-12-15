//go:build darwin

package skylight

import (
	"unsafe"

	"github.com/tmc/apple/applicationservices"
	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/coregraphics"
)

// SLSNotifyEvent identifies a WindowServer notification delivered to
// callbacks registered with [SLSRegisterConnectionNotifyProc] or
// [SLSRegisterNotifyProc].
type SLSNotifyEvent uint32

// WindowServer notification event IDs (CGS/SLS notify constants).
const (
	KCGSNotificationWindowClosed               SLSNotifyEvent = 804
	KCGSNotificationWindowMoved                SLSNotifyEvent = 806
	KCGSNotificationWindowResized              SLSNotifyEvent = 807
	KCGSNotificationWindowReordered            SLSNotifyEvent = 808
	KCGSNotificationWindowLevelsChanged        SLSNotifyEvent = 809
	KCGSNotificationWindowUnhidden             SLSNotifyEvent = 810
	KCGSNotificationWindowHidden               SLSNotifyEvent = 811
	KCGSNotificationWindowOrderedIn            SLSNotifyEvent = 812
	KCGSNotificationWindowOrderedOut           SLSNotifyEvent = 813
	KCGSNotificationWindowCreated              SLSNotifyEvent = 814
	KCGSNotificationWindowDestroyed            SLSNotifyEvent = 815
	KCGSNotificationWindowTitleChanged         SLSNotifyEvent = 1322
	KCGSNotificationSpaceCreated               SLSNotifyEvent = 1325
	KCGSNotificationSpaceDestroyed             SLSNotifyEvent = 1326
	KCGSNotificationSpaceChanged               SLSNotifyEvent = 1327
	KCGSNotificationAllSpacesChanged           SLSNotifyEvent = 1328
	KCGSNotificationFrontAppChanged            SLSNotifyEvent = 1500
	KCGSNotificationAppLaunched                SLSNotifyEvent = 1501
	KCGSNotificationAppTerminated              SLSNotifyEvent = 1502
	KCGSNotificationDisplayReconfigured        SLSNotifyEvent = 1508
	KCGSNotificationSessionConsoleDidChange    SLSNotifyEvent = 1510
)

// CPS notification names used by SkyLight / CoreProcessServices.
const (
	KCPSNotifyFrontApplicationChanged = "com.apple.CPS.FrontApplicationChanged"
	KCPSNotifyAppDeath                = "com.apple.CPS.AppDeath"
	KCPSNotifyAppLaunched             = "com.apple.CPS.AppLaunched"
)

// SLSWindowOrderingMode controls relative ordering in [SLSOrderWindow].
type SLSWindowOrderingMode int32

const (
	SLSWindowOrderOut   SLSWindowOrderingMode = 0
	SLSWindowOrderAbove SLSWindowOrderingMode = 1
	SLSWindowOrderBelow SLSWindowOrderingMode = -1
)

// SLSNotifyProc is a C callback pointer passed to
// [SLSRegisterConnectionNotifyProc] or [SLSRegisterNotifyProc].
// Signature: void (*)(SLSNotifyEvent event, void *data, size_t dataLength, void *context, CGSConnectionID cid).
type SLSNotifyProc uintptr

var (
	_slpsStealKeyFocusReturningID  func(psn *applicationservices.ProcessSerialNumber, outID *uint32) int32
	_slpsStealKeyFocusReturningErr error

	_slpsReleaseKeyFocusWithID  func(focusID uint32) int32
	_slpsReleaseKeyFocusWithErr error

	_slpsRegisterForKeyFocusChanges  func(callback uintptr, context unsafe.Pointer) int32
	_slpsRegisterForKeyFocusChangesE error

	_slpsGetCurrentKeyFocus  func(psn *applicationservices.ProcessSerialNumber) int32
	_slpsGetCurrentKeyFocusE error

	_slsRegisterConnectionNotifyProc  func(cid CGSConnectionID, proc SLSNotifyProc, event SLSNotifyEvent, context unsafe.Pointer) int32
	_slsRegisterConnectionNotifyProcE error

	_slsRemoveConnectionNotifyProc  func(cid CGSConnectionID, proc SLSNotifyProc, event SLSNotifyEvent, context unsafe.Pointer) int32
	_slsRemoveConnectionNotifyProcE error

	_slsRegisterNotifyProc  func(proc SLSNotifyProc, event SLSNotifyEvent, context unsafe.Pointer) int32
	_slsRegisterNotifyProcE error

	_slsRemoveNotifyProc  func(proc SLSNotifyProc, event SLSNotifyEvent, context unsafe.Pointer) int32
	_slsRemoveNotifyProcE error

	_slsWindowIsOrderedIn  func(cid CGSConnectionID, wid coregraphics.CGWindowID, outOrdered *bool) int32
	_slsWindowIsOrderedInE error

	_slsCopyManagedDisplaySpaces  func(cid CGSConnectionID) corefoundation.CFArrayRef
	_slsCopyManagedDisplaySpacesE error

	_slsCopyManagedDisplays  func(cid CGSConnectionID) corefoundation.CFArrayRef
	_slsCopyManagedDisplaysE error

	_slsCopyActiveMenuBarDisplayIdentifier  func(cid CGSConnectionID) corefoundation.CFStringRef
	_slsCopyActiveMenuBarDisplayIdentifierE error

	_slsGetSpaceManagementMode  func(cid CGSConnectionID) int32
	_slsGetSpaceManagementModeE error

	_slsCopyWindowsWithOptionsAndTags  func(cid CGSConnectionID, owner uint32, spaces corefoundation.CFArrayRef, options uint32, setTags *uint64, clearTags *uint64) corefoundation.CFArrayRef
	_slsCopyWindowsWithOptionsAndTagsE error

	_slsWindowQueryWindows  func(cid CGSConnectionID, windows corefoundation.CFArrayRef, options uint32) corefoundation.CFTypeRef
	_slsWindowQueryWindowsE error

	_slsWindowQueryResultCopyWindows  func(query corefoundation.CFTypeRef) corefoundation.CFTypeRef
	_slsWindowQueryResultCopyWindowsE error

	_slsWindowIteratorAdvance  func(iterator corefoundation.CFTypeRef) bool
	_slsWindowIteratorAdvanceE error

	_slsGetWindowBounds  func(cid CGSConnectionID, wid coregraphics.CGWindowID, outRect *corefoundation.CGRect) int32
	_slsGetWindowBoundsE error

	_slsGetWindowLevel  func(cid CGSConnectionID, wid coregraphics.CGWindowID, outLevel *int32) int32
	_slsGetWindowLevelE error

	_slsSetWindowLevel  func(cid CGSConnectionID, wid coregraphics.CGWindowID, level int32) int32
	_slsSetWindowLevelE error

	_slsGetWindowTags  func(cid CGSConnectionID, wid coregraphics.CGWindowID, tags *uint32, maxTagSize int32) int32
	_slsGetWindowTagsE error

	_slsSetWindowTags  func(cid CGSConnectionID, wid coregraphics.CGWindowID, tags *uint32, maxTagSize int32) int32
	_slsSetWindowTagsE error

	_slsClearWindowTags  func(cid CGSConnectionID, wid coregraphics.CGWindowID, tags *uint32, maxTagSize int32) int32
	_slsClearWindowTagsE error

	_slsGetOnScreenWindowList  func(cid CGSConnectionID, targetCID CGSConnectionID, maxCount int32, list *coregraphics.CGWindowID, outCount *int32) int32
	_slsGetOnScreenWindowListE error

	_slsConnectionGetPID  func(cid CGSConnectionID, outPID *int32) int32
	_slsConnectionGetPIDE error

	_slsCopyAssociatedWindows  func(cid CGSConnectionID, wid coregraphics.CGWindowID) corefoundation.CFArrayRef
	_slsCopyAssociatedWindowsE error

	_slsOrderWindow  func(cid CGSConnectionID, wid coregraphics.CGWindowID, mode SLSWindowOrderingMode, relativeTo coregraphics.CGWindowID) int32
	_slsOrderWindowE error

	_slsMoveWindow  func(cid CGSConnectionID, wid coregraphics.CGWindowID, point *corefoundation.CGPoint) int32
	_slsMoveWindowE error

	_slsGetCurrentCursorLocation  func(cid CGSConnectionID, outPoint *corefoundation.CGPoint) int32
	_slsGetCurrentCursorLocationE error

	_slsGetSymbolicHotKeyValue  func(hotKey int32, outKeyEquivalent *uint16, outVirtualKeyCode *uint16, outModifiers *uint32) int32
	_slsGetSymbolicHotKeyValueE error

	_slsSetSymbolicHotKeyEnabled  func(hotKey int32, enabled bool) int32
	_slsSetSymbolicHotKeyEnabledE error

	_slsIsSymbolicHotKeyEnabled  func(hotKey int32) bool
	_slsIsSymbolicHotKeyEnabledE error
)

func init() {
	if frameworkHandle == 0 {
		return
	}
	h := frameworkHandle
	registerFunc(&_slpsStealKeyFocusReturningID, &_slpsStealKeyFocusReturningErr, h, "SLPSStealKeyFocusReturningID", "")
	registerFunc(&_slpsReleaseKeyFocusWithID, &_slpsReleaseKeyFocusWithErr, h, "SLPSReleaseKeyFocusWithID", "")
	registerFunc(&_slpsRegisterForKeyFocusChanges, &_slpsRegisterForKeyFocusChangesE, h, "SLPSRegisterForKeyFocusChanges", "")
	registerFunc(&_slpsGetCurrentKeyFocus, &_slpsGetCurrentKeyFocusE, h, "SLPSGetCurrentKeyFocus", "")

	registerFunc(&_slsRegisterConnectionNotifyProc, &_slsRegisterConnectionNotifyProcE, h, "SLSRegisterConnectionNotifyProc", "")
	registerFunc(&_slsRemoveConnectionNotifyProc, &_slsRemoveConnectionNotifyProcE, h, "SLSRemoveConnectionNotifyProc", "")
	registerFunc(&_slsRegisterNotifyProc, &_slsRegisterNotifyProcE, h, "SLSRegisterNotifyProc", "")
	registerFunc(&_slsRemoveNotifyProc, &_slsRemoveNotifyProcE, h, "SLSRemoveNotifyProc", "")
	if _slsRemoveNotifyProc == nil {
		registerFunc(&_slsRemoveNotifyProc, &_slsRemoveNotifyProcE, h, "SLSUnregisterNotifyProc", "")
	}

	registerFunc(&_slsWindowIsOrderedIn, &_slsWindowIsOrderedInE, h, "SLSWindowIsOrderedIn", "")
	registerFunc(&_slsCopyManagedDisplaySpaces, &_slsCopyManagedDisplaySpacesE, h, "SLSCopyManagedDisplaySpaces", "")
	registerFunc(&_slsCopyManagedDisplays, &_slsCopyManagedDisplaysE, h, "SLSCopyManagedDisplays", "")
	registerFunc(&_slsCopyActiveMenuBarDisplayIdentifier, &_slsCopyActiveMenuBarDisplayIdentifierE, h, "SLSCopyActiveMenuBarDisplayIdentifier", "")
	registerFunc(&_slsGetSpaceManagementMode, &_slsGetSpaceManagementModeE, h, "SLSGetSpaceManagementMode", "")
	registerFunc(&_slsCopyWindowsWithOptionsAndTags, &_slsCopyWindowsWithOptionsAndTagsE, h, "SLSCopyWindowsWithOptionsAndTags", "")
	registerFunc(&_slsWindowQueryWindows, &_slsWindowQueryWindowsE, h, "SLSWindowQueryWindows", "")
	registerFunc(&_slsWindowQueryResultCopyWindows, &_slsWindowQueryResultCopyWindowsE, h, "SLSWindowQueryResultCopyWindows", "")
	registerFunc(&_slsWindowIteratorAdvance, &_slsWindowIteratorAdvanceE, h, "SLSWindowIteratorAdvance", "")
	registerFunc(&_slsGetWindowBounds, &_slsGetWindowBoundsE, h, "SLSGetWindowBounds", "")
	registerFunc(&_slsGetWindowLevel, &_slsGetWindowLevelE, h, "SLSGetWindowLevel", "")
	registerFunc(&_slsSetWindowLevel, &_slsSetWindowLevelE, h, "SLSSetWindowLevel", "")
	registerFunc(&_slsGetWindowTags, &_slsGetWindowTagsE, h, "SLSGetWindowTags", "")
	registerFunc(&_slsSetWindowTags, &_slsSetWindowTagsE, h, "SLSSetWindowTags", "")
	registerFunc(&_slsClearWindowTags, &_slsClearWindowTagsE, h, "SLSClearWindowTags", "")
	registerFunc(&_slsGetOnScreenWindowList, &_slsGetOnScreenWindowListE, h, "SLSGetOnScreenWindowList", "")
	registerFunc(&_slsConnectionGetPID, &_slsConnectionGetPIDE, h, "SLSConnectionGetPID", "")
	registerFunc(&_slsCopyAssociatedWindows, &_slsCopyAssociatedWindowsE, h, "SLSCopyAssociatedWindows", "")
	registerFunc(&_slsOrderWindow, &_slsOrderWindowE, h, "SLSOrderWindow", "")
	registerFunc(&_slsMoveWindow, &_slsMoveWindowE, h, "SLSMoveWindow", "")
	registerFunc(&_slsGetCurrentCursorLocation, &_slsGetCurrentCursorLocationE, h, "SLSGetCurrentCursorLocation", "")
	if _slsGetCurrentCursorLocation == nil {
		registerFunc(&_slsGetCurrentCursorLocation, &_slsGetCurrentCursorLocationE, h, "SLSGetCurrentMouseLocation", "")
	}

	registerFunc(&_slsGetSymbolicHotKeyValue, &_slsGetSymbolicHotKeyValueE, h, "SLSGetSymbolicHotKeyValue", "")
	if _slsGetSymbolicHotKeyValue == nil {
		registerFunc(&_slsGetSymbolicHotKeyValue, &_slsGetSymbolicHotKeyValueE, h, "CGSGetSymbolicHotKeyValue", "")
	}
	registerFunc(&_slsSetSymbolicHotKeyEnabled, &_slsSetSymbolicHotKeyEnabledE, h, "SLSSetSymbolicHotKeyEnabled", "")
	if _slsSetSymbolicHotKeyEnabled == nil {
		registerFunc(&_slsSetSymbolicHotKeyEnabled, &_slsSetSymbolicHotKeyEnabledE, h, "CGSSetSymbolicHotKeyEnabled", "")
	}
	registerFunc(&_slsIsSymbolicHotKeyEnabled, &_slsIsSymbolicHotKeyEnabledE, h, "SLSIsSymbolicHotKeyEnabled", "")
	if _slsIsSymbolicHotKeyEnabled == nil {
		registerFunc(&_slsIsSymbolicHotKeyEnabled, &_slsIsSymbolicHotKeyEnabledE, h, "CGSIsSymbolicHotKeyEnabled", "")
	}
}

func SLPSStealKeyFocusReturningID(psn *applicationservices.ProcessSerialNumber, outID *uint32) (int32, error) {
	if _slpsStealKeyFocusReturningID == nil {
		return 0, symbolCallError("SLPSStealKeyFocusReturningID", "", _slpsStealKeyFocusReturningErr)
	}
	return _slpsStealKeyFocusReturningID(psn, outID), nil
}

func SLPSReleaseKeyFocusWithID(focusID uint32) (int32, error) {
	if _slpsReleaseKeyFocusWithID == nil {
		return 0, symbolCallError("SLPSReleaseKeyFocusWithID", "", _slpsReleaseKeyFocusWithErr)
	}
	return _slpsReleaseKeyFocusWithID(focusID), nil
}

func SLPSRegisterForKeyFocusChanges(callback uintptr, context unsafe.Pointer) (int32, error) {
	if _slpsRegisterForKeyFocusChanges == nil {
		return 0, symbolCallError("SLPSRegisterForKeyFocusChanges", "", _slpsRegisterForKeyFocusChangesE)
	}
	return _slpsRegisterForKeyFocusChanges(callback, context), nil
}

func SLPSGetCurrentKeyFocus(psn *applicationservices.ProcessSerialNumber) (int32, error) {
	if _slpsGetCurrentKeyFocus == nil {
		return 0, symbolCallError("SLPSGetCurrentKeyFocus", "", _slpsGetCurrentKeyFocusE)
	}
	return _slpsGetCurrentKeyFocus(psn), nil
}

func SLSRegisterConnectionNotifyProc(cid CGSConnectionID, proc SLSNotifyProc, event SLSNotifyEvent, context unsafe.Pointer) (int32, error) {
	if _slsRegisterConnectionNotifyProc == nil {
		return 0, symbolCallError("SLSRegisterConnectionNotifyProc", "", _slsRegisterConnectionNotifyProcE)
	}
	return _slsRegisterConnectionNotifyProc(cid, proc, event, context), nil
}

func SLSRemoveConnectionNotifyProc(cid CGSConnectionID, proc SLSNotifyProc, event SLSNotifyEvent, context unsafe.Pointer) (int32, error) {
	if _slsRemoveConnectionNotifyProc == nil {
		return 0, symbolCallError("SLSRemoveConnectionNotifyProc", "", _slsRemoveConnectionNotifyProcE)
	}
	return _slsRemoveConnectionNotifyProc(cid, proc, event, context), nil
}

func SLSRegisterNotifyProc(proc SLSNotifyProc, event SLSNotifyEvent, context unsafe.Pointer) (int32, error) {
	if _slsRegisterNotifyProc == nil {
		return 0, symbolCallError("SLSRegisterNotifyProc", "", _slsRegisterNotifyProcE)
	}
	return _slsRegisterNotifyProc(proc, event, context), nil
}

func SLSUnregisterNotifyProc(proc SLSNotifyProc, event SLSNotifyEvent, context unsafe.Pointer) (int32, error) {
	if _slsRemoveNotifyProc == nil {
		return 0, symbolCallError("SLSRemoveNotifyProc", "", _slsRemoveNotifyProcE)
	}
	return _slsRemoveNotifyProc(proc, event, context), nil
}

func SLSWindowIsOrderedIn(cid CGSConnectionID, wid coregraphics.CGWindowID, outOrdered *bool) (int32, error) {
	if _slsWindowIsOrderedIn == nil {
		return 0, symbolCallError("SLSWindowIsOrderedIn", "", _slsWindowIsOrderedInE)
	}
	return _slsWindowIsOrderedIn(cid, wid, outOrdered), nil
}

func SLSCopyManagedDisplaySpaces(cid CGSConnectionID) (corefoundation.CFArrayRef, error) {
	if _slsCopyManagedDisplaySpaces == nil {
		return 0, symbolCallError("SLSCopyManagedDisplaySpaces", "", _slsCopyManagedDisplaySpacesE)
	}
	return _slsCopyManagedDisplaySpaces(cid), nil
}

func SLSCopyManagedDisplays(cid CGSConnectionID) (corefoundation.CFArrayRef, error) {
	if _slsCopyManagedDisplays == nil {
		return 0, symbolCallError("SLSCopyManagedDisplays", "", _slsCopyManagedDisplaysE)
	}
	return _slsCopyManagedDisplays(cid), nil
}

func SLSCopyActiveMenuBarDisplayIdentifier(cid CGSConnectionID) (corefoundation.CFStringRef, error) {
	if _slsCopyActiveMenuBarDisplayIdentifier == nil {
		return 0, symbolCallError("SLSCopyActiveMenuBarDisplayIdentifier", "", _slsCopyActiveMenuBarDisplayIdentifierE)
	}
	return _slsCopyActiveMenuBarDisplayIdentifier(cid), nil
}

func SLSGetSpaceManagementMode(cid CGSConnectionID) (int32, error) {
	if _slsGetSpaceManagementMode == nil {
		return 0, symbolCallError("SLSGetSpaceManagementMode", "", _slsGetSpaceManagementModeE)
	}
	return _slsGetSpaceManagementMode(cid), nil
}

func SLSCopyWindowsWithOptionsAndTags(cid CGSConnectionID, owner uint32, spaces corefoundation.CFArrayRef, options uint32, setTags, clearTags *uint64) (corefoundation.CFArrayRef, error) {
	if _slsCopyWindowsWithOptionsAndTags == nil {
		return 0, symbolCallError("SLSCopyWindowsWithOptionsAndTags", "", _slsCopyWindowsWithOptionsAndTagsE)
	}
	return _slsCopyWindowsWithOptionsAndTags(cid, owner, spaces, options, setTags, clearTags), nil
}

func SLSWindowQueryWindows(cid CGSConnectionID, windows corefoundation.CFArrayRef, options uint32) (corefoundation.CFTypeRef, error) {
	if _slsWindowQueryWindows == nil {
		return nil, symbolCallError("SLSWindowQueryWindows", "", _slsWindowQueryWindowsE)
	}
	return _slsWindowQueryWindows(cid, windows, options), nil
}

func SLSWindowQueryResultCopyWindows(query corefoundation.CFTypeRef) (corefoundation.CFTypeRef, error) {
	if _slsWindowQueryResultCopyWindows == nil {
		return nil, symbolCallError("SLSWindowQueryResultCopyWindows", "", _slsWindowQueryResultCopyWindowsE)
	}
	return _slsWindowQueryResultCopyWindows(query), nil
}

func SLSWindowIteratorAdvance(iterator corefoundation.CFTypeRef) (bool, error) {
	if _slsWindowIteratorAdvance == nil {
		return false, symbolCallError("SLSWindowIteratorAdvance", "", _slsWindowIteratorAdvanceE)
	}
	return _slsWindowIteratorAdvance(iterator), nil
}

func SLSGetWindowBounds(cid CGSConnectionID, wid coregraphics.CGWindowID, outRect *corefoundation.CGRect) (int32, error) {
	if _slsGetWindowBounds == nil {
		return 0, symbolCallError("SLSGetWindowBounds", "", _slsGetWindowBoundsE)
	}
	return _slsGetWindowBounds(cid, wid, outRect), nil
}

func SLSGetWindowLevel(cid CGSConnectionID, wid coregraphics.CGWindowID, outLevel *int32) (int32, error) {
	if _slsGetWindowLevel == nil {
		return 0, symbolCallError("SLSGetWindowLevel", "", _slsGetWindowLevelE)
	}
	return _slsGetWindowLevel(cid, wid, outLevel), nil
}

func SLSSetWindowLevel(cid CGSConnectionID, wid coregraphics.CGWindowID, level int32) (int32, error) {
	if _slsSetWindowLevel == nil {
		return 0, symbolCallError("SLSSetWindowLevel", "", _slsSetWindowLevelE)
	}
	return _slsSetWindowLevel(cid, wid, level), nil
}

func SLSGetWindowTags(cid CGSConnectionID, wid coregraphics.CGWindowID, tags *uint32, maxTagSize int32) (int32, error) {
	if _slsGetWindowTags == nil {
		return 0, symbolCallError("SLSGetWindowTags", "", _slsGetWindowTagsE)
	}
	return _slsGetWindowTags(cid, wid, tags, maxTagSize), nil
}

func SLSSetWindowTags(cid CGSConnectionID, wid coregraphics.CGWindowID, tags *uint32, maxTagSize int32) (int32, error) {
	if _slsSetWindowTags == nil {
		return 0, symbolCallError("SLSSetWindowTags", "", _slsSetWindowTagsE)
	}
	return _slsSetWindowTags(cid, wid, tags, maxTagSize), nil
}

func SLSClearWindowTags(cid CGSConnectionID, wid coregraphics.CGWindowID, tags *uint32, maxTagSize int32) (int32, error) {
	if _slsClearWindowTags == nil {
		return 0, symbolCallError("SLSClearWindowTags", "", _slsClearWindowTagsE)
	}
	return _slsClearWindowTags(cid, wid, tags, maxTagSize), nil
}

func SLSGetOnScreenWindowList(cid, targetCID CGSConnectionID, maxCount int32, list *coregraphics.CGWindowID, outCount *int32) (int32, error) {
	if _slsGetOnScreenWindowList == nil {
		return 0, symbolCallError("SLSGetOnScreenWindowList", "", _slsGetOnScreenWindowListE)
	}
	return _slsGetOnScreenWindowList(cid, targetCID, maxCount, list, outCount), nil
}

func SLSConnectionGetPID(cid CGSConnectionID, outPID *int32) (int32, error) {
	if _slsConnectionGetPID == nil {
		return 0, symbolCallError("SLSConnectionGetPID", "", _slsConnectionGetPIDE)
	}
	return _slsConnectionGetPID(cid, outPID), nil
}

func SLSCopyAssociatedWindows(cid CGSConnectionID, wid coregraphics.CGWindowID) (corefoundation.CFArrayRef, error) {
	if _slsCopyAssociatedWindows == nil {
		return 0, symbolCallError("SLSCopyAssociatedWindows", "", _slsCopyAssociatedWindowsE)
	}
	return _slsCopyAssociatedWindows(cid, wid), nil
}

func SLSOrderWindow(cid CGSConnectionID, wid coregraphics.CGWindowID, mode SLSWindowOrderingMode, relativeTo coregraphics.CGWindowID) (int32, error) {
	if _slsOrderWindow == nil {
		return 0, symbolCallError("SLSOrderWindow", "", _slsOrderWindowE)
	}
	return _slsOrderWindow(cid, wid, mode, relativeTo), nil
}

func SLSMoveWindow(cid CGSConnectionID, wid coregraphics.CGWindowID, point *corefoundation.CGPoint) (int32, error) {
	if _slsMoveWindow == nil {
		return 0, symbolCallError("SLSMoveWindow", "", _slsMoveWindowE)
	}
	return _slsMoveWindow(cid, wid, point), nil
}

func SLSGetCurrentMouseLocation(cid CGSConnectionID, outPoint *corefoundation.CGPoint) (int32, error) {
	if _slsGetCurrentCursorLocation == nil {
		return 0, symbolCallError("SLSGetCurrentCursorLocation", "", _slsGetCurrentCursorLocationE)
	}
	return _slsGetCurrentCursorLocation(cid, outPoint), nil
}

func SLSGetSymbolicHotKeyValue(hotKey int32, outKeyEquivalent, outVirtualKeyCode *uint16, outModifiers *uint32) (int32, error) {
	if _slsGetSymbolicHotKeyValue == nil {
		return 0, symbolCallError("SLSGetSymbolicHotKeyValue", "", _slsGetSymbolicHotKeyValueE)
	}
	return _slsGetSymbolicHotKeyValue(hotKey, outKeyEquivalent, outVirtualKeyCode, outModifiers), nil
}

func SLSSetSymbolicHotKeyEnabled(hotKey int32, enabled bool) (int32, error) {
	if _slsSetSymbolicHotKeyEnabled == nil {
		return 0, symbolCallError("SLSSetSymbolicHotKeyEnabled", "", _slsSetSymbolicHotKeyEnabledE)
	}
	return _slsSetSymbolicHotKeyEnabled(hotKey, enabled), nil
}

func SLSIsSymbolicHotKeyEnabled(hotKey int32) (bool, error) {
	if _slsIsSymbolicHotKeyEnabled == nil {
		return false, symbolCallError("SLSIsSymbolicHotKeyEnabled", "", _slsIsSymbolicHotKeyEnabledE)
	}
	return _slsIsSymbolicHotKeyEnabled(hotKey), nil
}
