// Code generated from Apple documentation for powerlogcore. DO NOT EDIT.

package powerlogcore

import (
	"context"
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/internal/objcresult"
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
//   - [PLEntryNotificationOperatorComposition.InitNotificationTimerWithWorkQueueWithBlock]
//   - [PLEntryNotificationOperatorComposition.InitNotificationTimerWithWorkQueueWithMaxIntervalWithBlock]
//   - [PLEntryNotificationOperatorComposition.InitWithOperatorForEntryKeyForUpdateOrInsertWithBlock]
//   - [PLEntryNotificationOperatorComposition.InitWithOperatorForEntryKeyForUpdateOrInsertWithFilterWithBlock]
//   - [PLEntryNotificationOperatorComposition.InitWithOperatorForEntryKeyWithBlock]
//   - [PLEntryNotificationOperatorComposition.InitWithOperatorForEntryKeyWithFilterWithBlock]
//   - [PLEntryNotificationOperatorComposition.InitWithWorkQueueForEntryKeyForUpdateOrInsertWithBlock]
//   - [PLEntryNotificationOperatorComposition.InitWithWorkQueueForEntryKeyForUpdateOrInsertWithFilterWithBlock]
//   - [PLEntryNotificationOperatorComposition.InitWithWorkQueueForEntryKeyWithBlock]
//   - [PLEntryNotificationOperatorComposition.InitWithWorkQueueForEntryKeyWithFilterWithBlock]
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
//   - [IPLEntryNotificationOperatorComposition.InitNotificationTimerWithWorkQueueWithBlock]
//   - [IPLEntryNotificationOperatorComposition.InitNotificationTimerWithWorkQueueWithMaxIntervalWithBlock]
//   - [IPLEntryNotificationOperatorComposition.InitWithOperatorForEntryKeyForUpdateOrInsertWithBlock]
//   - [IPLEntryNotificationOperatorComposition.InitWithOperatorForEntryKeyForUpdateOrInsertWithFilterWithBlock]
//   - [IPLEntryNotificationOperatorComposition.InitWithOperatorForEntryKeyWithBlock]
//   - [IPLEntryNotificationOperatorComposition.InitWithOperatorForEntryKeyWithFilterWithBlock]
//   - [IPLEntryNotificationOperatorComposition.InitWithWorkQueueForEntryKeyForUpdateOrInsertWithBlock]
//   - [IPLEntryNotificationOperatorComposition.InitWithWorkQueueForEntryKeyForUpdateOrInsertWithFilterWithBlock]
//   - [IPLEntryNotificationOperatorComposition.InitWithWorkQueueForEntryKeyWithBlock]
//   - [IPLEntryNotificationOperatorComposition.InitWithWorkQueueForEntryKeyWithFilterWithBlock]
type IPLEntryNotificationOperatorComposition interface {
	IPLNSNotificationOperatorComposition

	// Topic: Methods

	RequestEntry()
	InitNotificationTimerWithWorkQueueWithBlock(queue objectivec.IObject, block VoidHandler) PLEntryNotificationOperatorComposition
	InitNotificationTimerWithWorkQueueWithMaxIntervalWithBlock(queue objectivec.IObject, interval float64, block VoidHandler) PLEntryNotificationOperatorComposition
	InitWithOperatorForEntryKeyForUpdateOrInsertWithBlock(operator objectivec.IObject, key objectivec.IObject, insert int16, block VoidHandler) PLEntryNotificationOperatorComposition
	InitWithOperatorForEntryKeyForUpdateOrInsertWithFilterWithBlock(operator objectivec.IObject, key objectivec.IObject, insert int16, filter objectivec.IObject, block VoidHandler) PLEntryNotificationOperatorComposition
	InitWithOperatorForEntryKeyWithBlock(operator objectivec.IObject, key objectivec.IObject, block VoidHandler) PLEntryNotificationOperatorComposition
	InitWithOperatorForEntryKeyWithFilterWithBlock(operator objectivec.IObject, key objectivec.IObject, filter objectivec.IObject, block VoidHandler) PLEntryNotificationOperatorComposition
	InitWithWorkQueueForEntryKeyForUpdateOrInsertWithBlock(queue objectivec.IObject, key objectivec.IObject, insert int16, block VoidHandler) PLEntryNotificationOperatorComposition
	InitWithWorkQueueForEntryKeyForUpdateOrInsertWithFilterWithBlock(queue objectivec.IObject, key objectivec.IObject, insert int16, filter objectivec.IObject, block VoidHandler) PLEntryNotificationOperatorComposition
	InitWithWorkQueueForEntryKeyWithBlock(queue objectivec.IObject, key objectivec.IObject, block VoidHandler) PLEntryNotificationOperatorComposition
	InitWithWorkQueueForEntryKeyWithFilterWithBlock(queue objectivec.IObject, key objectivec.IObject, filter objectivec.IObject, block VoidHandler) PLEntryNotificationOperatorComposition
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

func (p PLEntryNotificationOperatorComposition) RequestEntry() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("requestEntry"))
}
func (p PLEntryNotificationOperatorComposition) InitNotificationTimerWithWorkQueueWithBlock(queue objectivec.IObject, block VoidHandler) PLEntryNotificationOperatorComposition {
	_block1, _cleanup1 := NewVoidBlock(block)
	defer _cleanup1()
	rv := objc.SendIfResponds[PLEntryNotificationOperatorComposition](p.ID, objc.Sel("initNotificationTimerWithWorkQueue:withBlock:"), queue, _block1)
	return rv
}
func (p PLEntryNotificationOperatorComposition) InitNotificationTimerWithWorkQueueWithMaxIntervalWithBlock(queue objectivec.IObject, interval float64, block VoidHandler) PLEntryNotificationOperatorComposition {
	_block2, _cleanup2 := NewVoidBlock(block)
	defer _cleanup2()
	rv := objc.SendIfResponds[PLEntryNotificationOperatorComposition](p.ID, objc.Sel("initNotificationTimerWithWorkQueue:withMaxInterval:withBlock:"), queue, interval, _block2)
	return rv
}
func (p PLEntryNotificationOperatorComposition) InitWithOperatorForEntryKeyForUpdateOrInsertWithBlock(operator objectivec.IObject, key objectivec.IObject, insert int16, block VoidHandler) PLEntryNotificationOperatorComposition {
	_block3, _cleanup3 := NewVoidBlock(block)
	defer _cleanup3()
	rv := objc.SendIfResponds[PLEntryNotificationOperatorComposition](p.ID, objc.Sel("initWithOperator:forEntryKey:forUpdateOrInsert:withBlock:"), operator, key, insert, _block3)
	return rv
}
func (p PLEntryNotificationOperatorComposition) InitWithOperatorForEntryKeyForUpdateOrInsertWithFilterWithBlock(operator objectivec.IObject, key objectivec.IObject, insert int16, filter objectivec.IObject, block VoidHandler) PLEntryNotificationOperatorComposition {
	_block4, _cleanup4 := NewVoidBlock(block)
	defer _cleanup4()
	rv := objc.SendIfResponds[PLEntryNotificationOperatorComposition](p.ID, objc.Sel("initWithOperator:forEntryKey:forUpdateOrInsert:withFilter:withBlock:"), operator, key, insert, filter, _block4)
	return rv
}
func (p PLEntryNotificationOperatorComposition) InitWithOperatorForEntryKeyWithBlock(operator objectivec.IObject, key objectivec.IObject, block VoidHandler) PLEntryNotificationOperatorComposition {
	_block2, _cleanup2 := NewVoidBlock(block)
	defer _cleanup2()
	rv := objc.SendIfResponds[PLEntryNotificationOperatorComposition](p.ID, objc.Sel("initWithOperator:forEntryKey:withBlock:"), operator, key, _block2)
	return rv
}
func (p PLEntryNotificationOperatorComposition) InitWithOperatorForEntryKeyWithFilterWithBlock(operator objectivec.IObject, key objectivec.IObject, filter objectivec.IObject, block VoidHandler) PLEntryNotificationOperatorComposition {
	_block3, _cleanup3 := NewVoidBlock(block)
	defer _cleanup3()
	rv := objc.SendIfResponds[PLEntryNotificationOperatorComposition](p.ID, objc.Sel("initWithOperator:forEntryKey:withFilter:withBlock:"), operator, key, filter, _block3)
	return rv
}
func (p PLEntryNotificationOperatorComposition) InitWithWorkQueueForEntryKeyForUpdateOrInsertWithBlock(queue objectivec.IObject, key objectivec.IObject, insert int16, block VoidHandler) PLEntryNotificationOperatorComposition {
	_block3, _cleanup3 := NewVoidBlock(block)
	defer _cleanup3()
	rv := objc.SendIfResponds[PLEntryNotificationOperatorComposition](p.ID, objc.Sel("initWithWorkQueue:forEntryKey:forUpdateOrInsert:withBlock:"), queue, key, insert, _block3)
	return rv
}
func (p PLEntryNotificationOperatorComposition) InitWithWorkQueueForEntryKeyForUpdateOrInsertWithFilterWithBlock(queue objectivec.IObject, key objectivec.IObject, insert int16, filter objectivec.IObject, block VoidHandler) PLEntryNotificationOperatorComposition {
	_block4, _cleanup4 := NewVoidBlock(block)
	defer _cleanup4()
	rv := objc.SendIfResponds[PLEntryNotificationOperatorComposition](p.ID, objc.Sel("initWithWorkQueue:forEntryKey:forUpdateOrInsert:withFilter:withBlock:"), queue, key, insert, filter, _block4)
	return rv
}
func (p PLEntryNotificationOperatorComposition) InitWithWorkQueueForEntryKeyWithBlock(queue objectivec.IObject, key objectivec.IObject, block VoidHandler) PLEntryNotificationOperatorComposition {
	_block2, _cleanup2 := NewVoidBlock(block)
	defer _cleanup2()
	rv := objc.SendIfResponds[PLEntryNotificationOperatorComposition](p.ID, objc.Sel("initWithWorkQueue:forEntryKey:withBlock:"), queue, key, _block2)
	return rv
}
func (p PLEntryNotificationOperatorComposition) InitWithWorkQueueForEntryKeyWithFilterWithBlock(queue objectivec.IObject, key objectivec.IObject, filter objectivec.IObject, block VoidHandler) PLEntryNotificationOperatorComposition {
	_block3, _cleanup3 := NewVoidBlock(block)
	defer _cleanup3()
	rv := objc.SendIfResponds[PLEntryNotificationOperatorComposition](p.ID, objc.Sel("initWithWorkQueue:forEntryKey:withFilter:withBlock:"), queue, key, filter, _block3)
	return rv
}

func (_PLEntryNotificationOperatorCompositionClass PLEntryNotificationOperatorCompositionClass) CanSleepEntryNotificationWithOperatorWithBlock(operator objectivec.IObject, block VoidHandler) objectivec.IObject {
	_block1, _cleanup1 := NewVoidBlock(block)
	defer _cleanup1()
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLEntryNotificationOperatorCompositionClass.class), objc.Sel("canSleepEntryNotificationWithOperator:withBlock:"), operator, _block1)
	return objectivec.Object{ID: rv}
}
func (_PLEntryNotificationOperatorCompositionClass PLEntryNotificationOperatorCompositionClass) CanSleepEntryNotificationWithWorkQueueWithBlock(queue objectivec.IObject, block VoidHandler) objectivec.IObject {
	_block1, _cleanup1 := NewVoidBlock(block)
	defer _cleanup1()
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLEntryNotificationOperatorCompositionClass.class), objc.Sel("canSleepEntryNotificationWithWorkQueue:withBlock:"), queue, _block1)
	return objectivec.Object{ID: rv}
}
func (_PLEntryNotificationOperatorCompositionClass PLEntryNotificationOperatorCompositionClass) DisplayOffNotificationWithOperatorWithBlock(operator objectivec.IObject, block VoidHandler) objectivec.IObject {
	_block1, _cleanup1 := NewVoidBlock(block)
	defer _cleanup1()
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLEntryNotificationOperatorCompositionClass.class), objc.Sel("displayOffNotificationWithOperator:withBlock:"), operator, _block1)
	return objectivec.Object{ID: rv}
}
func (_PLEntryNotificationOperatorCompositionClass PLEntryNotificationOperatorCompositionClass) DisplayOnNotificationWithOperatorWithBlock(operator objectivec.IObject, block VoidHandler) objectivec.IObject {
	_block1, _cleanup1 := NewVoidBlock(block)
	defer _cleanup1()
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLEntryNotificationOperatorCompositionClass.class), objc.Sel("displayOnNotificationWithOperator:withBlock:"), operator, _block1)
	return objectivec.Object{ID: rv}
}
func (_PLEntryNotificationOperatorCompositionClass PLEntryNotificationOperatorCompositionClass) GetSBCMaxTimeInterval() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLEntryNotificationOperatorCompositionClass.class), objc.Sel("getSBCMaxTimeInterval"))
	return objectivec.Object{ID: rv}
}
func (_PLEntryNotificationOperatorCompositionClass PLEntryNotificationOperatorCompositionClass) GetSBCMinTimeInterval() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLEntryNotificationOperatorCompositionClass.class), objc.Sel("getSBCMinTimeInterval"))
	return objectivec.Object{ID: rv}
}
func (_PLEntryNotificationOperatorCompositionClass PLEntryNotificationOperatorCompositionClass) LuxEntryNotificationWithOperatorWithBlock(operator objectivec.IObject, block VoidHandler) objectivec.IObject {
	_block1, _cleanup1 := NewVoidBlock(block)
	defer _cleanup1()
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLEntryNotificationOperatorCompositionClass.class), objc.Sel("luxEntryNotificationWithOperator:withBlock:"), operator, _block1)
	return objectivec.Object{ID: rv}
}
func (_PLEntryNotificationOperatorCompositionClass PLEntryNotificationOperatorCompositionClass) RequestEntryForEntryKeyForOperatorWithTimeoutError(key objectivec.IObject, operator objectivec.IObject, timeout float64) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLEntryNotificationOperatorCompositionClass.class), objc.Sel("requestEntryForEntryKey:forOperator:withTimeout:error:"), key, operator, timeout, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (_PLEntryNotificationOperatorCompositionClass PLEntryNotificationOperatorCompositionClass) SignificantBatteryChangeNotificationWithOperatorWithBlock(operator objectivec.IObject, block VoidHandler) objectivec.IObject {
	_block1, _cleanup1 := NewVoidBlock(block)
	defer _cleanup1()
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLEntryNotificationOperatorCompositionClass.class), objc.Sel("significantBatteryChangeNotificationWithOperator:withBlock:"), operator, _block1)
	return objectivec.Object{ID: rv}
}
func (_PLEntryNotificationOperatorCompositionClass PLEntryNotificationOperatorCompositionClass) SignificantBatteryChangeNotificationWithOperatorWithMaxIntervalInSecsWithBlock(operator objectivec.IObject, secs float64, block VoidHandler) objectivec.IObject {
	_block2, _cleanup2 := NewVoidBlock(block)
	defer _cleanup2()
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLEntryNotificationOperatorCompositionClass.class), objc.Sel("significantBatteryChangeNotificationWithOperator:withMaxIntervalInSecs:withBlock:"), operator, secs, _block2)
	return objectivec.Object{ID: rv}
}
func (_PLEntryNotificationOperatorCompositionClass PLEntryNotificationOperatorCompositionClass) SleepEntryNotificationWithOperatorWithBlock(operator objectivec.IObject, block VoidHandler) objectivec.IObject {
	_block1, _cleanup1 := NewVoidBlock(block)
	defer _cleanup1()
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLEntryNotificationOperatorCompositionClass.class), objc.Sel("sleepEntryNotificationWithOperator:withBlock:"), operator, _block1)
	return objectivec.Object{ID: rv}
}
func (_PLEntryNotificationOperatorCompositionClass PLEntryNotificationOperatorCompositionClass) SmcPowerAccumulatedNotificationWithOperatorWithBlock(operator objectivec.IObject, block VoidHandler) objectivec.IObject {
	_block1, _cleanup1 := NewVoidBlock(block)
	defer _cleanup1()
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLEntryNotificationOperatorCompositionClass.class), objc.Sel("smcPowerAccumulatedNotificationWithOperator:withBlock:"), operator, _block1)
	return objectivec.Object{ID: rv}
}
func (_PLEntryNotificationOperatorCompositionClass PLEntryNotificationOperatorCompositionClass) SmcThermalInstantNotificationWithOperatorWithBlock(operator objectivec.IObject, block VoidHandler) objectivec.IObject {
	_block1, _cleanup1 := NewVoidBlock(block)
	defer _cleanup1()
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLEntryNotificationOperatorCompositionClass.class), objc.Sel("smcThermalInstantNotificationWithOperator:withBlock:"), operator, _block1)
	return objectivec.Object{ID: rv}
}
func (_PLEntryNotificationOperatorCompositionClass PLEntryNotificationOperatorCompositionClass) WakeEntryNotificationWithOperatorWithBlock(operator objectivec.IObject, block VoidHandler) objectivec.IObject {
	_block1, _cleanup1 := NewVoidBlock(block)
	defer _cleanup1()
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLEntryNotificationOperatorCompositionClass.class), objc.Sel("wakeEntryNotificationWithOperator:withBlock:"), operator, _block1)
	return objectivec.Object{ID: rv}
}
func (_PLEntryNotificationOperatorCompositionClass PLEntryNotificationOperatorCompositionClass) WakeEntryNotificationWithWorkQueueWithBlock(queue objectivec.IObject, block VoidHandler) objectivec.IObject {
	_block1, _cleanup1 := NewVoidBlock(block)
	defer _cleanup1()
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLEntryNotificationOperatorCompositionClass.class), objc.Sel("wakeEntryNotificationWithWorkQueue:withBlock:"), queue, _block1)
	return objectivec.Object{ID: rv}
}

// CanSleepEntryNotificationWithOperatorWithBlockSync is a synchronous wrapper around [PLEntryNotificationOperatorComposition.CanSleepEntryNotificationWithOperatorWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (pc PLEntryNotificationOperatorCompositionClass) CanSleepEntryNotificationWithOperatorWithBlockSync(ctx context.Context, operator objectivec.IObject) error {
	done := objcresult.New(func(*struct{}) {})
	pc.CanSleepEntryNotificationWithOperatorWithBlock(operator, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// CanSleepEntryNotificationWithWorkQueueWithBlockSync is a synchronous wrapper around [PLEntryNotificationOperatorComposition.CanSleepEntryNotificationWithWorkQueueWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (pc PLEntryNotificationOperatorCompositionClass) CanSleepEntryNotificationWithWorkQueueWithBlockSync(ctx context.Context, queue objectivec.IObject) error {
	done := objcresult.New(func(*struct{}) {})
	pc.CanSleepEntryNotificationWithWorkQueueWithBlock(queue, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// DisplayOffNotificationWithOperatorWithBlockSync is a synchronous wrapper around [PLEntryNotificationOperatorComposition.DisplayOffNotificationWithOperatorWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (pc PLEntryNotificationOperatorCompositionClass) DisplayOffNotificationWithOperatorWithBlockSync(ctx context.Context, operator objectivec.IObject) error {
	done := objcresult.New(func(*struct{}) {})
	pc.DisplayOffNotificationWithOperatorWithBlock(operator, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// DisplayOnNotificationWithOperatorWithBlockSync is a synchronous wrapper around [PLEntryNotificationOperatorComposition.DisplayOnNotificationWithOperatorWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (pc PLEntryNotificationOperatorCompositionClass) DisplayOnNotificationWithOperatorWithBlockSync(ctx context.Context, operator objectivec.IObject) error {
	done := objcresult.New(func(*struct{}) {})
	pc.DisplayOnNotificationWithOperatorWithBlock(operator, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// LuxEntryNotificationWithOperatorWithBlockSync is a synchronous wrapper around [PLEntryNotificationOperatorComposition.LuxEntryNotificationWithOperatorWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (pc PLEntryNotificationOperatorCompositionClass) LuxEntryNotificationWithOperatorWithBlockSync(ctx context.Context, operator objectivec.IObject) error {
	done := objcresult.New(func(*struct{}) {})
	pc.LuxEntryNotificationWithOperatorWithBlock(operator, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// SignificantBatteryChangeNotificationWithOperatorWithBlockSync is a synchronous wrapper around [PLEntryNotificationOperatorComposition.SignificantBatteryChangeNotificationWithOperatorWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (pc PLEntryNotificationOperatorCompositionClass) SignificantBatteryChangeNotificationWithOperatorWithBlockSync(ctx context.Context, operator objectivec.IObject) error {
	done := objcresult.New(func(*struct{}) {})
	pc.SignificantBatteryChangeNotificationWithOperatorWithBlock(operator, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// SignificantBatteryChangeNotificationWithOperatorWithMaxIntervalInSecsWithBlockSync is a synchronous wrapper around [PLEntryNotificationOperatorComposition.SignificantBatteryChangeNotificationWithOperatorWithMaxIntervalInSecsWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (pc PLEntryNotificationOperatorCompositionClass) SignificantBatteryChangeNotificationWithOperatorWithMaxIntervalInSecsWithBlockSync(ctx context.Context, operator objectivec.IObject, secs float64) error {
	done := objcresult.New(func(*struct{}) {})
	pc.SignificantBatteryChangeNotificationWithOperatorWithMaxIntervalInSecsWithBlock(operator, secs, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// SleepEntryNotificationWithOperatorWithBlockSync is a synchronous wrapper around [PLEntryNotificationOperatorComposition.SleepEntryNotificationWithOperatorWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (pc PLEntryNotificationOperatorCompositionClass) SleepEntryNotificationWithOperatorWithBlockSync(ctx context.Context, operator objectivec.IObject) error {
	done := objcresult.New(func(*struct{}) {})
	pc.SleepEntryNotificationWithOperatorWithBlock(operator, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// SmcPowerAccumulatedNotificationWithOperatorWithBlockSync is a synchronous wrapper around [PLEntryNotificationOperatorComposition.SmcPowerAccumulatedNotificationWithOperatorWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (pc PLEntryNotificationOperatorCompositionClass) SmcPowerAccumulatedNotificationWithOperatorWithBlockSync(ctx context.Context, operator objectivec.IObject) error {
	done := objcresult.New(func(*struct{}) {})
	pc.SmcPowerAccumulatedNotificationWithOperatorWithBlock(operator, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// SmcThermalInstantNotificationWithOperatorWithBlockSync is a synchronous wrapper around [PLEntryNotificationOperatorComposition.SmcThermalInstantNotificationWithOperatorWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (pc PLEntryNotificationOperatorCompositionClass) SmcThermalInstantNotificationWithOperatorWithBlockSync(ctx context.Context, operator objectivec.IObject) error {
	done := objcresult.New(func(*struct{}) {})
	pc.SmcThermalInstantNotificationWithOperatorWithBlock(operator, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// WakeEntryNotificationWithOperatorWithBlockSync is a synchronous wrapper around [PLEntryNotificationOperatorComposition.WakeEntryNotificationWithOperatorWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (pc PLEntryNotificationOperatorCompositionClass) WakeEntryNotificationWithOperatorWithBlockSync(ctx context.Context, operator objectivec.IObject) error {
	done := objcresult.New(func(*struct{}) {})
	pc.WakeEntryNotificationWithOperatorWithBlock(operator, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// WakeEntryNotificationWithWorkQueueWithBlockSync is a synchronous wrapper around [PLEntryNotificationOperatorComposition.WakeEntryNotificationWithWorkQueueWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (pc PLEntryNotificationOperatorCompositionClass) WakeEntryNotificationWithWorkQueueWithBlockSync(ctx context.Context, queue objectivec.IObject) error {
	done := objcresult.New(func(*struct{}) {})
	pc.WakeEntryNotificationWithWorkQueueWithBlock(queue, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}
