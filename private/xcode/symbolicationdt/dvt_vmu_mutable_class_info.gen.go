// Code generated from Apple documentation for symbolicationdt. DO NOT EDIT.

package symbolicationdt

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DvtVMUMutableClassInfo] class.
var (
	_DvtVMUMutableClassInfoClass     DvtVMUMutableClassInfoClass
	_DvtVMUMutableClassInfoClassOnce sync.Once
)

func getDvtVMUMutableClassInfoClass() DvtVMUMutableClassInfoClass {
	_DvtVMUMutableClassInfoClassOnce.Do(func() {
		_DvtVMUMutableClassInfoClass = DvtVMUMutableClassInfoClass{class: objc.GetClass("DVT_VMUMutableClassInfo")}
	})
	return _DvtVMUMutableClassInfoClass
}

// GetDvtVMUMutableClassInfoClass returns the class object for DVT_VMUMutableClassInfo.
func GetDvtVMUMutableClassInfoClass() DvtVMUMutableClassInfoClass {
	return getDvtVMUMutableClassInfoClass()
}

type DvtVMUMutableClassInfoClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DvtVMUMutableClassInfoClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DvtVMUMutableClassInfoClass) Alloc() DvtVMUMutableClassInfo {
	rv := objc.SendIfResponds[DvtVMUMutableClassInfo](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DvtVMUMutableClassInfo.MutateTypeFieldsWithBlock]
//   - [DvtVMUMutableClassInfo.MutateTypeFieldsRecursivelyWithBlock]
//   - [DvtVMUMutableClassInfo.AddFields]
//   - [DvtVMUMutableClassInfo.ReplaceFieldWithFields]
//   - [DvtVMUMutableClassInfo.ReplaceFieldRecursivelyAtOffsetWithField]
//   - [DvtVMUMutableClassInfo.SetFields]
//   - [DvtVMUMutableClassInfo.AddVariantForFieldWithEvaluator]
//   - [DvtVMUMutableClassInfo.AddVariantRecursivelyForFieldAtOffsetWithEvaluator]
//   - [DvtVMUMutableClassInfo.AddComplexActionWithEvaluator]
//   - [DvtVMUMutableClassInfo.SetVariantScanTypeWithEvaluator]
type DvtVMUMutableClassInfo struct {
	DvtVMUClassInfo
}

// DvtVMUMutableClassInfoFromID constructs a [DvtVMUMutableClassInfo] from an objc.ID.
func DvtVMUMutableClassInfoFromID(id objc.ID) DvtVMUMutableClassInfo {
	return DvtVMUMutableClassInfo{DvtVMUClassInfo: DvtVMUClassInfoFromID(id)}
}

// DVT_VMUMutableClassInfoFromID is an alias for [DvtVMUMutableClassInfoFromID] for cross-framework compatibility.
func DVT_VMUMutableClassInfoFromID(id objc.ID) DvtVMUMutableClassInfo {
	return DvtVMUMutableClassInfoFromID(id)
}

// Ensure DvtVMUMutableClassInfo implements IDvtVMUMutableClassInfo.
var _ IDvtVMUMutableClassInfo = DvtVMUMutableClassInfo{}

// An interface definition for the [DvtVMUMutableClassInfo] class.
//
// # Methods
//
//   - [IDvtVMUMutableClassInfo.MutateTypeFieldsWithBlock]
//   - [IDvtVMUMutableClassInfo.MutateTypeFieldsRecursivelyWithBlock]
//   - [IDvtVMUMutableClassInfo.AddFields]
//   - [IDvtVMUMutableClassInfo.ReplaceFieldWithFields]
//   - [IDvtVMUMutableClassInfo.ReplaceFieldRecursivelyAtOffsetWithField]
//   - [IDvtVMUMutableClassInfo.SetFields]
//   - [IDvtVMUMutableClassInfo.AddVariantForFieldWithEvaluator]
//   - [IDvtVMUMutableClassInfo.AddVariantRecursivelyForFieldAtOffsetWithEvaluator]
//   - [IDvtVMUMutableClassInfo.AddComplexActionWithEvaluator]
//   - [IDvtVMUMutableClassInfo.SetVariantScanTypeWithEvaluator]
type IDvtVMUMutableClassInfo interface {
	IDvtVMUClassInfo

	// Topic: Methods

	MutateTypeFieldsWithBlock(block unsafe.Pointer)
	MutateTypeFieldsRecursivelyWithBlock(block unsafe.Pointer)
	AddFields(fields objectivec.IObject)
	ReplaceFieldWithFields(field objectivec.IObject, fields objectivec.IObject)
	ReplaceFieldRecursivelyAtOffsetWithField(recursively objectivec.IObject, offset uint32, field objectivec.IObject)
	SetFields(fields objectivec.IObject)
	AddVariantForFieldWithEvaluator(variant objectivec.IObject, field objectivec.IObject, evaluator unsafe.Pointer)
	AddVariantRecursivelyForFieldAtOffsetWithEvaluator(recursively objectivec.IObject, field objectivec.IObject, offset uint32, evaluator unsafe.Pointer)
	AddComplexActionWithEvaluator(action unsafe.Pointer, evaluator unsafe.Pointer)
	SetVariantScanTypeWithEvaluator(type_ uint32, evaluator unsafe.Pointer)
}

// Init initializes the instance.
func (d DvtVMUMutableClassInfo) Init() DvtVMUMutableClassInfo {
	rv := objc.SendIfResponds[DvtVMUMutableClassInfo](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DvtVMUMutableClassInfo) Autorelease() DvtVMUMutableClassInfo {
	rv := objc.SendIfResponds[DvtVMUMutableClassInfo](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDvtVMUMutableClassInfo creates a new DvtVMUMutableClassInfo instance.
func NewDvtVMUMutableClassInfo() DvtVMUMutableClassInfo {
	class := getDvtVMUMutableClassInfoClass()
	rv := objc.SendIfResponds[DvtVMUMutableClassInfo](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDVT_VMUMutableClassInfoSwiftClassWithNameClassInfoTypeSize(name objectivec.IObject, type_ uint32, size uint64) DvtVMUMutableClassInfo {
	instance := getDvtVMUMutableClassInfoClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initSwiftClassWithName:classInfoType:size:"), name, type_, size)
	return DvtVMUMutableClassInfoFromID(rv)
}

func NewDVT_VMUMutableClassInfoWithClassNameBinaryPathType(name objectivec.IObject, path objectivec.IObject, type_ uint32) DvtVMUMutableClassInfo {
	instance := getDvtVMUMutableClassInfoClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithClassName:binaryPath:type:"), name, path, type_)
	return DvtVMUMutableClassInfoFromID(rv)
}

func NewDVT_VMUMutableClassInfoWithClassTypeInfoMapObjectIdentifier(_class uint64, type_ uint32, map_ objectivec.IObject, identifier objectivec.IObject) DvtVMUMutableClassInfo {
	instance := getDvtVMUMutableClassInfoClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithClass:type:infoMap:objectIdentifier:"), _class, type_, map_, identifier)
	return DvtVMUMutableClassInfoFromID(rv)
}

func NewDVT_VMUMutableClassInfoWithClosureContextTypeInfoInfoMapSwiftFieldMetadataContext(context uint64, info unsafe.Pointer, map_ objectivec.IObject, context2 unsafe.Pointer) DvtVMUMutableClassInfo {
	instance := getDvtVMUMutableClassInfoClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithClosureContext:typeInfo:infoMap:swiftFieldMetadataContext:"), context, info, map_, context2)
	return DvtVMUMutableClassInfoFromID(rv)
}

func NewDVT_VMUMutableClassInfoWithCoder(coder objectivec.IObject) DvtVMUMutableClassInfo {
	instance := getDvtVMUMutableClassInfoClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return DvtVMUMutableClassInfoFromID(rv)
}

func NewDVT_VMUMutableClassInfoWithRealizedClassTypeInfoMapObjectIdentifier(_class uint64, type_ uint32, map_ objectivec.IObject, identifier objectivec.IObject) DvtVMUMutableClassInfo {
	instance := getDvtVMUMutableClassInfoClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithRealizedClass:type:infoMap:objectIdentifier:"), _class, type_, map_, identifier)
	return DvtVMUMutableClassInfoFromID(rv)
}

func NewDVT_VMUMutableClassInfoWithSerializerClassMapVersionError(serializer objectivec.IObject, map_ objectivec.IObject, version uint32) (DvtVMUMutableClassInfo, error) {
	var errorPtr objc.ID
	instance := getDvtVMUMutableClassInfoClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithSerializer:classMap:version:error:"), serializer, map_, version, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return DvtVMUMutableClassInfo{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return DvtVMUMutableClassInfo{}, objc.ErrInitFailed
	}
	return DvtVMUMutableClassInfoFromID(rv), nil
}

func (d DvtVMUMutableClassInfo) MutateTypeFieldsWithBlock(block unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("mutateTypeFieldsWithBlock:"), block)
}
func (d DvtVMUMutableClassInfo) MutateTypeFieldsRecursivelyWithBlock(block unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("mutateTypeFieldsRecursivelyWithBlock:"), block)
}
func (d DvtVMUMutableClassInfo) AddFields(fields objectivec.IObject) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("addFields:"), fields)
}
func (d DvtVMUMutableClassInfo) ReplaceFieldWithFields(field objectivec.IObject, fields objectivec.IObject) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("replaceField:withFields:"), field, fields)
}
func (d DvtVMUMutableClassInfo) ReplaceFieldRecursivelyAtOffsetWithField(recursively objectivec.IObject, offset uint32, field objectivec.IObject) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("replaceFieldRecursively:atOffset:withField:"), recursively, offset, field)
}
func (d DvtVMUMutableClassInfo) SetFields(fields objectivec.IObject) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("setFields:"), fields)
}
func (d DvtVMUMutableClassInfo) AddVariantForFieldWithEvaluator(variant objectivec.IObject, field objectivec.IObject, evaluator unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("addVariant:forField:withEvaluator:"), variant, field, evaluator)
}
func (d DvtVMUMutableClassInfo) AddVariantRecursivelyForFieldAtOffsetWithEvaluator(recursively objectivec.IObject, field objectivec.IObject, offset uint32, evaluator unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("addVariantRecursively:forField:atOffset:withEvaluator:"), recursively, field, offset, evaluator)
}
func (d DvtVMUMutableClassInfo) AddComplexActionWithEvaluator(action unsafe.Pointer, evaluator unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("addComplexAction:withEvaluator:"), action, evaluator)
}
func (d DvtVMUMutableClassInfo) SetVariantScanTypeWithEvaluator(type_ uint32, evaluator unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("setVariantScanType:withEvaluator:"), type_, evaluator)
}
