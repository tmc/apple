// Code generated from Apple documentation for ganacheimageprocessor. DO NOT EDIT.

package ganacheimageprocessor

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheImagePhysicalToLogicalCoordinatesMapping] class.
var (
	_GanacheImagePhysicalToLogicalCoordinatesMappingClass     GanacheImagePhysicalToLogicalCoordinatesMappingClass
	_GanacheImagePhysicalToLogicalCoordinatesMappingClassOnce sync.Once
)

func getGanacheImagePhysicalToLogicalCoordinatesMappingClass() GanacheImagePhysicalToLogicalCoordinatesMappingClass {
	_GanacheImagePhysicalToLogicalCoordinatesMappingClassOnce.Do(func() {
		_GanacheImagePhysicalToLogicalCoordinatesMappingClass = GanacheImagePhysicalToLogicalCoordinatesMappingClass{class: objc.GetClass("_TtC21GanacheImageProcessor47GanacheImagePhysicalToLogicalCoordinatesMapping")}
	})
	return _GanacheImagePhysicalToLogicalCoordinatesMappingClass
}

// GetGanacheImagePhysicalToLogicalCoordinatesMappingClass returns the class object for _TtC21GanacheImageProcessor47GanacheImagePhysicalToLogicalCoordinatesMapping.
func GetGanacheImagePhysicalToLogicalCoordinatesMappingClass() GanacheImagePhysicalToLogicalCoordinatesMappingClass {
	return getGanacheImagePhysicalToLogicalCoordinatesMappingClass()
}

type GanacheImagePhysicalToLogicalCoordinatesMappingClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheImagePhysicalToLogicalCoordinatesMappingClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheImagePhysicalToLogicalCoordinatesMappingClass) Alloc() GanacheImagePhysicalToLogicalCoordinatesMapping {
	rv := objc.SendIfResponds[GanacheImagePhysicalToLogicalCoordinatesMapping](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheImagePhysicalToLogicalCoordinatesMapping struct {
	objectivec.Object
}

// GanacheImagePhysicalToLogicalCoordinatesMappingFromID constructs a [GanacheImagePhysicalToLogicalCoordinatesMapping] from an objc.ID.
func GanacheImagePhysicalToLogicalCoordinatesMappingFromID(id objc.ID) GanacheImagePhysicalToLogicalCoordinatesMapping {
	return GanacheImagePhysicalToLogicalCoordinatesMapping{objectivec.Object{ID: id}}
}

// NOTE: GanacheImagePhysicalToLogicalCoordinatesMapping struct embeds objectivec.Object (parent type unavailable) but
// IGanacheImagePhysicalToLogicalCoordinatesMapping embeds the parent interface; skip compile-time assertion.

// An interface definition for the [GanacheImagePhysicalToLogicalCoordinatesMapping] class.
type IGanacheImagePhysicalToLogicalCoordinatesMapping interface {
	objectivec.IObject
}

// Init initializes the instance.
func (g GanacheImagePhysicalToLogicalCoordinatesMapping) Init() GanacheImagePhysicalToLogicalCoordinatesMapping {
	rv := objc.SendIfResponds[GanacheImagePhysicalToLogicalCoordinatesMapping](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheImagePhysicalToLogicalCoordinatesMapping) Autorelease() GanacheImagePhysicalToLogicalCoordinatesMapping {
	rv := objc.SendIfResponds[GanacheImagePhysicalToLogicalCoordinatesMapping](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanacheImagePhysicalToLogicalCoordinatesMapping creates a new GanacheImagePhysicalToLogicalCoordinatesMapping instance.
func NewGanacheImagePhysicalToLogicalCoordinatesMapping() GanacheImagePhysicalToLogicalCoordinatesMapping {
	class := getGanacheImagePhysicalToLogicalCoordinatesMappingClass()
	rv := objc.SendIfResponds[GanacheImagePhysicalToLogicalCoordinatesMapping](objc.ID(class.class), objc.Sel("new"))
	return rv
}
