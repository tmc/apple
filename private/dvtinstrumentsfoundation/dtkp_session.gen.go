// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTKPSession] class.
var (
	_DTKPSessionClass     DTKPSessionClass
	_DTKPSessionClassOnce sync.Once
)

func getDTKPSessionClass() DTKPSessionClass {
	_DTKPSessionClassOnce.Do(func() {
		_DTKPSessionClass = DTKPSessionClass{class: objc.GetClass("DTKPSession")}
	})
	return _DTKPSessionClass
}

// GetDTKPSessionClass returns the class object for DTKPSession.
func GetDTKPSessionClass() DTKPSessionClass {
	return getDTKPSessionClass()
}

type DTKPSessionClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTKPSessionClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTKPSessionClass) Alloc() DTKPSession {
	rv := objc.SendIfResponds[DTKPSession](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DTKPSession._lockKPerf]
//   - [DTKPSession._unlockKperf]
//   - [DTKPSession.IsActive]
//   - [DTKPSession.IsPaused]
//   - [DTKPSession.Pause]
//   - [DTKPSession.RecordingPriority]
//   - [DTKPSession.SetRecordingPriority]
//   - [DTKPSession.Resume]
//   - [DTKPSession.SessionID]
//   - [DTKPSession.Start]
//   - [DTKPSession.Stop]
//   - [DTKPSession.SwapOutCurrentDatastream]
//   - [DTKPSession.InitWithConfigAndAggregator]
type DTKPSession struct {
	objectivec.Object
}

// DTKPSessionFromID constructs a [DTKPSession] from an objc.ID.
func DTKPSessionFromID(id objc.ID) DTKPSession {
	return DTKPSession{objectivec.Object{ID: id}}
}

// Ensure DTKPSession implements IDTKPSession.
var _ IDTKPSession = DTKPSession{}

// An interface definition for the [DTKPSession] class.
//
// # Methods
//
//   - [IDTKPSession._lockKPerf]
//   - [IDTKPSession._unlockKperf]
//   - [IDTKPSession.IsActive]
//   - [IDTKPSession.IsPaused]
//   - [IDTKPSession.Pause]
//   - [IDTKPSession.RecordingPriority]
//   - [IDTKPSession.SetRecordingPriority]
//   - [IDTKPSession.Resume]
//   - [IDTKPSession.SessionID]
//   - [IDTKPSession.Start]
//   - [IDTKPSession.Stop]
//   - [IDTKPSession.SwapOutCurrentDatastream]
//   - [IDTKPSession.InitWithConfigAndAggregator]
type IDTKPSession interface {
	objectivec.IObject

	// Topic: Methods

	_lockKPerf() objectivec.IObject
	_unlockKperf() int32
	IsActive() bool
	IsPaused() bool
	Pause(pause []objectivec.IObject) bool
	RecordingPriority() byte
	SetRecordingPriority(value byte)
	Resume(resume []objectivec.IObject) bool
	SessionID() uint32
	Start(start []objectivec.IObject) bool
	Stop(stop []objectivec.IObject) bool
	SwapOutCurrentDatastream(datastream []objectivec.IObject) objectivec.IObject
	InitWithConfigAndAggregator(config objectivec.IObject, aggregator objectivec.IObject) DTKPSession
}

// Init initializes the instance.
func (d DTKPSession) Init() DTKPSession {
	rv := objc.SendIfResponds[DTKPSession](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTKPSession) Autorelease() DTKPSession {
	rv := objc.SendIfResponds[DTKPSession](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTKPSession creates a new DTKPSession instance.
func NewDTKPSession() DTKPSession {
	class := getDTKPSessionClass()
	rv := objc.SendIfResponds[DTKPSession](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDTKPSessionWithConfigAndAggregator(config objectivec.IObject, aggregator objectivec.IObject) DTKPSession {
	instance := getDTKPSessionClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithConfig:andAggregator:"), config, aggregator)
	return DTKPSessionFromID(rv)
}

func (d DTKPSession) _lockKPerf() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_lockKPerf"))
	return objectivec.Object{ID: rv}
}

// LockKPerf is an exported wrapper for the private method _lockKPerf.
func (d DTKPSession) LockKPerf() (objectivec.IObject, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_lockKPerf")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_lockKPerf"}
		return nil, err
	}
	return d._lockKPerf(), nil
}

// CanLockKPerf reports whether the receiver responds to the private selector _lockKPerf.
func (d DTKPSession) CanLockKPerf() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_lockKPerf"))
}
func (d DTKPSession) _unlockKperf() int32 {
	rv := objc.SendIfResponds[int32](d.ID, objc.Sel("_unlockKperf"))
	return rv
}

// UnlockKperf is an exported wrapper for the private method _unlockKperf.
func (d DTKPSession) UnlockKperf() (int32, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_unlockKperf")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_unlockKperf"}
		return 0, err
	}
	return d._unlockKperf(), nil
}

// CanUnlockKperf reports whether the receiver responds to the private selector _unlockKperf.
func (d DTKPSession) CanUnlockKperf() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_unlockKperf"))
}
func (d DTKPSession) IsActive() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isActive"))
	return rv
}
func (d DTKPSession) IsPaused() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isPaused"))
	return rv
}
func (d DTKPSession) Pause(pause []objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("pause:"), objectivec.IObjectSliceToNSArray(pause))
	return rv
}
func (d DTKPSession) Resume(resume []objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("resume:"), objectivec.IObjectSliceToNSArray(resume))
	return rv
}
func (d DTKPSession) Start(start []objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("start:"), objectivec.IObjectSliceToNSArray(start))
	return rv
}
func (d DTKPSession) Stop(stop []objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("stop:"), objectivec.IObjectSliceToNSArray(stop))
	return rv
}
func (d DTKPSession) SwapOutCurrentDatastream(datastream []objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("swapOutCurrentDatastream:"), objectivec.IObjectSliceToNSArray(datastream))
	return objectivec.Object{ID: rv}
}
func (d DTKPSession) InitWithConfigAndAggregator(config objectivec.IObject, aggregator objectivec.IObject) DTKPSession {
	rv := objc.SendIfResponds[DTKPSession](d.ID, objc.Sel("initWithConfig:andAggregator:"), config, aggregator)
	return rv
}

func (_DTKPSessionClass DTKPSessionClass) BlessPid(pid int32) int32 {
	rv := objc.SendIfResponds[int32](objc.ID(_DTKPSessionClass.class), objc.Sel("blessPid:"), pid)
	return rv
}

func (d DTKPSession) RecordingPriority() byte {
	rv := objc.SendIfResponds[byte](d.ID, objc.Sel("recordingPriority"))
	return rv
}
func (d DTKPSession) SetRecordingPriority(value byte) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setRecordingPriority:"), value)
}
func (d DTKPSession) SessionID() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("sessionID"))
	return rv
}
