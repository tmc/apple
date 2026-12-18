// Code generated from Apple documentation for symbolication. DO NOT EDIT.

package symbolication

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VMUCallTreeRoot] class.
var (
	_VMUCallTreeRootClass     VMUCallTreeRootClass
	_VMUCallTreeRootClassOnce sync.Once
)

func getVMUCallTreeRootClass() VMUCallTreeRootClass {
	_VMUCallTreeRootClassOnce.Do(func() {
		_VMUCallTreeRootClass = VMUCallTreeRootClass{class: objc.GetClass("VMUCallTreeRoot")}
	})
	return _VMUCallTreeRootClass
}

// GetVMUCallTreeRootClass returns the class object for VMUCallTreeRoot.
func GetVMUCallTreeRootClass() VMUCallTreeRootClass {
	return getVMUCallTreeRootClass()
}

type VMUCallTreeRootClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (vc VMUCallTreeRootClass) Class() objc.Class {
	return vc.class
}

// Alloc allocates memory for a new instance of the class.
func (vc VMUCallTreeRootClass) Alloc() VMUCallTreeRoot {
	rv := objc.SendIfResponds[VMUCallTreeRoot](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [VMUCallTreeRoot.AddBacktrace]
//   - [VMUCallTreeRoot.AddBacktraceCountNumBytes]
//   - [VMUCallTreeRoot.AddChildCountsIntoNode]
//   - [VMUCallTreeRoot.AddChildWithNameAddressCountNumBytesToNode]
//   - [VMUCallTreeRoot.AddUniqueChildWithNameAddressCountNumBytesToNode]
//   - [VMUCallTreeRoot.AddUniqueChildWithNameAddressCountNumBytesToNodeIsLeafNode]
//   - [VMUCallTreeRoot.AllBacktracesHaveBeenAdded]
//   - [VMUCallTreeRoot.BinaryImagesDescription]
//   - [VMUCallTreeRoot.SetBinaryImagesDescription]
//   - [VMUCallTreeRoot.DescriptionStringForAddressAtTimeLeafFrameStartOfRecursion]
//   - [VMUCallTreeRoot.SetStackLogReader]
//   - [VMUCallTreeRoot.SetVMRegions]
//   - [VMUCallTreeRoot.InitWithCallGraphFileFileHeaderTopFunctionsListBinaryImagesList]
//   - [VMUCallTreeRoot.InitWithCallGraphFileFileHeaderTopFunctionsListBinaryImagesListError]
//   - [VMUCallTreeRoot.InitWithSymbolicatorSamplerOptions]
type VMUCallTreeRoot struct {
	VMUCallTreeNode
}

// VMUCallTreeRootFromID constructs a [VMUCallTreeRoot] from an objc.ID.
func VMUCallTreeRootFromID(id objc.ID) VMUCallTreeRoot {
	return VMUCallTreeRoot{VMUCallTreeNode: VMUCallTreeNodeFromID(id)}
}

// Ensure VMUCallTreeRoot implements IVMUCallTreeRoot.
var _ IVMUCallTreeRoot = VMUCallTreeRoot{}

// An interface definition for the [VMUCallTreeRoot] class.
//
// # Methods
//
//   - [IVMUCallTreeRoot.AddBacktrace]
//   - [IVMUCallTreeRoot.AddBacktraceCountNumBytes]
//   - [IVMUCallTreeRoot.AddChildCountsIntoNode]
//   - [IVMUCallTreeRoot.AddChildWithNameAddressCountNumBytesToNode]
//   - [IVMUCallTreeRoot.AddUniqueChildWithNameAddressCountNumBytesToNode]
//   - [IVMUCallTreeRoot.AddUniqueChildWithNameAddressCountNumBytesToNodeIsLeafNode]
//   - [IVMUCallTreeRoot.AllBacktracesHaveBeenAdded]
//   - [IVMUCallTreeRoot.BinaryImagesDescription]
//   - [IVMUCallTreeRoot.SetBinaryImagesDescription]
//   - [IVMUCallTreeRoot.DescriptionStringForAddressAtTimeLeafFrameStartOfRecursion]
//   - [IVMUCallTreeRoot.SetStackLogReader]
//   - [IVMUCallTreeRoot.SetVMRegions]
//   - [IVMUCallTreeRoot.InitWithCallGraphFileFileHeaderTopFunctionsListBinaryImagesList]
//   - [IVMUCallTreeRoot.InitWithCallGraphFileFileHeaderTopFunctionsListBinaryImagesListError]
//   - [IVMUCallTreeRoot.InitWithSymbolicatorSamplerOptions]
type IVMUCallTreeRoot interface {
	IVMUCallTreeNode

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
	InitWithCallGraphFileFileHeaderTopFunctionsListBinaryImagesList(file objectivec.IObject, header *objc.ID, list *objc.ID, list2 *objc.ID) VMUCallTreeRoot
	InitWithCallGraphFileFileHeaderTopFunctionsListBinaryImagesListError(file objectivec.IObject, header *objc.ID, list *objc.ID, list2 *objc.ID) (VMUCallTreeRoot, error)
	InitWithSymbolicatorSamplerOptions(symbolicator CSTypeRef, sampler objectivec.IObject, options uint64) VMUCallTreeRoot
}

// Init initializes the instance.
func (v VMUCallTreeRoot) Init() VMUCallTreeRoot {
	rv := objc.SendIfResponds[VMUCallTreeRoot](v.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (v VMUCallTreeRoot) Autorelease() VMUCallTreeRoot {
	rv := objc.SendIfResponds[VMUCallTreeRoot](v.ID, objc.Sel("autorelease"))
	return rv
}

// NewVMUCallTreeRoot creates a new VMUCallTreeRoot instance.
func NewVMUCallTreeRoot() VMUCallTreeRoot {
	class := getVMUCallTreeRootClass()
	rv := objc.SendIfResponds[VMUCallTreeRoot](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewVMUCallTreeRootWithCallGraphFileFileHeaderTopFunctionsListBinaryImagesList(file objectivec.IObject, header *objc.ID, list *objc.ID, list2 *objc.ID) VMUCallTreeRoot {
	instance := getVMUCallTreeRootClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCallGraphFile:fileHeader:topFunctionsList:binaryImagesList:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUCallTreeRoot{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCallGraphFile:fileHeader:topFunctionsList:binaryImagesList:"), file, unsafe.Pointer(header), unsafe.Pointer(list), unsafe.Pointer(list2))
	return VMUCallTreeRootFromID(rv)
}

func NewVMUCallTreeRootWithCallGraphFileFileHeaderTopFunctionsListBinaryImagesListError(file objectivec.IObject, header *objc.ID, list *objc.ID, list2 *objc.ID) (VMUCallTreeRoot, error) {
	var errorPtr objc.ID
	instance := getVMUCallTreeRootClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCallGraphFile:fileHeader:topFunctionsList:binaryImagesList:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUCallTreeRoot{}, &objc.UnrecognizedSelectorError{Selector: "initWithCallGraphFile:fileHeader:topFunctionsList:binaryImagesList:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCallGraphFile:fileHeader:topFunctionsList:binaryImagesList:error:"), file, unsafe.Pointer(header), unsafe.Pointer(list), unsafe.Pointer(list2), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return VMUCallTreeRoot{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return VMUCallTreeRoot{}, objc.ErrInitFailed
	}
	return VMUCallTreeRootFromID(rv), nil
}

func NewVMUCallTreeRootWithNameAddressCountNumBytes(name objectivec.IObject, address []uint64, count uint32, bytes uint64) VMUCallTreeRoot {
	instance := getVMUCallTreeRootClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithName:address:count:numBytes:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUCallTreeRoot{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithName:address:count:numBytes:"), name, objc.CArray(address), count, bytes)
	return VMUCallTreeRootFromID(rv)
}

func NewVMUCallTreeRootWithSymbolicatorSamplerOptions(symbolicator CSTypeRef, sampler objectivec.IObject, options uint64) VMUCallTreeRoot {
	instance := getVMUCallTreeRootClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithSymbolicator:sampler:options:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUCallTreeRoot{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithSymbolicator:sampler:options:"), symbolicator, sampler, options)
	return VMUCallTreeRootFromID(rv)
}

func (v VMUCallTreeRoot) AddBacktrace(backtrace objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("addBacktrace:"), backtrace)
	return objectivec.Object{ID: rv}
}
func (v VMUCallTreeRoot) AddBacktraceCountNumBytes(backtrace objectivec.IObject, count uint32, bytes uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("addBacktrace:count:numBytes:"), backtrace, count, bytes)
	return objectivec.Object{ID: rv}
}
func (v VMUCallTreeRoot) AddChildCountsIntoNode() {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("addChildCountsIntoNode"))
}
func (v VMUCallTreeRoot) AddChildWithNameAddressCountNumBytesToNode(name objectivec.IObject, address []uint64, count uint32, bytes uint64, node objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("addChildWithName:address:count:numBytes:toNode:"), name, objc.CArray(address), count, bytes, node)
	return objectivec.Object{ID: rv}
}
func (v VMUCallTreeRoot) AddUniqueChildWithNameAddressCountNumBytesToNode(name objectivec.IObject, address []uint64, count uint32, bytes uint64, node objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("addUniqueChildWithName:address:count:numBytes:toNode:"), name, objc.CArray(address), count, bytes, node)
	return objectivec.Object{ID: rv}
}
func (v VMUCallTreeRoot) AddUniqueChildWithNameAddressCountNumBytesToNodeIsLeafNode(name objectivec.IObject, address []uint64, count uint32, bytes uint64, node objectivec.IObject, node2 bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("addUniqueChildWithName:address:count:numBytes:toNode:isLeafNode:"), name, objc.CArray(address), count, bytes, node, node2)
	return objectivec.Object{ID: rv}
}
func (v VMUCallTreeRoot) AllBacktracesHaveBeenAdded() {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("allBacktracesHaveBeenAdded"))
}
func (v VMUCallTreeRoot) DescriptionStringForAddressAtTimeLeafFrameStartOfRecursion(address uint64, time uint64, frame bool, recursion bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("descriptionStringForAddress:atTime:leafFrame:startOfRecursion:"), address, time, frame, recursion)
	return objectivec.Object{ID: rv}
}
func (v VMUCallTreeRoot) SetStackLogReader(reader objectivec.IObject) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setStackLogReader:"), reader)
}
func (v VMUCallTreeRoot) SetVMRegions(vMRegions objectivec.IObject) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setVMRegions:"), vMRegions)
}
func (v VMUCallTreeRoot) InitWithCallGraphFileFileHeaderTopFunctionsListBinaryImagesList(file objectivec.IObject, header *objc.ID, list *objc.ID, list2 *objc.ID) VMUCallTreeRoot {
	rv := objc.SendIfResponds[VMUCallTreeRoot](v.ID, objc.Sel("initWithCallGraphFile:fileHeader:topFunctionsList:binaryImagesList:"), file, unsafe.Pointer(header), unsafe.Pointer(list), unsafe.Pointer(list2))
	return rv
}
func (v VMUCallTreeRoot) InitWithCallGraphFileFileHeaderTopFunctionsListBinaryImagesListError(file objectivec.IObject, header *objc.ID, list *objc.ID, list2 *objc.ID) (VMUCallTreeRoot, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("initWithCallGraphFile:fileHeader:topFunctionsList:binaryImagesList:error:"), file, unsafe.Pointer(header), unsafe.Pointer(list), unsafe.Pointer(list2), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return VMUCallTreeRoot{}, foundation.NSErrorFrom(errorPtr)
	}
	return VMUCallTreeRootFromID(rv), nil

}
func (v VMUCallTreeRoot) InitWithSymbolicatorSamplerOptions(symbolicator CSTypeRef, sampler objectivec.IObject, options uint64) VMUCallTreeRoot {
	rv := objc.SendIfResponds[VMUCallTreeRoot](v.ID, objc.Sel("initWithSymbolicator:sampler:options:"), symbolicator, sampler, options)
	return rv
}

func (v VMUCallTreeRoot) BinaryImagesDescription() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("binaryImagesDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (v VMUCallTreeRoot) SetBinaryImagesDescription(value string) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setBinaryImagesDescription:"), objc.String(value))
}
