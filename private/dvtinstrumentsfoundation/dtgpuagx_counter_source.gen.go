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

// The class instance for the [DTGPUAGXCounterSource] class.
var (
	_DTGPUAGXCounterSourceClass     DTGPUAGXCounterSourceClass
	_DTGPUAGXCounterSourceClassOnce sync.Once
)

func getDTGPUAGXCounterSourceClass() DTGPUAGXCounterSourceClass {
	_DTGPUAGXCounterSourceClassOnce.Do(func() {
		_DTGPUAGXCounterSourceClass = DTGPUAGXCounterSourceClass{class: objc.GetClass("DTGPUAGXCounterSource")}
	})
	return _DTGPUAGXCounterSourceClass
}

// GetDTGPUAGXCounterSourceClass returns the class object for DTGPUAGXCounterSource.
func GetDTGPUAGXCounterSourceClass() DTGPUAGXCounterSourceClass {
	return getDTGPUAGXCounterSourceClass()
}

type DTGPUAGXCounterSourceClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTGPUAGXCounterSourceClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTGPUAGXCounterSourceClass) Alloc() DTGPUAGXCounterSource {
	rv := objc.SendIfResponds[DTGPUAGXCounterSource](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DTGPUAGXCounterSource.PullAndDrainCounters]
//   - [DTGPUAGXCounterSource.RequestVendorFeatures]
//   - [DTGPUAGXCounterSource.Resume]
//   - [DTGPUAGXCounterSource.SampleAPS]
//   - [DTGPUAGXCounterSource.SampleCountersCallback]
//   - [DTGPUAGXCounterSource.Selects]
//   - [DTGPUAGXCounterSource.Source]
//   - [DTGPUAGXCounterSource.SourceGroup]
//   - [DTGPUAGXCounterSource.SourceIndex]
//   - [DTGPUAGXCounterSource.Stop]
//   - [DTGPUAGXCounterSource.InitWithSourceSourceGroupSelectsSourceIndex]
type DTGPUAGXCounterSource struct {
	objectivec.Object
}

// DTGPUAGXCounterSourceFromID constructs a [DTGPUAGXCounterSource] from an objc.ID.
func DTGPUAGXCounterSourceFromID(id objc.ID) DTGPUAGXCounterSource {
	return DTGPUAGXCounterSource{objectivec.Object{ID: id}}
}

// Ensure DTGPUAGXCounterSource implements IDTGPUAGXCounterSource.
var _ IDTGPUAGXCounterSource = DTGPUAGXCounterSource{}

// An interface definition for the [DTGPUAGXCounterSource] class.
//
// # Methods
//
//   - [IDTGPUAGXCounterSource.PullAndDrainCounters]
//   - [IDTGPUAGXCounterSource.RequestVendorFeatures]
//   - [IDTGPUAGXCounterSource.Resume]
//   - [IDTGPUAGXCounterSource.SampleAPS]
//   - [IDTGPUAGXCounterSource.SampleCountersCallback]
//   - [IDTGPUAGXCounterSource.Selects]
//   - [IDTGPUAGXCounterSource.Source]
//   - [IDTGPUAGXCounterSource.SourceGroup]
//   - [IDTGPUAGXCounterSource.SourceIndex]
//   - [IDTGPUAGXCounterSource.Stop]
//   - [IDTGPUAGXCounterSource.InitWithSourceSourceGroupSelectsSourceIndex]
type IDTGPUAGXCounterSource interface {
	objectivec.IObject

	// Topic: Methods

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
	InitWithSourceSourceGroupSelectsSourceIndex(source objectivec.IObject, group objectivec.IObject, selects objectivec.IObject, index uint32) DTGPUAGXCounterSource
}

// Init initializes the instance.
func (d DTGPUAGXCounterSource) Init() DTGPUAGXCounterSource {
	rv := objc.SendIfResponds[DTGPUAGXCounterSource](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTGPUAGXCounterSource) Autorelease() DTGPUAGXCounterSource {
	rv := objc.SendIfResponds[DTGPUAGXCounterSource](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTGPUAGXCounterSource creates a new DTGPUAGXCounterSource instance.
func NewDTGPUAGXCounterSource() DTGPUAGXCounterSource {
	class := getDTGPUAGXCounterSourceClass()
	rv := objc.SendIfResponds[DTGPUAGXCounterSource](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDTGPUAGXCounterSourceWithSourceSourceGroupSelectsSourceIndex(source objectivec.IObject, group objectivec.IObject, selects objectivec.IObject, index uint32) DTGPUAGXCounterSource {
	instance := getDTGPUAGXCounterSourceClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithSource:sourceGroup:selects:sourceIndex:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DTGPUAGXCounterSource{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithSource:sourceGroup:selects:sourceIndex:"), source, group, selects, index)
	return DTGPUAGXCounterSourceFromID(rv)
}

func (d DTGPUAGXCounterSource) PullAndDrainCounters() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("pullAndDrainCounters"))
}
func (d DTGPUAGXCounterSource) RequestVendorFeatures(request uint64, features objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("request:vendorFeatures:"), request, features)
	return rv
}
func (d DTGPUAGXCounterSource) Resume() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("resume"))
}
func (d DTGPUAGXCounterSource) SampleAPS(aps VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(aps)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("sampleAPS:"), _block0)
}
func (d DTGPUAGXCounterSource) SampleCountersCallback(counters uint64, callback VoidHandler) {
	_block1, _cleanup1 := NewVoidBlock(callback)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("sampleCounters:callback:"), counters, _block1)
}
func (d DTGPUAGXCounterSource) Stop() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("stop"))
}
func (d DTGPUAGXCounterSource) InitWithSourceSourceGroupSelectsSourceIndex(source objectivec.IObject, group objectivec.IObject, selects objectivec.IObject, index uint32) DTGPUAGXCounterSource {
	rv := objc.SendIfResponds[DTGPUAGXCounterSource](d.ID, objc.Sel("initWithSource:sourceGroup:selects:sourceIndex:"), source, group, selects, index)
	return rv
}

func (d DTGPUAGXCounterSource) Selects() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("selects"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (d DTGPUAGXCounterSource) Source() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("source"))
	return rv
}
func (d DTGPUAGXCounterSource) SourceGroup() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("sourceGroup"))
	return rv
}
func (d DTGPUAGXCounterSource) SourceIndex() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("sourceIndex"))
	return rv
}

// SampleAPSSync is a synchronous wrapper around [DTGPUAGXCounterSource.SampleAPS].
// It blocks until the completion handler fires or the context is cancelled.
func (d DTGPUAGXCounterSource) SampleAPSSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	d.SampleAPS(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// SampleCountersCallbackSync is a synchronous wrapper around [DTGPUAGXCounterSource.SampleCountersCallback].
// It blocks until the completion handler fires or the context is cancelled.
func (d DTGPUAGXCounterSource) SampleCountersCallbackSync(ctx context.Context, counters uint64) error {
	done := objcresult.New(func(*struct{}) {})
	d.SampleCountersCallback(counters, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}
