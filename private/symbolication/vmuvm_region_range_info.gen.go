// Code generated from Apple documentation for symbolication. DO NOT EDIT.

package symbolication

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VMUVMRegionRangeInfo] class.
var (
	_VMUVMRegionRangeInfoClass     VMUVMRegionRangeInfoClass
	_VMUVMRegionRangeInfoClassOnce sync.Once
)

func getVMUVMRegionRangeInfoClass() VMUVMRegionRangeInfoClass {
	_VMUVMRegionRangeInfoClassOnce.Do(func() {
		_VMUVMRegionRangeInfoClass = VMUVMRegionRangeInfoClass{class: objc.GetClass("VMUVMRegionRangeInfo")}
	})
	return _VMUVMRegionRangeInfoClass
}

// GetVMUVMRegionRangeInfoClass returns the class object for VMUVMRegionRangeInfo.
func GetVMUVMRegionRangeInfoClass() VMUVMRegionRangeInfoClass {
	return getVMUVMRegionRangeInfoClass()
}

type VMUVMRegionRangeInfoClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (vc VMUVMRegionRangeInfoClass) Class() objc.Class {
	return vc.class
}

// Alloc allocates memory for a new instance of the class.
func (vc VMUVMRegionRangeInfoClass) Alloc() VMUVMRegionRangeInfo {
	rv := objc.SendIfResponds[VMUVMRegionRangeInfo](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [VMUVMRegionRangeInfo.Address]
//   - [VMUVMRegionRangeInfo.SetAddress]
//   - [VMUVMRegionRangeInfo.Size]
//   - [VMUVMRegionRangeInfo.SetSize]
//   - [VMUVMRegionRangeInfo.Range]
//   - [VMUVMRegionRangeInfo.StackIdentifier]
//   - [VMUVMRegionRangeInfo.SetStackIdentifier]
//   - [VMUVMRegionRangeInfo.UserTag]
//   - [VMUVMRegionRangeInfo.SetUserTag]
type VMUVMRegionRangeInfo struct {
	objectivec.Object
}

// VMUVMRegionRangeInfoFromID constructs a [VMUVMRegionRangeInfo] from an objc.ID.
func VMUVMRegionRangeInfoFromID(id objc.ID) VMUVMRegionRangeInfo {
	return VMUVMRegionRangeInfo{objectivec.Object{ID: id}}
}

// Ensure VMUVMRegionRangeInfo implements IVMUVMRegionRangeInfo.
var _ IVMUVMRegionRangeInfo = VMUVMRegionRangeInfo{}

// An interface definition for the [VMUVMRegionRangeInfo] class.
//
// # Methods
//
//   - [IVMUVMRegionRangeInfo.Address]
//   - [IVMUVMRegionRangeInfo.SetAddress]
//   - [IVMUVMRegionRangeInfo.Size]
//   - [IVMUVMRegionRangeInfo.SetSize]
//   - [IVMUVMRegionRangeInfo.Range]
//   - [IVMUVMRegionRangeInfo.StackIdentifier]
//   - [IVMUVMRegionRangeInfo.SetStackIdentifier]
//   - [IVMUVMRegionRangeInfo.UserTag]
//   - [IVMUVMRegionRangeInfo.SetUserTag]
type IVMUVMRegionRangeInfo interface {
	objectivec.IObject

	// Topic: Methods

	Address() uint64
	SetAddress(value uint64)
	Size() uint64
	SetSize(value uint64)
	Range() unsafe.Pointer
	StackIdentifier() uint64
	SetStackIdentifier(value uint64)
	UserTag() uint32
	SetUserTag(value uint32)
}

// Init initializes the instance.
func (v VMUVMRegionRangeInfo) Init() VMUVMRegionRangeInfo {
	rv := objc.SendIfResponds[VMUVMRegionRangeInfo](v.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (v VMUVMRegionRangeInfo) Autorelease() VMUVMRegionRangeInfo {
	rv := objc.SendIfResponds[VMUVMRegionRangeInfo](v.ID, objc.Sel("autorelease"))
	return rv
}

// NewVMUVMRegionRangeInfo creates a new VMUVMRegionRangeInfo instance.
func NewVMUVMRegionRangeInfo() VMUVMRegionRangeInfo {
	class := getVMUVMRegionRangeInfoClass()
	rv := objc.SendIfResponds[VMUVMRegionRangeInfo](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (v VMUVMRegionRangeInfo) Address() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("address"))
	return rv
}
func (v VMUVMRegionRangeInfo) SetAddress(value uint64) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setAddress:"), value)
}
func (v VMUVMRegionRangeInfo) Size() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("size"))
	return rv
}
func (v VMUVMRegionRangeInfo) SetSize(value uint64) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setSize:"), value)
}
func (v VMUVMRegionRangeInfo) Range() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](v.ID, objc.Sel("range"))
	return rv
}
func (v VMUVMRegionRangeInfo) StackIdentifier() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("stackIdentifier"))
	return rv
}
func (v VMUVMRegionRangeInfo) SetStackIdentifier(value uint64) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setStackIdentifier:"), value)
}
func (v VMUVMRegionRangeInfo) UserTag() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("userTag"))
	return rv
}
func (v VMUVMRegionRangeInfo) SetUserTag(value uint32) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setUserTag:"), value)
}
