// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"context"
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/internal/objcresult"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [CaptureMTL4Compiler] class.
var (
	_CaptureMTL4CompilerClass     CaptureMTL4CompilerClass
	_CaptureMTL4CompilerClassOnce sync.Once
)

func getCaptureMTL4CompilerClass() CaptureMTL4CompilerClass {
	_CaptureMTL4CompilerClassOnce.Do(func() {
		_CaptureMTL4CompilerClass = CaptureMTL4CompilerClass{class: objc.GetClass("CaptureMTL4Compiler")}
	})
	return _CaptureMTL4CompilerClass
}

// GetCaptureMTL4CompilerClass returns the class object for CaptureMTL4Compiler.
func GetCaptureMTL4CompilerClass() CaptureMTL4CompilerClass {
	return getCaptureMTL4CompilerClass()
}

type CaptureMTL4CompilerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc CaptureMTL4CompilerClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc CaptureMTL4CompilerClass) Alloc() CaptureMTL4Compiler {
	rv := objc.SendIfResponds[CaptureMTL4Compiler](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [CaptureMTL4Compiler.GetBaseObject]
//   - [CaptureMTL4Compiler.Cancel]
//   - [CaptureMTL4Compiler.CaptureDevice]
//   - [CaptureMTL4Compiler.Device]
//   - [CaptureMTL4Compiler.Label]
//   - [CaptureMTL4Compiler.NewComputePipelineStateWithDescriptorCompilerTaskOptionsCompletionHandler]
//   - [CaptureMTL4Compiler.NewComputePipelineStateWithDescriptorCompilerTaskOptionsError]
//   - [CaptureMTL4Compiler.NewComputePipelineStateWithDescriptorDynamicLinkingDescriptorCompilerTaskOptionsCompletionHandler]
//   - [CaptureMTL4Compiler.NewComputePipelineStateWithDescriptorDynamicLinkingDescriptorCompilerTaskOptionsError]
//   - [CaptureMTL4Compiler.NewDynamicLibraryCompletionHandler]
//   - [CaptureMTL4Compiler.NewDynamicLibraryError]
//   - [CaptureMTL4Compiler.NewDynamicLibraryWithURLCompletionHandler]
//   - [CaptureMTL4Compiler.NewDynamicLibraryWithURLError]
//   - [CaptureMTL4Compiler.NewLibraryWithDescriptorCompletionHandler]
//   - [CaptureMTL4Compiler.NewLibraryWithDescriptorError]
//   - [CaptureMTL4Compiler.NewMachineLearningPipelineStateWithDescriptorCompletionHandler]
//   - [CaptureMTL4Compiler.NewMachineLearningPipelineStateWithDescriptorError]
//   - [CaptureMTL4Compiler.NewRenderPipelineStateBySpecializationWithDescriptorPipelineCompletionHandler]
//   - [CaptureMTL4Compiler.NewRenderPipelineStateBySpecializationWithDescriptorPipelineError]
//   - [CaptureMTL4Compiler.NewRenderPipelineStateWithDescriptorCompilerTaskOptionsCompletionHandler]
//   - [CaptureMTL4Compiler.NewRenderPipelineStateWithDescriptorCompilerTaskOptionsError]
//   - [CaptureMTL4Compiler.NewRenderPipelineStateWithDescriptorDynamicLinkingDescriptorCompilerTaskOptionsCompletionHandler]
//   - [CaptureMTL4Compiler.NewRenderPipelineStateWithDescriptorDynamicLinkingDescriptorCompilerTaskOptionsError]
//   - [CaptureMTL4Compiler.OriginalObject]
//   - [CaptureMTL4Compiler.PipelineDataSetSerializer]
//   - [CaptureMTL4Compiler.StreamReference]
//   - [CaptureMTL4Compiler.Touch]
//   - [CaptureMTL4Compiler.TraceContext]
//   - [CaptureMTL4Compiler.TraceStream]
//   - [CaptureMTL4Compiler.InitWithBaseObjectCaptureDeviceDescriptor]
//   - [CaptureMTL4Compiler.DebugDescription]
//   - [CaptureMTL4Compiler.Description]
//   - [CaptureMTL4Compiler.Hash]
//   - [CaptureMTL4Compiler.Superclass]
type CaptureMTL4Compiler struct {
	objectivec.Object
}

// CaptureMTL4CompilerFromID constructs a [CaptureMTL4Compiler] from an objc.ID.
func CaptureMTL4CompilerFromID(id objc.ID) CaptureMTL4Compiler {
	return CaptureMTL4Compiler{objectivec.Object{ID: id}}
}

// Ensure CaptureMTL4Compiler implements ICaptureMTL4Compiler.
var _ ICaptureMTL4Compiler = CaptureMTL4Compiler{}

// An interface definition for the [CaptureMTL4Compiler] class.
//
// # Methods
//
//   - [ICaptureMTL4Compiler.GetBaseObject]
//   - [ICaptureMTL4Compiler.Cancel]
//   - [ICaptureMTL4Compiler.CaptureDevice]
//   - [ICaptureMTL4Compiler.Device]
//   - [ICaptureMTL4Compiler.Label]
//   - [ICaptureMTL4Compiler.NewComputePipelineStateWithDescriptorCompilerTaskOptionsCompletionHandler]
//   - [ICaptureMTL4Compiler.NewComputePipelineStateWithDescriptorCompilerTaskOptionsError]
//   - [ICaptureMTL4Compiler.NewComputePipelineStateWithDescriptorDynamicLinkingDescriptorCompilerTaskOptionsCompletionHandler]
//   - [ICaptureMTL4Compiler.NewComputePipelineStateWithDescriptorDynamicLinkingDescriptorCompilerTaskOptionsError]
//   - [ICaptureMTL4Compiler.NewDynamicLibraryCompletionHandler]
//   - [ICaptureMTL4Compiler.NewDynamicLibraryError]
//   - [ICaptureMTL4Compiler.NewDynamicLibraryWithURLCompletionHandler]
//   - [ICaptureMTL4Compiler.NewDynamicLibraryWithURLError]
//   - [ICaptureMTL4Compiler.NewLibraryWithDescriptorCompletionHandler]
//   - [ICaptureMTL4Compiler.NewLibraryWithDescriptorError]
//   - [ICaptureMTL4Compiler.NewMachineLearningPipelineStateWithDescriptorCompletionHandler]
//   - [ICaptureMTL4Compiler.NewMachineLearningPipelineStateWithDescriptorError]
//   - [ICaptureMTL4Compiler.NewRenderPipelineStateBySpecializationWithDescriptorPipelineCompletionHandler]
//   - [ICaptureMTL4Compiler.NewRenderPipelineStateBySpecializationWithDescriptorPipelineError]
//   - [ICaptureMTL4Compiler.NewRenderPipelineStateWithDescriptorCompilerTaskOptionsCompletionHandler]
//   - [ICaptureMTL4Compiler.NewRenderPipelineStateWithDescriptorCompilerTaskOptionsError]
//   - [ICaptureMTL4Compiler.NewRenderPipelineStateWithDescriptorDynamicLinkingDescriptorCompilerTaskOptionsCompletionHandler]
//   - [ICaptureMTL4Compiler.NewRenderPipelineStateWithDescriptorDynamicLinkingDescriptorCompilerTaskOptionsError]
//   - [ICaptureMTL4Compiler.OriginalObject]
//   - [ICaptureMTL4Compiler.PipelineDataSetSerializer]
//   - [ICaptureMTL4Compiler.StreamReference]
//   - [ICaptureMTL4Compiler.Touch]
//   - [ICaptureMTL4Compiler.TraceContext]
//   - [ICaptureMTL4Compiler.TraceStream]
//   - [ICaptureMTL4Compiler.InitWithBaseObjectCaptureDeviceDescriptor]
//   - [ICaptureMTL4Compiler.DebugDescription]
//   - [ICaptureMTL4Compiler.Description]
//   - [ICaptureMTL4Compiler.Hash]
//   - [ICaptureMTL4Compiler.Superclass]
type ICaptureMTL4Compiler interface {
	objectivec.IObject

	// Topic: Methods

	GetBaseObject() unsafe.Pointer
	Cancel()
	CaptureDevice() ICaptureMTLDevice
	Device() unsafe.Pointer
	Label() string
	NewComputePipelineStateWithDescriptorCompilerTaskOptionsCompletionHandler(descriptor objectivec.IObject, options objectivec.IObject, handler ErrorHandler) objectivec.IObject
	NewComputePipelineStateWithDescriptorCompilerTaskOptionsError(descriptor objectivec.IObject, options objectivec.IObject) (objectivec.IObject, error)
	NewComputePipelineStateWithDescriptorDynamicLinkingDescriptorCompilerTaskOptionsCompletionHandler(descriptor objectivec.IObject, descriptor2 objectivec.IObject, options objectivec.IObject, handler ErrorHandler) objectivec.IObject
	NewComputePipelineStateWithDescriptorDynamicLinkingDescriptorCompilerTaskOptionsError(descriptor objectivec.IObject, descriptor2 objectivec.IObject, options objectivec.IObject) (objectivec.IObject, error)
	NewDynamicLibraryCompletionHandler(library objectivec.IObject, handler ErrorHandler) objectivec.IObject
	NewDynamicLibraryError(library objectivec.IObject) (objectivec.IObject, error)
	NewDynamicLibraryWithURLCompletionHandler(url foundation.NSURL, handler ErrorHandler) objectivec.IObject
	NewDynamicLibraryWithURLError(url foundation.NSURL) (objectivec.IObject, error)
	NewLibraryWithDescriptorCompletionHandler(descriptor objectivec.IObject, handler ErrorHandler) objectivec.IObject
	NewLibraryWithDescriptorError(descriptor objectivec.IObject) (objectivec.IObject, error)
	NewMachineLearningPipelineStateWithDescriptorCompletionHandler(descriptor objectivec.IObject, handler ErrorHandler) objectivec.IObject
	NewMachineLearningPipelineStateWithDescriptorError(descriptor objectivec.IObject) (objectivec.IObject, error)
	NewRenderPipelineStateBySpecializationWithDescriptorPipelineCompletionHandler(descriptor objectivec.IObject, pipeline objectivec.IObject, handler ErrorHandler) objectivec.IObject
	NewRenderPipelineStateBySpecializationWithDescriptorPipelineError(descriptor objectivec.IObject, pipeline objectivec.IObject) (objectivec.IObject, error)
	NewRenderPipelineStateWithDescriptorCompilerTaskOptionsCompletionHandler(descriptor objectivec.IObject, options objectivec.IObject, handler ErrorHandler) objectivec.IObject
	NewRenderPipelineStateWithDescriptorCompilerTaskOptionsError(descriptor objectivec.IObject, options objectivec.IObject) (objectivec.IObject, error)
	NewRenderPipelineStateWithDescriptorDynamicLinkingDescriptorCompilerTaskOptionsCompletionHandler(descriptor objectivec.IObject, descriptor2 objectivec.IObject, options objectivec.IObject, handler ErrorHandler) objectivec.IObject
	NewRenderPipelineStateWithDescriptorDynamicLinkingDescriptorCompilerTaskOptionsError(descriptor objectivec.IObject, descriptor2 objectivec.IObject, options objectivec.IObject) (objectivec.IObject, error)
	OriginalObject() objectivec.IObject
	PipelineDataSetSerializer() unsafe.Pointer
	StreamReference() uint64
	Touch()
	TraceContext() GTTraceContextRef
	TraceStream() GTTraceStreamRef
	InitWithBaseObjectCaptureDeviceDescriptor(object objectivec.IObject, device objectivec.IObject, descriptor objectivec.IObject) CaptureMTL4Compiler
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (c CaptureMTL4Compiler) Init() CaptureMTL4Compiler {
	rv := objc.SendIfResponds[CaptureMTL4Compiler](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c CaptureMTL4Compiler) Autorelease() CaptureMTL4Compiler {
	rv := objc.SendIfResponds[CaptureMTL4Compiler](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewCaptureMTL4Compiler creates a new CaptureMTL4Compiler instance.
func NewCaptureMTL4Compiler() CaptureMTL4Compiler {
	class := getCaptureMTL4CompilerClass()
	rv := objc.SendIfResponds[CaptureMTL4Compiler](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewCaptureMTL4CompilerWithBaseObjectCaptureDeviceDescriptor(object objectivec.IObject, device objectivec.IObject, descriptor objectivec.IObject) CaptureMTL4Compiler {
	instance := getCaptureMTL4CompilerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBaseObject:captureDevice:descriptor:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return CaptureMTL4Compiler{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBaseObject:captureDevice:descriptor:"), object, device, descriptor)
	return CaptureMTL4CompilerFromID(rv)
}

func (c CaptureMTL4Compiler) Cancel() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("cancel"))
}
func (c CaptureMTL4Compiler) NewComputePipelineStateWithDescriptorCompilerTaskOptionsCompletionHandler(descriptor objectivec.IObject, options objectivec.IObject, handler ErrorHandler) objectivec.IObject {
	_block2, _cleanup2 := NewErrorBlock(handler)
	defer _cleanup2()
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newComputePipelineStateWithDescriptor:compilerTaskOptions:completionHandler:"), descriptor, options, _block2)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTL4Compiler) NewComputePipelineStateWithDescriptorCompilerTaskOptionsError(descriptor objectivec.IObject, options objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newComputePipelineStateWithDescriptor:compilerTaskOptions:error:"), descriptor, options, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (c CaptureMTL4Compiler) NewComputePipelineStateWithDescriptorDynamicLinkingDescriptorCompilerTaskOptionsCompletionHandler(descriptor objectivec.IObject, descriptor2 objectivec.IObject, options objectivec.IObject, handler ErrorHandler) objectivec.IObject {
	_block3, _cleanup3 := NewErrorBlock(handler)
	defer _cleanup3()
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newComputePipelineStateWithDescriptor:dynamicLinkingDescriptor:compilerTaskOptions:completionHandler:"), descriptor, descriptor2, options, _block3)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTL4Compiler) NewComputePipelineStateWithDescriptorDynamicLinkingDescriptorCompilerTaskOptionsError(descriptor objectivec.IObject, descriptor2 objectivec.IObject, options objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newComputePipelineStateWithDescriptor:dynamicLinkingDescriptor:compilerTaskOptions:error:"), descriptor, descriptor2, options, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (c CaptureMTL4Compiler) NewDynamicLibraryCompletionHandler(library objectivec.IObject, handler ErrorHandler) objectivec.IObject {
	_block1, _cleanup1 := NewErrorBlock(handler)
	defer _cleanup1()
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newDynamicLibrary:completionHandler:"), library, _block1)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTL4Compiler) NewDynamicLibraryError(library objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newDynamicLibrary:error:"), library, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (c CaptureMTL4Compiler) NewDynamicLibraryWithURLCompletionHandler(url foundation.NSURL, handler ErrorHandler) objectivec.IObject {
	_block1, _cleanup1 := NewErrorBlock(handler)
	defer _cleanup1()
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newDynamicLibraryWithURL:completionHandler:"), url, _block1)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTL4Compiler) NewDynamicLibraryWithURLError(url foundation.NSURL) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newDynamicLibraryWithURL:error:"), url, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (c CaptureMTL4Compiler) NewLibraryWithDescriptorCompletionHandler(descriptor objectivec.IObject, handler ErrorHandler) objectivec.IObject {
	_block1, _cleanup1 := NewErrorBlock(handler)
	defer _cleanup1()
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newLibraryWithDescriptor:completionHandler:"), descriptor, _block1)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTL4Compiler) NewLibraryWithDescriptorError(descriptor objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newLibraryWithDescriptor:error:"), descriptor, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (c CaptureMTL4Compiler) NewMachineLearningPipelineStateWithDescriptorCompletionHandler(descriptor objectivec.IObject, handler ErrorHandler) objectivec.IObject {
	_block1, _cleanup1 := NewErrorBlock(handler)
	defer _cleanup1()
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newMachineLearningPipelineStateWithDescriptor:completionHandler:"), descriptor, _block1)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTL4Compiler) NewMachineLearningPipelineStateWithDescriptorError(descriptor objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newMachineLearningPipelineStateWithDescriptor:error:"), descriptor, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (c CaptureMTL4Compiler) NewRenderPipelineStateBySpecializationWithDescriptorPipelineCompletionHandler(descriptor objectivec.IObject, pipeline objectivec.IObject, handler ErrorHandler) objectivec.IObject {
	_block2, _cleanup2 := NewErrorBlock(handler)
	defer _cleanup2()
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newRenderPipelineStateBySpecializationWithDescriptor:pipeline:completionHandler:"), descriptor, pipeline, _block2)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTL4Compiler) NewRenderPipelineStateBySpecializationWithDescriptorPipelineError(descriptor objectivec.IObject, pipeline objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newRenderPipelineStateBySpecializationWithDescriptor:pipeline:error:"), descriptor, pipeline, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (c CaptureMTL4Compiler) NewRenderPipelineStateWithDescriptorCompilerTaskOptionsCompletionHandler(descriptor objectivec.IObject, options objectivec.IObject, handler ErrorHandler) objectivec.IObject {
	_block2, _cleanup2 := NewErrorBlock(handler)
	defer _cleanup2()
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newRenderPipelineStateWithDescriptor:compilerTaskOptions:completionHandler:"), descriptor, options, _block2)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTL4Compiler) NewRenderPipelineStateWithDescriptorCompilerTaskOptionsError(descriptor objectivec.IObject, options objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newRenderPipelineStateWithDescriptor:compilerTaskOptions:error:"), descriptor, options, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (c CaptureMTL4Compiler) NewRenderPipelineStateWithDescriptorDynamicLinkingDescriptorCompilerTaskOptionsCompletionHandler(descriptor objectivec.IObject, descriptor2 objectivec.IObject, options objectivec.IObject, handler ErrorHandler) objectivec.IObject {
	_block3, _cleanup3 := NewErrorBlock(handler)
	defer _cleanup3()
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newRenderPipelineStateWithDescriptor:dynamicLinkingDescriptor:compilerTaskOptions:completionHandler:"), descriptor, descriptor2, options, _block3)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTL4Compiler) NewRenderPipelineStateWithDescriptorDynamicLinkingDescriptorCompilerTaskOptionsError(descriptor objectivec.IObject, descriptor2 objectivec.IObject, options objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newRenderPipelineStateWithDescriptor:dynamicLinkingDescriptor:compilerTaskOptions:error:"), descriptor, descriptor2, options, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (c CaptureMTL4Compiler) OriginalObject() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("originalObject"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTL4Compiler) Touch() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("touch"))
}
func (c CaptureMTL4Compiler) InitWithBaseObjectCaptureDeviceDescriptor(object objectivec.IObject, device objectivec.IObject, descriptor objectivec.IObject) CaptureMTL4Compiler {
	rv := objc.SendIfResponds[CaptureMTL4Compiler](c.ID, objc.Sel("initWithBaseObject:captureDevice:descriptor:"), object, device, descriptor)
	return rv
}

func (c CaptureMTL4Compiler) GetBaseObject() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("baseObject"))
	return rv
}
func (c CaptureMTL4Compiler) CaptureDevice() ICaptureMTLDevice {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("captureDevice"))
	return CaptureMTLDeviceFromID(objc.ID(rv))
}
func (c CaptureMTL4Compiler) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTL4Compiler) Description() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTL4Compiler) Device() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("device"))
	return rv
}
func (c CaptureMTL4Compiler) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("hash"))
	return rv
}
func (c CaptureMTL4Compiler) Label() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("label"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTL4Compiler) PipelineDataSetSerializer() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("pipelineDataSetSerializer"))
	return rv
}
func (c CaptureMTL4Compiler) StreamReference() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("streamReference"))
	return rv
}
func (c CaptureMTL4Compiler) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](c.ID, objc.Sel("superclass"))
	return rv
}
func (c CaptureMTL4Compiler) TraceContext() GTTraceContextRef {
	rv := objc.SendIfResponds[GTTraceContextRef](c.ID, objc.Sel("traceContext"))
	return GTTraceContextRef(rv)
}
func (c CaptureMTL4Compiler) TraceStream() GTTraceStreamRef {
	rv := objc.SendIfResponds[GTTraceStreamRef](c.ID, objc.Sel("traceStream"))
	return GTTraceStreamRef(rv)
}

// NewComputePipelineStateWithDescriptorCompilerTaskOptions is a synchronous wrapper around [CaptureMTL4Compiler.NewComputePipelineStateWithDescriptorCompilerTaskOptionsCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (c CaptureMTL4Compiler) NewComputePipelineStateWithDescriptorCompilerTaskOptions(ctx context.Context, descriptor objectivec.IObject, options objectivec.IObject) (objectivec.IObject, error) {
	done := objcresult.New(func(errp *error) {
		if *errp != nil {
			if rel, ok := (*errp).(interface{ Release() }); ok {
				rel.Release()
			}
		}
	})
	rv := c.NewComputePipelineStateWithDescriptorCompilerTaskOptionsCompletionHandler(descriptor, options, func(err error) {
		done.Deliver(&err)
	})
	_errp, _err := done.Wait(ctx, nil)
	if _err != nil {
		return rv, _err
	}
	return rv, *_errp
}

// NewComputePipelineStateWithDescriptorDynamicLinkingDescriptorCompilerTaskOptions is a synchronous wrapper around [CaptureMTL4Compiler.NewComputePipelineStateWithDescriptorDynamicLinkingDescriptorCompilerTaskOptionsCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (c CaptureMTL4Compiler) NewComputePipelineStateWithDescriptorDynamicLinkingDescriptorCompilerTaskOptions(ctx context.Context, descriptor objectivec.IObject, descriptor2 objectivec.IObject, options objectivec.IObject) (objectivec.IObject, error) {
	done := objcresult.New(func(errp *error) {
		if *errp != nil {
			if rel, ok := (*errp).(interface{ Release() }); ok {
				rel.Release()
			}
		}
	})
	rv := c.NewComputePipelineStateWithDescriptorDynamicLinkingDescriptorCompilerTaskOptionsCompletionHandler(descriptor, descriptor2, options, func(err error) {
		done.Deliver(&err)
	})
	_errp, _err := done.Wait(ctx, nil)
	if _err != nil {
		return rv, _err
	}
	return rv, *_errp
}

// NewDynamicLibrary is a synchronous wrapper around [CaptureMTL4Compiler.NewDynamicLibraryCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (c CaptureMTL4Compiler) NewDynamicLibrary(ctx context.Context, library objectivec.IObject) (objectivec.IObject, error) {
	done := objcresult.New(func(errp *error) {
		if *errp != nil {
			if rel, ok := (*errp).(interface{ Release() }); ok {
				rel.Release()
			}
		}
	})
	rv := c.NewDynamicLibraryCompletionHandler(library, func(err error) {
		done.Deliver(&err)
	})
	_errp, _err := done.Wait(ctx, nil)
	if _err != nil {
		return rv, _err
	}
	return rv, *_errp
}

// NewDynamicLibraryWithURL is a synchronous wrapper around [CaptureMTL4Compiler.NewDynamicLibraryWithURLCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (c CaptureMTL4Compiler) NewDynamicLibraryWithURL(ctx context.Context, url foundation.NSURL) (objectivec.IObject, error) {
	done := objcresult.New(func(errp *error) {
		if *errp != nil {
			if rel, ok := (*errp).(interface{ Release() }); ok {
				rel.Release()
			}
		}
	})
	rv := c.NewDynamicLibraryWithURLCompletionHandler(url, func(err error) {
		done.Deliver(&err)
	})
	_errp, _err := done.Wait(ctx, nil)
	if _err != nil {
		return rv, _err
	}
	return rv, *_errp
}

// NewLibraryWithDescriptor is a synchronous wrapper around [CaptureMTL4Compiler.NewLibraryWithDescriptorCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (c CaptureMTL4Compiler) NewLibraryWithDescriptor(ctx context.Context, descriptor objectivec.IObject) (objectivec.IObject, error) {
	done := objcresult.New(func(errp *error) {
		if *errp != nil {
			if rel, ok := (*errp).(interface{ Release() }); ok {
				rel.Release()
			}
		}
	})
	rv := c.NewLibraryWithDescriptorCompletionHandler(descriptor, func(err error) {
		done.Deliver(&err)
	})
	_errp, _err := done.Wait(ctx, nil)
	if _err != nil {
		return rv, _err
	}
	return rv, *_errp
}

// NewMachineLearningPipelineStateWithDescriptor is a synchronous wrapper around [CaptureMTL4Compiler.NewMachineLearningPipelineStateWithDescriptorCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (c CaptureMTL4Compiler) NewMachineLearningPipelineStateWithDescriptor(ctx context.Context, descriptor objectivec.IObject) (objectivec.IObject, error) {
	done := objcresult.New(func(errp *error) {
		if *errp != nil {
			if rel, ok := (*errp).(interface{ Release() }); ok {
				rel.Release()
			}
		}
	})
	rv := c.NewMachineLearningPipelineStateWithDescriptorCompletionHandler(descriptor, func(err error) {
		done.Deliver(&err)
	})
	_errp, _err := done.Wait(ctx, nil)
	if _err != nil {
		return rv, _err
	}
	return rv, *_errp
}

// NewRenderPipelineStateBySpecializationWithDescriptorPipeline is a synchronous wrapper around [CaptureMTL4Compiler.NewRenderPipelineStateBySpecializationWithDescriptorPipelineCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (c CaptureMTL4Compiler) NewRenderPipelineStateBySpecializationWithDescriptorPipeline(ctx context.Context, descriptor objectivec.IObject, pipeline objectivec.IObject) (objectivec.IObject, error) {
	done := objcresult.New(func(errp *error) {
		if *errp != nil {
			if rel, ok := (*errp).(interface{ Release() }); ok {
				rel.Release()
			}
		}
	})
	rv := c.NewRenderPipelineStateBySpecializationWithDescriptorPipelineCompletionHandler(descriptor, pipeline, func(err error) {
		done.Deliver(&err)
	})
	_errp, _err := done.Wait(ctx, nil)
	if _err != nil {
		return rv, _err
	}
	return rv, *_errp
}

// NewRenderPipelineStateWithDescriptorCompilerTaskOptions is a synchronous wrapper around [CaptureMTL4Compiler.NewRenderPipelineStateWithDescriptorCompilerTaskOptionsCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (c CaptureMTL4Compiler) NewRenderPipelineStateWithDescriptorCompilerTaskOptions(ctx context.Context, descriptor objectivec.IObject, options objectivec.IObject) (objectivec.IObject, error) {
	done := objcresult.New(func(errp *error) {
		if *errp != nil {
			if rel, ok := (*errp).(interface{ Release() }); ok {
				rel.Release()
			}
		}
	})
	rv := c.NewRenderPipelineStateWithDescriptorCompilerTaskOptionsCompletionHandler(descriptor, options, func(err error) {
		done.Deliver(&err)
	})
	_errp, _err := done.Wait(ctx, nil)
	if _err != nil {
		return rv, _err
	}
	return rv, *_errp
}

// NewRenderPipelineStateWithDescriptorDynamicLinkingDescriptorCompilerTaskOptions is a synchronous wrapper around [CaptureMTL4Compiler.NewRenderPipelineStateWithDescriptorDynamicLinkingDescriptorCompilerTaskOptionsCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (c CaptureMTL4Compiler) NewRenderPipelineStateWithDescriptorDynamicLinkingDescriptorCompilerTaskOptions(ctx context.Context, descriptor objectivec.IObject, descriptor2 objectivec.IObject, options objectivec.IObject) (objectivec.IObject, error) {
	done := objcresult.New(func(errp *error) {
		if *errp != nil {
			if rel, ok := (*errp).(interface{ Release() }); ok {
				rel.Release()
			}
		}
	})
	rv := c.NewRenderPipelineStateWithDescriptorDynamicLinkingDescriptorCompilerTaskOptionsCompletionHandler(descriptor, descriptor2, options, func(err error) {
		done.Deliver(&err)
	})
	_errp, _err := done.Wait(ctx, nil)
	if _err != nil {
		return rv, _err
	}
	return rv, *_errp
}
