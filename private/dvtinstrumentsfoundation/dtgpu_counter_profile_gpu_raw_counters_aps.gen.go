// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTGPUCounterProfileGPURawCountersAPS] class.
var (
	_DTGPUCounterProfileGPURawCountersAPSClass     DTGPUCounterProfileGPURawCountersAPSClass
	_DTGPUCounterProfileGPURawCountersAPSClassOnce sync.Once
)

func getDTGPUCounterProfileGPURawCountersAPSClass() DTGPUCounterProfileGPURawCountersAPSClass {
	_DTGPUCounterProfileGPURawCountersAPSClassOnce.Do(func() {
		_DTGPUCounterProfileGPURawCountersAPSClass = DTGPUCounterProfileGPURawCountersAPSClass{class: objc.GetClass("DTGPUCounterProfile_GPURawCountersAPS")}
	})
	return _DTGPUCounterProfileGPURawCountersAPSClass
}

// GetDTGPUCounterProfileGPURawCountersAPSClass returns the class object for DTGPUCounterProfile_GPURawCountersAPS.
func GetDTGPUCounterProfileGPURawCountersAPSClass() DTGPUCounterProfileGPURawCountersAPSClass {
	return getDTGPUCounterProfileGPURawCountersAPSClass()
}

type DTGPUCounterProfileGPURawCountersAPSClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTGPUCounterProfileGPURawCountersAPSClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTGPUCounterProfileGPURawCountersAPSClass) Alloc() DTGPUCounterProfileGPURawCountersAPS {
	rv := objc.SendIfResponds[DTGPUCounterProfileGPURawCountersAPS](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DTGPUCounterProfileGPURawCountersAPS._validateAndConfigureRawCounters]
//   - [DTGPUCounterProfileGPURawCountersAPS.SetAPSCounterConfig]
//   - [DTGPUCounterProfileGPURawCountersAPS.InitWithDeviceProfile]
type DTGPUCounterProfileGPURawCountersAPS struct {
	DTGPUCounterProfile
}

// DTGPUCounterProfileGPURawCountersAPSFromID constructs a [DTGPUCounterProfileGPURawCountersAPS] from an objc.ID.
func DTGPUCounterProfileGPURawCountersAPSFromID(id objc.ID) DTGPUCounterProfileGPURawCountersAPS {
	return DTGPUCounterProfileGPURawCountersAPS{DTGPUCounterProfile: DTGPUCounterProfileFromID(id)}
}

// DTGPUCounterProfile_GPURawCountersAPSFromID is an alias for [DTGPUCounterProfileGPURawCountersAPSFromID] for cross-framework compatibility.
func DTGPUCounterProfile_GPURawCountersAPSFromID(id objc.ID) DTGPUCounterProfileGPURawCountersAPS {
	return DTGPUCounterProfileGPURawCountersAPSFromID(id)
}

// Ensure DTGPUCounterProfileGPURawCountersAPS implements IDTGPUCounterProfileGPURawCountersAPS.
var _ IDTGPUCounterProfileGPURawCountersAPS = DTGPUCounterProfileGPURawCountersAPS{}

// An interface definition for the [DTGPUCounterProfileGPURawCountersAPS] class.
//
// # Methods
//
//   - [IDTGPUCounterProfileGPURawCountersAPS._validateAndConfigureRawCounters]
//   - [IDTGPUCounterProfileGPURawCountersAPS.SetAPSCounterConfig]
//   - [IDTGPUCounterProfileGPURawCountersAPS.InitWithDeviceProfile]
type IDTGPUCounterProfileGPURawCountersAPS interface {
	IDTGPUCounterProfile

	// Topic: Methods

	_validateAndConfigureRawCounters() bool
	SetAPSCounterConfig(config objectivec.IObject)
	InitWithDeviceProfile(device objectivec.IObject, profile uint64) DTGPUCounterProfileGPURawCountersAPS
}

// Init initializes the instance.
func (d DTGPUCounterProfileGPURawCountersAPS) Init() DTGPUCounterProfileGPURawCountersAPS {
	rv := objc.SendIfResponds[DTGPUCounterProfileGPURawCountersAPS](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTGPUCounterProfileGPURawCountersAPS) Autorelease() DTGPUCounterProfileGPURawCountersAPS {
	rv := objc.SendIfResponds[DTGPUCounterProfileGPURawCountersAPS](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTGPUCounterProfileGPURawCountersAPS creates a new DTGPUCounterProfileGPURawCountersAPS instance.
func NewDTGPUCounterProfileGPURawCountersAPS() DTGPUCounterProfileGPURawCountersAPS {
	class := getDTGPUCounterProfileGPURawCountersAPSClass()
	rv := objc.SendIfResponds[DTGPUCounterProfileGPURawCountersAPS](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDTGPUCounterProfileGPURawCountersAPSWithDeviceProfile(device objectivec.IObject, profile uint64) DTGPUCounterProfileGPURawCountersAPS {
	instance := getDTGPUCounterProfileGPURawCountersAPSClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithDevice:profile:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DTGPUCounterProfileGPURawCountersAPS{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDevice:profile:"), device, profile)
	return DTGPUCounterProfileGPURawCountersAPSFromID(rv)
}

func NewDTGPUCounterProfileGPURawCountersAPSWithProfileDevice(profile uint64, device objectivec.IObject) DTGPUCounterProfileGPURawCountersAPS {
	instance := getDTGPUCounterProfileGPURawCountersAPSClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithProfile:device:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DTGPUCounterProfileGPURawCountersAPS{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithProfile:device:"), profile, device)
	return DTGPUCounterProfileGPURawCountersAPSFromID(rv)
}

func (d DTGPUCounterProfileGPURawCountersAPS) _validateAndConfigureRawCounters() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("_validateAndConfigureRawCounters"))
	return rv
}

// ValidateAndConfigureRawCounters is an exported wrapper for the private method _validateAndConfigureRawCounters.
func (d DTGPUCounterProfileGPURawCountersAPS) ValidateAndConfigureRawCounters() (bool, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_validateAndConfigureRawCounters")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_validateAndConfigureRawCounters"}
		return false, err
	}
	return d._validateAndConfigureRawCounters(), nil
}

// CanValidateAndConfigureRawCounters reports whether the receiver responds to the private selector _validateAndConfigureRawCounters.
func (d DTGPUCounterProfileGPURawCountersAPS) CanValidateAndConfigureRawCounters() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_validateAndConfigureRawCounters"))
}
func (d DTGPUCounterProfileGPURawCountersAPS) SetAPSCounterConfig(config objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setAPSCounterConfig:"), config)
}
func (d DTGPUCounterProfileGPURawCountersAPS) InitWithDeviceProfile(device objectivec.IObject, profile uint64) DTGPUCounterProfileGPURawCountersAPS {
	rv := objc.SendIfResponds[DTGPUCounterProfileGPURawCountersAPS](d.ID, objc.Sel("initWithDevice:profile:"), device, profile)
	return rv
}

func (_DTGPUCounterProfileGPURawCountersAPSClass DTGPUCounterProfileGPURawCountersAPSClass) CreateProfile(create objectivec.IObject, profile uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_DTGPUCounterProfileGPURawCountersAPSClass.class), objc.Sel("create:profile:"), create, profile)
	return objectivec.Object{ID: rv}
}
