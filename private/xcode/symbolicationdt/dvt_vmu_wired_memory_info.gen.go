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
//   - [DvtVMUWiredMemoryInfo.ResetMachInfo]
//   - [DvtVMUWiredMemoryInfo.Dealloc]
//   - [DvtVMUWiredMemoryInfo.Sample]
//   - [DvtVMUWiredMemoryInfo.ZoneInfo]
//   - [DvtVMUWiredMemoryInfo.VmRegionInfo]
//   - [DvtVMUWiredMemoryInfo.CounterInfo]
//   - [DvtVMUWiredMemoryInfo.GetTagNameForSite]
//   - [DvtVMUWiredMemoryInfo.GetCounterNameForSite]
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
//   - [IDvtVMUWiredMemoryInfo.ResetMachInfo]
//   - [IDvtVMUWiredMemoryInfo.Dealloc]
//   - [IDvtVMUWiredMemoryInfo.Sample]
//   - [IDvtVMUWiredMemoryInfo.ZoneInfo]
//   - [IDvtVMUWiredMemoryInfo.VmRegionInfo]
//   - [IDvtVMUWiredMemoryInfo.CounterInfo]
//   - [IDvtVMUWiredMemoryInfo.GetTagNameForSite]
//   - [IDvtVMUWiredMemoryInfo.GetCounterNameForSite]
//   - [IDvtVMUWiredMemoryInfo.InitWithZoneNamesNameCountZoneInfoZoneInfoCountWiredInfoWiredInfoCount]
type IDvtVMUWiredMemoryInfo interface {
	objectivec.IObject

	// Topic: Methods

	ResetMachInfo()
	Dealloc()
	Sample() bool
	ZoneInfo() objectivec.IObject
	VmRegionInfo() objectivec.IObject
	CounterInfo() objectivec.IObject
	GetTagNameForSite(site uint64) objectivec.IObject
	GetCounterNameForSite(site uint64) objectivec.IObject
	InitWithZoneNamesNameCountZoneInfoZoneInfoCountWiredInfoWiredInfoCount(names unsafe.Pointer, count uint32, info unsafe.Pointer, count2 uint32, info2 unsafe.Pointer, count3 uint32) DvtVMUWiredMemoryInfo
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

func NewDVT_VMUWiredMemoryInfoWithZoneNamesNameCountZoneInfoZoneInfoCountWiredInfoWiredInfoCount(names unsafe.Pointer, count uint32, info unsafe.Pointer, count2 uint32, info2 unsafe.Pointer, count3 uint32) DvtVMUWiredMemoryInfo {
	instance := getDvtVMUWiredMemoryInfoClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithZoneNames:nameCount:zoneInfo:zoneInfoCount:wiredInfo:wiredInfoCount:"), names, count, info, count2, info2, count3)
	return DvtVMUWiredMemoryInfoFromID(rv)
}

func (d DvtVMUWiredMemoryInfo) ResetMachInfo() {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("resetMachInfo"))
}
func (d DvtVMUWiredMemoryInfo) Dealloc() {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("dealloc"))
}
func (d DvtVMUWiredMemoryInfo) Sample() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("sample"))
	return rv
}
func (d DvtVMUWiredMemoryInfo) ZoneInfo() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("zoneInfo"))
	return objectivec.Object{ID: rv}
}
func (d DvtVMUWiredMemoryInfo) VmRegionInfo() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("vmRegionInfo"))
	return objectivec.Object{ID: rv}
}
func (d DvtVMUWiredMemoryInfo) CounterInfo() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("counterInfo"))
	return objectivec.Object{ID: rv}
}
func (d DvtVMUWiredMemoryInfo) GetTagNameForSite(site uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("getTagNameForSite:"), site)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUWiredMemoryInfo) GetCounterNameForSite(site uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("getCounterNameForSite:"), site)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUWiredMemoryInfo) InitWithZoneNamesNameCountZoneInfoZoneInfoCountWiredInfoWiredInfoCount(names unsafe.Pointer, count uint32, info unsafe.Pointer, count2 uint32, info2 unsafe.Pointer, count3 uint32) DvtVMUWiredMemoryInfo {
	rv := objc.SendIfResponds[DvtVMUWiredMemoryInfo](d.ID, objc.Sel("initWithZoneNames:nameCount:zoneInfo:zoneInfoCount:wiredInfo:wiredInfoCount:"), names, count, info, count2, info2, count3)
	return rv
}
