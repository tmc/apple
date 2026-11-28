// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [FrameMetrics] class.
var (
	_FrameMetricsClass     FrameMetricsClass
	_FrameMetricsClassOnce sync.Once
)

func getFrameMetricsClass() FrameMetricsClass {
	_FrameMetricsClassOnce.Do(func() {
		_FrameMetricsClass = FrameMetricsClass{class: objc.GetClass("_TtCC7Ganache29GanacheFrameMetricsCollection12FrameMetrics")}
	})
	return _FrameMetricsClass
}

// GetFrameMetricsClass returns the class object for _TtCC7Ganache29GanacheFrameMetricsCollection12FrameMetrics.
func GetFrameMetricsClass() FrameMetricsClass {
	return getFrameMetricsClass()
}

type FrameMetricsClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (fc FrameMetricsClass) Class() objc.Class {
	return fc.class
}

// Alloc allocates memory for a new instance of the class.
func (fc FrameMetricsClass) Alloc() FrameMetrics {
	rv := objc.SendIfResponds[FrameMetrics](objc.ID(fc.class), objc.Sel("alloc"))
	return rv
}

type FrameMetrics struct {
	objectivec.Object
}

// FrameMetricsFromID constructs a [FrameMetrics] from an objc.ID.
func FrameMetricsFromID(id objc.ID) FrameMetrics {
	return FrameMetrics{objectivec.Object{ID: id}}
}

// Ensure FrameMetrics implements IFrameMetrics.
var _ IFrameMetrics = FrameMetrics{}

// An interface definition for the [FrameMetrics] class.
type IFrameMetrics interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (f FrameMetrics) Autorelease() FrameMetrics {
	rv := objc.SendIfResponds[FrameMetrics](f.ID, objc.Sel("autorelease"))
	return rv
}
