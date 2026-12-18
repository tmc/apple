// Code generated from Apple documentation for symbolication. DO NOT EDIT.

package symbolication

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VMUCallTreeRootWithBacktrace] class.
var (
	_VMUCallTreeRootWithBacktraceClass     VMUCallTreeRootWithBacktraceClass
	_VMUCallTreeRootWithBacktraceClassOnce sync.Once
)

func getVMUCallTreeRootWithBacktraceClass() VMUCallTreeRootWithBacktraceClass {
	_VMUCallTreeRootWithBacktraceClassOnce.Do(func() {
		_VMUCallTreeRootWithBacktraceClass = VMUCallTreeRootWithBacktraceClass{class: objc.GetClass("VMUCallTreeRootWithBacktrace")}
	})
	return _VMUCallTreeRootWithBacktraceClass
}

// GetVMUCallTreeRootWithBacktraceClass returns the class object for VMUCallTreeRootWithBacktrace.
func GetVMUCallTreeRootWithBacktraceClass() VMUCallTreeRootWithBacktraceClass {
	return getVMUCallTreeRootWithBacktraceClass()
}

type VMUCallTreeRootWithBacktraceClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (vc VMUCallTreeRootWithBacktraceClass) Class() objc.Class {
	return vc.class
}

// Alloc allocates memory for a new instance of the class.
func (vc VMUCallTreeRootWithBacktraceClass) Alloc() VMUCallTreeRootWithBacktrace {
	rv := objc.SendIfResponds[VMUCallTreeRootWithBacktrace](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [VMUCallTreeRootWithBacktrace.BacktraceString]
//   - [VMUCallTreeRootWithBacktrace.SetBacktraceString]
type VMUCallTreeRootWithBacktrace struct {
	VMUCallTreeRoot
}

// VMUCallTreeRootWithBacktraceFromID constructs a [VMUCallTreeRootWithBacktrace] from an objc.ID.
func VMUCallTreeRootWithBacktraceFromID(id objc.ID) VMUCallTreeRootWithBacktrace {
	return VMUCallTreeRootWithBacktrace{VMUCallTreeRoot: VMUCallTreeRootFromID(id)}
}

// Ensure VMUCallTreeRootWithBacktrace implements IVMUCallTreeRootWithBacktrace.
var _ IVMUCallTreeRootWithBacktrace = VMUCallTreeRootWithBacktrace{}

// An interface definition for the [VMUCallTreeRootWithBacktrace] class.
//
// # Methods
//
//   - [IVMUCallTreeRootWithBacktrace.BacktraceString]
//   - [IVMUCallTreeRootWithBacktrace.SetBacktraceString]
type IVMUCallTreeRootWithBacktrace interface {
	IVMUCallTreeRoot

	// Topic: Methods

	BacktraceString() string
	SetBacktraceString(value string)
}

// Init initializes the instance.
func (v VMUCallTreeRootWithBacktrace) Init() VMUCallTreeRootWithBacktrace {
	rv := objc.SendIfResponds[VMUCallTreeRootWithBacktrace](v.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (v VMUCallTreeRootWithBacktrace) Autorelease() VMUCallTreeRootWithBacktrace {
	rv := objc.SendIfResponds[VMUCallTreeRootWithBacktrace](v.ID, objc.Sel("autorelease"))
	return rv
}

// NewVMUCallTreeRootWithBacktrace creates a new VMUCallTreeRootWithBacktrace instance.
func NewVMUCallTreeRootWithBacktrace() VMUCallTreeRootWithBacktrace {
	class := getVMUCallTreeRootWithBacktraceClass()
	rv := objc.SendIfResponds[VMUCallTreeRootWithBacktrace](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewVMUCallTreeRootWithBacktraceWithCallGraphFileFileHeaderTopFunctionsListBinaryImagesList(file objectivec.IObject, header *objc.ID, list *objc.ID, list2 *objc.ID) VMUCallTreeRootWithBacktrace {
	instance := getVMUCallTreeRootWithBacktraceClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCallGraphFile:fileHeader:topFunctionsList:binaryImagesList:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUCallTreeRootWithBacktrace{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCallGraphFile:fileHeader:topFunctionsList:binaryImagesList:"), file, unsafe.Pointer(header), unsafe.Pointer(list), unsafe.Pointer(list2))
	return VMUCallTreeRootWithBacktraceFromID(rv)
}

func NewVMUCallTreeRootWithBacktraceWithCallGraphFileFileHeaderTopFunctionsListBinaryImagesListError(file objectivec.IObject, header *objc.ID, list *objc.ID, list2 *objc.ID) (VMUCallTreeRootWithBacktrace, error) {
	var errorPtr objc.ID
	instance := getVMUCallTreeRootWithBacktraceClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCallGraphFile:fileHeader:topFunctionsList:binaryImagesList:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUCallTreeRootWithBacktrace{}, &objc.UnrecognizedSelectorError{Selector: "initWithCallGraphFile:fileHeader:topFunctionsList:binaryImagesList:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCallGraphFile:fileHeader:topFunctionsList:binaryImagesList:error:"), file, unsafe.Pointer(header), unsafe.Pointer(list), unsafe.Pointer(list2), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return VMUCallTreeRootWithBacktrace{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return VMUCallTreeRootWithBacktrace{}, objc.ErrInitFailed
	}
	return VMUCallTreeRootWithBacktraceFromID(rv), nil
}

func NewVMUCallTreeRootWithBacktraceWithNameAddressCountNumBytes(name objectivec.IObject, address []uint64, count uint32, bytes uint64) VMUCallTreeRootWithBacktrace {
	instance := getVMUCallTreeRootWithBacktraceClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithName:address:count:numBytes:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUCallTreeRootWithBacktrace{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithName:address:count:numBytes:"), name, objc.CArray(address), count, bytes)
	return VMUCallTreeRootWithBacktraceFromID(rv)
}

func NewVMUCallTreeRootWithBacktraceWithSymbolicatorSamplerOptions(symbolicator CSTypeRef, sampler objectivec.IObject, options uint64) VMUCallTreeRootWithBacktrace {
	instance := getVMUCallTreeRootWithBacktraceClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithSymbolicator:sampler:options:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUCallTreeRootWithBacktrace{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithSymbolicator:sampler:options:"), symbolicator, sampler, options)
	return VMUCallTreeRootWithBacktraceFromID(rv)
}

func (v VMUCallTreeRootWithBacktrace) BacktraceString() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("backtraceString"))
	return foundation.NSStringFromID(rv).String()
}
func (v VMUCallTreeRootWithBacktrace) SetBacktraceString(value string) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setBacktraceString:"), objc.String(value))
}
