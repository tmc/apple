// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTCoreAICaptureInferenceEvent] class.
var (
	_GTCoreAICaptureInferenceEventClass     GTCoreAICaptureInferenceEventClass
	_GTCoreAICaptureInferenceEventClassOnce sync.Once
)

func getGTCoreAICaptureInferenceEventClass() GTCoreAICaptureInferenceEventClass {
	_GTCoreAICaptureInferenceEventClassOnce.Do(func() {
		_GTCoreAICaptureInferenceEventClass = GTCoreAICaptureInferenceEventClass{class: objc.GetClass("GTCoreAICaptureInferenceEvent")}
	})
	return _GTCoreAICaptureInferenceEventClass
}

// GetGTCoreAICaptureInferenceEventClass returns the class object for GTCoreAICaptureInferenceEvent.
func GetGTCoreAICaptureInferenceEventClass() GTCoreAICaptureInferenceEventClass {
	return getGTCoreAICaptureInferenceEventClass()
}

type GTCoreAICaptureInferenceEventClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTCoreAICaptureInferenceEventClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTCoreAICaptureInferenceEventClass) Alloc() GTCoreAICaptureInferenceEvent {
	rv := objc.SendIfResponds[GTCoreAICaptureInferenceEvent](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTCoreAICaptureInferenceEvent.EncodeWithCoder]
//   - [GTCoreAICaptureInferenceEvent.EventType]
//   - [GTCoreAICaptureInferenceEvent.SetEventType]
//   - [GTCoreAICaptureInferenceEvent.Inference]
//   - [GTCoreAICaptureInferenceEvent.SetInference]
//   - [GTCoreAICaptureInferenceEvent.MlAssetLabel]
//   - [GTCoreAICaptureInferenceEvent.SetMlAssetLabel]
//   - [GTCoreAICaptureInferenceEvent.Timestamp]
//   - [GTCoreAICaptureInferenceEvent.SetTimestamp]
//   - [GTCoreAICaptureInferenceEvent.Wallclock]
//   - [GTCoreAICaptureInferenceEvent.SetWallclock]
//   - [GTCoreAICaptureInferenceEvent.InitWithCoder]
type GTCoreAICaptureInferenceEvent struct {
	objectivec.Object
}

// GTCoreAICaptureInferenceEventFromID constructs a [GTCoreAICaptureInferenceEvent] from an objc.ID.
func GTCoreAICaptureInferenceEventFromID(id objc.ID) GTCoreAICaptureInferenceEvent {
	return GTCoreAICaptureInferenceEvent{objectivec.Object{ID: id}}
}

// Ensure GTCoreAICaptureInferenceEvent implements IGTCoreAICaptureInferenceEvent.
var _ IGTCoreAICaptureInferenceEvent = GTCoreAICaptureInferenceEvent{}

// An interface definition for the [GTCoreAICaptureInferenceEvent] class.
//
// # Methods
//
//   - [IGTCoreAICaptureInferenceEvent.EncodeWithCoder]
//   - [IGTCoreAICaptureInferenceEvent.EventType]
//   - [IGTCoreAICaptureInferenceEvent.SetEventType]
//   - [IGTCoreAICaptureInferenceEvent.Inference]
//   - [IGTCoreAICaptureInferenceEvent.SetInference]
//   - [IGTCoreAICaptureInferenceEvent.MlAssetLabel]
//   - [IGTCoreAICaptureInferenceEvent.SetMlAssetLabel]
//   - [IGTCoreAICaptureInferenceEvent.Timestamp]
//   - [IGTCoreAICaptureInferenceEvent.SetTimestamp]
//   - [IGTCoreAICaptureInferenceEvent.Wallclock]
//   - [IGTCoreAICaptureInferenceEvent.SetWallclock]
//   - [IGTCoreAICaptureInferenceEvent.InitWithCoder]
type IGTCoreAICaptureInferenceEvent interface {
	objectivec.IObject

	// Topic: Methods

	EncodeWithCoder(coder foundation.INSCoder)
	EventType() int64
	SetEventType(value int64)
	Inference() IGTCoreAICaptureInference
	SetInference(value IGTCoreAICaptureInference)
	MlAssetLabel() string
	SetMlAssetLabel(value string)
	Timestamp() uint64
	SetTimestamp(value uint64)
	Wallclock() unsafe.Pointer
	SetWallclock(value unsafe.Pointer)
	InitWithCoder(coder foundation.INSCoder) GTCoreAICaptureInferenceEvent
}

// Init initializes the instance.
func (g GTCoreAICaptureInferenceEvent) Init() GTCoreAICaptureInferenceEvent {
	rv := objc.SendIfResponds[GTCoreAICaptureInferenceEvent](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTCoreAICaptureInferenceEvent) Autorelease() GTCoreAICaptureInferenceEvent {
	rv := objc.SendIfResponds[GTCoreAICaptureInferenceEvent](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTCoreAICaptureInferenceEvent creates a new GTCoreAICaptureInferenceEvent instance.
func NewGTCoreAICaptureInferenceEvent() GTCoreAICaptureInferenceEvent {
	class := getGTCoreAICaptureInferenceEventClass()
	rv := objc.SendIfResponds[GTCoreAICaptureInferenceEvent](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTCoreAICaptureInferenceEventWithCoder(coder objectivec.IObject) GTCoreAICaptureInferenceEvent {
	instance := getGTCoreAICaptureInferenceEventClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTCoreAICaptureInferenceEvent{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTCoreAICaptureInferenceEventFromID(rv)
}

func (g GTCoreAICaptureInferenceEvent) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (g GTCoreAICaptureInferenceEvent) InitWithCoder(coder foundation.INSCoder) GTCoreAICaptureInferenceEvent {
	rv := objc.SendIfResponds[GTCoreAICaptureInferenceEvent](g.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}

func (_GTCoreAICaptureInferenceEventClass GTCoreAICaptureInferenceEventClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_GTCoreAICaptureInferenceEventClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}
func (_GTCoreAICaptureInferenceEventClass GTCoreAICaptureInferenceEventClass) UnarchiverClasses() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_GTCoreAICaptureInferenceEventClass.class), objc.Sel("unarchiverClasses"))
	return objectivec.Object{ID: rv}
}

func (g GTCoreAICaptureInferenceEvent) EventType() int64 {
	rv := objc.SendIfResponds[int64](g.ID, objc.Sel("eventType"))
	return rv
}
func (g GTCoreAICaptureInferenceEvent) SetEventType(value int64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setEventType:"), value)
}
func (g GTCoreAICaptureInferenceEvent) Inference() IGTCoreAICaptureInference {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("inference"))
	return GTCoreAICaptureInferenceFromID(objc.ID(rv))
}
func (g GTCoreAICaptureInferenceEvent) SetInference(value IGTCoreAICaptureInference) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setInference:"), value)
}
func (g GTCoreAICaptureInferenceEvent) MlAssetLabel() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("mlAssetLabel"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTCoreAICaptureInferenceEvent) SetMlAssetLabel(value string) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setMlAssetLabel:"), objc.String(value))
}
func (g GTCoreAICaptureInferenceEvent) Timestamp() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("timestamp"))
	return rv
}
func (g GTCoreAICaptureInferenceEvent) SetTimestamp(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setTimestamp:"), value)
}
func (g GTCoreAICaptureInferenceEvent) Wallclock() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("wallclock"))
	return rv
}
func (g GTCoreAICaptureInferenceEvent) SetWallclock(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setWallclock:"), value)
}
