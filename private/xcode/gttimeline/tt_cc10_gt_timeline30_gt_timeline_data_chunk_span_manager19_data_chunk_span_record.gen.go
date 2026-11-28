// Code generated from Apple documentation for gttimeline. DO NOT EDIT.

package gttimeline

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DataChunkSpanRecord] class.
var (
	_DataChunkSpanRecordClass     DataChunkSpanRecordClass
	_DataChunkSpanRecordClassOnce sync.Once
)

func getDataChunkSpanRecordClass() DataChunkSpanRecordClass {
	_DataChunkSpanRecordClassOnce.Do(func() {
		_DataChunkSpanRecordClass = DataChunkSpanRecordClass{class: objc.GetClass("_TtCC10GTTimeline30GTTimelineDataChunkSpanManager19DataChunkSpanRecord")}
	})
	return _DataChunkSpanRecordClass
}

// GetDataChunkSpanRecordClass returns the class object for _TtCC10GTTimeline30GTTimelineDataChunkSpanManager19DataChunkSpanRecord.
func GetDataChunkSpanRecordClass() DataChunkSpanRecordClass {
	return getDataChunkSpanRecordClass()
}

type DataChunkSpanRecordClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DataChunkSpanRecordClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DataChunkSpanRecordClass) Alloc() DataChunkSpanRecord {
	rv := objc.SendIfResponds[DataChunkSpanRecord](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

type DataChunkSpanRecord struct {
	objectivec.Object
}

// DataChunkSpanRecordFromID constructs a [DataChunkSpanRecord] from an objc.ID.
func DataChunkSpanRecordFromID(id objc.ID) DataChunkSpanRecord {
	return DataChunkSpanRecord{objectivec.Object{ID: id}}
}

// Ensure DataChunkSpanRecord implements IDataChunkSpanRecord.
var _ IDataChunkSpanRecord = DataChunkSpanRecord{}

// An interface definition for the [DataChunkSpanRecord] class.
type IDataChunkSpanRecord interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DataChunkSpanRecord) Autorelease() DataChunkSpanRecord {
	rv := objc.SendIfResponds[DataChunkSpanRecord](d.ID, objc.Sel("autorelease"))
	return rv
}
