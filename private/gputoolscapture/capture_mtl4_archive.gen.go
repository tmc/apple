// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [CaptureMTL4Archive] class.
var (
	_CaptureMTL4ArchiveClass     CaptureMTL4ArchiveClass
	_CaptureMTL4ArchiveClassOnce sync.Once
)

func getCaptureMTL4ArchiveClass() CaptureMTL4ArchiveClass {
	_CaptureMTL4ArchiveClassOnce.Do(func() {
		_CaptureMTL4ArchiveClass = CaptureMTL4ArchiveClass{class: objc.GetClass("CaptureMTL4Archive")}
	})
	return _CaptureMTL4ArchiveClass
}

// GetCaptureMTL4ArchiveClass returns the class object for CaptureMTL4Archive.
func GetCaptureMTL4ArchiveClass() CaptureMTL4ArchiveClass {
	return getCaptureMTL4ArchiveClass()
}

type CaptureMTL4ArchiveClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc CaptureMTL4ArchiveClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc CaptureMTL4ArchiveClass) Alloc() CaptureMTL4Archive {
	rv := objc.SendIfResponds[CaptureMTL4Archive](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [CaptureMTL4Archive.GetBaseObject]
//   - [CaptureMTL4Archive.CaptureDevice]
//   - [CaptureMTL4Archive.Label]
//   - [CaptureMTL4Archive.SetLabel]
//   - [CaptureMTL4Archive.NewBinaryFunctionWithDescriptorError]
//   - [CaptureMTL4Archive.NewComputePipelineStateWithDescriptorDynamicLinkingDescriptorError]
//   - [CaptureMTL4Archive.NewComputePipelineStateWithDescriptorError]
//   - [CaptureMTL4Archive.NewRenderPipelineStateWithDescriptorDynamicLinkingDescriptorError]
//   - [CaptureMTL4Archive.NewRenderPipelineStateWithDescriptorError]
//   - [CaptureMTL4Archive.OriginalObject]
//   - [CaptureMTL4Archive.StreamReference]
//   - [CaptureMTL4Archive.Touch]
//   - [CaptureMTL4Archive.TraceContext]
//   - [CaptureMTL4Archive.TraceStream]
//   - [CaptureMTL4Archive.InitWithBaseObjectCaptureDevice]
//   - [CaptureMTL4Archive.DebugDescription]
//   - [CaptureMTL4Archive.Description]
//   - [CaptureMTL4Archive.Hash]
//   - [CaptureMTL4Archive.Superclass]
type CaptureMTL4Archive struct {
	objectivec.Object
}

// CaptureMTL4ArchiveFromID constructs a [CaptureMTL4Archive] from an objc.ID.
func CaptureMTL4ArchiveFromID(id objc.ID) CaptureMTL4Archive {
	return CaptureMTL4Archive{objectivec.Object{ID: id}}
}

// Ensure CaptureMTL4Archive implements ICaptureMTL4Archive.
var _ ICaptureMTL4Archive = CaptureMTL4Archive{}

// An interface definition for the [CaptureMTL4Archive] class.
//
// # Methods
//
//   - [ICaptureMTL4Archive.GetBaseObject]
//   - [ICaptureMTL4Archive.CaptureDevice]
//   - [ICaptureMTL4Archive.Label]
//   - [ICaptureMTL4Archive.SetLabel]
//   - [ICaptureMTL4Archive.NewBinaryFunctionWithDescriptorError]
//   - [ICaptureMTL4Archive.NewComputePipelineStateWithDescriptorDynamicLinkingDescriptorError]
//   - [ICaptureMTL4Archive.NewComputePipelineStateWithDescriptorError]
//   - [ICaptureMTL4Archive.NewRenderPipelineStateWithDescriptorDynamicLinkingDescriptorError]
//   - [ICaptureMTL4Archive.NewRenderPipelineStateWithDescriptorError]
//   - [ICaptureMTL4Archive.OriginalObject]
//   - [ICaptureMTL4Archive.StreamReference]
//   - [ICaptureMTL4Archive.Touch]
//   - [ICaptureMTL4Archive.TraceContext]
//   - [ICaptureMTL4Archive.TraceStream]
//   - [ICaptureMTL4Archive.InitWithBaseObjectCaptureDevice]
//   - [ICaptureMTL4Archive.DebugDescription]
//   - [ICaptureMTL4Archive.Description]
//   - [ICaptureMTL4Archive.Hash]
//   - [ICaptureMTL4Archive.Superclass]
type ICaptureMTL4Archive interface {
	objectivec.IObject

	// Topic: Methods

	GetBaseObject() unsafe.Pointer
	CaptureDevice() ICaptureMTLDevice
	Label() string
	SetLabel(value string)
	NewBinaryFunctionWithDescriptorError(descriptor objectivec.IObject) (objectivec.IObject, error)
	NewComputePipelineStateWithDescriptorDynamicLinkingDescriptorError(descriptor objectivec.IObject, descriptor2 objectivec.IObject) (objectivec.IObject, error)
	NewComputePipelineStateWithDescriptorError(descriptor objectivec.IObject) (objectivec.IObject, error)
	NewRenderPipelineStateWithDescriptorDynamicLinkingDescriptorError(descriptor objectivec.IObject, descriptor2 objectivec.IObject) (objectivec.IObject, error)
	NewRenderPipelineStateWithDescriptorError(descriptor objectivec.IObject) (objectivec.IObject, error)
	OriginalObject() objectivec.IObject
	StreamReference() uint64
	Touch()
	TraceContext() GTTraceContextRef
	TraceStream() GTTraceStreamRef
	InitWithBaseObjectCaptureDevice(object objectivec.IObject, device objectivec.IObject) CaptureMTL4Archive
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (c CaptureMTL4Archive) Init() CaptureMTL4Archive {
	rv := objc.SendIfResponds[CaptureMTL4Archive](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c CaptureMTL4Archive) Autorelease() CaptureMTL4Archive {
	rv := objc.SendIfResponds[CaptureMTL4Archive](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewCaptureMTL4Archive creates a new CaptureMTL4Archive instance.
func NewCaptureMTL4Archive() CaptureMTL4Archive {
	class := getCaptureMTL4ArchiveClass()
	rv := objc.SendIfResponds[CaptureMTL4Archive](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewCaptureMTL4ArchiveWithBaseObjectCaptureDevice(object objectivec.IObject, device objectivec.IObject) CaptureMTL4Archive {
	instance := getCaptureMTL4ArchiveClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBaseObject:captureDevice:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return CaptureMTL4Archive{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBaseObject:captureDevice:"), object, device)
	return CaptureMTL4ArchiveFromID(rv)
}

func (c CaptureMTL4Archive) NewBinaryFunctionWithDescriptorError(descriptor objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newBinaryFunctionWithDescriptor:error:"), descriptor, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (c CaptureMTL4Archive) NewComputePipelineStateWithDescriptorDynamicLinkingDescriptorError(descriptor objectivec.IObject, descriptor2 objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newComputePipelineStateWithDescriptor:dynamicLinkingDescriptor:error:"), descriptor, descriptor2, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (c CaptureMTL4Archive) NewComputePipelineStateWithDescriptorError(descriptor objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newComputePipelineStateWithDescriptor:error:"), descriptor, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (c CaptureMTL4Archive) NewRenderPipelineStateWithDescriptorDynamicLinkingDescriptorError(descriptor objectivec.IObject, descriptor2 objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newRenderPipelineStateWithDescriptor:dynamicLinkingDescriptor:error:"), descriptor, descriptor2, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (c CaptureMTL4Archive) NewRenderPipelineStateWithDescriptorError(descriptor objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newRenderPipelineStateWithDescriptor:error:"), descriptor, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (c CaptureMTL4Archive) OriginalObject() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("originalObject"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTL4Archive) Touch() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("touch"))
}
func (c CaptureMTL4Archive) InitWithBaseObjectCaptureDevice(object objectivec.IObject, device objectivec.IObject) CaptureMTL4Archive {
	rv := objc.SendIfResponds[CaptureMTL4Archive](c.ID, objc.Sel("initWithBaseObject:captureDevice:"), object, device)
	return rv
}

func (c CaptureMTL4Archive) GetBaseObject() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("baseObject"))
	return rv
}
func (c CaptureMTL4Archive) CaptureDevice() ICaptureMTLDevice {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("captureDevice"))
	return CaptureMTLDeviceFromID(objc.ID(rv))
}
func (c CaptureMTL4Archive) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTL4Archive) Description() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTL4Archive) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("hash"))
	return rv
}
func (c CaptureMTL4Archive) Label() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("label"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTL4Archive) SetLabel(value string) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setLabel:"), objc.String(value))
}
func (c CaptureMTL4Archive) StreamReference() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("streamReference"))
	return rv
}
func (c CaptureMTL4Archive) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](c.ID, objc.Sel("superclass"))
	return rv
}
func (c CaptureMTL4Archive) TraceContext() GTTraceContextRef {
	rv := objc.SendIfResponds[GTTraceContextRef](c.ID, objc.Sel("traceContext"))
	return GTTraceContextRef(rv)
}
func (c CaptureMTL4Archive) TraceStream() GTTraceStreamRef {
	rv := objc.SendIfResponds[GTTraceStreamRef](c.ID, objc.Sel("traceStream"))
	return GTTraceStreamRef(rv)
}
