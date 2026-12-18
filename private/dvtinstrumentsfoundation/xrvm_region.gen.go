// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [XRVMRegion] class.
var (
	_XRVMRegionClass     XRVMRegionClass
	_XRVMRegionClassOnce sync.Once
)

func getXRVMRegionClass() XRVMRegionClass {
	_XRVMRegionClassOnce.Do(func() {
		_XRVMRegionClass = XRVMRegionClass{class: objc.GetClass("XRVMRegion")}
	})
	return _XRVMRegionClass
}

// GetXRVMRegionClass returns the class object for XRVMRegion.
func GetXRVMRegionClass() XRVMRegionClass {
	return getXRVMRegionClass()
}

type XRVMRegionClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (xc XRVMRegionClass) Class() objc.Class {
	return xc.class
}

// Alloc allocates memory for a new instance of the class.
func (xc XRVMRegionClass) Alloc() XRVMRegion {
	rv := objc.SendIfResponds[XRVMRegion](objc.ID(xc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [XRVMRegion._setResidentDirtySwappedSpeculative]
//   - [XRVMRegion.CurrentProtection]
//   - [XRVMRegion.DirtySize]
//   - [XRVMRegion.DisplayPath]
//   - [XRVMRegion.DisplayType]
//   - [XRVMRegion.EncodeWithCoder]
//   - [XRVMRegion.IsAdjacentTo]
//   - [XRVMRegion.IsNullRegion]
//   - [XRVMRegion.IsSubmapRegion]
//   - [XRVMRegion.Location]
//   - [XRVMRegion.MatchesAddrSizeRegionInfo]
//   - [XRVMRegion.MaxProtection]
//   - [XRVMRegion.PageSize]
//   - [XRVMRegion.SetPageSize]
//   - [XRVMRegion.Path]
//   - [XRVMRegion.RegionMatch]
//   - [XRVMRegion.ResidentSize]
//   - [XRVMRegion.SetAddressSize]
//   - [XRVMRegion.SetPathType]
//   - [XRVMRegion.SwappedSize]
//   - [XRVMRegion.Tag]
//   - [XRVMRegion.Type]
//   - [XRVMRegion.TypeMatches]
//   - [XRVMRegion.VirtualPages]
//   - [XRVMRegion.VirtualSize]
//   - [XRVMRegion.InitWithAddressSizeRegionInfo]
//   - [XRVMRegion.InitWithCoder]
type XRVMRegion struct {
	objectivec.Object
}

// XRVMRegionFromID constructs a [XRVMRegion] from an objc.ID.
func XRVMRegionFromID(id objc.ID) XRVMRegion {
	return XRVMRegion{objectivec.Object{ID: id}}
}

// Ensure XRVMRegion implements IXRVMRegion.
var _ IXRVMRegion = XRVMRegion{}

// An interface definition for the [XRVMRegion] class.
//
// # Methods
//
//   - [IXRVMRegion._setResidentDirtySwappedSpeculative]
//   - [IXRVMRegion.CurrentProtection]
//   - [IXRVMRegion.DirtySize]
//   - [IXRVMRegion.DisplayPath]
//   - [IXRVMRegion.DisplayType]
//   - [IXRVMRegion.EncodeWithCoder]
//   - [IXRVMRegion.IsAdjacentTo]
//   - [IXRVMRegion.IsNullRegion]
//   - [IXRVMRegion.IsSubmapRegion]
//   - [IXRVMRegion.Location]
//   - [IXRVMRegion.MatchesAddrSizeRegionInfo]
//   - [IXRVMRegion.MaxProtection]
//   - [IXRVMRegion.PageSize]
//   - [IXRVMRegion.SetPageSize]
//   - [IXRVMRegion.Path]
//   - [IXRVMRegion.RegionMatch]
//   - [IXRVMRegion.ResidentSize]
//   - [IXRVMRegion.SetAddressSize]
//   - [IXRVMRegion.SetPathType]
//   - [IXRVMRegion.SwappedSize]
//   - [IXRVMRegion.Tag]
//   - [IXRVMRegion.Type]
//   - [IXRVMRegion.TypeMatches]
//   - [IXRVMRegion.VirtualPages]
//   - [IXRVMRegion.VirtualSize]
//   - [IXRVMRegion.InitWithAddressSizeRegionInfo]
//   - [IXRVMRegion.InitWithCoder]
type IXRVMRegion interface {
	objectivec.IObject

	// Topic: Methods

	_setResidentDirtySwappedSpeculative(resident uint32, dirty uint32, swapped uint32, speculative uint32)
	CurrentProtection() int32
	DirtySize() uint64
	DisplayPath() objectivec.IObject
	DisplayType() objectivec.IObject
	EncodeWithCoder(coder foundation.INSCoder)
	IsAdjacentTo(to objectivec.IObject) bool
	IsNullRegion() bool
	IsSubmapRegion() bool
	Location() uint64
	MatchesAddrSizeRegionInfo(addr uint64, size uint64, info *VmRegionSubmapInfo64) bool
	MaxProtection() int32
	PageSize() uint64
	SetPageSize(value uint64)
	Path() objectivec.IObject
	RegionMatch(match objectivec.IObject) bool
	ResidentSize() uint64
	SetAddressSize(address uint64, size uint64)
	SetPathType(path objectivec.IObject, type_ objectivec.IObject)
	SwappedSize() uint64
	Tag() byte
	Type() objectivec.IObject
	TypeMatches(matches objectivec.IObject) bool
	VirtualPages() uint32
	VirtualSize() uint64
	InitWithAddressSizeRegionInfo(address uint64, size uint64, info *VmRegionSubmapInfo64) XRVMRegion
	InitWithCoder(coder foundation.INSCoder) XRVMRegion
}

// Init initializes the instance.
func (x XRVMRegion) Init() XRVMRegion {
	rv := objc.SendIfResponds[XRVMRegion](x.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (x XRVMRegion) Autorelease() XRVMRegion {
	rv := objc.SendIfResponds[XRVMRegion](x.ID, objc.Sel("autorelease"))
	return rv
}

// NewXRVMRegion creates a new XRVMRegion instance.
func NewXRVMRegion() XRVMRegion {
	class := getXRVMRegionClass()
	rv := objc.SendIfResponds[XRVMRegion](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewXRVMRegionWithAddressSizeRegionInfo(address uint64, size uint64, info *VmRegionSubmapInfo64) XRVMRegion {
	instance := getXRVMRegionClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithAddress:size:regionInfo:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return XRVMRegion{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithAddress:size:regionInfo:"), address, size, unsafe.Pointer(info))
	return XRVMRegionFromID(rv)
}

func NewXRVMRegionWithCoder(coder objectivec.IObject) XRVMRegion {
	instance := getXRVMRegionClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return XRVMRegion{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return XRVMRegionFromID(rv)
}

func (x XRVMRegion) _setResidentDirtySwappedSpeculative(resident uint32, dirty uint32, swapped uint32, speculative uint32) {
	objc.SendIfResponds[struct{}](x.ID, objc.Sel("_setResident:dirty:swapped:speculative:"), resident, dirty, swapped, speculative)
}

// SetResidentDirtySwappedSpeculative is an exported wrapper for the private method _setResidentDirtySwappedSpeculative.
func (x XRVMRegion) SetResidentDirtySwappedSpeculative(resident uint32, dirty uint32, swapped uint32, speculative uint32) error {
	if !objc.RespondsToSelector(x.ID, objc.Sel("_setResident:dirty:swapped:speculative:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_setResident:dirty:swapped:speculative:"}
		return err
	}
	x._setResidentDirtySwappedSpeculative(resident, dirty, swapped, speculative)
	return nil
}

// CanSetResidentDirtySwappedSpeculative reports whether the receiver responds to the private selector _setResident:dirty:swapped:speculative:.
func (x XRVMRegion) CanSetResidentDirtySwappedSpeculative() bool {
	return objc.RespondsToSelector(x.ID, objc.Sel("_setResident:dirty:swapped:speculative:"))
}
func (x XRVMRegion) CurrentProtection() int32 {
	rv := objc.SendIfResponds[int32](x.ID, objc.Sel("currentProtection"))
	return rv
}
func (x XRVMRegion) DirtySize() uint64 {
	rv := objc.SendIfResponds[uint64](x.ID, objc.Sel("dirtySize"))
	return rv
}
func (x XRVMRegion) DisplayPath() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](x.ID, objc.Sel("displayPath"))
	return objectivec.Object{ID: rv}
}
func (x XRVMRegion) DisplayType() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](x.ID, objc.Sel("displayType"))
	return objectivec.Object{ID: rv}
}
func (x XRVMRegion) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[struct{}](x.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (x XRVMRegion) IsAdjacentTo(to objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](x.ID, objc.Sel("isAdjacentTo:"), to)
	return rv
}
func (x XRVMRegion) IsNullRegion() bool {
	rv := objc.SendIfResponds[bool](x.ID, objc.Sel("isNullRegion"))
	return rv
}
func (x XRVMRegion) IsSubmapRegion() bool {
	rv := objc.SendIfResponds[bool](x.ID, objc.Sel("isSubmapRegion"))
	return rv
}
func (x XRVMRegion) Location() uint64 {
	rv := objc.SendIfResponds[uint64](x.ID, objc.Sel("location"))
	return rv
}
func (x XRVMRegion) MatchesAddrSizeRegionInfo(addr uint64, size uint64, info *VmRegionSubmapInfo64) bool {
	rv := objc.SendIfResponds[bool](x.ID, objc.Sel("matchesAddr:size:regionInfo:"), addr, size, unsafe.Pointer(info))
	return rv
}
func (x XRVMRegion) MaxProtection() int32 {
	rv := objc.SendIfResponds[int32](x.ID, objc.Sel("maxProtection"))
	return rv
}
func (x XRVMRegion) Path() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](x.ID, objc.Sel("path"))
	return objectivec.Object{ID: rv}
}
func (x XRVMRegion) RegionMatch(match objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](x.ID, objc.Sel("regionMatch:"), match)
	return rv
}
func (x XRVMRegion) ResidentSize() uint64 {
	rv := objc.SendIfResponds[uint64](x.ID, objc.Sel("residentSize"))
	return rv
}
func (x XRVMRegion) SetAddressSize(address uint64, size uint64) {
	objc.SendIfResponds[struct{}](x.ID, objc.Sel("setAddress:size:"), address, size)
}
func (x XRVMRegion) SetPathType(path objectivec.IObject, type_ objectivec.IObject) {
	objc.SendIfResponds[struct{}](x.ID, objc.Sel("setPath:type:"), path, type_)
}
func (x XRVMRegion) SwappedSize() uint64 {
	rv := objc.SendIfResponds[uint64](x.ID, objc.Sel("swappedSize"))
	return rv
}
func (x XRVMRegion) Tag() byte {
	rv := objc.SendIfResponds[byte](x.ID, objc.Sel("tag"))
	return rv
}
func (x XRVMRegion) Type() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](x.ID, objc.Sel("type"))
	return objectivec.Object{ID: rv}
}
func (x XRVMRegion) TypeMatches(matches objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](x.ID, objc.Sel("typeMatches:"), matches)
	return rv
}
func (x XRVMRegion) VirtualPages() uint32 {
	rv := objc.SendIfResponds[uint32](x.ID, objc.Sel("virtualPages"))
	return rv
}
func (x XRVMRegion) VirtualSize() uint64 {
	rv := objc.SendIfResponds[uint64](x.ID, objc.Sel("virtualSize"))
	return rv
}
func (x XRVMRegion) InitWithAddressSizeRegionInfo(address uint64, size uint64, info *VmRegionSubmapInfo64) XRVMRegion {
	rv := objc.SendIfResponds[XRVMRegion](x.ID, objc.Sel("initWithAddress:size:regionInfo:"), address, size, unsafe.Pointer(info))
	return rv
}
func (x XRVMRegion) InitWithCoder(coder foundation.INSCoder) XRVMRegion {
	rv := objc.SendIfResponds[XRVMRegion](x.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}

func (_XRVMRegionClass XRVMRegionClass) RegionIndexInArrayForAddress(array objectivec.IObject, address uint64) uint64 {
	rv := objc.SendIfResponds[uint64](objc.ID(_XRVMRegionClass.class), objc.Sel("regionIndexInArray:forAddress:"), array, address)
	return rv
}
func (_XRVMRegionClass XRVMRegionClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_XRVMRegionClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

func (x XRVMRegion) PageSize() uint64 {
	rv := objc.SendIfResponds[uint64](x.ID, objc.Sel("pageSize"))
	return rv
}
func (x XRVMRegion) SetPageSize(value uint64) {
	objc.SendIfResponds[struct{}](x.ID, objc.Sel("setPageSize:"), value)
}
