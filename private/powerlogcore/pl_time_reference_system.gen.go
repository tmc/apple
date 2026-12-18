// Code generated from Apple documentation for powerlogcore. DO NOT EDIT.

package powerlogcore

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [PLTimeReferenceSystem] class.
var (
	_PLTimeReferenceSystemClass     PLTimeReferenceSystemClass
	_PLTimeReferenceSystemClassOnce sync.Once
)

func getPLTimeReferenceSystemClass() PLTimeReferenceSystemClass {
	_PLTimeReferenceSystemClassOnce.Do(func() {
		_PLTimeReferenceSystemClass = PLTimeReferenceSystemClass{class: objc.GetClass("PLTimeReferenceSystem")}
	})
	return _PLTimeReferenceSystemClass
}

// GetPLTimeReferenceSystemClass returns the class object for PLTimeReferenceSystem.
func GetPLTimeReferenceSystemClass() PLTimeReferenceSystemClass {
	return getPLTimeReferenceSystemClass()
}

type PLTimeReferenceSystemClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (pc PLTimeReferenceSystemClass) Class() objc.Class {
	return pc.class
}

// Alloc allocates memory for a new instance of the class.
func (pc PLTimeReferenceSystemClass) Alloc() PLTimeReferenceSystem {
	rv := objc.SendIfResponds[PLTimeReferenceSystem](objc.ID(pc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [PLTimeReferenceSystem.DayChangedNotificationReceived]
//   - [PLTimeReferenceSystem.TimeChangedToMidnightLocalTime]
//   - [PLTimeReferenceSystem.TimeZoneChangedNotificationReceived]
type PLTimeReferenceSystem struct {
	PLTimeReferenceDynamic
}

// PLTimeReferenceSystemFromID constructs a [PLTimeReferenceSystem] from an objc.ID.
func PLTimeReferenceSystemFromID(id objc.ID) PLTimeReferenceSystem {
	return PLTimeReferenceSystem{PLTimeReferenceDynamic: PLTimeReferenceDynamicFromID(id)}
}

// Ensure PLTimeReferenceSystem implements IPLTimeReferenceSystem.
var _ IPLTimeReferenceSystem = PLTimeReferenceSystem{}

// An interface definition for the [PLTimeReferenceSystem] class.
//
// # Methods
//
//   - [IPLTimeReferenceSystem.DayChangedNotificationReceived]
//   - [IPLTimeReferenceSystem.TimeChangedToMidnightLocalTime]
//   - [IPLTimeReferenceSystem.TimeZoneChangedNotificationReceived]
type IPLTimeReferenceSystem interface {
	IPLTimeReferenceDynamic

	// Topic: Methods

	DayChangedNotificationReceived(received objectivec.IObject)
	TimeChangedToMidnightLocalTime()
	TimeZoneChangedNotificationReceived(received objectivec.IObject)
}

// Init initializes the instance.
func (p PLTimeReferenceSystem) Init() PLTimeReferenceSystem {
	rv := objc.SendIfResponds[PLTimeReferenceSystem](p.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (p PLTimeReferenceSystem) Autorelease() PLTimeReferenceSystem {
	rv := objc.SendIfResponds[PLTimeReferenceSystem](p.ID, objc.Sel("autorelease"))
	return rv
}

// NewPLTimeReferenceSystem creates a new PLTimeReferenceSystem instance.
func NewPLTimeReferenceSystem() PLTimeReferenceSystem {
	class := getPLTimeReferenceSystemClass()
	rv := objc.SendIfResponds[PLTimeReferenceSystem](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewPLTimeReferenceSystemWithTimeManagerEntryDefinitionKeyTimeReferenceType(manager objectivec.IObject, key objectivec.IObject, type_ int64) PLTimeReferenceSystem {
	instance := getPLTimeReferenceSystemClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithTimeManager:entryDefinitionKey:timeReferenceType:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return PLTimeReferenceSystem{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithTimeManager:entryDefinitionKey:timeReferenceType:"), manager, key, type_)
	return PLTimeReferenceSystemFromID(rv)
}

func (p PLTimeReferenceSystem) DayChangedNotificationReceived(received objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("dayChangedNotificationReceived:"), received)
}
func (p PLTimeReferenceSystem) TimeChangedToMidnightLocalTime() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("timeChangedToMidnightLocalTime"))
}
func (p PLTimeReferenceSystem) TimeZoneChangedNotificationReceived(received objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("timeZoneChangedNotificationReceived:"), received)
}
