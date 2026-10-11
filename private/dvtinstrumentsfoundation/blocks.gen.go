// Code generated from Apple documentation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
)

// BoolHandler handles completion with a primitive value.
//
// Used by:
//   - [GCDAsyncSocketDelegate.SocketDidReceiveTrustCompletionHandler]
type BoolHandler = func(bool)

// NewBoolBlock wraps a Go [BoolHandler] as an Objective-C block.
// The caller must defer the returned cleanup function.
//
// Used by:
//   - [GCDAsyncSocketDelegate.SocketDidReceiveTrustCompletionHandler]
func NewBoolBlock(handler BoolHandler) (objc.ID, func()) {
	if handler == nil {
		return 0, func() {}
	}
	block := objc.NewBlock(func(b objc.Block, primitiveVal bool) {
		handler(primitiveVal)
	})
	return objc.ID(block), func() { block.Release() }
}

// DTTapMemoBoolHandler is the signature for a completion handler block.
//
// Used by:
//   - [DTTapLocalDelegate.FetchDataForReasonBlock]
type DTTapMemoBoolHandler = func(*DTTapMemo, bool)

// NewDTTapMemoBoolBlock wraps a Go [DTTapMemoBoolHandler] as an Objective-C block.
// The caller must defer the returned cleanup function.
//
// Used by:
//   - [DTTapLocalDelegate.FetchDataForReasonBlock]
func NewDTTapMemoBoolBlock(handler DTTapMemoBoolHandler) (objc.ID, func()) {
	if handler == nil {
		return 0, func() {}
	}
	block := objc.NewBlock(func(b objc.Block, resultID objc.ID, extra0 bool) {
		var result *DTTapMemo
		if resultID != 0 {
			objc.Send[objc.ID](resultID, objc.Sel("retain"))
			v := DTTapMemoFromID(resultID)
			result = &v
		}
		handler(result, extra0)
	})
	return objc.ID(block), func() { block.Release() }
}

// ErrorHandler is the signature for a completion handler block.
//
// Used by:
//   - [GCFGameServicesClient.GameServicesRemoteCallCompletionHandler]
type ErrorHandler = func(error)

// NewErrorBlock wraps a Go [ErrorHandler] as an Objective-C block.
// The caller must defer the returned cleanup function.
//
// Used by:
//   - [GCFGameServicesClient.GameServicesRemoteCallCompletionHandler]
func NewErrorBlock(handler ErrorHandler) (objc.ID, func()) {
	if handler == nil {
		return 0, func() {}
	}
	block := objc.NewBlock(func(b objc.Block, errID objc.ID) {
		handler(foundation.SafeErrorFrom(errID))
	})
	objc.SetNSErrorBlockSignature(block)
	return objc.ID(block), func() { block.Release() }
}

// StringUint64Uint64Uint32Uint32Handler handles completion with primitive and object results.
//
// Used by:
//   - [DTGPUAGXCounterSourceProtocol.SampleAPS]
type StringUint64Uint64Uint32Uint32Handler = func(string, uint64, uint64, uint32, uint32)

// NewStringUint64Uint64Uint32Uint32Block wraps a Go [StringUint64Uint64Uint32Uint32Handler] as an Objective-C block.
// The caller must defer the returned cleanup function.
//
// Used by:
//   - [DTGPUAGXCounterSourceProtocol.SampleAPS]
func NewStringUint64Uint64Uint32Uint32Block(handler StringUint64Uint64Uint32Uint32Handler) (objc.ID, func()) {
	if handler == nil {
		return 0, func() {}
	}
	block := objc.NewBlock(func(b objc.Block, primitive string, extra0 uint64, extra1 uint64, extra2 uint32, extra3 uint32) {
		handler(primitive, extra0, extra1, extra2, extra3)
	})
	return objc.ID(block), func() { block.Release() }
}

// Uint64Uint64Uint64Uint64Uint32Uint32Handler handles completion with primitive and object results.
//
// Used by:
//   - [DTGPUAGXCounterSourceProtocol.SampleCountersCallback]
type Uint64Uint64Uint64Uint64Uint32Uint32Handler = func(*uint64, uint64, uint64, uint64, uint32, uint32)

// NewUint64Uint64Uint64Uint64Uint32Uint32Block wraps a Go [Uint64Uint64Uint64Uint64Uint32Uint32Handler] as an Objective-C block.
// The caller must defer the returned cleanup function.
//
// Used by:
//   - [DTGPUAGXCounterSourceProtocol.SampleCountersCallback]
func NewUint64Uint64Uint64Uint64Uint32Uint32Block(handler Uint64Uint64Uint64Uint64Uint32Uint32Handler) (objc.ID, func()) {
	if handler == nil {
		return 0, func() {}
	}
	block := objc.NewBlock(func(b objc.Block, primitive *uint64, extra0 uint64, extra1 uint64, extra2 uint64, extra3 uint32, extra4 uint32) {
		handler(primitive, extra0, extra1, extra2, extra3, extra4)
	})
	return objc.ID(block), func() { block.Release() }
}

// VoidHandler is the signature for a completion handler block.
//
// Used by:
//   - [DTActivityTraceTapConfig.SetMemoHandler]
//   - [DTActivityTraceTapConfig.SetProcessDetectionCallback]
//   - [DTActivityTraceTapLocalDelegate.FetchDataForReasonBlock]
//   - [DTActivityTraceTapLocalShuttle.SetProcessDetectionCallback]
//   - [DTAllocationsRecorder.SetBufferHandler]
//   - [DTAllocationsRecorder.SetEventHandler]
//   - [DTAllocationsRecorder.StartAttachingToTaskRecordedEventsMaskErrorHandler]
//   - [DTAssetHTTPRequestHandler.SetCompletion]
//   - [DTAssetProviderService.AssetProviderWithConnectionWorkingDirectoryCompletion]
//   - [DTAssetProviderService.BeginProvidingAssetsForApplicationOnChannelCompletion]
//   - [DTAssetProviderService.BeginProvidingAssetsForLocalApplicationConnectionCompletion]
//   - [DTAssetProviderService.BeginProvidingAssetsForRemoteApplicationWorkingDirectoryConnectionCompletion]
//   - [DTAssetProviderService.StartServerOnDeviceWithCompletion]
//   - [DTAssetProviderService.StartServingAssetsForAppWithPathWithCompletion]
//   - [DTCPRemoteCache.AccessFileKindDeviceFileTypeBlock]
//   - [DTConditionInducerService._requestAvailableConditionInducersWithCompletion]
//   - [DTConditionInducerService._requestDisableActiveConditionInducerWithCompletion]
//   - [DTConditionInducerService._requestDisableConditionInducerWithIdentifierCompletion]
//   - [DTConditionInducerService._requestEnableConditionInducerWithIdentifierProfileIdentifierCompletion]
//   - [DTGPUAGXCounterSource.SampleAPS]
//   - [DTGPUAGXCounterSource.SampleCountersCallback]
//   - [DTGPUAGXCounterSourceGroup.SampleAPS]
//   - [DTGPUAGXCounterSourceGroup.SampleCountersCallback]
//   - [DTGPUAPSCounterSource.SampleAPS]
//   - [DTGPUAPSCounterSource.SampleCountersCallback]
//   - [DTGPUCounterProfile.SampleAPS]
//   - [DTGPUCounterProfile.SampleCountersCallback]
//   - [DTGPUCounterProfileGPURawCounters.SampleCountersCallback]
//   - [DTGPUCounterProfileGPURawCountersAPS.SampleAPS]
//   - [DTGPUCounterProfileGPURawCountersAPS.SampleCountersCallback]
//   - [DTGPUCounterProfileGPUStats.SampleCountersCallback]
//   - [DTGPUDataSource.GetRemainingData]
//   - [DTKPCPUCounterAllocator.EnumerateAllocatedPMCs]
//   - [DTKPCPUCounterAllocator._enumerateAllocatedPMCsWithIndex]
//   - [DTKPKperfAggregator.SetCallback]
//   - [DTKTraceTapConfig.EnumerateTriggerConfigs]
//   - [DTKTraceTapConfig.SetSessionHandler]
//   - [DTKTraceTapConfig.SetStackshotHandler]
//   - [DTKTraceTapLocalDelegate.FetchDataForReasonBlock]
//   - [DTKTraceTapTriggerConfig.EnumerateActions]
//   - [DTKTraceTapTriggerConfig.EnumeratePIDsInFilter]
//   - [DTKTraceTapTriggerConfig.EnumerateThreadStatesToInclude]
//   - [DTLeaksService._internalRequestForPidMessageCompletion]
//   - [DTPosixSpawnProcessControlService.PosixSpawnWithPathEnvironmentArgumentsOptionsFileDescriptorHandler]
//   - [DTProcessorTraceTapConfig.SetTapHandler]
//   - [DTProcessorTraceTapLocalDelegate.FetchDataForReasonBlock]
//   - [DTStoreKitService.RemoveConfigurationDataForBundleIDConnectionCompletion]
//   - [DTStoreKitService.SyncConfigurationAssetDataFileNameForBundleIDConnectionCompletion]
//   - [DTStoreKitService.SyncConfigurationDataForBundleIDConnectionCompletion]
//   - [DTStoreKitService._sendMessageOnConnectionCompletion]
//   - [DTSysmonRecordEnumerator.EnumerateRecordsWithBlock]
//   - [DTSysmonTapConfig.SetSessionHandler]
//   - [DTSysmonTapLocalDelegate.FetchDataForReasonBlock]
//   - [DTSysmonTapRecordDecoder.EnumerateRecordsFromSampleBlock]
//   - [DTTapBulkDataReceiver.HandleBulkDataSizeDestructor]
//   - [DTTapConfig.SetRecordingInfoHandler]
//   - [DTTapConfig.SetRunningMetadataChangedHandler]
//   - [DTTapConfig.SetStatusHandler]
//   - [DTTapService.HandleBulkDataSizeDestructor]
//   - [DTXPCRegistration.SetOneshotHandler]
//   - [DTXPCServiceController.RegisterClientForXPCServiceEnvironmentArgumentsOptionsHandler]
//   - [DTXPCServiceController.RequestDebugLaunchOfDaemonWithSpecifierProgramPathEnvironmentArgumentsOptionsHandler]
//   - [DTXPCServiceController._matchRemove]
//   - [DTXPCServiceController._registryModifyIdentifierParentClientBlock]
//   - [DVTDeviceGlobalStatusIndicatorFactory.DeviceStatusIndicatorWithConfigurationStoppedByUserBlock]
//   - [DVTQueueBasedTimer.InitWithIntervalBlock]
//   - [DVTQueueBasedTimer.InitWithIntervalQosBlock]
//   - [DVTSecureSocketProxy.SetCleanupConnection]
//   - [DVTSecureSocketProxy.SetReceiveDataFromConnection]
//   - [DVTSecureSocketProxy.SetSendDataToConnection]
//   - [DVTStreamManager.CommitBufferSizeErrorDestructor]
//   - [DtGCDAsyncSocket.PerformBlock]
//   - [GCFGameServicesClient.SetDebugModeBundleIDReply]
//   - [RemoteBundleLoader.ScheduleLibraryLoadCallingArgumentsCallback]
//   - [XRExpiredPidCacheServiceProtected._performOnCache]
//   - [XRVMCoalescedRegion.SortSubregionsWithComparator]
type VoidHandler = func()

// NewVoidBlock wraps a Go [VoidHandler] as an Objective-C block.
// The caller must defer the returned cleanup function.
//
// Used by:
//   - [DTActivityTraceTapConfig.SetMemoHandler]
//   - [DTActivityTraceTapConfig.SetProcessDetectionCallback]
//   - [DTActivityTraceTapLocalDelegate.FetchDataForReasonBlock]
//   - [DTActivityTraceTapLocalShuttle.SetProcessDetectionCallback]
//   - [DTAllocationsRecorder.SetBufferHandler]
//   - [DTAllocationsRecorder.SetEventHandler]
//   - [DTAllocationsRecorder.StartAttachingToTaskRecordedEventsMaskErrorHandler]
//   - [DTAssetHTTPRequestHandler.SetCompletion]
//   - [DTAssetProviderService.AssetProviderWithConnectionWorkingDirectoryCompletion]
//   - [DTAssetProviderService.BeginProvidingAssetsForApplicationOnChannelCompletion]
//   - [DTAssetProviderService.BeginProvidingAssetsForLocalApplicationConnectionCompletion]
//   - [DTAssetProviderService.BeginProvidingAssetsForRemoteApplicationWorkingDirectoryConnectionCompletion]
//   - [DTAssetProviderService.StartServerOnDeviceWithCompletion]
//   - [DTAssetProviderService.StartServingAssetsForAppWithPathWithCompletion]
//   - [DTCPRemoteCache.AccessFileKindDeviceFileTypeBlock]
//   - [DTConditionInducerService._requestAvailableConditionInducersWithCompletion]
//   - [DTConditionInducerService._requestDisableActiveConditionInducerWithCompletion]
//   - [DTConditionInducerService._requestDisableConditionInducerWithIdentifierCompletion]
//   - [DTConditionInducerService._requestEnableConditionInducerWithIdentifierProfileIdentifierCompletion]
//   - [DTGPUAGXCounterSource.SampleAPS]
//   - [DTGPUAGXCounterSource.SampleCountersCallback]
//   - [DTGPUAGXCounterSourceGroup.SampleAPS]
//   - [DTGPUAGXCounterSourceGroup.SampleCountersCallback]
//   - [DTGPUAPSCounterSource.SampleAPS]
//   - [DTGPUAPSCounterSource.SampleCountersCallback]
//   - [DTGPUCounterProfile.SampleAPS]
//   - [DTGPUCounterProfile.SampleCountersCallback]
//   - [DTGPUCounterProfileGPURawCounters.SampleCountersCallback]
//   - [DTGPUCounterProfileGPURawCountersAPS.SampleAPS]
//   - [DTGPUCounterProfileGPURawCountersAPS.SampleCountersCallback]
//   - [DTGPUCounterProfileGPUStats.SampleCountersCallback]
//   - [DTGPUDataSource.GetRemainingData]
//   - [DTKPCPUCounterAllocator.EnumerateAllocatedPMCs]
//   - [DTKPCPUCounterAllocator._enumerateAllocatedPMCsWithIndex]
//   - [DTKPKperfAggregator.SetCallback]
//   - [DTKTraceTapConfig.EnumerateTriggerConfigs]
//   - [DTKTraceTapConfig.SetSessionHandler]
//   - [DTKTraceTapConfig.SetStackshotHandler]
//   - [DTKTraceTapLocalDelegate.FetchDataForReasonBlock]
//   - [DTKTraceTapTriggerConfig.EnumerateActions]
//   - [DTKTraceTapTriggerConfig.EnumeratePIDsInFilter]
//   - [DTKTraceTapTriggerConfig.EnumerateThreadStatesToInclude]
//   - [DTLeaksService._internalRequestForPidMessageCompletion]
//   - [DTPosixSpawnProcessControlService.PosixSpawnWithPathEnvironmentArgumentsOptionsFileDescriptorHandler]
//   - [DTProcessorTraceTapConfig.SetTapHandler]
//   - [DTProcessorTraceTapLocalDelegate.FetchDataForReasonBlock]
//   - [DTStoreKitService.RemoveConfigurationDataForBundleIDConnectionCompletion]
//   - [DTStoreKitService.SyncConfigurationAssetDataFileNameForBundleIDConnectionCompletion]
//   - [DTStoreKitService.SyncConfigurationDataForBundleIDConnectionCompletion]
//   - [DTStoreKitService._sendMessageOnConnectionCompletion]
//   - [DTSysmonRecordEnumerator.EnumerateRecordsWithBlock]
//   - [DTSysmonTapConfig.SetSessionHandler]
//   - [DTSysmonTapLocalDelegate.FetchDataForReasonBlock]
//   - [DTSysmonTapRecordDecoder.EnumerateRecordsFromSampleBlock]
//   - [DTTapBulkDataReceiver.HandleBulkDataSizeDestructor]
//   - [DTTapConfig.SetRecordingInfoHandler]
//   - [DTTapConfig.SetRunningMetadataChangedHandler]
//   - [DTTapConfig.SetStatusHandler]
//   - [DTTapService.HandleBulkDataSizeDestructor]
//   - [DTXPCRegistration.SetOneshotHandler]
//   - [DTXPCServiceController.RegisterClientForXPCServiceEnvironmentArgumentsOptionsHandler]
//   - [DTXPCServiceController.RequestDebugLaunchOfDaemonWithSpecifierProgramPathEnvironmentArgumentsOptionsHandler]
//   - [DTXPCServiceController._matchRemove]
//   - [DTXPCServiceController._registryModifyIdentifierParentClientBlock]
//   - [DVTDeviceGlobalStatusIndicatorFactory.DeviceStatusIndicatorWithConfigurationStoppedByUserBlock]
//   - [DVTQueueBasedTimer.InitWithIntervalBlock]
//   - [DVTQueueBasedTimer.InitWithIntervalQosBlock]
//   - [DVTSecureSocketProxy.SetCleanupConnection]
//   - [DVTSecureSocketProxy.SetReceiveDataFromConnection]
//   - [DVTSecureSocketProxy.SetSendDataToConnection]
//   - [DVTStreamManager.CommitBufferSizeErrorDestructor]
//   - [DtGCDAsyncSocket.PerformBlock]
//   - [GCFGameServicesClient.SetDebugModeBundleIDReply]
//   - [RemoteBundleLoader.ScheduleLibraryLoadCallingArgumentsCallback]
//   - [XRExpiredPidCacheServiceProtected._performOnCache]
//   - [XRVMCoalescedRegion.SortSubregionsWithComparator]
func NewVoidBlock(handler VoidHandler) (objc.ID, func()) {
	if handler == nil {
		return 0, func() {}
	}
	block := objc.NewBlock(func(b objc.Block) {
		handler()
	})
	return objc.ID(block), func() { block.Release() }
}
