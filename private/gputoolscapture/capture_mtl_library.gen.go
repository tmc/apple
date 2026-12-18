// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"context"
	"errors"
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/internal/objcresult"
	"github.com/tmc/apple/metal"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [CaptureMTLLibrary] class.
var (
	_CaptureMTLLibraryClass     CaptureMTLLibraryClass
	_CaptureMTLLibraryClassOnce sync.Once
)

func getCaptureMTLLibraryClass() CaptureMTLLibraryClass {
	_CaptureMTLLibraryClassOnce.Do(func() {
		_CaptureMTLLibraryClass = CaptureMTLLibraryClass{class: objc.GetClass("CaptureMTLLibrary")}
	})
	return _CaptureMTLLibraryClass
}

// GetCaptureMTLLibraryClass returns the class object for CaptureMTLLibrary.
func GetCaptureMTLLibraryClass() CaptureMTLLibraryClass {
	return getCaptureMTLLibraryClass()
}

type CaptureMTLLibraryClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc CaptureMTLLibraryClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc CaptureMTLLibraryClass) Alloc() CaptureMTLLibrary {
	rv := objc.SendIfResponds[CaptureMTLLibrary](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [CaptureMTLLibrary.GetBaseObject]
//   - [CaptureMTLLibrary.BitcodeData]
//   - [CaptureMTLLibrary.Device]
//   - [CaptureMTLLibrary.ExternFunctionNames]
//   - [CaptureMTLLibrary.FunctionNames]
//   - [CaptureMTLLibrary.InstallName]
//   - [CaptureMTLLibrary.Label]
//   - [CaptureMTLLibrary.SetLabel]
//   - [CaptureMTLLibrary.LibraryIdentifier]
//   - [CaptureMTLLibrary.NewExternFunctionWithName]
//   - [CaptureMTLLibrary.NewFunctionWithDescriptorCompletionHandler]
//   - [CaptureMTLLibrary.NewFunctionWithDescriptorDestinationArchiveError]
//   - [CaptureMTLLibrary.NewFunctionWithDescriptorError]
//   - [CaptureMTLLibrary.NewFunctionWithName]
//   - [CaptureMTLLibrary.NewFunctionWithNameConstantValuesCompletionHandler]
//   - [CaptureMTLLibrary.NewFunctionWithNameConstantValuesError]
//   - [CaptureMTLLibrary.NewFunctionWithNameConstantValuesFunctionCacheError]
//   - [CaptureMTLLibrary.NewFunctionWithNameConstantValuesPipelineLibraryCompletionHandler]
//   - [CaptureMTLLibrary.NewFunctionWithNameConstantValuesPipelineLibraryError]
//   - [CaptureMTLLibrary.NewIntersectionFunctionWithDescriptorCompletionHandler]
//   - [CaptureMTLLibrary.NewIntersectionFunctionWithDescriptorError]
//   - [CaptureMTLLibrary.Options]
//   - [CaptureMTLLibrary.SetOptions]
//   - [CaptureMTLLibrary.OriginalObject]
//   - [CaptureMTLLibrary.OverrideTriple]
//   - [CaptureMTLLibrary.SetOverrideTriple]
//   - [CaptureMTLLibrary.ReflectionForFunctionWithName]
//   - [CaptureMTLLibrary.SerializeToURLError]
//   - [CaptureMTLLibrary.ShaderValidationEnabled]
//   - [CaptureMTLLibrary.SetShaderValidationEnabled]
//   - [CaptureMTLLibrary.StreamReference]
//   - [CaptureMTLLibrary.Touch]
//   - [CaptureMTLLibrary.TraceContext]
//   - [CaptureMTLLibrary.TraceStream]
//   - [CaptureMTLLibrary.Type]
//   - [CaptureMTLLibrary.InitWithBaseObjectCaptureCompiler]
//   - [CaptureMTLLibrary.InitWithBaseObjectCaptureDevice]
//   - [CaptureMTLLibrary.InitWithBaseObjectCaptureDeviceCaptureFunctions]
//   - [CaptureMTLLibrary.DebugDescription]
//   - [CaptureMTLLibrary.Description]
//   - [CaptureMTLLibrary.Hash]
//   - [CaptureMTLLibrary.Superclass]
type CaptureMTLLibrary struct {
	objectivec.Object
}

// CaptureMTLLibraryFromID constructs a [CaptureMTLLibrary] from an objc.ID.
func CaptureMTLLibraryFromID(id objc.ID) CaptureMTLLibrary {
	return CaptureMTLLibrary{objectivec.Object{ID: id}}
}

// Ensure CaptureMTLLibrary implements ICaptureMTLLibrary.
var _ ICaptureMTLLibrary = CaptureMTLLibrary{}

// An interface definition for the [CaptureMTLLibrary] class.
//
// # Methods
//
//   - [ICaptureMTLLibrary.GetBaseObject]
//   - [ICaptureMTLLibrary.BitcodeData]
//   - [ICaptureMTLLibrary.Device]
//   - [ICaptureMTLLibrary.ExternFunctionNames]
//   - [ICaptureMTLLibrary.FunctionNames]
//   - [ICaptureMTLLibrary.InstallName]
//   - [ICaptureMTLLibrary.Label]
//   - [ICaptureMTLLibrary.SetLabel]
//   - [ICaptureMTLLibrary.LibraryIdentifier]
//   - [ICaptureMTLLibrary.NewExternFunctionWithName]
//   - [ICaptureMTLLibrary.NewFunctionWithDescriptorCompletionHandler]
//   - [ICaptureMTLLibrary.NewFunctionWithDescriptorDestinationArchiveError]
//   - [ICaptureMTLLibrary.NewFunctionWithDescriptorError]
//   - [ICaptureMTLLibrary.NewFunctionWithName]
//   - [ICaptureMTLLibrary.NewFunctionWithNameConstantValuesCompletionHandler]
//   - [ICaptureMTLLibrary.NewFunctionWithNameConstantValuesError]
//   - [ICaptureMTLLibrary.NewFunctionWithNameConstantValuesFunctionCacheError]
//   - [ICaptureMTLLibrary.NewFunctionWithNameConstantValuesPipelineLibraryCompletionHandler]
//   - [ICaptureMTLLibrary.NewFunctionWithNameConstantValuesPipelineLibraryError]
//   - [ICaptureMTLLibrary.NewIntersectionFunctionWithDescriptorCompletionHandler]
//   - [ICaptureMTLLibrary.NewIntersectionFunctionWithDescriptorError]
//   - [ICaptureMTLLibrary.Options]
//   - [ICaptureMTLLibrary.SetOptions]
//   - [ICaptureMTLLibrary.OriginalObject]
//   - [ICaptureMTLLibrary.OverrideTriple]
//   - [ICaptureMTLLibrary.SetOverrideTriple]
//   - [ICaptureMTLLibrary.ReflectionForFunctionWithName]
//   - [ICaptureMTLLibrary.SerializeToURLError]
//   - [ICaptureMTLLibrary.ShaderValidationEnabled]
//   - [ICaptureMTLLibrary.SetShaderValidationEnabled]
//   - [ICaptureMTLLibrary.StreamReference]
//   - [ICaptureMTLLibrary.Touch]
//   - [ICaptureMTLLibrary.TraceContext]
//   - [ICaptureMTLLibrary.TraceStream]
//   - [ICaptureMTLLibrary.Type]
//   - [ICaptureMTLLibrary.InitWithBaseObjectCaptureCompiler]
//   - [ICaptureMTLLibrary.InitWithBaseObjectCaptureDevice]
//   - [ICaptureMTLLibrary.InitWithBaseObjectCaptureDeviceCaptureFunctions]
//   - [ICaptureMTLLibrary.DebugDescription]
//   - [ICaptureMTLLibrary.Description]
//   - [ICaptureMTLLibrary.Hash]
//   - [ICaptureMTLLibrary.Superclass]
type ICaptureMTLLibrary interface {
	objectivec.IObject

	// Topic: Methods

	GetBaseObject() unsafe.Pointer
	BitcodeData() foundation.NSData
	Device() unsafe.Pointer
	ExternFunctionNames() foundation.INSArray
	FunctionNames() foundation.INSArray
	InstallName() string
	Label() string
	SetLabel(value string)
	LibraryIdentifier() foundation.NSUUID
	NewExternFunctionWithName(name objectivec.IObject) objectivec.IObject
	NewFunctionWithDescriptorCompletionHandler(descriptor objectivec.IObject, handler ErrorHandler)
	NewFunctionWithDescriptorDestinationArchiveError(descriptor objectivec.IObject, archive objectivec.IObject) (objectivec.IObject, error)
	NewFunctionWithDescriptorError(descriptor objectivec.IObject) (objectivec.IObject, error)
	NewFunctionWithName(name objectivec.IObject) objectivec.IObject
	NewFunctionWithNameConstantValuesCompletionHandler(name objectivec.IObject, values objectivec.IObject, handler ErrorHandler)
	NewFunctionWithNameConstantValuesError(name objectivec.IObject, values objectivec.IObject) (objectivec.IObject, error)
	NewFunctionWithNameConstantValuesFunctionCacheError(name objectivec.IObject, values objectivec.IObject, cache objectivec.IObject) (objectivec.IObject, error)
	NewFunctionWithNameConstantValuesPipelineLibraryCompletionHandler(name objectivec.IObject, values objectivec.IObject, library objectivec.IObject, handler ErrorHandler)
	NewFunctionWithNameConstantValuesPipelineLibraryError(name objectivec.IObject, values objectivec.IObject, library objectivec.IObject) (objectivec.IObject, error)
	NewIntersectionFunctionWithDescriptorCompletionHandler(descriptor objectivec.IObject, handler ErrorHandler)
	NewIntersectionFunctionWithDescriptorError(descriptor objectivec.IObject) (objectivec.IObject, error)
	Options() metal.MTLCompileOptions
	SetOptions(value metal.MTLCompileOptions)
	OriginalObject() objectivec.IObject
	OverrideTriple() string
	SetOverrideTriple(value string)
	ReflectionForFunctionWithName(name objectivec.IObject) objectivec.IObject
	SerializeToURLError(url foundation.NSURL) (bool, error)
	ShaderValidationEnabled() bool
	SetShaderValidationEnabled(value bool)
	StreamReference() uint64
	Touch()
	TraceContext() *GTTraceContext
	TraceStream() *GTTraceStream
	Type() int64
	InitWithBaseObjectCaptureCompiler(object objectivec.IObject, compiler objectivec.IObject) CaptureMTLLibrary
	InitWithBaseObjectCaptureDevice(object objectivec.IObject, device objectivec.IObject) CaptureMTLLibrary
	InitWithBaseObjectCaptureDeviceCaptureFunctions(object objectivec.IObject, device objectivec.IObject, functions objectivec.IObject) CaptureMTLLibrary
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (c CaptureMTLLibrary) Init() CaptureMTLLibrary {
	rv := objc.SendIfResponds[CaptureMTLLibrary](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c CaptureMTLLibrary) Autorelease() CaptureMTLLibrary {
	rv := objc.SendIfResponds[CaptureMTLLibrary](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewCaptureMTLLibrary creates a new CaptureMTLLibrary instance.
func NewCaptureMTLLibrary() CaptureMTLLibrary {
	class := getCaptureMTLLibraryClass()
	rv := objc.SendIfResponds[CaptureMTLLibrary](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewCaptureMTLLibraryWithBaseObjectCaptureCompiler(object objectivec.IObject, compiler objectivec.IObject) CaptureMTLLibrary {
	instance := getCaptureMTLLibraryClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBaseObject:captureCompiler:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return CaptureMTLLibrary{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBaseObject:captureCompiler:"), object, compiler)
	return CaptureMTLLibraryFromID(rv)
}

func NewCaptureMTLLibraryWithBaseObjectCaptureDevice(object objectivec.IObject, device objectivec.IObject) CaptureMTLLibrary {
	instance := getCaptureMTLLibraryClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBaseObject:captureDevice:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return CaptureMTLLibrary{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBaseObject:captureDevice:"), object, device)
	return CaptureMTLLibraryFromID(rv)
}

func NewCaptureMTLLibraryWithBaseObjectCaptureDeviceCaptureFunctions(object objectivec.IObject, device objectivec.IObject, functions objectivec.IObject) CaptureMTLLibrary {
	instance := getCaptureMTLLibraryClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBaseObject:captureDevice:captureFunctions:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return CaptureMTLLibrary{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBaseObject:captureDevice:captureFunctions:"), object, device, functions)
	return CaptureMTLLibraryFromID(rv)
}

func (c CaptureMTLLibrary) NewExternFunctionWithName(name objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newExternFunctionWithName:"), name)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLLibrary) NewFunctionWithDescriptorCompletionHandler(descriptor objectivec.IObject, handler ErrorHandler) {
	_block1, _cleanup1 := NewErrorBlock(handler)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("newFunctionWithDescriptor:completionHandler:"), descriptor, _block1)
}
func (c CaptureMTLLibrary) NewFunctionWithDescriptorDestinationArchiveError(descriptor objectivec.IObject, archive objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newFunctionWithDescriptor:destinationArchive:error:"), descriptor, archive, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (c CaptureMTLLibrary) NewFunctionWithDescriptorError(descriptor objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newFunctionWithDescriptor:error:"), descriptor, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (c CaptureMTLLibrary) NewFunctionWithName(name objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newFunctionWithName:"), name)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLLibrary) NewFunctionWithNameConstantValuesCompletionHandler(name objectivec.IObject, values objectivec.IObject, handler ErrorHandler) {
	_block2, _cleanup2 := NewErrorBlock(handler)
	defer _cleanup2()
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("newFunctionWithName:constantValues:completionHandler:"), name, values, _block2)
}
func (c CaptureMTLLibrary) NewFunctionWithNameConstantValuesError(name objectivec.IObject, values objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newFunctionWithName:constantValues:error:"), name, values, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (c CaptureMTLLibrary) NewFunctionWithNameConstantValuesFunctionCacheError(name objectivec.IObject, values objectivec.IObject, cache objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newFunctionWithName:constantValues:functionCache:error:"), name, values, cache, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (c CaptureMTLLibrary) NewFunctionWithNameConstantValuesPipelineLibraryCompletionHandler(name objectivec.IObject, values objectivec.IObject, library objectivec.IObject, handler ErrorHandler) {
	_block3, _cleanup3 := NewErrorBlock(handler)
	defer _cleanup3()
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("newFunctionWithName:constantValues:pipelineLibrary:completionHandler:"), name, values, library, _block3)
}
func (c CaptureMTLLibrary) NewFunctionWithNameConstantValuesPipelineLibraryError(name objectivec.IObject, values objectivec.IObject, library objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newFunctionWithName:constantValues:pipelineLibrary:error:"), name, values, library, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (c CaptureMTLLibrary) NewIntersectionFunctionWithDescriptorCompletionHandler(descriptor objectivec.IObject, handler ErrorHandler) {
	_block1, _cleanup1 := NewErrorBlock(handler)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("newIntersectionFunctionWithDescriptor:completionHandler:"), descriptor, _block1)
}
func (c CaptureMTLLibrary) NewIntersectionFunctionWithDescriptorError(descriptor objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newIntersectionFunctionWithDescriptor:error:"), descriptor, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (c CaptureMTLLibrary) OriginalObject() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("originalObject"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLLibrary) ReflectionForFunctionWithName(name objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("reflectionForFunctionWithName:"), name)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLLibrary) SerializeToURLError(url foundation.NSURL) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("serializeToURL:error:"), url, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("serializeToURL:error: returned NO with nil NSError")
	}
	return rv, nil

}
func (c CaptureMTLLibrary) Touch() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("touch"))
}
func (c CaptureMTLLibrary) InitWithBaseObjectCaptureCompiler(object objectivec.IObject, compiler objectivec.IObject) CaptureMTLLibrary {
	rv := objc.SendIfResponds[CaptureMTLLibrary](c.ID, objc.Sel("initWithBaseObject:captureCompiler:"), object, compiler)
	return rv
}
func (c CaptureMTLLibrary) InitWithBaseObjectCaptureDevice(object objectivec.IObject, device objectivec.IObject) CaptureMTLLibrary {
	rv := objc.SendIfResponds[CaptureMTLLibrary](c.ID, objc.Sel("initWithBaseObject:captureDevice:"), object, device)
	return rv
}
func (c CaptureMTLLibrary) InitWithBaseObjectCaptureDeviceCaptureFunctions(object objectivec.IObject, device objectivec.IObject, functions objectivec.IObject) CaptureMTLLibrary {
	rv := objc.SendIfResponds[CaptureMTLLibrary](c.ID, objc.Sel("initWithBaseObject:captureDevice:captureFunctions:"), object, device, functions)
	return rv
}

func (c CaptureMTLLibrary) GetBaseObject() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("baseObject"))
	return rv
}
func (c CaptureMTLLibrary) BitcodeData() foundation.NSData {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("bitcodeData"))
	return foundation.NSDataFromID(objc.ID(rv))
}
func (c CaptureMTLLibrary) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLLibrary) Description() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLLibrary) Device() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("device"))
	return rv
}
func (c CaptureMTLLibrary) ExternFunctionNames() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("externFunctionNames"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (c CaptureMTLLibrary) FunctionNames() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("functionNames"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (c CaptureMTLLibrary) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("hash"))
	return rv
}
func (c CaptureMTLLibrary) InstallName() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("installName"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLLibrary) Label() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("label"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLLibrary) SetLabel(value string) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setLabel:"), objc.String(value))
}
func (c CaptureMTLLibrary) LibraryIdentifier() foundation.NSUUID {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("libraryIdentifier"))
	return foundation.NSUUIDFromID(objc.ID(rv))
}
func (c CaptureMTLLibrary) Options() metal.MTLCompileOptions {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("options"))
	return metal.MTLCompileOptionsFromID(objc.ID(rv))
}
func (c CaptureMTLLibrary) SetOptions(value metal.MTLCompileOptions) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setOptions:"), value)
}
func (c CaptureMTLLibrary) OverrideTriple() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("overrideTriple"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLLibrary) SetOverrideTriple(value string) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setOverrideTriple:"), objc.String(value))
}
func (c CaptureMTLLibrary) ShaderValidationEnabled() bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("shaderValidationEnabled"))
	return rv
}
func (c CaptureMTLLibrary) SetShaderValidationEnabled(value bool) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setShaderValidationEnabled:"), value)
}
func (c CaptureMTLLibrary) StreamReference() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("streamReference"))
	return rv
}
func (c CaptureMTLLibrary) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](c.ID, objc.Sel("superclass"))
	return rv
}
func (c CaptureMTLLibrary) TraceContext() *GTTraceContext {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("traceContext"))
	return (*GTTraceContext)(rv)
}
func (c CaptureMTLLibrary) TraceStream() *GTTraceStream {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("traceStream"))
	return (*GTTraceStream)(rv)
}
func (c CaptureMTLLibrary) Type() int64 {
	rv := objc.SendIfResponds[int64](c.ID, objc.Sel("type"))
	return rv
}

// NewFunctionWithDescriptor is a synchronous wrapper around [CaptureMTLLibrary.NewFunctionWithDescriptorCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (c CaptureMTLLibrary) NewFunctionWithDescriptor(ctx context.Context, descriptor objectivec.IObject) error {
	done := objcresult.New(func(errp *error) {
		if *errp != nil {
			if rel, ok := (*errp).(interface{ Release() }); ok {
				rel.Release()
			}
		}
	})
	c.NewFunctionWithDescriptorCompletionHandler(descriptor, func(err error) {
		done.Deliver(&err)
	})
	_errp, _err := done.Wait(ctx, nil)
	if _err != nil {
		return _err
	}
	return *_errp
}

// NewFunctionWithNameConstantValues is a synchronous wrapper around [CaptureMTLLibrary.NewFunctionWithNameConstantValuesCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (c CaptureMTLLibrary) NewFunctionWithNameConstantValues(ctx context.Context, name objectivec.IObject, values objectivec.IObject) error {
	done := objcresult.New(func(errp *error) {
		if *errp != nil {
			if rel, ok := (*errp).(interface{ Release() }); ok {
				rel.Release()
			}
		}
	})
	c.NewFunctionWithNameConstantValuesCompletionHandler(name, values, func(err error) {
		done.Deliver(&err)
	})
	_errp, _err := done.Wait(ctx, nil)
	if _err != nil {
		return _err
	}
	return *_errp
}

// NewFunctionWithNameConstantValuesPipelineLibrary is a synchronous wrapper around [CaptureMTLLibrary.NewFunctionWithNameConstantValuesPipelineLibraryCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (c CaptureMTLLibrary) NewFunctionWithNameConstantValuesPipelineLibrary(ctx context.Context, name objectivec.IObject, values objectivec.IObject, library objectivec.IObject) error {
	done := objcresult.New(func(errp *error) {
		if *errp != nil {
			if rel, ok := (*errp).(interface{ Release() }); ok {
				rel.Release()
			}
		}
	})
	c.NewFunctionWithNameConstantValuesPipelineLibraryCompletionHandler(name, values, library, func(err error) {
		done.Deliver(&err)
	})
	_errp, _err := done.Wait(ctx, nil)
	if _err != nil {
		return _err
	}
	return *_errp
}

// NewIntersectionFunctionWithDescriptor is a synchronous wrapper around [CaptureMTLLibrary.NewIntersectionFunctionWithDescriptorCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (c CaptureMTLLibrary) NewIntersectionFunctionWithDescriptor(ctx context.Context, descriptor objectivec.IObject) error {
	done := objcresult.New(func(errp *error) {
		if *errp != nil {
			if rel, ok := (*errp).(interface{ Release() }); ok {
				rel.Release()
			}
		}
	})
	c.NewIntersectionFunctionWithDescriptorCompletionHandler(descriptor, func(err error) {
		done.Deliver(&err)
	})
	_errp, _err := done.Wait(ctx, nil)
	if _err != nil {
		return _err
	}
	return *_errp
}
