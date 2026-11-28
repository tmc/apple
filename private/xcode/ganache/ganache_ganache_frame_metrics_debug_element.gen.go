// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [GanacheGanacheFrameMetricsDebugElement] class.
var (
	_GanacheGanacheFrameMetricsDebugElementClass     GanacheGanacheFrameMetricsDebugElementClass
	_GanacheGanacheFrameMetricsDebugElementClassOnce sync.Once
)

func getGanacheGanacheFrameMetricsDebugElementClass() GanacheGanacheFrameMetricsDebugElementClass {
	_GanacheGanacheFrameMetricsDebugElementClassOnce.Do(func() {
		_GanacheGanacheFrameMetricsDebugElementClass = GanacheGanacheFrameMetricsDebugElementClass{class: objc.GetClass("Ganache.GanacheFrameMetricsDebugElement")}
	})
	return _GanacheGanacheFrameMetricsDebugElementClass
}

// GetGanacheGanacheFrameMetricsDebugElementClass returns the class object for Ganache.GanacheFrameMetricsDebugElement.
func GetGanacheGanacheFrameMetricsDebugElementClass() GanacheGanacheFrameMetricsDebugElementClass {
	return getGanacheGanacheFrameMetricsDebugElementClass()
}

type GanacheGanacheFrameMetricsDebugElementClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheGanacheFrameMetricsDebugElementClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheGanacheFrameMetricsDebugElementClass) Alloc() GanacheGanacheFrameMetricsDebugElement {
	rv := objc.SendIfResponds[GanacheGanacheFrameMetricsDebugElement](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheGanacheFrameMetricsDebugElement struct {
	GanacheGanacheElement
}

// GanacheGanacheFrameMetricsDebugElementFromID constructs a [GanacheGanacheFrameMetricsDebugElement] from an objc.ID.
func GanacheGanacheFrameMetricsDebugElementFromID(id objc.ID) GanacheGanacheFrameMetricsDebugElement {
	return GanacheGanacheFrameMetricsDebugElement{GanacheGanacheElement: GanacheGanacheElementFromID(id)}
}

// Ensure GanacheGanacheFrameMetricsDebugElement implements IGanacheGanacheFrameMetricsDebugElement.
var _ IGanacheGanacheFrameMetricsDebugElement = GanacheGanacheFrameMetricsDebugElement{}

// An interface definition for the [GanacheGanacheFrameMetricsDebugElement] class.
type IGanacheGanacheFrameMetricsDebugElement interface {
	IGanacheGanacheElement
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheGanacheFrameMetricsDebugElement) Autorelease() GanacheGanacheFrameMetricsDebugElement {
	rv := objc.SendIfResponds[GanacheGanacheFrameMetricsDebugElement](g.ID, objc.Sel("autorelease"))
	return rv
}
