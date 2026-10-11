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
//   - [DvtVMUSampler.Dealloc]
//   - [DvtVMUSampler.InitializeSamplingContextWithOptions]
//   - [DvtVMUSampler._checkDispatchThreadLimits]
//   - [DvtVMUSampler.RecordSampleToTimestampThreadClearMemoryCache]
//   - [DvtVMUSampler._fixupStacks]
//   - [DvtVMUSampler._runSamplingThread]
//   - [DvtVMUSampler.SampleAllThreadsOnce]
//   - [DvtVMUSampler.SampleThread]
//   - [DvtVMUSampler.SampleThreadWithOptions]
//   - [DvtVMUSampler.Start]
//   - [DvtVMUSampler.Stop]
//   - [DvtVMUSampler.WaitUntilDone]
//   - [DvtVMUSampler.SetSamplingInterval]
//   - [DvtVMUSampler.SamplingInterval]
//   - [DvtVMUSampler.SetTimeLimit]
//   - [DvtVMUSampler.TimeLimit]
//   - [DvtVMUSampler.SetSampleLimit]
//   - [DvtVMUSampler.SampleLimit]
//   - [DvtVMUSampler.SetRecordThreadStates]
//   - [DvtVMUSampler.SetSymbolicator]
//   - [DvtVMUSampler.Symbolicator]
//   - [DvtVMUSampler.Pid]
//   - [DvtVMUSampler.Samples]
//   - [DvtVMUSampler.SampleCount]
//   - [DvtVMUSampler.FlushData]
//   - [DvtVMUSampler.MainThread]
//   - [DvtVMUSampler.ThreadNameForThreadReturnedThreadIdReturnedDispatchQueueSerialNum]
//   - [DvtVMUSampler.ThreadNameForThread]
//   - [DvtVMUSampler.DispatchQueueNameForSerialNumberReturnedConcurrentFlagReturnedThreadId]
//   - [DvtVMUSampler.DispatchQueueNameForSerialNumber]
//   - [DvtVMUSampler.ThreadDescriptionStringForBacktraceReturnedAddress]
//   - [DvtVMUSampler.SetDelegate]
//   - [DvtVMUSampler.Delegate]
//   - [DvtVMUSampler.PreloadSymbols]
//   - [DvtVMUSampler.SampleForDurationInterval]
//   - [DvtVMUSampler.StopSampling]
//   - [DvtVMUSampler.ForceStop]
//   - [DvtVMUSampler.StopSamplingAndReturnCallNode]
//   - [DvtVMUSampler.OutputString]
//   - [DvtVMUSampler.WriteOutputAppend]
//   - [DvtVMUSampler.SetUpForFormatFrame]
//   - [DvtVMUSampler.FormatFrameShowBinaryImage]
//   - [DvtVMUSampler.WasAllRecursionPreviouslyPrinted]
//   - [DvtVMUSampler.PrintRecursiveBacktraceThreadIndex]
//   - [DvtVMUSampler.InitWithPIDTaskProcessNameIs64BitOptions]
//   - [DvtVMUSampler.InitWithPIDOrTaskOptions]
//   - [DvtVMUSampler.InitWithPID]
//   - [DvtVMUSampler.InitWithTask]
//   - [DvtVMUSampler.InitWithPIDOptions]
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
//   - [IDvtVMUSampler.Dealloc]
//   - [IDvtVMUSampler.InitializeSamplingContextWithOptions]
//   - [IDvtVMUSampler._checkDispatchThreadLimits]
//   - [IDvtVMUSampler.RecordSampleToTimestampThreadClearMemoryCache]
//   - [IDvtVMUSampler._fixupStacks]
//   - [IDvtVMUSampler._runSamplingThread]
//   - [IDvtVMUSampler.SampleAllThreadsOnce]
//   - [IDvtVMUSampler.SampleThread]
//   - [IDvtVMUSampler.SampleThreadWithOptions]
//   - [IDvtVMUSampler.Start]
//   - [IDvtVMUSampler.Stop]
//   - [IDvtVMUSampler.WaitUntilDone]
//   - [IDvtVMUSampler.SetSamplingInterval]
//   - [IDvtVMUSampler.SamplingInterval]
//   - [IDvtVMUSampler.SetTimeLimit]
//   - [IDvtVMUSampler.TimeLimit]
//   - [IDvtVMUSampler.SetSampleLimit]
//   - [IDvtVMUSampler.SampleLimit]
//   - [IDvtVMUSampler.SetRecordThreadStates]
//   - [IDvtVMUSampler.SetSymbolicator]
//   - [IDvtVMUSampler.Symbolicator]
//   - [IDvtVMUSampler.Pid]
//   - [IDvtVMUSampler.Samples]
//   - [IDvtVMUSampler.SampleCount]
//   - [IDvtVMUSampler.FlushData]
//   - [IDvtVMUSampler.MainThread]
//   - [IDvtVMUSampler.ThreadNameForThreadReturnedThreadIdReturnedDispatchQueueSerialNum]
//   - [IDvtVMUSampler.ThreadNameForThread]
//   - [IDvtVMUSampler.DispatchQueueNameForSerialNumberReturnedConcurrentFlagReturnedThreadId]
//   - [IDvtVMUSampler.DispatchQueueNameForSerialNumber]
//   - [IDvtVMUSampler.ThreadDescriptionStringForBacktraceReturnedAddress]
//   - [IDvtVMUSampler.SetDelegate]
//   - [IDvtVMUSampler.Delegate]
//   - [IDvtVMUSampler.PreloadSymbols]
//   - [IDvtVMUSampler.SampleForDurationInterval]
//   - [IDvtVMUSampler.StopSampling]
//   - [IDvtVMUSampler.ForceStop]
//   - [IDvtVMUSampler.StopSamplingAndReturnCallNode]
//   - [IDvtVMUSampler.OutputString]
//   - [IDvtVMUSampler.WriteOutputAppend]
//   - [IDvtVMUSampler.SetUpForFormatFrame]
//   - [IDvtVMUSampler.FormatFrameShowBinaryImage]
//   - [IDvtVMUSampler.WasAllRecursionPreviouslyPrinted]
//   - [IDvtVMUSampler.PrintRecursiveBacktraceThreadIndex]
//   - [IDvtVMUSampler.InitWithPIDTaskProcessNameIs64BitOptions]
//   - [IDvtVMUSampler.InitWithPIDOrTaskOptions]
//   - [IDvtVMUSampler.InitWithPID]
//   - [IDvtVMUSampler.InitWithTask]
//   - [IDvtVMUSampler.InitWithPIDOptions]
//   - [IDvtVMUSampler.InitWithTaskOptions]
type IDvtVMUSampler interface {
	objectivec.IObject

	// Topic: Methods

	Dealloc()
	InitializeSamplingContextWithOptions(options int) DvtVMUSampler
	_checkDispatchThreadLimits()
	RecordSampleToTimestampThreadClearMemoryCache(to objectivec.IObject, timestamp uint64, thread uint32, cache bool) uint64
	_fixupStacks(stacks objectivec.IObject)
	_runSamplingThread()
	SampleAllThreadsOnce() objectivec.IObject
	SampleThread(thread uint32) objectivec.IObject
	SampleThreadWithOptions(thread uint32, options int) objectivec.IObject
	Start() bool
	Stop() bool
	WaitUntilDone() bool
	SetSamplingInterval(interval float64)
	SamplingInterval() float64
	SetTimeLimit(limit float64)
	TimeLimit() float64
	SetSampleLimit(limit uint32)
	SampleLimit() uint32
	SetRecordThreadStates(states bool)
	SetSymbolicator(symbolicator unsafe.Pointer)
	Symbolicator() unsafe.Pointer
	Pid() int
	Samples() objectivec.IObject
	SampleCount() uint32
	FlushData()
	MainThread() uint32
	ThreadNameForThreadReturnedThreadIdReturnedDispatchQueueSerialNum(thread uint32, id *uint64, num *uint64) objectivec.IObject
	ThreadNameForThread(thread uint32) objectivec.IObject
	DispatchQueueNameForSerialNumberReturnedConcurrentFlagReturnedThreadId(number uint64, flag *bool, id *uint64) objectivec.IObject
	DispatchQueueNameForSerialNumber(number uint64) objectivec.IObject
	ThreadDescriptionStringForBacktraceReturnedAddress(backtrace objectivec.IObject, address *uint64) objectivec.IObject
	SetDelegate(delegate objectivec.IObject)
	Delegate() objectivec.IObject
	PreloadSymbols()
	SampleForDurationInterval(duration uint32, interval uint32)
	StopSampling()
	ForceStop()
	StopSamplingAndReturnCallNode() objectivec.IObject
	OutputString() objectivec.IObject
	WriteOutputAppend(output objectivec.IObject, append_ bool)
	SetUpForFormatFrame(frame uint64) objectivec.IObject
	FormatFrameShowBinaryImage(frame uint64, image bool) objectivec.IObject
	WasAllRecursionPreviouslyPrinted(printed objectivec.IObject) bool
	PrintRecursiveBacktraceThreadIndex(backtrace objectivec.IObject, index uint32)
	InitWithPIDTaskProcessNameIs64BitOptions(pid int, task uint32, name objectivec.IObject, bit bool, options uint64) DvtVMUSampler
	InitWithPIDOrTaskOptions(pid int, task uint32, options uint64) DvtVMUSampler
	InitWithPID(pid int) DvtVMUSampler
	InitWithTask(task uint32) DvtVMUSampler
	InitWithPIDOptions(pid int, options uint64) DvtVMUSampler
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

func NewDVT_VMUSamplerWithPID(pid int) DvtVMUSampler {
	instance := getDvtVMUSamplerClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithPID:"), pid)
	return DvtVMUSamplerFromID(rv)
}

func NewDVT_VMUSamplerWithPIDOptions(pid int, options uint64) DvtVMUSampler {
	instance := getDvtVMUSamplerClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithPID:options:"), pid, options)
	return DvtVMUSamplerFromID(rv)
}

func NewDVT_VMUSamplerWithPIDOrTaskOptions(pid int, task uint32, options uint64) DvtVMUSampler {
	instance := getDvtVMUSamplerClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithPID:orTask:options:"), pid, task, options)
	return DvtVMUSamplerFromID(rv)
}

func NewDVT_VMUSamplerWithPIDTaskProcessNameIs64BitOptions(pid int, task uint32, name objectivec.IObject, bit bool, options uint64) DvtVMUSampler {
	instance := getDvtVMUSamplerClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithPID:task:processName:is64Bit:options:"), pid, task, name, bit, options)
	return DvtVMUSamplerFromID(rv)
}

func NewDVT_VMUSamplerWithTask(task uint32) DvtVMUSampler {
	instance := getDvtVMUSamplerClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithTask:"), task)
	return DvtVMUSamplerFromID(rv)
}

func NewDVT_VMUSamplerWithTaskOptions(task uint32, options uint64) DvtVMUSampler {
	instance := getDvtVMUSamplerClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithTask:options:"), task, options)
	return DvtVMUSamplerFromID(rv)
}

func (d DvtVMUSampler) Dealloc() {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("dealloc"))
}
func (d DvtVMUSampler) InitializeSamplingContextWithOptions(options int) DvtVMUSampler {
	rv := objc.SendIfResponds[DvtVMUSampler](d.ID, objc.Sel("initializeSamplingContextWithOptions:"), options)
	return rv
}
func (d DvtVMUSampler) _checkDispatchThreadLimits() {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_checkDispatchThreadLimits"))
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
func (d DvtVMUSampler) RecordSampleToTimestampThreadClearMemoryCache(to objectivec.IObject, timestamp uint64, thread uint32, cache bool) uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("recordSampleTo:timestamp:thread:clearMemoryCache:"), to, timestamp, thread, cache)
	return rv
}
func (d DvtVMUSampler) _fixupStacks(stacks objectivec.IObject) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_fixupStacks:"), stacks)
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
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_runSamplingThread"))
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
func (d DvtVMUSampler) SampleAllThreadsOnce() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("sampleAllThreadsOnce"))
	return objectivec.Object{ID: rv}
}
func (d DvtVMUSampler) SampleThread(thread uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("sampleThread:"), thread)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUSampler) SampleThreadWithOptions(thread uint32, options int) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("sampleThread:withOptions:"), thread, options)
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
func (d DvtVMUSampler) WaitUntilDone() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("waitUntilDone"))
	return rv
}
func (d DvtVMUSampler) SetSamplingInterval(interval float64) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("setSamplingInterval:"), interval)
}
func (d DvtVMUSampler) SamplingInterval() float64 {
	rv := objc.SendIfResponds[float64](d.ID, objc.Sel("samplingInterval"))
	return rv
}
func (d DvtVMUSampler) SetTimeLimit(limit float64) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("setTimeLimit:"), limit)
}
func (d DvtVMUSampler) TimeLimit() float64 {
	rv := objc.SendIfResponds[float64](d.ID, objc.Sel("timeLimit"))
	return rv
}
func (d DvtVMUSampler) SetSampleLimit(limit uint32) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("setSampleLimit:"), limit)
}
func (d DvtVMUSampler) SampleLimit() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("sampleLimit"))
	return rv
}
func (d DvtVMUSampler) SetRecordThreadStates(states bool) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("setRecordThreadStates:"), states)
}
func (d DvtVMUSampler) SetSymbolicator(symbolicator unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("setSymbolicator:"), symbolicator)
}
func (d DvtVMUSampler) Symbolicator() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("symbolicator"))
	return rv
}
func (d DvtVMUSampler) Pid() int {
	rv := objc.SendIfResponds[int](d.ID, objc.Sel("pid"))
	return rv
}
func (d DvtVMUSampler) Samples() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("samples"))
	return objectivec.Object{ID: rv}
}
func (d DvtVMUSampler) SampleCount() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("sampleCount"))
	return rv
}
func (d DvtVMUSampler) FlushData() {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("flushData"))
}
func (d DvtVMUSampler) MainThread() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("mainThread"))
	return rv
}
func (d DvtVMUSampler) ThreadNameForThreadReturnedThreadIdReturnedDispatchQueueSerialNum(thread uint32, id *uint64, num *uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("threadNameForThread:returnedThreadId:returnedDispatchQueueSerialNum:"), thread, unsafe.Pointer(id), unsafe.Pointer(num))
	return objectivec.Object{ID: rv}
}
func (d DvtVMUSampler) ThreadNameForThread(thread uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("threadNameForThread:"), thread)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUSampler) DispatchQueueNameForSerialNumberReturnedConcurrentFlagReturnedThreadId(number uint64, flag *bool, id *uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("dispatchQueueNameForSerialNumber:returnedConcurrentFlag:returnedThreadId:"), number, flag, unsafe.Pointer(id))
	return objectivec.Object{ID: rv}
}
func (d DvtVMUSampler) DispatchQueueNameForSerialNumber(number uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("dispatchQueueNameForSerialNumber:"), number)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUSampler) ThreadDescriptionStringForBacktraceReturnedAddress(backtrace objectivec.IObject, address *uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("threadDescriptionStringForBacktrace:returnedAddress:"), backtrace, unsafe.Pointer(address))
	return objectivec.Object{ID: rv}
}
func (d DvtVMUSampler) SetDelegate(delegate objectivec.IObject) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("setDelegate:"), delegate)
}
func (d DvtVMUSampler) Delegate() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("delegate"))
	return objectivec.Object{ID: rv}
}
func (d DvtVMUSampler) PreloadSymbols() {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("preloadSymbols"))
}
func (d DvtVMUSampler) SampleForDurationInterval(duration uint32, interval uint32) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("sampleForDuration:interval:"), duration, interval)
}
func (d DvtVMUSampler) StopSampling() {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("stopSampling"))
}
func (d DvtVMUSampler) ForceStop() {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("forceStop"))
}
func (d DvtVMUSampler) StopSamplingAndReturnCallNode() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("stopSamplingAndReturnCallNode"))
	return objectivec.Object{ID: rv}
}
func (d DvtVMUSampler) OutputString() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("outputString"))
	return objectivec.Object{ID: rv}
}
func (d DvtVMUSampler) WriteOutputAppend(output objectivec.IObject, append_ bool) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("writeOutput:append:"), output, append_)
}
func (d DvtVMUSampler) SetUpForFormatFrame(frame uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("setUpForFormatFrame:"), frame)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUSampler) FormatFrameShowBinaryImage(frame uint64, image bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("formatFrame:showBinaryImage:"), frame, image)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUSampler) WasAllRecursionPreviouslyPrinted(printed objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("wasAllRecursionPreviouslyPrinted:"), printed)
	return rv
}
func (d DvtVMUSampler) PrintRecursiveBacktraceThreadIndex(backtrace objectivec.IObject, index uint32) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("printRecursiveBacktrace:threadIndex:"), backtrace, index)
}
func (d DvtVMUSampler) InitWithPIDTaskProcessNameIs64BitOptions(pid int, task uint32, name objectivec.IObject, bit bool, options uint64) DvtVMUSampler {
	rv := objc.SendIfResponds[DvtVMUSampler](d.ID, objc.Sel("initWithPID:task:processName:is64Bit:options:"), pid, task, name, bit, options)
	return rv
}
func (d DvtVMUSampler) InitWithPIDOrTaskOptions(pid int, task uint32, options uint64) DvtVMUSampler {
	rv := objc.SendIfResponds[DvtVMUSampler](d.ID, objc.Sel("initWithPID:orTask:options:"), pid, task, options)
	return rv
}
func (d DvtVMUSampler) InitWithPID(pid int) DvtVMUSampler {
	rv := objc.SendIfResponds[DvtVMUSampler](d.ID, objc.Sel("initWithPID:"), pid)
	return rv
}
func (d DvtVMUSampler) InitWithTask(task uint32) DvtVMUSampler {
	rv := objc.SendIfResponds[DvtVMUSampler](d.ID, objc.Sel("initWithTask:"), task)
	return rv
}
func (d DvtVMUSampler) InitWithPIDOptions(pid int, options uint64) DvtVMUSampler {
	rv := objc.SendIfResponds[DvtVMUSampler](d.ID, objc.Sel("initWithPID:options:"), pid, options)
	return rv
}
func (d DvtVMUSampler) InitWithTaskOptions(task uint32, options uint64) DvtVMUSampler {
	rv := objc.SendIfResponds[DvtVMUSampler](d.ID, objc.Sel("initWithTask:options:"), task, options)
	return rv
}

func (_DvtVMUSamplerClass DvtVMUSamplerClass) SampleAllThreadsOfPID(pid int) objectivec.IObject {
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
