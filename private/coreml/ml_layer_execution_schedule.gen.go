// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLLayerExecutionSchedule] class.
var (
	_MLLayerExecutionScheduleClass     MLLayerExecutionScheduleClass
	_MLLayerExecutionScheduleClassOnce sync.Once
)

func getMLLayerExecutionScheduleClass() MLLayerExecutionScheduleClass {
	_MLLayerExecutionScheduleClassOnce.Do(func() {
		_MLLayerExecutionScheduleClass = MLLayerExecutionScheduleClass{class: objc.GetClass("MLLayerExecutionSchedule")}
	})
	return _MLLayerExecutionScheduleClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLLayerExecutionScheduleClass returns the class object for MLLayerExecutionSchedule.
func GetMLLayerExecutionScheduleClass() MLLayerExecutionScheduleClass {
	return getMLLayerExecutionScheduleClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLLayerExecutionScheduleClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLLayerExecutionScheduleClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLLayerExecutionScheduleClass) Alloc() MLLayerExecutionSchedule {
	rv := objc.SendIfResponds[MLLayerExecutionSchedule](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLLayerExecutionSchedule.ComputeTimeRatio]
//   - [MLLayerExecutionSchedule.LayerError]
//   - [MLLayerExecutionSchedule.LayerIndex]
//   - [MLLayerExecutionSchedule.LayerName]
//   - [MLLayerExecutionSchedule.LayerTypeName]
//   - [MLLayerExecutionSchedule.PreferredComputeUnit]
//   - [MLLayerExecutionSchedule.SupportMessagesPerComputeUnit]
//   - [MLLayerExecutionSchedule.SupportedComputeUnits]
//   - [MLLayerExecutionSchedule.InitWithComputeUnitsLayerNameLayerErrorLayerTypeNameSupportedComputeUnitsLayerIndex]
//   - [MLLayerExecutionSchedule.InitWithComputeUnitsLayerNameLayerErrorLayerTypeNameSupportedComputeUnitsLayerIndexSupportMessagesComputeTimeRatio]
//   - [MLLayerExecutionSchedule.InitWithLayerError]
type MLLayerExecutionSchedule struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLLayerExecutionScheduleFromID constructs a [MLLayerExecutionSchedule] from an objc.ID.
func MLLayerExecutionScheduleFromID(id objc.ID) MLLayerExecutionSchedule {
	return MLLayerExecutionSchedule{objectivec.Object{ID: id}}
}

// Ensure MLLayerExecutionSchedule implements IMLLayerExecutionSchedule.
var _ IMLLayerExecutionSchedule = MLLayerExecutionSchedule{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLLayerExecutionSchedule] class.
//
// # Methods
//
//   - [IMLLayerExecutionSchedule.ComputeTimeRatio]
//   - [IMLLayerExecutionSchedule.LayerError]
//   - [IMLLayerExecutionSchedule.LayerIndex]
//   - [IMLLayerExecutionSchedule.LayerName]
//   - [IMLLayerExecutionSchedule.LayerTypeName]
//   - [IMLLayerExecutionSchedule.PreferredComputeUnit]
//   - [IMLLayerExecutionSchedule.SupportMessagesPerComputeUnit]
//   - [IMLLayerExecutionSchedule.SupportedComputeUnits]
//   - [IMLLayerExecutionSchedule.InitWithComputeUnitsLayerNameLayerErrorLayerTypeNameSupportedComputeUnitsLayerIndex]
//   - [IMLLayerExecutionSchedule.InitWithComputeUnitsLayerNameLayerErrorLayerTypeNameSupportedComputeUnitsLayerIndexSupportMessagesComputeTimeRatio]
//   - [IMLLayerExecutionSchedule.InitWithLayerError]
type IMLLayerExecutionSchedule interface {
	objectivec.IObject

	// Topic: Methods

	ComputeTimeRatio() float64
	LayerError() int64
	LayerIndex() int64
	LayerName() string
	LayerTypeName() string
	PreferredComputeUnit() uint64
	SupportMessagesPerComputeUnit() foundation.INSDictionary
	SupportedComputeUnits() uint64
	InitWithComputeUnitsLayerNameLayerErrorLayerTypeNameSupportedComputeUnitsLayerIndex(units uint64, name objectivec.IObject, error_ int64, name2 objectivec.IObject, units2 uint64, index int64) MLLayerExecutionSchedule
	InitWithComputeUnitsLayerNameLayerErrorLayerTypeNameSupportedComputeUnitsLayerIndexSupportMessagesComputeTimeRatio(units uint64, name objectivec.IObject, error_ int64, name2 objectivec.IObject, units2 uint64, index int64, messages objectivec.IObject, ratio float64) MLLayerExecutionSchedule
	InitWithLayerError(error_ int64) MLLayerExecutionSchedule
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLLayerExecutionSchedule) Init() MLLayerExecutionSchedule {
	rv := objc.SendIfResponds[MLLayerExecutionSchedule](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLLayerExecutionSchedule) Autorelease() MLLayerExecutionSchedule {
	rv := objc.SendIfResponds[MLLayerExecutionSchedule](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLLayerExecutionSchedule creates a new MLLayerExecutionSchedule instance.
func NewMLLayerExecutionSchedule() MLLayerExecutionSchedule {
	class := getMLLayerExecutionScheduleClass()
	rv := objc.SendIfResponds[MLLayerExecutionSchedule](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLLayerExecutionScheduleWithComputeUnitsLayerNameLayerErrorLayerTypeNameSupportedComputeUnitsLayerIndex(units uint64, name objectivec.IObject, error_ int64, name2 objectivec.IObject, units2 uint64, index int64) MLLayerExecutionSchedule {
	instance := getMLLayerExecutionScheduleClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithComputeUnits:layerName:layerError:layerTypeName:supportedComputeUnits:layerIndex:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLLayerExecutionSchedule{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithComputeUnits:layerName:layerError:layerTypeName:supportedComputeUnits:layerIndex:"), units, name, error_, name2, units2, index)
	return MLLayerExecutionScheduleFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLLayerExecutionScheduleWithComputeUnitsLayerNameLayerErrorLayerTypeNameSupportedComputeUnitsLayerIndexSupportMessagesComputeTimeRatio(units uint64, name objectivec.IObject, error_ int64, name2 objectivec.IObject, units2 uint64, index int64, messages objectivec.IObject, ratio float64) MLLayerExecutionSchedule {
	instance := getMLLayerExecutionScheduleClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithComputeUnits:layerName:layerError:layerTypeName:supportedComputeUnits:layerIndex:supportMessages:computeTimeRatio:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLLayerExecutionSchedule{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithComputeUnits:layerName:layerError:layerTypeName:supportedComputeUnits:layerIndex:supportMessages:computeTimeRatio:"), units, name, error_, name2, units2, index, messages, ratio)
	return MLLayerExecutionScheduleFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLLayerExecutionScheduleWithLayerError(error_ int64) MLLayerExecutionSchedule {
	instance := getMLLayerExecutionScheduleClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithLayerError:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLLayerExecutionSchedule{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithLayerError:"), error_)
	return MLLayerExecutionScheduleFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLLayerExecutionSchedule) InitWithComputeUnitsLayerNameLayerErrorLayerTypeNameSupportedComputeUnitsLayerIndex(units uint64, name objectivec.IObject, error_ int64, name2 objectivec.IObject, units2 uint64, index int64) MLLayerExecutionSchedule {
	rv := objc.SendIfResponds[MLLayerExecutionSchedule](m.ID, objc.Sel("initWithComputeUnits:layerName:layerError:layerTypeName:supportedComputeUnits:layerIndex:"), units, name, error_, name2, units2, index)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLLayerExecutionSchedule) InitWithComputeUnitsLayerNameLayerErrorLayerTypeNameSupportedComputeUnitsLayerIndexSupportMessagesComputeTimeRatio(units uint64, name objectivec.IObject, error_ int64, name2 objectivec.IObject, units2 uint64, index int64, messages objectivec.IObject, ratio float64) MLLayerExecutionSchedule {
	rv := objc.SendIfResponds[MLLayerExecutionSchedule](m.ID, objc.Sel("initWithComputeUnits:layerName:layerError:layerTypeName:supportedComputeUnits:layerIndex:supportMessages:computeTimeRatio:"), units, name, error_, name2, units2, index, messages, ratio)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLLayerExecutionSchedule) InitWithLayerError(error_ int64) MLLayerExecutionSchedule {
	rv := objc.SendIfResponds[MLLayerExecutionSchedule](m.ID, objc.Sel("initWithLayerError:"), error_)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLLayerExecutionSchedule) ComputeTimeRatio() float64 {
	rv := objc.SendIfResponds[float64](m.ID, objc.Sel("computeTimeRatio"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLLayerExecutionSchedule) LayerError() int64 {
	rv := objc.SendIfResponds[int64](m.ID, objc.Sel("layerError"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLLayerExecutionSchedule) LayerIndex() int64 {
	rv := objc.SendIfResponds[int64](m.ID, objc.Sel("layerIndex"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLLayerExecutionSchedule) LayerName() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("layerName"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLLayerExecutionSchedule) LayerTypeName() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("layerTypeName"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLLayerExecutionSchedule) PreferredComputeUnit() uint64 {
	rv := objc.SendIfResponds[uint64](m.ID, objc.Sel("preferredComputeUnit"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLLayerExecutionSchedule) SupportMessagesPerComputeUnit() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("supportMessagesPerComputeUnit"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLLayerExecutionSchedule) SupportedComputeUnits() uint64 {
	rv := objc.SendIfResponds[uint64](m.ID, objc.Sel("supportedComputeUnits"))
	return rv
}
