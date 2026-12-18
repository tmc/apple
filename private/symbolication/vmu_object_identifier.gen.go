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

// The class instance for the [VMUObjectIdentifier] class.
var (
	_VMUObjectIdentifierClass     VMUObjectIdentifierClass
	_VMUObjectIdentifierClassOnce sync.Once
)

func getVMUObjectIdentifierClass() VMUObjectIdentifierClass {
	_VMUObjectIdentifierClassOnce.Do(func() {
		_VMUObjectIdentifierClass = VMUObjectIdentifierClass{class: objc.GetClass("VMUObjectIdentifier")}
	})
	return _VMUObjectIdentifierClass
}

// GetVMUObjectIdentifierClass returns the class object for VMUObjectIdentifier.
func GetVMUObjectIdentifierClass() VMUObjectIdentifierClass {
	return getVMUObjectIdentifierClass()
}

type VMUObjectIdentifierClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (vc VMUObjectIdentifierClass) Class() objc.Class {
	return vc.class
}

// Alloc allocates memory for a new instance of the class.
func (vc VMUObjectIdentifierClass) Alloc() VMUObjectIdentifier {
	rv := objc.SendIfResponds[VMUObjectIdentifier](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [VMUObjectIdentifier.CFTypeCount]
//   - [VMUObjectIdentifier.ObjCclassCount]
//   - [VMUObjectIdentifier.SwiftClassCount]
//   - [VMUObjectIdentifier._classInfoForMemoryLengthAtOffsetRemoteAddress]
//   - [VMUObjectIdentifier._classInfoWithPthreadType]
//   - [VMUObjectIdentifier._faultClassOfType]
//   - [VMUObjectIdentifier._findObjCAndSwiftClassesFromClassRecursionDepth]
//   - [VMUObjectIdentifier._findOffsetsInOSXPCConnectionLength]
//   - [VMUObjectIdentifier._generateClassInfosForObjCClassStructurePointerTypes]
//   - [VMUObjectIdentifier._isUnrealizedObjCClassRecursionDepth]
//   - [VMUObjectIdentifier._isValidInstanceLengthExpectedLength]
//   - [VMUObjectIdentifier._isaPointerRefersToVTableRemoteAddressSymbolSymbolNameOut]
//   - [VMUObjectIdentifier._loadSwiftAsyncTaskAndSlabRecognitionInfo]
//   - [VMUObjectIdentifier._populateSwiftABIVariables]
//   - [VMUObjectIdentifier._populateSwiftReflectionInfo]
//   - [VMUObjectIdentifier._remoteAddressIsOKtoRead]
//   - [VMUObjectIdentifier._returnFaultedClassOfType]
//   - [VMUObjectIdentifier._scanner]
//   - [VMUObjectIdentifier._symbolicator]
//   - [VMUObjectIdentifier.AddressOfSymbolInLibrary]
//   - [VMUObjectIdentifier.AutoreleasePoolPageLayout]
//   - [VMUObjectIdentifier.BuildIsaToObjectLabelHandlerMap]
//   - [VMUObjectIdentifier.BuildOriginalMetaclassMap]
//   - [VMUObjectIdentifier.ClassInfoForCFTypeInstanceLengthRemoteAddress]
//   - [VMUObjectIdentifier.ClassInfoForMemoryLength]
//   - [VMUObjectIdentifier.ClassInfoForMemoryLengthRemoteAddress]
//   - [VMUObjectIdentifier.ClassInfoForNonobjectMemoryLength]
//   - [VMUObjectIdentifier.ClassInfoForObjCClassStructurePointerType]
//   - [VMUObjectIdentifier.ClassInfoForObjectWithRange]
//   - [VMUObjectIdentifier.ClassInfoIndexForObjCClassStructurePointerType]
//   - [VMUObjectIdentifier.ClassInfoWithNonobjectTypeBinaryPath]
//   - [VMUObjectIdentifier.ClassInfoWithNonobjectTypeBinaryPathReturnedClassInfoIndex]
//   - [VMUObjectIdentifier.ClassNameForTaggedPointer]
//   - [VMUObjectIdentifier.CountFromPointerInAutoreleasePool]
//   - [VMUObjectIdentifier.CreateAutoreleasePoolPageLayout]
//   - [VMUObjectIdentifier.Destroy_libSwiftRemoteMirror]
//   - [VMUObjectIdentifier.EnumerateAllClassInfosWithBlock]
//   - [VMUObjectIdentifier.EnumerateRealizedClassInfosWithBlock]
//   - [VMUObjectIdentifier.FigBaseObjectFinalizeAddress]
//   - [VMUObjectIdentifier.FindCFTypes]
//   - [VMUObjectIdentifier.FindCFTypes_version1]
//   - [VMUObjectIdentifier.FindCFTypes_version2]
//   - [VMUObjectIdentifier.FindFutureClasses]
//   - [VMUObjectIdentifier.FindObjCAndSwiftClasses]
//   - [VMUObjectIdentifier.FlushRemoteMirrorMemoryCache]
//   - [VMUObjectIdentifier.FormattedDateLabel]
//   - [VMUObjectIdentifier.HasSwiftContent]
//   - [VMUObjectIdentifier.HasSwiftReflection]
//   - [VMUObjectIdentifier.IsTaggedPointer]
//   - [VMUObjectIdentifier.LabelForCFBundleLengthRemoteAddress]
//   - [VMUObjectIdentifier.LabelForCStructureWithMemoryLengthRemoteAddressClassInfo]
//   - [VMUObjectIdentifier.LabelForClassDataExtRWLengthRemoteAddress]
//   - [VMUObjectIdentifier.LabelForClassDataROLengthRemoteAddress]
//   - [VMUObjectIdentifier.LabelForClassDataRWLengthRemoteAddress]
//   - [VMUObjectIdentifier.LabelForClassStructureLengthRemoteAddress]
//   - [VMUObjectIdentifier.LabelForCoreMediaFigObjectLengthRemoteAddress]
//   - [VMUObjectIdentifier.LabelForICUUnicodeStringLengthRemoteAddress]
//   - [VMUObjectIdentifier.LabelForItemCount]
//   - [VMUObjectIdentifier.LabelForMallocBlock]
//   - [VMUObjectIdentifier.LabelForMallocBlockUsingHandlerBlock]
//   - [VMUObjectIdentifier.LabelForMemoryLength]
//   - [VMUObjectIdentifier.LabelForMemoryLengthRemoteAddress]
//   - [VMUObjectIdentifier.LabelForMemoryLengthRemoteAddressClassInfo]
//   - [VMUObjectIdentifier.LabelForNSArrayLengthRemoteAddress]
//   - [VMUObjectIdentifier.LabelForNSBundleLengthRemoteAddress]
//   - [VMUObjectIdentifier.LabelForNSCFDataLengthRemoteAddress]
//   - [VMUObjectIdentifier.LabelForNSCFDictionaryLengthRemoteAddress]
//   - [VMUObjectIdentifier.LabelForNSCFSetLengthRemoteAddress]
//   - [VMUObjectIdentifier.LabelForNSCFStringAtRemoteAddressPrintDetail]
//   - [VMUObjectIdentifier.LabelForNSConcreteAttributedStringLengthRemoteAddress]
//   - [VMUObjectIdentifier.LabelForNSConcreteDataLengthRemoteAddress]
//   - [VMUObjectIdentifier.LabelForNSConcreteHashTableLengthRemoteAddress]
//   - [VMUObjectIdentifier.LabelForNSDateLengthRemoteAddress]
//   - [VMUObjectIdentifier.LabelForNSDictionaryLengthRemoteAddress]
//   - [VMUObjectIdentifier.LabelForNSIndirectTaggedPointerStringLengthRemoteAddress]
//   - [VMUObjectIdentifier.LabelForNSInlineDataLengthRemoteAddress]
//   - [VMUObjectIdentifier.LabelForNSNumberLengthRemoteAddress]
//   - [VMUObjectIdentifier.LabelForNSPathStore2LengthRemoteAddress]
//   - [VMUObjectIdentifier.LabelForNSSetLengthRemoteAddress]
//   - [VMUObjectIdentifier.LabelForNSStringLengthRemoteAddress]
//   - [VMUObjectIdentifier.LabelForNSStringMappedSizeRemoteAddressPrintDetail]
//   - [VMUObjectIdentifier.LabelForNSTaggedPointerStringCStringContainerLengthRemoteAddress]
//   - [VMUObjectIdentifier.LabelForNSURLLengthRemoteAddress]
//   - [VMUObjectIdentifier.LabelForNSXPCConnectionLengthRemoteAddress]
//   - [VMUObjectIdentifier.LabelForNSXPCInterfaceLengthRemoteAddress]
//   - [VMUObjectIdentifier.LabelForOSDispatchMachLengthRemoteAddress]
//   - [VMUObjectIdentifier.LabelForOSDispatchQueueLengthRemoteAddress]
//   - [VMUObjectIdentifier.LabelForOSLogLengthRemoteAddress]
//   - [VMUObjectIdentifier.LabelForOSTransactionLengthRemoteAddress]
//   - [VMUObjectIdentifier.LabelForOSXPCActivityLengthRemoteAddress]
//   - [VMUObjectIdentifier.LabelForOSXPCConnectionLengthRemoteAddress]
//   - [VMUObjectIdentifier.LabelForOSXPCDictionaryLengthRemoteAddress]
//   - [VMUObjectIdentifier.LabelForOSXPCDictionaryStorageNodeLengthRemoteAddress]
//   - [VMUObjectIdentifier.LabelForOSXPCObjectLengthRemoteAddress]
//   - [VMUObjectIdentifier.LabelForOSXPCStringLengthRemoteAddress]
//   - [VMUObjectIdentifier.LabelForObjectOfClassAtOffsetOfObjectWithLength]
//   - [VMUObjectIdentifier.LabelForProtocolLengthRemoteAddress]
//   - [VMUObjectIdentifier.LabelForSwiftContiguousArrayStorageLengthRemoteAddress]
//   - [VMUObjectIdentifier.LabelForSwiftDictionaryStorageLengthRemoteAddress]
//   - [VMUObjectIdentifier.LabelForSwiftSetStorageLengthRemoteAddress]
//   - [VMUObjectIdentifier.LabelForSwiftStringStorageLengthRemoteAddress]
//   - [VMUObjectIdentifier.LabelForSwiftStringStorageLengthRemoteAddressPrintDetail]
//   - [VMUObjectIdentifier.LabelForSwiftStringStorageAtRemoteAddressPrintDetail]
//   - [VMUObjectIdentifier.LabelForTaggedPointer]
//   - [VMUObjectIdentifier.LabelFor_NSActivityAssertionLengthRemoteAddress]
//   - [VMUObjectIdentifier.LabelFor_RBSAssertionDescriptorLengthRemoteAddress]
//   - [VMUObjectIdentifier.LabelFor__NSMallocBlock__LengthRemoteAddress]
//   - [VMUObjectIdentifier.LibobjcSymbolOwner]
//   - [VMUObjectIdentifier.LibswiftCoreSymbolOwner]
//   - [VMUObjectIdentifier.LoadSwiftReflectionLibraries]
//   - [VMUObjectIdentifier.ModuleNameToBinaryPathDict]
//   - [VMUObjectIdentifier.NoLabelForOSXPCObjectLengthRemoteAddress]
//   - [VMUObjectIdentifier.ObjcABI]
//   - [VMUObjectIdentifier.ObjectContentLevel]
//   - [VMUObjectIdentifier.SetObjectContentLevel]
//   - [VMUObjectIdentifier.OriginalMetaclassForObjCClassWithIsa]
//   - [VMUObjectIdentifier.OsMajorMinorVersionString]
//   - [VMUObjectIdentifier.ReadonlyRegionRanges]
//   - [VMUObjectIdentifier.SetReadonlyRegionRanges]
//   - [VMUObjectIdentifier.RealizedClasses]
//   - [VMUObjectIdentifier.Scanner]
//   - [VMUObjectIdentifier.SetupIsaTranslator]
//   - [VMUObjectIdentifier.SwiftConcurrencyDebugAsyncTaskMetadataIsa]
//   - [VMUObjectIdentifier.SwiftConcurrencyDebugAsyncTaskSlabMetadataIsa]
//   - [VMUObjectIdentifier.SwiftMirror]
//   - [VMUObjectIdentifier.SwiftRuntimeInfoPreABI]
//   - [VMUObjectIdentifier.SwiftRuntimeInfoStableABI]
//   - [VMUObjectIdentifier.SymbolForAddress]
//   - [VMUObjectIdentifier.SymbolForRemoteAddress]
//   - [VMUObjectIdentifier.Symbolicator]
//   - [VMUObjectIdentifier.TaggedPointerMask]
//   - [VMUObjectIdentifier.Task]
//   - [VMUObjectIdentifier.TaskIsDriverKit]
//   - [VMUObjectIdentifier.TranslateIsaPointer]
//   - [VMUObjectIdentifier.UniquifyStringLabelStringTypePrintDetail]
//   - [VMUObjectIdentifier.ValidVMRange]
//   - [VMUObjectIdentifier.SetValidVMRange]
//   - [VMUObjectIdentifier.VmuTask]
//   - [VMUObjectIdentifier.InitWithTask]
//   - [VMUObjectIdentifier.InitWithTaskSymbolicator]
//   - [VMUObjectIdentifier.InitWithTaskSymbolicatorScanner]
//   - [VMUObjectIdentifier.InitWithVMUTaskSymbolicatorScanner]
type VMUObjectIdentifier struct {
	objectivec.Object
}

// VMUObjectIdentifierFromID constructs a [VMUObjectIdentifier] from an objc.ID.
func VMUObjectIdentifierFromID(id objc.ID) VMUObjectIdentifier {
	return VMUObjectIdentifier{objectivec.Object{ID: id}}
}

// Ensure VMUObjectIdentifier implements IVMUObjectIdentifier.
var _ IVMUObjectIdentifier = VMUObjectIdentifier{}

// An interface definition for the [VMUObjectIdentifier] class.
//
// # Methods
//
//   - [IVMUObjectIdentifier.CFTypeCount]
//   - [IVMUObjectIdentifier.ObjCclassCount]
//   - [IVMUObjectIdentifier.SwiftClassCount]
//   - [IVMUObjectIdentifier._classInfoForMemoryLengthAtOffsetRemoteAddress]
//   - [IVMUObjectIdentifier._classInfoWithPthreadType]
//   - [IVMUObjectIdentifier._faultClassOfType]
//   - [IVMUObjectIdentifier._findObjCAndSwiftClassesFromClassRecursionDepth]
//   - [IVMUObjectIdentifier._findOffsetsInOSXPCConnectionLength]
//   - [IVMUObjectIdentifier._generateClassInfosForObjCClassStructurePointerTypes]
//   - [IVMUObjectIdentifier._isUnrealizedObjCClassRecursionDepth]
//   - [IVMUObjectIdentifier._isValidInstanceLengthExpectedLength]
//   - [IVMUObjectIdentifier._isaPointerRefersToVTableRemoteAddressSymbolSymbolNameOut]
//   - [IVMUObjectIdentifier._loadSwiftAsyncTaskAndSlabRecognitionInfo]
//   - [IVMUObjectIdentifier._populateSwiftABIVariables]
//   - [IVMUObjectIdentifier._populateSwiftReflectionInfo]
//   - [IVMUObjectIdentifier._remoteAddressIsOKtoRead]
//   - [IVMUObjectIdentifier._returnFaultedClassOfType]
//   - [IVMUObjectIdentifier._scanner]
//   - [IVMUObjectIdentifier._symbolicator]
//   - [IVMUObjectIdentifier.AddressOfSymbolInLibrary]
//   - [IVMUObjectIdentifier.AutoreleasePoolPageLayout]
//   - [IVMUObjectIdentifier.BuildIsaToObjectLabelHandlerMap]
//   - [IVMUObjectIdentifier.BuildOriginalMetaclassMap]
//   - [IVMUObjectIdentifier.ClassInfoForCFTypeInstanceLengthRemoteAddress]
//   - [IVMUObjectIdentifier.ClassInfoForMemoryLength]
//   - [IVMUObjectIdentifier.ClassInfoForMemoryLengthRemoteAddress]
//   - [IVMUObjectIdentifier.ClassInfoForNonobjectMemoryLength]
//   - [IVMUObjectIdentifier.ClassInfoForObjCClassStructurePointerType]
//   - [IVMUObjectIdentifier.ClassInfoForObjectWithRange]
//   - [IVMUObjectIdentifier.ClassInfoIndexForObjCClassStructurePointerType]
//   - [IVMUObjectIdentifier.ClassInfoWithNonobjectTypeBinaryPath]
//   - [IVMUObjectIdentifier.ClassInfoWithNonobjectTypeBinaryPathReturnedClassInfoIndex]
//   - [IVMUObjectIdentifier.ClassNameForTaggedPointer]
//   - [IVMUObjectIdentifier.CountFromPointerInAutoreleasePool]
//   - [IVMUObjectIdentifier.CreateAutoreleasePoolPageLayout]
//   - [IVMUObjectIdentifier.Destroy_libSwiftRemoteMirror]
//   - [IVMUObjectIdentifier.EnumerateAllClassInfosWithBlock]
//   - [IVMUObjectIdentifier.EnumerateRealizedClassInfosWithBlock]
//   - [IVMUObjectIdentifier.FigBaseObjectFinalizeAddress]
//   - [IVMUObjectIdentifier.FindCFTypes]
//   - [IVMUObjectIdentifier.FindCFTypes_version1]
//   - [IVMUObjectIdentifier.FindCFTypes_version2]
//   - [IVMUObjectIdentifier.FindFutureClasses]
//   - [IVMUObjectIdentifier.FindObjCAndSwiftClasses]
//   - [IVMUObjectIdentifier.FlushRemoteMirrorMemoryCache]
//   - [IVMUObjectIdentifier.FormattedDateLabel]
//   - [IVMUObjectIdentifier.HasSwiftContent]
//   - [IVMUObjectIdentifier.HasSwiftReflection]
//   - [IVMUObjectIdentifier.IsTaggedPointer]
//   - [IVMUObjectIdentifier.LabelForCFBundleLengthRemoteAddress]
//   - [IVMUObjectIdentifier.LabelForCStructureWithMemoryLengthRemoteAddressClassInfo]
//   - [IVMUObjectIdentifier.LabelForClassDataExtRWLengthRemoteAddress]
//   - [IVMUObjectIdentifier.LabelForClassDataROLengthRemoteAddress]
//   - [IVMUObjectIdentifier.LabelForClassDataRWLengthRemoteAddress]
//   - [IVMUObjectIdentifier.LabelForClassStructureLengthRemoteAddress]
//   - [IVMUObjectIdentifier.LabelForCoreMediaFigObjectLengthRemoteAddress]
//   - [IVMUObjectIdentifier.LabelForICUUnicodeStringLengthRemoteAddress]
//   - [IVMUObjectIdentifier.LabelForItemCount]
//   - [IVMUObjectIdentifier.LabelForMallocBlock]
//   - [IVMUObjectIdentifier.LabelForMallocBlockUsingHandlerBlock]
//   - [IVMUObjectIdentifier.LabelForMemoryLength]
//   - [IVMUObjectIdentifier.LabelForMemoryLengthRemoteAddress]
//   - [IVMUObjectIdentifier.LabelForMemoryLengthRemoteAddressClassInfo]
//   - [IVMUObjectIdentifier.LabelForNSArrayLengthRemoteAddress]
//   - [IVMUObjectIdentifier.LabelForNSBundleLengthRemoteAddress]
//   - [IVMUObjectIdentifier.LabelForNSCFDataLengthRemoteAddress]
//   - [IVMUObjectIdentifier.LabelForNSCFDictionaryLengthRemoteAddress]
//   - [IVMUObjectIdentifier.LabelForNSCFSetLengthRemoteAddress]
//   - [IVMUObjectIdentifier.LabelForNSCFStringAtRemoteAddressPrintDetail]
//   - [IVMUObjectIdentifier.LabelForNSConcreteAttributedStringLengthRemoteAddress]
//   - [IVMUObjectIdentifier.LabelForNSConcreteDataLengthRemoteAddress]
//   - [IVMUObjectIdentifier.LabelForNSConcreteHashTableLengthRemoteAddress]
//   - [IVMUObjectIdentifier.LabelForNSDateLengthRemoteAddress]
//   - [IVMUObjectIdentifier.LabelForNSDictionaryLengthRemoteAddress]
//   - [IVMUObjectIdentifier.LabelForNSIndirectTaggedPointerStringLengthRemoteAddress]
//   - [IVMUObjectIdentifier.LabelForNSInlineDataLengthRemoteAddress]
//   - [IVMUObjectIdentifier.LabelForNSNumberLengthRemoteAddress]
//   - [IVMUObjectIdentifier.LabelForNSPathStore2LengthRemoteAddress]
//   - [IVMUObjectIdentifier.LabelForNSSetLengthRemoteAddress]
//   - [IVMUObjectIdentifier.LabelForNSStringLengthRemoteAddress]
//   - [IVMUObjectIdentifier.LabelForNSStringMappedSizeRemoteAddressPrintDetail]
//   - [IVMUObjectIdentifier.LabelForNSTaggedPointerStringCStringContainerLengthRemoteAddress]
//   - [IVMUObjectIdentifier.LabelForNSURLLengthRemoteAddress]
//   - [IVMUObjectIdentifier.LabelForNSXPCConnectionLengthRemoteAddress]
//   - [IVMUObjectIdentifier.LabelForNSXPCInterfaceLengthRemoteAddress]
//   - [IVMUObjectIdentifier.LabelForOSDispatchMachLengthRemoteAddress]
//   - [IVMUObjectIdentifier.LabelForOSDispatchQueueLengthRemoteAddress]
//   - [IVMUObjectIdentifier.LabelForOSLogLengthRemoteAddress]
//   - [IVMUObjectIdentifier.LabelForOSTransactionLengthRemoteAddress]
//   - [IVMUObjectIdentifier.LabelForOSXPCActivityLengthRemoteAddress]
//   - [IVMUObjectIdentifier.LabelForOSXPCConnectionLengthRemoteAddress]
//   - [IVMUObjectIdentifier.LabelForOSXPCDictionaryLengthRemoteAddress]
//   - [IVMUObjectIdentifier.LabelForOSXPCDictionaryStorageNodeLengthRemoteAddress]
//   - [IVMUObjectIdentifier.LabelForOSXPCObjectLengthRemoteAddress]
//   - [IVMUObjectIdentifier.LabelForOSXPCStringLengthRemoteAddress]
//   - [IVMUObjectIdentifier.LabelForObjectOfClassAtOffsetOfObjectWithLength]
//   - [IVMUObjectIdentifier.LabelForProtocolLengthRemoteAddress]
//   - [IVMUObjectIdentifier.LabelForSwiftContiguousArrayStorageLengthRemoteAddress]
//   - [IVMUObjectIdentifier.LabelForSwiftDictionaryStorageLengthRemoteAddress]
//   - [IVMUObjectIdentifier.LabelForSwiftSetStorageLengthRemoteAddress]
//   - [IVMUObjectIdentifier.LabelForSwiftStringStorageLengthRemoteAddress]
//   - [IVMUObjectIdentifier.LabelForSwiftStringStorageLengthRemoteAddressPrintDetail]
//   - [IVMUObjectIdentifier.LabelForSwiftStringStorageAtRemoteAddressPrintDetail]
//   - [IVMUObjectIdentifier.LabelForTaggedPointer]
//   - [IVMUObjectIdentifier.LabelFor_NSActivityAssertionLengthRemoteAddress]
//   - [IVMUObjectIdentifier.LabelFor_RBSAssertionDescriptorLengthRemoteAddress]
//   - [IVMUObjectIdentifier.LabelFor__NSMallocBlock__LengthRemoteAddress]
//   - [IVMUObjectIdentifier.LibobjcSymbolOwner]
//   - [IVMUObjectIdentifier.LibswiftCoreSymbolOwner]
//   - [IVMUObjectIdentifier.LoadSwiftReflectionLibraries]
//   - [IVMUObjectIdentifier.ModuleNameToBinaryPathDict]
//   - [IVMUObjectIdentifier.NoLabelForOSXPCObjectLengthRemoteAddress]
//   - [IVMUObjectIdentifier.ObjcABI]
//   - [IVMUObjectIdentifier.ObjectContentLevel]
//   - [IVMUObjectIdentifier.SetObjectContentLevel]
//   - [IVMUObjectIdentifier.OriginalMetaclassForObjCClassWithIsa]
//   - [IVMUObjectIdentifier.OsMajorMinorVersionString]
//   - [IVMUObjectIdentifier.ReadonlyRegionRanges]
//   - [IVMUObjectIdentifier.SetReadonlyRegionRanges]
//   - [IVMUObjectIdentifier.RealizedClasses]
//   - [IVMUObjectIdentifier.Scanner]
//   - [IVMUObjectIdentifier.SetupIsaTranslator]
//   - [IVMUObjectIdentifier.SwiftConcurrencyDebugAsyncTaskMetadataIsa]
//   - [IVMUObjectIdentifier.SwiftConcurrencyDebugAsyncTaskSlabMetadataIsa]
//   - [IVMUObjectIdentifier.SwiftMirror]
//   - [IVMUObjectIdentifier.SwiftRuntimeInfoPreABI]
//   - [IVMUObjectIdentifier.SwiftRuntimeInfoStableABI]
//   - [IVMUObjectIdentifier.SymbolForAddress]
//   - [IVMUObjectIdentifier.SymbolForRemoteAddress]
//   - [IVMUObjectIdentifier.Symbolicator]
//   - [IVMUObjectIdentifier.TaggedPointerMask]
//   - [IVMUObjectIdentifier.Task]
//   - [IVMUObjectIdentifier.TaskIsDriverKit]
//   - [IVMUObjectIdentifier.TranslateIsaPointer]
//   - [IVMUObjectIdentifier.UniquifyStringLabelStringTypePrintDetail]
//   - [IVMUObjectIdentifier.ValidVMRange]
//   - [IVMUObjectIdentifier.SetValidVMRange]
//   - [IVMUObjectIdentifier.VmuTask]
//   - [IVMUObjectIdentifier.InitWithTask]
//   - [IVMUObjectIdentifier.InitWithTaskSymbolicator]
//   - [IVMUObjectIdentifier.InitWithTaskSymbolicatorScanner]
//   - [IVMUObjectIdentifier.InitWithVMUTaskSymbolicatorScanner]
type IVMUObjectIdentifier interface {
	objectivec.IObject

	// Topic: Methods

	CFTypeCount() uint64
	ObjCclassCount() uint64
	SwiftClassCount() uint64
	_classInfoForMemoryLengthAtOffsetRemoteAddress(memory unsafe.Pointer, length uint64, offset uint64, address uint64) objectivec.IObject
	_classInfoWithPthreadType(type_ objectivec.IObject) objectivec.IObject
	_faultClassOfType(class uint64, type_ uint32)
	_findObjCAndSwiftClassesFromClassRecursionDepth(class uint64, depth uint32)
	_findOffsetsInOSXPCConnectionLength(oSXPCConnection unsafe.Pointer, length uint64)
	_generateClassInfosForObjCClassStructurePointerTypes()
	_isUnrealizedObjCClassRecursionDepth(cClass uint64, depth uint32) bool
	_isValidInstanceLengthExpectedLength(length uint64, length2 uint64) bool
	_isaPointerRefersToVTableRemoteAddressSymbolSymbolNameOut(vTable uint64, address uint64, symbol CSTypeRef, out *int8) bool
	_loadSwiftAsyncTaskAndSlabRecognitionInfo()
	_populateSwiftABIVariables()
	_populateSwiftReflectionInfo(info DummyVMUSwiftReflectionContextRef) int32
	_remoteAddressIsOKtoRead(read uint64) bool
	_returnFaultedClassOfType(class uint64, type_ uint32) objectivec.IObject
	_scanner() objectivec.IObject
	_symbolicator() CSTypeRef
	AddressOfSymbolInLibrary(symbol string, library string) uint64
	AutoreleasePoolPageLayout() *VMUAutoreleasePoolPageLayout
	BuildIsaToObjectLabelHandlerMap()
	BuildOriginalMetaclassMap()
	ClassInfoForCFTypeInstanceLengthRemoteAddress(instance unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	ClassInfoForMemoryLength(memory unsafe.Pointer, length uint64) objectivec.IObject
	ClassInfoForMemoryLengthRemoteAddress(memory unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	ClassInfoForNonobjectMemoryLength(memory unsafe.Pointer, length uint64) objectivec.IObject
	ClassInfoForObjCClassStructurePointerType(type_ uint32) objectivec.IObject
	ClassInfoForObjectWithRange(range_ VMURange) objectivec.IObject
	ClassInfoIndexForObjCClassStructurePointerType(type_ uint32) uint32
	ClassInfoWithNonobjectTypeBinaryPath(type_ objectivec.IObject, path objectivec.IObject) objectivec.IObject
	ClassInfoWithNonobjectTypeBinaryPathReturnedClassInfoIndex(type_ objectivec.IObject, path objectivec.IObject, index *uint32) objectivec.IObject
	ClassNameForTaggedPointer(pointer unsafe.Pointer) objectivec.IObject
	CountFromPointerInAutoreleasePool(pool unsafe.Pointer) uint64
	CreateAutoreleasePoolPageLayout() *VMUAutoreleasePoolPageLayout
	Destroy_libSwiftRemoteMirror()
	EnumerateAllClassInfosWithBlock(block VoidHandler)
	EnumerateRealizedClassInfosWithBlock(block VoidHandler)
	FigBaseObjectFinalizeAddress() uint64
	FindCFTypes()
	FindCFTypes_version1()
	FindCFTypes_version2()
	FindFutureClasses()
	FindObjCAndSwiftClasses()
	FlushRemoteMirrorMemoryCache()
	FormattedDateLabel(label objectivec.IObject) objectivec.IObject
	HasSwiftContent() bool
	HasSwiftReflection() bool
	IsTaggedPointer(pointer unsafe.Pointer) bool
	LabelForCFBundleLengthRemoteAddress(cFBundle unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	LabelForCStructureWithMemoryLengthRemoteAddressClassInfo(memory unsafe.Pointer, length uint64, address uint64, info objectivec.IObject) objectivec.IObject
	LabelForClassDataExtRWLengthRemoteAddress(rw unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	LabelForClassDataROLengthRemoteAddress(ro unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	LabelForClassDataRWLengthRemoteAddress(rw unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	LabelForClassStructureLengthRemoteAddress(structure unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	LabelForCoreMediaFigObjectLengthRemoteAddress(object unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	LabelForICUUnicodeStringLengthRemoteAddress(string_ unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	LabelForItemCount(count int64) objectivec.IObject
	LabelForMallocBlock(block VMURange) objectivec.IObject
	LabelForMallocBlockUsingHandlerBlock(block VMURange, block2 VoidHandler) objectivec.IObject
	LabelForMemoryLength(memory unsafe.Pointer, length uint64) objectivec.IObject
	LabelForMemoryLengthRemoteAddress(memory unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	LabelForMemoryLengthRemoteAddressClassInfo(memory unsafe.Pointer, length uint64, address uint64, info objectivec.IObject) objectivec.IObject
	LabelForNSArrayLengthRemoteAddress(nSArray unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	LabelForNSBundleLengthRemoteAddress(nSBundle unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	LabelForNSCFDataLengthRemoteAddress(nSCFData unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	LabelForNSCFDictionaryLengthRemoteAddress(nSCFDictionary unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	LabelForNSCFSetLengthRemoteAddress(nSCFSet unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	LabelForNSCFStringAtRemoteAddressPrintDetail(address uint64, detail bool) objectivec.IObject
	LabelForNSConcreteAttributedStringLengthRemoteAddress(string_ unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	LabelForNSConcreteDataLengthRemoteAddress(data unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	LabelForNSConcreteHashTableLengthRemoteAddress(table unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	LabelForNSDateLengthRemoteAddress(nSDate unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	LabelForNSDictionaryLengthRemoteAddress(nSDictionary unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	LabelForNSIndirectTaggedPointerStringLengthRemoteAddress(string_ unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	LabelForNSInlineDataLengthRemoteAddress(data unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	LabelForNSNumberLengthRemoteAddress(nSNumber unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	LabelForNSPathStore2LengthRemoteAddress(store2 unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	LabelForNSSetLengthRemoteAddress(nSSet unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	LabelForNSStringLengthRemoteAddress(nSString unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	LabelForNSStringMappedSizeRemoteAddressPrintDetail(nSString unsafe.Pointer, size uint64, address uint64, detail bool) objectivec.IObject
	LabelForNSTaggedPointerStringCStringContainerLengthRemoteAddress(container unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	LabelForNSURLLengthRemoteAddress(nsurl unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	LabelForNSXPCConnectionLengthRemoteAddress(nSXPCConnection unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	LabelForNSXPCInterfaceLengthRemoteAddress(nSXPCInterface unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	LabelForOSDispatchMachLengthRemoteAddress(mach unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	LabelForOSDispatchQueueLengthRemoteAddress(queue unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	LabelForOSLogLengthRemoteAddress(oSLog unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	LabelForOSTransactionLengthRemoteAddress(oSTransaction unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	LabelForOSXPCActivityLengthRemoteAddress(oSXPCActivity unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	LabelForOSXPCConnectionLengthRemoteAddress(oSXPCConnection unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	LabelForOSXPCDictionaryLengthRemoteAddress(oSXPCDictionary unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	LabelForOSXPCDictionaryStorageNodeLengthRemoteAddress(node unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	LabelForOSXPCObjectLengthRemoteAddress(oSXPCObject unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	LabelForOSXPCStringLengthRemoteAddress(oSXPCString unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	LabelForObjectOfClassAtOffsetOfObjectWithLength(class objectivec.IObject, offset uint32, object unsafe.Pointer, length uint64) objectivec.IObject
	LabelForProtocolLengthRemoteAddress(protocol_ unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	LabelForSwiftContiguousArrayStorageLengthRemoteAddress(storage unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	LabelForSwiftDictionaryStorageLengthRemoteAddress(storage unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	LabelForSwiftSetStorageLengthRemoteAddress(storage unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	LabelForSwiftStringStorageLengthRemoteAddress(storage unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	LabelForSwiftStringStorageLengthRemoteAddressPrintDetail(storage unsafe.Pointer, length uint64, address uint64, detail bool) objectivec.IObject
	LabelForSwiftStringStorageAtRemoteAddressPrintDetail(address uint64, detail bool) objectivec.IObject
	LabelForTaggedPointer(pointer unsafe.Pointer) objectivec.IObject
	LabelFor_NSActivityAssertionLengthRemoteAddress(assertion unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	LabelFor_RBSAssertionDescriptorLengthRemoteAddress(descriptor unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	LabelFor__NSMallocBlock__LengthRemoteAddress(block__ unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	LibobjcSymbolOwner() CSTypeRef
	LibswiftCoreSymbolOwner() CSTypeRef
	LoadSwiftReflectionLibraries()
	ModuleNameToBinaryPathDict() foundation.INSDictionary
	NoLabelForOSXPCObjectLengthRemoteAddress(oSXPCObject unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	ObjcABI() uint32
	ObjectContentLevel() uint32
	SetObjectContentLevel(value uint32)
	OriginalMetaclassForObjCClassWithIsa(isa uint64) uint64
	OsMajorMinorVersionString() objectivec.IObject
	ReadonlyRegionRanges() IVMURangeArray
	SetReadonlyRegionRanges(value IVMURangeArray)
	RealizedClasses() IVMUClassInfoMap
	Scanner() IVMUTaskMemoryScanner
	SetupIsaTranslator()
	SwiftConcurrencyDebugAsyncTaskMetadataIsa() uint64
	SwiftConcurrencyDebugAsyncTaskSlabMetadataIsa() uint64
	SwiftMirror() unsafe.Pointer
	SwiftRuntimeInfoPreABI() IVMUSwiftRuntimeInfo
	SwiftRuntimeInfoStableABI() IVMUSwiftRuntimeInfo
	SymbolForAddress(address uint64) CSTypeRef
	SymbolForRemoteAddress(address uint64) objectivec.IObject
	Symbolicator() CSTypeRef
	TaggedPointerMask() uint64
	Task() uint32
	TaskIsDriverKit() bool
	TranslateIsaPointer(pointer uint64) uint64
	UniquifyStringLabelStringTypePrintDetail(label objectivec.IObject, type_ int32, detail bool) objectivec.IObject
	ValidVMRange() VMURange
	SetValidVMRange(value VMURange)
	VmuTask() IVMUTask
	InitWithTask(task uint32) VMUObjectIdentifier
	InitWithTaskSymbolicator(task uint32, symbolicator CSTypeRef) VMUObjectIdentifier
	InitWithTaskSymbolicatorScanner(task uint32, symbolicator CSTypeRef, scanner objectivec.IObject) VMUObjectIdentifier
	InitWithVMUTaskSymbolicatorScanner(vMUTask objectivec.IObject, symbolicator CSTypeRef, scanner objectivec.IObject) VMUObjectIdentifier
}

// Init initializes the instance.
func (v VMUObjectIdentifier) Init() VMUObjectIdentifier {
	rv := objc.SendIfResponds[VMUObjectIdentifier](v.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (v VMUObjectIdentifier) Autorelease() VMUObjectIdentifier {
	rv := objc.SendIfResponds[VMUObjectIdentifier](v.ID, objc.Sel("autorelease"))
	return rv
}

// NewVMUObjectIdentifier creates a new VMUObjectIdentifier instance.
func NewVMUObjectIdentifier() VMUObjectIdentifier {
	class := getVMUObjectIdentifierClass()
	rv := objc.SendIfResponds[VMUObjectIdentifier](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewVMUObjectIdentifierWithTask(task uint32) VMUObjectIdentifier {
	instance := getVMUObjectIdentifierClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithTask:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUObjectIdentifier{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithTask:"), task)
	return VMUObjectIdentifierFromID(rv)
}

func NewVMUObjectIdentifierWithTaskSymbolicator(task uint32, symbolicator CSTypeRef) VMUObjectIdentifier {
	instance := getVMUObjectIdentifierClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithTask:symbolicator:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUObjectIdentifier{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithTask:symbolicator:"), task, symbolicator)
	return VMUObjectIdentifierFromID(rv)
}

func NewVMUObjectIdentifierWithTaskSymbolicatorScanner(task uint32, symbolicator CSTypeRef, scanner objectivec.IObject) VMUObjectIdentifier {
	instance := getVMUObjectIdentifierClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithTask:symbolicator:scanner:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUObjectIdentifier{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithTask:symbolicator:scanner:"), task, symbolicator, scanner)
	return VMUObjectIdentifierFromID(rv)
}

func NewVMUObjectIdentifierWithVMUTaskSymbolicatorScanner(vMUTask objectivec.IObject, symbolicator CSTypeRef, scanner objectivec.IObject) VMUObjectIdentifier {
	instance := getVMUObjectIdentifierClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithVMUTask:symbolicator:scanner:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUObjectIdentifier{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithVMUTask:symbolicator:scanner:"), vMUTask, symbolicator, scanner)
	return VMUObjectIdentifierFromID(rv)
}

func (v VMUObjectIdentifier) CFTypeCount() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("CFTypeCount"))
	return rv
}
func (v VMUObjectIdentifier) ObjCclassCount() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("ObjCclassCount"))
	return rv
}
func (v VMUObjectIdentifier) SwiftClassCount() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("SwiftClassCount"))
	return rv
}
func (v VMUObjectIdentifier) _classInfoForMemoryLengthAtOffsetRemoteAddress(memory unsafe.Pointer, length uint64, offset uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_classInfoForMemory:length:atOffset:remoteAddress:"), memory, length, offset, address)
	return objectivec.Object{ID: rv}
}

// ClassInfoForMemoryLengthAtOffsetRemoteAddress is an exported wrapper for the private method _classInfoForMemoryLengthAtOffsetRemoteAddress.
func (v VMUObjectIdentifier) ClassInfoForMemoryLengthAtOffsetRemoteAddress(memory unsafe.Pointer, length uint64, offset uint64, address uint64) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_classInfoForMemory:length:atOffset:remoteAddress:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_classInfoForMemory:length:atOffset:remoteAddress:"}
		return nil, err
	}
	return v._classInfoForMemoryLengthAtOffsetRemoteAddress(memory, length, offset, address), nil
}

// CanClassInfoForMemoryLengthAtOffsetRemoteAddress reports whether the receiver responds to the private selector _classInfoForMemory:length:atOffset:remoteAddress:.
func (v VMUObjectIdentifier) CanClassInfoForMemoryLengthAtOffsetRemoteAddress() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_classInfoForMemory:length:atOffset:remoteAddress:"))
}
func (v VMUObjectIdentifier) _classInfoWithPthreadType(type_ objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_classInfoWithPthreadType:"), type_)
	return objectivec.Object{ID: rv}
}

// ClassInfoWithPthreadType is an exported wrapper for the private method _classInfoWithPthreadType.
func (v VMUObjectIdentifier) ClassInfoWithPthreadType(type_ objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_classInfoWithPthreadType:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_classInfoWithPthreadType:"}
		return nil, err
	}
	return v._classInfoWithPthreadType(type_), nil
}

// CanClassInfoWithPthreadType reports whether the receiver responds to the private selector _classInfoWithPthreadType:.
func (v VMUObjectIdentifier) CanClassInfoWithPthreadType() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_classInfoWithPthreadType:"))
}
func (v VMUObjectIdentifier) _faultClassOfType(class uint64, type_ uint32) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_faultClass:ofType:"), class, type_)
}

// FaultClassOfType is an exported wrapper for the private method _faultClassOfType.
func (v VMUObjectIdentifier) FaultClassOfType(class uint64, type_ uint32) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_faultClass:ofType:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_faultClass:ofType:"}
		return err
	}
	v._faultClassOfType(class, type_)
	return nil
}

// CanFaultClassOfType reports whether the receiver responds to the private selector _faultClass:ofType:.
func (v VMUObjectIdentifier) CanFaultClassOfType() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_faultClass:ofType:"))
}
func (v VMUObjectIdentifier) _findObjCAndSwiftClassesFromClassRecursionDepth(class uint64, depth uint32) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_findObjCAndSwiftClassesFromClass:recursionDepth:"), class, depth)
}

// FindObjCAndSwiftClassesFromClassRecursionDepth is an exported wrapper for the private method _findObjCAndSwiftClassesFromClassRecursionDepth.
func (v VMUObjectIdentifier) FindObjCAndSwiftClassesFromClassRecursionDepth(class uint64, depth uint32) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_findObjCAndSwiftClassesFromClass:recursionDepth:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_findObjCAndSwiftClassesFromClass:recursionDepth:"}
		return err
	}
	v._findObjCAndSwiftClassesFromClassRecursionDepth(class, depth)
	return nil
}

// CanFindObjCAndSwiftClassesFromClassRecursionDepth reports whether the receiver responds to the private selector _findObjCAndSwiftClassesFromClass:recursionDepth:.
func (v VMUObjectIdentifier) CanFindObjCAndSwiftClassesFromClassRecursionDepth() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_findObjCAndSwiftClassesFromClass:recursionDepth:"))
}
func (v VMUObjectIdentifier) _findOffsetsInOSXPCConnectionLength(oSXPCConnection unsafe.Pointer, length uint64) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_findOffsetsInOSXPCConnection:length:"), oSXPCConnection, length)
}

// FindOffsetsInOSXPCConnectionLength is an exported wrapper for the private method _findOffsetsInOSXPCConnectionLength.
func (v VMUObjectIdentifier) FindOffsetsInOSXPCConnectionLength(oSXPCConnection unsafe.Pointer, length uint64) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_findOffsetsInOSXPCConnection:length:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_findOffsetsInOSXPCConnection:length:"}
		return err
	}
	v._findOffsetsInOSXPCConnectionLength(oSXPCConnection, length)
	return nil
}

// CanFindOffsetsInOSXPCConnectionLength reports whether the receiver responds to the private selector _findOffsetsInOSXPCConnection:length:.
func (v VMUObjectIdentifier) CanFindOffsetsInOSXPCConnectionLength() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_findOffsetsInOSXPCConnection:length:"))
}
func (v VMUObjectIdentifier) _generateClassInfosForObjCClassStructurePointerTypes() {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_generateClassInfosForObjCClassStructurePointerTypes"))
}

// GenerateClassInfosForObjCClassStructurePointerTypes is an exported wrapper for the private method _generateClassInfosForObjCClassStructurePointerTypes.
func (v VMUObjectIdentifier) GenerateClassInfosForObjCClassStructurePointerTypes() error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_generateClassInfosForObjCClassStructurePointerTypes")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_generateClassInfosForObjCClassStructurePointerTypes"}
		return err
	}
	v._generateClassInfosForObjCClassStructurePointerTypes()
	return nil
}

// CanGenerateClassInfosForObjCClassStructurePointerTypes reports whether the receiver responds to the private selector _generateClassInfosForObjCClassStructurePointerTypes.
func (v VMUObjectIdentifier) CanGenerateClassInfosForObjCClassStructurePointerTypes() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_generateClassInfosForObjCClassStructurePointerTypes"))
}
func (v VMUObjectIdentifier) _isUnrealizedObjCClassRecursionDepth(cClass uint64, depth uint32) bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("_isUnrealizedObjCClass:recursionDepth:"), cClass, depth)
	return rv
}

// IsUnrealizedObjCClassRecursionDepth is an exported wrapper for the private method _isUnrealizedObjCClassRecursionDepth.
func (v VMUObjectIdentifier) IsUnrealizedObjCClassRecursionDepth(cClass uint64, depth uint32) (bool, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_isUnrealizedObjCClass:recursionDepth:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_isUnrealizedObjCClass:recursionDepth:"}
		return false, err
	}
	return v._isUnrealizedObjCClassRecursionDepth(cClass, depth), nil
}

// CanIsUnrealizedObjCClassRecursionDepth reports whether the receiver responds to the private selector _isUnrealizedObjCClass:recursionDepth:.
func (v VMUObjectIdentifier) CanIsUnrealizedObjCClassRecursionDepth() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_isUnrealizedObjCClass:recursionDepth:"))
}
func (v VMUObjectIdentifier) _isValidInstanceLengthExpectedLength(length uint64, length2 uint64) bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("_isValidInstanceLength:expectedLength:"), length, length2)
	return rv
}

// IsValidInstanceLengthExpectedLength is an exported wrapper for the private method _isValidInstanceLengthExpectedLength.
func (v VMUObjectIdentifier) IsValidInstanceLengthExpectedLength(length uint64, length2 uint64) (bool, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_isValidInstanceLength:expectedLength:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_isValidInstanceLength:expectedLength:"}
		return false, err
	}
	return v._isValidInstanceLengthExpectedLength(length, length2), nil
}

// CanIsValidInstanceLengthExpectedLength reports whether the receiver responds to the private selector _isValidInstanceLength:expectedLength:.
func (v VMUObjectIdentifier) CanIsValidInstanceLengthExpectedLength() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_isValidInstanceLength:expectedLength:"))
}
func (v VMUObjectIdentifier) _isaPointerRefersToVTableRemoteAddressSymbolSymbolNameOut(vTable uint64, address uint64, symbol CSTypeRef, out *int8) bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("_isaPointerRefersToVTable:remoteAddress:symbol:symbolNameOut:"), vTable, address, symbol, out)
	return rv
}

// IsaPointerRefersToVTableRemoteAddressSymbolSymbolNameOut is an exported wrapper for the private method _isaPointerRefersToVTableRemoteAddressSymbolSymbolNameOut.
func (v VMUObjectIdentifier) IsaPointerRefersToVTableRemoteAddressSymbolSymbolNameOut(vTable uint64, address uint64, symbol CSTypeRef, out *int8) (bool, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_isaPointerRefersToVTable:remoteAddress:symbol:symbolNameOut:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_isaPointerRefersToVTable:remoteAddress:symbol:symbolNameOut:"}
		return false, err
	}
	return v._isaPointerRefersToVTableRemoteAddressSymbolSymbolNameOut(vTable, address, symbol, out), nil
}

// CanIsaPointerRefersToVTableRemoteAddressSymbolSymbolNameOut reports whether the receiver responds to the private selector _isaPointerRefersToVTable:remoteAddress:symbol:symbolNameOut:.
func (v VMUObjectIdentifier) CanIsaPointerRefersToVTableRemoteAddressSymbolSymbolNameOut() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_isaPointerRefersToVTable:remoteAddress:symbol:symbolNameOut:"))
}
func (v VMUObjectIdentifier) _loadSwiftAsyncTaskAndSlabRecognitionInfo() {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_loadSwiftAsyncTaskAndSlabRecognitionInfo"))
}

// LoadSwiftAsyncTaskAndSlabRecognitionInfo is an exported wrapper for the private method _loadSwiftAsyncTaskAndSlabRecognitionInfo.
func (v VMUObjectIdentifier) LoadSwiftAsyncTaskAndSlabRecognitionInfo() error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_loadSwiftAsyncTaskAndSlabRecognitionInfo")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_loadSwiftAsyncTaskAndSlabRecognitionInfo"}
		return err
	}
	v._loadSwiftAsyncTaskAndSlabRecognitionInfo()
	return nil
}

// CanLoadSwiftAsyncTaskAndSlabRecognitionInfo reports whether the receiver responds to the private selector _loadSwiftAsyncTaskAndSlabRecognitionInfo.
func (v VMUObjectIdentifier) CanLoadSwiftAsyncTaskAndSlabRecognitionInfo() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_loadSwiftAsyncTaskAndSlabRecognitionInfo"))
}
func (v VMUObjectIdentifier) _populateSwiftABIVariables() {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_populateSwiftABIVariables"))
}

// PopulateSwiftABIVariables is an exported wrapper for the private method _populateSwiftABIVariables.
func (v VMUObjectIdentifier) PopulateSwiftABIVariables() error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_populateSwiftABIVariables")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_populateSwiftABIVariables"}
		return err
	}
	v._populateSwiftABIVariables()
	return nil
}

// CanPopulateSwiftABIVariables reports whether the receiver responds to the private selector _populateSwiftABIVariables.
func (v VMUObjectIdentifier) CanPopulateSwiftABIVariables() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_populateSwiftABIVariables"))
}
func (v VMUObjectIdentifier) _populateSwiftReflectionInfo(info DummyVMUSwiftReflectionContextRef) int32 {
	rv := objc.SendIfResponds[int32](v.ID, objc.Sel("_populateSwiftReflectionInfo:"), info)
	return rv
}

// PopulateSwiftReflectionInfo is an exported wrapper for the private method _populateSwiftReflectionInfo.
func (v VMUObjectIdentifier) PopulateSwiftReflectionInfo(info DummyVMUSwiftReflectionContextRef) (int32, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_populateSwiftReflectionInfo:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_populateSwiftReflectionInfo:"}
		return 0, err
	}
	return v._populateSwiftReflectionInfo(info), nil
}

// CanPopulateSwiftReflectionInfo reports whether the receiver responds to the private selector _populateSwiftReflectionInfo:.
func (v VMUObjectIdentifier) CanPopulateSwiftReflectionInfo() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_populateSwiftReflectionInfo:"))
}
func (v VMUObjectIdentifier) _remoteAddressIsOKtoRead(read uint64) bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("_remoteAddressIsOKtoRead:"), read)
	return rv
}

// RemoteAddressIsOKtoRead is an exported wrapper for the private method _remoteAddressIsOKtoRead.
func (v VMUObjectIdentifier) RemoteAddressIsOKtoRead(read uint64) (bool, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_remoteAddressIsOKtoRead:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_remoteAddressIsOKtoRead:"}
		return false, err
	}
	return v._remoteAddressIsOKtoRead(read), nil
}

// CanRemoteAddressIsOKtoRead reports whether the receiver responds to the private selector _remoteAddressIsOKtoRead:.
func (v VMUObjectIdentifier) CanRemoteAddressIsOKtoRead() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_remoteAddressIsOKtoRead:"))
}
func (v VMUObjectIdentifier) _returnFaultedClassOfType(class uint64, type_ uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_returnFaultedClass:ofType:"), class, type_)
	return objectivec.Object{ID: rv}
}

// ReturnFaultedClassOfType is an exported wrapper for the private method _returnFaultedClassOfType.
func (v VMUObjectIdentifier) ReturnFaultedClassOfType(class uint64, type_ uint32) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_returnFaultedClass:ofType:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_returnFaultedClass:ofType:"}
		return nil, err
	}
	return v._returnFaultedClassOfType(class, type_), nil
}

// CanReturnFaultedClassOfType reports whether the receiver responds to the private selector _returnFaultedClass:ofType:.
func (v VMUObjectIdentifier) CanReturnFaultedClassOfType() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_returnFaultedClass:ofType:"))
}
func (v VMUObjectIdentifier) _scanner() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_scanner"))
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifier) _symbolicator() CSTypeRef {
	rv := objc.SendIfResponds[CSTypeRef](v.ID, objc.Sel("_symbolicator"))
	return CSTypeRef(rv)
}
func (v VMUObjectIdentifier) AddressOfSymbolInLibrary(symbol string, library string) uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("addressOfSymbol:inLibrary:"), unsafe.Pointer(unsafe.StringData(symbol+"\x00")), unsafe.Pointer(unsafe.StringData(library+"\x00")))
	return rv
}
func (v VMUObjectIdentifier) BuildIsaToObjectLabelHandlerMap() {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("buildIsaToObjectLabelHandlerMap"))
}
func (v VMUObjectIdentifier) BuildOriginalMetaclassMap() {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("buildOriginalMetaclassMap"))
}
func (v VMUObjectIdentifier) ClassInfoForCFTypeInstanceLengthRemoteAddress(instance unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("classInfoForCFTypeInstance:length:remoteAddress:"), instance, length, address)
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifier) ClassInfoForMemoryLength(memory unsafe.Pointer, length uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("classInfoForMemory:length:"), memory, length)
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifier) ClassInfoForMemoryLengthRemoteAddress(memory unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("classInfoForMemory:length:remoteAddress:"), memory, length, address)
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifier) ClassInfoForNonobjectMemoryLength(memory unsafe.Pointer, length uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("classInfoForNonobjectMemory:length:"), memory, length)
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifier) ClassInfoForObjCClassStructurePointerType(type_ uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("classInfoForObjCClassStructurePointerType:"), type_)
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifier) ClassInfoForObjectWithRange(range_ VMURange) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("classInfoForObjectWithRange:"), range_)
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifier) ClassInfoIndexForObjCClassStructurePointerType(type_ uint32) uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("classInfoIndexForObjCClassStructurePointerType:"), type_)
	return rv
}
func (v VMUObjectIdentifier) ClassInfoWithNonobjectTypeBinaryPath(type_ objectivec.IObject, path objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("classInfoWithNonobjectType:binaryPath:"), type_, path)
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifier) ClassInfoWithNonobjectTypeBinaryPathReturnedClassInfoIndex(type_ objectivec.IObject, path objectivec.IObject, index *uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("classInfoWithNonobjectType:binaryPath:returnedClassInfoIndex:"), type_, path, unsafe.Pointer(index))
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifier) ClassNameForTaggedPointer(pointer unsafe.Pointer) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("classNameForTaggedPointer:"), pointer)
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifier) CountFromPointerInAutoreleasePool(pool unsafe.Pointer) uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("countFromPointerInAutoreleasePool:"), pool)
	return rv
}
func (v VMUObjectIdentifier) CreateAutoreleasePoolPageLayout() *VMUAutoreleasePoolPageLayout {
	rv := objc.SendIfResponds[unsafe.Pointer](v.ID, objc.Sel("createAutoreleasePoolPageLayout"))
	return (*VMUAutoreleasePoolPageLayout)(rv)
}
func (v VMUObjectIdentifier) Destroy_libSwiftRemoteMirror() {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("destroy_libSwiftRemoteMirror"))
}
func (v VMUObjectIdentifier) EnumerateAllClassInfosWithBlock(block VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(block)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("enumerateAllClassInfosWithBlock:"), _block0)
}
func (v VMUObjectIdentifier) EnumerateRealizedClassInfosWithBlock(block VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(block)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("enumerateRealizedClassInfosWithBlock:"), _block0)
}
func (v VMUObjectIdentifier) FindCFTypes() {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("findCFTypes"))
}
func (v VMUObjectIdentifier) FindCFTypes_version1() {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("findCFTypes_version1"))
}
func (v VMUObjectIdentifier) FindCFTypes_version2() {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("findCFTypes_version2"))
}
func (v VMUObjectIdentifier) FindFutureClasses() {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("findFutureClasses"))
}
func (v VMUObjectIdentifier) FindObjCAndSwiftClasses() {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("findObjCAndSwiftClasses"))
}
func (v VMUObjectIdentifier) FlushRemoteMirrorMemoryCache() {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("flushRemoteMirrorMemoryCache"))
}
func (v VMUObjectIdentifier) FormattedDateLabel(label objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("formattedDateLabel:"), label)
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifier) IsTaggedPointer(pointer unsafe.Pointer) bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("isTaggedPointer:"), pointer)
	return rv
}
func (v VMUObjectIdentifier) LabelForCFBundleLengthRemoteAddress(cFBundle unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("labelForCFBundle:length:remoteAddress:"), cFBundle, length, address)
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifier) LabelForCStructureWithMemoryLengthRemoteAddressClassInfo(memory unsafe.Pointer, length uint64, address uint64, info objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("labelForCStructureWithMemory:length:remoteAddress:classInfo:"), memory, length, address, info)
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifier) LabelForClassDataExtRWLengthRemoteAddress(rw unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("labelForClassDataExtRW:length:remoteAddress:"), rw, length, address)
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifier) LabelForClassDataROLengthRemoteAddress(ro unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("labelForClassDataRO:length:remoteAddress:"), ro, length, address)
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifier) LabelForClassDataRWLengthRemoteAddress(rw unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("labelForClassDataRW:length:remoteAddress:"), rw, length, address)
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifier) LabelForClassStructureLengthRemoteAddress(structure unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("labelForClassStructure:length:remoteAddress:"), structure, length, address)
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifier) LabelForCoreMediaFigObjectLengthRemoteAddress(object unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("labelForCoreMediaFigObject:length:remoteAddress:"), object, length, address)
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifier) LabelForICUUnicodeStringLengthRemoteAddress(string_ unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("labelForICUUnicodeString:length:remoteAddress:"), string_, length, address)
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifier) LabelForItemCount(count int64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("labelForItemCount:"), count)
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifier) LabelForMallocBlock(block VMURange) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("labelForMallocBlock:"), block)
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifier) LabelForMallocBlockUsingHandlerBlock(block VMURange, block2 VoidHandler) objectivec.IObject {
	_block1, _cleanup1 := NewVoidBlock(block2)
	defer _cleanup1()
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("labelForMallocBlock:usingHandlerBlock:"), block, _block1)
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifier) LabelForMemoryLength(memory unsafe.Pointer, length uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("labelForMemory:length:"), memory, length)
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifier) LabelForMemoryLengthRemoteAddress(memory unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("labelForMemory:length:remoteAddress:"), memory, length, address)
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifier) LabelForMemoryLengthRemoteAddressClassInfo(memory unsafe.Pointer, length uint64, address uint64, info objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("labelForMemory:length:remoteAddress:classInfo:"), memory, length, address, info)
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifier) LabelForNSArrayLengthRemoteAddress(nSArray unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("labelForNSArray:length:remoteAddress:"), nSArray, length, address)
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifier) LabelForNSBundleLengthRemoteAddress(nSBundle unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("labelForNSBundle:length:remoteAddress:"), nSBundle, length, address)
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifier) LabelForNSCFDataLengthRemoteAddress(nSCFData unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("labelForNSCFData:length:remoteAddress:"), nSCFData, length, address)
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifier) LabelForNSCFDictionaryLengthRemoteAddress(nSCFDictionary unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("labelForNSCFDictionary:length:remoteAddress:"), nSCFDictionary, length, address)
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifier) LabelForNSCFSetLengthRemoteAddress(nSCFSet unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("labelForNSCFSet:length:remoteAddress:"), nSCFSet, length, address)
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifier) LabelForNSCFStringAtRemoteAddressPrintDetail(address uint64, detail bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("labelForNSCFStringAtRemoteAddress:printDetail:"), address, detail)
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifier) LabelForNSConcreteAttributedStringLengthRemoteAddress(string_ unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("labelForNSConcreteAttributedString:length:remoteAddress:"), string_, length, address)
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifier) LabelForNSConcreteDataLengthRemoteAddress(data unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("labelForNSConcreteData:length:remoteAddress:"), data, length, address)
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifier) LabelForNSConcreteHashTableLengthRemoteAddress(table unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("labelForNSConcreteHashTable:length:remoteAddress:"), table, length, address)
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifier) LabelForNSDateLengthRemoteAddress(nSDate unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("labelForNSDate:length:remoteAddress:"), nSDate, length, address)
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifier) LabelForNSDictionaryLengthRemoteAddress(nSDictionary unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("labelForNSDictionary:length:remoteAddress:"), nSDictionary, length, address)
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifier) LabelForNSIndirectTaggedPointerStringLengthRemoteAddress(string_ unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("labelForNSIndirectTaggedPointerString:length:remoteAddress:"), string_, length, address)
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifier) LabelForNSInlineDataLengthRemoteAddress(data unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("labelForNSInlineData:length:remoteAddress:"), data, length, address)
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifier) LabelForNSNumberLengthRemoteAddress(nSNumber unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("labelForNSNumber:length:remoteAddress:"), nSNumber, length, address)
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifier) LabelForNSPathStore2LengthRemoteAddress(store2 unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("labelForNSPathStore2:length:remoteAddress:"), store2, length, address)
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifier) LabelForNSSetLengthRemoteAddress(nSSet unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("labelForNSSet:length:remoteAddress:"), nSSet, length, address)
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifier) LabelForNSStringLengthRemoteAddress(nSString unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("labelForNSString:length:remoteAddress:"), nSString, length, address)
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifier) LabelForNSStringMappedSizeRemoteAddressPrintDetail(nSString unsafe.Pointer, size uint64, address uint64, detail bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("labelForNSString:mappedSize:remoteAddress:printDetail:"), nSString, size, address, detail)
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifier) LabelForNSTaggedPointerStringCStringContainerLengthRemoteAddress(container unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("labelForNSTaggedPointerStringCStringContainer:length:remoteAddress:"), container, length, address)
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifier) LabelForNSURLLengthRemoteAddress(nsurl unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("labelForNSURL:length:remoteAddress:"), nsurl, length, address)
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifier) LabelForNSXPCConnectionLengthRemoteAddress(nSXPCConnection unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("labelForNSXPCConnection:length:remoteAddress:"), nSXPCConnection, length, address)
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifier) LabelForNSXPCInterfaceLengthRemoteAddress(nSXPCInterface unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("labelForNSXPCInterface:length:remoteAddress:"), nSXPCInterface, length, address)
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifier) LabelForOSDispatchMachLengthRemoteAddress(mach unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("labelForOSDispatchMach:length:remoteAddress:"), mach, length, address)
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifier) LabelForOSDispatchQueueLengthRemoteAddress(queue unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("labelForOSDispatchQueue:length:remoteAddress:"), queue, length, address)
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifier) LabelForOSLogLengthRemoteAddress(oSLog unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("labelForOSLog:length:remoteAddress:"), oSLog, length, address)
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifier) LabelForOSTransactionLengthRemoteAddress(oSTransaction unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("labelForOSTransaction:length:remoteAddress:"), oSTransaction, length, address)
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifier) LabelForOSXPCActivityLengthRemoteAddress(oSXPCActivity unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("labelForOSXPCActivity:length:remoteAddress:"), oSXPCActivity, length, address)
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifier) LabelForOSXPCConnectionLengthRemoteAddress(oSXPCConnection unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("labelForOSXPCConnection:length:remoteAddress:"), oSXPCConnection, length, address)
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifier) LabelForOSXPCDictionaryLengthRemoteAddress(oSXPCDictionary unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("labelForOSXPCDictionary:length:remoteAddress:"), oSXPCDictionary, length, address)
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifier) LabelForOSXPCDictionaryStorageNodeLengthRemoteAddress(node unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("labelForOSXPCDictionaryStorageNode:length:remoteAddress:"), node, length, address)
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifier) LabelForOSXPCObjectLengthRemoteAddress(oSXPCObject unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("labelForOSXPCObject:length:remoteAddress:"), oSXPCObject, length, address)
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifier) LabelForOSXPCStringLengthRemoteAddress(oSXPCString unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("labelForOSXPCString:length:remoteAddress:"), oSXPCString, length, address)
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifier) LabelForObjectOfClassAtOffsetOfObjectWithLength(class objectivec.IObject, offset uint32, object unsafe.Pointer, length uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("labelForObjectOfClass:atOffset:ofObject:withLength:"), class, offset, object, length)
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifier) LabelForProtocolLengthRemoteAddress(protocol_ unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("labelForProtocol:length:remoteAddress:"), protocol_, length, address)
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifier) LabelForSwiftContiguousArrayStorageLengthRemoteAddress(storage unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("labelForSwiftContiguousArrayStorage:length:remoteAddress:"), storage, length, address)
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifier) LabelForSwiftDictionaryStorageLengthRemoteAddress(storage unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("labelForSwiftDictionaryStorage:length:remoteAddress:"), storage, length, address)
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifier) LabelForSwiftSetStorageLengthRemoteAddress(storage unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("labelForSwiftSetStorage:length:remoteAddress:"), storage, length, address)
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifier) LabelForSwiftStringStorageLengthRemoteAddress(storage unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("labelForSwiftStringStorage:length:remoteAddress:"), storage, length, address)
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifier) LabelForSwiftStringStorageLengthRemoteAddressPrintDetail(storage unsafe.Pointer, length uint64, address uint64, detail bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("labelForSwiftStringStorage:length:remoteAddress:printDetail:"), storage, length, address, detail)
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifier) LabelForSwiftStringStorageAtRemoteAddressPrintDetail(address uint64, detail bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("labelForSwiftStringStorageAtRemoteAddress:printDetail:"), address, detail)
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifier) LabelForTaggedPointer(pointer unsafe.Pointer) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("labelForTaggedPointer:"), pointer)
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifier) LabelFor_NSActivityAssertionLengthRemoteAddress(assertion unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("labelFor_NSActivityAssertion:length:remoteAddress:"), assertion, length, address)
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifier) LabelFor_RBSAssertionDescriptorLengthRemoteAddress(descriptor unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("labelFor_RBSAssertionDescriptor:length:remoteAddress:"), descriptor, length, address)
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifier) LabelFor__NSMallocBlock__LengthRemoteAddress(block__ unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("labelFor__NSMallocBlock__:length:remoteAddress:"), block__, length, address)
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifier) LoadSwiftReflectionLibraries() {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("loadSwiftReflectionLibraries"))
}
func (v VMUObjectIdentifier) NoLabelForOSXPCObjectLengthRemoteAddress(oSXPCObject unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("noLabelForOSXPCObject:length:remoteAddress:"), oSXPCObject, length, address)
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifier) OriginalMetaclassForObjCClassWithIsa(isa uint64) uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("originalMetaclassForObjCClassWithIsa:"), isa)
	return rv
}
func (v VMUObjectIdentifier) OsMajorMinorVersionString() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("osMajorMinorVersionString"))
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifier) SetupIsaTranslator() {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setupIsaTranslator"))
}
func (v VMUObjectIdentifier) SymbolForAddress(address uint64) CSTypeRef {
	rv := objc.SendIfResponds[CSTypeRef](v.ID, objc.Sel("symbolForAddress:"), address)
	return CSTypeRef(rv)
}
func (v VMUObjectIdentifier) SymbolForRemoteAddress(address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("symbolForRemoteAddress:"), address)
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifier) TranslateIsaPointer(pointer uint64) uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("translateIsaPointer:"), pointer)
	return rv
}
func (v VMUObjectIdentifier) UniquifyStringLabelStringTypePrintDetail(label objectivec.IObject, type_ int32, detail bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("uniquifyStringLabel:stringType:printDetail:"), label, type_, detail)
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifier) InitWithTask(task uint32) VMUObjectIdentifier {
	rv := objc.SendIfResponds[VMUObjectIdentifier](v.ID, objc.Sel("initWithTask:"), task)
	return rv
}
func (v VMUObjectIdentifier) InitWithTaskSymbolicator(task uint32, symbolicator CSTypeRef) VMUObjectIdentifier {
	rv := objc.SendIfResponds[VMUObjectIdentifier](v.ID, objc.Sel("initWithTask:symbolicator:"), task, symbolicator)
	return rv
}
func (v VMUObjectIdentifier) InitWithTaskSymbolicatorScanner(task uint32, symbolicator CSTypeRef, scanner objectivec.IObject) VMUObjectIdentifier {
	rv := objc.SendIfResponds[VMUObjectIdentifier](v.ID, objc.Sel("initWithTask:symbolicator:scanner:"), task, symbolicator, scanner)
	return rv
}
func (v VMUObjectIdentifier) InitWithVMUTaskSymbolicatorScanner(vMUTask objectivec.IObject, symbolicator CSTypeRef, scanner objectivec.IObject) VMUObjectIdentifier {
	rv := objc.SendIfResponds[VMUObjectIdentifier](v.ID, objc.Sel("initWithVMUTask:symbolicator:scanner:"), vMUTask, symbolicator, scanner)
	return rv
}

func (v VMUObjectIdentifier) AutoreleasePoolPageLayout() *VMUAutoreleasePoolPageLayout {
	rv := objc.SendIfResponds[unsafe.Pointer](v.ID, objc.Sel("autoreleasePoolPageLayout"))
	return (*VMUAutoreleasePoolPageLayout)(rv)
}
func (v VMUObjectIdentifier) FigBaseObjectFinalizeAddress() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("figBaseObjectFinalizeAddress"))
	return rv
}
func (v VMUObjectIdentifier) HasSwiftContent() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("hasSwiftContent"))
	return rv
}
func (v VMUObjectIdentifier) HasSwiftReflection() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("hasSwiftReflection"))
	return rv
}
func (v VMUObjectIdentifier) LibobjcSymbolOwner() CSTypeRef {
	rv := objc.SendIfResponds[CSTypeRef](v.ID, objc.Sel("libobjcSymbolOwner"))
	return CSTypeRef(rv)
}
func (v VMUObjectIdentifier) LibswiftCoreSymbolOwner() CSTypeRef {
	rv := objc.SendIfResponds[CSTypeRef](v.ID, objc.Sel("libswiftCoreSymbolOwner"))
	return CSTypeRef(rv)
}
func (v VMUObjectIdentifier) ModuleNameToBinaryPathDict() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("moduleNameToBinaryPathDict"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (v VMUObjectIdentifier) ObjcABI() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("objcABI"))
	return rv
}
func (v VMUObjectIdentifier) ObjectContentLevel() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("objectContentLevel"))
	return rv
}
func (v VMUObjectIdentifier) SetObjectContentLevel(value uint32) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setObjectContentLevel:"), value)
}
func (v VMUObjectIdentifier) ReadonlyRegionRanges() IVMURangeArray {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("readonlyRegionRanges"))
	return VMURangeArrayFromID(objc.ID(rv))
}
func (v VMUObjectIdentifier) SetReadonlyRegionRanges(value IVMURangeArray) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setReadonlyRegionRanges:"), value)
}
func (v VMUObjectIdentifier) RealizedClasses() IVMUClassInfoMap {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("realizedClasses"))
	return VMUClassInfoMapFromID(objc.ID(rv))
}
func (v VMUObjectIdentifier) Scanner() IVMUTaskMemoryScanner {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("scanner"))
	return VMUTaskMemoryScannerFromID(objc.ID(rv))
}
func (v VMUObjectIdentifier) SwiftConcurrencyDebugAsyncTaskMetadataIsa() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("swiftConcurrencyDebugAsyncTaskMetadataIsa"))
	return rv
}
func (v VMUObjectIdentifier) SwiftConcurrencyDebugAsyncTaskSlabMetadataIsa() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("swiftConcurrencyDebugAsyncTaskSlabMetadataIsa"))
	return rv
}
func (v VMUObjectIdentifier) SwiftMirror() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](v.ID, objc.Sel("swiftMirror"))
	return rv
}
func (v VMUObjectIdentifier) SwiftRuntimeInfoPreABI() IVMUSwiftRuntimeInfo {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("swiftRuntimeInfoPreABI"))
	return VMUSwiftRuntimeInfoFromID(objc.ID(rv))
}
func (v VMUObjectIdentifier) SwiftRuntimeInfoStableABI() IVMUSwiftRuntimeInfo {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("swiftRuntimeInfoStableABI"))
	return VMUSwiftRuntimeInfoFromID(objc.ID(rv))
}
func (v VMUObjectIdentifier) Symbolicator() CSTypeRef {
	rv := objc.SendIfResponds[CSTypeRef](v.ID, objc.Sel("symbolicator"))
	return CSTypeRef(rv)
}
func (v VMUObjectIdentifier) TaggedPointerMask() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("taggedPointerMask"))
	return rv
}
func (v VMUObjectIdentifier) Task() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("task"))
	return rv
}
func (v VMUObjectIdentifier) TaskIsDriverKit() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("taskIsDriverKit"))
	return rv
}
func (v VMUObjectIdentifier) ValidVMRange() VMURange {
	rv := objc.SendIfResponds[VMURange](v.ID, objc.Sel("validVMRange"))
	return VMURange(rv)
}
func (v VMUObjectIdentifier) SetValidVMRange(value VMURange) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setValidVMRange:"), value)
}
func (v VMUObjectIdentifier) VmuTask() IVMUTask {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("vmuTask"))
	return VMUTaskFromID(objc.ID(rv))
}

// EnumerateAllClassInfosWithBlockSync is a synchronous wrapper around [VMUObjectIdentifier.EnumerateAllClassInfosWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (v VMUObjectIdentifier) EnumerateAllClassInfosWithBlockSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	v.EnumerateAllClassInfosWithBlock(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// EnumerateRealizedClassInfosWithBlockSync is a synchronous wrapper around [VMUObjectIdentifier.EnumerateRealizedClassInfosWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (v VMUObjectIdentifier) EnumerateRealizedClassInfosWithBlockSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	v.EnumerateRealizedClassInfosWithBlock(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// LabelForMallocBlockUsingHandlerBlockSync is a synchronous wrapper around [VMUObjectIdentifier.LabelForMallocBlockUsingHandlerBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (v VMUObjectIdentifier) LabelForMallocBlockUsingHandlerBlockSync(ctx context.Context, block VMURange) error {
	done := objcresult.New(func(*struct{}) {})
	v.LabelForMallocBlockUsingHandlerBlock(block, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}
