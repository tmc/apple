// Code generated from Apple documentation for symbolicationdt. DO NOT EDIT.

package symbolicationdt

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DvtVMULeakDetector] class.
var (
	_DvtVMULeakDetectorClass     DvtVMULeakDetectorClass
	_DvtVMULeakDetectorClassOnce sync.Once
)

func getDvtVMULeakDetectorClass() DvtVMULeakDetectorClass {
	_DvtVMULeakDetectorClassOnce.Do(func() {
		_DvtVMULeakDetectorClass = DvtVMULeakDetectorClass{class: objc.GetClass("DVT_VMULeakDetector")}
	})
	return _DvtVMULeakDetectorClass
}

// GetDvtVMULeakDetectorClass returns the class object for DVT_VMULeakDetector.
func GetDvtVMULeakDetectorClass() DvtVMULeakDetectorClass {
	return getDvtVMULeakDetectorClass()
}

type DvtVMULeakDetectorClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DvtVMULeakDetectorClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DvtVMULeakDetectorClass) Alloc() DvtVMULeakDetector {
	rv := objc.SendIfResponds[DvtVMULeakDetector](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DvtVMULeakDetector.Abandoned]
//   - [DvtVMULeakDetector.SetAbandoned]
//   - [DvtVMULeakDetector.AbandonedCount]
//   - [DvtVMULeakDetector.SetAbandonedCount]
//   - [DvtVMULeakDetector.AbandonedSize]
//   - [DvtVMULeakDetector.SetAbandonedSize]
//   - [DvtVMULeakDetector.AllocationsCount]
//   - [DvtVMULeakDetector.SetAllocationsCount]
//   - [DvtVMULeakDetector.AllocationsSize]
//   - [DvtVMULeakDetector.SetAllocationsSize]
//   - [DvtVMULeakDetector.BuildLeakTree]
//   - [DvtVMULeakDetector.CheckAbandoned]
//   - [DvtVMULeakDetector.SetCheckAbandoned]
//   - [DvtVMULeakDetector.CheckTaskExistence]
//   - [DvtVMULeakDetector.DebugTimer]
//   - [DvtVMULeakDetector.SetDebugTimer]
//   - [DvtVMULeakDetector.DetectLeaksWithError]
//   - [DvtVMULeakDetector.DoNormalLeakDetectionWithError]
//   - [DvtVMULeakDetector.DoNormalLeakDetectionWithExtraOptionsError]
//   - [DvtVMULeakDetector.FcloseOutput]
//   - [DvtVMULeakDetector.SetFcloseOutput]
//   - [DvtVMULeakDetector.FullStacks]
//   - [DvtVMULeakDetector.SetFullStacks]
//   - [DvtVMULeakDetector.Graph]
//   - [DvtVMULeakDetector.GroupByType]
//   - [DvtVMULeakDetector.SetGroupByType]
//   - [DvtVMULeakDetector.LeakTreeRootsArray]
//   - [DvtVMULeakDetector.SetLeakTreeRootsArray]
//   - [DvtVMULeakDetector.LeakedAllocationsCount]
//   - [DvtVMULeakDetector.SetLeakedAllocationsCount]
//   - [DvtVMULeakDetector.LeakedAllocationsSize]
//   - [DvtVMULeakDetector.SetLeakedAllocationsSize]
//   - [DvtVMULeakDetector.LeakedGraph]
//   - [DvtVMULeakDetector.SetLeakedGraph]
//   - [DvtVMULeakDetector.LeakedNodes]
//   - [DvtVMULeakDetector.SetLeakedNodes]
//   - [DvtVMULeakDetector.NodeDescription]
//   - [DvtVMULeakDetector.NodeDescriptionUsingDetails]
//   - [DvtVMULeakDetector.NodeTypeDescriptionDetailsMallocBySize]
//   - [DvtVMULeakDetector.ObjectContentLevel]
//   - [DvtVMULeakDetector.SetObjectContentLevel]
//   - [DvtVMULeakDetector.OutputFile]
//   - [DvtVMULeakDetector.SetOutputFile]
//   - [DvtVMULeakDetector.OutputString]
//   - [DvtVMULeakDetector.SetOutputString]
//   - [DvtVMULeakDetector.PrintContentsSize]
//   - [DvtVMULeakDetector.PrintLeakTree]
//   - [DvtVMULeakDetector.PrintLeakTreeWithExtraOptions]
//   - [DvtVMULeakDetector.Printout]
//   - [DvtVMULeakDetector.ReferenceTreeShowRegionVirtualSize]
//   - [DvtVMULeakDetector.SetReferenceTreeShowRegionVirtualSize]
//   - [DvtVMULeakDetector.Scanner]
//   - [DvtVMULeakDetector.ScannerOrGraph]
//   - [DvtVMULeakDetector.ShowBinaryContents]
//   - [DvtVMULeakDetector.SetShowBinaryContents]
//   - [DvtVMULeakDetector.ShowContext]
//   - [DvtVMULeakDetector.SetShowContext]
//   - [DvtVMULeakDetector.ShowLeakedVMregions]
//   - [DvtVMULeakDetector.SetShowLeakedVMregions]
//   - [DvtVMULeakDetector.ShowListOfLeaks]
//   - [DvtVMULeakDetector.SetShowListOfLeaks]
//   - [DvtVMULeakDetector.ShowOnlyVMregions]
//   - [DvtVMULeakDetector.SetShowOnlyVMregions]
//   - [DvtVMULeakDetector.ShowRawClassNames]
//   - [DvtVMULeakDetector.SetShowRawClassNames]
//   - [DvtVMULeakDetector.StackLogReader]
//   - [DvtVMULeakDetector.SuppressOutput]
//   - [DvtVMULeakDetector.SetSuppressOutput]
//   - [DvtVMULeakDetector.Task]
//   - [DvtVMULeakDetector.InitWithTaskGraphScannerStackLogReader]
//   - [DvtVMULeakDetector.InitWithVMUTaskGraphScannerStackLogReader]
type DvtVMULeakDetector struct {
	objectivec.Object
}

// DvtVMULeakDetectorFromID constructs a [DvtVMULeakDetector] from an objc.ID.
func DvtVMULeakDetectorFromID(id objc.ID) DvtVMULeakDetector {
	return DvtVMULeakDetector{objectivec.Object{ID: id}}
}

// DVT_VMULeakDetectorFromID is an alias for [DvtVMULeakDetectorFromID] for cross-framework compatibility.
func DVT_VMULeakDetectorFromID(id objc.ID) DvtVMULeakDetector { return DvtVMULeakDetectorFromID(id) }

// Ensure DvtVMULeakDetector implements IDvtVMULeakDetector.
var _ IDvtVMULeakDetector = DvtVMULeakDetector{}

// An interface definition for the [DvtVMULeakDetector] class.
//
// # Methods
//
//   - [IDvtVMULeakDetector.Abandoned]
//   - [IDvtVMULeakDetector.SetAbandoned]
//   - [IDvtVMULeakDetector.AbandonedCount]
//   - [IDvtVMULeakDetector.SetAbandonedCount]
//   - [IDvtVMULeakDetector.AbandonedSize]
//   - [IDvtVMULeakDetector.SetAbandonedSize]
//   - [IDvtVMULeakDetector.AllocationsCount]
//   - [IDvtVMULeakDetector.SetAllocationsCount]
//   - [IDvtVMULeakDetector.AllocationsSize]
//   - [IDvtVMULeakDetector.SetAllocationsSize]
//   - [IDvtVMULeakDetector.BuildLeakTree]
//   - [IDvtVMULeakDetector.CheckAbandoned]
//   - [IDvtVMULeakDetector.SetCheckAbandoned]
//   - [IDvtVMULeakDetector.CheckTaskExistence]
//   - [IDvtVMULeakDetector.DebugTimer]
//   - [IDvtVMULeakDetector.SetDebugTimer]
//   - [IDvtVMULeakDetector.DetectLeaksWithError]
//   - [IDvtVMULeakDetector.DoNormalLeakDetectionWithError]
//   - [IDvtVMULeakDetector.DoNormalLeakDetectionWithExtraOptionsError]
//   - [IDvtVMULeakDetector.FcloseOutput]
//   - [IDvtVMULeakDetector.SetFcloseOutput]
//   - [IDvtVMULeakDetector.FullStacks]
//   - [IDvtVMULeakDetector.SetFullStacks]
//   - [IDvtVMULeakDetector.Graph]
//   - [IDvtVMULeakDetector.GroupByType]
//   - [IDvtVMULeakDetector.SetGroupByType]
//   - [IDvtVMULeakDetector.LeakTreeRootsArray]
//   - [IDvtVMULeakDetector.SetLeakTreeRootsArray]
//   - [IDvtVMULeakDetector.LeakedAllocationsCount]
//   - [IDvtVMULeakDetector.SetLeakedAllocationsCount]
//   - [IDvtVMULeakDetector.LeakedAllocationsSize]
//   - [IDvtVMULeakDetector.SetLeakedAllocationsSize]
//   - [IDvtVMULeakDetector.LeakedGraph]
//   - [IDvtVMULeakDetector.SetLeakedGraph]
//   - [IDvtVMULeakDetector.LeakedNodes]
//   - [IDvtVMULeakDetector.SetLeakedNodes]
//   - [IDvtVMULeakDetector.NodeDescription]
//   - [IDvtVMULeakDetector.NodeDescriptionUsingDetails]
//   - [IDvtVMULeakDetector.NodeTypeDescriptionDetailsMallocBySize]
//   - [IDvtVMULeakDetector.ObjectContentLevel]
//   - [IDvtVMULeakDetector.SetObjectContentLevel]
//   - [IDvtVMULeakDetector.OutputFile]
//   - [IDvtVMULeakDetector.SetOutputFile]
//   - [IDvtVMULeakDetector.OutputString]
//   - [IDvtVMULeakDetector.SetOutputString]
//   - [IDvtVMULeakDetector.PrintContentsSize]
//   - [IDvtVMULeakDetector.PrintLeakTree]
//   - [IDvtVMULeakDetector.PrintLeakTreeWithExtraOptions]
//   - [IDvtVMULeakDetector.Printout]
//   - [IDvtVMULeakDetector.ReferenceTreeShowRegionVirtualSize]
//   - [IDvtVMULeakDetector.SetReferenceTreeShowRegionVirtualSize]
//   - [IDvtVMULeakDetector.Scanner]
//   - [IDvtVMULeakDetector.ScannerOrGraph]
//   - [IDvtVMULeakDetector.ShowBinaryContents]
//   - [IDvtVMULeakDetector.SetShowBinaryContents]
//   - [IDvtVMULeakDetector.ShowContext]
//   - [IDvtVMULeakDetector.SetShowContext]
//   - [IDvtVMULeakDetector.ShowLeakedVMregions]
//   - [IDvtVMULeakDetector.SetShowLeakedVMregions]
//   - [IDvtVMULeakDetector.ShowListOfLeaks]
//   - [IDvtVMULeakDetector.SetShowListOfLeaks]
//   - [IDvtVMULeakDetector.ShowOnlyVMregions]
//   - [IDvtVMULeakDetector.SetShowOnlyVMregions]
//   - [IDvtVMULeakDetector.ShowRawClassNames]
//   - [IDvtVMULeakDetector.SetShowRawClassNames]
//   - [IDvtVMULeakDetector.StackLogReader]
//   - [IDvtVMULeakDetector.SuppressOutput]
//   - [IDvtVMULeakDetector.SetSuppressOutput]
//   - [IDvtVMULeakDetector.Task]
//   - [IDvtVMULeakDetector.InitWithTaskGraphScannerStackLogReader]
//   - [IDvtVMULeakDetector.InitWithVMUTaskGraphScannerStackLogReader]
type IDvtVMULeakDetector interface {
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
	DebugTimer() IDvtVMUDebugTimer
	SetDebugTimer(value IDvtVMUDebugTimer)
	DetectLeaksWithError() (uint32, error)
	DoNormalLeakDetectionWithError() (uint32, error)
	DoNormalLeakDetectionWithExtraOptionsError(options uint64) (uint32, error)
	FcloseOutput() bool
	SetFcloseOutput(value bool)
	FullStacks() bool
	SetFullStacks(value bool)
	Graph() IDvtVMUProcessObjectGraph
	GroupByType() bool
	SetGroupByType(value bool)
	LeakTreeRootsArray() foundation.INSArray
	SetLeakTreeRootsArray(value foundation.INSArray)
	LeakedAllocationsCount() uint32
	SetLeakedAllocationsCount(value uint32)
	LeakedAllocationsSize() uint64
	SetLeakedAllocationsSize(value uint64)
	LeakedGraph() IDvtVMUProcessObjectGraph
	SetLeakedGraph(value IDvtVMUProcessObjectGraph)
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
	Scanner() IDvtVMUTaskMemoryScanner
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
	Task() IDvtVMUTask
	InitWithTaskGraphScannerStackLogReader(task uint32, graph objectivec.IObject, scanner objectivec.IObject, reader objectivec.IObject) DvtVMULeakDetector
	InitWithVMUTaskGraphScannerStackLogReader(vMUTask objectivec.IObject, graph objectivec.IObject, scanner objectivec.IObject, reader objectivec.IObject) DvtVMULeakDetector
}

// Init initializes the instance.
func (d DvtVMULeakDetector) Init() DvtVMULeakDetector {
	rv := objc.SendIfResponds[DvtVMULeakDetector](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DvtVMULeakDetector) Autorelease() DvtVMULeakDetector {
	rv := objc.SendIfResponds[DvtVMULeakDetector](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDvtVMULeakDetector creates a new DvtVMULeakDetector instance.
func NewDvtVMULeakDetector() DvtVMULeakDetector {
	class := getDvtVMULeakDetectorClass()
	rv := objc.SendIfResponds[DvtVMULeakDetector](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDvtVMULeakDetectorWithTaskGraphScannerStackLogReader(task uint32, graph objectivec.IObject, scanner objectivec.IObject, reader objectivec.IObject) DvtVMULeakDetector {
	instance := getDvtVMULeakDetectorClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithTask:graph:scanner:stackLogReader:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMULeakDetector{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithTask:graph:scanner:stackLogReader:"), task, graph, scanner, reader)
	return DvtVMULeakDetectorFromID(rv)
}

func NewDvtVMULeakDetectorWithVMUTaskGraphScannerStackLogReader(vMUTask objectivec.IObject, graph objectivec.IObject, scanner objectivec.IObject, reader objectivec.IObject) DvtVMULeakDetector {
	instance := getDvtVMULeakDetectorClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithVMUTask:graph:scanner:stackLogReader:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMULeakDetector{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithVMUTask:graph:scanner:stackLogReader:"), vMUTask, graph, scanner, reader)
	return DvtVMULeakDetectorFromID(rv)
}

func (d DvtVMULeakDetector) BuildLeakTree() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("buildLeakTree"))
}
func (d DvtVMULeakDetector) CheckTaskExistence() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("checkTaskExistence"))
	return rv
}
func (d DvtVMULeakDetector) DetectLeaksWithError() (uint32, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("detectLeaksWithError:"), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return 0, foundation.NSErrorFrom(errorPtr)
	}
	return rv, nil

}
func (d DvtVMULeakDetector) DoNormalLeakDetectionWithError() (uint32, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("doNormalLeakDetectionWithError:"), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return 0, foundation.NSErrorFrom(errorPtr)
	}
	return rv, nil

}
func (d DvtVMULeakDetector) DoNormalLeakDetectionWithExtraOptionsError(options uint64) (uint32, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("doNormalLeakDetectionWithExtraOptions:error:"), options, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return 0, foundation.NSErrorFrom(errorPtr)
	}
	return rv, nil

}
func (d DvtVMULeakDetector) NodeDescription(description uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("nodeDescription:"), description)
	return objectivec.Object{ID: rv}
}
func (d DvtVMULeakDetector) NodeDescriptionUsingDetails(description uint32, details unsafe.Pointer) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("nodeDescription:usingDetails:"), description, details)
	return objectivec.Object{ID: rv}
}
func (d DvtVMULeakDetector) NodeTypeDescriptionDetailsMallocBySize(description uint32, details unsafe.Pointer, size bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("nodeTypeDescription:details:mallocBySize:"), description, details, size)
	return objectivec.Object{ID: rv}
}
func (d DvtVMULeakDetector) PrintContentsSize(contents unsafe.Pointer, size uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("printContents:size:"), contents, size)
}
func (d DvtVMULeakDetector) PrintLeakTree() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("printLeakTree"))
}
func (d DvtVMULeakDetector) PrintLeakTreeWithExtraOptions(options uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("printLeakTreeWithExtraOptions:"), options)
}
func (d DvtVMULeakDetector) Printout(printout string) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("printout:"), unsafe.Pointer(unsafe.StringData(printout+"\x00")))
}
func (d DvtVMULeakDetector) ScannerOrGraph() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("scannerOrGraph"))
	return objectivec.Object{ID: rv}
}
func (d DvtVMULeakDetector) InitWithTaskGraphScannerStackLogReader(task uint32, graph objectivec.IObject, scanner objectivec.IObject, reader objectivec.IObject) DvtVMULeakDetector {
	rv := objc.SendIfResponds[DvtVMULeakDetector](d.ID, objc.Sel("initWithTask:graph:scanner:stackLogReader:"), task, graph, scanner, reader)
	return rv
}
func (d DvtVMULeakDetector) InitWithVMUTaskGraphScannerStackLogReader(vMUTask objectivec.IObject, graph objectivec.IObject, scanner objectivec.IObject, reader objectivec.IObject) DvtVMULeakDetector {
	rv := objc.SendIfResponds[DvtVMULeakDetector](d.ID, objc.Sel("initWithVMUTask:graph:scanner:stackLogReader:"), vMUTask, graph, scanner, reader)
	return rv
}

func (_DvtVMULeakDetectorClass DvtVMULeakDetectorClass) _consolidatedRootLeakDescriptionsForTree(tree objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_DvtVMULeakDetectorClass.class), objc.Sel("_consolidatedRootLeakDescriptionsForTree:"), tree)
	return objectivec.Object{ID: rv}
}
func (_DvtVMULeakDetectorClass DvtVMULeakDetectorClass) ConsolidatedRootLeakDescriptionsForTree(tree objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_DvtVMULeakDetectorClass.class), objc.Sel("consolidatedRootLeakDescriptionsForTree:"), tree)
	return objectivec.Object{ID: rv}
}

func (d DvtVMULeakDetector) Abandoned() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("abandoned"))
	return rv
}
func (d DvtVMULeakDetector) SetAbandoned(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setAbandoned:"), value)
}
func (d DvtVMULeakDetector) AbandonedCount() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("abandonedCount"))
	return rv
}
func (d DvtVMULeakDetector) SetAbandonedCount(value uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setAbandonedCount:"), value)
}
func (d DvtVMULeakDetector) AbandonedSize() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("abandonedSize"))
	return rv
}
func (d DvtVMULeakDetector) SetAbandonedSize(value uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setAbandonedSize:"), value)
}
func (d DvtVMULeakDetector) AllocationsCount() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("allocationsCount"))
	return rv
}
func (d DvtVMULeakDetector) SetAllocationsCount(value uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setAllocationsCount:"), value)
}
func (d DvtVMULeakDetector) AllocationsSize() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("allocationsSize"))
	return rv
}
func (d DvtVMULeakDetector) SetAllocationsSize(value uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setAllocationsSize:"), value)
}
func (d DvtVMULeakDetector) CheckAbandoned() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("checkAbandoned"))
	return rv
}
func (d DvtVMULeakDetector) SetCheckAbandoned(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setCheckAbandoned:"), value)
}
func (d DvtVMULeakDetector) DebugTimer() IDvtVMUDebugTimer {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("debugTimer"))
	return DvtVMUDebugTimerFromID(objc.ID(rv))
}
func (d DvtVMULeakDetector) SetDebugTimer(value IDvtVMUDebugTimer) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setDebugTimer:"), value)
}
func (d DvtVMULeakDetector) FcloseOutput() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("fcloseOutput"))
	return rv
}
func (d DvtVMULeakDetector) SetFcloseOutput(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setFcloseOutput:"), value)
}
func (d DvtVMULeakDetector) FullStacks() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("fullStacks"))
	return rv
}
func (d DvtVMULeakDetector) SetFullStacks(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setFullStacks:"), value)
}
func (d DvtVMULeakDetector) Graph() IDvtVMUProcessObjectGraph {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("graph"))
	return DvtVMUProcessObjectGraphFromID(objc.ID(rv))
}
func (d DvtVMULeakDetector) GroupByType() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("groupByType"))
	return rv
}
func (d DvtVMULeakDetector) SetGroupByType(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setGroupByType:"), value)
}
func (d DvtVMULeakDetector) LeakTreeRootsArray() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("leakTreeRootsArray"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (d DvtVMULeakDetector) SetLeakTreeRootsArray(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setLeakTreeRootsArray:"), value)
}
func (d DvtVMULeakDetector) LeakedAllocationsCount() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("leakedAllocationsCount"))
	return rv
}
func (d DvtVMULeakDetector) SetLeakedAllocationsCount(value uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setLeakedAllocationsCount:"), value)
}
func (d DvtVMULeakDetector) LeakedAllocationsSize() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("leakedAllocationsSize"))
	return rv
}
func (d DvtVMULeakDetector) SetLeakedAllocationsSize(value uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setLeakedAllocationsSize:"), value)
}
func (d DvtVMULeakDetector) LeakedGraph() IDvtVMUProcessObjectGraph {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("leakedGraph"))
	return DvtVMUProcessObjectGraphFromID(objc.ID(rv))
}
func (d DvtVMULeakDetector) SetLeakedGraph(value IDvtVMUProcessObjectGraph) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setLeakedGraph:"), value)
}
func (d DvtVMULeakDetector) LeakedNodes() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("leakedNodes"))
	return rv
}
func (d DvtVMULeakDetector) SetLeakedNodes(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setLeakedNodes:"), value)
}
func (d DvtVMULeakDetector) ObjectContentLevel() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("objectContentLevel"))
	return rv
}
func (d DvtVMULeakDetector) SetObjectContentLevel(value uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setObjectContentLevel:"), value)
}
func (d DvtVMULeakDetector) OutputFile() *SFILE {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("outputFile"))
	return (*SFILE)(rv)
}
func (d DvtVMULeakDetector) SetOutputFile(value *SFILE) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setOutputFile:"), value)
}
func (d DvtVMULeakDetector) OutputString() foundation.NSMutableString {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("outputString"))
	return foundation.NSMutableStringFromID(objc.ID(rv))
}
func (d DvtVMULeakDetector) SetOutputString(value foundation.NSMutableString) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setOutputString:"), value)
}
func (d DvtVMULeakDetector) ReferenceTreeShowRegionVirtualSize() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("referenceTreeShowRegionVirtualSize"))
	return rv
}
func (d DvtVMULeakDetector) SetReferenceTreeShowRegionVirtualSize(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setReferenceTreeShowRegionVirtualSize:"), value)
}
func (d DvtVMULeakDetector) Scanner() IDvtVMUTaskMemoryScanner {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("scanner"))
	return DvtVMUTaskMemoryScannerFromID(objc.ID(rv))
}
func (d DvtVMULeakDetector) ShowBinaryContents() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("showBinaryContents"))
	return rv
}
func (d DvtVMULeakDetector) SetShowBinaryContents(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setShowBinaryContents:"), value)
}
func (d DvtVMULeakDetector) ShowContext() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("showContext"))
	return rv
}
func (d DvtVMULeakDetector) SetShowContext(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setShowContext:"), value)
}
func (d DvtVMULeakDetector) ShowLeakedVMregions() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("showLeakedVMregions"))
	return rv
}
func (d DvtVMULeakDetector) SetShowLeakedVMregions(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setShowLeakedVMregions:"), value)
}
func (d DvtVMULeakDetector) ShowListOfLeaks() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("showListOfLeaks"))
	return rv
}
func (d DvtVMULeakDetector) SetShowListOfLeaks(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setShowListOfLeaks:"), value)
}
func (d DvtVMULeakDetector) ShowOnlyVMregions() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("showOnlyVMregions"))
	return rv
}
func (d DvtVMULeakDetector) SetShowOnlyVMregions(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setShowOnlyVMregions:"), value)
}
func (d DvtVMULeakDetector) ShowRawClassNames() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("showRawClassNames"))
	return rv
}
func (d DvtVMULeakDetector) SetShowRawClassNames(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setShowRawClassNames:"), value)
}
func (d DvtVMULeakDetector) StackLogReader() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("stackLogReader"))
	return rv
}
func (d DvtVMULeakDetector) SuppressOutput() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("suppressOutput"))
	return rv
}
func (d DvtVMULeakDetector) SetSuppressOutput(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setSuppressOutput:"), value)
}
func (d DvtVMULeakDetector) Task() IDvtVMUTask {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("task"))
	return DvtVMUTaskFromID(objc.ID(rv))
}
