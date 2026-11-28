// Code generated from Apple documentation for symbolicationdt. DO NOT EDIT.

package symbolicationdt

import (
	"context"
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
//   - [DvtVMUAutoreleasePoolsAnalyzer.AutoreleasePoolChain]
//   - [DvtVMUAutoreleasePoolsAnalyzer.SetAutoreleasePoolChain]
//   - [DvtVMUAutoreleasePoolsAnalyzer.AutoreleasePoolNodesByThreadIndex]
//   - [DvtVMUAutoreleasePoolsAnalyzer.SetAutoreleasePoolNodesByThreadIndex]
//   - [DvtVMUAutoreleasePoolsAnalyzer.Detector]
//   - [DvtVMUAutoreleasePoolsAnalyzer.FindHottestEmptyAutoreleasePoolPage]
//   - [DvtVMUAutoreleasePoolsAnalyzer.IterateAutoreleasePoolsInThreadsGroupingByTypeShowVirtualSizeExtraReleasesCountWithBlock]
//   - [DvtVMUAutoreleasePoolsAnalyzer.IterateThroughPoolsPerThreadWithBlock]
//   - [DvtVMUAutoreleasePoolsAnalyzer.MemoryTreeHeldByAutoreleasedNodeNode]
//   - [DvtVMUAutoreleasePoolsAnalyzer.PopulateAutoreleasePoolsDetails]
//   - [DvtVMUAutoreleasePoolsAnalyzer.ReachableOutsideOfAutoreleasePoolsMap]
//   - [DvtVMUAutoreleasePoolsAnalyzer.SetReachableOutsideOfAutoreleasePoolsMap]
//   - [DvtVMUAutoreleasePoolsAnalyzer.ReattachAutoreleasePoolsChainFromHottestToColdest]
//   - [DvtVMUAutoreleasePoolsAnalyzer.ThreadNamesByThreadIndex]
//   - [DvtVMUAutoreleasePoolsAnalyzer.SetThreadNamesByThreadIndex]
//   - [DvtVMUAutoreleasePoolsAnalyzer.UnreferencedAutoreleasePoolNodes]
//   - [DvtVMUAutoreleasePoolsAnalyzer.SetUnreferencedAutoreleasePoolNodes]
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
//   - [IDvtVMUAutoreleasePoolsAnalyzer.AutoreleasePoolChain]
//   - [IDvtVMUAutoreleasePoolsAnalyzer.SetAutoreleasePoolChain]
//   - [IDvtVMUAutoreleasePoolsAnalyzer.AutoreleasePoolNodesByThreadIndex]
//   - [IDvtVMUAutoreleasePoolsAnalyzer.SetAutoreleasePoolNodesByThreadIndex]
//   - [IDvtVMUAutoreleasePoolsAnalyzer.Detector]
//   - [IDvtVMUAutoreleasePoolsAnalyzer.FindHottestEmptyAutoreleasePoolPage]
//   - [IDvtVMUAutoreleasePoolsAnalyzer.IterateAutoreleasePoolsInThreadsGroupingByTypeShowVirtualSizeExtraReleasesCountWithBlock]
//   - [IDvtVMUAutoreleasePoolsAnalyzer.IterateThroughPoolsPerThreadWithBlock]
//   - [IDvtVMUAutoreleasePoolsAnalyzer.MemoryTreeHeldByAutoreleasedNodeNode]
//   - [IDvtVMUAutoreleasePoolsAnalyzer.PopulateAutoreleasePoolsDetails]
//   - [IDvtVMUAutoreleasePoolsAnalyzer.ReachableOutsideOfAutoreleasePoolsMap]
//   - [IDvtVMUAutoreleasePoolsAnalyzer.SetReachableOutsideOfAutoreleasePoolsMap]
//   - [IDvtVMUAutoreleasePoolsAnalyzer.ReattachAutoreleasePoolsChainFromHottestToColdest]
//   - [IDvtVMUAutoreleasePoolsAnalyzer.ThreadNamesByThreadIndex]
//   - [IDvtVMUAutoreleasePoolsAnalyzer.SetThreadNamesByThreadIndex]
//   - [IDvtVMUAutoreleasePoolsAnalyzer.UnreferencedAutoreleasePoolNodes]
//   - [IDvtVMUAutoreleasePoolsAnalyzer.SetUnreferencedAutoreleasePoolNodes]
type IDvtVMUAutoreleasePoolsAnalyzer interface {
	IDvtVMUAnalyzerBase

	// Topic: Methods

	AutoreleasePoolChain() unsafe.Pointer
	SetAutoreleasePoolChain(value unsafe.Pointer)
	AutoreleasePoolNodesByThreadIndex() unsafe.Pointer
	SetAutoreleasePoolNodesByThreadIndex(value unsafe.Pointer)
	Detector() IDvtVMULeakDetector
	FindHottestEmptyAutoreleasePoolPage(page uint32) uint32
	IterateAutoreleasePoolsInThreadsGroupingByTypeShowVirtualSizeExtraReleasesCountWithBlock(type_ bool, size bool, count *uint32, block VoidHandler)
	IterateThroughPoolsPerThreadWithBlock(thread uint32, block VoidHandler)
	MemoryTreeHeldByAutoreleasedNodeNode(node []objectivec.IObject, node2 uint32) objectivec.IObject
	PopulateAutoreleasePoolsDetails()
	ReachableOutsideOfAutoreleasePoolsMap() unsafe.Pointer
	SetReachableOutsideOfAutoreleasePoolsMap(value unsafe.Pointer)
	ReattachAutoreleasePoolsChainFromHottestToColdest(coldest uint32) uint32
	ThreadNamesByThreadIndex() foundation.INSArray
	SetThreadNamesByThreadIndex(value foundation.INSArray)
	UnreferencedAutoreleasePoolNodes() foundation.INSSet
	SetUnreferencedAutoreleasePoolNodes(value foundation.INSSet)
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

func NewDvtVMUAutoreleasePoolsAnalyzerWithGraphRegionIdentifierDebugTimer(graph objectivec.IObject, identifier objectivec.IObject, timer objectivec.IObject) DvtVMUAutoreleasePoolsAnalyzer {
	instance := getDvtVMUAutoreleasePoolsAnalyzerClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithGraph:regionIdentifier:debugTimer:"), graph, identifier, timer)
	return DvtVMUAutoreleasePoolsAnalyzerFromID(rv)
}

func (d DvtVMUAutoreleasePoolsAnalyzer) FindHottestEmptyAutoreleasePoolPage(page uint32) uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("findHottestEmptyAutoreleasePoolPage:"), page)
	return rv
}
func (d DvtVMUAutoreleasePoolsAnalyzer) IterateAutoreleasePoolsInThreadsGroupingByTypeShowVirtualSizeExtraReleasesCountWithBlock(type_ bool, size bool, count *uint32, block VoidHandler) {
	_block3, _ := NewVoidBlock(block)
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("iterateAutoreleasePoolsInThreadsGroupingByType:showVirtualSize:extraReleasesCount:withBlock:"), type_, size, count, _block3)
}
func (d DvtVMUAutoreleasePoolsAnalyzer) IterateThroughPoolsPerThreadWithBlock(thread uint32, block VoidHandler) {
	_block1, _ := NewVoidBlock(block)
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("iterateThroughPoolsPerThread:withBlock:"), thread, _block1)
}
func (d DvtVMUAutoreleasePoolsAnalyzer) MemoryTreeHeldByAutoreleasedNodeNode(node []objectivec.IObject, node2 uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("memoryTreeHeldByAutoreleasedNode:node:"), objectivec.IObjectSliceToNSArray(node), node2)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUAutoreleasePoolsAnalyzer) PopulateAutoreleasePoolsDetails() {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("populateAutoreleasePoolsDetails"))
}
func (d DvtVMUAutoreleasePoolsAnalyzer) ReattachAutoreleasePoolsChainFromHottestToColdest(coldest uint32) uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("reattachAutoreleasePoolsChainFromHottestToColdest:"), coldest)
	return rv
}

func (d DvtVMUAutoreleasePoolsAnalyzer) AutoreleasePoolChain() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("autoreleasePoolChain"))
	return rv
}
func (d DvtVMUAutoreleasePoolsAnalyzer) SetAutoreleasePoolChain(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setAutoreleasePoolChain:"), value)
}
func (d DvtVMUAutoreleasePoolsAnalyzer) AutoreleasePoolNodesByThreadIndex() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("autoreleasePoolNodesByThreadIndex"))
	return rv
}
func (d DvtVMUAutoreleasePoolsAnalyzer) SetAutoreleasePoolNodesByThreadIndex(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setAutoreleasePoolNodesByThreadIndex:"), value)
}
func (d DvtVMUAutoreleasePoolsAnalyzer) Detector() IDvtVMULeakDetector {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("detector"))
	return DvtVMULeakDetectorFromID(objc.ID(rv))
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
func (d DvtVMUAutoreleasePoolsAnalyzer) UnreferencedAutoreleasePoolNodes() foundation.INSSet {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("unreferencedAutoreleasePoolNodes"))
	return foundation.NSSetFromID(objc.ID(rv))
}
func (d DvtVMUAutoreleasePoolsAnalyzer) SetUnreferencedAutoreleasePoolNodes(value foundation.INSSet) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setUnreferencedAutoreleasePoolNodes:"), value)
}

// IterateAutoreleasePoolsInThreadsGroupingByTypeShowVirtualSizeExtraReleasesCountWithBlockSync is a synchronous wrapper around [DvtVMUAutoreleasePoolsAnalyzer.IterateAutoreleasePoolsInThreadsGroupingByTypeShowVirtualSizeExtraReleasesCountWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (d DvtVMUAutoreleasePoolsAnalyzer) IterateAutoreleasePoolsInThreadsGroupingByTypeShowVirtualSizeExtraReleasesCountWithBlockSync(ctx context.Context, type_ bool, size bool, count *uint32) error {
	done := make(chan struct{}, 1)
	d.IterateAutoreleasePoolsInThreadsGroupingByTypeShowVirtualSizeExtraReleasesCountWithBlock(type_, size, count, func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// IterateThroughPoolsPerThreadWithBlockSync is a synchronous wrapper around [DvtVMUAutoreleasePoolsAnalyzer.IterateThroughPoolsPerThreadWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (d DvtVMUAutoreleasePoolsAnalyzer) IterateThroughPoolsPerThreadWithBlockSync(ctx context.Context, thread uint32) error {
	done := make(chan struct{}, 1)
	d.IterateThroughPoolsPerThreadWithBlock(thread, func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
