// Code generated from Apple documentation for symbolicationdt. DO NOT EDIT.

package symbolicationdt

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DvtVMUFieldInfo] class.
var (
	_DvtVMUFieldInfoClass     DvtVMUFieldInfoClass
	_DvtVMUFieldInfoClassOnce sync.Once
)

func getDvtVMUFieldInfoClass() DvtVMUFieldInfoClass {
	_DvtVMUFieldInfoClassOnce.Do(func() {
		_DvtVMUFieldInfoClass = DvtVMUFieldInfoClass{class: objc.GetClass("DVT_VMUFieldInfo")}
	})
	return _DvtVMUFieldInfoClass
}

// GetDvtVMUFieldInfoClass returns the class object for DVT_VMUFieldInfo.
func GetDvtVMUFieldInfoClass() DvtVMUFieldInfoClass {
	return getDvtVMUFieldInfoClass()
}

type DvtVMUFieldInfoClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DvtVMUFieldInfoClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DvtVMUFieldInfoClass) Alloc() DvtVMUFieldInfo {
	rv := objc.SendIfResponds[DvtVMUFieldInfo](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DvtVMUFieldInfo.InitializeSubFieldArray]
//   - [DvtVMUFieldInfo.Dealloc]
//   - [DvtVMUFieldInfo.SerializeWithClassMapSimpleSerializerVersion]
//   - [DvtVMUFieldInfo.GetLeafFieldAtOffsetLeafOffset]
//   - [DvtVMUFieldInfo._fullIvarNameAtOffsetLeafOffsetDepth]
//   - [DvtVMUFieldInfo.FullIvarNameAtOffset]
//   - [DvtVMUFieldInfo._setIvarName]
//   - [DvtVMUFieldInfo._setScanType]
//   - [DvtVMUFieldInfo._setOffset]
//   - [DvtVMUFieldInfo._setSize]
//   - [DvtVMUFieldInfo._setFlags]
//   - [DvtVMUFieldInfo._setKind]
//   - [DvtVMUFieldInfo._setScannableSize]
//   - [DvtVMUFieldInfo._setStride]
//   - [DvtVMUFieldInfo.DescriptionOfFieldValueInObjectMemoryScanner]
//   - [DvtVMUFieldInfo.InitWithObjcIvarSizeOffsetIvarNameIsARCIs64Bit]
//   - [DvtVMUFieldInfo.InitWithNameTypeKindScanOffsetSizeStrideSubFieldArraySwiftTyperef]
//   - [DvtVMUFieldInfo.InitSwiftEnumPayloadFieldWithNameTypeKindScanOffsetSizeStridePossibleEnumSubFieldArraySwiftTyperef]
//   - [DvtVMUFieldInfo.InitStorageInfoFieldWithNameTypeKindScanOffsetSizeStrideSubFieldArray]
//   - [DvtVMUFieldInfo.InitStorageEntryFieldWithNameTypeKindScanOffsetSizeStrideSubFieldArray]
//   - [DvtVMUFieldInfo.InitWithNameTypeScanOffsetSize]
//   - [DvtVMUFieldInfo.InitWithSerializerClassMapVersionError]
//   - [DvtVMUFieldInfo.InitWithSerializerClassMapVersionReturnedDestinationLayoutClassInfoIndexError]
//   - [DvtVMUFieldInfo.Flags]
//   - [DvtVMUFieldInfo.IsCapture]
//   - [DvtVMUFieldInfo.IsByref]
//   - [DvtVMUFieldInfo.IsStorageImplPointer]
//   - [DvtVMUFieldInfo.IsArraySize]
//   - [DvtVMUFieldInfo.IsArrayEntries]
//   - [DvtVMUFieldInfo.IsStorageBitmapPointer]
//   - [DvtVMUFieldInfo.IsKeysPointer]
//   - [DvtVMUFieldInfo.IsValuesPointer]
//   - [DvtVMUFieldInfo.IsValueField]
//   - [DvtVMUFieldInfo.IsKeyField]
//   - [DvtVMUFieldInfo.TypeNameMayDescribeReferencedAllocation]
//   - [DvtVMUFieldInfo.SwiftTyperef]
//   - [DvtVMUFieldInfo.DestinationLayout]
//   - [DvtVMUFieldInfo.SetDestinationLayout]
//   - [DvtVMUFieldInfo.TypedDescription]
//   - [DvtVMUFieldInfo.IvarName]
//   - [DvtVMUFieldInfo.TypeName]
//   - [DvtVMUFieldInfo.ScanType]
//   - [DvtVMUFieldInfo.Offset]
//   - [DvtVMUFieldInfo.Size]
//   - [DvtVMUFieldInfo.Kind]
//   - [DvtVMUFieldInfo.ScannableSize]
//   - [DvtVMUFieldInfo.Stride]
//   - [DvtVMUFieldInfo.BitfieldWidth]
//   - [DvtVMUFieldInfo.SubFieldArray]
//   - [DvtVMUFieldInfo.PossibleEnumPayloadFieldArray]
type DvtVMUFieldInfo struct {
	objectivec.Object
}

// DvtVMUFieldInfoFromID constructs a [DvtVMUFieldInfo] from an objc.ID.
func DvtVMUFieldInfoFromID(id objc.ID) DvtVMUFieldInfo {
	return DvtVMUFieldInfo{objectivec.Object{ID: id}}
}

// DVT_VMUFieldInfoFromID is an alias for [DvtVMUFieldInfoFromID] for cross-framework compatibility.
func DVT_VMUFieldInfoFromID(id objc.ID) DvtVMUFieldInfo { return DvtVMUFieldInfoFromID(id) }

// Ensure DvtVMUFieldInfo implements IDvtVMUFieldInfo.
var _ IDvtVMUFieldInfo = DvtVMUFieldInfo{}

// An interface definition for the [DvtVMUFieldInfo] class.
//
// # Methods
//
//   - [IDvtVMUFieldInfo.InitializeSubFieldArray]
//   - [IDvtVMUFieldInfo.Dealloc]
//   - [IDvtVMUFieldInfo.SerializeWithClassMapSimpleSerializerVersion]
//   - [IDvtVMUFieldInfo.GetLeafFieldAtOffsetLeafOffset]
//   - [IDvtVMUFieldInfo._fullIvarNameAtOffsetLeafOffsetDepth]
//   - [IDvtVMUFieldInfo.FullIvarNameAtOffset]
//   - [IDvtVMUFieldInfo._setIvarName]
//   - [IDvtVMUFieldInfo._setScanType]
//   - [IDvtVMUFieldInfo._setOffset]
//   - [IDvtVMUFieldInfo._setSize]
//   - [IDvtVMUFieldInfo._setFlags]
//   - [IDvtVMUFieldInfo._setKind]
//   - [IDvtVMUFieldInfo._setScannableSize]
//   - [IDvtVMUFieldInfo._setStride]
//   - [IDvtVMUFieldInfo.DescriptionOfFieldValueInObjectMemoryScanner]
//   - [IDvtVMUFieldInfo.InitWithObjcIvarSizeOffsetIvarNameIsARCIs64Bit]
//   - [IDvtVMUFieldInfo.InitWithNameTypeKindScanOffsetSizeStrideSubFieldArraySwiftTyperef]
//   - [IDvtVMUFieldInfo.InitSwiftEnumPayloadFieldWithNameTypeKindScanOffsetSizeStridePossibleEnumSubFieldArraySwiftTyperef]
//   - [IDvtVMUFieldInfo.InitStorageInfoFieldWithNameTypeKindScanOffsetSizeStrideSubFieldArray]
//   - [IDvtVMUFieldInfo.InitStorageEntryFieldWithNameTypeKindScanOffsetSizeStrideSubFieldArray]
//   - [IDvtVMUFieldInfo.InitWithNameTypeScanOffsetSize]
//   - [IDvtVMUFieldInfo.InitWithSerializerClassMapVersionError]
//   - [IDvtVMUFieldInfo.InitWithSerializerClassMapVersionReturnedDestinationLayoutClassInfoIndexError]
//   - [IDvtVMUFieldInfo.Flags]
//   - [IDvtVMUFieldInfo.IsCapture]
//   - [IDvtVMUFieldInfo.IsByref]
//   - [IDvtVMUFieldInfo.IsStorageImplPointer]
//   - [IDvtVMUFieldInfo.IsArraySize]
//   - [IDvtVMUFieldInfo.IsArrayEntries]
//   - [IDvtVMUFieldInfo.IsStorageBitmapPointer]
//   - [IDvtVMUFieldInfo.IsKeysPointer]
//   - [IDvtVMUFieldInfo.IsValuesPointer]
//   - [IDvtVMUFieldInfo.IsValueField]
//   - [IDvtVMUFieldInfo.IsKeyField]
//   - [IDvtVMUFieldInfo.TypeNameMayDescribeReferencedAllocation]
//   - [IDvtVMUFieldInfo.SwiftTyperef]
//   - [IDvtVMUFieldInfo.DestinationLayout]
//   - [IDvtVMUFieldInfo.SetDestinationLayout]
//   - [IDvtVMUFieldInfo.TypedDescription]
//   - [IDvtVMUFieldInfo.IvarName]
//   - [IDvtVMUFieldInfo.TypeName]
//   - [IDvtVMUFieldInfo.ScanType]
//   - [IDvtVMUFieldInfo.Offset]
//   - [IDvtVMUFieldInfo.Size]
//   - [IDvtVMUFieldInfo.Kind]
//   - [IDvtVMUFieldInfo.ScannableSize]
//   - [IDvtVMUFieldInfo.Stride]
//   - [IDvtVMUFieldInfo.BitfieldWidth]
//   - [IDvtVMUFieldInfo.SubFieldArray]
//   - [IDvtVMUFieldInfo.PossibleEnumPayloadFieldArray]
type IDvtVMUFieldInfo interface {
	objectivec.IObject

	// Topic: Methods

	InitializeSubFieldArray() DvtVMUFieldInfo
	Dealloc()
	SerializeWithClassMapSimpleSerializerVersion(map_ objectivec.IObject, serializer objectivec.IObject, version uint32)
	GetLeafFieldAtOffsetLeafOffset(offset uint32, offset2 *uint32) objectivec.IObject
	_fullIvarNameAtOffsetLeafOffsetDepth(offset uint32, offset2 *uint32, depth uint32) objectivec.IObject
	FullIvarNameAtOffset(offset uint32) objectivec.IObject
	_setIvarName(name objectivec.IObject)
	_setScanType(type_ uint32)
	_setOffset(offset uint32)
	_setSize(size uint32)
	_setFlags(flags uint32)
	_setKind(kind uint32)
	_setScannableSize(size uint32)
	_setStride(stride uint32)
	DescriptionOfFieldValueInObjectMemoryScanner(memory unsafe.Pointer, scanner objectivec.IObject) objectivec.IObject
	InitWithObjcIvarSizeOffsetIvarNameIsARCIs64Bit(ivar unsafe.Pointer, size uint32, offset uint32, name string, arc bool, bit bool) DvtVMUFieldInfo
	InitWithNameTypeKindScanOffsetSizeStrideSubFieldArraySwiftTyperef(name objectivec.IObject, type_ objectivec.IObject, kind uint32, scan uint32, offset uint32, size uint32, stride uint32, array objectivec.IObject, typeref *uint64) DvtVMUFieldInfo
	InitSwiftEnumPayloadFieldWithNameTypeKindScanOffsetSizeStridePossibleEnumSubFieldArraySwiftTyperef(name objectivec.IObject, type_ objectivec.IObject, kind uint32, scan uint32, offset uint32, size uint32, stride uint32, array objectivec.IObject, typeref *uint64) DvtVMUFieldInfo
	InitStorageInfoFieldWithNameTypeKindScanOffsetSizeStrideSubFieldArray(name objectivec.IObject, type_ objectivec.IObject, kind uint32, scan uint32, offset uint32, size uint32, stride uint32, array objectivec.IObject) DvtVMUFieldInfo
	InitStorageEntryFieldWithNameTypeKindScanOffsetSizeStrideSubFieldArray(name objectivec.IObject, type_ objectivec.IObject, kind uint32, scan uint32, offset uint32, size uint32, stride uint32, array objectivec.IObject) DvtVMUFieldInfo
	InitWithNameTypeScanOffsetSize(name objectivec.IObject, type_ objectivec.IObject, scan uint32, offset uint32, size uint32) DvtVMUFieldInfo
	InitWithSerializerClassMapVersionError(serializer objectivec.IObject, map_ objectivec.IObject, version uint32) (DvtVMUFieldInfo, error)
	InitWithSerializerClassMapVersionReturnedDestinationLayoutClassInfoIndexError(serializer objectivec.IObject, map_ objectivec.IObject, version uint32, index *uint32) (DvtVMUFieldInfo, error)
	Flags() uint32
	IsCapture() bool
	IsByref() bool
	IsStorageImplPointer() bool
	IsArraySize() bool
	IsArrayEntries() bool
	IsStorageBitmapPointer() bool
	IsKeysPointer() bool
	IsValuesPointer() bool
	IsValueField() bool
	IsKeyField() bool
	TypeNameMayDescribeReferencedAllocation() bool
	SwiftTyperef() unsafe.Pointer
	DestinationLayout() IDvtVMUClassInfo
	SetDestinationLayout(value IDvtVMUClassInfo)
	TypedDescription() string
	IvarName() string
	TypeName() string
	ScanType() uint32
	Offset() uint32
	Size() uint32
	Kind() uint32
	ScannableSize() uint32
	Stride() uint32
	BitfieldWidth() uint32
	SubFieldArray() foundation.INSArray
	PossibleEnumPayloadFieldArray() foundation.INSArray
}

// Init initializes the instance.
func (d DvtVMUFieldInfo) Init() DvtVMUFieldInfo {
	rv := objc.SendIfResponds[DvtVMUFieldInfo](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DvtVMUFieldInfo) Autorelease() DvtVMUFieldInfo {
	rv := objc.SendIfResponds[DvtVMUFieldInfo](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDvtVMUFieldInfo creates a new DvtVMUFieldInfo instance.
func NewDvtVMUFieldInfo() DvtVMUFieldInfo {
	class := getDvtVMUFieldInfoClass()
	rv := objc.SendIfResponds[DvtVMUFieldInfo](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDVT_VMUFieldInfoStorageEntryFieldWithNameTypeKindScanOffsetSizeStrideSubFieldArray(name objectivec.IObject, type_ objectivec.IObject, kind uint32, scan uint32, offset uint32, size uint32, stride uint32, array objectivec.IObject) DvtVMUFieldInfo {
	instance := getDvtVMUFieldInfoClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initStorageEntryFieldWithName:type:kind:scan:offset:size:stride:subFieldArray:"), name, type_, kind, scan, offset, size, stride, array)
	return DvtVMUFieldInfoFromID(rv)
}

func NewDVT_VMUFieldInfoStorageInfoFieldWithNameTypeKindScanOffsetSizeStrideSubFieldArray(name objectivec.IObject, type_ objectivec.IObject, kind uint32, scan uint32, offset uint32, size uint32, stride uint32, array objectivec.IObject) DvtVMUFieldInfo {
	instance := getDvtVMUFieldInfoClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initStorageInfoFieldWithName:type:kind:scan:offset:size:stride:subFieldArray:"), name, type_, kind, scan, offset, size, stride, array)
	return DvtVMUFieldInfoFromID(rv)
}

func NewDVT_VMUFieldInfoSwiftEnumPayloadFieldWithNameTypeKindScanOffsetSizeStridePossibleEnumSubFieldArraySwiftTyperef(name objectivec.IObject, type_ objectivec.IObject, kind uint32, scan uint32, offset uint32, size uint32, stride uint32, array objectivec.IObject, typeref *uint64) DvtVMUFieldInfo {
	instance := getDvtVMUFieldInfoClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initSwiftEnumPayloadFieldWithName:type:kind:scan:offset:size:stride:possibleEnumSubFieldArray:swiftTyperef:"), name, type_, kind, scan, offset, size, stride, array, unsafe.Pointer(typeref))
	return DvtVMUFieldInfoFromID(rv)
}

func NewDVT_VMUFieldInfoWithNameTypeKindScanOffsetSizeStrideSubFieldArraySwiftTyperef(name objectivec.IObject, type_ objectivec.IObject, kind uint32, scan uint32, offset uint32, size uint32, stride uint32, array objectivec.IObject, typeref *uint64) DvtVMUFieldInfo {
	instance := getDvtVMUFieldInfoClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithName:type:kind:scan:offset:size:stride:subFieldArray:swiftTyperef:"), name, type_, kind, scan, offset, size, stride, array, unsafe.Pointer(typeref))
	return DvtVMUFieldInfoFromID(rv)
}

func NewDVT_VMUFieldInfoWithNameTypeScanOffsetSize(name objectivec.IObject, type_ objectivec.IObject, scan uint32, offset uint32, size uint32) DvtVMUFieldInfo {
	instance := getDvtVMUFieldInfoClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithName:type:scan:offset:size:"), name, type_, scan, offset, size)
	return DvtVMUFieldInfoFromID(rv)
}

func NewDVT_VMUFieldInfoWithObjcIvarSizeOffsetIvarNameIsARCIs64Bit(ivar unsafe.Pointer, size uint32, offset uint32, name string, arc bool, bit bool) DvtVMUFieldInfo {
	instance := getDvtVMUFieldInfoClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithObjcIvar:size:offset:ivarName:isARC:is64Bit:"), ivar, size, offset, unsafe.Pointer(unsafe.StringData(name+"\x00")), arc, bit)
	return DvtVMUFieldInfoFromID(rv)
}

func NewDVT_VMUFieldInfoWithSerializerClassMapVersionError(serializer objectivec.IObject, map_ objectivec.IObject, version uint32) (DvtVMUFieldInfo, error) {
	var errorPtr objc.ID
	instance := getDvtVMUFieldInfoClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithSerializer:classMap:version:error:"), serializer, map_, version, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return DvtVMUFieldInfo{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return DvtVMUFieldInfo{}, objc.ErrInitFailed
	}
	return DvtVMUFieldInfoFromID(rv), nil
}

func NewDVT_VMUFieldInfoWithSerializerClassMapVersionReturnedDestinationLayoutClassInfoIndexError(serializer objectivec.IObject, map_ objectivec.IObject, version uint32, index *uint32) (DvtVMUFieldInfo, error) {
	var errorPtr objc.ID
	instance := getDvtVMUFieldInfoClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithSerializer:classMap:version:returnedDestinationLayoutClassInfoIndex:error:"), serializer, map_, version, unsafe.Pointer(index), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return DvtVMUFieldInfo{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return DvtVMUFieldInfo{}, objc.ErrInitFailed
	}
	return DvtVMUFieldInfoFromID(rv), nil
}

func (d DvtVMUFieldInfo) InitializeSubFieldArray() DvtVMUFieldInfo {
	rv := objc.SendIfResponds[DvtVMUFieldInfo](d.ID, objc.Sel("initializeSubFieldArray"))
	return rv
}
func (d DvtVMUFieldInfo) Dealloc() {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("dealloc"))
}
func (d DvtVMUFieldInfo) SerializeWithClassMapSimpleSerializerVersion(map_ objectivec.IObject, serializer objectivec.IObject, version uint32) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("serializeWithClassMap:simpleSerializer:version:"), map_, serializer, version)
}
func (d DvtVMUFieldInfo) GetLeafFieldAtOffsetLeafOffset(offset uint32, offset2 *uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("getLeafFieldAtOffset:leafOffset:"), offset, unsafe.Pointer(offset2))
	return objectivec.Object{ID: rv}
}
func (d DvtVMUFieldInfo) _fullIvarNameAtOffsetLeafOffsetDepth(offset uint32, offset2 *uint32, depth uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_fullIvarNameAtOffset:leafOffset:depth:"), offset, unsafe.Pointer(offset2), depth)
	return objectivec.Object{ID: rv}
}

// FullIvarNameAtOffsetLeafOffsetDepth is an exported wrapper for the private method _fullIvarNameAtOffsetLeafOffsetDepth.
func (d DvtVMUFieldInfo) FullIvarNameAtOffsetLeafOffsetDepth(offset uint32, offset2 *uint32, depth uint32) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_fullIvarNameAtOffset:leafOffset:depth:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_fullIvarNameAtOffset:leafOffset:depth:"}
		return nil, err
	}
	return d._fullIvarNameAtOffsetLeafOffsetDepth(offset, offset2, depth), nil
}

// CanFullIvarNameAtOffsetLeafOffsetDepth reports whether the receiver responds to the private selector _fullIvarNameAtOffset:leafOffset:depth:.
func (d DvtVMUFieldInfo) CanFullIvarNameAtOffsetLeafOffsetDepth() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_fullIvarNameAtOffset:leafOffset:depth:"))
}
func (d DvtVMUFieldInfo) FullIvarNameAtOffset(offset uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("fullIvarNameAtOffset:"), offset)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUFieldInfo) _setIvarName(name objectivec.IObject) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_setIvarName:"), name)
}
func (d DvtVMUFieldInfo) _setScanType(type_ uint32) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_setScanType:"), type_)
}
func (d DvtVMUFieldInfo) _setOffset(offset uint32) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_setOffset:"), offset)
}
func (d DvtVMUFieldInfo) _setSize(size uint32) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_setSize:"), size)
}
func (d DvtVMUFieldInfo) _setFlags(flags uint32) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_setFlags:"), flags)
}
func (d DvtVMUFieldInfo) _setKind(kind uint32) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_setKind:"), kind)
}
func (d DvtVMUFieldInfo) _setScannableSize(size uint32) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_setScannableSize:"), size)
}
func (d DvtVMUFieldInfo) _setStride(stride uint32) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_setStride:"), stride)
}
func (d DvtVMUFieldInfo) DescriptionOfFieldValueInObjectMemoryScanner(memory unsafe.Pointer, scanner objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("descriptionOfFieldValueInObjectMemory:scanner:"), memory, scanner)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUFieldInfo) InitWithObjcIvarSizeOffsetIvarNameIsARCIs64Bit(ivar unsafe.Pointer, size uint32, offset uint32, name string, arc bool, bit bool) DvtVMUFieldInfo {
	rv := objc.SendIfResponds[DvtVMUFieldInfo](d.ID, objc.Sel("initWithObjcIvar:size:offset:ivarName:isARC:is64Bit:"), ivar, size, offset, unsafe.Pointer(unsafe.StringData(name+"\x00")), arc, bit)
	return rv
}
func (d DvtVMUFieldInfo) InitWithNameTypeKindScanOffsetSizeStrideSubFieldArraySwiftTyperef(name objectivec.IObject, type_ objectivec.IObject, kind uint32, scan uint32, offset uint32, size uint32, stride uint32, array objectivec.IObject, typeref *uint64) DvtVMUFieldInfo {
	rv := objc.SendIfResponds[DvtVMUFieldInfo](d.ID, objc.Sel("initWithName:type:kind:scan:offset:size:stride:subFieldArray:swiftTyperef:"), name, type_, kind, scan, offset, size, stride, array, unsafe.Pointer(typeref))
	return rv
}
func (d DvtVMUFieldInfo) InitSwiftEnumPayloadFieldWithNameTypeKindScanOffsetSizeStridePossibleEnumSubFieldArraySwiftTyperef(name objectivec.IObject, type_ objectivec.IObject, kind uint32, scan uint32, offset uint32, size uint32, stride uint32, array objectivec.IObject, typeref *uint64) DvtVMUFieldInfo {
	rv := objc.SendIfResponds[DvtVMUFieldInfo](d.ID, objc.Sel("initSwiftEnumPayloadFieldWithName:type:kind:scan:offset:size:stride:possibleEnumSubFieldArray:swiftTyperef:"), name, type_, kind, scan, offset, size, stride, array, unsafe.Pointer(typeref))
	return rv
}
func (d DvtVMUFieldInfo) InitStorageInfoFieldWithNameTypeKindScanOffsetSizeStrideSubFieldArray(name objectivec.IObject, type_ objectivec.IObject, kind uint32, scan uint32, offset uint32, size uint32, stride uint32, array objectivec.IObject) DvtVMUFieldInfo {
	rv := objc.SendIfResponds[DvtVMUFieldInfo](d.ID, objc.Sel("initStorageInfoFieldWithName:type:kind:scan:offset:size:stride:subFieldArray:"), name, type_, kind, scan, offset, size, stride, array)
	return rv
}
func (d DvtVMUFieldInfo) InitStorageEntryFieldWithNameTypeKindScanOffsetSizeStrideSubFieldArray(name objectivec.IObject, type_ objectivec.IObject, kind uint32, scan uint32, offset uint32, size uint32, stride uint32, array objectivec.IObject) DvtVMUFieldInfo {
	rv := objc.SendIfResponds[DvtVMUFieldInfo](d.ID, objc.Sel("initStorageEntryFieldWithName:type:kind:scan:offset:size:stride:subFieldArray:"), name, type_, kind, scan, offset, size, stride, array)
	return rv
}
func (d DvtVMUFieldInfo) InitWithNameTypeScanOffsetSize(name objectivec.IObject, type_ objectivec.IObject, scan uint32, offset uint32, size uint32) DvtVMUFieldInfo {
	rv := objc.SendIfResponds[DvtVMUFieldInfo](d.ID, objc.Sel("initWithName:type:scan:offset:size:"), name, type_, scan, offset, size)
	return rv
}
func (d DvtVMUFieldInfo) InitWithSerializerClassMapVersionError(serializer objectivec.IObject, map_ objectivec.IObject, version uint32) (DvtVMUFieldInfo, error) {
	var errorPtr objc.ID
	rv := objc.Send[objc.ID](d.ID, objc.Sel("initWithSerializer:classMap:version:error:"), serializer, map_, version, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return *new(DvtVMUFieldInfo), foundation.NSErrorFrom(errorPtr)
	}
	return DvtVMUFieldInfoFromID(rv), nil

}
func (d DvtVMUFieldInfo) InitWithSerializerClassMapVersionReturnedDestinationLayoutClassInfoIndexError(serializer objectivec.IObject, map_ objectivec.IObject, version uint32, index *uint32) (DvtVMUFieldInfo, error) {
	var errorPtr objc.ID
	rv := objc.Send[objc.ID](d.ID, objc.Sel("initWithSerializer:classMap:version:returnedDestinationLayoutClassInfoIndex:error:"), serializer, map_, version, unsafe.Pointer(index), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return *new(DvtVMUFieldInfo), foundation.NSErrorFrom(errorPtr)
	}
	return DvtVMUFieldInfoFromID(rv), nil

}

func (d DvtVMUFieldInfo) Flags() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("flags"))
	return rv
}
func (d DvtVMUFieldInfo) IsCapture() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isCapture"))
	return rv
}
func (d DvtVMUFieldInfo) IsByref() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isByref"))
	return rv
}
func (d DvtVMUFieldInfo) IsStorageImplPointer() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isStorageImplPointer"))
	return rv
}
func (d DvtVMUFieldInfo) IsArraySize() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isArraySize"))
	return rv
}
func (d DvtVMUFieldInfo) IsArrayEntries() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isArrayEntries"))
	return rv
}
func (d DvtVMUFieldInfo) IsStorageBitmapPointer() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isStorageBitmapPointer"))
	return rv
}
func (d DvtVMUFieldInfo) IsKeysPointer() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isKeysPointer"))
	return rv
}
func (d DvtVMUFieldInfo) IsValuesPointer() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isValuesPointer"))
	return rv
}
func (d DvtVMUFieldInfo) IsValueField() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isValueField"))
	return rv
}
func (d DvtVMUFieldInfo) IsKeyField() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isKeyField"))
	return rv
}
func (d DvtVMUFieldInfo) TypeNameMayDescribeReferencedAllocation() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("typeNameMayDescribeReferencedAllocation"))
	return rv
}
func (d DvtVMUFieldInfo) SwiftTyperef() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("swiftTyperef"))
	return rv
}
func (d DvtVMUFieldInfo) DestinationLayout() IDvtVMUClassInfo {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("destinationLayout"))
	return DvtVMUClassInfoFromID(objc.ID(rv))
}
func (d DvtVMUFieldInfo) SetDestinationLayout(value IDvtVMUClassInfo) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setDestinationLayout:"), value)
}
func (d DvtVMUFieldInfo) TypedDescription() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("typedDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (d DvtVMUFieldInfo) IvarName() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("ivarName"))
	return foundation.NSStringFromID(rv).String()
}
func (d DvtVMUFieldInfo) TypeName() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("typeName"))
	return foundation.NSStringFromID(rv).String()
}
func (d DvtVMUFieldInfo) ScanType() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("scanType"))
	return rv
}
func (d DvtVMUFieldInfo) Offset() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("offset"))
	return rv
}
func (d DvtVMUFieldInfo) Size() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("size"))
	return rv
}
func (d DvtVMUFieldInfo) Kind() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("kind"))
	return rv
}
func (d DvtVMUFieldInfo) ScannableSize() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("scannableSize"))
	return rv
}
func (d DvtVMUFieldInfo) Stride() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("stride"))
	return rv
}
func (d DvtVMUFieldInfo) BitfieldWidth() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("bitfieldWidth"))
	return rv
}
func (d DvtVMUFieldInfo) SubFieldArray() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("subFieldArray"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (d DvtVMUFieldInfo) PossibleEnumPayloadFieldArray() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("possibleEnumPayloadFieldArray"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
