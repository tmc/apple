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
//   - [DvtVMUFieldInfo._fullIvarNameAtOffsetLeafOffsetDepth]
//   - [DvtVMUFieldInfo._setFlags]
//   - [DvtVMUFieldInfo._setIvarName]
//   - [DvtVMUFieldInfo._setKind]
//   - [DvtVMUFieldInfo._setOffset]
//   - [DvtVMUFieldInfo._setScanType]
//   - [DvtVMUFieldInfo._setScannableSize]
//   - [DvtVMUFieldInfo._setSize]
//   - [DvtVMUFieldInfo._setStride]
//   - [DvtVMUFieldInfo.BitfieldWidth]
//   - [DvtVMUFieldInfo.DescriptionOfFieldValueInObjectMemoryScanner]
//   - [DvtVMUFieldInfo.DestinationLayout]
//   - [DvtVMUFieldInfo.SetDestinationLayout]
//   - [DvtVMUFieldInfo.Flags]
//   - [DvtVMUFieldInfo.FullIvarNameAtOffset]
//   - [DvtVMUFieldInfo.GetLeafFieldAtOffsetLeafOffset]
//   - [DvtVMUFieldInfo.InitializeSubFieldArray]
//   - [DvtVMUFieldInfo.IsArrayEntries]
//   - [DvtVMUFieldInfo.IsArraySize]
//   - [DvtVMUFieldInfo.IsByref]
//   - [DvtVMUFieldInfo.IsCapture]
//   - [DvtVMUFieldInfo.IsKeyField]
//   - [DvtVMUFieldInfo.IsKeysPointer]
//   - [DvtVMUFieldInfo.IsStorageBitmapPointer]
//   - [DvtVMUFieldInfo.IsStorageImplPointer]
//   - [DvtVMUFieldInfo.IsValueField]
//   - [DvtVMUFieldInfo.IsValuesPointer]
//   - [DvtVMUFieldInfo.IvarName]
//   - [DvtVMUFieldInfo.Kind]
//   - [DvtVMUFieldInfo.Offset]
//   - [DvtVMUFieldInfo.PossibleEnumPayloadFieldArray]
//   - [DvtVMUFieldInfo.ScanType]
//   - [DvtVMUFieldInfo.ScannableSize]
//   - [DvtVMUFieldInfo.SerializeWithClassMapSimpleSerializerVersion]
//   - [DvtVMUFieldInfo.SetTypeName]
//   - [DvtVMUFieldInfo.Size]
//   - [DvtVMUFieldInfo.Stride]
//   - [DvtVMUFieldInfo.SubFieldArray]
//   - [DvtVMUFieldInfo.SwiftTyperef]
//   - [DvtVMUFieldInfo.TypeName]
//   - [DvtVMUFieldInfo.TypeNameMayDescribeReferencedAllocation]
//   - [DvtVMUFieldInfo.TypedDescription]
//   - [DvtVMUFieldInfo.InitStorageEntryFieldWithNameTypeKindScanOffsetSizeStrideSubFieldArray]
//   - [DvtVMUFieldInfo.InitStorageInfoFieldWithNameTypeKindScanOffsetSizeStrideSubFieldArray]
//   - [DvtVMUFieldInfo.InitSwiftEnumPayloadFieldWithNameTypeKindScanOffsetSizeStridePossibleEnumSubFieldArraySwiftTyperef]
//   - [DvtVMUFieldInfo.InitWithNameTypeKindScanOffsetSizeStrideSubFieldArraySwiftTyperef]
//   - [DvtVMUFieldInfo.InitWithNameTypeScanOffsetSize]
//   - [DvtVMUFieldInfo.InitWithObjcIvarSizeOffsetIvarNameIsARCIs64Bit]
//   - [DvtVMUFieldInfo.InitWithSerializerClassMapVersionError]
//   - [DvtVMUFieldInfo.InitWithSerializerClassMapVersionReturnedDestinationLayoutClassInfoIndexError]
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
//   - [IDvtVMUFieldInfo._fullIvarNameAtOffsetLeafOffsetDepth]
//   - [IDvtVMUFieldInfo._setFlags]
//   - [IDvtVMUFieldInfo._setIvarName]
//   - [IDvtVMUFieldInfo._setKind]
//   - [IDvtVMUFieldInfo._setOffset]
//   - [IDvtVMUFieldInfo._setScanType]
//   - [IDvtVMUFieldInfo._setScannableSize]
//   - [IDvtVMUFieldInfo._setSize]
//   - [IDvtVMUFieldInfo._setStride]
//   - [IDvtVMUFieldInfo.BitfieldWidth]
//   - [IDvtVMUFieldInfo.DescriptionOfFieldValueInObjectMemoryScanner]
//   - [IDvtVMUFieldInfo.DestinationLayout]
//   - [IDvtVMUFieldInfo.SetDestinationLayout]
//   - [IDvtVMUFieldInfo.Flags]
//   - [IDvtVMUFieldInfo.FullIvarNameAtOffset]
//   - [IDvtVMUFieldInfo.GetLeafFieldAtOffsetLeafOffset]
//   - [IDvtVMUFieldInfo.InitializeSubFieldArray]
//   - [IDvtVMUFieldInfo.IsArrayEntries]
//   - [IDvtVMUFieldInfo.IsArraySize]
//   - [IDvtVMUFieldInfo.IsByref]
//   - [IDvtVMUFieldInfo.IsCapture]
//   - [IDvtVMUFieldInfo.IsKeyField]
//   - [IDvtVMUFieldInfo.IsKeysPointer]
//   - [IDvtVMUFieldInfo.IsStorageBitmapPointer]
//   - [IDvtVMUFieldInfo.IsStorageImplPointer]
//   - [IDvtVMUFieldInfo.IsValueField]
//   - [IDvtVMUFieldInfo.IsValuesPointer]
//   - [IDvtVMUFieldInfo.IvarName]
//   - [IDvtVMUFieldInfo.Kind]
//   - [IDvtVMUFieldInfo.Offset]
//   - [IDvtVMUFieldInfo.PossibleEnumPayloadFieldArray]
//   - [IDvtVMUFieldInfo.ScanType]
//   - [IDvtVMUFieldInfo.ScannableSize]
//   - [IDvtVMUFieldInfo.SerializeWithClassMapSimpleSerializerVersion]
//   - [IDvtVMUFieldInfo.SetTypeName]
//   - [IDvtVMUFieldInfo.Size]
//   - [IDvtVMUFieldInfo.Stride]
//   - [IDvtVMUFieldInfo.SubFieldArray]
//   - [IDvtVMUFieldInfo.SwiftTyperef]
//   - [IDvtVMUFieldInfo.TypeName]
//   - [IDvtVMUFieldInfo.TypeNameMayDescribeReferencedAllocation]
//   - [IDvtVMUFieldInfo.TypedDescription]
//   - [IDvtVMUFieldInfo.InitStorageEntryFieldWithNameTypeKindScanOffsetSizeStrideSubFieldArray]
//   - [IDvtVMUFieldInfo.InitStorageInfoFieldWithNameTypeKindScanOffsetSizeStrideSubFieldArray]
//   - [IDvtVMUFieldInfo.InitSwiftEnumPayloadFieldWithNameTypeKindScanOffsetSizeStridePossibleEnumSubFieldArraySwiftTyperef]
//   - [IDvtVMUFieldInfo.InitWithNameTypeKindScanOffsetSizeStrideSubFieldArraySwiftTyperef]
//   - [IDvtVMUFieldInfo.InitWithNameTypeScanOffsetSize]
//   - [IDvtVMUFieldInfo.InitWithObjcIvarSizeOffsetIvarNameIsARCIs64Bit]
//   - [IDvtVMUFieldInfo.InitWithSerializerClassMapVersionError]
//   - [IDvtVMUFieldInfo.InitWithSerializerClassMapVersionReturnedDestinationLayoutClassInfoIndexError]
type IDvtVMUFieldInfo interface {
	objectivec.IObject

	// Topic: Methods

	_fullIvarNameAtOffsetLeafOffsetDepth(offset uint32, offset2 *uint32, depth uint32) objectivec.IObject
	_setFlags(flags uint32)
	_setIvarName(name objectivec.IObject)
	_setKind(kind uint32)
	_setOffset(offset uint32)
	_setScanType(type_ uint32)
	_setScannableSize(size uint32)
	_setSize(size uint32)
	_setStride(stride uint32)
	BitfieldWidth() uint32
	DescriptionOfFieldValueInObjectMemoryScanner(memory unsafe.Pointer, scanner objectivec.IObject) objectivec.IObject
	DestinationLayout() IDvtVMUClassInfo
	SetDestinationLayout(value IDvtVMUClassInfo)
	Flags() uint32
	FullIvarNameAtOffset(offset uint32) objectivec.IObject
	GetLeafFieldAtOffsetLeafOffset(offset uint32, offset2 *uint32) objectivec.IObject
	InitializeSubFieldArray()
	IsArrayEntries() bool
	IsArraySize() bool
	IsByref() bool
	IsCapture() bool
	IsKeyField() bool
	IsKeysPointer() bool
	IsStorageBitmapPointer() bool
	IsStorageImplPointer() bool
	IsValueField() bool
	IsValuesPointer() bool
	IvarName() string
	Kind() uint32
	Offset() uint32
	PossibleEnumPayloadFieldArray() foundation.INSArray
	ScanType() uint32
	ScannableSize() uint32
	SerializeWithClassMapSimpleSerializerVersion(map_ objectivec.IObject, serializer objectivec.IObject, version uint32)
	SetTypeName(name objectivec.IObject)
	Size() uint32
	Stride() uint32
	SubFieldArray() foundation.INSArray
	SwiftTyperef() unsafe.Pointer
	TypeName() string
	TypeNameMayDescribeReferencedAllocation() bool
	TypedDescription() string
	InitStorageEntryFieldWithNameTypeKindScanOffsetSizeStrideSubFieldArray(name objectivec.IObject, type_ objectivec.IObject, kind uint32, scan uint32, offset uint32, size uint32, stride uint32, array objectivec.IObject) DvtVMUFieldInfo
	InitStorageInfoFieldWithNameTypeKindScanOffsetSizeStrideSubFieldArray(name objectivec.IObject, type_ objectivec.IObject, kind uint32, scan uint32, offset uint32, size uint32, stride uint32, array objectivec.IObject) DvtVMUFieldInfo
	InitSwiftEnumPayloadFieldWithNameTypeKindScanOffsetSizeStridePossibleEnumSubFieldArraySwiftTyperef(name objectivec.IObject, type_ objectivec.IObject, kind uint32, scan uint32, offset uint32, size uint32, stride uint32, array objectivec.IObject, typeref *uint64) DvtVMUFieldInfo
	InitWithNameTypeKindScanOffsetSizeStrideSubFieldArraySwiftTyperef(name objectivec.IObject, type_ objectivec.IObject, kind uint32, scan uint32, offset uint32, size uint32, stride uint32, array objectivec.IObject, typeref *uint64) DvtVMUFieldInfo
	InitWithNameTypeScanOffsetSize(name objectivec.IObject, type_ objectivec.IObject, scan uint32, offset uint32, size uint32) DvtVMUFieldInfo
	InitWithObjcIvarSizeOffsetIvarNameIsARCIs64Bit(ivar ObjcIvarRef, size uint32, offset uint32, name string, arc bool, bit bool) DvtVMUFieldInfo
	InitWithSerializerClassMapVersionError(serializer objectivec.IObject, map_ objectivec.IObject, version uint32) (DvtVMUFieldInfo, error)
	InitWithSerializerClassMapVersionReturnedDestinationLayoutClassInfoIndexError(serializer objectivec.IObject, map_ objectivec.IObject, version uint32, index *uint32) (DvtVMUFieldInfo, error)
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

func NewDvtVMUFieldInfoStorageEntryFieldWithNameTypeKindScanOffsetSizeStrideSubFieldArray(name objectivec.IObject, type_ objectivec.IObject, kind uint32, scan uint32, offset uint32, size uint32, stride uint32, array objectivec.IObject) DvtVMUFieldInfo {
	instance := getDvtVMUFieldInfoClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initStorageEntryFieldWithName:type:kind:scan:offset:size:stride:subFieldArray:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUFieldInfo{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initStorageEntryFieldWithName:type:kind:scan:offset:size:stride:subFieldArray:"), name, type_, kind, scan, offset, size, stride, array)
	return DvtVMUFieldInfoFromID(rv)
}

func NewDvtVMUFieldInfoStorageInfoFieldWithNameTypeKindScanOffsetSizeStrideSubFieldArray(name objectivec.IObject, type_ objectivec.IObject, kind uint32, scan uint32, offset uint32, size uint32, stride uint32, array objectivec.IObject) DvtVMUFieldInfo {
	instance := getDvtVMUFieldInfoClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initStorageInfoFieldWithName:type:kind:scan:offset:size:stride:subFieldArray:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUFieldInfo{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initStorageInfoFieldWithName:type:kind:scan:offset:size:stride:subFieldArray:"), name, type_, kind, scan, offset, size, stride, array)
	return DvtVMUFieldInfoFromID(rv)
}

func NewDvtVMUFieldInfoSwiftEnumPayloadFieldWithNameTypeKindScanOffsetSizeStridePossibleEnumSubFieldArraySwiftTyperef(name objectivec.IObject, type_ objectivec.IObject, kind uint32, scan uint32, offset uint32, size uint32, stride uint32, array objectivec.IObject, typeref *uint64) DvtVMUFieldInfo {
	instance := getDvtVMUFieldInfoClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initSwiftEnumPayloadFieldWithName:type:kind:scan:offset:size:stride:possibleEnumSubFieldArray:swiftTyperef:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUFieldInfo{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initSwiftEnumPayloadFieldWithName:type:kind:scan:offset:size:stride:possibleEnumSubFieldArray:swiftTyperef:"), name, type_, kind, scan, offset, size, stride, array, unsafe.Pointer(typeref))
	return DvtVMUFieldInfoFromID(rv)
}

func NewDvtVMUFieldInfoWithNameTypeKindScanOffsetSizeStrideSubFieldArraySwiftTyperef(name objectivec.IObject, type_ objectivec.IObject, kind uint32, scan uint32, offset uint32, size uint32, stride uint32, array objectivec.IObject, typeref *uint64) DvtVMUFieldInfo {
	instance := getDvtVMUFieldInfoClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithName:type:kind:scan:offset:size:stride:subFieldArray:swiftTyperef:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUFieldInfo{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithName:type:kind:scan:offset:size:stride:subFieldArray:swiftTyperef:"), name, type_, kind, scan, offset, size, stride, array, unsafe.Pointer(typeref))
	return DvtVMUFieldInfoFromID(rv)
}

func NewDvtVMUFieldInfoWithNameTypeScanOffsetSize(name objectivec.IObject, type_ objectivec.IObject, scan uint32, offset uint32, size uint32) DvtVMUFieldInfo {
	instance := getDvtVMUFieldInfoClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithName:type:scan:offset:size:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUFieldInfo{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithName:type:scan:offset:size:"), name, type_, scan, offset, size)
	return DvtVMUFieldInfoFromID(rv)
}

func NewDvtVMUFieldInfoWithObjcIvarSizeOffsetIvarNameIsARCIs64Bit(ivar ObjcIvarRef, size uint32, offset uint32, name string, arc bool, bit bool) DvtVMUFieldInfo {
	instance := getDvtVMUFieldInfoClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithObjcIvar:size:offset:ivarName:isARC:is64Bit:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUFieldInfo{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithObjcIvar:size:offset:ivarName:isARC:is64Bit:"), ivar, size, offset, unsafe.Pointer(unsafe.StringData(name+"\x00")), arc, bit)
	return DvtVMUFieldInfoFromID(rv)
}

func NewDvtVMUFieldInfoWithSerializerClassMapVersionError(serializer objectivec.IObject, map_ objectivec.IObject, version uint32) (DvtVMUFieldInfo, error) {
	var errorPtr objc.ID
	instance := getDvtVMUFieldInfoClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithSerializer:classMap:version:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUFieldInfo{}, &objc.UnrecognizedSelectorError{Selector: "initWithSerializer:classMap:version:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithSerializer:classMap:version:error:"), serializer, map_, version, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return DvtVMUFieldInfo{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return DvtVMUFieldInfo{}, objc.ErrInitFailed
	}
	return DvtVMUFieldInfoFromID(rv), nil
}

func NewDvtVMUFieldInfoWithSerializerClassMapVersionReturnedDestinationLayoutClassInfoIndexError(serializer objectivec.IObject, map_ objectivec.IObject, version uint32, index *uint32) (DvtVMUFieldInfo, error) {
	var errorPtr objc.ID
	instance := getDvtVMUFieldInfoClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithSerializer:classMap:version:returnedDestinationLayoutClassInfoIndex:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUFieldInfo{}, &objc.UnrecognizedSelectorError{Selector: "initWithSerializer:classMap:version:returnedDestinationLayoutClassInfoIndex:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithSerializer:classMap:version:returnedDestinationLayoutClassInfoIndex:error:"), serializer, map_, version, unsafe.Pointer(index), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return DvtVMUFieldInfo{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return DvtVMUFieldInfo{}, objc.ErrInitFailed
	}
	return DvtVMUFieldInfoFromID(rv), nil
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
func (d DvtVMUFieldInfo) _setFlags(flags uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_setFlags:"), flags)
}
func (d DvtVMUFieldInfo) _setIvarName(name objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_setIvarName:"), name)
}
func (d DvtVMUFieldInfo) _setKind(kind uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_setKind:"), kind)
}
func (d DvtVMUFieldInfo) _setOffset(offset uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_setOffset:"), offset)
}
func (d DvtVMUFieldInfo) _setScanType(type_ uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_setScanType:"), type_)
}
func (d DvtVMUFieldInfo) _setScannableSize(size uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_setScannableSize:"), size)
}
func (d DvtVMUFieldInfo) _setSize(size uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_setSize:"), size)
}
func (d DvtVMUFieldInfo) _setStride(stride uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_setStride:"), stride)
}
func (d DvtVMUFieldInfo) DescriptionOfFieldValueInObjectMemoryScanner(memory unsafe.Pointer, scanner objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("descriptionOfFieldValueInObjectMemory:scanner:"), memory, scanner)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUFieldInfo) FullIvarNameAtOffset(offset uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("fullIvarNameAtOffset:"), offset)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUFieldInfo) GetLeafFieldAtOffsetLeafOffset(offset uint32, offset2 *uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("getLeafFieldAtOffset:leafOffset:"), offset, unsafe.Pointer(offset2))
	return objectivec.Object{ID: rv}
}
func (d DvtVMUFieldInfo) InitializeSubFieldArray() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("initializeSubFieldArray"))
}
func (d DvtVMUFieldInfo) SerializeWithClassMapSimpleSerializerVersion(map_ objectivec.IObject, serializer objectivec.IObject, version uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("serializeWithClassMap:simpleSerializer:version:"), map_, serializer, version)
}
func (d DvtVMUFieldInfo) SetTypeName(name objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setTypeName:"), name)
}
func (d DvtVMUFieldInfo) InitStorageEntryFieldWithNameTypeKindScanOffsetSizeStrideSubFieldArray(name objectivec.IObject, type_ objectivec.IObject, kind uint32, scan uint32, offset uint32, size uint32, stride uint32, array objectivec.IObject) DvtVMUFieldInfo {
	rv := objc.SendIfResponds[DvtVMUFieldInfo](d.ID, objc.Sel("initStorageEntryFieldWithName:type:kind:scan:offset:size:stride:subFieldArray:"), name, type_, kind, scan, offset, size, stride, array)
	return rv
}
func (d DvtVMUFieldInfo) InitStorageInfoFieldWithNameTypeKindScanOffsetSizeStrideSubFieldArray(name objectivec.IObject, type_ objectivec.IObject, kind uint32, scan uint32, offset uint32, size uint32, stride uint32, array objectivec.IObject) DvtVMUFieldInfo {
	rv := objc.SendIfResponds[DvtVMUFieldInfo](d.ID, objc.Sel("initStorageInfoFieldWithName:type:kind:scan:offset:size:stride:subFieldArray:"), name, type_, kind, scan, offset, size, stride, array)
	return rv
}
func (d DvtVMUFieldInfo) InitSwiftEnumPayloadFieldWithNameTypeKindScanOffsetSizeStridePossibleEnumSubFieldArraySwiftTyperef(name objectivec.IObject, type_ objectivec.IObject, kind uint32, scan uint32, offset uint32, size uint32, stride uint32, array objectivec.IObject, typeref *uint64) DvtVMUFieldInfo {
	rv := objc.SendIfResponds[DvtVMUFieldInfo](d.ID, objc.Sel("initSwiftEnumPayloadFieldWithName:type:kind:scan:offset:size:stride:possibleEnumSubFieldArray:swiftTyperef:"), name, type_, kind, scan, offset, size, stride, array, unsafe.Pointer(typeref))
	return rv
}
func (d DvtVMUFieldInfo) InitWithNameTypeKindScanOffsetSizeStrideSubFieldArraySwiftTyperef(name objectivec.IObject, type_ objectivec.IObject, kind uint32, scan uint32, offset uint32, size uint32, stride uint32, array objectivec.IObject, typeref *uint64) DvtVMUFieldInfo {
	rv := objc.SendIfResponds[DvtVMUFieldInfo](d.ID, objc.Sel("initWithName:type:kind:scan:offset:size:stride:subFieldArray:swiftTyperef:"), name, type_, kind, scan, offset, size, stride, array, unsafe.Pointer(typeref))
	return rv
}
func (d DvtVMUFieldInfo) InitWithNameTypeScanOffsetSize(name objectivec.IObject, type_ objectivec.IObject, scan uint32, offset uint32, size uint32) DvtVMUFieldInfo {
	rv := objc.SendIfResponds[DvtVMUFieldInfo](d.ID, objc.Sel("initWithName:type:scan:offset:size:"), name, type_, scan, offset, size)
	return rv
}
func (d DvtVMUFieldInfo) InitWithObjcIvarSizeOffsetIvarNameIsARCIs64Bit(ivar ObjcIvarRef, size uint32, offset uint32, name string, arc bool, bit bool) DvtVMUFieldInfo {
	rv := objc.SendIfResponds[DvtVMUFieldInfo](d.ID, objc.Sel("initWithObjcIvar:size:offset:ivarName:isARC:is64Bit:"), ivar, size, offset, unsafe.Pointer(unsafe.StringData(name+"\x00")), arc, bit)
	return rv
}
func (d DvtVMUFieldInfo) InitWithSerializerClassMapVersionError(serializer objectivec.IObject, map_ objectivec.IObject, version uint32) (DvtVMUFieldInfo, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("initWithSerializer:classMap:version:error:"), serializer, map_, version, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return *new(DvtVMUFieldInfo), foundation.NSErrorFrom(errorPtr)
	}
	return DvtVMUFieldInfoFromID(rv), nil

}
func (d DvtVMUFieldInfo) InitWithSerializerClassMapVersionReturnedDestinationLayoutClassInfoIndexError(serializer objectivec.IObject, map_ objectivec.IObject, version uint32, index *uint32) (DvtVMUFieldInfo, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("initWithSerializer:classMap:version:returnedDestinationLayoutClassInfoIndex:error:"), serializer, map_, version, unsafe.Pointer(index), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return *new(DvtVMUFieldInfo), foundation.NSErrorFrom(errorPtr)
	}
	return DvtVMUFieldInfoFromID(rv), nil

}

func (d DvtVMUFieldInfo) BitfieldWidth() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("bitfieldWidth"))
	return rv
}
func (d DvtVMUFieldInfo) DestinationLayout() IDvtVMUClassInfo {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("destinationLayout"))
	return DvtVMUClassInfoFromID(objc.ID(rv))
}
func (d DvtVMUFieldInfo) SetDestinationLayout(value IDvtVMUClassInfo) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setDestinationLayout:"), value)
}
func (d DvtVMUFieldInfo) Flags() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("flags"))
	return rv
}
func (d DvtVMUFieldInfo) IsArrayEntries() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isArrayEntries"))
	return rv
}
func (d DvtVMUFieldInfo) IsArraySize() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isArraySize"))
	return rv
}
func (d DvtVMUFieldInfo) IsByref() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isByref"))
	return rv
}
func (d DvtVMUFieldInfo) IsCapture() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isCapture"))
	return rv
}
func (d DvtVMUFieldInfo) IsKeyField() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isKeyField"))
	return rv
}
func (d DvtVMUFieldInfo) IsKeysPointer() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isKeysPointer"))
	return rv
}
func (d DvtVMUFieldInfo) IsStorageBitmapPointer() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isStorageBitmapPointer"))
	return rv
}
func (d DvtVMUFieldInfo) IsStorageImplPointer() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isStorageImplPointer"))
	return rv
}
func (d DvtVMUFieldInfo) IsValueField() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isValueField"))
	return rv
}
func (d DvtVMUFieldInfo) IsValuesPointer() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isValuesPointer"))
	return rv
}
func (d DvtVMUFieldInfo) IvarName() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("ivarName"))
	return foundation.NSStringFromID(rv).String()
}
func (d DvtVMUFieldInfo) Kind() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("kind"))
	return rv
}
func (d DvtVMUFieldInfo) Offset() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("offset"))
	return rv
}
func (d DvtVMUFieldInfo) PossibleEnumPayloadFieldArray() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("possibleEnumPayloadFieldArray"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (d DvtVMUFieldInfo) ScanType() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("scanType"))
	return rv
}
func (d DvtVMUFieldInfo) ScannableSize() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("scannableSize"))
	return rv
}
func (d DvtVMUFieldInfo) Size() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("size"))
	return rv
}
func (d DvtVMUFieldInfo) Stride() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("stride"))
	return rv
}
func (d DvtVMUFieldInfo) SubFieldArray() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("subFieldArray"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (d DvtVMUFieldInfo) SwiftTyperef() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("swiftTyperef"))
	return rv
}
func (d DvtVMUFieldInfo) TypeName() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("typeName"))
	return foundation.NSStringFromID(rv).String()
}
func (d DvtVMUFieldInfo) TypeNameMayDescribeReferencedAllocation() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("typeNameMayDescribeReferencedAllocation"))
	return rv
}
func (d DvtVMUFieldInfo) TypedDescription() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("typedDescription"))
	return foundation.NSStringFromID(rv).String()
}
