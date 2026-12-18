// Code generated from Apple documentation for gpurawcounter. DO NOT EDIT.

package gpurawcounter

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GPURawCounterSourceTrigger] class.
var (
	_GPURawCounterSourceTriggerClass     GPURawCounterSourceTriggerClass
	_GPURawCounterSourceTriggerClassOnce sync.Once
)

func getGPURawCounterSourceTriggerClass() GPURawCounterSourceTriggerClass {
	_GPURawCounterSourceTriggerClassOnce.Do(func() {
		_GPURawCounterSourceTriggerClass = GPURawCounterSourceTriggerClass{class: objc.GetClass("_GPURawCounterSourceTrigger")}
	})
	return _GPURawCounterSourceTriggerClass
}

// GetGPURawCounterSourceTriggerClass returns the class object for _GPURawCounterSourceTrigger.
func GetGPURawCounterSourceTriggerClass() GPURawCounterSourceTriggerClass {
	return getGPURawCounterSourceTriggerClass()
}

type GPURawCounterSourceTriggerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GPURawCounterSourceTriggerClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GPURawCounterSourceTriggerClass) Alloc() GPURawCounterSourceTrigger {
	rv := objc.SendIfResponds[GPURawCounterSourceTrigger](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GPURawCounterSourceTrigger.Name]
//   - [GPURawCounterSourceTrigger.Options]
//   - [GPURawCounterSourceTrigger.InitWithNameDescriptionOptions]
//   - [GPURawCounterSourceTrigger.Description]
type GPURawCounterSourceTrigger struct {
	objectivec.Object
}

// GPURawCounterSourceTriggerFromID constructs a [GPURawCounterSourceTrigger] from an objc.ID.
func GPURawCounterSourceTriggerFromID(id objc.ID) GPURawCounterSourceTrigger {
	return GPURawCounterSourceTrigger{objectivec.Object{ID: id}}
}

// Ensure GPURawCounterSourceTrigger implements IGPURawCounterSourceTrigger.
var _ IGPURawCounterSourceTrigger = GPURawCounterSourceTrigger{}

// An interface definition for the [GPURawCounterSourceTrigger] class.
//
// # Methods
//
//   - [IGPURawCounterSourceTrigger.Name]
//   - [IGPURawCounterSourceTrigger.Options]
//   - [IGPURawCounterSourceTrigger.InitWithNameDescriptionOptions]
//   - [IGPURawCounterSourceTrigger.Description]
type IGPURawCounterSourceTrigger interface {
	objectivec.IObject

	// Topic: Methods

	Name() string
	Options() foundation.INSDictionary
	InitWithNameDescriptionOptions(name objectivec.IObject, description objectivec.IObject, options objectivec.IObject) GPURawCounterSourceTrigger
	Description() string
}

// Init initializes the instance.
func (g GPURawCounterSourceTrigger) Init() GPURawCounterSourceTrigger {
	rv := objc.SendIfResponds[GPURawCounterSourceTrigger](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GPURawCounterSourceTrigger) Autorelease() GPURawCounterSourceTrigger {
	rv := objc.SendIfResponds[GPURawCounterSourceTrigger](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGPURawCounterSourceTrigger creates a new GPURawCounterSourceTrigger instance.
func NewGPURawCounterSourceTrigger() GPURawCounterSourceTrigger {
	class := getGPURawCounterSourceTriggerClass()
	rv := objc.SendIfResponds[GPURawCounterSourceTrigger](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGPURawCounterSourceTriggerWithNameDescriptionOptions(name objectivec.IObject, description objectivec.IObject, options objectivec.IObject) GPURawCounterSourceTrigger {
	instance := getGPURawCounterSourceTriggerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithName:description:options:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GPURawCounterSourceTrigger{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithName:description:options:"), name, description, options)
	return GPURawCounterSourceTriggerFromID(rv)
}

func (g GPURawCounterSourceTrigger) InitWithNameDescriptionOptions(name objectivec.IObject, description objectivec.IObject, options objectivec.IObject) GPURawCounterSourceTrigger {
	rv := objc.SendIfResponds[GPURawCounterSourceTrigger](g.ID, objc.Sel("initWithName:description:options:"), name, description, options)
	return rv
}

func (g GPURawCounterSourceTrigger) Description() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (g GPURawCounterSourceTrigger) Name() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("name"))
	return foundation.NSStringFromID(rv).String()
}
func (g GPURawCounterSourceTrigger) Options() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("options"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
