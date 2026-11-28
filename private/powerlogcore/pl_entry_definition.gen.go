// Code generated from Apple documentation for powerlogcore. DO NOT EDIT.

package powerlogcore

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [PLEntryDefinition] class.
var (
	_PLEntryDefinitionClass     PLEntryDefinitionClass
	_PLEntryDefinitionClassOnce sync.Once
)

func getPLEntryDefinitionClass() PLEntryDefinitionClass {
	_PLEntryDefinitionClassOnce.Do(func() {
		_PLEntryDefinitionClass = PLEntryDefinitionClass{class: objc.GetClass("PLEntryDefinition")}
	})
	return _PLEntryDefinitionClass
}

// GetPLEntryDefinitionClass returns the class object for PLEntryDefinition.
func GetPLEntryDefinitionClass() PLEntryDefinitionClass {
	return getPLEntryDefinitionClass()
}

type PLEntryDefinitionClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (pc PLEntryDefinitionClass) Class() objc.Class {
	return pc.class
}

// Alloc allocates memory for a new instance of the class.
func (pc PLEntryDefinitionClass) Alloc() PLEntryDefinition {
	rv := objc.SendIfResponds[PLEntryDefinition](objc.ID(pc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [PLEntryDefinition.CommonTypeDict_BoolFormat]
//   - [PLEntryDefinition.CommonTypeDict_DateFormat]
//   - [PLEntryDefinition.CommonTypeDict_DateFormat_isCFAbsoluteTime]
//   - [PLEntryDefinition.CommonTypeDict_IntegerFormat]
//   - [PLEntryDefinition.CommonTypeDict_IntegerFormat_aggregateFunction_sum]
//   - [PLEntryDefinition.CommonTypeDict_IntegerFormat_withUnit_W]
//   - [PLEntryDefinition.CommonTypeDict_IntegerFormat_withUnit_mA]
//   - [PLEntryDefinition.CommonTypeDict_IntegerFormat_withUnit_mAh]
//   - [PLEntryDefinition.CommonTypeDict_IntegerFormat_withUnit_mJ]
//   - [PLEntryDefinition.CommonTypeDict_IntegerFormat_withUnit_mV]
//   - [PLEntryDefinition.CommonTypeDict_IntegerFormat_withUnit_ms]
//   - [PLEntryDefinition.CommonTypeDict_IntegerFormat_withUnit_s]
//   - [PLEntryDefinition.CommonTypeDict_IntegerFormat_withUnit_us]
//   - [PLEntryDefinition.CommonTypeDict_RawDataFormat]
//   - [PLEntryDefinition.CommonTypeDict_RealFormat]
//   - [PLEntryDefinition.CommonTypeDict_RealFormat_aggregateFunction_sum]
//   - [PLEntryDefinition.CommonTypeDict_RealFormat_withUnit_W]
//   - [PLEntryDefinition.CommonTypeDict_RealFormat_withUnit_mJ]
//   - [PLEntryDefinition.CommonTypeDict_RealFormat_withUnit_mW]
//   - [PLEntryDefinition.CommonTypeDict_RealFormat_withUnit_mWhr]
//   - [PLEntryDefinition.CommonTypeDict_RealFormat_withUnit_s]
//   - [PLEntryDefinition.CommonTypeDict_StringFormat]
//   - [PLEntryDefinition.CommonTypeDict_StringFormat_withAppName]
//   - [PLEntryDefinition.CommonTypeDict_StringFormat_withBundleID]
//   - [PLEntryDefinition.CommonTypeDict_StringFormat_withProcessName]
type PLEntryDefinition struct {
	objectivec.Object
}

// PLEntryDefinitionFromID constructs a [PLEntryDefinition] from an objc.ID.
func PLEntryDefinitionFromID(id objc.ID) PLEntryDefinition {
	return PLEntryDefinition{objectivec.Object{ID: id}}
}

// Ensure PLEntryDefinition implements IPLEntryDefinition.
var _ IPLEntryDefinition = PLEntryDefinition{}

// An interface definition for the [PLEntryDefinition] class.
//
// # Methods
//
//   - [IPLEntryDefinition.CommonTypeDict_BoolFormat]
//   - [IPLEntryDefinition.CommonTypeDict_DateFormat]
//   - [IPLEntryDefinition.CommonTypeDict_DateFormat_isCFAbsoluteTime]
//   - [IPLEntryDefinition.CommonTypeDict_IntegerFormat]
//   - [IPLEntryDefinition.CommonTypeDict_IntegerFormat_aggregateFunction_sum]
//   - [IPLEntryDefinition.CommonTypeDict_IntegerFormat_withUnit_W]
//   - [IPLEntryDefinition.CommonTypeDict_IntegerFormat_withUnit_mA]
//   - [IPLEntryDefinition.CommonTypeDict_IntegerFormat_withUnit_mAh]
//   - [IPLEntryDefinition.CommonTypeDict_IntegerFormat_withUnit_mJ]
//   - [IPLEntryDefinition.CommonTypeDict_IntegerFormat_withUnit_mV]
//   - [IPLEntryDefinition.CommonTypeDict_IntegerFormat_withUnit_ms]
//   - [IPLEntryDefinition.CommonTypeDict_IntegerFormat_withUnit_s]
//   - [IPLEntryDefinition.CommonTypeDict_IntegerFormat_withUnit_us]
//   - [IPLEntryDefinition.CommonTypeDict_RawDataFormat]
//   - [IPLEntryDefinition.CommonTypeDict_RealFormat]
//   - [IPLEntryDefinition.CommonTypeDict_RealFormat_aggregateFunction_sum]
//   - [IPLEntryDefinition.CommonTypeDict_RealFormat_withUnit_W]
//   - [IPLEntryDefinition.CommonTypeDict_RealFormat_withUnit_mJ]
//   - [IPLEntryDefinition.CommonTypeDict_RealFormat_withUnit_mW]
//   - [IPLEntryDefinition.CommonTypeDict_RealFormat_withUnit_mWhr]
//   - [IPLEntryDefinition.CommonTypeDict_RealFormat_withUnit_s]
//   - [IPLEntryDefinition.CommonTypeDict_StringFormat]
//   - [IPLEntryDefinition.CommonTypeDict_StringFormat_withAppName]
//   - [IPLEntryDefinition.CommonTypeDict_StringFormat_withBundleID]
//   - [IPLEntryDefinition.CommonTypeDict_StringFormat_withProcessName]
type IPLEntryDefinition interface {
	objectivec.IObject

	// Topic: Methods

	CommonTypeDict_BoolFormat() objectivec.IObject
	CommonTypeDict_DateFormat() objectivec.IObject
	CommonTypeDict_DateFormat_isCFAbsoluteTime() objectivec.IObject
	CommonTypeDict_IntegerFormat() objectivec.IObject
	CommonTypeDict_IntegerFormat_aggregateFunction_sum() objectivec.IObject
	CommonTypeDict_IntegerFormat_withUnit_W() objectivec.IObject
	CommonTypeDict_IntegerFormat_withUnit_mA() objectivec.IObject
	CommonTypeDict_IntegerFormat_withUnit_mAh() objectivec.IObject
	CommonTypeDict_IntegerFormat_withUnit_mJ() objectivec.IObject
	CommonTypeDict_IntegerFormat_withUnit_mV() objectivec.IObject
	CommonTypeDict_IntegerFormat_withUnit_ms() objectivec.IObject
	CommonTypeDict_IntegerFormat_withUnit_s() objectivec.IObject
	CommonTypeDict_IntegerFormat_withUnit_us() objectivec.IObject
	CommonTypeDict_RawDataFormat() objectivec.IObject
	CommonTypeDict_RealFormat() objectivec.IObject
	CommonTypeDict_RealFormat_aggregateFunction_sum() objectivec.IObject
	CommonTypeDict_RealFormat_withUnit_W() objectivec.IObject
	CommonTypeDict_RealFormat_withUnit_mJ() objectivec.IObject
	CommonTypeDict_RealFormat_withUnit_mW() objectivec.IObject
	CommonTypeDict_RealFormat_withUnit_mWhr() objectivec.IObject
	CommonTypeDict_RealFormat_withUnit_s() objectivec.IObject
	CommonTypeDict_StringFormat() objectivec.IObject
	CommonTypeDict_StringFormat_withAppName() objectivec.IObject
	CommonTypeDict_StringFormat_withBundleID() objectivec.IObject
	CommonTypeDict_StringFormat_withProcessName() objectivec.IObject
}

// Init initializes the instance.
func (p PLEntryDefinition) Init() PLEntryDefinition {
	rv := objc.SendIfResponds[PLEntryDefinition](p.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (p PLEntryDefinition) Autorelease() PLEntryDefinition {
	rv := objc.SendIfResponds[PLEntryDefinition](p.ID, objc.Sel("autorelease"))
	return rv
}

// NewPLEntryDefinition creates a new PLEntryDefinition instance.
func NewPLEntryDefinition() PLEntryDefinition {
	class := getPLEntryDefinitionClass()
	rv := objc.SendIfResponds[PLEntryDefinition](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (p PLEntryDefinition) CommonTypeDict_BoolFormat() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("commonTypeDict_BoolFormat"))
	return objectivec.Object{ID: rv}
}
func (p PLEntryDefinition) CommonTypeDict_DateFormat() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("commonTypeDict_DateFormat"))
	return objectivec.Object{ID: rv}
}
func (p PLEntryDefinition) CommonTypeDict_DateFormat_isCFAbsoluteTime() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("commonTypeDict_DateFormat_isCFAbsoluteTime"))
	return objectivec.Object{ID: rv}
}
func (p PLEntryDefinition) CommonTypeDict_IntegerFormat() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("commonTypeDict_IntegerFormat"))
	return objectivec.Object{ID: rv}
}
func (p PLEntryDefinition) CommonTypeDict_IntegerFormat_aggregateFunction_sum() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("commonTypeDict_IntegerFormat_aggregateFunction_sum"))
	return objectivec.Object{ID: rv}
}
func (p PLEntryDefinition) CommonTypeDict_IntegerFormat_withUnit_W() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("commonTypeDict_IntegerFormat_withUnit_W"))
	return objectivec.Object{ID: rv}
}
func (p PLEntryDefinition) CommonTypeDict_IntegerFormat_withUnit_mA() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("commonTypeDict_IntegerFormat_withUnit_mA"))
	return objectivec.Object{ID: rv}
}
func (p PLEntryDefinition) CommonTypeDict_IntegerFormat_withUnit_mAh() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("commonTypeDict_IntegerFormat_withUnit_mAh"))
	return objectivec.Object{ID: rv}
}
func (p PLEntryDefinition) CommonTypeDict_IntegerFormat_withUnit_mJ() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("commonTypeDict_IntegerFormat_withUnit_mJ"))
	return objectivec.Object{ID: rv}
}
func (p PLEntryDefinition) CommonTypeDict_IntegerFormat_withUnit_mV() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("commonTypeDict_IntegerFormat_withUnit_mV"))
	return objectivec.Object{ID: rv}
}
func (p PLEntryDefinition) CommonTypeDict_IntegerFormat_withUnit_ms() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("commonTypeDict_IntegerFormat_withUnit_ms"))
	return objectivec.Object{ID: rv}
}
func (p PLEntryDefinition) CommonTypeDict_IntegerFormat_withUnit_s() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("commonTypeDict_IntegerFormat_withUnit_s"))
	return objectivec.Object{ID: rv}
}
func (p PLEntryDefinition) CommonTypeDict_IntegerFormat_withUnit_us() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("commonTypeDict_IntegerFormat_withUnit_us"))
	return objectivec.Object{ID: rv}
}
func (p PLEntryDefinition) CommonTypeDict_RawDataFormat() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("commonTypeDict_RawDataFormat"))
	return objectivec.Object{ID: rv}
}
func (p PLEntryDefinition) CommonTypeDict_RealFormat() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("commonTypeDict_RealFormat"))
	return objectivec.Object{ID: rv}
}
func (p PLEntryDefinition) CommonTypeDict_RealFormat_aggregateFunction_sum() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("commonTypeDict_RealFormat_aggregateFunction_sum"))
	return objectivec.Object{ID: rv}
}
func (p PLEntryDefinition) CommonTypeDict_RealFormat_withUnit_W() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("commonTypeDict_RealFormat_withUnit_W"))
	return objectivec.Object{ID: rv}
}
func (p PLEntryDefinition) CommonTypeDict_RealFormat_withUnit_mJ() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("commonTypeDict_RealFormat_withUnit_mJ"))
	return objectivec.Object{ID: rv}
}
func (p PLEntryDefinition) CommonTypeDict_RealFormat_withUnit_mW() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("commonTypeDict_RealFormat_withUnit_mW"))
	return objectivec.Object{ID: rv}
}
func (p PLEntryDefinition) CommonTypeDict_RealFormat_withUnit_mWhr() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("commonTypeDict_RealFormat_withUnit_mWhr"))
	return objectivec.Object{ID: rv}
}
func (p PLEntryDefinition) CommonTypeDict_RealFormat_withUnit_s() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("commonTypeDict_RealFormat_withUnit_s"))
	return objectivec.Object{ID: rv}
}
func (p PLEntryDefinition) CommonTypeDict_StringFormat() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("commonTypeDict_StringFormat"))
	return objectivec.Object{ID: rv}
}
func (p PLEntryDefinition) CommonTypeDict_StringFormat_withAppName() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("commonTypeDict_StringFormat_withAppName"))
	return objectivec.Object{ID: rv}
}
func (p PLEntryDefinition) CommonTypeDict_StringFormat_withBundleID() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("commonTypeDict_StringFormat_withBundleID"))
	return objectivec.Object{ID: rv}
}
func (p PLEntryDefinition) CommonTypeDict_StringFormat_withProcessName() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("commonTypeDict_StringFormat_withProcessName"))
	return objectivec.Object{ID: rv}
}

func (_PLEntryDefinitionClass PLEntryDefinitionClass) DMAKeysForEntryDefinition(definition objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLEntryDefinitionClass.class), objc.Sel("DMAKeysForEntryDefinition:"), definition)
	return objectivec.Object{ID: rv}
}
func (_PLEntryDefinitionClass PLEntryDefinitionClass) AggregateBucketDefinitionsForEntryDefinition(definition objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLEntryDefinitionClass.class), objc.Sel("aggregateBucketDefinitionsForEntryDefinition:"), definition)
	return objectivec.Object{ID: rv}
}
func (_PLEntryDefinitionClass PLEntryDefinitionClass) AggregateBucketDefinitionsForEntryKey(key objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLEntryDefinitionClass.class), objc.Sel("aggregateBucketDefinitionsForEntryKey:"), key)
	return objectivec.Object{ID: rv}
}
func (_PLEntryDefinitionClass PLEntryDefinitionClass) AggregateFunctionForEntryDefinitionForKey(definition objectivec.IObject, key objectivec.IObject) int16 {
	rv := objc.SendIfResponds[int16](objc.ID(_PLEntryDefinitionClass.class), objc.Sel("aggregateFunctionForEntryDefinition:forKey:"), definition, key)
	return rv
}
func (_PLEntryDefinitionClass PLEntryDefinitionClass) AllAggregateKeysForEntryDefinition(definition objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLEntryDefinitionClass.class), objc.Sel("allAggregateKeysForEntryDefinition:"), definition)
	return objectivec.Object{ID: rv}
}
func (_PLEntryDefinitionClass PLEntryDefinitionClass) AllAggregateKeysForEntryKey(key objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLEntryDefinitionClass.class), objc.Sel("allAggregateKeysForEntryKey:"), key)
	return objectivec.Object{ID: rv}
}
func (_PLEntryDefinitionClass PLEntryDefinitionClass) AllAggregatePrimaryKeysForEntryDefinition(definition objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLEntryDefinitionClass.class), objc.Sel("allAggregatePrimaryKeysForEntryDefinition:"), definition)
	return objectivec.Object{ID: rv}
}
func (_PLEntryDefinitionClass PLEntryDefinitionClass) AllAggregatePrimaryKeysForEntryKey(key objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLEntryDefinitionClass.class), objc.Sel("allAggregatePrimaryKeysForEntryKey:"), key)
	return objectivec.Object{ID: rv}
}
func (_PLEntryDefinitionClass PLEntryDefinitionClass) AllDynamicKeysForEntryDefinition(definition objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLEntryDefinitionClass.class), objc.Sel("allDynamicKeysForEntryDefinition:"), definition)
	return objectivec.Object{ID: rv}
}
func (_PLEntryDefinitionClass PLEntryDefinitionClass) AllDynamicKeysForEntryKey(key objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLEntryDefinitionClass.class), objc.Sel("allDynamicKeysForEntryKey:"), key)
	return objectivec.Object{ID: rv}
}
func (_PLEntryDefinitionClass PLEntryDefinitionClass) AllIndexKeysForEntryDefinition(definition objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLEntryDefinitionClass.class), objc.Sel("allIndexKeysForEntryDefinition:"), definition)
	return objectivec.Object{ID: rv}
}
func (_PLEntryDefinitionClass PLEntryDefinitionClass) AllIndexKeysForEntryKey(key objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLEntryDefinitionClass.class), objc.Sel("allIndexKeysForEntryKey:"), key)
	return objectivec.Object{ID: rv}
}
func (_PLEntryDefinitionClass PLEntryDefinitionClass) AllKeysForEntryDefinition(definition objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLEntryDefinitionClass.class), objc.Sel("allKeysForEntryDefinition:"), definition)
	return objectivec.Object{ID: rv}
}
func (_PLEntryDefinitionClass PLEntryDefinitionClass) AllKeysForEntryKey(key objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLEntryDefinitionClass.class), objc.Sel("allKeysForEntryKey:"), key)
	return objectivec.Object{ID: rv}
}
func (_PLEntryDefinitionClass PLEntryDefinitionClass) ArrayKeyConfigsForEntryKey(key objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLEntryDefinitionClass.class), objc.Sel("arrayKeyConfigsForEntryKey:"), key)
	return objectivec.Object{ID: rv}
}
func (_PLEntryDefinitionClass PLEntryDefinitionClass) ArrayKeysForEntryDefinition(definition objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLEntryDefinitionClass.class), objc.Sel("arrayKeysForEntryDefinition:"), definition)
	return objectivec.Object{ID: rv}
}
func (_PLEntryDefinitionClass PLEntryDefinitionClass) ArrayKeysForEntryKey(key objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLEntryDefinitionClass.class), objc.Sel("arrayKeysForEntryKey:"), key)
	return objectivec.Object{ID: rv}
}
func (_PLEntryDefinitionClass PLEntryDefinitionClass) CacheCountForEntryDefition(defition objectivec.IObject) int32 {
	rv := objc.SendIfResponds[int32](objc.ID(_PLEntryDefinitionClass.class), objc.Sel("cacheCountForEntryDefition:"), defition)
	return rv
}
func (_PLEntryDefinitionClass PLEntryDefinitionClass) CacheCountForEntryKey(key objectivec.IObject) int32 {
	rv := objc.SendIfResponds[int32](objc.ID(_PLEntryDefinitionClass.class), objc.Sel("cacheCountForEntryKey:"), key)
	return rv
}
func (_PLEntryDefinitionClass PLEntryDefinitionClass) CacheSQLPrepareStatementForEntryDefinition(definition objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLEntryDefinitionClass.class), objc.Sel("cacheSQLPrepareStatementForEntryDefinition:"), definition)
	return rv
}
func (_PLEntryDefinitionClass PLEntryDefinitionClass) CacheSQLPrepareStatementForEntryKey(key objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLEntryDefinitionClass.class), objc.Sel("cacheSQLPrepareStatementForEntryKey:"), key)
	return rv
}
func (_PLEntryDefinitionClass PLEntryDefinitionClass) ConfigsForEntryDefinition(definition objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLEntryDefinitionClass.class), objc.Sel("configsForEntryDefinition:"), definition)
	return objectivec.Object{ID: rv}
}
func (_PLEntryDefinitionClass PLEntryDefinitionClass) ConfigsForEntryKey(key objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLEntryDefinitionClass.class), objc.Sel("configsForEntryKey:"), key)
	return objectivec.Object{ID: rv}
}
func (_PLEntryDefinitionClass PLEntryDefinitionClass) ConstructEntryDefinition(definition objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLEntryDefinitionClass.class), objc.Sel("constructEntryDefinition:"), definition)
	return objectivec.Object{ID: rv}
}
func (_PLEntryDefinitionClass PLEntryDefinitionClass) DefinitionForEntryKey(key objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLEntryDefinitionClass.class), objc.Sel("definitionForEntryKey:"), key)
	return objectivec.Object{ID: rv}
}
func (_PLEntryDefinitionClass PLEntryDefinitionClass) DynamicKeyConfigsForEntryDefinition(definition objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLEntryDefinitionClass.class), objc.Sel("dynamicKeyConfigsForEntryDefinition:"), definition)
	return objectivec.Object{ID: rv}
}
func (_PLEntryDefinitionClass PLEntryDefinitionClass) DynamicKeyConfigsForEntryKey(key objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLEntryDefinitionClass.class), objc.Sel("dynamicKeyConfigsForEntryKey:"), key)
	return objectivec.Object{ID: rv}
}
func (_PLEntryDefinitionClass PLEntryDefinitionClass) EntryDefinitionsForOperator(operator objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLEntryDefinitionClass.class), objc.Sel("entryDefinitionsForOperator:"), operator)
	return objectivec.Object{ID: rv}
}
func (_PLEntryDefinitionClass PLEntryDefinitionClass) EntryDefinitionsForOperatorClass(class objc.Class) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLEntryDefinitionClass.class), objc.Sel("entryDefinitionsForOperatorClass:"), class)
	return objectivec.Object{ID: rv}
}
func (_PLEntryDefinitionClass PLEntryDefinitionClass) FilterEntryLoggingForEntryDefinition(definition objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLEntryDefinitionClass.class), objc.Sel("filterEntryLoggingForEntryDefinition:"), definition)
	return rv
}
func (_PLEntryDefinitionClass PLEntryDefinitionClass) FilterEntryLoggingForEntryKey(key objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLEntryDefinitionClass.class), objc.Sel("filterEntryLoggingForEntryKey:"), key)
	return rv
}
func (_PLEntryDefinitionClass PLEntryDefinitionClass) HasAppIdentifierKeysForEntryDefinition(definition objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLEntryDefinitionClass.class), objc.Sel("hasAppIdentifierKeysForEntryDefinition:"), definition)
	return rv
}
func (_PLEntryDefinitionClass PLEntryDefinitionClass) HasArrayKeysForEntryDefinition(definition objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLEntryDefinitionClass.class), objc.Sel("hasArrayKeysForEntryDefinition:"), definition)
	return rv
}
func (_PLEntryDefinitionClass PLEntryDefinitionClass) HasArrayKeysForEntryKey(key objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLEntryDefinitionClass.class), objc.Sel("hasArrayKeysForEntryKey:"), key)
	return rv
}
func (_PLEntryDefinitionClass PLEntryDefinitionClass) HasDMAKeysForEntryDefinition(definition objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLEntryDefinitionClass.class), objc.Sel("hasDMAKeysForEntryDefinition:"), definition)
	return rv
}
func (_PLEntryDefinitionClass PLEntryDefinitionClass) HasDMAKeysForEntryKey(key objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLEntryDefinitionClass.class), objc.Sel("hasDMAKeysForEntryKey:"), key)
	return rv
}
func (_PLEntryDefinitionClass PLEntryDefinitionClass) HasDynamicKeysForEntryDefinition(definition objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLEntryDefinitionClass.class), objc.Sel("hasDynamicKeysForEntryDefinition:"), definition)
	return rv
}
func (_PLEntryDefinitionClass PLEntryDefinitionClass) HasDynamicKeysForEntryKey(key objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLEntryDefinitionClass.class), objc.Sel("hasDynamicKeysForEntryKey:"), key)
	return rv
}
func (_PLEntryDefinitionClass PLEntryDefinitionClass) HasTaskModeKeyForEntryDefinition(definition objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLEntryDefinitionClass.class), objc.Sel("hasTaskModeKeyForEntryDefinition:"), definition)
	return rv
}
func (_PLEntryDefinitionClass PLEntryDefinitionClass) HasTaskModeKeyInConfig(config objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLEntryDefinitionClass.class), objc.Sel("hasTaskModeKeyInConfig:"), config)
	return rv
}
func (_PLEntryDefinitionClass PLEntryDefinitionClass) IsAggregateForEntryDefinition(definition objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLEntryDefinitionClass.class), objc.Sel("isAggregateForEntryDefinition:"), definition)
	return rv
}
func (_PLEntryDefinitionClass PLEntryDefinitionClass) IsAggregateForEntryKey(key objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLEntryDefinitionClass.class), objc.Sel("isAggregateForEntryKey:"), key)
	return rv
}
func (_PLEntryDefinitionClass PLEntryDefinitionClass) IsAggregateWallClockBucket(bucket objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLEntryDefinitionClass.class), objc.Sel("isAggregateWallClockBucket:"), bucket)
	return rv
}
func (_PLEntryDefinitionClass PLEntryDefinitionClass) IsAggregateWallClockBucketForEntryDefinition(definition objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLEntryDefinitionClass.class), objc.Sel("isAggregateWallClockBucketForEntryDefinition:"), definition)
	return rv
}
func (_PLEntryDefinitionClass PLEntryDefinitionClass) IsNonEmptyDictionary(dictionary objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLEntryDefinitionClass.class), objc.Sel("isNonEmptyDictionary:"), dictionary)
	return rv
}
func (_PLEntryDefinitionClass PLEntryDefinitionClass) IsOnDemandQueryableForEntryDefinition(definition objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLEntryDefinitionClass.class), objc.Sel("isOnDemandQueryableForEntryDefinition:"), definition)
	return rv
}
func (_PLEntryDefinitionClass PLEntryDefinitionClass) IsOnDemandQueryableForEntryKey(key objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLEntryDefinitionClass.class), objc.Sel("isOnDemandQueryableForEntryKey:"), key)
	return rv
}
func (_PLEntryDefinitionClass PLEntryDefinitionClass) KeyConfigsForEntryDefinition(definition objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLEntryDefinitionClass.class), objc.Sel("keyConfigsForEntryDefinition:"), definition)
	return objectivec.Object{ID: rv}
}
func (_PLEntryDefinitionClass PLEntryDefinitionClass) KeyConfigsForEntryKey(key objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLEntryDefinitionClass.class), objc.Sel("keyConfigsForEntryKey:"), key)
	return objectivec.Object{ID: rv}
}
func (_PLEntryDefinitionClass PLEntryDefinitionClass) LimitOfTypeForEntryDefinition(type_ objectivec.IObject, definition objectivec.IObject) int32 {
	rv := objc.SendIfResponds[int32](objc.ID(_PLEntryDefinitionClass.class), objc.Sel("limitOfType:forEntryDefinition:"), type_, definition)
	return rv
}
func (_PLEntryDefinitionClass PLEntryDefinitionClass) LimitOfTypeForEntryKey(type_ objectivec.IObject, key objectivec.IObject) int32 {
	rv := objc.SendIfResponds[int32](objc.ID(_PLEntryDefinitionClass.class), objc.Sel("limitOfType:forEntryKey:"), type_, key)
	return rv
}
func (_PLEntryDefinitionClass PLEntryDefinitionClass) LogSelectorStringForEnteryKey(key objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLEntryDefinitionClass.class), objc.Sel("logSelectorStringForEnteryKey:"), key)
	return objectivec.Object{ID: rv}
}
func (_PLEntryDefinitionClass PLEntryDefinitionClass) LogSelectorStringForEntryDefinition(definition objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLEntryDefinitionClass.class), objc.Sel("logSelectorStringForEntryDefinition:"), definition)
	return objectivec.Object{ID: rv}
}
func (_PLEntryDefinitionClass PLEntryDefinitionClass) ManualSortOrderForEntryDefinition(definition objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLEntryDefinitionClass.class), objc.Sel("manualSortOrderForEntryDefinition:"), definition)
	return objectivec.Object{ID: rv}
}
func (_PLEntryDefinitionClass PLEntryDefinitionClass) ManualSortOrderForEntryKey(key objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLEntryDefinitionClass.class), objc.Sel("manualSortOrderForEntryKey:"), key)
	return objectivec.Object{ID: rv}
}
func (_PLEntryDefinitionClass PLEntryDefinitionClass) NotificationNameForEntryKeyWithFilterDefintion(key objectivec.IObject, defintion objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLEntryDefinitionClass.class), objc.Sel("notificationNameForEntryKey:withFilterDefintion:"), key, defintion)
	return objectivec.Object{ID: rv}
}
func (_PLEntryDefinitionClass PLEntryDefinitionClass) OverridesEntryDateForEntryDefinition(definition objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLEntryDefinitionClass.class), objc.Sel("overridesEntryDateForEntryDefinition:"), definition)
	return rv
}
func (_PLEntryDefinitionClass PLEntryDefinitionClass) OverridesEntryDateForEntryKey(key objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLEntryDefinitionClass.class), objc.Sel("overridesEntryDateForEntryKey:"), key)
	return rv
}
func (_PLEntryDefinitionClass PLEntryDefinitionClass) SchemaVersionForEntryDefinition(definition objectivec.IObject) float64 {
	rv := objc.SendIfResponds[float64](objc.ID(_PLEntryDefinitionClass.class), objc.Sel("schemaVersionForEntryDefinition:"), definition)
	return rv
}
func (_PLEntryDefinitionClass PLEntryDefinitionClass) SchemaVersionForEntryKey(key objectivec.IObject) float64 {
	rv := objc.SendIfResponds[float64](objc.ID(_PLEntryDefinitionClass.class), objc.Sel("schemaVersionForEntryKey:"), key)
	return rv
}
func (_PLEntryDefinitionClass PLEntryDefinitionClass) SharedInstance() PLEntryDefinition {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLEntryDefinitionClass.class), objc.Sel("sharedInstance"))
	return PLEntryDefinitionFromID(rv)
}
func (_PLEntryDefinitionClass PLEntryDefinitionClass) SortedKeysFromEntryDefinition(definition objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLEntryDefinitionClass.class), objc.Sel("sortedKeysFromEntryDefinition:"), definition)
	return objectivec.Object{ID: rv}
}
func (_PLEntryDefinitionClass PLEntryDefinitionClass) SubEntryKeyKeyForEntryDefinition(definition objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLEntryDefinitionClass.class), objc.Sel("subEntryKeyKeyForEntryDefinition:"), definition)
	return objectivec.Object{ID: rv}
}
func (_PLEntryDefinitionClass PLEntryDefinitionClass) SubEntryKeyKeyForEntryKey(key objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLEntryDefinitionClass.class), objc.Sel("subEntryKeyKeyForEntryKey:"), key)
	return objectivec.Object{ID: rv}
}
