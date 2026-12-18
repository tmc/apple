// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTGPUPerformanceStateControlAGXKernel] class.
var (
	_DTGPUPerformanceStateControlAGXKernelClass     DTGPUPerformanceStateControlAGXKernelClass
	_DTGPUPerformanceStateControlAGXKernelClassOnce sync.Once
)

func getDTGPUPerformanceStateControlAGXKernelClass() DTGPUPerformanceStateControlAGXKernelClass {
	_DTGPUPerformanceStateControlAGXKernelClassOnce.Do(func() {
		_DTGPUPerformanceStateControlAGXKernelClass = DTGPUPerformanceStateControlAGXKernelClass{class: objc.GetClass("DTGPUPerformanceStateControlAGXKernel")}
	})
	return _DTGPUPerformanceStateControlAGXKernelClass
}

// GetDTGPUPerformanceStateControlAGXKernelClass returns the class object for DTGPUPerformanceStateControlAGXKernel.
func GetDTGPUPerformanceStateControlAGXKernelClass() DTGPUPerformanceStateControlAGXKernelClass {
	return getDTGPUPerformanceStateControlAGXKernelClass()
}

type DTGPUPerformanceStateControlAGXKernelClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTGPUPerformanceStateControlAGXKernelClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTGPUPerformanceStateControlAGXKernelClass) Alloc() DTGPUPerformanceStateControlAGXKernel {
	rv := objc.SendIfResponds[DTGPUPerformanceStateControlAGXKernel](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DTGPUPerformanceStateControlAGXKernel.Close]
//   - [DTGPUPerformanceStateControlAGXKernel.CurrentState]
//   - [DTGPUPerformanceStateControlAGXKernel.Disable]
//   - [DTGPUPerformanceStateControlAGXKernel.Enable]
//   - [DTGPUPerformanceStateControlAGXKernel.GetIOAccelerator]
//   - [DTGPUPerformanceStateControlAGXKernel.InitWithDevice]
//   - [DTGPUPerformanceStateControlAGXKernel.DebugDescription]
//   - [DTGPUPerformanceStateControlAGXKernel.Description]
//   - [DTGPUPerformanceStateControlAGXKernel.Hash]
//   - [DTGPUPerformanceStateControlAGXKernel.Superclass]
type DTGPUPerformanceStateControlAGXKernel struct {
	objectivec.Object
}

// DTGPUPerformanceStateControlAGXKernelFromID constructs a [DTGPUPerformanceStateControlAGXKernel] from an objc.ID.
func DTGPUPerformanceStateControlAGXKernelFromID(id objc.ID) DTGPUPerformanceStateControlAGXKernel {
	return DTGPUPerformanceStateControlAGXKernel{objectivec.Object{ID: id}}
}

// Ensure DTGPUPerformanceStateControlAGXKernel implements IDTGPUPerformanceStateControlAGXKernel.
var _ IDTGPUPerformanceStateControlAGXKernel = DTGPUPerformanceStateControlAGXKernel{}

// An interface definition for the [DTGPUPerformanceStateControlAGXKernel] class.
//
// # Methods
//
//   - [IDTGPUPerformanceStateControlAGXKernel.Close]
//   - [IDTGPUPerformanceStateControlAGXKernel.CurrentState]
//   - [IDTGPUPerformanceStateControlAGXKernel.Disable]
//   - [IDTGPUPerformanceStateControlAGXKernel.Enable]
//   - [IDTGPUPerformanceStateControlAGXKernel.GetIOAccelerator]
//   - [IDTGPUPerformanceStateControlAGXKernel.InitWithDevice]
//   - [IDTGPUPerformanceStateControlAGXKernel.DebugDescription]
//   - [IDTGPUPerformanceStateControlAGXKernel.Description]
//   - [IDTGPUPerformanceStateControlAGXKernel.Hash]
//   - [IDTGPUPerformanceStateControlAGXKernel.Superclass]
type IDTGPUPerformanceStateControlAGXKernel interface {
	objectivec.IObject

	// Topic: Methods

	Close()
	CurrentState() objectivec.IObject
	Disable() objectivec.IObject
	Enable(enable uint64) bool
	GetIOAccelerator() uint32
	InitWithDevice(device objectivec.IObject) DTGPUPerformanceStateControlAGXKernel
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (d DTGPUPerformanceStateControlAGXKernel) Init() DTGPUPerformanceStateControlAGXKernel {
	rv := objc.SendIfResponds[DTGPUPerformanceStateControlAGXKernel](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTGPUPerformanceStateControlAGXKernel) Autorelease() DTGPUPerformanceStateControlAGXKernel {
	rv := objc.SendIfResponds[DTGPUPerformanceStateControlAGXKernel](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTGPUPerformanceStateControlAGXKernel creates a new DTGPUPerformanceStateControlAGXKernel instance.
func NewDTGPUPerformanceStateControlAGXKernel() DTGPUPerformanceStateControlAGXKernel {
	class := getDTGPUPerformanceStateControlAGXKernelClass()
	rv := objc.SendIfResponds[DTGPUPerformanceStateControlAGXKernel](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDTGPUPerformanceStateControlAGXKernelWithDevice(device objectivec.IObject) DTGPUPerformanceStateControlAGXKernel {
	instance := getDTGPUPerformanceStateControlAGXKernelClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithDevice:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DTGPUPerformanceStateControlAGXKernel{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDevice:"), device)
	return DTGPUPerformanceStateControlAGXKernelFromID(rv)
}

func (d DTGPUPerformanceStateControlAGXKernel) Close() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("close"))
}
func (d DTGPUPerformanceStateControlAGXKernel) CurrentState() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("currentState"))
	return objectivec.Object{ID: rv}
}
func (d DTGPUPerformanceStateControlAGXKernel) Disable() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("disable"))
	return objectivec.Object{ID: rv}
}
func (d DTGPUPerformanceStateControlAGXKernel) Enable(enable uint64) bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("enable:"), enable)
	return rv
}
func (d DTGPUPerformanceStateControlAGXKernel) GetIOAccelerator() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("getIOAccelerator"))
	return rv
}
func (d DTGPUPerformanceStateControlAGXKernel) InitWithDevice(device objectivec.IObject) DTGPUPerformanceStateControlAGXKernel {
	rv := objc.SendIfResponds[DTGPUPerformanceStateControlAGXKernel](d.ID, objc.Sel("initWithDevice:"), device)
	return rv
}

func (d DTGPUPerformanceStateControlAGXKernel) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (d DTGPUPerformanceStateControlAGXKernel) Description() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (d DTGPUPerformanceStateControlAGXKernel) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("hash"))
	return rv
}
func (d DTGPUPerformanceStateControlAGXKernel) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](d.ID, objc.Sel("superclass"))
	return rv
}
