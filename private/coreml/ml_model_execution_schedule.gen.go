// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLModelExecutionSchedule] class.
var (
	_MLModelExecutionScheduleClass     MLModelExecutionScheduleClass
	_MLModelExecutionScheduleClassOnce sync.Once
)

func getMLModelExecutionScheduleClass() MLModelExecutionScheduleClass {
	_MLModelExecutionScheduleClassOnce.Do(func() {
		_MLModelExecutionScheduleClass = MLModelExecutionScheduleClass{class: objc.GetClass("MLModelExecutionSchedule")}
	})
	return _MLModelExecutionScheduleClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLModelExecutionScheduleClass returns the class object for MLModelExecutionSchedule.
func GetMLModelExecutionScheduleClass() MLModelExecutionScheduleClass {
	return getMLModelExecutionScheduleClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLModelExecutionScheduleClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLModelExecutionScheduleClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLModelExecutionScheduleClass) Alloc() MLModelExecutionSchedule {
	rv := objc.SendIfResponds[MLModelExecutionSchedule](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLModelExecutionSchedule.ModelExecutionSchedule]
//   - [MLModelExecutionSchedule.SetModelExecutionSchedule]
//   - [MLModelExecutionSchedule.ModelExecutionScheduleByModelStructurePath]
//   - [MLModelExecutionSchedule.SetModelExecutionScheduleByModelStructurePath]
type MLModelExecutionSchedule struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLModelExecutionScheduleFromID constructs a [MLModelExecutionSchedule] from an objc.ID.
func MLModelExecutionScheduleFromID(id objc.ID) MLModelExecutionSchedule {
	return MLModelExecutionSchedule{objectivec.Object{ID: id}}
}

// Ensure MLModelExecutionSchedule implements IMLModelExecutionSchedule.
var _ IMLModelExecutionSchedule = MLModelExecutionSchedule{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLModelExecutionSchedule] class.
//
// # Methods
//
//   - [IMLModelExecutionSchedule.ModelExecutionSchedule]
//   - [IMLModelExecutionSchedule.SetModelExecutionSchedule]
//   - [IMLModelExecutionSchedule.ModelExecutionScheduleByModelStructurePath]
//   - [IMLModelExecutionSchedule.SetModelExecutionScheduleByModelStructurePath]
type IMLModelExecutionSchedule interface {
	objectivec.IObject

	// Topic: Methods

	ModelExecutionSchedule() foundation.INSDictionary
	SetModelExecutionSchedule(value foundation.INSDictionary)
	ModelExecutionScheduleByModelStructurePath() foundation.INSDictionary
	SetModelExecutionScheduleByModelStructurePath(value foundation.INSDictionary)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLModelExecutionSchedule) Init() MLModelExecutionSchedule {
	rv := objc.SendIfResponds[MLModelExecutionSchedule](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLModelExecutionSchedule) Autorelease() MLModelExecutionSchedule {
	rv := objc.SendIfResponds[MLModelExecutionSchedule](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLModelExecutionSchedule creates a new MLModelExecutionSchedule instance.
func NewMLModelExecutionSchedule() MLModelExecutionSchedule {
	class := getMLModelExecutionScheduleClass()
	rv := objc.SendIfResponds[MLModelExecutionSchedule](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelExecutionSchedule) ModelExecutionSchedule() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("modelExecutionSchedule"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelExecutionSchedule) SetModelExecutionSchedule(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setModelExecutionSchedule:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelExecutionSchedule) ModelExecutionScheduleByModelStructurePath() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("modelExecutionScheduleByModelStructurePath"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelExecutionSchedule) SetModelExecutionScheduleByModelStructurePath(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setModelExecutionScheduleByModelStructurePath:"), value)
}
