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
//   - [VMUMutableFieldInfo.AddSubField]
//   - [VMUMutableFieldInfo.MutateTypeFieldsRecursivelyWithBlockParentOffset]
//   - [VMUMutableFieldInfo.ReplaceFieldRecursivelyAtOffsetWithField]
//   - [VMUMutableFieldInfo.SetKind]
//   - [VMUMutableFieldInfo.SetOffset]
//   - [VMUMutableFieldInfo.SetSize]
//   - [VMUMutableFieldInfo.SetFlags]
//   - [VMUMutableFieldInfo.SetIsByref]
//   - [VMUMutableFieldInfo.SetIsCapture]
//   - [VMUMutableFieldInfo.SetIvarName]
//   - [VMUMutableFieldInfo.SetScanType]
//   - [VMUMutableFieldInfo.SetScannableSize]
//   - [VMUMutableFieldInfo.SetStride]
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
//   - [IVMUMutableFieldInfo.AddSubField]
//   - [IVMUMutableFieldInfo.MutateTypeFieldsRecursivelyWithBlockParentOffset]
//   - [IVMUMutableFieldInfo.ReplaceFieldRecursivelyAtOffsetWithField]
//   - [IVMUMutableFieldInfo.SetKind]
//   - [IVMUMutableFieldInfo.SetOffset]
//   - [IVMUMutableFieldInfo.SetSize]
//   - [IVMUMutableFieldInfo.SetFlags]
//   - [IVMUMutableFieldInfo.SetIsByref]
//   - [IVMUMutableFieldInfo.SetIsCapture]
//   - [IVMUMutableFieldInfo.SetIvarName]
//   - [IVMUMutableFieldInfo.SetScanType]
//   - [IVMUMutableFieldInfo.SetScannableSize]
//   - [IVMUMutableFieldInfo.SetStride]
type IVMUMutableFieldInfo interface {
	IVMUFieldInfo

	// Topic: Methods

	AddSubField(field objectivec.IObject)
	MutateTypeFieldsRecursivelyWithBlockParentOffset(block VoidHandler, offset uint32)
	ReplaceFieldRecursivelyAtOffsetWithField(recursively objectivec.IObject, offset uint32, field objectivec.IObject) bool
	SetKind(kind uint32)
	SetOffset(offset uint32)
	SetSize(size uint32)
	SetFlags(value uint32)
	SetIsByref(value bool)
	SetIsCapture(value bool)
	SetIvarName(value string)
	SetScanType(value uint32)
	SetScannableSize(value uint32)
	SetStride(value uint32)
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
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initStorageEntryFieldWithName:type:kind:scan:offset:size:stride:subFieldArray:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUMutableFieldInfo{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initStorageEntryFieldWithName:type:kind:scan:offset:size:stride:subFieldArray:"), name, type_, kind, scan, offset, size, stride, array)
	return VMUMutableFieldInfoFromID(rv)
}

func NewVMUMutableFieldInfoStorageInfoFieldWithNameTypeKindScanOffsetSizeStrideSubFieldArray(name objectivec.IObject, type_ objectivec.IObject, kind uint32, scan uint32, offset uint32, size uint32, stride uint32, array objectivec.IObject) VMUMutableFieldInfo {
	instance := getVMUMutableFieldInfoClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initStorageInfoFieldWithName:type:kind:scan:offset:size:stride:subFieldArray:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUMutableFieldInfo{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initStorageInfoFieldWithName:type:kind:scan:offset:size:stride:subFieldArray:"), name, type_, kind, scan, offset, size, stride, array)
	return VMUMutableFieldInfoFromID(rv)
}

func NewVMUMutableFieldInfoSwiftEnumPayloadFieldWithNameTypeKindScanOffsetSizeStridePossibleEnumSubFieldArraySwiftTyperef(name objectivec.IObject, type_ objectivec.IObject, kind uint32, scan uint32, offset uint32, size uint32, stride uint32, array objectivec.IObject, typeref *uint64) VMUMutableFieldInfo {
	instance := getVMUMutableFieldInfoClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initSwiftEnumPayloadFieldWithName:type:kind:scan:offset:size:stride:possibleEnumSubFieldArray:swiftTyperef:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUMutableFieldInfo{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initSwiftEnumPayloadFieldWithName:type:kind:scan:offset:size:stride:possibleEnumSubFieldArray:swiftTyperef:"), name, type_, kind, scan, offset, size, stride, array, unsafe.Pointer(typeref))
	return VMUMutableFieldInfoFromID(rv)
}

func NewVMUMutableFieldInfoWithNameTypeKindScanOffsetSizeStrideSubFieldArraySwiftTyperef(name objectivec.IObject, type_ objectivec.IObject, kind uint32, scan uint32, offset uint32, size uint32, stride uint32, array objectivec.IObject, typeref *uint64) VMUMutableFieldInfo {
	instance := getVMUMutableFieldInfoClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithName:type:kind:scan:offset:size:stride:subFieldArray:swiftTyperef:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUMutableFieldInfo{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithName:type:kind:scan:offset:size:stride:subFieldArray:swiftTyperef:"), name, type_, kind, scan, offset, size, stride, array, unsafe.Pointer(typeref))
	return VMUMutableFieldInfoFromID(rv)
}

func NewVMUMutableFieldInfoWithNameTypeScanOffsetSize(name objectivec.IObject, type_ objectivec.IObject, scan uint32, offset uint32, size uint32) VMUMutableFieldInfo {
	instance := getVMUMutableFieldInfoClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithName:type:scan:offset:size:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUMutableFieldInfo{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithName:type:scan:offset:size:"), name, type_, scan, offset, size)
	return VMUMutableFieldInfoFromID(rv)
}

func NewVMUMutableFieldInfoWithObjcIvarSizeOffsetIvarNameIsARCIs64Bit(ivar ObjcIvarRef, size uint32, offset uint32, name string, arc bool, bit bool) VMUMutableFieldInfo {
	instance := getVMUMutableFieldInfoClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithObjcIvar:size:offset:ivarName:isARC:is64Bit:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUMutableFieldInfo{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithObjcIvar:size:offset:ivarName:isARC:is64Bit:"), ivar, size, offset, unsafe.Pointer(unsafe.StringData(name+"\x00")), arc, bit)
	return VMUMutableFieldInfoFromID(rv)
}

func NewVMUMutableFieldInfoWithSerializerClassMapVersionError(serializer objectivec.IObject, map_ objectivec.IObject, version uint32) (VMUMutableFieldInfo, error) {
	var errorPtr objc.ID
	instance := getVMUMutableFieldInfoClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithSerializer:classMap:version:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUMutableFieldInfo{}, &objc.UnrecognizedSelectorError{Selector: "initWithSerializer:classMap:version:error:"}
	}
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
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithSerializer:classMap:version:returnedDestinationLayoutClassInfoIndex:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUMutableFieldInfo{}, &objc.UnrecognizedSelectorError{Selector: "initWithSerializer:classMap:version:returnedDestinationLayoutClassInfoIndex:error:"}
	}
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

func (v VMUMutableFieldInfo) AddSubField(field objectivec.IObject) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("addSubField:"), field)
}
func (v VMUMutableFieldInfo) MutateTypeFieldsRecursivelyWithBlockParentOffset(block VoidHandler, offset uint32) {
	_block0, _ := NewVoidBlock(block)
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("mutateTypeFieldsRecursivelyWithBlock:parentOffset:"), _block0, offset)
}
func (v VMUMutableFieldInfo) ReplaceFieldRecursivelyAtOffsetWithField(recursively objectivec.IObject, offset uint32, field objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("replaceFieldRecursively:atOffset:withField:"), recursively, offset, field)
	return rv
}
func (v VMUMutableFieldInfo) SetKind(kind uint32) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setKind:"), kind)
}
func (v VMUMutableFieldInfo) SetOffset(offset uint32) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setOffset:"), offset)
}
func (v VMUMutableFieldInfo) SetSize(size uint32) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setSize:"), size)
}

// SetFlags sets the flags property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/Symbolication/VMUMutableFieldInfo/flags
func (v VMUMutableFieldInfo) SetFlags(value uint32) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setFlags:"), value)
}

// SetIsByref sets the isByref property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/Symbolication/VMUMutableFieldInfo/isByref
func (v VMUMutableFieldInfo) SetIsByref(value bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setIsByref:"), value)
}

// SetIsCapture sets the isCapture property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/Symbolication/VMUMutableFieldInfo/isCapture
func (v VMUMutableFieldInfo) SetIsCapture(value bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setIsCapture:"), value)
}

// SetIvarName sets the ivarName property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/Symbolication/VMUMutableFieldInfo/ivarName
func (v VMUMutableFieldInfo) SetIvarName(value string) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setIvarName:"), objc.String(value))
}

// SetScanType sets the scanType property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/Symbolication/VMUMutableFieldInfo/scanType
func (v VMUMutableFieldInfo) SetScanType(value uint32) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setScanType:"), value)
}

// SetScannableSize sets the scannableSize property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/Symbolication/VMUMutableFieldInfo/scannableSize
func (v VMUMutableFieldInfo) SetScannableSize(value uint32) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setScannableSize:"), value)
}

// SetStride sets the stride property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/Symbolication/VMUMutableFieldInfo/stride
func (v VMUMutableFieldInfo) SetStride(value uint32) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setStride:"), value)
}
