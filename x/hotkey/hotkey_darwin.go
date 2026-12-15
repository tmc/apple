//go:build darwin

package hotkey

import (
	"errors"
	"fmt"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/tmc/apple/carbon"
	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/coreservices"
)

// DefaultSignature is the four-character Carbon hotkey signature ('tmch').
const DefaultSignature uint32 = 0x746d6368

// Manager owns a Carbon application event handler and registered global hotkeys.
// Call [Manager.Close] when done.
type Manager struct {
	mu         sync.Mutex
	signature  uint32
	handlerRef carbon.EventHandlerRef
	nextID     uint32
	hotkeys    map[uint32]registeredHotKey
	closed     bool
}

type registeredHotKey struct {
	ref carbon.EventHotKeyRef
	fn  func()
}

var (
	mgrRegistryMu sync.RWMutex
	mgrRegistry   = make(map[uint32]*Manager)
	callbackOnce  sync.Once
	callbackPtr   uintptr
)

func getCarbonCallback() uintptr {
	callbackOnce.Do(func() {
		cb := func(_ uintptr, event uintptr, _ uintptr) int32 {
			var hkID carbon.EventHotKeyID
			status, err := carbon.GetEventParameter(
				carbon.EventRef(event),
				carbon.KEventParamDirectObject,
				carbon.TypeEventHotKeyID,
				nil,
				uint32(unsafe.Sizeof(hkID)),
				nil,
				unsafe.Pointer(&hkID),
			)
			if err != nil || status != 0 {
				return -9874 // eventNotHandledErr
			}
			mgrRegistryMu.RLock()
			m := mgrRegistry[hkID.Signature]
			mgrRegistryMu.RUnlock()
			if m == nil {
				return -9874
			}
			m.mu.Lock()
			rk, ok := m.hotkeys[hkID.ID]
			m.mu.Unlock()
			if !ok || rk.fn == nil {
				return -9874
			}
			rk.fn()
			return 0
		}
		callbackPtr = purego.NewCallback(cb)
	})
	return callbackPtr
}

// NewManager installs a Carbon keyboard hotkey handler on the application
// event target using signature (or [DefaultSignature] if 0).
func NewManager(signature uint32) (*Manager, error) {
	if signature == 0 {
		signature = DefaultSignature
	}
	target, err := carbon.GetApplicationEventTarget()
	if err != nil {
		return nil, err
	}
	spec := []carbon.EventTypeSpec{{
		EventClass: carbon.KEventClassKeyboard,
		EventKind:  carbon.KEventHotKeyPressed,
	}}
	var ref carbon.EventHandlerRef
	status, err := carbon.InstallEventHandler(target, getCarbonCallback(), spec, nil, &ref)
	if err != nil {
		return nil, err
	}
	if status != 0 {
		return nil, fmt.Errorf("hotkey: InstallEventHandler failed with OSStatus %d", status)
	}
	m := &Manager{
		signature:  signature,
		handlerRef: ref,
		hotkeys:    make(map[uint32]registeredHotKey),
	}
	mgrRegistryMu.Lock()
	mgrRegistry[signature] = m
	mgrRegistryMu.Unlock()
	return m, nil
}

// Register binds keyCode + modifiers (Carbon modifier masks such as
// [carbon.CmdKey], [carbon.ShiftKey]) to fn, returning an ID for [Manager.Unregister].
func (m *Manager) Register(keyCode, modifiers uint32, fn func()) (uint32, error) {
	if m == nil {
		return 0, errors.New("hotkey: nil manager")
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.closed {
		return 0, errors.New("hotkey: manager closed")
	}
	target, err := carbon.GetApplicationEventTarget()
	if err != nil {
		return 0, err
	}
	m.nextID++
	id := m.nextID
	var ref carbon.EventHotKeyRef
	status, err := carbon.RegisterEventHotKey(
		keyCode,
		modifiers,
		carbon.EventHotKeyID{Signature: m.signature, ID: id},
		target,
		0,
		&ref,
	)
	if err != nil {
		return 0, err
	}
	if status != 0 {
		return 0, fmt.Errorf("hotkey: RegisterEventHotKey failed with OSStatus %d", status)
	}
	m.hotkeys[id] = registeredHotKey{ref: ref, fn: fn}
	return id, nil
}

// Unregister removes a previously registered hotkey.
func (m *Manager) Unregister(id uint32) error {
	if m == nil {
		return nil
	}
	m.mu.Lock()
	rk, ok := m.hotkeys[id]
	if ok {
		delete(m.hotkeys, id)
	}
	m.mu.Unlock()
	if !ok {
		return nil
	}
	status, err := carbon.UnregisterEventHotKey(rk.ref)
	if err != nil {
		return err
	}
	if status != 0 {
		return fmt.Errorf("hotkey: UnregisterEventHotKey failed with OSStatus %d", status)
	}
	return nil
}

// Close unregisters all hotkeys and removes the Carbon event handler.
func (m *Manager) Close() error {
	if m == nil {
		return nil
	}
	m.mu.Lock()
	if m.closed {
		m.mu.Unlock()
		return nil
	}
	m.closed = true
	hks := m.hotkeys
	m.hotkeys = nil
	ref := m.handlerRef
	m.handlerRef = 0
	sig := m.signature
	m.mu.Unlock()

	mgrRegistryMu.Lock()
	if mgrRegistry[sig] == m {
		delete(mgrRegistry, sig)
	}
	mgrRegistryMu.Unlock()

	for _, rk := range hks {
		_, _ = carbon.UnregisterEventHotKey(rk.ref)
	}
	if ref != 0 {
		_, _ = carbon.RemoveEventHandler(ref)
	}
	return nil
}

// TranslateKey translates a virtual keyCode with Carbon modifier flags into
// its Unicode string using the current ASCII-capable keyboard layout and
// [coreservices.UCKeyTranslate].
func TranslateKey(keyCode uint16, modifiers uint32) (string, error) {
	src, err := carbon.TISCopyCurrentASCIICapableKeyboardLayoutInputSource()
	if err != nil || src == 0 {
		return "", fmt.Errorf("hotkey: get ASCII keyboard layout: %w", err)
	}
	u := uintptr(src)
	defer corefoundation.CFRelease(corefoundation.CFTypeRef(*(*unsafe.Pointer)(unsafe.Pointer(&u))))

	if carbon.KTISPropertyUnicodeKeyLayoutData == 0 {
		return "", carbon.ErrUnsupported
	}
	dataPtr, err := carbon.TISGetInputSourceProperty(src, carbon.KTISPropertyUnicodeKeyLayoutData)
	if err != nil || dataPtr == nil {
		return "", fmt.Errorf("hotkey: get UnicodeKeyLayoutData: %w", err)
	}
	layoutPtr := corefoundation.CFDataGetBytePtr(corefoundation.CFDataRef(uintptr(dataPtr)))
	if layoutPtr == nil {
		return "", errors.New("hotkey: empty UCKeyboardLayout data")
	}
	kbdType, err := carbon.LMGetKbdType()
	if err != nil {
		return "", err
	}
	var deadKeyState uint32
	var actualLen uint
	var chars [8]uint16
	status := coreservices.UCKeyTranslate(
		(*coreservices.UCKeyboardLayout)(unsafe.Pointer(layoutPtr)),
		keyCode,
		0, // kUCKeyActionDown
		(modifiers>>8)&0xff,
		uint32(kbdType),
		1, // kUCKeyTranslateNoDeadKeysBit
		&deadKeyState,
		uint(len(chars)),
		&actualLen,
		&chars[0],
	)
	if status != 0 {
		return "", fmt.Errorf("hotkey: UCKeyTranslate failed with OSStatus %d", status)
	}
	if actualLen == 0 {
		return "", nil
	}
	if actualLen > uint(len(chars)) {
		actualLen = uint(len(chars))
	}
	runes := make([]rune, actualLen)
	for i := range runes {
		runes[i] = rune(chars[i])
	}
	return string(runes), nil
}
