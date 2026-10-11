// Code generated from Apple documentation for powerlogcore. DO NOT EDIT.

package powerlogcore

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [PLEntryNotificationOperatorComposition] class.
var (
	_PLEntryNotificationOperatorCompositionClass     PLEntryNotificationOperatorCompositionClass
	_PLEntryNotificationOperatorCompositionClassOnce sync.Once
)

func getPLEntryNotificationOperatorCompositionClass() PLEntryNotificationOperatorCompositionClass {
	_PLEntryNotificationOperatorCompositionClassOnce.Do(func() {
		_PLEntryNotificationOperatorCompositionClass = PLEntryNotificationOperatorCompositionClass{class: objc.GetClass("PLEntryNotificationOperatorComposition")}
	})
	return _PLEntryNotificationOperatorCompositionClass
}

// GetPLEntryNotificationOperatorCompositionClass returns the class object for PLEntryNotificationOperatorComposition.
func GetPLEntryNotificationOperatorCompositionClass() PLEntryNotificationOperatorCompositionClass {
	return getPLEntryNotificationOperatorCompositionClass()
}

type PLEntryNotificationOperatorCompositionClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (pc PLEntryNotificationOperatorCompositionClass) Class() objc.Class {
	return pc.class
}

// Alloc allocates memory for a new instance of the class.
func (pc PLEntryNotificationOperatorCompositionClass) Alloc() PLEntryNotificationOperatorComposition {
	rv := objc.SendIfResponds[PLEntryNotificationOperatorComposition](objc.ID(pc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [PLEntryNotificationOperatorComposition.RequestEntry]
//   - [PLEntryNotificationOperatorComposition.InitWithOperatorForEntryKeyForUpdateOrInsertWithBlock]
//   - [PLEntryNotificationOperatorComposition.InitNotificationTimerWithWorkQueueWithBlock]
//   - [PLEntryNotificationOperatorComposition.InitWithWorkQueueForEntryKeyForUpdateOrInsertWithFilterWithBlock]
//   - [PLEntryNotificationOperatorComposition.InitWithWorkQueueForEntryKeyWithFilterWithBlock]
//   - [PLEntryNotificationOperatorComposition.InitWithOperatorForEntryKeyWithBlock]
//   - [PLEntryNotificationOperatorComposition.InitWithOperatorForEntryKeyWithFilterWithBlock]
//   - [PLEntryNotificationOperatorComposition.InitWithWorkQueueForEntryKeyWithBlock]
//   - [PLEntryNotificationOperatorComposition.InitNotificationTimerWithWorkQueueWithMaxIntervalWithBlock]
//   - [PLEntryNotificationOperatorComposition.InitWithOperatorForEntryKeyForUpdateOrInsertWithFilterWithBlock]
//   - [PLEntryNotificationOperatorComposition.InitWithWorkQueueForEntryKeyForUpdateOrInsertWithBlock]
type PLEntryNotificationOperatorComposition struct {
	PLNSNotificationOperatorComposition
}

// PLEntryNotificationOperatorCompositionFromID constructs a [PLEntryNotificationOperatorComposition] from an objc.ID.
func PLEntryNotificationOperatorCompositionFromID(id objc.ID) PLEntryNotificationOperatorComposition {
	return PLEntryNotificationOperatorComposition{PLNSNotificationOperatorComposition: PLNSNotificationOperatorCompositionFromID(id)}
}

// Ensure PLEntryNotificationOperatorComposition implements IPLEntryNotificationOperatorComposition.
var _ IPLEntryNotificationOperatorComposition = PLEntryNotificationOperatorComposition{}

// An interface definition for the [PLEntryNotificationOperatorComposition] class.
//
// # Methods
//
//   - [IPLEntryNotificationOperatorComposition.RequestEntry]
//   - [IPLEntryNotificationOperatorComposition.InitWithOperatorForEntryKeyForUpdateOrInsertWithBlock]
//   - [IPLEntryNotificationOperatorComposition.InitNotificationTimerWithWorkQueueWithBlock]
//   - [IPLEntryNotificationOperatorComposition.InitWithWorkQueueForEntryKeyForUpdateOrInsertWithFilterWithBlock]
//   - [IPLEntryNotificationOperatorComposition.InitWithWorkQueueForEntryKeyWithFilterWithBlock]
//   - [IPLEntryNotificationOperatorComposition.InitWithOperatorForEntryKeyWithBlock]
//   - [IPLEntryNotificationOperatorComposition.InitWithOperatorForEntryKeyWithFilterWithBlock]
//   - [IPLEntryNotificationOperatorComposition.InitWithWorkQueueForEntryKeyWithBlock]
//   - [IPLEntryNotificationOperatorComposition.InitNotificationTimerWithWorkQueueWithMaxIntervalWithBlock]
//   - [IPLEntryNotificationOperatorComposition.InitWithOperatorForEntryKeyForUpdateOrInsertWithFilterWithBlock]
//   - [IPLEntryNotificationOperatorComposition.InitWithWorkQueueForEntryKeyForUpdateOrInsertWithBlock]
type IPLEntryNotificationOperatorComposition interface {
	IPLNSNotificationOperatorComposition

	// Topic: Methods

	RequestEntry()
	InitWithOperatorForEntryKeyForUpdateOrInsertWithBlock(_operator objectivec.IObject, key objectivec.IObject, insert int16, block unsafe.Pointer) PLEntryNotificationOperatorComposition
	InitNotificationTimerWithWorkQueueWithBlock(queue objectivec.IObject, block unsafe.Pointer) PLEntryNotificationOperatorComposition
	InitWithWorkQueueForEntryKeyForUpdateOrInsertWithFilterWithBlock(queue objectivec.IObject, key objectivec.IObject, insert int16, filter objectivec.IObject, block unsafe.Pointer) PLEntryNotificationOperatorComposition
	InitWithWorkQueueForEntryKeyWithFilterWithBlock(queue objectivec.IObject, key objectivec.IObject, filter objectivec.IObject, block unsafe.Pointer) PLEntryNotificationOperatorComposition
	InitWithOperatorForEntryKeyWithBlock(_operator objectivec.IObject, key objectivec.IObject, block unsafe.Pointer) PLEntryNotificationOperatorComposition
	InitWithOperatorForEntryKeyWithFilterWithBlock(_operator objectivec.IObject, key objectivec.IObject, filter objectivec.IObject, block unsafe.Pointer) PLEntryNotificationOperatorComposition
	InitWithWorkQueueForEntryKeyWithBlock(queue objectivec.IObject, key objectivec.IObject, block unsafe.Pointer) PLEntryNotificationOperatorComposition
	InitNotificationTimerWithWorkQueueWithMaxIntervalWithBlock(queue objectivec.IObject, interval float64, block unsafe.Pointer) PLEntryNotificationOperatorComposition
	InitWithOperatorForEntryKeyForUpdateOrInsertWithFilterWithBlock(_operator objectivec.IObject, key objectivec.IObject, insert int16, filter objectivec.IObject, block unsafe.Pointer) PLEntryNotificationOperatorComposition
	InitWithWorkQueueForEntryKeyForUpdateOrInsertWithBlock(queue objectivec.IObject, key objectivec.IObject, insert int16, block unsafe.Pointer) PLEntryNotificationOperatorComposition
}

// Init initializes the instance.
func (p PLEntryNotificationOperatorComposition) Init() PLEntryNotificationOperatorComposition {
	rv := objc.SendIfResponds[PLEntryNotificationOperatorComposition](p.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (p PLEntryNotificationOperatorComposition) Autorelease() PLEntryNotificationOperatorComposition {
	rv := objc.SendIfResponds[PLEntryNotificationOperatorComposition](p.ID, objc.Sel("autorelease"))
	return rv
}

// NewPLEntryNotificationOperatorComposition creates a new PLEntryNotificationOperatorComposition instance.
func NewPLEntryNotificationOperatorComposition() PLEntryNotificationOperatorComposition {
	class := getPLEntryNotificationOperatorCompositionClass()
	rv := objc.SendIfResponds[PLEntryNotificationOperatorComposition](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewPLEntryNotificationOperatorCompositionNotificationTimerWithWorkQueueWithBlock(queue objectivec.IObject, block unsafe.Pointer) PLEntryNotificationOperatorComposition {
	instance := getPLEntryNotificationOperatorCompositionClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initNotificationTimerWithWorkQueue:withBlock:"), queue, block)
	return PLEntryNotificationOperatorCompositionFromID(rv)
}

func NewPLEntryNotificationOperatorCompositionNotificationTimerWithWorkQueueWithMaxIntervalWithBlock(queue objectivec.IObject, interval float64, block unsafe.Pointer) PLEntryNotificationOperatorComposition {
	instance := getPLEntryNotificationOperatorCompositionClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initNotificationTimerWithWorkQueue:withMaxInterval:withBlock:"), queue, interval, block)
	return PLEntryNotificationOperatorCompositionFromID(rv)
}

func NewPLEntryNotificationOperatorCompositionWithOperatorForEntryKeyForUpdateOrInsertWithBlock(_operator objectivec.IObject, key objectivec.IObject, insert int16, block unsafe.Pointer) PLEntryNotificationOperatorComposition {
	instance := getPLEntryNotificationOperatorCompositionClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithOperator:forEntryKey:forUpdateOrInsert:withBlock:"), _operator, key, insert, block)
	return PLEntryNotificationOperatorCompositionFromID(rv)
}

func NewPLEntryNotificationOperatorCompositionWithOperatorForEntryKeyForUpdateOrInsertWithFilterWithBlock(_operator objectivec.IObject, key objectivec.IObject, insert int16, filter objectivec.IObject, block unsafe.Pointer) PLEntryNotificationOperatorComposition {
	instance := getPLEntryNotificationOperatorCompositionClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithOperator:forEntryKey:forUpdateOrInsert:withFilter:withBlock:"), _operator, key, insert, filter, block)
	return PLEntryNotificationOperatorCompositionFromID(rv)
}

func NewPLEntryNotificationOperatorCompositionWithOperatorForEntryKeyWithBlock(_operator objectivec.IObject, key objectivec.IObject, block unsafe.Pointer) PLEntryNotificationOperatorComposition {
	instance := getPLEntryNotificationOperatorCompositionClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithOperator:forEntryKey:withBlock:"), _operator, key, block)
	return PLEntryNotificationOperatorCompositionFromID(rv)
}

func NewPLEntryNotificationOperatorCompositionWithOperatorForEntryKeyWithFilterWithBlock(_operator objectivec.IObject, key objectivec.IObject, filter objectivec.IObject, block unsafe.Pointer) PLEntryNotificationOperatorComposition {
	instance := getPLEntryNotificationOperatorCompositionClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithOperator:forEntryKey:withFilter:withBlock:"), _operator, key, filter, block)
	return PLEntryNotificationOperatorCompositionFromID(rv)
}

func NewPLEntryNotificationOperatorCompositionWithOperatorForNotificationWithBlock(_operator objectivec.IObject, notification objectivec.IObject, block unsafe.Pointer) PLEntryNotificationOperatorComposition {
	instance := getPLEntryNotificationOperatorCompositionClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithOperator:forNotification:withBlock:"), _operator, notification, block)
	return PLEntryNotificationOperatorCompositionFromID(rv)
}

func NewPLEntryNotificationOperatorCompositionWithOperatorForNotificationsWithBlock(_operator objectivec.IObject, notifications objectivec.IObject, block unsafe.Pointer) PLEntryNotificationOperatorComposition {
	instance := getPLEntryNotificationOperatorCompositionClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithOperator:forNotifications:withBlock:"), _operator, notifications, block)
	return PLEntryNotificationOperatorCompositionFromID(rv)
}

func NewPLEntryNotificationOperatorCompositionWithWorkQueueForEntryKeyForUpdateOrInsertWithBlock(queue objectivec.IObject, key objectivec.IObject, insert int16, block unsafe.Pointer) PLEntryNotificationOperatorComposition {
	instance := getPLEntryNotificationOperatorCompositionClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithWorkQueue:forEntryKey:forUpdateOrInsert:withBlock:"), queue, key, insert, block)
	return PLEntryNotificationOperatorCompositionFromID(rv)
}

func NewPLEntryNotificationOperatorCompositionWithWorkQueueForEntryKeyForUpdateOrInsertWithFilterWithBlock(queue objectivec.IObject, key objectivec.IObject, insert int16, filter objectivec.IObject, block unsafe.Pointer) PLEntryNotificationOperatorComposition {
	instance := getPLEntryNotificationOperatorCompositionClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithWorkQueue:forEntryKey:forUpdateOrInsert:withFilter:withBlock:"), queue, key, insert, filter, block)
	return PLEntryNotificationOperatorCompositionFromID(rv)
}

func NewPLEntryNotificationOperatorCompositionWithWorkQueueForEntryKeyWithBlock(queue objectivec.IObject, key objectivec.IObject, block unsafe.Pointer) PLEntryNotificationOperatorComposition {
	instance := getPLEntryNotificationOperatorCompositionClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithWorkQueue:forEntryKey:withBlock:"), queue, key, block)
	return PLEntryNotificationOperatorCompositionFromID(rv)
}

func NewPLEntryNotificationOperatorCompositionWithWorkQueueForEntryKeyWithFilterWithBlock(queue objectivec.IObject, key objectivec.IObject, filter objectivec.IObject, block unsafe.Pointer) PLEntryNotificationOperatorComposition {
	instance := getPLEntryNotificationOperatorCompositionClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithWorkQueue:forEntryKey:withFilter:withBlock:"), queue, key, filter, block)
	return PLEntryNotificationOperatorCompositionFromID(rv)
}

func NewPLEntryNotificationOperatorCompositionWithWorkQueueForNotificationWithBlock(queue objectivec.IObject, notification objectivec.IObject, block unsafe.Pointer) PLEntryNotificationOperatorComposition {
	instance := getPLEntryNotificationOperatorCompositionClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithWorkQueue:forNotification:withBlock:"), queue, notification, block)
	return PLEntryNotificationOperatorCompositionFromID(rv)
}

func NewPLEntryNotificationOperatorCompositionWithWorkQueueForNotificationsWithBlock(queue objectivec.IObject, notifications objectivec.IObject, block unsafe.Pointer) PLEntryNotificationOperatorComposition {
	instance := getPLEntryNotificationOperatorCompositionClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithWorkQueue:forNotifications:withBlock:"), queue, notifications, block)
	return PLEntryNotificationOperatorCompositionFromID(rv)
}

func (p PLEntryNotificationOperatorComposition) RequestEntry() {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("requestEntry"))
}
func (p PLEntryNotificationOperatorComposition) InitWithOperatorForEntryKeyForUpdateOrInsertWithBlock(_operator objectivec.IObject, key objectivec.IObject, insert int16, block unsafe.Pointer) PLEntryNotificationOperatorComposition {
	rv := objc.SendIfResponds[PLEntryNotificationOperatorComposition](p.ID, objc.Sel("initWithOperator:forEntryKey:forUpdateOrInsert:withBlock:"), _operator, key, insert, block)
	return rv
}
func (p PLEntryNotificationOperatorComposition) InitNotificationTimerWithWorkQueueWithBlock(queue objectivec.IObject, block unsafe.Pointer) PLEntryNotificationOperatorComposition {
	rv := objc.SendIfResponds[PLEntryNotificationOperatorComposition](p.ID, objc.Sel("initNotificationTimerWithWorkQueue:withBlock:"), queue, block)
	return rv
}
func (p PLEntryNotificationOperatorComposition) InitWithWorkQueueForEntryKeyForUpdateOrInsertWithFilterWithBlock(queue objectivec.IObject, key objectivec.IObject, insert int16, filter objectivec.IObject, block unsafe.Pointer) PLEntryNotificationOperatorComposition {
	rv := objc.SendIfResponds[PLEntryNotificationOperatorComposition](p.ID, objc.Sel("initWithWorkQueue:forEntryKey:forUpdateOrInsert:withFilter:withBlock:"), queue, key, insert, filter, block)
	return rv
}
func (p PLEntryNotificationOperatorComposition) InitWithWorkQueueForEntryKeyWithFilterWithBlock(queue objectivec.IObject, key objectivec.IObject, filter objectivec.IObject, block unsafe.Pointer) PLEntryNotificationOperatorComposition {
	rv := objc.SendIfResponds[PLEntryNotificationOperatorComposition](p.ID, objc.Sel("initWithWorkQueue:forEntryKey:withFilter:withBlock:"), queue, key, filter, block)
	return rv
}
func (p PLEntryNotificationOperatorComposition) InitWithOperatorForEntryKeyWithBlock(_operator objectivec.IObject, key objectivec.IObject, block unsafe.Pointer) PLEntryNotificationOperatorComposition {
	rv := objc.SendIfResponds[PLEntryNotificationOperatorComposition](p.ID, objc.Sel("initWithOperator:forEntryKey:withBlock:"), _operator, key, block)
	return rv
}
func (p PLEntryNotificationOperatorComposition) InitWithOperatorForEntryKeyWithFilterWithBlock(_operator objectivec.IObject, key objectivec.IObject, filter objectivec.IObject, block unsafe.Pointer) PLEntryNotificationOperatorComposition {
	rv := objc.SendIfResponds[PLEntryNotificationOperatorComposition](p.ID, objc.Sel("initWithOperator:forEntryKey:withFilter:withBlock:"), _operator, key, filter, block)
	return rv
}
func (p PLEntryNotificationOperatorComposition) InitWithWorkQueueForEntryKeyWithBlock(queue objectivec.IObject, key objectivec.IObject, block unsafe.Pointer) PLEntryNotificationOperatorComposition {
	rv := objc.SendIfResponds[PLEntryNotificationOperatorComposition](p.ID, objc.Sel("initWithWorkQueue:forEntryKey:withBlock:"), queue, key, block)
	return rv
}
func (p PLEntryNotificationOperatorComposition) InitNotificationTimerWithWorkQueueWithMaxIntervalWithBlock(queue objectivec.IObject, interval float64, block unsafe.Pointer) PLEntryNotificationOperatorComposition {
	rv := objc.SendIfResponds[PLEntryNotificationOperatorComposition](p.ID, objc.Sel("initNotificationTimerWithWorkQueue:withMaxInterval:withBlock:"), queue, interval, block)
	return rv
}
func (p PLEntryNotificationOperatorComposition) InitWithOperatorForEntryKeyForUpdateOrInsertWithFilterWithBlock(_operator objectivec.IObject, key objectivec.IObject, insert int16, filter objectivec.IObject, block unsafe.Pointer) PLEntryNotificationOperatorComposition {
	rv := objc.SendIfResponds[PLEntryNotificationOperatorComposition](p.ID, objc.Sel("initWithOperator:forEntryKey:forUpdateOrInsert:withFilter:withBlock:"), _operator, key, insert, filter, block)
	return rv
}
func (p PLEntryNotificationOperatorComposition) InitWithWorkQueueForEntryKeyForUpdateOrInsertWithBlock(queue objectivec.IObject, key objectivec.IObject, insert int16, block unsafe.Pointer) PLEntryNotificationOperatorComposition {
	rv := objc.SendIfResponds[PLEntryNotificationOperatorComposition](p.ID, objc.Sel("initWithWorkQueue:forEntryKey:forUpdateOrInsert:withBlock:"), queue, key, insert, block)
	return rv
}

func (_PLEntryNotificationOperatorCompositionClass PLEntryNotificationOperatorCompositionClass) SmcThermalInstantNotificationWithOperatorWithBlock(_operator objectivec.IObject, block unsafe.Pointer) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLEntryNotificationOperatorCompositionClass.class), objc.Sel("smcThermalInstantNotificationWithOperator:withBlock:"), _operator, block)
	return objectivec.Object{ID: rv}
}
func (_PLEntryNotificationOperatorCompositionClass PLEntryNotificationOperatorCompositionClass) WakeEntryNotificationWithOperatorWithBlock(_operator objectivec.IObject, block unsafe.Pointer) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLEntryNotificationOperatorCompositionClass.class), objc.Sel("wakeEntryNotificationWithOperator:withBlock:"), _operator, block)
	return objectivec.Object{ID: rv}
}
func (_PLEntryNotificationOperatorCompositionClass PLEntryNotificationOperatorCompositionClass) WakeEntryNotificationWithWorkQueueWithBlock(queue objectivec.IObject, block unsafe.Pointer) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLEntryNotificationOperatorCompositionClass.class), objc.Sel("wakeEntryNotificationWithWorkQueue:withBlock:"), queue, block)
	return objectivec.Object{ID: rv}
}
func (_PLEntryNotificationOperatorCompositionClass PLEntryNotificationOperatorCompositionClass) SleepEntryNotificationWithOperatorWithBlock(_operator objectivec.IObject, block unsafe.Pointer) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLEntryNotificationOperatorCompositionClass.class), objc.Sel("sleepEntryNotificationWithOperator:withBlock:"), _operator, block)
	return objectivec.Object{ID: rv}
}
func (_PLEntryNotificationOperatorCompositionClass PLEntryNotificationOperatorCompositionClass) DisplayOnNotificationWithOperatorWithBlock(_operator objectivec.IObject, block unsafe.Pointer) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLEntryNotificationOperatorCompositionClass.class), objc.Sel("displayOnNotificationWithOperator:withBlock:"), _operator, block)
	return objectivec.Object{ID: rv}
}
func (_PLEntryNotificationOperatorCompositionClass PLEntryNotificationOperatorCompositionClass) GetSBCMaxTimeInterval() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLEntryNotificationOperatorCompositionClass.class), objc.Sel("getSBCMaxTimeInterval"))
	return objectivec.Object{ID: rv}
}
func (_PLEntryNotificationOperatorCompositionClass PLEntryNotificationOperatorCompositionClass) SmcPowerAccumulatedNotificationWithOperatorWithBlock(_operator objectivec.IObject, block unsafe.Pointer) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLEntryNotificationOperatorCompositionClass.class), objc.Sel("smcPowerAccumulatedNotificationWithOperator:withBlock:"), _operator, block)
	return objectivec.Object{ID: rv}
}
func (_PLEntryNotificationOperatorCompositionClass PLEntryNotificationOperatorCompositionClass) RequestEntryForEntryKeyForOperatorWithTimeoutError(key objectivec.IObject, _operator objectivec.IObject, timeout float64) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.Send[objc.ID](objc.ID(_PLEntryNotificationOperatorCompositionClass.class), objc.Sel("requestEntryForEntryKey:forOperator:withTimeout:error:"), key, _operator, timeout, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (_PLEntryNotificationOperatorCompositionClass PLEntryNotificationOperatorCompositionClass) CanSleepEntryNotificationWithOperatorWithBlock(_operator objectivec.IObject, block unsafe.Pointer) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLEntryNotificationOperatorCompositionClass.class), objc.Sel("canSleepEntryNotificationWithOperator:withBlock:"), _operator, block)
	return objectivec.Object{ID: rv}
}
func (_PLEntryNotificationOperatorCompositionClass PLEntryNotificationOperatorCompositionClass) CanSleepEntryNotificationWithWorkQueueWithBlock(queue objectivec.IObject, block unsafe.Pointer) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLEntryNotificationOperatorCompositionClass.class), objc.Sel("canSleepEntryNotificationWithWorkQueue:withBlock:"), queue, block)
	return objectivec.Object{ID: rv}
}
func (_PLEntryNotificationOperatorCompositionClass PLEntryNotificationOperatorCompositionClass) LuxEntryNotificationWithOperatorWithBlock(_operator objectivec.IObject, block unsafe.Pointer) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLEntryNotificationOperatorCompositionClass.class), objc.Sel("luxEntryNotificationWithOperator:withBlock:"), _operator, block)
	return objectivec.Object{ID: rv}
}
func (_PLEntryNotificationOperatorCompositionClass PLEntryNotificationOperatorCompositionClass) SignificantBatteryChangeNotificationWithOperatorWithMaxIntervalInSecsWithBlock(_operator objectivec.IObject, secs float64, block unsafe.Pointer) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLEntryNotificationOperatorCompositionClass.class), objc.Sel("significantBatteryChangeNotificationWithOperator:withMaxIntervalInSecs:withBlock:"), _operator, secs, block)
	return objectivec.Object{ID: rv}
}
func (_PLEntryNotificationOperatorCompositionClass PLEntryNotificationOperatorCompositionClass) SignificantBatteryChangeNotificationWithOperatorWithBlock(_operator objectivec.IObject, block unsafe.Pointer) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLEntryNotificationOperatorCompositionClass.class), objc.Sel("significantBatteryChangeNotificationWithOperator:withBlock:"), _operator, block)
	return objectivec.Object{ID: rv}
}
func (_PLEntryNotificationOperatorCompositionClass PLEntryNotificationOperatorCompositionClass) DisplayOffNotificationWithOperatorWithBlock(_operator objectivec.IObject, block unsafe.Pointer) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLEntryNotificationOperatorCompositionClass.class), objc.Sel("displayOffNotificationWithOperator:withBlock:"), _operator, block)
	return objectivec.Object{ID: rv}
}
func (_PLEntryNotificationOperatorCompositionClass PLEntryNotificationOperatorCompositionClass) GetSBCMinTimeInterval() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLEntryNotificationOperatorCompositionClass.class), objc.Sel("getSBCMinTimeInterval"))
	return objectivec.Object{ID: rv}
}
