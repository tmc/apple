//go:build darwin

package carbon

import (
	"errors"
	"fmt"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/tmc/apple/corefoundation"
)

// ErrUnsupported reports that Carbon.framework or a required symbol is
// unavailable on this system.
var ErrUnsupported = errors.New("carbon: unsupported on this system")

// Carbon / HIToolbox handle and value types.
type (
	OSStatus            = int32
	EventTargetRef      uintptr
	EventHandlerRef     uintptr
	EventHandlerCallRef uintptr
	EventRef            uintptr
	EventHotKeyRef      uintptr
	TISInputSourceRef   uintptr
)

// EventTypeSpec matches Carbon's EventTypeSpec struct.
type EventTypeSpec struct {
	EventClass uint32
	EventKind  uint32
}

// EventHotKeyID matches Carbon's EventHotKeyID struct.
type EventHotKeyID struct {
	Signature uint32
	ID        uint32
}

// Carbon keyboard event class, kinds, parameter names, and modifier masks.
const (
	KEventClassKeyboard     uint32 = 0x6b657962 // 'keyb'
	KEventHotKeyPressed     uint32 = 5
	KEventHotKeyReleased    uint32 = 6
	KEventParamDirectObject uint32 = 0x2d2d2d2d // '----'
	TypeEventHotKeyID       uint32 = 0x686b6964 // 'hkid'

	CmdKey     uint32 = 1 << 8
	ShiftKey   uint32 = 1 << 9
	AlphaLock  uint32 = 1 << 10
	OptionKey  uint32 = 1 << 11
	ControlKey uint32 = 1 << 12
)

// Dictionary keys in entries returned by [CopySymbolicHotKeys].
const (
	KHISymbolicHotKeyEnabled   = "kHISymbolicHotKeyEnabled"
	KHISymbolicHotKeyCode      = "kHISymbolicHotKeyCode"
	KHISymbolicHotKeyModifiers = "kHISymbolicHotKeyModifiers"
)

var (
	loadOnce sync.Once
	loadErr  error

	// KTISPropertyUnicodeKeyLayoutData is the borrowed CFStringRef key passed
	// to [TISGetInputSourceProperty] to retrieve UCKeyboardLayout data.
	// Callers must not CFRelease it.
	KTISPropertyUnicodeKeyLayoutData corefoundation.CFStringRef

	fnRegisterEventHotKey              func(inHotKeyCode, inHotKeyModifiers uint32, inHotKeyID EventHotKeyID, inTarget EventTargetRef, inOptions uint32, outRef *EventHotKeyRef) OSStatus
	fnUnregisterEventHotKey            func(inHotKey EventHotKeyRef) OSStatus
	fnGetApplicationEventTarget        func() EventTargetRef
	fnInstallEventHandler              func(inTarget EventTargetRef, inHandler uintptr, inNumTypes uint32, inList *EventTypeSpec, inUserData unsafe.Pointer, outRef *EventHandlerRef) OSStatus
	fnRemoveEventHandler               func(inHandlerRef EventHandlerRef) OSStatus
	fnGetEventParameter                func(inEvent EventRef, inName, inDesiredType uint32, outActualType *uint32, inBufferSize uint32, outActualSize *uint32, outData unsafe.Pointer) OSStatus
	fnTISCopyCurrentKeyboardLayout     func() TISInputSourceRef
	fnTISCopyCurrentASCIICapableLayout func() TISInputSourceRef
	fnTISGetInputSourceProperty        func(source TISInputSourceRef, propertyKey corefoundation.CFStringRef) unsafe.Pointer
	fnLMGetKbdType                     func() uint8
	fnCopySymbolicHotKeys              func(outHotKeys *corefoundation.CFArrayRef) OSStatus
	fnIsSecureEventInputEnabled        func() bool
)

func init() {
	_ = ensureLoaded()
}

func ensureLoaded() error {
	loadOnce.Do(func() {
		h, err := purego.Dlopen("/System/Library/Frameworks/Carbon.framework/Carbon", purego.RTLD_LAZY|purego.RTLD_GLOBAL)
		if err != nil {
			loadErr = fmt.Errorf("carbon: dlopen Carbon.framework: %w", err)
			return
		}
		bind := func(fn any, name string) {
			if addr, err := purego.Dlsym(h, name); err == nil && addr != 0 {
				purego.RegisterFunc(fn, addr)
			}
		}
		bind(&fnRegisterEventHotKey, "RegisterEventHotKey")
		bind(&fnUnregisterEventHotKey, "UnregisterEventHotKey")
		bind(&fnGetApplicationEventTarget, "GetApplicationEventTarget")
		bind(&fnInstallEventHandler, "InstallEventHandler")
		bind(&fnRemoveEventHandler, "RemoveEventHandler")
		bind(&fnGetEventParameter, "GetEventParameter")
		bind(&fnTISCopyCurrentKeyboardLayout, "TISCopyCurrentKeyboardLayoutInputSource")
		bind(&fnTISCopyCurrentASCIICapableLayout, "TISCopyCurrentASCIICapableKeyboardLayoutInputSource")
		bind(&fnTISGetInputSourceProperty, "TISGetInputSourceProperty")
		bind(&fnLMGetKbdType, "LMGetKbdType")
		bind(&fnCopySymbolicHotKeys, "CopySymbolicHotKeys")
		bind(&fnIsSecureEventInputEnabled, "IsSecureEventInputEnabled")

		if addr, err := purego.Dlsym(h, "kTISPropertyUnicodeKeyLayoutData"); err == nil && addr != 0 {
			KTISPropertyUnicodeKeyLayoutData = *(*corefoundation.CFStringRef)(*(*unsafe.Pointer)(unsafe.Pointer(&addr)))
		}
	})
	return loadErr
}

func RegisterEventHotKey(hotKeyCode, hotKeyModifiers uint32, hotKeyID EventHotKeyID, target EventTargetRef, options uint32, outRef *EventHotKeyRef) (OSStatus, error) {
	if err := ensureLoaded(); err != nil {
		return 0, err
	}
	if fnRegisterEventHotKey == nil {
		return 0, ErrUnsupported
	}
	return fnRegisterEventHotKey(hotKeyCode, hotKeyModifiers, hotKeyID, target, options, outRef), nil
}

func UnregisterEventHotKey(hotKey EventHotKeyRef) (OSStatus, error) {
	if err := ensureLoaded(); err != nil {
		return 0, err
	}
	if fnUnregisterEventHotKey == nil {
		return 0, ErrUnsupported
	}
	return fnUnregisterEventHotKey(hotKey), nil
}

func GetApplicationEventTarget() (EventTargetRef, error) {
	if err := ensureLoaded(); err != nil {
		return 0, err
	}
	if fnGetApplicationEventTarget == nil {
		return 0, ErrUnsupported
	}
	return fnGetApplicationEventTarget(), nil
}

func InstallEventHandler(target EventTargetRef, handler uintptr, eventTypes []EventTypeSpec, userData unsafe.Pointer, outRef *EventHandlerRef) (OSStatus, error) {
	if err := ensureLoaded(); err != nil {
		return 0, err
	}
	if fnInstallEventHandler == nil {
		return 0, ErrUnsupported
	}
	var listPtr *EventTypeSpec
	if len(eventTypes) > 0 {
		listPtr = &eventTypes[0]
	}
	return fnInstallEventHandler(target, handler, uint32(len(eventTypes)), listPtr, userData, outRef), nil
}

func RemoveEventHandler(handlerRef EventHandlerRef) (OSStatus, error) {
	if err := ensureLoaded(); err != nil {
		return 0, err
	}
	if fnRemoveEventHandler == nil {
		return 0, ErrUnsupported
	}
	return fnRemoveEventHandler(handlerRef), nil
}

func GetEventParameter(event EventRef, name, desiredType uint32, actualType *uint32, bufferSize uint32, actualSize *uint32, outData unsafe.Pointer) (OSStatus, error) {
	if err := ensureLoaded(); err != nil {
		return 0, err
	}
	if fnGetEventParameter == nil {
		return 0, ErrUnsupported
	}
	return fnGetEventParameter(event, name, desiredType, actualType, bufferSize, actualSize, outData), nil
}

func TISCopyCurrentKeyboardLayoutInputSource() (TISInputSourceRef, error) {
	if err := ensureLoaded(); err != nil {
		return 0, err
	}
	if fnTISCopyCurrentKeyboardLayout == nil {
		return 0, ErrUnsupported
	}
	return fnTISCopyCurrentKeyboardLayout(), nil
}

func TISCopyCurrentASCIICapableKeyboardLayoutInputSource() (TISInputSourceRef, error) {
	if err := ensureLoaded(); err != nil {
		return 0, err
	}
	if fnTISCopyCurrentASCIICapableLayout == nil {
		return 0, ErrUnsupported
	}
	return fnTISCopyCurrentASCIICapableLayout(), nil
}

func TISGetInputSourceProperty(source TISInputSourceRef, propertyKey corefoundation.CFStringRef) (unsafe.Pointer, error) {
	if err := ensureLoaded(); err != nil {
		return nil, err
	}
	if fnTISGetInputSourceProperty == nil {
		return nil, ErrUnsupported
	}
	return fnTISGetInputSourceProperty(source, propertyKey), nil
}

func LMGetKbdType() (uint8, error) {
	if err := ensureLoaded(); err != nil {
		return 0, err
	}
	if fnLMGetKbdType == nil {
		return 0, ErrUnsupported
	}
	return fnLMGetKbdType(), nil
}

func CopySymbolicHotKeys() (corefoundation.CFArrayRef, OSStatus, error) {
	if err := ensureLoaded(); err != nil {
		return 0, 0, err
	}
	if fnCopySymbolicHotKeys == nil {
		return 0, 0, ErrUnsupported
	}
	var arr corefoundation.CFArrayRef
	status := fnCopySymbolicHotKeys(&arr)
	return arr, status, nil
}

func IsSecureEventInputEnabled() (bool, error) {
	if err := ensureLoaded(); err != nil {
		return false, err
	}
	if fnIsSecureEventInputEnabled == nil {
		return false, ErrUnsupported
	}
	return fnIsSecureEventInputEnabled(), nil
}
