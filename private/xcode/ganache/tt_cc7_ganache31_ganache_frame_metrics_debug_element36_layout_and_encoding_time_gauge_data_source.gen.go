// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [LayoutAndEncodingTimeGaugeDataSource] class.
var (
	_LayoutAndEncodingTimeGaugeDataSourceClass     LayoutAndEncodingTimeGaugeDataSourceClass
	_LayoutAndEncodingTimeGaugeDataSourceClassOnce sync.Once
)

func getLayoutAndEncodingTimeGaugeDataSourceClass() LayoutAndEncodingTimeGaugeDataSourceClass {
	_LayoutAndEncodingTimeGaugeDataSourceClassOnce.Do(func() {
		_LayoutAndEncodingTimeGaugeDataSourceClass = LayoutAndEncodingTimeGaugeDataSourceClass{class: objc.GetClass("_TtCC7Ganache31GanacheFrameMetricsDebugElement36LayoutAndEncodingTimeGaugeDataSource")}
	})
	return _LayoutAndEncodingTimeGaugeDataSourceClass
}

// GetLayoutAndEncodingTimeGaugeDataSourceClass returns the class object for _TtCC7Ganache31GanacheFrameMetricsDebugElement36LayoutAndEncodingTimeGaugeDataSource.
func GetLayoutAndEncodingTimeGaugeDataSourceClass() LayoutAndEncodingTimeGaugeDataSourceClass {
	return getLayoutAndEncodingTimeGaugeDataSourceClass()
}

type LayoutAndEncodingTimeGaugeDataSourceClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (lc LayoutAndEncodingTimeGaugeDataSourceClass) Class() objc.Class {
	return lc.class
}

// Alloc allocates memory for a new instance of the class.
func (lc LayoutAndEncodingTimeGaugeDataSourceClass) Alloc() LayoutAndEncodingTimeGaugeDataSource {
	rv := objc.SendIfResponds[LayoutAndEncodingTimeGaugeDataSource](objc.ID(lc.class), objc.Sel("alloc"))
	return rv
}

type LayoutAndEncodingTimeGaugeDataSource struct {
	objectivec.Object
}

// LayoutAndEncodingTimeGaugeDataSourceFromID constructs a [LayoutAndEncodingTimeGaugeDataSource] from an objc.ID.
func LayoutAndEncodingTimeGaugeDataSourceFromID(id objc.ID) LayoutAndEncodingTimeGaugeDataSource {
	return LayoutAndEncodingTimeGaugeDataSource{objectivec.Object{ID: id}}
}

// Ensure LayoutAndEncodingTimeGaugeDataSource implements ILayoutAndEncodingTimeGaugeDataSource.
var _ ILayoutAndEncodingTimeGaugeDataSource = LayoutAndEncodingTimeGaugeDataSource{}

// An interface definition for the [LayoutAndEncodingTimeGaugeDataSource] class.
type ILayoutAndEncodingTimeGaugeDataSource interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (l LayoutAndEncodingTimeGaugeDataSource) Autorelease() LayoutAndEncodingTimeGaugeDataSource {
	rv := objc.SendIfResponds[LayoutAndEncodingTimeGaugeDataSource](l.ID, objc.Sel("autorelease"))
	return rv
}
