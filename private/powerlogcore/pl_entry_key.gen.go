// Code generated from Apple documentation for powerlogcore. DO NOT EDIT.

package powerlogcore

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [PLEntryKey] class.
var (
	_PLEntryKeyClass     PLEntryKeyClass
	_PLEntryKeyClassOnce sync.Once
)

func getPLEntryKeyClass() PLEntryKeyClass {
	_PLEntryKeyClassOnce.Do(func() {
		_PLEntryKeyClass = PLEntryKeyClass{class: objc.GetClass("PLEntryKey")}
	})
	return _PLEntryKeyClass
}

// GetPLEntryKeyClass returns the class object for PLEntryKey.
func GetPLEntryKeyClass() PLEntryKeyClass {
	return getPLEntryKeyClass()
}

type PLEntryKeyClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (pc PLEntryKeyClass) Class() objc.Class {
	return pc.class
}

// Alloc allocates memory for a new instance of the class.
func (pc PLEntryKeyClass) Alloc() PLEntryKey {
	rv := objc.SendIfResponds[PLEntryKey](objc.ID(pc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [PLEntryKey.BaseEntryKey]
//   - [PLEntryKey.SetBaseEntryKey]
//   - [PLEntryKey.CopyWithIsDynamic]
//   - [PLEntryKey.CopyWithTimeIntervalRange]
//   - [PLEntryKey.CopyWithWildCardName]
//   - [PLEntryKey.EntryKey]
//   - [PLEntryKey.EntryName]
//   - [PLEntryKey.EntryType]
//   - [PLEntryKey.IsDynamic]
//   - [PLEntryKey.SetIsDynamic]
//   - [PLEntryKey.OperatorClass]
//   - [PLEntryKey.OperatorName]
//   - [PLEntryKey.TimeIntervalRange]
//   - [PLEntryKey.SetTimeIntervalRange]
//   - [PLEntryKey.WildCardName]
//   - [PLEntryKey.SetWildCardName]
//   - [PLEntryKey.InitWithOperatorNameWithEntryTypeWithEntryName]
type PLEntryKey struct {
	objectivec.Object
}

// PLEntryKeyFromID constructs a [PLEntryKey] from an objc.ID.
func PLEntryKeyFromID(id objc.ID) PLEntryKey {
	return PLEntryKey{objectivec.Object{ID: id}}
}

// Ensure PLEntryKey implements IPLEntryKey.
var _ IPLEntryKey = PLEntryKey{}

// An interface definition for the [PLEntryKey] class.
//
// # Methods
//
//   - [IPLEntryKey.BaseEntryKey]
//   - [IPLEntryKey.SetBaseEntryKey]
//   - [IPLEntryKey.CopyWithIsDynamic]
//   - [IPLEntryKey.CopyWithTimeIntervalRange]
//   - [IPLEntryKey.CopyWithWildCardName]
//   - [IPLEntryKey.EntryKey]
//   - [IPLEntryKey.EntryName]
//   - [IPLEntryKey.EntryType]
//   - [IPLEntryKey.IsDynamic]
//   - [IPLEntryKey.SetIsDynamic]
//   - [IPLEntryKey.OperatorClass]
//   - [IPLEntryKey.OperatorName]
//   - [IPLEntryKey.TimeIntervalRange]
//   - [IPLEntryKey.SetTimeIntervalRange]
//   - [IPLEntryKey.WildCardName]
//   - [IPLEntryKey.SetWildCardName]
//   - [IPLEntryKey.InitWithOperatorNameWithEntryTypeWithEntryName]
type IPLEntryKey interface {
	objectivec.IObject

	// Topic: Methods

	BaseEntryKey() IPLEntryKey
	SetBaseEntryKey(value IPLEntryKey)
	CopyWithIsDynamic(dynamic bool) objectivec.IObject
	CopyWithTimeIntervalRange(range_ PLTimeIntervalRange) objectivec.IObject
	CopyWithWildCardName(name objectivec.IObject) objectivec.IObject
	EntryKey() string
	EntryName() string
	EntryType() string
	IsDynamic() bool
	SetIsDynamic(value bool)
	OperatorClass() objc.Class
	OperatorName() string
	TimeIntervalRange() PLTimeIntervalRange
	SetTimeIntervalRange(value PLTimeIntervalRange)
	WildCardName() string
	SetWildCardName(value string)
	InitWithOperatorNameWithEntryTypeWithEntryName(name objectivec.IObject, type_ objectivec.IObject, name2 objectivec.IObject) PLEntryKey
}

// Init initializes the instance.
func (p PLEntryKey) Init() PLEntryKey {
	rv := objc.SendIfResponds[PLEntryKey](p.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (p PLEntryKey) Autorelease() PLEntryKey {
	rv := objc.SendIfResponds[PLEntryKey](p.ID, objc.Sel("autorelease"))
	return rv
}

// NewPLEntryKey creates a new PLEntryKey instance.
func NewPLEntryKey() PLEntryKey {
	class := getPLEntryKeyClass()
	rv := objc.SendIfResponds[PLEntryKey](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewPLEntryKeyWithOperatorNameWithEntryTypeWithEntryName(name objectivec.IObject, type_ objectivec.IObject, name2 objectivec.IObject) PLEntryKey {
	instance := getPLEntryKeyClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithOperatorName:withEntryType:withEntryName:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return PLEntryKey{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithOperatorName:withEntryType:withEntryName:"), name, type_, name2)
	return PLEntryKeyFromID(rv)
}

func (p PLEntryKey) CopyWithIsDynamic(dynamic bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("copyWithIsDynamic:"), dynamic)
	return objectivec.Object{ID: rv}
}
func (p PLEntryKey) CopyWithTimeIntervalRange(range_ PLTimeIntervalRange) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("copyWithTimeIntervalRange:"), range_)
	return objectivec.Object{ID: rv}
}
func (p PLEntryKey) CopyWithWildCardName(name objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("copyWithWildCardName:"), name)
	return objectivec.Object{ID: rv}
}
func (p PLEntryKey) InitWithOperatorNameWithEntryTypeWithEntryName(name objectivec.IObject, type_ objectivec.IObject, name2 objectivec.IObject) PLEntryKey {
	rv := objc.SendIfResponds[PLEntryKey](p.ID, objc.Sel("initWithOperatorName:withEntryType:withEntryName:"), name, type_, name2)
	return rv
}

func (_PLEntryKeyClass PLEntryKeyClass) PLEntryAggregateKeysForOperator(operator objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLEntryKeyClass.class), objc.Sel("PLEntryAggregateKeysForOperator:"), operator)
	return objectivec.Object{ID: rv}
}
func (_PLEntryKeyClass PLEntryKeyClass) PLEntryAggregateKeysForOperatorClass(class objc.Class) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLEntryKeyClass.class), objc.Sel("PLEntryAggregateKeysForOperatorClass:"), class)
	return objectivec.Object{ID: rv}
}
func (_PLEntryKeyClass PLEntryKeyClass) PLEntryAggregateKeysForOperatorName(name objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLEntryKeyClass.class), objc.Sel("PLEntryAggregateKeysForOperatorName:"), name)
	return objectivec.Object{ID: rv}
}
func (_PLEntryKeyClass PLEntryKeyClass) PLEntryKeyForEntryKey(key objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLEntryKeyClass.class), objc.Sel("PLEntryKeyForEntryKey:"), key)
	return objectivec.Object{ID: rv}
}
func (_PLEntryKeyClass PLEntryKeyClass) PLEntryKeyForOperatorNameWithTypeWithName(name objectivec.IObject, type_ objectivec.IObject, name2 objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLEntryKeyClass.class), objc.Sel("PLEntryKeyForOperatorName:withType:withName:"), name, type_, name2)
	return objectivec.Object{ID: rv}
}
func (_PLEntryKeyClass PLEntryKeyClass) PLEntryKeyForOperatorNameWithTypeWithNameWithWildCardNameIsDynamic(name objectivec.IObject, type_ objectivec.IObject, name2 objectivec.IObject, name3 objectivec.IObject, dynamic bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLEntryKeyClass.class), objc.Sel("PLEntryKeyForOperatorName:withType:withName:withWildCardName:isDynamic:"), name, type_, name2, name3, dynamic)
	return objectivec.Object{ID: rv}
}
func (_PLEntryKeyClass PLEntryKeyClass) PLEntryKeyStringsForTasking() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLEntryKeyClass.class), objc.Sel("PLEntryKeyStringsForTasking"))
	return objectivec.Object{ID: rv}
}
func (_PLEntryKeyClass PLEntryKeyClass) PLEntryKeyStringsForTaskingReset() {
	objc.SendIfResponds[struct{}](objc.ID(_PLEntryKeyClass.class), objc.Sel("PLEntryKeyStringsForTaskingReset"))
}
func (_PLEntryKeyClass PLEntryKeyClass) PLEntryKeysForEntryType(type_ objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLEntryKeyClass.class), objc.Sel("PLEntryKeysForEntryType:"), type_)
	return objectivec.Object{ID: rv}
}
func (_PLEntryKeyClass PLEntryKeyClass) AddPLEntryKey(key objectivec.IObject) {
	objc.SendIfResponds[struct{}](objc.ID(_PLEntryKeyClass.class), objc.Sel("addPLEntryKey:"), key)
}
func (_PLEntryKeyClass PLEntryKeyClass) AddPLEntryKeyStringToTasking(tasking objectivec.IObject) {
	objc.SendIfResponds[struct{}](objc.ID(_PLEntryKeyClass.class), objc.Sel("addPLEntryKeyStringToTasking:"), tasking)
}
func (_PLEntryKeyClass PLEntryKeyClass) BaseEntryKeyForEntryKey(key objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLEntryKeyClass.class), objc.Sel("baseEntryKeyForEntryKey:"), key)
	return objectivec.Object{ID: rv}
}
func (_PLEntryKeyClass PLEntryKeyClass) DynamicEntryKeyForEntryKey(key objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLEntryKeyClass.class), objc.Sel("dynamicEntryKeyForEntryKey:"), key)
	return objectivec.Object{ID: rv}
}
func (_PLEntryKeyClass PLEntryKeyClass) EntryKeyForOperatorNameWithTypeWithName(name objectivec.IObject, type_ objectivec.IObject, name2 objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLEntryKeyClass.class), objc.Sel("entryKeyForOperatorName:withType:withName:"), name, type_, name2)
	return objectivec.Object{ID: rv}
}
func (_PLEntryKeyClass PLEntryKeyClass) EntryKeyForOperatorNameWithTypeWithNameIsDynamic(name objectivec.IObject, type_ objectivec.IObject, name2 objectivec.IObject, dynamic bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLEntryKeyClass.class), objc.Sel("entryKeyForOperatorName:withType:withName:isDynamic:"), name, type_, name2, dynamic)
	return objectivec.Object{ID: rv}
}
func (_PLEntryKeyClass PLEntryKeyClass) EntryKeyForOperatorNameWithTypeWithNameWithWildCardName(name objectivec.IObject, type_ objectivec.IObject, name2 objectivec.IObject, name3 objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLEntryKeyClass.class), objc.Sel("entryKeyForOperatorName:withType:withName:withWildCardName:"), name, type_, name2, name3)
	return objectivec.Object{ID: rv}
}
func (_PLEntryKeyClass PLEntryKeyClass) EntryKeyForOperatorNameWithTypeWithNameWithWildCardNameIsDynamic(name objectivec.IObject, type_ objectivec.IObject, name2 objectivec.IObject, name3 objectivec.IObject, dynamic bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLEntryKeyClass.class), objc.Sel("entryKeyForOperatorName:withType:withName:withWildCardName:isDynamic:"), name, type_, name2, name3, dynamic)
	return objectivec.Object{ID: rv}
}
func (_PLEntryKeyClass PLEntryKeyClass) EntryKeyStringForOperatorNameWithTypeWithName(name objectivec.IObject, type_ objectivec.IObject, name2 objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLEntryKeyClass.class), objc.Sel("entryKeyStringForOperatorName:withType:withName:"), name, type_, name2)
	return objectivec.Object{ID: rv}
}
func (_PLEntryKeyClass PLEntryKeyClass) EntryKeysForOperator(operator objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLEntryKeyClass.class), objc.Sel("entryKeysForOperator:"), operator)
	return objectivec.Object{ID: rv}
}
func (_PLEntryKeyClass PLEntryKeyClass) EntryKeysForOperatorClass(class objc.Class) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLEntryKeyClass.class), objc.Sel("entryKeysForOperatorClass:"), class)
	return objectivec.Object{ID: rv}
}
func (_PLEntryKeyClass PLEntryKeyClass) EntryKeysForOperatorName(name objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLEntryKeyClass.class), objc.Sel("entryKeysForOperatorName:"), name)
	return objectivec.Object{ID: rv}
}
func (_PLEntryKeyClass PLEntryKeyClass) EntryKeysForOperatorNameCopy(copy_ objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLEntryKeyClass.class), objc.Sel("entryKeysForOperatorNameCopy:"), copy_)
	return objectivec.Object{ID: rv}
}
func (_PLEntryKeyClass PLEntryKeyClass) IsEntryKeySetupForOperatorName(setup objectivec.IObject, name objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLEntryKeyClass.class), objc.Sel("isEntryKeySetup:forOperatorName:"), setup, name)
	return rv
}
func (_PLEntryKeyClass PLEntryKeyClass) OperatorClassForEntryKey(key objectivec.IObject) objc.Class {
	rv := objc.SendIfResponds[objc.Class](objc.ID(_PLEntryKeyClass.class), objc.Sel("operatorClassForEntryKey:"), key)
	return rv
}
func (_PLEntryKeyClass PLEntryKeyClass) OperatorNameForEntryKey(key objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLEntryKeyClass.class), objc.Sel("operatorNameForEntryKey:"), key)
	return objectivec.Object{ID: rv}
}
func (_PLEntryKeyClass PLEntryKeyClass) SetupEntryObjectsForOperatorClass(class objc.Class) {
	objc.SendIfResponds[struct{}](objc.ID(_PLEntryKeyClass.class), objc.Sel("setupEntryObjectsForOperatorClass:"), class)
}
func (_PLEntryKeyClass PLEntryKeyClass) ShouldConfigureAdditionalTableWithTypeWithName(table objectivec.IObject, type_ objectivec.IObject, name objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLEntryKeyClass.class), objc.Sel("shouldConfigureAdditionalTable:withType:withName:"), table, type_, name)
	return rv
}
func (_PLEntryKeyClass PLEntryKeyClass) ShouldConfigureTableWithTypeWithNameWithConfigs(table objectivec.IObject, type_ objectivec.IObject, name objectivec.IObject, configs objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLEntryKeyClass.class), objc.Sel("shouldConfigureTable:withType:withName:withConfigs:"), table, type_, name, configs)
	return rv
}
func (_PLEntryKeyClass PLEntryKeyClass) TimeIntervalRangeForEntryKey(key objectivec.IObject) PLTimeIntervalRange {
	rv := objc.SendIfResponds[PLTimeIntervalRange](objc.ID(_PLEntryKeyClass.class), objc.Sel("timeIntervalRangeForEntryKey:"), key)
	return PLTimeIntervalRange(rv)
}
func (_PLEntryKeyClass PLEntryKeyClass) TimeintervalRangeEntryKeyForEntryKeyWithTimeIntervalRange(key objectivec.IObject, range_ PLTimeIntervalRange) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLEntryKeyClass.class), objc.Sel("timeintervalRangeEntryKeyForEntryKey:withTimeIntervalRange:"), key, range_)
	return objectivec.Object{ID: rv}
}
func (_PLEntryKeyClass PLEntryKeyClass) WildCardForEntryKey(key objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLEntryKeyClass.class), objc.Sel("wildCardForEntryKey:"), key)
	return objectivec.Object{ID: rv}
}

func (p PLEntryKey) BaseEntryKey() IPLEntryKey {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("baseEntryKey"))
	return PLEntryKeyFromID(objc.ID(rv))
}
func (p PLEntryKey) SetBaseEntryKey(value IPLEntryKey) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setBaseEntryKey:"), value)
}
func (p PLEntryKey) EntryKey() string {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("entryKey"))
	return foundation.NSStringFromID(rv).String()
}
func (p PLEntryKey) EntryName() string {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("entryName"))
	return foundation.NSStringFromID(rv).String()
}
func (p PLEntryKey) EntryType() string {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("entryType"))
	return foundation.NSStringFromID(rv).String()
}
func (p PLEntryKey) IsDynamic() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("isDynamic"))
	return rv
}
func (p PLEntryKey) SetIsDynamic(value bool) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setIsDynamic:"), value)
}
func (p PLEntryKey) OperatorClass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](p.ID, objc.Sel("operatorClass"))
	return rv
}
func (p PLEntryKey) OperatorName() string {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("operatorName"))
	return foundation.NSStringFromID(rv).String()
}
func (p PLEntryKey) TimeIntervalRange() PLTimeIntervalRange {
	rv := objc.SendIfResponds[PLTimeIntervalRange](p.ID, objc.Sel("timeIntervalRange"))
	return PLTimeIntervalRange(rv)
}
func (p PLEntryKey) SetTimeIntervalRange(value PLTimeIntervalRange) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setTimeIntervalRange:"), value)
}
func (p PLEntryKey) WildCardName() string {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("wildCardName"))
	return foundation.NSStringFromID(rv).String()
}
func (p PLEntryKey) SetWildCardName(value string) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setWildCardName:"), objc.String(value))
}
