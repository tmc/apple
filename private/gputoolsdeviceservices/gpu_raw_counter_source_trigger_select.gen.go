// Code generated from Apple documentation for gputoolsdeviceservices. DO NOT EDIT.

package gputoolsdeviceservices

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GPURawCounterSourceTriggerSelect] class.
var (
	_GPURawCounterSourceTriggerSelectClass     GPURawCounterSourceTriggerSelectClass
	_GPURawCounterSourceTriggerSelectClassOnce sync.Once
)

func getGPURawCounterSourceTriggerSelectClass() GPURawCounterSourceTriggerSelectClass {
	_GPURawCounterSourceTriggerSelectClassOnce.Do(func() {
		_GPURawCounterSourceTriggerSelectClass = GPURawCounterSourceTriggerSelectClass{class: objc.GetClass("GPURawCounterSourceTriggerSelect")}
	})
	return _GPURawCounterSourceTriggerSelectClass
}

// GetGPURawCounterSourceTriggerSelectClass returns the class object for GPURawCounterSourceTriggerSelect.
func GetGPURawCounterSourceTriggerSelectClass() GPURawCounterSourceTriggerSelectClass {
	return getGPURawCounterSourceTriggerSelectClass()
}

type GPURawCounterSourceTriggerSelectClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GPURawCounterSourceTriggerSelectClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GPURawCounterSourceTriggerSelectClass) Alloc() GPURawCounterSourceTriggerSelect {
	rv := objc.SendIfResponds[GPURawCounterSourceTriggerSelect](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GPURawCounterSourceTriggerSelect.Name]
//   - [GPURawCounterSourceTriggerSelect.Options]
//   - [GPURawCounterSourceTriggerSelect.InitWithNameOptions]
type GPURawCounterSourceTriggerSelect struct {
	objectivec.Object
}

// GPURawCounterSourceTriggerSelectFromID constructs a [GPURawCounterSourceTriggerSelect] from an objc.ID.
func GPURawCounterSourceTriggerSelectFromID(id objc.ID) GPURawCounterSourceTriggerSelect {
	return GPURawCounterSourceTriggerSelect{objectivec.Object{ID: id}}
}

// Ensure GPURawCounterSourceTriggerSelect implements IGPURawCounterSourceTriggerSelect.
var _ IGPURawCounterSourceTriggerSelect = GPURawCounterSourceTriggerSelect{}

// An interface definition for the [GPURawCounterSourceTriggerSelect] class.
//
// # Methods
//
//   - [IGPURawCounterSourceTriggerSelect.Name]
//   - [IGPURawCounterSourceTriggerSelect.Options]
//   - [IGPURawCounterSourceTriggerSelect.InitWithNameOptions]
type IGPURawCounterSourceTriggerSelect interface {
	objectivec.IObject

	// Topic: Methods

	Name() string
	Options() foundation.INSDictionary
	InitWithNameOptions(name objectivec.IObject, options objectivec.IObject) GPURawCounterSourceTriggerSelect
}

// Init initializes the instance.
func (g GPURawCounterSourceTriggerSelect) Init() GPURawCounterSourceTriggerSelect {
	rv := objc.SendIfResponds[GPURawCounterSourceTriggerSelect](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GPURawCounterSourceTriggerSelect) Autorelease() GPURawCounterSourceTriggerSelect {
	rv := objc.SendIfResponds[GPURawCounterSourceTriggerSelect](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGPURawCounterSourceTriggerSelect creates a new GPURawCounterSourceTriggerSelect instance.
func NewGPURawCounterSourceTriggerSelect() GPURawCounterSourceTriggerSelect {
	class := getGPURawCounterSourceTriggerSelectClass()
	rv := objc.SendIfResponds[GPURawCounterSourceTriggerSelect](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGPURawCounterSourceTriggerSelectWithNameOptions(name objectivec.IObject, options objectivec.IObject) GPURawCounterSourceTriggerSelect {
	instance := getGPURawCounterSourceTriggerSelectClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithName:options:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GPURawCounterSourceTriggerSelect{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithName:options:"), name, options)
	return GPURawCounterSourceTriggerSelectFromID(rv)
}

func (g GPURawCounterSourceTriggerSelect) InitWithNameOptions(name objectivec.IObject, options objectivec.IObject) GPURawCounterSourceTriggerSelect {
	rv := objc.SendIfResponds[GPURawCounterSourceTriggerSelect](g.ID, objc.Sel("initWithName:options:"), name, options)
	return rv
}

func (_GPURawCounterSourceTriggerSelectClass GPURawCounterSourceTriggerSelectClass) SelectWithNameOptions(name objectivec.IObject, options objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_GPURawCounterSourceTriggerSelectClass.class), objc.Sel("selectWithName:options:"), name, options)
	return objectivec.Object{ID: rv}
}

func (g GPURawCounterSourceTriggerSelect) Name() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("name"))
	return foundation.NSStringFromID(rv).String()
}
func (g GPURawCounterSourceTriggerSelect) Options() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("options"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
