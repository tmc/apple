// Code generated from Apple documentation for skylight. DO NOT EDIT.

package skylight

import (
	"context"
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/internal/objcresult"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SLSDisplayControlClient] class.
var (
	_SLSDisplayControlClientClass     SLSDisplayControlClientClass
	_SLSDisplayControlClientClassOnce sync.Once
)

func getSLSDisplayControlClientClass() SLSDisplayControlClientClass {
	_SLSDisplayControlClientClassOnce.Do(func() {
		_SLSDisplayControlClientClass = SLSDisplayControlClientClass{class: objc.GetClass("SLSDisplayControlClient")}
	})
	return _SLSDisplayControlClientClass
}

// GetSLSDisplayControlClientClass returns the class object for SLSDisplayControlClient.
func GetSLSDisplayControlClientClass() SLSDisplayControlClientClass {
	return getSLSDisplayControlClientClass()
}

type SLSDisplayControlClientClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SLSDisplayControlClientClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SLSDisplayControlClientClass) Alloc() SLSDisplayControlClient {
	rv := objc.SendIfResponds[SLSDisplayControlClient](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SLSDisplayControlClient.AddNotificationTypeTo]
//   - [SLSDisplayControlClient.AddPayloadOfTypeTo]
//   - [SLSDisplayControlClient.AddUUIDTo]
//   - [SLSDisplayControlClient.CfStringToCStringPtr]
//   - [SLSDisplayControlClient.Configured]
//   - [SLSDisplayControlClient.SetConfigured]
//   - [SLSDisplayControlClient.CreateNSErrorWithCGError]
//   - [SLSDisplayControlClient.DecodeNotificationNotifyTypeUuidPayloadTypePayload]
//   - [SLSDisplayControlClient.Enabled]
//   - [SLSDisplayControlClient.SetEnabled]
//   - [SLSDisplayControlClient.EncodeCommandWithUUIDPayloadTypePayload]
//   - [SLSDisplayControlClient.IsTypeOfClassAClassError]
//   - [SLSDisplayControlClient.PayloadTypeToCFType]
//   - [SLSDisplayControlClient.RegisterClientPortNotifyQueueNotificationTypeNotificationBlock]
//   - [SLSDisplayControlClient.RegisterDaemonClientWithAutoreconnectErrorNotifyQueueNotificationTypeNotificationBlock]
//   - [SLSDisplayControlClient.RegisterGUIClientConnectionPortErrorNotifyQueueNotificationTypeNotificationBlock]
//   - [SLSDisplayControlClient.Semaphore]
//   - [SLSDisplayControlClient.SetSemaphore]
//   - [SLSDisplayControlClient.SemaphoreSignal]
//   - [SLSDisplayControlClient.SemaphoreWait]
//   - [SLSDisplayControlClient.SetNotification]
//   - [SLSDisplayControlClient.TerminateConnection]
//   - [SLSDisplayControlClient.XpcEventToNotification]
//   - [SLSDisplayControlClient.DebugDescription]
//   - [SLSDisplayControlClient.Description]
//   - [SLSDisplayControlClient.Hash]
//   - [SLSDisplayControlClient.Superclass]
type SLSDisplayControlClient struct {
	objectivec.Object
}

// SLSDisplayControlClientFromID constructs a [SLSDisplayControlClient] from an objc.ID.
func SLSDisplayControlClientFromID(id objc.ID) SLSDisplayControlClient {
	return SLSDisplayControlClient{objectivec.Object{ID: id}}
}

// Ensure SLSDisplayControlClient implements ISLSDisplayControlClient.
var _ ISLSDisplayControlClient = SLSDisplayControlClient{}

// An interface definition for the [SLSDisplayControlClient] class.
//
// # Methods
//
//   - [ISLSDisplayControlClient.AddNotificationTypeTo]
//   - [ISLSDisplayControlClient.AddPayloadOfTypeTo]
//   - [ISLSDisplayControlClient.AddUUIDTo]
//   - [ISLSDisplayControlClient.CfStringToCStringPtr]
//   - [ISLSDisplayControlClient.Configured]
//   - [ISLSDisplayControlClient.SetConfigured]
//   - [ISLSDisplayControlClient.CreateNSErrorWithCGError]
//   - [ISLSDisplayControlClient.DecodeNotificationNotifyTypeUuidPayloadTypePayload]
//   - [ISLSDisplayControlClient.Enabled]
//   - [ISLSDisplayControlClient.SetEnabled]
//   - [ISLSDisplayControlClient.EncodeCommandWithUUIDPayloadTypePayload]
//   - [ISLSDisplayControlClient.IsTypeOfClassAClassError]
//   - [ISLSDisplayControlClient.PayloadTypeToCFType]
//   - [ISLSDisplayControlClient.RegisterClientPortNotifyQueueNotificationTypeNotificationBlock]
//   - [ISLSDisplayControlClient.RegisterDaemonClientWithAutoreconnectErrorNotifyQueueNotificationTypeNotificationBlock]
//   - [ISLSDisplayControlClient.RegisterGUIClientConnectionPortErrorNotifyQueueNotificationTypeNotificationBlock]
//   - [ISLSDisplayControlClient.Semaphore]
//   - [ISLSDisplayControlClient.SetSemaphore]
//   - [ISLSDisplayControlClient.SemaphoreSignal]
//   - [ISLSDisplayControlClient.SemaphoreWait]
//   - [ISLSDisplayControlClient.SetNotification]
//   - [ISLSDisplayControlClient.TerminateConnection]
//   - [ISLSDisplayControlClient.XpcEventToNotification]
//   - [ISLSDisplayControlClient.DebugDescription]
//   - [ISLSDisplayControlClient.Description]
//   - [ISLSDisplayControlClient.Hash]
//   - [ISLSDisplayControlClient.Superclass]
type ISLSDisplayControlClient interface {
	objectivec.IObject

	// Topic: Methods

	AddNotificationTypeTo(type_ uint64, to objectivec.IObject)
	AddPayloadOfTypeTo(payload objectivec.IObject, type_ uint64, to objectivec.IObject)
	AddUUIDTo(uuid uint64, to objectivec.IObject)
	CfStringToCStringPtr(ptr objectivec.IObject) string
	Configured() bool
	SetConfigured(value bool)
	CreateNSErrorWithCGError(nSError *objc.ID, cGError int64)
	DecodeNotificationNotifyTypeUuidPayloadTypePayload(notification objectivec.IObject, type_ *uint64, uuid *uint64, type_2 *uint64, payload *objc.ID)
	Enabled() bool
	SetEnabled(value bool)
	EncodeCommandWithUUIDPayloadTypePayload(command uint64, uuid *uint64, type_ uint64, payload objectivec.IObject) objectivec.IObject
	IsTypeOfClassAClassError(class objectivec.IObject, class2 objc.Class) (int, bool)
	PayloadTypeToCFType(cFType uint64) uint64
	RegisterClientPortNotifyQueueNotificationTypeNotificationBlock(client *objc.ID, port uint32, queue objectivec.IObject, type_ uint64, block VoidHandler)
	RegisterDaemonClientWithAutoreconnectErrorNotifyQueueNotificationTypeNotificationBlock(client objectivec.IObject, autoreconnect bool, error_ *objc.ID, queue objectivec.IObject, type_ uint64, block VoidHandler) objectivec.IObject
	RegisterGUIClientConnectionPortErrorNotifyQueueNotificationTypeNotificationBlock(gUIClient objectivec.IObject, port uint32, error_ *objc.ID, queue objectivec.IObject, type_ uint64, block VoidHandler) objectivec.IObject
	Semaphore() objectivec.Object
	SetSemaphore(value objectivec.Object)
	SemaphoreSignal()
	SemaphoreWait(wait byte) int32
	SetNotification(notification VoidHandler)
	TerminateConnection()
	XpcEventToNotification(notification objectivec.IObject) objectivec.IObject
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (s SLSDisplayControlClient) Init() SLSDisplayControlClient {
	rv := objc.SendIfResponds[SLSDisplayControlClient](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SLSDisplayControlClient) Autorelease() SLSDisplayControlClient {
	rv := objc.SendIfResponds[SLSDisplayControlClient](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSLSDisplayControlClient creates a new SLSDisplayControlClient instance.
func NewSLSDisplayControlClient() SLSDisplayControlClient {
	class := getSLSDisplayControlClientClass()
	rv := objc.SendIfResponds[SLSDisplayControlClient](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (s SLSDisplayControlClient) AddNotificationTypeTo(type_ uint64, to objectivec.IObject) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("addNotificationType:to:"), type_, to)
}
func (s SLSDisplayControlClient) AddPayloadOfTypeTo(payload objectivec.IObject, type_ uint64, to objectivec.IObject) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("addPayload:ofType:to:"), payload, type_, to)
}
func (s SLSDisplayControlClient) AddUUIDTo(uuid uint64, to objectivec.IObject) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("addUUID:to:"), uuid, to)
}
func (s SLSDisplayControlClient) CfStringToCStringPtr(ptr objectivec.IObject) string {
	rv := objc.SendIfResponds[*byte](s.ID, objc.Sel("cfStringToCStringPtr:"), ptr)
	return objc.GoString(rv)
}
func (s SLSDisplayControlClient) CreateNSErrorWithCGError(nSError *objc.ID, cGError int64) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("createNSError:withCGError:"), unsafe.Pointer(nSError), cGError)
}
func (s SLSDisplayControlClient) DecodeNotificationNotifyTypeUuidPayloadTypePayload(notification objectivec.IObject, type_ *uint64, uuid *uint64, type_2 *uint64, payload *objc.ID) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("decodeNotification:notifyType:uuid:payloadType:payload:"), notification, unsafe.Pointer(type_), unsafe.Pointer(uuid), unsafe.Pointer(type_2), unsafe.Pointer(payload))
}
func (s SLSDisplayControlClient) EncodeCommandWithUUIDPayloadTypePayload(command uint64, uuid *uint64, type_ uint64, payload objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("encodeCommand:withUUID:payloadType:payload:"), command, unsafe.Pointer(uuid), type_, payload)
	return objectivec.Object{ID: rv}
}
func (s SLSDisplayControlClient) IsTypeOfClassAClassError(class objectivec.IObject, class2 objc.Class) (int, bool) {
	var error_ int
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("isTypeOfClass:aClass:error:"), class, class2, unsafe.Pointer(&error_))
	return error_, rv
}
func (s SLSDisplayControlClient) PayloadTypeToCFType(cFType uint64) uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("payloadTypeToCFType:"), cFType)
	return rv
}
func (s SLSDisplayControlClient) RegisterClientPortNotifyQueueNotificationTypeNotificationBlock(client *objc.ID, port uint32, queue objectivec.IObject, type_ uint64, block VoidHandler) {
	_block4, _cleanup4 := NewVoidBlock(block)
	defer _cleanup4()
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("registerClient:port:notifyQueue:notificationType:notificationBlock:"), client, port, queue, type_, _block4)
}
func (s SLSDisplayControlClient) RegisterDaemonClientWithAutoreconnectErrorNotifyQueueNotificationTypeNotificationBlock(client objectivec.IObject, autoreconnect bool, error_ *objc.ID, queue objectivec.IObject, type_ uint64, block VoidHandler) objectivec.IObject {
	_block5, _cleanup5 := NewVoidBlock(block)
	defer _cleanup5()
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("registerDaemonClient:withAutoreconnect:error:notifyQueue:notificationType:notificationBlock:"), client, autoreconnect, error_, queue, type_, _block5)
	return objectivec.Object{ID: rv}
}
func (s SLSDisplayControlClient) RegisterGUIClientConnectionPortErrorNotifyQueueNotificationTypeNotificationBlock(gUIClient objectivec.IObject, port uint32, error_ *objc.ID, queue objectivec.IObject, type_ uint64, block VoidHandler) objectivec.IObject {
	_block5, _cleanup5 := NewVoidBlock(block)
	defer _cleanup5()
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("registerGUIClient:connectionPort:error:notifyQueue:notificationType:notificationBlock:"), gUIClient, port, error_, queue, type_, _block5)
	return objectivec.Object{ID: rv}
}
func (s SLSDisplayControlClient) SemaphoreSignal() {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("semaphoreSignal"))
}
func (s SLSDisplayControlClient) SemaphoreWait(wait byte) int32 {
	rv := objc.SendIfResponds[int32](s.ID, objc.Sel("semaphoreWait:"), wait)
	return rv
}
func (s SLSDisplayControlClient) SetNotification(notification VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(notification)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setNotification:"), _block0)
}
func (s SLSDisplayControlClient) TerminateConnection() {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("terminateConnection"))
}
func (s SLSDisplayControlClient) XpcEventToNotification(notification objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("xpcEventToNotification:"), notification)
	return objectivec.Object{ID: rv}
}

func (s SLSDisplayControlClient) Configured() bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("configured"))
	return rv
}
func (s SLSDisplayControlClient) SetConfigured(value bool) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setConfigured:"), value)
}
func (s SLSDisplayControlClient) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (s SLSDisplayControlClient) Description() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (s SLSDisplayControlClient) Enabled() bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("enabled"))
	return rv
}
func (s SLSDisplayControlClient) SetEnabled(value bool) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setEnabled:"), value)
}
func (s SLSDisplayControlClient) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("hash"))
	return rv
}
func (s SLSDisplayControlClient) Semaphore() objectivec.Object {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("semaphore"))
	return objectivec.ObjectFromID(objc.ID(rv))
}
func (s SLSDisplayControlClient) SetSemaphore(value objectivec.Object) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setSemaphore:"), value)
}
func (s SLSDisplayControlClient) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](s.ID, objc.Sel("superclass"))
	return rv
}

// RegisterClientPortNotifyQueueNotificationTypeNotificationBlockSync is a synchronous wrapper around [SLSDisplayControlClient.RegisterClientPortNotifyQueueNotificationTypeNotificationBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (s SLSDisplayControlClient) RegisterClientPortNotifyQueueNotificationTypeNotificationBlockSync(ctx context.Context, client *objc.ID, port uint32, queue objectivec.IObject, type_ uint64) error {
	done := objcresult.New(func(*struct{}) {})
	s.RegisterClientPortNotifyQueueNotificationTypeNotificationBlock(client, port, queue, type_, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// RegisterDaemonClientWithAutoreconnectErrorNotifyQueueNotificationTypeNotificationBlockSync is a synchronous wrapper around [SLSDisplayControlClient.RegisterDaemonClientWithAutoreconnectErrorNotifyQueueNotificationTypeNotificationBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (s SLSDisplayControlClient) RegisterDaemonClientWithAutoreconnectErrorNotifyQueueNotificationTypeNotificationBlockSync(ctx context.Context, client objectivec.IObject, autoreconnect bool, error_ *objc.ID, queue objectivec.IObject, type_ uint64) error {
	done := objcresult.New(func(*struct{}) {})
	s.RegisterDaemonClientWithAutoreconnectErrorNotifyQueueNotificationTypeNotificationBlock(client, autoreconnect, error_, queue, type_, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// RegisterGUIClientConnectionPortErrorNotifyQueueNotificationTypeNotificationBlockSync is a synchronous wrapper around [SLSDisplayControlClient.RegisterGUIClientConnectionPortErrorNotifyQueueNotificationTypeNotificationBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (s SLSDisplayControlClient) RegisterGUIClientConnectionPortErrorNotifyQueueNotificationTypeNotificationBlockSync(ctx context.Context, gUIClient objectivec.IObject, port uint32, error_ *objc.ID, queue objectivec.IObject, type_ uint64) error {
	done := objcresult.New(func(*struct{}) {})
	s.RegisterGUIClientConnectionPortErrorNotifyQueueNotificationTypeNotificationBlock(gUIClient, port, error_, queue, type_, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// SetNotificationSync is a synchronous wrapper around [SLSDisplayControlClient.SetNotification].
// It blocks until the completion handler fires or the context is cancelled.
func (s SLSDisplayControlClient) SetNotificationSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	s.SetNotification(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}
