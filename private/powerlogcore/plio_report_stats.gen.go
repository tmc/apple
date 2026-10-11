// Code generated from Apple documentation for powerlogcore. DO NOT EDIT.

package powerlogcore

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [PLIOReportStats] class.
var (
	_PLIOReportStatsClass     PLIOReportStatsClass
	_PLIOReportStatsClassOnce sync.Once
)

func getPLIOReportStatsClass() PLIOReportStatsClass {
	_PLIOReportStatsClassOnce.Do(func() {
		_PLIOReportStatsClass = PLIOReportStatsClass{class: objc.GetClass("PLIOReportStats")}
	})
	return _PLIOReportStatsClass
}

// GetPLIOReportStatsClass returns the class object for PLIOReportStats.
func GetPLIOReportStatsClass() PLIOReportStatsClass {
	return getPLIOReportStatsClass()
}

type PLIOReportStatsClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (pc PLIOReportStatsClass) Class() objc.Class {
	return pc.class
}

// Alloc allocates memory for a new instance of the class.
func (pc PLIOReportStatsClass) Alloc() PLIOReportStats {
	rv := objc.SendIfResponds[PLIOReportStats](objc.ID(pc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [PLIOReportStats.ParseIOReportSample]
//   - [PLIOReportStats._parseIOReportSampleFromStatsConvertingUnitToUnityScale]
//   - [PLIOReportStats.UpdateStats]
//   - [PLIOReportStats._calculateDeltaFromPreviousStatsToCurrentStats]
//   - [PLIOReportStats.GetCurrentStats]
//   - [PLIOReportStats.DeltaValueForStateChannelAtIndex]
//   - [PLIOReportStats._convertValueToUnityScaleFromUnit]
//   - [PLIOReportStats.CurrentValueForStateChannelAtIndex]
//   - [PLIOReportStats.SubscribeToGroupAndSubGroupWithChannelIDs]
//   - [PLIOReportStats.CalculateDeltaFromPreviousSamplesConvertingUnitToUnityScale]
//   - [PLIOReportStats.UpdateStatsWithBlock]
//   - [PLIOReportStats.ParseSimpleDeltaSample]
//   - [PLIOReportStats.SubscribeToGroupAndSubGroup]
//   - [PLIOReportStats.ClearSubscription]
//   - [PLIOReportStats.CalculateDeltaFromPreviousSamples]
//   - [PLIOReportStats.CurrentValueForSimpleChannel]
//   - [PLIOReportStats.GetSampleDuration]
//   - [PLIOReportStats.DeltaValueForSimpleChannel]
//   - [PLIOReportStats.GetDeltaStats]
//   - [PLIOReportStats.Dealloc]
//   - [PLIOReportStats._init]
//   - [PLIOReportStats.SubscribeToGroupAndSubGroupWithChannelIDsManualChannelOnly]
//   - [PLIOReportStats.InitWithGroupAndSubGroupWithChannelIDsManualChannelOnly]
//   - [PLIOReportStats.InitWithGroupAndSubGroupWithChannelIDs]
//   - [PLIOReportStats.InitWithGroupAndSubGroup]
//   - [PLIOReportStats.InitWithDriverNameWithGroup]
//   - [PLIOReportStats.DriverName]
//   - [PLIOReportStats.SetDriverName]
//   - [PLIOReportStats.PreviousIOReportSample]
//   - [PLIOReportStats.SetPreviousIOReportSample]
//   - [PLIOReportStats.IoReportSample]
//   - [PLIOReportStats.SetIoReportSample]
//   - [PLIOReportStats.SampleTime]
//   - [PLIOReportStats.SetSampleTime]
//   - [PLIOReportStats.SampleTimePrevious]
//   - [PLIOReportStats.SetSampleTimePrevious]
//   - [PLIOReportStats.Subscription]
//   - [PLIOReportStats.SetSubscription]
//   - [PLIOReportStats.SubscribedChannels]
//   - [PLIOReportStats.SetSubscribedChannels]
type PLIOReportStats struct {
	objectivec.Object
}

// PLIOReportStatsFromID constructs a [PLIOReportStats] from an objc.ID.
func PLIOReportStatsFromID(id objc.ID) PLIOReportStats {
	return PLIOReportStats{objectivec.Object{ID: id}}
}

// Ensure PLIOReportStats implements IPLIOReportStats.
var _ IPLIOReportStats = PLIOReportStats{}

// An interface definition for the [PLIOReportStats] class.
//
// # Methods
//
//   - [IPLIOReportStats.ParseIOReportSample]
//   - [IPLIOReportStats._parseIOReportSampleFromStatsConvertingUnitToUnityScale]
//   - [IPLIOReportStats.UpdateStats]
//   - [IPLIOReportStats._calculateDeltaFromPreviousStatsToCurrentStats]
//   - [IPLIOReportStats.GetCurrentStats]
//   - [IPLIOReportStats.DeltaValueForStateChannelAtIndex]
//   - [IPLIOReportStats._convertValueToUnityScaleFromUnit]
//   - [IPLIOReportStats.CurrentValueForStateChannelAtIndex]
//   - [IPLIOReportStats.SubscribeToGroupAndSubGroupWithChannelIDs]
//   - [IPLIOReportStats.CalculateDeltaFromPreviousSamplesConvertingUnitToUnityScale]
//   - [IPLIOReportStats.UpdateStatsWithBlock]
//   - [IPLIOReportStats.ParseSimpleDeltaSample]
//   - [IPLIOReportStats.SubscribeToGroupAndSubGroup]
//   - [IPLIOReportStats.ClearSubscription]
//   - [IPLIOReportStats.CalculateDeltaFromPreviousSamples]
//   - [IPLIOReportStats.CurrentValueForSimpleChannel]
//   - [IPLIOReportStats.GetSampleDuration]
//   - [IPLIOReportStats.DeltaValueForSimpleChannel]
//   - [IPLIOReportStats.GetDeltaStats]
//   - [IPLIOReportStats.Dealloc]
//   - [IPLIOReportStats._init]
//   - [IPLIOReportStats.SubscribeToGroupAndSubGroupWithChannelIDsManualChannelOnly]
//   - [IPLIOReportStats.InitWithGroupAndSubGroupWithChannelIDsManualChannelOnly]
//   - [IPLIOReportStats.InitWithGroupAndSubGroupWithChannelIDs]
//   - [IPLIOReportStats.InitWithGroupAndSubGroup]
//   - [IPLIOReportStats.InitWithDriverNameWithGroup]
//   - [IPLIOReportStats.DriverName]
//   - [IPLIOReportStats.SetDriverName]
//   - [IPLIOReportStats.PreviousIOReportSample]
//   - [IPLIOReportStats.SetPreviousIOReportSample]
//   - [IPLIOReportStats.IoReportSample]
//   - [IPLIOReportStats.SetIoReportSample]
//   - [IPLIOReportStats.SampleTime]
//   - [IPLIOReportStats.SetSampleTime]
//   - [IPLIOReportStats.SampleTimePrevious]
//   - [IPLIOReportStats.SetSampleTimePrevious]
//   - [IPLIOReportStats.Subscription]
//   - [IPLIOReportStats.SetSubscription]
//   - [IPLIOReportStats.SubscribedChannels]
//   - [IPLIOReportStats.SetSubscribedChannels]
type IPLIOReportStats interface {
	objectivec.IObject

	// Topic: Methods

	ParseIOReportSample() objectivec.IObject
	_parseIOReportSampleFromStatsConvertingUnitToUnityScale(stats objectivec.IObject, scale bool) objectivec.IObject
	UpdateStats() bool
	_calculateDeltaFromPreviousStatsToCurrentStats(stats objectivec.IObject, stats2 objectivec.IObject) objectivec.IObject
	GetCurrentStats() objectivec.IObject
	DeltaValueForStateChannelAtIndex(channel objectivec.IObject, index int) objectivec.IObject
	_convertValueToUnityScaleFromUnit(value int64, unit uint64) float64
	CurrentValueForStateChannelAtIndex(channel objectivec.IObject, index int) objectivec.IObject
	SubscribeToGroupAndSubGroupWithChannelIDs(group objectivec.IObject, group2 objectivec.IObject, ids objectivec.IObject) bool
	CalculateDeltaFromPreviousSamplesConvertingUnitToUnityScale(scale bool) objectivec.IObject
	UpdateStatsWithBlock(block unsafe.Pointer) bool
	ParseSimpleDeltaSample() objectivec.IObject
	SubscribeToGroupAndSubGroup(group objectivec.IObject, group2 objectivec.IObject) bool
	ClearSubscription()
	CalculateDeltaFromPreviousSamples() objectivec.IObject
	CurrentValueForSimpleChannel(channel objectivec.IObject) objectivec.IObject
	GetSampleDuration() float64
	DeltaValueForSimpleChannel(channel objectivec.IObject) objectivec.IObject
	GetDeltaStats() objectivec.IObject
	Dealloc()
	_init() objectivec.IObject
	SubscribeToGroupAndSubGroupWithChannelIDsManualChannelOnly(group objectivec.IObject, group2 objectivec.IObject, ids objectivec.IObject, only bool) bool
	InitWithGroupAndSubGroupWithChannelIDsManualChannelOnly(group objectivec.IObject, group2 objectivec.IObject, ids objectivec.IObject, only bool) PLIOReportStats
	InitWithGroupAndSubGroupWithChannelIDs(group objectivec.IObject, group2 objectivec.IObject, ids objectivec.IObject) PLIOReportStats
	InitWithGroupAndSubGroup(group objectivec.IObject, group2 objectivec.IObject) PLIOReportStats
	InitWithDriverNameWithGroup(name objectivec.IObject, group objectivec.IObject) PLIOReportStats
	DriverName() string
	SetDriverName(value string)
	PreviousIOReportSample() foundation.INSDictionary
	SetPreviousIOReportSample(value foundation.INSDictionary)
	IoReportSample() foundation.INSDictionary
	SetIoReportSample(value foundation.INSDictionary)
	SampleTime() foundation.NSDate
	SetSampleTime(value foundation.NSDate)
	SampleTimePrevious() foundation.NSDate
	SetSampleTimePrevious(value foundation.NSDate)
	Subscription() unsafe.Pointer
	SetSubscription(value unsafe.Pointer)
	SubscribedChannels() foundation.INSDictionary
	SetSubscribedChannels(value foundation.INSDictionary)
}

// Init initializes the instance.
func (p PLIOReportStats) Init() PLIOReportStats {
	rv := objc.SendIfResponds[PLIOReportStats](p.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (p PLIOReportStats) Autorelease() PLIOReportStats {
	rv := objc.SendIfResponds[PLIOReportStats](p.ID, objc.Sel("autorelease"))
	return rv
}

// NewPLIOReportStats creates a new PLIOReportStats instance.
func NewPLIOReportStats() PLIOReportStats {
	class := getPLIOReportStatsClass()
	rv := objc.SendIfResponds[PLIOReportStats](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewPLIOReportStatsWithDriverNameWithGroup(name objectivec.IObject, group objectivec.IObject) PLIOReportStats {
	instance := getPLIOReportStatsClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDriverName:withGroup:"), name, group)
	return PLIOReportStatsFromID(rv)
}

func NewPLIOReportStatsWithGroupAndSubGroup(group objectivec.IObject, group2 objectivec.IObject) PLIOReportStats {
	instance := getPLIOReportStatsClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithGroup:andSubGroup:"), group, group2)
	return PLIOReportStatsFromID(rv)
}

func NewPLIOReportStatsWithGroupAndSubGroupWithChannelIDs(group objectivec.IObject, group2 objectivec.IObject, ids objectivec.IObject) PLIOReportStats {
	instance := getPLIOReportStatsClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithGroup:andSubGroup:withChannelIDs:"), group, group2, ids)
	return PLIOReportStatsFromID(rv)
}

func NewPLIOReportStatsWithGroupAndSubGroupWithChannelIDsManualChannelOnly(group objectivec.IObject, group2 objectivec.IObject, ids objectivec.IObject, only bool) PLIOReportStats {
	instance := getPLIOReportStatsClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithGroup:andSubGroup:withChannelIDs:manualChannelOnly:"), group, group2, ids, only)
	return PLIOReportStatsFromID(rv)
}

func (p PLIOReportStats) ParseIOReportSample() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("parseIOReportSample"))
	return objectivec.Object{ID: rv}
}
func (p PLIOReportStats) _parseIOReportSampleFromStatsConvertingUnitToUnityScale(stats objectivec.IObject, scale bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("_parseIOReportSampleFromStats:convertingUnitToUnityScale:"), stats, scale)
	return objectivec.Object{ID: rv}
}

// ParseIOReportSampleFromStatsConvertingUnitToUnityScale is an exported wrapper for the private method _parseIOReportSampleFromStatsConvertingUnitToUnityScale.
func (p PLIOReportStats) ParseIOReportSampleFromStatsConvertingUnitToUnityScale(stats objectivec.IObject, scale bool) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(p.ID, objc.Sel("_parseIOReportSampleFromStats:convertingUnitToUnityScale:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_parseIOReportSampleFromStats:convertingUnitToUnityScale:"}
		return nil, err
	}
	return p._parseIOReportSampleFromStatsConvertingUnitToUnityScale(stats, scale), nil
}

// CanParseIOReportSampleFromStatsConvertingUnitToUnityScale reports whether the receiver responds to the private selector _parseIOReportSampleFromStats:convertingUnitToUnityScale:.
func (p PLIOReportStats) CanParseIOReportSampleFromStatsConvertingUnitToUnityScale() bool {
	return objc.RespondsToSelector(p.ID, objc.Sel("_parseIOReportSampleFromStats:convertingUnitToUnityScale:"))
}
func (p PLIOReportStats) UpdateStats() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("updateStats"))
	return rv
}
func (p PLIOReportStats) _calculateDeltaFromPreviousStatsToCurrentStats(stats objectivec.IObject, stats2 objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("_calculateDeltaFromPreviousStats:toCurrentStats:"), stats, stats2)
	return objectivec.Object{ID: rv}
}

// CalculateDeltaFromPreviousStatsToCurrentStats is an exported wrapper for the private method _calculateDeltaFromPreviousStatsToCurrentStats.
func (p PLIOReportStats) CalculateDeltaFromPreviousStatsToCurrentStats(stats objectivec.IObject, stats2 objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(p.ID, objc.Sel("_calculateDeltaFromPreviousStats:toCurrentStats:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_calculateDeltaFromPreviousStats:toCurrentStats:"}
		return nil, err
	}
	return p._calculateDeltaFromPreviousStatsToCurrentStats(stats, stats2), nil
}

// CanCalculateDeltaFromPreviousStatsToCurrentStats reports whether the receiver responds to the private selector _calculateDeltaFromPreviousStats:toCurrentStats:.
func (p PLIOReportStats) CanCalculateDeltaFromPreviousStatsToCurrentStats() bool {
	return objc.RespondsToSelector(p.ID, objc.Sel("_calculateDeltaFromPreviousStats:toCurrentStats:"))
}
func (p PLIOReportStats) GetCurrentStats() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("getCurrentStats"))
	return objectivec.Object{ID: rv}
}
func (p PLIOReportStats) DeltaValueForStateChannelAtIndex(channel objectivec.IObject, index int) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("deltaValueForStateChannel:atIndex:"), channel, index)
	return objectivec.Object{ID: rv}
}
func (p PLIOReportStats) _convertValueToUnityScaleFromUnit(value int64, unit uint64) float64 {
	rv := objc.SendIfResponds[float64](p.ID, objc.Sel("_convertValue:toUnityScaleFromUnit:"), value, unit)
	return rv
}

// ConvertValueToUnityScaleFromUnit is an exported wrapper for the private method _convertValueToUnityScaleFromUnit.
func (p PLIOReportStats) ConvertValueToUnityScaleFromUnit(value int64, unit uint64) (float64, error) {
	if !objc.RespondsToSelector(p.ID, objc.Sel("_convertValue:toUnityScaleFromUnit:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_convertValue:toUnityScaleFromUnit:"}
		return 0.0, err
	}
	return p._convertValueToUnityScaleFromUnit(value, unit), nil
}

// CanConvertValueToUnityScaleFromUnit reports whether the receiver responds to the private selector _convertValue:toUnityScaleFromUnit:.
func (p PLIOReportStats) CanConvertValueToUnityScaleFromUnit() bool {
	return objc.RespondsToSelector(p.ID, objc.Sel("_convertValue:toUnityScaleFromUnit:"))
}
func (p PLIOReportStats) CurrentValueForStateChannelAtIndex(channel objectivec.IObject, index int) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("currentValueForStateChannel:atIndex:"), channel, index)
	return objectivec.Object{ID: rv}
}
func (p PLIOReportStats) SubscribeToGroupAndSubGroupWithChannelIDs(group objectivec.IObject, group2 objectivec.IObject, ids objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("subscribeToGroup:andSubGroup:withChannelIDs:"), group, group2, ids)
	return rv
}
func (p PLIOReportStats) CalculateDeltaFromPreviousSamplesConvertingUnitToUnityScale(scale bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("calculateDeltaFromPreviousSamplesConvertingUnitToUnityScale:"), scale)
	return objectivec.Object{ID: rv}
}
func (p PLIOReportStats) UpdateStatsWithBlock(block unsafe.Pointer) bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("updateStatsWithBlock:"), block)
	return rv
}
func (p PLIOReportStats) ParseSimpleDeltaSample() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("parseSimpleDeltaSample"))
	return objectivec.Object{ID: rv}
}
func (p PLIOReportStats) SubscribeToGroupAndSubGroup(group objectivec.IObject, group2 objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("subscribeToGroup:andSubGroup:"), group, group2)
	return rv
}
func (p PLIOReportStats) ClearSubscription() {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("clearSubscription"))
}
func (p PLIOReportStats) CalculateDeltaFromPreviousSamples() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("calculateDeltaFromPreviousSamples"))
	return objectivec.Object{ID: rv}
}
func (p PLIOReportStats) CurrentValueForSimpleChannel(channel objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("currentValueForSimpleChannel:"), channel)
	return objectivec.Object{ID: rv}
}
func (p PLIOReportStats) GetSampleDuration() float64 {
	rv := objc.SendIfResponds[float64](p.ID, objc.Sel("getSampleDuration"))
	return rv
}
func (p PLIOReportStats) DeltaValueForSimpleChannel(channel objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("deltaValueForSimpleChannel:"), channel)
	return objectivec.Object{ID: rv}
}
func (p PLIOReportStats) GetDeltaStats() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("getDeltaStats"))
	return objectivec.Object{ID: rv}
}
func (p PLIOReportStats) Dealloc() {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("dealloc"))
}
func (p PLIOReportStats) _init() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("_init"))
	return objectivec.Object{ID: rv}
}
func (p PLIOReportStats) SubscribeToGroupAndSubGroupWithChannelIDsManualChannelOnly(group objectivec.IObject, group2 objectivec.IObject, ids objectivec.IObject, only bool) bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("subscribeToGroup:andSubGroup:withChannelIDs:manualChannelOnly:"), group, group2, ids, only)
	return rv
}
func (p PLIOReportStats) InitWithGroupAndSubGroupWithChannelIDsManualChannelOnly(group objectivec.IObject, group2 objectivec.IObject, ids objectivec.IObject, only bool) PLIOReportStats {
	rv := objc.SendIfResponds[PLIOReportStats](p.ID, objc.Sel("initWithGroup:andSubGroup:withChannelIDs:manualChannelOnly:"), group, group2, ids, only)
	return rv
}
func (p PLIOReportStats) InitWithGroupAndSubGroupWithChannelIDs(group objectivec.IObject, group2 objectivec.IObject, ids objectivec.IObject) PLIOReportStats {
	rv := objc.SendIfResponds[PLIOReportStats](p.ID, objc.Sel("initWithGroup:andSubGroup:withChannelIDs:"), group, group2, ids)
	return rv
}
func (p PLIOReportStats) InitWithGroupAndSubGroup(group objectivec.IObject, group2 objectivec.IObject) PLIOReportStats {
	rv := objc.SendIfResponds[PLIOReportStats](p.ID, objc.Sel("initWithGroup:andSubGroup:"), group, group2)
	return rv
}
func (p PLIOReportStats) InitWithDriverNameWithGroup(name objectivec.IObject, group objectivec.IObject) PLIOReportStats {
	rv := objc.SendIfResponds[PLIOReportStats](p.ID, objc.Sel("initWithDriverName:withGroup:"), name, group)
	return rv
}

func (p PLIOReportStats) DriverName() string {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("driverName"))
	return foundation.NSStringFromID(rv).String()
}
func (p PLIOReportStats) SetDriverName(value string) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setDriverName:"), objc.String(value))
}
func (p PLIOReportStats) PreviousIOReportSample() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("previousIOReportSample"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (p PLIOReportStats) SetPreviousIOReportSample(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setPreviousIOReportSample:"), value)
}
func (p PLIOReportStats) IoReportSample() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("ioReportSample"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (p PLIOReportStats) SetIoReportSample(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setIoReportSample:"), value)
}
func (p PLIOReportStats) SampleTime() foundation.NSDate {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("sampleTime"))
	return foundation.NSDateFromID(objc.ID(rv))
}
func (p PLIOReportStats) SetSampleTime(value foundation.NSDate) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setSampleTime:"), value)
}
func (p PLIOReportStats) SampleTimePrevious() foundation.NSDate {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("sampleTimePrevious"))
	return foundation.NSDateFromID(objc.ID(rv))
}
func (p PLIOReportStats) SetSampleTimePrevious(value foundation.NSDate) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setSampleTimePrevious:"), value)
}
func (p PLIOReportStats) Subscription() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](p.ID, objc.Sel("subscription"))
	return rv
}
func (p PLIOReportStats) SetSubscription(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setSubscription:"), value)
}
func (p PLIOReportStats) SubscribedChannels() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("subscribedChannels"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (p PLIOReportStats) SetSubscribedChannels(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setSubscribedChannels:"), value)
}
