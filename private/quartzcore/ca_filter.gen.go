// Code generated from Apple documentation for QuartzCore. DO NOT EDIT.

package quartzcore

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [CAFilter] class.
var (
	_CAFilterClass     CAFilterClass
	_CAFilterClassOnce sync.Once
)

func getCAFilterClass() CAFilterClass {
	_CAFilterClassOnce.Do(func() {
		_CAFilterClass = CAFilterClass{class: objc.GetClass("CAFilter")}
	})
	return _CAFilterClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetCAFilterClass returns the class object for CAFilter.
func GetCAFilterClass() CAFilterClass {
	return getCAFilterClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type CAFilterClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (cc CAFilterClass) Class() objc.Class {
	return cc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (cc CAFilterClass) Alloc() CAFilter {
	rv := objc.SendIfResponds[CAFilter](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
type CAFilter struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CAFilterFromID constructs a [CAFilter] from an objc.ID.
func CAFilterFromID(id objc.ID) CAFilter {
	return CAFilter{objectivec.Object{ID: id}}
}

// Ensure CAFilter implements ICAFilter.
var _ ICAFilter = CAFilter{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [CAFilter] class.
type ICAFilter interface {
	objectivec.IObject
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (c CAFilter) Init() CAFilter {
	rv := objc.SendIfResponds[CAFilter](c.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (c CAFilter) Autorelease() CAFilter {
	rv := objc.SendIfResponds[CAFilter](c.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewCAFilter creates a new CAFilter instance.
func NewCAFilter() CAFilter {
	class := getCAFilterClass()
	rv := objc.SendIfResponds[CAFilter](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_CAFilterClass CAFilterClass) FilterWithType(type_ string) CAFilter {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_CAFilterClass.class), objc.Sel("filterWithType:"), objc.String(type_))
	return CAFilterFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (_CAFilterClass CAFilterClass) FilterWithName(name string) CAFilter {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_CAFilterClass.class), objc.Sel("filterWithName:"), objc.String(name))
	return CAFilterFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (_CAFilterClass CAFilterClass) FilterTypes() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_CAFilterClass.class), objc.Sel("filterTypes"))
	return foundation.NSArrayFromID(rv)
}
