// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"context"
	"errors"
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [CaptureMTLBinaryArchive] class.
var (
	_CaptureMTLBinaryArchiveClass     CaptureMTLBinaryArchiveClass
	_CaptureMTLBinaryArchiveClassOnce sync.Once
)

func getCaptureMTLBinaryArchiveClass() CaptureMTLBinaryArchiveClass {
	_CaptureMTLBinaryArchiveClassOnce.Do(func() {
		_CaptureMTLBinaryArchiveClass = CaptureMTLBinaryArchiveClass{class: objc.GetClass("CaptureMTLBinaryArchive")}
	})
	return _CaptureMTLBinaryArchiveClass
}

// GetCaptureMTLBinaryArchiveClass returns the class object for CaptureMTLBinaryArchive.
func GetCaptureMTLBinaryArchiveClass() CaptureMTLBinaryArchiveClass {
	return getCaptureMTLBinaryArchiveClass()
}

type CaptureMTLBinaryArchiveClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc CaptureMTLBinaryArchiveClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc CaptureMTLBinaryArchiveClass) Alloc() CaptureMTLBinaryArchive {
	rv := objc.SendIfResponds[CaptureMTLBinaryArchive](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [CaptureMTLBinaryArchive.AddComputePipelineFunctionsWithDescriptorError]
//   - [CaptureMTLBinaryArchive.AddComputePipelineFunctionsWithDescriptorOptionsError]
//   - [CaptureMTLBinaryArchive.AddFunctionWithDescriptorLibraryError]
//   - [CaptureMTLBinaryArchive.AddLibraryWithDescriptorError]
//   - [CaptureMTLBinaryArchive.AddMeshRenderPipelineFunctionsWithDescriptorError]
//   - [CaptureMTLBinaryArchive.AddMeshRenderPipelineFunctionsWithDescriptorOptionsError]
//   - [CaptureMTLBinaryArchive.AddRenderPipelineFunctionsWithDescriptorError]
//   - [CaptureMTLBinaryArchive.AddRenderPipelineFunctionsWithDescriptorOptionsError]
//   - [CaptureMTLBinaryArchive.AddTileRenderPipelineFunctionsWithDescriptorError]
//   - [CaptureMTLBinaryArchive.AddTileRenderPipelineFunctionsWithDescriptorOptionsError]
//   - [CaptureMTLBinaryArchive.GetBaseObject]
//   - [CaptureMTLBinaryArchive.Device]
//   - [CaptureMTLBinaryArchive.EnumerateArchivesFromBackingFile]
//   - [CaptureMTLBinaryArchive.EnumerateArchivesFromPipelineCollection]
//   - [CaptureMTLBinaryArchive.FormattedDescription]
//   - [CaptureMTLBinaryArchive.Keys]
//   - [CaptureMTLBinaryArchive.Label]
//   - [CaptureMTLBinaryArchive.SetLabel]
//   - [CaptureMTLBinaryArchive.Options]
//   - [CaptureMTLBinaryArchive.OriginalObject]
//   - [CaptureMTLBinaryArchive.PipelineCollection]
//   - [CaptureMTLBinaryArchive.SerializeToURLError]
//   - [CaptureMTLBinaryArchive.SerializeToURLOptionsError]
//   - [CaptureMTLBinaryArchive.StoreComputePipelineDescriptor]
//   - [CaptureMTLBinaryArchive.StoreMeshRenderPipelineDescriptor]
//   - [CaptureMTLBinaryArchive.StoreRenderPipelineDescriptor]
//   - [CaptureMTLBinaryArchive.StoreTileRenderPipelineDescriptor]
//   - [CaptureMTLBinaryArchive.StreamReference]
//   - [CaptureMTLBinaryArchive.Touch]
//   - [CaptureMTLBinaryArchive.TraceContext]
//   - [CaptureMTLBinaryArchive.TraceStream]
//   - [CaptureMTLBinaryArchive.InitWithBaseObjectCaptureDevice]
//   - [CaptureMTLBinaryArchive.DebugDescription]
//   - [CaptureMTLBinaryArchive.Description]
//   - [CaptureMTLBinaryArchive.Hash]
//   - [CaptureMTLBinaryArchive.Superclass]
type CaptureMTLBinaryArchive struct {
	objectivec.Object
}

// CaptureMTLBinaryArchiveFromID constructs a [CaptureMTLBinaryArchive] from an objc.ID.
func CaptureMTLBinaryArchiveFromID(id objc.ID) CaptureMTLBinaryArchive {
	return CaptureMTLBinaryArchive{objectivec.Object{ID: id}}
}

// Ensure CaptureMTLBinaryArchive implements ICaptureMTLBinaryArchive.
var _ ICaptureMTLBinaryArchive = CaptureMTLBinaryArchive{}

// An interface definition for the [CaptureMTLBinaryArchive] class.
//
// # Methods
//
//   - [ICaptureMTLBinaryArchive.AddComputePipelineFunctionsWithDescriptorError]
//   - [ICaptureMTLBinaryArchive.AddComputePipelineFunctionsWithDescriptorOptionsError]
//   - [ICaptureMTLBinaryArchive.AddFunctionWithDescriptorLibraryError]
//   - [ICaptureMTLBinaryArchive.AddLibraryWithDescriptorError]
//   - [ICaptureMTLBinaryArchive.AddMeshRenderPipelineFunctionsWithDescriptorError]
//   - [ICaptureMTLBinaryArchive.AddMeshRenderPipelineFunctionsWithDescriptorOptionsError]
//   - [ICaptureMTLBinaryArchive.AddRenderPipelineFunctionsWithDescriptorError]
//   - [ICaptureMTLBinaryArchive.AddRenderPipelineFunctionsWithDescriptorOptionsError]
//   - [ICaptureMTLBinaryArchive.AddTileRenderPipelineFunctionsWithDescriptorError]
//   - [ICaptureMTLBinaryArchive.AddTileRenderPipelineFunctionsWithDescriptorOptionsError]
//   - [ICaptureMTLBinaryArchive.GetBaseObject]
//   - [ICaptureMTLBinaryArchive.Device]
//   - [ICaptureMTLBinaryArchive.EnumerateArchivesFromBackingFile]
//   - [ICaptureMTLBinaryArchive.EnumerateArchivesFromPipelineCollection]
//   - [ICaptureMTLBinaryArchive.FormattedDescription]
//   - [ICaptureMTLBinaryArchive.Keys]
//   - [ICaptureMTLBinaryArchive.Label]
//   - [ICaptureMTLBinaryArchive.SetLabel]
//   - [ICaptureMTLBinaryArchive.Options]
//   - [ICaptureMTLBinaryArchive.OriginalObject]
//   - [ICaptureMTLBinaryArchive.PipelineCollection]
//   - [ICaptureMTLBinaryArchive.SerializeToURLError]
//   - [ICaptureMTLBinaryArchive.SerializeToURLOptionsError]
//   - [ICaptureMTLBinaryArchive.StoreComputePipelineDescriptor]
//   - [ICaptureMTLBinaryArchive.StoreMeshRenderPipelineDescriptor]
//   - [ICaptureMTLBinaryArchive.StoreRenderPipelineDescriptor]
//   - [ICaptureMTLBinaryArchive.StoreTileRenderPipelineDescriptor]
//   - [ICaptureMTLBinaryArchive.StreamReference]
//   - [ICaptureMTLBinaryArchive.Touch]
//   - [ICaptureMTLBinaryArchive.TraceContext]
//   - [ICaptureMTLBinaryArchive.TraceStream]
//   - [ICaptureMTLBinaryArchive.InitWithBaseObjectCaptureDevice]
//   - [ICaptureMTLBinaryArchive.DebugDescription]
//   - [ICaptureMTLBinaryArchive.Description]
//   - [ICaptureMTLBinaryArchive.Hash]
//   - [ICaptureMTLBinaryArchive.Superclass]
type ICaptureMTLBinaryArchive interface {
	objectivec.IObject

	// Topic: Methods

	AddComputePipelineFunctionsWithDescriptorError(descriptor objectivec.IObject) (bool, error)
	AddComputePipelineFunctionsWithDescriptorOptionsError(descriptor objectivec.IObject, options uint64) (bool, error)
	AddFunctionWithDescriptorLibraryError(descriptor objectivec.IObject, library objectivec.IObject) (bool, error)
	AddLibraryWithDescriptorError(descriptor objectivec.IObject) (bool, error)
	AddMeshRenderPipelineFunctionsWithDescriptorError(descriptor objectivec.IObject) (bool, error)
	AddMeshRenderPipelineFunctionsWithDescriptorOptionsError(descriptor objectivec.IObject, options uint64) (bool, error)
	AddRenderPipelineFunctionsWithDescriptorError(descriptor objectivec.IObject) (bool, error)
	AddRenderPipelineFunctionsWithDescriptorOptionsError(descriptor objectivec.IObject, options uint64) (bool, error)
	AddTileRenderPipelineFunctionsWithDescriptorError(descriptor objectivec.IObject) (bool, error)
	AddTileRenderPipelineFunctionsWithDescriptorOptionsError(descriptor objectivec.IObject, options uint64) (bool, error)
	GetBaseObject() unsafe.Pointer
	Device() unsafe.Pointer
	EnumerateArchivesFromBackingFile(file VoidHandler) bool
	EnumerateArchivesFromPipelineCollection(collection VoidHandler) bool
	FormattedDescription(description uint64) objectivec.IObject
	Keys() foundation.INSArray
	Label() string
	SetLabel(value string)
	Options() uint64
	OriginalObject() objectivec.IObject
	PipelineCollection() MTLPipelineCollectionRef
	SerializeToURLError(url foundation.NSURL) (bool, error)
	SerializeToURLOptionsError(url foundation.NSURL, options uint64) (bool, error)
	StoreComputePipelineDescriptor(descriptor objectivec.IObject) bool
	StoreMeshRenderPipelineDescriptor(descriptor objectivec.IObject) bool
	StoreRenderPipelineDescriptor(descriptor objectivec.IObject) bool
	StoreTileRenderPipelineDescriptor(descriptor objectivec.IObject) bool
	StreamReference() uint64
	Touch()
	TraceContext() GTTraceContextRef
	TraceStream() GTTraceStreamRef
	InitWithBaseObjectCaptureDevice(object objectivec.IObject, device objectivec.IObject) CaptureMTLBinaryArchive
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (c CaptureMTLBinaryArchive) Init() CaptureMTLBinaryArchive {
	rv := objc.SendIfResponds[CaptureMTLBinaryArchive](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c CaptureMTLBinaryArchive) Autorelease() CaptureMTLBinaryArchive {
	rv := objc.SendIfResponds[CaptureMTLBinaryArchive](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewCaptureMTLBinaryArchive creates a new CaptureMTLBinaryArchive instance.
func NewCaptureMTLBinaryArchive() CaptureMTLBinaryArchive {
	class := getCaptureMTLBinaryArchiveClass()
	rv := objc.SendIfResponds[CaptureMTLBinaryArchive](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewCaptureMTLBinaryArchiveWithBaseObjectCaptureDevice(object objectivec.IObject, device objectivec.IObject) CaptureMTLBinaryArchive {
	instance := getCaptureMTLBinaryArchiveClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBaseObject:captureDevice:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return CaptureMTLBinaryArchive{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBaseObject:captureDevice:"), object, device)
	return CaptureMTLBinaryArchiveFromID(rv)
}

func (c CaptureMTLBinaryArchive) AddComputePipelineFunctionsWithDescriptorError(descriptor objectivec.IObject) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("addComputePipelineFunctionsWithDescriptor:error:"), descriptor, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("addComputePipelineFunctionsWithDescriptor:error: returned NO with nil NSError")
	}
	return rv, nil

}
func (c CaptureMTLBinaryArchive) AddComputePipelineFunctionsWithDescriptorOptionsError(descriptor objectivec.IObject, options uint64) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("addComputePipelineFunctionsWithDescriptor:options:error:"), descriptor, options, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("addComputePipelineFunctionsWithDescriptor:options:error: returned NO with nil NSError")
	}
	return rv, nil

}
func (c CaptureMTLBinaryArchive) AddFunctionWithDescriptorLibraryError(descriptor objectivec.IObject, library objectivec.IObject) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("addFunctionWithDescriptor:library:error:"), descriptor, library, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("addFunctionWithDescriptor:library:error: returned NO with nil NSError")
	}
	return rv, nil

}
func (c CaptureMTLBinaryArchive) AddLibraryWithDescriptorError(descriptor objectivec.IObject) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("addLibraryWithDescriptor:error:"), descriptor, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("addLibraryWithDescriptor:error: returned NO with nil NSError")
	}
	return rv, nil

}
func (c CaptureMTLBinaryArchive) AddMeshRenderPipelineFunctionsWithDescriptorError(descriptor objectivec.IObject) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("addMeshRenderPipelineFunctionsWithDescriptor:error:"), descriptor, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("addMeshRenderPipelineFunctionsWithDescriptor:error: returned NO with nil NSError")
	}
	return rv, nil

}
func (c CaptureMTLBinaryArchive) AddMeshRenderPipelineFunctionsWithDescriptorOptionsError(descriptor objectivec.IObject, options uint64) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("addMeshRenderPipelineFunctionsWithDescriptor:options:error:"), descriptor, options, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("addMeshRenderPipelineFunctionsWithDescriptor:options:error: returned NO with nil NSError")
	}
	return rv, nil

}
func (c CaptureMTLBinaryArchive) AddRenderPipelineFunctionsWithDescriptorError(descriptor objectivec.IObject) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("addRenderPipelineFunctionsWithDescriptor:error:"), descriptor, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("addRenderPipelineFunctionsWithDescriptor:error: returned NO with nil NSError")
	}
	return rv, nil

}
func (c CaptureMTLBinaryArchive) AddRenderPipelineFunctionsWithDescriptorOptionsError(descriptor objectivec.IObject, options uint64) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("addRenderPipelineFunctionsWithDescriptor:options:error:"), descriptor, options, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("addRenderPipelineFunctionsWithDescriptor:options:error: returned NO with nil NSError")
	}
	return rv, nil

}
func (c CaptureMTLBinaryArchive) AddTileRenderPipelineFunctionsWithDescriptorError(descriptor objectivec.IObject) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("addTileRenderPipelineFunctionsWithDescriptor:error:"), descriptor, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("addTileRenderPipelineFunctionsWithDescriptor:error: returned NO with nil NSError")
	}
	return rv, nil

}
func (c CaptureMTLBinaryArchive) AddTileRenderPipelineFunctionsWithDescriptorOptionsError(descriptor objectivec.IObject, options uint64) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("addTileRenderPipelineFunctionsWithDescriptor:options:error:"), descriptor, options, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("addTileRenderPipelineFunctionsWithDescriptor:options:error: returned NO with nil NSError")
	}
	return rv, nil

}
func (c CaptureMTLBinaryArchive) EnumerateArchivesFromBackingFile(file VoidHandler) bool {
	_block0, _ := NewVoidBlock(file)
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("enumerateArchivesFromBackingFile:"), _block0)
	return rv
}
func (c CaptureMTLBinaryArchive) EnumerateArchivesFromPipelineCollection(collection VoidHandler) bool {
	_block0, _ := NewVoidBlock(collection)
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("enumerateArchivesFromPipelineCollection:"), _block0)
	return rv
}
func (c CaptureMTLBinaryArchive) FormattedDescription(description uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("formattedDescription:"), description)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLBinaryArchive) OriginalObject() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("originalObject"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLBinaryArchive) PipelineCollection() MTLPipelineCollectionRef {
	rv := objc.SendIfResponds[MTLPipelineCollectionRef](c.ID, objc.Sel("pipelineCollection"))
	return MTLPipelineCollectionRef(rv)
}
func (c CaptureMTLBinaryArchive) SerializeToURLError(url foundation.NSURL) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("serializeToURL:error:"), url, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("serializeToURL:error: returned NO with nil NSError")
	}
	return rv, nil

}
func (c CaptureMTLBinaryArchive) SerializeToURLOptionsError(url foundation.NSURL, options uint64) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("serializeToURL:options:error:"), url, options, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("serializeToURL:options:error: returned NO with nil NSError")
	}
	return rv, nil

}
func (c CaptureMTLBinaryArchive) StoreComputePipelineDescriptor(descriptor objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("storeComputePipelineDescriptor:"), descriptor)
	return rv
}
func (c CaptureMTLBinaryArchive) StoreMeshRenderPipelineDescriptor(descriptor objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("storeMeshRenderPipelineDescriptor:"), descriptor)
	return rv
}
func (c CaptureMTLBinaryArchive) StoreRenderPipelineDescriptor(descriptor objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("storeRenderPipelineDescriptor:"), descriptor)
	return rv
}
func (c CaptureMTLBinaryArchive) StoreTileRenderPipelineDescriptor(descriptor objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("storeTileRenderPipelineDescriptor:"), descriptor)
	return rv
}
func (c CaptureMTLBinaryArchive) Touch() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("touch"))
}
func (c CaptureMTLBinaryArchive) InitWithBaseObjectCaptureDevice(object objectivec.IObject, device objectivec.IObject) CaptureMTLBinaryArchive {
	rv := objc.SendIfResponds[CaptureMTLBinaryArchive](c.ID, objc.Sel("initWithBaseObject:captureDevice:"), object, device)
	return rv
}

func (c CaptureMTLBinaryArchive) GetBaseObject() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("baseObject"))
	return rv
}
func (c CaptureMTLBinaryArchive) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLBinaryArchive) Description() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLBinaryArchive) Device() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("device"))
	return rv
}
func (c CaptureMTLBinaryArchive) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("hash"))
	return rv
}
func (c CaptureMTLBinaryArchive) Keys() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("keys"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (c CaptureMTLBinaryArchive) Label() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("label"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLBinaryArchive) SetLabel(value string) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setLabel:"), objc.String(value))
}
func (c CaptureMTLBinaryArchive) Options() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("options"))
	return rv
}
func (c CaptureMTLBinaryArchive) StreamReference() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("streamReference"))
	return rv
}
func (c CaptureMTLBinaryArchive) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](c.ID, objc.Sel("superclass"))
	return rv
}
func (c CaptureMTLBinaryArchive) TraceContext() GTTraceContextRef {
	rv := objc.SendIfResponds[GTTraceContextRef](c.ID, objc.Sel("traceContext"))
	return GTTraceContextRef(rv)
}
func (c CaptureMTLBinaryArchive) TraceStream() GTTraceStreamRef {
	rv := objc.SendIfResponds[GTTraceStreamRef](c.ID, objc.Sel("traceStream"))
	return GTTraceStreamRef(rv)
}

// EnumerateArchivesFromBackingFileSync is a synchronous wrapper around [CaptureMTLBinaryArchive.EnumerateArchivesFromBackingFile].
// It blocks until the completion handler fires or the context is cancelled.
func (c CaptureMTLBinaryArchive) EnumerateArchivesFromBackingFileSync(ctx context.Context) error {
	done := make(chan struct{}, 1)
	c.EnumerateArchivesFromBackingFile(func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// EnumerateArchivesFromPipelineCollectionSync is a synchronous wrapper around [CaptureMTLBinaryArchive.EnumerateArchivesFromPipelineCollection].
// It blocks until the completion handler fires or the context is cancelled.
func (c CaptureMTLBinaryArchive) EnumerateArchivesFromPipelineCollectionSync(ctx context.Context) error {
	done := make(chan struct{}, 1)
	c.EnumerateArchivesFromPipelineCollection(func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
