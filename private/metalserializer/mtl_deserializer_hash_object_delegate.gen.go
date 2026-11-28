// Code generated from Apple documentation for metalserializer. DO NOT EDIT.

package metalserializer

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MTLDeserializerHashObjectDelegate] class.
var (
	_MTLDeserializerHashObjectDelegateClass     MTLDeserializerHashObjectDelegateClass
	_MTLDeserializerHashObjectDelegateClassOnce sync.Once
)

func getMTLDeserializerHashObjectDelegateClass() MTLDeserializerHashObjectDelegateClass {
	_MTLDeserializerHashObjectDelegateClassOnce.Do(func() {
		_MTLDeserializerHashObjectDelegateClass = MTLDeserializerHashObjectDelegateClass{class: objc.GetClass("_MTLDeserializerHashObjectDelegate")}
	})
	return _MTLDeserializerHashObjectDelegateClass
}

// GetMTLDeserializerHashObjectDelegateClass returns the class object for _MTLDeserializerHashObjectDelegate.
func GetMTLDeserializerHashObjectDelegateClass() MTLDeserializerHashObjectDelegateClass {
	return getMTLDeserializerHashObjectDelegateClass()
}

type MTLDeserializerHashObjectDelegateClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (mc MTLDeserializerHashObjectDelegateClass) Class() objc.Class {
	return mc.class
}

// Alloc allocates memory for a new instance of the class.
func (mc MTLDeserializerHashObjectDelegateClass) Alloc() MTLDeserializerHashObjectDelegate {
	rv := objc.SendIfResponds[MTLDeserializerHashObjectDelegate](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [MTLDeserializerHashObjectDelegate.DeleteArgumentBufferLayoutForReference]
//   - [MTLDeserializerHashObjectDelegate.DeleteArgumentEncoderForReference]
//   - [MTLDeserializerHashObjectDelegate.DeleteBufferForReference]
//   - [MTLDeserializerHashObjectDelegate.DeleteCommandQueueForReference]
//   - [MTLDeserializerHashObjectDelegate.DeleteComputePipelineStateForReference]
//   - [MTLDeserializerHashObjectDelegate.DeleteDepthStencilStateForReference]
//   - [MTLDeserializerHashObjectDelegate.DeleteEventForReference]
//   - [MTLDeserializerHashObjectDelegate.DeleteFenceForReference]
//   - [MTLDeserializerHashObjectDelegate.DeleteFunctionForReference]
//   - [MTLDeserializerHashObjectDelegate.DeleteHeapForReference]
//   - [MTLDeserializerHashObjectDelegate.DeleteRenderPipelineStateForReference]
//   - [MTLDeserializerHashObjectDelegate.DeleteResourceForReference]
//   - [MTLDeserializerHashObjectDelegate.DeleteSamplerStateForReference]
//   - [MTLDeserializerHashObjectDelegate.DeleteTextureForReference]
//   - [MTLDeserializerHashObjectDelegate.FunctionWithFunctionRef]
//   - [MTLDeserializerHashObjectDelegate.GetArgumentBufferLayoutForReference]
//   - [MTLDeserializerHashObjectDelegate.GetArgumentEncoderForReference]
//   - [MTLDeserializerHashObjectDelegate.GetBufferForReference]
//   - [MTLDeserializerHashObjectDelegate.GetCommandQueueForReference]
//   - [MTLDeserializerHashObjectDelegate.GetComputePipelineStateForReference]
//   - [MTLDeserializerHashObjectDelegate.GetDepthStencilStateForReference]
//   - [MTLDeserializerHashObjectDelegate.GetEventForReference]
//   - [MTLDeserializerHashObjectDelegate.GetFenceForReference]
//   - [MTLDeserializerHashObjectDelegate.GetFunctionForReference]
//   - [MTLDeserializerHashObjectDelegate.GetHeapForReference]
//   - [MTLDeserializerHashObjectDelegate.GetRenderPipelineStateForReference]
//   - [MTLDeserializerHashObjectDelegate.GetResourceForReference]
//   - [MTLDeserializerHashObjectDelegate.GetSamplerStateForReference]
//   - [MTLDeserializerHashObjectDelegate.GetTextureForReference]
//   - [MTLDeserializerHashObjectDelegate.RegisterArgumentBufferLayoutForReferenceArgumentBufferLayout]
//   - [MTLDeserializerHashObjectDelegate.RegisterArgumentEncoderForReferenceArgumentEncoder]
//   - [MTLDeserializerHashObjectDelegate.RegisterBufferForReferenceBuffer]
//   - [MTLDeserializerHashObjectDelegate.RegisterCommandQueueForReferenceCommandQueue]
//   - [MTLDeserializerHashObjectDelegate.RegisterComputePipelineStateForReferenceComputePipeline]
//   - [MTLDeserializerHashObjectDelegate.RegisterDepthStencilStateForReferenceDepthStencil]
//   - [MTLDeserializerHashObjectDelegate.RegisterEventForReferenceEvent]
//   - [MTLDeserializerHashObjectDelegate.RegisterFenceForReferenceFence]
//   - [MTLDeserializerHashObjectDelegate.RegisterFunctionForReferenceFunction]
//   - [MTLDeserializerHashObjectDelegate.RegisterHeapForReferenceHeap]
//   - [MTLDeserializerHashObjectDelegate.RegisterRenderPipelineStateForReferenceRenderPipeline]
//   - [MTLDeserializerHashObjectDelegate.RegisterSamplerStateForReferenceSampler]
//   - [MTLDeserializerHashObjectDelegate.RegisterTextureForReferenceTexture]
//   - [MTLDeserializerHashObjectDelegate.DebugDescription]
//   - [MTLDeserializerHashObjectDelegate.Description]
//   - [MTLDeserializerHashObjectDelegate.Hash]
//   - [MTLDeserializerHashObjectDelegate.Superclass]
type MTLDeserializerHashObjectDelegate struct {
	objectivec.Object
}

// MTLDeserializerHashObjectDelegateFromID constructs a [MTLDeserializerHashObjectDelegate] from an objc.ID.
func MTLDeserializerHashObjectDelegateFromID(id objc.ID) MTLDeserializerHashObjectDelegate {
	return MTLDeserializerHashObjectDelegate{objectivec.Object{ID: id}}
}

// Ensure MTLDeserializerHashObjectDelegate implements IMTLDeserializerHashObjectDelegate.
var _ IMTLDeserializerHashObjectDelegate = MTLDeserializerHashObjectDelegate{}

// An interface definition for the [MTLDeserializerHashObjectDelegate] class.
//
// # Methods
//
//   - [IMTLDeserializerHashObjectDelegate.DeleteArgumentBufferLayoutForReference]
//   - [IMTLDeserializerHashObjectDelegate.DeleteArgumentEncoderForReference]
//   - [IMTLDeserializerHashObjectDelegate.DeleteBufferForReference]
//   - [IMTLDeserializerHashObjectDelegate.DeleteCommandQueueForReference]
//   - [IMTLDeserializerHashObjectDelegate.DeleteComputePipelineStateForReference]
//   - [IMTLDeserializerHashObjectDelegate.DeleteDepthStencilStateForReference]
//   - [IMTLDeserializerHashObjectDelegate.DeleteEventForReference]
//   - [IMTLDeserializerHashObjectDelegate.DeleteFenceForReference]
//   - [IMTLDeserializerHashObjectDelegate.DeleteFunctionForReference]
//   - [IMTLDeserializerHashObjectDelegate.DeleteHeapForReference]
//   - [IMTLDeserializerHashObjectDelegate.DeleteRenderPipelineStateForReference]
//   - [IMTLDeserializerHashObjectDelegate.DeleteResourceForReference]
//   - [IMTLDeserializerHashObjectDelegate.DeleteSamplerStateForReference]
//   - [IMTLDeserializerHashObjectDelegate.DeleteTextureForReference]
//   - [IMTLDeserializerHashObjectDelegate.FunctionWithFunctionRef]
//   - [IMTLDeserializerHashObjectDelegate.GetArgumentBufferLayoutForReference]
//   - [IMTLDeserializerHashObjectDelegate.GetArgumentEncoderForReference]
//   - [IMTLDeserializerHashObjectDelegate.GetBufferForReference]
//   - [IMTLDeserializerHashObjectDelegate.GetCommandQueueForReference]
//   - [IMTLDeserializerHashObjectDelegate.GetComputePipelineStateForReference]
//   - [IMTLDeserializerHashObjectDelegate.GetDepthStencilStateForReference]
//   - [IMTLDeserializerHashObjectDelegate.GetEventForReference]
//   - [IMTLDeserializerHashObjectDelegate.GetFenceForReference]
//   - [IMTLDeserializerHashObjectDelegate.GetFunctionForReference]
//   - [IMTLDeserializerHashObjectDelegate.GetHeapForReference]
//   - [IMTLDeserializerHashObjectDelegate.GetRenderPipelineStateForReference]
//   - [IMTLDeserializerHashObjectDelegate.GetResourceForReference]
//   - [IMTLDeserializerHashObjectDelegate.GetSamplerStateForReference]
//   - [IMTLDeserializerHashObjectDelegate.GetTextureForReference]
//   - [IMTLDeserializerHashObjectDelegate.RegisterArgumentBufferLayoutForReferenceArgumentBufferLayout]
//   - [IMTLDeserializerHashObjectDelegate.RegisterArgumentEncoderForReferenceArgumentEncoder]
//   - [IMTLDeserializerHashObjectDelegate.RegisterBufferForReferenceBuffer]
//   - [IMTLDeserializerHashObjectDelegate.RegisterCommandQueueForReferenceCommandQueue]
//   - [IMTLDeserializerHashObjectDelegate.RegisterComputePipelineStateForReferenceComputePipeline]
//   - [IMTLDeserializerHashObjectDelegate.RegisterDepthStencilStateForReferenceDepthStencil]
//   - [IMTLDeserializerHashObjectDelegate.RegisterEventForReferenceEvent]
//   - [IMTLDeserializerHashObjectDelegate.RegisterFenceForReferenceFence]
//   - [IMTLDeserializerHashObjectDelegate.RegisterFunctionForReferenceFunction]
//   - [IMTLDeserializerHashObjectDelegate.RegisterHeapForReferenceHeap]
//   - [IMTLDeserializerHashObjectDelegate.RegisterRenderPipelineStateForReferenceRenderPipeline]
//   - [IMTLDeserializerHashObjectDelegate.RegisterSamplerStateForReferenceSampler]
//   - [IMTLDeserializerHashObjectDelegate.RegisterTextureForReferenceTexture]
//   - [IMTLDeserializerHashObjectDelegate.DebugDescription]
//   - [IMTLDeserializerHashObjectDelegate.Description]
//   - [IMTLDeserializerHashObjectDelegate.Hash]
//   - [IMTLDeserializerHashObjectDelegate.Superclass]
type IMTLDeserializerHashObjectDelegate interface {
	objectivec.IObject

	// Topic: Methods

	DeleteArgumentBufferLayoutForReference(reference uint32)
	DeleteArgumentEncoderForReference(reference uint32)
	DeleteBufferForReference(reference uint32)
	DeleteCommandQueueForReference(reference uint32)
	DeleteComputePipelineStateForReference(reference uint32)
	DeleteDepthStencilStateForReference(reference uint32)
	DeleteEventForReference(reference uint32)
	DeleteFenceForReference(reference uint32)
	DeleteFunctionForReference(reference uint32)
	DeleteHeapForReference(reference uint32)
	DeleteRenderPipelineStateForReference(reference uint32)
	DeleteResourceForReference(reference uint32)
	DeleteSamplerStateForReference(reference uint32)
	DeleteTextureForReference(reference uint32)
	FunctionWithFunctionRef(ref uint64) objectivec.IObject
	GetArgumentBufferLayoutForReference(reference uint32) objectivec.IObject
	GetArgumentEncoderForReference(reference uint32) objectivec.IObject
	GetBufferForReference(reference uint32) objectivec.IObject
	GetCommandQueueForReference(reference uint32) objectivec.IObject
	GetComputePipelineStateForReference(reference uint32) objectivec.IObject
	GetDepthStencilStateForReference(reference uint32) objectivec.IObject
	GetEventForReference(reference uint32) objectivec.IObject
	GetFenceForReference(reference uint32) objectivec.IObject
	GetFunctionForReference(reference uint32) objectivec.IObject
	GetHeapForReference(reference uint32) objectivec.IObject
	GetRenderPipelineStateForReference(reference uint32) objectivec.IObject
	GetResourceForReference(reference uint32) objectivec.IObject
	GetSamplerStateForReference(reference uint32) objectivec.IObject
	GetTextureForReference(reference uint32) objectivec.IObject
	RegisterArgumentBufferLayoutForReferenceArgumentBufferLayout(reference uint32, layout objectivec.IObject) uint32
	RegisterArgumentEncoderForReferenceArgumentEncoder(reference uint32, encoder objectivec.IObject) uint32
	RegisterBufferForReferenceBuffer(reference uint32, buffer objectivec.IObject) uint32
	RegisterCommandQueueForReferenceCommandQueue(reference uint32, queue objectivec.IObject) uint32
	RegisterComputePipelineStateForReferenceComputePipeline(reference uint32, pipeline objectivec.IObject) uint32
	RegisterDepthStencilStateForReferenceDepthStencil(reference uint32, stencil objectivec.IObject) uint32
	RegisterEventForReferenceEvent(reference uint32, event objectivec.IObject) uint32
	RegisterFenceForReferenceFence(reference uint32, fence objectivec.IObject) uint32
	RegisterFunctionForReferenceFunction(reference uint32, function objectivec.IObject) uint32
	RegisterHeapForReferenceHeap(reference uint32, heap objectivec.IObject) uint32
	RegisterRenderPipelineStateForReferenceRenderPipeline(reference uint32, pipeline objectivec.IObject) uint32
	RegisterSamplerStateForReferenceSampler(reference uint32, sampler objectivec.IObject) uint32
	RegisterTextureForReferenceTexture(reference uint32, texture objectivec.IObject) uint32
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (m MTLDeserializerHashObjectDelegate) Init() MTLDeserializerHashObjectDelegate {
	rv := objc.SendIfResponds[MTLDeserializerHashObjectDelegate](m.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (m MTLDeserializerHashObjectDelegate) Autorelease() MTLDeserializerHashObjectDelegate {
	rv := objc.SendIfResponds[MTLDeserializerHashObjectDelegate](m.ID, objc.Sel("autorelease"))
	return rv
}

// NewMTLDeserializerHashObjectDelegate creates a new MTLDeserializerHashObjectDelegate instance.
func NewMTLDeserializerHashObjectDelegate() MTLDeserializerHashObjectDelegate {
	class := getMTLDeserializerHashObjectDelegateClass()
	rv := objc.SendIfResponds[MTLDeserializerHashObjectDelegate](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (m MTLDeserializerHashObjectDelegate) DeleteArgumentBufferLayoutForReference(reference uint32) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("deleteArgumentBufferLayoutForReference:"), reference)
}
func (m MTLDeserializerHashObjectDelegate) DeleteArgumentEncoderForReference(reference uint32) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("deleteArgumentEncoderForReference:"), reference)
}
func (m MTLDeserializerHashObjectDelegate) DeleteBufferForReference(reference uint32) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("deleteBufferForReference:"), reference)
}
func (m MTLDeserializerHashObjectDelegate) DeleteCommandQueueForReference(reference uint32) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("deleteCommandQueueForReference:"), reference)
}
func (m MTLDeserializerHashObjectDelegate) DeleteComputePipelineStateForReference(reference uint32) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("deleteComputePipelineStateForReference:"), reference)
}
func (m MTLDeserializerHashObjectDelegate) DeleteDepthStencilStateForReference(reference uint32) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("deleteDepthStencilStateForReference:"), reference)
}
func (m MTLDeserializerHashObjectDelegate) DeleteEventForReference(reference uint32) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("deleteEventForReference:"), reference)
}
func (m MTLDeserializerHashObjectDelegate) DeleteFenceForReference(reference uint32) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("deleteFenceForReference:"), reference)
}
func (m MTLDeserializerHashObjectDelegate) DeleteFunctionForReference(reference uint32) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("deleteFunctionForReference:"), reference)
}
func (m MTLDeserializerHashObjectDelegate) DeleteHeapForReference(reference uint32) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("deleteHeapForReference:"), reference)
}
func (m MTLDeserializerHashObjectDelegate) DeleteRenderPipelineStateForReference(reference uint32) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("deleteRenderPipelineStateForReference:"), reference)
}
func (m MTLDeserializerHashObjectDelegate) DeleteResourceForReference(reference uint32) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("deleteResourceForReference:"), reference)
}
func (m MTLDeserializerHashObjectDelegate) DeleteSamplerStateForReference(reference uint32) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("deleteSamplerStateForReference:"), reference)
}
func (m MTLDeserializerHashObjectDelegate) DeleteTextureForReference(reference uint32) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("deleteTextureForReference:"), reference)
}
func (m MTLDeserializerHashObjectDelegate) FunctionWithFunctionRef(ref uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("functionWithFunctionRef:"), ref)
	return objectivec.Object{ID: rv}
}
func (m MTLDeserializerHashObjectDelegate) GetArgumentBufferLayoutForReference(reference uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("getArgumentBufferLayoutForReference:"), reference)
	return objectivec.Object{ID: rv}
}
func (m MTLDeserializerHashObjectDelegate) GetArgumentEncoderForReference(reference uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("getArgumentEncoderForReference:"), reference)
	return objectivec.Object{ID: rv}
}
func (m MTLDeserializerHashObjectDelegate) GetBufferForReference(reference uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("getBufferForReference:"), reference)
	return objectivec.Object{ID: rv}
}
func (m MTLDeserializerHashObjectDelegate) GetCommandQueueForReference(reference uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("getCommandQueueForReference:"), reference)
	return objectivec.Object{ID: rv}
}
func (m MTLDeserializerHashObjectDelegate) GetComputePipelineStateForReference(reference uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("getComputePipelineStateForReference:"), reference)
	return objectivec.Object{ID: rv}
}
func (m MTLDeserializerHashObjectDelegate) GetDepthStencilStateForReference(reference uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("getDepthStencilStateForReference:"), reference)
	return objectivec.Object{ID: rv}
}
func (m MTLDeserializerHashObjectDelegate) GetEventForReference(reference uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("getEventForReference:"), reference)
	return objectivec.Object{ID: rv}
}
func (m MTLDeserializerHashObjectDelegate) GetFenceForReference(reference uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("getFenceForReference:"), reference)
	return objectivec.Object{ID: rv}
}
func (m MTLDeserializerHashObjectDelegate) GetFunctionForReference(reference uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("getFunctionForReference:"), reference)
	return objectivec.Object{ID: rv}
}
func (m MTLDeserializerHashObjectDelegate) GetHeapForReference(reference uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("getHeapForReference:"), reference)
	return objectivec.Object{ID: rv}
}
func (m MTLDeserializerHashObjectDelegate) GetRenderPipelineStateForReference(reference uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("getRenderPipelineStateForReference:"), reference)
	return objectivec.Object{ID: rv}
}
func (m MTLDeserializerHashObjectDelegate) GetResourceForReference(reference uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("getResourceForReference:"), reference)
	return objectivec.Object{ID: rv}
}
func (m MTLDeserializerHashObjectDelegate) GetSamplerStateForReference(reference uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("getSamplerStateForReference:"), reference)
	return objectivec.Object{ID: rv}
}
func (m MTLDeserializerHashObjectDelegate) GetTextureForReference(reference uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("getTextureForReference:"), reference)
	return objectivec.Object{ID: rv}
}
func (m MTLDeserializerHashObjectDelegate) RegisterArgumentBufferLayoutForReferenceArgumentBufferLayout(reference uint32, layout objectivec.IObject) uint32 {
	rv := objc.SendIfResponds[uint32](m.ID, objc.Sel("registerArgumentBufferLayoutForReference:argumentBufferLayout:"), reference, layout)
	return rv
}
func (m MTLDeserializerHashObjectDelegate) RegisterArgumentEncoderForReferenceArgumentEncoder(reference uint32, encoder objectivec.IObject) uint32 {
	rv := objc.SendIfResponds[uint32](m.ID, objc.Sel("registerArgumentEncoderForReference:argumentEncoder:"), reference, encoder)
	return rv
}
func (m MTLDeserializerHashObjectDelegate) RegisterBufferForReferenceBuffer(reference uint32, buffer objectivec.IObject) uint32 {
	rv := objc.SendIfResponds[uint32](m.ID, objc.Sel("registerBufferForReference:buffer:"), reference, buffer)
	return rv
}
func (m MTLDeserializerHashObjectDelegate) RegisterCommandQueueForReferenceCommandQueue(reference uint32, queue objectivec.IObject) uint32 {
	rv := objc.SendIfResponds[uint32](m.ID, objc.Sel("registerCommandQueueForReference:commandQueue:"), reference, queue)
	return rv
}
func (m MTLDeserializerHashObjectDelegate) RegisterComputePipelineStateForReferenceComputePipeline(reference uint32, pipeline objectivec.IObject) uint32 {
	rv := objc.SendIfResponds[uint32](m.ID, objc.Sel("registerComputePipelineStateForReference:computePipeline:"), reference, pipeline)
	return rv
}
func (m MTLDeserializerHashObjectDelegate) RegisterDepthStencilStateForReferenceDepthStencil(reference uint32, stencil objectivec.IObject) uint32 {
	rv := objc.SendIfResponds[uint32](m.ID, objc.Sel("registerDepthStencilStateForReference:depthStencil:"), reference, stencil)
	return rv
}
func (m MTLDeserializerHashObjectDelegate) RegisterEventForReferenceEvent(reference uint32, event objectivec.IObject) uint32 {
	rv := objc.SendIfResponds[uint32](m.ID, objc.Sel("registerEventForReference:event:"), reference, event)
	return rv
}
func (m MTLDeserializerHashObjectDelegate) RegisterFenceForReferenceFence(reference uint32, fence objectivec.IObject) uint32 {
	rv := objc.SendIfResponds[uint32](m.ID, objc.Sel("registerFenceForReference:fence:"), reference, fence)
	return rv
}
func (m MTLDeserializerHashObjectDelegate) RegisterFunctionForReferenceFunction(reference uint32, function objectivec.IObject) uint32 {
	rv := objc.SendIfResponds[uint32](m.ID, objc.Sel("registerFunctionForReference:function:"), reference, function)
	return rv
}
func (m MTLDeserializerHashObjectDelegate) RegisterHeapForReferenceHeap(reference uint32, heap objectivec.IObject) uint32 {
	rv := objc.SendIfResponds[uint32](m.ID, objc.Sel("registerHeapForReference:heap:"), reference, heap)
	return rv
}
func (m MTLDeserializerHashObjectDelegate) RegisterRenderPipelineStateForReferenceRenderPipeline(reference uint32, pipeline objectivec.IObject) uint32 {
	rv := objc.SendIfResponds[uint32](m.ID, objc.Sel("registerRenderPipelineStateForReference:renderPipeline:"), reference, pipeline)
	return rv
}
func (m MTLDeserializerHashObjectDelegate) RegisterSamplerStateForReferenceSampler(reference uint32, sampler objectivec.IObject) uint32 {
	rv := objc.SendIfResponds[uint32](m.ID, objc.Sel("registerSamplerStateForReference:sampler:"), reference, sampler)
	return rv
}
func (m MTLDeserializerHashObjectDelegate) RegisterTextureForReferenceTexture(reference uint32, texture objectivec.IObject) uint32 {
	rv := objc.SendIfResponds[uint32](m.ID, objc.Sel("registerTextureForReference:texture:"), reference, texture)
	return rv
}

func (m MTLDeserializerHashObjectDelegate) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (m MTLDeserializerHashObjectDelegate) Description() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (m MTLDeserializerHashObjectDelegate) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](m.ID, objc.Sel("hash"))
	return rv
}
func (m MTLDeserializerHashObjectDelegate) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](m.ID, objc.Sel("superclass"))
	return rv
}
