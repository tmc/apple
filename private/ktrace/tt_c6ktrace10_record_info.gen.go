// Code generated from Apple documentation for ktrace. DO NOT EDIT.

package ktrace

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [RecordInfo] class.
var (
	_RecordInfoClass     RecordInfoClass
	_RecordInfoClassOnce sync.Once
)

func getRecordInfoClass() RecordInfoClass {
	_RecordInfoClassOnce.Do(func() {
		_RecordInfoClass = RecordInfoClass{class: objc.GetClass("_TtC6ktrace10RecordInfo")}
	})
	return _RecordInfoClass
}

// GetRecordInfoClass returns the class object for _TtC6ktrace10RecordInfo.
func GetRecordInfoClass() RecordInfoClass {
	return getRecordInfoClass()
}

type RecordInfoClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (rc RecordInfoClass) Class() objc.Class {
	return rc.class
}

// Alloc allocates memory for a new instance of the class.
func (rc RecordInfoClass) Alloc() RecordInfo {
	rv := objc.SendIfResponds[RecordInfo](objc.ID(rc.class), objc.Sel("alloc"))
	return rv
}

type RecordInfo struct {
	objectivec.Object
}

// RecordInfoFromID constructs a [RecordInfo] from an objc.ID.
func RecordInfoFromID(id objc.ID) RecordInfo {
	return RecordInfo{objectivec.Object{ID: id}}
}

// NOTE: RecordInfo struct embeds objectivec.Object (parent type unavailable) but
// IRecordInfo embeds the parent interface; skip compile-time assertion.

// An interface definition for the [RecordInfo] class.
type IRecordInfo interface {
	objectivec.IObject
}

// Init initializes the instance.
func (r RecordInfo) Init() RecordInfo {
	rv := objc.SendIfResponds[RecordInfo](r.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (r RecordInfo) Autorelease() RecordInfo {
	rv := objc.SendIfResponds[RecordInfo](r.ID, objc.Sel("autorelease"))
	return rv
}

// NewRecordInfo creates a new RecordInfo instance.
func NewRecordInfo() RecordInfo {
	class := getRecordInfoClass()
	rv := objc.SendIfResponds[RecordInfo](objc.ID(class.class), objc.Sel("new"))
	return rv
}
