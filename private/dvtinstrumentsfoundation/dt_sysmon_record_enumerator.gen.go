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

// The class instance for the [DTSysmonRecordEnumerator] class.
var (
	_DTSysmonRecordEnumeratorClass     DTSysmonRecordEnumeratorClass
	_DTSysmonRecordEnumeratorClassOnce sync.Once
)

func getDTSysmonRecordEnumeratorClass() DTSysmonRecordEnumeratorClass {
	_DTSysmonRecordEnumeratorClassOnce.Do(func() {
		_DTSysmonRecordEnumeratorClass = DTSysmonRecordEnumeratorClass{class: objc.GetClass("DTSysmonRecordEnumerator")}
	})
	return _DTSysmonRecordEnumeratorClass
}

// GetDTSysmonRecordEnumeratorClass returns the class object for DTSysmonRecordEnumerator.
func GetDTSysmonRecordEnumeratorClass() DTSysmonRecordEnumeratorClass {
	return getDTSysmonRecordEnumeratorClass()
}

type DTSysmonRecordEnumeratorClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTSysmonRecordEnumeratorClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTSysmonRecordEnumeratorClass) Alloc() DTSysmonRecordEnumerator {
	rv := objc.SendIfResponds[DTSysmonRecordEnumerator](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DTSysmonRecordEnumerator.EnumerateRecordsWithBlock]
//   - [DTSysmonRecordEnumerator.RecordDecoder]
//   - [DTSysmonRecordEnumerator.SetRecordDecoder]
//   - [DTSysmonRecordEnumerator.Samples]
//   - [DTSysmonRecordEnumerator.SetSamples]
//   - [DTSysmonRecordEnumerator.InitWithHeartbeatTime]
type DTSysmonRecordEnumerator struct {
	objectivec.Object
}

// DTSysmonRecordEnumeratorFromID constructs a [DTSysmonRecordEnumerator] from an objc.ID.
func DTSysmonRecordEnumeratorFromID(id objc.ID) DTSysmonRecordEnumerator {
	return DTSysmonRecordEnumerator{objectivec.Object{ID: id}}
}

// Ensure DTSysmonRecordEnumerator implements IDTSysmonRecordEnumerator.
var _ IDTSysmonRecordEnumerator = DTSysmonRecordEnumerator{}

// An interface definition for the [DTSysmonRecordEnumerator] class.
//
// # Methods
//
//   - [IDTSysmonRecordEnumerator.EnumerateRecordsWithBlock]
//   - [IDTSysmonRecordEnumerator.RecordDecoder]
//   - [IDTSysmonRecordEnumerator.SetRecordDecoder]
//   - [IDTSysmonRecordEnumerator.Samples]
//   - [IDTSysmonRecordEnumerator.SetSamples]
//   - [IDTSysmonRecordEnumerator.InitWithHeartbeatTime]
type IDTSysmonRecordEnumerator interface {
	objectivec.IObject

	// Topic: Methods

	EnumerateRecordsWithBlock(block VoidHandler) uint64
	RecordDecoder() IDTSysmonTapRecordDecoder
	SetRecordDecoder(value IDTSysmonTapRecordDecoder)
	Samples() foundation.INSArray
	SetSamples(value foundation.INSArray)
	InitWithHeartbeatTime(time uint64) DTSysmonRecordEnumerator
}

// Init initializes the instance.
func (d DTSysmonRecordEnumerator) Init() DTSysmonRecordEnumerator {
	rv := objc.SendIfResponds[DTSysmonRecordEnumerator](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTSysmonRecordEnumerator) Autorelease() DTSysmonRecordEnumerator {
	rv := objc.SendIfResponds[DTSysmonRecordEnumerator](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTSysmonRecordEnumerator creates a new DTSysmonRecordEnumerator instance.
func NewDTSysmonRecordEnumerator() DTSysmonRecordEnumerator {
	class := getDTSysmonRecordEnumeratorClass()
	rv := objc.SendIfResponds[DTSysmonRecordEnumerator](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDTSysmonRecordEnumeratorWithHeartbeatTime(time uint64) DTSysmonRecordEnumerator {
	instance := getDTSysmonRecordEnumeratorClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithHeartbeatTime:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DTSysmonRecordEnumerator{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithHeartbeatTime:"), time)
	return DTSysmonRecordEnumeratorFromID(rv)
}

func (d DTSysmonRecordEnumerator) EnumerateRecordsWithBlock(block VoidHandler) uint64 {
	_block0, _cleanup0 := NewVoidBlock(block)
	defer _cleanup0()
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("enumerateRecordsWithBlock:"), _block0)
	return rv
}
func (d DTSysmonRecordEnumerator) InitWithHeartbeatTime(time uint64) DTSysmonRecordEnumerator {
	rv := objc.SendIfResponds[DTSysmonRecordEnumerator](d.ID, objc.Sel("initWithHeartbeatTime:"), time)
	return rv
}

func (d DTSysmonRecordEnumerator) RecordDecoder() IDTSysmonTapRecordDecoder {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("recordDecoder"))
	return DTSysmonTapRecordDecoderFromID(objc.ID(rv))
}
func (d DTSysmonRecordEnumerator) SetRecordDecoder(value IDTSysmonTapRecordDecoder) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setRecordDecoder:"), value)
}
func (d DTSysmonRecordEnumerator) Samples() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("samples"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (d DTSysmonRecordEnumerator) SetSamples(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setSamples:"), value)
}

// EnumerateRecordsWithBlockSync is a synchronous wrapper around [DTSysmonRecordEnumerator.EnumerateRecordsWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (d DTSysmonRecordEnumerator) EnumerateRecordsWithBlockSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	d.EnumerateRecordsWithBlock(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}
