// Code generated from Apple documentation for powerlogcore. DO NOT EDIT.

package powerlogcore

import (
	"sync"
	"unsafe"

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
//   - [PLEntryKey.CopyWithTimeIntervalRange]
//   - [PLEntryKey.CopyWithWildCardName]
//   - [PLEntryKey.CopyWithIsDynamic]
//   - [PLEntryKey.InitWithOperatorNameWithEntryTypeWithEntryName]
//   - [PLEntryKey.WildCardName]
//   - [PLEntryKey.SetWildCardName]
//   - [PLEntryKey.IsDynamic]
//   - [PLEntryKey.SetIsDynamic]
//   - [PLEntryKey.TimeIntervalRange]
//   - [PLEntryKey.SetTimeIntervalRange]
//   - [PLEntryKey.BaseEntryKey]
//   - [PLEntryKey.SetBaseEntryKey]
//   - [PLEntryKey.EntryKey]
//   - [PLEntryKey.OperatorName]
//   - [PLEntryKey.OperatorClass]
//   - [PLEntryKey.EntryType]
//   - [PLEntryKey.EntryName]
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
//   - [IPLEntryKey.CopyWithTimeIntervalRange]
//   - [IPLEntryKey.CopyWithWildCardName]
//   - [IPLEntryKey.CopyWithIsDynamic]
//   - [IPLEntryKey.InitWithOperatorNameWithEntryTypeWithEntryName]
//   - [IPLEntryKey.WildCardName]
//   - [IPLEntryKey.SetWildCardName]
//   - [IPLEntryKey.IsDynamic]
//   - [IPLEntryKey.SetIsDynamic]
//   - [IPLEntryKey.TimeIntervalRange]
//   - [IPLEntryKey.SetTimeIntervalRange]
//   - [IPLEntryKey.BaseEntryKey]
//   - [IPLEntryKey.SetBaseEntryKey]
//   - [IPLEntryKey.EntryKey]
//   - [IPLEntryKey.OperatorName]
//   - [IPLEntryKey.OperatorClass]
//   - [IPLEntryKey.EntryType]
//   - [IPLEntryKey.EntryName]
type IPLEntryKey interface {
	objectivec.IObject

	// Topic: Methods

	CopyWithTimeIntervalRange(range_ unsafe.Pointer) objectivec.IObject
	CopyWithWildCardName(name objectivec.IObject) objectivec.IObject
	CopyWithIsDynamic(dynamic bool) objectivec.IObject
	InitWithOperatorNameWithEntryTypeWithEntryName(name objectivec.IObject, type_ objectivec.IObject, name2 objectivec.IObject) PLEntryKey
	WildCardName() string
	SetWildCardName(value string)
	IsDynamic() bool
	SetIsDynamic(value bool)
	TimeIntervalRange() unsafe.Pointer
	SetTimeIntervalRange(value unsafe.Pointer)
	BaseEntryKey() IPLEntryKey
	SetBaseEntryKey(value IPLEntryKey)
	EntryKey() string
	OperatorName() string
	OperatorClass() objectivec.Class
	EntryType() string
	EntryName() string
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
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithOperatorName:withEntryType:withEntryName:"), name, type_, name2)
	return PLEntryKeyFromID(rv)
}

func (p PLEntryKey) CopyWithTimeIntervalRange(range_ unsafe.Pointer) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("copyWithTimeIntervalRange:"), range_)
	return objectivec.Object{ID: rv}
}
func (p PLEntryKey) CopyWithWildCardName(name objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("copyWithWildCardName:"), name)
	return objectivec.Object{ID: rv}
}
func (p PLEntryKey) CopyWithIsDynamic(dynamic bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("copyWithIsDynamic:"), dynamic)
	return objectivec.Object{ID: rv}
}
func (p PLEntryKey) InitWithOperatorNameWithEntryTypeWithEntryName(name objectivec.IObject, type_ objectivec.IObject, name2 objectivec.IObject) PLEntryKey {
	rv := objc.SendIfResponds[PLEntryKey](p.ID, objc.Sel("initWithOperatorName:withEntryType:withEntryName:"), name, type_, name2)
	return rv
}

func (_PLEntryKeyClass PLEntryKeyClass) IsEntryKeySetupForOperatorName(setup objectivec.IObject, name objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLEntryKeyClass.class), objc.Sel("isEntryKeySetup:forOperatorName:"), setup, name)
	return rv
}
func (_PLEntryKeyClass PLEntryKeyClass) EntryKeyStringForOperatorNameWithTypeWithName(name objectivec.IObject, type_ objectivec.IObject, name2 objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLEntryKeyClass.class), objc.Sel("entryKeyStringForOperatorName:withType:withName:"), name, type_, name2)
	return objectivec.Object{ID: rv}
}
func (_PLEntryKeyClass PLEntryKeyClass) TimeintervalRangeEntryKeyForEntryKeyWithTimeIntervalRange(key objectivec.IObject, range_ unsafe.Pointer) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLEntryKeyClass.class), objc.Sel("timeintervalRangeEntryKeyForEntryKey:withTimeIntervalRange:"), key, range_)
	return objectivec.Object{ID: rv}
}
func (_PLEntryKeyClass PLEntryKeyClass) WildCardForEntryKey(key objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLEntryKeyClass.class), objc.Sel("wildCardForEntryKey:"), key)
	return objectivec.Object{ID: rv}
}
func (_PLEntryKeyClass PLEntryKeyClass) BaseEntryKeyForEntryKey(key objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLEntryKeyClass.class), objc.Sel("baseEntryKeyForEntryKey:"), key)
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
func (_PLEntryKeyClass PLEntryKeyClass) PLEntryAggregateKeysForOperator(_operator objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLEntryKeyClass.class), objc.Sel("PLEntryAggregateKeysForOperator:"), _operator)
	return objectivec.Object{ID: rv}
}
func (_PLEntryKeyClass PLEntryKeyClass) SetupEntryObjectsForOperatorClass(_class objectivec.Class) {
	objc.SendIfResponds[objc.ID](objc.ID(_PLEntryKeyClass.class), objc.Sel("setupEntryObjectsForOperatorClass:"), _class)
}
func (_PLEntryKeyClass PLEntryKeyClass) PLEntryAggregateKeysForOperatorName(name objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLEntryKeyClass.class), objc.Sel("PLEntryAggregateKeysForOperatorName:"), name)
	return objectivec.Object{ID: rv}
}
func (_PLEntryKeyClass PLEntryKeyClass) EntryKeyForOperatorNameWithTypeWithNameWithWildCardName(name objectivec.IObject, type_ objectivec.IObject, name2 objectivec.IObject, name3 objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLEntryKeyClass.class), objc.Sel("entryKeyForOperatorName:withType:withName:withWildCardName:"), name, type_, name2, name3)
	return objectivec.Object{ID: rv}
}
func (_PLEntryKeyClass PLEntryKeyClass) PLEntryKeysForEntryType(type_ objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLEntryKeyClass.class), objc.Sel("PLEntryKeysForEntryType:"), type_)
	return objectivec.Object{ID: rv}
}
func (_PLEntryKeyClass PLEntryKeyClass) DynamicEntryKeyForEntryKey(key objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLEntryKeyClass.class), objc.Sel("dynamicEntryKeyForEntryKey:"), key)
	return objectivec.Object{ID: rv}
}
func (_PLEntryKeyClass PLEntryKeyClass) AddPLEntryKeyStringToTasking(tasking objectivec.IObject) {
	objc.SendIfResponds[objc.ID](objc.ID(_PLEntryKeyClass.class), objc.Sel("addPLEntryKeyStringToTasking:"), tasking)
}
func (_PLEntryKeyClass PLEntryKeyClass) OperatorNameForEntryKey(key objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLEntryKeyClass.class), objc.Sel("operatorNameForEntryKey:"), key)
	return objectivec.Object{ID: rv}
}
func (_PLEntryKeyClass PLEntryKeyClass) PLEntryKeyStringsForTaskingReset() {
	objc.SendIfResponds[objc.ID](objc.ID(_PLEntryKeyClass.class), objc.Sel("PLEntryKeyStringsForTaskingReset"))
}
func (_PLEntryKeyClass PLEntryKeyClass) EntryKeyForOperatorNameWithTypeWithName(name objectivec.IObject, type_ objectivec.IObject, name2 objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLEntryKeyClass.class), objc.Sel("entryKeyForOperatorName:withType:withName:"), name, type_, name2)
	return objectivec.Object{ID: rv}
}
func (_PLEntryKeyClass PLEntryKeyClass) TimeIntervalRangeForEntryKey(key objectivec.IObject) unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](objc.ID(_PLEntryKeyClass.class), objc.Sel("timeIntervalRangeForEntryKey:"), key)
	return rv
}
func (_PLEntryKeyClass PLEntryKeyClass) PLEntryKeyForOperatorNameWithTypeWithName(name objectivec.IObject, type_ objectivec.IObject, name2 objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLEntryKeyClass.class), objc.Sel("PLEntryKeyForOperatorName:withType:withName:"), name, type_, name2)
	return objectivec.Object{ID: rv}
}
func (_PLEntryKeyClass PLEntryKeyClass) EntryKeyForOperatorNameWithTypeWithNameWithWildCardNameIsDynamic(name objectivec.IObject, type_ objectivec.IObject, name2 objectivec.IObject, name3 objectivec.IObject, dynamic bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLEntryKeyClass.class), objc.Sel("entryKeyForOperatorName:withType:withName:withWildCardName:isDynamic:"), name, type_, name2, name3, dynamic)
	return objectivec.Object{ID: rv}
}
func (_PLEntryKeyClass PLEntryKeyClass) ShouldConfigureAdditionalTableWithTypeWithName(table objectivec.IObject, type_ objectivec.IObject, name objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLEntryKeyClass.class), objc.Sel("shouldConfigureAdditionalTable:withType:withName:"), table, type_, name)
	return rv
}
func (_PLEntryKeyClass PLEntryKeyClass) PLEntryAggregateKeysForOperatorClass(_class objectivec.Class) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLEntryKeyClass.class), objc.Sel("PLEntryAggregateKeysForOperatorClass:"), _class)
	return objectivec.Object{ID: rv}
}
func (_PLEntryKeyClass PLEntryKeyClass) EntryKeysForOperatorName(name objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLEntryKeyClass.class), objc.Sel("entryKeysForOperatorName:"), name)
	return objectivec.Object{ID: rv}
}
func (_PLEntryKeyClass PLEntryKeyClass) EntryKeysForOperator(_operator objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLEntryKeyClass.class), objc.Sel("entryKeysForOperator:"), _operator)
	return objectivec.Object{ID: rv}
}
func (_PLEntryKeyClass PLEntryKeyClass) AddPLEntryKey(key objectivec.IObject) {
	objc.SendIfResponds[objc.ID](objc.ID(_PLEntryKeyClass.class), objc.Sel("addPLEntryKey:"), key)
}
func (_PLEntryKeyClass PLEntryKeyClass) EntryKeysForOperatorClass(_class objectivec.Class) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLEntryKeyClass.class), objc.Sel("entryKeysForOperatorClass:"), _class)
	return objectivec.Object{ID: rv}
}
func (_PLEntryKeyClass PLEntryKeyClass) EntryKeyForOperatorNameWithTypeWithNameIsDynamic(name objectivec.IObject, type_ objectivec.IObject, name2 objectivec.IObject, dynamic bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLEntryKeyClass.class), objc.Sel("entryKeyForOperatorName:withType:withName:isDynamic:"), name, type_, name2, dynamic)
	return objectivec.Object{ID: rv}
}
func (_PLEntryKeyClass PLEntryKeyClass) OperatorClassForEntryKey(key objectivec.IObject) objectivec.Class {
	rv := objc.SendIfResponds[objectivec.Class](objc.ID(_PLEntryKeyClass.class), objc.Sel("operatorClassForEntryKey:"), key)
	return objectivec.Class(rv)
}
func (_PLEntryKeyClass PLEntryKeyClass) ShouldConfigureTableWithTypeWithNameWithConfigs(table objectivec.IObject, type_ objectivec.IObject, name objectivec.IObject, configs objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLEntryKeyClass.class), objc.Sel("shouldConfigureTable:withType:withName:withConfigs:"), table, type_, name, configs)
	return rv
}
func (_PLEntryKeyClass PLEntryKeyClass) PLEntryKeyForEntryKey(key objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLEntryKeyClass.class), objc.Sel("PLEntryKeyForEntryKey:"), key)
	return objectivec.Object{ID: rv}
}
func (_PLEntryKeyClass PLEntryKeyClass) EntryKeysForOperatorNameCopy(copy_ objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLEntryKeyClass.class), objc.Sel("entryKeysForOperatorNameCopy:"), copy_)
	return objectivec.Object{ID: rv}
}

func (p PLEntryKey) WildCardName() string {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("wildCardName"))
	return foundation.NSStringFromID(rv).String()
}
func (p PLEntryKey) SetWildCardName(value string) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setWildCardName:"), objc.String(value))
}
func (p PLEntryKey) IsDynamic() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("isDynamic"))
	return rv
}
func (p PLEntryKey) SetIsDynamic(value bool) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setIsDynamic:"), value)
}
func (p PLEntryKey) TimeIntervalRange() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](p.ID, objc.Sel("timeIntervalRange"))
	return rv
}
func (p PLEntryKey) SetTimeIntervalRange(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setTimeIntervalRange:"), value)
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
func (p PLEntryKey) OperatorName() string {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("operatorName"))
	return foundation.NSStringFromID(rv).String()
}
func (p PLEntryKey) OperatorClass() objectivec.Class {
	rv := objc.SendIfResponds[objectivec.Class](p.ID, objc.Sel("operatorClass"))
	return objectivec.Class(rv)
}
func (p PLEntryKey) EntryType() string {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("entryType"))
	return foundation.NSStringFromID(rv).String()
}
func (p PLEntryKey) EntryName() string {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("entryName"))
	return foundation.NSStringFromID(rv).String()
}
