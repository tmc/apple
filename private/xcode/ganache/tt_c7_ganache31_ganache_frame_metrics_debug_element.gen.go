// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [GanacheFrameMetricsDebugElement] class.
var (
	_GanacheFrameMetricsDebugElementClass     GanacheFrameMetricsDebugElementClass
	_GanacheFrameMetricsDebugElementClassOnce sync.Once
)

func getGanacheFrameMetricsDebugElementClass() GanacheFrameMetricsDebugElementClass {
	_GanacheFrameMetricsDebugElementClassOnce.Do(func() {
		_GanacheFrameMetricsDebugElementClass = GanacheFrameMetricsDebugElementClass{class: objc.GetClass("_TtC7Ganache31GanacheFrameMetricsDebugElement")}
	})
	return _GanacheFrameMetricsDebugElementClass
}

// GetGanacheFrameMetricsDebugElementClass returns the class object for _TtC7Ganache31GanacheFrameMetricsDebugElement.
func GetGanacheFrameMetricsDebugElementClass() GanacheFrameMetricsDebugElementClass {
	return getGanacheFrameMetricsDebugElementClass()
}

type GanacheFrameMetricsDebugElementClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheFrameMetricsDebugElementClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheFrameMetricsDebugElementClass) Alloc() GanacheFrameMetricsDebugElement {
	rv := objc.SendIfResponds[GanacheFrameMetricsDebugElement](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheFrameMetricsDebugElement struct {
	GanacheElement
}

// GanacheFrameMetricsDebugElementFromID constructs a [GanacheFrameMetricsDebugElement] from an objc.ID.
func GanacheFrameMetricsDebugElementFromID(id objc.ID) GanacheFrameMetricsDebugElement {
	return GanacheFrameMetricsDebugElement{GanacheElement: GanacheElementFromID(id)}
}

// Ensure GanacheFrameMetricsDebugElement implements IGanacheFrameMetricsDebugElement.
var _ IGanacheFrameMetricsDebugElement = GanacheFrameMetricsDebugElement{}

// An interface definition for the [GanacheFrameMetricsDebugElement] class.
type IGanacheFrameMetricsDebugElement interface {
	IGanacheElement
}

// Init initializes the instance.
func (g GanacheFrameMetricsDebugElement) Init() GanacheFrameMetricsDebugElement {
	rv := objc.SendIfResponds[GanacheFrameMetricsDebugElement](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheFrameMetricsDebugElement) Autorelease() GanacheFrameMetricsDebugElement {
	rv := objc.SendIfResponds[GanacheFrameMetricsDebugElement](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanacheFrameMetricsDebugElement creates a new GanacheFrameMetricsDebugElement instance.
func NewGanacheFrameMetricsDebugElement() GanacheFrameMetricsDebugElement {
	class := getGanacheFrameMetricsDebugElementClass()
	rv := objc.SendIfResponds[GanacheFrameMetricsDebugElement](objc.ID(class.class), objc.Sel("new"))
	return rv
}
