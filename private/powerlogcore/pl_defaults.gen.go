// Code generated from Apple documentation for powerlogcore. DO NOT EDIT.

package powerlogcore

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [PLDefaults] class.
var (
	_PLDefaultsClass     PLDefaultsClass
	_PLDefaultsClassOnce sync.Once
)

func getPLDefaultsClass() PLDefaultsClass {
	_PLDefaultsClassOnce.Do(func() {
		_PLDefaultsClass = PLDefaultsClass{class: objc.GetClass("PLDefaults")}
	})
	return _PLDefaultsClass
}

// GetPLDefaultsClass returns the class object for PLDefaults.
func GetPLDefaultsClass() PLDefaultsClass {
	return getPLDefaultsClass()
}

type PLDefaultsClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (pc PLDefaultsClass) Class() objc.Class {
	return pc.class
}

// Alloc allocates memory for a new instance of the class.
func (pc PLDefaultsClass) Alloc() PLDefaults {
	rv := objc.SendIfResponds[PLDefaults](objc.ID(pc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [PLDefaults.DebugEnabled]
//   - [PLDefaults.SetDebugEnabled]
//   - [PLDefaults.EnableRestartAtEPL]
//   - [PLDefaults.SetEnableRestartAtEPL]
//   - [PLDefaults.EplEnabled]
//   - [PLDefaults.SetEplEnabled]
//   - [PLDefaults.InstancePrefsCache]
//   - [PLDefaults.SetInstancePrefsCache]
//   - [PLDefaults.InstancePrefsObjectForKey]
//   - [PLDefaults.ManagedPrefsCache]
//   - [PLDefaults.SetManagedPrefsCache]
//   - [PLDefaults.ManagedPrefsObjectForKeyForApplicationIDSynchronize]
//   - [PLDefaults.UserDefaultsObjectForKeyForApplicationIDSynchronize]
//   - [PLDefaults.UserPrefsCache]
//   - [PLDefaults.SetUserPrefsCache]
type PLDefaults struct {
	objectivec.Object
}

// PLDefaultsFromID constructs a [PLDefaults] from an objc.ID.
func PLDefaultsFromID(id objc.ID) PLDefaults {
	return PLDefaults{objectivec.Object{ID: id}}
}

// Ensure PLDefaults implements IPLDefaults.
var _ IPLDefaults = PLDefaults{}

// An interface definition for the [PLDefaults] class.
//
// # Methods
//
//   - [IPLDefaults.DebugEnabled]
//   - [IPLDefaults.SetDebugEnabled]
//   - [IPLDefaults.EnableRestartAtEPL]
//   - [IPLDefaults.SetEnableRestartAtEPL]
//   - [IPLDefaults.EplEnabled]
//   - [IPLDefaults.SetEplEnabled]
//   - [IPLDefaults.InstancePrefsCache]
//   - [IPLDefaults.SetInstancePrefsCache]
//   - [IPLDefaults.InstancePrefsObjectForKey]
//   - [IPLDefaults.ManagedPrefsCache]
//   - [IPLDefaults.SetManagedPrefsCache]
//   - [IPLDefaults.ManagedPrefsObjectForKeyForApplicationIDSynchronize]
//   - [IPLDefaults.UserDefaultsObjectForKeyForApplicationIDSynchronize]
//   - [IPLDefaults.UserPrefsCache]
//   - [IPLDefaults.SetUserPrefsCache]
type IPLDefaults interface {
	objectivec.IObject

	// Topic: Methods

	DebugEnabled() bool
	SetDebugEnabled(value bool)
	EnableRestartAtEPL() bool
	SetEnableRestartAtEPL(value bool)
	EplEnabled() bool
	SetEplEnabled(value bool)
	InstancePrefsCache() foundation.INSDictionary
	SetInstancePrefsCache(value foundation.INSDictionary)
	InstancePrefsObjectForKey(key objectivec.IObject) objectivec.IObject
	ManagedPrefsCache() foundation.INSDictionary
	SetManagedPrefsCache(value foundation.INSDictionary)
	ManagedPrefsObjectForKeyForApplicationIDSynchronize(key objectivec.IObject, id objectivec.IObject, synchronize bool) objectivec.IObject
	UserDefaultsObjectForKeyForApplicationIDSynchronize(key objectivec.IObject, id objectivec.IObject, synchronize bool) objectivec.IObject
	UserPrefsCache() foundation.INSDictionary
	SetUserPrefsCache(value foundation.INSDictionary)
}

// Init initializes the instance.
func (p PLDefaults) Init() PLDefaults {
	rv := objc.SendIfResponds[PLDefaults](p.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (p PLDefaults) Autorelease() PLDefaults {
	rv := objc.SendIfResponds[PLDefaults](p.ID, objc.Sel("autorelease"))
	return rv
}

// NewPLDefaults creates a new PLDefaults instance.
func NewPLDefaults() PLDefaults {
	class := getPLDefaultsClass()
	rv := objc.SendIfResponds[PLDefaults](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (p PLDefaults) InstancePrefsObjectForKey(key objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("instancePrefsObjectForKey:"), key)
	return objectivec.Object{ID: rv}
}
func (p PLDefaults) ManagedPrefsObjectForKeyForApplicationIDSynchronize(key objectivec.IObject, id objectivec.IObject, synchronize bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("managedPrefsObjectForKey:forApplicationID:synchronize:"), key, id, synchronize)
	return objectivec.Object{ID: rv}
}
func (p PLDefaults) UserDefaultsObjectForKeyForApplicationIDSynchronize(key objectivec.IObject, id objectivec.IObject, synchronize bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("userDefaultsObjectForKey:forApplicationID:synchronize:"), key, id, synchronize)
	return objectivec.Object{ID: rv}
}

func (_PLDefaultsClass PLDefaultsClass) AddActiveTaskingRequest(request objectivec.IObject) {
	objc.SendIfResponds[struct{}](objc.ID(_PLDefaultsClass.class), objc.Sel("addActiveTaskingRequest:"), request)
}
func (_PLDefaultsClass PLDefaultsClass) AllDefaultsEnabled() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLDefaultsClass.class), objc.Sel("allDefaultsEnabled"))
	return objectivec.Object{ID: rv}
}
func (_PLDefaultsClass PLDefaultsClass) ApplicationID() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLDefaultsClass.class), objc.Sel("applicationID"))
	return objectivec.Object{ID: rv}
}
func (_PLDefaultsClass PLDefaultsClass) BoolForKey(key objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLDefaultsClass.class), objc.Sel("boolForKey:"), key)
	return rv
}
func (_PLDefaultsClass PLDefaultsClass) BoolForKeyIfNotSet(key objectivec.IObject, set bool) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLDefaultsClass.class), objc.Sel("boolForKey:ifNotSet:"), key, set)
	return rv
}
func (_PLDefaultsClass PLDefaultsClass) DoubleForKey(key objectivec.IObject) float64 {
	rv := objc.SendIfResponds[float64](objc.ID(_PLDefaultsClass.class), objc.Sel("doubleForKey:"), key)
	return rv
}
func (_PLDefaultsClass PLDefaultsClass) DoubleForKeyIfNotSet(key objectivec.IObject, set float64) float64 {
	rv := objc.SendIfResponds[float64](objc.ID(_PLDefaultsClass.class), objc.Sel("doubleForKey:ifNotSet:"), key, set)
	return rv
}
func (_PLDefaultsClass PLDefaultsClass) FullMode() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLDefaultsClass.class), objc.Sel("fullMode"))
	return rv
}
func (_PLDefaultsClass PLDefaultsClass) FullModeForClass(class objc.Class) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLDefaultsClass.class), objc.Sel("fullModeForClass:"), class)
	return rv
}
func (_PLDefaultsClass PLDefaultsClass) FullPLLog() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLDefaultsClass.class), objc.Sel("fullPLLog"))
	return rv
}
func (_PLDefaultsClass PLDefaultsClass) IsClassDebugEnabled(enabled objc.Class) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLDefaultsClass.class), objc.Sel("isClassDebugEnabled:"), enabled)
	return rv
}
func (_PLDefaultsClass PLDefaultsClass) IsClassDebugEnabledForKey(enabled objc.Class, key objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLDefaultsClass.class), objc.Sel("isClassDebugEnabled:forKey:"), enabled, key)
	return rv
}
func (_PLDefaultsClass PLDefaultsClass) IsClassNameDebugEnabled(enabled objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLDefaultsClass.class), objc.Sel("isClassNameDebugEnabled:"), enabled)
	return rv
}
func (_PLDefaultsClass PLDefaultsClass) IsClassNameDebugEnabledForKey(enabled objectivec.IObject, key objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLDefaultsClass.class), objc.Sel("isClassNameDebugEnabled:forKey:"), enabled, key)
	return rv
}
func (_PLDefaultsClass PLDefaultsClass) IsDevBoard() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLDefaultsClass.class), objc.Sel("isDevBoard"))
	return rv
}
func (_PLDefaultsClass PLDefaultsClass) IsModelTrigger() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLDefaultsClass.class), objc.Sel("isModelTrigger"))
	return rv
}
func (_PLDefaultsClass PLDefaultsClass) IsModelingDebugEnabled() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLDefaultsClass.class), objc.Sel("isModelingDebugEnabled"))
	return rv
}
func (_PLDefaultsClass PLDefaultsClass) IsTaskFullEPLMode() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLDefaultsClass.class), objc.Sel("isTaskFullEPLMode"))
	return rv
}
func (_PLDefaultsClass PLDefaultsClass) LiteMode() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLDefaultsClass.class), objc.Sel("liteMode"))
	return rv
}
func (_PLDefaultsClass PLDefaultsClass) LiveModeQuery() int32 {
	rv := objc.SendIfResponds[int32](objc.ID(_PLDefaultsClass.class), objc.Sel("liveModeQuery"))
	return rv
}
func (_PLDefaultsClass PLDefaultsClass) LongForKey(key objectivec.IObject) int64 {
	rv := objc.SendIfResponds[int64](objc.ID(_PLDefaultsClass.class), objc.Sel("longForKey:"), key)
	return rv
}
func (_PLDefaultsClass PLDefaultsClass) LongForKeyIfNotSet(key objectivec.IObject, set int64) int64 {
	rv := objc.SendIfResponds[int64](objc.ID(_PLDefaultsClass.class), objc.Sel("longForKey:ifNotSet:"), key, set)
	return rv
}
func (_PLDefaultsClass PLDefaultsClass) Mode() int64 {
	rv := objc.SendIfResponds[int64](objc.ID(_PLDefaultsClass.class), objc.Sel("mode"))
	return rv
}
func (_PLDefaultsClass PLDefaultsClass) ObjectExistsForKey(key objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLDefaultsClass.class), objc.Sel("objectExistsForKey:"), key)
	return rv
}
func (_PLDefaultsClass PLDefaultsClass) ObjectForKey(key objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLDefaultsClass.class), objc.Sel("objectForKey:"), key)
	return objectivec.Object{ID: rv}
}
func (_PLDefaultsClass PLDefaultsClass) ObjectForKeyForApplicationIDSynchronize(key objectivec.IObject, id objectivec.IObject, synchronize bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLDefaultsClass.class), objc.Sel("objectForKey:forApplicationID:synchronize:"), key, id, synchronize)
	return objectivec.Object{ID: rv}
}
func (_PLDefaultsClass PLDefaultsClass) ObjectForKeyIfNotSet(key objectivec.IObject, set objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLDefaultsClass.class), objc.Sel("objectForKey:ifNotSet:"), key, set)
	return objectivec.Object{ID: rv}
}
func (_PLDefaultsClass PLDefaultsClass) ObjectForKeySynchronize(key objectivec.IObject, synchronize bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLDefaultsClass.class), objc.Sel("objectForKey:synchronize:"), key, synchronize)
	return objectivec.Object{ID: rv}
}
func (_PLDefaultsClass PLDefaultsClass) OldFullMode() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLDefaultsClass.class), objc.Sel("oldFullMode"))
	return rv
}
func (_PLDefaultsClass PLDefaultsClass) RegisterEPLNotificationWithQueue(queue objectivec.IObject) {
	objc.SendIfResponds[struct{}](objc.ID(_PLDefaultsClass.class), objc.Sel("registerEPLNotificationWithQueue:"), queue)
}
func (_PLDefaultsClass PLDefaultsClass) RemoveActiveTaskingRequest(request objectivec.IObject) {
	objc.SendIfResponds[struct{}](objc.ID(_PLDefaultsClass.class), objc.Sel("removeActiveTaskingRequest:"), request)
}
func (_PLDefaultsClass PLDefaultsClass) RemoveAllActiveTaskingRequests() {
	objc.SendIfResponds[struct{}](objc.ID(_PLDefaultsClass.class), objc.Sel("removeAllActiveTaskingRequests"))
}
func (_PLDefaultsClass PLDefaultsClass) ResetUserDefaultCacheForKey(key objectivec.IObject) {
	objc.SendIfResponds[struct{}](objc.ID(_PLDefaultsClass.class), objc.Sel("resetUserDefaultCacheForKey:"), key)
}
func (_PLDefaultsClass PLDefaultsClass) ResetUserDefaultCacheForKeyForApplicationID(key objectivec.IObject, id objectivec.IObject) {
	objc.SendIfResponds[struct{}](objc.ID(_PLDefaultsClass.class), objc.Sel("resetUserDefaultCacheForKey:forApplicationID:"), key, id)
}
func (_PLDefaultsClass PLDefaultsClass) SetClassDebugEnabled(class objc.Class, enabled bool) {
	objc.SendIfResponds[struct{}](objc.ID(_PLDefaultsClass.class), objc.Sel("setClass:debugEnabled:"), class, enabled)
}
func (_PLDefaultsClass PLDefaultsClass) SetClassDebugEnabledForKey(class objc.Class, enabled bool, key objectivec.IObject) {
	objc.SendIfResponds[struct{}](objc.ID(_PLDefaultsClass.class), objc.Sel("setClass:debugEnabled:forKey:"), class, enabled, key)
}
func (_PLDefaultsClass PLDefaultsClass) SetClassNameDebugEnabled(name objectivec.IObject, enabled bool) {
	objc.SendIfResponds[struct{}](objc.ID(_PLDefaultsClass.class), objc.Sel("setClassName:debugEnabled:"), name, enabled)
}
func (_PLDefaultsClass PLDefaultsClass) SetClassNameDebugEnabledForKey(name objectivec.IObject, enabled bool, key objectivec.IObject) {
	objc.SendIfResponds[struct{}](objc.ID(_PLDefaultsClass.class), objc.Sel("setClassName:debugEnabled:forKey:"), name, enabled, key)
}
func (_PLDefaultsClass PLDefaultsClass) SetLastUploadDateForSubmitReason(date objectivec.IObject, reason objectivec.IObject) {
	objc.SendIfResponds[struct{}](objc.ID(_PLDefaultsClass.class), objc.Sel("setLastUploadDate:ForSubmitReason:"), date, reason)
}
func (_PLDefaultsClass PLDefaultsClass) SetObjectForKey(object objectivec.IObject, key objectivec.IObject) {
	objc.SendIfResponds[struct{}](objc.ID(_PLDefaultsClass.class), objc.Sel("setObject:forKey:"), object, key)
}
func (_PLDefaultsClass PLDefaultsClass) SetObjectForKeyForApplicationIDSaveToDisk(object objectivec.IObject, key objectivec.IObject, id objectivec.IObject, disk bool) {
	objc.SendIfResponds[struct{}](objc.ID(_PLDefaultsClass.class), objc.Sel("setObject:forKey:forApplicationID:saveToDisk:"), object, key, id, disk)
}
func (_PLDefaultsClass PLDefaultsClass) SetObjectForKeySaveToDisk(object objectivec.IObject, key objectivec.IObject, disk bool) {
	objc.SendIfResponds[struct{}](objc.ID(_PLDefaultsClass.class), objc.Sel("setObject:forKey:saveToDisk:"), object, key, disk)
}
func (_PLDefaultsClass PLDefaultsClass) SharedDefaults() PLDefaults {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLDefaultsClass.class), objc.Sel("sharedDefaults"))
	return PLDefaultsFromID(rv)
}
func (_PLDefaultsClass PLDefaultsClass) TaskMode() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLDefaultsClass.class), objc.Sel("taskMode"))
	return rv
}

func (p PLDefaults) DebugEnabled() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("debugEnabled"))
	return rv
}
func (p PLDefaults) SetDebugEnabled(value bool) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setDebugEnabled:"), value)
}
func (p PLDefaults) EnableRestartAtEPL() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("enableRestartAtEPL"))
	return rv
}
func (p PLDefaults) SetEnableRestartAtEPL(value bool) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setEnableRestartAtEPL:"), value)
}
func (p PLDefaults) EplEnabled() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("eplEnabled"))
	return rv
}
func (p PLDefaults) SetEplEnabled(value bool) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setEplEnabled:"), value)
}
func (p PLDefaults) InstancePrefsCache() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("instancePrefsCache"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (p PLDefaults) SetInstancePrefsCache(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setInstancePrefsCache:"), value)
}
func (p PLDefaults) ManagedPrefsCache() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("managedPrefsCache"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (p PLDefaults) SetManagedPrefsCache(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setManagedPrefsCache:"), value)
}
func (p PLDefaults) UserPrefsCache() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("userPrefsCache"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (p PLDefaults) SetUserPrefsCache(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setUserPrefsCache:"), value)
}
