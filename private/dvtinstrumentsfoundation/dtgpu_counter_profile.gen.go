// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"context"
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/internal/objcresult"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTGPUCounterProfile] class.
var (
	_DTGPUCounterProfileClass     DTGPUCounterProfileClass
	_DTGPUCounterProfileClassOnce sync.Once
)

func getDTGPUCounterProfileClass() DTGPUCounterProfileClass {
	_DTGPUCounterProfileClassOnce.Do(func() {
		_DTGPUCounterProfileClass = DTGPUCounterProfileClass{class: objc.GetClass("DTGPUCounterProfile")}
	})
	return _DTGPUCounterProfileClass
}

// GetDTGPUCounterProfileClass returns the class object for DTGPUCounterProfile.
func GetDTGPUCounterProfileClass() DTGPUCounterProfileClass {
	return getDTGPUCounterProfileClass()
}

type DTGPUCounterProfileClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTGPUCounterProfileClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTGPUCounterProfileClass) Alloc() DTGPUCounterProfile {
	rv := objc.SendIfResponds[DTGPUCounterProfile](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DTGPUCounterProfile.AddCounter]
//   - [DTGPUCounterProfile.CounterProfileForHost]
//   - [DTGPUCounterProfile.Counters]
//   - [DTGPUCounterProfile.SetCounters]
//   - [DTGPUCounterProfile.DefaultSampleInterval]
//   - [DTGPUCounterProfile.SetDefaultSampleInterval]
//   - [DTGPUCounterProfile.DerivedCounterScriptPath]
//   - [DTGPUCounterProfile.SetDerivedCounterScriptPath]
//   - [DTGPUCounterProfile.Device]
//   - [DTGPUCounterProfile.SetDevice]
//   - [DTGPUCounterProfile.IsAPS]
//   - [DTGPUCounterProfile.SetIsAPS]
//   - [DTGPUCounterProfile.Prepare]
//   - [DTGPUCounterProfile.Profile]
//   - [DTGPUCounterProfile.ProfileName]
//   - [DTGPUCounterProfile.SetProfileName]
//   - [DTGPUCounterProfile.RingBufferCounts]
//   - [DTGPUCounterProfile.SampleAPS]
//   - [DTGPUCounterProfile.SampleCountersCallback]
//   - [DTGPUCounterProfile.SampleSizes]
//   - [DTGPUCounterProfile.StartVendorFeatures]
//   - [DTGPUCounterProfile.Stop]
//   - [DTGPUCounterProfile.InitWithProfileDevice]
type DTGPUCounterProfile struct {
	objectivec.Object
}

// DTGPUCounterProfileFromID constructs a [DTGPUCounterProfile] from an objc.ID.
func DTGPUCounterProfileFromID(id objc.ID) DTGPUCounterProfile {
	return DTGPUCounterProfile{objectivec.Object{ID: id}}
}

// Ensure DTGPUCounterProfile implements IDTGPUCounterProfile.
var _ IDTGPUCounterProfile = DTGPUCounterProfile{}

// An interface definition for the [DTGPUCounterProfile] class.
//
// # Methods
//
//   - [IDTGPUCounterProfile.AddCounter]
//   - [IDTGPUCounterProfile.CounterProfileForHost]
//   - [IDTGPUCounterProfile.Counters]
//   - [IDTGPUCounterProfile.SetCounters]
//   - [IDTGPUCounterProfile.DefaultSampleInterval]
//   - [IDTGPUCounterProfile.SetDefaultSampleInterval]
//   - [IDTGPUCounterProfile.DerivedCounterScriptPath]
//   - [IDTGPUCounterProfile.SetDerivedCounterScriptPath]
//   - [IDTGPUCounterProfile.Device]
//   - [IDTGPUCounterProfile.SetDevice]
//   - [IDTGPUCounterProfile.IsAPS]
//   - [IDTGPUCounterProfile.SetIsAPS]
//   - [IDTGPUCounterProfile.Prepare]
//   - [IDTGPUCounterProfile.Profile]
//   - [IDTGPUCounterProfile.ProfileName]
//   - [IDTGPUCounterProfile.SetProfileName]
//   - [IDTGPUCounterProfile.RingBufferCounts]
//   - [IDTGPUCounterProfile.SampleAPS]
//   - [IDTGPUCounterProfile.SampleCountersCallback]
//   - [IDTGPUCounterProfile.SampleSizes]
//   - [IDTGPUCounterProfile.StartVendorFeatures]
//   - [IDTGPUCounterProfile.Stop]
//   - [IDTGPUCounterProfile.InitWithProfileDevice]
type IDTGPUCounterProfile interface {
	objectivec.IObject

	// Topic: Methods

	AddCounter(counter objectivec.IObject)
	CounterProfileForHost() objectivec.IObject
	Counters() foundation.INSArray
	SetCounters(value foundation.INSArray)
	DefaultSampleInterval() uint64
	SetDefaultSampleInterval(value uint64)
	DerivedCounterScriptPath() string
	SetDerivedCounterScriptPath(value string)
	Device() unsafe.Pointer
	SetDevice(value unsafe.Pointer)
	IsAPS() bool
	SetIsAPS(value bool)
	Prepare() bool
	Profile() uint64
	ProfileName() string
	SetProfileName(value string)
	RingBufferCounts() objectivec.IObject
	SampleAPS(aps VoidHandler)
	SampleCountersCallback(counters uint64, callback VoidHandler)
	SampleSizes() objectivec.IObject
	StartVendorFeatures(start uint64, features objectivec.IObject) bool
	Stop()
	InitWithProfileDevice(profile uint64, device objectivec.IObject) DTGPUCounterProfile
}

// Init initializes the instance.
func (d DTGPUCounterProfile) Init() DTGPUCounterProfile {
	rv := objc.SendIfResponds[DTGPUCounterProfile](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTGPUCounterProfile) Autorelease() DTGPUCounterProfile {
	rv := objc.SendIfResponds[DTGPUCounterProfile](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTGPUCounterProfile creates a new DTGPUCounterProfile instance.
func NewDTGPUCounterProfile() DTGPUCounterProfile {
	class := getDTGPUCounterProfileClass()
	rv := objc.SendIfResponds[DTGPUCounterProfile](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDTGPUCounterProfileWithProfileDevice(profile uint64, device objectivec.IObject) DTGPUCounterProfile {
	instance := getDTGPUCounterProfileClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithProfile:device:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DTGPUCounterProfile{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithProfile:device:"), profile, device)
	return DTGPUCounterProfileFromID(rv)
}

func (d DTGPUCounterProfile) AddCounter(counter objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("addCounter:"), counter)
}
func (d DTGPUCounterProfile) CounterProfileForHost() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("counterProfileForHost"))
	return objectivec.Object{ID: rv}
}
func (d DTGPUCounterProfile) Prepare() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("prepare"))
	return rv
}
func (d DTGPUCounterProfile) RingBufferCounts() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("ringBufferCounts"))
	return objectivec.Object{ID: rv}
}
func (d DTGPUCounterProfile) SampleAPS(aps VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(aps)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("sampleAPS:"), _block0)
}
func (d DTGPUCounterProfile) SampleCountersCallback(counters uint64, callback VoidHandler) {
	_block1, _cleanup1 := NewVoidBlock(callback)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("sampleCounters:callback:"), counters, _block1)
}
func (d DTGPUCounterProfile) SampleSizes() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("sampleSizes"))
	return objectivec.Object{ID: rv}
}
func (d DTGPUCounterProfile) StartVendorFeatures(start uint64, features objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("start:vendorFeatures:"), start, features)
	return rv
}
func (d DTGPUCounterProfile) Stop() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("stop"))
}
func (d DTGPUCounterProfile) InitWithProfileDevice(profile uint64, device objectivec.IObject) DTGPUCounterProfile {
	rv := objc.SendIfResponds[DTGPUCounterProfile](d.ID, objc.Sel("initWithProfile:device:"), profile, device)
	return rv
}

func (d DTGPUCounterProfile) Counters() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("counters"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (d DTGPUCounterProfile) SetCounters(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setCounters:"), value)
}
func (d DTGPUCounterProfile) DefaultSampleInterval() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("defaultSampleInterval"))
	return rv
}
func (d DTGPUCounterProfile) SetDefaultSampleInterval(value uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setDefaultSampleInterval:"), value)
}
func (d DTGPUCounterProfile) DerivedCounterScriptPath() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("derivedCounterScriptPath"))
	return foundation.NSStringFromID(rv).String()
}
func (d DTGPUCounterProfile) SetDerivedCounterScriptPath(value string) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setDerivedCounterScriptPath:"), objc.String(value))
}
func (d DTGPUCounterProfile) Device() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("device"))
	return rv
}
func (d DTGPUCounterProfile) SetDevice(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setDevice:"), value)
}
func (d DTGPUCounterProfile) IsAPS() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isAPS"))
	return rv
}
func (d DTGPUCounterProfile) SetIsAPS(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setIsAPS:"), value)
}
func (d DTGPUCounterProfile) Profile() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("profile"))
	return rv
}
func (d DTGPUCounterProfile) ProfileName() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("profileName"))
	return foundation.NSStringFromID(rv).String()
}
func (d DTGPUCounterProfile) SetProfileName(value string) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setProfileName:"), objc.String(value))
}

// SampleAPSSync is a synchronous wrapper around [DTGPUCounterProfile.SampleAPS].
// It blocks until the completion handler fires or the context is cancelled.
func (d DTGPUCounterProfile) SampleAPSSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	d.SampleAPS(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// SampleCountersCallbackSync is a synchronous wrapper around [DTGPUCounterProfile.SampleCountersCallback].
// It blocks until the completion handler fires or the context is cancelled.
func (d DTGPUCounterProfile) SampleCountersCallbackSync(ctx context.Context, counters uint64) error {
	done := objcresult.New(func(*struct{}) {})
	d.SampleCountersCallback(counters, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}
