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

	// DeleteSamplerStateForReference protocol.
	DeleteSamplerStateForReference(reference uint32)

	// DeleteBufferForReference protocol.
	DeleteBufferForReference(reference uint32)

	// DeleteComputePipelineStateForReference protocol.
	DeleteComputePipelineStateForReference(reference uint32)

	// DeleteDepthStencilStateForReference protocol.
	DeleteDepthStencilStateForReference(reference uint32)

	// DeleteFenceForReference protocol.
	DeleteFenceForReference(reference uint32)

	// DeleteFunctionForReference protocol.
	DeleteFunctionForReference(reference uint32)

	// DeleteHeapForReference protocol.
	DeleteHeapForReference(reference uint32)

	// DeleteRenderPipelineStateForReference protocol.
	DeleteRenderPipelineStateForReference(reference uint32)

	// DeleteTextureForReference protocol.
	DeleteTextureForReference(reference uint32)

	// GetBufferForReference protocol.
	GetBufferForReference(reference uint32) objectivec.IObject

	// GetComputePipelineStateForReference protocol.
	GetComputePipelineStateForReference(reference uint32) objectivec.IObject

	// GetDepthStencilStateForReference protocol.
	GetDepthStencilStateForReference(reference uint32) objectivec.IObject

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

	// GetEventForReference protocol.
	GetEventForReference(reference uint32) objectivec.IObject

	// RegisterBufferForReferenceBuffer protocol.
	RegisterBufferForReferenceBuffer(reference uint32, buffer objectivec.IObject) uint32

	// RegisterCommandQueueForReferenceCommandQueue protocol.
	RegisterCommandQueueForReferenceCommandQueue(reference uint32, queue objectivec.IObject) uint32

	// GetArgumentEncoderForReference protocol.
	GetArgumentEncoderForReference(reference uint32) objectivec.IObject

	// DeleteCommandQueueForReference protocol.
	DeleteCommandQueueForReference(reference uint32)

	// DeleteArgumentBufferLayoutForReference protocol.
	DeleteArgumentBufferLayoutForReference(reference uint32)

	// DeleteArgumentEncoderForReference protocol.
	DeleteArgumentEncoderForReference(reference uint32)

	// DeleteEventForReference protocol.
	DeleteEventForReference(reference uint32)

	// DeleteResourceForReference protocol.
	DeleteResourceForReference(reference uint32)

	// GetArgumentBufferLayoutForReference protocol.
	GetArgumentBufferLayoutForReference(reference uint32) objectivec.IObject

	// GetCommandQueueForReference protocol.
	GetCommandQueueForReference(reference uint32) objectivec.IObject

	// RegisterArgumentBufferLayoutForReferenceArgumentBufferLayout protocol.
	RegisterArgumentBufferLayoutForReferenceArgumentBufferLayout(reference uint32, layout objectivec.IObject) uint32

	// RegisterArgumentEncoderForReferenceArgumentEncoder protocol.
	RegisterArgumentEncoderForReferenceArgumentEncoder(reference uint32, encoder objectivec.IObject) uint32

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

func (o MTLDeserializerObjectDelegateObject) DeleteSamplerStateForReference(reference uint32) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("deleteSamplerStateForReference:"), reference)
}
func (o MTLDeserializerObjectDelegateObject) DeleteBufferForReference(reference uint32) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("deleteBufferForReference:"), reference)
}
func (o MTLDeserializerObjectDelegateObject) DeleteComputePipelineStateForReference(reference uint32) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("deleteComputePipelineStateForReference:"), reference)
}
func (o MTLDeserializerObjectDelegateObject) DeleteDepthStencilStateForReference(reference uint32) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("deleteDepthStencilStateForReference:"), reference)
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
func (o MTLDeserializerObjectDelegateObject) DeleteTextureForReference(reference uint32) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("deleteTextureForReference:"), reference)
}
func (o MTLDeserializerObjectDelegateObject) GetBufferForReference(reference uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("getBufferForReference:"), reference)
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
func (o MTLDeserializerObjectDelegateObject) GetEventForReference(reference uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("getEventForReference:"), reference)
	return objectivec.Object{ID: rv}
}
func (o MTLDeserializerObjectDelegateObject) RegisterBufferForReferenceBuffer(reference uint32, buffer objectivec.IObject) uint32 {
	rv := objc.SendIfResponds[uint32](o.ID, objc.Sel("registerBufferForReference:buffer:"), reference, buffer)
	return rv
}
func (o MTLDeserializerObjectDelegateObject) RegisterCommandQueueForReferenceCommandQueue(reference uint32, queue objectivec.IObject) uint32 {
	rv := objc.SendIfResponds[uint32](o.ID, objc.Sel("registerCommandQueueForReference:commandQueue:"), reference, queue)
	return rv
}
func (o MTLDeserializerObjectDelegateObject) GetArgumentEncoderForReference(reference uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("getArgumentEncoderForReference:"), reference)
	return objectivec.Object{ID: rv}
}
func (o MTLDeserializerObjectDelegateObject) DeleteCommandQueueForReference(reference uint32) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("deleteCommandQueueForReference:"), reference)
}
func (o MTLDeserializerObjectDelegateObject) DeleteArgumentBufferLayoutForReference(reference uint32) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("deleteArgumentBufferLayoutForReference:"), reference)
}
func (o MTLDeserializerObjectDelegateObject) DeleteArgumentEncoderForReference(reference uint32) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("deleteArgumentEncoderForReference:"), reference)
}
func (o MTLDeserializerObjectDelegateObject) DeleteEventForReference(reference uint32) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("deleteEventForReference:"), reference)
}
func (o MTLDeserializerObjectDelegateObject) DeleteResourceForReference(reference uint32) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("deleteResourceForReference:"), reference)
}
func (o MTLDeserializerObjectDelegateObject) GetArgumentBufferLayoutForReference(reference uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("getArgumentBufferLayoutForReference:"), reference)
	return objectivec.Object{ID: rv}
}
func (o MTLDeserializerObjectDelegateObject) GetCommandQueueForReference(reference uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("getCommandQueueForReference:"), reference)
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
	DeleteSamplerStateForReference         func(reference uint32)
	DeleteBufferForReference               func(reference uint32)
	DeleteComputePipelineStateForReference func(reference uint32)
	DeleteDepthStencilStateForReference    func(reference uint32)
	DeleteFenceForReference                func(reference uint32)
	DeleteFunctionForReference             func(reference uint32)
	DeleteHeapForReference                 func(reference uint32)
	DeleteRenderPipelineStateForReference  func(reference uint32)
	DeleteTextureForReference              func(reference uint32)
	DeleteCommandQueueForReference         func(reference uint32)
	DeleteArgumentBufferLayoutForReference func(reference uint32)
	DeleteArgumentEncoderForReference      func(reference uint32)
	DeleteEventForReference                func(reference uint32)
	DeleteResourceForReference             func(reference uint32)
}

// NewMTLDeserializerObjectDelegate creates an Objective-C object implementing the [MTLDeserializerObjectDelegate] protocol.
//
// Each call registers a unique Objective-C class containing only the methods
// set in config. This means [NSObject.RespondsToSelector] works correctly
// for optional delegate methods — only non-nil callbacks are registered.
//
// The returned [MTLDeserializerObjectDelegateObject] satisfies the [MTLDeserializerObjectDelegate] interface
// and can be passed directly to SetDelegate and similar methods.
func NewMTLDeserializerObjectDelegate(config MTLDeserializerObjectDelegateConfig) MTLDeserializerObjectDelegateObject {
	n := delegateClassCounter.Add(1)
	className := fmt.Sprintf("GoMTLDeserializerObjectDelegate_%d", n)

	var methods []objc.MethodDef

	if config.DeleteSamplerStateForReference != nil {
		fn := config.DeleteSamplerStateForReference
		methods = append(methods, objc.MethodDef{
			Cmd: objc.RegisterName("deleteSamplerStateForReference:"),
			Fn: func(self objc.ID, _cmd objc.SEL, reference uint32) {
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
		})
	}

	if config.DeleteBufferForReference != nil {
		fn := config.DeleteBufferForReference
		methods = append(methods, objc.MethodDef{
			Cmd: objc.RegisterName("deleteBufferForReference:"),
			Fn: func(self objc.ID, _cmd objc.SEL, reference uint32) {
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
		})
	}

	if config.DeleteComputePipelineStateForReference != nil {
		fn := config.DeleteComputePipelineStateForReference
		methods = append(methods, objc.MethodDef{
			Cmd: objc.RegisterName("deleteComputePipelineStateForReference:"),
			Fn: func(self objc.ID, _cmd objc.SEL, reference uint32) {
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
		})
	}

	if config.DeleteDepthStencilStateForReference != nil {
		fn := config.DeleteDepthStencilStateForReference
		methods = append(methods, objc.MethodDef{
			Cmd: objc.RegisterName("deleteDepthStencilStateForReference:"),
			Fn: func(self objc.ID, _cmd objc.SEL, reference uint32) {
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
		})
	}

	if config.DeleteFenceForReference != nil {
		fn := config.DeleteFenceForReference
		methods = append(methods, objc.MethodDef{
			Cmd: objc.RegisterName("deleteFenceForReference:"),
			Fn: func(self objc.ID, _cmd objc.SEL, reference uint32) {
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
		})
	}

	if config.DeleteFunctionForReference != nil {
		fn := config.DeleteFunctionForReference
		methods = append(methods, objc.MethodDef{
			Cmd: objc.RegisterName("deleteFunctionForReference:"),
			Fn: func(self objc.ID, _cmd objc.SEL, reference uint32) {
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
		})
	}

	if config.DeleteHeapForReference != nil {
		fn := config.DeleteHeapForReference
		methods = append(methods, objc.MethodDef{
			Cmd: objc.RegisterName("deleteHeapForReference:"),
			Fn: func(self objc.ID, _cmd objc.SEL, reference uint32) {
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
		})
	}

	if config.DeleteRenderPipelineStateForReference != nil {
		fn := config.DeleteRenderPipelineStateForReference
		methods = append(methods, objc.MethodDef{
			Cmd: objc.RegisterName("deleteRenderPipelineStateForReference:"),
			Fn: func(self objc.ID, _cmd objc.SEL, reference uint32) {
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
		})
	}

	if config.DeleteTextureForReference != nil {
		fn := config.DeleteTextureForReference
		methods = append(methods, objc.MethodDef{
			Cmd: objc.RegisterName("deleteTextureForReference:"),
			Fn: func(self objc.ID, _cmd objc.SEL, reference uint32) {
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
		})
	}

	if config.DeleteCommandQueueForReference != nil {
		fn := config.DeleteCommandQueueForReference
		methods = append(methods, objc.MethodDef{
			Cmd: objc.RegisterName("deleteCommandQueueForReference:"),
			Fn: func(self objc.ID, _cmd objc.SEL, reference uint32) {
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
		})
	}

	if config.DeleteArgumentBufferLayoutForReference != nil {
		fn := config.DeleteArgumentBufferLayoutForReference
		methods = append(methods, objc.MethodDef{
			Cmd: objc.RegisterName("deleteArgumentBufferLayoutForReference:"),
			Fn: func(self objc.ID, _cmd objc.SEL, reference uint32) {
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
		})
	}

	if config.DeleteArgumentEncoderForReference != nil {
		fn := config.DeleteArgumentEncoderForReference
		methods = append(methods, objc.MethodDef{
			Cmd: objc.RegisterName("deleteArgumentEncoderForReference:"),
			Fn: func(self objc.ID, _cmd objc.SEL, reference uint32) {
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
		})
	}

	if config.DeleteEventForReference != nil {
		fn := config.DeleteEventForReference
		methods = append(methods, objc.MethodDef{
			Cmd: objc.RegisterName("deleteEventForReference:"),
			Fn: func(self objc.ID, _cmd objc.SEL, reference uint32) {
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
		})
	}

	if config.DeleteResourceForReference != nil {
		fn := config.DeleteResourceForReference
		methods = append(methods, objc.MethodDef{
			Cmd: objc.RegisterName("deleteResourceForReference:"),
			Fn: func(self objc.ID, _cmd objc.SEL, reference uint32) {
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
		})
	}

	nsObjectClass := objc.GetClass("NSObject")
	proto := objc.GetProtocol("MTLDeserializerObjectDelegate")

	var protocols []*objc.Protocol
	if proto != nil {
		protocols = append(protocols, proto)
	}

	cls, err := objc.RegisterClass(className, nsObjectClass, protocols, nil, methods)
	if err != nil {
		panic(fmt.Sprintf("NewMTLDeserializerObjectDelegate: RegisterClass %s: %v", className, err))
	}

	instance := objc.ID(cls).Send(objc.RegisterName("alloc")).Send(objc.RegisterName("init"))
	return MTLDeserializerObjectDelegateObjectFromID(instance)
}
