// Code generated from Apple documentation for symbolication. DO NOT EDIT.

package symbolication

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VMUMutableFieldInfo] class.
var (
	_VMUMutableFieldInfoClass     VMUMutableFieldInfoClass
	_VMUMutableFieldInfoClassOnce sync.Once
)

func getVMUMutableFieldInfoClass() VMUMutableFieldInfoClass {
	_VMUMutableFieldInfoClassOnce.Do(func() {
		_VMUMutableFieldInfoClass = VMUMutableFieldInfoClass{class: objc.GetClass("VMUMutableFieldInfo")}
	})
	return _VMUMutableFieldInfoClass
}

// GetVMUMutableFieldInfoClass returns the class object for VMUMutableFieldInfo.
func GetVMUMutableFieldInfoClass() VMUMutableFieldInfoClass {
	return getVMUMutableFieldInfoClass()
}

type VMUMutableFieldInfoClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (vc VMUMutableFieldInfoClass) Class() objc.Class {
	return vc.class
}

// Alloc allocates memory for a new instance of the class.
func (vc VMUMutableFieldInfoClass) Alloc() VMUMutableFieldInfo {
	rv := objc.SendIfResponds[VMUMutableFieldInfo](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [VMUMutableFieldInfo.ReplaceFieldRecursivelyAtOffsetWithField]
//   - [VMUMutableFieldInfo.MutateTypeFieldsRecursivelyWithBlockParentOffset]
//   - [VMUMutableFieldInfo.AddSubField]
type VMUMutableFieldInfo struct {
	VMUFieldInfo
}

// VMUMutableFieldInfoFromID constructs a [VMUMutableFieldInfo] from an objc.ID.
func VMUMutableFieldInfoFromID(id objc.ID) VMUMutableFieldInfo {
	return VMUMutableFieldInfo{VMUFieldInfo: VMUFieldInfoFromID(id)}
}

// Ensure VMUMutableFieldInfo implements IVMUMutableFieldInfo.
var _ IVMUMutableFieldInfo = VMUMutableFieldInfo{}

// An interface definition for the [VMUMutableFieldInfo] class.
//
// # Methods
//
//   - [IVMUMutableFieldInfo.ReplaceFieldRecursivelyAtOffsetWithField]
//   - [IVMUMutableFieldInfo.MutateTypeFieldsRecursivelyWithBlockParentOffset]
//   - [IVMUMutableFieldInfo.AddSubField]
type IVMUMutableFieldInfo interface {
	IVMUFieldInfo

	// Topic: Methods

	ReplaceFieldRecursivelyAtOffsetWithField(recursively objectivec.IObject, offset uint32, field objectivec.IObject) bool
	MutateTypeFieldsRecursivelyWithBlockParentOffset(block unsafe.Pointer, offset uint32)
	AddSubField(field objectivec.IObject)
}

// Init initializes the instance.
func (v VMUMutableFieldInfo) Init() VMUMutableFieldInfo {
	rv := objc.SendIfResponds[VMUMutableFieldInfo](v.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (v VMUMutableFieldInfo) Autorelease() VMUMutableFieldInfo {
	rv := objc.SendIfResponds[VMUMutableFieldInfo](v.ID, objc.Sel("autorelease"))
	return rv
}

// NewVMUMutableFieldInfo creates a new VMUMutableFieldInfo instance.
func NewVMUMutableFieldInfo() VMUMutableFieldInfo {
	class := getVMUMutableFieldInfoClass()
	rv := objc.SendIfResponds[VMUMutableFieldInfo](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewVMUMutableFieldInfoStorageEntryFieldWithNameTypeKindScanOffsetSizeStrideSubFieldArray(name objectivec.IObject, type_ objectivec.IObject, kind uint32, scan uint32, offset uint32, size uint32, stride uint32, array objectivec.IObject) VMUMutableFieldInfo {
	instance := getVMUMutableFieldInfoClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initStorageEntryFieldWithName:type:kind:scan:offset:size:stride:subFieldArray:"), name, type_, kind, scan, offset, size, stride, array)
	return VMUMutableFieldInfoFromID(rv)
}

func NewVMUMutableFieldInfoStorageInfoFieldWithNameTypeKindScanOffsetSizeStrideSubFieldArray(name objectivec.IObject, type_ objectivec.IObject, kind uint32, scan uint32, offset uint32, size uint32, stride uint32, array objectivec.IObject) VMUMutableFieldInfo {
	instance := getVMUMutableFieldInfoClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initStorageInfoFieldWithName:type:kind:scan:offset:size:stride:subFieldArray:"), name, type_, kind, scan, offset, size, stride, array)
	return VMUMutableFieldInfoFromID(rv)
}

func NewVMUMutableFieldInfoSwiftEnumPayloadFieldWithNameTypeKindScanOffsetSizeStridePossibleEnumSubFieldArraySwiftTyperef(name objectivec.IObject, type_ objectivec.IObject, kind uint32, scan uint32, offset uint32, size uint32, stride uint32, array objectivec.IObject, typeref *uint64) VMUMutableFieldInfo {
	instance := getVMUMutableFieldInfoClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initSwiftEnumPayloadFieldWithName:type:kind:scan:offset:size:stride:possibleEnumSubFieldArray:swiftTyperef:"), name, type_, kind, scan, offset, size, stride, array, unsafe.Pointer(typeref))
	return VMUMutableFieldInfoFromID(rv)
}

func NewVMUMutableFieldInfoWithNameTypeKindScanOffsetSizeStrideSubFieldArraySwiftTyperef(name objectivec.IObject, type_ objectivec.IObject, kind uint32, scan uint32, offset uint32, size uint32, stride uint32, array objectivec.IObject, typeref *uint64) VMUMutableFieldInfo {
	instance := getVMUMutableFieldInfoClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithName:type:kind:scan:offset:size:stride:subFieldArray:swiftTyperef:"), name, type_, kind, scan, offset, size, stride, array, unsafe.Pointer(typeref))
	return VMUMutableFieldInfoFromID(rv)
}

func NewVMUMutableFieldInfoWithNameTypeScanOffsetSize(name objectivec.IObject, type_ objectivec.IObject, scan uint32, offset uint32, size uint32) VMUMutableFieldInfo {
	instance := getVMUMutableFieldInfoClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithName:type:scan:offset:size:"), name, type_, scan, offset, size)
	return VMUMutableFieldInfoFromID(rv)
}

func NewVMUMutableFieldInfoWithObjcIvarSizeOffsetIvarNameIsARCIs64Bit(ivar unsafe.Pointer, size uint32, offset uint32, name string, arc bool, bit bool) VMUMutableFieldInfo {
	instance := getVMUMutableFieldInfoClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithObjcIvar:size:offset:ivarName:isARC:is64Bit:"), ivar, size, offset, unsafe.Pointer(unsafe.StringData(name+"\x00")), arc, bit)
	return VMUMutableFieldInfoFromID(rv)
}

func NewVMUMutableFieldInfoWithSerializerClassMapVersionError(serializer objectivec.IObject, map_ objectivec.IObject, version uint32) (VMUMutableFieldInfo, error) {
	var errorPtr objc.ID
	instance := getVMUMutableFieldInfoClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithSerializer:classMap:version:error:"), serializer, map_, version, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return VMUMutableFieldInfo{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return VMUMutableFieldInfo{}, objc.ErrInitFailed
	}
	return VMUMutableFieldInfoFromID(rv), nil
}

func NewVMUMutableFieldInfoWithSerializerClassMapVersionReturnedDestinationLayoutClassInfoIndexError(serializer objectivec.IObject, map_ objectivec.IObject, version uint32, index *uint32) (VMUMutableFieldInfo, error) {
	var errorPtr objc.ID
	instance := getVMUMutableFieldInfoClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithSerializer:classMap:version:returnedDestinationLayoutClassInfoIndex:error:"), serializer, map_, version, unsafe.Pointer(index), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return VMUMutableFieldInfo{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return VMUMutableFieldInfo{}, objc.ErrInitFailed
	}
	return VMUMutableFieldInfoFromID(rv), nil
}

func (v VMUMutableFieldInfo) ReplaceFieldRecursivelyAtOffsetWithField(recursively objectivec.IObject, offset uint32, field objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("replaceFieldRecursively:atOffset:withField:"), recursively, offset, field)
	return rv
}
func (v VMUMutableFieldInfo) MutateTypeFieldsRecursivelyWithBlockParentOffset(block unsafe.Pointer, offset uint32) {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("mutateTypeFieldsRecursivelyWithBlock:parentOffset:"), block, offset)
}
func (v VMUMutableFieldInfo) AddSubField(field objectivec.IObject) {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("addSubField:"), field)
}
