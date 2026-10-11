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
//   - [DvtVMULeakDetector.Printout]
//   - [DvtVMULeakDetector.CheckTaskExistence]
//   - [DvtVMULeakDetector.ScannerOrGraph]
//   - [DvtVMULeakDetector.LabelForNodeDetailsShortLabel]
//   - [DvtVMULeakDetector.PrintContentsSize]
//   - [DvtVMULeakDetector.PrintLeakNodeDetailsRegionStop]
//   - [DvtVMULeakDetector.NodeTypeDescriptionDetailsMallocBySize]
//   - [DvtVMULeakDetector.NodeDescriptionUsingDetails]
//   - [DvtVMULeakDetector.NodeDescription]
//   - [DvtVMULeakDetector.BuildLeakTree]
//   - [DvtVMULeakDetector.PrintLeakTree]
//   - [DvtVMULeakDetector.DetectLeaksWithError]
//   - [DvtVMULeakDetector.DoNormalLeakDetectionWithError]
//   - [DvtVMULeakDetector.Dealloc]
//   - [DvtVMULeakDetector.InitWithTaskGraphScannerStackLogReader]
//   - [DvtVMULeakDetector.InitWithVMUTaskGraphScannerStackLogReader]
//   - [DvtVMULeakDetector.ShowLeakedVMregions]
//   - [DvtVMULeakDetector.SetShowLeakedVMregions]
//   - [DvtVMULeakDetector.ShowContext]
//   - [DvtVMULeakDetector.SetShowContext]
//   - [DvtVMULeakDetector.ShowOnlyVMregions]
//   - [DvtVMULeakDetector.SetShowOnlyVMregions]
//   - [DvtVMULeakDetector.FullStacks]
//   - [DvtVMULeakDetector.SetFullStacks]
//   - [DvtVMULeakDetector.ShowRawClassNames]
//   - [DvtVMULeakDetector.SetShowRawClassNames]
//   - [DvtVMULeakDetector.ShowBinaryContents]
//   - [DvtVMULeakDetector.SetShowBinaryContents]
//   - [DvtVMULeakDetector.CheckAbandoned]
//   - [DvtVMULeakDetector.SetCheckAbandoned]
//   - [DvtVMULeakDetector.SuppressOutput]
//   - [DvtVMULeakDetector.SetSuppressOutput]
//   - [DvtVMULeakDetector.ShowListOfLeaks]
//   - [DvtVMULeakDetector.SetShowListOfLeaks]
//   - [DvtVMULeakDetector.GroupByType]
//   - [DvtVMULeakDetector.SetGroupByType]
//   - [DvtVMULeakDetector.ReferenceTreeShowRegionVirtualSize]
//   - [DvtVMULeakDetector.SetReferenceTreeShowRegionVirtualSize]
//   - [DvtVMULeakDetector.DebugTimer]
//   - [DvtVMULeakDetector.SetDebugTimer]
//   - [DvtVMULeakDetector.OutputFile]
//   - [DvtVMULeakDetector.SetOutputFile]
//   - [DvtVMULeakDetector.OutputString]
//   - [DvtVMULeakDetector.SetOutputString]
//   - [DvtVMULeakDetector.FcloseOutput]
//   - [DvtVMULeakDetector.SetFcloseOutput]
//   - [DvtVMULeakDetector.ObjectContentLevel]
//   - [DvtVMULeakDetector.SetObjectContentLevel]
//   - [DvtVMULeakDetector.Task]
//   - [DvtVMULeakDetector.Graph]
//   - [DvtVMULeakDetector.Scanner]
//   - [DvtVMULeakDetector.StackLogReader]
//   - [DvtVMULeakDetector.Abandoned]
//   - [DvtVMULeakDetector.SetAbandoned]
//   - [DvtVMULeakDetector.LeakedNodes]
//   - [DvtVMULeakDetector.SetLeakedNodes]
//   - [DvtVMULeakDetector.LeakTreeRootsArray]
//   - [DvtVMULeakDetector.SetLeakTreeRootsArray]
//   - [DvtVMULeakDetector.LeakedGraph]
//   - [DvtVMULeakDetector.SetLeakedGraph]
//   - [DvtVMULeakDetector.AllocationsCount]
//   - [DvtVMULeakDetector.SetAllocationsCount]
//   - [DvtVMULeakDetector.AllocationsSize]
//   - [DvtVMULeakDetector.SetAllocationsSize]
//   - [DvtVMULeakDetector.LeakedAllocationsCount]
//   - [DvtVMULeakDetector.SetLeakedAllocationsCount]
//   - [DvtVMULeakDetector.LeakedAllocationsSize]
//   - [DvtVMULeakDetector.SetLeakedAllocationsSize]
//   - [DvtVMULeakDetector.AbandonedCount]
//   - [DvtVMULeakDetector.SetAbandonedCount]
//   - [DvtVMULeakDetector.AbandonedSize]
//   - [DvtVMULeakDetector.SetAbandonedSize]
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
//   - [IDvtVMULeakDetector.Printout]
//   - [IDvtVMULeakDetector.CheckTaskExistence]
//   - [IDvtVMULeakDetector.ScannerOrGraph]
//   - [IDvtVMULeakDetector.LabelForNodeDetailsShortLabel]
//   - [IDvtVMULeakDetector.PrintContentsSize]
//   - [IDvtVMULeakDetector.PrintLeakNodeDetailsRegionStop]
//   - [IDvtVMULeakDetector.NodeTypeDescriptionDetailsMallocBySize]
//   - [IDvtVMULeakDetector.NodeDescriptionUsingDetails]
//   - [IDvtVMULeakDetector.NodeDescription]
//   - [IDvtVMULeakDetector.BuildLeakTree]
//   - [IDvtVMULeakDetector.PrintLeakTree]
//   - [IDvtVMULeakDetector.DetectLeaksWithError]
//   - [IDvtVMULeakDetector.DoNormalLeakDetectionWithError]
//   - [IDvtVMULeakDetector.Dealloc]
//   - [IDvtVMULeakDetector.InitWithTaskGraphScannerStackLogReader]
//   - [IDvtVMULeakDetector.InitWithVMUTaskGraphScannerStackLogReader]
//   - [IDvtVMULeakDetector.ShowLeakedVMregions]
//   - [IDvtVMULeakDetector.SetShowLeakedVMregions]
//   - [IDvtVMULeakDetector.ShowContext]
//   - [IDvtVMULeakDetector.SetShowContext]
//   - [IDvtVMULeakDetector.ShowOnlyVMregions]
//   - [IDvtVMULeakDetector.SetShowOnlyVMregions]
//   - [IDvtVMULeakDetector.FullStacks]
//   - [IDvtVMULeakDetector.SetFullStacks]
//   - [IDvtVMULeakDetector.ShowRawClassNames]
//   - [IDvtVMULeakDetector.SetShowRawClassNames]
//   - [IDvtVMULeakDetector.ShowBinaryContents]
//   - [IDvtVMULeakDetector.SetShowBinaryContents]
//   - [IDvtVMULeakDetector.CheckAbandoned]
//   - [IDvtVMULeakDetector.SetCheckAbandoned]
//   - [IDvtVMULeakDetector.SuppressOutput]
//   - [IDvtVMULeakDetector.SetSuppressOutput]
//   - [IDvtVMULeakDetector.ShowListOfLeaks]
//   - [IDvtVMULeakDetector.SetShowListOfLeaks]
//   - [IDvtVMULeakDetector.GroupByType]
//   - [IDvtVMULeakDetector.SetGroupByType]
//   - [IDvtVMULeakDetector.ReferenceTreeShowRegionVirtualSize]
//   - [IDvtVMULeakDetector.SetReferenceTreeShowRegionVirtualSize]
//   - [IDvtVMULeakDetector.DebugTimer]
//   - [IDvtVMULeakDetector.SetDebugTimer]
//   - [IDvtVMULeakDetector.OutputFile]
//   - [IDvtVMULeakDetector.SetOutputFile]
//   - [IDvtVMULeakDetector.OutputString]
//   - [IDvtVMULeakDetector.SetOutputString]
//   - [IDvtVMULeakDetector.FcloseOutput]
//   - [IDvtVMULeakDetector.SetFcloseOutput]
//   - [IDvtVMULeakDetector.ObjectContentLevel]
//   - [IDvtVMULeakDetector.SetObjectContentLevel]
//   - [IDvtVMULeakDetector.Task]
//   - [IDvtVMULeakDetector.Graph]
//   - [IDvtVMULeakDetector.Scanner]
//   - [IDvtVMULeakDetector.StackLogReader]
//   - [IDvtVMULeakDetector.Abandoned]
//   - [IDvtVMULeakDetector.SetAbandoned]
//   - [IDvtVMULeakDetector.LeakedNodes]
//   - [IDvtVMULeakDetector.SetLeakedNodes]
//   - [IDvtVMULeakDetector.LeakTreeRootsArray]
//   - [IDvtVMULeakDetector.SetLeakTreeRootsArray]
//   - [IDvtVMULeakDetector.LeakedGraph]
//   - [IDvtVMULeakDetector.SetLeakedGraph]
//   - [IDvtVMULeakDetector.AllocationsCount]
//   - [IDvtVMULeakDetector.SetAllocationsCount]
//   - [IDvtVMULeakDetector.AllocationsSize]
//   - [IDvtVMULeakDetector.SetAllocationsSize]
//   - [IDvtVMULeakDetector.LeakedAllocationsCount]
//   - [IDvtVMULeakDetector.SetLeakedAllocationsCount]
//   - [IDvtVMULeakDetector.LeakedAllocationsSize]
//   - [IDvtVMULeakDetector.SetLeakedAllocationsSize]
//   - [IDvtVMULeakDetector.AbandonedCount]
//   - [IDvtVMULeakDetector.SetAbandonedCount]
//   - [IDvtVMULeakDetector.AbandonedSize]
//   - [IDvtVMULeakDetector.SetAbandonedSize]
type IDvtVMULeakDetector interface {
	objectivec.IObject

	// Topic: Methods

	Printout(printout string)
	CheckTaskExistence() bool
	ScannerOrGraph() objectivec.IObject
	LabelForNodeDetailsShortLabel(node uint32, details unsafe.Pointer, label bool) objectivec.IObject
	PrintContentsSize(contents unsafe.Pointer, size uint64)
	PrintLeakNodeDetailsRegionStop(leak string, node uint32, details unsafe.Pointer, region objectivec.IObject, stop *bool)
	NodeTypeDescriptionDetailsMallocBySize(description uint32, details unsafe.Pointer, size bool) objectivec.IObject
	NodeDescriptionUsingDetails(description uint32, details unsafe.Pointer) objectivec.IObject
	NodeDescription(description uint32) objectivec.IObject
	BuildLeakTree()
	PrintLeakTree()
	DetectLeaksWithError(error_ []objectivec.IObject) uint32
	DoNormalLeakDetectionWithError(error_ []objectivec.IObject) uint32
	Dealloc()
	InitWithTaskGraphScannerStackLogReader(task uint32, graph objectivec.IObject, scanner objectivec.IObject, reader objectivec.IObject) DvtVMULeakDetector
	InitWithVMUTaskGraphScannerStackLogReader(vmutask objectivec.IObject, graph objectivec.IObject, scanner objectivec.IObject, reader objectivec.IObject) DvtVMULeakDetector
	ShowLeakedVMregions() bool
	SetShowLeakedVMregions(value bool)
	ShowContext() bool
	SetShowContext(value bool)
	ShowOnlyVMregions() bool
	SetShowOnlyVMregions(value bool)
	FullStacks() bool
	SetFullStacks(value bool)
	ShowRawClassNames() bool
	SetShowRawClassNames(value bool)
	ShowBinaryContents() bool
	SetShowBinaryContents(value bool)
	CheckAbandoned() bool
	SetCheckAbandoned(value bool)
	SuppressOutput() bool
	SetSuppressOutput(value bool)
	ShowListOfLeaks() bool
	SetShowListOfLeaks(value bool)
	GroupByType() bool
	SetGroupByType(value bool)
	ReferenceTreeShowRegionVirtualSize() bool
	SetReferenceTreeShowRegionVirtualSize(value bool)
	DebugTimer() IDvtVMUDebugTimer
	SetDebugTimer(value IDvtVMUDebugTimer)
	OutputFile() string
	SetOutputFile(value string)
	OutputString() foundation.NSMutableString
	SetOutputString(value foundation.NSMutableString)
	FcloseOutput() bool
	SetFcloseOutput(value bool)
	ObjectContentLevel() uint32
	SetObjectContentLevel(value uint32)
	Task() IDvtVMUTask
	Graph() IDvtVMUProcessObjectGraph
	Scanner() IDvtVMUTaskMemoryScanner
	StackLogReader() unsafe.Pointer
	Abandoned() unsafe.Pointer
	SetAbandoned(value unsafe.Pointer)
	LeakedNodes() unsafe.Pointer
	SetLeakedNodes(value unsafe.Pointer)
	LeakTreeRootsArray() foundation.INSArray
	SetLeakTreeRootsArray(value foundation.INSArray)
	LeakedGraph() IDvtVMUProcessObjectGraph
	SetLeakedGraph(value IDvtVMUProcessObjectGraph)
	AllocationsCount() uint32
	SetAllocationsCount(value uint32)
	AllocationsSize() uint64
	SetAllocationsSize(value uint64)
	LeakedAllocationsCount() uint32
	SetLeakedAllocationsCount(value uint32)
	LeakedAllocationsSize() uint64
	SetLeakedAllocationsSize(value uint64)
	AbandonedCount() uint32
	SetAbandonedCount(value uint32)
	AbandonedSize() uint64
	SetAbandonedSize(value uint64)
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

func NewDVT_VMULeakDetectorWithTaskGraphScannerStackLogReader(task uint32, graph objectivec.IObject, scanner objectivec.IObject, reader objectivec.IObject) DvtVMULeakDetector {
	instance := getDvtVMULeakDetectorClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithTask:graph:scanner:stackLogReader:"), task, graph, scanner, reader)
	return DvtVMULeakDetectorFromID(rv)
}

func NewDVT_VMULeakDetectorWithVMUTaskGraphScannerStackLogReader(vmutask objectivec.IObject, graph objectivec.IObject, scanner objectivec.IObject, reader objectivec.IObject) DvtVMULeakDetector {
	instance := getDvtVMULeakDetectorClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithVMUTask:graph:scanner:stackLogReader:"), vmutask, graph, scanner, reader)
	return DvtVMULeakDetectorFromID(rv)
}

func (d DvtVMULeakDetector) Printout(printout string) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("printout:"), unsafe.Pointer(unsafe.StringData(printout+"\x00")))
}
func (d DvtVMULeakDetector) CheckTaskExistence() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("checkTaskExistence"))
	return rv
}
func (d DvtVMULeakDetector) ScannerOrGraph() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("scannerOrGraph"))
	return objectivec.Object{ID: rv}
}
func (d DvtVMULeakDetector) LabelForNodeDetailsShortLabel(node uint32, details unsafe.Pointer, label bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("labelForNode:details:shortLabel:"), node, details, label)
	return objectivec.Object{ID: rv}
}
func (d DvtVMULeakDetector) PrintContentsSize(contents unsafe.Pointer, size uint64) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("printContents:size:"), contents, size)
}
func (d DvtVMULeakDetector) PrintLeakNodeDetailsRegionStop(leak string, node uint32, details unsafe.Pointer, region objectivec.IObject, stop *bool) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("printLeak:node:details:region:stop:"), unsafe.Pointer(unsafe.StringData(leak+"\x00")), node, details, region, stop)
}
func (d DvtVMULeakDetector) NodeTypeDescriptionDetailsMallocBySize(description uint32, details unsafe.Pointer, size bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("nodeTypeDescription:details:mallocBySize:"), description, details, size)
	return objectivec.Object{ID: rv}
}
func (d DvtVMULeakDetector) NodeDescriptionUsingDetails(description uint32, details unsafe.Pointer) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("nodeDescription:usingDetails:"), description, details)
	return objectivec.Object{ID: rv}
}
func (d DvtVMULeakDetector) NodeDescription(description uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("nodeDescription:"), description)
	return objectivec.Object{ID: rv}
}
func (d DvtVMULeakDetector) BuildLeakTree() {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("buildLeakTree"))
}
func (d DvtVMULeakDetector) PrintLeakTree() {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("printLeakTree"))
}
func (d DvtVMULeakDetector) DetectLeaksWithError(error_ []objectivec.IObject) uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("detectLeaksWithError:"), objectivec.IObjectSliceToNSArray(error_))
	return rv
}
func (d DvtVMULeakDetector) DoNormalLeakDetectionWithError(error_ []objectivec.IObject) uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("doNormalLeakDetectionWithError:"), objectivec.IObjectSliceToNSArray(error_))
	return rv
}
func (d DvtVMULeakDetector) Dealloc() {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("dealloc"))
}
func (d DvtVMULeakDetector) InitWithTaskGraphScannerStackLogReader(task uint32, graph objectivec.IObject, scanner objectivec.IObject, reader objectivec.IObject) DvtVMULeakDetector {
	rv := objc.SendIfResponds[DvtVMULeakDetector](d.ID, objc.Sel("initWithTask:graph:scanner:stackLogReader:"), task, graph, scanner, reader)
	return rv
}
func (d DvtVMULeakDetector) InitWithVMUTaskGraphScannerStackLogReader(vmutask objectivec.IObject, graph objectivec.IObject, scanner objectivec.IObject, reader objectivec.IObject) DvtVMULeakDetector {
	rv := objc.SendIfResponds[DvtVMULeakDetector](d.ID, objc.Sel("initWithVMUTask:graph:scanner:stackLogReader:"), vmutask, graph, scanner, reader)
	return rv
}

func (_DvtVMULeakDetectorClass DvtVMULeakDetectorClass) ReferenceDescriptionDstDescriptionIs64bit(description unsafe.Pointer, description2 objectivec.IObject, is64bit bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_DvtVMULeakDetectorClass.class), objc.Sel("referenceDescription:dstDescription:is64bit:"), description, description2, is64bit)
	return objectivec.Object{ID: rv}
}
func (_DvtVMULeakDetectorClass DvtVMULeakDetectorClass) ConsolidatedRootLeakDescriptionsForTree(tree objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_DvtVMULeakDetectorClass.class), objc.Sel("consolidatedRootLeakDescriptionsForTree:"), tree)
	return objectivec.Object{ID: rv}
}
func (_DvtVMULeakDetectorClass DvtVMULeakDetectorClass) _consolidatedRootLeakDescriptionsForTree(tree objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_DvtVMULeakDetectorClass.class), objc.Sel("_consolidatedRootLeakDescriptionsForTree:"), tree)
	return objectivec.Object{ID: rv}
}

func (d DvtVMULeakDetector) ShowLeakedVMregions() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("showLeakedVMregions"))
	return rv
}
func (d DvtVMULeakDetector) SetShowLeakedVMregions(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setShowLeakedVMregions:"), value)
}
func (d DvtVMULeakDetector) ShowContext() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("showContext"))
	return rv
}
func (d DvtVMULeakDetector) SetShowContext(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setShowContext:"), value)
}
func (d DvtVMULeakDetector) ShowOnlyVMregions() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("showOnlyVMregions"))
	return rv
}
func (d DvtVMULeakDetector) SetShowOnlyVMregions(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setShowOnlyVMregions:"), value)
}
func (d DvtVMULeakDetector) FullStacks() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("fullStacks"))
	return rv
}
func (d DvtVMULeakDetector) SetFullStacks(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setFullStacks:"), value)
}
func (d DvtVMULeakDetector) ShowRawClassNames() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("showRawClassNames"))
	return rv
}
func (d DvtVMULeakDetector) SetShowRawClassNames(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setShowRawClassNames:"), value)
}
func (d DvtVMULeakDetector) ShowBinaryContents() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("showBinaryContents"))
	return rv
}
func (d DvtVMULeakDetector) SetShowBinaryContents(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setShowBinaryContents:"), value)
}
func (d DvtVMULeakDetector) CheckAbandoned() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("checkAbandoned"))
	return rv
}
func (d DvtVMULeakDetector) SetCheckAbandoned(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setCheckAbandoned:"), value)
}
func (d DvtVMULeakDetector) SuppressOutput() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("suppressOutput"))
	return rv
}
func (d DvtVMULeakDetector) SetSuppressOutput(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setSuppressOutput:"), value)
}
func (d DvtVMULeakDetector) ShowListOfLeaks() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("showListOfLeaks"))
	return rv
}
func (d DvtVMULeakDetector) SetShowListOfLeaks(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setShowListOfLeaks:"), value)
}
func (d DvtVMULeakDetector) GroupByType() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("groupByType"))
	return rv
}
func (d DvtVMULeakDetector) SetGroupByType(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setGroupByType:"), value)
}
func (d DvtVMULeakDetector) ReferenceTreeShowRegionVirtualSize() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("referenceTreeShowRegionVirtualSize"))
	return rv
}
func (d DvtVMULeakDetector) SetReferenceTreeShowRegionVirtualSize(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setReferenceTreeShowRegionVirtualSize:"), value)
}
func (d DvtVMULeakDetector) DebugTimer() IDvtVMUDebugTimer {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("debugTimer"))
	return DvtVMUDebugTimerFromID(objc.ID(rv))
}
func (d DvtVMULeakDetector) SetDebugTimer(value IDvtVMUDebugTimer) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setDebugTimer:"), value)
}
func (d DvtVMULeakDetector) OutputFile() string {
	rv := objc.SendIfResponds[*byte](d.ID, objc.Sel("outputFile"))
	return objc.GoString(rv)
}
func (d DvtVMULeakDetector) SetOutputFile(value string) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setOutputFile:"), objc.String(value))
}
func (d DvtVMULeakDetector) OutputString() foundation.NSMutableString {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("outputString"))
	return foundation.NSMutableStringFromID(objc.ID(rv))
}
func (d DvtVMULeakDetector) SetOutputString(value foundation.NSMutableString) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setOutputString:"), value)
}
func (d DvtVMULeakDetector) FcloseOutput() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("fcloseOutput"))
	return rv
}
func (d DvtVMULeakDetector) SetFcloseOutput(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setFcloseOutput:"), value)
}
func (d DvtVMULeakDetector) ObjectContentLevel() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("objectContentLevel"))
	return rv
}
func (d DvtVMULeakDetector) SetObjectContentLevel(value uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setObjectContentLevel:"), value)
}
func (d DvtVMULeakDetector) Task() IDvtVMUTask {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("task"))
	return DvtVMUTaskFromID(objc.ID(rv))
}
func (d DvtVMULeakDetector) Graph() IDvtVMUProcessObjectGraph {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("graph"))
	return DvtVMUProcessObjectGraphFromID(objc.ID(rv))
}
func (d DvtVMULeakDetector) Scanner() IDvtVMUTaskMemoryScanner {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("scanner"))
	return DvtVMUTaskMemoryScannerFromID(objc.ID(rv))
}
func (d DvtVMULeakDetector) StackLogReader() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("stackLogReader"))
	return rv
}
func (d DvtVMULeakDetector) Abandoned() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("abandoned"))
	return rv
}
func (d DvtVMULeakDetector) SetAbandoned(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setAbandoned:"), value)
}
func (d DvtVMULeakDetector) LeakedNodes() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("leakedNodes"))
	return rv
}
func (d DvtVMULeakDetector) SetLeakedNodes(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setLeakedNodes:"), value)
}
func (d DvtVMULeakDetector) LeakTreeRootsArray() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("leakTreeRootsArray"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (d DvtVMULeakDetector) SetLeakTreeRootsArray(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setLeakTreeRootsArray:"), value)
}
func (d DvtVMULeakDetector) LeakedGraph() IDvtVMUProcessObjectGraph {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("leakedGraph"))
	return DvtVMUProcessObjectGraphFromID(objc.ID(rv))
}
func (d DvtVMULeakDetector) SetLeakedGraph(value IDvtVMUProcessObjectGraph) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setLeakedGraph:"), value)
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
