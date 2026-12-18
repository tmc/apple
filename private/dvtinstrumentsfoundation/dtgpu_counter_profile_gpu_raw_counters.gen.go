// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTGPUCounterProfileGPURawCounters] class.
var (
	_DTGPUCounterProfileGPURawCountersClass     DTGPUCounterProfileGPURawCountersClass
	_DTGPUCounterProfileGPURawCountersClassOnce sync.Once
)

func getDTGPUCounterProfileGPURawCountersClass() DTGPUCounterProfileGPURawCountersClass {
	_DTGPUCounterProfileGPURawCountersClassOnce.Do(func() {
		_DTGPUCounterProfileGPURawCountersClass = DTGPUCounterProfileGPURawCountersClass{class: objc.GetClass("DTGPUCounterProfile_GPURawCounters")}
	})
	return _DTGPUCounterProfileGPURawCountersClass
}

// GetDTGPUCounterProfileGPURawCountersClass returns the class object for DTGPUCounterProfile_GPURawCounters.
func GetDTGPUCounterProfileGPURawCountersClass() DTGPUCounterProfileGPURawCountersClass {
	return getDTGPUCounterProfileGPURawCountersClass()
}

type DTGPUCounterProfileGPURawCountersClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTGPUCounterProfileGPURawCountersClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTGPUCounterProfileGPURawCountersClass) Alloc() DTGPUCounterProfileGPURawCounters {
	rv := objc.SendIfResponds[DTGPUCounterProfileGPURawCounters](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DTGPUCounterProfileGPURawCounters._releaseCounterSource]
//   - [DTGPUCounterProfileGPURawCounters._releaseDataSource]
//   - [DTGPUCounterProfileGPURawCounters._validateAndConfigureRawCounters]
//   - [DTGPUCounterProfileGPURawCounters.InitWithDeviceProfile]
//   - [DTGPUCounterProfileGPURawCounters.InitWithDeviceSourceNameProfile]
//   - [DTGPUCounterProfileGPURawCounters.InitWithLimitersProfile]
type DTGPUCounterProfileGPURawCounters struct {
	DTGPUCounterProfile
}

// DTGPUCounterProfileGPURawCountersFromID constructs a [DTGPUCounterProfileGPURawCounters] from an objc.ID.
func DTGPUCounterProfileGPURawCountersFromID(id objc.ID) DTGPUCounterProfileGPURawCounters {
	return DTGPUCounterProfileGPURawCounters{DTGPUCounterProfile: DTGPUCounterProfileFromID(id)}
}

// DTGPUCounterProfile_GPURawCountersFromID is an alias for [DTGPUCounterProfileGPURawCountersFromID] for cross-framework compatibility.
func DTGPUCounterProfile_GPURawCountersFromID(id objc.ID) DTGPUCounterProfileGPURawCounters {
	return DTGPUCounterProfileGPURawCountersFromID(id)
}

// Ensure DTGPUCounterProfileGPURawCounters implements IDTGPUCounterProfileGPURawCounters.
var _ IDTGPUCounterProfileGPURawCounters = DTGPUCounterProfileGPURawCounters{}

// An interface definition for the [DTGPUCounterProfileGPURawCounters] class.
//
// # Methods
//
//   - [IDTGPUCounterProfileGPURawCounters._releaseCounterSource]
//   - [IDTGPUCounterProfileGPURawCounters._releaseDataSource]
//   - [IDTGPUCounterProfileGPURawCounters._validateAndConfigureRawCounters]
//   - [IDTGPUCounterProfileGPURawCounters.InitWithDeviceProfile]
//   - [IDTGPUCounterProfileGPURawCounters.InitWithDeviceSourceNameProfile]
//   - [IDTGPUCounterProfileGPURawCounters.InitWithLimitersProfile]
type IDTGPUCounterProfileGPURawCounters interface {
	IDTGPUCounterProfile

	// Topic: Methods

	_releaseCounterSource()
	_releaseDataSource()
	_validateAndConfigureRawCounters() bool
	InitWithDeviceProfile(device objectivec.IObject, profile uint64) DTGPUCounterProfileGPURawCounters
	InitWithDeviceSourceNameProfile(device objectivec.IObject, name objectivec.IObject, profile uint64) DTGPUCounterProfileGPURawCounters
	InitWithLimitersProfile(profile objectivec.IObject) DTGPUCounterProfileGPURawCounters
}

// Init initializes the instance.
func (d DTGPUCounterProfileGPURawCounters) Init() DTGPUCounterProfileGPURawCounters {
	rv := objc.SendIfResponds[DTGPUCounterProfileGPURawCounters](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTGPUCounterProfileGPURawCounters) Autorelease() DTGPUCounterProfileGPURawCounters {
	rv := objc.SendIfResponds[DTGPUCounterProfileGPURawCounters](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTGPUCounterProfileGPURawCounters creates a new DTGPUCounterProfileGPURawCounters instance.
func NewDTGPUCounterProfileGPURawCounters() DTGPUCounterProfileGPURawCounters {
	class := getDTGPUCounterProfileGPURawCountersClass()
	rv := objc.SendIfResponds[DTGPUCounterProfileGPURawCounters](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDTGPUCounterProfileGPURawCountersWithDeviceProfile(device objectivec.IObject, profile uint64) DTGPUCounterProfileGPURawCounters {
	instance := getDTGPUCounterProfileGPURawCountersClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithDevice:profile:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DTGPUCounterProfileGPURawCounters{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDevice:profile:"), device, profile)
	return DTGPUCounterProfileGPURawCountersFromID(rv)
}

func NewDTGPUCounterProfileGPURawCountersWithDeviceSourceNameProfile(device objectivec.IObject, name objectivec.IObject, profile uint64) DTGPUCounterProfileGPURawCounters {
	instance := getDTGPUCounterProfileGPURawCountersClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithDevice:sourceName:profile:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DTGPUCounterProfileGPURawCounters{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDevice:sourceName:profile:"), device, name, profile)
	return DTGPUCounterProfileGPURawCountersFromID(rv)
}

func NewDTGPUCounterProfileGPURawCountersWithLimitersProfile(profile objectivec.IObject) DTGPUCounterProfileGPURawCounters {
	instance := getDTGPUCounterProfileGPURawCountersClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithLimitersProfile:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DTGPUCounterProfileGPURawCounters{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithLimitersProfile:"), profile)
	return DTGPUCounterProfileGPURawCountersFromID(rv)
}

func NewDTGPUCounterProfileGPURawCountersWithProfileDevice(profile uint64, device objectivec.IObject) DTGPUCounterProfileGPURawCounters {
	instance := getDTGPUCounterProfileGPURawCountersClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithProfile:device:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DTGPUCounterProfileGPURawCounters{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithProfile:device:"), profile, device)
	return DTGPUCounterProfileGPURawCountersFromID(rv)
}

func (d DTGPUCounterProfileGPURawCounters) _releaseCounterSource() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_releaseCounterSource"))
}

// ReleaseCounterSource is an exported wrapper for the private method _releaseCounterSource.
func (d DTGPUCounterProfileGPURawCounters) ReleaseCounterSource() error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_releaseCounterSource")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_releaseCounterSource"}
		return err
	}
	d._releaseCounterSource()
	return nil
}

// CanReleaseCounterSource reports whether the receiver responds to the private selector _releaseCounterSource.
func (d DTGPUCounterProfileGPURawCounters) CanReleaseCounterSource() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_releaseCounterSource"))
}
func (d DTGPUCounterProfileGPURawCounters) _releaseDataSource() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_releaseDataSource"))
}

// ReleaseDataSource is an exported wrapper for the private method _releaseDataSource.
func (d DTGPUCounterProfileGPURawCounters) ReleaseDataSource() error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_releaseDataSource")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_releaseDataSource"}
		return err
	}
	d._releaseDataSource()
	return nil
}

// CanReleaseDataSource reports whether the receiver responds to the private selector _releaseDataSource.
func (d DTGPUCounterProfileGPURawCounters) CanReleaseDataSource() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_releaseDataSource"))
}
func (d DTGPUCounterProfileGPURawCounters) _validateAndConfigureRawCounters() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("_validateAndConfigureRawCounters"))
	return rv
}

// ValidateAndConfigureRawCounters is an exported wrapper for the private method _validateAndConfigureRawCounters.
func (d DTGPUCounterProfileGPURawCounters) ValidateAndConfigureRawCounters() (bool, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_validateAndConfigureRawCounters")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_validateAndConfigureRawCounters"}
		return false, err
	}
	return d._validateAndConfigureRawCounters(), nil
}

// CanValidateAndConfigureRawCounters reports whether the receiver responds to the private selector _validateAndConfigureRawCounters.
func (d DTGPUCounterProfileGPURawCounters) CanValidateAndConfigureRawCounters() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_validateAndConfigureRawCounters"))
}
func (d DTGPUCounterProfileGPURawCounters) InitWithDeviceProfile(device objectivec.IObject, profile uint64) DTGPUCounterProfileGPURawCounters {
	rv := objc.SendIfResponds[DTGPUCounterProfileGPURawCounters](d.ID, objc.Sel("initWithDevice:profile:"), device, profile)
	return rv
}
func (d DTGPUCounterProfileGPURawCounters) InitWithDeviceSourceNameProfile(device objectivec.IObject, name objectivec.IObject, profile uint64) DTGPUCounterProfileGPURawCounters {
	rv := objc.SendIfResponds[DTGPUCounterProfileGPURawCounters](d.ID, objc.Sel("initWithDevice:sourceName:profile:"), device, name, profile)
	return rv
}
func (d DTGPUCounterProfileGPURawCounters) InitWithLimitersProfile(profile objectivec.IObject) DTGPUCounterProfileGPURawCounters {
	rv := objc.SendIfResponds[DTGPUCounterProfileGPURawCounters](d.ID, objc.Sel("initWithLimitersProfile:"), profile)
	return rv
}

func (_DTGPUCounterProfileGPURawCountersClass DTGPUCounterProfileGPURawCountersClass) _sourceNameFromProfile(profile uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_DTGPUCounterProfileGPURawCountersClass.class), objc.Sel("_sourceNameFromProfile:"), profile)
	return objectivec.Object{ID: rv}
}

// SourceNameFromProfile is an exported wrapper for the private method _sourceNameFromProfile.
func (_DTGPUCounterProfileGPURawCountersClass DTGPUCounterProfileGPURawCountersClass) SourceNameFromProfile(profile uint64) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(objc.ID(_DTGPUCounterProfileGPURawCountersClass.class), objc.Sel("_sourceNameFromProfile:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_sourceNameFromProfile:"}
		return nil, err
	}
	return _DTGPUCounterProfileGPURawCountersClass._sourceNameFromProfile(profile), nil
}

// CanSourceNameFromProfile reports whether the receiver responds to the private selector _sourceNameFromProfile:.
func (_DTGPUCounterProfileGPURawCountersClass DTGPUCounterProfileGPURawCountersClass) CanSourceNameFromProfile() bool {
	return objc.RespondsToSelector(objc.ID(_DTGPUCounterProfileGPURawCountersClass.class), objc.Sel("_sourceNameFromProfile:"))
}
func (_DTGPUCounterProfileGPURawCountersClass DTGPUCounterProfileGPURawCountersClass) _supportedProfileNameFromEnumVendor(enum uint64, vendor uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_DTGPUCounterProfileGPURawCountersClass.class), objc.Sel("_supportedProfileNameFromEnum:vendor:"), enum, vendor)
	return objectivec.Object{ID: rv}
}

// SupportedProfileNameFromEnumVendor is an exported wrapper for the private method _supportedProfileNameFromEnumVendor.
func (_DTGPUCounterProfileGPURawCountersClass DTGPUCounterProfileGPURawCountersClass) SupportedProfileNameFromEnumVendor(enum uint64, vendor uint32) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(objc.ID(_DTGPUCounterProfileGPURawCountersClass.class), objc.Sel("_supportedProfileNameFromEnum:vendor:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_supportedProfileNameFromEnum:vendor:"}
		return nil, err
	}
	return _DTGPUCounterProfileGPURawCountersClass._supportedProfileNameFromEnumVendor(enum, vendor), nil
}

// CanSupportedProfileNameFromEnumVendor reports whether the receiver responds to the private selector _supportedProfileNameFromEnum:vendor:.
func (_DTGPUCounterProfileGPURawCountersClass DTGPUCounterProfileGPURawCountersClass) CanSupportedProfileNameFromEnumVendor() bool {
	return objc.RespondsToSelector(objc.ID(_DTGPUCounterProfileGPURawCountersClass.class), objc.Sel("_supportedProfileNameFromEnum:vendor:"))
}
func (_DTGPUCounterProfileGPURawCountersClass DTGPUCounterProfileGPURawCountersClass) CreateProfile(create objectivec.IObject, profile uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_DTGPUCounterProfileGPURawCountersClass.class), objc.Sel("create:profile:"), create, profile)
	return objectivec.Object{ID: rv}
}
func (_DTGPUCounterProfileGPURawCountersClass DTGPUCounterProfileGPURawCountersClass) VendorFromDevice(device objectivec.IObject) uint32 {
	rv := objc.SendIfResponds[uint32](objc.ID(_DTGPUCounterProfileGPURawCountersClass.class), objc.Sel("vendorFromDevice:"), device)
	return rv
}
