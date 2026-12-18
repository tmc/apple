// Code generated from Apple documentation for symbolication. DO NOT EDIT.

package symbolication

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VMUVMRegion] class.
var (
	_VMUVMRegionClass     VMUVMRegionClass
	_VMUVMRegionClassOnce sync.Once
)

func getVMUVMRegionClass() VMUVMRegionClass {
	_VMUVMRegionClassOnce.Do(func() {
		_VMUVMRegionClass = VMUVMRegionClass{class: objc.GetClass("VMUVMRegion")}
	})
	return _VMUVMRegionClass
}

// GetVMUVMRegionClass returns the class object for VMUVMRegion.
func GetVMUVMRegionClass() VMUVMRegionClass {
	return getVMUVMRegionClass()
}

type VMUVMRegionClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (vc VMUVMRegionClass) Class() objc.Class {
	return vc.class
}

// Alloc allocates memory for a new instance of the class.
func (vc VMUVMRegionClass) Alloc() VMUVMRegion {
	rv := objc.SendIfResponds[VMUVMRegion](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [VMUVMRegion.AddInfoFromRegion]
//   - [VMUVMRegion.Address]
//   - [VMUVMRegion.BreakAtLength]
//   - [VMUVMRegion.DescriptionWithOptionsMaximumLength]
//   - [VMUVMRegion.DescriptionWithOptionsMaximumLengthMemorySizeDivisorHasFractionalPageSizes]
//   - [VMUVMRegion.DirtyLength]
//   - [VMUVMRegion.DirtyLengthIgnoringPurgeable]
//   - [VMUVMRegion.FixNonEmptyMallocRegionType]
//   - [VMUVMRegion.GetVMRegionAttributeStatusData]
//   - [VMUVMRegion.GetVMRegionDataWithSimpleSerializer]
//   - [VMUVMRegion.GetVMRegionDataExtra]
//   - [VMUVMRegion.GetVMRegionExclaveFlagsData]
//   - [VMUVMRegion.HasSameInfoAsRegion]
//   - [VMUVMRegion.IgnoreRegionDuringScanning]
//   - [VMUVMRegion.IsActivityTracing]
//   - [VMUVMRegion.IsAnalysisToolRegion]
//   - [VMUVMRegion.IsBlockTrampolineData]
//   - [VMUVMRegion.IsDyldPrivateMemory]
//   - [VMUVMRegion.IsIOSurface]
//   - [VMUVMRegion.IsJavascriptJitExecutableAllocator]
//   - [VMUVMRegion.IsKernelPageTableMemory]
//   - [VMUVMRegion.IsMallocHeapRelated]
//   - [VMUVMRegion.IsMappedFile]
//   - [VMUVMRegion.IsNullRegion]
//   - [VMUVMRegion.IsOSAllocOnce]
//   - [VMUVMRegion.IsOwnedUnmappedMemory]
//   - [VMUVMRegion.IsRootRegion]
//   - [VMUVMRegion.IsSQLite]
//   - [VMUVMRegion.IsSanitizer]
//   - [VMUVMRegion.IsSpecialPhysFootprintRegion]
//   - [VMUVMRegion.IsStack]
//   - [VMUVMRegion.IsSubmap]
//   - [VMUVMRegion.IsTCMalloc]
//   - [VMUVMRegion.IsUnsharedPmap]
//   - [VMUVMRegion.IsUntaggedRegion]
//   - [VMUVMRegion.IsWired]
//   - [VMUVMRegion.Length]
//   - [VMUVMRegion.MaxProtection]
//   - [VMUVMRegion.Path]
//   - [VMUVMRegion.Protection]
//   - [VMUVMRegion.Range]
//   - [VMUVMRegion.SetAsMallocRegion]
//   - [VMUVMRegion.SetVMRegionAttributeStatusData]
//   - [VMUVMRegion.SetVMRegionDataExtra]
//   - [VMUVMRegion.SetVMRegionExclaveFlagsData]
//   - [VMUVMRegion.SplitOutRangeFromRegionIndexRegionsNewZoneNameReason]
//   - [VMUVMRegion.Type]
//   - [VMUVMRegion.WillNotHoldPointers]
//   - [VMUVMRegion.InitWithVMRegionDataEncodedVersionSimpleSerializerError]
type VMUVMRegion struct {
	objectivec.Object
}

// VMUVMRegionFromID constructs a [VMUVMRegion] from an objc.ID.
func VMUVMRegionFromID(id objc.ID) VMUVMRegion {
	return VMUVMRegion{objectivec.Object{ID: id}}
}

// Ensure VMUVMRegion implements IVMUVMRegion.
var _ IVMUVMRegion = VMUVMRegion{}

// An interface definition for the [VMUVMRegion] class.
//
// # Methods
//
//   - [IVMUVMRegion.AddInfoFromRegion]
//   - [IVMUVMRegion.Address]
//   - [IVMUVMRegion.BreakAtLength]
//   - [IVMUVMRegion.DescriptionWithOptionsMaximumLength]
//   - [IVMUVMRegion.DescriptionWithOptionsMaximumLengthMemorySizeDivisorHasFractionalPageSizes]
//   - [IVMUVMRegion.DirtyLength]
//   - [IVMUVMRegion.DirtyLengthIgnoringPurgeable]
//   - [IVMUVMRegion.FixNonEmptyMallocRegionType]
//   - [IVMUVMRegion.GetVMRegionAttributeStatusData]
//   - [IVMUVMRegion.GetVMRegionDataWithSimpleSerializer]
//   - [IVMUVMRegion.GetVMRegionDataExtra]
//   - [IVMUVMRegion.GetVMRegionExclaveFlagsData]
//   - [IVMUVMRegion.HasSameInfoAsRegion]
//   - [IVMUVMRegion.IgnoreRegionDuringScanning]
//   - [IVMUVMRegion.IsActivityTracing]
//   - [IVMUVMRegion.IsAnalysisToolRegion]
//   - [IVMUVMRegion.IsBlockTrampolineData]
//   - [IVMUVMRegion.IsDyldPrivateMemory]
//   - [IVMUVMRegion.IsIOSurface]
//   - [IVMUVMRegion.IsJavascriptJitExecutableAllocator]
//   - [IVMUVMRegion.IsKernelPageTableMemory]
//   - [IVMUVMRegion.IsMallocHeapRelated]
//   - [IVMUVMRegion.IsMappedFile]
//   - [IVMUVMRegion.IsNullRegion]
//   - [IVMUVMRegion.IsOSAllocOnce]
//   - [IVMUVMRegion.IsOwnedUnmappedMemory]
//   - [IVMUVMRegion.IsRootRegion]
//   - [IVMUVMRegion.IsSQLite]
//   - [IVMUVMRegion.IsSanitizer]
//   - [IVMUVMRegion.IsSpecialPhysFootprintRegion]
//   - [IVMUVMRegion.IsStack]
//   - [IVMUVMRegion.IsSubmap]
//   - [IVMUVMRegion.IsTCMalloc]
//   - [IVMUVMRegion.IsUnsharedPmap]
//   - [IVMUVMRegion.IsUntaggedRegion]
//   - [IVMUVMRegion.IsWired]
//   - [IVMUVMRegion.Length]
//   - [IVMUVMRegion.MaxProtection]
//   - [IVMUVMRegion.Path]
//   - [IVMUVMRegion.Protection]
//   - [IVMUVMRegion.Range]
//   - [IVMUVMRegion.SetAsMallocRegion]
//   - [IVMUVMRegion.SetVMRegionAttributeStatusData]
//   - [IVMUVMRegion.SetVMRegionDataExtra]
//   - [IVMUVMRegion.SetVMRegionExclaveFlagsData]
//   - [IVMUVMRegion.SplitOutRangeFromRegionIndexRegionsNewZoneNameReason]
//   - [IVMUVMRegion.Type]
//   - [IVMUVMRegion.WillNotHoldPointers]
//   - [IVMUVMRegion.InitWithVMRegionDataEncodedVersionSimpleSerializerError]
type IVMUVMRegion interface {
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
	InitWithVMRegionDataEncodedVersionSimpleSerializerError(data *VMUVMRegionData, version int64, serializer objectivec.IObject) (VMUVMRegion, error)
}

// Init initializes the instance.
func (v VMUVMRegion) Init() VMUVMRegion {
	rv := objc.SendIfResponds[VMUVMRegion](v.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (v VMUVMRegion) Autorelease() VMUVMRegion {
	rv := objc.SendIfResponds[VMUVMRegion](v.ID, objc.Sel("autorelease"))
	return rv
}

// NewVMUVMRegion creates a new VMUVMRegion instance.
func NewVMUVMRegion() VMUVMRegion {
	class := getVMUVMRegionClass()
	rv := objc.SendIfResponds[VMUVMRegion](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewVMUVMRegionWithVMRegionDataEncodedVersionSimpleSerializerError(data *VMUVMRegionData, version int64, serializer objectivec.IObject) (VMUVMRegion, error) {
	var errorPtr objc.ID
	instance := getVMUVMRegionClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithVMRegionData:encodedVersion:simpleSerializer:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUVMRegion{}, &objc.UnrecognizedSelectorError{Selector: "initWithVMRegionData:encodedVersion:simpleSerializer:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithVMRegionData:encodedVersion:simpleSerializer:error:"), unsafe.Pointer(data), version, serializer, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return VMUVMRegion{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return VMUVMRegion{}, objc.ErrInitFailed
	}
	return VMUVMRegionFromID(rv), nil
}

func (v VMUVMRegion) AddInfoFromRegion(region objectivec.IObject) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("addInfoFromRegion:"), region)
}
func (v VMUVMRegion) Address() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("address"))
	return rv
}
func (v VMUVMRegion) BreakAtLength(length uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("breakAtLength:"), length)
	return objectivec.Object{ID: rv}
}
func (v VMUVMRegion) DescriptionWithOptionsMaximumLength(options uint64, length uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("descriptionWithOptions:maximumLength:"), options, length)
	return objectivec.Object{ID: rv}
}
func (v VMUVMRegion) DescriptionWithOptionsMaximumLengthMemorySizeDivisorHasFractionalPageSizes(options uint64, length uint64, divisor uint32, sizes bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("descriptionWithOptions:maximumLength:memorySizeDivisor:hasFractionalPageSizes:"), options, length, divisor, sizes)
	return objectivec.Object{ID: rv}
}
func (v VMUVMRegion) DirtyLength() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("dirtyLength"))
	return rv
}
func (v VMUVMRegion) DirtyLengthIgnoringPurgeable() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("dirtyLengthIgnoringPurgeable"))
	return rv
}
func (v VMUVMRegion) FixNonEmptyMallocRegionType() {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("fixNonEmptyMallocRegionType"))
}
func (v VMUVMRegion) GetVMRegionAttributeStatusData(data *VMUVMRegionAttributeStatusData) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("getVMRegionAttributeStatusData:"), unsafe.Pointer(data))
}
func (v VMUVMRegion) GetVMRegionDataWithSimpleSerializer(data *VMUVMRegionData, serializer objectivec.IObject) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("getVMRegionData:withSimpleSerializer:"), unsafe.Pointer(data), serializer)
}
func (v VMUVMRegion) GetVMRegionDataExtra(extra *VMUVMRegionDataExtra) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("getVMRegionDataExtra:"), unsafe.Pointer(extra))
}
func (v VMUVMRegion) GetVMRegionExclaveFlagsData(data *VMUVMRegionExclaveFlagsData) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("getVMRegionExclaveFlagsData:"), unsafe.Pointer(data))
}
func (v VMUVMRegion) HasSameInfoAsRegion(region objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("hasSameInfoAsRegion:"), region)
	return rv
}
func (v VMUVMRegion) IgnoreRegionDuringScanning() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("ignoreRegionDuringScanning"))
	return rv
}
func (v VMUVMRegion) IsActivityTracing() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("isActivityTracing"))
	return rv
}
func (v VMUVMRegion) IsAnalysisToolRegion() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("isAnalysisToolRegion"))
	return rv
}
func (v VMUVMRegion) IsBlockTrampolineData() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("isBlockTrampolineData"))
	return rv
}
func (v VMUVMRegion) IsDyldPrivateMemory() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("isDyldPrivateMemory"))
	return rv
}
func (v VMUVMRegion) IsIOSurface() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("isIOSurface"))
	return rv
}
func (v VMUVMRegion) IsJavascriptJitExecutableAllocator() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("isJavascriptJitExecutableAllocator"))
	return rv
}
func (v VMUVMRegion) IsKernelPageTableMemory() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("isKernelPageTableMemory"))
	return rv
}
func (v VMUVMRegion) IsMallocHeapRelated() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("isMallocHeapRelated"))
	return rv
}
func (v VMUVMRegion) IsMappedFile() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("isMappedFile"))
	return rv
}
func (v VMUVMRegion) IsNullRegion() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("isNullRegion"))
	return rv
}
func (v VMUVMRegion) IsOSAllocOnce() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("isOSAllocOnce"))
	return rv
}
func (v VMUVMRegion) IsOwnedUnmappedMemory() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("isOwnedUnmappedMemory"))
	return rv
}
func (v VMUVMRegion) IsRootRegion() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("isRootRegion"))
	return rv
}
func (v VMUVMRegion) IsSQLite() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("isSQLite"))
	return rv
}
func (v VMUVMRegion) IsSanitizer() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("isSanitizer"))
	return rv
}
func (v VMUVMRegion) IsSpecialPhysFootprintRegion() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("isSpecialPhysFootprintRegion"))
	return rv
}
func (v VMUVMRegion) IsStack() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("isStack"))
	return rv
}
func (v VMUVMRegion) IsSubmap() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("isSubmap"))
	return rv
}
func (v VMUVMRegion) IsTCMalloc() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("isTCMalloc"))
	return rv
}
func (v VMUVMRegion) IsUnsharedPmap() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("isUnsharedPmap"))
	return rv
}
func (v VMUVMRegion) IsUntaggedRegion() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("isUntaggedRegion"))
	return rv
}
func (v VMUVMRegion) IsWired() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("isWired"))
	return rv
}
func (v VMUVMRegion) Length() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("length"))
	return rv
}
func (v VMUVMRegion) MaxProtection() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("maxProtection"))
	return rv
}
func (v VMUVMRegion) Path() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("path"))
	return objectivec.Object{ID: rv}
}
func (v VMUVMRegion) Protection() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("protection"))
	return rv
}
func (v VMUVMRegion) Range() VMURange {
	rv := objc.SendIfResponds[VMURange](v.ID, objc.Sel("range"))
	return VMURange(rv)
}
func (v VMUVMRegion) SetAsMallocRegion() {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setAsMallocRegion"))
}
func (v VMUVMRegion) SetVMRegionAttributeStatusData(data *VMUVMRegionAttributeStatusData) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setVMRegionAttributeStatusData:"), unsafe.Pointer(data))
}
func (v VMUVMRegion) SetVMRegionDataExtra(extra *VMUVMRegionDataExtra) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setVMRegionDataExtra:"), unsafe.Pointer(extra))
}
func (v VMUVMRegion) SetVMRegionExclaveFlagsData(data *VMUVMRegionExclaveFlagsData) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setVMRegionExclaveFlagsData:"), unsafe.Pointer(data))
}
func (v VMUVMRegion) SplitOutRangeFromRegionIndexRegionsNewZoneNameReason(range_ VMURange, index uint64, regions objectivec.IObject, name objectivec.IObject, reason objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("splitOutRange:fromRegionIndex:regions:newZoneName:reason:"), range_, index, regions, name, reason)
	return objectivec.Object{ID: rv}
}
func (v VMUVMRegion) Type() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("type"))
	return objectivec.Object{ID: rv}
}
func (v VMUVMRegion) WillNotHoldPointers() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("willNotHoldPointers"))
	return rv
}
func (v VMUVMRegion) InitWithVMRegionDataEncodedVersionSimpleSerializerError(data *VMUVMRegionData, version int64, serializer objectivec.IObject) (VMUVMRegion, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("initWithVMRegionData:encodedVersion:simpleSerializer:error:"), unsafe.Pointer(data), version, serializer, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return VMUVMRegion{}, foundation.NSErrorFrom(errorPtr)
	}
	return VMUVMRegionFromID(rv), nil

}

func (_VMUVMRegionClass VMUVMRegionClass) ColumnHeadersWithOptionsMaximumLength(options uint64, length uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_VMUVMRegionClass.class), objc.Sel("columnHeadersWithOptions:maximumLength:"), options, length)
	return objectivec.Object{ID: rv}
}
func (_VMUVMRegionClass VMUVMRegionClass) ColumnHeadersWithOptionsMaximumLengthMemorySizeDivisorHasFractionalPageSizes(options uint64, length uint64, divisor uint32, sizes bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_VMUVMRegionClass.class), objc.Sel("columnHeadersWithOptions:maximumLength:memorySizeDivisor:hasFractionalPageSizes:"), options, length, divisor, sizes)
	return objectivec.Object{ID: rv}
}
