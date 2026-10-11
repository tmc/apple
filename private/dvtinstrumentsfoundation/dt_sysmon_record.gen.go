// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTSysmonRecord] class.
var (
	_DTSysmonRecordClass     DTSysmonRecordClass
	_DTSysmonRecordClassOnce sync.Once
)

func getDTSysmonRecordClass() DTSysmonRecordClass {
	_DTSysmonRecordClassOnce.Do(func() {
		_DTSysmonRecordClass = DTSysmonRecordClass{class: objc.GetClass("DTSysmonRecord")}
	})
	return _DTSysmonRecordClass
}

// GetDTSysmonRecordClass returns the class object for DTSysmonRecord.
func GetDTSysmonRecordClass() DTSysmonRecordClass {
	return getDTSysmonRecordClass()
}

type DTSysmonRecordClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTSysmonRecordClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTSysmonRecordClass) Alloc() DTSysmonRecord {
	rv := objc.SendIfResponds[DTSysmonRecord](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DTSysmonRecord.ChangedProcesses]
//   - [DTSysmonRecord.SetChangedProcesses]
//   - [DTSysmonRecord.CoalitionAttributes]
//   - [DTSysmonRecord.SetCoalitionAttributes]
//   - [DTSysmonRecord.Coalitions]
//   - [DTSysmonRecord.SetCoalitions]
//   - [DTSysmonRecord.CpuUsage]
//   - [DTSysmonRecord.SetCpuUsage]
//   - [DTSysmonRecord.DeadCoalitions]
//   - [DTSysmonRecord.SetDeadCoalitions]
//   - [DTSysmonRecord.DeadProcesses]
//   - [DTSysmonRecord.SetDeadProcesses]
//   - [DTSysmonRecord.EndTimestamp]
//   - [DTSysmonRecord.SetEndTimestamp]
//   - [DTSysmonRecord.ProcessAttributes]
//   - [DTSysmonRecord.SetProcessAttributes]
//   - [DTSysmonRecord.RecordType]
//   - [DTSysmonRecord.SetRecordType]
//   - [DTSysmonRecord.StartTimestamp]
//   - [DTSysmonRecord.SetStartTimestamp]
//   - [DTSysmonRecord.System]
//   - [DTSysmonRecord.SetSystem]
//   - [DTSysmonRecord.SystemAttributes]
//   - [DTSysmonRecord.SetSystemAttributes]
type DTSysmonRecord struct {
	objectivec.Object
}

// DTSysmonRecordFromID constructs a [DTSysmonRecord] from an objc.ID.
func DTSysmonRecordFromID(id objc.ID) DTSysmonRecord {
	return DTSysmonRecord{objectivec.Object{ID: id}}
}

// Ensure DTSysmonRecord implements IDTSysmonRecord.
var _ IDTSysmonRecord = DTSysmonRecord{}

// An interface definition for the [DTSysmonRecord] class.
//
// # Methods
//
//   - [IDTSysmonRecord.ChangedProcesses]
//   - [IDTSysmonRecord.SetChangedProcesses]
//   - [IDTSysmonRecord.CoalitionAttributes]
//   - [IDTSysmonRecord.SetCoalitionAttributes]
//   - [IDTSysmonRecord.Coalitions]
//   - [IDTSysmonRecord.SetCoalitions]
//   - [IDTSysmonRecord.CpuUsage]
//   - [IDTSysmonRecord.SetCpuUsage]
//   - [IDTSysmonRecord.DeadCoalitions]
//   - [IDTSysmonRecord.SetDeadCoalitions]
//   - [IDTSysmonRecord.DeadProcesses]
//   - [IDTSysmonRecord.SetDeadProcesses]
//   - [IDTSysmonRecord.EndTimestamp]
//   - [IDTSysmonRecord.SetEndTimestamp]
//   - [IDTSysmonRecord.ProcessAttributes]
//   - [IDTSysmonRecord.SetProcessAttributes]
//   - [IDTSysmonRecord.RecordType]
//   - [IDTSysmonRecord.SetRecordType]
//   - [IDTSysmonRecord.StartTimestamp]
//   - [IDTSysmonRecord.SetStartTimestamp]
//   - [IDTSysmonRecord.System]
//   - [IDTSysmonRecord.SetSystem]
//   - [IDTSysmonRecord.SystemAttributes]
//   - [IDTSysmonRecord.SetSystemAttributes]
type IDTSysmonRecord interface {
	objectivec.IObject

	// Topic: Methods

	ChangedProcesses() foundation.INSArray
	SetChangedProcesses(value foundation.INSArray)
	CoalitionAttributes() foundation.INSArray
	SetCoalitionAttributes(value foundation.INSArray)
	Coalitions() foundation.INSArray
	SetCoalitions(value foundation.INSArray)
	CpuUsage() IDTSysmonCPUUsageRecord
	SetCpuUsage(value IDTSysmonCPUUsageRecord)
	DeadCoalitions() foundation.INSArray
	SetDeadCoalitions(value foundation.INSArray)
	DeadProcesses() foundation.INSArray
	SetDeadProcesses(value foundation.INSArray)
	EndTimestamp() uint64
	SetEndTimestamp(value uint64)
	ProcessAttributes() foundation.INSArray
	SetProcessAttributes(value foundation.INSArray)
	RecordType() uint32
	SetRecordType(value uint32)
	StartTimestamp() uint64
	SetStartTimestamp(value uint64)
	System() IDTSysmonSystemRecord
	SetSystem(value IDTSysmonSystemRecord)
	SystemAttributes() foundation.INSArray
	SetSystemAttributes(value foundation.INSArray)
}

// Init initializes the instance.
func (d DTSysmonRecord) Init() DTSysmonRecord {
	rv := objc.SendIfResponds[DTSysmonRecord](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTSysmonRecord) Autorelease() DTSysmonRecord {
	rv := objc.SendIfResponds[DTSysmonRecord](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTSysmonRecord creates a new DTSysmonRecord instance.
func NewDTSysmonRecord() DTSysmonRecord {
	class := getDTSysmonRecordClass()
	rv := objc.SendIfResponds[DTSysmonRecord](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (d DTSysmonRecord) ChangedProcesses() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("changedProcesses"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (d DTSysmonRecord) SetChangedProcesses(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setChangedProcesses:"), value)
}
func (d DTSysmonRecord) CoalitionAttributes() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("coalitionAttributes"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (d DTSysmonRecord) SetCoalitionAttributes(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setCoalitionAttributes:"), value)
}
func (d DTSysmonRecord) Coalitions() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("coalitions"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (d DTSysmonRecord) SetCoalitions(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setCoalitions:"), value)
}
func (d DTSysmonRecord) CpuUsage() IDTSysmonCPUUsageRecord {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("cpuUsage"))
	return DTSysmonCPUUsageRecordFromID(objc.ID(rv))
}
func (d DTSysmonRecord) SetCpuUsage(value IDTSysmonCPUUsageRecord) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setCpuUsage:"), value)
}
func (d DTSysmonRecord) DeadCoalitions() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("deadCoalitions"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (d DTSysmonRecord) SetDeadCoalitions(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setDeadCoalitions:"), value)
}
func (d DTSysmonRecord) DeadProcesses() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("deadProcesses"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (d DTSysmonRecord) SetDeadProcesses(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setDeadProcesses:"), value)
}
func (d DTSysmonRecord) EndTimestamp() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("endTimestamp"))
	return rv
}
func (d DTSysmonRecord) SetEndTimestamp(value uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setEndTimestamp:"), value)
}
func (d DTSysmonRecord) ProcessAttributes() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("processAttributes"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (d DTSysmonRecord) SetProcessAttributes(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setProcessAttributes:"), value)
}
func (d DTSysmonRecord) RecordType() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("recordType"))
	return rv
}
func (d DTSysmonRecord) SetRecordType(value uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setRecordType:"), value)
}
func (d DTSysmonRecord) StartTimestamp() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("startTimestamp"))
	return rv
}
func (d DTSysmonRecord) SetStartTimestamp(value uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setStartTimestamp:"), value)
}
func (d DTSysmonRecord) System() IDTSysmonSystemRecord {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("system"))
	return DTSysmonSystemRecordFromID(objc.ID(rv))
}
func (d DTSysmonRecord) SetSystem(value IDTSysmonSystemRecord) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setSystem:"), value)
}
func (d DTSysmonRecord) SystemAttributes() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("systemAttributes"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (d DTSysmonRecord) SetSystemAttributes(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setSystemAttributes:"), value)
}
