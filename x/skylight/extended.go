//go:build darwin

package skylight

import (
	"fmt"
	"unsafe"

	"github.com/tmc/apple/applicationservices"
	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/coregraphics"
	"github.com/tmc/apple/private/skylight"
)

// ConnectionID is a WindowServer connection identifier.
type ConnectionID = skylight.CGSConnectionID

// NotifyEvent identifies a WindowServer notification event.
type NotifyEvent = skylight.SLSNotifyEvent

// NotifyProc is a C callback pointer for WindowServer notifications.
type NotifyProc = skylight.SLSNotifyProc

// WindowOrderingMode controls relative window ordering.
type WindowOrderingMode = skylight.SLSWindowOrderingMode

// MainConnectionID returns the process's main WindowServer connection ID.
func MainConnectionID() (ConnectionID, error) {
	return connection()
}

// FrontProcessPSN returns the Process Serial Number of the current frontmost process.
func FrontProcessPSN() (ProcessSerialNumber, error) {
	var psn ProcessSerialNumber
	status, err := skylight.SLPSGetFrontProcess(&psn)
	if err != nil || status != 0 {
		return ProcessSerialNumber{}, spiError("SLPSGetFrontProcess", status, err)
	}
	return psn, nil
}

// FrontProcessPID returns the PID of the current frontmost process.
func FrontProcessPID() (int, error) {
	psn, err := FrontProcessPSN()
	if err != nil {
		return 0, err
	}
	var pid int32
	if status := applicationservices.GetProcessPID(&psn, &pid); status != 0 {
		return 0, fmt.Errorf("skylight: GetProcessPID failed with status %d", status)
	}
	return int(pid), nil
}

// RestoreFrontProcess makes psn frontmost without raising its windows.
func RestoreFrontProcess(psn ProcessSerialNumber) error {
	status, err := skylight.SLPSSetFrontProcessWithOptions(&psn, 0, skylight.CPSModeNoWindows)
	if err != nil || status != 0 {
		return spiError("SLPSSetFrontProcessWithOptions", status, err)
	}
	return nil
}

// StealKeyFocus atomically steals key focus for targetPID/targetWid without
// raising or activating, returning a focus token ID to pass to [ReleaseKeyFocus].
func StealKeyFocus(targetPID int, targetWid Window) (uint32, error) {
	psn, err := ownerPSN(targetPID, targetWid)
	if err != nil {
		return 0, err
	}
	var token uint32
	status, err := skylight.SLPSStealKeyFocusReturningID(&psn, &token)
	if err != nil || status != 0 {
		return 0, spiError("SLPSStealKeyFocusReturningID", status, err)
	}
	return token, nil
}

// ReleaseKeyFocus releases a key-focus token acquired by [StealKeyFocus].
func ReleaseKeyFocus(token uint32) error {
	status, err := skylight.SLPSReleaseKeyFocusWithID(token)
	if err != nil || status != 0 {
		return spiError("SLPSReleaseKeyFocusWithID", status, err)
	}
	return nil
}

// RegisterConnectionNotifyProc registers proc for WindowServer event notifications
// on the main connection.
func RegisterConnectionNotifyProc(proc NotifyProc, event NotifyEvent, context unsafe.Pointer) error {
	cid, err := connection()
	if err != nil {
		return err
	}
	status, err := skylight.SLSRegisterConnectionNotifyProc(cid, proc, event, context)
	if err != nil || status != 0 {
		return spiError("SLSRegisterConnectionNotifyProc", status, err)
	}
	return nil
}

// RemoveConnectionNotifyProc unregisters a connection notification callback.
func RemoveConnectionNotifyProc(proc NotifyProc, event NotifyEvent, context unsafe.Pointer) error {
	cid, err := connection()
	if err != nil {
		return err
	}
	status, err := skylight.SLSRemoveConnectionNotifyProc(cid, proc, event, context)
	if err != nil || status != 0 {
		return spiError("SLSRemoveConnectionNotifyProc", status, err)
	}
	return nil
}

// WindowIsOrderedIn reports whether window w is currently ordered in on screen.
func WindowIsOrderedIn(w Window) (bool, error) {
	cid, err := connection()
	if err != nil {
		return false, err
	}
	var ordered bool
	status, err := skylight.SLSWindowIsOrderedIn(cid, coregraphics.CGWindowID(w), &ordered)
	if err != nil || status != 0 {
		return false, spiError("SLSWindowIsOrderedIn", status, err)
	}
	return ordered, nil
}

// WindowBounds returns the WindowServer screen bounds of w.
func WindowBounds(w Window) (corefoundation.CGRect, error) {
	cid, err := connection()
	if err != nil {
		return corefoundation.CGRect{}, err
	}
	var rect corefoundation.CGRect
	status, err := skylight.SLSGetWindowBounds(cid, coregraphics.CGWindowID(w), &rect)
	if err != nil || status != 0 {
		return corefoundation.CGRect{}, spiError("SLSGetWindowBounds", status, err)
	}
	return rect, nil
}

// WindowLevel returns the WindowServer level of w.
func WindowLevel(w Window) (int32, error) {
	cid, err := connection()
	if err != nil {
		return 0, err
	}
	var level int32
	status, err := skylight.SLSGetWindowLevel(cid, coregraphics.CGWindowID(w), &level)
	if err != nil || status != 0 {
		return 0, spiError("SLSGetWindowLevel", status, err)
	}
	return level, nil
}

// SetWindowLevel sets the WindowServer level of w.
func SetWindowLevel(w Window, level int32) error {
	cid, err := connection()
	if err != nil {
		return err
	}
	status, err := skylight.SLSSetWindowLevel(cid, coregraphics.CGWindowID(w), level)
	if err != nil || status != 0 {
		return spiError("SLSSetWindowLevel", status, err)
	}
	return nil
}

// WindowTags returns the 64-bit tag mask (two uint32 words) of w.
func WindowTags(w Window) ([2]uint32, error) {
	cid, err := connection()
	if err != nil {
		return [2]uint32{}, err
	}
	var tags [2]uint32
	status, err := skylight.SLSGetWindowTags(cid, coregraphics.CGWindowID(w), &tags[0], 64)
	if err != nil || status != 0 {
		return [2]uint32{}, spiError("SLSGetWindowTags", status, err)
	}
	return tags, nil
}

// SetWindowTags sets the specified tag bits on w.
func SetWindowTags(w Window, tags [2]uint32) error {
	cid, err := connection()
	if err != nil {
		return err
	}
	status, err := skylight.SLSSetWindowTags(cid, coregraphics.CGWindowID(w), &tags[0], 64)
	if err != nil || status != 0 {
		return spiError("SLSSetWindowTags", status, err)
	}
	return nil
}

// ClearWindowTags clears the specified tag bits on w.
func ClearWindowTags(w Window, tags [2]uint32) error {
	cid, err := connection()
	if err != nil {
		return err
	}
	status, err := skylight.SLSClearWindowTags(cid, coregraphics.CGWindowID(w), &tags[0], 64)
	if err != nil || status != 0 {
		return spiError("SLSClearWindowTags", status, err)
	}
	return nil
}

// OrderWindow orders w relative to relativeTo without activating its application.
func OrderWindow(w Window, mode WindowOrderingMode, relativeTo Window) error {
	cid, err := connection()
	if err != nil {
		return err
	}
	status, err := skylight.SLSOrderWindow(cid, coregraphics.CGWindowID(w), mode, coregraphics.CGWindowID(relativeTo))
	if err != nil || status != 0 {
		return spiError("SLSOrderWindow", status, err)
	}
	return nil
}

// MoveWindow repositions w to point without activating its application.
func MoveWindow(w Window, point corefoundation.CGPoint) error {
	cid, err := connection()
	if err != nil {
		return err
	}
	status, err := skylight.SLSMoveWindow(cid, coregraphics.CGWindowID(w), &point)
	if err != nil || status != 0 {
		return spiError("SLSMoveWindow", status, err)
	}
	return nil
}

// ConnectionPID resolves a WindowServer connection ID directly to its PID.
func ConnectionPID(cid ConnectionID) (int, error) {
	var pid int32
	status, err := skylight.SLSConnectionGetPID(cid, &pid)
	if err != nil || status != 0 {
		return 0, spiError("SLSConnectionGetPID", status, err)
	}
	return int(pid), nil
}

// OnScreenWindowList returns the current on-screen window IDs in z-order.
func OnScreenWindowList() ([]Window, error) {
	cid, err := connection()
	if err != nil {
		return nil, err
	}
	const maxWindows = 4096
	buf := make([]coregraphics.CGWindowID, maxWindows)
	var count int32
	status, err := skylight.SLSGetOnScreenWindowList(cid, 0, maxWindows, &buf[0], &count)
	if err != nil || status != 0 {
		return nil, spiError("SLSGetOnScreenWindowList", status, err)
	}
	if count <= 0 {
		return nil, nil
	}
	if int(count) > len(buf) {
		count = int32(len(buf))
	}
	out := make([]Window, count)
	for i := range out {
		out[i] = Window(buf[i])
	}
	return out, nil
}

// AssociatedWindows returns child/sheet/popup windows associated with w.
func AssociatedWindows(w Window) ([]Window, error) {
	cid, err := connection()
	if err != nil {
		return nil, err
	}
	arr, err := skylight.SLSCopyAssociatedWindows(cid, coregraphics.CGWindowID(w))
	if err != nil {
		return nil, fmt.Errorf("skylight: SLSCopyAssociatedWindows failed: %w", err)
	}
	if arr == 0 {
		return nil, nil
	}
	defer corefoundation.CFRelease(corefoundation.CFTypeRef(cfPtr(uintptr(arr))))

	n := corefoundation.CFArrayGetCount(arr)
	if n <= 0 {
		return nil, nil
	}
	out := make([]Window, 0, n)
	for i := 0; i < n; i++ {
		val := corefoundation.CFArrayGetValueAtIndex(arr, i)
		if val == nil {
			continue
		}
		var wid int32
		if corefoundation.CFNumberGetValue(corefoundation.CFNumberRef(uintptr(val)), corefoundation.KCFNumberSInt32Type, unsafe.Pointer(&wid)) {
			out = append(out, Window(wid))
		}
	}
	return out, nil
}

// SpaceManagementMode returns the WindowServer space management mode
// (e.g. 1 when "Displays have separate Spaces" is enabled).
func SpaceManagementMode() (int32, error) {
	cid, err := connection()
	if err != nil {
		return 0, err
	}
	return skylight.SLSGetSpaceManagementMode(cid)
}

// ManagedDisplaySpaces returns a retained CFArray describing all managed displays
// and their spaces. Callers must call corefoundation.CFRelease on non-zero results.
func ManagedDisplaySpaces() (corefoundation.CFArrayRef, error) {
	cid, err := connection()
	if err != nil {
		return 0, err
	}
	return skylight.SLSCopyManagedDisplaySpaces(cid)
}

// ManagedDisplays returns a retained CFArray of managed display dictionaries.
// Callers must call corefoundation.CFRelease on non-zero results.
func ManagedDisplays() (corefoundation.CFArrayRef, error) {
	cid, err := connection()
	if err != nil {
		return 0, err
	}
	return skylight.SLSCopyManagedDisplays(cid)
}

// ActiveMenuBarDisplayIdentifier returns the UUID string of the display currently
// hosting the active menu bar.
func ActiveMenuBarDisplayIdentifier() (string, error) {
	cid, err := connection()
	if err != nil {
		return "", err
	}
	cfStr, err := skylight.SLSCopyActiveMenuBarDisplayIdentifier(cid)
	if err != nil {
		return "", fmt.Errorf("skylight: SLSCopyActiveMenuBarDisplayIdentifier failed: %w", err)
	}
	if cfStr == 0 {
		return "", nil
	}
	defer corefoundation.CFRelease(corefoundation.CFTypeRef(cfPtr(uintptr(cfStr))))
	return cfStringToGo(cfStr), nil
}

// SymbolicHotKeyValue reads the key equivalent, virtual key code, and modifier
// flags for a macOS symbolic hotkey ID (e.g. 64 for Spotlight, 60 for previous
// input source).
func SymbolicHotKeyValue(hotKey int32) (keyEquivalent, virtualKeyCode uint16, modifiers uint32, err error) {
	status, err := skylight.SLSGetSymbolicHotKeyValue(hotKey, &keyEquivalent, &virtualKeyCode, &modifiers)
	if err != nil || status != 0 {
		return 0, 0, 0, spiError("SLSGetSymbolicHotKeyValue", status, err)
	}
	return keyEquivalent, virtualKeyCode, modifiers, nil
}

// IsSymbolicHotKeyEnabled reports whether the given macOS symbolic hotkey is enabled.
func IsSymbolicHotKeyEnabled(hotKey int32) (bool, error) {
	return skylight.SLSIsSymbolicHotKeyEnabled(hotKey)
}

// SetSymbolicHotKeyEnabled enables or disables a macOS symbolic hotkey.
func SetSymbolicHotKeyEnabled(hotKey int32, enabled bool) error {
	status, err := skylight.SLSSetSymbolicHotKeyEnabled(hotKey, enabled)
	if err != nil || status != 0 {
		return spiError("SLSSetSymbolicHotKeyEnabled", status, err)
	}
	return nil
}

func cfStringToGo(s corefoundation.CFStringRef) string {
	n := corefoundation.CFStringGetLength(s)
	if n <= 0 {
		return ""
	}
	maxSize := corefoundation.CFStringGetMaximumSizeForEncoding(n, corefoundation.CFStringEncoding(corefoundation.KCFStringEncodingUTF8)) + 1
	buf := make([]byte, maxSize)
	if !corefoundation.CFStringGetCString(s, &buf[0], maxSize, corefoundation.CFStringEncoding(corefoundation.KCFStringEncodingUTF8)) {
		return ""
	}
	for i, b := range buf {
		if b == 0 {
			return string(buf[:i])
		}
	}
	return string(buf)
}
