// Code generated from Apple documentation for symbolicationdt. DO NOT EDIT.

package symbolicationdt

import (
	"context"
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/internal/objcresult"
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
//   - [DvtVMUMutableClassInfo.AddComplexActionWithEvaluator]
//   - [DvtVMUMutableClassInfo.AddFields]
//   - [DvtVMUMutableClassInfo.AddVariantForFieldWithEvaluator]
//   - [DvtVMUMutableClassInfo.AddVariantRecursivelyForFieldAtOffsetWithEvaluator]
//   - [DvtVMUMutableClassInfo.MutateTypeFieldsRecursivelyWithBlock]
//   - [DvtVMUMutableClassInfo.MutateTypeFieldsWithBlock]
//   - [DvtVMUMutableClassInfo.ReplaceFieldWithFields]
//   - [DvtVMUMutableClassInfo.ReplaceFieldRecursivelyAtOffsetWithField]
//   - [DvtVMUMutableClassInfo.SetFields]
//   - [DvtVMUMutableClassInfo.SetVariantScanTypeWithEvaluator]
//   - [DvtVMUMutableClassInfo.SetBinaryPath]
//   - [DvtVMUMutableClassInfo.SetDefaultScanType]
//   - [DvtVMUMutableClassInfo.SetDisplayName]
//   - [DvtVMUMutableClassInfo.SetHasStorageIvar]
//   - [DvtVMUMutableClassInfo.SetInfoType]
//   - [DvtVMUMutableClassInfo.SetInstanceSize]
//   - [DvtVMUMutableClassInfo.SetIsCoreMediaFigObject]
//   - [DvtVMUMutableClassInfo.SetIsRootClass]
//   - [DvtVMUMutableClassInfo.SetIsStorageForSpecificOwnerClassInfo]
//   - [DvtVMUMutableClassInfo.SetSuperclassInfo]
//   - [DvtVMUMutableClassInfo.SetSuperclassOffset]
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
//   - [IDvtVMUMutableClassInfo.AddComplexActionWithEvaluator]
//   - [IDvtVMUMutableClassInfo.AddFields]
//   - [IDvtVMUMutableClassInfo.AddVariantForFieldWithEvaluator]
//   - [IDvtVMUMutableClassInfo.AddVariantRecursivelyForFieldAtOffsetWithEvaluator]
//   - [IDvtVMUMutableClassInfo.MutateTypeFieldsRecursivelyWithBlock]
//   - [IDvtVMUMutableClassInfo.MutateTypeFieldsWithBlock]
//   - [IDvtVMUMutableClassInfo.ReplaceFieldWithFields]
//   - [IDvtVMUMutableClassInfo.ReplaceFieldRecursivelyAtOffsetWithField]
//   - [IDvtVMUMutableClassInfo.SetFields]
//   - [IDvtVMUMutableClassInfo.SetVariantScanTypeWithEvaluator]
//   - [IDvtVMUMutableClassInfo.SetBinaryPath]
//   - [IDvtVMUMutableClassInfo.SetDefaultScanType]
//   - [IDvtVMUMutableClassInfo.SetDisplayName]
//   - [IDvtVMUMutableClassInfo.SetHasStorageIvar]
//   - [IDvtVMUMutableClassInfo.SetInfoType]
//   - [IDvtVMUMutableClassInfo.SetInstanceSize]
//   - [IDvtVMUMutableClassInfo.SetIsCoreMediaFigObject]
//   - [IDvtVMUMutableClassInfo.SetIsRootClass]
//   - [IDvtVMUMutableClassInfo.SetIsStorageForSpecificOwnerClassInfo]
//   - [IDvtVMUMutableClassInfo.SetSuperclassInfo]
//   - [IDvtVMUMutableClassInfo.SetSuperclassOffset]
type IDvtVMUMutableClassInfo interface {
	IDvtVMUClassInfo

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
	SetSuperclassInfo(value IDvtVMUClassInfo)
	SetSuperclassOffset(value uint32)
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

func NewDvtVMUMutableClassInfoSwiftClassWithNameClassInfoTypeSize(name objectivec.IObject, type_ uint32, size uint64) DvtVMUMutableClassInfo {
	instance := getDvtVMUMutableClassInfoClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initSwiftClassWithName:classInfoType:size:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUMutableClassInfo{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initSwiftClassWithName:classInfoType:size:"), name, type_, size)
	return DvtVMUMutableClassInfoFromID(rv)
}

func NewDvtVMUMutableClassInfoWithClassNameBinaryPathType(name objectivec.IObject, path objectivec.IObject, type_ uint32) DvtVMUMutableClassInfo {
	instance := getDvtVMUMutableClassInfoClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithClassName:binaryPath:type:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUMutableClassInfo{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithClassName:binaryPath:type:"), name, path, type_)
	return DvtVMUMutableClassInfoFromID(rv)
}

func NewDvtVMUMutableClassInfoWithClassTypeInfoMapObjectIdentifier(class uint64, type_ uint32, map_ objectivec.IObject, identifier objectivec.IObject) DvtVMUMutableClassInfo {
	instance := getDvtVMUMutableClassInfoClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithClass:type:infoMap:objectIdentifier:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUMutableClassInfo{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithClass:type:infoMap:objectIdentifier:"), class, type_, map_, identifier)
	return DvtVMUMutableClassInfoFromID(rv)
}

func NewDvtVMUMutableClassInfoWithClosureContextTypeInfoInfoMapSwiftFieldMetadataContext(context uint64, info SwiftTypeinfo, map_ objectivec.IObject, context2 *LibSwiftRemoteMirrorWrapper) DvtVMUMutableClassInfo {
	instance := getDvtVMUMutableClassInfoClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithClosureContext:typeInfo:infoMap:swiftFieldMetadataContext:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUMutableClassInfo{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithClosureContext:typeInfo:infoMap:swiftFieldMetadataContext:"), context, info, map_, unsafe.Pointer(context2))
	return DvtVMUMutableClassInfoFromID(rv)
}

func NewDvtVMUMutableClassInfoWithCoder(coder objectivec.IObject) DvtVMUMutableClassInfo {
	instance := getDvtVMUMutableClassInfoClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUMutableClassInfo{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return DvtVMUMutableClassInfoFromID(rv)
}

func NewDvtVMUMutableClassInfoWithRealizedClassTypeInfoMapObjectIdentifier(class uint64, type_ uint32, map_ objectivec.IObject, identifier objectivec.IObject) DvtVMUMutableClassInfo {
	instance := getDvtVMUMutableClassInfoClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithRealizedClass:type:infoMap:objectIdentifier:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUMutableClassInfo{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithRealizedClass:type:infoMap:objectIdentifier:"), class, type_, map_, identifier)
	return DvtVMUMutableClassInfoFromID(rv)
}

func NewDvtVMUMutableClassInfoWithSerializerClassMapVersionError(serializer objectivec.IObject, map_ objectivec.IObject, version uint32) (DvtVMUMutableClassInfo, error) {
	var errorPtr objc.ID
	instance := getDvtVMUMutableClassInfoClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithSerializer:classMap:version:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUMutableClassInfo{}, &objc.UnrecognizedSelectorError{Selector: "initWithSerializer:classMap:version:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithSerializer:classMap:version:error:"), serializer, map_, version, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return DvtVMUMutableClassInfo{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return DvtVMUMutableClassInfo{}, objc.ErrInitFailed
	}
	return DvtVMUMutableClassInfoFromID(rv), nil
}

func (d DvtVMUMutableClassInfo) AddComplexActionWithEvaluator(action VoidHandler, evaluator VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(action)
	defer _cleanup0()
	_block1, _cleanup1 := NewVoidBlock(evaluator)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("addComplexAction:withEvaluator:"), _block0, _block1)
}
func (d DvtVMUMutableClassInfo) AddFields(fields objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("addFields:"), fields)
}
func (d DvtVMUMutableClassInfo) AddVariantForFieldWithEvaluator(variant objectivec.IObject, field objectivec.IObject, evaluator VoidHandler) {
	_block2, _cleanup2 := NewVoidBlock(evaluator)
	defer _cleanup2()
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("addVariant:forField:withEvaluator:"), variant, field, _block2)
}
func (d DvtVMUMutableClassInfo) AddVariantRecursivelyForFieldAtOffsetWithEvaluator(recursively objectivec.IObject, field objectivec.IObject, offset uint32, evaluator VoidHandler) {
	_block3, _cleanup3 := NewVoidBlock(evaluator)
	defer _cleanup3()
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("addVariantRecursively:forField:atOffset:withEvaluator:"), recursively, field, offset, _block3)
}
func (d DvtVMUMutableClassInfo) MutateTypeFieldsRecursivelyWithBlock(block VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(block)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("mutateTypeFieldsRecursivelyWithBlock:"), _block0)
}
func (d DvtVMUMutableClassInfo) MutateTypeFieldsWithBlock(block VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(block)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("mutateTypeFieldsWithBlock:"), _block0)
}
func (d DvtVMUMutableClassInfo) ReplaceFieldWithFields(field objectivec.IObject, fields objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("replaceField:withFields:"), field, fields)
}
func (d DvtVMUMutableClassInfo) ReplaceFieldRecursivelyAtOffsetWithField(recursively objectivec.IObject, offset uint32, field objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("replaceFieldRecursively:atOffset:withField:"), recursively, offset, field)
}
func (d DvtVMUMutableClassInfo) SetFields(fields objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setFields:"), fields)
}
func (d DvtVMUMutableClassInfo) SetVariantScanTypeWithEvaluator(type_ uint32, evaluator VoidHandler) {
	_block1, _cleanup1 := NewVoidBlock(evaluator)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setVariantScanType:withEvaluator:"), type_, _block1)
}

// SetBinaryPath sets the binaryPath property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/SymbolicationDT/DVT_VMUMutableClassInfo/binaryPath
func (d DvtVMUMutableClassInfo) SetBinaryPath(value string) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setBinaryPath:"), objc.String(value))
}

// SetDefaultScanType sets the defaultScanType property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/SymbolicationDT/DVT_VMUMutableClassInfo/defaultScanType
func (d DvtVMUMutableClassInfo) SetDefaultScanType(value uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setDefaultScanType:"), value)
}

// SetDisplayName sets the displayName property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/SymbolicationDT/DVT_VMUMutableClassInfo/displayName
func (d DvtVMUMutableClassInfo) SetDisplayName(value string) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setDisplayName:"), objc.String(value))
}

// SetHasStorageIvar sets the hasStorageIvar property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/SymbolicationDT/DVT_VMUMutableClassInfo/hasStorageIvar
func (d DvtVMUMutableClassInfo) SetHasStorageIvar(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setHasStorageIvar:"), value)
}

// SetInfoType sets the infoType property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/SymbolicationDT/DVT_VMUMutableClassInfo/infoType
func (d DvtVMUMutableClassInfo) SetInfoType(value uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setInfoType:"), value)
}

// SetInstanceSize sets the instanceSize property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/SymbolicationDT/DVT_VMUMutableClassInfo/instanceSize
func (d DvtVMUMutableClassInfo) SetInstanceSize(value uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setInstanceSize:"), value)
}

// SetIsCoreMediaFigObject sets the isCoreMediaFigObject property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/SymbolicationDT/DVT_VMUMutableClassInfo/isCoreMediaFigObject
func (d DvtVMUMutableClassInfo) SetIsCoreMediaFigObject(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setIsCoreMediaFigObject:"), value)
}

// SetIsRootClass sets the isRootClass property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/SymbolicationDT/DVT_VMUMutableClassInfo/isRootClass
func (d DvtVMUMutableClassInfo) SetIsRootClass(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setIsRootClass:"), value)
}

// SetIsStorageForSpecificOwnerClassInfo sets the isStorageForSpecificOwnerClassInfo property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/SymbolicationDT/DVT_VMUMutableClassInfo/isStorageForSpecificOwnerClassInfo
func (d DvtVMUMutableClassInfo) SetIsStorageForSpecificOwnerClassInfo(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setIsStorageForSpecificOwnerClassInfo:"), value)
}

// SetSuperclassInfo sets the superclassInfo property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/SymbolicationDT/DVT_VMUMutableClassInfo/superclassInfo
func (d DvtVMUMutableClassInfo) SetSuperclassInfo(value IDvtVMUClassInfo) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setSuperclassInfo:"), value)
}

// SetSuperclassOffset sets the superclassOffset property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/SymbolicationDT/DVT_VMUMutableClassInfo/superclassOffset
func (d DvtVMUMutableClassInfo) SetSuperclassOffset(value uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setSuperclassOffset:"), value)
}

// AddComplexActionWithEvaluatorSync is a synchronous wrapper around [DvtVMUMutableClassInfo.AddComplexActionWithEvaluator].
// It blocks until the completion handler fires or the context is cancelled.
func (d DvtVMUMutableClassInfo) AddComplexActionWithEvaluatorSync(ctx context.Context, action VoidHandler) error {
	done := objcresult.New(func(*struct{}) {})
	d.AddComplexActionWithEvaluator(action, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// AddVariantForFieldWithEvaluatorSync is a synchronous wrapper around [DvtVMUMutableClassInfo.AddVariantForFieldWithEvaluator].
// It blocks until the completion handler fires or the context is cancelled.
func (d DvtVMUMutableClassInfo) AddVariantForFieldWithEvaluatorSync(ctx context.Context, variant objectivec.IObject, field objectivec.IObject) error {
	done := objcresult.New(func(*struct{}) {})
	d.AddVariantForFieldWithEvaluator(variant, field, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// AddVariantRecursivelyForFieldAtOffsetWithEvaluatorSync is a synchronous wrapper around [DvtVMUMutableClassInfo.AddVariantRecursivelyForFieldAtOffsetWithEvaluator].
// It blocks until the completion handler fires or the context is cancelled.
func (d DvtVMUMutableClassInfo) AddVariantRecursivelyForFieldAtOffsetWithEvaluatorSync(ctx context.Context, recursively objectivec.IObject, field objectivec.IObject, offset uint32) error {
	done := objcresult.New(func(*struct{}) {})
	d.AddVariantRecursivelyForFieldAtOffsetWithEvaluator(recursively, field, offset, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// MutateTypeFieldsRecursivelyWithBlockSync is a synchronous wrapper around [DvtVMUMutableClassInfo.MutateTypeFieldsRecursivelyWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (d DvtVMUMutableClassInfo) MutateTypeFieldsRecursivelyWithBlockSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	d.MutateTypeFieldsRecursivelyWithBlock(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// MutateTypeFieldsWithBlockSync is a synchronous wrapper around [DvtVMUMutableClassInfo.MutateTypeFieldsWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (d DvtVMUMutableClassInfo) MutateTypeFieldsWithBlockSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	d.MutateTypeFieldsWithBlock(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// SetVariantScanTypeWithEvaluatorSync is a synchronous wrapper around [DvtVMUMutableClassInfo.SetVariantScanTypeWithEvaluator].
// It blocks until the completion handler fires or the context is cancelled.
func (d DvtVMUMutableClassInfo) SetVariantScanTypeWithEvaluatorSync(ctx context.Context, type_ uint32) error {
	done := objcresult.New(func(*struct{}) {})
	d.SetVariantScanTypeWithEvaluator(type_, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}
