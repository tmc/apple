// Code generated from Apple documentation for powerlogcore. DO NOT EDIT.

package powerlogcore

import (
	"sync"
	"unsafe"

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
//   - [PLCFNotificationOperatorComposition.ListenForNotifications]
//   - [PLCFNotificationOperatorComposition.Dealloc]
//   - [PLCFNotificationOperatorComposition.InitWithOperatorForNotificationRequireStateWithBlock]
//   - [PLCFNotificationOperatorComposition.InitWithWorkQueueForNotificationRequireStateWithBlock]
//   - [PLCFNotificationOperatorComposition.Operator]
//   - [PLCFNotificationOperatorComposition.SetOperator]
//   - [PLCFNotificationOperatorComposition.WorkQueue]
//   - [PLCFNotificationOperatorComposition.SetWorkQueue]
//   - [PLCFNotificationOperatorComposition.IsStateRequired]
//   - [PLCFNotificationOperatorComposition.SetIsStateRequired]
//   - [PLCFNotificationOperatorComposition.StateToken]
//   - [PLCFNotificationOperatorComposition.SetStateToken]
//   - [PLCFNotificationOperatorComposition.ListeningForNotifications]
//   - [PLCFNotificationOperatorComposition.SetListeningForNotifications]
//   - [PLCFNotificationOperatorComposition.NotificationName]
//   - [PLCFNotificationOperatorComposition.SetNotificationName]
//   - [PLCFNotificationOperatorComposition.OperatorBlock]
//   - [PLCFNotificationOperatorComposition.SetOperatorBlock]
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
//   - [IPLCFNotificationOperatorComposition.ListenForNotifications]
//   - [IPLCFNotificationOperatorComposition.Dealloc]
//   - [IPLCFNotificationOperatorComposition.InitWithOperatorForNotificationRequireStateWithBlock]
//   - [IPLCFNotificationOperatorComposition.InitWithWorkQueueForNotificationRequireStateWithBlock]
//   - [IPLCFNotificationOperatorComposition.Operator]
//   - [IPLCFNotificationOperatorComposition.SetOperator]
//   - [IPLCFNotificationOperatorComposition.WorkQueue]
//   - [IPLCFNotificationOperatorComposition.SetWorkQueue]
//   - [IPLCFNotificationOperatorComposition.IsStateRequired]
//   - [IPLCFNotificationOperatorComposition.SetIsStateRequired]
//   - [IPLCFNotificationOperatorComposition.StateToken]
//   - [IPLCFNotificationOperatorComposition.SetStateToken]
//   - [IPLCFNotificationOperatorComposition.ListeningForNotifications]
//   - [IPLCFNotificationOperatorComposition.SetListeningForNotifications]
//   - [IPLCFNotificationOperatorComposition.NotificationName]
//   - [IPLCFNotificationOperatorComposition.SetNotificationName]
//   - [IPLCFNotificationOperatorComposition.OperatorBlock]
//   - [IPLCFNotificationOperatorComposition.SetOperatorBlock]
type IPLCFNotificationOperatorComposition interface {
	objectivec.IObject

	// Topic: Methods

	ListenForNotifications(notifications bool) bool
	Dealloc()
	InitWithOperatorForNotificationRequireStateWithBlock(_operator objectivec.IObject, notification objectivec.IObject, state bool, block unsafe.Pointer) PLCFNotificationOperatorComposition
	InitWithWorkQueueForNotificationRequireStateWithBlock(queue objectivec.IObject, notification objectivec.IObject, state bool, block unsafe.Pointer) PLCFNotificationOperatorComposition
	Operator() IPLOperator
	SetOperator(value IPLOperator)
	WorkQueue() objectivec.Object
	SetWorkQueue(value objectivec.Object)
	IsStateRequired() bool
	SetIsStateRequired(value bool)
	StateToken() int
	SetStateToken(value int)
	ListeningForNotifications() bool
	SetListeningForNotifications(value bool)
	NotificationName() string
	SetNotificationName(value string)
	OperatorBlock() unsafe.Pointer
	SetOperatorBlock(value unsafe.Pointer)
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

func NewPLCFNotificationOperatorCompositionWithOperatorForNotificationRequireStateWithBlock(_operator objectivec.IObject, notification objectivec.IObject, state bool, block unsafe.Pointer) PLCFNotificationOperatorComposition {
	instance := getPLCFNotificationOperatorCompositionClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithOperator:forNotification:requireState:withBlock:"), _operator, notification, state, block)
	return PLCFNotificationOperatorCompositionFromID(rv)
}

func NewPLCFNotificationOperatorCompositionWithWorkQueueForNotificationRequireStateWithBlock(queue objectivec.IObject, notification objectivec.IObject, state bool, block unsafe.Pointer) PLCFNotificationOperatorComposition {
	instance := getPLCFNotificationOperatorCompositionClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithWorkQueue:forNotification:requireState:withBlock:"), queue, notification, state, block)
	return PLCFNotificationOperatorCompositionFromID(rv)
}

func (p PLCFNotificationOperatorComposition) ListenForNotifications(notifications bool) bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("listenForNotifications:"), notifications)
	return rv
}
func (p PLCFNotificationOperatorComposition) Dealloc() {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("dealloc"))
}
func (p PLCFNotificationOperatorComposition) InitWithOperatorForNotificationRequireStateWithBlock(_operator objectivec.IObject, notification objectivec.IObject, state bool, block unsafe.Pointer) PLCFNotificationOperatorComposition {
	rv := objc.SendIfResponds[PLCFNotificationOperatorComposition](p.ID, objc.Sel("initWithOperator:forNotification:requireState:withBlock:"), _operator, notification, state, block)
	return rv
}
func (p PLCFNotificationOperatorComposition) InitWithWorkQueueForNotificationRequireStateWithBlock(queue objectivec.IObject, notification objectivec.IObject, state bool, block unsafe.Pointer) PLCFNotificationOperatorComposition {
	rv := objc.SendIfResponds[PLCFNotificationOperatorComposition](p.ID, objc.Sel("initWithWorkQueue:forNotification:requireState:withBlock:"), queue, notification, state, block)
	return rv
}

func (p PLCFNotificationOperatorComposition) Operator() IPLOperator {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("operator"))
	return PLOperatorFromID(objc.ID(rv))
}
func (p PLCFNotificationOperatorComposition) SetOperator(value IPLOperator) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setOperator:"), value)
}
func (p PLCFNotificationOperatorComposition) WorkQueue() objectivec.Object {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("workQueue"))
	return objectivec.ObjectFromID(objc.ID(rv))
}
func (p PLCFNotificationOperatorComposition) SetWorkQueue(value objectivec.Object) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setWorkQueue:"), value)
}
func (p PLCFNotificationOperatorComposition) IsStateRequired() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("isStateRequired"))
	return rv
}
func (p PLCFNotificationOperatorComposition) SetIsStateRequired(value bool) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setIsStateRequired:"), value)
}
func (p PLCFNotificationOperatorComposition) StateToken() int {
	rv := objc.SendIfResponds[int](p.ID, objc.Sel("stateToken"))
	return rv
}
func (p PLCFNotificationOperatorComposition) SetStateToken(value int) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setStateToken:"), value)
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
func (p PLCFNotificationOperatorComposition) OperatorBlock() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](p.ID, objc.Sel("operatorBlock"))
	return rv
}
func (p PLCFNotificationOperatorComposition) SetOperatorBlock(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setOperatorBlock:"), value)
}
