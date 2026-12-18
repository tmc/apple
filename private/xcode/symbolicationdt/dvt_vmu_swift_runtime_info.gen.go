// Code generated from Apple documentation for symbolicationdt. DO NOT EDIT.

package symbolicationdt

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DvtVMUSwiftRuntimeInfo] class.
var (
	_DvtVMUSwiftRuntimeInfoClass     DvtVMUSwiftRuntimeInfoClass
	_DvtVMUSwiftRuntimeInfoClassOnce sync.Once
)

func getDvtVMUSwiftRuntimeInfoClass() DvtVMUSwiftRuntimeInfoClass {
	_DvtVMUSwiftRuntimeInfoClassOnce.Do(func() {
		_DvtVMUSwiftRuntimeInfoClass = DvtVMUSwiftRuntimeInfoClass{class: objc.GetClass("DVT_VMUSwiftRuntimeInfo")}
	})
	return _DvtVMUSwiftRuntimeInfoClass
}

// GetDvtVMUSwiftRuntimeInfoClass returns the class object for DVT_VMUSwiftRuntimeInfo.
func GetDvtVMUSwiftRuntimeInfoClass() DvtVMUSwiftRuntimeInfoClass {
	return getDvtVMUSwiftRuntimeInfoClass()
}

type DvtVMUSwiftRuntimeInfoClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DvtVMUSwiftRuntimeInfoClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DvtVMUSwiftRuntimeInfoClass) Alloc() DvtVMUSwiftRuntimeInfo {
	rv := objc.SendIfResponds[DvtVMUSwiftRuntimeInfo](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DvtVMUSwiftRuntimeInfo.NativeWeakReferenceMarkerMask]
//   - [DvtVMUSwiftRuntimeInfo.NativeWeakReferenceMarkerValue]
//   - [DvtVMUSwiftRuntimeInfo.NativeWeakReferencePointerIsSideTable]
//   - [DvtVMUSwiftRuntimeInfo.NativeWeakReferencePointerMask]
//   - [DvtVMUSwiftRuntimeInfo.RefcountIsSideTableMarkerMask]
//   - [DvtVMUSwiftRuntimeInfo.RefcountIsSideTableMarkerValue]
//   - [DvtVMUSwiftRuntimeInfo.RuntimeHasStableABI]
//   - [DvtVMUSwiftRuntimeInfo.SideTableLayoutWithScannableOwnerPointer]
//   - [DvtVMUSwiftRuntimeInfo.SideTableLayoutWithUnscannableOwnerPointer]
//   - [DvtVMUSwiftRuntimeInfo.SideTablePointerLeftShift]
//   - [DvtVMUSwiftRuntimeInfo.SideTablePointerMask]
//   - [DvtVMUSwiftRuntimeInfo.SideTablePointerRightShift]
//   - [DvtVMUSwiftRuntimeInfo.UnownedExtraDataLayout]
//   - [DvtVMUSwiftRuntimeInfo.InitWithSwiftCoreTask]
type DvtVMUSwiftRuntimeInfo struct {
	objectivec.Object
}

// DvtVMUSwiftRuntimeInfoFromID constructs a [DvtVMUSwiftRuntimeInfo] from an objc.ID.
func DvtVMUSwiftRuntimeInfoFromID(id objc.ID) DvtVMUSwiftRuntimeInfo {
	return DvtVMUSwiftRuntimeInfo{objectivec.Object{ID: id}}
}

// DVT_VMUSwiftRuntimeInfoFromID is an alias for [DvtVMUSwiftRuntimeInfoFromID] for cross-framework compatibility.
func DVT_VMUSwiftRuntimeInfoFromID(id objc.ID) DvtVMUSwiftRuntimeInfo {
	return DvtVMUSwiftRuntimeInfoFromID(id)
}

// Ensure DvtVMUSwiftRuntimeInfo implements IDvtVMUSwiftRuntimeInfo.
var _ IDvtVMUSwiftRuntimeInfo = DvtVMUSwiftRuntimeInfo{}

// An interface definition for the [DvtVMUSwiftRuntimeInfo] class.
//
// # Methods
//
//   - [IDvtVMUSwiftRuntimeInfo.NativeWeakReferenceMarkerMask]
//   - [IDvtVMUSwiftRuntimeInfo.NativeWeakReferenceMarkerValue]
//   - [IDvtVMUSwiftRuntimeInfo.NativeWeakReferencePointerIsSideTable]
//   - [IDvtVMUSwiftRuntimeInfo.NativeWeakReferencePointerMask]
//   - [IDvtVMUSwiftRuntimeInfo.RefcountIsSideTableMarkerMask]
//   - [IDvtVMUSwiftRuntimeInfo.RefcountIsSideTableMarkerValue]
//   - [IDvtVMUSwiftRuntimeInfo.RuntimeHasStableABI]
//   - [IDvtVMUSwiftRuntimeInfo.SideTableLayoutWithScannableOwnerPointer]
//   - [IDvtVMUSwiftRuntimeInfo.SideTableLayoutWithUnscannableOwnerPointer]
//   - [IDvtVMUSwiftRuntimeInfo.SideTablePointerLeftShift]
//   - [IDvtVMUSwiftRuntimeInfo.SideTablePointerMask]
//   - [IDvtVMUSwiftRuntimeInfo.SideTablePointerRightShift]
//   - [IDvtVMUSwiftRuntimeInfo.UnownedExtraDataLayout]
//   - [IDvtVMUSwiftRuntimeInfo.InitWithSwiftCoreTask]
type IDvtVMUSwiftRuntimeInfo interface {
	objectivec.IObject

	// Topic: Methods

	NativeWeakReferenceMarkerMask() uint64
	NativeWeakReferenceMarkerValue() uint64
	NativeWeakReferencePointerIsSideTable() bool
	NativeWeakReferencePointerMask() uint64
	RefcountIsSideTableMarkerMask() uint64
	RefcountIsSideTableMarkerValue() uint64
	RuntimeHasStableABI() bool
	SideTableLayoutWithScannableOwnerPointer() IDvtVMUMutableClassInfo
	SideTableLayoutWithUnscannableOwnerPointer() IDvtVMUMutableClassInfo
	SideTablePointerLeftShift() byte
	SideTablePointerMask() uint64
	SideTablePointerRightShift() byte
	UnownedExtraDataLayout() IDvtVMUMutableClassInfo
	InitWithSwiftCoreTask(core CSTypeRef, task objectivec.IObject) DvtVMUSwiftRuntimeInfo
}

// Init initializes the instance.
func (d DvtVMUSwiftRuntimeInfo) Init() DvtVMUSwiftRuntimeInfo {
	rv := objc.SendIfResponds[DvtVMUSwiftRuntimeInfo](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DvtVMUSwiftRuntimeInfo) Autorelease() DvtVMUSwiftRuntimeInfo {
	rv := objc.SendIfResponds[DvtVMUSwiftRuntimeInfo](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDvtVMUSwiftRuntimeInfo creates a new DvtVMUSwiftRuntimeInfo instance.
func NewDvtVMUSwiftRuntimeInfo() DvtVMUSwiftRuntimeInfo {
	class := getDvtVMUSwiftRuntimeInfoClass()
	rv := objc.SendIfResponds[DvtVMUSwiftRuntimeInfo](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDvtVMUSwiftRuntimeInfoWithSwiftCoreTask(core CSTypeRef, task objectivec.IObject) DvtVMUSwiftRuntimeInfo {
	instance := getDvtVMUSwiftRuntimeInfoClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithSwiftCore:task:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUSwiftRuntimeInfo{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithSwiftCore:task:"), core, task)
	return DvtVMUSwiftRuntimeInfoFromID(rv)
}

func (d DvtVMUSwiftRuntimeInfo) InitWithSwiftCoreTask(core CSTypeRef, task objectivec.IObject) DvtVMUSwiftRuntimeInfo {
	rv := objc.SendIfResponds[DvtVMUSwiftRuntimeInfo](d.ID, objc.Sel("initWithSwiftCore:task:"), core, task)
	return rv
}

func (d DvtVMUSwiftRuntimeInfo) NativeWeakReferenceMarkerMask() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("nativeWeakReferenceMarkerMask"))
	return rv
}
func (d DvtVMUSwiftRuntimeInfo) NativeWeakReferenceMarkerValue() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("nativeWeakReferenceMarkerValue"))
	return rv
}
func (d DvtVMUSwiftRuntimeInfo) NativeWeakReferencePointerIsSideTable() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("nativeWeakReferencePointerIsSideTable"))
	return rv
}
func (d DvtVMUSwiftRuntimeInfo) NativeWeakReferencePointerMask() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("nativeWeakReferencePointerMask"))
	return rv
}
func (d DvtVMUSwiftRuntimeInfo) RefcountIsSideTableMarkerMask() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("refcountIsSideTableMarkerMask"))
	return rv
}
func (d DvtVMUSwiftRuntimeInfo) RefcountIsSideTableMarkerValue() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("refcountIsSideTableMarkerValue"))
	return rv
}
func (d DvtVMUSwiftRuntimeInfo) RuntimeHasStableABI() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("runtimeHasStableABI"))
	return rv
}
func (d DvtVMUSwiftRuntimeInfo) SideTableLayoutWithScannableOwnerPointer() IDvtVMUMutableClassInfo {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("sideTableLayoutWithScannableOwnerPointer"))
	return DvtVMUMutableClassInfoFromID(objc.ID(rv))
}
func (d DvtVMUSwiftRuntimeInfo) SideTableLayoutWithUnscannableOwnerPointer() IDvtVMUMutableClassInfo {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("sideTableLayoutWithUnscannableOwnerPointer"))
	return DvtVMUMutableClassInfoFromID(objc.ID(rv))
}
func (d DvtVMUSwiftRuntimeInfo) SideTablePointerLeftShift() byte {
	rv := objc.SendIfResponds[byte](d.ID, objc.Sel("sideTablePointerLeftShift"))
	return rv
}
func (d DvtVMUSwiftRuntimeInfo) SideTablePointerMask() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("sideTablePointerMask"))
	return rv
}
func (d DvtVMUSwiftRuntimeInfo) SideTablePointerRightShift() byte {
	rv := objc.SendIfResponds[byte](d.ID, objc.Sel("sideTablePointerRightShift"))
	return rv
}
func (d DvtVMUSwiftRuntimeInfo) UnownedExtraDataLayout() IDvtVMUMutableClassInfo {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("unownedExtraDataLayout"))
	return DvtVMUMutableClassInfoFromID(objc.ID(rv))
}
