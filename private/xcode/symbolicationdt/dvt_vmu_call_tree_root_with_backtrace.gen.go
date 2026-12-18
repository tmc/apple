// Code generated from Apple documentation for symbolicationdt. DO NOT EDIT.

package symbolicationdt

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DvtVMUCallTreeRootWithBacktrace] class.
var (
	_DvtVMUCallTreeRootWithBacktraceClass     DvtVMUCallTreeRootWithBacktraceClass
	_DvtVMUCallTreeRootWithBacktraceClassOnce sync.Once
)

func getDvtVMUCallTreeRootWithBacktraceClass() DvtVMUCallTreeRootWithBacktraceClass {
	_DvtVMUCallTreeRootWithBacktraceClassOnce.Do(func() {
		_DvtVMUCallTreeRootWithBacktraceClass = DvtVMUCallTreeRootWithBacktraceClass{class: objc.GetClass("DVT_VMUCallTreeRootWithBacktrace")}
	})
	return _DvtVMUCallTreeRootWithBacktraceClass
}

// GetDvtVMUCallTreeRootWithBacktraceClass returns the class object for DVT_VMUCallTreeRootWithBacktrace.
func GetDvtVMUCallTreeRootWithBacktraceClass() DvtVMUCallTreeRootWithBacktraceClass {
	return getDvtVMUCallTreeRootWithBacktraceClass()
}

type DvtVMUCallTreeRootWithBacktraceClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DvtVMUCallTreeRootWithBacktraceClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DvtVMUCallTreeRootWithBacktraceClass) Alloc() DvtVMUCallTreeRootWithBacktrace {
	rv := objc.SendIfResponds[DvtVMUCallTreeRootWithBacktrace](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DvtVMUCallTreeRootWithBacktrace.BacktraceString]
//   - [DvtVMUCallTreeRootWithBacktrace.SetBacktraceString]
type DvtVMUCallTreeRootWithBacktrace struct {
	DvtVMUCallTreeRoot
}

// DvtVMUCallTreeRootWithBacktraceFromID constructs a [DvtVMUCallTreeRootWithBacktrace] from an objc.ID.
func DvtVMUCallTreeRootWithBacktraceFromID(id objc.ID) DvtVMUCallTreeRootWithBacktrace {
	return DvtVMUCallTreeRootWithBacktrace{DvtVMUCallTreeRoot: DvtVMUCallTreeRootFromID(id)}
}

// DVT_VMUCallTreeRootWithBacktraceFromID is an alias for [DvtVMUCallTreeRootWithBacktraceFromID] for cross-framework compatibility.
func DVT_VMUCallTreeRootWithBacktraceFromID(id objc.ID) DvtVMUCallTreeRootWithBacktrace {
	return DvtVMUCallTreeRootWithBacktraceFromID(id)
}

// Ensure DvtVMUCallTreeRootWithBacktrace implements IDvtVMUCallTreeRootWithBacktrace.
var _ IDvtVMUCallTreeRootWithBacktrace = DvtVMUCallTreeRootWithBacktrace{}

// An interface definition for the [DvtVMUCallTreeRootWithBacktrace] class.
//
// # Methods
//
//   - [IDvtVMUCallTreeRootWithBacktrace.BacktraceString]
//   - [IDvtVMUCallTreeRootWithBacktrace.SetBacktraceString]
type IDvtVMUCallTreeRootWithBacktrace interface {
	IDvtVMUCallTreeRoot

	// Topic: Methods

	BacktraceString() string
	SetBacktraceString(value string)
}

// Init initializes the instance.
func (d DvtVMUCallTreeRootWithBacktrace) Init() DvtVMUCallTreeRootWithBacktrace {
	rv := objc.SendIfResponds[DvtVMUCallTreeRootWithBacktrace](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DvtVMUCallTreeRootWithBacktrace) Autorelease() DvtVMUCallTreeRootWithBacktrace {
	rv := objc.SendIfResponds[DvtVMUCallTreeRootWithBacktrace](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDvtVMUCallTreeRootWithBacktrace creates a new DvtVMUCallTreeRootWithBacktrace instance.
func NewDvtVMUCallTreeRootWithBacktrace() DvtVMUCallTreeRootWithBacktrace {
	class := getDvtVMUCallTreeRootWithBacktraceClass()
	rv := objc.SendIfResponds[DvtVMUCallTreeRootWithBacktrace](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDvtVMUCallTreeRootWithBacktraceWithCallGraphFileFileHeaderTopFunctionsListBinaryImagesList(file objectivec.IObject, header *objc.ID, list *objc.ID, list2 *objc.ID) DvtVMUCallTreeRootWithBacktrace {
	instance := getDvtVMUCallTreeRootWithBacktraceClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCallGraphFile:fileHeader:topFunctionsList:binaryImagesList:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUCallTreeRootWithBacktrace{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCallGraphFile:fileHeader:topFunctionsList:binaryImagesList:"), file, unsafe.Pointer(header), unsafe.Pointer(list), unsafe.Pointer(list2))
	return DvtVMUCallTreeRootWithBacktraceFromID(rv)
}

func NewDvtVMUCallTreeRootWithBacktraceWithCallGraphFileFileHeaderTopFunctionsListBinaryImagesListError(file objectivec.IObject, header *objc.ID, list *objc.ID, list2 *objc.ID) (DvtVMUCallTreeRootWithBacktrace, error) {
	var errorPtr objc.ID
	instance := getDvtVMUCallTreeRootWithBacktraceClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCallGraphFile:fileHeader:topFunctionsList:binaryImagesList:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUCallTreeRootWithBacktrace{}, &objc.UnrecognizedSelectorError{Selector: "initWithCallGraphFile:fileHeader:topFunctionsList:binaryImagesList:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCallGraphFile:fileHeader:topFunctionsList:binaryImagesList:error:"), file, unsafe.Pointer(header), unsafe.Pointer(list), unsafe.Pointer(list2), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return DvtVMUCallTreeRootWithBacktrace{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return DvtVMUCallTreeRootWithBacktrace{}, objc.ErrInitFailed
	}
	return DvtVMUCallTreeRootWithBacktraceFromID(rv), nil
}

func NewDvtVMUCallTreeRootWithBacktraceWithNameAddressCountNumBytes(name objectivec.IObject, address []uint64, count uint32, bytes uint64) DvtVMUCallTreeRootWithBacktrace {
	instance := getDvtVMUCallTreeRootWithBacktraceClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithName:address:count:numBytes:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUCallTreeRootWithBacktrace{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithName:address:count:numBytes:"), name, objc.CArray(address), count, bytes)
	return DvtVMUCallTreeRootWithBacktraceFromID(rv)
}

func NewDvtVMUCallTreeRootWithBacktraceWithSymbolicatorSamplerOptions(symbolicator CSTypeRef, sampler objectivec.IObject, options uint64) DvtVMUCallTreeRootWithBacktrace {
	instance := getDvtVMUCallTreeRootWithBacktraceClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithSymbolicator:sampler:options:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUCallTreeRootWithBacktrace{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithSymbolicator:sampler:options:"), symbolicator, sampler, options)
	return DvtVMUCallTreeRootWithBacktraceFromID(rv)
}

func (d DvtVMUCallTreeRootWithBacktrace) BacktraceString() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("backtraceString"))
	return foundation.NSStringFromID(rv).String()
}
func (d DvtVMUCallTreeRootWithBacktrace) SetBacktraceString(value string) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setBacktraceString:"), objc.String(value))
}
