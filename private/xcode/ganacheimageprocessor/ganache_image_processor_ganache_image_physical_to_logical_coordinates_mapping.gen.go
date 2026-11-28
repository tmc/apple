// Code generated from Apple documentation for ganacheimageprocessor. DO NOT EDIT.

package ganacheimageprocessor

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheImageProcessorGanacheImagePhysicalToLogicalCoordinatesMapping] class.
var (
	_GanacheImageProcessorGanacheImagePhysicalToLogicalCoordinatesMappingClass     GanacheImageProcessorGanacheImagePhysicalToLogicalCoordinatesMappingClass
	_GanacheImageProcessorGanacheImagePhysicalToLogicalCoordinatesMappingClassOnce sync.Once
)

func getGanacheImageProcessorGanacheImagePhysicalToLogicalCoordinatesMappingClass() GanacheImageProcessorGanacheImagePhysicalToLogicalCoordinatesMappingClass {
	_GanacheImageProcessorGanacheImagePhysicalToLogicalCoordinatesMappingClassOnce.Do(func() {
		_GanacheImageProcessorGanacheImagePhysicalToLogicalCoordinatesMappingClass = GanacheImageProcessorGanacheImagePhysicalToLogicalCoordinatesMappingClass{class: objc.GetClass("GanacheImageProcessor.GanacheImagePhysicalToLogicalCoordinatesMapping")}
	})
	return _GanacheImageProcessorGanacheImagePhysicalToLogicalCoordinatesMappingClass
}

// GetGanacheImageProcessorGanacheImagePhysicalToLogicalCoordinatesMappingClass returns the class object for GanacheImageProcessor.GanacheImagePhysicalToLogicalCoordinatesMapping.
func GetGanacheImageProcessorGanacheImagePhysicalToLogicalCoordinatesMappingClass() GanacheImageProcessorGanacheImagePhysicalToLogicalCoordinatesMappingClass {
	return getGanacheImageProcessorGanacheImagePhysicalToLogicalCoordinatesMappingClass()
}

type GanacheImageProcessorGanacheImagePhysicalToLogicalCoordinatesMappingClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheImageProcessorGanacheImagePhysicalToLogicalCoordinatesMappingClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheImageProcessorGanacheImagePhysicalToLogicalCoordinatesMappingClass) Alloc() GanacheImageProcessorGanacheImagePhysicalToLogicalCoordinatesMapping {
	rv := objc.SendIfResponds[GanacheImageProcessorGanacheImagePhysicalToLogicalCoordinatesMapping](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheImageProcessorGanacheImagePhysicalToLogicalCoordinatesMapping struct {
	objectivec.Object
}

// GanacheImageProcessorGanacheImagePhysicalToLogicalCoordinatesMappingFromID constructs a [GanacheImageProcessorGanacheImagePhysicalToLogicalCoordinatesMapping] from an objc.ID.
func GanacheImageProcessorGanacheImagePhysicalToLogicalCoordinatesMappingFromID(id objc.ID) GanacheImageProcessorGanacheImagePhysicalToLogicalCoordinatesMapping {
	return GanacheImageProcessorGanacheImagePhysicalToLogicalCoordinatesMapping{objectivec.Object{ID: id}}
}

// Ensure GanacheImageProcessorGanacheImagePhysicalToLogicalCoordinatesMapping implements IGanacheImageProcessorGanacheImagePhysicalToLogicalCoordinatesMapping.
var _ IGanacheImageProcessorGanacheImagePhysicalToLogicalCoordinatesMapping = GanacheImageProcessorGanacheImagePhysicalToLogicalCoordinatesMapping{}

// An interface definition for the [GanacheImageProcessorGanacheImagePhysicalToLogicalCoordinatesMapping] class.
type IGanacheImageProcessorGanacheImagePhysicalToLogicalCoordinatesMapping interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheImageProcessorGanacheImagePhysicalToLogicalCoordinatesMapping) Autorelease() GanacheImageProcessorGanacheImagePhysicalToLogicalCoordinatesMapping {
	rv := objc.SendIfResponds[GanacheImageProcessorGanacheImagePhysicalToLogicalCoordinatesMapping](g.ID, objc.Sel("autorelease"))
	return rv
}
