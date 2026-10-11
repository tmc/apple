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
//   - [VMUCallTreeRoot.SetStackLogReader]
//   - [VMUCallTreeRoot.AddBacktrace]
//   - [VMUCallTreeRoot.AddBacktraceCountNumBytes]
//   - [VMUCallTreeRoot.AddChildCountsIntoNode]
//   - [VMUCallTreeRoot.AddChildWithNameAddressCountNumBytesToNode]
//   - [VMUCallTreeRoot.AddUniqueChildWithNameAddressCountNumBytesToNode]
//   - [VMUCallTreeRoot.AddUniqueChildWithNameAddressCountNumBytesToNodeIsLeafNode]
//   - [VMUCallTreeRoot.AllBacktracesHaveBeenAdded]
//   - [VMUCallTreeRoot.DescriptionStringForAddressAtTimeLeafFrameStartOfRecursion]
//   - [VMUCallTreeRoot.SetVMRegions]
//   - [VMUCallTreeRoot.InitWithCallGraphFileFileHeaderTopFunctionsListBinaryImagesList]
//   - [VMUCallTreeRoot.InitWithCallGraphFileFileHeaderTopFunctionsListBinaryImagesListError]
//   - [VMUCallTreeRoot.InitWithSymbolicatorSamplerOptions]
//   - [VMUCallTreeRoot.BinaryImagesDescription]
//   - [VMUCallTreeRoot.SetBinaryImagesDescription]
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
//   - [IVMUCallTreeRoot.SetStackLogReader]
//   - [IVMUCallTreeRoot.AddBacktrace]
//   - [IVMUCallTreeRoot.AddBacktraceCountNumBytes]
//   - [IVMUCallTreeRoot.AddChildCountsIntoNode]
//   - [IVMUCallTreeRoot.AddChildWithNameAddressCountNumBytesToNode]
//   - [IVMUCallTreeRoot.AddUniqueChildWithNameAddressCountNumBytesToNode]
//   - [IVMUCallTreeRoot.AddUniqueChildWithNameAddressCountNumBytesToNodeIsLeafNode]
//   - [IVMUCallTreeRoot.AllBacktracesHaveBeenAdded]
//   - [IVMUCallTreeRoot.DescriptionStringForAddressAtTimeLeafFrameStartOfRecursion]
//   - [IVMUCallTreeRoot.SetVMRegions]
//   - [IVMUCallTreeRoot.InitWithCallGraphFileFileHeaderTopFunctionsListBinaryImagesList]
//   - [IVMUCallTreeRoot.InitWithCallGraphFileFileHeaderTopFunctionsListBinaryImagesListError]
//   - [IVMUCallTreeRoot.InitWithSymbolicatorSamplerOptions]
//   - [IVMUCallTreeRoot.BinaryImagesDescription]
//   - [IVMUCallTreeRoot.SetBinaryImagesDescription]
type IVMUCallTreeRoot interface {
	IVMUCallTreeNode

	// Topic: Methods

	SetStackLogReader(reader objectivec.IObject)
	AddBacktrace(backtrace objectivec.IObject) objectivec.IObject
	AddBacktraceCountNumBytes(backtrace objectivec.IObject, count uint32, bytes uint64) objectivec.IObject
	AddChildCountsIntoNode()
	AddChildWithNameAddressCountNumBytesToNode(name objectivec.IObject, address []uint64, count uint32, bytes uint64, node objectivec.IObject) objectivec.IObject
	AddUniqueChildWithNameAddressCountNumBytesToNode(name objectivec.IObject, address []uint64, count uint32, bytes uint64, node objectivec.IObject) objectivec.IObject
	AddUniqueChildWithNameAddressCountNumBytesToNodeIsLeafNode(name objectivec.IObject, address []uint64, count uint32, bytes uint64, node objectivec.IObject, node2 bool) objectivec.IObject
	AllBacktracesHaveBeenAdded()
	DescriptionStringForAddressAtTimeLeafFrameStartOfRecursion(address uint64, time uint64, frame bool, recursion bool) objectivec.IObject
	SetVMRegions(vmregions objectivec.IObject)
	InitWithCallGraphFileFileHeaderTopFunctionsListBinaryImagesList(file objectivec.IObject, header []objectivec.IObject, list []objectivec.IObject, list2 []objectivec.IObject) VMUCallTreeRoot
	InitWithCallGraphFileFileHeaderTopFunctionsListBinaryImagesListError(file objectivec.IObject, header []objectivec.IObject, list []objectivec.IObject, list2 []objectivec.IObject) (VMUCallTreeRoot, error)
	InitWithSymbolicatorSamplerOptions(symbolicator unsafe.Pointer, sampler objectivec.IObject, options uint64) VMUCallTreeRoot
	BinaryImagesDescription() string
	SetBinaryImagesDescription(value string)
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

func NewVMUCallTreeRootWithCallGraphFileFileHeaderTopFunctionsListBinaryImagesList(file objectivec.IObject, header []objectivec.IObject, list []objectivec.IObject, list2 []objectivec.IObject) VMUCallTreeRoot {
	instance := getVMUCallTreeRootClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCallGraphFile:fileHeader:topFunctionsList:binaryImagesList:"), file, objectivec.IObjectSliceToNSArray(header), objectivec.IObjectSliceToNSArray(list), objectivec.IObjectSliceToNSArray(list2))
	return VMUCallTreeRootFromID(rv)
}

func NewVMUCallTreeRootWithCallGraphFileFileHeaderTopFunctionsListBinaryImagesListError(file objectivec.IObject, header []objectivec.IObject, list []objectivec.IObject, list2 []objectivec.IObject) (VMUCallTreeRoot, error) {
	var errorPtr objc.ID
	instance := getVMUCallTreeRootClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCallGraphFile:fileHeader:topFunctionsList:binaryImagesList:error:"), file, objectivec.IObjectSliceToNSArray(header), objectivec.IObjectSliceToNSArray(list), objectivec.IObjectSliceToNSArray(list2), unsafe.Pointer(&errorPtr))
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
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithName:address:count:numBytes:"), name, objc.CArray(address), count, bytes)
	return VMUCallTreeRootFromID(rv)
}

func NewVMUCallTreeRootWithSymbolicatorSamplerOptions(symbolicator unsafe.Pointer, sampler objectivec.IObject, options uint64) VMUCallTreeRoot {
	instance := getVMUCallTreeRootClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithSymbolicator:sampler:options:"), symbolicator, sampler, options)
	return VMUCallTreeRootFromID(rv)
}

func (v VMUCallTreeRoot) SetStackLogReader(reader objectivec.IObject) {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("setStackLogReader:"), reader)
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
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("addChildCountsIntoNode"))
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
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("allBacktracesHaveBeenAdded"))
}
func (v VMUCallTreeRoot) DescriptionStringForAddressAtTimeLeafFrameStartOfRecursion(address uint64, time uint64, frame bool, recursion bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("descriptionStringForAddress:atTime:leafFrame:startOfRecursion:"), address, time, frame, recursion)
	return objectivec.Object{ID: rv}
}
func (v VMUCallTreeRoot) SetVMRegions(vmregions objectivec.IObject) {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("setVMRegions:"), vmregions)
}
func (v VMUCallTreeRoot) InitWithCallGraphFileFileHeaderTopFunctionsListBinaryImagesList(file objectivec.IObject, header []objectivec.IObject, list []objectivec.IObject, list2 []objectivec.IObject) VMUCallTreeRoot {
	rv := objc.SendIfResponds[VMUCallTreeRoot](v.ID, objc.Sel("initWithCallGraphFile:fileHeader:topFunctionsList:binaryImagesList:"), file, objectivec.IObjectSliceToNSArray(header), objectivec.IObjectSliceToNSArray(list), objectivec.IObjectSliceToNSArray(list2))
	return rv
}
func (v VMUCallTreeRoot) InitWithCallGraphFileFileHeaderTopFunctionsListBinaryImagesListError(file objectivec.IObject, header []objectivec.IObject, list []objectivec.IObject, list2 []objectivec.IObject) (VMUCallTreeRoot, error) {
	var errorPtr objc.ID
	rv := objc.Send[objc.ID](v.ID, objc.Sel("initWithCallGraphFile:fileHeader:topFunctionsList:binaryImagesList:error:"), file, objectivec.IObjectSliceToNSArray(header), objectivec.IObjectSliceToNSArray(list), objectivec.IObjectSliceToNSArray(list2), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return VMUCallTreeRoot{}, foundation.NSErrorFrom(errorPtr)
	}
	return VMUCallTreeRootFromID(rv), nil

}
func (v VMUCallTreeRoot) InitWithSymbolicatorSamplerOptions(symbolicator unsafe.Pointer, sampler objectivec.IObject, options uint64) VMUCallTreeRoot {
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
