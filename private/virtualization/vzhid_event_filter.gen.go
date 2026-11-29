// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"sync"

	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VZHIDEventFilter] class.
var (
	_VZHIDEventFilterClass     VZHIDEventFilterClass
	_VZHIDEventFilterClassOnce sync.Once
)

func getVZHIDEventFilterClass() VZHIDEventFilterClass {
	_VZHIDEventFilterClassOnce.Do(func() {
		_VZHIDEventFilterClass = VZHIDEventFilterClass{class: objc.GetClass("_VZHIDEventFilter")}
	})
	return _VZHIDEventFilterClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetVZHIDEventFilterClass returns the class object for _VZHIDEventFilter.
func GetVZHIDEventFilterClass() VZHIDEventFilterClass {
	return getVZHIDEventFilterClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type VZHIDEventFilterClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (vc VZHIDEventFilterClass) Class() objc.Class {
	return vc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (vc VZHIDEventFilterClass) Alloc() VZHIDEventFilter {
	rv := objc.SendIfResponds[VZHIDEventFilter](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [VZHIDEventFilter.GetHIDReportsFromHIDEvent]
//   - [VZHIDEventFilter.GetHIDReportsFromNSEvent]
//   - [VZHIDEventFilter.UpdateCoordinateTransformIsFlipped]
type VZHIDEventFilter struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZHIDEventFilterFromID constructs a [VZHIDEventFilter] from an objc.ID.
func VZHIDEventFilterFromID(id objc.ID) VZHIDEventFilter {
	return VZHIDEventFilter{objectivec.Object{ID: id}}
}

// Ensure VZHIDEventFilter implements IVZHIDEventFilter.
var _ IVZHIDEventFilter = VZHIDEventFilter{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [VZHIDEventFilter] class.
//
// # Methods
//
//   - [IVZHIDEventFilter.GetHIDReportsFromHIDEvent]
//   - [IVZHIDEventFilter.GetHIDReportsFromNSEvent]
//   - [IVZHIDEventFilter.UpdateCoordinateTransformIsFlipped]
type IVZHIDEventFilter interface {
	objectivec.IObject

	// Topic: Methods

	GetHIDReportsFromHIDEvent(hIDEvent uintptr) objectivec.IObject
	GetHIDReportsFromNSEvent(nSEvent objectivec.IObject) objectivec.IObject
	UpdateCoordinateTransformIsFlipped(transform corefoundation.CGRect, flipped bool)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (v VZHIDEventFilter) Init() VZHIDEventFilter {
	rv := objc.SendIfResponds[VZHIDEventFilter](v.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (v VZHIDEventFilter) Autorelease() VZHIDEventFilter {
	rv := objc.SendIfResponds[VZHIDEventFilter](v.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewVZHIDEventFilter creates a new VZHIDEventFilter instance.
func NewVZHIDEventFilter() VZHIDEventFilter {
	class := getVZHIDEventFilterClass()
	rv := objc.SendIfResponds[VZHIDEventFilter](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZHIDEventFilter) GetHIDReportsFromHIDEvent(hIDEvent uintptr) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("getHIDReportsFromHIDEvent:"), hIDEvent)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZHIDEventFilter) GetHIDReportsFromNSEvent(nSEvent objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("getHIDReportsFromNSEvent:"), nSEvent)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZHIDEventFilter) UpdateCoordinateTransformIsFlipped(transform corefoundation.CGRect, flipped bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("updateCoordinateTransform:isFlipped:"), transform, flipped)
}

// SPI: undocumented; may change or disappear between OS releases.
func (_VZHIDEventFilterClass VZHIDEventFilterClass) HasEventTranslators() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_VZHIDEventFilterClass.class), objc.Sel("hasEventTranslators"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_VZHIDEventFilterClass VZHIDEventFilterClass) IsEnabled() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_VZHIDEventFilterClass.class), objc.Sel("isEnabled"))
	return rv
}
