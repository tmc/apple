// Code generated from Apple documentation for powerlogcore. DO NOT EDIT.

package powerlogcore

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [PLValueUtilties] class.
var (
	_PLValueUtiltiesClass     PLValueUtiltiesClass
	_PLValueUtiltiesClassOnce sync.Once
)

func getPLValueUtiltiesClass() PLValueUtiltiesClass {
	_PLValueUtiltiesClassOnce.Do(func() {
		_PLValueUtiltiesClass = PLValueUtiltiesClass{class: objc.GetClass("PLValueUtilties")}
	})
	return _PLValueUtiltiesClass
}

// GetPLValueUtiltiesClass returns the class object for PLValueUtilties.
func GetPLValueUtiltiesClass() PLValueUtiltiesClass {
	return getPLValueUtiltiesClass()
}

type PLValueUtiltiesClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (pc PLValueUtiltiesClass) Class() objc.Class {
	return pc.class
}

// Alloc allocates memory for a new instance of the class.
func (pc PLValueUtiltiesClass) Alloc() PLValueUtilties {
	rv := objc.SendIfResponds[PLValueUtilties](objc.ID(pc.class), objc.Sel("alloc"))
	return rv
}

type PLValueUtilties struct {
	objectivec.Object
}

// PLValueUtiltiesFromID constructs a [PLValueUtilties] from an objc.ID.
func PLValueUtiltiesFromID(id objc.ID) PLValueUtilties {
	return PLValueUtilties{objectivec.Object{ID: id}}
}

// Ensure PLValueUtilties implements IPLValueUtilties.
var _ IPLValueUtilties = PLValueUtilties{}

// An interface definition for the [PLValueUtilties] class.
type IPLValueUtilties interface {
	objectivec.IObject
}

// Init initializes the instance.
func (p PLValueUtilties) Init() PLValueUtilties {
	rv := objc.SendIfResponds[PLValueUtilties](p.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (p PLValueUtilties) Autorelease() PLValueUtilties {
	rv := objc.SendIfResponds[PLValueUtilties](p.ID, objc.Sel("autorelease"))
	return rv
}

// NewPLValueUtilties creates a new PLValueUtilties instance.
func NewPLValueUtilties() PLValueUtilties {
	class := getPLValueUtiltiesClass()
	rv := objc.SendIfResponds[PLValueUtilties](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (_PLValueUtiltiesClass PLValueUtiltiesClass) CompareWith(compare objectivec.IObject, with objectivec.IObject) int64 {
	rv := objc.SendIfResponds[int64](objc.ID(_PLValueUtiltiesClass.class), objc.Sel("compare:with:"), compare, with)
	return rv
}
func (_PLValueUtiltiesClass PLValueUtiltiesClass) FormattedStringForDate(date objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLValueUtiltiesClass.class), objc.Sel("formattedStringForDate:"), date)
	return objectivec.Object{ID: rv}
}
func (_PLValueUtiltiesClass PLValueUtiltiesClass) FormatterFromDataType(type_ objectivec.IObject) int16 {
	rv := objc.SendIfResponds[int16](objc.ID(_PLValueUtiltiesClass.class), objc.Sel("formatterFromDataType:"), type_)
	return rv
}
func (_PLValueUtiltiesClass PLValueUtiltiesClass) IsFormaterValidForObject(formater int16, object objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLValueUtiltiesClass.class), objc.Sel("isFormater:validForObject:"), formater, object)
	return rv
}
func (_PLValueUtiltiesClass PLValueUtiltiesClass) IsNil(nil_ objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLValueUtiltiesClass.class), objc.Sel("isNil:"), nil_)
	return rv
}
func (_PLValueUtiltiesClass PLValueUtiltiesClass) ResetTimestampFormaterTimezone() {
	objc.SendIfResponds[struct{}](objc.ID(_PLValueUtiltiesClass.class), objc.Sel("resetTimestampFormaterTimezone"))
}
