// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTSysmonProcessRecord] class.
var (
	_DTSysmonProcessRecordClass     DTSysmonProcessRecordClass
	_DTSysmonProcessRecordClassOnce sync.Once
)

func getDTSysmonProcessRecordClass() DTSysmonProcessRecordClass {
	_DTSysmonProcessRecordClassOnce.Do(func() {
		_DTSysmonProcessRecordClass = DTSysmonProcessRecordClass{class: objc.GetClass("DTSysmonProcessRecord")}
	})
	return _DTSysmonProcessRecordClass
}

// GetDTSysmonProcessRecordClass returns the class object for DTSysmonProcessRecord.
func GetDTSysmonProcessRecordClass() DTSysmonProcessRecordClass {
	return getDTSysmonProcessRecordClass()
}

type DTSysmonProcessRecordClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTSysmonProcessRecordClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTSysmonProcessRecordClass) Alloc() DTSysmonProcessRecord {
	rv := objc.SendIfResponds[DTSysmonProcessRecord](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DTSysmonProcessRecord.Attributes]
//   - [DTSysmonProcessRecord.SetAttributes]
//   - [DTSysmonProcessRecord.Pid]
//   - [DTSysmonProcessRecord.SetPid]
type DTSysmonProcessRecord struct {
	objectivec.Object
}

// DTSysmonProcessRecordFromID constructs a [DTSysmonProcessRecord] from an objc.ID.
func DTSysmonProcessRecordFromID(id objc.ID) DTSysmonProcessRecord {
	return DTSysmonProcessRecord{objectivec.Object{ID: id}}
}

// Ensure DTSysmonProcessRecord implements IDTSysmonProcessRecord.
var _ IDTSysmonProcessRecord = DTSysmonProcessRecord{}

// An interface definition for the [DTSysmonProcessRecord] class.
//
// # Methods
//
//   - [IDTSysmonProcessRecord.Attributes]
//   - [IDTSysmonProcessRecord.SetAttributes]
//   - [IDTSysmonProcessRecord.Pid]
//   - [IDTSysmonProcessRecord.SetPid]
type IDTSysmonProcessRecord interface {
	objectivec.IObject

	// Topic: Methods

	Attributes() foundation.INSArray
	SetAttributes(value foundation.INSArray)
	Pid() int32
	SetPid(value int32)
}

// Init initializes the instance.
func (d DTSysmonProcessRecord) Init() DTSysmonProcessRecord {
	rv := objc.SendIfResponds[DTSysmonProcessRecord](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTSysmonProcessRecord) Autorelease() DTSysmonProcessRecord {
	rv := objc.SendIfResponds[DTSysmonProcessRecord](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTSysmonProcessRecord creates a new DTSysmonProcessRecord instance.
func NewDTSysmonProcessRecord() DTSysmonProcessRecord {
	class := getDTSysmonProcessRecordClass()
	rv := objc.SendIfResponds[DTSysmonProcessRecord](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (d DTSysmonProcessRecord) Attributes() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("attributes"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (d DTSysmonProcessRecord) SetAttributes(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setAttributes:"), value)
}
func (d DTSysmonProcessRecord) Pid() int32 {
	rv := objc.SendIfResponds[int32](d.ID, objc.Sel("pid"))
	return rv
}
func (d DTSysmonProcessRecord) SetPid(value int32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setPid:"), value)
}
