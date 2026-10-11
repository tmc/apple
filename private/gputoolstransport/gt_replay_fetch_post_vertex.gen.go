// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"
	"unsafe"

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
//   - [GTReplayFetchPostVertex.DispatchUID]
//   - [GTReplayFetchPostVertex.SetDispatchUID]
//   - [GTReplayFetchPostVertex.ObjectShaderThreadgroupBoundsPresent]
//   - [GTReplayFetchPostVertex.SetObjectShaderThreadgroupBoundsPresent]
//   - [GTReplayFetchPostVertex.ObjectShaderThreadgroupBeginBounds]
//   - [GTReplayFetchPostVertex.SetObjectShaderThreadgroupBeginBounds]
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
//   - [IGTReplayFetchPostVertex.DispatchUID]
//   - [IGTReplayFetchPostVertex.SetDispatchUID]
//   - [IGTReplayFetchPostVertex.ObjectShaderThreadgroupBoundsPresent]
//   - [IGTReplayFetchPostVertex.SetObjectShaderThreadgroupBoundsPresent]
//   - [IGTReplayFetchPostVertex.ObjectShaderThreadgroupBeginBounds]
//   - [IGTReplayFetchPostVertex.SetObjectShaderThreadgroupBeginBounds]
//   - [IGTReplayFetchPostVertex.ObjectShaderThreadgroupEndBounds]
//   - [IGTReplayFetchPostVertex.SetObjectShaderThreadgroupEndBounds]
type IGTReplayFetchPostVertex interface {
	IGTReplayRequest

	// Topic: Methods

	DispatchUID() unsafe.Pointer
	SetDispatchUID(value unsafe.Pointer)
	ObjectShaderThreadgroupBoundsPresent() bool
	SetObjectShaderThreadgroupBoundsPresent(value bool)
	ObjectShaderThreadgroupBeginBounds() unsafe.Pointer
	SetObjectShaderThreadgroupBeginBounds(value unsafe.Pointer)
	ObjectShaderThreadgroupEndBounds() unsafe.Pointer
	SetObjectShaderThreadgroupEndBounds(value unsafe.Pointer)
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
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initNoRequestID"))
	return GTReplayFetchPostVertexFromID(rv)
}

func NewGTReplayFetchPostVertexWithCoder(coder objectivec.IObject) GTReplayFetchPostVertex {
	instance := getGTReplayFetchPostVertexClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTReplayFetchPostVertexFromID(rv)
}

func (g GTReplayFetchPostVertex) DispatchUID() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("dispatchUID"))
	return rv
}
func (g GTReplayFetchPostVertex) SetDispatchUID(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setDispatchUID:"), value)
}
func (g GTReplayFetchPostVertex) ObjectShaderThreadgroupBoundsPresent() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("objectShaderThreadgroupBoundsPresent"))
	return rv
}
func (g GTReplayFetchPostVertex) SetObjectShaderThreadgroupBoundsPresent(value bool) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setObjectShaderThreadgroupBoundsPresent:"), value)
}
func (g GTReplayFetchPostVertex) ObjectShaderThreadgroupBeginBounds() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("objectShaderThreadgroupBeginBounds"))
	return rv
}
func (g GTReplayFetchPostVertex) SetObjectShaderThreadgroupBeginBounds(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setObjectShaderThreadgroupBeginBounds:"), value)
}
func (g GTReplayFetchPostVertex) ObjectShaderThreadgroupEndBounds() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("objectShaderThreadgroupEndBounds"))
	return rv
}
func (g GTReplayFetchPostVertex) SetObjectShaderThreadgroupEndBounds(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setObjectShaderThreadgroupEndBounds:"), value)
}
