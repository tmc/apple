// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [LayoutAndEncodingThreadGaugeDataSource] class.
var (
	_LayoutAndEncodingThreadGaugeDataSourceClass     LayoutAndEncodingThreadGaugeDataSourceClass
	_LayoutAndEncodingThreadGaugeDataSourceClassOnce sync.Once
)

func getLayoutAndEncodingThreadGaugeDataSourceClass() LayoutAndEncodingThreadGaugeDataSourceClass {
	_LayoutAndEncodingThreadGaugeDataSourceClassOnce.Do(func() {
		_LayoutAndEncodingThreadGaugeDataSourceClass = LayoutAndEncodingThreadGaugeDataSourceClass{class: objc.GetClass("_TtCC7Ganache31GanacheFrameMetricsDebugElement38LayoutAndEncodingThreadGaugeDataSource")}
	})
	return _LayoutAndEncodingThreadGaugeDataSourceClass
}

// GetLayoutAndEncodingThreadGaugeDataSourceClass returns the class object for _TtCC7Ganache31GanacheFrameMetricsDebugElement38LayoutAndEncodingThreadGaugeDataSource.
func GetLayoutAndEncodingThreadGaugeDataSourceClass() LayoutAndEncodingThreadGaugeDataSourceClass {
	return getLayoutAndEncodingThreadGaugeDataSourceClass()
}

type LayoutAndEncodingThreadGaugeDataSourceClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (lc LayoutAndEncodingThreadGaugeDataSourceClass) Class() objc.Class {
	return lc.class
}

// Alloc allocates memory for a new instance of the class.
func (lc LayoutAndEncodingThreadGaugeDataSourceClass) Alloc() LayoutAndEncodingThreadGaugeDataSource {
	rv := objc.SendIfResponds[LayoutAndEncodingThreadGaugeDataSource](objc.ID(lc.class), objc.Sel("alloc"))
	return rv
}

type LayoutAndEncodingThreadGaugeDataSource struct {
	objectivec.Object
}

// LayoutAndEncodingThreadGaugeDataSourceFromID constructs a [LayoutAndEncodingThreadGaugeDataSource] from an objc.ID.
func LayoutAndEncodingThreadGaugeDataSourceFromID(id objc.ID) LayoutAndEncodingThreadGaugeDataSource {
	return LayoutAndEncodingThreadGaugeDataSource{objectivec.Object{ID: id}}
}

// Ensure LayoutAndEncodingThreadGaugeDataSource implements ILayoutAndEncodingThreadGaugeDataSource.
var _ ILayoutAndEncodingThreadGaugeDataSource = LayoutAndEncodingThreadGaugeDataSource{}

// An interface definition for the [LayoutAndEncodingThreadGaugeDataSource] class.
type ILayoutAndEncodingThreadGaugeDataSource interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (l LayoutAndEncodingThreadGaugeDataSource) Autorelease() LayoutAndEncodingThreadGaugeDataSource {
	rv := objc.SendIfResponds[LayoutAndEncodingThreadGaugeDataSource](l.ID, objc.Sel("autorelease"))
	return rv
}
