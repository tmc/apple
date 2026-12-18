// Code generated from Apple documentation for symbolication. DO NOT EDIT.

package symbolication

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VMUCachedPointerFieldInfo] class.
var (
	_VMUCachedPointerFieldInfoClass     VMUCachedPointerFieldInfoClass
	_VMUCachedPointerFieldInfoClassOnce sync.Once
)

func getVMUCachedPointerFieldInfoClass() VMUCachedPointerFieldInfoClass {
	_VMUCachedPointerFieldInfoClassOnce.Do(func() {
		_VMUCachedPointerFieldInfoClass = VMUCachedPointerFieldInfoClass{class: objc.GetClass("VMUCachedPointerFieldInfo")}
	})
	return _VMUCachedPointerFieldInfoClass
}

// GetVMUCachedPointerFieldInfoClass returns the class object for VMUCachedPointerFieldInfo.
func GetVMUCachedPointerFieldInfoClass() VMUCachedPointerFieldInfoClass {
	return getVMUCachedPointerFieldInfoClass()
}

type VMUCachedPointerFieldInfoClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (vc VMUCachedPointerFieldInfoClass) Class() objc.Class {
	return vc.class
}

// Alloc allocates memory for a new instance of the class.
func (vc VMUCachedPointerFieldInfoClass) Alloc() VMUCachedPointerFieldInfo {
	rv := objc.SendIfResponds[VMUCachedPointerFieldInfo](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [VMUCachedPointerFieldInfo.InitWithRootFieldLeafFieldLeafOffsetInRootField]
type VMUCachedPointerFieldInfo struct {
	objectivec.Object
}

// VMUCachedPointerFieldInfoFromID constructs a [VMUCachedPointerFieldInfo] from an objc.ID.
func VMUCachedPointerFieldInfoFromID(id objc.ID) VMUCachedPointerFieldInfo {
	return VMUCachedPointerFieldInfo{objectivec.Object{ID: id}}
}

// Ensure VMUCachedPointerFieldInfo implements IVMUCachedPointerFieldInfo.
var _ IVMUCachedPointerFieldInfo = VMUCachedPointerFieldInfo{}

// An interface definition for the [VMUCachedPointerFieldInfo] class.
//
// # Methods
//
//   - [IVMUCachedPointerFieldInfo.InitWithRootFieldLeafFieldLeafOffsetInRootField]
type IVMUCachedPointerFieldInfo interface {
	objectivec.IObject

	// Topic: Methods

	InitWithRootFieldLeafFieldLeafOffsetInRootField(field objectivec.IObject, field2 objectivec.IObject, field3 uint32) VMUCachedPointerFieldInfo
}

// Init initializes the instance.
func (v VMUCachedPointerFieldInfo) Init() VMUCachedPointerFieldInfo {
	rv := objc.SendIfResponds[VMUCachedPointerFieldInfo](v.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (v VMUCachedPointerFieldInfo) Autorelease() VMUCachedPointerFieldInfo {
	rv := objc.SendIfResponds[VMUCachedPointerFieldInfo](v.ID, objc.Sel("autorelease"))
	return rv
}

// NewVMUCachedPointerFieldInfo creates a new VMUCachedPointerFieldInfo instance.
func NewVMUCachedPointerFieldInfo() VMUCachedPointerFieldInfo {
	class := getVMUCachedPointerFieldInfoClass()
	rv := objc.SendIfResponds[VMUCachedPointerFieldInfo](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewVMUCachedPointerFieldInfoWithRootFieldLeafFieldLeafOffsetInRootField(field objectivec.IObject, field2 objectivec.IObject, field3 uint32) VMUCachedPointerFieldInfo {
	instance := getVMUCachedPointerFieldInfoClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithRootField:leafField:leafOffsetInRootField:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUCachedPointerFieldInfo{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithRootField:leafField:leafOffsetInRootField:"), field, field2, field3)
	return VMUCachedPointerFieldInfoFromID(rv)
}

func (v VMUCachedPointerFieldInfo) InitWithRootFieldLeafFieldLeafOffsetInRootField(field objectivec.IObject, field2 objectivec.IObject, field3 uint32) VMUCachedPointerFieldInfo {
	rv := objc.SendIfResponds[VMUCachedPointerFieldInfo](v.ID, objc.Sel("initWithRootField:leafField:leafOffsetInRootField:"), field, field2, field3)
	return rv
}
