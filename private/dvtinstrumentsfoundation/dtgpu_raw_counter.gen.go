// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTGPURawCounter] class.
var (
	_DTGPURawCounterClass     DTGPURawCounterClass
	_DTGPURawCounterClassOnce sync.Once
)

func getDTGPURawCounterClass() DTGPURawCounterClass {
	_DTGPURawCounterClassOnce.Do(func() {
		_DTGPURawCounterClass = DTGPURawCounterClass{class: objc.GetClass("DTGPURawCounter")}
	})
	return _DTGPURawCounterClass
}

// GetDTGPURawCounterClass returns the class object for DTGPURawCounter.
func GetDTGPURawCounterClass() DTGPURawCounterClass {
	return getDTGPURawCounterClass()
}

type DTGPURawCounterClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTGPURawCounterClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTGPURawCounterClass) Alloc() DTGPURawCounter {
	rv := objc.SendIfResponds[DTGPURawCounter](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DTGPURawCounter.Name]
//   - [DTGPURawCounter.SetName]
//   - [DTGPURawCounter.InitWithName]
type DTGPURawCounter struct {
	objectivec.Object
}

// DTGPURawCounterFromID constructs a [DTGPURawCounter] from an objc.ID.
func DTGPURawCounterFromID(id objc.ID) DTGPURawCounter {
	return DTGPURawCounter{objectivec.Object{ID: id}}
}

// Ensure DTGPURawCounter implements IDTGPURawCounter.
var _ IDTGPURawCounter = DTGPURawCounter{}

// An interface definition for the [DTGPURawCounter] class.
//
// # Methods
//
//   - [IDTGPURawCounter.Name]
//   - [IDTGPURawCounter.SetName]
//   - [IDTGPURawCounter.InitWithName]
type IDTGPURawCounter interface {
	objectivec.IObject

	// Topic: Methods

	Name() string
	SetName(value string)
	InitWithName(name objectivec.IObject) DTGPURawCounter
}

// Init initializes the instance.
func (d DTGPURawCounter) Init() DTGPURawCounter {
	rv := objc.SendIfResponds[DTGPURawCounter](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTGPURawCounter) Autorelease() DTGPURawCounter {
	rv := objc.SendIfResponds[DTGPURawCounter](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTGPURawCounter creates a new DTGPURawCounter instance.
func NewDTGPURawCounter() DTGPURawCounter {
	class := getDTGPURawCounterClass()
	rv := objc.SendIfResponds[DTGPURawCounter](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDTGPURawCounterWithName(name objectivec.IObject) DTGPURawCounter {
	instance := getDTGPURawCounterClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithName:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DTGPURawCounter{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithName:"), name)
	return DTGPURawCounterFromID(rv)
}

func (d DTGPURawCounter) InitWithName(name objectivec.IObject) DTGPURawCounter {
	rv := objc.SendIfResponds[DTGPURawCounter](d.ID, objc.Sel("initWithName:"), name)
	return rv
}

func (d DTGPURawCounter) Name() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("name"))
	return foundation.NSStringFromID(rv).String()
}
func (d DTGPURawCounter) SetName(value string) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setName:"), objc.String(value))
}
