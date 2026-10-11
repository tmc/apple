// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTSysmonCPUUsageRecord] class.
var (
	_DTSysmonCPUUsageRecordClass     DTSysmonCPUUsageRecordClass
	_DTSysmonCPUUsageRecordClassOnce sync.Once
)

func getDTSysmonCPUUsageRecordClass() DTSysmonCPUUsageRecordClass {
	_DTSysmonCPUUsageRecordClassOnce.Do(func() {
		_DTSysmonCPUUsageRecordClass = DTSysmonCPUUsageRecordClass{class: objc.GetClass("DTSysmonCPUUsageRecord")}
	})
	return _DTSysmonCPUUsageRecordClass
}

// GetDTSysmonCPUUsageRecordClass returns the class object for DTSysmonCPUUsageRecord.
func GetDTSysmonCPUUsageRecordClass() DTSysmonCPUUsageRecordClass {
	return getDTSysmonCPUUsageRecordClass()
}

type DTSysmonCPUUsageRecordClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTSysmonCPUUsageRecordClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTSysmonCPUUsageRecordClass) Alloc() DTSysmonCPUUsageRecord {
	rv := objc.SendIfResponds[DTSysmonCPUUsageRecord](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DTSysmonCPUUsageRecord.AverageCPUUsage]
//   - [DTSysmonCPUUsageRecord.SetAverageCPUUsage]
//   - [DTSysmonCPUUsageRecord.CpuCount]
//   - [DTSysmonCPUUsageRecord.SetCpuCount]
//   - [DTSysmonCPUUsageRecord.EnabledCPUs]
//   - [DTSysmonCPUUsageRecord.SetEnabledCPUs]
//   - [DTSysmonCPUUsageRecord.PerCPUUsage]
//   - [DTSysmonCPUUsageRecord.SetPerCPUUsage]
type DTSysmonCPUUsageRecord struct {
	objectivec.Object
}

// DTSysmonCPUUsageRecordFromID constructs a [DTSysmonCPUUsageRecord] from an objc.ID.
func DTSysmonCPUUsageRecordFromID(id objc.ID) DTSysmonCPUUsageRecord {
	return DTSysmonCPUUsageRecord{objectivec.Object{ID: id}}
}

// Ensure DTSysmonCPUUsageRecord implements IDTSysmonCPUUsageRecord.
var _ IDTSysmonCPUUsageRecord = DTSysmonCPUUsageRecord{}

// An interface definition for the [DTSysmonCPUUsageRecord] class.
//
// # Methods
//
//   - [IDTSysmonCPUUsageRecord.AverageCPUUsage]
//   - [IDTSysmonCPUUsageRecord.SetAverageCPUUsage]
//   - [IDTSysmonCPUUsageRecord.CpuCount]
//   - [IDTSysmonCPUUsageRecord.SetCpuCount]
//   - [IDTSysmonCPUUsageRecord.EnabledCPUs]
//   - [IDTSysmonCPUUsageRecord.SetEnabledCPUs]
//   - [IDTSysmonCPUUsageRecord.PerCPUUsage]
//   - [IDTSysmonCPUUsageRecord.SetPerCPUUsage]
type IDTSysmonCPUUsageRecord interface {
	objectivec.IObject

	// Topic: Methods

	AverageCPUUsage() IDTSysmonCPUUsageEntry
	SetAverageCPUUsage(value IDTSysmonCPUUsageEntry)
	CpuCount() uint32
	SetCpuCount(value uint32)
	EnabledCPUs() uint32
	SetEnabledCPUs(value uint32)
	PerCPUUsage() foundation.INSArray
	SetPerCPUUsage(value foundation.INSArray)
}

// Init initializes the instance.
func (d DTSysmonCPUUsageRecord) Init() DTSysmonCPUUsageRecord {
	rv := objc.SendIfResponds[DTSysmonCPUUsageRecord](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTSysmonCPUUsageRecord) Autorelease() DTSysmonCPUUsageRecord {
	rv := objc.SendIfResponds[DTSysmonCPUUsageRecord](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTSysmonCPUUsageRecord creates a new DTSysmonCPUUsageRecord instance.
func NewDTSysmonCPUUsageRecord() DTSysmonCPUUsageRecord {
	class := getDTSysmonCPUUsageRecordClass()
	rv := objc.SendIfResponds[DTSysmonCPUUsageRecord](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (d DTSysmonCPUUsageRecord) AverageCPUUsage() IDTSysmonCPUUsageEntry {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("averageCPUUsage"))
	return DTSysmonCPUUsageEntryFromID(objc.ID(rv))
}
func (d DTSysmonCPUUsageRecord) SetAverageCPUUsage(value IDTSysmonCPUUsageEntry) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setAverageCPUUsage:"), value)
}
func (d DTSysmonCPUUsageRecord) CpuCount() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("cpuCount"))
	return rv
}
func (d DTSysmonCPUUsageRecord) SetCpuCount(value uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setCpuCount:"), value)
}
func (d DTSysmonCPUUsageRecord) EnabledCPUs() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("enabledCPUs"))
	return rv
}
func (d DTSysmonCPUUsageRecord) SetEnabledCPUs(value uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setEnabledCPUs:"), value)
}
func (d DTSysmonCPUUsageRecord) PerCPUUsage() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("perCPUUsage"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (d DTSysmonCPUUsageRecord) SetPerCPUUsage(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setPerCPUUsage:"), value)
}
