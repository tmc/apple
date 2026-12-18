// Code generated from Apple documentation for symbolication. DO NOT EDIT.

package symbolication

import (
	"context"
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/internal/objcresult"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VMUVMRegionTracker] class.
var (
	_VMUVMRegionTrackerClass     VMUVMRegionTrackerClass
	_VMUVMRegionTrackerClassOnce sync.Once
)

func getVMUVMRegionTrackerClass() VMUVMRegionTrackerClass {
	_VMUVMRegionTrackerClassOnce.Do(func() {
		_VMUVMRegionTrackerClass = VMUVMRegionTrackerClass{class: objc.GetClass("VMUVMRegionTracker")}
	})
	return _VMUVMRegionTrackerClass
}

// GetVMUVMRegionTrackerClass returns the class object for VMUVMRegionTracker.
func GetVMUVMRegionTrackerClass() VMUVMRegionTrackerClass {
	return getVMUVMRegionTrackerClass()
}

type VMUVMRegionTrackerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (vc VMUVMRegionTrackerClass) Class() objc.Class {
	return vc.class
}

// Alloc allocates memory for a new instance of the class.
func (vc VMUVMRegionTrackerClass) Alloc() VMUVMRegionTracker {
	rv := objc.SendIfResponds[VMUVMRegionTracker](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [VMUVMRegionTracker._regionIndexForAddress]
//   - [VMUVMRegionTracker.ConvertStackIDs]
//   - [VMUVMRegionTracker.EncodeWithCoder]
//   - [VMUVMRegionTracker.HandleStackLogTypeAddressSizeStackID]
//   - [VMUVMRegionTracker.RegionCount]
//   - [VMUVMRegionTracker.VmRegionRangeInfoForRange]
//   - [VMUVMRegionTracker.InitWithCoder]
//   - [VMUVMRegionTracker.InitWithStackLogReader]
type VMUVMRegionTracker struct {
	objectivec.Object
}

// VMUVMRegionTrackerFromID constructs a [VMUVMRegionTracker] from an objc.ID.
func VMUVMRegionTrackerFromID(id objc.ID) VMUVMRegionTracker {
	return VMUVMRegionTracker{objectivec.Object{ID: id}}
}

// Ensure VMUVMRegionTracker implements IVMUVMRegionTracker.
var _ IVMUVMRegionTracker = VMUVMRegionTracker{}

// An interface definition for the [VMUVMRegionTracker] class.
//
// # Methods
//
//   - [IVMUVMRegionTracker._regionIndexForAddress]
//   - [IVMUVMRegionTracker.ConvertStackIDs]
//   - [IVMUVMRegionTracker.EncodeWithCoder]
//   - [IVMUVMRegionTracker.HandleStackLogTypeAddressSizeStackID]
//   - [IVMUVMRegionTracker.RegionCount]
//   - [IVMUVMRegionTracker.VmRegionRangeInfoForRange]
//   - [IVMUVMRegionTracker.InitWithCoder]
//   - [IVMUVMRegionTracker.InitWithStackLogReader]
type IVMUVMRegionTracker interface {
	objectivec.IObject

	// Topic: Methods

	_regionIndexForAddress(address uint64) uint64
	ConvertStackIDs(iDs VoidHandler)
	EncodeWithCoder(coder foundation.INSCoder)
	HandleStackLogTypeAddressSizeStackID(type_ uint32, address uint64, size uint64, id uint64) uint64
	RegionCount() int64
	VmRegionRangeInfoForRange(range_ VMURange) objectivec.IObject
	InitWithCoder(coder foundation.INSCoder) VMUVMRegionTracker
	InitWithStackLogReader(reader objectivec.IObject) VMUVMRegionTracker
}

// Init initializes the instance.
func (v VMUVMRegionTracker) Init() VMUVMRegionTracker {
	rv := objc.SendIfResponds[VMUVMRegionTracker](v.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (v VMUVMRegionTracker) Autorelease() VMUVMRegionTracker {
	rv := objc.SendIfResponds[VMUVMRegionTracker](v.ID, objc.Sel("autorelease"))
	return rv
}

// NewVMUVMRegionTracker creates a new VMUVMRegionTracker instance.
func NewVMUVMRegionTracker() VMUVMRegionTracker {
	class := getVMUVMRegionTrackerClass()
	rv := objc.SendIfResponds[VMUVMRegionTracker](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewVMUVMRegionTrackerWithCoder(coder objectivec.IObject) VMUVMRegionTracker {
	instance := getVMUVMRegionTrackerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUVMRegionTracker{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return VMUVMRegionTrackerFromID(rv)
}

func NewVMUVMRegionTrackerWithStackLogReader(reader objectivec.IObject) VMUVMRegionTracker {
	instance := getVMUVMRegionTrackerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithStackLogReader:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUVMRegionTracker{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithStackLogReader:"), reader)
	return VMUVMRegionTrackerFromID(rv)
}

func (v VMUVMRegionTracker) _regionIndexForAddress(address uint64) uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("_regionIndexForAddress:"), address)
	return rv
}

// RegionIndexForAddress is an exported wrapper for the private method _regionIndexForAddress.
func (v VMUVMRegionTracker) RegionIndexForAddress(address uint64) (uint64, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_regionIndexForAddress:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_regionIndexForAddress:"}
		return 0, err
	}
	return v._regionIndexForAddress(address), nil
}

// CanRegionIndexForAddress reports whether the receiver responds to the private selector _regionIndexForAddress:.
func (v VMUVMRegionTracker) CanRegionIndexForAddress() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_regionIndexForAddress:"))
}
func (v VMUVMRegionTracker) ConvertStackIDs(iDs VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(iDs)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("convertStackIDs:"), _block0)
}
func (v VMUVMRegionTracker) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (v VMUVMRegionTracker) HandleStackLogTypeAddressSizeStackID(type_ uint32, address uint64, size uint64, id uint64) uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("handleStackLogType:address:size:stackID:"), type_, address, size, id)
	return rv
}
func (v VMUVMRegionTracker) VmRegionRangeInfoForRange(range_ VMURange) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("vmRegionRangeInfoForRange:"), range_)
	return objectivec.Object{ID: rv}
}
func (v VMUVMRegionTracker) InitWithCoder(coder foundation.INSCoder) VMUVMRegionTracker {
	rv := objc.SendIfResponds[VMUVMRegionTracker](v.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}
func (v VMUVMRegionTracker) InitWithStackLogReader(reader objectivec.IObject) VMUVMRegionTracker {
	rv := objc.SendIfResponds[VMUVMRegionTracker](v.ID, objc.Sel("initWithStackLogReader:"), reader)
	return rv
}

func (_VMUVMRegionTrackerClass VMUVMRegionTrackerClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_VMUVMRegionTrackerClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

func (v VMUVMRegionTracker) RegionCount() int64 {
	rv := objc.SendIfResponds[int64](v.ID, objc.Sel("regionCount"))
	return rv
}

// ConvertStackIDsSync is a synchronous wrapper around [VMUVMRegionTracker.ConvertStackIDs].
// It blocks until the completion handler fires or the context is cancelled.
func (v VMUVMRegionTracker) ConvertStackIDsSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	v.ConvertStackIDs(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}
