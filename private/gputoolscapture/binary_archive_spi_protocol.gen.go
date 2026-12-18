// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// MTLBinaryArchiveSPI protocol.
type MTLBinaryArchiveSPI interface {
	objectivec.IObject

	// AddComputePipelineFunctionsWithDescriptorOptionsError protocol.
	AddComputePipelineFunctionsWithDescriptorOptionsError(descriptor objectivec.IObject, options uint64) (bool, error)

	// AddMeshRenderPipelineFunctionsWithDescriptorOptionsError protocol.
	AddMeshRenderPipelineFunctionsWithDescriptorOptionsError(descriptor objectivec.IObject, options uint64) (bool, error)

	// AddRenderPipelineFunctionsWithDescriptorOptionsError protocol.
	AddRenderPipelineFunctionsWithDescriptorOptionsError(descriptor objectivec.IObject, options uint64) (bool, error)

	// AddTileRenderPipelineFunctionsWithDescriptorOptionsError protocol.
	AddTileRenderPipelineFunctionsWithDescriptorOptionsError(descriptor objectivec.IObject, options uint64) (bool, error)

	// ArchiveFunctionIds protocol.
	ArchiveFunctionIds() objectivec.IObject

	// EnumerateArchivesFromBackingFile protocol.
	EnumerateArchivesFromBackingFile(file BoolUnsafePointerHandler) bool

	// EnumerateArchivesFromPipelineCollection protocol.
	EnumerateArchivesFromPipelineCollection(collection BoolUnsafePointerHandler) bool

	// FormattedDescription protocol.
	FormattedDescription(description uint64) objectivec.IObject

	// Keys protocol.
	Keys() objectivec.IObject

	// Options protocol.
	Options() uint64

	// PipelineCollection protocol.
	PipelineCollection() unsafe.Pointer

	// RecompileToArchiveWithURLError protocol.
	RecompileToArchiveWithURLError(url foundation.NSURL) (bool, error)

	// SerializeToURLOptionsError protocol.
	SerializeToURLOptionsError(url foundation.NSURL, options uint64) (bool, error)

	// StoreComputePipelineDescriptor protocol.
	StoreComputePipelineDescriptor(descriptor objectivec.IObject) bool

	// StoreMeshRenderPipelineDescriptor protocol.
	StoreMeshRenderPipelineDescriptor(descriptor objectivec.IObject) bool

	// StoreRenderPipelineDescriptor protocol.
	StoreRenderPipelineDescriptor(descriptor objectivec.IObject) bool

	// StoreTileRenderPipelineDescriptor protocol.
	StoreTileRenderPipelineDescriptor(descriptor objectivec.IObject) bool
}

// MTLBinaryArchiveSPIObject wraps an existing Objective-C object that conforms to the MTLBinaryArchiveSPI protocol.
type MTLBinaryArchiveSPIObject struct {
	objectivec.Object
}

func (o MTLBinaryArchiveSPIObject) BaseObject() objectivec.Object {
	return o.Object
}

// MTLBinaryArchiveSPIObjectFromID constructs a [MTLBinaryArchiveSPIObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func MTLBinaryArchiveSPIObjectFromID(id objc.ID) MTLBinaryArchiveSPIObject {
	return MTLBinaryArchiveSPIObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o MTLBinaryArchiveSPIObject) AddComputePipelineFunctionsWithDescriptorOptionsError(descriptor objectivec.IObject, options uint64) (bool, error) {
	if !objc.RespondsToSelector(o.ID, objc.Sel("addComputePipelineFunctionsWithDescriptor:options:error:")) {
		return false, &objc.UnrecognizedSelectorError{Selector: "addComputePipelineFunctionsWithDescriptor:options:error:"}
	}
	rv, err := objc.SendWithError[bool](o.ID, objc.Sel("addComputePipelineFunctionsWithDescriptor:options:error:"), descriptor, options)
	if err != nil {
		return false, err
	}
	return rv, nil
}
func (o MTLBinaryArchiveSPIObject) AddMeshRenderPipelineFunctionsWithDescriptorOptionsError(descriptor objectivec.IObject, options uint64) (bool, error) {
	if !objc.RespondsToSelector(o.ID, objc.Sel("addMeshRenderPipelineFunctionsWithDescriptor:options:error:")) {
		return false, &objc.UnrecognizedSelectorError{Selector: "addMeshRenderPipelineFunctionsWithDescriptor:options:error:"}
	}
	rv, err := objc.SendWithError[bool](o.ID, objc.Sel("addMeshRenderPipelineFunctionsWithDescriptor:options:error:"), descriptor, options)
	if err != nil {
		return false, err
	}
	return rv, nil
}
func (o MTLBinaryArchiveSPIObject) AddRenderPipelineFunctionsWithDescriptorOptionsError(descriptor objectivec.IObject, options uint64) (bool, error) {
	if !objc.RespondsToSelector(o.ID, objc.Sel("addRenderPipelineFunctionsWithDescriptor:options:error:")) {
		return false, &objc.UnrecognizedSelectorError{Selector: "addRenderPipelineFunctionsWithDescriptor:options:error:"}
	}
	rv, err := objc.SendWithError[bool](o.ID, objc.Sel("addRenderPipelineFunctionsWithDescriptor:options:error:"), descriptor, options)
	if err != nil {
		return false, err
	}
	return rv, nil
}
func (o MTLBinaryArchiveSPIObject) AddTileRenderPipelineFunctionsWithDescriptorOptionsError(descriptor objectivec.IObject, options uint64) (bool, error) {
	if !objc.RespondsToSelector(o.ID, objc.Sel("addTileRenderPipelineFunctionsWithDescriptor:options:error:")) {
		return false, &objc.UnrecognizedSelectorError{Selector: "addTileRenderPipelineFunctionsWithDescriptor:options:error:"}
	}
	rv, err := objc.SendWithError[bool](o.ID, objc.Sel("addTileRenderPipelineFunctionsWithDescriptor:options:error:"), descriptor, options)
	if err != nil {
		return false, err
	}
	return rv, nil
}
func (o MTLBinaryArchiveSPIObject) ArchiveFunctionIds() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("archiveFunctionIds"))
	return objectivec.Object{ID: rv}
}
func (o MTLBinaryArchiveSPIObject) EnumerateArchivesFromBackingFile(file BoolUnsafePointerHandler) bool {
	_block0, _cleanup0 := NewBoolUnsafePointerBlock(file)
	defer _cleanup0()
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("enumerateArchivesFromBackingFile:"), objc.ID(_block0))
	return rv
}
func (o MTLBinaryArchiveSPIObject) EnumerateArchivesFromPipelineCollection(collection BoolUnsafePointerHandler) bool {
	_block0, _cleanup0 := NewBoolUnsafePointerBlock(collection)
	defer _cleanup0()
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("enumerateArchivesFromPipelineCollection:"), objc.ID(_block0))
	return rv
}
func (o MTLBinaryArchiveSPIObject) FormattedDescription(description uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("formattedDescription:"), description)
	return objectivec.Object{ID: rv}
}
func (o MTLBinaryArchiveSPIObject) Keys() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("keys"))
	return objectivec.Object{ID: rv}
}
func (o MTLBinaryArchiveSPIObject) Options() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("options"))
	return rv
}
func (o MTLBinaryArchiveSPIObject) PipelineCollection() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](o.ID, objc.Sel("pipelineCollection"))
	return rv
}
func (o MTLBinaryArchiveSPIObject) RecompileToArchiveWithURLError(url foundation.NSURL) (bool, error) {
	if !objc.RespondsToSelector(o.ID, objc.Sel("recompileToArchiveWithURL:error:")) {
		return false, &objc.UnrecognizedSelectorError{Selector: "recompileToArchiveWithURL:error:"}
	}
	rv, err := objc.SendWithError[bool](o.ID, objc.Sel("recompileToArchiveWithURL:error:"), url)
	if err != nil {
		return false, err
	}
	return rv, nil
}
func (o MTLBinaryArchiveSPIObject) SerializeToURLOptionsError(url foundation.NSURL, options uint64) (bool, error) {
	if !objc.RespondsToSelector(o.ID, objc.Sel("serializeToURL:options:error:")) {
		return false, &objc.UnrecognizedSelectorError{Selector: "serializeToURL:options:error:"}
	}
	rv, err := objc.SendWithError[bool](o.ID, objc.Sel("serializeToURL:options:error:"), url, options)
	if err != nil {
		return false, err
	}
	return rv, nil
}
func (o MTLBinaryArchiveSPIObject) StoreComputePipelineDescriptor(descriptor objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("storeComputePipelineDescriptor:"), descriptor)
	return rv
}
func (o MTLBinaryArchiveSPIObject) StoreMeshRenderPipelineDescriptor(descriptor objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("storeMeshRenderPipelineDescriptor:"), descriptor)
	return rv
}
func (o MTLBinaryArchiveSPIObject) StoreRenderPipelineDescriptor(descriptor objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("storeRenderPipelineDescriptor:"), descriptor)
	return rv
}
func (o MTLBinaryArchiveSPIObject) StoreTileRenderPipelineDescriptor(descriptor objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("storeTileRenderPipelineDescriptor:"), descriptor)
	return rv
}
