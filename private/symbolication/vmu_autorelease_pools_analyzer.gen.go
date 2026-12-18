// Code generated from Apple documentation for symbolication. DO NOT EDIT.

package symbolication

import (
	"context"
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VMUAutoreleasePoolsAnalyzer] class.
var (
	_VMUAutoreleasePoolsAnalyzerClass     VMUAutoreleasePoolsAnalyzerClass
	_VMUAutoreleasePoolsAnalyzerClassOnce sync.Once
)

func getVMUAutoreleasePoolsAnalyzerClass() VMUAutoreleasePoolsAnalyzerClass {
	_VMUAutoreleasePoolsAnalyzerClassOnce.Do(func() {
		_VMUAutoreleasePoolsAnalyzerClass = VMUAutoreleasePoolsAnalyzerClass{class: objc.GetClass("VMUAutoreleasePoolsAnalyzer")}
	})
	return _VMUAutoreleasePoolsAnalyzerClass
}

// GetVMUAutoreleasePoolsAnalyzerClass returns the class object for VMUAutoreleasePoolsAnalyzer.
func GetVMUAutoreleasePoolsAnalyzerClass() VMUAutoreleasePoolsAnalyzerClass {
	return getVMUAutoreleasePoolsAnalyzerClass()
}

type VMUAutoreleasePoolsAnalyzerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (vc VMUAutoreleasePoolsAnalyzerClass) Class() objc.Class {
	return vc.class
}

// Alloc allocates memory for a new instance of the class.
func (vc VMUAutoreleasePoolsAnalyzerClass) Alloc() VMUAutoreleasePoolsAnalyzer {
	rv := objc.SendIfResponds[VMUAutoreleasePoolsAnalyzer](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [VMUAutoreleasePoolsAnalyzer.AutoreleasePoolChain]
//   - [VMUAutoreleasePoolsAnalyzer.SetAutoreleasePoolChain]
//   - [VMUAutoreleasePoolsAnalyzer.AutoreleasePoolNodesByThreadIndex]
//   - [VMUAutoreleasePoolsAnalyzer.SetAutoreleasePoolNodesByThreadIndex]
//   - [VMUAutoreleasePoolsAnalyzer.Detector]
//   - [VMUAutoreleasePoolsAnalyzer.FindHottestEmptyAutoreleasePoolPage]
//   - [VMUAutoreleasePoolsAnalyzer.IterateAutoreleasePoolsInThreadsGroupingByTypeShowVirtualSizeExtraReleasesCountWithBlock]
//   - [VMUAutoreleasePoolsAnalyzer.IterateThroughPoolsPerThreadWithBlock]
//   - [VMUAutoreleasePoolsAnalyzer.MemoryTreeHeldByAutoreleasedNodeNode]
//   - [VMUAutoreleasePoolsAnalyzer.PopulateAutoreleasePoolsDetails]
//   - [VMUAutoreleasePoolsAnalyzer.ReachableOutsideOfAutoreleasePoolsMap]
//   - [VMUAutoreleasePoolsAnalyzer.SetReachableOutsideOfAutoreleasePoolsMap]
//   - [VMUAutoreleasePoolsAnalyzer.ReattachAutoreleasePoolsChainFromHottestToColdest]
//   - [VMUAutoreleasePoolsAnalyzer.ThreadNamesByThreadIndex]
//   - [VMUAutoreleasePoolsAnalyzer.SetThreadNamesByThreadIndex]
//   - [VMUAutoreleasePoolsAnalyzer.UnreferencedAutoreleasePoolNodes]
//   - [VMUAutoreleasePoolsAnalyzer.SetUnreferencedAutoreleasePoolNodes]
type VMUAutoreleasePoolsAnalyzer struct {
	VMUAnalyzerBase
}

// VMUAutoreleasePoolsAnalyzerFromID constructs a [VMUAutoreleasePoolsAnalyzer] from an objc.ID.
func VMUAutoreleasePoolsAnalyzerFromID(id objc.ID) VMUAutoreleasePoolsAnalyzer {
	return VMUAutoreleasePoolsAnalyzer{VMUAnalyzerBase: VMUAnalyzerBaseFromID(id)}
}

// Ensure VMUAutoreleasePoolsAnalyzer implements IVMUAutoreleasePoolsAnalyzer.
var _ IVMUAutoreleasePoolsAnalyzer = VMUAutoreleasePoolsAnalyzer{}

// An interface definition for the [VMUAutoreleasePoolsAnalyzer] class.
//
// # Methods
//
//   - [IVMUAutoreleasePoolsAnalyzer.AutoreleasePoolChain]
//   - [IVMUAutoreleasePoolsAnalyzer.SetAutoreleasePoolChain]
//   - [IVMUAutoreleasePoolsAnalyzer.AutoreleasePoolNodesByThreadIndex]
//   - [IVMUAutoreleasePoolsAnalyzer.SetAutoreleasePoolNodesByThreadIndex]
//   - [IVMUAutoreleasePoolsAnalyzer.Detector]
//   - [IVMUAutoreleasePoolsAnalyzer.FindHottestEmptyAutoreleasePoolPage]
//   - [IVMUAutoreleasePoolsAnalyzer.IterateAutoreleasePoolsInThreadsGroupingByTypeShowVirtualSizeExtraReleasesCountWithBlock]
//   - [IVMUAutoreleasePoolsAnalyzer.IterateThroughPoolsPerThreadWithBlock]
//   - [IVMUAutoreleasePoolsAnalyzer.MemoryTreeHeldByAutoreleasedNodeNode]
//   - [IVMUAutoreleasePoolsAnalyzer.PopulateAutoreleasePoolsDetails]
//   - [IVMUAutoreleasePoolsAnalyzer.ReachableOutsideOfAutoreleasePoolsMap]
//   - [IVMUAutoreleasePoolsAnalyzer.SetReachableOutsideOfAutoreleasePoolsMap]
//   - [IVMUAutoreleasePoolsAnalyzer.ReattachAutoreleasePoolsChainFromHottestToColdest]
//   - [IVMUAutoreleasePoolsAnalyzer.ThreadNamesByThreadIndex]
//   - [IVMUAutoreleasePoolsAnalyzer.SetThreadNamesByThreadIndex]
//   - [IVMUAutoreleasePoolsAnalyzer.UnreferencedAutoreleasePoolNodes]
//   - [IVMUAutoreleasePoolsAnalyzer.SetUnreferencedAutoreleasePoolNodes]
type IVMUAutoreleasePoolsAnalyzer interface {
	IVMUAnalyzerBase

	// Topic: Methods

	AutoreleasePoolChain() unsafe.Pointer
	SetAutoreleasePoolChain(value *uint32)
	AutoreleasePoolNodesByThreadIndex() unsafe.Pointer
	SetAutoreleasePoolNodesByThreadIndex(value *uint32)
	Detector() IVMULeakDetector
	FindHottestEmptyAutoreleasePoolPage(page uint32) uint32
	IterateAutoreleasePoolsInThreadsGroupingByTypeShowVirtualSizeExtraReleasesCountWithBlock(type_ bool, size bool, count *uint32, block VoidHandler)
	IterateThroughPoolsPerThreadWithBlock(thread uint32, block VoidHandler)
	MemoryTreeHeldByAutoreleasedNodeNode(node *objc.ID, node2 uint32) objectivec.IObject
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
func (v VMUAutoreleasePoolsAnalyzer) Init() VMUAutoreleasePoolsAnalyzer {
	rv := objc.SendIfResponds[VMUAutoreleasePoolsAnalyzer](v.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (v VMUAutoreleasePoolsAnalyzer) Autorelease() VMUAutoreleasePoolsAnalyzer {
	rv := objc.SendIfResponds[VMUAutoreleasePoolsAnalyzer](v.ID, objc.Sel("autorelease"))
	return rv
}

// NewVMUAutoreleasePoolsAnalyzer creates a new VMUAutoreleasePoolsAnalyzer instance.
func NewVMUAutoreleasePoolsAnalyzer() VMUAutoreleasePoolsAnalyzer {
	class := getVMUAutoreleasePoolsAnalyzerClass()
	rv := objc.SendIfResponds[VMUAutoreleasePoolsAnalyzer](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewVMUAutoreleasePoolsAnalyzerWithGraphRegionIdentifierDebugTimer(graph objectivec.IObject, identifier objectivec.IObject, timer objectivec.IObject) VMUAutoreleasePoolsAnalyzer {
	instance := getVMUAutoreleasePoolsAnalyzerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithGraph:regionIdentifier:debugTimer:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUAutoreleasePoolsAnalyzer{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithGraph:regionIdentifier:debugTimer:"), graph, identifier, timer)
	return VMUAutoreleasePoolsAnalyzerFromID(rv)
}

func (v VMUAutoreleasePoolsAnalyzer) FindHottestEmptyAutoreleasePoolPage(page uint32) uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("findHottestEmptyAutoreleasePoolPage:"), page)
	return rv
}
func (v VMUAutoreleasePoolsAnalyzer) IterateAutoreleasePoolsInThreadsGroupingByTypeShowVirtualSizeExtraReleasesCountWithBlock(type_ bool, size bool, count *uint32, block VoidHandler) {
	_block3, _ := NewVoidBlock(block)
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("iterateAutoreleasePoolsInThreadsGroupingByType:showVirtualSize:extraReleasesCount:withBlock:"), type_, size, count, _block3)
}
func (v VMUAutoreleasePoolsAnalyzer) IterateThroughPoolsPerThreadWithBlock(thread uint32, block VoidHandler) {
	_block1, _ := NewVoidBlock(block)
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("iterateThroughPoolsPerThread:withBlock:"), thread, _block1)
}
func (v VMUAutoreleasePoolsAnalyzer) MemoryTreeHeldByAutoreleasedNodeNode(node *objc.ID, node2 uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("memoryTreeHeldByAutoreleasedNode:node:"), unsafe.Pointer(node), node2)
	return objectivec.Object{ID: rv}
}
func (v VMUAutoreleasePoolsAnalyzer) PopulateAutoreleasePoolsDetails() {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("populateAutoreleasePoolsDetails"))
}
func (v VMUAutoreleasePoolsAnalyzer) ReattachAutoreleasePoolsChainFromHottestToColdest(coldest uint32) uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("reattachAutoreleasePoolsChainFromHottestToColdest:"), coldest)
	return rv
}

func (v VMUAutoreleasePoolsAnalyzer) AutoreleasePoolChain() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](v.ID, objc.Sel("autoreleasePoolChain"))
	return rv
}
func (v VMUAutoreleasePoolsAnalyzer) SetAutoreleasePoolChain(value *uint32) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setAutoreleasePoolChain:"), value)
}
func (v VMUAutoreleasePoolsAnalyzer) AutoreleasePoolNodesByThreadIndex() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](v.ID, objc.Sel("autoreleasePoolNodesByThreadIndex"))
	return rv
}
func (v VMUAutoreleasePoolsAnalyzer) SetAutoreleasePoolNodesByThreadIndex(value *uint32) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setAutoreleasePoolNodesByThreadIndex:"), value)
}
func (v VMUAutoreleasePoolsAnalyzer) Detector() IVMULeakDetector {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("detector"))
	return VMULeakDetectorFromID(objc.ID(rv))
}
func (v VMUAutoreleasePoolsAnalyzer) ReachableOutsideOfAutoreleasePoolsMap() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](v.ID, objc.Sel("reachableOutsideOfAutoreleasePoolsMap"))
	return rv
}
func (v VMUAutoreleasePoolsAnalyzer) SetReachableOutsideOfAutoreleasePoolsMap(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setReachableOutsideOfAutoreleasePoolsMap:"), value)
}
func (v VMUAutoreleasePoolsAnalyzer) ThreadNamesByThreadIndex() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("threadNamesByThreadIndex"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (v VMUAutoreleasePoolsAnalyzer) SetThreadNamesByThreadIndex(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setThreadNamesByThreadIndex:"), value)
}
func (v VMUAutoreleasePoolsAnalyzer) UnreferencedAutoreleasePoolNodes() foundation.INSSet {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("unreferencedAutoreleasePoolNodes"))
	return foundation.NSSetFromID(objc.ID(rv))
}
func (v VMUAutoreleasePoolsAnalyzer) SetUnreferencedAutoreleasePoolNodes(value foundation.INSSet) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setUnreferencedAutoreleasePoolNodes:"), value)
}

// IterateAutoreleasePoolsInThreadsGroupingByTypeShowVirtualSizeExtraReleasesCountWithBlockSync is a synchronous wrapper around [VMUAutoreleasePoolsAnalyzer.IterateAutoreleasePoolsInThreadsGroupingByTypeShowVirtualSizeExtraReleasesCountWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (v VMUAutoreleasePoolsAnalyzer) IterateAutoreleasePoolsInThreadsGroupingByTypeShowVirtualSizeExtraReleasesCountWithBlockSync(ctx context.Context, type_ bool, size bool, count *uint32) error {
	done := make(chan struct{}, 1)
	v.IterateAutoreleasePoolsInThreadsGroupingByTypeShowVirtualSizeExtraReleasesCountWithBlock(type_, size, count, func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// IterateThroughPoolsPerThreadWithBlockSync is a synchronous wrapper around [VMUAutoreleasePoolsAnalyzer.IterateThroughPoolsPerThreadWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (v VMUAutoreleasePoolsAnalyzer) IterateThroughPoolsPerThreadWithBlockSync(ctx context.Context, thread uint32) error {
	done := make(chan struct{}, 1)
	v.IterateThroughPoolsPerThreadWithBlock(thread, func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
