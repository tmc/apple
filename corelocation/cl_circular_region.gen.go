// Code generated from Apple documentation for CoreLocation. DO NOT EDIT.

package corelocation

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
)

// The class instance for the [CLCircularRegion] class.
var (
	_CLCircularRegionClass     CLCircularRegionClass
	_CLCircularRegionClassOnce sync.Once
)

func getCLCircularRegionClass() CLCircularRegionClass {
	_CLCircularRegionClassOnce.Do(func() {
		_CLCircularRegionClass = CLCircularRegionClass{class: objc.GetClass("CLCircularRegion")}
	})
	return _CLCircularRegionClass
}

// GetCLCircularRegionClass returns the class object for CLCircularRegion.
func GetCLCircularRegionClass() CLCircularRegionClass {
	return getCLCircularRegionClass()
}

type CLCircularRegionClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc CLCircularRegionClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc CLCircularRegionClass) Alloc() CLCircularRegion {
	rv := objc.Send[CLCircularRegion](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

// A circular geographic region that a center point and radius deine.
//
// # Overview
//
// The [CLCircularRegion] class defines the location and boundaries for a
// circular geographic region. You can use instances of this class to define
// geofences for a specific location. The crossing of a geofence’s boundary
// causes the location manager to notify its delegate.
//
// See: https://developer.apple.com/documentation/CoreLocation/CLCircularRegion
type CLCircularRegion struct {
	CLRegion
}

// CLCircularRegionFromID constructs a [CLCircularRegion] from an objc.ID.
//
// A circular geographic region that a center point and radius deine.
func CLCircularRegionFromID(id objc.ID) CLCircularRegion {
	return CLCircularRegion{CLRegion: CLRegionFromID(id)}
}

// NOTE: CLCircularRegion adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [CLCircularRegion] class.
//
// See: https://developer.apple.com/documentation/CoreLocation/CLCircularRegion
type ICLCircularRegion interface {
	ICLRegion
}

// Init initializes the instance.
func (c CLCircularRegion) Init() CLCircularRegion {
	rv := objc.Send[CLCircularRegion](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c CLCircularRegion) Autorelease() CLCircularRegion {
	rv := objc.Send[CLCircularRegion](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewCLCircularRegion creates a new CLCircularRegion instance.
func NewCLCircularRegion() CLCircularRegion {
	class := getCLCircularRegionClass()
	rv := objc.Send[CLCircularRegion](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// Deprecated: Use [NewCLCircularRegion] instead.
//
//go:fix inline
func NewCircularRegion() CLCircularRegion {
	return NewCLCircularRegion()
}

// Initializes and returns a region object defining a circular area.
//
// center: The center point of the region.
//
// radius: The distance (measured in meters) from the center point that marks the
// boundary of the region.
//
// identifier: A unique identifier to associate with the region object. You use this
// identifier to differentiate regions within your application. This value
// must not be `nil`.
//
// # Return Value
//
// An initialized region object.
//
// # Discussion
//
// In iOS, use a [CLCircularRegion] object to manage geographic regions.
//
// See: https://developer.apple.com/documentation/CoreLocation/CLRegion/init(circularRegionWithCenter:radius:identifier:)
func NewCLCircularRegionCircularRegionWithCenterRadiusIdentifier(center CLLocationCoordinate2D, radius CLLocationDistance, identifier string) CLCircularRegion {
	instance := getCLCircularRegionClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initCircularRegionWithCenter:radius:identifier:"), center, radius, objc.String(identifier))
	return CLCircularRegionFromID(rv)
}

// Deprecated: Use [NewCLCircularRegionCircularRegionWithCenterRadiusIdentifier] instead.
//
//go:fix inline
func NewCircularRegionCircularRegionWithCenterRadiusIdentifier(center CLLocationCoordinate2D, radius CLLocationDistance, identifier string) CLCircularRegion {
	return NewCLCircularRegionCircularRegionWithCenterRadiusIdentifier(center, radius, identifier)
}

// Creates and returns a region object defining a circular geographic area.
//
// center: The center point of the geographic region to monitor.
//
// radius: The distance (measured in meters) from the center point of the geographic
// region to the edge of the circular boundary.
//
// identifier: A unique identifier to associate with the region object. You use this
// identifier to differentiate regions within your app. This value can’t be
// `nil`.
//
// # Return Value
//
// An initialized region object.
//
// # Discussion
//
// When defining a geographic region, remember that the location manager
// doesn’t generate notifications immediately upon crossing a region
// boundary. Instead, it applies time and distance criteria to ensure that the
// crossing is intentional and needs to trigger a notification. So choose a
// center point and radius that are appropriate and give you enough time to
// alert the user. For more information, see the information about region
// monitoring in [Location and Maps Programming Guide].
//
// See: https://developer.apple.com/documentation/CoreLocation/CLCircularRegion/init(center:radius:identifier:)
//
// [Location and Maps Programming Guide]: https://developer.apple.com/library/archive/documentation/UserExperience/Conceptual/LocationAwarenessPG/Introduction/Introduction.html#//apple_ref/doc/uid/TP40009497
func NewCLCircularRegionWithCenterRadiusIdentifier(center CLLocationCoordinate2D, radius CLLocationDistance, identifier string) CLCircularRegion {
	instance := getCLCircularRegionClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithCenter:radius:identifier:"), center, radius, objc.String(identifier))
	return CLCircularRegionFromID(rv)
}

// Deprecated: Use [NewCLCircularRegionWithCenterRadiusIdentifier] instead.
//
//go:fix inline
func NewCircularRegionWithCenterRadiusIdentifier(center CLLocationCoordinate2D, radius CLLocationDistance, identifier string) CLCircularRegion {
	return NewCLCircularRegionWithCenterRadiusIdentifier(center, radius, identifier)
}

// See: https://developer.apple.com/documentation/CoreLocation/CLRegion/init(coder:)
func NewCLCircularRegionWithCoder(coder foundation.INSCoder) CLCircularRegion {
	instance := getCLCircularRegionClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return CLCircularRegionFromID(rv)
}

// Deprecated: Use [NewCLCircularRegionWithCoder] instead.
//
//go:fix inline
func NewCircularRegionWithCoder(coder foundation.INSCoder) CLCircularRegion {
	return NewCLCircularRegionWithCoder(coder)
}
