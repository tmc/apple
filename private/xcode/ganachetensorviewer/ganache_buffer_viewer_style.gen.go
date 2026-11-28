// Code generated from Apple documentation for ganachetensorviewer. DO NOT EDIT.

package ganachetensorviewer

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheBufferViewerStyle] class.
var (
	_GanacheBufferViewerStyleClass     GanacheBufferViewerStyleClass
	_GanacheBufferViewerStyleClassOnce sync.Once
)

func getGanacheBufferViewerStyleClass() GanacheBufferViewerStyleClass {
	_GanacheBufferViewerStyleClassOnce.Do(func() {
		_GanacheBufferViewerStyleClass = GanacheBufferViewerStyleClass{class: objc.GetClass("GanacheBufferViewerStyle")}
	})
	return _GanacheBufferViewerStyleClass
}

// GetGanacheBufferViewerStyleClass returns the class object for GanacheBufferViewerStyle.
func GetGanacheBufferViewerStyleClass() GanacheBufferViewerStyleClass {
	return getGanacheBufferViewerStyleClass()
}

type GanacheBufferViewerStyleClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheBufferViewerStyleClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheBufferViewerStyleClass) Alloc() GanacheBufferViewerStyle {
	rv := objc.SendIfResponds[GanacheBufferViewerStyle](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// A parent class referenced by other ganachetensorviewer classes. [Full Topic]
type GanacheBufferViewerStyle struct {
	objectivec.Object
}

// GanacheBufferViewerStyleFromID constructs a [GanacheBufferViewerStyle] from an objc.ID.
//
// A parent class referenced by other ganachetensorviewer classes.
func GanacheBufferViewerStyleFromID(id objc.ID) GanacheBufferViewerStyle {
	return GanacheBufferViewerStyle{objectivec.Object{ID: id}}
}

// Ensure GanacheBufferViewerStyle implements IGanacheBufferViewerStyle.
var _ IGanacheBufferViewerStyle = GanacheBufferViewerStyle{}

// An interface definition for the [GanacheBufferViewerStyle] class.
type IGanacheBufferViewerStyle interface {
	objectivec.IObject
}

// Init initializes the instance.
func (g GanacheBufferViewerStyle) Init() GanacheBufferViewerStyle {
	rv := objc.SendIfResponds[GanacheBufferViewerStyle](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheBufferViewerStyle) Autorelease() GanacheBufferViewerStyle {
	rv := objc.SendIfResponds[GanacheBufferViewerStyle](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanacheBufferViewerStyle creates a new GanacheBufferViewerStyle instance.
func NewGanacheBufferViewerStyle() GanacheBufferViewerStyle {
	class := getGanacheBufferViewerStyleClass()
	rv := objc.SendIfResponds[GanacheBufferViewerStyle](objc.ID(class.class), objc.Sel("new"))
	return rv
}
