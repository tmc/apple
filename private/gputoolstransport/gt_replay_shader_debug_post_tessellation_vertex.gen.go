// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTReplayShaderDebugPostTessellationVertex] class.
var (
	_GTReplayShaderDebugPostTessellationVertexClass     GTReplayShaderDebugPostTessellationVertexClass
	_GTReplayShaderDebugPostTessellationVertexClassOnce sync.Once
)

func getGTReplayShaderDebugPostTessellationVertexClass() GTReplayShaderDebugPostTessellationVertexClass {
	_GTReplayShaderDebugPostTessellationVertexClassOnce.Do(func() {
		_GTReplayShaderDebugPostTessellationVertexClass = GTReplayShaderDebugPostTessellationVertexClass{class: objc.GetClass("GTReplayShaderDebugPostTessellationVertex")}
	})
	return _GTReplayShaderDebugPostTessellationVertexClass
}

// GetGTReplayShaderDebugPostTessellationVertexClass returns the class object for GTReplayShaderDebugPostTessellationVertex.
func GetGTReplayShaderDebugPostTessellationVertexClass() GTReplayShaderDebugPostTessellationVertexClass {
	return getGTReplayShaderDebugPostTessellationVertexClass()
}

type GTReplayShaderDebugPostTessellationVertexClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTReplayShaderDebugPostTessellationVertexClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTReplayShaderDebugPostTessellationVertexClass) Alloc() GTReplayShaderDebugPostTessellationVertex {
	rv := objc.SendIfResponds[GTReplayShaderDebugPostTessellationVertex](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTReplayShaderDebugPostTessellationVertex.AmplificationID]
//   - [GTReplayShaderDebugPostTessellationVertex.SetAmplificationID]
//   - [GTReplayShaderDebugPostTessellationVertex.InstanceID]
//   - [GTReplayShaderDebugPostTessellationVertex.SetInstanceID]
//   - [GTReplayShaderDebugPostTessellationVertex.PatchIDs]
//   - [GTReplayShaderDebugPostTessellationVertex.SetPatchIDs]
type GTReplayShaderDebugPostTessellationVertex struct {
	GTReplayShaderDebugRequest
}

// GTReplayShaderDebugPostTessellationVertexFromID constructs a [GTReplayShaderDebugPostTessellationVertex] from an objc.ID.
func GTReplayShaderDebugPostTessellationVertexFromID(id objc.ID) GTReplayShaderDebugPostTessellationVertex {
	return GTReplayShaderDebugPostTessellationVertex{GTReplayShaderDebugRequest: GTReplayShaderDebugRequestFromID(id)}
}

// Ensure GTReplayShaderDebugPostTessellationVertex implements IGTReplayShaderDebugPostTessellationVertex.
var _ IGTReplayShaderDebugPostTessellationVertex = GTReplayShaderDebugPostTessellationVertex{}

// An interface definition for the [GTReplayShaderDebugPostTessellationVertex] class.
//
// # Methods
//
//   - [IGTReplayShaderDebugPostTessellationVertex.AmplificationID]
//   - [IGTReplayShaderDebugPostTessellationVertex.SetAmplificationID]
//   - [IGTReplayShaderDebugPostTessellationVertex.InstanceID]
//   - [IGTReplayShaderDebugPostTessellationVertex.SetInstanceID]
//   - [IGTReplayShaderDebugPostTessellationVertex.PatchIDs]
//   - [IGTReplayShaderDebugPostTessellationVertex.SetPatchIDs]
type IGTReplayShaderDebugPostTessellationVertex interface {
	IGTReplayShaderDebugRequest

	// Topic: Methods

	AmplificationID() uint32
	SetAmplificationID(value uint32)
	InstanceID() uint32
	SetInstanceID(value uint32)
	PatchIDs() foundation.INSArray
	SetPatchIDs(value foundation.INSArray)
}

// Init initializes the instance.
func (g GTReplayShaderDebugPostTessellationVertex) Init() GTReplayShaderDebugPostTessellationVertex {
	rv := objc.SendIfResponds[GTReplayShaderDebugPostTessellationVertex](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTReplayShaderDebugPostTessellationVertex) Autorelease() GTReplayShaderDebugPostTessellationVertex {
	rv := objc.SendIfResponds[GTReplayShaderDebugPostTessellationVertex](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTReplayShaderDebugPostTessellationVertex creates a new GTReplayShaderDebugPostTessellationVertex instance.
func NewGTReplayShaderDebugPostTessellationVertex() GTReplayShaderDebugPostTessellationVertex {
	class := getGTReplayShaderDebugPostTessellationVertexClass()
	rv := objc.SendIfResponds[GTReplayShaderDebugPostTessellationVertex](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTReplayShaderDebugPostTessellationVertexNoRequestID() GTReplayShaderDebugPostTessellationVertex {
	instance := getGTReplayShaderDebugPostTessellationVertexClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initNoRequestID")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTReplayShaderDebugPostTessellationVertex{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initNoRequestID"))
	return GTReplayShaderDebugPostTessellationVertexFromID(rv)
}

func NewGTReplayShaderDebugPostTessellationVertexWithCoder(coder objectivec.IObject) GTReplayShaderDebugPostTessellationVertex {
	instance := getGTReplayShaderDebugPostTessellationVertexClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTReplayShaderDebugPostTessellationVertex{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTReplayShaderDebugPostTessellationVertexFromID(rv)
}

func (g GTReplayShaderDebugPostTessellationVertex) AmplificationID() uint32 {
	rv := objc.SendIfResponds[uint32](g.ID, objc.Sel("amplificationID"))
	return rv
}
func (g GTReplayShaderDebugPostTessellationVertex) SetAmplificationID(value uint32) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setAmplificationID:"), value)
}
func (g GTReplayShaderDebugPostTessellationVertex) InstanceID() uint32 {
	rv := objc.SendIfResponds[uint32](g.ID, objc.Sel("instanceID"))
	return rv
}
func (g GTReplayShaderDebugPostTessellationVertex) SetInstanceID(value uint32) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setInstanceID:"), value)
}
func (g GTReplayShaderDebugPostTessellationVertex) PatchIDs() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("patchIDs"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (g GTReplayShaderDebugPostTessellationVertex) SetPatchIDs(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setPatchIDs:"), value)
}
