// Code generated from Apple documentation for skylight. DO NOT EDIT.

package skylight

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [WSLetterboxSidecarEventProcessor] class.
var (
	_WSLetterboxSidecarEventProcessorClass     WSLetterboxSidecarEventProcessorClass
	_WSLetterboxSidecarEventProcessorClassOnce sync.Once
)

func getWSLetterboxSidecarEventProcessorClass() WSLetterboxSidecarEventProcessorClass {
	_WSLetterboxSidecarEventProcessorClassOnce.Do(func() {
		_WSLetterboxSidecarEventProcessorClass = WSLetterboxSidecarEventProcessorClass{class: objc.GetClass("WSLetterboxSidecarEventProcessor")}
	})
	return _WSLetterboxSidecarEventProcessorClass
}

// GetWSLetterboxSidecarEventProcessorClass returns the class object for WSLetterboxSidecarEventProcessor.
func GetWSLetterboxSidecarEventProcessorClass() WSLetterboxSidecarEventProcessorClass {
	return getWSLetterboxSidecarEventProcessorClass()
}

type WSLetterboxSidecarEventProcessorClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (wc WSLetterboxSidecarEventProcessorClass) Class() objc.Class {
	return wc.class
}

// Alloc allocates memory for a new instance of the class.
func (wc WSLetterboxSidecarEventProcessorClass) Alloc() WSLetterboxSidecarEventProcessor {
	rv := objc.SendIfResponds[WSLetterboxSidecarEventProcessor](objc.ID(wc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [WSLetterboxSidecarEventProcessor.ClearEventState]
//   - [WSLetterboxSidecarEventProcessor.ProcessEventDispatcher]
//   - [WSLetterboxSidecarEventProcessor.InitWithHIDEventSenderCache]
type WSLetterboxSidecarEventProcessor struct {
	objectivec.Object
}

// WSLetterboxSidecarEventProcessorFromID constructs a [WSLetterboxSidecarEventProcessor] from an objc.ID.
func WSLetterboxSidecarEventProcessorFromID(id objc.ID) WSLetterboxSidecarEventProcessor {
	return WSLetterboxSidecarEventProcessor{objectivec.Object{ID: id}}
}

// Ensure WSLetterboxSidecarEventProcessor implements IWSLetterboxSidecarEventProcessor.
var _ IWSLetterboxSidecarEventProcessor = WSLetterboxSidecarEventProcessor{}

// An interface definition for the [WSLetterboxSidecarEventProcessor] class.
//
// # Methods
//
//   - [IWSLetterboxSidecarEventProcessor.ClearEventState]
//   - [IWSLetterboxSidecarEventProcessor.ProcessEventDispatcher]
//   - [IWSLetterboxSidecarEventProcessor.InitWithHIDEventSenderCache]
type IWSLetterboxSidecarEventProcessor interface {
	objectivec.IObject

	// Topic: Methods

	ClearEventState()
	ProcessEventDispatcher(event *SLSEventRecord, dispatcher objectivec.IObject) int64
	InitWithHIDEventSenderCache(cache objectivec.IObject) WSLetterboxSidecarEventProcessor
}

// Init initializes the instance.
func (w WSLetterboxSidecarEventProcessor) Init() WSLetterboxSidecarEventProcessor {
	rv := objc.SendIfResponds[WSLetterboxSidecarEventProcessor](w.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (w WSLetterboxSidecarEventProcessor) Autorelease() WSLetterboxSidecarEventProcessor {
	rv := objc.SendIfResponds[WSLetterboxSidecarEventProcessor](w.ID, objc.Sel("autorelease"))
	return rv
}

// NewWSLetterboxSidecarEventProcessor creates a new WSLetterboxSidecarEventProcessor instance.
func NewWSLetterboxSidecarEventProcessor() WSLetterboxSidecarEventProcessor {
	class := getWSLetterboxSidecarEventProcessorClass()
	rv := objc.SendIfResponds[WSLetterboxSidecarEventProcessor](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewWSLetterboxSidecarEventProcessorWithHIDEventSenderCache(cache objectivec.IObject) WSLetterboxSidecarEventProcessor {
	instance := getWSLetterboxSidecarEventProcessorClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithHIDEventSenderCache:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return WSLetterboxSidecarEventProcessor{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithHIDEventSenderCache:"), cache)
	return WSLetterboxSidecarEventProcessorFromID(rv)
}

func (w WSLetterboxSidecarEventProcessor) ClearEventState() {
	objc.SendIfResponds[struct{}](w.ID, objc.Sel("clearEventState"))
}
func (w WSLetterboxSidecarEventProcessor) ProcessEventDispatcher(event *SLSEventRecord, dispatcher objectivec.IObject) int64 {
	rv := objc.SendIfResponds[int64](w.ID, objc.Sel("processEvent:dispatcher:"), unsafe.Pointer(event), dispatcher)
	return rv
}
func (w WSLetterboxSidecarEventProcessor) InitWithHIDEventSenderCache(cache objectivec.IObject) WSLetterboxSidecarEventProcessor {
	rv := objc.SendIfResponds[WSLetterboxSidecarEventProcessor](w.ID, objc.Sel("initWithHIDEventSenderCache:"), cache)
	return rv
}
