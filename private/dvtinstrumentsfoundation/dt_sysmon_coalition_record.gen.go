// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTSysmonCoalitionRecord] class.
var (
	_DTSysmonCoalitionRecordClass     DTSysmonCoalitionRecordClass
	_DTSysmonCoalitionRecordClassOnce sync.Once
)

func getDTSysmonCoalitionRecordClass() DTSysmonCoalitionRecordClass {
	_DTSysmonCoalitionRecordClassOnce.Do(func() {
		_DTSysmonCoalitionRecordClass = DTSysmonCoalitionRecordClass{class: objc.GetClass("DTSysmonCoalitionRecord")}
	})
	return _DTSysmonCoalitionRecordClass
}

// GetDTSysmonCoalitionRecordClass returns the class object for DTSysmonCoalitionRecord.
func GetDTSysmonCoalitionRecordClass() DTSysmonCoalitionRecordClass {
	return getDTSysmonCoalitionRecordClass()
}

type DTSysmonCoalitionRecordClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTSysmonCoalitionRecordClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTSysmonCoalitionRecordClass) Alloc() DTSysmonCoalitionRecord {
	rv := objc.SendIfResponds[DTSysmonCoalitionRecord](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DTSysmonCoalitionRecord.Attributes]
//   - [DTSysmonCoalitionRecord.SetAttributes]
//   - [DTSysmonCoalitionRecord.Cid]
//   - [DTSysmonCoalitionRecord.SetCid]
type DTSysmonCoalitionRecord struct {
	objectivec.Object
}

// DTSysmonCoalitionRecordFromID constructs a [DTSysmonCoalitionRecord] from an objc.ID.
func DTSysmonCoalitionRecordFromID(id objc.ID) DTSysmonCoalitionRecord {
	return DTSysmonCoalitionRecord{objectivec.Object{ID: id}}
}

// Ensure DTSysmonCoalitionRecord implements IDTSysmonCoalitionRecord.
var _ IDTSysmonCoalitionRecord = DTSysmonCoalitionRecord{}

// An interface definition for the [DTSysmonCoalitionRecord] class.
//
// # Methods
//
//   - [IDTSysmonCoalitionRecord.Attributes]
//   - [IDTSysmonCoalitionRecord.SetAttributes]
//   - [IDTSysmonCoalitionRecord.Cid]
//   - [IDTSysmonCoalitionRecord.SetCid]
type IDTSysmonCoalitionRecord interface {
	objectivec.IObject

	// Topic: Methods

	Attributes() foundation.INSArray
	SetAttributes(value foundation.INSArray)
	Cid() uint64
	SetCid(value uint64)
}

// Init initializes the instance.
func (d DTSysmonCoalitionRecord) Init() DTSysmonCoalitionRecord {
	rv := objc.SendIfResponds[DTSysmonCoalitionRecord](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTSysmonCoalitionRecord) Autorelease() DTSysmonCoalitionRecord {
	rv := objc.SendIfResponds[DTSysmonCoalitionRecord](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTSysmonCoalitionRecord creates a new DTSysmonCoalitionRecord instance.
func NewDTSysmonCoalitionRecord() DTSysmonCoalitionRecord {
	class := getDTSysmonCoalitionRecordClass()
	rv := objc.SendIfResponds[DTSysmonCoalitionRecord](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (d DTSysmonCoalitionRecord) Attributes() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("attributes"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (d DTSysmonCoalitionRecord) SetAttributes(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setAttributes:"), value)
}
func (d DTSysmonCoalitionRecord) Cid() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("cid"))
	return rv
}
func (d DTSysmonCoalitionRecord) SetCid(value uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setCid:"), value)
}
