// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTOSLogArgumentPlaceholderDescription] class.
var (
	_DTOSLogArgumentPlaceholderDescriptionClass     DTOSLogArgumentPlaceholderDescriptionClass
	_DTOSLogArgumentPlaceholderDescriptionClassOnce sync.Once
)

func getDTOSLogArgumentPlaceholderDescriptionClass() DTOSLogArgumentPlaceholderDescriptionClass {
	_DTOSLogArgumentPlaceholderDescriptionClassOnce.Do(func() {
		_DTOSLogArgumentPlaceholderDescriptionClass = DTOSLogArgumentPlaceholderDescriptionClass{class: objc.GetClass("DTOSLogArgumentPlaceholderDescription")}
	})
	return _DTOSLogArgumentPlaceholderDescriptionClass
}

// GetDTOSLogArgumentPlaceholderDescriptionClass returns the class object for DTOSLogArgumentPlaceholderDescription.
func GetDTOSLogArgumentPlaceholderDescriptionClass() DTOSLogArgumentPlaceholderDescriptionClass {
	return getDTOSLogArgumentPlaceholderDescriptionClass()
}

type DTOSLogArgumentPlaceholderDescriptionClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTOSLogArgumentPlaceholderDescriptionClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTOSLogArgumentPlaceholderDescriptionClass) Alloc() DTOSLogArgumentPlaceholderDescription {
	rv := objc.SendIfResponds[DTOSLogArgumentPlaceholderDescription](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DTOSLogArgumentPlaceholderDescription.PlaceholderKey]
//   - [DTOSLogArgumentPlaceholderDescription.PlaceholderKind]
//   - [DTOSLogArgumentPlaceholderDescription.PlaceholderObjectValue]
//   - [DTOSLogArgumentPlaceholderDescription.PlaceholderToken]
//   - [DTOSLogArgumentPlaceholderDescription.InitWithPlaceholderToken]
type DTOSLogArgumentPlaceholderDescription struct {
	objectivec.Object
}

// DTOSLogArgumentPlaceholderDescriptionFromID constructs a [DTOSLogArgumentPlaceholderDescription] from an objc.ID.
func DTOSLogArgumentPlaceholderDescriptionFromID(id objc.ID) DTOSLogArgumentPlaceholderDescription {
	return DTOSLogArgumentPlaceholderDescription{objectivec.Object{ID: id}}
}

// Ensure DTOSLogArgumentPlaceholderDescription implements IDTOSLogArgumentPlaceholderDescription.
var _ IDTOSLogArgumentPlaceholderDescription = DTOSLogArgumentPlaceholderDescription{}

// An interface definition for the [DTOSLogArgumentPlaceholderDescription] class.
//
// # Methods
//
//   - [IDTOSLogArgumentPlaceholderDescription.PlaceholderKey]
//   - [IDTOSLogArgumentPlaceholderDescription.PlaceholderKind]
//   - [IDTOSLogArgumentPlaceholderDescription.PlaceholderObjectValue]
//   - [IDTOSLogArgumentPlaceholderDescription.PlaceholderToken]
//   - [IDTOSLogArgumentPlaceholderDescription.InitWithPlaceholderToken]
type IDTOSLogArgumentPlaceholderDescription interface {
	objectivec.IObject

	// Topic: Methods

	PlaceholderKey() string
	PlaceholderKind() int64
	PlaceholderObjectValue() string
	PlaceholderToken() string
	InitWithPlaceholderToken(token objectivec.IObject) DTOSLogArgumentPlaceholderDescription
}

// Init initializes the instance.
func (d DTOSLogArgumentPlaceholderDescription) Init() DTOSLogArgumentPlaceholderDescription {
	rv := objc.SendIfResponds[DTOSLogArgumentPlaceholderDescription](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTOSLogArgumentPlaceholderDescription) Autorelease() DTOSLogArgumentPlaceholderDescription {
	rv := objc.SendIfResponds[DTOSLogArgumentPlaceholderDescription](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTOSLogArgumentPlaceholderDescription creates a new DTOSLogArgumentPlaceholderDescription instance.
func NewDTOSLogArgumentPlaceholderDescription() DTOSLogArgumentPlaceholderDescription {
	class := getDTOSLogArgumentPlaceholderDescriptionClass()
	rv := objc.SendIfResponds[DTOSLogArgumentPlaceholderDescription](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDTOSLogArgumentPlaceholderDescriptionWithPlaceholderToken(token objectivec.IObject) DTOSLogArgumentPlaceholderDescription {
	instance := getDTOSLogArgumentPlaceholderDescriptionClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithPlaceholderToken:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DTOSLogArgumentPlaceholderDescription{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithPlaceholderToken:"), token)
	return DTOSLogArgumentPlaceholderDescriptionFromID(rv)
}

func (d DTOSLogArgumentPlaceholderDescription) InitWithPlaceholderToken(token objectivec.IObject) DTOSLogArgumentPlaceholderDescription {
	rv := objc.SendIfResponds[DTOSLogArgumentPlaceholderDescription](d.ID, objc.Sel("initWithPlaceholderToken:"), token)
	return rv
}

func (d DTOSLogArgumentPlaceholderDescription) PlaceholderKey() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("placeholderKey"))
	return foundation.NSStringFromID(rv).String()
}
func (d DTOSLogArgumentPlaceholderDescription) PlaceholderKind() int64 {
	rv := objc.SendIfResponds[int64](d.ID, objc.Sel("placeholderKind"))
	return rv
}
func (d DTOSLogArgumentPlaceholderDescription) PlaceholderObjectValue() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("placeholderObjectValue"))
	return foundation.NSStringFromID(rv).String()
}
func (d DTOSLogArgumentPlaceholderDescription) PlaceholderToken() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("placeholderToken"))
	return foundation.NSStringFromID(rv).String()
}
