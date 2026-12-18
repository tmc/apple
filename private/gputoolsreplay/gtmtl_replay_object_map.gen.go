// Code generated from Apple documentation for gputoolsreplay. DO NOT EDIT.

package gputoolsreplay

import (
	"context"
	"sync"
	"unsafe"

	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/internal/objcresult"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTMTLReplayObjectMap] class.
var (
	_GTMTLReplayObjectMapClass     GTMTLReplayObjectMapClass
	_GTMTLReplayObjectMapClassOnce sync.Once
)

func getGTMTLReplayObjectMapClass() GTMTLReplayObjectMapClass {
	_GTMTLReplayObjectMapClassOnce.Do(func() {
		_GTMTLReplayObjectMapClass = GTMTLReplayObjectMapClass{class: objc.GetClass("GTMTLReplayObjectMap")}
	})
	return _GTMTLReplayObjectMapClass
}

// GetGTMTLReplayObjectMapClass returns the class object for GTMTLReplayObjectMap.
func GetGTMTLReplayObjectMapClass() GTMTLReplayObjectMapClass {
	return getGTMTLReplayObjectMapClass()
}

type GTMTLReplayObjectMapClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTMTLReplayObjectMapClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTMTLReplayObjectMapClass) Alloc() GTMTLReplayObjectMap {
	rv := objc.SendIfResponds[GTMTLReplayObjectMap](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTMTLReplayObjectMap.MPSExternalCNNBinaryForKey]
//   - [GTMTLReplayObjectMap.MPSExternalCNNConvolutionForKey]
//   - [GTMTLReplayObjectMap.MPSExternalCNNConvolutionGradientForKey]
//   - [GTMTLReplayObjectMap.MPSExternalCNNDilatedPoolingMaxForKey]
//   - [GTMTLReplayObjectMap.MPSExternalCNNNeuronForKey]
//   - [GTMTLReplayObjectMap.MPSExternalCNNPoolingAverageForKey]
//   - [GTMTLReplayObjectMap.MPSExternalCNNPoolingMaxForKey]
//   - [GTMTLReplayObjectMap.MPSExternalCNNSoftMaxForKey]
//   - [GTMTLReplayObjectMap.MPSExternalCNNUnaryForKey]
//   - [GTMTLReplayObjectMap.MPSExternalMatrixFullyConnectedForKey]
//   - [GTMTLReplayObjectMap.MPSExternalMatrixMultiplicationForKey]
//   - [GTMTLReplayObjectMap.MPSExternalMatrixVectorMultiplicationForKey]
//   - [GTMTLReplayObjectMap.MPSExternalNDArrayBinaryForKey]
//   - [GTMTLReplayObjectMap.MPSExternalNDArrayBinaryGradientForKey]
//   - [GTMTLReplayObjectMap.MPSExternalNDArrayConvolution2DGradientForKey]
//   - [GTMTLReplayObjectMap.MPSMatrixPluginForKey]
//   - [GTMTLReplayObjectMap.MPSNDArrayPluginForKey]
//   - [GTMTLReplayObjectMap.MPSNeuralNetworkPluginForKey]
//   - [GTMTLReplayObjectMap.AccelerationStructureCommandEncoderForKey]
//   - [GTMTLReplayObjectMap.AccelerationStructureForKey]
//   - [GTMTLReplayObjectMap.AccelerationStructurePassDescriptorMap]
//   - [GTMTLReplayObjectMap.AddGlobalResidencySetToMTL4Queue]
//   - [GTMTLReplayObjectMap.AddGlobalResidencySetToQueue]
//   - [GTMTLReplayObjectMap.AddToGlobalResidencySet]
//   - [GTMTLReplayObjectMap.AddUnusedResourceKey]
//   - [GTMTLReplayObjectMap.AllocationForKey]
//   - [GTMTLReplayObjectMap.ArchiveMap]
//   - [GTMTLReplayObjectMap.ArgumentEncoderForKey]
//   - [GTMTLReplayObjectMap.AttachResidencySetsToMTL4QueueCount]
//   - [GTMTLReplayObjectMap.AttachResidencySetsToQueueCount]
//   - [GTMTLReplayObjectMap.BinaryArchiveForKey]
//   - [GTMTLReplayObjectMap.BlitCommandEncoderForKey]
//   - [GTMTLReplayObjectMap.BlitPassDescriptorMap]
//   - [GTMTLReplayObjectMap.BufferForHeapKey]
//   - [GTMTLReplayObjectMap.BufferForKey]
//   - [GTMTLReplayObjectMap.CleanUpResidencySet]
//   - [GTMTLReplayObjectMap.CommandBufferForKey]
//   - [GTMTLReplayObjectMap.CommandQueueForKey]
//   - [GTMTLReplayObjectMap.CommitCommandBuffers]
//   - [GTMTLReplayObjectMap.CommitCommandBuffersMtl4CompletionHandler]
//   - [GTMTLReplayObjectMap.ComputeCommandEncoderForKey]
//   - [GTMTLReplayObjectMap.ComputePassDescriptorMap]
//   - [GTMTLReplayObjectMap.ComputePipelineDescriptorMap]
//   - [GTMTLReplayObjectMap.ComputePipelineStateForKey]
//   - [GTMTLReplayObjectMap.ContentRect]
//   - [GTMTLReplayObjectMap.CounterSampleBufferForKey]
//   - [GTMTLReplayObjectMap.DefaultCommandQueue]
//   - [GTMTLReplayObjectMap.SetDefaultCommandQueue]
//   - [GTMTLReplayObjectMap.DefaultCommandQueue4]
//   - [GTMTLReplayObjectMap.SetDefaultCommandQueue4]
//   - [GTMTLReplayObjectMap.DefaultCompiler]
//   - [GTMTLReplayObjectMap.SetDefaultCompiler]
//   - [GTMTLReplayObjectMap.DefaultDevice]
//   - [GTMTLReplayObjectMap.DepthStencilStateForKey]
//   - [GTMTLReplayObjectMap.DetachAllResidencySets]
//   - [GTMTLReplayObjectMap.DetachResidencySetsFromMTL4QueueCount]
//   - [GTMTLReplayObjectMap.DetachResidencySetsFromQueueCount]
//   - [GTMTLReplayObjectMap.DeviceForKey]
//   - [GTMTLReplayObjectMap.DrawableForKey]
//   - [GTMTLReplayObjectMap.DynamicLibraries]
//   - [GTMTLReplayObjectMap.DynamicLibraryForKey]
//   - [GTMTLReplayObjectMap.EncodedCommandBuffers]
//   - [GTMTLReplayObjectMap.SetEncodedCommandBuffers]
//   - [GTMTLReplayObjectMap.EncoderForKeyOfType]
//   - [GTMTLReplayObjectMap.EventForKey]
//   - [GTMTLReplayObjectMap.ExecuteIndirectCommandBufferMap]
//   - [GTMTLReplayObjectMap.FenceForKey]
//   - [GTMTLReplayObjectMap.FrameInterpolatorForKey]
//   - [GTMTLReplayObjectMap.FullyDetachResidencySetFromMTL4Queue]
//   - [GTMTLReplayObjectMap.FullyDetachResidencySetFromQueue]
//   - [GTMTLReplayObjectMap.FunctionForKey]
//   - [GTMTLReplayObjectMap.FunctionHandleForKey]
//   - [GTMTLReplayObjectMap.FunctionMap]
//   - [GTMTLReplayObjectMap.FunctionPointerHandleForKey]
//   - [GTMTLReplayObjectMap.FunctionPrivateArgumentForKey]
//   - [GTMTLReplayObjectMap.GlobalResourceResidencySet]
//   - [GTMTLReplayObjectMap.SetGlobalResourceResidencySet]
//   - [GTMTLReplayObjectMap.GlobalTraceIdForEncoderOfType]
//   - [GTMTLReplayObjectMap.HeapForKey]
//   - [GTMTLReplayObjectMap.IndirectCommandBufferForKey]
//   - [GTMTLReplayObjectMap.IndirectComputeCommandForKey]
//   - [GTMTLReplayObjectMap.IndirectRenderCommandForKey]
//   - [GTMTLReplayObjectMap.InterfaceOrientation]
//   - [GTMTLReplayObjectMap.IntersectionFunctionTableForKey]
//   - [GTMTLReplayObjectMap.IoCommandBufferForKey]
//   - [GTMTLReplayObjectMap.IoCommandQueueForKey]
//   - [GTMTLReplayObjectMap.IoScratchBufferAllocatorForKey]
//   - [GTMTLReplayObjectMap.IoScratchBufferForKey]
//   - [GTMTLReplayObjectMap.IosurfaceForProperties]
//   - [GTMTLReplayObjectMap.LateEvalEventForKey]
//   - [GTMTLReplayObjectMap.LayerForKey]
//   - [GTMTLReplayObjectMap.Libraries]
//   - [GTMTLReplayObjectMap.LibraryForKey]
//   - [GTMTLReplayObjectMap.LogStateForKey]
//   - [GTMTLReplayObjectMap.LogStateMap]
//   - [GTMTLReplayObjectMap.MotionEstimationPipelineForKey]
//   - [GTMTLReplayObjectMap.Mtl4ArchiveForKey]
//   - [GTMTLReplayObjectMap.Mtl4ArgumentTableForKey]
//   - [GTMTLReplayObjectMap.Mtl4BinaryFunctionForKey]
//   - [GTMTLReplayObjectMap.Mtl4CommandAllocatorForKey]
//   - [GTMTLReplayObjectMap.Mtl4CommandBufferForKey]
//   - [GTMTLReplayObjectMap.Mtl4CommandQueueForKey]
//   - [GTMTLReplayObjectMap.Mtl4CompilerForKey]
//   - [GTMTLReplayObjectMap.Mtl4ComputeCommandEncoderForKey]
//   - [GTMTLReplayObjectMap.Mtl4MachineLearningCommandEncoderForKey]
//   - [GTMTLReplayObjectMap.Mtl4MachineLearningPipelineStateForKey]
//   - [GTMTLReplayObjectMap.Mtl4OpenCommandBufferForKey]
//   - [GTMTLReplayObjectMap.Mtl4RenderCommandEncoderForKey]
//   - [GTMTLReplayObjectMap.Mtl4fxFrameInterpolatorForKey]
//   - [GTMTLReplayObjectMap.Mtl4fxSpatialScalerForKey]
//   - [GTMTLReplayObjectMap.Mtl4fxTemporalDenoisedScalerForKey]
//   - [GTMTLReplayObjectMap.Mtl4fxTemporalScalerForKey]
//   - [GTMTLReplayObjectMap.NewTemporaryArgumentTable]
//   - [GTMTLReplayObjectMap.ObjectPayloadBindingForKey]
//   - [GTMTLReplayObjectMap.ParallelRenderCommandEncoderForKey]
//   - [GTMTLReplayObjectMap.PipelineLibraryForKey]
//   - [GTMTLReplayObjectMap.PresentDrawableWithKey]
//   - [GTMTLReplayObjectMap.RasterizationRateMapForKey]
//   - [GTMTLReplayObjectMap.RemoveAccelerationStructureCommandEncoderForKey]
//   - [GTMTLReplayObjectMap.RemoveAccelerationStructureForKey]
//   - [GTMTLReplayObjectMap.RemoveAliasableResourceForKey]
//   - [GTMTLReplayObjectMap.RemoveArgumentEncoderForKey]
//   - [GTMTLReplayObjectMap.RemoveBinaryArchiveForKey]
//   - [GTMTLReplayObjectMap.RemoveBinaryLibraryForKey]
//   - [GTMTLReplayObjectMap.RemoveBlitCommandEncoderForKey]
//   - [GTMTLReplayObjectMap.RemoveBufferForHeapKey]
//   - [GTMTLReplayObjectMap.RemoveBufferForKey]
//   - [GTMTLReplayObjectMap.RemoveCommandBufferForKey]
//   - [GTMTLReplayObjectMap.RemoveCommandQueueForKey]
//   - [GTMTLReplayObjectMap.RemoveComputeCommandEncoderForKey]
//   - [GTMTLReplayObjectMap.RemoveComputePipelineStateForKey]
//   - [GTMTLReplayObjectMap.RemoveCounterSampleBuffer]
//   - [GTMTLReplayObjectMap.RemoveCounterSampleBufferForKey]
//   - [GTMTLReplayObjectMap.RemoveDeadlineProfileForKey]
//   - [GTMTLReplayObjectMap.RemoveDepthStencilStateForKey]
//   - [GTMTLReplayObjectMap.RemoveDeviceForKey]
//   - [GTMTLReplayObjectMap.RemoveDynamicLibraryForKey]
//   - [GTMTLReplayObjectMap.RemoveEventForKey]
//   - [GTMTLReplayObjectMap.RemoveFenceForKey]
//   - [GTMTLReplayObjectMap.RemoveFrameInterpolatorForKey]
//   - [GTMTLReplayObjectMap.RemoveFunctionForKey]
//   - [GTMTLReplayObjectMap.RemoveFunctionHandleForKey]
//   - [GTMTLReplayObjectMap.RemoveFunctionPointerHandleForKey]
//   - [GTMTLReplayObjectMap.RemoveFunctionPrivateArgumentForKey]
//   - [GTMTLReplayObjectMap.RemoveHeapForKey]
//   - [GTMTLReplayObjectMap.RemoveIOCommandBufferForKey]
//   - [GTMTLReplayObjectMap.RemoveIOCommandQueueForKey]
//   - [GTMTLReplayObjectMap.RemoveIOScratchBufferAllocatorForKey]
//   - [GTMTLReplayObjectMap.RemoveIOScratchBufferForKey]
//   - [GTMTLReplayObjectMap.RemoveIndirectCommandBufferForKey]
//   - [GTMTLReplayObjectMap.RemoveIndirectComputeCommandForKey]
//   - [GTMTLReplayObjectMap.RemoveIndirectRenderCommandForKey]
//   - [GTMTLReplayObjectMap.RemoveIntersectionFunctionTableForKey]
//   - [GTMTLReplayObjectMap.RemoveLateEvalEventForKey]
//   - [GTMTLReplayObjectMap.RemoveLibraryForKey]
//   - [GTMTLReplayObjectMap.RemoveLogStateForKey]
//   - [GTMTLReplayObjectMap.RemoveMPSExternalPluginBaseForKey]
//   - [GTMTLReplayObjectMap.RemoveMTL4ArgumentTableForKey]
//   - [GTMTLReplayObjectMap.RemoveMTL4BinaryFunction]
//   - [GTMTLReplayObjectMap.RemoveMTL4CommandAllocatorForKey]
//   - [GTMTLReplayObjectMap.RemoveMTL4CommandBufferForKey]
//   - [GTMTLReplayObjectMap.RemoveMTL4CommandQueueForKey]
//   - [GTMTLReplayObjectMap.RemoveMTL4CompilerForKey]
//   - [GTMTLReplayObjectMap.RemoveMTL4ComputeCommandEncoderForKey]
//   - [GTMTLReplayObjectMap.RemoveMTL4FXFrameInterpolatorForKey]
//   - [GTMTLReplayObjectMap.RemoveMTL4FXSpatialScalerForKey]
//   - [GTMTLReplayObjectMap.RemoveMTL4FXTemporalDenoisedScalerForKey]
//   - [GTMTLReplayObjectMap.RemoveMTL4FXTemporalScalerForKey]
//   - [GTMTLReplayObjectMap.RemoveMTL4MachineLearningCommandEncoderForKey]
//   - [GTMTLReplayObjectMap.RemoveMTL4MachineLearningPipelineStateForKey]
//   - [GTMTLReplayObjectMap.RemoveMTL4OpenCommandBufferForKey]
//   - [GTMTLReplayObjectMap.RemoveMTL4RenderCommandEncoderForKey]
//   - [GTMTLReplayObjectMap.RemoveMotionEstimationPipelineForKey]
//   - [GTMTLReplayObjectMap.RemoveObjectPayloadBindingForKey]
//   - [GTMTLReplayObjectMap.RemoveParallelRenderCommandEncoderForKey]
//   - [GTMTLReplayObjectMap.RemovePipelineLibraryForKey]
//   - [GTMTLReplayObjectMap.RemoveRasterizationRateMapForKey]
//   - [GTMTLReplayObjectMap.RemoveRenderCommandEncoderForKey]
//   - [GTMTLReplayObjectMap.RemoveRenderPipelineStateForKey]
//   - [GTMTLReplayObjectMap.RemoveResidencySetForKey]
//   - [GTMTLReplayObjectMap.RemoveResourceGroupForKey]
//   - [GTMTLReplayObjectMap.RemoveResourceGroupSPIForKey]
//   - [GTMTLReplayObjectMap.RemoveResourceStateCommandEncoderForKey]
//   - [GTMTLReplayObjectMap.RemoveResourcesForKeys]
//   - [GTMTLReplayObjectMap.RemoveSamplerStateForKey]
//   - [GTMTLReplayObjectMap.RemoveSharedEventForKey]
//   - [GTMTLReplayObjectMap.RemoveSpatialScalerForKey]
//   - [GTMTLReplayObjectMap.RemoveTemporalDenoisedScalerForKey]
//   - [GTMTLReplayObjectMap.RemoveTemporalScalerForKey]
//   - [GTMTLReplayObjectMap.RemoveTensorForKey]
//   - [GTMTLReplayObjectMap.RemoveTextureForKey]
//   - [GTMTLReplayObjectMap.RemoveTextureViewPoolForKey]
//   - [GTMTLReplayObjectMap.RemoveVideoCommandEncoderForKey]
//   - [GTMTLReplayObjectMap.RemoveVisibleFunctionHandleForKey]
//   - [GTMTLReplayObjectMap.RemoveVisibleFunctionTableForKey]
//   - [GTMTLReplayObjectMap.RenderCommandEncoderForKey]
//   - [GTMTLReplayObjectMap.RenderPassDescriptorMap]
//   - [GTMTLReplayObjectMap.RenderPassDescriptorMapWithMemorylessSubstitutes]
//   - [GTMTLReplayObjectMap.RenderPipelineDescriptorMap]
//   - [GTMTLReplayObjectMap.RenderPipelineStateForKey]
//   - [GTMTLReplayObjectMap.ResidencySetForKey]
//   - [GTMTLReplayObjectMap.ResidencySetIfExistsForKey]
//   - [GTMTLReplayObjectMap.ResourceForKey]
//   - [GTMTLReplayObjectMap.ResourceGroupSPIForKey]
//   - [GTMTLReplayObjectMap.ResourceStateCommandEncoderForKey]
//   - [GTMTLReplayObjectMap.ResourceStatePassDescriptorMap]
//   - [GTMTLReplayObjectMap.ResourceViewPoolForKey]
//   - [GTMTLReplayObjectMap.Resources]
//   - [GTMTLReplayObjectMap.RestoreIndirectCommandBufferDataMap]
//   - [GTMTLReplayObjectMap.SamplerStateForKey]
//   - [GTMTLReplayObjectMap.SetAccelerationStructureForKey]
//   - [GTMTLReplayObjectMap.SetAccelerationStructureCommandEncoderForKey]
//   - [GTMTLReplayObjectMap.SetArgumentEncoderForKey]
//   - [GTMTLReplayObjectMap.SetBlitCommandEncoderForKey]
//   - [GTMTLReplayObjectMap.SetBufferForHeapKey]
//   - [GTMTLReplayObjectMap.SetBufferForKey]
//   - [GTMTLReplayObjectMap.SetCommandBufferForKey]
//   - [GTMTLReplayObjectMap.SetCommandQueueForKey]
//   - [GTMTLReplayObjectMap.SetComputeCommandEncoderForKey]
//   - [GTMTLReplayObjectMap.SetComputePipelineStateForKey]
//   - [GTMTLReplayObjectMap.SetContentRectWindowRectProperties]
//   - [GTMTLReplayObjectMap.SetCounterSampleBufferForKey]
//   - [GTMTLReplayObjectMap.SetDeadlineProfileForKey]
//   - [GTMTLReplayObjectMap.SetDebugCommandEncoderForKey]
//   - [GTMTLReplayObjectMap.SetDepthStencilStateForKey]
//   - [GTMTLReplayObjectMap.SetDeviceForKey]
//   - [GTMTLReplayObjectMap.SetDrawableForKey]
//   - [GTMTLReplayObjectMap.SetDynamicLibraryForKey]
//   - [GTMTLReplayObjectMap.SetDynamicLibraryForPath]
//   - [GTMTLReplayObjectMap.SetEventForKey]
//   - [GTMTLReplayObjectMap.SetFenceForKey]
//   - [GTMTLReplayObjectMap.SetFrameInterpolatorForKey]
//   - [GTMTLReplayObjectMap.SetFunctionForKey]
//   - [GTMTLReplayObjectMap.SetFunctionHandleForKey]
//   - [GTMTLReplayObjectMap.SetFunctionPointerHandleForKey]
//   - [GTMTLReplayObjectMap.SetFunctionPrivateArgumentForKey]
//   - [GTMTLReplayObjectMap.SetHeapForKey]
//   - [GTMTLReplayObjectMap.SetIOCommandBufferForKey]
//   - [GTMTLReplayObjectMap.SetIOCommandQueueForKey]
//   - [GTMTLReplayObjectMap.SetIOScratchBufferForKey]
//   - [GTMTLReplayObjectMap.SetIOScratchBufferAllocatorForKey]
//   - [GTMTLReplayObjectMap.SetIndirectCommandBufferForKey]
//   - [GTMTLReplayObjectMap.SetIndirectComputeCommandForKey]
//   - [GTMTLReplayObjectMap.SetIndirectRenderCommandForKey]
//   - [GTMTLReplayObjectMap.SetInterfaceOrientation]
//   - [GTMTLReplayObjectMap.SetIntersectionFunctionTableForKey]
//   - [GTMTLReplayObjectMap.SetLateEvalEventForKey]
//   - [GTMTLReplayObjectMap.SetLayerForKey]
//   - [GTMTLReplayObjectMap.SetLibraryForKey]
//   - [GTMTLReplayObjectMap.SetLogStateForKey]
//   - [GTMTLReplayObjectMap.SetMPSExternalPluginBaseForKey]
//   - [GTMTLReplayObjectMap.SetMTL4ArchiveForKey]
//   - [GTMTLReplayObjectMap.SetMTL4ArgumentTableForKey]
//   - [GTMTLReplayObjectMap.SetMTL4BinaryFunctionForKey]
//   - [GTMTLReplayObjectMap.SetMTL4CommandAllocatorForKey]
//   - [GTMTLReplayObjectMap.SetMTL4CommandBufferForKey]
//   - [GTMTLReplayObjectMap.SetMTL4CommandQueueForKey]
//   - [GTMTLReplayObjectMap.SetMTL4CompilerForKey]
//   - [GTMTLReplayObjectMap.SetMTL4ComputeCommandEncoderForKey]
//   - [GTMTLReplayObjectMap.SetMTL4FXFrameInterpolatorForKey]
//   - [GTMTLReplayObjectMap.SetMTL4FXSpatialScalerForKey]
//   - [GTMTLReplayObjectMap.SetMTL4FXTemporalDenoisedScalerForKey]
//   - [GTMTLReplayObjectMap.SetMTL4FXTemporalScalerForKey]
//   - [GTMTLReplayObjectMap.SetMTL4MachineLearningCommandEncoderForKey]
//   - [GTMTLReplayObjectMap.SetMTL4MachineLearningPipelineStateForKey]
//   - [GTMTLReplayObjectMap.SetMTL4OpenCommandBufferForKey]
//   - [GTMTLReplayObjectMap.SetMTL4RenderCommandEncoderForKey]
//   - [GTMTLReplayObjectMap.SetMotionEstimationPipelineForKey]
//   - [GTMTLReplayObjectMap.SetObjectPayloadBindingForKey]
//   - [GTMTLReplayObjectMap.SetParallelRenderCommandEncoderForKey]
//   - [GTMTLReplayObjectMap.SetPipelineLibrarySPIForKey]
//   - [GTMTLReplayObjectMap.SetRasterizationRateMapForKey]
//   - [GTMTLReplayObjectMap.SetRenderCommandEncoderForKey]
//   - [GTMTLReplayObjectMap.SetRenderPipelineStateForKey]
//   - [GTMTLReplayObjectMap.SetResidencySetForKey]
//   - [GTMTLReplayObjectMap.SetResourceGroupSPIForKey]
//   - [GTMTLReplayObjectMap.SetResourceStateCommandEncoderForKey]
//   - [GTMTLReplayObjectMap.SetSamplerStateForKey]
//   - [GTMTLReplayObjectMap.SetSharedEventForKey]
//   - [GTMTLReplayObjectMap.SetSharedEventHandleForKey]
//   - [GTMTLReplayObjectMap.SetSpatialScalerForKey]
//   - [GTMTLReplayObjectMap.SetTemporalDenoisedScalerForKey]
//   - [GTMTLReplayObjectMap.SetTemporalScalerForKey]
//   - [GTMTLReplayObjectMap.SetTensorForKey]
//   - [GTMTLReplayObjectMap.SetTextureForKey]
//   - [GTMTLReplayObjectMap.SetTextureViewPoolForKey]
//   - [GTMTLReplayObjectMap.SetTextureViewPoolEntryForKey]
//   - [GTMTLReplayObjectMap.SetVideoCommandEncoderForKey]
//   - [GTMTLReplayObjectMap.SetVisibleFunctionTableForKey]
//   - [GTMTLReplayObjectMap.SharedEventForKey]
//   - [GTMTLReplayObjectMap.SharedEventHandleForKey]
//   - [GTMTLReplayObjectMap.SpatialScalerForKey]
//   - [GTMTLReplayObjectMap.TemporalDenoisedScalerForKey]
//   - [GTMTLReplayObjectMap.TemporalScalerForKey]
//   - [GTMTLReplayObjectMap.TemporalScalerMap]
//   - [GTMTLReplayObjectMap.TensorForKey]
//   - [GTMTLReplayObjectMap.TextureForKey]
//   - [GTMTLReplayObjectMap.TextureViewPoolEntryForKey]
//   - [GTMTLReplayObjectMap.TextureViewPoolForKey]
//   - [GTMTLReplayObjectMap.TryGetTextureForKey]
//   - [GTMTLReplayObjectMap.UnusedResourceKeys]
//   - [GTMTLReplayObjectMap.VideoCommandEncoderForKey]
//   - [GTMTLReplayObjectMap.VisibleFunctionTableForKey]
//   - [GTMTLReplayObjectMap.WindowProperties]
//   - [GTMTLReplayObjectMap.WindowRect]
//   - [GTMTLReplayObjectMap.InitWithDevice]
type GTMTLReplayObjectMap struct {
	objectivec.Object
}

// GTMTLReplayObjectMapFromID constructs a [GTMTLReplayObjectMap] from an objc.ID.
func GTMTLReplayObjectMapFromID(id objc.ID) GTMTLReplayObjectMap {
	return GTMTLReplayObjectMap{objectivec.Object{ID: id}}
}

// Ensure GTMTLReplayObjectMap implements IGTMTLReplayObjectMap.
var _ IGTMTLReplayObjectMap = GTMTLReplayObjectMap{}

// An interface definition for the [GTMTLReplayObjectMap] class.
//
// # Methods
//
//   - [IGTMTLReplayObjectMap.MPSExternalCNNBinaryForKey]
//   - [IGTMTLReplayObjectMap.MPSExternalCNNConvolutionForKey]
//   - [IGTMTLReplayObjectMap.MPSExternalCNNConvolutionGradientForKey]
//   - [IGTMTLReplayObjectMap.MPSExternalCNNDilatedPoolingMaxForKey]
//   - [IGTMTLReplayObjectMap.MPSExternalCNNNeuronForKey]
//   - [IGTMTLReplayObjectMap.MPSExternalCNNPoolingAverageForKey]
//   - [IGTMTLReplayObjectMap.MPSExternalCNNPoolingMaxForKey]
//   - [IGTMTLReplayObjectMap.MPSExternalCNNSoftMaxForKey]
//   - [IGTMTLReplayObjectMap.MPSExternalCNNUnaryForKey]
//   - [IGTMTLReplayObjectMap.MPSExternalMatrixFullyConnectedForKey]
//   - [IGTMTLReplayObjectMap.MPSExternalMatrixMultiplicationForKey]
//   - [IGTMTLReplayObjectMap.MPSExternalMatrixVectorMultiplicationForKey]
//   - [IGTMTLReplayObjectMap.MPSExternalNDArrayBinaryForKey]
//   - [IGTMTLReplayObjectMap.MPSExternalNDArrayBinaryGradientForKey]
//   - [IGTMTLReplayObjectMap.MPSExternalNDArrayConvolution2DGradientForKey]
//   - [IGTMTLReplayObjectMap.MPSMatrixPluginForKey]
//   - [IGTMTLReplayObjectMap.MPSNDArrayPluginForKey]
//   - [IGTMTLReplayObjectMap.MPSNeuralNetworkPluginForKey]
//   - [IGTMTLReplayObjectMap.AccelerationStructureCommandEncoderForKey]
//   - [IGTMTLReplayObjectMap.AccelerationStructureForKey]
//   - [IGTMTLReplayObjectMap.AccelerationStructurePassDescriptorMap]
//   - [IGTMTLReplayObjectMap.AddGlobalResidencySetToMTL4Queue]
//   - [IGTMTLReplayObjectMap.AddGlobalResidencySetToQueue]
//   - [IGTMTLReplayObjectMap.AddToGlobalResidencySet]
//   - [IGTMTLReplayObjectMap.AddUnusedResourceKey]
//   - [IGTMTLReplayObjectMap.AllocationForKey]
//   - [IGTMTLReplayObjectMap.ArchiveMap]
//   - [IGTMTLReplayObjectMap.ArgumentEncoderForKey]
//   - [IGTMTLReplayObjectMap.AttachResidencySetsToMTL4QueueCount]
//   - [IGTMTLReplayObjectMap.AttachResidencySetsToQueueCount]
//   - [IGTMTLReplayObjectMap.BinaryArchiveForKey]
//   - [IGTMTLReplayObjectMap.BlitCommandEncoderForKey]
//   - [IGTMTLReplayObjectMap.BlitPassDescriptorMap]
//   - [IGTMTLReplayObjectMap.BufferForHeapKey]
//   - [IGTMTLReplayObjectMap.BufferForKey]
//   - [IGTMTLReplayObjectMap.CleanUpResidencySet]
//   - [IGTMTLReplayObjectMap.CommandBufferForKey]
//   - [IGTMTLReplayObjectMap.CommandQueueForKey]
//   - [IGTMTLReplayObjectMap.CommitCommandBuffers]
//   - [IGTMTLReplayObjectMap.CommitCommandBuffersMtl4CompletionHandler]
//   - [IGTMTLReplayObjectMap.ComputeCommandEncoderForKey]
//   - [IGTMTLReplayObjectMap.ComputePassDescriptorMap]
//   - [IGTMTLReplayObjectMap.ComputePipelineDescriptorMap]
//   - [IGTMTLReplayObjectMap.ComputePipelineStateForKey]
//   - [IGTMTLReplayObjectMap.ContentRect]
//   - [IGTMTLReplayObjectMap.CounterSampleBufferForKey]
//   - [IGTMTLReplayObjectMap.DefaultCommandQueue]
//   - [IGTMTLReplayObjectMap.SetDefaultCommandQueue]
//   - [IGTMTLReplayObjectMap.DefaultCommandQueue4]
//   - [IGTMTLReplayObjectMap.SetDefaultCommandQueue4]
//   - [IGTMTLReplayObjectMap.DefaultCompiler]
//   - [IGTMTLReplayObjectMap.SetDefaultCompiler]
//   - [IGTMTLReplayObjectMap.DefaultDevice]
//   - [IGTMTLReplayObjectMap.DepthStencilStateForKey]
//   - [IGTMTLReplayObjectMap.DetachAllResidencySets]
//   - [IGTMTLReplayObjectMap.DetachResidencySetsFromMTL4QueueCount]
//   - [IGTMTLReplayObjectMap.DetachResidencySetsFromQueueCount]
//   - [IGTMTLReplayObjectMap.DeviceForKey]
//   - [IGTMTLReplayObjectMap.DrawableForKey]
//   - [IGTMTLReplayObjectMap.DynamicLibraries]
//   - [IGTMTLReplayObjectMap.DynamicLibraryForKey]
//   - [IGTMTLReplayObjectMap.EncodedCommandBuffers]
//   - [IGTMTLReplayObjectMap.SetEncodedCommandBuffers]
//   - [IGTMTLReplayObjectMap.EncoderForKeyOfType]
//   - [IGTMTLReplayObjectMap.EventForKey]
//   - [IGTMTLReplayObjectMap.ExecuteIndirectCommandBufferMap]
//   - [IGTMTLReplayObjectMap.FenceForKey]
//   - [IGTMTLReplayObjectMap.FrameInterpolatorForKey]
//   - [IGTMTLReplayObjectMap.FullyDetachResidencySetFromMTL4Queue]
//   - [IGTMTLReplayObjectMap.FullyDetachResidencySetFromQueue]
//   - [IGTMTLReplayObjectMap.FunctionForKey]
//   - [IGTMTLReplayObjectMap.FunctionHandleForKey]
//   - [IGTMTLReplayObjectMap.FunctionMap]
//   - [IGTMTLReplayObjectMap.FunctionPointerHandleForKey]
//   - [IGTMTLReplayObjectMap.FunctionPrivateArgumentForKey]
//   - [IGTMTLReplayObjectMap.GlobalResourceResidencySet]
//   - [IGTMTLReplayObjectMap.SetGlobalResourceResidencySet]
//   - [IGTMTLReplayObjectMap.GlobalTraceIdForEncoderOfType]
//   - [IGTMTLReplayObjectMap.HeapForKey]
//   - [IGTMTLReplayObjectMap.IndirectCommandBufferForKey]
//   - [IGTMTLReplayObjectMap.IndirectComputeCommandForKey]
//   - [IGTMTLReplayObjectMap.IndirectRenderCommandForKey]
//   - [IGTMTLReplayObjectMap.InterfaceOrientation]
//   - [IGTMTLReplayObjectMap.IntersectionFunctionTableForKey]
//   - [IGTMTLReplayObjectMap.IoCommandBufferForKey]
//   - [IGTMTLReplayObjectMap.IoCommandQueueForKey]
//   - [IGTMTLReplayObjectMap.IoScratchBufferAllocatorForKey]
//   - [IGTMTLReplayObjectMap.IoScratchBufferForKey]
//   - [IGTMTLReplayObjectMap.IosurfaceForProperties]
//   - [IGTMTLReplayObjectMap.LateEvalEventForKey]
//   - [IGTMTLReplayObjectMap.LayerForKey]
//   - [IGTMTLReplayObjectMap.Libraries]
//   - [IGTMTLReplayObjectMap.LibraryForKey]
//   - [IGTMTLReplayObjectMap.LogStateForKey]
//   - [IGTMTLReplayObjectMap.LogStateMap]
//   - [IGTMTLReplayObjectMap.MotionEstimationPipelineForKey]
//   - [IGTMTLReplayObjectMap.Mtl4ArchiveForKey]
//   - [IGTMTLReplayObjectMap.Mtl4ArgumentTableForKey]
//   - [IGTMTLReplayObjectMap.Mtl4BinaryFunctionForKey]
//   - [IGTMTLReplayObjectMap.Mtl4CommandAllocatorForKey]
//   - [IGTMTLReplayObjectMap.Mtl4CommandBufferForKey]
//   - [IGTMTLReplayObjectMap.Mtl4CommandQueueForKey]
//   - [IGTMTLReplayObjectMap.Mtl4CompilerForKey]
//   - [IGTMTLReplayObjectMap.Mtl4ComputeCommandEncoderForKey]
//   - [IGTMTLReplayObjectMap.Mtl4MachineLearningCommandEncoderForKey]
//   - [IGTMTLReplayObjectMap.Mtl4MachineLearningPipelineStateForKey]
//   - [IGTMTLReplayObjectMap.Mtl4OpenCommandBufferForKey]
//   - [IGTMTLReplayObjectMap.Mtl4RenderCommandEncoderForKey]
//   - [IGTMTLReplayObjectMap.Mtl4fxFrameInterpolatorForKey]
//   - [IGTMTLReplayObjectMap.Mtl4fxSpatialScalerForKey]
//   - [IGTMTLReplayObjectMap.Mtl4fxTemporalDenoisedScalerForKey]
//   - [IGTMTLReplayObjectMap.Mtl4fxTemporalScalerForKey]
//   - [IGTMTLReplayObjectMap.NewTemporaryArgumentTable]
//   - [IGTMTLReplayObjectMap.ObjectPayloadBindingForKey]
//   - [IGTMTLReplayObjectMap.ParallelRenderCommandEncoderForKey]
//   - [IGTMTLReplayObjectMap.PipelineLibraryForKey]
//   - [IGTMTLReplayObjectMap.PresentDrawableWithKey]
//   - [IGTMTLReplayObjectMap.RasterizationRateMapForKey]
//   - [IGTMTLReplayObjectMap.RemoveAccelerationStructureCommandEncoderForKey]
//   - [IGTMTLReplayObjectMap.RemoveAccelerationStructureForKey]
//   - [IGTMTLReplayObjectMap.RemoveAliasableResourceForKey]
//   - [IGTMTLReplayObjectMap.RemoveArgumentEncoderForKey]
//   - [IGTMTLReplayObjectMap.RemoveBinaryArchiveForKey]
//   - [IGTMTLReplayObjectMap.RemoveBinaryLibraryForKey]
//   - [IGTMTLReplayObjectMap.RemoveBlitCommandEncoderForKey]
//   - [IGTMTLReplayObjectMap.RemoveBufferForHeapKey]
//   - [IGTMTLReplayObjectMap.RemoveBufferForKey]
//   - [IGTMTLReplayObjectMap.RemoveCommandBufferForKey]
//   - [IGTMTLReplayObjectMap.RemoveCommandQueueForKey]
//   - [IGTMTLReplayObjectMap.RemoveComputeCommandEncoderForKey]
//   - [IGTMTLReplayObjectMap.RemoveComputePipelineStateForKey]
//   - [IGTMTLReplayObjectMap.RemoveCounterSampleBuffer]
//   - [IGTMTLReplayObjectMap.RemoveCounterSampleBufferForKey]
//   - [IGTMTLReplayObjectMap.RemoveDeadlineProfileForKey]
//   - [IGTMTLReplayObjectMap.RemoveDepthStencilStateForKey]
//   - [IGTMTLReplayObjectMap.RemoveDeviceForKey]
//   - [IGTMTLReplayObjectMap.RemoveDynamicLibraryForKey]
//   - [IGTMTLReplayObjectMap.RemoveEventForKey]
//   - [IGTMTLReplayObjectMap.RemoveFenceForKey]
//   - [IGTMTLReplayObjectMap.RemoveFrameInterpolatorForKey]
//   - [IGTMTLReplayObjectMap.RemoveFunctionForKey]
//   - [IGTMTLReplayObjectMap.RemoveFunctionHandleForKey]
//   - [IGTMTLReplayObjectMap.RemoveFunctionPointerHandleForKey]
//   - [IGTMTLReplayObjectMap.RemoveFunctionPrivateArgumentForKey]
//   - [IGTMTLReplayObjectMap.RemoveHeapForKey]
//   - [IGTMTLReplayObjectMap.RemoveIOCommandBufferForKey]
//   - [IGTMTLReplayObjectMap.RemoveIOCommandQueueForKey]
//   - [IGTMTLReplayObjectMap.RemoveIOScratchBufferAllocatorForKey]
//   - [IGTMTLReplayObjectMap.RemoveIOScratchBufferForKey]
//   - [IGTMTLReplayObjectMap.RemoveIndirectCommandBufferForKey]
//   - [IGTMTLReplayObjectMap.RemoveIndirectComputeCommandForKey]
//   - [IGTMTLReplayObjectMap.RemoveIndirectRenderCommandForKey]
//   - [IGTMTLReplayObjectMap.RemoveIntersectionFunctionTableForKey]
//   - [IGTMTLReplayObjectMap.RemoveLateEvalEventForKey]
//   - [IGTMTLReplayObjectMap.RemoveLibraryForKey]
//   - [IGTMTLReplayObjectMap.RemoveLogStateForKey]
//   - [IGTMTLReplayObjectMap.RemoveMPSExternalPluginBaseForKey]
//   - [IGTMTLReplayObjectMap.RemoveMTL4ArgumentTableForKey]
//   - [IGTMTLReplayObjectMap.RemoveMTL4BinaryFunction]
//   - [IGTMTLReplayObjectMap.RemoveMTL4CommandAllocatorForKey]
//   - [IGTMTLReplayObjectMap.RemoveMTL4CommandBufferForKey]
//   - [IGTMTLReplayObjectMap.RemoveMTL4CommandQueueForKey]
//   - [IGTMTLReplayObjectMap.RemoveMTL4CompilerForKey]
//   - [IGTMTLReplayObjectMap.RemoveMTL4ComputeCommandEncoderForKey]
//   - [IGTMTLReplayObjectMap.RemoveMTL4FXFrameInterpolatorForKey]
//   - [IGTMTLReplayObjectMap.RemoveMTL4FXSpatialScalerForKey]
//   - [IGTMTLReplayObjectMap.RemoveMTL4FXTemporalDenoisedScalerForKey]
//   - [IGTMTLReplayObjectMap.RemoveMTL4FXTemporalScalerForKey]
//   - [IGTMTLReplayObjectMap.RemoveMTL4MachineLearningCommandEncoderForKey]
//   - [IGTMTLReplayObjectMap.RemoveMTL4MachineLearningPipelineStateForKey]
//   - [IGTMTLReplayObjectMap.RemoveMTL4OpenCommandBufferForKey]
//   - [IGTMTLReplayObjectMap.RemoveMTL4RenderCommandEncoderForKey]
//   - [IGTMTLReplayObjectMap.RemoveMotionEstimationPipelineForKey]
//   - [IGTMTLReplayObjectMap.RemoveObjectPayloadBindingForKey]
//   - [IGTMTLReplayObjectMap.RemoveParallelRenderCommandEncoderForKey]
//   - [IGTMTLReplayObjectMap.RemovePipelineLibraryForKey]
//   - [IGTMTLReplayObjectMap.RemoveRasterizationRateMapForKey]
//   - [IGTMTLReplayObjectMap.RemoveRenderCommandEncoderForKey]
//   - [IGTMTLReplayObjectMap.RemoveRenderPipelineStateForKey]
//   - [IGTMTLReplayObjectMap.RemoveResidencySetForKey]
//   - [IGTMTLReplayObjectMap.RemoveResourceGroupForKey]
//   - [IGTMTLReplayObjectMap.RemoveResourceGroupSPIForKey]
//   - [IGTMTLReplayObjectMap.RemoveResourceStateCommandEncoderForKey]
//   - [IGTMTLReplayObjectMap.RemoveResourcesForKeys]
//   - [IGTMTLReplayObjectMap.RemoveSamplerStateForKey]
//   - [IGTMTLReplayObjectMap.RemoveSharedEventForKey]
//   - [IGTMTLReplayObjectMap.RemoveSpatialScalerForKey]
//   - [IGTMTLReplayObjectMap.RemoveTemporalDenoisedScalerForKey]
//   - [IGTMTLReplayObjectMap.RemoveTemporalScalerForKey]
//   - [IGTMTLReplayObjectMap.RemoveTensorForKey]
//   - [IGTMTLReplayObjectMap.RemoveTextureForKey]
//   - [IGTMTLReplayObjectMap.RemoveTextureViewPoolForKey]
//   - [IGTMTLReplayObjectMap.RemoveVideoCommandEncoderForKey]
//   - [IGTMTLReplayObjectMap.RemoveVisibleFunctionHandleForKey]
//   - [IGTMTLReplayObjectMap.RemoveVisibleFunctionTableForKey]
//   - [IGTMTLReplayObjectMap.RenderCommandEncoderForKey]
//   - [IGTMTLReplayObjectMap.RenderPassDescriptorMap]
//   - [IGTMTLReplayObjectMap.RenderPassDescriptorMapWithMemorylessSubstitutes]
//   - [IGTMTLReplayObjectMap.RenderPipelineDescriptorMap]
//   - [IGTMTLReplayObjectMap.RenderPipelineStateForKey]
//   - [IGTMTLReplayObjectMap.ResidencySetForKey]
//   - [IGTMTLReplayObjectMap.ResidencySetIfExistsForKey]
//   - [IGTMTLReplayObjectMap.ResourceForKey]
//   - [IGTMTLReplayObjectMap.ResourceGroupSPIForKey]
//   - [IGTMTLReplayObjectMap.ResourceStateCommandEncoderForKey]
//   - [IGTMTLReplayObjectMap.ResourceStatePassDescriptorMap]
//   - [IGTMTLReplayObjectMap.ResourceViewPoolForKey]
//   - [IGTMTLReplayObjectMap.Resources]
//   - [IGTMTLReplayObjectMap.RestoreIndirectCommandBufferDataMap]
//   - [IGTMTLReplayObjectMap.SamplerStateForKey]
//   - [IGTMTLReplayObjectMap.SetAccelerationStructureForKey]
//   - [IGTMTLReplayObjectMap.SetAccelerationStructureCommandEncoderForKey]
//   - [IGTMTLReplayObjectMap.SetArgumentEncoderForKey]
//   - [IGTMTLReplayObjectMap.SetBlitCommandEncoderForKey]
//   - [IGTMTLReplayObjectMap.SetBufferForHeapKey]
//   - [IGTMTLReplayObjectMap.SetBufferForKey]
//   - [IGTMTLReplayObjectMap.SetCommandBufferForKey]
//   - [IGTMTLReplayObjectMap.SetCommandQueueForKey]
//   - [IGTMTLReplayObjectMap.SetComputeCommandEncoderForKey]
//   - [IGTMTLReplayObjectMap.SetComputePipelineStateForKey]
//   - [IGTMTLReplayObjectMap.SetContentRectWindowRectProperties]
//   - [IGTMTLReplayObjectMap.SetCounterSampleBufferForKey]
//   - [IGTMTLReplayObjectMap.SetDeadlineProfileForKey]
//   - [IGTMTLReplayObjectMap.SetDebugCommandEncoderForKey]
//   - [IGTMTLReplayObjectMap.SetDepthStencilStateForKey]
//   - [IGTMTLReplayObjectMap.SetDeviceForKey]
//   - [IGTMTLReplayObjectMap.SetDrawableForKey]
//   - [IGTMTLReplayObjectMap.SetDynamicLibraryForKey]
//   - [IGTMTLReplayObjectMap.SetDynamicLibraryForPath]
//   - [IGTMTLReplayObjectMap.SetEventForKey]
//   - [IGTMTLReplayObjectMap.SetFenceForKey]
//   - [IGTMTLReplayObjectMap.SetFrameInterpolatorForKey]
//   - [IGTMTLReplayObjectMap.SetFunctionForKey]
//   - [IGTMTLReplayObjectMap.SetFunctionHandleForKey]
//   - [IGTMTLReplayObjectMap.SetFunctionPointerHandleForKey]
//   - [IGTMTLReplayObjectMap.SetFunctionPrivateArgumentForKey]
//   - [IGTMTLReplayObjectMap.SetHeapForKey]
//   - [IGTMTLReplayObjectMap.SetIOCommandBufferForKey]
//   - [IGTMTLReplayObjectMap.SetIOCommandQueueForKey]
//   - [IGTMTLReplayObjectMap.SetIOScratchBufferForKey]
//   - [IGTMTLReplayObjectMap.SetIOScratchBufferAllocatorForKey]
//   - [IGTMTLReplayObjectMap.SetIndirectCommandBufferForKey]
//   - [IGTMTLReplayObjectMap.SetIndirectComputeCommandForKey]
//   - [IGTMTLReplayObjectMap.SetIndirectRenderCommandForKey]
//   - [IGTMTLReplayObjectMap.SetInterfaceOrientation]
//   - [IGTMTLReplayObjectMap.SetIntersectionFunctionTableForKey]
//   - [IGTMTLReplayObjectMap.SetLateEvalEventForKey]
//   - [IGTMTLReplayObjectMap.SetLayerForKey]
//   - [IGTMTLReplayObjectMap.SetLibraryForKey]
//   - [IGTMTLReplayObjectMap.SetLogStateForKey]
//   - [IGTMTLReplayObjectMap.SetMPSExternalPluginBaseForKey]
//   - [IGTMTLReplayObjectMap.SetMTL4ArchiveForKey]
//   - [IGTMTLReplayObjectMap.SetMTL4ArgumentTableForKey]
//   - [IGTMTLReplayObjectMap.SetMTL4BinaryFunctionForKey]
//   - [IGTMTLReplayObjectMap.SetMTL4CommandAllocatorForKey]
//   - [IGTMTLReplayObjectMap.SetMTL4CommandBufferForKey]
//   - [IGTMTLReplayObjectMap.SetMTL4CommandQueueForKey]
//   - [IGTMTLReplayObjectMap.SetMTL4CompilerForKey]
//   - [IGTMTLReplayObjectMap.SetMTL4ComputeCommandEncoderForKey]
//   - [IGTMTLReplayObjectMap.SetMTL4FXFrameInterpolatorForKey]
//   - [IGTMTLReplayObjectMap.SetMTL4FXSpatialScalerForKey]
//   - [IGTMTLReplayObjectMap.SetMTL4FXTemporalDenoisedScalerForKey]
//   - [IGTMTLReplayObjectMap.SetMTL4FXTemporalScalerForKey]
//   - [IGTMTLReplayObjectMap.SetMTL4MachineLearningCommandEncoderForKey]
//   - [IGTMTLReplayObjectMap.SetMTL4MachineLearningPipelineStateForKey]
//   - [IGTMTLReplayObjectMap.SetMTL4OpenCommandBufferForKey]
//   - [IGTMTLReplayObjectMap.SetMTL4RenderCommandEncoderForKey]
//   - [IGTMTLReplayObjectMap.SetMotionEstimationPipelineForKey]
//   - [IGTMTLReplayObjectMap.SetObjectPayloadBindingForKey]
//   - [IGTMTLReplayObjectMap.SetParallelRenderCommandEncoderForKey]
//   - [IGTMTLReplayObjectMap.SetPipelineLibrarySPIForKey]
//   - [IGTMTLReplayObjectMap.SetRasterizationRateMapForKey]
//   - [IGTMTLReplayObjectMap.SetRenderCommandEncoderForKey]
//   - [IGTMTLReplayObjectMap.SetRenderPipelineStateForKey]
//   - [IGTMTLReplayObjectMap.SetResidencySetForKey]
//   - [IGTMTLReplayObjectMap.SetResourceGroupSPIForKey]
//   - [IGTMTLReplayObjectMap.SetResourceStateCommandEncoderForKey]
//   - [IGTMTLReplayObjectMap.SetSamplerStateForKey]
//   - [IGTMTLReplayObjectMap.SetSharedEventForKey]
//   - [IGTMTLReplayObjectMap.SetSharedEventHandleForKey]
//   - [IGTMTLReplayObjectMap.SetSpatialScalerForKey]
//   - [IGTMTLReplayObjectMap.SetTemporalDenoisedScalerForKey]
//   - [IGTMTLReplayObjectMap.SetTemporalScalerForKey]
//   - [IGTMTLReplayObjectMap.SetTensorForKey]
//   - [IGTMTLReplayObjectMap.SetTextureForKey]
//   - [IGTMTLReplayObjectMap.SetTextureViewPoolForKey]
//   - [IGTMTLReplayObjectMap.SetTextureViewPoolEntryForKey]
//   - [IGTMTLReplayObjectMap.SetVideoCommandEncoderForKey]
//   - [IGTMTLReplayObjectMap.SetVisibleFunctionTableForKey]
//   - [IGTMTLReplayObjectMap.SharedEventForKey]
//   - [IGTMTLReplayObjectMap.SharedEventHandleForKey]
//   - [IGTMTLReplayObjectMap.SpatialScalerForKey]
//   - [IGTMTLReplayObjectMap.TemporalDenoisedScalerForKey]
//   - [IGTMTLReplayObjectMap.TemporalScalerForKey]
//   - [IGTMTLReplayObjectMap.TemporalScalerMap]
//   - [IGTMTLReplayObjectMap.TensorForKey]
//   - [IGTMTLReplayObjectMap.TextureForKey]
//   - [IGTMTLReplayObjectMap.TextureViewPoolEntryForKey]
//   - [IGTMTLReplayObjectMap.TextureViewPoolForKey]
//   - [IGTMTLReplayObjectMap.TryGetTextureForKey]
//   - [IGTMTLReplayObjectMap.UnusedResourceKeys]
//   - [IGTMTLReplayObjectMap.VideoCommandEncoderForKey]
//   - [IGTMTLReplayObjectMap.VisibleFunctionTableForKey]
//   - [IGTMTLReplayObjectMap.WindowProperties]
//   - [IGTMTLReplayObjectMap.WindowRect]
//   - [IGTMTLReplayObjectMap.InitWithDevice]
type IGTMTLReplayObjectMap interface {
	objectivec.IObject

	// Topic: Methods

	MPSExternalCNNBinaryForKey(key uint64) objectivec.IObject
	MPSExternalCNNConvolutionForKey(key uint64) objectivec.IObject
	MPSExternalCNNConvolutionGradientForKey(key uint64) objectivec.IObject
	MPSExternalCNNDilatedPoolingMaxForKey(key uint64) objectivec.IObject
	MPSExternalCNNNeuronForKey(key uint64) objectivec.IObject
	MPSExternalCNNPoolingAverageForKey(key uint64) objectivec.IObject
	MPSExternalCNNPoolingMaxForKey(key uint64) objectivec.IObject
	MPSExternalCNNSoftMaxForKey(key uint64) objectivec.IObject
	MPSExternalCNNUnaryForKey(key uint64) objectivec.IObject
	MPSExternalMatrixFullyConnectedForKey(key uint64) objectivec.IObject
	MPSExternalMatrixMultiplicationForKey(key uint64) objectivec.IObject
	MPSExternalMatrixVectorMultiplicationForKey(key uint64) objectivec.IObject
	MPSExternalNDArrayBinaryForKey(key uint64) objectivec.IObject
	MPSExternalNDArrayBinaryGradientForKey(key uint64) objectivec.IObject
	MPSExternalNDArrayConvolution2DGradientForKey(key uint64) objectivec.IObject
	MPSMatrixPluginForKey(key uint64) objectivec.IObject
	MPSNDArrayPluginForKey(key uint64) objectivec.IObject
	MPSNeuralNetworkPluginForKey(key uint64) objectivec.IObject
	AccelerationStructureCommandEncoderForKey(key uint64) objectivec.IObject
	AccelerationStructureForKey(key uint64) objectivec.IObject
	AccelerationStructurePassDescriptorMap() objectivec.IObject
	AddGlobalResidencySetToMTL4Queue(mTL4Queue objectivec.IObject)
	AddGlobalResidencySetToQueue(queue objectivec.IObject)
	AddToGlobalResidencySet(set objectivec.IObject)
	AddUnusedResourceKey(key uint64)
	AllocationForKey(key uint64) objectivec.IObject
	ArchiveMap() objectivec.IObject
	ArgumentEncoderForKey(key uint64) objectivec.IObject
	AttachResidencySetsToMTL4QueueCount(mTL4Queue []objectivec.IObject, count uint64)
	AttachResidencySetsToQueueCount(queue []objectivec.IObject, count uint64)
	BinaryArchiveForKey(key uint64) objectivec.IObject
	BlitCommandEncoderForKey(key uint64) objectivec.IObject
	BlitPassDescriptorMap() objectivec.IObject
	BufferForHeapKey(key uint64) objectivec.IObject
	BufferForKey(key uint64) objectivec.IObject
	CleanUpResidencySet(set objectivec.IObject)
	CommandBufferForKey(key uint64) objectivec.IObject
	CommandQueueForKey(key uint64) objectivec.IObject
	CommitCommandBuffers(buffers *GTMTLReplayController)
	CommitCommandBuffersMtl4CompletionHandler(buffers *GTMTLReplayController, handler ErrorHandler)
	ComputeCommandEncoderForKey(key uint64) objectivec.IObject
	ComputePassDescriptorMap() objectivec.IObject
	ComputePipelineDescriptorMap() objectivec.IObject
	ComputePipelineStateForKey(key uint64) objectivec.IObject
	ContentRect() corefoundation.CGRect
	CounterSampleBufferForKey(key uint64) objectivec.IObject
	DefaultCommandQueue() unsafe.Pointer
	SetDefaultCommandQueue(value unsafe.Pointer)
	DefaultCommandQueue4() unsafe.Pointer
	SetDefaultCommandQueue4(value unsafe.Pointer)
	DefaultCompiler() unsafe.Pointer
	SetDefaultCompiler(value unsafe.Pointer)
	DefaultDevice() unsafe.Pointer
	DepthStencilStateForKey(key uint64) objectivec.IObject
	DetachAllResidencySets()
	DetachResidencySetsFromMTL4QueueCount(mTL4Queue []objectivec.IObject, count uint64)
	DetachResidencySetsFromQueueCount(queue []objectivec.IObject, count uint64)
	DeviceForKey(key uint64) objectivec.IObject
	DrawableForKey(key uint64) objectivec.IObject
	DynamicLibraries() objectivec.IObject
	DynamicLibraryForKey(key uint64) objectivec.IObject
	EncodedCommandBuffers() foundation.INSArray
	SetEncodedCommandBuffers(value foundation.INSArray)
	EncoderForKeyOfType(key uint64, type_ uint32) objectivec.IObject
	EventForKey(key uint64) objectivec.IObject
	ExecuteIndirectCommandBufferMap() objectivec.IObject
	FenceForKey(key uint64) objectivec.IObject
	FrameInterpolatorForKey(key uint64) objectivec.IObject
	FullyDetachResidencySetFromMTL4Queue(mTL4Queue objectivec.IObject)
	FullyDetachResidencySetFromQueue(queue objectivec.IObject)
	FunctionForKey(key uint64) objectivec.IObject
	FunctionHandleForKey(key uint64) objectivec.IObject
	FunctionMap() objectivec.IObject
	FunctionPointerHandleForKey(key uint64) objectivec.IObject
	FunctionPrivateArgumentForKey(key uint64) objectivec.IObject
	GlobalResourceResidencySet() unsafe.Pointer
	SetGlobalResourceResidencySet(value unsafe.Pointer)
	GlobalTraceIdForEncoderOfType(encoder uint64, type_ bool) uint32
	HeapForKey(key uint64) objectivec.IObject
	IndirectCommandBufferForKey(key uint64) objectivec.IObject
	IndirectComputeCommandForKey(key uint64) objectivec.IObject
	IndirectRenderCommandForKey(key uint64) objectivec.IObject
	InterfaceOrientation() int64
	IntersectionFunctionTableForKey(key uint64) objectivec.IObject
	IoCommandBufferForKey(key uint64) objectivec.IObject
	IoCommandQueueForKey(key uint64) objectivec.IObject
	IoScratchBufferAllocatorForKey(key uint64) objectivec.IObject
	IoScratchBufferForKey(key uint64) objectivec.IObject
	IosurfaceForProperties(properties objectivec.IObject) objectivec.IObject
	LateEvalEventForKey(key uint64) objectivec.IObject
	LayerForKey(key uint64) objectivec.IObject
	Libraries() objectivec.IObject
	LibraryForKey(key uint64) objectivec.IObject
	LogStateForKey(key uint64) objectivec.IObject
	LogStateMap() objectivec.IObject
	MotionEstimationPipelineForKey(key uint64) objectivec.IObject
	Mtl4ArchiveForKey(key uint64) objectivec.IObject
	Mtl4ArgumentTableForKey(key uint64) objectivec.IObject
	Mtl4BinaryFunctionForKey(key uint64) objectivec.IObject
	Mtl4CommandAllocatorForKey(key uint64) objectivec.IObject
	Mtl4CommandBufferForKey(key uint64) objectivec.IObject
	Mtl4CommandQueueForKey(key uint64) objectivec.IObject
	Mtl4CompilerForKey(key uint64) objectivec.IObject
	Mtl4ComputeCommandEncoderForKey(key uint64) objectivec.IObject
	Mtl4MachineLearningCommandEncoderForKey(key uint64) objectivec.IObject
	Mtl4MachineLearningPipelineStateForKey(key uint64) objectivec.IObject
	Mtl4OpenCommandBufferForKey(key uint64) objectivec.IObject
	Mtl4RenderCommandEncoderForKey(key uint64) objectivec.IObject
	Mtl4fxFrameInterpolatorForKey(key uint64) objectivec.IObject
	Mtl4fxSpatialScalerForKey(key uint64) objectivec.IObject
	Mtl4fxTemporalDenoisedScalerForKey(key uint64) objectivec.IObject
	Mtl4fxTemporalScalerForKey(key uint64) objectivec.IObject
	NewTemporaryArgumentTable(table objectivec.IObject) objectivec.IObject
	ObjectPayloadBindingForKey(key uint64) objectivec.IObject
	ParallelRenderCommandEncoderForKey(key uint64) objectivec.IObject
	PipelineLibraryForKey(key uint64) objectivec.IObject
	PresentDrawableWithKey(key uint64)
	RasterizationRateMapForKey(key uint64) objectivec.IObject
	RemoveAccelerationStructureCommandEncoderForKey(key uint64)
	RemoveAccelerationStructureForKey(key uint64)
	RemoveAliasableResourceForKey(key objectivec.IObject)
	RemoveArgumentEncoderForKey(key uint64)
	RemoveBinaryArchiveForKey(key uint64)
	RemoveBinaryLibraryForKey(key uint64)
	RemoveBlitCommandEncoderForKey(key uint64)
	RemoveBufferForHeapKey(key uint64)
	RemoveBufferForKey(key uint64)
	RemoveCommandBufferForKey(key uint64)
	RemoveCommandQueueForKey(key uint64)
	RemoveComputeCommandEncoderForKey(key uint64)
	RemoveComputePipelineStateForKey(key uint64)
	RemoveCounterSampleBuffer(buffer uint64)
	RemoveCounterSampleBufferForKey(key uint64)
	RemoveDeadlineProfileForKey(key uint64)
	RemoveDepthStencilStateForKey(key uint64)
	RemoveDeviceForKey(key uint64)
	RemoveDynamicLibraryForKey(key uint64)
	RemoveEventForKey(key uint64)
	RemoveFenceForKey(key uint64)
	RemoveFrameInterpolatorForKey(key uint64)
	RemoveFunctionForKey(key uint64)
	RemoveFunctionHandleForKey(key uint64)
	RemoveFunctionPointerHandleForKey(key uint64)
	RemoveFunctionPrivateArgumentForKey(key uint64)
	RemoveHeapForKey(key uint64)
	RemoveIOCommandBufferForKey(key uint64)
	RemoveIOCommandQueueForKey(key uint64)
	RemoveIOScratchBufferAllocatorForKey(key uint64)
	RemoveIOScratchBufferForKey(key uint64)
	RemoveIndirectCommandBufferForKey(key uint64)
	RemoveIndirectComputeCommandForKey(key uint64)
	RemoveIndirectRenderCommandForKey(key uint64)
	RemoveIntersectionFunctionTableForKey(key uint64)
	RemoveLateEvalEventForKey(key uint64)
	RemoveLibraryForKey(key uint64)
	RemoveLogStateForKey(key uint64)
	RemoveMPSExternalPluginBaseForKey(key uint64)
	RemoveMTL4ArgumentTableForKey(key uint64)
	RemoveMTL4BinaryFunction(function uint64)
	RemoveMTL4CommandAllocatorForKey(key uint64)
	RemoveMTL4CommandBufferForKey(key uint64)
	RemoveMTL4CommandQueueForKey(key uint64)
	RemoveMTL4CompilerForKey(key uint64)
	RemoveMTL4ComputeCommandEncoderForKey(key uint64)
	RemoveMTL4FXFrameInterpolatorForKey(key uint64)
	RemoveMTL4FXSpatialScalerForKey(key uint64)
	RemoveMTL4FXTemporalDenoisedScalerForKey(key uint64)
	RemoveMTL4FXTemporalScalerForKey(key uint64)
	RemoveMTL4MachineLearningCommandEncoderForKey(key uint64)
	RemoveMTL4MachineLearningPipelineStateForKey(key uint64)
	RemoveMTL4OpenCommandBufferForKey(key uint64)
	RemoveMTL4RenderCommandEncoderForKey(key uint64)
	RemoveMotionEstimationPipelineForKey(key uint64)
	RemoveObjectPayloadBindingForKey(key uint64)
	RemoveParallelRenderCommandEncoderForKey(key uint64)
	RemovePipelineLibraryForKey(key uint64)
	RemoveRasterizationRateMapForKey(key uint64)
	RemoveRenderCommandEncoderForKey(key uint64)
	RemoveRenderPipelineStateForKey(key uint64)
	RemoveResidencySetForKey(key uint64)
	RemoveResourceGroupForKey(key uint64)
	RemoveResourceGroupSPIForKey(key uint64)
	RemoveResourceStateCommandEncoderForKey(key uint64)
	RemoveResourcesForKeys(keys objectivec.IObject)
	RemoveSamplerStateForKey(key uint64)
	RemoveSharedEventForKey(key uint64)
	RemoveSpatialScalerForKey(key uint64)
	RemoveTemporalDenoisedScalerForKey(key uint64)
	RemoveTemporalScalerForKey(key uint64)
	RemoveTensorForKey(key uint64)
	RemoveTextureForKey(key uint64)
	RemoveTextureViewPoolForKey(key uint64)
	RemoveVideoCommandEncoderForKey(key uint64)
	RemoveVisibleFunctionHandleForKey(key uint64)
	RemoveVisibleFunctionTableForKey(key uint64)
	RenderCommandEncoderForKey(key uint64) objectivec.IObject
	RenderPassDescriptorMap() objectivec.IObject
	RenderPassDescriptorMapWithMemorylessSubstitutes(substitutes objectivec.IObject) objectivec.IObject
	RenderPipelineDescriptorMap() objectivec.IObject
	RenderPipelineStateForKey(key uint64) objectivec.IObject
	ResidencySetForKey(key uint64) objectivec.IObject
	ResidencySetIfExistsForKey(key uint64) objectivec.IObject
	ResourceForKey(key uint64) objectivec.IObject
	ResourceGroupSPIForKey(key uint64) objectivec.IObject
	ResourceStateCommandEncoderForKey(key uint64) objectivec.IObject
	ResourceStatePassDescriptorMap() objectivec.IObject
	ResourceViewPoolForKey(key uint64) objectivec.IObject
	Resources() objectivec.IObject
	RestoreIndirectCommandBufferDataMap() objectivec.IObject
	SamplerStateForKey(key uint64) objectivec.IObject
	SetAccelerationStructureForKey(structure objectivec.IObject, key uint64)
	SetAccelerationStructureCommandEncoderForKey(encoder objectivec.IObject, key uint64)
	SetArgumentEncoderForKey(encoder objectivec.IObject, key uint64)
	SetBlitCommandEncoderForKey(encoder objectivec.IObject, key uint64)
	SetBufferForHeapKey(buffer objectivec.IObject, key uint64)
	SetBufferForKey(buffer objectivec.IObject, key uint64)
	SetCommandBufferForKey(buffer objectivec.IObject, key uint64)
	SetCommandQueueForKey(queue objectivec.IObject, key uint64)
	SetComputeCommandEncoderForKey(encoder objectivec.IObject, key uint64)
	SetComputePipelineStateForKey(state objectivec.IObject, key uint64)
	SetContentRectWindowRectProperties(rect corefoundation.CGRect, rect2 corefoundation.CGRect, properties objectivec.IObject)
	SetCounterSampleBufferForKey(buffer objectivec.IObject, key uint64)
	SetDeadlineProfileForKey(profile objectivec.IObject, key uint64)
	SetDebugCommandEncoderForKey(encoder objectivec.IObject, key uint64)
	SetDepthStencilStateForKey(state objectivec.IObject, key uint64)
	SetDeviceForKey(device objectivec.IObject, key uint64)
	SetDrawableForKey(drawable objectivec.IObject, key uint64)
	SetDynamicLibraryForKey(library objectivec.IObject, key uint64)
	SetDynamicLibraryForPath(library objectivec.IObject, path string)
	SetEventForKey(event objectivec.IObject, key uint64)
	SetFenceForKey(fence objectivec.IObject, key uint64)
	SetFrameInterpolatorForKey(interpolator objectivec.IObject, key uint64)
	SetFunctionForKey(function objectivec.IObject, key uint64)
	SetFunctionHandleForKey(handle objectivec.IObject, key uint64)
	SetFunctionPointerHandleForKey(handle objectivec.IObject, key uint64)
	SetFunctionPrivateArgumentForKey(argument objectivec.IObject, key uint64)
	SetHeapForKey(heap objectivec.IObject, key uint64)
	SetIOCommandBufferForKey(buffer objectivec.IObject, key uint64)
	SetIOCommandQueueForKey(queue objectivec.IObject, key uint64)
	SetIOScratchBufferForKey(buffer objectivec.IObject, key uint64)
	SetIOScratchBufferAllocatorForKey(allocator objectivec.IObject, key uint64)
	SetIndirectCommandBufferForKey(buffer objectivec.IObject, key uint64)
	SetIndirectComputeCommandForKey(command objectivec.IObject, key uint64)
	SetIndirectRenderCommandForKey(command objectivec.IObject, key uint64)
	SetInterfaceOrientation(orientation int64)
	SetIntersectionFunctionTableForKey(table objectivec.IObject, key uint64)
	SetLateEvalEventForKey(event objectivec.IObject, key uint64)
	SetLayerForKey(layer objectivec.IObject, key uint64)
	SetLibraryForKey(library objectivec.IObject, key uint64)
	SetLogStateForKey(state objectivec.IObject, key uint64)
	SetMPSExternalPluginBaseForKey(base objectivec.IObject, key uint64)
	SetMTL4ArchiveForKey(mTL4Archive objectivec.IObject, key uint64)
	SetMTL4ArgumentTableForKey(table objectivec.IObject, key uint64)
	SetMTL4BinaryFunctionForKey(function objectivec.IObject, key uint64)
	SetMTL4CommandAllocatorForKey(allocator objectivec.IObject, key uint64)
	SetMTL4CommandBufferForKey(buffer objectivec.IObject, key uint64)
	SetMTL4CommandQueueForKey(queue objectivec.IObject, key uint64)
	SetMTL4CompilerForKey(mTL4Compiler objectivec.IObject, key uint64)
	SetMTL4ComputeCommandEncoderForKey(encoder objectivec.IObject, key uint64)
	SetMTL4FXFrameInterpolatorForKey(interpolator objectivec.IObject, key uint64)
	SetMTL4FXSpatialScalerForKey(scaler objectivec.IObject, key uint64)
	SetMTL4FXTemporalDenoisedScalerForKey(scaler objectivec.IObject, key uint64)
	SetMTL4FXTemporalScalerForKey(scaler objectivec.IObject, key uint64)
	SetMTL4MachineLearningCommandEncoderForKey(encoder objectivec.IObject, key uint64)
	SetMTL4MachineLearningPipelineStateForKey(state objectivec.IObject, key uint64)
	SetMTL4OpenCommandBufferForKey(buffer objectivec.IObject, key uint64)
	SetMTL4RenderCommandEncoderForKey(encoder objectivec.IObject, key uint64)
	SetMotionEstimationPipelineForKey(pipeline objectivec.IObject, key uint64)
	SetObjectPayloadBindingForKey(binding objectivec.IObject, key uint64)
	SetParallelRenderCommandEncoderForKey(encoder objectivec.IObject, key uint64)
	SetPipelineLibrarySPIForKey(spi objectivec.IObject, key uint64)
	SetRasterizationRateMapForKey(map_ objectivec.IObject, key uint64)
	SetRenderCommandEncoderForKey(encoder objectivec.IObject, key uint64)
	SetRenderPipelineStateForKey(state objectivec.IObject, key uint64)
	SetResidencySetForKey(set objectivec.IObject, key uint64)
	SetResourceGroupSPIForKey(spi objectivec.IObject, key uint64)
	SetResourceStateCommandEncoderForKey(encoder objectivec.IObject, key uint64)
	SetSamplerStateForKey(state objectivec.IObject, key uint64)
	SetSharedEventForKey(event objectivec.IObject, key uint64)
	SetSharedEventHandleForKey(handle objectivec.IObject, key uint64)
	SetSpatialScalerForKey(scaler objectivec.IObject, key uint64)
	SetTemporalDenoisedScalerForKey(scaler objectivec.IObject, key uint64)
	SetTemporalScalerForKey(scaler objectivec.IObject, key uint64)
	SetTensorForKey(tensor objectivec.IObject, key uint64)
	SetTextureForKey(texture objectivec.IObject, key uint64)
	SetTextureViewPoolForKey(pool objectivec.IObject, key uint64)
	SetTextureViewPoolEntryForKey(entry objectivec.IObject, key uint64)
	SetVideoCommandEncoderForKey(encoder objectivec.IObject, key uint64)
	SetVisibleFunctionTableForKey(table objectivec.IObject, key uint64)
	SharedEventForKey(key uint64) objectivec.IObject
	SharedEventHandleForKey(key uint64) objectivec.IObject
	SpatialScalerForKey(key uint64) objectivec.IObject
	TemporalDenoisedScalerForKey(key uint64) objectivec.IObject
	TemporalScalerForKey(key uint64) objectivec.IObject
	TemporalScalerMap() objectivec.IObject
	TensorForKey(key uint64) objectivec.IObject
	TextureForKey(key uint64) objectivec.IObject
	TextureViewPoolEntryForKey(key uint64) objectivec.IObject
	TextureViewPoolForKey(key uint64) objectivec.IObject
	TryGetTextureForKey(key uint64) objectivec.IObject
	UnusedResourceKeys() objectivec.IObject
	VideoCommandEncoderForKey(key uint64) objectivec.IObject
	VisibleFunctionTableForKey(key uint64) objectivec.IObject
	WindowProperties() objectivec.IObject
	WindowRect() corefoundation.CGRect
	InitWithDevice(device objectivec.IObject) GTMTLReplayObjectMap
}

// Init initializes the instance.
func (g GTMTLReplayObjectMap) Init() GTMTLReplayObjectMap {
	rv := objc.SendIfResponds[GTMTLReplayObjectMap](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTMTLReplayObjectMap) Autorelease() GTMTLReplayObjectMap {
	rv := objc.SendIfResponds[GTMTLReplayObjectMap](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTMTLReplayObjectMap creates a new GTMTLReplayObjectMap instance.
func NewGTMTLReplayObjectMap() GTMTLReplayObjectMap {
	class := getGTMTLReplayObjectMapClass()
	rv := objc.SendIfResponds[GTMTLReplayObjectMap](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTMTLReplayObjectMapWithDevice(device objectivec.IObject) GTMTLReplayObjectMap {
	instance := getGTMTLReplayObjectMapClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithDevice:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTMTLReplayObjectMap{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDevice:"), device)
	return GTMTLReplayObjectMapFromID(rv)
}

func (g GTMTLReplayObjectMap) MPSExternalCNNBinaryForKey(key uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("MPSExternalCNNBinaryForKey:"), key)
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplayObjectMap) MPSExternalCNNConvolutionForKey(key uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("MPSExternalCNNConvolutionForKey:"), key)
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplayObjectMap) MPSExternalCNNConvolutionGradientForKey(key uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("MPSExternalCNNConvolutionGradientForKey:"), key)
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplayObjectMap) MPSExternalCNNDilatedPoolingMaxForKey(key uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("MPSExternalCNNDilatedPoolingMaxForKey:"), key)
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplayObjectMap) MPSExternalCNNNeuronForKey(key uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("MPSExternalCNNNeuronForKey:"), key)
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplayObjectMap) MPSExternalCNNPoolingAverageForKey(key uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("MPSExternalCNNPoolingAverageForKey:"), key)
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplayObjectMap) MPSExternalCNNPoolingMaxForKey(key uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("MPSExternalCNNPoolingMaxForKey:"), key)
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplayObjectMap) MPSExternalCNNSoftMaxForKey(key uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("MPSExternalCNNSoftMaxForKey:"), key)
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplayObjectMap) MPSExternalCNNUnaryForKey(key uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("MPSExternalCNNUnaryForKey:"), key)
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplayObjectMap) MPSExternalMatrixFullyConnectedForKey(key uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("MPSExternalMatrixFullyConnectedForKey:"), key)
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplayObjectMap) MPSExternalMatrixMultiplicationForKey(key uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("MPSExternalMatrixMultiplicationForKey:"), key)
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplayObjectMap) MPSExternalMatrixVectorMultiplicationForKey(key uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("MPSExternalMatrixVectorMultiplicationForKey:"), key)
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplayObjectMap) MPSExternalNDArrayBinaryForKey(key uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("MPSExternalNDArrayBinaryForKey:"), key)
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplayObjectMap) MPSExternalNDArrayBinaryGradientForKey(key uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("MPSExternalNDArrayBinaryGradientForKey:"), key)
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplayObjectMap) MPSExternalNDArrayConvolution2DGradientForKey(key uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("MPSExternalNDArrayConvolution2DGradientForKey:"), key)
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplayObjectMap) MPSMatrixPluginForKey(key uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("MPSMatrixPluginForKey:"), key)
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplayObjectMap) MPSNDArrayPluginForKey(key uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("MPSNDArrayPluginForKey:"), key)
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplayObjectMap) MPSNeuralNetworkPluginForKey(key uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("MPSNeuralNetworkPluginForKey:"), key)
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplayObjectMap) AccelerationStructureCommandEncoderForKey(key uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("accelerationStructureCommandEncoderForKey:"), key)
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplayObjectMap) AccelerationStructureForKey(key uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("accelerationStructureForKey:"), key)
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplayObjectMap) AccelerationStructurePassDescriptorMap() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("accelerationStructurePassDescriptorMap"))
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplayObjectMap) AddGlobalResidencySetToMTL4Queue(mTL4Queue objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("addGlobalResidencySetToMTL4Queue:"), mTL4Queue)
}
func (g GTMTLReplayObjectMap) AddGlobalResidencySetToQueue(queue objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("addGlobalResidencySetToQueue:"), queue)
}
func (g GTMTLReplayObjectMap) AddToGlobalResidencySet(set objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("addToGlobalResidencySet:"), set)
}
func (g GTMTLReplayObjectMap) AddUnusedResourceKey(key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("addUnusedResourceKey:"), key)
}
func (g GTMTLReplayObjectMap) AllocationForKey(key uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("allocationForKey:"), key)
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplayObjectMap) ArchiveMap() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("archiveMap"))
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplayObjectMap) ArgumentEncoderForKey(key uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("argumentEncoderForKey:"), key)
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplayObjectMap) AttachResidencySetsToMTL4QueueCount(mTL4Queue []objectivec.IObject, count uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("attachResidencySetsToMTL4Queue:count:"), objc.CArray(mTL4Queue), count)
}
func (g GTMTLReplayObjectMap) AttachResidencySetsToQueueCount(queue []objectivec.IObject, count uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("attachResidencySetsToQueue:count:"), objc.CArray(queue), count)
}
func (g GTMTLReplayObjectMap) BinaryArchiveForKey(key uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("binaryArchiveForKey:"), key)
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplayObjectMap) BlitCommandEncoderForKey(key uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("blitCommandEncoderForKey:"), key)
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplayObjectMap) BlitPassDescriptorMap() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("blitPassDescriptorMap"))
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplayObjectMap) BufferForHeapKey(key uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("bufferForHeapKey:"), key)
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplayObjectMap) BufferForKey(key uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("bufferForKey:"), key)
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplayObjectMap) CleanUpResidencySet(set objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("cleanUpResidencySet:"), set)
}
func (g GTMTLReplayObjectMap) CommandBufferForKey(key uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("commandBufferForKey:"), key)
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplayObjectMap) CommandQueueForKey(key uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("commandQueueForKey:"), key)
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplayObjectMap) CommitCommandBuffers(buffers *GTMTLReplayController) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("commitCommandBuffers:"), unsafe.Pointer(buffers))
}
func (g GTMTLReplayObjectMap) CommitCommandBuffersMtl4CompletionHandler(buffers *GTMTLReplayController, handler ErrorHandler) {
	_block1, _cleanup1 := NewErrorBlock(handler)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("commitCommandBuffers:mtl4CompletionHandler:"), buffers, _block1)
}
func (g GTMTLReplayObjectMap) ComputeCommandEncoderForKey(key uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("computeCommandEncoderForKey:"), key)
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplayObjectMap) ComputePassDescriptorMap() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("computePassDescriptorMap"))
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplayObjectMap) ComputePipelineDescriptorMap() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("computePipelineDescriptorMap"))
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplayObjectMap) ComputePipelineStateForKey(key uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("computePipelineStateForKey:"), key)
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplayObjectMap) ContentRect() corefoundation.CGRect {
	rv := objc.SendIfResponds[corefoundation.CGRect](g.ID, objc.Sel("contentRect"))
	return corefoundation.CGRect(rv)
}
func (g GTMTLReplayObjectMap) CounterSampleBufferForKey(key uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("counterSampleBufferForKey:"), key)
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplayObjectMap) DepthStencilStateForKey(key uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("depthStencilStateForKey:"), key)
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplayObjectMap) DetachAllResidencySets() {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("detachAllResidencySets"))
}
func (g GTMTLReplayObjectMap) DetachResidencySetsFromMTL4QueueCount(mTL4Queue []objectivec.IObject, count uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("detachResidencySetsFromMTL4Queue:count:"), objc.CArray(mTL4Queue), count)
}
func (g GTMTLReplayObjectMap) DetachResidencySetsFromQueueCount(queue []objectivec.IObject, count uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("detachResidencySetsFromQueue:count:"), objc.CArray(queue), count)
}
func (g GTMTLReplayObjectMap) DeviceForKey(key uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("deviceForKey:"), key)
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplayObjectMap) DrawableForKey(key uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("drawableForKey:"), key)
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplayObjectMap) DynamicLibraries() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("dynamicLibraries"))
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplayObjectMap) DynamicLibraryForKey(key uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("dynamicLibraryForKey:"), key)
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplayObjectMap) EncoderForKeyOfType(key uint64, type_ uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("encoderForKey:ofType:"), key, type_)
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplayObjectMap) EventForKey(key uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("eventForKey:"), key)
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplayObjectMap) ExecuteIndirectCommandBufferMap() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("executeIndirectCommandBufferMap"))
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplayObjectMap) FenceForKey(key uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("fenceForKey:"), key)
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplayObjectMap) FrameInterpolatorForKey(key uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("frameInterpolatorForKey:"), key)
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplayObjectMap) FullyDetachResidencySetFromMTL4Queue(mTL4Queue objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("fullyDetachResidencySetFromMTL4Queue:"), mTL4Queue)
}
func (g GTMTLReplayObjectMap) FullyDetachResidencySetFromQueue(queue objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("fullyDetachResidencySetFromQueue:"), queue)
}
func (g GTMTLReplayObjectMap) FunctionForKey(key uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("functionForKey:"), key)
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplayObjectMap) FunctionHandleForKey(key uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("functionHandleForKey:"), key)
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplayObjectMap) FunctionMap() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("functionMap"))
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplayObjectMap) FunctionPointerHandleForKey(key uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("functionPointerHandleForKey:"), key)
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplayObjectMap) FunctionPrivateArgumentForKey(key uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("functionPrivateArgumentForKey:"), key)
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplayObjectMap) GlobalTraceIdForEncoderOfType(encoder uint64, type_ bool) uint32 {
	rv := objc.SendIfResponds[uint32](g.ID, objc.Sel("globalTraceIdForEncoder:ofType:"), encoder, type_)
	return rv
}
func (g GTMTLReplayObjectMap) HeapForKey(key uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("heapForKey:"), key)
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplayObjectMap) IndirectCommandBufferForKey(key uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("indirectCommandBufferForKey:"), key)
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplayObjectMap) IndirectComputeCommandForKey(key uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("indirectComputeCommandForKey:"), key)
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplayObjectMap) IndirectRenderCommandForKey(key uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("indirectRenderCommandForKey:"), key)
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplayObjectMap) InterfaceOrientation() int64 {
	rv := objc.SendIfResponds[int64](g.ID, objc.Sel("interfaceOrientation"))
	return rv
}
func (g GTMTLReplayObjectMap) IntersectionFunctionTableForKey(key uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("intersectionFunctionTableForKey:"), key)
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplayObjectMap) IoCommandBufferForKey(key uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("ioCommandBufferForKey:"), key)
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplayObjectMap) IoCommandQueueForKey(key uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("ioCommandQueueForKey:"), key)
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplayObjectMap) IoScratchBufferAllocatorForKey(key uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("ioScratchBufferAllocatorForKey:"), key)
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplayObjectMap) IoScratchBufferForKey(key uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("ioScratchBufferForKey:"), key)
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplayObjectMap) IosurfaceForProperties(properties objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("iosurfaceForProperties:"), properties)
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplayObjectMap) LateEvalEventForKey(key uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("lateEvalEventForKey:"), key)
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplayObjectMap) LayerForKey(key uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("layerForKey:"), key)
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplayObjectMap) Libraries() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("libraries"))
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplayObjectMap) LibraryForKey(key uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("libraryForKey:"), key)
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplayObjectMap) LogStateForKey(key uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("logStateForKey:"), key)
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplayObjectMap) LogStateMap() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("logStateMap"))
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplayObjectMap) MotionEstimationPipelineForKey(key uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("motionEstimationPipelineForKey:"), key)
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplayObjectMap) Mtl4ArchiveForKey(key uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("mtl4ArchiveForKey:"), key)
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplayObjectMap) Mtl4ArgumentTableForKey(key uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("mtl4ArgumentTableForKey:"), key)
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplayObjectMap) Mtl4BinaryFunctionForKey(key uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("mtl4BinaryFunctionForKey:"), key)
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplayObjectMap) Mtl4CommandAllocatorForKey(key uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("mtl4CommandAllocatorForKey:"), key)
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplayObjectMap) Mtl4CommandBufferForKey(key uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("mtl4CommandBufferForKey:"), key)
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplayObjectMap) Mtl4CommandQueueForKey(key uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("mtl4CommandQueueForKey:"), key)
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplayObjectMap) Mtl4CompilerForKey(key uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("mtl4CompilerForKey:"), key)
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplayObjectMap) Mtl4ComputeCommandEncoderForKey(key uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("mtl4ComputeCommandEncoderForKey:"), key)
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplayObjectMap) Mtl4MachineLearningCommandEncoderForKey(key uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("mtl4MachineLearningCommandEncoderForKey:"), key)
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplayObjectMap) Mtl4MachineLearningPipelineStateForKey(key uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("mtl4MachineLearningPipelineStateForKey:"), key)
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplayObjectMap) Mtl4OpenCommandBufferForKey(key uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("mtl4OpenCommandBufferForKey:"), key)
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplayObjectMap) Mtl4RenderCommandEncoderForKey(key uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("mtl4RenderCommandEncoderForKey:"), key)
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplayObjectMap) Mtl4fxFrameInterpolatorForKey(key uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("mtl4fxFrameInterpolatorForKey:"), key)
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplayObjectMap) Mtl4fxSpatialScalerForKey(key uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("mtl4fxSpatialScalerForKey:"), key)
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplayObjectMap) Mtl4fxTemporalDenoisedScalerForKey(key uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("mtl4fxTemporalDenoisedScalerForKey:"), key)
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplayObjectMap) Mtl4fxTemporalScalerForKey(key uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("mtl4fxTemporalScalerForKey:"), key)
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplayObjectMap) NewTemporaryArgumentTable(table objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("newTemporaryArgumentTable:"), table)
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplayObjectMap) ObjectPayloadBindingForKey(key uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("objectPayloadBindingForKey:"), key)
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplayObjectMap) ParallelRenderCommandEncoderForKey(key uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("parallelRenderCommandEncoderForKey:"), key)
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplayObjectMap) PipelineLibraryForKey(key uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("pipelineLibraryForKey:"), key)
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplayObjectMap) PresentDrawableWithKey(key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("presentDrawableWithKey:"), key)
}
func (g GTMTLReplayObjectMap) RasterizationRateMapForKey(key uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("rasterizationRateMapForKey:"), key)
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplayObjectMap) RemoveAccelerationStructureCommandEncoderForKey(key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("removeAccelerationStructureCommandEncoderForKey:"), key)
}
func (g GTMTLReplayObjectMap) RemoveAccelerationStructureForKey(key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("removeAccelerationStructureForKey:"), key)
}
func (g GTMTLReplayObjectMap) RemoveAliasableResourceForKey(key objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("removeAliasableResourceForKey:"), key)
}
func (g GTMTLReplayObjectMap) RemoveArgumentEncoderForKey(key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("removeArgumentEncoderForKey:"), key)
}
func (g GTMTLReplayObjectMap) RemoveBinaryArchiveForKey(key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("removeBinaryArchiveForKey:"), key)
}
func (g GTMTLReplayObjectMap) RemoveBinaryLibraryForKey(key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("removeBinaryLibraryForKey:"), key)
}
func (g GTMTLReplayObjectMap) RemoveBlitCommandEncoderForKey(key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("removeBlitCommandEncoderForKey:"), key)
}
func (g GTMTLReplayObjectMap) RemoveBufferForHeapKey(key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("removeBufferForHeapKey:"), key)
}
func (g GTMTLReplayObjectMap) RemoveBufferForKey(key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("removeBufferForKey:"), key)
}
func (g GTMTLReplayObjectMap) RemoveCommandBufferForKey(key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("removeCommandBufferForKey:"), key)
}
func (g GTMTLReplayObjectMap) RemoveCommandQueueForKey(key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("removeCommandQueueForKey:"), key)
}
func (g GTMTLReplayObjectMap) RemoveComputeCommandEncoderForKey(key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("removeComputeCommandEncoderForKey:"), key)
}
func (g GTMTLReplayObjectMap) RemoveComputePipelineStateForKey(key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("removeComputePipelineStateForKey:"), key)
}
func (g GTMTLReplayObjectMap) RemoveCounterSampleBuffer(buffer uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("removeCounterSampleBuffer:"), buffer)
}
func (g GTMTLReplayObjectMap) RemoveCounterSampleBufferForKey(key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("removeCounterSampleBufferForKey:"), key)
}
func (g GTMTLReplayObjectMap) RemoveDeadlineProfileForKey(key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("removeDeadlineProfileForKey:"), key)
}
func (g GTMTLReplayObjectMap) RemoveDepthStencilStateForKey(key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("removeDepthStencilStateForKey:"), key)
}
func (g GTMTLReplayObjectMap) RemoveDeviceForKey(key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("removeDeviceForKey:"), key)
}
func (g GTMTLReplayObjectMap) RemoveDynamicLibraryForKey(key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("removeDynamicLibraryForKey:"), key)
}
func (g GTMTLReplayObjectMap) RemoveEventForKey(key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("removeEventForKey:"), key)
}
func (g GTMTLReplayObjectMap) RemoveFenceForKey(key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("removeFenceForKey:"), key)
}
func (g GTMTLReplayObjectMap) RemoveFrameInterpolatorForKey(key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("removeFrameInterpolatorForKey:"), key)
}
func (g GTMTLReplayObjectMap) RemoveFunctionForKey(key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("removeFunctionForKey:"), key)
}
func (g GTMTLReplayObjectMap) RemoveFunctionHandleForKey(key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("removeFunctionHandleForKey:"), key)
}
func (g GTMTLReplayObjectMap) RemoveFunctionPointerHandleForKey(key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("removeFunctionPointerHandleForKey:"), key)
}
func (g GTMTLReplayObjectMap) RemoveFunctionPrivateArgumentForKey(key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("removeFunctionPrivateArgumentForKey:"), key)
}
func (g GTMTLReplayObjectMap) RemoveHeapForKey(key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("removeHeapForKey:"), key)
}
func (g GTMTLReplayObjectMap) RemoveIOCommandBufferForKey(key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("removeIOCommandBufferForKey:"), key)
}
func (g GTMTLReplayObjectMap) RemoveIOCommandQueueForKey(key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("removeIOCommandQueueForKey:"), key)
}
func (g GTMTLReplayObjectMap) RemoveIOScratchBufferAllocatorForKey(key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("removeIOScratchBufferAllocatorForKey:"), key)
}
func (g GTMTLReplayObjectMap) RemoveIOScratchBufferForKey(key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("removeIOScratchBufferForKey:"), key)
}
func (g GTMTLReplayObjectMap) RemoveIndirectCommandBufferForKey(key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("removeIndirectCommandBufferForKey:"), key)
}
func (g GTMTLReplayObjectMap) RemoveIndirectComputeCommandForKey(key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("removeIndirectComputeCommandForKey:"), key)
}
func (g GTMTLReplayObjectMap) RemoveIndirectRenderCommandForKey(key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("removeIndirectRenderCommandForKey:"), key)
}
func (g GTMTLReplayObjectMap) RemoveIntersectionFunctionTableForKey(key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("removeIntersectionFunctionTableForKey:"), key)
}
func (g GTMTLReplayObjectMap) RemoveLateEvalEventForKey(key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("removeLateEvalEventForKey:"), key)
}
func (g GTMTLReplayObjectMap) RemoveLibraryForKey(key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("removeLibraryForKey:"), key)
}
func (g GTMTLReplayObjectMap) RemoveLogStateForKey(key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("removeLogStateForKey:"), key)
}
func (g GTMTLReplayObjectMap) RemoveMPSExternalPluginBaseForKey(key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("removeMPSExternalPluginBaseForKey:"), key)
}
func (g GTMTLReplayObjectMap) RemoveMTL4ArgumentTableForKey(key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("removeMTL4ArgumentTableForKey:"), key)
}
func (g GTMTLReplayObjectMap) RemoveMTL4BinaryFunction(function uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("removeMTL4BinaryFunction:"), function)
}
func (g GTMTLReplayObjectMap) RemoveMTL4CommandAllocatorForKey(key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("removeMTL4CommandAllocatorForKey:"), key)
}
func (g GTMTLReplayObjectMap) RemoveMTL4CommandBufferForKey(key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("removeMTL4CommandBufferForKey:"), key)
}
func (g GTMTLReplayObjectMap) RemoveMTL4CommandQueueForKey(key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("removeMTL4CommandQueueForKey:"), key)
}
func (g GTMTLReplayObjectMap) RemoveMTL4CompilerForKey(key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("removeMTL4CompilerForKey:"), key)
}
func (g GTMTLReplayObjectMap) RemoveMTL4ComputeCommandEncoderForKey(key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("removeMTL4ComputeCommandEncoderForKey:"), key)
}
func (g GTMTLReplayObjectMap) RemoveMTL4FXFrameInterpolatorForKey(key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("removeMTL4FXFrameInterpolatorForKey:"), key)
}
func (g GTMTLReplayObjectMap) RemoveMTL4FXSpatialScalerForKey(key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("removeMTL4FXSpatialScalerForKey:"), key)
}
func (g GTMTLReplayObjectMap) RemoveMTL4FXTemporalDenoisedScalerForKey(key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("removeMTL4FXTemporalDenoisedScalerForKey:"), key)
}
func (g GTMTLReplayObjectMap) RemoveMTL4FXTemporalScalerForKey(key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("removeMTL4FXTemporalScalerForKey:"), key)
}
func (g GTMTLReplayObjectMap) RemoveMTL4MachineLearningCommandEncoderForKey(key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("removeMTL4MachineLearningCommandEncoderForKey:"), key)
}
func (g GTMTLReplayObjectMap) RemoveMTL4MachineLearningPipelineStateForKey(key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("removeMTL4MachineLearningPipelineStateForKey:"), key)
}
func (g GTMTLReplayObjectMap) RemoveMTL4OpenCommandBufferForKey(key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("removeMTL4OpenCommandBufferForKey:"), key)
}
func (g GTMTLReplayObjectMap) RemoveMTL4RenderCommandEncoderForKey(key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("removeMTL4RenderCommandEncoderForKey:"), key)
}
func (g GTMTLReplayObjectMap) RemoveMotionEstimationPipelineForKey(key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("removeMotionEstimationPipelineForKey:"), key)
}
func (g GTMTLReplayObjectMap) RemoveObjectPayloadBindingForKey(key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("removeObjectPayloadBindingForKey:"), key)
}
func (g GTMTLReplayObjectMap) RemoveParallelRenderCommandEncoderForKey(key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("removeParallelRenderCommandEncoderForKey:"), key)
}
func (g GTMTLReplayObjectMap) RemovePipelineLibraryForKey(key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("removePipelineLibraryForKey:"), key)
}
func (g GTMTLReplayObjectMap) RemoveRasterizationRateMapForKey(key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("removeRasterizationRateMapForKey:"), key)
}
func (g GTMTLReplayObjectMap) RemoveRenderCommandEncoderForKey(key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("removeRenderCommandEncoderForKey:"), key)
}
func (g GTMTLReplayObjectMap) RemoveRenderPipelineStateForKey(key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("removeRenderPipelineStateForKey:"), key)
}
func (g GTMTLReplayObjectMap) RemoveResidencySetForKey(key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("removeResidencySetForKey:"), key)
}
func (g GTMTLReplayObjectMap) RemoveResourceGroupForKey(key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("removeResourceGroupForKey:"), key)
}
func (g GTMTLReplayObjectMap) RemoveResourceGroupSPIForKey(key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("removeResourceGroupSPIForKey:"), key)
}
func (g GTMTLReplayObjectMap) RemoveResourceStateCommandEncoderForKey(key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("removeResourceStateCommandEncoderForKey:"), key)
}
func (g GTMTLReplayObjectMap) RemoveResourcesForKeys(keys objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("removeResourcesForKeys:"), keys)
}
func (g GTMTLReplayObjectMap) RemoveSamplerStateForKey(key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("removeSamplerStateForKey:"), key)
}
func (g GTMTLReplayObjectMap) RemoveSharedEventForKey(key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("removeSharedEventForKey:"), key)
}
func (g GTMTLReplayObjectMap) RemoveSpatialScalerForKey(key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("removeSpatialScalerForKey:"), key)
}
func (g GTMTLReplayObjectMap) RemoveTemporalDenoisedScalerForKey(key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("removeTemporalDenoisedScalerForKey:"), key)
}
func (g GTMTLReplayObjectMap) RemoveTemporalScalerForKey(key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("removeTemporalScalerForKey:"), key)
}
func (g GTMTLReplayObjectMap) RemoveTensorForKey(key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("removeTensorForKey:"), key)
}
func (g GTMTLReplayObjectMap) RemoveTextureForKey(key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("removeTextureForKey:"), key)
}
func (g GTMTLReplayObjectMap) RemoveTextureViewPoolForKey(key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("removeTextureViewPoolForKey:"), key)
}
func (g GTMTLReplayObjectMap) RemoveVideoCommandEncoderForKey(key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("removeVideoCommandEncoderForKey:"), key)
}
func (g GTMTLReplayObjectMap) RemoveVisibleFunctionHandleForKey(key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("removeVisibleFunctionHandleForKey:"), key)
}
func (g GTMTLReplayObjectMap) RemoveVisibleFunctionTableForKey(key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("removeVisibleFunctionTableForKey:"), key)
}
func (g GTMTLReplayObjectMap) RenderCommandEncoderForKey(key uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("renderCommandEncoderForKey:"), key)
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplayObjectMap) RenderPassDescriptorMap() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("renderPassDescriptorMap"))
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplayObjectMap) RenderPassDescriptorMapWithMemorylessSubstitutes(substitutes objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("renderPassDescriptorMapWithMemorylessSubstitutes:"), substitutes)
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplayObjectMap) RenderPipelineDescriptorMap() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("renderPipelineDescriptorMap"))
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplayObjectMap) RenderPipelineStateForKey(key uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("renderPipelineStateForKey:"), key)
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplayObjectMap) ResidencySetForKey(key uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("residencySetForKey:"), key)
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplayObjectMap) ResidencySetIfExistsForKey(key uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("residencySetIfExistsForKey:"), key)
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplayObjectMap) ResourceForKey(key uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("resourceForKey:"), key)
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplayObjectMap) ResourceGroupSPIForKey(key uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("resourceGroupSPIForKey:"), key)
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplayObjectMap) ResourceStateCommandEncoderForKey(key uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("resourceStateCommandEncoderForKey:"), key)
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplayObjectMap) ResourceStatePassDescriptorMap() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("resourceStatePassDescriptorMap"))
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplayObjectMap) ResourceViewPoolForKey(key uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("resourceViewPoolForKey:"), key)
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplayObjectMap) Resources() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("resources"))
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplayObjectMap) RestoreIndirectCommandBufferDataMap() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("restoreIndirectCommandBufferDataMap"))
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplayObjectMap) SamplerStateForKey(key uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("samplerStateForKey:"), key)
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplayObjectMap) SetAccelerationStructureForKey(structure objectivec.IObject, key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setAccelerationStructure:forKey:"), structure, key)
}
func (g GTMTLReplayObjectMap) SetAccelerationStructureCommandEncoderForKey(encoder objectivec.IObject, key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setAccelerationStructureCommandEncoder:forKey:"), encoder, key)
}
func (g GTMTLReplayObjectMap) SetArgumentEncoderForKey(encoder objectivec.IObject, key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setArgumentEncoder:forKey:"), encoder, key)
}
func (g GTMTLReplayObjectMap) SetBlitCommandEncoderForKey(encoder objectivec.IObject, key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setBlitCommandEncoder:forKey:"), encoder, key)
}
func (g GTMTLReplayObjectMap) SetBufferForHeapKey(buffer objectivec.IObject, key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setBuffer:forHeapKey:"), buffer, key)
}
func (g GTMTLReplayObjectMap) SetBufferForKey(buffer objectivec.IObject, key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setBuffer:forKey:"), buffer, key)
}
func (g GTMTLReplayObjectMap) SetCommandBufferForKey(buffer objectivec.IObject, key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setCommandBuffer:forKey:"), buffer, key)
}
func (g GTMTLReplayObjectMap) SetCommandQueueForKey(queue objectivec.IObject, key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setCommandQueue:forKey:"), queue, key)
}
func (g GTMTLReplayObjectMap) SetComputeCommandEncoderForKey(encoder objectivec.IObject, key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setComputeCommandEncoder:forKey:"), encoder, key)
}
func (g GTMTLReplayObjectMap) SetComputePipelineStateForKey(state objectivec.IObject, key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setComputePipelineState:forKey:"), state, key)
}
func (g GTMTLReplayObjectMap) SetContentRectWindowRectProperties(rect corefoundation.CGRect, rect2 corefoundation.CGRect, properties objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setContentRect:windowRect:properties:"), rect, rect2, properties)
}
func (g GTMTLReplayObjectMap) SetCounterSampleBufferForKey(buffer objectivec.IObject, key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setCounterSampleBuffer:forKey:"), buffer, key)
}
func (g GTMTLReplayObjectMap) SetDeadlineProfileForKey(profile objectivec.IObject, key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setDeadlineProfile:forKey:"), profile, key)
}
func (g GTMTLReplayObjectMap) SetDebugCommandEncoderForKey(encoder objectivec.IObject, key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setDebugCommandEncoder:forKey:"), encoder, key)
}
func (g GTMTLReplayObjectMap) SetDepthStencilStateForKey(state objectivec.IObject, key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setDepthStencilState:forKey:"), state, key)
}
func (g GTMTLReplayObjectMap) SetDeviceForKey(device objectivec.IObject, key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setDevice:forKey:"), device, key)
}
func (g GTMTLReplayObjectMap) SetDrawableForKey(drawable objectivec.IObject, key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setDrawable:forKey:"), drawable, key)
}
func (g GTMTLReplayObjectMap) SetDynamicLibraryForKey(library objectivec.IObject, key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setDynamicLibrary:forKey:"), library, key)
}
func (g GTMTLReplayObjectMap) SetDynamicLibraryForPath(library objectivec.IObject, path string) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setDynamicLibrary:forPath:"), library, unsafe.Pointer(unsafe.StringData(path+"\x00")))
}
func (g GTMTLReplayObjectMap) SetEventForKey(event objectivec.IObject, key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setEvent:forKey:"), event, key)
}
func (g GTMTLReplayObjectMap) SetFenceForKey(fence objectivec.IObject, key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setFence:forKey:"), fence, key)
}
func (g GTMTLReplayObjectMap) SetFrameInterpolatorForKey(interpolator objectivec.IObject, key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setFrameInterpolator:forKey:"), interpolator, key)
}
func (g GTMTLReplayObjectMap) SetFunctionForKey(function objectivec.IObject, key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setFunction:forKey:"), function, key)
}
func (g GTMTLReplayObjectMap) SetFunctionHandleForKey(handle objectivec.IObject, key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setFunctionHandle:forKey:"), handle, key)
}
func (g GTMTLReplayObjectMap) SetFunctionPointerHandleForKey(handle objectivec.IObject, key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setFunctionPointerHandle:forKey:"), handle, key)
}
func (g GTMTLReplayObjectMap) SetFunctionPrivateArgumentForKey(argument objectivec.IObject, key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setFunctionPrivateArgument:forKey:"), argument, key)
}
func (g GTMTLReplayObjectMap) SetHeapForKey(heap objectivec.IObject, key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setHeap:forKey:"), heap, key)
}
func (g GTMTLReplayObjectMap) SetIOCommandBufferForKey(buffer objectivec.IObject, key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setIOCommandBuffer:forKey:"), buffer, key)
}
func (g GTMTLReplayObjectMap) SetIOCommandQueueForKey(queue objectivec.IObject, key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setIOCommandQueue:forKey:"), queue, key)
}
func (g GTMTLReplayObjectMap) SetIOScratchBufferForKey(buffer objectivec.IObject, key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setIOScratchBuffer:forKey:"), buffer, key)
}
func (g GTMTLReplayObjectMap) SetIOScratchBufferAllocatorForKey(allocator objectivec.IObject, key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setIOScratchBufferAllocator:forKey:"), allocator, key)
}
func (g GTMTLReplayObjectMap) SetIndirectCommandBufferForKey(buffer objectivec.IObject, key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setIndirectCommandBuffer:forKey:"), buffer, key)
}
func (g GTMTLReplayObjectMap) SetIndirectComputeCommandForKey(command objectivec.IObject, key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setIndirectComputeCommand:forKey:"), command, key)
}
func (g GTMTLReplayObjectMap) SetIndirectRenderCommandForKey(command objectivec.IObject, key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setIndirectRenderCommand:forKey:"), command, key)
}
func (g GTMTLReplayObjectMap) SetInterfaceOrientation(orientation int64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setInterfaceOrientation:"), orientation)
}
func (g GTMTLReplayObjectMap) SetIntersectionFunctionTableForKey(table objectivec.IObject, key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setIntersectionFunctionTable:forKey:"), table, key)
}
func (g GTMTLReplayObjectMap) SetLateEvalEventForKey(event objectivec.IObject, key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setLateEvalEvent:forKey:"), event, key)
}
func (g GTMTLReplayObjectMap) SetLayerForKey(layer objectivec.IObject, key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setLayer:forKey:"), layer, key)
}
func (g GTMTLReplayObjectMap) SetLibraryForKey(library objectivec.IObject, key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setLibrary:forKey:"), library, key)
}
func (g GTMTLReplayObjectMap) SetLogStateForKey(state objectivec.IObject, key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setLogState:forKey:"), state, key)
}
func (g GTMTLReplayObjectMap) SetMPSExternalPluginBaseForKey(base objectivec.IObject, key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setMPSExternalPluginBase:forKey:"), base, key)
}
func (g GTMTLReplayObjectMap) SetMTL4ArchiveForKey(mTL4Archive objectivec.IObject, key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setMTL4Archive:forKey:"), mTL4Archive, key)
}
func (g GTMTLReplayObjectMap) SetMTL4ArgumentTableForKey(table objectivec.IObject, key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setMTL4ArgumentTable:forKey:"), table, key)
}
func (g GTMTLReplayObjectMap) SetMTL4BinaryFunctionForKey(function objectivec.IObject, key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setMTL4BinaryFunction:forKey:"), function, key)
}
func (g GTMTLReplayObjectMap) SetMTL4CommandAllocatorForKey(allocator objectivec.IObject, key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setMTL4CommandAllocator:forKey:"), allocator, key)
}
func (g GTMTLReplayObjectMap) SetMTL4CommandBufferForKey(buffer objectivec.IObject, key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setMTL4CommandBuffer:forKey:"), buffer, key)
}
func (g GTMTLReplayObjectMap) SetMTL4CommandQueueForKey(queue objectivec.IObject, key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setMTL4CommandQueue:forKey:"), queue, key)
}
func (g GTMTLReplayObjectMap) SetMTL4CompilerForKey(mTL4Compiler objectivec.IObject, key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setMTL4Compiler:forKey:"), mTL4Compiler, key)
}
func (g GTMTLReplayObjectMap) SetMTL4ComputeCommandEncoderForKey(encoder objectivec.IObject, key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setMTL4ComputeCommandEncoder:forKey:"), encoder, key)
}
func (g GTMTLReplayObjectMap) SetMTL4FXFrameInterpolatorForKey(interpolator objectivec.IObject, key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setMTL4FXFrameInterpolator:forKey:"), interpolator, key)
}
func (g GTMTLReplayObjectMap) SetMTL4FXSpatialScalerForKey(scaler objectivec.IObject, key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setMTL4FXSpatialScaler:forKey:"), scaler, key)
}
func (g GTMTLReplayObjectMap) SetMTL4FXTemporalDenoisedScalerForKey(scaler objectivec.IObject, key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setMTL4FXTemporalDenoisedScaler:forKey:"), scaler, key)
}
func (g GTMTLReplayObjectMap) SetMTL4FXTemporalScalerForKey(scaler objectivec.IObject, key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setMTL4FXTemporalScaler:forKey:"), scaler, key)
}
func (g GTMTLReplayObjectMap) SetMTL4MachineLearningCommandEncoderForKey(encoder objectivec.IObject, key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setMTL4MachineLearningCommandEncoder:forKey:"), encoder, key)
}
func (g GTMTLReplayObjectMap) SetMTL4MachineLearningPipelineStateForKey(state objectivec.IObject, key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setMTL4MachineLearningPipelineState:forKey:"), state, key)
}
func (g GTMTLReplayObjectMap) SetMTL4OpenCommandBufferForKey(buffer objectivec.IObject, key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setMTL4OpenCommandBuffer:forKey:"), buffer, key)
}
func (g GTMTLReplayObjectMap) SetMTL4RenderCommandEncoderForKey(encoder objectivec.IObject, key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setMTL4RenderCommandEncoder:forKey:"), encoder, key)
}
func (g GTMTLReplayObjectMap) SetMotionEstimationPipelineForKey(pipeline objectivec.IObject, key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setMotionEstimationPipeline:forKey:"), pipeline, key)
}
func (g GTMTLReplayObjectMap) SetObjectPayloadBindingForKey(binding objectivec.IObject, key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setObjectPayloadBinding:forKey:"), binding, key)
}
func (g GTMTLReplayObjectMap) SetParallelRenderCommandEncoderForKey(encoder objectivec.IObject, key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setParallelRenderCommandEncoder:forKey:"), encoder, key)
}
func (g GTMTLReplayObjectMap) SetPipelineLibrarySPIForKey(spi objectivec.IObject, key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setPipelineLibrarySPI:forKey:"), spi, key)
}
func (g GTMTLReplayObjectMap) SetRasterizationRateMapForKey(map_ objectivec.IObject, key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setRasterizationRateMap:forKey:"), map_, key)
}
func (g GTMTLReplayObjectMap) SetRenderCommandEncoderForKey(encoder objectivec.IObject, key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setRenderCommandEncoder:forKey:"), encoder, key)
}
func (g GTMTLReplayObjectMap) SetRenderPipelineStateForKey(state objectivec.IObject, key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setRenderPipelineState:forKey:"), state, key)
}
func (g GTMTLReplayObjectMap) SetResidencySetForKey(set objectivec.IObject, key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setResidencySet:forKey:"), set, key)
}
func (g GTMTLReplayObjectMap) SetResourceGroupSPIForKey(spi objectivec.IObject, key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setResourceGroupSPI:forKey:"), spi, key)
}
func (g GTMTLReplayObjectMap) SetResourceStateCommandEncoderForKey(encoder objectivec.IObject, key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setResourceStateCommandEncoder:forKey:"), encoder, key)
}
func (g GTMTLReplayObjectMap) SetSamplerStateForKey(state objectivec.IObject, key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setSamplerState:forKey:"), state, key)
}
func (g GTMTLReplayObjectMap) SetSharedEventForKey(event objectivec.IObject, key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setSharedEvent:forKey:"), event, key)
}
func (g GTMTLReplayObjectMap) SetSharedEventHandleForKey(handle objectivec.IObject, key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setSharedEventHandle:forKey:"), handle, key)
}
func (g GTMTLReplayObjectMap) SetSpatialScalerForKey(scaler objectivec.IObject, key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setSpatialScaler:forKey:"), scaler, key)
}
func (g GTMTLReplayObjectMap) SetTemporalDenoisedScalerForKey(scaler objectivec.IObject, key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setTemporalDenoisedScaler:forKey:"), scaler, key)
}
func (g GTMTLReplayObjectMap) SetTemporalScalerForKey(scaler objectivec.IObject, key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setTemporalScaler:forKey:"), scaler, key)
}
func (g GTMTLReplayObjectMap) SetTensorForKey(tensor objectivec.IObject, key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setTensor:forKey:"), tensor, key)
}
func (g GTMTLReplayObjectMap) SetTextureForKey(texture objectivec.IObject, key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setTexture:forKey:"), texture, key)
}
func (g GTMTLReplayObjectMap) SetTextureViewPoolForKey(pool objectivec.IObject, key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setTextureViewPool:forKey:"), pool, key)
}
func (g GTMTLReplayObjectMap) SetTextureViewPoolEntryForKey(entry objectivec.IObject, key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setTextureViewPoolEntry:forKey:"), entry, key)
}
func (g GTMTLReplayObjectMap) SetVideoCommandEncoderForKey(encoder objectivec.IObject, key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setVideoCommandEncoder:forKey:"), encoder, key)
}
func (g GTMTLReplayObjectMap) SetVisibleFunctionTableForKey(table objectivec.IObject, key uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setVisibleFunctionTable:forKey:"), table, key)
}
func (g GTMTLReplayObjectMap) SharedEventForKey(key uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("sharedEventForKey:"), key)
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplayObjectMap) SharedEventHandleForKey(key uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("sharedEventHandleForKey:"), key)
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplayObjectMap) SpatialScalerForKey(key uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("spatialScalerForKey:"), key)
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplayObjectMap) TemporalDenoisedScalerForKey(key uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("temporalDenoisedScalerForKey:"), key)
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplayObjectMap) TemporalScalerForKey(key uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("temporalScalerForKey:"), key)
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplayObjectMap) TemporalScalerMap() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("temporalScalerMap"))
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplayObjectMap) TensorForKey(key uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("tensorForKey:"), key)
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplayObjectMap) TextureForKey(key uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("textureForKey:"), key)
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplayObjectMap) TextureViewPoolEntryForKey(key uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("textureViewPoolEntryForKey:"), key)
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplayObjectMap) TextureViewPoolForKey(key uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("textureViewPoolForKey:"), key)
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplayObjectMap) TryGetTextureForKey(key uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("tryGetTextureForKey:"), key)
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplayObjectMap) UnusedResourceKeys() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("unusedResourceKeys"))
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplayObjectMap) VideoCommandEncoderForKey(key uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("videoCommandEncoderForKey:"), key)
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplayObjectMap) VisibleFunctionTableForKey(key uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("visibleFunctionTableForKey:"), key)
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplayObjectMap) WindowProperties() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("windowProperties"))
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplayObjectMap) WindowRect() corefoundation.CGRect {
	rv := objc.SendIfResponds[corefoundation.CGRect](g.ID, objc.Sel("windowRect"))
	return corefoundation.CGRect(rv)
}
func (g GTMTLReplayObjectMap) InitWithDevice(device objectivec.IObject) GTMTLReplayObjectMap {
	rv := objc.SendIfResponds[GTMTLReplayObjectMap](g.ID, objc.Sel("initWithDevice:"), device)
	return rv
}

func (g GTMTLReplayObjectMap) DefaultCommandQueue() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("defaultCommandQueue"))
	return rv
}
func (g GTMTLReplayObjectMap) SetDefaultCommandQueue(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setDefaultCommandQueue:"), value)
}
func (g GTMTLReplayObjectMap) DefaultCommandQueue4() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("defaultCommandQueue4"))
	return rv
}
func (g GTMTLReplayObjectMap) SetDefaultCommandQueue4(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setDefaultCommandQueue4:"), value)
}
func (g GTMTLReplayObjectMap) DefaultCompiler() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("defaultCompiler"))
	return rv
}
func (g GTMTLReplayObjectMap) SetDefaultCompiler(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setDefaultCompiler:"), value)
}
func (g GTMTLReplayObjectMap) DefaultDevice() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("defaultDevice"))
	return rv
}
func (g GTMTLReplayObjectMap) EncodedCommandBuffers() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("encodedCommandBuffers"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (g GTMTLReplayObjectMap) SetEncodedCommandBuffers(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setEncodedCommandBuffers:"), value)
}
func (g GTMTLReplayObjectMap) GlobalResourceResidencySet() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("globalResourceResidencySet"))
	return rv
}
func (g GTMTLReplayObjectMap) SetGlobalResourceResidencySet(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setGlobalResourceResidencySet:"), value)
}

// CommitCommandBuffersMtl4 is a synchronous wrapper around [GTMTLReplayObjectMap.CommitCommandBuffersMtl4CompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (g GTMTLReplayObjectMap) CommitCommandBuffersMtl4(ctx context.Context, buffers *GTMTLReplayController) error {
	done := objcresult.New(func(errp *error) {
		if *errp != nil {
			if rel, ok := (*errp).(interface{ Release() }); ok {
				rel.Release()
			}
		}
	})
	g.CommitCommandBuffersMtl4CompletionHandler(buffers, func(err error) {
		done.Deliver(&err)
	})
	_errp, _err := done.Wait(ctx, nil)
	if _err != nil {
		return _err
	}
	return *_errp
}
