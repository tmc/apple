// Code generated from Apple documentation for powerlogcore. DO NOT EDIT.

package powerlogcore

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [PLEntry] class.
var (
	_PLEntryClass     PLEntryClass
	_PLEntryClassOnce sync.Once
)

func getPLEntryClass() PLEntryClass {
	_PLEntryClassOnce.Do(func() {
		_PLEntryClass = PLEntryClass{class: objc.GetClass("PLEntry")}
	})
	return _PLEntryClass
}

// GetPLEntryClass returns the class object for PLEntry.
func GetPLEntryClass() PLEntryClass {
	return getPLEntryClass()
}

type PLEntryClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (pc PLEntryClass) Class() objc.Class {
	return pc.class
}

// Alloc allocates memory for a new instance of the class.
func (pc PLEntryClass) Alloc() PLEntry {
	rv := objc.SendIfResponds[PLEntry](objc.ID(pc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [PLEntry.DMAKeys]
//   - [PLEntry.ArrayKeys]
//   - [PLEntry.CheckOverridesEntryDateWithNowDate]
//   - [PLEntry.Compare]
//   - [PLEntry.CompareOptions]
//   - [PLEntry.DefinedKeys]
//   - [PLEntry.DefinitionForKey]
//   - [PLEntry.DescriptionRespectingAllowlist]
//   - [PLEntry.Dictionary]
//   - [PLEntry.SetDictionary]
//   - [PLEntry.DynamicKeys]
//   - [PLEntry.EntryDate]
//   - [PLEntry.SetEntryDate]
//   - [PLEntry.EntryDefinition]
//   - [PLEntry.SetEntryDefinition]
//   - [PLEntry.EntryID]
//   - [PLEntry.SetEntryID]
//   - [PLEntry.EntryKey]
//   - [PLEntry.SetEntryKey]
//   - [PLEntry.ExistsInDB]
//   - [PLEntry.SetExistsInDB]
//   - [PLEntry.FilterEntryLogging]
//   - [PLEntry.FormaterForKey]
//   - [PLEntry.HasAppIdentifierKeys]
//   - [PLEntry.HasArrayKeys]
//   - [PLEntry.HasDMAKeys]
//   - [PLEntry.HasDynamicKeys]
//   - [PLEntry.IsErrorEntry]
//   - [PLEntry.SetIsErrorEntry]
//   - [PLEntry.IsKeyAggregateValue]
//   - [PLEntry.IsKeyDynamic]
//   - [PLEntry.IsPPSEnabled]
//   - [PLEntry.KeyValuePathForKey]
//   - [PLEntry.Keys]
//   - [PLEntry.LoadDynamicKeys]
//   - [PLEntry.ObjectForKey]
//   - [PLEntry.ObjectForKeyedSubscript]
//   - [PLEntry.RemoveObjectForKey]
//   - [PLEntry.Sem]
//   - [PLEntry.SetSem]
//   - [PLEntry.Serialized]
//   - [PLEntry.SerializedForJSON]
//   - [PLEntry.SetDynamicObjectsFromRawData]
//   - [PLEntry.SetObjectForKey]
//   - [PLEntry.SetObjectForKeyedSubscript]
//   - [PLEntry.SetObjectsFromData]
//   - [PLEntry.SetObjectsFromRawData]
//   - [PLEntry.SetObjectsUsingMetricsFromData]
//   - [PLEntry.StaticArraySizeForKey]
//   - [PLEntry.SubEntryKey]
//   - [PLEntry.UnitForKey]
//   - [PLEntry.WriteToDB]
//   - [PLEntry.SetWriteToDB]
//   - [PLEntry.InitEntryWithData]
//   - [PLEntry.InitEntryWithRawData]
//   - [PLEntry.InitWithEntryDate]
//   - [PLEntry.InitWithEntryKey]
//   - [PLEntry.InitWithEntryKeyWithData]
//   - [PLEntry.InitWithEntryKeyWithDate]
//   - [PLEntry.InitWithEntryKeyWithDateCapacity]
//   - [PLEntry.InitWithEntryKeyWithRawData]
//   - [PLEntry.Values]
type PLEntry struct {
	objectivec.Object
}

// PLEntryFromID constructs a [PLEntry] from an objc.ID.
func PLEntryFromID(id objc.ID) PLEntry {
	return PLEntry{objectivec.Object{ID: id}}
}

// Ensure PLEntry implements IPLEntry.
var _ IPLEntry = PLEntry{}

// An interface definition for the [PLEntry] class.
//
// # Methods
//
//   - [IPLEntry.DMAKeys]
//   - [IPLEntry.ArrayKeys]
//   - [IPLEntry.CheckOverridesEntryDateWithNowDate]
//   - [IPLEntry.Compare]
//   - [IPLEntry.CompareOptions]
//   - [IPLEntry.DefinedKeys]
//   - [IPLEntry.DefinitionForKey]
//   - [IPLEntry.DescriptionRespectingAllowlist]
//   - [IPLEntry.Dictionary]
//   - [IPLEntry.SetDictionary]
//   - [IPLEntry.DynamicKeys]
//   - [IPLEntry.EntryDate]
//   - [IPLEntry.SetEntryDate]
//   - [IPLEntry.EntryDefinition]
//   - [IPLEntry.SetEntryDefinition]
//   - [IPLEntry.EntryID]
//   - [IPLEntry.SetEntryID]
//   - [IPLEntry.EntryKey]
//   - [IPLEntry.SetEntryKey]
//   - [IPLEntry.ExistsInDB]
//   - [IPLEntry.SetExistsInDB]
//   - [IPLEntry.FilterEntryLogging]
//   - [IPLEntry.FormaterForKey]
//   - [IPLEntry.HasAppIdentifierKeys]
//   - [IPLEntry.HasArrayKeys]
//   - [IPLEntry.HasDMAKeys]
//   - [IPLEntry.HasDynamicKeys]
//   - [IPLEntry.IsErrorEntry]
//   - [IPLEntry.SetIsErrorEntry]
//   - [IPLEntry.IsKeyAggregateValue]
//   - [IPLEntry.IsKeyDynamic]
//   - [IPLEntry.IsPPSEnabled]
//   - [IPLEntry.KeyValuePathForKey]
//   - [IPLEntry.Keys]
//   - [IPLEntry.LoadDynamicKeys]
//   - [IPLEntry.ObjectForKey]
//   - [IPLEntry.ObjectForKeyedSubscript]
//   - [IPLEntry.RemoveObjectForKey]
//   - [IPLEntry.Sem]
//   - [IPLEntry.SetSem]
//   - [IPLEntry.Serialized]
//   - [IPLEntry.SerializedForJSON]
//   - [IPLEntry.SetDynamicObjectsFromRawData]
//   - [IPLEntry.SetObjectForKey]
//   - [IPLEntry.SetObjectForKeyedSubscript]
//   - [IPLEntry.SetObjectsFromData]
//   - [IPLEntry.SetObjectsFromRawData]
//   - [IPLEntry.SetObjectsUsingMetricsFromData]
//   - [IPLEntry.StaticArraySizeForKey]
//   - [IPLEntry.SubEntryKey]
//   - [IPLEntry.UnitForKey]
//   - [IPLEntry.WriteToDB]
//   - [IPLEntry.SetWriteToDB]
//   - [IPLEntry.InitEntryWithData]
//   - [IPLEntry.InitEntryWithRawData]
//   - [IPLEntry.InitWithEntryDate]
//   - [IPLEntry.InitWithEntryKey]
//   - [IPLEntry.InitWithEntryKeyWithData]
//   - [IPLEntry.InitWithEntryKeyWithDate]
//   - [IPLEntry.InitWithEntryKeyWithDateCapacity]
//   - [IPLEntry.InitWithEntryKeyWithRawData]
//   - [IPLEntry.Values]
type IPLEntry interface {
	objectivec.IObject

	// Topic: Methods

	DMAKeys() foundation.INSArray
	ArrayKeys() foundation.INSArray
	CheckOverridesEntryDateWithNowDate(date objectivec.IObject)
	Compare(compare objectivec.IObject) int64
	CompareOptions(compare objectivec.IObject, options int16) int64
	DefinedKeys() foundation.INSArray
	DefinitionForKey(key objectivec.IObject) objectivec.IObject
	DescriptionRespectingAllowlist(allowlist bool) objectivec.IObject
	Dictionary() foundation.INSDictionary
	SetDictionary(value foundation.INSDictionary)
	DynamicKeys() foundation.INSArray
	EntryDate() foundation.NSDate
	SetEntryDate(value foundation.NSDate)
	EntryDefinition() foundation.INSDictionary
	SetEntryDefinition(value foundation.INSDictionary)
	EntryID() int64
	SetEntryID(value int64)
	EntryKey() string
	SetEntryKey(value string)
	ExistsInDB() bool
	SetExistsInDB(value bool)
	FilterEntryLogging() bool
	FormaterForKey(key objectivec.IObject) int16
	HasAppIdentifierKeys() bool
	HasArrayKeys() bool
	HasDMAKeys() bool
	HasDynamicKeys() bool
	IsErrorEntry() bool
	SetIsErrorEntry(value bool)
	IsKeyAggregateValue(value objectivec.IObject) bool
	IsKeyDynamic(dynamic objectivec.IObject) bool
	IsPPSEnabled() bool
	KeyValuePathForKey(key objectivec.IObject) objectivec.IObject
	Keys() foundation.INSArray
	LoadDynamicKeys()
	ObjectForKey(key objectivec.IObject) objectivec.IObject
	ObjectForKeyedSubscript(subscript objectivec.IObject) objectivec.IObject
	RemoveObjectForKey(key objectivec.IObject)
	Sem() objectivec.Object
	SetSem(value objectivec.Object)
	Serialized() objectivec.IObject
	SerializedForJSON() objectivec.IObject
	SetDynamicObjectsFromRawData(data objectivec.IObject)
	SetObjectForKey(object objectivec.IObject, key objectivec.IObject)
	SetObjectForKeyedSubscript(object objectivec.IObject, subscript objectivec.IObject)
	SetObjectsFromData(data objectivec.IObject)
	SetObjectsFromRawData(data objectivec.IObject)
	SetObjectsUsingMetricsFromData(data objectivec.IObject)
	StaticArraySizeForKey(key objectivec.IObject) int32
	SubEntryKey() objectivec.IObject
	UnitForKey(key objectivec.IObject) objectivec.IObject
	WriteToDB() bool
	SetWriteToDB(value bool)
	InitEntryWithData(data objectivec.IObject) PLEntry
	InitEntryWithRawData(data objectivec.IObject) PLEntry
	InitWithEntryDate(date objectivec.IObject) PLEntry
	InitWithEntryKey(key objectivec.IObject) PLEntry
	InitWithEntryKeyWithData(key objectivec.IObject, data objectivec.IObject) PLEntry
	InitWithEntryKeyWithDate(key objectivec.IObject, date objectivec.IObject) PLEntry
	InitWithEntryKeyWithDateCapacity(key objectivec.IObject, date objectivec.IObject, capacity uint64) PLEntry
	InitWithEntryKeyWithRawData(key objectivec.IObject, data objectivec.IObject) PLEntry
	Values() foundation.INSArray
}

// Init initializes the instance.
func (p PLEntry) Init() PLEntry {
	rv := objc.SendIfResponds[PLEntry](p.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (p PLEntry) Autorelease() PLEntry {
	rv := objc.SendIfResponds[PLEntry](p.ID, objc.Sel("autorelease"))
	return rv
}

// NewPLEntry creates a new PLEntry instance.
func NewPLEntry() PLEntry {
	class := getPLEntryClass()
	rv := objc.SendIfResponds[PLEntry](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewPLEntryEntryWithData(data objectivec.IObject) PLEntry {
	instance := getPLEntryClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initEntryWithData:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return PLEntry{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initEntryWithData:"), data)
	return PLEntryFromID(rv)
}

func NewPLEntryEntryWithRawData(data objectivec.IObject) PLEntry {
	instance := getPLEntryClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initEntryWithRawData:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return PLEntry{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initEntryWithRawData:"), data)
	return PLEntryFromID(rv)
}

func NewPLEntryWithEntryDate(date objectivec.IObject) PLEntry {
	instance := getPLEntryClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithEntryDate:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return PLEntry{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithEntryDate:"), date)
	return PLEntryFromID(rv)
}

func NewPLEntryWithEntryKey(key objectivec.IObject) PLEntry {
	instance := getPLEntryClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithEntryKey:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return PLEntry{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithEntryKey:"), key)
	return PLEntryFromID(rv)
}

func NewPLEntryWithEntryKeyWithData(key objectivec.IObject, data objectivec.IObject) PLEntry {
	instance := getPLEntryClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithEntryKey:withData:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return PLEntry{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithEntryKey:withData:"), key, data)
	return PLEntryFromID(rv)
}

func NewPLEntryWithEntryKeyWithDate(key objectivec.IObject, date objectivec.IObject) PLEntry {
	instance := getPLEntryClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithEntryKey:withDate:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return PLEntry{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithEntryKey:withDate:"), key, date)
	return PLEntryFromID(rv)
}

func NewPLEntryWithEntryKeyWithDateCapacity(key objectivec.IObject, date objectivec.IObject, capacity uint64) PLEntry {
	instance := getPLEntryClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithEntryKey:withDate:capacity:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return PLEntry{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithEntryKey:withDate:capacity:"), key, date, capacity)
	return PLEntryFromID(rv)
}

func NewPLEntryWithEntryKeyWithRawData(key objectivec.IObject, data objectivec.IObject) PLEntry {
	instance := getPLEntryClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithEntryKey:withRawData:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return PLEntry{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithEntryKey:withRawData:"), key, data)
	return PLEntryFromID(rv)
}

func (p PLEntry) CheckOverridesEntryDateWithNowDate(date objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("checkOverridesEntryDateWithNowDate:"), date)
}
func (p PLEntry) Compare(compare objectivec.IObject) int64 {
	rv := objc.SendIfResponds[int64](p.ID, objc.Sel("compare:"), compare)
	return rv
}
func (p PLEntry) CompareOptions(compare objectivec.IObject, options int16) int64 {
	rv := objc.SendIfResponds[int64](p.ID, objc.Sel("compare:options:"), compare, options)
	return rv
}
func (p PLEntry) DefinitionForKey(key objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("definitionForKey:"), key)
	return objectivec.Object{ID: rv}
}
func (p PLEntry) DescriptionRespectingAllowlist(allowlist bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("descriptionRespectingAllowlist:"), allowlist)
	return objectivec.Object{ID: rv}
}
func (p PLEntry) FilterEntryLogging() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("filterEntryLogging"))
	return rv
}
func (p PLEntry) FormaterForKey(key objectivec.IObject) int16 {
	rv := objc.SendIfResponds[int16](p.ID, objc.Sel("formaterForKey:"), key)
	return rv
}
func (p PLEntry) HasAppIdentifierKeys() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("hasAppIdentifierKeys"))
	return rv
}
func (p PLEntry) IsKeyAggregateValue(value objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("isKeyAggregateValue:"), value)
	return rv
}
func (p PLEntry) IsKeyDynamic(dynamic objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("isKeyDynamic:"), dynamic)
	return rv
}
func (p PLEntry) IsPPSEnabled() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("isPPSEnabled"))
	return rv
}
func (p PLEntry) KeyValuePathForKey(key objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("keyValuePathForKey:"), key)
	return objectivec.Object{ID: rv}
}
func (p PLEntry) LoadDynamicKeys() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("loadDynamicKeys"))
}
func (p PLEntry) ObjectForKey(key objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("objectForKey:"), key)
	return objectivec.Object{ID: rv}
}
func (p PLEntry) ObjectForKeyedSubscript(subscript objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("objectForKeyedSubscript:"), subscript)
	return objectivec.Object{ID: rv}
}
func (p PLEntry) RemoveObjectForKey(key objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("removeObjectForKey:"), key)
}
func (p PLEntry) Serialized() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("serialized"))
	return objectivec.Object{ID: rv}
}
func (p PLEntry) SerializedForJSON() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("serializedForJSON"))
	return objectivec.Object{ID: rv}
}
func (p PLEntry) SetDynamicObjectsFromRawData(data objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setDynamicObjectsFromRawData:"), data)
}
func (p PLEntry) SetObjectForKey(object objectivec.IObject, key objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setObject:forKey:"), object, key)
}
func (p PLEntry) SetObjectForKeyedSubscript(object objectivec.IObject, subscript objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setObject:forKeyedSubscript:"), object, subscript)
}
func (p PLEntry) SetObjectsFromData(data objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setObjectsFromData:"), data)
}
func (p PLEntry) SetObjectsFromRawData(data objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setObjectsFromRawData:"), data)
}
func (p PLEntry) SetObjectsUsingMetricsFromData(data objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setObjectsUsingMetricsFromData:"), data)
}
func (p PLEntry) StaticArraySizeForKey(key objectivec.IObject) int32 {
	rv := objc.SendIfResponds[int32](p.ID, objc.Sel("staticArraySizeForKey:"), key)
	return rv
}
func (p PLEntry) UnitForKey(key objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("unitForKey:"), key)
	return objectivec.Object{ID: rv}
}
func (p PLEntry) InitEntryWithData(data objectivec.IObject) PLEntry {
	rv := objc.SendIfResponds[PLEntry](p.ID, objc.Sel("initEntryWithData:"), data)
	return rv
}
func (p PLEntry) InitEntryWithRawData(data objectivec.IObject) PLEntry {
	rv := objc.SendIfResponds[PLEntry](p.ID, objc.Sel("initEntryWithRawData:"), data)
	return rv
}
func (p PLEntry) InitWithEntryDate(date objectivec.IObject) PLEntry {
	rv := objc.SendIfResponds[PLEntry](p.ID, objc.Sel("initWithEntryDate:"), date)
	return rv
}
func (p PLEntry) InitWithEntryKey(key objectivec.IObject) PLEntry {
	rv := objc.SendIfResponds[PLEntry](p.ID, objc.Sel("initWithEntryKey:"), key)
	return rv
}
func (p PLEntry) InitWithEntryKeyWithData(key objectivec.IObject, data objectivec.IObject) PLEntry {
	rv := objc.SendIfResponds[PLEntry](p.ID, objc.Sel("initWithEntryKey:withData:"), key, data)
	return rv
}
func (p PLEntry) InitWithEntryKeyWithDate(key objectivec.IObject, date objectivec.IObject) PLEntry {
	rv := objc.SendIfResponds[PLEntry](p.ID, objc.Sel("initWithEntryKey:withDate:"), key, date)
	return rv
}
func (p PLEntry) InitWithEntryKeyWithDateCapacity(key objectivec.IObject, date objectivec.IObject, capacity uint64) PLEntry {
	rv := objc.SendIfResponds[PLEntry](p.ID, objc.Sel("initWithEntryKey:withDate:capacity:"), key, date, capacity)
	return rv
}
func (p PLEntry) InitWithEntryKeyWithRawData(key objectivec.IObject, data objectivec.IObject) PLEntry {
	rv := objc.SendIfResponds[PLEntry](p.ID, objc.Sel("initWithEntryKey:withRawData:"), key, data)
	return rv
}

func (_PLEntryClass PLEntryClass) ClassForEntryKey(key objectivec.IObject) objc.Class {
	rv := objc.SendIfResponds[objc.Class](objc.ID(_PLEntryClass.class), objc.Sel("classForEntryKey:"), key)
	return rv
}
func (_PLEntryClass PLEntryClass) DataFormatForMetricAuxiliaryMetrics(metric objectivec.IObject, metrics objectivec.IObject) int16 {
	rv := objc.SendIfResponds[int16](objc.ID(_PLEntryClass.class), objc.Sel("dataFormatForMetric:auxiliaryMetrics:"), metric, metrics)
	return rv
}
func (_PLEntryClass PLEntryClass) EntryWithEntryKeyWithData(key objectivec.IObject, data objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLEntryClass.class), objc.Sel("entryWithEntryKey:withData:"), key, data)
	return objectivec.Object{ID: rv}
}
func (_PLEntryClass PLEntryClass) EntryWithEntryKeyWithRawData(key objectivec.IObject, data objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLEntryClass.class), objc.Sel("entryWithEntryKey:withRawData:"), key, data)
	return objectivec.Object{ID: rv}
}
func (_PLEntryClass PLEntryClass) RegisterEntry(entry objc.Class) {
	objc.SendIfResponds[struct{}](objc.ID(_PLEntryClass.class), objc.Sel("registerEntry:"), entry)
}
func (_PLEntryClass PLEntryClass) SummarizeAggregateEntries(entries objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLEntryClass.class), objc.Sel("summarizeAggregateEntries:"), entries)
	return objectivec.Object{ID: rv}
}
func (_PLEntryClass PLEntryClass) SummarizeAggregateEntriesWithPrimaryKeys(entries objectivec.IObject, keys objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLEntryClass.class), objc.Sel("summarizeAggregateEntries:withPrimaryKeys:"), entries, keys)
	return objectivec.Object{ID: rv}
}

func (p PLEntry) DMAKeys() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("DMAKeys"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (p PLEntry) ArrayKeys() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("arrayKeys"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (p PLEntry) DefinedKeys() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("definedKeys"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (p PLEntry) Dictionary() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("dictionary"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (p PLEntry) SetDictionary(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setDictionary:"), value)
}
func (p PLEntry) DynamicKeys() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("dynamicKeys"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (p PLEntry) EntryDate() foundation.NSDate {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("entryDate"))
	return foundation.NSDateFromID(objc.ID(rv))
}
func (p PLEntry) SetEntryDate(value foundation.NSDate) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setEntryDate:"), value)
}
func (p PLEntry) EntryDefinition() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("entryDefinition"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (p PLEntry) SetEntryDefinition(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setEntryDefinition:"), value)
}
func (p PLEntry) EntryID() int64 {
	rv := objc.SendIfResponds[int64](p.ID, objc.Sel("entryID"))
	return rv
}
func (p PLEntry) SetEntryID(value int64) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setEntryID:"), value)
}
func (p PLEntry) EntryKey() string {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("entryKey"))
	return foundation.NSStringFromID(rv).String()
}
func (p PLEntry) SetEntryKey(value string) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setEntryKey:"), objc.String(value))
}
func (p PLEntry) ExistsInDB() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("existsInDB"))
	return rv
}
func (p PLEntry) SetExistsInDB(value bool) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setExistsInDB:"), value)
}
func (p PLEntry) HasArrayKeys() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("hasArrayKeys"))
	return rv
}
func (p PLEntry) HasDMAKeys() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("hasDMAKeys"))
	return rv
}
func (p PLEntry) HasDynamicKeys() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("hasDynamicKeys"))
	return rv
}
func (p PLEntry) IsErrorEntry() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("isErrorEntry"))
	return rv
}
func (p PLEntry) SetIsErrorEntry(value bool) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setIsErrorEntry:"), value)
}
func (p PLEntry) Keys() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("keys"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (p PLEntry) Sem() objectivec.Object {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("sem"))
	return objectivec.ObjectFromID(objc.ID(rv))
}
func (p PLEntry) SetSem(value objectivec.Object) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setSem:"), value)
}
func (p PLEntry) SubEntryKey() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("subEntryKey"))
	return objectivec.Object{ID: rv}
}
func (p PLEntry) Values() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("allValues"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (p PLEntry) WriteToDB() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("writeToDB"))
	return rv
}
func (p PLEntry) SetWriteToDB(value bool) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setWriteToDB:"), value)
}
