// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"context"
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTActivityTraceTapLocalShuttle] class.
var (
	_DTActivityTraceTapLocalShuttleClass     DTActivityTraceTapLocalShuttleClass
	_DTActivityTraceTapLocalShuttleClassOnce sync.Once
)

func getDTActivityTraceTapLocalShuttleClass() DTActivityTraceTapLocalShuttleClass {
	_DTActivityTraceTapLocalShuttleClassOnce.Do(func() {
		_DTActivityTraceTapLocalShuttleClass = DTActivityTraceTapLocalShuttleClass{class: objc.GetClass("DTActivityTraceTapLocalShuttle")}
	})
	return _DTActivityTraceTapLocalShuttleClass
}

// GetDTActivityTraceTapLocalShuttleClass returns the class object for DTActivityTraceTapLocalShuttle.
func GetDTActivityTraceTapLocalShuttleClass() DTActivityTraceTapLocalShuttleClass {
	return getDTActivityTraceTapLocalShuttleClass()
}

type DTActivityTraceTapLocalShuttleClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTActivityTraceTapLocalShuttleClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTActivityTraceTapLocalShuttleClass) Alloc() DTActivityTraceTapLocalShuttle {
	rv := objc.SendIfResponds[DTActivityTraceTapLocalShuttle](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DTActivityTraceTapLocalShuttle.AddPidToExecEntriesFromMapping]
//   - [DTActivityTraceTapLocalShuttle.Configuration]
//   - [DTActivityTraceTapLocalShuttle.SetConfiguration]
//   - [DTActivityTraceTapLocalShuttle.DidPrepare]
//   - [DTActivityTraceTapLocalShuttle.SetDidPrepare]
//   - [DTActivityTraceTapLocalShuttle.DidStart]
//   - [DTActivityTraceTapLocalShuttle.SetDidStart]
//   - [DTActivityTraceTapLocalShuttle.DidStop]
//   - [DTActivityTraceTapLocalShuttle.SetDidStop]
//   - [DTActivityTraceTapLocalShuttle.EncounteredBackdatedEvent]
//   - [DTActivityTraceTapLocalShuttle.SetEncounteredBackdatedEvent]
//   - [DTActivityTraceTapLocalShuttle.ExecuteStopOnItinerary]
//   - [DTActivityTraceTapLocalShuttle.FailureReason]
//   - [DTActivityTraceTapLocalShuttle.SetFailureReason]
//   - [DTActivityTraceTapLocalShuttle.FetchStartTime]
//   - [DTActivityTraceTapLocalShuttle.SetFetchStartTime]
//   - [DTActivityTraceTapLocalShuttle.FetchWindow]
//   - [DTActivityTraceTapLocalShuttle.SetFetchWindow]
//   - [DTActivityTraceTapLocalShuttle.LastMachContinuousTime]
//   - [DTActivityTraceTapLocalShuttle.SetLastMachContinuousTime]
//   - [DTActivityTraceTapLocalShuttle.LoaderStop]
//   - [DTActivityTraceTapLocalShuttle.SetLoaderStop]
//   - [DTActivityTraceTapLocalShuttle.LostEventsSinceLastVisit]
//   - [DTActivityTraceTapLocalShuttle.SetLostEventsSinceLastVisit]
//   - [DTActivityTraceTapLocalShuttle.NextOutputBytes]
//   - [DTActivityTraceTapLocalShuttle.SetNextOutputBytes]
//   - [DTActivityTraceTapLocalShuttle.OwnersDock]
//   - [DTActivityTraceTapLocalShuttle.SetOwnersDock]
//   - [DTActivityTraceTapLocalShuttle.SetProcessDetectionCallback]
//   - [DTActivityTraceTapLocalShuttle.ShouldFetch]
//   - [DTActivityTraceTapLocalShuttle.SetShouldFetch]
//   - [DTActivityTraceTapLocalShuttle.ShouldStart]
//   - [DTActivityTraceTapLocalShuttle.SetShouldStart]
//   - [DTActivityTraceTapLocalShuttle.ShouldStop]
//   - [DTActivityTraceTapLocalShuttle.SetShouldStop]
//   - [DTActivityTraceTapLocalShuttle.IsFetchComplete]
//   - [DTActivityTraceTapLocalShuttle.SetFetchComplete]
type DTActivityTraceTapLocalShuttle struct {
	objectivec.Object
}

// DTActivityTraceTapLocalShuttleFromID constructs a [DTActivityTraceTapLocalShuttle] from an objc.ID.
func DTActivityTraceTapLocalShuttleFromID(id objc.ID) DTActivityTraceTapLocalShuttle {
	return DTActivityTraceTapLocalShuttle{objectivec.Object{ID: id}}
}

// NOTE: DTActivityTraceTapLocalShuttle embeds objectivec.Object because the parent type is
// unavailable, but IDTActivityTraceTapLocalShuttle embeds IXRMobileAgent, which that fallback
// cannot satisfy; skip compile-time assertion.

// An interface definition for the [DTActivityTraceTapLocalShuttle] class.
//
// # Methods
//
//   - [IDTActivityTraceTapLocalShuttle.AddPidToExecEntriesFromMapping]
//   - [IDTActivityTraceTapLocalShuttle.Configuration]
//   - [IDTActivityTraceTapLocalShuttle.SetConfiguration]
//   - [IDTActivityTraceTapLocalShuttle.DidPrepare]
//   - [IDTActivityTraceTapLocalShuttle.SetDidPrepare]
//   - [IDTActivityTraceTapLocalShuttle.DidStart]
//   - [IDTActivityTraceTapLocalShuttle.SetDidStart]
//   - [IDTActivityTraceTapLocalShuttle.DidStop]
//   - [IDTActivityTraceTapLocalShuttle.SetDidStop]
//   - [IDTActivityTraceTapLocalShuttle.EncounteredBackdatedEvent]
//   - [IDTActivityTraceTapLocalShuttle.SetEncounteredBackdatedEvent]
//   - [IDTActivityTraceTapLocalShuttle.ExecuteStopOnItinerary]
//   - [IDTActivityTraceTapLocalShuttle.FailureReason]
//   - [IDTActivityTraceTapLocalShuttle.SetFailureReason]
//   - [IDTActivityTraceTapLocalShuttle.FetchStartTime]
//   - [IDTActivityTraceTapLocalShuttle.SetFetchStartTime]
//   - [IDTActivityTraceTapLocalShuttle.FetchWindow]
//   - [IDTActivityTraceTapLocalShuttle.SetFetchWindow]
//   - [IDTActivityTraceTapLocalShuttle.LastMachContinuousTime]
//   - [IDTActivityTraceTapLocalShuttle.SetLastMachContinuousTime]
//   - [IDTActivityTraceTapLocalShuttle.LoaderStop]
//   - [IDTActivityTraceTapLocalShuttle.SetLoaderStop]
//   - [IDTActivityTraceTapLocalShuttle.LostEventsSinceLastVisit]
//   - [IDTActivityTraceTapLocalShuttle.SetLostEventsSinceLastVisit]
//   - [IDTActivityTraceTapLocalShuttle.NextOutputBytes]
//   - [IDTActivityTraceTapLocalShuttle.SetNextOutputBytes]
//   - [IDTActivityTraceTapLocalShuttle.OwnersDock]
//   - [IDTActivityTraceTapLocalShuttle.SetOwnersDock]
//   - [IDTActivityTraceTapLocalShuttle.SetProcessDetectionCallback]
//   - [IDTActivityTraceTapLocalShuttle.ShouldFetch]
//   - [IDTActivityTraceTapLocalShuttle.SetShouldFetch]
//   - [IDTActivityTraceTapLocalShuttle.ShouldStart]
//   - [IDTActivityTraceTapLocalShuttle.SetShouldStart]
//   - [IDTActivityTraceTapLocalShuttle.ShouldStop]
//   - [IDTActivityTraceTapLocalShuttle.SetShouldStop]
//   - [IDTActivityTraceTapLocalShuttle.IsFetchComplete]
//   - [IDTActivityTraceTapLocalShuttle.SetFetchComplete]
type IDTActivityTraceTapLocalShuttle interface {
	IXRMobileAgent

	// Topic: Methods

	AddPidToExecEntriesFromMapping(mapping objectivec.IObject)
	Configuration() IDTOSLogLoaderConfiguration
	SetConfiguration(value IDTOSLogLoaderConfiguration)
	DidPrepare() bool
	SetDidPrepare(value bool)
	DidStart() bool
	SetDidStart(value bool)
	DidStop() bool
	SetDidStop(value bool)
	EncounteredBackdatedEvent() bool
	SetEncounteredBackdatedEvent(value bool)
	ExecuteStopOnItinerary(itinerary objectivec.IObject)
	FailureReason() foundation.NSError
	SetFailureReason(value foundation.NSError)
	FetchStartTime() float64
	SetFetchStartTime(value float64)
	FetchWindow() float64
	SetFetchWindow(value float64)
	LastMachContinuousTime() uint64
	SetLastMachContinuousTime(value uint64)
	LoaderStop() IDTOSLogLoader
	SetLoaderStop(value IDTOSLogLoader)
	LostEventsSinceLastVisit() uint32
	SetLostEventsSinceLastVisit(value uint32)
	NextOutputBytes() foundation.NSData
	SetNextOutputBytes(value foundation.NSData)
	OwnersDock() unsafe.Pointer
	SetOwnersDock(value unsafe.Pointer)
	SetProcessDetectionCallback(callback VoidHandler)
	ShouldFetch() bool
	SetShouldFetch(value bool)
	ShouldStart() bool
	SetShouldStart(value bool)
	ShouldStop() bool
	SetShouldStop(value bool)
	IsFetchComplete() bool
	SetFetchComplete(value bool)
}

// Init initializes the instance.
func (d DTActivityTraceTapLocalShuttle) Init() DTActivityTraceTapLocalShuttle {
	rv := objc.SendIfResponds[DTActivityTraceTapLocalShuttle](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTActivityTraceTapLocalShuttle) Autorelease() DTActivityTraceTapLocalShuttle {
	rv := objc.SendIfResponds[DTActivityTraceTapLocalShuttle](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTActivityTraceTapLocalShuttle creates a new DTActivityTraceTapLocalShuttle instance.
func NewDTActivityTraceTapLocalShuttle() DTActivityTraceTapLocalShuttle {
	class := getDTActivityTraceTapLocalShuttleClass()
	rv := objc.SendIfResponds[DTActivityTraceTapLocalShuttle](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (d DTActivityTraceTapLocalShuttle) AddPidToExecEntriesFromMapping(mapping objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("addPidToExecEntriesFromMapping:"), mapping)
}
func (d DTActivityTraceTapLocalShuttle) ExecuteStopOnItinerary(itinerary objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("executeStopOnItinerary:"), itinerary)
}

var _dtactivitytracetaplocalshuttle_setprocessdetectioncallback_p0_key byte

func (d DTActivityTraceTapLocalShuttle) SetProcessDetectionCallback(callback VoidHandler) {
	_block0, _ := NewVoidBlock(callback)
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setProcessDetectionCallback:"), _block0)
}

func (d DTActivityTraceTapLocalShuttle) Configuration() IDTOSLogLoaderConfiguration {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("configuration"))
	return DTOSLogLoaderConfigurationFromID(objc.ID(rv))
}
func (d DTActivityTraceTapLocalShuttle) SetConfiguration(value IDTOSLogLoaderConfiguration) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setConfiguration:"), value)
}
func (d DTActivityTraceTapLocalShuttle) DidPrepare() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("didPrepare"))
	return rv
}
func (d DTActivityTraceTapLocalShuttle) SetDidPrepare(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setDidPrepare:"), value)
}
func (d DTActivityTraceTapLocalShuttle) DidStart() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("didStart"))
	return rv
}
func (d DTActivityTraceTapLocalShuttle) SetDidStart(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setDidStart:"), value)
}
func (d DTActivityTraceTapLocalShuttle) DidStop() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("didStop"))
	return rv
}
func (d DTActivityTraceTapLocalShuttle) SetDidStop(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setDidStop:"), value)
}
func (d DTActivityTraceTapLocalShuttle) EncounteredBackdatedEvent() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("encounteredBackdatedEvent"))
	return rv
}
func (d DTActivityTraceTapLocalShuttle) SetEncounteredBackdatedEvent(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setEncounteredBackdatedEvent:"), value)
}
func (d DTActivityTraceTapLocalShuttle) FailureReason() foundation.NSError {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("failureReason"))
	return foundation.NSErrorFromID(objc.ID(rv))
}
func (d DTActivityTraceTapLocalShuttle) SetFailureReason(value foundation.NSError) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setFailureReason:"), value)
}
func (d DTActivityTraceTapLocalShuttle) IsFetchComplete() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isFetchComplete"))
	return rv
}
func (d DTActivityTraceTapLocalShuttle) SetFetchComplete(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setFetchComplete:"), value)
}
func (d DTActivityTraceTapLocalShuttle) FetchStartTime() float64 {
	rv := objc.SendIfResponds[float64](d.ID, objc.Sel("fetchStartTime"))
	return rv
}
func (d DTActivityTraceTapLocalShuttle) SetFetchStartTime(value float64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setFetchStartTime:"), value)
}
func (d DTActivityTraceTapLocalShuttle) FetchWindow() float64 {
	rv := objc.SendIfResponds[float64](d.ID, objc.Sel("fetchWindow"))
	return rv
}
func (d DTActivityTraceTapLocalShuttle) SetFetchWindow(value float64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setFetchWindow:"), value)
}
func (d DTActivityTraceTapLocalShuttle) LastMachContinuousTime() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("lastMachContinuousTime"))
	return rv
}
func (d DTActivityTraceTapLocalShuttle) SetLastMachContinuousTime(value uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setLastMachContinuousTime:"), value)
}
func (d DTActivityTraceTapLocalShuttle) LoaderStop() IDTOSLogLoader {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("loaderStop"))
	return DTOSLogLoaderFromID(objc.ID(rv))
}
func (d DTActivityTraceTapLocalShuttle) SetLoaderStop(value IDTOSLogLoader) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setLoaderStop:"), value)
}
func (d DTActivityTraceTapLocalShuttle) LostEventsSinceLastVisit() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("lostEventsSinceLastVisit"))
	return rv
}
func (d DTActivityTraceTapLocalShuttle) SetLostEventsSinceLastVisit(value uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setLostEventsSinceLastVisit:"), value)
}
func (d DTActivityTraceTapLocalShuttle) NextOutputBytes() foundation.NSData {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("nextOutputBytes"))
	return foundation.NSDataFromID(objc.ID(rv))
}
func (d DTActivityTraceTapLocalShuttle) SetNextOutputBytes(value foundation.NSData) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setNextOutputBytes:"), value)
}
func (d DTActivityTraceTapLocalShuttle) OwnersDock() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("ownersDock"))
	return rv
}
func (d DTActivityTraceTapLocalShuttle) SetOwnersDock(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setOwnersDock:"), value)
}
func (d DTActivityTraceTapLocalShuttle) ShouldFetch() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("shouldFetch"))
	return rv
}
func (d DTActivityTraceTapLocalShuttle) SetShouldFetch(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setShouldFetch:"), value)
}
func (d DTActivityTraceTapLocalShuttle) ShouldStart() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("shouldStart"))
	return rv
}
func (d DTActivityTraceTapLocalShuttle) SetShouldStart(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setShouldStart:"), value)
}
func (d DTActivityTraceTapLocalShuttle) ShouldStop() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("shouldStop"))
	return rv
}
func (d DTActivityTraceTapLocalShuttle) SetShouldStop(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setShouldStop:"), value)
}

// SetProcessDetectionCallbackSync is a synchronous wrapper around [DTActivityTraceTapLocalShuttle.SetProcessDetectionCallback].
// It blocks until the completion handler fires or the context is cancelled.
func (d DTActivityTraceTapLocalShuttle) SetProcessDetectionCallbackSync(ctx context.Context) error {
	done := make(chan struct{}, 1)
	d.SetProcessDetectionCallback(func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
