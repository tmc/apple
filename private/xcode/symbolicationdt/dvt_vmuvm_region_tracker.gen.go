// Code generated from Apple documentation for symbolicationdt. DO NOT EDIT.

package symbolicationdt

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DvtVMUVMRegionTracker] class.
var (
	_DvtVMUVMRegionTrackerClass     DvtVMUVMRegionTrackerClass
	_DvtVMUVMRegionTrackerClassOnce sync.Once
)

func getDvtVMUVMRegionTrackerClass() DvtVMUVMRegionTrackerClass {
	_DvtVMUVMRegionTrackerClassOnce.Do(func() {
		_DvtVMUVMRegionTrackerClass = DvtVMUVMRegionTrackerClass{class: objc.GetClass("DVT_VMUVMRegionTracker")}
	})
	return _DvtVMUVMRegionTrackerClass
}

// GetDvtVMUVMRegionTrackerClass returns the class object for DVT_VMUVMRegionTracker.
func GetDvtVMUVMRegionTrackerClass() DvtVMUVMRegionTrackerClass {
	return getDvtVMUVMRegionTrackerClass()
}

type DvtVMUVMRegionTrackerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DvtVMUVMRegionTrackerClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DvtVMUVMRegionTrackerClass) Alloc() DvtVMUVMRegionTracker {
	rv := objc.SendIfResponds[DvtVMUVMRegionTracker](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DvtVMUVMRegionTracker.EncodeWithCoder]
//   - [DvtVMUVMRegionTracker._regionIndexForAddress]
//   - [DvtVMUVMRegionTracker.HandleStackLogTypeAddressSizeStackID]
//   - [DvtVMUVMRegionTracker.ConvertStackIDs]
//   - [DvtVMUVMRegionTracker.VmRegionRangeInfoForRange]
//   - [DvtVMUVMRegionTracker.InitWithStackLogReader]
//   - [DvtVMUVMRegionTracker.InitWithCoder]
//   - [DvtVMUVMRegionTracker.RegionCount]
type DvtVMUVMRegionTracker struct {
	objectivec.Object
}

// DvtVMUVMRegionTrackerFromID constructs a [DvtVMUVMRegionTracker] from an objc.ID.
func DvtVMUVMRegionTrackerFromID(id objc.ID) DvtVMUVMRegionTracker {
	return DvtVMUVMRegionTracker{objectivec.Object{ID: id}}
}

// DVT_VMUVMRegionTrackerFromID is an alias for [DvtVMUVMRegionTrackerFromID] for cross-framework compatibility.
func DVT_VMUVMRegionTrackerFromID(id objc.ID) DvtVMUVMRegionTracker {
	return DvtVMUVMRegionTrackerFromID(id)
}

// Ensure DvtVMUVMRegionTracker implements IDvtVMUVMRegionTracker.
var _ IDvtVMUVMRegionTracker = DvtVMUVMRegionTracker{}

// An interface definition for the [DvtVMUVMRegionTracker] class.
//
// # Methods
//
//   - [IDvtVMUVMRegionTracker.EncodeWithCoder]
//   - [IDvtVMUVMRegionTracker._regionIndexForAddress]
//   - [IDvtVMUVMRegionTracker.HandleStackLogTypeAddressSizeStackID]
//   - [IDvtVMUVMRegionTracker.ConvertStackIDs]
//   - [IDvtVMUVMRegionTracker.VmRegionRangeInfoForRange]
//   - [IDvtVMUVMRegionTracker.InitWithStackLogReader]
//   - [IDvtVMUVMRegionTracker.InitWithCoder]
//   - [IDvtVMUVMRegionTracker.RegionCount]
type IDvtVMUVMRegionTracker interface {
	objectivec.IObject

	// Topic: Methods

	EncodeWithCoder(coder foundation.INSCoder)
	_regionIndexForAddress(address uint64) uint64
	HandleStackLogTypeAddressSizeStackID(type_ uint32, address uint64, size uint64, id uint64) uint64
	ConvertStackIDs(ids unsafe.Pointer)
	VmRegionRangeInfoForRange(range_ unsafe.Pointer) objectivec.IObject
	InitWithStackLogReader(reader objectivec.IObject) DvtVMUVMRegionTracker
	InitWithCoder(coder foundation.INSCoder) DvtVMUVMRegionTracker
	RegionCount() int64
}

// Init initializes the instance.
func (d DvtVMUVMRegionTracker) Init() DvtVMUVMRegionTracker {
	rv := objc.SendIfResponds[DvtVMUVMRegionTracker](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DvtVMUVMRegionTracker) Autorelease() DvtVMUVMRegionTracker {
	rv := objc.SendIfResponds[DvtVMUVMRegionTracker](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDvtVMUVMRegionTracker creates a new DvtVMUVMRegionTracker instance.
func NewDvtVMUVMRegionTracker() DvtVMUVMRegionTracker {
	class := getDvtVMUVMRegionTrackerClass()
	rv := objc.SendIfResponds[DvtVMUVMRegionTracker](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDVT_VMUVMRegionTrackerWithCoder(coder objectivec.IObject) DvtVMUVMRegionTracker {
	instance := getDvtVMUVMRegionTrackerClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return DvtVMUVMRegionTrackerFromID(rv)
}

func NewDVT_VMUVMRegionTrackerWithStackLogReader(reader objectivec.IObject) DvtVMUVMRegionTracker {
	instance := getDvtVMUVMRegionTrackerClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithStackLogReader:"), reader)
	return DvtVMUVMRegionTrackerFromID(rv)
}

func (d DvtVMUVMRegionTracker) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (d DvtVMUVMRegionTracker) _regionIndexForAddress(address uint64) uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("_regionIndexForAddress:"), address)
	return rv
}

// RegionIndexForAddress is an exported wrapper for the private method _regionIndexForAddress.
func (d DvtVMUVMRegionTracker) RegionIndexForAddress(address uint64) (uint64, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_regionIndexForAddress:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_regionIndexForAddress:"}
		return 0, err
	}
	return d._regionIndexForAddress(address), nil
}

// CanRegionIndexForAddress reports whether the receiver responds to the private selector _regionIndexForAddress:.
func (d DvtVMUVMRegionTracker) CanRegionIndexForAddress() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_regionIndexForAddress:"))
}
func (d DvtVMUVMRegionTracker) HandleStackLogTypeAddressSizeStackID(type_ uint32, address uint64, size uint64, id uint64) uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("handleStackLogType:address:size:stackID:"), type_, address, size, id)
	return rv
}
func (d DvtVMUVMRegionTracker) ConvertStackIDs(ids unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("convertStackIDs:"), ids)
}
func (d DvtVMUVMRegionTracker) VmRegionRangeInfoForRange(range_ unsafe.Pointer) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("vmRegionRangeInfoForRange:"), range_)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUVMRegionTracker) InitWithStackLogReader(reader objectivec.IObject) DvtVMUVMRegionTracker {
	rv := objc.SendIfResponds[DvtVMUVMRegionTracker](d.ID, objc.Sel("initWithStackLogReader:"), reader)
	return rv
}
func (d DvtVMUVMRegionTracker) InitWithCoder(coder foundation.INSCoder) DvtVMUVMRegionTracker {
	rv := objc.SendIfResponds[DvtVMUVMRegionTracker](d.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}

func (_DvtVMUVMRegionTrackerClass DvtVMUVMRegionTrackerClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_DvtVMUVMRegionTrackerClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

func (d DvtVMUVMRegionTracker) RegionCount() int64 {
	rv := objc.SendIfResponds[int64](d.ID, objc.Sel("regionCount"))
	return rv
}
