// Code generated from Apple documentation. DO NOT EDIT.

package symbolicationdt

import (
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/private/symbolication"
)

// IntUnsafePointerHandler handles completion with primitive and object results.
//
// Used by:
//   - [VMUStackLogReader.StreamFullStackLogsToBlock]
type IntUnsafePointerHandler = func(unsafe.Pointer, uint64) int

// NewIntUnsafePointerBlock wraps a Go [IntUnsafePointerHandler] as an Objective-C block.
// The caller must defer the returned cleanup function.
//
// Used by:
//   - [VMUStackLogReader.StreamFullStackLogsToBlock]
func NewIntUnsafePointerBlock(handler IntUnsafePointerHandler) (objc.ID, func()) {
	if handler == nil {
		return 0, func() {}
	}
	block := objc.NewBlock(func(b objc.Block, primitive unsafe.Pointer, extra0 uint64) int {
		return handler(primitive, extra0)
	})
	return objc.ID(block), func() { block.Release() }
}

// Uint32Uint32Handler handles completion with primitive and object results.
//
// Used by:
//   - [VMUStackLogReader.IdentifyNonObjectsUsingStackBacktracesClassInfoMapClassInfoSetterBlock]
type Uint32Uint32Handler = func(uint32, uint32)

// NewUint32Uint32Block wraps a Go [Uint32Uint32Handler] as an Objective-C block.
// The caller must defer the returned cleanup function.
//
// Used by:
//   - [VMUStackLogReader.IdentifyNonObjectsUsingStackBacktracesClassInfoMapClassInfoSetterBlock]
func NewUint32Uint32Block(handler Uint32Uint32Handler) (objc.ID, func()) {
	if handler == nil {
		return 0, func() {}
	}
	block := objc.NewBlock(func(b objc.Block, primitive uint32, extra0 uint32) {
		handler(primitive, extra0)
	})
	return objc.ID(block), func() { block.Release() }
}

// Uint32Uint32Uint32UnsafePointerBoolHandler handles completion with primitive and object results.
//
// Used by:
//   - [VMUCommonGraphInterface.EnumerateReferencesWithBlock]
type Uint32Uint32Uint32UnsafePointerBoolHandler = func(uint32, uint32, uint32, unsafe.Pointer, *bool)

// NewUint32Uint32Uint32UnsafePointerBoolBlock wraps a Go [Uint32Uint32Uint32UnsafePointerBoolHandler] as an Objective-C block.
// The caller must defer the returned cleanup function.
//
// Used by:
//   - [VMUCommonGraphInterface.EnumerateReferencesWithBlock]
func NewUint32Uint32Uint32UnsafePointerBoolBlock(handler Uint32Uint32Uint32UnsafePointerBoolHandler) (objc.ID, func()) {
	if handler == nil {
		return 0, func() {}
	}
	block := objc.NewBlock(func(b objc.Block, primitive uint32, extra0 uint32, extra1 uint32, extra2 unsafe.Pointer, extra3 *bool) {
		handler(primitive, extra0, extra1, extra2, extra3)
	})
	return objc.ID(block), func() { block.Release() }
}

// Uint32Uint64Uint64UnsafePointerHandler handles completion with primitive and object results.
//
// Used by:
//   - [VMUStackLogReader.EnumerateMSLRecordsAndPayloads]
type Uint32Uint64Uint64UnsafePointerHandler = func(uint32, uint64, uint64, unsafe.Pointer)

// NewUint32Uint64Uint64UnsafePointerBlock wraps a Go [Uint32Uint64Uint64UnsafePointerHandler] as an Objective-C block.
// The caller must defer the returned cleanup function.
//
// Used by:
//   - [VMUStackLogReader.EnumerateMSLRecordsAndPayloads]
func NewUint32Uint64Uint64UnsafePointerBlock(handler Uint32Uint64Uint64UnsafePointerHandler) (objc.ID, func()) {
	if handler == nil {
		return 0, func() {}
	}
	block := objc.NewBlock(func(b objc.Block, primitive uint32, extra0 uint64, extra1 uint64, extra2 unsafe.Pointer) {
		handler(primitive, extra0, extra1, extra2)
	})
	return objc.ID(block), func() { block.Release() }
}

// Uint32UnsafePointerBoolHandler handles completion with primitive and object results.
//
// Used by:
//   - [VMUCommonGraphInterface.EnumerateMarkedObjectsWithBlock]
//   - [VMUCommonGraphInterface.EnumerateObjectsWithBlock]
type Uint32UnsafePointerBoolHandler = func(uint32, unsafe.Pointer, *bool)

// NewUint32UnsafePointerBoolBlock wraps a Go [Uint32UnsafePointerBoolHandler] as an Objective-C block.
// The caller must defer the returned cleanup function.
//
// Used by:
//   - [VMUCommonGraphInterface.EnumerateMarkedObjectsWithBlock]
//   - [VMUCommonGraphInterface.EnumerateObjectsWithBlock]
func NewUint32UnsafePointerBoolBlock(handler Uint32UnsafePointerBoolHandler) (objc.ID, func()) {
	if handler == nil {
		return 0, func() {}
	}
	block := objc.NewBlock(func(b objc.Block, primitive uint32, extra0 unsafe.Pointer, extra1 *bool) {
		handler(primitive, extra0, extra1)
	})
	return objc.ID(block), func() { block.Release() }
}

// UnsafePointerHandler handles completion with a primitive value.
//
// Used by:
//   - [VMUCommonGraphInterface.WithContentForNodeBlock]
type UnsafePointerHandler = func(unsafe.Pointer)

// NewUnsafePointerBlock wraps a Go [UnsafePointerHandler] as an Objective-C block.
// The caller must defer the returned cleanup function.
//
// Used by:
//   - [VMUCommonGraphInterface.WithContentForNodeBlock]
func NewUnsafePointerBlock(handler UnsafePointerHandler) (objc.ID, func()) {
	if handler == nil {
		return 0, func() {}
	}
	block := objc.NewBlock(func(b objc.Block, primitiveVal unsafe.Pointer) {
		handler(primitiveVal)
	})
	return objc.ID(block), func() { block.Release() }
}

// VMUVMRegionBoolHandler is the signature for a completion handler block.
//
// Used by:
//   - [VMUCommonGraphInterface.EnumerateRegionsWithBlock]
type VMUVMRegionBoolHandler = func(*symbolication.VMUVMRegion, *bool)

// NewVMUVMRegionBoolBlock wraps a Go [VMUVMRegionBoolHandler] as an Objective-C block.
// The caller must defer the returned cleanup function.
//
// Used by:
//   - [VMUCommonGraphInterface.EnumerateRegionsWithBlock]
func NewVMUVMRegionBoolBlock(handler VMUVMRegionBoolHandler) (objc.ID, func()) {
	if handler == nil {
		return 0, func() {}
	}
	block := objc.NewBlock(func(b objc.Block, resultID objc.ID, extra0 *bool) {
		var result *symbolication.VMUVMRegion
		if resultID != 0 {
			objc.Send[objc.ID](resultID, objc.Sel("retain"))
			v := symbolication.VMUVMRegionFromID(resultID)
			result = &v
		}
		handler(result, extra0)
	})
	return objc.ID(block), func() { block.Release() }
}

// VoidHandler is the signature for a completion handler block.
//
// Used by:
//   - [DvtVMUAnalyzerBase.FullAnalysisWithBlock]
//   - [DvtVMUAutoreleasePoolsAnalyzer.IterateAutoreleasePoolsInThreadsGroupingByTypeShowVirtualSizeExtraReleasesCountWithBlock]
//   - [DvtVMUAutoreleasePoolsAnalyzer.IterateThroughPoolsPerThreadWithBlock]
//   - [DvtVMUClassInfo.EnumerateAllFieldsWithBlock]
//   - [DvtVMUClassInfo.EnumerateClassHierarchyWithBlock]
//   - [DvtVMUClassInfo.EnumerateScanningLocationsForSizeWithBlock]
//   - [DvtVMUClassInfo.EnumerateSublayoutsForSizeWithBlock]
//   - [DvtVMUClassInfo.EnumerateTypeFieldsWithBlock]
//   - [DvtVMUClassInfo.IdentifyObjCClassStructureBlocksWithScannerAddressIdentifierBlock]
//   - [DvtVMUClassInfo._addComplexActionWithEvaluator]
//   - [DvtVMUClassInfo._addVariantActionWithEvaluator]
//   - [DvtVMUClassInfo._identifyObjCClassStructureBlocksForIsaIsMetaclassWithScannerAddressIdentifierBlock]
//   - [DvtVMUClassInfo._logDescriptionWithSuperclassesIndentationToLogger]
//   - [DvtVMUClassInfoMap.EnumerateInfosWithBlock]
//   - [DvtVMUDepthGraphEnumerator.EnumerateEdgesOfNodeWithBlock]
//   - [DvtVMUDirectedGraph.BreadthFirstSearchNodeVisitBlockEdgeVisitBlock]
//   - [DvtVMUDirectedGraph.DepthFirstSearchNodeVisitBlockEdgeVisitBlock]
//   - [DvtVMUDirectedGraph.EncapsulateDataToWithSupplementalDataTagErrorDataGeneratorBlock]
//   - [DvtVMUDirectedGraph.EnumerateEdgesOfNodeWithBlock]
//   - [DvtVMUDirectedGraph.EnumerateEdgesWithBlock]
//   - [DvtVMUDirectedGraph.EnumerateMembersOfGroupNodeWithBlock]
//   - [DvtVMUDirectedGraph.EnumerateNodesWithBlock]
//   - [DvtVMUDirectedGraph.ReverseEnumerateNodesWithBlock]
//   - [DvtVMUDirectedGraph.WithEdgeMarkingMap]
//   - [DvtVMUDirectedGraph.WithNodeMarkingMap]
//   - [DvtVMUDirectedGraph._bfsCoreColorsVisitBlockExamineBlock]
//   - [DvtVMUDirectedGraph._dfsCoreColorsVisitBlockExamineBlock]
//   - [DvtVMUDirectedGraph._internalAccessRawEdgesWithBlock]
//   - [DvtVMUDirectedGraph._internalEnumerateEdgesOfNodeWithBlock]
//   - [DvtVMUDirectedGraph._removeEdges]
//   - [DvtVMUDirectedGraph._searchMainLoopAction]
//   - [DvtVMUDominatedByGraphEnumerator.EnumerateEdgesOfNodeWithBlock]
//   - [DvtVMUDominatesGraphEnumerator.EnumerateEdgesOfNodeWithBlock]
//   - [DvtVMUDominatorCallTreeCreator.BuildCallTreeWithNodeNameCallTreeParentNodeParentNodeNameParentNodeTypeReferenceRootNodeFilter]
//   - [DvtVMUDominatorGraph.EnumerateDirectDomineesForNodeNameWithBlock]
//   - [DvtVMUDominatorGraph.EnumerateDominatorRootsWithBlock]
//   - [DvtVMUDominatorGraph.EnumerateDomineesForNodeNameWithBlock]
//   - [DvtVMUDominatorGraph.FastDFSGraph]
//   - [DvtVMUDuplicatesAnalyzer.FindStringDupsByStackStackLogReaderBlock]
//   - [DvtVMUDuplicatesAnalyzer.FindStringDupsByStackStackLogReaderFieldBlock]
//   - [DvtVMUDuplicatesAnalyzer.FindStringDupsInGraphSymbolicatorStackLogReaderBlock]
//   - [DvtVMUDuplicatesAnalyzer.FindStringDupsInGraphSymbolicatorStackLogReaderFieldBlock]
//   - [DvtVMUDuplicatesAnalyzer.FullAnalysisWithBlock]
//   - [DvtVMUDuplicatesAnalyzer.SummaryWithGraphBlock]
//   - [DvtVMUFlattenGraphEnumerator.EnumerateEdgesOfNodeWithBlock]
//   - [DvtVMUGraphEnumerator.EnumerateDestinationsOfGroupGroupedByWithBlock]
//   - [DvtVMUGraphEnumerator.EnumerateDestinationsOfNodeGroupedByWithBlock]
//   - [DvtVMUGraphEnumerator.EnumerateDestinationsOfNodesGroupedByWithBlock]
//   - [DvtVMUGraphEnumerator.EnumerateEdgesOfNodeWithBlock]
//   - [DvtVMUGraphStackLogReader.EnumerateMSLRecordsAndPayloads]
//   - [DvtVMUGraphStackLogReader.EnumerateUniquingTable]
//   - [DvtVMUGraphStackLogReader.StreamFullStackLogsToBlock]
//   - [DvtVMUGroupBy.EnumerateGroupsWithBlock]
//   - [DvtVMUGroupByNode.EnumerateGroupsWithBlock]
//   - [DvtVMUGroupType.EnumerateGroupsWithBlock]
//   - [DvtVMUHeapAndVMAggregator.EnumerateBinaryCountDataSortedByWithBlock]
//   - [DvtVMUHeapAndVMAggregator.EnumerateHeapAndVMSortedByWithBlock]
//   - [DvtVMUInverseDepthGraphEnumerator.EnumerateEdgesOfNodeWithBlock]
//   - [DvtVMUKernelCoreMemoryScanner.EnumerateMarkedObjectsWithBlock]
//   - [DvtVMUKernelCoreMemoryScanner.EnumerateNodesWithBlock]
//   - [DvtVMUKernelCoreMemoryScanner.EnumerateObjectsWithBlock]
//   - [DvtVMUKernelCoreMemoryScanner.EnumerateReferencesWithBlock]
//   - [DvtVMUKernelCoreMemoryScanner.EnumerateRegionsWithBlock]
//   - [DvtVMUKernelCoreMemoryScanner.ScanNodesWithReferenceRecorder]
//   - [DvtVMUKernelCoreMemoryScanner.SetNodeScanningLogger]
//   - [DvtVMUKernelCoreMemoryScanner.SetReferenceScanningLogger]
//   - [DvtVMUKernelCoreMemoryScanner.WithContentForNodeBlock]
//   - [DvtVMUKernelCoreMemoryScanner._callRemoteMallocEnumeratorsBlock]
//   - [DvtVMUKernelCoreMemoryScanner._removeFalsePositiveLeakedVMregionsFromNodesNodeCountRecorder]
//   - [DvtVMUKernelCoreMemoryScanner._withMemoryReaderBlock]
//   - [DvtVMUKernelCoreMemoryScanner._withOrderedNodeMapper]
//   - [DvtVMUMallocZoneAggregate.EnumerateAllocationSizesWithBlock]
//   - [DvtVMUMallocZoneAggregate.EnumerateBinaryCountDataSortedByWithBlock]
//   - [DvtVMUMallocZoneAggregate.EnumerateHeapAndVMSortedByWithBlock]
//   - [DvtVMUMutableClassInfo.AddComplexActionWithEvaluator]
//   - [DvtVMUMutableClassInfo.AddVariantForFieldWithEvaluator]
//   - [DvtVMUMutableClassInfo.AddVariantRecursivelyForFieldAtOffsetWithEvaluator]
//   - [DvtVMUMutableClassInfo.MutateTypeFieldsRecursivelyWithBlock]
//   - [DvtVMUMutableClassInfo.MutateTypeFieldsWithBlock]
//   - [DvtVMUMutableClassInfo.SetVariantScanTypeWithEvaluator]
//   - [DvtVMUMutableFieldInfo.MutateTypeFieldsRecursivelyWithBlockParentOffset]
//   - [DvtVMUNodeGroup.EnumerateNodesWithBlock]
//   - [DvtVMUNodeToStringMap.EnumerateHexAddressesInStrings]
//   - [DvtVMUObjectGraph.EnumerateMarkedObjectsWithBlock]
//   - [DvtVMUObjectGraph.EnumerateObjectsContainedInCollectionWithBlock]
//   - [DvtVMUObjectGraph.EnumerateObjectsOfGroupNodeWithBlock]
//   - [DvtVMUObjectGraph.EnumerateObjectsWithBlock]
//   - [DvtVMUObjectGraph.EnumerateReferencesOfNodeWithBlock]
//   - [DvtVMUObjectGraph.EnumerateReferencesWithBlock]
//   - [DvtVMUObjectGraph.InitWithNodeCountNodeProvider]
//   - [DvtVMUObjectGraph.StronglyConnectedComponentSearchWithRecorder]
//   - [DvtVMUObjectIdentifier.EnumerateAllClassInfosWithBlock]
//   - [DvtVMUObjectIdentifier.EnumerateRealizedClassInfosWithBlock]
//   - [DvtVMUObjectIdentifier.LabelForMallocBlockUsingHandlerBlock]
//   - [DvtVMUOptionParser.ParseArgumentsArrayWithBlock]
//   - [DvtVMUOptionParser.ParseArgumentsWithBlock]
//   - [DvtVMUOptionParser.RegisterOptionWithLongNameShortNameArgumentKindArgumentNameOptionDescriptionFlagsHandler]
//   - [DvtVMUOptionParser.RegisterOptionWithLongNameShortNameArgumentKindArgumentNameOptionDescriptionHandler]
//   - [DvtVMUProcessObjectGraph.EnumerateReferencesFromDataRegionAtGlobalSymbolWithBlock]
//   - [DvtVMUProcessObjectGraph.EnumerateRegionsWithBlock]
//   - [DvtVMUProcessObjectGraph.InitWithNodeCountNodeProvider]
//   - [DvtVMUProcessObjectGraph.WithContentForNodeBlock]
//   - [DvtVMURangeToStringMap.EnumerateHexAddressesInStrings]
//   - [DvtVMURangeToStringMap.EnumerateRanges]
//   - [DvtVMUScanOverlay.AddMetadataRefinementRule]
//   - [DvtVMUStackLogConsolidator.CallTreeWithOptionsNodeFilter]
//   - [DvtVMUStackLogConsolidator.StackIDsToNodesFilteredBy]
//   - [DvtVMUStackLogReaderBase.EnumerateMSLRecordsAndPayloads]
//   - [DvtVMUStackLogReaderBase.IdentifyNonObjectsUsingStackBacktracesClassInfoMapClassInfoSetterBlock]
//   - [DvtVMUTask.CreateSymbolicatorWithFlagsAndNotification]
//   - [DvtVMUTaskMemoryCache.EnumerateMemoryCache]
//   - [DvtVMUTaskMemoryCache.SetRegionInfoBlock]
//   - [DvtVMUTaskMemoryCache.WithBytesFromAddressSizeBlock]
//   - [DvtVMUTaskMemoryScanner.EnumerateMarkedObjectsWithBlock]
//   - [DvtVMUTaskMemoryScanner.EnumerateNodesWithBlock]
//   - [DvtVMUTaskMemoryScanner.EnumerateObjectsWithBlock]
//   - [DvtVMUTaskMemoryScanner.EnumerateReferencesWithBlock]
//   - [DvtVMUTaskMemoryScanner.EnumerateRegionsWithBlock]
//   - [DvtVMUTaskMemoryScanner.ScanNodesWithReferenceRecorder]
//   - [DvtVMUTaskMemoryScanner.SetNodeScanningLogger]
//   - [DvtVMUTaskMemoryScanner.SetReferenceScanningLogger]
//   - [DvtVMUTaskMemoryScanner.WithContentForNodeBlock]
//   - [DvtVMUTaskMemoryScanner._callRemoteMallocEnumeratorsErrorBlock]
//   - [DvtVMUTaskMemoryScanner._removeFalsePositiveLeakedVMregionsFromNodesNodeCountRecorder]
//   - [DvtVMUTaskMemoryScanner._withOrderedNodeMapper]
//   - [DvtVMUTaskMemoryScanner._withReaderBlockForHeapEnumeration]
//   - [DvtVMUTaskStackLogReader.EnumerateMSLRecordsAndPayloads]
//   - [DvtVMUVMRegionTracker.ConvertStackIDs]
type VoidHandler = func()

// NewVoidBlock wraps a Go [VoidHandler] as an Objective-C block.
// The caller must defer the returned cleanup function.
//
// Used by:
//   - [DvtVMUAnalyzerBase.FullAnalysisWithBlock]
//   - [DvtVMUAutoreleasePoolsAnalyzer.IterateAutoreleasePoolsInThreadsGroupingByTypeShowVirtualSizeExtraReleasesCountWithBlock]
//   - [DvtVMUAutoreleasePoolsAnalyzer.IterateThroughPoolsPerThreadWithBlock]
//   - [DvtVMUClassInfo.EnumerateAllFieldsWithBlock]
//   - [DvtVMUClassInfo.EnumerateClassHierarchyWithBlock]
//   - [DvtVMUClassInfo.EnumerateScanningLocationsForSizeWithBlock]
//   - [DvtVMUClassInfo.EnumerateSublayoutsForSizeWithBlock]
//   - [DvtVMUClassInfo.EnumerateTypeFieldsWithBlock]
//   - [DvtVMUClassInfo.IdentifyObjCClassStructureBlocksWithScannerAddressIdentifierBlock]
//   - [DvtVMUClassInfo._addComplexActionWithEvaluator]
//   - [DvtVMUClassInfo._addVariantActionWithEvaluator]
//   - [DvtVMUClassInfo._identifyObjCClassStructureBlocksForIsaIsMetaclassWithScannerAddressIdentifierBlock]
//   - [DvtVMUClassInfo._logDescriptionWithSuperclassesIndentationToLogger]
//   - [DvtVMUClassInfoMap.EnumerateInfosWithBlock]
//   - [DvtVMUDepthGraphEnumerator.EnumerateEdgesOfNodeWithBlock]
//   - [DvtVMUDirectedGraph.BreadthFirstSearchNodeVisitBlockEdgeVisitBlock]
//   - [DvtVMUDirectedGraph.DepthFirstSearchNodeVisitBlockEdgeVisitBlock]
//   - [DvtVMUDirectedGraph.EncapsulateDataToWithSupplementalDataTagErrorDataGeneratorBlock]
//   - [DvtVMUDirectedGraph.EnumerateEdgesOfNodeWithBlock]
//   - [DvtVMUDirectedGraph.EnumerateEdgesWithBlock]
//   - [DvtVMUDirectedGraph.EnumerateMembersOfGroupNodeWithBlock]
//   - [DvtVMUDirectedGraph.EnumerateNodesWithBlock]
//   - [DvtVMUDirectedGraph.ReverseEnumerateNodesWithBlock]
//   - [DvtVMUDirectedGraph.WithEdgeMarkingMap]
//   - [DvtVMUDirectedGraph.WithNodeMarkingMap]
//   - [DvtVMUDirectedGraph._bfsCoreColorsVisitBlockExamineBlock]
//   - [DvtVMUDirectedGraph._dfsCoreColorsVisitBlockExamineBlock]
//   - [DvtVMUDirectedGraph._internalAccessRawEdgesWithBlock]
//   - [DvtVMUDirectedGraph._internalEnumerateEdgesOfNodeWithBlock]
//   - [DvtVMUDirectedGraph._removeEdges]
//   - [DvtVMUDirectedGraph._searchMainLoopAction]
//   - [DvtVMUDominatedByGraphEnumerator.EnumerateEdgesOfNodeWithBlock]
//   - [DvtVMUDominatesGraphEnumerator.EnumerateEdgesOfNodeWithBlock]
//   - [DvtVMUDominatorCallTreeCreator.BuildCallTreeWithNodeNameCallTreeParentNodeParentNodeNameParentNodeTypeReferenceRootNodeFilter]
//   - [DvtVMUDominatorGraph.EnumerateDirectDomineesForNodeNameWithBlock]
//   - [DvtVMUDominatorGraph.EnumerateDominatorRootsWithBlock]
//   - [DvtVMUDominatorGraph.EnumerateDomineesForNodeNameWithBlock]
//   - [DvtVMUDominatorGraph.FastDFSGraph]
//   - [DvtVMUDuplicatesAnalyzer.FindStringDupsByStackStackLogReaderBlock]
//   - [DvtVMUDuplicatesAnalyzer.FindStringDupsByStackStackLogReaderFieldBlock]
//   - [DvtVMUDuplicatesAnalyzer.FindStringDupsInGraphSymbolicatorStackLogReaderBlock]
//   - [DvtVMUDuplicatesAnalyzer.FindStringDupsInGraphSymbolicatorStackLogReaderFieldBlock]
//   - [DvtVMUDuplicatesAnalyzer.FullAnalysisWithBlock]
//   - [DvtVMUDuplicatesAnalyzer.SummaryWithGraphBlock]
//   - [DvtVMUFlattenGraphEnumerator.EnumerateEdgesOfNodeWithBlock]
//   - [DvtVMUGraphEnumerator.EnumerateDestinationsOfGroupGroupedByWithBlock]
//   - [DvtVMUGraphEnumerator.EnumerateDestinationsOfNodeGroupedByWithBlock]
//   - [DvtVMUGraphEnumerator.EnumerateDestinationsOfNodesGroupedByWithBlock]
//   - [DvtVMUGraphEnumerator.EnumerateEdgesOfNodeWithBlock]
//   - [DvtVMUGraphStackLogReader.EnumerateMSLRecordsAndPayloads]
//   - [DvtVMUGraphStackLogReader.EnumerateUniquingTable]
//   - [DvtVMUGraphStackLogReader.StreamFullStackLogsToBlock]
//   - [DvtVMUGroupBy.EnumerateGroupsWithBlock]
//   - [DvtVMUGroupByNode.EnumerateGroupsWithBlock]
//   - [DvtVMUGroupType.EnumerateGroupsWithBlock]
//   - [DvtVMUHeapAndVMAggregator.EnumerateBinaryCountDataSortedByWithBlock]
//   - [DvtVMUHeapAndVMAggregator.EnumerateHeapAndVMSortedByWithBlock]
//   - [DvtVMUInverseDepthGraphEnumerator.EnumerateEdgesOfNodeWithBlock]
//   - [DvtVMUKernelCoreMemoryScanner.EnumerateMarkedObjectsWithBlock]
//   - [DvtVMUKernelCoreMemoryScanner.EnumerateNodesWithBlock]
//   - [DvtVMUKernelCoreMemoryScanner.EnumerateObjectsWithBlock]
//   - [DvtVMUKernelCoreMemoryScanner.EnumerateReferencesWithBlock]
//   - [DvtVMUKernelCoreMemoryScanner.EnumerateRegionsWithBlock]
//   - [DvtVMUKernelCoreMemoryScanner.ScanNodesWithReferenceRecorder]
//   - [DvtVMUKernelCoreMemoryScanner.SetNodeScanningLogger]
//   - [DvtVMUKernelCoreMemoryScanner.SetReferenceScanningLogger]
//   - [DvtVMUKernelCoreMemoryScanner.WithContentForNodeBlock]
//   - [DvtVMUKernelCoreMemoryScanner._callRemoteMallocEnumeratorsBlock]
//   - [DvtVMUKernelCoreMemoryScanner._removeFalsePositiveLeakedVMregionsFromNodesNodeCountRecorder]
//   - [DvtVMUKernelCoreMemoryScanner._withMemoryReaderBlock]
//   - [DvtVMUKernelCoreMemoryScanner._withOrderedNodeMapper]
//   - [DvtVMUMallocZoneAggregate.EnumerateAllocationSizesWithBlock]
//   - [DvtVMUMallocZoneAggregate.EnumerateBinaryCountDataSortedByWithBlock]
//   - [DvtVMUMallocZoneAggregate.EnumerateHeapAndVMSortedByWithBlock]
//   - [DvtVMUMutableClassInfo.AddComplexActionWithEvaluator]
//   - [DvtVMUMutableClassInfo.AddVariantForFieldWithEvaluator]
//   - [DvtVMUMutableClassInfo.AddVariantRecursivelyForFieldAtOffsetWithEvaluator]
//   - [DvtVMUMutableClassInfo.MutateTypeFieldsRecursivelyWithBlock]
//   - [DvtVMUMutableClassInfo.MutateTypeFieldsWithBlock]
//   - [DvtVMUMutableClassInfo.SetVariantScanTypeWithEvaluator]
//   - [DvtVMUMutableFieldInfo.MutateTypeFieldsRecursivelyWithBlockParentOffset]
//   - [DvtVMUNodeGroup.EnumerateNodesWithBlock]
//   - [DvtVMUNodeToStringMap.EnumerateHexAddressesInStrings]
//   - [DvtVMUObjectGraph.EnumerateMarkedObjectsWithBlock]
//   - [DvtVMUObjectGraph.EnumerateObjectsContainedInCollectionWithBlock]
//   - [DvtVMUObjectGraph.EnumerateObjectsOfGroupNodeWithBlock]
//   - [DvtVMUObjectGraph.EnumerateObjectsWithBlock]
//   - [DvtVMUObjectGraph.EnumerateReferencesOfNodeWithBlock]
//   - [DvtVMUObjectGraph.EnumerateReferencesWithBlock]
//   - [DvtVMUObjectGraph.InitWithNodeCountNodeProvider]
//   - [DvtVMUObjectGraph.StronglyConnectedComponentSearchWithRecorder]
//   - [DvtVMUObjectIdentifier.EnumerateAllClassInfosWithBlock]
//   - [DvtVMUObjectIdentifier.EnumerateRealizedClassInfosWithBlock]
//   - [DvtVMUObjectIdentifier.LabelForMallocBlockUsingHandlerBlock]
//   - [DvtVMUOptionParser.ParseArgumentsArrayWithBlock]
//   - [DvtVMUOptionParser.ParseArgumentsWithBlock]
//   - [DvtVMUOptionParser.RegisterOptionWithLongNameShortNameArgumentKindArgumentNameOptionDescriptionFlagsHandler]
//   - [DvtVMUOptionParser.RegisterOptionWithLongNameShortNameArgumentKindArgumentNameOptionDescriptionHandler]
//   - [DvtVMUProcessObjectGraph.EnumerateReferencesFromDataRegionAtGlobalSymbolWithBlock]
//   - [DvtVMUProcessObjectGraph.EnumerateRegionsWithBlock]
//   - [DvtVMUProcessObjectGraph.InitWithNodeCountNodeProvider]
//   - [DvtVMUProcessObjectGraph.WithContentForNodeBlock]
//   - [DvtVMURangeToStringMap.EnumerateHexAddressesInStrings]
//   - [DvtVMURangeToStringMap.EnumerateRanges]
//   - [DvtVMUScanOverlay.AddMetadataRefinementRule]
//   - [DvtVMUStackLogConsolidator.CallTreeWithOptionsNodeFilter]
//   - [DvtVMUStackLogConsolidator.StackIDsToNodesFilteredBy]
//   - [DvtVMUStackLogReaderBase.EnumerateMSLRecordsAndPayloads]
//   - [DvtVMUStackLogReaderBase.IdentifyNonObjectsUsingStackBacktracesClassInfoMapClassInfoSetterBlock]
//   - [DvtVMUTask.CreateSymbolicatorWithFlagsAndNotification]
//   - [DvtVMUTaskMemoryCache.EnumerateMemoryCache]
//   - [DvtVMUTaskMemoryCache.SetRegionInfoBlock]
//   - [DvtVMUTaskMemoryCache.WithBytesFromAddressSizeBlock]
//   - [DvtVMUTaskMemoryScanner.EnumerateMarkedObjectsWithBlock]
//   - [DvtVMUTaskMemoryScanner.EnumerateNodesWithBlock]
//   - [DvtVMUTaskMemoryScanner.EnumerateObjectsWithBlock]
//   - [DvtVMUTaskMemoryScanner.EnumerateReferencesWithBlock]
//   - [DvtVMUTaskMemoryScanner.EnumerateRegionsWithBlock]
//   - [DvtVMUTaskMemoryScanner.ScanNodesWithReferenceRecorder]
//   - [DvtVMUTaskMemoryScanner.SetNodeScanningLogger]
//   - [DvtVMUTaskMemoryScanner.SetReferenceScanningLogger]
//   - [DvtVMUTaskMemoryScanner.WithContentForNodeBlock]
//   - [DvtVMUTaskMemoryScanner._callRemoteMallocEnumeratorsErrorBlock]
//   - [DvtVMUTaskMemoryScanner._removeFalsePositiveLeakedVMregionsFromNodesNodeCountRecorder]
//   - [DvtVMUTaskMemoryScanner._withOrderedNodeMapper]
//   - [DvtVMUTaskMemoryScanner._withReaderBlockForHeapEnumeration]
//   - [DvtVMUTaskStackLogReader.EnumerateMSLRecordsAndPayloads]
//   - [DvtVMUVMRegionTracker.ConvertStackIDs]
func NewVoidBlock(handler VoidHandler) (objc.ID, func()) {
	if handler == nil {
		return 0, func() {}
	}
	block := objc.NewBlock(func(b objc.Block) {
		handler()
	})
	return objc.ID(block), func() { block.Release() }
}
