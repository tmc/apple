// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"context"
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/internal/objcresult"
	"github.com/tmc/apple/metal"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [CaptureMTLFunction] class.
var (
	_CaptureMTLFunctionClass     CaptureMTLFunctionClass
	_CaptureMTLFunctionClassOnce sync.Once
)

func getCaptureMTLFunctionClass() CaptureMTLFunctionClass {
	_CaptureMTLFunctionClassOnce.Do(func() {
		_CaptureMTLFunctionClass = CaptureMTLFunctionClass{class: objc.GetClass("CaptureMTLFunction")}
	})
	return _CaptureMTLFunctionClass
}

// GetCaptureMTLFunctionClass returns the class object for CaptureMTLFunction.
func GetCaptureMTLFunctionClass() CaptureMTLFunctionClass {
	return getCaptureMTLFunctionClass()
}

type CaptureMTLFunctionClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc CaptureMTLFunctionClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc CaptureMTLFunctionClass) Alloc() CaptureMTLFunction {
	rv := objc.SendIfResponds[CaptureMTLFunction](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [CaptureMTLFunction.Arguments]
//   - [CaptureMTLFunction.GetBaseObject]
//   - [CaptureMTLFunction.BitCodeHash]
//   - [CaptureMTLFunction.BitcodeData]
//   - [CaptureMTLFunction.CaptureLibrary]
//   - [CaptureMTLFunction.Device]
//   - [CaptureMTLFunction.FilePath]
//   - [CaptureMTLFunction.FunctionConstantsDictionary]
//   - [CaptureMTLFunction.FunctionHandle]
//   - [CaptureMTLFunction.FunctionType]
//   - [CaptureMTLFunction.ImportedLibraries]
//   - [CaptureMTLFunction.ImportedSymbols]
//   - [CaptureMTLFunction.Label]
//   - [CaptureMTLFunction.SetLabel]
//   - [CaptureMTLFunction.LineNumber]
//   - [CaptureMTLFunction.Name]
//   - [CaptureMTLFunction.NewArgumentEncoderWithBufferIndex]
//   - [CaptureMTLFunction.NewArgumentEncoderWithBufferIndexPipelineLibrary]
//   - [CaptureMTLFunction.NewArgumentEncoderWithBufferIndexReflection]
//   - [CaptureMTLFunction.NewArgumentEncoderWithBufferIndexReflectionBinaryArchives]
//   - [CaptureMTLFunction.NewArgumentEncoderWithBufferIndexReflectionPipelineLibrary]
//   - [CaptureMTLFunction.NewFunctionWithPluginDataBitcodeType]
//   - [CaptureMTLFunction.Options]
//   - [CaptureMTLFunction.OriginalObject]
//   - [CaptureMTLFunction.PatchControlPointCount]
//   - [CaptureMTLFunction.PatchType]
//   - [CaptureMTLFunction.ReflectionWithOptions]
//   - [CaptureMTLFunction.ReflectionWithOptionsBinaryArchives]
//   - [CaptureMTLFunction.ReflectionWithOptionsCompletionHandler]
//   - [CaptureMTLFunction.ReflectionWithOptionsPipelineLibrary]
//   - [CaptureMTLFunction.Relocations]
//   - [CaptureMTLFunction.SetRelocations]
//   - [CaptureMTLFunction.RenderTargetArrayIndexType]
//   - [CaptureMTLFunction.ReturnType]
//   - [CaptureMTLFunction.StageInputAttributes]
//   - [CaptureMTLFunction.StreamReference]
//   - [CaptureMTLFunction.Touch]
//   - [CaptureMTLFunction.TraceContext]
//   - [CaptureMTLFunction.TraceStream]
//   - [CaptureMTLFunction.UnpackedFilePath]
//   - [CaptureMTLFunction.VertexAttributes]
//   - [CaptureMTLFunction.InitWithBaseObjectCaptureDevice]
//   - [CaptureMTLFunction.InitWithBaseObjectCaptureLibrary]
//   - [CaptureMTLFunction.DebugDescription]
//   - [CaptureMTLFunction.Description]
//   - [CaptureMTLFunction.Hash]
//   - [CaptureMTLFunction.Superclass]
type CaptureMTLFunction struct {
	objectivec.Object
}

// CaptureMTLFunctionFromID constructs a [CaptureMTLFunction] from an objc.ID.
func CaptureMTLFunctionFromID(id objc.ID) CaptureMTLFunction {
	return CaptureMTLFunction{objectivec.Object{ID: id}}
}

// Ensure CaptureMTLFunction implements ICaptureMTLFunction.
var _ ICaptureMTLFunction = CaptureMTLFunction{}

// An interface definition for the [CaptureMTLFunction] class.
//
// # Methods
//
//   - [ICaptureMTLFunction.Arguments]
//   - [ICaptureMTLFunction.GetBaseObject]
//   - [ICaptureMTLFunction.BitCodeHash]
//   - [ICaptureMTLFunction.BitcodeData]
//   - [ICaptureMTLFunction.CaptureLibrary]
//   - [ICaptureMTLFunction.Device]
//   - [ICaptureMTLFunction.FilePath]
//   - [ICaptureMTLFunction.FunctionConstantsDictionary]
//   - [ICaptureMTLFunction.FunctionHandle]
//   - [ICaptureMTLFunction.FunctionType]
//   - [ICaptureMTLFunction.ImportedLibraries]
//   - [ICaptureMTLFunction.ImportedSymbols]
//   - [ICaptureMTLFunction.Label]
//   - [ICaptureMTLFunction.SetLabel]
//   - [ICaptureMTLFunction.LineNumber]
//   - [ICaptureMTLFunction.Name]
//   - [ICaptureMTLFunction.NewArgumentEncoderWithBufferIndex]
//   - [ICaptureMTLFunction.NewArgumentEncoderWithBufferIndexPipelineLibrary]
//   - [ICaptureMTLFunction.NewArgumentEncoderWithBufferIndexReflection]
//   - [ICaptureMTLFunction.NewArgumentEncoderWithBufferIndexReflectionBinaryArchives]
//   - [ICaptureMTLFunction.NewArgumentEncoderWithBufferIndexReflectionPipelineLibrary]
//   - [ICaptureMTLFunction.NewFunctionWithPluginDataBitcodeType]
//   - [ICaptureMTLFunction.Options]
//   - [ICaptureMTLFunction.OriginalObject]
//   - [ICaptureMTLFunction.PatchControlPointCount]
//   - [ICaptureMTLFunction.PatchType]
//   - [ICaptureMTLFunction.ReflectionWithOptions]
//   - [ICaptureMTLFunction.ReflectionWithOptionsBinaryArchives]
//   - [ICaptureMTLFunction.ReflectionWithOptionsCompletionHandler]
//   - [ICaptureMTLFunction.ReflectionWithOptionsPipelineLibrary]
//   - [ICaptureMTLFunction.Relocations]
//   - [ICaptureMTLFunction.SetRelocations]
//   - [ICaptureMTLFunction.RenderTargetArrayIndexType]
//   - [ICaptureMTLFunction.ReturnType]
//   - [ICaptureMTLFunction.StageInputAttributes]
//   - [ICaptureMTLFunction.StreamReference]
//   - [ICaptureMTLFunction.Touch]
//   - [ICaptureMTLFunction.TraceContext]
//   - [ICaptureMTLFunction.TraceStream]
//   - [ICaptureMTLFunction.UnpackedFilePath]
//   - [ICaptureMTLFunction.VertexAttributes]
//   - [ICaptureMTLFunction.InitWithBaseObjectCaptureDevice]
//   - [ICaptureMTLFunction.InitWithBaseObjectCaptureLibrary]
//   - [ICaptureMTLFunction.DebugDescription]
//   - [ICaptureMTLFunction.Description]
//   - [ICaptureMTLFunction.Hash]
//   - [ICaptureMTLFunction.Superclass]
type ICaptureMTLFunction interface {
	objectivec.IObject

	// Topic: Methods

	Arguments() foundation.INSArray
	GetBaseObject() unsafe.Pointer
	BitCodeHash() unsafe.Pointer
	BitcodeData() objectivec.IObject
	CaptureLibrary() unsafe.Pointer
	Device() unsafe.Pointer
	FilePath() string
	FunctionConstantsDictionary() foundation.INSDictionary
	FunctionHandle() unsafe.Pointer
	FunctionType() uint64
	ImportedLibraries() foundation.INSArray
	ImportedSymbols() foundation.INSArray
	Label() string
	SetLabel(value string)
	LineNumber() int64
	Name() string
	NewArgumentEncoderWithBufferIndex(index uint64) objectivec.IObject
	NewArgumentEncoderWithBufferIndexPipelineLibrary(index uint64, library objectivec.IObject) objectivec.IObject
	NewArgumentEncoderWithBufferIndexReflection(index uint64, reflection *objc.ID) objectivec.IObject
	NewArgumentEncoderWithBufferIndexReflectionBinaryArchives(index uint64, reflection *objc.ID, archives objectivec.IObject) objectivec.IObject
	NewArgumentEncoderWithBufferIndexReflectionPipelineLibrary(index uint64, reflection *objc.ID, library objectivec.IObject) objectivec.IObject
	NewFunctionWithPluginDataBitcodeType(data objectivec.IObject, type_ byte) objectivec.IObject
	Options() uint64
	OriginalObject() objectivec.IObject
	PatchControlPointCount() int64
	PatchType() uint64
	ReflectionWithOptions(options uint64) objectivec.IObject
	ReflectionWithOptionsBinaryArchives(options uint64, archives objectivec.IObject) objectivec.IObject
	ReflectionWithOptionsCompletionHandler(options uint64, handler ErrorHandler)
	ReflectionWithOptionsPipelineLibrary(options uint64, library objectivec.IObject) objectivec.IObject
	Relocations() foundation.INSArray
	SetRelocations(value foundation.INSArray)
	RenderTargetArrayIndexType() uint64
	ReturnType() metal.MTLType
	StageInputAttributes() foundation.INSArray
	StreamReference() uint64
	Touch()
	TraceContext() *GTTraceContext
	TraceStream() *GTTraceStream
	UnpackedFilePath() string
	VertexAttributes() foundation.INSArray
	InitWithBaseObjectCaptureDevice(object objectivec.IObject, device objectivec.IObject) CaptureMTLFunction
	InitWithBaseObjectCaptureLibrary(object objectivec.IObject, library objectivec.IObject) CaptureMTLFunction
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (c CaptureMTLFunction) Init() CaptureMTLFunction {
	rv := objc.SendIfResponds[CaptureMTLFunction](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c CaptureMTLFunction) Autorelease() CaptureMTLFunction {
	rv := objc.SendIfResponds[CaptureMTLFunction](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewCaptureMTLFunction creates a new CaptureMTLFunction instance.
func NewCaptureMTLFunction() CaptureMTLFunction {
	class := getCaptureMTLFunctionClass()
	rv := objc.SendIfResponds[CaptureMTLFunction](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewCaptureMTLFunctionWithBaseObjectCaptureDevice(object objectivec.IObject, device objectivec.IObject) CaptureMTLFunction {
	instance := getCaptureMTLFunctionClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBaseObject:captureDevice:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return CaptureMTLFunction{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBaseObject:captureDevice:"), object, device)
	return CaptureMTLFunctionFromID(rv)
}

func NewCaptureMTLFunctionWithBaseObjectCaptureLibrary(object objectivec.IObject, library objectivec.IObject) CaptureMTLFunction {
	instance := getCaptureMTLFunctionClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBaseObject:captureLibrary:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return CaptureMTLFunction{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBaseObject:captureLibrary:"), object, library)
	return CaptureMTLFunctionFromID(rv)
}

func (c CaptureMTLFunction) BitCodeHash() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("bitCodeHash"))
	return rv
}
func (c CaptureMTLFunction) BitcodeData() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("bitcodeData"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLFunction) NewArgumentEncoderWithBufferIndex(index uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newArgumentEncoderWithBufferIndex:"), index)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLFunction) NewArgumentEncoderWithBufferIndexPipelineLibrary(index uint64, library objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newArgumentEncoderWithBufferIndex:pipelineLibrary:"), index, library)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLFunction) NewArgumentEncoderWithBufferIndexReflection(index uint64, reflection *objc.ID) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newArgumentEncoderWithBufferIndex:reflection:"), index, unsafe.Pointer(reflection))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLFunction) NewArgumentEncoderWithBufferIndexReflectionBinaryArchives(index uint64, reflection *objc.ID, archives objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newArgumentEncoderWithBufferIndex:reflection:binaryArchives:"), index, unsafe.Pointer(reflection), archives)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLFunction) NewArgumentEncoderWithBufferIndexReflectionPipelineLibrary(index uint64, reflection *objc.ID, library objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newArgumentEncoderWithBufferIndex:reflection:pipelineLibrary:"), index, unsafe.Pointer(reflection), library)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLFunction) NewFunctionWithPluginDataBitcodeType(data objectivec.IObject, type_ byte) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newFunctionWithPluginData:bitcodeType:"), data, type_)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLFunction) OriginalObject() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("originalObject"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLFunction) ReflectionWithOptions(options uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("reflectionWithOptions:"), options)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLFunction) ReflectionWithOptionsBinaryArchives(options uint64, archives objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("reflectionWithOptions:binaryArchives:"), options, archives)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLFunction) ReflectionWithOptionsCompletionHandler(options uint64, handler ErrorHandler) {
	_block1, _cleanup1 := NewErrorBlock(handler)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("reflectionWithOptions:completionHandler:"), options, _block1)
}
func (c CaptureMTLFunction) ReflectionWithOptionsPipelineLibrary(options uint64, library objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("reflectionWithOptions:pipelineLibrary:"), options, library)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLFunction) Touch() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("touch"))
}
func (c CaptureMTLFunction) InitWithBaseObjectCaptureDevice(object objectivec.IObject, device objectivec.IObject) CaptureMTLFunction {
	rv := objc.SendIfResponds[CaptureMTLFunction](c.ID, objc.Sel("initWithBaseObject:captureDevice:"), object, device)
	return rv
}
func (c CaptureMTLFunction) InitWithBaseObjectCaptureLibrary(object objectivec.IObject, library objectivec.IObject) CaptureMTLFunction {
	rv := objc.SendIfResponds[CaptureMTLFunction](c.ID, objc.Sel("initWithBaseObject:captureLibrary:"), object, library)
	return rv
}

func (c CaptureMTLFunction) Arguments() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("arguments"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (c CaptureMTLFunction) GetBaseObject() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("baseObject"))
	return rv
}
func (c CaptureMTLFunction) CaptureLibrary() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("captureLibrary"))
	return rv
}
func (c CaptureMTLFunction) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLFunction) Description() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLFunction) Device() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("device"))
	return rv
}
func (c CaptureMTLFunction) FilePath() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("filePath"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLFunction) FunctionConstantsDictionary() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("functionConstantsDictionary"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (c CaptureMTLFunction) FunctionHandle() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("functionHandle"))
	return rv
}
func (c CaptureMTLFunction) FunctionType() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("functionType"))
	return rv
}
func (c CaptureMTLFunction) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("hash"))
	return rv
}
func (c CaptureMTLFunction) ImportedLibraries() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("importedLibraries"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (c CaptureMTLFunction) ImportedSymbols() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("importedSymbols"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (c CaptureMTLFunction) Label() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("label"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLFunction) SetLabel(value string) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setLabel:"), objc.String(value))
}
func (c CaptureMTLFunction) LineNumber() int64 {
	rv := objc.SendIfResponds[int64](c.ID, objc.Sel("lineNumber"))
	return rv
}
func (c CaptureMTLFunction) Name() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("name"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLFunction) Options() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("options"))
	return rv
}
func (c CaptureMTLFunction) PatchControlPointCount() int64 {
	rv := objc.SendIfResponds[int64](c.ID, objc.Sel("patchControlPointCount"))
	return rv
}
func (c CaptureMTLFunction) PatchType() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("patchType"))
	return rv
}
func (c CaptureMTLFunction) Relocations() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("relocations"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (c CaptureMTLFunction) SetRelocations(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setRelocations:"), value)
}
func (c CaptureMTLFunction) RenderTargetArrayIndexType() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("renderTargetArrayIndexType"))
	return rv
}
func (c CaptureMTLFunction) ReturnType() metal.MTLType {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("returnType"))
	return metal.MTLTypeFromID(objc.ID(rv))
}
func (c CaptureMTLFunction) StageInputAttributes() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("stageInputAttributes"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (c CaptureMTLFunction) StreamReference() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("streamReference"))
	return rv
}
func (c CaptureMTLFunction) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](c.ID, objc.Sel("superclass"))
	return rv
}
func (c CaptureMTLFunction) TraceContext() *GTTraceContext {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("traceContext"))
	return (*GTTraceContext)(rv)
}
func (c CaptureMTLFunction) TraceStream() *GTTraceStream {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("traceStream"))
	return (*GTTraceStream)(rv)
}
func (c CaptureMTLFunction) UnpackedFilePath() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("unpackedFilePath"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLFunction) VertexAttributes() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("vertexAttributes"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// ReflectionWithOptionsSync is a synchronous wrapper around [CaptureMTLFunction.ReflectionWithOptionsCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (c CaptureMTLFunction) ReflectionWithOptionsSync(ctx context.Context, options uint64) error {
	done := objcresult.New(func(errp *error) {
		if *errp != nil {
			if rel, ok := (*errp).(interface{ Release() }); ok {
				rel.Release()
			}
		}
	})
	c.ReflectionWithOptionsCompletionHandler(options, func(err error) {
		done.Deliver(&err)
	})
	_errp, _err := done.Wait(ctx, nil)
	if _err != nil {
		return _err
	}
	return *_errp
}
