// Code generated from Apple documentation. DO NOT EDIT.

package symbolication

import (
	"unsafe"

	"github.com/tmc/apple/objc"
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
type VMUVMRegionBoolHandler = func(*VMUVMRegion, *bool)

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
		var result *VMUVMRegion
		if resultID != 0 {
			objc.Send[objc.ID](resultID, objc.Sel("retain"))
			v := VMUVMRegionFromID(resultID)
			result = &v
		}
		handler(result, extra0)
	})
	return objc.ID(block), func() { block.Release() }
}

// VoidHandler is the signature for a completion handler block.
//
// Used by:
//   - [VMUAnalyzerBase.FullAnalysisWithBlock]
//   - [VMUAutoreleasePoolsAnalyzer.IterateAutoreleasePoolsInThreadsGroupingByTypeShowVirtualSizeExtraReleasesCountWithBlock]
//   - [VMUAutoreleasePoolsAnalyzer.IterateThroughPoolsPerThreadWithBlock]
//   - [VMUClassInfo.EnumerateAllFieldsWithBlock]
//   - [VMUClassInfo.EnumerateClassHierarchyWithBlock]
//   - [VMUClassInfo.EnumerateScanningLocationsForSizeWithBlock]
//   - [VMUClassInfo.EnumerateSublayoutsForSizeWithBlock]
//   - [VMUClassInfo.EnumerateTypeFieldsWithBlock]
//   - [VMUClassInfo.IdentifyObjCClassStructureBlocksWithScannerAddressIdentifierBlock]
//   - [VMUClassInfo._addComplexActionWithEvaluator]
//   - [VMUClassInfo._addVariantActionWithEvaluator]
//   - [VMUClassInfo._identifyObjCClassStructureBlocksForIsaIsMetaclassWithScannerAddressIdentifierBlock]
//   - [VMUClassInfo._logDescriptionWithSuperclassesIndentationToLogger]
//   - [VMUClassInfoMap.EnumerateInfosWithBlock]
//   - [VMUDepthGraphEnumerator.EnumerateEdgesOfNodeWithBlock]
//   - [VMUDirectedGraph.BreadthFirstSearchNodeVisitBlockEdgeVisitBlock]
//   - [VMUDirectedGraph.DepthFirstSearchNodeVisitBlockEdgeVisitBlock]
//   - [VMUDirectedGraph.EncapsulateDataToWithSupplementalDataTagErrorDataGeneratorBlock]
//   - [VMUDirectedGraph.EnumerateEdgesOfNodeWithBlock]
//   - [VMUDirectedGraph.EnumerateEdgesWithBlock]
//   - [VMUDirectedGraph.EnumerateMembersOfGroupNodeWithBlock]
//   - [VMUDirectedGraph.EnumerateNodesWithBlock]
//   - [VMUDirectedGraph.ReverseEnumerateNodesWithBlock]
//   - [VMUDirectedGraph.WithEdgeMarkingMap]
//   - [VMUDirectedGraph.WithNodeMarkingMap]
//   - [VMUDirectedGraph._bfsCoreColorsVisitBlockExamineBlock]
//   - [VMUDirectedGraph._dfsCoreColorsVisitBlockExamineBlock]
//   - [VMUDirectedGraph._internalAccessRawEdgesWithBlock]
//   - [VMUDirectedGraph._internalEnumerateEdgesOfNodeWithBlock]
//   - [VMUDirectedGraph._removeEdges]
//   - [VMUDirectedGraph._searchMainLoopAction]
//   - [VMUDominatedByGraphEnumerator.EnumerateEdgesOfNodeWithBlock]
//   - [VMUDominatesGraphEnumerator.EnumerateEdgesOfNodeWithBlock]
//   - [VMUDominatorCallTreeCreator.BuildCallTreeWithNodeNameCallTreeParentNodeParentNodeNameParentNodeTypeReferenceRootNodeFilter]
//   - [VMUDominatorGraph.EnumerateDirectDomineesForNodeNameWithBlock]
//   - [VMUDominatorGraph.EnumerateDominatorRootsWithBlock]
//   - [VMUDominatorGraph.EnumerateDomineesForNodeNameWithBlock]
//   - [VMUDominatorGraph.FastDFSGraph]
//   - [VMUDuplicatesAnalyzer.FindStringDupsByStackStackLogReaderBlock]
//   - [VMUDuplicatesAnalyzer.FindStringDupsByStackStackLogReaderFieldBlock]
//   - [VMUDuplicatesAnalyzer.FindStringDupsInGraphSymbolicatorStackLogReaderBlock]
//   - [VMUDuplicatesAnalyzer.FindStringDupsInGraphSymbolicatorStackLogReaderFieldBlock]
//   - [VMUDuplicatesAnalyzer.FullAnalysisWithBlock]
//   - [VMUDuplicatesAnalyzer.SummaryWithGraphBlock]
//   - [VMUFlattenGraphEnumerator.EnumerateEdgesOfNodeWithBlock]
//   - [VMUGraphEnumerator.EnumerateDestinationsOfGroupGroupedByWithBlock]
//   - [VMUGraphEnumerator.EnumerateDestinationsOfNodeGroupedByWithBlock]
//   - [VMUGraphEnumerator.EnumerateDestinationsOfNodesGroupedByWithBlock]
//   - [VMUGraphEnumerator.EnumerateEdgesOfNodeWithBlock]
//   - [VMUGraphStackLogReader.EnumerateMSLRecordsAndPayloads]
//   - [VMUGraphStackLogReader.EnumerateUniquingTable]
//   - [VMUGraphStackLogReader.StreamFullStackLogsToBlock]
//   - [VMUGroupBy.EnumerateGroupsWithBlock]
//   - [VMUGroupByNode.EnumerateGroupsWithBlock]
//   - [VMUGroupType.EnumerateGroupsWithBlock]
//   - [VMUHeapAndVMAggregator.EnumerateBinaryCountDataSortedByWithBlock]
//   - [VMUHeapAndVMAggregator.EnumerateHeapAndVMSortedByWithBlock]
//   - [VMUInverseDepthGraphEnumerator.EnumerateEdgesOfNodeWithBlock]
//   - [VMUKernelCoreMemoryScanner.EnumerateMarkedObjectsWithBlock]
//   - [VMUKernelCoreMemoryScanner.EnumerateNodesWithBlock]
//   - [VMUKernelCoreMemoryScanner.EnumerateObjectsWithBlock]
//   - [VMUKernelCoreMemoryScanner.EnumerateReferencesWithBlock]
//   - [VMUKernelCoreMemoryScanner.EnumerateRegionsWithBlock]
//   - [VMUKernelCoreMemoryScanner.ScanNodesWithReferenceRecorder]
//   - [VMUKernelCoreMemoryScanner.SetNodeScanningLogger]
//   - [VMUKernelCoreMemoryScanner.SetReferenceScanningLogger]
//   - [VMUKernelCoreMemoryScanner.WithContentForNodeBlock]
//   - [VMUKernelCoreMemoryScanner._callRemoteMallocEnumeratorsBlock]
//   - [VMUKernelCoreMemoryScanner._removeFalsePositiveLeakedVMregionsFromNodesNodeCountRecorder]
//   - [VMUKernelCoreMemoryScanner._withMemoryReaderBlock]
//   - [VMUKernelCoreMemoryScanner._withOrderedNodeMapper]
//   - [VMUMallocZoneAggregate.EnumerateAllocationSizesWithBlock]
//   - [VMUMallocZoneAggregate.EnumerateBinaryCountDataSortedByWithBlock]
//   - [VMUMallocZoneAggregate.EnumerateHeapAndVMSortedByWithBlock]
//   - [VMUMutableClassInfo.AddComplexActionWithEvaluator]
//   - [VMUMutableClassInfo.AddVariantForFieldWithEvaluator]
//   - [VMUMutableClassInfo.AddVariantRecursivelyForFieldAtOffsetWithEvaluator]
//   - [VMUMutableClassInfo.MutateTypeFieldsRecursivelyWithBlock]
//   - [VMUMutableClassInfo.MutateTypeFieldsWithBlock]
//   - [VMUMutableClassInfo.SetVariantScanTypeWithEvaluator]
//   - [VMUMutableFieldInfo.MutateTypeFieldsRecursivelyWithBlockParentOffset]
//   - [VMUNodeGroup.EnumerateNodesWithBlock]
//   - [VMUNodeToStringMap.EnumerateHexAddressesInStrings]
//   - [VMUObjectGraph.EnumerateMarkedObjectsWithBlock]
//   - [VMUObjectGraph.EnumerateObjectsContainedInCollectionWithBlock]
//   - [VMUObjectGraph.EnumerateObjectsOfGroupNodeWithBlock]
//   - [VMUObjectGraph.EnumerateObjectsWithBlock]
//   - [VMUObjectGraph.EnumerateReferencesOfNodeWithBlock]
//   - [VMUObjectGraph.EnumerateReferencesWithBlock]
//   - [VMUObjectGraph.InitWithNodeCountNodeProvider]
//   - [VMUObjectGraph.StronglyConnectedComponentSearchWithRecorder]
//   - [VMUObjectIdentifier.EnumerateAllClassInfosWithBlock]
//   - [VMUObjectIdentifier.EnumerateRealizedClassInfosWithBlock]
//   - [VMUObjectIdentifier.LabelForMallocBlockUsingHandlerBlock]
//   - [VMUOptionParser.ParseArgumentsArrayWithBlock]
//   - [VMUOptionParser.ParseArgumentsWithBlock]
//   - [VMUOptionParser.RegisterOptionWithLongNameShortNameArgumentKindArgumentNameOptionDescriptionFlagsHandler]
//   - [VMUOptionParser.RegisterOptionWithLongNameShortNameArgumentKindArgumentNameOptionDescriptionHandler]
//   - [VMUProcessObjectGraph.EnumerateReferencesFromDataRegionAtGlobalSymbolWithBlock]
//   - [VMUProcessObjectGraph.EnumerateRegionsWithBlock]
//   - [VMUProcessObjectGraph.InitWithNodeCountNodeProvider]
//   - [VMUProcessObjectGraph.WithContentForNodeBlock]
//   - [VMURangeToStringMap.EnumerateHexAddressesInStrings]
//   - [VMURangeToStringMap.EnumerateRanges]
//   - [VMUScanOverlay.AddMetadataRefinementRule]
//   - [VMUStackLogConsolidator.CallTreeWithOptionsNodeFilter]
//   - [VMUStackLogConsolidator.StackIDsToNodesFilteredBy]
//   - [VMUStackLogReaderBase.EnumerateMSLRecordsAndPayloads]
//   - [VMUStackLogReaderBase.IdentifyNonObjectsUsingStackBacktracesClassInfoMapClassInfoSetterBlock]
//   - [VMUTask.CreateSymbolicatorWithFlagsAndNotification]
//   - [VMUTaskMemoryCache.EnumerateMemoryCache]
//   - [VMUTaskMemoryCache.SetRegionInfoBlock]
//   - [VMUTaskMemoryCache.WithBytesFromAddressSizeBlock]
//   - [VMUTaskMemoryScanner.EnumerateMarkedObjectsWithBlock]
//   - [VMUTaskMemoryScanner.EnumerateNodesWithBlock]
//   - [VMUTaskMemoryScanner.EnumerateObjectsWithBlock]
//   - [VMUTaskMemoryScanner.EnumerateReferencesWithBlock]
//   - [VMUTaskMemoryScanner.EnumerateRegionsWithBlock]
//   - [VMUTaskMemoryScanner.ScanNodesWithReferenceRecorder]
//   - [VMUTaskMemoryScanner.SetNodeScanningLogger]
//   - [VMUTaskMemoryScanner.SetReferenceScanningLogger]
//   - [VMUTaskMemoryScanner.WithContentForNodeBlock]
//   - [VMUTaskMemoryScanner._callRemoteMallocEnumeratorsErrorBlock]
//   - [VMUTaskMemoryScanner._removeFalsePositiveLeakedVMregionsFromNodesNodeCountRecorder]
//   - [VMUTaskMemoryScanner._withOrderedNodeMapper]
//   - [VMUTaskMemoryScanner._withReaderBlockForHeapEnumeration]
//   - [VMUTaskStackLogReader.EnumerateMSLRecordsAndPayloads]
//   - [VMUVMRegionTracker.ConvertStackIDs]
type VoidHandler = func()

// NewVoidBlock wraps a Go [VoidHandler] as an Objective-C block.
// The caller must defer the returned cleanup function.
//
// Used by:
//   - [VMUAnalyzerBase.FullAnalysisWithBlock]
//   - [VMUAutoreleasePoolsAnalyzer.IterateAutoreleasePoolsInThreadsGroupingByTypeShowVirtualSizeExtraReleasesCountWithBlock]
//   - [VMUAutoreleasePoolsAnalyzer.IterateThroughPoolsPerThreadWithBlock]
//   - [VMUClassInfo.EnumerateAllFieldsWithBlock]
//   - [VMUClassInfo.EnumerateClassHierarchyWithBlock]
//   - [VMUClassInfo.EnumerateScanningLocationsForSizeWithBlock]
//   - [VMUClassInfo.EnumerateSublayoutsForSizeWithBlock]
//   - [VMUClassInfo.EnumerateTypeFieldsWithBlock]
//   - [VMUClassInfo.IdentifyObjCClassStructureBlocksWithScannerAddressIdentifierBlock]
//   - [VMUClassInfo._addComplexActionWithEvaluator]
//   - [VMUClassInfo._addVariantActionWithEvaluator]
//   - [VMUClassInfo._identifyObjCClassStructureBlocksForIsaIsMetaclassWithScannerAddressIdentifierBlock]
//   - [VMUClassInfo._logDescriptionWithSuperclassesIndentationToLogger]
//   - [VMUClassInfoMap.EnumerateInfosWithBlock]
//   - [VMUDepthGraphEnumerator.EnumerateEdgesOfNodeWithBlock]
//   - [VMUDirectedGraph.BreadthFirstSearchNodeVisitBlockEdgeVisitBlock]
//   - [VMUDirectedGraph.DepthFirstSearchNodeVisitBlockEdgeVisitBlock]
//   - [VMUDirectedGraph.EncapsulateDataToWithSupplementalDataTagErrorDataGeneratorBlock]
//   - [VMUDirectedGraph.EnumerateEdgesOfNodeWithBlock]
//   - [VMUDirectedGraph.EnumerateEdgesWithBlock]
//   - [VMUDirectedGraph.EnumerateMembersOfGroupNodeWithBlock]
//   - [VMUDirectedGraph.EnumerateNodesWithBlock]
//   - [VMUDirectedGraph.ReverseEnumerateNodesWithBlock]
//   - [VMUDirectedGraph.WithEdgeMarkingMap]
//   - [VMUDirectedGraph.WithNodeMarkingMap]
//   - [VMUDirectedGraph._bfsCoreColorsVisitBlockExamineBlock]
//   - [VMUDirectedGraph._dfsCoreColorsVisitBlockExamineBlock]
//   - [VMUDirectedGraph._internalAccessRawEdgesWithBlock]
//   - [VMUDirectedGraph._internalEnumerateEdgesOfNodeWithBlock]
//   - [VMUDirectedGraph._removeEdges]
//   - [VMUDirectedGraph._searchMainLoopAction]
//   - [VMUDominatedByGraphEnumerator.EnumerateEdgesOfNodeWithBlock]
//   - [VMUDominatesGraphEnumerator.EnumerateEdgesOfNodeWithBlock]
//   - [VMUDominatorCallTreeCreator.BuildCallTreeWithNodeNameCallTreeParentNodeParentNodeNameParentNodeTypeReferenceRootNodeFilter]
//   - [VMUDominatorGraph.EnumerateDirectDomineesForNodeNameWithBlock]
//   - [VMUDominatorGraph.EnumerateDominatorRootsWithBlock]
//   - [VMUDominatorGraph.EnumerateDomineesForNodeNameWithBlock]
//   - [VMUDominatorGraph.FastDFSGraph]
//   - [VMUDuplicatesAnalyzer.FindStringDupsByStackStackLogReaderBlock]
//   - [VMUDuplicatesAnalyzer.FindStringDupsByStackStackLogReaderFieldBlock]
//   - [VMUDuplicatesAnalyzer.FindStringDupsInGraphSymbolicatorStackLogReaderBlock]
//   - [VMUDuplicatesAnalyzer.FindStringDupsInGraphSymbolicatorStackLogReaderFieldBlock]
//   - [VMUDuplicatesAnalyzer.FullAnalysisWithBlock]
//   - [VMUDuplicatesAnalyzer.SummaryWithGraphBlock]
//   - [VMUFlattenGraphEnumerator.EnumerateEdgesOfNodeWithBlock]
//   - [VMUGraphEnumerator.EnumerateDestinationsOfGroupGroupedByWithBlock]
//   - [VMUGraphEnumerator.EnumerateDestinationsOfNodeGroupedByWithBlock]
//   - [VMUGraphEnumerator.EnumerateDestinationsOfNodesGroupedByWithBlock]
//   - [VMUGraphEnumerator.EnumerateEdgesOfNodeWithBlock]
//   - [VMUGraphStackLogReader.EnumerateMSLRecordsAndPayloads]
//   - [VMUGraphStackLogReader.EnumerateUniquingTable]
//   - [VMUGraphStackLogReader.StreamFullStackLogsToBlock]
//   - [VMUGroupBy.EnumerateGroupsWithBlock]
//   - [VMUGroupByNode.EnumerateGroupsWithBlock]
//   - [VMUGroupType.EnumerateGroupsWithBlock]
//   - [VMUHeapAndVMAggregator.EnumerateBinaryCountDataSortedByWithBlock]
//   - [VMUHeapAndVMAggregator.EnumerateHeapAndVMSortedByWithBlock]
//   - [VMUInverseDepthGraphEnumerator.EnumerateEdgesOfNodeWithBlock]
//   - [VMUKernelCoreMemoryScanner.EnumerateMarkedObjectsWithBlock]
//   - [VMUKernelCoreMemoryScanner.EnumerateNodesWithBlock]
//   - [VMUKernelCoreMemoryScanner.EnumerateObjectsWithBlock]
//   - [VMUKernelCoreMemoryScanner.EnumerateReferencesWithBlock]
//   - [VMUKernelCoreMemoryScanner.EnumerateRegionsWithBlock]
//   - [VMUKernelCoreMemoryScanner.ScanNodesWithReferenceRecorder]
//   - [VMUKernelCoreMemoryScanner.SetNodeScanningLogger]
//   - [VMUKernelCoreMemoryScanner.SetReferenceScanningLogger]
//   - [VMUKernelCoreMemoryScanner.WithContentForNodeBlock]
//   - [VMUKernelCoreMemoryScanner._callRemoteMallocEnumeratorsBlock]
//   - [VMUKernelCoreMemoryScanner._removeFalsePositiveLeakedVMregionsFromNodesNodeCountRecorder]
//   - [VMUKernelCoreMemoryScanner._withMemoryReaderBlock]
//   - [VMUKernelCoreMemoryScanner._withOrderedNodeMapper]
//   - [VMUMallocZoneAggregate.EnumerateAllocationSizesWithBlock]
//   - [VMUMallocZoneAggregate.EnumerateBinaryCountDataSortedByWithBlock]
//   - [VMUMallocZoneAggregate.EnumerateHeapAndVMSortedByWithBlock]
//   - [VMUMutableClassInfo.AddComplexActionWithEvaluator]
//   - [VMUMutableClassInfo.AddVariantForFieldWithEvaluator]
//   - [VMUMutableClassInfo.AddVariantRecursivelyForFieldAtOffsetWithEvaluator]
//   - [VMUMutableClassInfo.MutateTypeFieldsRecursivelyWithBlock]
//   - [VMUMutableClassInfo.MutateTypeFieldsWithBlock]
//   - [VMUMutableClassInfo.SetVariantScanTypeWithEvaluator]
//   - [VMUMutableFieldInfo.MutateTypeFieldsRecursivelyWithBlockParentOffset]
//   - [VMUNodeGroup.EnumerateNodesWithBlock]
//   - [VMUNodeToStringMap.EnumerateHexAddressesInStrings]
//   - [VMUObjectGraph.EnumerateMarkedObjectsWithBlock]
//   - [VMUObjectGraph.EnumerateObjectsContainedInCollectionWithBlock]
//   - [VMUObjectGraph.EnumerateObjectsOfGroupNodeWithBlock]
//   - [VMUObjectGraph.EnumerateObjectsWithBlock]
//   - [VMUObjectGraph.EnumerateReferencesOfNodeWithBlock]
//   - [VMUObjectGraph.EnumerateReferencesWithBlock]
//   - [VMUObjectGraph.InitWithNodeCountNodeProvider]
//   - [VMUObjectGraph.StronglyConnectedComponentSearchWithRecorder]
//   - [VMUObjectIdentifier.EnumerateAllClassInfosWithBlock]
//   - [VMUObjectIdentifier.EnumerateRealizedClassInfosWithBlock]
//   - [VMUObjectIdentifier.LabelForMallocBlockUsingHandlerBlock]
//   - [VMUOptionParser.ParseArgumentsArrayWithBlock]
//   - [VMUOptionParser.ParseArgumentsWithBlock]
//   - [VMUOptionParser.RegisterOptionWithLongNameShortNameArgumentKindArgumentNameOptionDescriptionFlagsHandler]
//   - [VMUOptionParser.RegisterOptionWithLongNameShortNameArgumentKindArgumentNameOptionDescriptionHandler]
//   - [VMUProcessObjectGraph.EnumerateReferencesFromDataRegionAtGlobalSymbolWithBlock]
//   - [VMUProcessObjectGraph.EnumerateRegionsWithBlock]
//   - [VMUProcessObjectGraph.InitWithNodeCountNodeProvider]
//   - [VMUProcessObjectGraph.WithContentForNodeBlock]
//   - [VMURangeToStringMap.EnumerateHexAddressesInStrings]
//   - [VMURangeToStringMap.EnumerateRanges]
//   - [VMUScanOverlay.AddMetadataRefinementRule]
//   - [VMUStackLogConsolidator.CallTreeWithOptionsNodeFilter]
//   - [VMUStackLogConsolidator.StackIDsToNodesFilteredBy]
//   - [VMUStackLogReaderBase.EnumerateMSLRecordsAndPayloads]
//   - [VMUStackLogReaderBase.IdentifyNonObjectsUsingStackBacktracesClassInfoMapClassInfoSetterBlock]
//   - [VMUTask.CreateSymbolicatorWithFlagsAndNotification]
//   - [VMUTaskMemoryCache.EnumerateMemoryCache]
//   - [VMUTaskMemoryCache.SetRegionInfoBlock]
//   - [VMUTaskMemoryCache.WithBytesFromAddressSizeBlock]
//   - [VMUTaskMemoryScanner.EnumerateMarkedObjectsWithBlock]
//   - [VMUTaskMemoryScanner.EnumerateNodesWithBlock]
//   - [VMUTaskMemoryScanner.EnumerateObjectsWithBlock]
//   - [VMUTaskMemoryScanner.EnumerateReferencesWithBlock]
//   - [VMUTaskMemoryScanner.EnumerateRegionsWithBlock]
//   - [VMUTaskMemoryScanner.ScanNodesWithReferenceRecorder]
//   - [VMUTaskMemoryScanner.SetNodeScanningLogger]
//   - [VMUTaskMemoryScanner.SetReferenceScanningLogger]
//   - [VMUTaskMemoryScanner.WithContentForNodeBlock]
//   - [VMUTaskMemoryScanner._callRemoteMallocEnumeratorsErrorBlock]
//   - [VMUTaskMemoryScanner._removeFalsePositiveLeakedVMregionsFromNodesNodeCountRecorder]
//   - [VMUTaskMemoryScanner._withOrderedNodeMapper]
//   - [VMUTaskMemoryScanner._withReaderBlockForHeapEnumeration]
//   - [VMUTaskStackLogReader.EnumerateMSLRecordsAndPayloads]
//   - [VMUVMRegionTracker.ConvertStackIDs]
func NewVoidBlock(handler VoidHandler) (objc.ID, func()) {
	if handler == nil {
		return 0, func() {}
	}
	block := objc.NewBlock(func(b objc.Block) {
		handler()
	})
	return objc.ID(block), func() { block.Release() }
}
