// Code generated from Apple documentation for symbolication. DO NOT EDIT.

package symbolication

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VMULeakDetector] class.
var (
	_VMULeakDetectorClass     VMULeakDetectorClass
	_VMULeakDetectorClassOnce sync.Once
)

func getVMULeakDetectorClass() VMULeakDetectorClass {
	_VMULeakDetectorClassOnce.Do(func() {
		_VMULeakDetectorClass = VMULeakDetectorClass{class: objc.GetClass("VMULeakDetector")}
	})
	return _VMULeakDetectorClass
}

// GetVMULeakDetectorClass returns the class object for VMULeakDetector.
func GetVMULeakDetectorClass() VMULeakDetectorClass {
	return getVMULeakDetectorClass()
}

type VMULeakDetectorClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (vc VMULeakDetectorClass) Class() objc.Class {
	return vc.class
}

// Alloc allocates memory for a new instance of the class.
func (vc VMULeakDetectorClass) Alloc() VMULeakDetector {
	rv := objc.SendIfResponds[VMULeakDetector](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [VMULeakDetector.Abandoned]
//   - [VMULeakDetector.SetAbandoned]
//   - [VMULeakDetector.AbandonedCount]
//   - [VMULeakDetector.SetAbandonedCount]
//   - [VMULeakDetector.AbandonedSize]
//   - [VMULeakDetector.SetAbandonedSize]
//   - [VMULeakDetector.AllocationsCount]
//   - [VMULeakDetector.SetAllocationsCount]
//   - [VMULeakDetector.AllocationsSize]
//   - [VMULeakDetector.SetAllocationsSize]
//   - [VMULeakDetector.BuildLeakTree]
//   - [VMULeakDetector.CheckAbandoned]
//   - [VMULeakDetector.SetCheckAbandoned]
//   - [VMULeakDetector.CheckTaskExistence]
//   - [VMULeakDetector.DebugTimer]
//   - [VMULeakDetector.SetDebugTimer]
//   - [VMULeakDetector.DetectLeaksWithError]
//   - [VMULeakDetector.DoNormalLeakDetectionWithError]
//   - [VMULeakDetector.DoNormalLeakDetectionWithExtraOptionsError]
//   - [VMULeakDetector.FcloseOutput]
//   - [VMULeakDetector.SetFcloseOutput]
//   - [VMULeakDetector.FullStacks]
//   - [VMULeakDetector.SetFullStacks]
//   - [VMULeakDetector.Graph]
//   - [VMULeakDetector.GroupByType]
//   - [VMULeakDetector.SetGroupByType]
//   - [VMULeakDetector.LeakTreeRootsArray]
//   - [VMULeakDetector.SetLeakTreeRootsArray]
//   - [VMULeakDetector.LeakedAllocationsCount]
//   - [VMULeakDetector.SetLeakedAllocationsCount]
//   - [VMULeakDetector.LeakedAllocationsSize]
//   - [VMULeakDetector.SetLeakedAllocationsSize]
//   - [VMULeakDetector.LeakedGraph]
//   - [VMULeakDetector.SetLeakedGraph]
//   - [VMULeakDetector.LeakedNodes]
//   - [VMULeakDetector.SetLeakedNodes]
//   - [VMULeakDetector.NodeDescription]
//   - [VMULeakDetector.NodeDescriptionUsingDetails]
//   - [VMULeakDetector.NodeTypeDescriptionDetailsMallocBySize]
//   - [VMULeakDetector.ObjectContentLevel]
//   - [VMULeakDetector.SetObjectContentLevel]
//   - [VMULeakDetector.OutputFile]
//   - [VMULeakDetector.SetOutputFile]
//   - [VMULeakDetector.OutputString]
//   - [VMULeakDetector.SetOutputString]
//   - [VMULeakDetector.PrintContentsSize]
//   - [VMULeakDetector.PrintLeakTree]
//   - [VMULeakDetector.PrintLeakTreeWithExtraOptions]
//   - [VMULeakDetector.Printout]
//   - [VMULeakDetector.ReferenceTreeShowRegionVirtualSize]
//   - [VMULeakDetector.SetReferenceTreeShowRegionVirtualSize]
//   - [VMULeakDetector.Scanner]
//   - [VMULeakDetector.ScannerOrGraph]
//   - [VMULeakDetector.ShowBinaryContents]
//   - [VMULeakDetector.SetShowBinaryContents]
//   - [VMULeakDetector.ShowContext]
//   - [VMULeakDetector.SetShowContext]
//   - [VMULeakDetector.ShowLeakedVMregions]
//   - [VMULeakDetector.SetShowLeakedVMregions]
//   - [VMULeakDetector.ShowListOfLeaks]
//   - [VMULeakDetector.SetShowListOfLeaks]
//   - [VMULeakDetector.ShowOnlyVMregions]
//   - [VMULeakDetector.SetShowOnlyVMregions]
//   - [VMULeakDetector.ShowRawClassNames]
//   - [VMULeakDetector.SetShowRawClassNames]
//   - [VMULeakDetector.StackLogReader]
//   - [VMULeakDetector.SuppressOutput]
//   - [VMULeakDetector.SetSuppressOutput]
//   - [VMULeakDetector.Task]
//   - [VMULeakDetector.InitWithTaskGraphScannerStackLogReader]
//   - [VMULeakDetector.InitWithVMUTaskGraphScannerStackLogReader]
type VMULeakDetector struct {
	objectivec.Object
}

// VMULeakDetectorFromID constructs a [VMULeakDetector] from an objc.ID.
func VMULeakDetectorFromID(id objc.ID) VMULeakDetector {
	return VMULeakDetector{objectivec.Object{ID: id}}
}

// Ensure VMULeakDetector implements IVMULeakDetector.
var _ IVMULeakDetector = VMULeakDetector{}

// An interface definition for the [VMULeakDetector] class.
//
// # Methods
//
//   - [IVMULeakDetector.Abandoned]
//   - [IVMULeakDetector.SetAbandoned]
//   - [IVMULeakDetector.AbandonedCount]
//   - [IVMULeakDetector.SetAbandonedCount]
//   - [IVMULeakDetector.AbandonedSize]
//   - [IVMULeakDetector.SetAbandonedSize]
//   - [IVMULeakDetector.AllocationsCount]
//   - [IVMULeakDetector.SetAllocationsCount]
//   - [IVMULeakDetector.AllocationsSize]
//   - [IVMULeakDetector.SetAllocationsSize]
//   - [IVMULeakDetector.BuildLeakTree]
//   - [IVMULeakDetector.CheckAbandoned]
//   - [IVMULeakDetector.SetCheckAbandoned]
//   - [IVMULeakDetector.CheckTaskExistence]
//   - [IVMULeakDetector.DebugTimer]
//   - [IVMULeakDetector.SetDebugTimer]
//   - [IVMULeakDetector.DetectLeaksWithError]
//   - [IVMULeakDetector.DoNormalLeakDetectionWithError]
//   - [IVMULeakDetector.DoNormalLeakDetectionWithExtraOptionsError]
//   - [IVMULeakDetector.FcloseOutput]
//   - [IVMULeakDetector.SetFcloseOutput]
//   - [IVMULeakDetector.FullStacks]
//   - [IVMULeakDetector.SetFullStacks]
//   - [IVMULeakDetector.Graph]
//   - [IVMULeakDetector.GroupByType]
//   - [IVMULeakDetector.SetGroupByType]
//   - [IVMULeakDetector.LeakTreeRootsArray]
//   - [IVMULeakDetector.SetLeakTreeRootsArray]
//   - [IVMULeakDetector.LeakedAllocationsCount]
//   - [IVMULeakDetector.SetLeakedAllocationsCount]
//   - [IVMULeakDetector.LeakedAllocationsSize]
//   - [IVMULeakDetector.SetLeakedAllocationsSize]
//   - [IVMULeakDetector.LeakedGraph]
//   - [IVMULeakDetector.SetLeakedGraph]
//   - [IVMULeakDetector.LeakedNodes]
//   - [IVMULeakDetector.SetLeakedNodes]
//   - [IVMULeakDetector.NodeDescription]
//   - [IVMULeakDetector.NodeDescriptionUsingDetails]
//   - [IVMULeakDetector.NodeTypeDescriptionDetailsMallocBySize]
//   - [IVMULeakDetector.ObjectContentLevel]
//   - [IVMULeakDetector.SetObjectContentLevel]
//   - [IVMULeakDetector.OutputFile]
//   - [IVMULeakDetector.SetOutputFile]
//   - [IVMULeakDetector.OutputString]
//   - [IVMULeakDetector.SetOutputString]
//   - [IVMULeakDetector.PrintContentsSize]
//   - [IVMULeakDetector.PrintLeakTree]
//   - [IVMULeakDetector.PrintLeakTreeWithExtraOptions]
//   - [IVMULeakDetector.Printout]
//   - [IVMULeakDetector.ReferenceTreeShowRegionVirtualSize]
//   - [IVMULeakDetector.SetReferenceTreeShowRegionVirtualSize]
//   - [IVMULeakDetector.Scanner]
//   - [IVMULeakDetector.ScannerOrGraph]
//   - [IVMULeakDetector.ShowBinaryContents]
//   - [IVMULeakDetector.SetShowBinaryContents]
//   - [IVMULeakDetector.ShowContext]
//   - [IVMULeakDetector.SetShowContext]
//   - [IVMULeakDetector.ShowLeakedVMregions]
//   - [IVMULeakDetector.SetShowLeakedVMregions]
//   - [IVMULeakDetector.ShowListOfLeaks]
//   - [IVMULeakDetector.SetShowListOfLeaks]
//   - [IVMULeakDetector.ShowOnlyVMregions]
//   - [IVMULeakDetector.SetShowOnlyVMregions]
//   - [IVMULeakDetector.ShowRawClassNames]
//   - [IVMULeakDetector.SetShowRawClassNames]
//   - [IVMULeakDetector.StackLogReader]
//   - [IVMULeakDetector.SuppressOutput]
//   - [IVMULeakDetector.SetSuppressOutput]
//   - [IVMULeakDetector.Task]
//   - [IVMULeakDetector.InitWithTaskGraphScannerStackLogReader]
//   - [IVMULeakDetector.InitWithVMUTaskGraphScannerStackLogReader]
type IVMULeakDetector interface {
	objectivec.IObject

	// Topic: Methods

	Abandoned() unsafe.Pointer
	SetAbandoned(value unsafe.Pointer)
	AbandonedCount() uint32
	SetAbandonedCount(value uint32)
	AbandonedSize() uint64
	SetAbandonedSize(value uint64)
	AllocationsCount() uint32
	SetAllocationsCount(value uint32)
	AllocationsSize() uint64
	SetAllocationsSize(value uint64)
	BuildLeakTree()
	CheckAbandoned() bool
	SetCheckAbandoned(value bool)
	CheckTaskExistence() bool
	DebugTimer() IVMUDebugTimer
	SetDebugTimer(value IVMUDebugTimer)
	DetectLeaksWithError() (uint32, error)
	DoNormalLeakDetectionWithError() (uint32, error)
	DoNormalLeakDetectionWithExtraOptionsError(options uint64) (uint32, error)
	FcloseOutput() bool
	SetFcloseOutput(value bool)
	FullStacks() bool
	SetFullStacks(value bool)
	Graph() IVMUProcessObjectGraph
	GroupByType() bool
	SetGroupByType(value bool)
	LeakTreeRootsArray() foundation.INSArray
	SetLeakTreeRootsArray(value foundation.INSArray)
	LeakedAllocationsCount() uint32
	SetLeakedAllocationsCount(value uint32)
	LeakedAllocationsSize() uint64
	SetLeakedAllocationsSize(value uint64)
	LeakedGraph() IVMUProcessObjectGraph
	SetLeakedGraph(value IVMUProcessObjectGraph)
	LeakedNodes() unsafe.Pointer
	SetLeakedNodes(value unsafe.Pointer)
	NodeDescription(description uint32) objectivec.IObject
	NodeDescriptionUsingDetails(description uint32, details unsafe.Pointer) objectivec.IObject
	NodeTypeDescriptionDetailsMallocBySize(description uint32, details unsafe.Pointer, size bool) objectivec.IObject
	ObjectContentLevel() uint32
	SetObjectContentLevel(value uint32)
	OutputFile() *SFILE
	SetOutputFile(value *SFILE)
	OutputString() foundation.NSMutableString
	SetOutputString(value foundation.NSMutableString)
	PrintContentsSize(contents unsafe.Pointer, size uint64)
	PrintLeakTree()
	PrintLeakTreeWithExtraOptions(options uint64)
	Printout(printout string)
	ReferenceTreeShowRegionVirtualSize() bool
	SetReferenceTreeShowRegionVirtualSize(value bool)
	Scanner() IVMUTaskMemoryScanner
	ScannerOrGraph() objectivec.IObject
	ShowBinaryContents() bool
	SetShowBinaryContents(value bool)
	ShowContext() bool
	SetShowContext(value bool)
	ShowLeakedVMregions() bool
	SetShowLeakedVMregions(value bool)
	ShowListOfLeaks() bool
	SetShowListOfLeaks(value bool)
	ShowOnlyVMregions() bool
	SetShowOnlyVMregions(value bool)
	ShowRawClassNames() bool
	SetShowRawClassNames(value bool)
	StackLogReader() unsafe.Pointer
	SuppressOutput() bool
	SetSuppressOutput(value bool)
	Task() IVMUTask
	InitWithTaskGraphScannerStackLogReader(task uint32, graph objectivec.IObject, scanner objectivec.IObject, reader objectivec.IObject) VMULeakDetector
	InitWithVMUTaskGraphScannerStackLogReader(vMUTask objectivec.IObject, graph objectivec.IObject, scanner objectivec.IObject, reader objectivec.IObject) VMULeakDetector
}

// Init initializes the instance.
func (v VMULeakDetector) Init() VMULeakDetector {
	rv := objc.SendIfResponds[VMULeakDetector](v.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (v VMULeakDetector) Autorelease() VMULeakDetector {
	rv := objc.SendIfResponds[VMULeakDetector](v.ID, objc.Sel("autorelease"))
	return rv
}

// NewVMULeakDetector creates a new VMULeakDetector instance.
func NewVMULeakDetector() VMULeakDetector {
	class := getVMULeakDetectorClass()
	rv := objc.SendIfResponds[VMULeakDetector](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewVMULeakDetectorWithTaskGraphScannerStackLogReader(task uint32, graph objectivec.IObject, scanner objectivec.IObject, reader objectivec.IObject) VMULeakDetector {
	instance := getVMULeakDetectorClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithTask:graph:scanner:stackLogReader:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMULeakDetector{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithTask:graph:scanner:stackLogReader:"), task, graph, scanner, reader)
	return VMULeakDetectorFromID(rv)
}

func NewVMULeakDetectorWithVMUTaskGraphScannerStackLogReader(vMUTask objectivec.IObject, graph objectivec.IObject, scanner objectivec.IObject, reader objectivec.IObject) VMULeakDetector {
	instance := getVMULeakDetectorClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithVMUTask:graph:scanner:stackLogReader:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMULeakDetector{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithVMUTask:graph:scanner:stackLogReader:"), vMUTask, graph, scanner, reader)
	return VMULeakDetectorFromID(rv)
}

func (v VMULeakDetector) BuildLeakTree() {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("buildLeakTree"))
}
func (v VMULeakDetector) CheckTaskExistence() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("checkTaskExistence"))
	return rv
}
func (v VMULeakDetector) DetectLeaksWithError() (uint32, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("detectLeaksWithError:"), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return 0, foundation.NSErrorFrom(errorPtr)
	}
	return rv, nil

}
func (v VMULeakDetector) DoNormalLeakDetectionWithError() (uint32, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("doNormalLeakDetectionWithError:"), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return 0, foundation.NSErrorFrom(errorPtr)
	}
	return rv, nil

}
func (v VMULeakDetector) DoNormalLeakDetectionWithExtraOptionsError(options uint64) (uint32, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("doNormalLeakDetectionWithExtraOptions:error:"), options, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return 0, foundation.NSErrorFrom(errorPtr)
	}
	return rv, nil

}
func (v VMULeakDetector) NodeDescription(description uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("nodeDescription:"), description)
	return objectivec.Object{ID: rv}
}
func (v VMULeakDetector) NodeDescriptionUsingDetails(description uint32, details unsafe.Pointer) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("nodeDescription:usingDetails:"), description, details)
	return objectivec.Object{ID: rv}
}
func (v VMULeakDetector) NodeTypeDescriptionDetailsMallocBySize(description uint32, details unsafe.Pointer, size bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("nodeTypeDescription:details:mallocBySize:"), description, details, size)
	return objectivec.Object{ID: rv}
}
func (v VMULeakDetector) PrintContentsSize(contents unsafe.Pointer, size uint64) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("printContents:size:"), contents, size)
}
func (v VMULeakDetector) PrintLeakTree() {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("printLeakTree"))
}
func (v VMULeakDetector) PrintLeakTreeWithExtraOptions(options uint64) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("printLeakTreeWithExtraOptions:"), options)
}
func (v VMULeakDetector) Printout(printout string) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("printout:"), unsafe.Pointer(unsafe.StringData(printout+"\x00")))
}
func (v VMULeakDetector) ScannerOrGraph() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("scannerOrGraph"))
	return objectivec.Object{ID: rv}
}
func (v VMULeakDetector) InitWithTaskGraphScannerStackLogReader(task uint32, graph objectivec.IObject, scanner objectivec.IObject, reader objectivec.IObject) VMULeakDetector {
	rv := objc.SendIfResponds[VMULeakDetector](v.ID, objc.Sel("initWithTask:graph:scanner:stackLogReader:"), task, graph, scanner, reader)
	return rv
}
func (v VMULeakDetector) InitWithVMUTaskGraphScannerStackLogReader(vMUTask objectivec.IObject, graph objectivec.IObject, scanner objectivec.IObject, reader objectivec.IObject) VMULeakDetector {
	rv := objc.SendIfResponds[VMULeakDetector](v.ID, objc.Sel("initWithVMUTask:graph:scanner:stackLogReader:"), vMUTask, graph, scanner, reader)
	return rv
}

func (_VMULeakDetectorClass VMULeakDetectorClass) _consolidatedRootLeakDescriptionsForTree(tree objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_VMULeakDetectorClass.class), objc.Sel("_consolidatedRootLeakDescriptionsForTree:"), tree)
	return objectivec.Object{ID: rv}
}
func (_VMULeakDetectorClass VMULeakDetectorClass) ConsolidatedRootLeakDescriptionsForTree(tree objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_VMULeakDetectorClass.class), objc.Sel("consolidatedRootLeakDescriptionsForTree:"), tree)
	return objectivec.Object{ID: rv}
}

func (v VMULeakDetector) Abandoned() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](v.ID, objc.Sel("abandoned"))
	return rv
}
func (v VMULeakDetector) SetAbandoned(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setAbandoned:"), value)
}
func (v VMULeakDetector) AbandonedCount() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("abandonedCount"))
	return rv
}
func (v VMULeakDetector) SetAbandonedCount(value uint32) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setAbandonedCount:"), value)
}
func (v VMULeakDetector) AbandonedSize() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("abandonedSize"))
	return rv
}
func (v VMULeakDetector) SetAbandonedSize(value uint64) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setAbandonedSize:"), value)
}
func (v VMULeakDetector) AllocationsCount() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("allocationsCount"))
	return rv
}
func (v VMULeakDetector) SetAllocationsCount(value uint32) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setAllocationsCount:"), value)
}
func (v VMULeakDetector) AllocationsSize() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("allocationsSize"))
	return rv
}
func (v VMULeakDetector) SetAllocationsSize(value uint64) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setAllocationsSize:"), value)
}
func (v VMULeakDetector) CheckAbandoned() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("checkAbandoned"))
	return rv
}
func (v VMULeakDetector) SetCheckAbandoned(value bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setCheckAbandoned:"), value)
}
func (v VMULeakDetector) DebugTimer() IVMUDebugTimer {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("debugTimer"))
	return VMUDebugTimerFromID(objc.ID(rv))
}
func (v VMULeakDetector) SetDebugTimer(value IVMUDebugTimer) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setDebugTimer:"), value)
}
func (v VMULeakDetector) FcloseOutput() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("fcloseOutput"))
	return rv
}
func (v VMULeakDetector) SetFcloseOutput(value bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setFcloseOutput:"), value)
}
func (v VMULeakDetector) FullStacks() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("fullStacks"))
	return rv
}
func (v VMULeakDetector) SetFullStacks(value bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setFullStacks:"), value)
}
func (v VMULeakDetector) Graph() IVMUProcessObjectGraph {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("graph"))
	return VMUProcessObjectGraphFromID(objc.ID(rv))
}
func (v VMULeakDetector) GroupByType() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("groupByType"))
	return rv
}
func (v VMULeakDetector) SetGroupByType(value bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setGroupByType:"), value)
}
func (v VMULeakDetector) LeakTreeRootsArray() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("leakTreeRootsArray"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (v VMULeakDetector) SetLeakTreeRootsArray(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setLeakTreeRootsArray:"), value)
}
func (v VMULeakDetector) LeakedAllocationsCount() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("leakedAllocationsCount"))
	return rv
}
func (v VMULeakDetector) SetLeakedAllocationsCount(value uint32) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setLeakedAllocationsCount:"), value)
}
func (v VMULeakDetector) LeakedAllocationsSize() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("leakedAllocationsSize"))
	return rv
}
func (v VMULeakDetector) SetLeakedAllocationsSize(value uint64) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setLeakedAllocationsSize:"), value)
}
func (v VMULeakDetector) LeakedGraph() IVMUProcessObjectGraph {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("leakedGraph"))
	return VMUProcessObjectGraphFromID(objc.ID(rv))
}
func (v VMULeakDetector) SetLeakedGraph(value IVMUProcessObjectGraph) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setLeakedGraph:"), value)
}
func (v VMULeakDetector) LeakedNodes() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](v.ID, objc.Sel("leakedNodes"))
	return rv
}
func (v VMULeakDetector) SetLeakedNodes(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setLeakedNodes:"), value)
}
func (v VMULeakDetector) ObjectContentLevel() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("objectContentLevel"))
	return rv
}
func (v VMULeakDetector) SetObjectContentLevel(value uint32) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setObjectContentLevel:"), value)
}
func (v VMULeakDetector) OutputFile() *SFILE {
	rv := objc.SendIfResponds[unsafe.Pointer](v.ID, objc.Sel("outputFile"))
	return (*SFILE)(rv)
}
func (v VMULeakDetector) SetOutputFile(value *SFILE) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setOutputFile:"), value)
}
func (v VMULeakDetector) OutputString() foundation.NSMutableString {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("outputString"))
	return foundation.NSMutableStringFromID(objc.ID(rv))
}
func (v VMULeakDetector) SetOutputString(value foundation.NSMutableString) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setOutputString:"), value)
}
func (v VMULeakDetector) ReferenceTreeShowRegionVirtualSize() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("referenceTreeShowRegionVirtualSize"))
	return rv
}
func (v VMULeakDetector) SetReferenceTreeShowRegionVirtualSize(value bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setReferenceTreeShowRegionVirtualSize:"), value)
}
func (v VMULeakDetector) Scanner() IVMUTaskMemoryScanner {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("scanner"))
	return VMUTaskMemoryScannerFromID(objc.ID(rv))
}
func (v VMULeakDetector) ShowBinaryContents() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("showBinaryContents"))
	return rv
}
func (v VMULeakDetector) SetShowBinaryContents(value bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setShowBinaryContents:"), value)
}
func (v VMULeakDetector) ShowContext() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("showContext"))
	return rv
}
func (v VMULeakDetector) SetShowContext(value bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setShowContext:"), value)
}
func (v VMULeakDetector) ShowLeakedVMregions() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("showLeakedVMregions"))
	return rv
}
func (v VMULeakDetector) SetShowLeakedVMregions(value bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setShowLeakedVMregions:"), value)
}
func (v VMULeakDetector) ShowListOfLeaks() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("showListOfLeaks"))
	return rv
}
func (v VMULeakDetector) SetShowListOfLeaks(value bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setShowListOfLeaks:"), value)
}
func (v VMULeakDetector) ShowOnlyVMregions() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("showOnlyVMregions"))
	return rv
}
func (v VMULeakDetector) SetShowOnlyVMregions(value bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setShowOnlyVMregions:"), value)
}
func (v VMULeakDetector) ShowRawClassNames() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("showRawClassNames"))
	return rv
}
func (v VMULeakDetector) SetShowRawClassNames(value bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setShowRawClassNames:"), value)
}
func (v VMULeakDetector) StackLogReader() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](v.ID, objc.Sel("stackLogReader"))
	return rv
}
func (v VMULeakDetector) SuppressOutput() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("suppressOutput"))
	return rv
}
func (v VMULeakDetector) SetSuppressOutput(value bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setSuppressOutput:"), value)
}
func (v VMULeakDetector) Task() IVMUTask {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("task"))
	return VMUTaskFromID(objc.ID(rv))
}
