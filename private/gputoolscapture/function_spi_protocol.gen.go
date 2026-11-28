// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// MTLFunctionSPI protocol.
type MTLFunctionSPI interface {
	objectivec.IObject

	// Arguments protocol.
	Arguments() objectivec.IObject

	// Bindings protocol.
	Bindings() objectivec.IObject

	// BitCodeHash protocol.
	BitCodeHash() unsafe.Pointer

	// BitcodeData protocol.
	BitcodeData() objectivec.IObject

	// DebugInstrumentationData protocol.
	DebugInstrumentationData() objectivec.IObject

	// FilePath protocol.
	FilePath() objectivec.IObject

	// FunctionHandle protocol.
	FunctionHandle() objectivec.IObject

	// ImportedLibraries protocol.
	ImportedLibraries() objectivec.IObject

	// ImportedSymbols protocol.
	ImportedSymbols() objectivec.IObject

	// LineNumber protocol.
	LineNumber() int64

	// NewArgumentEncoderWithBufferIndexPipelineLibrary protocol.
	NewArgumentEncoderWithBufferIndexPipelineLibrary(index uint64, library objectivec.IObject) objectivec.IObject

	// NewArgumentEncoderWithBufferIndexReflectionBinaryArchives protocol.
	NewArgumentEncoderWithBufferIndexReflectionBinaryArchives(index uint64, reflection []objectivec.IObject, archives objectivec.IObject) objectivec.IObject

	// NewArgumentEncoderWithBufferIndexReflectionPipelineLibrary protocol.
	NewArgumentEncoderWithBufferIndexReflectionPipelineLibrary(index uint64, reflection []objectivec.IObject, library objectivec.IObject) objectivec.IObject

	// NewFunctionWithPluginDataBitcodeType protocol.
	NewFunctionWithPluginDataBitcodeType(data objectivec.IObject, type_ byte) objectivec.IObject

	// ReflectionWithOptions protocol.
	ReflectionWithOptions(options uint64) objectivec.IObject

	// ReflectionWithOptionsBinaryArchives protocol.
	ReflectionWithOptionsBinaryArchives(options uint64, archives objectivec.IObject) objectivec.IObject

	// ReflectionWithOptionsCompletionHandler protocol.
	ReflectionWithOptionsCompletionHandler(options uint64, handler MTLFunctionReflectionHandler)

	// ReflectionWithOptionsPipelineLibrary protocol.
	ReflectionWithOptionsPipelineLibrary(options uint64, library objectivec.IObject) objectivec.IObject

	// Relocations protocol.
	Relocations() objectivec.IObject

	// RenderTargetArrayIndexType protocol.
	RenderTargetArrayIndexType() uint64

	// ReturnType protocol.
	ReturnType() objectivec.IObject

	// SetRelocations protocol.
	SetRelocations(relocations objectivec.IObject)

	// UnpackedFilePath protocol.
	UnpackedFilePath() objectivec.IObject
}

// MTLFunctionSPIObject wraps an existing Objective-C object that conforms to the MTLFunctionSPI protocol.
type MTLFunctionSPIObject struct {
	objectivec.Object
}

func (o MTLFunctionSPIObject) BaseObject() objectivec.Object {
	return o.Object
}

// MTLFunctionSPIObjectFromID constructs a [MTLFunctionSPIObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func MTLFunctionSPIObjectFromID(id objc.ID) MTLFunctionSPIObject {
	return MTLFunctionSPIObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o MTLFunctionSPIObject) Arguments() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("arguments"))
	return objectivec.Object{ID: rv}
}
func (o MTLFunctionSPIObject) Bindings() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("bindings"))
	return objectivec.Object{ID: rv}
}
func (o MTLFunctionSPIObject) BitCodeHash() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](o.ID, objc.Sel("bitCodeHash"))
	return rv
}
func (o MTLFunctionSPIObject) BitcodeData() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("bitcodeData"))
	return objectivec.Object{ID: rv}
}
func (o MTLFunctionSPIObject) DebugInstrumentationData() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("debugInstrumentationData"))
	return objectivec.Object{ID: rv}
}
func (o MTLFunctionSPIObject) FilePath() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("filePath"))
	return objectivec.Object{ID: rv}
}
func (o MTLFunctionSPIObject) FunctionHandle() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("functionHandle"))
	return objectivec.Object{ID: rv}
}
func (o MTLFunctionSPIObject) ImportedLibraries() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("importedLibraries"))
	return objectivec.Object{ID: rv}
}
func (o MTLFunctionSPIObject) ImportedSymbols() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("importedSymbols"))
	return objectivec.Object{ID: rv}
}
func (o MTLFunctionSPIObject) LineNumber() int64 {
	rv := objc.SendIfResponds[int64](o.ID, objc.Sel("lineNumber"))
	return rv
}
func (o MTLFunctionSPIObject) NewArgumentEncoderWithBufferIndexPipelineLibrary(index uint64, library objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("newArgumentEncoderWithBufferIndex:pipelineLibrary:"), index, library)
	return objectivec.Object{ID: rv}
}
func (o MTLFunctionSPIObject) NewArgumentEncoderWithBufferIndexReflectionBinaryArchives(index uint64, reflection []objectivec.IObject, archives objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("newArgumentEncoderWithBufferIndex:reflection:binaryArchives:"), index, objectivec.IObjectSliceToNSArray(reflection), archives)
	return objectivec.Object{ID: rv}
}
func (o MTLFunctionSPIObject) NewArgumentEncoderWithBufferIndexReflectionPipelineLibrary(index uint64, reflection []objectivec.IObject, library objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("newArgumentEncoderWithBufferIndex:reflection:pipelineLibrary:"), index, objectivec.IObjectSliceToNSArray(reflection), library)
	return objectivec.Object{ID: rv}
}
func (o MTLFunctionSPIObject) NewFunctionWithPluginDataBitcodeType(data objectivec.IObject, type_ byte) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("newFunctionWithPluginData:bitcodeType:"), data, type_)
	return objectivec.Object{ID: rv}
}
func (o MTLFunctionSPIObject) ReflectionWithOptions(options uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("reflectionWithOptions:"), options)
	return objectivec.Object{ID: rv}
}
func (o MTLFunctionSPIObject) ReflectionWithOptionsBinaryArchives(options uint64, archives objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("reflectionWithOptions:binaryArchives:"), options, archives)
	return objectivec.Object{ID: rv}
}
func (o MTLFunctionSPIObject) ReflectionWithOptionsCompletionHandler(options uint64, handler MTLFunctionReflectionHandler) {
	_block1, _ := NewMTLFunctionReflectionBlock(handler)
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("reflectionWithOptions:completionHandler:"), options, _block1)
}
func (o MTLFunctionSPIObject) ReflectionWithOptionsPipelineLibrary(options uint64, library objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("reflectionWithOptions:pipelineLibrary:"), options, library)
	return objectivec.Object{ID: rv}
}
func (o MTLFunctionSPIObject) Relocations() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("relocations"))
	return objectivec.Object{ID: rv}
}
func (o MTLFunctionSPIObject) RenderTargetArrayIndexType() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("renderTargetArrayIndexType"))
	return rv
}
func (o MTLFunctionSPIObject) ReturnType() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("returnType"))
	return objectivec.Object{ID: rv}
}
func (o MTLFunctionSPIObject) SetRelocations(relocations objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setRelocations:"), relocations)
}
func (o MTLFunctionSPIObject) UnpackedFilePath() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("unpackedFilePath"))
	return objectivec.Object{ID: rv}
}
