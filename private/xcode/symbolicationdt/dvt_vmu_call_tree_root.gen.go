// Code generated from Apple documentation for symbolicationdt. DO NOT EDIT.

package symbolicationdt

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DvtVMUCallTreeRoot] class.
var (
	_DvtVMUCallTreeRootClass     DvtVMUCallTreeRootClass
	_DvtVMUCallTreeRootClassOnce sync.Once
)

func getDvtVMUCallTreeRootClass() DvtVMUCallTreeRootClass {
	_DvtVMUCallTreeRootClassOnce.Do(func() {
		_DvtVMUCallTreeRootClass = DvtVMUCallTreeRootClass{class: objc.GetClass("DVT_VMUCallTreeRoot")}
	})
	return _DvtVMUCallTreeRootClass
}

// GetDvtVMUCallTreeRootClass returns the class object for DVT_VMUCallTreeRoot.
func GetDvtVMUCallTreeRootClass() DvtVMUCallTreeRootClass {
	return getDvtVMUCallTreeRootClass()
}

type DvtVMUCallTreeRootClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DvtVMUCallTreeRootClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DvtVMUCallTreeRootClass) Alloc() DvtVMUCallTreeRoot {
	rv := objc.SendIfResponds[DvtVMUCallTreeRoot](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DvtVMUCallTreeRoot.AddBacktrace]
//   - [DvtVMUCallTreeRoot.AddBacktraceCountNumBytes]
//   - [DvtVMUCallTreeRoot.AddChildCountsIntoNode]
//   - [DvtVMUCallTreeRoot.AddChildWithNameAddressCountNumBytesToNode]
//   - [DvtVMUCallTreeRoot.AddUniqueChildWithNameAddressCountNumBytesToNode]
//   - [DvtVMUCallTreeRoot.AddUniqueChildWithNameAddressCountNumBytesToNodeIsLeafNode]
//   - [DvtVMUCallTreeRoot.AllBacktracesHaveBeenAdded]
//   - [DvtVMUCallTreeRoot.BinaryImagesDescription]
//   - [DvtVMUCallTreeRoot.SetBinaryImagesDescription]
//   - [DvtVMUCallTreeRoot.DescriptionStringForAddressAtTimeLeafFrameStartOfRecursion]
//   - [DvtVMUCallTreeRoot.SetStackLogReader]
//   - [DvtVMUCallTreeRoot.SetVMRegions]
//   - [DvtVMUCallTreeRoot.InitWithCallGraphFileFileHeaderTopFunctionsListBinaryImagesList]
//   - [DvtVMUCallTreeRoot.InitWithCallGraphFileFileHeaderTopFunctionsListBinaryImagesListError]
//   - [DvtVMUCallTreeRoot.InitWithSymbolicatorSamplerOptions]
type DvtVMUCallTreeRoot struct {
	DvtVMUCallTreeNode
}

// DvtVMUCallTreeRootFromID constructs a [DvtVMUCallTreeRoot] from an objc.ID.
func DvtVMUCallTreeRootFromID(id objc.ID) DvtVMUCallTreeRoot {
	return DvtVMUCallTreeRoot{DvtVMUCallTreeNode: DvtVMUCallTreeNodeFromID(id)}
}

// DVT_VMUCallTreeRootFromID is an alias for [DvtVMUCallTreeRootFromID] for cross-framework compatibility.
func DVT_VMUCallTreeRootFromID(id objc.ID) DvtVMUCallTreeRoot { return DvtVMUCallTreeRootFromID(id) }

// Ensure DvtVMUCallTreeRoot implements IDvtVMUCallTreeRoot.
var _ IDvtVMUCallTreeRoot = DvtVMUCallTreeRoot{}

// An interface definition for the [DvtVMUCallTreeRoot] class.
//
// # Methods
//
//   - [IDvtVMUCallTreeRoot.AddBacktrace]
//   - [IDvtVMUCallTreeRoot.AddBacktraceCountNumBytes]
//   - [IDvtVMUCallTreeRoot.AddChildCountsIntoNode]
//   - [IDvtVMUCallTreeRoot.AddChildWithNameAddressCountNumBytesToNode]
//   - [IDvtVMUCallTreeRoot.AddUniqueChildWithNameAddressCountNumBytesToNode]
//   - [IDvtVMUCallTreeRoot.AddUniqueChildWithNameAddressCountNumBytesToNodeIsLeafNode]
//   - [IDvtVMUCallTreeRoot.AllBacktracesHaveBeenAdded]
//   - [IDvtVMUCallTreeRoot.BinaryImagesDescription]
//   - [IDvtVMUCallTreeRoot.SetBinaryImagesDescription]
//   - [IDvtVMUCallTreeRoot.DescriptionStringForAddressAtTimeLeafFrameStartOfRecursion]
//   - [IDvtVMUCallTreeRoot.SetStackLogReader]
//   - [IDvtVMUCallTreeRoot.SetVMRegions]
//   - [IDvtVMUCallTreeRoot.InitWithCallGraphFileFileHeaderTopFunctionsListBinaryImagesList]
//   - [IDvtVMUCallTreeRoot.InitWithCallGraphFileFileHeaderTopFunctionsListBinaryImagesListError]
//   - [IDvtVMUCallTreeRoot.InitWithSymbolicatorSamplerOptions]
type IDvtVMUCallTreeRoot interface {
	IDvtVMUCallTreeNode

	// Topic: Methods

	AddBacktrace(backtrace objectivec.IObject) objectivec.IObject
	AddBacktraceCountNumBytes(backtrace objectivec.IObject, count uint32, bytes uint64) objectivec.IObject
	AddChildCountsIntoNode()
	AddChildWithNameAddressCountNumBytesToNode(name objectivec.IObject, address []uint64, count uint32, bytes uint64, node objectivec.IObject) objectivec.IObject
	AddUniqueChildWithNameAddressCountNumBytesToNode(name objectivec.IObject, address []uint64, count uint32, bytes uint64, node objectivec.IObject) objectivec.IObject
	AddUniqueChildWithNameAddressCountNumBytesToNodeIsLeafNode(name objectivec.IObject, address []uint64, count uint32, bytes uint64, node objectivec.IObject, node2 bool) objectivec.IObject
	AllBacktracesHaveBeenAdded()
	BinaryImagesDescription() string
	SetBinaryImagesDescription(value string)
	DescriptionStringForAddressAtTimeLeafFrameStartOfRecursion(address uint64, time uint64, frame bool, recursion bool) objectivec.IObject
	SetStackLogReader(reader objectivec.IObject)
	SetVMRegions(vMRegions objectivec.IObject)
	InitWithCallGraphFileFileHeaderTopFunctionsListBinaryImagesList(file objectivec.IObject, header *objc.ID, list *objc.ID, list2 *objc.ID) DvtVMUCallTreeRoot
	InitWithCallGraphFileFileHeaderTopFunctionsListBinaryImagesListError(file objectivec.IObject, header *objc.ID, list *objc.ID, list2 *objc.ID) (DvtVMUCallTreeRoot, error)
	InitWithSymbolicatorSamplerOptions(symbolicator CSTypeRef, sampler objectivec.IObject, options uint64) DvtVMUCallTreeRoot
}

// Init initializes the instance.
func (d DvtVMUCallTreeRoot) Init() DvtVMUCallTreeRoot {
	rv := objc.SendIfResponds[DvtVMUCallTreeRoot](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DvtVMUCallTreeRoot) Autorelease() DvtVMUCallTreeRoot {
	rv := objc.SendIfResponds[DvtVMUCallTreeRoot](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDvtVMUCallTreeRoot creates a new DvtVMUCallTreeRoot instance.
func NewDvtVMUCallTreeRoot() DvtVMUCallTreeRoot {
	class := getDvtVMUCallTreeRootClass()
	rv := objc.SendIfResponds[DvtVMUCallTreeRoot](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDvtVMUCallTreeRootWithCallGraphFileFileHeaderTopFunctionsListBinaryImagesList(file objectivec.IObject, header *objc.ID, list *objc.ID, list2 *objc.ID) DvtVMUCallTreeRoot {
	instance := getDvtVMUCallTreeRootClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCallGraphFile:fileHeader:topFunctionsList:binaryImagesList:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUCallTreeRoot{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCallGraphFile:fileHeader:topFunctionsList:binaryImagesList:"), file, unsafe.Pointer(header), unsafe.Pointer(list), unsafe.Pointer(list2))
	return DvtVMUCallTreeRootFromID(rv)
}

func NewDvtVMUCallTreeRootWithCallGraphFileFileHeaderTopFunctionsListBinaryImagesListError(file objectivec.IObject, header *objc.ID, list *objc.ID, list2 *objc.ID) (DvtVMUCallTreeRoot, error) {
	var errorPtr objc.ID
	instance := getDvtVMUCallTreeRootClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCallGraphFile:fileHeader:topFunctionsList:binaryImagesList:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUCallTreeRoot{}, &objc.UnrecognizedSelectorError{Selector: "initWithCallGraphFile:fileHeader:topFunctionsList:binaryImagesList:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCallGraphFile:fileHeader:topFunctionsList:binaryImagesList:error:"), file, unsafe.Pointer(header), unsafe.Pointer(list), unsafe.Pointer(list2), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return DvtVMUCallTreeRoot{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return DvtVMUCallTreeRoot{}, objc.ErrInitFailed
	}
	return DvtVMUCallTreeRootFromID(rv), nil
}

func NewDvtVMUCallTreeRootWithNameAddressCountNumBytes(name objectivec.IObject, address []uint64, count uint32, bytes uint64) DvtVMUCallTreeRoot {
	instance := getDvtVMUCallTreeRootClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithName:address:count:numBytes:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUCallTreeRoot{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithName:address:count:numBytes:"), name, objc.CArray(address), count, bytes)
	return DvtVMUCallTreeRootFromID(rv)
}

func NewDvtVMUCallTreeRootWithSymbolicatorSamplerOptions(symbolicator CSTypeRef, sampler objectivec.IObject, options uint64) DvtVMUCallTreeRoot {
	instance := getDvtVMUCallTreeRootClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithSymbolicator:sampler:options:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUCallTreeRoot{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithSymbolicator:sampler:options:"), symbolicator, sampler, options)
	return DvtVMUCallTreeRootFromID(rv)
}

func (d DvtVMUCallTreeRoot) AddBacktrace(backtrace objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("addBacktrace:"), backtrace)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUCallTreeRoot) AddBacktraceCountNumBytes(backtrace objectivec.IObject, count uint32, bytes uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("addBacktrace:count:numBytes:"), backtrace, count, bytes)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUCallTreeRoot) AddChildCountsIntoNode() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("addChildCountsIntoNode"))
}
func (d DvtVMUCallTreeRoot) AddChildWithNameAddressCountNumBytesToNode(name objectivec.IObject, address []uint64, count uint32, bytes uint64, node objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("addChildWithName:address:count:numBytes:toNode:"), name, objc.CArray(address), count, bytes, node)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUCallTreeRoot) AddUniqueChildWithNameAddressCountNumBytesToNode(name objectivec.IObject, address []uint64, count uint32, bytes uint64, node objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("addUniqueChildWithName:address:count:numBytes:toNode:"), name, objc.CArray(address), count, bytes, node)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUCallTreeRoot) AddUniqueChildWithNameAddressCountNumBytesToNodeIsLeafNode(name objectivec.IObject, address []uint64, count uint32, bytes uint64, node objectivec.IObject, node2 bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("addUniqueChildWithName:address:count:numBytes:toNode:isLeafNode:"), name, objc.CArray(address), count, bytes, node, node2)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUCallTreeRoot) AllBacktracesHaveBeenAdded() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("allBacktracesHaveBeenAdded"))
}
func (d DvtVMUCallTreeRoot) DescriptionStringForAddressAtTimeLeafFrameStartOfRecursion(address uint64, time uint64, frame bool, recursion bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("descriptionStringForAddress:atTime:leafFrame:startOfRecursion:"), address, time, frame, recursion)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUCallTreeRoot) SetStackLogReader(reader objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setStackLogReader:"), reader)
}
func (d DvtVMUCallTreeRoot) SetVMRegions(vMRegions objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setVMRegions:"), vMRegions)
}
func (d DvtVMUCallTreeRoot) InitWithCallGraphFileFileHeaderTopFunctionsListBinaryImagesList(file objectivec.IObject, header *objc.ID, list *objc.ID, list2 *objc.ID) DvtVMUCallTreeRoot {
	rv := objc.SendIfResponds[DvtVMUCallTreeRoot](d.ID, objc.Sel("initWithCallGraphFile:fileHeader:topFunctionsList:binaryImagesList:"), file, unsafe.Pointer(header), unsafe.Pointer(list), unsafe.Pointer(list2))
	return rv
}
func (d DvtVMUCallTreeRoot) InitWithCallGraphFileFileHeaderTopFunctionsListBinaryImagesListError(file objectivec.IObject, header *objc.ID, list *objc.ID, list2 *objc.ID) (DvtVMUCallTreeRoot, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("initWithCallGraphFile:fileHeader:topFunctionsList:binaryImagesList:error:"), file, unsafe.Pointer(header), unsafe.Pointer(list), unsafe.Pointer(list2), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return *new(DvtVMUCallTreeRoot), foundation.NSErrorFrom(errorPtr)
	}
	return DvtVMUCallTreeRootFromID(rv), nil

}
func (d DvtVMUCallTreeRoot) InitWithSymbolicatorSamplerOptions(symbolicator CSTypeRef, sampler objectivec.IObject, options uint64) DvtVMUCallTreeRoot {
	rv := objc.SendIfResponds[DvtVMUCallTreeRoot](d.ID, objc.Sel("initWithSymbolicator:sampler:options:"), symbolicator, sampler, options)
	return rv
}

func (d DvtVMUCallTreeRoot) BinaryImagesDescription() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("binaryImagesDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (d DvtVMUCallTreeRoot) SetBinaryImagesDescription(value string) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setBinaryImagesDescription:"), objc.String(value))
}
