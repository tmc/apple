// Code generated from Apple documentation for ktrace. DO NOT EDIT.

package ktrace

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [KtraceRecordInfo] class.
var (
	_KtraceRecordInfoClass     KtraceRecordInfoClass
	_KtraceRecordInfoClassOnce sync.Once
)

func getKtraceRecordInfoClass() KtraceRecordInfoClass {
	_KtraceRecordInfoClassOnce.Do(func() {
		_KtraceRecordInfoClass = KtraceRecordInfoClass{class: objc.GetClass("ktrace.RecordInfo")}
	})
	return _KtraceRecordInfoClass
}

// GetKtraceRecordInfoClass returns the class object for ktrace.RecordInfo.
func GetKtraceRecordInfoClass() KtraceRecordInfoClass {
	return getKtraceRecordInfoClass()
}

type KtraceRecordInfoClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (kc KtraceRecordInfoClass) Class() objc.Class {
	return kc.class
}

// Alloc allocates memory for a new instance of the class.
func (kc KtraceRecordInfoClass) Alloc() KtraceRecordInfo {
	rv := objc.SendIfResponds[KtraceRecordInfo](objc.ID(kc.class), objc.Sel("alloc"))
	return rv
}

type KtraceRecordInfo struct {
	objectivec.Object
}

// KtraceRecordInfoFromID constructs a [KtraceRecordInfo] from an objc.ID.
func KtraceRecordInfoFromID(id objc.ID) KtraceRecordInfo {
	return KtraceRecordInfo{objectivec.Object{ID: id}}
}

// Ensure KtraceRecordInfo implements IKtraceRecordInfo.
var _ IKtraceRecordInfo = KtraceRecordInfo{}

// An interface definition for the [KtraceRecordInfo] class.
type IKtraceRecordInfo interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (k KtraceRecordInfo) Autorelease() KtraceRecordInfo {
	rv := objc.SendIfResponds[KtraceRecordInfo](k.ID, objc.Sel("autorelease"))
	return rv
}
