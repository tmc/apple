// Code generated from Apple documentation for ganacheimageprocessor. DO NOT EDIT.

package ganacheimageprocessor

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheImageProcessorGanacheImageUtil] class.
var (
	_GanacheImageProcessorGanacheImageUtilClass     GanacheImageProcessorGanacheImageUtilClass
	_GanacheImageProcessorGanacheImageUtilClassOnce sync.Once
)

func getGanacheImageProcessorGanacheImageUtilClass() GanacheImageProcessorGanacheImageUtilClass {
	_GanacheImageProcessorGanacheImageUtilClassOnce.Do(func() {
		_GanacheImageProcessorGanacheImageUtilClass = GanacheImageProcessorGanacheImageUtilClass{class: objc.GetClass("GanacheImageProcessor.GanacheImageUtil")}
	})
	return _GanacheImageProcessorGanacheImageUtilClass
}

// GetGanacheImageProcessorGanacheImageUtilClass returns the class object for GanacheImageProcessor.GanacheImageUtil.
func GetGanacheImageProcessorGanacheImageUtilClass() GanacheImageProcessorGanacheImageUtilClass {
	return getGanacheImageProcessorGanacheImageUtilClass()
}

type GanacheImageProcessorGanacheImageUtilClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheImageProcessorGanacheImageUtilClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheImageProcessorGanacheImageUtilClass) Alloc() GanacheImageProcessorGanacheImageUtil {
	rv := objc.SendIfResponds[GanacheImageProcessorGanacheImageUtil](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheImageProcessorGanacheImageUtil struct {
	objectivec.Object
}

// GanacheImageProcessorGanacheImageUtilFromID constructs a [GanacheImageProcessorGanacheImageUtil] from an objc.ID.
func GanacheImageProcessorGanacheImageUtilFromID(id objc.ID) GanacheImageProcessorGanacheImageUtil {
	return GanacheImageProcessorGanacheImageUtil{objectivec.Object{ID: id}}
}

// Ensure GanacheImageProcessorGanacheImageUtil implements IGanacheImageProcessorGanacheImageUtil.
var _ IGanacheImageProcessorGanacheImageUtil = GanacheImageProcessorGanacheImageUtil{}

// An interface definition for the [GanacheImageProcessorGanacheImageUtil] class.
type IGanacheImageProcessorGanacheImageUtil interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheImageProcessorGanacheImageUtil) Autorelease() GanacheImageProcessorGanacheImageUtil {
	rv := objc.SendIfResponds[GanacheImageProcessorGanacheImageUtil](g.ID, objc.Sel("autorelease"))
	return rv
}
