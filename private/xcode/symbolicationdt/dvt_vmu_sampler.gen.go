// Code generated from Apple documentation for symbolicationdt. DO NOT EDIT.

package symbolicationdt

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DvtVMUSampler] class.
var (
	_DvtVMUSamplerClass     DvtVMUSamplerClass
	_DvtVMUSamplerClassOnce sync.Once
)

func getDvtVMUSamplerClass() DvtVMUSamplerClass {
	_DvtVMUSamplerClassOnce.Do(func() {
		_DvtVMUSamplerClass = DvtVMUSamplerClass{class: objc.GetClass("DVT_VMUSampler")}
	})
	return _DvtVMUSamplerClass
}

// GetDvtVMUSamplerClass returns the class object for DVT_VMUSampler.
func GetDvtVMUSamplerClass() DvtVMUSamplerClass {
	return getDvtVMUSamplerClass()
}

type DvtVMUSamplerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DvtVMUSamplerClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DvtVMUSamplerClass) Alloc() DvtVMUSampler {
	rv := objc.SendIfResponds[DvtVMUSampler](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DvtVMUSampler._checkDispatchThreadLimits]
//   - [DvtVMUSampler._fixupStacks]
//   - [DvtVMUSampler._runSamplingThread]
//   - [DvtVMUSampler.Delegate]
//   - [DvtVMUSampler.DispatchQueueNameForSerialNumber]
//   - [DvtVMUSampler.DispatchQueueNameForSerialNumberReturnedConcurrentFlagReturnedThreadId]
//   - [DvtVMUSampler.FlushData]
//   - [DvtVMUSampler.ForceStop]
//   - [DvtVMUSampler.FormatFrameShowBinaryImage]
//   - [DvtVMUSampler.InitializeSamplingContextWithOptions]
//   - [DvtVMUSampler.MainThread]
//   - [DvtVMUSampler.OutputString]
//   - [DvtVMUSampler.Pid]
//   - [DvtVMUSampler.PreloadSymbols]
//   - [DvtVMUSampler.PrintRecursiveBacktraceThreadIndex]
//   - [DvtVMUSampler.RecordSampleToTimestampThread]
//   - [DvtVMUSampler.SampleAllThreadsOnce]
//   - [DvtVMUSampler.SampleCount]
//   - [DvtVMUSampler.SampleForDurationInterval]
//   - [DvtVMUSampler.SampleLimit]
//   - [DvtVMUSampler.SampleThread]
//   - [DvtVMUSampler.SampleThreadWithOptions]
//   - [DvtVMUSampler.Samples]
//   - [DvtVMUSampler.SamplingInterval]
//   - [DvtVMUSampler.SetDelegate]
//   - [DvtVMUSampler.SetRecordThreadStates]
//   - [DvtVMUSampler.SetSampleLimit]
//   - [DvtVMUSampler.SetSamplingInterval]
//   - [DvtVMUSampler.SetSymbolicator]
//   - [DvtVMUSampler.SetTimeLimit]
//   - [DvtVMUSampler.SetUpForFormatFrame]
//   - [DvtVMUSampler.Start]
//   - [DvtVMUSampler.Stop]
//   - [DvtVMUSampler.StopSampling]
//   - [DvtVMUSampler.StopSamplingAndReturnCallNode]
//   - [DvtVMUSampler.Symbolicator]
//   - [DvtVMUSampler.ThreadDescriptionStringForBacktraceReturnedAddress]
//   - [DvtVMUSampler.ThreadNameForThread]
//   - [DvtVMUSampler.ThreadNameForThreadReturnedThreadIdReturnedDispatchQueueSerialNum]
//   - [DvtVMUSampler.TimeLimit]
//   - [DvtVMUSampler.WaitUntilDone]
//   - [DvtVMUSampler.WasAllRecursionPreviouslyPrinted]
//   - [DvtVMUSampler.WriteOutputAppend]
//   - [DvtVMUSampler.InitWithPID]
//   - [DvtVMUSampler.InitWithPIDOptions]
//   - [DvtVMUSampler.InitWithPIDOrTaskOptions]
//   - [DvtVMUSampler.InitWithPIDTaskProcessNameIs64BitOptions]
//   - [DvtVMUSampler.InitWithTask]
//   - [DvtVMUSampler.InitWithTaskOptions]
type DvtVMUSampler struct {
	objectivec.Object
}

// DvtVMUSamplerFromID constructs a [DvtVMUSampler] from an objc.ID.
func DvtVMUSamplerFromID(id objc.ID) DvtVMUSampler {
	return DvtVMUSampler{objectivec.Object{ID: id}}
}

// DVT_VMUSamplerFromID is an alias for [DvtVMUSamplerFromID] for cross-framework compatibility.
func DVT_VMUSamplerFromID(id objc.ID) DvtVMUSampler { return DvtVMUSamplerFromID(id) }

// Ensure DvtVMUSampler implements IDvtVMUSampler.
var _ IDvtVMUSampler = DvtVMUSampler{}

// An interface definition for the [DvtVMUSampler] class.
//
// # Methods
//
//   - [IDvtVMUSampler._checkDispatchThreadLimits]
//   - [IDvtVMUSampler._fixupStacks]
//   - [IDvtVMUSampler._runSamplingThread]
//   - [IDvtVMUSampler.Delegate]
//   - [IDvtVMUSampler.DispatchQueueNameForSerialNumber]
//   - [IDvtVMUSampler.DispatchQueueNameForSerialNumberReturnedConcurrentFlagReturnedThreadId]
//   - [IDvtVMUSampler.FlushData]
//   - [IDvtVMUSampler.ForceStop]
//   - [IDvtVMUSampler.FormatFrameShowBinaryImage]
//   - [IDvtVMUSampler.InitializeSamplingContextWithOptions]
//   - [IDvtVMUSampler.MainThread]
//   - [IDvtVMUSampler.OutputString]
//   - [IDvtVMUSampler.Pid]
//   - [IDvtVMUSampler.PreloadSymbols]
//   - [IDvtVMUSampler.PrintRecursiveBacktraceThreadIndex]
//   - [IDvtVMUSampler.RecordSampleToTimestampThread]
//   - [IDvtVMUSampler.SampleAllThreadsOnce]
//   - [IDvtVMUSampler.SampleCount]
//   - [IDvtVMUSampler.SampleForDurationInterval]
//   - [IDvtVMUSampler.SampleLimit]
//   - [IDvtVMUSampler.SampleThread]
//   - [IDvtVMUSampler.SampleThreadWithOptions]
//   - [IDvtVMUSampler.Samples]
//   - [IDvtVMUSampler.SamplingInterval]
//   - [IDvtVMUSampler.SetDelegate]
//   - [IDvtVMUSampler.SetRecordThreadStates]
//   - [IDvtVMUSampler.SetSampleLimit]
//   - [IDvtVMUSampler.SetSamplingInterval]
//   - [IDvtVMUSampler.SetSymbolicator]
//   - [IDvtVMUSampler.SetTimeLimit]
//   - [IDvtVMUSampler.SetUpForFormatFrame]
//   - [IDvtVMUSampler.Start]
//   - [IDvtVMUSampler.Stop]
//   - [IDvtVMUSampler.StopSampling]
//   - [IDvtVMUSampler.StopSamplingAndReturnCallNode]
//   - [IDvtVMUSampler.Symbolicator]
//   - [IDvtVMUSampler.ThreadDescriptionStringForBacktraceReturnedAddress]
//   - [IDvtVMUSampler.ThreadNameForThread]
//   - [IDvtVMUSampler.ThreadNameForThreadReturnedThreadIdReturnedDispatchQueueSerialNum]
//   - [IDvtVMUSampler.TimeLimit]
//   - [IDvtVMUSampler.WaitUntilDone]
//   - [IDvtVMUSampler.WasAllRecursionPreviouslyPrinted]
//   - [IDvtVMUSampler.WriteOutputAppend]
//   - [IDvtVMUSampler.InitWithPID]
//   - [IDvtVMUSampler.InitWithPIDOptions]
//   - [IDvtVMUSampler.InitWithPIDOrTaskOptions]
//   - [IDvtVMUSampler.InitWithPIDTaskProcessNameIs64BitOptions]
//   - [IDvtVMUSampler.InitWithTask]
//   - [IDvtVMUSampler.InitWithTaskOptions]
type IDvtVMUSampler interface {
	objectivec.IObject

	// Topic: Methods

	_checkDispatchThreadLimits()
	_fixupStacks(stacks objectivec.IObject)
	_runSamplingThread()
	Delegate() objectivec.IObject
	DispatchQueueNameForSerialNumber(number uint64) objectivec.IObject
	DispatchQueueNameForSerialNumberReturnedConcurrentFlagReturnedThreadId(number uint64, flag *bool, id *uint64) objectivec.IObject
	FlushData()
	ForceStop()
	FormatFrameShowBinaryImage(frame uint64, image bool) objectivec.IObject
	InitializeSamplingContextWithOptions(options int32)
	MainThread() uint32
	OutputString() objectivec.IObject
	Pid() int32
	PreloadSymbols()
	PrintRecursiveBacktraceThreadIndex(backtrace objectivec.IObject, index uint32)
	RecordSampleToTimestampThread(to objectivec.IObject, timestamp uint64, thread uint32) uint64
	SampleAllThreadsOnce() objectivec.IObject
	SampleCount() uint32
	SampleForDurationInterval(duration uint32, interval uint32)
	SampleLimit() uint32
	SampleThread(thread uint32) objectivec.IObject
	SampleThreadWithOptions(thread uint32, options int32) objectivec.IObject
	Samples() objectivec.IObject
	SamplingInterval() float64
	SetDelegate(delegate objectivec.IObject)
	SetRecordThreadStates(states bool)
	SetSampleLimit(limit uint32)
	SetSamplingInterval(interval float64)
	SetSymbolicator(symbolicator CSTypeRef)
	SetTimeLimit(limit float64)
	SetUpForFormatFrame(frame uint64) objectivec.IObject
	Start() bool
	Stop() bool
	StopSampling()
	StopSamplingAndReturnCallNode() objectivec.IObject
	Symbolicator() CSTypeRef
	ThreadDescriptionStringForBacktraceReturnedAddress(backtrace objectivec.IObject, address *uint64) objectivec.IObject
	ThreadNameForThread(thread uint32) objectivec.IObject
	ThreadNameForThreadReturnedThreadIdReturnedDispatchQueueSerialNum(thread uint32, id *uint64, num *uint64) objectivec.IObject
	TimeLimit() float64
	WaitUntilDone() bool
	WasAllRecursionPreviouslyPrinted(printed objectivec.IObject) bool
	WriteOutputAppend(output objectivec.IObject, append_ bool)
	InitWithPID(pid int32) DvtVMUSampler
	InitWithPIDOptions(pid int32, options uint64) DvtVMUSampler
	InitWithPIDOrTaskOptions(pid int32, task uint32, options uint64) DvtVMUSampler
	InitWithPIDTaskProcessNameIs64BitOptions(pid int32, task uint32, name objectivec.IObject, bit bool, options uint64) DvtVMUSampler
	InitWithTask(task uint32) DvtVMUSampler
	InitWithTaskOptions(task uint32, options uint64) DvtVMUSampler
}

// Init initializes the instance.
func (d DvtVMUSampler) Init() DvtVMUSampler {
	rv := objc.SendIfResponds[DvtVMUSampler](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DvtVMUSampler) Autorelease() DvtVMUSampler {
	rv := objc.SendIfResponds[DvtVMUSampler](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDvtVMUSampler creates a new DvtVMUSampler instance.
func NewDvtVMUSampler() DvtVMUSampler {
	class := getDvtVMUSamplerClass()
	rv := objc.SendIfResponds[DvtVMUSampler](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDvtVMUSamplerWithPID(pid int32) DvtVMUSampler {
	instance := getDvtVMUSamplerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithPID:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUSampler{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithPID:"), pid)
	return DvtVMUSamplerFromID(rv)
}

func NewDvtVMUSamplerWithPIDOptions(pid int32, options uint64) DvtVMUSampler {
	instance := getDvtVMUSamplerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithPID:options:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUSampler{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithPID:options:"), pid, options)
	return DvtVMUSamplerFromID(rv)
}

func NewDvtVMUSamplerWithPIDOrTaskOptions(pid int32, task uint32, options uint64) DvtVMUSampler {
	instance := getDvtVMUSamplerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithPID:orTask:options:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUSampler{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithPID:orTask:options:"), pid, task, options)
	return DvtVMUSamplerFromID(rv)
}

func NewDvtVMUSamplerWithPIDTaskProcessNameIs64BitOptions(pid int32, task uint32, name objectivec.IObject, bit bool, options uint64) DvtVMUSampler {
	instance := getDvtVMUSamplerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithPID:task:processName:is64Bit:options:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUSampler{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithPID:task:processName:is64Bit:options:"), pid, task, name, bit, options)
	return DvtVMUSamplerFromID(rv)
}

func NewDvtVMUSamplerWithTask(task uint32) DvtVMUSampler {
	instance := getDvtVMUSamplerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithTask:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUSampler{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithTask:"), task)
	return DvtVMUSamplerFromID(rv)
}

func NewDvtVMUSamplerWithTaskOptions(task uint32, options uint64) DvtVMUSampler {
	instance := getDvtVMUSamplerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithTask:options:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUSampler{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithTask:options:"), task, options)
	return DvtVMUSamplerFromID(rv)
}

func (d DvtVMUSampler) _checkDispatchThreadLimits() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_checkDispatchThreadLimits"))
}

// CheckDispatchThreadLimits is an exported wrapper for the private method _checkDispatchThreadLimits.
func (d DvtVMUSampler) CheckDispatchThreadLimits() error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_checkDispatchThreadLimits")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_checkDispatchThreadLimits"}
		return err
	}
	d._checkDispatchThreadLimits()
	return nil
}

// CanCheckDispatchThreadLimits reports whether the receiver responds to the private selector _checkDispatchThreadLimits.
func (d DvtVMUSampler) CanCheckDispatchThreadLimits() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_checkDispatchThreadLimits"))
}
func (d DvtVMUSampler) _fixupStacks(stacks objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_fixupStacks:"), stacks)
}

// FixupStacks is an exported wrapper for the private method _fixupStacks.
func (d DvtVMUSampler) FixupStacks(stacks objectivec.IObject) error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_fixupStacks:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_fixupStacks:"}
		return err
	}
	d._fixupStacks(stacks)
	return nil
}

// CanFixupStacks reports whether the receiver responds to the private selector _fixupStacks:.
func (d DvtVMUSampler) CanFixupStacks() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_fixupStacks:"))
}
func (d DvtVMUSampler) _runSamplingThread() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_runSamplingThread"))
}

// RunSamplingThread is an exported wrapper for the private method _runSamplingThread.
func (d DvtVMUSampler) RunSamplingThread() error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_runSamplingThread")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_runSamplingThread"}
		return err
	}
	d._runSamplingThread()
	return nil
}

// CanRunSamplingThread reports whether the receiver responds to the private selector _runSamplingThread.
func (d DvtVMUSampler) CanRunSamplingThread() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_runSamplingThread"))
}
func (d DvtVMUSampler) Delegate() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("delegate"))
	return objectivec.Object{ID: rv}
}
func (d DvtVMUSampler) DispatchQueueNameForSerialNumber(number uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("dispatchQueueNameForSerialNumber:"), number)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUSampler) DispatchQueueNameForSerialNumberReturnedConcurrentFlagReturnedThreadId(number uint64, flag *bool, id *uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("dispatchQueueNameForSerialNumber:returnedConcurrentFlag:returnedThreadId:"), number, flag, unsafe.Pointer(id))
	return objectivec.Object{ID: rv}
}
func (d DvtVMUSampler) FlushData() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("flushData"))
}
func (d DvtVMUSampler) ForceStop() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("forceStop"))
}
func (d DvtVMUSampler) FormatFrameShowBinaryImage(frame uint64, image bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("formatFrame:showBinaryImage:"), frame, image)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUSampler) InitializeSamplingContextWithOptions(options int32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("initializeSamplingContextWithOptions:"), options)
}
func (d DvtVMUSampler) MainThread() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("mainThread"))
	return rv
}
func (d DvtVMUSampler) OutputString() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("outputString"))
	return objectivec.Object{ID: rv}
}
func (d DvtVMUSampler) Pid() int32 {
	rv := objc.SendIfResponds[int32](d.ID, objc.Sel("pid"))
	return rv
}
func (d DvtVMUSampler) PreloadSymbols() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("preloadSymbols"))
}
func (d DvtVMUSampler) PrintRecursiveBacktraceThreadIndex(backtrace objectivec.IObject, index uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("printRecursiveBacktrace:threadIndex:"), backtrace, index)
}
func (d DvtVMUSampler) RecordSampleToTimestampThread(to objectivec.IObject, timestamp uint64, thread uint32) uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("recordSampleTo:timestamp:thread:"), to, timestamp, thread)
	return rv
}
func (d DvtVMUSampler) SampleAllThreadsOnce() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("sampleAllThreadsOnce"))
	return objectivec.Object{ID: rv}
}
func (d DvtVMUSampler) SampleCount() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("sampleCount"))
	return rv
}
func (d DvtVMUSampler) SampleForDurationInterval(duration uint32, interval uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("sampleForDuration:interval:"), duration, interval)
}
func (d DvtVMUSampler) SampleLimit() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("sampleLimit"))
	return rv
}
func (d DvtVMUSampler) SampleThread(thread uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("sampleThread:"), thread)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUSampler) SampleThreadWithOptions(thread uint32, options int32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("sampleThread:withOptions:"), thread, options)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUSampler) Samples() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("samples"))
	return objectivec.Object{ID: rv}
}
func (d DvtVMUSampler) SamplingInterval() float64 {
	rv := objc.SendIfResponds[float64](d.ID, objc.Sel("samplingInterval"))
	return rv
}
func (d DvtVMUSampler) SetDelegate(delegate objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setDelegate:"), delegate)
}
func (d DvtVMUSampler) SetRecordThreadStates(states bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setRecordThreadStates:"), states)
}
func (d DvtVMUSampler) SetSampleLimit(limit uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setSampleLimit:"), limit)
}
func (d DvtVMUSampler) SetSamplingInterval(interval float64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setSamplingInterval:"), interval)
}
func (d DvtVMUSampler) SetSymbolicator(symbolicator CSTypeRef) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setSymbolicator:"), symbolicator)
}
func (d DvtVMUSampler) SetTimeLimit(limit float64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setTimeLimit:"), limit)
}
func (d DvtVMUSampler) SetUpForFormatFrame(frame uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("setUpForFormatFrame:"), frame)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUSampler) Start() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("start"))
	return rv
}
func (d DvtVMUSampler) Stop() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("stop"))
	return rv
}
func (d DvtVMUSampler) StopSampling() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("stopSampling"))
}
func (d DvtVMUSampler) StopSamplingAndReturnCallNode() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("stopSamplingAndReturnCallNode"))
	return objectivec.Object{ID: rv}
}
func (d DvtVMUSampler) Symbolicator() CSTypeRef {
	rv := objc.SendIfResponds[CSTypeRef](d.ID, objc.Sel("symbolicator"))
	return CSTypeRef(rv)
}
func (d DvtVMUSampler) ThreadDescriptionStringForBacktraceReturnedAddress(backtrace objectivec.IObject, address *uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("threadDescriptionStringForBacktrace:returnedAddress:"), backtrace, unsafe.Pointer(address))
	return objectivec.Object{ID: rv}
}
func (d DvtVMUSampler) ThreadNameForThread(thread uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("threadNameForThread:"), thread)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUSampler) ThreadNameForThreadReturnedThreadIdReturnedDispatchQueueSerialNum(thread uint32, id *uint64, num *uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("threadNameForThread:returnedThreadId:returnedDispatchQueueSerialNum:"), thread, unsafe.Pointer(id), unsafe.Pointer(num))
	return objectivec.Object{ID: rv}
}
func (d DvtVMUSampler) TimeLimit() float64 {
	rv := objc.SendIfResponds[float64](d.ID, objc.Sel("timeLimit"))
	return rv
}
func (d DvtVMUSampler) WaitUntilDone() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("waitUntilDone"))
	return rv
}
func (d DvtVMUSampler) WasAllRecursionPreviouslyPrinted(printed objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("wasAllRecursionPreviouslyPrinted:"), printed)
	return rv
}
func (d DvtVMUSampler) WriteOutputAppend(output objectivec.IObject, append_ bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("writeOutput:append:"), output, append_)
}
func (d DvtVMUSampler) InitWithPID(pid int32) DvtVMUSampler {
	rv := objc.SendIfResponds[DvtVMUSampler](d.ID, objc.Sel("initWithPID:"), pid)
	return rv
}
func (d DvtVMUSampler) InitWithPIDOptions(pid int32, options uint64) DvtVMUSampler {
	rv := objc.SendIfResponds[DvtVMUSampler](d.ID, objc.Sel("initWithPID:options:"), pid, options)
	return rv
}
func (d DvtVMUSampler) InitWithPIDOrTaskOptions(pid int32, task uint32, options uint64) DvtVMUSampler {
	rv := objc.SendIfResponds[DvtVMUSampler](d.ID, objc.Sel("initWithPID:orTask:options:"), pid, task, options)
	return rv
}
func (d DvtVMUSampler) InitWithPIDTaskProcessNameIs64BitOptions(pid int32, task uint32, name objectivec.IObject, bit bool, options uint64) DvtVMUSampler {
	rv := objc.SendIfResponds[DvtVMUSampler](d.ID, objc.Sel("initWithPID:task:processName:is64Bit:options:"), pid, task, name, bit, options)
	return rv
}
func (d DvtVMUSampler) InitWithTask(task uint32) DvtVMUSampler {
	rv := objc.SendIfResponds[DvtVMUSampler](d.ID, objc.Sel("initWithTask:"), task)
	return rv
}
func (d DvtVMUSampler) InitWithTaskOptions(task uint32, options uint64) DvtVMUSampler {
	rv := objc.SendIfResponds[DvtVMUSampler](d.ID, objc.Sel("initWithTask:options:"), task, options)
	return rv
}

func (_DvtVMUSamplerClass DvtVMUSamplerClass) SampleAllThreadsOfPID(pid int32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_DvtVMUSamplerClass.class), objc.Sel("sampleAllThreadsOfPID:"), pid)
	return objectivec.Object{ID: rv}
}
func (_DvtVMUSamplerClass DvtVMUSamplerClass) SampleAllThreadsOfTask(task uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_DvtVMUSamplerClass.class), objc.Sel("sampleAllThreadsOfTask:"), task)
	return objectivec.Object{ID: rv}
}
func (_DvtVMUSamplerClass DvtVMUSamplerClass) SampleAllThreadsOfTaskSymbolicate(task uint32, symbolicate bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_DvtVMUSamplerClass.class), objc.Sel("sampleAllThreadsOfTask:symbolicate:"), task, symbolicate)
	return objectivec.Object{ID: rv}
}
