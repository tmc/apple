// Code generated from Apple documentation for powerlogcore. DO NOT EDIT.

package powerlogcore

import (
	"context"
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/internal/objcresult"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [PLNSNotificationOperatorComposition] class.
var (
	_PLNSNotificationOperatorCompositionClass     PLNSNotificationOperatorCompositionClass
	_PLNSNotificationOperatorCompositionClassOnce sync.Once
)

func getPLNSNotificationOperatorCompositionClass() PLNSNotificationOperatorCompositionClass {
	_PLNSNotificationOperatorCompositionClassOnce.Do(func() {
		_PLNSNotificationOperatorCompositionClass = PLNSNotificationOperatorCompositionClass{class: objc.GetClass("PLNSNotificationOperatorComposition")}
	})
	return _PLNSNotificationOperatorCompositionClass
}

// GetPLNSNotificationOperatorCompositionClass returns the class object for PLNSNotificationOperatorComposition.
func GetPLNSNotificationOperatorCompositionClass() PLNSNotificationOperatorCompositionClass {
	return getPLNSNotificationOperatorCompositionClass()
}

type PLNSNotificationOperatorCompositionClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (pc PLNSNotificationOperatorCompositionClass) Class() objc.Class {
	return pc.class
}

// Alloc allocates memory for a new instance of the class.
func (pc PLNSNotificationOperatorCompositionClass) Alloc() PLNSNotificationOperatorComposition {
	rv := objc.SendIfResponds[PLNSNotificationOperatorComposition](objc.ID(pc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [PLNSNotificationOperatorComposition.ListenForNotifications]
//   - [PLNSNotificationOperatorComposition.Notification]
//   - [PLNSNotificationOperatorComposition.NotificationName]
//   - [PLNSNotificationOperatorComposition.NotificationNames]
//   - [PLNSNotificationOperatorComposition.Operator]
//   - [PLNSNotificationOperatorComposition.SetOperator]
//   - [PLNSNotificationOperatorComposition.SetOperatorBlock]
//   - [PLNSNotificationOperatorComposition.WorkQueue]
//   - [PLNSNotificationOperatorComposition.SetWorkQueue]
//   - [PLNSNotificationOperatorComposition.InitWithOperatorForNotificationWithBlock]
//   - [PLNSNotificationOperatorComposition.InitWithOperatorForNotificationsWithBlock]
//   - [PLNSNotificationOperatorComposition.InitWithWorkQueueForNotificationWithBlock]
//   - [PLNSNotificationOperatorComposition.InitWithWorkQueueForNotificationsWithBlock]
type PLNSNotificationOperatorComposition struct {
	objectivec.Object
}

// PLNSNotificationOperatorCompositionFromID constructs a [PLNSNotificationOperatorComposition] from an objc.ID.
func PLNSNotificationOperatorCompositionFromID(id objc.ID) PLNSNotificationOperatorComposition {
	return PLNSNotificationOperatorComposition{objectivec.Object{ID: id}}
}

// Ensure PLNSNotificationOperatorComposition implements IPLNSNotificationOperatorComposition.
var _ IPLNSNotificationOperatorComposition = PLNSNotificationOperatorComposition{}

// An interface definition for the [PLNSNotificationOperatorComposition] class.
//
// # Methods
//
//   - [IPLNSNotificationOperatorComposition.ListenForNotifications]
//   - [IPLNSNotificationOperatorComposition.Notification]
//   - [IPLNSNotificationOperatorComposition.NotificationName]
//   - [IPLNSNotificationOperatorComposition.NotificationNames]
//   - [IPLNSNotificationOperatorComposition.Operator]
//   - [IPLNSNotificationOperatorComposition.SetOperator]
//   - [IPLNSNotificationOperatorComposition.SetOperatorBlock]
//   - [IPLNSNotificationOperatorComposition.WorkQueue]
//   - [IPLNSNotificationOperatorComposition.SetWorkQueue]
//   - [IPLNSNotificationOperatorComposition.InitWithOperatorForNotificationWithBlock]
//   - [IPLNSNotificationOperatorComposition.InitWithOperatorForNotificationsWithBlock]
//   - [IPLNSNotificationOperatorComposition.InitWithWorkQueueForNotificationWithBlock]
//   - [IPLNSNotificationOperatorComposition.InitWithWorkQueueForNotificationsWithBlock]
type IPLNSNotificationOperatorComposition interface {
	objectivec.IObject

	// Topic: Methods

	ListenForNotifications(notifications bool)
	Notification(notification objectivec.IObject)
	NotificationName() string
	NotificationNames() foundation.INSArray
	Operator() IPLOperator
	SetOperator(value IPLOperator)
	SetOperatorBlock(block VoidHandler)
	WorkQueue() objectivec.Object
	SetWorkQueue(value objectivec.Object)
	InitWithOperatorForNotificationWithBlock(operator objectivec.IObject, notification objectivec.IObject, block VoidHandler) PLNSNotificationOperatorComposition
	InitWithOperatorForNotificationsWithBlock(operator objectivec.IObject, notifications objectivec.IObject, block VoidHandler) PLNSNotificationOperatorComposition
	InitWithWorkQueueForNotificationWithBlock(queue objectivec.IObject, notification objectivec.IObject, block VoidHandler) PLNSNotificationOperatorComposition
	InitWithWorkQueueForNotificationsWithBlock(queue objectivec.IObject, notifications objectivec.IObject, block VoidHandler) PLNSNotificationOperatorComposition
}

// Init initializes the instance.
func (p PLNSNotificationOperatorComposition) Init() PLNSNotificationOperatorComposition {
	rv := objc.SendIfResponds[PLNSNotificationOperatorComposition](p.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (p PLNSNotificationOperatorComposition) Autorelease() PLNSNotificationOperatorComposition {
	rv := objc.SendIfResponds[PLNSNotificationOperatorComposition](p.ID, objc.Sel("autorelease"))
	return rv
}

// NewPLNSNotificationOperatorComposition creates a new PLNSNotificationOperatorComposition instance.
func NewPLNSNotificationOperatorComposition() PLNSNotificationOperatorComposition {
	class := getPLNSNotificationOperatorCompositionClass()
	rv := objc.SendIfResponds[PLNSNotificationOperatorComposition](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (p PLNSNotificationOperatorComposition) ListenForNotifications(notifications bool) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("listenForNotifications:"), notifications)
}
func (p PLNSNotificationOperatorComposition) Notification(notification objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("notification:"), notification)
}

var _plnsnotificationoperatorcomposition_setoperatorblock_p0_key byte

func (p PLNSNotificationOperatorComposition) SetOperatorBlock(block VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(block)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setOperatorBlock:"), _block0)
}
func (p PLNSNotificationOperatorComposition) InitWithOperatorForNotificationWithBlock(operator objectivec.IObject, notification objectivec.IObject, block VoidHandler) PLNSNotificationOperatorComposition {
	_block2, _cleanup2 := NewVoidBlock(block)
	defer _cleanup2()
	rv := objc.SendIfResponds[PLNSNotificationOperatorComposition](p.ID, objc.Sel("initWithOperator:forNotification:withBlock:"), operator, notification, _block2)
	return rv
}
func (p PLNSNotificationOperatorComposition) InitWithOperatorForNotificationsWithBlock(operator objectivec.IObject, notifications objectivec.IObject, block VoidHandler) PLNSNotificationOperatorComposition {
	_block2, _cleanup2 := NewVoidBlock(block)
	defer _cleanup2()
	rv := objc.SendIfResponds[PLNSNotificationOperatorComposition](p.ID, objc.Sel("initWithOperator:forNotifications:withBlock:"), operator, notifications, _block2)
	return rv
}
func (p PLNSNotificationOperatorComposition) InitWithWorkQueueForNotificationWithBlock(queue objectivec.IObject, notification objectivec.IObject, block VoidHandler) PLNSNotificationOperatorComposition {
	_block2, _cleanup2 := NewVoidBlock(block)
	defer _cleanup2()
	rv := objc.SendIfResponds[PLNSNotificationOperatorComposition](p.ID, objc.Sel("initWithWorkQueue:forNotification:withBlock:"), queue, notification, _block2)
	return rv
}
func (p PLNSNotificationOperatorComposition) InitWithWorkQueueForNotificationsWithBlock(queue objectivec.IObject, notifications objectivec.IObject, block VoidHandler) PLNSNotificationOperatorComposition {
	_block2, _cleanup2 := NewVoidBlock(block)
	defer _cleanup2()
	rv := objc.SendIfResponds[PLNSNotificationOperatorComposition](p.ID, objc.Sel("initWithWorkQueue:forNotifications:withBlock:"), queue, notifications, _block2)
	return rv
}

func (p PLNSNotificationOperatorComposition) NotificationName() string {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("notificationName"))
	return foundation.NSStringFromID(rv).String()
}
func (p PLNSNotificationOperatorComposition) NotificationNames() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("notificationNames"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (p PLNSNotificationOperatorComposition) Operator() IPLOperator {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("operator"))
	return PLOperatorFromID(objc.ID(rv))
}
func (p PLNSNotificationOperatorComposition) SetOperator(value IPLOperator) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setOperator:"), value)
}
func (p PLNSNotificationOperatorComposition) WorkQueue() objectivec.Object {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("workQueue"))
	return objectivec.ObjectFromID(objc.ID(rv))
}
func (p PLNSNotificationOperatorComposition) SetWorkQueue(value objectivec.Object) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setWorkQueue:"), value)
}

// SetOperatorBlockSync is a synchronous wrapper around [PLNSNotificationOperatorComposition.SetOperatorBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (p PLNSNotificationOperatorComposition) SetOperatorBlockSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	p.SetOperatorBlock(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}
