// Code generated from Apple documentation for metalserializer. DO NOT EDIT.

package metalserializer

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MTLDeserializerObjectMapObjectDelegate] class.
var (
	_MTLDeserializerObjectMapObjectDelegateClass     MTLDeserializerObjectMapObjectDelegateClass
	_MTLDeserializerObjectMapObjectDelegateClassOnce sync.Once
)

func getMTLDeserializerObjectMapObjectDelegateClass() MTLDeserializerObjectMapObjectDelegateClass {
	_MTLDeserializerObjectMapObjectDelegateClassOnce.Do(func() {
		_MTLDeserializerObjectMapObjectDelegateClass = MTLDeserializerObjectMapObjectDelegateClass{class: objc.GetClass("_MTLDeserializerObjectMapObjectDelegate")}
	})
	return _MTLDeserializerObjectMapObjectDelegateClass
}

// GetMTLDeserializerObjectMapObjectDelegateClass returns the class object for _MTLDeserializerObjectMapObjectDelegate.
func GetMTLDeserializerObjectMapObjectDelegateClass() MTLDeserializerObjectMapObjectDelegateClass {
	return getMTLDeserializerObjectMapObjectDelegateClass()
}

type MTLDeserializerObjectMapObjectDelegateClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (mc MTLDeserializerObjectMapObjectDelegateClass) Class() objc.Class {
	return mc.class
}

// Alloc allocates memory for a new instance of the class.
func (mc MTLDeserializerObjectMapObjectDelegateClass) Alloc() MTLDeserializerObjectMapObjectDelegate {
	rv := objc.SendIfResponds[MTLDeserializerObjectMapObjectDelegate](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [MTLDeserializerObjectMapObjectDelegate.Dealloc]
//   - [MTLDeserializerObjectMapObjectDelegate.FunctionWithFunctionRef]
//   - [MTLDeserializerObjectMapObjectDelegate.DeleteSamplerStateForReference]
//   - [MTLDeserializerObjectMapObjectDelegate.DeleteBufferForReference]
//   - [MTLDeserializerObjectMapObjectDelegate.DeleteComputePipelineStateForReference]
//   - [MTLDeserializerObjectMapObjectDelegate.DeleteDepthStencilStateForReference]
//   - [MTLDeserializerObjectMapObjectDelegate.DeleteFenceForReference]
//   - [MTLDeserializerObjectMapObjectDelegate.DeleteFunctionForReference]
//   - [MTLDeserializerObjectMapObjectDelegate.DeleteHeapForReference]
//   - [MTLDeserializerObjectMapObjectDelegate.DeleteRenderPipelineStateForReference]
//   - [MTLDeserializerObjectMapObjectDelegate.DeleteTextureForReference]
//   - [MTLDeserializerObjectMapObjectDelegate.GetBufferForReference]
//   - [MTLDeserializerObjectMapObjectDelegate.GetComputePipelineStateForReference]
//   - [MTLDeserializerObjectMapObjectDelegate.GetDepthStencilStateForReference]
//   - [MTLDeserializerObjectMapObjectDelegate.GetFenceForReference]
//   - [MTLDeserializerObjectMapObjectDelegate.GetFunctionForReference]
//   - [MTLDeserializerObjectMapObjectDelegate.GetHeapForReference]
//   - [MTLDeserializerObjectMapObjectDelegate.GetRenderPipelineStateForReference]
//   - [MTLDeserializerObjectMapObjectDelegate.GetResourceForReference]
//   - [MTLDeserializerObjectMapObjectDelegate.GetSamplerStateForReference]
//   - [MTLDeserializerObjectMapObjectDelegate.GetTextureForReference]
//   - [MTLDeserializerObjectMapObjectDelegate.GetEventForReference]
//   - [MTLDeserializerObjectMapObjectDelegate.RegisterBufferForReferenceBuffer]
//   - [MTLDeserializerObjectMapObjectDelegate.RegisterCommandQueueForReferenceCommandQueue]
//   - [MTLDeserializerObjectMapObjectDelegate.GetArgumentEncoderForReference]
//   - [MTLDeserializerObjectMapObjectDelegate.DeleteCommandQueueForReference]
//   - [MTLDeserializerObjectMapObjectDelegate.DeleteArgumentBufferLayoutForReference]
//   - [MTLDeserializerObjectMapObjectDelegate.DeleteArgumentEncoderForReference]
//   - [MTLDeserializerObjectMapObjectDelegate.DeleteEventForReference]
//   - [MTLDeserializerObjectMapObjectDelegate.DeleteResourceForReference]
//   - [MTLDeserializerObjectMapObjectDelegate.GetArgumentBufferLayoutForReference]
//   - [MTLDeserializerObjectMapObjectDelegate.GetCommandQueueForReference]
//   - [MTLDeserializerObjectMapObjectDelegate.RegisterArgumentBufferLayoutForReferenceArgumentBufferLayout]
//   - [MTLDeserializerObjectMapObjectDelegate.RegisterArgumentEncoderForReferenceArgumentEncoder]
//   - [MTLDeserializerObjectMapObjectDelegate.RegisterComputePipelineStateForReferenceComputePipeline]
//   - [MTLDeserializerObjectMapObjectDelegate.RegisterDepthStencilStateForReferenceDepthStencil]
//   - [MTLDeserializerObjectMapObjectDelegate.RegisterEventForReferenceEvent]
//   - [MTLDeserializerObjectMapObjectDelegate.RegisterFenceForReferenceFence]
//   - [MTLDeserializerObjectMapObjectDelegate.RegisterFunctionForReferenceFunction]
//   - [MTLDeserializerObjectMapObjectDelegate.RegisterHeapForReferenceHeap]
//   - [MTLDeserializerObjectMapObjectDelegate.RegisterRenderPipelineStateForReferenceRenderPipeline]
//   - [MTLDeserializerObjectMapObjectDelegate.RegisterSamplerStateForReferenceSampler]
//   - [MTLDeserializerObjectMapObjectDelegate.RegisterTextureForReferenceTexture]
//   - [MTLDeserializerObjectMapObjectDelegate.Hash]
//   - [MTLDeserializerObjectMapObjectDelegate.Superclass]
//   - [MTLDeserializerObjectMapObjectDelegate.Description]
//   - [MTLDeserializerObjectMapObjectDelegate.DebugDescription]
type MTLDeserializerObjectMapObjectDelegate struct {
	objectivec.Object
}

// MTLDeserializerObjectMapObjectDelegateFromID constructs a [MTLDeserializerObjectMapObjectDelegate] from an objc.ID.
func MTLDeserializerObjectMapObjectDelegateFromID(id objc.ID) MTLDeserializerObjectMapObjectDelegate {
	return MTLDeserializerObjectMapObjectDelegate{objectivec.Object{ID: id}}
}

// Ensure MTLDeserializerObjectMapObjectDelegate implements IMTLDeserializerObjectMapObjectDelegate.
var _ IMTLDeserializerObjectMapObjectDelegate = MTLDeserializerObjectMapObjectDelegate{}

// An interface definition for the [MTLDeserializerObjectMapObjectDelegate] class.
//
// # Methods
//
//   - [IMTLDeserializerObjectMapObjectDelegate.Dealloc]
//   - [IMTLDeserializerObjectMapObjectDelegate.FunctionWithFunctionRef]
//   - [IMTLDeserializerObjectMapObjectDelegate.DeleteSamplerStateForReference]
//   - [IMTLDeserializerObjectMapObjectDelegate.DeleteBufferForReference]
//   - [IMTLDeserializerObjectMapObjectDelegate.DeleteComputePipelineStateForReference]
//   - [IMTLDeserializerObjectMapObjectDelegate.DeleteDepthStencilStateForReference]
//   - [IMTLDeserializerObjectMapObjectDelegate.DeleteFenceForReference]
//   - [IMTLDeserializerObjectMapObjectDelegate.DeleteFunctionForReference]
//   - [IMTLDeserializerObjectMapObjectDelegate.DeleteHeapForReference]
//   - [IMTLDeserializerObjectMapObjectDelegate.DeleteRenderPipelineStateForReference]
//   - [IMTLDeserializerObjectMapObjectDelegate.DeleteTextureForReference]
//   - [IMTLDeserializerObjectMapObjectDelegate.GetBufferForReference]
//   - [IMTLDeserializerObjectMapObjectDelegate.GetComputePipelineStateForReference]
//   - [IMTLDeserializerObjectMapObjectDelegate.GetDepthStencilStateForReference]
//   - [IMTLDeserializerObjectMapObjectDelegate.GetFenceForReference]
//   - [IMTLDeserializerObjectMapObjectDelegate.GetFunctionForReference]
//   - [IMTLDeserializerObjectMapObjectDelegate.GetHeapForReference]
//   - [IMTLDeserializerObjectMapObjectDelegate.GetRenderPipelineStateForReference]
//   - [IMTLDeserializerObjectMapObjectDelegate.GetResourceForReference]
//   - [IMTLDeserializerObjectMapObjectDelegate.GetSamplerStateForReference]
//   - [IMTLDeserializerObjectMapObjectDelegate.GetTextureForReference]
//   - [IMTLDeserializerObjectMapObjectDelegate.GetEventForReference]
//   - [IMTLDeserializerObjectMapObjectDelegate.RegisterBufferForReferenceBuffer]
//   - [IMTLDeserializerObjectMapObjectDelegate.RegisterCommandQueueForReferenceCommandQueue]
//   - [IMTLDeserializerObjectMapObjectDelegate.GetArgumentEncoderForReference]
//   - [IMTLDeserializerObjectMapObjectDelegate.DeleteCommandQueueForReference]
//   - [IMTLDeserializerObjectMapObjectDelegate.DeleteArgumentBufferLayoutForReference]
//   - [IMTLDeserializerObjectMapObjectDelegate.DeleteArgumentEncoderForReference]
//   - [IMTLDeserializerObjectMapObjectDelegate.DeleteEventForReference]
//   - [IMTLDeserializerObjectMapObjectDelegate.DeleteResourceForReference]
//   - [IMTLDeserializerObjectMapObjectDelegate.GetArgumentBufferLayoutForReference]
//   - [IMTLDeserializerObjectMapObjectDelegate.GetCommandQueueForReference]
//   - [IMTLDeserializerObjectMapObjectDelegate.RegisterArgumentBufferLayoutForReferenceArgumentBufferLayout]
//   - [IMTLDeserializerObjectMapObjectDelegate.RegisterArgumentEncoderForReferenceArgumentEncoder]
//   - [IMTLDeserializerObjectMapObjectDelegate.RegisterComputePipelineStateForReferenceComputePipeline]
//   - [IMTLDeserializerObjectMapObjectDelegate.RegisterDepthStencilStateForReferenceDepthStencil]
//   - [IMTLDeserializerObjectMapObjectDelegate.RegisterEventForReferenceEvent]
//   - [IMTLDeserializerObjectMapObjectDelegate.RegisterFenceForReferenceFence]
//   - [IMTLDeserializerObjectMapObjectDelegate.RegisterFunctionForReferenceFunction]
//   - [IMTLDeserializerObjectMapObjectDelegate.RegisterHeapForReferenceHeap]
//   - [IMTLDeserializerObjectMapObjectDelegate.RegisterRenderPipelineStateForReferenceRenderPipeline]
//   - [IMTLDeserializerObjectMapObjectDelegate.RegisterSamplerStateForReferenceSampler]
//   - [IMTLDeserializerObjectMapObjectDelegate.RegisterTextureForReferenceTexture]
//   - [IMTLDeserializerObjectMapObjectDelegate.Hash]
//   - [IMTLDeserializerObjectMapObjectDelegate.Superclass]
//   - [IMTLDeserializerObjectMapObjectDelegate.Description]
//   - [IMTLDeserializerObjectMapObjectDelegate.DebugDescription]
type IMTLDeserializerObjectMapObjectDelegate interface {
	objectivec.IObject

	// Topic: Methods

	Dealloc()
	FunctionWithFunctionRef(ref uint64) objectivec.IObject
	DeleteSamplerStateForReference(reference uint32)
	DeleteBufferForReference(reference uint32)
	DeleteComputePipelineStateForReference(reference uint32)
	DeleteDepthStencilStateForReference(reference uint32)
	DeleteFenceForReference(reference uint32)
	DeleteFunctionForReference(reference uint32)
	DeleteHeapForReference(reference uint32)
	DeleteRenderPipelineStateForReference(reference uint32)
	DeleteTextureForReference(reference uint32)
	GetBufferForReference(reference uint32) objectivec.IObject
	GetComputePipelineStateForReference(reference uint32) objectivec.IObject
	GetDepthStencilStateForReference(reference uint32) objectivec.IObject
	GetFenceForReference(reference uint32) objectivec.IObject
	GetFunctionForReference(reference uint32) objectivec.IObject
	GetHeapForReference(reference uint32) objectivec.IObject
	GetRenderPipelineStateForReference(reference uint32) objectivec.IObject
	GetResourceForReference(reference uint32) objectivec.IObject
	GetSamplerStateForReference(reference uint32) objectivec.IObject
	GetTextureForReference(reference uint32) objectivec.IObject
	GetEventForReference(reference uint32) objectivec.IObject
	RegisterBufferForReferenceBuffer(reference uint32, buffer objectivec.IObject) uint32
	RegisterCommandQueueForReferenceCommandQueue(reference uint32, queue objectivec.IObject) uint32
	GetArgumentEncoderForReference(reference uint32) objectivec.IObject
	DeleteCommandQueueForReference(reference uint32)
	DeleteArgumentBufferLayoutForReference(reference uint32)
	DeleteArgumentEncoderForReference(reference uint32)
	DeleteEventForReference(reference uint32)
	DeleteResourceForReference(reference uint32)
	GetArgumentBufferLayoutForReference(reference uint32) objectivec.IObject
	GetCommandQueueForReference(reference uint32) objectivec.IObject
	RegisterArgumentBufferLayoutForReferenceArgumentBufferLayout(reference uint32, layout objectivec.IObject) uint32
	RegisterArgumentEncoderForReferenceArgumentEncoder(reference uint32, encoder objectivec.IObject) uint32
	RegisterComputePipelineStateForReferenceComputePipeline(reference uint32, pipeline objectivec.IObject) uint32
	RegisterDepthStencilStateForReferenceDepthStencil(reference uint32, stencil objectivec.IObject) uint32
	RegisterEventForReferenceEvent(reference uint32, event objectivec.IObject) uint32
	RegisterFenceForReferenceFence(reference uint32, fence objectivec.IObject) uint32
	RegisterFunctionForReferenceFunction(reference uint32, function objectivec.IObject) uint32
	RegisterHeapForReferenceHeap(reference uint32, heap objectivec.IObject) uint32
	RegisterRenderPipelineStateForReferenceRenderPipeline(reference uint32, pipeline objectivec.IObject) uint32
	RegisterSamplerStateForReferenceSampler(reference uint32, sampler objectivec.IObject) uint32
	RegisterTextureForReferenceTexture(reference uint32, texture objectivec.IObject) uint32
	Hash() uint64
	Superclass() objectivec.Class
	Description() string
	DebugDescription() string
}

// Init initializes the instance.
func (m MTLDeserializerObjectMapObjectDelegate) Init() MTLDeserializerObjectMapObjectDelegate {
	rv := objc.SendIfResponds[MTLDeserializerObjectMapObjectDelegate](m.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (m MTLDeserializerObjectMapObjectDelegate) Autorelease() MTLDeserializerObjectMapObjectDelegate {
	rv := objc.SendIfResponds[MTLDeserializerObjectMapObjectDelegate](m.ID, objc.Sel("autorelease"))
	return rv
}

// NewMTLDeserializerObjectMapObjectDelegate creates a new MTLDeserializerObjectMapObjectDelegate instance.
func NewMTLDeserializerObjectMapObjectDelegate() MTLDeserializerObjectMapObjectDelegate {
	class := getMTLDeserializerObjectMapObjectDelegateClass()
	rv := objc.SendIfResponds[MTLDeserializerObjectMapObjectDelegate](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (m MTLDeserializerObjectMapObjectDelegate) Dealloc() {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("dealloc"))
}
func (m MTLDeserializerObjectMapObjectDelegate) FunctionWithFunctionRef(ref uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("functionWithFunctionRef:"), ref)
	return objectivec.Object{ID: rv}
}
func (m MTLDeserializerObjectMapObjectDelegate) DeleteSamplerStateForReference(reference uint32) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("deleteSamplerStateForReference:"), reference)
}
func (m MTLDeserializerObjectMapObjectDelegate) DeleteBufferForReference(reference uint32) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("deleteBufferForReference:"), reference)
}
func (m MTLDeserializerObjectMapObjectDelegate) DeleteComputePipelineStateForReference(reference uint32) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("deleteComputePipelineStateForReference:"), reference)
}
func (m MTLDeserializerObjectMapObjectDelegate) DeleteDepthStencilStateForReference(reference uint32) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("deleteDepthStencilStateForReference:"), reference)
}
func (m MTLDeserializerObjectMapObjectDelegate) DeleteFenceForReference(reference uint32) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("deleteFenceForReference:"), reference)
}
func (m MTLDeserializerObjectMapObjectDelegate) DeleteFunctionForReference(reference uint32) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("deleteFunctionForReference:"), reference)
}
func (m MTLDeserializerObjectMapObjectDelegate) DeleteHeapForReference(reference uint32) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("deleteHeapForReference:"), reference)
}
func (m MTLDeserializerObjectMapObjectDelegate) DeleteRenderPipelineStateForReference(reference uint32) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("deleteRenderPipelineStateForReference:"), reference)
}
func (m MTLDeserializerObjectMapObjectDelegate) DeleteTextureForReference(reference uint32) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("deleteTextureForReference:"), reference)
}
func (m MTLDeserializerObjectMapObjectDelegate) GetBufferForReference(reference uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("getBufferForReference:"), reference)
	return objectivec.Object{ID: rv}
}
func (m MTLDeserializerObjectMapObjectDelegate) GetComputePipelineStateForReference(reference uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("getComputePipelineStateForReference:"), reference)
	return objectivec.Object{ID: rv}
}
func (m MTLDeserializerObjectMapObjectDelegate) GetDepthStencilStateForReference(reference uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("getDepthStencilStateForReference:"), reference)
	return objectivec.Object{ID: rv}
}
func (m MTLDeserializerObjectMapObjectDelegate) GetFenceForReference(reference uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("getFenceForReference:"), reference)
	return objectivec.Object{ID: rv}
}
func (m MTLDeserializerObjectMapObjectDelegate) GetFunctionForReference(reference uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("getFunctionForReference:"), reference)
	return objectivec.Object{ID: rv}
}
func (m MTLDeserializerObjectMapObjectDelegate) GetHeapForReference(reference uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("getHeapForReference:"), reference)
	return objectivec.Object{ID: rv}
}
func (m MTLDeserializerObjectMapObjectDelegate) GetRenderPipelineStateForReference(reference uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("getRenderPipelineStateForReference:"), reference)
	return objectivec.Object{ID: rv}
}
func (m MTLDeserializerObjectMapObjectDelegate) GetResourceForReference(reference uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("getResourceForReference:"), reference)
	return objectivec.Object{ID: rv}
}
func (m MTLDeserializerObjectMapObjectDelegate) GetSamplerStateForReference(reference uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("getSamplerStateForReference:"), reference)
	return objectivec.Object{ID: rv}
}
func (m MTLDeserializerObjectMapObjectDelegate) GetTextureForReference(reference uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("getTextureForReference:"), reference)
	return objectivec.Object{ID: rv}
}
func (m MTLDeserializerObjectMapObjectDelegate) GetEventForReference(reference uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("getEventForReference:"), reference)
	return objectivec.Object{ID: rv}
}
func (m MTLDeserializerObjectMapObjectDelegate) RegisterBufferForReferenceBuffer(reference uint32, buffer objectivec.IObject) uint32 {
	rv := objc.SendIfResponds[uint32](m.ID, objc.Sel("registerBufferForReference:buffer:"), reference, buffer)
	return rv
}
func (m MTLDeserializerObjectMapObjectDelegate) RegisterCommandQueueForReferenceCommandQueue(reference uint32, queue objectivec.IObject) uint32 {
	rv := objc.SendIfResponds[uint32](m.ID, objc.Sel("registerCommandQueueForReference:commandQueue:"), reference, queue)
	return rv
}
func (m MTLDeserializerObjectMapObjectDelegate) GetArgumentEncoderForReference(reference uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("getArgumentEncoderForReference:"), reference)
	return objectivec.Object{ID: rv}
}
func (m MTLDeserializerObjectMapObjectDelegate) DeleteCommandQueueForReference(reference uint32) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("deleteCommandQueueForReference:"), reference)
}
func (m MTLDeserializerObjectMapObjectDelegate) DeleteArgumentBufferLayoutForReference(reference uint32) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("deleteArgumentBufferLayoutForReference:"), reference)
}
func (m MTLDeserializerObjectMapObjectDelegate) DeleteArgumentEncoderForReference(reference uint32) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("deleteArgumentEncoderForReference:"), reference)
}
func (m MTLDeserializerObjectMapObjectDelegate) DeleteEventForReference(reference uint32) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("deleteEventForReference:"), reference)
}
func (m MTLDeserializerObjectMapObjectDelegate) DeleteResourceForReference(reference uint32) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("deleteResourceForReference:"), reference)
}
func (m MTLDeserializerObjectMapObjectDelegate) GetArgumentBufferLayoutForReference(reference uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("getArgumentBufferLayoutForReference:"), reference)
	return objectivec.Object{ID: rv}
}
func (m MTLDeserializerObjectMapObjectDelegate) GetCommandQueueForReference(reference uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("getCommandQueueForReference:"), reference)
	return objectivec.Object{ID: rv}
}
func (m MTLDeserializerObjectMapObjectDelegate) RegisterArgumentBufferLayoutForReferenceArgumentBufferLayout(reference uint32, layout objectivec.IObject) uint32 {
	rv := objc.SendIfResponds[uint32](m.ID, objc.Sel("registerArgumentBufferLayoutForReference:argumentBufferLayout:"), reference, layout)
	return rv
}
func (m MTLDeserializerObjectMapObjectDelegate) RegisterArgumentEncoderForReferenceArgumentEncoder(reference uint32, encoder objectivec.IObject) uint32 {
	rv := objc.SendIfResponds[uint32](m.ID, objc.Sel("registerArgumentEncoderForReference:argumentEncoder:"), reference, encoder)
	return rv
}
func (m MTLDeserializerObjectMapObjectDelegate) RegisterComputePipelineStateForReferenceComputePipeline(reference uint32, pipeline objectivec.IObject) uint32 {
	rv := objc.SendIfResponds[uint32](m.ID, objc.Sel("registerComputePipelineStateForReference:computePipeline:"), reference, pipeline)
	return rv
}
func (m MTLDeserializerObjectMapObjectDelegate) RegisterDepthStencilStateForReferenceDepthStencil(reference uint32, stencil objectivec.IObject) uint32 {
	rv := objc.SendIfResponds[uint32](m.ID, objc.Sel("registerDepthStencilStateForReference:depthStencil:"), reference, stencil)
	return rv
}
func (m MTLDeserializerObjectMapObjectDelegate) RegisterEventForReferenceEvent(reference uint32, event objectivec.IObject) uint32 {
	rv := objc.SendIfResponds[uint32](m.ID, objc.Sel("registerEventForReference:event:"), reference, event)
	return rv
}
func (m MTLDeserializerObjectMapObjectDelegate) RegisterFenceForReferenceFence(reference uint32, fence objectivec.IObject) uint32 {
	rv := objc.SendIfResponds[uint32](m.ID, objc.Sel("registerFenceForReference:fence:"), reference, fence)
	return rv
}
func (m MTLDeserializerObjectMapObjectDelegate) RegisterFunctionForReferenceFunction(reference uint32, function objectivec.IObject) uint32 {
	rv := objc.SendIfResponds[uint32](m.ID, objc.Sel("registerFunctionForReference:function:"), reference, function)
	return rv
}
func (m MTLDeserializerObjectMapObjectDelegate) RegisterHeapForReferenceHeap(reference uint32, heap objectivec.IObject) uint32 {
	rv := objc.SendIfResponds[uint32](m.ID, objc.Sel("registerHeapForReference:heap:"), reference, heap)
	return rv
}
func (m MTLDeserializerObjectMapObjectDelegate) RegisterRenderPipelineStateForReferenceRenderPipeline(reference uint32, pipeline objectivec.IObject) uint32 {
	rv := objc.SendIfResponds[uint32](m.ID, objc.Sel("registerRenderPipelineStateForReference:renderPipeline:"), reference, pipeline)
	return rv
}
func (m MTLDeserializerObjectMapObjectDelegate) RegisterSamplerStateForReferenceSampler(reference uint32, sampler objectivec.IObject) uint32 {
	rv := objc.SendIfResponds[uint32](m.ID, objc.Sel("registerSamplerStateForReference:sampler:"), reference, sampler)
	return rv
}
func (m MTLDeserializerObjectMapObjectDelegate) RegisterTextureForReferenceTexture(reference uint32, texture objectivec.IObject) uint32 {
	rv := objc.SendIfResponds[uint32](m.ID, objc.Sel("registerTextureForReference:texture:"), reference, texture)
	return rv
}

func (m MTLDeserializerObjectMapObjectDelegate) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](m.ID, objc.Sel("hash"))
	return rv
}
func (m MTLDeserializerObjectMapObjectDelegate) Superclass() objectivec.Class {
	rv := objc.SendIfResponds[objectivec.Class](m.ID, objc.Sel("superclass"))
	return objectivec.Class(rv)
}
func (m MTLDeserializerObjectMapObjectDelegate) Description() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (m MTLDeserializerObjectMapObjectDelegate) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
