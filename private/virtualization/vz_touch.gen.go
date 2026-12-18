// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"sync"

	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VZTouch] class.
var (
	_VZTouchClass     VZTouchClass
	_VZTouchClassOnce sync.Once
)

func getVZTouchClass() VZTouchClass {
	_VZTouchClassOnce.Do(func() {
		_VZTouchClass = VZTouchClass{class: objc.GetClass("_VZTouch")}
	})
	return _VZTouchClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetVZTouchClass returns the class object for _VZTouch.
func GetVZTouchClass() VZTouchClass {
	return getVZTouchClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type VZTouchClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (vc VZTouchClass) Class() objc.Class {
	return vc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (vc VZTouchClass) Alloc() VZTouch {
	rv := objc.SendIfResponds[VZTouch](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [VZTouch.Index]
//   - [VZTouch.Location]
//   - [VZTouch.Phase]
//   - [VZTouch.SwipeAim]
//   - [VZTouch.Timestamp]
//   - [VZTouch.InitWithViewIndexPhaseLocationSwipeAimTimestamp]
type VZTouch struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZTouchFromID constructs a [VZTouch] from an objc.ID.
func VZTouchFromID(id objc.ID) VZTouch {
	return VZTouch{objectivec.Object{ID: id}}
}

// Ensure VZTouch implements IVZTouch.
var _ IVZTouch = VZTouch{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [VZTouch] class.
//
// # Methods
//
//   - [IVZTouch.Index]
//   - [IVZTouch.Location]
//   - [IVZTouch.Phase]
//   - [IVZTouch.SwipeAim]
//   - [IVZTouch.Timestamp]
//   - [IVZTouch.InitWithViewIndexPhaseLocationSwipeAimTimestamp]
type IVZTouch interface {
	objectivec.IObject

	// Topic: Methods

	Index() byte
	Location() corefoundation.CGPoint
	Phase() int64
	SwipeAim() int64
	Timestamp() float64
	InitWithViewIndexPhaseLocationSwipeAimTimestamp(view objectivec.IObject, index byte, phase int64, location corefoundation.CGPoint, aim int64, timestamp float64) VZTouch
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (v VZTouch) Init() VZTouch {
	rv := objc.SendIfResponds[VZTouch](v.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (v VZTouch) Autorelease() VZTouch {
	rv := objc.SendIfResponds[VZTouch](v.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewVZTouch creates a new VZTouch instance.
func NewVZTouch() VZTouch {
	class := getVZTouchClass()
	rv := objc.SendIfResponds[VZTouch](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewVZTouchWithViewIndexPhaseLocationSwipeAimTimestamp(view objectivec.IObject, index byte, phase int64, location corefoundation.CGPoint, aim int64, timestamp float64) VZTouch {
	instance := getVZTouchClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithView:index:phase:location:swipeAim:timestamp:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VZTouch{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithView:index:phase:location:swipeAim:timestamp:"), view, index, phase, location, aim, timestamp)
	return VZTouchFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZTouch) InitWithViewIndexPhaseLocationSwipeAimTimestamp(view objectivec.IObject, index byte, phase int64, location corefoundation.CGPoint, aim int64, timestamp float64) VZTouch {
	rv := objc.SendIfResponds[VZTouch](v.ID, objc.Sel("initWithView:index:phase:location:swipeAim:timestamp:"), view, index, phase, location, aim, timestamp)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZTouch) Index() byte {
	rv := objc.SendIfResponds[byte](v.ID, objc.Sel("index"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZTouch) Location() corefoundation.CGPoint {
	rv := objc.SendIfResponds[corefoundation.CGPoint](v.ID, objc.Sel("location"))
	return corefoundation.CGPoint(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZTouch) Phase() int64 {
	rv := objc.SendIfResponds[int64](v.ID, objc.Sel("phase"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZTouch) SwipeAim() int64 {
	rv := objc.SendIfResponds[int64](v.ID, objc.Sel("swipeAim"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZTouch) Timestamp() float64 {
	rv := objc.SendIfResponds[float64](v.ID, objc.Sel("timestamp"))
	return rv
}
