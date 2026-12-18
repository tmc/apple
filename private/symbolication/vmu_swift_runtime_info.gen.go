// Code generated from Apple documentation for symbolication. DO NOT EDIT.

package symbolication

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VMUSwiftRuntimeInfo] class.
var (
	_VMUSwiftRuntimeInfoClass     VMUSwiftRuntimeInfoClass
	_VMUSwiftRuntimeInfoClassOnce sync.Once
)

func getVMUSwiftRuntimeInfoClass() VMUSwiftRuntimeInfoClass {
	_VMUSwiftRuntimeInfoClassOnce.Do(func() {
		_VMUSwiftRuntimeInfoClass = VMUSwiftRuntimeInfoClass{class: objc.GetClass("VMUSwiftRuntimeInfo")}
	})
	return _VMUSwiftRuntimeInfoClass
}

// GetVMUSwiftRuntimeInfoClass returns the class object for VMUSwiftRuntimeInfo.
func GetVMUSwiftRuntimeInfoClass() VMUSwiftRuntimeInfoClass {
	return getVMUSwiftRuntimeInfoClass()
}

type VMUSwiftRuntimeInfoClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (vc VMUSwiftRuntimeInfoClass) Class() objc.Class {
	return vc.class
}

// Alloc allocates memory for a new instance of the class.
func (vc VMUSwiftRuntimeInfoClass) Alloc() VMUSwiftRuntimeInfo {
	rv := objc.SendIfResponds[VMUSwiftRuntimeInfo](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [VMUSwiftRuntimeInfo.NativeWeakReferenceMarkerMask]
//   - [VMUSwiftRuntimeInfo.NativeWeakReferenceMarkerValue]
//   - [VMUSwiftRuntimeInfo.NativeWeakReferencePointerIsSideTable]
//   - [VMUSwiftRuntimeInfo.NativeWeakReferencePointerMask]
//   - [VMUSwiftRuntimeInfo.RefcountIsSideTableMarkerMask]
//   - [VMUSwiftRuntimeInfo.RefcountIsSideTableMarkerValue]
//   - [VMUSwiftRuntimeInfo.RuntimeHasStableABI]
//   - [VMUSwiftRuntimeInfo.SideTableLayoutWithScannableOwnerPointer]
//   - [VMUSwiftRuntimeInfo.SideTableLayoutWithUnscannableOwnerPointer]
//   - [VMUSwiftRuntimeInfo.SideTablePointerLeftShift]
//   - [VMUSwiftRuntimeInfo.SideTablePointerMask]
//   - [VMUSwiftRuntimeInfo.SideTablePointerRightShift]
//   - [VMUSwiftRuntimeInfo.UnownedExtraDataLayout]
//   - [VMUSwiftRuntimeInfo.InitWithSwiftCoreTask]
type VMUSwiftRuntimeInfo struct {
	objectivec.Object
}

// VMUSwiftRuntimeInfoFromID constructs a [VMUSwiftRuntimeInfo] from an objc.ID.
func VMUSwiftRuntimeInfoFromID(id objc.ID) VMUSwiftRuntimeInfo {
	return VMUSwiftRuntimeInfo{objectivec.Object{ID: id}}
}

// Ensure VMUSwiftRuntimeInfo implements IVMUSwiftRuntimeInfo.
var _ IVMUSwiftRuntimeInfo = VMUSwiftRuntimeInfo{}

// An interface definition for the [VMUSwiftRuntimeInfo] class.
//
// # Methods
//
//   - [IVMUSwiftRuntimeInfo.NativeWeakReferenceMarkerMask]
//   - [IVMUSwiftRuntimeInfo.NativeWeakReferenceMarkerValue]
//   - [IVMUSwiftRuntimeInfo.NativeWeakReferencePointerIsSideTable]
//   - [IVMUSwiftRuntimeInfo.NativeWeakReferencePointerMask]
//   - [IVMUSwiftRuntimeInfo.RefcountIsSideTableMarkerMask]
//   - [IVMUSwiftRuntimeInfo.RefcountIsSideTableMarkerValue]
//   - [IVMUSwiftRuntimeInfo.RuntimeHasStableABI]
//   - [IVMUSwiftRuntimeInfo.SideTableLayoutWithScannableOwnerPointer]
//   - [IVMUSwiftRuntimeInfo.SideTableLayoutWithUnscannableOwnerPointer]
//   - [IVMUSwiftRuntimeInfo.SideTablePointerLeftShift]
//   - [IVMUSwiftRuntimeInfo.SideTablePointerMask]
//   - [IVMUSwiftRuntimeInfo.SideTablePointerRightShift]
//   - [IVMUSwiftRuntimeInfo.UnownedExtraDataLayout]
//   - [IVMUSwiftRuntimeInfo.InitWithSwiftCoreTask]
type IVMUSwiftRuntimeInfo interface {
	objectivec.IObject

	// Topic: Methods

	NativeWeakReferenceMarkerMask() uint64
	NativeWeakReferenceMarkerValue() uint64
	NativeWeakReferencePointerIsSideTable() bool
	NativeWeakReferencePointerMask() uint64
	RefcountIsSideTableMarkerMask() uint64
	RefcountIsSideTableMarkerValue() uint64
	RuntimeHasStableABI() bool
	SideTableLayoutWithScannableOwnerPointer() IVMUMutableClassInfo
	SideTableLayoutWithUnscannableOwnerPointer() IVMUMutableClassInfo
	SideTablePointerLeftShift() byte
	SideTablePointerMask() uint64
	SideTablePointerRightShift() byte
	UnownedExtraDataLayout() IVMUMutableClassInfo
	InitWithSwiftCoreTask(core CSTypeRef, task objectivec.IObject) VMUSwiftRuntimeInfo
}

// Init initializes the instance.
func (v VMUSwiftRuntimeInfo) Init() VMUSwiftRuntimeInfo {
	rv := objc.SendIfResponds[VMUSwiftRuntimeInfo](v.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (v VMUSwiftRuntimeInfo) Autorelease() VMUSwiftRuntimeInfo {
	rv := objc.SendIfResponds[VMUSwiftRuntimeInfo](v.ID, objc.Sel("autorelease"))
	return rv
}

// NewVMUSwiftRuntimeInfo creates a new VMUSwiftRuntimeInfo instance.
func NewVMUSwiftRuntimeInfo() VMUSwiftRuntimeInfo {
	class := getVMUSwiftRuntimeInfoClass()
	rv := objc.SendIfResponds[VMUSwiftRuntimeInfo](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewVMUSwiftRuntimeInfoWithSwiftCoreTask(core CSTypeRef, task objectivec.IObject) VMUSwiftRuntimeInfo {
	instance := getVMUSwiftRuntimeInfoClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithSwiftCore:task:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUSwiftRuntimeInfo{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithSwiftCore:task:"), core, task)
	return VMUSwiftRuntimeInfoFromID(rv)
}

func (v VMUSwiftRuntimeInfo) InitWithSwiftCoreTask(core CSTypeRef, task objectivec.IObject) VMUSwiftRuntimeInfo {
	rv := objc.SendIfResponds[VMUSwiftRuntimeInfo](v.ID, objc.Sel("initWithSwiftCore:task:"), core, task)
	return rv
}

func (v VMUSwiftRuntimeInfo) NativeWeakReferenceMarkerMask() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("nativeWeakReferenceMarkerMask"))
	return rv
}
func (v VMUSwiftRuntimeInfo) NativeWeakReferenceMarkerValue() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("nativeWeakReferenceMarkerValue"))
	return rv
}
func (v VMUSwiftRuntimeInfo) NativeWeakReferencePointerIsSideTable() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("nativeWeakReferencePointerIsSideTable"))
	return rv
}
func (v VMUSwiftRuntimeInfo) NativeWeakReferencePointerMask() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("nativeWeakReferencePointerMask"))
	return rv
}
func (v VMUSwiftRuntimeInfo) RefcountIsSideTableMarkerMask() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("refcountIsSideTableMarkerMask"))
	return rv
}
func (v VMUSwiftRuntimeInfo) RefcountIsSideTableMarkerValue() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("refcountIsSideTableMarkerValue"))
	return rv
}
func (v VMUSwiftRuntimeInfo) RuntimeHasStableABI() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("runtimeHasStableABI"))
	return rv
}
func (v VMUSwiftRuntimeInfo) SideTableLayoutWithScannableOwnerPointer() IVMUMutableClassInfo {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("sideTableLayoutWithScannableOwnerPointer"))
	return VMUMutableClassInfoFromID(objc.ID(rv))
}
func (v VMUSwiftRuntimeInfo) SideTableLayoutWithUnscannableOwnerPointer() IVMUMutableClassInfo {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("sideTableLayoutWithUnscannableOwnerPointer"))
	return VMUMutableClassInfoFromID(objc.ID(rv))
}
func (v VMUSwiftRuntimeInfo) SideTablePointerLeftShift() byte {
	rv := objc.SendIfResponds[byte](v.ID, objc.Sel("sideTablePointerLeftShift"))
	return rv
}
func (v VMUSwiftRuntimeInfo) SideTablePointerMask() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("sideTablePointerMask"))
	return rv
}
func (v VMUSwiftRuntimeInfo) SideTablePointerRightShift() byte {
	rv := objc.SendIfResponds[byte](v.ID, objc.Sel("sideTablePointerRightShift"))
	return rv
}
func (v VMUSwiftRuntimeInfo) UnownedExtraDataLayout() IVMUMutableClassInfo {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("unownedExtraDataLayout"))
	return VMUMutableClassInfoFromID(objc.ID(rv))
}
