// Code generated from Apple documentation for powerlogcore. DO NOT EDIT.

package powerlogcore

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [PLMultiKeyEntry] class.
var (
	_PLMultiKeyEntryClass     PLMultiKeyEntryClass
	_PLMultiKeyEntryClassOnce sync.Once
)

func getPLMultiKeyEntryClass() PLMultiKeyEntryClass {
	_PLMultiKeyEntryClassOnce.Do(func() {
		_PLMultiKeyEntryClass = PLMultiKeyEntryClass{class: objc.GetClass("PLMultiKeyEntry")}
	})
	return _PLMultiKeyEntryClass
}

// GetPLMultiKeyEntryClass returns the class object for PLMultiKeyEntry.
func GetPLMultiKeyEntryClass() PLMultiKeyEntryClass {
	return getPLMultiKeyEntryClass()
}

type PLMultiKeyEntryClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (pc PLMultiKeyEntryClass) Class() objc.Class {
	return pc.class
}

// Alloc allocates memory for a new instance of the class.
func (pc PLMultiKeyEntryClass) Alloc() PLMultiKeyEntry {
	rv := objc.SendIfResponds[PLMultiKeyEntry](objc.ID(pc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [PLMultiKeyEntry.KeysForSubKeyOfSubKeyType]
//   - [PLMultiKeyEntry.MultiKeys]
//   - [PLMultiKeyEntry.SetMultiKeys]
//   - [PLMultiKeyEntry.ObjectsForSubKeyOfSubKeyType]
type PLMultiKeyEntry struct {
	PLEntry
}

// PLMultiKeyEntryFromID constructs a [PLMultiKeyEntry] from an objc.ID.
func PLMultiKeyEntryFromID(id objc.ID) PLMultiKeyEntry {
	return PLMultiKeyEntry{PLEntry: PLEntryFromID(id)}
}

// Ensure PLMultiKeyEntry implements IPLMultiKeyEntry.
var _ IPLMultiKeyEntry = PLMultiKeyEntry{}

// An interface definition for the [PLMultiKeyEntry] class.
//
// # Methods
//
//   - [IPLMultiKeyEntry.KeysForSubKeyOfSubKeyType]
//   - [IPLMultiKeyEntry.MultiKeys]
//   - [IPLMultiKeyEntry.SetMultiKeys]
//   - [IPLMultiKeyEntry.ObjectsForSubKeyOfSubKeyType]
type IPLMultiKeyEntry interface {
	IPLEntry

	// Topic: Methods

	KeysForSubKeyOfSubKeyType(key objectivec.IObject, type_ objectivec.IObject) objectivec.IObject
	MultiKeys() foundation.INSDictionary
	SetMultiKeys(value foundation.INSDictionary)
	ObjectsForSubKeyOfSubKeyType(key objectivec.IObject, type_ objectivec.IObject) objectivec.IObject
}

// Init initializes the instance.
func (p PLMultiKeyEntry) Init() PLMultiKeyEntry {
	rv := objc.SendIfResponds[PLMultiKeyEntry](p.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (p PLMultiKeyEntry) Autorelease() PLMultiKeyEntry {
	rv := objc.SendIfResponds[PLMultiKeyEntry](p.ID, objc.Sel("autorelease"))
	return rv
}

// NewPLMultiKeyEntry creates a new PLMultiKeyEntry instance.
func NewPLMultiKeyEntry() PLMultiKeyEntry {
	class := getPLMultiKeyEntryClass()
	rv := objc.SendIfResponds[PLMultiKeyEntry](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewPLMultiKeyEntryEntryWithData(data objectivec.IObject) PLMultiKeyEntry {
	instance := getPLMultiKeyEntryClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initEntryWithData:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return PLMultiKeyEntry{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initEntryWithData:"), data)
	return PLMultiKeyEntryFromID(rv)
}

func NewPLMultiKeyEntryEntryWithRawData(data objectivec.IObject) PLMultiKeyEntry {
	instance := getPLMultiKeyEntryClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initEntryWithRawData:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return PLMultiKeyEntry{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initEntryWithRawData:"), data)
	return PLMultiKeyEntryFromID(rv)
}

func NewPLMultiKeyEntryWithEntryDate(date objectivec.IObject) PLMultiKeyEntry {
	instance := getPLMultiKeyEntryClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithEntryDate:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return PLMultiKeyEntry{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithEntryDate:"), date)
	return PLMultiKeyEntryFromID(rv)
}

func NewPLMultiKeyEntryWithEntryKey(key objectivec.IObject) PLMultiKeyEntry {
	instance := getPLMultiKeyEntryClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithEntryKey:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return PLMultiKeyEntry{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithEntryKey:"), key)
	return PLMultiKeyEntryFromID(rv)
}

func NewPLMultiKeyEntryWithEntryKeyWithData(key objectivec.IObject, data objectivec.IObject) PLMultiKeyEntry {
	instance := getPLMultiKeyEntryClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithEntryKey:withData:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return PLMultiKeyEntry{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithEntryKey:withData:"), key, data)
	return PLMultiKeyEntryFromID(rv)
}

func NewPLMultiKeyEntryWithEntryKeyWithDate(key objectivec.IObject, date objectivec.IObject) PLMultiKeyEntry {
	instance := getPLMultiKeyEntryClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithEntryKey:withDate:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return PLMultiKeyEntry{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithEntryKey:withDate:"), key, date)
	return PLMultiKeyEntryFromID(rv)
}

func NewPLMultiKeyEntryWithEntryKeyWithDateCapacity(key objectivec.IObject, date objectivec.IObject, capacity uint64) PLMultiKeyEntry {
	instance := getPLMultiKeyEntryClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithEntryKey:withDate:capacity:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return PLMultiKeyEntry{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithEntryKey:withDate:capacity:"), key, date, capacity)
	return PLMultiKeyEntryFromID(rv)
}

func NewPLMultiKeyEntryWithEntryKeyWithRawData(key objectivec.IObject, data objectivec.IObject) PLMultiKeyEntry {
	instance := getPLMultiKeyEntryClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithEntryKey:withRawData:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return PLMultiKeyEntry{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithEntryKey:withRawData:"), key, data)
	return PLMultiKeyEntryFromID(rv)
}

func (p PLMultiKeyEntry) KeysForSubKeyOfSubKeyType(key objectivec.IObject, type_ objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("keysForSubKey:ofSubKeyType:"), key, type_)
	return objectivec.Object{ID: rv}
}
func (p PLMultiKeyEntry) ObjectsForSubKeyOfSubKeyType(key objectivec.IObject, type_ objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("objectsForSubKey:ofSubKeyType:"), key, type_)
	return objectivec.Object{ID: rv}
}

func (p PLMultiKeyEntry) MultiKeys() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("multiKeys"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (p PLMultiKeyEntry) SetMultiKeys(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setMultiKeys:"), value)
}
