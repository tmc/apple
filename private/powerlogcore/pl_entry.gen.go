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
//   - [PLEntry.Serialized]
//   - [PLEntry.RemoveObjectForKey]
//   - [PLEntry.ObjectForKeyedSubscript]
//   - [PLEntry.SerializedForJSON]
//   - [PLEntry.SetObjectForKey]
//   - [PLEntry.Compare]
//   - [PLEntry.SetObjectForKeyedSubscript]
//   - [PLEntry.AllValues]
//   - [PLEntry.ObjectForKey]
//   - [PLEntry.CompareOptions]
//   - [PLEntry.DescriptionRespectingAllowlist]
//   - [PLEntry.SetObjectsUsingMetricsFromData]
//   - [PLEntry.FormaterForKey]
//   - [PLEntry.LoadDynamicKeys]
//   - [PLEntry.CheckOverridesEntryDateWithNowDate]
//   - [PLEntry.DefinitionForKey]
//   - [PLEntry.FilterEntryLogging]
//   - [PLEntry.HasAppIdentifierKeys]
//   - [PLEntry.IsKeyAggregateValue]
//   - [PLEntry.IsKeyDynamic]
//   - [PLEntry.IsPPSEnabled]
//   - [PLEntry.KeyValuePathForKey]
//   - [PLEntry.SetDynamicObjectsFromRawData]
//   - [PLEntry.SetObjectsFromData]
//   - [PLEntry.SetObjectsFromRawData]
//   - [PLEntry.StaticArraySizeForKey]
//   - [PLEntry.UnitForKey]
//   - [PLEntry.InitEntryWithData]
//   - [PLEntry.InitEntryWithRawData]
//   - [PLEntry.InitWithEntryDate]
//   - [PLEntry.InitWithEntryKey]
//   - [PLEntry.InitWithEntryKeyWithData]
//   - [PLEntry.InitWithEntryKeyWithDate]
//   - [PLEntry.InitWithEntryKeyWithRawData]
//   - [PLEntry.EntryKey]
//   - [PLEntry.SetEntryKey]
//   - [PLEntry.Dictionary]
//   - [PLEntry.SetDictionary]
//   - [PLEntry.Sem]
//   - [PLEntry.SetSem]
//   - [PLEntry.Keys]
//   - [PLEntry.Values]
//   - [PLEntry.HasDynamicKeys]
//   - [PLEntry.HasArrayKeys]
//   - [PLEntry.HasDMAKeys]
//   - [PLEntry.DefinedKeys]
//   - [PLEntry.DynamicKeys]
//   - [PLEntry.ArrayKeys]
//   - [PLEntry.DMAKeys]
//   - [PLEntry.ExistsInDB]
//   - [PLEntry.SetExistsInDB]
//   - [PLEntry.IsErrorEntry]
//   - [PLEntry.SetIsErrorEntry]
//   - [PLEntry.WriteToDB]
//   - [PLEntry.SetWriteToDB]
//   - [PLEntry.EntryDefinition]
//   - [PLEntry.SetEntryDefinition]
//   - [PLEntry.EntryDate]
//   - [PLEntry.SetEntryDate]
//   - [PLEntry.SubEntryKey]
//   - [PLEntry.EntryID]
//   - [PLEntry.SetEntryID]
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
//   - [IPLEntry.Serialized]
//   - [IPLEntry.RemoveObjectForKey]
//   - [IPLEntry.ObjectForKeyedSubscript]
//   - [IPLEntry.SerializedForJSON]
//   - [IPLEntry.SetObjectForKey]
//   - [IPLEntry.Compare]
//   - [IPLEntry.SetObjectForKeyedSubscript]
//   - [IPLEntry.AllValues]
//   - [IPLEntry.ObjectForKey]
//   - [IPLEntry.CompareOptions]
//   - [IPLEntry.DescriptionRespectingAllowlist]
//   - [IPLEntry.SetObjectsUsingMetricsFromData]
//   - [IPLEntry.FormaterForKey]
//   - [IPLEntry.LoadDynamicKeys]
//   - [IPLEntry.CheckOverridesEntryDateWithNowDate]
//   - [IPLEntry.DefinitionForKey]
//   - [IPLEntry.FilterEntryLogging]
//   - [IPLEntry.HasAppIdentifierKeys]
//   - [IPLEntry.IsKeyAggregateValue]
//   - [IPLEntry.IsKeyDynamic]
//   - [IPLEntry.IsPPSEnabled]
//   - [IPLEntry.KeyValuePathForKey]
//   - [IPLEntry.SetDynamicObjectsFromRawData]
//   - [IPLEntry.SetObjectsFromData]
//   - [IPLEntry.SetObjectsFromRawData]
//   - [IPLEntry.StaticArraySizeForKey]
//   - [IPLEntry.UnitForKey]
//   - [IPLEntry.InitEntryWithData]
//   - [IPLEntry.InitEntryWithRawData]
//   - [IPLEntry.InitWithEntryDate]
//   - [IPLEntry.InitWithEntryKey]
//   - [IPLEntry.InitWithEntryKeyWithData]
//   - [IPLEntry.InitWithEntryKeyWithDate]
//   - [IPLEntry.InitWithEntryKeyWithRawData]
//   - [IPLEntry.EntryKey]
//   - [IPLEntry.SetEntryKey]
//   - [IPLEntry.Dictionary]
//   - [IPLEntry.SetDictionary]
//   - [IPLEntry.Sem]
//   - [IPLEntry.SetSem]
//   - [IPLEntry.Keys]
//   - [IPLEntry.Values]
//   - [IPLEntry.HasDynamicKeys]
//   - [IPLEntry.HasArrayKeys]
//   - [IPLEntry.HasDMAKeys]
//   - [IPLEntry.DefinedKeys]
//   - [IPLEntry.DynamicKeys]
//   - [IPLEntry.ArrayKeys]
//   - [IPLEntry.DMAKeys]
//   - [IPLEntry.ExistsInDB]
//   - [IPLEntry.SetExistsInDB]
//   - [IPLEntry.IsErrorEntry]
//   - [IPLEntry.SetIsErrorEntry]
//   - [IPLEntry.WriteToDB]
//   - [IPLEntry.SetWriteToDB]
//   - [IPLEntry.EntryDefinition]
//   - [IPLEntry.SetEntryDefinition]
//   - [IPLEntry.EntryDate]
//   - [IPLEntry.SetEntryDate]
//   - [IPLEntry.SubEntryKey]
//   - [IPLEntry.EntryID]
//   - [IPLEntry.SetEntryID]
type IPLEntry interface {
	objectivec.IObject

	// Topic: Methods

	Serialized() objectivec.IObject
	RemoveObjectForKey(key objectivec.IObject)
	ObjectForKeyedSubscript(subscript objectivec.IObject) objectivec.IObject
	SerializedForJSON() objectivec.IObject
	SetObjectForKey(object objectivec.IObject, key objectivec.IObject)
	Compare(compare objectivec.IObject) int64
	SetObjectForKeyedSubscript(object objectivec.IObject, subscript objectivec.IObject)
	AllValues() objectivec.IObject
	ObjectForKey(key objectivec.IObject) objectivec.IObject
	CompareOptions(compare objectivec.IObject, options int16) int64
	DescriptionRespectingAllowlist(allowlist bool) objectivec.IObject
	SetObjectsUsingMetricsFromData(data objectivec.IObject)
	FormaterForKey(key objectivec.IObject) int16
	LoadDynamicKeys()
	CheckOverridesEntryDateWithNowDate(date objectivec.IObject)
	DefinitionForKey(key objectivec.IObject) objectivec.IObject
	FilterEntryLogging() bool
	HasAppIdentifierKeys() bool
	IsKeyAggregateValue(value objectivec.IObject) bool
	IsKeyDynamic(dynamic objectivec.IObject) bool
	IsPPSEnabled() bool
	KeyValuePathForKey(key objectivec.IObject) objectivec.IObject
	SetDynamicObjectsFromRawData(data objectivec.IObject)
	SetObjectsFromData(data objectivec.IObject)
	SetObjectsFromRawData(data objectivec.IObject)
	StaticArraySizeForKey(key objectivec.IObject) int
	UnitForKey(key objectivec.IObject) objectivec.IObject
	InitEntryWithData(data objectivec.IObject) PLEntry
	InitEntryWithRawData(data objectivec.IObject) PLEntry
	InitWithEntryDate(date objectivec.IObject) PLEntry
	InitWithEntryKey(key objectivec.IObject) PLEntry
	InitWithEntryKeyWithData(key objectivec.IObject, data objectivec.IObject) PLEntry
	InitWithEntryKeyWithDate(key objectivec.IObject, date objectivec.IObject) PLEntry
	InitWithEntryKeyWithRawData(key objectivec.IObject, data objectivec.IObject) PLEntry
	EntryKey() string
	SetEntryKey(value string)
	Dictionary() foundation.INSDictionary
	SetDictionary(value foundation.INSDictionary)
	Sem() objectivec.Object
	SetSem(value objectivec.Object)
	Keys() foundation.INSArray
	Values() foundation.INSArray
	HasDynamicKeys() bool
	HasArrayKeys() bool
	HasDMAKeys() bool
	DefinedKeys() foundation.INSArray
	DynamicKeys() foundation.INSArray
	ArrayKeys() foundation.INSArray
	DMAKeys() foundation.INSArray
	ExistsInDB() bool
	SetExistsInDB(value bool)
	IsErrorEntry() bool
	SetIsErrorEntry(value bool)
	WriteToDB() bool
	SetWriteToDB(value bool)
	EntryDefinition() foundation.INSDictionary
	SetEntryDefinition(value foundation.INSDictionary)
	EntryDate() foundation.NSDate
	SetEntryDate(value foundation.NSDate)
	SubEntryKey() objectivec.IObject
	EntryID() int64
	SetEntryID(value int64)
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
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initEntryWithData:"), data)
	return PLEntryFromID(rv)
}

func NewPLEntryEntryWithRawData(data objectivec.IObject) PLEntry {
	instance := getPLEntryClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initEntryWithRawData:"), data)
	return PLEntryFromID(rv)
}

func NewPLEntryWithEntryDate(date objectivec.IObject) PLEntry {
	instance := getPLEntryClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithEntryDate:"), date)
	return PLEntryFromID(rv)
}

func NewPLEntryWithEntryKey(key objectivec.IObject) PLEntry {
	instance := getPLEntryClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithEntryKey:"), key)
	return PLEntryFromID(rv)
}

func NewPLEntryWithEntryKeyWithData(key objectivec.IObject, data objectivec.IObject) PLEntry {
	instance := getPLEntryClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithEntryKey:withData:"), key, data)
	return PLEntryFromID(rv)
}

func NewPLEntryWithEntryKeyWithDate(key objectivec.IObject, date objectivec.IObject) PLEntry {
	instance := getPLEntryClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithEntryKey:withDate:"), key, date)
	return PLEntryFromID(rv)
}

func NewPLEntryWithEntryKeyWithRawData(key objectivec.IObject, data objectivec.IObject) PLEntry {
	instance := getPLEntryClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithEntryKey:withRawData:"), key, data)
	return PLEntryFromID(rv)
}

func (p PLEntry) Serialized() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("serialized"))
	return objectivec.Object{ID: rv}
}
func (p PLEntry) RemoveObjectForKey(key objectivec.IObject) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("removeObjectForKey:"), key)
}
func (p PLEntry) ObjectForKeyedSubscript(subscript objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("objectForKeyedSubscript:"), subscript)
	return objectivec.Object{ID: rv}
}
func (p PLEntry) SerializedForJSON() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("serializedForJSON"))
	return objectivec.Object{ID: rv}
}
func (p PLEntry) SetObjectForKey(object objectivec.IObject, key objectivec.IObject) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("setObject:forKey:"), object, key)
}
func (p PLEntry) Compare(compare objectivec.IObject) int64 {
	rv := objc.SendIfResponds[int64](p.ID, objc.Sel("compare:"), compare)
	return rv
}
func (p PLEntry) SetObjectForKeyedSubscript(object objectivec.IObject, subscript objectivec.IObject) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("setObject:forKeyedSubscript:"), object, subscript)
}
func (p PLEntry) AllValues() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("allValues"))
	return objectivec.Object{ID: rv}
}
func (p PLEntry) ObjectForKey(key objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("objectForKey:"), key)
	return objectivec.Object{ID: rv}
}
func (p PLEntry) CompareOptions(compare objectivec.IObject, options int16) int64 {
	rv := objc.SendIfResponds[int64](p.ID, objc.Sel("compare:options:"), compare, options)
	return rv
}
func (p PLEntry) DescriptionRespectingAllowlist(allowlist bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("descriptionRespectingAllowlist:"), allowlist)
	return objectivec.Object{ID: rv}
}
func (p PLEntry) SetObjectsUsingMetricsFromData(data objectivec.IObject) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("setObjectsUsingMetricsFromData:"), data)
}
func (p PLEntry) FormaterForKey(key objectivec.IObject) int16 {
	rv := objc.SendIfResponds[int16](p.ID, objc.Sel("formaterForKey:"), key)
	return rv
}
func (p PLEntry) LoadDynamicKeys() {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("loadDynamicKeys"))
}
func (p PLEntry) CheckOverridesEntryDateWithNowDate(date objectivec.IObject) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("checkOverridesEntryDateWithNowDate:"), date)
}
func (p PLEntry) DefinitionForKey(key objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("definitionForKey:"), key)
	return objectivec.Object{ID: rv}
}
func (p PLEntry) FilterEntryLogging() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("filterEntryLogging"))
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
func (p PLEntry) SetDynamicObjectsFromRawData(data objectivec.IObject) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("setDynamicObjectsFromRawData:"), data)
}
func (p PLEntry) SetObjectsFromData(data objectivec.IObject) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("setObjectsFromData:"), data)
}
func (p PLEntry) SetObjectsFromRawData(data objectivec.IObject) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("setObjectsFromRawData:"), data)
}
func (p PLEntry) StaticArraySizeForKey(key objectivec.IObject) int {
	rv := objc.SendIfResponds[int](p.ID, objc.Sel("staticArraySizeForKey:"), key)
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
func (p PLEntry) InitWithEntryKeyWithRawData(key objectivec.IObject, data objectivec.IObject) PLEntry {
	rv := objc.SendIfResponds[PLEntry](p.ID, objc.Sel("initWithEntryKey:withRawData:"), key, data)
	return rv
}

func (_PLEntryClass PLEntryClass) ClassForEntryKey(key objectivec.IObject) objectivec.Class {
	rv := objc.SendIfResponds[objectivec.Class](objc.ID(_PLEntryClass.class), objc.Sel("classForEntryKey:"), key)
	return objectivec.Class(rv)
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
func (_PLEntryClass PLEntryClass) RegisterEntry(entry objectivec.Class) {
	objc.SendIfResponds[objc.ID](objc.ID(_PLEntryClass.class), objc.Sel("registerEntry:"), entry)
}
func (_PLEntryClass PLEntryClass) SummarizeAggregateEntries(entries objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLEntryClass.class), objc.Sel("summarizeAggregateEntries:"), entries)
	return objectivec.Object{ID: rv}
}
func (_PLEntryClass PLEntryClass) SummarizeAggregateEntriesWithPrimaryKeys(entries objectivec.IObject, keys objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLEntryClass.class), objc.Sel("summarizeAggregateEntries:withPrimaryKeys:"), entries, keys)
	return objectivec.Object{ID: rv}
}

func (p PLEntry) Dictionary() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("dictionary"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (p PLEntry) SetDictionary(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setDictionary:"), value)
}
func (p PLEntry) Sem() objectivec.Object {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("sem"))
	return objectivec.ObjectFromID(objc.ID(rv))
}
func (p PLEntry) SetSem(value objectivec.Object) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setSem:"), value)
}
func (p PLEntry) Keys() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("keys"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (p PLEntry) Values() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("values"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (p PLEntry) HasDynamicKeys() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("hasDynamicKeys"))
	return rv
}
func (p PLEntry) HasArrayKeys() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("hasArrayKeys"))
	return rv
}
func (p PLEntry) HasDMAKeys() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("hasDMAKeys"))
	return rv
}
func (p PLEntry) DefinedKeys() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("definedKeys"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (p PLEntry) DynamicKeys() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("dynamicKeys"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (p PLEntry) ArrayKeys() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("arrayKeys"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (p PLEntry) DMAKeys() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("DMAKeys"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (p PLEntry) ExistsInDB() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("existsInDB"))
	return rv
}
func (p PLEntry) SetExistsInDB(value bool) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setExistsInDB:"), value)
}
func (p PLEntry) IsErrorEntry() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("isErrorEntry"))
	return rv
}
func (p PLEntry) SetIsErrorEntry(value bool) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setIsErrorEntry:"), value)
}
func (p PLEntry) WriteToDB() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("writeToDB"))
	return rv
}
func (p PLEntry) SetWriteToDB(value bool) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setWriteToDB:"), value)
}
func (p PLEntry) EntryDefinition() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("entryDefinition"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (p PLEntry) SetEntryDefinition(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setEntryDefinition:"), value)
}
func (p PLEntry) EntryDate() foundation.NSDate {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("entryDate"))
	return foundation.NSDateFromID(objc.ID(rv))
}
func (p PLEntry) SetEntryDate(value foundation.NSDate) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setEntryDate:"), value)
}
func (p PLEntry) EntryKey() string {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("entryKey"))
	return foundation.NSStringFromID(rv).String()
}
func (p PLEntry) SetEntryKey(value string) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setEntryKey:"), objc.String(value))
}
func (p PLEntry) SubEntryKey() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("subEntryKey"))
	return objectivec.Object{ID: rv}
}
func (p PLEntry) EntryID() int64 {
	rv := objc.SendIfResponds[int64](p.ID, objc.Sel("entryID"))
	return rv
}
func (p PLEntry) SetEntryID(value int64) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setEntryID:"), value)
}
