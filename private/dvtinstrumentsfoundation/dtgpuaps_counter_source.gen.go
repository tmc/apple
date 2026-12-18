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

// The class instance for the [DTGPUAPSCounterSource] class.
var (
	_DTGPUAPSCounterSourceClass     DTGPUAPSCounterSourceClass
	_DTGPUAPSCounterSourceClassOnce sync.Once
)

func getDTGPUAPSCounterSourceClass() DTGPUAPSCounterSourceClass {
	_DTGPUAPSCounterSourceClassOnce.Do(func() {
		_DTGPUAPSCounterSourceClass = DTGPUAPSCounterSourceClass{class: objc.GetClass("DTGPUAPSCounterSource")}
	})
	return _DTGPUAPSCounterSourceClass
}

// GetDTGPUAPSCounterSourceClass returns the class object for DTGPUAPSCounterSource.
func GetDTGPUAPSCounterSourceClass() DTGPUAPSCounterSourceClass {
	return getDTGPUAPSCounterSourceClass()
}

type DTGPUAPSCounterSourceClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTGPUAPSCounterSourceClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTGPUAPSCounterSourceClass) Alloc() DTGPUAPSCounterSource {
	rv := objc.SendIfResponds[DTGPUAPSCounterSource](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DTGPUAPSCounterSource.ApsConfig]
//   - [DTGPUAPSCounterSource.PullAndDrainCounters]
//   - [DTGPUAPSCounterSource.RequestVendorFeatures]
//   - [DTGPUAPSCounterSource.Resume]
//   - [DTGPUAPSCounterSource.SampleAPS]
//   - [DTGPUAPSCounterSource.SampleCountersCallback]
//   - [DTGPUAPSCounterSource.Selects]
//   - [DTGPUAPSCounterSource.Source]
//   - [DTGPUAPSCounterSource.SourceGroup]
//   - [DTGPUAPSCounterSource.SourceIndex]
//   - [DTGPUAPSCounterSource.Stop]
//   - [DTGPUAPSCounterSource.InitWithSourceSourceGroupSelectsSourceIndexProfile]
type DTGPUAPSCounterSource struct {
	objectivec.Object
}

// DTGPUAPSCounterSourceFromID constructs a [DTGPUAPSCounterSource] from an objc.ID.
func DTGPUAPSCounterSourceFromID(id objc.ID) DTGPUAPSCounterSource {
	return DTGPUAPSCounterSource{objectivec.Object{ID: id}}
}

// Ensure DTGPUAPSCounterSource implements IDTGPUAPSCounterSource.
var _ IDTGPUAPSCounterSource = DTGPUAPSCounterSource{}

// An interface definition for the [DTGPUAPSCounterSource] class.
//
// # Methods
//
//   - [IDTGPUAPSCounterSource.ApsConfig]
//   - [IDTGPUAPSCounterSource.PullAndDrainCounters]
//   - [IDTGPUAPSCounterSource.RequestVendorFeatures]
//   - [IDTGPUAPSCounterSource.Resume]
//   - [IDTGPUAPSCounterSource.SampleAPS]
//   - [IDTGPUAPSCounterSource.SampleCountersCallback]
//   - [IDTGPUAPSCounterSource.Selects]
//   - [IDTGPUAPSCounterSource.Source]
//   - [IDTGPUAPSCounterSource.SourceGroup]
//   - [IDTGPUAPSCounterSource.SourceIndex]
//   - [IDTGPUAPSCounterSource.Stop]
//   - [IDTGPUAPSCounterSource.InitWithSourceSourceGroupSelectsSourceIndexProfile]
type IDTGPUAPSCounterSource interface {
	objectivec.IObject

	// Topic: Methods

	ApsConfig() IDTGPUAPSConfig
	PullAndDrainCounters()
	RequestVendorFeatures(request uint64, features objectivec.IObject) bool
	Resume()
	SampleAPS(aps VoidHandler)
	SampleCountersCallback(counters uint64, callback VoidHandler)
	Selects() foundation.INSArray
	Source() unsafe.Pointer
	SourceGroup() unsafe.Pointer
	SourceIndex() uint32
	Stop()
	InitWithSourceSourceGroupSelectsSourceIndexProfile(source objectivec.IObject, group objectivec.IObject, selects objectivec.IObject, index uint32, profile uint64) DTGPUAPSCounterSource
}

// Init initializes the instance.
func (d DTGPUAPSCounterSource) Init() DTGPUAPSCounterSource {
	rv := objc.SendIfResponds[DTGPUAPSCounterSource](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTGPUAPSCounterSource) Autorelease() DTGPUAPSCounterSource {
	rv := objc.SendIfResponds[DTGPUAPSCounterSource](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTGPUAPSCounterSource creates a new DTGPUAPSCounterSource instance.
func NewDTGPUAPSCounterSource() DTGPUAPSCounterSource {
	class := getDTGPUAPSCounterSourceClass()
	rv := objc.SendIfResponds[DTGPUAPSCounterSource](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDTGPUAPSCounterSourceWithSourceSourceGroupSelectsSourceIndexProfile(source objectivec.IObject, group objectivec.IObject, selects objectivec.IObject, index uint32, profile uint64) DTGPUAPSCounterSource {
	instance := getDTGPUAPSCounterSourceClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithSource:sourceGroup:selects:sourceIndex:profile:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DTGPUAPSCounterSource{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithSource:sourceGroup:selects:sourceIndex:profile:"), source, group, selects, index, profile)
	return DTGPUAPSCounterSourceFromID(rv)
}

func (d DTGPUAPSCounterSource) PullAndDrainCounters() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("pullAndDrainCounters"))
}
func (d DTGPUAPSCounterSource) RequestVendorFeatures(request uint64, features objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("request:vendorFeatures:"), request, features)
	return rv
}
func (d DTGPUAPSCounterSource) Resume() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("resume"))
}
func (d DTGPUAPSCounterSource) SampleAPS(aps VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(aps)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("sampleAPS:"), _block0)
}
func (d DTGPUAPSCounterSource) SampleCountersCallback(counters uint64, callback VoidHandler) {
	_block1, _cleanup1 := NewVoidBlock(callback)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("sampleCounters:callback:"), counters, _block1)
}
func (d DTGPUAPSCounterSource) Stop() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("stop"))
}
func (d DTGPUAPSCounterSource) InitWithSourceSourceGroupSelectsSourceIndexProfile(source objectivec.IObject, group objectivec.IObject, selects objectivec.IObject, index uint32, profile uint64) DTGPUAPSCounterSource {
	rv := objc.SendIfResponds[DTGPUAPSCounterSource](d.ID, objc.Sel("initWithSource:sourceGroup:selects:sourceIndex:profile:"), source, group, selects, index, profile)
	return rv
}

func (d DTGPUAPSCounterSource) ApsConfig() IDTGPUAPSConfig {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("apsConfig"))
	return DTGPUAPSConfigFromID(objc.ID(rv))
}
func (d DTGPUAPSCounterSource) Selects() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("selects"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (d DTGPUAPSCounterSource) Source() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("source"))
	return rv
}
func (d DTGPUAPSCounterSource) SourceGroup() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("sourceGroup"))
	return rv
}
func (d DTGPUAPSCounterSource) SourceIndex() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("sourceIndex"))
	return rv
}

// SampleAPSSync is a synchronous wrapper around [DTGPUAPSCounterSource.SampleAPS].
// It blocks until the completion handler fires or the context is cancelled.
func (d DTGPUAPSCounterSource) SampleAPSSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	d.SampleAPS(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// SampleCountersCallbackSync is a synchronous wrapper around [DTGPUAPSCounterSource.SampleCountersCallback].
// It blocks until the completion handler fires or the context is cancelled.
func (d DTGPUAPSCounterSource) SampleCountersCallbackSync(ctx context.Context, counters uint64) error {
	done := objcresult.New(func(*struct{}) {})
	d.SampleCountersCallback(counters, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}
