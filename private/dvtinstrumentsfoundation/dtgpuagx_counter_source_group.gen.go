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

// The class instance for the [DTGPUAGXCounterSourceGroup] class.
var (
	_DTGPUAGXCounterSourceGroupClass     DTGPUAGXCounterSourceGroupClass
	_DTGPUAGXCounterSourceGroupClassOnce sync.Once
)

func getDTGPUAGXCounterSourceGroupClass() DTGPUAGXCounterSourceGroupClass {
	_DTGPUAGXCounterSourceGroupClassOnce.Do(func() {
		_DTGPUAGXCounterSourceGroupClass = DTGPUAGXCounterSourceGroupClass{class: objc.GetClass("DTGPUAGXCounterSourceGroup")}
	})
	return _DTGPUAGXCounterSourceGroupClass
}

// GetDTGPUAGXCounterSourceGroupClass returns the class object for DTGPUAGXCounterSourceGroup.
func GetDTGPUAGXCounterSourceGroupClass() DTGPUAGXCounterSourceGroupClass {
	return getDTGPUAGXCounterSourceGroupClass()
}

type DTGPUAGXCounterSourceGroupClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTGPUAGXCounterSourceGroupClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTGPUAGXCounterSourceGroupClass) Alloc() DTGPUAGXCounterSourceGroup {
	rv := objc.SendIfResponds[DTGPUAGXCounterSourceGroup](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DTGPUAGXCounterSourceGroup.RequestVendorFeatures]
//   - [DTGPUAGXCounterSourceGroup.Resume]
//   - [DTGPUAGXCounterSourceGroup.SampleAPS]
//   - [DTGPUAGXCounterSourceGroup.SampleCountersCallback]
//   - [DTGPUAGXCounterSourceGroup.Sources]
//   - [DTGPUAGXCounterSourceGroup.Stop]
//   - [DTGPUAGXCounterSourceGroup.InitWithSourceGroupSelectsApsSelectsProfile]
type DTGPUAGXCounterSourceGroup struct {
	objectivec.Object
}

// DTGPUAGXCounterSourceGroupFromID constructs a [DTGPUAGXCounterSourceGroup] from an objc.ID.
func DTGPUAGXCounterSourceGroupFromID(id objc.ID) DTGPUAGXCounterSourceGroup {
	return DTGPUAGXCounterSourceGroup{objectivec.Object{ID: id}}
}

// Ensure DTGPUAGXCounterSourceGroup implements IDTGPUAGXCounterSourceGroup.
var _ IDTGPUAGXCounterSourceGroup = DTGPUAGXCounterSourceGroup{}

// An interface definition for the [DTGPUAGXCounterSourceGroup] class.
//
// # Methods
//
//   - [IDTGPUAGXCounterSourceGroup.RequestVendorFeatures]
//   - [IDTGPUAGXCounterSourceGroup.Resume]
//   - [IDTGPUAGXCounterSourceGroup.SampleAPS]
//   - [IDTGPUAGXCounterSourceGroup.SampleCountersCallback]
//   - [IDTGPUAGXCounterSourceGroup.Sources]
//   - [IDTGPUAGXCounterSourceGroup.Stop]
//   - [IDTGPUAGXCounterSourceGroup.InitWithSourceGroupSelectsApsSelectsProfile]
type IDTGPUAGXCounterSourceGroup interface {
	objectivec.IObject

	// Topic: Methods

	RequestVendorFeatures(request uint64, features objectivec.IObject) bool
	Resume()
	SampleAPS(aps VoidHandler)
	SampleCountersCallback(counters uint64, callback VoidHandler)
	Sources() foundation.INSArray
	Stop()
	InitWithSourceGroupSelectsApsSelectsProfile(group objectivec.IObject, selects objectivec.IObject, selects2 objectivec.IObject, profile uint64) DTGPUAGXCounterSourceGroup
}

// Init initializes the instance.
func (d DTGPUAGXCounterSourceGroup) Init() DTGPUAGXCounterSourceGroup {
	rv := objc.SendIfResponds[DTGPUAGXCounterSourceGroup](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTGPUAGXCounterSourceGroup) Autorelease() DTGPUAGXCounterSourceGroup {
	rv := objc.SendIfResponds[DTGPUAGXCounterSourceGroup](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTGPUAGXCounterSourceGroup creates a new DTGPUAGXCounterSourceGroup instance.
func NewDTGPUAGXCounterSourceGroup() DTGPUAGXCounterSourceGroup {
	class := getDTGPUAGXCounterSourceGroupClass()
	rv := objc.SendIfResponds[DTGPUAGXCounterSourceGroup](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDTGPUAGXCounterSourceGroupWithSourceGroupSelectsApsSelectsProfile(group objectivec.IObject, selects objectivec.IObject, selects2 objectivec.IObject, profile uint64) DTGPUAGXCounterSourceGroup {
	instance := getDTGPUAGXCounterSourceGroupClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithSourceGroup:selects:apsSelects:profile:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DTGPUAGXCounterSourceGroup{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithSourceGroup:selects:apsSelects:profile:"), group, selects, selects2, profile)
	return DTGPUAGXCounterSourceGroupFromID(rv)
}

func (d DTGPUAGXCounterSourceGroup) RequestVendorFeatures(request uint64, features objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("request:vendorFeatures:"), request, features)
	return rv
}
func (d DTGPUAGXCounterSourceGroup) Resume() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("resume"))
}
func (d DTGPUAGXCounterSourceGroup) SampleAPS(aps VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(aps)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("sampleAPS:"), _block0)
}
func (d DTGPUAGXCounterSourceGroup) SampleCountersCallback(counters uint64, callback VoidHandler) {
	_block1, _cleanup1 := NewVoidBlock(callback)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("sampleCounters:callback:"), counters, _block1)
}
func (d DTGPUAGXCounterSourceGroup) Stop() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("stop"))
}
func (d DTGPUAGXCounterSourceGroup) InitWithSourceGroupSelectsApsSelectsProfile(group objectivec.IObject, selects objectivec.IObject, selects2 objectivec.IObject, profile uint64) DTGPUAGXCounterSourceGroup {
	rv := objc.SendIfResponds[DTGPUAGXCounterSourceGroup](d.ID, objc.Sel("initWithSourceGroup:selects:apsSelects:profile:"), group, selects, selects2, profile)
	return rv
}

func (d DTGPUAGXCounterSourceGroup) Sources() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("sources"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// SampleAPSSync is a synchronous wrapper around [DTGPUAGXCounterSourceGroup.SampleAPS].
// It blocks until the completion handler fires or the context is cancelled.
func (d DTGPUAGXCounterSourceGroup) SampleAPSSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	d.SampleAPS(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// SampleCountersCallbackSync is a synchronous wrapper around [DTGPUAGXCounterSourceGroup.SampleCountersCallback].
// It blocks until the completion handler fires or the context is cancelled.
func (d DTGPUAGXCounterSourceGroup) SampleCountersCallbackSync(ctx context.Context, counters uint64) error {
	done := objcresult.New(func(*struct{}) {})
	d.SampleCountersCallback(counters, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}
