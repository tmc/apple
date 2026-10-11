// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTReplayShaderDebugMesh] class.
var (
	_GTReplayShaderDebugMeshClass     GTReplayShaderDebugMeshClass
	_GTReplayShaderDebugMeshClassOnce sync.Once
)

func getGTReplayShaderDebugMeshClass() GTReplayShaderDebugMeshClass {
	_GTReplayShaderDebugMeshClassOnce.Do(func() {
		_GTReplayShaderDebugMeshClass = GTReplayShaderDebugMeshClass{class: objc.GetClass("GTReplayShaderDebugMesh")}
	})
	return _GTReplayShaderDebugMeshClass
}

// GetGTReplayShaderDebugMeshClass returns the class object for GTReplayShaderDebugMesh.
func GetGTReplayShaderDebugMeshClass() GTReplayShaderDebugMeshClass {
	return getGTReplayShaderDebugMeshClass()
}

type GTReplayShaderDebugMeshClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTReplayShaderDebugMeshClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTReplayShaderDebugMeshClass) Alloc() GTReplayShaderDebugMesh {
	rv := objc.SendIfResponds[GTReplayShaderDebugMesh](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTReplayShaderDebugMesh.MinThreadPositionInGrid]
//   - [GTReplayShaderDebugMesh.SetMinThreadPositionInGrid]
//   - [GTReplayShaderDebugMesh.MaxThreadPositionInGrid]
//   - [GTReplayShaderDebugMesh.SetMaxThreadPositionInGrid]
//   - [GTReplayShaderDebugMesh.ObjectThreadgroupPositionInGrid]
//   - [GTReplayShaderDebugMesh.SetObjectThreadgroupPositionInGrid]
//   - [GTReplayShaderDebugMesh.AmplificationID]
//   - [GTReplayShaderDebugMesh.SetAmplificationID]
type GTReplayShaderDebugMesh struct {
	GTReplayShaderDebugRequest
}

// GTReplayShaderDebugMeshFromID constructs a [GTReplayShaderDebugMesh] from an objc.ID.
func GTReplayShaderDebugMeshFromID(id objc.ID) GTReplayShaderDebugMesh {
	return GTReplayShaderDebugMesh{GTReplayShaderDebugRequest: GTReplayShaderDebugRequestFromID(id)}
}

// Ensure GTReplayShaderDebugMesh implements IGTReplayShaderDebugMesh.
var _ IGTReplayShaderDebugMesh = GTReplayShaderDebugMesh{}

// An interface definition for the [GTReplayShaderDebugMesh] class.
//
// # Methods
//
//   - [IGTReplayShaderDebugMesh.MinThreadPositionInGrid]
//   - [IGTReplayShaderDebugMesh.SetMinThreadPositionInGrid]
//   - [IGTReplayShaderDebugMesh.MaxThreadPositionInGrid]
//   - [IGTReplayShaderDebugMesh.SetMaxThreadPositionInGrid]
//   - [IGTReplayShaderDebugMesh.ObjectThreadgroupPositionInGrid]
//   - [IGTReplayShaderDebugMesh.SetObjectThreadgroupPositionInGrid]
//   - [IGTReplayShaderDebugMesh.AmplificationID]
//   - [IGTReplayShaderDebugMesh.SetAmplificationID]
type IGTReplayShaderDebugMesh interface {
	IGTReplayShaderDebugRequest

	// Topic: Methods

	MinThreadPositionInGrid() unsafe.Pointer
	SetMinThreadPositionInGrid(value unsafe.Pointer)
	MaxThreadPositionInGrid() unsafe.Pointer
	SetMaxThreadPositionInGrid(value unsafe.Pointer)
	ObjectThreadgroupPositionInGrid() unsafe.Pointer
	SetObjectThreadgroupPositionInGrid(value unsafe.Pointer)
	AmplificationID() uint32
	SetAmplificationID(value uint32)
}

// Init initializes the instance.
func (g GTReplayShaderDebugMesh) Init() GTReplayShaderDebugMesh {
	rv := objc.SendIfResponds[GTReplayShaderDebugMesh](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTReplayShaderDebugMesh) Autorelease() GTReplayShaderDebugMesh {
	rv := objc.SendIfResponds[GTReplayShaderDebugMesh](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTReplayShaderDebugMesh creates a new GTReplayShaderDebugMesh instance.
func NewGTReplayShaderDebugMesh() GTReplayShaderDebugMesh {
	class := getGTReplayShaderDebugMeshClass()
	rv := objc.SendIfResponds[GTReplayShaderDebugMesh](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTReplayShaderDebugMeshNoRequestID() GTReplayShaderDebugMesh {
	instance := getGTReplayShaderDebugMeshClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initNoRequestID"))
	return GTReplayShaderDebugMeshFromID(rv)
}

func NewGTReplayShaderDebugMeshWithCoder(coder objectivec.IObject) GTReplayShaderDebugMesh {
	instance := getGTReplayShaderDebugMeshClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTReplayShaderDebugMeshFromID(rv)
}

func (g GTReplayShaderDebugMesh) MinThreadPositionInGrid() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("minThreadPositionInGrid"))
	return rv
}
func (g GTReplayShaderDebugMesh) SetMinThreadPositionInGrid(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setMinThreadPositionInGrid:"), value)
}
func (g GTReplayShaderDebugMesh) MaxThreadPositionInGrid() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("maxThreadPositionInGrid"))
	return rv
}
func (g GTReplayShaderDebugMesh) SetMaxThreadPositionInGrid(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setMaxThreadPositionInGrid:"), value)
}
func (g GTReplayShaderDebugMesh) ObjectThreadgroupPositionInGrid() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("objectThreadgroupPositionInGrid"))
	return rv
}
func (g GTReplayShaderDebugMesh) SetObjectThreadgroupPositionInGrid(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setObjectThreadgroupPositionInGrid:"), value)
}
func (g GTReplayShaderDebugMesh) AmplificationID() uint32 {
	rv := objc.SendIfResponds[uint32](g.ID, objc.Sel("amplificationID"))
	return rv
}
func (g GTReplayShaderDebugMesh) SetAmplificationID(value uint32) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setAmplificationID:"), value)
}
