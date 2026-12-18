// Code generated from Apple documentation for gtshaderprofiler. DO NOT EDIT.

package gtshaderprofiler

import (
	"context"
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/internal/objcresult"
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
//   - [DYWorkloadGPUTimelineInfo.AggregatedGPUTimelineInfo]
//   - [DYWorkloadGPUTimelineInfo.SetAggregatedGPUTimelineInfo]
//   - [DYWorkloadGPUTimelineInfo.CoalescedEncoderInfo]
//   - [DYWorkloadGPUTimelineInfo.SetCoalescedEncoderInfo]
//   - [DYWorkloadGPUTimelineInfo.ConsistentStateAchieved]
//   - [DYWorkloadGPUTimelineInfo.SetConsistentStateAchieved]
//   - [DYWorkloadGPUTimelineInfo.CoreCounts]
//   - [DYWorkloadGPUTimelineInfo.SetCoreCounts]
//   - [DYWorkloadGPUTimelineInfo.CounterGroups]
//   - [DYWorkloadGPUTimelineInfo.SetCounterGroups]
//   - [DYWorkloadGPUTimelineInfo.CreateCounterGroup]
//   - [DYWorkloadGPUTimelineInfo.DerivedEncoderCounterInfo]
//   - [DYWorkloadGPUTimelineInfo.SetDerivedEncoderCounterInfo]
//   - [DYWorkloadGPUTimelineInfo.EncodeWithCoder]
//   - [DYWorkloadGPUTimelineInfo.EnumerateEncoderDerivedData]
//   - [DYWorkloadGPUTimelineInfo.EnumerateEncoderDerivedDataAtIndexWithBlock]
//   - [DYWorkloadGPUTimelineInfo.IsMio]
//   - [DYWorkloadGPUTimelineInfo.MGPUTimelineInfoAtIndex]
//   - [DYWorkloadGPUTimelineInfo.MGPUTimelineInfos]
//   - [DYWorkloadGPUTimelineInfo.SetMGPUTimelineInfos]
//   - [DYWorkloadGPUTimelineInfo.MetalFXCallDuration]
//   - [DYWorkloadGPUTimelineInfo.PerRingSampledDerivedCounters]
//   - [DYWorkloadGPUTimelineInfo.SetPerRingSampledDerivedCounters]
//   - [DYWorkloadGPUTimelineInfo.ProfiledState]
//   - [DYWorkloadGPUTimelineInfo.SetProfiledState]
//   - [DYWorkloadGPUTimelineInfo.RestoreTimestamps]
//   - [DYWorkloadGPUTimelineInfo.SetRestoreTimestamps]
//   - [DYWorkloadGPUTimelineInfo.TimeBaseDenominator]
//   - [DYWorkloadGPUTimelineInfo.SetTimeBaseDenominator]
//   - [DYWorkloadGPUTimelineInfo.TimeBaseNumerator]
//   - [DYWorkloadGPUTimelineInfo.SetTimeBaseNumerator]
//   - [DYWorkloadGPUTimelineInfo.InitWithCoder]
//   - [DYWorkloadGPUTimelineInfo.Version]
//   - [DYWorkloadGPUTimelineInfo.SetVersion]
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
//   - [IDYWorkloadGPUTimelineInfo.AggregatedGPUTimelineInfo]
//   - [IDYWorkloadGPUTimelineInfo.SetAggregatedGPUTimelineInfo]
//   - [IDYWorkloadGPUTimelineInfo.CoalescedEncoderInfo]
//   - [IDYWorkloadGPUTimelineInfo.SetCoalescedEncoderInfo]
//   - [IDYWorkloadGPUTimelineInfo.ConsistentStateAchieved]
//   - [IDYWorkloadGPUTimelineInfo.SetConsistentStateAchieved]
//   - [IDYWorkloadGPUTimelineInfo.CoreCounts]
//   - [IDYWorkloadGPUTimelineInfo.SetCoreCounts]
//   - [IDYWorkloadGPUTimelineInfo.CounterGroups]
//   - [IDYWorkloadGPUTimelineInfo.SetCounterGroups]
//   - [IDYWorkloadGPUTimelineInfo.CreateCounterGroup]
//   - [IDYWorkloadGPUTimelineInfo.DerivedEncoderCounterInfo]
//   - [IDYWorkloadGPUTimelineInfo.SetDerivedEncoderCounterInfo]
//   - [IDYWorkloadGPUTimelineInfo.EncodeWithCoder]
//   - [IDYWorkloadGPUTimelineInfo.EnumerateEncoderDerivedData]
//   - [IDYWorkloadGPUTimelineInfo.EnumerateEncoderDerivedDataAtIndexWithBlock]
//   - [IDYWorkloadGPUTimelineInfo.IsMio]
//   - [IDYWorkloadGPUTimelineInfo.MGPUTimelineInfoAtIndex]
//   - [IDYWorkloadGPUTimelineInfo.MGPUTimelineInfos]
//   - [IDYWorkloadGPUTimelineInfo.SetMGPUTimelineInfos]
//   - [IDYWorkloadGPUTimelineInfo.MetalFXCallDuration]
//   - [IDYWorkloadGPUTimelineInfo.PerRingSampledDerivedCounters]
//   - [IDYWorkloadGPUTimelineInfo.SetPerRingSampledDerivedCounters]
//   - [IDYWorkloadGPUTimelineInfo.ProfiledState]
//   - [IDYWorkloadGPUTimelineInfo.SetProfiledState]
//   - [IDYWorkloadGPUTimelineInfo.RestoreTimestamps]
//   - [IDYWorkloadGPUTimelineInfo.SetRestoreTimestamps]
//   - [IDYWorkloadGPUTimelineInfo.TimeBaseDenominator]
//   - [IDYWorkloadGPUTimelineInfo.SetTimeBaseDenominator]
//   - [IDYWorkloadGPUTimelineInfo.TimeBaseNumerator]
//   - [IDYWorkloadGPUTimelineInfo.SetTimeBaseNumerator]
//   - [IDYWorkloadGPUTimelineInfo.InitWithCoder]
//   - [IDYWorkloadGPUTimelineInfo.Version]
//   - [IDYWorkloadGPUTimelineInfo.SetVersion]
type IDYWorkloadGPUTimelineInfo interface {
	objectivec.IObject

	// Topic: Methods

	AggregatedGPUTimelineInfo() IDYGPUTimelineInfo
	SetAggregatedGPUTimelineInfo(value IDYGPUTimelineInfo)
	CoalescedEncoderInfo() foundation.INSDictionary
	SetCoalescedEncoderInfo(value foundation.INSDictionary)
	ConsistentStateAchieved() bool
	SetConsistentStateAchieved(value bool)
	CoreCounts() foundation.INSArray
	SetCoreCounts(value foundation.INSArray)
	CounterGroups() foundation.INSArray
	SetCounterGroups(value foundation.INSArray)
	CreateCounterGroup() objectivec.IObject
	DerivedEncoderCounterInfo() IDYGPUDerivedEncoderCounterInfo
	SetDerivedEncoderCounterInfo(value IDYGPUDerivedEncoderCounterInfo)
	EncodeWithCoder(coder foundation.INSCoder)
	EnumerateEncoderDerivedData(data VoidHandler)
	EnumerateEncoderDerivedDataAtIndexWithBlock(index uint32, block VoidHandler)
	IsMio() bool
	MGPUTimelineInfoAtIndex(index uint64) objectivec.IObject
	MGPUTimelineInfos() foundation.INSArray
	SetMGPUTimelineInfos(value foundation.INSArray)
	MetalFXCallDuration(duration uint64) uint64
	PerRingSampledDerivedCounters() foundation.INSArray
	SetPerRingSampledDerivedCounters(value foundation.INSArray)
	ProfiledState() uint32
	SetProfiledState(value uint32)
	RestoreTimestamps() foundation.INSArray
	SetRestoreTimestamps(value foundation.INSArray)
	TimeBaseDenominator() uint32
	SetTimeBaseDenominator(value uint32)
	TimeBaseNumerator() uint32
	SetTimeBaseNumerator(value uint32)
	InitWithCoder(coder foundation.INSCoder) DYWorkloadGPUTimelineInfo
	Version() uint32
	SetVersion(value uint32)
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
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DYWorkloadGPUTimelineInfo{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return DYWorkloadGPUTimelineInfoFromID(rv)
}

func (d DYWorkloadGPUTimelineInfo) CreateCounterGroup() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("createCounterGroup"))
	return objectivec.Object{ID: rv}
}
func (d DYWorkloadGPUTimelineInfo) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (d DYWorkloadGPUTimelineInfo) EnumerateEncoderDerivedData(data VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(data)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("enumerateEncoderDerivedData:"), _block0)
}
func (d DYWorkloadGPUTimelineInfo) EnumerateEncoderDerivedDataAtIndexWithBlock(index uint32, block VoidHandler) {
	_block1, _cleanup1 := NewVoidBlock(block)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("enumerateEncoderDerivedDataAtIndex:withBlock:"), index, _block1)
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

func (d DYWorkloadGPUTimelineInfo) AggregatedGPUTimelineInfo() IDYGPUTimelineInfo {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("aggregatedGPUTimelineInfo"))
	return DYGPUTimelineInfoFromID(objc.ID(rv))
}
func (d DYWorkloadGPUTimelineInfo) SetAggregatedGPUTimelineInfo(value IDYGPUTimelineInfo) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setAggregatedGPUTimelineInfo:"), value)
}
func (d DYWorkloadGPUTimelineInfo) CoalescedEncoderInfo() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("coalescedEncoderInfo"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (d DYWorkloadGPUTimelineInfo) SetCoalescedEncoderInfo(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setCoalescedEncoderInfo:"), value)
}
func (d DYWorkloadGPUTimelineInfo) ConsistentStateAchieved() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("consistentStateAchieved"))
	return rv
}
func (d DYWorkloadGPUTimelineInfo) SetConsistentStateAchieved(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setConsistentStateAchieved:"), value)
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
func (d DYWorkloadGPUTimelineInfo) MGPUTimelineInfos() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("mGPUTimelineInfos"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (d DYWorkloadGPUTimelineInfo) SetMGPUTimelineInfos(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setMGPUTimelineInfos:"), value)
}
func (d DYWorkloadGPUTimelineInfo) PerRingSampledDerivedCounters() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("perRingSampledDerivedCounters"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (d DYWorkloadGPUTimelineInfo) SetPerRingSampledDerivedCounters(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setPerRingSampledDerivedCounters:"), value)
}
func (d DYWorkloadGPUTimelineInfo) ProfiledState() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("profiledState"))
	return rv
}
func (d DYWorkloadGPUTimelineInfo) SetProfiledState(value uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setProfiledState:"), value)
}
func (d DYWorkloadGPUTimelineInfo) RestoreTimestamps() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("restoreTimestamps"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (d DYWorkloadGPUTimelineInfo) SetRestoreTimestamps(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setRestoreTimestamps:"), value)
}
func (d DYWorkloadGPUTimelineInfo) TimeBaseDenominator() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("timeBaseDenominator"))
	return rv
}
func (d DYWorkloadGPUTimelineInfo) SetTimeBaseDenominator(value uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setTimeBaseDenominator:"), value)
}
func (d DYWorkloadGPUTimelineInfo) TimeBaseNumerator() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("timeBaseNumerator"))
	return rv
}
func (d DYWorkloadGPUTimelineInfo) SetTimeBaseNumerator(value uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setTimeBaseNumerator:"), value)
}
func (d DYWorkloadGPUTimelineInfo) Version() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("version"))
	return rv
}
func (d DYWorkloadGPUTimelineInfo) SetVersion(value uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setVersion:"), value)
}

// EnumerateEncoderDerivedDataSync is a synchronous wrapper around [DYWorkloadGPUTimelineInfo.EnumerateEncoderDerivedData].
// It blocks until the completion handler fires or the context is cancelled.
func (d DYWorkloadGPUTimelineInfo) EnumerateEncoderDerivedDataSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	d.EnumerateEncoderDerivedData(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// EnumerateEncoderDerivedDataAtIndexWithBlockSync is a synchronous wrapper around [DYWorkloadGPUTimelineInfo.EnumerateEncoderDerivedDataAtIndexWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (d DYWorkloadGPUTimelineInfo) EnumerateEncoderDerivedDataAtIndexWithBlockSync(ctx context.Context, index uint32) error {
	done := objcresult.New(func(*struct{}) {})
	d.EnumerateEncoderDerivedDataAtIndexWithBlock(index, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}
