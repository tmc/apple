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

// The class instance for the [VMUClassInfo] class.
var (
	_VMUClassInfoClass     VMUClassInfoClass
	_VMUClassInfoClassOnce sync.Once
)

func getVMUClassInfoClass() VMUClassInfoClass {
	_VMUClassInfoClassOnce.Do(func() {
		_VMUClassInfoClass = VMUClassInfoClass{class: objc.GetClass("VMUClassInfo")}
	})
	return _VMUClassInfoClass
}

// GetVMUClassInfoClass returns the class object for VMUClassInfo.
func GetVMUClassInfoClass() VMUClassInfoClass {
	return getVMUClassInfoClass()
}

type VMUClassInfoClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (vc VMUClassInfoClass) Class() objc.Class {
	return vc.class
}

// Alloc allocates memory for a new instance of the class.
func (vc VMUClassInfoClass) Alloc() VMUClassInfo {
	rv := objc.SendIfResponds[VMUClassInfo](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [VMUClassInfo._addComplexActionWithEvaluator]
//   - [VMUClassInfo._addFields]
//   - [VMUClassInfo._addVariantActionWithEvaluator]
//   - [VMUClassInfo._adjustInstanceSize]
//   - [VMUClassInfo._applyExtendedLayoutWithSize]
//   - [VMUClassInfo._copyWithInstanceSizeSuperclassOffsetAsVariantMutable]
//   - [VMUClassInfo._demangleClassName]
//   - [VMUClassInfo._determineBinaryPathUsingObjectIdentifierRemoteClassNameLoc]
//   - [VMUClassInfo._determineIfCollectionClassStorage]
//   - [VMUClassInfo._freeLocalIvarList]
//   - [VMUClassInfo._identifyObjCClassStructureBlocksForIsaIsMetaclassWithScannerAddressIdentifierBlock]
//   - [VMUClassInfo._initWithClassTypeRealizedOnlyInfoMapObjectIdentifier]
//   - [VMUClassInfo._ivarGapForClass]
//   - [VMUClassInfo._logDescriptionWithSuperclassesIndentationToLogger]
//   - [VMUClassInfo._objcABIFromObjectIdentifier]
//   - [VMUClassInfo._parseIvarsAndLayouts]
//   - [VMUClassInfo._processARRLayoutScanType]
//   - [VMUClassInfo._replaceFieldWithFields]
//   - [VMUClassInfo._replaceFieldRecursivelyAtOffsetWithField]
//   - [VMUClassInfo._setBinaryPathSanitize]
//   - [VMUClassInfo._setClassNameWithAddressTargetTask]
//   - [VMUClassInfo._setDefaultScanType]
//   - [VMUClassInfo._setDisplayName]
//   - [VMUClassInfo._setFields]
//   - [VMUClassInfo._setHasStorageIvar]
//   - [VMUClassInfo._setInfoType]
//   - [VMUClassInfo._setInstanceSize]
//   - [VMUClassInfo._setIsCoreMediaFigObject]
//   - [VMUClassInfo._setIsRootClass]
//   - [VMUClassInfo._setIsStorageForSpecificOwnerClassInfo]
//   - [VMUClassInfo._setIsa]
//   - [VMUClassInfo._setSuperclassInfo]
//   - [VMUClassInfo._setSuperclassOffset]
//   - [VMUClassInfo._totalIvarCount]
//   - [VMUClassInfo.BinaryName]
//   - [VMUClassInfo.BinaryPath]
//   - [VMUClassInfo.ClassName]
//   - [VMUClassInfo.DefaultScanType]
//   - [VMUClassInfo.DisplayName]
//   - [VMUClassInfo.EncodeWithCoder]
//   - [VMUClassInfo.EnumerateAllFieldsWithBlock]
//   - [VMUClassInfo.EnumerateClassHierarchyWithBlock]
//   - [VMUClassInfo.EnumerateScanningLocationsForSizeWithBlock]
//   - [VMUClassInfo.EnumerateSublayoutsForSizeWithBlock]
//   - [VMUClassInfo.EnumerateTypeFieldsWithBlock]
//   - [VMUClassInfo.FieldAtOrBeforeOffset]
//   - [VMUClassInfo.FirstFieldWithName]
//   - [VMUClassInfo.FullIvarDescription]
//   - [VMUClassInfo.GenericInfo]
//   - [VMUClassInfo.HasCppConstructorOrDestructor]
//   - [VMUClassInfo.HasSpecificLayout]
//   - [VMUClassInfo.HasStorageIvar]
//   - [VMUClassInfo.HasVariantLayout]
//   - [VMUClassInfo.IdentifyObjCClassStructureBlocksWithScannerAddressIdentifierBlock]
//   - [VMUClassInfo.InfoType]
//   - [VMUClassInfo.InstanceSize]
//   - [VMUClassInfo.InstanceSpecificInfoForObjectOfSizeWithScannerMemoryCache]
//   - [VMUClassInfo.IsARR]
//   - [VMUClassInfo.IsCoreMediaFigObject]
//   - [VMUClassInfo.IsDerivedFromStackBacktrace]
//   - [VMUClassInfo.SetIsDerivedFromStackBacktrace]
//   - [VMUClassInfo.IsMetaClass]
//   - [VMUClassInfo.IsNullClassInfo]
//   - [VMUClassInfo.IsOSObject]
//   - [VMUClassInfo.IsRealized]
//   - [VMUClassInfo.IsRootClass]
//   - [VMUClassInfo.IsStorageForSpecificOwnerClassInfo]
//   - [VMUClassInfo.IsStorageForSwiftOrCPlusPlusCollectionClassInfo]
//   - [VMUClassInfo.IvarCount]
//   - [VMUClassInfo.IvarGapForClassHierarchy]
//   - [VMUClassInfo.PointerSize]
//   - [VMUClassInfo.RemoteIsa]
//   - [VMUClassInfo.ScanDescriptionWithSize]
//   - [VMUClassInfo.SerializeWithClassMapSimpleSerializerVersion]
//   - [VMUClassInfo.ShortIvarDescription]
//   - [VMUClassInfo.SuperclassInfo]
//   - [VMUClassInfo.SuperclassOffset]
//   - [VMUClassInfo.Type]
//   - [VMUClassInfo.TypeName]
//   - [VMUClassInfo.UsesSwiftRefcounting]
//   - [VMUClassInfo.InitSwiftClassWithNameClassInfoTypeSize]
//   - [VMUClassInfo.InitWithClassTypeInfoMapObjectIdentifier]
//   - [VMUClassInfo.InitWithClassNameBinaryPathType]
//   - [VMUClassInfo.InitWithClosureContextTypeInfoInfoMapSwiftFieldMetadataContext]
//   - [VMUClassInfo.InitWithCoder]
//   - [VMUClassInfo.InitWithRealizedClassTypeInfoMapObjectIdentifier]
//   - [VMUClassInfo.InitWithSerializerClassMapVersionError]
type VMUClassInfo struct {
	objectivec.Object
}

// VMUClassInfoFromID constructs a [VMUClassInfo] from an objc.ID.
func VMUClassInfoFromID(id objc.ID) VMUClassInfo {
	return VMUClassInfo{objectivec.Object{ID: id}}
}

// Ensure VMUClassInfo implements IVMUClassInfo.
var _ IVMUClassInfo = VMUClassInfo{}

// An interface definition for the [VMUClassInfo] class.
//
// # Methods
//
//   - [IVMUClassInfo._addComplexActionWithEvaluator]
//   - [IVMUClassInfo._addFields]
//   - [IVMUClassInfo._addVariantActionWithEvaluator]
//   - [IVMUClassInfo._adjustInstanceSize]
//   - [IVMUClassInfo._applyExtendedLayoutWithSize]
//   - [IVMUClassInfo._copyWithInstanceSizeSuperclassOffsetAsVariantMutable]
//   - [IVMUClassInfo._demangleClassName]
//   - [IVMUClassInfo._determineBinaryPathUsingObjectIdentifierRemoteClassNameLoc]
//   - [IVMUClassInfo._determineIfCollectionClassStorage]
//   - [IVMUClassInfo._freeLocalIvarList]
//   - [IVMUClassInfo._identifyObjCClassStructureBlocksForIsaIsMetaclassWithScannerAddressIdentifierBlock]
//   - [IVMUClassInfo._initWithClassTypeRealizedOnlyInfoMapObjectIdentifier]
//   - [IVMUClassInfo._ivarGapForClass]
//   - [IVMUClassInfo._logDescriptionWithSuperclassesIndentationToLogger]
//   - [IVMUClassInfo._objcABIFromObjectIdentifier]
//   - [IVMUClassInfo._parseIvarsAndLayouts]
//   - [IVMUClassInfo._processARRLayoutScanType]
//   - [IVMUClassInfo._replaceFieldWithFields]
//   - [IVMUClassInfo._replaceFieldRecursivelyAtOffsetWithField]
//   - [IVMUClassInfo._setBinaryPathSanitize]
//   - [IVMUClassInfo._setClassNameWithAddressTargetTask]
//   - [IVMUClassInfo._setDefaultScanType]
//   - [IVMUClassInfo._setDisplayName]
//   - [IVMUClassInfo._setFields]
//   - [IVMUClassInfo._setHasStorageIvar]
//   - [IVMUClassInfo._setInfoType]
//   - [IVMUClassInfo._setInstanceSize]
//   - [IVMUClassInfo._setIsCoreMediaFigObject]
//   - [IVMUClassInfo._setIsRootClass]
//   - [IVMUClassInfo._setIsStorageForSpecificOwnerClassInfo]
//   - [IVMUClassInfo._setIsa]
//   - [IVMUClassInfo._setSuperclassInfo]
//   - [IVMUClassInfo._setSuperclassOffset]
//   - [IVMUClassInfo._totalIvarCount]
//   - [IVMUClassInfo.BinaryName]
//   - [IVMUClassInfo.BinaryPath]
//   - [IVMUClassInfo.ClassName]
//   - [IVMUClassInfo.DefaultScanType]
//   - [IVMUClassInfo.DisplayName]
//   - [IVMUClassInfo.EncodeWithCoder]
//   - [IVMUClassInfo.EnumerateAllFieldsWithBlock]
//   - [IVMUClassInfo.EnumerateClassHierarchyWithBlock]
//   - [IVMUClassInfo.EnumerateScanningLocationsForSizeWithBlock]
//   - [IVMUClassInfo.EnumerateSublayoutsForSizeWithBlock]
//   - [IVMUClassInfo.EnumerateTypeFieldsWithBlock]
//   - [IVMUClassInfo.FieldAtOrBeforeOffset]
//   - [IVMUClassInfo.FirstFieldWithName]
//   - [IVMUClassInfo.FullIvarDescription]
//   - [IVMUClassInfo.GenericInfo]
//   - [IVMUClassInfo.HasCppConstructorOrDestructor]
//   - [IVMUClassInfo.HasSpecificLayout]
//   - [IVMUClassInfo.HasStorageIvar]
//   - [IVMUClassInfo.HasVariantLayout]
//   - [IVMUClassInfo.IdentifyObjCClassStructureBlocksWithScannerAddressIdentifierBlock]
//   - [IVMUClassInfo.InfoType]
//   - [IVMUClassInfo.InstanceSize]
//   - [IVMUClassInfo.InstanceSpecificInfoForObjectOfSizeWithScannerMemoryCache]
//   - [IVMUClassInfo.IsARR]
//   - [IVMUClassInfo.IsCoreMediaFigObject]
//   - [IVMUClassInfo.IsDerivedFromStackBacktrace]
//   - [IVMUClassInfo.SetIsDerivedFromStackBacktrace]
//   - [IVMUClassInfo.IsMetaClass]
//   - [IVMUClassInfo.IsNullClassInfo]
//   - [IVMUClassInfo.IsOSObject]
//   - [IVMUClassInfo.IsRealized]
//   - [IVMUClassInfo.IsRootClass]
//   - [IVMUClassInfo.IsStorageForSpecificOwnerClassInfo]
//   - [IVMUClassInfo.IsStorageForSwiftOrCPlusPlusCollectionClassInfo]
//   - [IVMUClassInfo.IvarCount]
//   - [IVMUClassInfo.IvarGapForClassHierarchy]
//   - [IVMUClassInfo.PointerSize]
//   - [IVMUClassInfo.RemoteIsa]
//   - [IVMUClassInfo.ScanDescriptionWithSize]
//   - [IVMUClassInfo.SerializeWithClassMapSimpleSerializerVersion]
//   - [IVMUClassInfo.ShortIvarDescription]
//   - [IVMUClassInfo.SuperclassInfo]
//   - [IVMUClassInfo.SuperclassOffset]
//   - [IVMUClassInfo.Type]
//   - [IVMUClassInfo.TypeName]
//   - [IVMUClassInfo.UsesSwiftRefcounting]
//   - [IVMUClassInfo.InitSwiftClassWithNameClassInfoTypeSize]
//   - [IVMUClassInfo.InitWithClassTypeInfoMapObjectIdentifier]
//   - [IVMUClassInfo.InitWithClassNameBinaryPathType]
//   - [IVMUClassInfo.InitWithClosureContextTypeInfoInfoMapSwiftFieldMetadataContext]
//   - [IVMUClassInfo.InitWithCoder]
//   - [IVMUClassInfo.InitWithRealizedClassTypeInfoMapObjectIdentifier]
//   - [IVMUClassInfo.InitWithSerializerClassMapVersionError]
type IVMUClassInfo interface {
	objectivec.IObject

	// Topic: Methods

	_addComplexActionWithEvaluator(action VoidHandler, evaluator VoidHandler)
	_addFields(fields objectivec.IObject)
	_addVariantActionWithEvaluator(action VoidHandler, evaluator VoidHandler)
	_adjustInstanceSize()
	_applyExtendedLayoutWithSize(layout string, size uint32)
	_copyWithInstanceSizeSuperclassOffsetAsVariantMutable(size uint32, offset uint32, variant bool, mutable bool) objectivec.IObject
	_demangleClassName()
	_determineBinaryPathUsingObjectIdentifierRemoteClassNameLoc(identifier objectivec.IObject, loc uint64)
	_determineIfCollectionClassStorage()
	_freeLocalIvarList()
	_identifyObjCClassStructureBlocksForIsaIsMetaclassWithScannerAddressIdentifierBlock(isa uint64, metaclass bool, scanner objectivec.IObject, block VoidHandler)
	_initWithClassTypeRealizedOnlyInfoMapObjectIdentifier(class uint64, type_ uint32, only bool, map_ objectivec.IObject, identifier objectivec.IObject) objectivec.IObject
	_ivarGapForClass() uint32
	_logDescriptionWithSuperclassesIndentationToLogger(superclasses bool, indentation int32, logger VoidHandler)
	_objcABIFromObjectIdentifier(identifier objectivec.IObject) uint32
	_parseIvarsAndLayouts()
	_processARRLayoutScanType(aRRLayout string, type_ uint32)
	_replaceFieldWithFields(field objectivec.IObject, fields objectivec.IObject)
	_replaceFieldRecursivelyAtOffsetWithField(recursively objectivec.IObject, offset uint32, field objectivec.IObject)
	_setBinaryPathSanitize(path objectivec.IObject, sanitize bool)
	_setClassNameWithAddressTargetTask(address uint64, task objectivec.IObject)
	_setDefaultScanType(type_ uint32)
	_setDisplayName(name objectivec.IObject)
	_setFields(fields objectivec.IObject)
	_setHasStorageIvar(ivar bool)
	_setInfoType(type_ uint32)
	_setInstanceSize(size uint32)
	_setIsCoreMediaFigObject(object bool)
	_setIsRootClass(class bool)
	_setIsStorageForSpecificOwnerClassInfo(info bool)
	_setIsa(isa uint64)
	_setSuperclassInfo(info objectivec.IObject)
	_setSuperclassOffset(offset uint32)
	_totalIvarCount() uint32
	BinaryName() string
	BinaryPath() string
	ClassName() string
	DefaultScanType() uint32
	DisplayName() string
	EncodeWithCoder(coder foundation.INSCoder)
	EnumerateAllFieldsWithBlock(block VoidHandler)
	EnumerateClassHierarchyWithBlock(block VoidHandler)
	EnumerateScanningLocationsForSizeWithBlock(size uint32, block VoidHandler)
	EnumerateSublayoutsForSizeWithBlock(size uint32, block VoidHandler)
	EnumerateTypeFieldsWithBlock(block VoidHandler)
	FieldAtOrBeforeOffset(offset uint32) objectivec.IObject
	FirstFieldWithName(name objectivec.IObject) objectivec.IObject
	FullIvarDescription() string
	GenericInfo() IVMUClassInfo
	HasCppConstructorOrDestructor() bool
	HasSpecificLayout() bool
	HasStorageIvar() bool
	HasVariantLayout() bool
	IdentifyObjCClassStructureBlocksWithScannerAddressIdentifierBlock(scanner objectivec.IObject, block VoidHandler)
	InfoType() uint32
	InstanceSize() uint32
	InstanceSpecificInfoForObjectOfSizeWithScannerMemoryCache(object uint64, size uint32, scanner objectivec.IObject, cache objectivec.IObject) objectivec.IObject
	IsARR() bool
	IsCoreMediaFigObject() bool
	IsDerivedFromStackBacktrace() bool
	SetIsDerivedFromStackBacktrace(value bool)
	IsMetaClass() bool
	IsNullClassInfo() bool
	IsOSObject() bool
	IsRealized() bool
	IsRootClass() bool
	IsStorageForSpecificOwnerClassInfo() bool
	IsStorageForSwiftOrCPlusPlusCollectionClassInfo() bool
	IvarCount() uint32
	IvarGapForClassHierarchy() uint32
	PointerSize() uint32
	RemoteIsa() uint64
	ScanDescriptionWithSize(size uint32) objectivec.IObject
	SerializeWithClassMapSimpleSerializerVersion(map_ objectivec.IObject, serializer objectivec.IObject, version uint32)
	ShortIvarDescription() string
	SuperclassInfo() IVMUClassInfo
	SuperclassOffset() uint32
	Type() objectivec.IObject
	TypeName() string
	UsesSwiftRefcounting() bool
	InitSwiftClassWithNameClassInfoTypeSize(name objectivec.IObject, type_ uint32, size uint64) VMUClassInfo
	InitWithClassTypeInfoMapObjectIdentifier(class uint64, type_ uint32, map_ objectivec.IObject, identifier objectivec.IObject) VMUClassInfo
	InitWithClassNameBinaryPathType(name objectivec.IObject, path objectivec.IObject, type_ uint32) VMUClassInfo
	InitWithClosureContextTypeInfoInfoMapSwiftFieldMetadataContext(context uint64, info SwiftTypeinfo, map_ objectivec.IObject, context2 *LibSwiftRemoteMirrorWrapper) VMUClassInfo
	InitWithCoder(coder foundation.INSCoder) VMUClassInfo
	InitWithRealizedClassTypeInfoMapObjectIdentifier(class uint64, type_ uint32, map_ objectivec.IObject, identifier objectivec.IObject) VMUClassInfo
	InitWithSerializerClassMapVersionError(serializer objectivec.IObject, map_ objectivec.IObject, version uint32) (VMUClassInfo, error)
}

// Init initializes the instance.
func (v VMUClassInfo) Init() VMUClassInfo {
	rv := objc.SendIfResponds[VMUClassInfo](v.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (v VMUClassInfo) Autorelease() VMUClassInfo {
	rv := objc.SendIfResponds[VMUClassInfo](v.ID, objc.Sel("autorelease"))
	return rv
}

// NewVMUClassInfo creates a new VMUClassInfo instance.
func NewVMUClassInfo() VMUClassInfo {
	class := getVMUClassInfoClass()
	rv := objc.SendIfResponds[VMUClassInfo](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewVMUClassInfoSwiftClassWithNameClassInfoTypeSize(name objectivec.IObject, type_ uint32, size uint64) VMUClassInfo {
	instance := getVMUClassInfoClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initSwiftClassWithName:classInfoType:size:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUClassInfo{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initSwiftClassWithName:classInfoType:size:"), name, type_, size)
	return VMUClassInfoFromID(rv)
}

func NewVMUClassInfoWithClassNameBinaryPathType(name objectivec.IObject, path objectivec.IObject, type_ uint32) VMUClassInfo {
	instance := getVMUClassInfoClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithClassName:binaryPath:type:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUClassInfo{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithClassName:binaryPath:type:"), name, path, type_)
	return VMUClassInfoFromID(rv)
}

func NewVMUClassInfoWithClassTypeInfoMapObjectIdentifier(class uint64, type_ uint32, map_ objectivec.IObject, identifier objectivec.IObject) VMUClassInfo {
	instance := getVMUClassInfoClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithClass:type:infoMap:objectIdentifier:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUClassInfo{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithClass:type:infoMap:objectIdentifier:"), class, type_, map_, identifier)
	return VMUClassInfoFromID(rv)
}

func NewVMUClassInfoWithClosureContextTypeInfoInfoMapSwiftFieldMetadataContext(context uint64, info SwiftTypeinfo, map_ objectivec.IObject, context2 *LibSwiftRemoteMirrorWrapper) VMUClassInfo {
	instance := getVMUClassInfoClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithClosureContext:typeInfo:infoMap:swiftFieldMetadataContext:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUClassInfo{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithClosureContext:typeInfo:infoMap:swiftFieldMetadataContext:"), context, info, map_, unsafe.Pointer(context2))
	return VMUClassInfoFromID(rv)
}

func NewVMUClassInfoWithCoder(coder objectivec.IObject) VMUClassInfo {
	instance := getVMUClassInfoClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUClassInfo{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return VMUClassInfoFromID(rv)
}

func NewVMUClassInfoWithRealizedClassTypeInfoMapObjectIdentifier(class uint64, type_ uint32, map_ objectivec.IObject, identifier objectivec.IObject) VMUClassInfo {
	instance := getVMUClassInfoClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithRealizedClass:type:infoMap:objectIdentifier:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUClassInfo{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithRealizedClass:type:infoMap:objectIdentifier:"), class, type_, map_, identifier)
	return VMUClassInfoFromID(rv)
}

func NewVMUClassInfoWithSerializerClassMapVersionError(serializer objectivec.IObject, map_ objectivec.IObject, version uint32) (VMUClassInfo, error) {
	var errorPtr objc.ID
	instance := getVMUClassInfoClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithSerializer:classMap:version:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUClassInfo{}, &objc.UnrecognizedSelectorError{Selector: "initWithSerializer:classMap:version:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithSerializer:classMap:version:error:"), serializer, map_, version, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return VMUClassInfo{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return VMUClassInfo{}, objc.ErrInitFailed
	}
	return VMUClassInfoFromID(rv), nil
}

func (v VMUClassInfo) _addComplexActionWithEvaluator(action VoidHandler, evaluator VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(action)
	defer _cleanup0()
	_block1, _cleanup1 := NewVoidBlock(evaluator)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_addComplexAction:withEvaluator:"), _block0, _block1)
}

// AddComplexActionWithEvaluator is an exported wrapper for the private method _addComplexActionWithEvaluator.
func (v VMUClassInfo) AddComplexActionWithEvaluator(action VoidHandler, evaluator VoidHandler) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_addComplexAction:withEvaluator:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_addComplexAction:withEvaluator:"}
		return err
	}
	v._addComplexActionWithEvaluator(action, evaluator)
	return nil
}

// CanAddComplexActionWithEvaluator reports whether the receiver responds to the private selector _addComplexAction:withEvaluator:.
func (v VMUClassInfo) CanAddComplexActionWithEvaluator() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_addComplexAction:withEvaluator:"))
}
func (v VMUClassInfo) _addFields(fields objectivec.IObject) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_addFields:"), fields)
}

// AddFields is an exported wrapper for the private method _addFields.
func (v VMUClassInfo) AddFields(fields objectivec.IObject) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_addFields:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_addFields:"}
		return err
	}
	v._addFields(fields)
	return nil
}

// CanAddFields reports whether the receiver responds to the private selector _addFields:.
func (v VMUClassInfo) CanAddFields() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_addFields:"))
}
func (v VMUClassInfo) _addVariantActionWithEvaluator(action VoidHandler, evaluator VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(action)
	defer _cleanup0()
	_block1, _cleanup1 := NewVoidBlock(evaluator)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_addVariantAction:withEvaluator:"), _block0, _block1)
}

// AddVariantActionWithEvaluator is an exported wrapper for the private method _addVariantActionWithEvaluator.
func (v VMUClassInfo) AddVariantActionWithEvaluator(action VoidHandler, evaluator VoidHandler) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_addVariantAction:withEvaluator:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_addVariantAction:withEvaluator:"}
		return err
	}
	v._addVariantActionWithEvaluator(action, evaluator)
	return nil
}

// CanAddVariantActionWithEvaluator reports whether the receiver responds to the private selector _addVariantAction:withEvaluator:.
func (v VMUClassInfo) CanAddVariantActionWithEvaluator() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_addVariantAction:withEvaluator:"))
}
func (v VMUClassInfo) _adjustInstanceSize() {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_adjustInstanceSize"))
}

// AdjustInstanceSize is an exported wrapper for the private method _adjustInstanceSize.
func (v VMUClassInfo) AdjustInstanceSize() error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_adjustInstanceSize")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_adjustInstanceSize"}
		return err
	}
	v._adjustInstanceSize()
	return nil
}

// CanAdjustInstanceSize reports whether the receiver responds to the private selector _adjustInstanceSize.
func (v VMUClassInfo) CanAdjustInstanceSize() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_adjustInstanceSize"))
}
func (v VMUClassInfo) _applyExtendedLayoutWithSize(layout string, size uint32) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_applyExtendedLayout:withSize:"), unsafe.Pointer(unsafe.StringData(layout+"\x00")), size)
}

// ApplyExtendedLayoutWithSize is an exported wrapper for the private method _applyExtendedLayoutWithSize.
func (v VMUClassInfo) ApplyExtendedLayoutWithSize(layout string, size uint32) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_applyExtendedLayout:withSize:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_applyExtendedLayout:withSize:"}
		return err
	}
	v._applyExtendedLayoutWithSize(layout, size)
	return nil
}

// CanApplyExtendedLayoutWithSize reports whether the receiver responds to the private selector _applyExtendedLayout:withSize:.
func (v VMUClassInfo) CanApplyExtendedLayoutWithSize() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_applyExtendedLayout:withSize:"))
}
func (v VMUClassInfo) _copyWithInstanceSizeSuperclassOffsetAsVariantMutable(size uint32, offset uint32, variant bool, mutable bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_copyWithInstanceSize:superclassOffset:asVariant:mutable:"), size, offset, variant, mutable)
	return objectivec.Object{ID: rv}
}

// CopyWithInstanceSizeSuperclassOffsetAsVariantMutable is an exported wrapper for the private method _copyWithInstanceSizeSuperclassOffsetAsVariantMutable.
func (v VMUClassInfo) CopyWithInstanceSizeSuperclassOffsetAsVariantMutable(size uint32, offset uint32, variant bool, mutable bool) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_copyWithInstanceSize:superclassOffset:asVariant:mutable:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_copyWithInstanceSize:superclassOffset:asVariant:mutable:"}
		return nil, err
	}
	return v._copyWithInstanceSizeSuperclassOffsetAsVariantMutable(size, offset, variant, mutable), nil
}

// CanCopyWithInstanceSizeSuperclassOffsetAsVariantMutable reports whether the receiver responds to the private selector _copyWithInstanceSize:superclassOffset:asVariant:mutable:.
func (v VMUClassInfo) CanCopyWithInstanceSizeSuperclassOffsetAsVariantMutable() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_copyWithInstanceSize:superclassOffset:asVariant:mutable:"))
}
func (v VMUClassInfo) _demangleClassName() {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_demangleClassName"))
}

// DemangleClassName is an exported wrapper for the private method _demangleClassName.
func (v VMUClassInfo) DemangleClassName() error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_demangleClassName")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_demangleClassName"}
		return err
	}
	v._demangleClassName()
	return nil
}

// CanDemangleClassName reports whether the receiver responds to the private selector _demangleClassName.
func (v VMUClassInfo) CanDemangleClassName() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_demangleClassName"))
}
func (v VMUClassInfo) _determineBinaryPathUsingObjectIdentifierRemoteClassNameLoc(identifier objectivec.IObject, loc uint64) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_determineBinaryPathUsingObjectIdentifier:remoteClassNameLoc:"), identifier, loc)
}

// DetermineBinaryPathUsingObjectIdentifierRemoteClassNameLoc is an exported wrapper for the private method _determineBinaryPathUsingObjectIdentifierRemoteClassNameLoc.
func (v VMUClassInfo) DetermineBinaryPathUsingObjectIdentifierRemoteClassNameLoc(identifier objectivec.IObject, loc uint64) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_determineBinaryPathUsingObjectIdentifier:remoteClassNameLoc:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_determineBinaryPathUsingObjectIdentifier:remoteClassNameLoc:"}
		return err
	}
	v._determineBinaryPathUsingObjectIdentifierRemoteClassNameLoc(identifier, loc)
	return nil
}

// CanDetermineBinaryPathUsingObjectIdentifierRemoteClassNameLoc reports whether the receiver responds to the private selector _determineBinaryPathUsingObjectIdentifier:remoteClassNameLoc:.
func (v VMUClassInfo) CanDetermineBinaryPathUsingObjectIdentifierRemoteClassNameLoc() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_determineBinaryPathUsingObjectIdentifier:remoteClassNameLoc:"))
}
func (v VMUClassInfo) _determineIfCollectionClassStorage() {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_determineIfCollectionClassStorage"))
}

// DetermineIfCollectionClassStorage is an exported wrapper for the private method _determineIfCollectionClassStorage.
func (v VMUClassInfo) DetermineIfCollectionClassStorage() error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_determineIfCollectionClassStorage")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_determineIfCollectionClassStorage"}
		return err
	}
	v._determineIfCollectionClassStorage()
	return nil
}

// CanDetermineIfCollectionClassStorage reports whether the receiver responds to the private selector _determineIfCollectionClassStorage.
func (v VMUClassInfo) CanDetermineIfCollectionClassStorage() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_determineIfCollectionClassStorage"))
}
func (v VMUClassInfo) _freeLocalIvarList() {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_freeLocalIvarList"))
}

// FreeLocalIvarList is an exported wrapper for the private method _freeLocalIvarList.
func (v VMUClassInfo) FreeLocalIvarList() error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_freeLocalIvarList")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_freeLocalIvarList"}
		return err
	}
	v._freeLocalIvarList()
	return nil
}

// CanFreeLocalIvarList reports whether the receiver responds to the private selector _freeLocalIvarList.
func (v VMUClassInfo) CanFreeLocalIvarList() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_freeLocalIvarList"))
}
func (v VMUClassInfo) _identifyObjCClassStructureBlocksForIsaIsMetaclassWithScannerAddressIdentifierBlock(isa uint64, metaclass bool, scanner objectivec.IObject, block VoidHandler) {
	_block3, _cleanup3 := NewVoidBlock(block)
	defer _cleanup3()
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_identifyObjCClassStructureBlocksForIsa:isMetaclass:withScanner:addressIdentifierBlock:"), isa, metaclass, scanner, _block3)
}

// IdentifyObjCClassStructureBlocksForIsaIsMetaclassWithScannerAddressIdentifierBlock is an exported wrapper for the private method _identifyObjCClassStructureBlocksForIsaIsMetaclassWithScannerAddressIdentifierBlock.
func (v VMUClassInfo) IdentifyObjCClassStructureBlocksForIsaIsMetaclassWithScannerAddressIdentifierBlock(isa uint64, metaclass bool, scanner objectivec.IObject, block VoidHandler) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_identifyObjCClassStructureBlocksForIsa:isMetaclass:withScanner:addressIdentifierBlock:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_identifyObjCClassStructureBlocksForIsa:isMetaclass:withScanner:addressIdentifierBlock:"}
		return err
	}
	v._identifyObjCClassStructureBlocksForIsaIsMetaclassWithScannerAddressIdentifierBlock(isa, metaclass, scanner, block)
	return nil
}

// CanIdentifyObjCClassStructureBlocksForIsaIsMetaclassWithScannerAddressIdentifierBlock reports whether the receiver responds to the private selector _identifyObjCClassStructureBlocksForIsa:isMetaclass:withScanner:addressIdentifierBlock:.
func (v VMUClassInfo) CanIdentifyObjCClassStructureBlocksForIsaIsMetaclassWithScannerAddressIdentifierBlock() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_identifyObjCClassStructureBlocksForIsa:isMetaclass:withScanner:addressIdentifierBlock:"))
}
func (v VMUClassInfo) _initWithClassTypeRealizedOnlyInfoMapObjectIdentifier(class uint64, type_ uint32, only bool, map_ objectivec.IObject, identifier objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_initWithClass:type:realizedOnly:infoMap:objectIdentifier:"), class, type_, only, map_, identifier)
	return objectivec.Object{ID: rv}
}

// InitWithClassTypeRealizedOnlyInfoMapObjectIdentifier is an exported wrapper for the private method _initWithClassTypeRealizedOnlyInfoMapObjectIdentifier.
func (v VMUClassInfo) InitWithClassTypeRealizedOnlyInfoMapObjectIdentifier(class uint64, type_ uint32, only bool, map_ objectivec.IObject, identifier objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_initWithClass:type:realizedOnly:infoMap:objectIdentifier:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_initWithClass:type:realizedOnly:infoMap:objectIdentifier:"}
		return nil, err
	}
	return v._initWithClassTypeRealizedOnlyInfoMapObjectIdentifier(class, type_, only, map_, identifier), nil
}

// CanInitWithClassTypeRealizedOnlyInfoMapObjectIdentifier reports whether the receiver responds to the private selector _initWithClass:type:realizedOnly:infoMap:objectIdentifier:.
func (v VMUClassInfo) CanInitWithClassTypeRealizedOnlyInfoMapObjectIdentifier() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_initWithClass:type:realizedOnly:infoMap:objectIdentifier:"))
}
func (v VMUClassInfo) _ivarGapForClass() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("_ivarGapForClass"))
	return rv
}

// IvarGapForClass is an exported wrapper for the private method _ivarGapForClass.
func (v VMUClassInfo) IvarGapForClass() (uint32, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_ivarGapForClass")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_ivarGapForClass"}
		return 0, err
	}
	return v._ivarGapForClass(), nil
}

// CanIvarGapForClass reports whether the receiver responds to the private selector _ivarGapForClass.
func (v VMUClassInfo) CanIvarGapForClass() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_ivarGapForClass"))
}
func (v VMUClassInfo) _logDescriptionWithSuperclassesIndentationToLogger(superclasses bool, indentation int32, logger VoidHandler) {
	_block2, _cleanup2 := NewVoidBlock(logger)
	defer _cleanup2()
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_logDescriptionWithSuperclasses:indentation:toLogger:"), superclasses, indentation, _block2)
}

// LogDescriptionWithSuperclassesIndentationToLogger is an exported wrapper for the private method _logDescriptionWithSuperclassesIndentationToLogger.
func (v VMUClassInfo) LogDescriptionWithSuperclassesIndentationToLogger(superclasses bool, indentation int32, logger VoidHandler) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_logDescriptionWithSuperclasses:indentation:toLogger:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_logDescriptionWithSuperclasses:indentation:toLogger:"}
		return err
	}
	v._logDescriptionWithSuperclassesIndentationToLogger(superclasses, indentation, logger)
	return nil
}

// CanLogDescriptionWithSuperclassesIndentationToLogger reports whether the receiver responds to the private selector _logDescriptionWithSuperclasses:indentation:toLogger:.
func (v VMUClassInfo) CanLogDescriptionWithSuperclassesIndentationToLogger() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_logDescriptionWithSuperclasses:indentation:toLogger:"))
}
func (v VMUClassInfo) _objcABIFromObjectIdentifier(identifier objectivec.IObject) uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("_objcABIFromObjectIdentifier:"), identifier)
	return rv
}

// ObjcABIFromObjectIdentifier is an exported wrapper for the private method _objcABIFromObjectIdentifier.
func (v VMUClassInfo) ObjcABIFromObjectIdentifier(identifier objectivec.IObject) (uint32, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_objcABIFromObjectIdentifier:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_objcABIFromObjectIdentifier:"}
		return 0, err
	}
	return v._objcABIFromObjectIdentifier(identifier), nil
}

// CanObjcABIFromObjectIdentifier reports whether the receiver responds to the private selector _objcABIFromObjectIdentifier:.
func (v VMUClassInfo) CanObjcABIFromObjectIdentifier() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_objcABIFromObjectIdentifier:"))
}
func (v VMUClassInfo) _parseIvarsAndLayouts() {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_parseIvarsAndLayouts"))
}

// ParseIvarsAndLayouts is an exported wrapper for the private method _parseIvarsAndLayouts.
func (v VMUClassInfo) ParseIvarsAndLayouts() error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_parseIvarsAndLayouts")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_parseIvarsAndLayouts"}
		return err
	}
	v._parseIvarsAndLayouts()
	return nil
}

// CanParseIvarsAndLayouts reports whether the receiver responds to the private selector _parseIvarsAndLayouts.
func (v VMUClassInfo) CanParseIvarsAndLayouts() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_parseIvarsAndLayouts"))
}
func (v VMUClassInfo) _processARRLayoutScanType(aRRLayout string, type_ uint32) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_processARRLayout:scanType:"), unsafe.Pointer(unsafe.StringData(aRRLayout+"\x00")), type_)
}

// ProcessARRLayoutScanType is an exported wrapper for the private method _processARRLayoutScanType.
func (v VMUClassInfo) ProcessARRLayoutScanType(aRRLayout string, type_ uint32) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_processARRLayout:scanType:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_processARRLayout:scanType:"}
		return err
	}
	v._processARRLayoutScanType(aRRLayout, type_)
	return nil
}

// CanProcessARRLayoutScanType reports whether the receiver responds to the private selector _processARRLayout:scanType:.
func (v VMUClassInfo) CanProcessARRLayoutScanType() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_processARRLayout:scanType:"))
}
func (v VMUClassInfo) _replaceFieldWithFields(field objectivec.IObject, fields objectivec.IObject) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_replaceField:withFields:"), field, fields)
}

// ReplaceFieldWithFields is an exported wrapper for the private method _replaceFieldWithFields.
func (v VMUClassInfo) ReplaceFieldWithFields(field objectivec.IObject, fields objectivec.IObject) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_replaceField:withFields:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_replaceField:withFields:"}
		return err
	}
	v._replaceFieldWithFields(field, fields)
	return nil
}

// CanReplaceFieldWithFields reports whether the receiver responds to the private selector _replaceField:withFields:.
func (v VMUClassInfo) CanReplaceFieldWithFields() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_replaceField:withFields:"))
}
func (v VMUClassInfo) _replaceFieldRecursivelyAtOffsetWithField(recursively objectivec.IObject, offset uint32, field objectivec.IObject) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_replaceFieldRecursively:atOffset:withField:"), recursively, offset, field)
}

// ReplaceFieldRecursivelyAtOffsetWithField is an exported wrapper for the private method _replaceFieldRecursivelyAtOffsetWithField.
func (v VMUClassInfo) ReplaceFieldRecursivelyAtOffsetWithField(recursively objectivec.IObject, offset uint32, field objectivec.IObject) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_replaceFieldRecursively:atOffset:withField:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_replaceFieldRecursively:atOffset:withField:"}
		return err
	}
	v._replaceFieldRecursivelyAtOffsetWithField(recursively, offset, field)
	return nil
}

// CanReplaceFieldRecursivelyAtOffsetWithField reports whether the receiver responds to the private selector _replaceFieldRecursively:atOffset:withField:.
func (v VMUClassInfo) CanReplaceFieldRecursivelyAtOffsetWithField() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_replaceFieldRecursively:atOffset:withField:"))
}
func (v VMUClassInfo) _setBinaryPathSanitize(path objectivec.IObject, sanitize bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setBinaryPath:sanitize:"), path, sanitize)
}

// SetBinaryPathSanitize is an exported wrapper for the private method _setBinaryPathSanitize.
func (v VMUClassInfo) SetBinaryPathSanitize(path objectivec.IObject, sanitize bool) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_setBinaryPath:sanitize:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_setBinaryPath:sanitize:"}
		return err
	}
	v._setBinaryPathSanitize(path, sanitize)
	return nil
}

// CanSetBinaryPathSanitize reports whether the receiver responds to the private selector _setBinaryPath:sanitize:.
func (v VMUClassInfo) CanSetBinaryPathSanitize() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_setBinaryPath:sanitize:"))
}
func (v VMUClassInfo) _setClassNameWithAddressTargetTask(address uint64, task objectivec.IObject) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setClassNameWithAddress:targetTask:"), address, task)
}

// SetClassNameWithAddressTargetTask is an exported wrapper for the private method _setClassNameWithAddressTargetTask.
func (v VMUClassInfo) SetClassNameWithAddressTargetTask(address uint64, task objectivec.IObject) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_setClassNameWithAddress:targetTask:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_setClassNameWithAddress:targetTask:"}
		return err
	}
	v._setClassNameWithAddressTargetTask(address, task)
	return nil
}

// CanSetClassNameWithAddressTargetTask reports whether the receiver responds to the private selector _setClassNameWithAddress:targetTask:.
func (v VMUClassInfo) CanSetClassNameWithAddressTargetTask() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_setClassNameWithAddress:targetTask:"))
}
func (v VMUClassInfo) _setDefaultScanType(type_ uint32) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setDefaultScanType:"), type_)
}
func (v VMUClassInfo) _setDisplayName(name objectivec.IObject) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setDisplayName:"), name)
}
func (v VMUClassInfo) _setFields(fields objectivec.IObject) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setFields:"), fields)
}

// SetFields is an exported wrapper for the private method _setFields.
func (v VMUClassInfo) SetFields(fields objectivec.IObject) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_setFields:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_setFields:"}
		return err
	}
	v._setFields(fields)
	return nil
}

// CanSetFields reports whether the receiver responds to the private selector _setFields:.
func (v VMUClassInfo) CanSetFields() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_setFields:"))
}
func (v VMUClassInfo) _setHasStorageIvar(ivar bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setHasStorageIvar:"), ivar)
}
func (v VMUClassInfo) _setInfoType(type_ uint32) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setInfoType:"), type_)
}
func (v VMUClassInfo) _setInstanceSize(size uint32) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setInstanceSize:"), size)
}
func (v VMUClassInfo) _setIsCoreMediaFigObject(object bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setIsCoreMediaFigObject:"), object)
}
func (v VMUClassInfo) _setIsRootClass(class bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setIsRootClass:"), class)
}
func (v VMUClassInfo) _setIsStorageForSpecificOwnerClassInfo(info bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setIsStorageForSpecificOwnerClassInfo:"), info)
}
func (v VMUClassInfo) _setIsa(isa uint64) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setIsa:"), isa)
}

// SetIsa is an exported wrapper for the private method _setIsa.
func (v VMUClassInfo) SetIsa(isa uint64) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_setIsa:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_setIsa:"}
		return err
	}
	v._setIsa(isa)
	return nil
}

// CanSetIsa reports whether the receiver responds to the private selector _setIsa:.
func (v VMUClassInfo) CanSetIsa() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_setIsa:"))
}
func (v VMUClassInfo) _setSuperclassInfo(info objectivec.IObject) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setSuperclassInfo:"), info)
}
func (v VMUClassInfo) _setSuperclassOffset(offset uint32) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setSuperclassOffset:"), offset)
}
func (v VMUClassInfo) _totalIvarCount() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("_totalIvarCount"))
	return rv
}

// TotalIvarCount is an exported wrapper for the private method _totalIvarCount.
func (v VMUClassInfo) TotalIvarCount() (uint32, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_totalIvarCount")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_totalIvarCount"}
		return 0, err
	}
	return v._totalIvarCount(), nil
}

// CanTotalIvarCount reports whether the receiver responds to the private selector _totalIvarCount.
func (v VMUClassInfo) CanTotalIvarCount() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_totalIvarCount"))
}
func (v VMUClassInfo) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (v VMUClassInfo) EnumerateAllFieldsWithBlock(block VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(block)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("enumerateAllFieldsWithBlock:"), _block0)
}
func (v VMUClassInfo) EnumerateClassHierarchyWithBlock(block VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(block)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("enumerateClassHierarchyWithBlock:"), _block0)
}
func (v VMUClassInfo) EnumerateScanningLocationsForSizeWithBlock(size uint32, block VoidHandler) {
	_block1, _cleanup1 := NewVoidBlock(block)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("enumerateScanningLocationsForSize:withBlock:"), size, _block1)
}
func (v VMUClassInfo) EnumerateSublayoutsForSizeWithBlock(size uint32, block VoidHandler) {
	_block1, _cleanup1 := NewVoidBlock(block)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("enumerateSublayoutsForSize:withBlock:"), size, _block1)
}
func (v VMUClassInfo) EnumerateTypeFieldsWithBlock(block VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(block)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("enumerateTypeFieldsWithBlock:"), _block0)
}
func (v VMUClassInfo) FieldAtOrBeforeOffset(offset uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("fieldAtOrBeforeOffset:"), offset)
	return objectivec.Object{ID: rv}
}
func (v VMUClassInfo) FirstFieldWithName(name objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("firstFieldWithName:"), name)
	return objectivec.Object{ID: rv}
}
func (v VMUClassInfo) IdentifyObjCClassStructureBlocksWithScannerAddressIdentifierBlock(scanner objectivec.IObject, block VoidHandler) {
	_block1, _cleanup1 := NewVoidBlock(block)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("identifyObjCClassStructureBlocksWithScanner:addressIdentifierBlock:"), scanner, _block1)
}
func (v VMUClassInfo) InstanceSpecificInfoForObjectOfSizeWithScannerMemoryCache(object uint64, size uint32, scanner objectivec.IObject, cache objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("instanceSpecificInfoForObject:ofSize:withScanner:memoryCache:"), object, size, scanner, cache)
	return objectivec.Object{ID: rv}
}
func (v VMUClassInfo) IsNullClassInfo() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("isNullClassInfo"))
	return rv
}
func (v VMUClassInfo) IsOSObject() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("isOSObject"))
	return rv
}
func (v VMUClassInfo) ScanDescriptionWithSize(size uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("scanDescriptionWithSize:"), size)
	return objectivec.Object{ID: rv}
}
func (v VMUClassInfo) SerializeWithClassMapSimpleSerializerVersion(map_ objectivec.IObject, serializer objectivec.IObject, version uint32) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("serializeWithClassMap:simpleSerializer:version:"), map_, serializer, version)
}
func (v VMUClassInfo) Type() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("type"))
	return objectivec.Object{ID: rv}
}
func (v VMUClassInfo) InitSwiftClassWithNameClassInfoTypeSize(name objectivec.IObject, type_ uint32, size uint64) VMUClassInfo {
	rv := objc.SendIfResponds[VMUClassInfo](v.ID, objc.Sel("initSwiftClassWithName:classInfoType:size:"), name, type_, size)
	return rv
}
func (v VMUClassInfo) InitWithClassTypeInfoMapObjectIdentifier(class uint64, type_ uint32, map_ objectivec.IObject, identifier objectivec.IObject) VMUClassInfo {
	rv := objc.SendIfResponds[VMUClassInfo](v.ID, objc.Sel("initWithClass:type:infoMap:objectIdentifier:"), class, type_, map_, identifier)
	return rv
}
func (v VMUClassInfo) InitWithClassNameBinaryPathType(name objectivec.IObject, path objectivec.IObject, type_ uint32) VMUClassInfo {
	rv := objc.SendIfResponds[VMUClassInfo](v.ID, objc.Sel("initWithClassName:binaryPath:type:"), name, path, type_)
	return rv
}
func (v VMUClassInfo) InitWithClosureContextTypeInfoInfoMapSwiftFieldMetadataContext(context uint64, info SwiftTypeinfo, map_ objectivec.IObject, context2 *LibSwiftRemoteMirrorWrapper) VMUClassInfo {
	rv := objc.SendIfResponds[VMUClassInfo](v.ID, objc.Sel("initWithClosureContext:typeInfo:infoMap:swiftFieldMetadataContext:"), context, info, map_, unsafe.Pointer(context2))
	return rv
}
func (v VMUClassInfo) InitWithCoder(coder foundation.INSCoder) VMUClassInfo {
	rv := objc.SendIfResponds[VMUClassInfo](v.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}
func (v VMUClassInfo) InitWithRealizedClassTypeInfoMapObjectIdentifier(class uint64, type_ uint32, map_ objectivec.IObject, identifier objectivec.IObject) VMUClassInfo {
	rv := objc.SendIfResponds[VMUClassInfo](v.ID, objc.Sel("initWithRealizedClass:type:infoMap:objectIdentifier:"), class, type_, map_, identifier)
	return rv
}
func (v VMUClassInfo) InitWithSerializerClassMapVersionError(serializer objectivec.IObject, map_ objectivec.IObject, version uint32) (VMUClassInfo, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("initWithSerializer:classMap:version:error:"), serializer, map_, version, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return VMUClassInfo{}, foundation.NSErrorFrom(errorPtr)
	}
	return VMUClassInfoFromID(rv), nil

}

func (_VMUClassInfoClass VMUClassInfoClass) _genericBlockByrefInfo() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_VMUClassInfoClass.class), objc.Sel("_genericBlockByrefInfo"))
	return objectivec.Object{ID: rv}
}

// GenericBlockByrefInfo is an exported wrapper for the private method _genericBlockByrefInfo.
func (_VMUClassInfoClass VMUClassInfoClass) GenericBlockByrefInfo() (objectivec.IObject, error) {
	if !objc.RespondsToSelector(objc.ID(_VMUClassInfoClass.class), objc.Sel("_genericBlockByrefInfo")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_genericBlockByrefInfo"}
		return nil, err
	}
	return _VMUClassInfoClass._genericBlockByrefInfo(), nil
}

// CanGenericBlockByrefInfo reports whether the receiver responds to the private selector _genericBlockByrefInfo.
func (_VMUClassInfoClass VMUClassInfoClass) CanGenericBlockByrefInfo() bool {
	return objc.RespondsToSelector(objc.ID(_VMUClassInfoClass.class), objc.Sel("_genericBlockByrefInfo"))
}
func (_VMUClassInfoClass VMUClassInfoClass) ClassInfoWithClassNameBinaryPathType(name objectivec.IObject, path objectivec.IObject, type_ uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_VMUClassInfoClass.class), objc.Sel("classInfoWithClassName:binaryPath:type:"), name, path, type_)
	return objectivec.Object{ID: rv}
}
func (_VMUClassInfoClass VMUClassInfoClass) DescriptionForTypeEncodingIvarName(encoding string, name string) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_VMUClassInfoClass.class), objc.Sel("descriptionForTypeEncoding:ivarName:"), unsafe.Pointer(unsafe.StringData(encoding+"\x00")), unsafe.Pointer(unsafe.StringData(name+"\x00")))
	return objectivec.Object{ID: rv}
}
func (_VMUClassInfoClass VMUClassInfoClass) NullClassInfo() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_VMUClassInfoClass.class), objc.Sel("nullClassInfo"))
	return objectivec.Object{ID: rv}
}
func (_VMUClassInfoClass VMUClassInfoClass) SizeofClassStructure() uint64 {
	rv := objc.SendIfResponds[uint64](objc.ID(_VMUClassInfoClass.class), objc.Sel("sizeofClassStructure"))
	return rv
}

func (v VMUClassInfo) BinaryName() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("binaryName"))
	return foundation.NSStringFromID(rv).String()
}
func (v VMUClassInfo) BinaryPath() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("binaryPath"))
	return foundation.NSStringFromID(rv).String()
}
func (v VMUClassInfo) ClassName() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("className"))
	return foundation.NSStringFromID(rv).String()
}
func (v VMUClassInfo) DefaultScanType() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("defaultScanType"))
	return rv
}
func (v VMUClassInfo) DisplayName() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("displayName"))
	return foundation.NSStringFromID(rv).String()
}
func (v VMUClassInfo) FullIvarDescription() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("fullIvarDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (v VMUClassInfo) GenericInfo() IVMUClassInfo {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("genericInfo"))
	return VMUClassInfoFromID(objc.ID(rv))
}
func (v VMUClassInfo) HasCppConstructorOrDestructor() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("hasCppConstructorOrDestructor"))
	return rv
}
func (v VMUClassInfo) HasSpecificLayout() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("hasSpecificLayout"))
	return rv
}
func (v VMUClassInfo) HasStorageIvar() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("hasStorageIvar"))
	return rv
}
func (v VMUClassInfo) HasVariantLayout() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("hasVariantLayout"))
	return rv
}
func (v VMUClassInfo) InfoType() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("infoType"))
	return rv
}
func (v VMUClassInfo) InstanceSize() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("instanceSize"))
	return rv
}
func (v VMUClassInfo) IsARR() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("isARR"))
	return rv
}
func (v VMUClassInfo) IsCoreMediaFigObject() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("isCoreMediaFigObject"))
	return rv
}
func (v VMUClassInfo) IsDerivedFromStackBacktrace() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("isDerivedFromStackBacktrace"))
	return rv
}
func (v VMUClassInfo) SetIsDerivedFromStackBacktrace(value bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setIsDerivedFromStackBacktrace:"), value)
}
func (v VMUClassInfo) IsMetaClass() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("isMetaClass"))
	return rv
}
func (v VMUClassInfo) IsRealized() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("isRealized"))
	return rv
}
func (v VMUClassInfo) IsRootClass() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("isRootClass"))
	return rv
}
func (v VMUClassInfo) IsStorageForSpecificOwnerClassInfo() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("isStorageForSpecificOwnerClassInfo"))
	return rv
}
func (v VMUClassInfo) IsStorageForSwiftOrCPlusPlusCollectionClassInfo() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("isStorageForSwiftOrCPlusPlusCollectionClassInfo"))
	return rv
}
func (v VMUClassInfo) IvarCount() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("ivarCount"))
	return rv
}
func (v VMUClassInfo) IvarGapForClassHierarchy() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("ivarGapForClassHierarchy"))
	return rv
}
func (v VMUClassInfo) PointerSize() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("pointerSize"))
	return rv
}
func (v VMUClassInfo) RemoteIsa() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("remoteIsa"))
	return rv
}
func (v VMUClassInfo) ShortIvarDescription() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("shortIvarDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (v VMUClassInfo) SuperclassInfo() IVMUClassInfo {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("superclassInfo"))
	return VMUClassInfoFromID(objc.ID(rv))
}
func (v VMUClassInfo) SuperclassOffset() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("superclassOffset"))
	return rv
}
func (v VMUClassInfo) TypeName() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("typeName"))
	return foundation.NSStringFromID(rv).String()
}
func (v VMUClassInfo) UsesSwiftRefcounting() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("usesSwiftRefcounting"))
	return rv
}

// _addComplexActionWithEvaluatorSync is a synchronous wrapper around [VMUClassInfo._addComplexActionWithEvaluator].
// It blocks until the completion handler fires or the context is cancelled.
func (v VMUClassInfo) _addComplexActionWithEvaluatorSync(ctx context.Context, action VoidHandler) error {
	done := objcresult.New(func(*struct{}) {})
	v._addComplexActionWithEvaluator(action, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// _addVariantActionWithEvaluatorSync is a synchronous wrapper around [VMUClassInfo._addVariantActionWithEvaluator].
// It blocks until the completion handler fires or the context is cancelled.
func (v VMUClassInfo) _addVariantActionWithEvaluatorSync(ctx context.Context, action VoidHandler) error {
	done := objcresult.New(func(*struct{}) {})
	v._addVariantActionWithEvaluator(action, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// _identifyObjCClassStructureBlocksForIsaIsMetaclassWithScannerAddressIdentifierBlockSync is a synchronous wrapper around [VMUClassInfo._identifyObjCClassStructureBlocksForIsaIsMetaclassWithScannerAddressIdentifierBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (v VMUClassInfo) _identifyObjCClassStructureBlocksForIsaIsMetaclassWithScannerAddressIdentifierBlockSync(ctx context.Context, isa uint64, metaclass bool, scanner objectivec.IObject) error {
	done := objcresult.New(func(*struct{}) {})
	v._identifyObjCClassStructureBlocksForIsaIsMetaclassWithScannerAddressIdentifierBlock(isa, metaclass, scanner, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// _logDescriptionWithSuperclassesIndentationToLoggerSync is a synchronous wrapper around [VMUClassInfo._logDescriptionWithSuperclassesIndentationToLogger].
// It blocks until the completion handler fires or the context is cancelled.
func (v VMUClassInfo) _logDescriptionWithSuperclassesIndentationToLoggerSync(ctx context.Context, superclasses bool, indentation int32) error {
	done := objcresult.New(func(*struct{}) {})
	v._logDescriptionWithSuperclassesIndentationToLogger(superclasses, indentation, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// EnumerateAllFieldsWithBlockSync is a synchronous wrapper around [VMUClassInfo.EnumerateAllFieldsWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (v VMUClassInfo) EnumerateAllFieldsWithBlockSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	v.EnumerateAllFieldsWithBlock(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// EnumerateClassHierarchyWithBlockSync is a synchronous wrapper around [VMUClassInfo.EnumerateClassHierarchyWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (v VMUClassInfo) EnumerateClassHierarchyWithBlockSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	v.EnumerateClassHierarchyWithBlock(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// EnumerateScanningLocationsForSizeWithBlockSync is a synchronous wrapper around [VMUClassInfo.EnumerateScanningLocationsForSizeWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (v VMUClassInfo) EnumerateScanningLocationsForSizeWithBlockSync(ctx context.Context, size uint32) error {
	done := objcresult.New(func(*struct{}) {})
	v.EnumerateScanningLocationsForSizeWithBlock(size, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// EnumerateSublayoutsForSizeWithBlockSync is a synchronous wrapper around [VMUClassInfo.EnumerateSublayoutsForSizeWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (v VMUClassInfo) EnumerateSublayoutsForSizeWithBlockSync(ctx context.Context, size uint32) error {
	done := objcresult.New(func(*struct{}) {})
	v.EnumerateSublayoutsForSizeWithBlock(size, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// EnumerateTypeFieldsWithBlockSync is a synchronous wrapper around [VMUClassInfo.EnumerateTypeFieldsWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (v VMUClassInfo) EnumerateTypeFieldsWithBlockSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	v.EnumerateTypeFieldsWithBlock(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// IdentifyObjCClassStructureBlocksWithScannerAddressIdentifierBlockSync is a synchronous wrapper around [VMUClassInfo.IdentifyObjCClassStructureBlocksWithScannerAddressIdentifierBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (v VMUClassInfo) IdentifyObjCClassStructureBlocksWithScannerAddressIdentifierBlockSync(ctx context.Context, scanner objectivec.IObject) error {
	done := objcresult.New(func(*struct{}) {})
	v.IdentifyObjCClassStructureBlocksWithScannerAddressIdentifierBlock(scanner, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}
