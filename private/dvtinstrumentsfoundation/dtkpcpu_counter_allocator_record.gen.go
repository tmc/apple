// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTKPCPUCounterAllocatorRecord] class.
var (
	_DTKPCPUCounterAllocatorRecordClass     DTKPCPUCounterAllocatorRecordClass
	_DTKPCPUCounterAllocatorRecordClassOnce sync.Once
)

func getDTKPCPUCounterAllocatorRecordClass() DTKPCPUCounterAllocatorRecordClass {
	_DTKPCPUCounterAllocatorRecordClassOnce.Do(func() {
		_DTKPCPUCounterAllocatorRecordClass = DTKPCPUCounterAllocatorRecordClass{class: objc.GetClass("DTKPCPUCounterAllocatorRecord")}
	})
	return _DTKPCPUCounterAllocatorRecordClass
}

// GetDTKPCPUCounterAllocatorRecordClass returns the class object for DTKPCPUCounterAllocatorRecord.
func GetDTKPCPUCounterAllocatorRecordClass() DTKPCPUCounterAllocatorRecordClass {
	return getDTKPCPUCounterAllocatorRecordClass()
}

type DTKPCPUCounterAllocatorRecordClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTKPCPUCounterAllocatorRecordClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTKPCPUCounterAllocatorRecordClass) Alloc() DTKPCPUCounterAllocatorRecord {
	rv := objc.SendIfResponds[DTKPCPUCounterAllocatorRecord](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DTKPCPUCounterAllocatorRecord.CounterName]
//   - [DTKPCPUCounterAllocatorRecord.SetCounterName]
//   - [DTKPCPUCounterAllocatorRecord.EventName]
//   - [DTKPCPUCounterAllocatorRecord.SetEventName]
//   - [DTKPCPUCounterAllocatorRecord.EventOrAliasName]
//   - [DTKPCPUCounterAllocatorRecord.SetEventOrAliasName]
//   - [DTKPCPUCounterAllocatorRecord.HwIdx]
//   - [DTKPCPUCounterAllocatorRecord.SetHwIdx]
//   - [DTKPCPUCounterAllocatorRecord.IsPMI]
//   - [DTKPCPUCounterAllocatorRecord.SetIsPMI]
//   - [DTKPCPUCounterAllocatorRecord.KpepEvent]
//   - [DTKPCPUCounterAllocatorRecord.SetKpepEvent]
//   - [DTKPCPUCounterAllocatorRecord.InitWithNameNameOrAliasCounterNameKpepEventIsPMIHwIdx]
type DTKPCPUCounterAllocatorRecord struct {
	objectivec.Object
}

// DTKPCPUCounterAllocatorRecordFromID constructs a [DTKPCPUCounterAllocatorRecord] from an objc.ID.
func DTKPCPUCounterAllocatorRecordFromID(id objc.ID) DTKPCPUCounterAllocatorRecord {
	return DTKPCPUCounterAllocatorRecord{objectivec.Object{ID: id}}
}

// Ensure DTKPCPUCounterAllocatorRecord implements IDTKPCPUCounterAllocatorRecord.
var _ IDTKPCPUCounterAllocatorRecord = DTKPCPUCounterAllocatorRecord{}

// An interface definition for the [DTKPCPUCounterAllocatorRecord] class.
//
// # Methods
//
//   - [IDTKPCPUCounterAllocatorRecord.CounterName]
//   - [IDTKPCPUCounterAllocatorRecord.SetCounterName]
//   - [IDTKPCPUCounterAllocatorRecord.EventName]
//   - [IDTKPCPUCounterAllocatorRecord.SetEventName]
//   - [IDTKPCPUCounterAllocatorRecord.EventOrAliasName]
//   - [IDTKPCPUCounterAllocatorRecord.SetEventOrAliasName]
//   - [IDTKPCPUCounterAllocatorRecord.HwIdx]
//   - [IDTKPCPUCounterAllocatorRecord.SetHwIdx]
//   - [IDTKPCPUCounterAllocatorRecord.IsPMI]
//   - [IDTKPCPUCounterAllocatorRecord.SetIsPMI]
//   - [IDTKPCPUCounterAllocatorRecord.KpepEvent]
//   - [IDTKPCPUCounterAllocatorRecord.SetKpepEvent]
//   - [IDTKPCPUCounterAllocatorRecord.InitWithNameNameOrAliasCounterNameKpepEventIsPMIHwIdx]
type IDTKPCPUCounterAllocatorRecord interface {
	objectivec.IObject

	// Topic: Methods

	CounterName() string
	SetCounterName(value string)
	EventName() string
	SetEventName(value string)
	EventOrAliasName() string
	SetEventOrAliasName(value string)
	HwIdx() uint64
	SetHwIdx(value uint64)
	IsPMI() bool
	SetIsPMI(value bool)
	KpepEvent() KpepEventRef
	SetKpepEvent(value KpepEventRef)
	InitWithNameNameOrAliasCounterNameKpepEventIsPMIHwIdx(name objectivec.IObject, alias objectivec.IObject, name2 objectivec.IObject, event KpepEventRef, pmi bool, idx uint64) DTKPCPUCounterAllocatorRecord
}

// Init initializes the instance.
func (d DTKPCPUCounterAllocatorRecord) Init() DTKPCPUCounterAllocatorRecord {
	rv := objc.SendIfResponds[DTKPCPUCounterAllocatorRecord](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTKPCPUCounterAllocatorRecord) Autorelease() DTKPCPUCounterAllocatorRecord {
	rv := objc.SendIfResponds[DTKPCPUCounterAllocatorRecord](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTKPCPUCounterAllocatorRecord creates a new DTKPCPUCounterAllocatorRecord instance.
func NewDTKPCPUCounterAllocatorRecord() DTKPCPUCounterAllocatorRecord {
	class := getDTKPCPUCounterAllocatorRecordClass()
	rv := objc.SendIfResponds[DTKPCPUCounterAllocatorRecord](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDTKPCPUCounterAllocatorRecordWithNameNameOrAliasCounterNameKpepEventIsPMIHwIdx(name objectivec.IObject, alias objectivec.IObject, name2 objectivec.IObject, event KpepEventRef, pmi bool, idx uint64) DTKPCPUCounterAllocatorRecord {
	instance := getDTKPCPUCounterAllocatorRecordClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithName:nameOrAlias:counterName:kpepEvent:isPMI:hwIdx:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DTKPCPUCounterAllocatorRecord{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithName:nameOrAlias:counterName:kpepEvent:isPMI:hwIdx:"), name, alias, name2, event, pmi, idx)
	return DTKPCPUCounterAllocatorRecordFromID(rv)
}

func (d DTKPCPUCounterAllocatorRecord) InitWithNameNameOrAliasCounterNameKpepEventIsPMIHwIdx(name objectivec.IObject, alias objectivec.IObject, name2 objectivec.IObject, event KpepEventRef, pmi bool, idx uint64) DTKPCPUCounterAllocatorRecord {
	rv := objc.SendIfResponds[DTKPCPUCounterAllocatorRecord](d.ID, objc.Sel("initWithName:nameOrAlias:counterName:kpepEvent:isPMI:hwIdx:"), name, alias, name2, event, pmi, idx)
	return rv
}

func (d DTKPCPUCounterAllocatorRecord) CounterName() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("counterName"))
	return foundation.NSStringFromID(rv).String()
}
func (d DTKPCPUCounterAllocatorRecord) SetCounterName(value string) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setCounterName:"), objc.String(value))
}
func (d DTKPCPUCounterAllocatorRecord) EventName() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("eventName"))
	return foundation.NSStringFromID(rv).String()
}
func (d DTKPCPUCounterAllocatorRecord) SetEventName(value string) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setEventName:"), objc.String(value))
}
func (d DTKPCPUCounterAllocatorRecord) EventOrAliasName() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("eventOrAliasName"))
	return foundation.NSStringFromID(rv).String()
}
func (d DTKPCPUCounterAllocatorRecord) SetEventOrAliasName(value string) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setEventOrAliasName:"), objc.String(value))
}
func (d DTKPCPUCounterAllocatorRecord) HwIdx() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("hwIdx"))
	return rv
}
func (d DTKPCPUCounterAllocatorRecord) SetHwIdx(value uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setHwIdx:"), value)
}
func (d DTKPCPUCounterAllocatorRecord) IsPMI() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isPMI"))
	return rv
}
func (d DTKPCPUCounterAllocatorRecord) SetIsPMI(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setIsPMI:"), value)
}
func (d DTKPCPUCounterAllocatorRecord) KpepEvent() KpepEventRef {
	rv := objc.SendIfResponds[KpepEventRef](d.ID, objc.Sel("kpepEvent"))
	return KpepEventRef(rv)
}
func (d DTKPCPUCounterAllocatorRecord) SetKpepEvent(value KpepEventRef) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setKpepEvent:"), value)
}
