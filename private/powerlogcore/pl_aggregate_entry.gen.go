// Code generated from Apple documentation for powerlogcore. DO NOT EDIT.

package powerlogcore

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [PLAggregateEntry] class.
var (
	_PLAggregateEntryClass     PLAggregateEntryClass
	_PLAggregateEntryClassOnce sync.Once
)

func getPLAggregateEntryClass() PLAggregateEntryClass {
	_PLAggregateEntryClassOnce.Do(func() {
		_PLAggregateEntryClass = PLAggregateEntryClass{class: objc.GetClass("PLAggregateEntry")}
	})
	return _PLAggregateEntryClass
}

// GetPLAggregateEntryClass returns the class object for PLAggregateEntry.
func GetPLAggregateEntryClass() PLAggregateEntryClass {
	return getPLAggregateEntryClass()
}

type PLAggregateEntryClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (pc PLAggregateEntryClass) Class() objc.Class {
	return pc.class
}

// Alloc allocates memory for a new instance of the class.
func (pc PLAggregateEntryClass) Alloc() PLAggregateEntry {
	rv := objc.SendIfResponds[PLAggregateEntry](objc.ID(pc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [PLAggregateEntry.AggregateFunction]
//   - [PLAggregateEntry.SetAggregateFunction]
//   - [PLAggregateEntry.AggregateKey]
//   - [PLAggregateEntry.SetAggregateKey]
//   - [PLAggregateEntry.AggregateOperationWithMatchingPairs]
//   - [PLAggregateEntry.AggregateValue]
//   - [PLAggregateEntry.SetAggregateValue]
//   - [PLAggregateEntry.EntryKey]
//   - [PLAggregateEntry.SetEntryKey]
//   - [PLAggregateEntry.MatchingKeyToValue]
//   - [PLAggregateEntry.SetMatchingKeyToValue]
//   - [PLAggregateEntry.MatchingPairs]
//   - [PLAggregateEntry.OtherAggregateKeys]
//   - [PLAggregateEntry.SetOtherAggregateKeys]
//   - [PLAggregateEntry.Query]
//   - [PLAggregateEntry.UpdateWithValue]
type PLAggregateEntry struct {
	objectivec.Object
}

// PLAggregateEntryFromID constructs a [PLAggregateEntry] from an objc.ID.
func PLAggregateEntryFromID(id objc.ID) PLAggregateEntry {
	return PLAggregateEntry{objectivec.Object{ID: id}}
}

// Ensure PLAggregateEntry implements IPLAggregateEntry.
var _ IPLAggregateEntry = PLAggregateEntry{}

// An interface definition for the [PLAggregateEntry] class.
//
// # Methods
//
//   - [IPLAggregateEntry.AggregateFunction]
//   - [IPLAggregateEntry.SetAggregateFunction]
//   - [IPLAggregateEntry.AggregateKey]
//   - [IPLAggregateEntry.SetAggregateKey]
//   - [IPLAggregateEntry.AggregateOperationWithMatchingPairs]
//   - [IPLAggregateEntry.AggregateValue]
//   - [IPLAggregateEntry.SetAggregateValue]
//   - [IPLAggregateEntry.EntryKey]
//   - [IPLAggregateEntry.SetEntryKey]
//   - [IPLAggregateEntry.MatchingKeyToValue]
//   - [IPLAggregateEntry.SetMatchingKeyToValue]
//   - [IPLAggregateEntry.MatchingPairs]
//   - [IPLAggregateEntry.OtherAggregateKeys]
//   - [IPLAggregateEntry.SetOtherAggregateKeys]
//   - [IPLAggregateEntry.Query]
//   - [IPLAggregateEntry.UpdateWithValue]
type IPLAggregateEntry interface {
	objectivec.IObject

	// Topic: Methods

	AggregateFunction() int16
	SetAggregateFunction(value int16)
	AggregateKey() string
	SetAggregateKey(value string)
	AggregateOperationWithMatchingPairs(pairs objectivec.IObject) objectivec.IObject
	AggregateValue() float64
	SetAggregateValue(value float64)
	EntryKey() string
	SetEntryKey(value string)
	MatchingKeyToValue() foundation.INSDictionary
	SetMatchingKeyToValue(value foundation.INSDictionary)
	MatchingPairs() objectivec.IObject
	OtherAggregateKeys() foundation.INSArray
	SetOtherAggregateKeys(value foundation.INSArray)
	Query() objectivec.IObject
	UpdateWithValue(value float64)
}

// Init initializes the instance.
func (p PLAggregateEntry) Init() PLAggregateEntry {
	rv := objc.SendIfResponds[PLAggregateEntry](p.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (p PLAggregateEntry) Autorelease() PLAggregateEntry {
	rv := objc.SendIfResponds[PLAggregateEntry](p.ID, objc.Sel("autorelease"))
	return rv
}

// NewPLAggregateEntry creates a new PLAggregateEntry instance.
func NewPLAggregateEntry() PLAggregateEntry {
	class := getPLAggregateEntryClass()
	rv := objc.SendIfResponds[PLAggregateEntry](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (p PLAggregateEntry) AggregateOperationWithMatchingPairs(pairs objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("aggregateOperationWithMatchingPairs:"), pairs)
	return objectivec.Object{ID: rv}
}
func (p PLAggregateEntry) MatchingPairs() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("matchingPairs"))
	return objectivec.Object{ID: rv}
}
func (p PLAggregateEntry) Query() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("query"))
	return objectivec.Object{ID: rv}
}
func (p PLAggregateEntry) UpdateWithValue(value float64) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("updateWithValue:"), value)
}

func (p PLAggregateEntry) AggregateFunction() int16 {
	rv := objc.SendIfResponds[int16](p.ID, objc.Sel("aggregateFunction"))
	return rv
}
func (p PLAggregateEntry) SetAggregateFunction(value int16) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setAggregateFunction:"), value)
}
func (p PLAggregateEntry) AggregateKey() string {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("aggregateKey"))
	return foundation.NSStringFromID(rv).String()
}
func (p PLAggregateEntry) SetAggregateKey(value string) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setAggregateKey:"), objc.String(value))
}
func (p PLAggregateEntry) AggregateValue() float64 {
	rv := objc.SendIfResponds[float64](p.ID, objc.Sel("aggregateValue"))
	return rv
}
func (p PLAggregateEntry) SetAggregateValue(value float64) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setAggregateValue:"), value)
}
func (p PLAggregateEntry) EntryKey() string {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("entryKey"))
	return foundation.NSStringFromID(rv).String()
}
func (p PLAggregateEntry) SetEntryKey(value string) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setEntryKey:"), objc.String(value))
}
func (p PLAggregateEntry) MatchingKeyToValue() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("matchingKeyToValue"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (p PLAggregateEntry) SetMatchingKeyToValue(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setMatchingKeyToValue:"), value)
}
func (p PLAggregateEntry) OtherAggregateKeys() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("otherAggregateKeys"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (p PLAggregateEntry) SetOtherAggregateKeys(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setOtherAggregateKeys:"), value)
}
