// Code generated from Apple documentation for skylight. DO NOT EDIT.

package skylight

import (
	"context"
	"sync"
	"unsafe"

	"github.com/tmc/apple/internal/objcresult"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SLSDisplayManager] class.
var (
	_SLSDisplayManagerClass     SLSDisplayManagerClass
	_SLSDisplayManagerClassOnce sync.Once
)

func getSLSDisplayManagerClass() SLSDisplayManagerClass {
	_SLSDisplayManagerClassOnce.Do(func() {
		_SLSDisplayManagerClass = SLSDisplayManagerClass{class: objc.GetClass("SLSDisplayManager")}
	})
	return _SLSDisplayManagerClass
}

// GetSLSDisplayManagerClass returns the class object for SLSDisplayManager.
func GetSLSDisplayManagerClass() SLSDisplayManagerClass {
	return getSLSDisplayManagerClass()
}

type SLSDisplayManagerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SLSDisplayManagerClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SLSDisplayManagerClass) Alloc() SLSDisplayManager {
	rv := objc.SendIfResponds[SLSDisplayManager](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SLSDisplayManager.Client]
//   - [SLSDisplayManager.SetClient]
//   - [SLSDisplayManager.Connected]
//   - [SLSDisplayManager.SetConnected]
//   - [SLSDisplayManager.DeliverPowerStateNotificationPayload]
//   - [SLSDisplayManager.DispatchPowerStateNotificationPayload]
//   - [SLSDisplayManager.Enabled]
//   - [SLSDisplayManager.SetEnabled]
//   - [SLSDisplayManager.IdleDisplays]
//   - [SLSDisplayManager.LastPowerStateNotification]
//   - [SLSDisplayManager.SetLastPowerStateNotification]
//   - [SLSDisplayManager.RegisterPowerStateNotificationRegistrationIDSendInitialStateQueueRefconNotificationOptionNotificationBlockNotificationPayloadBlock]
//   - [SLSDisplayManager.RegisteredNotifiers]
//   - [SLSDisplayManager.SetRegisteredNotifiers]
//   - [SLSDisplayManager.RunningInServer]
//   - [SLSDisplayManager.SetRunningInServer]
//   - [SLSDisplayManager.Semaphore]
//   - [SLSDisplayManager.SetSemaphore]
//   - [SLSDisplayManager.UnregisterPowerStateNotificationRegistrationIDNotificationOption]
//   - [SLSDisplayManager.InitWith]
type SLSDisplayManager struct {
	objectivec.Object
}

// SLSDisplayManagerFromID constructs a [SLSDisplayManager] from an objc.ID.
func SLSDisplayManagerFromID(id objc.ID) SLSDisplayManager {
	return SLSDisplayManager{objectivec.Object{ID: id}}
}

// Ensure SLSDisplayManager implements ISLSDisplayManager.
var _ ISLSDisplayManager = SLSDisplayManager{}

// An interface definition for the [SLSDisplayManager] class.
//
// # Methods
//
//   - [ISLSDisplayManager.Client]
//   - [ISLSDisplayManager.SetClient]
//   - [ISLSDisplayManager.Connected]
//   - [ISLSDisplayManager.SetConnected]
//   - [ISLSDisplayManager.DeliverPowerStateNotificationPayload]
//   - [ISLSDisplayManager.DispatchPowerStateNotificationPayload]
//   - [ISLSDisplayManager.Enabled]
//   - [ISLSDisplayManager.SetEnabled]
//   - [ISLSDisplayManager.IdleDisplays]
//   - [ISLSDisplayManager.LastPowerStateNotification]
//   - [ISLSDisplayManager.SetLastPowerStateNotification]
//   - [ISLSDisplayManager.RegisterPowerStateNotificationRegistrationIDSendInitialStateQueueRefconNotificationOptionNotificationBlockNotificationPayloadBlock]
//   - [ISLSDisplayManager.RegisteredNotifiers]
//   - [ISLSDisplayManager.SetRegisteredNotifiers]
//   - [ISLSDisplayManager.RunningInServer]
//   - [ISLSDisplayManager.SetRunningInServer]
//   - [ISLSDisplayManager.Semaphore]
//   - [ISLSDisplayManager.SetSemaphore]
//   - [ISLSDisplayManager.UnregisterPowerStateNotificationRegistrationIDNotificationOption]
//   - [ISLSDisplayManager.InitWith]
type ISLSDisplayManager interface {
	objectivec.IObject

	// Topic: Methods

	Client() ISLSGUIClient
	SetClient(value ISLSGUIClient)
	Connected() bool
	SetConnected(value bool)
	DeliverPowerStateNotificationPayload(notification byte, payload objectivec.IObject)
	DispatchPowerStateNotificationPayload(notification byte, payload objectivec.IObject)
	Enabled() bool
	SetEnabled(value bool)
	IdleDisplays(displays *objc.ID) bool
	LastPowerStateNotification() byte
	SetLastPowerStateNotification(value byte)
	RegisterPowerStateNotificationRegistrationIDSendInitialStateQueueRefconNotificationOptionNotificationBlockNotificationPayloadBlock(notification *objc.ID, id objectivec.IObject, state bool, queue objectivec.IObject, refcon uintptr, option uint32, block VoidHandler, block2 VoidHandler) bool
	RegisteredNotifiers() unsafe.Pointer
	SetRegisteredNotifiers(value unsafe.Pointer)
	RunningInServer() bool
	SetRunningInServer(value bool)
	Semaphore() objectivec.Object
	SetSemaphore(value objectivec.Object)
	UnregisterPowerStateNotificationRegistrationIDNotificationOption(notification *objc.ID, id objectivec.IObject, option uint32) bool
	InitWith(with *objc.ID) SLSDisplayManager
}

// Init initializes the instance.
func (s SLSDisplayManager) Init() SLSDisplayManager {
	rv := objc.SendIfResponds[SLSDisplayManager](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SLSDisplayManager) Autorelease() SLSDisplayManager {
	rv := objc.SendIfResponds[SLSDisplayManager](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSLSDisplayManager creates a new SLSDisplayManager instance.
func NewSLSDisplayManager() SLSDisplayManager {
	class := getSLSDisplayManagerClass()
	rv := objc.SendIfResponds[SLSDisplayManager](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewSLSDisplayManagerWith(with *objc.ID) SLSDisplayManager {
	instance := getSLSDisplayManagerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWith:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SLSDisplayManager{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWith:"), unsafe.Pointer(with))
	return SLSDisplayManagerFromID(rv)
}

func (s SLSDisplayManager) DeliverPowerStateNotificationPayload(notification byte, payload objectivec.IObject) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("deliverPowerStateNotification:payload:"), notification, payload)
}
func (s SLSDisplayManager) DispatchPowerStateNotificationPayload(notification byte, payload objectivec.IObject) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("dispatchPowerStateNotification:payload:"), notification, payload)
}
func (s SLSDisplayManager) IdleDisplays(displays *objc.ID) bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("idleDisplays:"), unsafe.Pointer(displays))
	return rv
}
func (s SLSDisplayManager) RegisterPowerStateNotificationRegistrationIDSendInitialStateQueueRefconNotificationOptionNotificationBlockNotificationPayloadBlock(notification *objc.ID, id objectivec.IObject, state bool, queue objectivec.IObject, refcon uintptr, option uint32, block VoidHandler, block2 VoidHandler) bool {
	_block6, _cleanup6 := NewVoidBlock(block)
	defer _cleanup6()
	_block7, _cleanup7 := NewVoidBlock(block2)
	defer _cleanup7()
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("registerPowerStateNotification:registrationID:sendInitialState:queue:refcon:notificationOption:notificationBlock:notificationPayloadBlock:"), notification, id, state, queue, refcon, option, _block6, _block7)
	return rv
}
func (s SLSDisplayManager) UnregisterPowerStateNotificationRegistrationIDNotificationOption(notification *objc.ID, id objectivec.IObject, option uint32) bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("unregisterPowerStateNotification:registrationID:notificationOption:"), unsafe.Pointer(notification), id, option)
	return rv
}
func (s SLSDisplayManager) InitWith(with *objc.ID) SLSDisplayManager {
	rv := objc.SendIfResponds[SLSDisplayManager](s.ID, objc.Sel("initWith:"), unsafe.Pointer(with))
	return rv
}

func (_SLSDisplayManagerClass SLSDisplayManagerClass) BroadcastPowerStateChangeEventPayload(event byte, payload objectivec.IObject) {
	objc.SendIfResponds[struct{}](objc.ID(_SLSDisplayManagerClass.class), objc.Sel("broadcastPowerStateChangeEvent:payload:"), event, payload)
}

func (s SLSDisplayManager) Client() ISLSGUIClient {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("client"))
	return SLSGUIClientFromID(objc.ID(rv))
}
func (s SLSDisplayManager) SetClient(value ISLSGUIClient) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setClient:"), value)
}
func (s SLSDisplayManager) Connected() bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("connected"))
	return rv
}
func (s SLSDisplayManager) SetConnected(value bool) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setConnected:"), value)
}
func (s SLSDisplayManager) Enabled() bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("enabled"))
	return rv
}
func (s SLSDisplayManager) SetEnabled(value bool) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setEnabled:"), value)
}
func (s SLSDisplayManager) LastPowerStateNotification() byte {
	rv := objc.SendIfResponds[byte](s.ID, objc.Sel("lastPowerStateNotification"))
	return rv
}
func (s SLSDisplayManager) SetLastPowerStateNotification(value byte) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setLastPowerStateNotification:"), value)
}
func (s SLSDisplayManager) RegisteredNotifiers() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](s.ID, objc.Sel("registeredNotifiers"))
	return rv
}
func (s SLSDisplayManager) SetRegisteredNotifiers(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setRegisteredNotifiers:"), value)
}
func (s SLSDisplayManager) RunningInServer() bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("runningInServer"))
	return rv
}
func (s SLSDisplayManager) SetRunningInServer(value bool) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setRunningInServer:"), value)
}
func (s SLSDisplayManager) Semaphore() objectivec.Object {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("semaphore"))
	return objectivec.ObjectFromID(objc.ID(rv))
}
func (s SLSDisplayManager) SetSemaphore(value objectivec.Object) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setSemaphore:"), value)
}

// RegisterPowerStateNotificationRegistrationIDSendInitialStateQueueRefconNotificationOptionNotificationBlockNotificationPayloadBlockSync is a synchronous wrapper around [SLSDisplayManager.RegisterPowerStateNotificationRegistrationIDSendInitialStateQueueRefconNotificationOptionNotificationBlockNotificationPayloadBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (s SLSDisplayManager) RegisterPowerStateNotificationRegistrationIDSendInitialStateQueueRefconNotificationOptionNotificationBlockNotificationPayloadBlockSync(ctx context.Context, notification *objc.ID, id objectivec.IObject, state bool, queue objectivec.IObject, refcon uintptr, option uint32, block VoidHandler) error {
	done := objcresult.New(func(*struct{}) {})
	s.RegisterPowerStateNotificationRegistrationIDSendInitialStateQueueRefconNotificationOptionNotificationBlockNotificationPayloadBlock(notification, id, state, queue, refcon, option, block, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}
