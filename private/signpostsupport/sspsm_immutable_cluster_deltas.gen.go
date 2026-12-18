// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SSPSMImmutableClusterDeltas] class.
var (
	_SSPSMImmutableClusterDeltasClass     SSPSMImmutableClusterDeltasClass
	_SSPSMImmutableClusterDeltasClassOnce sync.Once
)

func getSSPSMImmutableClusterDeltasClass() SSPSMImmutableClusterDeltasClass {
	_SSPSMImmutableClusterDeltasClassOnce.Do(func() {
		_SSPSMImmutableClusterDeltasClass = SSPSMImmutableClusterDeltasClass{class: objc.GetClass("SSPSMImmutableClusterDeltas")}
	})
	return _SSPSMImmutableClusterDeltasClass
}

// GetSSPSMImmutableClusterDeltasClass returns the class object for SSPSMImmutableClusterDeltas.
func GetSSPSMImmutableClusterDeltasClass() SSPSMImmutableClusterDeltasClass {
	return getSSPSMImmutableClusterDeltasClass()
}

type SSPSMImmutableClusterDeltasClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SSPSMImmutableClusterDeltasClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SSPSMImmutableClusterDeltasClass) Alloc() SSPSMImmutableClusterDeltas {
	rv := objc.SendIfResponds[SSPSMImmutableClusterDeltas](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SSPSMImmutableClusterDeltas.InitWithBufRefRawPointer]
type SSPSMImmutableClusterDeltas struct {
	SSPSMClusterDeltas
}

// SSPSMImmutableClusterDeltasFromID constructs a [SSPSMImmutableClusterDeltas] from an objc.ID.
func SSPSMImmutableClusterDeltasFromID(id objc.ID) SSPSMImmutableClusterDeltas {
	return SSPSMImmutableClusterDeltas{SSPSMClusterDeltas: SSPSMClusterDeltasFromID(id)}
}

// Ensure SSPSMImmutableClusterDeltas implements ISSPSMImmutableClusterDeltas.
var _ ISSPSMImmutableClusterDeltas = SSPSMImmutableClusterDeltas{}

// An interface definition for the [SSPSMImmutableClusterDeltas] class.
//
// # Methods
//
//   - [ISSPSMImmutableClusterDeltas.InitWithBufRefRawPointer]
type ISSPSMImmutableClusterDeltas interface {
	ISSPSMClusterDeltas

	// Topic: Methods

	InitWithBufRefRawPointer(ref objectivec.IObject, pointer unsafe.Pointer) SSPSMImmutableClusterDeltas
}

// Init initializes the instance.
func (s SSPSMImmutableClusterDeltas) Init() SSPSMImmutableClusterDeltas {
	rv := objc.SendIfResponds[SSPSMImmutableClusterDeltas](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SSPSMImmutableClusterDeltas) Autorelease() SSPSMImmutableClusterDeltas {
	rv := objc.SendIfResponds[SSPSMImmutableClusterDeltas](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSSPSMImmutableClusterDeltas creates a new SSPSMImmutableClusterDeltas instance.
func NewSSPSMImmutableClusterDeltas() SSPSMImmutableClusterDeltas {
	class := getSSPSMImmutableClusterDeltasClass()
	rv := objc.SendIfResponds[SSPSMImmutableClusterDeltas](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewSSPSMImmutableClusterDeltasWithBufRefRawPointer(ref objectivec.IObject, pointer unsafe.Pointer) SSPSMImmutableClusterDeltas {
	instance := getSSPSMImmutableClusterDeltasClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBufRef:rawPointer:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SSPSMImmutableClusterDeltas{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBufRef:rawPointer:"), ref, pointer)
	return SSPSMImmutableClusterDeltasFromID(rv)
}

func NewSSPSMImmutableClusterDeltasWithEnergyNjInstructionsCycles(nj uint64, instructions uint64, cycles uint64) SSPSMImmutableClusterDeltas {
	instance := getSSPSMImmutableClusterDeltasClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithEnergyNj:instructions:cycles:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SSPSMImmutableClusterDeltas{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithEnergyNj:instructions:cycles:"), nj, instructions, cycles)
	return SSPSMImmutableClusterDeltasFromID(rv)
}

func (s SSPSMImmutableClusterDeltas) InitWithBufRefRawPointer(ref objectivec.IObject, pointer unsafe.Pointer) SSPSMImmutableClusterDeltas {
	rv := objc.SendIfResponds[SSPSMImmutableClusterDeltas](s.ID, objc.Sel("initWithBufRef:rawPointer:"), ref, pointer)
	return rv
}
