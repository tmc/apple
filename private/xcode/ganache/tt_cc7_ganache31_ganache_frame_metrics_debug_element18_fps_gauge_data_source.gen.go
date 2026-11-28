// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [FPSGaugeDataSource] class.
var (
	_FPSGaugeDataSourceClass     FPSGaugeDataSourceClass
	_FPSGaugeDataSourceClassOnce sync.Once
)

func getFPSGaugeDataSourceClass() FPSGaugeDataSourceClass {
	_FPSGaugeDataSourceClassOnce.Do(func() {
		_FPSGaugeDataSourceClass = FPSGaugeDataSourceClass{class: objc.GetClass("_TtCC7Ganache31GanacheFrameMetricsDebugElement18FPSGaugeDataSource")}
	})
	return _FPSGaugeDataSourceClass
}

// GetFPSGaugeDataSourceClass returns the class object for _TtCC7Ganache31GanacheFrameMetricsDebugElement18FPSGaugeDataSource.
func GetFPSGaugeDataSourceClass() FPSGaugeDataSourceClass {
	return getFPSGaugeDataSourceClass()
}

type FPSGaugeDataSourceClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (fc FPSGaugeDataSourceClass) Class() objc.Class {
	return fc.class
}

// Alloc allocates memory for a new instance of the class.
func (fc FPSGaugeDataSourceClass) Alloc() FPSGaugeDataSource {
	rv := objc.SendIfResponds[FPSGaugeDataSource](objc.ID(fc.class), objc.Sel("alloc"))
	return rv
}

type FPSGaugeDataSource struct {
	objectivec.Object
}

// FPSGaugeDataSourceFromID constructs a [FPSGaugeDataSource] from an objc.ID.
func FPSGaugeDataSourceFromID(id objc.ID) FPSGaugeDataSource {
	return FPSGaugeDataSource{objectivec.Object{ID: id}}
}

// Ensure FPSGaugeDataSource implements IFPSGaugeDataSource.
var _ IFPSGaugeDataSource = FPSGaugeDataSource{}

// An interface definition for the [FPSGaugeDataSource] class.
type IFPSGaugeDataSource interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (f FPSGaugeDataSource) Autorelease() FPSGaugeDataSource {
	rv := objc.SendIfResponds[FPSGaugeDataSource](f.ID, objc.Sel("autorelease"))
	return rv
}
