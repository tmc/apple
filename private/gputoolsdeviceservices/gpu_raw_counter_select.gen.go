// Code generated from Apple documentation for gputoolsdeviceservices. DO NOT EDIT.

package gputoolsdeviceservices

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GPURawCounterSelect] class.
var (
	_GPURawCounterSelectClass     GPURawCounterSelectClass
	_GPURawCounterSelectClassOnce sync.Once
)

func getGPURawCounterSelectClass() GPURawCounterSelectClass {
	_GPURawCounterSelectClassOnce.Do(func() {
		_GPURawCounterSelectClass = GPURawCounterSelectClass{class: objc.GetClass("GPURawCounterSelect")}
	})
	return _GPURawCounterSelectClass
}

// GetGPURawCounterSelectClass returns the class object for GPURawCounterSelect.
func GetGPURawCounterSelectClass() GPURawCounterSelectClass {
	return getGPURawCounterSelectClass()
}

type GPURawCounterSelectClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GPURawCounterSelectClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GPURawCounterSelectClass) Alloc() GPURawCounterSelect {
	rv := objc.SendIfResponds[GPURawCounterSelect](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GPURawCounterSelect.Name]
//   - [GPURawCounterSelect.Options]
//   - [GPURawCounterSelect.InitWithNameOptions]
type GPURawCounterSelect struct {
	objectivec.Object
}

// GPURawCounterSelectFromID constructs a [GPURawCounterSelect] from an objc.ID.
func GPURawCounterSelectFromID(id objc.ID) GPURawCounterSelect {
	return GPURawCounterSelect{objectivec.Object{ID: id}}
}

// Ensure GPURawCounterSelect implements IGPURawCounterSelect.
var _ IGPURawCounterSelect = GPURawCounterSelect{}

// An interface definition for the [GPURawCounterSelect] class.
//
// # Methods
//
//   - [IGPURawCounterSelect.Name]
//   - [IGPURawCounterSelect.Options]
//   - [IGPURawCounterSelect.InitWithNameOptions]
type IGPURawCounterSelect interface {
	objectivec.IObject

	// Topic: Methods

	Name() string
	Options() foundation.INSDictionary
	InitWithNameOptions(name objectivec.IObject, options objectivec.IObject) GPURawCounterSelect
}

// Init initializes the instance.
func (g GPURawCounterSelect) Init() GPURawCounterSelect {
	rv := objc.SendIfResponds[GPURawCounterSelect](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GPURawCounterSelect) Autorelease() GPURawCounterSelect {
	rv := objc.SendIfResponds[GPURawCounterSelect](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGPURawCounterSelect creates a new GPURawCounterSelect instance.
func NewGPURawCounterSelect() GPURawCounterSelect {
	class := getGPURawCounterSelectClass()
	rv := objc.SendIfResponds[GPURawCounterSelect](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGPURawCounterSelectWithNameOptions(name objectivec.IObject, options objectivec.IObject) GPURawCounterSelect {
	instance := getGPURawCounterSelectClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithName:options:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GPURawCounterSelect{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithName:options:"), name, options)
	return GPURawCounterSelectFromID(rv)
}

func (g GPURawCounterSelect) InitWithNameOptions(name objectivec.IObject, options objectivec.IObject) GPURawCounterSelect {
	rv := objc.SendIfResponds[GPURawCounterSelect](g.ID, objc.Sel("initWithName:options:"), name, options)
	return rv
}

func (_GPURawCounterSelectClass GPURawCounterSelectClass) SelectWithNameOptions(name objectivec.IObject, options objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_GPURawCounterSelectClass.class), objc.Sel("selectWithName:options:"), name, options)
	return objectivec.Object{ID: rv}
}

func (g GPURawCounterSelect) Name() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("name"))
	return foundation.NSStringFromID(rv).String()
}
func (g GPURawCounterSelect) Options() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("options"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
