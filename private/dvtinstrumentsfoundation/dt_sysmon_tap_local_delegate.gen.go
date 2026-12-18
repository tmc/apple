// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"context"
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/internal/objcresult"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTSysmonTapLocalDelegate] class.
var (
	_DTSysmonTapLocalDelegateClass     DTSysmonTapLocalDelegateClass
	_DTSysmonTapLocalDelegateClassOnce sync.Once
)

func getDTSysmonTapLocalDelegateClass() DTSysmonTapLocalDelegateClass {
	_DTSysmonTapLocalDelegateClassOnce.Do(func() {
		_DTSysmonTapLocalDelegateClass = DTSysmonTapLocalDelegateClass{class: objc.GetClass("DTSysmonTapLocalDelegate")}
	})
	return _DTSysmonTapLocalDelegateClass
}

// GetDTSysmonTapLocalDelegateClass returns the class object for DTSysmonTapLocalDelegate.
func GetDTSysmonTapLocalDelegateClass() DTSysmonTapLocalDelegateClass {
	return getDTSysmonTapLocalDelegateClass()
}

type DTSysmonTapLocalDelegateClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTSysmonTapLocalDelegateClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTSysmonTapLocalDelegateClass) Alloc() DTSysmonTapLocalDelegate {
	rv := objc.SendIfResponds[DTSysmonTapLocalDelegate](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DTSysmonTapLocalDelegate._addCPUUsageToSample]
//   - [DTSysmonTapLocalDelegate._addSample]
//   - [DTSysmonTapLocalDelegate._createAttributesSample]
//   - [DTSysmonTapLocalDelegate._getSessionMetadata]
//   - [DTSysmonTapLocalDelegate._handleSysmonCoalitionTableStartTimeEndTime]
//   - [DTSysmonTapLocalDelegate._handleSysmonProcessTableStartTimeEndTime]
//   - [DTSysmonTapLocalDelegate._handleSysmonSystemTableStartTimeEndTime]
//   - [DTSysmonTapLocalDelegate._purgeOldSamplesForCurrentTime]
//   - [DTSysmonTapLocalDelegate.CanFetchWhileArchiving]
//   - [DTSysmonTapLocalDelegate.FetchDataForReasonBlock]
//   - [DTSysmonTapLocalDelegate.Pause]
//   - [DTSysmonTapLocalDelegate.SetTap]
//   - [DTSysmonTapLocalDelegate.Start]
//   - [DTSysmonTapLocalDelegate.Stop]
//   - [DTSysmonTapLocalDelegate.Unpause]
//   - [DTSysmonTapLocalDelegate.ValidateConfig]
//   - [DTSysmonTapLocalDelegate.InitWithConfig]
//   - [DTSysmonTapLocalDelegate.DebugDescription]
//   - [DTSysmonTapLocalDelegate.Description]
//   - [DTSysmonTapLocalDelegate.Hash]
//   - [DTSysmonTapLocalDelegate.Superclass]
type DTSysmonTapLocalDelegate struct {
	objectivec.Object
}

// DTSysmonTapLocalDelegateFromID constructs a [DTSysmonTapLocalDelegate] from an objc.ID.
func DTSysmonTapLocalDelegateFromID(id objc.ID) DTSysmonTapLocalDelegate {
	return DTSysmonTapLocalDelegate{objectivec.Object{ID: id}}
}

// Ensure DTSysmonTapLocalDelegate implements IDTSysmonTapLocalDelegate.
var _ IDTSysmonTapLocalDelegate = DTSysmonTapLocalDelegate{}

// An interface definition for the [DTSysmonTapLocalDelegate] class.
//
// # Methods
//
//   - [IDTSysmonTapLocalDelegate._addCPUUsageToSample]
//   - [IDTSysmonTapLocalDelegate._addSample]
//   - [IDTSysmonTapLocalDelegate._createAttributesSample]
//   - [IDTSysmonTapLocalDelegate._getSessionMetadata]
//   - [IDTSysmonTapLocalDelegate._handleSysmonCoalitionTableStartTimeEndTime]
//   - [IDTSysmonTapLocalDelegate._handleSysmonProcessTableStartTimeEndTime]
//   - [IDTSysmonTapLocalDelegate._handleSysmonSystemTableStartTimeEndTime]
//   - [IDTSysmonTapLocalDelegate._purgeOldSamplesForCurrentTime]
//   - [IDTSysmonTapLocalDelegate.CanFetchWhileArchiving]
//   - [IDTSysmonTapLocalDelegate.FetchDataForReasonBlock]
//   - [IDTSysmonTapLocalDelegate.Pause]
//   - [IDTSysmonTapLocalDelegate.SetTap]
//   - [IDTSysmonTapLocalDelegate.Start]
//   - [IDTSysmonTapLocalDelegate.Stop]
//   - [IDTSysmonTapLocalDelegate.Unpause]
//   - [IDTSysmonTapLocalDelegate.ValidateConfig]
//   - [IDTSysmonTapLocalDelegate.InitWithConfig]
//   - [IDTSysmonTapLocalDelegate.DebugDescription]
//   - [IDTSysmonTapLocalDelegate.Description]
//   - [IDTSysmonTapLocalDelegate.Hash]
//   - [IDTSysmonTapLocalDelegate.Superclass]
type IDTSysmonTapLocalDelegate interface {
	objectivec.IObject

	// Topic: Methods

	_addCPUUsageToSample(sample objectivec.IObject)
	_addSample(sample objectivec.IObject)
	_createAttributesSample()
	_getSessionMetadata() objectivec.IObject
	_handleSysmonCoalitionTableStartTimeEndTime(table objectivec.IObject, time uint64, time2 uint64)
	_handleSysmonProcessTableStartTimeEndTime(table objectivec.IObject, time uint64, time2 uint64)
	_handleSysmonSystemTableStartTimeEndTime(table objectivec.IObject, time uint64, time2 uint64)
	_purgeOldSamplesForCurrentTime(time uint64)
	CanFetchWhileArchiving() bool
	FetchDataForReasonBlock(reason uint64, block VoidHandler)
	Pause()
	SetTap(tap objectivec.IObject)
	Start()
	Stop()
	Unpause()
	ValidateConfig() objectivec.IObject
	InitWithConfig(config objectivec.IObject) DTSysmonTapLocalDelegate
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (d DTSysmonTapLocalDelegate) Init() DTSysmonTapLocalDelegate {
	rv := objc.SendIfResponds[DTSysmonTapLocalDelegate](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTSysmonTapLocalDelegate) Autorelease() DTSysmonTapLocalDelegate {
	rv := objc.SendIfResponds[DTSysmonTapLocalDelegate](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTSysmonTapLocalDelegate creates a new DTSysmonTapLocalDelegate instance.
func NewDTSysmonTapLocalDelegate() DTSysmonTapLocalDelegate {
	class := getDTSysmonTapLocalDelegateClass()
	rv := objc.SendIfResponds[DTSysmonTapLocalDelegate](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDTSysmonTapLocalDelegateWithConfig(config objectivec.IObject) DTSysmonTapLocalDelegate {
	instance := getDTSysmonTapLocalDelegateClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithConfig:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DTSysmonTapLocalDelegate{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithConfig:"), config)
	return DTSysmonTapLocalDelegateFromID(rv)
}

func (d DTSysmonTapLocalDelegate) _addCPUUsageToSample(sample objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_addCPUUsageToSample:"), sample)
}

// AddCPUUsageToSample is an exported wrapper for the private method _addCPUUsageToSample.
func (d DTSysmonTapLocalDelegate) AddCPUUsageToSample(sample objectivec.IObject) error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_addCPUUsageToSample:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_addCPUUsageToSample:"}
		return err
	}
	d._addCPUUsageToSample(sample)
	return nil
}

// CanAddCPUUsageToSample reports whether the receiver responds to the private selector _addCPUUsageToSample:.
func (d DTSysmonTapLocalDelegate) CanAddCPUUsageToSample() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_addCPUUsageToSample:"))
}
func (d DTSysmonTapLocalDelegate) _addSample(sample objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_addSample:"), sample)
}

// AddSample is an exported wrapper for the private method _addSample.
func (d DTSysmonTapLocalDelegate) AddSample(sample objectivec.IObject) error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_addSample:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_addSample:"}
		return err
	}
	d._addSample(sample)
	return nil
}

// CanAddSample reports whether the receiver responds to the private selector _addSample:.
func (d DTSysmonTapLocalDelegate) CanAddSample() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_addSample:"))
}
func (d DTSysmonTapLocalDelegate) _createAttributesSample() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_createAttributesSample"))
}

// CreateAttributesSample is an exported wrapper for the private method _createAttributesSample.
func (d DTSysmonTapLocalDelegate) CreateAttributesSample() error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_createAttributesSample")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_createAttributesSample"}
		return err
	}
	d._createAttributesSample()
	return nil
}

// CanCreateAttributesSample reports whether the receiver responds to the private selector _createAttributesSample.
func (d DTSysmonTapLocalDelegate) CanCreateAttributesSample() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_createAttributesSample"))
}
func (d DTSysmonTapLocalDelegate) _getSessionMetadata() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_getSessionMetadata"))
	return objectivec.Object{ID: rv}
}

// GetSessionMetadata is an exported wrapper for the private method _getSessionMetadata.
func (d DTSysmonTapLocalDelegate) GetSessionMetadata() (objectivec.IObject, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_getSessionMetadata")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_getSessionMetadata"}
		return nil, err
	}
	return d._getSessionMetadata(), nil
}

// CanGetSessionMetadata reports whether the receiver responds to the private selector _getSessionMetadata.
func (d DTSysmonTapLocalDelegate) CanGetSessionMetadata() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_getSessionMetadata"))
}
func (d DTSysmonTapLocalDelegate) _handleSysmonCoalitionTableStartTimeEndTime(table objectivec.IObject, time uint64, time2 uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_handleSysmonCoalitionTable:startTime:endTime:"), table, time, time2)
}

// HandleSysmonCoalitionTableStartTimeEndTime is an exported wrapper for the private method _handleSysmonCoalitionTableStartTimeEndTime.
func (d DTSysmonTapLocalDelegate) HandleSysmonCoalitionTableStartTimeEndTime(table objectivec.IObject, time uint64, time2 uint64) error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_handleSysmonCoalitionTable:startTime:endTime:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_handleSysmonCoalitionTable:startTime:endTime:"}
		return err
	}
	d._handleSysmonCoalitionTableStartTimeEndTime(table, time, time2)
	return nil
}

// CanHandleSysmonCoalitionTableStartTimeEndTime reports whether the receiver responds to the private selector _handleSysmonCoalitionTable:startTime:endTime:.
func (d DTSysmonTapLocalDelegate) CanHandleSysmonCoalitionTableStartTimeEndTime() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_handleSysmonCoalitionTable:startTime:endTime:"))
}
func (d DTSysmonTapLocalDelegate) _handleSysmonProcessTableStartTimeEndTime(table objectivec.IObject, time uint64, time2 uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_handleSysmonProcessTable:startTime:endTime:"), table, time, time2)
}

// HandleSysmonProcessTableStartTimeEndTime is an exported wrapper for the private method _handleSysmonProcessTableStartTimeEndTime.
func (d DTSysmonTapLocalDelegate) HandleSysmonProcessTableStartTimeEndTime(table objectivec.IObject, time uint64, time2 uint64) error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_handleSysmonProcessTable:startTime:endTime:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_handleSysmonProcessTable:startTime:endTime:"}
		return err
	}
	d._handleSysmonProcessTableStartTimeEndTime(table, time, time2)
	return nil
}

// CanHandleSysmonProcessTableStartTimeEndTime reports whether the receiver responds to the private selector _handleSysmonProcessTable:startTime:endTime:.
func (d DTSysmonTapLocalDelegate) CanHandleSysmonProcessTableStartTimeEndTime() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_handleSysmonProcessTable:startTime:endTime:"))
}
func (d DTSysmonTapLocalDelegate) _handleSysmonSystemTableStartTimeEndTime(table objectivec.IObject, time uint64, time2 uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_handleSysmonSystemTable:startTime:endTime:"), table, time, time2)
}

// HandleSysmonSystemTableStartTimeEndTime is an exported wrapper for the private method _handleSysmonSystemTableStartTimeEndTime.
func (d DTSysmonTapLocalDelegate) HandleSysmonSystemTableStartTimeEndTime(table objectivec.IObject, time uint64, time2 uint64) error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_handleSysmonSystemTable:startTime:endTime:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_handleSysmonSystemTable:startTime:endTime:"}
		return err
	}
	d._handleSysmonSystemTableStartTimeEndTime(table, time, time2)
	return nil
}

// CanHandleSysmonSystemTableStartTimeEndTime reports whether the receiver responds to the private selector _handleSysmonSystemTable:startTime:endTime:.
func (d DTSysmonTapLocalDelegate) CanHandleSysmonSystemTableStartTimeEndTime() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_handleSysmonSystemTable:startTime:endTime:"))
}
func (d DTSysmonTapLocalDelegate) _purgeOldSamplesForCurrentTime(time uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_purgeOldSamplesForCurrentTime:"), time)
}

// PurgeOldSamplesForCurrentTime is an exported wrapper for the private method _purgeOldSamplesForCurrentTime.
func (d DTSysmonTapLocalDelegate) PurgeOldSamplesForCurrentTime(time uint64) error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_purgeOldSamplesForCurrentTime:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_purgeOldSamplesForCurrentTime:"}
		return err
	}
	d._purgeOldSamplesForCurrentTime(time)
	return nil
}

// CanPurgeOldSamplesForCurrentTime reports whether the receiver responds to the private selector _purgeOldSamplesForCurrentTime:.
func (d DTSysmonTapLocalDelegate) CanPurgeOldSamplesForCurrentTime() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_purgeOldSamplesForCurrentTime:"))
}
func (d DTSysmonTapLocalDelegate) CanFetchWhileArchiving() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("canFetchWhileArchiving"))
	return rv
}
func (d DTSysmonTapLocalDelegate) FetchDataForReasonBlock(reason uint64, block VoidHandler) {
	_block1, _cleanup1 := NewVoidBlock(block)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("fetchDataForReason:block:"), reason, _block1)
}
func (d DTSysmonTapLocalDelegate) Pause() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("pause"))
}
func (d DTSysmonTapLocalDelegate) SetTap(tap objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setTap:"), tap)
}
func (d DTSysmonTapLocalDelegate) Start() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("start"))
}
func (d DTSysmonTapLocalDelegate) Stop() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("stop"))
}
func (d DTSysmonTapLocalDelegate) Unpause() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("unpause"))
}
func (d DTSysmonTapLocalDelegate) ValidateConfig() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("validateConfig"))
	return objectivec.Object{ID: rv}
}
func (d DTSysmonTapLocalDelegate) InitWithConfig(config objectivec.IObject) DTSysmonTapLocalDelegate {
	rv := objc.SendIfResponds[DTSysmonTapLocalDelegate](d.ID, objc.Sel("initWithConfig:"), config)
	return rv
}

func (d DTSysmonTapLocalDelegate) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (d DTSysmonTapLocalDelegate) Description() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (d DTSysmonTapLocalDelegate) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("hash"))
	return rv
}
func (d DTSysmonTapLocalDelegate) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](d.ID, objc.Sel("superclass"))
	return rv
}

// FetchDataForReasonBlockSync is a synchronous wrapper around [DTSysmonTapLocalDelegate.FetchDataForReasonBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (d DTSysmonTapLocalDelegate) FetchDataForReasonBlockSync(ctx context.Context, reason uint64) error {
	done := objcresult.New(func(*struct{}) {})
	d.FetchDataForReasonBlock(reason, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}
