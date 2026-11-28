// Code generated from Apple documentation for powerlogcore. DO NOT EDIT.

package powerlogcore

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [PPSEntryKey] class.
var (
	_PPSEntryKeyClass     PPSEntryKeyClass
	_PPSEntryKeyClassOnce sync.Once
)

func getPPSEntryKeyClass() PPSEntryKeyClass {
	_PPSEntryKeyClassOnce.Do(func() {
		_PPSEntryKeyClass = PPSEntryKeyClass{class: objc.GetClass("PPSEntryKey")}
	})
	return _PPSEntryKeyClass
}

// GetPPSEntryKeyClass returns the class object for PPSEntryKey.
func GetPPSEntryKeyClass() PPSEntryKeyClass {
	return getPPSEntryKeyClass()
}

type PPSEntryKeyClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (pc PPSEntryKeyClass) Class() objc.Class {
	return pc.class
}

// Alloc allocates memory for a new instance of the class.
func (pc PPSEntryKeyClass) Alloc() PPSEntryKey {
	rv := objc.SendIfResponds[PPSEntryKey](objc.ID(pc.class), objc.Sel("alloc"))
	return rv
}

type PPSEntryKey struct {
	objectivec.Object
}

// PPSEntryKeyFromID constructs a [PPSEntryKey] from an objc.ID.
func PPSEntryKeyFromID(id objc.ID) PPSEntryKey {
	return PPSEntryKey{objectivec.Object{ID: id}}
}

// Ensure PPSEntryKey implements IPPSEntryKey.
var _ IPPSEntryKey = PPSEntryKey{}

// An interface definition for the [PPSEntryKey] class.
type IPPSEntryKey interface {
	objectivec.IObject
}

// Init initializes the instance.
func (p PPSEntryKey) Init() PPSEntryKey {
	rv := objc.SendIfResponds[PPSEntryKey](p.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (p PPSEntryKey) Autorelease() PPSEntryKey {
	rv := objc.SendIfResponds[PPSEntryKey](p.ID, objc.Sel("autorelease"))
	return rv
}

// NewPPSEntryKey creates a new PPSEntryKey instance.
func NewPPSEntryKey() PPSEntryKey {
	class := getPPSEntryKeyClass()
	rv := objc.SendIfResponds[PPSEntryKey](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (_PPSEntryKeyClass PPSEntryKeyClass) PPSEnabled(pSEnabled objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PPSEntryKeyClass.class), objc.Sel("PPSEnabled:"), pSEnabled)
	return rv
}
func (_PPSEntryKeyClass PPSEntryKeyClass) AddAuxiliaryTypeWithEntryKey(type_ objectivec.IObject, key objectivec.IObject) {
	objc.SendIfResponds[struct{}](objc.ID(_PPSEntryKeyClass.class), objc.Sel("addAuxiliaryType:withEntryKey:"), type_, key)
}
func (_PPSEntryKeyClass PPSEntryKeyClass) AllAppIdentiferKeysForEntryKey(key objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PPSEntryKeyClass.class), objc.Sel("allAppIdentiferKeysForEntryKey:"), key)
	return objectivec.Object{ID: rv}
}
func (_PPSEntryKeyClass PPSEntryKeyClass) AllArrayKeysForEntryKey(key objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PPSEntryKeyClass.class), objc.Sel("allArrayKeysForEntryKey:"), key)
	return objectivec.Object{ID: rv}
}
func (_PPSEntryKeyClass PPSEntryKeyClass) AllBaseKeysForEntryKey(key objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PPSEntryKeyClass.class), objc.Sel("allBaseKeysForEntryKey:"), key)
	return objectivec.Object{ID: rv}
}
func (_PPSEntryKeyClass PPSEntryKeyClass) AllDMAKeysForEntryKey(key objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PPSEntryKeyClass.class), objc.Sel("allDMAKeysForEntryKey:"), key)
	return objectivec.Object{ID: rv}
}
func (_PPSEntryKeyClass PPSEntryKeyClass) AllDynamicKeysForEntryKey(key objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PPSEntryKeyClass.class), objc.Sel("allDynamicKeysForEntryKey:"), key)
	return objectivec.Object{ID: rv}
}
func (_PPSEntryKeyClass PPSEntryKeyClass) AllEntryKeys() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PPSEntryKeyClass.class), objc.Sel("allEntryKeys"))
	return objectivec.Object{ID: rv}
}
func (_PPSEntryKeyClass PPSEntryKeyClass) AllEntryKeysForStorage(storage int32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PPSEntryKeyClass.class), objc.Sel("allEntryKeysForStorage:"), storage)
	return objectivec.Object{ID: rv}
}
func (_PPSEntryKeyClass PPSEntryKeyClass) AllKeysForEntryKey(key objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PPSEntryKeyClass.class), objc.Sel("allKeysForEntryKey:"), key)
	return objectivec.Object{ID: rv}
}
func (_PPSEntryKeyClass PPSEntryKeyClass) AllMetricsForEntryKey(key objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PPSEntryKeyClass.class), objc.Sel("allMetricsForEntryKey:"), key)
	return objectivec.Object{ID: rv}
}
func (_PPSEntryKeyClass PPSEntryKeyClass) AnyMetricsForEntryKey(key objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PPSEntryKeyClass.class), objc.Sel("anyMetricsForEntryKey:"), key)
	return objectivec.Object{ID: rv}
}
func (_PPSEntryKeyClass PPSEntryKeyClass) ArrayMetricsForEntryKey(key objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PPSEntryKeyClass.class), objc.Sel("arrayMetricsForEntryKey:"), key)
	return objectivec.Object{ID: rv}
}
func (_PPSEntryKeyClass PPSEntryKeyClass) BaseMetricsForEntryKey(key objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PPSEntryKeyClass.class), objc.Sel("baseMetricsForEntryKey:"), key)
	return objectivec.Object{ID: rv}
}
func (_PPSEntryKeyClass PPSEntryKeyClass) CategoryForEntryKey(key objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PPSEntryKeyClass.class), objc.Sel("categoryForEntryKey:"), key)
	return objectivec.Object{ID: rv}
}
func (_PPSEntryKeyClass PPSEntryKeyClass) DirectionalityForEntryKey(key objectivec.IObject) int32 {
	rv := objc.SendIfResponds[int32](objc.ID(_PPSEntryKeyClass.class), objc.Sel("directionalityForEntryKey:"), key)
	return rv
}
func (_PPSEntryKeyClass PPSEntryKeyClass) DynamicMetricsForEntryKey(key objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PPSEntryKeyClass.class), objc.Sel("dynamicMetricsForEntryKey:"), key)
	return objectivec.Object{ID: rv}
}
func (_PPSEntryKeyClass PPSEntryKeyClass) DynamicTableNameForEntryKey(key objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PPSEntryKeyClass.class), objc.Sel("dynamicTableNameForEntryKey:"), key)
	return objectivec.Object{ID: rv}
}
func (_PPSEntryKeyClass PPSEntryKeyClass) EntryKeyForMetric(metric objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PPSEntryKeyClass.class), objc.Sel("entryKeyForMetric:"), metric)
	return objectivec.Object{ID: rv}
}
func (_PPSEntryKeyClass PPSEntryKeyClass) EntryKeyFromSelector(selector objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PPSEntryKeyClass.class), objc.Sel("entryKeyFromSelector:"), selector)
	return objectivec.Object{ID: rv}
}
func (_PPSEntryKeyClass PPSEntryKeyClass) EntrySelectorForMetric(metric objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PPSEntryKeyClass.class), objc.Sel("entrySelectorForMetric:"), metric)
	return objectivec.Object{ID: rv}
}
func (_PPSEntryKeyClass PPSEntryKeyClass) FilterEntryLoggingForEntryKey(key objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PPSEntryKeyClass.class), objc.Sel("filterEntryLoggingForEntryKey:"), key)
	return rv
}
func (_PPSEntryKeyClass PPSEntryKeyClass) HasAppIdentiferKeys(keys objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PPSEntryKeyClass.class), objc.Sel("hasAppIdentiferKeys:"), keys)
	return rv
}
func (_PPSEntryKeyClass PPSEntryKeyClass) HasArrayKeys(keys objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PPSEntryKeyClass.class), objc.Sel("hasArrayKeys:"), keys)
	return rv
}
func (_PPSEntryKeyClass PPSEntryKeyClass) HasDMAKeys(dMAKeys objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PPSEntryKeyClass.class), objc.Sel("hasDMAKeys:"), dMAKeys)
	return rv
}
func (_PPSEntryKeyClass PPSEntryKeyClass) HasDynamicKeys(keys objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PPSEntryKeyClass.class), objc.Sel("hasDynamicKeys:"), keys)
	return rv
}
func (_PPSEntryKeyClass PPSEntryKeyClass) MetricsForEntryKey(key objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PPSEntryKeyClass.class), objc.Sel("metricsForEntryKey:"), key)
	return objectivec.Object{ID: rv}
}
func (_PPSEntryKeyClass PPSEntryKeyClass) ResetMetricsForEntryKey(key objectivec.IObject) {
	objc.SendIfResponds[struct{}](objc.ID(_PPSEntryKeyClass.class), objc.Sel("resetMetricsForEntryKey:"), key)
}
func (_PPSEntryKeyClass PPSEntryKeyClass) SetupEntryKeyForMetric(metric objectivec.IObject) {
	objc.SendIfResponds[struct{}](objc.ID(_PPSEntryKeyClass.class), objc.Sel("setupEntryKeyForMetric:"), metric)
}
func (_PPSEntryKeyClass PPSEntryKeyClass) StorageForEntryKey(key objectivec.IObject) int32 {
	rv := objc.SendIfResponds[int32](objc.ID(_PPSEntryKeyClass.class), objc.Sel("storageForEntryKey:"), key)
	return rv
}
func (_PPSEntryKeyClass PPSEntryKeyClass) SubsystemForEntryKey(key objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PPSEntryKeyClass.class), objc.Sel("subsystemForEntryKey:"), key)
	return objectivec.Object{ID: rv}
}
func (_PPSEntryKeyClass PPSEntryKeyClass) TimeToLiveForEntryKey(key objectivec.IObject) int64 {
	rv := objc.SendIfResponds[int64](objc.ID(_PPSEntryKeyClass.class), objc.Sel("timeToLiveForEntryKey:"), key)
	return rv
}
