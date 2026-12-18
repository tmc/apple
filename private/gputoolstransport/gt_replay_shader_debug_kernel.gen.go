// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTReplayShaderDebugKernel] class.
var (
	_GTReplayShaderDebugKernelClass     GTReplayShaderDebugKernelClass
	_GTReplayShaderDebugKernelClassOnce sync.Once
)

func getGTReplayShaderDebugKernelClass() GTReplayShaderDebugKernelClass {
	_GTReplayShaderDebugKernelClassOnce.Do(func() {
		_GTReplayShaderDebugKernelClass = GTReplayShaderDebugKernelClass{class: objc.GetClass("GTReplayShaderDebugKernel")}
	})
	return _GTReplayShaderDebugKernelClass
}

// GetGTReplayShaderDebugKernelClass returns the class object for GTReplayShaderDebugKernel.
func GetGTReplayShaderDebugKernelClass() GTReplayShaderDebugKernelClass {
	return getGTReplayShaderDebugKernelClass()
}

type GTReplayShaderDebugKernelClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTReplayShaderDebugKernelClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTReplayShaderDebugKernelClass) Alloc() GTReplayShaderDebugKernel {
	rv := objc.SendIfResponds[GTReplayShaderDebugKernel](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTReplayShaderDebugKernel.MaxThreadPositionInGrid]
//   - [GTReplayShaderDebugKernel.SetMaxThreadPositionInGrid]
//   - [GTReplayShaderDebugKernel.MinThreadPositionInGrid]
//   - [GTReplayShaderDebugKernel.SetMinThreadPositionInGrid]
type GTReplayShaderDebugKernel struct {
	GTReplayShaderDebugRequest
}

// GTReplayShaderDebugKernelFromID constructs a [GTReplayShaderDebugKernel] from an objc.ID.
func GTReplayShaderDebugKernelFromID(id objc.ID) GTReplayShaderDebugKernel {
	return GTReplayShaderDebugKernel{GTReplayShaderDebugRequest: GTReplayShaderDebugRequestFromID(id)}
}

// Ensure GTReplayShaderDebugKernel implements IGTReplayShaderDebugKernel.
var _ IGTReplayShaderDebugKernel = GTReplayShaderDebugKernel{}

// An interface definition for the [GTReplayShaderDebugKernel] class.
//
// # Methods
//
//   - [IGTReplayShaderDebugKernel.MaxThreadPositionInGrid]
//   - [IGTReplayShaderDebugKernel.SetMaxThreadPositionInGrid]
//   - [IGTReplayShaderDebugKernel.MinThreadPositionInGrid]
//   - [IGTReplayShaderDebugKernel.SetMinThreadPositionInGrid]
type IGTReplayShaderDebugKernel interface {
	IGTReplayShaderDebugRequest

	// Topic: Methods

	MaxThreadPositionInGrid() GTPoint3D
	SetMaxThreadPositionInGrid(value GTPoint3D)
	MinThreadPositionInGrid() GTPoint3D
	SetMinThreadPositionInGrid(value GTPoint3D)
}

// Init initializes the instance.
func (g GTReplayShaderDebugKernel) Init() GTReplayShaderDebugKernel {
	rv := objc.SendIfResponds[GTReplayShaderDebugKernel](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTReplayShaderDebugKernel) Autorelease() GTReplayShaderDebugKernel {
	rv := objc.SendIfResponds[GTReplayShaderDebugKernel](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTReplayShaderDebugKernel creates a new GTReplayShaderDebugKernel instance.
func NewGTReplayShaderDebugKernel() GTReplayShaderDebugKernel {
	class := getGTReplayShaderDebugKernelClass()
	rv := objc.SendIfResponds[GTReplayShaderDebugKernel](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTReplayShaderDebugKernelNoRequestID() GTReplayShaderDebugKernel {
	instance := getGTReplayShaderDebugKernelClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initNoRequestID")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTReplayShaderDebugKernel{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initNoRequestID"))
	return GTReplayShaderDebugKernelFromID(rv)
}

func NewGTReplayShaderDebugKernelWithCoder(coder objectivec.IObject) GTReplayShaderDebugKernel {
	instance := getGTReplayShaderDebugKernelClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTReplayShaderDebugKernel{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTReplayShaderDebugKernelFromID(rv)
}

func (g GTReplayShaderDebugKernel) MaxThreadPositionInGrid() GTPoint3D {
	rv := objc.SendIfResponds[GTPoint3D](g.ID, objc.Sel("maxThreadPositionInGrid"))
	return GTPoint3D(rv)
}
func (g GTReplayShaderDebugKernel) SetMaxThreadPositionInGrid(value GTPoint3D) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setMaxThreadPositionInGrid:"), value)
}
func (g GTReplayShaderDebugKernel) MinThreadPositionInGrid() GTPoint3D {
	rv := objc.SendIfResponds[GTPoint3D](g.ID, objc.Sel("minThreadPositionInGrid"))
	return GTPoint3D(rv)
}
func (g GTReplayShaderDebugKernel) SetMinThreadPositionInGrid(value GTPoint3D) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setMinThreadPositionInGrid:"), value)
}
