// Code generated from Apple documentation for powerlogcore. DO NOT EDIT.

package powerlogcore

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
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
//   - [PLNSNotificationOperatorComposition.Dealloc]
//   - [PLNSNotificationOperatorComposition.InitWithWorkQueueForNotificationsWithBlock]
//   - [PLNSNotificationOperatorComposition.InitWithWorkQueueForNotificationWithBlock]
//   - [PLNSNotificationOperatorComposition.InitWithOperatorForNotificationWithBlock]
//   - [PLNSNotificationOperatorComposition.InitWithOperatorForNotificationsWithBlock]
//   - [PLNSNotificationOperatorComposition.Operator]
//   - [PLNSNotificationOperatorComposition.SetOperator]
//   - [PLNSNotificationOperatorComposition.WorkQueue]
//   - [PLNSNotificationOperatorComposition.SetWorkQueue]
//   - [PLNSNotificationOperatorComposition.NotificationNames]
//   - [PLNSNotificationOperatorComposition.NotificationName]
//   - [PLNSNotificationOperatorComposition.OperatorBlock]
//   - [PLNSNotificationOperatorComposition.SetOperatorBlock]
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
//   - [IPLNSNotificationOperatorComposition.Dealloc]
//   - [IPLNSNotificationOperatorComposition.InitWithWorkQueueForNotificationsWithBlock]
//   - [IPLNSNotificationOperatorComposition.InitWithWorkQueueForNotificationWithBlock]
//   - [IPLNSNotificationOperatorComposition.InitWithOperatorForNotificationWithBlock]
//   - [IPLNSNotificationOperatorComposition.InitWithOperatorForNotificationsWithBlock]
//   - [IPLNSNotificationOperatorComposition.Operator]
//   - [IPLNSNotificationOperatorComposition.SetOperator]
//   - [IPLNSNotificationOperatorComposition.WorkQueue]
//   - [IPLNSNotificationOperatorComposition.SetWorkQueue]
//   - [IPLNSNotificationOperatorComposition.NotificationNames]
//   - [IPLNSNotificationOperatorComposition.NotificationName]
//   - [IPLNSNotificationOperatorComposition.OperatorBlock]
//   - [IPLNSNotificationOperatorComposition.SetOperatorBlock]
type IPLNSNotificationOperatorComposition interface {
	objectivec.IObject

	// Topic: Methods

	ListenForNotifications(notifications bool)
	Notification(notification objectivec.IObject)
	Dealloc()
	InitWithWorkQueueForNotificationsWithBlock(queue objectivec.IObject, notifications objectivec.IObject, block unsafe.Pointer) PLNSNotificationOperatorComposition
	InitWithWorkQueueForNotificationWithBlock(queue objectivec.IObject, notification objectivec.IObject, block unsafe.Pointer) PLNSNotificationOperatorComposition
	InitWithOperatorForNotificationWithBlock(_operator objectivec.IObject, notification objectivec.IObject, block unsafe.Pointer) PLNSNotificationOperatorComposition
	InitWithOperatorForNotificationsWithBlock(_operator objectivec.IObject, notifications objectivec.IObject, block unsafe.Pointer) PLNSNotificationOperatorComposition
	Operator() IPLOperator
	SetOperator(value IPLOperator)
	WorkQueue() objectivec.Object
	SetWorkQueue(value objectivec.Object)
	NotificationNames() foundation.INSArray
	NotificationName() string
	OperatorBlock() unsafe.Pointer
	SetOperatorBlock(value unsafe.Pointer)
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

func NewPLNSNotificationOperatorCompositionWithOperatorForNotificationWithBlock(_operator objectivec.IObject, notification objectivec.IObject, block unsafe.Pointer) PLNSNotificationOperatorComposition {
	instance := getPLNSNotificationOperatorCompositionClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithOperator:forNotification:withBlock:"), _operator, notification, block)
	return PLNSNotificationOperatorCompositionFromID(rv)
}

func NewPLNSNotificationOperatorCompositionWithOperatorForNotificationsWithBlock(_operator objectivec.IObject, notifications objectivec.IObject, block unsafe.Pointer) PLNSNotificationOperatorComposition {
	instance := getPLNSNotificationOperatorCompositionClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithOperator:forNotifications:withBlock:"), _operator, notifications, block)
	return PLNSNotificationOperatorCompositionFromID(rv)
}

func NewPLNSNotificationOperatorCompositionWithWorkQueueForNotificationWithBlock(queue objectivec.IObject, notification objectivec.IObject, block unsafe.Pointer) PLNSNotificationOperatorComposition {
	instance := getPLNSNotificationOperatorCompositionClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithWorkQueue:forNotification:withBlock:"), queue, notification, block)
	return PLNSNotificationOperatorCompositionFromID(rv)
}

func NewPLNSNotificationOperatorCompositionWithWorkQueueForNotificationsWithBlock(queue objectivec.IObject, notifications objectivec.IObject, block unsafe.Pointer) PLNSNotificationOperatorComposition {
	instance := getPLNSNotificationOperatorCompositionClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithWorkQueue:forNotifications:withBlock:"), queue, notifications, block)
	return PLNSNotificationOperatorCompositionFromID(rv)
}

func (p PLNSNotificationOperatorComposition) ListenForNotifications(notifications bool) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("listenForNotifications:"), notifications)
}
func (p PLNSNotificationOperatorComposition) Notification(notification objectivec.IObject) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("notification:"), notification)
}
func (p PLNSNotificationOperatorComposition) Dealloc() {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("dealloc"))
}
func (p PLNSNotificationOperatorComposition) InitWithWorkQueueForNotificationsWithBlock(queue objectivec.IObject, notifications objectivec.IObject, block unsafe.Pointer) PLNSNotificationOperatorComposition {
	rv := objc.SendIfResponds[PLNSNotificationOperatorComposition](p.ID, objc.Sel("initWithWorkQueue:forNotifications:withBlock:"), queue, notifications, block)
	return rv
}
func (p PLNSNotificationOperatorComposition) InitWithWorkQueueForNotificationWithBlock(queue objectivec.IObject, notification objectivec.IObject, block unsafe.Pointer) PLNSNotificationOperatorComposition {
	rv := objc.SendIfResponds[PLNSNotificationOperatorComposition](p.ID, objc.Sel("initWithWorkQueue:forNotification:withBlock:"), queue, notification, block)
	return rv
}
func (p PLNSNotificationOperatorComposition) InitWithOperatorForNotificationWithBlock(_operator objectivec.IObject, notification objectivec.IObject, block unsafe.Pointer) PLNSNotificationOperatorComposition {
	rv := objc.SendIfResponds[PLNSNotificationOperatorComposition](p.ID, objc.Sel("initWithOperator:forNotification:withBlock:"), _operator, notification, block)
	return rv
}
func (p PLNSNotificationOperatorComposition) InitWithOperatorForNotificationsWithBlock(_operator objectivec.IObject, notifications objectivec.IObject, block unsafe.Pointer) PLNSNotificationOperatorComposition {
	rv := objc.SendIfResponds[PLNSNotificationOperatorComposition](p.ID, objc.Sel("initWithOperator:forNotifications:withBlock:"), _operator, notifications, block)
	return rv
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
func (p PLNSNotificationOperatorComposition) NotificationNames() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("notificationNames"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (p PLNSNotificationOperatorComposition) NotificationName() string {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("notificationName"))
	return foundation.NSStringFromID(rv).String()
}
func (p PLNSNotificationOperatorComposition) OperatorBlock() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](p.ID, objc.Sel("operatorBlock"))
	return rv
}
func (p PLNSNotificationOperatorComposition) SetOperatorBlock(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setOperatorBlock:"), value)
}
