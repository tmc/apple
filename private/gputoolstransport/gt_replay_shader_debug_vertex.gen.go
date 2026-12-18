// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTReplayShaderDebugVertex] class.
var (
	_GTReplayShaderDebugVertexClass     GTReplayShaderDebugVertexClass
	_GTReplayShaderDebugVertexClassOnce sync.Once
)

func getGTReplayShaderDebugVertexClass() GTReplayShaderDebugVertexClass {
	_GTReplayShaderDebugVertexClassOnce.Do(func() {
		_GTReplayShaderDebugVertexClass = GTReplayShaderDebugVertexClass{class: objc.GetClass("GTReplayShaderDebugVertex")}
	})
	return _GTReplayShaderDebugVertexClass
}

// GetGTReplayShaderDebugVertexClass returns the class object for GTReplayShaderDebugVertex.
func GetGTReplayShaderDebugVertexClass() GTReplayShaderDebugVertexClass {
	return getGTReplayShaderDebugVertexClass()
}

type GTReplayShaderDebugVertexClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTReplayShaderDebugVertexClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTReplayShaderDebugVertexClass) Alloc() GTReplayShaderDebugVertex {
	rv := objc.SendIfResponds[GTReplayShaderDebugVertex](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTReplayShaderDebugVertex.AmplificationID]
//   - [GTReplayShaderDebugVertex.SetAmplificationID]
//   - [GTReplayShaderDebugVertex.InstanceID]
//   - [GTReplayShaderDebugVertex.SetInstanceID]
//   - [GTReplayShaderDebugVertex.VertexIDs]
//   - [GTReplayShaderDebugVertex.SetVertexIDs]
type GTReplayShaderDebugVertex struct {
	GTReplayShaderDebugRequest
}

// GTReplayShaderDebugVertexFromID constructs a [GTReplayShaderDebugVertex] from an objc.ID.
func GTReplayShaderDebugVertexFromID(id objc.ID) GTReplayShaderDebugVertex {
	return GTReplayShaderDebugVertex{GTReplayShaderDebugRequest: GTReplayShaderDebugRequestFromID(id)}
}

// Ensure GTReplayShaderDebugVertex implements IGTReplayShaderDebugVertex.
var _ IGTReplayShaderDebugVertex = GTReplayShaderDebugVertex{}

// An interface definition for the [GTReplayShaderDebugVertex] class.
//
// # Methods
//
//   - [IGTReplayShaderDebugVertex.AmplificationID]
//   - [IGTReplayShaderDebugVertex.SetAmplificationID]
//   - [IGTReplayShaderDebugVertex.InstanceID]
//   - [IGTReplayShaderDebugVertex.SetInstanceID]
//   - [IGTReplayShaderDebugVertex.VertexIDs]
//   - [IGTReplayShaderDebugVertex.SetVertexIDs]
type IGTReplayShaderDebugVertex interface {
	IGTReplayShaderDebugRequest

	// Topic: Methods

	AmplificationID() uint32
	SetAmplificationID(value uint32)
	InstanceID() uint32
	SetInstanceID(value uint32)
	VertexIDs() foundation.INSArray
	SetVertexIDs(value foundation.INSArray)
}

// Init initializes the instance.
func (g GTReplayShaderDebugVertex) Init() GTReplayShaderDebugVertex {
	rv := objc.SendIfResponds[GTReplayShaderDebugVertex](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTReplayShaderDebugVertex) Autorelease() GTReplayShaderDebugVertex {
	rv := objc.SendIfResponds[GTReplayShaderDebugVertex](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTReplayShaderDebugVertex creates a new GTReplayShaderDebugVertex instance.
func NewGTReplayShaderDebugVertex() GTReplayShaderDebugVertex {
	class := getGTReplayShaderDebugVertexClass()
	rv := objc.SendIfResponds[GTReplayShaderDebugVertex](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTReplayShaderDebugVertexNoRequestID() GTReplayShaderDebugVertex {
	instance := getGTReplayShaderDebugVertexClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initNoRequestID")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTReplayShaderDebugVertex{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initNoRequestID"))
	return GTReplayShaderDebugVertexFromID(rv)
}

func NewGTReplayShaderDebugVertexWithCoder(coder objectivec.IObject) GTReplayShaderDebugVertex {
	instance := getGTReplayShaderDebugVertexClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTReplayShaderDebugVertex{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTReplayShaderDebugVertexFromID(rv)
}

func (g GTReplayShaderDebugVertex) AmplificationID() uint32 {
	rv := objc.SendIfResponds[uint32](g.ID, objc.Sel("amplificationID"))
	return rv
}
func (g GTReplayShaderDebugVertex) SetAmplificationID(value uint32) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setAmplificationID:"), value)
}
func (g GTReplayShaderDebugVertex) InstanceID() uint32 {
	rv := objc.SendIfResponds[uint32](g.ID, objc.Sel("instanceID"))
	return rv
}
func (g GTReplayShaderDebugVertex) SetInstanceID(value uint32) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setInstanceID:"), value)
}
func (g GTReplayShaderDebugVertex) VertexIDs() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("vertexIDs"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (g GTReplayShaderDebugVertex) SetVertexIDs(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setVertexIDs:"), value)
}
