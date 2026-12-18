// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [CaptureMTLPipelineLibrary] class.
var (
	_CaptureMTLPipelineLibraryClass     CaptureMTLPipelineLibraryClass
	_CaptureMTLPipelineLibraryClassOnce sync.Once
)

func getCaptureMTLPipelineLibraryClass() CaptureMTLPipelineLibraryClass {
	_CaptureMTLPipelineLibraryClassOnce.Do(func() {
		_CaptureMTLPipelineLibraryClass = CaptureMTLPipelineLibraryClass{class: objc.GetClass("CaptureMTLPipelineLibrary")}
	})
	return _CaptureMTLPipelineLibraryClass
}

// GetCaptureMTLPipelineLibraryClass returns the class object for CaptureMTLPipelineLibrary.
func GetCaptureMTLPipelineLibraryClass() CaptureMTLPipelineLibraryClass {
	return getCaptureMTLPipelineLibraryClass()
}

type CaptureMTLPipelineLibraryClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc CaptureMTLPipelineLibraryClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc CaptureMTLPipelineLibraryClass) Alloc() CaptureMTLPipelineLibrary {
	rv := objc.SendIfResponds[CaptureMTLPipelineLibrary](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [CaptureMTLPipelineLibrary.GetBaseObject]
//   - [CaptureMTLPipelineLibrary.Device]
//   - [CaptureMTLPipelineLibrary.DisableRunTimeCompilation]
//   - [CaptureMTLPipelineLibrary.SetDisableRunTimeCompilation]
//   - [CaptureMTLPipelineLibrary.FunctionCache]
//   - [CaptureMTLPipelineLibrary.Label]
//   - [CaptureMTLPipelineLibrary.SetLabel]
//   - [CaptureMTLPipelineLibrary.MetallibPaths]
//   - [CaptureMTLPipelineLibrary.NewComputePipelineDescriptorWithNameError]
//   - [CaptureMTLPipelineLibrary.NewComputePipelineStateWithNameOptionsReflectionError]
//   - [CaptureMTLPipelineLibrary.NewRenderPipelineDescriptorWithNameError]
//   - [CaptureMTLPipelineLibrary.NewRenderPipelineStateWithNameOptionsReflectionError]
//   - [CaptureMTLPipelineLibrary.OriginalObject]
//   - [CaptureMTLPipelineLibrary.PipelineCache]
//   - [CaptureMTLPipelineLibrary.PipelineNames]
//   - [CaptureMTLPipelineLibrary.StreamReference]
//   - [CaptureMTLPipelineLibrary.Touch]
//   - [CaptureMTLPipelineLibrary.TraceContext]
//   - [CaptureMTLPipelineLibrary.TraceStream]
//   - [CaptureMTLPipelineLibrary.InitWithBaseObjectCaptureDevice]
//   - [CaptureMTLPipelineLibrary.DebugDescription]
//   - [CaptureMTLPipelineLibrary.Description]
//   - [CaptureMTLPipelineLibrary.Hash]
//   - [CaptureMTLPipelineLibrary.Superclass]
type CaptureMTLPipelineLibrary struct {
	objectivec.Object
}

// CaptureMTLPipelineLibraryFromID constructs a [CaptureMTLPipelineLibrary] from an objc.ID.
func CaptureMTLPipelineLibraryFromID(id objc.ID) CaptureMTLPipelineLibrary {
	return CaptureMTLPipelineLibrary{objectivec.Object{ID: id}}
}

// Ensure CaptureMTLPipelineLibrary implements ICaptureMTLPipelineLibrary.
var _ ICaptureMTLPipelineLibrary = CaptureMTLPipelineLibrary{}

// An interface definition for the [CaptureMTLPipelineLibrary] class.
//
// # Methods
//
//   - [ICaptureMTLPipelineLibrary.GetBaseObject]
//   - [ICaptureMTLPipelineLibrary.Device]
//   - [ICaptureMTLPipelineLibrary.DisableRunTimeCompilation]
//   - [ICaptureMTLPipelineLibrary.SetDisableRunTimeCompilation]
//   - [ICaptureMTLPipelineLibrary.FunctionCache]
//   - [ICaptureMTLPipelineLibrary.Label]
//   - [ICaptureMTLPipelineLibrary.SetLabel]
//   - [ICaptureMTLPipelineLibrary.MetallibPaths]
//   - [ICaptureMTLPipelineLibrary.NewComputePipelineDescriptorWithNameError]
//   - [ICaptureMTLPipelineLibrary.NewComputePipelineStateWithNameOptionsReflectionError]
//   - [ICaptureMTLPipelineLibrary.NewRenderPipelineDescriptorWithNameError]
//   - [ICaptureMTLPipelineLibrary.NewRenderPipelineStateWithNameOptionsReflectionError]
//   - [ICaptureMTLPipelineLibrary.OriginalObject]
//   - [ICaptureMTLPipelineLibrary.PipelineCache]
//   - [ICaptureMTLPipelineLibrary.PipelineNames]
//   - [ICaptureMTLPipelineLibrary.StreamReference]
//   - [ICaptureMTLPipelineLibrary.Touch]
//   - [ICaptureMTLPipelineLibrary.TraceContext]
//   - [ICaptureMTLPipelineLibrary.TraceStream]
//   - [ICaptureMTLPipelineLibrary.InitWithBaseObjectCaptureDevice]
//   - [ICaptureMTLPipelineLibrary.DebugDescription]
//   - [ICaptureMTLPipelineLibrary.Description]
//   - [ICaptureMTLPipelineLibrary.Hash]
//   - [ICaptureMTLPipelineLibrary.Superclass]
type ICaptureMTLPipelineLibrary interface {
	objectivec.IObject

	// Topic: Methods

	GetBaseObject() unsafe.Pointer
	Device() unsafe.Pointer
	DisableRunTimeCompilation() bool
	SetDisableRunTimeCompilation(value bool)
	FunctionCache() unsafe.Pointer
	Label() string
	SetLabel(value string)
	MetallibPaths() foundation.INSArray
	NewComputePipelineDescriptorWithNameError(name objectivec.IObject) (objectivec.IObject, error)
	NewComputePipelineStateWithNameOptionsReflectionError(name objectivec.IObject, options uint64, reflection *objc.ID) (objectivec.IObject, error)
	NewRenderPipelineDescriptorWithNameError(name objectivec.IObject) (objectivec.IObject, error)
	NewRenderPipelineStateWithNameOptionsReflectionError(name objectivec.IObject, options uint64, reflection *objc.ID) (objectivec.IObject, error)
	OriginalObject() objectivec.IObject
	PipelineCache() unsafe.Pointer
	PipelineNames() foundation.INSArray
	StreamReference() uint64
	Touch()
	TraceContext() GTTraceContextRef
	TraceStream() GTTraceStreamRef
	InitWithBaseObjectCaptureDevice(object objectivec.IObject, device objectivec.IObject) CaptureMTLPipelineLibrary
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (c CaptureMTLPipelineLibrary) Init() CaptureMTLPipelineLibrary {
	rv := objc.SendIfResponds[CaptureMTLPipelineLibrary](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c CaptureMTLPipelineLibrary) Autorelease() CaptureMTLPipelineLibrary {
	rv := objc.SendIfResponds[CaptureMTLPipelineLibrary](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewCaptureMTLPipelineLibrary creates a new CaptureMTLPipelineLibrary instance.
func NewCaptureMTLPipelineLibrary() CaptureMTLPipelineLibrary {
	class := getCaptureMTLPipelineLibraryClass()
	rv := objc.SendIfResponds[CaptureMTLPipelineLibrary](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewCaptureMTLPipelineLibraryWithBaseObjectCaptureDevice(object objectivec.IObject, device objectivec.IObject) CaptureMTLPipelineLibrary {
	instance := getCaptureMTLPipelineLibraryClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBaseObject:captureDevice:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return CaptureMTLPipelineLibrary{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBaseObject:captureDevice:"), object, device)
	return CaptureMTLPipelineLibraryFromID(rv)
}

func (c CaptureMTLPipelineLibrary) NewComputePipelineDescriptorWithNameError(name objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newComputePipelineDescriptorWithName:error:"), name, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (c CaptureMTLPipelineLibrary) NewComputePipelineStateWithNameOptionsReflectionError(name objectivec.IObject, options uint64, reflection *objc.ID) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newComputePipelineStateWithName:options:reflection:error:"), name, options, unsafe.Pointer(reflection), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (c CaptureMTLPipelineLibrary) NewRenderPipelineDescriptorWithNameError(name objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newRenderPipelineDescriptorWithName:error:"), name, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (c CaptureMTLPipelineLibrary) NewRenderPipelineStateWithNameOptionsReflectionError(name objectivec.IObject, options uint64, reflection *objc.ID) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newRenderPipelineStateWithName:options:reflection:error:"), name, options, unsafe.Pointer(reflection), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (c CaptureMTLPipelineLibrary) OriginalObject() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("originalObject"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLPipelineLibrary) Touch() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("touch"))
}
func (c CaptureMTLPipelineLibrary) InitWithBaseObjectCaptureDevice(object objectivec.IObject, device objectivec.IObject) CaptureMTLPipelineLibrary {
	rv := objc.SendIfResponds[CaptureMTLPipelineLibrary](c.ID, objc.Sel("initWithBaseObject:captureDevice:"), object, device)
	return rv
}

func (c CaptureMTLPipelineLibrary) GetBaseObject() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("baseObject"))
	return rv
}
func (c CaptureMTLPipelineLibrary) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLPipelineLibrary) Description() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLPipelineLibrary) Device() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("device"))
	return rv
}
func (c CaptureMTLPipelineLibrary) DisableRunTimeCompilation() bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("disableRunTimeCompilation"))
	return rv
}
func (c CaptureMTLPipelineLibrary) SetDisableRunTimeCompilation(value bool) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setDisableRunTimeCompilation:"), value)
}
func (c CaptureMTLPipelineLibrary) FunctionCache() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("functionCache"))
	return rv
}
func (c CaptureMTLPipelineLibrary) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("hash"))
	return rv
}
func (c CaptureMTLPipelineLibrary) Label() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("label"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLPipelineLibrary) SetLabel(value string) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setLabel:"), objc.String(value))
}
func (c CaptureMTLPipelineLibrary) MetallibPaths() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("metallibPaths"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (c CaptureMTLPipelineLibrary) PipelineCache() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("pipelineCache"))
	return rv
}
func (c CaptureMTLPipelineLibrary) PipelineNames() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("pipelineNames"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (c CaptureMTLPipelineLibrary) StreamReference() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("streamReference"))
	return rv
}
func (c CaptureMTLPipelineLibrary) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](c.ID, objc.Sel("superclass"))
	return rv
}
func (c CaptureMTLPipelineLibrary) TraceContext() GTTraceContextRef {
	rv := objc.SendIfResponds[GTTraceContextRef](c.ID, objc.Sel("traceContext"))
	return GTTraceContextRef(rv)
}
func (c CaptureMTLPipelineLibrary) TraceStream() GTTraceStreamRef {
	rv := objc.SendIfResponds[GTTraceStreamRef](c.ID, objc.Sel("traceStream"))
	return GTTraceStreamRef(rv)
}
