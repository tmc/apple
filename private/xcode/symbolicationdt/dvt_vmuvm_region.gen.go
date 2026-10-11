// Code generated from Apple documentation for symbolicationdt. DO NOT EDIT.

package symbolicationdt

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DvtVMUVMRegion] class.
var (
	_DvtVMUVMRegionClass     DvtVMUVMRegionClass
	_DvtVMUVMRegionClassOnce sync.Once
)

func getDvtVMUVMRegionClass() DvtVMUVMRegionClass {
	_DvtVMUVMRegionClassOnce.Do(func() {
		_DvtVMUVMRegionClass = DvtVMUVMRegionClass{class: objc.GetClass("DVT_VMUVMRegion")}
	})
	return _DvtVMUVMRegionClass
}

// GetDvtVMUVMRegionClass returns the class object for DVT_VMUVMRegion.
func GetDvtVMUVMRegionClass() DvtVMUVMRegionClass {
	return getDvtVMUVMRegionClass()
}

type DvtVMUVMRegionClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DvtVMUVMRegionClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DvtVMUVMRegionClass) Alloc() DvtVMUVMRegion {
	rv := objc.SendIfResponds[DvtVMUVMRegion](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DvtVMUVMRegion.SetVMRegionDataExtra]
//   - [DvtVMUVMRegion.SetVMRegionExclaveFlagsData]
//   - [DvtVMUVMRegion.SetVMRegionAttributeStatusData]
//   - [DvtVMUVMRegion.GetVMRegionDataWithSimpleSerializer]
//   - [DvtVMUVMRegion.GetVMRegionDataExtra]
//   - [DvtVMUVMRegion.GetVMRegionExclaveFlagsData]
//   - [DvtVMUVMRegion.GetVMRegionAttributeStatusData]
//   - [DvtVMUVMRegion.DescriptionWithOptionsMaximumLength]
//   - [DvtVMUVMRegion.IsMappedFile]
//   - [DvtVMUVMRegion.IsDyldPrivateMemory]
//   - [DvtVMUVMRegion.IsIOSurface]
//   - [DvtVMUVMRegion.IsOwnedUnmappedMemory]
//   - [DvtVMUVMRegion.IsKernelPageTableMemory]
//   - [DvtVMUVMRegion.IsSanitizer]
//   - [DvtVMUVMRegion.IsUnsharedPmap]
//   - [DvtVMUVMRegion.IsAnalysisToolRegion]
//   - [DvtVMUVMRegion.IsMallocHeapRelated]
//   - [DvtVMUVMRegion.SetAsMallocRegion]
//   - [DvtVMUVMRegion.IgnoreRegionDuringScanning]
//   - [DvtVMUVMRegion.WillNotHoldPointers]
//   - [DvtVMUVMRegion.IsActivityTracing]
//   - [DvtVMUVMRegion.IsFoundation]
//   - [DvtVMUVMRegion.IsJavascriptJitExecutableAllocator]
//   - [DvtVMUVMRegion.DescriptionWithOptionsMaximumLengthMemorySizeDivisorHasFractionalPageSizes]
//   - [DvtVMUVMRegion.Range]
//   - [DvtVMUVMRegion.Address]
//   - [DvtVMUVMRegion.Length]
//   - [DvtVMUVMRegion.Type]
//   - [DvtVMUVMRegion.Path]
//   - [DvtVMUVMRegion.Protection]
//   - [DvtVMUVMRegion.MaxProtection]
//   - [DvtVMUVMRegion.IsReadonlyAndClean]
//   - [DvtVMUVMRegion.IsSubmap]
//   - [DvtVMUVMRegion.IsWired]
//   - [DvtVMUVMRegion.IsTPRO]
//   - [DvtVMUVMRegion.IsJIT]
//   - [DvtVMUVMRegion.DirtyLength]
//   - [DvtVMUVMRegion.IsUntaggedRegion]
//   - [DvtVMUVMRegion.IsStack]
//   - [DvtVMUVMRegion.IsRootRegion]
//   - [DvtVMUVMRegion.IsSpecialPhysFootprintRegion]
//   - [DvtVMUVMRegion.IsNullRegion]
//   - [DvtVMUVMRegion.HasSameInfoAsRegion]
//   - [DvtVMUVMRegion.AddInfoFromRegion]
//   - [DvtVMUVMRegion.BreakAtLength]
//   - [DvtVMUVMRegion.SplitOutRangeFromRegionIndexRegionsNewZoneNameReason]
//   - [DvtVMUVMRegion.FixNonEmptyMallocRegionType]
//   - [DvtVMUVMRegion.InitWithVMRegionDataEncodedVersionSimpleSerializerError]
type DvtVMUVMRegion struct {
	objectivec.Object
}

// DvtVMUVMRegionFromID constructs a [DvtVMUVMRegion] from an objc.ID.
func DvtVMUVMRegionFromID(id objc.ID) DvtVMUVMRegion {
	return DvtVMUVMRegion{objectivec.Object{ID: id}}
}

// DVT_VMUVMRegionFromID is an alias for [DvtVMUVMRegionFromID] for cross-framework compatibility.
func DVT_VMUVMRegionFromID(id objc.ID) DvtVMUVMRegion { return DvtVMUVMRegionFromID(id) }

// Ensure DvtVMUVMRegion implements IDvtVMUVMRegion.
var _ IDvtVMUVMRegion = DvtVMUVMRegion{}

// An interface definition for the [DvtVMUVMRegion] class.
//
// # Methods
//
//   - [IDvtVMUVMRegion.SetVMRegionDataExtra]
//   - [IDvtVMUVMRegion.SetVMRegionExclaveFlagsData]
//   - [IDvtVMUVMRegion.SetVMRegionAttributeStatusData]
//   - [IDvtVMUVMRegion.GetVMRegionDataWithSimpleSerializer]
//   - [IDvtVMUVMRegion.GetVMRegionDataExtra]
//   - [IDvtVMUVMRegion.GetVMRegionExclaveFlagsData]
//   - [IDvtVMUVMRegion.GetVMRegionAttributeStatusData]
//   - [IDvtVMUVMRegion.DescriptionWithOptionsMaximumLength]
//   - [IDvtVMUVMRegion.IsMappedFile]
//   - [IDvtVMUVMRegion.IsDyldPrivateMemory]
//   - [IDvtVMUVMRegion.IsIOSurface]
//   - [IDvtVMUVMRegion.IsOwnedUnmappedMemory]
//   - [IDvtVMUVMRegion.IsKernelPageTableMemory]
//   - [IDvtVMUVMRegion.IsSanitizer]
//   - [IDvtVMUVMRegion.IsUnsharedPmap]
//   - [IDvtVMUVMRegion.IsAnalysisToolRegion]
//   - [IDvtVMUVMRegion.IsMallocHeapRelated]
//   - [IDvtVMUVMRegion.SetAsMallocRegion]
//   - [IDvtVMUVMRegion.IgnoreRegionDuringScanning]
//   - [IDvtVMUVMRegion.WillNotHoldPointers]
//   - [IDvtVMUVMRegion.IsActivityTracing]
//   - [IDvtVMUVMRegion.IsFoundation]
//   - [IDvtVMUVMRegion.IsJavascriptJitExecutableAllocator]
//   - [IDvtVMUVMRegion.DescriptionWithOptionsMaximumLengthMemorySizeDivisorHasFractionalPageSizes]
//   - [IDvtVMUVMRegion.Range]
//   - [IDvtVMUVMRegion.Address]
//   - [IDvtVMUVMRegion.Length]
//   - [IDvtVMUVMRegion.Type]
//   - [IDvtVMUVMRegion.Path]
//   - [IDvtVMUVMRegion.Protection]
//   - [IDvtVMUVMRegion.MaxProtection]
//   - [IDvtVMUVMRegion.IsReadonlyAndClean]
//   - [IDvtVMUVMRegion.IsSubmap]
//   - [IDvtVMUVMRegion.IsWired]
//   - [IDvtVMUVMRegion.IsTPRO]
//   - [IDvtVMUVMRegion.IsJIT]
//   - [IDvtVMUVMRegion.DirtyLength]
//   - [IDvtVMUVMRegion.IsUntaggedRegion]
//   - [IDvtVMUVMRegion.IsStack]
//   - [IDvtVMUVMRegion.IsRootRegion]
//   - [IDvtVMUVMRegion.IsSpecialPhysFootprintRegion]
//   - [IDvtVMUVMRegion.IsNullRegion]
//   - [IDvtVMUVMRegion.HasSameInfoAsRegion]
//   - [IDvtVMUVMRegion.AddInfoFromRegion]
//   - [IDvtVMUVMRegion.BreakAtLength]
//   - [IDvtVMUVMRegion.SplitOutRangeFromRegionIndexRegionsNewZoneNameReason]
//   - [IDvtVMUVMRegion.FixNonEmptyMallocRegionType]
//   - [IDvtVMUVMRegion.InitWithVMRegionDataEncodedVersionSimpleSerializerError]
type IDvtVMUVMRegion interface {
	objectivec.IObject

	// Topic: Methods

	SetVMRegionDataExtra(extra *uintptr)
	SetVMRegionExclaveFlagsData(data *uintptr)
	SetVMRegionAttributeStatusData(data *uintptr)
	GetVMRegionDataWithSimpleSerializer(data *uintptr, serializer objectivec.IObject)
	GetVMRegionDataExtra(extra *uintptr)
	GetVMRegionExclaveFlagsData(data *uintptr)
	GetVMRegionAttributeStatusData(data *uintptr)
	DescriptionWithOptionsMaximumLength(options uint64, length uint64) objectivec.IObject
	IsMappedFile() bool
	IsDyldPrivateMemory() bool
	IsIOSurface() bool
	IsOwnedUnmappedMemory() bool
	IsKernelPageTableMemory() bool
	IsSanitizer() bool
	IsUnsharedPmap() bool
	IsAnalysisToolRegion() bool
	IsMallocHeapRelated() bool
	SetAsMallocRegion()
	IgnoreRegionDuringScanning() bool
	WillNotHoldPointers() bool
	IsActivityTracing() bool
	IsFoundation() bool
	IsJavascriptJitExecutableAllocator() bool
	DescriptionWithOptionsMaximumLengthMemorySizeDivisorHasFractionalPageSizes(options uint64, length uint64, divisor uint32, sizes bool) objectivec.IObject
	Range() unsafe.Pointer
	Address() uint64
	Length() uint64
	Type() objectivec.IObject
	Path() objectivec.IObject
	Protection() uint32
	MaxProtection() uint32
	IsReadonlyAndClean() bool
	IsSubmap() bool
	IsWired() bool
	IsTPRO() bool
	IsJIT() bool
	DirtyLength() uint64
	IsUntaggedRegion() bool
	IsStack() bool
	IsRootRegion() bool
	IsSpecialPhysFootprintRegion() bool
	IsNullRegion() bool
	HasSameInfoAsRegion(region objectivec.IObject) bool
	AddInfoFromRegion(region objectivec.IObject)
	BreakAtLength(length uint64) objectivec.IObject
	SplitOutRangeFromRegionIndexRegionsNewZoneNameReason(range_ unsafe.Pointer, index uint64, regions objectivec.IObject, name objectivec.IObject, reason objectivec.IObject) objectivec.IObject
	FixNonEmptyMallocRegionType()
	InitWithVMRegionDataEncodedVersionSimpleSerializerError(data *uintptr, version int64, serializer objectivec.IObject) (DvtVMUVMRegion, error)
}

// Init initializes the instance.
func (d DvtVMUVMRegion) Init() DvtVMUVMRegion {
	rv := objc.SendIfResponds[DvtVMUVMRegion](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DvtVMUVMRegion) Autorelease() DvtVMUVMRegion {
	rv := objc.SendIfResponds[DvtVMUVMRegion](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDvtVMUVMRegion creates a new DvtVMUVMRegion instance.
func NewDvtVMUVMRegion() DvtVMUVMRegion {
	class := getDvtVMUVMRegionClass()
	rv := objc.SendIfResponds[DvtVMUVMRegion](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDVT_VMUVMRegionWithVMRegionDataEncodedVersionSimpleSerializerError(data *uintptr, version int64, serializer objectivec.IObject) (DvtVMUVMRegion, error) {
	var errorPtr objc.ID
	instance := getDvtVMUVMRegionClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithVMRegionData:encodedVersion:simpleSerializer:error:"), data, version, serializer, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return DvtVMUVMRegion{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return DvtVMUVMRegion{}, objc.ErrInitFailed
	}
	return DvtVMUVMRegionFromID(rv), nil
}

func (d DvtVMUVMRegion) SetVMRegionDataExtra(extra *uintptr) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("setVMRegionDataExtra:"), extra)
}
func (d DvtVMUVMRegion) SetVMRegionExclaveFlagsData(data *uintptr) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("setVMRegionExclaveFlagsData:"), data)
}
func (d DvtVMUVMRegion) SetVMRegionAttributeStatusData(data *uintptr) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("setVMRegionAttributeStatusData:"), data)
}
func (d DvtVMUVMRegion) GetVMRegionDataWithSimpleSerializer(data *uintptr, serializer objectivec.IObject) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("getVMRegionData:withSimpleSerializer:"), data, serializer)
}
func (d DvtVMUVMRegion) GetVMRegionDataExtra(extra *uintptr) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("getVMRegionDataExtra:"), extra)
}
func (d DvtVMUVMRegion) GetVMRegionExclaveFlagsData(data *uintptr) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("getVMRegionExclaveFlagsData:"), data)
}
func (d DvtVMUVMRegion) GetVMRegionAttributeStatusData(data *uintptr) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("getVMRegionAttributeStatusData:"), data)
}
func (d DvtVMUVMRegion) DescriptionWithOptionsMaximumLength(options uint64, length uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("descriptionWithOptions:maximumLength:"), options, length)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUVMRegion) IsMappedFile() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isMappedFile"))
	return rv
}
func (d DvtVMUVMRegion) IsDyldPrivateMemory() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isDyldPrivateMemory"))
	return rv
}
func (d DvtVMUVMRegion) IsIOSurface() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isIOSurface"))
	return rv
}
func (d DvtVMUVMRegion) IsOwnedUnmappedMemory() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isOwnedUnmappedMemory"))
	return rv
}
func (d DvtVMUVMRegion) IsKernelPageTableMemory() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isKernelPageTableMemory"))
	return rv
}
func (d DvtVMUVMRegion) IsSanitizer() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isSanitizer"))
	return rv
}
func (d DvtVMUVMRegion) IsUnsharedPmap() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isUnsharedPmap"))
	return rv
}
func (d DvtVMUVMRegion) IsAnalysisToolRegion() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isAnalysisToolRegion"))
	return rv
}
func (d DvtVMUVMRegion) IsMallocHeapRelated() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isMallocHeapRelated"))
	return rv
}
func (d DvtVMUVMRegion) SetAsMallocRegion() {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("setAsMallocRegion"))
}
func (d DvtVMUVMRegion) IgnoreRegionDuringScanning() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("ignoreRegionDuringScanning"))
	return rv
}
func (d DvtVMUVMRegion) WillNotHoldPointers() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("willNotHoldPointers"))
	return rv
}
func (d DvtVMUVMRegion) IsActivityTracing() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isActivityTracing"))
	return rv
}
func (d DvtVMUVMRegion) IsFoundation() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isFoundation"))
	return rv
}
func (d DvtVMUVMRegion) IsJavascriptJitExecutableAllocator() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isJavascriptJitExecutableAllocator"))
	return rv
}
func (d DvtVMUVMRegion) DescriptionWithOptionsMaximumLengthMemorySizeDivisorHasFractionalPageSizes(options uint64, length uint64, divisor uint32, sizes bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("descriptionWithOptions:maximumLength:memorySizeDivisor:hasFractionalPageSizes:"), options, length, divisor, sizes)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUVMRegion) Range() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("range"))
	return rv
}
func (d DvtVMUVMRegion) Address() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("address"))
	return rv
}
func (d DvtVMUVMRegion) Length() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("length"))
	return rv
}
func (d DvtVMUVMRegion) Type() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("type"))
	return objectivec.Object{ID: rv}
}
func (d DvtVMUVMRegion) Path() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("path"))
	return objectivec.Object{ID: rv}
}
func (d DvtVMUVMRegion) Protection() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("protection"))
	return rv
}
func (d DvtVMUVMRegion) MaxProtection() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("maxProtection"))
	return rv
}
func (d DvtVMUVMRegion) IsReadonlyAndClean() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isReadonlyAndClean"))
	return rv
}
func (d DvtVMUVMRegion) IsSubmap() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isSubmap"))
	return rv
}
func (d DvtVMUVMRegion) IsWired() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isWired"))
	return rv
}
func (d DvtVMUVMRegion) IsTPRO() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isTPRO"))
	return rv
}
func (d DvtVMUVMRegion) IsJIT() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isJIT"))
	return rv
}
func (d DvtVMUVMRegion) DirtyLength() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("dirtyLength"))
	return rv
}
func (d DvtVMUVMRegion) IsUntaggedRegion() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isUntaggedRegion"))
	return rv
}
func (d DvtVMUVMRegion) IsStack() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isStack"))
	return rv
}
func (d DvtVMUVMRegion) IsRootRegion() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isRootRegion"))
	return rv
}
func (d DvtVMUVMRegion) IsSpecialPhysFootprintRegion() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isSpecialPhysFootprintRegion"))
	return rv
}
func (d DvtVMUVMRegion) IsNullRegion() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isNullRegion"))
	return rv
}
func (d DvtVMUVMRegion) HasSameInfoAsRegion(region objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("hasSameInfoAsRegion:"), region)
	return rv
}
func (d DvtVMUVMRegion) AddInfoFromRegion(region objectivec.IObject) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("addInfoFromRegion:"), region)
}
func (d DvtVMUVMRegion) BreakAtLength(length uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("breakAtLength:"), length)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUVMRegion) SplitOutRangeFromRegionIndexRegionsNewZoneNameReason(range_ unsafe.Pointer, index uint64, regions objectivec.IObject, name objectivec.IObject, reason objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("splitOutRange:fromRegionIndex:regions:newZoneName:reason:"), range_, index, regions, name, reason)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUVMRegion) FixNonEmptyMallocRegionType() {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("fixNonEmptyMallocRegionType"))
}
func (d DvtVMUVMRegion) InitWithVMRegionDataEncodedVersionSimpleSerializerError(data *uintptr, version int64, serializer objectivec.IObject) (DvtVMUVMRegion, error) {
	var errorPtr objc.ID
	rv := objc.Send[objc.ID](d.ID, objc.Sel("initWithVMRegionData:encodedVersion:simpleSerializer:error:"), data, version, serializer, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return *new(DvtVMUVMRegion), foundation.NSErrorFrom(errorPtr)
	}
	return DvtVMUVMRegionFromID(rv), nil

}

func (_DvtVMUVMRegionClass DvtVMUVMRegionClass) ColumnHeadersWithOptionsMaximumLength(options uint64, length uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_DvtVMUVMRegionClass.class), objc.Sel("columnHeadersWithOptions:maximumLength:"), options, length)
	return objectivec.Object{ID: rv}
}
func (_DvtVMUVMRegionClass DvtVMUVMRegionClass) ColumnHeadersWithOptionsMaximumLengthMemorySizeDivisorHasFractionalPageSizes(options uint64, length uint64, divisor uint32, sizes bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_DvtVMUVMRegionClass.class), objc.Sel("columnHeadersWithOptions:maximumLength:memorySizeDivisor:hasFractionalPageSizes:"), options, length, divisor, sizes)
	return objectivec.Object{ID: rv}
}
