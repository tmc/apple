// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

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
//   - [GTReplayShaderDebugMesh.AmplificationID]
//   - [GTReplayShaderDebugMesh.SetAmplificationID]
//   - [GTReplayShaderDebugMesh.MaxThreadPositionInGrid]
//   - [GTReplayShaderDebugMesh.SetMaxThreadPositionInGrid]
//   - [GTReplayShaderDebugMesh.MinThreadPositionInGrid]
//   - [GTReplayShaderDebugMesh.SetMinThreadPositionInGrid]
//   - [GTReplayShaderDebugMesh.ObjectThreadgroupPositionInGrid]
//   - [GTReplayShaderDebugMesh.SetObjectThreadgroupPositionInGrid]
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
//   - [IGTReplayShaderDebugMesh.AmplificationID]
//   - [IGTReplayShaderDebugMesh.SetAmplificationID]
//   - [IGTReplayShaderDebugMesh.MaxThreadPositionInGrid]
//   - [IGTReplayShaderDebugMesh.SetMaxThreadPositionInGrid]
//   - [IGTReplayShaderDebugMesh.MinThreadPositionInGrid]
//   - [IGTReplayShaderDebugMesh.SetMinThreadPositionInGrid]
//   - [IGTReplayShaderDebugMesh.ObjectThreadgroupPositionInGrid]
//   - [IGTReplayShaderDebugMesh.SetObjectThreadgroupPositionInGrid]
type IGTReplayShaderDebugMesh interface {
	IGTReplayShaderDebugRequest

	// Topic: Methods

	AmplificationID() uint32
	SetAmplificationID(value uint32)
	MaxThreadPositionInGrid() GTPoint3D
	SetMaxThreadPositionInGrid(value GTPoint3D)
	MinThreadPositionInGrid() GTPoint3D
	SetMinThreadPositionInGrid(value GTPoint3D)
	ObjectThreadgroupPositionInGrid() GTPoint3D
	SetObjectThreadgroupPositionInGrid(value GTPoint3D)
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
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initNoRequestID")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTReplayShaderDebugMesh{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initNoRequestID"))
	return GTReplayShaderDebugMeshFromID(rv)
}

func NewGTReplayShaderDebugMeshWithCoder(coder objectivec.IObject) GTReplayShaderDebugMesh {
	instance := getGTReplayShaderDebugMeshClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTReplayShaderDebugMesh{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTReplayShaderDebugMeshFromID(rv)
}

func (g GTReplayShaderDebugMesh) AmplificationID() uint32 {
	rv := objc.SendIfResponds[uint32](g.ID, objc.Sel("amplificationID"))
	return rv
}
func (g GTReplayShaderDebugMesh) SetAmplificationID(value uint32) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setAmplificationID:"), value)
}
func (g GTReplayShaderDebugMesh) MaxThreadPositionInGrid() GTPoint3D {
	rv := objc.SendIfResponds[GTPoint3D](g.ID, objc.Sel("maxThreadPositionInGrid"))
	return GTPoint3D(rv)
}
func (g GTReplayShaderDebugMesh) SetMaxThreadPositionInGrid(value GTPoint3D) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setMaxThreadPositionInGrid:"), value)
}
func (g GTReplayShaderDebugMesh) MinThreadPositionInGrid() GTPoint3D {
	rv := objc.SendIfResponds[GTPoint3D](g.ID, objc.Sel("minThreadPositionInGrid"))
	return GTPoint3D(rv)
}
func (g GTReplayShaderDebugMesh) SetMinThreadPositionInGrid(value GTPoint3D) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setMinThreadPositionInGrid:"), value)
}
func (g GTReplayShaderDebugMesh) ObjectThreadgroupPositionInGrid() GTPoint3D {
	rv := objc.SendIfResponds[GTPoint3D](g.ID, objc.Sel("objectThreadgroupPositionInGrid"))
	return GTPoint3D(rv)
}
func (g GTReplayShaderDebugMesh) SetObjectThreadgroupPositionInGrid(value GTPoint3D) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setObjectThreadgroupPositionInGrid:"), value)
}
