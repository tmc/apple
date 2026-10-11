// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTSysmonSystemRecord] class.
var (
	_DTSysmonSystemRecordClass     DTSysmonSystemRecordClass
	_DTSysmonSystemRecordClassOnce sync.Once
)

func getDTSysmonSystemRecordClass() DTSysmonSystemRecordClass {
	_DTSysmonSystemRecordClassOnce.Do(func() {
		_DTSysmonSystemRecordClass = DTSysmonSystemRecordClass{class: objc.GetClass("DTSysmonSystemRecord")}
	})
	return _DTSysmonSystemRecordClass
}

// GetDTSysmonSystemRecordClass returns the class object for DTSysmonSystemRecord.
func GetDTSysmonSystemRecordClass() DTSysmonSystemRecordClass {
	return getDTSysmonSystemRecordClass()
}

type DTSysmonSystemRecordClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTSysmonSystemRecordClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTSysmonSystemRecordClass) Alloc() DTSysmonSystemRecord {
	rv := objc.SendIfResponds[DTSysmonSystemRecord](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DTSysmonSystemRecord.Attributes]
//   - [DTSysmonSystemRecord.SetAttributes]
type DTSysmonSystemRecord struct {
	objectivec.Object
}

// DTSysmonSystemRecordFromID constructs a [DTSysmonSystemRecord] from an objc.ID.
func DTSysmonSystemRecordFromID(id objc.ID) DTSysmonSystemRecord {
	return DTSysmonSystemRecord{objectivec.Object{ID: id}}
}

// Ensure DTSysmonSystemRecord implements IDTSysmonSystemRecord.
var _ IDTSysmonSystemRecord = DTSysmonSystemRecord{}

// An interface definition for the [DTSysmonSystemRecord] class.
//
// # Methods
//
//   - [IDTSysmonSystemRecord.Attributes]
//   - [IDTSysmonSystemRecord.SetAttributes]
type IDTSysmonSystemRecord interface {
	objectivec.IObject

	// Topic: Methods

	Attributes() foundation.INSArray
	SetAttributes(value foundation.INSArray)
}

// Init initializes the instance.
func (d DTSysmonSystemRecord) Init() DTSysmonSystemRecord {
	rv := objc.SendIfResponds[DTSysmonSystemRecord](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTSysmonSystemRecord) Autorelease() DTSysmonSystemRecord {
	rv := objc.SendIfResponds[DTSysmonSystemRecord](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTSysmonSystemRecord creates a new DTSysmonSystemRecord instance.
func NewDTSysmonSystemRecord() DTSysmonSystemRecord {
	class := getDTSysmonSystemRecordClass()
	rv := objc.SendIfResponds[DTSysmonSystemRecord](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (d DTSysmonSystemRecord) Attributes() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("attributes"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (d DTSysmonSystemRecord) SetAttributes(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setAttributes:"), value)
}
