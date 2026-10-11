// Code generated from Apple documentation for symbolicationdt. DO NOT EDIT.

package symbolicationdt

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DvtVMUMutableFieldInfo] class.
var (
	_DvtVMUMutableFieldInfoClass     DvtVMUMutableFieldInfoClass
	_DvtVMUMutableFieldInfoClassOnce sync.Once
)

func getDvtVMUMutableFieldInfoClass() DvtVMUMutableFieldInfoClass {
	_DvtVMUMutableFieldInfoClassOnce.Do(func() {
		_DvtVMUMutableFieldInfoClass = DvtVMUMutableFieldInfoClass{class: objc.GetClass("DVT_VMUMutableFieldInfo")}
	})
	return _DvtVMUMutableFieldInfoClass
}

// GetDvtVMUMutableFieldInfoClass returns the class object for DVT_VMUMutableFieldInfo.
func GetDvtVMUMutableFieldInfoClass() DvtVMUMutableFieldInfoClass {
	return getDvtVMUMutableFieldInfoClass()
}

type DvtVMUMutableFieldInfoClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DvtVMUMutableFieldInfoClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DvtVMUMutableFieldInfoClass) Alloc() DvtVMUMutableFieldInfo {
	rv := objc.SendIfResponds[DvtVMUMutableFieldInfo](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DvtVMUMutableFieldInfo.MutateTypeFieldsRecursivelyWithBlockParentOffset]
//   - [DvtVMUMutableFieldInfo.ReplaceFieldRecursivelyAtOffsetWithField]
//   - [DvtVMUMutableFieldInfo.AddSubField]
type DvtVMUMutableFieldInfo struct {
	DvtVMUFieldInfo
}

// DvtVMUMutableFieldInfoFromID constructs a [DvtVMUMutableFieldInfo] from an objc.ID.
func DvtVMUMutableFieldInfoFromID(id objc.ID) DvtVMUMutableFieldInfo {
	return DvtVMUMutableFieldInfo{DvtVMUFieldInfo: DvtVMUFieldInfoFromID(id)}
}

// DVT_VMUMutableFieldInfoFromID is an alias for [DvtVMUMutableFieldInfoFromID] for cross-framework compatibility.
func DVT_VMUMutableFieldInfoFromID(id objc.ID) DvtVMUMutableFieldInfo {
	return DvtVMUMutableFieldInfoFromID(id)
}

// Ensure DvtVMUMutableFieldInfo implements IDvtVMUMutableFieldInfo.
var _ IDvtVMUMutableFieldInfo = DvtVMUMutableFieldInfo{}

// An interface definition for the [DvtVMUMutableFieldInfo] class.
//
// # Methods
//
//   - [IDvtVMUMutableFieldInfo.MutateTypeFieldsRecursivelyWithBlockParentOffset]
//   - [IDvtVMUMutableFieldInfo.ReplaceFieldRecursivelyAtOffsetWithField]
//   - [IDvtVMUMutableFieldInfo.AddSubField]
type IDvtVMUMutableFieldInfo interface {
	IDvtVMUFieldInfo

	// Topic: Methods

	MutateTypeFieldsRecursivelyWithBlockParentOffset(block unsafe.Pointer, offset uint32)
	ReplaceFieldRecursivelyAtOffsetWithField(recursively objectivec.IObject, offset uint32, field objectivec.IObject) bool
	AddSubField(field objectivec.IObject)
}

// Init initializes the instance.
func (d DvtVMUMutableFieldInfo) Init() DvtVMUMutableFieldInfo {
	rv := objc.SendIfResponds[DvtVMUMutableFieldInfo](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DvtVMUMutableFieldInfo) Autorelease() DvtVMUMutableFieldInfo {
	rv := objc.SendIfResponds[DvtVMUMutableFieldInfo](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDvtVMUMutableFieldInfo creates a new DvtVMUMutableFieldInfo instance.
func NewDvtVMUMutableFieldInfo() DvtVMUMutableFieldInfo {
	class := getDvtVMUMutableFieldInfoClass()
	rv := objc.SendIfResponds[DvtVMUMutableFieldInfo](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDVT_VMUMutableFieldInfoStorageEntryFieldWithNameTypeKindScanOffsetSizeStrideSubFieldArray(name objectivec.IObject, type_ objectivec.IObject, kind uint32, scan uint32, offset uint32, size uint32, stride uint32, array objectivec.IObject) DvtVMUMutableFieldInfo {
	instance := getDvtVMUMutableFieldInfoClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initStorageEntryFieldWithName:type:kind:scan:offset:size:stride:subFieldArray:"), name, type_, kind, scan, offset, size, stride, array)
	return DvtVMUMutableFieldInfoFromID(rv)
}

func NewDVT_VMUMutableFieldInfoStorageInfoFieldWithNameTypeKindScanOffsetSizeStrideSubFieldArray(name objectivec.IObject, type_ objectivec.IObject, kind uint32, scan uint32, offset uint32, size uint32, stride uint32, array objectivec.IObject) DvtVMUMutableFieldInfo {
	instance := getDvtVMUMutableFieldInfoClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initStorageInfoFieldWithName:type:kind:scan:offset:size:stride:subFieldArray:"), name, type_, kind, scan, offset, size, stride, array)
	return DvtVMUMutableFieldInfoFromID(rv)
}

func NewDVT_VMUMutableFieldInfoSwiftEnumPayloadFieldWithNameTypeKindScanOffsetSizeStridePossibleEnumSubFieldArraySwiftTyperef(name objectivec.IObject, type_ objectivec.IObject, kind uint32, scan uint32, offset uint32, size uint32, stride uint32, array objectivec.IObject, typeref *uint64) DvtVMUMutableFieldInfo {
	instance := getDvtVMUMutableFieldInfoClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initSwiftEnumPayloadFieldWithName:type:kind:scan:offset:size:stride:possibleEnumSubFieldArray:swiftTyperef:"), name, type_, kind, scan, offset, size, stride, array, unsafe.Pointer(typeref))
	return DvtVMUMutableFieldInfoFromID(rv)
}

func NewDVT_VMUMutableFieldInfoWithNameTypeKindScanOffsetSizeStrideSubFieldArraySwiftTyperef(name objectivec.IObject, type_ objectivec.IObject, kind uint32, scan uint32, offset uint32, size uint32, stride uint32, array objectivec.IObject, typeref *uint64) DvtVMUMutableFieldInfo {
	instance := getDvtVMUMutableFieldInfoClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithName:type:kind:scan:offset:size:stride:subFieldArray:swiftTyperef:"), name, type_, kind, scan, offset, size, stride, array, unsafe.Pointer(typeref))
	return DvtVMUMutableFieldInfoFromID(rv)
}

func NewDVT_VMUMutableFieldInfoWithNameTypeScanOffsetSize(name objectivec.IObject, type_ objectivec.IObject, scan uint32, offset uint32, size uint32) DvtVMUMutableFieldInfo {
	instance := getDvtVMUMutableFieldInfoClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithName:type:scan:offset:size:"), name, type_, scan, offset, size)
	return DvtVMUMutableFieldInfoFromID(rv)
}

func NewDVT_VMUMutableFieldInfoWithObjcIvarSizeOffsetIvarNameIsARCIs64Bit(ivar unsafe.Pointer, size uint32, offset uint32, name string, arc bool, bit bool) DvtVMUMutableFieldInfo {
	instance := getDvtVMUMutableFieldInfoClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithObjcIvar:size:offset:ivarName:isARC:is64Bit:"), ivar, size, offset, unsafe.Pointer(unsafe.StringData(name+"\x00")), arc, bit)
	return DvtVMUMutableFieldInfoFromID(rv)
}

func NewDVT_VMUMutableFieldInfoWithSerializerClassMapVersionError(serializer objectivec.IObject, map_ objectivec.IObject, version uint32) (DvtVMUMutableFieldInfo, error) {
	var errorPtr objc.ID
	instance := getDvtVMUMutableFieldInfoClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithSerializer:classMap:version:error:"), serializer, map_, version, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return DvtVMUMutableFieldInfo{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return DvtVMUMutableFieldInfo{}, objc.ErrInitFailed
	}
	return DvtVMUMutableFieldInfoFromID(rv), nil
}

func NewDVT_VMUMutableFieldInfoWithSerializerClassMapVersionReturnedDestinationLayoutClassInfoIndexError(serializer objectivec.IObject, map_ objectivec.IObject, version uint32, index *uint32) (DvtVMUMutableFieldInfo, error) {
	var errorPtr objc.ID
	instance := getDvtVMUMutableFieldInfoClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithSerializer:classMap:version:returnedDestinationLayoutClassInfoIndex:error:"), serializer, map_, version, unsafe.Pointer(index), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return DvtVMUMutableFieldInfo{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return DvtVMUMutableFieldInfo{}, objc.ErrInitFailed
	}
	return DvtVMUMutableFieldInfoFromID(rv), nil
}

func (d DvtVMUMutableFieldInfo) MutateTypeFieldsRecursivelyWithBlockParentOffset(block unsafe.Pointer, offset uint32) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("mutateTypeFieldsRecursivelyWithBlock:parentOffset:"), block, offset)
}
func (d DvtVMUMutableFieldInfo) ReplaceFieldRecursivelyAtOffsetWithField(recursively objectivec.IObject, offset uint32, field objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("replaceFieldRecursively:atOffset:withField:"), recursively, offset, field)
	return rv
}
func (d DvtVMUMutableFieldInfo) AddSubField(field objectivec.IObject) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("addSubField:"), field)
}
