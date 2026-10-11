// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"
	"unsafe"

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
//   - [GTReplayShaderDebugKernel.MinThreadPositionInGrid]
//   - [GTReplayShaderDebugKernel.SetMinThreadPositionInGrid]
//   - [GTReplayShaderDebugKernel.MaxThreadPositionInGrid]
//   - [GTReplayShaderDebugKernel.SetMaxThreadPositionInGrid]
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
//   - [IGTReplayShaderDebugKernel.MinThreadPositionInGrid]
//   - [IGTReplayShaderDebugKernel.SetMinThreadPositionInGrid]
//   - [IGTReplayShaderDebugKernel.MaxThreadPositionInGrid]
//   - [IGTReplayShaderDebugKernel.SetMaxThreadPositionInGrid]
type IGTReplayShaderDebugKernel interface {
	IGTReplayShaderDebugRequest

	// Topic: Methods

	MinThreadPositionInGrid() unsafe.Pointer
	SetMinThreadPositionInGrid(value unsafe.Pointer)
	MaxThreadPositionInGrid() unsafe.Pointer
	SetMaxThreadPositionInGrid(value unsafe.Pointer)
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
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initNoRequestID"))
	return GTReplayShaderDebugKernelFromID(rv)
}

func NewGTReplayShaderDebugKernelWithCoder(coder objectivec.IObject) GTReplayShaderDebugKernel {
	instance := getGTReplayShaderDebugKernelClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTReplayShaderDebugKernelFromID(rv)
}

func (g GTReplayShaderDebugKernel) MinThreadPositionInGrid() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("minThreadPositionInGrid"))
	return rv
}
func (g GTReplayShaderDebugKernel) SetMinThreadPositionInGrid(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setMinThreadPositionInGrid:"), value)
}
func (g GTReplayShaderDebugKernel) MaxThreadPositionInGrid() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("maxThreadPositionInGrid"))
	return rv
}
func (g GTReplayShaderDebugKernel) SetMaxThreadPositionInGrid(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setMaxThreadPositionInGrid:"), value)
}
