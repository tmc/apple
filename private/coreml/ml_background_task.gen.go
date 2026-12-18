// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLBackgroundTask] class.
var (
	_MLBackgroundTaskClass     MLBackgroundTaskClass
	_MLBackgroundTaskClassOnce sync.Once
)

func getMLBackgroundTaskClass() MLBackgroundTaskClass {
	_MLBackgroundTaskClassOnce.Do(func() {
		_MLBackgroundTaskClass = MLBackgroundTaskClass{class: objc.GetClass("MLBackgroundTask")}
	})
	return _MLBackgroundTaskClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLBackgroundTaskClass returns the class object for MLBackgroundTask.
func GetMLBackgroundTaskClass() MLBackgroundTaskClass {
	return getMLBackgroundTaskClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLBackgroundTaskClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLBackgroundTaskClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLBackgroundTaskClass) Alloc() MLBackgroundTask {
	rv := objc.SendIfResponds[MLBackgroundTask](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLBackgroundTask.ActivityForScheduling]
//   - [MLBackgroundTask.EncodeWithCoder]
//   - [MLBackgroundTask.TaskIdentifier]
//   - [MLBackgroundTask.SetTaskIdentifier]
//   - [MLBackgroundTask.InitWithCoder]
type MLBackgroundTask struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLBackgroundTaskFromID constructs a [MLBackgroundTask] from an objc.ID.
func MLBackgroundTaskFromID(id objc.ID) MLBackgroundTask {
	return MLBackgroundTask{objectivec.Object{ID: id}}
}

// Ensure MLBackgroundTask implements IMLBackgroundTask.
var _ IMLBackgroundTask = MLBackgroundTask{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLBackgroundTask] class.
//
// # Methods
//
//   - [IMLBackgroundTask.ActivityForScheduling]
//   - [IMLBackgroundTask.EncodeWithCoder]
//   - [IMLBackgroundTask.TaskIdentifier]
//   - [IMLBackgroundTask.SetTaskIdentifier]
//   - [IMLBackgroundTask.InitWithCoder]
type IMLBackgroundTask interface {
	objectivec.IObject

	// Topic: Methods

	ActivityForScheduling() objectivec.IObject
	EncodeWithCoder(coder foundation.INSCoder)
	TaskIdentifier() string
	SetTaskIdentifier(value string)
	InitWithCoder(coder foundation.INSCoder) MLBackgroundTask
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLBackgroundTask) Init() MLBackgroundTask {
	rv := objc.SendIfResponds[MLBackgroundTask](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLBackgroundTask) Autorelease() MLBackgroundTask {
	rv := objc.SendIfResponds[MLBackgroundTask](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLBackgroundTask creates a new MLBackgroundTask instance.
func NewMLBackgroundTask() MLBackgroundTask {
	class := getMLBackgroundTaskClass()
	rv := objc.SendIfResponds[MLBackgroundTask](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLBackgroundTaskWithCoder(coder objectivec.IObject) MLBackgroundTask {
	instance := getMLBackgroundTaskClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLBackgroundTask{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return MLBackgroundTaskFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLBackgroundTask) ActivityForScheduling() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("activityForScheduling"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLBackgroundTask) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("encodeWithCoder:"), coder)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLBackgroundTask) InitWithCoder(coder foundation.INSCoder) MLBackgroundTask {
	rv := objc.SendIfResponds[MLBackgroundTask](m.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLBackgroundTaskClass MLBackgroundTaskClass) CancelAllTasks() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_MLBackgroundTaskClass.class), objc.Sel("cancelAllTasks"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLBackgroundTaskClass MLBackgroundTaskClass) CancelTaskWithIdentifier(identifier objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_MLBackgroundTaskClass.class), objc.Sel("cancelTaskWithIdentifier:"), identifier)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLBackgroundTaskClass MLBackgroundTaskClass) ScheduleTask(task objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_MLBackgroundTaskClass.class), objc.Sel("scheduleTask:"), task)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLBackgroundTaskClass MLBackgroundTaskClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_MLBackgroundTaskClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLBackgroundTaskClass MLBackgroundTaskClass) TaskIsScheduledWithIdentifier(identifier objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_MLBackgroundTaskClass.class), objc.Sel("taskIsScheduledWithIdentifier:"), identifier)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLBackgroundTask) TaskIdentifier() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("taskIdentifier"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLBackgroundTask) SetTaskIdentifier(value string) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setTaskIdentifier:"), objc.String(value))
}
