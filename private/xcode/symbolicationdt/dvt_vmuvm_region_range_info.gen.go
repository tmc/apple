// Code generated from Apple documentation for symbolicationdt. DO NOT EDIT.

package symbolicationdt

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DvtVMUVMRegionRangeInfo] class.
var (
	_DvtVMUVMRegionRangeInfoClass     DvtVMUVMRegionRangeInfoClass
	_DvtVMUVMRegionRangeInfoClassOnce sync.Once
)

func getDvtVMUVMRegionRangeInfoClass() DvtVMUVMRegionRangeInfoClass {
	_DvtVMUVMRegionRangeInfoClassOnce.Do(func() {
		_DvtVMUVMRegionRangeInfoClass = DvtVMUVMRegionRangeInfoClass{class: objc.GetClass("DVT_VMUVMRegionRangeInfo")}
	})
	return _DvtVMUVMRegionRangeInfoClass
}

// GetDvtVMUVMRegionRangeInfoClass returns the class object for DVT_VMUVMRegionRangeInfo.
func GetDvtVMUVMRegionRangeInfoClass() DvtVMUVMRegionRangeInfoClass {
	return getDvtVMUVMRegionRangeInfoClass()
}

type DvtVMUVMRegionRangeInfoClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DvtVMUVMRegionRangeInfoClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DvtVMUVMRegionRangeInfoClass) Alloc() DvtVMUVMRegionRangeInfo {
	rv := objc.SendIfResponds[DvtVMUVMRegionRangeInfo](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DvtVMUVMRegionRangeInfo.Address]
//   - [DvtVMUVMRegionRangeInfo.SetAddress]
//   - [DvtVMUVMRegionRangeInfo.Size]
//   - [DvtVMUVMRegionRangeInfo.SetSize]
//   - [DvtVMUVMRegionRangeInfo.Range]
//   - [DvtVMUVMRegionRangeInfo.StackIdentifier]
//   - [DvtVMUVMRegionRangeInfo.SetStackIdentifier]
//   - [DvtVMUVMRegionRangeInfo.UserTag]
//   - [DvtVMUVMRegionRangeInfo.SetUserTag]
type DvtVMUVMRegionRangeInfo struct {
	objectivec.Object
}

// DvtVMUVMRegionRangeInfoFromID constructs a [DvtVMUVMRegionRangeInfo] from an objc.ID.
func DvtVMUVMRegionRangeInfoFromID(id objc.ID) DvtVMUVMRegionRangeInfo {
	return DvtVMUVMRegionRangeInfo{objectivec.Object{ID: id}}
}

// DVT_VMUVMRegionRangeInfoFromID is an alias for [DvtVMUVMRegionRangeInfoFromID] for cross-framework compatibility.
func DVT_VMUVMRegionRangeInfoFromID(id objc.ID) DvtVMUVMRegionRangeInfo {
	return DvtVMUVMRegionRangeInfoFromID(id)
}

// Ensure DvtVMUVMRegionRangeInfo implements IDvtVMUVMRegionRangeInfo.
var _ IDvtVMUVMRegionRangeInfo = DvtVMUVMRegionRangeInfo{}

// An interface definition for the [DvtVMUVMRegionRangeInfo] class.
//
// # Methods
//
//   - [IDvtVMUVMRegionRangeInfo.Address]
//   - [IDvtVMUVMRegionRangeInfo.SetAddress]
//   - [IDvtVMUVMRegionRangeInfo.Size]
//   - [IDvtVMUVMRegionRangeInfo.SetSize]
//   - [IDvtVMUVMRegionRangeInfo.Range]
//   - [IDvtVMUVMRegionRangeInfo.StackIdentifier]
//   - [IDvtVMUVMRegionRangeInfo.SetStackIdentifier]
//   - [IDvtVMUVMRegionRangeInfo.UserTag]
//   - [IDvtVMUVMRegionRangeInfo.SetUserTag]
type IDvtVMUVMRegionRangeInfo interface {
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
func (d DvtVMUVMRegionRangeInfo) Init() DvtVMUVMRegionRangeInfo {
	rv := objc.SendIfResponds[DvtVMUVMRegionRangeInfo](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DvtVMUVMRegionRangeInfo) Autorelease() DvtVMUVMRegionRangeInfo {
	rv := objc.SendIfResponds[DvtVMUVMRegionRangeInfo](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDvtVMUVMRegionRangeInfo creates a new DvtVMUVMRegionRangeInfo instance.
func NewDvtVMUVMRegionRangeInfo() DvtVMUVMRegionRangeInfo {
	class := getDvtVMUVMRegionRangeInfoClass()
	rv := objc.SendIfResponds[DvtVMUVMRegionRangeInfo](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (d DvtVMUVMRegionRangeInfo) Address() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("address"))
	return rv
}
func (d DvtVMUVMRegionRangeInfo) SetAddress(value uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setAddress:"), value)
}
func (d DvtVMUVMRegionRangeInfo) Size() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("size"))
	return rv
}
func (d DvtVMUVMRegionRangeInfo) SetSize(value uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setSize:"), value)
}
func (d DvtVMUVMRegionRangeInfo) Range() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("range"))
	return rv
}
func (d DvtVMUVMRegionRangeInfo) StackIdentifier() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("stackIdentifier"))
	return rv
}
func (d DvtVMUVMRegionRangeInfo) SetStackIdentifier(value uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setStackIdentifier:"), value)
}
func (d DvtVMUVMRegionRangeInfo) UserTag() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("userTag"))
	return rv
}
func (d DvtVMUVMRegionRangeInfo) SetUserTag(value uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setUserTag:"), value)
}
