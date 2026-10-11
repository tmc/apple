// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [XRBottlenecksAnalysisModeManager] class.
var (
	_XRBottlenecksAnalysisModeManagerClass     XRBottlenecksAnalysisModeManagerClass
	_XRBottlenecksAnalysisModeManagerClassOnce sync.Once
)

func getXRBottlenecksAnalysisModeManagerClass() XRBottlenecksAnalysisModeManagerClass {
	_XRBottlenecksAnalysisModeManagerClassOnce.Do(func() {
		_XRBottlenecksAnalysisModeManagerClass = XRBottlenecksAnalysisModeManagerClass{class: objc.GetClass("XRBottlenecksAnalysisModeManager")}
	})
	return _XRBottlenecksAnalysisModeManagerClass
}

// GetXRBottlenecksAnalysisModeManagerClass returns the class object for XRBottlenecksAnalysisModeManager.
func GetXRBottlenecksAnalysisModeManagerClass() XRBottlenecksAnalysisModeManagerClass {
	return getXRBottlenecksAnalysisModeManagerClass()
}

type XRBottlenecksAnalysisModeManagerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (xc XRBottlenecksAnalysisModeManagerClass) Class() objc.Class {
	return xc.class
}

// Alloc allocates memory for a new instance of the class.
func (xc XRBottlenecksAnalysisModeManagerClass) Alloc() XRBottlenecksAnalysisModeManager {
	rv := objc.SendIfResponds[XRBottlenecksAnalysisModeManager](objc.ID(xc.class), objc.Sel("alloc"))
	return rv
}

type XRBottlenecksAnalysisModeManager struct {
	objectivec.Object
}

// XRBottlenecksAnalysisModeManagerFromID constructs a [XRBottlenecksAnalysisModeManager] from an objc.ID.
func XRBottlenecksAnalysisModeManagerFromID(id objc.ID) XRBottlenecksAnalysisModeManager {
	return XRBottlenecksAnalysisModeManager{objectivec.Object{ID: id}}
}

// Ensure XRBottlenecksAnalysisModeManager implements IXRBottlenecksAnalysisModeManager.
var _ IXRBottlenecksAnalysisModeManager = XRBottlenecksAnalysisModeManager{}

// An interface definition for the [XRBottlenecksAnalysisModeManager] class.
type IXRBottlenecksAnalysisModeManager interface {
	objectivec.IObject
}

// Init initializes the instance.
func (x XRBottlenecksAnalysisModeManager) Init() XRBottlenecksAnalysisModeManager {
	rv := objc.SendIfResponds[XRBottlenecksAnalysisModeManager](x.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (x XRBottlenecksAnalysisModeManager) Autorelease() XRBottlenecksAnalysisModeManager {
	rv := objc.SendIfResponds[XRBottlenecksAnalysisModeManager](x.ID, objc.Sel("autorelease"))
	return rv
}

// NewXRBottlenecksAnalysisModeManager creates a new XRBottlenecksAnalysisModeManager instance.
func NewXRBottlenecksAnalysisModeManager() XRBottlenecksAnalysisModeManager {
	class := getXRBottlenecksAnalysisModeManagerClass()
	rv := objc.SendIfResponds[XRBottlenecksAnalysisModeManager](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (_XRBottlenecksAnalysisModeManagerClass XRBottlenecksAnalysisModeManagerClass) AllAnalysisModes() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_XRBottlenecksAnalysisModeManagerClass.class), objc.Sel("allAnalysisModes"))
	return objectivec.Object{ID: rv}
}
func (_XRBottlenecksAnalysisModeManagerClass XRBottlenecksAnalysisModeManagerClass) ApplyWithConfig(config objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_XRBottlenecksAnalysisModeManagerClass.class), objc.Sel("applyWithConfig:"), config)
	return rv
}
func (_XRBottlenecksAnalysisModeManagerClass XRBottlenecksAnalysisModeManagerClass) ApplyWithConfigActionID(config objectivec.IObject, id uint64) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_XRBottlenecksAnalysisModeManagerClass.class), objc.Sel("applyWithConfig:actionID:"), config, id)
	return rv
}
func (_XRBottlenecksAnalysisModeManagerClass XRBottlenecksAnalysisModeManagerClass) CounterAnalysisWithName(name objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_XRBottlenecksAnalysisModeManagerClass.class), objc.Sel("counterAnalysisWithName:"), name)
	return objectivec.Object{ID: rv}
}
