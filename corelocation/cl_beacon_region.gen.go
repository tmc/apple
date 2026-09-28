// Code generated from Apple documentation for CoreLocation. DO NOT EDIT.

package corelocation

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
)

// The class instance for the [CLBeaconRegion] class.
var (
	_CLBeaconRegionClass     CLBeaconRegionClass
	_CLBeaconRegionClassOnce sync.Once
)

func getCLBeaconRegionClass() CLBeaconRegionClass {
	_CLBeaconRegionClassOnce.Do(func() {
		_CLBeaconRegionClass = CLBeaconRegionClass{class: objc.GetClass("CLBeaconRegion")}
	})
	return _CLBeaconRegionClass
}

// GetCLBeaconRegionClass returns the class object for CLBeaconRegion.
func GetCLBeaconRegionClass() CLBeaconRegionClass {
	return getCLBeaconRegionClass()
}

type CLBeaconRegionClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc CLBeaconRegionClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc CLBeaconRegionClass) Alloc() CLBeaconRegion {
	rv := objc.Send[CLBeaconRegion](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

// A region for detecting the presence of iBeacon devices.
//
// # Overview
//
// A [CLBeaconRegion] object defines a region that you use to detect Bluetooth
// beacons conforming to the iBeacon specification. In contrast to a
// [CLCircularRegion] that centers on a geographic location, a
// [CLBeaconRegion] focuses on an iBeacon with specific identifying
// characteristics, which you provide. When a matching device comes in range,
// Core Location notifies your app.
//
// You monitor beacon regions in two ways. To detect when a beacon is in
// range, use the [startMonitoring(for:)] method of your location manager
// object. After detecting a beacon, call the [startRangingBeacons(in:)]
// method to determine the relative distance to that beacon.
//
// When detecting an iBeacon, you need to specify the
// [CLBeaconRegion.ProximityUUID], [CLBeaconRegion.Major], and
// [CLBeaconRegion.Minor] values that you programmed into the beacon hardware.
// You use the values to identify your beacons uniquely, and you can specify a
// subset of values to detect multiple beacons. The
// [CLBeaconRegion.ProximityUUID] property is typically the same for all of
// the beacons in your installation. Use the [CLBeaconRegion.Major] and
// [CLBeaconRegion.Minor] values to distinguish among different beacons in
// your installation.
//
// If you want to configure the current iOS device as a Bluetooth beacon,
// create a beacon region with the appropriate identifying information. You
// can then call the [peripheralData(withMeasuredPower:)] method of the region
// to get a dictionary that you can use to advertise the device with the Core
// Bluetooth framework. For more information about using that framework to
// advertise the device as a beacon, see [Turning an iOS device into an
// iBeacon device].
//
// For information about how to detect beacons, see [Determining the proximity
// to an iBeacon device].
//
// # Getting the beacon identity
//
//   - [CLBeaconRegion.UUID]: The UUID value from the beacon identity constraint that defines the beacon region.
//   - [CLBeaconRegion.Major]: The major value from the beacon identity constraint that defines the beacon region.
//   - [CLBeaconRegion.Minor]: The minor value from the beacon identity constraint that defines the beacon region.
//   - [CLBeaconRegion.BeaconIdentityConstraint]: The beacon identity constraint that defines the beacon region.
//
// # Specifying when to send notifications
//
//   - [CLBeaconRegion.NotifyEntryStateOnDisplay]: A Boolean value that indicates whether Core Location sends beacon notifications when the device’s display is on.
//   - [CLBeaconRegion.SetNotifyEntryStateOnDisplay]
//
// # Deprecated
//
//   - [CLBeaconRegion.ProximityUUID]: The unique ID of the beacons you’re targeting.
//
// See: https://developer.apple.com/documentation/CoreLocation/CLBeaconRegion
//
// [Determining the proximity to an iBeacon device]: https://developer.apple.com/documentation/CoreLocation/determining-the-proximity-to-an-ibeacon-device
// [Turning an iOS device into an iBeacon device]: https://developer.apple.com/documentation/CoreLocation/turning-an-ios-device-into-an-ibeacon-device
// [peripheralData(withMeasuredPower:)]: https://developer.apple.com/documentation/CoreLocation/CLBeaconRegion/peripheralData(withMeasuredPower:)
// [startMonitoring(for:)]: https://developer.apple.com/documentation/CoreLocation/CLLocationManager/startMonitoring(for:)
// [startRangingBeacons(in:)]: https://developer.apple.com/documentation/CoreLocation/CLLocationManager/startRangingBeacons(in:)
type CLBeaconRegion struct {
	CLRegion
}

// CLBeaconRegionFromID constructs a [CLBeaconRegion] from an objc.ID.
//
// A region for detecting the presence of iBeacon devices.
func CLBeaconRegionFromID(id objc.ID) CLBeaconRegion {
	return CLBeaconRegion{CLRegion: CLRegionFromID(id)}
}

// NOTE: CLBeaconRegion adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [CLBeaconRegion] class.
//
// # Getting the beacon identity
//
//   - [ICLBeaconRegion.UUID]: The UUID value from the beacon identity constraint that defines the beacon region.
//   - [ICLBeaconRegion.Major]: The major value from the beacon identity constraint that defines the beacon region.
//   - [ICLBeaconRegion.Minor]: The minor value from the beacon identity constraint that defines the beacon region.
//   - [ICLBeaconRegion.BeaconIdentityConstraint]: The beacon identity constraint that defines the beacon region.
//
// # Specifying when to send notifications
//
//   - [ICLBeaconRegion.NotifyEntryStateOnDisplay]: A Boolean value that indicates whether Core Location sends beacon notifications when the device’s display is on.
//   - [ICLBeaconRegion.SetNotifyEntryStateOnDisplay]
//
// # Deprecated
//
//   - [ICLBeaconRegion.ProximityUUID]: The unique ID of the beacons you’re targeting.
//
// See: https://developer.apple.com/documentation/CoreLocation/CLBeaconRegion
type ICLBeaconRegion interface {
	ICLRegion

	// Topic: Getting the beacon identity

	// The UUID value from the beacon identity constraint that defines the beacon region.
	UUID() foundation.NSUUID
	// The major value from the beacon identity constraint that defines the beacon region.
	Major() foundation.NSNumber
	// The minor value from the beacon identity constraint that defines the beacon region.
	Minor() foundation.NSNumber
	// The beacon identity constraint that defines the beacon region.
	BeaconIdentityConstraint() ICLBeaconIdentityConstraint

	// Topic: Specifying when to send notifications

	// A Boolean value that indicates whether Core Location sends beacon notifications when the device’s display is on.
	NotifyEntryStateOnDisplay() bool
	SetNotifyEntryStateOnDisplay(value bool)

	// Topic: Deprecated

	// The unique ID of the beacons you’re targeting.
	ProximityUUID() foundation.NSUUID
}

// Init initializes the instance.
func (b CLBeaconRegion) Init() CLBeaconRegion {
	rv := objc.Send[CLBeaconRegion](b.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (b CLBeaconRegion) Autorelease() CLBeaconRegion {
	rv := objc.Send[CLBeaconRegion](b.ID, objc.Sel("autorelease"))
	return rv
}

// NewCLBeaconRegion creates a new CLBeaconRegion instance.
func NewCLBeaconRegion() CLBeaconRegion {
	class := getCLBeaconRegionClass()
	rv := objc.Send[CLBeaconRegion](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// Deprecated: Use [NewCLBeaconRegion] instead.
//
//go:fix inline
func NewBeaconRegion() CLBeaconRegion {
	return NewCLBeaconRegion()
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
func NewCLBeaconRegionCircularRegionWithCenterRadiusIdentifier(center CLLocationCoordinate2D, radius CLLocationDistance, identifier string) CLBeaconRegion {
	instance := getCLBeaconRegionClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initCircularRegionWithCenter:radius:identifier:"), center, radius, objc.String(identifier))
	return CLBeaconRegionFromID(rv)
}

// Deprecated: Use [NewCLBeaconRegionCircularRegionWithCenterRadiusIdentifier] instead.
//
//go:fix inline
func NewBeaconRegionCircularRegionWithCenterRadiusIdentifier(center CLLocationCoordinate2D, radius CLLocationDistance, identifier string) CLBeaconRegion {
	return NewCLBeaconRegionCircularRegionWithCenterRadiusIdentifier(center, radius, identifier)
}

// Creates and returns a region object that targets beacons that satisfy the
// specified beacon identity constraints.
//
// beaconIdentityConstraint: A [CLBeaconIdentityConstraint] that describes the characteristics of
// beacons for the framework to target.
//
// identifier: A unique identifier to associate with the returned region object. You use
// this identifier to differentiate regions within your app. This value
// can’t be `nil`.
//
// See: https://developer.apple.com/documentation/CoreLocation/CLBeaconRegion/init(beaconIdentityConstraint:identifier:)
func NewCLBeaconRegionWithBeaconIdentityConstraintIdentifier(beaconIdentityConstraint ICLBeaconIdentityConstraint, identifier string) CLBeaconRegion {
	instance := getCLBeaconRegionClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithBeaconIdentityConstraint:identifier:"), beaconIdentityConstraint, objc.String(identifier))
	return CLBeaconRegionFromID(rv)
}

// Deprecated: Use [NewCLBeaconRegionWithBeaconIdentityConstraintIdentifier] instead.
//
//go:fix inline
func NewBeaconRegionWithBeaconIdentityConstraintIdentifier(beaconIdentityConstraint ICLBeaconIdentityConstraint, identifier string) CLBeaconRegion {
	return NewCLBeaconRegionWithBeaconIdentityConstraintIdentifier(beaconIdentityConstraint, identifier)
}

// See: https://developer.apple.com/documentation/CoreLocation/CLRegion/init(coder:)
func NewCLBeaconRegionWithCoder(coder foundation.INSCoder) CLBeaconRegion {
	instance := getCLBeaconRegionClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return CLBeaconRegionFromID(rv)
}

// Deprecated: Use [NewCLBeaconRegionWithCoder] instead.
//
//go:fix inline
func NewBeaconRegionWithCoder(coder foundation.INSCoder) CLBeaconRegion {
	return NewCLBeaconRegionWithCoder(coder)
}

// Creates and returns a region object that targets a beacon with the
// specified UUID.
//
// proximityUUID: The unique ID of the beacons you’re targeting. This value can’t be
// `nil`.
//
// identifier: A unique identifier to associate with the returned region object. You use
// this identifier to differentiate regions within your app. This value
// can’t be `nil`.
//
// # Return Value
//
// An initialized beacon region object.
//
// # Discussion
//
// This method creates a region that results in the reporting of all beacons
// with the specified `proximityUUID` value. The system ignores the
// [CLBeaconRegion.Major] and [CLBeaconRegion.Minor] values of the beacons.
//
// See: https://developer.apple.com/documentation/CoreLocation/CLBeaconRegion/init(proximityUUID:identifier:)
func NewCLBeaconRegionWithProximityUUIDIdentifier(proximityUUID foundation.NSUUID, identifier string) CLBeaconRegion {
	instance := getCLBeaconRegionClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithProximityUUID:identifier:"), proximityUUID, objc.String(identifier))
	return CLBeaconRegionFromID(rv)
}

// Deprecated: Use [NewCLBeaconRegionWithProximityUUIDIdentifier] instead.
//
//go:fix inline
func NewBeaconRegionWithProximityUUIDIdentifier(proximityUUID foundation.NSUUID, identifier string) CLBeaconRegion {
	return NewCLBeaconRegionWithProximityUUIDIdentifier(proximityUUID, identifier)
}

// Creates and returns a region object that targets a beacon with the
// specified proximity ID and major value.
//
// proximityUUID: The unique ID of the beacons you’re targeting. This value can’t be
// `nil`.
//
// major: The major value that you use to identify one or more beacons.
//
// identifier: A unique identifier to associate with the returned region object. You use
// this identifier to differentiate regions within your app. This value
// can’t be `nil`.
//
// # Return Value
//
// An initialized beacon region object.
//
// # Discussion
//
// This method creates a region that reports all beacons with the specified
// `proximityUUID` and `major` values. The system ignores the beacon’s
// [CLBeaconRegion.Minor] value.
//
// See: https://developer.apple.com/documentation/CoreLocation/CLBeaconRegion/init(proximityUUID:major:identifier:)
func NewCLBeaconRegionWithProximityUUIDMajorIdentifier(proximityUUID foundation.NSUUID, major CLBeaconMajorValue, identifier string) CLBeaconRegion {
	instance := getCLBeaconRegionClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithProximityUUID:major:identifier:"), proximityUUID, major, objc.String(identifier))
	return CLBeaconRegionFromID(rv)
}

// Deprecated: Use [NewCLBeaconRegionWithProximityUUIDMajorIdentifier] instead.
//
//go:fix inline
func NewBeaconRegionWithProximityUUIDMajorIdentifier(proximityUUID foundation.NSUUID, major CLBeaconMajorValue, identifier string) CLBeaconRegion {
	return NewCLBeaconRegionWithProximityUUIDMajorIdentifier(proximityUUID, major, identifier)
}

// Creates and returns a region object that targets a beacon with the
// specified proximity ID, major value, and minor value.
//
// proximityUUID: The proximity ID of the beacon you’re targeting. This value can’t be
// `nil`.
//
// major: The major value that you use to identify one or more beacons.
//
// minor: The minor value that you use to identify a specific beacon.
//
// identifier: A unique identifier to associate with the returned region object. You use
// this identifier to differentiate regions within your app. This value
// can’t be `nil`.
//
// # Return Value
//
// An initialized beacon region object.
//
// # Discussion
//
// This method creates a region that reports the beacon with the specified
// `proximityUUID`, `major`, and `minor` values.
//
// See: https://developer.apple.com/documentation/CoreLocation/CLBeaconRegion/init(proximityUUID:major:minor:identifier:)
func NewCLBeaconRegionWithProximityUUIDMajorMinorIdentifier(proximityUUID foundation.NSUUID, major CLBeaconMajorValue, minor CLBeaconMinorValue, identifier string) CLBeaconRegion {
	instance := getCLBeaconRegionClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithProximityUUID:major:minor:identifier:"), proximityUUID, major, minor, objc.String(identifier))
	return CLBeaconRegionFromID(rv)
}

// Deprecated: Use [NewCLBeaconRegionWithProximityUUIDMajorMinorIdentifier] instead.
//
//go:fix inline
func NewBeaconRegionWithProximityUUIDMajorMinorIdentifier(proximityUUID foundation.NSUUID, major CLBeaconMajorValue, minor CLBeaconMinorValue, identifier string) CLBeaconRegion {
	return NewCLBeaconRegionWithProximityUUIDMajorMinorIdentifier(proximityUUID, major, minor, identifier)
}

// Creates and returns a region object that targets beacons with the specified
// UUID.
//
// uuid: A
// https://developer.apple.com/documentation/foundation/nsuuid/1574571-uuid
// that identifies the beacons to target.
//
// identifier: A unique identifier to associate with the returned region object. You use
// this identifier to differentiate regions within your app. This value
// can’t be `nil.`
//
// See: https://developer.apple.com/documentation/CoreLocation/CLBeaconRegion/init(uuid:identifier:)
func NewCLBeaconRegionWithUUIDIdentifier(uuid foundation.NSUUID, identifier string) CLBeaconRegion {
	instance := getCLBeaconRegionClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithUUID:identifier:"), uuid, objc.String(identifier))
	return CLBeaconRegionFromID(rv)
}

// Deprecated: Use [NewCLBeaconRegionWithUUIDIdentifier] instead.
//
//go:fix inline
func NewBeaconRegionWithUUIDIdentifier(uuid foundation.NSUUID, identifier string) CLBeaconRegion {
	return NewCLBeaconRegionWithUUIDIdentifier(uuid, identifier)
}

// Creates and returns a region object that targets beacons with the specified
// UUID and major value.
//
// uuid: A
// https://developer.apple.com/documentation/foundation/nsuuid/1574571-uuid
// that identifies the beacons to target.
//
// major: The [CLBeaconMajorValue] that characterizes beacons for this region to
// target.
//
// identifier: A unique identifier to associate with the returned region object. You use
// this identifier to differentiate regions within your app. This value
// can’t be `nil.`
//
// See: https://developer.apple.com/documentation/CoreLocation/CLBeaconRegion/init(uuid:major:identifier:)
func NewCLBeaconRegionWithUUIDMajorIdentifier(uuid foundation.NSUUID, major CLBeaconMajorValue, identifier string) CLBeaconRegion {
	instance := getCLBeaconRegionClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithUUID:major:identifier:"), uuid, major, objc.String(identifier))
	return CLBeaconRegionFromID(rv)
}

// Deprecated: Use [NewCLBeaconRegionWithUUIDMajorIdentifier] instead.
//
//go:fix inline
func NewBeaconRegionWithUUIDMajorIdentifier(uuid foundation.NSUUID, major CLBeaconMajorValue, identifier string) CLBeaconRegion {
	return NewCLBeaconRegionWithUUIDMajorIdentifier(uuid, major, identifier)
}

// Creates and returns a region object that targets beacons with the specified
// UUID, and major and minor values.
//
// uuid: A
// https://developer.apple.com/documentation/foundation/nsuuid/1574571-uuid
// that identifies the beacons to target.
//
// major: The [CLBeaconMajorValue] that characterizes beacons for this region to
// target.
//
// minor: The [CLBeaconMinorValue] that characterizes beacons for this region to
// target.
//
// identifier: A unique identifier to associate with the returned region object. You use
// this identifier to differentiate regions within your app. This value
// can’t be `nil.`
//
// See: https://developer.apple.com/documentation/CoreLocation/CLBeaconRegion/init(uuid:major:minor:identifier:)
func NewCLBeaconRegionWithUUIDMajorMinorIdentifier(uuid foundation.NSUUID, major CLBeaconMajorValue, minor CLBeaconMinorValue, identifier string) CLBeaconRegion {
	instance := getCLBeaconRegionClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithUUID:major:minor:identifier:"), uuid, major, minor, objc.String(identifier))
	return CLBeaconRegionFromID(rv)
}

// Deprecated: Use [NewCLBeaconRegionWithUUIDMajorMinorIdentifier] instead.
//
//go:fix inline
func NewBeaconRegionWithUUIDMajorMinorIdentifier(uuid foundation.NSUUID, major CLBeaconMajorValue, minor CLBeaconMinorValue, identifier string) CLBeaconRegion {
	return NewCLBeaconRegionWithUUIDMajorMinorIdentifier(uuid, major, minor, identifier)
}

// The UUID value from the beacon identity constraint that defines the beacon
// region.
//
// # Discussion
//
// Typically, the UUID is unique to your company and is the same for all of
// the beacons that you install. Use the [CLBeaconRegion.Major] and
// [CLBeaconRegion.Minor] values to differentiate the beacons in your
// installation.
//
// See: https://developer.apple.com/documentation/CoreLocation/CLBeaconRegion/uuid
func (b CLBeaconRegion) UUID() foundation.NSUUID {
	rv := objc.Send[objc.ID](b.ID, objc.Sel("UUID"))
	return foundation.NSUUIDFromID(objc.ID(rv))
}

// The major value from the beacon identity constraint that defines the beacon
// region.
//
// # Discussion
//
// If you don’t specify a [major] value for the beacon, the value of this
// property is `nil`. Operations that compare a beacon’s identity
// characteristics with the constraint’s characteristics ignore the `major`
// value if this property is `nil`.
//
// See: https://developer.apple.com/documentation/CoreLocation/CLBeaconRegion/major
//
// [major]: https://developer.apple.com/documentation/CoreLocation/CLBeaconIdentityConstraint/major
func (b CLBeaconRegion) Major() foundation.NSNumber {
	rv := objc.Send[objc.ID](b.ID, objc.Sel("major"))
	return foundation.NSNumberFromID(objc.ID(rv))
}

// The minor value from the beacon identity constraint that defines the beacon
// region.
//
// # Discussion
//
// If you don’t specify a `minor` value for the beacon, the value of this
// property is `nil`. Operations that compare a beacon’s identity
// characteristics with the constraint’s characteristics ignore the `minor`
// value if this property is `nil`.
//
// See: https://developer.apple.com/documentation/CoreLocation/CLBeaconRegion/minor
func (b CLBeaconRegion) Minor() foundation.NSNumber {
	rv := objc.Send[objc.ID](b.ID, objc.Sel("minor"))
	return foundation.NSNumberFromID(objc.ID(rv))
}

// The beacon identity constraint that defines the beacon region.
//
// See: https://developer.apple.com/documentation/CoreLocation/CLBeaconRegion/beaconIdentityConstraint
func (b CLBeaconRegion) BeaconIdentityConstraint() ICLBeaconIdentityConstraint {
	rv := objc.Send[objc.ID](b.ID, objc.Sel("beaconIdentityConstraint"))
	return CLBeaconIdentityConstraintFromID(objc.ID(rv))
}

// A Boolean value that indicates whether Core Location sends beacon
// notifications when the device’s display is on.
//
// # Discussion
//
// When you set this to true, the location manager sends beacon notifications
// when the user turns on the display and the device is already inside the
// region. These are notifications the framework sends even if your app
// isn’t running. In that situation, the system launches your app into the
// background so that it can handle the notifications. In both situations, the
// location manager calls the [LocationManagerDidDetermineStateForRegion]
// method of its delegate object.
//
// The default value for this property is false.
//
// See: https://developer.apple.com/documentation/CoreLocation/CLBeaconRegion/notifyEntryStateOnDisplay
func (b CLBeaconRegion) NotifyEntryStateOnDisplay() bool {
	rv := objc.Send[bool](b.ID, objc.Sel("notifyEntryStateOnDisplay"))
	return rv
}
func (b CLBeaconRegion) SetNotifyEntryStateOnDisplay(value bool) {
	objc.Send[struct{}](b.ID, objc.Sel("setNotifyEntryStateOnDisplay:"), value)
}

// The unique ID of the beacons you’re targeting.
//
// # Discussion
//
// Typically, the UUID is unique to your company and is the same for all of
// the beacons that you install. Use the [CLBeaconRegion.Major] and
// [CLBeaconRegion.Minor] values to differentiate the beacons in your
// installation.
//
// See: https://developer.apple.com/documentation/CoreLocation/CLBeaconRegion/proximityUUID
func (b CLBeaconRegion) ProximityUUID() foundation.NSUUID {
	rv := objc.Send[objc.ID](b.ID, objc.Sel("proximityUUID"))
	return foundation.NSUUIDFromID(objc.ID(rv))
}
