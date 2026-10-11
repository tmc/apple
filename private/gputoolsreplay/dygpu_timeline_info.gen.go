// Code generated from Apple documentation for gputoolsreplay. DO NOT EDIT.

package gputoolsreplay

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DYGPUTimelineInfo] class.
var (
	_DYGPUTimelineInfoClass     DYGPUTimelineInfoClass
	_DYGPUTimelineInfoClassOnce sync.Once
)

func getDYGPUTimelineInfoClass() DYGPUTimelineInfoClass {
	_DYGPUTimelineInfoClassOnce.Do(func() {
		_DYGPUTimelineInfoClass = DYGPUTimelineInfoClass{class: objc.GetClass("DYGPUTimelineInfo")}
	})
	return _DYGPUTimelineInfoClass
}

// GetDYGPUTimelineInfoClass returns the class object for DYGPUTimelineInfo.
func GetDYGPUTimelineInfoClass() DYGPUTimelineInfoClass {
	return getDYGPUTimelineInfoClass()
}

type DYGPUTimelineInfoClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DYGPUTimelineInfoClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DYGPUTimelineInfoClass) Alloc() DYGPUTimelineInfo {
	rv := objc.SendIfResponds[DYGPUTimelineInfo](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DYGPUTimelineInfo.EncodeWithCoder]
//   - [DYGPUTimelineInfo.SetVersion]
//   - [DYGPUTimelineInfo.EnumerateActiveShadersForAllSamples]
//   - [DYGPUTimelineInfo.EnumerateActiveShadersForSampleAtIndexWithBlock]
//   - [DYGPUTimelineInfo.InitWithCoder]
//   - [DYGPUTimelineInfo.NumPeriodicSamples]
//   - [DYGPUTimelineInfo.SetNumPeriodicSamples]
//   - [DYGPUTimelineInfo.Timestamps]
//   - [DYGPUTimelineInfo.SetTimestamps]
//   - [DYGPUTimelineInfo.DerivedCounters]
//   - [DYGPUTimelineInfo.SetDerivedCounters]
//   - [DYGPUTimelineInfo.DerivedCounterNames]
//   - [DYGPUTimelineInfo.SetDerivedCounterNames]
//   - [DYGPUTimelineInfo.ActiveShadersPerPeriodicSample]
//   - [DYGPUTimelineInfo.SetActiveShadersPerPeriodicSample]
//   - [DYGPUTimelineInfo.ActiveCoreInfoMasksPerPeriodicSample]
//   - [DYGPUTimelineInfo.SetActiveCoreInfoMasksPerPeriodicSample]
//   - [DYGPUTimelineInfo.NumActiveShadersPerPeriodicSample]
//   - [DYGPUTimelineInfo.SetNumActiveShadersPerPeriodicSample]
//   - [DYGPUTimelineInfo.EncoderTimelineInfos]
//   - [DYGPUTimelineInfo.SetEncoderTimelineInfos]
//   - [DYGPUTimelineInfo.MetalFXTimelineInfo]
//   - [DYGPUTimelineInfo.SetMetalFXTimelineInfo]
type DYGPUTimelineInfo struct {
	objectivec.Object
}

// DYGPUTimelineInfoFromID constructs a [DYGPUTimelineInfo] from an objc.ID.
func DYGPUTimelineInfoFromID(id objc.ID) DYGPUTimelineInfo {
	return DYGPUTimelineInfo{objectivec.Object{ID: id}}
}

// Ensure DYGPUTimelineInfo implements IDYGPUTimelineInfo.
var _ IDYGPUTimelineInfo = DYGPUTimelineInfo{}

// An interface definition for the [DYGPUTimelineInfo] class.
//
// # Methods
//
//   - [IDYGPUTimelineInfo.EncodeWithCoder]
//   - [IDYGPUTimelineInfo.SetVersion]
//   - [IDYGPUTimelineInfo.EnumerateActiveShadersForAllSamples]
//   - [IDYGPUTimelineInfo.EnumerateActiveShadersForSampleAtIndexWithBlock]
//   - [IDYGPUTimelineInfo.InitWithCoder]
//   - [IDYGPUTimelineInfo.NumPeriodicSamples]
//   - [IDYGPUTimelineInfo.SetNumPeriodicSamples]
//   - [IDYGPUTimelineInfo.Timestamps]
//   - [IDYGPUTimelineInfo.SetTimestamps]
//   - [IDYGPUTimelineInfo.DerivedCounters]
//   - [IDYGPUTimelineInfo.SetDerivedCounters]
//   - [IDYGPUTimelineInfo.DerivedCounterNames]
//   - [IDYGPUTimelineInfo.SetDerivedCounterNames]
//   - [IDYGPUTimelineInfo.ActiveShadersPerPeriodicSample]
//   - [IDYGPUTimelineInfo.SetActiveShadersPerPeriodicSample]
//   - [IDYGPUTimelineInfo.ActiveCoreInfoMasksPerPeriodicSample]
//   - [IDYGPUTimelineInfo.SetActiveCoreInfoMasksPerPeriodicSample]
//   - [IDYGPUTimelineInfo.NumActiveShadersPerPeriodicSample]
//   - [IDYGPUTimelineInfo.SetNumActiveShadersPerPeriodicSample]
//   - [IDYGPUTimelineInfo.EncoderTimelineInfos]
//   - [IDYGPUTimelineInfo.SetEncoderTimelineInfos]
//   - [IDYGPUTimelineInfo.MetalFXTimelineInfo]
//   - [IDYGPUTimelineInfo.SetMetalFXTimelineInfo]
type IDYGPUTimelineInfo interface {
	objectivec.IObject

	// Topic: Methods

	EncodeWithCoder(coder foundation.INSCoder)
	SetVersion(version uint32)
	EnumerateActiveShadersForAllSamples(samples unsafe.Pointer)
	EnumerateActiveShadersForSampleAtIndexWithBlock(index uint32, block unsafe.Pointer)
	InitWithCoder(coder foundation.INSCoder) DYGPUTimelineInfo
	NumPeriodicSamples() uint32
	SetNumPeriodicSamples(value uint32)
	Timestamps() foundation.NSData
	SetTimestamps(value foundation.NSData)
	DerivedCounters() foundation.NSData
	SetDerivedCounters(value foundation.NSData)
	DerivedCounterNames() foundation.INSArray
	SetDerivedCounterNames(value foundation.INSArray)
	ActiveShadersPerPeriodicSample() foundation.NSData
	SetActiveShadersPerPeriodicSample(value foundation.NSData)
	ActiveCoreInfoMasksPerPeriodicSample() foundation.NSData
	SetActiveCoreInfoMasksPerPeriodicSample(value foundation.NSData)
	NumActiveShadersPerPeriodicSample() foundation.NSData
	SetNumActiveShadersPerPeriodicSample(value foundation.NSData)
	EncoderTimelineInfos() foundation.NSData
	SetEncoderTimelineInfos(value foundation.NSData)
	MetalFXTimelineInfo() foundation.NSData
	SetMetalFXTimelineInfo(value foundation.NSData)
}

// Init initializes the instance.
func (d DYGPUTimelineInfo) Init() DYGPUTimelineInfo {
	rv := objc.SendIfResponds[DYGPUTimelineInfo](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DYGPUTimelineInfo) Autorelease() DYGPUTimelineInfo {
	rv := objc.SendIfResponds[DYGPUTimelineInfo](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDYGPUTimelineInfo creates a new DYGPUTimelineInfo instance.
func NewDYGPUTimelineInfo() DYGPUTimelineInfo {
	class := getDYGPUTimelineInfoClass()
	rv := objc.SendIfResponds[DYGPUTimelineInfo](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDYGPUTimelineInfoWithCoder(coder objectivec.IObject) DYGPUTimelineInfo {
	instance := getDYGPUTimelineInfoClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return DYGPUTimelineInfoFromID(rv)
}

func (d DYGPUTimelineInfo) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (d DYGPUTimelineInfo) SetVersion(version uint32) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("setVersion:"), version)
}
func (d DYGPUTimelineInfo) EnumerateActiveShadersForAllSamples(samples unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("enumerateActiveShadersForAllSamples:"), samples)
}
func (d DYGPUTimelineInfo) EnumerateActiveShadersForSampleAtIndexWithBlock(index uint32, block unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("enumerateActiveShadersForSampleAtIndex:withBlock:"), index, block)
}
func (d DYGPUTimelineInfo) InitWithCoder(coder foundation.INSCoder) DYGPUTimelineInfo {
	rv := objc.SendIfResponds[DYGPUTimelineInfo](d.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}

func (_DYGPUTimelineInfoClass DYGPUTimelineInfoClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_DYGPUTimelineInfoClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

func (d DYGPUTimelineInfo) NumPeriodicSamples() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("numPeriodicSamples"))
	return rv
}
func (d DYGPUTimelineInfo) SetNumPeriodicSamples(value uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setNumPeriodicSamples:"), value)
}
func (d DYGPUTimelineInfo) Timestamps() foundation.NSData {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("timestamps"))
	return foundation.NSDataFromID(objc.ID(rv))
}
func (d DYGPUTimelineInfo) SetTimestamps(value foundation.NSData) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setTimestamps:"), value)
}
func (d DYGPUTimelineInfo) DerivedCounters() foundation.NSData {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("derivedCounters"))
	return foundation.NSDataFromID(objc.ID(rv))
}
func (d DYGPUTimelineInfo) SetDerivedCounters(value foundation.NSData) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setDerivedCounters:"), value)
}
func (d DYGPUTimelineInfo) DerivedCounterNames() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("derivedCounterNames"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (d DYGPUTimelineInfo) SetDerivedCounterNames(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setDerivedCounterNames:"), value)
}
func (d DYGPUTimelineInfo) ActiveShadersPerPeriodicSample() foundation.NSData {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("activeShadersPerPeriodicSample"))
	return foundation.NSDataFromID(objc.ID(rv))
}
func (d DYGPUTimelineInfo) SetActiveShadersPerPeriodicSample(value foundation.NSData) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setActiveShadersPerPeriodicSample:"), value)
}
func (d DYGPUTimelineInfo) ActiveCoreInfoMasksPerPeriodicSample() foundation.NSData {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("activeCoreInfoMasksPerPeriodicSample"))
	return foundation.NSDataFromID(objc.ID(rv))
}
func (d DYGPUTimelineInfo) SetActiveCoreInfoMasksPerPeriodicSample(value foundation.NSData) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setActiveCoreInfoMasksPerPeriodicSample:"), value)
}
func (d DYGPUTimelineInfo) NumActiveShadersPerPeriodicSample() foundation.NSData {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("numActiveShadersPerPeriodicSample"))
	return foundation.NSDataFromID(objc.ID(rv))
}
func (d DYGPUTimelineInfo) SetNumActiveShadersPerPeriodicSample(value foundation.NSData) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setNumActiveShadersPerPeriodicSample:"), value)
}
func (d DYGPUTimelineInfo) EncoderTimelineInfos() foundation.NSData {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("encoderTimelineInfos"))
	return foundation.NSDataFromID(objc.ID(rv))
}
func (d DYGPUTimelineInfo) SetEncoderTimelineInfos(value foundation.NSData) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setEncoderTimelineInfos:"), value)
}
func (d DYGPUTimelineInfo) MetalFXTimelineInfo() foundation.NSData {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("metalFXTimelineInfo"))
	return foundation.NSDataFromID(objc.ID(rv))
}
func (d DYGPUTimelineInfo) SetMetalFXTimelineInfo(value foundation.NSData) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setMetalFXTimelineInfo:"), value)
}
