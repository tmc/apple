// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"context"
	"sync"
	"unsafe"

	"github.com/tmc/apple/internal/objcresult"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [XRVMCoalescedRegion] class.
var (
	_XRVMCoalescedRegionClass     XRVMCoalescedRegionClass
	_XRVMCoalescedRegionClassOnce sync.Once
)

func getXRVMCoalescedRegionClass() XRVMCoalescedRegionClass {
	_XRVMCoalescedRegionClassOnce.Do(func() {
		_XRVMCoalescedRegionClass = XRVMCoalescedRegionClass{class: objc.GetClass("XRVMCoalescedRegion")}
	})
	return _XRVMCoalescedRegionClass
}

// GetXRVMCoalescedRegionClass returns the class object for XRVMCoalescedRegion.
func GetXRVMCoalescedRegionClass() XRVMCoalescedRegionClass {
	return getXRVMCoalescedRegionClass()
}

type XRVMCoalescedRegionClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (xc XRVMCoalescedRegionClass) Class() objc.Class {
	return xc.class
}

// Alloc allocates memory for a new instance of the class.
func (xc XRVMCoalescedRegionClass) Alloc() XRVMCoalescedRegion {
	rv := objc.SendIfResponds[XRVMCoalescedRegion](objc.ID(xc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [XRVMCoalescedRegion.AddRegion]
//   - [XRVMCoalescedRegion.IsFakeAggregate]
//   - [XRVMCoalescedRegion.SortSubregionsWithComparator]
//   - [XRVMCoalescedRegion.SubRegions]
//   - [XRVMCoalescedRegion.InitWithRegionsGroupName]
type XRVMCoalescedRegion struct {
	XRVMRegion
}

// XRVMCoalescedRegionFromID constructs a [XRVMCoalescedRegion] from an objc.ID.
func XRVMCoalescedRegionFromID(id objc.ID) XRVMCoalescedRegion {
	return XRVMCoalescedRegion{XRVMRegion: XRVMRegionFromID(id)}
}

// Ensure XRVMCoalescedRegion implements IXRVMCoalescedRegion.
var _ IXRVMCoalescedRegion = XRVMCoalescedRegion{}

// An interface definition for the [XRVMCoalescedRegion] class.
//
// # Methods
//
//   - [IXRVMCoalescedRegion.AddRegion]
//   - [IXRVMCoalescedRegion.IsFakeAggregate]
//   - [IXRVMCoalescedRegion.SortSubregionsWithComparator]
//   - [IXRVMCoalescedRegion.SubRegions]
//   - [IXRVMCoalescedRegion.InitWithRegionsGroupName]
type IXRVMCoalescedRegion interface {
	IXRVMRegion

	// Topic: Methods

	AddRegion(region objectivec.IObject)
	IsFakeAggregate() bool
	SortSubregionsWithComparator(comparator VoidHandler)
	SubRegions() objectivec.IObject
	InitWithRegionsGroupName(regions objectivec.IObject, name objectivec.IObject) XRVMCoalescedRegion
}

// Init initializes the instance.
func (x XRVMCoalescedRegion) Init() XRVMCoalescedRegion {
	rv := objc.SendIfResponds[XRVMCoalescedRegion](x.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (x XRVMCoalescedRegion) Autorelease() XRVMCoalescedRegion {
	rv := objc.SendIfResponds[XRVMCoalescedRegion](x.ID, objc.Sel("autorelease"))
	return rv
}

// NewXRVMCoalescedRegion creates a new XRVMCoalescedRegion instance.
func NewXRVMCoalescedRegion() XRVMCoalescedRegion {
	class := getXRVMCoalescedRegionClass()
	rv := objc.SendIfResponds[XRVMCoalescedRegion](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewXRVMCoalescedRegionWithAddressSizeRegionInfo(address uint64, size uint64, info *VmRegionSubmapInfo64) XRVMCoalescedRegion {
	instance := getXRVMCoalescedRegionClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithAddress:size:regionInfo:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return XRVMCoalescedRegion{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithAddress:size:regionInfo:"), address, size, unsafe.Pointer(info))
	return XRVMCoalescedRegionFromID(rv)
}

func NewXRVMCoalescedRegionWithCoder(coder objectivec.IObject) XRVMCoalescedRegion {
	instance := getXRVMCoalescedRegionClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return XRVMCoalescedRegion{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return XRVMCoalescedRegionFromID(rv)
}

func NewXRVMCoalescedRegionWithRegionsGroupName(regions objectivec.IObject, name objectivec.IObject) XRVMCoalescedRegion {
	instance := getXRVMCoalescedRegionClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithRegions:groupName:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return XRVMCoalescedRegion{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithRegions:groupName:"), regions, name)
	return XRVMCoalescedRegionFromID(rv)
}

func (x XRVMCoalescedRegion) AddRegion(region objectivec.IObject) {
	objc.SendIfResponds[struct{}](x.ID, objc.Sel("addRegion:"), region)
}
func (x XRVMCoalescedRegion) IsFakeAggregate() bool {
	rv := objc.SendIfResponds[bool](x.ID, objc.Sel("isFakeAggregate"))
	return rv
}
func (x XRVMCoalescedRegion) SortSubregionsWithComparator(comparator VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(comparator)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](x.ID, objc.Sel("sortSubregionsWithComparator:"), _block0)
}
func (x XRVMCoalescedRegion) SubRegions() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](x.ID, objc.Sel("subRegions"))
	return objectivec.Object{ID: rv}
}
func (x XRVMCoalescedRegion) InitWithRegionsGroupName(regions objectivec.IObject, name objectivec.IObject) XRVMCoalescedRegion {
	rv := objc.SendIfResponds[XRVMCoalescedRegion](x.ID, objc.Sel("initWithRegions:groupName:"), regions, name)
	return rv
}

// SortSubregionsWithComparatorSync is a synchronous wrapper around [XRVMCoalescedRegion.SortSubregionsWithComparator].
// It blocks until the completion handler fires or the context is cancelled.
func (x XRVMCoalescedRegion) SortSubregionsWithComparatorSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	x.SortSubregionsWithComparator(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}
