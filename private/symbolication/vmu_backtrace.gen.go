// Code generated from Apple documentation for symbolication. DO NOT EDIT.

package symbolication

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VMUBacktrace] class.
var (
	_VMUBacktraceClass     VMUBacktraceClass
	_VMUBacktraceClassOnce sync.Once
)

func getVMUBacktraceClass() VMUBacktraceClass {
	_VMUBacktraceClassOnce.Do(func() {
		_VMUBacktraceClass = VMUBacktraceClass{class: objc.GetClass("VMUBacktrace")}
	})
	return _VMUBacktraceClass
}

// GetVMUBacktraceClass returns the class object for VMUBacktrace.
func GetVMUBacktraceClass() VMUBacktraceClass {
	return getVMUBacktraceClass()
}

type VMUBacktraceClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (vc VMUBacktraceClass) Class() objc.Class {
	return vc.class
}

// Alloc allocates memory for a new instance of the class.
func (vc VMUBacktraceClass) Alloc() VMUBacktrace {
	rv := objc.SendIfResponds[VMUBacktrace](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [VMUBacktrace._symbolicator]
//   - [VMUBacktrace.AsyncBacktrace]
//   - [VMUBacktrace.AsyncBacktraceLength]
//   - [VMUBacktrace.AsyncRecursionInfoArray]
//   - [VMUBacktrace.Backtrace]
//   - [VMUBacktrace.BacktraceLength]
//   - [VMUBacktrace.DispatchQueueSerialNumber]
//   - [VMUBacktrace.EncodeWithCoder]
//   - [VMUBacktrace.FixupStackWithSamplingContextSymbolicator]
//   - [VMUBacktrace.OriginalLength]
//   - [VMUBacktrace.RecursionInfoArray]
//   - [VMUBacktrace.SetThreadState]
//   - [VMUBacktrace.StackFramePointers]
//   - [VMUBacktrace.Thread]
//   - [VMUBacktrace.ThreadState]
//   - [VMUBacktrace.Timestamp]
//   - [VMUBacktrace.SetTimestamp]
//   - [VMUBacktrace.InitWithCoder]
//   - [VMUBacktrace.InitWithSamplingContextThread]
type VMUBacktrace struct {
	objectivec.Object
}

// VMUBacktraceFromID constructs a [VMUBacktrace] from an objc.ID.
func VMUBacktraceFromID(id objc.ID) VMUBacktrace {
	return VMUBacktrace{objectivec.Object{ID: id}}
}

// Ensure VMUBacktrace implements IVMUBacktrace.
var _ IVMUBacktrace = VMUBacktrace{}

// An interface definition for the [VMUBacktrace] class.
//
// # Methods
//
//   - [IVMUBacktrace._symbolicator]
//   - [IVMUBacktrace.AsyncBacktrace]
//   - [IVMUBacktrace.AsyncBacktraceLength]
//   - [IVMUBacktrace.AsyncRecursionInfoArray]
//   - [IVMUBacktrace.Backtrace]
//   - [IVMUBacktrace.BacktraceLength]
//   - [IVMUBacktrace.DispatchQueueSerialNumber]
//   - [IVMUBacktrace.EncodeWithCoder]
//   - [IVMUBacktrace.FixupStackWithSamplingContextSymbolicator]
//   - [IVMUBacktrace.OriginalLength]
//   - [IVMUBacktrace.RecursionInfoArray]
//   - [IVMUBacktrace.SetThreadState]
//   - [IVMUBacktrace.StackFramePointers]
//   - [IVMUBacktrace.Thread]
//   - [IVMUBacktrace.ThreadState]
//   - [IVMUBacktrace.Timestamp]
//   - [IVMUBacktrace.SetTimestamp]
//   - [IVMUBacktrace.InitWithCoder]
//   - [IVMUBacktrace.InitWithSamplingContextThread]
type IVMUBacktrace interface {
	objectivec.IObject

	// Topic: Methods

	_symbolicator() CSTypeRef
	AsyncBacktrace() unsafe.Pointer
	AsyncBacktraceLength() uint32
	AsyncRecursionInfoArray() objectivec.IObject
	Backtrace() unsafe.Pointer
	BacktraceLength() uint32
	DispatchQueueSerialNumber() uint64
	EncodeWithCoder(coder foundation.INSCoder)
	FixupStackWithSamplingContextSymbolicator(context SamplingContextTRef, symbolicator CSTypeRef)
	OriginalLength() uint32
	RecursionInfoArray() objectivec.IObject
	SetThreadState(state int32)
	StackFramePointers() unsafe.Pointer
	Thread() uint32
	ThreadState() int32
	Timestamp() uint64
	SetTimestamp(value uint64)
	InitWithCoder(coder foundation.INSCoder) VMUBacktrace
	InitWithSamplingContextThread(context SamplingContextTRef, thread uint32) VMUBacktrace
}

// Init initializes the instance.
func (v VMUBacktrace) Init() VMUBacktrace {
	rv := objc.SendIfResponds[VMUBacktrace](v.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (v VMUBacktrace) Autorelease() VMUBacktrace {
	rv := objc.SendIfResponds[VMUBacktrace](v.ID, objc.Sel("autorelease"))
	return rv
}

// NewVMUBacktrace creates a new VMUBacktrace instance.
func NewVMUBacktrace() VMUBacktrace {
	class := getVMUBacktraceClass()
	rv := objc.SendIfResponds[VMUBacktrace](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewVMUBacktraceWithCoder(coder objectivec.IObject) VMUBacktrace {
	instance := getVMUBacktraceClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUBacktrace{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return VMUBacktraceFromID(rv)
}

func NewVMUBacktraceWithSamplingContextThread(context SamplingContextTRef, thread uint32) VMUBacktrace {
	instance := getVMUBacktraceClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithSamplingContext:thread:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUBacktrace{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithSamplingContext:thread:"), context, thread)
	return VMUBacktraceFromID(rv)
}

func (v VMUBacktrace) _symbolicator() CSTypeRef {
	rv := objc.SendIfResponds[CSTypeRef](v.ID, objc.Sel("_symbolicator"))
	return CSTypeRef(rv)
}

// Symbolicator is an exported wrapper for the private method _symbolicator.
func (v VMUBacktrace) Symbolicator() (CSTypeRef, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_symbolicator")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_symbolicator"}
		return *new(CSTypeRef), err
	}
	return v._symbolicator(), nil
}

// CanSymbolicator reports whether the receiver responds to the private selector _symbolicator.
func (v VMUBacktrace) CanSymbolicator() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_symbolicator"))
}
func (v VMUBacktrace) AsyncBacktrace() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](v.ID, objc.Sel("asyncBacktrace"))
	return rv
}
func (v VMUBacktrace) AsyncBacktraceLength() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("asyncBacktraceLength"))
	return rv
}
func (v VMUBacktrace) AsyncRecursionInfoArray() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("asyncRecursionInfoArray"))
	return objectivec.Object{ID: rv}
}
func (v VMUBacktrace) Backtrace() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](v.ID, objc.Sel("backtrace"))
	return rv
}
func (v VMUBacktrace) BacktraceLength() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("backtraceLength"))
	return rv
}
func (v VMUBacktrace) DispatchQueueSerialNumber() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("dispatchQueueSerialNumber"))
	return rv
}
func (v VMUBacktrace) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (v VMUBacktrace) FixupStackWithSamplingContextSymbolicator(context SamplingContextTRef, symbolicator CSTypeRef) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("fixupStackWithSamplingContext:symbolicator:"), context, symbolicator)
}
func (v VMUBacktrace) OriginalLength() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("originalLength"))
	return rv
}
func (v VMUBacktrace) RecursionInfoArray() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("recursionInfoArray"))
	return objectivec.Object{ID: rv}
}
func (v VMUBacktrace) SetThreadState(state int32) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setThreadState:"), state)
}
func (v VMUBacktrace) StackFramePointers() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](v.ID, objc.Sel("stackFramePointers"))
	return rv
}
func (v VMUBacktrace) Thread() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("thread"))
	return rv
}
func (v VMUBacktrace) ThreadState() int32 {
	rv := objc.SendIfResponds[int32](v.ID, objc.Sel("threadState"))
	return rv
}
func (v VMUBacktrace) InitWithCoder(coder foundation.INSCoder) VMUBacktrace {
	rv := objc.SendIfResponds[VMUBacktrace](v.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}
func (v VMUBacktrace) InitWithSamplingContextThread(context SamplingContextTRef, thread uint32) VMUBacktrace {
	rv := objc.SendIfResponds[VMUBacktrace](v.ID, objc.Sel("initWithSamplingContext:thread:"), context, thread)
	return rv
}

func (_VMUBacktraceClass VMUBacktraceClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_VMUBacktraceClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

func (v VMUBacktrace) Timestamp() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("timestamp"))
	return rv
}
func (v VMUBacktrace) SetTimestamp(value uint64) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setTimestamp:"), value)
}
