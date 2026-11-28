// Code generated from Apple documentation for powerlogcore. DO NOT EDIT.

package powerlogcore

import (
	"context"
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
	_block1, _ := NewVoidBlock(block)
	rv := objc.SendIfResponds[PLEntryNotificationOperatorComposition](p.ID, objc.Sel("initNotificationTimerWithWorkQueue:withBlock:"), queue, _block1)
	return rv
}
func (p PLEntryNotificationOperatorComposition) InitNotificationTimerWithWorkQueueWithMaxIntervalWithBlock(queue objectivec.IObject, interval float64, block VoidHandler) PLEntryNotificationOperatorComposition {
	_block2, _ := NewVoidBlock(block)
	rv := objc.SendIfResponds[PLEntryNotificationOperatorComposition](p.ID, objc.Sel("initNotificationTimerWithWorkQueue:withMaxInterval:withBlock:"), queue, interval, _block2)
	return rv
}
func (p PLEntryNotificationOperatorComposition) InitWithOperatorForEntryKeyForUpdateOrInsertWithBlock(operator objectivec.IObject, key objectivec.IObject, insert int16, block VoidHandler) PLEntryNotificationOperatorComposition {
	_block3, _ := NewVoidBlock(block)
	rv := objc.SendIfResponds[PLEntryNotificationOperatorComposition](p.ID, objc.Sel("initWithOperator:forEntryKey:forUpdateOrInsert:withBlock:"), operator, key, insert, _block3)
	return rv
}
func (p PLEntryNotificationOperatorComposition) InitWithOperatorForEntryKeyForUpdateOrInsertWithFilterWithBlock(operator objectivec.IObject, key objectivec.IObject, insert int16, filter objectivec.IObject, block VoidHandler) PLEntryNotificationOperatorComposition {
	_block4, _ := NewVoidBlock(block)
	rv := objc.SendIfResponds[PLEntryNotificationOperatorComposition](p.ID, objc.Sel("initWithOperator:forEntryKey:forUpdateOrInsert:withFilter:withBlock:"), operator, key, insert, filter, _block4)
	return rv
}
func (p PLEntryNotificationOperatorComposition) InitWithOperatorForEntryKeyWithBlock(operator objectivec.IObject, key objectivec.IObject, block VoidHandler) PLEntryNotificationOperatorComposition {
	_block2, _ := NewVoidBlock(block)
	rv := objc.SendIfResponds[PLEntryNotificationOperatorComposition](p.ID, objc.Sel("initWithOperator:forEntryKey:withBlock:"), operator, key, _block2)
	return rv
}
func (p PLEntryNotificationOperatorComposition) InitWithOperatorForEntryKeyWithFilterWithBlock(operator objectivec.IObject, key objectivec.IObject, filter objectivec.IObject, block VoidHandler) PLEntryNotificationOperatorComposition {
	_block3, _ := NewVoidBlock(block)
	rv := objc.SendIfResponds[PLEntryNotificationOperatorComposition](p.ID, objc.Sel("initWithOperator:forEntryKey:withFilter:withBlock:"), operator, key, filter, _block3)
	return rv
}
func (p PLEntryNotificationOperatorComposition) InitWithWorkQueueForEntryKeyForUpdateOrInsertWithBlock(queue objectivec.IObject, key objectivec.IObject, insert int16, block VoidHandler) PLEntryNotificationOperatorComposition {
	_block3, _ := NewVoidBlock(block)
	rv := objc.SendIfResponds[PLEntryNotificationOperatorComposition](p.ID, objc.Sel("initWithWorkQueue:forEntryKey:forUpdateOrInsert:withBlock:"), queue, key, insert, _block3)
	return rv
}
func (p PLEntryNotificationOperatorComposition) InitWithWorkQueueForEntryKeyForUpdateOrInsertWithFilterWithBlock(queue objectivec.IObject, key objectivec.IObject, insert int16, filter objectivec.IObject, block VoidHandler) PLEntryNotificationOperatorComposition {
	_block4, _ := NewVoidBlock(block)
	rv := objc.SendIfResponds[PLEntryNotificationOperatorComposition](p.ID, objc.Sel("initWithWorkQueue:forEntryKey:forUpdateOrInsert:withFilter:withBlock:"), queue, key, insert, filter, _block4)
	return rv
}
func (p PLEntryNotificationOperatorComposition) InitWithWorkQueueForEntryKeyWithBlock(queue objectivec.IObject, key objectivec.IObject, block VoidHandler) PLEntryNotificationOperatorComposition {
	_block2, _ := NewVoidBlock(block)
	rv := objc.SendIfResponds[PLEntryNotificationOperatorComposition](p.ID, objc.Sel("initWithWorkQueue:forEntryKey:withBlock:"), queue, key, _block2)
	return rv
}
func (p PLEntryNotificationOperatorComposition) InitWithWorkQueueForEntryKeyWithFilterWithBlock(queue objectivec.IObject, key objectivec.IObject, filter objectivec.IObject, block VoidHandler) PLEntryNotificationOperatorComposition {
	_block3, _ := NewVoidBlock(block)
	rv := objc.SendIfResponds[PLEntryNotificationOperatorComposition](p.ID, objc.Sel("initWithWorkQueue:forEntryKey:withFilter:withBlock:"), queue, key, filter, _block3)
	return rv
}

func (_PLEntryNotificationOperatorCompositionClass PLEntryNotificationOperatorCompositionClass) CanSleepEntryNotificationWithOperatorWithBlock(operator objectivec.IObject, block VoidHandler) objectivec.IObject {
	_block1, _ := NewVoidBlock(block)
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLEntryNotificationOperatorCompositionClass.class), objc.Sel("canSleepEntryNotificationWithOperator:withBlock:"), operator, _block1)
	return objectivec.Object{ID: rv}
}
func (_PLEntryNotificationOperatorCompositionClass PLEntryNotificationOperatorCompositionClass) CanSleepEntryNotificationWithWorkQueueWithBlock(queue objectivec.IObject, block VoidHandler) objectivec.IObject {
	_block1, _ := NewVoidBlock(block)
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLEntryNotificationOperatorCompositionClass.class), objc.Sel("canSleepEntryNotificationWithWorkQueue:withBlock:"), queue, _block1)
	return objectivec.Object{ID: rv}
}
func (_PLEntryNotificationOperatorCompositionClass PLEntryNotificationOperatorCompositionClass) DisplayOffNotificationWithOperatorWithBlock(operator objectivec.IObject, block VoidHandler) objectivec.IObject {
	_block1, _ := NewVoidBlock(block)
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLEntryNotificationOperatorCompositionClass.class), objc.Sel("displayOffNotificationWithOperator:withBlock:"), operator, _block1)
	return objectivec.Object{ID: rv}
}
func (_PLEntryNotificationOperatorCompositionClass PLEntryNotificationOperatorCompositionClass) DisplayOnNotificationWithOperatorWithBlock(operator objectivec.IObject, block VoidHandler) objectivec.IObject {
	_block1, _ := NewVoidBlock(block)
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
	_block1, _ := NewVoidBlock(block)
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLEntryNotificationOperatorCompositionClass.class), objc.Sel("luxEntryNotificationWithOperator:withBlock:"), operator, _block1)
	return objectivec.Object{ID: rv}
}
func (_PLEntryNotificationOperatorCompositionClass PLEntryNotificationOperatorCompositionClass) RequestEntryForEntryKeyForOperatorWithTimeoutError(key objectivec.IObject, operator objectivec.IObject, timeout float64) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLEntryNotificationOperatorCompositionClass.class), objc.Sel("requestEntryForEntryKey:forOperator:withTimeout:error:"), key, operator, timeout, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (_PLEntryNotificationOperatorCompositionClass PLEntryNotificationOperatorCompositionClass) SignificantBatteryChangeNotificationWithOperatorWithBlock(operator objectivec.IObject, block VoidHandler) objectivec.IObject {
	_block1, _ := NewVoidBlock(block)
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLEntryNotificationOperatorCompositionClass.class), objc.Sel("significantBatteryChangeNotificationWithOperator:withBlock:"), operator, _block1)
	return objectivec.Object{ID: rv}
}
func (_PLEntryNotificationOperatorCompositionClass PLEntryNotificationOperatorCompositionClass) SignificantBatteryChangeNotificationWithOperatorWithMaxIntervalInSecsWithBlock(operator objectivec.IObject, secs float64, block VoidHandler) objectivec.IObject {
	_block2, _ := NewVoidBlock(block)
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLEntryNotificationOperatorCompositionClass.class), objc.Sel("significantBatteryChangeNotificationWithOperator:withMaxIntervalInSecs:withBlock:"), operator, secs, _block2)
	return objectivec.Object{ID: rv}
}
func (_PLEntryNotificationOperatorCompositionClass PLEntryNotificationOperatorCompositionClass) SleepEntryNotificationWithOperatorWithBlock(operator objectivec.IObject, block VoidHandler) objectivec.IObject {
	_block1, _ := NewVoidBlock(block)
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLEntryNotificationOperatorCompositionClass.class), objc.Sel("sleepEntryNotificationWithOperator:withBlock:"), operator, _block1)
	return objectivec.Object{ID: rv}
}
func (_PLEntryNotificationOperatorCompositionClass PLEntryNotificationOperatorCompositionClass) SmcPowerAccumulatedNotificationWithOperatorWithBlock(operator objectivec.IObject, block VoidHandler) objectivec.IObject {
	_block1, _ := NewVoidBlock(block)
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLEntryNotificationOperatorCompositionClass.class), objc.Sel("smcPowerAccumulatedNotificationWithOperator:withBlock:"), operator, _block1)
	return objectivec.Object{ID: rv}
}
func (_PLEntryNotificationOperatorCompositionClass PLEntryNotificationOperatorCompositionClass) SmcThermalInstantNotificationWithOperatorWithBlock(operator objectivec.IObject, block VoidHandler) objectivec.IObject {
	_block1, _ := NewVoidBlock(block)
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLEntryNotificationOperatorCompositionClass.class), objc.Sel("smcThermalInstantNotificationWithOperator:withBlock:"), operator, _block1)
	return objectivec.Object{ID: rv}
}
func (_PLEntryNotificationOperatorCompositionClass PLEntryNotificationOperatorCompositionClass) WakeEntryNotificationWithOperatorWithBlock(operator objectivec.IObject, block VoidHandler) objectivec.IObject {
	_block1, _ := NewVoidBlock(block)
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLEntryNotificationOperatorCompositionClass.class), objc.Sel("wakeEntryNotificationWithOperator:withBlock:"), operator, _block1)
	return objectivec.Object{ID: rv}
}
func (_PLEntryNotificationOperatorCompositionClass PLEntryNotificationOperatorCompositionClass) WakeEntryNotificationWithWorkQueueWithBlock(queue objectivec.IObject, block VoidHandler) objectivec.IObject {
	_block1, _ := NewVoidBlock(block)
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLEntryNotificationOperatorCompositionClass.class), objc.Sel("wakeEntryNotificationWithWorkQueue:withBlock:"), queue, _block1)
	return objectivec.Object{ID: rv}
}

// InitNotificationTimerWithWorkQueueWithBlockSync is a synchronous wrapper around [PLEntryNotificationOperatorComposition.InitNotificationTimerWithWorkQueueWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (p PLEntryNotificationOperatorComposition) InitNotificationTimerWithWorkQueueWithBlockSync(ctx context.Context, queue objectivec.IObject) error {
	done := make(chan struct{}, 1)
	p.InitNotificationTimerWithWorkQueueWithBlock(queue, func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// InitNotificationTimerWithWorkQueueWithMaxIntervalWithBlockSync is a synchronous wrapper around [PLEntryNotificationOperatorComposition.InitNotificationTimerWithWorkQueueWithMaxIntervalWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (p PLEntryNotificationOperatorComposition) InitNotificationTimerWithWorkQueueWithMaxIntervalWithBlockSync(ctx context.Context, queue objectivec.IObject, interval float64) error {
	done := make(chan struct{}, 1)
	p.InitNotificationTimerWithWorkQueueWithMaxIntervalWithBlock(queue, interval, func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// InitWithOperatorForEntryKeyForUpdateOrInsertWithBlockSync is a synchronous wrapper around [PLEntryNotificationOperatorComposition.InitWithOperatorForEntryKeyForUpdateOrInsertWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (p PLEntryNotificationOperatorComposition) InitWithOperatorForEntryKeyForUpdateOrInsertWithBlockSync(ctx context.Context, operator objectivec.IObject, key objectivec.IObject, insert int16) error {
	done := make(chan struct{}, 1)
	p.InitWithOperatorForEntryKeyForUpdateOrInsertWithBlock(operator, key, insert, func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// InitWithOperatorForEntryKeyForUpdateOrInsertWithFilterWithBlockSync is a synchronous wrapper around [PLEntryNotificationOperatorComposition.InitWithOperatorForEntryKeyForUpdateOrInsertWithFilterWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (p PLEntryNotificationOperatorComposition) InitWithOperatorForEntryKeyForUpdateOrInsertWithFilterWithBlockSync(ctx context.Context, operator objectivec.IObject, key objectivec.IObject, insert int16, filter objectivec.IObject) error {
	done := make(chan struct{}, 1)
	p.InitWithOperatorForEntryKeyForUpdateOrInsertWithFilterWithBlock(operator, key, insert, filter, func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// InitWithOperatorForEntryKeyWithBlockSync is a synchronous wrapper around [PLEntryNotificationOperatorComposition.InitWithOperatorForEntryKeyWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (p PLEntryNotificationOperatorComposition) InitWithOperatorForEntryKeyWithBlockSync(ctx context.Context, operator objectivec.IObject, key objectivec.IObject) error {
	done := make(chan struct{}, 1)
	p.InitWithOperatorForEntryKeyWithBlock(operator, key, func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// InitWithOperatorForEntryKeyWithFilterWithBlockSync is a synchronous wrapper around [PLEntryNotificationOperatorComposition.InitWithOperatorForEntryKeyWithFilterWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (p PLEntryNotificationOperatorComposition) InitWithOperatorForEntryKeyWithFilterWithBlockSync(ctx context.Context, operator objectivec.IObject, key objectivec.IObject, filter objectivec.IObject) error {
	done := make(chan struct{}, 1)
	p.InitWithOperatorForEntryKeyWithFilterWithBlock(operator, key, filter, func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// InitWithWorkQueueForEntryKeyForUpdateOrInsertWithBlockSync is a synchronous wrapper around [PLEntryNotificationOperatorComposition.InitWithWorkQueueForEntryKeyForUpdateOrInsertWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (p PLEntryNotificationOperatorComposition) InitWithWorkQueueForEntryKeyForUpdateOrInsertWithBlockSync(ctx context.Context, queue objectivec.IObject, key objectivec.IObject, insert int16) error {
	done := make(chan struct{}, 1)
	p.InitWithWorkQueueForEntryKeyForUpdateOrInsertWithBlock(queue, key, insert, func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// InitWithWorkQueueForEntryKeyForUpdateOrInsertWithFilterWithBlockSync is a synchronous wrapper around [PLEntryNotificationOperatorComposition.InitWithWorkQueueForEntryKeyForUpdateOrInsertWithFilterWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (p PLEntryNotificationOperatorComposition) InitWithWorkQueueForEntryKeyForUpdateOrInsertWithFilterWithBlockSync(ctx context.Context, queue objectivec.IObject, key objectivec.IObject, insert int16, filter objectivec.IObject) error {
	done := make(chan struct{}, 1)
	p.InitWithWorkQueueForEntryKeyForUpdateOrInsertWithFilterWithBlock(queue, key, insert, filter, func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// InitWithWorkQueueForEntryKeyWithBlockSync is a synchronous wrapper around [PLEntryNotificationOperatorComposition.InitWithWorkQueueForEntryKeyWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (p PLEntryNotificationOperatorComposition) InitWithWorkQueueForEntryKeyWithBlockSync(ctx context.Context, queue objectivec.IObject, key objectivec.IObject) error {
	done := make(chan struct{}, 1)
	p.InitWithWorkQueueForEntryKeyWithBlock(queue, key, func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// InitWithWorkQueueForEntryKeyWithFilterWithBlockSync is a synchronous wrapper around [PLEntryNotificationOperatorComposition.InitWithWorkQueueForEntryKeyWithFilterWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (p PLEntryNotificationOperatorComposition) InitWithWorkQueueForEntryKeyWithFilterWithBlockSync(ctx context.Context, queue objectivec.IObject, key objectivec.IObject, filter objectivec.IObject) error {
	done := make(chan struct{}, 1)
	p.InitWithWorkQueueForEntryKeyWithFilterWithBlock(queue, key, filter, func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// CanSleepEntryNotificationWithOperatorWithBlockSync is a synchronous wrapper around [PLEntryNotificationOperatorComposition.CanSleepEntryNotificationWithOperatorWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (pc PLEntryNotificationOperatorCompositionClass) CanSleepEntryNotificationWithOperatorWithBlockSync(ctx context.Context, operator objectivec.IObject) error {
	done := make(chan struct{}, 1)
	pc.CanSleepEntryNotificationWithOperatorWithBlock(operator, func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// CanSleepEntryNotificationWithWorkQueueWithBlockSync is a synchronous wrapper around [PLEntryNotificationOperatorComposition.CanSleepEntryNotificationWithWorkQueueWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (pc PLEntryNotificationOperatorCompositionClass) CanSleepEntryNotificationWithWorkQueueWithBlockSync(ctx context.Context, queue objectivec.IObject) error {
	done := make(chan struct{}, 1)
	pc.CanSleepEntryNotificationWithWorkQueueWithBlock(queue, func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// DisplayOffNotificationWithOperatorWithBlockSync is a synchronous wrapper around [PLEntryNotificationOperatorComposition.DisplayOffNotificationWithOperatorWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (pc PLEntryNotificationOperatorCompositionClass) DisplayOffNotificationWithOperatorWithBlockSync(ctx context.Context, operator objectivec.IObject) error {
	done := make(chan struct{}, 1)
	pc.DisplayOffNotificationWithOperatorWithBlock(operator, func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// DisplayOnNotificationWithOperatorWithBlockSync is a synchronous wrapper around [PLEntryNotificationOperatorComposition.DisplayOnNotificationWithOperatorWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (pc PLEntryNotificationOperatorCompositionClass) DisplayOnNotificationWithOperatorWithBlockSync(ctx context.Context, operator objectivec.IObject) error {
	done := make(chan struct{}, 1)
	pc.DisplayOnNotificationWithOperatorWithBlock(operator, func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// LuxEntryNotificationWithOperatorWithBlockSync is a synchronous wrapper around [PLEntryNotificationOperatorComposition.LuxEntryNotificationWithOperatorWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (pc PLEntryNotificationOperatorCompositionClass) LuxEntryNotificationWithOperatorWithBlockSync(ctx context.Context, operator objectivec.IObject) error {
	done := make(chan struct{}, 1)
	pc.LuxEntryNotificationWithOperatorWithBlock(operator, func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// SignificantBatteryChangeNotificationWithOperatorWithBlockSync is a synchronous wrapper around [PLEntryNotificationOperatorComposition.SignificantBatteryChangeNotificationWithOperatorWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (pc PLEntryNotificationOperatorCompositionClass) SignificantBatteryChangeNotificationWithOperatorWithBlockSync(ctx context.Context, operator objectivec.IObject) error {
	done := make(chan struct{}, 1)
	pc.SignificantBatteryChangeNotificationWithOperatorWithBlock(operator, func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// SignificantBatteryChangeNotificationWithOperatorWithMaxIntervalInSecsWithBlockSync is a synchronous wrapper around [PLEntryNotificationOperatorComposition.SignificantBatteryChangeNotificationWithOperatorWithMaxIntervalInSecsWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (pc PLEntryNotificationOperatorCompositionClass) SignificantBatteryChangeNotificationWithOperatorWithMaxIntervalInSecsWithBlockSync(ctx context.Context, operator objectivec.IObject, secs float64) error {
	done := make(chan struct{}, 1)
	pc.SignificantBatteryChangeNotificationWithOperatorWithMaxIntervalInSecsWithBlock(operator, secs, func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// SleepEntryNotificationWithOperatorWithBlockSync is a synchronous wrapper around [PLEntryNotificationOperatorComposition.SleepEntryNotificationWithOperatorWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (pc PLEntryNotificationOperatorCompositionClass) SleepEntryNotificationWithOperatorWithBlockSync(ctx context.Context, operator objectivec.IObject) error {
	done := make(chan struct{}, 1)
	pc.SleepEntryNotificationWithOperatorWithBlock(operator, func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// SmcPowerAccumulatedNotificationWithOperatorWithBlockSync is a synchronous wrapper around [PLEntryNotificationOperatorComposition.SmcPowerAccumulatedNotificationWithOperatorWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (pc PLEntryNotificationOperatorCompositionClass) SmcPowerAccumulatedNotificationWithOperatorWithBlockSync(ctx context.Context, operator objectivec.IObject) error {
	done := make(chan struct{}, 1)
	pc.SmcPowerAccumulatedNotificationWithOperatorWithBlock(operator, func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// SmcThermalInstantNotificationWithOperatorWithBlockSync is a synchronous wrapper around [PLEntryNotificationOperatorComposition.SmcThermalInstantNotificationWithOperatorWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (pc PLEntryNotificationOperatorCompositionClass) SmcThermalInstantNotificationWithOperatorWithBlockSync(ctx context.Context, operator objectivec.IObject) error {
	done := make(chan struct{}, 1)
	pc.SmcThermalInstantNotificationWithOperatorWithBlock(operator, func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// WakeEntryNotificationWithOperatorWithBlockSync is a synchronous wrapper around [PLEntryNotificationOperatorComposition.WakeEntryNotificationWithOperatorWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (pc PLEntryNotificationOperatorCompositionClass) WakeEntryNotificationWithOperatorWithBlockSync(ctx context.Context, operator objectivec.IObject) error {
	done := make(chan struct{}, 1)
	pc.WakeEntryNotificationWithOperatorWithBlock(operator, func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// WakeEntryNotificationWithWorkQueueWithBlockSync is a synchronous wrapper around [PLEntryNotificationOperatorComposition.WakeEntryNotificationWithWorkQueueWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (pc PLEntryNotificationOperatorCompositionClass) WakeEntryNotificationWithWorkQueueWithBlockSync(ctx context.Context, queue objectivec.IObject) error {
	done := make(chan struct{}, 1)
	pc.WakeEntryNotificationWithWorkQueueWithBlock(queue, func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
