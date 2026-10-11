// Code generated from Apple documentation for symbolicationdt. DO NOT EDIT.

package symbolicationdt

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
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
//   - [DvtVMUClassInfo._processARRLayoutScanType]
//   - [DvtVMUClassInfo._parseIvarsAndLayouts]
//   - [DvtVMUClassInfo._demangleClassName]
//   - [DvtVMUClassInfo._setClassNameWithAddressTargetTask]
//   - [DvtVMUClassInfo._setDisplayName]
//   - [DvtVMUClassInfo._setBinaryPathSanitize]
//   - [DvtVMUClassInfo._setSuperclassInfo]
//   - [DvtVMUClassInfo._setIsCoreMediaFigObject]
//   - [DvtVMUClassInfo._setHasStorageIvar]
//   - [DvtVMUClassInfo._setIsStorageForSpecificOwnerClassInfo]
//   - [DvtVMUClassInfo._setDefaultScanType]
//   - [DvtVMUClassInfo._setInstanceSize]
//   - [DvtVMUClassInfo._setSuperclassOffset]
//   - [DvtVMUClassInfo._setIsRootClass]
//   - [DvtVMUClassInfo._setInfoType]
//   - [DvtVMUClassInfo.IsNullClassInfo]
//   - [DvtVMUClassInfo._objcABIFromObjectIdentifier]
//   - [DvtVMUClassInfo._initWithClassTypeRealizedOnlyInfoMapObjectIdentifier]
//   - [DvtVMUClassInfo._determineBinaryPathUsingObjectIdentifierRemoteClassNameLoc]
//   - [DvtVMUClassInfo._freeLocalIvarList]
//   - [DvtVMUClassInfo.Dealloc]
//   - [DvtVMUClassInfo._identifyObjCClassStructureBlocksForIsaIsMetaclassWithScannerAddressIdentifierBlock]
//   - [DvtVMUClassInfo.IdentifyObjCClassStructureBlocksWithScannerAddressIdentifierBlock]
//   - [DvtVMUClassInfo.SerializeWithClassMapSimpleSerializerVersion]
//   - [DvtVMUClassInfo.EncodeWithCoder]
//   - [DvtVMUClassInfo._logDescriptionWithSuperclassesIndentationToLogger]
//   - [DvtVMUClassInfo.EnumerateSublayoutsForSizeWithBlock]
//   - [DvtVMUClassInfo._copyWithInstanceSizeSuperclassOffsetAsVariantMutable]
//   - [DvtVMUClassInfo._applyExtendedLayoutWithSize]
//   - [DvtVMUClassInfo.InstanceSpecificInfoForObjectOfSizeWithScannerMemoryCache]
//   - [DvtVMUClassInfo._totalIvarCount]
//   - [DvtVMUClassInfo._ivarGapForClass]
//   - [DvtVMUClassInfo.EnumerateClassHierarchyWithBlock]
//   - [DvtVMUClassInfo.EnumerateAllFieldsWithBlock]
//   - [DvtVMUClassInfo.EnumerateTypeFieldsWithBlock]
//   - [DvtVMUClassInfo.EnumerateScanningLocationsForSizeWithBlock]
//   - [DvtVMUClassInfo.FieldAtOrBeforeOffset]
//   - [DvtVMUClassInfo.FirstFieldWithName]
//   - [DvtVMUClassInfo._adjustInstanceSize]
//   - [DvtVMUClassInfo._addFields]
//   - [DvtVMUClassInfo._replaceFieldWithFields]
//   - [DvtVMUClassInfo._replaceFieldRecursivelyAtOffsetWithField]
//   - [DvtVMUClassInfo._setFields]
//   - [DvtVMUClassInfo._addVariantActionWithEvaluator]
//   - [DvtVMUClassInfo._addComplexActionWithEvaluator]
//   - [DvtVMUClassInfo._setIsa]
//   - [DvtVMUClassInfo.Type]
//   - [DvtVMUClassInfo.ScanDescriptionWithSize]
//   - [DvtVMUClassInfo.IsOSObject]
//   - [DvtVMUClassInfo.InitWithClassNameBinaryPathType]
//   - [DvtVMUClassInfo.InitWithClosureContextTypeInfoInfoMapSwiftFieldMetadataContext]
//   - [DvtVMUClassInfo.InitSwiftClassWithNameClassInfoTypeSize]
//   - [DvtVMUClassInfo.InitWithClassTypeInfoMapObjectIdentifier]
//   - [DvtVMUClassInfo.InitWithRealizedClassTypeInfoMapObjectIdentifier]
//   - [DvtVMUClassInfo.InitWithSerializerClassMapVersionError]
//   - [DvtVMUClassInfo.InitWithCoder]
//   - [DvtVMUClassInfo.DefaultScanType]
//   - [DvtVMUClassInfo.HasSpecificLayout]
//   - [DvtVMUClassInfo.HasVariantLayout]
//   - [DvtVMUClassInfo.PointerSize]
//   - [DvtVMUClassInfo.UsesSwiftRefcounting]
//   - [DvtVMUClassInfo.IvarCount]
//   - [DvtVMUClassInfo.SuperclassOffset]
//   - [DvtVMUClassInfo.IsDerivedFromStackBacktrace]
//   - [DvtVMUClassInfo.SetIsDerivedFromStackBacktrace]
//   - [DvtVMUClassInfo.TypeName]
//   - [DvtVMUClassInfo.ClassName]
//   - [DvtVMUClassInfo.DisplayName]
//   - [DvtVMUClassInfo.BinaryName]
//   - [DvtVMUClassInfo.BinaryPath]
//   - [DvtVMUClassInfo.FullIvarDescription]
//   - [DvtVMUClassInfo.ShortIvarDescription]
//   - [DvtVMUClassInfo.IvarGapForClassHierarchy]
//   - [DvtVMUClassInfo.SuperclassInfo]
//   - [DvtVMUClassInfo.GenericInfo]
//   - [DvtVMUClassInfo.InfoType]
//   - [DvtVMUClassInfo.RemoteIsa]
//   - [DvtVMUClassInfo.InstanceSize]
//   - [DvtVMUClassInfo.IsARR]
//   - [DvtVMUClassInfo.IsRealized]
//   - [DvtVMUClassInfo.IsMetaClass]
//   - [DvtVMUClassInfo.IsRootClass]
//   - [DvtVMUClassInfo.HasCppConstructorOrDestructor]
//   - [DvtVMUClassInfo.IsCoreMediaFigObject]
//   - [DvtVMUClassInfo.HasStorageIvar]
//   - [DvtVMUClassInfo.IsStorageForSpecificOwnerClassInfo]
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
//   - [IDvtVMUClassInfo._processARRLayoutScanType]
//   - [IDvtVMUClassInfo._parseIvarsAndLayouts]
//   - [IDvtVMUClassInfo._demangleClassName]
//   - [IDvtVMUClassInfo._setClassNameWithAddressTargetTask]
//   - [IDvtVMUClassInfo._setDisplayName]
//   - [IDvtVMUClassInfo._setBinaryPathSanitize]
//   - [IDvtVMUClassInfo._setSuperclassInfo]
//   - [IDvtVMUClassInfo._setIsCoreMediaFigObject]
//   - [IDvtVMUClassInfo._setHasStorageIvar]
//   - [IDvtVMUClassInfo._setIsStorageForSpecificOwnerClassInfo]
//   - [IDvtVMUClassInfo._setDefaultScanType]
//   - [IDvtVMUClassInfo._setInstanceSize]
//   - [IDvtVMUClassInfo._setSuperclassOffset]
//   - [IDvtVMUClassInfo._setIsRootClass]
//   - [IDvtVMUClassInfo._setInfoType]
//   - [IDvtVMUClassInfo.IsNullClassInfo]
//   - [IDvtVMUClassInfo._objcABIFromObjectIdentifier]
//   - [IDvtVMUClassInfo._initWithClassTypeRealizedOnlyInfoMapObjectIdentifier]
//   - [IDvtVMUClassInfo._determineBinaryPathUsingObjectIdentifierRemoteClassNameLoc]
//   - [IDvtVMUClassInfo._freeLocalIvarList]
//   - [IDvtVMUClassInfo.Dealloc]
//   - [IDvtVMUClassInfo._identifyObjCClassStructureBlocksForIsaIsMetaclassWithScannerAddressIdentifierBlock]
//   - [IDvtVMUClassInfo.IdentifyObjCClassStructureBlocksWithScannerAddressIdentifierBlock]
//   - [IDvtVMUClassInfo.SerializeWithClassMapSimpleSerializerVersion]
//   - [IDvtVMUClassInfo.EncodeWithCoder]
//   - [IDvtVMUClassInfo._logDescriptionWithSuperclassesIndentationToLogger]
//   - [IDvtVMUClassInfo.EnumerateSublayoutsForSizeWithBlock]
//   - [IDvtVMUClassInfo._copyWithInstanceSizeSuperclassOffsetAsVariantMutable]
//   - [IDvtVMUClassInfo._applyExtendedLayoutWithSize]
//   - [IDvtVMUClassInfo.InstanceSpecificInfoForObjectOfSizeWithScannerMemoryCache]
//   - [IDvtVMUClassInfo._totalIvarCount]
//   - [IDvtVMUClassInfo._ivarGapForClass]
//   - [IDvtVMUClassInfo.EnumerateClassHierarchyWithBlock]
//   - [IDvtVMUClassInfo.EnumerateAllFieldsWithBlock]
//   - [IDvtVMUClassInfo.EnumerateTypeFieldsWithBlock]
//   - [IDvtVMUClassInfo.EnumerateScanningLocationsForSizeWithBlock]
//   - [IDvtVMUClassInfo.FieldAtOrBeforeOffset]
//   - [IDvtVMUClassInfo.FirstFieldWithName]
//   - [IDvtVMUClassInfo._adjustInstanceSize]
//   - [IDvtVMUClassInfo._addFields]
//   - [IDvtVMUClassInfo._replaceFieldWithFields]
//   - [IDvtVMUClassInfo._replaceFieldRecursivelyAtOffsetWithField]
//   - [IDvtVMUClassInfo._setFields]
//   - [IDvtVMUClassInfo._addVariantActionWithEvaluator]
//   - [IDvtVMUClassInfo._addComplexActionWithEvaluator]
//   - [IDvtVMUClassInfo._setIsa]
//   - [IDvtVMUClassInfo.Type]
//   - [IDvtVMUClassInfo.ScanDescriptionWithSize]
//   - [IDvtVMUClassInfo.IsOSObject]
//   - [IDvtVMUClassInfo.InitWithClassNameBinaryPathType]
//   - [IDvtVMUClassInfo.InitWithClosureContextTypeInfoInfoMapSwiftFieldMetadataContext]
//   - [IDvtVMUClassInfo.InitSwiftClassWithNameClassInfoTypeSize]
//   - [IDvtVMUClassInfo.InitWithClassTypeInfoMapObjectIdentifier]
//   - [IDvtVMUClassInfo.InitWithRealizedClassTypeInfoMapObjectIdentifier]
//   - [IDvtVMUClassInfo.InitWithSerializerClassMapVersionError]
//   - [IDvtVMUClassInfo.InitWithCoder]
//   - [IDvtVMUClassInfo.DefaultScanType]
//   - [IDvtVMUClassInfo.HasSpecificLayout]
//   - [IDvtVMUClassInfo.HasVariantLayout]
//   - [IDvtVMUClassInfo.PointerSize]
//   - [IDvtVMUClassInfo.UsesSwiftRefcounting]
//   - [IDvtVMUClassInfo.IvarCount]
//   - [IDvtVMUClassInfo.SuperclassOffset]
//   - [IDvtVMUClassInfo.IsDerivedFromStackBacktrace]
//   - [IDvtVMUClassInfo.SetIsDerivedFromStackBacktrace]
//   - [IDvtVMUClassInfo.TypeName]
//   - [IDvtVMUClassInfo.ClassName]
//   - [IDvtVMUClassInfo.DisplayName]
//   - [IDvtVMUClassInfo.BinaryName]
//   - [IDvtVMUClassInfo.BinaryPath]
//   - [IDvtVMUClassInfo.FullIvarDescription]
//   - [IDvtVMUClassInfo.ShortIvarDescription]
//   - [IDvtVMUClassInfo.IvarGapForClassHierarchy]
//   - [IDvtVMUClassInfo.SuperclassInfo]
//   - [IDvtVMUClassInfo.GenericInfo]
//   - [IDvtVMUClassInfo.InfoType]
//   - [IDvtVMUClassInfo.RemoteIsa]
//   - [IDvtVMUClassInfo.InstanceSize]
//   - [IDvtVMUClassInfo.IsARR]
//   - [IDvtVMUClassInfo.IsRealized]
//   - [IDvtVMUClassInfo.IsMetaClass]
//   - [IDvtVMUClassInfo.IsRootClass]
//   - [IDvtVMUClassInfo.HasCppConstructorOrDestructor]
//   - [IDvtVMUClassInfo.IsCoreMediaFigObject]
//   - [IDvtVMUClassInfo.HasStorageIvar]
//   - [IDvtVMUClassInfo.IsStorageForSpecificOwnerClassInfo]
type IDvtVMUClassInfo interface {
	objectivec.IObject

	// Topic: Methods

	_processARRLayoutScanType(arrlayout string, type_ uint32)
	_parseIvarsAndLayouts()
	_demangleClassName()
	_setClassNameWithAddressTargetTask(address uint64, task objectivec.IObject)
	_setDisplayName(name objectivec.IObject)
	_setBinaryPathSanitize(path objectivec.IObject, sanitize bool)
	_setSuperclassInfo(info objectivec.IObject)
	_setIsCoreMediaFigObject(object bool)
	_setHasStorageIvar(ivar bool)
	_setIsStorageForSpecificOwnerClassInfo(info bool)
	_setDefaultScanType(type_ uint32)
	_setInstanceSize(size uint32)
	_setSuperclassOffset(offset uint32)
	_setIsRootClass(_class bool)
	_setInfoType(type_ uint32)
	IsNullClassInfo() bool
	_objcABIFromObjectIdentifier(identifier objectivec.IObject) uint32
	_initWithClassTypeRealizedOnlyInfoMapObjectIdentifier(_class uint64, type_ uint32, only bool, map_ objectivec.IObject, identifier objectivec.IObject) objectivec.IObject
	_determineBinaryPathUsingObjectIdentifierRemoteClassNameLoc(identifier objectivec.IObject, loc uint64)
	_freeLocalIvarList()
	Dealloc()
	_identifyObjCClassStructureBlocksForIsaIsMetaclassWithScannerAddressIdentifierBlock(isa uint64, metaclass bool, scanner objectivec.IObject, block unsafe.Pointer)
	IdentifyObjCClassStructureBlocksWithScannerAddressIdentifierBlock(scanner objectivec.IObject, block unsafe.Pointer)
	SerializeWithClassMapSimpleSerializerVersion(map_ objectivec.IObject, serializer objectivec.IObject, version uint32)
	EncodeWithCoder(coder foundation.INSCoder)
	_logDescriptionWithSuperclassesIndentationToLogger(superclasses bool, indentation int, logger unsafe.Pointer)
	EnumerateSublayoutsForSizeWithBlock(size uint32, block unsafe.Pointer)
	_copyWithInstanceSizeSuperclassOffsetAsVariantMutable(size uint32, offset uint32, variant bool, _mutable bool) objectivec.IObject
	_applyExtendedLayoutWithSize(layout string, size uint32)
	InstanceSpecificInfoForObjectOfSizeWithScannerMemoryCache(object uint64, size uint32, scanner objectivec.IObject, cache objectivec.IObject) objectivec.IObject
	_totalIvarCount() uint32
	_ivarGapForClass() uint32
	EnumerateClassHierarchyWithBlock(block unsafe.Pointer)
	EnumerateAllFieldsWithBlock(block unsafe.Pointer)
	EnumerateTypeFieldsWithBlock(block unsafe.Pointer)
	EnumerateScanningLocationsForSizeWithBlock(size uint32, block unsafe.Pointer)
	FieldAtOrBeforeOffset(offset uint32) objectivec.IObject
	FirstFieldWithName(name objectivec.IObject) objectivec.IObject
	_adjustInstanceSize()
	_addFields(fields objectivec.IObject)
	_replaceFieldWithFields(field objectivec.IObject, fields objectivec.IObject)
	_replaceFieldRecursivelyAtOffsetWithField(recursively objectivec.IObject, offset uint32, field objectivec.IObject)
	_setFields(fields objectivec.IObject)
	_addVariantActionWithEvaluator(action unsafe.Pointer, evaluator unsafe.Pointer)
	_addComplexActionWithEvaluator(action unsafe.Pointer, evaluator unsafe.Pointer)
	_setIsa(isa uint64)
	Type() objectivec.IObject
	ScanDescriptionWithSize(size uint32) objectivec.IObject
	IsOSObject() bool
	InitWithClassNameBinaryPathType(name objectivec.IObject, path objectivec.IObject, type_ uint32) DvtVMUClassInfo
	InitWithClosureContextTypeInfoInfoMapSwiftFieldMetadataContext(context uint64, info unsafe.Pointer, map_ objectivec.IObject, context2 unsafe.Pointer) DvtVMUClassInfo
	InitSwiftClassWithNameClassInfoTypeSize(name objectivec.IObject, type_ uint32, size uint64) DvtVMUClassInfo
	InitWithClassTypeInfoMapObjectIdentifier(_class uint64, type_ uint32, map_ objectivec.IObject, identifier objectivec.IObject) DvtVMUClassInfo
	InitWithRealizedClassTypeInfoMapObjectIdentifier(_class uint64, type_ uint32, map_ objectivec.IObject, identifier objectivec.IObject) DvtVMUClassInfo
	InitWithSerializerClassMapVersionError(serializer objectivec.IObject, map_ objectivec.IObject, version uint32) (DvtVMUClassInfo, error)
	InitWithCoder(coder foundation.INSCoder) DvtVMUClassInfo
	DefaultScanType() uint32
	HasSpecificLayout() bool
	HasVariantLayout() bool
	PointerSize() uint32
	UsesSwiftRefcounting() bool
	IvarCount() uint32
	SuperclassOffset() uint32
	IsDerivedFromStackBacktrace() bool
	SetIsDerivedFromStackBacktrace(value bool)
	TypeName() string
	ClassName() string
	DisplayName() string
	BinaryName() string
	BinaryPath() string
	FullIvarDescription() string
	ShortIvarDescription() string
	IvarGapForClassHierarchy() uint32
	SuperclassInfo() IDvtVMUClassInfo
	GenericInfo() IDvtVMUClassInfo
	InfoType() uint32
	RemoteIsa() uint64
	InstanceSize() uint32
	IsARR() bool
	IsRealized() bool
	IsMetaClass() bool
	IsRootClass() bool
	HasCppConstructorOrDestructor() bool
	IsCoreMediaFigObject() bool
	HasStorageIvar() bool
	IsStorageForSpecificOwnerClassInfo() bool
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

func NewDVT_VMUClassInfoSwiftClassWithNameClassInfoTypeSize(name objectivec.IObject, type_ uint32, size uint64) DvtVMUClassInfo {
	instance := getDvtVMUClassInfoClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initSwiftClassWithName:classInfoType:size:"), name, type_, size)
	return DvtVMUClassInfoFromID(rv)
}

func NewDVT_VMUClassInfoWithClassNameBinaryPathType(name objectivec.IObject, path objectivec.IObject, type_ uint32) DvtVMUClassInfo {
	instance := getDvtVMUClassInfoClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithClassName:binaryPath:type:"), name, path, type_)
	return DvtVMUClassInfoFromID(rv)
}

func NewDVT_VMUClassInfoWithClassTypeInfoMapObjectIdentifier(_class uint64, type_ uint32, map_ objectivec.IObject, identifier objectivec.IObject) DvtVMUClassInfo {
	instance := getDvtVMUClassInfoClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithClass:type:infoMap:objectIdentifier:"), _class, type_, map_, identifier)
	return DvtVMUClassInfoFromID(rv)
}

func NewDVT_VMUClassInfoWithClosureContextTypeInfoInfoMapSwiftFieldMetadataContext(context uint64, info unsafe.Pointer, map_ objectivec.IObject, context2 unsafe.Pointer) DvtVMUClassInfo {
	instance := getDvtVMUClassInfoClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithClosureContext:typeInfo:infoMap:swiftFieldMetadataContext:"), context, info, map_, context2)
	return DvtVMUClassInfoFromID(rv)
}

func NewDVT_VMUClassInfoWithCoder(coder objectivec.IObject) DvtVMUClassInfo {
	instance := getDvtVMUClassInfoClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return DvtVMUClassInfoFromID(rv)
}

func NewDVT_VMUClassInfoWithRealizedClassTypeInfoMapObjectIdentifier(_class uint64, type_ uint32, map_ objectivec.IObject, identifier objectivec.IObject) DvtVMUClassInfo {
	instance := getDvtVMUClassInfoClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithRealizedClass:type:infoMap:objectIdentifier:"), _class, type_, map_, identifier)
	return DvtVMUClassInfoFromID(rv)
}

func NewDVT_VMUClassInfoWithSerializerClassMapVersionError(serializer objectivec.IObject, map_ objectivec.IObject, version uint32) (DvtVMUClassInfo, error) {
	var errorPtr objc.ID
	instance := getDvtVMUClassInfoClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithSerializer:classMap:version:error:"), serializer, map_, version, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return DvtVMUClassInfo{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return DvtVMUClassInfo{}, objc.ErrInitFailed
	}
	return DvtVMUClassInfoFromID(rv), nil
}

func (d DvtVMUClassInfo) _processARRLayoutScanType(arrlayout string, type_ uint32) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_processARRLayout:scanType:"), unsafe.Pointer(unsafe.StringData(arrlayout+"\x00")), type_)
}

// ProcessARRLayoutScanType is an exported wrapper for the private method _processARRLayoutScanType.
func (d DvtVMUClassInfo) ProcessARRLayoutScanType(arrlayout string, type_ uint32) error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_processARRLayout:scanType:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_processARRLayout:scanType:"}
		return err
	}
	d._processARRLayoutScanType(arrlayout, type_)
	return nil
}

// CanProcessARRLayoutScanType reports whether the receiver responds to the private selector _processARRLayout:scanType:.
func (d DvtVMUClassInfo) CanProcessARRLayoutScanType() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_processARRLayout:scanType:"))
}
func (d DvtVMUClassInfo) _parseIvarsAndLayouts() {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_parseIvarsAndLayouts"))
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
func (d DvtVMUClassInfo) _demangleClassName() {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_demangleClassName"))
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
func (d DvtVMUClassInfo) _setClassNameWithAddressTargetTask(address uint64, task objectivec.IObject) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_setClassNameWithAddress:targetTask:"), address, task)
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
func (d DvtVMUClassInfo) _setDisplayName(name objectivec.IObject) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_setDisplayName:"), name)
}
func (d DvtVMUClassInfo) _setBinaryPathSanitize(path objectivec.IObject, sanitize bool) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_setBinaryPath:sanitize:"), path, sanitize)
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
func (d DvtVMUClassInfo) _setSuperclassInfo(info objectivec.IObject) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_setSuperclassInfo:"), info)
}
func (d DvtVMUClassInfo) _setIsCoreMediaFigObject(object bool) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_setIsCoreMediaFigObject:"), object)
}
func (d DvtVMUClassInfo) _setHasStorageIvar(ivar bool) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_setHasStorageIvar:"), ivar)
}
func (d DvtVMUClassInfo) _setIsStorageForSpecificOwnerClassInfo(info bool) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_setIsStorageForSpecificOwnerClassInfo:"), info)
}
func (d DvtVMUClassInfo) _setDefaultScanType(type_ uint32) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_setDefaultScanType:"), type_)
}
func (d DvtVMUClassInfo) _setInstanceSize(size uint32) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_setInstanceSize:"), size)
}
func (d DvtVMUClassInfo) _setSuperclassOffset(offset uint32) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_setSuperclassOffset:"), offset)
}
func (d DvtVMUClassInfo) _setIsRootClass(_class bool) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_setIsRootClass:"), _class)
}
func (d DvtVMUClassInfo) _setInfoType(type_ uint32) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_setInfoType:"), type_)
}
func (d DvtVMUClassInfo) IsNullClassInfo() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isNullClassInfo"))
	return rv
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
func (d DvtVMUClassInfo) _initWithClassTypeRealizedOnlyInfoMapObjectIdentifier(_class uint64, type_ uint32, only bool, map_ objectivec.IObject, identifier objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_initWithClass:type:realizedOnly:infoMap:objectIdentifier:"), _class, type_, only, map_, identifier)
	return objectivec.Object{ID: rv}
}

// InitWithClassTypeRealizedOnlyInfoMapObjectIdentifier is an exported wrapper for the private method _initWithClassTypeRealizedOnlyInfoMapObjectIdentifier.
func (d DvtVMUClassInfo) InitWithClassTypeRealizedOnlyInfoMapObjectIdentifier(_class uint64, type_ uint32, only bool, map_ objectivec.IObject, identifier objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_initWithClass:type:realizedOnly:infoMap:objectIdentifier:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_initWithClass:type:realizedOnly:infoMap:objectIdentifier:"}
		return nil, err
	}
	return d._initWithClassTypeRealizedOnlyInfoMapObjectIdentifier(_class, type_, only, map_, identifier), nil
}

// CanInitWithClassTypeRealizedOnlyInfoMapObjectIdentifier reports whether the receiver responds to the private selector _initWithClass:type:realizedOnly:infoMap:objectIdentifier:.
func (d DvtVMUClassInfo) CanInitWithClassTypeRealizedOnlyInfoMapObjectIdentifier() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_initWithClass:type:realizedOnly:infoMap:objectIdentifier:"))
}
func (d DvtVMUClassInfo) _determineBinaryPathUsingObjectIdentifierRemoteClassNameLoc(identifier objectivec.IObject, loc uint64) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_determineBinaryPathUsingObjectIdentifier:remoteClassNameLoc:"), identifier, loc)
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
func (d DvtVMUClassInfo) _freeLocalIvarList() {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_freeLocalIvarList"))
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
func (d DvtVMUClassInfo) Dealloc() {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("dealloc"))
}
func (d DvtVMUClassInfo) _identifyObjCClassStructureBlocksForIsaIsMetaclassWithScannerAddressIdentifierBlock(isa uint64, metaclass bool, scanner objectivec.IObject, block unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_identifyObjCClassStructureBlocksForIsa:isMetaclass:withScanner:addressIdentifierBlock:"), isa, metaclass, scanner, block)
}

// IdentifyObjCClassStructureBlocksForIsaIsMetaclassWithScannerAddressIdentifierBlock is an exported wrapper for the private method _identifyObjCClassStructureBlocksForIsaIsMetaclassWithScannerAddressIdentifierBlock.
func (d DvtVMUClassInfo) IdentifyObjCClassStructureBlocksForIsaIsMetaclassWithScannerAddressIdentifierBlock(isa uint64, metaclass bool, scanner objectivec.IObject, block unsafe.Pointer) error {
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
func (d DvtVMUClassInfo) IdentifyObjCClassStructureBlocksWithScannerAddressIdentifierBlock(scanner objectivec.IObject, block unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("identifyObjCClassStructureBlocksWithScanner:addressIdentifierBlock:"), scanner, block)
}
func (d DvtVMUClassInfo) SerializeWithClassMapSimpleSerializerVersion(map_ objectivec.IObject, serializer objectivec.IObject, version uint32) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("serializeWithClassMap:simpleSerializer:version:"), map_, serializer, version)
}
func (d DvtVMUClassInfo) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (d DvtVMUClassInfo) _logDescriptionWithSuperclassesIndentationToLogger(superclasses bool, indentation int, logger unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_logDescriptionWithSuperclasses:indentation:toLogger:"), superclasses, indentation, logger)
}

// LogDescriptionWithSuperclassesIndentationToLogger is an exported wrapper for the private method _logDescriptionWithSuperclassesIndentationToLogger.
func (d DvtVMUClassInfo) LogDescriptionWithSuperclassesIndentationToLogger(superclasses bool, indentation int, logger unsafe.Pointer) error {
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
func (d DvtVMUClassInfo) EnumerateSublayoutsForSizeWithBlock(size uint32, block unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("enumerateSublayoutsForSize:withBlock:"), size, block)
}
func (d DvtVMUClassInfo) _copyWithInstanceSizeSuperclassOffsetAsVariantMutable(size uint32, offset uint32, variant bool, _mutable bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_copyWithInstanceSize:superclassOffset:asVariant:mutable:"), size, offset, variant, _mutable)
	return objectivec.Object{ID: rv}
}

// CopyWithInstanceSizeSuperclassOffsetAsVariantMutable is an exported wrapper for the private method _copyWithInstanceSizeSuperclassOffsetAsVariantMutable.
func (d DvtVMUClassInfo) CopyWithInstanceSizeSuperclassOffsetAsVariantMutable(size uint32, offset uint32, variant bool, _mutable bool) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_copyWithInstanceSize:superclassOffset:asVariant:mutable:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_copyWithInstanceSize:superclassOffset:asVariant:mutable:"}
		return nil, err
	}
	return d._copyWithInstanceSizeSuperclassOffsetAsVariantMutable(size, offset, variant, _mutable), nil
}

// CanCopyWithInstanceSizeSuperclassOffsetAsVariantMutable reports whether the receiver responds to the private selector _copyWithInstanceSize:superclassOffset:asVariant:mutable:.
func (d DvtVMUClassInfo) CanCopyWithInstanceSizeSuperclassOffsetAsVariantMutable() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_copyWithInstanceSize:superclassOffset:asVariant:mutable:"))
}
func (d DvtVMUClassInfo) _applyExtendedLayoutWithSize(layout string, size uint32) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_applyExtendedLayout:withSize:"), unsafe.Pointer(unsafe.StringData(layout+"\x00")), size)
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
func (d DvtVMUClassInfo) InstanceSpecificInfoForObjectOfSizeWithScannerMemoryCache(object uint64, size uint32, scanner objectivec.IObject, cache objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("instanceSpecificInfoForObject:ofSize:withScanner:memoryCache:"), object, size, scanner, cache)
	return objectivec.Object{ID: rv}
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
func (d DvtVMUClassInfo) EnumerateClassHierarchyWithBlock(block unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("enumerateClassHierarchyWithBlock:"), block)
}
func (d DvtVMUClassInfo) EnumerateAllFieldsWithBlock(block unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("enumerateAllFieldsWithBlock:"), block)
}
func (d DvtVMUClassInfo) EnumerateTypeFieldsWithBlock(block unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("enumerateTypeFieldsWithBlock:"), block)
}
func (d DvtVMUClassInfo) EnumerateScanningLocationsForSizeWithBlock(size uint32, block unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("enumerateScanningLocationsForSize:withBlock:"), size, block)
}
func (d DvtVMUClassInfo) FieldAtOrBeforeOffset(offset uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("fieldAtOrBeforeOffset:"), offset)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUClassInfo) FirstFieldWithName(name objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("firstFieldWithName:"), name)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUClassInfo) _adjustInstanceSize() {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_adjustInstanceSize"))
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
func (d DvtVMUClassInfo) _addFields(fields objectivec.IObject) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_addFields:"), fields)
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
func (d DvtVMUClassInfo) _replaceFieldWithFields(field objectivec.IObject, fields objectivec.IObject) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_replaceField:withFields:"), field, fields)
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
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_replaceFieldRecursively:atOffset:withField:"), recursively, offset, field)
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
func (d DvtVMUClassInfo) _setFields(fields objectivec.IObject) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_setFields:"), fields)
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
func (d DvtVMUClassInfo) _addVariantActionWithEvaluator(action unsafe.Pointer, evaluator unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_addVariantAction:withEvaluator:"), action, evaluator)
}

// AddVariantActionWithEvaluator is an exported wrapper for the private method _addVariantActionWithEvaluator.
func (d DvtVMUClassInfo) AddVariantActionWithEvaluator(action unsafe.Pointer, evaluator unsafe.Pointer) error {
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
func (d DvtVMUClassInfo) _addComplexActionWithEvaluator(action unsafe.Pointer, evaluator unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_addComplexAction:withEvaluator:"), action, evaluator)
}

// AddComplexActionWithEvaluator is an exported wrapper for the private method _addComplexActionWithEvaluator.
func (d DvtVMUClassInfo) AddComplexActionWithEvaluator(action unsafe.Pointer, evaluator unsafe.Pointer) error {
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
func (d DvtVMUClassInfo) _setIsa(isa uint64) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_setIsa:"), isa)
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
func (d DvtVMUClassInfo) Type() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("type"))
	return objectivec.Object{ID: rv}
}
func (d DvtVMUClassInfo) ScanDescriptionWithSize(size uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("scanDescriptionWithSize:"), size)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUClassInfo) IsOSObject() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isOSObject"))
	return rv
}
func (d DvtVMUClassInfo) InitWithClassNameBinaryPathType(name objectivec.IObject, path objectivec.IObject, type_ uint32) DvtVMUClassInfo {
	rv := objc.SendIfResponds[DvtVMUClassInfo](d.ID, objc.Sel("initWithClassName:binaryPath:type:"), name, path, type_)
	return rv
}
func (d DvtVMUClassInfo) InitWithClosureContextTypeInfoInfoMapSwiftFieldMetadataContext(context uint64, info unsafe.Pointer, map_ objectivec.IObject, context2 unsafe.Pointer) DvtVMUClassInfo {
	rv := objc.SendIfResponds[DvtVMUClassInfo](d.ID, objc.Sel("initWithClosureContext:typeInfo:infoMap:swiftFieldMetadataContext:"), context, info, map_, context2)
	return rv
}
func (d DvtVMUClassInfo) InitSwiftClassWithNameClassInfoTypeSize(name objectivec.IObject, type_ uint32, size uint64) DvtVMUClassInfo {
	rv := objc.SendIfResponds[DvtVMUClassInfo](d.ID, objc.Sel("initSwiftClassWithName:classInfoType:size:"), name, type_, size)
	return rv
}
func (d DvtVMUClassInfo) InitWithClassTypeInfoMapObjectIdentifier(_class uint64, type_ uint32, map_ objectivec.IObject, identifier objectivec.IObject) DvtVMUClassInfo {
	rv := objc.SendIfResponds[DvtVMUClassInfo](d.ID, objc.Sel("initWithClass:type:infoMap:objectIdentifier:"), _class, type_, map_, identifier)
	return rv
}
func (d DvtVMUClassInfo) InitWithRealizedClassTypeInfoMapObjectIdentifier(_class uint64, type_ uint32, map_ objectivec.IObject, identifier objectivec.IObject) DvtVMUClassInfo {
	rv := objc.SendIfResponds[DvtVMUClassInfo](d.ID, objc.Sel("initWithRealizedClass:type:infoMap:objectIdentifier:"), _class, type_, map_, identifier)
	return rv
}
func (d DvtVMUClassInfo) InitWithSerializerClassMapVersionError(serializer objectivec.IObject, map_ objectivec.IObject, version uint32) (DvtVMUClassInfo, error) {
	var errorPtr objc.ID
	rv := objc.Send[objc.ID](d.ID, objc.Sel("initWithSerializer:classMap:version:error:"), serializer, map_, version, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return *new(DvtVMUClassInfo), foundation.NSErrorFrom(errorPtr)
	}
	return DvtVMUClassInfoFromID(rv), nil

}
func (d DvtVMUClassInfo) InitWithCoder(coder foundation.INSCoder) DvtVMUClassInfo {
	rv := objc.SendIfResponds[DvtVMUClassInfo](d.ID, objc.Sel("initWithCoder:"), coder)
	return rv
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
func (_DvtVMUClassInfoClass DvtVMUClassInfoClass) NullClassInfo() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_DvtVMUClassInfoClass.class), objc.Sel("nullClassInfo"))
	return objectivec.Object{ID: rv}
}
func (_DvtVMUClassInfoClass DvtVMUClassInfoClass) DescriptionForTypeEncodingIvarName(encoding string, name string) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_DvtVMUClassInfoClass.class), objc.Sel("descriptionForTypeEncoding:ivarName:"), unsafe.Pointer(unsafe.StringData(encoding+"\x00")), unsafe.Pointer(unsafe.StringData(name+"\x00")))
	return objectivec.Object{ID: rv}
}
func (_DvtVMUClassInfoClass DvtVMUClassInfoClass) SizeofClassStructure() uint64 {
	rv := objc.SendIfResponds[uint64](objc.ID(_DvtVMUClassInfoClass.class), objc.Sel("sizeofClassStructure"))
	return rv
}

func (d DvtVMUClassInfo) DefaultScanType() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("defaultScanType"))
	return rv
}
func (d DvtVMUClassInfo) HasSpecificLayout() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("hasSpecificLayout"))
	return rv
}
func (d DvtVMUClassInfo) HasVariantLayout() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("hasVariantLayout"))
	return rv
}
func (d DvtVMUClassInfo) PointerSize() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("pointerSize"))
	return rv
}
func (d DvtVMUClassInfo) UsesSwiftRefcounting() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("usesSwiftRefcounting"))
	return rv
}
func (d DvtVMUClassInfo) IvarCount() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("ivarCount"))
	return rv
}
func (d DvtVMUClassInfo) SuperclassOffset() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("superclassOffset"))
	return rv
}
func (d DvtVMUClassInfo) IsDerivedFromStackBacktrace() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isDerivedFromStackBacktrace"))
	return rv
}
func (d DvtVMUClassInfo) SetIsDerivedFromStackBacktrace(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setIsDerivedFromStackBacktrace:"), value)
}
func (d DvtVMUClassInfo) TypeName() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("typeName"))
	return foundation.NSStringFromID(rv).String()
}
func (d DvtVMUClassInfo) ClassName() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("className"))
	return foundation.NSStringFromID(rv).String()
}
func (d DvtVMUClassInfo) DisplayName() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("displayName"))
	return foundation.NSStringFromID(rv).String()
}
func (d DvtVMUClassInfo) BinaryName() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("binaryName"))
	return foundation.NSStringFromID(rv).String()
}
func (d DvtVMUClassInfo) BinaryPath() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("binaryPath"))
	return foundation.NSStringFromID(rv).String()
}
func (d DvtVMUClassInfo) FullIvarDescription() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("fullIvarDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (d DvtVMUClassInfo) ShortIvarDescription() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("shortIvarDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (d DvtVMUClassInfo) IvarGapForClassHierarchy() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("ivarGapForClassHierarchy"))
	return rv
}
func (d DvtVMUClassInfo) SuperclassInfo() IDvtVMUClassInfo {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("superclassInfo"))
	return DvtVMUClassInfoFromID(objc.ID(rv))
}
func (d DvtVMUClassInfo) GenericInfo() IDvtVMUClassInfo {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("genericInfo"))
	return DvtVMUClassInfoFromID(objc.ID(rv))
}
func (d DvtVMUClassInfo) InfoType() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("infoType"))
	return rv
}
func (d DvtVMUClassInfo) RemoteIsa() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("remoteIsa"))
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
func (d DvtVMUClassInfo) IsRealized() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isRealized"))
	return rv
}
func (d DvtVMUClassInfo) IsMetaClass() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isMetaClass"))
	return rv
}
func (d DvtVMUClassInfo) IsRootClass() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isRootClass"))
	return rv
}
func (d DvtVMUClassInfo) HasCppConstructorOrDestructor() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("hasCppConstructorOrDestructor"))
	return rv
}
func (d DvtVMUClassInfo) IsCoreMediaFigObject() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isCoreMediaFigObject"))
	return rv
}
func (d DvtVMUClassInfo) HasStorageIvar() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("hasStorageIvar"))
	return rv
}
func (d DvtVMUClassInfo) IsStorageForSpecificOwnerClassInfo() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isStorageForSpecificOwnerClassInfo"))
	return rv
}
