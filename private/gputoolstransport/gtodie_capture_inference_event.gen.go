// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTODIECaptureInferenceEvent] class.
var (
	_GTODIECaptureInferenceEventClass     GTODIECaptureInferenceEventClass
	_GTODIECaptureInferenceEventClassOnce sync.Once
)

func getGTODIECaptureInferenceEventClass() GTODIECaptureInferenceEventClass {
	_GTODIECaptureInferenceEventClassOnce.Do(func() {
		_GTODIECaptureInferenceEventClass = GTODIECaptureInferenceEventClass{class: objc.GetClass("GTODIECaptureInferenceEvent")}
	})
	return _GTODIECaptureInferenceEventClass
}

// GetGTODIECaptureInferenceEventClass returns the class object for GTODIECaptureInferenceEvent.
func GetGTODIECaptureInferenceEventClass() GTODIECaptureInferenceEventClass {
	return getGTODIECaptureInferenceEventClass()
}

type GTODIECaptureInferenceEventClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTODIECaptureInferenceEventClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTODIECaptureInferenceEventClass) Alloc() GTODIECaptureInferenceEvent {
	rv := objc.SendIfResponds[GTODIECaptureInferenceEvent](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTODIECaptureInferenceEvent.EncodeWithCoder]
//   - [GTODIECaptureInferenceEvent.EventType]
//   - [GTODIECaptureInferenceEvent.SetEventType]
//   - [GTODIECaptureInferenceEvent.Inference]
//   - [GTODIECaptureInferenceEvent.SetInference]
//   - [GTODIECaptureInferenceEvent.MlAssetLabel]
//   - [GTODIECaptureInferenceEvent.SetMlAssetLabel]
//   - [GTODIECaptureInferenceEvent.Timestamp]
//   - [GTODIECaptureInferenceEvent.SetTimestamp]
//   - [GTODIECaptureInferenceEvent.Wallclock]
//   - [GTODIECaptureInferenceEvent.SetWallclock]
//   - [GTODIECaptureInferenceEvent.InitWithCoder]
type GTODIECaptureInferenceEvent struct {
	objectivec.Object
}

// GTODIECaptureInferenceEventFromID constructs a [GTODIECaptureInferenceEvent] from an objc.ID.
func GTODIECaptureInferenceEventFromID(id objc.ID) GTODIECaptureInferenceEvent {
	return GTODIECaptureInferenceEvent{objectivec.Object{ID: id}}
}

// Ensure GTODIECaptureInferenceEvent implements IGTODIECaptureInferenceEvent.
var _ IGTODIECaptureInferenceEvent = GTODIECaptureInferenceEvent{}

// An interface definition for the [GTODIECaptureInferenceEvent] class.
//
// # Methods
//
//   - [IGTODIECaptureInferenceEvent.EncodeWithCoder]
//   - [IGTODIECaptureInferenceEvent.EventType]
//   - [IGTODIECaptureInferenceEvent.SetEventType]
//   - [IGTODIECaptureInferenceEvent.Inference]
//   - [IGTODIECaptureInferenceEvent.SetInference]
//   - [IGTODIECaptureInferenceEvent.MlAssetLabel]
//   - [IGTODIECaptureInferenceEvent.SetMlAssetLabel]
//   - [IGTODIECaptureInferenceEvent.Timestamp]
//   - [IGTODIECaptureInferenceEvent.SetTimestamp]
//   - [IGTODIECaptureInferenceEvent.Wallclock]
//   - [IGTODIECaptureInferenceEvent.SetWallclock]
//   - [IGTODIECaptureInferenceEvent.InitWithCoder]
type IGTODIECaptureInferenceEvent interface {
	objectivec.IObject

	// Topic: Methods

	EncodeWithCoder(coder foundation.INSCoder)
	EventType() int64
	SetEventType(value int64)
	Inference() IGTODIECaptureInference
	SetInference(value IGTODIECaptureInference)
	MlAssetLabel() string
	SetMlAssetLabel(value string)
	Timestamp() uint64
	SetTimestamp(value uint64)
	Wallclock() unsafe.Pointer
	SetWallclock(value unsafe.Pointer)
	InitWithCoder(coder foundation.INSCoder) GTODIECaptureInferenceEvent
}

// Init initializes the instance.
func (g GTODIECaptureInferenceEvent) Init() GTODIECaptureInferenceEvent {
	rv := objc.SendIfResponds[GTODIECaptureInferenceEvent](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTODIECaptureInferenceEvent) Autorelease() GTODIECaptureInferenceEvent {
	rv := objc.SendIfResponds[GTODIECaptureInferenceEvent](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTODIECaptureInferenceEvent creates a new GTODIECaptureInferenceEvent instance.
func NewGTODIECaptureInferenceEvent() GTODIECaptureInferenceEvent {
	class := getGTODIECaptureInferenceEventClass()
	rv := objc.SendIfResponds[GTODIECaptureInferenceEvent](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTODIECaptureInferenceEventWithCoder(coder objectivec.IObject) GTODIECaptureInferenceEvent {
	instance := getGTODIECaptureInferenceEventClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTODIECaptureInferenceEvent{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTODIECaptureInferenceEventFromID(rv)
}

func (g GTODIECaptureInferenceEvent) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (g GTODIECaptureInferenceEvent) InitWithCoder(coder foundation.INSCoder) GTODIECaptureInferenceEvent {
	rv := objc.SendIfResponds[GTODIECaptureInferenceEvent](g.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}

func (_GTODIECaptureInferenceEventClass GTODIECaptureInferenceEventClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_GTODIECaptureInferenceEventClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}
func (_GTODIECaptureInferenceEventClass GTODIECaptureInferenceEventClass) UnarchiverClasses() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_GTODIECaptureInferenceEventClass.class), objc.Sel("unarchiverClasses"))
	return objectivec.Object{ID: rv}
}

func (g GTODIECaptureInferenceEvent) EventType() int64 {
	rv := objc.SendIfResponds[int64](g.ID, objc.Sel("eventType"))
	return rv
}
func (g GTODIECaptureInferenceEvent) SetEventType(value int64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setEventType:"), value)
}
func (g GTODIECaptureInferenceEvent) Inference() IGTODIECaptureInference {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("inference"))
	return GTODIECaptureInferenceFromID(objc.ID(rv))
}
func (g GTODIECaptureInferenceEvent) SetInference(value IGTODIECaptureInference) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setInference:"), value)
}
func (g GTODIECaptureInferenceEvent) MlAssetLabel() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("mlAssetLabel"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTODIECaptureInferenceEvent) SetMlAssetLabel(value string) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setMlAssetLabel:"), objc.String(value))
}
func (g GTODIECaptureInferenceEvent) Timestamp() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("timestamp"))
	return rv
}
func (g GTODIECaptureInferenceEvent) SetTimestamp(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setTimestamp:"), value)
}
func (g GTODIECaptureInferenceEvent) Wallclock() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("wallclock"))
	return rv
}
func (g GTODIECaptureInferenceEvent) SetWallclock(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setWallclock:"), value)
}
