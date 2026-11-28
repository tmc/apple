// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"context"
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DVTQueueBasedTimer] class.
var (
	_DVTQueueBasedTimerClass     DVTQueueBasedTimerClass
	_DVTQueueBasedTimerClassOnce sync.Once
)

func getDVTQueueBasedTimerClass() DVTQueueBasedTimerClass {
	_DVTQueueBasedTimerClassOnce.Do(func() {
		_DVTQueueBasedTimerClass = DVTQueueBasedTimerClass{class: objc.GetClass("DVTQueueBasedTimer")}
	})
	return _DVTQueueBasedTimerClass
}

// GetDVTQueueBasedTimerClass returns the class object for DVTQueueBasedTimer.
func GetDVTQueueBasedTimerClass() DVTQueueBasedTimerClass {
	return getDVTQueueBasedTimerClass()
}

type DVTQueueBasedTimerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DVTQueueBasedTimerClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DVTQueueBasedTimerClass) Alloc() DVTQueueBasedTimer {
	rv := objc.SendIfResponds[DVTQueueBasedTimer](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DVTQueueBasedTimer._runBlock]
//   - [DVTQueueBasedTimer.Interval]
//   - [DVTQueueBasedTimer.Pause]
//   - [DVTQueueBasedTimer.Resume]
//   - [DVTQueueBasedTimer.Running]
//   - [DVTQueueBasedTimer.Start]
//   - [DVTQueueBasedTimer.State]
//   - [DVTQueueBasedTimer.Stop]
//   - [DVTQueueBasedTimer.InitWithIntervalBlock]
//   - [DVTQueueBasedTimer.InitWithIntervalQosBlock]
type DVTQueueBasedTimer struct {
	objectivec.Object
}

// DVTQueueBasedTimerFromID constructs a [DVTQueueBasedTimer] from an objc.ID.
func DVTQueueBasedTimerFromID(id objc.ID) DVTQueueBasedTimer {
	return DVTQueueBasedTimer{objectivec.Object{ID: id}}
}

// Ensure DVTQueueBasedTimer implements IDVTQueueBasedTimer.
var _ IDVTQueueBasedTimer = DVTQueueBasedTimer{}

// An interface definition for the [DVTQueueBasedTimer] class.
//
// # Methods
//
//   - [IDVTQueueBasedTimer._runBlock]
//   - [IDVTQueueBasedTimer.Interval]
//   - [IDVTQueueBasedTimer.Pause]
//   - [IDVTQueueBasedTimer.Resume]
//   - [IDVTQueueBasedTimer.Running]
//   - [IDVTQueueBasedTimer.Start]
//   - [IDVTQueueBasedTimer.State]
//   - [IDVTQueueBasedTimer.Stop]
//   - [IDVTQueueBasedTimer.InitWithIntervalBlock]
//   - [IDVTQueueBasedTimer.InitWithIntervalQosBlock]
type IDVTQueueBasedTimer interface {
	objectivec.IObject

	// Topic: Methods

	_runBlock()
	Interval() float64
	Pause()
	Resume()
	Running() bool
	Start()
	State() uint32
	Stop()
	InitWithIntervalBlock(interval float64, block VoidHandler) DVTQueueBasedTimer
	InitWithIntervalQosBlock(interval float64, qos uint32, block VoidHandler) DVTQueueBasedTimer
}

// Init initializes the instance.
func (d DVTQueueBasedTimer) Init() DVTQueueBasedTimer {
	rv := objc.SendIfResponds[DVTQueueBasedTimer](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DVTQueueBasedTimer) Autorelease() DVTQueueBasedTimer {
	rv := objc.SendIfResponds[DVTQueueBasedTimer](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDVTQueueBasedTimer creates a new DVTQueueBasedTimer instance.
func NewDVTQueueBasedTimer() DVTQueueBasedTimer {
	class := getDVTQueueBasedTimerClass()
	rv := objc.SendIfResponds[DVTQueueBasedTimer](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (d DVTQueueBasedTimer) _runBlock() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_runBlock"))
}

// RunBlock is an exported wrapper for the private method _runBlock.
func (d DVTQueueBasedTimer) RunBlock() error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_runBlock")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_runBlock"}
		return err
	}
	d._runBlock()
	return nil
}

// CanRunBlock reports whether the receiver responds to the private selector _runBlock.
func (d DVTQueueBasedTimer) CanRunBlock() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_runBlock"))
}
func (d DVTQueueBasedTimer) Pause() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("pause"))
}
func (d DVTQueueBasedTimer) Resume() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("resume"))
}
func (d DVTQueueBasedTimer) Start() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("start"))
}
func (d DVTQueueBasedTimer) Stop() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("stop"))
}
func (d DVTQueueBasedTimer) InitWithIntervalBlock(interval float64, block VoidHandler) DVTQueueBasedTimer {
	_block1, _ := NewVoidBlock(block)
	rv := objc.SendIfResponds[DVTQueueBasedTimer](d.ID, objc.Sel("initWithInterval:block:"), interval, _block1)
	return rv
}
func (d DVTQueueBasedTimer) InitWithIntervalQosBlock(interval float64, qos uint32, block VoidHandler) DVTQueueBasedTimer {
	_block2, _ := NewVoidBlock(block)
	rv := objc.SendIfResponds[DVTQueueBasedTimer](d.ID, objc.Sel("initWithInterval:qos:block:"), interval, qos, _block2)
	return rv
}

func (d DVTQueueBasedTimer) Interval() float64 {
	rv := objc.SendIfResponds[float64](d.ID, objc.Sel("interval"))
	return rv
}
func (d DVTQueueBasedTimer) Running() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("running"))
	return rv
}
func (d DVTQueueBasedTimer) State() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("state"))
	return rv
}

// InitWithIntervalBlockSync is a synchronous wrapper around [DVTQueueBasedTimer.InitWithIntervalBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (d DVTQueueBasedTimer) InitWithIntervalBlockSync(ctx context.Context, interval float64) error {
	done := make(chan struct{}, 1)
	d.InitWithIntervalBlock(interval, func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// InitWithIntervalQosBlockSync is a synchronous wrapper around [DVTQueueBasedTimer.InitWithIntervalQosBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (d DVTQueueBasedTimer) InitWithIntervalQosBlockSync(ctx context.Context, interval float64, qos uint32) error {
	done := make(chan struct{}, 1)
	d.InitWithIntervalQosBlock(interval, qos, func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
