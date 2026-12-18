// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTKPTriggerTime] class.
var (
	_DTKPTriggerTimeClass     DTKPTriggerTimeClass
	_DTKPTriggerTimeClassOnce sync.Once
)

func getDTKPTriggerTimeClass() DTKPTriggerTimeClass {
	_DTKPTriggerTimeClassOnce.Do(func() {
		_DTKPTriggerTimeClass = DTKPTriggerTimeClass{class: objc.GetClass("DTKPTriggerTime")}
	})
	return _DTKPTriggerTimeClass
}

// GetDTKPTriggerTimeClass returns the class object for DTKPTriggerTime.
func GetDTKPTriggerTimeClass() DTKPTriggerTimeClass {
	return getDTKPTriggerTimeClass()
}

type DTKPTriggerTimeClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTKPTriggerTimeClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTKPTriggerTimeClass) Alloc() DTKPTriggerTime {
	rv := objc.SendIfResponds[DTKPTriggerTime](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DTKPTriggerTime._configureTimerActionIDPeriodUserData]
//   - [DTKPTriggerTime._recordConfigWordsIntoBuffer]
//   - [DTKPTriggerTime._timerIDAlloc]
//   - [DTKPTriggerTime._timerIDDdealloc]
//   - [DTKPTriggerTime.ProfileEveryThread]
//   - [DTKPTriggerTime.SetProfileEveryThread]
//   - [DTKPTriggerTime.SampleRate]
//   - [DTKPTriggerTime.SetSampleRate]
//   - [DTKPTriggerTime.TimerID]
type DTKPTriggerTime struct {
	DTKPTrigger
}

// DTKPTriggerTimeFromID constructs a [DTKPTriggerTime] from an objc.ID.
func DTKPTriggerTimeFromID(id objc.ID) DTKPTriggerTime {
	return DTKPTriggerTime{DTKPTrigger: DTKPTriggerFromID(id)}
}

// Ensure DTKPTriggerTime implements IDTKPTriggerTime.
var _ IDTKPTriggerTime = DTKPTriggerTime{}

// An interface definition for the [DTKPTriggerTime] class.
//
// # Methods
//
//   - [IDTKPTriggerTime._configureTimerActionIDPeriodUserData]
//   - [IDTKPTriggerTime._recordConfigWordsIntoBuffer]
//   - [IDTKPTriggerTime._timerIDAlloc]
//   - [IDTKPTriggerTime._timerIDDdealloc]
//   - [IDTKPTriggerTime.ProfileEveryThread]
//   - [IDTKPTriggerTime.SetProfileEveryThread]
//   - [IDTKPTriggerTime.SampleRate]
//   - [IDTKPTriggerTime.SetSampleRate]
//   - [IDTKPTriggerTime.TimerID]
type IDTKPTriggerTime interface {
	IDTKPTrigger

	// Topic: Methods

	_configureTimerActionIDPeriodUserData(timer uint32, id uint32, period uint64, data uint32) int32
	_recordConfigWordsIntoBuffer(buffer *uint64) uint64
	_timerIDAlloc() uint32
	_timerIDDdealloc(iDDdealloc uint32)
	ProfileEveryThread() bool
	SetProfileEveryThread(value bool)
	SampleRate() uint64
	SetSampleRate(value uint64)
	TimerID() uint32
}

// Init initializes the instance.
func (d DTKPTriggerTime) Init() DTKPTriggerTime {
	rv := objc.SendIfResponds[DTKPTriggerTime](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTKPTriggerTime) Autorelease() DTKPTriggerTime {
	rv := objc.SendIfResponds[DTKPTriggerTime](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTKPTriggerTime creates a new DTKPTriggerTime instance.
func NewDTKPTriggerTime() DTKPTriggerTime {
	class := getDTKPTriggerTimeClass()
	rv := objc.SendIfResponds[DTKPTriggerTime](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDTKPTriggerTimeWithCounterAllocatorProviderRecountConfiguration(provider objectivec.IObject, configuration objectivec.IObject) DTKPTriggerTime {
	instance := getDTKPTriggerTimeClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCounterAllocatorProvider:recountConfiguration:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DTKPTriggerTime{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCounterAllocatorProvider:recountConfiguration:"), provider, configuration)
	return DTKPTriggerTimeFromID(rv)
}

func (d DTKPTriggerTime) _configureTimerActionIDPeriodUserData(timer uint32, id uint32, period uint64, data uint32) int32 {
	rv := objc.SendIfResponds[int32](d.ID, objc.Sel("_configureTimer:actionID:period:userData:"), timer, id, period, data)
	return rv
}

// ConfigureTimerActionIDPeriodUserData is an exported wrapper for the private method _configureTimerActionIDPeriodUserData.
func (d DTKPTriggerTime) ConfigureTimerActionIDPeriodUserData(timer uint32, id uint32, period uint64, data uint32) (int32, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_configureTimer:actionID:period:userData:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_configureTimer:actionID:period:userData:"}
		return 0, err
	}
	return d._configureTimerActionIDPeriodUserData(timer, id, period, data), nil
}

// CanConfigureTimerActionIDPeriodUserData reports whether the receiver responds to the private selector _configureTimer:actionID:period:userData:.
func (d DTKPTriggerTime) CanConfigureTimerActionIDPeriodUserData() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_configureTimer:actionID:period:userData:"))
}
func (d DTKPTriggerTime) _recordConfigWordsIntoBuffer(buffer *uint64) uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("_recordConfigWordsIntoBuffer:"), unsafe.Pointer(buffer))
	return rv
}

// RecordConfigWordsIntoBuffer is an exported wrapper for the private method _recordConfigWordsIntoBuffer.
func (d DTKPTriggerTime) RecordConfigWordsIntoBuffer(buffer *uint64) (uint64, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_recordConfigWordsIntoBuffer:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_recordConfigWordsIntoBuffer:"}
		return 0, err
	}
	return d._recordConfigWordsIntoBuffer(buffer), nil
}

// CanRecordConfigWordsIntoBuffer reports whether the receiver responds to the private selector _recordConfigWordsIntoBuffer:.
func (d DTKPTriggerTime) CanRecordConfigWordsIntoBuffer() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_recordConfigWordsIntoBuffer:"))
}
func (d DTKPTriggerTime) _timerIDAlloc() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("_timerIDAlloc"))
	return rv
}

// TimerIDAlloc is an exported wrapper for the private method _timerIDAlloc.
func (d DTKPTriggerTime) TimerIDAlloc() (uint32, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_timerIDAlloc")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_timerIDAlloc"}
		return 0, err
	}
	return d._timerIDAlloc(), nil
}

// CanTimerIDAlloc reports whether the receiver responds to the private selector _timerIDAlloc.
func (d DTKPTriggerTime) CanTimerIDAlloc() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_timerIDAlloc"))
}
func (d DTKPTriggerTime) _timerIDDdealloc(iDDdealloc uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_timerIDDdealloc:"), iDDdealloc)
}

// TimerIDDdealloc is an exported wrapper for the private method _timerIDDdealloc.
func (d DTKPTriggerTime) TimerIDDdealloc(iDDdealloc uint32) error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_timerIDDdealloc:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_timerIDDdealloc:"}
		return err
	}
	d._timerIDDdealloc(iDDdealloc)
	return nil
}

// CanTimerIDDdealloc reports whether the receiver responds to the private selector _timerIDDdealloc:.
func (d DTKPTriggerTime) CanTimerIDDdealloc() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_timerIDDdealloc:"))
}

func (d DTKPTriggerTime) ProfileEveryThread() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("profileEveryThread"))
	return rv
}
func (d DTKPTriggerTime) SetProfileEveryThread(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setProfileEveryThread:"), value)
}
func (d DTKPTriggerTime) SampleRate() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("sampleRate"))
	return rv
}
func (d DTKPTriggerTime) SetSampleRate(value uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setSampleRate:"), value)
}
func (d DTKPTriggerTime) TimerID() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("timerID"))
	return rv
}
