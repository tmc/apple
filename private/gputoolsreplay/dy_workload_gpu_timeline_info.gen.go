// Code generated from Apple documentation for gputoolsreplay. DO NOT EDIT.

package gputoolsreplay

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DYWorkloadGPUTimelineInfo] class.
var (
	_DYWorkloadGPUTimelineInfoClass     DYWorkloadGPUTimelineInfoClass
	_DYWorkloadGPUTimelineInfoClassOnce sync.Once
)

func getDYWorkloadGPUTimelineInfoClass() DYWorkloadGPUTimelineInfoClass {
	_DYWorkloadGPUTimelineInfoClassOnce.Do(func() {
		_DYWorkloadGPUTimelineInfoClass = DYWorkloadGPUTimelineInfoClass{class: objc.GetClass("DYWorkloadGPUTimelineInfo")}
	})
	return _DYWorkloadGPUTimelineInfoClass
}

// GetDYWorkloadGPUTimelineInfoClass returns the class object for DYWorkloadGPUTimelineInfo.
func GetDYWorkloadGPUTimelineInfoClass() DYWorkloadGPUTimelineInfoClass {
	return getDYWorkloadGPUTimelineInfoClass()
}

type DYWorkloadGPUTimelineInfoClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DYWorkloadGPUTimelineInfoClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DYWorkloadGPUTimelineInfoClass) Alloc() DYWorkloadGPUTimelineInfo {
	rv := objc.SendIfResponds[DYWorkloadGPUTimelineInfo](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DYWorkloadGPUTimelineInfo.EncodeWithCoder]
//   - [DYWorkloadGPUTimelineInfo.CreateCounterGroup]
//   - [DYWorkloadGPUTimelineInfo.EnumerateEncoderDerivedData]
//   - [DYWorkloadGPUTimelineInfo.EnumerateEncoderDerivedDataAtIndexWithBlock]
//   - [DYWorkloadGPUTimelineInfo.IsMio]
//   - [DYWorkloadGPUTimelineInfo.MGPUTimelineInfoAtIndex]
//   - [DYWorkloadGPUTimelineInfo.MetalFXCallDuration]
//   - [DYWorkloadGPUTimelineInfo.InitWithCoder]
//   - [DYWorkloadGPUTimelineInfo.Version]
//   - [DYWorkloadGPUTimelineInfo.SetVersion]
//   - [DYWorkloadGPUTimelineInfo.TimeBaseNumerator]
//   - [DYWorkloadGPUTimelineInfo.SetTimeBaseNumerator]
//   - [DYWorkloadGPUTimelineInfo.TimeBaseDenominator]
//   - [DYWorkloadGPUTimelineInfo.SetTimeBaseDenominator]
//   - [DYWorkloadGPUTimelineInfo.MGPUTimelineInfos]
//   - [DYWorkloadGPUTimelineInfo.SetMGPUTimelineInfos]
//   - [DYWorkloadGPUTimelineInfo.AggregatedGPUTimelineInfo]
//   - [DYWorkloadGPUTimelineInfo.SetAggregatedGPUTimelineInfo]
//   - [DYWorkloadGPUTimelineInfo.PerRingSampledDerivedCounters]
//   - [DYWorkloadGPUTimelineInfo.SetPerRingSampledDerivedCounters]
//   - [DYWorkloadGPUTimelineInfo.CoreCounts]
//   - [DYWorkloadGPUTimelineInfo.SetCoreCounts]
//   - [DYWorkloadGPUTimelineInfo.CounterGroups]
//   - [DYWorkloadGPUTimelineInfo.SetCounterGroups]
//   - [DYWorkloadGPUTimelineInfo.DerivedEncoderCounterInfo]
//   - [DYWorkloadGPUTimelineInfo.SetDerivedEncoderCounterInfo]
//   - [DYWorkloadGPUTimelineInfo.ProfiledState]
//   - [DYWorkloadGPUTimelineInfo.SetProfiledState]
//   - [DYWorkloadGPUTimelineInfo.ConsistentStateAchieved]
//   - [DYWorkloadGPUTimelineInfo.SetConsistentStateAchieved]
//   - [DYWorkloadGPUTimelineInfo.RestoreTimestamps]
//   - [DYWorkloadGPUTimelineInfo.SetRestoreTimestamps]
//   - [DYWorkloadGPUTimelineInfo.CoalescedEncoderInfo]
//   - [DYWorkloadGPUTimelineInfo.SetCoalescedEncoderInfo]
type DYWorkloadGPUTimelineInfo struct {
	objectivec.Object
}

// DYWorkloadGPUTimelineInfoFromID constructs a [DYWorkloadGPUTimelineInfo] from an objc.ID.
func DYWorkloadGPUTimelineInfoFromID(id objc.ID) DYWorkloadGPUTimelineInfo {
	return DYWorkloadGPUTimelineInfo{objectivec.Object{ID: id}}
}

// Ensure DYWorkloadGPUTimelineInfo implements IDYWorkloadGPUTimelineInfo.
var _ IDYWorkloadGPUTimelineInfo = DYWorkloadGPUTimelineInfo{}

// An interface definition for the [DYWorkloadGPUTimelineInfo] class.
//
// # Methods
//
//   - [IDYWorkloadGPUTimelineInfo.EncodeWithCoder]
//   - [IDYWorkloadGPUTimelineInfo.CreateCounterGroup]
//   - [IDYWorkloadGPUTimelineInfo.EnumerateEncoderDerivedData]
//   - [IDYWorkloadGPUTimelineInfo.EnumerateEncoderDerivedDataAtIndexWithBlock]
//   - [IDYWorkloadGPUTimelineInfo.IsMio]
//   - [IDYWorkloadGPUTimelineInfo.MGPUTimelineInfoAtIndex]
//   - [IDYWorkloadGPUTimelineInfo.MetalFXCallDuration]
//   - [IDYWorkloadGPUTimelineInfo.InitWithCoder]
//   - [IDYWorkloadGPUTimelineInfo.Version]
//   - [IDYWorkloadGPUTimelineInfo.SetVersion]
//   - [IDYWorkloadGPUTimelineInfo.TimeBaseNumerator]
//   - [IDYWorkloadGPUTimelineInfo.SetTimeBaseNumerator]
//   - [IDYWorkloadGPUTimelineInfo.TimeBaseDenominator]
//   - [IDYWorkloadGPUTimelineInfo.SetTimeBaseDenominator]
//   - [IDYWorkloadGPUTimelineInfo.MGPUTimelineInfos]
//   - [IDYWorkloadGPUTimelineInfo.SetMGPUTimelineInfos]
//   - [IDYWorkloadGPUTimelineInfo.AggregatedGPUTimelineInfo]
//   - [IDYWorkloadGPUTimelineInfo.SetAggregatedGPUTimelineInfo]
//   - [IDYWorkloadGPUTimelineInfo.PerRingSampledDerivedCounters]
//   - [IDYWorkloadGPUTimelineInfo.SetPerRingSampledDerivedCounters]
//   - [IDYWorkloadGPUTimelineInfo.CoreCounts]
//   - [IDYWorkloadGPUTimelineInfo.SetCoreCounts]
//   - [IDYWorkloadGPUTimelineInfo.CounterGroups]
//   - [IDYWorkloadGPUTimelineInfo.SetCounterGroups]
//   - [IDYWorkloadGPUTimelineInfo.DerivedEncoderCounterInfo]
//   - [IDYWorkloadGPUTimelineInfo.SetDerivedEncoderCounterInfo]
//   - [IDYWorkloadGPUTimelineInfo.ProfiledState]
//   - [IDYWorkloadGPUTimelineInfo.SetProfiledState]
//   - [IDYWorkloadGPUTimelineInfo.ConsistentStateAchieved]
//   - [IDYWorkloadGPUTimelineInfo.SetConsistentStateAchieved]
//   - [IDYWorkloadGPUTimelineInfo.RestoreTimestamps]
//   - [IDYWorkloadGPUTimelineInfo.SetRestoreTimestamps]
//   - [IDYWorkloadGPUTimelineInfo.CoalescedEncoderInfo]
//   - [IDYWorkloadGPUTimelineInfo.SetCoalescedEncoderInfo]
type IDYWorkloadGPUTimelineInfo interface {
	objectivec.IObject

	// Topic: Methods

	EncodeWithCoder(coder foundation.INSCoder)
	CreateCounterGroup() objectivec.IObject
	EnumerateEncoderDerivedData(data unsafe.Pointer)
	EnumerateEncoderDerivedDataAtIndexWithBlock(index uint32, block unsafe.Pointer)
	IsMio() bool
	MGPUTimelineInfoAtIndex(index uint64) objectivec.IObject
	MetalFXCallDuration(duration uint64) uint64
	InitWithCoder(coder foundation.INSCoder) DYWorkloadGPUTimelineInfo
	Version() uint32
	SetVersion(value uint32)
	TimeBaseNumerator() uint32
	SetTimeBaseNumerator(value uint32)
	TimeBaseDenominator() uint32
	SetTimeBaseDenominator(value uint32)
	MGPUTimelineInfos() foundation.INSArray
	SetMGPUTimelineInfos(value foundation.INSArray)
	AggregatedGPUTimelineInfo() IDYGPUTimelineInfo
	SetAggregatedGPUTimelineInfo(value IDYGPUTimelineInfo)
	PerRingSampledDerivedCounters() foundation.INSArray
	SetPerRingSampledDerivedCounters(value foundation.INSArray)
	CoreCounts() foundation.INSArray
	SetCoreCounts(value foundation.INSArray)
	CounterGroups() foundation.INSArray
	SetCounterGroups(value foundation.INSArray)
	DerivedEncoderCounterInfo() IDYGPUDerivedEncoderCounterInfo
	SetDerivedEncoderCounterInfo(value IDYGPUDerivedEncoderCounterInfo)
	ProfiledState() uint32
	SetProfiledState(value uint32)
	ConsistentStateAchieved() bool
	SetConsistentStateAchieved(value bool)
	RestoreTimestamps() foundation.INSArray
	SetRestoreTimestamps(value foundation.INSArray)
	CoalescedEncoderInfo() foundation.INSDictionary
	SetCoalescedEncoderInfo(value foundation.INSDictionary)
}

// Init initializes the instance.
func (d DYWorkloadGPUTimelineInfo) Init() DYWorkloadGPUTimelineInfo {
	rv := objc.SendIfResponds[DYWorkloadGPUTimelineInfo](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DYWorkloadGPUTimelineInfo) Autorelease() DYWorkloadGPUTimelineInfo {
	rv := objc.SendIfResponds[DYWorkloadGPUTimelineInfo](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDYWorkloadGPUTimelineInfo creates a new DYWorkloadGPUTimelineInfo instance.
func NewDYWorkloadGPUTimelineInfo() DYWorkloadGPUTimelineInfo {
	class := getDYWorkloadGPUTimelineInfoClass()
	rv := objc.SendIfResponds[DYWorkloadGPUTimelineInfo](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDYWorkloadGPUTimelineInfoWithCoder(coder objectivec.IObject) DYWorkloadGPUTimelineInfo {
	instance := getDYWorkloadGPUTimelineInfoClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return DYWorkloadGPUTimelineInfoFromID(rv)
}

func (d DYWorkloadGPUTimelineInfo) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (d DYWorkloadGPUTimelineInfo) CreateCounterGroup() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("createCounterGroup"))
	return objectivec.Object{ID: rv}
}
func (d DYWorkloadGPUTimelineInfo) EnumerateEncoderDerivedData(data unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("enumerateEncoderDerivedData:"), data)
}
func (d DYWorkloadGPUTimelineInfo) EnumerateEncoderDerivedDataAtIndexWithBlock(index uint32, block unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("enumerateEncoderDerivedDataAtIndex:withBlock:"), index, block)
}
func (d DYWorkloadGPUTimelineInfo) IsMio() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isMio"))
	return rv
}
func (d DYWorkloadGPUTimelineInfo) MGPUTimelineInfoAtIndex(index uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("mGPUTimelineInfoAtIndex:"), index)
	return objectivec.Object{ID: rv}
}
func (d DYWorkloadGPUTimelineInfo) MetalFXCallDuration(duration uint64) uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("metalFXCallDuration:"), duration)
	return rv
}
func (d DYWorkloadGPUTimelineInfo) InitWithCoder(coder foundation.INSCoder) DYWorkloadGPUTimelineInfo {
	rv := objc.SendIfResponds[DYWorkloadGPUTimelineInfo](d.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}

func (_DYWorkloadGPUTimelineInfoClass DYWorkloadGPUTimelineInfoClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_DYWorkloadGPUTimelineInfoClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

func (d DYWorkloadGPUTimelineInfo) Version() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("version"))
	return rv
}
func (d DYWorkloadGPUTimelineInfo) SetVersion(value uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setVersion:"), value)
}
func (d DYWorkloadGPUTimelineInfo) TimeBaseNumerator() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("timeBaseNumerator"))
	return rv
}
func (d DYWorkloadGPUTimelineInfo) SetTimeBaseNumerator(value uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setTimeBaseNumerator:"), value)
}
func (d DYWorkloadGPUTimelineInfo) TimeBaseDenominator() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("timeBaseDenominator"))
	return rv
}
func (d DYWorkloadGPUTimelineInfo) SetTimeBaseDenominator(value uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setTimeBaseDenominator:"), value)
}
func (d DYWorkloadGPUTimelineInfo) MGPUTimelineInfos() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("mGPUTimelineInfos"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (d DYWorkloadGPUTimelineInfo) SetMGPUTimelineInfos(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setMGPUTimelineInfos:"), value)
}
func (d DYWorkloadGPUTimelineInfo) AggregatedGPUTimelineInfo() IDYGPUTimelineInfo {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("aggregatedGPUTimelineInfo"))
	return DYGPUTimelineInfoFromID(objc.ID(rv))
}
func (d DYWorkloadGPUTimelineInfo) SetAggregatedGPUTimelineInfo(value IDYGPUTimelineInfo) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setAggregatedGPUTimelineInfo:"), value)
}
func (d DYWorkloadGPUTimelineInfo) PerRingSampledDerivedCounters() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("perRingSampledDerivedCounters"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (d DYWorkloadGPUTimelineInfo) SetPerRingSampledDerivedCounters(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setPerRingSampledDerivedCounters:"), value)
}
func (d DYWorkloadGPUTimelineInfo) CoreCounts() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("coreCounts"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (d DYWorkloadGPUTimelineInfo) SetCoreCounts(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setCoreCounts:"), value)
}
func (d DYWorkloadGPUTimelineInfo) CounterGroups() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("counterGroups"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (d DYWorkloadGPUTimelineInfo) SetCounterGroups(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setCounterGroups:"), value)
}
func (d DYWorkloadGPUTimelineInfo) DerivedEncoderCounterInfo() IDYGPUDerivedEncoderCounterInfo {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("derivedEncoderCounterInfo"))
	return DYGPUDerivedEncoderCounterInfoFromID(objc.ID(rv))
}
func (d DYWorkloadGPUTimelineInfo) SetDerivedEncoderCounterInfo(value IDYGPUDerivedEncoderCounterInfo) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setDerivedEncoderCounterInfo:"), value)
}
func (d DYWorkloadGPUTimelineInfo) ProfiledState() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("profiledState"))
	return rv
}
func (d DYWorkloadGPUTimelineInfo) SetProfiledState(value uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setProfiledState:"), value)
}
func (d DYWorkloadGPUTimelineInfo) ConsistentStateAchieved() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("consistentStateAchieved"))
	return rv
}
func (d DYWorkloadGPUTimelineInfo) SetConsistentStateAchieved(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setConsistentStateAchieved:"), value)
}
func (d DYWorkloadGPUTimelineInfo) RestoreTimestamps() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("restoreTimestamps"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (d DYWorkloadGPUTimelineInfo) SetRestoreTimestamps(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setRestoreTimestamps:"), value)
}
func (d DYWorkloadGPUTimelineInfo) CoalescedEncoderInfo() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("coalescedEncoderInfo"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (d DYWorkloadGPUTimelineInfo) SetCoalescedEncoderInfo(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setCoalescedEncoderInfo:"), value)
}
