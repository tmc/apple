// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTGPUPerformanceStateControlAGXUMD] class.
var (
	_DTGPUPerformanceStateControlAGXUMDClass     DTGPUPerformanceStateControlAGXUMDClass
	_DTGPUPerformanceStateControlAGXUMDClassOnce sync.Once
)

func getDTGPUPerformanceStateControlAGXUMDClass() DTGPUPerformanceStateControlAGXUMDClass {
	_DTGPUPerformanceStateControlAGXUMDClassOnce.Do(func() {
		_DTGPUPerformanceStateControlAGXUMDClass = DTGPUPerformanceStateControlAGXUMDClass{class: objc.GetClass("DTGPUPerformanceStateControlAGXUMD")}
	})
	return _DTGPUPerformanceStateControlAGXUMDClass
}

// GetDTGPUPerformanceStateControlAGXUMDClass returns the class object for DTGPUPerformanceStateControlAGXUMD.
func GetDTGPUPerformanceStateControlAGXUMDClass() DTGPUPerformanceStateControlAGXUMDClass {
	return getDTGPUPerformanceStateControlAGXUMDClass()
}

type DTGPUPerformanceStateControlAGXUMDClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTGPUPerformanceStateControlAGXUMDClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTGPUPerformanceStateControlAGXUMDClass) Alloc() DTGPUPerformanceStateControlAGXUMD {
	rv := objc.SendIfResponds[DTGPUPerformanceStateControlAGXUMD](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DTGPUPerformanceStateControlAGXUMD.CurrentState]
//   - [DTGPUPerformanceStateControlAGXUMD.Disable]
//   - [DTGPUPerformanceStateControlAGXUMD.Enable]
//   - [DTGPUPerformanceStateControlAGXUMD.InitWithDevice]
//   - [DTGPUPerformanceStateControlAGXUMD.DebugDescription]
//   - [DTGPUPerformanceStateControlAGXUMD.Description]
//   - [DTGPUPerformanceStateControlAGXUMD.Hash]
//   - [DTGPUPerformanceStateControlAGXUMD.Superclass]
type DTGPUPerformanceStateControlAGXUMD struct {
	objectivec.Object
}

// DTGPUPerformanceStateControlAGXUMDFromID constructs a [DTGPUPerformanceStateControlAGXUMD] from an objc.ID.
func DTGPUPerformanceStateControlAGXUMDFromID(id objc.ID) DTGPUPerformanceStateControlAGXUMD {
	return DTGPUPerformanceStateControlAGXUMD{objectivec.Object{ID: id}}
}

// Ensure DTGPUPerformanceStateControlAGXUMD implements IDTGPUPerformanceStateControlAGXUMD.
var _ IDTGPUPerformanceStateControlAGXUMD = DTGPUPerformanceStateControlAGXUMD{}

// An interface definition for the [DTGPUPerformanceStateControlAGXUMD] class.
//
// # Methods
//
//   - [IDTGPUPerformanceStateControlAGXUMD.CurrentState]
//   - [IDTGPUPerformanceStateControlAGXUMD.Disable]
//   - [IDTGPUPerformanceStateControlAGXUMD.Enable]
//   - [IDTGPUPerformanceStateControlAGXUMD.InitWithDevice]
//   - [IDTGPUPerformanceStateControlAGXUMD.DebugDescription]
//   - [IDTGPUPerformanceStateControlAGXUMD.Description]
//   - [IDTGPUPerformanceStateControlAGXUMD.Hash]
//   - [IDTGPUPerformanceStateControlAGXUMD.Superclass]
type IDTGPUPerformanceStateControlAGXUMD interface {
	objectivec.IObject

	// Topic: Methods

	CurrentState() objectivec.IObject
	Disable() objectivec.IObject
	Enable(enable uint64) bool
	InitWithDevice(device objectivec.IObject) DTGPUPerformanceStateControlAGXUMD
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (d DTGPUPerformanceStateControlAGXUMD) Init() DTGPUPerformanceStateControlAGXUMD {
	rv := objc.SendIfResponds[DTGPUPerformanceStateControlAGXUMD](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTGPUPerformanceStateControlAGXUMD) Autorelease() DTGPUPerformanceStateControlAGXUMD {
	rv := objc.SendIfResponds[DTGPUPerformanceStateControlAGXUMD](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTGPUPerformanceStateControlAGXUMD creates a new DTGPUPerformanceStateControlAGXUMD instance.
func NewDTGPUPerformanceStateControlAGXUMD() DTGPUPerformanceStateControlAGXUMD {
	class := getDTGPUPerformanceStateControlAGXUMDClass()
	rv := objc.SendIfResponds[DTGPUPerformanceStateControlAGXUMD](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDTGPUPerformanceStateControlAGXUMDWithDevice(device objectivec.IObject) DTGPUPerformanceStateControlAGXUMD {
	instance := getDTGPUPerformanceStateControlAGXUMDClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithDevice:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DTGPUPerformanceStateControlAGXUMD{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDevice:"), device)
	return DTGPUPerformanceStateControlAGXUMDFromID(rv)
}

func (d DTGPUPerformanceStateControlAGXUMD) CurrentState() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("currentState"))
	return objectivec.Object{ID: rv}
}
func (d DTGPUPerformanceStateControlAGXUMD) Disable() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("disable"))
	return objectivec.Object{ID: rv}
}
func (d DTGPUPerformanceStateControlAGXUMD) Enable(enable uint64) bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("enable:"), enable)
	return rv
}
func (d DTGPUPerformanceStateControlAGXUMD) InitWithDevice(device objectivec.IObject) DTGPUPerformanceStateControlAGXUMD {
	rv := objc.SendIfResponds[DTGPUPerformanceStateControlAGXUMD](d.ID, objc.Sel("initWithDevice:"), device)
	return rv
}

func (d DTGPUPerformanceStateControlAGXUMD) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (d DTGPUPerformanceStateControlAGXUMD) Description() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (d DTGPUPerformanceStateControlAGXUMD) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("hash"))
	return rv
}
func (d DTGPUPerformanceStateControlAGXUMD) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](d.ID, objc.Sel("superclass"))
	return rv
}
