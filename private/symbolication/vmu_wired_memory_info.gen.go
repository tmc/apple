// Code generated from Apple documentation for symbolication. DO NOT EDIT.

package symbolication

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VMUWiredMemoryInfo] class.
var (
	_VMUWiredMemoryInfoClass     VMUWiredMemoryInfoClass
	_VMUWiredMemoryInfoClassOnce sync.Once
)

func getVMUWiredMemoryInfoClass() VMUWiredMemoryInfoClass {
	_VMUWiredMemoryInfoClassOnce.Do(func() {
		_VMUWiredMemoryInfoClass = VMUWiredMemoryInfoClass{class: objc.GetClass("VMUWiredMemoryInfo")}
	})
	return _VMUWiredMemoryInfoClass
}

// GetVMUWiredMemoryInfoClass returns the class object for VMUWiredMemoryInfo.
func GetVMUWiredMemoryInfoClass() VMUWiredMemoryInfoClass {
	return getVMUWiredMemoryInfoClass()
}

type VMUWiredMemoryInfoClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (vc VMUWiredMemoryInfoClass) Class() objc.Class {
	return vc.class
}

// Alloc allocates memory for a new instance of the class.
func (vc VMUWiredMemoryInfoClass) Alloc() VMUWiredMemoryInfo {
	rv := objc.SendIfResponds[VMUWiredMemoryInfo](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [VMUWiredMemoryInfo.CounterInfo]
//   - [VMUWiredMemoryInfo.GetCounterNameForSite]
//   - [VMUWiredMemoryInfo.GetTagNameForSite]
//   - [VMUWiredMemoryInfo.ResetMachInfo]
//   - [VMUWiredMemoryInfo.Sample]
//   - [VMUWiredMemoryInfo.SampleRedacted]
//   - [VMUWiredMemoryInfo.VmRegionInfo]
//   - [VMUWiredMemoryInfo.ZoneInfo]
//   - [VMUWiredMemoryInfo.InitWithZoneNamesNameCountZoneInfoZoneInfoCountWiredInfoWiredInfoCount]
type VMUWiredMemoryInfo struct {
	objectivec.Object
}

// VMUWiredMemoryInfoFromID constructs a [VMUWiredMemoryInfo] from an objc.ID.
func VMUWiredMemoryInfoFromID(id objc.ID) VMUWiredMemoryInfo {
	return VMUWiredMemoryInfo{objectivec.Object{ID: id}}
}

// Ensure VMUWiredMemoryInfo implements IVMUWiredMemoryInfo.
var _ IVMUWiredMemoryInfo = VMUWiredMemoryInfo{}

// An interface definition for the [VMUWiredMemoryInfo] class.
//
// # Methods
//
//   - [IVMUWiredMemoryInfo.CounterInfo]
//   - [IVMUWiredMemoryInfo.GetCounterNameForSite]
//   - [IVMUWiredMemoryInfo.GetTagNameForSite]
//   - [IVMUWiredMemoryInfo.ResetMachInfo]
//   - [IVMUWiredMemoryInfo.Sample]
//   - [IVMUWiredMemoryInfo.SampleRedacted]
//   - [IVMUWiredMemoryInfo.VmRegionInfo]
//   - [IVMUWiredMemoryInfo.ZoneInfo]
//   - [IVMUWiredMemoryInfo.InitWithZoneNamesNameCountZoneInfoZoneInfoCountWiredInfoWiredInfoCount]
type IVMUWiredMemoryInfo interface {
	objectivec.IObject

	// Topic: Methods

	CounterInfo() objectivec.IObject
	GetCounterNameForSite(site uint64) objectivec.IObject
	GetTagNameForSite(site uint64) objectivec.IObject
	ResetMachInfo()
	Sample() bool
	SampleRedacted() bool
	VmRegionInfo() objectivec.IObject
	ZoneInfo() objectivec.IObject
	InitWithZoneNamesNameCountZoneInfoZoneInfoCountWiredInfoWiredInfoCount(names *MachZoneName, count uint32, info *MachZoneInfoData, count2 uint32, info2 *MachMemoryInfo, count3 uint32) VMUWiredMemoryInfo
}

// Init initializes the instance.
func (v VMUWiredMemoryInfo) Init() VMUWiredMemoryInfo {
	rv := objc.SendIfResponds[VMUWiredMemoryInfo](v.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (v VMUWiredMemoryInfo) Autorelease() VMUWiredMemoryInfo {
	rv := objc.SendIfResponds[VMUWiredMemoryInfo](v.ID, objc.Sel("autorelease"))
	return rv
}

// NewVMUWiredMemoryInfo creates a new VMUWiredMemoryInfo instance.
func NewVMUWiredMemoryInfo() VMUWiredMemoryInfo {
	class := getVMUWiredMemoryInfoClass()
	rv := objc.SendIfResponds[VMUWiredMemoryInfo](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewVMUWiredMemoryInfoWithZoneNamesNameCountZoneInfoZoneInfoCountWiredInfoWiredInfoCount(names *MachZoneName, count uint32, info *MachZoneInfoData, count2 uint32, info2 *MachMemoryInfo, count3 uint32) VMUWiredMemoryInfo {
	instance := getVMUWiredMemoryInfoClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithZoneNames:nameCount:zoneInfo:zoneInfoCount:wiredInfo:wiredInfoCount:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUWiredMemoryInfo{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithZoneNames:nameCount:zoneInfo:zoneInfoCount:wiredInfo:wiredInfoCount:"), unsafe.Pointer(names), count, unsafe.Pointer(info), count2, unsafe.Pointer(info2), count3)
	return VMUWiredMemoryInfoFromID(rv)
}

func (v VMUWiredMemoryInfo) CounterInfo() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("counterInfo"))
	return objectivec.Object{ID: rv}
}
func (v VMUWiredMemoryInfo) GetCounterNameForSite(site uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("getCounterNameForSite:"), site)
	return objectivec.Object{ID: rv}
}
func (v VMUWiredMemoryInfo) GetTagNameForSite(site uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("getTagNameForSite:"), site)
	return objectivec.Object{ID: rv}
}
func (v VMUWiredMemoryInfo) ResetMachInfo() {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("resetMachInfo"))
}
func (v VMUWiredMemoryInfo) Sample() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("sample"))
	return rv
}
func (v VMUWiredMemoryInfo) SampleRedacted() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("sampleRedacted"))
	return rv
}
func (v VMUWiredMemoryInfo) VmRegionInfo() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("vmRegionInfo"))
	return objectivec.Object{ID: rv}
}
func (v VMUWiredMemoryInfo) ZoneInfo() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("zoneInfo"))
	return objectivec.Object{ID: rv}
}
func (v VMUWiredMemoryInfo) InitWithZoneNamesNameCountZoneInfoZoneInfoCountWiredInfoWiredInfoCount(names *MachZoneName, count uint32, info *MachZoneInfoData, count2 uint32, info2 *MachMemoryInfo, count3 uint32) VMUWiredMemoryInfo {
	rv := objc.SendIfResponds[VMUWiredMemoryInfo](v.ID, objc.Sel("initWithZoneNames:nameCount:zoneInfo:zoneInfoCount:wiredInfo:wiredInfoCount:"), unsafe.Pointer(names), count, unsafe.Pointer(info), count2, unsafe.Pointer(info2), count3)
	return rv
}
