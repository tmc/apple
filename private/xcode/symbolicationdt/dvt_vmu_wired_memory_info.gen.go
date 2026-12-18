// Code generated from Apple documentation for symbolicationdt. DO NOT EDIT.

package symbolicationdt

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DvtVMUWiredMemoryInfo] class.
var (
	_DvtVMUWiredMemoryInfoClass     DvtVMUWiredMemoryInfoClass
	_DvtVMUWiredMemoryInfoClassOnce sync.Once
)

func getDvtVMUWiredMemoryInfoClass() DvtVMUWiredMemoryInfoClass {
	_DvtVMUWiredMemoryInfoClassOnce.Do(func() {
		_DvtVMUWiredMemoryInfoClass = DvtVMUWiredMemoryInfoClass{class: objc.GetClass("DVT_VMUWiredMemoryInfo")}
	})
	return _DvtVMUWiredMemoryInfoClass
}

// GetDvtVMUWiredMemoryInfoClass returns the class object for DVT_VMUWiredMemoryInfo.
func GetDvtVMUWiredMemoryInfoClass() DvtVMUWiredMemoryInfoClass {
	return getDvtVMUWiredMemoryInfoClass()
}

type DvtVMUWiredMemoryInfoClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DvtVMUWiredMemoryInfoClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DvtVMUWiredMemoryInfoClass) Alloc() DvtVMUWiredMemoryInfo {
	rv := objc.SendIfResponds[DvtVMUWiredMemoryInfo](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DvtVMUWiredMemoryInfo._kextLookupDictionary]
//   - [DvtVMUWiredMemoryInfo.CounterInfo]
//   - [DvtVMUWiredMemoryInfo.GetCounterNameForSite]
//   - [DvtVMUWiredMemoryInfo.GetTagNameForSite]
//   - [DvtVMUWiredMemoryInfo.ResetMachInfo]
//   - [DvtVMUWiredMemoryInfo.Sample]
//   - [DvtVMUWiredMemoryInfo.SampleRedacted]
//   - [DvtVMUWiredMemoryInfo.VmRegionInfo]
//   - [DvtVMUWiredMemoryInfo.ZoneInfo]
//   - [DvtVMUWiredMemoryInfo.InitWithZoneNamesNameCountZoneInfoZoneInfoCountWiredInfoWiredInfoCount]
type DvtVMUWiredMemoryInfo struct {
	objectivec.Object
}

// DvtVMUWiredMemoryInfoFromID constructs a [DvtVMUWiredMemoryInfo] from an objc.ID.
func DvtVMUWiredMemoryInfoFromID(id objc.ID) DvtVMUWiredMemoryInfo {
	return DvtVMUWiredMemoryInfo{objectivec.Object{ID: id}}
}

// DVT_VMUWiredMemoryInfoFromID is an alias for [DvtVMUWiredMemoryInfoFromID] for cross-framework compatibility.
func DVT_VMUWiredMemoryInfoFromID(id objc.ID) DvtVMUWiredMemoryInfo {
	return DvtVMUWiredMemoryInfoFromID(id)
}

// Ensure DvtVMUWiredMemoryInfo implements IDvtVMUWiredMemoryInfo.
var _ IDvtVMUWiredMemoryInfo = DvtVMUWiredMemoryInfo{}

// An interface definition for the [DvtVMUWiredMemoryInfo] class.
//
// # Methods
//
//   - [IDvtVMUWiredMemoryInfo._kextLookupDictionary]
//   - [IDvtVMUWiredMemoryInfo.CounterInfo]
//   - [IDvtVMUWiredMemoryInfo.GetCounterNameForSite]
//   - [IDvtVMUWiredMemoryInfo.GetTagNameForSite]
//   - [IDvtVMUWiredMemoryInfo.ResetMachInfo]
//   - [IDvtVMUWiredMemoryInfo.Sample]
//   - [IDvtVMUWiredMemoryInfo.SampleRedacted]
//   - [IDvtVMUWiredMemoryInfo.VmRegionInfo]
//   - [IDvtVMUWiredMemoryInfo.ZoneInfo]
//   - [IDvtVMUWiredMemoryInfo.InitWithZoneNamesNameCountZoneInfoZoneInfoCountWiredInfoWiredInfoCount]
type IDvtVMUWiredMemoryInfo interface {
	objectivec.IObject

	// Topic: Methods

	_kextLookupDictionary() objectivec.IObject
	CounterInfo() objectivec.IObject
	GetCounterNameForSite(site uint64) objectivec.IObject
	GetTagNameForSite(site uint64) objectivec.IObject
	ResetMachInfo()
	Sample() bool
	SampleRedacted() bool
	VmRegionInfo() objectivec.IObject
	ZoneInfo() objectivec.IObject
	InitWithZoneNamesNameCountZoneInfoZoneInfoCountWiredInfoWiredInfoCount(names *MachZoneName, count uint32, info *MachZoneInfoData, count2 uint32, info2 *MachMemoryInfo, count3 uint32) DvtVMUWiredMemoryInfo
}

// Init initializes the instance.
func (d DvtVMUWiredMemoryInfo) Init() DvtVMUWiredMemoryInfo {
	rv := objc.SendIfResponds[DvtVMUWiredMemoryInfo](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DvtVMUWiredMemoryInfo) Autorelease() DvtVMUWiredMemoryInfo {
	rv := objc.SendIfResponds[DvtVMUWiredMemoryInfo](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDvtVMUWiredMemoryInfo creates a new DvtVMUWiredMemoryInfo instance.
func NewDvtVMUWiredMemoryInfo() DvtVMUWiredMemoryInfo {
	class := getDvtVMUWiredMemoryInfoClass()
	rv := objc.SendIfResponds[DvtVMUWiredMemoryInfo](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDvtVMUWiredMemoryInfoWithZoneNamesNameCountZoneInfoZoneInfoCountWiredInfoWiredInfoCount(names *MachZoneName, count uint32, info *MachZoneInfoData, count2 uint32, info2 *MachMemoryInfo, count3 uint32) DvtVMUWiredMemoryInfo {
	instance := getDvtVMUWiredMemoryInfoClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithZoneNames:nameCount:zoneInfo:zoneInfoCount:wiredInfo:wiredInfoCount:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUWiredMemoryInfo{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithZoneNames:nameCount:zoneInfo:zoneInfoCount:wiredInfo:wiredInfoCount:"), unsafe.Pointer(names), count, unsafe.Pointer(info), count2, unsafe.Pointer(info2), count3)
	return DvtVMUWiredMemoryInfoFromID(rv)
}

func (d DvtVMUWiredMemoryInfo) _kextLookupDictionary() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_kextLookupDictionary"))
	return objectivec.Object{ID: rv}
}

// KextLookupDictionary is an exported wrapper for the private method _kextLookupDictionary.
func (d DvtVMUWiredMemoryInfo) KextLookupDictionary() (objectivec.IObject, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_kextLookupDictionary")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_kextLookupDictionary"}
		return nil, err
	}
	return d._kextLookupDictionary(), nil
}

// CanKextLookupDictionary reports whether the receiver responds to the private selector _kextLookupDictionary.
func (d DvtVMUWiredMemoryInfo) CanKextLookupDictionary() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_kextLookupDictionary"))
}
func (d DvtVMUWiredMemoryInfo) CounterInfo() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("counterInfo"))
	return objectivec.Object{ID: rv}
}
func (d DvtVMUWiredMemoryInfo) GetCounterNameForSite(site uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("getCounterNameForSite:"), site)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUWiredMemoryInfo) GetTagNameForSite(site uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("getTagNameForSite:"), site)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUWiredMemoryInfo) ResetMachInfo() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("resetMachInfo"))
}
func (d DvtVMUWiredMemoryInfo) Sample() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("sample"))
	return rv
}
func (d DvtVMUWiredMemoryInfo) SampleRedacted() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("sampleRedacted"))
	return rv
}
func (d DvtVMUWiredMemoryInfo) VmRegionInfo() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("vmRegionInfo"))
	return objectivec.Object{ID: rv}
}
func (d DvtVMUWiredMemoryInfo) ZoneInfo() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("zoneInfo"))
	return objectivec.Object{ID: rv}
}
func (d DvtVMUWiredMemoryInfo) InitWithZoneNamesNameCountZoneInfoZoneInfoCountWiredInfoWiredInfoCount(names *MachZoneName, count uint32, info *MachZoneInfoData, count2 uint32, info2 *MachMemoryInfo, count3 uint32) DvtVMUWiredMemoryInfo {
	rv := objc.SendIfResponds[DvtVMUWiredMemoryInfo](d.ID, objc.Sel("initWithZoneNames:nameCount:zoneInfo:zoneInfoCount:wiredInfo:wiredInfoCount:"), unsafe.Pointer(names), count, unsafe.Pointer(info), count2, unsafe.Pointer(info2), count3)
	return rv
}
