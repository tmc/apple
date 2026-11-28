// Code generated from Apple documentation for powerlogcore. DO NOT EDIT.

package powerlogcore

import (
	"context"
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [PLCFNotificationOperatorComposition] class.
var (
	_PLCFNotificationOperatorCompositionClass     PLCFNotificationOperatorCompositionClass
	_PLCFNotificationOperatorCompositionClassOnce sync.Once
)

func getPLCFNotificationOperatorCompositionClass() PLCFNotificationOperatorCompositionClass {
	_PLCFNotificationOperatorCompositionClassOnce.Do(func() {
		_PLCFNotificationOperatorCompositionClass = PLCFNotificationOperatorCompositionClass{class: objc.GetClass("PLCFNotificationOperatorComposition")}
	})
	return _PLCFNotificationOperatorCompositionClass
}

// GetPLCFNotificationOperatorCompositionClass returns the class object for PLCFNotificationOperatorComposition.
func GetPLCFNotificationOperatorCompositionClass() PLCFNotificationOperatorCompositionClass {
	return getPLCFNotificationOperatorCompositionClass()
}

type PLCFNotificationOperatorCompositionClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (pc PLCFNotificationOperatorCompositionClass) Class() objc.Class {
	return pc.class
}

// Alloc allocates memory for a new instance of the class.
func (pc PLCFNotificationOperatorCompositionClass) Alloc() PLCFNotificationOperatorComposition {
	rv := objc.SendIfResponds[PLCFNotificationOperatorComposition](objc.ID(pc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [PLCFNotificationOperatorComposition.IsStateRequired]
//   - [PLCFNotificationOperatorComposition.SetIsStateRequired]
//   - [PLCFNotificationOperatorComposition.ListenForNotifications]
//   - [PLCFNotificationOperatorComposition.ListeningForNotifications]
//   - [PLCFNotificationOperatorComposition.SetListeningForNotifications]
//   - [PLCFNotificationOperatorComposition.NotificationName]
//   - [PLCFNotificationOperatorComposition.SetNotificationName]
//   - [PLCFNotificationOperatorComposition.Operator]
//   - [PLCFNotificationOperatorComposition.SetOperator]
//   - [PLCFNotificationOperatorComposition.SetOperatorBlock]
//   - [PLCFNotificationOperatorComposition.StateToken]
//   - [PLCFNotificationOperatorComposition.SetStateToken]
//   - [PLCFNotificationOperatorComposition.WorkQueue]
//   - [PLCFNotificationOperatorComposition.SetWorkQueue]
//   - [PLCFNotificationOperatorComposition.InitWithOperatorForNotificationRequireStateWithBlock]
//   - [PLCFNotificationOperatorComposition.InitWithWorkQueueForNotificationRequireStateWithBlock]
type PLCFNotificationOperatorComposition struct {
	objectivec.Object
}

// PLCFNotificationOperatorCompositionFromID constructs a [PLCFNotificationOperatorComposition] from an objc.ID.
func PLCFNotificationOperatorCompositionFromID(id objc.ID) PLCFNotificationOperatorComposition {
	return PLCFNotificationOperatorComposition{objectivec.Object{ID: id}}
}

// Ensure PLCFNotificationOperatorComposition implements IPLCFNotificationOperatorComposition.
var _ IPLCFNotificationOperatorComposition = PLCFNotificationOperatorComposition{}

// An interface definition for the [PLCFNotificationOperatorComposition] class.
//
// # Methods
//
//   - [IPLCFNotificationOperatorComposition.IsStateRequired]
//   - [IPLCFNotificationOperatorComposition.SetIsStateRequired]
//   - [IPLCFNotificationOperatorComposition.ListenForNotifications]
//   - [IPLCFNotificationOperatorComposition.ListeningForNotifications]
//   - [IPLCFNotificationOperatorComposition.SetListeningForNotifications]
//   - [IPLCFNotificationOperatorComposition.NotificationName]
//   - [IPLCFNotificationOperatorComposition.SetNotificationName]
//   - [IPLCFNotificationOperatorComposition.Operator]
//   - [IPLCFNotificationOperatorComposition.SetOperator]
//   - [IPLCFNotificationOperatorComposition.SetOperatorBlock]
//   - [IPLCFNotificationOperatorComposition.StateToken]
//   - [IPLCFNotificationOperatorComposition.SetStateToken]
//   - [IPLCFNotificationOperatorComposition.WorkQueue]
//   - [IPLCFNotificationOperatorComposition.SetWorkQueue]
//   - [IPLCFNotificationOperatorComposition.InitWithOperatorForNotificationRequireStateWithBlock]
//   - [IPLCFNotificationOperatorComposition.InitWithWorkQueueForNotificationRequireStateWithBlock]
type IPLCFNotificationOperatorComposition interface {
	objectivec.IObject

	// Topic: Methods

	IsStateRequired() bool
	SetIsStateRequired(value bool)
	ListenForNotifications(notifications bool) bool
	ListeningForNotifications() bool
	SetListeningForNotifications(value bool)
	NotificationName() string
	SetNotificationName(value string)
	Operator() IPLOperator
	SetOperator(value IPLOperator)
	SetOperatorBlock(block VoidHandler)
	StateToken() int32
	SetStateToken(value int32)
	WorkQueue() objectivec.Object
	SetWorkQueue(value objectivec.Object)
	InitWithOperatorForNotificationRequireStateWithBlock(operator objectivec.IObject, notification objectivec.IObject, state bool, block VoidHandler) PLCFNotificationOperatorComposition
	InitWithWorkQueueForNotificationRequireStateWithBlock(queue objectivec.IObject, notification objectivec.IObject, state bool, block VoidHandler) PLCFNotificationOperatorComposition
}

// Init initializes the instance.
func (p PLCFNotificationOperatorComposition) Init() PLCFNotificationOperatorComposition {
	rv := objc.SendIfResponds[PLCFNotificationOperatorComposition](p.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (p PLCFNotificationOperatorComposition) Autorelease() PLCFNotificationOperatorComposition {
	rv := objc.SendIfResponds[PLCFNotificationOperatorComposition](p.ID, objc.Sel("autorelease"))
	return rv
}

// NewPLCFNotificationOperatorComposition creates a new PLCFNotificationOperatorComposition instance.
func NewPLCFNotificationOperatorComposition() PLCFNotificationOperatorComposition {
	class := getPLCFNotificationOperatorCompositionClass()
	rv := objc.SendIfResponds[PLCFNotificationOperatorComposition](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (p PLCFNotificationOperatorComposition) ListenForNotifications(notifications bool) bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("listenForNotifications:"), notifications)
	return rv
}

var _plcfnotificationoperatorcomposition_setoperatorblock_p0_key byte

func (p PLCFNotificationOperatorComposition) SetOperatorBlock(block VoidHandler) {
	_block0, _ := NewVoidBlock(block)
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setOperatorBlock:"), _block0)
}
func (p PLCFNotificationOperatorComposition) InitWithOperatorForNotificationRequireStateWithBlock(operator objectivec.IObject, notification objectivec.IObject, state bool, block VoidHandler) PLCFNotificationOperatorComposition {
	_block3, _ := NewVoidBlock(block)
	rv := objc.SendIfResponds[PLCFNotificationOperatorComposition](p.ID, objc.Sel("initWithOperator:forNotification:requireState:withBlock:"), operator, notification, state, _block3)
	return rv
}
func (p PLCFNotificationOperatorComposition) InitWithWorkQueueForNotificationRequireStateWithBlock(queue objectivec.IObject, notification objectivec.IObject, state bool, block VoidHandler) PLCFNotificationOperatorComposition {
	_block3, _ := NewVoidBlock(block)
	rv := objc.SendIfResponds[PLCFNotificationOperatorComposition](p.ID, objc.Sel("initWithWorkQueue:forNotification:requireState:withBlock:"), queue, notification, state, _block3)
	return rv
}

func (p PLCFNotificationOperatorComposition) IsStateRequired() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("isStateRequired"))
	return rv
}
func (p PLCFNotificationOperatorComposition) SetIsStateRequired(value bool) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setIsStateRequired:"), value)
}
func (p PLCFNotificationOperatorComposition) ListeningForNotifications() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("listeningForNotifications"))
	return rv
}
func (p PLCFNotificationOperatorComposition) SetListeningForNotifications(value bool) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setListeningForNotifications:"), value)
}
func (p PLCFNotificationOperatorComposition) NotificationName() string {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("notificationName"))
	return foundation.NSStringFromID(rv).String()
}
func (p PLCFNotificationOperatorComposition) SetNotificationName(value string) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setNotificationName:"), objc.String(value))
}
func (p PLCFNotificationOperatorComposition) Operator() IPLOperator {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("operator"))
	return PLOperatorFromID(objc.ID(rv))
}
func (p PLCFNotificationOperatorComposition) SetOperator(value IPLOperator) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setOperator:"), value)
}
func (p PLCFNotificationOperatorComposition) StateToken() int32 {
	rv := objc.SendIfResponds[int32](p.ID, objc.Sel("stateToken"))
	return rv
}
func (p PLCFNotificationOperatorComposition) SetStateToken(value int32) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setStateToken:"), value)
}
func (p PLCFNotificationOperatorComposition) WorkQueue() objectivec.Object {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("workQueue"))
	return objectivec.ObjectFromID(objc.ID(rv))
}
func (p PLCFNotificationOperatorComposition) SetWorkQueue(value objectivec.Object) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setWorkQueue:"), value)
}

// SetOperatorBlockSync is a synchronous wrapper around [PLCFNotificationOperatorComposition.SetOperatorBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (p PLCFNotificationOperatorComposition) SetOperatorBlockSync(ctx context.Context) error {
	done := make(chan struct{}, 1)
	p.SetOperatorBlock(func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// InitWithOperatorForNotificationRequireStateWithBlockSync is a synchronous wrapper around [PLCFNotificationOperatorComposition.InitWithOperatorForNotificationRequireStateWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (p PLCFNotificationOperatorComposition) InitWithOperatorForNotificationRequireStateWithBlockSync(ctx context.Context, operator objectivec.IObject, notification objectivec.IObject, state bool) error {
	done := make(chan struct{}, 1)
	p.InitWithOperatorForNotificationRequireStateWithBlock(operator, notification, state, func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// InitWithWorkQueueForNotificationRequireStateWithBlockSync is a synchronous wrapper around [PLCFNotificationOperatorComposition.InitWithWorkQueueForNotificationRequireStateWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (p PLCFNotificationOperatorComposition) InitWithWorkQueueForNotificationRequireStateWithBlockSync(ctx context.Context, queue objectivec.IObject, notification objectivec.IObject, state bool) error {
	done := make(chan struct{}, 1)
	p.InitWithWorkQueueForNotificationRequireStateWithBlock(queue, notification, state, func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
