// Code generated from Apple documentation for AVFoundation. DO NOT EDIT.

package avfoundation

import (
	"sync"

	"github.com/tmc/apple/coremedia"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [AVMutableMetadataItem] class.
var (
	_AVMutableMetadataItemClass     AVMutableMetadataItemClass
	_AVMutableMetadataItemClassOnce sync.Once
)

func getAVMutableMetadataItemClass() AVMutableMetadataItemClass {
	_AVMutableMetadataItemClassOnce.Do(func() {
		_AVMutableMetadataItemClass = AVMutableMetadataItemClass{class: objc.GetClass("AVMutableMetadataItem")}
	})
	return _AVMutableMetadataItemClass
}

// GetAVMutableMetadataItemClass returns the class object for AVMutableMetadataItem.
func GetAVMutableMetadataItemClass() AVMutableMetadataItemClass {
	return getAVMutableMetadataItemClass()
}

type AVMutableMetadataItemClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (ac AVMutableMetadataItemClass) Class() objc.Class {
	return ac.class
}

// Alloc allocates memory for a new instance of the class.
func (ac AVMutableMetadataItemClass) Alloc() AVMutableMetadataItem {
	rv := objc.Send[AVMutableMetadataItem](objc.ID(ac.class), objc.Sel("alloc"))
	return rv
}

// A mutable metadata item for an audiovisual asset or for one of its tracks.
//
// # Overview
//
// You can initialize a mutable metadata item from an existing
// [AVMetadataItem] object or with a one or more of the basic properties of a
// metadata item: a key, a key space, a locale, and a value.
//
// # Identifying metadata items
//
//   - [AVMutableMetadataItem.SetIdentifier]: Indicates the identifier of the metadata item.
//
// # Accessing keys and key spaces
//
//   - [AVMutableMetadataItem.SetKey]: The key for a mutable metadata item.
//   - [AVMutableMetadataItem.SetKeySpace]: The key space of the metadata item’s key.
//
// # Accessing values
//
//   - [AVMutableMetadataItem.SetValue]: The value for the mutable metadata item.
//   - [AVMutableMetadataItem.SetExtraAttributes]: A dictionary of additional attributes for a metadata item.
//   - [AVMutableMetadataItem.SetDataType]: The data type of the metadata item’s value.
//
// # Accessing timing
//
//   - [AVMutableMetadataItem.SetTime]: The timestamp for a mutable metadata item.
//   - [AVMutableMetadataItem.SetStartDate]: The start date of the timed metadata.
//   - [AVMutableMetadataItem.SetDuration]: The duration of a mutable metadata item.
//
// # Accessing language support
//
//   - [AVMutableMetadataItem.SetLocale]: The locale for a mutable metadata item.
//   - [AVMutableMetadataItem.SetExtendedLanguageTag]: The IETF BCP 47 (RFC 4646) language identifier of the metadata item.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVMutableMetadataItem
type AVMutableMetadataItem struct {
	AVMetadataItem
}

// AVMutableMetadataItemFromID constructs a [AVMutableMetadataItem] from an objc.ID.
//
// A mutable metadata item for an audiovisual asset or for one of its tracks.
func AVMutableMetadataItemFromID(id objc.ID) AVMutableMetadataItem {
	return AVMutableMetadataItem{AVMetadataItem: AVMetadataItemFromID(id)}
}

// NOTE: AVMutableMetadataItem adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [AVMutableMetadataItem] class.
//
// # Identifying metadata items
//
//   - [IAVMutableMetadataItem.SetIdentifier]: Indicates the identifier of the metadata item.
//
// # Accessing keys and key spaces
//
//   - [IAVMutableMetadataItem.SetKey]: The key for a mutable metadata item.
//   - [IAVMutableMetadataItem.SetKeySpace]: The key space of the metadata item’s key.
//
// # Accessing values
//
//   - [IAVMutableMetadataItem.SetValue]: The value for the mutable metadata item.
//   - [IAVMutableMetadataItem.SetExtraAttributes]: A dictionary of additional attributes for a metadata item.
//   - [IAVMutableMetadataItem.SetDataType]: The data type of the metadata item’s value.
//
// # Accessing timing
//
//   - [IAVMutableMetadataItem.SetTime]: The timestamp for a mutable metadata item.
//   - [IAVMutableMetadataItem.SetStartDate]: The start date of the timed metadata.
//   - [IAVMutableMetadataItem.SetDuration]: The duration of a mutable metadata item.
//
// # Accessing language support
//
//   - [IAVMutableMetadataItem.SetLocale]: The locale for a mutable metadata item.
//   - [IAVMutableMetadataItem.SetExtendedLanguageTag]: The IETF BCP 47 (RFC 4646) language identifier of the metadata item.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVMutableMetadataItem
type IAVMutableMetadataItem interface {
	IAVMetadataItem

	// Topic: Identifying metadata items

	// Indicates the identifier of the metadata item.
	SetIdentifier(value AVMetadataIdentifier)

	// Topic: Accessing keys and key spaces

	// The key for a mutable metadata item.
	SetKey(value objectivec.IObject)
	// The key space of the metadata item’s key.
	SetKeySpace(value AVMetadataKeySpace)

	// Topic: Accessing values

	// The value for the mutable metadata item.
	SetValue(value objectivec.IObject)
	// A dictionary of additional attributes for a metadata item.
	SetExtraAttributes(value foundation.INSDictionary)
	// The data type of the metadata item’s value.
	SetDataType(value string)

	// Topic: Accessing timing

	// The timestamp for a mutable metadata item.
	SetTime(value coremedia.CMTime)
	// The start date of the timed metadata.
	SetStartDate(value foundation.NSDate)
	// The duration of a mutable metadata item.
	SetDuration(value coremedia.CMTime)

	// Topic: Accessing language support

	// The locale for a mutable metadata item.
	SetLocale(value foundation.NSLocale)
	// The IETF BCP 47 (RFC 4646) language identifier of the metadata item.
	SetExtendedLanguageTag(value string)
}

// Init initializes the instance.
func (m AVMutableMetadataItem) Init() AVMutableMetadataItem {
	rv := objc.Send[AVMutableMetadataItem](m.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (m AVMutableMetadataItem) Autorelease() AVMutableMetadataItem {
	rv := objc.Send[AVMutableMetadataItem](m.ID, objc.Sel("autorelease"))
	return rv
}

// NewAVMutableMetadataItem creates a new AVMutableMetadataItem instance.
func NewAVMutableMetadataItem() AVMutableMetadataItem {
	class := getAVMutableMetadataItemClass()
	rv := objc.Send[AVMutableMetadataItem](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// Deprecated: Use [NewAVMutableMetadataItem] instead.
//
//go:fix inline
func NewMutableMetadataItem() AVMutableMetadataItem {
	return NewAVMutableMetadataItem()
}

// Returns a new mutable metadata item.
//
// # Return Value
//
// A new mutable metadata item.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVMutableMetadataItem/metadataItem
func (_AVMutableMetadataItemClass AVMutableMetadataItemClass) MetadataItem() AVMutableMetadataItem {
	rv := objc.Send[objc.ID](objc.ID(_AVMutableMetadataItemClass.class), objc.Sel("metadataItem"))
	return AVMutableMetadataItemFromID(rv)
}

// SetIdentifier sets the identifier property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVMutableMetadataItem/identifier
func (m AVMutableMetadataItem) SetIdentifier(value AVMetadataIdentifier) {
	objc.Send[struct{}](m.ID, objc.Sel("setIdentifier:"), objc.String(string(value)))
}

// SetKey sets the key property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVMutableMetadataItem/key
func (m AVMutableMetadataItem) SetKey(value objectivec.IObject) {
	objc.Send[struct{}](m.ID, objc.Sel("setKey:"), value)
}

// SetKeySpace sets the keySpace property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVMutableMetadataItem/keySpace
func (m AVMutableMetadataItem) SetKeySpace(value AVMetadataKeySpace) {
	objc.Send[struct{}](m.ID, objc.Sel("setKeySpace:"), objc.String(string(value)))
}

// SetValue sets the value property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVMutableMetadataItem/value
func (m AVMutableMetadataItem) SetValue(value objectivec.IObject) {
	objc.Send[struct{}](m.ID, objc.Sel("setValue:"), value)
}

// SetExtraAttributes sets the extraAttributes property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVMutableMetadataItem/extraAttributes
func (m AVMutableMetadataItem) SetExtraAttributes(value foundation.INSDictionary) {
	objc.Send[struct{}](m.ID, objc.Sel("setExtraAttributes:"), value)
}

// SetDataType sets the dataType property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVMutableMetadataItem/dataType
func (m AVMutableMetadataItem) SetDataType(value string) {
	objc.Send[struct{}](m.ID, objc.Sel("setDataType:"), objc.String(value))
}

// SetTime sets the time property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVMutableMetadataItem/time
func (m AVMutableMetadataItem) SetTime(value coremedia.CMTime) {
	objc.Send[struct{}](m.ID, objc.Sel("setTime:"), value)
}

// SetStartDate sets the startDate property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVMutableMetadataItem/startDate
func (m AVMutableMetadataItem) SetStartDate(value foundation.NSDate) {
	objc.Send[struct{}](m.ID, objc.Sel("setStartDate:"), value)
}

// SetDuration sets the duration property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVMutableMetadataItem/duration
func (m AVMutableMetadataItem) SetDuration(value coremedia.CMTime) {
	objc.Send[struct{}](m.ID, objc.Sel("setDuration:"), value)
}

// SetLocale sets the locale property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVMutableMetadataItem/locale
func (m AVMutableMetadataItem) SetLocale(value foundation.NSLocale) {
	objc.Send[struct{}](m.ID, objc.Sel("setLocale:"), value)
}

// SetExtendedLanguageTag sets the extendedLanguageTag property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVMutableMetadataItem/extendedLanguageTag
func (m AVMutableMetadataItem) SetExtendedLanguageTag(value string) {
	objc.Send[struct{}](m.ID, objc.Sel("setExtendedLanguageTag:"), objc.String(value))
}
