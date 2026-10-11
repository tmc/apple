// Code generated from Apple documentation for symbolication. DO NOT EDIT.

package symbolication

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VMUMutableClassInfo] class.
var (
	_VMUMutableClassInfoClass     VMUMutableClassInfoClass
	_VMUMutableClassInfoClassOnce sync.Once
)

func getVMUMutableClassInfoClass() VMUMutableClassInfoClass {
	_VMUMutableClassInfoClassOnce.Do(func() {
		_VMUMutableClassInfoClass = VMUMutableClassInfoClass{class: objc.GetClass("VMUMutableClassInfo")}
	})
	return _VMUMutableClassInfoClass
}

// GetVMUMutableClassInfoClass returns the class object for VMUMutableClassInfo.
func GetVMUMutableClassInfoClass() VMUMutableClassInfoClass {
	return getVMUMutableClassInfoClass()
}

type VMUMutableClassInfoClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (vc VMUMutableClassInfoClass) Class() objc.Class {
	return vc.class
}

// Alloc allocates memory for a new instance of the class.
func (vc VMUMutableClassInfoClass) Alloc() VMUMutableClassInfo {
	rv := objc.SendIfResponds[VMUMutableClassInfo](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [VMUMutableClassInfo.SetFields]
//   - [VMUMutableClassInfo.ReplaceFieldRecursivelyAtOffsetWithField]
//   - [VMUMutableClassInfo.AddFields]
//   - [VMUMutableClassInfo.AddComplexActionWithEvaluator]
//   - [VMUMutableClassInfo.MutateTypeFieldsRecursivelyWithBlock]
//   - [VMUMutableClassInfo.MutateTypeFieldsWithBlock]
//   - [VMUMutableClassInfo.AddVariantForFieldWithEvaluator]
//   - [VMUMutableClassInfo.AddVariantRecursivelyForFieldAtOffsetWithEvaluator]
//   - [VMUMutableClassInfo.SetVariantScanTypeWithEvaluator]
//   - [VMUMutableClassInfo.ReplaceFieldWithFields]
type VMUMutableClassInfo struct {
	VMUClassInfo
}

// VMUMutableClassInfoFromID constructs a [VMUMutableClassInfo] from an objc.ID.
func VMUMutableClassInfoFromID(id objc.ID) VMUMutableClassInfo {
	return VMUMutableClassInfo{VMUClassInfo: VMUClassInfoFromID(id)}
}

// Ensure VMUMutableClassInfo implements IVMUMutableClassInfo.
var _ IVMUMutableClassInfo = VMUMutableClassInfo{}

// An interface definition for the [VMUMutableClassInfo] class.
//
// # Methods
//
//   - [IVMUMutableClassInfo.SetFields]
//   - [IVMUMutableClassInfo.ReplaceFieldRecursivelyAtOffsetWithField]
//   - [IVMUMutableClassInfo.AddFields]
//   - [IVMUMutableClassInfo.AddComplexActionWithEvaluator]
//   - [IVMUMutableClassInfo.MutateTypeFieldsRecursivelyWithBlock]
//   - [IVMUMutableClassInfo.MutateTypeFieldsWithBlock]
//   - [IVMUMutableClassInfo.AddVariantForFieldWithEvaluator]
//   - [IVMUMutableClassInfo.AddVariantRecursivelyForFieldAtOffsetWithEvaluator]
//   - [IVMUMutableClassInfo.SetVariantScanTypeWithEvaluator]
//   - [IVMUMutableClassInfo.ReplaceFieldWithFields]
type IVMUMutableClassInfo interface {
	IVMUClassInfo

	// Topic: Methods

	SetFields(fields objectivec.IObject)
	ReplaceFieldRecursivelyAtOffsetWithField(recursively objectivec.IObject, offset uint32, field objectivec.IObject)
	AddFields(fields objectivec.IObject)
	AddComplexActionWithEvaluator(action unsafe.Pointer, evaluator unsafe.Pointer)
	MutateTypeFieldsRecursivelyWithBlock(block unsafe.Pointer)
	MutateTypeFieldsWithBlock(block unsafe.Pointer)
	AddVariantForFieldWithEvaluator(variant objectivec.IObject, field objectivec.IObject, evaluator unsafe.Pointer)
	AddVariantRecursivelyForFieldAtOffsetWithEvaluator(recursively objectivec.IObject, field objectivec.IObject, offset uint32, evaluator unsafe.Pointer)
	SetVariantScanTypeWithEvaluator(type_ uint32, evaluator unsafe.Pointer)
	ReplaceFieldWithFields(field objectivec.IObject, fields objectivec.IObject)
}

// Init initializes the instance.
func (v VMUMutableClassInfo) Init() VMUMutableClassInfo {
	rv := objc.SendIfResponds[VMUMutableClassInfo](v.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (v VMUMutableClassInfo) Autorelease() VMUMutableClassInfo {
	rv := objc.SendIfResponds[VMUMutableClassInfo](v.ID, objc.Sel("autorelease"))
	return rv
}

// NewVMUMutableClassInfo creates a new VMUMutableClassInfo instance.
func NewVMUMutableClassInfo() VMUMutableClassInfo {
	class := getVMUMutableClassInfoClass()
	rv := objc.SendIfResponds[VMUMutableClassInfo](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewVMUMutableClassInfoSwiftClassWithNameClassInfoTypeSize(name objectivec.IObject, type_ uint32, size uint64) VMUMutableClassInfo {
	instance := getVMUMutableClassInfoClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initSwiftClassWithName:classInfoType:size:"), name, type_, size)
	return VMUMutableClassInfoFromID(rv)
}

func NewVMUMutableClassInfoWithClassNameBinaryPathType(name objectivec.IObject, path objectivec.IObject, type_ uint32) VMUMutableClassInfo {
	instance := getVMUMutableClassInfoClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithClassName:binaryPath:type:"), name, path, type_)
	return VMUMutableClassInfoFromID(rv)
}

func NewVMUMutableClassInfoWithClassTypeInfoMapObjectIdentifier(_class uint64, type_ uint32, map_ objectivec.IObject, identifier objectivec.IObject) VMUMutableClassInfo {
	instance := getVMUMutableClassInfoClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithClass:type:infoMap:objectIdentifier:"), _class, type_, map_, identifier)
	return VMUMutableClassInfoFromID(rv)
}

func NewVMUMutableClassInfoWithClosureContextTypeInfoInfoMapSwiftFieldMetadataContext(context uint64, info unsafe.Pointer, map_ objectivec.IObject, context2 unsafe.Pointer) VMUMutableClassInfo {
	instance := getVMUMutableClassInfoClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithClosureContext:typeInfo:infoMap:swiftFieldMetadataContext:"), context, info, map_, context2)
	return VMUMutableClassInfoFromID(rv)
}

func NewVMUMutableClassInfoWithCoder(coder objectivec.IObject) VMUMutableClassInfo {
	instance := getVMUMutableClassInfoClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return VMUMutableClassInfoFromID(rv)
}

func NewVMUMutableClassInfoWithRealizedClassTypeInfoMapObjectIdentifier(_class uint64, type_ uint32, map_ objectivec.IObject, identifier objectivec.IObject) VMUMutableClassInfo {
	instance := getVMUMutableClassInfoClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithRealizedClass:type:infoMap:objectIdentifier:"), _class, type_, map_, identifier)
	return VMUMutableClassInfoFromID(rv)
}

func NewVMUMutableClassInfoWithSerializerClassMapVersionError(serializer objectivec.IObject, map_ objectivec.IObject, version uint32) (VMUMutableClassInfo, error) {
	var errorPtr objc.ID
	instance := getVMUMutableClassInfoClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithSerializer:classMap:version:error:"), serializer, map_, version, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return VMUMutableClassInfo{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return VMUMutableClassInfo{}, objc.ErrInitFailed
	}
	return VMUMutableClassInfoFromID(rv), nil
}

func (v VMUMutableClassInfo) SetFields(fields objectivec.IObject) {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("setFields:"), fields)
}
func (v VMUMutableClassInfo) ReplaceFieldRecursivelyAtOffsetWithField(recursively objectivec.IObject, offset uint32, field objectivec.IObject) {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("replaceFieldRecursively:atOffset:withField:"), recursively, offset, field)
}
func (v VMUMutableClassInfo) AddFields(fields objectivec.IObject) {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("addFields:"), fields)
}
func (v VMUMutableClassInfo) AddComplexActionWithEvaluator(action unsafe.Pointer, evaluator unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("addComplexAction:withEvaluator:"), action, evaluator)
}
func (v VMUMutableClassInfo) MutateTypeFieldsRecursivelyWithBlock(block unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("mutateTypeFieldsRecursivelyWithBlock:"), block)
}
func (v VMUMutableClassInfo) MutateTypeFieldsWithBlock(block unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("mutateTypeFieldsWithBlock:"), block)
}
func (v VMUMutableClassInfo) AddVariantForFieldWithEvaluator(variant objectivec.IObject, field objectivec.IObject, evaluator unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("addVariant:forField:withEvaluator:"), variant, field, evaluator)
}
func (v VMUMutableClassInfo) AddVariantRecursivelyForFieldAtOffsetWithEvaluator(recursively objectivec.IObject, field objectivec.IObject, offset uint32, evaluator unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("addVariantRecursively:forField:atOffset:withEvaluator:"), recursively, field, offset, evaluator)
}
func (v VMUMutableClassInfo) SetVariantScanTypeWithEvaluator(type_ uint32, evaluator unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("setVariantScanType:withEvaluator:"), type_, evaluator)
}
func (v VMUMutableClassInfo) ReplaceFieldWithFields(field objectivec.IObject, fields objectivec.IObject) {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("replaceField:withFields:"), field, fields)
}
