// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTReplayShaderDebugObject] class.
var (
	_GTReplayShaderDebugObjectClass     GTReplayShaderDebugObjectClass
	_GTReplayShaderDebugObjectClassOnce sync.Once
)

func getGTReplayShaderDebugObjectClass() GTReplayShaderDebugObjectClass {
	_GTReplayShaderDebugObjectClassOnce.Do(func() {
		_GTReplayShaderDebugObjectClass = GTReplayShaderDebugObjectClass{class: objc.GetClass("GTReplayShaderDebugObject")}
	})
	return _GTReplayShaderDebugObjectClass
}

// GetGTReplayShaderDebugObjectClass returns the class object for GTReplayShaderDebugObject.
func GetGTReplayShaderDebugObjectClass() GTReplayShaderDebugObjectClass {
	return getGTReplayShaderDebugObjectClass()
}

type GTReplayShaderDebugObjectClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTReplayShaderDebugObjectClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTReplayShaderDebugObjectClass) Alloc() GTReplayShaderDebugObject {
	rv := objc.SendIfResponds[GTReplayShaderDebugObject](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTReplayShaderDebugObject.MaxThreadPositionInGrid]
//   - [GTReplayShaderDebugObject.SetMaxThreadPositionInGrid]
//   - [GTReplayShaderDebugObject.MinThreadPositionInGrid]
//   - [GTReplayShaderDebugObject.SetMinThreadPositionInGrid]
type GTReplayShaderDebugObject struct {
	GTReplayShaderDebugRequest
}

// GTReplayShaderDebugObjectFromID constructs a [GTReplayShaderDebugObject] from an objc.ID.
func GTReplayShaderDebugObjectFromID(id objc.ID) GTReplayShaderDebugObject {
	return GTReplayShaderDebugObject{GTReplayShaderDebugRequest: GTReplayShaderDebugRequestFromID(id)}
}

// Ensure GTReplayShaderDebugObject implements IGTReplayShaderDebugObject.
var _ IGTReplayShaderDebugObject = GTReplayShaderDebugObject{}

// An interface definition for the [GTReplayShaderDebugObject] class.
//
// # Methods
//
//   - [IGTReplayShaderDebugObject.MaxThreadPositionInGrid]
//   - [IGTReplayShaderDebugObject.SetMaxThreadPositionInGrid]
//   - [IGTReplayShaderDebugObject.MinThreadPositionInGrid]
//   - [IGTReplayShaderDebugObject.SetMinThreadPositionInGrid]
type IGTReplayShaderDebugObject interface {
	IGTReplayShaderDebugRequest

	// Topic: Methods

	MaxThreadPositionInGrid() GTPoint3D
	SetMaxThreadPositionInGrid(value GTPoint3D)
	MinThreadPositionInGrid() GTPoint3D
	SetMinThreadPositionInGrid(value GTPoint3D)
}

// Init initializes the instance.
func (g GTReplayShaderDebugObject) Init() GTReplayShaderDebugObject {
	rv := objc.SendIfResponds[GTReplayShaderDebugObject](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTReplayShaderDebugObject) Autorelease() GTReplayShaderDebugObject {
	rv := objc.SendIfResponds[GTReplayShaderDebugObject](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTReplayShaderDebugObject creates a new GTReplayShaderDebugObject instance.
func NewGTReplayShaderDebugObject() GTReplayShaderDebugObject {
	class := getGTReplayShaderDebugObjectClass()
	rv := objc.SendIfResponds[GTReplayShaderDebugObject](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTReplayShaderDebugObjectNoRequestID() GTReplayShaderDebugObject {
	instance := getGTReplayShaderDebugObjectClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initNoRequestID")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTReplayShaderDebugObject{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initNoRequestID"))
	return GTReplayShaderDebugObjectFromID(rv)
}

func NewGTReplayShaderDebugObjectWithCoder(coder objectivec.IObject) GTReplayShaderDebugObject {
	instance := getGTReplayShaderDebugObjectClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTReplayShaderDebugObject{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTReplayShaderDebugObjectFromID(rv)
}

func (g GTReplayShaderDebugObject) MaxThreadPositionInGrid() GTPoint3D {
	rv := objc.SendIfResponds[GTPoint3D](g.ID, objc.Sel("maxThreadPositionInGrid"))
	return GTPoint3D(rv)
}
func (g GTReplayShaderDebugObject) SetMaxThreadPositionInGrid(value GTPoint3D) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setMaxThreadPositionInGrid:"), value)
}
func (g GTReplayShaderDebugObject) MinThreadPositionInGrid() GTPoint3D {
	rv := objc.SendIfResponds[GTPoint3D](g.ID, objc.Sel("minThreadPositionInGrid"))
	return GTPoint3D(rv)
}
func (g GTReplayShaderDebugObject) SetMinThreadPositionInGrid(value GTPoint3D) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setMinThreadPositionInGrid:"), value)
}
