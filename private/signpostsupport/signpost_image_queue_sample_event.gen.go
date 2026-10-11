// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SignpostImageQueueSampleEvent] class.
var (
	_SignpostImageQueueSampleEventClass     SignpostImageQueueSampleEventClass
	_SignpostImageQueueSampleEventClassOnce sync.Once
)

func getSignpostImageQueueSampleEventClass() SignpostImageQueueSampleEventClass {
	_SignpostImageQueueSampleEventClassOnce.Do(func() {
		_SignpostImageQueueSampleEventClass = SignpostImageQueueSampleEventClass{class: objc.GetClass("SignpostImageQueueSampleEvent")}
	})
	return _SignpostImageQueueSampleEventClass
}

// GetSignpostImageQueueSampleEventClass returns the class object for SignpostImageQueueSampleEvent.
func GetSignpostImageQueueSampleEventClass() SignpostImageQueueSampleEventClass {
	return getSignpostImageQueueSampleEventClass()
}

type SignpostImageQueueSampleEventClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SignpostImageQueueSampleEventClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SignpostImageQueueSampleEventClass) Alloc() SignpostImageQueueSampleEvent {
	rv := objc.SendIfResponds[SignpostImageQueueSampleEvent](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SignpostImageQueueSampleEvent.InitWithImageQueueSampleEvent]
//   - [SignpostImageQueueSampleEvent.QueueID]
//   - [SignpostImageQueueSampleEvent.SurfaceID]
//   - [SignpostImageQueueSampleEvent.ServerSamplingTime]
//   - [SignpostImageQueueSampleEvent.QueueGeneration]
//   - [SignpostImageQueueSampleEvent.FrameSeed]
type SignpostImageQueueSampleEvent struct {
	objectivec.Object
}

// SignpostImageQueueSampleEventFromID constructs a [SignpostImageQueueSampleEvent] from an objc.ID.
func SignpostImageQueueSampleEventFromID(id objc.ID) SignpostImageQueueSampleEvent {
	return SignpostImageQueueSampleEvent{objectivec.Object{ID: id}}
}

// Ensure SignpostImageQueueSampleEvent implements ISignpostImageQueueSampleEvent.
var _ ISignpostImageQueueSampleEvent = SignpostImageQueueSampleEvent{}

// An interface definition for the [SignpostImageQueueSampleEvent] class.
//
// # Methods
//
//   - [ISignpostImageQueueSampleEvent.InitWithImageQueueSampleEvent]
//   - [ISignpostImageQueueSampleEvent.QueueID]
//   - [ISignpostImageQueueSampleEvent.SurfaceID]
//   - [ISignpostImageQueueSampleEvent.ServerSamplingTime]
//   - [ISignpostImageQueueSampleEvent.QueueGeneration]
//   - [ISignpostImageQueueSampleEvent.FrameSeed]
type ISignpostImageQueueSampleEvent interface {
	objectivec.IObject

	// Topic: Methods

	InitWithImageQueueSampleEvent(event objectivec.IObject) SignpostImageQueueSampleEvent
	QueueID() uint32
	SurfaceID() uint32
	ServerSamplingTime() float64
	QueueGeneration() uint32
	FrameSeed() uint32
}

// Init initializes the instance.
func (s SignpostImageQueueSampleEvent) Init() SignpostImageQueueSampleEvent {
	rv := objc.SendIfResponds[SignpostImageQueueSampleEvent](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SignpostImageQueueSampleEvent) Autorelease() SignpostImageQueueSampleEvent {
	rv := objc.SendIfResponds[SignpostImageQueueSampleEvent](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSignpostImageQueueSampleEvent creates a new SignpostImageQueueSampleEvent instance.
func NewSignpostImageQueueSampleEvent() SignpostImageQueueSampleEvent {
	class := getSignpostImageQueueSampleEventClass()
	rv := objc.SendIfResponds[SignpostImageQueueSampleEvent](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewSignpostImageQueueSampleEventWithImageQueueSampleEvent(event objectivec.IObject) SignpostImageQueueSampleEvent {
	instance := getSignpostImageQueueSampleEventClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithImageQueueSampleEvent:"), event)
	return SignpostImageQueueSampleEventFromID(rv)
}

func (s SignpostImageQueueSampleEvent) InitWithImageQueueSampleEvent(event objectivec.IObject) SignpostImageQueueSampleEvent {
	rv := objc.SendIfResponds[SignpostImageQueueSampleEvent](s.ID, objc.Sel("initWithImageQueueSampleEvent:"), event)
	return rv
}

func (s SignpostImageQueueSampleEvent) QueueID() uint32 {
	rv := objc.SendIfResponds[uint32](s.ID, objc.Sel("queueID"))
	return rv
}
func (s SignpostImageQueueSampleEvent) SurfaceID() uint32 {
	rv := objc.SendIfResponds[uint32](s.ID, objc.Sel("surfaceID"))
	return rv
}
func (s SignpostImageQueueSampleEvent) ServerSamplingTime() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("serverSamplingTime"))
	return rv
}
func (s SignpostImageQueueSampleEvent) QueueGeneration() uint32 {
	rv := objc.SendIfResponds[uint32](s.ID, objc.Sel("queueGeneration"))
	return rv
}
func (s SignpostImageQueueSampleEvent) FrameSeed() uint32 {
	rv := objc.SendIfResponds[uint32](s.ID, objc.Sel("frameSeed"))
	return rv
}
