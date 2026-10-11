// Code generated from Apple documentation for symbolication. DO NOT EDIT.

package symbolication

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VMUObjectLabelHandlerInfo] class.
var (
	_VMUObjectLabelHandlerInfoClass     VMUObjectLabelHandlerInfoClass
	_VMUObjectLabelHandlerInfoClassOnce sync.Once
)

func getVMUObjectLabelHandlerInfoClass() VMUObjectLabelHandlerInfoClass {
	_VMUObjectLabelHandlerInfoClassOnce.Do(func() {
		_VMUObjectLabelHandlerInfoClass = VMUObjectLabelHandlerInfoClass{class: objc.GetClass("VMUObjectLabelHandlerInfo")}
	})
	return _VMUObjectLabelHandlerInfoClass
}

// GetVMUObjectLabelHandlerInfoClass returns the class object for VMUObjectLabelHandlerInfo.
func GetVMUObjectLabelHandlerInfoClass() VMUObjectLabelHandlerInfoClass {
	return getVMUObjectLabelHandlerInfoClass()
}

type VMUObjectLabelHandlerInfoClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (vc VMUObjectLabelHandlerInfoClass) Class() objc.Class {
	return vc.class
}

// Alloc allocates memory for a new instance of the class.
func (vc VMUObjectLabelHandlerInfoClass) Alloc() VMUObjectLabelHandlerInfo {
	rv := objc.SendIfResponds[VMUObjectLabelHandlerInfo](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

type VMUObjectLabelHandlerInfo struct {
	objectivec.Object
}

// VMUObjectLabelHandlerInfoFromID constructs a [VMUObjectLabelHandlerInfo] from an objc.ID.
func VMUObjectLabelHandlerInfoFromID(id objc.ID) VMUObjectLabelHandlerInfo {
	return VMUObjectLabelHandlerInfo{objectivec.Object{ID: id}}
}

// Ensure VMUObjectLabelHandlerInfo implements IVMUObjectLabelHandlerInfo.
var _ IVMUObjectLabelHandlerInfo = VMUObjectLabelHandlerInfo{}

// An interface definition for the [VMUObjectLabelHandlerInfo] class.
type IVMUObjectLabelHandlerInfo interface {
	objectivec.IObject
}

// Init initializes the instance.
func (v VMUObjectLabelHandlerInfo) Init() VMUObjectLabelHandlerInfo {
	rv := objc.SendIfResponds[VMUObjectLabelHandlerInfo](v.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (v VMUObjectLabelHandlerInfo) Autorelease() VMUObjectLabelHandlerInfo {
	rv := objc.SendIfResponds[VMUObjectLabelHandlerInfo](v.ID, objc.Sel("autorelease"))
	return rv
}

// NewVMUObjectLabelHandlerInfo creates a new VMUObjectLabelHandlerInfo instance.
func NewVMUObjectLabelHandlerInfo() VMUObjectLabelHandlerInfo {
	class := getVMUObjectLabelHandlerInfoClass()
	rv := objc.SendIfResponds[VMUObjectLabelHandlerInfo](objc.ID(class.class), objc.Sel("new"))
	return rv
}
