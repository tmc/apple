// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTGPUCounterProfileGPUStats] class.
var (
	_DTGPUCounterProfileGPUStatsClass     DTGPUCounterProfileGPUStatsClass
	_DTGPUCounterProfileGPUStatsClassOnce sync.Once
)

func getDTGPUCounterProfileGPUStatsClass() DTGPUCounterProfileGPUStatsClass {
	_DTGPUCounterProfileGPUStatsClassOnce.Do(func() {
		_DTGPUCounterProfileGPUStatsClass = DTGPUCounterProfileGPUStatsClass{class: objc.GetClass("DTGPUCounterProfile_GPUStats")}
	})
	return _DTGPUCounterProfileGPUStatsClass
}

// GetDTGPUCounterProfileGPUStatsClass returns the class object for DTGPUCounterProfile_GPUStats.
func GetDTGPUCounterProfileGPUStatsClass() DTGPUCounterProfileGPUStatsClass {
	return getDTGPUCounterProfileGPUStatsClass()
}

type DTGPUCounterProfileGPUStatsClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTGPUCounterProfileGPUStatsClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTGPUCounterProfileGPUStatsClass) Alloc() DTGPUCounterProfileGPUStats {
	rv := objc.SendIfResponds[DTGPUCounterProfileGPUStats](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DTGPUCounterProfileGPUStats.Start]
type DTGPUCounterProfileGPUStats struct {
	DTGPUCounterProfile
}

// DTGPUCounterProfileGPUStatsFromID constructs a [DTGPUCounterProfileGPUStats] from an objc.ID.
func DTGPUCounterProfileGPUStatsFromID(id objc.ID) DTGPUCounterProfileGPUStats {
	return DTGPUCounterProfileGPUStats{DTGPUCounterProfile: DTGPUCounterProfileFromID(id)}
}

// DTGPUCounterProfile_GPUStatsFromID is an alias for [DTGPUCounterProfileGPUStatsFromID] for cross-framework compatibility.
func DTGPUCounterProfile_GPUStatsFromID(id objc.ID) DTGPUCounterProfileGPUStats {
	return DTGPUCounterProfileGPUStatsFromID(id)
}

// Ensure DTGPUCounterProfileGPUStats implements IDTGPUCounterProfileGPUStats.
var _ IDTGPUCounterProfileGPUStats = DTGPUCounterProfileGPUStats{}

// An interface definition for the [DTGPUCounterProfileGPUStats] class.
//
// # Methods
//
//   - [IDTGPUCounterProfileGPUStats.Start]
type IDTGPUCounterProfileGPUStats interface {
	IDTGPUCounterProfile

	// Topic: Methods

	Start(start uint64) bool
}

// Init initializes the instance.
func (d DTGPUCounterProfileGPUStats) Init() DTGPUCounterProfileGPUStats {
	rv := objc.SendIfResponds[DTGPUCounterProfileGPUStats](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTGPUCounterProfileGPUStats) Autorelease() DTGPUCounterProfileGPUStats {
	rv := objc.SendIfResponds[DTGPUCounterProfileGPUStats](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTGPUCounterProfileGPUStats creates a new DTGPUCounterProfileGPUStats instance.
func NewDTGPUCounterProfileGPUStats() DTGPUCounterProfileGPUStats {
	class := getDTGPUCounterProfileGPUStatsClass()
	rv := objc.SendIfResponds[DTGPUCounterProfileGPUStats](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDTGPUCounterProfileGPUStatsWithProfileDevice(profile uint64, device objectivec.IObject) DTGPUCounterProfileGPUStats {
	instance := getDTGPUCounterProfileGPUStatsClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithProfile:device:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DTGPUCounterProfileGPUStats{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithProfile:device:"), profile, device)
	return DTGPUCounterProfileGPUStatsFromID(rv)
}

func (d DTGPUCounterProfileGPUStats) Start(start uint64) bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("start:"), start)
	return rv
}

func (_DTGPUCounterProfileGPUStatsClass DTGPUCounterProfileGPUStatsClass) Create(create objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_DTGPUCounterProfileGPUStatsClass.class), objc.Sel("create:"), create)
	return objectivec.Object{ID: rv}
}
