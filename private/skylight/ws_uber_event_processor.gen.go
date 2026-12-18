// Code generated from Apple documentation for skylight. DO NOT EDIT.

package skylight

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [WSUberEventProcessor] class.
var (
	_WSUberEventProcessorClass     WSUberEventProcessorClass
	_WSUberEventProcessorClassOnce sync.Once
)

func getWSUberEventProcessorClass() WSUberEventProcessorClass {
	_WSUberEventProcessorClassOnce.Do(func() {
		_WSUberEventProcessorClass = WSUberEventProcessorClass{class: objc.GetClass("WSUberEventProcessor")}
	})
	return _WSUberEventProcessorClass
}

// GetWSUberEventProcessorClass returns the class object for WSUberEventProcessor.
func GetWSUberEventProcessorClass() WSUberEventProcessorClass {
	return getWSUberEventProcessorClass()
}

type WSUberEventProcessorClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (wc WSUberEventProcessorClass) Class() objc.Class {
	return wc.class
}

// Alloc allocates memory for a new instance of the class.
func (wc WSUberEventProcessorClass) Alloc() WSUberEventProcessor {
	rv := objc.SendIfResponds[WSUberEventProcessor](objc.ID(wc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [WSUberEventProcessor.ClearEventState]
//   - [WSUberEventProcessor.ModernSidecarEventProcessor]
//   - [WSUberEventProcessor.ProcessEventDispatcher]
//   - [WSUberEventProcessor.InitWithDeliveryManagerDispatcher]
//   - [WSUberEventProcessor.DebugDescription]
//   - [WSUberEventProcessor.Description]
//   - [WSUberEventProcessor.Hash]
//   - [WSUberEventProcessor.Superclass]
type WSUberEventProcessor struct {
	objectivec.Object
}

// WSUberEventProcessorFromID constructs a [WSUberEventProcessor] from an objc.ID.
func WSUberEventProcessorFromID(id objc.ID) WSUberEventProcessor {
	return WSUberEventProcessor{objectivec.Object{ID: id}}
}

// Ensure WSUberEventProcessor implements IWSUberEventProcessor.
var _ IWSUberEventProcessor = WSUberEventProcessor{}

// An interface definition for the [WSUberEventProcessor] class.
//
// # Methods
//
//   - [IWSUberEventProcessor.ClearEventState]
//   - [IWSUberEventProcessor.ModernSidecarEventProcessor]
//   - [IWSUberEventProcessor.ProcessEventDispatcher]
//   - [IWSUberEventProcessor.InitWithDeliveryManagerDispatcher]
//   - [IWSUberEventProcessor.DebugDescription]
//   - [IWSUberEventProcessor.Description]
//   - [IWSUberEventProcessor.Hash]
//   - [IWSUberEventProcessor.Superclass]
type IWSUberEventProcessor interface {
	objectivec.IObject

	// Topic: Methods

	ClearEventState()
	ModernSidecarEventProcessor() IWSModernSidecarEventProcessor
	ProcessEventDispatcher(event SLSEventRecordRef, dispatcher objectivec.IObject) int64
	InitWithDeliveryManagerDispatcher(manager objectivec.IObject, dispatcher objectivec.IObject) WSUberEventProcessor
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (w WSUberEventProcessor) Init() WSUberEventProcessor {
	rv := objc.SendIfResponds[WSUberEventProcessor](w.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (w WSUberEventProcessor) Autorelease() WSUberEventProcessor {
	rv := objc.SendIfResponds[WSUberEventProcessor](w.ID, objc.Sel("autorelease"))
	return rv
}

// NewWSUberEventProcessor creates a new WSUberEventProcessor instance.
func NewWSUberEventProcessor() WSUberEventProcessor {
	class := getWSUberEventProcessorClass()
	rv := objc.SendIfResponds[WSUberEventProcessor](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewWSUberEventProcessorWithDeliveryManagerDispatcher(manager objectivec.IObject, dispatcher objectivec.IObject) WSUberEventProcessor {
	instance := getWSUberEventProcessorClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithDeliveryManager:dispatcher:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return WSUberEventProcessor{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDeliveryManager:dispatcher:"), manager, dispatcher)
	return WSUberEventProcessorFromID(rv)
}

func (w WSUberEventProcessor) ClearEventState() {
	objc.SendIfResponds[struct{}](w.ID, objc.Sel("clearEventState"))
}
func (w WSUberEventProcessor) ProcessEventDispatcher(event SLSEventRecordRef, dispatcher objectivec.IObject) int64 {
	rv := objc.SendIfResponds[int64](w.ID, objc.Sel("processEvent:dispatcher:"), event, dispatcher)
	return rv
}
func (w WSUberEventProcessor) InitWithDeliveryManagerDispatcher(manager objectivec.IObject, dispatcher objectivec.IObject) WSUberEventProcessor {
	rv := objc.SendIfResponds[WSUberEventProcessor](w.ID, objc.Sel("initWithDeliveryManager:dispatcher:"), manager, dispatcher)
	return rv
}

func (w WSUberEventProcessor) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](w.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (w WSUberEventProcessor) Description() string {
	rv := objc.SendIfResponds[objc.ID](w.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (w WSUberEventProcessor) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](w.ID, objc.Sel("hash"))
	return rv
}
func (w WSUberEventProcessor) ModernSidecarEventProcessor() IWSModernSidecarEventProcessor {
	rv := objc.SendIfResponds[objc.ID](w.ID, objc.Sel("modernSidecarEventProcessor"))
	return WSModernSidecarEventProcessorFromID(objc.ID(rv))
}
func (w WSUberEventProcessor) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](w.ID, objc.Sel("superclass"))
	return rv
}
