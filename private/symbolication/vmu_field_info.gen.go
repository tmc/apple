// Code generated from Apple documentation for symbolication. DO NOT EDIT.

package symbolication

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VMUFieldInfo] class.
var (
	_VMUFieldInfoClass     VMUFieldInfoClass
	_VMUFieldInfoClassOnce sync.Once
)

func getVMUFieldInfoClass() VMUFieldInfoClass {
	_VMUFieldInfoClassOnce.Do(func() {
		_VMUFieldInfoClass = VMUFieldInfoClass{class: objc.GetClass("VMUFieldInfo")}
	})
	return _VMUFieldInfoClass
}

// GetVMUFieldInfoClass returns the class object for VMUFieldInfo.
func GetVMUFieldInfoClass() VMUFieldInfoClass {
	return getVMUFieldInfoClass()
}

type VMUFieldInfoClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (vc VMUFieldInfoClass) Class() objc.Class {
	return vc.class
}

// Alloc allocates memory for a new instance of the class.
func (vc VMUFieldInfoClass) Alloc() VMUFieldInfo {
	rv := objc.SendIfResponds[VMUFieldInfo](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [VMUFieldInfo._fullIvarNameAtOffsetLeafOffsetDepth]
//   - [VMUFieldInfo._setFlags]
//   - [VMUFieldInfo._setIvarName]
//   - [VMUFieldInfo._setKind]
//   - [VMUFieldInfo._setOffset]
//   - [VMUFieldInfo._setScanType]
//   - [VMUFieldInfo._setScannableSize]
//   - [VMUFieldInfo._setSize]
//   - [VMUFieldInfo._setStride]
//   - [VMUFieldInfo.BitfieldWidth]
//   - [VMUFieldInfo.DescriptionOfFieldValueInObjectMemoryScanner]
//   - [VMUFieldInfo.DestinationLayout]
//   - [VMUFieldInfo.SetDestinationLayout]
//   - [VMUFieldInfo.Flags]
//   - [VMUFieldInfo.FullIvarNameAtOffset]
//   - [VMUFieldInfo.GetLeafFieldAtOffsetLeafOffset]
//   - [VMUFieldInfo.InitializeSubFieldArray]
//   - [VMUFieldInfo.IsArrayEntries]
//   - [VMUFieldInfo.IsArraySize]
//   - [VMUFieldInfo.IsByref]
//   - [VMUFieldInfo.IsCapture]
//   - [VMUFieldInfo.IsKeyField]
//   - [VMUFieldInfo.IsKeysPointer]
//   - [VMUFieldInfo.IsStorageBitmapPointer]
//   - [VMUFieldInfo.IsStorageImplPointer]
//   - [VMUFieldInfo.IsValueField]
//   - [VMUFieldInfo.IsValuesPointer]
//   - [VMUFieldInfo.IvarName]
//   - [VMUFieldInfo.Kind]
//   - [VMUFieldInfo.Offset]
//   - [VMUFieldInfo.PossibleEnumPayloadFieldArray]
//   - [VMUFieldInfo.ScanType]
//   - [VMUFieldInfo.ScannableSize]
//   - [VMUFieldInfo.SerializeWithClassMapSimpleSerializerVersion]
//   - [VMUFieldInfo.SetTypeName]
//   - [VMUFieldInfo.Size]
//   - [VMUFieldInfo.Stride]
//   - [VMUFieldInfo.SubFieldArray]
//   - [VMUFieldInfo.SwiftTyperef]
//   - [VMUFieldInfo.TypeName]
//   - [VMUFieldInfo.TypeNameMayDescribeReferencedAllocation]
//   - [VMUFieldInfo.TypedDescription]
//   - [VMUFieldInfo.InitStorageEntryFieldWithNameTypeKindScanOffsetSizeStrideSubFieldArray]
//   - [VMUFieldInfo.InitStorageInfoFieldWithNameTypeKindScanOffsetSizeStrideSubFieldArray]
//   - [VMUFieldInfo.InitSwiftEnumPayloadFieldWithNameTypeKindScanOffsetSizeStridePossibleEnumSubFieldArraySwiftTyperef]
//   - [VMUFieldInfo.InitWithNameTypeKindScanOffsetSizeStrideSubFieldArraySwiftTyperef]
//   - [VMUFieldInfo.InitWithNameTypeScanOffsetSize]
//   - [VMUFieldInfo.InitWithObjcIvarSizeOffsetIvarNameIsARCIs64Bit]
//   - [VMUFieldInfo.InitWithSerializerClassMapVersionError]
//   - [VMUFieldInfo.InitWithSerializerClassMapVersionReturnedDestinationLayoutClassInfoIndexError]
type VMUFieldInfo struct {
	objectivec.Object
}

// VMUFieldInfoFromID constructs a [VMUFieldInfo] from an objc.ID.
func VMUFieldInfoFromID(id objc.ID) VMUFieldInfo {
	return VMUFieldInfo{objectivec.Object{ID: id}}
}

// Ensure VMUFieldInfo implements IVMUFieldInfo.
var _ IVMUFieldInfo = VMUFieldInfo{}

// An interface definition for the [VMUFieldInfo] class.
//
// # Methods
//
//   - [IVMUFieldInfo._fullIvarNameAtOffsetLeafOffsetDepth]
//   - [IVMUFieldInfo._setFlags]
//   - [IVMUFieldInfo._setIvarName]
//   - [IVMUFieldInfo._setKind]
//   - [IVMUFieldInfo._setOffset]
//   - [IVMUFieldInfo._setScanType]
//   - [IVMUFieldInfo._setScannableSize]
//   - [IVMUFieldInfo._setSize]
//   - [IVMUFieldInfo._setStride]
//   - [IVMUFieldInfo.BitfieldWidth]
//   - [IVMUFieldInfo.DescriptionOfFieldValueInObjectMemoryScanner]
//   - [IVMUFieldInfo.DestinationLayout]
//   - [IVMUFieldInfo.SetDestinationLayout]
//   - [IVMUFieldInfo.Flags]
//   - [IVMUFieldInfo.FullIvarNameAtOffset]
//   - [IVMUFieldInfo.GetLeafFieldAtOffsetLeafOffset]
//   - [IVMUFieldInfo.InitializeSubFieldArray]
//   - [IVMUFieldInfo.IsArrayEntries]
//   - [IVMUFieldInfo.IsArraySize]
//   - [IVMUFieldInfo.IsByref]
//   - [IVMUFieldInfo.IsCapture]
//   - [IVMUFieldInfo.IsKeyField]
//   - [IVMUFieldInfo.IsKeysPointer]
//   - [IVMUFieldInfo.IsStorageBitmapPointer]
//   - [IVMUFieldInfo.IsStorageImplPointer]
//   - [IVMUFieldInfo.IsValueField]
//   - [IVMUFieldInfo.IsValuesPointer]
//   - [IVMUFieldInfo.IvarName]
//   - [IVMUFieldInfo.Kind]
//   - [IVMUFieldInfo.Offset]
//   - [IVMUFieldInfo.PossibleEnumPayloadFieldArray]
//   - [IVMUFieldInfo.ScanType]
//   - [IVMUFieldInfo.ScannableSize]
//   - [IVMUFieldInfo.SerializeWithClassMapSimpleSerializerVersion]
//   - [IVMUFieldInfo.SetTypeName]
//   - [IVMUFieldInfo.Size]
//   - [IVMUFieldInfo.Stride]
//   - [IVMUFieldInfo.SubFieldArray]
//   - [IVMUFieldInfo.SwiftTyperef]
//   - [IVMUFieldInfo.TypeName]
//   - [IVMUFieldInfo.TypeNameMayDescribeReferencedAllocation]
//   - [IVMUFieldInfo.TypedDescription]
//   - [IVMUFieldInfo.InitStorageEntryFieldWithNameTypeKindScanOffsetSizeStrideSubFieldArray]
//   - [IVMUFieldInfo.InitStorageInfoFieldWithNameTypeKindScanOffsetSizeStrideSubFieldArray]
//   - [IVMUFieldInfo.InitSwiftEnumPayloadFieldWithNameTypeKindScanOffsetSizeStridePossibleEnumSubFieldArraySwiftTyperef]
//   - [IVMUFieldInfo.InitWithNameTypeKindScanOffsetSizeStrideSubFieldArraySwiftTyperef]
//   - [IVMUFieldInfo.InitWithNameTypeScanOffsetSize]
//   - [IVMUFieldInfo.InitWithObjcIvarSizeOffsetIvarNameIsARCIs64Bit]
//   - [IVMUFieldInfo.InitWithSerializerClassMapVersionError]
//   - [IVMUFieldInfo.InitWithSerializerClassMapVersionReturnedDestinationLayoutClassInfoIndexError]
type IVMUFieldInfo interface {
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
	DestinationLayout() IVMUClassInfo
	SetDestinationLayout(value IVMUClassInfo)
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
	InitStorageEntryFieldWithNameTypeKindScanOffsetSizeStrideSubFieldArray(name objectivec.IObject, type_ objectivec.IObject, kind uint32, scan uint32, offset uint32, size uint32, stride uint32, array objectivec.IObject) VMUFieldInfo
	InitStorageInfoFieldWithNameTypeKindScanOffsetSizeStrideSubFieldArray(name objectivec.IObject, type_ objectivec.IObject, kind uint32, scan uint32, offset uint32, size uint32, stride uint32, array objectivec.IObject) VMUFieldInfo
	InitSwiftEnumPayloadFieldWithNameTypeKindScanOffsetSizeStridePossibleEnumSubFieldArraySwiftTyperef(name objectivec.IObject, type_ objectivec.IObject, kind uint32, scan uint32, offset uint32, size uint32, stride uint32, array objectivec.IObject, typeref *uint64) VMUFieldInfo
	InitWithNameTypeKindScanOffsetSizeStrideSubFieldArraySwiftTyperef(name objectivec.IObject, type_ objectivec.IObject, kind uint32, scan uint32, offset uint32, size uint32, stride uint32, array objectivec.IObject, typeref *uint64) VMUFieldInfo
	InitWithNameTypeScanOffsetSize(name objectivec.IObject, type_ objectivec.IObject, scan uint32, offset uint32, size uint32) VMUFieldInfo
	InitWithObjcIvarSizeOffsetIvarNameIsARCIs64Bit(ivar ObjcIvarRef, size uint32, offset uint32, name string, arc bool, bit bool) VMUFieldInfo
	InitWithSerializerClassMapVersionError(serializer objectivec.IObject, map_ objectivec.IObject, version uint32) (VMUFieldInfo, error)
	InitWithSerializerClassMapVersionReturnedDestinationLayoutClassInfoIndexError(serializer objectivec.IObject, map_ objectivec.IObject, version uint32, index *uint32) (VMUFieldInfo, error)
}

// Init initializes the instance.
func (v VMUFieldInfo) Init() VMUFieldInfo {
	rv := objc.SendIfResponds[VMUFieldInfo](v.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (v VMUFieldInfo) Autorelease() VMUFieldInfo {
	rv := objc.SendIfResponds[VMUFieldInfo](v.ID, objc.Sel("autorelease"))
	return rv
}

// NewVMUFieldInfo creates a new VMUFieldInfo instance.
func NewVMUFieldInfo() VMUFieldInfo {
	class := getVMUFieldInfoClass()
	rv := objc.SendIfResponds[VMUFieldInfo](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewVMUFieldInfoStorageEntryFieldWithNameTypeKindScanOffsetSizeStrideSubFieldArray(name objectivec.IObject, type_ objectivec.IObject, kind uint32, scan uint32, offset uint32, size uint32, stride uint32, array objectivec.IObject) VMUFieldInfo {
	instance := getVMUFieldInfoClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initStorageEntryFieldWithName:type:kind:scan:offset:size:stride:subFieldArray:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUFieldInfo{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initStorageEntryFieldWithName:type:kind:scan:offset:size:stride:subFieldArray:"), name, type_, kind, scan, offset, size, stride, array)
	return VMUFieldInfoFromID(rv)
}

func NewVMUFieldInfoStorageInfoFieldWithNameTypeKindScanOffsetSizeStrideSubFieldArray(name objectivec.IObject, type_ objectivec.IObject, kind uint32, scan uint32, offset uint32, size uint32, stride uint32, array objectivec.IObject) VMUFieldInfo {
	instance := getVMUFieldInfoClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initStorageInfoFieldWithName:type:kind:scan:offset:size:stride:subFieldArray:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUFieldInfo{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initStorageInfoFieldWithName:type:kind:scan:offset:size:stride:subFieldArray:"), name, type_, kind, scan, offset, size, stride, array)
	return VMUFieldInfoFromID(rv)
}

func NewVMUFieldInfoSwiftEnumPayloadFieldWithNameTypeKindScanOffsetSizeStridePossibleEnumSubFieldArraySwiftTyperef(name objectivec.IObject, type_ objectivec.IObject, kind uint32, scan uint32, offset uint32, size uint32, stride uint32, array objectivec.IObject, typeref *uint64) VMUFieldInfo {
	instance := getVMUFieldInfoClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initSwiftEnumPayloadFieldWithName:type:kind:scan:offset:size:stride:possibleEnumSubFieldArray:swiftTyperef:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUFieldInfo{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initSwiftEnumPayloadFieldWithName:type:kind:scan:offset:size:stride:possibleEnumSubFieldArray:swiftTyperef:"), name, type_, kind, scan, offset, size, stride, array, unsafe.Pointer(typeref))
	return VMUFieldInfoFromID(rv)
}

func NewVMUFieldInfoWithNameTypeKindScanOffsetSizeStrideSubFieldArraySwiftTyperef(name objectivec.IObject, type_ objectivec.IObject, kind uint32, scan uint32, offset uint32, size uint32, stride uint32, array objectivec.IObject, typeref *uint64) VMUFieldInfo {
	instance := getVMUFieldInfoClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithName:type:kind:scan:offset:size:stride:subFieldArray:swiftTyperef:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUFieldInfo{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithName:type:kind:scan:offset:size:stride:subFieldArray:swiftTyperef:"), name, type_, kind, scan, offset, size, stride, array, unsafe.Pointer(typeref))
	return VMUFieldInfoFromID(rv)
}

func NewVMUFieldInfoWithNameTypeScanOffsetSize(name objectivec.IObject, type_ objectivec.IObject, scan uint32, offset uint32, size uint32) VMUFieldInfo {
	instance := getVMUFieldInfoClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithName:type:scan:offset:size:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUFieldInfo{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithName:type:scan:offset:size:"), name, type_, scan, offset, size)
	return VMUFieldInfoFromID(rv)
}

func NewVMUFieldInfoWithObjcIvarSizeOffsetIvarNameIsARCIs64Bit(ivar ObjcIvarRef, size uint32, offset uint32, name string, arc bool, bit bool) VMUFieldInfo {
	instance := getVMUFieldInfoClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithObjcIvar:size:offset:ivarName:isARC:is64Bit:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUFieldInfo{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithObjcIvar:size:offset:ivarName:isARC:is64Bit:"), ivar, size, offset, unsafe.Pointer(unsafe.StringData(name+"\x00")), arc, bit)
	return VMUFieldInfoFromID(rv)
}

func NewVMUFieldInfoWithSerializerClassMapVersionError(serializer objectivec.IObject, map_ objectivec.IObject, version uint32) (VMUFieldInfo, error) {
	var errorPtr objc.ID
	instance := getVMUFieldInfoClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithSerializer:classMap:version:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUFieldInfo{}, &objc.UnrecognizedSelectorError{Selector: "initWithSerializer:classMap:version:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithSerializer:classMap:version:error:"), serializer, map_, version, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return VMUFieldInfo{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return VMUFieldInfo{}, objc.ErrInitFailed
	}
	return VMUFieldInfoFromID(rv), nil
}

func NewVMUFieldInfoWithSerializerClassMapVersionReturnedDestinationLayoutClassInfoIndexError(serializer objectivec.IObject, map_ objectivec.IObject, version uint32, index *uint32) (VMUFieldInfo, error) {
	var errorPtr objc.ID
	instance := getVMUFieldInfoClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithSerializer:classMap:version:returnedDestinationLayoutClassInfoIndex:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUFieldInfo{}, &objc.UnrecognizedSelectorError{Selector: "initWithSerializer:classMap:version:returnedDestinationLayoutClassInfoIndex:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithSerializer:classMap:version:returnedDestinationLayoutClassInfoIndex:error:"), serializer, map_, version, unsafe.Pointer(index), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return VMUFieldInfo{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return VMUFieldInfo{}, objc.ErrInitFailed
	}
	return VMUFieldInfoFromID(rv), nil
}

func (v VMUFieldInfo) _fullIvarNameAtOffsetLeafOffsetDepth(offset uint32, offset2 *uint32, depth uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_fullIvarNameAtOffset:leafOffset:depth:"), offset, unsafe.Pointer(offset2), depth)
	return objectivec.Object{ID: rv}
}

// FullIvarNameAtOffsetLeafOffsetDepth is an exported wrapper for the private method _fullIvarNameAtOffsetLeafOffsetDepth.
func (v VMUFieldInfo) FullIvarNameAtOffsetLeafOffsetDepth(offset uint32, offset2 *uint32, depth uint32) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_fullIvarNameAtOffset:leafOffset:depth:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_fullIvarNameAtOffset:leafOffset:depth:"}
		return nil, err
	}
	return v._fullIvarNameAtOffsetLeafOffsetDepth(offset, offset2, depth), nil
}

// CanFullIvarNameAtOffsetLeafOffsetDepth reports whether the receiver responds to the private selector _fullIvarNameAtOffset:leafOffset:depth:.
func (v VMUFieldInfo) CanFullIvarNameAtOffsetLeafOffsetDepth() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_fullIvarNameAtOffset:leafOffset:depth:"))
}
func (v VMUFieldInfo) _setFlags(flags uint32) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setFlags:"), flags)
}
func (v VMUFieldInfo) _setIvarName(name objectivec.IObject) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setIvarName:"), name)
}
func (v VMUFieldInfo) _setKind(kind uint32) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setKind:"), kind)
}
func (v VMUFieldInfo) _setOffset(offset uint32) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setOffset:"), offset)
}
func (v VMUFieldInfo) _setScanType(type_ uint32) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setScanType:"), type_)
}
func (v VMUFieldInfo) _setScannableSize(size uint32) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setScannableSize:"), size)
}
func (v VMUFieldInfo) _setSize(size uint32) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setSize:"), size)
}
func (v VMUFieldInfo) _setStride(stride uint32) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setStride:"), stride)
}
func (v VMUFieldInfo) DescriptionOfFieldValueInObjectMemoryScanner(memory unsafe.Pointer, scanner objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("descriptionOfFieldValueInObjectMemory:scanner:"), memory, scanner)
	return objectivec.Object{ID: rv}
}
func (v VMUFieldInfo) FullIvarNameAtOffset(offset uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("fullIvarNameAtOffset:"), offset)
	return objectivec.Object{ID: rv}
}
func (v VMUFieldInfo) GetLeafFieldAtOffsetLeafOffset(offset uint32, offset2 *uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("getLeafFieldAtOffset:leafOffset:"), offset, unsafe.Pointer(offset2))
	return objectivec.Object{ID: rv}
}
func (v VMUFieldInfo) InitializeSubFieldArray() {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("initializeSubFieldArray"))
}
func (v VMUFieldInfo) SerializeWithClassMapSimpleSerializerVersion(map_ objectivec.IObject, serializer objectivec.IObject, version uint32) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("serializeWithClassMap:simpleSerializer:version:"), map_, serializer, version)
}
func (v VMUFieldInfo) SetTypeName(name objectivec.IObject) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setTypeName:"), name)
}
func (v VMUFieldInfo) InitStorageEntryFieldWithNameTypeKindScanOffsetSizeStrideSubFieldArray(name objectivec.IObject, type_ objectivec.IObject, kind uint32, scan uint32, offset uint32, size uint32, stride uint32, array objectivec.IObject) VMUFieldInfo {
	rv := objc.SendIfResponds[VMUFieldInfo](v.ID, objc.Sel("initStorageEntryFieldWithName:type:kind:scan:offset:size:stride:subFieldArray:"), name, type_, kind, scan, offset, size, stride, array)
	return rv
}
func (v VMUFieldInfo) InitStorageInfoFieldWithNameTypeKindScanOffsetSizeStrideSubFieldArray(name objectivec.IObject, type_ objectivec.IObject, kind uint32, scan uint32, offset uint32, size uint32, stride uint32, array objectivec.IObject) VMUFieldInfo {
	rv := objc.SendIfResponds[VMUFieldInfo](v.ID, objc.Sel("initStorageInfoFieldWithName:type:kind:scan:offset:size:stride:subFieldArray:"), name, type_, kind, scan, offset, size, stride, array)
	return rv
}
func (v VMUFieldInfo) InitSwiftEnumPayloadFieldWithNameTypeKindScanOffsetSizeStridePossibleEnumSubFieldArraySwiftTyperef(name objectivec.IObject, type_ objectivec.IObject, kind uint32, scan uint32, offset uint32, size uint32, stride uint32, array objectivec.IObject, typeref *uint64) VMUFieldInfo {
	rv := objc.SendIfResponds[VMUFieldInfo](v.ID, objc.Sel("initSwiftEnumPayloadFieldWithName:type:kind:scan:offset:size:stride:possibleEnumSubFieldArray:swiftTyperef:"), name, type_, kind, scan, offset, size, stride, array, unsafe.Pointer(typeref))
	return rv
}
func (v VMUFieldInfo) InitWithNameTypeKindScanOffsetSizeStrideSubFieldArraySwiftTyperef(name objectivec.IObject, type_ objectivec.IObject, kind uint32, scan uint32, offset uint32, size uint32, stride uint32, array objectivec.IObject, typeref *uint64) VMUFieldInfo {
	rv := objc.SendIfResponds[VMUFieldInfo](v.ID, objc.Sel("initWithName:type:kind:scan:offset:size:stride:subFieldArray:swiftTyperef:"), name, type_, kind, scan, offset, size, stride, array, unsafe.Pointer(typeref))
	return rv
}
func (v VMUFieldInfo) InitWithNameTypeScanOffsetSize(name objectivec.IObject, type_ objectivec.IObject, scan uint32, offset uint32, size uint32) VMUFieldInfo {
	rv := objc.SendIfResponds[VMUFieldInfo](v.ID, objc.Sel("initWithName:type:scan:offset:size:"), name, type_, scan, offset, size)
	return rv
}
func (v VMUFieldInfo) InitWithObjcIvarSizeOffsetIvarNameIsARCIs64Bit(ivar ObjcIvarRef, size uint32, offset uint32, name string, arc bool, bit bool) VMUFieldInfo {
	rv := objc.SendIfResponds[VMUFieldInfo](v.ID, objc.Sel("initWithObjcIvar:size:offset:ivarName:isARC:is64Bit:"), ivar, size, offset, unsafe.Pointer(unsafe.StringData(name+"\x00")), arc, bit)
	return rv
}
func (v VMUFieldInfo) InitWithSerializerClassMapVersionError(serializer objectivec.IObject, map_ objectivec.IObject, version uint32) (VMUFieldInfo, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("initWithSerializer:classMap:version:error:"), serializer, map_, version, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return VMUFieldInfo{}, foundation.NSErrorFrom(errorPtr)
	}
	return VMUFieldInfoFromID(rv), nil

}
func (v VMUFieldInfo) InitWithSerializerClassMapVersionReturnedDestinationLayoutClassInfoIndexError(serializer objectivec.IObject, map_ objectivec.IObject, version uint32, index *uint32) (VMUFieldInfo, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("initWithSerializer:classMap:version:returnedDestinationLayoutClassInfoIndex:error:"), serializer, map_, version, unsafe.Pointer(index), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return VMUFieldInfo{}, foundation.NSErrorFrom(errorPtr)
	}
	return VMUFieldInfoFromID(rv), nil

}

func (v VMUFieldInfo) BitfieldWidth() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("bitfieldWidth"))
	return rv
}
func (v VMUFieldInfo) DestinationLayout() IVMUClassInfo {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("destinationLayout"))
	return VMUClassInfoFromID(objc.ID(rv))
}
func (v VMUFieldInfo) SetDestinationLayout(value IVMUClassInfo) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setDestinationLayout:"), value)
}
func (v VMUFieldInfo) Flags() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("flags"))
	return rv
}
func (v VMUFieldInfo) IsArrayEntries() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("isArrayEntries"))
	return rv
}
func (v VMUFieldInfo) IsArraySize() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("isArraySize"))
	return rv
}
func (v VMUFieldInfo) IsByref() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("isByref"))
	return rv
}
func (v VMUFieldInfo) IsCapture() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("isCapture"))
	return rv
}
func (v VMUFieldInfo) IsKeyField() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("isKeyField"))
	return rv
}
func (v VMUFieldInfo) IsKeysPointer() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("isKeysPointer"))
	return rv
}
func (v VMUFieldInfo) IsStorageBitmapPointer() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("isStorageBitmapPointer"))
	return rv
}
func (v VMUFieldInfo) IsStorageImplPointer() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("isStorageImplPointer"))
	return rv
}
func (v VMUFieldInfo) IsValueField() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("isValueField"))
	return rv
}
func (v VMUFieldInfo) IsValuesPointer() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("isValuesPointer"))
	return rv
}
func (v VMUFieldInfo) IvarName() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("ivarName"))
	return foundation.NSStringFromID(rv).String()
}
func (v VMUFieldInfo) Kind() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("kind"))
	return rv
}
func (v VMUFieldInfo) Offset() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("offset"))
	return rv
}
func (v VMUFieldInfo) PossibleEnumPayloadFieldArray() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("possibleEnumPayloadFieldArray"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (v VMUFieldInfo) ScanType() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("scanType"))
	return rv
}
func (v VMUFieldInfo) ScannableSize() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("scannableSize"))
	return rv
}
func (v VMUFieldInfo) Size() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("size"))
	return rv
}
func (v VMUFieldInfo) Stride() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("stride"))
	return rv
}
func (v VMUFieldInfo) SubFieldArray() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("subFieldArray"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (v VMUFieldInfo) SwiftTyperef() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](v.ID, objc.Sel("swiftTyperef"))
	return rv
}
func (v VMUFieldInfo) TypeName() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("typeName"))
	return foundation.NSStringFromID(rv).String()
}
func (v VMUFieldInfo) TypeNameMayDescribeReferencedAllocation() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("typeNameMayDescribeReferencedAllocation"))
	return rv
}
func (v VMUFieldInfo) TypedDescription() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("typedDescription"))
	return foundation.NSStringFromID(rv).String()
}
