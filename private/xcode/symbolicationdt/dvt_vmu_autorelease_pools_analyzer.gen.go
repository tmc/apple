// Code generated from Apple documentation for symbolicationdt. DO NOT EDIT.

package symbolicationdt

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DvtVMUAutoreleasePoolsAnalyzer] class.
var (
	_DvtVMUAutoreleasePoolsAnalyzerClass     DvtVMUAutoreleasePoolsAnalyzerClass
	_DvtVMUAutoreleasePoolsAnalyzerClassOnce sync.Once
)

func getDvtVMUAutoreleasePoolsAnalyzerClass() DvtVMUAutoreleasePoolsAnalyzerClass {
	_DvtVMUAutoreleasePoolsAnalyzerClassOnce.Do(func() {
		_DvtVMUAutoreleasePoolsAnalyzerClass = DvtVMUAutoreleasePoolsAnalyzerClass{class: objc.GetClass("DVT_VMUAutoreleasePoolsAnalyzer")}
	})
	return _DvtVMUAutoreleasePoolsAnalyzerClass
}

// GetDvtVMUAutoreleasePoolsAnalyzerClass returns the class object for DVT_VMUAutoreleasePoolsAnalyzer.
func GetDvtVMUAutoreleasePoolsAnalyzerClass() DvtVMUAutoreleasePoolsAnalyzerClass {
	return getDvtVMUAutoreleasePoolsAnalyzerClass()
}

type DvtVMUAutoreleasePoolsAnalyzerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DvtVMUAutoreleasePoolsAnalyzerClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DvtVMUAutoreleasePoolsAnalyzerClass) Alloc() DvtVMUAutoreleasePoolsAnalyzer {
	rv := objc.SendIfResponds[DvtVMUAutoreleasePoolsAnalyzer](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DvtVMUAutoreleasePoolsAnalyzer.FindHottestEmptyAutoreleasePoolPage]
//   - [DvtVMUAutoreleasePoolsAnalyzer.MemoryTreeHeldByAutoreleasedNodeNode]
//   - [DvtVMUAutoreleasePoolsAnalyzer.ReattachAutoreleasePoolsChainFromHottestToColdest]
//   - [DvtVMUAutoreleasePoolsAnalyzer.IterateThroughPoolsPerThreadWithBlock]
//   - [DvtVMUAutoreleasePoolsAnalyzer.Dealloc]
//   - [DvtVMUAutoreleasePoolsAnalyzer.IterateAutoreleasePoolsInThreadsGroupingByTypeShowVirtualSizeExtraReleasesCountWithBlock]
//   - [DvtVMUAutoreleasePoolsAnalyzer.PopulateAutoreleasePoolsDetails]
//   - [DvtVMUAutoreleasePoolsAnalyzer.UnreferencedAutoreleasePoolNodes]
//   - [DvtVMUAutoreleasePoolsAnalyzer.SetUnreferencedAutoreleasePoolNodes]
//   - [DvtVMUAutoreleasePoolsAnalyzer.Detector]
//   - [DvtVMUAutoreleasePoolsAnalyzer.AutoreleasePoolNodesByThreadIndex]
//   - [DvtVMUAutoreleasePoolsAnalyzer.SetAutoreleasePoolNodesByThreadIndex]
//   - [DvtVMUAutoreleasePoolsAnalyzer.AutoreleasePoolChain]
//   - [DvtVMUAutoreleasePoolsAnalyzer.SetAutoreleasePoolChain]
//   - [DvtVMUAutoreleasePoolsAnalyzer.Offsets]
//   - [DvtVMUAutoreleasePoolsAnalyzer.ReachableOutsideOfAutoreleasePoolsMap]
//   - [DvtVMUAutoreleasePoolsAnalyzer.SetReachableOutsideOfAutoreleasePoolsMap]
//   - [DvtVMUAutoreleasePoolsAnalyzer.ThreadNamesByThreadIndex]
//   - [DvtVMUAutoreleasePoolsAnalyzer.SetThreadNamesByThreadIndex]
//   - [DvtVMUAutoreleasePoolsAnalyzer.Options]
//   - [DvtVMUAutoreleasePoolsAnalyzer.SetOptions]
//   - [DvtVMUAutoreleasePoolsAnalyzer.AutoreleasePoolsStatsInfo]
type DvtVMUAutoreleasePoolsAnalyzer struct {
	DvtVMUAnalyzerBase
}

// DvtVMUAutoreleasePoolsAnalyzerFromID constructs a [DvtVMUAutoreleasePoolsAnalyzer] from an objc.ID.
func DvtVMUAutoreleasePoolsAnalyzerFromID(id objc.ID) DvtVMUAutoreleasePoolsAnalyzer {
	return DvtVMUAutoreleasePoolsAnalyzer{DvtVMUAnalyzerBase: DvtVMUAnalyzerBaseFromID(id)}
}

// DVT_VMUAutoreleasePoolsAnalyzerFromID is an alias for [DvtVMUAutoreleasePoolsAnalyzerFromID] for cross-framework compatibility.
func DVT_VMUAutoreleasePoolsAnalyzerFromID(id objc.ID) DvtVMUAutoreleasePoolsAnalyzer {
	return DvtVMUAutoreleasePoolsAnalyzerFromID(id)
}

// Ensure DvtVMUAutoreleasePoolsAnalyzer implements IDvtVMUAutoreleasePoolsAnalyzer.
var _ IDvtVMUAutoreleasePoolsAnalyzer = DvtVMUAutoreleasePoolsAnalyzer{}

// An interface definition for the [DvtVMUAutoreleasePoolsAnalyzer] class.
//
// # Methods
//
//   - [IDvtVMUAutoreleasePoolsAnalyzer.FindHottestEmptyAutoreleasePoolPage]
//   - [IDvtVMUAutoreleasePoolsAnalyzer.MemoryTreeHeldByAutoreleasedNodeNode]
//   - [IDvtVMUAutoreleasePoolsAnalyzer.ReattachAutoreleasePoolsChainFromHottestToColdest]
//   - [IDvtVMUAutoreleasePoolsAnalyzer.IterateThroughPoolsPerThreadWithBlock]
//   - [IDvtVMUAutoreleasePoolsAnalyzer.Dealloc]
//   - [IDvtVMUAutoreleasePoolsAnalyzer.IterateAutoreleasePoolsInThreadsGroupingByTypeShowVirtualSizeExtraReleasesCountWithBlock]
//   - [IDvtVMUAutoreleasePoolsAnalyzer.PopulateAutoreleasePoolsDetails]
//   - [IDvtVMUAutoreleasePoolsAnalyzer.UnreferencedAutoreleasePoolNodes]
//   - [IDvtVMUAutoreleasePoolsAnalyzer.SetUnreferencedAutoreleasePoolNodes]
//   - [IDvtVMUAutoreleasePoolsAnalyzer.Detector]
//   - [IDvtVMUAutoreleasePoolsAnalyzer.AutoreleasePoolNodesByThreadIndex]
//   - [IDvtVMUAutoreleasePoolsAnalyzer.SetAutoreleasePoolNodesByThreadIndex]
//   - [IDvtVMUAutoreleasePoolsAnalyzer.AutoreleasePoolChain]
//   - [IDvtVMUAutoreleasePoolsAnalyzer.SetAutoreleasePoolChain]
//   - [IDvtVMUAutoreleasePoolsAnalyzer.Offsets]
//   - [IDvtVMUAutoreleasePoolsAnalyzer.ReachableOutsideOfAutoreleasePoolsMap]
//   - [IDvtVMUAutoreleasePoolsAnalyzer.SetReachableOutsideOfAutoreleasePoolsMap]
//   - [IDvtVMUAutoreleasePoolsAnalyzer.ThreadNamesByThreadIndex]
//   - [IDvtVMUAutoreleasePoolsAnalyzer.SetThreadNamesByThreadIndex]
//   - [IDvtVMUAutoreleasePoolsAnalyzer.Options]
//   - [IDvtVMUAutoreleasePoolsAnalyzer.SetOptions]
//   - [IDvtVMUAutoreleasePoolsAnalyzer.AutoreleasePoolsStatsInfo]
type IDvtVMUAutoreleasePoolsAnalyzer interface {
	IDvtVMUAnalyzerBase

	// Topic: Methods

	FindHottestEmptyAutoreleasePoolPage(page uint32) uint32
	MemoryTreeHeldByAutoreleasedNodeNode(node []objectivec.IObject, node2 uint32) objectivec.IObject
	ReattachAutoreleasePoolsChainFromHottestToColdest(coldest uint32) uint32
	IterateThroughPoolsPerThreadWithBlock(thread uint32, block unsafe.Pointer)
	Dealloc()
	IterateAutoreleasePoolsInThreadsGroupingByTypeShowVirtualSizeExtraReleasesCountWithBlock(type_ bool, size bool, count *uint32, block unsafe.Pointer)
	PopulateAutoreleasePoolsDetails()
	UnreferencedAutoreleasePoolNodes() foundation.INSSet
	SetUnreferencedAutoreleasePoolNodes(value foundation.INSSet)
	Detector() IDvtVMULeakDetector
	AutoreleasePoolNodesByThreadIndex() unsafe.Pointer
	SetAutoreleasePoolNodesByThreadIndex(value *uint32)
	AutoreleasePoolChain() unsafe.Pointer
	SetAutoreleasePoolChain(value *uint32)
	Offsets() unsafe.Pointer
	ReachableOutsideOfAutoreleasePoolsMap() unsafe.Pointer
	SetReachableOutsideOfAutoreleasePoolsMap(value unsafe.Pointer)
	ThreadNamesByThreadIndex() foundation.INSArray
	SetThreadNamesByThreadIndex(value foundation.INSArray)
	Options() unsafe.Pointer
	SetOptions(value unsafe.Pointer)
	AutoreleasePoolsStatsInfo() unsafe.Pointer
}

// Init initializes the instance.
func (d DvtVMUAutoreleasePoolsAnalyzer) Init() DvtVMUAutoreleasePoolsAnalyzer {
	rv := objc.SendIfResponds[DvtVMUAutoreleasePoolsAnalyzer](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DvtVMUAutoreleasePoolsAnalyzer) Autorelease() DvtVMUAutoreleasePoolsAnalyzer {
	rv := objc.SendIfResponds[DvtVMUAutoreleasePoolsAnalyzer](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDvtVMUAutoreleasePoolsAnalyzer creates a new DvtVMUAutoreleasePoolsAnalyzer instance.
func NewDvtVMUAutoreleasePoolsAnalyzer() DvtVMUAutoreleasePoolsAnalyzer {
	class := getDvtVMUAutoreleasePoolsAnalyzerClass()
	rv := objc.SendIfResponds[DvtVMUAutoreleasePoolsAnalyzer](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDVT_VMUAutoreleasePoolsAnalyzerWithGraphRegionIdentifierDebugTimer(graph objectivec.IObject, identifier objectivec.IObject, timer objectivec.IObject) DvtVMUAutoreleasePoolsAnalyzer {
	instance := getDvtVMUAutoreleasePoolsAnalyzerClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithGraph:regionIdentifier:debugTimer:"), graph, identifier, timer)
	return DvtVMUAutoreleasePoolsAnalyzerFromID(rv)
}

func (d DvtVMUAutoreleasePoolsAnalyzer) FindHottestEmptyAutoreleasePoolPage(page uint32) uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("findHottestEmptyAutoreleasePoolPage:"), page)
	return rv
}
func (d DvtVMUAutoreleasePoolsAnalyzer) MemoryTreeHeldByAutoreleasedNodeNode(node []objectivec.IObject, node2 uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("memoryTreeHeldByAutoreleasedNode:node:"), objectivec.IObjectSliceToNSArray(node), node2)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUAutoreleasePoolsAnalyzer) ReattachAutoreleasePoolsChainFromHottestToColdest(coldest uint32) uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("reattachAutoreleasePoolsChainFromHottestToColdest:"), coldest)
	return rv
}
func (d DvtVMUAutoreleasePoolsAnalyzer) IterateThroughPoolsPerThreadWithBlock(thread uint32, block unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("iterateThroughPoolsPerThread:withBlock:"), thread, block)
}
func (d DvtVMUAutoreleasePoolsAnalyzer) Dealloc() {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("dealloc"))
}
func (d DvtVMUAutoreleasePoolsAnalyzer) IterateAutoreleasePoolsInThreadsGroupingByTypeShowVirtualSizeExtraReleasesCountWithBlock(type_ bool, size bool, count *uint32, block unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("iterateAutoreleasePoolsInThreadsGroupingByType:showVirtualSize:extraReleasesCount:withBlock:"), type_, size, unsafe.Pointer(count), block)
}
func (d DvtVMUAutoreleasePoolsAnalyzer) PopulateAutoreleasePoolsDetails() {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("populateAutoreleasePoolsDetails"))
}

func (d DvtVMUAutoreleasePoolsAnalyzer) UnreferencedAutoreleasePoolNodes() foundation.INSSet {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("unreferencedAutoreleasePoolNodes"))
	return foundation.NSSetFromID(objc.ID(rv))
}
func (d DvtVMUAutoreleasePoolsAnalyzer) SetUnreferencedAutoreleasePoolNodes(value foundation.INSSet) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setUnreferencedAutoreleasePoolNodes:"), value)
}
func (d DvtVMUAutoreleasePoolsAnalyzer) Detector() IDvtVMULeakDetector {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("detector"))
	return DvtVMULeakDetectorFromID(objc.ID(rv))
}
func (d DvtVMUAutoreleasePoolsAnalyzer) AutoreleasePoolNodesByThreadIndex() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("autoreleasePoolNodesByThreadIndex"))
	return rv
}
func (d DvtVMUAutoreleasePoolsAnalyzer) SetAutoreleasePoolNodesByThreadIndex(value *uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setAutoreleasePoolNodesByThreadIndex:"), value)
}
func (d DvtVMUAutoreleasePoolsAnalyzer) AutoreleasePoolChain() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("autoreleasePoolChain"))
	return rv
}
func (d DvtVMUAutoreleasePoolsAnalyzer) SetAutoreleasePoolChain(value *uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setAutoreleasePoolChain:"), value)
}
func (d DvtVMUAutoreleasePoolsAnalyzer) Offsets() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("offsets"))
	return rv
}
func (d DvtVMUAutoreleasePoolsAnalyzer) ReachableOutsideOfAutoreleasePoolsMap() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("reachableOutsideOfAutoreleasePoolsMap"))
	return rv
}
func (d DvtVMUAutoreleasePoolsAnalyzer) SetReachableOutsideOfAutoreleasePoolsMap(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setReachableOutsideOfAutoreleasePoolsMap:"), value)
}
func (d DvtVMUAutoreleasePoolsAnalyzer) ThreadNamesByThreadIndex() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("threadNamesByThreadIndex"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (d DvtVMUAutoreleasePoolsAnalyzer) SetThreadNamesByThreadIndex(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setThreadNamesByThreadIndex:"), value)
}
func (d DvtVMUAutoreleasePoolsAnalyzer) Options() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("options"))
	return rv
}
func (d DvtVMUAutoreleasePoolsAnalyzer) SetOptions(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setOptions:"), value)
}
func (d DvtVMUAutoreleasePoolsAnalyzer) AutoreleasePoolsStatsInfo() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("autoreleasePoolsStatsInfo"))
	return rv
}
