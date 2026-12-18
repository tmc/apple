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

// The class instance for the [DvtVMUClassInfo] class.
var (
	_DvtVMUClassInfoClass     DvtVMUClassInfoClass
	_DvtVMUClassInfoClassOnce sync.Once
)

func getDvtVMUClassInfoClass() DvtVMUClassInfoClass {
	_DvtVMUClassInfoClassOnce.Do(func() {
		_DvtVMUClassInfoClass = DvtVMUClassInfoClass{class: objc.GetClass("DVT_VMUClassInfo")}
	})
	return _DvtVMUClassInfoClass
}

// GetDvtVMUClassInfoClass returns the class object for DVT_VMUClassInfo.
func GetDvtVMUClassInfoClass() DvtVMUClassInfoClass {
	return getDvtVMUClassInfoClass()
}

type DvtVMUClassInfoClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DvtVMUClassInfoClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DvtVMUClassInfoClass) Alloc() DvtVMUClassInfo {
	rv := objc.SendIfResponds[DvtVMUClassInfo](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DvtVMUClassInfo._addComplexActionWithEvaluator]
//   - [DvtVMUClassInfo._addFields]
//   - [DvtVMUClassInfo._addVariantActionWithEvaluator]
//   - [DvtVMUClassInfo._adjustInstanceSize]
//   - [DvtVMUClassInfo._applyExtendedLayoutWithSize]
//   - [DvtVMUClassInfo._copyWithInstanceSizeSuperclassOffsetAsVariantMutable]
//   - [DvtVMUClassInfo._demangleClassName]
//   - [DvtVMUClassInfo._determineBinaryPathUsingObjectIdentifierRemoteClassNameLoc]
//   - [DvtVMUClassInfo._determineIfCollectionClassStorage]
//   - [DvtVMUClassInfo._freeLocalIvarList]
//   - [DvtVMUClassInfo._identifyObjCClassStructureBlocksForIsaIsMetaclassWithScannerAddressIdentifierBlock]
//   - [DvtVMUClassInfo._initWithClassTypeRealizedOnlyInfoMapObjectIdentifier]
//   - [DvtVMUClassInfo._ivarGapForClass]
//   - [DvtVMUClassInfo._logDescriptionWithSuperclassesIndentationToLogger]
//   - [DvtVMUClassInfo._objcABIFromObjectIdentifier]
//   - [DvtVMUClassInfo._parseIvarsAndLayouts]
//   - [DvtVMUClassInfo._processARRLayoutScanType]
//   - [DvtVMUClassInfo._replaceFieldWithFields]
//   - [DvtVMUClassInfo._replaceFieldRecursivelyAtOffsetWithField]
//   - [DvtVMUClassInfo._setBinaryPathSanitize]
//   - [DvtVMUClassInfo._setClassNameWithAddressTargetTask]
//   - [DvtVMUClassInfo._setDefaultScanType]
//   - [DvtVMUClassInfo._setDisplayName]
//   - [DvtVMUClassInfo._setFields]
//   - [DvtVMUClassInfo._setHasStorageIvar]
//   - [DvtVMUClassInfo._setInfoType]
//   - [DvtVMUClassInfo._setInstanceSize]
//   - [DvtVMUClassInfo._setIsCoreMediaFigObject]
//   - [DvtVMUClassInfo._setIsRootClass]
//   - [DvtVMUClassInfo._setIsStorageForSpecificOwnerClassInfo]
//   - [DvtVMUClassInfo._setIsa]
//   - [DvtVMUClassInfo._setSuperclassInfo]
//   - [DvtVMUClassInfo._setSuperclassOffset]
//   - [DvtVMUClassInfo._totalIvarCount]
//   - [DvtVMUClassInfo.BinaryName]
//   - [DvtVMUClassInfo.BinaryPath]
//   - [DvtVMUClassInfo.ClassName]
//   - [DvtVMUClassInfo.DefaultScanType]
//   - [DvtVMUClassInfo.DisplayName]
//   - [DvtVMUClassInfo.EncodeWithCoder]
//   - [DvtVMUClassInfo.EnumerateAllFieldsWithBlock]
//   - [DvtVMUClassInfo.EnumerateClassHierarchyWithBlock]
//   - [DvtVMUClassInfo.EnumerateScanningLocationsForSizeWithBlock]
//   - [DvtVMUClassInfo.EnumerateSublayoutsForSizeWithBlock]
//   - [DvtVMUClassInfo.EnumerateTypeFieldsWithBlock]
//   - [DvtVMUClassInfo.FieldAtOrBeforeOffset]
//   - [DvtVMUClassInfo.FirstFieldWithName]
//   - [DvtVMUClassInfo.FullIvarDescription]
//   - [DvtVMUClassInfo.GenericInfo]
//   - [DvtVMUClassInfo.HasCppConstructorOrDestructor]
//   - [DvtVMUClassInfo.HasSpecificLayout]
//   - [DvtVMUClassInfo.HasStorageIvar]
//   - [DvtVMUClassInfo.HasVariantLayout]
//   - [DvtVMUClassInfo.IdentifyObjCClassStructureBlocksWithScannerAddressIdentifierBlock]
//   - [DvtVMUClassInfo.InfoType]
//   - [DvtVMUClassInfo.InstanceSize]
//   - [DvtVMUClassInfo.InstanceSpecificInfoForObjectOfSizeWithScannerMemoryCache]
//   - [DvtVMUClassInfo.IsARR]
//   - [DvtVMUClassInfo.IsCoreMediaFigObject]
//   - [DvtVMUClassInfo.IsDerivedFromStackBacktrace]
//   - [DvtVMUClassInfo.SetIsDerivedFromStackBacktrace]
//   - [DvtVMUClassInfo.IsMetaClass]
//   - [DvtVMUClassInfo.IsNullClassInfo]
//   - [DvtVMUClassInfo.IsOSObject]
//   - [DvtVMUClassInfo.IsRealized]
//   - [DvtVMUClassInfo.IsRootClass]
//   - [DvtVMUClassInfo.IsStorageForSpecificOwnerClassInfo]
//   - [DvtVMUClassInfo.IsStorageForSwiftOrCPlusPlusCollectionClassInfo]
//   - [DvtVMUClassInfo.IvarCount]
//   - [DvtVMUClassInfo.IvarGapForClassHierarchy]
//   - [DvtVMUClassInfo.PointerSize]
//   - [DvtVMUClassInfo.RemoteIsa]
//   - [DvtVMUClassInfo.ScanDescriptionWithSize]
//   - [DvtVMUClassInfo.SerializeWithClassMapSimpleSerializerVersion]
//   - [DvtVMUClassInfo.ShortIvarDescription]
//   - [DvtVMUClassInfo.SuperclassInfo]
//   - [DvtVMUClassInfo.SuperclassOffset]
//   - [DvtVMUClassInfo.Type]
//   - [DvtVMUClassInfo.TypeName]
//   - [DvtVMUClassInfo.UsesSwiftRefcounting]
//   - [DvtVMUClassInfo.InitSwiftClassWithNameClassInfoTypeSize]
//   - [DvtVMUClassInfo.InitWithClassTypeInfoMapObjectIdentifier]
//   - [DvtVMUClassInfo.InitWithClassNameBinaryPathType]
//   - [DvtVMUClassInfo.InitWithClosureContextTypeInfoInfoMapSwiftFieldMetadataContext]
//   - [DvtVMUClassInfo.InitWithCoder]
//   - [DvtVMUClassInfo.InitWithRealizedClassTypeInfoMapObjectIdentifier]
//   - [DvtVMUClassInfo.InitWithSerializerClassMapVersionError]
type DvtVMUClassInfo struct {
	objectivec.Object
}

// DvtVMUClassInfoFromID constructs a [DvtVMUClassInfo] from an objc.ID.
func DvtVMUClassInfoFromID(id objc.ID) DvtVMUClassInfo {
	return DvtVMUClassInfo{objectivec.Object{ID: id}}
}

// DVT_VMUClassInfoFromID is an alias for [DvtVMUClassInfoFromID] for cross-framework compatibility.
func DVT_VMUClassInfoFromID(id objc.ID) DvtVMUClassInfo { return DvtVMUClassInfoFromID(id) }

// Ensure DvtVMUClassInfo implements IDvtVMUClassInfo.
var _ IDvtVMUClassInfo = DvtVMUClassInfo{}

// An interface definition for the [DvtVMUClassInfo] class.
//
// # Methods
//
//   - [IDvtVMUClassInfo._addComplexActionWithEvaluator]
//   - [IDvtVMUClassInfo._addFields]
//   - [IDvtVMUClassInfo._addVariantActionWithEvaluator]
//   - [IDvtVMUClassInfo._adjustInstanceSize]
//   - [IDvtVMUClassInfo._applyExtendedLayoutWithSize]
//   - [IDvtVMUClassInfo._copyWithInstanceSizeSuperclassOffsetAsVariantMutable]
//   - [IDvtVMUClassInfo._demangleClassName]
//   - [IDvtVMUClassInfo._determineBinaryPathUsingObjectIdentifierRemoteClassNameLoc]
//   - [IDvtVMUClassInfo._determineIfCollectionClassStorage]
//   - [IDvtVMUClassInfo._freeLocalIvarList]
//   - [IDvtVMUClassInfo._identifyObjCClassStructureBlocksForIsaIsMetaclassWithScannerAddressIdentifierBlock]
//   - [IDvtVMUClassInfo._initWithClassTypeRealizedOnlyInfoMapObjectIdentifier]
//   - [IDvtVMUClassInfo._ivarGapForClass]
//   - [IDvtVMUClassInfo._logDescriptionWithSuperclassesIndentationToLogger]
//   - [IDvtVMUClassInfo._objcABIFromObjectIdentifier]
//   - [IDvtVMUClassInfo._parseIvarsAndLayouts]
//   - [IDvtVMUClassInfo._processARRLayoutScanType]
//   - [IDvtVMUClassInfo._replaceFieldWithFields]
//   - [IDvtVMUClassInfo._replaceFieldRecursivelyAtOffsetWithField]
//   - [IDvtVMUClassInfo._setBinaryPathSanitize]
//   - [IDvtVMUClassInfo._setClassNameWithAddressTargetTask]
//   - [IDvtVMUClassInfo._setDefaultScanType]
//   - [IDvtVMUClassInfo._setDisplayName]
//   - [IDvtVMUClassInfo._setFields]
//   - [IDvtVMUClassInfo._setHasStorageIvar]
//   - [IDvtVMUClassInfo._setInfoType]
//   - [IDvtVMUClassInfo._setInstanceSize]
//   - [IDvtVMUClassInfo._setIsCoreMediaFigObject]
//   - [IDvtVMUClassInfo._setIsRootClass]
//   - [IDvtVMUClassInfo._setIsStorageForSpecificOwnerClassInfo]
//   - [IDvtVMUClassInfo._setIsa]
//   - [IDvtVMUClassInfo._setSuperclassInfo]
//   - [IDvtVMUClassInfo._setSuperclassOffset]
//   - [IDvtVMUClassInfo._totalIvarCount]
//   - [IDvtVMUClassInfo.BinaryName]
//   - [IDvtVMUClassInfo.BinaryPath]
//   - [IDvtVMUClassInfo.ClassName]
//   - [IDvtVMUClassInfo.DefaultScanType]
//   - [IDvtVMUClassInfo.DisplayName]
//   - [IDvtVMUClassInfo.EncodeWithCoder]
//   - [IDvtVMUClassInfo.EnumerateAllFieldsWithBlock]
//   - [IDvtVMUClassInfo.EnumerateClassHierarchyWithBlock]
//   - [IDvtVMUClassInfo.EnumerateScanningLocationsForSizeWithBlock]
//   - [IDvtVMUClassInfo.EnumerateSublayoutsForSizeWithBlock]
//   - [IDvtVMUClassInfo.EnumerateTypeFieldsWithBlock]
//   - [IDvtVMUClassInfo.FieldAtOrBeforeOffset]
//   - [IDvtVMUClassInfo.FirstFieldWithName]
//   - [IDvtVMUClassInfo.FullIvarDescription]
//   - [IDvtVMUClassInfo.GenericInfo]
//   - [IDvtVMUClassInfo.HasCppConstructorOrDestructor]
//   - [IDvtVMUClassInfo.HasSpecificLayout]
//   - [IDvtVMUClassInfo.HasStorageIvar]
//   - [IDvtVMUClassInfo.HasVariantLayout]
//   - [IDvtVMUClassInfo.IdentifyObjCClassStructureBlocksWithScannerAddressIdentifierBlock]
//   - [IDvtVMUClassInfo.InfoType]
//   - [IDvtVMUClassInfo.InstanceSize]
//   - [IDvtVMUClassInfo.InstanceSpecificInfoForObjectOfSizeWithScannerMemoryCache]
//   - [IDvtVMUClassInfo.IsARR]
//   - [IDvtVMUClassInfo.IsCoreMediaFigObject]
//   - [IDvtVMUClassInfo.IsDerivedFromStackBacktrace]
//   - [IDvtVMUClassInfo.SetIsDerivedFromStackBacktrace]
//   - [IDvtVMUClassInfo.IsMetaClass]
//   - [IDvtVMUClassInfo.IsNullClassInfo]
//   - [IDvtVMUClassInfo.IsOSObject]
//   - [IDvtVMUClassInfo.IsRealized]
//   - [IDvtVMUClassInfo.IsRootClass]
//   - [IDvtVMUClassInfo.IsStorageForSpecificOwnerClassInfo]
//   - [IDvtVMUClassInfo.IsStorageForSwiftOrCPlusPlusCollectionClassInfo]
//   - [IDvtVMUClassInfo.IvarCount]
//   - [IDvtVMUClassInfo.IvarGapForClassHierarchy]
//   - [IDvtVMUClassInfo.PointerSize]
//   - [IDvtVMUClassInfo.RemoteIsa]
//   - [IDvtVMUClassInfo.ScanDescriptionWithSize]
//   - [IDvtVMUClassInfo.SerializeWithClassMapSimpleSerializerVersion]
//   - [IDvtVMUClassInfo.ShortIvarDescription]
//   - [IDvtVMUClassInfo.SuperclassInfo]
//   - [IDvtVMUClassInfo.SuperclassOffset]
//   - [IDvtVMUClassInfo.Type]
//   - [IDvtVMUClassInfo.TypeName]
//   - [IDvtVMUClassInfo.UsesSwiftRefcounting]
//   - [IDvtVMUClassInfo.InitSwiftClassWithNameClassInfoTypeSize]
//   - [IDvtVMUClassInfo.InitWithClassTypeInfoMapObjectIdentifier]
//   - [IDvtVMUClassInfo.InitWithClassNameBinaryPathType]
//   - [IDvtVMUClassInfo.InitWithClosureContextTypeInfoInfoMapSwiftFieldMetadataContext]
//   - [IDvtVMUClassInfo.InitWithCoder]
//   - [IDvtVMUClassInfo.InitWithRealizedClassTypeInfoMapObjectIdentifier]
//   - [IDvtVMUClassInfo.InitWithSerializerClassMapVersionError]
type IDvtVMUClassInfo interface {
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
	GenericInfo() IDvtVMUClassInfo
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
	SuperclassInfo() IDvtVMUClassInfo
	SuperclassOffset() uint32
	Type() objectivec.IObject
	TypeName() string
	UsesSwiftRefcounting() bool
	InitSwiftClassWithNameClassInfoTypeSize(name objectivec.IObject, type_ uint32, size uint64) DvtVMUClassInfo
	InitWithClassTypeInfoMapObjectIdentifier(class uint64, type_ uint32, map_ objectivec.IObject, identifier objectivec.IObject) DvtVMUClassInfo
	InitWithClassNameBinaryPathType(name objectivec.IObject, path objectivec.IObject, type_ uint32) DvtVMUClassInfo
	InitWithClosureContextTypeInfoInfoMapSwiftFieldMetadataContext(context uint64, info SwiftTypeinfo, map_ objectivec.IObject, context2 *LibSwiftRemoteMirrorWrapper) DvtVMUClassInfo
	InitWithCoder(coder foundation.INSCoder) DvtVMUClassInfo
	InitWithRealizedClassTypeInfoMapObjectIdentifier(class uint64, type_ uint32, map_ objectivec.IObject, identifier objectivec.IObject) DvtVMUClassInfo
	InitWithSerializerClassMapVersionError(serializer objectivec.IObject, map_ objectivec.IObject, version uint32) (DvtVMUClassInfo, error)
}

// Init initializes the instance.
func (d DvtVMUClassInfo) Init() DvtVMUClassInfo {
	rv := objc.SendIfResponds[DvtVMUClassInfo](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DvtVMUClassInfo) Autorelease() DvtVMUClassInfo {
	rv := objc.SendIfResponds[DvtVMUClassInfo](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDvtVMUClassInfo creates a new DvtVMUClassInfo instance.
func NewDvtVMUClassInfo() DvtVMUClassInfo {
	class := getDvtVMUClassInfoClass()
	rv := objc.SendIfResponds[DvtVMUClassInfo](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDvtVMUClassInfoSwiftClassWithNameClassInfoTypeSize(name objectivec.IObject, type_ uint32, size uint64) DvtVMUClassInfo {
	instance := getDvtVMUClassInfoClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initSwiftClassWithName:classInfoType:size:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUClassInfo{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initSwiftClassWithName:classInfoType:size:"), name, type_, size)
	return DvtVMUClassInfoFromID(rv)
}

func NewDvtVMUClassInfoWithClassNameBinaryPathType(name objectivec.IObject, path objectivec.IObject, type_ uint32) DvtVMUClassInfo {
	instance := getDvtVMUClassInfoClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithClassName:binaryPath:type:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUClassInfo{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithClassName:binaryPath:type:"), name, path, type_)
	return DvtVMUClassInfoFromID(rv)
}

func NewDvtVMUClassInfoWithClassTypeInfoMapObjectIdentifier(class uint64, type_ uint32, map_ objectivec.IObject, identifier objectivec.IObject) DvtVMUClassInfo {
	instance := getDvtVMUClassInfoClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithClass:type:infoMap:objectIdentifier:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUClassInfo{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithClass:type:infoMap:objectIdentifier:"), class, type_, map_, identifier)
	return DvtVMUClassInfoFromID(rv)
}

func NewDvtVMUClassInfoWithClosureContextTypeInfoInfoMapSwiftFieldMetadataContext(context uint64, info SwiftTypeinfo, map_ objectivec.IObject, context2 *LibSwiftRemoteMirrorWrapper) DvtVMUClassInfo {
	instance := getDvtVMUClassInfoClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithClosureContext:typeInfo:infoMap:swiftFieldMetadataContext:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUClassInfo{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithClosureContext:typeInfo:infoMap:swiftFieldMetadataContext:"), context, info, map_, unsafe.Pointer(context2))
	return DvtVMUClassInfoFromID(rv)
}

func NewDvtVMUClassInfoWithCoder(coder objectivec.IObject) DvtVMUClassInfo {
	instance := getDvtVMUClassInfoClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUClassInfo{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return DvtVMUClassInfoFromID(rv)
}

func NewDvtVMUClassInfoWithRealizedClassTypeInfoMapObjectIdentifier(class uint64, type_ uint32, map_ objectivec.IObject, identifier objectivec.IObject) DvtVMUClassInfo {
	instance := getDvtVMUClassInfoClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithRealizedClass:type:infoMap:objectIdentifier:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUClassInfo{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithRealizedClass:type:infoMap:objectIdentifier:"), class, type_, map_, identifier)
	return DvtVMUClassInfoFromID(rv)
}

func NewDvtVMUClassInfoWithSerializerClassMapVersionError(serializer objectivec.IObject, map_ objectivec.IObject, version uint32) (DvtVMUClassInfo, error) {
	var errorPtr objc.ID
	instance := getDvtVMUClassInfoClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithSerializer:classMap:version:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUClassInfo{}, &objc.UnrecognizedSelectorError{Selector: "initWithSerializer:classMap:version:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithSerializer:classMap:version:error:"), serializer, map_, version, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return DvtVMUClassInfo{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return DvtVMUClassInfo{}, objc.ErrInitFailed
	}
	return DvtVMUClassInfoFromID(rv), nil
}

func (d DvtVMUClassInfo) _addComplexActionWithEvaluator(action VoidHandler, evaluator VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(action)
	defer _cleanup0()
	_block1, _cleanup1 := NewVoidBlock(evaluator)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_addComplexAction:withEvaluator:"), _block0, _block1)
}

// AddComplexActionWithEvaluator is an exported wrapper for the private method _addComplexActionWithEvaluator.
func (d DvtVMUClassInfo) AddComplexActionWithEvaluator(action VoidHandler, evaluator VoidHandler) error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_addComplexAction:withEvaluator:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_addComplexAction:withEvaluator:"}
		return err
	}
	d._addComplexActionWithEvaluator(action, evaluator)
	return nil
}

// CanAddComplexActionWithEvaluator reports whether the receiver responds to the private selector _addComplexAction:withEvaluator:.
func (d DvtVMUClassInfo) CanAddComplexActionWithEvaluator() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_addComplexAction:withEvaluator:"))
}
func (d DvtVMUClassInfo) _addFields(fields objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_addFields:"), fields)
}

// AddFields is an exported wrapper for the private method _addFields.
func (d DvtVMUClassInfo) AddFields(fields objectivec.IObject) error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_addFields:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_addFields:"}
		return err
	}
	d._addFields(fields)
	return nil
}

// CanAddFields reports whether the receiver responds to the private selector _addFields:.
func (d DvtVMUClassInfo) CanAddFields() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_addFields:"))
}
func (d DvtVMUClassInfo) _addVariantActionWithEvaluator(action VoidHandler, evaluator VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(action)
	defer _cleanup0()
	_block1, _cleanup1 := NewVoidBlock(evaluator)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_addVariantAction:withEvaluator:"), _block0, _block1)
}

// AddVariantActionWithEvaluator is an exported wrapper for the private method _addVariantActionWithEvaluator.
func (d DvtVMUClassInfo) AddVariantActionWithEvaluator(action VoidHandler, evaluator VoidHandler) error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_addVariantAction:withEvaluator:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_addVariantAction:withEvaluator:"}
		return err
	}
	d._addVariantActionWithEvaluator(action, evaluator)
	return nil
}

// CanAddVariantActionWithEvaluator reports whether the receiver responds to the private selector _addVariantAction:withEvaluator:.
func (d DvtVMUClassInfo) CanAddVariantActionWithEvaluator() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_addVariantAction:withEvaluator:"))
}
func (d DvtVMUClassInfo) _adjustInstanceSize() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_adjustInstanceSize"))
}

// AdjustInstanceSize is an exported wrapper for the private method _adjustInstanceSize.
func (d DvtVMUClassInfo) AdjustInstanceSize() error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_adjustInstanceSize")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_adjustInstanceSize"}
		return err
	}
	d._adjustInstanceSize()
	return nil
}

// CanAdjustInstanceSize reports whether the receiver responds to the private selector _adjustInstanceSize.
func (d DvtVMUClassInfo) CanAdjustInstanceSize() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_adjustInstanceSize"))
}
func (d DvtVMUClassInfo) _applyExtendedLayoutWithSize(layout string, size uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_applyExtendedLayout:withSize:"), unsafe.Pointer(unsafe.StringData(layout+"\x00")), size)
}

// ApplyExtendedLayoutWithSize is an exported wrapper for the private method _applyExtendedLayoutWithSize.
func (d DvtVMUClassInfo) ApplyExtendedLayoutWithSize(layout string, size uint32) error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_applyExtendedLayout:withSize:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_applyExtendedLayout:withSize:"}
		return err
	}
	d._applyExtendedLayoutWithSize(layout, size)
	return nil
}

// CanApplyExtendedLayoutWithSize reports whether the receiver responds to the private selector _applyExtendedLayout:withSize:.
func (d DvtVMUClassInfo) CanApplyExtendedLayoutWithSize() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_applyExtendedLayout:withSize:"))
}
func (d DvtVMUClassInfo) _copyWithInstanceSizeSuperclassOffsetAsVariantMutable(size uint32, offset uint32, variant bool, mutable bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_copyWithInstanceSize:superclassOffset:asVariant:mutable:"), size, offset, variant, mutable)
	return objectivec.Object{ID: rv}
}

// CopyWithInstanceSizeSuperclassOffsetAsVariantMutable is an exported wrapper for the private method _copyWithInstanceSizeSuperclassOffsetAsVariantMutable.
func (d DvtVMUClassInfo) CopyWithInstanceSizeSuperclassOffsetAsVariantMutable(size uint32, offset uint32, variant bool, mutable bool) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_copyWithInstanceSize:superclassOffset:asVariant:mutable:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_copyWithInstanceSize:superclassOffset:asVariant:mutable:"}
		return nil, err
	}
	return d._copyWithInstanceSizeSuperclassOffsetAsVariantMutable(size, offset, variant, mutable), nil
}

// CanCopyWithInstanceSizeSuperclassOffsetAsVariantMutable reports whether the receiver responds to the private selector _copyWithInstanceSize:superclassOffset:asVariant:mutable:.
func (d DvtVMUClassInfo) CanCopyWithInstanceSizeSuperclassOffsetAsVariantMutable() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_copyWithInstanceSize:superclassOffset:asVariant:mutable:"))
}
func (d DvtVMUClassInfo) _demangleClassName() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_demangleClassName"))
}

// DemangleClassName is an exported wrapper for the private method _demangleClassName.
func (d DvtVMUClassInfo) DemangleClassName() error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_demangleClassName")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_demangleClassName"}
		return err
	}
	d._demangleClassName()
	return nil
}

// CanDemangleClassName reports whether the receiver responds to the private selector _demangleClassName.
func (d DvtVMUClassInfo) CanDemangleClassName() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_demangleClassName"))
}
func (d DvtVMUClassInfo) _determineBinaryPathUsingObjectIdentifierRemoteClassNameLoc(identifier objectivec.IObject, loc uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_determineBinaryPathUsingObjectIdentifier:remoteClassNameLoc:"), identifier, loc)
}

// DetermineBinaryPathUsingObjectIdentifierRemoteClassNameLoc is an exported wrapper for the private method _determineBinaryPathUsingObjectIdentifierRemoteClassNameLoc.
func (d DvtVMUClassInfo) DetermineBinaryPathUsingObjectIdentifierRemoteClassNameLoc(identifier objectivec.IObject, loc uint64) error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_determineBinaryPathUsingObjectIdentifier:remoteClassNameLoc:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_determineBinaryPathUsingObjectIdentifier:remoteClassNameLoc:"}
		return err
	}
	d._determineBinaryPathUsingObjectIdentifierRemoteClassNameLoc(identifier, loc)
	return nil
}

// CanDetermineBinaryPathUsingObjectIdentifierRemoteClassNameLoc reports whether the receiver responds to the private selector _determineBinaryPathUsingObjectIdentifier:remoteClassNameLoc:.
func (d DvtVMUClassInfo) CanDetermineBinaryPathUsingObjectIdentifierRemoteClassNameLoc() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_determineBinaryPathUsingObjectIdentifier:remoteClassNameLoc:"))
}
func (d DvtVMUClassInfo) _determineIfCollectionClassStorage() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_determineIfCollectionClassStorage"))
}

// DetermineIfCollectionClassStorage is an exported wrapper for the private method _determineIfCollectionClassStorage.
func (d DvtVMUClassInfo) DetermineIfCollectionClassStorage() error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_determineIfCollectionClassStorage")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_determineIfCollectionClassStorage"}
		return err
	}
	d._determineIfCollectionClassStorage()
	return nil
}

// CanDetermineIfCollectionClassStorage reports whether the receiver responds to the private selector _determineIfCollectionClassStorage.
func (d DvtVMUClassInfo) CanDetermineIfCollectionClassStorage() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_determineIfCollectionClassStorage"))
}
func (d DvtVMUClassInfo) _freeLocalIvarList() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_freeLocalIvarList"))
}

// FreeLocalIvarList is an exported wrapper for the private method _freeLocalIvarList.
func (d DvtVMUClassInfo) FreeLocalIvarList() error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_freeLocalIvarList")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_freeLocalIvarList"}
		return err
	}
	d._freeLocalIvarList()
	return nil
}

// CanFreeLocalIvarList reports whether the receiver responds to the private selector _freeLocalIvarList.
func (d DvtVMUClassInfo) CanFreeLocalIvarList() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_freeLocalIvarList"))
}
func (d DvtVMUClassInfo) _identifyObjCClassStructureBlocksForIsaIsMetaclassWithScannerAddressIdentifierBlock(isa uint64, metaclass bool, scanner objectivec.IObject, block VoidHandler) {
	_block3, _cleanup3 := NewVoidBlock(block)
	defer _cleanup3()
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_identifyObjCClassStructureBlocksForIsa:isMetaclass:withScanner:addressIdentifierBlock:"), isa, metaclass, scanner, _block3)
}

// IdentifyObjCClassStructureBlocksForIsaIsMetaclassWithScannerAddressIdentifierBlock is an exported wrapper for the private method _identifyObjCClassStructureBlocksForIsaIsMetaclassWithScannerAddressIdentifierBlock.
func (d DvtVMUClassInfo) IdentifyObjCClassStructureBlocksForIsaIsMetaclassWithScannerAddressIdentifierBlock(isa uint64, metaclass bool, scanner objectivec.IObject, block VoidHandler) error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_identifyObjCClassStructureBlocksForIsa:isMetaclass:withScanner:addressIdentifierBlock:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_identifyObjCClassStructureBlocksForIsa:isMetaclass:withScanner:addressIdentifierBlock:"}
		return err
	}
	d._identifyObjCClassStructureBlocksForIsaIsMetaclassWithScannerAddressIdentifierBlock(isa, metaclass, scanner, block)
	return nil
}

// CanIdentifyObjCClassStructureBlocksForIsaIsMetaclassWithScannerAddressIdentifierBlock reports whether the receiver responds to the private selector _identifyObjCClassStructureBlocksForIsa:isMetaclass:withScanner:addressIdentifierBlock:.
func (d DvtVMUClassInfo) CanIdentifyObjCClassStructureBlocksForIsaIsMetaclassWithScannerAddressIdentifierBlock() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_identifyObjCClassStructureBlocksForIsa:isMetaclass:withScanner:addressIdentifierBlock:"))
}
func (d DvtVMUClassInfo) _initWithClassTypeRealizedOnlyInfoMapObjectIdentifier(class uint64, type_ uint32, only bool, map_ objectivec.IObject, identifier objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_initWithClass:type:realizedOnly:infoMap:objectIdentifier:"), class, type_, only, map_, identifier)
	return objectivec.Object{ID: rv}
}

// InitWithClassTypeRealizedOnlyInfoMapObjectIdentifier is an exported wrapper for the private method _initWithClassTypeRealizedOnlyInfoMapObjectIdentifier.
func (d DvtVMUClassInfo) InitWithClassTypeRealizedOnlyInfoMapObjectIdentifier(class uint64, type_ uint32, only bool, map_ objectivec.IObject, identifier objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_initWithClass:type:realizedOnly:infoMap:objectIdentifier:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_initWithClass:type:realizedOnly:infoMap:objectIdentifier:"}
		return nil, err
	}
	return d._initWithClassTypeRealizedOnlyInfoMapObjectIdentifier(class, type_, only, map_, identifier), nil
}

// CanInitWithClassTypeRealizedOnlyInfoMapObjectIdentifier reports whether the receiver responds to the private selector _initWithClass:type:realizedOnly:infoMap:objectIdentifier:.
func (d DvtVMUClassInfo) CanInitWithClassTypeRealizedOnlyInfoMapObjectIdentifier() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_initWithClass:type:realizedOnly:infoMap:objectIdentifier:"))
}
func (d DvtVMUClassInfo) _ivarGapForClass() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("_ivarGapForClass"))
	return rv
}

// IvarGapForClass is an exported wrapper for the private method _ivarGapForClass.
func (d DvtVMUClassInfo) IvarGapForClass() (uint32, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_ivarGapForClass")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_ivarGapForClass"}
		return 0, err
	}
	return d._ivarGapForClass(), nil
}

// CanIvarGapForClass reports whether the receiver responds to the private selector _ivarGapForClass.
func (d DvtVMUClassInfo) CanIvarGapForClass() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_ivarGapForClass"))
}
func (d DvtVMUClassInfo) _logDescriptionWithSuperclassesIndentationToLogger(superclasses bool, indentation int32, logger VoidHandler) {
	_block2, _cleanup2 := NewVoidBlock(logger)
	defer _cleanup2()
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_logDescriptionWithSuperclasses:indentation:toLogger:"), superclasses, indentation, _block2)
}

// LogDescriptionWithSuperclassesIndentationToLogger is an exported wrapper for the private method _logDescriptionWithSuperclassesIndentationToLogger.
func (d DvtVMUClassInfo) LogDescriptionWithSuperclassesIndentationToLogger(superclasses bool, indentation int32, logger VoidHandler) error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_logDescriptionWithSuperclasses:indentation:toLogger:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_logDescriptionWithSuperclasses:indentation:toLogger:"}
		return err
	}
	d._logDescriptionWithSuperclassesIndentationToLogger(superclasses, indentation, logger)
	return nil
}

// CanLogDescriptionWithSuperclassesIndentationToLogger reports whether the receiver responds to the private selector _logDescriptionWithSuperclasses:indentation:toLogger:.
func (d DvtVMUClassInfo) CanLogDescriptionWithSuperclassesIndentationToLogger() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_logDescriptionWithSuperclasses:indentation:toLogger:"))
}
func (d DvtVMUClassInfo) _objcABIFromObjectIdentifier(identifier objectivec.IObject) uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("_objcABIFromObjectIdentifier:"), identifier)
	return rv
}

// ObjcABIFromObjectIdentifier is an exported wrapper for the private method _objcABIFromObjectIdentifier.
func (d DvtVMUClassInfo) ObjcABIFromObjectIdentifier(identifier objectivec.IObject) (uint32, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_objcABIFromObjectIdentifier:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_objcABIFromObjectIdentifier:"}
		return 0, err
	}
	return d._objcABIFromObjectIdentifier(identifier), nil
}

// CanObjcABIFromObjectIdentifier reports whether the receiver responds to the private selector _objcABIFromObjectIdentifier:.
func (d DvtVMUClassInfo) CanObjcABIFromObjectIdentifier() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_objcABIFromObjectIdentifier:"))
}
func (d DvtVMUClassInfo) _parseIvarsAndLayouts() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_parseIvarsAndLayouts"))
}

// ParseIvarsAndLayouts is an exported wrapper for the private method _parseIvarsAndLayouts.
func (d DvtVMUClassInfo) ParseIvarsAndLayouts() error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_parseIvarsAndLayouts")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_parseIvarsAndLayouts"}
		return err
	}
	d._parseIvarsAndLayouts()
	return nil
}

// CanParseIvarsAndLayouts reports whether the receiver responds to the private selector _parseIvarsAndLayouts.
func (d DvtVMUClassInfo) CanParseIvarsAndLayouts() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_parseIvarsAndLayouts"))
}
func (d DvtVMUClassInfo) _processARRLayoutScanType(aRRLayout string, type_ uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_processARRLayout:scanType:"), unsafe.Pointer(unsafe.StringData(aRRLayout+"\x00")), type_)
}

// ProcessARRLayoutScanType is an exported wrapper for the private method _processARRLayoutScanType.
func (d DvtVMUClassInfo) ProcessARRLayoutScanType(aRRLayout string, type_ uint32) error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_processARRLayout:scanType:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_processARRLayout:scanType:"}
		return err
	}
	d._processARRLayoutScanType(aRRLayout, type_)
	return nil
}

// CanProcessARRLayoutScanType reports whether the receiver responds to the private selector _processARRLayout:scanType:.
func (d DvtVMUClassInfo) CanProcessARRLayoutScanType() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_processARRLayout:scanType:"))
}
func (d DvtVMUClassInfo) _replaceFieldWithFields(field objectivec.IObject, fields objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_replaceField:withFields:"), field, fields)
}

// ReplaceFieldWithFields is an exported wrapper for the private method _replaceFieldWithFields.
func (d DvtVMUClassInfo) ReplaceFieldWithFields(field objectivec.IObject, fields objectivec.IObject) error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_replaceField:withFields:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_replaceField:withFields:"}
		return err
	}
	d._replaceFieldWithFields(field, fields)
	return nil
}

// CanReplaceFieldWithFields reports whether the receiver responds to the private selector _replaceField:withFields:.
func (d DvtVMUClassInfo) CanReplaceFieldWithFields() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_replaceField:withFields:"))
}
func (d DvtVMUClassInfo) _replaceFieldRecursivelyAtOffsetWithField(recursively objectivec.IObject, offset uint32, field objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_replaceFieldRecursively:atOffset:withField:"), recursively, offset, field)
}

// ReplaceFieldRecursivelyAtOffsetWithField is an exported wrapper for the private method _replaceFieldRecursivelyAtOffsetWithField.
func (d DvtVMUClassInfo) ReplaceFieldRecursivelyAtOffsetWithField(recursively objectivec.IObject, offset uint32, field objectivec.IObject) error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_replaceFieldRecursively:atOffset:withField:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_replaceFieldRecursively:atOffset:withField:"}
		return err
	}
	d._replaceFieldRecursivelyAtOffsetWithField(recursively, offset, field)
	return nil
}

// CanReplaceFieldRecursivelyAtOffsetWithField reports whether the receiver responds to the private selector _replaceFieldRecursively:atOffset:withField:.
func (d DvtVMUClassInfo) CanReplaceFieldRecursivelyAtOffsetWithField() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_replaceFieldRecursively:atOffset:withField:"))
}
func (d DvtVMUClassInfo) _setBinaryPathSanitize(path objectivec.IObject, sanitize bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_setBinaryPath:sanitize:"), path, sanitize)
}

// SetBinaryPathSanitize is an exported wrapper for the private method _setBinaryPathSanitize.
func (d DvtVMUClassInfo) SetBinaryPathSanitize(path objectivec.IObject, sanitize bool) error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_setBinaryPath:sanitize:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_setBinaryPath:sanitize:"}
		return err
	}
	d._setBinaryPathSanitize(path, sanitize)
	return nil
}

// CanSetBinaryPathSanitize reports whether the receiver responds to the private selector _setBinaryPath:sanitize:.
func (d DvtVMUClassInfo) CanSetBinaryPathSanitize() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_setBinaryPath:sanitize:"))
}
func (d DvtVMUClassInfo) _setClassNameWithAddressTargetTask(address uint64, task objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_setClassNameWithAddress:targetTask:"), address, task)
}

// SetClassNameWithAddressTargetTask is an exported wrapper for the private method _setClassNameWithAddressTargetTask.
func (d DvtVMUClassInfo) SetClassNameWithAddressTargetTask(address uint64, task objectivec.IObject) error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_setClassNameWithAddress:targetTask:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_setClassNameWithAddress:targetTask:"}
		return err
	}
	d._setClassNameWithAddressTargetTask(address, task)
	return nil
}

// CanSetClassNameWithAddressTargetTask reports whether the receiver responds to the private selector _setClassNameWithAddress:targetTask:.
func (d DvtVMUClassInfo) CanSetClassNameWithAddressTargetTask() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_setClassNameWithAddress:targetTask:"))
}
func (d DvtVMUClassInfo) _setDefaultScanType(type_ uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_setDefaultScanType:"), type_)
}
func (d DvtVMUClassInfo) _setDisplayName(name objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_setDisplayName:"), name)
}
func (d DvtVMUClassInfo) _setFields(fields objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_setFields:"), fields)
}

// SetFields is an exported wrapper for the private method _setFields.
func (d DvtVMUClassInfo) SetFields(fields objectivec.IObject) error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_setFields:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_setFields:"}
		return err
	}
	d._setFields(fields)
	return nil
}

// CanSetFields reports whether the receiver responds to the private selector _setFields:.
func (d DvtVMUClassInfo) CanSetFields() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_setFields:"))
}
func (d DvtVMUClassInfo) _setHasStorageIvar(ivar bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_setHasStorageIvar:"), ivar)
}
func (d DvtVMUClassInfo) _setInfoType(type_ uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_setInfoType:"), type_)
}
func (d DvtVMUClassInfo) _setInstanceSize(size uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_setInstanceSize:"), size)
}
func (d DvtVMUClassInfo) _setIsCoreMediaFigObject(object bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_setIsCoreMediaFigObject:"), object)
}
func (d DvtVMUClassInfo) _setIsRootClass(class bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_setIsRootClass:"), class)
}
func (d DvtVMUClassInfo) _setIsStorageForSpecificOwnerClassInfo(info bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_setIsStorageForSpecificOwnerClassInfo:"), info)
}
func (d DvtVMUClassInfo) _setIsa(isa uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_setIsa:"), isa)
}

// SetIsa is an exported wrapper for the private method _setIsa.
func (d DvtVMUClassInfo) SetIsa(isa uint64) error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_setIsa:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_setIsa:"}
		return err
	}
	d._setIsa(isa)
	return nil
}

// CanSetIsa reports whether the receiver responds to the private selector _setIsa:.
func (d DvtVMUClassInfo) CanSetIsa() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_setIsa:"))
}
func (d DvtVMUClassInfo) _setSuperclassInfo(info objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_setSuperclassInfo:"), info)
}
func (d DvtVMUClassInfo) _setSuperclassOffset(offset uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_setSuperclassOffset:"), offset)
}
func (d DvtVMUClassInfo) _totalIvarCount() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("_totalIvarCount"))
	return rv
}

// TotalIvarCount is an exported wrapper for the private method _totalIvarCount.
func (d DvtVMUClassInfo) TotalIvarCount() (uint32, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_totalIvarCount")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_totalIvarCount"}
		return 0, err
	}
	return d._totalIvarCount(), nil
}

// CanTotalIvarCount reports whether the receiver responds to the private selector _totalIvarCount.
func (d DvtVMUClassInfo) CanTotalIvarCount() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_totalIvarCount"))
}
func (d DvtVMUClassInfo) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (d DvtVMUClassInfo) EnumerateAllFieldsWithBlock(block VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(block)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("enumerateAllFieldsWithBlock:"), _block0)
}
func (d DvtVMUClassInfo) EnumerateClassHierarchyWithBlock(block VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(block)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("enumerateClassHierarchyWithBlock:"), _block0)
}
func (d DvtVMUClassInfo) EnumerateScanningLocationsForSizeWithBlock(size uint32, block VoidHandler) {
	_block1, _cleanup1 := NewVoidBlock(block)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("enumerateScanningLocationsForSize:withBlock:"), size, _block1)
}
func (d DvtVMUClassInfo) EnumerateSublayoutsForSizeWithBlock(size uint32, block VoidHandler) {
	_block1, _cleanup1 := NewVoidBlock(block)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("enumerateSublayoutsForSize:withBlock:"), size, _block1)
}
func (d DvtVMUClassInfo) EnumerateTypeFieldsWithBlock(block VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(block)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("enumerateTypeFieldsWithBlock:"), _block0)
}
func (d DvtVMUClassInfo) FieldAtOrBeforeOffset(offset uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("fieldAtOrBeforeOffset:"), offset)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUClassInfo) FirstFieldWithName(name objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("firstFieldWithName:"), name)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUClassInfo) IdentifyObjCClassStructureBlocksWithScannerAddressIdentifierBlock(scanner objectivec.IObject, block VoidHandler) {
	_block1, _cleanup1 := NewVoidBlock(block)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("identifyObjCClassStructureBlocksWithScanner:addressIdentifierBlock:"), scanner, _block1)
}
func (d DvtVMUClassInfo) InstanceSpecificInfoForObjectOfSizeWithScannerMemoryCache(object uint64, size uint32, scanner objectivec.IObject, cache objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("instanceSpecificInfoForObject:ofSize:withScanner:memoryCache:"), object, size, scanner, cache)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUClassInfo) IsNullClassInfo() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isNullClassInfo"))
	return rv
}
func (d DvtVMUClassInfo) IsOSObject() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isOSObject"))
	return rv
}
func (d DvtVMUClassInfo) ScanDescriptionWithSize(size uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("scanDescriptionWithSize:"), size)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUClassInfo) SerializeWithClassMapSimpleSerializerVersion(map_ objectivec.IObject, serializer objectivec.IObject, version uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("serializeWithClassMap:simpleSerializer:version:"), map_, serializer, version)
}
func (d DvtVMUClassInfo) Type() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("type"))
	return objectivec.Object{ID: rv}
}
func (d DvtVMUClassInfo) InitSwiftClassWithNameClassInfoTypeSize(name objectivec.IObject, type_ uint32, size uint64) DvtVMUClassInfo {
	rv := objc.SendIfResponds[DvtVMUClassInfo](d.ID, objc.Sel("initSwiftClassWithName:classInfoType:size:"), name, type_, size)
	return rv
}
func (d DvtVMUClassInfo) InitWithClassTypeInfoMapObjectIdentifier(class uint64, type_ uint32, map_ objectivec.IObject, identifier objectivec.IObject) DvtVMUClassInfo {
	rv := objc.SendIfResponds[DvtVMUClassInfo](d.ID, objc.Sel("initWithClass:type:infoMap:objectIdentifier:"), class, type_, map_, identifier)
	return rv
}
func (d DvtVMUClassInfo) InitWithClassNameBinaryPathType(name objectivec.IObject, path objectivec.IObject, type_ uint32) DvtVMUClassInfo {
	rv := objc.SendIfResponds[DvtVMUClassInfo](d.ID, objc.Sel("initWithClassName:binaryPath:type:"), name, path, type_)
	return rv
}
func (d DvtVMUClassInfo) InitWithClosureContextTypeInfoInfoMapSwiftFieldMetadataContext(context uint64, info SwiftTypeinfo, map_ objectivec.IObject, context2 *LibSwiftRemoteMirrorWrapper) DvtVMUClassInfo {
	rv := objc.SendIfResponds[DvtVMUClassInfo](d.ID, objc.Sel("initWithClosureContext:typeInfo:infoMap:swiftFieldMetadataContext:"), context, info, map_, unsafe.Pointer(context2))
	return rv
}
func (d DvtVMUClassInfo) InitWithCoder(coder foundation.INSCoder) DvtVMUClassInfo {
	rv := objc.SendIfResponds[DvtVMUClassInfo](d.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}
func (d DvtVMUClassInfo) InitWithRealizedClassTypeInfoMapObjectIdentifier(class uint64, type_ uint32, map_ objectivec.IObject, identifier objectivec.IObject) DvtVMUClassInfo {
	rv := objc.SendIfResponds[DvtVMUClassInfo](d.ID, objc.Sel("initWithRealizedClass:type:infoMap:objectIdentifier:"), class, type_, map_, identifier)
	return rv
}
func (d DvtVMUClassInfo) InitWithSerializerClassMapVersionError(serializer objectivec.IObject, map_ objectivec.IObject, version uint32) (DvtVMUClassInfo, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("initWithSerializer:classMap:version:error:"), serializer, map_, version, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return *new(DvtVMUClassInfo), foundation.NSErrorFrom(errorPtr)
	}
	return DvtVMUClassInfoFromID(rv), nil

}

func (_DvtVMUClassInfoClass DvtVMUClassInfoClass) _genericBlockByrefInfo() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_DvtVMUClassInfoClass.class), objc.Sel("_genericBlockByrefInfo"))
	return objectivec.Object{ID: rv}
}

// GenericBlockByrefInfo is an exported wrapper for the private method _genericBlockByrefInfo.
func (_DvtVMUClassInfoClass DvtVMUClassInfoClass) GenericBlockByrefInfo() (objectivec.IObject, error) {
	if !objc.RespondsToSelector(objc.ID(_DvtVMUClassInfoClass.class), objc.Sel("_genericBlockByrefInfo")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_genericBlockByrefInfo"}
		return nil, err
	}
	return _DvtVMUClassInfoClass._genericBlockByrefInfo(), nil
}

// CanGenericBlockByrefInfo reports whether the receiver responds to the private selector _genericBlockByrefInfo.
func (_DvtVMUClassInfoClass DvtVMUClassInfoClass) CanGenericBlockByrefInfo() bool {
	return objc.RespondsToSelector(objc.ID(_DvtVMUClassInfoClass.class), objc.Sel("_genericBlockByrefInfo"))
}
func (_DvtVMUClassInfoClass DvtVMUClassInfoClass) ClassInfoWithClassNameBinaryPathType(name objectivec.IObject, path objectivec.IObject, type_ uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_DvtVMUClassInfoClass.class), objc.Sel("classInfoWithClassName:binaryPath:type:"), name, path, type_)
	return objectivec.Object{ID: rv}
}
func (_DvtVMUClassInfoClass DvtVMUClassInfoClass) DescriptionForTypeEncodingIvarName(encoding string, name string) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_DvtVMUClassInfoClass.class), objc.Sel("descriptionForTypeEncoding:ivarName:"), unsafe.Pointer(unsafe.StringData(encoding+"\x00")), unsafe.Pointer(unsafe.StringData(name+"\x00")))
	return objectivec.Object{ID: rv}
}
func (_DvtVMUClassInfoClass DvtVMUClassInfoClass) NullClassInfo() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_DvtVMUClassInfoClass.class), objc.Sel("nullClassInfo"))
	return objectivec.Object{ID: rv}
}
func (_DvtVMUClassInfoClass DvtVMUClassInfoClass) SizeofClassStructure() uint64 {
	rv := objc.SendIfResponds[uint64](objc.ID(_DvtVMUClassInfoClass.class), objc.Sel("sizeofClassStructure"))
	return rv
}

func (d DvtVMUClassInfo) BinaryName() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("binaryName"))
	return foundation.NSStringFromID(rv).String()
}
func (d DvtVMUClassInfo) BinaryPath() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("binaryPath"))
	return foundation.NSStringFromID(rv).String()
}
func (d DvtVMUClassInfo) ClassName() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("className"))
	return foundation.NSStringFromID(rv).String()
}
func (d DvtVMUClassInfo) DefaultScanType() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("defaultScanType"))
	return rv
}
func (d DvtVMUClassInfo) DisplayName() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("displayName"))
	return foundation.NSStringFromID(rv).String()
}
func (d DvtVMUClassInfo) FullIvarDescription() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("fullIvarDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (d DvtVMUClassInfo) GenericInfo() IDvtVMUClassInfo {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("genericInfo"))
	return DvtVMUClassInfoFromID(objc.ID(rv))
}
func (d DvtVMUClassInfo) HasCppConstructorOrDestructor() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("hasCppConstructorOrDestructor"))
	return rv
}
func (d DvtVMUClassInfo) HasSpecificLayout() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("hasSpecificLayout"))
	return rv
}
func (d DvtVMUClassInfo) HasStorageIvar() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("hasStorageIvar"))
	return rv
}
func (d DvtVMUClassInfo) HasVariantLayout() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("hasVariantLayout"))
	return rv
}
func (d DvtVMUClassInfo) InfoType() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("infoType"))
	return rv
}
func (d DvtVMUClassInfo) InstanceSize() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("instanceSize"))
	return rv
}
func (d DvtVMUClassInfo) IsARR() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isARR"))
	return rv
}
func (d DvtVMUClassInfo) IsCoreMediaFigObject() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isCoreMediaFigObject"))
	return rv
}
func (d DvtVMUClassInfo) IsDerivedFromStackBacktrace() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isDerivedFromStackBacktrace"))
	return rv
}
func (d DvtVMUClassInfo) SetIsDerivedFromStackBacktrace(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setIsDerivedFromStackBacktrace:"), value)
}
func (d DvtVMUClassInfo) IsMetaClass() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isMetaClass"))
	return rv
}
func (d DvtVMUClassInfo) IsRealized() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isRealized"))
	return rv
}
func (d DvtVMUClassInfo) IsRootClass() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isRootClass"))
	return rv
}
func (d DvtVMUClassInfo) IsStorageForSpecificOwnerClassInfo() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isStorageForSpecificOwnerClassInfo"))
	return rv
}
func (d DvtVMUClassInfo) IsStorageForSwiftOrCPlusPlusCollectionClassInfo() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isStorageForSwiftOrCPlusPlusCollectionClassInfo"))
	return rv
}
func (d DvtVMUClassInfo) IvarCount() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("ivarCount"))
	return rv
}
func (d DvtVMUClassInfo) IvarGapForClassHierarchy() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("ivarGapForClassHierarchy"))
	return rv
}
func (d DvtVMUClassInfo) PointerSize() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("pointerSize"))
	return rv
}
func (d DvtVMUClassInfo) RemoteIsa() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("remoteIsa"))
	return rv
}
func (d DvtVMUClassInfo) ShortIvarDescription() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("shortIvarDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (d DvtVMUClassInfo) SuperclassInfo() IDvtVMUClassInfo {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("superclassInfo"))
	return DvtVMUClassInfoFromID(objc.ID(rv))
}
func (d DvtVMUClassInfo) SuperclassOffset() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("superclassOffset"))
	return rv
}
func (d DvtVMUClassInfo) TypeName() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("typeName"))
	return foundation.NSStringFromID(rv).String()
}
func (d DvtVMUClassInfo) UsesSwiftRefcounting() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("usesSwiftRefcounting"))
	return rv
}

// _addComplexActionWithEvaluatorSync is a synchronous wrapper around [DvtVMUClassInfo._addComplexActionWithEvaluator].
// It blocks until the completion handler fires or the context is cancelled.
func (d DvtVMUClassInfo) _addComplexActionWithEvaluatorSync(ctx context.Context, action VoidHandler) error {
	done := objcresult.New(func(*struct{}) {})
	d._addComplexActionWithEvaluator(action, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// _addVariantActionWithEvaluatorSync is a synchronous wrapper around [DvtVMUClassInfo._addVariantActionWithEvaluator].
// It blocks until the completion handler fires or the context is cancelled.
func (d DvtVMUClassInfo) _addVariantActionWithEvaluatorSync(ctx context.Context, action VoidHandler) error {
	done := objcresult.New(func(*struct{}) {})
	d._addVariantActionWithEvaluator(action, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// _identifyObjCClassStructureBlocksForIsaIsMetaclassWithScannerAddressIdentifierBlockSync is a synchronous wrapper around [DvtVMUClassInfo._identifyObjCClassStructureBlocksForIsaIsMetaclassWithScannerAddressIdentifierBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (d DvtVMUClassInfo) _identifyObjCClassStructureBlocksForIsaIsMetaclassWithScannerAddressIdentifierBlockSync(ctx context.Context, isa uint64, metaclass bool, scanner objectivec.IObject) error {
	done := objcresult.New(func(*struct{}) {})
	d._identifyObjCClassStructureBlocksForIsaIsMetaclassWithScannerAddressIdentifierBlock(isa, metaclass, scanner, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// _logDescriptionWithSuperclassesIndentationToLoggerSync is a synchronous wrapper around [DvtVMUClassInfo._logDescriptionWithSuperclassesIndentationToLogger].
// It blocks until the completion handler fires or the context is cancelled.
func (d DvtVMUClassInfo) _logDescriptionWithSuperclassesIndentationToLoggerSync(ctx context.Context, superclasses bool, indentation int32) error {
	done := objcresult.New(func(*struct{}) {})
	d._logDescriptionWithSuperclassesIndentationToLogger(superclasses, indentation, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// EnumerateAllFieldsWithBlockSync is a synchronous wrapper around [DvtVMUClassInfo.EnumerateAllFieldsWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (d DvtVMUClassInfo) EnumerateAllFieldsWithBlockSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	d.EnumerateAllFieldsWithBlock(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// EnumerateClassHierarchyWithBlockSync is a synchronous wrapper around [DvtVMUClassInfo.EnumerateClassHierarchyWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (d DvtVMUClassInfo) EnumerateClassHierarchyWithBlockSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	d.EnumerateClassHierarchyWithBlock(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// EnumerateScanningLocationsForSizeWithBlockSync is a synchronous wrapper around [DvtVMUClassInfo.EnumerateScanningLocationsForSizeWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (d DvtVMUClassInfo) EnumerateScanningLocationsForSizeWithBlockSync(ctx context.Context, size uint32) error {
	done := objcresult.New(func(*struct{}) {})
	d.EnumerateScanningLocationsForSizeWithBlock(size, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// EnumerateSublayoutsForSizeWithBlockSync is a synchronous wrapper around [DvtVMUClassInfo.EnumerateSublayoutsForSizeWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (d DvtVMUClassInfo) EnumerateSublayoutsForSizeWithBlockSync(ctx context.Context, size uint32) error {
	done := objcresult.New(func(*struct{}) {})
	d.EnumerateSublayoutsForSizeWithBlock(size, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// EnumerateTypeFieldsWithBlockSync is a synchronous wrapper around [DvtVMUClassInfo.EnumerateTypeFieldsWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (d DvtVMUClassInfo) EnumerateTypeFieldsWithBlockSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	d.EnumerateTypeFieldsWithBlock(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// IdentifyObjCClassStructureBlocksWithScannerAddressIdentifierBlockSync is a synchronous wrapper around [DvtVMUClassInfo.IdentifyObjCClassStructureBlocksWithScannerAddressIdentifierBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (d DvtVMUClassInfo) IdentifyObjCClassStructureBlocksWithScannerAddressIdentifierBlockSync(ctx context.Context, scanner objectivec.IObject) error {
	done := objcresult.New(func(*struct{}) {})
	d.IdentifyObjCClassStructureBlocksWithScannerAddressIdentifierBlock(scanner, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}
