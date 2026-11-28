// Code generated from Apple documentation for CoreLocation. DO NOT EDIT.

package corelocation

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [CLPlacemark] class.
var (
	_CLPlacemarkClass     CLPlacemarkClass
	_CLPlacemarkClassOnce sync.Once
)

func getCLPlacemarkClass() CLPlacemarkClass {
	_CLPlacemarkClassOnce.Do(func() {
		_CLPlacemarkClass = CLPlacemarkClass{class: objc.GetClass("CLPlacemark")}
	})
	return _CLPlacemarkClass
}

// GetCLPlacemarkClass returns the class object for CLPlacemark.
func GetCLPlacemarkClass() CLPlacemarkClass {
	return getCLPlacemarkClass()
}

type CLPlacemarkClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc CLPlacemarkClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc CLPlacemarkClass) Alloc() CLPlacemark {
	rv := objc.Send[CLPlacemark](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

// A user-friendly description of a geographic coordinate, often containing
// the name of the place, its address, and other relevant information.
//
// # Overview
//
// A [CLPlacemark] object stores placemark data for a given latitude and
// longitude. Placemark data includes information such as the country or
// region, state, city, and street address associated with the specified
// coordinate. It can also include points of interest and geographically
// related data.
//
// When you reverse geocode a geographic coordinate using a [CLGeocoder]
// object, you receive a [CLPlacemark] object containing the descriptive
// information for that location. You can also create [CLPlacemark] object and
// fill it with address information yourself, which you might do when you want
// to determine the geographic coordinate associated with the location.
//
// # Getting the placemark’s location
//
//   - [CLPlacemark.Location]: The location object containing latitude and longitude information.
//   - [CLPlacemark.Region]: The geographic region associated with the placemark.
//
// # Getting the placemark name
//
//   - [CLPlacemark.Name]: The name of the placemark.
//
// # Getting the placemark details
//
//   - [CLPlacemark.Thoroughfare]: The street address associated with the placemark.
//   - [CLPlacemark.SubThoroughfare]: Additional street-level information for the placemark.
//   - [CLPlacemark.Locality]: The city associated with the placemark.
//   - [CLPlacemark.SubLocality]: Additional city-level information for the placemark.
//   - [CLPlacemark.AdministrativeArea]: The state or province associated with the placemark.
//   - [CLPlacemark.SubAdministrativeArea]: Additional administrative area information for the placemark.
//   - [CLPlacemark.PostalCode]: The postal code associated with the placemark.
//
// # Getting the placemark’s country
//
//   - [CLPlacemark.ISOcountryCode]: The abbreviated country or region name.
//   - [CLPlacemark.Country]: The name of the country or region associated with the placemark.
//
// # Getting the associated contact details
//
//   - [CLPlacemark.PostalAddress]: The postal address associated with the location, formatted for use with the Contacts framework.
//   - [CLPlacemark.AddressDictionary]: A dictionary containing the Address Book keys and values for the placemark.
//
// # Getting landscape information
//
//   - [CLPlacemark.InlandWater]: The name of the inland water body associated with the placemark.
//   - [CLPlacemark.Ocean]: The name of the ocean associated with the placemark.
//
// # Getting points of interest
//
//   - [CLPlacemark.AreasOfInterest]: The relevant areas of interest associated with the placemark.
//
// # Getting the placemark’s time zone
//
//   - [CLPlacemark.TimeZone]: The time zone associated with the placemark.
//
// See: https://developer.apple.com/documentation/CoreLocation/CLPlacemark
type CLPlacemark struct {
	objectivec.Object
}

// CLPlacemarkFromID constructs a [CLPlacemark] from an objc.ID.
//
// A user-friendly description of a geographic coordinate, often containing
// the name of the place, its address, and other relevant information.
func CLPlacemarkFromID(id objc.ID) CLPlacemark {
	return CLPlacemark{objectivec.Object{ID: id}}
}

// NOTE: CLPlacemark adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [CLPlacemark] class.
//
// # Getting the placemark’s location
//
//   - [ICLPlacemark.Location]: The location object containing latitude and longitude information.
//   - [ICLPlacemark.Region]: The geographic region associated with the placemark.
//
// # Getting the placemark name
//
//   - [ICLPlacemark.Name]: The name of the placemark.
//
// # Getting the placemark details
//
//   - [ICLPlacemark.Thoroughfare]: The street address associated with the placemark.
//   - [ICLPlacemark.SubThoroughfare]: Additional street-level information for the placemark.
//   - [ICLPlacemark.Locality]: The city associated with the placemark.
//   - [ICLPlacemark.SubLocality]: Additional city-level information for the placemark.
//   - [ICLPlacemark.AdministrativeArea]: The state or province associated with the placemark.
//   - [ICLPlacemark.SubAdministrativeArea]: Additional administrative area information for the placemark.
//   - [ICLPlacemark.PostalCode]: The postal code associated with the placemark.
//
// # Getting the placemark’s country
//
//   - [ICLPlacemark.ISOcountryCode]: The abbreviated country or region name.
//   - [ICLPlacemark.Country]: The name of the country or region associated with the placemark.
//
// # Getting the associated contact details
//
//   - [ICLPlacemark.PostalAddress]: The postal address associated with the location, formatted for use with the Contacts framework.
//   - [ICLPlacemark.AddressDictionary]: A dictionary containing the Address Book keys and values for the placemark.
//
// # Getting landscape information
//
//   - [ICLPlacemark.InlandWater]: The name of the inland water body associated with the placemark.
//   - [ICLPlacemark.Ocean]: The name of the ocean associated with the placemark.
//
// # Getting points of interest
//
//   - [ICLPlacemark.AreasOfInterest]: The relevant areas of interest associated with the placemark.
//
// # Getting the placemark’s time zone
//
//   - [ICLPlacemark.TimeZone]: The time zone associated with the placemark.
//
// See: https://developer.apple.com/documentation/CoreLocation/CLPlacemark
type ICLPlacemark interface {
	objectivec.IObject

	// Topic: Getting the placemark’s location

	// The location object containing latitude and longitude information.
	Location() ICLLocation
	// The geographic region associated with the placemark.
	Region() ICLRegion

	// Topic: Getting the placemark name

	// The name of the placemark.
	Name() string

	// Topic: Getting the placemark details

	// The street address associated with the placemark.
	Thoroughfare() string
	// Additional street-level information for the placemark.
	SubThoroughfare() string
	// The city associated with the placemark.
	Locality() string
	// Additional city-level information for the placemark.
	SubLocality() string
	// The state or province associated with the placemark.
	AdministrativeArea() string
	// Additional administrative area information for the placemark.
	SubAdministrativeArea() string
	// The postal code associated with the placemark.
	PostalCode() string

	// Topic: Getting the placemark’s country

	// The abbreviated country or region name.
	ISOcountryCode() string
	// The name of the country or region associated with the placemark.
	Country() string

	// Topic: Getting the associated contact details

	// The postal address associated with the location, formatted for use with the Contacts framework.
	PostalAddress() objectivec.IObject
	// A dictionary containing the Address Book keys and values for the placemark.
	AddressDictionary() foundation.INSDictionary

	// Topic: Getting landscape information

	// The name of the inland water body associated with the placemark.
	InlandWater() string
	// The name of the ocean associated with the placemark.
	Ocean() string

	// Topic: Getting points of interest

	// The relevant areas of interest associated with the placemark.
	AreasOfInterest() []string

	// Topic: Getting the placemark’s time zone

	// The time zone associated with the placemark.
	TimeZone() foundation.NSTimeZone

	EncodeWithCoder(coder foundation.INSCoder)
}

// Init initializes the instance.
func (p CLPlacemark) Init() CLPlacemark {
	rv := objc.Send[CLPlacemark](p.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (p CLPlacemark) Autorelease() CLPlacemark {
	rv := objc.Send[CLPlacemark](p.ID, objc.Sel("autorelease"))
	return rv
}

// NewCLPlacemark creates a new CLPlacemark instance.
func NewCLPlacemark() CLPlacemark {
	class := getCLPlacemarkClass()
	rv := objc.Send[CLPlacemark](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// Deprecated: Use [NewCLPlacemark] instead.
//
//go:fix inline
func NewPlacemark() CLPlacemark {
	return NewCLPlacemark()
}

// See: https://developer.apple.com/documentation/CoreLocation/CLPlacemark/init(coder:)
func NewCLPlacemarkWithCoder(coder foundation.INSCoder) CLPlacemark {
	instance := getCLPlacemarkClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return CLPlacemarkFromID(rv)
}

// Deprecated: Use [NewCLPlacemarkWithCoder] instead.
//
//go:fix inline
func NewPlacemarkWithCoder(coder foundation.INSCoder) CLPlacemark {
	return NewCLPlacemarkWithCoder(coder)
}

// See: https://developer.apple.com/documentation/CoreLocation/CLPlacemark/init(location:name:postalAddress:)
func NewCLPlacemarkWithLocationNamePostalAddress(location ICLLocation, name string, postalAddress objectivec.IObject) CLPlacemark {
	rv := objc.Send[objc.ID](objc.ID(getCLPlacemarkClass().class), objc.Sel("placemarkWithLocation:name:postalAddress:"), location, objc.String(name), postalAddress)
	return CLPlacemarkFromID(rv)
}

// Deprecated: Use [NewCLPlacemarkWithLocationNamePostalAddress] instead.
//
//go:fix inline
func NewPlacemarkWithLocationNamePostalAddress(location ICLLocation, name string, postalAddress objectivec.IObject) CLPlacemark {
	return NewCLPlacemarkWithLocationNamePostalAddress(location, name, postalAddress)
}

// Initializes and returns a placemark object from another placemark object.
//
// placemark: The placemark object to use as the source of the data for the new object.
//
// # Return Value
//
// An initialized placemark object.
//
// # Discussion
//
// You can use this method to transfer information from one placemark object
// to another placemark object.
//
// See: https://developer.apple.com/documentation/CoreLocation/CLPlacemark/init(placemark:)
func NewCLPlacemarkWithPlacemark(placemark ICLPlacemark) CLPlacemark {
	instance := getCLPlacemarkClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithPlacemark:"), placemark)
	return CLPlacemarkFromID(rv)
}

// Deprecated: Use [NewCLPlacemarkWithPlacemark] instead.
//
//go:fix inline
func NewPlacemarkWithPlacemark(placemark ICLPlacemark) CLPlacemark {
	return NewCLPlacemarkWithPlacemark(placemark)
}

func (p CLPlacemark) EncodeWithCoder(coder foundation.INSCoder) {
	objc.Send[struct{}](p.ID, objc.Sel("encodeWithCoder:"), coder)
}

// The location object containing latitude and longitude information.
//
// # Discussion
//
// Use this object to initialize the placemark object.
//
// See: https://developer.apple.com/documentation/CoreLocation/CLPlacemark/location
func (p CLPlacemark) Location() ICLLocation {
	rv := objc.Send[objc.ID](p.ID, objc.Sel("location"))
	return CLLocationFromID(objc.ID(rv))
}

// The geographic region associated with the placemark.
//
// See: https://developer.apple.com/documentation/CoreLocation/CLPlacemark/region
func (p CLPlacemark) Region() ICLRegion {
	rv := objc.Send[objc.ID](p.ID, objc.Sel("region"))
	return CLRegionFromID(objc.ID(rv))
}

// The name of the placemark.
//
// See: https://developer.apple.com/documentation/CoreLocation/CLPlacemark/name
func (p CLPlacemark) Name() string {
	rv := objc.Send[objc.ID](p.ID, objc.Sel("name"))
	return foundation.NSStringFromID(rv).String()
}

// The street address associated with the placemark.
//
// # Discussion
//
// The street address contains the street name. For example, if the placemark
// location is Apple’s headquarters, the value for this property would be
// the string “Apple Park Way”.
//
// See: https://developer.apple.com/documentation/CoreLocation/CLPlacemark/thoroughfare
func (p CLPlacemark) Thoroughfare() string {
	rv := objc.Send[objc.ID](p.ID, objc.Sel("thoroughfare"))
	return foundation.NSStringFromID(rv).String()
}

// Additional street-level information for the placemark.
//
// # Discussion
//
// Subthroughfares provide information such as the street number for the
// location. For example, if the placemark location is Apple’s headquarters
// (1 Apple Park Way), the value for this property would be the string
// “1”.
//
// See: https://developer.apple.com/documentation/CoreLocation/CLPlacemark/subThoroughfare
func (p CLPlacemark) SubThoroughfare() string {
	rv := objc.Send[objc.ID](p.ID, objc.Sel("subThoroughfare"))
	return foundation.NSStringFromID(rv).String()
}

// The city associated with the placemark.
//
// # Discussion
//
// If the placemark location is Apple’s headquarters, for example, the value
// for this property would be the string “Cupertino”.
//
// See: https://developer.apple.com/documentation/CoreLocation/CLPlacemark/locality
func (p CLPlacemark) Locality() string {
	rv := objc.Send[objc.ID](p.ID, objc.Sel("locality"))
	return foundation.NSStringFromID(rv).String()
}

// Additional city-level information for the placemark.
//
// # Discussion
//
// This property contains additional information, such as the name of the
// neighborhood or landmark associated with the placemark. It might also refer
// to a common name that’s associated with the location.
//
// See: https://developer.apple.com/documentation/CoreLocation/CLPlacemark/subLocality
func (p CLPlacemark) SubLocality() string {
	rv := objc.Send[objc.ID](p.ID, objc.Sel("subLocality"))
	return foundation.NSStringFromID(rv).String()
}

// The state or province associated with the placemark.
//
// # Discussion
//
// The string in this property can be either the spelled out name of the
// administrative area or its designated abbreviation, if one exists. If the
// placemark location is Apple’s headquarters, for example, the value for
// this property would be the string “CA” or “California”.
//
// See: https://developer.apple.com/documentation/CoreLocation/CLPlacemark/administrativeArea
func (p CLPlacemark) AdministrativeArea() string {
	rv := objc.Send[objc.ID](p.ID, objc.Sel("administrativeArea"))
	return foundation.NSStringFromID(rv).String()
}

// Additional administrative area information for the placemark.
//
// # Discussion
//
// Subadministrative areas typically correspond to counties or other regions
// that are then organized into a larger administrative area or state. For
// example, if the placemark location is Apple’s headquarters, the value for
// this property would be the string “Santa Clara”, which is the county in
// California that contains the city of Cupertino.
//
// See: https://developer.apple.com/documentation/CoreLocation/CLPlacemark/subAdministrativeArea
func (p CLPlacemark) SubAdministrativeArea() string {
	rv := objc.Send[objc.ID](p.ID, objc.Sel("subAdministrativeArea"))
	return foundation.NSStringFromID(rv).String()
}

// The postal code associated with the placemark.
//
// # Discussion
//
// If the placemark location is Apple’s headquarters, for example, the value
// for this property would be the string “95014”.
//
// See: https://developer.apple.com/documentation/CoreLocation/CLPlacemark/postalCode
func (p CLPlacemark) PostalCode() string {
	rv := objc.Send[objc.ID](p.ID, objc.Sel("postalCode"))
	return foundation.NSStringFromID(rv).String()
}

// The abbreviated country or region name.
//
// # Discussion
//
// This string is the standard abbreviation used to refer to the country or
// region. For example, if the placemark location is Apple’s headquarters,
// the value for this property would be the string “US”.
//
// See: https://developer.apple.com/documentation/CoreLocation/CLPlacemark/isoCountryCode
func (p CLPlacemark) ISOcountryCode() string {
	rv := objc.Send[objc.ID](p.ID, objc.Sel("ISOcountryCode"))
	return foundation.NSStringFromID(rv).String()
}

// The name of the country or region associated with the placemark.
//
// # Discussion
//
// If the placemark location is Apple’s headquarters, for example, the value
// for this property would be the string “United States”.
//
// See: https://developer.apple.com/documentation/CoreLocation/CLPlacemark/country
func (p CLPlacemark) Country() string {
	rv := objc.Send[objc.ID](p.ID, objc.Sel("country"))
	return foundation.NSStringFromID(rv).String()
}

// The postal address associated with the location, formatted for use with the
// Contacts framework.
//
// See: https://developer.apple.com/documentation/CoreLocation/CLPlacemark/postalAddress
func (p CLPlacemark) PostalAddress() objectivec.IObject {
	rv := objc.Send[objc.ID](p.ID, objc.Sel("postalAddress"))
	return objectivec.Object{ID: rv}
}

// A dictionary containing the Address Book keys and values for the placemark.
//
// # Discussion
//
// The keys in this dictionary are those defined by the Address Book framework
// and used to access address information for a person. For a list of the
// strings that can be in this dictionary, see the “Address Property”
// constants in [ABPerson].
//
// You can format the contents of this dictionary to get a full address string
// as opposed to building the address yourself. To format the dictionary, use
// the [ABCreateStringWithAddressDictionary(_:_:)] function as described in
// `AddressBookUI Functions`.
//
// See: https://developer.apple.com/documentation/CoreLocation/CLPlacemark/addressDictionary
//
// [ABCreateStringWithAddressDictionary(_:_:)]: https://developer.apple.com/documentation/AddressBookUI/ABCreateStringWithAddressDictionary(_:_:)
func (p CLPlacemark) AddressDictionary() foundation.INSDictionary {
	rv := objc.Send[objc.ID](p.ID, objc.Sel("addressDictionary"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}

// The name of the inland water body associated with the placemark.
//
// # Discussion
//
// For coordinates that lie over an inland body of water, this property
// contains the name of that water body—the name of a lake, stream, river,
// or other waterway.
//
// See: https://developer.apple.com/documentation/CoreLocation/CLPlacemark/inlandWater
func (p CLPlacemark) InlandWater() string {
	rv := objc.Send[objc.ID](p.ID, objc.Sel("inlandWater"))
	return foundation.NSStringFromID(rv).String()
}

// The name of the ocean associated with the placemark.
//
// # Discussion
//
// For coordinates that lie over an ocean, this property contains the name of
// the ocean.
//
// See: https://developer.apple.com/documentation/CoreLocation/CLPlacemark/ocean
func (p CLPlacemark) Ocean() string {
	rv := objc.Send[objc.ID](p.ID, objc.Sel("ocean"))
	return foundation.NSStringFromID(rv).String()
}

// The relevant areas of interest associated with the placemark.
//
// # Discussion
//
// Examples of an area of interest are the name of a military base, large
// national park, or an attraction such as the Eiffel Tower, Disneyland, or
// Golden Gate Park.
//
// See: https://developer.apple.com/documentation/CoreLocation/CLPlacemark/areasOfInterest
func (p CLPlacemark) AreasOfInterest() []string {
	rv := objc.Send[[]objc.ID](p.ID, objc.Sel("areasOfInterest"))
	return objc.ConvertSliceToStrings(rv)
}

// The time zone associated with the placemark.
//
// See: https://developer.apple.com/documentation/CoreLocation/CLPlacemark/timeZone
func (p CLPlacemark) TimeZone() foundation.NSTimeZone {
	rv := objc.Send[objc.ID](p.ID, objc.Sel("timeZone"))
	return foundation.NSTimeZoneFromID(objc.ID(rv))
}
