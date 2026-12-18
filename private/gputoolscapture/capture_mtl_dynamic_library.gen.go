// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"errors"
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [CaptureMTLDynamicLibrary] class.
var (
	_CaptureMTLDynamicLibraryClass     CaptureMTLDynamicLibraryClass
	_CaptureMTLDynamicLibraryClassOnce sync.Once
)

func getCaptureMTLDynamicLibraryClass() CaptureMTLDynamicLibraryClass {
	_CaptureMTLDynamicLibraryClassOnce.Do(func() {
		_CaptureMTLDynamicLibraryClass = CaptureMTLDynamicLibraryClass{class: objc.GetClass("CaptureMTLDynamicLibrary")}
	})
	return _CaptureMTLDynamicLibraryClass
}

// GetCaptureMTLDynamicLibraryClass returns the class object for CaptureMTLDynamicLibrary.
func GetCaptureMTLDynamicLibraryClass() CaptureMTLDynamicLibraryClass {
	return getCaptureMTLDynamicLibraryClass()
}

type CaptureMTLDynamicLibraryClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc CaptureMTLDynamicLibraryClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc CaptureMTLDynamicLibraryClass) Alloc() CaptureMTLDynamicLibrary {
	rv := objc.SendIfResponds[CaptureMTLDynamicLibrary](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [CaptureMTLDynamicLibrary.GetBaseObject]
//   - [CaptureMTLDynamicLibrary.BinaryData]
//   - [CaptureMTLDynamicLibrary.Device]
//   - [CaptureMTLDynamicLibrary.FormattedDescription]
//   - [CaptureMTLDynamicLibrary.GlobalConstantsBase]
//   - [CaptureMTLDynamicLibrary.GlobalConstantsSize]
//   - [CaptureMTLDynamicLibrary.Label]
//   - [CaptureMTLDynamicLibrary.SetLabel]
//   - [CaptureMTLDynamicLibrary.LibraryPath]
//   - [CaptureMTLDynamicLibrary.OriginalObject]
//   - [CaptureMTLDynamicLibrary.Relocations]
//   - [CaptureMTLDynamicLibrary.SetRelocations]
//   - [CaptureMTLDynamicLibrary.SerializeToURLError]
//   - [CaptureMTLDynamicLibrary.SerializeToURLOptionsError]
//   - [CaptureMTLDynamicLibrary.ShaderValidationEnabled]
//   - [CaptureMTLDynamicLibrary.StreamReference]
//   - [CaptureMTLDynamicLibrary.Touch]
//   - [CaptureMTLDynamicLibrary.TraceContext]
//   - [CaptureMTLDynamicLibrary.TraceStream]
//   - [CaptureMTLDynamicLibrary.InitWithBaseObjectCaptureCompiler]
//   - [CaptureMTLDynamicLibrary.InitWithBaseObjectCaptureCompilerCaptureLibrary]
//   - [CaptureMTLDynamicLibrary.InitWithBaseObjectCaptureDevice]
//   - [CaptureMTLDynamicLibrary.InitWithBaseObjectCaptureDeviceCaptureLibrary]
//   - [CaptureMTLDynamicLibrary.DebugDescription]
//   - [CaptureMTLDynamicLibrary.Description]
//   - [CaptureMTLDynamicLibrary.Hash]
//   - [CaptureMTLDynamicLibrary.Superclass]
type CaptureMTLDynamicLibrary struct {
	objectivec.Object
}

// CaptureMTLDynamicLibraryFromID constructs a [CaptureMTLDynamicLibrary] from an objc.ID.
func CaptureMTLDynamicLibraryFromID(id objc.ID) CaptureMTLDynamicLibrary {
	return CaptureMTLDynamicLibrary{objectivec.Object{ID: id}}
}

// Ensure CaptureMTLDynamicLibrary implements ICaptureMTLDynamicLibrary.
var _ ICaptureMTLDynamicLibrary = CaptureMTLDynamicLibrary{}

// An interface definition for the [CaptureMTLDynamicLibrary] class.
//
// # Methods
//
//   - [ICaptureMTLDynamicLibrary.GetBaseObject]
//   - [ICaptureMTLDynamicLibrary.BinaryData]
//   - [ICaptureMTLDynamicLibrary.Device]
//   - [ICaptureMTLDynamicLibrary.FormattedDescription]
//   - [ICaptureMTLDynamicLibrary.GlobalConstantsBase]
//   - [ICaptureMTLDynamicLibrary.GlobalConstantsSize]
//   - [ICaptureMTLDynamicLibrary.Label]
//   - [ICaptureMTLDynamicLibrary.SetLabel]
//   - [ICaptureMTLDynamicLibrary.LibraryPath]
//   - [ICaptureMTLDynamicLibrary.OriginalObject]
//   - [ICaptureMTLDynamicLibrary.Relocations]
//   - [ICaptureMTLDynamicLibrary.SetRelocations]
//   - [ICaptureMTLDynamicLibrary.SerializeToURLError]
//   - [ICaptureMTLDynamicLibrary.SerializeToURLOptionsError]
//   - [ICaptureMTLDynamicLibrary.ShaderValidationEnabled]
//   - [ICaptureMTLDynamicLibrary.StreamReference]
//   - [ICaptureMTLDynamicLibrary.Touch]
//   - [ICaptureMTLDynamicLibrary.TraceContext]
//   - [ICaptureMTLDynamicLibrary.TraceStream]
//   - [ICaptureMTLDynamicLibrary.InitWithBaseObjectCaptureCompiler]
//   - [ICaptureMTLDynamicLibrary.InitWithBaseObjectCaptureCompilerCaptureLibrary]
//   - [ICaptureMTLDynamicLibrary.InitWithBaseObjectCaptureDevice]
//   - [ICaptureMTLDynamicLibrary.InitWithBaseObjectCaptureDeviceCaptureLibrary]
//   - [ICaptureMTLDynamicLibrary.DebugDescription]
//   - [ICaptureMTLDynamicLibrary.Description]
//   - [ICaptureMTLDynamicLibrary.Hash]
//   - [ICaptureMTLDynamicLibrary.Superclass]
type ICaptureMTLDynamicLibrary interface {
	objectivec.IObject

	// Topic: Methods

	GetBaseObject() unsafe.Pointer
	BinaryData() objectivec.Object
	Device() unsafe.Pointer
	FormattedDescription(description uint64) objectivec.IObject
	GlobalConstantsBase() uint64
	GlobalConstantsSize() uint64
	Label() string
	SetLabel(value string)
	LibraryPath() string
	OriginalObject() objectivec.IObject
	Relocations() foundation.INSArray
	SetRelocations(value foundation.INSArray)
	SerializeToURLError(url foundation.NSURL) (bool, error)
	SerializeToURLOptionsError(url foundation.NSURL, options uint64) (bool, error)
	ShaderValidationEnabled() bool
	StreamReference() uint64
	Touch()
	TraceContext() GTTraceContextRef
	TraceStream() GTTraceStreamRef
	InitWithBaseObjectCaptureCompiler(object objectivec.IObject, compiler objectivec.IObject) CaptureMTLDynamicLibrary
	InitWithBaseObjectCaptureCompilerCaptureLibrary(object objectivec.IObject, compiler objectivec.IObject, library objectivec.IObject) CaptureMTLDynamicLibrary
	InitWithBaseObjectCaptureDevice(object objectivec.IObject, device objectivec.IObject) CaptureMTLDynamicLibrary
	InitWithBaseObjectCaptureDeviceCaptureLibrary(object objectivec.IObject, device objectivec.IObject, library objectivec.IObject) CaptureMTLDynamicLibrary
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (c CaptureMTLDynamicLibrary) Init() CaptureMTLDynamicLibrary {
	rv := objc.SendIfResponds[CaptureMTLDynamicLibrary](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c CaptureMTLDynamicLibrary) Autorelease() CaptureMTLDynamicLibrary {
	rv := objc.SendIfResponds[CaptureMTLDynamicLibrary](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewCaptureMTLDynamicLibrary creates a new CaptureMTLDynamicLibrary instance.
func NewCaptureMTLDynamicLibrary() CaptureMTLDynamicLibrary {
	class := getCaptureMTLDynamicLibraryClass()
	rv := objc.SendIfResponds[CaptureMTLDynamicLibrary](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewCaptureMTLDynamicLibraryWithBaseObjectCaptureCompiler(object objectivec.IObject, compiler objectivec.IObject) CaptureMTLDynamicLibrary {
	instance := getCaptureMTLDynamicLibraryClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBaseObject:captureCompiler:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return CaptureMTLDynamicLibrary{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBaseObject:captureCompiler:"), object, compiler)
	return CaptureMTLDynamicLibraryFromID(rv)
}

func NewCaptureMTLDynamicLibraryWithBaseObjectCaptureCompilerCaptureLibrary(object objectivec.IObject, compiler objectivec.IObject, library objectivec.IObject) CaptureMTLDynamicLibrary {
	instance := getCaptureMTLDynamicLibraryClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBaseObject:captureCompiler:captureLibrary:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return CaptureMTLDynamicLibrary{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBaseObject:captureCompiler:captureLibrary:"), object, compiler, library)
	return CaptureMTLDynamicLibraryFromID(rv)
}

func NewCaptureMTLDynamicLibraryWithBaseObjectCaptureDevice(object objectivec.IObject, device objectivec.IObject) CaptureMTLDynamicLibrary {
	instance := getCaptureMTLDynamicLibraryClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBaseObject:captureDevice:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return CaptureMTLDynamicLibrary{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBaseObject:captureDevice:"), object, device)
	return CaptureMTLDynamicLibraryFromID(rv)
}

func NewCaptureMTLDynamicLibraryWithBaseObjectCaptureDeviceCaptureLibrary(object objectivec.IObject, device objectivec.IObject, library objectivec.IObject) CaptureMTLDynamicLibrary {
	instance := getCaptureMTLDynamicLibraryClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBaseObject:captureDevice:captureLibrary:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return CaptureMTLDynamicLibrary{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBaseObject:captureDevice:captureLibrary:"), object, device, library)
	return CaptureMTLDynamicLibraryFromID(rv)
}

func (c CaptureMTLDynamicLibrary) FormattedDescription(description uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("formattedDescription:"), description)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLDynamicLibrary) OriginalObject() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("originalObject"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLDynamicLibrary) SerializeToURLError(url foundation.NSURL) (bool, error) {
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
func (c CaptureMTLDynamicLibrary) SerializeToURLOptionsError(url foundation.NSURL, options uint64) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("serializeToURL:options:error:"), url, options, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("serializeToURL:options:error: returned NO with nil NSError")
	}
	return rv, nil

}
func (c CaptureMTLDynamicLibrary) Touch() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("touch"))
}
func (c CaptureMTLDynamicLibrary) InitWithBaseObjectCaptureCompiler(object objectivec.IObject, compiler objectivec.IObject) CaptureMTLDynamicLibrary {
	rv := objc.SendIfResponds[CaptureMTLDynamicLibrary](c.ID, objc.Sel("initWithBaseObject:captureCompiler:"), object, compiler)
	return rv
}
func (c CaptureMTLDynamicLibrary) InitWithBaseObjectCaptureCompilerCaptureLibrary(object objectivec.IObject, compiler objectivec.IObject, library objectivec.IObject) CaptureMTLDynamicLibrary {
	rv := objc.SendIfResponds[CaptureMTLDynamicLibrary](c.ID, objc.Sel("initWithBaseObject:captureCompiler:captureLibrary:"), object, compiler, library)
	return rv
}
func (c CaptureMTLDynamicLibrary) InitWithBaseObjectCaptureDevice(object objectivec.IObject, device objectivec.IObject) CaptureMTLDynamicLibrary {
	rv := objc.SendIfResponds[CaptureMTLDynamicLibrary](c.ID, objc.Sel("initWithBaseObject:captureDevice:"), object, device)
	return rv
}
func (c CaptureMTLDynamicLibrary) InitWithBaseObjectCaptureDeviceCaptureLibrary(object objectivec.IObject, device objectivec.IObject, library objectivec.IObject) CaptureMTLDynamicLibrary {
	rv := objc.SendIfResponds[CaptureMTLDynamicLibrary](c.ID, objc.Sel("initWithBaseObject:captureDevice:captureLibrary:"), object, device, library)
	return rv
}

func (c CaptureMTLDynamicLibrary) GetBaseObject() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("baseObject"))
	return rv
}
func (c CaptureMTLDynamicLibrary) BinaryData() objectivec.Object {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("binaryData"))
	return objectivec.ObjectFromID(objc.ID(rv))
}
func (c CaptureMTLDynamicLibrary) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLDynamicLibrary) Description() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLDynamicLibrary) Device() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("device"))
	return rv
}
func (c CaptureMTLDynamicLibrary) GlobalConstantsBase() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("globalConstantsBase"))
	return rv
}
func (c CaptureMTLDynamicLibrary) GlobalConstantsSize() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("globalConstantsSize"))
	return rv
}
func (c CaptureMTLDynamicLibrary) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("hash"))
	return rv
}
func (c CaptureMTLDynamicLibrary) Label() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("label"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLDynamicLibrary) SetLabel(value string) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setLabel:"), objc.String(value))
}
func (c CaptureMTLDynamicLibrary) LibraryPath() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("libraryPath"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLDynamicLibrary) Relocations() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("relocations"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (c CaptureMTLDynamicLibrary) SetRelocations(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setRelocations:"), value)
}
func (c CaptureMTLDynamicLibrary) ShaderValidationEnabled() bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("shaderValidationEnabled"))
	return rv
}
func (c CaptureMTLDynamicLibrary) StreamReference() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("streamReference"))
	return rv
}
func (c CaptureMTLDynamicLibrary) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](c.ID, objc.Sel("superclass"))
	return rv
}
func (c CaptureMTLDynamicLibrary) TraceContext() GTTraceContextRef {
	rv := objc.SendIfResponds[GTTraceContextRef](c.ID, objc.Sel("traceContext"))
	return GTTraceContextRef(rv)
}
func (c CaptureMTLDynamicLibrary) TraceStream() GTTraceStreamRef {
	rv := objc.SendIfResponds[GTTraceStreamRef](c.ID, objc.Sel("traceStream"))
	return GTTraceStreamRef(rv)
}
