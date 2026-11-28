// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [BarChartElement] class.
var (
	_BarChartElementClass     BarChartElementClass
	_BarChartElementClassOnce sync.Once
)

func getBarChartElementClass() BarChartElementClass {
	_BarChartElementClassOnce.Do(func() {
		_BarChartElementClass = BarChartElementClass{class: objc.GetClass("_TtC7GanacheP33_1DA92172E359A634CD2D76B3946D336F15BarChartElement")}
	})
	return _BarChartElementClass
}

// GetBarChartElementClass returns the class object for _TtC7GanacheP33_1DA92172E359A634CD2D76B3946D336F15BarChartElement.
func GetBarChartElementClass() BarChartElementClass {
	return getBarChartElementClass()
}

type BarChartElementClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (bc BarChartElementClass) Class() objc.Class {
	return bc.class
}

// Alloc allocates memory for a new instance of the class.
func (bc BarChartElementClass) Alloc() BarChartElement {
	rv := objc.SendIfResponds[BarChartElement](objc.ID(bc.class), objc.Sel("alloc"))
	return rv
}

type BarChartElement struct {
	GanacheGanacheElement
}

// BarChartElementFromID constructs a [BarChartElement] from an objc.ID.
func BarChartElementFromID(id objc.ID) BarChartElement {
	return BarChartElement{GanacheGanacheElement: GanacheGanacheElementFromID(id)}
}

// Ensure BarChartElement implements IBarChartElement.
var _ IBarChartElement = BarChartElement{}

// An interface definition for the [BarChartElement] class.
type IBarChartElement interface {
	IGanacheGanacheElement
}

// Autorelease adds the receiver to the current autorelease pool.
func (b BarChartElement) Autorelease() BarChartElement {
	rv := objc.SendIfResponds[BarChartElement](b.ID, objc.Sel("autorelease"))
	return rv
}
