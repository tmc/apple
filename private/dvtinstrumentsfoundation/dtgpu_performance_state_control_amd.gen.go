// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTGPUPerformanceStateControlAMD] class.
var (
	_DTGPUPerformanceStateControlAMDClass     DTGPUPerformanceStateControlAMDClass
	_DTGPUPerformanceStateControlAMDClassOnce sync.Once
)

func getDTGPUPerformanceStateControlAMDClass() DTGPUPerformanceStateControlAMDClass {
	_DTGPUPerformanceStateControlAMDClassOnce.Do(func() {
		_DTGPUPerformanceStateControlAMDClass = DTGPUPerformanceStateControlAMDClass{class: objc.GetClass("DTGPUPerformanceStateControlAMD")}
	})
	return _DTGPUPerformanceStateControlAMDClass
}

// GetDTGPUPerformanceStateControlAMDClass returns the class object for DTGPUPerformanceStateControlAMD.
func GetDTGPUPerformanceStateControlAMDClass() DTGPUPerformanceStateControlAMDClass {
	return getDTGPUPerformanceStateControlAMDClass()
}

type DTGPUPerformanceStateControlAMDClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTGPUPerformanceStateControlAMDClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTGPUPerformanceStateControlAMDClass) Alloc() DTGPUPerformanceStateControlAMD {
	rv := objc.SendIfResponds[DTGPUPerformanceStateControlAMD](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DTGPUPerformanceStateControlAMD.AmdStateFromGPUState]
//   - [DTGPUPerformanceStateControlAMD.CurrentState]
//   - [DTGPUPerformanceStateControlAMD.Disable]
//   - [DTGPUPerformanceStateControlAMD.Enable]
//   - [DTGPUPerformanceStateControlAMD.GpuStateFromAMDState]
//   - [DTGPUPerformanceStateControlAMD.HasPerformanceStateAssertion]
//   - [DTGPUPerformanceStateControlAMD.InitWithDevice]
//   - [DTGPUPerformanceStateControlAMD.DebugDescription]
//   - [DTGPUPerformanceStateControlAMD.Description]
//   - [DTGPUPerformanceStateControlAMD.Hash]
//   - [DTGPUPerformanceStateControlAMD.Superclass]
type DTGPUPerformanceStateControlAMD struct {
	objectivec.Object
}

// DTGPUPerformanceStateControlAMDFromID constructs a [DTGPUPerformanceStateControlAMD] from an objc.ID.
func DTGPUPerformanceStateControlAMDFromID(id objc.ID) DTGPUPerformanceStateControlAMD {
	return DTGPUPerformanceStateControlAMD{objectivec.Object{ID: id}}
}

// Ensure DTGPUPerformanceStateControlAMD implements IDTGPUPerformanceStateControlAMD.
var _ IDTGPUPerformanceStateControlAMD = DTGPUPerformanceStateControlAMD{}

// An interface definition for the [DTGPUPerformanceStateControlAMD] class.
//
// # Methods
//
//   - [IDTGPUPerformanceStateControlAMD.AmdStateFromGPUState]
//   - [IDTGPUPerformanceStateControlAMD.CurrentState]
//   - [IDTGPUPerformanceStateControlAMD.Disable]
//   - [IDTGPUPerformanceStateControlAMD.Enable]
//   - [IDTGPUPerformanceStateControlAMD.GpuStateFromAMDState]
//   - [IDTGPUPerformanceStateControlAMD.HasPerformanceStateAssertion]
//   - [IDTGPUPerformanceStateControlAMD.InitWithDevice]
//   - [IDTGPUPerformanceStateControlAMD.DebugDescription]
//   - [IDTGPUPerformanceStateControlAMD.Description]
//   - [IDTGPUPerformanceStateControlAMD.Hash]
//   - [IDTGPUPerformanceStateControlAMD.Superclass]
type IDTGPUPerformanceStateControlAMD interface {
	objectivec.IObject

	// Topic: Methods

	AmdStateFromGPUState(gPUState uint64) int32
	CurrentState() objectivec.IObject
	Disable() objectivec.IObject
	Enable(enable uint64) bool
	GpuStateFromAMDState(aMDState int32) uint64
	HasPerformanceStateAssertion() bool
	InitWithDevice(device objectivec.IObject) DTGPUPerformanceStateControlAMD
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (d DTGPUPerformanceStateControlAMD) Init() DTGPUPerformanceStateControlAMD {
	rv := objc.SendIfResponds[DTGPUPerformanceStateControlAMD](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTGPUPerformanceStateControlAMD) Autorelease() DTGPUPerformanceStateControlAMD {
	rv := objc.SendIfResponds[DTGPUPerformanceStateControlAMD](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTGPUPerformanceStateControlAMD creates a new DTGPUPerformanceStateControlAMD instance.
func NewDTGPUPerformanceStateControlAMD() DTGPUPerformanceStateControlAMD {
	class := getDTGPUPerformanceStateControlAMDClass()
	rv := objc.SendIfResponds[DTGPUPerformanceStateControlAMD](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDTGPUPerformanceStateControlAMDWithDevice(device objectivec.IObject) DTGPUPerformanceStateControlAMD {
	instance := getDTGPUPerformanceStateControlAMDClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithDevice:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DTGPUPerformanceStateControlAMD{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDevice:"), device)
	return DTGPUPerformanceStateControlAMDFromID(rv)
}

func (d DTGPUPerformanceStateControlAMD) AmdStateFromGPUState(gPUState uint64) int32 {
	rv := objc.SendIfResponds[int32](d.ID, objc.Sel("amdStateFromGPUState:"), gPUState)
	return rv
}
func (d DTGPUPerformanceStateControlAMD) CurrentState() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("currentState"))
	return objectivec.Object{ID: rv}
}
func (d DTGPUPerformanceStateControlAMD) Disable() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("disable"))
	return objectivec.Object{ID: rv}
}
func (d DTGPUPerformanceStateControlAMD) Enable(enable uint64) bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("enable:"), enable)
	return rv
}
func (d DTGPUPerformanceStateControlAMD) GpuStateFromAMDState(aMDState int32) uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("gpuStateFromAMDState:"), aMDState)
	return rv
}
func (d DTGPUPerformanceStateControlAMD) HasPerformanceStateAssertion() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("hasPerformanceStateAssertion"))
	return rv
}
func (d DTGPUPerformanceStateControlAMD) InitWithDevice(device objectivec.IObject) DTGPUPerformanceStateControlAMD {
	rv := objc.SendIfResponds[DTGPUPerformanceStateControlAMD](d.ID, objc.Sel("initWithDevice:"), device)
	return rv
}

func (d DTGPUPerformanceStateControlAMD) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (d DTGPUPerformanceStateControlAMD) Description() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (d DTGPUPerformanceStateControlAMD) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("hash"))
	return rv
}
func (d DTGPUPerformanceStateControlAMD) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](d.ID, objc.Sel("superclass"))
	return rv
}
