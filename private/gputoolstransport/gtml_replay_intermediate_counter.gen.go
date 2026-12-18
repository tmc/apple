// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTMLReplayIntermediateCounter] class.
var (
	_GTMLReplayIntermediateCounterClass     GTMLReplayIntermediateCounterClass
	_GTMLReplayIntermediateCounterClassOnce sync.Once
)

func getGTMLReplayIntermediateCounterClass() GTMLReplayIntermediateCounterClass {
	_GTMLReplayIntermediateCounterClassOnce.Do(func() {
		_GTMLReplayIntermediateCounterClass = GTMLReplayIntermediateCounterClass{class: objc.GetClass("GTMLReplayIntermediateCounter")}
	})
	return _GTMLReplayIntermediateCounterClass
}

// GetGTMLReplayIntermediateCounterClass returns the class object for GTMLReplayIntermediateCounter.
func GetGTMLReplayIntermediateCounterClass() GTMLReplayIntermediateCounterClass {
	return getGTMLReplayIntermediateCounterClass()
}

type GTMLReplayIntermediateCounterClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTMLReplayIntermediateCounterClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTMLReplayIntermediateCounterClass) Alloc() GTMLReplayIntermediateCounter {
	rv := objc.SendIfResponds[GTMLReplayIntermediateCounter](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTMLReplayIntermediateCounter.Count]
//   - [GTMLReplayIntermediateCounter.Increment]
type GTMLReplayIntermediateCounter struct {
	objectivec.Object
}

// GTMLReplayIntermediateCounterFromID constructs a [GTMLReplayIntermediateCounter] from an objc.ID.
func GTMLReplayIntermediateCounterFromID(id objc.ID) GTMLReplayIntermediateCounter {
	return GTMLReplayIntermediateCounter{objectivec.Object{ID: id}}
}

// Ensure GTMLReplayIntermediateCounter implements IGTMLReplayIntermediateCounter.
var _ IGTMLReplayIntermediateCounter = GTMLReplayIntermediateCounter{}

// An interface definition for the [GTMLReplayIntermediateCounter] class.
//
// # Methods
//
//   - [IGTMLReplayIntermediateCounter.Count]
//   - [IGTMLReplayIntermediateCounter.Increment]
type IGTMLReplayIntermediateCounter interface {
	objectivec.IObject

	// Topic: Methods

	Count() int64
	Increment()
}

// Init initializes the instance.
func (g GTMLReplayIntermediateCounter) Init() GTMLReplayIntermediateCounter {
	rv := objc.SendIfResponds[GTMLReplayIntermediateCounter](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTMLReplayIntermediateCounter) Autorelease() GTMLReplayIntermediateCounter {
	rv := objc.SendIfResponds[GTMLReplayIntermediateCounter](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTMLReplayIntermediateCounter creates a new GTMLReplayIntermediateCounter instance.
func NewGTMLReplayIntermediateCounter() GTMLReplayIntermediateCounter {
	class := getGTMLReplayIntermediateCounterClass()
	rv := objc.SendIfResponds[GTMLReplayIntermediateCounter](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (g GTMLReplayIntermediateCounter) Count() int64 {
	rv := objc.SendIfResponds[int64](g.ID, objc.Sel("count"))
	return rv
}
func (g GTMLReplayIntermediateCounter) Increment() {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("increment"))
}
