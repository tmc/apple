// Code generated from Apple documentation for symbolicationdt. DO NOT EDIT.

package symbolicationdt

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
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
//   - [DvtVMUObjectIdentifier._isaPointerRefersToVTableRemoteAddressSymbolSymbolNameOut]
//   - [DvtVMUObjectIdentifier.Dealloc]
//   - [DvtVMUObjectIdentifier.FlushRemoteMirrorMemoryCache]
//   - [DvtVMUObjectIdentifier.CFTypeCount]
//   - [DvtVMUObjectIdentifier.ObjCclassCount]
//   - [DvtVMUObjectIdentifier.SwiftClassCount]
//   - [DvtVMUObjectIdentifier.EnumerateRealizedClassInfosWithBlock]
//   - [DvtVMUObjectIdentifier.EnumerateAllClassInfosWithBlock]
//   - [DvtVMUObjectIdentifier.ClassInfoForObjectWithRange]
//   - [DvtVMUObjectIdentifier._isValidInstanceLengthExpectedLength]
//   - [DvtVMUObjectIdentifier.ClassInfoWithNonobjectTypeBinaryPath]
//   - [DvtVMUObjectIdentifier.ClassInfoWithNonobjectTypeBinaryPathReturnedClassInfoIndex]
//   - [DvtVMUObjectIdentifier._classInfoWithPthreadType]
//   - [DvtVMUObjectIdentifier._generateClassInfosForObjCClassStructurePointerTypes]
//   - [DvtVMUObjectIdentifier.ClassInfoIndexForObjCClassStructurePointerType]
//   - [DvtVMUObjectIdentifier.ClassInfoForObjCClassStructurePointerType]
//   - [DvtVMUObjectIdentifier.ClassInfoForNonobjectMemoryLength]
//   - [DvtVMUObjectIdentifier.ClassInfoForCFTypeInstanceLengthRemoteAddress]
//   - [DvtVMUObjectIdentifier.ClassInfoForMemoryLength]
//   - [DvtVMUObjectIdentifier._isUnrealizedObjCClassRecursionDepth]
//   - [DvtVMUObjectIdentifier._classInfoForMemoryLengthAtOffsetRemoteAddress]
//   - [DvtVMUObjectIdentifier.ClassInfoForMemoryLengthRemoteAddress]
//   - [DvtVMUObjectIdentifier._returnFaultedClassOfType]
//   - [DvtVMUObjectIdentifier._faultClassOfType]
//   - [DvtVMUObjectIdentifier.FindCFTypes_version1]
//   - [DvtVMUObjectIdentifier.FindCFTypes_version2]
//   - [DvtVMUObjectIdentifier.FindCFTypes]
//   - [DvtVMUObjectIdentifier._findObjCAndSwiftClassesFromClassRecursionDepth]
//   - [DvtVMUObjectIdentifier.FindObjCAndSwiftClasses]
//   - [DvtVMUObjectIdentifier.FindFutureClasses]
//   - [DvtVMUObjectIdentifier.CreateAutoreleasePoolPageLayout]
//   - [DvtVMUObjectIdentifier.SetupIsaTranslator]
//   - [DvtVMUObjectIdentifier.TranslateIsaPointer]
//   - [DvtVMUObjectIdentifier.AddressOfSymbolInLibrary]
//   - [DvtVMUObjectIdentifier.SymbolForAddress]
//   - [DvtVMUObjectIdentifier.OsMajorMinorVersionString]
//   - [DvtVMUObjectIdentifier.BuildIsaToObjectLabelHandlerMap]
//   - [DvtVMUObjectIdentifier._remoteAddressIsOKtoRead]
//   - [DvtVMUObjectIdentifier.LabelForTaggedPointer]
//   - [DvtVMUObjectIdentifier.ClassNameForTaggedPointer]
//   - [DvtVMUObjectIdentifier.IsTaggedPointer]
//   - [DvtVMUObjectIdentifier.CountFromPointerInAutoreleasePool]
//   - [DvtVMUObjectIdentifier.UniquifyStringLabelStringTypePrintDetail]
//   - [DvtVMUObjectIdentifier.LabelForNSStringLengthRemoteAddress]
//   - [DvtVMUObjectIdentifier.LabelForNSStringMappedSizeRemoteAddressPrintDetail]
//   - [DvtVMUObjectIdentifier.LabelForNSCFStringAtRemoteAddressPrintDetail]
//   - [DvtVMUObjectIdentifier.LabelForNSTaggedPointerStringCStringContainerLengthRemoteAddress]
//   - [DvtVMUObjectIdentifier.LabelForNSConcreteAttributedStringLengthRemoteAddress]
//   - [DvtVMUObjectIdentifier.LabelForSwiftStringStorageLengthRemoteAddress]
//   - [DvtVMUObjectIdentifier.LabelForSwiftContiguousArrayStorageLengthRemoteAddress]
//   - [DvtVMUObjectIdentifier.LabelForSwiftDictionaryStorageLengthRemoteAddress]
//   - [DvtVMUObjectIdentifier.LabelForSwiftSetStorageLengthRemoteAddress]
//   - [DvtVMUObjectIdentifier.LabelForNSURLLengthRemoteAddress]
//   - [DvtVMUObjectIdentifier.LabelForNSPathStore2LengthRemoteAddress]
//   - [DvtVMUObjectIdentifier.LabelForCFBundleLengthRemoteAddress]
//   - [DvtVMUObjectIdentifier.LabelForNSBundleLengthRemoteAddress]
//   - [DvtVMUObjectIdentifier.LabelForNSNumberLengthRemoteAddress]
//   - [DvtVMUObjectIdentifier.FormattedDateLabel]
//   - [DvtVMUObjectIdentifier.LabelForNSDateLengthRemoteAddress]
//   - [DvtVMUObjectIdentifier.LabelForItemCount]
//   - [DvtVMUObjectIdentifier.LabelForNSArrayLengthRemoteAddress]
//   - [DvtVMUObjectIdentifier.LabelForNSDictionaryLengthRemoteAddress]
//   - [DvtVMUObjectIdentifier.LabelForNSCFDictionaryLengthRemoteAddress]
//   - [DvtVMUObjectIdentifier.LabelForNSConcreteHashTableLengthRemoteAddress]
//   - [DvtVMUObjectIdentifier.LabelForNSSetLengthRemoteAddress]
//   - [DvtVMUObjectIdentifier.LabelForNSCFSetLengthRemoteAddress]
//   - [DvtVMUObjectIdentifier.LabelForNSCFDataLengthRemoteAddress]
//   - [DvtVMUObjectIdentifier.LabelForNSConcreteDataLengthRemoteAddress]
//   - [DvtVMUObjectIdentifier.LabelForNSInlineDataLengthRemoteAddress]
//   - [DvtVMUObjectIdentifier.LabelForCoreMediaFigObjectLengthRemoteAddress]
//   - [DvtVMUObjectIdentifier.LabelForOSDispatchMachLengthRemoteAddress]
//   - [DvtVMUObjectIdentifier.LabelForOSDispatchQueueLengthRemoteAddress]
//   - [DvtVMUObjectIdentifier.LabelForOSLogLengthRemoteAddress]
//   - [DvtVMUObjectIdentifier.NoLabelForOSXPCObjectLengthRemoteAddress]
//   - [DvtVMUObjectIdentifier.LabelForOSXPCObjectLengthRemoteAddress]
//   - [DvtVMUObjectIdentifier.LabelForOSXPCStringLengthRemoteAddress]
//   - [DvtVMUObjectIdentifier.LabelForOSXPCDictionaryLengthRemoteAddress]
//   - [DvtVMUObjectIdentifier.LabelForOSXPCDictionaryStorageNodeLengthRemoteAddress]
//   - [DvtVMUObjectIdentifier.LabelForOSTransactionLengthRemoteAddress]
//   - [DvtVMUObjectIdentifier.LabelFor_NSActivityAssertionLengthRemoteAddress]
//   - [DvtVMUObjectIdentifier.LabelFor_RBSAssertionDescriptorLengthRemoteAddress]
//   - [DvtVMUObjectIdentifier._findOffsetsInOSXPCConnectionLength]
//   - [DvtVMUObjectIdentifier.LabelForOSXPCConnectionLengthRemoteAddress]
//   - [DvtVMUObjectIdentifier.LabelForOSXPCActivityLengthRemoteAddress]
//   - [DvtVMUObjectIdentifier.LabelForProtocolLengthRemoteAddress]
//   - [DvtVMUObjectIdentifier.LabelForNSXPCInterfaceLengthRemoteAddress]
//   - [DvtVMUObjectIdentifier.LabelForNSXPCConnectionLengthRemoteAddress]
//   - [DvtVMUObjectIdentifier.LabelFor__NSMallocBlock__LengthRemoteAddress]
//   - [DvtVMUObjectIdentifier.LabelForICUUnicodeStringLengthRemoteAddress]
//   - [DvtVMUObjectIdentifier.SymbolForRemoteAddress]
//   - [DvtVMUObjectIdentifier.LabelForClassDataROLengthRemoteAddress]
//   - [DvtVMUObjectIdentifier.LabelForClassDataRWLengthRemoteAddress]
//   - [DvtVMUObjectIdentifier.LabelForClassDataExtRWLengthRemoteAddress]
//   - [DvtVMUObjectIdentifier.LabelForClassStructureLengthRemoteAddress]
//   - [DvtVMUObjectIdentifier.LabelForCStructureWithMemoryLengthRemoteAddressClassInfo]
//   - [DvtVMUObjectIdentifier.LabelForMallocBlock]
//   - [DvtVMUObjectIdentifier.LabelForMallocBlockUsingHandlerBlock]
//   - [DvtVMUObjectIdentifier.LabelForObjectOfClassAtOffsetOfObjectWithLength]
//   - [DvtVMUObjectIdentifier.LabelForMemoryLength]
//   - [DvtVMUObjectIdentifier.LabelForMemoryLengthRemoteAddress]
//   - [DvtVMUObjectIdentifier.LabelForMemoryLengthRemoteAddressClassInfo]
//   - [DvtVMUObjectIdentifier._symbolicator]
//   - [DvtVMUObjectIdentifier._scanner]
//   - [DvtVMUObjectIdentifier._populateSwiftReflectionInfo]
//   - [DvtVMUObjectIdentifier._populateSwiftABIVariables]
//   - [DvtVMUObjectIdentifier.LoadSwiftReflectionLibraries]
//   - [DvtVMUObjectIdentifier._loadSwiftAsyncTaskAndSlabRecognitionInfo]
//   - [DvtVMUObjectIdentifier.Destroy_libSwiftRemoteMirror]
//   - [DvtVMUObjectIdentifier.InitWithTaskSymbolicator]
//   - [DvtVMUObjectIdentifier.InitWithVMUTaskSymbolicatorScanner]
//   - [DvtVMUObjectIdentifier.InitWithTaskSymbolicatorScanner]
//   - [DvtVMUObjectIdentifier.InitWithTask]
//   - [DvtVMUObjectIdentifier.LibobjcSymbolOwner]
//   - [DvtVMUObjectIdentifier.SwiftRuntimeInfoStableABI]
//   - [DvtVMUObjectIdentifier.SwiftRuntimeInfoPreABI]
//   - [DvtVMUObjectIdentifier.SwiftMirror]
//   - [DvtVMUObjectIdentifier.HasSwiftContent]
//   - [DvtVMUObjectIdentifier.HasSwiftReflection]
//   - [DvtVMUObjectIdentifier.Scanner]
//   - [DvtVMUObjectIdentifier.ObjcABI]
//   - [DvtVMUObjectIdentifier.ModuleNameToBinaryPathDict]
//   - [DvtVMUObjectIdentifier.FigBaseObjectFinalizeAddress]
//   - [DvtVMUObjectIdentifier.SwiftConcurrencyDebugAsyncTaskMetadataIsa]
//   - [DvtVMUObjectIdentifier.SwiftConcurrencyDebugAsyncTaskSlabMetadataIsa]
//   - [DvtVMUObjectIdentifier.Task]
//   - [DvtVMUObjectIdentifier.TaskIsDriverKit]
//   - [DvtVMUObjectIdentifier.RealizedClasses]
//   - [DvtVMUObjectIdentifier.TaggedPointerMask]
//   - [DvtVMUObjectIdentifier.Symbolicator]
//   - [DvtVMUObjectIdentifier.ObjectContentLevel]
//   - [DvtVMUObjectIdentifier.SetObjectContentLevel]
//   - [DvtVMUObjectIdentifier.ReadonlyRegionRanges]
//   - [DvtVMUObjectIdentifier.SetReadonlyRegionRanges]
//   - [DvtVMUObjectIdentifier.ValidVMRange]
//   - [DvtVMUObjectIdentifier.SetValidVMRange]
//   - [DvtVMUObjectIdentifier.AutoreleasePoolPageLayout]
//   - [DvtVMUObjectIdentifier.VmuTask]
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
//   - [IDvtVMUObjectIdentifier._isaPointerRefersToVTableRemoteAddressSymbolSymbolNameOut]
//   - [IDvtVMUObjectIdentifier.Dealloc]
//   - [IDvtVMUObjectIdentifier.FlushRemoteMirrorMemoryCache]
//   - [IDvtVMUObjectIdentifier.CFTypeCount]
//   - [IDvtVMUObjectIdentifier.ObjCclassCount]
//   - [IDvtVMUObjectIdentifier.SwiftClassCount]
//   - [IDvtVMUObjectIdentifier.EnumerateRealizedClassInfosWithBlock]
//   - [IDvtVMUObjectIdentifier.EnumerateAllClassInfosWithBlock]
//   - [IDvtVMUObjectIdentifier.ClassInfoForObjectWithRange]
//   - [IDvtVMUObjectIdentifier._isValidInstanceLengthExpectedLength]
//   - [IDvtVMUObjectIdentifier.ClassInfoWithNonobjectTypeBinaryPath]
//   - [IDvtVMUObjectIdentifier.ClassInfoWithNonobjectTypeBinaryPathReturnedClassInfoIndex]
//   - [IDvtVMUObjectIdentifier._classInfoWithPthreadType]
//   - [IDvtVMUObjectIdentifier._generateClassInfosForObjCClassStructurePointerTypes]
//   - [IDvtVMUObjectIdentifier.ClassInfoIndexForObjCClassStructurePointerType]
//   - [IDvtVMUObjectIdentifier.ClassInfoForObjCClassStructurePointerType]
//   - [IDvtVMUObjectIdentifier.ClassInfoForNonobjectMemoryLength]
//   - [IDvtVMUObjectIdentifier.ClassInfoForCFTypeInstanceLengthRemoteAddress]
//   - [IDvtVMUObjectIdentifier.ClassInfoForMemoryLength]
//   - [IDvtVMUObjectIdentifier._isUnrealizedObjCClassRecursionDepth]
//   - [IDvtVMUObjectIdentifier._classInfoForMemoryLengthAtOffsetRemoteAddress]
//   - [IDvtVMUObjectIdentifier.ClassInfoForMemoryLengthRemoteAddress]
//   - [IDvtVMUObjectIdentifier._returnFaultedClassOfType]
//   - [IDvtVMUObjectIdentifier._faultClassOfType]
//   - [IDvtVMUObjectIdentifier.FindCFTypes_version1]
//   - [IDvtVMUObjectIdentifier.FindCFTypes_version2]
//   - [IDvtVMUObjectIdentifier.FindCFTypes]
//   - [IDvtVMUObjectIdentifier._findObjCAndSwiftClassesFromClassRecursionDepth]
//   - [IDvtVMUObjectIdentifier.FindObjCAndSwiftClasses]
//   - [IDvtVMUObjectIdentifier.FindFutureClasses]
//   - [IDvtVMUObjectIdentifier.CreateAutoreleasePoolPageLayout]
//   - [IDvtVMUObjectIdentifier.SetupIsaTranslator]
//   - [IDvtVMUObjectIdentifier.TranslateIsaPointer]
//   - [IDvtVMUObjectIdentifier.AddressOfSymbolInLibrary]
//   - [IDvtVMUObjectIdentifier.SymbolForAddress]
//   - [IDvtVMUObjectIdentifier.OsMajorMinorVersionString]
//   - [IDvtVMUObjectIdentifier.BuildIsaToObjectLabelHandlerMap]
//   - [IDvtVMUObjectIdentifier._remoteAddressIsOKtoRead]
//   - [IDvtVMUObjectIdentifier.LabelForTaggedPointer]
//   - [IDvtVMUObjectIdentifier.ClassNameForTaggedPointer]
//   - [IDvtVMUObjectIdentifier.IsTaggedPointer]
//   - [IDvtVMUObjectIdentifier.CountFromPointerInAutoreleasePool]
//   - [IDvtVMUObjectIdentifier.UniquifyStringLabelStringTypePrintDetail]
//   - [IDvtVMUObjectIdentifier.LabelForNSStringLengthRemoteAddress]
//   - [IDvtVMUObjectIdentifier.LabelForNSStringMappedSizeRemoteAddressPrintDetail]
//   - [IDvtVMUObjectIdentifier.LabelForNSCFStringAtRemoteAddressPrintDetail]
//   - [IDvtVMUObjectIdentifier.LabelForNSTaggedPointerStringCStringContainerLengthRemoteAddress]
//   - [IDvtVMUObjectIdentifier.LabelForNSConcreteAttributedStringLengthRemoteAddress]
//   - [IDvtVMUObjectIdentifier.LabelForSwiftStringStorageLengthRemoteAddress]
//   - [IDvtVMUObjectIdentifier.LabelForSwiftContiguousArrayStorageLengthRemoteAddress]
//   - [IDvtVMUObjectIdentifier.LabelForSwiftDictionaryStorageLengthRemoteAddress]
//   - [IDvtVMUObjectIdentifier.LabelForSwiftSetStorageLengthRemoteAddress]
//   - [IDvtVMUObjectIdentifier.LabelForNSURLLengthRemoteAddress]
//   - [IDvtVMUObjectIdentifier.LabelForNSPathStore2LengthRemoteAddress]
//   - [IDvtVMUObjectIdentifier.LabelForCFBundleLengthRemoteAddress]
//   - [IDvtVMUObjectIdentifier.LabelForNSBundleLengthRemoteAddress]
//   - [IDvtVMUObjectIdentifier.LabelForNSNumberLengthRemoteAddress]
//   - [IDvtVMUObjectIdentifier.FormattedDateLabel]
//   - [IDvtVMUObjectIdentifier.LabelForNSDateLengthRemoteAddress]
//   - [IDvtVMUObjectIdentifier.LabelForItemCount]
//   - [IDvtVMUObjectIdentifier.LabelForNSArrayLengthRemoteAddress]
//   - [IDvtVMUObjectIdentifier.LabelForNSDictionaryLengthRemoteAddress]
//   - [IDvtVMUObjectIdentifier.LabelForNSCFDictionaryLengthRemoteAddress]
//   - [IDvtVMUObjectIdentifier.LabelForNSConcreteHashTableLengthRemoteAddress]
//   - [IDvtVMUObjectIdentifier.LabelForNSSetLengthRemoteAddress]
//   - [IDvtVMUObjectIdentifier.LabelForNSCFSetLengthRemoteAddress]
//   - [IDvtVMUObjectIdentifier.LabelForNSCFDataLengthRemoteAddress]
//   - [IDvtVMUObjectIdentifier.LabelForNSConcreteDataLengthRemoteAddress]
//   - [IDvtVMUObjectIdentifier.LabelForNSInlineDataLengthRemoteAddress]
//   - [IDvtVMUObjectIdentifier.LabelForCoreMediaFigObjectLengthRemoteAddress]
//   - [IDvtVMUObjectIdentifier.LabelForOSDispatchMachLengthRemoteAddress]
//   - [IDvtVMUObjectIdentifier.LabelForOSDispatchQueueLengthRemoteAddress]
//   - [IDvtVMUObjectIdentifier.LabelForOSLogLengthRemoteAddress]
//   - [IDvtVMUObjectIdentifier.NoLabelForOSXPCObjectLengthRemoteAddress]
//   - [IDvtVMUObjectIdentifier.LabelForOSXPCObjectLengthRemoteAddress]
//   - [IDvtVMUObjectIdentifier.LabelForOSXPCStringLengthRemoteAddress]
//   - [IDvtVMUObjectIdentifier.LabelForOSXPCDictionaryLengthRemoteAddress]
//   - [IDvtVMUObjectIdentifier.LabelForOSXPCDictionaryStorageNodeLengthRemoteAddress]
//   - [IDvtVMUObjectIdentifier.LabelForOSTransactionLengthRemoteAddress]
//   - [IDvtVMUObjectIdentifier.LabelFor_NSActivityAssertionLengthRemoteAddress]
//   - [IDvtVMUObjectIdentifier.LabelFor_RBSAssertionDescriptorLengthRemoteAddress]
//   - [IDvtVMUObjectIdentifier._findOffsetsInOSXPCConnectionLength]
//   - [IDvtVMUObjectIdentifier.LabelForOSXPCConnectionLengthRemoteAddress]
//   - [IDvtVMUObjectIdentifier.LabelForOSXPCActivityLengthRemoteAddress]
//   - [IDvtVMUObjectIdentifier.LabelForProtocolLengthRemoteAddress]
//   - [IDvtVMUObjectIdentifier.LabelForNSXPCInterfaceLengthRemoteAddress]
//   - [IDvtVMUObjectIdentifier.LabelForNSXPCConnectionLengthRemoteAddress]
//   - [IDvtVMUObjectIdentifier.LabelFor__NSMallocBlock__LengthRemoteAddress]
//   - [IDvtVMUObjectIdentifier.LabelForICUUnicodeStringLengthRemoteAddress]
//   - [IDvtVMUObjectIdentifier.SymbolForRemoteAddress]
//   - [IDvtVMUObjectIdentifier.LabelForClassDataROLengthRemoteAddress]
//   - [IDvtVMUObjectIdentifier.LabelForClassDataRWLengthRemoteAddress]
//   - [IDvtVMUObjectIdentifier.LabelForClassDataExtRWLengthRemoteAddress]
//   - [IDvtVMUObjectIdentifier.LabelForClassStructureLengthRemoteAddress]
//   - [IDvtVMUObjectIdentifier.LabelForCStructureWithMemoryLengthRemoteAddressClassInfo]
//   - [IDvtVMUObjectIdentifier.LabelForMallocBlock]
//   - [IDvtVMUObjectIdentifier.LabelForMallocBlockUsingHandlerBlock]
//   - [IDvtVMUObjectIdentifier.LabelForObjectOfClassAtOffsetOfObjectWithLength]
//   - [IDvtVMUObjectIdentifier.LabelForMemoryLength]
//   - [IDvtVMUObjectIdentifier.LabelForMemoryLengthRemoteAddress]
//   - [IDvtVMUObjectIdentifier.LabelForMemoryLengthRemoteAddressClassInfo]
//   - [IDvtVMUObjectIdentifier._symbolicator]
//   - [IDvtVMUObjectIdentifier._scanner]
//   - [IDvtVMUObjectIdentifier._populateSwiftReflectionInfo]
//   - [IDvtVMUObjectIdentifier._populateSwiftABIVariables]
//   - [IDvtVMUObjectIdentifier.LoadSwiftReflectionLibraries]
//   - [IDvtVMUObjectIdentifier._loadSwiftAsyncTaskAndSlabRecognitionInfo]
//   - [IDvtVMUObjectIdentifier.Destroy_libSwiftRemoteMirror]
//   - [IDvtVMUObjectIdentifier.InitWithTaskSymbolicator]
//   - [IDvtVMUObjectIdentifier.InitWithVMUTaskSymbolicatorScanner]
//   - [IDvtVMUObjectIdentifier.InitWithTaskSymbolicatorScanner]
//   - [IDvtVMUObjectIdentifier.InitWithTask]
//   - [IDvtVMUObjectIdentifier.LibobjcSymbolOwner]
//   - [IDvtVMUObjectIdentifier.SwiftRuntimeInfoStableABI]
//   - [IDvtVMUObjectIdentifier.SwiftRuntimeInfoPreABI]
//   - [IDvtVMUObjectIdentifier.SwiftMirror]
//   - [IDvtVMUObjectIdentifier.HasSwiftContent]
//   - [IDvtVMUObjectIdentifier.HasSwiftReflection]
//   - [IDvtVMUObjectIdentifier.Scanner]
//   - [IDvtVMUObjectIdentifier.ObjcABI]
//   - [IDvtVMUObjectIdentifier.ModuleNameToBinaryPathDict]
//   - [IDvtVMUObjectIdentifier.FigBaseObjectFinalizeAddress]
//   - [IDvtVMUObjectIdentifier.SwiftConcurrencyDebugAsyncTaskMetadataIsa]
//   - [IDvtVMUObjectIdentifier.SwiftConcurrencyDebugAsyncTaskSlabMetadataIsa]
//   - [IDvtVMUObjectIdentifier.Task]
//   - [IDvtVMUObjectIdentifier.TaskIsDriverKit]
//   - [IDvtVMUObjectIdentifier.RealizedClasses]
//   - [IDvtVMUObjectIdentifier.TaggedPointerMask]
//   - [IDvtVMUObjectIdentifier.Symbolicator]
//   - [IDvtVMUObjectIdentifier.ObjectContentLevel]
//   - [IDvtVMUObjectIdentifier.SetObjectContentLevel]
//   - [IDvtVMUObjectIdentifier.ReadonlyRegionRanges]
//   - [IDvtVMUObjectIdentifier.SetReadonlyRegionRanges]
//   - [IDvtVMUObjectIdentifier.ValidVMRange]
//   - [IDvtVMUObjectIdentifier.SetValidVMRange]
//   - [IDvtVMUObjectIdentifier.AutoreleasePoolPageLayout]
//   - [IDvtVMUObjectIdentifier.VmuTask]
type IDvtVMUObjectIdentifier interface {
	objectivec.IObject

	// Topic: Methods

	_isaPointerRefersToVTableRemoteAddressSymbolSymbolNameOut(vtable uint64, address uint64, symbol unsafe.Pointer, out *int8) bool
	Dealloc()
	FlushRemoteMirrorMemoryCache()
	CFTypeCount() uint64
	ObjCclassCount() uint64
	SwiftClassCount() uint64
	EnumerateRealizedClassInfosWithBlock(block unsafe.Pointer)
	EnumerateAllClassInfosWithBlock(block unsafe.Pointer)
	ClassInfoForObjectWithRange(range_ unsafe.Pointer) objectivec.IObject
	_isValidInstanceLengthExpectedLength(length uint64, length2 uint64) bool
	ClassInfoWithNonobjectTypeBinaryPath(type_ objectivec.IObject, path objectivec.IObject) objectivec.IObject
	ClassInfoWithNonobjectTypeBinaryPathReturnedClassInfoIndex(type_ objectivec.IObject, path objectivec.IObject, index *uint32) objectivec.IObject
	_classInfoWithPthreadType(type_ objectivec.IObject) objectivec.IObject
	_generateClassInfosForObjCClassStructurePointerTypes()
	ClassInfoIndexForObjCClassStructurePointerType(type_ uint32) uint32
	ClassInfoForObjCClassStructurePointerType(type_ uint32) objectivec.IObject
	ClassInfoForNonobjectMemoryLength(memory unsafe.Pointer, length uint64) objectivec.IObject
	ClassInfoForCFTypeInstanceLengthRemoteAddress(instance unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	ClassInfoForMemoryLength(memory unsafe.Pointer, length uint64) objectivec.IObject
	_isUnrealizedObjCClassRecursionDepth(cclass uint64, depth uint32) bool
	_classInfoForMemoryLengthAtOffsetRemoteAddress(memory unsafe.Pointer, length uint64, offset uint64, address uint64) objectivec.IObject
	ClassInfoForMemoryLengthRemoteAddress(memory unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	_returnFaultedClassOfType(_class uint64, type_ uint32) objectivec.IObject
	_faultClassOfType(_class uint64, type_ uint32)
	FindCFTypes_version1()
	FindCFTypes_version2()
	FindCFTypes()
	_findObjCAndSwiftClassesFromClassRecursionDepth(_class uint64, depth uint32)
	FindObjCAndSwiftClasses()
	FindFutureClasses()
	CreateAutoreleasePoolPageLayout() unsafe.Pointer
	SetupIsaTranslator()
	TranslateIsaPointer(pointer uint64) uint64
	AddressOfSymbolInLibrary(symbol string, library string) uint64
	SymbolForAddress(address uint64) unsafe.Pointer
	OsMajorMinorVersionString() objectivec.IObject
	BuildIsaToObjectLabelHandlerMap()
	_remoteAddressIsOKtoRead(read uint64) bool
	LabelForTaggedPointer(pointer unsafe.Pointer) objectivec.IObject
	ClassNameForTaggedPointer(pointer unsafe.Pointer) objectivec.IObject
	IsTaggedPointer(pointer unsafe.Pointer) bool
	CountFromPointerInAutoreleasePool(pool unsafe.Pointer) uint64
	UniquifyStringLabelStringTypePrintDetail(label objectivec.IObject, type_ int, detail bool) objectivec.IObject
	LabelForNSStringLengthRemoteAddress(nsstring unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	LabelForNSStringMappedSizeRemoteAddressPrintDetail(nsstring unsafe.Pointer, size uint64, address uint64, detail bool) objectivec.IObject
	LabelForNSCFStringAtRemoteAddressPrintDetail(address uint64, detail bool) objectivec.IObject
	LabelForNSTaggedPointerStringCStringContainerLengthRemoteAddress(container unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	LabelForNSConcreteAttributedStringLengthRemoteAddress(string_ unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	LabelForSwiftStringStorageLengthRemoteAddress(storage unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	LabelForSwiftContiguousArrayStorageLengthRemoteAddress(storage unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	LabelForSwiftDictionaryStorageLengthRemoteAddress(storage unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	LabelForSwiftSetStorageLengthRemoteAddress(storage unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	LabelForNSURLLengthRemoteAddress(nsurl unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	LabelForNSPathStore2LengthRemoteAddress(store2 unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	LabelForCFBundleLengthRemoteAddress(cfbundle unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	LabelForNSBundleLengthRemoteAddress(nsbundle unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	LabelForNSNumberLengthRemoteAddress(nsnumber unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	FormattedDateLabel(label objectivec.IObject) objectivec.IObject
	LabelForNSDateLengthRemoteAddress(nsdate unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	LabelForItemCount(count int64) objectivec.IObject
	LabelForNSArrayLengthRemoteAddress(nsarray unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	LabelForNSDictionaryLengthRemoteAddress(nsdictionary unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	LabelForNSCFDictionaryLengthRemoteAddress(nscfdictionary unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	LabelForNSConcreteHashTableLengthRemoteAddress(table unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	LabelForNSSetLengthRemoteAddress(nsset unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	LabelForNSCFSetLengthRemoteAddress(nscfset unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	LabelForNSCFDataLengthRemoteAddress(nscfdata unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	LabelForNSConcreteDataLengthRemoteAddress(data unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	LabelForNSInlineDataLengthRemoteAddress(data unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	LabelForCoreMediaFigObjectLengthRemoteAddress(object unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	LabelForOSDispatchMachLengthRemoteAddress(mach unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	LabelForOSDispatchQueueLengthRemoteAddress(queue unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	LabelForOSLogLengthRemoteAddress(oslog unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	NoLabelForOSXPCObjectLengthRemoteAddress(osxpcobject unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	LabelForOSXPCObjectLengthRemoteAddress(osxpcobject unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	LabelForOSXPCStringLengthRemoteAddress(osxpcstring unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	LabelForOSXPCDictionaryLengthRemoteAddress(osxpcdictionary unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	LabelForOSXPCDictionaryStorageNodeLengthRemoteAddress(node unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	LabelForOSTransactionLengthRemoteAddress(ostransaction unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	LabelFor_NSActivityAssertionLengthRemoteAddress(assertion unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	LabelFor_RBSAssertionDescriptorLengthRemoteAddress(descriptor unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	_findOffsetsInOSXPCConnectionLength(osxpcconnection unsafe.Pointer, length uint64)
	LabelForOSXPCConnectionLengthRemoteAddress(osxpcconnection unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	LabelForOSXPCActivityLengthRemoteAddress(osxpcactivity unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	LabelForProtocolLengthRemoteAddress(protocol_ unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	LabelForNSXPCInterfaceLengthRemoteAddress(nsxpcinterface unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	LabelForNSXPCConnectionLengthRemoteAddress(nsxpcconnection unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	LabelFor__NSMallocBlock__LengthRemoteAddress(block__ unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	LabelForICUUnicodeStringLengthRemoteAddress(string_ unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	SymbolForRemoteAddress(address uint64) objectivec.IObject
	LabelForClassDataROLengthRemoteAddress(ro unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	LabelForClassDataRWLengthRemoteAddress(rw unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	LabelForClassDataExtRWLengthRemoteAddress(rw unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	LabelForClassStructureLengthRemoteAddress(structure unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	LabelForCStructureWithMemoryLengthRemoteAddressClassInfo(memory unsafe.Pointer, length uint64, address uint64, info objectivec.IObject) objectivec.IObject
	LabelForMallocBlock(block unsafe.Pointer) objectivec.IObject
	LabelForMallocBlockUsingHandlerBlock(block unsafe.Pointer, block2 unsafe.Pointer) objectivec.IObject
	LabelForObjectOfClassAtOffsetOfObjectWithLength(_class objectivec.IObject, offset uint32, object unsafe.Pointer, length uint64) objectivec.IObject
	LabelForMemoryLength(memory unsafe.Pointer, length uint64) objectivec.IObject
	LabelForMemoryLengthRemoteAddress(memory unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	LabelForMemoryLengthRemoteAddressClassInfo(memory unsafe.Pointer, length uint64, address uint64, info objectivec.IObject) objectivec.IObject
	_symbolicator() unsafe.Pointer
	_scanner() objectivec.IObject
	_populateSwiftReflectionInfo(info *uintptr) int
	_populateSwiftABIVariables()
	LoadSwiftReflectionLibraries()
	_loadSwiftAsyncTaskAndSlabRecognitionInfo()
	Destroy_libSwiftRemoteMirror()
	InitWithTaskSymbolicator(task uint32, symbolicator unsafe.Pointer) DvtVMUObjectIdentifier
	InitWithVMUTaskSymbolicatorScanner(vmutask objectivec.IObject, symbolicator unsafe.Pointer, scanner objectivec.IObject) DvtVMUObjectIdentifier
	InitWithTaskSymbolicatorScanner(task uint32, symbolicator unsafe.Pointer, scanner objectivec.IObject) DvtVMUObjectIdentifier
	InitWithTask(task uint32) DvtVMUObjectIdentifier
	LibobjcSymbolOwner() unsafe.Pointer
	SwiftRuntimeInfoStableABI() IDvtVMUSwiftRuntimeInfo
	SwiftRuntimeInfoPreABI() IDvtVMUSwiftRuntimeInfo
	SwiftMirror() unsafe.Pointer
	HasSwiftContent() bool
	HasSwiftReflection() bool
	Scanner() IDvtVMUTaskMemoryScanner
	ObjcABI() uint32
	ModuleNameToBinaryPathDict() foundation.INSDictionary
	FigBaseObjectFinalizeAddress() uint64
	SwiftConcurrencyDebugAsyncTaskMetadataIsa() uint64
	SwiftConcurrencyDebugAsyncTaskSlabMetadataIsa() uint64
	Task() uint32
	TaskIsDriverKit() bool
	RealizedClasses() IDvtVMUClassInfoMap
	TaggedPointerMask() uint64
	Symbolicator() unsafe.Pointer
	ObjectContentLevel() uint32
	SetObjectContentLevel(value uint32)
	ReadonlyRegionRanges() IDvtVMURangeArray
	SetReadonlyRegionRanges(value IDvtVMURangeArray)
	ValidVMRange() unsafe.Pointer
	SetValidVMRange(value unsafe.Pointer)
	AutoreleasePoolPageLayout() unsafe.Pointer
	VmuTask() IDvtVMUTask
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

func NewDVT_VMUObjectIdentifierWithTask(task uint32) DvtVMUObjectIdentifier {
	instance := getDvtVMUObjectIdentifierClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithTask:"), task)
	return DvtVMUObjectIdentifierFromID(rv)
}

func NewDVT_VMUObjectIdentifierWithTaskSymbolicator(task uint32, symbolicator unsafe.Pointer) DvtVMUObjectIdentifier {
	instance := getDvtVMUObjectIdentifierClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithTask:symbolicator:"), task, symbolicator)
	return DvtVMUObjectIdentifierFromID(rv)
}

func NewDVT_VMUObjectIdentifierWithTaskSymbolicatorScanner(task uint32, symbolicator unsafe.Pointer, scanner objectivec.IObject) DvtVMUObjectIdentifier {
	instance := getDvtVMUObjectIdentifierClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithTask:symbolicator:scanner:"), task, symbolicator, scanner)
	return DvtVMUObjectIdentifierFromID(rv)
}

func NewDVT_VMUObjectIdentifierWithVMUTaskSymbolicatorScanner(vmutask objectivec.IObject, symbolicator unsafe.Pointer, scanner objectivec.IObject) DvtVMUObjectIdentifier {
	instance := getDvtVMUObjectIdentifierClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithVMUTask:symbolicator:scanner:"), vmutask, symbolicator, scanner)
	return DvtVMUObjectIdentifierFromID(rv)
}

func (d DvtVMUObjectIdentifier) _isaPointerRefersToVTableRemoteAddressSymbolSymbolNameOut(vtable uint64, address uint64, symbol unsafe.Pointer, out *int8) bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("_isaPointerRefersToVTable:remoteAddress:symbol:symbolNameOut:"), vtable, address, symbol, out)
	return rv
}

// IsaPointerRefersToVTableRemoteAddressSymbolSymbolNameOut is an exported wrapper for the private method _isaPointerRefersToVTableRemoteAddressSymbolSymbolNameOut.
func (d DvtVMUObjectIdentifier) IsaPointerRefersToVTableRemoteAddressSymbolSymbolNameOut(vtable uint64, address uint64, symbol unsafe.Pointer, out *int8) (bool, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_isaPointerRefersToVTable:remoteAddress:symbol:symbolNameOut:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_isaPointerRefersToVTable:remoteAddress:symbol:symbolNameOut:"}
		return false, err
	}
	return d._isaPointerRefersToVTableRemoteAddressSymbolSymbolNameOut(vtable, address, symbol, out), nil
}

// CanIsaPointerRefersToVTableRemoteAddressSymbolSymbolNameOut reports whether the receiver responds to the private selector _isaPointerRefersToVTable:remoteAddress:symbol:symbolNameOut:.
func (d DvtVMUObjectIdentifier) CanIsaPointerRefersToVTableRemoteAddressSymbolSymbolNameOut() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_isaPointerRefersToVTable:remoteAddress:symbol:symbolNameOut:"))
}
func (d DvtVMUObjectIdentifier) Dealloc() {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("dealloc"))
}
func (d DvtVMUObjectIdentifier) FlushRemoteMirrorMemoryCache() {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("flushRemoteMirrorMemoryCache"))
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
func (d DvtVMUObjectIdentifier) EnumerateRealizedClassInfosWithBlock(block unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("enumerateRealizedClassInfosWithBlock:"), block)
}
func (d DvtVMUObjectIdentifier) EnumerateAllClassInfosWithBlock(block unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("enumerateAllClassInfosWithBlock:"), block)
}
func (d DvtVMUObjectIdentifier) ClassInfoForObjectWithRange(range_ unsafe.Pointer) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("classInfoForObjectWithRange:"), range_)
	return objectivec.Object{ID: rv}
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
func (d DvtVMUObjectIdentifier) ClassInfoWithNonobjectTypeBinaryPath(type_ objectivec.IObject, path objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("classInfoWithNonobjectType:binaryPath:"), type_, path)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUObjectIdentifier) ClassInfoWithNonobjectTypeBinaryPathReturnedClassInfoIndex(type_ objectivec.IObject, path objectivec.IObject, index *uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("classInfoWithNonobjectType:binaryPath:returnedClassInfoIndex:"), type_, path, unsafe.Pointer(index))
	return objectivec.Object{ID: rv}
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
func (d DvtVMUObjectIdentifier) _generateClassInfosForObjCClassStructurePointerTypes() {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_generateClassInfosForObjCClassStructurePointerTypes"))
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
func (d DvtVMUObjectIdentifier) ClassInfoIndexForObjCClassStructurePointerType(type_ uint32) uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("classInfoIndexForObjCClassStructurePointerType:"), type_)
	return rv
}
func (d DvtVMUObjectIdentifier) ClassInfoForObjCClassStructurePointerType(type_ uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("classInfoForObjCClassStructurePointerType:"), type_)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUObjectIdentifier) ClassInfoForNonobjectMemoryLength(memory unsafe.Pointer, length uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("classInfoForNonobjectMemory:length:"), memory, length)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUObjectIdentifier) ClassInfoForCFTypeInstanceLengthRemoteAddress(instance unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("classInfoForCFTypeInstance:length:remoteAddress:"), instance, length, address)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUObjectIdentifier) ClassInfoForMemoryLength(memory unsafe.Pointer, length uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("classInfoForMemory:length:"), memory, length)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUObjectIdentifier) _isUnrealizedObjCClassRecursionDepth(cclass uint64, depth uint32) bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("_isUnrealizedObjCClass:recursionDepth:"), cclass, depth)
	return rv
}

// IsUnrealizedObjCClassRecursionDepth is an exported wrapper for the private method _isUnrealizedObjCClassRecursionDepth.
func (d DvtVMUObjectIdentifier) IsUnrealizedObjCClassRecursionDepth(cclass uint64, depth uint32) (bool, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_isUnrealizedObjCClass:recursionDepth:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_isUnrealizedObjCClass:recursionDepth:"}
		return false, err
	}
	return d._isUnrealizedObjCClassRecursionDepth(cclass, depth), nil
}

// CanIsUnrealizedObjCClassRecursionDepth reports whether the receiver responds to the private selector _isUnrealizedObjCClass:recursionDepth:.
func (d DvtVMUObjectIdentifier) CanIsUnrealizedObjCClassRecursionDepth() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_isUnrealizedObjCClass:recursionDepth:"))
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
func (d DvtVMUObjectIdentifier) ClassInfoForMemoryLengthRemoteAddress(memory unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("classInfoForMemory:length:remoteAddress:"), memory, length, address)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUObjectIdentifier) _returnFaultedClassOfType(_class uint64, type_ uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_returnFaultedClass:ofType:"), _class, type_)
	return objectivec.Object{ID: rv}
}

// ReturnFaultedClassOfType is an exported wrapper for the private method _returnFaultedClassOfType.
func (d DvtVMUObjectIdentifier) ReturnFaultedClassOfType(_class uint64, type_ uint32) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_returnFaultedClass:ofType:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_returnFaultedClass:ofType:"}
		return nil, err
	}
	return d._returnFaultedClassOfType(_class, type_), nil
}

// CanReturnFaultedClassOfType reports whether the receiver responds to the private selector _returnFaultedClass:ofType:.
func (d DvtVMUObjectIdentifier) CanReturnFaultedClassOfType() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_returnFaultedClass:ofType:"))
}
func (d DvtVMUObjectIdentifier) _faultClassOfType(_class uint64, type_ uint32) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_faultClass:ofType:"), _class, type_)
}

// FaultClassOfType is an exported wrapper for the private method _faultClassOfType.
func (d DvtVMUObjectIdentifier) FaultClassOfType(_class uint64, type_ uint32) error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_faultClass:ofType:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_faultClass:ofType:"}
		return err
	}
	d._faultClassOfType(_class, type_)
	return nil
}

// CanFaultClassOfType reports whether the receiver responds to the private selector _faultClass:ofType:.
func (d DvtVMUObjectIdentifier) CanFaultClassOfType() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_faultClass:ofType:"))
}
func (d DvtVMUObjectIdentifier) FindCFTypes_version1() {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("findCFTypes_version1"))
}
func (d DvtVMUObjectIdentifier) FindCFTypes_version2() {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("findCFTypes_version2"))
}
func (d DvtVMUObjectIdentifier) FindCFTypes() {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("findCFTypes"))
}
func (d DvtVMUObjectIdentifier) _findObjCAndSwiftClassesFromClassRecursionDepth(_class uint64, depth uint32) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_findObjCAndSwiftClassesFromClass:recursionDepth:"), _class, depth)
}

// FindObjCAndSwiftClassesFromClassRecursionDepth is an exported wrapper for the private method _findObjCAndSwiftClassesFromClassRecursionDepth.
func (d DvtVMUObjectIdentifier) FindObjCAndSwiftClassesFromClassRecursionDepth(_class uint64, depth uint32) error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_findObjCAndSwiftClassesFromClass:recursionDepth:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_findObjCAndSwiftClassesFromClass:recursionDepth:"}
		return err
	}
	d._findObjCAndSwiftClassesFromClassRecursionDepth(_class, depth)
	return nil
}

// CanFindObjCAndSwiftClassesFromClassRecursionDepth reports whether the receiver responds to the private selector _findObjCAndSwiftClassesFromClass:recursionDepth:.
func (d DvtVMUObjectIdentifier) CanFindObjCAndSwiftClassesFromClassRecursionDepth() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_findObjCAndSwiftClassesFromClass:recursionDepth:"))
}
func (d DvtVMUObjectIdentifier) FindObjCAndSwiftClasses() {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("findObjCAndSwiftClasses"))
}
func (d DvtVMUObjectIdentifier) FindFutureClasses() {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("findFutureClasses"))
}
func (d DvtVMUObjectIdentifier) CreateAutoreleasePoolPageLayout() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("createAutoreleasePoolPageLayout"))
	return rv
}
func (d DvtVMUObjectIdentifier) SetupIsaTranslator() {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("setupIsaTranslator"))
}
func (d DvtVMUObjectIdentifier) TranslateIsaPointer(pointer uint64) uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("translateIsaPointer:"), pointer)
	return rv
}
func (d DvtVMUObjectIdentifier) AddressOfSymbolInLibrary(symbol string, library string) uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("addressOfSymbol:inLibrary:"), unsafe.Pointer(unsafe.StringData(symbol+"\x00")), unsafe.Pointer(unsafe.StringData(library+"\x00")))
	return rv
}
func (d DvtVMUObjectIdentifier) SymbolForAddress(address uint64) unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("symbolForAddress:"), address)
	return rv
}
func (d DvtVMUObjectIdentifier) OsMajorMinorVersionString() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("osMajorMinorVersionString"))
	return objectivec.Object{ID: rv}
}
func (d DvtVMUObjectIdentifier) BuildIsaToObjectLabelHandlerMap() {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("buildIsaToObjectLabelHandlerMap"))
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
func (d DvtVMUObjectIdentifier) LabelForTaggedPointer(pointer unsafe.Pointer) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("labelForTaggedPointer:"), pointer)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUObjectIdentifier) ClassNameForTaggedPointer(pointer unsafe.Pointer) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("classNameForTaggedPointer:"), pointer)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUObjectIdentifier) IsTaggedPointer(pointer unsafe.Pointer) bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isTaggedPointer:"), pointer)
	return rv
}
func (d DvtVMUObjectIdentifier) CountFromPointerInAutoreleasePool(pool unsafe.Pointer) uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("countFromPointerInAutoreleasePool:"), pool)
	return rv
}
func (d DvtVMUObjectIdentifier) UniquifyStringLabelStringTypePrintDetail(label objectivec.IObject, type_ int, detail bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("uniquifyStringLabel:stringType:printDetail:"), label, type_, detail)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUObjectIdentifier) LabelForNSStringLengthRemoteAddress(nsstring unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("labelForNSString:length:remoteAddress:"), nsstring, length, address)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUObjectIdentifier) LabelForNSStringMappedSizeRemoteAddressPrintDetail(nsstring unsafe.Pointer, size uint64, address uint64, detail bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("labelForNSString:mappedSize:remoteAddress:printDetail:"), nsstring, size, address, detail)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUObjectIdentifier) LabelForNSCFStringAtRemoteAddressPrintDetail(address uint64, detail bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("labelForNSCFStringAtRemoteAddress:printDetail:"), address, detail)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUObjectIdentifier) LabelForNSTaggedPointerStringCStringContainerLengthRemoteAddress(container unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("labelForNSTaggedPointerStringCStringContainer:length:remoteAddress:"), container, length, address)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUObjectIdentifier) LabelForNSConcreteAttributedStringLengthRemoteAddress(string_ unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("labelForNSConcreteAttributedString:length:remoteAddress:"), string_, length, address)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUObjectIdentifier) LabelForSwiftStringStorageLengthRemoteAddress(storage unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("labelForSwiftStringStorage:length:remoteAddress:"), storage, length, address)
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
func (d DvtVMUObjectIdentifier) LabelForNSURLLengthRemoteAddress(nsurl unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("labelForNSURL:length:remoteAddress:"), nsurl, length, address)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUObjectIdentifier) LabelForNSPathStore2LengthRemoteAddress(store2 unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("labelForNSPathStore2:length:remoteAddress:"), store2, length, address)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUObjectIdentifier) LabelForCFBundleLengthRemoteAddress(cfbundle unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("labelForCFBundle:length:remoteAddress:"), cfbundle, length, address)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUObjectIdentifier) LabelForNSBundleLengthRemoteAddress(nsbundle unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("labelForNSBundle:length:remoteAddress:"), nsbundle, length, address)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUObjectIdentifier) LabelForNSNumberLengthRemoteAddress(nsnumber unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("labelForNSNumber:length:remoteAddress:"), nsnumber, length, address)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUObjectIdentifier) FormattedDateLabel(label objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("formattedDateLabel:"), label)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUObjectIdentifier) LabelForNSDateLengthRemoteAddress(nsdate unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("labelForNSDate:length:remoteAddress:"), nsdate, length, address)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUObjectIdentifier) LabelForItemCount(count int64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("labelForItemCount:"), count)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUObjectIdentifier) LabelForNSArrayLengthRemoteAddress(nsarray unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("labelForNSArray:length:remoteAddress:"), nsarray, length, address)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUObjectIdentifier) LabelForNSDictionaryLengthRemoteAddress(nsdictionary unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("labelForNSDictionary:length:remoteAddress:"), nsdictionary, length, address)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUObjectIdentifier) LabelForNSCFDictionaryLengthRemoteAddress(nscfdictionary unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("labelForNSCFDictionary:length:remoteAddress:"), nscfdictionary, length, address)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUObjectIdentifier) LabelForNSConcreteHashTableLengthRemoteAddress(table unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("labelForNSConcreteHashTable:length:remoteAddress:"), table, length, address)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUObjectIdentifier) LabelForNSSetLengthRemoteAddress(nsset unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("labelForNSSet:length:remoteAddress:"), nsset, length, address)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUObjectIdentifier) LabelForNSCFSetLengthRemoteAddress(nscfset unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("labelForNSCFSet:length:remoteAddress:"), nscfset, length, address)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUObjectIdentifier) LabelForNSCFDataLengthRemoteAddress(nscfdata unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("labelForNSCFData:length:remoteAddress:"), nscfdata, length, address)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUObjectIdentifier) LabelForNSConcreteDataLengthRemoteAddress(data unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("labelForNSConcreteData:length:remoteAddress:"), data, length, address)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUObjectIdentifier) LabelForNSInlineDataLengthRemoteAddress(data unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("labelForNSInlineData:length:remoteAddress:"), data, length, address)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUObjectIdentifier) LabelForCoreMediaFigObjectLengthRemoteAddress(object unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("labelForCoreMediaFigObject:length:remoteAddress:"), object, length, address)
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
func (d DvtVMUObjectIdentifier) LabelForOSLogLengthRemoteAddress(oslog unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("labelForOSLog:length:remoteAddress:"), oslog, length, address)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUObjectIdentifier) NoLabelForOSXPCObjectLengthRemoteAddress(osxpcobject unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("noLabelForOSXPCObject:length:remoteAddress:"), osxpcobject, length, address)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUObjectIdentifier) LabelForOSXPCObjectLengthRemoteAddress(osxpcobject unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("labelForOSXPCObject:length:remoteAddress:"), osxpcobject, length, address)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUObjectIdentifier) LabelForOSXPCStringLengthRemoteAddress(osxpcstring unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("labelForOSXPCString:length:remoteAddress:"), osxpcstring, length, address)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUObjectIdentifier) LabelForOSXPCDictionaryLengthRemoteAddress(osxpcdictionary unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("labelForOSXPCDictionary:length:remoteAddress:"), osxpcdictionary, length, address)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUObjectIdentifier) LabelForOSXPCDictionaryStorageNodeLengthRemoteAddress(node unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("labelForOSXPCDictionaryStorageNode:length:remoteAddress:"), node, length, address)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUObjectIdentifier) LabelForOSTransactionLengthRemoteAddress(ostransaction unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("labelForOSTransaction:length:remoteAddress:"), ostransaction, length, address)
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
func (d DvtVMUObjectIdentifier) _findOffsetsInOSXPCConnectionLength(osxpcconnection unsafe.Pointer, length uint64) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_findOffsetsInOSXPCConnection:length:"), osxpcconnection, length)
}

// FindOffsetsInOSXPCConnectionLength is an exported wrapper for the private method _findOffsetsInOSXPCConnectionLength.
func (d DvtVMUObjectIdentifier) FindOffsetsInOSXPCConnectionLength(osxpcconnection unsafe.Pointer, length uint64) error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_findOffsetsInOSXPCConnection:length:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_findOffsetsInOSXPCConnection:length:"}
		return err
	}
	d._findOffsetsInOSXPCConnectionLength(osxpcconnection, length)
	return nil
}

// CanFindOffsetsInOSXPCConnectionLength reports whether the receiver responds to the private selector _findOffsetsInOSXPCConnection:length:.
func (d DvtVMUObjectIdentifier) CanFindOffsetsInOSXPCConnectionLength() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_findOffsetsInOSXPCConnection:length:"))
}
func (d DvtVMUObjectIdentifier) LabelForOSXPCConnectionLengthRemoteAddress(osxpcconnection unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("labelForOSXPCConnection:length:remoteAddress:"), osxpcconnection, length, address)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUObjectIdentifier) LabelForOSXPCActivityLengthRemoteAddress(osxpcactivity unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("labelForOSXPCActivity:length:remoteAddress:"), osxpcactivity, length, address)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUObjectIdentifier) LabelForProtocolLengthRemoteAddress(protocol_ unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("labelForProtocol:length:remoteAddress:"), protocol_, length, address)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUObjectIdentifier) LabelForNSXPCInterfaceLengthRemoteAddress(nsxpcinterface unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("labelForNSXPCInterface:length:remoteAddress:"), nsxpcinterface, length, address)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUObjectIdentifier) LabelForNSXPCConnectionLengthRemoteAddress(nsxpcconnection unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("labelForNSXPCConnection:length:remoteAddress:"), nsxpcconnection, length, address)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUObjectIdentifier) LabelFor__NSMallocBlock__LengthRemoteAddress(block__ unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("labelFor__NSMallocBlock__:length:remoteAddress:"), block__, length, address)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUObjectIdentifier) LabelForICUUnicodeStringLengthRemoteAddress(string_ unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("labelForICUUnicodeString:length:remoteAddress:"), string_, length, address)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUObjectIdentifier) SymbolForRemoteAddress(address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("symbolForRemoteAddress:"), address)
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
func (d DvtVMUObjectIdentifier) LabelForClassDataExtRWLengthRemoteAddress(rw unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("labelForClassDataExtRW:length:remoteAddress:"), rw, length, address)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUObjectIdentifier) LabelForClassStructureLengthRemoteAddress(structure unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("labelForClassStructure:length:remoteAddress:"), structure, length, address)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUObjectIdentifier) LabelForCStructureWithMemoryLengthRemoteAddressClassInfo(memory unsafe.Pointer, length uint64, address uint64, info objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("labelForCStructureWithMemory:length:remoteAddress:classInfo:"), memory, length, address, info)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUObjectIdentifier) LabelForMallocBlock(block unsafe.Pointer) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("labelForMallocBlock:"), block)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUObjectIdentifier) LabelForMallocBlockUsingHandlerBlock(block unsafe.Pointer, block2 unsafe.Pointer) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("labelForMallocBlock:usingHandlerBlock:"), block, block2)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUObjectIdentifier) LabelForObjectOfClassAtOffsetOfObjectWithLength(_class objectivec.IObject, offset uint32, object unsafe.Pointer, length uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("labelForObjectOfClass:atOffset:ofObject:withLength:"), _class, offset, object, length)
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
func (d DvtVMUObjectIdentifier) _symbolicator() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("_symbolicator"))
	return rv
}
func (d DvtVMUObjectIdentifier) _scanner() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_scanner"))
	return objectivec.Object{ID: rv}
}
func (d DvtVMUObjectIdentifier) _populateSwiftReflectionInfo(info *uintptr) int {
	rv := objc.SendIfResponds[int](d.ID, objc.Sel("_populateSwiftReflectionInfo:"), info)
	return rv
}

// PopulateSwiftReflectionInfo is an exported wrapper for the private method _populateSwiftReflectionInfo.
func (d DvtVMUObjectIdentifier) PopulateSwiftReflectionInfo(info *uintptr) (int, error) {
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
func (d DvtVMUObjectIdentifier) _populateSwiftABIVariables() {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_populateSwiftABIVariables"))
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
func (d DvtVMUObjectIdentifier) LoadSwiftReflectionLibraries() {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("loadSwiftReflectionLibraries"))
}
func (d DvtVMUObjectIdentifier) _loadSwiftAsyncTaskAndSlabRecognitionInfo() {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_loadSwiftAsyncTaskAndSlabRecognitionInfo"))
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
func (d DvtVMUObjectIdentifier) Destroy_libSwiftRemoteMirror() {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("destroy_libSwiftRemoteMirror"))
}
func (d DvtVMUObjectIdentifier) InitWithTaskSymbolicator(task uint32, symbolicator unsafe.Pointer) DvtVMUObjectIdentifier {
	rv := objc.SendIfResponds[DvtVMUObjectIdentifier](d.ID, objc.Sel("initWithTask:symbolicator:"), task, symbolicator)
	return rv
}
func (d DvtVMUObjectIdentifier) InitWithVMUTaskSymbolicatorScanner(vmutask objectivec.IObject, symbolicator unsafe.Pointer, scanner objectivec.IObject) DvtVMUObjectIdentifier {
	rv := objc.SendIfResponds[DvtVMUObjectIdentifier](d.ID, objc.Sel("initWithVMUTask:symbolicator:scanner:"), vmutask, symbolicator, scanner)
	return rv
}
func (d DvtVMUObjectIdentifier) InitWithTaskSymbolicatorScanner(task uint32, symbolicator unsafe.Pointer, scanner objectivec.IObject) DvtVMUObjectIdentifier {
	rv := objc.SendIfResponds[DvtVMUObjectIdentifier](d.ID, objc.Sel("initWithTask:symbolicator:scanner:"), task, symbolicator, scanner)
	return rv
}
func (d DvtVMUObjectIdentifier) InitWithTask(task uint32) DvtVMUObjectIdentifier {
	rv := objc.SendIfResponds[DvtVMUObjectIdentifier](d.ID, objc.Sel("initWithTask:"), task)
	return rv
}

func (d DvtVMUObjectIdentifier) LibobjcSymbolOwner() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("libobjcSymbolOwner"))
	return rv
}
func (d DvtVMUObjectIdentifier) SwiftRuntimeInfoStableABI() IDvtVMUSwiftRuntimeInfo {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("swiftRuntimeInfoStableABI"))
	return DvtVMUSwiftRuntimeInfoFromID(objc.ID(rv))
}
func (d DvtVMUObjectIdentifier) SwiftRuntimeInfoPreABI() IDvtVMUSwiftRuntimeInfo {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("swiftRuntimeInfoPreABI"))
	return DvtVMUSwiftRuntimeInfoFromID(objc.ID(rv))
}
func (d DvtVMUObjectIdentifier) SwiftMirror() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("swiftMirror"))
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
func (d DvtVMUObjectIdentifier) Scanner() IDvtVMUTaskMemoryScanner {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("scanner"))
	return DvtVMUTaskMemoryScannerFromID(objc.ID(rv))
}
func (d DvtVMUObjectIdentifier) ObjcABI() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("objcABI"))
	return rv
}
func (d DvtVMUObjectIdentifier) ModuleNameToBinaryPathDict() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("moduleNameToBinaryPathDict"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (d DvtVMUObjectIdentifier) FigBaseObjectFinalizeAddress() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("figBaseObjectFinalizeAddress"))
	return rv
}
func (d DvtVMUObjectIdentifier) SwiftConcurrencyDebugAsyncTaskMetadataIsa() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("swiftConcurrencyDebugAsyncTaskMetadataIsa"))
	return rv
}
func (d DvtVMUObjectIdentifier) SwiftConcurrencyDebugAsyncTaskSlabMetadataIsa() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("swiftConcurrencyDebugAsyncTaskSlabMetadataIsa"))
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
func (d DvtVMUObjectIdentifier) RealizedClasses() IDvtVMUClassInfoMap {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("realizedClasses"))
	return DvtVMUClassInfoMapFromID(objc.ID(rv))
}
func (d DvtVMUObjectIdentifier) TaggedPointerMask() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("taggedPointerMask"))
	return rv
}
func (d DvtVMUObjectIdentifier) Symbolicator() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("symbolicator"))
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
func (d DvtVMUObjectIdentifier) ValidVMRange() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("validVMRange"))
	return rv
}
func (d DvtVMUObjectIdentifier) SetValidVMRange(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setValidVMRange:"), value)
}
func (d DvtVMUObjectIdentifier) AutoreleasePoolPageLayout() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("autoreleasePoolPageLayout"))
	return rv
}
func (d DvtVMUObjectIdentifier) VmuTask() IDvtVMUTask {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("vmuTask"))
	return DvtVMUTaskFromID(objc.ID(rv))
}
