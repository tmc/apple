// Code generated from Apple documentation for ganachetensorviewer. DO NOT EDIT.

package ganachetensorviewer

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
)

// The class instance for the [GanacheTensorViewerGanacheTensorViewerValueCompare] class.
var (
	_GanacheTensorViewerGanacheTensorViewerValueCompareClass     GanacheTensorViewerGanacheTensorViewerValueCompareClass
	_GanacheTensorViewerGanacheTensorViewerValueCompareClassOnce sync.Once
)

func getGanacheTensorViewerGanacheTensorViewerValueCompareClass() GanacheTensorViewerGanacheTensorViewerValueCompareClass {
	_GanacheTensorViewerGanacheTensorViewerValueCompareClassOnce.Do(func() {
		_GanacheTensorViewerGanacheTensorViewerValueCompareClass = GanacheTensorViewerGanacheTensorViewerValueCompareClass{class: objc.GetClass("GanacheTensorViewer.GanacheTensorViewerValueCompare")}
	})
	return _GanacheTensorViewerGanacheTensorViewerValueCompareClass
}

// GetGanacheTensorViewerGanacheTensorViewerValueCompareClass returns the class object for GanacheTensorViewer.GanacheTensorViewerValueCompare.
func GetGanacheTensorViewerGanacheTensorViewerValueCompareClass() GanacheTensorViewerGanacheTensorViewerValueCompareClass {
	return getGanacheTensorViewerGanacheTensorViewerValueCompareClass()
}

type GanacheTensorViewerGanacheTensorViewerValueCompareClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheTensorViewerGanacheTensorViewerValueCompareClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheTensorViewerGanacheTensorViewerValueCompareClass) Alloc() GanacheTensorViewerGanacheTensorViewerValueCompare {
	rv := objc.SendIfResponds[GanacheTensorViewerGanacheTensorViewerValueCompare](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GanacheTensorViewerGanacheTensorViewerValueCompare.Compare]
//   - [GanacheTensorViewerGanacheTensorViewerValueCompare.SetCompare]
type GanacheTensorViewerGanacheTensorViewerValueCompare struct {
	GanacheTensorViewerGanacheTensorViewerValue
}

// GanacheTensorViewerGanacheTensorViewerValueCompareFromID constructs a [GanacheTensorViewerGanacheTensorViewerValueCompare] from an objc.ID.
func GanacheTensorViewerGanacheTensorViewerValueCompareFromID(id objc.ID) GanacheTensorViewerGanacheTensorViewerValueCompare {
	return GanacheTensorViewerGanacheTensorViewerValueCompare{GanacheTensorViewerGanacheTensorViewerValue: GanacheTensorViewerGanacheTensorViewerValueFromID(id)}
}

// Ensure GanacheTensorViewerGanacheTensorViewerValueCompare implements IGanacheTensorViewerGanacheTensorViewerValueCompare.
var _ IGanacheTensorViewerGanacheTensorViewerValueCompare = GanacheTensorViewerGanacheTensorViewerValueCompare{}

// An interface definition for the [GanacheTensorViewerGanacheTensorViewerValueCompare] class.
//
// # Methods
//
//   - [IGanacheTensorViewerGanacheTensorViewerValueCompare.Compare]
//   - [IGanacheTensorViewerGanacheTensorViewerValueCompare.SetCompare]
type IGanacheTensorViewerGanacheTensorViewerValueCompare interface {
	IGanacheTensorViewerGanacheTensorViewerValue

	// Topic: Methods

	Compare() foundation.NSNumber
	SetCompare(value foundation.NSNumber)
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheTensorViewerGanacheTensorViewerValueCompare) Autorelease() GanacheTensorViewerGanacheTensorViewerValueCompare {
	rv := objc.SendIfResponds[GanacheTensorViewerGanacheTensorViewerValueCompare](g.ID, objc.Sel("autorelease"))
	return rv
}

func (g GanacheTensorViewerGanacheTensorViewerValueCompare) Compare() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("compare"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
func (g GanacheTensorViewerGanacheTensorViewerValueCompare) SetCompare(value foundation.NSNumber) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setCompare:"), value)
}
