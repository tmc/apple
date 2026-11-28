// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [CocoaOverlayRecord] class.
var (
	_CocoaOverlayRecordClass     CocoaOverlayRecordClass
	_CocoaOverlayRecordClassOnce sync.Once
)

func getCocoaOverlayRecordClass() CocoaOverlayRecordClass {
	_CocoaOverlayRecordClassOnce.Do(func() {
		_CocoaOverlayRecordClass = CocoaOverlayRecordClass{class: objc.GetClass("_TtCC7Ganache23GanacheInteractivityMap18CocoaOverlayRecord")}
	})
	return _CocoaOverlayRecordClass
}

// GetCocoaOverlayRecordClass returns the class object for _TtCC7Ganache23GanacheInteractivityMap18CocoaOverlayRecord.
func GetCocoaOverlayRecordClass() CocoaOverlayRecordClass {
	return getCocoaOverlayRecordClass()
}

type CocoaOverlayRecordClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc CocoaOverlayRecordClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc CocoaOverlayRecordClass) Alloc() CocoaOverlayRecord {
	rv := objc.SendIfResponds[CocoaOverlayRecord](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

type CocoaOverlayRecord struct {
	objectivec.Object
}

// CocoaOverlayRecordFromID constructs a [CocoaOverlayRecord] from an objc.ID.
func CocoaOverlayRecordFromID(id objc.ID) CocoaOverlayRecord {
	return CocoaOverlayRecord{objectivec.Object{ID: id}}
}

// Ensure CocoaOverlayRecord implements ICocoaOverlayRecord.
var _ ICocoaOverlayRecord = CocoaOverlayRecord{}

// An interface definition for the [CocoaOverlayRecord] class.
type ICocoaOverlayRecord interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (c CocoaOverlayRecord) Autorelease() CocoaOverlayRecord {
	rv := objc.SendIfResponds[CocoaOverlayRecord](c.ID, objc.Sel("autorelease"))
	return rv
}
