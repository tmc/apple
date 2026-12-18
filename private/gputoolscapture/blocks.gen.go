// Code generated from Apple documentation. DO NOT EDIT.

package gputoolscapture

import (
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/metal"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
	"github.com/tmc/apple/private/gputoolstransport"
)

// ArrayErrorHandler is the signature for a completion handler block.
//
// Used by:
//   - [MTLDeviceSPI.NewPrecompiledComputePipelineStateWithDescriptorOptionsPipelineCacheCompletionHandler]
//   - [MTLDeviceSPI.NewPrecompiledRenderPipelineStateWithDescriptorOptionsPipelineCacheCompletionHandler]
type ArrayErrorHandler = func(*foundation.INSArray, error)

// BoolUnsafePointerHandler handles completion with primitive and object results.
//
// Used by:
//   - [MTLBinaryArchiveSPI.EnumerateArchivesFromBackingFile]
//   - [MTLBinaryArchiveSPI.EnumerateArchivesFromPipelineCollection]
type BoolUnsafePointerHandler = func(unsafe.Pointer, *objectivec.Object) bool

// NewBoolUnsafePointerBlock wraps a Go [BoolUnsafePointerHandler] as an Objective-C block.
// The caller must defer the returned cleanup function.
//
// Used by:
//   - [MTLBinaryArchiveSPI.EnumerateArchivesFromBackingFile]
//   - [MTLBinaryArchiveSPI.EnumerateArchivesFromPipelineCollection]
func NewBoolUnsafePointerBlock(handler BoolUnsafePointerHandler) (objc.ID, func()) {
	if handler == nil {
		return 0, func() {}
	}
	block := objc.NewBlock(func(b objc.Block, primitive unsafe.Pointer, extra0ID objc.ID) bool {
		var extra0 *objectivec.Object
		if extra0ID != 0 {
			objc.Send[objc.ID](extra0ID, objc.Sel("retain"))
			v := objectivec.ObjectFromID(extra0ID)
			extra0 = &v
		}
		return handler(primitive, extra0)
	})
	return objc.ID(block), func() { block.Release() }
}

// ErrorHandler is the signature for a completion handler block.
//
// Used by:
//   - [CaptureMTL4CommandBuffer.AddCompletionHandler]
//   - [CaptureMTL4Compiler.NewComputePipelineStateWithDescriptorCompilerTaskOptionsCompletionHandler]
//   - [CaptureMTL4Compiler.NewComputePipelineStateWithDescriptorDynamicLinkingDescriptorCompilerTaskOptionsCompletionHandler]
//   - [CaptureMTL4Compiler.NewDynamicLibraryCompletionHandler]
//   - [CaptureMTL4Compiler.NewDynamicLibraryWithURLCompletionHandler]
//   - [CaptureMTL4Compiler.NewLibraryWithDescriptorCompletionHandler]
//   - [CaptureMTL4Compiler.NewMachineLearningPipelineStateWithDescriptorCompletionHandler]
//   - [CaptureMTL4Compiler.NewRenderPipelineStateBySpecializationWithDescriptorPipelineCompletionHandler]
//   - [CaptureMTL4Compiler.NewRenderPipelineStateWithDescriptorCompilerTaskOptionsCompletionHandler]
//   - [CaptureMTL4Compiler.NewRenderPipelineStateWithDescriptorDynamicLinkingDescriptorCompilerTaskOptionsCompletionHandler]
//   - [CaptureMTLDevice.CompileVisibleFunctionWithDescriptorCompletionHandler]
//   - [CaptureMTLDevice.NewComputePipelineStateWithDescriptorCompletionHandler]
//   - [CaptureMTLDevice.NewComputePipelineStateWithDescriptorOptionsCompletionHandler]
//   - [CaptureMTLDevice.NewComputePipelineStateWithFunctionCompletionHandler]
//   - [CaptureMTLDevice.NewComputePipelineStateWithFunctionOptionsCompletionHandler]
//   - [CaptureMTLDevice.NewLibraryWithDescriptorCompletionHandler]
//   - [CaptureMTLDevice.NewLibraryWithSourceOptionsCompletionHandler]
//   - [CaptureMTLDevice.NewLibraryWithStitchedDescriptorCompletionHandler]
//   - [CaptureMTLDevice.NewPrecompiledComputePipelineStateWithDescriptorOptionsPipelineCacheCompletionHandler]
//   - [CaptureMTLDevice.NewPrecompiledRenderPipelineStateWithDescriptorOptionsPipelineCacheCompletionHandler]
//   - [CaptureMTLDevice.NewRenderPipelineStateWithDescriptorCompletionHandler]
//   - [CaptureMTLDevice.NewRenderPipelineStateWithDescriptorOptionsCompletionHandler]
//   - [CaptureMTLDevice.NewRenderPipelineStateWithMeshDescriptorCompletionHandler]
//   - [CaptureMTLDevice.NewRenderPipelineStateWithMeshDescriptorOptionsCompletionHandler]
//   - [CaptureMTLDevice.NewRenderPipelineStateWithTileDescriptorCompletionHandler]
//   - [CaptureMTLDevice.NewRenderPipelineStateWithTileDescriptorOptionsCompletionHandler]
//   - [CaptureMTLFunction.ReflectionWithOptionsCompletionHandler]
//   - [CaptureMTLLibrary.NewFunctionWithDescriptorCompletionHandler]
//   - [CaptureMTLLibrary.NewFunctionWithNameConstantValuesCompletionHandler]
//   - [CaptureMTLLibrary.NewFunctionWithNameConstantValuesPipelineLibraryCompletionHandler]
//   - [CaptureMTLLibrary.NewIntersectionFunctionWithDescriptorCompletionHandler]
//   - [MTLCaptureDescriptorInternal.SetCompletionHandler]
//   - [MTLDeviceSPI.CompileVisibleFunctionWithDescriptorCompletionHandler]
type ErrorHandler = func(error)

// NewErrorBlock wraps a Go [ErrorHandler] as an Objective-C block.
// The caller must defer the returned cleanup function.
//
// Used by:
//   - [CaptureMTL4CommandBuffer.AddCompletionHandler]
//   - [CaptureMTL4Compiler.NewComputePipelineStateWithDescriptorCompilerTaskOptionsCompletionHandler]
//   - [CaptureMTL4Compiler.NewComputePipelineStateWithDescriptorDynamicLinkingDescriptorCompilerTaskOptionsCompletionHandler]
//   - [CaptureMTL4Compiler.NewDynamicLibraryCompletionHandler]
//   - [CaptureMTL4Compiler.NewDynamicLibraryWithURLCompletionHandler]
//   - [CaptureMTL4Compiler.NewLibraryWithDescriptorCompletionHandler]
//   - [CaptureMTL4Compiler.NewMachineLearningPipelineStateWithDescriptorCompletionHandler]
//   - [CaptureMTL4Compiler.NewRenderPipelineStateBySpecializationWithDescriptorPipelineCompletionHandler]
//   - [CaptureMTL4Compiler.NewRenderPipelineStateWithDescriptorCompilerTaskOptionsCompletionHandler]
//   - [CaptureMTL4Compiler.NewRenderPipelineStateWithDescriptorDynamicLinkingDescriptorCompilerTaskOptionsCompletionHandler]
//   - [CaptureMTLDevice.CompileVisibleFunctionWithDescriptorCompletionHandler]
//   - [CaptureMTLDevice.NewComputePipelineStateWithDescriptorCompletionHandler]
//   - [CaptureMTLDevice.NewComputePipelineStateWithDescriptorOptionsCompletionHandler]
//   - [CaptureMTLDevice.NewComputePipelineStateWithFunctionCompletionHandler]
//   - [CaptureMTLDevice.NewComputePipelineStateWithFunctionOptionsCompletionHandler]
//   - [CaptureMTLDevice.NewLibraryWithDescriptorCompletionHandler]
//   - [CaptureMTLDevice.NewLibraryWithSourceOptionsCompletionHandler]
//   - [CaptureMTLDevice.NewLibraryWithStitchedDescriptorCompletionHandler]
//   - [CaptureMTLDevice.NewPrecompiledComputePipelineStateWithDescriptorOptionsPipelineCacheCompletionHandler]
//   - [CaptureMTLDevice.NewPrecompiledRenderPipelineStateWithDescriptorOptionsPipelineCacheCompletionHandler]
//   - [CaptureMTLDevice.NewRenderPipelineStateWithDescriptorCompletionHandler]
//   - [CaptureMTLDevice.NewRenderPipelineStateWithDescriptorOptionsCompletionHandler]
//   - [CaptureMTLDevice.NewRenderPipelineStateWithMeshDescriptorCompletionHandler]
//   - [CaptureMTLDevice.NewRenderPipelineStateWithMeshDescriptorOptionsCompletionHandler]
//   - [CaptureMTLDevice.NewRenderPipelineStateWithTileDescriptorCompletionHandler]
//   - [CaptureMTLDevice.NewRenderPipelineStateWithTileDescriptorOptionsCompletionHandler]
//   - [CaptureMTLFunction.ReflectionWithOptionsCompletionHandler]
//   - [CaptureMTLLibrary.NewFunctionWithDescriptorCompletionHandler]
//   - [CaptureMTLLibrary.NewFunctionWithNameConstantValuesCompletionHandler]
//   - [CaptureMTLLibrary.NewFunctionWithNameConstantValuesPipelineLibraryCompletionHandler]
//   - [CaptureMTLLibrary.NewIntersectionFunctionWithDescriptorCompletionHandler]
//   - [MTLCaptureDescriptorInternal.SetCompletionHandler]
//   - [MTLDeviceSPI.CompileVisibleFunctionWithDescriptorCompletionHandler]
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

// GTCaptureCompletionStateHandler handles completion with a primitive value.
//
// Used by:
//   - [GTMTLCaptureService.StartWithDescriptorCompletionHandler]
type GTCaptureCompletionStateHandler = func(gputoolstransport.GTCaptureCompletionState)

// NewGTCaptureCompletionStateBlock wraps a Go [GTCaptureCompletionStateHandler] as an Objective-C block.
// The caller must defer the returned cleanup function.
//
// Used by:
//   - [GTMTLCaptureService.StartWithDescriptorCompletionHandler]
func NewGTCaptureCompletionStateBlock(handler GTCaptureCompletionStateHandler) (objc.ID, func()) {
	if handler == nil {
		return 0, func() {}
	}
	block := objc.NewBlock(func(b objc.Block, primitiveID objc.ID) {
		var primitiveVal gputoolstransport.GTCaptureCompletionState
		if primitiveID != 0 {
			objc.Send[objc.ID](primitiveID, objc.Sel("retain"))
			primitiveVal = gputoolstransport.GTCaptureCompletionStateFromID(primitiveID)
		}
		handler(primitiveVal)
	})
	return objc.ID(block), func() { block.Release() }
}

// MTL4BinaryFunctionErrorHandler is the signature for a completion handler block.
//
// Used by:
//   - [MTL4Compiler.NewBinaryFunctionWithDescriptorCompilerTaskOptionsCompletionHandler]
type MTL4BinaryFunctionErrorHandler = func(*unsafe.Pointer, error)

// MTL4MachineLearningPipelineStateErrorHandler is the signature for a completion handler block.
//
// Used by:
//   - [MTL4Compiler.NewMachineLearningPipelineStateWithDescriptorCompletionHandler]
type MTL4MachineLearningPipelineStateErrorHandler = func(*unsafe.Pointer, error)

// MTLCommandBufferDataUint64Handler is the signature for a completion handler block.
//
// Used by:
//   - [MTLCommandQueueSPI.AddPerfSampleHandler]
type MTLCommandBufferDataUint64Handler = func(*unsafe.Pointer, *foundation.NSData, uint64)

// MTLCommandBufferHandler is the signature for a completion handler block.
//
// Used by:
//   - [MTLCommandBufferSPI.__waitUntilCompletedAsync]
//   - [MTLCommandBufferSPI.__waitUntilScheduledAsync]

// MTLComputePipelineStateErrorHandler is the signature for a completion handler block.
//
// Used by:
//   - [MTL4Compiler.NewComputePipelineStateWithDescriptorCompilerTaskOptionsCompletionHandler]
//   - [MTL4Compiler.NewComputePipelineStateWithDescriptorDynamicLinkingDescriptorCompilerTaskOptionsCompletionHandler]
//   - [MTLDeviceSPI.NewComputePipelineStateWithDescriptorCompletionHandler]
type MTLComputePipelineStateErrorHandler = func(*unsafe.Pointer, error)

// MTLDrawableHandler is the signature for a completion handler block.
//
// Used by:
//   - [MTLDrawable.AddPresentedHandler]
type MTLDrawableHandler = func(*unsafe.Pointer)

// MTLDynamicLibraryErrorHandler is the signature for a completion handler block.
//
// Used by:
//   - [MTL4Compiler.NewDynamicLibraryCompletionHandler]
//   - [MTL4Compiler.NewDynamicLibraryWithURLCompletionHandler]
type MTLDynamicLibraryErrorHandler = func(*unsafe.Pointer, error)

// MTLFunctionErrorHandler is the signature for a completion handler block.
//
// Used by:
//   - [MTLLibrarySPI.NewFunctionWithNameConstantValuesPipelineLibraryCompletionHandler]
type MTLFunctionErrorHandler = func(*unsafe.Pointer, error)

// MTLFunctionReflectionHandler is the signature for a completion handler block.
//
// Used by:
//   - [MTLFunctionSPI.ReflectionWithOptionsCompletionHandler]
type MTLFunctionReflectionHandler = func(*metal.MTLFunctionReflection)

// NewMTLFunctionReflectionBlock wraps a Go [MTLFunctionReflectionHandler] as an Objective-C block.
// The caller must defer the returned cleanup function.
//
// Used by:
//   - [MTLFunctionSPI.ReflectionWithOptionsCompletionHandler]
func NewMTLFunctionReflectionBlock(handler MTLFunctionReflectionHandler) (objc.ID, func()) {
	if handler == nil {
		return 0, func() {}
	}
	block := objc.NewBlock(func(b objc.Block, resultID objc.ID) {
		var result *metal.MTLFunctionReflection
		if resultID != 0 {
			objc.Send[objc.ID](resultID, objc.Sel("retain"))
			v := metal.MTLFunctionReflectionFromID(resultID)
			result = &v
		}
		handler(result)
	})
	return objc.ID(block), func() { block.Release() }
}

// MTLLibraryErrorHandler is the signature for a completion handler block.
//
// Used by:
//   - [MTL4Compiler.NewLibraryWithDescriptorCompletionHandler]
//   - [MTLDeviceSPI.NewLibraryWithDescriptorCompletionHandler]
type MTLLibraryErrorHandler = func(*unsafe.Pointer, error)

// MTLRenderCommandEncoderSPIUint64Handler is the signature for a completion handler block.
//
// Used by:
//   - [MTLRenderCommandEncoderSPI.AddSplitHandler]
type MTLRenderCommandEncoderSPIUint64Handler = func(*unsafe.Pointer, uint64)

// MTLRenderPipelineStateErrorHandler is the signature for a completion handler block.
//
// Used by:
//   - [MTL4Compiler.NewRenderPipelineStateBySpecializationWithDescriptorPipelineCompletionHandler]
//   - [MTL4Compiler.NewRenderPipelineStateWithDescriptorCompilerTaskOptionsCompletionHandler]
//   - [MTL4Compiler.NewRenderPipelineStateWithDescriptorDynamicLinkingDescriptorCompilerTaskOptionsCompletionHandler]
//   - [MTLDeviceSPI.NewRenderPipelineStateWithMeshDescriptorCompletionHandler]
//   - [MTLDeviceSPI.NewRenderPipelineStateWithTileDescriptorCompletionHandler]
type MTLRenderPipelineStateErrorHandler = func(*unsafe.Pointer, error)

// MTLRenderPipelineStateMTLRenderPipelineReflectionErrorHandler is the signature for a completion handler block.
//
// Used by:
//   - [MTLDeviceSPI.NewRenderPipelineStateWithMeshDescriptorOptionsCompletionHandler]
type MTLRenderPipelineStateMTLRenderPipelineReflectionErrorHandler = func(*unsafe.Pointer, *metal.MTLRenderPipelineReflection, error)

// MTLSharedEventUint64Handler is the signature for a completion handler block.
//
// Used by:
//   - [MTLSharedEvent.NotifyListenerAtValueBlock]
type MTLSharedEventUint64Handler = func(*unsafe.Pointer, uint64)

// StringStringInt64StringHandler is the signature for a completion handler block.
//
// Used by:
//   - [MTLLogState.AddLogHandler]
type StringStringInt64StringHandler = func(*string, string, int64, string)

// NewStringStringInt64StringBlock wraps a Go [StringStringInt64StringHandler] as an Objective-C block.
// The caller must defer the returned cleanup function.
//
// Used by:
//   - [MTLLogState.AddLogHandler]
func NewStringStringInt64StringBlock(handler StringStringInt64StringHandler) (objc.ID, func()) {
	if handler == nil {
		return 0, func() {}
	}
	block := objc.NewBlock(func(b objc.Block, resultID objc.ID, extra0ID objc.ID, extra1 int64, extra2ID objc.ID) {
		var result *string
		if resultID != 0 {
			v := objc.IDToString(resultID)
			result = &v
		}
		var extra0 string = objc.IDToString(extra0ID)
		var extra2 string = objc.IDToString(extra2ID)
		handler(result, extra0, extra1, extra2)
	})
	return objc.ID(block), func() { block.Release() }
}

// UnsafePointerUint64Handler handles completion with primitive and object results.
//
// Used by:
//   - [MTLBufferSPI.ReplaceBackingWithBytesNoCopyLengthDeallocator]
//   - [MTLDeviceSPI.NewBufferWithBytesNoCopyLengthOptionsGpuAddressDeallocator]
//   - [MTLDeviceSPI.NewTextureWithBytesNoCopyLengthDescriptorDeallocator]
//   - [MTLDeviceSPI.NewTiledTextureWithBytesNoCopyLengthDeallocatorDescriptorOffsetBytesPerRow]
type UnsafePointerUint64Handler = func(unsafe.Pointer, uint64)

// NewUnsafePointerUint64Block wraps a Go [UnsafePointerUint64Handler] as an Objective-C block.
// The caller must defer the returned cleanup function.
//
// Used by:
//   - [MTLBufferSPI.ReplaceBackingWithBytesNoCopyLengthDeallocator]
//   - [MTLDeviceSPI.NewBufferWithBytesNoCopyLengthOptionsGpuAddressDeallocator]
//   - [MTLDeviceSPI.NewTextureWithBytesNoCopyLengthDescriptorDeallocator]
//   - [MTLDeviceSPI.NewTiledTextureWithBytesNoCopyLengthDeallocatorDescriptorOffsetBytesPerRow]
func NewUnsafePointerUint64Block(handler UnsafePointerUint64Handler) (objc.ID, func()) {
	if handler == nil {
		return 0, func() {}
	}
	block := objc.NewBlock(func(b objc.Block, primitive unsafe.Pointer, extra0 uint64) {
		handler(primitive, extra0)
	})
	return objc.ID(block), func() { block.Release() }
}

// VoidHandler is the signature for a completion handler block.
//
// Used by:
//   - [CaptureICBSnapshot.AddRangeShapshot4EncodeRangeCopy]
//   - [CaptureICBSnapshot.AddRangeShapshotOffsetEncodeRangeCopy]
//   - [CaptureICBSnapshot.InitWithICBMapTraceEncoderEncodeCopy]
//   - [CaptureMTL4CommandQueue.CommitBlock]
//   - [CaptureMTLBinaryArchive.EnumerateArchivesFromBackingFile]
//   - [CaptureMTLBinaryArchive.EnumerateArchivesFromPipelineCollection]
//   - [CaptureMTLCommandBuffer.AddCompletedHandler]
//   - [CaptureMTLCommandBuffer.AddScheduledHandler]
//   - [CaptureMTLCommandBuffer.__waitUntilCompletedAsync]
//   - [CaptureMTLCommandBuffer.__waitUntilScheduledAsync]
//   - [CaptureMTLCommandQueue.AddPerfSampleHandler]
//   - [CaptureMTLDevice.NewBufferWithBytesNoCopyLengthOptionsDeallocator]
//   - [CaptureMTLDevice.NewBufferWithBytesNoCopyLengthOptionsGpuAddressDeallocator]
//   - [CaptureMTLDevice.NewTextureWithBytesNoCopyLengthDescriptorDeallocator]
//   - [CaptureMTLDevice.NewTiledTextureWithBytesNoCopyLengthDeallocatorDescriptorOffsetBytesPerRow]
//   - [CaptureMTLDrawable.AddPresentScheduledHandler]
//   - [CaptureMTLDrawable.AddPresentedHandler]
//   - [CaptureMTLIOCommandBuffer.AddCompletedHandler]
//   - [CaptureMTLLateEvalEvent.NotifyListenerAtValueBlock]
//   - [CaptureMTLLogState.AddLogHandler]
//   - [CaptureMTLRenderCommandEncoder.AddSplitHandler]
//   - [CaptureMTLSharedEvent.NotifyListenerAtValueBlock]
//   - [GTBaseStreamTransportCapture._syncTmuToHeaderIoBlock]
//   - [GTBufferedSendOperationCapture.SetReplyBlock]
//   - [GTContinuationCapture.InitWithQueueBlock]
//   - [GTDownloadContext.FlushWithCallback]
//   - [GTDownloadContext.InitWithQueueForRequestDownloadCallback]
//   - [GTDownloadContext.SetDownloadCallback]
//   - [GTDownloadPoint.CreateContextDownloadCallback]
//   - [GTFutureCapture.AddResultHandler]
//   - [GTFutureCapture.NotifyOnQueueHandler]
//   - [GTFutureCapture.RequestResult]
//   - [GTFutureCapture.SetCompletionBlock]
//   - [GTIntKeyedDictionaryCapture.EnumerateKeysAndObjectsUsingBlock]
//   - [GTMTLCaptureSparsePageTables.DumpBufferMappingsWithCallbackBuffer]
//   - [GTMTLCaptureSparsePageTables.DumpTextureMappingsWithCallbackTexture]
//   - [GTMTLCaptureSparsePageTables.EnumerateHeapsWithBlock]
//   - [GTResourceDownloader.DownloadRequestAtPointDownloadCallback]
//   - [GTResourceDownloader.DownloadRequestDownloadCallback]
//   - [GTResourceDownloader._downloadRequestAtPointDispatchGroupDownloadCallback]
//   - [GTSharedMemoryTransportCapture.SendInReplyToErrorReplyQueueTimeoutHandler]
//   - [GTTransportCapture.SendErrorReplyQueueTimeoutHandler]
//   - [GTTransportCapture.SendInReplyToErrorReplyQueueTimeoutHandler]
//   - [GTTransportCapture.SendNewMessageErrorReplyQueueTimeoutHandler]
//   - [GTTransportMessageReplyContinuationCapture.InitWithQueueBlock]
//   - [GTTransportSourceCapture.SetCancellationHandler]
//   - [GTTransportSourceCapture.SetMessageHandler]
//   - [GTTransportSourceCapture.SetRegistrationHandler]
type VoidHandler = func()

// NewVoidBlock wraps a Go [VoidHandler] as an Objective-C block.
// The caller must defer the returned cleanup function.
//
// Used by:
//   - [CaptureICBSnapshot.AddRangeShapshot4EncodeRangeCopy]
//   - [CaptureICBSnapshot.AddRangeShapshotOffsetEncodeRangeCopy]
//   - [CaptureICBSnapshot.InitWithICBMapTraceEncoderEncodeCopy]
//   - [CaptureMTL4CommandQueue.CommitBlock]
//   - [CaptureMTLBinaryArchive.EnumerateArchivesFromBackingFile]
//   - [CaptureMTLBinaryArchive.EnumerateArchivesFromPipelineCollection]
//   - [CaptureMTLCommandBuffer.AddCompletedHandler]
//   - [CaptureMTLCommandBuffer.AddScheduledHandler]
//   - [CaptureMTLCommandBuffer.__waitUntilCompletedAsync]
//   - [CaptureMTLCommandBuffer.__waitUntilScheduledAsync]
//   - [CaptureMTLCommandQueue.AddPerfSampleHandler]
//   - [CaptureMTLDevice.NewBufferWithBytesNoCopyLengthOptionsDeallocator]
//   - [CaptureMTLDevice.NewBufferWithBytesNoCopyLengthOptionsGpuAddressDeallocator]
//   - [CaptureMTLDevice.NewTextureWithBytesNoCopyLengthDescriptorDeallocator]
//   - [CaptureMTLDevice.NewTiledTextureWithBytesNoCopyLengthDeallocatorDescriptorOffsetBytesPerRow]
//   - [CaptureMTLDrawable.AddPresentScheduledHandler]
//   - [CaptureMTLDrawable.AddPresentedHandler]
//   - [CaptureMTLIOCommandBuffer.AddCompletedHandler]
//   - [CaptureMTLLateEvalEvent.NotifyListenerAtValueBlock]
//   - [CaptureMTLLogState.AddLogHandler]
//   - [CaptureMTLRenderCommandEncoder.AddSplitHandler]
//   - [CaptureMTLSharedEvent.NotifyListenerAtValueBlock]
//   - [GTBaseStreamTransportCapture._syncTmuToHeaderIoBlock]
//   - [GTBufferedSendOperationCapture.SetReplyBlock]
//   - [GTContinuationCapture.InitWithQueueBlock]
//   - [GTDownloadContext.FlushWithCallback]
//   - [GTDownloadContext.InitWithQueueForRequestDownloadCallback]
//   - [GTDownloadContext.SetDownloadCallback]
//   - [GTDownloadPoint.CreateContextDownloadCallback]
//   - [GTFutureCapture.AddResultHandler]
//   - [GTFutureCapture.NotifyOnQueueHandler]
//   - [GTFutureCapture.RequestResult]
//   - [GTFutureCapture.SetCompletionBlock]
//   - [GTIntKeyedDictionaryCapture.EnumerateKeysAndObjectsUsingBlock]
//   - [GTMTLCaptureSparsePageTables.DumpBufferMappingsWithCallbackBuffer]
//   - [GTMTLCaptureSparsePageTables.DumpTextureMappingsWithCallbackTexture]
//   - [GTMTLCaptureSparsePageTables.EnumerateHeapsWithBlock]
//   - [GTResourceDownloader.DownloadRequestAtPointDownloadCallback]
//   - [GTResourceDownloader.DownloadRequestDownloadCallback]
//   - [GTResourceDownloader._downloadRequestAtPointDispatchGroupDownloadCallback]
//   - [GTSharedMemoryTransportCapture.SendInReplyToErrorReplyQueueTimeoutHandler]
//   - [GTTransportCapture.SendErrorReplyQueueTimeoutHandler]
//   - [GTTransportCapture.SendInReplyToErrorReplyQueueTimeoutHandler]
//   - [GTTransportCapture.SendNewMessageErrorReplyQueueTimeoutHandler]
//   - [GTTransportMessageReplyContinuationCapture.InitWithQueueBlock]
//   - [GTTransportSourceCapture.SetCancellationHandler]
//   - [GTTransportSourceCapture.SetMessageHandler]
//   - [GTTransportSourceCapture.SetRegistrationHandler]
func NewVoidBlock(handler VoidHandler) (objc.ID, func()) {
	if handler == nil {
		return 0, func() {}
	}
	block := objc.NewBlock(func(b objc.Block) {
		handler()
	})
	return objc.ID(block), func() { block.Release() }
}
