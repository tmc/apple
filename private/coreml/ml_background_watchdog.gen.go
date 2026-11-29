// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLBackgroundWatchdog] class.
var (
	_MLBackgroundWatchdogClass     MLBackgroundWatchdogClass
	_MLBackgroundWatchdogClassOnce sync.Once
)

func getMLBackgroundWatchdogClass() MLBackgroundWatchdogClass {
	_MLBackgroundWatchdogClassOnce.Do(func() {
		_MLBackgroundWatchdogClass = MLBackgroundWatchdogClass{class: objc.GetClass("MLBackgroundWatchdog")}
	})
	return _MLBackgroundWatchdogClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLBackgroundWatchdogClass returns the class object for MLBackgroundWatchdog.
func GetMLBackgroundWatchdogClass() MLBackgroundWatchdogClass {
	return getMLBackgroundWatchdogClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLBackgroundWatchdogClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLBackgroundWatchdogClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLBackgroundWatchdogClass) Alloc() MLBackgroundWatchdog {
	rv := objc.SendIfResponds[MLBackgroundWatchdog](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLBackgroundWatchdog.Invalidate]
//   - [MLBackgroundWatchdog.Timer]
//   - [MLBackgroundWatchdog.SetTimer]
type MLBackgroundWatchdog struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLBackgroundWatchdogFromID constructs a [MLBackgroundWatchdog] from an objc.ID.
func MLBackgroundWatchdogFromID(id objc.ID) MLBackgroundWatchdog {
	return MLBackgroundWatchdog{objectivec.Object{ID: id}}
}

// Ensure MLBackgroundWatchdog implements IMLBackgroundWatchdog.
var _ IMLBackgroundWatchdog = MLBackgroundWatchdog{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLBackgroundWatchdog] class.
//
// # Methods
//
//   - [IMLBackgroundWatchdog.Invalidate]
//   - [IMLBackgroundWatchdog.Timer]
//   - [IMLBackgroundWatchdog.SetTimer]
type IMLBackgroundWatchdog interface {
	objectivec.IObject

	// Topic: Methods

	Invalidate()
	Timer() objectivec.Object
	SetTimer(value objectivec.Object)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLBackgroundWatchdog) Init() MLBackgroundWatchdog {
	rv := objc.SendIfResponds[MLBackgroundWatchdog](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLBackgroundWatchdog) Autorelease() MLBackgroundWatchdog {
	rv := objc.SendIfResponds[MLBackgroundWatchdog](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLBackgroundWatchdog creates a new MLBackgroundWatchdog instance.
func NewMLBackgroundWatchdog() MLBackgroundWatchdog {
	class := getMLBackgroundWatchdogClass()
	rv := objc.SendIfResponds[MLBackgroundWatchdog](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLBackgroundWatchdog) Invalidate() {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("invalidate"))
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLBackgroundWatchdogClass MLBackgroundWatchdogClass) WatchdogWithTimeoutLabelQueue(timeout float64, label objectivec.IObject, queue objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLBackgroundWatchdogClass.class), objc.Sel("watchdogWithTimeout:label:queue:"), timeout, label, queue)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLBackgroundWatchdogClass MLBackgroundWatchdogClass) WatchdogWithTimeoutQueue(timeout float64, queue objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLBackgroundWatchdogClass.class), objc.Sel("watchdogWithTimeout:queue:"), timeout, queue)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLBackgroundWatchdog) Timer() objectivec.Object {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("timer"))
	return objectivec.ObjectFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLBackgroundWatchdog) SetTimer(value objectivec.Object) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setTimer:"), value)
}
