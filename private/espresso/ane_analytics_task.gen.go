// Code generated from Apple documentation for espresso. DO NOT EDIT.

package espresso

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [ANEAnalyticsTask] class.
var (
	_ANEAnalyticsTaskClass     ANEAnalyticsTaskClass
	_ANEAnalyticsTaskClassOnce sync.Once
)

func getANEAnalyticsTaskClass() ANEAnalyticsTaskClass {
	_ANEAnalyticsTaskClassOnce.Do(func() {
		_ANEAnalyticsTaskClass = ANEAnalyticsTaskClass{class: objc.GetClass("_ANEAnalyticsTask")}
	})
	return _ANEAnalyticsTaskClass
}

// GetANEAnalyticsTaskClass returns the class object for _ANEAnalyticsTask.
func GetANEAnalyticsTaskClass() ANEAnalyticsTaskClass {
	return getANEAnalyticsTaskClass()
}

type ANEAnalyticsTaskClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (ac ANEAnalyticsTaskClass) Class() objc.Class {
	return ac.class
}

// Alloc allocates memory for a new instance of the class.
func (ac ANEAnalyticsTaskClass) Alloc() ANEAnalyticsTask {
	rv := objc.SendIfResponds[ANEAnalyticsTask](objc.ID(ac.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [ANEAnalyticsTask.Metrics]
//   - [ANEAnalyticsTask.Serialize]
//   - [ANEAnalyticsTask.InitWithMetrics]
type ANEAnalyticsTask struct {
	objectivec.Object
}

// ANEAnalyticsTaskFromID constructs a [ANEAnalyticsTask] from an objc.ID.
func ANEAnalyticsTaskFromID(id objc.ID) ANEAnalyticsTask {
	return ANEAnalyticsTask{objectivec.Object{ID: id}}
}

// Ensure ANEAnalyticsTask implements IANEAnalyticsTask.
var _ IANEAnalyticsTask = ANEAnalyticsTask{}

// An interface definition for the [ANEAnalyticsTask] class.
//
// # Methods
//
//   - [IANEAnalyticsTask.Metrics]
//   - [IANEAnalyticsTask.Serialize]
//   - [IANEAnalyticsTask.InitWithMetrics]
type IANEAnalyticsTask interface {
	objectivec.IObject

	// Topic: Methods

	Metrics() foundation.INSDictionary
	Serialize() objectivec.IObject
	InitWithMetrics(metrics objectivec.IObject) ANEAnalyticsTask
}

// Init initializes the instance.
func (a ANEAnalyticsTask) Init() ANEAnalyticsTask {
	rv := objc.SendIfResponds[ANEAnalyticsTask](a.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (a ANEAnalyticsTask) Autorelease() ANEAnalyticsTask {
	rv := objc.SendIfResponds[ANEAnalyticsTask](a.ID, objc.Sel("autorelease"))
	return rv
}

// NewANEAnalyticsTask creates a new ANEAnalyticsTask instance.
func NewANEAnalyticsTask() ANEAnalyticsTask {
	class := getANEAnalyticsTaskClass()
	rv := objc.SendIfResponds[ANEAnalyticsTask](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewANEAnalyticsTaskWithMetrics(metrics objectivec.IObject) ANEAnalyticsTask {
	instance := getANEAnalyticsTaskClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithMetrics:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return ANEAnalyticsTask{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithMetrics:"), metrics)
	return ANEAnalyticsTaskFromID(rv)
}

func (a ANEAnalyticsTask) Serialize() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](a.ID, objc.Sel("serialize"))
	return objectivec.Object{ID: rv}
}
func (a ANEAnalyticsTask) InitWithMetrics(metrics objectivec.IObject) ANEAnalyticsTask {
	rv := objc.SendIfResponds[ANEAnalyticsTask](a.ID, objc.Sel("initWithMetrics:"), metrics)
	return rv
}

func (_ANEAnalyticsTaskClass ANEAnalyticsTaskClass) ObjectWithMetrics(metrics objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_ANEAnalyticsTaskClass.class), objc.Sel("objectWithMetrics:"), metrics)
	return objectivec.Object{ID: rv}
}

func (a ANEAnalyticsTask) Metrics() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](a.ID, objc.Sel("metrics"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
