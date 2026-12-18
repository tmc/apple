// Code generated from Apple documentation for symbolication. DO NOT EDIT.

package symbolication

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VMUSampler] class.
var (
	_VMUSamplerClass     VMUSamplerClass
	_VMUSamplerClassOnce sync.Once
)

func getVMUSamplerClass() VMUSamplerClass {
	_VMUSamplerClassOnce.Do(func() {
		_VMUSamplerClass = VMUSamplerClass{class: objc.GetClass("VMUSampler")}
	})
	return _VMUSamplerClass
}

// GetVMUSamplerClass returns the class object for VMUSampler.
func GetVMUSamplerClass() VMUSamplerClass {
	return getVMUSamplerClass()
}

type VMUSamplerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (vc VMUSamplerClass) Class() objc.Class {
	return vc.class
}

// Alloc allocates memory for a new instance of the class.
func (vc VMUSamplerClass) Alloc() VMUSampler {
	rv := objc.SendIfResponds[VMUSampler](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [VMUSampler._checkDispatchThreadLimits]
//   - [VMUSampler._fixupStacks]
//   - [VMUSampler._runSamplingThread]
//   - [VMUSampler.Delegate]
//   - [VMUSampler.DispatchQueueNameForSerialNumber]
//   - [VMUSampler.DispatchQueueNameForSerialNumberReturnedConcurrentFlagReturnedThreadId]
//   - [VMUSampler.FlushData]
//   - [VMUSampler.ForceStop]
//   - [VMUSampler.FormatFrameShowBinaryImage]
//   - [VMUSampler.InitializeSamplingContextWithOptions]
//   - [VMUSampler.MainThread]
//   - [VMUSampler.OutputString]
//   - [VMUSampler.Pid]
//   - [VMUSampler.PreloadSymbols]
//   - [VMUSampler.PrintRecursiveBacktraceThreadIndex]
//   - [VMUSampler.RecordSampleToTimestampThreadClearMemoryCache]
//   - [VMUSampler.SampleAllThreadsOnce]
//   - [VMUSampler.SampleCount]
//   - [VMUSampler.SampleForDurationInterval]
//   - [VMUSampler.SampleLimit]
//   - [VMUSampler.SampleThread]
//   - [VMUSampler.SampleThreadWithOptions]
//   - [VMUSampler.Samples]
//   - [VMUSampler.SamplingInterval]
//   - [VMUSampler.SetDelegate]
//   - [VMUSampler.SetRecordThreadStates]
//   - [VMUSampler.SetSampleLimit]
//   - [VMUSampler.SetSamplingInterval]
//   - [VMUSampler.SetSymbolicator]
//   - [VMUSampler.SetTimeLimit]
//   - [VMUSampler.SetUpForFormatFrame]
//   - [VMUSampler.Start]
//   - [VMUSampler.Stop]
//   - [VMUSampler.StopSampling]
//   - [VMUSampler.StopSamplingAndReturnCallNode]
//   - [VMUSampler.Symbolicator]
//   - [VMUSampler.ThreadDescriptionStringForBacktraceReturnedAddress]
//   - [VMUSampler.ThreadNameForThread]
//   - [VMUSampler.ThreadNameForThreadReturnedThreadIdReturnedDispatchQueueSerialNum]
//   - [VMUSampler.TimeLimit]
//   - [VMUSampler.WaitUntilDone]
//   - [VMUSampler.WasAllRecursionPreviouslyPrinted]
//   - [VMUSampler.WriteOutputAppend]
//   - [VMUSampler.InitWithPID]
//   - [VMUSampler.InitWithPIDOptions]
//   - [VMUSampler.InitWithPIDOrTaskOptions]
//   - [VMUSampler.InitWithPIDTaskProcessNameIs64BitOptions]
//   - [VMUSampler.InitWithTask]
//   - [VMUSampler.InitWithTaskOptions]
type VMUSampler struct {
	objectivec.Object
}

// VMUSamplerFromID constructs a [VMUSampler] from an objc.ID.
func VMUSamplerFromID(id objc.ID) VMUSampler {
	return VMUSampler{objectivec.Object{ID: id}}
}

// Ensure VMUSampler implements IVMUSampler.
var _ IVMUSampler = VMUSampler{}

// An interface definition for the [VMUSampler] class.
//
// # Methods
//
//   - [IVMUSampler._checkDispatchThreadLimits]
//   - [IVMUSampler._fixupStacks]
//   - [IVMUSampler._runSamplingThread]
//   - [IVMUSampler.Delegate]
//   - [IVMUSampler.DispatchQueueNameForSerialNumber]
//   - [IVMUSampler.DispatchQueueNameForSerialNumberReturnedConcurrentFlagReturnedThreadId]
//   - [IVMUSampler.FlushData]
//   - [IVMUSampler.ForceStop]
//   - [IVMUSampler.FormatFrameShowBinaryImage]
//   - [IVMUSampler.InitializeSamplingContextWithOptions]
//   - [IVMUSampler.MainThread]
//   - [IVMUSampler.OutputString]
//   - [IVMUSampler.Pid]
//   - [IVMUSampler.PreloadSymbols]
//   - [IVMUSampler.PrintRecursiveBacktraceThreadIndex]
//   - [IVMUSampler.RecordSampleToTimestampThreadClearMemoryCache]
//   - [IVMUSampler.SampleAllThreadsOnce]
//   - [IVMUSampler.SampleCount]
//   - [IVMUSampler.SampleForDurationInterval]
//   - [IVMUSampler.SampleLimit]
//   - [IVMUSampler.SampleThread]
//   - [IVMUSampler.SampleThreadWithOptions]
//   - [IVMUSampler.Samples]
//   - [IVMUSampler.SamplingInterval]
//   - [IVMUSampler.SetDelegate]
//   - [IVMUSampler.SetRecordThreadStates]
//   - [IVMUSampler.SetSampleLimit]
//   - [IVMUSampler.SetSamplingInterval]
//   - [IVMUSampler.SetSymbolicator]
//   - [IVMUSampler.SetTimeLimit]
//   - [IVMUSampler.SetUpForFormatFrame]
//   - [IVMUSampler.Start]
//   - [IVMUSampler.Stop]
//   - [IVMUSampler.StopSampling]
//   - [IVMUSampler.StopSamplingAndReturnCallNode]
//   - [IVMUSampler.Symbolicator]
//   - [IVMUSampler.ThreadDescriptionStringForBacktraceReturnedAddress]
//   - [IVMUSampler.ThreadNameForThread]
//   - [IVMUSampler.ThreadNameForThreadReturnedThreadIdReturnedDispatchQueueSerialNum]
//   - [IVMUSampler.TimeLimit]
//   - [IVMUSampler.WaitUntilDone]
//   - [IVMUSampler.WasAllRecursionPreviouslyPrinted]
//   - [IVMUSampler.WriteOutputAppend]
//   - [IVMUSampler.InitWithPID]
//   - [IVMUSampler.InitWithPIDOptions]
//   - [IVMUSampler.InitWithPIDOrTaskOptions]
//   - [IVMUSampler.InitWithPIDTaskProcessNameIs64BitOptions]
//   - [IVMUSampler.InitWithTask]
//   - [IVMUSampler.InitWithTaskOptions]
type IVMUSampler interface {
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
	RecordSampleToTimestampThreadClearMemoryCache(to objectivec.IObject, timestamp uint64, thread uint32, cache bool) uint64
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
	InitWithPID(pid int32) VMUSampler
	InitWithPIDOptions(pid int32, options uint64) VMUSampler
	InitWithPIDOrTaskOptions(pid int32, task uint32, options uint64) VMUSampler
	InitWithPIDTaskProcessNameIs64BitOptions(pid int32, task uint32, name objectivec.IObject, bit bool, options uint64) VMUSampler
	InitWithTask(task uint32) VMUSampler
	InitWithTaskOptions(task uint32, options uint64) VMUSampler
}

// Init initializes the instance.
func (v VMUSampler) Init() VMUSampler {
	rv := objc.SendIfResponds[VMUSampler](v.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (v VMUSampler) Autorelease() VMUSampler {
	rv := objc.SendIfResponds[VMUSampler](v.ID, objc.Sel("autorelease"))
	return rv
}

// NewVMUSampler creates a new VMUSampler instance.
func NewVMUSampler() VMUSampler {
	class := getVMUSamplerClass()
	rv := objc.SendIfResponds[VMUSampler](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewVMUSamplerWithPID(pid int32) VMUSampler {
	instance := getVMUSamplerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithPID:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUSampler{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithPID:"), pid)
	return VMUSamplerFromID(rv)
}

func NewVMUSamplerWithPIDOptions(pid int32, options uint64) VMUSampler {
	instance := getVMUSamplerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithPID:options:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUSampler{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithPID:options:"), pid, options)
	return VMUSamplerFromID(rv)
}

func NewVMUSamplerWithPIDOrTaskOptions(pid int32, task uint32, options uint64) VMUSampler {
	instance := getVMUSamplerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithPID:orTask:options:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUSampler{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithPID:orTask:options:"), pid, task, options)
	return VMUSamplerFromID(rv)
}

func NewVMUSamplerWithPIDTaskProcessNameIs64BitOptions(pid int32, task uint32, name objectivec.IObject, bit bool, options uint64) VMUSampler {
	instance := getVMUSamplerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithPID:task:processName:is64Bit:options:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUSampler{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithPID:task:processName:is64Bit:options:"), pid, task, name, bit, options)
	return VMUSamplerFromID(rv)
}

func NewVMUSamplerWithTask(task uint32) VMUSampler {
	instance := getVMUSamplerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithTask:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUSampler{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithTask:"), task)
	return VMUSamplerFromID(rv)
}

func NewVMUSamplerWithTaskOptions(task uint32, options uint64) VMUSampler {
	instance := getVMUSamplerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithTask:options:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUSampler{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithTask:options:"), task, options)
	return VMUSamplerFromID(rv)
}

func (v VMUSampler) _checkDispatchThreadLimits() {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_checkDispatchThreadLimits"))
}

// CheckDispatchThreadLimits is an exported wrapper for the private method _checkDispatchThreadLimits.
func (v VMUSampler) CheckDispatchThreadLimits() error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_checkDispatchThreadLimits")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_checkDispatchThreadLimits"}
		return err
	}
	v._checkDispatchThreadLimits()
	return nil
}

// CanCheckDispatchThreadLimits reports whether the receiver responds to the private selector _checkDispatchThreadLimits.
func (v VMUSampler) CanCheckDispatchThreadLimits() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_checkDispatchThreadLimits"))
}
func (v VMUSampler) _fixupStacks(stacks objectivec.IObject) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_fixupStacks:"), stacks)
}

// FixupStacks is an exported wrapper for the private method _fixupStacks.
func (v VMUSampler) FixupStacks(stacks objectivec.IObject) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_fixupStacks:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_fixupStacks:"}
		return err
	}
	v._fixupStacks(stacks)
	return nil
}

// CanFixupStacks reports whether the receiver responds to the private selector _fixupStacks:.
func (v VMUSampler) CanFixupStacks() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_fixupStacks:"))
}
func (v VMUSampler) _runSamplingThread() {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_runSamplingThread"))
}

// RunSamplingThread is an exported wrapper for the private method _runSamplingThread.
func (v VMUSampler) RunSamplingThread() error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_runSamplingThread")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_runSamplingThread"}
		return err
	}
	v._runSamplingThread()
	return nil
}

// CanRunSamplingThread reports whether the receiver responds to the private selector _runSamplingThread.
func (v VMUSampler) CanRunSamplingThread() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_runSamplingThread"))
}
func (v VMUSampler) Delegate() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("delegate"))
	return objectivec.Object{ID: rv}
}
func (v VMUSampler) DispatchQueueNameForSerialNumber(number uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("dispatchQueueNameForSerialNumber:"), number)
	return objectivec.Object{ID: rv}
}
func (v VMUSampler) DispatchQueueNameForSerialNumberReturnedConcurrentFlagReturnedThreadId(number uint64, flag *bool, id *uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("dispatchQueueNameForSerialNumber:returnedConcurrentFlag:returnedThreadId:"), number, flag, unsafe.Pointer(id))
	return objectivec.Object{ID: rv}
}
func (v VMUSampler) FlushData() {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("flushData"))
}
func (v VMUSampler) ForceStop() {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("forceStop"))
}
func (v VMUSampler) FormatFrameShowBinaryImage(frame uint64, image bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("formatFrame:showBinaryImage:"), frame, image)
	return objectivec.Object{ID: rv}
}
func (v VMUSampler) InitializeSamplingContextWithOptions(options int32) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("initializeSamplingContextWithOptions:"), options)
}
func (v VMUSampler) MainThread() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("mainThread"))
	return rv
}
func (v VMUSampler) OutputString() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("outputString"))
	return objectivec.Object{ID: rv}
}
func (v VMUSampler) Pid() int32 {
	rv := objc.SendIfResponds[int32](v.ID, objc.Sel("pid"))
	return rv
}
func (v VMUSampler) PreloadSymbols() {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("preloadSymbols"))
}
func (v VMUSampler) PrintRecursiveBacktraceThreadIndex(backtrace objectivec.IObject, index uint32) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("printRecursiveBacktrace:threadIndex:"), backtrace, index)
}
func (v VMUSampler) RecordSampleToTimestampThreadClearMemoryCache(to objectivec.IObject, timestamp uint64, thread uint32, cache bool) uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("recordSampleTo:timestamp:thread:clearMemoryCache:"), to, timestamp, thread, cache)
	return rv
}
func (v VMUSampler) SampleAllThreadsOnce() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("sampleAllThreadsOnce"))
	return objectivec.Object{ID: rv}
}
func (v VMUSampler) SampleCount() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("sampleCount"))
	return rv
}
func (v VMUSampler) SampleForDurationInterval(duration uint32, interval uint32) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("sampleForDuration:interval:"), duration, interval)
}
func (v VMUSampler) SampleLimit() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("sampleLimit"))
	return rv
}
func (v VMUSampler) SampleThread(thread uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("sampleThread:"), thread)
	return objectivec.Object{ID: rv}
}
func (v VMUSampler) SampleThreadWithOptions(thread uint32, options int32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("sampleThread:withOptions:"), thread, options)
	return objectivec.Object{ID: rv}
}
func (v VMUSampler) Samples() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("samples"))
	return objectivec.Object{ID: rv}
}
func (v VMUSampler) SamplingInterval() float64 {
	rv := objc.SendIfResponds[float64](v.ID, objc.Sel("samplingInterval"))
	return rv
}
func (v VMUSampler) SetDelegate(delegate objectivec.IObject) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setDelegate:"), delegate)
}
func (v VMUSampler) SetRecordThreadStates(states bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setRecordThreadStates:"), states)
}
func (v VMUSampler) SetSampleLimit(limit uint32) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setSampleLimit:"), limit)
}
func (v VMUSampler) SetSamplingInterval(interval float64) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setSamplingInterval:"), interval)
}
func (v VMUSampler) SetSymbolicator(symbolicator CSTypeRef) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setSymbolicator:"), symbolicator)
}
func (v VMUSampler) SetTimeLimit(limit float64) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setTimeLimit:"), limit)
}
func (v VMUSampler) SetUpForFormatFrame(frame uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("setUpForFormatFrame:"), frame)
	return objectivec.Object{ID: rv}
}
func (v VMUSampler) Start() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("start"))
	return rv
}
func (v VMUSampler) Stop() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("stop"))
	return rv
}
func (v VMUSampler) StopSampling() {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("stopSampling"))
}
func (v VMUSampler) StopSamplingAndReturnCallNode() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("stopSamplingAndReturnCallNode"))
	return objectivec.Object{ID: rv}
}
func (v VMUSampler) Symbolicator() CSTypeRef {
	rv := objc.SendIfResponds[CSTypeRef](v.ID, objc.Sel("symbolicator"))
	return CSTypeRef(rv)
}
func (v VMUSampler) ThreadDescriptionStringForBacktraceReturnedAddress(backtrace objectivec.IObject, address *uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("threadDescriptionStringForBacktrace:returnedAddress:"), backtrace, unsafe.Pointer(address))
	return objectivec.Object{ID: rv}
}
func (v VMUSampler) ThreadNameForThread(thread uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("threadNameForThread:"), thread)
	return objectivec.Object{ID: rv}
}
func (v VMUSampler) ThreadNameForThreadReturnedThreadIdReturnedDispatchQueueSerialNum(thread uint32, id *uint64, num *uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("threadNameForThread:returnedThreadId:returnedDispatchQueueSerialNum:"), thread, unsafe.Pointer(id), unsafe.Pointer(num))
	return objectivec.Object{ID: rv}
}
func (v VMUSampler) TimeLimit() float64 {
	rv := objc.SendIfResponds[float64](v.ID, objc.Sel("timeLimit"))
	return rv
}
func (v VMUSampler) WaitUntilDone() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("waitUntilDone"))
	return rv
}
func (v VMUSampler) WasAllRecursionPreviouslyPrinted(printed objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("wasAllRecursionPreviouslyPrinted:"), printed)
	return rv
}
func (v VMUSampler) WriteOutputAppend(output objectivec.IObject, append_ bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("writeOutput:append:"), output, append_)
}
func (v VMUSampler) InitWithPID(pid int32) VMUSampler {
	rv := objc.SendIfResponds[VMUSampler](v.ID, objc.Sel("initWithPID:"), pid)
	return rv
}
func (v VMUSampler) InitWithPIDOptions(pid int32, options uint64) VMUSampler {
	rv := objc.SendIfResponds[VMUSampler](v.ID, objc.Sel("initWithPID:options:"), pid, options)
	return rv
}
func (v VMUSampler) InitWithPIDOrTaskOptions(pid int32, task uint32, options uint64) VMUSampler {
	rv := objc.SendIfResponds[VMUSampler](v.ID, objc.Sel("initWithPID:orTask:options:"), pid, task, options)
	return rv
}
func (v VMUSampler) InitWithPIDTaskProcessNameIs64BitOptions(pid int32, task uint32, name objectivec.IObject, bit bool, options uint64) VMUSampler {
	rv := objc.SendIfResponds[VMUSampler](v.ID, objc.Sel("initWithPID:task:processName:is64Bit:options:"), pid, task, name, bit, options)
	return rv
}
func (v VMUSampler) InitWithTask(task uint32) VMUSampler {
	rv := objc.SendIfResponds[VMUSampler](v.ID, objc.Sel("initWithTask:"), task)
	return rv
}
func (v VMUSampler) InitWithTaskOptions(task uint32, options uint64) VMUSampler {
	rv := objc.SendIfResponds[VMUSampler](v.ID, objc.Sel("initWithTask:options:"), task, options)
	return rv
}

func (_VMUSamplerClass VMUSamplerClass) SampleAllThreadsOfPID(pid int32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_VMUSamplerClass.class), objc.Sel("sampleAllThreadsOfPID:"), pid)
	return objectivec.Object{ID: rv}
}
func (_VMUSamplerClass VMUSamplerClass) SampleAllThreadsOfTask(task uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_VMUSamplerClass.class), objc.Sel("sampleAllThreadsOfTask:"), task)
	return objectivec.Object{ID: rv}
}
func (_VMUSamplerClass VMUSamplerClass) SampleAllThreadsOfTaskSymbolicate(task uint32, symbolicate bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_VMUSamplerClass.class), objc.Sel("sampleAllThreadsOfTask:symbolicate:"), task, symbolicate)
	return objectivec.Object{ID: rv}
}
