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
//   - [DvtVMUMutableFieldInfo.AddSubField]
//   - [DvtVMUMutableFieldInfo.MutateTypeFieldsRecursivelyWithBlockParentOffset]
//   - [DvtVMUMutableFieldInfo.ReplaceFieldRecursivelyAtOffsetWithField]
//   - [DvtVMUMutableFieldInfo.SetKind]
//   - [DvtVMUMutableFieldInfo.SetOffset]
//   - [DvtVMUMutableFieldInfo.SetSize]
//   - [DvtVMUMutableFieldInfo.SetFlags]
//   - [DvtVMUMutableFieldInfo.SetIsByref]
//   - [DvtVMUMutableFieldInfo.SetIsCapture]
//   - [DvtVMUMutableFieldInfo.SetIvarName]
//   - [DvtVMUMutableFieldInfo.SetScanType]
//   - [DvtVMUMutableFieldInfo.SetScannableSize]
//   - [DvtVMUMutableFieldInfo.SetStride]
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
//   - [IDvtVMUMutableFieldInfo.AddSubField]
//   - [IDvtVMUMutableFieldInfo.MutateTypeFieldsRecursivelyWithBlockParentOffset]
//   - [IDvtVMUMutableFieldInfo.ReplaceFieldRecursivelyAtOffsetWithField]
//   - [IDvtVMUMutableFieldInfo.SetKind]
//   - [IDvtVMUMutableFieldInfo.SetOffset]
//   - [IDvtVMUMutableFieldInfo.SetSize]
//   - [IDvtVMUMutableFieldInfo.SetFlags]
//   - [IDvtVMUMutableFieldInfo.SetIsByref]
//   - [IDvtVMUMutableFieldInfo.SetIsCapture]
//   - [IDvtVMUMutableFieldInfo.SetIvarName]
//   - [IDvtVMUMutableFieldInfo.SetScanType]
//   - [IDvtVMUMutableFieldInfo.SetScannableSize]
//   - [IDvtVMUMutableFieldInfo.SetStride]
type IDvtVMUMutableFieldInfo interface {
	IDvtVMUFieldInfo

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

func NewDvtVMUMutableFieldInfoStorageEntryFieldWithNameTypeKindScanOffsetSizeStrideSubFieldArray(name objectivec.IObject, type_ objectivec.IObject, kind uint32, scan uint32, offset uint32, size uint32, stride uint32, array objectivec.IObject) DvtVMUMutableFieldInfo {
	instance := getDvtVMUMutableFieldInfoClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initStorageEntryFieldWithName:type:kind:scan:offset:size:stride:subFieldArray:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUMutableFieldInfo{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initStorageEntryFieldWithName:type:kind:scan:offset:size:stride:subFieldArray:"), name, type_, kind, scan, offset, size, stride, array)
	return DvtVMUMutableFieldInfoFromID(rv)
}

func NewDvtVMUMutableFieldInfoStorageInfoFieldWithNameTypeKindScanOffsetSizeStrideSubFieldArray(name objectivec.IObject, type_ objectivec.IObject, kind uint32, scan uint32, offset uint32, size uint32, stride uint32, array objectivec.IObject) DvtVMUMutableFieldInfo {
	instance := getDvtVMUMutableFieldInfoClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initStorageInfoFieldWithName:type:kind:scan:offset:size:stride:subFieldArray:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUMutableFieldInfo{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initStorageInfoFieldWithName:type:kind:scan:offset:size:stride:subFieldArray:"), name, type_, kind, scan, offset, size, stride, array)
	return DvtVMUMutableFieldInfoFromID(rv)
}

func NewDvtVMUMutableFieldInfoSwiftEnumPayloadFieldWithNameTypeKindScanOffsetSizeStridePossibleEnumSubFieldArraySwiftTyperef(name objectivec.IObject, type_ objectivec.IObject, kind uint32, scan uint32, offset uint32, size uint32, stride uint32, array objectivec.IObject, typeref *uint64) DvtVMUMutableFieldInfo {
	instance := getDvtVMUMutableFieldInfoClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initSwiftEnumPayloadFieldWithName:type:kind:scan:offset:size:stride:possibleEnumSubFieldArray:swiftTyperef:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUMutableFieldInfo{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initSwiftEnumPayloadFieldWithName:type:kind:scan:offset:size:stride:possibleEnumSubFieldArray:swiftTyperef:"), name, type_, kind, scan, offset, size, stride, array, unsafe.Pointer(typeref))
	return DvtVMUMutableFieldInfoFromID(rv)
}

func NewDvtVMUMutableFieldInfoWithNameTypeKindScanOffsetSizeStrideSubFieldArraySwiftTyperef(name objectivec.IObject, type_ objectivec.IObject, kind uint32, scan uint32, offset uint32, size uint32, stride uint32, array objectivec.IObject, typeref *uint64) DvtVMUMutableFieldInfo {
	instance := getDvtVMUMutableFieldInfoClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithName:type:kind:scan:offset:size:stride:subFieldArray:swiftTyperef:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUMutableFieldInfo{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithName:type:kind:scan:offset:size:stride:subFieldArray:swiftTyperef:"), name, type_, kind, scan, offset, size, stride, array, unsafe.Pointer(typeref))
	return DvtVMUMutableFieldInfoFromID(rv)
}

func NewDvtVMUMutableFieldInfoWithNameTypeScanOffsetSize(name objectivec.IObject, type_ objectivec.IObject, scan uint32, offset uint32, size uint32) DvtVMUMutableFieldInfo {
	instance := getDvtVMUMutableFieldInfoClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithName:type:scan:offset:size:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUMutableFieldInfo{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithName:type:scan:offset:size:"), name, type_, scan, offset, size)
	return DvtVMUMutableFieldInfoFromID(rv)
}

func NewDvtVMUMutableFieldInfoWithObjcIvarSizeOffsetIvarNameIsARCIs64Bit(ivar ObjcIvarRef, size uint32, offset uint32, name string, arc bool, bit bool) DvtVMUMutableFieldInfo {
	instance := getDvtVMUMutableFieldInfoClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithObjcIvar:size:offset:ivarName:isARC:is64Bit:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUMutableFieldInfo{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithObjcIvar:size:offset:ivarName:isARC:is64Bit:"), ivar, size, offset, unsafe.Pointer(unsafe.StringData(name+"\x00")), arc, bit)
	return DvtVMUMutableFieldInfoFromID(rv)
}

func NewDvtVMUMutableFieldInfoWithSerializerClassMapVersionError(serializer objectivec.IObject, map_ objectivec.IObject, version uint32) (DvtVMUMutableFieldInfo, error) {
	var errorPtr objc.ID
	instance := getDvtVMUMutableFieldInfoClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithSerializer:classMap:version:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUMutableFieldInfo{}, &objc.UnrecognizedSelectorError{Selector: "initWithSerializer:classMap:version:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithSerializer:classMap:version:error:"), serializer, map_, version, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return DvtVMUMutableFieldInfo{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return DvtVMUMutableFieldInfo{}, objc.ErrInitFailed
	}
	return DvtVMUMutableFieldInfoFromID(rv), nil
}

func NewDvtVMUMutableFieldInfoWithSerializerClassMapVersionReturnedDestinationLayoutClassInfoIndexError(serializer objectivec.IObject, map_ objectivec.IObject, version uint32, index *uint32) (DvtVMUMutableFieldInfo, error) {
	var errorPtr objc.ID
	instance := getDvtVMUMutableFieldInfoClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithSerializer:classMap:version:returnedDestinationLayoutClassInfoIndex:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUMutableFieldInfo{}, &objc.UnrecognizedSelectorError{Selector: "initWithSerializer:classMap:version:returnedDestinationLayoutClassInfoIndex:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithSerializer:classMap:version:returnedDestinationLayoutClassInfoIndex:error:"), serializer, map_, version, unsafe.Pointer(index), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return DvtVMUMutableFieldInfo{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return DvtVMUMutableFieldInfo{}, objc.ErrInitFailed
	}
	return DvtVMUMutableFieldInfoFromID(rv), nil
}

func (d DvtVMUMutableFieldInfo) AddSubField(field objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("addSubField:"), field)
}
func (d DvtVMUMutableFieldInfo) MutateTypeFieldsRecursivelyWithBlockParentOffset(block VoidHandler, offset uint32) {
	_block0, _cleanup0 := NewVoidBlock(block)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("mutateTypeFieldsRecursivelyWithBlock:parentOffset:"), _block0, offset)
}
func (d DvtVMUMutableFieldInfo) ReplaceFieldRecursivelyAtOffsetWithField(recursively objectivec.IObject, offset uint32, field objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("replaceFieldRecursively:atOffset:withField:"), recursively, offset, field)
	return rv
}
func (d DvtVMUMutableFieldInfo) SetKind(kind uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setKind:"), kind)
}
func (d DvtVMUMutableFieldInfo) SetOffset(offset uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setOffset:"), offset)
}
func (d DvtVMUMutableFieldInfo) SetSize(size uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setSize:"), size)
}

// SetFlags sets the flags property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/SymbolicationDT/DVT_VMUMutableFieldInfo/flags
func (d DvtVMUMutableFieldInfo) SetFlags(value uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setFlags:"), value)
}

// SetIsByref sets the isByref property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/SymbolicationDT/DVT_VMUMutableFieldInfo/isByref
func (d DvtVMUMutableFieldInfo) SetIsByref(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setIsByref:"), value)
}

// SetIsCapture sets the isCapture property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/SymbolicationDT/DVT_VMUMutableFieldInfo/isCapture
func (d DvtVMUMutableFieldInfo) SetIsCapture(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setIsCapture:"), value)
}

// SetIvarName sets the ivarName property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/SymbolicationDT/DVT_VMUMutableFieldInfo/ivarName
func (d DvtVMUMutableFieldInfo) SetIvarName(value string) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setIvarName:"), objc.String(value))
}

// SetScanType sets the scanType property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/SymbolicationDT/DVT_VMUMutableFieldInfo/scanType
func (d DvtVMUMutableFieldInfo) SetScanType(value uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setScanType:"), value)
}

// SetScannableSize sets the scannableSize property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/SymbolicationDT/DVT_VMUMutableFieldInfo/scannableSize
func (d DvtVMUMutableFieldInfo) SetScannableSize(value uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setScannableSize:"), value)
}

// SetStride sets the stride property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/SymbolicationDT/DVT_VMUMutableFieldInfo/stride
func (d DvtVMUMutableFieldInfo) SetStride(value uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setStride:"), value)
}
