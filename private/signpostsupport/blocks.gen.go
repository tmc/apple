// Code generated from Apple documentation. DO NOT EDIT.

package signpostsupport

import (
	"github.com/tmc/apple/objc"
)

// VoidHandler is the signature for a completion handler block.
//
// Used by:
//   - [SRReportedStateAggregationManager.InitWithCreationBlock]
//   - [SSCAMetalLayerClientSessionAccumulator.SetLayerStatsProcessingBlockWithClientSession]
//   - [SSCAMetalLayerClientSessionAccumulator.SetLayerStatsProcessingBlock]
//   - [SSCAMetalLayerClientSessionAccumulator.SetResourceUsageStatsProcessingBlockWithClientSession]
//   - [SSCAMetalLayerClientSessionAccumulator.SetResourceUsageStatsProcessingBlock]
//   - [SSPeriodicSystemMetricsReader.SetHighCadenceSystemMetricsBlock]
//   - [SSPeriodicSystemMetricsReader.SetMalformedHighCadenceBlock]
//   - [SSPeriodicSystemMetricsReader.SetMalformedMediumCadenceBlock]
//   - [SSPeriodicSystemMetricsReader.SetMediumCadenceSystemMetricsBlock]
//   - [SSReportedStateProcessor.InitWithTransitionBlockVolatileUpdateBlockRateLimitStartBlockRateLimitEndBlockStateHeartbeatBlockMonitorHeartbeatsErrorOut]
//   - [SSReportedStateProcessor.SetRateLimitWindowEndBlock]
//   - [SSReportedStateProcessor.SetRateLimitWindowStartBlock]
//   - [SignpostCAInstrumentationProcessor.SetClientDrawableIntervalBlock]
//   - [SignpostCAInstrumentationProcessor.SetCommitIntervalBlock]
//   - [SignpostCAInstrumentationProcessor.SetContextInfoBlock]
//   - [SignpostCAInstrumentationProcessor.SetFrameLatencyBlock]
//   - [SignpostCAInstrumentationProcessor.SetFrameLifetimeBlock]
//   - [SignpostCAInstrumentationProcessor.SetGpuBlock]
//   - [SignpostCAInstrumentationProcessor.SetHidLatencyBlock]
//   - [SignpostCAInstrumentationProcessor.SetImageQueueSampleEventBlock]
//   - [SignpostCAInstrumentationProcessor.SetRenderBlock]
//   - [SignpostCAInstrumentationProcessor.SetTransactionLifetimeBlock]
//   - [SignpostCAInstrumentationProcessor.SetUpdateIntervalBlock]
//   - [SignpostCAProcessStallAggregation._iterateTypeStatsWithBlock]
//   - [SignpostIntervalBuilder.RunSynchronized]
//   - [SignpostSupportObjectExtractor.SetAnimationIntervalCompletionProcessingBlock]
//   - [SignpostSupportObjectExtractor.SetBeginEventProcessingBlock]
//   - [SignpostSupportObjectExtractor.SetDeviceRebootProcessingBlock]
//   - [SignpostSupportObjectExtractor.SetEmitEventProcessingBlock]
//   - [SignpostSupportObjectExtractor.SetEndEventProcessingBlock]
//   - [SignpostSupportObjectExtractor.SetIntervalCompletionProcessingBlock]
//   - [SignpostSupportObjectExtractor.SetIntervalReconstructionProcessingBlock]
//   - [SignpostSupportObjectExtractor.SetLogMessageProcessingBlock]
//   - [SignpostSupportObjectExtractor.SetProcessingCompletionBlock]
//   - [SignpostSupportObjectExtractor.SetRateLimitWindowEndBlock]
//   - [SignpostSupportObjectExtractor.SetRateLimitWindowStartBlock]
//   - [SignpostSupportObjectExtractor.SetRepeatedBeginEventProcessingBlock]
//   - [SignpostSupportObjectExtractor.SetStateHeartbeatBlock]
//   - [SignpostSupportObjectExtractor.SetStateTransitionBlock]
//   - [SignpostSupportObjectExtractor.SetTimedOutBeginEventProcessingBlock]
//   - [SignpostSupportObjectExtractor.SetUnmatchedEndEventProcessingBlock]
//   - [SignpostSupportObjectExtractor.SetVolatileUpdateBlock]
//   - [SignpostSupportObjectExtractor.Set_intervalEndHandler]
//   - [SignpostSupportObjectExtractor.Set_stopProcessingBlock]
//   - [SignpostSupportObjectFilter.InitWithFilterBlock]
//   - [SignpostSupportSerializabledObjectCollection.EnumerateSignpostSupportObjectsInSerializedCollectionProcessingBlockErrorOut]
//   - [SignpostSupportSerializabledObjectCollection._enumerateSignpostObjectsInDeserializedCollectionDictionaryProcessingBlockErrorOut]
type VoidHandler = func()

// NewVoidBlock wraps a Go [VoidHandler] as an Objective-C block.
// The caller must defer the returned cleanup function.
//
// Used by:
//   - [SRReportedStateAggregationManager.InitWithCreationBlock]
//   - [SSCAMetalLayerClientSessionAccumulator.SetLayerStatsProcessingBlockWithClientSession]
//   - [SSCAMetalLayerClientSessionAccumulator.SetLayerStatsProcessingBlock]
//   - [SSCAMetalLayerClientSessionAccumulator.SetResourceUsageStatsProcessingBlockWithClientSession]
//   - [SSCAMetalLayerClientSessionAccumulator.SetResourceUsageStatsProcessingBlock]
//   - [SSPeriodicSystemMetricsReader.SetHighCadenceSystemMetricsBlock]
//   - [SSPeriodicSystemMetricsReader.SetMalformedHighCadenceBlock]
//   - [SSPeriodicSystemMetricsReader.SetMalformedMediumCadenceBlock]
//   - [SSPeriodicSystemMetricsReader.SetMediumCadenceSystemMetricsBlock]
//   - [SSReportedStateProcessor.InitWithTransitionBlockVolatileUpdateBlockRateLimitStartBlockRateLimitEndBlockStateHeartbeatBlockMonitorHeartbeatsErrorOut]
//   - [SSReportedStateProcessor.SetRateLimitWindowEndBlock]
//   - [SSReportedStateProcessor.SetRateLimitWindowStartBlock]
//   - [SignpostCAInstrumentationProcessor.SetClientDrawableIntervalBlock]
//   - [SignpostCAInstrumentationProcessor.SetCommitIntervalBlock]
//   - [SignpostCAInstrumentationProcessor.SetContextInfoBlock]
//   - [SignpostCAInstrumentationProcessor.SetFrameLatencyBlock]
//   - [SignpostCAInstrumentationProcessor.SetFrameLifetimeBlock]
//   - [SignpostCAInstrumentationProcessor.SetGpuBlock]
//   - [SignpostCAInstrumentationProcessor.SetHidLatencyBlock]
//   - [SignpostCAInstrumentationProcessor.SetImageQueueSampleEventBlock]
//   - [SignpostCAInstrumentationProcessor.SetRenderBlock]
//   - [SignpostCAInstrumentationProcessor.SetTransactionLifetimeBlock]
//   - [SignpostCAInstrumentationProcessor.SetUpdateIntervalBlock]
//   - [SignpostCAProcessStallAggregation._iterateTypeStatsWithBlock]
//   - [SignpostIntervalBuilder.RunSynchronized]
//   - [SignpostSupportObjectExtractor.SetAnimationIntervalCompletionProcessingBlock]
//   - [SignpostSupportObjectExtractor.SetBeginEventProcessingBlock]
//   - [SignpostSupportObjectExtractor.SetDeviceRebootProcessingBlock]
//   - [SignpostSupportObjectExtractor.SetEmitEventProcessingBlock]
//   - [SignpostSupportObjectExtractor.SetEndEventProcessingBlock]
//   - [SignpostSupportObjectExtractor.SetIntervalCompletionProcessingBlock]
//   - [SignpostSupportObjectExtractor.SetIntervalReconstructionProcessingBlock]
//   - [SignpostSupportObjectExtractor.SetLogMessageProcessingBlock]
//   - [SignpostSupportObjectExtractor.SetProcessingCompletionBlock]
//   - [SignpostSupportObjectExtractor.SetRateLimitWindowEndBlock]
//   - [SignpostSupportObjectExtractor.SetRateLimitWindowStartBlock]
//   - [SignpostSupportObjectExtractor.SetRepeatedBeginEventProcessingBlock]
//   - [SignpostSupportObjectExtractor.SetStateHeartbeatBlock]
//   - [SignpostSupportObjectExtractor.SetStateTransitionBlock]
//   - [SignpostSupportObjectExtractor.SetTimedOutBeginEventProcessingBlock]
//   - [SignpostSupportObjectExtractor.SetUnmatchedEndEventProcessingBlock]
//   - [SignpostSupportObjectExtractor.SetVolatileUpdateBlock]
//   - [SignpostSupportObjectExtractor.Set_intervalEndHandler]
//   - [SignpostSupportObjectExtractor.Set_stopProcessingBlock]
//   - [SignpostSupportObjectFilter.InitWithFilterBlock]
//   - [SignpostSupportSerializabledObjectCollection.EnumerateSignpostSupportObjectsInSerializedCollectionProcessingBlockErrorOut]
//   - [SignpostSupportSerializabledObjectCollection._enumerateSignpostObjectsInDeserializedCollectionDictionaryProcessingBlockErrorOut]
func NewVoidBlock(handler VoidHandler) (objc.ID, func()) {
	if handler == nil {
		return 0, func() {}
	}
	block := objc.NewBlock(func(b objc.Block) {
		handler()
	})
	return objc.ID(block), func() { block.Release() }
}
