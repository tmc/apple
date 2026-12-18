// Code generated from Apple documentation for gpurawcounter. DO NOT EDIT.

package gpurawcounter

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GPURawCounter] class.
var (
	_GPURawCounterClass     GPURawCounterClass
	_GPURawCounterClassOnce sync.Once
)

func getGPURawCounterClass() GPURawCounterClass {
	_GPURawCounterClassOnce.Do(func() {
		_GPURawCounterClass = GPURawCounterClass{class: objc.GetClass("_GPURawCounter")}
	})
	return _GPURawCounterClass
}

// GetGPURawCounterClass returns the class object for _GPURawCounter.
func GetGPURawCounterClass() GPURawCounterClass {
	return getGPURawCounterClass()
}

type GPURawCounterClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GPURawCounterClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GPURawCounterClass) Alloc() GPURawCounter {
	rv := objc.SendIfResponds[GPURawCounter](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GPURawCounter.CounterValueType]
//   - [GPURawCounter.Name]
//   - [GPURawCounter.SubEventList]
//   - [GPURawCounter.InitWithNameDescriptionValueType]
//   - [GPURawCounter.InitWithNameDescriptionValueTypeSubEventList]
//   - [GPURawCounter.Description]
type GPURawCounter struct {
	objectivec.Object
}

// GPURawCounterFromID constructs a [GPURawCounter] from an objc.ID.
func GPURawCounterFromID(id objc.ID) GPURawCounter {
	return GPURawCounter{objectivec.Object{ID: id}}
}

// Ensure GPURawCounter implements IGPURawCounter.
var _ IGPURawCounter = GPURawCounter{}

// An interface definition for the [GPURawCounter] class.
//
// # Methods
//
//   - [IGPURawCounter.CounterValueType]
//   - [IGPURawCounter.Name]
//   - [IGPURawCounter.SubEventList]
//   - [IGPURawCounter.InitWithNameDescriptionValueType]
//   - [IGPURawCounter.InitWithNameDescriptionValueTypeSubEventList]
//   - [IGPURawCounter.Description]
type IGPURawCounter interface {
	objectivec.IObject

	// Topic: Methods

	CounterValueType() uint64
	Name() string
	SubEventList() foundation.INSArray
	InitWithNameDescriptionValueType(name objectivec.IObject, description objectivec.IObject, type_ uint64) GPURawCounter
	InitWithNameDescriptionValueTypeSubEventList(name objectivec.IObject, description objectivec.IObject, type_ uint64, list objectivec.IObject) GPURawCounter
	Description() string
}

// Init initializes the instance.
func (g GPURawCounter) Init() GPURawCounter {
	rv := objc.SendIfResponds[GPURawCounter](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GPURawCounter) Autorelease() GPURawCounter {
	rv := objc.SendIfResponds[GPURawCounter](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGPURawCounter creates a new GPURawCounter instance.
func NewGPURawCounter() GPURawCounter {
	class := getGPURawCounterClass()
	rv := objc.SendIfResponds[GPURawCounter](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGPURawCounterWithNameDescriptionValueType(name objectivec.IObject, description objectivec.IObject, type_ uint64) GPURawCounter {
	instance := getGPURawCounterClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithName:description:valueType:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GPURawCounter{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithName:description:valueType:"), name, description, type_)
	return GPURawCounterFromID(rv)
}

func NewGPURawCounterWithNameDescriptionValueTypeSubEventList(name objectivec.IObject, description objectivec.IObject, type_ uint64, list objectivec.IObject) GPURawCounter {
	instance := getGPURawCounterClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithName:description:valueType:subEventList:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GPURawCounter{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithName:description:valueType:subEventList:"), name, description, type_, list)
	return GPURawCounterFromID(rv)
}

func (g GPURawCounter) InitWithNameDescriptionValueType(name objectivec.IObject, description objectivec.IObject, type_ uint64) GPURawCounter {
	rv := objc.SendIfResponds[GPURawCounter](g.ID, objc.Sel("initWithName:description:valueType:"), name, description, type_)
	return rv
}
func (g GPURawCounter) InitWithNameDescriptionValueTypeSubEventList(name objectivec.IObject, description objectivec.IObject, type_ uint64, list objectivec.IObject) GPURawCounter {
	rv := objc.SendIfResponds[GPURawCounter](g.ID, objc.Sel("initWithName:description:valueType:subEventList:"), name, description, type_, list)
	return rv
}

func (g GPURawCounter) CounterValueType() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("counterValueType"))
	return rv
}
func (g GPURawCounter) Description() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (g GPURawCounter) Name() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("name"))
	return foundation.NSStringFromID(rv).String()
}
func (g GPURawCounter) SubEventList() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("subEventList"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
