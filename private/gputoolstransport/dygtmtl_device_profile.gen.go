// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DYGTMTLDeviceProfile] class.
var (
	_DYGTMTLDeviceProfileClass     DYGTMTLDeviceProfileClass
	_DYGTMTLDeviceProfileClassOnce sync.Once
)

func getDYGTMTLDeviceProfileClass() DYGTMTLDeviceProfileClass {
	_DYGTMTLDeviceProfileClassOnce.Do(func() {
		_DYGTMTLDeviceProfileClass = DYGTMTLDeviceProfileClass{class: objc.GetClass("DYGTMTLDeviceProfile")}
	})
	return _DYGTMTLDeviceProfileClass
}

// GetDYGTMTLDeviceProfileClass returns the class object for DYGTMTLDeviceProfile.
func GetDYGTMTLDeviceProfileClass() DYGTMTLDeviceProfileClass {
	return getDYGTMTLDeviceProfileClass()
}

type DYGTMTLDeviceProfileClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DYGTMTLDeviceProfileClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DYGTMTLDeviceProfileClass) Alloc() DYGTMTLDeviceProfile {
	rv := objc.SendIfResponds[DYGTMTLDeviceProfile](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DYGTMTLDeviceProfile.DefaultSamplePositions]
//   - [DYGTMTLDeviceProfile.SetDefaultSamplePositions]
//   - [DYGTMTLDeviceProfile.Device]
//   - [DYGTMTLDeviceProfile.SetDevice]
//   - [DYGTMTLDeviceProfile.EncodeWithCoder]
//   - [DYGTMTLDeviceProfile.Name]
//   - [DYGTMTLDeviceProfile.SetName]
//   - [DYGTMTLDeviceProfile.StreamRef]
//   - [DYGTMTLDeviceProfile.SetStreamRef]
//   - [DYGTMTLDeviceProfile.SupportedFeatureSets]
//   - [DYGTMTLDeviceProfile.SetSupportedFeatureSets]
//   - [DYGTMTLDeviceProfile.SupportedGPUFamilies]
//   - [DYGTMTLDeviceProfile.SetSupportedGPUFamilies]
//   - [DYGTMTLDeviceProfile.InitWithCoder]
//   - [DYGTMTLDeviceProfile.Version]
//   - [DYGTMTLDeviceProfile.SetVersion]
type DYGTMTLDeviceProfile struct {
	objectivec.Object
}

// DYGTMTLDeviceProfileFromID constructs a [DYGTMTLDeviceProfile] from an objc.ID.
func DYGTMTLDeviceProfileFromID(id objc.ID) DYGTMTLDeviceProfile {
	return DYGTMTLDeviceProfile{objectivec.Object{ID: id}}
}

// Ensure DYGTMTLDeviceProfile implements IDYGTMTLDeviceProfile.
var _ IDYGTMTLDeviceProfile = DYGTMTLDeviceProfile{}

// An interface definition for the [DYGTMTLDeviceProfile] class.
//
// # Methods
//
//   - [IDYGTMTLDeviceProfile.DefaultSamplePositions]
//   - [IDYGTMTLDeviceProfile.SetDefaultSamplePositions]
//   - [IDYGTMTLDeviceProfile.Device]
//   - [IDYGTMTLDeviceProfile.SetDevice]
//   - [IDYGTMTLDeviceProfile.EncodeWithCoder]
//   - [IDYGTMTLDeviceProfile.Name]
//   - [IDYGTMTLDeviceProfile.SetName]
//   - [IDYGTMTLDeviceProfile.StreamRef]
//   - [IDYGTMTLDeviceProfile.SetStreamRef]
//   - [IDYGTMTLDeviceProfile.SupportedFeatureSets]
//   - [IDYGTMTLDeviceProfile.SetSupportedFeatureSets]
//   - [IDYGTMTLDeviceProfile.SupportedGPUFamilies]
//   - [IDYGTMTLDeviceProfile.SetSupportedGPUFamilies]
//   - [IDYGTMTLDeviceProfile.InitWithCoder]
//   - [IDYGTMTLDeviceProfile.Version]
//   - [IDYGTMTLDeviceProfile.SetVersion]
type IDYGTMTLDeviceProfile interface {
	objectivec.IObject

	// Topic: Methods

	DefaultSamplePositions() foundation.INSDictionary
	SetDefaultSamplePositions(value foundation.INSDictionary)
	Device() unsafe.Pointer
	SetDevice(value unsafe.Pointer)
	EncodeWithCoder(coder foundation.INSCoder)
	Name() string
	SetName(value string)
	StreamRef() uint64
	SetStreamRef(value uint64)
	SupportedFeatureSets() foundation.INSArray
	SetSupportedFeatureSets(value foundation.INSArray)
	SupportedGPUFamilies() foundation.INSArray
	SetSupportedGPUFamilies(value foundation.INSArray)
	InitWithCoder(coder foundation.INSCoder) DYGTMTLDeviceProfile
	Version() int64
	SetVersion(value int64)
}

// Init initializes the instance.
func (d DYGTMTLDeviceProfile) Init() DYGTMTLDeviceProfile {
	rv := objc.SendIfResponds[DYGTMTLDeviceProfile](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DYGTMTLDeviceProfile) Autorelease() DYGTMTLDeviceProfile {
	rv := objc.SendIfResponds[DYGTMTLDeviceProfile](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDYGTMTLDeviceProfile creates a new DYGTMTLDeviceProfile instance.
func NewDYGTMTLDeviceProfile() DYGTMTLDeviceProfile {
	class := getDYGTMTLDeviceProfileClass()
	rv := objc.SendIfResponds[DYGTMTLDeviceProfile](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDYGTMTLDeviceProfileWithCoder(coder objectivec.IObject) DYGTMTLDeviceProfile {
	instance := getDYGTMTLDeviceProfileClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DYGTMTLDeviceProfile{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return DYGTMTLDeviceProfileFromID(rv)
}

func (d DYGTMTLDeviceProfile) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (d DYGTMTLDeviceProfile) InitWithCoder(coder foundation.INSCoder) DYGTMTLDeviceProfile {
	rv := objc.SendIfResponds[DYGTMTLDeviceProfile](d.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}

func (_DYGTMTLDeviceProfileClass DYGTMTLDeviceProfileClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_DYGTMTLDeviceProfileClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

func (d DYGTMTLDeviceProfile) DefaultSamplePositions() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("defaultSamplePositions"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (d DYGTMTLDeviceProfile) SetDefaultSamplePositions(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setDefaultSamplePositions:"), value)
}
func (d DYGTMTLDeviceProfile) Device() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("device"))
	return rv
}
func (d DYGTMTLDeviceProfile) SetDevice(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setDevice:"), value)
}
func (d DYGTMTLDeviceProfile) Name() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("name"))
	return foundation.NSStringFromID(rv).String()
}
func (d DYGTMTLDeviceProfile) SetName(value string) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setName:"), objc.String(value))
}
func (d DYGTMTLDeviceProfile) StreamRef() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("streamRef"))
	return rv
}
func (d DYGTMTLDeviceProfile) SetStreamRef(value uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setStreamRef:"), value)
}
func (d DYGTMTLDeviceProfile) SupportedFeatureSets() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("supportedFeatureSets"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (d DYGTMTLDeviceProfile) SetSupportedFeatureSets(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setSupportedFeatureSets:"), value)
}
func (d DYGTMTLDeviceProfile) SupportedGPUFamilies() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("supportedGPUFamilies"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (d DYGTMTLDeviceProfile) SetSupportedGPUFamilies(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setSupportedGPUFamilies:"), value)
}
func (d DYGTMTLDeviceProfile) Version() int64 {
	rv := objc.SendIfResponds[int64](d.ID, objc.Sel("version"))
	return rv
}
func (d DYGTMTLDeviceProfile) SetVersion(value int64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setVersion:"), value)
}
