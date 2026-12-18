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
//   - [DvtVMUVMRegion.AddInfoFromRegion]
//   - [DvtVMUVMRegion.Address]
//   - [DvtVMUVMRegion.BreakAtLength]
//   - [DvtVMUVMRegion.DescriptionWithOptionsMaximumLength]
//   - [DvtVMUVMRegion.DescriptionWithOptionsMaximumLengthMemorySizeDivisorHasFractionalPageSizes]
//   - [DvtVMUVMRegion.DirtyLength]
//   - [DvtVMUVMRegion.DirtyLengthIgnoringPurgeable]
//   - [DvtVMUVMRegion.FixNonEmptyMallocRegionType]
//   - [DvtVMUVMRegion.GetVMRegionAttributeStatusData]
//   - [DvtVMUVMRegion.GetVMRegionDataWithSimpleSerializer]
//   - [DvtVMUVMRegion.GetVMRegionDataExtra]
//   - [DvtVMUVMRegion.GetVMRegionExclaveFlagsData]
//   - [DvtVMUVMRegion.HasSameInfoAsRegion]
//   - [DvtVMUVMRegion.IgnoreRegionDuringScanning]
//   - [DvtVMUVMRegion.IsActivityTracing]
//   - [DvtVMUVMRegion.IsAnalysisToolRegion]
//   - [DvtVMUVMRegion.IsBlockTrampolineData]
//   - [DvtVMUVMRegion.IsDyldPrivateMemory]
//   - [DvtVMUVMRegion.IsIOSurface]
//   - [DvtVMUVMRegion.IsJavascriptJitExecutableAllocator]
//   - [DvtVMUVMRegion.IsKernelPageTableMemory]
//   - [DvtVMUVMRegion.IsMallocHeapRelated]
//   - [DvtVMUVMRegion.IsMappedFile]
//   - [DvtVMUVMRegion.IsNullRegion]
//   - [DvtVMUVMRegion.IsOSAllocOnce]
//   - [DvtVMUVMRegion.IsOwnedUnmappedMemory]
//   - [DvtVMUVMRegion.IsRootRegion]
//   - [DvtVMUVMRegion.IsSQLite]
//   - [DvtVMUVMRegion.IsSanitizer]
//   - [DvtVMUVMRegion.IsSpecialPhysFootprintRegion]
//   - [DvtVMUVMRegion.IsStack]
//   - [DvtVMUVMRegion.IsSubmap]
//   - [DvtVMUVMRegion.IsTCMalloc]
//   - [DvtVMUVMRegion.IsUnsharedPmap]
//   - [DvtVMUVMRegion.IsUntaggedRegion]
//   - [DvtVMUVMRegion.IsWired]
//   - [DvtVMUVMRegion.Length]
//   - [DvtVMUVMRegion.MaxProtection]
//   - [DvtVMUVMRegion.Path]
//   - [DvtVMUVMRegion.Protection]
//   - [DvtVMUVMRegion.Range]
//   - [DvtVMUVMRegion.SetAsMallocRegion]
//   - [DvtVMUVMRegion.SetVMRegionAttributeStatusData]
//   - [DvtVMUVMRegion.SetVMRegionDataExtra]
//   - [DvtVMUVMRegion.SetVMRegionExclaveFlagsData]
//   - [DvtVMUVMRegion.SplitOutRangeFromRegionIndexRegionsNewZoneNameReason]
//   - [DvtVMUVMRegion.Type]
//   - [DvtVMUVMRegion.WillNotHoldPointers]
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
//   - [IDvtVMUVMRegion.AddInfoFromRegion]
//   - [IDvtVMUVMRegion.Address]
//   - [IDvtVMUVMRegion.BreakAtLength]
//   - [IDvtVMUVMRegion.DescriptionWithOptionsMaximumLength]
//   - [IDvtVMUVMRegion.DescriptionWithOptionsMaximumLengthMemorySizeDivisorHasFractionalPageSizes]
//   - [IDvtVMUVMRegion.DirtyLength]
//   - [IDvtVMUVMRegion.DirtyLengthIgnoringPurgeable]
//   - [IDvtVMUVMRegion.FixNonEmptyMallocRegionType]
//   - [IDvtVMUVMRegion.GetVMRegionAttributeStatusData]
//   - [IDvtVMUVMRegion.GetVMRegionDataWithSimpleSerializer]
//   - [IDvtVMUVMRegion.GetVMRegionDataExtra]
//   - [IDvtVMUVMRegion.GetVMRegionExclaveFlagsData]
//   - [IDvtVMUVMRegion.HasSameInfoAsRegion]
//   - [IDvtVMUVMRegion.IgnoreRegionDuringScanning]
//   - [IDvtVMUVMRegion.IsActivityTracing]
//   - [IDvtVMUVMRegion.IsAnalysisToolRegion]
//   - [IDvtVMUVMRegion.IsBlockTrampolineData]
//   - [IDvtVMUVMRegion.IsDyldPrivateMemory]
//   - [IDvtVMUVMRegion.IsIOSurface]
//   - [IDvtVMUVMRegion.IsJavascriptJitExecutableAllocator]
//   - [IDvtVMUVMRegion.IsKernelPageTableMemory]
//   - [IDvtVMUVMRegion.IsMallocHeapRelated]
//   - [IDvtVMUVMRegion.IsMappedFile]
//   - [IDvtVMUVMRegion.IsNullRegion]
//   - [IDvtVMUVMRegion.IsOSAllocOnce]
//   - [IDvtVMUVMRegion.IsOwnedUnmappedMemory]
//   - [IDvtVMUVMRegion.IsRootRegion]
//   - [IDvtVMUVMRegion.IsSQLite]
//   - [IDvtVMUVMRegion.IsSanitizer]
//   - [IDvtVMUVMRegion.IsSpecialPhysFootprintRegion]
//   - [IDvtVMUVMRegion.IsStack]
//   - [IDvtVMUVMRegion.IsSubmap]
//   - [IDvtVMUVMRegion.IsTCMalloc]
//   - [IDvtVMUVMRegion.IsUnsharedPmap]
//   - [IDvtVMUVMRegion.IsUntaggedRegion]
//   - [IDvtVMUVMRegion.IsWired]
//   - [IDvtVMUVMRegion.Length]
//   - [IDvtVMUVMRegion.MaxProtection]
//   - [IDvtVMUVMRegion.Path]
//   - [IDvtVMUVMRegion.Protection]
//   - [IDvtVMUVMRegion.Range]
//   - [IDvtVMUVMRegion.SetAsMallocRegion]
//   - [IDvtVMUVMRegion.SetVMRegionAttributeStatusData]
//   - [IDvtVMUVMRegion.SetVMRegionDataExtra]
//   - [IDvtVMUVMRegion.SetVMRegionExclaveFlagsData]
//   - [IDvtVMUVMRegion.SplitOutRangeFromRegionIndexRegionsNewZoneNameReason]
//   - [IDvtVMUVMRegion.Type]
//   - [IDvtVMUVMRegion.WillNotHoldPointers]
//   - [IDvtVMUVMRegion.InitWithVMRegionDataEncodedVersionSimpleSerializerError]
type IDvtVMUVMRegion interface {
	objectivec.IObject

	// Topic: Methods

	AddInfoFromRegion(region objectivec.IObject)
	Address() uint64
	BreakAtLength(length uint64) objectivec.IObject
	DescriptionWithOptionsMaximumLength(options uint64, length uint64) objectivec.IObject
	DescriptionWithOptionsMaximumLengthMemorySizeDivisorHasFractionalPageSizes(options uint64, length uint64, divisor uint32, sizes bool) objectivec.IObject
	DirtyLength() uint64
	DirtyLengthIgnoringPurgeable() uint64
	FixNonEmptyMallocRegionType()
	GetVMRegionAttributeStatusData(data *VMUVMRegionAttributeStatusData)
	GetVMRegionDataWithSimpleSerializer(data *VMUVMRegionData, serializer objectivec.IObject)
	GetVMRegionDataExtra(extra *VMUVMRegionDataExtra)
	GetVMRegionExclaveFlagsData(data *VMUVMRegionExclaveFlagsData)
	HasSameInfoAsRegion(region objectivec.IObject) bool
	IgnoreRegionDuringScanning() bool
	IsActivityTracing() bool
	IsAnalysisToolRegion() bool
	IsBlockTrampolineData() bool
	IsDyldPrivateMemory() bool
	IsIOSurface() bool
	IsJavascriptJitExecutableAllocator() bool
	IsKernelPageTableMemory() bool
	IsMallocHeapRelated() bool
	IsMappedFile() bool
	IsNullRegion() bool
	IsOSAllocOnce() bool
	IsOwnedUnmappedMemory() bool
	IsRootRegion() bool
	IsSQLite() bool
	IsSanitizer() bool
	IsSpecialPhysFootprintRegion() bool
	IsStack() bool
	IsSubmap() bool
	IsTCMalloc() bool
	IsUnsharedPmap() bool
	IsUntaggedRegion() bool
	IsWired() bool
	Length() uint64
	MaxProtection() uint32
	Path() objectivec.IObject
	Protection() uint32
	Range() VMURange
	SetAsMallocRegion()
	SetVMRegionAttributeStatusData(data *VMUVMRegionAttributeStatusData)
	SetVMRegionDataExtra(extra *VMUVMRegionDataExtra)
	SetVMRegionExclaveFlagsData(data *VMUVMRegionExclaveFlagsData)
	SplitOutRangeFromRegionIndexRegionsNewZoneNameReason(range_ VMURange, index uint64, regions objectivec.IObject, name objectivec.IObject, reason objectivec.IObject) objectivec.IObject
	Type() objectivec.IObject
	WillNotHoldPointers() bool
	InitWithVMRegionDataEncodedVersionSimpleSerializerError(data *VMUVMRegionData, version int64, serializer objectivec.IObject) (DvtVMUVMRegion, error)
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

func NewDvtVMUVMRegionWithVMRegionDataEncodedVersionSimpleSerializerError(data *VMUVMRegionData, version int64, serializer objectivec.IObject) (DvtVMUVMRegion, error) {
	var errorPtr objc.ID
	instance := getDvtVMUVMRegionClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithVMRegionData:encodedVersion:simpleSerializer:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUVMRegion{}, &objc.UnrecognizedSelectorError{Selector: "initWithVMRegionData:encodedVersion:simpleSerializer:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithVMRegionData:encodedVersion:simpleSerializer:error:"), unsafe.Pointer(data), version, serializer, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return DvtVMUVMRegion{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return DvtVMUVMRegion{}, objc.ErrInitFailed
	}
	return DvtVMUVMRegionFromID(rv), nil
}

func (d DvtVMUVMRegion) AddInfoFromRegion(region objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("addInfoFromRegion:"), region)
}
func (d DvtVMUVMRegion) Address() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("address"))
	return rv
}
func (d DvtVMUVMRegion) BreakAtLength(length uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("breakAtLength:"), length)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUVMRegion) DescriptionWithOptionsMaximumLength(options uint64, length uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("descriptionWithOptions:maximumLength:"), options, length)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUVMRegion) DescriptionWithOptionsMaximumLengthMemorySizeDivisorHasFractionalPageSizes(options uint64, length uint64, divisor uint32, sizes bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("descriptionWithOptions:maximumLength:memorySizeDivisor:hasFractionalPageSizes:"), options, length, divisor, sizes)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUVMRegion) DirtyLength() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("dirtyLength"))
	return rv
}
func (d DvtVMUVMRegion) DirtyLengthIgnoringPurgeable() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("dirtyLengthIgnoringPurgeable"))
	return rv
}
func (d DvtVMUVMRegion) FixNonEmptyMallocRegionType() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("fixNonEmptyMallocRegionType"))
}
func (d DvtVMUVMRegion) GetVMRegionAttributeStatusData(data *VMUVMRegionAttributeStatusData) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("getVMRegionAttributeStatusData:"), unsafe.Pointer(data))
}
func (d DvtVMUVMRegion) GetVMRegionDataWithSimpleSerializer(data *VMUVMRegionData, serializer objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("getVMRegionData:withSimpleSerializer:"), unsafe.Pointer(data), serializer)
}
func (d DvtVMUVMRegion) GetVMRegionDataExtra(extra *VMUVMRegionDataExtra) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("getVMRegionDataExtra:"), unsafe.Pointer(extra))
}
func (d DvtVMUVMRegion) GetVMRegionExclaveFlagsData(data *VMUVMRegionExclaveFlagsData) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("getVMRegionExclaveFlagsData:"), unsafe.Pointer(data))
}
func (d DvtVMUVMRegion) HasSameInfoAsRegion(region objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("hasSameInfoAsRegion:"), region)
	return rv
}
func (d DvtVMUVMRegion) IgnoreRegionDuringScanning() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("ignoreRegionDuringScanning"))
	return rv
}
func (d DvtVMUVMRegion) IsActivityTracing() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isActivityTracing"))
	return rv
}
func (d DvtVMUVMRegion) IsAnalysisToolRegion() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isAnalysisToolRegion"))
	return rv
}
func (d DvtVMUVMRegion) IsBlockTrampolineData() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isBlockTrampolineData"))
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
func (d DvtVMUVMRegion) IsJavascriptJitExecutableAllocator() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isJavascriptJitExecutableAllocator"))
	return rv
}
func (d DvtVMUVMRegion) IsKernelPageTableMemory() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isKernelPageTableMemory"))
	return rv
}
func (d DvtVMUVMRegion) IsMallocHeapRelated() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isMallocHeapRelated"))
	return rv
}
func (d DvtVMUVMRegion) IsMappedFile() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isMappedFile"))
	return rv
}
func (d DvtVMUVMRegion) IsNullRegion() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isNullRegion"))
	return rv
}
func (d DvtVMUVMRegion) IsOSAllocOnce() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isOSAllocOnce"))
	return rv
}
func (d DvtVMUVMRegion) IsOwnedUnmappedMemory() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isOwnedUnmappedMemory"))
	return rv
}
func (d DvtVMUVMRegion) IsRootRegion() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isRootRegion"))
	return rv
}
func (d DvtVMUVMRegion) IsSQLite() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isSQLite"))
	return rv
}
func (d DvtVMUVMRegion) IsSanitizer() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isSanitizer"))
	return rv
}
func (d DvtVMUVMRegion) IsSpecialPhysFootprintRegion() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isSpecialPhysFootprintRegion"))
	return rv
}
func (d DvtVMUVMRegion) IsStack() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isStack"))
	return rv
}
func (d DvtVMUVMRegion) IsSubmap() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isSubmap"))
	return rv
}
func (d DvtVMUVMRegion) IsTCMalloc() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isTCMalloc"))
	return rv
}
func (d DvtVMUVMRegion) IsUnsharedPmap() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isUnsharedPmap"))
	return rv
}
func (d DvtVMUVMRegion) IsUntaggedRegion() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isUntaggedRegion"))
	return rv
}
func (d DvtVMUVMRegion) IsWired() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isWired"))
	return rv
}
func (d DvtVMUVMRegion) Length() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("length"))
	return rv
}
func (d DvtVMUVMRegion) MaxProtection() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("maxProtection"))
	return rv
}
func (d DvtVMUVMRegion) Path() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("path"))
	return objectivec.Object{ID: rv}
}
func (d DvtVMUVMRegion) Protection() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("protection"))
	return rv
}
func (d DvtVMUVMRegion) Range() VMURange {
	rv := objc.SendIfResponds[VMURange](d.ID, objc.Sel("range"))
	return VMURange(rv)
}
func (d DvtVMUVMRegion) SetAsMallocRegion() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setAsMallocRegion"))
}
func (d DvtVMUVMRegion) SetVMRegionAttributeStatusData(data *VMUVMRegionAttributeStatusData) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setVMRegionAttributeStatusData:"), unsafe.Pointer(data))
}
func (d DvtVMUVMRegion) SetVMRegionDataExtra(extra *VMUVMRegionDataExtra) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setVMRegionDataExtra:"), unsafe.Pointer(extra))
}
func (d DvtVMUVMRegion) SetVMRegionExclaveFlagsData(data *VMUVMRegionExclaveFlagsData) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setVMRegionExclaveFlagsData:"), unsafe.Pointer(data))
}
func (d DvtVMUVMRegion) SplitOutRangeFromRegionIndexRegionsNewZoneNameReason(range_ VMURange, index uint64, regions objectivec.IObject, name objectivec.IObject, reason objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("splitOutRange:fromRegionIndex:regions:newZoneName:reason:"), range_, index, regions, name, reason)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUVMRegion) Type() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("type"))
	return objectivec.Object{ID: rv}
}
func (d DvtVMUVMRegion) WillNotHoldPointers() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("willNotHoldPointers"))
	return rv
}
func (d DvtVMUVMRegion) InitWithVMRegionDataEncodedVersionSimpleSerializerError(data *VMUVMRegionData, version int64, serializer objectivec.IObject) (DvtVMUVMRegion, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("initWithVMRegionData:encodedVersion:simpleSerializer:error:"), unsafe.Pointer(data), version, serializer, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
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
