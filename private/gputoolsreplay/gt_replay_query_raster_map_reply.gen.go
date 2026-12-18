// Code generated from Apple documentation for gputoolsreplay. DO NOT EDIT.

package gputoolsreplay

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTReplayQueryRasterMapReply] class.
var (
	_GTReplayQueryRasterMapReplyClass     GTReplayQueryRasterMapReplyClass
	_GTReplayQueryRasterMapReplyClassOnce sync.Once
)

func getGTReplayQueryRasterMapReplyClass() GTReplayQueryRasterMapReplyClass {
	_GTReplayQueryRasterMapReplyClassOnce.Do(func() {
		_GTReplayQueryRasterMapReplyClass = GTReplayQueryRasterMapReplyClass{class: objc.GetClass("GTReplayQueryRasterMapReply")}
	})
	return _GTReplayQueryRasterMapReplyClass
}

// GetGTReplayQueryRasterMapReplyClass returns the class object for GTReplayQueryRasterMapReply.
func GetGTReplayQueryRasterMapReplyClass() GTReplayQueryRasterMapReplyClass {
	return getGTReplayQueryRasterMapReplyClass()
}

type GTReplayQueryRasterMapReplyClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTReplayQueryRasterMapReplyClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTReplayQueryRasterMapReplyClass) Alloc() GTReplayQueryRasterMapReply {
	rv := objc.SendIfResponds[GTReplayQueryRasterMapReply](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTReplayQueryRasterMapReply.EncodeWithCoder]
//   - [GTReplayQueryRasterMapReply.Layers]
//   - [GTReplayQueryRasterMapReply.SetLayers]
//   - [GTReplayQueryRasterMapReply.PhysicalGranularity]
//   - [GTReplayQueryRasterMapReply.SetPhysicalGranularity]
//   - [GTReplayQueryRasterMapReply.InitWithCoder]
type GTReplayQueryRasterMapReply struct {
	objectivec.Object
}

// GTReplayQueryRasterMapReplyFromID constructs a [GTReplayQueryRasterMapReply] from an objc.ID.
func GTReplayQueryRasterMapReplyFromID(id objc.ID) GTReplayQueryRasterMapReply {
	return GTReplayQueryRasterMapReply{objectivec.Object{ID: id}}
}

// Ensure GTReplayQueryRasterMapReply implements IGTReplayQueryRasterMapReply.
var _ IGTReplayQueryRasterMapReply = GTReplayQueryRasterMapReply{}

// An interface definition for the [GTReplayQueryRasterMapReply] class.
//
// # Methods
//
//   - [IGTReplayQueryRasterMapReply.EncodeWithCoder]
//   - [IGTReplayQueryRasterMapReply.Layers]
//   - [IGTReplayQueryRasterMapReply.SetLayers]
//   - [IGTReplayQueryRasterMapReply.PhysicalGranularity]
//   - [IGTReplayQueryRasterMapReply.SetPhysicalGranularity]
//   - [IGTReplayQueryRasterMapReply.InitWithCoder]
type IGTReplayQueryRasterMapReply interface {
	objectivec.IObject

	// Topic: Methods

	EncodeWithCoder(coder foundation.INSCoder)
	Layers() foundation.INSArray
	SetLayers(value foundation.INSArray)
	PhysicalGranularity() GTSize
	SetPhysicalGranularity(value GTSize)
	InitWithCoder(coder foundation.INSCoder) GTReplayQueryRasterMapReply
}

// Init initializes the instance.
func (g GTReplayQueryRasterMapReply) Init() GTReplayQueryRasterMapReply {
	rv := objc.SendIfResponds[GTReplayQueryRasterMapReply](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTReplayQueryRasterMapReply) Autorelease() GTReplayQueryRasterMapReply {
	rv := objc.SendIfResponds[GTReplayQueryRasterMapReply](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTReplayQueryRasterMapReply creates a new GTReplayQueryRasterMapReply instance.
func NewGTReplayQueryRasterMapReply() GTReplayQueryRasterMapReply {
	class := getGTReplayQueryRasterMapReplyClass()
	rv := objc.SendIfResponds[GTReplayQueryRasterMapReply](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTReplayQueryRasterMapReplyWithCoder(coder objectivec.IObject) GTReplayQueryRasterMapReply {
	instance := getGTReplayQueryRasterMapReplyClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTReplayQueryRasterMapReply{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTReplayQueryRasterMapReplyFromID(rv)
}

func (g GTReplayQueryRasterMapReply) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (g GTReplayQueryRasterMapReply) InitWithCoder(coder foundation.INSCoder) GTReplayQueryRasterMapReply {
	rv := objc.SendIfResponds[GTReplayQueryRasterMapReply](g.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}

func (_GTReplayQueryRasterMapReplyClass GTReplayQueryRasterMapReplyClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_GTReplayQueryRasterMapReplyClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

func (g GTReplayQueryRasterMapReply) Layers() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("layers"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (g GTReplayQueryRasterMapReply) SetLayers(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setLayers:"), value)
}
func (g GTReplayQueryRasterMapReply) PhysicalGranularity() GTSize {
	rv := objc.SendIfResponds[GTSize](g.ID, objc.Sel("physicalGranularity"))
	return GTSize(rv)
}
func (g GTReplayQueryRasterMapReply) SetPhysicalGranularity(value GTSize) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setPhysicalGranularity:"), value)
}
