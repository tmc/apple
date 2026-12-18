// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTReplayFetchPostVertex] class.
var (
	_GTReplayFetchPostVertexClass     GTReplayFetchPostVertexClass
	_GTReplayFetchPostVertexClassOnce sync.Once
)

func getGTReplayFetchPostVertexClass() GTReplayFetchPostVertexClass {
	_GTReplayFetchPostVertexClassOnce.Do(func() {
		_GTReplayFetchPostVertexClass = GTReplayFetchPostVertexClass{class: objc.GetClass("GTReplayFetchPostVertex")}
	})
	return _GTReplayFetchPostVertexClass
}

// GetGTReplayFetchPostVertexClass returns the class object for GTReplayFetchPostVertex.
func GetGTReplayFetchPostVertexClass() GTReplayFetchPostVertexClass {
	return getGTReplayFetchPostVertexClass()
}

type GTReplayFetchPostVertexClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTReplayFetchPostVertexClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTReplayFetchPostVertexClass) Alloc() GTReplayFetchPostVertex {
	rv := objc.SendIfResponds[GTReplayFetchPostVertex](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTReplayFetchPostVertex.ObjectShaderThreadgroupBeginBounds]
//   - [GTReplayFetchPostVertex.SetObjectShaderThreadgroupBeginBounds]
//   - [GTReplayFetchPostVertex.ObjectShaderThreadgroupBoundsPresent]
//   - [GTReplayFetchPostVertex.SetObjectShaderThreadgroupBoundsPresent]
//   - [GTReplayFetchPostVertex.ObjectShaderThreadgroupEndBounds]
//   - [GTReplayFetchPostVertex.SetObjectShaderThreadgroupEndBounds]
type GTReplayFetchPostVertex struct {
	GTReplayRequest
}

// GTReplayFetchPostVertexFromID constructs a [GTReplayFetchPostVertex] from an objc.ID.
func GTReplayFetchPostVertexFromID(id objc.ID) GTReplayFetchPostVertex {
	return GTReplayFetchPostVertex{GTReplayRequest: GTReplayRequestFromID(id)}
}

// Ensure GTReplayFetchPostVertex implements IGTReplayFetchPostVertex.
var _ IGTReplayFetchPostVertex = GTReplayFetchPostVertex{}

// An interface definition for the [GTReplayFetchPostVertex] class.
//
// # Methods
//
//   - [IGTReplayFetchPostVertex.ObjectShaderThreadgroupBeginBounds]
//   - [IGTReplayFetchPostVertex.SetObjectShaderThreadgroupBeginBounds]
//   - [IGTReplayFetchPostVertex.ObjectShaderThreadgroupBoundsPresent]
//   - [IGTReplayFetchPostVertex.SetObjectShaderThreadgroupBoundsPresent]
//   - [IGTReplayFetchPostVertex.ObjectShaderThreadgroupEndBounds]
//   - [IGTReplayFetchPostVertex.SetObjectShaderThreadgroupEndBounds]
type IGTReplayFetchPostVertex interface {
	IGTReplayRequest

	// Topic: Methods

	ObjectShaderThreadgroupBeginBounds() GTPoint3D
	SetObjectShaderThreadgroupBeginBounds(value GTPoint3D)
	ObjectShaderThreadgroupBoundsPresent() bool
	SetObjectShaderThreadgroupBoundsPresent(value bool)
	ObjectShaderThreadgroupEndBounds() GTPoint3D
	SetObjectShaderThreadgroupEndBounds(value GTPoint3D)
}

// Init initializes the instance.
func (g GTReplayFetchPostVertex) Init() GTReplayFetchPostVertex {
	rv := objc.SendIfResponds[GTReplayFetchPostVertex](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTReplayFetchPostVertex) Autorelease() GTReplayFetchPostVertex {
	rv := objc.SendIfResponds[GTReplayFetchPostVertex](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTReplayFetchPostVertex creates a new GTReplayFetchPostVertex instance.
func NewGTReplayFetchPostVertex() GTReplayFetchPostVertex {
	class := getGTReplayFetchPostVertexClass()
	rv := objc.SendIfResponds[GTReplayFetchPostVertex](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTReplayFetchPostVertexNoRequestID() GTReplayFetchPostVertex {
	instance := getGTReplayFetchPostVertexClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initNoRequestID")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTReplayFetchPostVertex{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initNoRequestID"))
	return GTReplayFetchPostVertexFromID(rv)
}

func NewGTReplayFetchPostVertexWithCoder(coder objectivec.IObject) GTReplayFetchPostVertex {
	instance := getGTReplayFetchPostVertexClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTReplayFetchPostVertex{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTReplayFetchPostVertexFromID(rv)
}

func (g GTReplayFetchPostVertex) ObjectShaderThreadgroupBeginBounds() GTPoint3D {
	rv := objc.SendIfResponds[GTPoint3D](g.ID, objc.Sel("objectShaderThreadgroupBeginBounds"))
	return GTPoint3D(rv)
}
func (g GTReplayFetchPostVertex) SetObjectShaderThreadgroupBeginBounds(value GTPoint3D) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setObjectShaderThreadgroupBeginBounds:"), value)
}
func (g GTReplayFetchPostVertex) ObjectShaderThreadgroupBoundsPresent() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("objectShaderThreadgroupBoundsPresent"))
	return rv
}
func (g GTReplayFetchPostVertex) SetObjectShaderThreadgroupBoundsPresent(value bool) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setObjectShaderThreadgroupBoundsPresent:"), value)
}
func (g GTReplayFetchPostVertex) ObjectShaderThreadgroupEndBounds() GTPoint3D {
	rv := objc.SendIfResponds[GTPoint3D](g.ID, objc.Sel("objectShaderThreadgroupEndBounds"))
	return GTPoint3D(rv)
}
func (g GTReplayFetchPostVertex) SetObjectShaderThreadgroupEndBounds(value GTPoint3D) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setObjectShaderThreadgroupEndBounds:"), value)
}
