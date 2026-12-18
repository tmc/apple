// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [SSPSMMutableClusterDeltas] class.
var (
	_SSPSMMutableClusterDeltasClass     SSPSMMutableClusterDeltasClass
	_SSPSMMutableClusterDeltasClassOnce sync.Once
)

func getSSPSMMutableClusterDeltasClass() SSPSMMutableClusterDeltasClass {
	_SSPSMMutableClusterDeltasClassOnce.Do(func() {
		_SSPSMMutableClusterDeltasClass = SSPSMMutableClusterDeltasClass{class: objc.GetClass("SSPSMMutableClusterDeltas")}
	})
	return _SSPSMMutableClusterDeltasClass
}

// GetSSPSMMutableClusterDeltasClass returns the class object for SSPSMMutableClusterDeltas.
func GetSSPSMMutableClusterDeltasClass() SSPSMMutableClusterDeltasClass {
	return getSSPSMMutableClusterDeltasClass()
}

type SSPSMMutableClusterDeltasClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SSPSMMutableClusterDeltasClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SSPSMMutableClusterDeltasClass) Alloc() SSPSMMutableClusterDeltas {
	rv := objc.SendIfResponds[SSPSMMutableClusterDeltas](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SSPSMMutableClusterDeltas.SetCycles]
//   - [SSPSMMutableClusterDeltas.SetEnergyNj]
//   - [SSPSMMutableClusterDeltas.SetInstructions]
type SSPSMMutableClusterDeltas struct {
	SSPSMClusterDeltas
}

// SSPSMMutableClusterDeltasFromID constructs a [SSPSMMutableClusterDeltas] from an objc.ID.
func SSPSMMutableClusterDeltasFromID(id objc.ID) SSPSMMutableClusterDeltas {
	return SSPSMMutableClusterDeltas{SSPSMClusterDeltas: SSPSMClusterDeltasFromID(id)}
}

// Ensure SSPSMMutableClusterDeltas implements ISSPSMMutableClusterDeltas.
var _ ISSPSMMutableClusterDeltas = SSPSMMutableClusterDeltas{}

// An interface definition for the [SSPSMMutableClusterDeltas] class.
//
// # Methods
//
//   - [ISSPSMMutableClusterDeltas.SetCycles]
//   - [ISSPSMMutableClusterDeltas.SetEnergyNj]
//   - [ISSPSMMutableClusterDeltas.SetInstructions]
type ISSPSMMutableClusterDeltas interface {
	ISSPSMClusterDeltas

	// Topic: Methods

	SetCycles(value uint64)
	SetEnergyNj(value uint64)
	SetInstructions(value uint64)
}

// Init initializes the instance.
func (s SSPSMMutableClusterDeltas) Init() SSPSMMutableClusterDeltas {
	rv := objc.SendIfResponds[SSPSMMutableClusterDeltas](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SSPSMMutableClusterDeltas) Autorelease() SSPSMMutableClusterDeltas {
	rv := objc.SendIfResponds[SSPSMMutableClusterDeltas](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSSPSMMutableClusterDeltas creates a new SSPSMMutableClusterDeltas instance.
func NewSSPSMMutableClusterDeltas() SSPSMMutableClusterDeltas {
	class := getSSPSMMutableClusterDeltasClass()
	rv := objc.SendIfResponds[SSPSMMutableClusterDeltas](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewSSPSMMutableClusterDeltasWithEnergyNjInstructionsCycles(nj uint64, instructions uint64, cycles uint64) SSPSMMutableClusterDeltas {
	instance := getSSPSMMutableClusterDeltasClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithEnergyNj:instructions:cycles:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SSPSMMutableClusterDeltas{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithEnergyNj:instructions:cycles:"), nj, instructions, cycles)
	return SSPSMMutableClusterDeltasFromID(rv)
}

// SetCycles sets the cycles property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/SignpostSupport/SSPSMMutableClusterDeltas/cycles
func (s SSPSMMutableClusterDeltas) SetCycles(value uint64) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setCycles:"), value)
}

// SetEnergyNj sets the energyNj property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/SignpostSupport/SSPSMMutableClusterDeltas/energyNj
func (s SSPSMMutableClusterDeltas) SetEnergyNj(value uint64) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setEnergyNj:"), value)
}

// SetInstructions sets the instructions property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/SignpostSupport/SSPSMMutableClusterDeltas/instructions
func (s SSPSMMutableClusterDeltas) SetInstructions(value uint64) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setInstructions:"), value)
}
