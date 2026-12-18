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

// The class instance for the [DvtVMUObjectIdentifier] class.
var (
	_DvtVMUObjectIdentifierClass     DvtVMUObjectIdentifierClass
	_DvtVMUObjectIdentifierClassOnce sync.Once
)

func getDvtVMUObjectIdentifierClass() DvtVMUObjectIdentifierClass {
	_DvtVMUObjectIdentifierClassOnce.Do(func() {
		_DvtVMUObjectIdentifierClass = DvtVMUObjectIdentifierClass{class: objc.GetClass("DVT_VMUObjectIdentifier")}
	})
	return _DvtVMUObjectIdentifierClass
}

// GetDvtVMUObjectIdentifierClass returns the class object for DVT_VMUObjectIdentifier.
func GetDvtVMUObjectIdentifierClass() DvtVMUObjectIdentifierClass {
	return getDvtVMUObjectIdentifierClass()
}

type DvtVMUObjectIdentifierClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DvtVMUObjectIdentifierClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DvtVMUObjectIdentifierClass) Alloc() DvtVMUObjectIdentifier {
	rv := objc.SendIfResponds[DvtVMUObjectIdentifier](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DvtVMUObjectIdentifier.CFTypeCount]
//   - [DvtVMUObjectIdentifier.ObjCclassCount]
//   - [DvtVMUObjectIdentifier.SwiftClassCount]
//   - [DvtVMUObjectIdentifier._classInfoForMemoryLengthAtOffsetRemoteAddress]
//   - [DvtVMUObjectIdentifier._classInfoWithPthreadType]
//   - [DvtVMUObjectIdentifier._faultClassOfType]
//   - [DvtVMUObjectIdentifier._findObjCAndSwiftClassesFromClassRecursionDepth]
//   - [DvtVMUObjectIdentifier._findOffsetsInOSXPCConnectionLength]
//   - [DvtVMUObjectIdentifier._generateClassInfosForObjCClassStructurePointerTypes]
//   - [DvtVMUObjectIdentifier._isUnrealizedObjCClassRecursionDepth]
//   - [DvtVMUObjectIdentifier._isValidInstanceLengthExpectedLength]
//   - [DvtVMUObjectIdentifier._isaPointerRefersToVTableRemoteAddressSymbolSymbolNameOut]
//   - [DvtVMUObjectIdentifier._loadSwiftAsyncTaskAndSlabRecognitionInfo]
//   - [DvtVMUObjectIdentifier._populateSwiftABIVariables]
//   - [DvtVMUObjectIdentifier._populateSwiftReflectionInfo]
//   - [DvtVMUObjectIdentifier._remoteAddressIsOKtoRead]
//   - [DvtVMUObjectIdentifier._returnFaultedClassOfType]
//   - [DvtVMUObjectIdentifier._scanner]
//   - [DvtVMUObjectIdentifier._symbolicator]
//   - [DvtVMUObjectIdentifier.AddressOfSymbolInLibrary]
//   - [DvtVMUObjectIdentifier.AutoreleasePoolPageLayout]
//   - [DvtVMUObjectIdentifier.BuildIsaToObjectLabelHandlerMap]
//   - [DvtVMUObjectIdentifier.BuildOriginalMetaclassMap]
//   - [DvtVMUObjectIdentifier.ClassInfoForCFTypeInstanceLengthRemoteAddress]
//   - [DvtVMUObjectIdentifier.ClassInfoForMemoryLength]
//   - [DvtVMUObjectIdentifier.ClassInfoForMemoryLengthRemoteAddress]
//   - [DvtVMUObjectIdentifier.ClassInfoForNonobjectMemoryLength]
//   - [DvtVMUObjectIdentifier.ClassInfoForObjCClassStructurePointerType]
//   - [DvtVMUObjectIdentifier.ClassInfoForObjectWithRange]
//   - [DvtVMUObjectIdentifier.ClassInfoIndexForObjCClassStructurePointerType]
//   - [DvtVMUObjectIdentifier.ClassInfoWithNonobjectTypeBinaryPath]
//   - [DvtVMUObjectIdentifier.ClassInfoWithNonobjectTypeBinaryPathReturnedClassInfoIndex]
//   - [DvtVMUObjectIdentifier.ClassNameForTaggedPointer]
//   - [DvtVMUObjectIdentifier.CountFromPointerInAutoreleasePool]
//   - [DvtVMUObjectIdentifier.CreateAutoreleasePoolPageLayout]
//   - [DvtVMUObjectIdentifier.Destroy_libSwiftRemoteMirror]
//   - [DvtVMUObjectIdentifier.EnumerateAllClassInfosWithBlock]
//   - [DvtVMUObjectIdentifier.EnumerateRealizedClassInfosWithBlock]
//   - [DvtVMUObjectIdentifier.FigBaseObjectFinalizeAddress]
//   - [DvtVMUObjectIdentifier.FindCFTypes]
//   - [DvtVMUObjectIdentifier.FindCFTypes_version1]
//   - [DvtVMUObjectIdentifier.FindCFTypes_version2]
//   - [DvtVMUObjectIdentifier.FindFutureClasses]
//   - [DvtVMUObjectIdentifier.FindObjCAndSwiftClasses]
//   - [DvtVMUObjectIdentifier.FlushRemoteMirrorMemoryCache]
//   - [DvtVMUObjectIdentifier.FormattedDateLabel]
//   - [DvtVMUObjectIdentifier.HasSwiftContent]
//   - [DvtVMUObjectIdentifier.HasSwiftReflection]
//   - [DvtVMUObjectIdentifier.IsTaggedPointer]
//   - [DvtVMUObjectIdentifier.LabelForCFBundleLengthRemoteAddress]
//   - [DvtVMUObjectIdentifier.LabelForCStructureWithMemoryLengthRemoteAddressClassInfo]
//   - [DvtVMUObjectIdentifier.LabelForClassDataExtRWLengthRemoteAddress]
//   - [DvtVMUObjectIdentifier.LabelForClassDataROLengthRemoteAddress]
//   - [DvtVMUObjectIdentifier.LabelForClassDataRWLengthRemoteAddress]
//   - [DvtVMUObjectIdentifier.LabelForClassStructureLengthRemoteAddress]
//   - [DvtVMUObjectIdentifier.LabelForCoreMediaFigObjectLengthRemoteAddress]
//   - [DvtVMUObjectIdentifier.LabelForICUUnicodeStringLengthRemoteAddress]
//   - [DvtVMUObjectIdentifier.LabelForItemCount]
//   - [DvtVMUObjectIdentifier.LabelForMallocBlock]
//   - [DvtVMUObjectIdentifier.LabelForMallocBlockUsingHandlerBlock]
//   - [DvtVMUObjectIdentifier.LabelForMemoryLength]
//   - [DvtVMUObjectIdentifier.LabelForMemoryLengthRemoteAddress]
//   - [DvtVMUObjectIdentifier.LabelForMemoryLengthRemoteAddressClassInfo]
//   - [DvtVMUObjectIdentifier.LabelForNSArrayLengthRemoteAddress]
//   - [DvtVMUObjectIdentifier.LabelForNSBundleLengthRemoteAddress]
//   - [DvtVMUObjectIdentifier.LabelForNSCFDataLengthRemoteAddress]
//   - [DvtVMUObjectIdentifier.LabelForNSCFDictionaryLengthRemoteAddress]
//   - [DvtVMUObjectIdentifier.LabelForNSCFSetLengthRemoteAddress]
//   - [DvtVMUObjectIdentifier.LabelForNSCFStringAtRemoteAddressPrintDetail]
//   - [DvtVMUObjectIdentifier.LabelForNSConcreteAttributedStringLengthRemoteAddress]
//   - [DvtVMUObjectIdentifier.LabelForNSConcreteDataLengthRemoteAddress]
//   - [DvtVMUObjectIdentifier.LabelForNSConcreteHashTableLengthRemoteAddress]
//   - [DvtVMUObjectIdentifier.LabelForNSDateLengthRemoteAddress]
//   - [DvtVMUObjectIdentifier.LabelForNSDictionaryLengthRemoteAddress]
//   - [DvtVMUObjectIdentifier.LabelForNSIndirectTaggedPointerStringLengthRemoteAddress]
//   - [DvtVMUObjectIdentifier.LabelForNSInlineDataLengthRemoteAddress]
//   - [DvtVMUObjectIdentifier.LabelForNSNumberLengthRemoteAddress]
//   - [DvtVMUObjectIdentifier.LabelForNSPathStore2LengthRemoteAddress]
//   - [DvtVMUObjectIdentifier.LabelForNSSetLengthRemoteAddress]
//   - [DvtVMUObjectIdentifier.LabelForNSStringLengthRemoteAddress]
//   - [DvtVMUObjectIdentifier.LabelForNSStringMappedSizeRemoteAddressPrintDetail]
//   - [DvtVMUObjectIdentifier.LabelForNSTaggedPointerStringCStringContainerLengthRemoteAddress]
//   - [DvtVMUObjectIdentifier.LabelForNSURLLengthRemoteAddress]
//   - [DvtVMUObjectIdentifier.LabelForNSXPCConnectionLengthRemoteAddress]
//   - [DvtVMUObjectIdentifier.LabelForNSXPCInterfaceLengthRemoteAddress]
//   - [DvtVMUObjectIdentifier.LabelForOSDispatchMachLengthRemoteAddress]
//   - [DvtVMUObjectIdentifier.LabelForOSDispatchQueueLengthRemoteAddress]
//   - [DvtVMUObjectIdentifier.LabelForOSLogLengthRemoteAddress]
//   - [DvtVMUObjectIdentifier.LabelForOSTransactionLengthRemoteAddress]
//   - [DvtVMUObjectIdentifier.LabelForOSXPCActivityLengthRemoteAddress]
//   - [DvtVMUObjectIdentifier.LabelForOSXPCConnectionLengthRemoteAddress]
//   - [DvtVMUObjectIdentifier.LabelForOSXPCDictionaryLengthRemoteAddress]
//   - [DvtVMUObjectIdentifier.LabelForOSXPCDictionaryStorageNodeLengthRemoteAddress]
//   - [DvtVMUObjectIdentifier.LabelForOSXPCObjectLengthRemoteAddress]
//   - [DvtVMUObjectIdentifier.LabelForOSXPCStringLengthRemoteAddress]
//   - [DvtVMUObjectIdentifier.LabelForObjectOfClassAtOffsetOfObjectWithLength]
//   - [DvtVMUObjectIdentifier.LabelForProtocolLengthRemoteAddress]
//   - [DvtVMUObjectIdentifier.LabelForSwiftContiguousArrayStorageLengthRemoteAddress]
//   - [DvtVMUObjectIdentifier.LabelForSwiftDictionaryStorageLengthRemoteAddress]
//   - [DvtVMUObjectIdentifier.LabelForSwiftSetStorageLengthRemoteAddress]
//   - [DvtVMUObjectIdentifier.LabelForSwiftStringStorageLengthRemoteAddress]
//   - [DvtVMUObjectIdentifier.LabelForSwiftStringStorageLengthRemoteAddressPrintDetail]
//   - [DvtVMUObjectIdentifier.LabelForSwiftStringStorageAtRemoteAddressPrintDetail]
//   - [DvtVMUObjectIdentifier.LabelForTaggedPointer]
//   - [DvtVMUObjectIdentifier.LabelFor_NSActivityAssertionLengthRemoteAddress]
//   - [DvtVMUObjectIdentifier.LabelFor_RBSAssertionDescriptorLengthRemoteAddress]
//   - [DvtVMUObjectIdentifier.LabelFor__NSMallocBlock__LengthRemoteAddress]
//   - [DvtVMUObjectIdentifier.LibobjcSymbolOwner]
//   - [DvtVMUObjectIdentifier.LibswiftCoreSymbolOwner]
//   - [DvtVMUObjectIdentifier.LoadSwiftReflectionLibraries]
//   - [DvtVMUObjectIdentifier.ModuleNameToBinaryPathDict]
//   - [DvtVMUObjectIdentifier.NoLabelForOSXPCObjectLengthRemoteAddress]
//   - [DvtVMUObjectIdentifier.ObjcABI]
//   - [DvtVMUObjectIdentifier.ObjectContentLevel]
//   - [DvtVMUObjectIdentifier.SetObjectContentLevel]
//   - [DvtVMUObjectIdentifier.OriginalMetaclassForObjCClassWithIsa]
//   - [DvtVMUObjectIdentifier.OsMajorMinorVersionString]
//   - [DvtVMUObjectIdentifier.ReadonlyRegionRanges]
//   - [DvtVMUObjectIdentifier.SetReadonlyRegionRanges]
//   - [DvtVMUObjectIdentifier.RealizedClasses]
//   - [DvtVMUObjectIdentifier.Scanner]
//   - [DvtVMUObjectIdentifier.SetupIsaTranslator]
//   - [DvtVMUObjectIdentifier.SwiftConcurrencyDebugAsyncTaskMetadataIsa]
//   - [DvtVMUObjectIdentifier.SwiftConcurrencyDebugAsyncTaskSlabMetadataIsa]
//   - [DvtVMUObjectIdentifier.SwiftMirror]
//   - [DvtVMUObjectIdentifier.SwiftRuntimeInfoPreABI]
//   - [DvtVMUObjectIdentifier.SwiftRuntimeInfoStableABI]
//   - [DvtVMUObjectIdentifier.SymbolForAddress]
//   - [DvtVMUObjectIdentifier.SymbolForRemoteAddress]
//   - [DvtVMUObjectIdentifier.Symbolicator]
//   - [DvtVMUObjectIdentifier.TaggedPointerMask]
//   - [DvtVMUObjectIdentifier.Task]
//   - [DvtVMUObjectIdentifier.TaskIsDriverKit]
//   - [DvtVMUObjectIdentifier.TranslateIsaPointer]
//   - [DvtVMUObjectIdentifier.UniquifyStringLabelStringTypePrintDetail]
//   - [DvtVMUObjectIdentifier.ValidVMRange]
//   - [DvtVMUObjectIdentifier.SetValidVMRange]
//   - [DvtVMUObjectIdentifier.VmuTask]
//   - [DvtVMUObjectIdentifier.InitWithTask]
//   - [DvtVMUObjectIdentifier.InitWithTaskSymbolicator]
//   - [DvtVMUObjectIdentifier.InitWithTaskSymbolicatorScanner]
//   - [DvtVMUObjectIdentifier.InitWithVMUTaskSymbolicatorScanner]
type DvtVMUObjectIdentifier struct {
	objectivec.Object
}

// DvtVMUObjectIdentifierFromID constructs a [DvtVMUObjectIdentifier] from an objc.ID.
func DvtVMUObjectIdentifierFromID(id objc.ID) DvtVMUObjectIdentifier {
	return DvtVMUObjectIdentifier{objectivec.Object{ID: id}}
}

// DVT_VMUObjectIdentifierFromID is an alias for [DvtVMUObjectIdentifierFromID] for cross-framework compatibility.
func DVT_VMUObjectIdentifierFromID(id objc.ID) DvtVMUObjectIdentifier {
	return DvtVMUObjectIdentifierFromID(id)
}

// Ensure DvtVMUObjectIdentifier implements IDvtVMUObjectIdentifier.
var _ IDvtVMUObjectIdentifier = DvtVMUObjectIdentifier{}

// An interface definition for the [DvtVMUObjectIdentifier] class.
//
// # Methods
//
//   - [IDvtVMUObjectIdentifier.CFTypeCount]
//   - [IDvtVMUObjectIdentifier.ObjCclassCount]
//   - [IDvtVMUObjectIdentifier.SwiftClassCount]
//   - [IDvtVMUObjectIdentifier._classInfoForMemoryLengthAtOffsetRemoteAddress]
//   - [IDvtVMUObjectIdentifier._classInfoWithPthreadType]
//   - [IDvtVMUObjectIdentifier._faultClassOfType]
//   - [IDvtVMUObjectIdentifier._findObjCAndSwiftClassesFromClassRecursionDepth]
//   - [IDvtVMUObjectIdentifier._findOffsetsInOSXPCConnectionLength]
//   - [IDvtVMUObjectIdentifier._generateClassInfosForObjCClassStructurePointerTypes]
//   - [IDvtVMUObjectIdentifier._isUnrealizedObjCClassRecursionDepth]
//   - [IDvtVMUObjectIdentifier._isValidInstanceLengthExpectedLength]
//   - [IDvtVMUObjectIdentifier._isaPointerRefersToVTableRemoteAddressSymbolSymbolNameOut]
//   - [IDvtVMUObjectIdentifier._loadSwiftAsyncTaskAndSlabRecognitionInfo]
//   - [IDvtVMUObjectIdentifier._populateSwiftABIVariables]
//   - [IDvtVMUObjectIdentifier._populateSwiftReflectionInfo]
//   - [IDvtVMUObjectIdentifier._remoteAddressIsOKtoRead]
//   - [IDvtVMUObjectIdentifier._returnFaultedClassOfType]
//   - [IDvtVMUObjectIdentifier._scanner]
//   - [IDvtVMUObjectIdentifier._symbolicator]
//   - [IDvtVMUObjectIdentifier.AddressOfSymbolInLibrary]
//   - [IDvtVMUObjectIdentifier.AutoreleasePoolPageLayout]
//   - [IDvtVMUObjectIdentifier.BuildIsaToObjectLabelHandlerMap]
//   - [IDvtVMUObjectIdentifier.BuildOriginalMetaclassMap]
//   - [IDvtVMUObjectIdentifier.ClassInfoForCFTypeInstanceLengthRemoteAddress]
//   - [IDvtVMUObjectIdentifier.ClassInfoForMemoryLength]
//   - [IDvtVMUObjectIdentifier.ClassInfoForMemoryLengthRemoteAddress]
//   - [IDvtVMUObjectIdentifier.ClassInfoForNonobjectMemoryLength]
//   - [IDvtVMUObjectIdentifier.ClassInfoForObjCClassStructurePointerType]
//   - [IDvtVMUObjectIdentifier.ClassInfoForObjectWithRange]
//   - [IDvtVMUObjectIdentifier.ClassInfoIndexForObjCClassStructurePointerType]
//   - [IDvtVMUObjectIdentifier.ClassInfoWithNonobjectTypeBinaryPath]
//   - [IDvtVMUObjectIdentifier.ClassInfoWithNonobjectTypeBinaryPathReturnedClassInfoIndex]
//   - [IDvtVMUObjectIdentifier.ClassNameForTaggedPointer]
//   - [IDvtVMUObjectIdentifier.CountFromPointerInAutoreleasePool]
//   - [IDvtVMUObjectIdentifier.CreateAutoreleasePoolPageLayout]
//   - [IDvtVMUObjectIdentifier.Destroy_libSwiftRemoteMirror]
//   - [IDvtVMUObjectIdentifier.EnumerateAllClassInfosWithBlock]
//   - [IDvtVMUObjectIdentifier.EnumerateRealizedClassInfosWithBlock]
//   - [IDvtVMUObjectIdentifier.FigBaseObjectFinalizeAddress]
//   - [IDvtVMUObjectIdentifier.FindCFTypes]
//   - [IDvtVMUObjectIdentifier.FindCFTypes_version1]
//   - [IDvtVMUObjectIdentifier.FindCFTypes_version2]
//   - [IDvtVMUObjectIdentifier.FindFutureClasses]
//   - [IDvtVMUObjectIdentifier.FindObjCAndSwiftClasses]
//   - [IDvtVMUObjectIdentifier.FlushRemoteMirrorMemoryCache]
//   - [IDvtVMUObjectIdentifier.FormattedDateLabel]
//   - [IDvtVMUObjectIdentifier.HasSwiftContent]
//   - [IDvtVMUObjectIdentifier.HasSwiftReflection]
//   - [IDvtVMUObjectIdentifier.IsTaggedPointer]
//   - [IDvtVMUObjectIdentifier.LabelForCFBundleLengthRemoteAddress]
//   - [IDvtVMUObjectIdentifier.LabelForCStructureWithMemoryLengthRemoteAddressClassInfo]
//   - [IDvtVMUObjectIdentifier.LabelForClassDataExtRWLengthRemoteAddress]
//   - [IDvtVMUObjectIdentifier.LabelForClassDataROLengthRemoteAddress]
//   - [IDvtVMUObjectIdentifier.LabelForClassDataRWLengthRemoteAddress]
//   - [IDvtVMUObjectIdentifier.LabelForClassStructureLengthRemoteAddress]
//   - [IDvtVMUObjectIdentifier.LabelForCoreMediaFigObjectLengthRemoteAddress]
//   - [IDvtVMUObjectIdentifier.LabelForICUUnicodeStringLengthRemoteAddress]
//   - [IDvtVMUObjectIdentifier.LabelForItemCount]
//   - [IDvtVMUObjectIdentifier.LabelForMallocBlock]
//   - [IDvtVMUObjectIdentifier.LabelForMallocBlockUsingHandlerBlock]
//   - [IDvtVMUObjectIdentifier.LabelForMemoryLength]
//   - [IDvtVMUObjectIdentifier.LabelForMemoryLengthRemoteAddress]
//   - [IDvtVMUObjectIdentifier.LabelForMemoryLengthRemoteAddressClassInfo]
//   - [IDvtVMUObjectIdentifier.LabelForNSArrayLengthRemoteAddress]
//   - [IDvtVMUObjectIdentifier.LabelForNSBundleLengthRemoteAddress]
//   - [IDvtVMUObjectIdentifier.LabelForNSCFDataLengthRemoteAddress]
//   - [IDvtVMUObjectIdentifier.LabelForNSCFDictionaryLengthRemoteAddress]
//   - [IDvtVMUObjectIdentifier.LabelForNSCFSetLengthRemoteAddress]
//   - [IDvtVMUObjectIdentifier.LabelForNSCFStringAtRemoteAddressPrintDetail]
//   - [IDvtVMUObjectIdentifier.LabelForNSConcreteAttributedStringLengthRemoteAddress]
//   - [IDvtVMUObjectIdentifier.LabelForNSConcreteDataLengthRemoteAddress]
//   - [IDvtVMUObjectIdentifier.LabelForNSConcreteHashTableLengthRemoteAddress]
//   - [IDvtVMUObjectIdentifier.LabelForNSDateLengthRemoteAddress]
//   - [IDvtVMUObjectIdentifier.LabelForNSDictionaryLengthRemoteAddress]
//   - [IDvtVMUObjectIdentifier.LabelForNSIndirectTaggedPointerStringLengthRemoteAddress]
//   - [IDvtVMUObjectIdentifier.LabelForNSInlineDataLengthRemoteAddress]
//   - [IDvtVMUObjectIdentifier.LabelForNSNumberLengthRemoteAddress]
//   - [IDvtVMUObjectIdentifier.LabelForNSPathStore2LengthRemoteAddress]
//   - [IDvtVMUObjectIdentifier.LabelForNSSetLengthRemoteAddress]
//   - [IDvtVMUObjectIdentifier.LabelForNSStringLengthRemoteAddress]
//   - [IDvtVMUObjectIdentifier.LabelForNSStringMappedSizeRemoteAddressPrintDetail]
//   - [IDvtVMUObjectIdentifier.LabelForNSTaggedPointerStringCStringContainerLengthRemoteAddress]
//   - [IDvtVMUObjectIdentifier.LabelForNSURLLengthRemoteAddress]
//   - [IDvtVMUObjectIdentifier.LabelForNSXPCConnectionLengthRemoteAddress]
//   - [IDvtVMUObjectIdentifier.LabelForNSXPCInterfaceLengthRemoteAddress]
//   - [IDvtVMUObjectIdentifier.LabelForOSDispatchMachLengthRemoteAddress]
//   - [IDvtVMUObjectIdentifier.LabelForOSDispatchQueueLengthRemoteAddress]
//   - [IDvtVMUObjectIdentifier.LabelForOSLogLengthRemoteAddress]
//   - [IDvtVMUObjectIdentifier.LabelForOSTransactionLengthRemoteAddress]
//   - [IDvtVMUObjectIdentifier.LabelForOSXPCActivityLengthRemoteAddress]
//   - [IDvtVMUObjectIdentifier.LabelForOSXPCConnectionLengthRemoteAddress]
//   - [IDvtVMUObjectIdentifier.LabelForOSXPCDictionaryLengthRemoteAddress]
//   - [IDvtVMUObjectIdentifier.LabelForOSXPCDictionaryStorageNodeLengthRemoteAddress]
//   - [IDvtVMUObjectIdentifier.LabelForOSXPCObjectLengthRemoteAddress]
//   - [IDvtVMUObjectIdentifier.LabelForOSXPCStringLengthRemoteAddress]
//   - [IDvtVMUObjectIdentifier.LabelForObjectOfClassAtOffsetOfObjectWithLength]
//   - [IDvtVMUObjectIdentifier.LabelForProtocolLengthRemoteAddress]
//   - [IDvtVMUObjectIdentifier.LabelForSwiftContiguousArrayStorageLengthRemoteAddress]
//   - [IDvtVMUObjectIdentifier.LabelForSwiftDictionaryStorageLengthRemoteAddress]
//   - [IDvtVMUObjectIdentifier.LabelForSwiftSetStorageLengthRemoteAddress]
//   - [IDvtVMUObjectIdentifier.LabelForSwiftStringStorageLengthRemoteAddress]
//   - [IDvtVMUObjectIdentifier.LabelForSwiftStringStorageLengthRemoteAddressPrintDetail]
//   - [IDvtVMUObjectIdentifier.LabelForSwiftStringStorageAtRemoteAddressPrintDetail]
//   - [IDvtVMUObjectIdentifier.LabelForTaggedPointer]
//   - [IDvtVMUObjectIdentifier.LabelFor_NSActivityAssertionLengthRemoteAddress]
//   - [IDvtVMUObjectIdentifier.LabelFor_RBSAssertionDescriptorLengthRemoteAddress]
//   - [IDvtVMUObjectIdentifier.LabelFor__NSMallocBlock__LengthRemoteAddress]
//   - [IDvtVMUObjectIdentifier.LibobjcSymbolOwner]
//   - [IDvtVMUObjectIdentifier.LibswiftCoreSymbolOwner]
//   - [IDvtVMUObjectIdentifier.LoadSwiftReflectionLibraries]
//   - [IDvtVMUObjectIdentifier.ModuleNameToBinaryPathDict]
//   - [IDvtVMUObjectIdentifier.NoLabelForOSXPCObjectLengthRemoteAddress]
//   - [IDvtVMUObjectIdentifier.ObjcABI]
//   - [IDvtVMUObjectIdentifier.ObjectContentLevel]
//   - [IDvtVMUObjectIdentifier.SetObjectContentLevel]
//   - [IDvtVMUObjectIdentifier.OriginalMetaclassForObjCClassWithIsa]
//   - [IDvtVMUObjectIdentifier.OsMajorMinorVersionString]
//   - [IDvtVMUObjectIdentifier.ReadonlyRegionRanges]
//   - [IDvtVMUObjectIdentifier.SetReadonlyRegionRanges]
//   - [IDvtVMUObjectIdentifier.RealizedClasses]
//   - [IDvtVMUObjectIdentifier.Scanner]
//   - [IDvtVMUObjectIdentifier.SetupIsaTranslator]
//   - [IDvtVMUObjectIdentifier.SwiftConcurrencyDebugAsyncTaskMetadataIsa]
//   - [IDvtVMUObjectIdentifier.SwiftConcurrencyDebugAsyncTaskSlabMetadataIsa]
//   - [IDvtVMUObjectIdentifier.SwiftMirror]
//   - [IDvtVMUObjectIdentifier.SwiftRuntimeInfoPreABI]
//   - [IDvtVMUObjectIdentifier.SwiftRuntimeInfoStableABI]
//   - [IDvtVMUObjectIdentifier.SymbolForAddress]
//   - [IDvtVMUObjectIdentifier.SymbolForRemoteAddress]
//   - [IDvtVMUObjectIdentifier.Symbolicator]
//   - [IDvtVMUObjectIdentifier.TaggedPointerMask]
//   - [IDvtVMUObjectIdentifier.Task]
//   - [IDvtVMUObjectIdentifier.TaskIsDriverKit]
//   - [IDvtVMUObjectIdentifier.TranslateIsaPointer]
//   - [IDvtVMUObjectIdentifier.UniquifyStringLabelStringTypePrintDetail]
//   - [IDvtVMUObjectIdentifier.ValidVMRange]
//   - [IDvtVMUObjectIdentifier.SetValidVMRange]
//   - [IDvtVMUObjectIdentifier.VmuTask]
//   - [IDvtVMUObjectIdentifier.InitWithTask]
//   - [IDvtVMUObjectIdentifier.InitWithTaskSymbolicator]
//   - [IDvtVMUObjectIdentifier.InitWithTaskSymbolicatorScanner]
//   - [IDvtVMUObjectIdentifier.InitWithVMUTaskSymbolicatorScanner]
type IDvtVMUObjectIdentifier interface {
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
	ReadonlyRegionRanges() IDvtVMURangeArray
	SetReadonlyRegionRanges(value IDvtVMURangeArray)
	RealizedClasses() IDvtVMUClassInfoMap
	Scanner() IDvtVMUTaskMemoryScanner
	SetupIsaTranslator()
	SwiftConcurrencyDebugAsyncTaskMetadataIsa() uint64
	SwiftConcurrencyDebugAsyncTaskSlabMetadataIsa() uint64
	SwiftMirror() *LibSwiftRemoteMirrorWrapper
	SwiftRuntimeInfoPreABI() IDvtVMUSwiftRuntimeInfo
	SwiftRuntimeInfoStableABI() IDvtVMUSwiftRuntimeInfo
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
	VmuTask() IDvtVMUTask
	InitWithTask(task uint32) DvtVMUObjectIdentifier
	InitWithTaskSymbolicator(task uint32, symbolicator CSTypeRef) DvtVMUObjectIdentifier
	InitWithTaskSymbolicatorScanner(task uint32, symbolicator CSTypeRef, scanner objectivec.IObject) DvtVMUObjectIdentifier
	InitWithVMUTaskSymbolicatorScanner(vMUTask objectivec.IObject, symbolicator CSTypeRef, scanner objectivec.IObject) DvtVMUObjectIdentifier
}

// Init initializes the instance.
func (d DvtVMUObjectIdentifier) Init() DvtVMUObjectIdentifier {
	rv := objc.SendIfResponds[DvtVMUObjectIdentifier](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DvtVMUObjectIdentifier) Autorelease() DvtVMUObjectIdentifier {
	rv := objc.SendIfResponds[DvtVMUObjectIdentifier](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDvtVMUObjectIdentifier creates a new DvtVMUObjectIdentifier instance.
func NewDvtVMUObjectIdentifier() DvtVMUObjectIdentifier {
	class := getDvtVMUObjectIdentifierClass()
	rv := objc.SendIfResponds[DvtVMUObjectIdentifier](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDvtVMUObjectIdentifierWithTask(task uint32) DvtVMUObjectIdentifier {
	instance := getDvtVMUObjectIdentifierClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithTask:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUObjectIdentifier{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithTask:"), task)
	return DvtVMUObjectIdentifierFromID(rv)
}

func NewDvtVMUObjectIdentifierWithTaskSymbolicator(task uint32, symbolicator CSTypeRef) DvtVMUObjectIdentifier {
	instance := getDvtVMUObjectIdentifierClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithTask:symbolicator:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUObjectIdentifier{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithTask:symbolicator:"), task, symbolicator)
	return DvtVMUObjectIdentifierFromID(rv)
}

func NewDvtVMUObjectIdentifierWithTaskSymbolicatorScanner(task uint32, symbolicator CSTypeRef, scanner objectivec.IObject) DvtVMUObjectIdentifier {
	instance := getDvtVMUObjectIdentifierClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithTask:symbolicator:scanner:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUObjectIdentifier{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithTask:symbolicator:scanner:"), task, symbolicator, scanner)
	return DvtVMUObjectIdentifierFromID(rv)
}

func NewDvtVMUObjectIdentifierWithVMUTaskSymbolicatorScanner(vMUTask objectivec.IObject, symbolicator CSTypeRef, scanner objectivec.IObject) DvtVMUObjectIdentifier {
	instance := getDvtVMUObjectIdentifierClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithVMUTask:symbolicator:scanner:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUObjectIdentifier{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithVMUTask:symbolicator:scanner:"), vMUTask, symbolicator, scanner)
	return DvtVMUObjectIdentifierFromID(rv)
}

func (d DvtVMUObjectIdentifier) CFTypeCount() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("CFTypeCount"))
	return rv
}
func (d DvtVMUObjectIdentifier) ObjCclassCount() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("ObjCclassCount"))
	return rv
}
func (d DvtVMUObjectIdentifier) SwiftClassCount() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("SwiftClassCount"))
	return rv
}
func (d DvtVMUObjectIdentifier) _classInfoForMemoryLengthAtOffsetRemoteAddress(memory unsafe.Pointer, length uint64, offset uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_classInfoForMemory:length:atOffset:remoteAddress:"), memory, length, offset, address)
	return objectivec.Object{ID: rv}
}

// ClassInfoForMemoryLengthAtOffsetRemoteAddress is an exported wrapper for the private method _classInfoForMemoryLengthAtOffsetRemoteAddress.
func (d DvtVMUObjectIdentifier) ClassInfoForMemoryLengthAtOffsetRemoteAddress(memory unsafe.Pointer, length uint64, offset uint64, address uint64) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_classInfoForMemory:length:atOffset:remoteAddress:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_classInfoForMemory:length:atOffset:remoteAddress:"}
		return nil, err
	}
	return d._classInfoForMemoryLengthAtOffsetRemoteAddress(memory, length, offset, address), nil
}

// CanClassInfoForMemoryLengthAtOffsetRemoteAddress reports whether the receiver responds to the private selector _classInfoForMemory:length:atOffset:remoteAddress:.
func (d DvtVMUObjectIdentifier) CanClassInfoForMemoryLengthAtOffsetRemoteAddress() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_classInfoForMemory:length:atOffset:remoteAddress:"))
}
func (d DvtVMUObjectIdentifier) _classInfoWithPthreadType(type_ objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_classInfoWithPthreadType:"), type_)
	return objectivec.Object{ID: rv}
}

// ClassInfoWithPthreadType is an exported wrapper for the private method _classInfoWithPthreadType.
func (d DvtVMUObjectIdentifier) ClassInfoWithPthreadType(type_ objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_classInfoWithPthreadType:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_classInfoWithPthreadType:"}
		return nil, err
	}
	return d._classInfoWithPthreadType(type_), nil
}

// CanClassInfoWithPthreadType reports whether the receiver responds to the private selector _classInfoWithPthreadType:.
func (d DvtVMUObjectIdentifier) CanClassInfoWithPthreadType() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_classInfoWithPthreadType:"))
}
func (d DvtVMUObjectIdentifier) _faultClassOfType(class uint64, type_ uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_faultClass:ofType:"), class, type_)
}

// FaultClassOfType is an exported wrapper for the private method _faultClassOfType.
func (d DvtVMUObjectIdentifier) FaultClassOfType(class uint64, type_ uint32) error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_faultClass:ofType:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_faultClass:ofType:"}
		return err
	}
	d._faultClassOfType(class, type_)
	return nil
}

// CanFaultClassOfType reports whether the receiver responds to the private selector _faultClass:ofType:.
func (d DvtVMUObjectIdentifier) CanFaultClassOfType() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_faultClass:ofType:"))
}
func (d DvtVMUObjectIdentifier) _findObjCAndSwiftClassesFromClassRecursionDepth(class uint64, depth uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_findObjCAndSwiftClassesFromClass:recursionDepth:"), class, depth)
}

// FindObjCAndSwiftClassesFromClassRecursionDepth is an exported wrapper for the private method _findObjCAndSwiftClassesFromClassRecursionDepth.
func (d DvtVMUObjectIdentifier) FindObjCAndSwiftClassesFromClassRecursionDepth(class uint64, depth uint32) error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_findObjCAndSwiftClassesFromClass:recursionDepth:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_findObjCAndSwiftClassesFromClass:recursionDepth:"}
		return err
	}
	d._findObjCAndSwiftClassesFromClassRecursionDepth(class, depth)
	return nil
}

// CanFindObjCAndSwiftClassesFromClassRecursionDepth reports whether the receiver responds to the private selector _findObjCAndSwiftClassesFromClass:recursionDepth:.
func (d DvtVMUObjectIdentifier) CanFindObjCAndSwiftClassesFromClassRecursionDepth() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_findObjCAndSwiftClassesFromClass:recursionDepth:"))
}
func (d DvtVMUObjectIdentifier) _findOffsetsInOSXPCConnectionLength(oSXPCConnection unsafe.Pointer, length uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_findOffsetsInOSXPCConnection:length:"), oSXPCConnection, length)
}

// FindOffsetsInOSXPCConnectionLength is an exported wrapper for the private method _findOffsetsInOSXPCConnectionLength.
func (d DvtVMUObjectIdentifier) FindOffsetsInOSXPCConnectionLength(oSXPCConnection unsafe.Pointer, length uint64) error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_findOffsetsInOSXPCConnection:length:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_findOffsetsInOSXPCConnection:length:"}
		return err
	}
	d._findOffsetsInOSXPCConnectionLength(oSXPCConnection, length)
	return nil
}

// CanFindOffsetsInOSXPCConnectionLength reports whether the receiver responds to the private selector _findOffsetsInOSXPCConnection:length:.
func (d DvtVMUObjectIdentifier) CanFindOffsetsInOSXPCConnectionLength() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_findOffsetsInOSXPCConnection:length:"))
}
func (d DvtVMUObjectIdentifier) _generateClassInfosForObjCClassStructurePointerTypes() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_generateClassInfosForObjCClassStructurePointerTypes"))
}

// GenerateClassInfosForObjCClassStructurePointerTypes is an exported wrapper for the private method _generateClassInfosForObjCClassStructurePointerTypes.
func (d DvtVMUObjectIdentifier) GenerateClassInfosForObjCClassStructurePointerTypes() error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_generateClassInfosForObjCClassStructurePointerTypes")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_generateClassInfosForObjCClassStructurePointerTypes"}
		return err
	}
	d._generateClassInfosForObjCClassStructurePointerTypes()
	return nil
}

// CanGenerateClassInfosForObjCClassStructurePointerTypes reports whether the receiver responds to the private selector _generateClassInfosForObjCClassStructurePointerTypes.
func (d DvtVMUObjectIdentifier) CanGenerateClassInfosForObjCClassStructurePointerTypes() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_generateClassInfosForObjCClassStructurePointerTypes"))
}
func (d DvtVMUObjectIdentifier) _isUnrealizedObjCClassRecursionDepth(cClass uint64, depth uint32) bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("_isUnrealizedObjCClass:recursionDepth:"), cClass, depth)
	return rv
}

// IsUnrealizedObjCClassRecursionDepth is an exported wrapper for the private method _isUnrealizedObjCClassRecursionDepth.
func (d DvtVMUObjectIdentifier) IsUnrealizedObjCClassRecursionDepth(cClass uint64, depth uint32) (bool, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_isUnrealizedObjCClass:recursionDepth:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_isUnrealizedObjCClass:recursionDepth:"}
		return false, err
	}
	return d._isUnrealizedObjCClassRecursionDepth(cClass, depth), nil
}

// CanIsUnrealizedObjCClassRecursionDepth reports whether the receiver responds to the private selector _isUnrealizedObjCClass:recursionDepth:.
func (d DvtVMUObjectIdentifier) CanIsUnrealizedObjCClassRecursionDepth() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_isUnrealizedObjCClass:recursionDepth:"))
}
func (d DvtVMUObjectIdentifier) _isValidInstanceLengthExpectedLength(length uint64, length2 uint64) bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("_isValidInstanceLength:expectedLength:"), length, length2)
	return rv
}

// IsValidInstanceLengthExpectedLength is an exported wrapper for the private method _isValidInstanceLengthExpectedLength.
func (d DvtVMUObjectIdentifier) IsValidInstanceLengthExpectedLength(length uint64, length2 uint64) (bool, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_isValidInstanceLength:expectedLength:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_isValidInstanceLength:expectedLength:"}
		return false, err
	}
	return d._isValidInstanceLengthExpectedLength(length, length2), nil
}

// CanIsValidInstanceLengthExpectedLength reports whether the receiver responds to the private selector _isValidInstanceLength:expectedLength:.
func (d DvtVMUObjectIdentifier) CanIsValidInstanceLengthExpectedLength() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_isValidInstanceLength:expectedLength:"))
}
func (d DvtVMUObjectIdentifier) _isaPointerRefersToVTableRemoteAddressSymbolSymbolNameOut(vTable uint64, address uint64, symbol CSTypeRef, out *int8) bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("_isaPointerRefersToVTable:remoteAddress:symbol:symbolNameOut:"), vTable, address, symbol, out)
	return rv
}

// IsaPointerRefersToVTableRemoteAddressSymbolSymbolNameOut is an exported wrapper for the private method _isaPointerRefersToVTableRemoteAddressSymbolSymbolNameOut.
func (d DvtVMUObjectIdentifier) IsaPointerRefersToVTableRemoteAddressSymbolSymbolNameOut(vTable uint64, address uint64, symbol CSTypeRef, out *int8) (bool, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_isaPointerRefersToVTable:remoteAddress:symbol:symbolNameOut:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_isaPointerRefersToVTable:remoteAddress:symbol:symbolNameOut:"}
		return false, err
	}
	return d._isaPointerRefersToVTableRemoteAddressSymbolSymbolNameOut(vTable, address, symbol, out), nil
}

// CanIsaPointerRefersToVTableRemoteAddressSymbolSymbolNameOut reports whether the receiver responds to the private selector _isaPointerRefersToVTable:remoteAddress:symbol:symbolNameOut:.
func (d DvtVMUObjectIdentifier) CanIsaPointerRefersToVTableRemoteAddressSymbolSymbolNameOut() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_isaPointerRefersToVTable:remoteAddress:symbol:symbolNameOut:"))
}
func (d DvtVMUObjectIdentifier) _loadSwiftAsyncTaskAndSlabRecognitionInfo() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_loadSwiftAsyncTaskAndSlabRecognitionInfo"))
}

// LoadSwiftAsyncTaskAndSlabRecognitionInfo is an exported wrapper for the private method _loadSwiftAsyncTaskAndSlabRecognitionInfo.
func (d DvtVMUObjectIdentifier) LoadSwiftAsyncTaskAndSlabRecognitionInfo() error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_loadSwiftAsyncTaskAndSlabRecognitionInfo")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_loadSwiftAsyncTaskAndSlabRecognitionInfo"}
		return err
	}
	d._loadSwiftAsyncTaskAndSlabRecognitionInfo()
	return nil
}

// CanLoadSwiftAsyncTaskAndSlabRecognitionInfo reports whether the receiver responds to the private selector _loadSwiftAsyncTaskAndSlabRecognitionInfo.
func (d DvtVMUObjectIdentifier) CanLoadSwiftAsyncTaskAndSlabRecognitionInfo() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_loadSwiftAsyncTaskAndSlabRecognitionInfo"))
}
func (d DvtVMUObjectIdentifier) _populateSwiftABIVariables() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_populateSwiftABIVariables"))
}

// PopulateSwiftABIVariables is an exported wrapper for the private method _populateSwiftABIVariables.
func (d DvtVMUObjectIdentifier) PopulateSwiftABIVariables() error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_populateSwiftABIVariables")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_populateSwiftABIVariables"}
		return err
	}
	d._populateSwiftABIVariables()
	return nil
}

// CanPopulateSwiftABIVariables reports whether the receiver responds to the private selector _populateSwiftABIVariables.
func (d DvtVMUObjectIdentifier) CanPopulateSwiftABIVariables() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_populateSwiftABIVariables"))
}
func (d DvtVMUObjectIdentifier) _populateSwiftReflectionInfo(info DummyVMUSwiftReflectionContextRef) int32 {
	rv := objc.SendIfResponds[int32](d.ID, objc.Sel("_populateSwiftReflectionInfo:"), info)
	return rv
}

// PopulateSwiftReflectionInfo is an exported wrapper for the private method _populateSwiftReflectionInfo.
func (d DvtVMUObjectIdentifier) PopulateSwiftReflectionInfo(info DummyVMUSwiftReflectionContextRef) (int32, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_populateSwiftReflectionInfo:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_populateSwiftReflectionInfo:"}
		return 0, err
	}
	return d._populateSwiftReflectionInfo(info), nil
}

// CanPopulateSwiftReflectionInfo reports whether the receiver responds to the private selector _populateSwiftReflectionInfo:.
func (d DvtVMUObjectIdentifier) CanPopulateSwiftReflectionInfo() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_populateSwiftReflectionInfo:"))
}
func (d DvtVMUObjectIdentifier) _remoteAddressIsOKtoRead(read uint64) bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("_remoteAddressIsOKtoRead:"), read)
	return rv
}

// RemoteAddressIsOKtoRead is an exported wrapper for the private method _remoteAddressIsOKtoRead.
func (d DvtVMUObjectIdentifier) RemoteAddressIsOKtoRead(read uint64) (bool, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_remoteAddressIsOKtoRead:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_remoteAddressIsOKtoRead:"}
		return false, err
	}
	return d._remoteAddressIsOKtoRead(read), nil
}

// CanRemoteAddressIsOKtoRead reports whether the receiver responds to the private selector _remoteAddressIsOKtoRead:.
func (d DvtVMUObjectIdentifier) CanRemoteAddressIsOKtoRead() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_remoteAddressIsOKtoRead:"))
}
func (d DvtVMUObjectIdentifier) _returnFaultedClassOfType(class uint64, type_ uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_returnFaultedClass:ofType:"), class, type_)
	return objectivec.Object{ID: rv}
}

// ReturnFaultedClassOfType is an exported wrapper for the private method _returnFaultedClassOfType.
func (d DvtVMUObjectIdentifier) ReturnFaultedClassOfType(class uint64, type_ uint32) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_returnFaultedClass:ofType:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_returnFaultedClass:ofType:"}
		return nil, err
	}
	return d._returnFaultedClassOfType(class, type_), nil
}

// CanReturnFaultedClassOfType reports whether the receiver responds to the private selector _returnFaultedClass:ofType:.
func (d DvtVMUObjectIdentifier) CanReturnFaultedClassOfType() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_returnFaultedClass:ofType:"))
}
func (d DvtVMUObjectIdentifier) _scanner() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_scanner"))
	return objectivec.Object{ID: rv}
}
func (d DvtVMUObjectIdentifier) _symbolicator() CSTypeRef {
	rv := objc.SendIfResponds[CSTypeRef](d.ID, objc.Sel("_symbolicator"))
	return CSTypeRef(rv)
}
func (d DvtVMUObjectIdentifier) AddressOfSymbolInLibrary(symbol string, library string) uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("addressOfSymbol:inLibrary:"), unsafe.Pointer(unsafe.StringData(symbol+"\x00")), unsafe.Pointer(unsafe.StringData(library+"\x00")))
	return rv
}
func (d DvtVMUObjectIdentifier) BuildIsaToObjectLabelHandlerMap() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("buildIsaToObjectLabelHandlerMap"))
}
func (d DvtVMUObjectIdentifier) BuildOriginalMetaclassMap() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("buildOriginalMetaclassMap"))
}
func (d DvtVMUObjectIdentifier) ClassInfoForCFTypeInstanceLengthRemoteAddress(instance unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("classInfoForCFTypeInstance:length:remoteAddress:"), instance, length, address)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUObjectIdentifier) ClassInfoForMemoryLength(memory unsafe.Pointer, length uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("classInfoForMemory:length:"), memory, length)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUObjectIdentifier) ClassInfoForMemoryLengthRemoteAddress(memory unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("classInfoForMemory:length:remoteAddress:"), memory, length, address)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUObjectIdentifier) ClassInfoForNonobjectMemoryLength(memory unsafe.Pointer, length uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("classInfoForNonobjectMemory:length:"), memory, length)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUObjectIdentifier) ClassInfoForObjCClassStructurePointerType(type_ uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("classInfoForObjCClassStructurePointerType:"), type_)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUObjectIdentifier) ClassInfoForObjectWithRange(range_ VMURange) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("classInfoForObjectWithRange:"), range_)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUObjectIdentifier) ClassInfoIndexForObjCClassStructurePointerType(type_ uint32) uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("classInfoIndexForObjCClassStructurePointerType:"), type_)
	return rv
}
func (d DvtVMUObjectIdentifier) ClassInfoWithNonobjectTypeBinaryPath(type_ objectivec.IObject, path objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("classInfoWithNonobjectType:binaryPath:"), type_, path)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUObjectIdentifier) ClassInfoWithNonobjectTypeBinaryPathReturnedClassInfoIndex(type_ objectivec.IObject, path objectivec.IObject, index *uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("classInfoWithNonobjectType:binaryPath:returnedClassInfoIndex:"), type_, path, unsafe.Pointer(index))
	return objectivec.Object{ID: rv}
}
func (d DvtVMUObjectIdentifier) ClassNameForTaggedPointer(pointer unsafe.Pointer) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("classNameForTaggedPointer:"), pointer)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUObjectIdentifier) CountFromPointerInAutoreleasePool(pool unsafe.Pointer) uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("countFromPointerInAutoreleasePool:"), pool)
	return rv
}
func (d DvtVMUObjectIdentifier) CreateAutoreleasePoolPageLayout() *VMUAutoreleasePoolPageLayout {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("createAutoreleasePoolPageLayout"))
	return (*VMUAutoreleasePoolPageLayout)(rv)
}
func (d DvtVMUObjectIdentifier) Destroy_libSwiftRemoteMirror() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("destroy_libSwiftRemoteMirror"))
}
func (d DvtVMUObjectIdentifier) EnumerateAllClassInfosWithBlock(block VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(block)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("enumerateAllClassInfosWithBlock:"), _block0)
}
func (d DvtVMUObjectIdentifier) EnumerateRealizedClassInfosWithBlock(block VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(block)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("enumerateRealizedClassInfosWithBlock:"), _block0)
}
func (d DvtVMUObjectIdentifier) FindCFTypes() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("findCFTypes"))
}
func (d DvtVMUObjectIdentifier) FindCFTypes_version1() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("findCFTypes_version1"))
}
func (d DvtVMUObjectIdentifier) FindCFTypes_version2() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("findCFTypes_version2"))
}
func (d DvtVMUObjectIdentifier) FindFutureClasses() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("findFutureClasses"))
}
func (d DvtVMUObjectIdentifier) FindObjCAndSwiftClasses() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("findObjCAndSwiftClasses"))
}
func (d DvtVMUObjectIdentifier) FlushRemoteMirrorMemoryCache() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("flushRemoteMirrorMemoryCache"))
}
func (d DvtVMUObjectIdentifier) FormattedDateLabel(label objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("formattedDateLabel:"), label)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUObjectIdentifier) IsTaggedPointer(pointer unsafe.Pointer) bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isTaggedPointer:"), pointer)
	return rv
}
func (d DvtVMUObjectIdentifier) LabelForCFBundleLengthRemoteAddress(cFBundle unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("labelForCFBundle:length:remoteAddress:"), cFBundle, length, address)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUObjectIdentifier) LabelForCStructureWithMemoryLengthRemoteAddressClassInfo(memory unsafe.Pointer, length uint64, address uint64, info objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("labelForCStructureWithMemory:length:remoteAddress:classInfo:"), memory, length, address, info)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUObjectIdentifier) LabelForClassDataExtRWLengthRemoteAddress(rw unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("labelForClassDataExtRW:length:remoteAddress:"), rw, length, address)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUObjectIdentifier) LabelForClassDataROLengthRemoteAddress(ro unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("labelForClassDataRO:length:remoteAddress:"), ro, length, address)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUObjectIdentifier) LabelForClassDataRWLengthRemoteAddress(rw unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("labelForClassDataRW:length:remoteAddress:"), rw, length, address)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUObjectIdentifier) LabelForClassStructureLengthRemoteAddress(structure unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("labelForClassStructure:length:remoteAddress:"), structure, length, address)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUObjectIdentifier) LabelForCoreMediaFigObjectLengthRemoteAddress(object unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("labelForCoreMediaFigObject:length:remoteAddress:"), object, length, address)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUObjectIdentifier) LabelForICUUnicodeStringLengthRemoteAddress(string_ unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("labelForICUUnicodeString:length:remoteAddress:"), string_, length, address)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUObjectIdentifier) LabelForItemCount(count int64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("labelForItemCount:"), count)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUObjectIdentifier) LabelForMallocBlock(block VMURange) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("labelForMallocBlock:"), block)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUObjectIdentifier) LabelForMallocBlockUsingHandlerBlock(block VMURange, block2 VoidHandler) objectivec.IObject {
	_block1, _cleanup1 := NewVoidBlock(block2)
	defer _cleanup1()
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("labelForMallocBlock:usingHandlerBlock:"), block, _block1)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUObjectIdentifier) LabelForMemoryLength(memory unsafe.Pointer, length uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("labelForMemory:length:"), memory, length)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUObjectIdentifier) LabelForMemoryLengthRemoteAddress(memory unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("labelForMemory:length:remoteAddress:"), memory, length, address)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUObjectIdentifier) LabelForMemoryLengthRemoteAddressClassInfo(memory unsafe.Pointer, length uint64, address uint64, info objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("labelForMemory:length:remoteAddress:classInfo:"), memory, length, address, info)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUObjectIdentifier) LabelForNSArrayLengthRemoteAddress(nSArray unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("labelForNSArray:length:remoteAddress:"), nSArray, length, address)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUObjectIdentifier) LabelForNSBundleLengthRemoteAddress(nSBundle unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("labelForNSBundle:length:remoteAddress:"), nSBundle, length, address)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUObjectIdentifier) LabelForNSCFDataLengthRemoteAddress(nSCFData unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("labelForNSCFData:length:remoteAddress:"), nSCFData, length, address)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUObjectIdentifier) LabelForNSCFDictionaryLengthRemoteAddress(nSCFDictionary unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("labelForNSCFDictionary:length:remoteAddress:"), nSCFDictionary, length, address)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUObjectIdentifier) LabelForNSCFSetLengthRemoteAddress(nSCFSet unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("labelForNSCFSet:length:remoteAddress:"), nSCFSet, length, address)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUObjectIdentifier) LabelForNSCFStringAtRemoteAddressPrintDetail(address uint64, detail bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("labelForNSCFStringAtRemoteAddress:printDetail:"), address, detail)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUObjectIdentifier) LabelForNSConcreteAttributedStringLengthRemoteAddress(string_ unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("labelForNSConcreteAttributedString:length:remoteAddress:"), string_, length, address)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUObjectIdentifier) LabelForNSConcreteDataLengthRemoteAddress(data unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("labelForNSConcreteData:length:remoteAddress:"), data, length, address)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUObjectIdentifier) LabelForNSConcreteHashTableLengthRemoteAddress(table unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("labelForNSConcreteHashTable:length:remoteAddress:"), table, length, address)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUObjectIdentifier) LabelForNSDateLengthRemoteAddress(nSDate unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("labelForNSDate:length:remoteAddress:"), nSDate, length, address)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUObjectIdentifier) LabelForNSDictionaryLengthRemoteAddress(nSDictionary unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("labelForNSDictionary:length:remoteAddress:"), nSDictionary, length, address)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUObjectIdentifier) LabelForNSIndirectTaggedPointerStringLengthRemoteAddress(string_ unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("labelForNSIndirectTaggedPointerString:length:remoteAddress:"), string_, length, address)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUObjectIdentifier) LabelForNSInlineDataLengthRemoteAddress(data unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("labelForNSInlineData:length:remoteAddress:"), data, length, address)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUObjectIdentifier) LabelForNSNumberLengthRemoteAddress(nSNumber unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("labelForNSNumber:length:remoteAddress:"), nSNumber, length, address)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUObjectIdentifier) LabelForNSPathStore2LengthRemoteAddress(store2 unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("labelForNSPathStore2:length:remoteAddress:"), store2, length, address)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUObjectIdentifier) LabelForNSSetLengthRemoteAddress(nSSet unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("labelForNSSet:length:remoteAddress:"), nSSet, length, address)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUObjectIdentifier) LabelForNSStringLengthRemoteAddress(nSString unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("labelForNSString:length:remoteAddress:"), nSString, length, address)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUObjectIdentifier) LabelForNSStringMappedSizeRemoteAddressPrintDetail(nSString unsafe.Pointer, size uint64, address uint64, detail bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("labelForNSString:mappedSize:remoteAddress:printDetail:"), nSString, size, address, detail)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUObjectIdentifier) LabelForNSTaggedPointerStringCStringContainerLengthRemoteAddress(container unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("labelForNSTaggedPointerStringCStringContainer:length:remoteAddress:"), container, length, address)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUObjectIdentifier) LabelForNSURLLengthRemoteAddress(nsurl unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("labelForNSURL:length:remoteAddress:"), nsurl, length, address)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUObjectIdentifier) LabelForNSXPCConnectionLengthRemoteAddress(nSXPCConnection unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("labelForNSXPCConnection:length:remoteAddress:"), nSXPCConnection, length, address)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUObjectIdentifier) LabelForNSXPCInterfaceLengthRemoteAddress(nSXPCInterface unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("labelForNSXPCInterface:length:remoteAddress:"), nSXPCInterface, length, address)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUObjectIdentifier) LabelForOSDispatchMachLengthRemoteAddress(mach unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("labelForOSDispatchMach:length:remoteAddress:"), mach, length, address)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUObjectIdentifier) LabelForOSDispatchQueueLengthRemoteAddress(queue unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("labelForOSDispatchQueue:length:remoteAddress:"), queue, length, address)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUObjectIdentifier) LabelForOSLogLengthRemoteAddress(oSLog unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("labelForOSLog:length:remoteAddress:"), oSLog, length, address)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUObjectIdentifier) LabelForOSTransactionLengthRemoteAddress(oSTransaction unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("labelForOSTransaction:length:remoteAddress:"), oSTransaction, length, address)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUObjectIdentifier) LabelForOSXPCActivityLengthRemoteAddress(oSXPCActivity unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("labelForOSXPCActivity:length:remoteAddress:"), oSXPCActivity, length, address)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUObjectIdentifier) LabelForOSXPCConnectionLengthRemoteAddress(oSXPCConnection unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("labelForOSXPCConnection:length:remoteAddress:"), oSXPCConnection, length, address)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUObjectIdentifier) LabelForOSXPCDictionaryLengthRemoteAddress(oSXPCDictionary unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("labelForOSXPCDictionary:length:remoteAddress:"), oSXPCDictionary, length, address)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUObjectIdentifier) LabelForOSXPCDictionaryStorageNodeLengthRemoteAddress(node unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("labelForOSXPCDictionaryStorageNode:length:remoteAddress:"), node, length, address)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUObjectIdentifier) LabelForOSXPCObjectLengthRemoteAddress(oSXPCObject unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("labelForOSXPCObject:length:remoteAddress:"), oSXPCObject, length, address)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUObjectIdentifier) LabelForOSXPCStringLengthRemoteAddress(oSXPCString unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("labelForOSXPCString:length:remoteAddress:"), oSXPCString, length, address)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUObjectIdentifier) LabelForObjectOfClassAtOffsetOfObjectWithLength(class objectivec.IObject, offset uint32, object unsafe.Pointer, length uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("labelForObjectOfClass:atOffset:ofObject:withLength:"), class, offset, object, length)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUObjectIdentifier) LabelForProtocolLengthRemoteAddress(protocol_ unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("labelForProtocol:length:remoteAddress:"), protocol_, length, address)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUObjectIdentifier) LabelForSwiftContiguousArrayStorageLengthRemoteAddress(storage unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("labelForSwiftContiguousArrayStorage:length:remoteAddress:"), storage, length, address)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUObjectIdentifier) LabelForSwiftDictionaryStorageLengthRemoteAddress(storage unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("labelForSwiftDictionaryStorage:length:remoteAddress:"), storage, length, address)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUObjectIdentifier) LabelForSwiftSetStorageLengthRemoteAddress(storage unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("labelForSwiftSetStorage:length:remoteAddress:"), storage, length, address)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUObjectIdentifier) LabelForSwiftStringStorageLengthRemoteAddress(storage unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("labelForSwiftStringStorage:length:remoteAddress:"), storage, length, address)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUObjectIdentifier) LabelForSwiftStringStorageLengthRemoteAddressPrintDetail(storage unsafe.Pointer, length uint64, address uint64, detail bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("labelForSwiftStringStorage:length:remoteAddress:printDetail:"), storage, length, address, detail)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUObjectIdentifier) LabelForSwiftStringStorageAtRemoteAddressPrintDetail(address uint64, detail bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("labelForSwiftStringStorageAtRemoteAddress:printDetail:"), address, detail)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUObjectIdentifier) LabelForTaggedPointer(pointer unsafe.Pointer) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("labelForTaggedPointer:"), pointer)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUObjectIdentifier) LabelFor_NSActivityAssertionLengthRemoteAddress(assertion unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("labelFor_NSActivityAssertion:length:remoteAddress:"), assertion, length, address)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUObjectIdentifier) LabelFor_RBSAssertionDescriptorLengthRemoteAddress(descriptor unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("labelFor_RBSAssertionDescriptor:length:remoteAddress:"), descriptor, length, address)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUObjectIdentifier) LabelFor__NSMallocBlock__LengthRemoteAddress(block__ unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("labelFor__NSMallocBlock__:length:remoteAddress:"), block__, length, address)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUObjectIdentifier) LoadSwiftReflectionLibraries() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("loadSwiftReflectionLibraries"))
}
func (d DvtVMUObjectIdentifier) NoLabelForOSXPCObjectLengthRemoteAddress(oSXPCObject unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("noLabelForOSXPCObject:length:remoteAddress:"), oSXPCObject, length, address)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUObjectIdentifier) OriginalMetaclassForObjCClassWithIsa(isa uint64) uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("originalMetaclassForObjCClassWithIsa:"), isa)
	return rv
}
func (d DvtVMUObjectIdentifier) OsMajorMinorVersionString() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("osMajorMinorVersionString"))
	return objectivec.Object{ID: rv}
}
func (d DvtVMUObjectIdentifier) SetupIsaTranslator() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setupIsaTranslator"))
}
func (d DvtVMUObjectIdentifier) SymbolForAddress(address uint64) CSTypeRef {
	rv := objc.SendIfResponds[CSTypeRef](d.ID, objc.Sel("symbolForAddress:"), address)
	return CSTypeRef(rv)
}
func (d DvtVMUObjectIdentifier) SymbolForRemoteAddress(address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("symbolForRemoteAddress:"), address)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUObjectIdentifier) TranslateIsaPointer(pointer uint64) uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("translateIsaPointer:"), pointer)
	return rv
}
func (d DvtVMUObjectIdentifier) UniquifyStringLabelStringTypePrintDetail(label objectivec.IObject, type_ int32, detail bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("uniquifyStringLabel:stringType:printDetail:"), label, type_, detail)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUObjectIdentifier) InitWithTask(task uint32) DvtVMUObjectIdentifier {
	rv := objc.SendIfResponds[DvtVMUObjectIdentifier](d.ID, objc.Sel("initWithTask:"), task)
	return rv
}
func (d DvtVMUObjectIdentifier) InitWithTaskSymbolicator(task uint32, symbolicator CSTypeRef) DvtVMUObjectIdentifier {
	rv := objc.SendIfResponds[DvtVMUObjectIdentifier](d.ID, objc.Sel("initWithTask:symbolicator:"), task, symbolicator)
	return rv
}
func (d DvtVMUObjectIdentifier) InitWithTaskSymbolicatorScanner(task uint32, symbolicator CSTypeRef, scanner objectivec.IObject) DvtVMUObjectIdentifier {
	rv := objc.SendIfResponds[DvtVMUObjectIdentifier](d.ID, objc.Sel("initWithTask:symbolicator:scanner:"), task, symbolicator, scanner)
	return rv
}
func (d DvtVMUObjectIdentifier) InitWithVMUTaskSymbolicatorScanner(vMUTask objectivec.IObject, symbolicator CSTypeRef, scanner objectivec.IObject) DvtVMUObjectIdentifier {
	rv := objc.SendIfResponds[DvtVMUObjectIdentifier](d.ID, objc.Sel("initWithVMUTask:symbolicator:scanner:"), vMUTask, symbolicator, scanner)
	return rv
}

func (d DvtVMUObjectIdentifier) AutoreleasePoolPageLayout() *VMUAutoreleasePoolPageLayout {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("autoreleasePoolPageLayout"))
	return (*VMUAutoreleasePoolPageLayout)(rv)
}
func (d DvtVMUObjectIdentifier) FigBaseObjectFinalizeAddress() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("figBaseObjectFinalizeAddress"))
	return rv
}
func (d DvtVMUObjectIdentifier) HasSwiftContent() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("hasSwiftContent"))
	return rv
}
func (d DvtVMUObjectIdentifier) HasSwiftReflection() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("hasSwiftReflection"))
	return rv
}
func (d DvtVMUObjectIdentifier) LibobjcSymbolOwner() CSTypeRef {
	rv := objc.SendIfResponds[CSTypeRef](d.ID, objc.Sel("libobjcSymbolOwner"))
	return CSTypeRef(rv)
}
func (d DvtVMUObjectIdentifier) LibswiftCoreSymbolOwner() CSTypeRef {
	rv := objc.SendIfResponds[CSTypeRef](d.ID, objc.Sel("libswiftCoreSymbolOwner"))
	return CSTypeRef(rv)
}
func (d DvtVMUObjectIdentifier) ModuleNameToBinaryPathDict() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("moduleNameToBinaryPathDict"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (d DvtVMUObjectIdentifier) ObjcABI() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("objcABI"))
	return rv
}
func (d DvtVMUObjectIdentifier) ObjectContentLevel() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("objectContentLevel"))
	return rv
}
func (d DvtVMUObjectIdentifier) SetObjectContentLevel(value uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setObjectContentLevel:"), value)
}
func (d DvtVMUObjectIdentifier) ReadonlyRegionRanges() IDvtVMURangeArray {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("readonlyRegionRanges"))
	return DvtVMURangeArrayFromID(objc.ID(rv))
}
func (d DvtVMUObjectIdentifier) SetReadonlyRegionRanges(value IDvtVMURangeArray) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setReadonlyRegionRanges:"), value)
}
func (d DvtVMUObjectIdentifier) RealizedClasses() IDvtVMUClassInfoMap {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("realizedClasses"))
	return DvtVMUClassInfoMapFromID(objc.ID(rv))
}
func (d DvtVMUObjectIdentifier) Scanner() IDvtVMUTaskMemoryScanner {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("scanner"))
	return DvtVMUTaskMemoryScannerFromID(objc.ID(rv))
}
func (d DvtVMUObjectIdentifier) SwiftConcurrencyDebugAsyncTaskMetadataIsa() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("swiftConcurrencyDebugAsyncTaskMetadataIsa"))
	return rv
}
func (d DvtVMUObjectIdentifier) SwiftConcurrencyDebugAsyncTaskSlabMetadataIsa() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("swiftConcurrencyDebugAsyncTaskSlabMetadataIsa"))
	return rv
}
func (d DvtVMUObjectIdentifier) SwiftMirror() *LibSwiftRemoteMirrorWrapper {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("swiftMirror"))
	return (*LibSwiftRemoteMirrorWrapper)(rv)
}
func (d DvtVMUObjectIdentifier) SwiftRuntimeInfoPreABI() IDvtVMUSwiftRuntimeInfo {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("swiftRuntimeInfoPreABI"))
	return DvtVMUSwiftRuntimeInfoFromID(objc.ID(rv))
}
func (d DvtVMUObjectIdentifier) SwiftRuntimeInfoStableABI() IDvtVMUSwiftRuntimeInfo {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("swiftRuntimeInfoStableABI"))
	return DvtVMUSwiftRuntimeInfoFromID(objc.ID(rv))
}
func (d DvtVMUObjectIdentifier) Symbolicator() CSTypeRef {
	rv := objc.SendIfResponds[CSTypeRef](d.ID, objc.Sel("symbolicator"))
	return CSTypeRef(rv)
}
func (d DvtVMUObjectIdentifier) TaggedPointerMask() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("taggedPointerMask"))
	return rv
}
func (d DvtVMUObjectIdentifier) Task() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("task"))
	return rv
}
func (d DvtVMUObjectIdentifier) TaskIsDriverKit() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("taskIsDriverKit"))
	return rv
}
func (d DvtVMUObjectIdentifier) ValidVMRange() VMURange {
	rv := objc.SendIfResponds[VMURange](d.ID, objc.Sel("validVMRange"))
	return VMURange(rv)
}
func (d DvtVMUObjectIdentifier) SetValidVMRange(value VMURange) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setValidVMRange:"), value)
}
func (d DvtVMUObjectIdentifier) VmuTask() IDvtVMUTask {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("vmuTask"))
	return DvtVMUTaskFromID(objc.ID(rv))
}

// EnumerateAllClassInfosWithBlockSync is a synchronous wrapper around [DvtVMUObjectIdentifier.EnumerateAllClassInfosWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (d DvtVMUObjectIdentifier) EnumerateAllClassInfosWithBlockSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	d.EnumerateAllClassInfosWithBlock(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// EnumerateRealizedClassInfosWithBlockSync is a synchronous wrapper around [DvtVMUObjectIdentifier.EnumerateRealizedClassInfosWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (d DvtVMUObjectIdentifier) EnumerateRealizedClassInfosWithBlockSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	d.EnumerateRealizedClassInfosWithBlock(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// LabelForMallocBlockUsingHandlerBlockSync is a synchronous wrapper around [DvtVMUObjectIdentifier.LabelForMallocBlockUsingHandlerBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (d DvtVMUObjectIdentifier) LabelForMallocBlockUsingHandlerBlockSync(ctx context.Context, block VMURange) error {
	done := objcresult.New(func(*struct{}) {})
	d.LabelForMallocBlockUsingHandlerBlock(block, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}
