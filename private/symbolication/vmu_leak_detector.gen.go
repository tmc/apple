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
//   - [VMULeakDetector.NodeDescription]
//   - [VMULeakDetector.Dealloc]
//   - [VMULeakDetector.DoNormalLeakDetectionWithError]
//   - [VMULeakDetector.BuildLeakTree]
//   - [VMULeakDetector.CheckTaskExistence]
//   - [VMULeakDetector.DetectLeaksWithError]
//   - [VMULeakDetector.LabelForNodeDetailsShortLabel]
//   - [VMULeakDetector.NodeDescriptionUsingDetails]
//   - [VMULeakDetector.NodeTypeDescriptionDetailsMallocBySize]
//   - [VMULeakDetector.PrintContentsSize]
//   - [VMULeakDetector.PrintLeakNodeDetailsRegionStop]
//   - [VMULeakDetector.PrintLeakTree]
//   - [VMULeakDetector.Printout]
//   - [VMULeakDetector.ScannerOrGraph]
//   - [VMULeakDetector.InitWithTaskGraphScannerStackLogReader]
//   - [VMULeakDetector.InitWithVMUTaskGraphScannerStackLogReader]
//   - [VMULeakDetector.ShowLeakedVMregions]
//   - [VMULeakDetector.SetShowLeakedVMregions]
//   - [VMULeakDetector.ShowContext]
//   - [VMULeakDetector.SetShowContext]
//   - [VMULeakDetector.ShowOnlyVMregions]
//   - [VMULeakDetector.SetShowOnlyVMregions]
//   - [VMULeakDetector.FullStacks]
//   - [VMULeakDetector.SetFullStacks]
//   - [VMULeakDetector.ShowRawClassNames]
//   - [VMULeakDetector.SetShowRawClassNames]
//   - [VMULeakDetector.ShowBinaryContents]
//   - [VMULeakDetector.SetShowBinaryContents]
//   - [VMULeakDetector.CheckAbandoned]
//   - [VMULeakDetector.SetCheckAbandoned]
//   - [VMULeakDetector.SuppressOutput]
//   - [VMULeakDetector.SetSuppressOutput]
//   - [VMULeakDetector.ShowListOfLeaks]
//   - [VMULeakDetector.SetShowListOfLeaks]
//   - [VMULeakDetector.GroupByType]
//   - [VMULeakDetector.SetGroupByType]
//   - [VMULeakDetector.ReferenceTreeShowRegionVirtualSize]
//   - [VMULeakDetector.SetReferenceTreeShowRegionVirtualSize]
//   - [VMULeakDetector.DebugTimer]
//   - [VMULeakDetector.SetDebugTimer]
//   - [VMULeakDetector.OutputFile]
//   - [VMULeakDetector.SetOutputFile]
//   - [VMULeakDetector.OutputString]
//   - [VMULeakDetector.SetOutputString]
//   - [VMULeakDetector.FcloseOutput]
//   - [VMULeakDetector.SetFcloseOutput]
//   - [VMULeakDetector.ObjectContentLevel]
//   - [VMULeakDetector.SetObjectContentLevel]
//   - [VMULeakDetector.Task]
//   - [VMULeakDetector.Graph]
//   - [VMULeakDetector.Scanner]
//   - [VMULeakDetector.StackLogReader]
//   - [VMULeakDetector.Abandoned]
//   - [VMULeakDetector.SetAbandoned]
//   - [VMULeakDetector.LeakedNodes]
//   - [VMULeakDetector.SetLeakedNodes]
//   - [VMULeakDetector.LeakTreeRootsArray]
//   - [VMULeakDetector.SetLeakTreeRootsArray]
//   - [VMULeakDetector.LeakedGraph]
//   - [VMULeakDetector.SetLeakedGraph]
//   - [VMULeakDetector.AllocationsCount]
//   - [VMULeakDetector.SetAllocationsCount]
//   - [VMULeakDetector.AllocationsSize]
//   - [VMULeakDetector.SetAllocationsSize]
//   - [VMULeakDetector.LeakedAllocationsCount]
//   - [VMULeakDetector.SetLeakedAllocationsCount]
//   - [VMULeakDetector.LeakedAllocationsSize]
//   - [VMULeakDetector.SetLeakedAllocationsSize]
//   - [VMULeakDetector.AbandonedCount]
//   - [VMULeakDetector.SetAbandonedCount]
//   - [VMULeakDetector.AbandonedSize]
//   - [VMULeakDetector.SetAbandonedSize]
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
//   - [IVMULeakDetector.NodeDescription]
//   - [IVMULeakDetector.Dealloc]
//   - [IVMULeakDetector.DoNormalLeakDetectionWithError]
//   - [IVMULeakDetector.BuildLeakTree]
//   - [IVMULeakDetector.CheckTaskExistence]
//   - [IVMULeakDetector.DetectLeaksWithError]
//   - [IVMULeakDetector.LabelForNodeDetailsShortLabel]
//   - [IVMULeakDetector.NodeDescriptionUsingDetails]
//   - [IVMULeakDetector.NodeTypeDescriptionDetailsMallocBySize]
//   - [IVMULeakDetector.PrintContentsSize]
//   - [IVMULeakDetector.PrintLeakNodeDetailsRegionStop]
//   - [IVMULeakDetector.PrintLeakTree]
//   - [IVMULeakDetector.Printout]
//   - [IVMULeakDetector.ScannerOrGraph]
//   - [IVMULeakDetector.InitWithTaskGraphScannerStackLogReader]
//   - [IVMULeakDetector.InitWithVMUTaskGraphScannerStackLogReader]
//   - [IVMULeakDetector.ShowLeakedVMregions]
//   - [IVMULeakDetector.SetShowLeakedVMregions]
//   - [IVMULeakDetector.ShowContext]
//   - [IVMULeakDetector.SetShowContext]
//   - [IVMULeakDetector.ShowOnlyVMregions]
//   - [IVMULeakDetector.SetShowOnlyVMregions]
//   - [IVMULeakDetector.FullStacks]
//   - [IVMULeakDetector.SetFullStacks]
//   - [IVMULeakDetector.ShowRawClassNames]
//   - [IVMULeakDetector.SetShowRawClassNames]
//   - [IVMULeakDetector.ShowBinaryContents]
//   - [IVMULeakDetector.SetShowBinaryContents]
//   - [IVMULeakDetector.CheckAbandoned]
//   - [IVMULeakDetector.SetCheckAbandoned]
//   - [IVMULeakDetector.SuppressOutput]
//   - [IVMULeakDetector.SetSuppressOutput]
//   - [IVMULeakDetector.ShowListOfLeaks]
//   - [IVMULeakDetector.SetShowListOfLeaks]
//   - [IVMULeakDetector.GroupByType]
//   - [IVMULeakDetector.SetGroupByType]
//   - [IVMULeakDetector.ReferenceTreeShowRegionVirtualSize]
//   - [IVMULeakDetector.SetReferenceTreeShowRegionVirtualSize]
//   - [IVMULeakDetector.DebugTimer]
//   - [IVMULeakDetector.SetDebugTimer]
//   - [IVMULeakDetector.OutputFile]
//   - [IVMULeakDetector.SetOutputFile]
//   - [IVMULeakDetector.OutputString]
//   - [IVMULeakDetector.SetOutputString]
//   - [IVMULeakDetector.FcloseOutput]
//   - [IVMULeakDetector.SetFcloseOutput]
//   - [IVMULeakDetector.ObjectContentLevel]
//   - [IVMULeakDetector.SetObjectContentLevel]
//   - [IVMULeakDetector.Task]
//   - [IVMULeakDetector.Graph]
//   - [IVMULeakDetector.Scanner]
//   - [IVMULeakDetector.StackLogReader]
//   - [IVMULeakDetector.Abandoned]
//   - [IVMULeakDetector.SetAbandoned]
//   - [IVMULeakDetector.LeakedNodes]
//   - [IVMULeakDetector.SetLeakedNodes]
//   - [IVMULeakDetector.LeakTreeRootsArray]
//   - [IVMULeakDetector.SetLeakTreeRootsArray]
//   - [IVMULeakDetector.LeakedGraph]
//   - [IVMULeakDetector.SetLeakedGraph]
//   - [IVMULeakDetector.AllocationsCount]
//   - [IVMULeakDetector.SetAllocationsCount]
//   - [IVMULeakDetector.AllocationsSize]
//   - [IVMULeakDetector.SetAllocationsSize]
//   - [IVMULeakDetector.LeakedAllocationsCount]
//   - [IVMULeakDetector.SetLeakedAllocationsCount]
//   - [IVMULeakDetector.LeakedAllocationsSize]
//   - [IVMULeakDetector.SetLeakedAllocationsSize]
//   - [IVMULeakDetector.AbandonedCount]
//   - [IVMULeakDetector.SetAbandonedCount]
//   - [IVMULeakDetector.AbandonedSize]
//   - [IVMULeakDetector.SetAbandonedSize]
type IVMULeakDetector interface {
	objectivec.IObject

	// Topic: Methods

	NodeDescription(description uint32) objectivec.IObject
	Dealloc()
	DoNormalLeakDetectionWithError(error_ []objectivec.IObject) uint32
	BuildLeakTree()
	CheckTaskExistence() bool
	DetectLeaksWithError(error_ []objectivec.IObject) uint32
	LabelForNodeDetailsShortLabel(node uint32, details unsafe.Pointer, label bool) objectivec.IObject
	NodeDescriptionUsingDetails(description uint32, details unsafe.Pointer) objectivec.IObject
	NodeTypeDescriptionDetailsMallocBySize(description uint32, details unsafe.Pointer, size bool) objectivec.IObject
	PrintContentsSize(contents unsafe.Pointer, size uint64)
	PrintLeakNodeDetailsRegionStop(leak string, node uint32, details unsafe.Pointer, region objectivec.IObject, stop *bool)
	PrintLeakTree()
	Printout(printout string)
	ScannerOrGraph() objectivec.IObject
	InitWithTaskGraphScannerStackLogReader(task uint32, graph objectivec.IObject, scanner objectivec.IObject, reader objectivec.IObject) VMULeakDetector
	InitWithVMUTaskGraphScannerStackLogReader(vmutask objectivec.IObject, graph objectivec.IObject, scanner objectivec.IObject, reader objectivec.IObject) VMULeakDetector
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
	DebugTimer() IVMUDebugTimer
	SetDebugTimer(value IVMUDebugTimer)
	OutputFile() string
	SetOutputFile(value string)
	OutputString() foundation.NSMutableString
	SetOutputString(value foundation.NSMutableString)
	FcloseOutput() bool
	SetFcloseOutput(value bool)
	ObjectContentLevel() uint32
	SetObjectContentLevel(value uint32)
	Task() IVMUTask
	Graph() IVMUProcessObjectGraph
	Scanner() IVMUTaskMemoryScanner
	StackLogReader() unsafe.Pointer
	Abandoned() unsafe.Pointer
	SetAbandoned(value unsafe.Pointer)
	LeakedNodes() unsafe.Pointer
	SetLeakedNodes(value unsafe.Pointer)
	LeakTreeRootsArray() foundation.INSArray
	SetLeakTreeRootsArray(value foundation.INSArray)
	LeakedGraph() IVMUProcessObjectGraph
	SetLeakedGraph(value IVMUProcessObjectGraph)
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
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithTask:graph:scanner:stackLogReader:"), task, graph, scanner, reader)
	return VMULeakDetectorFromID(rv)
}

func NewVMULeakDetectorWithVMUTaskGraphScannerStackLogReader(vmutask objectivec.IObject, graph objectivec.IObject, scanner objectivec.IObject, reader objectivec.IObject) VMULeakDetector {
	instance := getVMULeakDetectorClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithVMUTask:graph:scanner:stackLogReader:"), vmutask, graph, scanner, reader)
	return VMULeakDetectorFromID(rv)
}

func (v VMULeakDetector) NodeDescription(description uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("nodeDescription:"), description)
	return objectivec.Object{ID: rv}
}
func (v VMULeakDetector) Dealloc() {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("dealloc"))
}
func (v VMULeakDetector) DoNormalLeakDetectionWithError(error_ []objectivec.IObject) uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("doNormalLeakDetectionWithError:"), objectivec.IObjectSliceToNSArray(error_))
	return rv
}
func (v VMULeakDetector) BuildLeakTree() {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("buildLeakTree"))
}
func (v VMULeakDetector) CheckTaskExistence() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("checkTaskExistence"))
	return rv
}
func (v VMULeakDetector) DetectLeaksWithError(error_ []objectivec.IObject) uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("detectLeaksWithError:"), objectivec.IObjectSliceToNSArray(error_))
	return rv
}
func (v VMULeakDetector) LabelForNodeDetailsShortLabel(node uint32, details unsafe.Pointer, label bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("labelForNode:details:shortLabel:"), node, details, label)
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
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("printContents:size:"), contents, size)
}
func (v VMULeakDetector) PrintLeakNodeDetailsRegionStop(leak string, node uint32, details unsafe.Pointer, region objectivec.IObject, stop *bool) {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("printLeak:node:details:region:stop:"), unsafe.Pointer(unsafe.StringData(leak+"\x00")), node, details, region, stop)
}
func (v VMULeakDetector) PrintLeakTree() {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("printLeakTree"))
}
func (v VMULeakDetector) Printout(printout string) {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("printout:"), unsafe.Pointer(unsafe.StringData(printout+"\x00")))
}
func (v VMULeakDetector) ScannerOrGraph() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("scannerOrGraph"))
	return objectivec.Object{ID: rv}
}
func (v VMULeakDetector) InitWithTaskGraphScannerStackLogReader(task uint32, graph objectivec.IObject, scanner objectivec.IObject, reader objectivec.IObject) VMULeakDetector {
	rv := objc.SendIfResponds[VMULeakDetector](v.ID, objc.Sel("initWithTask:graph:scanner:stackLogReader:"), task, graph, scanner, reader)
	return rv
}
func (v VMULeakDetector) InitWithVMUTaskGraphScannerStackLogReader(vmutask objectivec.IObject, graph objectivec.IObject, scanner objectivec.IObject, reader objectivec.IObject) VMULeakDetector {
	rv := objc.SendIfResponds[VMULeakDetector](v.ID, objc.Sel("initWithVMUTask:graph:scanner:stackLogReader:"), vmutask, graph, scanner, reader)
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
func (_VMULeakDetectorClass VMULeakDetectorClass) ReferenceDescriptionDstDescriptionIs64bit(description unsafe.Pointer, description2 objectivec.IObject, is64bit bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_VMULeakDetectorClass.class), objc.Sel("referenceDescription:dstDescription:is64bit:"), description, description2, is64bit)
	return objectivec.Object{ID: rv}
}

func (v VMULeakDetector) ShowLeakedVMregions() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("showLeakedVMregions"))
	return rv
}
func (v VMULeakDetector) SetShowLeakedVMregions(value bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setShowLeakedVMregions:"), value)
}
func (v VMULeakDetector) ShowContext() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("showContext"))
	return rv
}
func (v VMULeakDetector) SetShowContext(value bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setShowContext:"), value)
}
func (v VMULeakDetector) ShowOnlyVMregions() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("showOnlyVMregions"))
	return rv
}
func (v VMULeakDetector) SetShowOnlyVMregions(value bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setShowOnlyVMregions:"), value)
}
func (v VMULeakDetector) FullStacks() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("fullStacks"))
	return rv
}
func (v VMULeakDetector) SetFullStacks(value bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setFullStacks:"), value)
}
func (v VMULeakDetector) ShowRawClassNames() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("showRawClassNames"))
	return rv
}
func (v VMULeakDetector) SetShowRawClassNames(value bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setShowRawClassNames:"), value)
}
func (v VMULeakDetector) ShowBinaryContents() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("showBinaryContents"))
	return rv
}
func (v VMULeakDetector) SetShowBinaryContents(value bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setShowBinaryContents:"), value)
}
func (v VMULeakDetector) CheckAbandoned() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("checkAbandoned"))
	return rv
}
func (v VMULeakDetector) SetCheckAbandoned(value bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setCheckAbandoned:"), value)
}
func (v VMULeakDetector) SuppressOutput() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("suppressOutput"))
	return rv
}
func (v VMULeakDetector) SetSuppressOutput(value bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setSuppressOutput:"), value)
}
func (v VMULeakDetector) ShowListOfLeaks() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("showListOfLeaks"))
	return rv
}
func (v VMULeakDetector) SetShowListOfLeaks(value bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setShowListOfLeaks:"), value)
}
func (v VMULeakDetector) GroupByType() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("groupByType"))
	return rv
}
func (v VMULeakDetector) SetGroupByType(value bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setGroupByType:"), value)
}
func (v VMULeakDetector) ReferenceTreeShowRegionVirtualSize() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("referenceTreeShowRegionVirtualSize"))
	return rv
}
func (v VMULeakDetector) SetReferenceTreeShowRegionVirtualSize(value bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setReferenceTreeShowRegionVirtualSize:"), value)
}
func (v VMULeakDetector) DebugTimer() IVMUDebugTimer {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("debugTimer"))
	return VMUDebugTimerFromID(objc.ID(rv))
}
func (v VMULeakDetector) SetDebugTimer(value IVMUDebugTimer) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setDebugTimer:"), value)
}
func (v VMULeakDetector) OutputFile() string {
	rv := objc.SendIfResponds[*byte](v.ID, objc.Sel("outputFile"))
	return objc.GoString(rv)
}
func (v VMULeakDetector) SetOutputFile(value string) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setOutputFile:"), objc.String(value))
}
func (v VMULeakDetector) OutputString() foundation.NSMutableString {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("outputString"))
	return foundation.NSMutableStringFromID(objc.ID(rv))
}
func (v VMULeakDetector) SetOutputString(value foundation.NSMutableString) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setOutputString:"), value)
}
func (v VMULeakDetector) FcloseOutput() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("fcloseOutput"))
	return rv
}
func (v VMULeakDetector) SetFcloseOutput(value bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setFcloseOutput:"), value)
}
func (v VMULeakDetector) ObjectContentLevel() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("objectContentLevel"))
	return rv
}
func (v VMULeakDetector) SetObjectContentLevel(value uint32) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setObjectContentLevel:"), value)
}
func (v VMULeakDetector) Task() IVMUTask {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("task"))
	return VMUTaskFromID(objc.ID(rv))
}
func (v VMULeakDetector) Graph() IVMUProcessObjectGraph {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("graph"))
	return VMUProcessObjectGraphFromID(objc.ID(rv))
}
func (v VMULeakDetector) Scanner() IVMUTaskMemoryScanner {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("scanner"))
	return VMUTaskMemoryScannerFromID(objc.ID(rv))
}
func (v VMULeakDetector) StackLogReader() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](v.ID, objc.Sel("stackLogReader"))
	return rv
}
func (v VMULeakDetector) Abandoned() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](v.ID, objc.Sel("abandoned"))
	return rv
}
func (v VMULeakDetector) SetAbandoned(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setAbandoned:"), value)
}
func (v VMULeakDetector) LeakedNodes() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](v.ID, objc.Sel("leakedNodes"))
	return rv
}
func (v VMULeakDetector) SetLeakedNodes(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setLeakedNodes:"), value)
}
func (v VMULeakDetector) LeakTreeRootsArray() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("leakTreeRootsArray"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (v VMULeakDetector) SetLeakTreeRootsArray(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setLeakTreeRootsArray:"), value)
}
func (v VMULeakDetector) LeakedGraph() IVMUProcessObjectGraph {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("leakedGraph"))
	return VMUProcessObjectGraphFromID(objc.ID(rv))
}
func (v VMULeakDetector) SetLeakedGraph(value IVMUProcessObjectGraph) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setLeakedGraph:"), value)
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
