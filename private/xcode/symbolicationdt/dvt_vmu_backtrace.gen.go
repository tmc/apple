// Code generated from Apple documentation for symbolicationdt. DO NOT EDIT.

package symbolicationdt

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DvtVMUBacktrace] class.
var (
	_DvtVMUBacktraceClass     DvtVMUBacktraceClass
	_DvtVMUBacktraceClassOnce sync.Once
)

func getDvtVMUBacktraceClass() DvtVMUBacktraceClass {
	_DvtVMUBacktraceClassOnce.Do(func() {
		_DvtVMUBacktraceClass = DvtVMUBacktraceClass{class: objc.GetClass("DVT_VMUBacktrace")}
	})
	return _DvtVMUBacktraceClass
}

// GetDvtVMUBacktraceClass returns the class object for DVT_VMUBacktrace.
func GetDvtVMUBacktraceClass() DvtVMUBacktraceClass {
	return getDvtVMUBacktraceClass()
}

type DvtVMUBacktraceClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DvtVMUBacktraceClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DvtVMUBacktraceClass) Alloc() DvtVMUBacktrace {
	rv := objc.SendIfResponds[DvtVMUBacktrace](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DvtVMUBacktrace.EncodeWithCoder]
//   - [DvtVMUBacktrace._symbolicator]
//   - [DvtVMUBacktrace.Dealloc]
//   - [DvtVMUBacktrace.FixupStackWithSamplingContextSymbolicator]
//   - [DvtVMUBacktrace.Backtrace]
//   - [DvtVMUBacktrace.StackFramePointers]
//   - [DvtVMUBacktrace.BacktraceLength]
//   - [DvtVMUBacktrace.OriginalLength]
//   - [DvtVMUBacktrace.RecursionInfoArray]
//   - [DvtVMUBacktrace.Thread]
//   - [DvtVMUBacktrace.SetThreadState]
//   - [DvtVMUBacktrace.ThreadState]
//   - [DvtVMUBacktrace.DispatchQueueSerialNumber]
//   - [DvtVMUBacktrace.AsyncBacktrace]
//   - [DvtVMUBacktrace.AsyncBacktraceLength]
//   - [DvtVMUBacktrace.AsyncRecursionInfoArray]
//   - [DvtVMUBacktrace.InitWithCoder]
//   - [DvtVMUBacktrace.InitWithSamplingContextThread]
//   - [DvtVMUBacktrace.Timestamp]
//   - [DvtVMUBacktrace.SetTimestamp]
type DvtVMUBacktrace struct {
	objectivec.Object
}

// DvtVMUBacktraceFromID constructs a [DvtVMUBacktrace] from an objc.ID.
func DvtVMUBacktraceFromID(id objc.ID) DvtVMUBacktrace {
	return DvtVMUBacktrace{objectivec.Object{ID: id}}
}

// DVT_VMUBacktraceFromID is an alias for [DvtVMUBacktraceFromID] for cross-framework compatibility.
func DVT_VMUBacktraceFromID(id objc.ID) DvtVMUBacktrace { return DvtVMUBacktraceFromID(id) }

// Ensure DvtVMUBacktrace implements IDvtVMUBacktrace.
var _ IDvtVMUBacktrace = DvtVMUBacktrace{}

// An interface definition for the [DvtVMUBacktrace] class.
//
// # Methods
//
//   - [IDvtVMUBacktrace.EncodeWithCoder]
//   - [IDvtVMUBacktrace._symbolicator]
//   - [IDvtVMUBacktrace.Dealloc]
//   - [IDvtVMUBacktrace.FixupStackWithSamplingContextSymbolicator]
//   - [IDvtVMUBacktrace.Backtrace]
//   - [IDvtVMUBacktrace.StackFramePointers]
//   - [IDvtVMUBacktrace.BacktraceLength]
//   - [IDvtVMUBacktrace.OriginalLength]
//   - [IDvtVMUBacktrace.RecursionInfoArray]
//   - [IDvtVMUBacktrace.Thread]
//   - [IDvtVMUBacktrace.SetThreadState]
//   - [IDvtVMUBacktrace.ThreadState]
//   - [IDvtVMUBacktrace.DispatchQueueSerialNumber]
//   - [IDvtVMUBacktrace.AsyncBacktrace]
//   - [IDvtVMUBacktrace.AsyncBacktraceLength]
//   - [IDvtVMUBacktrace.AsyncRecursionInfoArray]
//   - [IDvtVMUBacktrace.InitWithCoder]
//   - [IDvtVMUBacktrace.InitWithSamplingContextThread]
//   - [IDvtVMUBacktrace.Timestamp]
//   - [IDvtVMUBacktrace.SetTimestamp]
type IDvtVMUBacktrace interface {
	objectivec.IObject

	// Topic: Methods

	EncodeWithCoder(coder foundation.INSCoder)
	_symbolicator() unsafe.Pointer
	Dealloc()
	FixupStackWithSamplingContextSymbolicator(context unsafe.Pointer, symbolicator unsafe.Pointer)
	Backtrace() unsafe.Pointer
	StackFramePointers() unsafe.Pointer
	BacktraceLength() uint32
	OriginalLength() uint32
	RecursionInfoArray() objectivec.IObject
	Thread() uint32
	SetThreadState(state int)
	ThreadState() int
	DispatchQueueSerialNumber() uint64
	AsyncBacktrace() unsafe.Pointer
	AsyncBacktraceLength() uint32
	AsyncRecursionInfoArray() objectivec.IObject
	InitWithCoder(coder foundation.INSCoder) DvtVMUBacktrace
	InitWithSamplingContextThread(context unsafe.Pointer, thread uint32) DvtVMUBacktrace
	Timestamp() uint64
	SetTimestamp(value uint64)
}

// Init initializes the instance.
func (d DvtVMUBacktrace) Init() DvtVMUBacktrace {
	rv := objc.SendIfResponds[DvtVMUBacktrace](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DvtVMUBacktrace) Autorelease() DvtVMUBacktrace {
	rv := objc.SendIfResponds[DvtVMUBacktrace](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDvtVMUBacktrace creates a new DvtVMUBacktrace instance.
func NewDvtVMUBacktrace() DvtVMUBacktrace {
	class := getDvtVMUBacktraceClass()
	rv := objc.SendIfResponds[DvtVMUBacktrace](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDVT_VMUBacktraceWithCoder(coder objectivec.IObject) DvtVMUBacktrace {
	instance := getDvtVMUBacktraceClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return DvtVMUBacktraceFromID(rv)
}

func NewDVT_VMUBacktraceWithSamplingContextThread(context unsafe.Pointer, thread uint32) DvtVMUBacktrace {
	instance := getDvtVMUBacktraceClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithSamplingContext:thread:"), context, thread)
	return DvtVMUBacktraceFromID(rv)
}

func (d DvtVMUBacktrace) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (d DvtVMUBacktrace) _symbolicator() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("_symbolicator"))
	return rv
}

// Symbolicator is an exported wrapper for the private method _symbolicator.
func (d DvtVMUBacktrace) Symbolicator() (unsafe.Pointer, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_symbolicator")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_symbolicator"}
		return nil, err
	}
	return d._symbolicator(), nil
}

// CanSymbolicator reports whether the receiver responds to the private selector _symbolicator.
func (d DvtVMUBacktrace) CanSymbolicator() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_symbolicator"))
}
func (d DvtVMUBacktrace) Dealloc() {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("dealloc"))
}
func (d DvtVMUBacktrace) FixupStackWithSamplingContextSymbolicator(context unsafe.Pointer, symbolicator unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("fixupStackWithSamplingContext:symbolicator:"), context, symbolicator)
}
func (d DvtVMUBacktrace) Backtrace() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("backtrace"))
	return rv
}
func (d DvtVMUBacktrace) StackFramePointers() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("stackFramePointers"))
	return rv
}
func (d DvtVMUBacktrace) BacktraceLength() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("backtraceLength"))
	return rv
}
func (d DvtVMUBacktrace) OriginalLength() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("originalLength"))
	return rv
}
func (d DvtVMUBacktrace) RecursionInfoArray() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("recursionInfoArray"))
	return objectivec.Object{ID: rv}
}
func (d DvtVMUBacktrace) Thread() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("thread"))
	return rv
}
func (d DvtVMUBacktrace) SetThreadState(state int) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("setThreadState:"), state)
}
func (d DvtVMUBacktrace) ThreadState() int {
	rv := objc.SendIfResponds[int](d.ID, objc.Sel("threadState"))
	return rv
}
func (d DvtVMUBacktrace) DispatchQueueSerialNumber() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("dispatchQueueSerialNumber"))
	return rv
}
func (d DvtVMUBacktrace) AsyncBacktrace() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("asyncBacktrace"))
	return rv
}
func (d DvtVMUBacktrace) AsyncBacktraceLength() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("asyncBacktraceLength"))
	return rv
}
func (d DvtVMUBacktrace) AsyncRecursionInfoArray() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("asyncRecursionInfoArray"))
	return objectivec.Object{ID: rv}
}
func (d DvtVMUBacktrace) InitWithCoder(coder foundation.INSCoder) DvtVMUBacktrace {
	rv := objc.SendIfResponds[DvtVMUBacktrace](d.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}
func (d DvtVMUBacktrace) InitWithSamplingContextThread(context unsafe.Pointer, thread uint32) DvtVMUBacktrace {
	rv := objc.SendIfResponds[DvtVMUBacktrace](d.ID, objc.Sel("initWithSamplingContext:thread:"), context, thread)
	return rv
}

func (_DvtVMUBacktraceClass DvtVMUBacktraceClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_DvtVMUBacktraceClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

func (d DvtVMUBacktrace) Timestamp() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("timestamp"))
	return rv
}
func (d DvtVMUBacktrace) SetTimestamp(value uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setTimestamp:"), value)
}
