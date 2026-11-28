// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [OngoingAnimationCountGaugeDataSource] class.
var (
	_OngoingAnimationCountGaugeDataSourceClass     OngoingAnimationCountGaugeDataSourceClass
	_OngoingAnimationCountGaugeDataSourceClassOnce sync.Once
)

func getOngoingAnimationCountGaugeDataSourceClass() OngoingAnimationCountGaugeDataSourceClass {
	_OngoingAnimationCountGaugeDataSourceClassOnce.Do(func() {
		_OngoingAnimationCountGaugeDataSourceClass = OngoingAnimationCountGaugeDataSourceClass{class: objc.GetClass("_TtCC7Ganache31GanacheFrameMetricsDebugElement36OngoingAnimationCountGaugeDataSource")}
	})
	return _OngoingAnimationCountGaugeDataSourceClass
}

// GetOngoingAnimationCountGaugeDataSourceClass returns the class object for _TtCC7Ganache31GanacheFrameMetricsDebugElement36OngoingAnimationCountGaugeDataSource.
func GetOngoingAnimationCountGaugeDataSourceClass() OngoingAnimationCountGaugeDataSourceClass {
	return getOngoingAnimationCountGaugeDataSourceClass()
}

type OngoingAnimationCountGaugeDataSourceClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (oc OngoingAnimationCountGaugeDataSourceClass) Class() objc.Class {
	return oc.class
}

// Alloc allocates memory for a new instance of the class.
func (oc OngoingAnimationCountGaugeDataSourceClass) Alloc() OngoingAnimationCountGaugeDataSource {
	rv := objc.SendIfResponds[OngoingAnimationCountGaugeDataSource](objc.ID(oc.class), objc.Sel("alloc"))
	return rv
}

type OngoingAnimationCountGaugeDataSource struct {
	objectivec.Object
}

// OngoingAnimationCountGaugeDataSourceFromID constructs a [OngoingAnimationCountGaugeDataSource] from an objc.ID.
func OngoingAnimationCountGaugeDataSourceFromID(id objc.ID) OngoingAnimationCountGaugeDataSource {
	return OngoingAnimationCountGaugeDataSource{objectivec.Object{ID: id}}
}

// Ensure OngoingAnimationCountGaugeDataSource implements IOngoingAnimationCountGaugeDataSource.
var _ IOngoingAnimationCountGaugeDataSource = OngoingAnimationCountGaugeDataSource{}

// An interface definition for the [OngoingAnimationCountGaugeDataSource] class.
type IOngoingAnimationCountGaugeDataSource interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (o OngoingAnimationCountGaugeDataSource) Autorelease() OngoingAnimationCountGaugeDataSource {
	rv := objc.SendIfResponds[OngoingAnimationCountGaugeDataSource](o.ID, objc.Sel("autorelease"))
	return rv
}
