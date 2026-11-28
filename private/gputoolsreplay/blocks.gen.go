// Code generated from Apple documentation. DO NOT EDIT.

package gputoolsreplay

import (
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
)

// ErrorHandler is the signature for a completion handler block.
//
// Used by:
//   - [GTAccelerationStructureServerSession.SessionWithReplayClientFunctionIndexRequestIDTransportDataHandlerAccelerationStructureKeyCompletionHandler]
//   - [GTMTLReplayObjectMap.CommitCommandBuffersMtl4CompletionHandler]
type ErrorHandler = func(error)

// NewErrorBlock wraps a Go [ErrorHandler] as an Objective-C block.
// The caller must defer the returned cleanup function.
//
// Used by:
//   - [GTAccelerationStructureServerSession.SessionWithReplayClientFunctionIndexRequestIDTransportDataHandlerAccelerationStructureKeyCompletionHandler]
//   - [GTMTLReplayObjectMap.CommitCommandBuffersMtl4CompletionHandler]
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

// VoidHandler is the signature for a completion handler block.
//
// Used by:
//   - [DYGPUDerivedEncoderCounterInfo._enumerateEncoderDerivedDataAtIndexWithBlock]
//   - [DYGPUDerivedEncoderCounterInfo._enumerateEncoderDerivedData]
//   - [DYGPUTimelineInfo.EnumerateActiveShadersForAllSamples]
//   - [DYGPUTimelineInfo.EnumerateActiveShadersForSampleAtIndexWithBlock]
//   - [DYJSScriptingContext.SetExceptionHandler]
//   - [DYWorkloadGPUTimelineInfo.EnumerateEncoderDerivedDataAtIndexWithBlock]
//   - [DYWorkloadGPUTimelineInfo.EnumerateEncoderDerivedData]
//   - [GTBaseStreamTransportReplayer._syncTmuToHeaderIoBlock]
//   - [GTBufferedSendOperationReplayer.SetReplyBlock]
//   - [GTContinuationReplayer.InitWithQueueBlock]
//   - [GTFutureReplayer.AddResultHandler]
//   - [GTFutureReplayer.NotifyOnQueueHandler]
//   - [GTFutureReplayer.RequestResult]
//   - [GTFutureReplayer.SetCompletionBlock]
//   - [GTIntKeyedDictionaryReplayer.EnumerateKeysAndObjectsUsingBlock]
//   - [GTReplayerOperation.InitWithBatchWithBlock]
//   - [GTReplayerOperation.InitWithRequestIDWithBlock]
//   - [GTShaderProfilerStreamData.EnumerateUnarchivedBatchIdFilteredCounterData]
//   - [GTShaderProfilerStreamData.EnumerateUnarchivedGPUTimelineData]
//   - [GTShaderProfilerStreamData.EnumerateUnarchivedShaderProfilerData]
//   - [GTSharedMemoryTransportReplayer.SendInReplyToErrorReplyQueueTimeoutHandler]
//   - [GTTransportMessageReplyContinuationReplayer.InitWithQueueBlock]
//   - [GTTransportReplayer.SendErrorReplyQueueTimeoutHandler]
//   - [GTTransportReplayer.SendInReplyToErrorReplyQueueTimeoutHandler]
//   - [GTTransportReplayer.SendNewMessageErrorReplyQueueTimeoutHandler]
//   - [GTTransportSourceReplayer.SetCancellationHandler]
//   - [GTTransportSourceReplayer.SetMessageHandler]
//   - [GTTransportSourceReplayer.SetRegistrationHandler]
type VoidHandler = func()

// NewVoidBlock wraps a Go [VoidHandler] as an Objective-C block.
// The caller must defer the returned cleanup function.
//
// Used by:
//   - [DYGPUDerivedEncoderCounterInfo._enumerateEncoderDerivedDataAtIndexWithBlock]
//   - [DYGPUDerivedEncoderCounterInfo._enumerateEncoderDerivedData]
//   - [DYGPUTimelineInfo.EnumerateActiveShadersForAllSamples]
//   - [DYGPUTimelineInfo.EnumerateActiveShadersForSampleAtIndexWithBlock]
//   - [DYJSScriptingContext.SetExceptionHandler]
//   - [DYWorkloadGPUTimelineInfo.EnumerateEncoderDerivedDataAtIndexWithBlock]
//   - [DYWorkloadGPUTimelineInfo.EnumerateEncoderDerivedData]
//   - [GTBaseStreamTransportReplayer._syncTmuToHeaderIoBlock]
//   - [GTBufferedSendOperationReplayer.SetReplyBlock]
//   - [GTContinuationReplayer.InitWithQueueBlock]
//   - [GTFutureReplayer.AddResultHandler]
//   - [GTFutureReplayer.NotifyOnQueueHandler]
//   - [GTFutureReplayer.RequestResult]
//   - [GTFutureReplayer.SetCompletionBlock]
//   - [GTIntKeyedDictionaryReplayer.EnumerateKeysAndObjectsUsingBlock]
//   - [GTReplayerOperation.InitWithBatchWithBlock]
//   - [GTReplayerOperation.InitWithRequestIDWithBlock]
//   - [GTShaderProfilerStreamData.EnumerateUnarchivedBatchIdFilteredCounterData]
//   - [GTShaderProfilerStreamData.EnumerateUnarchivedGPUTimelineData]
//   - [GTShaderProfilerStreamData.EnumerateUnarchivedShaderProfilerData]
//   - [GTSharedMemoryTransportReplayer.SendInReplyToErrorReplyQueueTimeoutHandler]
//   - [GTTransportMessageReplyContinuationReplayer.InitWithQueueBlock]
//   - [GTTransportReplayer.SendErrorReplyQueueTimeoutHandler]
//   - [GTTransportReplayer.SendInReplyToErrorReplyQueueTimeoutHandler]
//   - [GTTransportReplayer.SendNewMessageErrorReplyQueueTimeoutHandler]
//   - [GTTransportSourceReplayer.SetCancellationHandler]
//   - [GTTransportSourceReplayer.SetMessageHandler]
//   - [GTTransportSourceReplayer.SetRegistrationHandler]
func NewVoidBlock(handler VoidHandler) (objc.ID, func()) {
	if handler == nil {
		return 0, func() {}
	}
	block := objc.NewBlock(func(b objc.Block) {
		handler()
	})
	return objc.ID(block), func() { block.Release() }
}
