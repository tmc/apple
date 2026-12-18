// Code generated from Apple documentation for gputoolsreplay. DO NOT EDIT.

package gputoolsreplay

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTPerfStatsHelper] class.
var (
	_GTPerfStatsHelperClass     GTPerfStatsHelperClass
	_GTPerfStatsHelperClassOnce sync.Once
)

func getGTPerfStatsHelperClass() GTPerfStatsHelperClass {
	_GTPerfStatsHelperClassOnce.Do(func() {
		_GTPerfStatsHelperClass = GTPerfStatsHelperClass{class: objc.GetClass("GTPerfStatsHelper")}
	})
	return _GTPerfStatsHelperClass
}

// GetGTPerfStatsHelperClass returns the class object for GTPerfStatsHelper.
func GetGTPerfStatsHelperClass() GTPerfStatsHelperClass {
	return getGTPerfStatsHelperClass()
}

type GTPerfStatsHelperClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTPerfStatsHelperClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTPerfStatsHelperClass) Alloc() GTPerfStatsHelper {
	rv := objc.SendIfResponds[GTPerfStatsHelper](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTPerfStatsHelper._collectOperatingPoints]
//   - [GTPerfStatsHelper._frequenciesForStateNameForReg]
//   - [GTPerfStatsHelper.ExportStats]
//   - [GTPerfStatsHelper.GatherStats]
//   - [GTPerfStatsHelper.Reset]
//   - [GTPerfStatsHelper.Setup]
//   - [GTPerfStatsHelper.StartCollectingPerfStatsAtIntervalAndPeriodicSamplesAtInterval]
//   - [GTPerfStatsHelper.StopCollectingStats]
//   - [GTPerfStatsHelper.InitWithConfigurationVariables]
//   - [GTPerfStatsHelper.InitWithOutputPath]
type GTPerfStatsHelper struct {
	objectivec.Object
}

// GTPerfStatsHelperFromID constructs a [GTPerfStatsHelper] from an objc.ID.
func GTPerfStatsHelperFromID(id objc.ID) GTPerfStatsHelper {
	return GTPerfStatsHelper{objectivec.Object{ID: id}}
}

// Ensure GTPerfStatsHelper implements IGTPerfStatsHelper.
var _ IGTPerfStatsHelper = GTPerfStatsHelper{}

// An interface definition for the [GTPerfStatsHelper] class.
//
// # Methods
//
//   - [IGTPerfStatsHelper._collectOperatingPoints]
//   - [IGTPerfStatsHelper._frequenciesForStateNameForReg]
//   - [IGTPerfStatsHelper.ExportStats]
//   - [IGTPerfStatsHelper.GatherStats]
//   - [IGTPerfStatsHelper.Reset]
//   - [IGTPerfStatsHelper.Setup]
//   - [IGTPerfStatsHelper.StartCollectingPerfStatsAtIntervalAndPeriodicSamplesAtInterval]
//   - [IGTPerfStatsHelper.StopCollectingStats]
//   - [IGTPerfStatsHelper.InitWithConfigurationVariables]
//   - [IGTPerfStatsHelper.InitWithOutputPath]
type IGTPerfStatsHelper interface {
	objectivec.IObject

	// Topic: Methods

	_collectOperatingPoints() bool
	_frequenciesForStateNameForReg(name string, reg uint32) objectivec.IObject
	ExportStats() objectivec.IObject
	GatherStats()
	Reset()
	Setup()
	StartCollectingPerfStatsAtIntervalAndPeriodicSamplesAtInterval(interval uint64, interval2 uint64)
	StopCollectingStats()
	InitWithConfigurationVariables(variables objectivec.IObject) GTPerfStatsHelper
	InitWithOutputPath(path objectivec.IObject) GTPerfStatsHelper
}

// Init initializes the instance.
func (g GTPerfStatsHelper) Init() GTPerfStatsHelper {
	rv := objc.SendIfResponds[GTPerfStatsHelper](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTPerfStatsHelper) Autorelease() GTPerfStatsHelper {
	rv := objc.SendIfResponds[GTPerfStatsHelper](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTPerfStatsHelper creates a new GTPerfStatsHelper instance.
func NewGTPerfStatsHelper() GTPerfStatsHelper {
	class := getGTPerfStatsHelperClass()
	rv := objc.SendIfResponds[GTPerfStatsHelper](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTPerfStatsHelperWithConfigurationVariables(variables objectivec.IObject) GTPerfStatsHelper {
	instance := getGTPerfStatsHelperClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithConfigurationVariables:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTPerfStatsHelper{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithConfigurationVariables:"), variables)
	return GTPerfStatsHelperFromID(rv)
}

func NewGTPerfStatsHelperWithOutputPath(path objectivec.IObject) GTPerfStatsHelper {
	instance := getGTPerfStatsHelperClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithOutputPath:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTPerfStatsHelper{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithOutputPath:"), path)
	return GTPerfStatsHelperFromID(rv)
}

func (g GTPerfStatsHelper) _collectOperatingPoints() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("_collectOperatingPoints"))
	return rv
}

// CollectOperatingPoints is an exported wrapper for the private method _collectOperatingPoints.
func (g GTPerfStatsHelper) CollectOperatingPoints() (bool, error) {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_collectOperatingPoints")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_collectOperatingPoints"}
		return false, err
	}
	return g._collectOperatingPoints(), nil
}

// CanCollectOperatingPoints reports whether the receiver responds to the private selector _collectOperatingPoints.
func (g GTPerfStatsHelper) CanCollectOperatingPoints() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_collectOperatingPoints"))
}
func (g GTPerfStatsHelper) _frequenciesForStateNameForReg(name string, reg uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("_frequenciesForStateName:forReg:"), unsafe.Pointer(unsafe.StringData(name+"\x00")), reg)
	return objectivec.Object{ID: rv}
}

// FrequenciesForStateNameForReg is an exported wrapper for the private method _frequenciesForStateNameForReg.
func (g GTPerfStatsHelper) FrequenciesForStateNameForReg(name string, reg uint32) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_frequenciesForStateName:forReg:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_frequenciesForStateName:forReg:"}
		return nil, err
	}
	return g._frequenciesForStateNameForReg(name, reg), nil
}

// CanFrequenciesForStateNameForReg reports whether the receiver responds to the private selector _frequenciesForStateName:forReg:.
func (g GTPerfStatsHelper) CanFrequenciesForStateNameForReg() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_frequenciesForStateName:forReg:"))
}
func (g GTPerfStatsHelper) ExportStats() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("exportStats"))
	return objectivec.Object{ID: rv}
}
func (g GTPerfStatsHelper) GatherStats() {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("gatherStats"))
}
func (g GTPerfStatsHelper) Reset() {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("reset"))
}
func (g GTPerfStatsHelper) Setup() {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setup"))
}
func (g GTPerfStatsHelper) StartCollectingPerfStatsAtIntervalAndPeriodicSamplesAtInterval(interval uint64, interval2 uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("startCollectingPerfStatsAtInterval:andPeriodicSamplesAtInterval:"), interval, interval2)
}
func (g GTPerfStatsHelper) StopCollectingStats() {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("stopCollectingStats"))
}
func (g GTPerfStatsHelper) InitWithConfigurationVariables(variables objectivec.IObject) GTPerfStatsHelper {
	rv := objc.SendIfResponds[GTPerfStatsHelper](g.ID, objc.Sel("initWithConfigurationVariables:"), variables)
	return rv
}
func (g GTPerfStatsHelper) InitWithOutputPath(path objectivec.IObject) GTPerfStatsHelper {
	rv := objc.SendIfResponds[GTPerfStatsHelper](g.ID, objc.Sel("initWithOutputPath:"), path)
	return rv
}
