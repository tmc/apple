// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GPUTimeGaugeDataSource] class.
var (
	_GPUTimeGaugeDataSourceClass     GPUTimeGaugeDataSourceClass
	_GPUTimeGaugeDataSourceClassOnce sync.Once
)

func getGPUTimeGaugeDataSourceClass() GPUTimeGaugeDataSourceClass {
	_GPUTimeGaugeDataSourceClassOnce.Do(func() {
		_GPUTimeGaugeDataSourceClass = GPUTimeGaugeDataSourceClass{class: objc.GetClass("_TtCC7Ganache31GanacheFrameMetricsDebugElement22GPUTimeGaugeDataSource")}
	})
	return _GPUTimeGaugeDataSourceClass
}

// GetGPUTimeGaugeDataSourceClass returns the class object for _TtCC7Ganache31GanacheFrameMetricsDebugElement22GPUTimeGaugeDataSource.
func GetGPUTimeGaugeDataSourceClass() GPUTimeGaugeDataSourceClass {
	return getGPUTimeGaugeDataSourceClass()
}

type GPUTimeGaugeDataSourceClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GPUTimeGaugeDataSourceClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GPUTimeGaugeDataSourceClass) Alloc() GPUTimeGaugeDataSource {
	rv := objc.SendIfResponds[GPUTimeGaugeDataSource](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GPUTimeGaugeDataSource struct {
	objectivec.Object
}

// GPUTimeGaugeDataSourceFromID constructs a [GPUTimeGaugeDataSource] from an objc.ID.
func GPUTimeGaugeDataSourceFromID(id objc.ID) GPUTimeGaugeDataSource {
	return GPUTimeGaugeDataSource{objectivec.Object{ID: id}}
}

// Ensure GPUTimeGaugeDataSource implements IGPUTimeGaugeDataSource.
var _ IGPUTimeGaugeDataSource = GPUTimeGaugeDataSource{}

// An interface definition for the [GPUTimeGaugeDataSource] class.
type IGPUTimeGaugeDataSource interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GPUTimeGaugeDataSource) Autorelease() GPUTimeGaugeDataSource {
	rv := objc.SendIfResponds[GPUTimeGaugeDataSource](g.ID, objc.Sel("autorelease"))
	return rv
}
