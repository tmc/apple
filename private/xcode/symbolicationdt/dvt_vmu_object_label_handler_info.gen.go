// Code generated from Apple documentation for symbolicationdt. DO NOT EDIT.

package symbolicationdt

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DvtVMUObjectLabelHandlerInfo] class.
var (
	_DvtVMUObjectLabelHandlerInfoClass     DvtVMUObjectLabelHandlerInfoClass
	_DvtVMUObjectLabelHandlerInfoClassOnce sync.Once
)

func getDvtVMUObjectLabelHandlerInfoClass() DvtVMUObjectLabelHandlerInfoClass {
	_DvtVMUObjectLabelHandlerInfoClassOnce.Do(func() {
		_DvtVMUObjectLabelHandlerInfoClass = DvtVMUObjectLabelHandlerInfoClass{class: objc.GetClass("DVT_VMUObjectLabelHandlerInfo")}
	})
	return _DvtVMUObjectLabelHandlerInfoClass
}

// GetDvtVMUObjectLabelHandlerInfoClass returns the class object for DVT_VMUObjectLabelHandlerInfo.
func GetDvtVMUObjectLabelHandlerInfoClass() DvtVMUObjectLabelHandlerInfoClass {
	return getDvtVMUObjectLabelHandlerInfoClass()
}

type DvtVMUObjectLabelHandlerInfoClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DvtVMUObjectLabelHandlerInfoClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DvtVMUObjectLabelHandlerInfoClass) Alloc() DvtVMUObjectLabelHandlerInfo {
	rv := objc.SendIfResponds[DvtVMUObjectLabelHandlerInfo](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

type DvtVMUObjectLabelHandlerInfo struct {
	objectivec.Object
}

// DvtVMUObjectLabelHandlerInfoFromID constructs a [DvtVMUObjectLabelHandlerInfo] from an objc.ID.
func DvtVMUObjectLabelHandlerInfoFromID(id objc.ID) DvtVMUObjectLabelHandlerInfo {
	return DvtVMUObjectLabelHandlerInfo{objectivec.Object{ID: id}}
}

// DVT_VMUObjectLabelHandlerInfoFromID is an alias for [DvtVMUObjectLabelHandlerInfoFromID] for cross-framework compatibility.
func DVT_VMUObjectLabelHandlerInfoFromID(id objc.ID) DvtVMUObjectLabelHandlerInfo {
	return DvtVMUObjectLabelHandlerInfoFromID(id)
}

// Ensure DvtVMUObjectLabelHandlerInfo implements IDvtVMUObjectLabelHandlerInfo.
var _ IDvtVMUObjectLabelHandlerInfo = DvtVMUObjectLabelHandlerInfo{}

// An interface definition for the [DvtVMUObjectLabelHandlerInfo] class.
type IDvtVMUObjectLabelHandlerInfo interface {
	objectivec.IObject
}

// Init initializes the instance.
func (d DvtVMUObjectLabelHandlerInfo) Init() DvtVMUObjectLabelHandlerInfo {
	rv := objc.SendIfResponds[DvtVMUObjectLabelHandlerInfo](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DvtVMUObjectLabelHandlerInfo) Autorelease() DvtVMUObjectLabelHandlerInfo {
	rv := objc.SendIfResponds[DvtVMUObjectLabelHandlerInfo](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDvtVMUObjectLabelHandlerInfo creates a new DvtVMUObjectLabelHandlerInfo instance.
func NewDvtVMUObjectLabelHandlerInfo() DvtVMUObjectLabelHandlerInfo {
	class := getDvtVMUObjectLabelHandlerInfoClass()
	rv := objc.SendIfResponds[DvtVMUObjectLabelHandlerInfo](objc.ID(class.class), objc.Sel("new"))
	return rv
}
