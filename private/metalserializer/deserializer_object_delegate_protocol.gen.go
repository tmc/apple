// Code generated from Apple documentation for metalserializer. DO NOT EDIT.

package metalserializer

import (
	"fmt"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

var _ = fmt.Sprintf

// MTLDeserializerObjectDelegate protocol.
type MTLDeserializerObjectDelegate interface {
	objectivec.IObject

	// DeleteArgumentBufferLayoutForReference protocol.
	DeleteArgumentBufferLayoutForReference(reference uint32)

	// DeleteArgumentEncoderForReference protocol.
	DeleteArgumentEncoderForReference(reference uint32)

	// DeleteBufferForReference protocol.
	DeleteBufferForReference(reference uint32)

	// DeleteCommandQueueForReference protocol.
	DeleteCommandQueueForReference(reference uint32)

	// DeleteComputePipelineStateForReference protocol.
	DeleteComputePipelineStateForReference(reference uint32)

	// DeleteDepthStencilStateForReference protocol.
	DeleteDepthStencilStateForReference(reference uint32)

	// DeleteEventForReference protocol.
	DeleteEventForReference(reference uint32)

	// DeleteFenceForReference protocol.
	DeleteFenceForReference(reference uint32)

	// DeleteFunctionForReference protocol.
	DeleteFunctionForReference(reference uint32)

	// DeleteHeapForReference protocol.
	DeleteHeapForReference(reference uint32)

	// DeleteRenderPipelineStateForReference protocol.
	DeleteRenderPipelineStateForReference(reference uint32)

	// DeleteResourceForReference protocol.
	DeleteResourceForReference(reference uint32)

	// DeleteSamplerStateForReference protocol.
	DeleteSamplerStateForReference(reference uint32)

	// DeleteTextureForReference protocol.
	DeleteTextureForReference(reference uint32)

	// GetArgumentBufferLayoutForReference protocol.
	GetArgumentBufferLayoutForReference(reference uint32) objectivec.IObject

	// GetArgumentEncoderForReference protocol.
	GetArgumentEncoderForReference(reference uint32) objectivec.IObject

	// GetBufferForReference protocol.
	GetBufferForReference(reference uint32) objectivec.IObject

	// GetCommandQueueForReference protocol.
	GetCommandQueueForReference(reference uint32) objectivec.IObject

	// GetComputePipelineStateForReference protocol.
	GetComputePipelineStateForReference(reference uint32) objectivec.IObject

	// GetDepthStencilStateForReference protocol.
	GetDepthStencilStateForReference(reference uint32) objectivec.IObject

	// GetEventForReference protocol.
	GetEventForReference(reference uint32) objectivec.IObject

	// GetFenceForReference protocol.
	GetFenceForReference(reference uint32) objectivec.IObject

	// GetFunctionForReference protocol.
	GetFunctionForReference(reference uint32) objectivec.IObject

	// GetHeapForReference protocol.
	GetHeapForReference(reference uint32) objectivec.IObject

	// GetRenderPipelineStateForReference protocol.
	GetRenderPipelineStateForReference(reference uint32) objectivec.IObject

	// GetResourceForReference protocol.
	GetResourceForReference(reference uint32) objectivec.IObject

	// GetSamplerStateForReference protocol.
	GetSamplerStateForReference(reference uint32) objectivec.IObject

	// GetTextureForReference protocol.
	GetTextureForReference(reference uint32) objectivec.IObject

	// RegisterArgumentBufferLayoutForReferenceArgumentBufferLayout protocol.
	RegisterArgumentBufferLayoutForReferenceArgumentBufferLayout(reference uint32, layout objectivec.IObject) uint32

	// RegisterArgumentEncoderForReferenceArgumentEncoder protocol.
	RegisterArgumentEncoderForReferenceArgumentEncoder(reference uint32, encoder objectivec.IObject) uint32

	// RegisterBufferForReferenceBuffer protocol.
	RegisterBufferForReferenceBuffer(reference uint32, buffer objectivec.IObject) uint32

	// RegisterCommandQueueForReferenceCommandQueue protocol.
	RegisterCommandQueueForReferenceCommandQueue(reference uint32, queue objectivec.IObject) uint32

	// RegisterComputePipelineStateForReferenceComputePipeline protocol.
	RegisterComputePipelineStateForReferenceComputePipeline(reference uint32, pipeline objectivec.IObject) uint32

	// RegisterDepthStencilStateForReferenceDepthStencil protocol.
	RegisterDepthStencilStateForReferenceDepthStencil(reference uint32, stencil objectivec.IObject) uint32

	// RegisterEventForReferenceEvent protocol.
	RegisterEventForReferenceEvent(reference uint32, event objectivec.IObject) uint32

	// RegisterFenceForReferenceFence protocol.
	RegisterFenceForReferenceFence(reference uint32, fence objectivec.IObject) uint32

	// RegisterFunctionForReferenceFunction protocol.
	RegisterFunctionForReferenceFunction(reference uint32, function objectivec.IObject) uint32

	// RegisterHeapForReferenceHeap protocol.
	RegisterHeapForReferenceHeap(reference uint32, heap objectivec.IObject) uint32

	// RegisterRenderPipelineStateForReferenceRenderPipeline protocol.
	RegisterRenderPipelineStateForReferenceRenderPipeline(reference uint32, pipeline objectivec.IObject) uint32

	// RegisterSamplerStateForReferenceSampler protocol.
	RegisterSamplerStateForReferenceSampler(reference uint32, sampler objectivec.IObject) uint32

	// RegisterTextureForReferenceTexture protocol.
	RegisterTextureForReferenceTexture(reference uint32, texture objectivec.IObject) uint32
}

// MTLDeserializerObjectDelegateObject wraps an existing Objective-C object that conforms to the MTLDeserializerObjectDelegate protocol.
type MTLDeserializerObjectDelegateObject struct {
	objectivec.Object
}

func (o MTLDeserializerObjectDelegateObject) BaseObject() objectivec.Object {
	return o.Object
}

// MTLDeserializerObjectDelegateObjectFromID constructs a [MTLDeserializerObjectDelegateObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func MTLDeserializerObjectDelegateObjectFromID(id objc.ID) MTLDeserializerObjectDelegateObject {
	return MTLDeserializerObjectDelegateObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o MTLDeserializerObjectDelegateObject) DeleteArgumentBufferLayoutForReference(reference uint32) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("deleteArgumentBufferLayoutForReference:"), reference)
}
func (o MTLDeserializerObjectDelegateObject) DeleteArgumentEncoderForReference(reference uint32) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("deleteArgumentEncoderForReference:"), reference)
}
func (o MTLDeserializerObjectDelegateObject) DeleteBufferForReference(reference uint32) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("deleteBufferForReference:"), reference)
}
func (o MTLDeserializerObjectDelegateObject) DeleteCommandQueueForReference(reference uint32) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("deleteCommandQueueForReference:"), reference)
}
func (o MTLDeserializerObjectDelegateObject) DeleteComputePipelineStateForReference(reference uint32) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("deleteComputePipelineStateForReference:"), reference)
}
func (o MTLDeserializerObjectDelegateObject) DeleteDepthStencilStateForReference(reference uint32) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("deleteDepthStencilStateForReference:"), reference)
}
func (o MTLDeserializerObjectDelegateObject) DeleteEventForReference(reference uint32) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("deleteEventForReference:"), reference)
}
func (o MTLDeserializerObjectDelegateObject) DeleteFenceForReference(reference uint32) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("deleteFenceForReference:"), reference)
}
func (o MTLDeserializerObjectDelegateObject) DeleteFunctionForReference(reference uint32) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("deleteFunctionForReference:"), reference)
}
func (o MTLDeserializerObjectDelegateObject) DeleteHeapForReference(reference uint32) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("deleteHeapForReference:"), reference)
}
func (o MTLDeserializerObjectDelegateObject) DeleteRenderPipelineStateForReference(reference uint32) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("deleteRenderPipelineStateForReference:"), reference)
}
func (o MTLDeserializerObjectDelegateObject) DeleteResourceForReference(reference uint32) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("deleteResourceForReference:"), reference)
}
func (o MTLDeserializerObjectDelegateObject) DeleteSamplerStateForReference(reference uint32) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("deleteSamplerStateForReference:"), reference)
}
func (o MTLDeserializerObjectDelegateObject) DeleteTextureForReference(reference uint32) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("deleteTextureForReference:"), reference)
}
func (o MTLDeserializerObjectDelegateObject) GetArgumentBufferLayoutForReference(reference uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("getArgumentBufferLayoutForReference:"), reference)
	return objectivec.Object{ID: rv}
}
func (o MTLDeserializerObjectDelegateObject) GetArgumentEncoderForReference(reference uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("getArgumentEncoderForReference:"), reference)
	return objectivec.Object{ID: rv}
}
func (o MTLDeserializerObjectDelegateObject) GetBufferForReference(reference uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("getBufferForReference:"), reference)
	return objectivec.Object{ID: rv}
}
func (o MTLDeserializerObjectDelegateObject) GetCommandQueueForReference(reference uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("getCommandQueueForReference:"), reference)
	return objectivec.Object{ID: rv}
}
func (o MTLDeserializerObjectDelegateObject) GetComputePipelineStateForReference(reference uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("getComputePipelineStateForReference:"), reference)
	return objectivec.Object{ID: rv}
}
func (o MTLDeserializerObjectDelegateObject) GetDepthStencilStateForReference(reference uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("getDepthStencilStateForReference:"), reference)
	return objectivec.Object{ID: rv}
}
func (o MTLDeserializerObjectDelegateObject) GetEventForReference(reference uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("getEventForReference:"), reference)
	return objectivec.Object{ID: rv}
}
func (o MTLDeserializerObjectDelegateObject) GetFenceForReference(reference uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("getFenceForReference:"), reference)
	return objectivec.Object{ID: rv}
}
func (o MTLDeserializerObjectDelegateObject) GetFunctionForReference(reference uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("getFunctionForReference:"), reference)
	return objectivec.Object{ID: rv}
}
func (o MTLDeserializerObjectDelegateObject) GetHeapForReference(reference uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("getHeapForReference:"), reference)
	return objectivec.Object{ID: rv}
}
func (o MTLDeserializerObjectDelegateObject) GetRenderPipelineStateForReference(reference uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("getRenderPipelineStateForReference:"), reference)
	return objectivec.Object{ID: rv}
}
func (o MTLDeserializerObjectDelegateObject) GetResourceForReference(reference uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("getResourceForReference:"), reference)
	return objectivec.Object{ID: rv}
}
func (o MTLDeserializerObjectDelegateObject) GetSamplerStateForReference(reference uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("getSamplerStateForReference:"), reference)
	return objectivec.Object{ID: rv}
}
func (o MTLDeserializerObjectDelegateObject) GetTextureForReference(reference uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("getTextureForReference:"), reference)
	return objectivec.Object{ID: rv}
}
func (o MTLDeserializerObjectDelegateObject) RegisterArgumentBufferLayoutForReferenceArgumentBufferLayout(reference uint32, layout objectivec.IObject) uint32 {
	rv := objc.SendIfResponds[uint32](o.ID, objc.Sel("registerArgumentBufferLayoutForReference:argumentBufferLayout:"), reference, layout)
	return rv
}
func (o MTLDeserializerObjectDelegateObject) RegisterArgumentEncoderForReferenceArgumentEncoder(reference uint32, encoder objectivec.IObject) uint32 {
	rv := objc.SendIfResponds[uint32](o.ID, objc.Sel("registerArgumentEncoderForReference:argumentEncoder:"), reference, encoder)
	return rv
}
func (o MTLDeserializerObjectDelegateObject) RegisterBufferForReferenceBuffer(reference uint32, buffer objectivec.IObject) uint32 {
	rv := objc.SendIfResponds[uint32](o.ID, objc.Sel("registerBufferForReference:buffer:"), reference, buffer)
	return rv
}
func (o MTLDeserializerObjectDelegateObject) RegisterCommandQueueForReferenceCommandQueue(reference uint32, queue objectivec.IObject) uint32 {
	rv := objc.SendIfResponds[uint32](o.ID, objc.Sel("registerCommandQueueForReference:commandQueue:"), reference, queue)
	return rv
}
func (o MTLDeserializerObjectDelegateObject) RegisterComputePipelineStateForReferenceComputePipeline(reference uint32, pipeline objectivec.IObject) uint32 {
	rv := objc.SendIfResponds[uint32](o.ID, objc.Sel("registerComputePipelineStateForReference:computePipeline:"), reference, pipeline)
	return rv
}
func (o MTLDeserializerObjectDelegateObject) RegisterDepthStencilStateForReferenceDepthStencil(reference uint32, stencil objectivec.IObject) uint32 {
	rv := objc.SendIfResponds[uint32](o.ID, objc.Sel("registerDepthStencilStateForReference:depthStencil:"), reference, stencil)
	return rv
}
func (o MTLDeserializerObjectDelegateObject) RegisterEventForReferenceEvent(reference uint32, event objectivec.IObject) uint32 {
	rv := objc.SendIfResponds[uint32](o.ID, objc.Sel("registerEventForReference:event:"), reference, event)
	return rv
}
func (o MTLDeserializerObjectDelegateObject) RegisterFenceForReferenceFence(reference uint32, fence objectivec.IObject) uint32 {
	rv := objc.SendIfResponds[uint32](o.ID, objc.Sel("registerFenceForReference:fence:"), reference, fence)
	return rv
}
func (o MTLDeserializerObjectDelegateObject) RegisterFunctionForReferenceFunction(reference uint32, function objectivec.IObject) uint32 {
	rv := objc.SendIfResponds[uint32](o.ID, objc.Sel("registerFunctionForReference:function:"), reference, function)
	return rv
}
func (o MTLDeserializerObjectDelegateObject) RegisterHeapForReferenceHeap(reference uint32, heap objectivec.IObject) uint32 {
	rv := objc.SendIfResponds[uint32](o.ID, objc.Sel("registerHeapForReference:heap:"), reference, heap)
	return rv
}
func (o MTLDeserializerObjectDelegateObject) RegisterRenderPipelineStateForReferenceRenderPipeline(reference uint32, pipeline objectivec.IObject) uint32 {
	rv := objc.SendIfResponds[uint32](o.ID, objc.Sel("registerRenderPipelineStateForReference:renderPipeline:"), reference, pipeline)
	return rv
}
func (o MTLDeserializerObjectDelegateObject) RegisterSamplerStateForReferenceSampler(reference uint32, sampler objectivec.IObject) uint32 {
	rv := objc.SendIfResponds[uint32](o.ID, objc.Sel("registerSamplerStateForReference:sampler:"), reference, sampler)
	return rv
}
func (o MTLDeserializerObjectDelegateObject) RegisterTextureForReferenceTexture(reference uint32, texture objectivec.IObject) uint32 {
	rv := objc.SendIfResponds[uint32](o.ID, objc.Sel("registerTextureForReference:texture:"), reference, texture)
	return rv
}

// MTLDeserializerObjectDelegateConfig holds optional typed callbacks for [MTLDeserializerObjectDelegate] methods.
// Set non-nil fields to register the corresponding Objective-C delegate method.
// Methods with nil callbacks are not registered, so [NSObject.RespondsToSelector]
// returns false for them — matching the Objective-C delegate pattern exactly.
type MTLDeserializerObjectDelegateConfig struct {

	// Other Methods
	DeleteArgumentBufferLayoutForReference                       func(reference uint32)
	DeleteArgumentEncoderForReference                            func(reference uint32)
	DeleteBufferForReference                                     func(reference uint32)
	DeleteCommandQueueForReference                               func(reference uint32)
	DeleteComputePipelineStateForReference                       func(reference uint32)
	DeleteDepthStencilStateForReference                          func(reference uint32)
	DeleteEventForReference                                      func(reference uint32)
	DeleteFenceForReference                                      func(reference uint32)
	DeleteFunctionForReference                                   func(reference uint32)
	DeleteHeapForReference                                       func(reference uint32)
	DeleteRenderPipelineStateForReference                        func(reference uint32)
	DeleteResourceForReference                                   func(reference uint32)
	DeleteSamplerStateForReference                               func(reference uint32)
	DeleteTextureForReference                                    func(reference uint32)
	RegisterArgumentBufferLayoutForReferenceArgumentBufferLayout func(reference uint32, layout objectivec.IObject) uint32
	RegisterArgumentEncoderForReferenceArgumentEncoder           func(reference uint32, encoder objectivec.IObject) uint32
	RegisterBufferForReferenceBuffer                             func(reference uint32, buffer objectivec.IObject) uint32
	RegisterCommandQueueForReferenceCommandQueue                 func(reference uint32, queue objectivec.IObject) uint32
	RegisterComputePipelineStateForReferenceComputePipeline      func(reference uint32, pipeline objectivec.IObject) uint32
	RegisterDepthStencilStateForReferenceDepthStencil            func(reference uint32, stencil objectivec.IObject) uint32
	RegisterEventForReferenceEvent                               func(reference uint32, event objectivec.IObject) uint32
	RegisterFenceForReferenceFence                               func(reference uint32, fence objectivec.IObject) uint32
	RegisterFunctionForReferenceFunction                         func(reference uint32, function objectivec.IObject) uint32
	RegisterHeapForReferenceHeap                                 func(reference uint32, heap objectivec.IObject) uint32
	RegisterRenderPipelineStateForReferenceRenderPipeline        func(reference uint32, pipeline objectivec.IObject) uint32
	RegisterSamplerStateForReferenceSampler                      func(reference uint32, sampler objectivec.IObject) uint32
	RegisterTextureForReferenceTexture                           func(reference uint32, texture objectivec.IObject) uint32
}

// NewMTLDeserializerObjectDelegate creates an Objective-C object implementing the [MTLDeserializerObjectDelegate] protocol.
//
// The object implements only the methods set in config, so
// [NSObject.RespondsToSelector] reports optional delegate methods
// accurately. Objects with the same set of methods share one Objective-C
// class, registered on first use, so creating many of them costs no
// class or callback registration. The caller owns the returned object;
// config is dropped when it deallocates.
//
// The returned [MTLDeserializerObjectDelegateObject] satisfies the [MTLDeserializerObjectDelegate] interface
// and can be passed directly to SetDelegate and similar methods.
func NewMTLDeserializerObjectDelegate(config MTLDeserializerObjectDelegateConfig) MTLDeserializerObjectDelegateObject {
	instance, err := delegateClassMTLDeserializerObjectDelegate.New(&config, []bool{
		config.DeleteArgumentBufferLayoutForReference != nil,
		config.DeleteArgumentEncoderForReference != nil,
		config.DeleteBufferForReference != nil,
		config.DeleteCommandQueueForReference != nil,
		config.DeleteComputePipelineStateForReference != nil,
		config.DeleteDepthStencilStateForReference != nil,
		config.DeleteEventForReference != nil,
		config.DeleteFenceForReference != nil,
		config.DeleteFunctionForReference != nil,
		config.DeleteHeapForReference != nil,
		config.DeleteRenderPipelineStateForReference != nil,
		config.DeleteResourceForReference != nil,
		config.DeleteSamplerStateForReference != nil,
		config.DeleteTextureForReference != nil,
		config.RegisterArgumentBufferLayoutForReferenceArgumentBufferLayout != nil,
		config.RegisterArgumentEncoderForReferenceArgumentEncoder != nil,
		config.RegisterBufferForReferenceBuffer != nil,
		config.RegisterCommandQueueForReferenceCommandQueue != nil,
		config.RegisterComputePipelineStateForReferenceComputePipeline != nil,
		config.RegisterDepthStencilStateForReferenceDepthStencil != nil,
		config.RegisterEventForReferenceEvent != nil,
		config.RegisterFenceForReferenceFence != nil,
		config.RegisterFunctionForReferenceFunction != nil,
		config.RegisterHeapForReferenceHeap != nil,
		config.RegisterRenderPipelineStateForReferenceRenderPipeline != nil,
		config.RegisterSamplerStateForReferenceSampler != nil,
		config.RegisterTextureForReferenceTexture != nil,
	})
	if err != nil {
		panic(fmt.Sprintf("NewMTLDeserializerObjectDelegate: %v", err))
	}
	return MTLDeserializerObjectDelegateObjectFromID(instance)
}

// delegateClassMTLDeserializerObjectDelegate holds the Objective-C classes behind
// [NewMTLDeserializerObjectDelegate]. Its methods are shared by every object and find the
// object's [MTLDeserializerObjectDelegateConfig] with [objc.DelegateConfig].
var delegateClassMTLDeserializerObjectDelegate = objc.NewDelegateClass("MTLDeserializerObjectDelegate",
	objc.DelegateMethod{
		Selector: "deleteArgumentBufferLayoutForReference:",
		Fn: func(self objc.ID, _cmd objc.SEL, reference uint32) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*MTLDeserializerObjectDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.DeleteArgumentBufferLayoutForReference == nil {
				return
			}
			fn := _delegateConfig.DeleteArgumentBufferLayoutForReference
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("MTLDeserializerObjectDelegate", "deleteArgumentBufferLayoutForReference:")
				}
			}()
			fn(reference)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "deleteArgumentEncoderForReference:",
		Fn: func(self objc.ID, _cmd objc.SEL, reference uint32) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*MTLDeserializerObjectDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.DeleteArgumentEncoderForReference == nil {
				return
			}
			fn := _delegateConfig.DeleteArgumentEncoderForReference
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("MTLDeserializerObjectDelegate", "deleteArgumentEncoderForReference:")
				}
			}()
			fn(reference)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "deleteBufferForReference:",
		Fn: func(self objc.ID, _cmd objc.SEL, reference uint32) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*MTLDeserializerObjectDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.DeleteBufferForReference == nil {
				return
			}
			fn := _delegateConfig.DeleteBufferForReference
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("MTLDeserializerObjectDelegate", "deleteBufferForReference:")
				}
			}()
			fn(reference)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "deleteCommandQueueForReference:",
		Fn: func(self objc.ID, _cmd objc.SEL, reference uint32) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*MTLDeserializerObjectDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.DeleteCommandQueueForReference == nil {
				return
			}
			fn := _delegateConfig.DeleteCommandQueueForReference
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("MTLDeserializerObjectDelegate", "deleteCommandQueueForReference:")
				}
			}()
			fn(reference)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "deleteComputePipelineStateForReference:",
		Fn: func(self objc.ID, _cmd objc.SEL, reference uint32) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*MTLDeserializerObjectDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.DeleteComputePipelineStateForReference == nil {
				return
			}
			fn := _delegateConfig.DeleteComputePipelineStateForReference
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("MTLDeserializerObjectDelegate", "deleteComputePipelineStateForReference:")
				}
			}()
			fn(reference)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "deleteDepthStencilStateForReference:",
		Fn: func(self objc.ID, _cmd objc.SEL, reference uint32) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*MTLDeserializerObjectDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.DeleteDepthStencilStateForReference == nil {
				return
			}
			fn := _delegateConfig.DeleteDepthStencilStateForReference
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("MTLDeserializerObjectDelegate", "deleteDepthStencilStateForReference:")
				}
			}()
			fn(reference)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "deleteEventForReference:",
		Fn: func(self objc.ID, _cmd objc.SEL, reference uint32) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*MTLDeserializerObjectDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.DeleteEventForReference == nil {
				return
			}
			fn := _delegateConfig.DeleteEventForReference
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("MTLDeserializerObjectDelegate", "deleteEventForReference:")
				}
			}()
			fn(reference)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "deleteFenceForReference:",
		Fn: func(self objc.ID, _cmd objc.SEL, reference uint32) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*MTLDeserializerObjectDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.DeleteFenceForReference == nil {
				return
			}
			fn := _delegateConfig.DeleteFenceForReference
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("MTLDeserializerObjectDelegate", "deleteFenceForReference:")
				}
			}()
			fn(reference)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "deleteFunctionForReference:",
		Fn: func(self objc.ID, _cmd objc.SEL, reference uint32) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*MTLDeserializerObjectDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.DeleteFunctionForReference == nil {
				return
			}
			fn := _delegateConfig.DeleteFunctionForReference
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("MTLDeserializerObjectDelegate", "deleteFunctionForReference:")
				}
			}()
			fn(reference)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "deleteHeapForReference:",
		Fn: func(self objc.ID, _cmd objc.SEL, reference uint32) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*MTLDeserializerObjectDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.DeleteHeapForReference == nil {
				return
			}
			fn := _delegateConfig.DeleteHeapForReference
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("MTLDeserializerObjectDelegate", "deleteHeapForReference:")
				}
			}()
			fn(reference)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "deleteRenderPipelineStateForReference:",
		Fn: func(self objc.ID, _cmd objc.SEL, reference uint32) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*MTLDeserializerObjectDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.DeleteRenderPipelineStateForReference == nil {
				return
			}
			fn := _delegateConfig.DeleteRenderPipelineStateForReference
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("MTLDeserializerObjectDelegate", "deleteRenderPipelineStateForReference:")
				}
			}()
			fn(reference)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "deleteResourceForReference:",
		Fn: func(self objc.ID, _cmd objc.SEL, reference uint32) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*MTLDeserializerObjectDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.DeleteResourceForReference == nil {
				return
			}
			fn := _delegateConfig.DeleteResourceForReference
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("MTLDeserializerObjectDelegate", "deleteResourceForReference:")
				}
			}()
			fn(reference)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "deleteSamplerStateForReference:",
		Fn: func(self objc.ID, _cmd objc.SEL, reference uint32) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*MTLDeserializerObjectDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.DeleteSamplerStateForReference == nil {
				return
			}
			fn := _delegateConfig.DeleteSamplerStateForReference
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("MTLDeserializerObjectDelegate", "deleteSamplerStateForReference:")
				}
			}()
			fn(reference)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "deleteTextureForReference:",
		Fn: func(self objc.ID, _cmd objc.SEL, reference uint32) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*MTLDeserializerObjectDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.DeleteTextureForReference == nil {
				return
			}
			fn := _delegateConfig.DeleteTextureForReference
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("MTLDeserializerObjectDelegate", "deleteTextureForReference:")
				}
			}()
			fn(reference)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "registerArgumentBufferLayoutForReference:argumentBufferLayout:",
		Fn: func(self objc.ID, _cmd objc.SEL, reference uint32, layoutID objc.ID) (_delegateResult uint32) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*MTLDeserializerObjectDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.RegisterArgumentBufferLayoutForReferenceArgumentBufferLayout == nil {
				return
			}
			fn := _delegateConfig.RegisterArgumentBufferLayoutForReferenceArgumentBufferLayout
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("MTLDeserializerObjectDelegate", "registerArgumentBufferLayoutForReference:argumentBufferLayout:")
				}
			}()
			layout := objectivec.ObjectFromID(layoutID)
			_delegateResult = fn(reference, layout)
			_delegateDone = true
			return _delegateResult
		},
	},
	objc.DelegateMethod{
		Selector: "registerArgumentEncoderForReference:argumentEncoder:",
		Fn: func(self objc.ID, _cmd objc.SEL, reference uint32, encoderID objc.ID) (_delegateResult uint32) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*MTLDeserializerObjectDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.RegisterArgumentEncoderForReferenceArgumentEncoder == nil {
				return
			}
			fn := _delegateConfig.RegisterArgumentEncoderForReferenceArgumentEncoder
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("MTLDeserializerObjectDelegate", "registerArgumentEncoderForReference:argumentEncoder:")
				}
			}()
			encoder := objectivec.ObjectFromID(encoderID)
			_delegateResult = fn(reference, encoder)
			_delegateDone = true
			return _delegateResult
		},
	},
	objc.DelegateMethod{
		Selector: "registerBufferForReference:buffer:",
		Fn: func(self objc.ID, _cmd objc.SEL, reference uint32, bufferID objc.ID) (_delegateResult uint32) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*MTLDeserializerObjectDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.RegisterBufferForReferenceBuffer == nil {
				return
			}
			fn := _delegateConfig.RegisterBufferForReferenceBuffer
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("MTLDeserializerObjectDelegate", "registerBufferForReference:buffer:")
				}
			}()
			buffer := objectivec.ObjectFromID(bufferID)
			_delegateResult = fn(reference, buffer)
			_delegateDone = true
			return _delegateResult
		},
	},
	objc.DelegateMethod{
		Selector: "registerCommandQueueForReference:commandQueue:",
		Fn: func(self objc.ID, _cmd objc.SEL, reference uint32, queueID objc.ID) (_delegateResult uint32) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*MTLDeserializerObjectDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.RegisterCommandQueueForReferenceCommandQueue == nil {
				return
			}
			fn := _delegateConfig.RegisterCommandQueueForReferenceCommandQueue
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("MTLDeserializerObjectDelegate", "registerCommandQueueForReference:commandQueue:")
				}
			}()
			queue := objectivec.ObjectFromID(queueID)
			_delegateResult = fn(reference, queue)
			_delegateDone = true
			return _delegateResult
		},
	},
	objc.DelegateMethod{
		Selector: "registerComputePipelineStateForReference:computePipeline:",
		Fn: func(self objc.ID, _cmd objc.SEL, reference uint32, pipelineID objc.ID) (_delegateResult uint32) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*MTLDeserializerObjectDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.RegisterComputePipelineStateForReferenceComputePipeline == nil {
				return
			}
			fn := _delegateConfig.RegisterComputePipelineStateForReferenceComputePipeline
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("MTLDeserializerObjectDelegate", "registerComputePipelineStateForReference:computePipeline:")
				}
			}()
			pipeline := objectivec.ObjectFromID(pipelineID)
			_delegateResult = fn(reference, pipeline)
			_delegateDone = true
			return _delegateResult
		},
	},
	objc.DelegateMethod{
		Selector: "registerDepthStencilStateForReference:depthStencil:",
		Fn: func(self objc.ID, _cmd objc.SEL, reference uint32, stencilID objc.ID) (_delegateResult uint32) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*MTLDeserializerObjectDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.RegisterDepthStencilStateForReferenceDepthStencil == nil {
				return
			}
			fn := _delegateConfig.RegisterDepthStencilStateForReferenceDepthStencil
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("MTLDeserializerObjectDelegate", "registerDepthStencilStateForReference:depthStencil:")
				}
			}()
			stencil := objectivec.ObjectFromID(stencilID)
			_delegateResult = fn(reference, stencil)
			_delegateDone = true
			return _delegateResult
		},
	},
	objc.DelegateMethod{
		Selector: "registerEventForReference:event:",
		Fn: func(self objc.ID, _cmd objc.SEL, reference uint32, eventID objc.ID) (_delegateResult uint32) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*MTLDeserializerObjectDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.RegisterEventForReferenceEvent == nil {
				return
			}
			fn := _delegateConfig.RegisterEventForReferenceEvent
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("MTLDeserializerObjectDelegate", "registerEventForReference:event:")
				}
			}()
			event := objectivec.ObjectFromID(eventID)
			_delegateResult = fn(reference, event)
			_delegateDone = true
			return _delegateResult
		},
	},
	objc.DelegateMethod{
		Selector: "registerFenceForReference:fence:",
		Fn: func(self objc.ID, _cmd objc.SEL, reference uint32, fenceID objc.ID) (_delegateResult uint32) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*MTLDeserializerObjectDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.RegisterFenceForReferenceFence == nil {
				return
			}
			fn := _delegateConfig.RegisterFenceForReferenceFence
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("MTLDeserializerObjectDelegate", "registerFenceForReference:fence:")
				}
			}()
			fence := objectivec.ObjectFromID(fenceID)
			_delegateResult = fn(reference, fence)
			_delegateDone = true
			return _delegateResult
		},
	},
	objc.DelegateMethod{
		Selector: "registerFunctionForReference:function:",
		Fn: func(self objc.ID, _cmd objc.SEL, reference uint32, functionID objc.ID) (_delegateResult uint32) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*MTLDeserializerObjectDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.RegisterFunctionForReferenceFunction == nil {
				return
			}
			fn := _delegateConfig.RegisterFunctionForReferenceFunction
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("MTLDeserializerObjectDelegate", "registerFunctionForReference:function:")
				}
			}()
			function := objectivec.ObjectFromID(functionID)
			_delegateResult = fn(reference, function)
			_delegateDone = true
			return _delegateResult
		},
	},
	objc.DelegateMethod{
		Selector: "registerHeapForReference:heap:",
		Fn: func(self objc.ID, _cmd objc.SEL, reference uint32, heapID objc.ID) (_delegateResult uint32) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*MTLDeserializerObjectDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.RegisterHeapForReferenceHeap == nil {
				return
			}
			fn := _delegateConfig.RegisterHeapForReferenceHeap
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("MTLDeserializerObjectDelegate", "registerHeapForReference:heap:")
				}
			}()
			heap := objectivec.ObjectFromID(heapID)
			_delegateResult = fn(reference, heap)
			_delegateDone = true
			return _delegateResult
		},
	},
	objc.DelegateMethod{
		Selector: "registerRenderPipelineStateForReference:renderPipeline:",
		Fn: func(self objc.ID, _cmd objc.SEL, reference uint32, pipelineID objc.ID) (_delegateResult uint32) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*MTLDeserializerObjectDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.RegisterRenderPipelineStateForReferenceRenderPipeline == nil {
				return
			}
			fn := _delegateConfig.RegisterRenderPipelineStateForReferenceRenderPipeline
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("MTLDeserializerObjectDelegate", "registerRenderPipelineStateForReference:renderPipeline:")
				}
			}()
			pipeline := objectivec.ObjectFromID(pipelineID)
			_delegateResult = fn(reference, pipeline)
			_delegateDone = true
			return _delegateResult
		},
	},
	objc.DelegateMethod{
		Selector: "registerSamplerStateForReference:sampler:",
		Fn: func(self objc.ID, _cmd objc.SEL, reference uint32, samplerID objc.ID) (_delegateResult uint32) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*MTLDeserializerObjectDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.RegisterSamplerStateForReferenceSampler == nil {
				return
			}
			fn := _delegateConfig.RegisterSamplerStateForReferenceSampler
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("MTLDeserializerObjectDelegate", "registerSamplerStateForReference:sampler:")
				}
			}()
			sampler := objectivec.ObjectFromID(samplerID)
			_delegateResult = fn(reference, sampler)
			_delegateDone = true
			return _delegateResult
		},
	},
	objc.DelegateMethod{
		Selector: "registerTextureForReference:texture:",
		Fn: func(self objc.ID, _cmd objc.SEL, reference uint32, textureID objc.ID) (_delegateResult uint32) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*MTLDeserializerObjectDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.RegisterTextureForReferenceTexture == nil {
				return
			}
			fn := _delegateConfig.RegisterTextureForReferenceTexture
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("MTLDeserializerObjectDelegate", "registerTextureForReference:texture:")
				}
			}()
			texture := objectivec.ObjectFromID(textureID)
			_delegateResult = fn(reference, texture)
			_delegateDone = true
			return _delegateResult
		},
	},
)
