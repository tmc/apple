// Code generated from Apple documentation for skylight. DO NOT EDIT.

package skylight

import (
	"context"
	"sync"

	"github.com/tmc/apple/internal/objcresult"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [CPXRemoteViewEventManager] class.
var (
	_CPXRemoteViewEventManagerClass     CPXRemoteViewEventManagerClass
	_CPXRemoteViewEventManagerClassOnce sync.Once
)

func getCPXRemoteViewEventManagerClass() CPXRemoteViewEventManagerClass {
	_CPXRemoteViewEventManagerClassOnce.Do(func() {
		_CPXRemoteViewEventManagerClass = CPXRemoteViewEventManagerClass{class: objc.GetClass("CPXRemoteViewEventManager")}
	})
	return _CPXRemoteViewEventManagerClass
}

// GetCPXRemoteViewEventManagerClass returns the class object for CPXRemoteViewEventManager.
func GetCPXRemoteViewEventManagerClass() CPXRemoteViewEventManagerClass {
	return getCPXRemoteViewEventManagerClass()
}

type CPXRemoteViewEventManagerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc CPXRemoteViewEventManagerClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc CPXRemoteViewEventManagerClass) Alloc() CPXRemoteViewEventManager {
	rv := objc.SendIfResponds[CPXRemoteViewEventManager](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [CPXRemoteViewEventManager.ClientCount]
//   - [CPXRemoteViewEventManager.DidReceiveConnectionConfig]
//   - [CPXRemoteViewEventManager.InvalidateConnections]
//   - [CPXRemoteViewEventManager.PassEventUpstreamToHostFullDispatchReply]
//   - [CPXRemoteViewEventManager.PidForCurrentConnection]
//   - [CPXRemoteViewEventManager.SendEventToHostPidFullDispatchReply]
//   - [CPXRemoteViewEventManager.InitWithDeliveryManager]
type CPXRemoteViewEventManager struct {
	objectivec.Object
}

// CPXRemoteViewEventManagerFromID constructs a [CPXRemoteViewEventManager] from an objc.ID.
func CPXRemoteViewEventManagerFromID(id objc.ID) CPXRemoteViewEventManager {
	return CPXRemoteViewEventManager{objectivec.Object{ID: id}}
}

// Ensure CPXRemoteViewEventManager implements ICPXRemoteViewEventManager.
var _ ICPXRemoteViewEventManager = CPXRemoteViewEventManager{}

// An interface definition for the [CPXRemoteViewEventManager] class.
//
// # Methods
//
//   - [ICPXRemoteViewEventManager.ClientCount]
//   - [ICPXRemoteViewEventManager.DidReceiveConnectionConfig]
//   - [ICPXRemoteViewEventManager.InvalidateConnections]
//   - [ICPXRemoteViewEventManager.PassEventUpstreamToHostFullDispatchReply]
//   - [ICPXRemoteViewEventManager.PidForCurrentConnection]
//   - [ICPXRemoteViewEventManager.SendEventToHostPidFullDispatchReply]
//   - [ICPXRemoteViewEventManager.InitWithDeliveryManager]
type ICPXRemoteViewEventManager interface {
	objectivec.IObject

	// Topic: Methods

	ClientCount() uint64
	DidReceiveConnectionConfig(connection objectivec.IObject, config objectivec.IObject)
	InvalidateConnections()
	PassEventUpstreamToHostFullDispatchReply(host objectivec.IObject, dispatch objectivec.IObject, reply VoidHandler)
	PidForCurrentConnection() int32
	SendEventToHostPidFullDispatchReply(event *CGEvent, pid int32, dispatch objectivec.IObject, reply VoidHandler)
	InitWithDeliveryManager(manager objectivec.IObject) CPXRemoteViewEventManager
}

// Init initializes the instance.
func (c CPXRemoteViewEventManager) Init() CPXRemoteViewEventManager {
	rv := objc.SendIfResponds[CPXRemoteViewEventManager](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c CPXRemoteViewEventManager) Autorelease() CPXRemoteViewEventManager {
	rv := objc.SendIfResponds[CPXRemoteViewEventManager](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewCPXRemoteViewEventManager creates a new CPXRemoteViewEventManager instance.
func NewCPXRemoteViewEventManager() CPXRemoteViewEventManager {
	class := getCPXRemoteViewEventManagerClass()
	rv := objc.SendIfResponds[CPXRemoteViewEventManager](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewCPXRemoteViewEventManagerWithDeliveryManager(manager objectivec.IObject) CPXRemoteViewEventManager {
	instance := getCPXRemoteViewEventManagerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithDeliveryManager:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return CPXRemoteViewEventManager{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDeliveryManager:"), manager)
	return CPXRemoteViewEventManagerFromID(rv)
}

func (c CPXRemoteViewEventManager) ClientCount() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("clientCount"))
	return rv
}
func (c CPXRemoteViewEventManager) DidReceiveConnectionConfig(connection objectivec.IObject, config objectivec.IObject) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("didReceiveConnection:config:"), connection, config)
}
func (c CPXRemoteViewEventManager) InvalidateConnections() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("invalidateConnections"))
}
func (c CPXRemoteViewEventManager) PassEventUpstreamToHostFullDispatchReply(host objectivec.IObject, dispatch objectivec.IObject, reply VoidHandler) {
	_block2, _cleanup2 := NewVoidBlock(reply)
	defer _cleanup2()
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("passEventUpstreamToHost:fullDispatch:reply:"), host, dispatch, _block2)
}
func (c CPXRemoteViewEventManager) PidForCurrentConnection() int32 {
	rv := objc.SendIfResponds[int32](c.ID, objc.Sel("pidForCurrentConnection"))
	return rv
}
func (c CPXRemoteViewEventManager) SendEventToHostPidFullDispatchReply(event *CGEvent, pid int32, dispatch objectivec.IObject, reply VoidHandler) {
	_block3, _cleanup3 := NewVoidBlock(reply)
	defer _cleanup3()
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("sendEvent:toHostPid:fullDispatch:reply:"), event, pid, dispatch, _block3)
}
func (c CPXRemoteViewEventManager) InitWithDeliveryManager(manager objectivec.IObject) CPXRemoteViewEventManager {
	rv := objc.SendIfResponds[CPXRemoteViewEventManager](c.ID, objc.Sel("initWithDeliveryManager:"), manager)
	return rv
}

// PassEventUpstreamToHostFullDispatchReplySync is a synchronous wrapper around [CPXRemoteViewEventManager.PassEventUpstreamToHostFullDispatchReply].
// It blocks until the completion handler fires or the context is cancelled.
func (c CPXRemoteViewEventManager) PassEventUpstreamToHostFullDispatchReplySync(ctx context.Context, host objectivec.IObject, dispatch objectivec.IObject) error {
	done := objcresult.New(func(*struct{}) {})
	c.PassEventUpstreamToHostFullDispatchReply(host, dispatch, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// SendEventToHostPidFullDispatchReplySync is a synchronous wrapper around [CPXRemoteViewEventManager.SendEventToHostPidFullDispatchReply].
// It blocks until the completion handler fires or the context is cancelled.
func (c CPXRemoteViewEventManager) SendEventToHostPidFullDispatchReplySync(ctx context.Context, event *CGEvent, pid int32, dispatch objectivec.IObject) error {
	done := objcresult.New(func(*struct{}) {})
	c.SendEventToHostPidFullDispatchReply(event, pid, dispatch, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}
