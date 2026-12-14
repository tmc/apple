# Upgrading the Swift module from v0.7.0-beta.2 to v0.8.0

The Foundation Data and CryptoKit AES-GCM operations in the
[support table](README.md#supported-operations) retain their beta signatures.
The v0.8.0 candidate adds `cryptokit.NewAESGCMNonceChecked`,
`(*cryptokit.AESGCMSealedBox).CombinedChecked` and `cryptokit.ErrNoCombined`.
Prefer the checked forms when an operation can fail. See the
[executable examples](cryptokit/example_darwin_arm64_test.go).

The Swift module still requires Go 1.27 and targets Darwin arm64. Use the
published `github.com/tmc/apple` v0.7.0 parent. The parent and Swift
module have separate tags. The version in this guide is a release target.

## What changed

`apidiff -m -incompatible` reports 161 incompatible items against
`swift/v0.7.0-beta.2`. All are in Metal and Network. A namespace method
and a package function count separately. For new code, see the supported
[TCP loopback](README.md#tcp-loopback), [Metal](README.md#metal) and
[FoundationModels](foundationmodels/README.md) workflows. The new helpers
are additive.

| Package | Changed | Removed | Total |
| --- | ---: | ---: | ---: |
| Metal | 110 | 9 | 119 |
| Network | 6 | 36 | 42 |
| Total | 116 | 45 | 161 |

## Network

### Replace 17 NWParameters builders

The beta `With…` methods returned `(*NWParameters, error)`. The related
setters below mutate the receiver. Use `Copy` when another caller needs
the original. Check the copy for nil and close it after use. Only
`SetAllowUltraConstrainedPaths` returns an error. The other setters can
return silently on failure. Verify the property when it matters, or keep
the beta if you need a checked operation that has no equivalent.

```go
func prohibitExpensive(p *network.NWParameters) (*network.NWParameters, error) {
	q := p.Copy()
	if q == nil {
		return nil, errors.New("copy network parameters")
	}
	q.SetProhibitExpensivePaths(true)
	if !q.ProhibitExpensivePaths() {
		q.Close()
		return nil, errors.New("could not prohibit expensive paths")
	}
	return q, nil // The caller closes q.
}
```

| Removed method on `*NWParameters` | Related operation in v0.8.0 |
| --- | --- |
| `WithConstrainedPathsProhibited` | `SetProhibitConstrainedPaths` |
| `WithDnssecValidationRequired` | `SetRequiresDNSSECValidation` |
| `WithExpensivePathsProhibited` | `SetProhibitExpensivePaths` |
| `WithExpiredDNSBehavior` | `SetExpiredDNSBehavior` |
| `WithFastOpenAllowed` | `SetAllowFastOpen` |
| `WithLocalEndpoint` | `SetRequiredLocalEndpoint` |
| `WithLocalEndpointReuseAllowed` | `SetAllowLocalEndpointReuse` |
| `WithLocalOnly` | `SetAcceptLocalOnly` |
| `WithLocalPort` | No port-only setter. `SetRequiredLocalEndpoint` needs a complete endpoint. |
| `WithMultipathServiceType` | `SetMultipathServiceType` |
| `WithNoProxiesPreferred` | `SetPreferNoProxies` |
| `WithPeerToPeerIncluded` | `SetIncludePeerToPeer` |
| `WithProhibitedInterfaces` | No equivalent. A required interface has different semantics. |
| `WithRequiredInterface` | `SetRequiredInterface` |
| `WithRequiredInterfaceType` | `SetRequiredInterfaceType` |
| `WithServiceClass` | `SetServiceClass` |
| `WithUltraConstrainedPathsAllowed` | `SetAllowUltraConstrainedPaths` on macOS 26 or later. Check its error. |

### Use four value enums

These types now have underlying type `uint8`. Use named constants, pass
values and compare with `==`. Remove handle management, including `Close`.
Avoid converting stored Swift tags directly to the Go enum. The generated
code maps Go values to the corresponding Swift cases.

| Type | Example constant |
| --- | --- |
| `NWPathLinkQuality` | `NWPathLinkQualityGood` |
| `QUICStreamDirectionality` | `QUICStreamDirectionalityBidirectional` |
| `QUICStreamInitiator` | `QUICStreamInitiatorClient` |
| `TLSPeerAuthentication` | `TLSPeerAuthenticationRequired` |

Each row also loses four entry points. For a type `T`, replace `TEqual`
and `TType.Equal` with value comparison. `TType.SwiftType` and
`TType.AdoptSwiftValue` have no value-enum equivalent. This accounts
for 16 removals.

| Removed equality helpers | Removed metadata helpers |
| --- | --- |
| `NWPathLinkQualityEqual`, `NWPathLinkQualityType.Equal` | `NWPathLinkQualityType.SwiftType`, `NWPathLinkQualityType.AdoptSwiftValue` |
| `QUICStreamDirectionalityEqual`, `QUICStreamDirectionalityType.Equal` | `QUICStreamDirectionalityType.SwiftType`, `QUICStreamDirectionalityType.AdoptSwiftValue` |
| `QUICStreamInitiatorEqual`, `QUICStreamInitiatorType.Equal` | `QUICStreamInitiatorType.SwiftType`, `QUICStreamInitiatorType.AdoptSwiftValue` |
| `TLSPeerAuthenticationEqual`, `TLSPeerAuthenticationType.Equal` | `TLSPeerAuthenticationType.SwiftType`, `TLSPeerAuthenticationType.AdoptSwiftValue` |

Two methods now take a `TLSPeerAuthentication` value instead of a pointer.
Pass an explicit constant. A nil argument has no equivalent. Keep checking
the error and close the returned value on success.

| Method | Result |
| --- | --- |
| `(*TLS).PeerAuthentication` | `(*TLS, error)` |
| `(*QUICTLS).PeerAuthentication` | `(*QUIC, error)` |

Three accessors disappeared with no direct replacement. Code that needs
`(*NWPath).LinkQuality`, `(*QUICStream2[ApplicationProtocol]).Directionality`
or `(*QUICStream2[ApplicationProtocol]).Initiator` should retain the beta
or source those properties elsewhere. The enum constants alone cannot
report a live connection's state.

## Metal

Use `m` for `github.com/tmc/apple/metal` and `sm` for
`github.com/tmc/apple/swift/metal`. Pass live Objective-C wrappers from
the parent module and keep them alive through the call. For arrays, build
a slice of the exact element type. A slice of concrete types does not
satisfy a slice of interfaces. Preserve nil only where an argument is
optional.

For example, pass the buffer itself to `MTLBlitCommandEncoderFill`.
The beta accepted a raw object ID as its second argument.

```go
func fill(lib *sm.Library, enc m.MTLBlitCommandEncoder, dst m.MTLBuffer, n int) error {
	return lib.MTLBlitCommandEncoderFill(enc, dst, [2]int{0, n}, 0)
}
```

For operations documented as returning an owned Objective-C object,
release each nonzero result once with `swiftobjc.Release(uintptr(obj.GetID()))`.
Check for a non-nil object and nonzero ID before scheduling cleanup, even
when the operation also returns an error. Borrowed arguments stay with
their owner. See the [compiler test](metal/owned_result_darwin_arm64_test.go)
for a complete example with an autorelease pool.

### Move four structs to the parent module

| Removed Swift type | Replacement | Field migration |
| --- | --- | --- |
| `MTLOrigin` | `m.MTLOrigin` | `Lane0…2` become `X, Y, Z` |
| `MTLScissorRect` | `m.MTLScissorRect` | `Lane0…3` become `X, Y, Width, Height` |
| `MTLSize` | `m.MTLSize` | `Lane0…2` become `Width, Height, Depth` |
| `MTLSamplePosition` | `m.MTLSamplePosition` | Keep `X, Y` as `float32` |

Validate that the old signed lanes are nonnegative before converting to
`uint`. Use named fields in literals.

### Handle errors from 12 rasterization constructors

Each pair takes `m.MTLSize` as its first argument. Check the new error
result before using the returned `*sm.MTLRasterizationRateMapDescriptor`.
Close the descriptor when done.

| Method on `MTLRasterizationRateMapDescriptorType` | Package function |
| --- | --- |
| `NewScreenSize` | `NewMTLRasterizationRateMapDescriptorScreenSize` |
| `NewScreenSizeLabel` | `NewMTLRasterizationRateMapDescriptorScreenSizeLabel` |
| `NewScreenSizeLayer` | `NewMTLRasterizationRateMapDescriptorScreenSizeLayer` |
| `NewScreenSizeLayerLabel` | `NewMTLRasterizationRateMapDescriptorScreenSizeLayerLabel` |
| `NewScreenSizeLayers` | `NewMTLRasterizationRateMapDescriptorScreenSizeLayers` |
| `NewScreenSizeLayersLabel` | `NewMTLRasterizationRateMapDescriptorScreenSizeLayersLabel` |

### Rename five asynchronous compiler methods

The following pairs resolve the same Swift symbols across both versions.
Use the `Async` method on `*sm.Library` with `context.Context` first.
The shorter method without that suffix is the synchronous overload.
Replace raw arguments and results with the types shown for the corresponding
synchronous call in the next section.

| Removed method | Use instead |
| --- | --- |
| `MTL4CompilerMakeBinaryFunctionDescriptorCompilerTaskOptionsBorrowedObjcObjectOptionalBorrowedObjcObject` | `MTL4CompilerMakeBinaryFunctionDescriptorCompilerTaskOptionsAsync` |
| `MTL4CompilerMakeComputePipelineStateDescriptorDynamicLinkingDescriptorCompilerTaskOptionsBorrowedObjcObjectOptionalBorrowedObjcObjectOptionalBorrowedObjcObject` | `MTL4CompilerMakeComputePipelineStateDescriptorDynamicLinkingDescriptorCompilerTaskOptionsAsync` |
| `MTL4CompilerMakeMachineLearningPipelineStateDescriptorBorrowedObjcObject` | `MTL4CompilerMakeMachineLearningPipelineStateDescriptorAsync` |
| `MTL4CompilerMakeRenderPipelineStateBySpecializationDescriptorPipelineBorrowedObjcObjectBorrowedObjcObject` | `MTL4CompilerMakeRenderPipelineStateBySpecializationDescriptorPipelineAsync` |
| `MTL4CompilerMakeRenderPipelineStateDescriptorDynamicLinkingDescriptorCompilerTaskOptionsBorrowedObjcObjectOptionalBorrowedObjcObjectOptionalBorrowedObjcObject` | `MTL4CompilerMakeRenderPipelineStateDescriptorDynamicLinkingDescriptorCompilerTaskOptionsAsync` |

### Update 98 other Metal signatures

All rows below refer to methods on `*sm.Library`. Parameter numbers start
at 1, excluding the Go receiver and counting `context.Context` when present.
Only changed parameters and results appear. Leave the other types intact.
For instance, `MTL4MachineLearningPipelineDescriptorSetInputDimensions`
still takes `[]uintptr` for dimensions.

| Method | Parameter or result changes |
| --- | --- |
| `MTL4ArchiveMakeComputePipelineState` | 1 `uintptr` → `m.MTL4Archive`<br>2 `uintptr` → `m.IMTL4ComputePipelineDescriptor`<br>3 `uintptr` → `m.IMTL4PipelineStageDynamicLinkingDescriptor`<br>Result `(uintptr, error)` → `(m.MTLComputePipelineState, error)` |
| `MTL4ArchiveMakeRenderPipelineState` | 1 `uintptr` → `m.MTL4Archive`<br>2 `uintptr` → `m.IMTL4PipelineDescriptor`<br>3 `uintptr` → `m.IMTL4RenderPipelineDynamicLinkingDescriptor`<br>Result `(uintptr, error)` → `(m.MTLRenderPipelineState, error)` |
| `MTL4CommandBufferResolveCounterHeap` | 2 `uintptr` → `m.MTL4CounterHeap`<br>5 `uintptr` → `m.MTLFence`<br>6 `uintptr` → `m.MTLFence` |
| `MTL4CommandBufferUseResidencySets` | 2 `[]uintptr` → `[]m.MTLResidencySet` |
| `MTL4CommandQueueAddResidencySets` | 2 `[]uintptr` → `[]m.MTLResidencySet` |
| `MTL4CommandQueueCommit` | 2 `[]uintptr` → `[]m.MTL4CommandBuffer`<br>3 `uintptr` → `m.IMTL4CommitOptions` |
| `MTL4CommandQueueRemoveResidencySets` | 2 `[]uintptr` → `[]m.MTLResidencySet` |
| `MTL4CompilerMakeBinaryFunctionDescriptorCompilerTaskOptions` | 1 `uintptr` → `m.MTL4Compiler`<br>2 `uintptr` → `m.IMTL4BinaryFunctionDescriptor`<br>3 `uintptr` → `m.IMTL4CompilerTaskOptions`<br>Result `(uintptr, error)` → `(m.MTL4BinaryFunction, error)` |
| `MTL4CompilerMakeComputePipelineStateDescriptorDynamicLinkingDescriptorCompilerTaskOptions` | 1 `uintptr` → `m.MTL4Compiler`<br>2 `uintptr` → `m.IMTL4ComputePipelineDescriptor`<br>3 `uintptr` → `m.IMTL4PipelineStageDynamicLinkingDescriptor`<br>4 `uintptr` → `m.IMTL4CompilerTaskOptions`<br>Result `(uintptr, error)` → `(m.MTLComputePipelineState, error)` |
| `MTL4CompilerMakeDynamicLibraryLibrary` | 2 `uintptr` → `m.MTL4Compiler`<br>3 `uintptr` → `m.MTLLibrary`<br>Result `(uintptr, error)` → `(m.MTLDynamicLibrary, error)` |
| `MTL4CompilerMakeDynamicLibraryURL` | 2 `uintptr` → `m.MTL4Compiler`<br>Result `(uintptr, error)` → `(m.MTLDynamicLibrary, error)` |
| `MTL4CompilerMakeLibrary` | 2 `uintptr` → `m.MTL4Compiler`<br>3 `uintptr` → `m.IMTL4LibraryDescriptor`<br>Result `(uintptr, error)` → `(m.MTLLibrary, error)` |
| `MTL4CompilerMakeMachineLearningPipelineStateDescriptor` | 1 `uintptr` → `m.MTL4Compiler`<br>2 `uintptr` → `m.IMTL4MachineLearningPipelineDescriptor`<br>Result `(uintptr, error)` → `(m.MTL4MachineLearningPipelineState, error)` |
| `MTL4CompilerMakeRenderPipelineStateBySpecializationDescriptorPipeline` | 1 `uintptr` → `m.MTL4Compiler`<br>2 `uintptr` → `m.IMTL4PipelineDescriptor`<br>3 `uintptr` → `m.MTLRenderPipelineState`<br>Result `(uintptr, error)` → `(m.MTLRenderPipelineState, error)` |
| `MTL4CompilerMakeRenderPipelineStateDescriptorDynamicLinkingDescriptorCompilerTaskOptions` | 1 `uintptr` → `m.MTL4Compiler`<br>2 `uintptr` → `m.IMTL4PipelineDescriptor`<br>3 `uintptr` → `m.IMTL4RenderPipelineDynamicLinkingDescriptor`<br>4 `uintptr` → `m.IMTL4CompilerTaskOptions`<br>Result `(uintptr, error)` → `(m.MTLRenderPipelineState, error)` |
| `MTL4ComputeCommandEncoderCopyCommands` | 2 `uintptr` → `m.MTLIndirectCommandBuffer`<br>4 `uintptr` → `m.MTLIndirectCommandBuffer` |
| `MTL4ComputeCommandEncoderExecuteCommands` | 2 `uintptr` → `m.MTLIndirectCommandBuffer` |
| `MTL4ComputeCommandEncoderFill` | 2 `uintptr` → `m.MTLBuffer` |
| `MTL4ComputeCommandEncoderOptimizeCommands` | 2 `uintptr` → `m.MTLIndirectCommandBuffer` |
| `MTL4ComputeCommandEncoderResetCommands` | 2 `uintptr` → `m.MTLIndirectCommandBuffer` |
| `MTL4MachineLearningPipelineDescriptorSetInputDimensions` | 1 `uintptr` → `m.IMTL4MachineLearningPipelineDescriptor` |
| `MTL4RenderCommandEncoderExecuteCommands` | 2 `uintptr` → `m.MTLIndirectCommandBuffer` |
| `MTL4RenderPassDescriptorSamplePositions` | 1 `uintptr` → `m.IMTL4RenderPassDescriptor`<br>Result `([]MTLSamplePosition, error)` → `([]m.MTLSamplePosition, error)` |
| `MTLAccelerationStructureCommandEncoderUseHeaps` | 2 `[]uintptr` → `[]m.MTLHeap` |
| `MTLAccelerationStructureCommandEncoderUseResources` | 2 `[]uintptr` → `[]m.MTLResource` |
| `MTLArgumentEncoderSetBuffers` | 2 `[]uintptr` → `[]m.MTLBuffer` |
| `MTLArgumentEncoderSetDepthStencilStates` | 2 `[]uintptr` → `[]m.MTLDepthStencilState` |
| `MTLArgumentEncoderSetIndirectCommandBuffers` | 2 `[]uintptr` → `[]m.MTLIndirectCommandBuffer` |
| `MTLArgumentEncoderSetIntersectionFunctionTables` | 2 `[]uintptr` → `[]m.MTLIntersectionFunctionTable` |
| `MTLArgumentEncoderSetRenderPipelineStates` | 2 `[]uintptr` → `[]m.MTLRenderPipelineState` |
| `MTLArgumentEncoderSetSamplerStates` | 2 `[]uintptr` → `[]m.MTLSamplerState` |
| `MTLArgumentEncoderSetTextures` | 2 `[]uintptr` → `[]m.MTLTexture` |
| `MTLArgumentEncoderSetVisibleFunctionTables` | 2 `[]uintptr` → `[]m.MTLVisibleFunctionTable` |
| `MTLBlitCommandEncoderCopyIndirectCommandBuffer` | 2 `uintptr` → `m.MTLIndirectCommandBuffer`<br>4 `uintptr` → `m.MTLIndirectCommandBuffer` |
| `MTLBlitCommandEncoderFill` | 2 `uintptr` → `m.MTLBuffer` |
| `MTLBlitCommandEncoderOptimizeIndirectCommandBuffer` | 2 `uintptr` → `m.MTLIndirectCommandBuffer` |
| `MTLBlitCommandEncoderResetCommandsInBuffer` | 2 `uintptr` → `m.MTLIndirectCommandBuffer` |
| `MTLBlitCommandEncoderResolveCounters` | 2 `uintptr` → `m.MTLCounterSampleBuffer`<br>4 `uintptr` → `m.MTLBuffer` |
| `MTLCommandBufferUseResidencySets` | 2 `[]uintptr` → `[]m.MTLResidencySet` |
| `MTLCommandQueueAddResidencySets` | 2 `[]uintptr` → `[]m.MTLResidencySet` |
| `MTLCommandQueueRemoveResidencySets` | 2 `[]uintptr` → `[]m.MTLResidencySet` |
| `MTLComputeCommandEncoderMemoryBarrier` | 2 `[]uintptr` → `[]m.MTLResource` |
| `MTLComputeCommandEncoderSetBuffersOffsetsAttributeStrides` | 2 `[]uintptr` → `[]m.MTLBuffer` |
| `MTLComputeCommandEncoderSetBuffersOffsetsRange` | 2 `[]uintptr` → `[]m.MTLBuffer` |
| `MTLComputeCommandEncoderSetIntersectionFunctionTables` | 2 `[]uintptr` → `[]m.MTLIntersectionFunctionTable` |
| `MTLComputeCommandEncoderSetSamplerStatesLodMinClamps` | 2 `[]uintptr` → `[]m.MTLSamplerState` |
| `MTLComputeCommandEncoderSetSamplerStatesRange` | 2 `[]uintptr` → `[]m.MTLSamplerState` |
| `MTLComputeCommandEncoderSetTextures` | 2 `[]uintptr` → `[]m.MTLTexture` |
| `MTLComputeCommandEncoderSetVisibleFunctionTables` | 2 `[]uintptr` → `[]m.MTLVisibleFunctionTable` |
| `MTLComputeCommandEncoderUseHeaps` | 2 `[]uintptr` → `[]m.MTLHeap` |
| `MTLComputeCommandEncoderUseResources` | 2 `[]uintptr` → `[]m.MTLResource` |
| `MTLDeviceGetDefaultSamplePositions` | 1 `uintptr` → `m.MTLDevice`<br>Result `([]MTLSamplePosition, error)` → `([]m.MTLSamplePosition, error)` |
| `MTLDeviceSampleTimestamps` | 1 `uintptr` → `m.MTLDevice` |
| `MTLFunctionConstantValuesSetConstantValues` | 1 `uintptr` → `m.IMTLFunctionConstantValues` |
| `MTLIntersectionFunctionTableSetBuffers` | 2 `[]uintptr` → `[]m.MTLBuffer` |
| `MTLIntersectionFunctionTableSetFunctions` | 2 `[]uintptr` → `[]m.MTLFunctionHandle` |
| `MTLIntersectionFunctionTableSetVisibleFunctionTables` | 2 `[]uintptr` → `[]m.MTLVisibleFunctionTable` |
| `MTLLogicalToPhysicalColorAttachmentMapGetAt` | 1 `uintptr` → `m.IMTLLogicalToPhysicalColorAttachmentMap` |
| `MTLLogicalToPhysicalColorAttachmentMapSetAt` | 1 `uintptr` → `m.IMTLLogicalToPhysicalColorAttachmentMap` |
| `MTLRasterizationRateSampleArrayGetAt` | 1 `uintptr` → `m.IMTLRasterizationRateSampleArray` |
| `MTLRasterizationRateSampleArraySetAt` | 1 `uintptr` → `m.IMTLRasterizationRateSampleArray` |
| `MTLRenderCommandEncoderExecuteCommandsInBufferIndirectBuffer` | 2 `uintptr` → `m.MTLIndirectCommandBuffer`<br>3 `uintptr` → `m.MTLBuffer` |
| `MTLRenderCommandEncoderExecuteCommandsInBufferRange` | 2 `uintptr` → `m.MTLIndirectCommandBuffer` |
| `MTLRenderCommandEncoderMemoryBarrier` | 2 `[]uintptr` → `[]m.MTLResource` |
| `MTLRenderCommandEncoderSetFragmentBuffers` | 2 `[]uintptr` → `[]m.MTLBuffer` |
| `MTLRenderCommandEncoderSetFragmentIntersectionFunctionTables` | 2 `[]uintptr` → `[]m.MTLIntersectionFunctionTable` |
| `MTLRenderCommandEncoderSetFragmentSamplerStatesLodMinClamps` | 2 `[]uintptr` → `[]m.MTLSamplerState` |
| `MTLRenderCommandEncoderSetFragmentSamplerStatesRange` | 2 `[]uintptr` → `[]m.MTLSamplerState` |
| `MTLRenderCommandEncoderSetFragmentTextures` | 2 `[]uintptr` → `[]m.MTLTexture` |
| `MTLRenderCommandEncoderSetFragmentVisibleFunctionTables` | 2 `[]uintptr` → `[]m.MTLVisibleFunctionTable` |
| `MTLRenderCommandEncoderSetMeshBuffers` | 2 `[]uintptr` → `[]m.MTLBuffer` |
| `MTLRenderCommandEncoderSetMeshSamplerStatesLodMinClamps` | 2 `[]uintptr` → `[]m.MTLSamplerState` |
| `MTLRenderCommandEncoderSetMeshSamplerStatesRange` | 2 `[]uintptr` → `[]m.MTLSamplerState` |
| `MTLRenderCommandEncoderSetMeshTextures` | 2 `[]uintptr` → `[]m.MTLTexture` |
| `MTLRenderCommandEncoderSetObjectBuffers` | 2 `[]uintptr` → `[]m.MTLBuffer` |
| `MTLRenderCommandEncoderSetObjectSamplerStatesLodMinClamps` | 2 `[]uintptr` → `[]m.MTLSamplerState` |
| `MTLRenderCommandEncoderSetObjectSamplerStatesRange` | 2 `[]uintptr` → `[]m.MTLSamplerState` |
| `MTLRenderCommandEncoderSetObjectTextures` | 2 `[]uintptr` → `[]m.MTLTexture` |
| `MTLRenderCommandEncoderSetTileIntersectionFunctionTables` | 2 `[]uintptr` → `[]m.MTLIntersectionFunctionTable` |
| `MTLRenderCommandEncoderSetTileVisibleFunctionTables` | 2 `[]uintptr` → `[]m.MTLVisibleFunctionTable` |
| `MTLRenderCommandEncoderSetVertexBuffersOffsetsAttributeStrides` | 2 `[]uintptr` → `[]m.MTLBuffer` |
| `MTLRenderCommandEncoderSetVertexBuffersOffsetsRange` | 2 `[]uintptr` → `[]m.MTLBuffer` |
| `MTLRenderCommandEncoderSetVertexIntersectionFunctionTables` | 2 `[]uintptr` → `[]m.MTLIntersectionFunctionTable` |
| `MTLRenderCommandEncoderSetVertexSamplerStatesLodMinClamps` | 2 `[]uintptr` → `[]m.MTLSamplerState` |
| `MTLRenderCommandEncoderSetVertexSamplerStatesRange` | 2 `[]uintptr` → `[]m.MTLSamplerState` |
| `MTLRenderCommandEncoderSetVertexTextures` | 2 `[]uintptr` → `[]m.MTLTexture` |
| `MTLRenderCommandEncoderSetVertexVisibleFunctionTables` | 2 `[]uintptr` → `[]m.MTLVisibleFunctionTable` |
| `MTLRenderCommandEncoderUseHeaps` | 2 `[]uintptr` → `[]m.MTLHeap` |
| `MTLRenderCommandEncoderUseResources` | 2 `[]uintptr` → `[]m.MTLResource` |
| `MTLRenderPassDescriptorGetSamplePositions` | 1 `uintptr` → `m.IMTLRenderPassDescriptor`<br>Result `([]MTLSamplePosition, error)` → `([]m.MTLSamplePosition, error)` |
| `MTLRenderPassDescriptorSetSamplePositions` | 1 `uintptr` → `m.IMTLRenderPassDescriptor`<br>2 `[]MTLSamplePosition` → `[]m.MTLSamplePosition` |
| `MTLResidencySetAddAllocations` | 2 `[]uintptr` → `[]m.MTLAllocation` |
| `MTLResidencySetRemoveAllocations` | 2 `[]uintptr` → `[]m.MTLAllocation` |
| `MTLResourceViewPoolCopyResourceViews` | 1 `uintptr` → `m.MTLResourceViewPool`<br>2 `uintptr` → `m.MTLResourceViewPool` |
| `MTLTextureMakeTextureView` | 1 `uintptr` → `m.MTLTexture`<br>Result `(uintptr, error)` → `(m.MTLTexture, error)` |
| `MTLTextureViewDescriptorLevelRange` | 1 `uintptr` → `m.IMTLTextureViewDescriptor` |
| `MTLTextureViewDescriptorSliceRange` | 1 `uintptr` → `m.IMTLTextureViewDescriptor` |
| `MTLVisibleFunctionTableSetFunctions` | 2 `[]uintptr` → `[]m.MTLFunctionHandle` |

## Reproduce the API comparison

Run on Darwin arm64 with Go 1.27 from the repository root. Use
`golang.org/x/exp/cmd/apidiff` at `v0.0.0-20260824195058-e88cd73687aa`.
The beta uses its own module requirements. Both snapshots must resolve
without a workspace or local replacements.

```sh
set -eu
scratch=$(mktemp -d)
trap 'find "$scratch" -depth -delete' EXIT
export GOWORK=off CGO_ENABLED=0 GOFLAGS=-mod=readonly
git archive -o "$scratch/beta.tar" swift/v0.7.0-beta.2 swift
tar -xf "$scratch/beta.tar" -C "$scratch"
module=github.com/tmc/apple/swift
(cd "$scratch/swift" && apidiff -m -w "$scratch/beta.api" "$module")
(cd swift && apidiff -m -w "$scratch/current.api" "$module")
apidiff -m -incompatible "$scratch/beta.api" "$scratch/current.api"
```
