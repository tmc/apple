// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SSPSMClusterDeltas] class.
var (
	_SSPSMClusterDeltasClass     SSPSMClusterDeltasClass
	_SSPSMClusterDeltasClassOnce sync.Once
)

func getSSPSMClusterDeltasClass() SSPSMClusterDeltasClass {
	_SSPSMClusterDeltasClassOnce.Do(func() {
		_SSPSMClusterDeltasClass = SSPSMClusterDeltasClass{class: objc.GetClass("SSPSMClusterDeltas")}
	})
	return _SSPSMClusterDeltasClass
}

// GetSSPSMClusterDeltasClass returns the class object for SSPSMClusterDeltas.
func GetSSPSMClusterDeltasClass() SSPSMClusterDeltasClass {
	return getSSPSMClusterDeltasClass()
}

type SSPSMClusterDeltasClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SSPSMClusterDeltasClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SSPSMClusterDeltasClass) Alloc() SSPSMClusterDeltas {
	rv := objc.SendIfResponds[SSPSMClusterDeltas](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SSPSMClusterDeltas.CppPointer]
//   - [SSPSMClusterDeltas.Cycles]
//   - [SSPSMClusterDeltas.EnergyNj]
//   - [SSPSMClusterDeltas.Init_]
//   - [SSPSMClusterDeltas.Instructions]
//   - [SSPSMClusterDeltas.InitWithEnergyNjInstructionsCycles]
type SSPSMClusterDeltas struct {
	objectivec.Object
}

// SSPSMClusterDeltasFromID constructs a [SSPSMClusterDeltas] from an objc.ID.
func SSPSMClusterDeltasFromID(id objc.ID) SSPSMClusterDeltas {
	return SSPSMClusterDeltas{objectivec.Object{ID: id}}
}

// Ensure SSPSMClusterDeltas implements ISSPSMClusterDeltas.
var _ ISSPSMClusterDeltas = SSPSMClusterDeltas{}

// An interface definition for the [SSPSMClusterDeltas] class.
//
// # Methods
//
//   - [ISSPSMClusterDeltas.CppPointer]
//   - [ISSPSMClusterDeltas.Cycles]
//   - [ISSPSMClusterDeltas.EnergyNj]
//   - [ISSPSMClusterDeltas.Init_]
//   - [ISSPSMClusterDeltas.Instructions]
//   - [ISSPSMClusterDeltas.InitWithEnergyNjInstructionsCycles]
type ISSPSMClusterDeltas interface {
	objectivec.IObject

	// Topic: Methods

	CppPointer() objectivec.IObject
	Cycles() uint64
	EnergyNj() uint64
	Init_() objectivec.IObject
	Instructions() uint64
	InitWithEnergyNjInstructionsCycles(nj uint64, instructions uint64, cycles uint64) SSPSMClusterDeltas
}

// Init initializes the instance.
func (s SSPSMClusterDeltas) Init() SSPSMClusterDeltas {
	rv := objc.SendIfResponds[SSPSMClusterDeltas](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SSPSMClusterDeltas) Autorelease() SSPSMClusterDeltas {
	rv := objc.SendIfResponds[SSPSMClusterDeltas](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSSPSMClusterDeltas creates a new SSPSMClusterDeltas instance.
func NewSSPSMClusterDeltas() SSPSMClusterDeltas {
	class := getSSPSMClusterDeltasClass()
	rv := objc.SendIfResponds[SSPSMClusterDeltas](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewSSPSMClusterDeltasWithEnergyNjInstructionsCycles(nj uint64, instructions uint64, cycles uint64) SSPSMClusterDeltas {
	instance := getSSPSMClusterDeltasClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithEnergyNj:instructions:cycles:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SSPSMClusterDeltas{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithEnergyNj:instructions:cycles:"), nj, instructions, cycles)
	return SSPSMClusterDeltasFromID(rv)
}

func NewSSPSMClusterDeltas_() SSPSMClusterDeltas {
	instance := getSSPSMClusterDeltasClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("init_")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SSPSMClusterDeltas{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("init_"))
	return SSPSMClusterDeltasFromID(rv)
}

func (s SSPSMClusterDeltas) Init_() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("init_"))
	return objectivec.Object{ID: rv}
}
func (s SSPSMClusterDeltas) InitWithEnergyNjInstructionsCycles(nj uint64, instructions uint64, cycles uint64) SSPSMClusterDeltas {
	rv := objc.SendIfResponds[SSPSMClusterDeltas](s.ID, objc.Sel("initWithEnergyNj:instructions:cycles:"), nj, instructions, cycles)
	return rv
}

func (s SSPSMClusterDeltas) CppPointer() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("cppPointer"))
	return objectivec.Object{ID: rv}
}
func (s SSPSMClusterDeltas) Cycles() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("cycles"))
	return rv
}
func (s SSPSMClusterDeltas) EnergyNj() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("energyNj"))
	return rv
}
func (s SSPSMClusterDeltas) Instructions() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("instructions"))
	return rv
}
