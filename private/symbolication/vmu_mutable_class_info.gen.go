// Code generated from Apple documentation for symbolication. DO NOT EDIT.

package symbolication

import (
	"context"
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/internal/objcresult"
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
//   - [VMUMutableClassInfo.AddComplexActionWithEvaluator]
//   - [VMUMutableClassInfo.AddFields]
//   - [VMUMutableClassInfo.AddVariantForFieldWithEvaluator]
//   - [VMUMutableClassInfo.AddVariantRecursivelyForFieldAtOffsetWithEvaluator]
//   - [VMUMutableClassInfo.MutateTypeFieldsRecursivelyWithBlock]
//   - [VMUMutableClassInfo.MutateTypeFieldsWithBlock]
//   - [VMUMutableClassInfo.ReplaceFieldWithFields]
//   - [VMUMutableClassInfo.ReplaceFieldRecursivelyAtOffsetWithField]
//   - [VMUMutableClassInfo.SetFields]
//   - [VMUMutableClassInfo.SetVariantScanTypeWithEvaluator]
//   - [VMUMutableClassInfo.SetBinaryPath]
//   - [VMUMutableClassInfo.SetDefaultScanType]
//   - [VMUMutableClassInfo.SetDisplayName]
//   - [VMUMutableClassInfo.SetHasStorageIvar]
//   - [VMUMutableClassInfo.SetInfoType]
//   - [VMUMutableClassInfo.SetInstanceSize]
//   - [VMUMutableClassInfo.SetIsCoreMediaFigObject]
//   - [VMUMutableClassInfo.SetIsRootClass]
//   - [VMUMutableClassInfo.SetIsStorageForSpecificOwnerClassInfo]
//   - [VMUMutableClassInfo.SetSuperclassInfo]
//   - [VMUMutableClassInfo.SetSuperclassOffset]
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
//   - [IVMUMutableClassInfo.AddComplexActionWithEvaluator]
//   - [IVMUMutableClassInfo.AddFields]
//   - [IVMUMutableClassInfo.AddVariantForFieldWithEvaluator]
//   - [IVMUMutableClassInfo.AddVariantRecursivelyForFieldAtOffsetWithEvaluator]
//   - [IVMUMutableClassInfo.MutateTypeFieldsRecursivelyWithBlock]
//   - [IVMUMutableClassInfo.MutateTypeFieldsWithBlock]
//   - [IVMUMutableClassInfo.ReplaceFieldWithFields]
//   - [IVMUMutableClassInfo.ReplaceFieldRecursivelyAtOffsetWithField]
//   - [IVMUMutableClassInfo.SetFields]
//   - [IVMUMutableClassInfo.SetVariantScanTypeWithEvaluator]
//   - [IVMUMutableClassInfo.SetBinaryPath]
//   - [IVMUMutableClassInfo.SetDefaultScanType]
//   - [IVMUMutableClassInfo.SetDisplayName]
//   - [IVMUMutableClassInfo.SetHasStorageIvar]
//   - [IVMUMutableClassInfo.SetInfoType]
//   - [IVMUMutableClassInfo.SetInstanceSize]
//   - [IVMUMutableClassInfo.SetIsCoreMediaFigObject]
//   - [IVMUMutableClassInfo.SetIsRootClass]
//   - [IVMUMutableClassInfo.SetIsStorageForSpecificOwnerClassInfo]
//   - [IVMUMutableClassInfo.SetSuperclassInfo]
//   - [IVMUMutableClassInfo.SetSuperclassOffset]
type IVMUMutableClassInfo interface {
	IVMUClassInfo

	// Topic: Methods

	AddComplexActionWithEvaluator(action VoidHandler, evaluator VoidHandler)
	AddFields(fields objectivec.IObject)
	AddVariantForFieldWithEvaluator(variant objectivec.IObject, field objectivec.IObject, evaluator VoidHandler)
	AddVariantRecursivelyForFieldAtOffsetWithEvaluator(recursively objectivec.IObject, field objectivec.IObject, offset uint32, evaluator VoidHandler)
	MutateTypeFieldsRecursivelyWithBlock(block VoidHandler)
	MutateTypeFieldsWithBlock(block VoidHandler)
	ReplaceFieldWithFields(field objectivec.IObject, fields objectivec.IObject)
	ReplaceFieldRecursivelyAtOffsetWithField(recursively objectivec.IObject, offset uint32, field objectivec.IObject)
	SetFields(fields objectivec.IObject)
	SetVariantScanTypeWithEvaluator(type_ uint32, evaluator VoidHandler)
	SetBinaryPath(value string)
	SetDefaultScanType(value uint32)
	SetDisplayName(value string)
	SetHasStorageIvar(value bool)
	SetInfoType(value uint32)
	SetInstanceSize(value uint32)
	SetIsCoreMediaFigObject(value bool)
	SetIsRootClass(value bool)
	SetIsStorageForSpecificOwnerClassInfo(value bool)
	SetSuperclassInfo(value IVMUClassInfo)
	SetSuperclassOffset(value uint32)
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
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initSwiftClassWithName:classInfoType:size:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUMutableClassInfo{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initSwiftClassWithName:classInfoType:size:"), name, type_, size)
	return VMUMutableClassInfoFromID(rv)
}

func NewVMUMutableClassInfoWithClassNameBinaryPathType(name objectivec.IObject, path objectivec.IObject, type_ uint32) VMUMutableClassInfo {
	instance := getVMUMutableClassInfoClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithClassName:binaryPath:type:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUMutableClassInfo{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithClassName:binaryPath:type:"), name, path, type_)
	return VMUMutableClassInfoFromID(rv)
}

func NewVMUMutableClassInfoWithClassTypeInfoMapObjectIdentifier(class uint64, type_ uint32, map_ objectivec.IObject, identifier objectivec.IObject) VMUMutableClassInfo {
	instance := getVMUMutableClassInfoClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithClass:type:infoMap:objectIdentifier:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUMutableClassInfo{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithClass:type:infoMap:objectIdentifier:"), class, type_, map_, identifier)
	return VMUMutableClassInfoFromID(rv)
}

func NewVMUMutableClassInfoWithClosureContextTypeInfoInfoMapSwiftFieldMetadataContext(context uint64, info SwiftTypeinfo, map_ objectivec.IObject, context2 *LibSwiftRemoteMirrorWrapper) VMUMutableClassInfo {
	instance := getVMUMutableClassInfoClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithClosureContext:typeInfo:infoMap:swiftFieldMetadataContext:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUMutableClassInfo{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithClosureContext:typeInfo:infoMap:swiftFieldMetadataContext:"), context, info, map_, unsafe.Pointer(context2))
	return VMUMutableClassInfoFromID(rv)
}

func NewVMUMutableClassInfoWithCoder(coder objectivec.IObject) VMUMutableClassInfo {
	instance := getVMUMutableClassInfoClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUMutableClassInfo{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return VMUMutableClassInfoFromID(rv)
}

func NewVMUMutableClassInfoWithRealizedClassTypeInfoMapObjectIdentifier(class uint64, type_ uint32, map_ objectivec.IObject, identifier objectivec.IObject) VMUMutableClassInfo {
	instance := getVMUMutableClassInfoClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithRealizedClass:type:infoMap:objectIdentifier:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUMutableClassInfo{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithRealizedClass:type:infoMap:objectIdentifier:"), class, type_, map_, identifier)
	return VMUMutableClassInfoFromID(rv)
}

func NewVMUMutableClassInfoWithSerializerClassMapVersionError(serializer objectivec.IObject, map_ objectivec.IObject, version uint32) (VMUMutableClassInfo, error) {
	var errorPtr objc.ID
	instance := getVMUMutableClassInfoClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithSerializer:classMap:version:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUMutableClassInfo{}, &objc.UnrecognizedSelectorError{Selector: "initWithSerializer:classMap:version:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithSerializer:classMap:version:error:"), serializer, map_, version, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return VMUMutableClassInfo{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return VMUMutableClassInfo{}, objc.ErrInitFailed
	}
	return VMUMutableClassInfoFromID(rv), nil
}

func (v VMUMutableClassInfo) AddComplexActionWithEvaluator(action VoidHandler, evaluator VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(action)
	defer _cleanup0()
	_block1, _cleanup1 := NewVoidBlock(evaluator)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("addComplexAction:withEvaluator:"), _block0, _block1)
}
func (v VMUMutableClassInfo) AddFields(fields objectivec.IObject) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("addFields:"), fields)
}
func (v VMUMutableClassInfo) AddVariantForFieldWithEvaluator(variant objectivec.IObject, field objectivec.IObject, evaluator VoidHandler) {
	_block2, _cleanup2 := NewVoidBlock(evaluator)
	defer _cleanup2()
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("addVariant:forField:withEvaluator:"), variant, field, _block2)
}
func (v VMUMutableClassInfo) AddVariantRecursivelyForFieldAtOffsetWithEvaluator(recursively objectivec.IObject, field objectivec.IObject, offset uint32, evaluator VoidHandler) {
	_block3, _cleanup3 := NewVoidBlock(evaluator)
	defer _cleanup3()
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("addVariantRecursively:forField:atOffset:withEvaluator:"), recursively, field, offset, _block3)
}
func (v VMUMutableClassInfo) MutateTypeFieldsRecursivelyWithBlock(block VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(block)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("mutateTypeFieldsRecursivelyWithBlock:"), _block0)
}
func (v VMUMutableClassInfo) MutateTypeFieldsWithBlock(block VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(block)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("mutateTypeFieldsWithBlock:"), _block0)
}
func (v VMUMutableClassInfo) ReplaceFieldWithFields(field objectivec.IObject, fields objectivec.IObject) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("replaceField:withFields:"), field, fields)
}
func (v VMUMutableClassInfo) ReplaceFieldRecursivelyAtOffsetWithField(recursively objectivec.IObject, offset uint32, field objectivec.IObject) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("replaceFieldRecursively:atOffset:withField:"), recursively, offset, field)
}
func (v VMUMutableClassInfo) SetFields(fields objectivec.IObject) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setFields:"), fields)
}
func (v VMUMutableClassInfo) SetVariantScanTypeWithEvaluator(type_ uint32, evaluator VoidHandler) {
	_block1, _cleanup1 := NewVoidBlock(evaluator)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setVariantScanType:withEvaluator:"), type_, _block1)
}

// SetBinaryPath sets the binaryPath property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/Symbolication/VMUMutableClassInfo/binaryPath
func (v VMUMutableClassInfo) SetBinaryPath(value string) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setBinaryPath:"), objc.String(value))
}

// SetDefaultScanType sets the defaultScanType property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/Symbolication/VMUMutableClassInfo/defaultScanType
func (v VMUMutableClassInfo) SetDefaultScanType(value uint32) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setDefaultScanType:"), value)
}

// SetDisplayName sets the displayName property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/Symbolication/VMUMutableClassInfo/displayName
func (v VMUMutableClassInfo) SetDisplayName(value string) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setDisplayName:"), objc.String(value))
}

// SetHasStorageIvar sets the hasStorageIvar property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/Symbolication/VMUMutableClassInfo/hasStorageIvar
func (v VMUMutableClassInfo) SetHasStorageIvar(value bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setHasStorageIvar:"), value)
}

// SetInfoType sets the infoType property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/Symbolication/VMUMutableClassInfo/infoType
func (v VMUMutableClassInfo) SetInfoType(value uint32) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setInfoType:"), value)
}

// SetInstanceSize sets the instanceSize property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/Symbolication/VMUMutableClassInfo/instanceSize
func (v VMUMutableClassInfo) SetInstanceSize(value uint32) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setInstanceSize:"), value)
}

// SetIsCoreMediaFigObject sets the isCoreMediaFigObject property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/Symbolication/VMUMutableClassInfo/isCoreMediaFigObject
func (v VMUMutableClassInfo) SetIsCoreMediaFigObject(value bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setIsCoreMediaFigObject:"), value)
}

// SetIsRootClass sets the isRootClass property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/Symbolication/VMUMutableClassInfo/isRootClass
func (v VMUMutableClassInfo) SetIsRootClass(value bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setIsRootClass:"), value)
}

// SetIsStorageForSpecificOwnerClassInfo sets the isStorageForSpecificOwnerClassInfo property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/Symbolication/VMUMutableClassInfo/isStorageForSpecificOwnerClassInfo
func (v VMUMutableClassInfo) SetIsStorageForSpecificOwnerClassInfo(value bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setIsStorageForSpecificOwnerClassInfo:"), value)
}

// SetSuperclassInfo sets the superclassInfo property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/Symbolication/VMUMutableClassInfo/superclassInfo
func (v VMUMutableClassInfo) SetSuperclassInfo(value IVMUClassInfo) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setSuperclassInfo:"), value)
}

// SetSuperclassOffset sets the superclassOffset property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/Symbolication/VMUMutableClassInfo/superclassOffset
func (v VMUMutableClassInfo) SetSuperclassOffset(value uint32) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setSuperclassOffset:"), value)
}

// AddComplexActionWithEvaluatorSync is a synchronous wrapper around [VMUMutableClassInfo.AddComplexActionWithEvaluator].
// It blocks until the completion handler fires or the context is cancelled.
func (v VMUMutableClassInfo) AddComplexActionWithEvaluatorSync(ctx context.Context, action VoidHandler) error {
	done := objcresult.New(func(*struct{}) {})
	v.AddComplexActionWithEvaluator(action, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// AddVariantForFieldWithEvaluatorSync is a synchronous wrapper around [VMUMutableClassInfo.AddVariantForFieldWithEvaluator].
// It blocks until the completion handler fires or the context is cancelled.
func (v VMUMutableClassInfo) AddVariantForFieldWithEvaluatorSync(ctx context.Context, variant objectivec.IObject, field objectivec.IObject) error {
	done := objcresult.New(func(*struct{}) {})
	v.AddVariantForFieldWithEvaluator(variant, field, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// AddVariantRecursivelyForFieldAtOffsetWithEvaluatorSync is a synchronous wrapper around [VMUMutableClassInfo.AddVariantRecursivelyForFieldAtOffsetWithEvaluator].
// It blocks until the completion handler fires or the context is cancelled.
func (v VMUMutableClassInfo) AddVariantRecursivelyForFieldAtOffsetWithEvaluatorSync(ctx context.Context, recursively objectivec.IObject, field objectivec.IObject, offset uint32) error {
	done := objcresult.New(func(*struct{}) {})
	v.AddVariantRecursivelyForFieldAtOffsetWithEvaluator(recursively, field, offset, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// MutateTypeFieldsRecursivelyWithBlockSync is a synchronous wrapper around [VMUMutableClassInfo.MutateTypeFieldsRecursivelyWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (v VMUMutableClassInfo) MutateTypeFieldsRecursivelyWithBlockSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	v.MutateTypeFieldsRecursivelyWithBlock(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// MutateTypeFieldsWithBlockSync is a synchronous wrapper around [VMUMutableClassInfo.MutateTypeFieldsWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (v VMUMutableClassInfo) MutateTypeFieldsWithBlockSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	v.MutateTypeFieldsWithBlock(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// SetVariantScanTypeWithEvaluatorSync is a synchronous wrapper around [VMUMutableClassInfo.SetVariantScanTypeWithEvaluator].
// It blocks until the completion handler fires or the context is cancelled.
func (v VMUMutableClassInfo) SetVariantScanTypeWithEvaluatorSync(ctx context.Context, type_ uint32) error {
	done := objcresult.New(func(*struct{}) {})
	v.SetVariantScanTypeWithEvaluator(type_, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}
