// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"

	publicapi "github.com/tmc/apple/coreml"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLBackgroundPredictionTask] class.
var (
	_MLBackgroundPredictionTaskClass     MLBackgroundPredictionTaskClass
	_MLBackgroundPredictionTaskClassOnce sync.Once
)

func getMLBackgroundPredictionTaskClass() MLBackgroundPredictionTaskClass {
	_MLBackgroundPredictionTaskClassOnce.Do(func() {
		_MLBackgroundPredictionTaskClass = MLBackgroundPredictionTaskClass{class: objc.GetClass("MLBackgroundPredictionTask")}
	})
	return _MLBackgroundPredictionTaskClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLBackgroundPredictionTaskClass returns the class object for MLBackgroundPredictionTask.
func GetMLBackgroundPredictionTaskClass() MLBackgroundPredictionTaskClass {
	return getMLBackgroundPredictionTaskClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLBackgroundPredictionTaskClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLBackgroundPredictionTaskClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLBackgroundPredictionTaskClass) Alloc() MLBackgroundPredictionTask {
	rv := objc.SendIfResponds[MLBackgroundPredictionTask](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLBackgroundPredictionTask.ModelConfiguration]
//   - [MLBackgroundPredictionTask.SetModelConfiguration]
//   - [MLBackgroundPredictionTask.ModelURL]
//   - [MLBackgroundPredictionTask.SetModelURL]
//   - [MLBackgroundPredictionTask.PredictionOptions]
//   - [MLBackgroundPredictionTask.SetPredictionOptions]
type MLBackgroundPredictionTask struct {
	MLBackgroundTask
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLBackgroundPredictionTaskFromID constructs a [MLBackgroundPredictionTask] from an objc.ID.
func MLBackgroundPredictionTaskFromID(id objc.ID) MLBackgroundPredictionTask {
	return MLBackgroundPredictionTask{MLBackgroundTask: MLBackgroundTaskFromID(id)}
}

// Ensure MLBackgroundPredictionTask implements IMLBackgroundPredictionTask.
var _ IMLBackgroundPredictionTask = MLBackgroundPredictionTask{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLBackgroundPredictionTask] class.
//
// # Methods
//
//   - [IMLBackgroundPredictionTask.ModelConfiguration]
//   - [IMLBackgroundPredictionTask.SetModelConfiguration]
//   - [IMLBackgroundPredictionTask.ModelURL]
//   - [IMLBackgroundPredictionTask.SetModelURL]
//   - [IMLBackgroundPredictionTask.PredictionOptions]
//   - [IMLBackgroundPredictionTask.SetPredictionOptions]
type IMLBackgroundPredictionTask interface {
	IMLBackgroundTask

	// Topic: Methods

	ModelConfiguration() publicapi.IMLModelConfiguration
	SetModelConfiguration(value publicapi.IMLModelConfiguration)
	ModelURL() foundation.NSURL
	SetModelURL(value foundation.NSURL)
	PredictionOptions() publicapi.IMLPredictionOptions
	SetPredictionOptions(value publicapi.IMLPredictionOptions)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLBackgroundPredictionTask) Init() MLBackgroundPredictionTask {
	rv := objc.SendIfResponds[MLBackgroundPredictionTask](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLBackgroundPredictionTask) Autorelease() MLBackgroundPredictionTask {
	rv := objc.SendIfResponds[MLBackgroundPredictionTask](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLBackgroundPredictionTask creates a new MLBackgroundPredictionTask instance.
func NewMLBackgroundPredictionTask() MLBackgroundPredictionTask {
	class := getMLBackgroundPredictionTaskClass()
	rv := objc.SendIfResponds[MLBackgroundPredictionTask](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLBackgroundPredictionTaskWithCoder(coder objectivec.IObject) MLBackgroundPredictionTask {
	instance := getMLBackgroundPredictionTaskClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLBackgroundPredictionTask{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return MLBackgroundPredictionTaskFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLBackgroundPredictionTaskClass MLBackgroundPredictionTaskClass) TaskRunnerClass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](objc.ID(_MLBackgroundPredictionTaskClass.class), objc.Sel("taskRunnerClass"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLBackgroundPredictionTask) ModelConfiguration() publicapi.IMLModelConfiguration {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("modelConfiguration"))
	return publicapi.MLModelConfigurationFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLBackgroundPredictionTask) SetModelConfiguration(value publicapi.IMLModelConfiguration) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setModelConfiguration:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLBackgroundPredictionTask) ModelURL() foundation.NSURL {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("modelURL"))
	return foundation.NSURLFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLBackgroundPredictionTask) SetModelURL(value foundation.NSURL) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setModelURL:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLBackgroundPredictionTask) PredictionOptions() publicapi.IMLPredictionOptions {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("predictionOptions"))
	return publicapi.MLPredictionOptionsFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLBackgroundPredictionTask) SetPredictionOptions(value publicapi.IMLPredictionOptions) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setPredictionOptions:"), value)
}
